package p58

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p48"
	"math"
	"unsafe"
)

func Fn311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, j7, j8, j9, ka, kb, N, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, c, aM, e, hN, hO, hP int32
	var ei, cG, cH, ej, cI, ek, cJ, cK, cL, el, em, en, eo, kv, kw, kx int32
	var ky, kz, kA, kB, f, kC, kD, hQ, hR, cM, cN, d, kE, bL, kF, bM int32
	var ep, kG, eq, bN, kH, er, bO, kI, es, bP, kJ, et, bQ, kK, eu, bf int32
	var hS, kL, cO, hT, ev, kM, bg, ew, aN, ae, S, hU, E, K, L, G int32
	var W, H, I, J, O, B, C, D, F, kN, kO, hV, hW, kP, kQ, kR int32
	var kS, kT, ex, kU, kV, X, hX, kW, kX, kY, kZ, k0, k1, k2, bh, k3 int32
	var ey, k4, k5, hY, hZ, ez, k6, h0, k7, k8, h1, k9, la, bi, lb, lc int32
	var h2, ld, le, lf, lg, lh, li, lj, lk, ll, h3, lm, ln, h4, lo, bR int32
	var bS, lp, lq, lr, ls, lt, lu, eA, lv, lw, lx, ly, lz, h5, h6, h7 int32
	var h8, eB, eC, lA, bT, lB, lC, lD, lE, lF, bU, lG, lH, lI, lJ, lK int32
	var bV, bj, h9, ia, eD, lL, lM, lN, lO, lP, lQ, lR, cP, lS, lT, ib int32
	var lU, lV, eE, aY, lW, cQ, lX, ic, lY, lZ, cR, l3, l4, cS, l5, l6 int32
	var id, l7, eF, l8, l9, ma, eG, eH, eI, mb, ie, mc, md, me, eJ, eK int32
	var eL, eM, eN, mf, mg, mh, mi, mj, mk, bW, ml, mm, mn, ig, mo, mp int32
	var cT, mq, cU, mr, ms, mt, cV, mu, mv, bX, mw, mx, my, mz, mA, bY int32
	var mB, mC, mD, mE, mF, bZ, bk, ih, ii, eO, mG, mH, mI, mJ, mK, mL int32
	var mM, cW, mN, mO, ij, mP, mQ, eP, aZ, mR, cX, mS, ik, mT, mU, cY int32
	var mV, mW, cZ, mX, mY, il, mZ, eQ, m0, m1, m2, eR, eS, eT, m3, im int32
	var m4, m5, m6, eU, eV, eW, eX, eY, m7, m8, m9, na, nb, nc, b0, nd int32
	var ne, nf, ng, in, nh, ni, c0, nj, nk, nl, c1, nm, nn, c2, no, np int32
	var nq, bl, io, nr, c3, ns, nt, nu, nv, ip, a6, nw, iq, aC, eZ, nx int32
	var ny, ir, is, it, iu, bm, iv, iw, ix, iy, iz, nz, c4, bn, nA, iA int32
	var nB, nC, c5, nD, iB, b1, bo, nE, e0, iC, ai, b2, a0, af, nF, nG int32
	var c6, nH, nI, nJ, c7, nK, nL, c8, nM, nN, nO, bp, iD, nP, c9, nQ int32
	var nR, nS, nT, iE, a7, nU, iF, T, e1, nV, nW, iG, iH, iI, iJ, bq int32
	var iK, iL, iM, iN, iO, nX, da, br, nY, iP, nZ, n0, db, n1, iQ, bs int32
	var bt, n2, iR, iS, iT, aj, b3, a1, aU, Y, Z, n3, n4, dc, n5, n6 int32
	var n7, dd, n8, n9, de, oa, ob, oc, bu, iU, od, df, oe, of, og, oh int32
	var iV, a2, oi, iW, U, e2, oj, ok, iX, iY, iZ, i0, bv, i1, i2, i3 int32
	var i4, i5, ol, dg, b4, om, i6, on, oo, dh, op, i7, bw, bx, oq, i8 int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var or, os, ot, i9, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, ou, ov, dy, dz, ow, ox, oy, ja, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, oz, oA, dA, oB, oC int32
	var oD, jb, jc, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, oE, oF, dB, dC, oG, oH, oI, jd, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, oJ, oK, dD, oL, oM, oN int32
	var je, jf, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, oO, oP, dE, dF, oQ, oR, oS, jg, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, oT, oU, dG, oV, oW, oX, aa int32
	var ak, by, aV, al, aO, am, ab, an, ao, ap, aF, aq, ar, as, at, au int32
	var oY, oZ, dH, o0, o1, o2, gz, o3, dI, o4, dJ, o5, o6, o7, bz, jh int32
	var o8, dK, o9, pa, pb, pc, ji, a3, pd, jj, R, gA, pe, pf, jk, jl int32
	var jm, jn, bA, jo, jp, jq, jr, js, pg, dL, b5, ph, jt, pi, pj, dM int32
	var pk, ju, bB, bC, pl, jv, gB, gC, gD, gE, pm, pn, dN, dO, po, pp int32
	var pq, jw, gF, gG, gH, gI, gJ, pr, ps, dP, pt, pu, pv, dQ, b6, dR int32
	var dS, dT, dU, pw, jx, b7, gK, gL, gM, b8, bD, bE, gN, b9, a8, gO int32
	var gP, bF, ca, cb, cc, cd, px, py, dV, dW, dX, ce, dY, dZ, pz, pA int32
	var pB, d0, pC, jy, jz, jA, aG, aW, av, aw, jB, jC, cf, aX, d1, aP int32
	var aQ, jD, ax, ay, az, aA, pD, d2, aR, aS, ag, pE, pF, pG, d3, pH int32
	var pI, a4, pJ, bG, pK, gQ, cg, pL, d4, d5, aH, aI, d6, pM, jE, d7 int32
	var gR, pN, jF, pO, pP, jG, jH, V, a5, pQ, jI, gS, pR, pS, gT, aD int32
	var a9, ba, d8, bb, pT, gU, pU, pV, pW, pX, pY, ch, pZ, p0, p1, p2 int32
	var p3, gV, gW, d9, jJ, jK, p4, p5, p6, p7, p8, p9, qa, jL, qb, qc int32
	var gX, jM, qd, qe, qf, gY, gZ, qg, jN, qh, qi, jO, qj, qk, ql, qm int32
	var qn, qo, qp, ci, qq, qr, qs, jP, qt, aE, qu, jQ, qv, qw, g0, jR int32
	var qx, qy, qz, bc, aJ, bH, bd, bI, qA, qB, qC, qD, g1, g2, qE, qF int32
	var jS, jT, jU, jV, jW, jX, jY, qG, ea, qH, jZ, qI, qJ, eb, qK, j0 int32
	var cj, qL, qM, qN, j1, ec, ck, qO, j2, j3, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, qP, qQ, ed, ee, qR, qS int32
	var qT, j4, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, qU, qV, ef, qW, qX, qY, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, qZ, q0, hA, q1, q2 int32
	var q3, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, q4, q5, q6, q7, q8, q9, P, ra, rb, rc int32
	var rd, eg, aT, re, be, rf, rg, hB, hC, rh, hD, hE, j5, ri, cD, bJ float64
	var aK, j6, bK, aL, rj, ah, ac, eh, hF, hG, hH, hI, hJ, hK, aB, cE float64
	var ad, hL, hM, cF, A float64
	_, _ = mc, m4
	Q = 0
	j7 = m.G1
	if j7 == 2 {
		goto H
	}
	c = l0
	aM = l1
	e = l2
	hN = Q
	hO = Q
	hP = Q
	ei = Q
	cG = Q
	cH = Q
	ej = Q
	cI = Q
	ek = Q
	cJ = Q
	cK = Q
	cL = Q
	el = Q
	em = Q
	en = Q
	eo = Q
	eg = float64(0)
I:
	kv = m.G1
	if kv == 2 {
		goto J
	}
	f = Q
K:
	kC = m.G1
	if kC == 0 {
		goto L
	}
	cM = hN
	cN = hO
	d = hP
M:
	kE = m.G1
	if kE == 0 {
		goto N
	}
	aN = aM
	ae = cM
	S = cN
	hU = Q
	E = ei
	K = cG
	L = cH
	G = ej
	W = cI
	H = ek
	I = cJ
	J = cK
	O = cL
	B = el
	C = em
	D = en
	F = eo
	aT = eg
O:
	kN = m.G1
	if kN == 0 {
		goto P
	}
Q:
	kO = m.G1
	hV = 0
	if base.B2i32(kO == hV)|base.B2i32(f == hV) != 0 {
		goto R
	}
	aK = aT
S:
	lz = m.G1
	if lz == 0 {
		goto T
	}
	eC = aN
U:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
W:
	mp = m.G1
	if mp != 0 {
		goto X
	}
	j6 = float64(2.299161e+06)
Y:
	cT = eC
	bK = j6
k:
	mq = m.G1
	if mq != 0 {
		goto Z
	}
	cU = d + 184
aa:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	cV = cU
ac:
	mu = m.G1
	if mu == 0 {
		goto ad
	}
ae:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
t:
	in = cV
	aL = bK
ag:
	nh = m.G1
	if nh == 0 {
		goto ah
	}
	c0 = in
ai:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(f == 4) != 0 {
		goto aj
	}
	c1 = c0
ak:
	nm = m.G1
	if nm == 0 {
		goto al
	}
	c2 = c1
am:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	bl = c2
ao:
	io = 1
	nr = m.G1
	if nr != 0 {
		goto ap
	}
	c3 = base.B2i32(bl&io == 0)
aq:
	ns = m.G1
	if c3|ns == 0 {
		a6 = bl >> (uint(io) % 32)
		goto ar
	}
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
	ip = W
at:
	a6 = ip
ar:
	nw = m.G1
	if nw == 0 {
		goto au
	}
	aC = bl
	eZ = c3
av:
	nx = m.G1
	if nx == 0 {
		goto aw
	}
	c4 = eZ
	bn = S
ax:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
	c5 = c4
az:
	nD = m.G1
	if nD == 0 {
		goto aA
	}
	b1 = c5
	bo = bn
e:
	nE = m.G1
	if nE == 0 {
		goto aB
	}
	iC = b1
aC:
	ai = aC
	b2 = iC
	a0 = bo
	af = a6
	ah = aL
f:
	nF = m.G1
	if nF == 0 {
		goto aD
	}
	c6 = b2
aE:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(f == 8) != 0 {
		goto aF
	}
	c7 = c6
aG:
	nK = m.G1
	if nK == 0 {
		goto aH
	}
	c8 = c7
aI:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(f == 9) != 0 {
		goto aJ
	}
	bp = c8
aK:
	iD = 1
	nP = m.G1
	if nP != 0 {
		goto aL
	}
	c9 = base.B2i32(bp&iD == 0)
aM:
	nQ = m.G1
	if c9|nQ == 0 {
		a7 = bp >> (uint(iD) % 32)
		goto aN
	}
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 10) != 0 {
		goto aO
	}
	iE = O
aP:
	a7 = iE
aN:
	nU = m.G1
	if nU == 0 {
		goto aQ
	}
	T = bp
	e1 = c9
aR:
	nV = m.G1
	if nV == 0 {
		goto aS
	}
	da = e1
	br = L
aT:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(f == 11) != 0 {
		goto aU
	}
	db = da
aV:
	n1 = m.G1
	if n1 == 0 {
		goto aW
	}
	bs = db
	bt = br
g:
	n2 = m.G1
	if n2 == 0 {
		goto aX
	}
	iS = ai
	iT = T
aY:
	aj = iS
	b3 = iT
	a1 = bs
	aU = bt
	Y = af
	Z = a7
	ac = ah
h:
	n3 = m.G1
	if n3 == 0 {
		goto aZ
	}
	dc = b3
a0:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(f == 12) != 0 {
		goto a1
	}
	dd = dc
a2:
	n8 = m.G1
	if n8 == 0 {
		goto a3
	}
	de = dd
a4:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
	bu = de
a6:
	iU = 1
	od = m.G1
	if od != 0 {
		goto a7
	}
	df = base.B2i32(bu&iU == 0)
a8:
	oe = m.G1
	if df|oe == 0 {
		a2 = bu >> (uint(iU) % 32)
		goto a9
	}
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	iV = aU
bb:
	a2 = iV
a9:
	oi = m.G1
	if oi == 0 {
		goto bc
	}
	U = bu
	e2 = df
bd:
	oj = m.G1
	if oj == 0 {
		goto be
	}
	dg = e2
	b4 = K
bf:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(f == 15) != 0 {
		goto bg
	}
	dh = dg
bh:
	op = m.G1
	if dh != 0 {
		goto bi
	}
	i7 = 1
bj:
	if i7 == 0 {
		aa = c
		ak = aj
		by = U
		aV = dh
		al = E
		aO = b4
		am = a2
		ab = G
		an = Y
		ao = H
		ap = I
		aF = J
		aq = Z
		ar = B
		as = C
		at = D
		au = F
		aB = ac
		goto c
	}
	bw = dh
	bx = b4
l:
	oq = m.G1
	if oq == 0 {
		goto bk
	}
	di = aj
	dj = U
	dk = bw
	dl = E
	dm = bx
	dn = a2
	do = G
	dp = Y
	dq = H
	dr = I
	ds = J
	dt = Z
	du = B
	dv = C
	dw = D
	dx = F
	eh = ac
u:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	ot = m.G1
	if ot == 0 {
		goto bn
	}
	i9 = di
	e3 = dj
	e4 = dk
	e5 = dl
	e6 = dm
	e7 = dn
	e8 = do
	e9 = dp
	fa = dq
	fb = dr
	fc = ds
	fd = dt
	fe = du
	ff = dv
	fg = dw
	fh = dx
	hF = eh
bo:
	ou = m.G1
	if ou == 0 {
		goto bp
	}
	dy = c
	dz = i9
bq:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 17) != 0 {
		goto br
	}
bs:
	oy = m.G1
	if oy == 0 {
		goto bt
	}
	ja = dy
	fi = dz
	fj = e3
	fk = e4
	fl = e5
	fm = e6
	fn = e7
	fo = e8
	fp = e9
	fq = fa
	fr = fb
	fs = fc
	ft = fd
	fu = fe
	fv = ff
	fw = fg
	fx = fh
	hG = hF
bu:
	oz = m.G1
	if oz == 0 {
		goto bv
	}
	dA = ja
bw:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 18) != 0 {
		goto bx
	}
by:
	oD = m.G1
	if oD == 0 {
		goto bz
	}
	jb = dA
	jc = fi
	fy = fj
	fz = fk
	fA = fl
	fB = fm
	fC = fn
	fD = fo
	fE = fp
	fF = fq
	fG = fr
	fH = fs
	fI = ft
	fJ = fu
	fK = fv
	fL = fw
	fM = fx
	hH = hG
bA:
	oE = m.G1
	if oE == 0 {
		goto bB
	}
	dB = jb
	dC = jc
bC:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(f == 19) != 0 {
		goto bD
	}
bE:
	oI = m.G1
	if oI == 0 {
		goto bF
	}
	jd = dB
	fN = dC
	fO = fy
	fP = fz
	fQ = fA
	fR = fB
	fS = fC
	fT = fD
	fU = fE
	fV = fF
	fW = fG
	fX = fH
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	hI = hH
bG:
	oJ = m.G1
	if oJ == 0 {
		goto bH
	}
	dD = jd
bI:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(f == 20) != 0 {
		goto bJ
	}
bK:
	oN = m.G1
	if oN == 0 {
		goto bL
	}
	je = dD
	jf = fN
	f3 = fO
	f4 = fP
	f5 = fQ
	f6 = fR
	f7 = fS
	f8 = fT
	f9 = fU
	ga = fV
	gb = fW
	gc = fX
	gd = fY
	ge = fZ
	gf = f0
	gg = f1
	gh = f2
	hJ = hI
bM:
	oO = m.G1
	if oO == 0 {
		goto bN
	}
	dE = je
	dF = jf
bO:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(f == 21) != 0 {
		goto bP
	}
bQ:
	oS = m.G1
	if oS == 0 {
		goto bR
	}
	jg = dE
	gi = dF
	gj = f3
	gk = f4
	gl = f5
	gm = f6
	gn = f7
	gp = f8
	gq = f9
	gr = ga
	gs = gb
	gt = gc
	gu = gd
	gv = ge
	gw = gf
	gx = gg
	gy = gh
	hK = hJ
bS:
	oT = m.G1
	if oT == 0 {
		goto bT
	}
	dG = jg
bU:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(f == 22) != 0 {
		goto bV
	}
bW:
	oX = m.G1
	if oX == 0 {
		goto bX
	}
	aa = dG
	ak = gi
	by = gj
	aV = gk
	al = gl
	aO = gm
	am = gn
	ab = gp
	an = gq
	ao = gr
	ap = gs
	aF = gt
	aq = gu
	ar = gv
	as = gw
	at = gx
	au = gy
	aB = hK
c:
	oY = m.G1
	if oY == 0 {
		goto bY
	}
	dH = by
bZ:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(f == 23) != 0 {
		goto b0
	}
	gz = dH
b1:
	o3 = m.G1
	if o3 != 0 {
		goto b2
	}
	dI = base.B2i32(gz&-3 == 0)
b3:
	o4 = m.G1
	if o4 == 0 {
		goto b4
	}
	dJ = dI
b5:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(f == 24) != 0 {
		goto b6
	}
	bz = dJ
b7:
	jh = 1
	o8 = m.G1
	if o8 != 0 {
		goto b8
	}
	dK = base.B2i32(bz&jh == 0)
b9:
	o9 = m.G1
	if dK|o9 == 0 {
		a3 = bz >> (uint(jh) % 32)
		goto ca
	}
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(f == 25) != 0 {
		goto cb
	}
	ji = aO
cc:
	a3 = ji
ca:
	pd = m.G1
	if pd == 0 {
		goto cd
	}
	R = bz
	gA = dK
ce:
	pe = m.G1
	if pe == 0 {
		goto cf
	}
	dL = gA
	b5 = aF
cg:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(f == 26) != 0 {
		goto ch
	}
	dM = dL
ci:
	pk = m.G1
	if dM != 0 {
		goto cj
	}
	ju = 1
ck:
	if ju == 0 {
		dQ = aa
		b6 = ak
		dR = R
		dS = dM
		dT = a3
		dU = b5
		goto m
	}
	bB = dM
	bC = b5
n:
	pl = m.G1
	if pl == 0 {
		goto cl
	}
	gB = R
	gC = bB
	gD = a3
	gE = bC
cm:
	pm = m.G1
	if pm == 0 {
		goto cn
	}
	dN = aa
	dO = ak
co:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(f == 27) != 0 {
		goto cp
	}
cq:
	pq = m.G1
	if pq == 0 {
		goto cr
	}
	jw = dN
	gF = dO
	gG = gB
	gH = gC
	gI = gD
	gJ = gE
cs:
	pr = m.G1
	if pr == 0 {
		goto ct
	}
	dP = jw
cu:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(f == 28) != 0 {
		goto cv
	}
cw:
	pv = m.G1
	if pv == 0 {
		goto cx
	}
	dQ = dP
	b6 = gF
	dR = gG
	dS = gH
	dT = gI
	dU = gJ
m:
	pw = m.G1
	if pw != 0 {
		goto cy
	}
	jx = b6
cz:
	b7 = jx
	gK = b6
	gL = dR
	gM = dS
	b8 = al
	bD = dT
	bE = am
	gN = ab
	b9 = an
	a8 = ao
	gO = ap
	gP = dU
	bF = aq
	ca = ar
	cb = as
	cc = at
	cd = au
	cE = aB
v:
	px = m.G1
	if px == 0 {
		goto cA
	}
	dV = gK
	dW = gL
	dX = gM
	ce = gN
	dY = gO
	dZ = gP
cB:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(f == 29) != 0 {
		goto cC
	}
	d0 = b7
cD:
	pC = m.G1
	if pC == 0 {
		goto cE
	}
	jz = d0
cF:
	jA = jz
	aG = dV
	aW = dW
	av = dX
	aw = b8
	jB = bD
	jC = bE
	cf = ce
	aX = b9
	d1 = a8
	aP = dY
	aQ = dZ
	jD = bF
	ax = ca
	ay = cb
	az = cc
	aA = cd
	ad = cE
cG:
	pD = m.G1
	if pD == 0 {
		goto cH
	}
	d2 = jA
	aR = jB
	aS = jC
	ag = jD
cI:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(f == 30) != 0 {
		goto cJ
	}
	d3 = d2
cK:
	pH = m.G1
	if pH == 0 {
		goto cL
	}
	d4 = d3
	d5 = aW
	aH = cf
	aI = aX
	d6 = d1
cM:
	pM = m.G1
	if pM == 0 {
		goto cN
	}
	d7 = d4
	gR = d6
cO:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(f == 31) != 0 {
		goto cP
	}
	jG = aG
cQ:
	jH = d7
	V = jG
	a5 = gR
cR:
	pQ = m.G1
	if pQ == 0 {
		goto cS
	}
	gT = jH
	aD = d5
	a9 = aR
	ba = aS
	d8 = aP
	bb = aQ
cT:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(f == 32) != 0 {
		goto cU
	}
	aE = av
cV:
	qu = m.G1
	if qu == 0 {
		goto cW
	}
	aJ = gT
	bH = e
	bd = aD
	bI = d8
cX:
	qA = m.G1
	if qA == 0 {
		goto cY
	}
cZ:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(f == 33) != 0 {
		goto c0
	}
o:
	qD = m.G1
	if qD == 0 {
		goto c1
	}
	g2 = aJ
c2:
	qE = m.G1
	if qE == 0 {
		goto c3
	}
	ea = g2
c4:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(f == 34) != 0 {
		goto c5
	}
	eb = ea
c6:
	qK = m.G1
	if eb != 0 {
		goto c7
	}
	j0 = 1
c8:
	if j0 == 0 {
		ec = eb
		ck = aE
		goto p
	}
	cj = eb
q:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(f == 35) != 0 {
		goto c9
	}
	j1 = aE
da:
	ec = cj
	ck = j1
p:
	qO = m.G1
	if qO == 0 {
		goto db
	}
	j2 = ec
	j3 = V
	g3 = bH
	g4 = bd
	g5 = ck
	g6 = aw
	g7 = a9
	g8 = ba
	g9 = aH
	ha = aI
	hb = a5
	hc = bI
	hd = bb
	he = ag
	hf = ax
	hg = ay
	hh = az
	hi = aA
	hL = ad
dc:
	qP = m.G1
	if qP == 0 {
		goto dd
	}
	ed = j2
	ee = j3
de:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(f == 36) != 0 {
		goto df
	}
dg:
	qT = m.G1
	if qT == 0 {
		goto dh
	}
	j4 = ed
	hj = ee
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
	hy = hh
	hz = hi
	hM = hL
di:
	qU = m.G1
	if qU == 0 {
		goto dj
	}
	ef = j4
dk:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(f == 37) != 0 {
		goto dl
	}
dm:
	qY = m.G1
	if qY == 0 {
		goto dn
	}
	cl = ef
	cm = hj
	cn = hk
	co = hl
	cp = hm
	cq = hn
	cr = ho
	cs = hp
	ct = hq
	cu = hr
	cv = hs
	cw = ht
	cx = hu
	cy = hv
	cz = hw
	cA = hx
	cB = hy
	cC = hz
	cF = hM
i:
	qZ = m.G1
	if qZ == 0 {
		goto do
	}
	hA = cl
dp:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 38) != 0 {
		goto dq
	}
dr:
	q3 = m.G1
	if q3 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 84
	kb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(N)))
	kd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(N)+16))
	kh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	rd = *(*float64)(unsafe.Add(a, uint32(N)+24))
	ki = *(*int32)(unsafe.Add(a, uint32(N)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(N)+36))
	kk = *(*int32)(unsafe.Add(a, uint32(N)+40))
	kl = *(*int32)(unsafe.Add(a, uint32(N)+44))
	km = *(*int32)(unsafe.Add(a, uint32(N)+48))
	kn = *(*int32)(unsafe.Add(a, uint32(N)+52))
	ko = *(*int32)(unsafe.Add(a, uint32(N)+56))
	kp = *(*int32)(unsafe.Add(a, uint32(N)+60))
	kq = *(*int32)(unsafe.Add(a, uint32(N)+64))
	kr = *(*int32)(unsafe.Add(a, uint32(N)+68))
	ks = *(*int32)(unsafe.Add(a, uint32(N)+72))
	kt = *(*int32)(unsafe.Add(a, uint32(N)+76))
	ku = *(*int32)(unsafe.Add(a, uint32(N)+80))
	c = kc
	aM = kd
	e = ke
	hN = kf
	hO = kg
	hP = kh
	ei = ku
	cG = ki
	cH = kj
	ej = kk
	cI = kl
	ek = km
	cJ = kn
	cK = ko
	cL = kp
	el = kq
	em = kr
	en = ks
	eo = kt
	eg = rd
	goto I
a:
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = z
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 4
	q9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = g
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = d
	*(*float64)(unsafe.Add(a, uint32(P)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = l
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc + 84
	m.StepsLeft = b
	return 0
J:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	f = kB
	goto K
L:
	kD = m.G0
	hQ = kD - 192
	m.G0 = hQ
	hR = 0
	cM = hR
	cN = base.B2i32(c < hR)
	d = hQ
	goto M
N:
	if cN != 0 {
		di = aM
		dj = cM
		dk = cN
		dl = ei
		dm = cG
		dn = cH
		do = ej
		dp = cI
		dq = ek
		dr = cJ
		ds = cK
		dt = cL
		du = el
		dv = em
		dw = en
		dx = eo
		eh = eg
		goto u
	}
	bL = 2
	if c != 0 {
		goto dt
	}
	bM = cM
	ep = bL
du:
	if uint32(c) <= uint32(bM) {
		eq = bL
		bN = bM
		goto dv
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bM<<2+aM)))
	eq = kG
	bN = bM + 1
dv:
	if uint32(c) <= uint32(bN) {
		goto dw
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bN<<2+aM)))
	er = kH
	bO = bN + 1
dx:
	if uint32(c) <= uint32(bO) {
		goto dy
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bO<<2+aM)))
	es = kI
	bP = bO + 1
dz:
	if uint32(c) <= uint32(bP) {
		goto dA
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bP<<2+aM)))
	et = kJ
	bQ = bP + 1
dB:
	if uint32(c) <= uint32(bQ) {
		goto dC
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bQ<<2+aM)))
	eu = kK
	bf = bQ + 1
dD:
	if uint32(c) <= uint32(bf) {
		goto dE
	}
	hS = bf << 2
	kL = *(*int32)(unsafe.Add(a, uint32(hS+aM)))
	cO = bf + 1
	hT = hS
	ev = kL
dF:
	kM = base.B2i32(c != cO)
	if c != cO {
		di = kM
		dj = cO
		dk = hT
		dl = ev
		dm = cG
		dn = cH
		do = eq
		dp = cI
		dq = ep
		dr = cJ
		ds = cK
		dt = cL
		du = es
		dv = er
		dw = et
		dx = eu
		eh = eg
		goto u
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bg
	ew = 1
	aN = ew
	ae = bg
	S = bg
	hU = c - ew
	E = ev
	K = c
	L = bg
	G = eq
	W = bg
	H = ep
	I = ew
	J = -9423
	O = bg
	B = es
	C = er
	D = et
	F = eu
	aT = float64(2.299161e+06)
	goto O
dt:
	kF = *(*int32)(unsafe.Add(a, uint32(aM)))
	bM = 1
	ep = kF
	goto du
dw:
	er = 2
	bO = bN
	goto dx
dy:
	es = bL
	bP = bO
	goto dz
dA:
	et = 2
	bQ = bP
	goto dB
dC:
	eu = bL
	bf = bQ
	goto dD
dE:
	cO = bf
	hT = bf
	ev = bL
	goto dF
P:
	switch hU {
	case 0:
		b7 = c
		gK = aN
		gL = ae
		gM = S
		b8 = E
		bD = K
		bE = L
		gN = G
		b9 = W
		a8 = H
		gO = I
		gP = J
		bF = O
		ca = B
		cb = C
		cc = D
		cd = F
		cE = aT
		goto v
	case 1:
		aa = c
		ak = aN
		by = ae
		aV = S
		al = E
		aO = K
		am = L
		ab = G
		an = W
		ao = H
		ap = I
		aF = J
		aq = O
		ar = B
		as = C
		at = D
		au = F
		aB = aT
		goto c
	case 2:
		aj = aN
		b3 = ae
		a1 = S
		aU = L
		Y = W
		Z = O
		ac = aT
		goto h
	case 3:
		ai = aN
		b2 = ae
		a0 = S
		af = W
		ah = aT
		goto f
	case 4:
		in = aN
		aL = aT
		goto ag
	case 5:
		cT = aN
		bK = aT
		goto k
	case 6:
	default:
		jA = c
		aG = aN
		aW = ae
		av = S
		aw = E
		jB = K
		jC = L
		cf = G
		aX = W
		d1 = H
		aP = I
		aQ = J
		jD = O
		ax = B
		ay = C
		az = D
		aA = F
		ad = aT
		goto cG
	}
	goto Q
R:
	hW = 0
	kP = m.G1
	if kP == 2 {
		goto dG
	}
	X = E
	hX = hW
	be = float64(0)
dH:
	kW = m.G1
	if kW == 2 {
		goto dI
	}
	bh = hW
dJ:
	k3 = m.G1
	if k3 != 0 {
		goto dK
	}
	ey = base.B2i32(X == 0)
dL:
	k4 = m.G1
	if k4 == 0 {
		goto dM
	}
	ez = ey
dN:
	k6 = m.G1
	h0 = 0
	if base.B2i32(k6 == h0)|base.B2i32(bh == h0) != 0 {
		goto dO
	}
dP:
	k8 = m.G1
	if k8 == 0 {
		goto dQ
	}
	h1 = ez
dR:
	k9 = m.G1
	if k9 == 0 {
		goto dS
	}
	bi = h1
dT:
	lb = m.G1
	if lb == 0 {
		goto dU
	}
dV:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(bh == 1) != 0 {
		goto dW
	}
	hB = be
dX:
	le = m.G1
	if le == 0 {
		goto dY
	}
	hC = hB
dZ:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(bh == 2) != 0 {
		goto d0
	}
	hD = hC
d1:
	lh = m.G1
	if lh == 0 {
		goto d2
	}
	hE = hD
d3:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bh == 3) != 0 {
		goto d4
	}
d5:
	lk = m.G1
	if lk == 0 {
		goto d6
	}
	j5 = hE
d7:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(bh == 4) != 0 {
		goto d8
	}
	h4 = X
d9:
	lo = m.G1
	if lo == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ly = m.G1
	if ly == 1 {
		g = c
		h = aN
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aT
		z = 0
		goto a
	}
	aK = bJ
	goto S
dG:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 16
	kT = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(ex)))
	kV = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	re = *(*float64)(unsafe.Add(a, uint32(ex)+8))
	X = kU
	hX = kV
	be = re
	goto dH
d:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = bS
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = X
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = bR
	*(*float64)(unsafe.Add(a, uint32(eA)+8)) = cD
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 16
	bJ = float64(0)
	goto b
dI:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	bh = k2
	goto dJ
dK:
	ey = hX
	goto dL
dM:
	if ey == 0 {
		goto eb
	}
ec:
	hY = 0
	hZ = base.B2i32(X&1 == hY)
	if hZ == hY {
		goto ed
	}
	ez = hZ
	goto dN
eb:
	k5 = base.B2i32(X&3 == 0)
	if X&3 == 0 {
		h1 = k5
		goto dR
	}
	goto ec
ed:
	bJ = base.F64_convert_i32_s(X >> 1)
	goto b
dO:
	m.StepsLeft = b - 1
	Fn4005(m, X, 16798824)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		bR = ez
		cD = be
		bS = 0
		goto d
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	la = *(*int32)(unsafe.Add(a, uint32(X)))
	bi = la&31 - 4
	goto dT
dU:
	switch bi {
	case 0:
		goto ee
	case 1:
		hE = be
		goto d3
	default:
		j5 = be
		goto d7
	case 6:
	case 11:
		hC = be
		goto dZ
	}
	goto dV
ee:
	rf = *(*float64)(unsafe.Add(a, uint32(X+12)))
	bJ = rf
	goto b
dW:
	m.StepsLeft = b - 1
	rg = Fn3269(m, X)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	ld = m.G1
	if ld == h2 {
		bR = bi
		cD = be
		bS = h2
		goto d
	}
	hB = rg
	goto dX
dY:
	bJ = hB
	goto b
d0:
	m.StepsLeft = b - 1
	rh = Fn6084(m, X)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		bR = bi
		cD = hC
		bS = 2
		goto d
	}
	hD = rh
	goto d1
d2:
	bJ = hD
	goto b
d4:
	m.StepsLeft = b - 1
	Fn4005(m, X, 16798824)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		bR = bi
		cD = hE
		bS = 3
		goto d
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	h3 = 4
	m.StepsLeft = b - 1
	lm = Fn6063(m, X, h3, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		bR = bi
		cD = j5
		bS = h3
		goto d
	}
	h4 = lm
	goto d9
ea:
	ri = *(*float64)(unsafe.Add(a, uint32(h4+12)))
	bJ = ri
	goto b
T:
	h5 = base.F64_ne(aK, aK)
	if h5 != 0 {
		eB = h5
		goto w
	}
	h6 = base.F64_eq(base.F64_abs(aK), math.Float64frombits(uint64(0x7ff0000000000000)))
	if h6 != 0 {
		cT = h6
		bK = aK
		goto k
	}
	h7 = base.F64_lt(aK, float64(2.298874e+06))
	if h7 != 0 {
		eB = h7
		goto w
	}
	h8 = base.B2i32(base.F64_gt(aK, float64(2.426355e+06)) == 0)
	if base.F64_gt(aK, float64(2.426355e+06)) == 0 {
		cT = h8
		bK = aK
		goto k
	}
	eB = h8
w:
	eC = eB
	goto U
V:
	bT = 0
	lB = m.G1
	if lB == 2 {
		goto ef
	}
	bV = 16898402
	bj = bT
	h9 = bT
	ia = bT
	eD = bT
eg:
	lL = m.G1
	if lL == 2 {
		goto eh
	}
	cP = bT
ei:
	lS = m.G1
	if lS == 0 {
		goto ej
	}
	eE = h9
	aY = ia
ek:
	lW = m.G1
	if lW == 0 {
		goto el
	}
	cQ = eE
em:
	lX = m.G1
	ic = 0
	if base.B2i32(lX == ic)|base.B2i32(cP == ic) != 0 {
		goto en
	}
	cR = cQ
eo:
	l3 = m.G1
	if l3 == 0 {
		goto ep
	}
	cS = eD
eq:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(cP == 1) != 0 {
		goto er
	}
	eF = bj
es:
	l8 = m.G1
	if l8 == 0 {
		goto et
	}
	eG = bV
	eH = eF
	eI = cR
eu:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(cP == 2) != 0 {
		goto ev
	}
x:
	me = m.G1
	if me == 0 {
		goto ew
	}
y:
	ig = 1
	mo = m.G1
	if mo == ig {
		g = c
		h = eC
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aK
		z = ig
		goto a
	}
	goto W
ef:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 20
	lF = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(bU)))
	lH = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = lG
	bj = lK
	h9 = lH
	ia = lI
	eD = lJ
	goto eg
r:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = eN
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = eJ
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = eM
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 20
	goto y
eh:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	cP = lR
	goto ei
ej:
	lT = m.G0
	ib = lT - 16
	m.G0 = ib
	m.StepsLeft = b - 1
	lU = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	eE = base.B2i32(lV&-3 == 0)
	aY = ib
	goto ek
el:
	if eE != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bj
	cQ = aY + 8
	goto em
en:
	m.StepsLeft = b - 1
	lY = Fn8798(m, cQ)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		eJ = bV
		eK = bj
		eL = cQ
		eM = eD
		eN = 0
		goto r
	}
	cR = lY
	goto eo
ep:
	l4 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	cS = l4
	goto eq
er:
	m.StepsLeft = b - 1
	l6 = Fn3969(m, 0, cR, cS, bV, bj)
	a = m.M
	b = m.StepsLeft
	id = 1
	l7 = m.G1
	if l7 == id {
		eJ = bV
		eK = bj
		eL = cR
		eM = cS
		eN = id
		goto r
	}
	eF = l6
	goto es
et:
	l9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = eF
	ma = *(*int32)(unsafe.Add(a, _consts[2]))
	eG = l9
	eH = ma
	eI = aY + 12
	goto eu
ev:
	ie = 1
	m.StepsLeft = b - 1
	mc = Fn8681(m, eG, eH, ie, eI)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == ie {
		eJ = eG
		eK = eH
		eL = eI
		eM = cS
		eN = 2
		goto r
	}
	goto x
ew:
	m.G0 = aY + 16
	goto y
X:
	j6 = aK
	goto Y
Z:
	cU = cT
	goto aa
ab:
	m.StepsLeft = b - 1
	ms = Fn375(m, F, cU)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		g = c
		h = cU
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = bK
		z = 2
		goto a
	}
	cV = ms
	goto ac
ad:
	if cV != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 0
	goto ae
af:
	bX = 0
	mw = m.G1
	if mw == 2 {
		goto ex
	}
	bZ = 16898457
	bk = bX
	ih = bX
	ii = bX
	eO = bX
ey:
	mG = m.G1
	if mG == 2 {
		goto ez
	}
	cW = bX
eA:
	mN = m.G1
	if mN == 0 {
		goto eB
	}
	eP = ih
	aZ = ii
eC:
	mR = m.G1
	if mR == 0 {
		goto eD
	}
	cX = eP
eE:
	mS = m.G1
	ik = 0
	if base.B2i32(mS == ik)|base.B2i32(cW == ik) != 0 {
		goto eF
	}
	cY = cX
eG:
	mV = m.G1
	if mV == 0 {
		goto eH
	}
	cZ = eO
eI:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(cW == 1) != 0 {
		goto eJ
	}
	eQ = bk
eK:
	m0 = m.G1
	if m0 == 0 {
		goto eL
	}
	eR = bZ
	eS = eQ
	eT = cY
eM:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(cW == 2) != 0 {
		goto eN
	}
z:
	m6 = m.G1
	if m6 == 0 {
		goto eO
	}
A:
	ng = m.G1
	if ng == 1 {
		g = c
		h = cV
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = bK
		z = 3
		goto a
	}
	goto t
ex:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 20
	mA = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(bY)))
	mC = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	mE = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = mB
	bk = mF
	ih = mC
	ii = mD
	eO = mE
	goto ey
s:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = eY
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 4
	nc = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = eU
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = eX
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 20
	goto A
ez:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cW = mM
	goto eA
eB:
	mO = m.G0
	ij = mO - 16
	m.G0 = ij
	m.StepsLeft = b - 1
	mP = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eP = base.B2i32(mQ&-3 == 0)
	aZ = ij
	goto eC
eD:
	if eP != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bk
	cX = aZ + 8
	goto eE
eF:
	m.StepsLeft = b - 1
	mT = Fn8798(m, cX)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		eU = bZ
		eV = bk
		eW = cX
		eX = eO
		eY = 0
		goto s
	}
	cY = mT
	goto eG
eH:
	mW = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cZ = mW
	goto eI
eJ:
	m.StepsLeft = b - 1
	mY = Fn3969(m, 0, cY, cZ, bZ, bk)
	a = m.M
	b = m.StepsLeft
	il = 1
	mZ = m.G1
	if mZ == il {
		eU = bZ
		eV = bk
		eW = cY
		eX = cZ
		eY = il
		goto s
	}
	eQ = mY
	goto eK
eL:
	m1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eQ
	m2 = *(*int32)(unsafe.Add(a, _consts[2]))
	eR = m1
	eS = m2
	eT = aZ + 12
	goto eM
eN:
	im = 1
	m.StepsLeft = b - 1
	m4 = Fn8681(m, eR, eS, im, eT)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == im {
		eU = eR
		eV = eS
		eW = eT
		eX = cZ
		eY = 2
		goto s
	}
	goto z
eO:
	m.G0 = aZ + 16
	goto A
ah:
	ni = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = ni
	goto ai
aj:
	m.StepsLeft = b - 1
	nk = Fn6044(m, D, c0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = c
		h = c0
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aL
		z = 4
		goto a
	}
	c1 = nk
	goto ak
al:
	nn = base.B2i32(c1&-3 == 0)
	if c1&-3 == 0 {
		i9 = nn
		e3 = ae
		e4 = S
		e5 = E
		e6 = K
		e7 = L
		e8 = G
		e9 = W
		fa = H
		fb = I
		fc = J
		fd = O
		fe = B
		ff = C
		fg = D
		fh = F
		hF = aL
		goto bo
	}
	c2 = d + 188
	goto am
an:
	m.StepsLeft = b - 1
	np = Fn376(m, D, c2)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		g = c
		h = c2
		i = e
		j = ae
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aL
		z = 5
		goto a
	}
	bl = np
	goto ao
ap:
	c3 = ae
	goto aq
as:
	m.StepsLeft = b - 1
	nu = Fn5870(m, bl)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		g = c
		h = bl
		i = e
		j = c3
		k = S
		l = E
		n = K
		o = L
		p = G
		q = W
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aL
		z = 6
		goto a
	}
	ip = nu
	goto at
au:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+188))
	aC = iq
	eZ = base.B2i32(iq == 0)
	goto av
aw:
	if eZ != 0 {
		goto B
	}
	if aC&3 != 0 {
		goto B
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aC)))
	bm = S
	iv = ny & 31
eP:
	iw = iv - 10
	switch iw {
	case 0:
		b1 = iw
		bo = bm
		goto e
	default:
	case 5:
		goto eQ
	case 11:
		goto eR
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 1
	nz = *(*int32)(unsafe.Add(a, _consts[4]))
	c4 = d + 160
	bn = nz
	goto ax
eQ:
	iy = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	iz = base.B2i32(iy != 1)
	if iy != 1 {
		b1 = iz
		bo = bm
		goto e
	}
	ai = 1
	b2 = iz
	a0 = bm
	af = a6
	ah = aL
	goto f
eR:
	ix = base.B2i32(2 <= uint32(aC))
	if 2 <= uint32(aC) {
		b1 = ix
		bo = bm
		goto e
	}
	ai = 1
	b2 = ix
	a0 = bm
	af = a6
	ah = aL
	goto f
B:
	ir = base.I32_rotl(aC, int32(31))
	is = base.B2i32(5 < uint32(ir))
	it = 1
	if it<<(uint(ir)%32)&43 != 0 {
		goto eT
	}
	iu = it
eU:
	if iu == 0 {
		goto eS
	}
	bm = is
	iv = aC&1 | 20
	goto eP
eT:
	iu = is
	goto eU
ay:
	iA = 1
	m.StepsLeft = b - 1
	nB = Fn8594(m, aC, bn, iA, c4)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == iA {
		g = c
		h = aC
		i = e
		j = c4
		k = bn
		l = E
		n = K
		o = L
		p = G
		q = a6
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = aL
		z = 7
		goto a
	}
	c5 = nB
	goto az
aA:
	iB = base.B2i32(c5 == 0)
	if c5 == 0 {
		b1 = iB
		bo = bn
		goto e
	}
	ai = 1
	b2 = iB
	a0 = bn
	af = a6
	ah = aL
	goto f
aB:
	rj = *(*float64)(unsafe.Add(a, _consts[5]))
	e0 = base.F64_lt(rj, base.F64_convert_i32_u(c))
	if e0 != 0 {
		ja = c
		fi = aC
		fj = e0
		fk = bo
		fl = E
		fm = K
		fn = L
		fo = G
		fp = a6
		fq = H
		fr = I
		fs = J
		ft = O
		fu = B
		fv = C
		fw = D
		fx = F
		hG = aL
		goto bu
	}
	iC = e0
	goto aC
aD:
	nG = *(*int32)(unsafe.Add(a, _consts[3]))
	c6 = nG
	goto aE
aF:
	m.StepsLeft = b - 1
	nI = Fn6044(m, B, c6)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		g = c
		h = ai
		i = e
		j = c6
		k = a0
		l = E
		n = K
		o = L
		p = G
		q = af
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = ah
		z = 8
		goto a
	}
	c7 = nI
	goto aG
aH:
	nL = base.B2i32(c7&-3 == 0)
	if c7&-3 == 0 {
		jb = c
		jc = ai
		fy = nL
		fz = a0
		fA = E
		fB = K
		fC = L
		fD = G
		fE = af
		fF = H
		fG = I
		fH = J
		fI = O
		fJ = B
		fK = C
		fL = D
		fM = F
		hH = ah
		goto bA
	}
	c8 = d + 188
	goto aI
aJ:
	m.StepsLeft = b - 1
	nN = Fn377(m, B, c8)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		g = c
		h = ai
		i = e
		j = c8
		k = a0
		l = E
		n = K
		o = L
		p = G
		q = af
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = ah
		z = 9
		goto a
	}
	bp = nN
	goto aK
aL:
	c9 = a0
	goto aM
aO:
	m.StepsLeft = b - 1
	nS = Fn5870(m, bp)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		g = c
		h = ai
		i = e
		j = bp
		k = c9
		l = E
		n = K
		o = L
		p = G
		q = af
		r = H
		s = I
		t = J
		u = O
		v = B
		w = C
		x = D
		y = F
		A = ah
		z = 10
		goto a
	}
	iE = nS
	goto aP
aQ:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+188))
	T = iF
	e1 = base.B2i32(iF == 0)
	goto aR
aS:
	if e1 != 0 {
		goto C
	}
	if T&3 != 0 {
		goto C
	}
	nW = *(*int32)(unsafe.Add(a, uint32(T)))
	bq = L
	iK = nW & 31
eV:
	iL = iK - 10
	switch iL {
	case 0:
		bs = iL
		bt = bq
		goto g
	default:
	case 5:
		goto eW
	case 11:
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	nX = *(*int32)(unsafe.Add(a, _consts[4]))
	da = d + 144
	br = nX
	goto aT
eW:
	iN = *(*int32)(unsafe.Add(a, uint32(T+12)))
	iO = base.B2i32(iN != 1)
	if iN != 1 {
		bs = iO
		bt = bq
		goto g
	}
	aj = ai
	b3 = T
	a1 = iO
	aU = bq
	Y = af
	Z = a7
	ac = ah
	goto h
eX:
	iM = base.B2i32(2 <= uint32(T))
	if 2 <= uint32(T) {
		bs = iM
		bt = bq
		goto g
	}
	aj = ai
	b3 = T
	a1 = iM
	aU = bq
	Y = af
	Z = a7
	ac = ah
	goto h
C:
	iG = base.I32_rotl(T, int32(31))
	iH = base.B2i32(5 < uint32(iG))
	iI = 1
	if iI<<(uint(iG)%32)&43 != 0 {
		goto eZ
	}
	iJ = iI
e0:
	if iJ == 0 {
		goto eY
	}
	bq = iH
	iK = T&1 | 20
	goto eV
eZ:
	iJ = iH
	goto e0
aU:
	iP = 1
	m.StepsLeft = b - 1
	nZ = Fn8594(m, T, br, iP, da)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == iP {
		g = c
		h = ai
		i = e
		j = T
		k = da
		l = E
		n = K
		o = br
		p = G
		q = af
		r = H
		s = I
		t = J
		u = a7
		v = B
		w = C
		x = D
		y = F
		A = ah
		z = 11
		goto a
	}
	db = nZ
	goto aV
aW:
	iQ = base.B2i32(db == 0)
	if db == 0 {
		bs = iQ
		bt = br
		goto g
	}
	aj = ai
	b3 = T
	a1 = iQ
	aU = br
	Y = af
	Z = a7
	ac = ah
	goto h
aX:
	iR = base.B2i32(5 <= uint32(c))
	if 5 <= uint32(c) {
		jd = c
		fN = T
		fO = iR
		fP = bs
		fQ = E
		fR = K
		fS = bt
		fT = G
		fU = af
		fV = H
		fW = I
		fX = J
		fY = a7
		fZ = B
		f0 = C
		f1 = D
		f2 = F
		hI = ah
		goto bG
	}
	iS = T
	iT = iR
	goto aY
aZ:
	n4 = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = n4
	goto a0
a1:
	m.StepsLeft = b - 1
	n6 = Fn6044(m, C, dc)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == 1 {
		g = c
		h = aj
		i = e
		j = dc
		k = a1
		l = E
		n = K
		o = aU
		p = G
		q = Y
		r = H
		s = I
		t = J
		u = Z
		v = B
		w = C
		x = D
		y = F
		A = ac
		z = 12
		goto a
	}
	dd = n6
	goto a2
a3:
	n9 = base.B2i32(dd&-3 == 0)
	if dd&-3 == 0 {
		je = c
		jf = aj
		f3 = n9
		f4 = a1
		f5 = E
		f6 = K
		f7 = aU
		f8 = G
		f9 = Y
		ga = H
		gb = I
		gc = J
		gd = Z
		ge = B
		gf = C
		gg = D
		gh = F
		hJ = ac
		goto bM
	}
	de = d + 188
	goto a4
a5:
	m.StepsLeft = b - 1
	ob = Fn378(m, C, de)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		g = c
		h = aj
		i = e
		j = de
		k = a1
		l = E
		n = K
		o = aU
		p = G
		q = Y
		r = H
		s = I
		t = J
		u = Z
		v = B
		w = C
		x = D
		y = F
		A = ac
		z = 13
		goto a
	}
	bu = ob
	goto a6
a7:
	df = a1
	goto a8
ba:
	m.StepsLeft = b - 1
	og = Fn5870(m, bu)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		g = c
		h = aj
		i = e
		j = bu
		k = df
		l = E
		n = K
		o = aU
		p = G
		q = Y
		r = H
		s = I
		t = J
		u = Z
		v = B
		w = C
		x = D
		y = F
		A = ac
		z = 14
		goto a
	}
	iV = og
	goto bb
bc:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+188))
	U = iW
	e2 = base.B2i32(iW == 0)
	goto bd
be:
	if e2 != 0 {
		goto D
	}
	if U&3 != 0 {
		goto D
	}
	ok = *(*int32)(unsafe.Add(a, uint32(U)))
	bv = K
	i1 = ok & 31
e1:
	i2 = i1 - 10
	switch i2 {
	case 0:
		bw = i2
		bx = bv
		goto l
	default:
	case 5:
		goto e2
	case 11:
		goto e3
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	ol = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = d + 128
	b4 = ol
	goto bf
e2:
	i4 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	i5 = base.B2i32(i4 != 1)
	if i4 != 1 {
		bw = i5
		bx = bv
		goto l
	}
	aa = c
	ak = aj
	by = U
	aV = i5
	al = E
	aO = bv
	am = a2
	ab = G
	an = Y
	ao = H
	ap = I
	aF = J
	aq = Z
	ar = B
	as = C
	at = D
	au = F
	aB = ac
	goto c
e3:
	i3 = base.B2i32(uint32(U) < 2)
	if uint32(U) < 2 {
		aa = c
		ak = aj
		by = U
		aV = i3
		al = E
		aO = bv
		am = a2
		ab = G
		an = Y
		ao = H
		ap = I
		aF = J
		aq = Z
		ar = B
		as = C
		at = D
		au = F
		aB = ac
		goto c
	}
	bw = i3
	bx = bv
	goto l
D:
	iX = base.I32_rotl(U, int32(31))
	iY = base.B2i32(5 < uint32(iX))
	iZ = 1
	if iZ<<(uint(iX)%32)&43 != 0 {
		goto e5
	}
	i0 = iZ
e6:
	if i0 == 0 {
		goto e4
	}
	bv = iY
	i1 = U&1 | 20
	goto e1
e5:
	i0 = iY
	goto e6
bg:
	i6 = 1
	m.StepsLeft = b - 1
	on = Fn8594(m, U, b4, i6, dg)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == i6 {
		g = c
		h = aj
		i = e
		j = U
		k = dg
		l = E
		n = b4
		o = a2
		p = G
		q = Y
		r = H
		s = I
		t = J
		u = Z
		v = B
		w = C
		x = D
		y = F
		A = ac
		z = 15
		goto a
	}
	dh = on
	goto bh
bi:
	i7 = op
	goto bj
bk:
	i8 = base.B2i32(4 <= uint32(c))
	if 4 <= uint32(c) {
		jg = c
		gi = U
		gj = i8
		gk = bw
		gl = E
		gm = bx
		gn = a2
		gp = G
		gq = Y
		gr = H
		gs = I
		gt = J
		gu = Z
		gv = B
		gw = C
		gx = D
		gy = F
		hK = ac
		goto bS
	}
	aa = c
	ak = U
	by = i8
	aV = bw
	al = E
	aO = bx
	am = a2
	ab = G
	an = Y
	ao = H
	ap = I
	aF = J
	aq = Z
	ar = B
	as = C
	at = D
	au = F
	aB = ac
	goto c
bl:
	m.StepsLeft = b - 1
	Fn8570(m, c, 0, 7)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		g = c
		h = di
		i = e
		j = dj
		k = dk
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = dq
		s = dr
		t = ds
		u = dt
		v = du
		w = dv
		x = dw
		y = dx
		A = eh
		z = 16
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16891858
	ov = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = d + 32
	dz = ov
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3962(m, dz, 16968688, dy)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		g = dy
		h = dz
		i = e
		j = e3
		k = e4
		l = e5
		n = e6
		o = e7
		p = e8
		q = e9
		r = fa
		s = fb
		t = fc
		u = fd
		v = fe
		w = ff
		x = fg
		y = fh
		A = hF
		z = 17
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	oA = *(*int32)(unsafe.Add(a, _consts[6]))
	dA = oA
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3962(m, dA, 16840648, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		g = dA
		h = fi
		i = e
		j = fj
		k = fk
		l = fl
		n = fm
		o = fn
		p = fo
		q = fp
		r = fq
		s = fr
		t = fs
		u = ft
		v = fu
		w = fv
		x = fw
		y = fx
		A = hG
		z = 18
		goto a
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16867677
	oF = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = d + 48
	dC = oF
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3962(m, dC, 16968688, dB)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		g = dB
		h = dC
		i = e
		j = fy
		k = fz
		l = fA
		n = fB
		o = fC
		p = fD
		q = fE
		r = fF
		s = fG
		t = fH
		u = fI
		v = fJ
		w = fK
		x = fL
		y = fM
		A = hH
		z = 19
		goto a
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	oK = *(*int32)(unsafe.Add(a, _consts[6]))
	dD = oK
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn3962(m, dD, 16840648, 0)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		g = dD
		h = fN
		i = e
		j = fO
		k = fP
		l = fQ
		n = fR
		o = fS
		p = fT
		q = fU
		r = fV
		s = fW
		t = fX
		u = fY
		v = fZ
		w = f0
		x = f1
		y = f2
		A = hI
		z = 20
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 16820076
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = d - -64
	dF = oP
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3962(m, dF, 16968688, dE)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		g = dE
		h = dF
		i = e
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
		w = gf
		x = gg
		y = gh
		A = hJ
		z = 21
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	oU = *(*int32)(unsafe.Add(a, _consts[6]))
	dG = oU
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3962(m, dG, 16840648, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		g = dG
		h = gi
		i = e
		j = gj
		k = gk
		l = gl
		n = gm
		o = gn
		p = gp
		q = gq
		r = gr
		s = gs
		t = gt
		u = gu
		v = gv
		w = gw
		x = gx
		y = gy
		A = hK
		z = 22
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	oZ = *(*int32)(unsafe.Add(a, _consts[3]))
	dH = oZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	o1 = Fn6044(m, ab, dH)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		g = aa
		h = ak
		i = e
		j = dH
		k = aV
		l = al
		n = aO
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = aF
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 23
		goto a
	}
	gz = o1
	goto b1
b2:
	dI = gz
	goto b3
b4:
	if dI != 0 {
		gB = dI
		gC = aV
		gD = aO
		gE = aF
		goto cm
	}
	dJ = d + 188
	goto b5
b6:
	m.StepsLeft = b - 1
	o6 = Fn347(m, ab, dJ)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		g = aa
		h = ak
		i = e
		j = dJ
		k = aV
		l = al
		n = aO
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = aF
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 24
		goto a
	}
	bz = o6
	goto b7
b8:
	dK = aV
	goto b9
cb:
	m.StepsLeft = b - 1
	pb = Fn5870(m, bz)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == 1 {
		g = aa
		h = ak
		i = e
		j = bz
		k = dK
		l = al
		n = aO
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = aF
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 25
		goto a
	}
	ji = pb
	goto cc
cd:
	jj = *(*int32)(unsafe.Add(a, uint32(d)+188))
	R = jj
	gA = base.B2i32(jj == 0)
	goto ce
cf:
	if gA != 0 {
		goto E
	}
	if R&3 != 0 {
		goto E
	}
	pf = *(*int32)(unsafe.Add(a, uint32(R)))
	bA = aF
	jo = pf & 31
e7:
	jp = jo - 10
	switch jp {
	case 0:
		bB = jp
		bC = bA
		goto n
	default:
	case 5:
		goto e8
	case 11:
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	pg = *(*int32)(unsafe.Add(a, _consts[4]))
	dL = d + 112
	b5 = pg
	goto cg
e8:
	jr = *(*int32)(unsafe.Add(a, uint32(R+12)))
	js = base.B2i32(jr != 1)
	if jr != 1 {
		bB = js
		bC = bA
		goto n
	}
	dQ = aa
	b6 = ak
	dR = R
	dS = js
	dT = a3
	dU = bA
	goto m
e9:
	jq = base.B2i32(uint32(R) < 2)
	if uint32(R) < 2 {
		dQ = aa
		b6 = ak
		dR = R
		dS = jq
		dT = a3
		dU = bA
		goto m
	}
	bB = jq
	bC = bA
	goto n
E:
	jk = base.I32_rotl(R, int32(31))
	jl = base.B2i32(5 < uint32(jk))
	jm = 1
	if jm<<(uint(jk)%32)&43 != 0 {
		goto fb
	}
	jn = jm
fc:
	if jn == 0 {
		goto fa
	}
	bA = jl
	jo = R&1 | 20
	goto e7
fb:
	jn = jl
	goto fc
ch:
	jt = 1
	m.StepsLeft = b - 1
	pi = Fn8594(m, R, b5, jt, dL)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == jt {
		g = aa
		h = ak
		i = e
		j = R
		k = dL
		l = al
		n = a3
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = b5
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 26
		goto a
	}
	dM = pi
	goto ci
cj:
	ju = pk
	goto ck
cl:
	jv = base.B2i32(base.B2i32(uint32(aa) < 3) == 0)
	if base.B2i32(uint32(aa) < 3) == 0 {
		jw = R
		gF = jv
		gG = R
		gH = bB
		gI = a3
		gJ = bC
		goto cs
	}
	b7 = R
	gK = jv
	gL = R
	gM = bB
	b8 = al
	bD = a3
	bE = am
	gN = ab
	b9 = an
	a8 = ao
	gO = ap
	gP = bC
	bF = aq
	ca = ar
	cb = as
	cc = at
	cd = au
	cE = aB
	goto v
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 16781393
	pn = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = d + 80
	dO = pn
	goto co
cp:
	m.StepsLeft = b - 1
	Fn3962(m, dO, 16968688, dN)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		g = dN
		h = dO
		i = e
		j = gB
		k = gC
		l = al
		n = gD
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = gE
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 27
		goto a
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	ps = *(*int32)(unsafe.Add(a, _consts[6]))
	dP = ps
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn3962(m, dP, 16840648, 0)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		g = dP
		h = gF
		i = e
		j = gG
		k = gH
		l = al
		n = gI
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = gJ
		u = aq
		v = ar
		w = as
		x = at
		y = au
		A = aB
		z = 28
		goto a
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	jx = dQ
	goto cz
cA:
	py = *(*int32)(unsafe.Add(a, _consts[3]))
	dV = b7
	dW = bE
	dX = bF
	ce = py
	dY = bD
	dZ = a8
	goto cB
cC:
	m.StepsLeft = b - 1
	pA = Fn6044(m, a8, ce)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g = b7
		h = dV
		i = e
		j = dW
		k = dX
		l = b8
		n = bD
		o = bE
		p = ce
		q = b9
		r = a8
		s = dY
		t = dZ
		u = bF
		v = ca
		w = cb
		x = cc
		y = cd
		A = cE
		z = 29
		goto a
	}
	d0 = pA
	goto cD
cE:
	jy = base.B2i32(d0&-3 == 0)
	if d0&-3 == 0 {
		j2 = jy
		j3 = dV
		g3 = e
		g4 = dW
		g5 = dX
		g6 = b8
		g7 = bD
		g8 = bE
		g9 = ce
		ha = b9
		hb = a8
		hc = dY
		hd = dZ
		he = bF
		hf = ca
		hg = cb
		hh = cc
		hi = cd
		hL = cE
		goto dc
	}
	jz = jy
	goto cF
cH:
	d2 = d + 168
	aR = d + 180
	aS = d + 176
	ag = d + 172
	goto cI
cJ:
	m.StepsLeft = b - 1
	pF = Fn343(m, aQ, aP, ad, aR, aS, ag, d2)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		g = d2
		h = aG
		i = e
		j = aW
		k = av
		l = aw
		n = aR
		o = aS
		p = cf
		q = aX
		r = d1
		s = aP
		t = aQ
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 30
		goto a
	}
	d3 = pF
	goto cK
cL:
	pI = base.B2i32(d3 == 0)
	if d3 == 0 {
		j4 = pI
		hj = aG
		hk = e
		hl = aW
		hm = av
		hn = aw
		ho = aR
		hp = aS
		hq = cf
		hr = aX
		hs = d1
		ht = aP
		hu = aQ
		hv = ag
		hw = ax
		hx = ay
		hy = az
		hz = aA
		hM = ad
		goto di
	}
	if aW < 0 {
		goto fd
	}
	a4 = aW
fe:
	pJ = base.B2i32(24 < uint32(a4))
	if 24 < uint32(a4) {
		cl = pJ
		cm = aG
		cn = e
		co = aW
		cp = av
		cq = aw
		cr = aR
		cs = aS
		ct = cf
		cu = aX
		cv = a4
		cw = aP
		cx = aQ
		cy = ag
		cz = ax
		cA = ay
		cB = az
		cC = aA
		cF = ad
		goto i
	}
	if av < 0 {
		goto ff
	}
	bG = av
fg:
	pK = base.B2i32(59 < uint32(bG))
	if 59 < uint32(bG) {
		cl = pK
		cm = aG
		cn = e
		co = aW
		cp = av
		cq = aw
		cr = aR
		cs = aS
		ct = bG
		cu = aX
		cv = a4
		cw = aP
		cx = aQ
		cy = ag
		cz = ax
		cA = ay
		cB = az
		cC = aA
		cF = ad
		goto i
	}
	gQ = aX + 60
	if aX < 0 {
		goto fh
	}
	cg = aX
fi:
	pL = base.B2i32(59 < uint32(cg))
	if 59 < uint32(cg) {
		cl = pL
		cm = aG
		cn = e
		co = gQ
		cp = av
		cq = aw
		cr = aR
		cs = aS
		ct = bG
		cu = cg
		cv = a4
		cw = aP
		cx = aQ
		cy = ag
		cz = ax
		cA = ay
		cB = az
		cC = aA
		cF = ad
		goto i
	}
	d4 = base.B2i32(a4 != 24)
	d5 = gQ
	aH = bG
	aI = cg
	d6 = a4
	goto cM
fd:
	a4 = aW + 24
	goto fe
ff:
	bG = av + 60
	goto fg
fh:
	cg = gQ
	goto fi
cN:
	if d4 != 0 {
		jH = d4
		V = aG
		a5 = d6
		goto cR
	}
	jE = aH | aI
	if jE != 0 {
		cl = jE
		cm = aG
		cn = e
		co = d5
		cp = av
		cq = aw
		cr = aR
		cs = aS
		ct = aH
		cu = aI
		cv = d6
		cw = aP
		cx = aQ
		cy = ag
		cz = ax
		cA = ay
		cB = az
		cC = aA
		cF = ad
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	d7 = d + 16
	gR = 0
	goto cO
cP:
	jF = 1
	m.StepsLeft = b - 1
	pO = Fn8594(m, aG, 43, jF, d7)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == jF {
		g = d7
		h = aG
		i = e
		j = d5
		k = av
		l = aw
		n = aR
		o = aS
		p = aH
		q = aI
		r = gR
		s = aP
		t = aQ
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 31
		goto a
	}
	jG = pO
	goto cQ
cS:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+184))
	gS = aI + aH*60 + a5*3600 - jI
	pR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	pS = *(*int32)(unsafe.Add(a, uint32(d)+180))
	gT = gS
	aD = pS
	a9 = base.B2i32(86399 < uint32(gS))
	ba = pR
	d8 = base.B2i32(0 <= gS)
	bb = jI
	goto cT
cU:
	gU = 0
	pU = m.G1
	if pU == 2 {
		goto fj
	}
	gV = e
	gW = 36
	d9 = 17199156
	jJ = gU
	jK = gU
fk:
	p4 = m.G1
	if p4 == 2 {
		goto fl
	}
	jL = gU
fm:
	qb = m.G1
	if qb == 0 {
		goto fn
	}
	gY = jJ
	gZ = jK
fo:
	qg = m.G1
	jN = 0
	if base.B2i32(qg == jN)|base.B2i32(jL == jN) != 0 {
		goto fp
	}
	jO = d9
fq:
	qj = m.G1
	if qj == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qt = m.G1
	if qt == 1 {
		g = gT
		h = V
		i = e
		j = aD
		k = av
		l = aw
		n = a9
		o = ba
		p = aH
		q = aI
		r = a5
		s = d8
		t = bb
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 32
		goto a
	}
	aE = jP
	goto cV
fj:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 20
	pY = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	p0 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	p3 = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	gV = pZ
	gW = p0
	d9 = p1
	jJ = p3
	jK = p2
	goto fk
fs:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = 0
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = gV
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = gY
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 20
	jP = 0
	goto F
fl:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	jL = qa
	goto fm
fn:
	qc = m.G0
	gX = qc - 16
	m.G0 = gX
	jM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = jM
	qd = *(*int32)(unsafe.Add(a, uint32(jM+28)))
	qe = *(*int32)(unsafe.Add(a, uint32(qd+12)))
	qf = *(*int32)(unsafe.Add(a, uint32(qe+328)))
	gY = qf
	gZ = gX
	goto fo
fp:
	m.StepsLeft = b - 1
	qh = Fn4443(m, gY, gV, gW, d9)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		goto fs
	}
	jO = qh
	goto fq
fr:
	m.G0 = gZ + 16
	jP = jO
	goto F
cW:
	jQ = aE + 20
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if qv&1 == 0 {
		goto ft
	}
	g0 = jQ
fu:
	if d8 != 0 {
		goto fv
	}
	jR = -1
fw:
	if aD == 0 {
		bc = aD
		goto j
	}
	if aD&3 != 0 {
		bc = aD
		goto j
	}
	qx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if qx&31 != 15 {
		bc = aD
		goto j
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if qy != 3 {
		bc = aD
		goto j
	}
	qz = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	bc = qz
j:
	*(*int32)(unsafe.Add(a, uint32(g0)+8)) = bc
	aJ = g0
	bH = base.B2i32(bc == 0)
	bd = bc
	bI = ba + jR
	goto cX
ft:
	qw = *(*int32)(unsafe.Add(a, uint32(jQ)))
	g0 = qw
	goto fu
fv:
	jR = a9
	goto fw
cY:
	if bH != 0 {
		goto o
	}
	if bd&3 != 0 {
		goto o
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4436(m, aE, bd)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		g = aJ
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		n = a9
		o = ba
		p = aH
		q = aI
		r = a5
		s = bI
		t = bb
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 33
		goto a
	}
	goto o
c1:
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = 1
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = g1
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = g1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 137
	*(*float32)(unsafe.Add(a, uint32(aJ)+12)) = base.F32_demote_f64(ad)
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aI | (aH<<6 | a5<<12)
	g2 = base.B2i32(V == g1)
	goto c2
c3:
	if g2 != 0 {
		goto G
	}
	if V&3 != 0 {
		goto G
	}
	qF = *(*int32)(unsafe.Add(a, uint32(V)))
	jU = qF & 31
fx:
	jV = jU - 10
	switch jV {
	case 0:
		cj = jV
		goto q
	default:
	case 5:
		goto fy
	case 11:
		goto fz
	}
fA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	qG = *(*int32)(unsafe.Add(a, _consts[4]))
	ea = qG
	goto c4
fy:
	jX = *(*int32)(unsafe.Add(a, uint32(V+12)))
	jY = base.B2i32(jX != 1)
	if jX != 1 {
		cj = jY
		goto q
	}
	ec = jY
	ck = aE
	goto p
fz:
	jW = base.B2i32(2 <= uint32(V))
	if 2 <= uint32(V) {
		cj = jW
		goto q
	}
	ec = jW
	ck = aE
	goto p
G:
	jS = base.I32_rotl(V, int32(31))
	if int32(1)<<(uint(jS)%32)&43 != 0 {
		goto fB
	}
	jT = 0
fC:
	if jT != 0 {
		goto fA
	}
	jU = V&1 | 20
	goto fx
fB:
	jT = base.B2i32(uint32(jS) <= 5)
	goto fC
c5:
	jZ = 1
	m.StepsLeft = b - 1
	qI = Fn8594(m, V, ea, jZ, d)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == jZ {
		g = ea
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		n = a9
		o = ba
		p = aH
		q = aI
		r = a5
		s = bI
		t = bb
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 34
		goto a
	}
	eb = qI
	goto c6
c7:
	j0 = qK
	goto c8
c9:
	m.StepsLeft = b - 1
	qM = Fn279(m, aE, V)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		g = cj
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		n = a9
		o = ba
		p = aH
		q = aI
		r = a5
		s = bI
		t = bb
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		A = ad
		z = 35
		goto a
	}
	j1 = qM
	goto da
db:
	m.G0 = d + 192
	m.StepsLeft = b
	return ck
dd:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 16831751
	qQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = d + 96
	ee = qQ
	goto de
df:
	m.StepsLeft = b - 1
	Fn3962(m, ee, 16968688, ed)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		g = ed
		h = ee
		i = g3
		j = g4
		k = g5
		l = g6
		n = g7
		o = g8
		p = g9
		q = ha
		r = hb
		s = hc
		t = hd
		u = he
		v = hf
		w = hg
		x = hh
		y = hi
		A = hL
		z = 36
		goto a
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	qV = *(*int32)(unsafe.Add(a, _consts[6]))
	ef = qV
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3962(m, ef, 16870676, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		g = ef
		h = hj
		i = hk
		j = hl
		k = hm
		l = hn
		n = ho
		o = hp
		p = hq
		q = hr
		r = hs
		s = ht
		t = hu
		u = hv
		v = hw
		w = hx
		x = hy
		y = hz
		A = hM
		z = 37
		goto a
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	q0 = *(*int32)(unsafe.Add(a, _consts[6]))
	hA = q0
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3962(m, hA, 16870676, 0)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		g = hA
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		n = cr
		o = cs
		p = ct
		q = cu
		r = cv
		s = cw
		t = cx
		u = cy
		v = cz
		w = cA
		x = cB
		y = cC
		A = cF
		z = 38
		goto a
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ji, jj, jk, jl, jm, B, jn, jo, jp, jq, jr, js, jt, c, t int32
	var dn, fv, aD, fw, aE, ju, jv, jw, jx, jy, jz, jA, g, jB, fx, bG int32
	var ab, aF, s, jC, jD, fy, fz, do, ac, ad, jE, aG, fA, dp, dq, dr int32
	var jF, fB, jG, jH, fC, y, jI, fD, jJ, ae, jK, jL, jM, e, ds, jN int32
	var jO, dt, fE, du, af, bH, jP, jQ, aH, jR, fF, jS, jT, fG, jU, dv int32
	var jV, bI, jW, fH, jX, jY, dw, jZ, F, fI, j0, fJ, j1, j2, dx, j3 int32
	var aI, aJ, j4, fK, j5, fL, j6, j7, j8, j9, ka, dy, kb, kc, kd, bJ int32
	var dz, fM, ke, kf, kg, kh, ki, kj, kk, fN, kl, km, dA, kn, fO, fP int32
	var ko, kp, fQ, kq, kr, ks, kt, ku, kv, kw, dB, kx, ky, kz, fR, kA int32
	var bK, kB, kC, kD, dC, kE, fS, fT, kF, kG, ag, bL, kH, dD, kI, kJ int32
	var kK, kL, kM, dE, kN, kO, kP, bM, fU, fV, kQ, kR, kS, kT, kU, kV int32
	var kW, fW, kX, fX, bN, R, kY, fY, dF, dG, dH, kZ, fZ, k0, k1, bO int32
	var k2, k3, f0, f1, f2, k4, f3, k5, f4, k6, k7, k8, k9, la, lb, dI int32
	var lc, ld, le, f5, lf, w, lg, lh, bP, li, bQ, lj, f6, bR, lk, dJ int32
	var ah, f7, f8, f9, ga, dK, gb, gc, gd, dL, ge, gf, ll, aK, gg, dM int32
	var dN, lm, dO, bS, gh, gi, dP, ai, dQ, aL, gj, dR, gk, gl, bT, bU int32
	var gm, gn, ln, gp, lo, lp, lq, gq, gr, G, dS, bV, lr, gs, gt, dT int32
	var dU, ls, lt, lu, gu, bW, bX, r, lv, dV, gv, gw, u, gx, z, lw int32
	var lx, dW, gy, H, ly, gz, aM, gA, lz, aN, aO, lA, gB, lB, lC, lD int32
	var bY, lE, bZ, gC, gD, gE, gF, gG, lF, lG, aP, b0, lH, dX, lI, lJ int32
	var lK, lL, lM, dY, lN, lO, lP, b1, gH, gI, lQ, lR, lS, lT, lU, lV int32
	var lW, gJ, lX, gK, b2, S, lY, gL, dZ, d0, d1, lZ, gM, l3, l4, b3 int32
	var l5, l6, gN, gO, gP, l7, gQ, l8, gR, l9, ma, mb, mc, md, me, d2 int32
	var mf, mg, mh, gS, mi, aQ, mj, mk, ml, aR, mm, mn, mo, mp, mq, mr int32
	var T, ms, mt, mu, mv, mw, mx, A, b4, aj, U, d3, gT, my, ak, mz int32
	var mA, mB, mC, mD, mE, mF, al, mG, gU, mH, mI, b5, mJ, gV, mK, am int32
	var V, mL, mM, gW, mN, I, mO, d4, mP, aS, mQ, mR, mS, mT, b6, mU int32
	var d5, mV, mW, mX, mY, mZ, gX, m0, m1, x, b7, m2, m3, m4, m5, m6 int32
	var m7, m8, gY, m9, na, b8, gZ, nb, nc, g0, b9, nd, g1, ne, d6, d7 int32
	var d8, nf, g2, ng, nh, g3, ni, nj, nk, nl, nm, nn, no, np, g4, nq int32
	var nr, ns, d9, nt, ea, nu, g5, ca, cb, eb, g6, nv, nw, nx, ec, ny int32
	var aT, aU, aV, aW, aX, aY, nz, nA, nB, nC, nD, nE, W, nF, nG, nH int32
	var cc, nI, ed, nJ, g7, cd, J, nK, nL, ce, nM, nN, nO, cf, nP, nQ int32
	var nR, an, nS, cg, nT, nU, ch, nV, nW, nX, aZ, nY, nZ, n0, a0, n1 int32
	var g8, g9, ha, hb, n2, n3, a1, ci, n4, ee, n5, n6, n7, n8, n9, ef int32
	var oa, ob, oc, cj, hc, hd, od, oe, of, og, oh, oi, oj, he, ok, hf int32
	var ck, X, ol, hg, eg, eh, ei, om, hh, on, oo, cl, op, oq, hi, hj int32
	var hk, or, hl, os, hm, ot, ou, ov, ow, ox, oy, ej, oz, oA, oB, hn int32
	var oC, a2, oD, oE, oF, a3, oG, oH, oI, oJ, oK, oL, ao, oM, oN, oO int32
	var oP, oQ, cm, ek, el, em, en, oR, oS, oT, oU, oV, oW, oX, oY, oZ int32
	var ho, o0, o1, hp, o2, o3, o4, o5, o6, o7, o8, ap, o9, pa, pb, hq int32
	var pc, eo, pd, hr, ep, Y, pe, pf, cn, pg, ph, pi, eq, pj, hs, co int32
	var a4, pk, pl, cp, pm, pn, po, cq, pp, pq, pr, a5, cr, ps, ht, pt int32
	var pu, pv, pw, px, hu, py, pz, cs, hv, pA, pB, pC, pD, pE, pF, pG int32
	var hw, pH, pI, hx, a6, pJ, pK, er, hy, pL, es, hz, et, pM, hA, pN int32
	var pO, eu, pP, pQ, pR, pS, pT, pU, pV, hB, pW, pX, pY, hC, pZ, ct int32
	var p0, cu, hD, p1, p2, p3, p4, p5, aq, p6, p7, p8, p9, qa, qb, a7 int32
	var ev, cv, ew, hE, hF, qc, qd, qe, qf, qg, qh, qi, ex, qj, qk, ar int32
	var cw, cx, ey, ql, hG, hH, qm, qn, ez, qo, qp, eA, qq, qr, hI, qs int32
	var hJ, qt, hK, hL, hM, qu, qv, qw, qx, qy, qz, as, qA, qB, qC, hN int32
	var qD, eB, qE, eC, eD, qF, qG, a8, cy, qH, eE, qI, qJ, qK, qL, qM int32
	var eF, qN, qO, qP, cz, hO, hP, qQ, qR, qS, qT, qU, qV, qW, hQ, qX int32
	var hR, cA, Z, qY, hS, eG, eH, eI, qZ, hT, q0, q1, cB, q2, q3, hU int32
	var hV, hW, q4, hX, q5, hY, q6, q7, q8, q9, ra, rb, eJ, rc, rd, re int32
	var hZ, rf, a9, rg, rh, ri, ba, rj, rk, rl, rm, rn, ro, at, rp, rq int32
	var rr, rs, rt, cC, eK, eL, eM, eN, ru, rv, rw, rx, ry, rz, rA, rB int32
	var rC, h0, h1, rD, rE, h2, rF, rG, rH, rI, rJ, rK, rL, au, rM, rN int32
	var rO, h3, rP, eO, rQ, bb, h4, av, rR, cD, rS, h5, rT, rU, rV, rW int32
	var rX, eP, rY, rZ, r0, cE, bc, h6, r1, bd, r2, r3, r4, r5, r6, r7 int32
	var r8, r9, h7, h8, h9, sa, sb, ia, sc, cF, sd, se, sf, sg, sh, si int32
	var eQ, sj, sk, sl, ib, sm, cG, sn, ic, so, cH, cI, sp, sq, sr, eR int32
	var ss, eS, id, cJ, st, ie, su, eT, be, sv, sw, sx, eU, sy, eV, bf int32
	var bg, sz, sA, cK, sB, sC, sD, sE, sF, sG, ig, sH, sI, cL, eW, sJ int32
	var eX, sK, sL, sM, sN, sO, sP, sQ, sR, ih, sS, sT, ii, sU, sV, sW int32
	var sX, sY, sZ, s0, ij, s1, s2, s3, ik, s4, eY, s5, K, bh, bi, s6 int32
	var s7, s8, s9, ta, il, im, tb, cM, bj, cN, tc, cO, td, te, tf, tg int32
	var th, cP, ti, tj, tk, tl, eZ, in, io, ip, tm, tn, to, tp, tq, tr int32
	var ts, iq, tt, tu, e0, tv, cQ, e1, e2, e3, tw, ir, tx, ty, cR, tz int32
	var is, tA, tB, e4, tC, tD, tE, tF, tG, tH, cS, tI, tJ, tK, it, tL int32
	var cT, tM, tN, tO, tP, bk, aw, e5, bl, tQ, tR, bm, tS, iu, tT, tU int32
	var tV, tW, tX, e6, tY, tZ, v, iv, t0, t1, t2, t3, t4, t5, t6, ax int32
	var t7, e7, t8, t9, iw, ix, e8, ua, iy, ub, uc, iz, ud, ue, ay, uf int32
	var ug, iA, uh, ui, uj, uk, ul, um, un, uo, up, iB, uq, ur, iC, us int32
	var bn, bo, ut, uu, uv, uw, ux, uy, e9, uz, uA, uB, uC, uD, iD, uE int32
	var uF, uG, uH, uI, cU, uJ, uK, uL, cV, bp, iE, uM, bq, uN, uO, uP int32
	var uQ, uR, uS, uT, fa, uU, iF, uV, uW, cW, uX, uY, uZ, iG, u0, az int32
	var iH, iI, u1, iJ, u2, u3, u4, u5, u6, u7, u8, iK, iL, iM, u9, va int32
	var vb, vc, vd, ve, cX, vf, vg, vh, iN, vi, iO, C, D, L, N, vj int32
	var iP, vk, iQ, cY, vl, vm, vn, aA, br, bs, bt, bu, bv, vo, vp, vq int32
	var fb, cZ, c0, c1, c2, c3, vr, vs, vt, vu, vv, vw, vx, vy, c4, vz int32
	var vA, vB, vC, vD, vE, vF, fc, vG, iR, vH, vI, c5, vJ, vK, iS, vL int32
	var iT, vM, iU, iV, vN, vO, vP, vQ, vR, iW, vS, vT, vU, vV, vW, iX int32
	var vX, c6, vY, vZ, v0, fd, c7, c8, c9, da, db, v1, v2, v3, v4, v5 int32
	var v6, v7, v8, dc, v9, wa, wb, wc, wd, we, wf, fe, wg, iY, wh, wi int32
	var dd, wj, wk, iZ, wl, i0, wm, i1, i2, wn, wo, wp, wq, wr, i3, ws int32
	var wt, wu, wv, ww, i4, wx, de, wy, wz, wA, ff, fg, fh, fi, fj, fk int32
	var wB, wC, wD, wE, wF, wG, wH, wI, df, wJ, wK, wL, wM, wN, wO, wP int32
	var fl, wQ, i5, wR, wS, dg, wT, wU, i6, wV, i7, wW, i8, i9, wX, wY int32
	var wZ, w0, w1, ja, w2, w3, w4, w5, w6, jb, w7, fm, w8, w9, xa, h int32
	var i, j, k, l, n, o, xb, xc, xd, xe, xf, xg, E, xh, xi, xj int32
	var jc, xk, f, xl, dh, aB, jd, bw, xm, je, fn, xn, jf, fo, xo, xp int64
	var xq, bx, jg, by, bz, bA, bB, O, bC, di, dj, fp, p int64
	var xr, d, xs, aa, xt, xu, fq, fr, xv, fs, ft, jh, xw, bD, aC, dk float64
	var xx, bE, P, bF, dl, dm, fu, q float64
	Q = 0
	jc = 0
	ji = m.G1
	if ji == 2 {
		goto ae
	}
	c = l0
	t = l1
	dn = l2
	fv = Q
	aD = Q
	fw = Q
	aE = Q
	f = jc
	d = float64(0)
af:
	ju = m.G1
	if ju == 2 {
		goto ag
	}
	g = Q
ah:
	jB = m.G1
	if jB == 0 {
		goto ai
	}
	ab = dn
	aF = fv
	s = fw
aj:
	jC = m.G1
	if jC == 0 {
		goto ak
	}
	do = ab
	ac = aF
	ad = aD
al:
	jE = m.G1
	if jE == 0 {
		goto am
	}
	dq = do
	dr = aE
an:
	jF = m.G1
	fB = 0
	if base.B2i32(jF == fB)|base.B2i32(g == fB) != 0 {
		goto ao
	}
ap:
	jH = m.G1
	if jH == 0 {
		goto aq
	}
	fC = dq
	y = dr
ar:
	jI = m.G1
	if jI == 0 {
		goto as
	}
	e = fC
	ds = ac
at:
	jN = m.G1
	if jN == 0 {
		goto au
	}
	af = ds
	bH = ad
av:
	jP = m.G1
	if jP == 0 {
		goto aw
	}
	aH = bH
ax:
	jR = m.G1
	if aH != 0 {
		goto ay
	}
	fF = 1
az:
	if fF != 0 {
		goto aA
	}
	bI = aH
aB:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 2) != 0 {
		goto aC
	}
	dw = t
aD:
	jZ = m.G1
	if jZ == 0 {
		goto aE
	}
aF:
	F = dw
	fI = bI
aG:
	j0 = m.G1
	if j0 == 0 {
		goto aH
	}
	aI = af
	aJ = fI
aI:
	j4 = m.G1
	if aI != 0 {
		goto aJ
	}
	fK = 1
aK:
	if fK != 0 {
		goto aL
	}
	fS = F
	fT = aI
aM:
	kF = m.G1
	if kF == 0 {
		goto aN
	}
	ag = fS
	bL = fT
aO:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 5) != 0 {
		goto aP
	}
	w = bL
aQ:
	lg = m.G1
	if lg == 0 {
		goto aR
	}
	G = ag
	dS = w
	bV = aJ
q:
	lr = m.G1
	if lr == 0 {
		goto aS
	}
	dU = dS
aT:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(g == 6) != 0 {
		goto aU
	}
	gu = bV
aV:
	bW = G
	bX = dU
	r = gu
r:
	lv = m.G1
	if lv == 0 {
		goto aW
	}
	u = bW
	gx = bX
	z = y
aX:
	lw = m.G1
	if lw == 0 {
		goto aY
	}
	H = gx
aZ:
	ly = m.G1
	if ly == 0 {
		goto a0
	}
	aN = H
	aO = z
a1:
	lA = m.G1
	if aN != 0 {
		goto a2
	}
	gB = 1
a3:
	if gB != 0 {
		goto a4
	}
	gF = u
	gG = aN
a5:
	lF = m.G1
	if lF == 0 {
		goto a6
	}
	aP = gF
	b0 = gG
a7:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(g == 8) != 0 {
		goto a8
	}
	aQ = b0
a9:
	mj = m.G1
	if mj == 0 {
		goto ba
	}
	aR = aO
bb:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(g == 9) != 0 {
		goto bc
	}
	ed = aP
bd:
	nJ = m.G1
	if nJ == 0 {
		C = c
		D = ed
		L = aQ
		N = aR
		O = f
		P = d
		goto b
	}
	g7 = ed
	cd = aQ
	J = aR
be:
	nK = m.G1
	if nK == 0 {
		goto bf
	}
	ce = g7
bg:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
	cf = ce
bi:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(g == 11) != 0 {
		goto bj
	}
	an = cd
bk:
	nS = m.G1
	if nS != 0 {
		goto bl
	}
	cg = base.B2i32(cf == an)
bm:
	nT = m.G1
	if nT == 0 {
		goto bn
	}
	ch = cg
bo:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(g == 12) != 0 {
		goto bp
	}
	aZ = ch
bq:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(g == 13) != 0 {
		goto br
	}
	a0 = an
bs:
	n1 = m.G1
	if n1 == 0 {
		goto bt
	}
	g9 = aZ
bu:
	ha = g9
	hb = a0
bv:
	n2 = m.G1
	if n2 == 0 {
		goto bw
	}
	a1 = ha
	ci = hb
bx:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(g == 14) != 0 {
		goto by
	}
	a2 = ci
bz:
	oD = m.G1
	if oD == 0 {
		goto bA
	}
	a3 = J
bB:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(g == 15) != 0 {
		goto bC
	}
	eo = a1
bD:
	pd = m.G1
	if pd == 0 {
		C = c
		D = eo
		L = a2
		N = a3
		O = f
		P = d
		goto b
	}
	hr = eo
	ep = a2
	Y = a3
bE:
	pe = m.G1
	if pe == 0 {
		goto bF
	}
	cn = hr
bG:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(g == 16) != 0 {
		goto bH
	}
	eq = cn
bI:
	pj = m.G1
	if pj == 0 {
		goto bJ
	}
	co = eq
	a4 = ep
bK:
	pk = m.G1
	if pk == 0 {
		goto bL
	}
	cp = co
bM:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(g == 17) != 0 {
		goto bN
	}
	cq = cp
bO:
	pp = m.G1
	if pp == 0 {
		goto bP
	}
	a5 = cq
	cr = a4
bQ:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(g == 18) != 0 {
		goto bR
	}
	ct = cr
bS:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(g == 19) != 0 {
		goto bT
	}
	eB = a5
bU:
	qE = m.G1
	if qE == 0 {
		goto bV
	}
bW:
	eC = eB
	eD = ct
s:
	qF = m.G1
	if qF == 0 {
		goto bX
	}
	a8 = eC
	cy = eD
bY:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(g == 20) != 0 {
		goto bZ
	}
	a9 = cy
b0:
	rg = m.G1
	if rg == 0 {
		goto b1
	}
	ba = Y
b2:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(g == 21) != 0 {
		goto b3
	}
	eO = a8
b4:
	rQ = m.G1
	if rQ == 0 {
		C = c
		D = eO
		L = a9
		N = ba
		O = f
		P = d
		goto b
	}
	bb = eO
	h4 = a9
	av = ba
b5:
	rR = m.G1
	if rR != 0 {
		goto b6
	}
	cD = s + 16
b7:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(g == 22) != 0 {
		goto b8
	}
	cG = cD
b9:
	sn = m.G1
	if sn == 0 {
		goto ca
	}
	cH = bb
	cI = cG
	bx = f
cb:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(g == 23) != 0 {
		goto cc
	}
	eR = cH
cd:
	ss = m.G1
	if ss == 0 {
		C = c
		D = eR
		L = cI
		N = av
		O = bx
		P = d
		goto b
	}
	eS = eR
	id = cI
	cJ = av
	jg = bx
ce:
	st = m.G1
	if st == 0 {
		goto cf
	}
	eT = eS
	be = id
	by = jg
cg:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(g == 24) != 0 {
		goto ch
	}
	eU = eT
ci:
	sy = m.G1
	if sy == 0 {
		C = c
		D = eU
		L = be
		N = cJ
		O = by
		P = d
		goto b
	}
	eV = eU
	bf = be
	bg = cJ
	bz = by
t:
	sz = m.G1
	if sz == 0 {
		goto cj
	}
	cK = eV
ck:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(g == 25) != 0 {
		goto cl
	}
	eY = cK
cm:
	s5 = m.G1
	if s5 == 0 {
		C = c
		D = eY
		L = bf
		N = bg
		O = bz
		P = d
		goto b
	}
	K = eY
	bh = bf
	bi = bg
	bA = bz
u:
	s6 = m.G1
	if s6 == 0 {
		goto cn
	}
	bj = c
	cN = K
co:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(g == 26) != 0 {
		goto cp
	}
	cT = cN
cq:
	tM = m.G1
	if tM == 0 {
		goto cr
	}
cs:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(g == 27) != 0 {
		goto ct
	}
cu:
	tP = m.G1
	if tP == 0 {
		goto cv
	}
	bk = bj
	aw = cT
	e5 = bh
	bl = bi
	bB = bA
v:
	tQ = m.G1
	if tQ == 0 {
		goto cw
	}
	bm = e5
cx:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(g == 28) != 0 {
		goto cy
	}
	dk = d
cz:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(g == 29) != 0 {
		goto cA
	}
	iO = aw
cB:
	C = bk
	D = iO
	L = bm
	N = bl
	O = bB
	P = dk
b:
	vj = m.G1
	if vj == 0 {
		goto cC
	}
	cY = e
cD:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(g == 30) != 0 {
		goto cE
	}
cF:
	vn = m.G1
	if vn == 0 {
		goto cG
	}
	aA = C
	br = D
	bs = cY
	bt = L
	bu = r
	bv = N
	bC = O
	bF = P
k:
	vo = m.G1
	if base.B2i32(vo == 0)|base.B2i32(g == 31) != 0 {
		goto cH
	}
cI:
	vq = m.G1
	if vq == 0 {
		goto cJ
	}
	fb = aA
	cZ = br
	c0 = bs
	c1 = bt
	c2 = bu
	c3 = bv
	di = bC
	dl = bF
cK:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(g == 32) != 0 {
		goto cL
	}
	c6 = fb
cM:
	vY = m.G1
	if base.B2i32(vY == 0)|base.B2i32(g == 33) != 0 {
		goto cN
	}
cO:
	v0 = m.G1
	if v0 == 0 {
		goto cP
	}
	fd = c6
	c7 = cZ
	c8 = c0
	c9 = c1
	da = c2
	db = c3
	dj = di
	dm = dl
cQ:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(g == 34) != 0 {
		goto cR
	}
	de = fd
cS:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(g == 35) != 0 {
		goto cT
	}
cU:
	wA = m.G1
	if wA == 0 {
		goto cV
	}
	ff = de
	fg = c7
	fh = c8
	fi = c9
	fj = da
	fk = db
	fp = dj
	fu = dm
cW:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(g == 36) != 0 {
		goto cX
	}
	fm = ff
cY:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(g == 37) != 0 {
		goto cZ
	}
c0:
	xa = m.G1
	if xa == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 44
	jm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(B)))
	jo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	js = *(*int32)(unsafe.Add(a, uint32(B)+24))
	xk = *(*int64)(unsafe.Add(a, uint32(B)+28))
	xr = *(*float64)(unsafe.Add(a, uint32(B)+36))
	jt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = jn
	t = jt
	dn = jo
	fv = jp
	aD = jq
	fw = jr
	aE = js
	f = xk
	d = xr
	goto af
a:
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = o
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf + 4
	xg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(E)+36)) = q
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj + 44
	m.StepsLeft = b
	return 0
ag:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	g = jA
	goto ah
ai:
	fx = m.G0
	bG = fx - 32
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+28)) = t
	ab = base.B2i32(c == 0)
	aF = fx
	s = bG
	goto aj
ak:
	if ab != 0 {
		aA = c
		br = t
		bs = ab
		bt = aF
		bu = aD
		bv = aE
		bC = f
		bF = d
		goto k
	}
	if c&3 != 0 {
		aA = c
		br = t
		bs = ab
		bt = aF
		bu = aD
		bv = aE
		bC = f
		bF = d
		goto k
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if jD&31 != 12 {
		aA = c
		br = t
		bs = ab
		bt = aF
		bu = aD
		bv = aE
		bC = f
		bF = d
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fz = fy & -2
	do = fz
	ac = fz
	ad = fy
	goto al
am:
	aG = do
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = base.B2i32(aG == 17923320)
	if aG == 17923320 {
		fC = aG
		y = fA
		goto ar
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if dp != 0 {
		aG = dp
		goto c2
	}
	dq = dp
	dr = fA
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3988(m, ac, 17923320)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		h = c
		i = t
		j = dq
		k = ac
		l = ad
		n = dr
		p = f
		q = d
		o = 0
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fD = c + 20
	if ad&1 == 0 {
		goto c3
	}
	ae = fD
c4:
	jK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+52)))
	if jL&2 != 0 {
		fb = c
		cZ = t
		c0 = ae
		c1 = ac
		c2 = ad
		c3 = y
		di = f
		dl = d
		goto cK
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if jM == 0 {
		fd = c
		c7 = t
		c8 = ae
		c9 = ac
		da = ad
		db = y
		dj = f
		dm = d
		goto cQ
	}
	e = ae
	ds = base.B2i32(t == 0)
	goto at
c3:
	jJ = *(*int32)(unsafe.Add(a, uint32(fD)))
	ae = jJ
	goto c4
au:
	if ds != 0 {
		goto w
	}
	if t&3 != 0 {
		goto w
	}
	jO = *(*int32)(unsafe.Add(a, uint32(t)))
	du = jO & 31
c5:
	af = du - 5
	bH = du
	goto av
w:
	dt = base.I32_rotl(t, int32(31))
	if uint32(dt) <= 5 {
		goto c6
	}
c7:
	du = t&1 | 20
	goto c5
c6:
	fE = int32(1) << (uint(dt) % 32) & 43
	if fE != 0 {
		G = t
		dS = fE
		bV = dt
		goto q
	}
	goto c7
aw:
	switch af {
	case 0:
		F = t
		fI = bH
		goto aG
	default:
		G = t
		dS = af
		bV = bH
		goto q
	case 15:
	}
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	aH = jQ
	goto ax
ay:
	fF = jR
	goto az
aA:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 1) != 0 {
		goto c8
	}
	dv = aH
c9:
	jV = m.G1
	if jV == 0 {
		goto da
	}
db:
	bI = dv
	goto aB
c8:
	m.StepsLeft = b - 1
	jT = Fn7908(m, 16810978, 4)
	a = m.M
	b = m.StepsLeft
	fG = 1
	jU = m.G1
	if jU == fG {
		h = c
		i = t
		j = e
		k = af
		l = aH
		n = y
		p = f
		q = d
		o = fG
		goto a
	}
	dv = jT
	goto c9
da:
	*(*int32)(unsafe.Add(a, _consts[8])) = dv
	goto db
aC:
	fH = 0
	m.StepsLeft = b - 1
	jX = Fn8594(m, t, bI, fH, fH)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		h = c
		i = t
		j = e
		k = af
		l = bI
		n = y
		p = f
		q = d
		o = 2
		goto a
	}
	dw = jX
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = dw
	goto aF
aH:
	fJ = F + 16
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if j1&32 != 0 {
		goto dc
	}
	dx = fJ
dd:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	aI = base.B2i32(j3 == 58)
	aJ = dx
	goto aI
dc:
	j2 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	dx = j2
	goto dd
aJ:
	fK = j4
	goto aK
aL:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 3) != 0 {
		goto de
	}
	bK = aI
df:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(g == 4) != 0 {
		goto dg
	}
	dC = F
dh:
	kE = m.G1
	if kE == 0 {
		goto di
	}
dj:
	fS = dC
	fT = bK
	goto aM
de:
	fL = 0
	j6 = m.G1
	if j6 == 2 {
		goto dk
	}
	bJ = 16944122
	dz = 1
	fM = fL
dl:
	ke = m.G1
	if ke == 2 {
		goto dm
	}
	fN = fL
dn:
	kl = m.G1
	if kl == 0 {
		goto do
	}
	dA = fM
dp:
	kn = m.G1
	fO = 0
	if base.B2i32(kn == fO)|base.B2i32(fN == fO) != 0 {
		goto dq
	}
	fQ = bJ
dr:
	kq = m.G1
	if kq == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kA = m.G1
	if kA == 1 {
		h = c
		i = F
		j = e
		k = aI
		l = aJ
		n = y
		p = f
		q = d
		o = 3
		goto a
	}
	bK = fR
	goto df
dk:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 12
	ka = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(dy)))
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bJ = kb
	dz = kc
	fM = kd
	goto dl
dt:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = fP
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bJ
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dA
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 12
	fR = 0
	goto x
dm:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	fN = kk
	goto dn
do:
	km = *(*int32)(unsafe.Add(a, _consts[9]))
	dA = km
	goto dp
dq:
	fP = 0
	m.StepsLeft = b - 1
	ko = Fn7521(m, dA, bJ, dz, fP)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto dt
	}
	fQ = ko
	goto dr
ds:
	fR = fQ
	goto x
dg:
	m.StepsLeft = b - 1
	kC = Fn7574(m, bK, F)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		h = c
		i = F
		j = e
		k = bK
		l = aJ
		n = y
		p = f
		q = d
		o = 4
		goto a
	}
	dC = kC
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = dC
	goto dj
aN:
	kG = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = kG
	bL = s + 28
	goto aO
aP:
	dD = 0
	kI = m.G1
	if kI == 2 {
		goto du
	}
	bM = bL
	fU = dD
	fV = dD
dv:
	kQ = m.G1
	if kQ == 2 {
		goto dw
	}
	fW = dD
dx:
	kX = m.G1
	if kX == 0 {
		goto dy
	}
	bN = fU
	R = fV
dz:
	kY = m.G1
	if kY == 0 {
		goto dA
	}
	dH = bN
dB:
	kZ = m.G1
	fZ = 0
	if base.B2i32(kZ == fZ)|base.B2i32(fW == fZ) != 0 {
		goto dC
	}
	bO = R
dD:
	k2 = m.G1
	if k2 == 0 {
		goto dE
	}
	f0 = dH
dF:
	f1 = f0
	f2 = bO
dG:
	k4 = m.G1
	if k4 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lf = m.G1
	if lf == 1 {
		h = c
		i = ag
		j = e
		k = bL
		l = aJ
		n = y
		p = f
		q = d
		o = 5
		goto a
	}
	w = f5
	goto aQ
du:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(dE)))
	kO = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	bM = kN
	fU = kP
	fV = kO
	goto dv
dI:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bM
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = dH
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	f5 = 0
	goto y
dw:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	fW = kW
	goto dx
dy:
	fX = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = base.B2i32(fX == 0)
	R = fX
	goto dz
dA:
	if bN != 0 {
		dG = bN
		goto z
	}
	fY = R & 3
	if fY != 0 {
		dG = fY
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	if dF&31 == 5 {
		f1 = dF
		f2 = R
		goto dG
	}
	dG = dF
z:
	dH = dG
	goto dB
dC:
	m.StepsLeft = b - 1
	k0 = Fn6063(m, R, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto dI
	}
	bO = k0
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	k3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	f0 = k3
	goto dF
dH:
	f3 = f2 + 16
	if f1&8192 != 0 {
		goto dJ
	}
	f4 = f3
dK:
	f5 = f4
	goto y
dJ:
	k5 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = k5
	goto dK
aR:
	if w == 0 {
		goto f
	}
	if w&3 == 0 {
		ah = w
		goto g
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if lh == 0 {
		goto dL
	}
	bP = w + 1
	if bP&3 == 0 {
		ah = bP
		goto g
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if li == 0 {
		aK = bP
		goto h
	}
	bQ = w + 2
	if bQ&3 == 0 {
		ah = bQ
		goto g
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if lj == 0 {
		aK = bQ
		goto h
	}
	f6 = 3
	bR = w + f6
	if bR&f6 == 0 {
		ah = bR
		goto g
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if lk == 0 {
		aK = bR
		goto h
	}
	dJ = w + 4
	if dJ&3 != 0 {
		aK = dJ
		goto h
	}
	ah = dJ
g:
	f7 = ah - 5
	f8 = ah - 4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = 4
	ga = f7 + f9
	dK = f8 + f9
	gb = *(*int32)(unsafe.Add(a, uint32(dK)))
	gc = -2139062144
	if (16843008-gb|gb)&gc == gc {
		f7 = ga
		f8 = dK
		goto dM
	}
	gd = ga
	dL = dK
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = 1
	gf = gd + ge
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if ll != 0 {
		gd = gf
		dL = dL + ge
		goto dN
	}
	aK = gf
h:
	gg = aK - w
dO:
	if ag == 0 {
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if dM == 0 {
		goto f
	}
	dN = gg & 1073741823
	lm = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dO = 2
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dM + dO<<2
	gh = bS + 8
	if dN == 0 {
		goto dQ
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if gi == 0 {
		goto dR
	}
	dP = bS + 9
	ai = w
	dQ = dN - 1
	aL = gi
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aL != gj {
		bT = ai
		bU = aL
		goto l
	}
	if gj == 0 {
		bT = ai
		bU = aL
		goto l
	}
	if dQ == 0 {
		bT = ai
		bU = aL
		goto l
	}
	dR = 1
	gk = ai + dR
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if gl != 0 {
		dP = dP + dR
		ai = gk
		dQ = dQ - dR
		aL = gl
		goto dS
	}
	bT = gk
	bU = 0
l:
	gm = bT
	gn = bU
dT:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	gp = gn - ln
dU:
	if gp != 0 {
		goto A
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(dN+gh))))
	if lo != 0 {
		goto A
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bS)))
	gr = lp
dV:
	bW = ag
	bX = w
	r = gr
	goto r
f:
	gr = 0
	goto dV
dL:
	gg = 0
	goto dO
A:
	lq = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	gq = lq + dO
	if gq < lm {
		dO = gq
		goto dP
	}
	goto f
dQ:
	gp = 0
	goto dU
dR:
	gm = w
	gn = 0
	goto dT
aS:
	gs = 1
	gt = 0
	dT = base.B2i32(G&gs == gt)
	if dT == gt {
		bW = G
		bX = dT
		r = G >> (uint(gs) % 32)
		goto r
	}
	dU = dT
	goto aT
aU:
	m.StepsLeft = b - 1
	lt = Fn5870(m, G)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		h = c
		i = G
		j = e
		k = dU
		l = bV
		n = y
		p = f
		q = d
		o = 6
		goto a
	}
	gu = lt
	goto aV
aW:
	if r == 0 {
		ff = c
		fg = bW
		fh = e
		fi = bX
		fj = r
		fk = y
		fp = f
		fu = d
		goto cW
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	gv = 0
	gw = base.B2i32(dV == gv)
	u = dV
	gx = gw
	z = gw | base.B2i32(dV&3 != gv)
	goto aX
aY:
	if z == 0 {
		goto dW
	}
	dW = base.I32_rotl(u, int32(31))
	switch dW {
	case 0, 3, 5:
		K = u
		bh = dW
		bi = z
		bA = f
		goto u
	case 1:
		eV = u
		bf = dW
		bg = z
		bz = f
		goto t
	default:
	}
	gy = u&1 | 20
dX:
	H = gy - 4
	goto aZ
dW:
	lx = *(*int32)(unsafe.Add(a, uint32(u)))
	gy = lx & 31
	goto dX
a0:
	switch H {
	case 0:
		bk = c
		aw = u
		e5 = H
		bl = z
		bB = f
		goto v
	case 1:
	default:
		K = u
		bh = H
		bi = z
		bA = f
		goto u
	case 6:
		bb = u
		h4 = H
		av = z
		goto b5
	case 13:
		eV = u
		bf = H
		bg = z
		bz = f
		goto t
	case 17:
		eS = u
		id = H
		cJ = z
		jg = f
		goto ce
	}
	if z == 0 {
		goto dY
	}
	switch u {
	case 0:
		aM = 18731348
		goto i
	default:
	case 2:
		goto dZ
	case 6:
		goto d0
	}
	if u&1 != 0 {
		goto d1
	}
	gz = 18732892
d2:
	aM = gz
i:
	gA = *(*int32)(unsafe.Add(a, _consts[10]))
	lz = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(gA == lz)
	aO = gA
	goto a1
dY:
	aM = u + 4
	goto i
d0:
	aM = 18731344
	goto i
dZ:
	aM = 18731340
	goto i
d1:
	gz = 18731276
	goto d2
a2:
	gB = lA
	goto a3
a4:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(g == 7) != 0 {
		goto d3
	}
	bY = u
d4:
	lE = m.G1
	if lE == 0 {
		goto d5
	}
	gD = bY
	gE = aN
d6:
	gF = gD
	gG = gE
	goto a5
d3:
	m.StepsLeft = b - 1
	lC = Fn3537(m, u)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = c
		i = u
		j = e
		k = aN
		l = r
		n = aO
		p = f
		q = d
		o = 7
		goto a
	}
	bY = lC
	goto d4
d5:
	bZ = 0
	gC = base.B2i32(bZ != bY)
	if bZ != bY {
		g7 = gC
		cd = bZ
		J = aO
		goto be
	}
	gD = gC
	gE = bZ
	goto d6
a6:
	lG = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = lG
	b0 = s + 24
	goto a7
a8:
	dX = 0
	lI = m.G1
	if lI == 2 {
		goto d7
	}
	b1 = b0
	gH = dX
	gI = dX
d8:
	lQ = m.G1
	if lQ == 2 {
		goto d9
	}
	gJ = dX
ea:
	lX = m.G1
	if lX == 0 {
		goto eb
	}
	b2 = gH
	S = gI
ec:
	lY = m.G1
	if lY == 0 {
		goto ed
	}
	d1 = b2
ee:
	lZ = m.G1
	gM = 0
	if base.B2i32(lZ == gM)|base.B2i32(gJ == gM) != 0 {
		goto ef
	}
	b3 = S
eg:
	l5 = m.G1
	if l5 == 0 {
		goto eh
	}
	gN = d1
ei:
	gO = gN
	gP = b3
ej:
	l7 = m.G1
	if l7 == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mi = m.G1
	if mi == 1 {
		h = c
		i = aP
		j = e
		k = b0
		l = r
		n = aO
		p = f
		q = d
		o = 8
		goto a
	}
	aQ = gS
	goto a9
d7:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 12
	lM = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(dY)))
	lO = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	b1 = lN
	gH = lP
	gI = lO
	goto d8
el:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b1
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d1
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 12
	gS = 0
	goto B
d9:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	gJ = lW
	goto ea
eb:
	gK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = base.B2i32(gK == 0)
	S = gK
	goto ec
ed:
	if b2 != 0 {
		d0 = b2
		goto C
	}
	gL = S & 3
	if gL != 0 {
		d0 = gL
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if dZ&31 == 5 {
		gO = dZ
		gP = S
		goto ej
	}
	d0 = dZ
C:
	d1 = d0
	goto ee
ef:
	m.StepsLeft = b - 1
	l3 = Fn6063(m, S, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		goto el
	}
	b3 = l3
	goto eg
eh:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3
	l6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	gN = l6
	goto ei
ek:
	gQ = gP + 16
	if gO&8192 != 0 {
		goto em
	}
	gR = gQ
en:
	gS = gR
	goto B
em:
	l8 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = l8
	goto en
ba:
	mk = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	aR = ml
	goto bb
bc:
	mn = m.G1
	if mn == 2 {
		goto eo
	}
	A = aP
	b4 = r
	aj = -1
	U = aQ
	d3 = aR
	gT = Q
	dh = jc
ep:
	my = m.G1
	if my != 0 {
		goto eq
	}
	ak = b4 - 1
er:
	mz = m.G1
	if mz == 2 {
		goto es
	}
	al = Q
et:
	mG = m.G1
	gU = 0
	if base.B2i32(mG == gU)|base.B2i32(al == gU) != 0 {
		goto eu
	}
	b5 = b4
ev:
	mJ = m.G1
	if mJ == 0 {
		goto ew
	}
	am = b5
	V = ak
	aB = dh
ex:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(al == 1) != 0 {
		goto ey
	}
	I = aj
ez:
	mO = m.G1
	if mO == 0 {
		goto eA
	}
	aS = U
eB:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(al == 2) != 0 {
		goto eC
	}
eD:
	mS = m.G1
	if mS == 0 {
		goto eE
	}
	b6 = A
eF:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(al == 3) != 0 {
		goto eG
	}
	ea = b6
eH:
	nu = m.G1
	if nu == 0 {
		cc = ea
		goto j
	}
	g5 = ea
	ca = am
	cb = I
	eb = aS
	g6 = V
	jd = aB
eI:
	nv = m.G1
	if base.B2i32(nv == 0)&base.B2i32(4294967293 < uint32(cb-1)) != 0 {
		ec = ca
		goto D
	}
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(al == 4) != 0 {
		goto eJ
	}
eK:
	ec = ca
D:
	ny = m.G1
	if ny == 0 {
		cc = ec
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	nI = m.G1
	if nI == 1 {
		h = c
		i = aP
		j = e
		k = aQ
		l = r
		n = aR
		p = f
		q = d
		o = 9
		goto a
	}
	ed = cc
	goto bd
eo:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 32
	mr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = *(*int32)(unsafe.Add(a, uint32(T)))
	mt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(T)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	xl = *(*int64)(unsafe.Add(a, uint32(T)+24))
	mx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	A = ms
	b4 = mx
	aj = mv
	U = mt
	d3 = mu
	gT = mw
	dh = xl
	goto ep
d:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = aY
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d3
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = aX
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = bw
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 32
	cc = 0
	goto j
eq:
	ak = gT
	goto er
es:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	al = mF
	goto et
eu:
	m.StepsLeft = b - 1
	mH = Fn1818(m, A, ak)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		aT = A
		aU = b4
		aV = aj
		aW = U
		aX = ak
		bw = dh
		aY = 0
		goto d
	}
	b5 = mH
	goto ev
ew:
	if b5 != 0 {
		g5 = A
		ca = b5
		cb = aj
		eb = U
		g6 = ak
		jd = dh
		goto eI
	}
	gV = 0
	if U == gV {
		cc = gV
		goto j
	}
	mK = *(*int32)(unsafe.Add(a, uint32(A)+100))
	am = 0
	V = mK + ak*40
	aB = base.I64_extend_i32_s(d3)
	goto ex
ey:
	m.StepsLeft = b - 1
	mM = Fn1722(m, V, U, aB, 0, aj)
	a = m.M
	b = m.StepsLeft
	gW = 1
	mN = m.G1
	if mN == gW {
		aT = A
		aU = am
		aV = aj
		aW = U
		aX = V
		bw = aB
		aY = gW
		goto d
	}
	I = mM
	goto ez
eA:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+80)))
	*(*uint8)(unsafe.Add(a, uint32(V)+18)) = uint8(mP)
	if I == 0 {
		ec = am
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+64)) = I
	aS = d4
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn1725(m, aS, I)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		aT = A
		aU = am
		aV = I
		aW = aS
		aX = V
		bw = aB
		aY = 2
		goto d
	}
	goto eD
eE:
	mT = *(*int32)(unsafe.Add(a, uint32(A)))
	b6 = mT
	goto eF
eG:
	d5 = 0
	mV = m.G1
	if mV == 2 {
		goto eL
	}
	x = b6
	b7 = I
eM:
	m2 = m.G1
	if m2 == 2 {
		goto eN
	}
	gY = d5
eO:
	m9 = m.G1
	if m9 == 0 {
		goto eP
	}
	b8 = d5
	gZ = d5
eQ:
	nb = m.G1
	if nb == 0 {
		goto eR
	}
	d8 = b7
eS:
	nf = m.G1
	g2 = 0
	if base.B2i32(nf == g2)|base.B2i32(gY == g2) != 0 {
		goto eT
	}
eU:
	nh = m.G1
	if nh == 0 {
		goto eV
	}
	g3 = d8
eW:
	ni = m.G1
	if ni == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	nt = m.G1
	if nt == 1 {
		aT = b6
		aU = am
		aV = I
		aW = aS
		aX = V
		bw = aB
		aY = 3
		goto d
	}
	ea = d9
	goto eH
eL:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 8
	mZ = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	m1 = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	x = m0
	b7 = m1
	goto eM
eY:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = 0
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = x
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = d8
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 8
	d9 = 0
	goto m
eN:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	gY = m8
	goto eO
eP:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	b8 = na
	gZ = base.B2i32(b7 == 3082)
	goto eQ
eR:
	if gZ|b8&255 == 0 {
		g3 = b7
		goto eW
	}
	nc = base.B2i32(b8&255 == 0)
	if b8&255 == 0 {
		d7 = nc
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+220))
	if g0 != 0 {
		d7 = g0
		goto E
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+320)) = b9
	*(*uint8)(unsafe.Add(a, uint32(x)+83)) = uint8(b9)
	nd = *(*int32)(unsafe.Add(a, uint32(x)+328))
	g1 = nd - 1
	*(*int32)(unsafe.Add(a, uint32(x)+328)) = g1
	if g1 == b9 {
		goto eZ
	}
	d6 = b9
e0:
	*(*uint16)(unsafe.Add(a, uint32(x)+332)) = uint16(d6)
	d7 = d6
E:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 7
	d8 = d7
	goto eS
eZ:
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(x)+334)))
	d6 = ne
	goto e0
eT:
	m.StepsLeft = b - 1
	Fn1725(m, x, 7)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		goto eY
	}
	goto eU
eV:
	d9 = 7
	goto m
eX:
	nj = *(*int32)(unsafe.Add(a, uint32(x)+72))
	d9 = g3 & nj
	goto m
eJ:
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32))(m, eb)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		aT = g5
		aU = ca
		aV = cb
		aW = eb
		aX = g6
		bw = jd
		aY = 4
		goto d
	}
	goto eK
bf:
	nL = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ce = nL
	goto bg
bh:
	m.StepsLeft = b - 1
	nN = Fn3537(m, ce)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		h = c
		i = ce
		j = e
		k = cd
		l = r
		n = J
		p = f
		q = d
		o = 10
		goto a
	}
	cf = nN
	goto bi
bj:
	m.StepsLeft = b - 1
	nQ = Fn3538(m, 16929196)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		h = c
		i = cf
		j = e
		k = cd
		l = r
		n = J
		p = f
		q = d
		o = 11
		goto a
	}
	an = nQ
	goto bk
bl:
	cg = cf
	goto bm
bn:
	if cg != 0 {
		ha = cg
		hb = an
		goto bv
	}
	nU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ch = nU
	goto bo
bp:
	m.StepsLeft = b - 1
	nW = Fn3537(m, ch)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		h = c
		i = ch
		j = e
		k = an
		l = r
		n = J
		p = f
		q = d
		o = 12
		goto a
	}
	aZ = nW
	goto bq
br:
	m.StepsLeft = b - 1
	nZ = Fn3538(m, 16933692)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		h = c
		i = aZ
		j = e
		k = an
		l = r
		n = J
		p = f
		q = d
		o = 13
		goto a
	}
	a0 = nZ
	goto bs
bt:
	g8 = base.B2i32(aZ != a0)
	if aZ != a0 {
		hr = g8
		ep = a0
		Y = J
		goto bE
	}
	g9 = g8
	goto bu
bw:
	n3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = n3
	ci = s + 24
	goto bx
by:
	ee = 0
	n5 = m.G1
	if n5 == 2 {
		goto e1
	}
	cj = ci
	hc = ee
	hd = ee
e2:
	od = m.G1
	if od == 2 {
		goto e3
	}
	he = ee
e4:
	ok = m.G1
	if ok == 0 {
		goto e5
	}
	ck = hc
	X = hd
e6:
	ol = m.G1
	if ol == 0 {
		goto e7
	}
	ei = ck
e8:
	om = m.G1
	hh = 0
	if base.B2i32(om == hh)|base.B2i32(he == hh) != 0 {
		goto e9
	}
	cl = X
fa:
	op = m.G1
	if op == 0 {
		goto fb
	}
	hi = ei
fc:
	hj = hi
	hk = cl
fd:
	or = m.G1
	if or == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oC = m.G1
	if oC == 1 {
		h = c
		i = a1
		j = e
		k = ci
		l = r
		n = J
		p = f
		q = d
		o = 14
		goto a
	}
	a2 = hn
	goto bz
e1:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 12
	n9 = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(n9)))
	oa = *(*int32)(unsafe.Add(a, uint32(ef)))
	ob = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	cj = oa
	hc = oc
	hd = ob
	goto e2
ff:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cj
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = ei
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 12
	hn = 0
	goto F
e3:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	he = oj
	goto e4
e5:
	hf = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = base.B2i32(hf == 0)
	X = hf
	goto e6
e7:
	if ck != 0 {
		eh = ck
		goto G
	}
	hg = X & 3
	if hg != 0 {
		eh = hg
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(X)))
	if eg&31 == 5 {
		hj = eg
		hk = X
		goto fd
	}
	eh = eg
G:
	ei = eh
	goto e8
e9:
	m.StepsLeft = b - 1
	on = Fn6063(m, X, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		goto ff
	}
	cl = on
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl
	oq = *(*int32)(unsafe.Add(a, uint32(cl)))
	hi = oq
	goto fc
fe:
	hl = hk + 16
	if hj&8192 != 0 {
		goto fg
	}
	hm = hl
fh:
	hn = hm
	goto F
fg:
	os = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = os
	goto fh
bA:
	oE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+12))
	a3 = oF
	goto bB
bC:
	oH = m.G1
	if oH == 2 {
		goto fi
	}
	cm = a1
	ek = r
	el = a2
	em = a3
	en = -1
	je = 0
fj:
	oR = m.G1
	if oR != 0 {
		goto fk
	}
	fn = base.I64_extend_i32_s(em & -2)
fl:
	oS = m.G1
	oT = m.G1
	if oT == 2 {
		goto fm
	}
	ho = 0
fn:
	if base.B2i32(oS == 0)|base.B2i32(ho == 0) != 0 {
		goto fo
	}
	hp = cm
fp:
	o2 = m.G1
	if o2 == 0 {
		hq = hp
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	pc = m.G1
	if pc == 1 {
		h = c
		i = a1
		j = e
		k = a2
		l = r
		n = a3
		p = f
		q = d
		o = 15
		goto a
	}
	eo = hq
	goto bD
fi:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 28
	oL = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(ao)))
	oN = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	xm = *(*int64)(unsafe.Add(a, uint32(ao)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cm = oM
	ek = oQ
	el = oN
	em = oO
	en = oP
	je = xm
	goto fj
fq:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = en
	*(*int64)(unsafe.Add(a, uint32(ap)+20)) = fn
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 28
	hq = 0
	goto H
fk:
	fn = je
	goto fl
fm:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 4
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	ho = oZ
	goto fn
fo:
	m.StepsLeft = b - 1
	o0 = Fn1819(m, cm, ek, el, fn, en, 2)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto fq
	}
	hp = o0
	goto fp
bF:
	pf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cn = pf
	goto bG
bH:
	m.StepsLeft = b - 1
	ph = Fn3537(m, cn)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		h = c
		i = cn
		j = e
		k = ep
		l = r
		n = Y
		p = f
		q = d
		o = 16
		goto a
	}
	eq = ph
	goto bI
bJ:
	hs = 1
	co = base.B2i32(hs == eq)
	a4 = hs
	goto bK
bL:
	if co != 0 {
		eC = co
		eD = a4
		goto s
	}
	pl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cp = pl
	goto bM
bN:
	m.StepsLeft = b - 1
	pn = Fn7511(m, cp)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		h = c
		i = cp
		j = e
		k = a4
		l = r
		n = Y
		p = f
		q = d
		o = 17
		goto a
	}
	cq = pn
	goto bO
bP:
	if cq != 0 {
		eC = cq
		eD = a4
		goto s
	}
	pq = *(*int32)(unsafe.Add(a, _consts[11]))
	pr = *(*int32)(unsafe.Add(a, uint32(s)+24))
	a5 = pr
	cr = pq
	goto bQ
bR:
	ht = 0
	pt = m.G1
	if pt == 2 {
		goto fr
	}
	cs = cr
	hv = ht
fs:
	pA = m.G1
	if pA == 2 {
		goto ft
	}
	hw = ht
fu:
	pH = m.G1
	if pH == 0 {
		goto fv
	}
	a6 = hv
fw:
	pJ = m.G1
	if pJ == 0 {
		goto fx
	}
	et = cs
fy:
	pM = m.G1
	hA = 0
	if base.B2i32(pM == hA)|base.B2i32(hw == hA) != 0 {
		goto fz
	}
fA:
	pO = m.G1
	if pO == 0 {
		goto fB
	}
	eu = et
I:
	pP = m.G1
	if pP == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	pZ = m.G1
	if pZ == 1 {
		h = c
		i = a5
		j = e
		k = cr
		l = r
		n = Y
		p = f
		q = d
		o = 18
		goto a
	}
	ct = hC
	goto bS
fr:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 8
	px = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(hu)))
	pz = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	cs = py
	hv = pz
	goto fs
fD:
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = 0
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 4
	pV = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = et
	*(*int32)(unsafe.Add(a, uint32(hB)+4)) = a6
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 8
	hC = 0
	goto J
ft:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	hw = pG
	goto fu
fv:
	pI = m.G0
	hx = pI - 16
	m.G0 = hx
	a6 = hx
	goto fw
fx:
	if cs == 0 {
		goto fE
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cs+68)))
	er = pK & 16777215
	hy = base.B2i32(255 < uint32(er))
	if hy == 0 {
		goto fF
	}
	hz = hy
fG:
	*(*int32)(unsafe.Add(a, uint32(a6))) = er
	et = hz
	goto fy
fE:
	eu = 2
	goto I
fF:
	pL = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	es = Fn3056(m, pL, er)
	a = m.M
	b = m.StepsLeft
	if es != 2 {
		eu = es
		goto I
	}
	hz = es
	goto fG
fz:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, a6)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		goto fD
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	m.G0 = a6 + 16
	hC = eu
	goto J
bT:
	cu = 0
	hD = 2
	p1 = m.G1
	if p1 == hD {
		goto fH
	}
	a7 = a5
	ev = ct
	cv = cu
	ew = hD
	hE = cu
	hF = cu
fI:
	qc = m.G1
	if qc == 2 {
		goto fJ
	}
	ex = cu
fK:
	qj = m.G1
	if qj == 0 {
		goto fL
	}
	cw = ev
	cx = hE
	ey = hF
fM:
	ql = m.G1
	hG = 0
	if base.B2i32(ql == hG)|base.B2i32(ex == hG) != 0 {
		goto fN
	}
	ez = cw
fO:
	qo = m.G1
	if qo == 0 {
		goto fP
	}
	eA = cv
fQ:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(ex == 1) != 0 {
		goto fR
	}
	hJ = a7
fS:
	qt = m.G1
	if qt == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	qD = m.G1
	if qD == 1 {
		h = c
		i = a5
		j = e
		k = ct
		l = r
		n = Y
		p = f
		q = d
		o = 19
		goto a
	}
	eB = hN
	goto bU
fH:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 24
	p5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(p5)))
	p6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	p7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	p9 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	qa = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	qb = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a7 = p6
	ev = qb
	cv = p7
	ew = p8
	hE = p9
	hF = qa
	goto fI
L:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = hM
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a7
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = ey
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 24
	hN = 0
	goto K
fJ:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 4
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	ex = qi
	goto fK
fL:
	qk = m.G0
	ar = qk - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a7
	cw = ar + 12
	cx = ar
	ey = ar + 8
	goto fM
fN:
	hH = 1
	m.StepsLeft = b - 1
	qm = Fn8331(m, hH, cw, ey, cv, ew)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == hH {
		hK = cw
		hL = cv
		hM = 0
		goto L
	}
	ez = qm
	goto fO
fP:
	qp = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	eA = qp
	goto fQ
fR:
	m.StepsLeft = b - 1
	qr = Fn8332(m, eA, a7, ez)
	a = m.M
	b = m.StepsLeft
	hI = 1
	qs = m.G1
	if qs == hI {
		hK = ez
		hL = eA
		hM = hI
		goto L
	}
	hJ = qr
	goto fS
fT:
	m.G0 = cx + 16
	hN = hJ
	goto K
bV:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = eB
	goto bW
bX:
	qG = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = qG
	cy = s + 24
	goto bY
bZ:
	eE = 0
	qI = m.G1
	if qI == 2 {
		goto fU
	}
	cz = cy
	hO = eE
	hP = eE
fV:
	qQ = m.G1
	if qQ == 2 {
		goto fW
	}
	hQ = eE
fX:
	qX = m.G1
	if qX == 0 {
		goto fY
	}
	cA = hO
	Z = hP
fZ:
	qY = m.G1
	if qY == 0 {
		goto f0
	}
	eI = cA
f1:
	qZ = m.G1
	hT = 0
	if base.B2i32(qZ == hT)|base.B2i32(hQ == hT) != 0 {
		goto f2
	}
	cB = Z
f3:
	q2 = m.G1
	if q2 == 0 {
		goto f4
	}
	hU = eI
f5:
	hV = hU
	hW = cB
f6:
	q4 = m.G1
	if q4 == 0 {
		goto f7
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rf = m.G1
	if rf == 1 {
		h = c
		i = a8
		j = e
		k = cy
		l = r
		n = Y
		p = f
		q = d
		o = 20
		goto a
	}
	a9 = hZ
	goto b0
fU:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 12
	qM = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(eF)))
	qO = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	cz = qN
	hO = qP
	hP = qO
	goto fV
f8:
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = 0
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 4
	rb = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cz
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eI
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 12
	hZ = 0
	goto M
fW:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 4
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	hQ = qW
	goto fX
fY:
	hR = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = base.B2i32(hR == 0)
	Z = hR
	goto fZ
f0:
	if cA != 0 {
		eH = cA
		goto N
	}
	hS = Z & 3
	if hS != 0 {
		eH = hS
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eG&31 == 5 {
		hV = eG
		hW = Z
		goto f6
	}
	eH = eG
N:
	eI = eH
	goto f1
f2:
	m.StepsLeft = b - 1
	q0 = Fn6063(m, Z, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		goto f8
	}
	cB = q0
	goto f3
f4:
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB
	q3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	hU = q3
	goto f5
f7:
	hX = hW + 16
	if hV&8192 != 0 {
		goto f9
	}
	hY = hX
ga:
	hZ = hY
	goto M
f9:
	q5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = q5
	goto ga
b1:
	rh = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+12))
	ba = ri
	goto b2
b3:
	rk = m.G1
	if rk == 2 {
		goto gb
	}
	cC = a8
	eK = r
	eL = a9
	eM = ba
	eN = -1
	jf = 0
gc:
	ru = m.G1
	if ru != 0 {
		goto gd
	}
	fo = base.I64_extend_i32_s(eM)
ge:
	rv = m.G1
	rw = m.G1
	if rw == 2 {
		goto gf
	}
	h0 = 0
gg:
	if base.B2i32(rv == 0)|base.B2i32(h0 == 0) != 0 {
		goto gh
	}
	h2 = cC
gi:
	rF = m.G1
	if rF == 0 {
		h3 = h2
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	rP = m.G1
	if rP == 1 {
		h = c
		i = a8
		j = e
		k = a9
		l = r
		n = ba
		p = f
		q = d
		o = 21
		goto a
	}
	eO = h3
	goto b4
gb:
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn - 28
	ro = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(at)))
	rq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(at)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(at)+16))
	xn = *(*int64)(unsafe.Add(a, uint32(at)+20))
	rt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cC = rp
	eK = rt
	eL = rq
	eM = rr
	eN = rs
	jf = xn
	goto gc
gj:
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = 0
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 4
	rL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(au)+20)) = fo
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 28
	h3 = 0
	goto O
gd:
	fo = jf
	goto ge
gf:
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz - 4
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	h0 = rC
	goto gg
gh:
	h1 = 1
	m.StepsLeft = b - 1
	rD = Fn1819(m, cC, eK, eL, fo, eN, h1)
	a = m.M
	b = m.StepsLeft
	rE = m.G1
	if rE == h1 {
		goto gj
	}
	h2 = rD
	goto gi
b6:
	cD = h4
	goto b7
b8:
	h5 = 0
	rT = m.G1
	if rT == 2 {
		goto gk
	}
	cE = bb
	bc = cD
	h6 = h5
gl:
	r1 = m.G1
	if r1 != 0 {
		goto gm
	}
	bd = 0
gn:
	r2 = m.G1
	r3 = m.G1
	if r3 == 2 {
		goto gp
	}
	h7 = h5
gq:
	if base.B2i32(r2 == 0)|base.B2i32(h7 == 0) != 0 {
		goto gr
	}
	ia = cE
gs:
	sc = m.G1
	if sc == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	sm = m.G1
	if sm == 1 {
		h = c
		i = bb
		j = e
		k = cD
		l = r
		n = av
		p = f
		q = d
		o = 22
		goto a
	}
	cG = ib
	goto b9
gu:
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(se))) = h9
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 4
	si = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cE
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = bd
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 12
	ib = 0
	goto P
gk:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 12
	rX = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(rX)))
	rY = *(*int32)(unsafe.Add(a, uint32(eP)))
	rZ = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	cE = rY
	bc = rZ
	h6 = r0
	goto gl
gm:
	bd = h6
	goto gn
gp:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 4
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	h7 = r9
	goto gq
gr:
	h8 = 1
	h9 = 0
	m.StepsLeft = b - 1
	sa = Fn3242(m, cE, bc, h8, 8, h9, 192)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == h8 {
		goto gu
	}
	ia = sa
	goto gs
gt:
	switch ia + 2 {
	case 0, 4:
		cF = bd
		goto n
	case 1:
		goto gv
	default:
	case 3:
		goto gw
	}
Q:
	cF = 1
n:
	ib = cF
	goto P
gv:
	xp = *(*int64)(unsafe.Add(a, uint32(bc)))
	if 0 <= xp {
		cF = bd
		goto n
	}
	goto Q
gw:
	xo = *(*int64)(unsafe.Add(a, uint32(bc)))
	if 0 <= xo {
		goto Q
	}
	cF = bd
	goto n
ca:
	ic = base.B2i32(cG == 0)
	if cG == 0 {
		bk = c
		aw = bb
		e5 = ic
		bl = av
		bB = f
		goto v
	}
	xq = *(*int64)(unsafe.Add(a, uint32(s)+16))
	so = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = so
	cI = ic
	bx = xq
	goto cb
cc:
	m.StepsLeft = b - 1
	sq = Fn1820(m, cH, r, bx)
	a = m.M
	b = m.StepsLeft
	sr = m.G1
	if sr == 1 {
		h = c
		i = cH
		j = e
		k = cI
		l = r
		n = av
		p = bx
		q = d
		o = 23
		goto a
	}
	eR = sq
	goto cd
cf:
	ie = eS >> 1
	su = *(*int32)(unsafe.Add(a, uint32(e)))
	eT = ie
	be = su
	by = base.I64_extend_i32_s(ie)
	goto cg
ch:
	m.StepsLeft = b - 1
	sw = Fn1820(m, be, r, by)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		h = c
		i = eT
		j = e
		k = be
		l = r
		n = cJ
		p = by
		q = d
		o = 24
		goto a
	}
	eU = sw
	goto ci
cj:
	sA = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = sA
	goto ck
cl:
	sC = m.G1
	if sC == 2 {
		goto gx
	}
	cL = cK
	eW = r
gy:
	sJ = m.G1
	if sJ != 0 {
		goto gz
	}
	eX = eW - 1
gA:
	sK = m.G1
	sL = m.G1
	if sL == 2 {
		goto gB
	}
	ih = 0
gC:
	if base.B2i32(sK == 0)|base.B2i32(ih == 0) != 0 {
		goto gD
	}
	ii = cL
gE:
	sU = m.G1
	if sU == 0 {
		ik = ii
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	s4 = m.G1
	if s4 == 1 {
		h = c
		i = cK
		j = e
		k = bf
		l = r
		n = bg
		p = bz
		q = d
		o = 25
		goto a
	}
	eY = ik
	goto cm
gF:
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = 0
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ + 4
	s0 = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = cL
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = eX
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 8
	ik = 0
	goto R
gx:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 8
	sG = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(ig)))
	sI = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	cL = sH
	eW = sI
	goto gy
gz:
	eX = eW
	goto gA
gB:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	ih = sR
	goto gC
gD:
	m.StepsLeft = b - 1
	sS = Fn1818(m, cL, eX)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		goto gF
	}
	ii = sS
	goto gE
cn:
	s7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if K == 0 {
		goto S
	}
	if K&3 != 0 {
		goto S
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	cM = s8
o:
	bj = s7
	cN = cM
	goto co
S:
	switch K {
	case 0:
		im = 18731348
		goto gG
	default:
	case 2:
		goto gH
	case 6:
		goto gI
	}
	if K&1 != 0 {
		goto gJ
	}
	il = 18732892
gK:
	im = il
gG:
	tb = *(*int32)(unsafe.Add(a, uint32(im)))
	cM = tb
	goto o
gI:
	ta = *(*int32)(unsafe.Add(a, _consts[14]))
	cM = ta
	goto o
gH:
	s9 = *(*int32)(unsafe.Add(a, _consts[15]))
	cM = s9
	goto o
gJ:
	il = 18731276
	goto gK
cp:
	cO = 0
	td = m.G1
	if td == 2 {
		goto gL
	}
	eZ = cN
	in = cO
	io = cO
	ip = cO
gM:
	tm = m.G1
	if tm == 2 {
		goto gN
	}
	iq = cO
gO:
	tt = m.G1
	if tt == 0 {
		goto gP
	}
	cQ = eZ
	e1 = in
	e2 = io
	e3 = ip
gQ:
	tw = m.G1
	ir = 0
	if base.B2i32(tw == ir)|base.B2i32(iq == ir) != 0 {
		goto gR
	}
	cR = cQ
gS:
	tz = m.G1
	if tz == 0 {
		goto gT
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	tL = m.G1
	if tL == 1 {
		h = bj
		i = cN
		j = e
		k = bh
		l = r
		n = bi
		p = bA
		q = d
		o = 26
		goto a
	}
	cT = it
	goto cq
gL:
	te = m.G2
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(te))) = tg - 16
	th = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(th)))
	ti = *(*int32)(unsafe.Add(a, uint32(cP)))
	tj = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	tl = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	eZ = ti
	in = tl
	io = tj
	ip = tk
	goto gM
gU:
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = 0
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 4
	tH = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = e1
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + 16
	it = 0
	goto T
gN:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	iq = ts
	goto gO
gP:
	tu = m.G0
	e0 = tu - 16
	m.G0 = e0
	m.StepsLeft = b - 1
	tv = Fn6025(m, eZ)
	a = m.M
	b = m.StepsLeft
	cQ = tv
	e1 = e0 + 15
	e2 = 0
	e3 = e0
	goto gQ
gR:
	m.StepsLeft = b - 1
	tx = Fn8399(m, cQ, e1, 4621)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		goto gU
	}
	cR = tx
	goto gS
gT:
	if cR == 2 {
		e4 = e2
		goto U
	}
	is = cR + 16
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+1)))
	if tA&32 == 0 {
		e4 = is
		goto U
	}
	tB = *(*int32)(unsafe.Add(a, uint32(is)))
	e4 = tB
U:
	m.G0 = e3 + 16
	it = e4
	goto T
cr:
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3962(m, bj, 16814095, s)
	a = m.M
	b = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		h = bj
		i = cT
		j = e
		k = bh
		l = r
		n = bi
		p = bA
		q = d
		o = 27
		goto a
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	tR = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = tR
	goto cx
cy:
	iu = 0
	tT = m.G1
	if tT == 2 {
		goto gV
	}
	v = aw
	iv = iu
	aa = float64(0)
gW:
	t0 = m.G1
	if t0 == 2 {
		goto gX
	}
	ax = iu
gY:
	t7 = m.G1
	if t7 != 0 {
		goto gZ
	}
	e7 = base.B2i32(v == 0)
g0:
	t8 = m.G1
	if t8 == 0 {
		goto g1
	}
	e8 = e7
g2:
	ua = m.G1
	iy = 0
	if base.B2i32(ua == iy)|base.B2i32(ax == iy) != 0 {
		goto g3
	}
g4:
	uc = m.G1
	if uc == 0 {
		goto g5
	}
	iz = e8
g6:
	ud = m.G1
	if ud == 0 {
		goto g7
	}
	ay = iz
g8:
	uf = m.G1
	if uf == 0 {
		goto g9
	}
ha:
	ug = m.G1
	if base.B2i32(ug == 0)|base.B2i32(ax == 1) != 0 {
		goto hb
	}
	fq = aa
hc:
	ui = m.G1
	if ui == 0 {
		goto hd
	}
	fr = fq
he:
	uj = m.G1
	if base.B2i32(uj == 0)|base.B2i32(ax == 2) != 0 {
		goto hf
	}
	fs = fr
hg:
	ul = m.G1
	if ul == 0 {
		goto hh
	}
	ft = fs
hi:
	um = m.G1
	if base.B2i32(um == 0)|base.B2i32(ax == 3) != 0 {
		goto hj
	}
hk:
	uo = m.G1
	if uo == 0 {
		goto hl
	}
	jh = ft
hm:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(ax == 4) != 0 {
		goto hn
	}
	iC = v
ho:
	us = m.G1
	if us == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	uC = m.G1
	if uC == 1 {
		h = bk
		i = aw
		j = e
		k = bm
		l = r
		n = bl
		p = bB
		q = d
		o = 28
		goto a
	}
	dk = aC
	goto cz
gV:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 16
	tX = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(tX)))
	tY = *(*int32)(unsafe.Add(a, uint32(e6)))
	tZ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	xs = *(*float64)(unsafe.Add(a, uint32(e6)+8))
	v = tY
	iv = tZ
	aa = xs
	goto gW
e:
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = bo
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux + 4
	uy = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = v
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bn
	*(*float64)(unsafe.Add(a, uint32(e9)+8)) = bD
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB + 16
	aC = float64(0)
	goto c
gX:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 4
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	ax = t6
	goto gY
gZ:
	e7 = iv
	goto g0
g1:
	if e7 == 0 {
		goto hq
	}
hr:
	iw = 0
	ix = base.B2i32(v&1 == iw)
	if ix == iw {
		goto hs
	}
	e8 = ix
	goto g2
hq:
	t9 = base.B2i32(v&3 == 0)
	if v&3 == 0 {
		iz = t9
		goto g6
	}
	goto hr
hs:
	aC = base.F64_convert_i32_s(v >> 1)
	goto c
g3:
	m.StepsLeft = b - 1
	Fn4005(m, v, 16798824)
	a = m.M
	b = m.StepsLeft
	ub = m.G1
	if ub == 1 {
		bn = e8
		bD = aa
		bo = 0
		goto e
	}
	goto g4
g5:
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	ue = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = ue&31 - 4
	goto g8
g9:
	switch ay {
	case 0:
		goto ht
	case 1:
		ft = aa
		goto hi
	default:
		jh = aa
		goto hm
	case 6:
	case 11:
		fr = aa
		goto he
	}
	goto ha
ht:
	xt = *(*float64)(unsafe.Add(a, uint32(v+12)))
	aC = xt
	goto c
hb:
	m.StepsLeft = b - 1
	xu = Fn3269(m, v)
	a = m.M
	b = m.StepsLeft
	iA = 1
	uh = m.G1
	if uh == iA {
		bn = ay
		bD = aa
		bo = iA
		goto e
	}
	fq = xu
	goto hc
hd:
	aC = fq
	goto c
hf:
	m.StepsLeft = b - 1
	xv = Fn6084(m, v)
	a = m.M
	b = m.StepsLeft
	uk = m.G1
	if uk == 1 {
		bn = ay
		bD = fr
		bo = 2
		goto e
	}
	fs = xv
	goto hg
hh:
	aC = fs
	goto c
hj:
	m.StepsLeft = b - 1
	Fn4005(m, v, 16798824)
	a = m.M
	b = m.StepsLeft
	un = m.G1
	if un == 1 {
		bn = ay
		bD = ft
		bo = 3
		goto e
	}
	goto hk
hl:
	base.Wasm_trap_unreachable()
	for {
	}
hn:
	iB = 4
	m.StepsLeft = b - 1
	uq = Fn6063(m, v, iB, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	ur = m.G1
	if ur == 1 {
		bn = ay
		bD = jh
		bo = iB
		goto e
	}
	iC = uq
	goto ho
hp:
	xw = *(*float64)(unsafe.Add(a, uint32(iC+12)))
	aC = xw
	goto c
cA:
	iD = 0
	uE = m.G1
	if uE == 2 {
		goto hu
	}
	cV = r
	bp = bm
	iE = iD
	bE = dk
hv:
	uM = m.G1
	if uM != 0 {
		goto hw
	}
	bq = cV - 1
hx:
	uN = m.G1
	if uN == 2 {
		goto hy
	}
	fa = iD
hz:
	uU = m.G1
	iF = 0
	if base.B2i32(uU == iF)|base.B2i32(fa == iF) != 0 {
		goto hA
	}
	cW = cV
hB:
	uX = m.G1
	uY = m.G1
	if uY != 0 {
		goto hC
	}
	if cW != 0 {
		goto p
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(bp)+100))
	iG = uZ + bq*40
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+17)))
	az = iG
	iH = base.B2i32(u0&144 == 0)
hD:
	if iH != 0 {
		goto hE
	}
	iI = 1
hF:
	if iI != 0 {
		goto hG
	}
hH:
	u4 = m.G1
	if u4 == 0 {
		goto hI
	}
V:
	u6 = m.G1
	if u6 == 0 {
		goto hJ
	}
p:
	u8 = m.G1
	if u8 == 0 {
		iN = cW
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	vi = m.G1
	if vi == 1 {
		h = bk
		i = aw
		j = e
		k = bm
		l = r
		n = bl
		p = bB
		q = dk
		o = 29
		goto a
	}
	iO = iN
	goto cB
hu:
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH - 20
	uI = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(uI)))
	uJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	xx = *(*float64)(unsafe.Add(a, uint32(cU)+8))
	uK = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	uL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = uL
	bp = uJ
	iE = uK
	bE = xx
	goto hv
X:
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(va))) = iM
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 4
	ve = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = iL
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = iK
	*(*float64)(unsafe.Add(a, uint32(cX)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = bq
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + 20
	iN = 0
	goto W
hw:
	bq = iE
	goto hx
hy:
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ - 4
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	fa = uT
	goto hz
hA:
	m.StepsLeft = b - 1
	uV = Fn1818(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		iK = cV
		iL = bp
		iM = 0
		goto X
	}
	cW = uV
	goto hB
hC:
	az = bp
	iH = bq
	goto hD
hE:
	iI = uX
	goto hF
hG:
	u1 = m.G1
	if base.B2i32(u1 == 0)|base.B2i32(fa == 1) != 0 {
		goto hK
	}
hL:
	u3 = m.G1
	if u3 == 0 {
		goto V
	}
	goto hH
hK:
	m.StepsLeft = b - 1
	Fn1723(m, az)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	u2 = m.G1
	if u2 == iJ {
		iK = cW
		iL = az
		iM = iJ
		goto X
	}
	goto hL
hI:
	u5 = 1
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(u5)
	goto V
hJ:
	if base.F64_ne(bE, bE) != 0 {
		goto p
	}
	u7 = 8
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(u7)
	*(*float64)(unsafe.Add(a, uint32(az))) = bE
	goto p
cC:
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if iP == 0 {
		goto hM
	}
	vk = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = vk
hN:
	cY = iQ
	goto cD
hM:
	iQ = 0
	goto hN
cE:
	m.StepsLeft = b - 1
	Fn1549(m, cY, D)
	a = m.M
	b = m.StepsLeft
	vm = m.G1
	if vm == 1 {
		h = C
		i = D
		j = cY
		k = L
		l = r
		n = N
		p = O
		q = P
		o = 30
		goto a
	}
	goto cF
cG:
	m.G0 = s + 32
	m.StepsLeft = b
	return C
cH:
	m.StepsLeft = b - 1
	Fn3989(m, aA, 16792991)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		h = aA
		i = br
		j = bs
		k = bt
		l = bu
		n = bv
		p = bC
		q = bF
		o = 31
		goto a
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	vs = m.G1
	if vs == 2 {
		goto hO
	}
	c4 = 16838931
hP:
	vz = m.G1
	if vz == 2 {
		goto hQ
	}
	fc = 0
hR:
	vG = m.G1
	iR = 0
	if base.B2i32(vG == iR)|base.B2i32(fc == iR) != 0 {
		goto hS
	}
	c5 = c4
hT:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(fc == 1) != 0 {
		goto hU
	}
	iT = c5
hV:
	vM = m.G1
	if vM == 0 {
		goto hW
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	vX = m.G1
	if vX == 1 {
		h = fb
		i = cZ
		j = c0
		k = c1
		l = c2
		n = c3
		p = di
		q = dl
		o = 32
		goto a
	}
	c6 = iX
	goto cM
hO:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 4
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	c4 = vy
	goto hP
Z:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = iV
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + iW
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = iU
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW + iW
	iX = 0
	goto Y
hQ:
	vA = m.G2
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = vC - 4
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	fc = vF
	goto hR
hS:
	m.StepsLeft = b - 1
	vH = Fn7516(m, c4)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		iU = c4
		iV = 0
		goto Z
	}
	c5 = vH
	goto hT
hU:
	m.StepsLeft = b - 1
	vK = Fn8404(m, c5)
	a = m.M
	b = m.StepsLeft
	iS = 1
	vL = m.G1
	if vL == iS {
		iU = c5
		iV = iS
		goto Z
	}
	iT = vK
	goto hV
hW:
	iX = iT
	goto Y
cN:
	m.StepsLeft = b - 1
	Fn3962(m, c6, 16873179, 0)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == 1 {
		h = c6
		i = cZ
		j = c0
		k = c1
		l = c2
		n = c3
		p = di
		q = dl
		o = 33
		goto a
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	v2 = m.G1
	if v2 == 2 {
		goto hX
	}
	dc = 16838931
hY:
	v9 = m.G1
	if v9 == 2 {
		goto hZ
	}
	fe = 0
h0:
	wg = m.G1
	iY = 0
	if base.B2i32(wg == iY)|base.B2i32(fe == iY) != 0 {
		goto h1
	}
	dd = dc
h2:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(fe == 1) != 0 {
		goto h3
	}
	i0 = dd
h4:
	wm = m.G1
	if wm == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	wx = m.G1
	if wx == 1 {
		h = fd
		i = c7
		j = c8
		k = c9
		l = da
		n = db
		p = dj
		q = dm
		o = 34
		goto a
	}
	de = i4
	goto cS
hX:
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 - 4
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	dc = v8
	goto hY
ab:
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = i2
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	i3 = 4
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + i3
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = i1
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + i3
	i4 = 0
	goto aa
hZ:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 4
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	fe = wf
	goto h0
h1:
	m.StepsLeft = b - 1
	wh = Fn7516(m, dc)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		i1 = dc
		i2 = 0
		goto ab
	}
	dd = wh
	goto h2
h3:
	m.StepsLeft = b - 1
	wk = Fn8404(m, dd)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	wl = m.G1
	if wl == iZ {
		i1 = dd
		i2 = iZ
		goto ab
	}
	i0 = wk
	goto h4
h5:
	i4 = i0
	goto aa
cT:
	m.StepsLeft = b - 1
	Fn3962(m, de, 16792045, 0)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		h = de
		i = c7
		j = c8
		k = c9
		l = da
		n = db
		p = dj
		q = dm
		o = 35
		goto a
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	wC = m.G1
	if wC == 2 {
		goto h6
	}
	df = 16838931
h7:
	wJ = m.G1
	if wJ == 2 {
		goto h8
	}
	fl = 0
h9:
	wQ = m.G1
	i5 = 0
	if base.B2i32(wQ == i5)|base.B2i32(fl == i5) != 0 {
		goto ia
	}
	dg = df
ib:
	wT = m.G1
	if base.B2i32(wT == 0)|base.B2i32(fl == 1) != 0 {
		goto ic
	}
	i7 = dg
id:
	wW = m.G1
	if wW == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	w7 = m.G1
	if w7 == 1 {
		h = ff
		i = fg
		j = fh
		k = fi
		l = fj
		n = fk
		p = fp
		q = fu
		o = 36
		goto a
	}
	fm = jb
	goto cY
h6:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 4
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	df = wI
	goto h7
ad:
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wY))) = i9
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	ja = 4
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + ja
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = i8
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 + ja
	jb = 0
	goto ac
h8:
	wK = m.G2
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = wM - 4
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	fl = wP
	goto h9
ia:
	m.StepsLeft = b - 1
	wR = Fn7516(m, df)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		i8 = df
		i9 = 0
		goto ad
	}
	dg = wR
	goto ib
ic:
	m.StepsLeft = b - 1
	wU = Fn8404(m, dg)
	a = m.M
	b = m.StepsLeft
	i6 = 1
	wV = m.G1
	if wV == i6 {
		i8 = dg
		i9 = i6
		goto ad
	}
	i7 = wU
	goto id
ie:
	jb = i7
	goto ac
cZ:
	m.StepsLeft = b - 1
	Fn3962(m, fm, 16827139, 0)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		h = fm
		i = fg
		j = fh
		k = fi
		l = fj
		n = fk
		p = fp
		q = fu
		o = 37
		goto a
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7, c, aO, aP, aQ int32
	var L, b8, b9, ca, cb, cc, cd, ce, f, w, aR, aS, cf, cg, N, d int32
	var ch, aT, ci, cj, O, ck, cl, aU, x, y, cm, aV, cn, co, aW, cp int32
	var P, cq, cr, ao, cs, ap, aX, ct, aY, cu, z, aq, n, cv, cw, aZ int32
	var a0, a1, e, ar, a2, cx, cy, A, cz, cA, cB, B, cC, r, cD, cE int32
	var cF, Q, cG, a3, cH, C, cI, cJ, cK, cL, cM, s, cN, cO, cP, cQ int32
	var cR, cS, as, a4, a5, a6, a7, R, cT, cU, cV, cW, cX, cY, cZ, at int32
	var c0, a8, au, S, c1, av, c2, a9, ba, bb, aw, bc, o, D, bd, c3 int32
	var be, ax, E, F, c4, c5, c6, T, c7, bf, c8, c9, ay, da, db, bg int32
	var az, dc, aA, dd, U, de, V, bh, bi, bj, bk, W, X, bl, df, dg int32
	var Y, dh, di, dj, dk, dl, dm, bm, dn, do, Z, aa, dp, dq, dr, ds int32
	var dt, du, dv, bn, dw, dx, bo, dy, dz, bp, dA, dB, dC, dD, dE, dF int32
	var dG, bq, dH, dI, dJ, aB, br, dK, aC, dL, aD, ab, bs, bt, bu, ac int32
	var ad, dM, aE, dN, bv, dO, bw, bx, by, bz, dP, dQ, dR, dS, dT, dU int32
	var t, dV, dW, dX, ae, dY, aF, dZ, bA, G, u, d0, bB, d1, d2, d3 int32
	var aG, bC, d4, p, af, g, d5, ag, d6, ah, bD, bE, bF, H, ai, bG int32
	var d7, d8, aj, d9, ea, eb, ec, ed, ee, bH, ef, eg, ak, al, eh, ei int32
	var ej, ek, el, em, en, bI, eo, ep, bJ, eq, er, bK, es, et, eu, ev int32
	var ew, ex, ey, bL, ez, eA, eB, aH, eC, aI, eD, bM, aJ, am, bN, bO int32
	var bP, bQ, eE, eF, bR, aK, I, aL, eG, eH, aM, eI, bS, eJ, eK, bT int32
	var eL, bU, bV, eM, aN, bW, q, eN, bX, an, eO, h, i, j, k, l int32
	var eP, eQ, eR, eS, eT, eU, J, eV, eW, eX int32
	K = 0
	bY = m.G1
	if bY == 2 {
		goto l
	}
	c = l0
	aO = l1
	aP = K
	aQ = K
	L = K
m:
	b8 = m.G1
	if b8 == 2 {
		goto n
	}
	f = K
o:
	w = aO
	aR = aP
	aS = aQ
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto q
	}
	N = aR
	d = aS
r:
	ch = m.G1
	aT = 0
	if base.B2i32(ch == aT)|base.B2i32(f == aT) != 0 {
		goto s
	}
	O = w
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	x = O
	y = N
v:
	cm = m.G1
	if y != 0 {
		goto w
	}
	aV = 1
x:
	if aV == 0 {
		ao = x
		goto i
	}
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	P = x
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = P
i:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	aX = ao
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	z = aX
	aq = y
	n = L
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	a1 = d
G:
	e = z
	ar = aq
	a2 = a1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto I
	}
	A = a2
J:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	B = ar
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	r = A
N:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	Q = B
P:
	cG = m.G1
	if Q != 0 {
		goto Q
	}
	a3 = 1
R:
	if a3 == 0 {
		an = r
		goto d
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	aF = Q
T:
	dZ = m.G1
	if dZ == 0 {
		goto U
	}
	G = aF
	u = r
V:
	d0 = m.G1
	if G != 0 {
		goto W
	}
	bB = 1
X:
	if bB != 0 {
		goto Y
	}
Z:
	d3 = m.G1
	if d3 == 0 {
		goto aa
	}
	bC = e
ab:
	d4 = m.G1
	if d4 == 0 {
		q = u
		goto b
	}
	p = bC
	af = G
	g = u
ac:
	d5 = m.G1
	if d5 != 0 {
		goto ad
	}
	ag = base.B2i32(p == 0)
ae:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	bD = p
	bE = af
	bF = ag
ag:
	H = bD
	ai = bE
	bG = bF
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	aj = bG
aj:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto ak
	}
	aI = aj
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	bO = H
	bP = ai
	bQ = aI
an:
	eE = m.G1
	if eE == 0 {
		goto ao
	}
	bR = bP
ap:
	aK = bO
	I = bR
	aL = bQ
j:
	eG = m.G1
	if eG == 0 {
		goto aq
	}
	aM = aK
ar:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
	bT = c
at:
	eL = m.G1
	if eL == 0 {
		goto au
	}
	bU = I
	bV = g
av:
	eM = m.G1
	if eM == 0 {
		goto aw
	}
	bW = bV
ax:
	q = bW
b:
	eN = m.G1
	if eN != 0 {
		goto ay
	}
	bX = 0
az:
	an = bX
d:
	eO = m.G1
	if eO == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = b3
	aO = b7
	aP = b5
	aQ = b4
	L = b6
	goto m
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = l
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	m.StepsLeft = b
	return 0
n:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto o
q:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = cg
	d = w
	goto r
s:
	m.StepsLeft = b - 1
	ci = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = w
		i = N
		j = d
		k = L
		l = 0
		goto a
	}
	O = ci
	goto t
u:
	if O != 0 {
		goto aB
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cl&129 != 0 {
		q = d
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = aU
	y = base.B2i32(aU == 0)
	goto v
aB:
	m.StepsLeft = b
	return O & 2
w:
	aV = cm
	goto x
y:
	m.StepsLeft = b - 1
	co = Fn1837(m, c, x)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cp = m.G1
	if cp == aW {
		h = x
		i = y
		j = d
		k = L
		l = aW
		goto a
	}
	P = co
	goto z
A:
	cr = base.B2i32(P == 0)
	if P == 0 {
		ao = cr
		goto i
	}
	m.StepsLeft = b
	return 2
B:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap != 0 {
		w = ap
		aR = y
		aS = d
		goto p
	}
	aX = ap
	goto C
D:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = cu
	aq = aY
	n = base.B2i32(aY&4096 == 0)
	goto E
F:
	if n != 0 {
		p = z
		af = aq
		g = d
		goto ac
	}
	cw = base.B2i32(z == 0)
	if z == 0 {
		q = cw
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = base.B2i32(aZ == 0)
	if aZ == 0 {
		q = a0
		goto b
	}
	a1 = a0
	goto G
I:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = cy
	goto J
K:
	m.StepsLeft = b - 1
	cA = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = ar
		j = A
		k = n
		l = 2
		goto a
	}
	B = cA
	goto L
M:
	if B != 0 {
		bU = B
		bV = A
		goto av
	}
	r = 2
	goto N
O:
	m.StepsLeft = b - 1
	cE = Fn2151(m, c, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = e
		i = B
		j = r
		k = n
		l = 3
		goto a
	}
	Q = cE
	goto P
Q:
	a3 = cG
	goto R
S:
	C = 0
	cI = m.G1
	if cI == 2 {
		goto aC
	}
	as = e
	a4 = C
	a5 = C
	a6 = C
	a7 = C
	R = c
aD:
	cT = m.G1
	if cT == 2 {
		goto aE
	}
	at = C
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	au = as
	S = a4
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	a9 = au
	ba = a5
	bb = a7
aJ:
	aw = a9
	bc = S
	o = ba
	D = a6
	bd = bb
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
	ax = aw
	E = bc
	F = bd
aM:
	c4 = m.G1
	if c4 == 0 {
		goto aN
	}
	T = ax
aO:
	c7 = m.G1
	bf = 0
	if base.B2i32(c7 == bf)|base.B2i32(at == bf) != 0 {
		goto aP
	}
	ay = T
aQ:
	da = m.G1
	if da == 0 {
		goto aR
	}
	bg = ay
aS:
	az = bg
aT:
	dc = m.G1
	if dc != 0 {
		goto aU
	}
	aA = base.B2i32(az&8 == 0)
aV:
	dd = m.G1
	if dd == 0 {
		goto aW
	}
	bi = aA
	bj = E
	bk = D
aX:
	W = bi
	X = bj
	bl = bk
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto aZ
	}
	Y = bl
a0:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(at == 1) != 0 {
		goto a1
	}
	aC = Y
a2:
	dL = m.G1
	if dL == 0 {
		goto a3
	}
	bt = X
	bu = aC
a4:
	ac = bt
	ad = bu
e:
	dM = m.G1
	if dM == 0 {
		goto a5
	}
f:
	bv = 0
	dO = m.G1
	if dO == bv {
		ae = bv
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dY = m.G1
	if dY == 1 {
		h = e
		i = Q
		j = r
		k = n
		l = 4
		goto a
	}
	aF = ae
	goto T
aC:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 24
	cM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = cS
	a4 = cO
	a5 = cP
	a6 = cQ
	a7 = cR
	R = cN
	goto aD
k:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bz
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = F
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	ae = 0
	goto c
aE:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	at = cZ
	goto aF
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(as)+24))
	au = base.B2i32(a8 == 0)
	S = a8
	goto aH
aI:
	if au != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	c2 = base.B2i32(av <= 0)
	if av <= 0 {
		goto f
	}
	a9 = av
	ba = S + 8
	bb = c2
	goto aJ
aL:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(o)+13)))
	ax = be
	E = base.B2i32(be&4 == 0)
	F = aw
	goto aM
aN:
	if E != 0 {
		az = ax
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	T = c6
	goto aO
aP:
	m.StepsLeft = b - 1
	c8 = Fn2153(m, R, T)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bw = T
		bx = E
		by = D
		bz = 0
		goto k
	}
	ay = c8
	goto aQ
aR:
	if ay != 0 {
		ae = 2
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(o)+13)))
	bg = db
	goto aS
aU:
	aA = az
	goto aV
aW:
	if aA != 0 {
		ac = E
		ad = D
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+32))
	de = base.B2i32(U == 0)
	if U == 0 {
		ac = de
		ad = D
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bh = base.B2i32(V <= 0)
	if V <= 0 {
		ac = V
		ad = bh
		goto e
	}
	bi = U + 8
	bj = V + 1
	bk = bh
	goto aX
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = dg
	goto a0
a1:
	di = m.G1
	if di == 2 {
		goto a6
	}
	Z = R
	aa = Y
a7:
	dp = m.G1
	if dp == 2 {
		goto a8
	}
	bn = 0
a9:
	dw = m.G1
	if dw|aa == 0 {
		goto ba
	}
	dx = m.G1
	bo = 0
	if base.B2i32(dx == bo)|base.B2i32(bn == bo) != 0 {
		goto bb
	}
	bp = Z
bc:
	dA = m.G1
	if dA == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dK = m.G1
	if dK == br {
		bw = W
		bx = X
		by = Y
		bz = br
		goto k
	}
	aC = aB
	goto a2
a6:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bm)))
	do = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Z = dn
	aa = do
	goto a7
be:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = Z
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aa
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	aB = 0
	goto g
a8:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bn = dv
	goto a9
ba:
	aB = 0
	goto g
bb:
	m.StepsLeft = b - 1
	dy = Fn1837(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto be
	}
	bp = dy
	goto bc
bd:
	aB = bp
	goto g
a3:
	if aC != 0 {
		ae = 2
		goto c
	}
	aD = 1
	ab = X - aD
	bs = base.B2i32(aD < ab)
	if aD < ab {
		W = W + 16
		X = ab
		bl = bs
		goto aY
	}
	bt = ab
	bu = bs
	goto a4
a5:
	aE = 1
	dN = base.B2i32(aE < F)
	if aE < F {
		aw = F - aE
		bc = ac
		o = o + 48
		D = ad
		bd = dN
		goto aK
	}
	goto f
U:
	if aF != 0 {
		an = r
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = base.B2i32(bA == 0)
	u = bA
	goto V
W:
	bB = d0
	goto X
Y:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 5) != 0 {
		goto bf
	}
bg:
	goto Z
bf:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = e
		i = G
		j = u
		k = n
		l = 5
		goto a
	}
	goto bg
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aG != 0 {
		e = aG
		ar = G
		a2 = u
		goto H
	}
	bC = aG
	goto ab
ad:
	ag = n
	goto ae
af:
	if ag != 0 {
		aK = p
		I = af
		aL = ag
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if ah <= 0 {
		aK = p
		I = af
		aL = ah
		goto j
	}
	bD = p + 8
	bE = ah + 1
	bF = ah
	goto ag
ai:
	d8 = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = d8
	goto aj
ak:
	ea = m.G1
	if ea == 2 {
		goto bh
	}
	ak = c
	al = aj
bi:
	eh = m.G1
	if eh == 2 {
		goto bj
	}
	bI = 0
bk:
	eo = m.G1
	if eo|al == 0 {
		goto bl
	}
	ep = m.G1
	bJ = 0
	if base.B2i32(ep == bJ)|base.B2i32(bI == bJ) != 0 {
		goto bm
	}
	bK = ak
bn:
	es = m.G1
	if es == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eC = m.G1
	if eC == 1 {
		h = H
		i = ai
		j = g
		k = aj
		l = 6
		goto a
	}
	aI = aH
	goto al
bh:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bH)))
	eg = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ak = ef
	al = eg
	goto bi
bp:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ak
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = al
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	aH = 0
	goto h
bj:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bI = en
	goto bk
bl:
	aH = 0
	goto h
bm:
	m.StepsLeft = b - 1
	eq = Fn1837(m, ak, al)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto bp
	}
	bK = eq
	goto bn
bo:
	aH = bK
	goto h
am:
	if aI != 0 {
		goto bq
	}
	bM = H + 16
	aJ = 1
	am = ai - aJ
	bN = base.B2i32(aJ < am)
	if aJ < am {
		H = bM
		ai = am
		bG = bN
		goto ah
	}
	bO = bM
	bP = am
	bQ = bN
	goto an
bq:
	m.StepsLeft = b
	return 2
ao:
	eF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = eF
	goto ap
aq:
	if I&16777216 == 0 {
		q = g
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aM = eH
	goto ar
as:
	bS = 1
	m.StepsLeft = b - 1
	eJ = Fn2152(m, c, aM, bS)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bS {
		h = aM
		i = I
		j = g
		k = aL
		l = 7
		goto a
	}
	bT = eJ
	goto at
au:
	if bT == 0 {
		q = g
		goto b
	}
	m.StepsLeft = b
	return 2
aw:
	aN = 2
	if bU&aN != 0 {
		an = aN
		goto d
	}
	bW = aN
	goto ax
ay:
	bX = q
	goto az
aA:
	m.StepsLeft = b
	return an
}
func Fn1849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, e, p, q, c, d, r, s, t, u, v, w int32
	var x, f, y, z, g, A, B, h, C, D, E, F, G, H, I, i int32
	var J, K, L int32
	j = m.G1
	if j == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	y = m.G1
	if y|d == 0 {
		goto e
	}
	z = m.G1
	g = 0
	if base.B2i32(z == g)|base.B2i32(f == g) != 0 {
		goto f
	}
	h = c
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 8
	o = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = p
	d = q
	goto b
i:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	A = Fn1837(m, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto i
	}
	h = A
	goto g
h:
	m.StepsLeft = b
	return h
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, gE, gF, gG, gH, gI, y, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, gX, L, B, aj, ak, U, aa, ek, cT, bt, aW int32
	var el, cU, V, C, em, gY, gZ, g0, g1, g2, g3, g4, d, g5, g6, en int32
	var eo, bu, s, cV, g7, bv, g8, ep, g9, ha, eq, hb, hc, er, hd, bw int32
	var t, c, he, hf, hg, bx, Q, hh, aX, es, hi, et, eu, cW, by, hj int32
	var hk, ev, hl, cX, hm, cY, cZ, hn, ew, ex, ho, aY, aZ, hp, ey, hq int32
	var hr, hs, c0, ht, c1, hu, hv, hw, ez, a0, c2, hx, eA, c3, bz, c4 int32
	var hy, eB, bA, bB, hz, eC, hA, hB, hC, bC, hD, hE, eD, bD, hF, eE int32
	var eF, hG, c5, hH, hI, hJ, hK, bE, bF, e, bG, hL, hM, hN, R, hO int32
	var a1, bH, hP, eG, c6, hQ, F, hR, hS, al, hT, eH, c7, hU, aw, ab int32
	var a2, ax, hV, bI, hW, a3, eI, hX, eJ, hY, hZ, eK, c8, c9, h0, bJ int32
	var bK, h1, h2, h3, a4, a5, N, am, h4, eL, h5, h6, bL, da, h7, eM int32
	var h8, a6, bM, h9, ia, ib, eN, eO, ic, W, id, ay, ie, bN, ig, ih int32
	var ii, ij, bO, db, bP, bQ, ik, eP, il, v, G, a7, D, w, x, az int32
	var bR, im, in, z, io, ip, iq, bS, dc, ir, S, dd, is, it, iu, a8 int32
	var iv, eQ, a9, ba, H, iw, eR, ix, iy, iz, iA, eS, eT, bb, iB, iC int32
	var eU, de, iD, iE, df, bc, iF, bT, iG, iH, bU, bV, iI, iJ, iK, bd int32
	var iL, iM, eV, eW, eX, X, aA, dg, eY, eZ, iN, e0, iO, iP, bW, e1 int32
	var e2, dh, e3, di, iQ, e4, e5, e6, iR, e7, e8, dj, e9, iS, fa, iT int32
	var fb, O, be, dk, dl, iU, bf, bX, iV, iW, fc, iX, bY, an, dm, fd int32
	var fe, bg, ff, iY, fg, dn, do, bZ, dp, iZ, i0, dq, bh, bi, T, i1 int32
	var bj, i2, fh, i3, i4, i5, b0, i6, fi, i7, b1, i8, i9, fj, fk, dr int32
	var b2, ja, b3, ds, b4, jb, jc, jd, dt, fl, du, dv, b5, dw, je, fm int32
	var jf, b6, ac, b7, jg, jh, ji, bk, jj, b8, ad, jk, jl, jm, fn, fo int32
	var b9, Y, jn, dx, jo, jp, jq, jr, js, dy, jt, ju, jv, Z, fp, fq int32
	var jw, jx, jy, jz, jA, jB, jC, ca, jD, jE, jF, cb, aB, jG, fr, fs int32
	var ft, fu, dz, dA, jH, fv, jI, jJ, dB, jK, aC, dC, ae, jL, jM, cc int32
	var jN, jO, fw, jP, cd, fx, fy, jQ, jR, fz, jS, dD, jT, dE, jU, jV int32
	var jW, fA, fB, jX, dF, dG, dH, dI, jY, jZ, j0, j1, j2, j3, dJ, j4 int32
	var j5, j6, bl, j7, aD, j8, j9, aE, fC, ka, kb, kc, kd, ke, kf, kg int32
	var kh, ce, ki, kj, kk, kl, km, kn, ko, fD, kp, bm, kq, cf, kr, ks int32
	var dK, kt, fE, ku, kv, kw, kx, ky, kz, fF, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, I, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, af, cg, fG, fH, bn, ch, bo, P, ci, dL, cj int32
	var ck, bp, k0, k1, k2, k3, k4, k5, k6, ao, k7, k8, fI, f, cl, k9 int32
	var fJ, fK, fL, fM, cm, dM, cn, la, co, lb, fN, lc, ld, dN, le, fO int32
	var ap, cp, ag, cq, lf, lg, cr, lh, fP, li, lj, fQ, lk, cs, ll, fR int32
	var fS, lm, dO, fT, ct, dP, dQ, ah, ln, fU, fV, ai, J, fW, fX, aF int32
	var fY, aq, ar, lo, lp, lq, fZ, lr, ls, f0, f1, as, dR, dS, lt, lu int32
	var cu, cv, lv, lw, lx, dT, f2, ly, lz, f3, lA, f4, lB, aG, cw, dU int32
	var lC, cx, cy, lD, lE, lF, cz, cA, lG, dV, cB, cC, f5, cD, at, dW int32
	var dX, f6, lH, lI, f7, cE, dY, lJ, cF, cG, lK, lL, lM, cH, cI, lN int32
	var dZ, d0, cJ, f8, f9, ga, gb, bq, gc, d1, d2, lO, lP, lQ, lR, aH int32
	var cK, aI, aJ, aK, lS, gd, cL, ge, d3, d4, d5, lT, d6, d7, d8, cM int32
	var d9, ea, cN, eb, lU, cO, gf, gg, ec, gh, ed, gi, gj, lV, cP, lW int32
	var lX, lY, ee, gk, gl, gm, gn, gp, ef, cQ, gq, eg, lZ, l6, l7, gr int32
	var gs, l8, gt, eh, l9, gu, au, ma, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, mb, mc, md, me, mf, mg, K, mh, mi, mj, gv, mk, av int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, cR, mu, mv, mw, mx, my, mz int32
	var mA, gw, mB, br, mC, cS, mD, mE, ei, mF, gx, mG, mH, mI, mJ, mK int32
	var mL, gy, mM, mN, mO, mP, mQ, mR, mS, ej, mT, mU, mV, mW, gz, E int32
	var mX, g, h, i, j, k, l, n, o, p, q, r, mY, mZ, m0, m1 int32
	var m2, m3, A, m4, m5, m6 int32
	var m7, gA, m8, gB, bs, m9, gC, na, nb, gD, nc int64
	u = 0
	gE = m.G1
	if gE == 2 {
		goto D
	}
	L = l0
	B = l1
	aj = l2
	ak = l3
	U = l4
	aa = l5
	ek = u
	cT = u
	bt = u
	aW = u
	el = u
	cU = u
	V = u
	C = u
	em = u
E:
	gY = m.G1
	if gY == 2 {
		goto F
	}
	d = u
G:
	g5 = m.G1
	if g5 == 0 {
		goto H
	}
	bu = ek
	s = el
	cV = em
I:
	g7 = m.G1
	if g7 == 0 {
		goto J
	}
	bv = bu
K:
	g8 = m.G1
	ep = 0
	if base.B2i32(g8 == ep)|base.B2i32(d == ep) != 0 {
		goto L
	}
M:
	ha = m.G1
	if ha == 0 {
		E = bv
		goto b
	}
	eq = bv
N:
	hb = m.G1
	if hb == 0 {
		goto O
	}
	bw = eq
	t = cT
	c = cU
P:
	he = m.G1
	if he == 0 {
		goto Q
	}
	bx = bw
	Q = bt
R:
	hh = m.G1
	if hh == 0 {
		goto S
	}
	cW = bx
	by = aW
T:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	cX = cW
V:
	hm = m.G1
	if hm == 0 {
		a0 = cX
		c2 = by
		goto n
	}
	cY = cX
	cZ = by
o:
	hn = m.G1
	if hn == 0 {
		goto W
	}
	aY = cY
	aZ = cZ
X:
	hp = m.G1
	if aY != 0 {
		goto Y
	}
	ey = 1
Z:
	if ey != 0 {
		goto aa
	}
	c1 = aY
ab:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	ez = c1
ad:
	a0 = ez
	c2 = aZ
n:
	hx = m.G1
	if a0 != 0 {
		goto ae
	}
	eA = 1
af:
	if eA == 0 {
		E = a0
		goto b
	}
	c3 = a0
	bz = Q
	c4 = c2
p:
	hy = m.G1
	if hy == 0 {
		goto ag
	}
	bA = c3
	bB = c4
ah:
	hz = m.G1
	if bB != 0 {
		goto ai
	}
	eC = 1
aj:
	if eC != 0 {
		goto ak
	}
	bD = bA
al:
	hF = m.G1
	if hF == 0 {
		goto am
	}
	bE = aa
	bF = bD
	e = bz
	bG = bB
an:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	R = bE
ap:
	hO = m.G1
	if hO == 0 {
		goto aq
	}
	aw = R
	ab = bF
	a2 = bG
	ax = V
ar:
	hV = m.G1
	if hV == 0 {
		goto as
	}
	bI = L
at:
	hW = m.G1
	if hW|bI == 0 {
		goto au
	}
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
aw:
	eK = bI
	c8 = B
	c9 = t
ax:
	h0 = m.G1
	if h0 == 0 {
		goto ay
	}
	bJ = eK
	bK = ab
az:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
aB:
	h3 = m.G1
	if h3 == 0 {
		E = bK
		goto b
	}
	a4 = bJ
	a5 = c8
	N = bK
	am = c9
aC:
	h4 = m.G1
	if h4 == 0 {
		goto aD
	}
	bL = aw
	da = a2
aE:
	h7 = m.G1
	if h7 == 0 {
		goto aF
	}
	a6 = bL
	bM = da
aG:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(d == 8) != 0 {
		goto aH
	}
aI:
	ib = m.G1
	if ib == 0 {
		v = a4
		G = a5
		a7 = a6
		D = N
		w = am
		x = bM
		az = ax
		bR = C
		goto i
	}
	eN = a6
	eO = bM
aJ:
	ic = m.G1
	if ic == 0 {
		goto aK
	}
	bO = eN
	db = eO
	bP = ax
	bQ = C
aL:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 9) != 0 {
		goto aM
	}
aN:
	v = a4
	G = a5
	a7 = bO
	D = N
	w = am
	x = db
	az = bP
	bR = bQ
i:
	im = m.G1
	if im == 0 {
		goto aO
	}
	z = bR
aP:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
aR:
	iq = m.G1
	if iq == 0 {
		goto aS
	}
	a9 = a7
	ba = w
	H = az
aT:
	iw = m.G1
	if a9 != 0 {
		goto aU
	}
	eR = 1
aV:
	if eR == 0 {
		df = a9
		bc = ba
		goto q
	}
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 11) != 0 {
		goto aW
	}
aX:
	iz = m.G1
	if iz == 0 {
		goto aY
	}
	de = a9
aZ:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 12) != 0 {
		goto a0
	}
a1:
	df = de
	bc = ba
q:
	iF = m.G1
	if iF != 0 {
		goto a2
	}
	bT = base.B2i32(e == 0)
a3:
	iG = m.G1
	if iG == 0 {
		goto a4
	}
	bU = bT
	bV = D
a5:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	bd = bV
a7:
	iL = m.G1
	if iL == 0 {
		goto a8
	}
	dn = bU
	do = bd
	bZ = bc
	dp = c
a9:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(d == 14) != 0 {
		goto ba
	}
bb:
	dq = dn
	bh = do
	bi = bZ
	T = dp
r:
	i1 = m.G1
	if i1 == 0 {
		goto bc
	}
	bj = dq
bd:
	i2 = m.G1
	if bj != 0 {
		goto be
	}
	fh = 1
bf:
	if fh != 0 {
		goto bg
	}
	b1 = bh
bh:
	i8 = m.G1
	if i8 == 0 {
		goto bi
	}
	b3 = G
	ds = bj
	b4 = bi
bj:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 16) != 0 {
		goto bk
	}
bl:
	jd = m.G1
	if jd == 0 {
		goto bm
	}
	fl = b1
bn:
	du = b3
	dv = ds
	b5 = fl
	dw = b4
s:
	je = m.G1
	if je == 0 {
		goto bo
	}
	b6 = du
	ac = dv
	b7 = dw
bp:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 17) != 0 {
		goto bq
	}
	bk = b5
br:
	jj = m.G1
	if jj == 0 {
		goto bs
	}
	b9 = b6
	Y = b7
bt:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 18) != 0 {
		goto bu
	}
	aD = bk
bv:
	j8 = m.G1
	j9 = m.G1
	if j9 != 0 {
		goto bw
	}
	aE = base.B2i32(aD == 0)
bx:
	if aE != 0 {
		goto by
	}
	fC = 1
bz:
	if fC != 0 {
		goto bA
	}
bB:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	av = aD
bD:
	ml = m.G1
	if ml == 0 {
		goto bE
	}
bF:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(d == 21) != 0 {
		goto bG
	}
bH:
	mS = m.G1
	if mS == 0 {
		goto bI
	}
	ej = aE
bJ:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(d == 22) != 0 {
		goto bK
	}
bL:
	mV = m.G1
	if mV == 0 {
		goto bM
	}
	gz = av
bN:
	E = gz
b:
	mX = m.G1
	if mX == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 60
	gI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(y)))
	gK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gP = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gQ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gR = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(y)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(y)+44))
	gU = *(*int32)(unsafe.Add(a, uint32(y)+48))
	gV = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gW = *(*int32)(unsafe.Add(a, uint32(y)+56))
	gX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	L = gJ
	B = gX
	aj = gK
	ak = gL
	U = gM
	aa = gN
	ek = gO
	cT = gP
	bt = gU
	aW = gQ
	el = gR
	cU = gS
	V = gT
	C = gV
	em = gW
	goto E
a:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = r
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = cV
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 60
	m.StepsLeft = b
	return 0
F:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	d = g4
	goto G
H:
	g6 = m.G0
	en = g6 - 48
	m.G0 = en
	eo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bu = base.B2i32(2 < uint32(eo))
	s = en
	cV = eo
	goto I
J:
	if bu != 0 {
		eq = bu
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 78124
	*(*int32)(unsafe.Add(a, uint32(s))) = 16837834
	bv = 11
	goto K
L:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, s)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		g = L
		h = B
		i = aa
		j = bv
		k = cT
		l = bt
		n = aW
		o = cU
		p = V
		q = C
		r = 0
		goto a
	}
	goto M
O:
	hc = *(*int32)(unsafe.Add(a, uint32(B)+72))
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(er)+12)))
	bw = base.B2i32(hd == 0)
	t = hc
	c = er
	goto P
Q:
	if bw != 0 {
		c3 = bw
		bz = bt
		c4 = aW
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	bx = base.B2i32(hg&4 == 0)
	Q = hf
	goto R
S:
	if bx != 0 {
		cY = bx
		cZ = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+24))
	es = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	hi = base.B2i32(uint32(es) < uint32(aX))
	if uint32(es) < uint32(aX) {
		cY = hi
		cZ = aX
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	eu = base.B2i32(et == 0)
	if et == 0 {
		c3 = eu
		bz = Q
		c4 = aX
		goto p
	}
	cW = eu
	by = aX
	goto T
U:
	m.StepsLeft = b - 1
	hk = Fn1746(m, t)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hl = m.G1
	if hl == ev {
		g = L
		h = B
		i = aa
		j = cW
		k = t
		l = Q
		n = by
		o = c
		p = V
		q = C
		r = ev
		goto a
	}
	cX = hk
	goto V
W:
	ew = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	if ew != 0 {
		E = ew
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+168))
	ho = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	aY = base.B2i32(uint32(ho) <= uint32(ex))
	aZ = ex
	goto X
Y:
	ey = hp
	goto Z
aa:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 2) != 0 {
		goto bP
	}
	c0 = aY
bQ:
	ht = m.G1
	if ht == 0 {
		a0 = c0
		c2 = aZ
		goto n
	}
	c1 = c0
	goto ab
bP:
	m.StepsLeft = b - 1
	hr = Fn1747(m, t)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = L
		h = B
		i = aa
		j = aY
		k = t
		l = Q
		n = aZ
		o = c
		p = V
		q = C
		r = 2
		goto a
	}
	c0 = hr
	goto bQ
ac:
	m.StepsLeft = b - 1
	hv = Fn1748(m, t)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		g = L
		h = B
		i = aa
		j = c1
		k = t
		l = Q
		n = aZ
		o = c
		p = V
		q = C
		r = 3
		goto a
	}
	ez = hv
	goto ad
ae:
	eA = hx
	goto af
ag:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(t)+28)))
	bA = eB
	bB = base.B2i32(eB&2 == 0)
	goto ah
ai:
	eC = hz
	goto aj
ak:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 4) != 0 {
		goto bR
	}
	bC = bA
bS:
	hD = m.G1
	if hD != 0 {
		goto bT
	}
	if bC != 0 {
		E = bC
		goto b
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(t)+28)))
	eD = hE
bU:
	bD = eD
	goto al
bR:
	m.StepsLeft = b - 1
	hB = Fn1746(m, t)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		g = L
		h = B
		i = aa
		j = bA
		k = t
		l = bz
		n = bB
		o = c
		p = V
		q = C
		r = 4
		goto a
	}
	bC = hB
	goto bS
bT:
	eD = bC
	goto bU
am:
	eE = 0
	if aa != 0 {
		c5 = eE
		goto t
	}
	eF = 0
	if bD&8 == eF {
		c5 = eF
		goto t
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c5 = hG
t:
	hH = bD & 65527
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(hH)
	hI = *(*int32)(unsafe.Add(a, _consts[16]))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+228))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+52))
	bE = hK
	bF = hI
	e = c5
	bG = eE
	goto an
ao:
	m.StepsLeft = b - 1
	hM = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, bE, U, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		g = L
		h = B
		i = bE
		j = bF
		k = t
		l = e
		n = bG
		o = c
		p = V
		q = C
		r = 5
		goto a
	}
	R = hM
	goto ap
aq:
	if R == 0 {
		goto bV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(bH)))
	eG = 0
	c6 = base.B2i32(hP == eG)
	if c6 == eG {
		goto bW
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	F = hQ
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bs
	hR = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bs
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 48
	hS = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(hS)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hR
	al = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(al)))
	if hT == 0 {
		F = al
		goto bX
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	gC = 1
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = m9 + gC
	na = *(*int64)(unsafe.Add(a, uint32(al)+32))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = na + gC
	if al == 0 {
		goto bY
	}
	nb = *(*int64)(unsafe.Add(a, uint32(al)+32))
	c7 = al
	gD = nb
bZ:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+28)))
	aw = hU
	ab = c7
	a2 = base.B2i32(gD < 2)
	ax = c6
	goto ar
bV:
	v = L
	G = B
	a7 = R
	D = 0
	w = t
	x = bG
	az = V
	bR = C
	goto i
bW:
	m7 = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = m7 + gA
	m8 = *(*int64)(unsafe.Add(a, uint32(bH)+32))
	gB = m8 + gA
	*(*int64)(unsafe.Add(a, uint32(bH)+32)) = gB
	c7 = bH
	gD = gB
	goto bZ
bY:
	eH = 0
	v = L
	G = B
	a7 = R
	D = eH
	w = t
	x = eH
	az = c6
	bR = C
	goto i
as:
	if a2 != 0 {
		a4 = L
		a5 = B
		N = ab
		am = t
		goto aC
	}
	bI = base.B2i32(aw&32 == 0)
	goto at
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(a3)+144))
	*(*int32)(unsafe.Add(a, uint32(a3)+144)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = eI
	hX = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	eJ = hX - 1
	*(*int32)(unsafe.Add(a, uint32(a3)+128)) = eJ
	eK = eJ
	c8 = eI
	c9 = a3
	goto ax
av:
	m.StepsLeft = b - 1
	Fn1712(m, ab)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		g = bI
		h = B
		i = aw
		j = ab
		k = t
		l = e
		n = a2
		o = c
		p = ax
		q = C
		r = 6
		goto a
	}
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 67624
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 16837834
	bJ = s + 16
	bK = 11
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, bJ)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = bJ
		h = c8
		i = aw
		j = bK
		k = c9
		l = e
		n = a2
		o = c
		p = ax
		q = C
		r = 7
		goto a
	}
	goto aB
aD:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(am)+28)))
	h5 = eL | aw&8
	*(*uint16)(unsafe.Add(a, uint32(am)+28)) = uint16(h5)
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bL = base.B2i32(h6 == 0)
	da = eL
	goto aE
aF:
	if bL != 0 {
		eN = bL
		eO = da
		goto aJ
	}
	eM = 1
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = h8 + eM
	bM = eM
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2007(m, N, a6)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = a4
		h = a5
		i = a6
		j = N
		k = am
		l = e
		n = bM
		o = c
		p = ax
		q = C
		r = 8
		goto a
	}
	goto aI
aK:
	W = *(*int32)(unsafe.Add(a, uint32(N)+12))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(N)+28)))
	if id&2 == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if N == ie {
		goto b0
	}
b1:
	bN = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if bN == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+44)) = ay
	if ay != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bN
j:
	nc = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = nc - 1
	ih = *(*int32)(unsafe.Add(a, uint32(N)))
	ii = *(*int32)(unsafe.Add(a, _consts[17]))
	ij = *(*int32)(unsafe.Add(a, uint32(W)+52))
	bO = ij
	db = 1
	bP = ih
	bQ = ii
	goto aL
b0:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	goto b1
u:
	*(*int32)(unsafe.Add(a, uint32(ay)+40)) = bN
	goto j
b3:
	ig = 2
	*(*uint8)(unsafe.Add(a, uint32(W)+41)) = uint8(ig)
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto j
b2:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ay
	if ay == 0 {
		goto b3
	}
	goto u
aM:
	eP = 1
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32, int32, int32))(m, bO, bP, eP)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == eP {
		g = a4
		h = a5
		i = bO
		j = N
		k = am
		l = e
		n = db
		o = c
		p = bP
		q = bQ
		r = 9
		goto a
	}
	goto aN
aO:
	in = *(*int32)(unsafe.Add(a, uint32(w)+24))
	z = in
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2007(m, w, U)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		g = v
		h = G
		i = a7
		j = D
		k = w
		l = e
		n = x
		o = c
		p = az
		q = z
		r = 10
		goto a
	}
	goto aR
aS:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+28)))
	if bS&17 == 0 {
		a8 = az
		goto f
	}
	dc = bS & 65519
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(dc)
	if bS&1 == 0 {
		a8 = dc
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 0
	ir = dc ^ 3
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(ir)
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = dd
	if dd != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = w
	is = int32(*(*uint8)(unsafe.Add(a, uint32(S)+40)))
	if is == 0 {
		goto v
	}
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+41)) = uint8(it)
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	if bS&8 != 0 {
		a8 = S
		goto f
	}
	iu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if iu != 0 {
		a8 = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	a8 = S
f:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	eQ = base.B2i32(iv == 0)
	a9 = eQ | (x ^ 1)
	ba = eQ
	H = a8
	goto aT
b4:
	*(*int32)(unsafe.Add(a, uint32(dd)+44)) = w
	goto v
aU:
	eR = iw
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2007(m, D, z)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		g = v
		h = G
		i = a9
		j = D
		k = ba
		l = e
		n = x
		o = c
		p = H
		q = z
		r = 11
		goto a
	}
	goto aX
aY:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+28)))
	eS = 0
	eT = base.B2i32(iA&32 == eS)
	if eT != eS {
		de = eT
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(bb)+144))
	*(*int32)(unsafe.Add(a, uint32(bb)+144)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	eU = iC - 1
	*(*int32)(unsafe.Add(a, uint32(bb)+128)) = eU
	df = eU
	bc = bb
	goto q
a0:
	m.StepsLeft = b - 1
	Fn1712(m, D)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = v
		h = G
		i = de
		j = D
		k = ba
		l = e
		n = x
		o = c
		p = H
		q = z
		r = 12
		goto a
	}
	goto a1
a2:
	bT = df
	goto a3
a4:
	if bT != 0 {
		dq = bT
		bh = D
		bi = bc
		T = c
		goto r
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+220))
	bU = s + 44
	bV = iH
	goto a5
a6:
	m.StepsLeft = b - 1
	iJ = m.T0[bV].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, e, bU, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		g = v
		h = G
		i = bU
		j = bV
		k = bc
		l = e
		n = x
		o = c
		p = H
		q = z
		r = 13
		goto a
	}
	bd = iJ
	goto a7
a8:
	if bd != 0 {
		goto b5
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+44))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(O)+28)))
	dk = be | 8
	*(*uint16)(unsafe.Add(a, uint32(O)+28)) = uint16(dk)
	if be&17 == 0 {
		bY = dk
		an = O
		dm = be
		goto w
	}
	dl = dk & 65519
	*(*uint16)(unsafe.Add(a, uint32(O)+28)) = uint16(dl)
	if be&1 == 0 {
		bY = dl
		an = O
		dm = be
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = 0
	iU = dl ^ 3
	*(*uint16)(unsafe.Add(a, uint32(O)+28)) = uint16(iU)
	bf = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = bX
	if bX != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = O
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+40)))
	if iV == 0 {
		goto x
	}
	iW = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+41)) = uint8(iW)
x:
	*(*int32)(unsafe.Add(a, uint32(bf))) = O
	fc = *(*int32)(unsafe.Add(a, uint32(s)+44))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(fc)+28)))
	bY = iX
	an = fc
	dm = bX
w:
	fd = 0
	fe = base.B2i32(bY&32 == fd)
	if fe == fd {
		goto b7
	}
	dn = fe
	do = bY
	bZ = an
	dp = dm
	goto a9
b5:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(iM) < uint32(e) {
		E = bd
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+224))
	eW = 0
	eX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if eX == eW {
		goto k
	}
	X = eX
	aA = e - 1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if dg != 0 {
		goto b9
	}
	iN = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(iN) <= 4000 {
		goto ca
	}
	bW = X + 12
	e1 = 500
	base.MemoryCopy(m, eV, bW, e1)
	e2 = 0
	base.MemoryFill(m, bW, e2, e1)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = e2
	dh = eW
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = eV + dh<<2
	di = *(*int32)(unsafe.Add(a, uint32(e3)))
	if di == 0 {
		goto y
	}
	if aA+1 == di {
		goto y
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e4 = 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = iQ + e4
	e5 = base.I32_rem_u_s(di-e4, int32(125))
	e6 = bW + e5<<2
	iR = *(*int32)(unsafe.Add(a, uint32(e6)))
	if iR != 0 {
		goto cc
	}
	fa = e6
cd:
	iT = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = iT
y:
	fb = dh + 1
	if fb != 125 {
		dh = fb
		goto cb
	}
k:
	E = bd
	goto b
b9:
	eY = base.I32_div_u_s(aA, dg)
	eZ = *(*int32)(unsafe.Add(a, uint32(X+eY<<2)+12))
	if eZ != 0 {
		X = eZ
		aA = aA - eY*dg
		goto b8
	}
	goto k
ca:
	e0 = X + int32(uint32(aA)>>3)
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+12)))
	iP = iO & base.I32_rotl(int32(-2), aA&7)
	*(*uint8)(unsafe.Add(a, uint32(e0)+12)) = uint8(iP)
	goto k
cc:
	e7 = e5
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = e7 + 1
	if uint32(e8) <= 124 {
		goto cf
	}
	dj = 0
cg:
	e9 = bW + dj<<2
	iS = *(*int32)(unsafe.Add(a, uint32(e9)))
	if iS != 0 {
		e7 = dj
		goto ce
	}
	fa = e9
	goto cd
cf:
	dj = e8
	goto cg
b6:
	*(*int32)(unsafe.Add(a, uint32(bX)+44)) = O
	goto x
b7:
	bg = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(bg)+144)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = ff
	iY = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	fg = iY - 1
	*(*int32)(unsafe.Add(a, uint32(bg)+128)) = fg
	dq = fg
	bh = bg
	bi = an
	T = ff
	goto r
ba:
	m.StepsLeft = b - 1
	Fn1712(m, bZ)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		g = v
		h = G
		i = dn
		j = do
		k = bZ
		l = e
		n = x
		o = dp
		p = H
		q = z
		r = 14
		goto a
	}
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 0
	bj = base.B2i32(aj&251 != 1)
	goto bd
be:
	fh = i2
	goto bf
bg:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(d == 15) != 0 {
		goto ch
	}
	b0 = bh
ci:
	i6 = m.G1
	if i6 == 0 {
		goto cj
	}
	b1 = b0
	goto bh
ch:
	m.StepsLeft = b - 1
	i4 = Fn2008(m, G)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		g = v
		h = G
		i = bj
		j = bh
		k = bi
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 15
		goto a
	}
	b0 = i4
	goto ci
cj:
	if b0 != 0 {
		E = b0
		goto b
	}
	fi = 0
	i7 = base.B2i32(aj != 1)
	if aj != 1 {
		du = i7
		dv = bj
		b5 = fi
		dw = bi
		goto s
	}
	E = fi
	goto b
bi:
	i9 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fj = *(*int32)(unsafe.Add(a, uint32(i9)))
	fk = 16711935
	dr = base.I32_rotr(fj, int32(24)) & fk
	b2 = base.I32_rotr(fj&fk, int32(8)) | dr
	ja = base.B2i32(b2 == 0)
	if b2 == 0 {
		du = ja
		dv = dr
		b5 = b1
		dw = b2
		goto s
	}
	b3 = s + 40
	ds = dr
	b4 = b2
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn2009(m, v, b4, 4, U, b3)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = v
		h = b3
		i = ds
		j = b1
		k = b4
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 16
		goto a
	}
	goto bl
bm:
	dt = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if dt != 0 {
		E = dt
		goto b
	}
	fl = dt
	goto bn
bo:
	fm = *(*int32)(unsafe.Add(a, uint32(v)))
	jf = *(*int32)(unsafe.Add(a, uint32(fm)+220))
	b6 = s + 44
	ac = jf
	b7 = fm
	goto bp
bq:
	m.StepsLeft = b - 1
	jh = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, b7, ak, b6, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = v
		h = b6
		i = ac
		j = b5
		k = b7
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 17
		goto a
	}
	bk = jh
	goto br
bs:
	if bk != 0 {
		E = bk
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ak == jk {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = b8
	*(*int32)(unsafe.Add(a, uint32(ad)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ak
	jm = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = jm
	if ak == 1 {
		goto cl
	}
	fn = 0
cm:
	*(*uint8)(unsafe.Add(a, uint32(ad)+9)) = uint8(fn)
	fo = b8
cn:
	b9 = fo
	Y = ad
	goto bt
ck:
	jl = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	fo = jl
	goto cn
cl:
	fn = 100
	goto cm
bu:
	dx = 0
	jo = m.G1
	if jo == 2 {
		goto co
	}
	Z = b9
	fp = dx
	fq = dx
cp:
	jw = m.G1
	if jw == 2 {
		goto cq
	}
	ca = dx
cr:
	jD = m.G1
	if jD == 0 {
		goto cs
	}
	cb = fp
	aB = fq
ct:
	jG = m.G1
	if jG == 0 {
		goto cu
	}
	dz = cb
	dA = aB
cv:
	jH = m.G1
	fv = 0
	if base.B2i32(jH == fv)|base.B2i32(ca == fv) != 0 {
		goto cw
	}
	dB = Z
cx:
	jK = m.G1
	if jK == 0 {
		goto cy
	}
	aC = dB
	dC = dz
	ae = dA
z:
	jL = m.G1
	if jL == 0 {
		goto cz
	}
	cc = dC
cA:
	jN = m.G1
	jO = m.G1
	if jO != 0 {
		goto cB
	}
	if cc != 0 {
		fB = cc
		goto cC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	jP = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	cd = fw
	fx = base.B2i32(uint32(fw) <= uint32(jP))
cD:
	if fx != 0 {
		goto cE
	}
	fy = 1
cF:
	if fy != 0 {
		goto cG
	}
	dE = aC
cH:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(ca == 2) != 0 {
		goto cI
	}
	fA = cd
cJ:
	fB = fA
cC:
	jX = m.G1
	if jX == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j7 = m.G1
	if j7 == 1 {
		g = v
		h = b9
		i = ac
		j = bk
		k = Y
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 18
		goto a
	}
	aD = bl
	goto bv
co:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(dy)))
	ju = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Z = jt
	fp = jv
	fq = ju
	goto cp
l:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = dI
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dF
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = dH
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 12
	bl = 0
	goto e
cq:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	ca = jC
	goto cr
cs:
	jE = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	cb = base.B2i32(jF&4 == 0)
	aB = jE
	goto ct
cu:
	if cb != 0 {
		aC = Z
		dC = cb
		ae = aB
		goto z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ft = base.B2i32(uint32(fr) < uint32(fs))
	if uint32(fr) < uint32(fs) {
		aC = Z
		dC = ft
		ae = aB
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aB)+104))
	if fu != 0 {
		dz = ft
		dA = fu
		goto cv
	}
	bl = 0
	goto e
cw:
	m.StepsLeft = b - 1
	jI = Fn1746(m, Z)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		dF = Z
		dG = dz
		dH = dA
		dI = 0
		goto l
	}
	dB = jI
	goto cx
cy:
	bl = dB
	goto e
cz:
	jM = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	cc = jM
	goto cA
cB:
	cd = cc
	fx = ae
	goto cD
cE:
	fy = jN
	goto cF
cG:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(ca == 1) != 0 {
		goto cL
	}
	dD = aC
cM:
	jT = m.G1
	if jT == 0 {
		goto cN
	}
	dE = dD
	goto cH
cL:
	m.StepsLeft = b - 1
	jR = Fn1747(m, aC)
	a = m.M
	b = m.StepsLeft
	fz = 1
	jS = m.G1
	if jS == fz {
		dF = aC
		dG = cd
		dH = ae
		dI = fz
		goto l
	}
	dD = jR
	goto cM
cN:
	bl = dD
	goto e
cI:
	m.StepsLeft = b - 1
	jV = Fn1748(m, dE)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		dF = dE
		dG = cd
		dH = ae
		dI = 2
		goto l
	}
	fA = jV
	goto cJ
cK:
	bl = fB
	goto e
bw:
	aE = b9
	goto bx
by:
	fC = j8
	goto bz
bA:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 19) != 0 {
		goto cO
	}
cP:
	kG = m.G1
	if kG == 0 {
		E = aD
		goto b
	}
	goto bB
cO:
	kb = m.G1
	if kb == 2 {
		goto cQ
	}
	ce = Y
cR:
	ki = m.G1
	if ki == 2 {
		goto cS
	}
	fD = 0
cT:
	kp = m.G1
	if kp == 0 {
		goto cU
	}
	dK = ce
cV:
	kt = m.G1
	fE = 0
	if base.B2i32(kt == fE)|base.B2i32(fD == fE) != 0 {
		goto cW
	}
g:
	kF = m.G1
	if kF == 1 {
		g = v
		h = aE
		i = ac
		j = aD
		k = Y
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 19
		goto a
	}
	goto cP
cQ:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ce = kh
	goto cR
cX:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	fF = 4
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + fF
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = dK
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + fF
	goto g
cS:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	fD = ko
	goto cT
cU:
	if ce == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+28)))
	if kq&32 == 0 {
		dK = bm
		goto cV
	}
	cf = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(cf)+144))
	*(*int32)(unsafe.Add(a, uint32(cf)+144)) = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	*(*int32)(unsafe.Add(a, uint32(cf)+128)) = ks - 1
	goto g
cW:
	m.StepsLeft = b - 1
	Fn1712(m, dK)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto cX
	}
	goto g
bC:
	kI = m.G1
	if kI == 2 {
		goto cY
	}
	af = cV
	cg = Y
	fG = u
	fH = u
	bn = u
	ch = u
	bo = u
	P = U
	ci = aj
	dL = u
	cj = u
	ck = u
	bp = u
cZ:
	k0 = m.G1
	if k0 == 2 {
		goto c0
	}
	ao = u
c1:
	k7 = m.G1
	if k7 == 0 {
		goto c2
	}
	f = fG
	cl = fH
c3:
	k9 = m.G1
	if k9 == 0 {
		goto c4
	}
	cm = cg
	dM = ci
	cn = dL
c5:
	la = m.G1
	if la == 0 {
		goto c6
	}
	co = ch
c7:
	lb = m.G1
	fN = 0
	if base.B2i32(lb == fN)|base.B2i32(ao == fN) != 0 {
		goto c8
	}
c9:
	ld = m.G1
	if ld == 0 {
		au = co
		goto c
	}
	dN = co
da:
	le = m.G1
	if le == 0 {
		goto db
	}
	ap = cm
	cp = dN
	ag = dM
	cq = cn
dc:
	lf = m.G1
	if lf == 0 {
		goto dd
	}
	cr = cl
de:
	lh = m.G1
	if cr != 0 {
		goto df
	}
	fP = 1
dg:
	if fP != 0 {
		goto dh
	}
	fS = cp
di:
	lm = m.G1
	if lm == 0 {
		goto dj
	}
	ct = cr
	dP = fS
	dQ = cj
	ah = ck
dk:
	ln = m.G1
	if ln == 0 {
		goto dl
	}
	fU = cq
	fV = dQ
	ai = bp
dm:
	J = ap
	fW = ct
	fX = bn
	aF = dP
	fY = bo
	aq = fU
	ar = fV
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = m.G1
	if lo == 0 {
		goto do
	}
	as = fW
	dR = fX
	dS = fY
dp:
	lt = m.G1
	if lt == 0 {
		goto dq
	}
	cu = dR
	cv = dS
dr:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(ao == 2) != 0 {
		goto ds
	}
dt:
	lx = m.G1
	if lx == 0 {
		goto du
	}
	aG = as
	cw = cu
	dU = cv
dv:
	lC = m.G1
	if lC == 0 {
		goto dw
	}
	cx = J
	cy = aF
dx:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(ao == 3) != 0 {
		goto dy
	}
dz:
	lF = m.G1
	if lF == 0 {
		au = cy
		goto c
	}
	cz = cx
	cA = cy
dA:
	lG = m.G1
	if lG == 0 {
		goto dB
	}
	cD = cz
	at = aG
	dW = cw
	dX = cA
	f6 = dU
dC:
	lH = m.G1
	if lH == 0 {
		goto dD
	}
	cE = dW
	dY = f6
dE:
	lJ = m.G1
	if lJ == 0 {
		goto dF
	}
	cF = cD
	cG = dX
dG:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(ao == 4) != 0 {
		goto dH
	}
dI:
	lM = m.G1
	if lM == 0 {
		au = cG
		goto c
	}
	cH = cF
	cI = cG
dJ:
	lN = m.G1
	if lN == 0 {
		goto dK
	}
	gb = cH
	bq = at
	gc = cE
	d1 = cI
	d2 = dY
dL:
	lO = m.G1
	if lO == 0 {
		goto dM
	}
	aH = gb
	cK = bq
	aI = gc
	aJ = d1
	aK = d2
m:
	lS = m.G1
	if lS == 0 {
		goto dN
	}
	d3 = cK
	d4 = aq
	d5 = ar
dO:
	lT = m.G1
	if lT == 0 {
		cO = aH
		gf = d3
		gg = aI
		ec = aJ
		gh = aK
		ed = d4
		gi = d5
		gj = ai
		goto dP
	}
	d6 = aH
	d7 = d3
	d8 = aI
	cM = aJ
	d9 = aK
	ea = d4
	cN = d5
	eb = ai
A:
	lU = m.G1
	if base.B2i32(lU == 0)&base.B2i32(cN != ah) != 0 {
		au = cM
		goto c
	}
	cO = d6
	gf = d7
	gg = d8
	ec = cM
	gh = d9
	ed = ea
	gi = cN
	gj = eb
dP:
	lV = m.G1
	if lV != 0 {
		goto dQ
	}
	cP = base.B2i32(ag != 5)
dR:
	lW = m.G1
	if lW == 0 {
		goto dS
	}
	ef = cO
	cQ = ec
	gq = cP
	eg = ed
dT:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(ao == 5) != 0 {
		goto dU
	}
dV:
	l7 = m.G1
	if l7 == 0 {
		au = cQ
		goto c
	}
	gr = cQ
	gs = eg
dW:
	l8 = m.G1
	if l8 == 0 {
		goto dX
	}
dY:
	eh = gr
B:
	l9 = m.G1
	if l9 != 0 {
		goto dZ
	}
	gu = 0
d0:
	au = gu
c:
	ma = m.G1
	if ma == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mk = m.G1
	if mk == 1 {
		g = v
		h = aE
		i = ac
		j = aD
		k = Y
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 20
		goto a
	}
	av = gv
	goto bD
cY:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 52
	kM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(I)))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(I)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(I)+24))
	kT = *(*int32)(unsafe.Add(a, uint32(I)+28))
	kU = *(*int32)(unsafe.Add(a, uint32(I)+32))
	kV = *(*int32)(unsafe.Add(a, uint32(I)+36))
	kW = *(*int32)(unsafe.Add(a, uint32(I)+40))
	kX = *(*int32)(unsafe.Add(a, uint32(I)+44))
	kY = *(*int32)(unsafe.Add(a, uint32(I)+48))
	kZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = kZ
	cg = kN
	fG = kQ
	fH = kR
	bn = kS
	ch = kT
	bo = kV
	P = kO
	ci = kP
	dL = kU
	cj = kW
	ck = kX
	bp = kY
	goto cZ
d:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = aV
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = aS
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = aU
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 52
	gv = 0
	goto C
c0:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	ao = k6
	goto c1
c2:
	k8 = m.G0
	fI = k8 - 96
	m.G0 = fI
	f = fI
	cl = base.B2i32(ci != 4)
	goto c3
c4:
	if cl != 0 {
		ap = cg
		cp = ch
		ag = ci
		cq = dL
		goto dc
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = 16711935
	fM = base.I32_rotr(fK&fL, int32(8))
	cm = base.B2i32(af == fM|base.I32_rotr(fK, int32(24))&fL)
	dM = fM
	cn = fJ
	goto c5
c6:
	if cm != 0 {
		dN = ch
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 78049
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837834
	co = 11
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, f)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		aL = cm
		aM = cl
		aN = bn
		aO = co
		aP = bo
		aQ = dM
		aR = cn
		aS = cj
		aT = ck
		aU = bp
		aV = 0
		goto d
	}
	goto c9
db:
	fO = 16711935
	*(*int32)(unsafe.Add(a, uint32(cn))) = base.I32_rotr(P, int32(24))&fO | base.I32_rotr(P&fO, int32(8))
	eh = dN
	goto B
dd:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cr = lg
	goto de
df:
	fP = lh
	goto dg
dh:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(ao == 1) != 0 {
		goto d2
	}
	cs = cp
d3:
	ll = m.G1
	if cs != 0 {
		goto d4
	}
	fR = 1
d5:
	if fR == 0 {
		au = cs
		goto c
	}
	fS = cs
	goto di
d2:
	m.StepsLeft = b - 1
	lj = Fn2010(m, ap)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	lk = m.G1
	if lk == fQ {
		aL = ap
		aM = cr
		aN = bn
		aO = cp
		aP = bo
		aQ = ag
		aR = cq
		aS = cj
		aT = ck
		aU = bp
		aV = fQ
		goto d
	}
	cs = lj
	goto d3
d4:
	fR = ll
	goto d5
dj:
	dO = 0
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+24)))
	ct = base.B2i32(fT == dO)
	dP = dO
	dQ = dO
	ah = fT
	goto dk
dl:
	if ct != 0 {
		d6 = ap
		d7 = ct
		d8 = bn
		cM = dP
		d9 = bo
		ea = cq
		cN = dQ
		eb = bp
		goto A
	}
	fU = 1
	fV = 0
	ai = base.B2i32(ag != 3)
	goto dm
do:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(J)+26)))
	lq = *(*int32)(unsafe.Add(a, uint32(J)+64))
	fZ = aq + lq
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(fZ-1))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	f0 = lp & (lr<<8 | ls)
	f1 = *(*int32)(unsafe.Add(a, uint32(J)+56))
	as = f0 + f1
	dR = f0
	dS = f1
	goto dp
dq:
	if ai != 0 {
		cD = J
		at = as
		dW = dR
		dX = aF
		f6 = dS
		goto dC
	}
	lu = *(*int32)(unsafe.Add(a, uint32(J)+80))
	cu = f + 72
	cv = lu
	goto dr
ds:
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32, int32, int32))(m, J, as, cu)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		aL = J
		aM = as
		aN = cu
		aO = aF
		aP = cv
		aQ = ag
		aR = aq
		aS = ar
		aT = ah
		aU = ai
		aV = 2
		goto d
	}
	goto dt
du:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ly = base.B2i32(uint32(f2) <= uint32(dT))
	if uint32(f2) <= uint32(dT) {
		aH = J
		cK = as
		aI = ly
		aJ = aF
		aK = dT
		goto m
	}
	lz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+90)))
	f3 = as + lz
	lA = *(*int32)(unsafe.Add(a, uint32(J)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(lA)+40))
	lB = *(*int32)(unsafe.Add(a, uint32(J)+56))
	aG = f3
	cw = base.B2i32(uint32(f3) <= uint32(f4+lB))
	dU = f4
	goto dv
dw:
	if cw != 0 {
		cz = J
		cA = aF
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 78068
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 16837834
	cx = f + 32
	cy = 11
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, cx)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		aL = cx
		aM = aG
		aN = cw
		aO = cy
		aP = dU
		aQ = ag
		aR = aq
		aS = ar
		aT = ah
		aU = ai
		aV = 3
		goto d
	}
	goto dz
dB:
	dV = aG - 4
	cB = *(*int32)(unsafe.Add(a, uint32(dV)))
	cC = 16711935
	f5 = base.B2i32(base.I32_rotr(cB&cC, int32(8))|base.I32_rotr(cB, int32(24))&cC == af)
	if base.I32_rotr(cB&cC, int32(8))|base.I32_rotr(cB, int32(24))&cC == af {
		gb = cz
		bq = aG
		gc = f5
		d1 = cA
		d2 = dV
		goto dL
	}
	aH = cz
	cK = aG
	aI = f5
	aJ = cA
	aK = dV
	goto m
dD:
	lI = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	f7 = *(*int32)(unsafe.Add(a, uint32(lI)+40))
	cE = base.B2i32(uint32(dW+4) <= uint32(f7))
	dY = f7
	goto dE
dF:
	if cE != 0 {
		cH = cD
		cI = dX
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 78077
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 16837834
	cF = f + 48
	cG = 11
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, cF)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		aL = cF
		aM = at
		aN = cE
		aO = cG
		aP = dY
		aQ = ag
		aR = aq
		aS = ar
		aT = ah
		aU = ai
		aV = 4
		goto d
	}
	goto dI
dK:
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	d0 = 16711935
	cJ = base.I32_rotr(dZ&d0, int32(8))
	f8 = base.B2i32(cJ|base.I32_rotr(dZ, int32(24))&d0 != af)
	if cJ|base.I32_rotr(dZ, int32(24))&d0 != af {
		aH = cH
		cK = at
		aI = f8
		aJ = cI
		aK = cJ
		goto m
	}
	f9 = 16711935
	ga = base.I32_rotr(P, int32(24))&f9 | base.I32_rotr(P&f9, int32(8))
	*(*int32)(unsafe.Add(a, uint32(at))) = ga
	d6 = cH
	d7 = at
	d8 = f8
	cM = cI
	d9 = cJ
	ea = ga
	cN = ar
	eb = ai
	goto A
dM:
	*(*uint8)(unsafe.Add(a, uint32(bq-1))) = uint8(P)
	lP = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bq-3))) = uint8(lP)
	lQ = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(lQ)
	lR = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bq-2))) = uint8(lR)
	eh = d1
	goto B
dN:
	gd = aq + 2
	cL = ar + 1
	ge = base.B2i32(ah != cL)
	if ah != cL {
		J = aH
		fW = ge
		fX = aI
		aF = aJ
		fY = aK
		aq = gd
		ar = cL
		goto dn
	}
	d3 = ge
	d4 = gd
	d5 = cL
	goto dO
dQ:
	cP = ag
	goto dR
dS:
	if cP == 0 {
		goto d6
	}
	gn = cP
	gp = ed
d7:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 78089
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16837834
	ef = f + 16
	cQ = 11
	gq = gn
	eg = gp
	goto dT
d6:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+9)))
	lY = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	ee = lX + lY
	gk = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	gl = 16711935
	gm = base.I32_rotr(gk&gl, int32(8))
	if af == gm|base.I32_rotr(gk, int32(24))&gl {
		gr = ec
		gs = ee
		goto dW
	}
	gn = gm
	gp = ee
	goto d7
dU:
	m.StepsLeft = b - 1
	Fn1651(m, 11, 16912267, ef)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		aL = ef
		aM = gf
		aN = gg
		aO = cQ
		aP = gh
		aQ = gq
		aR = eg
		aS = gi
		aT = ah
		aU = gj
		aV = 5
		goto d
	}
	goto dV
dX:
	gt = 16711935
	*(*int32)(unsafe.Add(a, uint32(gs)+8)) = base.I32_rotr(P, int32(24))&gt | base.I32_rotr(P&gt, int32(8))
	goto dY
dZ:
	gu = eh
	goto d0
d1:
	m.G0 = f + 96
	gv = au
	goto C
bE:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = av
	goto bF
bG:
	mn = m.G1
	if mn == 2 {
		goto d8
	}
	cR = Y
d9:
	mu = m.G1
	if mu == 2 {
		goto ea
	}
	gw = 0
eb:
	mB = m.G1
	if mB == 0 {
		goto ec
	}
	ei = cR
ed:
	mF = m.G1
	gx = 0
	if base.B2i32(mF == gx)|base.B2i32(gw == gx) != 0 {
		goto ee
	}
h:
	mR = m.G1
	if mR == 1 {
		g = v
		h = aE
		i = ac
		j = av
		k = Y
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 21
		goto a
	}
	goto bH
d8:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	cR = mt
	goto d9
ef:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = 0
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	gy = 4
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + gy
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = ei
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + gy
	goto h
ea:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	gw = mA
	goto eb
ec:
	if cR == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(br)+28)))
	if mC&32 == 0 {
		ei = br
		goto ed
	}
	cS = *(*int32)(unsafe.Add(a, uint32(br)+20))
	mD = *(*int32)(unsafe.Add(a, uint32(cS)+144))
	*(*int32)(unsafe.Add(a, uint32(cS)+144)) = br
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(cS)+128))
	*(*int32)(unsafe.Add(a, uint32(cS)+128)) = mE - 1
	goto h
ee:
	m.StepsLeft = b - 1
	Fn1712(m, ei)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		goto ef
	}
	goto h
bI:
	if av != 0 {
		E = av
		goto b
	}
	ej = s + 40
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn2009(m, v, U, aj, ak, ej)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		g = v
		h = ej
		i = ac
		j = av
		k = Y
		l = e
		n = x
		o = T
		p = H
		q = z
		r = 22
		goto a
	}
	goto bL
bM:
	mW = *(*int32)(unsafe.Add(a, uint32(s)+40))
	gz = mW
	goto bN
bO:
	m.G0 = s + 48
	m.StepsLeft = b
	return E
}
func Fn2151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bB, bC, bD, bE, bF, q, bG, bH, bI, bJ, bK, d, c, aC, aD int32
	var ae, bL, bM, bN, bO, bP, bQ, bR, e, bS, aE, l, E, bT, F, aF int32
	var aG, aH, aI, r, G, aJ, bU, bV, H, bW, aK, bX, bY, bZ, b0, b1 int32
	var aL, b2, b3, I, J, b4, b5, b6, b7, b8, b9, ca, aM, cb, cc, aN int32
	var cd, ce, aO, cf, cg, ch, ci, cj, ck, cl, aP, cm, cn, co, af, cp int32
	var ag, cq, aQ, ah, K, aR, aS, aT, aU, ai, aj, s, cr, aV, t, L int32
	var cs, aW, ct, cu, aX, cv, N, cw, cx, ak, cy, aY, n, O, cz, P int32
	var aZ, a0, a1, a2, u, Q, a3, cA, cB, R, cC, cD, cE, cF, cG, cH int32
	var a4, cI, cJ, S, T, cK, cL, cM, cN, cO, cP, cQ, a5, cR, cS, a6 int32
	var cT, cU, a7, cV, cW, cX, cY, cZ, c0, c1, a8, c2, c3, c4, al, c5 int32
	var am, c6, a9, an, U, ba, bb, bc, bd, ao, ap, f, c7, be, v, V int32
	var c8, bf, c9, da, db, W, dc, dd, aq, de, df, o, X, dg, Y, dh int32
	var di, dj, dk, dl, w, dm, dn, do, dp, dq, ar, x, bg, bh, bi, dr int32
	var ds, dt, du, dv, dw, dx, bj, dy, as, dz, at, dA, bk, bl, bm, Z int32
	var au, bn, bo, dB, bp, aa, ab, dC, dD, bq, dE, dF, br, dG, dH, av int32
	var aw, dI, dJ, dK, dL, dM, dN, dO, dP, y, dQ, dR, dS, ax, dT, ay int32
	var dU, dV, bs, z, bt, bu, dW, dX, dY, az, dZ, bv, bw, d0, A, bx int32
	var ac, B, d1, ad, by, aA, aB, bz, d2, d3, d4, bA, p, d5, g, h int32
	var i, j, k, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	D = 0
	bB = m.G1
	if bB == 2 {
		goto m
	}
	d = l0
	c = l1
	aC = D
	aD = D
	ae = D
n:
	bL = m.G1
	if bL == 2 {
		goto o
	}
	e = D
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	l = aC
	E = aD
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	aG = l
	aH = E
	aI = ae
t:
	r = aG
	G = aH
	aJ = aI
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto v
	}
	H = aJ
w:
	bW = m.G1
	aK = 0
	if base.B2i32(bW == aK)|base.B2i32(e == aK) != 0 {
		goto x
	}
	ag = H
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	aS = r
	aT = G
	aU = ag
A:
	ai = aS
	aj = aT
	s = aU
h:
	cr = m.G1
	if cr == 0 {
		goto B
	}
	t = ai
	L = aj
C:
	cs = m.G1
	if L != 0 {
		goto D
	}
	aW = 1
E:
	if aW == 0 {
		ak = t
		goto i
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	N = t
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	ak = N
i:
	cy = m.G1
	if cy == 0 {
		goto I
	}
	n = ak
	O = L
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	a0 = n
	a1 = O
	a2 = s
L:
	u = a0
	Q = a1
	a3 = a2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto N
	}
	R = a3
O:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	am = R
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	bb = u
	bc = Q
	bd = am
S:
	ao = bb
	ap = bc
	f = bd
j:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	v = ao
	V = ap
U:
	c8 = m.G1
	if V != 0 {
		goto V
	}
	bf = 1
W:
	if bf == 0 {
		aq = v
		goto k
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	W = v
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	aq = W
k:
	de = m.G1
	if de == 0 {
		goto aa
	}
	o = aq
	X = V
ab:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
	ay = X
ad:
	dU = m.G1
	dV = m.G1
	if dV != 0 {
		goto ae
	}
	if ay != 0 {
		p = o
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = bs
	bt = base.B2i32(bs == 0)
af:
	if bt != 0 {
		goto ag
	}
	bu = 1
ah:
	if bu != 0 {
		goto ai
	}
	bw = z
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	by = c
	aA = o
	aB = bw
	bz = f
al:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	bA = aA
an:
	p = bA
b:
	d5 = m.G1
	if d5 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 20
	bF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bG
	c = bK
	aC = bH
	aD = bI
	ae = bJ
	goto n
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = k
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
o:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e = bR
	goto p
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = aE
	E = base.B2i32(aE == 0)
	goto r
s:
	if E != 0 {
		ai = l
		aj = E
		s = ae
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = base.B2i32(F <= 0)
	if F <= 0 {
		ai = l
		aj = F
		s = aF
		goto h
	}
	aG = l + 8
	aH = F + 1
	aI = aF
	goto t
v:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	H = bV
	goto w
x:
	bX = m.G1
	if bX == 2 {
		goto ap
	}
	I = d
	J = H
aq:
	b4 = m.G1
	if b4 == 2 {
		goto ar
	}
	aM = 0
as:
	cb = m.G1
	if cb|J == 0 {
		goto at
	}
	cc = m.G1
	aN = 0
	if base.B2i32(cc == aN)|base.B2i32(aM == aN) != 0 {
		goto au
	}
	aO = I
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cp = m.G1
	if cp == 1 {
		g = c
		h = r
		i = G
		j = H
		k = 0
		goto a
	}
	ag = af
	goto y
ap:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	I = b2
	J = b3
	goto aq
ax:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = J
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	af = 0
	goto c
ar:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aM = ca
	goto as
at:
	af = 0
	goto c
au:
	m.StepsLeft = b - 1
	cd = Fn1837(m, I, J)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ax
	}
	aO = cd
	goto av
aw:
	af = aO
	goto c
z:
	if ag != 0 {
		goto ay
	}
	aQ = r + 16
	ah = 1
	K = G - ah
	aR = base.B2i32(ah < K)
	if ah < K {
		r = aQ
		G = K
		aJ = aR
		goto u
	}
	aS = aQ
	aT = K
	aU = aR
	goto A
ay:
	m.StepsLeft = b
	return 2
B:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = aV
	L = base.B2i32(aV == 0)
	goto C
D:
	aW = cs
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn1837(m, d, t)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cv = m.G1
	if cv == aX {
		g = c
		h = t
		i = L
		j = s
		k = aX
		goto a
	}
	N = cu
	goto G
H:
	cx = base.B2i32(N == 0)
	if N == 0 {
		ak = cx
		goto i
	}
	m.StepsLeft = b
	return 2
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = aY
	O = base.B2i32(aY == 0)
	goto J
K:
	if O != 0 {
		ao = n
		ap = O
		f = s
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = base.B2i32(P <= 0)
	if P <= 0 {
		ao = n
		ap = P
		f = aZ
		goto j
	}
	a0 = n + 8
	a1 = P + 1
	a2 = aZ
	goto L
N:
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	R = cB
	goto O
P:
	cD = m.G1
	if cD == 2 {
		goto az
	}
	S = d
	T = R
aA:
	cK = m.G1
	if cK == 2 {
		goto aB
	}
	a5 = 0
aC:
	cR = m.G1
	if cR|T == 0 {
		goto aD
	}
	cS = m.G1
	a6 = 0
	if base.B2i32(cS == a6)|base.B2i32(a5 == a6) != 0 {
		goto aE
	}
	a7 = S
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c5 = m.G1
	if c5 == 1 {
		g = c
		h = u
		i = Q
		j = R
		k = 2
		goto a
	}
	am = al
	goto Q
az:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	S = cI
	T = cJ
	goto aA
aH:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = S
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = T
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	al = 0
	goto d
aB:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a5 = cQ
	goto aC
aD:
	al = 0
	goto d
aE:
	m.StepsLeft = b - 1
	cT = Fn1837(m, S, T)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aH
	}
	a7 = cT
	goto aF
aG:
	al = a7
	goto d
R:
	if am != 0 {
		goto aI
	}
	a9 = u + 16
	an = 1
	U = Q - an
	ba = base.B2i32(an < U)
	if an < U {
		u = a9
		Q = U
		a3 = ba
		goto M
	}
	bb = a9
	bc = U
	bd = ba
	goto S
aI:
	m.StepsLeft = b
	return 2
T:
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = be
	V = base.B2i32(be == 0)
	goto U
V:
	bf = c8
	goto W
X:
	m.StepsLeft = b - 1
	da = Fn1837(m, d, v)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = c
		h = v
		i = V
		j = f
		k = 3
		goto a
	}
	W = da
	goto Y
Z:
	dd = base.B2i32(W == 0)
	if W == 0 {
		aq = dd
		goto k
	}
	m.StepsLeft = b
	return 2
aa:
	df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = 2
	X = df
	goto ab
ac:
	Y = 0
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	ar = d
	x = X
	bg = Y
	bh = Y
	bi = Y
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	bj = Y
aM:
	dy = m.G1
	if dy != 0 {
		goto aN
	}
	as = base.B2i32(x == 0)
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	bk = x
	bl = as
	bm = bh
aQ:
	Z = bk
	au = bl
	bn = bm
	bo = bi
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	aa = bn
	ab = bo
aT:
	dC = m.G1
	if ab&base.B2i32(dC == 0) != 0 {
		goto l
	}
	dD = m.G1
	bq = 0
	if base.B2i32(dD == bq)|base.B2i32(bj == bq) != 0 {
		goto aU
	}
	br = aa
aV:
	dG = m.G1
	if dG == 0 {
		goto aW
	}
l:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
e:
	dJ = m.G1
	if dJ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		g = c
		h = o
		i = X
		j = f
		k = 4
		goto a
	}
	ay = ax
	goto ad
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	do = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ar = dm
	x = dq
	bg = dn
	bh = do
	bi = dp
	goto aK
aZ:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ab
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	ax = 0
	goto f
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bj = dx
	goto aM
aN:
	as = bg
	goto aO
aP:
	if as != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	dA = base.B2i32(at <= 0)
	if at <= 0 {
		goto e
	}
	bk = x + 8
	bl = at + 1
	bm = dA
	goto aQ
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bp
	ab = base.B2i32(bp == 0)
	goto aT
aU:
	m.StepsLeft = b - 1
	dE = Fn1837(m, ar, aa)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aZ
	}
	br = dE
	goto aV
aW:
	if br == 0 {
		goto l
	}
	ax = 2
	goto f
aX:
	av = 1
	aw = au - av
	dI = base.B2i32(av < aw)
	if av < aw {
		Z = Z + 16
		au = aw
		bn = dI
		bo = ab
		goto aR
	}
	goto e
aY:
	ax = 0
	goto f
ae:
	z = ay
	bt = f
	goto af
ag:
	bu = dU
	goto ah
ai:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 5) != 0 {
		goto a0
	}
	az = z
a1:
	dZ = m.G1
	if az != 0 {
		goto a2
	}
	bv = 1
a3:
	if bv == 0 {
		p = o
		goto b
	}
	bw = az
	goto aj
a0:
	m.StepsLeft = b - 1
	dX = Fn1837(m, d, z)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = c
		h = o
		i = z
		j = f
		k = 5
		goto a
	}
	az = dX
	goto a1
a2:
	bv = dZ
	goto a3
ak:
	A = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bx == A {
		p = A
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == 1175 {
		ad = f
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto a4
	}
	if ac != 1176 {
		p = A
		goto b
	}
	ad = B
g:
	by = ac
	aA = A
	aB = bx
	bz = ad
	goto al
a4:
	if ac == 1176 {
		ad = B
		goto g
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+242)))
	if 1 < uint32(d1) {
		ad = B
		goto g
	}
	p = A
	goto b
am:
	m.StepsLeft = b - 1
	d3 = Fn2152(m, d, aB, 0)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = by
		h = aA
		i = aB
		j = bz
		k = 6
		goto a
	}
	bA = d3
	goto an
ao:
	m.StepsLeft = b
	return p
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, d, S, l int32
	var ah, ai, aj, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, T, ak, c int32
	var al, am, U, br, an, g, x, bs, y, ao, ap, aq, ar, n, z, as int32
	var bt, bu, A, bv, at, bw, bx, by, bz, bA, au, bB, bC, B, C, bD int32
	var bE, bF, bG, bH, bI, bJ, av, bK, bL, aw, bM, bN, ax, bO, bP, bQ int32
	var bR, bS, bT, bU, ay, bV, bW, bX, V, bY, W, bZ, az, X, D, aA int32
	var aB, aC, aD, Y, Z, E, b0, aE, h, F, b1, G, aF, aG, aH, aI int32
	var o, H, aJ, b2, b3, I, b4, b5, b6, b7, b8, b9, aK, ca, cb, J int32
	var K, cc, cd, ce, cf, cg, ch, ci, aL, cj, ck, aM, cl, cm, aN, cn int32
	var co, cp, cq, cr, cs, ct, aO, cu, cv, cw, aa, aP, cx, ab, cy, aQ int32
	var ac, L, aR, aS, aT, aU, ad, ae, i, cz, aV, p, N, cA, aW, cB int32
	var cC, cD, O, cE, cF, af, cG, aX, q, P, cH, aY, cI, cJ, cK, Q int32
	var cL, cM, ag, cN, aZ, r, R, cO, a0, cP, cQ, cR, j, cS, cT, a1 int32
	var a2, cU, a3, a4, a5, cV, a6, cW, s, t, u, v, cX, cY, cZ, c0 int32
	var c1, c2, k, c3, c4, c5 int32
	w = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	d = l0
	S = l1
	l = l2
	ah = w
	ai = w
	aj = w
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	f = w
l:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto m
	}
	T = base.B2i32(S == 0)
n:
	if T != 0 {
		goto o
	}
	ak = 1
p:
	if ak == 0 {
		goto b
	}
	c = S
	al = T
	am = ai
	U = aj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br == 0 {
		goto r
	}
	g = al
	x = am
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	ap = g
	aq = x
	ar = U
u:
	n = ap
	z = aq
	as = ar
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto w
	}
	A = as
x:
	bv = m.G1
	at = 0
	if base.B2i32(bv == at)|base.B2i32(f == at) != 0 {
		goto y
	}
	W = A
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	aB = n
	aC = z
	aD = W
B:
	Y = aB
	Z = aC
	E = aD
e:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	h = Y
	F = Z
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	aG = h
	aH = F
	aI = E
F:
	o = aG
	H = aH
	aJ = aI
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	I = aJ
I:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	ab = I
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	aS = o
	aT = H
	aU = ab
M:
	ad = aS
	ae = aT
	i = aU
f:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	p = ad
	N = ae
O:
	cA = m.G1
	if N != 0 {
		goto P
	}
	aW = 1
Q:
	if aW == 0 {
		af = p
		goto g
	}
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	O = p
S:
	cE = m.G1
	if cE == 0 {
		goto T
	}
	af = O
g:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	q = af
	P = N
V:
	cH = m.G1
	if P != 0 {
		goto W
	}
	aY = 1
X:
	if aY == 0 {
		ag = q
		goto h
	}
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	Q = q
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	ag = Q
h:
	cN = m.G1
	if cN == 0 {
		goto ab
	}
	r = ag
	R = P
ac:
	cO = m.G1
	if R != 0 {
		goto ad
	}
	a0 = 1
ae:
	if a0 != 0 {
		goto af
	}
	a2 = r
ag:
	cU = m.G1
	if l != 0 {
		goto ah
	}
	a3 = 1
ai:
	if a3 == 0 {
		goto b
	}
	a4 = a2
	a5 = R
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
b:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bc
	S = bh
	l = bd
	ah = be
	ai = bf
	aj = bg
	goto j
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	m.StepsLeft = b
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto l
m:
	T = ah
	goto n
o:
	ak = bp
	goto p
r:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = an
	x = base.B2i32(an == 0)
	goto s
t:
	if x != 0 {
		Y = g
		Z = x
		E = U
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = base.B2i32(y <= 0)
	if y <= 0 {
		Y = g
		Z = y
		E = ao
		goto e
	}
	ap = g + 8
	aq = y + 1
	ar = ao
	goto u
w:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	A = bu
	goto x
y:
	bw = m.G1
	if bw == 2 {
		goto am
	}
	B = d
	C = A
an:
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	av = 0
ap:
	bK = m.G1
	if bK|C == 0 {
		goto aq
	}
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(av == aw) != 0 {
		goto ar
	}
	ax = B
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bY = m.G1
	if bY == 1 {
		s = n
		t = z
		u = A
		v = 0
		goto a
	}
	W = V
	goto z
am:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	B = bB
	C = bC
	goto an
au:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = B
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	V = 0
	goto c
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	av = bJ
	goto ap
aq:
	V = 0
	goto c
ar:
	m.StepsLeft = b - 1
	bM = Fn1837(m, B, C)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto au
	}
	ax = bM
	goto as
at:
	V = ax
	goto c
A:
	if W != 0 {
		goto av
	}
	az = n + 16
	X = 1
	D = z - X
	aA = base.B2i32(X < D)
	if X < D {
		n = az
		z = D
		as = aA
		goto v
	}
	aB = az
	aC = D
	aD = aA
	goto B
av:
	m.StepsLeft = b
	return 2
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aE
	F = base.B2i32(aE == 0)
	goto D
E:
	if F != 0 {
		ad = h
		ae = F
		i = E
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = base.B2i32(G <= 0)
	if G <= 0 {
		ad = h
		ae = G
		i = aF
		goto f
	}
	aG = h + 8
	aH = G + 1
	aI = aF
	goto F
H:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	I = b3
	goto I
J:
	b5 = m.G1
	if b5 == 2 {
		goto aw
	}
	J = d
	K = I
ax:
	cc = m.G1
	if cc == 2 {
		goto ay
	}
	aL = 0
az:
	cj = m.G1
	if cj|K == 0 {
		goto aA
	}
	ck = m.G1
	aM = 0
	if base.B2i32(ck == aM)|base.B2i32(aL == aM) != 0 {
		goto aB
	}
	aN = J
aC:
	cn = m.G1
	if cn == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = 1
	cx = m.G1
	if cx == aP {
		s = o
		t = H
		u = I
		v = aP
		goto a
	}
	ab = aa
	goto K
aw:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	J = ca
	K = cb
	goto ax
aE:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = K
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	aa = 0
	goto d
ay:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aL = ci
	goto az
aA:
	aa = 0
	goto d
aB:
	m.StepsLeft = b - 1
	cl = Fn1837(m, J, K)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aE
	}
	aN = cl
	goto aC
aD:
	aa = aN
	goto d
L:
	if ab != 0 {
		goto aF
	}
	aQ = o + 16
	ac = 1
	L = H - ac
	aR = base.B2i32(ac < L)
	if ac < L {
		o = aQ
		H = L
		aJ = aR
		goto G
	}
	aS = aQ
	aT = L
	aU = aR
	goto M
aF:
	m.StepsLeft = b
	return 2
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = aV
	N = base.B2i32(aV == 0)
	goto O
P:
	aW = cA
	goto Q
R:
	m.StepsLeft = b - 1
	cC = Fn1837(m, d, p)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		s = p
		t = N
		u = i
		v = 2
		goto a
	}
	O = cC
	goto S
T:
	cF = base.B2i32(O == 0)
	if O == 0 {
		af = cF
		goto g
	}
	m.StepsLeft = b
	return 2
U:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = aX
	P = base.B2i32(aX == 0)
	goto V
W:
	aY = cH
	goto X
Y:
	m.StepsLeft = b - 1
	cJ = Fn1837(m, d, q)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		s = q
		t = P
		u = i
		v = 3
		goto a
	}
	Q = cJ
	goto Z
aa:
	cM = base.B2i32(Q == 0)
	if Q == 0 {
		ag = cM
		goto h
	}
	m.StepsLeft = b
	return 2
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = aZ
	R = base.B2i32(aZ == 0)
	goto ac
ad:
	a0 = cO
	goto ae
af:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto aG
	}
	j = r
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	a2 = j
	goto ag
aG:
	m.StepsLeft = b - 1
	cQ = Fn1837(m, d, r)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		s = r
		t = R
		u = i
		v = 4
		goto a
	}
	j = cQ
	goto aH
aI:
	cT = base.B2i32(l|j == 0)
	if l|j == 0 {
		a4 = j
		a5 = cT
		goto aj
	}
	if j != 0 {
		goto aJ
	}
	a1 = 0
aK:
	m.StepsLeft = b
	return a1
aJ:
	a1 = 2
	goto aK
ah:
	a3 = cU
	goto ai
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a6 != 0 {
		c = a6
		al = a4
		am = a5
		U = i
		goto q
	}
	goto b
al:
	m.StepsLeft = b
	return 0
}
func Fn2153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, c, T int32
	var am, an, ao, ap, aq, be, bf, bg, bh, bi, bj, bk, i, bl, U, bm int32
	var ar, bn, as, f, V, at, p, j, k, bo, bp, C, bq, au, br, bs int32
	var q, bt, av, aw, W, bu, bv, ax, bw, X, bx, ay, D, l, by, r int32
	var bz, az, aA, aB, aC, d, s, aD, aE, bA, aF, aG, Y, n, o, bB int32
	var bC, bD, E, bE, bF, bG, Z, bH, bI, aH, aa, bJ, F, bK, bL, G int32
	var bM, H, bN, bO, bP, bQ, bR, t, bS, bT, bU, bV, bW, ab, u, aI int32
	var aJ, aK, bX, bY, bZ, b0, b1, b2, b3, aL, b4, ac, b5, ad, b6, aM int32
	var aN, aO, I, ae, aP, aQ, b7, aR, J, K, b8, b9, aS, ca, cb, aT int32
	var cc, cd, af, ag, ce, cf, cg, ch, ci, cj, ck, cl, v, cm, cn, co int32
	var ah, cp, L, cq, cr, ai, cs, aU, aj, N, aV, aW, aX, aY, ak, al int32
	var O, P, Q, ct, aZ, R, S, cu, a0, cv, cw, cx, a1, cy, w, x int32
	var y, z, A, B, cz, cA, cB, cC, cD, cE, g, cF, cG, cH int32
	h = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	T = l1
	am = h
	an = h
	ao = h
	ap = h
	aq = h
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	i = h
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	U = base.B2i32(T == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	as = U
o:
	f = T
	V = am
	at = as
	p = ao
	j = ap
	k = aq
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto q
	}
	C = at
r:
	bq = m.G1
	au = 0
	if base.B2i32(bq == au)|base.B2i32(i == au) != 0 {
		goto s
	}
	q = C
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	W = V
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	X = q
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	D = W
	l = X
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	az = D
	aA = l
	aB = p
B:
	aC = az
	d = aA
	s = aB
	aD = j
	aE = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto D
	}
	Y = aC
	n = aD
	o = aE
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	E = Y
G:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	Z = E
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	aH = Z
K:
	aa = aH
L:
	bJ = m.G1
	if bJ != 0 {
		goto M
	}
	F = base.B2i32(aa&8 == 0)
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	G = F
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	L = G
R:
	cq = m.G1
	if cq == 0 {
		goto S
	}
	ai = L
e:
	cs = m.G1
	if cs == 0 {
		goto T
	}
	aW = ai
	aX = d
	aY = s
U:
	ak = aW
	al = aX
	O = aY
	P = n
	Q = o
f:
	ct = m.G1
	if ct == 0 {
		goto V
	}
	R = ak
	S = al
W:
	cu = m.G1
	if R != 0 {
		goto X
	}
	a0 = 1
Y:
	if a0 != 0 {
		goto Z
	}
aa:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
b:
	cy = m.G1
	if cy == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	T = bd
	am = a8
	an = a9
	ao = ba
	ap = bb
	aq = bc
	goto i
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = B
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto k
l:
	U = an
	goto m
n:
	if U != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = base.B2i32(ar == 0)
	if ar == 0 {
		goto b
	}
	as = bn
	goto o
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = bp
	goto r
s:
	m.StepsLeft = b - 1
	br = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		w = V
		x = C
		y = p
		z = j
		A = k
		B = 0
		goto a
	}
	q = br
	goto t
u:
	av = 0
	aw = base.B2i32(q == av)
	if aw != av {
		W = aw
		goto v
	}
	m.StepsLeft = b
	return q & 2
w:
	m.StepsLeft = b - 1
	bv = Fn2151(m, c, f)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bw = m.G1
	if bw == ax {
		w = W
		x = q
		y = p
		z = j
		A = k
		B = ax
		goto a
	}
	X = bv
	goto x
y:
	if X == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
		D = base.B2i32(ay == 0)
		l = ay
		goto z
	}
	m.StepsLeft = b
	return 2
A:
	if D != 0 {
		ak = D
		al = l
		O = p
		P = j
		Q = k
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = base.B2i32(r <= 0)
	if r <= 0 {
		ak = r
		al = l
		O = bz
		P = j
		Q = k
		goto f
	}
	az = r
	aA = l + 52
	aB = r + 1
	goto B
D:
	aF = d - 31
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	Y = aG
	n = base.B2i32(aG&4 == 0)
	o = aF
	goto E
F:
	if n != 0 {
		aa = Y
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	E = bD
	goto G
H:
	m.StepsLeft = b - 1
	bF = Fn2153(m, c, E)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		w = E
		x = d
		y = s
		z = n
		A = o
		B = 2
		goto a
	}
	Z = bF
	goto I
J:
	if Z == 0 {
		bI = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
		aH = bI
		goto K
	}
	m.StepsLeft = b
	return 2
M:
	F = aa
	goto N
O:
	if F != 0 {
		ai = F
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d-12)))
	G = bL
	goto P
Q:
	H = 0
	bN = m.G1
	if bN == 2 {
		goto ad
	}
	ab = c
	u = G
	aI = H
	aJ = H
	aK = H
ae:
	bX = m.G1
	if bX == 2 {
		goto af
	}
	aL = H
ag:
	b4 = m.G1
	if b4 != 0 {
		goto ah
	}
	ac = base.B2i32(u == 0)
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	aM = u
	aN = ac
	aO = aJ
ak:
	I = aM
	ae = aN
	aP = aO
	aQ = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	J = aP
	K = aQ
an:
	b8 = m.G1
	if K&base.B2i32(b8 == 0) != 0 {
		goto g
	}
	b9 = m.G1
	aS = 0
	if base.B2i32(b9 == aS)|base.B2i32(aL == aS) != 0 {
		goto ao
	}
	aT = J
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
g:
	cd = m.G1
	if cd == 0 {
		goto ar
	}
c:
	cf = m.G1
	if cf == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cp = m.G1
	if cp == 1 {
		w = G
		x = d
		y = s
		z = n
		A = o
		B = 3
		goto a
	}
	L = ah
	goto R
ad:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = bS
	u = bW
	aI = bT
	aJ = bU
	aK = bV
	goto ae
at:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = K
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	ah = 0
	goto d
af:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aL = b3
	goto ag
ah:
	ac = aI
	goto ai
aj:
	if ac != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = base.B2i32(ad <= 0)
	if ad <= 0 {
		goto c
	}
	aM = u + 8
	aN = ad + 1
	aO = b6
	goto ak
am:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aR
	K = base.B2i32(aR == 0)
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn1837(m, ab, J)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto at
	}
	aT = ca
	goto ap
aq:
	if aT == 0 {
		goto g
	}
	ah = 2
	goto d
ar:
	af = 1
	ag = ae - af
	ce = base.B2i32(af < ag)
	if af < ag {
		I = I + 16
		ae = ag
		aP = ce
		aQ = K
		goto al
	}
	goto c
as:
	ah = 0
	goto d
S:
	cr = base.B2i32(L == 0)
	if L == 0 {
		ai = cr
		goto e
	}
	m.StepsLeft = b
	return 2
T:
	aU = d + 48
	aj = 1
	N = s - aj
	aV = base.B2i32(aj < N)
	if aj < N {
		aC = aV
		d = aU
		s = N
		aD = n
		aE = o
		goto C
	}
	aW = aV
	aX = aU
	aY = N
	goto U
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = base.B2i32(aZ == 0)
	S = aZ
	goto W
X:
	a0 = cu
	goto Y
Z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 4) != 0 {
		goto au
	}
av:
	goto aa
au:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = R
		x = S
		y = O
		z = P
		A = Q
		B = 4
		goto a
	}
	goto av
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if a1 != 0 {
		f = a1
		V = R
		at = S
		p = O
		j = P
		k = Q
		goto p
	}
	goto b
ac:
	m.StepsLeft = b
	return 0
}
func Fn2154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, c, H, I, J, K, L, j, d, q, r int32
	var s, N, O, P, Q, R, S, T, t, U, k, V, l, W, u, v int32
	var w, g, n, x, y, X, z, h, i, Y, Z, A, aa, ab, B, ac int32
	var ad, o, p, ae, af, ag, ah, ai, aj, ak, al, e, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	j = l0
	d = l1
	q = f
	r = f
	s = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	t = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	k = base.B2i32(d == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	u = d
	v = k
	w = r
j:
	g = u
	n = v
	x = w
	y = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = m.G1
	if X == 0 {
		goto l
	}
	h = x
	i = y
m:
	Y = m.G1
	if i&base.B2i32(Y == 0) != 0 {
		goto b
	}
	Z = m.G1
	A = 0
	if base.B2i32(Z == A)|base.B2i32(t == A) != 0 {
		goto n
	}
	B = h
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
b:
	ad = m.G1
	if ad == 0 {
		goto q
	}
a:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = H
	d = L
	q = I
	r = J
	s = K
	goto d
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	t = T
	goto f
g:
	k = q
	goto h
i:
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	W = base.B2i32(l <= 0)
	if l <= 0 {
		goto a
	}
	u = d + 8
	v = l + 1
	w = W
	goto j
l:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z
	i = base.B2i32(z == 0)
	goto m
n:
	m.StepsLeft = b - 1
	aa = Fn1837(m, j, h)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	B = aa
	goto o
p:
	if B == 0 {
		goto b
	}
	m.StepsLeft = b
	return 2
q:
	o = 1
	p = n - o
	ae = base.B2i32(o < p)
	if o < p {
		g = g + 16
		n = p
		x = ae
		y = i
		goto k
	}
	goto a
r:
	m.StepsLeft = b
	return 0
}
func Fn2824(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, m7, m8, m9, na, nb, e, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, g, gZ, cN int32
	var bn, cO, cP, cQ, bO, cR, g0, cS, cT, ad, cU, cV, ae, eT, cW, cX int32
	var ax, af, ag, ny, nz, nA, nB, nC, nD, nE, p, nF, nG, g1, nH, cY int32
	var c, nI, g2, nJ, g3, nK, nL, g4, nM, eU, n, nN, nO, g5, nP, h int32
	var nQ, nR, eV, eW, nS, nT, nU, eX, bP, nV, g6, eY, U, g7, eZ, nW int32
	var g8, g9, ha, bQ, hb, hc, hd, he, ay, e0, hf, hg, hh, e1, hi, bR int32
	var hj, cZ, hk, e2, hl, hm, e3, c0, hn, ho, hp, hq, hr, hs, nX, ht int32
	var az, hu, bz, c1, bS, c2, bT, hv, S, hw, e4, hx, hy, hz, hA, hB int32
	var hC, hD, aA, e5, hE, hF, hG, e6, hH, bU, hI, c3, hJ, e7, hK, hL int32
	var e8, c4, hM, hN, hO, hP, hQ, hR, nY, hS, aB, nZ, c5, c6, c7, c8 int32
	var c9, a7, bA, bo, aC, bB, bp, i, ab, j, aD, q, o, n0, n1, hT int32
	var n2, bV, n3, hU, n4, n5, n6, da, n7, hV, hW, n8, hX, bC, n9, oa int32
	var ob, d, oc, od, hY, ah, aE, e9, hZ, h0, h1, fa, h2, bW, h3, db int32
	var h4, fb, h5, h6, fc, dc, h7, h8, h9, ia, ib, ic, oe, id, aF, fd int32
	var dd, fe, de, ff, V, of, ie, ig, bX, bY, ih, fg, fh, bD, fi, ii int32
	var bq, fj, br, ac, og, bZ, W, ij, df, ik, il, im, in, io, aG, fk int32
	var ip, iq, ir, fl, is, b0, it, dg, iu, fm, iv, iw, fn, dh, ix, iy int32
	var iz, iA, iB, iC, oh, iD, aH, oi, iE, di, dj, iF, T, fo, fp, iG int32
	var b1, iH, aI, fq, iI, iJ, iK, fr, iL, b2, iM, dk, iN, fs, iO, iP int32
	var ft, dl, iQ, iR, iS, iT, iU, iV, oj, iW, aJ, ok, dm, b3, dn, do int32
	var b4, Q, dp, a8, bE, R, ol, om, b5, bF, on, iX, oo, op, oq, dq int32
	var or, iY, fu, os, ot, ou, ov, dr, ow, iZ, i0, ox, i1, i2, i3, i4 int32
	var fv, fw, oy, i5, ds, dt, i6, oz, du, oA, i7, i8, bG, i9, bH, fx int32
	var oB, oC, l, X, ja, fy, jb, jc, jd, aK, fz, je, jf, jg, fA, jh int32
	var b6, ji, dv, jj, fB, jk, jl, fC, dw, jm, jn, jo, jp, jq, jr, oD int32
	var js, aL, oE, dx, jt, Y, ju, dy, jv, jw, jx, jy, jz, aM, fD, jA int32
	var jB, jC, fE, jD, b7, jE, dz, jF, fF, jG, jH, fG, dA, jI, jJ, jK int32
	var jL, jM, jN, oF, jO, aN, oG, jP, dB, dC, jQ, Z, jR, dD, jS, jT int32
	var jU, jV, jW, aO, fH, jX, jY, jZ, fI, j0, b8, j1, dE, j2, fJ, j3 int32
	var j4, fK, dF, j5, j6, j7, j8, j9, ka, oH, kb, aP, oI, kc, dG, dH int32
	var fL, aQ, aR, fM, kd, ke, kf, fN, kg, b9, kh, dI, ki, fO, kj, kk int32
	var fP, dJ, kl, km, kn, ko, kp, kq, oJ, kr, aS, ks, aT, ai, fQ, kt int32
	var ku, kv, fR, kw, ca, kx, dK, ky, fS, kz, kA, fT, dL, kB, kC, kD int32
	var kE, kF, kG, oK, kH, aU, kI, aa, kJ, fU, kK, kL, kM, aV, fV, kN int32
	var kO, kP, fW, kQ, cb, kR, dM, kS, fX, kT, kU, fY, dN, kV, kW, kX int32
	var kY, kZ, k0, oL, k1, aW, oM, dO, k2, aX, aY, fZ, k3, k4, k5, f0 int32
	var k6, cc, k7, dP, k8, f1, k9, la, f2, dQ, lb, lc, ld, le, lf, lg int32
	var oN, lh, aZ, li, a0, a1, f3, lj, lk, ll, f4, lm, cd, ln, dR, lo int32
	var f5, lp, lq, f6, dS, lr, ls, lt, lu, lv, lw, oO, lx, a2, oP, oQ int32
	var a3, ce, bs, oR, ly, lz, lA, lB, lC, lD, oS, lE, bI, a9, ba, bb int32
	var a4, bc, oT, oU, lF, lG, f7, f8, oV, lH, bJ, f9, dT, lI, lJ, lK int32
	var lL, lM, lN, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, oW, ga, d4 int32
	var gb, cf, lO, aj, a5, bd, be, bf, bg, bh, oX, lP, cg, oY, lQ, lR int32
	var lS, d5, d6, ak, oZ, lT, d7, gc, o0, lU, lV, bK, ch, lW, lX, ci int32
	var o1, lY, d8, bt, o2, o3, d9, o4, o5, ea, o6, o7, o8, gd, o9, pa int32
	var pb, pc, pd, lZ, l1, ge, l2, pe, pf, eb, pg, ph, pi, pj, l3, cj int32
	var l4, pk, l5, ec, l6, l7, l8, l9, ma, ed, ee, ef, eg, pl, pm, eh int32
	var pn, po, ei, pp, pq, pr, gf, ps, pt, mb, pu, pv, mc, md, me, mf int32
	var gg, pw, px, ej, py, pz, mg, gh, gi, gj, gk, pA, mh, mi, mj, mk int32
	var ml, ek, el, em, en, mm, eo, ep, eq, er, es, et, eu, ev, ew, pB int32
	var mn, mo, ck, gl, pC, pD, pE, mp, cl, mq, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, pF, mr, ex, gm, pG, ms, mt, mu, mv, ey int32
	var ez, pH, pI, pJ, eA, pK, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, pL, mw, cy, bu, bv, bi, al, r, am, bw, an int32
	var ao, ap, aq, ar, as, at, pM, pN, eB, pO, pP, eC, pQ, pR, pS, gD int32
	var pT, pU, mx, pV, pW, my, mz, mA, mB, gE, pX, pY, eD, pZ, p0, p1 int32
	var p2, gF, eE, gG, p3, mC, eF, gH, gI, gJ, p4, mD, mE, bL, cz, mF int32
	var mG, cA, p5, mH, eG, bx, p6, p7, eH, p8, p9, eI, qa, qb, qc, gK int32
	var qd, qe, qf, qg, qh, mI, mJ, gL, mK, qi, qj, eJ, qk, ql, qm, qn int32
	var mL, cB, mM, qo, mN, eK, mO, mP, mQ, mR, mS, gM, mT, gN, eL, qp int32
	var qq, mU, eM, eN, qr, qs, eO, qt, qu, qv, gO, qw, qx, qy, qz, qA int32
	var mV, mW, mX, mY, qB, qC, gP, qD, qE, bM, cC, cD, qF, eP, gQ, qG int32
	var mZ, qH, gR, qI, m0, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, qJ, qK, qL, qM, qN, qO int32
	var f, qP, qQ, qR int32
	var m1, qS, qT, gS, au, qU, by, m2, cE, m3, bj, bN, cF, gT, gU, cG int64
	var cH, gV, gW, m4, cI, cJ, m5, bk, bl, cK, eQ, m6, bm, a6, eR, eS int64
	var cL, cM, gX, gY, av, aw, O, P int64
	_, _, _, _, _, _, _, _, _, _ = pa, pc, pt, pu, pU, pV, qe, qg, qx, qz
	k = 0
	m1 = 0
	m7 = m.G1
	if m7 == 2 {
		goto C
	}
	g = l0
	gZ = k
	cN = k
	bn = k
	cO = k
	cP = k
	cQ = k
	bO = k
	cR = k
	g0 = k
	cS = k
	cT = k
	ad = k
	cU = k
	cV = k
	ae = k
	eT = k
	cW = k
	cX = k
	ax = k
	af = k
	ag = k
	gS = m1
	au = m1
D:
	ny = m.G1
	if ny == 2 {
		goto E
	}
	p = k
F:
	nF = m.G1
	if nF == 0 {
		goto G
	}
	cY = gZ
	c = g0
H:
	nI = m.G1
	if cY != 0 {
		goto I
	}
	g2 = 1
J:
	if g2 == 0 {
		eP = g
		gQ = c
		goto A
	}
	nJ = m.G1
	g3 = 0
	if base.B2i32(nJ == g3)|base.B2i32(p == g3) != 0 {
		goto K
	}
	by = gS
L:
	nL = m.G1
	if nL == 0 {
		goto M
	}
	eU = cY
	n = eT
N:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(p == 1) != 0 {
		goto O
	}
	h = cU
P:
	nQ = m.G1
	if nQ == 0 {
		goto Q
	}
	eV = eU
	eW = cQ
R:
	nS = m.G1
	if nS == 0 {
		goto S
	}
	c9 = eV
	a7 = cN
	bA = bn
	bo = cO
	aC = cP
	bB = eW
	bp = bO
	i = cR
	ab = cS
	j = cT
	aD = cV
	q = cW
	o = cX
T:
	n0 = m.G1
	if n0 == 0 {
		goto U
	}
	bV = c9
V:
	n3 = m.G1
	if bV != 0 {
		goto W
	}
	hU = 1
X:
	if hU != 0 {
		goto Y
	}
	hW = bV
Z:
	n8 = m.G1
	if n8 == 0 {
		goto aa
	}
	bC = hW
	cE = by
ab:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(p == 3) != 0 {
		goto ac
	}
	d = bB
ad:
	oc = m.G1
	if oc == 0 {
		goto ae
	}
	fd = bC
	dd = a7
	fe = bA
	de = bo
	ff = bp
	V = ax
af:
	of = m.G1
	if of == 0 {
		goto ag
	}
	ie = de
	ig = ae
	bX = af
	bY = ag
	m3 = cE
ah:
	ih = fd
	fg = dd
	fh = fe
	bD = ie
	fi = aC
	ii = ff
	bq = ab
	fj = ad
	br = aD
	ac = ig
	bj = m3
	bN = au
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = m.G1
	if og == 0 {
		goto aj
	}
	do = ih
	b4 = fg
	Q = fh
	dp = bD
	a8 = fi
	bE = ii
	R = fj
ak:
	ol = m.G1
	if ol == 0 {
		goto al
	}
	b5 = do
	bF = dp
am:
	on = m.G1
	if b5 != 0 {
		goto an
	}
	iX = 1
ao:
	if iX != 0 {
		goto ap
	}
	fu = b5
aq:
	os = m.G1
	if os != 0 {
		goto ar
	}
	cF = base.I64_extend_i32_u(Q) * 56
as:
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(p == 5) != 0 {
		goto at
	}
	dr = fu
au:
	ow = m.G1
	if dr != 0 {
		goto av
	}
	iZ = 1
aw:
	if iZ == 0 {
		ds = dr
		dt = bF
		i6 = bE
		cG = cF
		goto ax
	}
	i0 = dr
	gT = cF
ay:
	ox = m.G1
	if ox != 0 {
		goto az
	}
	i1 = base.B2i32(Q == 0)
	if Q == 0 {
		lB = i1
		lC = bF
		lD = bE
		m5 = gT
		goto aA
	}
	i2 = i1
	i3 = 7
aB:
	i4 = i2
	fv = bF
	gU = gT
	fw = i3
aC:
	oy = m.G1
	if oy == 0 {
		goto aD
	}
	ds = i4
	dt = fv
	i6 = fw
	cG = gU
ax:
	oz = m.G1
	if oz == 0 {
		goto aE
	}
	lB = ds
	lC = dt
	lD = i6
	m5 = cG
aA:
	oS = m.G1
	if oS == 0 {
		goto aF
	}
	lE = lD
aG:
	bI = lB
	a9 = b4
	ba = lC
	bb = a8
	a4 = lE
	bc = br
	bk = bj
	bl = m5
o:
	oT = m.G1
	if oT == 0 {
		goto aH
	}
	lJ = bI
	lK = Q
	lL = a4
	lM = bq
	lN = ac
aI:
	dU = lJ
	dV = a9
	dW = lK
	dX = ba
	dY = bb
	dZ = lL
	d0 = lM
	d1 = R
	d2 = bc
	d3 = lN
	cK = bk
	eQ = bl
r:
	oW = m.G1
	if oW != 0 {
		goto aJ
	}
	m6 = cK + 1
aK:
	ga = dU
	d4 = dV
	gb = dW
	cf = dX
	lO = dY
	aj = dZ
	a5 = d0
	bd = d1
	be = d2
	bf = d3
	bg = bX
	bh = bY
	bm = eQ
	a6 = m6
aL:
	oX = m.G1
	if oX == 0 {
		goto aM
	}
	d5 = ga
	d6 = gb
	ak = lO
aN:
	oZ = m.G1
	if oZ == 0 {
		goto aO
	}
	d7 = d5
	gc = d4
aP:
	o0 = m.G1
	if o0 == 0 {
		goto aQ
	}
	lU = d7
	lV = i
aR:
	bK = lU
	ch = gc
	lW = d6
	lX = cf
	ci = lV
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = m.G1
	if o1 == 0 {
		goto aT
	}
	d8 = lW
	bt = lX
aU:
	o2 = m.G1
	if o2 == 0 {
		goto aV
	}
	d9 = d8
aW:
	o4 = m.G1
	if o4 == 0 {
		goto aX
	}
	ea = d9
aY:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(p == 6) != 0 {
		goto aZ
	}
	gd = ch
a0:
	o9 = m.G1
	if o9 == 0 {
		goto a1
	}
	l1 = ea
a2:
	ge = gd
	l2 = l1
a3:
	pe = m.G1
	if pe == 0 {
		goto a4
	}
	eb = l2
a5:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(p == 7) != 0 {
		goto a6
	}
a7:
	pi = m.G1
	if pi == 0 {
		goto a8
	}
	l3 = ge
a9:
	cj = l3
	l4 = eb
ba:
	pk = m.G1
	if pk == 0 {
		goto bb
	}
	l7 = bK
	l8 = l4
	l9 = ci
bc:
	ma = l7
	ed = cj
	ee = l8
	ef = bt
	eg = l9
bd:
	pl = m.G1
	if pl == 0 {
		goto be
	}
	eh = ma
bf:
	pn = m.G1
	if pn == 0 {
		goto bg
	}
	ei = eh
bh:
	pp = m.G1
	if base.B2i32(pp == 0)|base.B2i32(p == 8) != 0 {
		goto bi
	}
	gf = ei
bj:
	ps = m.G1
	if ps == 0 {
		goto bk
	}
	md = gf
	me = ee
bl:
	mf = md
	gg = me
bm:
	pw = m.G1
	if pw == 0 {
		goto bn
	}
	ej = mf
bo:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(p == 9) != 0 {
		goto bp
	}
bq:
	mg = ej
	gh = ed
	gi = gg
	gj = ef
	gk = eg
br:
	pA = m.G1
	if pA == 0 {
		goto bs
	}
	mj = mg
	mk = d
bt:
	ml = mj
	ek = gh
	el = gi
	em = gj
	en = ak
	mm = mk
	eo = aj
	ep = gk
	eq = a5
	er = bd
	es = be
	et = bf
	eu = V
	ev = bg
	ew = bh
	eR = a6
	eS = bm
bu:
	pB = m.G1
	if pB == 0 {
		goto bv
	}
	ck = ml
	gl = mm
bw:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(p == 10) != 0 {
		goto bx
	}
by:
	pE = m.G1
	if pE == 0 {
		goto bz
	}
	mp = ck
	cl = ek
	mq = el
	cm = em
	cn = en
	co = gl
	cp = eo
	cq = ep
	cr = eq
	cs = er
	ct = es
	cu = et
	cv = eu
	cw = ev
	cx = ew
	cL = eR
	cM = eS
bA:
	pF = m.G1
	if pF == 0 {
		goto bB
	}
	ey = mp
	ez = mq
bC:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(p == 11) != 0 {
		goto bD
	}
	eA = ey
bE:
	pK = m.G1
	if pK == 0 {
		goto bF
	}
	gn = eA
	gp = cl
	gq = ez
	gr = cm
	gs = cn
	gt = co
	gu = cp
	gv = cq
	gw = cr
	gx = cs
	gy = ct
	gz = cu
	gA = cv
	gB = cw
	gC = cx
	gX = cL
	gY = cM
B:
	pL = m.G1
	if pL == 0 {
		goto bG
	}
	mw = gt
bH:
	cy = gn
	bu = gp
	bv = gq
	bi = gr
	al = gs
	r = mw
	am = gu
	bw = gv
	an = gw
	ao = gx
	ap = gy
	aq = gz
	ar = gA
	as = gB
	at = gC
	av = gX
	aw = gY
p:
	pM = m.G1
	if pM == 0 {
		goto bI
	}
	eB = cy
bJ:
	pO = m.G1
	if pO == 0 {
		goto bK
	}
	eC = eB
bL:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(p == 12) != 0 {
		goto bM
	}
	gD = eC
bN:
	pT = m.G1
	if pT == 0 {
		goto bO
	}
	mz = gD
	mA = bv
bP:
	mB = mz
	gE = mA
bQ:
	pX = m.G1
	if pX == 0 {
		goto bR
	}
	eD = mB
bS:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(p == 13) != 0 {
		goto bT
	}
bU:
	p1 = m.G1
	if p1 == 0 {
		goto bV
	}
	eF = eD
	gH = bu
	gI = gE
	gJ = bw
bW:
	p4 = m.G1
	if p4 == 0 {
		goto bX
	}
	mD = eF
	mE = gJ
bY:
	bL = mD
	cz = gH
	mF = gI
	mG = bi
	cA = mE
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = m.G1
	if p5 == 0 {
		goto b0
	}
	eG = mF
	bx = mG
b1:
	p6 = m.G1
	if p6 == 0 {
		goto b2
	}
	eH = eG
b3:
	p8 = m.G1
	if p8 == 0 {
		goto b4
	}
	eI = eH
b5:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(p == 14) != 0 {
		goto b6
	}
	gK = cz
b7:
	qd = m.G1
	if qd == 0 {
		goto b8
	}
	mJ = eI
b9:
	gL = gK
	mK = mJ
ca:
	qi = m.G1
	if qi == 0 {
		goto cb
	}
	eJ = mK
cc:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(p == 15) != 0 {
		goto cd
	}
ce:
	qm = m.G1
	if qm == 0 {
		goto cf
	}
	mL = gL
cg:
	cB = mL
	mM = eJ
ch:
	qo = m.G1
	if qo == 0 {
		goto ci
	}
	mP = bL
	mQ = mM
	mR = cA
cj:
	mS = mP
	gM = cB
	mT = mQ
	gN = bx
	eL = mR
ck:
	qp = m.G1
	if qp == 0 {
		goto cl
	}
	eM = mS
	eN = mT
cm:
	qr = m.G1
	if qr == 0 {
		goto cn
	}
	eO = eN
co:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(p == 16) != 0 {
		goto cp
	}
	gO = eL
cq:
	qw = m.G1
	if qw == 0 {
		goto cr
	}
	mW = eO
cs:
	mX = mW
	mY = gO
ct:
	qB = m.G1
	if qB == 0 {
		goto cu
	}
	gP = mX
cv:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(p == 17) != 0 {
		goto cw
	}
cx:
	bM = g
	cC = eM
	cD = c
q:
	qF = m.G1
	if qF == 0 {
		goto cy
	}
cz:
	eP = bM
	gQ = cD
A:
	qG = m.G1
	if qG == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 104
	nb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(e)))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+28))
	nj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	nk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	qS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	nl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	nn = *(*int32)(unsafe.Add(a, uint32(e)+56))
	no = *(*int32)(unsafe.Add(a, uint32(e)+60))
	np = *(*int32)(unsafe.Add(a, uint32(e)+64))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+68))
	qT = *(*int64)(unsafe.Add(a, uint32(e)+72))
	nr = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ns = *(*int32)(unsafe.Add(a, uint32(e)+84))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+88))
	nu = *(*int32)(unsafe.Add(a, uint32(e)+92))
	nv = *(*int32)(unsafe.Add(a, uint32(e)+96))
	nw = *(*int32)(unsafe.Add(a, uint32(e)+100))
	nx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = nc
	gZ = nx
	cN = nd
	bn = ne
	cO = nf
	cP = ng
	cQ = nh
	bO = ni
	cR = nj
	g0 = nk
	cS = nl
	cT = nm
	ad = nn
	cU = no
	cV = np
	ae = nq
	eT = nr
	cW = ns
	cX = nt
	ax = nu
	af = nv
	ag = nw
	gS = qS
	au = qT
	goto D
a:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = N
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = L
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 104
	m.StepsLeft = b
	return 0
E:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	p = nE
	goto F
G:
	nG = m.G0
	g1 = nG - 16
	m.G0 = g1
	nH = *(*int32)(unsafe.Add(a, uint32(g)+112))
	cY = nH
	c = g1
	goto H
I:
	g2 = nI
	goto J
K:
	m.StepsLeft = b - 1
	qU = Fn2867(m, g)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		s = cY
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = bO
		z = cR
		A = cS
		B = cT
		C = ad
		D = cU
		E = cV
		F = ae
		G = eT
		H = cW
		I = cX
		J = ax
		K = af
		L = ag
		O = gS
		P = au
		N = 0
		goto a
	}
	by = qU
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = by
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if g4 != 0 {
		eP = g
		gQ = c
		goto A
	}
	nM = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = g4
	n = nM
	goto N
O:
	m.StepsLeft = b - 1
	nO = Fn2903(m, g, 10)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	nP = m.G1
	if nP == g5 {
		s = eU
		t = cN
		u = bn
		v = cO
		w = cP
		x = cQ
		y = bO
		z = cR
		A = cS
		B = cT
		C = ad
		D = cU
		E = cV
		F = ae
		G = n
		H = cW
		I = cX
		J = ax
		K = af
		L = ag
		O = by
		P = au
		N = g5
		goto a
	}
	h = nO
	goto P
Q:
	nR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	eV = 0
	eW = nR
	goto R
S:
	if eW != 0 {
		bM = g
		cC = eV
		cD = c
		goto q
	}
	nT = *(*int32)(unsafe.Add(a, uint32(h)))
	nU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eX = nT + nU
	*(*int32)(unsafe.Add(a, uint32(eX)+16)) = 0
	m2 = 0
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = m2
	*(*int64)(unsafe.Add(a, uint32(eX))) = m2
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	nV = *(*int32)(unsafe.Add(a, uint32(bP)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if g6 == 16777471 {
		goto cB
	}
	eY = 4
cC:
	U = bP + eY
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	eZ = g7 & 255
	nW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = 0
	g9 = base.B2i32(g7 < g8)
	if g9 == g8 {
		goto cD
	}
	ha = int32(*(*int8)(unsafe.Add(a, uint32(U)+1)))
	bQ = ha & 255
	if 0 <= ha {
		goto cE
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(U)+2)))
	if 0 <= hc {
		goto cF
	}
	ay = c + 8
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if 0 <= e0 {
		goto cG
	}
	hf = 255
	hg = e0 & hf
	hh = int32(*(*int8)(unsafe.Add(a, uint32(U)+1)))
	e1 = hh & hf
	if 0 <= hh {
		goto cH
	}
	hi = int32(*(*int8)(unsafe.Add(a, uint32(U)+2)))
	bR = (hi&127 | hg<<14) & 2080895
	if 0 <= hi {
		goto cI
	}
	hj = int32(*(*int8)(unsafe.Add(a, uint32(U)+3)))
	cZ = (e1<<14 | hj&127) & 2080895
	if 0 <= hj {
		goto cJ
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	e2 = hk | bR<<14
	hl = base.I32_extend8_s(hk)
	if 0 <= hl {
		goto cK
	}
	hm = int32(*(*int8)(unsafe.Add(a, uint32(U)+5)))
	e3 = hm&255 | cZ<<14
	c0 = cZ | bR<<7
	if 0 <= hm {
		goto cL
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(U)+6)))
	ho = hn&255 | e2<<14
	if 0 <= hn {
		goto cM
	}
	hq = int32(*(*int8)(unsafe.Add(a, uint32(U)+7)))
	hr = hq&255 | e3<<14
	hs = ho & 2080895
	if 0 <= hq {
		goto cN
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	ht = 15
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(hr<<8&532709120|(nX|hs<<(uint(ht)%32))) | base.I64_extend_i32_u(int32(uint32(hl)>>3)&ht|c0<<4)<<32
	az = 9
b:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = bn
	c1 = az
	bS = hu
	c2 = bQ
	bT = hu & 2147483647
s:
	hv = eY + c1
	S = bP + hv
	hw = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	e4 = hw & 255
	if 0 <= hw {
		c5 = 1
		c6 = bz
		c7 = bS
		c8 = e4
		goto t
	}
	hx = int32(*(*int8)(unsafe.Add(a, uint32(S)+1)))
	hy = hx & 255
	if 0 <= hx {
		goto cO
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	hA = 0
	hB = base.B2i32(hz < hA)
	if hB == hA {
		goto cP
	}
	aA = c + 8
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= e5 {
		goto cQ
	}
	hE = 255
	hF = e5 & hE
	hG = int32(*(*int8)(unsafe.Add(a, uint32(S)+1)))
	e6 = hG & hE
	if 0 <= hG {
		goto cR
	}
	hH = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	bU = (hH&127 | hF<<14) & 2080895
	if 0 <= hH {
		goto cS
	}
	hI = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	c3 = (e6<<14 | hI&127) & 2080895
	if 0 <= hI {
		goto cT
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	e7 = hJ | bU<<14
	hK = base.I32_extend8_s(hJ)
	if 0 <= hK {
		goto cU
	}
	hL = int32(*(*int8)(unsafe.Add(a, uint32(S)+5)))
	e8 = hL&255 | c3<<14
	c4 = c3 | bU<<7
	if 0 <= hL {
		goto cV
	}
	hM = int32(*(*int8)(unsafe.Add(a, uint32(S)+6)))
	hN = hM&255 | e7<<14
	if 0 <= hM {
		goto cW
	}
	hP = int32(*(*int8)(unsafe.Add(a, uint32(S)+7)))
	hQ = hP&255 | e8<<14
	hR = hN & 2080895
	if 0 <= hP {
		goto cX
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	hS = 15
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(hQ<<8&532709120|(nY|hR<<(uint(hS)%32))) | base.I64_extend_i32_u(int32(uint32(hK)>>3)&hS|c4<<4)<<32
	aB = 9
c:
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = aB
	c6 = bz
	c7 = hB
	c8 = nZ & 2147483647
t:
	c9 = base.B2i32(2000 < uint32(bT))
	a7 = c5
	bA = c6
	bo = S
	aC = hv
	bB = c7
	bp = c2
	i = bP
	ab = c8
	j = bT
	aD = g6
	q = nV
	o = nW
	goto T
cB:
	eY = 8
	goto cC
cD:
	bz = bn
	c1 = 1
	bS = g9
	c2 = bO
	bT = eZ
	goto s
cE:
	hb = eZ << 7 & 16256
	bz = bn
	c1 = 2
	bS = hb
	c2 = bQ
	bT = bQ | hb
	goto s
cF:
	hd = eZ << 14 & 2080768
	he = hd | bQ<<7&16256
	bz = hd
	c1 = 3
	bS = he
	c2 = bQ
	bT = he | hc
	goto s
cG:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(e0) & 255
	az = 1
	goto b
cH:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(hg<<7&16256 | e1)
	az = 2
	goto b
cI:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(bR | e1<<7&16256)
	az = 3
	goto b
cJ:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(cZ | bR<<7)
	az = 4
	goto b
cK:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(e2|cZ<<7) | base.I64_extend_i32_u(int32(uint32(bR)>>18))<<32
	az = 5
	goto b
cL:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(e3|e2<<7&266354560) | base.I64_extend_i32_u(int32(uint32(c0)>>18))<<32
	az = 6
	goto b
cM:
	hp = 7
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(ho&-266354561|e3<<(uint(hp)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(c0)>>11))<<32
	az = hp
	goto b
cN:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(hr&-266354561|hs<<7) | base.I64_extend_i32_u(int32(uint32(c0)>>4))<<32
	az = 8
	goto b
cO:
	c5 = 2
	c6 = bz
	c7 = bS
	c8 = hy | e4<<7&16256
	goto t
cP:
	hC = e4 << 14 & 2080768
	hD = hC | hy<<7&16256
	c5 = 3
	c6 = hC
	c7 = hD
	c8 = hD | hz
	goto t
cQ:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(e5) & 255
	aB = 1
	goto c
cR:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(hF<<7&16256 | e6)
	aB = 2
	goto c
cS:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(bU | e6<<7&16256)
	aB = 3
	goto c
cT:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(c3 | bU<<7)
	aB = 4
	goto c
cU:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(e7|c3<<7) | base.I64_extend_i32_u(int32(uint32(bU)>>18))<<32
	aB = 5
	goto c
cV:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(e8|e7<<7&266354560) | base.I64_extend_i32_u(int32(uint32(c4)>>18))<<32
	aB = 6
	goto c
cW:
	hO = 7
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(hN&-266354561|e8<<(uint(hO)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(c4)>>11))<<32
	aB = hO
	goto c
cX:
	*(*int64)(unsafe.Add(a, uint32(aA))) = base.I64_extend_i32_u(hQ&-266354561|hR<<7) | base.I64_extend_i32_u(int32(uint32(c4)>>4))<<32
	aB = 8
	goto c
U:
	if c9 == 0 {
		goto cY
	}
	hT = c9
cZ:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 267
	ml = hT
	ek = a7
	el = bA
	em = bo
	en = aC
	mm = bB
	eo = bp
	ep = i
	eq = ab
	er = ad
	es = aD
	et = ae
	eu = ax
	ev = af
	ew = ag
	eR = by
	eS = au
	goto bu
c0:
	n2 = *(*int32)(unsafe.Add(a, _consts[18]))
	bV = n2
	goto V
cY:
	n1 = base.B2i32(uint32(ab) < 2001)
	if uint32(ab) < 2001 {
		goto c0
	}
	hT = n1
	goto cZ
W:
	hU = n3
	goto X
Y:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(p == 2) != 0 {
		goto c1
	}
	da = bV
c2:
	n7 = m.G1
	if da != 0 {
		goto c3
	}
	hV = 1
c4:
	if hV == 0 {
		gn = da
		gp = a7
		gq = bA
		gr = bo
		gs = aC
		gt = bB
		gu = bp
		gv = i
		gw = ab
		gx = ad
		gy = aD
		gz = ae
		gA = ax
		gB = af
		gC = ag
		gX = by
		gY = au
		goto B
	}
	hW = da
	goto Z
c1:
	m.StepsLeft = b - 1
	n5 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		s = bV
		t = a7
		u = bA
		v = bo
		w = aC
		x = bB
		y = bp
		z = i
		A = ab
		B = j
		C = ad
		D = h
		E = aD
		F = ae
		G = n
		H = q
		I = o
		J = ax
		K = af
		L = ag
		O = by
		P = au
		N = 2
		goto a
	}
	da = n5
	goto c2
c3:
	hV = n7
	goto c4
aa:
	hX = j*12 + 32
	bC = hX
	cE = base.I64_extend_i32_u(hX)
	goto ab
ac:
	m.StepsLeft = b - 1
	oa = Fn1662(m, cE)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		s = bC
		t = a7
		u = bA
		v = bo
		w = aC
		x = bB
		y = bp
		z = i
		A = ab
		B = j
		C = ad
		D = h
		E = aD
		F = ae
		G = n
		H = q
		I = o
		J = ax
		K = af
		L = ag
		O = cE
		P = au
		N = 3
		goto a
	}
	d = oa
	goto ad
ae:
	od = base.B2i32(d == 0)
	if d == 0 {
		gn = bC
		gp = a7
		gq = od
		gr = bo
		gs = aC
		gt = d
		gu = bp
		gv = i
		gw = ab
		gx = ad
		gy = aD
		gz = ae
		gA = ax
		gB = af
		gC = ag
		gX = cE
		gY = au
		goto B
	}
	hY = a7 + aC
	if bC != 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	ah = hY + i
	aE = d + 8
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if 0 <= e9 {
		goto c7
	}
	hZ = 255
	h0 = e9 & hZ
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+1)))
	fa = h1 & hZ
	if 0 <= h1 {
		goto c8
	}
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+2)))
	bW = (h2&127 | h0<<14) & 2080895
	if 0 <= h2 {
		goto c9
	}
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+3)))
	db = (fa<<14 | h3&127) & 2080895
	if 0 <= h3 {
		goto da
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	fb = h4 | bW<<14
	h5 = base.I32_extend8_s(h4)
	if 0 <= h5 {
		goto db
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+5)))
	fc = h6&255 | db<<14
	dc = db | bW<<7
	if 0 <= h6 {
		goto dc
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(ah)+6)))
	h8 = h7&255 | fb<<14
	if 0 <= h7 {
		goto dd
	}
	ia = int32(*(*int8)(unsafe.Add(a, uint32(ah)+7)))
	ib = ia&255 | fc<<14
	ic = h8 & 2080895
	if 0 <= ia {
		goto de
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	id = 15
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(ib<<8&532709120|(oe|ic<<(uint(id)%32))) | base.I64_extend_i32_u(int32(uint32(h5)>>3)&id|dc<<4)<<32
	aF = 9
d:
	fd = 1
	dd = aF
	fe = ah
	de = hY
	ff = 0
	V = base.B2i32(aD != 16777471)
	goto af
c5:
	base.MemoryFill(m, d, int32(0), bC)
	goto c6
c7:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(e9) & 255
	aF = 1
	goto d
c8:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(h0<<7&16256 | fa)
	aF = 2
	goto d
c9:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(bW | fa<<7&16256)
	aF = 3
	goto d
da:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(db | bW<<7)
	aF = 4
	goto d
db:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(fb|db<<7) | base.I64_extend_i32_u(int32(uint32(bW)>>18))<<32
	aF = 5
	goto d
dc:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(fc|fb<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dc)>>18))<<32
	aF = 6
	goto d
dd:
	h9 = 7
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(h8&-266354561|fc<<(uint(h9)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dc)>>11))<<32
	aF = h9
	goto d
de:
	*(*int64)(unsafe.Add(a, uint32(aE))) = base.I64_extend_i32_u(ib&-266354561|ic<<7) | base.I64_extend_i32_u(int32(uint32(dc)>>4))<<32
	aF = 8
	goto d
ag:
	if j == 0 {
		ga = fd
		d4 = dd
		gb = fe
		cf = de
		lO = aC
		aj = ff
		a5 = ab
		bd = ad
		be = aD
		bf = ae
		bg = af
		bh = ag
		bm = au
		a6 = 1
		goto aL
	}
	ie = dd + de
	ig = 0
	bX = j - 1
	bY = d + 32
	m3 = 0
	goto ah
aj:
	if o <= bD {
		goto df
	}
	bZ = bY + ac*12
	W = bD + i
	ij = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	df = ij & 255
	if 0 <= ij {
		goto dg
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(W)+1)))
	il = ik & 255
	if 0 <= ik {
		goto dh
	}
	in = int32(*(*int8)(unsafe.Add(a, uint32(W)+2)))
	if 0 <= in {
		goto di
	}
	aG = c + 8
	fk = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= fk {
		goto dj
	}
	ip = 255
	iq = fk & ip
	ir = int32(*(*int8)(unsafe.Add(a, uint32(W)+1)))
	fl = ir & ip
	if 0 <= ir {
		goto dk
	}
	is = int32(*(*int8)(unsafe.Add(a, uint32(W)+2)))
	b0 = (is&127 | iq<<14) & 2080895
	if 0 <= is {
		goto dl
	}
	it = int32(*(*int8)(unsafe.Add(a, uint32(W)+3)))
	dg = (fl<<14 | it&127) & 2080895
	if 0 <= it {
		goto dm
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	fm = iu | b0<<14
	iv = base.I32_extend8_s(iu)
	if 0 <= iv {
		goto dn
	}
	iw = int32(*(*int8)(unsafe.Add(a, uint32(W)+5)))
	fn = iw&255 | dg<<14
	dh = dg | b0<<7
	if 0 <= iw {
		goto do
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(W)+6)))
	iy = ix&255 | fm<<14
	if 0 <= ix {
		goto dp
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(W)+7)))
	iB = iA&255 | fn<<14
	iC = iy & 2080895
	if 0 <= iA {
		goto dq
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	iD = 15
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(iB<<8&532709120|(oh|iC<<(uint(iD)%32))) | base.I64_extend_i32_u(int32(uint32(iv)>>3)&iD|dh<<4)<<32
	aH = 9
e:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iE = oi & 2147483647
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iE
	di = iE
	dj = aH
u:
	iF = dj + bD
	T = i + iF
	fo = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	fp = fo & 255
	if 0 <= fo {
		dm = fo
		b3 = fp
		dn = 1
		goto v
	}
	iG = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	b1 = iG & 255
	if 0 <= iG {
		goto dr
	}
	iH = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if 0 <= iH {
		goto ds
	}
	aI = c + 8
	fq = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if 0 <= fq {
		goto dt
	}
	iI = 255
	iJ = fq & iI
	iK = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	fr = iK & iI
	if 0 <= iK {
		goto du
	}
	iL = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	b2 = (iL&127 | iJ<<14) & 2080895
	if 0 <= iL {
		goto dv
	}
	iM = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	dk = (fr<<14 | iM&127) & 2080895
	if 0 <= iM {
		goto dw
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	fs = iN | b2<<14
	iO = base.I32_extend8_s(iN)
	if 0 <= iO {
		goto dx
	}
	iP = int32(*(*int8)(unsafe.Add(a, uint32(T)+5)))
	ft = iP&255 | dk<<14
	dl = dk | b2<<7
	if 0 <= iP {
		goto dy
	}
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(T)+6)))
	iR = iQ&255 | fs<<14
	if 0 <= iQ {
		goto dz
	}
	iT = int32(*(*int8)(unsafe.Add(a, uint32(T)+7)))
	iU = iT&255 | ft<<14
	iV = iR & 2080895
	if 0 <= iT {
		goto dA
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	iW = 15
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(iU<<8&532709120|(oj|iV<<(uint(iW)%32))) | base.I64_extend_i32_u(int32(uint32(iO)>>3)&iW|dl<<4)<<32
	aJ = 9
f:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = b1
	b3 = ok & 2147483647
	dn = aJ
v:
	do = base.B2i32(uint32(di) <= uint32(b3))
	b4 = dm
	Q = b3
	dp = dn
	a8 = iF
	bE = T
	R = bZ
	goto ak
df:
	dU = 0
	dV = fg
	dW = fh
	dX = bD
	dY = fi
	dZ = 267
	d0 = bq
	d1 = fj
	d2 = br
	d3 = ac
	cK = bj
	eQ = bN
	goto r
dg:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = df
	di = df
	dj = 1
	goto u
dh:
	im = il | df<<7&16256
	*(*int32)(unsafe.Add(a, uint32(bZ))) = im
	di = im
	dj = 2
	goto u
di:
	io = in | (df<<14&2080768 | il<<7&16256)
	*(*int32)(unsafe.Add(a, uint32(bZ))) = io
	di = io
	dj = 3
	goto u
dj:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(fk) & 255
	aH = 1
	goto e
dk:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(iq<<7&16256 | fl)
	aH = 2
	goto e
dl:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(b0 | fl<<7&16256)
	aH = 3
	goto e
dm:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(dg | b0<<7)
	aH = 4
	goto e
dn:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(fm|dg<<7) | base.I64_extend_i32_u(int32(uint32(b0)>>18))<<32
	aH = 5
	goto e
do:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(fn|fm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dh)>>18))<<32
	aH = 6
	goto e
dp:
	iz = 7
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(iy&-266354561|fn<<(uint(iz)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dh)>>11))<<32
	aH = iz
	goto e
dq:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(iB&-266354561|iC<<7) | base.I64_extend_i32_u(int32(uint32(dh)>>4))<<32
	aH = 8
	goto e
dr:
	dm = b1
	b3 = fp<<7&16256 | b1
	dn = 2
	goto v
ds:
	dm = b1
	b3 = iH | (fp<<14&2080768 | b1<<7&16256)
	dn = 3
	goto v
dt:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(fq) & 255
	aJ = 1
	goto f
du:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(iJ<<7&16256 | fr)
	aJ = 2
	goto f
dv:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(b2 | fr<<7&16256)
	aJ = 3
	goto f
dw:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(dk | b2<<7)
	aJ = 4
	goto f
dx:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(fs|dk<<7) | base.I64_extend_i32_u(int32(uint32(b2)>>18))<<32
	aJ = 5
	goto f
dy:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(ft|fs<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dl)>>18))<<32
	aJ = 6
	goto f
dz:
	iS = 7
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(iR&-266354561|ft<<(uint(iS)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dl)>>11))<<32
	aJ = iS
	goto f
dA:
	*(*int64)(unsafe.Add(a, uint32(aI))) = base.I64_extend_i32_u(iU&-266354561|iV<<7) | base.I64_extend_i32_u(int32(uint32(dl)>>4))<<32
	aJ = 8
	goto f
al:
	if do == 0 {
		i4 = do
		fv = dp
		gU = bN
		fw = 267
		goto aC
	}
	om = *(*int32)(unsafe.Add(a, _consts[18]))
	b5 = om
	bF = dp + a8
	goto am
an:
	iX = on
	goto ao
ap:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(p == 4) != 0 {
		goto dB
	}
	dq = b5
dC:
	or = m.G1
	if dq != 0 {
		goto dD
	}
	iY = 1
dE:
	if iY == 0 {
		i0 = dq
		gT = bN
		goto ay
	}
	fu = dq
	goto aq
dB:
	m.StepsLeft = b - 1
	op = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		s = b5
		t = b4
		u = Q
		v = bF
		w = a8
		x = d
		y = bE
		z = i
		A = bq
		B = j
		C = R
		D = h
		E = br
		F = ac
		G = n
		H = q
		I = o
		J = V
		K = bX
		L = bY
		O = bj
		P = bN
		N = 4
		goto a
	}
	dq = op
	goto dC
dD:
	iY = or
	goto dE
ar:
	cF = bN
	goto as
at:
	m.StepsLeft = b - 1
	ou = Fn1662(m, cF)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		s = fu
		t = b4
		u = Q
		v = bF
		w = a8
		x = d
		y = bE
		z = i
		A = bq
		B = j
		C = R
		D = h
		E = br
		F = ac
		G = n
		H = q
		I = o
		J = V
		K = bX
		L = bY
		O = bj
		P = cF
		N = 5
		goto a
	}
	dr = ou
	goto au
av:
	iZ = ow
	goto aw
az:
	i2 = i0
	i3 = bE
	goto aB
aD:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i5
	dU = i5
	dV = b4
	dW = Q
	dX = fv
	dY = a8
	dZ = fw
	d0 = bq - Q
	d1 = R
	d2 = br
	d3 = ac
	cK = bj
	eQ = gU
	goto r
aE:
	du = base.I32_wrap_i64(cG)
	if du != 0 {
		goto dF
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ds
	oA = base.B2i32(Q == 0)
	if Q == 0 {
		bI = oA
		a9 = du
		ba = dt
		bb = a8
		a4 = 0
		bc = br
		bk = bj
		bl = cG
		goto o
	}
	i7 = du
	i8 = Q
	bG = dt
	i9 = a8
	bH = 0
	cH = bj
	gV = cG
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 267
	oB = base.B2i32(o <= bG)
	if o <= bG {
		bI = oB
		a9 = i7
		ba = bG
		bb = i9
		a4 = fx
		bc = bH
		bk = cH
		bl = gV
		goto o
	}
	oC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	l = bH + oC
	X = bG + i
	ja = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	fy = ja & 255
	if 0 <= ja {
		goto dI
	}
	jb = int32(*(*int8)(unsafe.Add(a, uint32(X)+1)))
	jc = jb & 255
	if 0 <= jb {
		goto dJ
	}
	jd = int32(*(*int8)(unsafe.Add(a, uint32(X)+2)))
	if 0 <= jd {
		goto dK
	}
	aK = c + 8
	fz = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if 0 <= fz {
		goto dL
	}
	je = 255
	jf = fz & je
	jg = int32(*(*int8)(unsafe.Add(a, uint32(X)+1)))
	fA = jg & je
	if 0 <= jg {
		goto dM
	}
	jh = int32(*(*int8)(unsafe.Add(a, uint32(X)+2)))
	b6 = (jh&127 | jf<<14) & 2080895
	if 0 <= jh {
		goto dN
	}
	ji = int32(*(*int8)(unsafe.Add(a, uint32(X)+3)))
	dv = (fA<<14 | ji&127) & 2080895
	if 0 <= ji {
		goto dO
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	fB = jj | b6<<14
	jk = base.I32_extend8_s(jj)
	if 0 <= jk {
		goto dP
	}
	jl = int32(*(*int8)(unsafe.Add(a, uint32(X)+5)))
	fC = jl&255 | dv<<14
	dw = dv | b6<<7
	if 0 <= jl {
		goto dQ
	}
	jm = int32(*(*int8)(unsafe.Add(a, uint32(X)+6)))
	jn = jm&255 | fB<<14
	if 0 <= jm {
		goto dR
	}
	jp = int32(*(*int8)(unsafe.Add(a, uint32(X)+7)))
	jq = jp&255 | fC<<14
	jr = jn & 2080895
	if 0 <= jp {
		goto dS
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	js = 15
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(jq<<8&532709120|(oD|jr<<(uint(js)%32))) | base.I64_extend_i32_u(int32(uint32(jk)>>3)&js|dw<<4)<<32
	aL = 9
g:
	oE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = oE & 2147483647
	dx = aL
w:
	jt = dx + bG
	Y = i + jt
	ju = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	dy = ju & 255
	if 0 <= ju {
		goto dT
	}
	jv = int32(*(*int8)(unsafe.Add(a, uint32(Y)+1)))
	jw = jv & 255
	if 0 <= jv {
		goto dU
	}
	jy = int32(*(*int8)(unsafe.Add(a, uint32(Y)+2)))
	if 0 <= jy {
		goto dV
	}
	aM = c + 8
	fD = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if 0 <= fD {
		goto dW
	}
	jA = 255
	jB = fD & jA
	jC = int32(*(*int8)(unsafe.Add(a, uint32(Y)+1)))
	fE = jC & jA
	if 0 <= jC {
		goto dX
	}
	jD = int32(*(*int8)(unsafe.Add(a, uint32(Y)+2)))
	b7 = (jD&127 | jB<<14) & 2080895
	if 0 <= jD {
		goto dY
	}
	jE = int32(*(*int8)(unsafe.Add(a, uint32(Y)+3)))
	dz = (fE<<14 | jE&127) & 2080895
	if 0 <= jE {
		goto dZ
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	fF = jF | b7<<14
	jG = base.I32_extend8_s(jF)
	if 0 <= jG {
		goto d0
	}
	jH = int32(*(*int8)(unsafe.Add(a, uint32(Y)+5)))
	fG = jH&255 | dz<<14
	dA = dz | b7<<7
	if 0 <= jH {
		goto d1
	}
	jI = int32(*(*int8)(unsafe.Add(a, uint32(Y)+6)))
	jJ = jI&255 | fF<<14
	if 0 <= jI {
		goto d2
	}
	jL = int32(*(*int8)(unsafe.Add(a, uint32(Y)+7)))
	jM = jL&255 | fG<<14
	jN = jJ & 2080895
	if 0 <= jL {
		goto d3
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	jO = 15
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(jM<<8&532709120|(oF|jN<<(uint(jO)%32))) | base.I64_extend_i32_u(int32(uint32(jG)>>3)&jO|dA<<4)<<32
	aN = 9
h:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jP = oG & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l+4))) = jP
	dB = aN
	dC = jP
x:
	jQ = dB + jt
	Z = i + jQ
	jR = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	dD = jR & 255
	if 0 <= jR {
		goto d4
	}
	jS = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	jT = jS & 255
	if 0 <= jS {
		goto d5
	}
	jV = int32(*(*int8)(unsafe.Add(a, uint32(Z)+2)))
	if 0 <= jV {
		goto d6
	}
	aO = c + 8
	fH = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if 0 <= fH {
		goto d7
	}
	jX = 255
	jY = fH & jX
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(Z)+1)))
	fI = jZ & jX
	if 0 <= jZ {
		goto d8
	}
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+2)))
	b8 = (j0&127 | jY<<14) & 2080895
	if 0 <= j0 {
		goto d9
	}
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+3)))
	dE = (fI<<14 | j1&127) & 2080895
	if 0 <= j1 {
		goto ea
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	fJ = j2 | b8<<14
	j3 = base.I32_extend8_s(j2)
	if 0 <= j3 {
		goto eb
	}
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+5)))
	fK = j4&255 | dE<<14
	dF = dE | b8<<7
	if 0 <= j4 {
		goto ec
	}
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+6)))
	j6 = j5&255 | fJ<<14
	if 0 <= j5 {
		goto ed
	}
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+7)))
	j9 = j8&255 | fK<<14
	ka = j6 & 2080895
	if 0 <= j8 {
		goto ee
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	kb = 15
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(j9<<8&532709120|(oH|ka<<(uint(kb)%32))) | base.I64_extend_i32_u(int32(uint32(j3)>>3)&kb|dF<<4)<<32
	aP = 9
i:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kc = oI & 2147483647
	*(*int32)(unsafe.Add(a, uint32(l+8))) = kc
	dG = kc
	dH = aP
y:
	fL = jQ + dH
	if V == 0 {
		goto ef
	}
	a3 = dG
	ce = fL
	bs = dC
	cI = cH
	cJ = gV
eg:
	oR = base.B2i32(2147483392 < a3)
	if 2147483392 < a3 {
		bI = oR
		a9 = a3
		ba = ce
		bb = bs
		a4 = fx
		bc = bH
		bk = cI
		bl = cJ
		goto o
	}
	ly = base.B2i32(a3 < bs)
	if a3 < bs {
		bI = ly
		a9 = a3
		ba = ce
		bb = bs
		a4 = fx
		bc = bH
		bk = cI
		bl = cJ
		goto o
	}
	lz = bH + 56
	lA = i8 - 1
	if lA != 0 {
		i7 = a3
		i8 = lA
		bG = ce
		i9 = bs
		bH = lz
		cH = cI
		gV = cJ
		goto dH
	}
	bI = ly
	a9 = a3
	ba = ce
	bb = bs
	a4 = 0
	bc = lz
	bk = cI
	bl = cJ
	goto o
dF:
	base.MemoryFill(m, ds, int32(0), du)
	goto dG
dI:
	*(*int32)(unsafe.Add(a, uint32(l))) = fy
	dx = 1
	goto w
dJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = jc | fy<<7&16256
	dx = 2
	goto w
dK:
	*(*int32)(unsafe.Add(a, uint32(l))) = fy<<14&2080768 | jc<<7&16256 | jd
	dx = 3
	goto w
dL:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(fz) & 255
	aL = 1
	goto g
dM:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(jf<<7&16256 | fA)
	aL = 2
	goto g
dN:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(b6 | fA<<7&16256)
	aL = 3
	goto g
dO:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(dv | b6<<7)
	aL = 4
	goto g
dP:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(fB|dv<<7) | base.I64_extend_i32_u(int32(uint32(b6)>>18))<<32
	aL = 5
	goto g
dQ:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(fC|fB<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dw)>>18))<<32
	aL = 6
	goto g
dR:
	jo = 7
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(jn&-266354561|fC<<(uint(jo)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dw)>>11))<<32
	aL = jo
	goto g
dS:
	*(*int64)(unsafe.Add(a, uint32(aK))) = base.I64_extend_i32_u(jq&-266354561|jr<<7) | base.I64_extend_i32_u(int32(uint32(dw)>>4))<<32
	aL = 8
	goto g
dT:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = dy
	dB = 1
	dC = dy
	goto x
dU:
	jx = jw | dy<<7&16256
	*(*int32)(unsafe.Add(a, uint32(l+4))) = jx
	dB = 2
	dC = jx
	goto x
dV:
	jz = dy<<14&2080768 | jw<<7&16256 | jy
	*(*int32)(unsafe.Add(a, uint32(l+4))) = jz
	dB = 3
	dC = jz
	goto x
dW:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(fD) & 255
	aN = 1
	goto h
dX:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(jB<<7&16256 | fE)
	aN = 2
	goto h
dY:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(b7 | fE<<7&16256)
	aN = 3
	goto h
dZ:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(dz | b7<<7)
	aN = 4
	goto h
d0:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(fF|dz<<7) | base.I64_extend_i32_u(int32(uint32(b7)>>18))<<32
	aN = 5
	goto h
d1:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(fG|fF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dA)>>18))<<32
	aN = 6
	goto h
d2:
	jK = 7
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(jJ&-266354561|fG<<(uint(jK)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dA)>>11))<<32
	aN = jK
	goto h
d3:
	*(*int64)(unsafe.Add(a, uint32(aM))) = base.I64_extend_i32_u(jM&-266354561|jN<<7) | base.I64_extend_i32_u(int32(uint32(dA)>>4))<<32
	aN = 8
	goto h
d4:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = dD
	dG = dD
	dH = 1
	goto y
d5:
	jU = jT | dD<<7&16256
	*(*int32)(unsafe.Add(a, uint32(l+8))) = jU
	dG = jU
	dH = 2
	goto y
d6:
	jW = jV | (dD<<14&2080768 | jT<<7&16256)
	*(*int32)(unsafe.Add(a, uint32(l+8))) = jW
	dG = jW
	dH = 3
	goto y
d7:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(fH) & 255
	aP = 1
	goto i
d8:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(jY<<7&16256 | fI)
	aP = 2
	goto i
d9:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(b8 | fI<<7&16256)
	aP = 3
	goto i
ea:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(dE | b8<<7)
	aP = 4
	goto i
eb:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(fJ|dE<<7) | base.I64_extend_i32_u(int32(uint32(b8)>>18))<<32
	aP = 5
	goto i
ec:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(fK|fJ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dF)>>18))<<32
	aP = 6
	goto i
ed:
	j7 = 7
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(j6&-266354561|fK<<(uint(j7)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dF)>>11))<<32
	aP = j7
	goto i
ee:
	*(*int64)(unsafe.Add(a, uint32(aO))) = base.I64_extend_i32_u(j9&-266354561|ka<<7) | base.I64_extend_i32_u(int32(uint32(dF)>>4))<<32
	aP = 8
	goto i
ef:
	aQ = fL + i
	aR = l + 16
	fM = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if 0 <= fM {
		goto eh
	}
	kd = 255
	ke = fM & kd
	kf = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+1)))
	fN = kf & kd
	if 0 <= kf {
		goto ei
	}
	kg = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+2)))
	b9 = (kg&127 | ke<<14) & 2080895
	if 0 <= kg {
		goto ej
	}
	kh = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+3)))
	dI = (fN<<14 | kh&127) & 2080895
	if 0 <= kh {
		goto ek
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	fO = ki | b9<<14
	kj = base.I32_extend8_s(ki)
	if 0 <= kj {
		goto el
	}
	kk = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+5)))
	fP = kk&255 | dI<<14
	dJ = dI | b9<<7
	if 0 <= kk {
		goto em
	}
	kl = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+6)))
	km = kl&255 | fO<<14
	if 0 <= kl {
		goto en
	}
	ko = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+7)))
	kp = ko&255 | fP<<14
	kq = km & 2080895
	if 0 <= ko {
		goto eo
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	kr = 15
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(kp<<8&532709120|(oJ|kq<<(uint(kr)%32))) | base.I64_extend_i32_u(int32(uint32(kj)>>3)&kr|dJ<<4)<<32
	aS = 9
j:
	ks = aS + fL
	aT = i + ks
	ai = l + 24
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if 0 <= fQ {
		goto ep
	}
	kt = 255
	ku = fQ & kt
	kv = int32(*(*int8)(unsafe.Add(a, uint32(aT)+1)))
	fR = kv & kt
	if 0 <= kv {
		goto eq
	}
	kw = int32(*(*int8)(unsafe.Add(a, uint32(aT)+2)))
	ca = (kw&127 | ku<<14) & 2080895
	if 0 <= kw {
		goto er
	}
	kx = int32(*(*int8)(unsafe.Add(a, uint32(aT)+3)))
	dK = (fR<<14 | kx&127) & 2080895
	if 0 <= kx {
		goto es
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	fS = ky | ca<<14
	kz = base.I32_extend8_s(ky)
	if 0 <= kz {
		goto et
	}
	kA = int32(*(*int8)(unsafe.Add(a, uint32(aT)+5)))
	fT = kA&255 | dK<<14
	dL = dK | ca<<7
	if 0 <= kA {
		goto eu
	}
	kB = int32(*(*int8)(unsafe.Add(a, uint32(aT)+6)))
	kC = kB&255 | fS<<14
	if 0 <= kB {
		goto ev
	}
	kE = int32(*(*int8)(unsafe.Add(a, uint32(aT)+7)))
	kF = kE&255 | fT<<14
	kG = kC & 2080895
	if 0 <= kE {
		goto ew
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	kH = 15
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(kF<<8&532709120|(oK|kG<<(uint(kH)%32))) | base.I64_extend_i32_u(int32(uint32(kz)>>3)&kH|dL<<4)<<32
	aU = 9
k:
	kI = aU + ks
	aa = i + kI
	kJ = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	fU = kJ & 255
	if 0 <= kJ {
		goto ex
	}
	kK = int32(*(*int8)(unsafe.Add(a, uint32(aa)+1)))
	kL = kK & 255
	if 0 <= kK {
		goto ey
	}
	kM = int32(*(*int8)(unsafe.Add(a, uint32(aa)+2)))
	if 0 <= kM {
		goto ez
	}
	aV = c + 8
	fV = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if 0 <= fV {
		goto eA
	}
	kN = 255
	kO = fV & kN
	kP = int32(*(*int8)(unsafe.Add(a, uint32(aa)+1)))
	fW = kP & kN
	if 0 <= kP {
		goto eB
	}
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(aa)+2)))
	cb = (kQ&127 | kO<<14) & 2080895
	if 0 <= kQ {
		goto eC
	}
	kR = int32(*(*int8)(unsafe.Add(a, uint32(aa)+3)))
	dM = (fW<<14 | kR&127) & 2080895
	if 0 <= kR {
		goto eD
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	fX = kS | cb<<14
	kT = base.I32_extend8_s(kS)
	if 0 <= kT {
		goto eE
	}
	kU = int32(*(*int8)(unsafe.Add(a, uint32(aa)+5)))
	fY = kU&255 | dM<<14
	dN = dM | cb<<7
	if 0 <= kU {
		goto eF
	}
	kV = int32(*(*int8)(unsafe.Add(a, uint32(aa)+6)))
	kW = kV&255 | fX<<14
	if 0 <= kV {
		goto eG
	}
	kY = int32(*(*int8)(unsafe.Add(a, uint32(aa)+7)))
	kZ = kY&255 | fY<<14
	k0 = kW & 2080895
	if 0 <= kY {
		goto eH
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	k1 = 15
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(kZ<<8&532709120|(oL|k0<<(uint(k1)%32))) | base.I64_extend_i32_u(int32(uint32(kT)>>3)&k1|dN<<4)<<32
	aW = 9
l:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l+32))) = oM & 2147483647
	dO = aW
z:
	k2 = kI + dO
	aX = i + k2
	aY = l + 40
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if 0 <= fZ {
		goto eI
	}
	k3 = 255
	k4 = fZ & k3
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(aX)+1)))
	f0 = k5 & k3
	if 0 <= k5 {
		goto eJ
	}
	k6 = int32(*(*int8)(unsafe.Add(a, uint32(aX)+2)))
	cc = (k6&127 | k4<<14) & 2080895
	if 0 <= k6 {
		goto eK
	}
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(aX)+3)))
	dP = (f0<<14 | k7&127) & 2080895
	if 0 <= k7 {
		goto eL
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	f1 = k8 | cc<<14
	k9 = base.I32_extend8_s(k8)
	if 0 <= k9 {
		goto eM
	}
	la = int32(*(*int8)(unsafe.Add(a, uint32(aX)+5)))
	f2 = la&255 | dP<<14
	dQ = dP | cc<<7
	if 0 <= la {
		goto eN
	}
	lb = int32(*(*int8)(unsafe.Add(a, uint32(aX)+6)))
	lc = lb&255 | f1<<14
	if 0 <= lb {
		goto eO
	}
	le = int32(*(*int8)(unsafe.Add(a, uint32(aX)+7)))
	lf = le&255 | f2<<14
	lg = lc & 2080895
	if 0 <= le {
		goto eP
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	lh = 15
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(lf<<8&532709120|(oN|lg<<(uint(lh)%32))) | base.I64_extend_i32_u(int32(uint32(k9)>>3)&lh|dQ<<4)<<32
	aZ = 9
m:
	li = aZ + k2
	a0 = i + li
	a1 = l + 48
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if 0 <= f3 {
		goto eQ
	}
	lj = 255
	lk = f3 & lj
	ll = int32(*(*int8)(unsafe.Add(a, uint32(a0)+1)))
	f4 = ll & lj
	if 0 <= ll {
		goto eR
	}
	lm = int32(*(*int8)(unsafe.Add(a, uint32(a0)+2)))
	cd = (lm&127 | lk<<14) & 2080895
	if 0 <= lm {
		goto eS
	}
	ln = int32(*(*int8)(unsafe.Add(a, uint32(a0)+3)))
	dR = (f4<<14 | ln&127) & 2080895
	if 0 <= ln {
		goto eT
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	f5 = lo | cd<<14
	lp = base.I32_extend8_s(lo)
	if 0 <= lp {
		goto eU
	}
	lq = int32(*(*int8)(unsafe.Add(a, uint32(a0)+5)))
	f6 = lq&255 | dR<<14
	dS = dR | cd<<7
	if 0 <= lq {
		goto eV
	}
	lr = int32(*(*int8)(unsafe.Add(a, uint32(a0)+6)))
	ls = lr&255 | f5<<14
	if 0 <= lr {
		goto eW
	}
	lu = int32(*(*int8)(unsafe.Add(a, uint32(a0)+7)))
	lv = lu&255 | f6<<14
	lw = ls & 2080895
	if 0 <= lu {
		goto eX
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	lx = 15
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(lv<<8&532709120|(oO|lw<<(uint(lx)%32))) | base.I64_extend_i32_u(int32(uint32(lp)>>3)&lx|dS<<4)<<32
	a2 = 9
n:
	gW = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(gW) < uint64(cH) {
		goto eY
	}
	m4 = gW
eZ:
	oP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	oQ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	a3 = oQ
	ce = a2 + li
	bs = oP
	cI = m4
	cJ = gW
	goto eg
eh:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(fM) & 255
	aS = 1
	goto j
ei:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(ke<<7&16256 | fN)
	aS = 2
	goto j
ej:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(b9 | fN<<7&16256)
	aS = 3
	goto j
ek:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(dI | b9<<7)
	aS = 4
	goto j
el:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(fO|dI<<7) | base.I64_extend_i32_u(int32(uint32(b9)>>18))<<32
	aS = 5
	goto j
em:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(fP|fO<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dJ)>>18))<<32
	aS = 6
	goto j
en:
	kn = 7
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(km&-266354561|fP<<(uint(kn)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dJ)>>11))<<32
	aS = kn
	goto j
eo:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(kp&-266354561|kq<<7) | base.I64_extend_i32_u(int32(uint32(dJ)>>4))<<32
	aS = 8
	goto j
ep:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(fQ) & 255
	aU = 1
	goto k
eq:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(ku<<7&16256 | fR)
	aU = 2
	goto k
er:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(ca | fR<<7&16256)
	aU = 3
	goto k
es:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(dK | ca<<7)
	aU = 4
	goto k
et:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(fS|dK<<7) | base.I64_extend_i32_u(int32(uint32(ca)>>18))<<32
	aU = 5
	goto k
eu:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(fT|fS<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dL)>>18))<<32
	aU = 6
	goto k
ev:
	kD = 7
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(kC&-266354561|fT<<(uint(kD)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dL)>>11))<<32
	aU = kD
	goto k
ew:
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(kF&-266354561|kG<<7) | base.I64_extend_i32_u(int32(uint32(dL)>>4))<<32
	aU = 8
	goto k
ex:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = fU
	dO = 1
	goto z
ey:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = kL | fU<<7&16256
	dO = 2
	goto z
ez:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = fU<<14&2080768 | kL<<7&16256 | kM
	dO = 3
	goto z
eA:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(fV) & 255
	aW = 1
	goto l
eB:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(kO<<7&16256 | fW)
	aW = 2
	goto l
eC:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(cb | fW<<7&16256)
	aW = 3
	goto l
eD:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(dM | cb<<7)
	aW = 4
	goto l
eE:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(fX|dM<<7) | base.I64_extend_i32_u(int32(uint32(cb)>>18))<<32
	aW = 5
	goto l
eF:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(fY|fX<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dN)>>18))<<32
	aW = 6
	goto l
eG:
	kX = 7
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(kW&-266354561|fY<<(uint(kX)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dN)>>11))<<32
	aW = kX
	goto l
eH:
	*(*int64)(unsafe.Add(a, uint32(aV))) = base.I64_extend_i32_u(kZ&-266354561|k0<<7) | base.I64_extend_i32_u(int32(uint32(dN)>>4))<<32
	aW = 8
	goto l
eI:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(fZ) & 255
	aZ = 1
	goto m
eJ:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(k4<<7&16256 | f0)
	aZ = 2
	goto m
eK:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(cc | f0<<7&16256)
	aZ = 3
	goto m
eL:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(dP | cc<<7)
	aZ = 4
	goto m
eM:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(f1|dP<<7) | base.I64_extend_i32_u(int32(uint32(cc)>>18))<<32
	aZ = 5
	goto m
eN:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(f2|f1<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dQ)>>18))<<32
	aZ = 6
	goto m
eO:
	ld = 7
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(lc&-266354561|f2<<(uint(ld)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dQ)>>11))<<32
	aZ = ld
	goto m
eP:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(lf&-266354561|lg<<7) | base.I64_extend_i32_u(int32(uint32(dQ)>>4))<<32
	aZ = 8
	goto m
eQ:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(f3) & 255
	a2 = 1
	goto n
eR:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(lk<<7&16256 | f4)
	a2 = 2
	goto n
eS:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(cd | f4<<7&16256)
	a2 = 3
	goto n
eT:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(dR | cd<<7)
	a2 = 4
	goto n
eU:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(f5|dR<<7) | base.I64_extend_i32_u(int32(uint32(cd)>>18))<<32
	a2 = 5
	goto n
eV:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(f6|f5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(dS)>>18))<<32
	a2 = 6
	goto n
eW:
	lt = 7
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(ls&-266354561|f6<<(uint(lt)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(dS)>>11))<<32
	a2 = lt
	goto n
eX:
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(lv&-266354561|lw<<7) | base.I64_extend_i32_u(int32(uint32(dS)>>4))<<32
	a2 = 8
	goto n
eY:
	m4 = cH
	goto eZ
aF:
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 0
	lE = 0
	goto aG
aH:
	if ac != 0 {
		goto e0
	}
	f7 = a4
e1:
	f8 = bq - Q
	if ac == bX {
		goto e2
	}
	bJ = f7
e3:
	f9 = base.B2i32(bJ == 0)
	if bJ != 0 {
		dU = f9
		dV = a9
		dW = Q
		dX = ba
		dY = bb
		dZ = bJ
		d0 = f8
		d1 = R
		d2 = bc
		d3 = ac
		cK = bk
		eQ = bl
		goto r
	}
	dT = ac + 1
	lI = base.B2i32(uint32(dT) < uint32(j))
	if uint32(dT) < uint32(j) {
		ih = f9
		fg = a9
		fh = lI
		bD = ba
		fi = bb
		ii = bJ
		bq = f8
		fj = R
		br = bc
		ac = dT
		bj = bk
		bN = bl
		goto ai
	}
	lJ = f9
	lK = lI
	lL = bJ
	lM = f8
	lN = dT
	goto aI
e0:
	oU = *(*int32)(unsafe.Add(a, uint32(R-12)))
	if oU != 0 {
		goto e4
	}
	lF = a4
e5:
	if Q != 0 {
		goto e6
	}
	lG = lF
e7:
	f7 = lG
	goto e1
e4:
	lF = 267
	goto e5
e6:
	lG = a4
	goto e7
e2:
	oV = *(*int32)(unsafe.Add(a, uint32(R)))
	if oV != 0 {
		goto e8
	}
	lH = f7
e9:
	bJ = lH
	goto e3
e8:
	lH = 267
	goto e9
aJ:
	m6 = cK
	goto aK
aM:
	if ga != 0 {
		goto fa
	}
	lP = aj
fb:
	if a5 != 0 {
		goto fc
	}
	cg = aj
fd:
	if V == 0 {
		goto fe
	}
ff:
	oY = base.B2i32(cg == 0)
	if cg == 0 {
		mp = oY
		cl = d4
		mq = gb
		cm = cf
		cn = cg
		co = d
		cp = aj
		cq = i
		cr = a5
		cs = bd
		ct = be
		cu = bf
		cv = V
		cw = bg
		cx = bh
		cL = a6
		cM = bm
		goto bA
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(d)))
	lR = 1
	lS = lQ - lR
	*(*int32)(unsafe.Add(a, uint32(d))) = lS
	d5 = base.B2i32(lR < lQ)
	d6 = lS
	ak = cg
	goto aN
fa:
	lP = 267
	goto fb
fc:
	cg = lP
	goto fd
fe:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a6
	goto ff
aO:
	if d5 != 0 {
		mg = d5
		gh = d4
		gi = d6
		gj = cf
		gk = i
		goto br
	}
	lT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d7 = base.B2i32(lT <= 0)
	gc = lT
	goto aP
aQ:
	if d7 != 0 {
		ma = d7
		ed = gc
		ee = d6
		ef = cf
		eg = i
		goto bd
	}
	lU = d + 40
	lV = 0
	goto aR
aT:
	lY = *(*int32)(unsafe.Add(a, uint32(bK)))
	d8 = base.B2i32(lY == 0)
	bt = lY
	goto aU
aV:
	if d8 != 0 {
		cj = ch
		l4 = d8
		goto ba
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[19]))
	d9 = base.B2i32(o3 == 0)
	goto aW
aX:
	if d9 != 0 {
		ge = ch
		l2 = d9
		goto a3
	}
	o5 = *(*int32)(unsafe.Add(a, _consts[20]))
	ea = o5
	goto aY
aZ:
	m.StepsLeft = b - 1
	o7 = m.T0[ea].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		s = bK
		t = ch
		u = ea
		v = bt
		w = ak
		x = d
		y = aj
		z = ci
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		O = a6
		P = bm
		N = 6
		goto a
	}
	gd = o7
	goto a0
a1:
	pa = 18705640
	pb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = pb - gd
	pc = 18705676
	pd = *(*int32)(unsafe.Add(a, _consts[22]))
	lZ = pd - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = lZ
	l1 = lZ
	goto a2
a4:
	pf = *(*int32)(unsafe.Add(a, _consts[23]))
	eb = pf
	goto a5
a6:
	m.StepsLeft = b - 1
	m.T0[eb].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		s = bK
		t = ge
		u = eb
		v = bt
		w = ak
		x = d
		y = aj
		z = ci
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		O = a6
		P = bm
		N = 7
		goto a
	}
	goto a7
a8:
	pj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	l3 = pj
	goto a9
bb:
	l5 = bK + 12
	ec = ci + 1
	l6 = base.B2i32(ec < cj)
	if ec < cj {
		bK = l5
		ch = cj
		lW = l6
		lX = bt
		ci = ec
		goto aS
	}
	l7 = l5
	l8 = l6
	l9 = ec
	goto bc
be:
	pm = *(*int32)(unsafe.Add(a, _consts[19]))
	eh = base.B2i32(pm == 0)
	goto bf
bg:
	if eh != 0 {
		mf = eh
		gg = ee
		goto bm
	}
	po = *(*int32)(unsafe.Add(a, _consts[20]))
	ei = po
	goto bh
bi:
	m.StepsLeft = b - 1
	pq = m.T0[ei].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		s = ei
		t = ed
		u = ee
		v = ef
		w = ak
		x = d
		y = aj
		z = eg
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		O = a6
		P = bm
		N = 8
		goto a
	}
	gf = pq
	goto bj
bk:
	pt = 18705640
	mb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = mb - gf
	pu = 18705676
	pv = *(*int32)(unsafe.Add(a, _consts[22]))
	mc = pv - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = mc
	md = mc
	me = mb
	goto bl
bn:
	px = *(*int32)(unsafe.Add(a, _consts[23]))
	ej = px
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[ej].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	pz = m.G1
	if pz == 1 {
		s = ej
		t = ed
		u = gg
		v = ef
		w = ak
		x = d
		y = aj
		z = eg
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		O = a6
		P = bm
		N = 9
		goto a
	}
	goto bq
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ak
	mh = 0
	mi = base.B2i32(ak != 267)
	if ak != 267 {
		cy = mi
		bu = gh
		bv = gi
		bi = gj
		al = ak
		r = mh
		am = aj
		bw = gk
		an = a5
		ao = bd
		ap = be
		aq = bf
		ar = V
		as = bg
		at = bh
		av = a6
		aw = bm
		goto p
	}
	mj = mi
	mk = mh
	goto bt
bv:
	mn = *(*int32)(unsafe.Add(a, uint32(g)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = mo
	ck = mn
	gl = mo
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2841(m, ck, 16980132, c)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		s = ck
		t = ek
		u = el
		v = em
		w = en
		x = gl
		y = eo
		z = ep
		A = eq
		B = j
		C = er
		D = h
		E = es
		F = et
		G = n
		H = q
		I = o
		J = eu
		K = ev
		L = ew
		O = eR
		P = eS
		N = 10
		goto a
	}
	goto by
bz:
	cy = ck
	bu = ek
	bv = el
	bi = em
	al = en
	r = 0
	am = eo
	bw = ep
	an = eq
	ao = er
	ap = es
	aq = et
	ar = eu
	as = ev
	at = ew
	av = eR
	aw = eS
	goto p
bB:
	mr = 16711935
	ex = base.I32_rotr(q, int32(24))&mr | base.I32_rotr(q&mr, int32(8))
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = gm
	pG = *(*int32)(unsafe.Add(a, uint32(n)+124))
	ms = base.B2i32(pG == gm)
	if ms == gm {
		goto fg
	}
	mv = ms
fh:
	ey = ex
	ez = mv
	goto bC
fg:
	mt = *(*int32)(unsafe.Add(a, uint32(n)+120))
	mu = base.B2i32(mt == ex)
	if mt == ex {
		cy = ex
		bu = cl
		bv = mu
		bi = cm
		al = cn
		r = co
		am = cp
		bw = cq
		an = cr
		ao = cs
		ap = ct
		aq = cu
		ar = cv
		as = cw
		at = cx
		av = cL
		aw = cM
		goto p
	}
	mv = mu
	goto fh
bD:
	m.StepsLeft = b - 1
	pI = Fn2820(m, n, ey)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		s = ey
		t = cl
		u = ez
		v = cm
		w = cn
		x = co
		y = cp
		z = cq
		A = cr
		B = j
		C = cs
		D = h
		E = ct
		F = cu
		G = n
		H = q
		I = o
		J = cv
		K = cw
		L = cx
		O = cL
		P = cM
		N = 11
		goto a
	}
	eA = pI
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = eA
	cy = eA
	bu = cl
	bv = ez
	bi = cm
	al = cn
	r = co
	am = cp
	bw = cq
	an = cr
	ao = cs
	ap = ct
	aq = cu
	ar = cv
	as = cw
	at = cx
	av = cL
	aw = cM
	goto p
bG:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 7
	mw = 0
	goto bH
bI:
	pN = *(*int32)(unsafe.Add(a, _consts[19]))
	eB = base.B2i32(pN == 0)
	goto bJ
bK:
	if eB != 0 {
		mB = eB
		gE = bv
		goto bQ
	}
	pP = *(*int32)(unsafe.Add(a, _consts[20]))
	eC = pP
	goto bL
bM:
	m.StepsLeft = b - 1
	pR = m.T0[eC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		s = eC
		t = bu
		u = bv
		v = bi
		w = al
		x = r
		y = am
		z = bw
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 12
		goto a
	}
	gD = pR
	goto bN
bO:
	pU = 18705640
	mx = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = mx - gD
	pV = 18705676
	pW = *(*int32)(unsafe.Add(a, _consts[22]))
	my = pW - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = my
	mz = my
	mA = mx
	goto bP
bR:
	pY = *(*int32)(unsafe.Add(a, _consts[23]))
	eD = pY
	goto bS
bT:
	m.StepsLeft = b - 1
	m.T0[eD].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		s = eD
		t = bu
		u = gE
		v = bi
		w = al
		x = r
		y = am
		z = bw
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 13
		goto a
	}
	goto bU
bV:
	p2 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if p2 == 0 {
		goto fi
	}
	gF = 0
	if r == gF {
		bM = g
		cC = gF
		cD = c
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE - gG
	p3 = base.B2i32(gG < eE)
	if gG < eE {
		bM = g
		cC = gF
		cD = c
		goto q
	}
	mC = *(*int32)(unsafe.Add(a, uint32(r)+28))
	eF = base.B2i32(mC <= 0)
	gH = mC
	gI = p3
	gJ = eE
	goto bW
fi:
	bM = g
	cC = r
	cD = c
	goto q
bX:
	if eF != 0 {
		mS = eF
		gM = gH
		mT = gI
		gN = bi
		eL = gJ
		goto ck
	}
	mD = r + 40
	mE = 0
	goto bY
b0:
	mH = *(*int32)(unsafe.Add(a, uint32(bL)))
	eG = base.B2i32(mH == 0)
	bx = mH
	goto b1
b2:
	if eG != 0 {
		cB = cz
		mM = eG
		goto ch
	}
	p7 = *(*int32)(unsafe.Add(a, _consts[19]))
	eH = base.B2i32(p7 == 0)
	goto b3
b4:
	if eH != 0 {
		gL = cz
		mK = eH
		goto ca
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[20]))
	eI = p9
	goto b5
b6:
	m.StepsLeft = b - 1
	qb = m.T0[eI].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		s = bL
		t = cz
		u = eI
		v = bx
		w = al
		x = r
		y = am
		z = cA
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 14
		goto a
	}
	gK = qb
	goto b7
b8:
	qe = 18705640
	qf = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = qf - gK
	qg = 18705676
	qh = *(*int32)(unsafe.Add(a, _consts[22]))
	mI = qh - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = mI
	mJ = mI
	goto b9
cb:
	qj = *(*int32)(unsafe.Add(a, _consts[23]))
	eJ = qj
	goto cc
cd:
	m.StepsLeft = b - 1
	m.T0[eJ].(func(*base.Module, int32))(m, bx)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		s = bL
		t = gL
		u = eJ
		v = bx
		w = al
		x = r
		y = am
		z = cA
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 15
		goto a
	}
	goto ce
cf:
	qn = *(*int32)(unsafe.Add(a, uint32(r)+28))
	mL = qn
	goto cg
ci:
	mN = bL + 12
	eK = cA + 1
	mO = base.B2i32(eK < cB)
	if eK < cB {
		bL = mN
		cz = cB
		mF = mO
		mG = bx
		cA = eK
		goto bZ
	}
	mP = mN
	mQ = mO
	mR = eK
	goto cj
cl:
	qq = *(*int32)(unsafe.Add(a, _consts[19]))
	mU = 0
	eM = mU
	eN = base.B2i32(qq == mU)
	goto cm
cn:
	if eN != 0 {
		mX = eN
		mY = eL
		goto ct
	}
	qs = *(*int32)(unsafe.Add(a, _consts[20]))
	eO = qs
	goto co
cp:
	m.StepsLeft = b - 1
	qu = m.T0[eO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		s = eM
		t = gM
		u = eO
		v = gN
		w = al
		x = r
		y = am
		z = eL
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 16
		goto a
	}
	gO = qu
	goto cq
cr:
	qx = 18705640
	qy = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = qy - gO
	qz = 18705676
	qA = *(*int32)(unsafe.Add(a, _consts[22]))
	mV = qA - 1
	*(*int32)(unsafe.Add(a, _consts[22])) = mV
	mW = mV
	goto cs
cu:
	qC = *(*int32)(unsafe.Add(a, _consts[23]))
	gP = qC
	goto cv
cw:
	m.StepsLeft = b - 1
	m.T0[gP].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		s = eM
		t = gM
		u = gP
		v = gN
		w = al
		x = r
		y = am
		z = mY
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		O = av
		P = aw
		N = 17
		goto a
	}
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(bM)+112)) = cC
	goto cz
cA:
	mZ = 0
	qH = *(*int32)(unsafe.Add(a, uint32(eP)+44))
	if qH == mZ {
		goto fj
	}
	m0 = mZ
fk:
	m.G0 = gQ + 16
	m.StepsLeft = b
	return m0
fj:
	gR = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	qI = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = qI + 1
	m0 = gR
	goto fk
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, k2, k3, k4, k5, k6, ae, k7, k8, k9, la, lb, lc, ld, le, lf int32
	var lg, o, r, p, bu, gM, af, u, gN, s, bv, lh, li, lj, lk, ll int32
	var lm, ln, c, lo, lp, gO, cj, P, lq, gP, gQ, lr, eo, ls, ep, lt int32
	var eq, lu, er, es, lv, aZ, gR, L, ck, q, lw, lx, gS, ly, a0, gT int32
	var cl, lz, gU, et, lA, lB, lC, lD, lE, eu, lF, lG, lH, a1, gV, ev int32
	var lI, lJ, lK, lL, lM, lN, lO, ew, lP, cm, lQ, gW, ex, gX, gY, ey int32
	var ez, lR, gZ, lS, lT, eA, lU, a2, g0, lV, a3, eB, lW, lX, lY, lZ int32
	var g1, l4, g2, cn, l5, g3, g4, g5, g6, l6, l7, l8, l9, ma, mb, eC int32
	var mc, md, me, co, mf, eD, mg, cp, cq, mh, eE, mi, mj, mk, ml, mm int32
	var cr, mn, mo, mp, eF, g7, g8, mq, mr, ms, mt, mu, mv, mw, eG, mx int32
	var my, eH, g9, mz, cs, ct, eI, mA, ha, mB, mC, aC, mD, eJ, mE, mF int32
	var mG, hb, mH, mI, hc, hd, he, mJ, mK, mL, mM, mN, mO, cu, mP, mQ int32
	var mR, hf, hg, mS, eK, mT, cv, cw, mU, eL, mV, mW, mX, mY, mZ, eM int32
	var m0, m1, m2, Q, hh, hi, m3, m4, m5, m6, m7, m8, m9, eN, na, hj int32
	var aN, eO, nb, nc, nd, hk, hl, eP, ne, hm, nf, ng, eQ, nh, hn, bw int32
	var ni, nj, cx, eR, nk, nl, ho, nm, hp, eS, nn, hq, hr, hs, ht, no int32
	var np, nq, nr, ns, nt, eT, nu, nv, nw, hu, nx, eU, ny, cy, cz, nz int32
	var nA, nB, eV, nC, a4, cA, nD, nE, cB, nF, hv, nG, nH, hw, t, bx int32
	var nI, hx, N, cC, nJ, nK, hy, nL, a5, hz, cD, nM, eW, nN, nO, nP int32
	var nQ, nR, eX, nS, nT, nU, a6, hA, eY, nV, nW, nX, nY, nZ, n0, n1 int32
	var eZ, n2, cE, n3, hB, e0, hC, hD, e1, e2, n4, hE, n5, n6, e3, n7 int32
	var a7, hF, n8, a8, e4, n9, oa, ob, oc, hG, od, hH, cF, oe, hI, hJ int32
	var hK, hL, of, og, oh, oi, oj, ok, e5, ol, om, on, cG, oo, e6, op int32
	var cH, cI, oq, e7, or, os, ot, ou, ov, cJ, ow, ox, oy, e8, hM, hN int32
	var oz, oA, oB, oC, oD, oE, oF, e9, oG, oH, fa, hO, oI, cK, cL, fb int32
	var oJ, hP, oK, oL, aD, oM, fc, oN, oO, oP, hQ, oQ, oR, hR, hS, hT int32
	var oS, oT, oU, oV, oW, oX, cM, oY, oZ, o0, hU, o1, fd, o2, cN, cO int32
	var o3, fe, o4, o5, o6, o7, o8, ff, o9, pa, pb, R, hV, hW, pc, pd int32
	var pe, pf, pg, ph, pi, fg, pj, hX, aO, fh, pk, pl, pm, hY, hZ, fi int32
	var pn, h0, po, pp, fj, pq, h1, by, pr, ps, cP, fk, pt, pu, h2, pv int32
	var h3, fl, pw, h4, h5, h6, h7, px, py, pz, pA, pB, pC, fm, pD, pE int32
	var pF, h8, pG, fn, pH, cQ, cR, pI, pJ, pK, fo, pL, a9, cS, pM, pN int32
	var cT, pO, h9, pP, pQ, ia, w, bz, pR, fp, pS, pT, ib, pU, bA, fq int32
	var ic, fr, pV, pW, pX, ba, pY, pZ, p0, cU, p1, id, bb, aP, p2, bc int32
	var p3, ie, p4, p5, fs, p6, ft, bB, aQ, bd, p7, p8, p9, cV, qa, ig int32
	var cW, bC, cX, qb, ih, qc, qd, qe, qf, qg, fu, qh, qi, qj, bD, S int32
	var ii, qk, ql, qm, qn, qo, qp, qq, fv, qr, fw, qs, qt, ij, ik, qu int32
	var cY, qv, il, qw, qx, cZ, qy, bE, im, qz, in, qA, io, ip, bF, bG int32
	var qB, qC, iq, qD, ir, is, qE, it, iu, iv, qF, qG, qH, qI, qJ, qK int32
	var fx, qL, qM, qN, c0, qO, fy, qP, fz, iw, bH, bI, aw, qQ, qR, ix int32
	var qS, bJ, c1, bK, qT, qU, qV, I, qW, qX, aE, qY, qZ, q0, ag, q1 int32
	var q2, c2, q3, iy, q4, q5, q6, q7, q8, fA, q9, ra, rb, bL, fB, iz int32
	var rc, rd, re, rf, rg, rh, ri, iA, rj, bM, rk, iB, iC, rl, rm, c3 int32
	var rn, iD, ro, rp, c4, rq, rr, rs, rt, ru, rv, fC, rw, rx, ry, fD int32
	var rz, fE, rA, c5, rB, iE, iF, fF, c6, rC, fG, rD, rE, rF, rG, rH int32
	var c7, rI, rJ, rK, rL, be, aR, iG, iH, rM, rN, rO, rP, rQ, rR, rS int32
	var bN, rT, rU, iI, aa, c8, rV, iJ, rW, iK, rX, rY, fH, rZ, ah, r0 int32
	var bO, r1, r2, r3, r4, iL, r5, fI, r6, bP, r7, c9, da, r8, r9, sa int32
	var sb, sc, db, sd, iM, se, sf, iN, fJ, sg, dc, dd, de, df, sh, si int32
	var sj, sk, sl, sm, dg, sn, so, sp, iO, sq, fK, sr, fL, fM, ss, dh int32
	var st, iP, su, sv, iQ, di, bQ, bR, sw, sx, sy, T, sz, iR, sA, dj int32
	var aS, sB, sC, sD, dk, sE, iS, sF, bS, ai, sG, sH, sI, dl, sJ, sK int32
	var sL, aT, sM, sN, dm, sO, sP, sQ, ab, sR, iT, dn, aU, sS, iU, bT int32
	var sT, do, sU, iV, sV, sW, sX, sY, sZ, fN, s0, s1, s2, bU, fO, iW int32
	var s3, s4, s5, s6, s7, s8, s9, iX, ta, bV, tb, iY, iZ, tc, td, dp int32
	var te, i0, tf, tg, dq, th, ti, tj, tk, tl, tm, fP, tn, to, tp, fQ int32
	var tq, dr, tr, i1, fR, ts, tt, i2, tu, tv, i3, bW, ds, tw, tx, ty int32
	var fS, tz, y, O, ax, dt, A, B, C, D, tA, tB, du, tC, tD, tE int32
	var fT, tF, dv, tG, i4, dw, tH, i5, tI, dx, fU, tJ, fV, tK, tL, tM int32
	var tN, tO, i6, tP, tQ, fW, i7, tR, tS, tT, tU, tV, tW, tX, i8, tY int32
	var aF, i9, tZ, t0, t1, bf, dy, ja, t2, bg, jb, t3, t4, fX, fY, t5 int32
	var jc, jd, t6, t7, je, t8, jf, fZ, t9, ua, ub, uc, ud, ue, uf, jg int32
	var ug, uh, ui, bX, uj, dz, uk, jh, dA, ul, um, dB, un, ji, uo, up int32
	var dC, uq, jj, dD, ur, jk, us, ut, uu, uv, uw, dE, ux, uy, uz, uA int32
	var f0, f1, f2, jl, uB, uC, uD, uE, uF, uG, uH, f3, uI, uJ, bh, dF int32
	var dG, aV, uK, jm, uL, uM, uN, uO, f4, uP, f5, uQ, uR, jn, uS, jo int32
	var jp, uT, uU, uV, uW, uX, uY, dH, uZ, u0, u1, jq, u2, f6, u3, aj int32
	var aW, u4, u5, dI, u6, u7, u8, dJ, u9, f7, va, vb, vc, vd, ve, jr int32
	var vf, vg, E, js, vh, vi, vj, vk, vl, vm, vn, jt, vo, f8, vp, vq int32
	var ju, U, jv, vr, jw, vs, vt, vu, vv, jx, jy, vw, vx, vy, jz, vz int32
	var vA, jA, vB, vC, vD, jB, ak, vE, vF, vG, vH, vI, vJ, vK, jC, vL int32
	var vM, vN, jD, vO, J, vP, vQ, al, vR, vS, vT, dK, vU, f9, vV, vW int32
	var vX, vY, vZ, jE, v0, v1, F, jF, v2, v3, v4, v5, v6, v7, v8, jG int32
	var v9, ga, wa, wb, jH, V, jI, wc, jJ, wd, we, wf, wg, jK, jL, wh int32
	var wi, wj, jM, wk, wl, jN, wm, wn, wo, jO, am, wp, wq, wr, ws, wt int32
	var wu, wv, jP, ww, wx, wy, jQ, wz, an, wA, jR, jS, bY, bZ, wB, gb int32
	var b0, wC, jT, wD, wE, wF, gc, wG, b1, wH, wI, dL, jU, wJ, wK, wL int32
	var gd, wM, b2, wN, wO, dM, wP, jV, wQ, wR, wS, ge, wT, b3, wU, wV int32
	var wW, b4, b5, wX, wY, wZ, dN, w0, w1, w2, gf, w3, x, aG, v, bi int32
	var bj, ao, aX, W, z, w4, w5, jW, w6, b6, dO, b7, w7, w8, w9, K int32
	var xa, xb, aH, xc, xd, xe, ap, xf, xg, dP, xh, jX, xi, xj, xk, xl int32
	var xm, gg, xn, xo, xp, b8, gh, jY, xq, xr, xs, xt, xu, xv, xw, jZ int32
	var xx, b9, xy, j0, j1, xz, xA, dQ, xB, j2, xC, xD, dR, xE, xF, xG int32
	var xH, xI, xJ, gi, xK, xL, xM, gj, xN, gk, xO, dS, xP, j3, j4, gl int32
	var dT, xQ, gm, xR, xS, xT, xU, xV, dU, xW, xX, xY, xZ, bk, aY, j5 int32
	var j6, x0, x1, x2, x3, x4, x5, x6, ca, x7, x8, j7, ac, dV, x9, j8 int32
	var ya, j9, yb, yc, gn, yd, aq, ye, cb, yf, yg, yh, yi, ka, yj, gp int32
	var yk, cc, yl, dW, dX, ym, yn, yo, yp, yq, dY, yr, kb, ys, yt, kc int32
	var gq, yu, dZ, d0, d1, d2, yv, yw, yx, yy, yz, yA, d3, yB, yC, yD int32
	var kd, yE, gr, yF, gs, gt, yG, d4, yH, ke, yI, yJ, kf, d5, cd, d6 int32
	var yK, yL, yM, ad, yN, kg, yO, kh, yP, ce, bl, bm, d7, yQ, yR, yS int32
	var ay, yT, yU, yV, d8, yW, yX, yY, bn, yZ, y0, y1, X, d9, y2, y3 int32
	var y4, bo, y5, ea, y6, ki, cf, y7, eb, y8, kj, y9, za, zb, zc, zd int32
	var gu, ze, zf, zg, cg, gv, kk, zh, zi, zj, zk, zl, zm, zn, kl, zo int32
	var ch, zp, km, kn, zq, zr, ec, zs, ko, zt, zu, ed, zv, zw, zx, zy int32
	var zz, zA, gw, zB, zC, zD, gx, zE, ee, zF, kp, gy, zG, ef, zH, kq int32
	var zI, zJ, kr, gz, eg, gA, zK, zL, zM, ks, az, ci, bp, eh, aI, aJ int32
	var aK, aL, aA, zN, kt, zO, gB, zP, zQ, zR, zS, zT, ku, zU, zV, G int32
	var kv, zW, zX, zY, zZ, z0, z1, z2, kw, z3, gC, z4, z5, kx, Y, ky int32
	var z6, kz, z7, z8, z9, Aa, kA, kB, Ab, Ac, Ad, kC, Ae, Af, kD, Ag int32
	var Ah, Ai, kE, ar, Aj, Ak, Al, Am, An, Ao, Ap, kF, Aq, Ar, As, kG int32
	var At, gD, Au, gE, Av, Aw, Ax, Ay, Az, kH, AA, AB, H, kI, AC, AD int32
	var AE, AF, AG, AH, AI, kJ, AJ, gF, AK, AL, kK, Z, kL, AM, kM, AN int32
	var AO, AP, AQ, kN, kO, AR, AS, AT, kP, AU, AV, kQ, AW, AX, AY, kR int32
	var as, AZ, A0, A1, A2, A3, A4, A5, kS, A6, A7, A8, kT, A9, kU, bq int32
	var at, Ba, kV, br, Bb, au, gG, Bc, kW, Bd, Be, Bf, gH, Bg, bs, Bh int32
	var Bi, ei, kX, Bj, Bk, Bl, gI, Bm, bt, Bn, Bo, ej, Bp, kY, Bq, Br int32
	var Bs, gJ, Bt, ek, Bu, Bv, Bw, el, em, Bx, By, Bz, en, BA, BB, BC int32
	var kZ, aB, BD, d, e, f, g, h, i, j, k, l, n, BE, BF, BG int32
	var BH, BI, BJ, av, BK, BL, BM int32
	var BN, k0, BO, gK, BP, k1, BQ, gL, BR, BS, BT float64
	aM = 0
	k2 = m.G1
	if k2 == 2 {
		goto aW
	}
	o = l0
	r = l1
	p = l2
	bu = l3
	gM = aM
	af = aM
	u = aM
	gN = aM
	s = aM
	bv = aM
aX:
	lh = m.G1
	if lh == 2 {
		goto aY
	}
	c = aM
aZ:
	lo = m.G1
	if lo == 0 {
		goto a0
	}
	cj = gM
	P = gN
a1:
	lq = m.G1
	if lq == 0 {
		goto a2
	}
	L = bu
	ck = cj
	q = bv
a3:
	lw = m.G1
	if lw == 0 {
		goto a4
	}
	cl = ck
a5:
	lz = m.G1
	gU = 0
	if base.B2i32(lz == gU)|base.B2i32(c == gU) != 0 {
		goto a6
	}
	eD = L
a7:
	mg = m.G1
	if mg == 0 {
		t = eD
		bx = cl
		goto j
	}
	cp = eD
	cq = cl
a8:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(c == 1) != 0 {
		goto a9
	}
	eK = cp
ba:
	mT = m.G1
	if mT == 0 {
		t = eK
		bx = cq
		goto j
	}
	cv = eK
	cw = cq
bb:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(c == 2) != 0 {
		goto bc
	}
	eU = cv
bd:
	ny = m.G1
	if ny == 0 {
		t = eU
		bx = cw
		goto j
	}
	cy = eU
	cz = cw
be:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(c == 3) != 0 {
		goto bf
	}
	eV = cy
bg:
	nC = m.G1
	if nC == 0 {
		t = eV
		bx = cz
		goto j
	}
	a4 = eV
	cA = cz
A:
	nD = m.G1
	if nD == 0 {
		goto bh
	}
	cB = cA
bi:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(c == 4) != 0 {
		goto bj
	}
	hw = a4
bk:
	t = hw
	bx = cB
j:
	nI = m.G1
	if nI == 0 {
		goto bl
	}
	N = bx
	cC = af
bm:
	nJ = m.G1
	if nJ == 0 {
		goto bn
	}
	cD = cC
bo:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(c == 5) != 0 {
		goto bp
	}
	e6 = N
bq:
	op = m.G1
	if op == 0 {
		w = e6
		bz = cD
		goto k
	}
	cH = e6
	cI = cD
br:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(c == 6) != 0 {
		goto bs
	}
	fd = cH
bt:
	o2 = m.G1
	if o2 == 0 {
		w = fd
		bz = cI
		goto k
	}
	cN = fd
	cO = cI
bu:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(c == 7) != 0 {
		goto bv
	}
	fn = cN
bw:
	pH = m.G1
	if pH == 0 {
		w = fn
		bz = cO
		goto k
	}
	cQ = fn
	cR = cO
bx:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(c == 8) != 0 {
		goto by
	}
	fo = cQ
bz:
	pL = m.G1
	if pL == 0 {
		w = fo
		bz = cR
		goto k
	}
	a9 = fo
	cS = cR
B:
	pM = m.G1
	if pM == 0 {
		goto bA
	}
	cT = cS
bB:
	pO = m.G1
	if base.B2i32(pO == 0)|base.B2i32(c == 9) != 0 {
		goto bC
	}
	ia = a9
bD:
	w = ia
	bz = cT
k:
	pR = m.G1
	if pR != 0 {
		goto bE
	}
	fp = t & 1
bF:
	pS = m.G1
	if pS == 0 {
		goto bG
	}
	fr = fp
bH:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(c == 10) != 0 {
		goto bI
	}
	ba = fr
bJ:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(c == 11) != 0 {
		goto bK
	}
	cU = t
bL:
	p1 = m.G1
	if p1 == 0 {
		goto bM
	}
	bb = cU
	aP = ba
C:
	p2 = m.G1
	if p2 == 0 {
		goto bN
	}
	bc = w
bO:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(c == 12) != 0 {
		goto bP
	}
	fs = bb
bQ:
	p6 = m.G1
	if p6 == 0 {
		goto bR
	}
	bB = fs
	aQ = bc
	bd = aP
T:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(c == 13) != 0 {
		goto bS
	}
	cV = bB
bT:
	qa = m.G1
	if qa == 0 {
		goto bU
	}
	cW = cV
	bC = aQ
	cX = bd
bV:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(c == 14) != 0 {
		goto bW
	}
	fy = cW
bX:
	qP = m.G1
	if qP == 0 {
		goto bY
	}
	iw = fy
bZ:
	bH = iw
	bI = bC
	aw = cX
l:
	qQ = m.G1
	if qQ == 0 {
		goto b0
	}
	bJ = r
	c1 = bH
	bK = bI
b1:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(c == 15) != 0 {
		goto b2
	}
	I = c1
b3:
	qW = m.G1
	if qW == 0 {
		goto b4
	}
	aE = u
b5:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(c == 16) != 0 {
		goto b6
	}
	ag = bJ
b7:
	q1 = m.G1
	if q1 == 0 {
		goto b8
	}
	c2 = bK
b9:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(c == 17) != 0 {
		goto ca
	}
	fE = c2
cb:
	rA = m.G1
	if rA != 0 {
		goto cc
	}
	c5 = base.B2i32(fE == 0)
cd:
	rB = m.G1
	if rB == 0 {
		goto ce
	}
	fF = c5
	c6 = aw
cf:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(c == 18) != 0 {
		goto cg
	}
	fK = fF
ch:
	sr = m.G1
	if sr == 0 {
		di = ag
		bQ = fK
		bR = c6
		goto U
	}
	fL = fK
	fM = c6
ci:
	ss = m.G1
	if ss == 0 {
		goto cj
	}
	dh = ag
ck:
	st = m.G1
	if base.B2i32(st == 0)|base.B2i32(c == 19) != 0 {
		goto cl
	}
	iQ = fL
cm:
	di = dh
	bQ = iQ
	bR = fM
U:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(c == 20) != 0 {
		goto cn
	}
	T = bQ
co:
	sz = m.G1
	if sz == 0 {
		goto cp
	}
	dj = di
	aS = aE
cq:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(c == 21) != 0 {
		goto cr
	}
	dk = dj
cs:
	sE = m.G1
	if sE == 0 {
		goto ct
	}
	bS = bR
	ai = s
cu:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(c == 22) != 0 {
		goto cv
	}
	dl = dk
cw:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(c == 23) != 0 {
		goto cx
	}
	aT = dl
cy:
	sM = m.G1
	if sM == 0 {
		goto cz
	}
	dm = bS
cA:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(c == 24) != 0 {
		goto cB
	}
	ab = I
cC:
	sR = m.G1
	if sR == 0 {
		goto cD
	}
	dn = dm
	aU = aS
cE:
	sS = m.G1
	if sS == 0 {
		goto cF
	}
	do = dn
cG:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(c == 25) != 0 {
		goto cH
	}
	dr = do
cI:
	tr = m.G1
	if dr != 0 {
		goto cJ
	}
	i1 = 1
cK:
	if i1 == 0 {
		bW = ab
		ds = dr
		goto cL
	}
	fR = dr
cM:
	ts = m.G1
	if ts == 0 {
		goto cN
	}
cO:
	tt = m.G1
	if base.B2i32(tt == 0)|base.B2i32(c == 26) != 0 {
		goto cP
	}
	i3 = ab
cQ:
	bW = i3
	ds = fR
cL:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(c == 27) != 0 {
		goto cR
	}
	fS = p
cS:
	tz = m.G1
	if tz == 0 {
		az = o
		ci = aT
		bp = fS
		eh = bW
		aI = T
		aJ = ds
		aK = aU
		aL = ai
		aA = q
		goto cT
	}
	y = aT
	O = fS
	ax = bW
	dt = T
	A = ds
	B = aU
	C = ai
	D = q
D:
	tA = m.G1
	if tA == 0 {
		goto cU
	}
	du = dt
cV:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(c == 28) != 0 {
		goto cW
	}
	fT = du
cX:
	tF = m.G1
	if tF != 0 {
		goto cY
	}
	dv = base.B2i32(fT == 0)
cZ:
	tG = m.G1
	if tG == 0 {
		goto c0
	}
	dw = dv
c1:
	tH = m.G1
	if tH == 0 {
		goto c2
	}
	fU = dw
c3:
	tJ = m.G1
	if base.B2i32(tJ == 0)|base.B2i32(c == 29) != 0 {
		goto c4
	}
	dz = fU
c5:
	uk = m.G1
	if uk == 0 {
		goto c6
	}
	dA = dz
E:
	ul = m.G1
	if ul == 0 {
		goto c7
	}
	dB = dA
c8:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(c == 30) != 0 {
		goto c9
	}
	dC = dB
da:
	uq = m.G1
	if dC != 0 {
		goto db
	}
	jj = 1
dc:
	if jj == 0 {
		aj = y
		aW = dC
		goto m
	}
	dD = dC
V:
	ur = m.G1
	if base.B2i32(ur == 0)|base.B2i32(c == 31) != 0 {
		goto dd
	}
	f6 = y
de:
	u3 = m.G1
	if u3 == 0 {
		aB = f6
		goto f
	}
	aj = f6
	aW = dD
m:
	u4 = m.G1
	if u4 == 0 {
		goto df
	}
	dI = ax
dg:
	u6 = m.G1
	if base.B2i32(u6 == 0)|base.B2i32(c == 32) != 0 {
		goto dh
	}
	dJ = dI
di:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(c == 33) != 0 {
		goto dj
	}
	J = dJ
dk:
	vP = m.G1
	if vP == 0 {
		goto dl
	}
	al = aW
dm:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(c == 34) != 0 {
		goto dn
	}
	dK = aj
do:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(c == 35) != 0 {
		goto dp
	}
	an = O
dq:
	wA = m.G1
	if wA == 0 {
		goto dr
	}
	gb = o
	b0 = dK
ds:
	wC = m.G1
	if J != 0 {
		goto dt
	}
	jT = 1
du:
	if jT != 0 {
		goto dv
	}
	b1 = b0
dw:
	wH = m.G1
	wI = m.G1
	if wI != 0 {
		goto dx
	}
	dL = base.B2i32(J&3 == 0)
dy:
	if dL != 0 {
		goto dz
	}
	jU = 1
dA:
	if jU != 0 {
		goto dB
	}
	b2 = b1
dC:
	wN = m.G1
	if wN == 0 {
		goto dD
	}
	dM = dL
dE:
	wP = m.G1
	if dM != 0 {
		goto dF
	}
	jV = 1
dG:
	if jV != 0 {
		goto dH
	}
	b3 = b2
dI:
	wU = m.G1
	if wU == 0 {
		goto dJ
	}
	b4 = dM
	b5 = J
dK:
	wX = m.G1
	if base.B2i32(wX == 0)|base.B2i32(c == 39) != 0 {
		goto dL
	}
	dN = an
dM:
	w0 = m.G1
	if base.B2i32(w0 == 0)|base.B2i32(c == 40) != 0 {
		goto dN
	}
	gf = b3
dO:
	w3 = m.G1
	if w3 == 0 {
		aB = gf
		goto f
	}
	x = b4
	aG = gf
	v = dN
	bi = b5
	bj = al
	ao = A
	aX = B
	W = C
	z = D
g:
	w4 = m.G1
	if w4 == 0 {
		goto dP
	}
	b6 = aG
	dO = bi
	b7 = bj
dQ:
	w7 = m.G1
	if base.B2i32(w7 == 0)|base.B2i32(c == 41) != 0 {
		goto dR
	}
	K = dO
dS:
	xa = m.G1
	if xa == 0 {
		goto dT
	}
	aH = aX
dU:
	xc = m.G1
	if base.B2i32(xc == 0)|base.B2i32(c == 42) != 0 {
		goto dV
	}
	ap = b6
dW:
	xf = m.G1
	if xf == 0 {
		goto dX
	}
	dP = b7
dY:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(c == 43) != 0 {
		goto dZ
	}
	gk = dP
d0:
	xO = m.G1
	if xO != 0 {
		goto d1
	}
	dS = base.B2i32(gk == 0)
d2:
	xP = m.G1
	if xP == 0 {
		goto d3
	}
	gl = dS
	dT = ao
d4:
	xQ = m.G1
	if base.B2i32(xQ == 0)|base.B2i32(c == 44) != 0 {
		goto d5
	}
	gr = gl
d6:
	yF = m.G1
	if yF == 0 {
		d5 = ap
		cd = gr
		d6 = dT
		goto W
	}
	gs = gr
	gt = dT
d7:
	yG = m.G1
	if yG == 0 {
		goto d8
	}
	d4 = ap
d9:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(c == 45) != 0 {
		goto ea
	}
	kf = gs
eb:
	d5 = d4
	cd = kf
	d6 = gt
W:
	yK = m.G1
	if base.B2i32(yK == 0)|base.B2i32(c == 46) != 0 {
		goto ec
	}
	ad = aH
ed:
	yN = m.G1
	if yN == 0 {
		goto ee
	}
	ce = d5
	bl = cd
	bm = d6
	d7 = W
ef:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(c == 47) != 0 {
		goto eg
	}
	ay = d7
eh:
	yT = m.G1
	if base.B2i32(yT == 0)|base.B2i32(c == 48) != 0 {
		goto ei
	}
	d8 = ce
ej:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(c == 49) != 0 {
		goto ek
	}
	bn = d8
el:
	yZ = m.G1
	if yZ == 0 {
		goto em
	}
	X = bl
	d9 = bm
en:
	y2 = m.G1
	if base.B2i32(y2 == 0)|base.B2i32(c == 50) != 0 {
		goto eo
	}
	bo = K
ep:
	y5 = m.G1
	if y5 != 0 {
		goto eq
	}
	ea = base.B2i32(bo != 1)
er:
	y6 = m.G1
	if y6 == 0 {
		goto es
	}
	eb = ea
et:
	y8 = m.G1
	if base.B2i32(y8 == 0)|base.B2i32(c == 51) != 0 {
		goto eu
	}
	ee = eb
ev:
	zF = m.G1
	if ee != 0 {
		goto ew
	}
	kp = 1
ex:
	if kp == 0 {
		gz = bo
		eg = X
		gA = ee
		goto ey
	}
	gy = ee
ez:
	zG = m.G1
	if zG == 0 {
		goto eA
	}
	ef = bo
eB:
	zH = m.G1
	if base.B2i32(zH == 0)|base.B2i32(c == 52) != 0 {
		goto eC
	}
	kr = X
eD:
	gz = ef
	eg = kr
	gA = gy
ey:
	zK = m.G1
	if base.B2i32(zK == 0)|base.B2i32(c == 53) != 0 {
		goto eE
	}
	ks = v
eF:
	az = x
	ci = bn
	bp = ks
	eh = gz
	aI = eg
	aJ = gA
	aK = ad
	aL = ay
	aA = z
cT:
	zN = m.G1
	kt = 0
	if aA&base.B2i32(zN == kt) == kt {
		goto eG
	}
	bq = ci
	at = bp
eH:
	Ba = m.G1
	if Ba == 0 {
		goto eI
	}
	au = az
	gG = eh
eJ:
	Bc = m.G1
	if bq != 0 {
		goto eK
	}
	kW = 1
eL:
	if kW != 0 {
		goto eM
	}
	bs = bq
eN:
	Bh = m.G1
	Bi = m.G1
	if Bi != 0 {
		goto eO
	}
	ei = base.B2i32(bs&3 == 0)
eP:
	if ei != 0 {
		goto eQ
	}
	kX = 1
eR:
	if kX != 0 {
		goto eS
	}
	bt = bs
eT:
	Bn = m.G1
	if Bn == 0 {
		goto eU
	}
	ej = ei
eV:
	Bp = m.G1
	if ej != 0 {
		goto eW
	}
	kY = 1
eX:
	if kY != 0 {
		goto eY
	}
	ek = bt
eZ:
	Bu = m.G1
	if Bu == 0 {
		goto e0
	}
	el = ek
	em = ej
e1:
	Bx = m.G1
	if base.B2i32(Bx == 0)|base.B2i32(c == 59) != 0 {
		goto e2
	}
	en = el
e3:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(c == 60) != 0 {
		goto e4
	}
	kZ = en
e5:
	aB = kZ
f:
	BD = m.G1
	if BD == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 40
	k6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	k8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	la = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	lc = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ld = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	le = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	lf = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	lg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o = k7
	r = lg
	p = k8
	bu = k9
	gM = la
	af = lb
	u = lc
	gN = ld
	s = le
	bv = lf
	goto aX
a:
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BF))) = n
	BG = m.G2
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BG))) = BI + 4
	BJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(av)+36)) = l
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 40
	m.StepsLeft = b
	return 0
aY:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	c = ln
	goto aZ
a0:
	lp = m.G0
	gO = lp - 80
	m.G0 = gO
	cj = base.B2i32(r == 0)
	P = gO
	goto a1
a2:
	if cj != 0 {
		y = r
		O = p
		ax = bu
		dt = cj
		A = af
		B = u
		C = s
		D = bv
		goto D
	}
	gP = r & 3
	if gP != 0 {
		y = r
		O = p
		ax = bu
		dt = gP
		A = af
		B = u
		C = s
		D = bv
		goto D
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	lr = base.B2i32(gQ&31 != 14)
	if gQ&31 != 14 {
		y = r
		O = p
		ax = bu
		dt = lr
		A = af
		B = u
		C = s
		D = bv
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if eo == 0 {
		goto F
	}
	if eo&3 != 0 {
		goto F
	}
	ls = *(*int32)(unsafe.Add(a, uint32(eo)))
	if ls&31 != 4 {
		goto F
	}
	aZ = 1
h:
	gR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	L = gR
	ck = gR & 1
	q = aZ
	goto a3
F:
	ep = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ep == 0 {
		goto X
	}
	if ep&3 != 0 {
		goto X
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ep)))
	if lt&31 == 4 {
		aZ = 1
		goto h
	}
X:
	eq = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if eq == 0 {
		goto Y
	}
	if eq&3 != 0 {
		goto Y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(eq)))
	if lu&31 == 4 {
		aZ = 1
		goto h
	}
Y:
	er = 0
	es = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if es == er {
		aZ = er
		goto h
	}
	if es&3 != 0 {
		aZ = er
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(es)))
	aZ = base.B2i32(lv&31 == 4)
	goto h
a4:
	if ck != 0 {
		gT = ck
		goto e7
	}
	lx = base.B2i32(L == 0)
	if L == 0 {
		a4 = L
		cA = lx
		goto A
	}
	gS = L & 2
	if gS != 0 {
		a4 = L
		cA = gS
		goto A
	}
	ly = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = ly&31 - 4
	switch a0 {
	case 0:
		cp = L
		cq = a0
		goto a8
	default:
		a4 = L
		cA = a0
		goto A
	case 6:
		gT = a0
	case 10:
		cy = L
		cz = a0
		goto be
	case 11:
		cv = L
		cw = a0
		goto bb
	}
e7:
	cl = gT
	goto a5
a6:
	et = 0
	lA = m.G1
	if lA == 2 {
		goto e8
	}
	a1 = L
	gV = et
	ev = et
e9:
	lI = m.G1
	if lI == 2 {
		goto fa
	}
	ew = et
fb:
	lP = m.G1
	if lP != 0 {
		goto fc
	}
	cm = base.B2i32(a1&1 == 0)
fd:
	lQ = m.G1
	if lQ == 0 {
		goto fe
	}
	ey = a1
	ez = cm
ff:
	lR = m.G1
	gZ = 0
	if base.B2i32(lR == gZ)|base.B2i32(ew == gZ) != 0 {
		goto fg
	}
	eA = ey
fh:
	lU = m.G1
	if lU == 0 {
		goto fi
	}
	a2 = eA
	g0 = ez
fj:
	lV = m.G1
	if lV == 0 {
		goto fk
	}
	a3 = g0
	eB = ev
fl:
	lW = m.G1
	if lW == 0 {
		goto fm
	}
fn:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(ew == 1) != 0 {
		goto fo
	}
	g2 = a3
fp:
	cn = g2
G:
	l5 = m.G1
	if l5 == 0 {
		goto fq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mf = m.G1
	if mf == 1 {
		d = o
		e = r
		f = p
		g = L
		h = cl
		i = af
		j = u
		k = s
		l = q
		n = 0
		goto a
	}
	eD = co
	goto a7
e8:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 12
	lE = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(eu)))
	lG = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	a1 = lF
	gV = lH
	ev = lG
	goto e9
Z:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = g6
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = g3
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = g5
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 12
	co = 0
	goto n
fa:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	ew = lO
	goto fb
fc:
	cm = gV
	goto fd
fe:
	if cm != 0 {
		a2 = a1
		g0 = cm
		goto fj
	}
	gW = a1 >> 31
	ex = a1>>1 ^ gW - gW
	gX = base.B2i32(1073741823 < uint32(ex))
	if gX != 0 {
		ey = ex
		ez = gX
		goto ff
	}
	gY = 1
	co = ex<<(uint(gY)%32) | gY
	goto n
fg:
	m.StepsLeft = b - 1
	lS = Fn3238(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		g3 = ey
		g4 = ez
		g5 = ev
		g6 = 0
		goto Z
	}
	eA = lS
	goto fh
fi:
	co = eA
	goto n
fk:
	a3 = 2
	eB = base.B2i32(a2 == 0)
	goto fl
fm:
	if eB != 0 {
		cn = a3
		goto G
	}
	if a2&2 != 0 {
		cn = a3
		goto G
	}
	lX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if lX&31 != 10 {
		cn = a3
		goto G
	}
	goto fn
fo:
	m.StepsLeft = b - 1
	lZ = Fn3308(m, a2)
	a = m.M
	b = m.StepsLeft
	g1 = 1
	l4 = m.G1
	if l4 == g1 {
		g3 = a2
		g4 = a3
		g5 = eB
		g6 = g1
		goto Z
	}
	g2 = lZ
	goto fp
fq:
	co = cn
	goto n
a9:
	eE = 0
	mi = m.G1
	if mi == 2 {
		goto fr
	}
	eF = cp
	g7 = eE
	g8 = eE
	k0 = float64(0)
fs:
	mq = m.G1
	if mq == 2 {
		goto ft
	}
	eG = eE
fu:
	mx = m.G1
	if mx == 0 {
		goto fv
	}
	cs = eF
	ct = g7
	eI = g8
	gK = k0
fw:
	mA = m.G1
	ha = 0
	if base.B2i32(mA == ha)|base.B2i32(eG == ha) != 0 {
		goto fx
	}
	aC = cs
fy:
	mD = m.G1
	if mD == 0 {
		goto fz
	}
	eJ = ct
fA:
	mE = m.G1
	if mE == 0 {
		goto fB
	}
fC:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(eG == 1) != 0 {
		goto fD
	}
o:
	mI = m.G1
	if mI == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hg = 1
	mS = m.G1
	if mS == hg {
		d = o
		e = r
		f = p
		g = cp
		h = cq
		i = af
		j = u
		k = s
		l = q
		n = hg
		goto a
	}
	eK = hf
	goto ba
fr:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 20
	mm = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(cr)))
	BN = *(*float64)(unsafe.Add(a, uint32(cr)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eF = mn
	g7 = mp
	g8 = mo
	k0 = BN
	goto fs
ab:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = he
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = hc
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = eI
	*(*float64)(unsafe.Add(a, uint32(cu)+12)) = gK
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 20
	hf = 0
	goto aa
ft:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	eG = mw
	goto fu
fv:
	my = m.G0
	eH = my - 16
	m.G0 = eH
	BO = *(*float64)(unsafe.Add(a, uint32(eF+12)))
	g9 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = g9
	mz = *(*int32)(unsafe.Add(a, _consts[24]))
	cs = g9
	ct = mz
	eI = eH
	gK = BO
	goto fw
fx:
	m.StepsLeft = b - 1
	mB = Fn4431(m, cs, ct, 4, 20)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		hc = cs
		hd = ct
		he = 0
		goto ab
	}
	aC = mB
	goto fy
fz:
	*(*float64)(unsafe.Add(a, uint32(aC+12))) = base.F64_abs(gK)
	eJ = base.B2i32(aC == 0)
	goto fA
fB:
	if eJ != 0 {
		goto o
	}
	if aC&3 != 0 {
		goto o
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if mF&8 != 0 {
		goto o
	}
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn8400(m, aC)
	a = m.M
	b = m.StepsLeft
	hb = 1
	mH = m.G1
	if mH == hb {
		hc = aC
		hd = eJ
		he = hb
		goto ab
	}
	goto o
fE:
	m.G0 = eI + 16
	hf = aC
	goto aa
bc:
	eL = 0
	mV = m.G1
	if mV == 2 {
		goto fF
	}
	Q = cv
	hh = eL
	hi = eL
fG:
	m3 = m.G1
	if m3 == 2 {
		goto fH
	}
	eN = eL
fI:
	na = m.G1
	if na == 0 {
		goto fJ
	}
	aN = hh
	eO = hi
fK:
	nb = m.G1
	if nb == 0 {
		goto fL
	}
	eP = eO
fM:
	ne = m.G1
	hm = 0
	if base.B2i32(ne == hm)|base.B2i32(eN == hm) != 0 {
		goto fN
	}
	eQ = eP
fO:
	nh = m.G1
	if nh == 0 {
		goto fP
	}
	cx = Q
	eR = aN
fQ:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(eN == 1) != 0 {
		goto fR
	}
	hp = cx
fS:
	eS = hp
ac:
	nn = m.G1
	if nn == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	nx = m.G1
	if nx == 1 {
		d = o
		e = r
		f = p
		g = cv
		h = cw
		i = af
		j = u
		k = s
		l = q
		n = 2
		goto a
	}
	eU = hu
	goto bd
fF:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 12
	mZ = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	m1 = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	Q = m0
	hh = m1
	hi = m2
	goto fG
ae:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = ht
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = hq
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = hr
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = hs
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 12
	hu = 0
	goto ad
fH:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	eN = m9
	goto fI
fJ:
	hj = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aN = hj
	eO = base.B2i32(hj&1 == 0)
	goto fK
fL:
	if eO == 0 {
		goto fU
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	hk = nd & 32
	if hk != 0 {
		eS = Q
		goto ac
	}
	hl = hk
fV:
	eP = hl
	goto fM
fU:
	nc = base.B2i32(aN < 0)
	if aN < 0 {
		hl = nc
		goto fV
	}
	eS = Q
	goto ac
fN:
	m.StepsLeft = b - 1
	nf = Fn5933(m, aN)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		hq = Q
		hr = aN
		hs = eP
		ht = 0
		goto ae
	}
	eQ = nf
	goto fO
fP:
	if Q == 0 {
		goto af
	}
	if Q&3 != 0 {
		goto af
	}
	bw = Q + 4
p:
	ni = *(*int32)(unsafe.Add(a, uint32(bw)))
	nj = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	cx = nj
	eR = ni
	goto fQ
af:
	switch Q {
	case 0:
		bw = 18731348
		goto p
	default:
	case 2:
		goto fW
	case 6:
		goto fX
	}
	if Q&1 != 0 {
		goto fY
	}
	hn = 18732892
fZ:
	bw = hn
	goto p
fX:
	bw = 18731344
	goto p
fW:
	bw = 18731340
	goto p
fY:
	hn = 18731276
	goto fZ
fR:
	m.StepsLeft = b - 1
	nl = Fn6841(m, eR, eQ, cx)
	a = m.M
	b = m.StepsLeft
	ho = 1
	nm = m.G1
	if nm == ho {
		hq = cx
		hr = eR
		hs = eQ
		ht = ho
		goto ae
	}
	hp = nl
	goto fS
fT:
	hu = eS
	goto ad
bf:
	m.StepsLeft = b - 1
	nA = Fn3477(m, cy)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		d = o
		e = r
		f = p
		g = cy
		h = cz
		i = af
		j = u
		k = s
		l = q
		n = 3
		goto a
	}
	eV = nA
	goto bg
bh:
	nE = *(*int32)(unsafe.Add(a, _consts[25]))
	cB = nE
	goto bi
bj:
	hv = 0
	m.StepsLeft = b - 1
	nG = Fn8594(m, a4, cB, hv, hv)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		d = o
		e = r
		f = p
		g = a4
		h = cB
		i = af
		j = u
		k = s
		l = q
		n = 4
		goto a
	}
	hw = nG
	goto bk
bl:
	hx = *(*int32)(unsafe.Add(a, uint32(r+16)))
	N = hx
	cC = hx & 1
	goto bm
bn:
	if cC != 0 {
		hz = cC
		goto f0
	}
	nK = base.B2i32(N == 0)
	if N == 0 {
		a9 = N
		cS = nK
		goto B
	}
	hy = N & 2
	if hy != 0 {
		a9 = N
		cS = hy
		goto B
	}
	nL = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = nL&31 - 4
	switch a5 {
	case 0:
		cH = N
		cI = a5
		goto br
	default:
		a9 = N
		cS = a5
		goto B
	case 6:
		hz = a5
	case 10:
		cQ = N
		cR = a5
		goto bx
	case 11:
		cN = N
		cO = a5
		goto bu
	}
f0:
	cD = hz
	goto bo
bp:
	eW = 0
	nN = m.G1
	if nN == 2 {
		goto f1
	}
	a6 = N
	hA = eW
	eY = eW
f2:
	nV = m.G1
	if nV == 2 {
		goto f3
	}
	eZ = eW
f4:
	n2 = m.G1
	if n2 != 0 {
		goto f5
	}
	cE = base.B2i32(a6&1 == 0)
f6:
	n3 = m.G1
	if n3 == 0 {
		goto f7
	}
	e1 = a6
	e2 = cE
f8:
	n4 = m.G1
	hE = 0
	if base.B2i32(n4 == hE)|base.B2i32(eZ == hE) != 0 {
		goto f9
	}
	e3 = e1
ga:
	n7 = m.G1
	if n7 == 0 {
		goto gb
	}
	a7 = e3
	hF = e2
gc:
	n8 = m.G1
	if n8 == 0 {
		goto gd
	}
	a8 = hF
	e4 = eY
ge:
	n9 = m.G1
	if n9 == 0 {
		goto gf
	}
gg:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(eZ == 1) != 0 {
		goto gh
	}
	hH = a8
gi:
	cF = hH
H:
	oe = m.G1
	if oe == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	oo = m.G1
	if oo == 1 {
		d = o
		e = r
		f = p
		g = t
		h = N
		i = cD
		j = u
		k = s
		l = q
		n = 5
		goto a
	}
	e6 = cG
	goto bq
f1:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 12
	nR = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(eX)))
	nT = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	a6 = nS
	hA = nU
	eY = nT
	goto f2
ag:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hL
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = hI
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = hK
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 12
	cG = 0
	goto q
f3:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	eZ = n1
	goto f4
f5:
	cE = hA
	goto f6
f7:
	if cE != 0 {
		a7 = a6
		hF = cE
		goto gc
	}
	hB = a6 >> 31
	e0 = a6>>1 ^ hB - hB
	hC = base.B2i32(1073741823 < uint32(e0))
	if hC != 0 {
		e1 = e0
		e2 = hC
		goto f8
	}
	hD = 1
	cG = e0<<(uint(hD)%32) | hD
	goto q
f9:
	m.StepsLeft = b - 1
	n5 = Fn3238(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		hI = e1
		hJ = e2
		hK = eY
		hL = 0
		goto ag
	}
	e3 = n5
	goto ga
gb:
	cG = e3
	goto q
gd:
	a8 = 2
	e4 = base.B2i32(a7 == 0)
	goto ge
gf:
	if e4 != 0 {
		cF = a8
		goto H
	}
	if a7&2 != 0 {
		cF = a8
		goto H
	}
	oa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if oa&31 != 10 {
		cF = a8
		goto H
	}
	goto gg
gh:
	m.StepsLeft = b - 1
	oc = Fn3308(m, a7)
	a = m.M
	b = m.StepsLeft
	hG = 1
	od = m.G1
	if od == hG {
		hI = a7
		hJ = a8
		hK = e4
		hL = hG
		goto ag
	}
	hH = oc
	goto gi
gj:
	cG = cF
	goto q
bs:
	e7 = 0
	or = m.G1
	if or == 2 {
		goto gk
	}
	e8 = cH
	hM = e7
	hN = e7
	k1 = float64(0)
gl:
	oz = m.G1
	if oz == 2 {
		goto gm
	}
	e9 = e7
gn:
	oG = m.G1
	if oG == 0 {
		goto gp
	}
	cK = e8
	cL = hM
	fb = hN
	gL = k1
gq:
	oJ = m.G1
	hP = 0
	if base.B2i32(oJ == hP)|base.B2i32(e9 == hP) != 0 {
		goto gr
	}
	aD = cK
gs:
	oM = m.G1
	if oM == 0 {
		goto gt
	}
	fc = cL
gu:
	oN = m.G1
	if oN == 0 {
		goto gv
	}
gw:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(e9 == 1) != 0 {
		goto gx
	}
r:
	oR = m.G1
	if oR == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	o1 = m.G1
	if o1 == 1 {
		d = o
		e = r
		f = p
		g = t
		h = cH
		i = cI
		j = u
		k = s
		l = q
		n = 6
		goto a
	}
	fd = hU
	goto bt
gk:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 20
	ov = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(cJ)))
	BP = *(*float64)(unsafe.Add(a, uint32(cJ)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	e8 = ow
	hM = oy
	hN = ox
	k1 = BP
	goto gl
ai:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = hT
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = hR
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = hS
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = fb
	*(*float64)(unsafe.Add(a, uint32(cM)+12)) = gL
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 20
	hU = 0
	goto ah
gm:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	e9 = oF
	goto gn
gp:
	oH = m.G0
	fa = oH - 16
	m.G0 = fa
	BQ = *(*float64)(unsafe.Add(a, uint32(e8+12)))
	hO = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = hO
	oI = *(*int32)(unsafe.Add(a, _consts[24]))
	cK = hO
	cL = oI
	fb = fa
	gL = BQ
	goto gq
gr:
	m.StepsLeft = b - 1
	oK = Fn4431(m, cK, cL, 4, 20)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		hR = cK
		hS = cL
		hT = 0
		goto ai
	}
	aD = oK
	goto gs
gt:
	*(*float64)(unsafe.Add(a, uint32(aD+12))) = base.F64_abs(gL)
	fc = base.B2i32(aD == 0)
	goto gu
gv:
	if fc != 0 {
		goto r
	}
	if aD&3 != 0 {
		goto r
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if oO&8 != 0 {
		goto r
	}
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn8400(m, aD)
	a = m.M
	b = m.StepsLeft
	hQ = 1
	oQ = m.G1
	if oQ == hQ {
		hR = aD
		hS = fc
		hT = hQ
		goto ai
	}
	goto r
gy:
	m.G0 = fb + 16
	hU = aD
	goto ah
bv:
	fe = 0
	o4 = m.G1
	if o4 == 2 {
		goto gz
	}
	R = cN
	hV = fe
	hW = fe
gA:
	pc = m.G1
	if pc == 2 {
		goto gB
	}
	fg = fe
gC:
	pj = m.G1
	if pj == 0 {
		goto gD
	}
	aO = hV
	fh = hW
gE:
	pk = m.G1
	if pk == 0 {
		goto gF
	}
	fi = fh
gG:
	pn = m.G1
	h0 = 0
	if base.B2i32(pn == h0)|base.B2i32(fg == h0) != 0 {
		goto gH
	}
	fj = fi
gI:
	pq = m.G1
	if pq == 0 {
		goto gJ
	}
	cP = R
	fk = aO
gK:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(fg == 1) != 0 {
		goto gL
	}
	h3 = cP
gM:
	fl = h3
aj:
	pw = m.G1
	if pw == 0 {
		goto gN
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	pG = m.G1
	if pG == 1 {
		d = o
		e = r
		f = p
		g = t
		h = cN
		i = cO
		j = u
		k = s
		l = q
		n = 7
		goto a
	}
	fn = h8
	goto bw
gz:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 12
	o8 = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	pa = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	R = o9
	hV = pa
	hW = pb
	goto gA
al:
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(py))) = h7
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 4
	pC = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = h4
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = h6
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF + 12
	h8 = 0
	goto ak
gB:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	fg = pi
	goto gC
gD:
	hX = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aO = hX
	fh = base.B2i32(hX&1 == 0)
	goto gE
gF:
	if fh == 0 {
		goto gO
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	hY = pm & 32
	if hY != 0 {
		fl = R
		goto aj
	}
	hZ = hY
gP:
	fi = hZ
	goto gG
gO:
	pl = base.B2i32(aO < 0)
	if aO < 0 {
		hZ = pl
		goto gP
	}
	fl = R
	goto aj
gH:
	m.StepsLeft = b - 1
	po = Fn5933(m, aO)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		h4 = R
		h5 = aO
		h6 = fi
		h7 = 0
		goto al
	}
	fj = po
	goto gI
gJ:
	if R == 0 {
		goto am
	}
	if R&3 != 0 {
		goto am
	}
	by = R + 4
s:
	pr = *(*int32)(unsafe.Add(a, uint32(by)))
	ps = *(*int32)(unsafe.Add(a, uint32(R+16)))
	cP = ps
	fk = pr
	goto gK
am:
	switch R {
	case 0:
		by = 18731348
		goto s
	default:
	case 2:
		goto gQ
	case 6:
		goto gR
	}
	if R&1 != 0 {
		goto gS
	}
	h1 = 18732892
gT:
	by = h1
	goto s
gR:
	by = 18731344
	goto s
gQ:
	by = 18731340
	goto s
gS:
	h1 = 18731276
	goto gT
gL:
	m.StepsLeft = b - 1
	pu = Fn6841(m, fk, fj, cP)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	pv = m.G1
	if pv == h2 {
		h4 = cP
		h5 = fk
		h6 = fj
		h7 = h2
		goto al
	}
	h3 = pu
	goto gM
gN:
	h8 = fl
	goto ak
by:
	m.StepsLeft = b - 1
	pJ = Fn3477(m, cQ)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		d = o
		e = r
		f = p
		g = t
		h = cQ
		i = cR
		j = u
		k = s
		l = q
		n = 8
		goto a
	}
	fo = pJ
	goto bz
bA:
	pN = *(*int32)(unsafe.Add(a, _consts[25]))
	cT = pN
	goto bB
bC:
	h9 = 0
	m.StepsLeft = b - 1
	pP = Fn8594(m, a9, cT, h9, h9)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		d = o
		e = r
		f = p
		g = t
		h = a9
		i = cT
		j = u
		k = s
		l = q
		n = 9
		goto a
	}
	ia = pP
	goto bD
bE:
	fp = bz
	goto bF
bG:
	if fp == 0 {
		goto gU
	}
	fq = base.B2i32(w&1 == 0)
	if w&1 == 0 {
		bB = t
		aQ = w
		bd = fq
		goto T
	}
	ic = base.B2i32(w < t)
	if w < t {
		x = o
		aG = r
		v = p
		bi = ic
		bj = w
		ao = fq
		aX = u
		W = s
		z = q
		goto g
	}
	bH = ic
	bI = w
	aw = fq
	goto l
gV:
	fr = bA
	goto bH
gU:
	pT = base.B2i32(t == 0)
	if t == 0 {
		bb = t
		aP = pT
		goto C
	}
	ib = t & 2
	if ib != 0 {
		bb = t
		aP = ib
		goto C
	}
	pU = *(*int32)(unsafe.Add(a, uint32(t)))
	bA = pU&31 - 4
	switch bA {
	case 0:
		cW = t
		bC = w
		cX = bA
		goto bV
	default:
		bb = t
		aP = bA
		goto C
	case 6:
		bB = t
		aQ = w
		bd = bA
		goto T
	case 11:
		goto gV
	}
bI:
	m.StepsLeft = b - 1
	pW = Fn6853(m, t, w)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		d = o
		e = r
		f = p
		g = t
		h = w
		i = fr
		j = u
		k = s
		l = q
		n = 10
		goto a
	}
	ba = pW
	goto bJ
bK:
	m.StepsLeft = b - 1
	pZ = Fn3232(m, ba, t, w)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		d = o
		e = r
		f = p
		g = t
		h = w
		i = ba
		j = u
		k = s
		l = q
		n = 11
		goto a
	}
	cU = pZ
	goto bL
bM:
	id = base.B2i32(0 < cU)
	if 0 < cU {
		x = o
		aG = r
		v = p
		bi = id
		bj = w
		ao = ba
		aX = u
		W = s
		z = q
		goto g
	}
	bH = id
	bI = w
	aw = ba
	goto l
bN:
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = w
	bc = P - -64
	goto bO
bP:
	ie = 1
	m.StepsLeft = b - 1
	p4 = Fn8594(m, bb, 62, ie, bc)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == ie {
		d = o
		e = r
		f = p
		g = bb
		h = bc
		i = aP
		j = u
		k = s
		l = q
		n = 12
		goto a
	}
	fs = p4
	goto bQ
bR:
	ft = fs & -3
	if ft != 0 {
		x = o
		aG = r
		v = p
		bi = ft
		bj = bc
		ao = aP
		aX = u
		W = s
		z = q
		goto g
	}
	bH = ft
	bI = bc
	aw = aP
	goto l
bS:
	m.StepsLeft = b - 1
	p8 = Fn5924(m, bB, aQ)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		d = o
		e = r
		f = p
		g = bB
		h = aQ
		i = bd
		j = u
		k = s
		l = q
		n = 13
		goto a
	}
	cV = p8
	goto bT
bU:
	ig = base.B2i32(cV&-3 == 0)
	if cV&-3 == 0 {
		bH = ig
		bI = aQ
		aw = bd
		goto l
	}
	x = o
	aG = r
	v = p
	bi = ig
	bj = aQ
	ao = bd
	aX = u
	W = s
	z = q
	goto g
bW:
	ih = 0
	qc = m.G1
	if qc == 2 {
		goto gW
	}
	bD = cW
	S = bC
	ii = ih
gX:
	qk = m.G1
	if qk == 2 {
		goto gY
	}
	fv = ih
gZ:
	qr = m.G1
	if qr != 0 {
		goto g0
	}
	fw = S & 1
g1:
	qs = m.G1
	if qs == 0 {
		goto g2
	}
	cY = fw
g3:
	qv = m.G1
	il = 0
	if base.B2i32(qv == il)|base.B2i32(fv == il) != 0 {
		goto g4
	}
	cZ = S
g5:
	qy = m.G1
	if qy == 0 {
		goto g6
	}
	bE = cZ
	im = cY
g7:
	qz = m.G1
	if qz == 0 {
		goto g8
	}
	bF = bE
	bG = im
I:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(fv == 1) != 0 {
		goto g9
	}
	ir = bG
ha:
	is = ir
hb:
	qE = m.G1
	if qE == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	qO = m.G1
	if qO == 1 {
		d = o
		e = r
		f = p
		g = cW
		h = bC
		i = cX
		j = u
		k = s
		l = q
		n = 14
		goto a
	}
	fy = c0
	goto bX
gW:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 12
	qg = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(fu)))
	qi = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	bD = qh
	S = qj
	ii = qi
	goto gX
an:
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = iv
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 4
	qK = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bD
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = iu
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 12
	c0 = 0
	goto t
gY:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	fv = qq
	goto gZ
g0:
	fw = ii
	goto g1
g2:
	if fw == 0 {
		goto hd
	}
he:
	cY = 0
	goto g3
hd:
	qt = base.B2i32(S == 0)
	if S == 0 {
		bF = S
		bG = qt
		goto I
	}
	ij = S & 2
	if ij != 0 {
		bF = S
		bG = ij
		goto I
	}
	ik = *(*int32)(unsafe.Add(a, uint32(S)))
	qu = base.B2i32(ik&31 != 10)
	if ik&31 != 10 {
		bE = S
		im = qu
		goto g7
	}
	goto he
g4:
	m.StepsLeft = b - 1
	qw = Fn3271(m, S, bD)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		it = S
		iu = cY
		iv = 0
		goto an
	}
	cZ = qw
	goto g5
g6:
	if cZ&1 == 0 {
		is = cY
		goto hb
	}
	c0 = cZ >> 31 & 6
	goto t
g8:
	in = *(*int32)(unsafe.Add(a, uint32(bE)))
	qA = base.B2i32(in&31 != 4)
	if in&31 != 4 {
		bF = bE
		bG = qA
		goto I
	}
	io = 12
	BR = *(*float64)(unsafe.Add(a, uint32(bD+io)))
	BS = *(*float64)(unsafe.Add(a, uint32(bE+io)))
	if base.F64_gt(BR, BS) != 0 {
		goto hf
	}
	ip = 0
hg:
	c0 = ip
	goto t
hf:
	ip = 6
	goto hg
g9:
	m.StepsLeft = b - 1
	qC = Fn5855(m, bD, bF, 62)
	a = m.M
	b = m.StepsLeft
	iq = 1
	qD = m.G1
	if qD == iq {
		it = bF
		iu = bG
		iv = iq
		goto an
	}
	ir = qC
	goto ha
hc:
	c0 = is
	goto t
bY:
	fz = fy & -3
	if fz != 0 {
		x = o
		aG = r
		v = p
		bi = fz
		bj = bC
		ao = cX
		aX = u
		W = s
		z = q
		goto g
	}
	iw = fz
	goto bZ
b0:
	qR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ix = r + 16
	qS = *(*int32)(unsafe.Add(a, uint32(ix)))
	bJ = ix
	c1 = qR
	bK = qS
	goto b1
b2:
	m.StepsLeft = b - 1
	qU = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c1, bK)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		d = o
		e = bJ
		f = p
		g = c1
		h = bK
		i = aw
		j = u
		k = s
		l = q
		n = 15
		goto a
	}
	I = qU
	goto b3
b4:
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aE = qX
	goto b5
b6:
	m.StepsLeft = b - 1
	qZ = Fn3473(m, I, I)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		d = o
		e = bJ
		f = p
		g = I
		h = bK
		i = aw
		j = aE
		k = s
		l = q
		n = 16
		goto a
	}
	ag = qZ
	goto b7
b8:
	q2 = *(*int32)(unsafe.Add(a, _consts[26]))
	c2 = q2
	goto b9
ca:
	iy = 0
	q4 = m.G1
	if q4 == 2 {
		goto hh
	}
	bL = c2
	fB = 43
	iz = iy
hi:
	rc = m.G1
	if rc == 2 {
		goto hj
	}
	iA = iy
hk:
	rj = m.G1
	if rj == 0 {
		goto hl
	}
	bM = iz
hm:
	rk = m.G1
	iB = 0
	if base.B2i32(rk == iB)|base.B2i32(iA == iB) != 0 {
		goto hn
	}
	c3 = bL
ho:
	rn = m.G1
	if rn == 0 {
		goto hp
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	rz = m.G1
	if rz == 1 {
		d = o
		e = ag
		f = p
		g = I
		h = c2
		i = aw
		j = aE
		k = s
		l = q
		n = 17
		goto a
	}
	fE = fD
	goto cb
hh:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 12
	q8 = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(fA)))
	ra = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	bL = q9
	fB = ra
	iz = rb
	goto hi
hq:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = iC
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bL
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = bM
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 12
	fD = 0
	goto J
hj:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	iA = ri
	goto hk
hl:
	if bL != 0 {
		bM = 0
		goto hm
	}
	fD = 1
	goto J
hn:
	iC = 0
	m.StepsLeft = b - 1
	rl = Fn8587(m, bL, fB, iC)
	a = m.M
	b = m.StepsLeft
	rm = m.G1
	if rm == 1 {
		goto hq
	}
	c3 = rl
	goto ho
hp:
	if c3 == 0 {
		c4 = bM
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c3+8)))
	if iD == 0 {
		c4 = bM
		goto K
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if ro&15 == 7 {
		c4 = bM
		goto K
	}
	rp = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = int32(uint32(rp)>>20) & 1
K:
	fD = c4
	goto J
cc:
	c5 = fE
	goto cd
ce:
	if c5 != 0 {
		fL = c5
		fM = aw
		goto ci
	}
	iE = 3
	iF = base.B2i32(ag == 1)
	if ag == 1 {
		di = ag
		bQ = iE
		bR = iF
		goto U
	}
	fF = iE
	c6 = iF
	goto cf
cg:
	fG = 0
	rD = m.G1
	if rD == 2 {
		goto hr
	}
	be = 3
	aR = ag
	iG = fG
	iH = fG
hs:
	rM = m.G1
	if rM == 2 {
		goto ht
	}
	bN = fG
hu:
	rT = m.G1
	if rT == 0 {
		goto hv
	}
	aa = iG
	c8 = iH
hw:
	rV = m.G1
	if c8 != 0 {
		goto hx
	}
	iJ = 1
hy:
	if iJ != 0 {
		goto hz
	}
	ah = be
hA:
	r0 = m.G1
	if r0 != 0 {
		goto hB
	}
	bO = base.B2i32(ah == 0)
hC:
	r1 = m.G1
	if r1 == 0 {
		goto hD
	}
hE:
	r3 = m.G1
	if base.B2i32(r3 == 0)|base.B2i32(bN == 1) != 0 {
		goto hF
	}
	fI = ah
hG:
	r6 = m.G1
	if r6 == 0 {
		fJ = fI
		goto ao
	}
	bP = fI
L:
	r7 = m.G1
	if r7 == 0 {
		goto hH
	}
	c9 = bP
	da = aR
hI:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(bN == 2) != 0 {
		goto hJ
	}
hK:
	sa = m.G1
	if sa == 0 {
		goto hL
	}
	db = c9
hM:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(bN == 3) != 0 {
		goto hN
	}
	iN = db
hO:
	fJ = iN
ao:
	sg = m.G1
	if sg == 0 {
		goto hP
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	sq = m.G1
	if sq == 1 {
		d = o
		e = ag
		f = p
		g = I
		h = fF
		i = c6
		j = aE
		k = s
		l = q
		n = 18
		goto a
	}
	fK = iO
	goto ch
hr:
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG - 16
	rH = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(rH)))
	rI = *(*int32)(unsafe.Add(a, uint32(c7)))
	rJ = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	rL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	be = rI
	aR = rL
	iG = rJ
	iH = rK
	goto hs
u:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = df
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dc
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = de
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 16
	iO = 0
	goto ap
ht:
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP - 4
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	bN = rS
	goto hu
hv:
	rU = m.G0
	iI = rU - 16
	m.G0 = iI
	aa = iI
	c8 = base.B2i32(be&1 == 0)
	goto hw
hx:
	iJ = rV
	goto hy
hz:
	rW = m.G1
	iK = 0
	if base.B2i32(rW == iK)|base.B2i32(bN == iK) != 0 {
		goto hQ
	}
	fH = be
hR:
	rZ = m.G1
	if rZ == 0 {
		fJ = fH
		goto ao
	}
	ah = fH
	goto hA
hQ:
	m.StepsLeft = b - 1
	rX = Fn5887(m, be, aR)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		dc = be
		dd = aR
		de = c8
		df = 0
		goto u
	}
	fH = rX
	goto hR
hB:
	bO = c8
	goto hC
hD:
	if bO != 0 {
		bP = ah
		goto L
	}
	if ah&2 != 0 {
		bP = ah
		goto L
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if r2&31 != 10 {
		bP = ah
		goto L
	}
	goto hE
hF:
	m.StepsLeft = b - 1
	r4 = Fn3278(m, ah, aR)
	a = m.M
	b = m.StepsLeft
	iL = 1
	r5 = m.G1
	if r5 == iL {
		dc = ah
		dd = aR
		de = bO
		df = iL
		goto u
	}
	fI = r4
	goto hG
hH:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aR
	c9 = aa + 12
	da = aa + 8
	goto hI
hJ:
	m.StepsLeft = b - 1
	Fn5852(m, c9, da)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		dc = c9
		dd = da
		de = bO
		df = 2
		goto u
	}
	goto hK
hL:
	sb = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	db = sc
	goto hM
hN:
	iM = 1
	m.StepsLeft = b - 1
	se = Fn8594(m, db, 43, iM, aa)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == iM {
		dc = db
		dd = da
		de = bO
		df = 3
		goto u
	}
	iN = se
	goto hO
hP:
	m.G0 = aa + 16
	iO = fJ
	goto ap
cj:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ag
	dh = P + 16
	goto ck
cl:
	iP = 1
	m.StepsLeft = b - 1
	su = Fn8594(m, 3, 43, iP, dh)
	a = m.M
	b = m.StepsLeft
	sv = m.G1
	if sv == iP {
		d = o
		e = dh
		f = p
		g = I
		h = fL
		i = fM
		j = aE
		k = s
		l = q
		n = 19
		goto a
	}
	iQ = su
	goto cm
cn:
	m.StepsLeft = b - 1
	sx = Fn3473(m, aE, bQ)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		d = o
		e = di
		f = p
		g = I
		h = bQ
		i = bR
		j = aE
		k = s
		l = q
		n = 20
		goto a
	}
	T = sx
	goto co
cp:
	iR = o + 12
	sA = *(*int32)(unsafe.Add(a, uint32(iR)))
	dj = sA
	aS = iR
	goto cq
cr:
	m.StepsLeft = b - 1
	sC = Fn3473(m, dj, I)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		d = o
		e = dj
		f = p
		g = I
		h = T
		i = bR
		j = aS
		k = s
		l = q
		n = 21
		goto a
	}
	dk = sC
	goto cs
ct:
	iS = o + 16
	sF = *(*int32)(unsafe.Add(a, uint32(iS)))
	bS = iS
	ai = sF
	goto cu
cv:
	m.StepsLeft = b - 1
	sH = Fn3466(m, dk, ai)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		d = o
		e = dk
		f = p
		g = I
		h = T
		i = bS
		j = aS
		k = ai
		l = q
		n = 22
		goto a
	}
	dl = sH
	goto cw
cx:
	m.StepsLeft = b - 1
	sK = m.T0[p].(func(*base.Module, int32, int32) int32)(m, dl, T)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		d = o
		e = dl
		f = p
		g = I
		h = T
		i = bS
		j = aS
		k = ai
		l = q
		n = 23
		goto a
	}
	aT = sK
	goto cy
cz:
	sN = *(*int32)(unsafe.Add(a, uint32(bS)))
	dm = sN
	goto cA
cB:
	m.StepsLeft = b - 1
	sP = Fn3473(m, dm, I)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		d = o
		e = aT
		f = p
		g = I
		h = T
		i = dm
		j = aS
		k = ai
		l = q
		n = 24
		goto a
	}
	ab = sP
	goto cC
cD:
	iT = *(*int32)(unsafe.Add(a, uint32(aS)))
	dn = base.B2i32(iT != 1)
	aU = iT
	goto cE
cF:
	if dn != 0 {
		fR = dn
		goto cM
	}
	if ab == 0 {
		goto aq
	}
	if ab&3 != 0 {
		goto aq
	}
	bT = ab + 4
v:
	sT = *(*int32)(unsafe.Add(a, uint32(bT)))
	do = sT
	goto cG
aq:
	switch ab {
	case 0:
		bT = 18731348
		goto v
	default:
	case 2:
		goto hS
	case 6:
		goto hT
	}
	if ab&1 != 0 {
		goto hU
	}
	iU = 18732892
hV:
	bT = iU
	goto v
hT:
	bT = 18731344
	goto v
hS:
	bT = 18731340
	goto v
hU:
	iU = 18731276
	goto hV
cH:
	iV = 0
	sV = m.G1
	if sV == 2 {
		goto hW
	}
	bU = do
	fO = 45
	iW = iV
hX:
	s3 = m.G1
	if s3 == 2 {
		goto hY
	}
	iX = iV
hZ:
	ta = m.G1
	if ta == 0 {
		goto h0
	}
	bV = iW
h1:
	tb = m.G1
	iY = 0
	if base.B2i32(tb == iY)|base.B2i32(iX == iY) != 0 {
		goto h2
	}
	dp = bU
h3:
	te = m.G1
	if te == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	tq = m.G1
	if tq == 1 {
		d = o
		e = aT
		f = p
		g = ab
		h = T
		i = do
		j = aU
		k = ai
		l = q
		n = 25
		goto a
	}
	dr = fQ
	goto cI
hW:
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY - 12
	sZ = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s0 = *(*int32)(unsafe.Add(a, uint32(fN)))
	s1 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	bU = s0
	fO = s1
	iW = s2
	goto hX
h5:
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = iZ
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl + 4
	tm = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bU
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(fP)+8)) = bV
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 12
	fQ = 0
	goto M
hY:
	s4 = m.G2
	s5 = m.G2
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s6 - 4
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	iX = s9
	goto hZ
h0:
	if bU != 0 {
		bV = 0
		goto h1
	}
	fQ = 1
	goto M
h2:
	iZ = 0
	m.StepsLeft = b - 1
	tc = Fn8587(m, bU, fO, iZ)
	a = m.M
	b = m.StepsLeft
	td = m.G1
	if td == 1 {
		goto h5
	}
	dp = tc
	goto h3
h4:
	if dp == 0 {
		dq = bV
		goto N
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dp+8)))
	if i0 == 0 {
		dq = bV
		goto N
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	if tf&15 == 7 {
		dq = bV
		goto N
	}
	tg = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = int32(uint32(tg)>>20) & 1
N:
	fQ = dq
	goto M
cJ:
	i1 = tr
	goto cK
cN:
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	goto cO
cP:
	i2 = 1
	m.StepsLeft = b - 1
	tu = Fn8594(m, ab, 45, i2, P)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == i2 {
		d = o
		e = aT
		f = p
		g = ab
		h = T
		i = fR
		j = aU
		k = ai
		l = q
		n = 26
		goto a
	}
	i3 = tu
	goto cQ
cR:
	m.StepsLeft = b - 1
	tx = m.T0[p].(func(*base.Module, int32, int32) int32)(m, bW, T)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		d = o
		e = aT
		f = p
		g = bW
		h = T
		i = ds
		j = aU
		k = ai
		l = q
		n = 27
		goto a
	}
	fS = tx
	goto cS
cU:
	tB = *(*int32)(unsafe.Add(a, _consts[3]))
	du = tB
	goto cV
cW:
	m.StepsLeft = b - 1
	tD = Fn6044(m, y, du)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		d = o
		e = y
		f = O
		g = ax
		h = du
		i = A
		j = B
		k = C
		l = D
		n = 28
		goto a
	}
	fT = tD
	goto cX
cY:
	dv = fT
	goto cZ
c0:
	if dv != 0 {
		dD = dv
		goto V
	}
	i4 = y & 1
	if i4 != 0 {
		aj = y
		aW = i4
		goto m
	}
	dw = base.B2i32(y == 0)
	goto c1
c2:
	if dw != 0 {
		dA = dw
		goto E
	}
	i5 = y & 2
	if i5 != 0 {
		dA = i5
		goto E
	}
	tI = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = tI&31 - 4
	switch dx {
	case 0, 6, 11:
		aj = y
		aW = dx
		goto m
	default:
		dA = dx
		goto E
	case 10:
	}
	fU = dx
	goto c3
c4:
	fV = 0
	tK = m.G1
	if tK == 2 {
		goto h6
	}
	fW = y
	i7 = fV
h7:
	tR = m.G1
	if tR == 2 {
		goto h8
	}
	i8 = fV
h9:
	tY = m.G1
	if tY == 0 {
		goto ia
	}
	bf = fW
	dy = i7
	ja = fV
ib:
	t2 = m.G1
	if t2 == 0 {
		goto ic
	}
	fY = dy
id:
	t5 = m.G1
	jc = 0
	if base.B2i32(t5 == jc)|base.B2i32(i8 == jc) != 0 {
		goto ie
	}
	je = bf
ig:
	t8 = m.G1
	if t8 != 0 {
		goto ih
	}
	jf = base.B2i32(je != 0)
ii:
	fZ = jf
ar:
	t9 = m.G1
	if t9 == 0 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	uj = m.G1
	if uj == 1 {
		d = o
		e = y
		f = O
		g = ax
		h = fU
		i = A
		j = B
		k = C
		l = D
		n = 29
		goto a
	}
	dz = bX
	goto c5
h6:
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN - 8
	tO = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(tO)))
	tP = *(*int32)(unsafe.Add(a, uint32(i6)))
	tQ = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	fW = tP
	i7 = tQ
	goto h7
ik:
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = 0
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue + 4
	uf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = bf
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = fY
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui + 8
	bX = 0
	goto i
h8:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 4
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	i8 = tX
	goto h9
ia:
	aF = *(*int32)(unsafe.Add(a, uint32(fW+16)))
	if aF&1 != 0 {
		goto as
	}
	i9 = aF & 2
	if aF == 0 {
		goto at
	}
	if i9 != 0 {
		goto at
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch tZ&31 - 4 {
	case 0:
		goto il
	default:
	case 6:
		goto as
	case 11:
		goto im
	}
at:
	t1 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	bf = aF
	dy = t1 & 32
	ja = i9
	goto ib
im:
	t0 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	bX = base.B2i32(t0 == 1)
	goto i
il:
	BT = *(*float64)(unsafe.Add(a, uint32(aF+12)))
	bX = base.F64_eq(BT, float64(0))
	goto i
as:
	bX = base.B2i32(aF == 1)
	goto i
ic:
	if dy != 0 {
		fX = dy
		goto au
	}
	bg = 0
	if base.B2i32(ja == bg) == base.B2i32(bf == bg) {
		fZ = bg
		goto ar
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	t3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if jb == t3 {
		fX = bg
		goto au
	}
	t4 = *(*int32)(unsafe.Add(a, _consts[28]))
	if t4 == jb {
		fZ = bg
		goto ar
	}
	fX = bg
au:
	fY = fX
	goto id
ie:
	jd = 1
	m.StepsLeft = b - 1
	t6 = Fn8592(m, bf, jd)
	a = m.M
	b = m.StepsLeft
	t7 = m.G1
	if t7 == jd {
		goto ik
	}
	je = t6
	goto ig
ih:
	jf = fY
	goto ii
ij:
	bX = fZ
	goto i
c6:
	jh = base.B2i32(dz == 0)
	if dz == 0 {
		dD = jh
		goto V
	}
	aj = y
	aW = jh
	goto m
c7:
	um = *(*int32)(unsafe.Add(a, _consts[29]))
	dB = um
	goto c8
c9:
	ji = 0
	m.StepsLeft = b - 1
	uo = Fn8594(m, y, dB, ji, ji)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		d = o
		e = y
		f = O
		g = ax
		h = dB
		i = A
		j = B
		k = C
		l = D
		n = 30
		goto a
	}
	dC = uo
	goto da
db:
	jj = uq
	goto dc
dd:
	jk = 0
	us = m.G1
	if us == 2 {
		goto in
	}
	f0 = o
	f1 = y
	f2 = ax
	jl = jk
io:
	uB = m.G1
	if uB == 2 {
		goto ip
	}
	f3 = jk
iq:
	uI = m.G1
	if uI == 0 {
		goto ir
	}
	dF = f0
	dG = f1
	aV = jl
is:
	uK = m.G1
	jm = 0
	if base.B2i32(uK == jm)|base.B2i32(f3 == jm) != 0 {
		goto it
	}
iu:
	uM = m.G1
	if uM == 0 {
		goto iv
	}
	f4 = dF
iw:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(f3 == 1) != 0 {
		goto ix
	}
	jn = dG
iy:
	uS = m.G1
	if uS == 0 {
		goto iz
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	u2 = m.G1
	if u2 == 1 {
		d = o
		e = y
		f = O
		g = ax
		h = dD
		i = A
		j = B
		k = C
		l = D
		n = 31
		goto a
	}
	f6 = jq
	goto de
in:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 16
	uw = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(uw)))
	ux = *(*int32)(unsafe.Add(a, uint32(dE)))
	uy = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	uA = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	f0 = ux
	f1 = uy
	f2 = uz
	jl = uA
	goto io
aw:
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = jp
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 4
	uY = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = jo
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = f2
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = aV
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 + 16
	jq = 0
	goto av
ip:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 4
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	f3 = uH
	goto iq
ir:
	uJ = m.G0
	bh = uJ - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = f1
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = f0
	dF = bh + 12
	dG = bh + 8
	aV = bh
	goto is
it:
	m.StepsLeft = b - 1
	Fn5852(m, dF, dG)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		jo = dF
		jp = 0
		goto aw
	}
	goto iu
iv:
	uN = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	f4 = uO
	goto iw
ix:
	f5 = 1
	m.StepsLeft = b - 1
	uQ = Fn8594(m, f4, f2, f5, aV)
	a = m.M
	b = m.StepsLeft
	uR = m.G1
	if uR == f5 {
		jo = f4
		jp = f5
		goto aw
	}
	jn = uQ
	goto iy
iz:
	m.G0 = aV + 16
	jq = jn
	goto av
df:
	u5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dI = u5
	goto dg
dh:
	m.StepsLeft = b - 1
	u7 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, dI, aj)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == 1 {
		d = o
		e = aj
		f = O
		g = dI
		h = aW
		i = A
		j = B
		k = C
		l = D
		n = 32
		goto a
	}
	dJ = u7
	goto di
dj:
	f7 = 0
	va = m.G1
	if va == 2 {
		goto iA
	}
	E = dJ
	js = f7
iB:
	vh = m.G1
	if vh == 2 {
		goto iC
	}
	jt = f7
iD:
	vo = m.G1
	if vo != 0 {
		goto iE
	}
	f8 = base.B2i32(E == 0)
iF:
	vp = m.G1
	if vp == 0 {
		goto iG
	}
	U = f8
	jv = f7
iH:
	vr = m.G1
	if vr == 0 {
		goto iI
	}
iJ:
	vy = m.G1
	jz = 0
	if base.B2i32(vy == jz)|base.B2i32(jt == jz) != 0 {
		goto iK
	}
	jA = U
iL:
	vB = m.G1
	if jA|vB == 0 {
		ak = E
		goto b
	}
ax:
	vC = m.G1
	if vC == 0 {
		goto iM
	}
	jB = E
iN:
	ak = jB
b:
	vE = m.G1
	if vE == 0 {
		goto iO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	vO = m.G1
	if vO == 1 {
		d = o
		e = aj
		f = O
		g = dJ
		h = aW
		i = A
		j = B
		k = C
		l = D
		n = 33
		goto a
	}
	J = jD
	goto dk
iA:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 8
	ve = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(ve)))
	vf = *(*int32)(unsafe.Add(a, uint32(jr)))
	vg = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	E = vf
	js = vg
	goto iB
iP:
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = 0
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 4
	vK = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = E
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = U
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN + 8
	jD = 0
	goto ay
iC:
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk - 4
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	jt = vn
	goto iD
iE:
	f8 = js
	goto iF
iG:
	if f8 != 0 {
		ak = E
		goto b
	}
	if E&3 != 0 {
		ak = E
		goto b
	}
	vq = *(*int32)(unsafe.Add(a, uint32(E)))
	if vq&31 != 15 {
		ak = E
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(E+16)))
	U = ju
	jv = ju & 1
	goto iH
iI:
	if jv != 0 {
		goto az
	}
	jw = U & 2
	if U == 0 {
		goto aA
	}
	if jw != 0 {
		goto aA
	}
	vs = *(*int32)(unsafe.Add(a, uint32(U)))
	switch vs&31 - 10 {
	case 0:
		goto az
	default:
	case 5:
		goto iQ
	}
aA:
	vv = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if vv&32 != 0 {
		goto aB
	}
	jx = 0
	if base.B2i32(jw == jx) == base.B2i32(U == jx) {
		ak = E
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(U+4)))
	vw = *(*int32)(unsafe.Add(a, _consts[9]))
	if jy == vw {
		goto aB
	}
	vx = *(*int32)(unsafe.Add(a, _consts[28]))
	if vx == jy {
		ak = E
		goto b
	}
aB:
	goto iJ
iQ:
	vt = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if vt != 3 {
		ak = E
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if vu == 3 {
		goto ax
	}
	ak = E
	goto b
az:
	if U == 3 {
		goto ax
	}
	ak = E
	goto b
iK:
	m.StepsLeft = b - 1
	vz = Fn8592(m, U, 3)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		goto iP
	}
	jA = vz
	goto iL
iM:
	vD = *(*int32)(unsafe.Add(a, uint32(E+12)))
	jB = vD
	goto iN
iO:
	jD = ak
	goto ay
dl:
	vQ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	al = vQ
	goto dm
dn:
	m.StepsLeft = b - 1
	vS = m.T0[O].(func(*base.Module, int32, int32) int32)(m, al, aj)
	a = m.M
	b = m.StepsLeft
	vT = m.G1
	if vT == 1 {
		d = o
		e = aj
		f = O
		g = J
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 34
		goto a
	}
	dK = vS
	goto do
dp:
	f9 = 0
	vV = m.G1
	if vV == 2 {
		goto iR
	}
	F = dK
	jF = f9
iS:
	v2 = m.G1
	if v2 == 2 {
		goto iT
	}
	jG = f9
iU:
	v9 = m.G1
	if v9 != 0 {
		goto iV
	}
	ga = base.B2i32(F == 0)
iW:
	wa = m.G1
	if wa == 0 {
		goto iX
	}
	V = ga
	jI = f9
iY:
	wc = m.G1
	if wc == 0 {
		goto iZ
	}
i0:
	wj = m.G1
	jM = 0
	if base.B2i32(wj == jM)|base.B2i32(jG == jM) != 0 {
		goto i1
	}
	jN = V
i2:
	wm = m.G1
	if jN|wm == 0 {
		am = F
		goto c
	}
aC:
	wn = m.G1
	if wn == 0 {
		goto i3
	}
	jO = F
i4:
	am = jO
c:
	wp = m.G1
	if wp == 0 {
		goto i5
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	wz = m.G1
	if wz == 1 {
		d = o
		e = dK
		f = O
		g = J
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 35
		goto a
	}
	an = jQ
	goto dq
iR:
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY - 8
	vZ = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v0 = *(*int32)(unsafe.Add(a, uint32(jE)))
	v1 = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	F = v0
	jF = v1
	goto iS
i6:
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = 0
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 4
	wv = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = F
	*(*int32)(unsafe.Add(a, uint32(jP)+4)) = V
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 8
	jQ = 0
	goto aD
iT:
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 - 4
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	jG = v8
	goto iU
iV:
	ga = jF
	goto iW
iX:
	if ga != 0 {
		am = F
		goto c
	}
	if F&3 != 0 {
		am = F
		goto c
	}
	wb = *(*int32)(unsafe.Add(a, uint32(F)))
	if wb&31 != 15 {
		am = F
		goto c
	}
	jH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	V = jH
	jI = jH & 1
	goto iY
iZ:
	if jI != 0 {
		goto aE
	}
	jJ = V & 2
	if V == 0 {
		goto aF
	}
	if jJ != 0 {
		goto aF
	}
	wd = *(*int32)(unsafe.Add(a, uint32(V)))
	switch wd&31 - 10 {
	case 0:
		goto aE
	default:
	case 5:
		goto i7
	}
aF:
	wg = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if wg&32 != 0 {
		goto aG
	}
	jK = 0
	if base.B2i32(jJ == jK) == base.B2i32(V == jK) {
		am = F
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	wh = *(*int32)(unsafe.Add(a, _consts[9]))
	if jL == wh {
		goto aG
	}
	wi = *(*int32)(unsafe.Add(a, _consts[28]))
	if wi == jL {
		am = F
		goto c
	}
aG:
	goto i0
i7:
	we = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if we != 3 {
		am = F
		goto c
	}
	wf = *(*int32)(unsafe.Add(a, uint32(V+16)))
	if wf == 3 {
		goto aC
	}
	am = F
	goto c
aE:
	if V == 3 {
		goto aC
	}
	am = F
	goto c
i1:
	m.StepsLeft = b - 1
	wk = Fn8592(m, V, 3)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		goto i6
	}
	jN = wk
	goto i2
i3:
	wo = *(*int32)(unsafe.Add(a, uint32(F+12)))
	jO = wo
	goto i4
i5:
	jQ = am
	goto aD
dr:
	if o == 0 {
		goto aH
	}
	if o&3 != 0 {
		goto aH
	}
	bY = o
	bZ = o + 4
w:
	wB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	gb = bY
	b0 = wB
	goto ds
aH:
	switch o {
	case 0:
		bY = o
		bZ = 18731348
		goto w
	default:
	case 2:
		goto i8
	case 6:
		goto i9
	}
	jR = o & 1
	if jR != 0 {
		goto ja
	}
	jS = 18732892
jb:
	bY = jR
	bZ = jS
	goto w
i9:
	bY = o
	bZ = 18731344
	goto w
i8:
	bY = o
	bZ = 18731340
	goto w
ja:
	jS = 18731276
	goto jb
dt:
	jT = wC
	goto du
dv:
	wD = m.G1
	if base.B2i32(wD == 0)|base.B2i32(c == 36) != 0 {
		goto jc
	}
	gc = b0
jd:
	wG = m.G1
	if wG == 0 {
		aB = gc
		goto f
	}
	b1 = gc
	goto dw
jc:
	m.StepsLeft = b - 1
	wE = Fn3460(m, b0, J, an)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		d = gb
		e = b0
		f = an
		g = J
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 36
		goto a
	}
	gc = wE
	goto jd
dx:
	dL = gb
	goto dy
dz:
	jU = wH
	goto dA
dB:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(c == 37) != 0 {
		goto je
	}
	gd = b1
jf:
	wM = m.G1
	if wM == 0 {
		aB = gd
		goto f
	}
	b2 = gd
	goto dC
je:
	m.StepsLeft = b - 1
	wK = Fn3460(m, b1, J, an)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		d = dL
		e = b1
		f = an
		g = J
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 37
		goto a
	}
	gd = wK
	goto jf
dD:
	wO = *(*int32)(unsafe.Add(a, uint32(J)))
	dM = base.B2i32(wO&31 == 14)
	goto dE
dF:
	jV = wP
	goto dG
dH:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(c == 38) != 0 {
		goto jg
	}
	ge = b2
jh:
	wT = m.G1
	if wT == 0 {
		aB = ge
		goto f
	}
	b3 = ge
	goto dI
jg:
	m.StepsLeft = b - 1
	wR = Fn3460(m, b2, J, an)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		d = dM
		e = b2
		f = an
		g = J
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 38
		goto a
	}
	ge = wR
	goto jh
dJ:
	wV = *(*int32)(unsafe.Add(a, uint32(J+12)))
	wW = *(*int32)(unsafe.Add(a, uint32(J+16)))
	b4 = wV
	b5 = wW
	goto dK
dL:
	m.StepsLeft = b - 1
	wY = Fn3466(m, b5, an)
	a = m.M
	b = m.StepsLeft
	wZ = m.G1
	if wZ == 1 {
		d = b4
		e = b3
		f = an
		g = b5
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 39
		goto a
	}
	dN = wY
	goto dM
dN:
	m.StepsLeft = b - 1
	w1 = Fn3460(m, b3, b4, dN)
	a = m.M
	b = m.StepsLeft
	w2 = m.G1
	if w2 == 1 {
		d = b4
		e = b3
		f = dN
		g = b5
		h = al
		i = A
		j = B
		k = C
		l = D
		n = 40
		goto a
	}
	gf = w1
	goto dO
dP:
	w5 = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	jW = aG + 12
	w6 = *(*int32)(unsafe.Add(a, uint32(jW)))
	b6 = jW
	dO = w5
	b7 = w6
	goto dQ
dR:
	m.StepsLeft = b - 1
	w8 = m.T0[v].(func(*base.Module, int32, int32) int32)(m, dO, b7)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		d = x
		e = b6
		f = v
		g = dO
		h = b7
		i = ao
		j = aX
		k = W
		l = z
		n = 41
		goto a
	}
	K = w8
	goto dS
dT:
	xb = *(*int32)(unsafe.Add(a, uint32(b6)))
	aH = xb
	goto dU
dV:
	m.StepsLeft = b - 1
	xd = Fn3473(m, K, K)
	a = m.M
	b = m.StepsLeft
	xe = m.G1
	if xe == 1 {
		d = x
		e = b6
		f = v
		g = K
		h = b7
		i = ao
		j = aH
		k = W
		l = z
		n = 42
		goto a
	}
	ap = xd
	goto dW
dX:
	xg = *(*int32)(unsafe.Add(a, _consts[26]))
	dP = xg
	goto dY
dZ:
	jX = 0
	xi = m.G1
	if xi == 2 {
		goto ji
	}
	b8 = dP
	gh = 43
	jY = jX
jj:
	xq = m.G1
	if xq == 2 {
		goto jk
	}
	jZ = jX
jl:
	xx = m.G1
	if xx == 0 {
		goto jm
	}
	b9 = jY
jn:
	xy = m.G1
	j0 = 0
	if base.B2i32(xy == j0)|base.B2i32(jZ == j0) != 0 {
		goto jo
	}
	dQ = b8
jp:
	xB = m.G1
	if xB == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	xN = m.G1
	if xN == 1 {
		d = x
		e = ap
		f = v
		g = K
		h = dP
		i = ao
		j = aH
		k = W
		l = z
		n = 43
		goto a
	}
	gk = gj
	goto d0
ji:
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl - 12
	xm = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(xm)))
	xn = *(*int32)(unsafe.Add(a, uint32(gg)))
	xo = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	xp = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	b8 = xn
	gh = xo
	jY = xp
	goto jj
jr:
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = j1
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 4
	xJ = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = b8
	*(*int32)(unsafe.Add(a, uint32(gi)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = b9
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 12
	gj = 0
	goto O
jk:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 4
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	jZ = xw
	goto jl
jm:
	if b8 != 0 {
		b9 = 0
		goto jn
	}
	gj = 1
	goto O
jo:
	j1 = 0
	m.StepsLeft = b - 1
	xz = Fn8587(m, b8, gh, j1)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		goto jr
	}
	dQ = xz
	goto jp
jq:
	if dQ == 0 {
		dR = b9
		goto P
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	if j2 == 0 {
		dR = b9
		goto P
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	if xC&15 == 7 {
		dR = b9
		goto P
	}
	xD = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = int32(uint32(xD)>>20) & 1
P:
	gj = dR
	goto O
d1:
	dS = gk
	goto d2
d3:
	if dS != 0 {
		gs = dS
		gt = ao
		goto d7
	}
	j3 = 3
	j4 = base.B2i32(ap == 1)
	if ap == 1 {
		d5 = ap
		cd = j3
		d6 = j4
		goto W
	}
	gl = j3
	dT = j4
	goto d4
d5:
	gm = 0
	xR = m.G1
	if xR == 2 {
		goto js
	}
	bk = 3
	aY = ap
	j5 = gm
	j6 = gm
jt:
	x0 = m.G1
	if x0 == 2 {
		goto ju
	}
	ca = gm
jv:
	x7 = m.G1
	if x7 == 0 {
		goto jw
	}
	ac = j5
	dV = j6
jx:
	x9 = m.G1
	if dV != 0 {
		goto jy
	}
	j8 = 1
jz:
	if j8 != 0 {
		goto jA
	}
	aq = bk
jB:
	ye = m.G1
	if ye != 0 {
		goto jC
	}
	cb = base.B2i32(aq == 0)
jD:
	yf = m.G1
	if yf == 0 {
		goto jE
	}
jF:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(ca == 1) != 0 {
		goto jG
	}
	gp = aq
jH:
	yk = m.G1
	if yk == 0 {
		gq = gp
		goto aI
	}
	cc = gp
Q:
	yl = m.G1
	if yl == 0 {
		goto jI
	}
	dW = cc
	dX = aY
jJ:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(ca == 2) != 0 {
		goto jK
	}
jL:
	yo = m.G1
	if yo == 0 {
		goto jM
	}
	dY = dW
jN:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(ca == 3) != 0 {
		goto jO
	}
	kc = dY
jP:
	gq = kc
aI:
	yu = m.G1
	if yu == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	yE = m.G1
	if yE == 1 {
		d = x
		e = ap
		f = v
		g = K
		h = gl
		i = dT
		j = aH
		k = W
		l = z
		n = 44
		goto a
	}
	gr = kd
	goto d6
js:
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU - 16
	xV = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(xV)))
	xW = *(*int32)(unsafe.Add(a, uint32(dU)))
	xX = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	xZ = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	bk = xW
	aY = xZ
	j5 = xX
	j6 = xY
	goto jt
x:
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = d2
	yx = m.G2
	yy = m.G2
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = yz + 4
	yA = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = dZ
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = d1
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD + 16
	kd = 0
	goto aJ
ju:
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 - 4
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	ca = x6
	goto jv
jw:
	x8 = m.G0
	j7 = x8 - 16
	m.G0 = j7
	ac = j7
	dV = base.B2i32(bk&1 == 0)
	goto jx
jy:
	j8 = x9
	goto jz
jA:
	ya = m.G1
	j9 = 0
	if base.B2i32(ya == j9)|base.B2i32(ca == j9) != 0 {
		goto jR
	}
	gn = bk
jS:
	yd = m.G1
	if yd == 0 {
		gq = gn
		goto aI
	}
	aq = gn
	goto jB
jR:
	m.StepsLeft = b - 1
	yb = Fn5887(m, bk, aY)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		dZ = bk
		d0 = aY
		d1 = dV
		d2 = 0
		goto x
	}
	gn = yb
	goto jS
jC:
	cb = dV
	goto jD
jE:
	if cb != 0 {
		cc = aq
		goto Q
	}
	if aq&2 != 0 {
		cc = aq
		goto Q
	}
	yg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if yg&31 != 10 {
		cc = aq
		goto Q
	}
	goto jF
jG:
	m.StepsLeft = b - 1
	yi = Fn3278(m, aq, aY)
	a = m.M
	b = m.StepsLeft
	ka = 1
	yj = m.G1
	if yj == ka {
		dZ = aq
		d0 = aY
		d1 = cb
		d2 = ka
		goto x
	}
	gp = yi
	goto jH
jI:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aY
	dW = ac + 12
	dX = ac + 8
	goto jJ
jK:
	m.StepsLeft = b - 1
	Fn5852(m, dW, dX)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		dZ = dW
		d0 = dX
		d1 = cb
		d2 = 2
		goto x
	}
	goto jL
jM:
	yp = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dY = yq
	goto jN
jO:
	kb = 1
	m.StepsLeft = b - 1
	ys = Fn8594(m, dY, 43, kb, ac)
	a = m.M
	b = m.StepsLeft
	yt = m.G1
	if yt == kb {
		dZ = dY
		d0 = dX
		d1 = cb
		d2 = 3
		goto x
	}
	kc = ys
	goto jP
jQ:
	m.G0 = ac + 16
	kd = gq
	goto aJ
d8:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = ap
	d4 = P + 48
	goto d9
ea:
	ke = 1
	m.StepsLeft = b - 1
	yI = Fn8594(m, 3, 43, ke, d4)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == ke {
		d = x
		e = d4
		f = v
		g = K
		h = gs
		i = gt
		j = aH
		k = W
		l = z
		n = 45
		goto a
	}
	kf = yI
	goto eb
ec:
	m.StepsLeft = b - 1
	yL = Fn3473(m, aH, cd)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == 1 {
		d = x
		e = d5
		f = v
		g = K
		h = cd
		i = d6
		j = aH
		k = W
		l = z
		n = 46
		goto a
	}
	ad = yL
	goto ed
ee:
	kg = x + 16
	yO = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = x + 12
	yP = *(*int32)(unsafe.Add(a, uint32(kh)))
	ce = yP
	bl = kg
	bm = kh
	d7 = yO
	goto ef
eg:
	m.StepsLeft = b - 1
	yR = Fn3473(m, d7, K)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		d = x
		e = ce
		f = v
		g = K
		h = bl
		i = bm
		j = ad
		k = d7
		l = z
		n = 47
		goto a
	}
	ay = yR
	goto eh
ei:
	m.StepsLeft = b - 1
	yU = Fn3466(m, ce, ay)
	a = m.M
	b = m.StepsLeft
	yV = m.G1
	if yV == 1 {
		d = x
		e = ce
		f = v
		g = K
		h = bl
		i = bm
		j = ad
		k = ay
		l = z
		n = 48
		goto a
	}
	d8 = yU
	goto ej
ek:
	m.StepsLeft = b - 1
	yX = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d8, ad)
	a = m.M
	b = m.StepsLeft
	yY = m.G1
	if yY == 1 {
		d = x
		e = d8
		f = v
		g = K
		h = bl
		i = bm
		j = ad
		k = ay
		l = z
		n = 49
		goto a
	}
	bn = yX
	goto el
em:
	y0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	y1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	X = y1
	d9 = y0
	goto en
eo:
	m.StepsLeft = b - 1
	y3 = Fn3473(m, d9, K)
	a = m.M
	b = m.StepsLeft
	y4 = m.G1
	if y4 == 1 {
		d = x
		e = bn
		f = v
		g = K
		h = X
		i = d9
		j = ad
		k = ay
		l = z
		n = 50
		goto a
	}
	bo = y3
	goto ep
eq:
	ea = d9
	goto er
es:
	if ea != 0 {
		gy = ea
		goto ez
	}
	if X == 0 {
		goto aK
	}
	if X&3 != 0 {
		goto aK
	}
	cf = X + 4
y:
	y7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	eb = y7
	goto et
aK:
	switch X {
	case 0:
		cf = 18731348
		goto y
	default:
	case 2:
		goto jT
	case 6:
		goto jU
	}
	if X&1 != 0 {
		goto jV
	}
	ki = 18732892
jW:
	cf = ki
	goto y
jU:
	cf = 18731344
	goto y
jT:
	cf = 18731340
	goto y
jV:
	ki = 18731276
	goto jW
eu:
	kj = 0
	y9 = m.G1
	if y9 == 2 {
		goto jX
	}
	cg = eb
	gv = 45
	kk = kj
jY:
	zh = m.G1
	if zh == 2 {
		goto jZ
	}
	kl = kj
j0:
	zo = m.G1
	if zo == 0 {
		goto j1
	}
	ch = kk
j2:
	zp = m.G1
	km = 0
	if base.B2i32(zp == km)|base.B2i32(kl == km) != 0 {
		goto j3
	}
	ec = cg
j4:
	zs = m.G1
	if zs == 0 {
		goto j5
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	zE = m.G1
	if zE == 1 {
		d = x
		e = bn
		f = v
		g = bo
		h = X
		i = eb
		j = ad
		k = ay
		l = z
		n = 51
		goto a
	}
	ee = gx
	goto ev
jX:
	za = m.G2
	zb = m.G2
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	*(*int32)(unsafe.Add(a, uint32(za))) = zc - 12
	zd = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(zd)))
	ze = *(*int32)(unsafe.Add(a, uint32(gu)))
	zf = *(*int32)(unsafe.Add(a, uint32(gu)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	cg = ze
	gv = zf
	kk = zg
	goto jY
j6:
	zv = m.G2
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = kn
	zx = m.G2
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zx))) = zz + 4
	zA = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cg
	*(*int32)(unsafe.Add(a, uint32(gw)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = ch
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD + 12
	gx = 0
	goto R
jZ:
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk - 4
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	kl = zn
	goto j0
j1:
	if cg != 0 {
		ch = 0
		goto j2
	}
	gx = 1
	goto R
j3:
	kn = 0
	m.StepsLeft = b - 1
	zq = Fn8587(m, cg, gv, kn)
	a = m.M
	b = m.StepsLeft
	zr = m.G1
	if zr == 1 {
		goto j6
	}
	ec = zq
	goto j4
j5:
	if ec == 0 {
		ed = ch
		goto S
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ec+8)))
	if ko == 0 {
		ed = ch
		goto S
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	if zt&15 == 7 {
		ed = ch
		goto S
	}
	zu = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = int32(uint32(zu)>>20) & 1
S:
	gx = ed
	goto R
ew:
	kp = zF
	goto ex
eA:
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = bo
	ef = P + 32
	goto eB
eC:
	kq = 1
	m.StepsLeft = b - 1
	zI = Fn8594(m, X, 45, kq, ef)
	a = m.M
	b = m.StepsLeft
	zJ = m.G1
	if zJ == kq {
		d = x
		e = bn
		f = v
		g = ef
		h = X
		i = gy
		j = ad
		k = ay
		l = z
		n = 52
		goto a
	}
	kr = zI
	goto eD
eE:
	m.StepsLeft = b - 1
	zL = m.T0[v].(func(*base.Module, int32, int32) int32)(m, eg, ad)
	a = m.M
	b = m.StepsLeft
	zM = m.G1
	if zM == 1 {
		d = x
		e = bn
		f = v
		g = gz
		h = eg
		i = gA
		j = ad
		k = ay
		l = z
		n = 53
		goto a
	}
	ks = zL
	goto eF
eG:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(c == 54) != 0 {
		goto j7
	}
	gD = ci
j8:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(c == 55) != 0 {
		goto j9
	}
	kU = bp
ka:
	bq = gD
	at = kU
	goto eH
j7:
	gB = 0
	zP = m.G1
	if zP == 2 {
		goto kb
	}
	G = ci
	kv = gB
kc:
	zW = m.G1
	if zW == 2 {
		goto kd
	}
	kw = gB
ke:
	z3 = m.G1
	if z3 != 0 {
		goto kf
	}
	gC = base.B2i32(G == 0)
kg:
	z4 = m.G1
	if z4 == 0 {
		goto kh
	}
	Y = gC
	ky = gB
ki:
	z6 = m.G1
	if z6 == 0 {
		goto kj
	}
kk:
	Ad = m.G1
	kC = 0
	if base.B2i32(Ad == kC)|base.B2i32(kw == kC) != 0 {
		goto kl
	}
	kD = Y
km:
	Ag = m.G1
	if kD|Ag == 0 {
		ar = G
		goto d
	}
aL:
	Ah = m.G1
	if Ah == 0 {
		goto kn
	}
	kE = G
ko:
	ar = kE
d:
	Aj = m.G1
	if Aj == 0 {
		goto kp
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	At = m.G1
	if At == 1 {
		d = az
		e = ci
		f = bp
		g = eh
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 54
		goto a
	}
	gD = kG
	goto j8
kb:
	zQ = m.G2
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	*(*int32)(unsafe.Add(a, uint32(zQ))) = zS - 8
	zT = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = *(*int32)(unsafe.Add(a, uint32(ku)))
	zV = *(*int32)(unsafe.Add(a, uint32(ku)+4))
	G = zU
	kv = zV
	goto kc
kq:
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = 0
	Am = m.G2
	An = m.G2
	Ao = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(Am))) = Ao + 4
	Ap = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = G
	*(*int32)(unsafe.Add(a, uint32(kF)+4)) = Y
	Aq = m.G2
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = As + 8
	kG = 0
	goto aM
kd:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 4
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	kw = z2
	goto ke
kf:
	gC = kv
	goto kg
kh:
	if gC != 0 {
		ar = G
		goto d
	}
	if G&3 != 0 {
		ar = G
		goto d
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if z5&31 != 15 {
		ar = G
		goto d
	}
	kx = *(*int32)(unsafe.Add(a, uint32(G+16)))
	Y = kx
	ky = kx & 1
	goto ki
kj:
	if ky != 0 {
		goto aN
	}
	kz = Y & 2
	if Y == 0 {
		goto aO
	}
	if kz != 0 {
		goto aO
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch z7&31 - 10 {
	case 0:
		goto aN
	default:
	case 5:
		goto kr
	}
aO:
	Aa = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Aa&32 != 0 {
		goto aP
	}
	kA = 0
	if base.B2i32(kz == kA) == base.B2i32(Y == kA) {
		ar = G
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if kB == Ab {
		goto aP
	}
	Ac = *(*int32)(unsafe.Add(a, _consts[28]))
	if Ac == kB {
		ar = G
		goto d
	}
aP:
	goto kk
kr:
	z8 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if z8 != 3 {
		ar = G
		goto d
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if z9 == 3 {
		goto aL
	}
	ar = G
	goto d
aN:
	if Y == 3 {
		goto aL
	}
	ar = G
	goto d
kl:
	m.StepsLeft = b - 1
	Ae = Fn8592(m, Y, 3)
	a = m.M
	b = m.StepsLeft
	Af = m.G1
	if Af == 1 {
		goto kq
	}
	kD = Ae
	goto km
kn:
	Ai = *(*int32)(unsafe.Add(a, uint32(G+12)))
	kE = Ai
	goto ko
kp:
	kG = ar
	goto aM
j9:
	gE = 0
	Av = m.G1
	if Av == 2 {
		goto ks
	}
	H = bp
	kI = gE
kt:
	AC = m.G1
	if AC == 2 {
		goto ku
	}
	kJ = gE
kv:
	AJ = m.G1
	if AJ != 0 {
		goto kw
	}
	gF = base.B2i32(H == 0)
kx:
	AK = m.G1
	if AK == 0 {
		goto ky
	}
	Z = gF
	kL = gE
kz:
	AM = m.G1
	if AM == 0 {
		goto kA
	}
kB:
	AT = m.G1
	kP = 0
	if base.B2i32(AT == kP)|base.B2i32(kJ == kP) != 0 {
		goto kC
	}
	kQ = Z
kD:
	AW = m.G1
	if kQ|AW == 0 {
		as = H
		goto e
	}
aQ:
	AX = m.G1
	if AX == 0 {
		goto kE
	}
	kR = H
kF:
	as = kR
e:
	AZ = m.G1
	if AZ == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	A9 = m.G1
	if A9 == 1 {
		d = az
		e = gD
		f = bp
		g = eh
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 55
		goto a
	}
	kU = kT
	goto ka
ks:
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay - 8
	Az = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(Az)))
	AA = *(*int32)(unsafe.Add(a, uint32(kH)))
	AB = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	H = AA
	kI = AB
	goto kt
kH:
	A0 = m.G2
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	*(*int32)(unsafe.Add(a, uint32(A1))) = 0
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + 4
	A5 = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = H
	*(*int32)(unsafe.Add(a, uint32(kS)+4)) = Z
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 8
	kT = 0
	goto aR
ku:
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF - 4
	AG = m.G2
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	kJ = AI
	goto kv
kw:
	gF = kI
	goto kx
ky:
	if gF != 0 {
		as = H
		goto e
	}
	if H&3 != 0 {
		as = H
		goto e
	}
	AL = *(*int32)(unsafe.Add(a, uint32(H)))
	if AL&31 != 15 {
		as = H
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(H+16)))
	Z = kK
	kL = kK & 1
	goto kz
kA:
	if kL != 0 {
		goto aS
	}
	kM = Z & 2
	if Z == 0 {
		goto aT
	}
	if kM != 0 {
		goto aT
	}
	AN = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch AN&31 - 10 {
	case 0:
		goto aS
	default:
	case 5:
		goto kI
	}
aT:
	AQ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if AQ&32 != 0 {
		goto aU
	}
	kN = 0
	if base.B2i32(kM == kN) == base.B2i32(Z == kN) {
		as = H
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	AR = *(*int32)(unsafe.Add(a, _consts[9]))
	if kO == AR {
		goto aU
	}
	AS = *(*int32)(unsafe.Add(a, _consts[28]))
	if AS == kO {
		as = H
		goto e
	}
aU:
	goto kB
kI:
	AO = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if AO != 3 {
		as = H
		goto e
	}
	AP = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if AP == 3 {
		goto aQ
	}
	as = H
	goto e
aS:
	if Z == 3 {
		goto aQ
	}
	as = H
	goto e
kC:
	m.StepsLeft = b - 1
	AU = Fn8592(m, Z, 3)
	a = m.M
	b = m.StepsLeft
	AV = m.G1
	if AV == 1 {
		goto kH
	}
	kQ = AU
	goto kD
kE:
	AY = *(*int32)(unsafe.Add(a, uint32(H+12)))
	kR = AY
	goto kF
kG:
	kT = as
	goto aR
eI:
	if az == 0 {
		goto aV
	}
	if az&3 != 0 {
		goto aV
	}
	br = az + 4
z:
	Bb = *(*int32)(unsafe.Add(a, uint32(br)))
	au = Bb
	gG = br
	goto eJ
aV:
	switch az {
	case 0:
		br = 18731348
		goto z
	default:
	case 2:
		goto kJ
	case 6:
		goto kK
	}
	if az&1 != 0 {
		goto kL
	}
	kV = 18732892
kM:
	br = kV
	goto z
kK:
	br = 18731344
	goto z
kJ:
	br = 18731340
	goto z
kL:
	kV = 18731276
	goto kM
eK:
	kW = Bc
	goto eL
eM:
	Bd = m.G1
	if base.B2i32(Bd == 0)|base.B2i32(c == 56) != 0 {
		goto kN
	}
	gH = bq
kO:
	Bg = m.G1
	if Bg == 0 {
		aB = gH
		goto f
	}
	bs = gH
	goto eN
kN:
	m.StepsLeft = b - 1
	Be = Fn3460(m, au, bq, at)
	a = m.M
	b = m.StepsLeft
	Bf = m.G1
	if Bf == 1 {
		d = au
		e = bq
		f = at
		g = gG
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 56
		goto a
	}
	gH = Be
	goto kO
eO:
	ei = gG
	goto eP
eQ:
	kX = Bh
	goto eR
eS:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(c == 57) != 0 {
		goto kP
	}
	gI = bs
kQ:
	Bm = m.G1
	if Bm == 0 {
		aB = gI
		goto f
	}
	bt = gI
	goto eT
kP:
	m.StepsLeft = b - 1
	Bk = Fn3460(m, au, bs, at)
	a = m.M
	b = m.StepsLeft
	Bl = m.G1
	if Bl == 1 {
		d = au
		e = bs
		f = at
		g = ei
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 57
		goto a
	}
	gI = Bk
	goto kQ
eU:
	Bo = *(*int32)(unsafe.Add(a, uint32(bt)))
	ej = base.B2i32(Bo&31 == 14)
	goto eV
eW:
	kY = Bp
	goto eX
eY:
	Bq = m.G1
	if base.B2i32(Bq == 0)|base.B2i32(c == 58) != 0 {
		goto kR
	}
	gJ = bt
kS:
	Bt = m.G1
	if Bt == 0 {
		aB = gJ
		goto f
	}
	ek = gJ
	goto eZ
kR:
	m.StepsLeft = b - 1
	Br = Fn3460(m, au, bt, at)
	a = m.M
	b = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		d = au
		e = bt
		f = at
		g = ej
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 58
		goto a
	}
	gJ = Br
	goto kS
e0:
	Bv = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	Bw = *(*int32)(unsafe.Add(a, uint32(ek+16)))
	el = Bw
	em = Bv
	goto e1
e2:
	m.StepsLeft = b - 1
	By = Fn3466(m, el, at)
	a = m.M
	b = m.StepsLeft
	Bz = m.G1
	if Bz == 1 {
		d = au
		e = el
		f = at
		g = em
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 59
		goto a
	}
	en = By
	goto e3
e4:
	m.StepsLeft = b - 1
	BB = Fn3460(m, au, em, en)
	a = m.M
	b = m.StepsLeft
	BC = m.G1
	if BC == 1 {
		d = au
		e = en
		f = at
		g = em
		h = aI
		i = aJ
		j = aK
		k = aL
		l = aA
		n = 60
		goto a
	}
	kZ = BB
	goto e5
e6:
	m.G0 = P + 80
	m.StepsLeft = b
	return aB
}
func Fn4569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, gw, gx, gy, gz, gA, u, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, e, c, dq, dr, ds, dt, bW, du, dv, R, dw, N int32
	var O, gO, gP, gQ, gR, gS, gT, gU, f, gV, gW, P, bX, dx, aP, dy int32
	var gX, bY, dz, gY, ar, bZ, dA, gZ, aQ, b0, b1, g0, g1, dB, g2, g3 int32
	var g4, g5, dC, g6, dD, g7, b2, dE, dF, b3, g8, dG, b4, g9, dH, aR int32
	var b5, aS, ha, as, aT, hb, hc, at, aU, hd, he, dI, hf, hg, hh, hi int32
	var dJ, hj, dK, dL, b6, hk, hl, dM, b7, b8, hm, dN, hn, dO, b9, aV int32
	var aW, r, ca, v, au, aX, ho, cb, dP, cc, V, aY, hp, dQ, W, dR int32
	var cd, hq, S, hr, dS, hs, ht, av, hu, hv, dT, hw, hx, hy, hz, hA int32
	var aZ, dU, dV, dW, ce, ag, ah, hB, hC, a0, hD, a1, dX, X, cf, hE int32
	var hF, hG, a2, hH, hI, aw, hJ, hK, hL, dY, hM, hN, a3, hO, hP, ax int32
	var a4, hQ, cg, dZ, hR, d0, d1, Y, Z, aa, ai, d2, d3, ch, hS, hT int32
	var d4, J, a5, hU, hV, hW, a6, ab, hX, hY, hZ, aj, h0, h1, h2, h3 int32
	var h4, h5, ci, ay, h6, d5, a7, d6, d7, cj, ck, cl, h7, a8, cm, a9 int32
	var ba, bb, bc, bd, h8, d8, h9, d9, ea, ak, cn, ia, ib, ic, eb, ec int32
	var co, id, ie, T, cp, U, w, K, x, y, ig, be, ih, az, ii, ij int32
	var ik, ed, il, bf, im, in, bg, io, ip, iq, ir, is, it, cq, iu, iv int32
	var iw, ee, aA, ef, ix, iy, iz, iA, iB, iC, iD, bh, iE, iF, eg, cr int32
	var eh, iG, ei, ej, al, iH, iI, bi, iJ, ek, iK, iL, iM, bj, iN, el int32
	var iO, iP, iQ, cs, iR, iS, iT, ct, iU, cu, cv, iV, iW, iX, iY, iZ int32
	var i0, cw, i1, i2, i3, i4, i5, i6, i7, z, i8, i9, cx, ja, jb, jc int32
	var jd, je, em, jf, jg, en, eo, jh, ji, jj, jk, jl, jm, jn, cy, jo int32
	var ep, cz, bk, jp, eq, aB, er, jq, jr, aC, js, es, jt, ju, cA, et int32
	var eu, ev, jv, ew, ex, cB, jw, ey, bl, ez, jx, jy, bm, jz, eA, jA int32
	var jB, eB, eC, eD, eE, jC, jD, jE, jF, jG, jH, eF, jI, jJ, jK, jL int32
	var jM, jN, cC, jO, jP, jQ, jR, jS, eG, jT, jU, eH, eI, jV, jW, jX int32
	var jY, jZ, j0, j1, cD, j2, eJ, cE, bn, j3, eK, aD, eL, j4, j5, aE int32
	var j6, eM, j7, j8, cF, eN, eO, eP, j9, eQ, eR, cG, ka, eS, bo, eT int32
	var kb, kc, bp, kd, eU, ke, kf, eV, eW, eX, eY, kg, kh, ki, kj, kk int32
	var kl, eZ, km, kn, ko, kp, kq, e0, kr, e1, ks, bq, cH, e2, e3, e4 int32
	var e5, kt, cI, ku, e6, e7, e8, e9, kv, cJ, fa, kw, fb, kx, fc, am int32
	var L, ky, cK, kz, kA, kB, kC, kD, aF, kE, kF, kG, kH, kI, fd, d int32
	var fe, s, ff, kJ, kK, kL, kM, kN, kO, kP, t, kQ, cL, fg, cM, an int32
	var br, kR, fh, aG, fi, kS, kT, bs, kU, fj, kV, kW, bt, fk, fl, fm int32
	var fn, A, kX, kY, bu, kZ, fo, k0, k1, fp, bv, bw, k2, fq, k3, k4 int32
	var k5, fr, bx, I, k6, fs, k7, k8, k9, la, by, lb, lc, ld, le, bz int32
	var lf, lg, lh, li, bA, lj, lk, ll, lm, bB, ln, lo, lp, lq, bC, lr int32
	var ls, lt, bD, lu, ft, lv, lw, lx, ly, lz, fu, lA, lB, cN, fv, lC int32
	var lD, lE, lF, lG, lH, lI, fw, lJ, cO, lK, fx, fy, bE, fz, lL, lM int32
	var bF, lN, fA, lO, lP, fB, lQ, lR, lS, lT, lU, lV, fC, lW, lX, lY int32
	var lZ, l2, bG, l3, l4, l5, bH, l6, l7, l8, l9, ma, mb, cP, mc, md int32
	var me, fD, fE, ao, mf, mg, mh, mi, mj, mk, ml, fF, mm, mn, fG, cQ int32
	var Q, mo, mp, cR, fH, cS, fI, fJ, mq, aH, fK, mr, bI, cT, ms, mt int32
	var fL, mu, mv, mw, mx, fM, my, fN, mz, cU, fO, fP, mA, fQ, cV, mB int32
	var mC, cW, mD, fR, fS, mE, mF, mG, mH, mI, bJ, mJ, mK, mL, mM, cX int32
	var cY, cZ, fT, mN, mO, mP, mQ, mR, mS, mT, fU, mU, mV, aI, c0, c1 int32
	var mW, fV, c2, mX, mY, mZ, m0, m1, m2, m3, m4, m5, bK, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, c3, nh, ni, nj, nk, nl, fW, c4 int32
	var bL, fX, fY, fZ, nm, f0, f1, c5, ap, bM, nn, no, bN, np, nq, nr int32
	var c6, bO, ns, nt, nu, c7, nv, c8, nw, c9, nx, B, C, D, E, F int32
	var G, ny, nz, nA, nB, nC, nD, aJ, nE, nF, nG, nH, nI, f2, nJ, f3 int32
	var nK, nL, nM, nN, nO, nP, nQ, f4, nR, nS, nT, nU, nV, nW, nX, f5 int32
	var nY, f6, da, nZ, f7, f8, n0, n1, n2, n3, n4, n5, f9, n6, n7, n8 int32
	var n9, oa, ob, oc, od, bP, oe, of, db, og, ga, oh, ac, oi, oj, ok int32
	var ol, om, aK, on, dc, dd, oo, op, oq, or, os, ot, ou, ov, de, ow int32
	var gb, ox, oy, gc, oz, gd, oA, oB, oC, oD, oE, oF, ad, ae, af, oG int32
	var oH, df, oI, ge, oJ, aL, aq, oK, dg, dh, bQ, bR, bS, di, aM, oL int32
	var gf, gg, gh, gi, aN, bT, oM, oN, aO, oO, oP, oQ, gj, dj, gk, gl int32
	var dk, dl, dm, oR, oS, oT, dn, gm, oU, oV, oW, oX, oY, oZ, o0, o1 int32
	var gn, o2, o3, o4, o5, do, gp, gq, gr, gs, gt, gu, bU, dp, o6, o7 int32
	var bV, o8, o9, pa, gv, pb, g, h, i, j, k, l, n, o, p, pc int32
	var pd, pe, pf, pg, ph, H, pi, pj, pk int32
	_ = mX
	q = 0
	gw = m.G1
	if gw == 2 {
		goto G
	}
	e = l0
	c = l1
	dq = q
	dr = q
	ds = q
	dt = q
	bW = q
	du = q
	dv = q
	R = q
	dw = q
	N = q
	O = q
H:
	gO = m.G1
	if gO == 2 {
		goto I
	}
	f = q
J:
	gV = m.G1
	if gV == 0 {
		goto K
	}
	b9 = dq
	aV = dr
	aW = ds
	r = dt
	ca = bW
	v = du
	au = dv
	aX = dw
L:
	ho = m.G1
	if ho == 0 {
		goto M
	}
	cc = b9
	V = aV
	aY = ca
N:
	hp = m.G1
	if aY != 0 {
		goto O
	}
	dQ = 1
P:
	if dQ != 0 {
		goto Q
	}
	ce = cc
	ag = aW
	ah = aY
R:
	hB = m.G1
	if hB == 0 {
		goto S
	}
	a0 = V
T:
	hD = m.G1
	if hD == 0 {
		goto U
	}
	X = ce
	cf = a0
V:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
X:
	hG = m.G1
	if hG != 0 {
		goto Y
	}
	a2 = base.B2i32(c == 0)
Z:
	hH = m.G1
	if hH == 0 {
		goto aa
	}
	aw = a2
ab:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 4) != 0 {
		goto ac
	}
ad:
	hL = m.G1
	if hL == 0 {
		goto ae
	}
	dY = aw
af:
	hM = m.G1
	if hM == 0 {
		goto ag
	}
	a3 = dY
ah:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 5) != 0 {
		goto ai
	}
aj:
	ax = X
	a4 = a3
f:
	hQ = m.G1
	if hQ == 0 {
		goto ak
	}
	d0 = ax
	d1 = a4
	Y = R
	Z = O
al:
	aa = d0
	ai = d1
	d2 = ag
	d3 = ah
	ch = N
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = m.G1
	if hS == 0 {
		goto an
	}
	J = d2
	a5 = d3
ao:
	hU = m.G1
	if hU == 0 {
		goto ap
	}
	a6 = a5
	ab = ch
aq:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
as:
	hZ = m.G1
	if hZ != 0 {
		goto at
	}
	aj = base.B2i32(c == 0)
au:
	h0 = m.G1
	if h0 == 0 {
		goto av
	}
aw:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(f == 7) != 0 {
		goto ax
	}
ay:
	h3 = m.G1
	if h3 == 0 {
		goto az
	}
aA:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 8) != 0 {
		goto aB
	}
aC:
	ci = aj
	ay = ab
l:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	cj = aa
	ck = ai
	cl = ci
aE:
	h7 = m.G1
	if h7 == 0 {
		T = cj
		cp = ck
		U = J
		w = cl
		K = Y
		x = ay
		y = Z
		goto m
	}
	a8 = cj
	cm = ck
	a9 = J
	ba = cl
	bb = Y
	bc = ay
	bd = Z
aF:
	h8 = m.G1
	if h8 == 0 {
		goto aG
	}
	ak = a8
	cn = cm
aH:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 9) != 0 {
		goto aI
	}
aJ:
	ic = m.G1
	if ic == 0 {
		goto aK
	}
	co = cn
aL:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(f == 10) != 0 {
		goto aM
	}
aN:
	T = ak
	cp = co
	U = a9
	w = ba
	K = bb
	x = bc
	y = bd
m:
	ig = m.G1
	if ig != 0 {
		goto aO
	}
	be = base.B2i32(c == 0)
aP:
	ih = m.G1
	if ih == 0 {
		goto aQ
	}
	az = be
aR:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
aT:
	ik = m.G1
	if ik == 0 {
		goto aU
	}
	ed = az
aV:
	il = m.G1
	if il != 0 {
		goto aW
	}
	bf = v + 260
aX:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
aZ:
	bg = bf
a0:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(f == 13) != 0 {
		goto a1
	}
a2:
	i5 = m.G1
	if i5 == 0 {
		goto a3
	}
	z = bg
a4:
	i8 = m.G1
	if i8 == 0 {
		goto a5
	}
a6:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(f == 14) != 0 {
		goto a7
	}
a8:
	jM = m.G1
	if jM == 0 {
		goto a9
	}
ba:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 15) != 0 {
		goto bb
	}
n:
	kq = m.G1
	if kq == 0 {
		goto bc
	}
	am = T
	L = U
bd:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 16) != 0 {
		goto be
	}
bf:
	nI = m.G1
	if c != 0 {
		goto bg
	}
	f2 = 1
bh:
	if f2 == 0 {
		goto bi
	}
bj:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(f == 17) != 0 {
		goto bk
	}
bl:
	oc = m.G1
	if oc == 0 {
		goto bm
	}
	dd = am
bn:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(f == 18) != 0 {
		goto bo
	}
bp:
	ad = dd
	ae = z
	af = L
c:
	oG = m.G1
	if oG == 0 {
		goto bq
	}
	df = e
br:
	oI = m.G1
	if oI == 0 {
		goto bs
	}
	bQ = df
	bR = ad
	bS = ae
	di = af
	aM = K
bt:
	oL = m.G1
	if oL == 0 {
		goto bu
	}
	gg = bQ
	gh = di
bv:
	gi = gg
	aN = bR
	bT = gh
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = m.G1
	if oM == 0 {
		goto bx
	}
	aO = gi
by:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(f == 19) != 0 {
		goto bz
	}
bA:
	oQ = m.G1
	if oQ == 0 {
		goto bB
	}
	gk = aN
	gl = bT
bC:
	dk = aO
	dl = gk
	dm = gl
bD:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(f == 20) != 0 {
		goto bE
	}
bF:
	o5 = m.G1
	if o5 == 0 {
		goto bG
	}
	gr = dk
	gs = dl
	gt = dm
bH:
	gu = gr
	bU = gs
	dp = gt
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = m.G1
	if o6 == 0 {
		goto bJ
	}
	bV = gu
bK:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(f == 21) != 0 {
		goto bL
	}
bM:
	pa = m.G1
	if pa == 0 {
		goto bN
	}
g:
	pb = m.G1
	if pb == 0 {
		goto bO
	}
bP:
	m.StepsLeft = b
	return
G:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 52
	gA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(u)))
	gC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(u)+32))
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(u)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+44))
	gM = *(*int32)(unsafe.Add(a, uint32(u)+48))
	gN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = gB
	c = gN
	dq = gC
	dr = gD
	ds = gE
	dt = gF
	bW = gG
	du = gH
	dv = gI
	R = gJ
	dw = gK
	N = gL
	O = gM
	goto H
a:
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = p
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 4
	ph = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = o
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 52
	m.StepsLeft = b
	return
I:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	f = gU
	goto J
K:
	gW = m.G0
	P = gW - 16
	m.G0 = P
	bX = 0
	dx = *(*int32)(unsafe.Add(a, _consts[30]))
	if dx == bX {
		goto bQ
	}
	ar = dx
	bZ = bW
bR:
	dA = ar + 156
	if ar != 0 {
		goto bS
	}
bT:
	aQ = ar
	b0 = dA
	b1 = bZ
o:
	g0 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if g0 == 1 {
		goto bU
	}
bV:
	if aQ == 0 {
		goto bW
	}
	dC = aQ + 328
bX:
	g6 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = g6
bY:
	b2 = b0
	dE = b1
	dF = dD
bZ:
	*(*int32)(unsafe.Add(a, uint32(P))) = dF
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 0 {
		goto b0
	}
	dG = 0
b1:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+9)) = uint16(b4)
	*(*uint8)(unsafe.Add(a, uint32(P)+11)) = uint8(b4)
	g9 = dG & 1
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(g9)
	dH = *(*int32)(unsafe.Add(a, _consts[30]))
	if dH == b4 {
		goto b2
	}
	as = dH
	aT = b3
b3:
	if as == 0 {
		at = as
		aU = aT
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, _consts[32]))
	if hb != 0 {
		at = as
		aU = aT
		goto d
	}
	hc = *(*int32)(unsafe.Add(a, uint32(as+328)))
	dL = aT
	b6 = hc
b4:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b6+16))))
	if hk&64 != 0 {
		goto b5
	}
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dM
	b7 = dM
b6:
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if b8 != 0 {
		goto b7
	}
	dN = 0
b8:
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	dO = hn & 128
	if c != 0 {
		goto b9
	}
ca:
	b9 = b8
	aV = base.B2i32(dO == 0)
	aW = dL
	r = P
	ca = dE
	v = dN
	au = dO
	aX = b7
	goto L
cb:
	g7 = *(*int32)(unsafe.Add(a, uint32(ar+328)))
	b2 = dA
	dE = bZ
	dF = g7
	goto bZ
bQ:
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	dy = 156
	gX = base.B2i32(aP == 0)
	if aP == 0 {
		aQ = bX
		b0 = dy
		b1 = gX
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	dz = base.B2i32(bY == 0)
	if bY == 0 {
		aQ = bX
		b0 = dy
		b1 = dz
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	ar = gY
	bZ = dz
	goto bR
bS:
	gZ = *(*int32)(unsafe.Add(a, _consts[32]))
	if gZ == 0 {
		goto cb
	}
	goto bT
bU:
	g1 = *(*int32)(unsafe.Add(a, _consts[33]))
	dB = g1 + 616
	g2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if g2 != 0 {
		dC = dB
		goto bX
	}
	goto bV
bW:
	g3 = *(*int32)(unsafe.Add(a, _consts[33]))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+32)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+328)))
	dD = g5
	goto bY
b0:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+8))))
	dG = g8
	goto b1
d:
	hd = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if hd == 1 {
		goto cc
	}
cd:
	if at == 0 {
		goto ce
	}
	dJ = at + 328
cf:
	hj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = hj
cg:
	dL = aU
	b6 = dK
	goto b4
b2:
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aR
	b5 = 0
	if aR == b5 {
		at = b5
		aU = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if aS == 0 {
		at = b5
		aU = aS
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	as = ha
	aT = aS
	goto b3
cc:
	he = *(*int32)(unsafe.Add(a, _consts[33]))
	dI = he + 616
	hf = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hf != 0 {
		dJ = dI
		goto cf
	}
	goto cd
ce:
	hg = *(*int32)(unsafe.Add(a, _consts[33]))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+32)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh+328)))
	dK = hi
	goto cg
b5:
	hl = *(*int32)(unsafe.Add(a, uint32(b6+1348)))
	b7 = hl
	goto b6
b7:
	hm = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	dN = hm
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16820578
	goto ca
M:
	if aV != 0 {
		a8 = b9
		cm = aV
		a9 = aW
		ba = ca
		bb = R
		bc = N
		bd = O
		goto aF
	}
	cb = v + 8
	dP = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dP
	V = cb
	aY = base.B2i32(dP == cb)
	goto N
O:
	dQ = hp
	goto P
Q:
	W = cc
	dR = aW
	cd = aY
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq != 0 {
		goto ci
	}
	S = W - 268
cj:
	hr = m.G1
	dS = 0
	if base.B2i32(hr == dS)|base.B2i32(f == dS) != 0 {
		goto ck
	}
cl:
	ht = m.G1
	if ht != 0 {
		goto cm
	}
	av = base.B2i32(c == 0)
cn:
	hu = m.G1
	if hu == 0 {
		goto co
	}
cp:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(f == 1) != 0 {
		goto cq
	}
cr:
	hx = m.G1
	if hx == 0 {
		goto cs
	}
ct:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 2) != 0 {
		goto cu
	}
p:
	hA = m.G1
	if hA == 0 {
		goto cv
	}
	dV = W
	dW = av
cw:
	ce = dV
	ag = S
	ah = dW
	goto R
ci:
	S = dR
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn6584(m, r, S)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = e
		h = W
		i = V
		j = S
		k = cd
		l = R
		n = N
		o = O
		p = 0
		goto a
	}
	goto cl
cm:
	av = cd
	goto cn
co:
	if av != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16805162
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn4505(m, S)
	a = m.M
	b = m.StepsLeft
	dT = 1
	hw = m.G1
	if hw == dT {
		g = e
		h = W
		i = V
		j = S
		k = av
		l = R
		n = N
		o = O
		p = dT
		goto a
	}
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16820578
	goto p
cu:
	m.StepsLeft = b - 1
	Fn4505(m, S)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		g = e
		h = W
		i = V
		j = S
		k = av
		l = R
		n = N
		o = O
		p = 2
		goto a
	}
	goto p
cv:
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	dU = base.B2i32(aZ != V)
	if aZ != V {
		W = aZ
		dR = S
		cd = dU
		goto ch
	}
	dV = aZ
	dW = dU
	goto cw
S:
	hC = *(*int32)(unsafe.Add(a, uint32(v+24)))
	a0 = hC
	goto T
U:
	if a0 != 0 {
		ax = ce
		a4 = a0
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+32)))
	dX = base.B2i32(a1 == 0)
	if a1 == 0 {
		ax = a1
		a4 = dX
		goto f
	}
	X = a1
	cf = dX
	goto V
W:
	m.StepsLeft = b - 1
	Fn6584(m, r, X)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		g = e
		h = X
		i = cf
		j = ag
		k = ah
		l = R
		n = N
		o = O
		p = 3
		goto a
	}
	goto X
Y:
	a2 = cf
	goto Z
aa:
	if a2 != 0 {
		dY = a2
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16805162
	hI = *(*int32)(unsafe.Add(a, uint32(v+32)))
	aw = hI
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4505(m, aw)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = e
		h = X
		i = aw
		j = ag
		k = ah
		l = R
		n = N
		o = O
		p = 4
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16820578
	ax = X
	a4 = aw
	goto f
ag:
	hN = *(*int32)(unsafe.Add(a, uint32(v+32)))
	a3 = hN
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4505(m, a3)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		g = e
		h = X
		i = a3
		j = ag
		k = ah
		l = R
		n = N
		o = O
		p = 5
		goto a
	}
	goto aj
ak:
	cg = v + 584
	dZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	hR = base.B2i32(dZ == 0)
	if dZ == 0 {
		T = ax
		cp = hR
		U = ag
		w = ah
		K = cg
		x = N
		y = O
		goto m
	}
	d0 = 8
	d1 = 0
	Y = cg
	Z = v + 580
	goto al
an:
	hT = *(*int32)(unsafe.Add(a, uint32(Z)))
	d4 = *(*int32)(unsafe.Add(a, uint32(hT+aa)))
	J = d4
	a5 = base.B2i32(d4 == 0)
	goto ao
ap:
	if a5 != 0 {
		ci = a5
		ay = ch
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(J+132)))
	hW = *(*int32)(unsafe.Add(a, uint32(J+128)))
	a6 = hW
	ab = hV
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4493(m, ab, a6)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		g = e
		h = aa
		i = ai
		j = J
		k = a6
		l = Y
		n = ab
		o = Z
		p = 6
		goto a
	}
	goto as
at:
	aj = a6
	goto au
av:
	if aj != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16805162
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4505(m, J)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		g = e
		h = aa
		i = ai
		j = J
		k = aj
		l = Y
		n = ab
		o = Z
		p = 7
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16820578
	ci = aj
	ay = ab
	goto l
aB:
	m.StepsLeft = b - 1
	Fn4505(m, J)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		g = e
		h = aa
		i = ai
		j = J
		k = aj
		l = Y
		n = ab
		o = Z
		p = 8
		goto a
	}
	goto aC
aD:
	d5 = aa + 12
	a7 = ai + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d7 = base.B2i32(uint32(a7) < uint32(d6))
	if uint32(a7) < uint32(d6) {
		aa = d5
		ai = a7
		d2 = J
		d3 = d7
		ch = ay
		goto am
	}
	cj = d5
	ck = a7
	cl = d7
	goto aE
aG:
	if a8 != 0 {
		goto cx
	}
	d9 = cm
	ea = 0
cy:
	ak = ea
	cn = d9
	goto aH
cx:
	d8 = a8 + 12
	h9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = d8
	ea = h9
	goto cy
aI:
	m.StepsLeft = b - 1
	Fn6584(m, r, ak)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		g = e
		h = ak
		i = cn
		j = a9
		k = ba
		l = bb
		n = bc
		o = bd
		p = 9
		goto a
	}
	goto aJ
aK:
	eb = 0
	ec = base.B2i32(c == eb)
	if ec == eb {
		goto cz
	}
cA:
	co = ec
	goto aL
cz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16805162
	goto cA
aM:
	m.StepsLeft = b - 1
	Fn4505(m, ak)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		g = e
		h = ak
		i = co
		j = a9
		k = ba
		l = bb
		n = bc
		o = bd
		p = 10
		goto a
	}
	goto aN
aO:
	be = cp
	goto aP
aQ:
	if be != 0 {
		ed = be
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16786457
	az = v + 260
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4492(m, az)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		g = e
		h = T
		i = az
		j = U
		k = w
		l = K
		n = x
		o = y
		p = 11
		goto a
	}
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16834365
	bg = az
	goto a0
aW:
	bf = ed
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4492(m, bf)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		g = e
		h = T
		i = bf
		j = U
		k = w
		l = K
		n = x
		o = y
		p = 12
		goto a
	}
	goto aZ
a1:
	ip = m.G1
	if ip == 2 {
		goto cB
	}
	ee = q
	aA = r
	ef = q
cC:
	ix = m.G1
	if ix == 2 {
		goto cD
	}
	bh = q
cE:
	iE = m.G1
	if iE == 0 {
		goto cF
	}
	cr = ee
	eh = ef
cG:
	iG = m.G1
	if cr != 0 {
		goto cH
	}
	ei = 1
cI:
	if ei != 0 {
		goto cJ
	}
q:
	i4 = m.G1
	if i4 == 1 {
		g = e
		h = T
		i = bg
		j = U
		k = w
		l = K
		n = x
		o = y
		p = 13
		goto a
	}
	goto a2
cB:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cq)))
	iv = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	ee = iv
	aA = iu
	ef = iw
	goto cC
h:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = cv
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aA
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = al
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	goto q
cD:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	bh = iD
	goto cE
cF:
	iF = 18697600
	eg = *(*int32)(unsafe.Add(a, _consts[34]))
	cr = base.B2i32(eg == iF)
	eh = eg
	goto cG
cH:
	ei = iG
	goto cI
cJ:
	ej = cr
	al = eh
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto cL
	}
	bi = ej
cM:
	iJ = m.G1
	ek = 0
	if base.B2i32(iJ == ek)|base.B2i32(bh == ek) != 0 {
		goto cN
	}
cO:
	iL = m.G1
	if iL == 0 {
		goto cP
	}
	bj = bi
cQ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bh == 1) != 0 {
		goto cR
	}
cS:
	iP = m.G1
	if iP == 0 {
		goto cT
	}
	cs = bj
cU:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(bh == 2) != 0 {
		goto cV
	}
cW:
	iT = m.G1
	if iT == 0 {
		goto cX
	}
cY:
	goto q
cL:
	iI = *(*int32)(unsafe.Add(a, uint32(al+12)))
	bi = iI
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn4484(m, aA, bi)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		cu = bi
		cv = 0
		goto h
	}
	goto cO
cP:
	iM = *(*int32)(unsafe.Add(a, uint32(al+16)))
	bj = iM
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn4484(m, aA, bj)
	a = m.M
	b = m.StepsLeft
	el = 1
	iO = m.G1
	if iO == el {
		cu = bj
		cv = el
		goto h
	}
	goto cS
cT:
	iQ = *(*int32)(unsafe.Add(a, uint32(al+32)))
	cs = iQ
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn4484(m, aA, cs)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		cu = cs
		cv = 2
		goto h
	}
	goto cW
cX:
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	iU = base.B2i32(ct != 18697600)
	if ct != 18697600 {
		ej = iU
		al = ct
		goto cK
	}
	goto cY
a3:
	if au == 0 {
		goto cZ
	}
c0:
	z = base.B2i32(c == 0)
	goto a4
cZ:
	i6 = *(*int32)(unsafe.Add(a, uint32(v+32)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+328)))
	if i7 != e {
		ad = T
		ae = bg
		af = U
		goto c
	}
	goto c0
a5:
	if z != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16906575
	goto a6
a7:
	cx = 0
	ja = m.G1
	if ja == 2 {
		goto c1
	}
	en = cx
	eo = cx
c2:
	jh = m.G1
	if jh == 2 {
		goto c3
	}
	cy = cx
c4:
	jo = m.G1
	if jo == 0 {
		goto c5
	}
	cz = en
	bk = eo
c6:
	jp = m.G1
	if bk != 0 {
		goto c7
	}
	eq = 1
c8:
	if eq != 0 {
		goto c9
	}
	eu = cz
	ev = bk
da:
	jv = m.G1
	if jv == 0 {
		goto db
	}
	ex = eu
	cB = ev
dc:
	jw = m.G1
	if cB != 0 {
		goto dd
	}
	ey = 1
de:
	if ey != 0 {
		goto df
	}
r:
	jL = m.G1
	if jL == 1 {
		g = e
		h = T
		i = z
		j = U
		k = w
		l = K
		n = x
		o = y
		p = 14
		goto a
	}
	goto a8
c1:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 8
	je = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(em)))
	jg = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = jg
	eo = jf
	goto c2
s:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = eE
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eD
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = eC
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 8
	goto r
c3:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	cy = jn
	goto c4
c5:
	ep = *(*int32)(unsafe.Add(a, _consts[35]))
	cz = ep
	bk = base.B2i32(ep == 0)
	goto c6
c7:
	eq = jp
	goto c8
c9:
	aB = cz
	er = bk
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = m.G1
	if jq == 0 {
		goto dh
	}
	aC = er
di:
	js = m.G1
	es = 0
	if base.B2i32(js == es)|base.B2i32(cy == es) != 0 {
		goto dj
	}
dk:
	ju = m.G1
	if ju == 0 {
		goto dl
	}
	et = aB
dm:
	eu = et
	ev = aC
	goto da
dh:
	jr = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = jr
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4483(m, aC)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		eC = aB
		eD = aC
		eE = 0
		goto s
	}
	goto dk
dl:
	cA = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if cA != 0 {
		aB = cA
		er = aC
		goto dg
	}
	et = cA
	goto dm
db:
	ew = *(*int32)(unsafe.Add(a, _consts[36]))
	ex = ew
	cB = base.B2i32(ew == 0)
	goto dc
dd:
	ey = jw
	goto de
df:
	bl = ex
	ez = cB
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto do
	}
	bm = ez
dp:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(cy == 1) != 0 {
		goto dq
	}
dr:
	jB = m.G1
	if jB == 0 {
		goto ds
	}
dt:
	goto r
do:
	jy = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	bm = jy
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn4483(m, bm)
	a = m.M
	b = m.StepsLeft
	eA = 1
	jA = m.G1
	if jA == eA {
		eC = bl
		eD = bm
		eE = eA
		goto s
	}
	goto dr
ds:
	eB = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if eB != 0 {
		bl = eB
		ez = bm
		goto dn
	}
	goto dt
a9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16846674
	goto n
bb:
	cC = 0
	jO = m.G1
	if jO == 2 {
		goto du
	}
	eH = cC
	eI = cC
dv:
	jV = m.G1
	if jV == 2 {
		goto dw
	}
	cD = cC
dx:
	j2 = m.G1
	if j2 == 0 {
		goto dy
	}
	cE = eH
	bn = eI
dz:
	j3 = m.G1
	if bn != 0 {
		goto dA
	}
	eK = 1
dB:
	if eK != 0 {
		goto dC
	}
	eO = cE
	eP = bn
dD:
	j9 = m.G1
	if j9 == 0 {
		goto dE
	}
	eR = eO
	cG = eP
dF:
	ka = m.G1
	if cG != 0 {
		goto dG
	}
	eS = 1
dH:
	if eS != 0 {
		goto dI
	}
t:
	kp = m.G1
	if kp == 1 {
		g = e
		h = T
		i = z
		j = U
		k = w
		l = K
		n = x
		o = y
		p = 15
		goto a
	}
	goto n
du:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 8
	jS = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(eG)))
	jU = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = jU
	eI = jT
	goto dv
u:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = eY
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = eX
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = eW
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 8
	goto t
dw:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	cD = j1
	goto dx
dy:
	eJ = *(*int32)(unsafe.Add(a, _consts[35]))
	cE = eJ
	bn = base.B2i32(eJ == 0)
	goto dz
dA:
	eK = j3
	goto dB
dC:
	aD = cE
	eL = bn
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = m.G1
	if j4 == 0 {
		goto dK
	}
	aE = eL
dL:
	j6 = m.G1
	eM = 0
	if base.B2i32(j6 == eM)|base.B2i32(cD == eM) != 0 {
		goto dM
	}
dN:
	j8 = m.G1
	if j8 == 0 {
		goto dO
	}
	eN = aD
dP:
	eO = eN
	eP = aE
	goto dD
dK:
	j5 = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aE = j5
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn4483(m, aE)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		eW = aD
		eX = aE
		eY = 0
		goto u
	}
	goto dN
dO:
	cF = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if cF != 0 {
		aD = cF
		eL = aE
		goto dJ
	}
	eN = cF
	goto dP
dE:
	eQ = *(*int32)(unsafe.Add(a, _consts[36]))
	eR = eQ
	cG = base.B2i32(eQ == 0)
	goto dF
dG:
	eS = ka
	goto dH
dI:
	bo = eR
	eT = cG
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = m.G1
	if kb == 0 {
		goto dR
	}
	bp = eT
dS:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(cD == 1) != 0 {
		goto dT
	}
dU:
	kf = m.G1
	if kf == 0 {
		goto dV
	}
dW:
	goto t
dR:
	kc = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	bp = kc
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn4483(m, bp)
	a = m.M
	b = m.StepsLeft
	eU = 1
	ke = m.G1
	if ke == eU {
		eW = bo
		eX = bp
		eY = eU
		goto u
	}
	goto dU
dV:
	eV = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	if eV != 0 {
		bo = eV
		eT = bp
		goto dQ
	}
	goto dW
bc:
	e0 = 0
	kr = *(*int32)(unsafe.Add(a, _consts[30]))
	e1 = au | kr
	if e1 == e0 {
		goto dX
	}
	fc = e0
dY:
	am = fc
	L = base.B2i32(e1 == 0)
	goto bd
dX:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ks = m.G0
	bq = ks - 16
	m.G0 = bq
	cH = *(*int32)(unsafe.Add(a, _consts[33]))
	e2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e2 != 0 {
		cI = e2
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = e3
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(e3+28)))
	if e5 == e4 {
		cI = e4
		goto v
	}
	kt = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	cI = kt
v:
	ku = *(*int32)(unsafe.Add(a, uint32(cH+44)))
	if cI != ku {
		goto dZ
	}
d0:
	fa = cH + 48
	kw = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kw + 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	*(*int32)(unsafe.Add(a, uint32(r+12))) = fb
	m.G0 = bq + 16
	kx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fc = kx
	goto dY
dZ:
	e6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if e6 != 0 {
		cJ = e6
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = e7
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(e7+28)))
	if e9 == e8 {
		cJ = e8
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(e9+12)))
	cJ = kv
w:
	*(*int32)(unsafe.Add(a, uint32(cH+44))) = cJ
	goto d0
be:
	cK = 0
	kz = m.G1
	if kz == 2 {
		goto d1
	}
	fd = cK
	d = v
	fe = cK
	s = q
	ff = q
d2:
	kJ = m.G1
	if kJ == 2 {
		goto d3
	}
	t = cK
d4:
	kQ = m.G1
	if kQ == 0 {
		goto d5
	}
	cM = fd
	an = fe
	br = ff
d6:
	kR = m.G1
	if br != 0 {
		goto d7
	}
	fh = 1
d8:
	if fh != 0 {
		goto d9
	}
	fn = cM
	A = br
ea:
	kX = m.G1
	if kX == 0 {
		goto eb
	}
	bu = fn
ec:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(t == 1) != 0 {
		goto ed
	}
ee:
	k1 = m.G1
	if k1 == 0 {
		goto ef
	}
	bv = bu
	bw = an
eg:
	k2 = m.G1
	if bw != 0 {
		goto eh
	}
	fq = 1
ei:
	if fq != 0 {
		goto ej
	}
ek:
	k5 = m.G1
	if k5 == 0 {
		goto el
	}
	bx = bv
	I = bw
em:
	k6 = m.G1
	if I != 0 {
		goto en
	}
	fs = 1
eo:
	if fs != 0 {
		goto ep
	}
eq:
	k9 = m.G1
	if k9 == 0 {
		goto er
	}
	by = bx
es:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(t == 4) != 0 {
		goto et
	}
eu:
	ld = m.G1
	if ld == 0 {
		goto ev
	}
	bz = by
ew:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(t == 5) != 0 {
		goto ex
	}
ey:
	lh = m.G1
	if lh == 0 {
		goto ez
	}
	bA = bz
eA:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(t == 6) != 0 {
		goto eB
	}
eC:
	ll = m.G1
	if ll == 0 {
		goto eD
	}
	bB = bA
eE:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(t == 7) != 0 {
		goto eF
	}
eG:
	lp = m.G1
	if lp == 0 {
		goto eH
	}
	bC = bB
eI:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(t == 8) != 0 {
		goto eJ
	}
eK:
	lt = m.G1
	if lt != 0 {
		goto eL
	}
	bD = d + 520
eM:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(t == 9) != 0 {
		goto eN
	}
eO:
	l2 = m.G1
	if l2 != 0 {
		goto eP
	}
	bG = d + 652
eQ:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(t == 10) != 0 {
		goto eR
	}
eS:
	l5 = m.G1
	if l5 != 0 {
		goto eT
	}
	bH = d + 668
eU:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(t == 11) != 0 {
		goto eV
	}
eW:
	nl = m.G1
	if nl == 0 {
		goto eX
	}
	fW = bH
	c4 = A
eY:
	bL = fW
	fX = d
	fY = I
	fZ = s
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = m.G1
	if nm == 0 {
		goto e0
	}
	c5 = fX
	ap = fY
	bM = fZ
e1:
	nn = m.G1
	if nn == 0 {
		goto e2
	}
	bN = bM
e3:
	np = m.G1
	if np == 0 {
		goto e4
	}
	bO = bN
e5:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(t == 12) != 0 {
		goto e6
	}
e7:
	nu = m.G1
	if nu == 0 {
		c8 = bO
		goto x
	}
	c7 = bO
y:
	nv = m.G1
	if nv == 0 {
		goto e8
	}
e9:
	c8 = c7
x:
	nw = m.G1
	if nw == 0 {
		goto fa
	}
i:
	nH = m.G1
	if nH == 1 {
		g = e
		h = am
		i = z
		j = L
		k = w
		l = K
		n = x
		o = y
		p = 16
		goto a
	}
	goto bf
d1:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 20
	kD = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(aF)))
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	fd = kF
	d = kE
	fe = kG
	s = kI
	ff = kH
	goto d2
b:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = G
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = E
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	goto i
d3:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	t = kP
	goto d4
d5:
	if d == 0 {
		goto i
	}
	cL = d + 8
	fg = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = fg
	an = cL
	br = base.B2i32(fg == cL)
	goto d6
d7:
	fh = kR
	goto d8
d9:
	aG = cM
	fi = br
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = m.G1
	if kS == 0 {
		goto fc
	}
	bs = fi
fd:
	kU = m.G1
	fj = 0
	if base.B2i32(kU == fj)|base.B2i32(t == fj) != 0 {
		goto fe
	}
ff:
	kW = m.G1
	if kW == 0 {
		goto fg
	}
	fl = aG
	fm = bs
fh:
	fn = fl
	A = fm
	goto ea
fc:
	kT = *(*int32)(unsafe.Add(a, uint32(aG-268)))
	bs = kT
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4483(m, bs)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		B = aG
		C = d
		D = an
		E = s
		F = bs
		G = 0
		goto b
	}
	goto ff
fg:
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	fk = base.B2i32(an != bt)
	if an != bt {
		aG = bt
		fi = fk
		goto fb
	}
	fl = bt
	fm = fk
	goto fh
eb:
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = kY
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn4480(m, bu)
	a = m.M
	b = m.StepsLeft
	fo = 1
	k0 = m.G1
	if k0 == fo {
		B = bu
		C = d
		D = an
		E = s
		F = A
		G = fo
		goto b
	}
	goto ee
ef:
	fp = *(*int32)(unsafe.Add(a, uint32(d+228)))
	bv = fp
	bw = base.B2i32(fp == 0)
	goto eg
eh:
	fq = k2
	goto ei
ej:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(t == 2) != 0 {
		goto fi
	}
fj:
	goto ek
fi:
	m.StepsLeft = b - 1
	Fn3326(m, bv)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		B = bv
		C = d
		D = bw
		E = s
		F = A
		G = 2
		goto b
	}
	goto fj
el:
	fr = *(*int32)(unsafe.Add(a, uint32(d+232)))
	bx = fr
	I = base.B2i32(fr == 0)
	goto em
en:
	fs = k6
	goto eo
ep:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(t == 3) != 0 {
		goto fk
	}
fl:
	goto eq
fk:
	m.StepsLeft = b - 1
	Fn3326(m, bx)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		B = bx
		C = d
		D = I
		E = s
		F = A
		G = 3
		goto b
	}
	goto fl
er:
	la = *(*int32)(unsafe.Add(a, uint32(d+552)))
	by = la
	goto es
et:
	m.StepsLeft = b - 1
	Fn4480(m, by)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		B = by
		C = d
		D = I
		E = s
		F = A
		G = 4
		goto b
	}
	goto eu
ev:
	le = *(*int32)(unsafe.Add(a, uint32(d+560)))
	bz = le
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn4480(m, bz)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		B = bz
		C = d
		D = I
		E = s
		F = A
		G = 5
		goto b
	}
	goto ey
ez:
	li = *(*int32)(unsafe.Add(a, uint32(d+564)))
	bA = li
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn4480(m, bA)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		B = bA
		C = d
		D = I
		E = s
		F = A
		G = 6
		goto b
	}
	goto eC
eD:
	lm = *(*int32)(unsafe.Add(a, uint32(d+568)))
	bB = lm
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn4480(m, bB)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		B = bB
		C = d
		D = I
		E = s
		F = A
		G = 7
		goto b
	}
	goto eG
eH:
	lq = *(*int32)(unsafe.Add(a, uint32(d+716)))
	bC = lq
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn4480(m, bC)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		B = bC
		C = d
		D = I
		E = s
		F = A
		G = 8
		goto b
	}
	goto eK
eL:
	bD = bC
	goto eM
eN:
	ft = 0
	lv = m.G1
	if lv == 2 {
		goto fm
	}
	cN = bD
	fv = ft
fn:
	lC = m.G1
	if lC == 2 {
		goto fo
	}
	fw = ft
fp:
	lJ = m.G1
	if lJ == 0 {
		goto fq
	}
	fx = cN
	fy = fv
fr:
	bE = fx
	fz = fy
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = m.G1
	if lL == 0 {
		goto ft
	}
	bF = fz
fu:
	lN = m.G1
	fA = 0
	if base.B2i32(lN == fA)|base.B2i32(fw == fA) != 0 {
		goto fv
	}
fw:
	lP = m.G1
	if lP == 0 {
		goto fx
	}
j:
	lZ = m.G1
	if lZ == 1 {
		B = bD
		C = d
		D = I
		E = s
		F = A
		G = 9
		goto b
	}
	goto eO
fm:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 8
	lz = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(fu)))
	lB = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	cN = lA
	fv = lB
	goto fn
fy:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = 0
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bE
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = bF
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 8
	goto j
fo:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fw = lI
	goto fp
fq:
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	lK = base.B2i32(cO == 0)
	if cO == 0 {
		goto j
	}
	fx = cO
	fy = lK
	goto fr
ft:
	lM = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = lM
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn4483(m, bF)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto fy
	}
	goto fw
fx:
	fB = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	if fB != 0 {
		bE = fB
		fz = bF
		goto fs
	}
	goto j
eP:
	bG = bD
	goto eQ
eR:
	m.StepsLeft = b - 1
	Fn7948(m, bG, 4742, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		B = bG
		C = d
		D = I
		E = s
		F = A
		G = 10
		goto b
	}
	goto eS
eT:
	bH = bG
	goto eU
eV:
	l7 = m.G1
	if l7 == 2 {
		goto fz
	}
	fD = q
	fE = q
	ao = bH
fA:
	mf = m.G1
	if mf == 2 {
		goto fB
	}
	fF = q
fC:
	mm = m.G1
	if mm == 0 {
		goto fD
	}
	cQ = fD
	Q = fE
fE:
	mo = m.G1
	if mo == 0 {
		goto fF
	}
	cW = cQ
fG:
	mD = m.G1
	fR = 0
	if base.B2i32(mD == fR)|base.B2i32(fF == fR) != 0 {
		goto fH
	}
e:
	na = m.G1
	if na == 0 {
		goto fI
	}
z:
	nk = m.G1
	if nk == 1 {
		B = bH
		C = d
		D = I
		E = s
		F = A
		G = 11
		goto b
	}
	goto eW
fz:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 12
	mb = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(mb)))
	mc = *(*int32)(unsafe.Add(a, uint32(cP)))
	md = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	me = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	fD = me
	fE = md
	ao = mc
	goto fA
fJ:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ao
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = cW
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 12
	goto z
fB:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	fF = ml
	goto fC
fD:
	mn = m.G0
	fG = mn - 16
	m.G0 = fG
	cQ = base.B2i32(ao == 0)
	Q = fG
	goto fE
fF:
	if cQ != 0 {
		goto e
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if mp == 0 {
		goto e
	}
	cR = 0
	fH = *(*int32)(unsafe.Add(a, _consts[30]))
	if fH == cR {
		goto fK
	}
	aH = fH
fL:
	fK = aH + 156
	if aH != 0 {
		goto fM
	}
fN:
	bI = aH
	cT = fK
A:
	ms = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if ms == 1 {
		goto fO
	}
fP:
	if bI == 0 {
		goto fQ
	}
	fM = bI + 328
fR:
	my = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = my
fS:
	cU = cT
	fO = fN
fT:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cU
	fP = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fP != 0 {
		goto fU
	}
	fQ = 0
fV:
	cV = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+13)) = uint16(cV)
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(cV)
	mB = fQ & 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(mB)
	mC = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if mC == cV {
		goto e
	}
	cW = Q + 4
	goto fG
fW:
	mz = *(*int32)(unsafe.Add(a, uint32(aH+328)))
	cU = fK
	fO = mz
	goto fT
fK:
	cS = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cS
	fI = 156
	if cS == 0 {
		bI = cR
		cT = fI
		goto A
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	if fJ == 0 {
		bI = cR
		cT = fI
		goto A
	}
	mq = *(*int32)(unsafe.Add(a, uint32(fJ+12)))
	aH = mq
	goto fL
fM:
	mr = *(*int32)(unsafe.Add(a, _consts[32]))
	if mr == 0 {
		goto fW
	}
	goto fN
fO:
	mt = *(*int32)(unsafe.Add(a, _consts[33]))
	fL = mt + 616
	mu = *(*int32)(unsafe.Add(a, uint32(fL)))
	if mu != 0 {
		fM = fL
		goto fR
	}
	goto fP
fQ:
	mv = *(*int32)(unsafe.Add(a, _consts[33]))
	mw = *(*int32)(unsafe.Add(a, uint32(mv+32)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw+328)))
	fN = mx
	goto fS
fU:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(fP+8))))
	fQ = mA
	goto fV
fH:
	fS = 0
	mE = m.G1
	if mE == 2 {
		goto fX
	}
	cX = ao
	cY = 2514
	cZ = cW
	fT = fS
fY:
	mN = m.G1
	if mN == 2 {
		goto fZ
	}
	fU = fS
f0:
	mU = m.G1
	if mU == 0 {
		goto f1
	}
	c0 = cY
	c1 = fT
f2:
	mW = m.G1
	fV = 0
	if base.B2i32(mW == fV)|base.B2i32(fU == fV) != 0 {
		goto f3
	}
f4:
	mZ = m.G1
	if mZ == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m9 = m.G1
	if m9 == 1 {
		goto fJ
	}
	goto e
fX:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 16
	mI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	mK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	cX = mJ
	cY = mK
	cZ = mL
	fT = mM
	goto fY
f6:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = c2
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = c1
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	goto B
fZ:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	fU = mT
	goto f0
f1:
	mV = m.G0
	aI = mV - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cY
	c0 = aI + 8
	c1 = aI
	goto f2
f3:
	c2 = 0
	m.StepsLeft = b - 1
	mX = Fn7448(m, cX, 4135, c2, c0, c2)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto f6
	}
	goto f4
f5:
	m.G0 = c1 + 16
	goto B
fI:
	m.G0 = Q + 16
	goto z
eX:
	fW = 0
	c4 = d + 744
	goto eY
e0:
	f0 = bL + c4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	c5 = f0
	ap = f1
	bM = base.B2i32(f1 == 0)
	goto e1
e2:
	if bM != 0 {
		c8 = bM
		goto x
	}
	no = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bN = base.B2i32(no == 10)
	goto e3
e4:
	if bN != 0 {
		c7 = bN
		goto y
	}
	nq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+2)))
	c6 = nr & 128
	if c6 != 0 {
		c7 = c6
		goto y
	}
	bO = c6
	goto e5
e6:
	m.StepsLeft = b - 1
	Fn4483(m, ap)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		B = bL
		C = c5
		D = ap
		E = bO
		F = c4
		G = 12
		goto b
	}
	goto e7
e8:
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	goto e9
fa:
	c9 = bL + 4
	nx = base.B2i32(c9 != 4092)
	if c9 != 4092 {
		bL = c9
		fX = nx
		fY = ap
		fZ = c8
		goto eZ
	}
	goto i
bg:
	f2 = nI
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16850282
	goto bj
bk:
	f3 = 0
	nK = m.G1
	if nK == 2 {
		goto f7
	}
	f4 = f3
f8:
	nR = m.G1
	if nR == 2 {
		goto f9
	}
	f5 = f3
ga:
	nY = m.G1
	if nY == 0 {
		goto gb
	}
	da = f4
gc:
	nZ = m.G1
	f7 = 0
	if base.B2i32(nZ == f7)|base.B2i32(f5 == f7) != 0 {
		goto gd
	}
k:
	ob = m.G1
	if ob == 1 {
		g = e
		h = am
		i = z
		j = L
		k = w
		l = K
		n = x
		o = y
		p = 17
		goto a
	}
	goto bl
f7:
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN - 4
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	f4 = nQ
	goto f8
ge:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = f8
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	f9 = 4
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + f9
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = da
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + f9
	goto k
f9:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	f5 = nX
	goto ga
gb:
	f6 = *(*int32)(unsafe.Add(a, _consts[37]))
	if f6 == 0 {
		goto k
	}
	da = f6
	goto gc
gd:
	f8 = 0
	m.StepsLeft = b - 1
	Fn7948(m, da, 4632, f8)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		goto ge
	}
	goto k
bm:
	if L != 0 {
		goto gf
	}
	if au != 0 {
		dc = am
		goto C
	}
D:
	ac = *(*int32)(unsafe.Add(a, _consts[33]))
	oi = *(*int32)(unsafe.Add(a, _consts[30]))
	if oi == 0 {
		goto gg
	}
gh:
	ok = *(*int32)(unsafe.Add(a, uint32(ac+584)))
	if ok != 0 {
		ad = ac
		ae = z
		af = L
		goto c
	}
	ol = *(*int32)(unsafe.Add(a, _consts[38]))
	if ol != 0 {
		ad = ac
		ae = z
		af = L
		goto c
	}
	om = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if om&1 != 0 {
		ad = ac
		ae = z
		af = L
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	if aK == 0 {
		dc = aK
		goto C
	}
	on = *(*int32)(unsafe.Add(a, uint32(aK+332)))
	if on != 0 {
		ad = aK
		ae = z
		af = L
		goto c
	}
	dc = aK
C:
	if c != 0 {
		goto gi
	}
gj:
	dd = dc
	goto bn
gf:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	od = *(*int32)(unsafe.Add(a, _consts[30]))
	if od != 0 {
		goto D
	}
	bP = *(*int32)(unsafe.Add(a, _consts[33]))
	oe = *(*int32)(unsafe.Add(a, uint32(bP+184)))
	of = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	if oe == of {
	}
	db = bP + 48
	og = *(*int32)(unsafe.Add(a, uint32(db)))
	ga = og - 1
	*(*int32)(unsafe.Add(a, uint32(db))) = ga
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ga
	oh = *(*int32)(unsafe.Add(a, uint32(db)))
	if oh == 0 {
		goto gk
	}
gl:
	goto D
gk:
	*(*int32)(unsafe.Add(a, uint32(bP+44))) = 0
	goto gl
gg:
	oj = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	if oj != 1 {
		ad = ac
		ae = z
		af = L
		goto c
	}
	goto gh
gi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16807057
	goto gj
bo:
	op = m.G1
	if op == 2 {
		goto gm
	}
	de = 0
gn:
	ow = m.G1
	gb = 0
	if base.B2i32(ow == gb)|base.B2i32(de == gb) != 0 {
		goto gp
	}
gq:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(de == 1) != 0 {
		goto gr
	}
E:
	oF = m.G1
	if oF == 1 {
		g = e
		h = dd
		i = z
		j = L
		k = w
		l = K
		n = x
		o = y
		p = 18
		goto a
	}
	goto bp
F:
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = gd
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 4
	goto E
gm:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	de = ov
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn4489(m, 18697976)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		gd = 0
		goto F
	}
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn4489(m, 18697980)
	a = m.M
	b = m.StepsLeft
	gc = 1
	oz = m.G1
	if oz == gc {
		gd = gc
		goto F
	}
	goto E
bq:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	df = oH & 16
	goto br
bs:
	if df != 0 {
		goto g
	}
	if c != 0 {
		goto gs
	}
gt:
	ge = aX + 104
	oJ = m.G0
	*(*int32)(unsafe.Add(a, uint32(ge))) = oJ - 4
	aL = *(*int32)(unsafe.Add(a, uint32(aX+100)))
	aq = *(*int32)(unsafe.Add(a, uint32(ge)))
	oK = base.B2i32(uint32(aq) < uint32(aL))
	if uint32(aq) < uint32(aL) {
		goto gu
	}
	dg = aq + 4
gv:
	if uint32(aq) < uint32(aL) {
		goto gw
	}
	dh = aL
gx:
	bQ = base.B2i32(uint32(dg) <= uint32(dh))
	bR = dh
	bS = oK
	di = aq
	aM = dg
	goto bt
gs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16784993
	goto gt
gu:
	dg = aL
	goto gv
gw:
	dh = aq
	goto gx
bu:
	if bQ != 0 {
		dk = bQ
		dl = bR
		dm = di
		goto bD
	}
	gf = aM - bR
	gg = gf
	gh = gf >> 2
	goto bv
bx:
	oN = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = oN
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4486(m, r, aO)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		g = aO
		h = aN
		i = bS
		j = bT
		k = w
		l = aM
		n = x
		o = y
		p = 19
		goto a
	}
	goto bA
bB:
	gj = aN + 4
	dj = bT - 1
	if dj != 0 {
		gi = aO
		aN = gj
		bT = dj
		goto bw
	}
	gk = gj
	gl = dj
	goto bC
bE:
	oS = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if oS == 0 {
		goto gy
	}
	m.G1 = 0
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+4))
	if uint32(o1) < uint32(oZ) {
		goto gz
	}
	gn = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = gn
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(gn)
	o2 = *(*int32)(unsafe.Add(a, _consts[42]))
	o3 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[44])) = o3
	*(*int32)(unsafe.Add(a, _consts[45])) = o2
gA:
	o4 = m.G1
	if o4 == 1 {
		g = dk
		h = dl
		i = bS
		j = dm
		k = w
		l = aM
		n = x
		o = y
		p = 20
		goto a
	}
	goto bF
gy:
	oT = 18871860
	*(*int32)(unsafe.Add(a, _consts[43])) = oT
	dn = 18740780
	*(*int32)(unsafe.Add(a, _consts[42])) = 18740788
	gm = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(gm)
	*(*int32)(unsafe.Add(a, _consts[41])) = dn
	*(*int32)(unsafe.Add(a, _consts[46])) = dn
	m.G1 = gm
	m.G2 = dn
	oU = dynamicOffset(m.G2)
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+4))
	if !(uint32(oX) < uint32(oV)) {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	do = *(*int32)(unsafe.Add(a, _consts[45]))
	gp = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(gp) <= uint32(do) {
		goto g
	}
	gq = gp - do
	gr = gq
	gs = do
	gt = gq >> 2
	goto bH
bJ:
	o7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = o7
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4486(m, r, bV)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		g = bV
		h = bU
		i = bS
		j = dp
		k = w
		l = aM
		n = x
		o = y
		p = 21
		goto a
	}
	goto bM
bN:
	gv = dp - 1
	if gv != 0 {
		gu = bV
		bU = bU + 4
		dp = gv
		goto bI
	}
	goto g
bO:
	if c != 0 {
		goto gB
	}
gC:
	m.G0 = r + 16
	goto bP
gB:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16856520
	goto gC
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, lg, lh, li, lj, lk, aa, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, aK, a7, dj int32
	var aF, aL, aP, aG, iJ, gS, bq, iK, br, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, lH, lI, lJ, lK, lL, lM, lN, bi, lO, lP, iL, lQ, d9 int32
	var aj, lR, iM, iN, bP, aW, lS, lT, dk, lU, iO, lV, iP, lW, lX, a1 int32
	var lY, ea, lZ, iQ, l7, gT, gU, l8, iR, l9, dl, ma, mb, mc, md, me int32
	var mf, mg, mh, eb, mi, mj, mk, ml, mm, mn, mo, mp, iS, mq, mr, ms int32
	var mt, mu, mv, mw, iT, mx, my, mz, mA, mB, iU, mC, iV, mD, iW, mE int32
	var mF, ec, gV, ed, ee, mG, iX, mH, mI, gW, mJ, iY, iZ, i0, gX, mK int32
	var mL, mM, ef, eg, eh, mN, i1, mO, mP, gY, mQ, i2, bs, dm, dn, mR int32
	var mS, i3, mT, i4, i5, i6, do, i7, ei, mU, mV, mW, ej, mX, i8, mY int32
	var mZ, i9, ek, ja, jb, jc, jd, je, m0, el, bQ, dp, dq, dr, ds, m1 int32
	var jf, em, gZ, m2, m3, jg, g0, jh, ji, jj, jk, jl, jm, jn, jo, jp int32
	var C, J, P, c, I, Q, F, jq, jr, aH, B, aQ, R, js, S, aI int32
	var jt, ju, E, K, L, N, O, m4, jv, jw, jx, jy, aX, aM, aJ, bj int32
	var T, m5, dt, en, bR, m6, m7, m8, jz, jA, eo, ep, eq, er, m9, jB int32
	var na, nb, du, nc, g1, jC, jD, jE, jF, jG, g2, g3, g4, cj, nd, jH int32
	var jI, ne, jJ, nf, g5, jK, g6, jL, jM, bS, ng, jN, nh, jO, ni, g7 int32
	var jP, jQ, g8, nj, nk, nl, dv, dw, dx, dy, es, nm, nn, no, jR, g9 int32
	var et, dz, aR, bt, bk, jS, np, eu, nq, nr, ns, ev, dA, dB, nt, jT int32
	var nu, nv, ha, nw, jU, hb, ck, nx, ny, jV, nz, nA, ew, bT, bU, cl int32
	var nB, ex, nC, jW, nD, nE, hc, nF, hd, nG, ey, nH, jX, nI, nJ, jY int32
	var cm, he, hf, hg, nK, hh, jZ, j0, j1, j2, j3, hi, dC, ez, cn, nL int32
	var dD, nM, j4, nN, nO, j5, nP, eA, eB, nQ, j6, hj, j7, j8, hk, hl int32
	var nR, nS, eC, dE, eD, eE, nT, j9, nU, nV, hm, nW, eF, hn, eG, eH int32
	var dF, eI, eJ, nX, nY, bV, bW, bX, bY, bu, bZ, eK, nZ, eL, n0, n1 int32
	var eM, ka, eN, eO, dG, eP, kb, n2, ho, hp, eQ, kc, eR, eS, dH, eT int32
	var kd, n3, eU, ke, dI, eV, eW, eX, dJ, eY, dK, dL, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, n4, n5, n6, kf, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, dM, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, n7, fe, n8, n9, oa, ff, fg, fh, fi, fj, fk int32
	var fl, fm, dN, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, ob, kg, G, aN, ab, H, W, ac, U, bv, aE, D, aS, ad, bw int32
	var bx, X, hL, by, V, Y, Z, ae, af, co, oc, fB, od, fC, oe, hM int32
	var a2, hN, bl, bm, hO, hP, of, kh, fD, ki, fE, kj, kk, og, fF, fG int32
	var oh, hQ, hR, oi, aY, a3, a4, kl, aZ, dO, aT, ak, al, oj, km, ok int32
	var ol, om, on, oo, op, oq, or, fH, os, ot, ou, ov, ow, ox, oy, oz int32
	var kn, ko, oA, oB, kp, oC, oD, oE, oF, oG, oH, kq, oI, oJ, oK, oL int32
	var oM, kr, oN, am, dP, cp, ks, oO, oP, oQ, fI, oR, oS, oT, fJ, oU int32
	var oV, oW, kt, oX, ku, fK, kv, fL, kw, dQ, oY, fM, oZ, kx, o0, hS int32
	var hT, o1, o2, dR, o3, bz, o4, o5, o6, o7, o8, o9, pa, pb, fN, pc int32
	var pd, pe, pf, pg, ph, pi, pj, ky, pk, pl, pm, pn, po, pp, pq, kz int32
	var pr, ps, pt, pu, pv, kA, pw, kB, px, fO, py, pz, pA, kC, kD, fP int32
	var fQ, fR, dS, pB, kE, pC, pD, cq, pE, hU, kF, kG, hV, hW, dT, pF int32
	var pG, pH, pI, fS, dU, dV, fT, pJ, kH, pK, pL, hX, pM, bA, hY, fU int32
	var fV, bB, dW, hZ, pN, pO, pP, h0, fW, pQ, kI, pR, pS, fX, b0, bC int32
	var bD, h1, pT, fY, fZ, f0, pU, kJ, pV, pW, h2, pX, h3, kK, kL, pY int32
	var f1, f2, f3, pZ, kM, p0, p1, h4, p2, ai, as, at, an, ao, au, ap int32
	var a0, aU, aV, ah, av, aw, aO, a5, aq, ax, ay, az, aA, aB, aC, aD int32
	var p3, dX, p4, p5, p6, f4, p7, kN, p8, p9, f5, b1, bE, bF, qa, f6 int32
	var f7, qb, kO, qc, qd, h5, qe, h6, kP, qf, f8, f9, qg, kQ, qh, qi int32
	var h7, qj, bG, cr, cs, bn, ct, cu, cv, h8, h9, ia, bH, ib, cw, dY int32
	var ga, cx, cy, cz, bI, cA, cB, cC, cD, qk, kR, ql, qm, gb, gc, cE int32
	var cF, qn, kS, qo, qp, dZ, qq, ic, qr, qs, gd, d0, ge, gf, qt, kT int32
	var qu, qv, id, qw, bJ, cG, cH, bK, cI, cJ, cK, ie, ig, ih, bL, cL int32
	var cM, cN, gg, b2, cO, cP, cQ, cR, cS, cT, cU, qx, qy, qz, d1, gh int32
	var b3, qA, d2, gi, qB, kU, qC, qD, ii, qE, gj, ij, kV, qF, ik, qG int32
	var kW, qH, qI, kX, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, qJ, kY, gk, gl, gm int32
	var gn, gp, gq, gr, b4, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, di int32
	var gC, gD, gE, gF, qK, kZ, k0, k1, k2, bM, d3, b5, bo, bN, b6, b7 int32
	var gG, b8, a6, bp, gH, b9, ca, cb, bO, cc, cd, ce, cf, cg, ch, ci int32
	var qL, gI, gJ, k3, k4, il, gK, qM, qN, qO, qP, k5, k6, gL, gM, gN int32
	var qQ, k7, qR, qS, d4, qT, im, in, k8, k9, la, lb, gO, io, ip, d5 int32
	var gP, gQ, iq, ir, is, it, d6, iu, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, qU, qV, qW, gR, iG, qX, lc, qY, qZ, ld, d7, iH, iI int32
	var q0, le, lf, d8, q1, d, e, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, q2, q3, q4, q5 int32
	var q6, q7, ag, q8, q9, ra int32
	ar = 0
	lg = m.G1
	if lg == 2 {
		goto z
	}
	aK = l0
	a7 = l1
	dj = l2
	aF = l3
	aL = l4
	aP = l5
	aG = l6
	iJ = ar
	gS = ar
	bq = ar
	iK = ar
	br = ar
	a8 = ar
	a9 = ar
	ba = ar
	bb = ar
	bc = ar
	bd = ar
	be = ar
	bf = ar
	bg = ar
	bh = ar
A:
	lH = m.G1
	if lH == 2 {
		goto B
	}
	bi = ar
C:
	lO = m.G1
	if lO == 0 {
		goto D
	}
	d9 = iJ
	aj = iK
E:
	lR = m.G1
	if lR == 0 {
		goto F
	}
	bP = d9
	aW = gS
G:
	lS = m.G1
	if lS == 0 {
		goto H
	}
	dk = dj
I:
	lU = m.G1
	if dk != 0 {
		goto J
	}
	iO = 1
K:
	if iO != 0 {
		goto L
	}
	iY = a7
	iZ = dk
	i0 = bP
	gX = bq
M:
	mK = m.G1
	if mK == 0 {
		goto N
	}
	ef = iY
	eg = iZ
	eh = i0
O:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(bi == 4) != 0 {
		goto P
	}
	gY = ef
Q:
	mQ = m.G1
	if mQ == 0 {
		d7 = gY
		iH = aL
		iI = aj
		goto l
	}
	i2 = gY
	bs = eg
	dm = eh
	dn = gX
R:
	mR = m.G1
	if mR == 0 {
		goto S
	}
	i5 = i2
	i6 = dm
T:
	do = i5
	i7 = aF
	ei = i6
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = m.G1
	if mU == 0 {
		goto V
	}
	ej = i7
W:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(bi == 5) != 0 {
		goto X
	}
Y:
	mZ = m.G1
	if mZ == 0 {
		goto Z
	}
	jc = do
	jd = ej
	je = ei
aa:
	m0 = m.G1
	if m0 == 0 {
		d8 = aj
		goto e
	}
	el = jc
	bQ = bs
	dp = jd
	dq = je
	dr = aW
	ds = dn
f:
	m1 = m.G1
	if m1 == 0 {
		goto ab
	}
	em = el
	gZ = br
ac:
	m2 = m.G1
	if m2 == 0 {
		goto ad
	}
	jh = em
	ji = ds
	jj = a9
	jk = ba
	jl = bd
	jm = be
	jn = bf
	jo = bg
	jp = bh
ae:
	C = aK
	J = jh
	P = bQ
	c = dp
	I = aL
	Q = aP
	F = aG
	jq = dq
	jr = dr
	aH = ji
	B = aj
	aQ = gZ
	R = bi
	js = a8
	S = jj
	aI = jk
	jt = bb
	ju = bc
	E = jl
	K = jm
	L = jn
	N = jo
	O = jp
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = m.G1
	if m4 == 0 {
		goto ag
	}
	aX = jq
	aM = jr
	aJ = js
	bj = jt
	T = ju
ah:
	m5 = m.G1
	if m5 == 0 {
		goto ai
	}
	en = aX
	bR = bj
aj:
	m6 = m.G1
	if m6 == 0 {
		goto ak
	}
	eo = en
	ep = aM
	eq = aH
	er = aQ
al:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(R == 6) != 0 {
		goto am
	}
	du = eo
an:
	nc = m.G1
	if nc == 0 {
		goto ao
	}
	jD = ep
	jE = eq
	jF = aI
ap:
	jG = du
	g2 = jD
	g3 = jE
	g4 = er
	cj = jF
aq:
	nd = m.G1
	if nd == 0 {
		goto ar
	}
	dv = jG
	dw = g2
	dx = g3
	dy = g4
	es = aJ
as:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(R == 7) != 0 {
		goto at
	}
au:
	no = m.G1
	if no == 0 {
		bJ = C
		cG = J
		cH = P
		bK = c
		cI = I
		cJ = Q
		cK = F
		ie = dv
		ig = dw
		ih = dx
		bL = B
		cL = dy
		cM = R
		cN = es
		gg = S
		b2 = cj
		cO = bR
		cP = T
		cQ = E
		cR = K
		cS = L
		cT = N
		cU = O
		goto m
	}
	jR = dv
	g9 = dw
	et = dx
	dz = dy
	aR = es
	bt = cj
	bk = bR
av:
	jS = 0
	np = m.G1
	if np != 0 {
		goto aw
	}
	eu = base.B2i32(bt&base.B2i32(et == jS) == jS)
ax:
	nq = m.G1
	if nq == 0 {
		goto ay
	}
	ev = eu
	dA = g9
	dB = et
az:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(R == 8) != 0 {
		goto aA
	}
	ha = ev
aB:
	nw = m.G1
	if nw == 0 {
		cm = ha
		he = dA
		hf = dB
		hg = dz
		goto n
	}
	jU = ha
	hb = dA
	ck = dB
aC:
	nx = m.G1
	if nx == 0 {
		goto aD
	}
	ew = jU
	bT = hb
	bU = ck
	cl = dz
aE:
	nB = m.G1
	if nB == 0 {
		goto aF
	}
	ex = ew
aG:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(R == 9) != 0 {
		goto aH
	}
	hc = ex
aI:
	nF = m.G1
	if nF == 0 {
		cm = hc
		he = bT
		hf = bU
		hg = cl
		goto n
	}
	hd = hc
aJ:
	nG = m.G1
	if nG == 0 {
		goto aK
	}
	ey = hd
aL:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(R == 10) != 0 {
		goto aM
	}
	jY = ey
aN:
	cm = jY
	he = bT
	hf = bU
	hg = cl
n:
	nK = m.G1
	if nK == 0 {
		goto aO
	}
	j0 = he
	j1 = hf
	j2 = bt
aP:
	j3 = cm
	hi = j0
	dC = j1
	ez = hg
	cn = j2
aQ:
	nL = m.G1
	if nL != 0 {
		goto aR
	}
	dD = aR + 16
aS:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(R == 11) != 0 {
		goto aT
	}
aU:
	nO = m.G1
	if nO == 0 {
		goto aV
	}
	eC = dD
	dE = hi
	eD = dC
	eE = ez
aW:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(R == 12) != 0 {
		goto aX
	}
	hm = eC
aY:
	nW = m.G1
	if nW == 0 {
		gk = C
		gl = J
		gm = P
		gn = c
		gp = I
		gq = Q
		gr = F
		b4 = hm
		gs = dE
		gt = eD
		gu = B
		gv = eE
		gw = R
		gx = aR
		gy = S
		gz = cn
		gA = bk
		gB = T
		di = E
		gC = K
		gD = L
		gE = N
		gF = O
		goto g
	}
	eF = hm
	hn = dE
	eG = eD
	eH = eE
	dF = aR
	eI = cn
	eJ = bk
o:
	nX = m.G1
	if nX == 0 {
		goto aZ
	}
	bV = eF
	bW = hn
	bX = eG
	bY = eH
	bu = dF
	bZ = eI
	eK = eJ
p:
	nZ = m.G1
	if nZ == 0 {
		goto a0
	}
	eM = bV
	ka = bW
	eN = bX
	eO = bY
	dG = bu
	eP = bZ
	kb = eK
a1:
	n2 = m.G1
	if n2 == 0 {
		goto a2
	}
	eQ = eM
	kc = ka
	eR = eN
	eS = eO
	dH = dG
	eT = eP
	kd = kb
a3:
	n3 = m.G1
	if n3 == 0 {
		goto a4
	}
	dI = C
	eV = J
	eW = P
	eX = c
	dJ = I
	eY = Q
	dK = F
	dL = eQ
	eZ = kc
	e0 = eR
	e1 = B
	e2 = eS
	e3 = R
	e4 = dH
	e5 = S
	e6 = eT
	e7 = kd
	e8 = T
	e9 = E
	fa = K
	fb = L
	fc = N
	fd = O
a5:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(e3 == 13) != 0 {
		goto a6
	}
a7:
	n6 = m.G1
	if n6 == 0 {
		bJ = dI
		cG = eV
		cH = eW
		bK = eX
		cI = dJ
		cJ = eY
		cK = dK
		ie = dL
		ig = eZ
		ih = e0
		bL = e1
		cL = e2
		cM = e3
		cN = e4
		gg = e5
		b2 = e6
		cO = e7
		cP = e8
		cQ = e9
		cR = fa
		cS = fb
		cT = fc
		cU = fd
		goto m
	}
	kf = dI
	hq = eV
	hr = eW
	hs = eX
	ht = dJ
	hu = eY
	hv = dK
	hw = dL
	hx = eZ
	hy = e0
	dM = e1
	hz = e2
	hA = e3
	hB = e4
	hC = e5
	hD = e6
	hE = e7
	hF = e8
	hG = e9
	hH = fa
	hI = fb
	hJ = fc
	hK = fd
a8:
	n7 = m.G1
	if n7 == 0 {
		goto a9
	}
	fe = kf
ba:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(hA == 14) != 0 {
		goto bb
	}
bc:
	oa = m.G1
	if oa == 0 {
		goto bd
	}
	ff = fe
	fg = hq
	fh = hr
	fi = hs
	fj = ht
	fk = hu
	fl = hv
	fm = hw
	dN = hx
	fn = hy
	fo = dM
	fp = hz
	fq = hA
	fr = hB
	fs = hC
	ft = hD
	fu = hE
	fv = hF
	fw = hG
	fx = hH
	fy = hI
	fz = hJ
	fA = hK
h:
	ob = m.G1
	if ob != 0 {
		goto be
	}
	kg = int32(uint32(dN&2) >> 1)
bf:
	G = ff
	aN = fg
	ab = fh
	H = fi
	W = fj
	ac = fk
	U = fl
	bv = fm
	aE = fn
	D = fo
	aS = fp
	ad = fq
	bw = fr
	bx = fs
	X = ft
	hL = fu
	by = fv
	V = fw
	Y = fx
	Z = fy
	ae = fz
	af = fA
	co = kg
q:
	oc = m.G1
	if oc == 0 {
		goto bg
	}
	aZ = co
	dO = aS
	aT = bx
	ak = hL
	al = by
bh:
	oj = m.G1
	if aT != 0 {
		goto bi
	}
	km = 1
bj:
	if km != 0 {
		goto bk
	}
	bA = aN
	hY = bv
	fU = aZ
	fV = aE
	bB = dO
	dW = bw
	hZ = aT
bl:
	pN = m.G1
	if base.B2i32(pN == 0)|base.B2i32(ad == 22) != 0 {
		goto bm
	}
bn:
	pP = m.G1
	if pP == 0 {
		goto bo
	}
	fX = hY
	b0 = fU
	bC = fV
	bD = dW
	h1 = hZ
bp:
	pT = m.G1
	if pT == 0 {
		goto bq
	}
	fY = fX
	fZ = h1
	f0 = X
br:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(ad == 23) != 0 {
		goto bs
	}
	h2 = fY
bt:
	pX = m.G1
	if pX == 0 {
		gk = G
		gl = bA
		gm = ab
		gn = H
		gp = W
		gq = ac
		gr = U
		b4 = h2
		gs = b0
		gt = bC
		gu = D
		gv = bB
		gw = ad
		gx = bD
		gy = fZ
		gz = f0
		gA = ak
		gB = al
		di = V
		gC = Y
		gD = Z
		gE = ae
		gF = af
		goto g
	}
	h3 = h2
	kK = fZ
	kL = f0
bu:
	pY = m.G1
	if pY == 0 {
		goto bv
	}
	f1 = h3
	f2 = kK
	f3 = kL
bw:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(ad == 24) != 0 {
		goto bx
	}
	h4 = f1
by:
	p2 = m.G1
	if p2 == 0 {
		gk = G
		gl = bA
		gm = ab
		gn = H
		gp = W
		gq = ac
		gr = U
		b4 = h4
		gs = b0
		gt = bC
		gu = D
		gv = bB
		gw = ad
		gx = bD
		gy = f2
		gz = f3
		gA = ak
		gB = al
		di = V
		gC = Y
		gD = Z
		gE = ae
		gF = af
		goto g
	}
	ai = G
	as = bA
	at = ab
	an = H
	ao = W
	au = ac
	ap = U
	a0 = h4
	aU = b0
	aV = bC
	ah = D
	av = bB
	aw = ad
	aO = bD
	a5 = f2
	aq = f3
	ax = ak
	ay = al
	az = V
	aA = Y
	aB = Z
	aC = ae
	aD = af
b:
	p3 = m.G1
	if p3 != 0 {
		goto bz
	}
	dX = 0
bA:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(aw == 25) != 0 {
		goto bB
	}
bC:
	p6 = m.G1
	if p6 == 0 {
		goto bD
	}
	f5 = a0
	b1 = aU
	bE = aV
	bF = aO
bE:
	qa = m.G1
	if qa == 0 {
		goto bF
	}
	f6 = f5
	f7 = dX
bG:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(aw == 26) != 0 {
		goto bH
	}
	h5 = f6
bI:
	qe = m.G1
	if qe == 0 {
		cV = ai
		cW = as
		cX = at
		cY = an
		cZ = ao
		c0 = au
		c1 = ap
		c2 = h5
		c3 = b1
		c4 = bE
		c5 = ah
		c6 = av
		c7 = aw
		c8 = bF
		c9 = f7
		da = aq
		db = ax
		dc = ay
		dd = az
		de = aA
		df = aB
		dg = aC
		dh = aD
		goto d
	}
	h6 = h5
	kP = f7
bJ:
	qf = m.G1
	if qf == 0 {
		goto bK
	}
	f8 = h6
	f9 = kP
bL:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(aw == 27) != 0 {
		goto bM
	}
	h7 = f8
bN:
	qj = m.G1
	if qj == 0 {
		cV = ai
		cW = as
		cX = at
		cY = an
		cZ = ao
		c0 = au
		c1 = ap
		c2 = h7
		c3 = b1
		c4 = bE
		c5 = ah
		c6 = av
		c7 = aw
		c8 = bF
		c9 = f9
		da = aq
		db = ax
		dc = ay
		dd = az
		de = aA
		df = aB
		dg = aC
		dh = aD
		goto d
	}
	bG = ai
	cr = as
	cs = at
	bn = an
	ct = ao
	cu = au
	cv = ap
	h8 = h7
	h9 = b1
	ia = bE
	bH = ah
	ib = av
	cw = aw
	dY = bF
	ga = f9
	cx = aq
	cy = ax
	cz = ay
	bI = az
	cA = aA
	cB = aB
	cC = aC
	cD = aD
r:
	qk = m.G1
	if qk == 0 {
		goto bO
	}
	gb = h8
	gc = h9
	cE = ia
	cF = ib
bP:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(cw == 28) != 0 {
		goto bQ
	}
	dZ = gb
bR:
	qq = m.G1
	if qq == 0 {
		goto bS
	}
	gd = dZ
	d0 = gc
	ge = dY
	gf = ga
bT:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(cw == 29) != 0 {
		goto bU
	}
	id = gd
bV:
	qw = m.G1
	if qw == 0 {
		cV = bG
		cW = cr
		cX = cs
		cY = bn
		cZ = ct
		c0 = cu
		c1 = cv
		c2 = id
		c3 = d0
		c4 = cE
		c5 = bH
		c6 = cF
		c7 = cw
		c8 = ge
		c9 = gf
		da = cx
		db = cy
		dc = cz
		dd = bI
		de = cA
		df = cB
		dg = cC
		dh = cD
		goto d
	}
	bJ = bG
	cG = cr
	cH = cs
	bK = bn
	cI = ct
	cJ = cu
	cK = cv
	ie = id
	ig = d0
	ih = cE
	bL = bH
	cL = cF
	cM = cw
	cN = ge
	gg = gf
	b2 = cx
	cO = cy
	cP = cz
	cQ = bI
	cR = cA
	cS = cB
	cT = cC
	cU = cD
m:
	qx = m.G1
	if qx == 0 {
		goto bW
	}
	d1 = ie
	gh = ig
	b3 = ih
bX:
	qA = m.G1
	if qA == 0 {
		goto bY
	}
	d2 = gh
	gi = gg
bZ:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(cM == 30) != 0 {
		goto b0
	}
	ii = d1
b1:
	qE = m.G1
	if qE == 0 {
		cV = bJ
		cW = cG
		cX = cH
		cY = bK
		cZ = cI
		c0 = cJ
		c1 = cK
		c2 = ii
		c3 = d2
		c4 = b3
		c5 = bL
		c6 = cL
		c7 = cM
		c8 = cN
		c9 = gi
		da = b2
		db = cO
		dc = cP
		dd = cQ
		de = cR
		df = cS
		dg = cT
		dh = cU
		goto d
	}
	gj = ii
	ij = d2
	kV = gi
b2:
	qF = m.G1
	if qF != 0 {
		goto b3
	}
	ik = 0
b4:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(cM == 31) != 0 {
		goto b5
	}
	kX = gj
b6:
	cV = bJ
	cW = cG
	cX = cH
	cY = bK
	cZ = cI
	c0 = cJ
	c1 = cK
	c2 = kX
	c3 = ij
	c4 = b3
	c5 = bL
	c6 = cL
	c7 = cM
	c8 = cN
	c9 = ik
	da = b2
	db = cO
	dc = cP
	dd = cQ
	de = cR
	df = cS
	dg = cT
	dh = cU
d:
	qJ = m.G1
	if qJ != 0 {
		goto b7
	}
	kY = 0
b8:
	gk = cV
	gl = cW
	gm = cX
	gn = cY
	gp = cZ
	gq = c0
	gr = c1
	b4 = c2
	gs = c3
	gt = c4
	gu = c5
	gv = c6
	gw = c7
	gx = c8
	gy = c9
	gz = kY
	gA = db
	gB = dc
	di = dd
	gC = de
	gD = df
	gE = dg
	gF = dh
g:
	qK = m.G1
	if qK == 0 {
		goto b9
	}
	k1 = gs
	k2 = gt
ca:
	bM = gk
	d3 = gl
	b5 = gm
	bo = gn
	bN = gp
	b6 = gq
	b7 = gr
	gG = b4
	b8 = k1
	a6 = k2
	bp = gu
	gH = gv
	b9 = gw
	ca = gx
	cb = gy
	bO = gz
	cc = gA
	cd = gB
	ce = di
	cf = gC
	cg = gD
	ch = gE
	ci = gF
i:
	qL = m.G1
	if qL == 0 {
		goto cb
	}
	k4 = d3
	il = gG
	gK = gH
cc:
	qM = m.G1
	if qM == 0 {
		goto cd
	}
	gL = k4
	gM = b5
	gN = il
ce:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(b9 == 32) != 0 {
		goto cf
	}
	d4 = gL
cg:
	qT = m.G1
	if qT == 0 {
		goto ch
	}
	k9 = gM
	la = gN
	lb = a6
ci:
	gO = bM
	io = d4
	ip = k9
	d5 = bo
	gP = bN
	gQ = b6
	iq = b7
	ir = la
	is = b8
	it = lb
	d6 = bp
	iu = gK
	iv = b9
	iw = ca
	ix = cb
	iy = bO
	iz = cc
	iA = cd
	iB = ce
	iC = cf
	iD = cg
	iE = ch
	iF = ci
s:
	qU = m.G1
	if qU == 0 {
		goto cj
	}
	gR = io
	iG = ip
ck:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(iv == 33) != 0 {
		goto cl
	}
	ld = gR
cm:
	d7 = ld
	iH = gP
	iI = d6
l:
	q0 = m.G1
	if q0 == 0 {
		goto cn
	}
co:
	d8 = iI
e:
	q1 = m.G1
	if q1 == 0 {
		goto cp
	}
cq:
	m.StepsLeft = b
	return
z:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 88
	lk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(aa)))
	lm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	lp = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	lr = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	ls = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	lv = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	lx = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	lz = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	lA = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	lB = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	lC = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	lD = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	lE = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	lF = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aK = ll
	a7 = lG
	dj = lm
	aF = ln
	aL = lo
	aP = lp
	aG = lq
	iJ = lr
	gS = ls
	bq = lt
	iK = lu
	br = lv
	a8 = lw
	a9 = ly
	ba = lx
	bb = lz
	bc = lA
	bd = lB
	be = lC
	bf = lD
	bg = lE
	bh = lF
	goto A
a:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = A
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(ag)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = z
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 88
	m.StepsLeft = b
	return
B:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 4
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	bi = lN
	goto C
D:
	lP = m.G0
	iL = lP - 256
	m.G0 = iL
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	d9 = base.B2i32(lQ != 6)
	aj = iL
	goto E
F:
	if d9 != 0 {
		el = a7
		bQ = dj
		dp = aF
		dq = d9
		dr = gS
		ds = bq
		goto f
	}
	iM = 2
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(a7+iM))))
	bP = iN
	aW = base.B2i32(iN&iM == 0)
	goto G
H:
	if aW != 0 {
		i2 = a7
		bs = dj
		dm = bP
		dn = bq
		goto R
	}
	if aP != 0 {
		d8 = aj
		goto e
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = base.B2i32(lT == 0)
	goto I
J:
	iO = lU
	goto K
L:
	lV = m.G1
	iP = 0
	if base.B2i32(lV == iP)|base.B2i32(bi == iP) != 0 {
		goto cr
	}
	a1 = a7
cs:
	lY = m.G1
	if lY != 0 {
		goto ct
	}
	ea = base.B2i32(a1 == 0)
cu:
	lZ = m.G1
	if lZ == 0 {
		goto cv
	}
	gU = ea
cw:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(bi == 1) != 0 {
		goto cx
	}
cy:
	dl = gU
j:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(bi == 2) != 0 {
		goto cz
	}
	iV = dl
cA:
	mD = m.G1
	if mD == 0 {
		goto cB
	}
	ec = a1
	gV = iV
	ed = bP
	ee = bq
cC:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(bi == 3) != 0 {
		goto cD
	}
	gW = ec
cE:
	mJ = m.G1
	if mJ == 0 {
		d7 = gW
		iH = aL
		iI = aj
		goto l
	}
	iY = gW
	iZ = gV
	i0 = ed
	gX = ee
	goto M
cr:
	m.StepsLeft = b - 1
	lW = Fn5438(m, aK, a7, aG)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		d = aK
		e = a7
		f = dk
		g = aF
		h = aL
		i = aP
		j = aG
		k = bP
		l = aW
		n = bq
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = 0
		goto a
	}
	a1 = lW
	goto cs
ct:
	ea = dk
	goto cu
cv:
	if ea != 0 {
		dl = ea
		goto j
	}
	iQ = a1 & 3
	if iQ != 0 {
		dl = iQ
		goto j
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	gT = l7 & 8
	if gT != 0 {
		dl = gT
		goto j
	}
	gU = gT
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn8400(m, a1)
	a = m.M
	b = m.StepsLeft
	iR = 1
	l9 = m.G1
	if l9 == iR {
		d = aK
		e = a1
		f = gU
		g = aF
		h = aL
		i = aP
		j = aG
		k = bP
		l = aW
		n = bq
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = iR
		goto a
	}
	goto cy
cz:
	mb = m.G1
	if mb == 2 {
		goto cF
	}
	eb = a1
cG:
	mi = m.G1
	mj = m.G1
	if mj == 2 {
		goto cH
	}
	iS = 0
cI:
	if base.B2i32(mi == 0)|base.B2i32(iS == 0) != 0 {
		goto cJ
	}
cK:
	mr = m.G1
	if mr == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mC = m.G1
	if mC == 1 {
		d = aK
		e = a1
		f = dl
		g = aF
		h = aL
		i = aP
		j = aG
		k = bP
		l = aW
		n = bq
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = 2
		goto a
	}
	iV = iU
	goto cA
cF:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	eb = mh
	goto cG
cM:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	iT = 4
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + iT
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = eb
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + iT
	iU = 0
	goto t
cH:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 4
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	iS = mp
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn6599(m, eb)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		goto cM
	}
	goto cK
cL:
	iU = eb
	goto t
cB:
	iW = aF + 4
	mE = *(*int32)(unsafe.Add(a, uint32(iW)))
	mF = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aj)+240)) = a1
	ec = aj + 240
	gV = iW
	ed = mE
	ee = mF
	goto cC
cD:
	iX = 1
	m.StepsLeft = b - 1
	mH = Fn5386(m, aK, ee, ed, 47, iX, ec)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == iX {
		d = aK
		e = ec
		f = gV
		g = aF
		h = aL
		i = aP
		j = aG
		k = ed
		l = aW
		n = ee
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = 3
		goto a
	}
	gW = mH
	goto cE
N:
	mL = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aj)+224)) = 1
	ef = mL
	eg = aj + 224
	eh = mM
	goto O
P:
	i1 = 1
	m.StepsLeft = b - 1
	mO = Fn5386(m, aK, eh, ef, 45, i1, eg)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == i1 {
		d = aK
		e = ef
		f = eg
		g = aF
		h = aL
		i = aP
		j = aG
		k = eh
		l = aW
		n = gX
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = 4
		goto a
	}
	gY = mO
	goto Q
S:
	mS = base.B2i32(aP == 0)
	if aP == 0 {
		el = mS
		bQ = bs
		dp = aF
		dq = dm
		dr = aW
		ds = dn
		goto f
	}
	i3 = dm & 4
	if i3 != 0 {
		el = i3
		bQ = bs
		dp = aF
		dq = dm
		dr = aW
		ds = dn
		goto f
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if mT == 0 {
		d8 = aj
		goto e
	}
	i4 = 0
	i5 = i4
	i6 = i4
	goto T
V:
	mV = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV+do)))
	ej = mW
	goto W
X:
	i8 = 1
	m.StepsLeft = b - 1
	Fn5413(m, aK, ej, aL, i8, aG)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == i8 {
		d = aK
		e = do
		f = bs
		g = ej
		h = aL
		i = aP
		j = aG
		k = ei
		l = aW
		n = dn
		o = aj
		p = br
		q = a8
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = 5
		goto a
	}
	goto Y
Z:
	i9 = do + 4
	ek = ei + 1
	ja = *(*int32)(unsafe.Add(a, uint32(bs)))
	jb = base.B2i32(uint32(ek) < uint32(ja))
	if uint32(ek) < uint32(ja) {
		do = i9
		i7 = jb
		ei = ek
		goto U
	}
	jc = i9
	jd = jb
	je = ek
	goto aa
ab:
	jf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	em = base.B2i32(jf == 0)
	gZ = jf
	goto ac
ad:
	if em != 0 {
		gO = aK
		io = em
		ip = bQ
		d5 = dp
		gP = aL
		gQ = aP
		iq = aG
		ir = dq
		is = dr
		it = ds
		d6 = aj
		iu = gZ
		iv = bi
		iw = a8
		ix = a9
		iy = ba
		iz = bb
		iA = bc
		iB = bd
		iC = be
		iD = bf
		iE = bg
		iF = bh
		goto s
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+104))))
	jg = 1
	g0 = 0
	jh = g0
	ji = g0
	jj = g0
	jk = jg
	jl = aL + 12
	jm = bQ + 4
	jn = base.B2i32(m3 != jg)
	jo = aG + 92
	jp = aG + 88
	goto ae
ag:
	jv = J << 2
	jw = *(*int32)(unsafe.Add(a, uint32(K)))
	jx = *(*int32)(unsafe.Add(a, uint32(jv+jw)))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(jx))))
	aX = jv
	aM = jy
	aJ = jx
	bj = jy - 6
	T = jw
	goto ah
ai:
	switch bj {
	case 0, 2, 48, 60, 78, 94:
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = aX
		aU = aM
		aV = aH
		ah = B
		av = aQ
		aw = R
		aO = aJ
		a5 = S
		aq = aI
		ax = bj
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 82, 83, 84, 86, 87, 88, 89, 90, 91, 92, 93:
		eF = aX
		hn = aM
		eG = aH
		eH = aQ
		dF = aJ
		eI = aI
		eJ = bj
		goto o
	case 79:
		eM = aX
		ka = aM
		eN = aH
		eO = aQ
		dG = aJ
		eP = aI
		kb = bj
		goto a1
	case 80:
		bV = aX
		bW = aM
		bX = aH
		bY = aQ
		bu = aJ
		bZ = aI
		eK = bj
		goto p
	case 81:
		eQ = aX
		kc = aM
		eR = aH
		eS = aQ
		dH = aJ
		eT = aI
		kd = bj
		goto a3
	case 85:
		jR = aX
		g9 = aM
		et = aH
		dz = aQ
		aR = aJ
		bt = aI
		bk = bj
		goto av
	default:
	}
	dt = aM - 123
	switch dt {
	case 0:
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = aX
		aU = aM
		aV = aH
		ah = B
		av = aQ
		aw = R
		aO = aJ
		a5 = S
		aq = aI
		ax = dt
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	default:
		eF = aX
		hn = aM
		eG = aH
		eH = aQ
		dF = aJ
		eI = aI
		eJ = dt
		goto o
	case 17:
	case 19:
		bV = aX
		bW = aM
		bX = aH
		bY = aQ
		bu = aJ
		bZ = aI
		eK = dt
		goto p
	}
	en = base.B2i32(aH == 0)
	bR = dt
	goto aj
ak:
	if en != 0 {
		jG = en
		g2 = aM
		g3 = aH
		g4 = aQ
		cj = aI
		goto aq
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)))
	jz = 1
	*(*int32)(unsafe.Add(a, uint32(B)+160)) = aH<<(uint(jz)%32) | jz
	if aI != 0 {
		goto cN
	}
	jA = 52
cO:
	eo = m7
	ep = m8
	eq = B + 160
	er = jA
	goto al
cN:
	jA = 45
	goto cO
am:
	jB = 1
	m.StepsLeft = b - 1
	na = Fn5386(m, C, ep, eo, er, jB, eq)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == jB {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = eo
		l = ep
		n = eq
		o = B
		p = er
		q = aJ
		r = S
		s = aI
		t = bR
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 6
		goto a
	}
	du = na
	goto an
ao:
	g1 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(du+8))) = g1
	*(*int32)(unsafe.Add(a, uint32(E))) = du
	jC = g1 + 4
	*(*int32)(unsafe.Add(a, uint32(jC))) = du
	jD = jC
	jE = g1
	jF = 0
	goto ap
ar:
	jH = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	if jH != 0 {
		dI = C
		eV = J
		eW = P
		eX = c
		dJ = I
		eY = Q
		dK = F
		dL = jH
		eZ = g2
		e0 = g3
		e1 = B
		e2 = g4
		e3 = R
		e4 = aJ
		e5 = S
		e6 = cj
		e7 = bR
		e8 = T
		e9 = E
		fa = K
		fb = L
		fc = N
		fd = O
		goto a5
	}
	jI = 0
	ne = *(*int32)(unsafe.Add(a, uint32(N)))
	jJ = ne << 2
	nf = *(*int32)(unsafe.Add(a, uint32(O)))
	g5 = *(*int32)(unsafe.Add(a, uint32(jJ+nf-16)))
	if g5 == -1 {
		goto cP
	}
	jP = F
	jQ = jI
	g8 = g5
cQ:
	nj = *(*int32)(unsafe.Add(a, uint32(c)))
	nk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nl = *(*int32)(unsafe.Add(a, uint32(jP+80)))
	dv = nl - g8
	dw = nj
	dx = jQ
	dy = nk
	es = g8
	goto as
cP:
	jK = F
	g6 = jI
	jL = jJ
	jM = g5
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(jK+16)))
	ng = base.B2i32(bS == 0)
	if bS == 0 {
		kf = C
		hq = J
		hr = P
		hs = c
		ht = I
		hu = Q
		hv = F
		hw = bS
		hx = ng
		hy = g6
		dM = B
		hz = jL
		hA = R
		hB = jM
		hC = S
		hD = cj
		hE = bR
		hF = T
		hG = E
		hH = K
		hI = L
		hJ = N
		hK = O
		goto a8
	}
	jN = g6 + 1
	nh = *(*int32)(unsafe.Add(a, uint32(bS+92)))
	jO = nh << 2
	ni = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	g7 = *(*int32)(unsafe.Add(a, uint32(jO+ni-16)))
	if g7 == -1 {
		jK = bS
		g6 = jN
		jL = jO
		jM = g7
		goto cR
	}
	jP = bS
	jQ = jN
	g8 = g7
	goto cQ
at:
	m.StepsLeft = b - 1
	Fn5416(m, C, I, dw, dy, dv, dx)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = dv
		l = dw
		n = dx
		o = B
		p = dy
		q = es
		r = S
		s = cj
		t = bR
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 7
		goto a
	}
	goto au
aw:
	eu = jR
	goto ax
ay:
	if eu != 0 {
		jU = eu
		hb = g9
		ck = et
		goto aC
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ns = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B)+176)) = 1
	ev = nr
	dA = B + 176
	dB = ns
	goto az
aA:
	jT = 1
	m.StepsLeft = b - 1
	nu = Fn5386(m, C, dB, ev, 45, jT, dA)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == jT {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = ev
		l = dA
		n = dB
		o = B
		p = dz
		q = aR
		r = S
		s = bt
		t = bk
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 8
		goto a
	}
	ha = nu
	goto aB
aD:
	ny = base.B2i32(ck == 0)
	if ck == 0 {
		j3 = ny
		hi = hb
		dC = ck
		ez = dz
		cn = bt
		goto aQ
	}
	jV = 1
	nz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nA = *(*int32)(unsafe.Add(a, uint32(c)))
	ew = ck<<(uint(jV)%32) | jV
	bT = nA
	bU = nz
	cl = base.B2i32(bt == 0)
	goto aE
aF:
	if cl != 0 {
		hd = ew
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = ew
	ex = B + 192
	goto aG
aH:
	jW = 1
	m.StepsLeft = b - 1
	nD = Fn5386(m, C, bT, bU, 45, jW, ex)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == jW {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = ex
		l = bT
		n = bU
		o = B
		p = cl
		q = aR
		r = S
		s = bt
		t = bk
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 9
		goto a
	}
	hc = nD
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = hd
	ey = B + 208
	goto aL
aM:
	jX = 1
	m.StepsLeft = b - 1
	nI = Fn5386(m, C, bT, bU, 52, jX, ey)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == jX {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = ey
		l = bT
		n = bU
		o = B
		p = cl
		q = aR
		r = S
		s = bt
		t = bk
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 10
		goto a
	}
	jY = nI
	goto aN
aO:
	hh = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(cm+8))) = hh
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	jZ = hh + 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = cm
	j0 = jZ
	j1 = hh
	j2 = 0
	goto aP
aR:
	dD = j3
	goto aS
aT:
	j4 = 0
	m.StepsLeft = b - 1
	Fn5439(m, C, aR, dD, j4, 10, j4, I, F)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = dD
		l = hi
		n = dC
		o = B
		p = ez
		q = aR
		r = S
		s = cn
		t = bk
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 11
		goto a
	}
	goto aU
aV:
	j5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if j5 == 0 {
		hk = dC
		hl = ez
		goto u
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	eA = nP
	eB = j5
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(eA)))
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(nQ))))
	hj = base.B2i32(j6 != 9)
	if j6 != 9 {
		goto cT
	}
	j7 = eB - 1
	if j7 != 0 {
		eA = eA + 4
		eB = j7
		goto cS
	}
	hk = dC
	hl = hj
u:
	nR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nS = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = nS
	dE = nR
	eD = hk
	eE = hl
	goto aW
cT:
	j8 = 1
	if eB != 0 {
		bM = C
		d3 = J
		b5 = P
		bo = c
		bN = I
		b6 = Q
		b7 = F
		gG = eA
		b8 = eB
		a6 = j8
		bp = B
		gH = hj
		b9 = R
		ca = aR
		cb = S
		bO = cn
		cc = bk
		cd = T
		ce = E
		cf = K
		cg = L
		ch = N
		ci = O
		goto i
	}
	hk = j8
	hl = hj
	goto u
aX:
	j9 = 0
	m.StepsLeft = b - 1
	nU = Fn5383(m, C, eC, dE, 46, j9, j9)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = eC
		l = dE
		n = eD
		o = B
		p = eE
		q = aR
		r = S
		s = cn
		t = bk
		u = T
		v = E
		w = K
		x = L
		y = N
		z = O
		A = 12
		goto a
	}
	hm = nU
	goto aY
aZ:
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(dF+2))))
	ff = C
	fg = J
	fh = P
	fi = c
	fj = I
	fk = Q
	fl = F
	fm = eF
	dN = nY
	fn = eG
	fo = B
	fp = eH
	fq = R
	fr = dF
	fs = S
	ft = eI
	fu = eJ
	fv = T
	fw = E
	fx = K
	fy = L
	fz = N
	fA = O
	goto h
a0:
	if L != 0 {
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = bV
		aU = bW
		aV = bX
		ah = B
		av = bY
		aw = R
		aO = bu
		a5 = S
		aq = bZ
		ax = eK
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	}
	eL = base.B2i32(bW != 142)
	if eL == 0 {
		G = C
		aN = J
		ab = P
		H = c
		W = I
		ac = Q
		U = F
		bv = bV
		aE = bX
		D = B
		aS = bY
		ad = R
		bw = bu
		bx = S
		X = bZ
		hL = eL
		by = T
		V = E
		Y = K
		Z = L
		ae = N
		af = O
		co = 1
		goto q
	}
	n0 = base.B2i32(bW != 86)
	if bW != 86 {
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = bV
		aU = n0
		aV = bX
		ah = B
		av = bY
		aw = R
		aO = bu
		a5 = S
		aq = bZ
		ax = eL
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+2))))
	G = C
	aN = J
	ab = P
	H = c
	W = I
	ac = Q
	U = F
	bv = bV
	aE = bX
	D = B
	aS = bY
	ad = R
	bw = bu
	bx = S
	X = bZ
	hL = eL
	by = T
	V = E
	Y = K
	Z = L
	ae = N
	af = O
	co = int32(uint32(n1&16) >> 4)
	goto q
a2:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(dG+2))))
	hp = ho & 8192
	if hp != 0 {
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = eM
		aU = ho
		aV = eN
		ah = B
		av = eO
		aw = R
		aO = dG
		a5 = S
		aq = eP
		ax = hp
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	}
	ff = C
	fg = J
	fh = P
	fi = c
	fj = I
	fk = Q
	fl = F
	fm = eM
	dN = ho
	fn = eN
	fo = B
	fp = eO
	fq = R
	fr = dG
	fs = S
	ft = eP
	fu = hp
	fv = T
	fw = E
	fx = K
	fy = L
	fz = N
	fA = O
	goto h
a4:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(dH+2))))
	ke = base.B2i32(eU&4 == 0)
	if eU&4 == 0 {
		ff = C
		fg = J
		fh = P
		fi = c
		fj = I
		fk = Q
		fl = F
		fm = eQ
		dN = eU
		fn = eR
		fo = B
		fp = eS
		fq = R
		fr = dH
		fs = S
		ft = eT
		fu = ke
		fv = T
		fw = E
		fx = K
		fy = L
		fz = N
		fA = O
		goto h
	}
	ai = C
	as = J
	at = P
	an = c
	ao = I
	au = Q
	ap = F
	a0 = eQ
	aU = eU
	aV = eR
	ah = B
	av = eS
	aw = R
	aO = dH
	a5 = S
	aq = eT
	ax = ke
	ay = T
	az = E
	aA = K
	aB = L
	aC = N
	aD = O
	goto b
a6:
	m.StepsLeft = b - 1
	Fn5413(m, dI, dL, dJ, 0, dK)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		d = dI
		e = eV
		f = eW
		g = eX
		h = dJ
		i = eY
		j = dK
		k = dL
		l = eZ
		n = e0
		o = e1
		p = e2
		q = e4
		r = e5
		s = e6
		t = e7
		u = e8
		v = e9
		w = fa
		x = fb
		y = fc
		z = fd
		A = 13
		goto a
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(dM)+128)) = -2147483648
	fe = dM + 128
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3982(m, 16786193, fe)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		d = fe
		e = hq
		f = hr
		g = hs
		h = ht
		i = hu
		j = hv
		k = hw
		l = hx
		n = hy
		o = dM
		p = hz
		q = hB
		r = hC
		s = hD
		t = hE
		u = hF
		v = hG
		w = hH
		x = hI
		y = hJ
		z = hK
		A = 14
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	kg = dN
	goto bf
bg:
	fB = base.B2i32(uint32(aS) <= uint32(aN - -64))
	if uint32(aS) <= uint32(aN - -64) {
		ai = G
		as = aN
		at = ab
		an = H
		ao = W
		au = ac
		ap = U
		a0 = bv
		aU = co
		aV = aE
		ah = D
		av = aS
		aw = ad
		aO = bw
		a5 = bx
		aq = X
		ax = fB
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	od = base.B2i32(co == 0)
	if co == 0 {
		ai = G
		as = aN
		at = ab
		an = H
		ao = W
		au = ac
		ap = U
		a0 = bv
		aU = od
		aV = aE
		ah = D
		av = aS
		aw = ad
		aO = bw
		a5 = bx
		aq = X
		ax = fB
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	fC = 1
	oe = base.B2i32((bx^fC)&fC == 0)
	if (bx^fC)&fC == 0 {
		ai = G
		as = aN
		at = ab
		an = H
		ao = W
		au = ac
		ap = U
		a0 = bv
		aU = oe
		aV = aE
		ah = D
		av = aS
		aw = ad
		aO = bw
		a5 = bx
		aq = X
		ax = fB
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	hM = aN + 1
	if uint32(aS) <= uint32(hM) {
		aY = hM
		a3 = fB
		a4 = by
		goto c
	}
	a2 = hM
	hN = aN<<2 + by + 4
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(hN)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	switch bm - 54 {
	case 0, 12, 30, 46, 69:
		aY = a2
		a3 = bm
		a4 = bl
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		kk = bm
		goto cV
	case 31:
		goto cW
	case 32, 88:
		goto cX
	case 33:
		goto cY
	default:
	}
	hO = bm - 6
	switch hO {
	case 0, 2:
		aY = a2
		a3 = hO
		a4 = bl
		goto c
	default:
		kk = hO
	}
cV:
	og = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	fF = kk
	fG = og
v:
	oh = base.B2i32(fG&2 == 0)
	if fG&2 == 0 {
		aY = a2
		a3 = fF
		a4 = oh
		goto c
	}
	hQ = fF
w:
	hR = a2 + 1
	oi = base.B2i32(aS != hR)
	if aS != hR {
		a2 = hR
		hN = hN + 4
		goto cU
	}
	aY = aS
	a3 = hQ
	a4 = oi
c:
	kl = aY - aN
	aZ = aY
	dO = kl
	aT = base.B2i32(uint32(kl) < 64)
	ak = a3
	al = a4
	goto bh
cW:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	kj = base.B2i32(fE&8192 == 0)
	if fE&8192 == 0 {
		fF = kj
		fG = fE
		goto v
	}
	aY = a2
	a3 = kj
	a4 = fE
	goto c
cY:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	ki = base.B2i32(fD&4 == 0)
	if fD&4 == 0 {
		fF = ki
		fG = fD
		goto v
	}
	aY = a2
	a3 = ki
	a4 = fD
	goto c
cX:
	if Z != 0 {
		aY = a2
		a3 = bm
		a4 = bl
		goto c
	}
	if bm == 142 {
		hQ = bm
		goto w
	}
	hP = base.B2i32(bm != 86)
	if bm != 86 {
		aY = a2
		a3 = hP
		a4 = bl
		goto c
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bl+2))))
	kh = of & 16
	if kh != 0 {
		hQ = hP
		goto w
	}
	aY = a2
	a3 = hP
	a4 = kh
	goto c
bi:
	km = oj
	goto bj
bk:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(ad == 15) != 0 {
		goto cZ
	}
	am = bw
c0:
	dP = aN
	cp = bv
	ks = dO
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = m.G1
	if oO == 0 {
		goto c2
	}
	fI = ks
c3:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(ad == 16) != 0 {
		goto c4
	}
	fJ = fI
c5:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(ad == 17) != 0 {
		goto c6
	}
	kt = fJ
c7:
	oX = m.G1
	if oX == 0 {
		goto c8
	}
	fL = dP
	kw = cp
	dQ = kt
c9:
	oY = m.G1
	if oY != 0 {
		goto da
	}
	fM = base.B2i32(am == 0)
db:
	oZ = m.G1
	if oZ == 0 {
		goto dc
	}
	hT = fM
dd:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(ad == 18) != 0 {
		goto de
	}
df:
	dR = hT
k:
	o3 = m.G1
	if o3 != 0 {
		goto dg
	}
	bz = fL - 1
dh:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(ad == 19) != 0 {
		goto di
	}
	kB = dR
dj:
	px = m.G1
	if px != 0 {
		goto dk
	}
	fO = base.B2i32(aE == 0)
dl:
	py = m.G1
	if py == 0 {
		goto dm
	}
	fP = fO
	fQ = aZ
	fR = aE
	dS = dQ
dn:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(ad == 20) != 0 {
		goto do
	}
	cq = fP
dp:
	pE = m.G1
	if pE == 0 {
		goto dq
	}
	kG = cq
	hV = fQ
	hW = fR
	dT = dS
dr:
	pF = m.G1
	if pF == 0 {
		goto ds
	}
	fS = kG
	dU = hV
	dV = hW
	fT = aT
dt:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(ad == 21) != 0 {
		goto du
	}
	hX = fS
dv:
	pM = m.G1
	if pM == 0 {
		cV = G
		cW = bz
		cX = ab
		cY = H
		cZ = W
		c0 = ac
		c1 = U
		c2 = hX
		c3 = dU
		c4 = dV
		c5 = D
		c6 = dT
		c7 = ad
		c8 = am
		c9 = fT
		da = X
		db = ak
		dc = al
		dd = V
		de = Y
		df = Z
		dg = ae
		dh = af
		goto d
	}
	bA = bz
	hY = hX
	fU = dU
	fV = dV
	bB = dT
	dW = am
	hZ = fT
	goto bl
cZ:
	ol = m.G1
	if ol == 2 {
		goto dw
	}
	fH = dO
dx:
	os = m.G1
	ot = m.G1
	if ot == 2 {
		goto dy
	}
	kn = 0
dz:
	if base.B2i32(os == 0)|base.B2i32(kn == 0) != 0 {
		goto dA
	}
	kp = fH
dB:
	oC = m.G1
	if oC == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oN = m.G1
	if oN == 1 {
		d = G
		e = aN
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = bv
		l = aZ
		n = aE
		o = D
		p = dO
		q = bw
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 15
		goto a
	}
	am = kr
	goto c0
dw:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	fH = or
	goto dx
dD:
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = ko
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	kq = 4
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + kq
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = fH
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + kq
	kr = 0
	goto x
dy:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 4
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	kn = oz
	goto dz
dA:
	ko = 0
	m.StepsLeft = b - 1
	oA = Fn3032(m, ko, fH)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		goto dD
	}
	kp = oA
	goto dB
dC:
	kr = kp
	goto x
c2:
	oP = *(*int32)(unsafe.Add(a, uint32(Y)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP+cp)))
	fI = oQ
	goto c3
c4:
	m.StepsLeft = b - 1
	oS = Fn5438(m, G, fI, U)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		d = G
		e = dP
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = cp
		l = aZ
		n = aE
		o = D
		p = fI
		q = am
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 16
		goto a
	}
	fJ = oS
	goto c5
c6:
	m.StepsLeft = b - 1
	oV = Fn3046(m, am, fJ)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		d = G
		e = dP
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = cp
		l = aZ
		n = aE
		o = D
		p = fJ
		q = am
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 17
		goto a
	}
	kt = oV
	goto c7
c8:
	ku = cp + 4
	fK = dP + 1
	kv = base.B2i32(aZ != fK)
	if aZ != fK {
		dP = fK
		cp = ku
		ks = kv
		goto c1
	}
	fL = fK
	kw = ku
	dQ = kv
	goto c9
da:
	fM = kw
	goto db
dc:
	if fM != 0 {
		dR = fM
		goto k
	}
	kx = am & 3
	if kx != 0 {
		dR = kx
		goto k
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	hS = o0 & 8
	if hS != 0 {
		dR = hS
		goto k
	}
	hT = hS
	goto dd
de:
	m.StepsLeft = b - 1
	Fn8400(m, am)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		d = G
		e = fL
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = hT
		l = aZ
		n = aE
		o = D
		p = dQ
		q = am
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 18
		goto a
	}
	goto df
dg:
	bz = fL
	goto dh
di:
	o5 = m.G1
	if o5 == 2 {
		goto dE
	}
	fN = am
dF:
	pc = m.G1
	pd = m.G1
	if pd == 2 {
		goto dG
	}
	ky = 0
dH:
	if base.B2i32(pc == 0)|base.B2i32(ky == 0) != 0 {
		goto dI
	}
dJ:
	pl = m.G1
	if pl == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	pw = m.G1
	if pw == 1 {
		d = G
		e = bz
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = dR
		l = aZ
		n = aE
		o = D
		p = dQ
		q = am
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 19
		goto a
	}
	kB = kA
	goto dj
dE:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 4
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	fN = pb
	goto dF
dL:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	kz = 4
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + kz
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = fN
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + kz
	kA = 0
	goto y
dG:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	ky = pj
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn6599(m, fN)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		goto dL
	}
	goto dJ
dK:
	kA = fN
	goto y
dk:
	fO = kB
	goto dl
dm:
	if fO != 0 {
		kG = fO
		hV = aZ
		hW = aE
		dT = dQ
		goto dr
	}
	pz = *(*int32)(unsafe.Add(a, uint32(H+4)))
	pA = *(*int32)(unsafe.Add(a, uint32(H)))
	kC = 1
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = aE<<(uint(kC)%32) | kC
	if X != 0 {
		goto dM
	}
	kD = 52
dN:
	fP = pz
	fQ = pA
	fR = D + 48
	dS = kD
	goto dn
dM:
	kD = 45
	goto dN
do:
	kE = 1
	m.StepsLeft = b - 1
	pC = Fn5386(m, G, fQ, fP, dS, kE, fR)
	a = m.M
	b = m.StepsLeft
	pD = m.G1
	if pD == kE {
		d = G
		e = bz
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fP
		l = fQ
		n = fR
		o = D
		p = dS
		q = am
		r = aT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 20
		goto a
	}
	cq = pC
	goto dp
dq:
	hU = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(cq+8))) = hU
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	kF = hU + 4
	*(*int32)(unsafe.Add(a, uint32(kF))) = cq
	bG = G
	cr = bz
	cs = ab
	bn = H
	ct = W
	cu = ac
	cv = U
	h8 = cq
	h9 = kF
	ia = hU
	bH = D
	ib = dS
	cw = ad
	dY = am
	ga = aT
	cx = X
	cy = ak
	cz = al
	bI = V
	cA = Y
	cB = Z
	cC = ae
	cD = af
	goto r
ds:
	pG = base.B2i32(X == 0)
	if X == 0 {
		bG = G
		cr = bz
		cs = ab
		bn = H
		ct = W
		cu = ac
		cv = U
		h8 = pG
		h9 = hV
		ia = hW
		bH = D
		ib = dT
		cw = ad
		dY = am
		ga = aT
		cx = X
		cy = ak
		cz = al
		bI = V
		cA = Y
		cB = Z
		cC = ae
		cD = af
		goto r
	}
	pH = *(*int32)(unsafe.Add(a, uint32(H+4)))
	pI = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = am
	fS = pH
	dU = D + 16
	dV = pI
	fT = 0
	goto dt
du:
	kH = 1
	m.StepsLeft = b - 1
	pK = Fn5386(m, G, dV, fS, 47, kH, dU)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == kH {
		d = G
		e = bz
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fS
		l = dU
		n = dV
		o = D
		p = dT
		q = am
		r = fT
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 21
		goto a
	}
	hX = pK
	goto dv
bm:
	m.StepsLeft = b - 1
	Fn5413(m, G, dW, W, 0, U)
	a = m.M
	b = m.StepsLeft
	pO = m.G1
	if pO == 1 {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = hY
		l = fU
		n = fV
		o = D
		p = bB
		q = dW
		r = hZ
		s = X
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 22
		goto a
	}
	goto bn
bo:
	h0 = 1
	fW = fV + h0
	pQ = base.B2i32(fW < 256)
	if fW < 256 {
		bM = G
		d3 = bA
		b5 = ab
		bo = H
		bN = W
		b6 = ac
		b7 = U
		gG = pQ
		b8 = fU
		a6 = fW
		bp = D
		gH = bB
		b9 = ad
		ca = dW
		cb = h0
		bO = X
		cc = ak
		cd = al
		ce = V
		cf = Y
		cg = Z
		ch = ae
		ci = af
		goto i
	}
	kI = 1
	pR = *(*int32)(unsafe.Add(a, uint32(H+4)))
	pS = *(*int32)(unsafe.Add(a, uint32(H)))
	fX = fW<<(uint(kI)%32) | kI
	b0 = base.B2i32(X == 0)
	bC = pR
	bD = pS
	h1 = h0
	goto bp
bq:
	if b0 != 0 {
		h3 = fX
		kK = h1
		kL = X
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = fX
	fY = D - -64
	fZ = 1
	f0 = 0
	goto br
bs:
	kJ = 1
	m.StepsLeft = b - 1
	pV = Fn5386(m, G, bD, bC, 45, kJ, fY)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == kJ {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fY
		l = b0
		n = bC
		o = D
		p = bB
		q = bD
		r = fZ
		s = f0
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 23
		goto a
	}
	h2 = pV
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = h3
	f1 = D + 80
	f2 = 1
	f3 = 0
	goto bw
bx:
	kM = 1
	m.StepsLeft = b - 1
	p0 = Fn5386(m, G, bD, bC, 52, kM, f1)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == kM {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = f1
		l = b0
		n = bC
		o = D
		p = bB
		q = bD
		r = f2
		s = f3
		t = ak
		u = al
		v = V
		w = Y
		x = Z
		y = ae
		z = af
		A = 24
		goto a
	}
	h4 = p0
	goto by
bz:
	dX = a5
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5413(m, ai, aO, ao, 0, ap)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		d = ai
		e = as
		f = at
		g = an
		h = ao
		i = au
		j = ap
		k = a0
		l = aU
		n = aV
		o = ah
		p = av
		q = aO
		r = dX
		s = aq
		t = ax
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = 25
		goto a
	}
	goto bC
bD:
	f4 = aV + 1
	p7 = base.B2i32(f4 < 256)
	if f4 < 256 {
		bM = ai
		d3 = as
		b5 = at
		bo = an
		bN = ao
		b6 = au
		b7 = ap
		gG = p7
		b8 = aU
		a6 = f4
		bp = ah
		gH = av
		b9 = aw
		ca = aO
		cb = dX
		bO = aq
		cc = ax
		cd = ay
		ce = az
		cf = aA
		cg = aB
		ch = aC
		ci = aD
		goto i
	}
	kN = 1
	p8 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	p9 = *(*int32)(unsafe.Add(a, uint32(an)))
	f5 = f4<<(uint(kN)%32) | kN
	b1 = base.B2i32(aq == 0)
	bE = p8
	bF = p9
	goto bE
bF:
	if b1 != 0 {
		h6 = f5
		kP = dX
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+96)) = f5
	f6 = ah + 96
	f7 = 0
	goto bG
bH:
	kO = 1
	m.StepsLeft = b - 1
	qc = Fn5386(m, ai, bF, bE, 45, kO, f6)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == kO {
		d = ai
		e = as
		f = at
		g = an
		h = ao
		i = au
		j = ap
		k = f6
		l = b1
		n = bE
		o = ah
		p = av
		q = bF
		r = f7
		s = aq
		t = ax
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = 26
		goto a
	}
	h5 = qc
	goto bI
bK:
	*(*int32)(unsafe.Add(a, uint32(ah)+112)) = h6
	f8 = ah + 112
	f9 = 0
	goto bL
bM:
	kQ = 1
	m.StepsLeft = b - 1
	qh = Fn5386(m, ai, bF, bE, 52, kQ, f8)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == kQ {
		d = ai
		e = as
		f = at
		g = an
		h = ao
		i = au
		j = ap
		k = f8
		l = b1
		n = bE
		o = ah
		p = av
		q = bF
		r = f9
		s = aq
		t = ax
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = 27
		goto a
	}
	h7 = qh
	goto bN
bO:
	kR = bn + 4
	ql = *(*int32)(unsafe.Add(a, uint32(kR)))
	qm = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bH)+32)) = dY
	gb = ql
	gc = qm
	cE = kR
	cF = bH + 32
	goto bP
bQ:
	kS = 1
	m.StepsLeft = b - 1
	qo = Fn5386(m, bG, gc, gb, 7, kS, cF)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == kS {
		d = bG
		e = cr
		f = cs
		g = bn
		h = ct
		i = cu
		j = cv
		k = gb
		l = gc
		n = cE
		o = bH
		p = cF
		q = dY
		r = ga
		s = cx
		t = cy
		u = cz
		v = bI
		w = cA
		x = cB
		y = cC
		z = cD
		A = 28
		goto a
	}
	dZ = qo
	goto bR
bS:
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = ic
	*(*int32)(unsafe.Add(a, uint32(bI))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ic+4))) = dZ
	qr = *(*int32)(unsafe.Add(a, uint32(cE)))
	qs = *(*int32)(unsafe.Add(a, uint32(bn)))
	gd = qs
	d0 = qr
	ge = ic
	gf = 0
	goto bT
bU:
	kT = 0
	m.StepsLeft = b - 1
	qu = Fn5383(m, bG, gd, d0, 51, kT, kT)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		d = bG
		e = cr
		f = cs
		g = bn
		h = ct
		i = cu
		j = cv
		k = gd
		l = d0
		n = cE
		o = bH
		p = cF
		q = ge
		r = gf
		s = cx
		t = cy
		u = cz
		v = bI
		w = cA
		x = cB
		y = cC
		z = cD
		A = 29
		goto a
	}
	id = qu
	goto bV
bW:
	qy = *(*int32)(unsafe.Add(a, uint32(bK)))
	qz = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	d1 = qz
	gh = base.B2i32(b2 == 0)
	b3 = qy
	goto bX
bY:
	if gh != 0 {
		gj = d1
		ij = gh
		kV = gg
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+144)) = 6
	d2 = bL + 144
	gi = 0
	goto bZ
b0:
	kU = 1
	m.StepsLeft = b - 1
	qC = Fn5386(m, bJ, b3, d1, 53, kU, d2)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == kU {
		d = bJ
		e = cG
		f = cH
		g = bK
		h = cI
		i = cJ
		j = cK
		k = d1
		l = d2
		n = b3
		o = bL
		p = cL
		q = cN
		r = gi
		s = b2
		t = cO
		u = cP
		v = cQ
		w = cR
		x = cS
		y = cT
		z = cU
		A = 30
		goto a
	}
	ii = qC
	goto b1
b3:
	ik = kV
	goto b4
b5:
	kW = 0
	m.StepsLeft = b - 1
	qH = Fn5383(m, bJ, b3, gj, 51, kW, kW)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		d = bJ
		e = cG
		f = cH
		g = bK
		h = cI
		i = cJ
		j = cK
		k = gj
		l = ij
		n = b3
		o = bL
		p = cL
		q = cN
		r = ik
		s = b2
		t = cO
		u = cP
		v = cQ
		w = cR
		x = cS
		y = cT
		z = cU
		A = 31
		goto a
	}
	kX = qH
	goto b6
b7:
	kY = da
	goto b8
b9:
	kZ = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = kZ
	*(*int32)(unsafe.Add(a, uint32(di))) = b4
	k0 = kZ + 4
	*(*int32)(unsafe.Add(a, uint32(k0))) = b4
	k1 = k0
	k2 = 0
	goto ca
cb:
	gI = d3 + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	k3 = base.B2i32(uint32(gI) < uint32(gJ))
	if uint32(gI) < uint32(gJ) {
		C = bM
		J = gI
		P = b5
		c = bo
		I = bN
		Q = b6
		F = b7
		jq = k3
		jr = b8
		aH = a6
		B = bp
		aQ = gJ
		R = b9
		js = ca
		S = cb
		aI = bO
		jt = cc
		ju = cd
		E = ce
		K = cf
		L = cg
		N = ch
		O = ci
		goto af
	}
	k4 = gI
	il = k3
	gK = gJ
	goto cc
cd:
	qN = base.B2i32(a6 == 0)
	if a6 == 0 {
		gO = bM
		io = qN
		ip = b5
		d5 = bo
		gP = bN
		gQ = b6
		iq = b7
		ir = il
		is = b8
		it = a6
		d6 = bp
		iu = gK
		iv = b9
		iw = ca
		ix = cb
		iy = bO
		iz = cc
		iA = cd
		iB = ce
		iC = cf
		iD = cg
		iE = ch
		iF = ci
		goto s
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	qP = *(*int32)(unsafe.Add(a, uint32(bo)))
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = a6<<(uint(k5)%32) | k5
	if bO != 0 {
		goto dO
	}
	k6 = 52
dP:
	gL = qO
	gM = k6
	gN = qP
	goto ce
dO:
	k6 = 45
	goto dP
cf:
	k7 = 1
	m.StepsLeft = b - 1
	qR = Fn5386(m, bM, gN, gL, gM, k7, bp)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == k7 {
		d = bM
		e = gL
		f = gM
		g = bo
		h = bN
		i = b6
		j = b7
		k = gN
		l = b8
		n = a6
		o = bp
		p = gK
		q = ca
		r = cb
		s = bO
		t = cc
		u = cd
		v = ce
		w = cf
		x = cg
		y = ch
		z = ci
		A = 32
		goto a
	}
	d4 = qR
	goto cg
ch:
	im = bN + 12
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(d4+8))) = in
	*(*int32)(unsafe.Add(a, uint32(im))) = d4
	k8 = in + 4
	*(*int32)(unsafe.Add(a, uint32(k8))) = d4
	k9 = k8
	la = im
	lb = in
	goto ci
cj:
	if gQ == 0 {
		d8 = d6
		goto e
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	qW = *(*int32)(unsafe.Add(a, uint32(d5)))
	gR = qW
	iG = qV
	goto ck
cl:
	lc = 0
	m.StepsLeft = b - 1
	qY = Fn5383(m, gO, gR, iG, 9, lc, lc)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		d = gO
		e = gR
		f = iG
		g = d5
		h = gP
		i = gQ
		j = iq
		k = ir
		l = is
		n = it
		o = d6
		p = iu
		q = iw
		r = ix
		s = iy
		t = iz
		u = iA
		v = iB
		w = iC
		x = iD
		y = iE
		z = iF
		A = 33
		goto a
	}
	ld = qY
	goto cm
cn:
	le = iH + 12
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(d7+8))) = lf
	*(*int32)(unsafe.Add(a, uint32(le))) = d7
	*(*int32)(unsafe.Add(a, uint32(lf+4))) = d7
	goto co
cp:
	m.G0 = d8 + 256
	goto cq
}
func Fn6518(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, na, nb, nc, nd, ne, O, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, ab, hK, hL, bx, by, bz, aK, aL int32
	var aM, a5, aN, a6, aO, aP, K, H, I, nw, nx, ny, nz, nA, nB, nC int32
	var e, nD, nE, e2, cB, c, nF, hM, hN, nG, hO, hP, e3, bA, bB, nH int32
	var bC, hQ, e4, e5, e6, nI, hR, nJ, nK, hS, e7, nL, hT, nM, cC, a7 int32
	var hU, hV, P, hW, X, U, V, aQ, hX, e8, hY, cD, cE, G, cF, bD int32
	var nN, bE, hZ, nO, nP, nQ, h0, e9, nR, nS, fa, cG, h1, nT, fb, nU int32
	var nV, h2, cH, bF, ai, cI, C, Y, nW, nX, nY, h3, nZ, h4, n0, n1 int32
	var h5, bG, ak, n2, n3, h6, h7, bH, cJ, n4, n5, n6, n7, n8, n9, oa int32
	var ob, oc, cK, od, oe, of, og, oh, oi, oj, ok, h8, h9, ol, om, ia int32
	var on, oo, op, oq, or, os, ib, ot, ou, ov, ow, ox, ic, oy, id, oz int32
	var oA, ie, fc, ac, oB, oC, ig, ih, cL, aj, oD, cM, oE, oF, oG, oH int32
	var oI, oJ, cN, oK, oL, oM, oN, fd, fe, cO, ff, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, ii, ij, oW, oX, ik, oY, oZ, o0, o1, o2, o3, o4, cP int32
	var o5, o6, o7, il, o8, im, o9, in, cQ, fg, pa, io, ip, iq, pb, cR int32
	var ir, fh, cS, pc, fi, pd, pe, pf, pg, ph, is, pi, pj, it, iu, pk int32
	var pl, pm, pn, po, pp, pq, iv, pr, ps, fj, iw, fk, fl, pt, ix, pu int32
	var pv, pw, px, py, pz, pA, pB, iy, pC, pD, pE, pF, pG, cT, pH, pI int32
	var pJ, pK, pL, pM, cU, pN, pO, pP, pQ, fm, fn, cV, fo, pR, pS, pT int32
	var pU, pV, pW, pX, pY, iz, iA, pZ, p0, iB, p1, p2, p3, p4, p5, p6 int32
	var p7, cW, p8, p9, qa, iC, qb, iD, qc, cX, iE, iF, iG, fp, aR, qd int32
	var cY, qe, qf, qg, qh, qi, cZ, qj, qk, ql, qm, ar, iH, fq, iI, qn int32
	var qo, qp, qq, qr, qs, qt, fr, qu, qv, iJ, c0, bI, qw, c1, iK, fs int32
	var bJ, qx, iL, iM, qy, qz, c2, qA, qB, iN, qC, a8, iO, iP, iQ, ft int32
	var fu, qD, iR, iS, qE, qF, iT, qG, qH, iU, iV, iW, qI, qJ, qK, qL int32
	var qM, qN, c3, qO, qP, qQ, qR, qS, iX, iY, qT, qU, fv, iZ, qV, fw int32
	var c4, c5, qW, fx, qX, qY, qZ, q0, q1, i0, q2, q3, i1, i2, q4, q5 int32
	var q6, q7, q8, q9, ra, i3, rb, rc, fy, i4, fz, fA, rd, i5, re, rf int32
	var rg, rh, ri, rj, rk, rl, i6, rm, rn, ro, rp, rq, rr, c6, a9, i7 int32
	var c7, rs, i8, fB, fC, rt, ru, rv, i9, ba, c8, fD, bK, rw, fE, c9 int32
	var bL, rx, ry, rz, fF, rA, fG, da, fH, db, rB, rC, rD, rE, rF, rG int32
	var ja, rH, rI, dc, fI, rJ, rK, rL, rM, rN, rO, rP, fJ, rQ, jb, rR int32
	var rS, fK, rT, jc, rU, rV, jd, je, rW, rX, rY, rZ, r0, r1, jf, r2 int32
	var r3, r4, r5, r6, bb, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, r7, r8, r9, bY, bc, as, bZ, aS, at, au, av, d, aC, aw, b0 int32
	var ax, sa, jg, sb, sc, sd, se, sf, sg, sh, jh, si, sj, sk, sl, sm int32
	var sn, so, ji, sp, sq, dd, sr, jj, ss, st, fL, su, sv, sw, sx, sy int32
	var sz, jk, sA, sB, sC, sD, sE, jl, sF, z, sG, jm, sH, de, x, sI int32
	var sJ, sK, df, sL, sM, dg, sN, sO, sP, dh, sQ, jn, sR, b1, b2, sS int32
	var sT, sU, y, sV, jo, di, L, sW, jp, jq, Z, ad, jr, js, fM, bd int32
	var b3, dj, J, dk, dl, sX, b4, jt, sY, sZ, s0, ju, dm, s1, s2, dn int32
	var fN, jv, s3, fO, fP, aa, ae, af, ag, s4, fQ, s5, s6, s7, s8, s9 int32
	var do, ta, tb, tc, td, fR, dp, jw, jx, te, tf, tg, th, ti, tj, tk int32
	var jy, tl, tm, fS, fT, dq, tn, jz, to, tp, jA, tq, tr, jB, ts, tt int32
	var tu, tv, tw, tx, dr, ty, tz, tA, jC, tB, ds, tC, dt, tD, jD, be int32
	var b5, jE, jF, tE, du, jG, fU, bf, tF, fV, tG, tH, tI, tJ, tK, dv int32
	var tL, tM, tN, tO, fW, dw, jH, jI, tP, tQ, tR, tS, tT, tU, tV, jJ int32
	var tW, tX, fX, fY, dx, tY, jK, tZ, t0, jL, t1, t2, jM, t3, t4, t5 int32
	var t6, t7, t8, dy, t9, ua, ub, jN, uc, bg, ud, jO, ue, jP, dz, jQ int32
	var jR, fZ, f0, uf, ug, dA, dB, uh, ui, uj, dC, b6, dD, dE, dF, uk int32
	var jS, jT, jU, f1, f2, f3, f4, ul, um, dG, un, uo, up, aD, jV, f5 int32
	var aE, an, uq, dH, ur, jW, jX, f6, al, us, jY, ut, uu, dI, uv, uw int32
	var ux, f7, uy, f8, uz, uA, uB, uC, uD, dJ, uE, uF, uG, uH, f9, dK int32
	var jZ, j0, uI, uJ, uK, uL, uM, uN, uO, j1, uP, uQ, ga, gb, dL, uR int32
	var j2, uS, uT, j3, uU, uV, j4, uW, uX, uY, uZ, u0, u1, dM, u2, u3 int32
	var u4, j5, u5, b7, u6, j6, j7, bh, gc, dN, u7, u8, u9, gd, va, dO int32
	var vb, ge, vc, vd, ve, vf, vg, dP, vh, vi, vj, vk, gf, dQ, j8, j9 int32
	var vl, vm, vn, vo, vp, vq, vr, ka, vs, vt, gg, gh, dR, vu, kb, vv int32
	var vw, kc, vx, vy, kd, vz, vA, vB, vC, vD, vE, dS, vF, vG, vH, ke int32
	var vI, dT, vJ, gi, kf, dU, dV, dW, dX, vK, dY, dZ, aF, aG, aH, aI int32
	var b8, aJ, D, E, F, vL, kg, d0, b9, vM, gj, vN, kh, d1, d2, gk int32
	var vO, bi, vP, vQ, vR, vS, vT, aT, vU, vV, vW, vX, vY, vZ, v0, gl int32
	var ca, gm, ki, kj, d3, d4, v1, v2, v3, v4, v5, v6, v7, d5, v8, v9 int32
	var kk, d6, d7, wa, wb, d8, wc, kl, km, wd, we, cb, wf, kn, d9, wg int32
	var ko, wh, kp, wi, bj, wj, kq, wk, kr, gn, gp, wl, wm, wn, gq, wo int32
	var gr, gs, gt, gu, gv, wp, wq, wr, ws, wt, wu, aU, wv, ww, wx, ks int32
	var wy, kt, ku, kv, cc, wz, wA, wB, kw, kx, gw, bk, A, wC, cd, wD int32
	var ky, wE, kz, wF, wG, wH, wI, wJ, wK, wL, kA, wM, wN, wO, wP, wQ int32
	var wR, wS, kB, wT, wU, ea, wV, kC, wW, wX, gx, wY, wZ, w0, w1, w2 int32
	var w3, kD, w4, w5, w6, w7, w8, kE, w9, gy, xa, gz, xb, xc, xd, xe int32
	var xf, xg, xh, xi, gA, xj, xk, xl, xm, xn, xo, xp, xq, kF, xr, xs int32
	var kG, xt, xu, xv, xw, xx, xy, kH, xz, xA, xB, xC, xD, kI, xE, kJ int32
	var B, xF, kK, eb, xG, kL, Q, kM, kN, W, gB, T, R, ec, kO, ce int32
	var xH, ed, xI, xJ, kP, ee, xK, xL, gC, xM, ay, ef, gD, xN, gE, xO int32
	var xP, xQ, xR, xS, kQ, xT, xU, eg, kR, xV, xW, xX, xY, xZ, x0, x1 int32
	var kS, x2, kT, aV, kU, x3, x4, x5, kV, x6, x7, gF, x8, kW, x9, ya int32
	var yb, yc, yd, ye, yf, kX, yg, yh, yi, kY, yj, kZ, yk, k0, yl, k1 int32
	var k2, eh, ei, az, ym, k3, yn, yo, yp, k4, bl, yq, k5, k6, yr, ys int32
	var gG, yt, ej, yu, yv, ek, yw, yx, yy, k7, yz, yA, yB, yC, k8, k9 int32
	var el, bm, am, yD, la, yE, gH, yF, yG, yH, yI, yJ, em, yK, yL, yM int32
	var yN, gI, gJ, lb, lc, yO, yP, yQ, yR, yS, yT, yU, ld, yV, yW, cf int32
	var en, eo, gK, yX, le, yY, yZ, lf, y0, y1, gL, lg, y2, y3, y4, y5 int32
	var y6, y7, ep, y8, y9, za, lh, zb, gM, zc, gN, zd, eq, ze, gO, zf int32
	var zg, zh, zi, zj, li, zk, zl, er, lj, zm, zn, zo, zp, zq, zr, zs int32
	var lk, zt, ll, aW, lm, zu, zv, zw, ln, zx, zy, gP, zz, lo, zA, zB int32
	var zC, zD, zE, zF, zG, lp, zH, zI, zJ, lq, zK, lr, zL, ls, zM, lt int32
	var lu, es, aX, aY, zN, lv, zO, zP, zQ, lw, cg, zR, lx, ly, zS, zT int32
	var gQ, zU, zV, et, zW, zX, zY, lz, zZ, z0, eu, z1, z2, z3, lA, gR int32
	var gS, gT, z4, gU, gV, gW, ev, z5, gX, z6, z7, z8, z9, Aa, gY, Ab int32
	var Ac, Ad, ew, lB, lC, Ae, Af, Ag, Ah, Ai, Aj, Ak, gZ, Al, Am, lD int32
	var An, ex, g0, Ao, lE, Ap, Aq, g1, Ar, As, At, lF, Au, Av, lG, lH int32
	var Aw, Ax, Ay, Az, AA, AB, g2, AC, AD, AE, AF, AG, g3, g4, g5, ey int32
	var AH, g6, AI, AJ, AK, AL, AM, g7, AN, AO, AP, ez, lI, lJ, AQ, AR int32
	var AS, AT, AU, AV, AW, g8, AX, AY, lK, AZ, eA, g9, A0, lL, A1, A2 int32
	var ha, A3, A4, A5, lM, A6, A7, lN, lO, A8, A9, Ba, Bb, Bc, Bd, hb int32
	var Be, Bf, Bg, Bh, Bi, ch, bn, aZ, a0, ao, ci, ap, aq, Bj, bo, Bk int32
	var Bl, Bm, Bn, Bo, cj, Bp, Bq, Br, Bs, Bt, eB, lP, lQ, lR, lS, Bu int32
	var Bv, Bw, Bx, By, Bz, BA, eC, BB, BC, lT, lU, lV, hc, BD, BE, ck int32
	var cl, cm, eD, BF, lW, eE, BG, lX, BH, BI, cn, BJ, lY, bp, lZ, BK int32
	var l1, eF, BL, BM, l2, BN, bq, BO, hd, BP, l3, BQ, BR, he, BS, BT int32
	var l4, BU, hf, hg, hh, hi, BV, BW, BX, BY, BZ, B0, co, B1, B2, B3 int32
	var l5, B4, ah, B5, l6, hj, B6, B7, B8, l7, B9, hk, Ca, l8, eG, hl int32
	var Cb, cp, Cc, Cd, Ce, Cf, Cg, cq, Ch, Ci, Cj, Ck, Cl, eH, l9, ma int32
	var mb, mc, Cm, Cn, Co, Cp, Cq, Cr, Cs, eI, Ct, Cu, md, me, mf, hm int32
	var Cv, Cw, cr, cs, ct, eJ, Cx, mg, eK, Cy, mh, Cz, CA, cu, CB, mi int32
	var br, mj, CC, mk, eL, CD, CE, ml, CF, bs, CG, hn, CH, mm, CI, CJ int32
	var ho, CK, CL, mn, CM, hp, hq, hr, hs, CN, CO, CP, CQ, CR, CS, cv int32
	var CT, CU, CV, mo, CW, aA, CX, mp, CY, CZ, C0, cw, mq, eM, ht, a1 int32
	var C1, mr, ms, hu, C2, eN, C3, C4, C5, mt, C6, aB, C7, eO, C8, eP int32
	var C9, mu, eQ, Da, hv, bt, mv, mw, mx, my, hw, mz, mA, mB, hx, mC int32
	var mD, Db, cx, mE, cy, mF, mG, mH, mI, eR, Dc, eS, Dd, De, Df, mJ int32
	var Dg, eT, Dh, hy, Di, Dj, Dk, Dl, Dm, mK, Dn, Do, eU, mL, Dp, Dq int32
	var Dr, Ds, Dt, Du, Dv, mM, Dw, mN, a2, mO, Dx, Dy, Dz, mP, DA, DB int32
	var hz, DC, mQ, DD, DE, DF, DG, DH, DI, DJ, mR, DK, DL, DM, mS, DN int32
	var mT, DO, DP, DQ, hA, bu, DR, bv, DS, DT, DU, DV, DW, a3, DX, DY int32
	var DZ, D0, D1, D2, D3, hB, cz, hC, mU, mV, eV, eW, D4, D5, D6, D7 int32
	var D8, D9, Ea, eX, Eb, Ec, mW, eY, eZ, Ed, Ee, e0, Ef, mX, mY, Eg int32
	var Eh, cA, Ei, mZ, e1, Ej, m0, Ek, m1, El, bw, Em, m2, En, m3, hD int32
	var hE, Eo, Ep, Eq, m4, Er, hF, hG, hH, hI, hJ, Es, Et, Eu, Ev, Ew int32
	var Ex, a4, Ey, Ez, EA, EB, EC, m5, m6, ED, EE, m7, m8, EF, EG, m9 int32
	var EH, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, EI, EJ, EK, EL, EM, EN, S, EO, EP, EQ int32
	_ = qC
	N = 0
	na = m.G1
	if na == 2 {
		goto U
	}
	ab = l0
	hK = N
	hL = N
	bx = N
	by = N
	bz = N
	aK = N
	aL = N
	aM = N
	a5 = N
	aN = N
	a6 = N
	aO = N
	aP = N
	K = N
	H = N
	I = N
V:
	nw = m.G1
	if nw == 2 {
		goto W
	}
	e = N
X:
	nD = m.G1
	if nD == 0 {
		goto Y
	}
	cB = hK
	c = hL
Z:
	nF = m.G1
	if nF == 0 {
		goto aa
	}
	e3 = cB
	bA = bx
	bB = by
ab:
	nH = m.G1
	if nH == 0 {
		goto ac
	}
	e5 = e3
	e6 = bz
ad:
	nI = m.G1
	hR = 0
	if base.B2i32(nI == hR)|base.B2i32(e == hR) != 0 {
		goto ae
	}
af:
	nK = m.G1
	if nK == 0 {
		goto ag
	}
	hS = e5
	e7 = e6
ah:
	nL = m.G1
	if nL == 0 {
		goto ai
	}
	hV = hS
	P = e7
	hW = aM
	X = a5
	U = a6
	V = aP
aj:
	aQ = ab
	hX = hV
	e8 = bA
	hY = bB
	cD = aK
	cE = aL
	G = hW
	cF = aN
	bD = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = m.G1
	if nN == 0 {
		goto al
	}
	cH = hX
	bF = e8
	ai = hY
	cI = cD
	C = cE
	Y = cF
am:
	nW = m.G1
	if nW|cI == 0 {
		goto an
	}
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
	h4 = bF
ap:
	n0 = m.G1
	if n0 == 0 {
		goto aq
	}
	h5 = cH
ar:
	bG = h5
	ak = h4
as:
	n2 = m.G1
	if n2 == 0 {
		goto at
	}
	bH = cI
	cJ = bD
au:
	n4 = m.G1
	if n4|cJ == 0 {
		goto av
	}
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(e == 2) != 0 {
		goto aw
	}
	id = bH
ax:
	oz = m.G1
	if oz == 0 {
		goto ay
	}
	ie = bG
az:
	fc = ie
	ac = id
aA:
	oB = m.G1
	if oB == 0 {
		goto aB
	}
	cL = fc
	aj = cJ
aC:
	oD = m.G1
	if oD == 0 {
		goto aD
	}
	cM = aQ
aE:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(e == 3) != 0 {
		goto aF
	}
	im = cM
aG:
	o9 = m.G1
	if o9 == 0 {
		goto aH
	}
	cQ = im
	fg = cL
aI:
	pa = m.G1
	if cQ != 0 {
		goto aJ
	}
	io = 1
aK:
	if io != 0 {
		goto aL
	}
	fp = cQ
	aR = fg
aM:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(e == 6) != 0 {
		goto aN
	}
aO:
	qS = m.G1
	if qS == 0 {
		goto aP
	}
	fw = fp
	c4 = ak
	c5 = ai
aQ:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(e == 7) != 0 {
		goto aR
	}
aS:
	rq = m.G1
	if rq == 0 {
		goto aT
	}
	c6 = fw
	a9 = aR
	i7 = c4
	c7 = c5
aU:
	rs = m.G1
	if rs == 0 {
		goto aV
	}
	fC = i7
aW:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(e == 8) != 0 {
		goto aX
	}
	i9 = a9
aY:
	ba = c6
	c8 = i9
	fD = fC
	bK = c7
l:
	rw = m.G1
	if rw == 0 {
		goto aZ
	}
	c9 = c8
	bL = fD
a0:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(e == 9) != 0 {
		goto a1
	}
	fF = c9
a2:
	rA = m.G1
	if rA == 0 {
		goto a3
	}
	fG = ba
	da = fF
	fH = bL
	db = bK
a4:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(e == 10) != 0 {
		goto a5
	}
a6:
	r6 = m.G1
	if r6 == 0 {
		goto a7
	}
	bb = fG
	bM = da
	bN = fH
	bO = db
	bP = P
	bQ = ac
	bR = C
	bS = G
	bT = X
	bU = Y
	bV = U
	bW = aj
	bX = V
d:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(e == 11) != 0 {
		goto a8
	}
a9:
	r9 = m.G1
	if r9 == 0 {
		goto ba
	}
	bY = bb
	bc = bM
	as = bN
	bZ = bO
	aS = bP
	at = bQ
	au = bR
	av = bS
	d = bT
	aC = bU
	aw = bV
	b0 = bW
	ax = bX
e:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(e == 12) != 0 {
		goto bb
	}
	z = bZ
bc:
	sG = m.G1
	if sG == 0 {
		goto bd
	}
	de = bY
	x = b0
be:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(e == 13) != 0 {
		goto bf
	}
	df = de
bg:
	sL = m.G1
	if sL == 0 {
		goto bh
	}
	dg = bc
bi:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(e == 14) != 0 {
		goto bj
	}
	dh = df
bk:
	sQ = m.G1
	if sQ == 0 {
		goto bl
	}
	b1 = dg
	b2 = aS
bm:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(e == 15) != 0 {
		goto bn
	}
	y = K
bo:
	sV = m.G1
	if sV == 0 {
		goto bp
	}
	di = dh
	L = aC
bq:
	sW = m.G1
	if sW == 0 {
		goto br
	}
	jp = di
	jq = aw
	Z = H
bs:
	ad = jp
	jr = b1
	js = as
	fM = b2
	bd = at
	b3 = au
	dj = av
	J = jq
	dk = ax
	dl = I
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sX = m.G1
	if sX == 0 {
		goto bu
	}
	fO = jr
	fP = js
	aa = fM
	ae = dj
	af = dk
	ag = dl
bv:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(e == 16) != 0 {
		goto bw
	}
	ds = fO
bx:
	tC = m.G1
	if tC != 0 {
		goto by
	}
	dt = ds & 1
bz:
	tD = m.G1
	if tD == 0 {
		goto bA
	}
	jD = dt
bB:
	be = ds
	b5 = jD
	jE = bd
	jF = b3
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tE = m.G1
	if tE == 0 {
		goto bD
	}
	fU = jE
	bf = jF
bE:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(e == 17) != 0 {
		goto bF
	}
	bg = be
bG:
	ud = m.G1
	if ud == 0 {
		goto bH
	}
	fZ = b5
	f0 = fU
bI:
	uf = m.G1
	if uf == 0 {
		goto bJ
	}
	dA = ad
	dB = bg
bK:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(e == 18) != 0 {
		goto bL
	}
bM:
	uj = m.G1
	if uj == 0 {
		goto bN
	}
	dC = dA
	b6 = dB
	dD = fZ
	dE = f0
	dF = bf
m:
	uk = m.G1
	if uk == 0 {
		goto bO
	}
	jT = b6
bP:
	jU = dC
	f1 = jT
	f2 = dD
	f3 = dE
	f4 = dF
bQ:
	ul = m.G1
	if ul == 0 {
		goto bR
	}
	dG = jU
bS:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(e == 19) != 0 {
		goto bT
	}
bU:
	up = m.G1
	if up == 0 {
		goto bV
	}
	aD = dG
	jV = f1
	f5 = f2
	aE = f3
	an = f4
bW:
	uq = m.G1
	if uq != 0 {
		goto bX
	}
	dH = base.B2i32(aa == an)
bY:
	ur = m.G1
	if ur == 0 {
		goto bZ
	}
	f6 = dH
	al = f5
b0:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(e == 20) != 0 {
		goto b1
	}
b2:
	uu = m.G1
	if uu != 0 {
		goto b3
	}
	dI = ag | 1
b4:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(e == 21) != 0 {
		goto b5
	}
	f7 = dI
b6:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(e == 22) != 0 {
		goto b7
	}
	b7 = f7
b8:
	u6 = m.G1
	if u6 == 0 {
		goto b9
	}
	j7 = aa
ca:
	bh = b7
	gc = j7
	dN = ae
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = m.G1
	if base.B2i32(u7 == 0)|base.B2i32(e == 23) != 0 {
		goto cc
	}
	gd = gc
cd:
	va = m.G1
	if va != 0 {
		goto ce
	}
	dO = bh
cf:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(e == 24) != 0 {
		goto cg
	}
	dT = bh
ch:
	vJ = m.G1
	if vJ == 0 {
		goto ci
	}
	kf = gd
cj:
	dU = dT
	dV = al
	dW = kf
	dX = dO
n:
	vK = m.G1
	if vK == 0 {
		goto ck
	}
	dY = aD
	dZ = dU
	aF = dV
	aG = dW
	aH = aE
	aI = an
	b8 = dX
	aJ = J
	D = af
	E = Z
	F = ag
f:
	vL = m.G1
	if vL == 0 {
		goto cl
	}
	d0 = dY
	b9 = dZ
cm:
	vM = m.G1
	if vM == 0 {
		goto cn
	}
	d1 = d0
	d2 = b9
	gk = z
co:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(e == 25) != 0 {
		goto cp
	}
	kt = d1
cq:
	ku = kt
	kv = d2
	cc = gk
cr:
	wz = m.G1
	if wz == 0 {
		goto cs
	}
	gw = ku
	bk = kv
	A = b8
ct:
	wC = m.G1
	if wC == 0 {
		goto cu
	}
	cd = gw
cv:
	wD = m.G1
	if cd != 0 {
		goto cw
	}
	ky = 1
cx:
	if ky != 0 {
		goto cy
	}
	gz = L
cz:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(e == 27) != 0 {
		goto cA
	}
	kJ = gz
cB:
	B = kJ
cC:
	xF = m.G1
	if xF == 0 {
		goto cD
	}
	eb = cd
cE:
	xG = m.G1
	if xG == 0 {
		goto cF
	}
	Q = eb
	kM = aF
	kN = cc
	W = aJ
cG:
	gB = bk
	T = kM
	R = kN
	ec = aG
	kO = aH
	ce = aI
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = m.G1
	if xH == 0 {
		goto cI
	}
	ay = gB
	ef = ec
	gD = kO
cJ:
	xN = m.G1
	if base.B2i32(xN == 0)|base.B2i32(e == 28) != 0 {
		goto cK
	}
	kZ = ef
cL:
	yk = m.G1
	if yk == 0 {
		goto cM
	}
	eh = kZ
	ei = gD
	az = ce
cN:
	ym = m.G1
	if eh != 0 {
		goto cO
	}
	k3 = 1
cP:
	if k3 != 0 {
		goto cQ
	}
	bl = ei
cR:
	yq = m.G1
	if yq == 0 {
		goto cS
	}
	ej = eh
cT:
	yu = m.G1
	if yu == 0 {
		goto cU
	}
	ek = ej
cV:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(e == 30) != 0 {
		goto cW
	}
	k7 = ek
cX:
	yz = m.G1
	if yz == 0 {
		goto cY
	}
	el = ay
	bm = k7
	am = bl
cZ:
	yD = m.G1
	if bm != 0 {
		goto c0
	}
	la = 1
c1:
	if la != 0 {
		goto c2
	}
	gN = el
c3:
	zd = m.G1
	if zd == 0 {
		goto c4
	}
	eq = gN
c5:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(e == 32) != 0 {
		goto c6
	}
	lr = eq
c7:
	zL = m.G1
	if zL == 0 {
		goto c8
	}
	es = lr
	aX = bm
	aY = az
c9:
	zN = m.G1
	if aX != 0 {
		goto da
	}
	lv = 1
db:
	if lv != 0 {
		goto dc
	}
	cg = es
dd:
	zR = m.G1
	if zR == 0 {
		goto de
	}
	et = cg
df:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(e == 34) != 0 {
		goto dg
	}
	lz = et
dh:
	zZ = m.G1
	if zZ == 0 {
		goto di
	}
	eu = lz
dj:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(e == 35) != 0 {
		goto dk
	}
	lA = eu
dl:
	gR = lA
	gS = aX
	gT = aY
dm:
	z4 = m.G1
	if z4 == 0 {
		goto dn
	}
	gU = gR
	gV = gS
	gW = am
	ev = gT
do:
	z5 = m.G1
	if base.B2i32(z5 == 0)|base.B2i32(e == 36) != 0 {
		goto dp
	}
dq:
	AG = m.G1
	if AG == 0 {
		goto dr
	}
	g3 = gU
	g4 = gV
	g5 = gW
	ey = ev
ds:
	AH = m.G1
	if base.B2i32(AH == 0)|base.B2i32(e == 37) != 0 {
		goto dt
	}
du:
	Bi = m.G1
	if Bi == 0 {
		goto dv
	}
	ch = Q
	bn = g3
	aZ = T
	a0 = R
	ao = g4
	ci = g5
	ap = ey
	aq = W
g:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(e == 38) != 0 {
		goto dw
	}
	ah = ci
dx:
	B5 = m.G1
	if B5 == 0 {
		goto dy
	}
	hj = ch
dz:
	B6 = m.G1
	if base.B2i32(B6 == 0)|base.B2i32(e == 39) != 0 {
		goto dA
	}
	l7 = hj
dB:
	B9 = m.G1
	if B9 == 0 {
		goto dC
	}
	eG = l7
	hl = bn
dD:
	Cb = m.G1
	if base.B2i32(Cb == 0)|base.B2i32(e == 40) != 0 {
		goto dE
	}
	aA = a0
dF:
	CX = m.G1
	if CX == 0 {
		goto dG
	}
	eM = eG
	ht = hl
	a1 = aZ
dH:
	C1 = m.G1
	if eM != 0 {
		goto dI
	}
	mr = 1
dJ:
	if mr != 0 {
		goto dK
	}
	mI = eM
	eR = ht
dL:
	Dc = m.G1
	if Dc == 0 {
		goto dM
	}
	eS = mI
dN:
	Dd = m.G1
	if base.B2i32(Dd == 0)|base.B2i32(e == 42) != 0 {
		goto dO
	}
	mJ = eS
dP:
	Dg = m.G1
	if Dg == 0 {
		goto dQ
	}
	eT = mJ
dR:
	Dh = m.G1
	if base.B2i32(Dh == 0)|base.B2i32(e == 43) != 0 {
		goto dS
	}
	mT = eT
dT:
	DO = m.G1
	if DO == 0 {
		goto dU
	}
	hA = mT
	bu = aA
dV:
	DR = m.G1
	if base.B2i32(DR == 0)|base.B2i32(e == 44) != 0 {
		goto dW
	}
dX:
	EC = m.G1
	if EC == 0 {
		goto dY
	}
o:
	EH = m.G1
	if EH == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 68
	ne = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(O)))
	ng = *(*int32)(unsafe.Add(a, uint32(O)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(O)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(O)+20))
	nk = *(*int32)(unsafe.Add(a, uint32(O)+24))
	nl = *(*int32)(unsafe.Add(a, uint32(O)+28))
	nm = *(*int32)(unsafe.Add(a, uint32(O)+32))
	nn = *(*int32)(unsafe.Add(a, uint32(O)+36))
	no = *(*int32)(unsafe.Add(a, uint32(O)+40))
	np = *(*int32)(unsafe.Add(a, uint32(O)+44))
	nq = *(*int32)(unsafe.Add(a, uint32(O)+48))
	nr = *(*int32)(unsafe.Add(a, uint32(O)+52))
	ns = *(*int32)(unsafe.Add(a, uint32(O)+56))
	nt = *(*int32)(unsafe.Add(a, uint32(O)+60))
	nu = *(*int32)(unsafe.Add(a, uint32(O)+64))
	nv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ab = nf
	hK = nv
	hL = ng
	bx = nh
	by = ni
	bz = nj
	aK = nk
	aL = nl
	aM = nm
	a5 = nn
	aN = no
	a6 = np
	aO = nq
	aP = nr
	K = ns
	H = nt
	I = nu
	goto V
a:
	EI = m.G2
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)))
	*(*int32)(unsafe.Add(a, uint32(EJ))) = w
	EK = m.G2
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EM + 4
	EN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(EN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = v
	EO = m.G2
	EP = m.G2
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(EO))) = EQ + 68
	m.StepsLeft = b
	return 0
W:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	e = nC
	goto X
Y:
	nE = m.G0
	e2 = nE + -64
	m.G0 = e2
	*(*int32)(unsafe.Add(a, uint32(e2)+52)) = ab
	cB = base.B2i32(ab == 0)
	c = e2
	goto Z
aa:
	if cB != 0 {
		bb = ab
		bM = cB
		bN = bx
		bO = by
		bP = bz
		bQ = aK
		bR = aL
		bS = aM
		bT = a5
		bU = aN
		bV = a6
		bW = aO
		bX = aP
		goto d
	}
	hM = ab & 3
	if hM != 0 {
		bb = ab
		bM = hM
		bN = bx
		bO = by
		bP = bz
		bQ = aK
		bR = aL
		bS = aM
		bT = a5
		bU = aN
		bV = a6
		bW = aO
		bX = aP
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ab)))
	nG = base.B2i32(hN&31 != 12)
	if hN&31 != 12 {
		bb = ab
		bM = nG
		bN = bx
		bO = by
		bP = bz
		bQ = aK
		bR = aL
		bS = aM
		bT = a5
		bU = aN
		bV = a6
		bW = aO
		bX = aP
		goto d
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	hP = hO & -2
	e3 = hP
	bA = hP
	bB = hO
	goto ab
ac:
	bC = e3
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = base.B2i32(bC == 18068332)
	if bC == 18068332 {
		hS = bC
		e7 = hQ
		goto ah
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bC+52)))
	if e4 != 0 {
		bC = e4
		goto d0
	}
	e5 = e4
	e6 = hQ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3988(m, bA, 18068332)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		f = ab
		g = e5
		h = bA
		i = bB
		j = e6
		k = aK
		l = aL
		n = aM
		o = a5
		p = aN
		q = a6
		r = aO
		s = aP
		t = K
		u = H
		v = I
		w = 0
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	hT = ab + 20
	if bB&1 == 0 {
		goto d1
	}
	cC = hT
d2:
	a7 = *(*int32)(unsafe.Add(a, uint32(cC+76)))
	hU = base.B2i32(a7 == 0)
	if a7 == 0 {
		bY = ab
		bc = hU
		as = bA
		bZ = bB
		aS = e7
		at = aK
		au = aL
		av = aM
		d = cC
		aC = aN
		aw = a7
		b0 = aO
		ax = aP
		goto e
	}
	hV = hU
	P = a7 + 12
	hW = 0
	X = cC
	U = a7
	V = a7 + 20
	goto aj
d1:
	nM = *(*int32)(unsafe.Add(a, uint32(hT)))
	cC = nM
	goto d2
al:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if bE&8192 == 0 {
		goto d3
	}
	nQ = base.B2i32(int32(uint32(bE)>>15)&127 <= G)
	if int32(uint32(bE)>>15)&127 <= G {
		bY = aQ
		bc = P
		as = nQ
		bZ = bE
		aS = P
		at = cD
		au = cE
		av = G
		d = X
		aC = cF
		aw = U
		b0 = bD
		ax = V
		goto e
	}
	h0 = P
d4:
	e9 = *(*int32)(unsafe.Add(a, uint32(G<<2+h0)))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+1)))
	if nR&32 != 0 {
		goto d5
	}
	nS = *(*int32)(unsafe.Add(a, uint32(e9+20)))
	fa = nS
d6:
	cG = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if h1&8192 != 0 {
		goto d7
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	fb = nT
d8:
	nU = *(*int32)(unsafe.Add(a, uint32(fa)))
	nV = *(*int32)(unsafe.Add(a, uint32(fb)))
	h2 = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	cH = h1
	bF = h2
	ai = nV
	cI = base.B2i32(h2&1 == 0)
	C = cG
	Y = nU
	goto am
d3:
	hZ = *(*int32)(unsafe.Add(a, uint32(P)))
	nO = base.B2i32(hZ <= G)
	if hZ <= G {
		bY = aQ
		bc = nO
		as = e8
		bZ = bE
		aS = P
		at = cD
		au = cE
		av = G
		d = X
		aC = cF
		aw = U
		b0 = bD
		ax = V
		goto e
	}
	nP = *(*int32)(unsafe.Add(a, uint32(V)))
	h0 = nP
	goto d4
d5:
	fa = e9 + 12
	goto d6
d7:
	fb = cG + 12
	goto d8
an:
	bG = cH
	ak = bF >> 1
	goto as
ao:
	m.StepsLeft = b - 1
	nY = Fn5870(m, bF)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	nZ = m.G1
	if nZ == h3 {
		f = aQ
		g = cH
		h = bF
		i = ai
		j = P
		k = cI
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = bD
		s = V
		t = K
		u = H
		v = I
		w = h3
		goto a
	}
	h4 = nY
	goto ap
aq:
	n1 = *(*int32)(unsafe.Add(a, uint32(C)))
	h5 = n1
	goto ar
at:
	if bG&8192 != 0 {
		goto d9
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	h6 = n3
ea:
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+8)))
	bH = h7
	cJ = base.B2i32(h7&1 == 0)
	goto au
d9:
	h6 = C + 12
	goto ea
av:
	fc = bG
	ac = bH >> 1
	goto aA
aw:
	n6 = m.G1
	if n6 == 2 {
		goto eb
	}
	cK = bH
ec:
	od = m.G1
	oe = m.G1
	if oe == 2 {
		goto ed
	}
	h8 = 0
ee:
	if base.B2i32(od == 0)|base.B2i32(h8 == 0) != 0 {
		goto ef
	}
	ia = cK
eg:
	on = m.G1
	if on == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	oy = m.G1
	if oy == 1 {
		f = aQ
		g = bG
		h = ak
		i = ai
		j = P
		k = bH
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = cJ
		s = V
		t = K
		u = H
		v = I
		w = 2
		goto a
	}
	id = ic
	goto ax
eb:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	cK = oc
	goto ec
ei:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = h9
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ib = 4
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + ib
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = cK
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + ib
	ic = 0
	goto p
ed:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 4
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	h8 = ok
	goto ee
ef:
	h9 = 0
	m.StepsLeft = b - 1
	ol = Fn5895(m, cK, h9)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		goto ei
	}
	ia = ol
	goto eg
eh:
	ic = ia
	goto p
ay:
	oA = *(*int32)(unsafe.Add(a, uint32(C)))
	ie = oA
	goto az
aB:
	if fc&8192 != 0 {
		goto ej
	}
	oC = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ig = oC
ek:
	ih = *(*int32)(unsafe.Add(a, uint32(ig+12)))
	cL = ih
	aj = base.B2i32(ih != 2)
	goto aC
ej:
	ig = C + 12
	goto ek
aD:
	if aj != 0 {
		c6 = aQ
		a9 = cL
		i7 = ak
		c7 = ai
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 120259084287
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	cM = c + 32
	goto aE
aF:
	oF = m.G1
	if oF == 2 {
		goto el
	}
	fd = cM
	fe = 0
	cO = 3614
	ff = -1
em:
	oO = m.G1
	oP = m.G1
	if oP == 2 {
		goto en
	}
	ii = 0
eo:
	if base.B2i32(oO == 0)|base.B2i32(ii == 0) != 0 {
		goto ep
	}
	ik = cO
eq:
	oY = m.G1
	if oY == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o8 = m.G1
	if o8 == 1 {
		f = cM
		g = cL
		h = ak
		i = ai
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 3
		goto a
	}
	im = il
	goto aG
el:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 16
	oJ = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(cN)))
	oL = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	fd = oL
	fe = oN
	cO = oK
	ff = oM
	goto em
es:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = 0
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fe
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 16
	il = 0
	goto q
en:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 4
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	ii = oV
	goto eo
ep:
	ij = 1
	m.StepsLeft = b - 1
	oW = Fn8061(m, cO, fd, ff, fe, ij)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == ij {
		goto es
	}
	ik = oW
	goto eq
er:
	il = ik
	goto q
aH:
	in = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = base.B2i32(in != -1)
	fg = in
	goto aI
aJ:
	io = pa
	goto aK
aL:
	ip = cQ
	iq = fg
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = m.G1
	if pb == 0 {
		goto eu
	}
	fh = ip
	cS = iq
ev:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(e == 4) != 0 {
		goto ew
	}
ex:
	pG = m.G1
	if pG == 0 {
		goto ey
	}
	cT = fh
ez:
	pH = m.G1
	if base.B2i32(pH == 0)|base.B2i32(e == 5) != 0 {
		goto eA
	}
	iD = cT
eB:
	qc = m.G1
	if qc == 0 {
		goto eC
	}
	iF = iD
	iG = cS
eD:
	fp = iF
	aR = iG
	goto aM
eu:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ir = base.B2i32(cR != 27)
	if cR != 27 {
		fG = ir
		da = cR
		fH = ak
		db = ai
		goto a4
	}
	fh = ir
	cS = cR
	goto ev
ew:
	fi = 0
	pd = m.G1
	if pd == 2 {
		goto eE
	}
	it = fi
	iu = fi
eF:
	pk = m.G1
	if pk == 2 {
		goto eG
	}
	iv = fi
eH:
	pr = m.G1
	if pr == 0 {
		goto eI
	}
	fk = it
	fl = iu
eJ:
	pt = m.G1
	ix = 0
	if base.B2i32(pt == ix)|base.B2i32(iv == ix) != 0 {
		goto eK
	}
eL:
	pv = m.G1
	if pv == 0 {
		goto eM
	}
r:
	pF = m.G1
	if pF == 1 {
		f = fh
		g = cS
		h = ak
		i = ai
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 4
		goto a
	}
	goto ex
eE:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 8
	ph = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(is)))
	pj = *(*int32)(unsafe.Add(a, uint32(is)+4))
	it = pj
	iu = pi
	goto eF
eN:
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = 0
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + 4
	pB = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = fl
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = fk
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 8
	goto r
eG:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	iv = pq
	goto eH
eI:
	ps = m.G0
	fj = ps - 16
	m.G0 = fj
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(fj)+12)) = iw
	fk = iw
	fl = fj
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn8056(m, fk)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		goto eN
	}
	goto eL
eM:
	m.G0 = fl + 16
	goto r
ey:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 120259084287
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	cT = c + 32
	goto ez
eA:
	pI = m.G1
	if pI == 2 {
		goto eO
	}
	fm = cT
	fn = 0
	cV = 3614
	fo = -1
eP:
	pR = m.G1
	pS = m.G1
	if pS == 2 {
		goto eQ
	}
	iz = 0
eR:
	if base.B2i32(pR == 0)|base.B2i32(iz == 0) != 0 {
		goto eS
	}
	iB = cV
eT:
	p1 = m.G1
	if p1 == 0 {
		goto eU
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	qb = m.G1
	if qb == 1 {
		f = cT
		g = cS
		h = ak
		i = ai
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 5
		goto a
	}
	iD = iC
	goto eB
eO:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 16
	pM = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(pM)))
	pN = *(*int32)(unsafe.Add(a, uint32(cU)))
	pO = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	pP = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fm = pO
	fn = pQ
	cV = pN
	fo = pP
	goto eP
eV:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = 0
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = fo
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fn
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 16
	iC = 0
	goto s
eQ:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	iz = pY
	goto eR
eS:
	iA = 1
	m.StepsLeft = b - 1
	pZ = Fn8061(m, cV, fm, fo, fn, iA)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == iA {
		goto eV
	}
	iB = pZ
	goto eT
eU:
	iC = iB
	goto s
eC:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iE = base.B2i32(cX == -1)
	if cX == -1 {
		ip = iE
		iq = cX
		goto et
	}
	iF = iE
	iG = cX
	goto eD
aN:
	cY = 0
	qe = m.G1
	if qe == 2 {
		goto eW
	}
	ar = aR
	iH = cY
	fq = cY
	iI = cY
eX:
	qn = m.G1
	if qn == 2 {
		goto eY
	}
	fr = cY
eZ:
	qu = m.G1
	if qu == 0 {
		goto e0
	}
	c0 = iH
	bI = iI
e1:
	qw = m.G1
	if qw == 0 {
		goto e2
	}
	fs = c0
	bJ = fq
e3:
	qx = m.G1
	iL = 0
	if base.B2i32(qx == iL)|base.B2i32(fr == iL) != 0 {
		goto e4
	}
	c2 = fs
e5:
	qA = m.G1
	if qA == 0 {
		goto e6
	}
	iP = c2
	iQ = bJ
e7:
	ft = iP
	fu = iQ
t:
	qD = m.G1
	if qD == 0 {
		goto e8
	}
	iR = ft
	iS = fu
e9:
	qE = m.G1
	if qE == 0 {
		goto fa
	}
fb:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(fr == 1) != 0 {
		goto fc
	}
fd:
	qH = m.G1
	if qH == 0 {
		goto fe
	}
u:
	qR = m.G1
	if qR == 1 {
		f = fp
		g = aR
		h = ak
		i = ai
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 6
		goto a
	}
	goto aO
eW:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 16
	qi = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	qk = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ar = qj
	iH = qm
	fq = qk
	iI = ql
	goto eX
v:
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = iW
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 4
	qN = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ar
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = bI
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 16
	goto u
eY:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	fr = qt
	goto eZ
e0:
	qv = m.G0
	iJ = qv - 16
	m.G0 = iJ
	c0 = base.B2i32(ar < 0)
	bI = iJ
	goto e1
e2:
	if c0 != 0 {
		ft = c0
		fu = fq
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[47]))
	iK = base.B2i32(uint32(ar) <= uint32(c1))
	if uint32(ar) <= uint32(c1) {
		ft = iK
		fu = c1
		goto t
	}
	fs = iK
	bJ = c1
	goto e3
e4:
	iM = 0
	m.StepsLeft = b - 1
	qy = Fn9655(m, ar, 3, iM)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		iU = fs
		iV = bJ
		iW = iM
		goto v
	}
	c2 = qy
	goto e5
e6:
	if c2 == -1 {
		goto ff
	}
fg:
	iN = bJ
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = 18697576
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if iN == a8 {
		goto fi
	}
	iO = a8
fj:
	*(*int32)(unsafe.Add(a, _consts[47])) = iO
	if uint32(a8) < uint32(ar) {
		iN = a8
		goto fh
	}
	iP = a8
	iQ = a8
	goto e7
ff:
	qB = *(*int32)(unsafe.Add(a, _consts[48]))
	if qB == 8 {
		iR = c2
		iS = bJ
		goto e9
	}
	goto fg
fi:
	iO = ar
	goto fj
e8:
	m.G0 = bI + 16
	goto u
fa:
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn3982(m, 16953263, bI)
	a = m.M
	b = m.StepsLeft
	iT = 1
	qG = m.G1
	if qG == iT {
		iU = iR
		iV = iS
		iW = iT
		goto v
	}
	goto fd
fe:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	iX = 1
	iY = aR<<(uint(iX)%32) | iX
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if qT&32 != 0 {
		goto fk
	}
	qU = *(*int32)(unsafe.Add(a, uint32(C+20)))
	fv = qU
fl:
	*(*int32)(unsafe.Add(a, uint32(fv+12))) = iY
	iZ = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iZ
	qV = *(*int32)(unsafe.Add(a, uint32(iZ)))
	fw = qV
	c4 = fv
	c5 = iY
	goto aQ
fk:
	fv = C + 12
	goto fl
aR:
	fx = 0
	qX = m.G1
	if qX == 2 {
		goto fm
	}
	i1 = fx
	i2 = fx
fn:
	q4 = m.G1
	if q4 == 2 {
		goto fo
	}
	i3 = fx
fp:
	rb = m.G1
	if rb == 0 {
		goto fq
	}
	fz = i1
	fA = i2
fr:
	rd = m.G1
	i5 = 0
	if base.B2i32(rd == i5)|base.B2i32(i3 == i5) != 0 {
		goto fs
	}
ft:
	rf = m.G1
	if rf == 0 {
		goto fu
	}
w:
	rp = m.G1
	if rp == 1 {
		f = fw
		g = aR
		h = c4
		i = c5
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 7
		goto a
	}
	goto aS
fm:
	qY = m.G2
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = q0 - 8
	q1 = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q2 = *(*int32)(unsafe.Add(a, uint32(i0)))
	q3 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	i1 = q3
	i2 = q2
	goto fn
fv:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = 0
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = fA
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = fz
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 8
	goto w
fo:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 4
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	i3 = ra
	goto fp
fq:
	rc = m.G0
	fy = rc - 16
	m.G0 = fy
	i4 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(fy)+12)) = i4
	fz = i4
	fA = fy
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn8056(m, fz)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		goto fv
	}
	goto ft
fu:
	m.G0 = fA + 16
	goto w
aT:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ba = rr
	c8 = aR
	fD = c4
	bK = c5
	goto l
aV:
	i8 = 0
	fB = base.B2i32(a9&1 == i8)
	if fB != i8 {
		fC = fB
		goto aW
	}
	ba = c6
	c8 = a9 >> 1
	fD = fB
	bK = c7
	goto l
aX:
	m.StepsLeft = b - 1
	ru = Fn5870(m, a9)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == 1 {
		f = c6
		g = a9
		h = fC
		i = c7
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 8
		goto a
	}
	i9 = ru
	goto aY
aZ:
	fE = 1
	c9 = c8<<(uint(fE)%32) | fE
	bL = Y | fE
	goto a0
a1:
	m.StepsLeft = b - 1
	ry = Fn6508(m, ba, bL, c9)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		f = ba
		g = c9
		h = bL
		i = bK
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 9
		goto a
	}
	fF = ry
	goto a2
a3:
	aQ = ba
	hX = fF
	e8 = bL
	hY = bK
	cD = ac
	cE = C
	G = G + 1
	cF = Y
	bD = aj
	goto ak
a5:
	rC = m.G1
	if rC == 2 {
		goto fw
	}
	dc = da
	fI = db
fx:
	rJ = m.G1
	if rJ == 2 {
		goto fy
	}
	fJ = 0
fz:
	rQ = m.G1
	jb = 0
	if base.B2i32(rQ == jb)|base.B2i32(fJ == jb) != 0 {
		goto fA
	}
	fK = dc
fB:
	rT = m.G1
	if base.B2i32(rT == 0)|base.B2i32(fJ == 1) != 0 {
		goto fC
	}
fD:
	rV = m.G1
	if rV == 0 {
		goto fE
	}
fF:
	r5 = m.G1
	if r5 == 1 {
		f = fG
		g = da
		h = fH
		i = db
		j = P
		k = ac
		l = C
		n = G
		o = X
		p = Y
		q = U
		r = aj
		s = V
		t = K
		u = H
		v = I
		w = 10
		goto a
	}
	goto a6
fw:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 8
	rG = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(rG)))
	rH = *(*int32)(unsafe.Add(a, uint32(ja)))
	rI = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	dc = rH
	fI = rI
	goto fx
x:
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = je
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 4
	r1 = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jd
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = fI
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 + 8
	goto fF
fy:
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM - 4
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	fJ = rP
	goto fz
fA:
	m.StepsLeft = b - 1
	rR = Fn4063(m, dc, fI)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		jd = dc
		je = 0
		goto x
	}
	fK = rR
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn4091(m, fK)
	a = m.M
	b = m.StepsLeft
	jc = 1
	rU = m.G1
	if rU == jc {
		jd = fK
		je = jc
		goto x
	}
	goto fD
fE:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn3989(m, bb, 16858222)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		f = bb
		g = bM
		h = bN
		i = bO
		j = bP
		k = bQ
		l = bR
		n = bS
		o = bT
		p = bU
		q = bV
		r = bW
		s = bX
		t = K
		u = H
		v = I
		w = 11
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	jg = 0
	sb = m.G1
	if sb == 2 {
		goto fG
	}
	jh = jg
fH:
	si = m.G1
	if si == 2 {
		goto fI
	}
	ji = jg
fJ:
	sp = m.G1
	if sp == 0 {
		goto fK
	}
	dd = jh
fL:
	sr = m.G1
	jj = 0
	if base.B2i32(sr == jj)|base.B2i32(ji == jj) != 0 {
		goto fM
	}
	fL = dd
fN:
	su = m.G1
	if su == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sF = m.G1
	if sF == 1 {
		f = bY
		g = bc
		h = as
		i = bZ
		j = aS
		k = at
		l = au
		n = av
		o = d
		p = aC
		q = aw
		r = b0
		s = ax
		t = K
		u = H
		v = I
		w = 12
		goto a
	}
	z = jl
	goto bc
fG:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	jh = sh
	goto fH
fP:
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = 0
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	jk = 4
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + jk
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = dd
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE + jk
	jl = 0
	goto y
fI:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	ji = so
	goto fJ
fK:
	sq = *(*int32)(unsafe.Add(a, _consts[49]))
	dd = sq
	goto fL
fM:
	m.StepsLeft = b - 1
	ss = Fn4432(m, dd, 8, 40)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		goto fP
	}
	fL = ss
	goto fN
fO:
	*(*int64)(unsafe.Add(a, uint32(fL+12))) = 2
	jl = fL
	goto y
bd:
	jm = d + 68
	sH = *(*int32)(unsafe.Add(a, uint32(jm)))
	de = sH
	x = jm
	goto be
bf:
	m.StepsLeft = b - 1
	sJ = Fn6521(m, d, z, -1, de)
	a = m.M
	b = m.StepsLeft
	sK = m.G1
	if sK == 1 {
		f = de
		g = bc
		h = as
		i = z
		j = aS
		k = at
		l = au
		n = av
		o = d
		p = aC
		q = aw
		r = x
		s = ax
		t = K
		u = H
		v = I
		w = 13
		goto a
	}
	df = sJ
	goto bg
bh:
	sM = *(*int32)(unsafe.Add(a, uint32(d+72)))
	dg = sM
	goto bi
bj:
	m.StepsLeft = b - 1
	sO = Fn6521(m, d, z, df, dg)
	a = m.M
	b = m.StepsLeft
	sP = m.G1
	if sP == 1 {
		f = df
		g = dg
		h = as
		i = z
		j = aS
		k = at
		l = au
		n = av
		o = d
		p = aC
		q = aw
		r = x
		s = ax
		t = K
		u = H
		v = I
		w = 14
		goto a
	}
	dh = sO
	goto bk
bl:
	jn = d + 80
	sR = *(*int32)(unsafe.Add(a, uint32(jn)))
	b1 = jn
	b2 = sR
	goto bm
bn:
	m.StepsLeft = b - 1
	sT = Fn6521(m, d, z, dh, b2)
	a = m.M
	b = m.StepsLeft
	sU = m.G1
	if sU == 1 {
		f = dh
		g = b1
		h = as
		i = z
		j = b2
		k = at
		l = au
		n = av
		o = d
		p = aC
		q = aw
		r = x
		s = ax
		t = K
		u = H
		v = I
		w = 15
		goto a
	}
	y = sT
	goto bo
bp:
	jo = *(*int32)(unsafe.Add(a, uint32(b1)))
	di = base.B2i32(jo == 0)
	L = jo
	goto bq
br:
	if di != 0 {
		dY = di
		dZ = b1
		aF = as
		aG = b2
		aH = at
		aI = au
		b8 = av
		aJ = aw
		D = ax
		E = H
		F = I
		goto f
	}
	jp = L + 12
	jq = 0
	Z = L + 20
	goto bs
bu:
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b4&8192 == 0 {
		goto fQ
	}
	s0 = base.B2i32(int32(uint32(b4)>>15)&127 <= J)
	if int32(uint32(b4)>>15)&127 <= J {
		dY = ad
		dZ = ad
		aF = b4
		aG = s0
		aH = bd
		aI = b3
		b8 = dj
		aJ = J
		D = dk
		E = Z
		F = dl
		goto f
	}
	ju = ad
fR:
	dm = *(*int32)(unsafe.Add(a, uint32(J<<2+ju)))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if s1&32 != 0 {
		goto fS
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(dm+20)))
	dn = s2
fT:
	fN = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	jv = 1
	s3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	fO = dn
	fP = fN
	aa = fN >> (uint(jv) % 32)
	ae = fN | jv
	af = dm
	ag = s3
	goto bv
fQ:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)))
	sY = base.B2i32(jt <= J)
	if jt <= J {
		dY = ad
		dZ = sY
		aF = b4
		aG = fM
		aH = bd
		aI = b3
		b8 = dj
		aJ = J
		D = dk
		E = Z
		F = dl
		goto f
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	ju = sZ
	goto fR
fS:
	dn = dm + 12
	goto fT
bw:
	fQ = 0
	s5 = m.G1
	if s5 == 2 {
		goto fU
	}
	fR = z
	dp = ae
	jw = fQ
	jx = fQ
fV:
	te = m.G1
	if te == 2 {
		goto fW
	}
	jy = fQ
fX:
	tl = m.G1
	if tl == 0 {
		goto fY
	}
	fT = jw
	dq = jx
fZ:
	tn = m.G1
	jz = 0
	if base.B2i32(tn == jz)|base.B2i32(jy == jz) != 0 {
		goto f0
	}
	jA = dp
f1:
	tq = m.G1
	if tq == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	tB = m.G1
	if tB == 1 {
		f = ad
		g = fO
		h = fP
		i = z
		j = aa
		k = bd
		l = b3
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 16
		goto a
	}
	ds = jC
	goto bx
fU:
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 - 16
	s9 = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(s9)))
	ta = *(*int32)(unsafe.Add(a, uint32(do)))
	tb = *(*int32)(unsafe.Add(a, uint32(do)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(do)+8))
	td = *(*int32)(unsafe.Add(a, uint32(do)+12))
	fR = ta
	dp = tb
	jw = td
	jx = tc
	goto fV
f3:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = 0
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = fR
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = fT
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 16
	jC = 0
	goto z
fW:
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th - 4
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	jy = tk
	goto fX
fY:
	tm = m.G0
	fS = tm - 16
	m.G0 = fS
	fT = fS + 12
	dq = fS
	goto fZ
f0:
	m.StepsLeft = b - 1
	to = Fn4728(m, fR, dp, fT)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		goto f3
	}
	jA = to
	goto f1
f2:
	tr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	m.G0 = dq + 16
	if jA != 0 {
		goto f4
	}
	jB = 2
f5:
	jC = jB
	goto z
f4:
	jB = tr
	goto f5
by:
	dt = fP
	goto bz
bA:
	if dt != 0 {
		jD = -1
		goto bB
	}
	dC = ad
	b6 = ds
	dD = dt
	dE = bd
	dF = aa
	goto m
bD:
	du = be >> 1
	jG = base.B2i32(du < 0)
	if du < 0 {
		jU = ad
		f1 = be
		f2 = b5
		f3 = jG
		f4 = du
		goto bQ
	}
	fU = jG
	bf = du
	goto bE
bF:
	fV = 0
	tG = m.G1
	if tG == 2 {
		goto f6
	}
	fW = z
	dw = be
	jH = fV
	jI = fV
f7:
	tP = m.G1
	if tP == 2 {
		goto f8
	}
	jJ = fV
f9:
	tW = m.G1
	if tW == 0 {
		goto ga
	}
	fY = jH
	dx = jI
gb:
	tY = m.G1
	jK = 0
	if base.B2i32(tY == jK)|base.B2i32(jJ == jK) != 0 {
		goto gc
	}
	jL = dw
gd:
	t1 = m.G1
	if t1 == 0 {
		goto ge
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	uc = m.G1
	if uc == 1 {
		f = ad
		g = be
		h = b5
		i = z
		j = aa
		k = fU
		l = bf
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 17
		goto a
	}
	bg = jN
	goto bG
f6:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 16
	tK = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = *(*int32)(unsafe.Add(a, uint32(dv)))
	tM = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	tO = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	fW = tL
	dw = tM
	jH = tO
	jI = tN
	goto f7
gf:
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = 0
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 4
	t8 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(t8)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fW
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = fY
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 16
	jN = 0
	goto A
f8:
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS - 4
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	jJ = tV
	goto f9
ga:
	tX = m.G0
	fX = tX - 16
	m.G0 = fX
	fY = fX + 12
	dx = fX
	goto gb
gc:
	m.StepsLeft = b - 1
	tZ = Fn4728(m, fW, dw, fY)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		goto gf
	}
	jL = tZ
	goto gd
ge:
	t2 = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	m.G0 = dx + 16
	if jL != 0 {
		goto gg
	}
	jM = 2
gh:
	jN = jM
	goto A
gg:
	jM = t2
	goto gh
bH:
	jO = *(*int32)(unsafe.Add(a, uint32(L)))
	if jO&8192 != 0 {
		goto gi
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ad)))
	jP = ue
gj:
	dz = b5 + 1
	jQ = base.B2i32(jP < dz)
	if jQ == 0 {
		goto gk
	}
	fZ = dz
	f0 = jQ
	goto bI
gi:
	jP = int32(uint32(jO)>>15) & 127
	goto gj
gk:
	jR = base.B2i32(bg&1 == 0)
	if bg&1 == 0 {
		dC = ad
		b6 = bg
		dD = dz
		dE = jR
		dF = bf
		goto m
	}
	be = bg
	b5 = dz
	jE = jR
	jF = bf
	goto bC
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ug = *(*int32)(unsafe.Add(a, _consts[50]))
	dA = ug
	dB = c + 16
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn3962(m, dA, 16904816, dB)
	a = m.M
	b = m.StepsLeft
	ui = m.G1
	if ui == 1 {
		f = dA
		g = dB
		h = fZ
		i = z
		j = aa
		k = f0
		l = bf
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 18
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	jS = base.B2i32(b6 == 6)
	if b6 == 6 {
		aD = dC
		jV = jS
		f5 = dD
		aE = dE
		an = dF
		goto bW
	}
	jT = jS
	goto bP
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	um = *(*int32)(unsafe.Add(a, _consts[50]))
	dG = um
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3962(m, dG, 16896982, c)
	a = m.M
	b = m.StepsLeft
	uo = m.G1
	if uo == 1 {
		f = dG
		g = f1
		h = f2
		i = z
		j = aa
		k = f3
		l = f4
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 19
		goto a
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	dH = jV
	goto bY
bZ:
	if dH != 0 {
		dU = dH
		dV = f5
		dW = aa
		dX = ae
		goto n
	}
	jW = 1
	jX = an << (uint(jW) % 32)
	f6 = jX
	al = jX | jW
	goto b0
b1:
	jY = 1
	m.StepsLeft = b - 1
	Fn3044(m, af, jY, al)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == jY {
		f = aD
		g = f6
		h = al
		i = z
		j = aa
		k = aE
		l = an
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 20
		goto a
	}
	goto b2
b3:
	dI = f6
	goto b4
b5:
	m.StepsLeft = b - 1
	uw = Fn4744(m, z, dI, al)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		f = aD
		g = dI
		h = al
		i = z
		j = aa
		k = aE
		l = an
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 21
		goto a
	}
	f7 = uw
	goto b6
b7:
	f8 = 0
	uz = m.G1
	if uz == 2 {
		goto gl
	}
	f9 = z
	dK = ae
	jZ = f8
	j0 = f8
gm:
	uI = m.G1
	if uI == 2 {
		goto gn
	}
	j1 = f8
gp:
	uP = m.G1
	if uP == 0 {
		goto gq
	}
	gb = jZ
	dL = j0
gr:
	uR = m.G1
	j2 = 0
	if base.B2i32(uR == j2)|base.B2i32(j1 == j2) != 0 {
		goto gs
	}
	j3 = dK
gt:
	uU = m.G1
	if uU == 0 {
		goto gu
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	u5 = m.G1
	if u5 == 1 {
		f = aD
		g = f7
		h = al
		i = z
		j = aa
		k = aE
		l = an
		n = ae
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 22
		goto a
	}
	b7 = j5
	goto b8
gl:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 16
	uD = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(uD)))
	uE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	uF = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	uG = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	f9 = uE
	dK = uF
	jZ = uH
	j0 = uG
	goto gm
gv:
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = 0
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 4
	u1 = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = f9
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = gb
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 + 16
	j5 = 0
	goto B
gn:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 4
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	j1 = uO
	goto gp
gq:
	uQ = m.G0
	ga = uQ - 16
	m.G0 = ga
	gb = ga + 12
	dL = ga
	goto gr
gs:
	m.StepsLeft = b - 1
	uS = Fn4728(m, f9, dK, gb)
	a = m.M
	b = m.StepsLeft
	uT = m.G1
	if uT == 1 {
		goto gv
	}
	j3 = uS
	goto gt
gu:
	uV = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	m.G0 = dL + 16
	if j3 != 0 {
		goto gw
	}
	j4 = 2
gx:
	j5 = j4
	goto B
gw:
	j4 = uV
	goto gx
b9:
	j6 = base.B2i32(b7&1 == 0)
	if b7&1 == 0 {
		dU = b7
		dV = al
		dW = j6
		dX = ae
		goto n
	}
	j7 = j6
	goto ca
cc:
	m.StepsLeft = b - 1
	u8 = Fn4744(m, z, dN, al)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		f = aD
		g = bh
		h = al
		i = z
		j = gc
		k = aE
		l = an
		n = dN
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 23
		goto a
	}
	gd = u8
	goto cd
ce:
	dO = dN
	goto cf
cg:
	ge = 0
	vc = m.G1
	if vc == 2 {
		goto gy
	}
	gf = z
	dQ = bh
	j8 = ge
	j9 = ge
gz:
	vl = m.G1
	if vl == 2 {
		goto gA
	}
	ka = ge
gB:
	vs = m.G1
	if vs == 0 {
		goto gC
	}
	gh = j8
	dR = j9
gD:
	vu = m.G1
	kb = 0
	if base.B2i32(vu == kb)|base.B2i32(ka == kb) != 0 {
		goto gE
	}
	kc = dQ
gF:
	vx = m.G1
	if vx == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	vI = m.G1
	if vI == 1 {
		f = aD
		g = bh
		h = al
		i = z
		j = gd
		k = aE
		l = an
		n = dO
		o = d
		p = L
		q = J
		r = x
		s = af
		t = y
		u = Z
		v = ag
		w = 24
		goto a
	}
	dT = ke
	goto ch
gy:
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf - 16
	vg = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(vg)))
	vh = *(*int32)(unsafe.Add(a, uint32(dP)))
	vi = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	vj = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	vk = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	gf = vh
	dQ = vi
	j8 = vk
	j9 = vj
	goto gz
gH:
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = 0
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 4
	vE = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = gf
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = gh
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 16
	ke = 0
	goto C
gA:
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo - 4
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	ka = vr
	goto gB
gC:
	vt = m.G0
	gg = vt - 16
	m.G0 = gg
	gh = gg + 12
	dR = gg
	goto gD
gE:
	m.StepsLeft = b - 1
	vv = Fn4728(m, gf, dQ, gh)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		goto gH
	}
	kc = vv
	goto gF
gG:
	vy = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	m.G0 = dR + 16
	if kc != 0 {
		goto gI
	}
	kd = 2
gJ:
	ke = kd
	goto C
gI:
	kd = vy
	goto gJ
ci:
	gi = dT & 1
	if gi != 0 {
		bh = dT
		gc = gi
		dN = dO
		goto cb
	}
	kf = gi
	goto cj
ck:
	ad = aD
	jr = dU
	js = dV
	fM = dW
	bd = aE
	b3 = an
	dj = dX
	J = J + 1
	dk = af
	dl = ag
	goto bt
cl:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = z
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = y
	kg = *(*int32)(unsafe.Add(a, uint32(x)))
	d0 = base.B2i32(kg == 0)
	b9 = kg
	goto cm
cn:
	if d0 != 0 {
		ku = d0
		kv = b9
		cc = z
		goto cr
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if gj&8192 != 0 {
		goto gK
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	kh = vN
gL:
	d1 = d + 28
	d2 = kh * 20
	gk = gj
	goto co
gK:
	kh = int32(uint32(gj)>>15) & 127
	goto gL
cp:
	bi = 0
	vP = m.G1
	if vP == 2 {
		goto gM
	}
	gl = d1
	ca = d2
	gm = bi
	ki = bi
	kj = bi
	d3 = bi
	d4 = bi
gN:
	v1 = m.G1
	if v1 == 2 {
		goto gO
	}
	d5 = bi
gP:
	v8 = m.G1
	if v8 == 0 {
		goto gQ
	}
	d6 = ki
	d7 = kj
gR:
	wa = m.G1
	if wa == 0 {
		goto gS
	}
	d8 = gl
gT:
	wc = m.G1
	kl = 0
	if base.B2i32(wc == kl)|base.B2i32(d5 == kl) != 0 {
		goto gU
	}
gV:
	we = m.G1
	if we == 0 {
		goto gW
	}
	cb = d8
gX:
	wf = m.G1
	if wf == 0 {
		goto gY
	}
	d9 = d6
gZ:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(d5 == 1) != 0 {
		goto g0
	}
	bj = d9
g1:
	wj = m.G1
	if wj == 0 {
		goto g2
	}
	gn = d3
	gp = d4
g3:
	wl = m.G1
	if base.B2i32(wl == 0)|base.B2i32(d5 == 2) != 0 {
		goto g4
	}
	gq = cb
g5:
	wo = m.G1
	if wo == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	wy = m.G1
	if wy == 1 {
		f = d1
		g = d2
		h = aF
		i = gk
		j = aG
		k = aH
		l = aI
		n = b8
		o = d
		p = L
		q = aJ
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 25
		goto a
	}
	kt = ks
	goto cq
gM:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 28
	vT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(vT)))
	vU = *(*int32)(unsafe.Add(a, uint32(aT)))
	vV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	vW = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	vX = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	vY = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	vZ = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	v0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gl = vU
	ca = v0
	gm = vV
	ki = vW
	kj = vX
	d3 = vY
	d4 = vZ
	goto gN
h:
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = gv
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt + 4
	wu = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = gr
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = gu
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 28
	ks = 0
	goto D
gO:
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 - 4
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	d5 = v7
	goto gP
gQ:
	v9 = m.G0
	kk = v9 - 16
	m.G0 = kk
	d6 = base.B2i32(0 <= ca)
	d7 = kk
	goto gR
gS:
	if d6 != 0 {
		cb = gl
		goto gX
	}
	wb = *(*int32)(unsafe.Add(a, _consts[50]))
	d8 = wb
	goto gT
gU:
	km = 0
	m.StepsLeft = b - 1
	Fn3962(m, d8, 16964780, km)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		gr = d8
		gs = d6
		gt = d3
		gu = d4
		gv = km
		goto h
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	kn = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = kn
	d9 = kn
	goto gZ
g0:
	ko = 0
	m.StepsLeft = b - 1
	wh = Fn4428(m, d9, ko, 32794, 1610612736, ko, 16)
	a = m.M
	b = m.StepsLeft
	kp = 1
	wi = m.G1
	if wi == kp {
		gr = cb
		gs = d9
		gt = d3
		gu = d4
		gv = kp
		goto h
	}
	bj = wh
	goto g1
g2:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	kq = bj + 12
	wk = 0
	*(*uint8)(unsafe.Add(a, uint32(kq))) = uint8(wk)
	kr = bj + 4
	*(*int64)(unsafe.Add(a, uint32(kr))) = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = bj
	gn = kq
	gp = kr
	goto g3
g4:
	m.StepsLeft = b - 1
	wm = Fn4561(m, ca)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		gr = cb
		gs = bj
		gt = gn
		gu = gp
		gv = 2
		goto h
	}
	gq = wm
	goto g5
g6:
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(gp))) = gq
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(gm)
	m.G0 = d7 + 16
	ks = gq
	goto D
cs:
	wA = *(*int32)(unsafe.Add(a, uint32(d+84)))
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(d+32))))
	kw = 24
	kx = wB & kw
	gw = base.B2i32(kx == kw)
	bk = kx
	A = wA
	goto ct
cu:
	if gw|A == 0 {
		goto o
	}
	cd = base.B2i32(bk != 24)
	goto cv
cw:
	ky = wD
	goto cx
cy:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(e == 26) != 0 {
		goto g7
	}
	gy = L
g8:
	xa = m.G1
	if xa == 0 {
		B = gy
		goto cC
	}
	gz = gy
	goto cz
g7:
	kz = 0
	wF = m.G1
	if wF == 2 {
		goto g9
	}
	kA = kz
ha:
	wM = m.G1
	if wM == 2 {
		goto hb
	}
	kB = kz
hc:
	wT = m.G1
	if wT == 0 {
		goto hd
	}
	ea = kA
he:
	wV = m.G1
	kC = 0
	if base.B2i32(wV == kC)|base.B2i32(kB == kC) != 0 {
		goto hf
	}
	gx = ea
hg:
	wY = m.G1
	if wY == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w9 = m.G1
	if w9 == 1 {
		f = cd
		g = bk
		h = aF
		i = cc
		j = aG
		k = aH
		l = aI
		n = A
		o = d
		p = L
		q = aJ
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 26
		goto a
	}
	gy = kE
	goto g8
g9:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 4
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	kA = wL
	goto ha
hi:
	wZ = m.G2
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = 0
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	kD = 4
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 + kD
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = ea
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + kD
	kE = 0
	goto E
hb:
	wN = m.G2
	wO = m.G2
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wN))) = wP - 4
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	kB = wS
	goto hc
hd:
	wU = *(*int32)(unsafe.Add(a, _consts[49]))
	ea = wU
	goto he
hf:
	m.StepsLeft = b - 1
	wW = Fn4432(m, ea, 8, 40)
	a = m.M
	b = m.StepsLeft
	wX = m.G1
	if wX == 1 {
		goto hi
	}
	gx = wW
	goto hg
hh:
	*(*int64)(unsafe.Add(a, uint32(gx+12))) = 2
	kE = gx
	goto E
cA:
	xc = m.G1
	if xc == 2 {
		goto hj
	}
	gA = 0
hk:
	xj = m.G1
	xk = m.G1
	if xk == 2 {
		goto hl
	}
	kF = 0
hm:
	if base.B2i32(xj == 0)|base.B2i32(kF == 0) != 0 {
		goto hn
	}
	kG = gA
ho:
	xt = m.G1
	if xt == 0 {
		kI = kG
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	xE = m.G1
	if xE == 1 {
		f = cd
		g = bk
		h = aF
		i = cc
		j = aG
		k = aH
		l = aI
		n = A
		o = d
		p = gz
		q = aJ
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 27
		goto a
	}
	kJ = kI
	goto cB
hj:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	gA = xi
	goto hk
hp:
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = 0
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	kH = 4
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy + kH
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = gA
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + kH
	kI = 0
	goto F
hl:
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn - 4
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	kF = xq
	goto hm
hn:
	m.StepsLeft = b - 1
	xr = Fn4776(m)
	a = m.M
	b = m.StepsLeft
	xs = m.G1
	if xs == 1 {
		goto hp
	}
	kG = xr
	goto ho
cD:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(B+4))) = kK
	eb = base.B2i32(A == kK)
	goto cE
cF:
	if eb != 0 {
		ch = eb
		bn = bk
		aZ = aF
		a0 = cc
		ao = aG
		ci = aH
		ap = aI
		aq = aJ
		goto g
	}
	kL = 0
	Q = A + 12
	kM = kL
	kN = kL
	W = A + 20
	goto cG
cI:
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if ed&8192 == 0 {
		goto hq
	}
	if uint32(int32(uint32(ed)>>15)&127) <= uint32(R) {
		ch = Q
		bn = Q
		aZ = T
		a0 = R
		ao = ec
		ci = ed
		ap = ce
		aq = W
		goto g
	}
	kP = Q
hr:
	ee = *(*int32)(unsafe.Add(a, uint32(kP+T)))
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+1)))
	if xK&32 != 0 {
		goto hs
	}
	xL = *(*int32)(unsafe.Add(a, uint32(ee+20)))
	gC = xL
ht:
	xM = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = xM
	ay = ee
	ef = c + 32
	gD = gC
	goto cJ
hq:
	xI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if xI <= R {
		ch = Q
		bn = gB
		aZ = T
		a0 = R
		ao = ec
		ci = ed
		ap = ce
		aq = W
		goto g
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(W)))
	kP = xJ
	goto hr
hs:
	gC = ee + 12
	goto ht
cK:
	gE = 0
	xO = m.G1
	if xO == 2 {
		goto hu
	}
	eg = ef
	kR = gE
hv:
	xV = m.G1
	if xV == 2 {
		goto hw
	}
	kS = gE
hx:
	x2 = m.G1
	if x2 == 0 {
		goto hy
	}
	aV = kR
	kU = gE
hz:
	x3 = m.G1
	if x3 == 0 {
		goto hA
	}
hB:
	x5 = m.G1
	kV = 0
	if base.B2i32(x5 == kV)|base.B2i32(kS == kV) != 0 {
		goto hC
	}
	gF = aV
hD:
	x8 = m.G1
	if x8 == 0 {
		goto hE
	}
hF:
	kW = gF
hG:
	x9 = m.G1
	if x9 == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	yj = m.G1
	if yj == 1 {
		f = Q
		g = ay
		h = T
		i = R
		j = ef
		k = gD
		l = ce
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 28
		goto a
	}
	kZ = kY
	goto cL
hu:
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR - 8
	xS = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(xS)))
	xT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	xU = *(*int32)(unsafe.Add(a, uint32(kQ)+4))
	eg = xT
	kR = xU
	goto hv
hI:
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = 0
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye + 4
	yf = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(yf)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = eg
	*(*int32)(unsafe.Add(a, uint32(kX)+4)) = aV
	yg = m.G2
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yg))) = yi + 8
	kY = 0
	goto G
hw:
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY - 4
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	kS = x1
	goto hx
hy:
	kT = *(*int32)(unsafe.Add(a, uint32(eg)))
	aV = kT
	kU = base.B2i32(kT == 0)
	goto hz
hA:
	if kU != 0 {
		goto H
	}
	if aV&3 != 0 {
		goto H
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if x4&31 == 5 {
		kW = aV
		goto hG
	}
H:
	goto hB
hC:
	m.StepsLeft = b - 1
	x6 = Fn6063(m, aV, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		goto hI
	}
	gF = x6
	goto hD
hE:
	*(*int32)(unsafe.Add(a, uint32(eg))) = gF
	goto hF
hH:
	kY = kW
	goto G
cM:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yl = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = 127
	k2 = int32(uint32(yl)>>22) & k1
	eh = base.B2i32(k2 != k1)
	ei = k2
	az = k0
	goto cN
cO:
	k3 = ym
	goto cP
cQ:
	yn = m.G1
	if base.B2i32(yn == 0)|base.B2i32(e == 29) != 0 {
		goto hJ
	}
	k4 = ei
hK:
	bl = k4
	goto cR
hJ:
	m.StepsLeft = b - 1
	yo = Fn3537(m, az)
	a = m.M
	b = m.StepsLeft
	yp = m.G1
	if yp == 1 {
		f = Q
		g = ay
		h = T
		i = R
		j = eh
		k = ei
		l = az
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 29
		goto a
	}
	k4 = yo
	goto hK
cS:
	k5 = 0
	if bl < k5 {
		gG = k5
		goto I
	}
	k6 = bl & 16777215
	yr = *(*int32)(unsafe.Add(a, _consts[51]))
	if yr <= k6 {
		gG = 0
		goto I
	}
	ys = *(*int32)(unsafe.Add(a, uint32(k6<<4)+uint32(_consts[52])))
	gG = ys
I:
	yt = *(*int32)(unsafe.Add(a, uint32(gG+12)))
	ej = base.B2i32(2 <= yt)
	goto cT
cU:
	if ej != 0 {
		gU = ay
		gV = ej
		gW = bl
		ev = az
		goto do
	}
	yv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ek = yv
	goto cV
cW:
	m.StepsLeft = b - 1
	yx = Fn7582(m, ek)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		f = Q
		g = ay
		h = T
		i = R
		j = ek
		k = bl
		l = az
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 30
		goto a
	}
	k7 = yx
	goto cX
cY:
	yA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if yB&32 != 0 {
		goto hL
	}
	yC = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	k8 = yC
hM:
	k9 = *(*int32)(unsafe.Add(a, uint32(k8+4)))
	el = k9
	bm = base.B2i32(k9 != 2)
	am = yA
	goto cZ
hL:
	k8 = ay + 12
	goto hM
c0:
	la = yD
	goto c1
c2:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(e == 31) != 0 {
		goto hN
	}
	gM = el
hO:
	zc = m.G1
	if zc == 0 {
		gR = gM
		gS = bm
		gT = az
		goto dm
	}
	gN = gM
	goto c3
hN:
	gH = 0
	yF = m.G1
	if yF == 2 {
		goto hP
	}
	gI = B
	gJ = am
	lb = gH
	lc = gH
hQ:
	yO = m.G1
	if yO == 2 {
		goto hR
	}
	ld = gH
hS:
	yV = m.G1
	if yV == 0 {
		goto hT
	}
	en = gJ
	eo = lb
	gK = lc
hU:
	yX = m.G1
	le = 0
	if base.B2i32(yX == le)|base.B2i32(ld == le) != 0 {
		goto hV
	}
	lf = en
hW:
	y0 = m.G1
	if y0 == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	zb = m.G1
	if zb == 1 {
		f = Q
		g = el
		h = T
		i = R
		j = bm
		k = am
		l = az
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 31
		goto a
	}
	gM = lh
	goto hO
hP:
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI - 16
	yJ = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(yJ)))
	yK = *(*int32)(unsafe.Add(a, uint32(em)))
	yL = *(*int32)(unsafe.Add(a, uint32(em)+4))
	yM = *(*int32)(unsafe.Add(a, uint32(em)+8))
	yN = *(*int32)(unsafe.Add(a, uint32(em)+12))
	gI = yK
	gJ = yL
	lb = yM
	lc = yN
	goto hQ
hY:
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = 0
	y4 = m.G2
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = y6 + 4
	y7 = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = gI
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = gK
	y8 = m.G2
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(y8))) = za + 16
	lh = 0
	goto J
hR:
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR - 4
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	ld = yU
	goto hS
hT:
	yW = m.G0
	cf = yW - 16
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gJ
	en = cf + 12
	eo = cf
	gK = cf + 8
	goto hU
hV:
	m.StepsLeft = b - 1
	yY = Fn4736(m, gI, en, gK)
	a = m.M
	b = m.StepsLeft
	yZ = m.G1
	if yZ == 1 {
		goto hY
	}
	lf = yY
	goto hW
hX:
	y1 = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	m.G0 = eo + 16
	if lf != 0 {
		goto hZ
	}
	gL = 10
h0:
	if gL == 10 {
		goto h1
	}
	lg = gL
h2:
	lh = lg
	goto J
hZ:
	gL = y1
	goto h0
h1:
	lg = 2
	goto h2
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gN
	eq = c + 32
	goto c5
c6:
	gO = 0
	zf = m.G1
	if zf == 2 {
		goto h3
	}
	er = eq
	lj = gO
h4:
	zm = m.G1
	if zm == 2 {
		goto h5
	}
	lk = gO
h6:
	zt = m.G1
	if zt == 0 {
		goto h7
	}
	aW = lj
	lm = gO
h8:
	zu = m.G1
	if zu == 0 {
		goto h9
	}
ia:
	zw = m.G1
	ln = 0
	if base.B2i32(zw == ln)|base.B2i32(lk == ln) != 0 {
		goto ib
	}
	gP = aW
ic:
	zz = m.G1
	if zz == 0 {
		goto id
	}
ie:
	lo = gP
ig:
	zA = m.G1
	if zA == 0 {
		goto ih
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	zK = m.G1
	if zK == 1 {
		f = Q
		g = eq
		h = T
		i = R
		j = bm
		k = am
		l = az
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 32
		goto a
	}
	lr = lq
	goto c7
h3:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 8
	zj = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(zj)))
	zk = *(*int32)(unsafe.Add(a, uint32(li)))
	zl = *(*int32)(unsafe.Add(a, uint32(li)+4))
	er = zk
	lj = zl
	goto h4
ii:
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = 0
	zD = m.G2
	zE = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(zE)))
	*(*int32)(unsafe.Add(a, uint32(zD))) = zF + 4
	zG = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = er
	*(*int32)(unsafe.Add(a, uint32(lp)+4)) = aW
	zH = m.G2
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = zJ + 8
	lq = 0
	goto K
h5:
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp - 4
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	lk = zs
	goto h6
h7:
	ll = *(*int32)(unsafe.Add(a, uint32(er)))
	aW = ll
	lm = base.B2i32(ll == 0)
	goto h8
h9:
	if lm != 0 {
		goto L
	}
	if aW&3 != 0 {
		goto L
	}
	zv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if zv&31 == 5 {
		lo = aW
		goto ig
	}
L:
	goto ia
ib:
	m.StepsLeft = b - 1
	zx = Fn6063(m, aW, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		goto ii
	}
	gP = zx
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(er))) = gP
	goto ie
ih:
	lq = lo
	goto K
c8:
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	zM = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = 127
	lu = int32(uint32(zM)>>22) & lt
	es = lu
	aX = base.B2i32(lu != lt)
	aY = ls
	goto c9
da:
	lv = zN
	goto db
dc:
	zO = m.G1
	if base.B2i32(zO == 0)|base.B2i32(e == 33) != 0 {
		goto ij
	}
	lw = es
ik:
	cg = lw
	goto dd
ij:
	m.StepsLeft = b - 1
	zP = Fn3537(m, aY)
	a = m.M
	b = m.StepsLeft
	zQ = m.G1
	if zQ == 1 {
		f = Q
		g = es
		h = T
		i = R
		j = aX
		k = am
		l = aY
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 33
		goto a
	}
	lw = zP
	goto ik
de:
	lx = 0
	if cg < lx {
		gQ = lx
		goto M
	}
	ly = cg & 16777215
	zS = *(*int32)(unsafe.Add(a, _consts[51]))
	if zS <= ly {
		gQ = 0
		goto M
	}
	zT = *(*int32)(unsafe.Add(a, uint32(ly<<4)+uint32(_consts[52])))
	gQ = zT
M:
	zU = *(*int32)(unsafe.Add(a, uint32(gQ+12)))
	if 2 <= zU {
		g3 = cg
		g4 = aX
		g5 = am
		ey = aY
		goto ds
	}
	zV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	et = zV
	goto df
dg:
	m.StepsLeft = b - 1
	zX = Fn7582(m, et)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		f = Q
		g = et
		h = T
		i = R
		j = aX
		k = am
		l = aY
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 34
		goto a
	}
	lz = zX
	goto dh
di:
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eu = z0
	goto dj
dk:
	m.StepsLeft = b - 1
	z2 = Fn4744(m, B, am, eu)
	a = m.M
	b = m.StepsLeft
	z3 = m.G1
	if z3 == 1 {
		f = Q
		g = eu
		h = T
		i = R
		j = aX
		k = am
		l = aY
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 35
		goto a
	}
	lA = z2
	goto dl
dn:
	gB = gR
	T = T + 4
	R = R + 1
	ec = gS
	kO = am
	ce = gT
	goto cH
dp:
	gX = 0
	z6 = m.G1
	if z6 == 2 {
		goto il
	}
	ew = ev
	lB = gX
	lC = gX
im:
	Ae = m.G1
	if Ae == 2 {
		goto in
	}
	gZ = gX
io:
	Al = m.G1
	if Al == 0 {
		goto ip
	}
	ex = lB
	g0 = lC
iq:
	Ao = m.G1
	lE = 0
	if base.B2i32(Ao == lE)|base.B2i32(gZ == lE) != 0 {
		goto ir
	}
	g1 = ew
is:
	Ar = m.G1
	if Ar == 0 {
		goto it
	}
iu:
	At = m.G1
	if base.B2i32(At == 0)|base.B2i32(gZ == 1) != 0 {
		goto iv
	}
iw:
	Av = m.G1
	if Av == 0 {
		goto ix
	}
iy:
	AF = m.G1
	if AF == 1 {
		f = Q
		g = gU
		h = T
		i = R
		j = gV
		k = gW
		l = ev
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 36
		goto a
	}
	goto dq
il:
	z7 = m.G2
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = z9 - 12
	Aa = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(Aa)))
	Ab = *(*int32)(unsafe.Add(a, uint32(gY)))
	Ac = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	Ad = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	ew = Ab
	lB = Ad
	lC = Ac
	goto im
N:
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = lH
	Ay = m.G2
	Az = m.G2
	AA = *(*int32)(unsafe.Add(a, uint32(Az)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = AA + 4
	AB = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = lG
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = g0
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE + 12
	goto iy
in:
	Af = m.G2
	Ag = m.G2
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = Ah - 4
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	gZ = Ak
	goto io
ip:
	Am = m.G0
	lD = Am - 16
	m.G0 = lD
	An = *(*int32)(unsafe.Add(a, _consts[50]))
	ex = lD
	g0 = An
	goto iq
ir:
	m.StepsLeft = b - 1
	Ap = Fn4254(m, ew)
	a = m.M
	b = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		lG = ew
		lH = 0
		goto N
	}
	g1 = Ap
	goto is
it:
	As = *(*int32)(unsafe.Add(a, uint32(g1+4)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = As
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn3962(m, g0, 16816665, ex)
	a = m.M
	b = m.StepsLeft
	lF = 1
	Au = m.G1
	if Au == lF {
		lG = g1
		lH = lF
		goto N
	}
	goto iw
ix:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	g6 = 0
	AI = m.G1
	if AI == 2 {
		goto iz
	}
	ez = ey
	lI = g6
	lJ = g6
iA:
	AQ = m.G1
	if AQ == 2 {
		goto iB
	}
	g8 = g6
iC:
	AX = m.G1
	if AX == 0 {
		goto iD
	}
	eA = lI
	g9 = lJ
iE:
	A0 = m.G1
	lL = 0
	if base.B2i32(A0 == lL)|base.B2i32(g8 == lL) != 0 {
		goto iF
	}
	ha = ez
iG:
	A3 = m.G1
	if A3 == 0 {
		goto iH
	}
iI:
	A5 = m.G1
	if base.B2i32(A5 == 0)|base.B2i32(g8 == 1) != 0 {
		goto iJ
	}
iK:
	A7 = m.G1
	if A7 == 0 {
		goto iL
	}
iM:
	Bh = m.G1
	if Bh == 1 {
		f = Q
		g = g3
		h = T
		i = R
		j = g4
		k = g5
		l = ey
		n = A
		o = d
		p = B
		q = W
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 37
		goto a
	}
	goto du
iz:
	AJ = m.G2
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AJ))) = AL - 12
	AM = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(AM)))
	AN = *(*int32)(unsafe.Add(a, uint32(g7)))
	AO = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	AP = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	ez = AN
	lI = AP
	lJ = AO
	goto iA
O:
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A9))) = lO
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + 4
	Bd = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = lN
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = g9
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg + 12
	goto iM
iB:
	AR = m.G2
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(AR))) = AT - 4
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	g8 = AW
	goto iC
iD:
	AY = m.G0
	lK = AY - 16
	m.G0 = lK
	AZ = *(*int32)(unsafe.Add(a, _consts[50]))
	eA = lK
	g9 = AZ
	goto iE
iF:
	m.StepsLeft = b - 1
	A1 = Fn4254(m, ez)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		lN = ez
		lO = 0
		goto O
	}
	ha = A1
	goto iG
iH:
	A4 = *(*int32)(unsafe.Add(a, uint32(ha+4)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = A4
	goto iI
iJ:
	m.StepsLeft = b - 1
	Fn3962(m, g9, 16816665, eA)
	a = m.M
	b = m.StepsLeft
	lM = 1
	A6 = m.G1
	if A6 == lM {
		lN = ha
		lO = lM
		goto O
	}
	goto iK
iL:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	bo = 0
	Bk = m.G1
	if Bk == 2 {
		goto iN
	}
	eB = bo
	lP = bo
	lQ = bo
	lR = bo
	lS = bo
iO:
	Bu = m.G1
	if Bu == 2 {
		goto iP
	}
	eC = bo
iQ:
	BB = m.G1
	if BB == 0 {
		goto iR
	}
	ck = lP
	cl = lQ
	cm = lR
	eD = lS
iS:
	BF = m.G1
	if BF == 0 {
		goto iT
	}
	eE = eB
iU:
	BG = m.G1
	lX = 0
	if base.B2i32(BG == lX)|base.B2i32(eC == lX) != 0 {
		goto iV
	}
	cn = ck
iW:
	BJ = m.G1
	if BJ == 0 {
		goto iX
	}
	bp = eE
	lZ = cn
iY:
	BK = m.G1
	if BK == 0 {
		goto iZ
	}
	eF = lZ
i0:
	BL = m.G1
	if base.B2i32(BL == 0)|base.B2i32(eC == 1) != 0 {
		goto i1
	}
	bq = eF
i2:
	BO = m.G1
	if BO == 0 {
		goto i3
	}
	hd = cl
i4:
	BP = m.G1
	if base.B2i32(BP == 0)|base.B2i32(eC == 2) != 0 {
		goto i5
	}
	he = bp
i6:
	BS = m.G1
	if BS == 0 {
		goto i7
	}
i8:
	l4 = bq
i9:
	BU = m.G1
	if BU == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	B4 = m.G1
	if B4 == 1 {
		f = ch
		g = bn
		h = aZ
		i = a0
		j = ao
		k = ci
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 38
		goto a
	}
	ah = l5
	goto dx
iN:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 20
	Bo = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(cj)))
	Bq = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	Br = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	Bs = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	Bt = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	eB = Bp
	lP = Bt
	lQ = Bq
	lR = Br
	lS = Bs
	goto iO
i:
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	*(*int32)(unsafe.Add(a, uint32(BW))) = hi
	BX = m.G2
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BX))) = BZ + 4
	B0 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(B0)))
	*(*int32)(unsafe.Add(a, uint32(co))) = hf
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = eD
	B1 = m.G2
	B2 = m.G2
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B1))) = B3 + 20
	l5 = 0
	goto P
iP:
	Bv = m.G2
	Bw = m.G2
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bv))) = Bx - 4
	By = m.G2
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	eC = BA
	goto iQ
iR:
	BC = m.G0
	lT = BC - 16
	m.G0 = lT
	lU = eB + 17
	lV = 24
	if uint32(lV) < uint32(lU) {
		goto jb
	}
	hc = lV
jc:
	m.StepsLeft = b - 1
	BD = Fn4548(m, hc)
	a = m.M
	b = m.StepsLeft
	BE = *(*int32)(unsafe.Add(a, _consts[9]))
	ck = base.B2i32(BD == 0)
	cl = hc
	cm = lT
	eD = BE
	goto iS
jb:
	hc = lU
	goto jc
iT:
	if ck != 0 {
		bp = eB
		lZ = ck
		goto iY
	}
	lW = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = lW
	eE = lW
	goto iU
iV:
	m.StepsLeft = b - 1
	BH = Fn4431(m, eE, eD, 5, cl)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		hf = eE
		hg = ck
		hh = cl
		hi = 0
		goto i
	}
	cn = BH
	goto iW
iX:
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+16))) = uint8(lY)
	*(*int32)(unsafe.Add(a, uint32(cn+12))) = lY
	l4 = cn
	goto i9
iZ:
	l1 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = l1
	eF = l1
	goto i0
i1:
	m.StepsLeft = b - 1
	BM = Fn4431(m, eF, eD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	l2 = 1
	BN = m.G1
	if BN == l2 {
		hf = bp
		hg = eF
		hh = cl
		hi = l2
		goto i
	}
	bq = BM
	goto i2
i3:
	*(*int32)(unsafe.Add(a, uint32(bq+20))) = bp
	*(*int64)(unsafe.Add(a, uint32(bq+12))) = 0
	hd = bq + 16
	goto i4
i5:
	l3 = 1
	m.StepsLeft = b - 1
	BQ = Fn4586(m, bp, l3)
	a = m.M
	b = m.StepsLeft
	BR = m.G1
	if BR == l3 {
		hf = bp
		hg = bq
		hh = hd
		hi = 2
		goto i
	}
	he = BQ
	goto i6
i7:
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	BT = 0
	*(*uint8)(unsafe.Add(a, uint32(he))) = uint8(BT)
	goto i8
ja:
	m.G0 = cm + 16
	l5 = l4
	goto P
dy:
	l6 = ah + 4
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	hj = l6
	goto dz
dA:
	m.StepsLeft = b - 1
	B7 = Fn4702(m, B, 3615, ah)
	a = m.M
	b = m.StepsLeft
	B8 = m.G1
	if B8 == 1 {
		f = hj
		g = bn
		h = aZ
		i = a0
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 39
		goto a
	}
	l7 = B7
	goto dB
dC:
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if hk&32768 == 0 {
		goto jd
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(B+28)))
	l8 = Ca
je:
	eG = l8<<2 + 4
	hl = hk
	goto dD
jd:
	l8 = int32(uint32(hk)>>16) & 15
	goto je
dE:
	cp = 0
	Cc = m.G1
	if Cc == 2 {
		goto jf
	}
	eH = eG
	l9 = cp
	ma = cp
	mb = cp
	mc = cp
jg:
	Cm = m.G1
	if Cm == 2 {
		goto jh
	}
	eI = cp
ji:
	Ct = m.G1
	if Ct == 0 {
		goto jj
	}
	cr = l9
	cs = ma
	ct = mb
	eJ = mc
jk:
	Cx = m.G1
	if Cx == 0 {
		goto jl
	}
	eK = eH
jm:
	Cy = m.G1
	mh = 0
	if base.B2i32(Cy == mh)|base.B2i32(eI == mh) != 0 {
		goto jn
	}
	cu = cr
jo:
	CB = m.G1
	if CB == 0 {
		goto jp
	}
	br = eK
	mj = cu
jq:
	CC = m.G1
	if CC == 0 {
		goto jr
	}
	eL = mj
js:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(eI == 1) != 0 {
		goto jt
	}
	bs = eL
ju:
	CG = m.G1
	if CG == 0 {
		goto jv
	}
	hn = cs
jw:
	CH = m.G1
	if base.B2i32(CH == 0)|base.B2i32(eI == 2) != 0 {
		goto jx
	}
	ho = br
jy:
	CK = m.G1
	if CK == 0 {
		goto jz
	}
jA:
	mn = bs
jB:
	CM = m.G1
	if CM == 0 {
		goto jC
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	CW = m.G1
	if CW == 1 {
		f = eG
		g = hl
		h = aZ
		i = a0
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 40
		goto a
	}
	aA = mo
	goto dF
jf:
	Cd = m.G2
	Ce = m.G2
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)))
	*(*int32)(unsafe.Add(a, uint32(Cd))) = Cf - 20
	Cg = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Cg)))
	Ch = *(*int32)(unsafe.Add(a, uint32(cq)))
	Ci = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Cj = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Ck = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	Cl = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	eH = Ch
	l9 = Cl
	ma = Ci
	mb = Cj
	mc = Ck
	goto jg
j:
	CN = m.G2
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = hs
	CP = m.G2
	CQ = m.G2
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(CP))) = CR + 4
	CS = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = hp
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = hr
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = eJ
	CT = m.G2
	CU = m.G2
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	*(*int32)(unsafe.Add(a, uint32(CT))) = CV + 20
	mo = 0
	goto Q
jh:
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp - 4
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)))
	eI = Cs
	goto ji
jj:
	Cu = m.G0
	md = Cu - 16
	m.G0 = md
	me = eH + 17
	mf = 24
	if uint32(mf) < uint32(me) {
		goto jD
	}
	hm = mf
jE:
	m.StepsLeft = b - 1
	Cv = Fn4548(m, hm)
	a = m.M
	b = m.StepsLeft
	Cw = *(*int32)(unsafe.Add(a, _consts[9]))
	cr = base.B2i32(Cv == 0)
	cs = hm
	ct = md
	eJ = Cw
	goto jk
jD:
	hm = me
	goto jE
jl:
	if cr != 0 {
		br = eH
		mj = cr
		goto jq
	}
	mg = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = mg
	eK = mg
	goto jm
jn:
	m.StepsLeft = b - 1
	Cz = Fn4431(m, eK, eJ, 5, cs)
	a = m.M
	b = m.StepsLeft
	CA = m.G1
	if CA == 1 {
		hp = eK
		hq = cr
		hr = cs
		hs = 0
		goto j
	}
	cu = Cz
	goto jo
jp:
	mi = 0
	*(*uint8)(unsafe.Add(a, uint32(cu+16))) = uint8(mi)
	*(*int32)(unsafe.Add(a, uint32(cu+12))) = mi
	mn = cu
	goto jB
jr:
	mk = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = mk
	eL = mk
	goto js
jt:
	m.StepsLeft = b - 1
	CE = Fn4431(m, eL, eJ, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ml = 1
	CF = m.G1
	if CF == ml {
		hp = br
		hq = eL
		hr = cs
		hs = ml
		goto j
	}
	bs = CE
	goto ju
jv:
	*(*int32)(unsafe.Add(a, uint32(bs+20))) = br
	*(*int64)(unsafe.Add(a, uint32(bs+12))) = 0
	hn = bs + 16
	goto jw
jx:
	mm = 1
	m.StepsLeft = b - 1
	CI = Fn4586(m, br, mm)
	a = m.M
	b = m.StepsLeft
	CJ = m.G1
	if CJ == mm {
		hp = br
		hq = bs
		hr = hn
		hs = 2
		goto j
	}
	ho = CI
	goto jy
jz:
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	CL = 0
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(CL)
	goto jA
jC:
	m.G0 = ct + 16
	mo = mn
	goto Q
dG:
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 0
	mp = ah + 16
	CY = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if CZ&32 != 0 {
		goto jF
	}
	cw = mp
jG:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw
	mq = cw + CY
	eM = base.B2i32(uint32(mq) <= uint32(cw))
	ht = cw
	a1 = mq
	goto dH
jF:
	C0 = *(*int32)(unsafe.Add(a, uint32(mp)))
	cw = C0
	goto jG
dI:
	mr = C1
	goto dJ
dK:
	ms = eM
	hu = ht
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C2 = m.G1
	if C2 != 0 {
		goto jI
	}
	eN = c + 56
jJ:
	C3 = m.G1
	if base.B2i32(C3 == 0)|base.B2i32(e == 41) != 0 {
		goto jK
	}
	mt = eN
jL:
	C6 = m.G1
	if C6 == 0 {
		goto jM
	}
	mG = mt
	mH = hu
jN:
	mI = mG
	eR = mH
	goto dL
jI:
	eN = ms
	goto jJ
jK:
	m.StepsLeft = b - 1
	C4 = Fn7534(m, aA, eN, 4)
	a = m.M
	b = m.StepsLeft
	C5 = m.G1
	if C5 == 1 {
		f = eN
		g = hu
		h = a1
		i = aA
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 41
		goto a
	}
	mt = C4
	goto jL
jM:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aB&3 == 0 {
		bt = aB
		goto b
	}
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if C7 == 0 {
		goto jO
	}
	eO = aB + 1
	if eO&3 == 0 {
		bt = eO
		goto b
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if C8 == 0 {
		cx = eO
		goto c
	}
	eP = aB + 2
	if eP&3 == 0 {
		bt = eP
		goto b
	}
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if C9 == 0 {
		cx = eP
		goto c
	}
	mu = 3
	eQ = aB + mu
	if eQ&mu == 0 {
		bt = eQ
		goto b
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if Da == 0 {
		cx = eQ
		goto c
	}
	hv = aB + 4
	if hv&3 != 0 {
		cx = hv
		goto c
	}
	bt = hv
b:
	mv = bt - 5
	mw = bt - 4
jP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = 4
	my = mv + mx
	hw = mw + mx
	mz = *(*int32)(unsafe.Add(a, uint32(hw)))
	mA = -2139062144
	if (16843008-mz|mz)&mA == mA {
		mv = my
		mw = hw
		goto jP
	}
	mB = my
	hx = hw
jQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = 1
	mD = mB + mC
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	if Db != 0 {
		mB = mD
		hx = hx + mC
		goto jQ
	}
	cx = mD
c:
	mE = cx - aB
jR:
	cy = mE + aB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	mF = base.B2i32(uint32(cy) < uint32(a1))
	if uint32(cy) < uint32(a1) {
		ms = mF
		hu = cy
		goto jH
	}
	mG = mF
	mH = cy
	goto jN
jO:
	mE = 0
	goto jR
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	eS = c + 56
	goto dN
dO:
	m.StepsLeft = b - 1
	De = Fn7534(m, aA, eS, 4)
	a = m.M
	b = m.StepsLeft
	Df = m.G1
	if Df == 1 {
		f = eS
		g = eR
		h = a1
		i = aA
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 42
		goto a
	}
	mJ = De
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA
	eT = c + 32
	goto dR
dS:
	hy = 0
	Di = m.G1
	if Di == 2 {
		goto jS
	}
	eU = eT
	mL = hy
jT:
	Dp = m.G1
	if Dp == 2 {
		goto jU
	}
	mM = hy
jV:
	Dw = m.G1
	if Dw == 0 {
		goto jW
	}
	a2 = mL
	mO = hy
jX:
	Dx = m.G1
	if Dx == 0 {
		goto jY
	}
jZ:
	Dz = m.G1
	mP = 0
	if base.B2i32(Dz == mP)|base.B2i32(mM == mP) != 0 {
		goto j0
	}
	hz = a2
j1:
	DC = m.G1
	if DC == 0 {
		goto j2
	}
j3:
	mQ = hz
j4:
	DD = m.G1
	if DD == 0 {
		goto j5
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	DN = m.G1
	if DN == 1 {
		f = eT
		g = eR
		h = a1
		i = aA
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 43
		goto a
	}
	mT = mS
	goto dT
jS:
	Dj = m.G2
	Dk = m.G2
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)))
	*(*int32)(unsafe.Add(a, uint32(Dj))) = Dl - 8
	Dm = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Dn = *(*int32)(unsafe.Add(a, uint32(mK)))
	Do = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	eU = Dn
	mL = Do
	goto jT
j6:
	DE = m.G2
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = 0
	DG = m.G2
	DH = m.G2
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	*(*int32)(unsafe.Add(a, uint32(DG))) = DI + 4
	DJ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(DJ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = eU
	*(*int32)(unsafe.Add(a, uint32(mR)+4)) = a2
	DK = m.G2
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = DM + 8
	mS = 0
	goto R
jU:
	Dq = m.G2
	Dr = m.G2
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	*(*int32)(unsafe.Add(a, uint32(Dq))) = Ds - 4
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	mM = Dv
	goto jV
jW:
	mN = *(*int32)(unsafe.Add(a, uint32(eU)))
	a2 = mN
	mO = base.B2i32(mN == 0)
	goto jX
jY:
	if mO != 0 {
		goto S
	}
	if a2&3 != 0 {
		goto S
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Dy&31 == 5 {
		mQ = a2
		goto j4
	}
S:
	goto jZ
j0:
	m.StepsLeft = b - 1
	DA = Fn6063(m, a2, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		goto j6
	}
	hz = DA
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(eU))) = hz
	goto j3
j5:
	mS = mQ
	goto R
dU:
	DP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	DQ = *(*int32)(unsafe.Add(a, uint32(DP+12)))
	hA = c + 60
	bu = DQ
	goto dV
dW:
	bv = 0
	DS = m.G1
	if DS == 2 {
		goto j7
	}
	hB = hA
	cz = bu
	hC = bv
	mU = bv
	mV = bv
	eV = bv
	eW = bv
j8:
	D4 = m.G1
	if D4 == 2 {
		goto j9
	}
	eX = bv
ka:
	Eb = m.G1
	if Eb == 0 {
		goto kb
	}
	eY = mU
	eZ = mV
kc:
	Ed = m.G1
	if Ed == 0 {
		goto kd
	}
	e0 = hB
ke:
	Ef = m.G1
	mX = 0
	if base.B2i32(Ef == mX)|base.B2i32(eX == mX) != 0 {
		goto kf
	}
kg:
	Eh = m.G1
	if Eh == 0 {
		goto kh
	}
	cA = e0
ki:
	Ei = m.G1
	if Ei == 0 {
		goto kj
	}
	e1 = eY
kk:
	Ej = m.G1
	if base.B2i32(Ej == 0)|base.B2i32(eX == 1) != 0 {
		goto kl
	}
	bw = e1
km:
	Em = m.G1
	if Em == 0 {
		goto kn
	}
	hD = eV
	hE = eW
ko:
	Eo = m.G1
	if base.B2i32(Eo == 0)|base.B2i32(eX == 2) != 0 {
		goto kp
	}
	m4 = cA
kq:
	Er = m.G1
	if Er == 0 {
		goto kr
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	EB = m.G1
	if EB == 1 {
		f = hA
		g = eR
		h = a1
		i = bu
		j = ao
		k = ah
		l = ap
		n = A
		o = d
		p = B
		q = aq
		r = x
		s = D
		t = y
		u = E
		v = F
		w = 44
		goto a
	}
	goto dX
j7:
	DT = m.G2
	DU = m.G2
	DV = *(*int32)(unsafe.Add(a, uint32(DU)))
	*(*int32)(unsafe.Add(a, uint32(DT))) = DV - 28
	DW = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(DW)))
	DX = *(*int32)(unsafe.Add(a, uint32(a3)))
	DY = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	DZ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	D0 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	D1 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	D2 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	D3 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hB = DX
	cz = D3
	hC = DY
	mU = DZ
	mV = D0
	eV = D1
	eW = D2
	goto j8
k:
	Es = m.G2
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	*(*int32)(unsafe.Add(a, uint32(Et))) = hJ
	Eu = m.G2
	Ev = m.G2
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Eu))) = Ew + 4
	Ex = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = hF
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = hC
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hG
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = eZ
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hH
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = hI
	Ey = m.G2
	Ez = m.G2
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)))
	*(*int32)(unsafe.Add(a, uint32(Ey))) = EA + 28
	goto T
j9:
	D5 = m.G2
	D6 = m.G2
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	*(*int32)(unsafe.Add(a, uint32(D5))) = D7 - 4
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	eX = Ea
	goto ka
kb:
	Ec = m.G0
	mW = Ec - 16
	m.G0 = mW
	eY = base.B2i32(0 <= cz)
	eZ = mW
	goto kc
kd:
	if eY != 0 {
		cA = hB
		goto ki
	}
	Ee = *(*int32)(unsafe.Add(a, _consts[50]))
	e0 = Ee
	goto ke
kf:
	mY = 0
	m.StepsLeft = b - 1
	Fn3962(m, e0, 16964780, mY)
	a = m.M
	b = m.StepsLeft
	Eg = m.G1
	if Eg == 1 {
		hF = e0
		hG = eY
		hH = eV
		hI = eW
		hJ = mY
		goto k
	}
	goto kg
kh:
	base.Wasm_trap_unreachable()
	for {
	}
kj:
	mZ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = mZ
	e1 = mZ
	goto kk
kl:
	m0 = 0
	m.StepsLeft = b - 1
	Ek = Fn4428(m, e1, m0, 32794, 1610612736, m0, 16)
	a = m.M
	b = m.StepsLeft
	m1 = 1
	El = m.G1
	if El == m1 {
		hF = cA
		hG = e1
		hH = eV
		hI = eW
		hJ = m1
		goto k
	}
	bw = Ek
	goto km
kn:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	m2 = bw + 12
	En = 0
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(En)
	m3 = bw + 4
	*(*int64)(unsafe.Add(a, uint32(m3))) = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = bw
	hD = m2
	hE = m3
	goto ko
kp:
	m.StepsLeft = b - 1
	Ep = Fn4561(m, cz)
	a = m.M
	b = m.StepsLeft
	Eq = m.G1
	if Eq == 1 {
		hF = cA
		hG = bw
		hH = hD
		hI = hE
		hJ = 2
		goto k
	}
	m4 = Ep
	goto kq
kr:
	*(*int32)(unsafe.Add(a, uint32(bw+8))) = cz
	*(*int32)(unsafe.Add(a, uint32(hE))) = m4
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hC)
	m.G0 = eZ + 16
	goto T
dY:
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m6 = m5 + 16
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+1)))
	if ED&32 != 0 {
		goto ks
	}
	m7 = m6
kt:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bu != 0 {
		goto ku
	}
	m9 = m8
kv:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ah
	*(*int32)(unsafe.Add(a, uint32(d+20))) = m9
	goto o
ks:
	EE = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = EE
	goto kt
ku:
	if bu != 0 {
		goto kw
	}
kx:
	EG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m9 = EG
	goto kv
kw:
	EF = *(*int32)(unsafe.Add(a, uint32(m8+4)))
	base.MemoryCopy(m, EF, m7, bu)
	goto kx
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 52
	m.G0 = c - -64
	m.StepsLeft = b
	return 2
}
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, kp, kq, kr, ks, kt, W, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, bZ, cx, bI, c9 int32
	var gX, gY, gZ, d8, d9, g0, ea, g1, eb, ec, ed, ee, fk, ef, g2, g3 int32
	var fl, kP, kQ, kR, kS, kT, kU, kV, eg, kW, kX, fm, g4, fn, da, eh int32
	var db, ei, cy, dc, ej, kY, g5, g6, ek, kZ, g7, cz, k0, k1, k2, k3 int32
	var k4, b0, k5, k6, k7, k8, k9, la, lb, fo, dd, fp, g8, g9, el, em int32
	var lc, ld, le, lf, lg, lh, li, en, lj, lk, ha, eo, ep, ll, lm, eq int32
	var ln, hb, hc, lo, lp, de, lq, hd, er, lr, he, ls, hf, lt, cA, lu int32
	var hg, lv, hh, fq, fr, lw, lx, ly, fs, lz, ft, fu, fv, fw, fx, lA int32
	var lB, lC, lD, lE, lF, b1, lG, lH, lI, hi, lJ, hj, hk, fy, fz, lK int32
	var lL, hl, es, et, lM, hm, hn, fA, ho, hp, hq, hr, hs, ht, hu, hv int32
	var g, o, d, fB, aM, fC, c, df, R, k, T, p, f, e, t, h int32
	var q, i, r, l, n, j, lN, hw, hx, lO, lP, hy, lQ, cB, lR, lS int32
	var lT, fD, eu, lU, lV, lW, hz, bh, bJ, lX, aA, lY, hA, hB, hC, hD int32
	var fE, aC, ev, lZ, l4, fF, l5, hE, l6, l7, l8, b2, l9, ma, mb, ew int32
	var mc, md, me, hF, mf, hG, b3, hH, aw, mg, bK, mh, hI, mi, mj, fG int32
	var mk, hJ, ml, mm, mn, b4, mo, mp, mq, ex, mr, ms, mt, hK, mu, hL int32
	var ey, fH, fI, mv, hM, hN, fJ, aD, ez, mw, mx, fK, my, hO, mz, mA int32
	var mB, b5, mC, mD, mE, eA, mF, mG, mH, hP, mI, hQ, eB, eC, cC, mJ int32
	var mK, hR, hS, bi, bj, bk, mL, hT, az, cD, ax, hU, mM, hV, eD, hW int32
	var hX, mN, hY, aB, mO, mP, hZ, fL, cE, aE, eE, h0, mQ, h1, fM, mR int32
	var fN, mS, h2, mT, mU, mV, cF, mW, eF, mX, mY, eG, mZ, m0, m1, fO int32
	var m2, h3, m3, h4, h5, dg, fP, cG, m4, h6, h7, fQ, fR, m5, S, fS int32
	var b6, s, m6, h8, eH, ar, m7, h9, m8, m9, na, b7, nb, nc, nd, b8 int32
	var ne, nf, ng, be, nh, dh, ni, ia, fT, bL, nj, nk, nl, cH, nm, nn int32
	var no, eI, di, np, nq, nr, fU, ns, ib, ic, eJ, eK, nt, dj, nu, id int32
	var nv, fV, nw, ie, ig, ih, ii, aN, ij, bl, ik, nx, bM, bN, bm, il int32
	var im, in, bO, bP, bQ, bR, bS, fW, bf, fX, ny, io, ip, nz, nA, nB int32
	var cI, nC, nD, nE, eL, fY, nF, nG, nH, iq, dk, av, nI, cJ, nJ, ir int32
	var is, dl, nK, it, nL, nM, nN, b9, nO, nP, nQ, eM, nR, nS, nT, fZ int32
	var nU, eN, f0, nV, f1, iu, nW, iv, f2, iw, nX, ix, dm, ca, bn, nY int32
	var iy, f3, nZ, dn, do, dp, dq, cK, dr, ds, dt, du, n0, iz, f4, f5 int32
	var f6, f7, eO, f8, f9, ga, gb, n1, iA, bo, gc, cb, cL, gd, dv, cM int32
	var cN, cO, n2, ge, iB, gf, n3, gg, gh, gi, gj, gk, gl, iC, iD, gm int32
	var n4, iE, iF, iG, iH, iI, gn, iJ, iK, iL, n5, iM, iN, bp, aF, cc int32
	var gp, cd, bq, cP, cQ, dw, n6, gq, eP, n7, iO, n8, n9, oa, eQ, ob int32
	var iP, iQ, oc, eR, dx, od, oe, of, gr, og, iR, iS, iT, oh, gs, oi int32
	var iU, iV, iW, iX, gt, gu, gv, eS, ay, bT, aO, aP, bg, ce, oj, eT int32
	var gw, gx, dy, cR, cS, dz, ok, eU, eV, eW, eX, eY, ol, iY, gy, gz int32
	var cT, cU, cV, om, on, oo, cf, op, eZ, oq, or, dA, os, ot, ou, gA int32
	var ov, gB, iZ, ow, cg, ch, ci, cW, bU, e0, cj, e1, br, ck, bV, cl int32
	var cm, cn, co, cp, bs, cq, bt, cr, cs, ct, ox, i0, i1, dB, dC, cu int32
	var i2, e2, gC, aK, dD, dE, dF, dG, dH, cX, cY, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, oy, oz, e3, i3, gD, aG, gE, oA, oB, gF, oC, i4, oD int32
	var oE, oF, cZ, oG, e4, oH, oI, e5, oJ, oK, oL, gG, oM, i5, oN, i6 int32
	var i7, c0, bW, c1, oO, oP, i8, i9, gH, dQ, e6, oQ, bu, bv, aH, cv int32
	var aI, ja, as, e7, c2, bw, aQ, bx, aR, aS, by, bz, bA, bB, bC, bD int32
	var bE, bF, oR, jb, gI, oS, gJ, oT, jc, oU, oV, oW, c3, oX, oY, oZ int32
	var gK, e8, o0, o1, o2, jd, dR, gL, bG, o3, o4, je, jf, jg, jh, o5 int32
	var ji, gM, e9, fa, fb, o6, o7, fc, jj, gN, gO, aJ, o8, o9, gP, pa int32
	var jk, pb, pc, pd, c4, pe, fd, pf, pg, fe, ph, pi, pj, gQ, pk, jl int32
	var pl, jm, jn, ff, bX, bY, pm, pn, jo, jp, gR, gS, fg, po, jq, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, aL, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, pp, jr, dS, dT, dU, c5, dV, dW, dX, dY, dZ int32
	var c6, d0, d1, d2, d3, bH, d4, cw, d5, d6, c7, d7, c8, pq, fh, js int32
	var fi, jt, ju, jv, pr, gT, jw, ps, jx, jy, jz, jA, jB, jC, jD, X int32
	var Y, Z, at, U, aa, V, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, pt, jE, jF, jG, gU, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, fj, jY, jZ, pu, gV int32
	var pv, j0, j1, j2, pw, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, px, py, gW, pz, pA int32
	var pB, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, pC, pD, pE, pF, pG, pH, aq, pI, pJ int32
	var pK int32
	au = 0
	kp = m.G1
	if kp == 2 {
		goto z
	}
	bZ = l0
	cx = l1
	bI = l2
	c9 = l3
	gX = au
	gY = au
	gZ = au
	d8 = au
	d9 = au
	g0 = au
	ea = au
	g1 = au
	eb = au
	ec = au
	ed = au
	ee = au
	fk = au
	ef = au
	g2 = au
	g3 = au
	fl = au
A:
	kP = m.G1
	if kP == 2 {
		goto B
	}
	eg = au
C:
	kW = m.G1
	if kW == 0 {
		goto D
	}
	da = gX
	eh = gY
	db = gZ
	ei = g0
	cy = g1
	dc = g2
	ej = g3
E:
	kY = m.G1
	if kY == 0 {
		goto F
	}
	ek = da
G:
	kZ = m.G1
	g7 = 0
	if base.B2i32(kZ == g7)|base.B2i32(eg == g7) != 0 {
		goto H
	}
	hj = fk
I:
	hk = ek
	fy = ei
	fz = hj
J:
	lK = m.G1
	if lK == 0 {
		goto K
	}
	es = hk
	et = fl
L:
	lM = m.G1
	if lM == 0 {
		goto M
	}
	ho = c9
	hp = es
	hq = d9
	hr = fy
	hs = ea
	ht = cy
	hu = eb
	hv = ed
N:
	g = bZ
	o = cx
	d = bI
	fB = ho
	aM = hp
	fC = eh
	c = db
	df = d8
	R = hq
	k = eg
	T = hr
	p = hs
	f = ht
	e = hu
	t = ec
	h = hv
	q = ee
	i = fz
	r = ef
	l = dc
	n = ej
	j = et
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = m.G1
	if lN|f == 0 {
		goto P
	}
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	cB = fB
R:
	lR = m.G1
	if lR == 0 {
		goto S
	}
	fD = cB
	eu = fC
T:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
	hz = eu
V:
	bh = fD
	bJ = hz
W:
	lX = m.G1
	if lX != 0 {
		goto X
	}
	aA = base.B2i32(bJ == 92)
Y:
	lY = m.G1
	if lY == 0 {
		goto Z
	}
	hD = aM
aa:
	fE = bh
	aC = hD
	ev = bJ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = m.G1
	if lZ|f == 0 {
		goto ac
	}
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(k == 3) != 0 {
		goto ad
	}
	b2 = ev
ae:
	l9 = m.G1
	if l9 == 0 {
		goto af
	}
	ew = fE
ag:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(k == 4) != 0 {
		goto ah
	}
	hF = ew
ai:
	mf = m.G1
	if mf != 0 {
		goto aj
	}
	hG = aC + b2
ak:
	b3 = hF
	hH = b2
	aw = hG
al:
	mg = m.G1
	if mg != 0 {
		goto am
	}
	bK = b3 - 67
an:
	mh = m.G1
	if mh == 0 {
		goto ao
	}
ap:
	mi = m.G1
	if mi|f == 0 {
		goto aq
	}
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	b4 = bK
as:
	mo = m.G1
	if mo == 0 {
		goto at
	}
	ex = b3
au:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(k == 6) != 0 {
		goto av
	}
	hK = ex
aw:
	mu = m.G1
	if mu != 0 {
		goto ax
	}
	hL = aw + b4
ay:
	ey = hK
	fH = b4
	fI = hL
az:
	mv = m.G1
	if mv == 0 {
		goto aA
	}
	hN = ey
aB:
	fJ = hN
	aD = fI
	ez = fH
aC:
	mw = m.G1
	if mw|f == 0 {
		goto aD
	}
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(k == 7) != 0 {
		goto aE
	}
	b5 = ez
aF:
	mC = m.G1
	if mC == 0 {
		goto aG
	}
	eA = fJ
aH:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(k == 8) != 0 {
		goto aI
	}
	hP = eA
aJ:
	mI = m.G1
	if mI != 0 {
		goto aK
	}
	hQ = aD + b5
aL:
	eB = hP
	eC = b5
	cC = hQ
aM:
	mJ = m.G1
	if mJ == 0 {
		goto aN
	}
	hS = eB
aO:
	bi = hS
	bj = cC
	bk = eC
d:
	mL = m.G1
	if mL == 0 {
		goto aP
	}
	az = bi
	cD = bj
	ax = bk
	hU = aA
aQ:
	mM = m.G1
	if mM == 0 {
		goto aR
	}
	aB = hU
aS:
	mO = m.G1
	if mO == 0 {
		goto aT
	}
	cE = R
aU:
	aE = az
	eE = ax
	h0 = T
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = m.G1
	if mQ == 0 {
		goto aW
	}
	fM = h0
aX:
	mR = m.G1
	if mR|f == 0 {
		goto aY
	}
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(k == 9) != 0 {
		goto aZ
	}
	cF = fM
a0:
	mW = m.G1
	if mW != 0 {
		goto a1
	}
	eF = base.B2i32(cF <= 0)
a2:
	mX = m.G1
	if mX == 0 {
		goto a3
	}
	eG = eF
a4:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(k == 10) != 0 {
		goto a5
	}
	fO = eG
a6:
	m2 = m.G1
	if m2 == 0 {
		dg = fO
		fP = cF
		cG = aE + cF
		goto o
	}
	h3 = fO
a7:
	m3 = m.G1
	if m3 != 0 {
		goto a8
	}
	h4 = -1
	h5 = aE + 1
a9:
	dg = h4
	fP = cF
	cG = h5
o:
	m4 = m.G1
	if m4 == 0 {
		goto ba
	}
	fQ = dg
	fR = fP
bb:
	m5 = m.G1
	if m5 == 0 {
		goto bc
	}
	S = cG
	fS = fQ
	b6 = cE
	s = fR
bd:
	m6 = m.G1
	if m6 == 0 {
		goto be
	}
	eH = cD
	ar = fS
bf:
	m7 = m.G1
	if ar != 0 {
		goto bg
	}
	h9 = 1
bh:
	if h9 != 0 {
		goto bi
	}
	ib = eH
	ic = aB
	eJ = b6
	eK = t
bj:
	nt = m.G1
	if nt == 0 {
		goto bk
	}
	ig = ib
	ih = ic
	ii = eJ
bl:
	aN = ig
	ij = ih
	bl = ii
	ik = eK
bm:
	nx = m.G1
	if nx == 0 {
		goto bn
	}
	in = S
	bO = ij
	bP = bl
	bQ = ik
	bR = q
	bS = r
bo:
	fW = in
	bf = aN
	fX = ar
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = m.G1
	if ny|f == 0 {
		goto bq
	}
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(k == 15) != 0 {
		goto br
	}
	cI = fW
bs:
	nC = m.G1
	if nC == 0 {
		goto bt
	}
	eL = cI
	fY = fX
bu:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(k == 16) != 0 {
		goto bv
	}
	iq = eL
bw:
	dk = iq
	av = fY
bx:
	nI = m.G1
	if nI != 0 {
		goto by
	}
	cJ = base.B2i32(dk == 92)
bz:
	nJ = m.G1
	if nJ == 0 {
		goto bA
	}
	dl = dk
bB:
	nK = m.G1
	if dl != 0 {
		goto bC
	}
	it = 1
bD:
	if it == 0 {
		eN = dl
		f0 = cJ
		goto p
	}
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(k == 17) != 0 {
		goto bE
	}
	b9 = cJ
bF:
	nO = m.G1
	if nO == 0 {
		goto bG
	}
	eM = dl
bH:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(k == 18) != 0 {
		goto bI
	}
	fZ = eM
bJ:
	nU = m.G1
	if nU == 0 {
		dm = fZ
		ca = av
		bn = b9 + av
		goto e
	}
	eN = fZ
	f0 = b9
p:
	nV = m.G1
	if nV == 0 {
		dm = eN
		ca = av
		bn = av + 1
		goto e
	}
	f1 = eN
	iu = f0
bK:
	nW = m.G1
	if nW == 0 {
		goto bL
	}
	iv = f1
	f2 = iu
	iw = av
bM:
	nX = m.G1
	if nX != 0 {
		goto bN
	}
	ix = f2 + 1
bO:
	dm = iv
	ca = iw
	bn = ix
e:
	nY = m.G1
	if nY == 0 {
		goto bP
	}
	f3 = dm
bQ:
	nZ = m.G1
	if nZ == 0 {
		X = g
		Y = o
		Z = d
		at = f3
		U = bn
		aa = ca
		V = c
		ab = bO
		ac = bP
		ad = k
		ae = s
		af = p
		ag = f
		ah = e
		ai = bQ
		aj = h
		ak = bR
		al = i
		am = bS
		an = l
		ao = n
		ap = j
		goto b
	}
	dn = f3
	do = bn
	dp = ca
	dq = bO
	cK = bP
	dr = s
	ds = bQ
	dt = bR
	du = bS
f:
	n0 = m.G1
	if n0 == 0 {
		goto bR
	}
	f4 = dn
	f5 = do
	f6 = dp
	f7 = dq
	eO = cK
	f8 = dr
	f9 = ds
	ga = dt
	gb = du
bS:
	n1 = m.G1
	if n1 == 0 {
		goto bT
	}
	bo = f4
	gc = f5
	cb = f6
	cL = f7
	gd = eO
	dv = f8
	cM = f9
	cN = ga
	cO = gb
q:
	n2 = m.G1
	if n2 == 0 {
		goto bU
	}
	gg = bo
	gh = gc
	gi = cb
	gj = cL
	gk = gd
	gl = dv
	iC = cM
	iD = cN
	gm = cO
bV:
	n4 = m.G1
	if n4 == 0 {
		goto bW
	}
	iE = gg
	iF = gh
	iG = gi
	iH = gj
	iI = gk
	gn = gl
	iJ = iC
	iK = iD
	iL = gm
bX:
	n5 = m.G1
	if n5 == 0 {
		goto bY
	}
	iM = iJ
	iN = iK
bZ:
	bp = iE
	aF = iF
	cc = iG
	gp = iH
	cd = iI
	bq = gn
	cP = iM
	cQ = iN
	dw = iL
r:
	n6 = m.G1
	if n6 == 0 {
		goto b0
	}
	eP = gp
b1:
	n7 = m.G1
	if cc != 0 {
		goto b2
	}
	iO = 1
b3:
	if iO != 0 {
		goto b4
	}
	iR = cc
	iS = eP
	iT = cd
b5:
	oh = m.G1
	if oh == 0 {
		goto b6
	}
	iV = iR
	iW = iS
	iX = iT
b7:
	gt = iV
	gu = iW
	gv = iX
s:
	eS = aF
	ay = gt
	bT = gu
	aO = gv
	aP = cP
	bg = cQ
	ce = dw
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = m.G1
	if oj == 0 {
		goto b8
	}
	gy = eS
	gz = bT
	cT = aP
	cU = bg
	cV = ce
b9:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(k == 21) != 0 {
		goto ca
	}
	cf = gy
cb:
	op = m.G1
	if op != 0 {
		goto cc
	}
	eZ = base.B2i32(cf <= 0)
cd:
	oq = m.G1
	if oq == 0 {
		goto ce
	}
	dA = eZ
cf:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(k == 22) != 0 {
		goto cg
	}
	gA = aO
ch:
	ov = m.G1
	if ov == 0 {
		goto ci
	}
	gB = dA
	iZ = gA
cj:
	ow = m.G1
	if ow == 0 {
		goto ck
	}
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = cf
	e0 = ay
	cj = c
	e1 = gB
	br = iZ
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = cT
	cp = h
	bs = cU
	cq = i
	bt = cV
	cr = l
	cs = n
	ct = j
h:
	ox = m.G1
	if ox == 0 {
		goto cl
	}
	dB = cg
	dC = ch
	cu = ci
	i2 = cW
	e2 = bU
	gC = e0
	aK = cj
	dD = e1
	dE = br
	dF = ck
	dG = bV
	dH = cl
	cX = cm
	cY = cn
	dI = co
	dJ = cp
	dK = bs
	dL = cq
	dM = bt
	dN = cr
	dO = cs
	dP = ct
cm:
	oy = m.G1
	oz = m.G1
	if oz != 0 {
		goto cn
	}
	e3 = base.B2i32(uint32(aK) <= uint32(e2))
co:
	if e3 != 0 {
		goto cp
	}
	i3 = 1
cq:
	if i3 == 0 {
		gH = e3
		dQ = e2
		e6 = gC
		goto t
	}
	gD = e3
	aG = e2
	gE = gC
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = m.G1
	if oA|cX == 0 {
		goto cs
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(dF == 23) != 0 {
		goto ct
	}
	cZ = gE
cu:
	oG = m.G1
	if oG != 0 {
		goto cv
	}
	e4 = base.B2i32(cZ <= 0)
cw:
	oH = m.G1
	if oH == 0 {
		goto cx
	}
	e5 = e4
cy:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(dF == 24) != 0 {
		goto cz
	}
	gG = e5
cA:
	oM = m.G1
	if oM == 0 {
		goto cB
	}
	i5 = gG
cC:
	oN = m.G1
	if oN == 0 {
		goto cD
	}
	i6 = i5
	i7 = aG
cE:
	c0 = i6
	bW = i7
	c1 = cZ
i:
	oO = m.G1
	if oO == 0 {
		goto cF
	}
	i9 = c0
cG:
	gH = i9
	dQ = bW
	e6 = c1
t:
	oQ = m.G1
	if oQ == 0 {
		goto cH
	}
	bu = dB
	bv = dC
	aH = cu
	cv = gH
	aI = dQ
	ja = e6
	as = aK
	e7 = dD
	c2 = dE
	bw = dF
	aQ = dG
	bx = dH
	aR = cX
	aS = cY
	by = dI
	bz = dJ
	bA = dK
	bB = dL
	bC = dM
	bD = dN
	bE = dO
	bF = dP
cI:
	oR = m.G1
	if oR == 0 {
		goto cJ
	}
	gI = ja
cK:
	oS = m.G1
	if oS|aR == 0 {
		goto cL
	}
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(bw == 25) != 0 {
		goto cM
	}
	c3 = gI
cN:
	oX = m.G1
	if oX == 0 {
		goto cO
	}
	gK = c3
	e8 = e7
cP:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(bw == 26) != 0 {
		goto cQ
	}
	jd = c2
cR:
	dR = gK
	gL = e8
	bG = jd
cS:
	o3 = m.G1
	if o3 == 0 {
		goto cT
	}
	jf = dR
	jg = gL
	jh = bG
cU:
	o5 = m.G1
	if o5 != 0 {
		goto cV
	}
	ji = aI + 1
cW:
	gM = aI
	e9 = ji
	fa = jg
	fb = jh
cX:
	o6 = m.G1
	o7 = m.G1
	if o7 != 0 {
		goto cY
	}
	fc = base.B2i32(uint32(as) <= uint32(e9))
cZ:
	if fc != 0 {
		goto c0
	}
	jj = 1
c1:
	if jj == 0 {
		gR = fc
		gS = gM
		fg = e9
		goto u
	}
	gN = fc
	gO = gM
	aJ = e9
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = m.G1
	if o8|aR == 0 {
		goto c3
	}
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(bw == 27) != 0 {
		goto c4
	}
	c4 = gN
c5:
	pe = m.G1
	if pe != 0 {
		goto c6
	}
	fd = base.B2i32(c4 <= 0)
c7:
	pf = m.G1
	if pf == 0 {
		goto c8
	}
	fe = fd
c9:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(bw == 28) != 0 {
		goto da
	}
	gQ = fe
db:
	pk = m.G1
	if pk == 0 {
		goto dc
	}
	jl = gQ
dd:
	pl = m.G1
	if pl == 0 {
		goto de
	}
	jm = jl
	jn = aJ
df:
	ff = c4
	bX = jm
	bY = jn
j:
	pm = m.G1
	if pm == 0 {
		goto dg
	}
	jp = ff
dh:
	gR = jp
	gS = bX
	fg = bY
u:
	po = m.G1
	if po != 0 {
		goto di
	}
	jq = fg
dj:
	aT = bu
	aU = bv
	aV = aH
	aW = jq
	aX = gS
	aY = fg
	aZ = as
	a0 = fa
	a1 = fb
	a2 = bw
	aL = aQ
	a3 = bx
	a4 = aR
	a5 = aS
	a6 = by
	a7 = bz
	a8 = bA
	a9 = bB
	ba = bC
	bb = bD
	bc = bE
	bd = bF
c:
	pp = m.G1
	if pp != 0 {
		goto dk
	}
	jr = aL
dl:
	dS = aT
	dT = aU
	dU = aV
	c5 = aW
	dV = aX
	dW = aY
	dX = aZ
	dY = a1
	dZ = a2
	c6 = aL
	d0 = a3
	d1 = a4
	d2 = a5
	d3 = a6
	bH = a7
	d4 = a8
	cw = a9
	d5 = ba
	d6 = bb
	c7 = bc
	d7 = bd
	c8 = jr
k:
	pq = m.G1
	if pq == 0 {
		goto dm
	}
	jx = dV
	jy = dW
	jz = dY
	jA = c6
	jB = d3
	jC = bH
	jD = d4
dn:
	X = dS
	Y = dT
	Z = dU
	at = c5
	U = jx
	aa = jy
	V = dX
	ab = c8
	ac = jz
	ad = dZ
	ae = jA
	af = d0
	ag = d1
	ah = d2
	ai = jB
	aj = jC
	ak = jD
	al = cw
	am = d5
	an = d6
	ao = c7
	ap = d7
b:
	pt = m.G1
	if pt == 0 {
		goto do
	}
	jF = at
dp:
	jG = X
	gU = Y
	jH = Z
	jI = jF
	jJ = U
	jK = aa
	jL = V
	jM = ab
	jN = ac
	jO = ad
	jP = ae
	jQ = af
	jR = ag
	jS = ah
	jT = ai
	jU = aj
	jV = ak
	jW = al
	jX = am
	fj = an
	jY = ao
	jZ = ap
dq:
	pu = m.G1
	if pu == 0 {
		goto dr
	}
	j3 = jG
	j4 = gU
	j5 = jH
	j6 = jI
	j7 = jJ
	j8 = jK
	j9 = jL
	ka = jM
	kb = jN
	kc = jO
	kd = jP
	ke = jQ
	kf = jR
	kg = jS
	kh = jT
	ki = jU
	kj = jV
	kk = jW
	kl = jX
	km = fj
	kn = jY
	ko = jZ
ds:
	px = m.G1
	if px == 0 {
		goto dt
	}
	gW = j3
du:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(kc == 29) != 0 {
		goto dv
	}
dw:
	pB = m.G1
	if pB == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 84
	kt = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(W)))
	kv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ky = *(*int32)(unsafe.Add(a, uint32(W)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(W)+24))
	kA = *(*int32)(unsafe.Add(a, uint32(W)+28))
	kB = *(*int32)(unsafe.Add(a, uint32(W)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(W)+36))
	kD = *(*int32)(unsafe.Add(a, uint32(W)+40))
	kE = *(*int32)(unsafe.Add(a, uint32(W)+44))
	kF = *(*int32)(unsafe.Add(a, uint32(W)+48))
	kG = *(*int32)(unsafe.Add(a, uint32(W)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(W)+56))
	kI = *(*int32)(unsafe.Add(a, uint32(W)+60))
	kJ = *(*int32)(unsafe.Add(a, uint32(W)+64))
	kK = *(*int32)(unsafe.Add(a, uint32(W)+68))
	kL = *(*int32)(unsafe.Add(a, uint32(W)+72))
	kM = *(*int32)(unsafe.Add(a, uint32(W)+76))
	kN = *(*int32)(unsafe.Add(a, uint32(W)+80))
	kO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bZ = ku
	cx = kO
	bI = kv
	c9 = kw
	gX = kx
	gY = ky
	gZ = kz
	d8 = kA
	d9 = kB
	g0 = kC
	ea = kD
	g1 = kE
	eb = kF
	ec = kG
	ed = kH
	ee = kI
	fk = kJ
	ef = kK
	g2 = kL
	g3 = kM
	fl = kN
	goto A
a:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = Q
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+80)) = P
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 84
	m.StepsLeft = b
	return 0
B:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	eg = kV
	goto C
D:
	kX = m.G0
	fm = kX - 16
	m.G0 = fm
	g4 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	fn = base.I32_div_u_s(int32(uint32(cx)>>1), g4)
	da = fm
	eh = g4
	db = bZ + cx
	ei = base.B2i32(8183 < uint32(fn))
	cy = int32(uint32(fn+8) >> 3)
	dc = fm
	ej = fn
	goto E
F:
	if ei != 0 {
		ek = dc + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = 0
	g5 = (cy + 15) & 1073741808
	g6 = da - g5
	m.G0 = g6
	hk = da
	fy = g5
	fz = g6
	goto J
H:
	cz = 0
	k0 = m.G1
	if k0 == 2 {
		goto dy
	}
	fo = ek
	dd = cy
	fp = cz
	g8 = cz
	g9 = cz
	el = cz
	em = cz
dz:
	lc = m.G1
	if lc == 2 {
		goto dA
	}
	en = cz
dB:
	lj = m.G1
	if lj == 0 {
		goto dC
	}
	eo = g8
	ep = g9
dD:
	ll = m.G1
	if ll == 0 {
		goto dE
	}
	eq = fo
dF:
	ln = m.G1
	hb = 0
	if base.B2i32(ln == hb)|base.B2i32(en == hb) != 0 {
		goto dG
	}
dH:
	lp = m.G1
	if lp == 0 {
		goto dI
	}
	de = eq
dJ:
	lq = m.G1
	if lq == 0 {
		goto dK
	}
	er = eo
dL:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(en == 1) != 0 {
		goto dM
	}
	cA = er
dN:
	lu = m.G1
	if lu == 0 {
		goto dO
	}
	fq = el
	fr = em
dP:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(en == 2) != 0 {
		goto dQ
	}
	fs = de
dR:
	lz = m.G1
	if lz == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lJ = m.G1
	if lJ == 1 {
		u = bZ
		v = cx
		w = bI
		x = c9
		y = ek
		z = eh
		A = db
		B = d8
		C = d9
		D = ei
		E = ea
		F = cy
		G = eb
		H = ec
		I = ed
		J = ee
		K = fk
		L = ef
		N = dc
		O = ej
		P = fl
		Q = 0
		goto a
	}
	hj = hi
	goto I
dy:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 28
	k4 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	la = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	lb = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	fo = k5
	dd = lb
	fp = k6
	g8 = k7
	g9 = k8
	el = k9
	em = la
	goto dz
l:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fx
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ft
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b1)+24)) = fw
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 28
	hi = 0
	goto v
dA:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	en = li
	goto dB
dC:
	lk = m.G0
	ha = lk - 16
	m.G0 = ha
	eo = base.B2i32(0 <= dd)
	ep = ha
	goto dD
dE:
	if eo != 0 {
		de = fo
		goto dJ
	}
	lm = *(*int32)(unsafe.Add(a, _consts[50]))
	eq = lm
	goto dF
dG:
	hc = 0
	m.StepsLeft = b - 1
	Fn3962(m, eq, 16964780, hc)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		ft = eq
		fu = eo
		fv = el
		fw = em
		fx = hc
		goto l
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	hd = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = hd
	er = hd
	goto dL
dM:
	he = 0
	m.StepsLeft = b - 1
	ls = Fn4428(m, er, he, 32794, 1610612736, he, 16)
	a = m.M
	b = m.StepsLeft
	hf = 1
	lt = m.G1
	if lt == hf {
		ft = de
		fu = er
		fv = el
		fw = em
		fx = hf
		goto l
	}
	cA = ls
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	hg = cA + 12
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(lv)
	hh = cA + 4
	*(*int64)(unsafe.Add(a, uint32(hh))) = 0
	*(*int32)(unsafe.Add(a, uint32(de))) = cA
	fq = hg
	fr = hh
	goto dP
dQ:
	m.StepsLeft = b - 1
	lx = Fn4561(m, dd)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		ft = de
		fu = cA
		fv = fq
		fw = fr
		fx = 2
		goto l
	}
	fs = lx
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(cA+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(fp)
	m.G0 = ep + 16
	hi = fs
	goto v
K:
	if bI == 0 {
		goto dT
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bI+68)))
	hl = lL & 16777215
dU:
	es = base.B2i32(uint32(db) <= uint32(bZ))
	et = hl
	goto L
dT:
	hl = 0
	goto dU
M:
	if es != 0 {
		jG = bZ
		gU = cx
		jH = bI
		jI = c9
		jJ = es
		jK = eh
		jL = db
		jM = d8
		jN = d9
		jO = eg
		jP = fy
		jQ = ea
		jR = cy
		jS = eb
		jT = ec
		jU = ed
		jV = ee
		jW = fz
		jX = ef
		fj = dc
		jY = ej
		jZ = et
		goto dq
	}
	hm = 1
	hn = int32(uint32(c9) >> (uint(hm) % 32))
	fA = 0
	ho = hn
	hp = bZ
	hq = fA
	hr = hn & hm
	hs = fA
	ht = base.B2i32(2 < uint32(et))
	hu = bI + 20
	hv = fA
	goto N
P:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if 0 <= hw {
		goto dV
	}
	hx = -1
dW:
	bh = aM + 1
	bJ = hx
	goto W
dV:
	hx = hw
	goto dW
Q:
	m.StepsLeft = b - 1
	lP = Fn3578(m, aM, c, d)
	a = m.M
	b = m.StepsLeft
	hy = 1
	lQ = m.G1
	if lQ == hy {
		u = g
		v = o
		w = d
		x = fB
		y = aM
		z = fC
		A = c
		B = df
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = hy
		goto a
	}
	cB = lP
	goto R
S:
	lS = base.B2i32(cB <= 0)
	if cB <= 0 {
		f4 = cB
		f5 = aM
		f6 = lS
		f7 = df
		eO = R
		f8 = T
		f9 = t
		ga = q
		gb = r
		goto bS
	}
	lT = *(*int32)(unsafe.Add(a, uint32(e)))
	fD = cB + aM
	eu = lT
	goto T
U:
	m.StepsLeft = b - 1
	lV = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, aM, c, d)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		u = g
		v = o
		w = d
		x = fD
		y = aM
		z = eu
		A = c
		B = df
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 2
		goto a
	}
	hz = lV
	goto V
X:
	aA = df
	goto Y
Z:
	if aA == 0 {
		goto dX
	}
	if uint32(c) <= uint32(bh) {
		goto dY
	}
	hD = bh
	goto aa
dX:
	hA = base.B2i32(bJ != -1)
	if bJ != -1 {
		az = bh
		cD = aM
		ax = bJ
		hU = hA
		goto aQ
	}
	if R != 0 {
		goto dZ
	}
	hB = p
d0:
	X = g
	Y = o
	Z = d
	at = bh
	U = bh
	aa = bJ
	V = c
	ab = hA
	ac = R
	ad = k
	ae = T
	af = hB
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
dZ:
	hB = 0
	goto d0
dY:
	if R != 0 {
		goto d1
	}
	hC = p
d2:
	X = g
	Y = o
	Z = d
	at = bh
	U = bh
	aa = bJ
	V = c
	ab = aA
	ac = R
	ad = k
	ae = T
	af = hC
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
d1:
	hC = 0
	goto d2
ac:
	l4 = base.B2i32(uint32(c) <= uint32(aC))
	if uint32(c) <= uint32(aC) {
		bi = l4
		bj = aC
		bk = ev
		goto d
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	l5 = base.B2i32(0 <= fF)
	if 0 <= fF {
		goto d3
	}
	hE = -1
d4:
	b3 = hE
	hH = l5
	aw = aC + 1
	goto al
d3:
	hE = fF
	goto d4
ad:
	m.StepsLeft = b - 1
	l7 = Fn3578(m, aC, c, d)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		u = g
		v = o
		w = d
		x = fE
		y = aC
		z = ev
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 3
		goto a
	}
	b2 = l7
	goto ae
af:
	ma = base.B2i32(b2 <= 0)
	if b2 <= 0 {
		dn = ma
		do = aC
		dp = b2
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = mb
	goto ag
ah:
	m.StepsLeft = b - 1
	md = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, aC, c, d)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		u = g
		v = o
		w = d
		x = ew
		y = aC
		z = b2
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 4
		goto a
	}
	hF = md
	goto ai
aj:
	hG = aC
	goto ak
am:
	bK = hH
	goto an
ao:
	switch bK {
	case 0, 10:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		bi = b3
		bj = aw
		bk = bK
		goto d
	default:
	}
	hI = base.B2i32(b3 == 99)
	if b3 == 99 {
		fJ = hI
		aD = aw
		ez = bK
		goto aC
	}
	bi = hI
	bj = aw
	bk = bK
	goto d
aq:
	mj = base.B2i32(uint32(c) <= uint32(aw))
	if uint32(c) <= uint32(aw) {
		bi = mj
		bj = aw
		bk = bK
		goto d
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	mk = base.B2i32(0 <= fG)
	if 0 <= fG {
		goto d5
	}
	hJ = -1
d6:
	ey = hJ
	fH = mk
	fI = aw + 1
	goto az
d5:
	hJ = fG
	goto d6
ar:
	m.StepsLeft = b - 1
	mm = Fn3578(m, aw, c, d)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		u = g
		v = o
		w = d
		x = b3
		y = aw
		z = bK
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 5
		goto a
	}
	b4 = mm
	goto as
at:
	mp = base.B2i32(b4 <= 0)
	if b4 <= 0 {
		dn = mp
		do = aw
		dp = b4
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	ex = mq
	goto au
av:
	m.StepsLeft = b - 1
	ms = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, aw, c, d)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		u = g
		v = o
		w = d
		x = ex
		y = aw
		z = b4
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 6
		goto a
	}
	hK = ms
	goto aw
ax:
	hL = aw
	goto ay
aA:
	hM = base.B2i32(ey != 45)
	if ey != 45 {
		bi = hM
		bj = fI
		bk = fH
		goto d
	}
	hN = hM
	goto aB
aD:
	mx = base.B2i32(uint32(c) <= uint32(aD))
	if uint32(c) <= uint32(aD) {
		bi = mx
		bj = aD
		bk = ez
		goto d
	}
	fK = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	my = base.B2i32(0 <= fK)
	if 0 <= fK {
		goto d7
	}
	hO = -1
d8:
	eB = hO
	eC = my
	cC = aD + 1
	goto aM
d7:
	hO = fK
	goto d8
aE:
	m.StepsLeft = b - 1
	mA = Fn3578(m, aD, c, d)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		u = g
		v = o
		w = d
		x = fJ
		y = aD
		z = ez
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 7
		goto a
	}
	b5 = mA
	goto aF
aG:
	mD = base.B2i32(b5 <= 0)
	if b5 <= 0 {
		dn = mD
		do = aD
		dp = b5
		dq = aA
		cK = R
		dr = T
		ds = t
		dt = q
		du = r
		goto f
	}
	mE = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = mE
	goto aH
aI:
	m.StepsLeft = b - 1
	mG = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, aD, c, d)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		u = g
		v = o
		w = d
		x = eA
		y = aD
		z = b5
		A = c
		B = aA
		C = R
		D = T
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 8
		goto a
	}
	hP = mG
	goto aJ
aK:
	hQ = aD
	goto aL
aN:
	mK = base.B2i32(eB != 92)
	if eB != 92 {
		bi = mK
		bj = cC
		bk = eC
		goto d
	}
	hR = base.B2i32(uint32(cC) < uint32(c))
	if uint32(cC) < uint32(c) {
		fE = hR
		aC = cC
		ev = eC
		goto ab
	}
	hS = hR
	goto aO
aP:
	if R != 0 {
		goto d9
	}
	hT = p
ea:
	X = g
	Y = o
	Z = d
	at = bi
	U = bj
	aa = bk
	V = c
	ab = aA
	ac = R
	ad = k
	ae = T
	af = hT
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
d9:
	hT = 0
	goto ea
aR:
	hV = 0
	eD = base.B2i32(R == hV)
	if eD != hV {
		aB = ax - 35
		goto aS
	}
	if ax == 91 {
		goto eb
	}
	if ax != 93 {
		goto w
	}
	if p != 0 {
		goto w
	}
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = eD
	ac = R - 1
	ad = k
	ae = T
	af = 0
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
eb:
	hW = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = eD
	ac = R + hW
	ad = k
	ae = T
	af = hW
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
w:
	if p == 1 {
		goto ec
	}
	hX = 0
ed:
	mN = base.B2i32(ax == 94)
	if ax == 94 {
		goto ee
	}
	hY = 0
ef:
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = mN
	V = c
	ab = eD
	ac = R
	ad = k
	ae = T
	af = hY
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
ec:
	hX = 2
	goto ed
ee:
	hY = hX
	goto ef
aT:
	switch aB {
	case 0:
		goto eg
	case 1, 2, 3, 4:
		bo = az
		gc = cD
		cb = ax
		cL = aB
		gd = R
		dv = T
		cM = t
		cN = q
		cO = r
		goto q
	case 5:
		S = az
		fS = ax
		b6 = R
		s = T
		goto bd
	default:
	}
	mP = base.B2i32(ax != 91)
	if ax != 91 {
		bo = az
		gc = mP
		cb = ax
		cL = aB
		gd = R
		dv = T
		cM = t
		cN = q
		cO = r
		goto q
	}
	hZ = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = aB
	ac = hZ
	ad = k
	ae = T
	af = hZ
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
eg:
	fL = 0
	if T != fL {
		cE = fL
		goto aU
	}
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = aB
	ac = fL
	ad = k
	ae = 0
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
aW:
	h1 = base.B2i32(uint32(aE) < uint32(c))
	if h1 != 0 {
		fM = h1
		goto aX
	}
	X = g
	Y = cD - g
	Z = d
	at = aE
	U = aE
	aa = eE
	V = c
	ab = aB
	ac = cE
	ad = k
	ae = 1
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
aY:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	mS = base.B2i32(0 <= fN)
	if 0 <= fN {
		goto eh
	}
	h2 = -1
ei:
	dg = h2
	fP = mS
	cG = aE + 1
	goto o
eh:
	h2 = fN
	goto ei
aZ:
	m.StepsLeft = b - 1
	mU = Fn3578(m, aE, c, d)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		u = g
		v = o
		w = d
		x = aE
		y = cD
		z = eE
		A = c
		B = aB
		C = cE
		D = fM
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 9
		goto a
	}
	cF = mU
	goto a0
a1:
	eF = eE
	goto a2
a3:
	if eF != 0 {
		h3 = eF
		goto a7
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)))
	eG = mY
	goto a4
a5:
	m.StepsLeft = b - 1
	m0 = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, aE, c, d)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		u = g
		v = o
		w = d
		x = aE
		y = cD
		z = eG
		A = c
		B = aB
		C = cE
		D = cF
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 10
		goto a
	}
	fO = m0
	goto a6
a8:
	h4 = h3
	h5 = aE
	goto a9
ba:
	h6 = 1
	h7 = base.B2i32(dg != 10)
	if dg != 10 {
		aE = cG
		eE = h7
		h0 = h6
		goto aV
	}
	fQ = h7
	fR = h6
	goto bb
bc:
	X = g
	Y = o
	Z = d
	at = cG
	U = cG
	aa = fQ
	V = c
	ab = aB
	ac = cE
	ad = k
	ae = fR
	af = p
	ag = f
	ah = e
	ai = t
	aj = h
	ak = q
	al = i
	am = r
	an = l
	ao = n
	ap = j
	goto b
be:
	h8 = base.B2i32(uint32(c) <= uint32(S))
	if uint32(c) <= uint32(S) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = h8
		aY = fS
		aZ = c
		a0 = aB
		a1 = b6
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = t
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	eH = h8
	ar = base.B2i32(uint32(j) < 3)
	goto bf
bg:
	h9 = m7
	goto bh
bi:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 11) != 0 {
		goto ej
	}
	b7 = eH
ek:
	nb = m.G1
	if nb == 0 {
		goto el
	}
	b8 = aB
em:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(k == 12) != 0 {
		goto en
	}
	be = t
eo:
	nh = m.G1
	if nh == 0 {
		goto ep
	}
	fT = b7
	bL = b6
eq:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(k == 13) != 0 {
		goto er
	}
	cH = fT
es:
	nm = m.G1
	if nm == 0 {
		goto et
	}
	eI = cH
	di = b8
eu:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(k == 14) != 0 {
		goto ev
	}
	fU = bL
ew:
	ns = m.G1
	if ns == 0 {
		aN = eI
		ij = di
		bl = fU
		ik = be
		goto bm
	}
	ib = eI
	ic = di
	eJ = fU
	eK = be
	goto bj
ej:
	m.StepsLeft = b - 1
	m9 = Fn3578(m, S, c, d)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		u = g
		v = o
		w = d
		x = S
		y = eH
		z = ar
		A = c
		B = aB
		C = b6
		D = s
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 11
		goto a
	}
	b7 = m9
	goto ek
el:
	nc = base.B2i32(b7 <= 0)
	if b7 <= 0 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = b7
		aY = ar
		aZ = c
		a0 = nc
		a1 = b6
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = t
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = nd
	goto em
en:
	m.StepsLeft = b - 1
	nf = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, S, c, d)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		u = g
		v = o
		w = d
		x = S
		y = b7
		z = ar
		A = c
		B = b8
		C = b6
		D = s
		E = p
		F = f
		G = e
		H = t
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 12
		goto a
	}
	be = nf
	goto eo
ep:
	dh = S + b7
	ni = base.B2i32(uint32(c) <= uint32(dh))
	if uint32(c) <= uint32(dh) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ni
		aY = ar
		aZ = c
		a0 = b8
		a1 = dh
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	ia = base.B2i32(be != 63)
	if be != 63 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ia
		aY = ar
		aZ = c
		a0 = b8
		a1 = dh
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	fT = ia
	bL = dh
	goto eq
er:
	m.StepsLeft = b - 1
	nk = Fn3578(m, bL, c, d)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		u = g
		v = o
		w = d
		x = S
		y = fT
		z = ar
		A = c
		B = b8
		C = bL
		D = s
		E = p
		F = f
		G = e
		H = be
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 13
		goto a
	}
	cH = nk
	goto es
et:
	nn = base.B2i32(cH <= 0)
	if cH <= 0 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = cH
		aY = ar
		aZ = c
		a0 = nn
		a1 = bL
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = be
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	no = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = cH + bL
	di = no
	goto eu
ev:
	m.StepsLeft = b - 1
	nq = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, bL, c, d)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		u = g
		v = o
		w = d
		x = S
		y = eI
		z = ar
		A = c
		B = di
		C = bL
		D = s
		E = p
		F = f
		G = e
		H = be
		I = h
		J = q
		K = i
		L = r
		N = l
		O = n
		P = j
		Q = 14
		goto a
	}
	fU = nq
	goto ew
bk:
	dj = S + 1
	nu = base.B2i32(uint32(c) <= uint32(dj))
	if uint32(c) <= uint32(dj) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = dj
		aY = ar
		aZ = c
		a0 = nu
		a1 = eJ
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = eK
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	nv = base.B2i32(id != 63)
	if id != 63 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = dj
		aY = ar
		aZ = c
		a0 = nv
		a1 = eJ
		a2 = k
		aL = s
		a3 = p
		a4 = f
		a5 = e
		a6 = eK
		a7 = h
		a8 = q
		a9 = i
		ba = r
		bb = l
		bc = n
		bd = j
		goto c
	}
	fV = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	nw = base.B2i32(0 <= fV)
	if 0 <= fV {
		goto ex
	}
	ie = -1
ey:
	ig = S + 2
	ih = nw
	ii = ie
	goto bl
ex:
	ie = fV
	goto ey
bn:
	bM = 0
	bN = 1
	bm = bl - 35
	switch bm {
	case 0:
	default:
		cg = g
		ch = o
		ci = d
		cW = S
		bU = aN
		e0 = ar
		cj = c
		e1 = bm
		br = bl
		ck = k
		bV = s
		cl = p
		cm = f
		cn = e
		co = bN
		cp = h
		bs = s
		cq = i
		bt = bM
		cr = l
		cs = n
		ct = j
		goto h
	case 4:
		dB = g
		dC = o
		cu = d
		i2 = S
		e2 = aN
		gC = ar
		aK = c
		dD = bm
		dE = bl
		dF = k
		dG = s
		dH = p
		cX = f
		cY = e
		dI = bN
		dJ = h
		dK = s
		dL = i
		dM = bM
		dN = l
		dO = n
		dP = j
		goto cm
	case 10:
		bp = S
		aF = aN
		cc = ar
		gp = bm
		cd = bl
		bq = s
		cP = bN
		cQ = s
		dw = bM
		goto r
	case 25:
		bu = g
		bv = o
		aH = d
		cv = S
		aI = aN
		ja = ar
		as = c
		e7 = bm
		c2 = bl
		bw = k
		aQ = s
		bx = p
		aR = f
		aS = e
		by = bN
		bz = h
		bA = s
		bB = i
		bC = bM
		bD = l
		bE = n
		bF = j
		goto cI
	case 62, 65, 70, 74, 82:
		iE = S
		iF = aN
		iG = ar
		iH = bm
		iI = bl
		gn = s
		iJ = bN
		iK = s
		iL = bM
		goto bX
	case 85:
		gg = S
		gh = aN
		gi = ar
		gj = bm
		gk = bl
		gl = s
		iC = bN
		iD = s
		gm = bM
		goto bV
	}
	il = 0
	im = base.B2i32(uint32(c) <= uint32(aN))
	if uint32(c) <= uint32(aN) {
		X = g
		Y = o
		Z = d
		at = im
		U = aN
		aa = ar
		V = c
		ab = bm
		ac = il
		ad = k
		ae = s
		af = p
		ag = f
		ah = e
		ai = bN
		aj = h
		ak = s
		al = i
		am = bM
		an = l
		ao = n
		ap = j
		goto b
	}
	in = im
	bO = bm
	bP = il
	bQ = bN
	bR = s
	bS = bM
	goto bo
bq:
	io = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if 0 <= io {
		goto ez
	}
	ip = -1
eA:
	dk = ip
	av = bf + 1
	goto bx
ez:
	ip = io
	goto eA
br:
	m.StepsLeft = b - 1
	nA = Fn3578(m, bf, c, d)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		u = g
		v = o
		w = d
		x = fW
		y = bf
		z = fX
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 15
		goto a
	}
	cI = nA
	goto bs
bt:
	nD = base.B2i32(cI <= 0)
	if cI <= 0 {
		iv = cI
		f2 = bf
		iw = nD
		goto bM
	}
	nE = *(*int32)(unsafe.Add(a, uint32(e)))
	eL = nE
	fY = cI + bf
	goto bu
bv:
	m.StepsLeft = b - 1
	nG = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, bf, c, d)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		u = g
		v = o
		w = d
		x = eL
		y = bf
		z = fY
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 16
		goto a
	}
	iq = nG
	goto bw
by:
	cJ = bf
	goto bz
bA:
	if cJ == 0 {
		goto eB
	}
	is = base.B2i32(uint32(av) < uint32(c))
	if is == 0 {
		dm = is
		ca = av
		bn = av
		goto e
	}
	dl = base.B2i32(f == 0)
	goto bB
eB:
	ir = base.B2i32(dk == 41)
	if dk == 41 {
		f1 = ir
		iu = cJ
		goto bK
	}
	dm = ir
	ca = av
	bn = av
	goto e
bC:
	it = nK
	goto bD
bE:
	m.StepsLeft = b - 1
	nM = Fn3578(m, av, c, d)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		u = g
		v = o
		w = d
		x = dl
		y = cJ
		z = av
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 17
		goto a
	}
	b9 = nM
	goto bF
bG:
	nP = base.B2i32(b9 <= 0)
	if b9 <= 0 {
		eN = nP
		f0 = b9
		goto p
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(e)))
	eM = nQ
	goto bH
bI:
	m.StepsLeft = b - 1
	nS = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, av, c, d)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		u = g
		v = o
		w = d
		x = eM
		y = b9
		z = av
		A = c
		B = bO
		C = bP
		D = s
		E = p
		F = f
		G = e
		H = bQ
		I = h
		J = bR
		K = i
		L = bS
		N = l
		O = n
		P = j
		Q = 18
		goto a
	}
	fZ = nS
	goto bJ
bL:
	X = g
	Y = o
	Z = d
	at = f1
	U = av
	aa = av
	V = c
	ab = bO
	ac = bP
	ad = k
	ae = s
	af = p
	ag = f
	ah = e
	ai = bQ
	aj = h
	ak = bR
	al = i
	am = bS
	an = l
	ao = n
	ap = j
	goto b
bN:
	ix = f2
	goto bO
bP:
	iy = base.B2i32(uint32(bn) < uint32(c))
	if uint32(bn) < uint32(c) {
		fW = iy
		bf = bn
		fX = ca
		goto bp
	}
	f3 = iy
	goto bQ
bR:
	if cK != 0 {
		goto eC
	}
	iz = p
eD:
	X = g
	Y = o
	Z = d
	at = dn
	U = do + 1
	aa = dp
	V = c
	ab = dq
	ac = cK
	ad = k
	ae = dr
	af = iz
	ag = f
	ah = e
	ai = ds
	aj = h
	ak = dt
	al = i
	am = du
	an = l
	ao = n
	ap = j
	goto b
eC:
	iz = 0
	goto eD
bT:
	if eO != 0 {
		goto eE
	}
	iA = p
eF:
	X = g
	Y = o
	Z = d
	at = f4
	U = f5 + 1
	aa = f6
	V = c
	ab = f7
	ac = eO
	ad = k
	ae = f8
	af = iA
	ag = f
	ah = e
	ai = f9
	aj = h
	ak = ga
	al = i
	am = gb
	an = l
	ao = n
	ap = j
	goto b
eE:
	iA = 0
	goto eF
bU:
	ge = 0
	if cb != 41 {
		goto eG
	}
	if h == 0 {
		goto eH
	}
	iB = 1
	gf = h - iB
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(gf)>>3)))))
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = int32(uint32(n3)>>(uint(gf&7)%32)) & iB
	af = p
	ag = f
	ah = e
	ai = cM
	aj = gf
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
eG:
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = dv
	af = p
	ag = f
	ah = e
	ai = cM
	aj = h
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
eH:
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cb
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = dv
	af = p
	ag = f
	ah = e
	ai = cM
	aj = h
	ak = cN
	al = i
	am = cO
	an = l
	ao = n
	ap = j
	goto b
bW:
	bp = gg
	aF = gh
	cc = gi
	gp = gj
	cd = gk
	bq = gl
	cP = 0
	cQ = 1
	dw = gm
	goto r
bY:
	iM = 0
	iN = gn
	goto bZ
b0:
	gq = base.B2i32(uint32(aF) < uint32(c))
	if gq != 0 {
		eP = gq
		goto b1
	}
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = aF
	e0 = cc
	cj = c
	e1 = gq
	br = cd
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = cP
	cp = h
	bs = cQ
	cq = i
	bt = 1
	cr = l
	cs = n
	ct = j
	goto h
b2:
	iO = n7
	goto b3
b4:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(k == 19) != 0 {
		goto eI
	}
	eQ = cc
eJ:
	ob = m.G1
	if ob == 0 {
		goto eK
	}
	eR = eQ
	dx = eP
eL:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(k == 20) != 0 {
		goto eM
	}
	gr = cd
eN:
	og = m.G1
	if og == 0 {
		gt = eR
		gu = dx
		gv = gr
		goto s
	}
	iR = eR
	iS = dx
	iT = gr
	goto b5
eI:
	m.StepsLeft = b - 1
	n9 = Fn3578(m, aF, c, d)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = aF
		z = cc
		A = c
		B = eP
		C = cd
		D = bq
		E = p
		F = f
		G = e
		H = cP
		I = h
		J = cQ
		K = i
		L = dw
		N = l
		O = n
		P = j
		Q = 19
		goto a
	}
	eQ = n9
	goto eJ
eK:
	iP = 0
	iQ = base.B2i32(iP < eQ)
	if iQ != iP {
		oc = *(*int32)(unsafe.Add(a, uint32(e)))
		eR = aF + eQ
		dx = oc
		goto eL
	}
	gt = aF + 1
	gu = iQ
	gv = -1
	goto s
eM:
	m.StepsLeft = b - 1
	oe = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, aF, c, d)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = aF
		z = eR
		A = c
		B = dx
		C = cd
		D = bq
		E = p
		F = f
		G = e
		H = cP
		I = h
		J = cQ
		K = i
		L = dw
		N = l
		O = n
		P = j
		Q = 20
		goto a
	}
	gr = oe
	goto eN
b6:
	gs = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	oi = base.B2i32(0 <= gs)
	if 0 <= gs {
		goto eO
	}
	iU = -1
eP:
	iV = aF + 1
	iW = oi
	iX = iU
	goto b7
eO:
	iU = gs
	goto eP
b8:
	switch aO - 105 {
	case 0, 4:
		dy = bT
		cR = aP
		cS = bg
		dz = ce
		goto m
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto x
	case 15:
		goto eQ
	default:
	}
	if aO != 45 {
		goto x
	}
	dy = bT
	cR = 1
	cS = bg
	dz = ce
m:
	ok = base.B2i32(uint32(ay) < uint32(c))
	if uint32(ay) < uint32(c) {
		goto eR
	}
	eU = dy
	eV = cR
	eW = cS
	eX = 1
n:
	cg = g
	ch = o
	ci = d
	cW = bp
	bU = ay
	e0 = ay
	cj = c
	e1 = eU
	br = aO
	ck = k
	bV = bq
	cl = p
	cm = f
	cn = e
	co = eV
	cp = h
	bs = eW
	cq = i
	bt = eX
	cr = l
	cs = n
	ct = j
	goto h
eR:
	if f == 0 {
		goto eS
	}
	gy = ok
	gz = dy
	cT = cR
	cU = cS
	cV = dz
	goto b9
x:
	eT = 1
	if aP != 0 {
		eU = bT
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	gw = aO - 97
	gx = base.B2i32(20 < uint32(gw))
	if 20 < uint32(gw) {
		eU = gx
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	if int32(1)<<(uint(gw)%32)&1048585 == 0 {
		eU = gx
		eV = aP
		eW = bg
		eX = eT
		goto n
	}
	dy = gx
	cR = 0
	cS = bg
	dz = eT
	goto m
eQ:
	dy = bT
	cR = aP
	cS = base.B2i32(aP == 0)
	dz = ce
	goto m
eS:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	ol = base.B2i32(0 <= eY)
	if 0 <= eY {
		goto eT
	}
	iY = -1
eU:
	eS = eY
	ay = ay + 1
	bT = ol
	aO = iY
	aP = cR
	bg = cS
	ce = dz
	goto g
eT:
	iY = eY
	goto eU
ca:
	m.StepsLeft = b - 1
	on = Fn3578(m, ay, c, d)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = gy
		z = ay
		A = c
		B = gz
		C = aO
		D = bq
		E = p
		F = f
		G = e
		H = cT
		I = h
		J = cU
		K = i
		L = cV
		N = l
		O = n
		P = j
		Q = 21
		goto a
	}
	cf = on
	goto cb
cc:
	eZ = gz
	goto cd
ce:
	if eZ != 0 {
		gB = eZ
		iZ = aO
		goto cj
	}
	or = *(*int32)(unsafe.Add(a, uint32(e)))
	dA = or
	goto cf
cg:
	m.StepsLeft = b - 1
	ot = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, ay, c, d)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = cf
		z = ay
		A = c
		B = dA
		C = aO
		D = bq
		E = p
		F = f
		G = e
		H = cT
		I = h
		J = cU
		K = i
		L = cV
		N = l
		O = n
		P = j
		Q = 22
		goto a
	}
	gA = ot
	goto ch
ci:
	eS = cf
	ay = cf + ay
	bT = dA
	aO = gA
	aP = cT
	bg = cU
	ce = cV
	goto g
ck:
	eS = cf
	ay = ay + 1
	bT = gB
	aO = -1
	aP = cT
	bg = cU
	ce = cV
	goto g
cl:
	i0 = base.B2i32(br != 58)
	if i0 == 0 {
		goto eV
	}
	i1 = base.B2i32(bt&base.B2i32(br == 41) == 0)
	if bt&base.B2i32(br == 41) == 0 {
		dS = cg
		dT = ch
		dU = ci
		c5 = cW
		dV = bU
		dW = i1
		dX = cj
		dY = br
		dZ = ck
		c6 = bV
		d0 = cl
		d1 = cm
		d2 = cn
		d3 = co
		bH = cp
		d4 = bs
		cw = cq
		d5 = bt
		d6 = cr
		c7 = cs
		d7 = ct
		c8 = bV
		goto k
	}
	X = cg
	Y = ch
	Z = ci
	at = cW
	U = bU
	aa = i1
	V = cj
	ab = bV
	ac = 0
	ad = ck
	ae = bs
	af = cl
	ag = cm
	ah = cn
	ai = co
	aj = cp
	ak = bs
	al = cq
	am = bt
	an = cr
	ao = cs
	ap = ct
	goto b
eV:
	dS = cg
	dT = ch
	dU = ci
	c5 = bU
	dV = bU
	dW = i0
	dX = cj
	dY = br
	dZ = ck
	c6 = bV
	d0 = cl
	d1 = cm
	d2 = cn
	d3 = co
	bH = cp
	d4 = bs
	cw = cq
	d5 = bt
	d6 = cr
	c7 = cs
	d7 = ct
	c8 = bs
	goto k
cn:
	e3 = i2
	goto co
cp:
	i3 = oy
	goto cq
cs:
	oB = base.B2i32(uint32(aK) <= uint32(aG))
	if uint32(aK) <= uint32(aG) {
		c0 = -1
		bW = aG
		c1 = oB
		goto i
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	oC = base.B2i32(0 <= gF)
	if 0 <= gF {
		goto eW
	}
	i4 = -1
eX:
	c0 = i4
	bW = aG + 1
	c1 = oC
	goto i
eW:
	i4 = gF
	goto eX
ct:
	m.StepsLeft = b - 1
	oE = Fn3578(m, aG, aK, cu)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		u = dB
		v = dC
		w = cu
		x = gD
		y = aG
		z = gE
		A = aK
		B = dD
		C = dE
		D = dG
		E = dH
		F = cX
		G = cY
		H = dI
		I = dJ
		J = dK
		K = dL
		L = dM
		N = dN
		O = dO
		P = dP
		Q = 23
		goto a
	}
	cZ = oE
	goto cu
cv:
	e4 = gD
	goto cw
cx:
	if e4 != 0 {
		i5 = e4
		goto cC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cY)))
	e5 = oI
	goto cy
cz:
	m.StepsLeft = b - 1
	oK = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, aG, aK, cu)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		u = dB
		v = dC
		w = cu
		x = e5
		y = aG
		z = cZ
		A = aK
		B = dD
		C = dE
		D = dG
		E = dH
		F = cX
		G = cY
		H = dI
		I = dJ
		J = dK
		K = dL
		L = dM
		N = dN
		O = dO
		P = dP
		Q = 24
		goto a
	}
	gG = oK
	goto cA
cB:
	c0 = gG
	bW = aG + cZ
	c1 = cZ
	goto i
cD:
	i6 = -1
	i7 = aG + 1
	goto cE
cF:
	oP = base.B2i32(c0 == 39)
	if c0 == 39 {
		gH = oP
		dQ = bW
		e6 = c1
		goto t
	}
	i8 = base.B2i32(uint32(bW) < uint32(aK))
	if uint32(bW) < uint32(aK) {
		gD = i8
		aG = bW
		gE = c1
		goto cr
	}
	i9 = i8
	goto cG
cH:
	aT = dB
	aU = dC
	aV = cu
	aW = dQ
	aX = dQ
	aY = e6
	aZ = aK
	a0 = dD
	a1 = dE
	a2 = dF
	aL = dG
	a3 = dH
	a4 = cX
	a5 = cY
	a6 = dI
	a7 = dJ
	a8 = dK
	a9 = dL
	ba = dM
	bb = dN
	bc = dO
	bd = dP
	goto c
cJ:
	jb = base.B2i32(uint32(as) <= uint32(aI))
	if uint32(as) <= uint32(aI) {
		aT = bu
		aU = bv
		aV = aH
		aW = cv
		aX = aI
		aY = jb
		aZ = as
		a0 = e7
		a1 = c2
		a2 = bw
		aL = aQ
		a3 = bx
		a4 = aR
		a5 = aS
		a6 = by
		a7 = bz
		a8 = bA
		a9 = bB
		ba = bC
		bb = bD
		bc = bE
		bd = bF
		goto c
	}
	gI = jb
	goto cK
cL:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	oT = base.B2i32(0 <= gJ)
	if 0 <= gJ {
		goto eY
	}
	jc = -1
eZ:
	dR = aI + 1
	gL = oT
	bG = jc
	goto cS
eY:
	jc = gJ
	goto eZ
cM:
	m.StepsLeft = b - 1
	oV = Fn3578(m, aI, as, aH)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		u = bu
		v = bv
		w = aH
		x = cv
		y = aI
		z = gI
		A = as
		B = e7
		C = c2
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 25
		goto a
	}
	c3 = oV
	goto cN
cO:
	oY = base.B2i32(c3 <= 0)
	if c3 <= 0 {
		jf = c3
		jg = oY
		jh = c2
		goto cU
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	gK = aI + c3
	e8 = oZ
	goto cP
cQ:
	m.StepsLeft = b - 1
	o1 = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, aI, as, aH)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		u = bu
		v = bv
		w = aH
		x = cv
		y = aI
		z = gK
		A = as
		B = e8
		C = c2
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 26
		goto a
	}
	jd = o1
	goto cR
cT:
	o4 = base.B2i32(bG == 33)
	if bG == 33 {
		aT = bu
		aU = bv
		aV = aH
		aW = cv
		aX = o4
		aY = dR
		aZ = as
		a0 = gL
		a1 = bG
		a2 = bw
		aL = aQ
		a3 = bx
		a4 = aR
		a5 = aS
		a6 = by
		a7 = bz
		a8 = bA
		a9 = bB
		ba = bC
		bb = bD
		bc = bE
		bd = bF
		goto c
	}
	je = base.B2i32(bG == 61)
	if bG == 61 {
		dS = bu
		dT = bv
		dU = aH
		c5 = cv
		dV = je
		dW = dR
		dX = as
		dY = bG
		dZ = bw
		c6 = aQ
		d0 = bx
		d1 = aR
		d2 = aS
		d3 = by
		bH = bz
		d4 = bA
		cw = bB
		d5 = bC
		d6 = bD
		c7 = bE
		d7 = bF
		c8 = aQ
		goto k
	}
	gM = je
	e9 = dR
	fa = aQ
	fb = bG
	goto cX
cV:
	ji = jf
	goto cW
cY:
	fc = cv
	goto cZ
c0:
	jj = o6
	goto c1
c3:
	o9 = base.B2i32(uint32(as) <= uint32(aJ))
	if uint32(as) <= uint32(aJ) {
		ff = o9
		bX = -1
		bY = aJ
		goto j
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	pa = base.B2i32(0 <= gP)
	if 0 <= gP {
		goto e0
	}
	jk = -1
e1:
	ff = pa
	bX = jk
	bY = aJ + 1
	goto j
e0:
	jk = gP
	goto e1
c4:
	m.StepsLeft = b - 1
	pc = Fn3578(m, aJ, as, aH)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		u = bu
		v = bv
		w = aH
		x = gN
		y = gO
		z = aJ
		A = as
		B = fa
		C = fb
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 27
		goto a
	}
	c4 = pc
	goto c5
c6:
	fd = gO
	goto c7
c8:
	if fd != 0 {
		jl = fd
		goto dd
	}
	pg = *(*int32)(unsafe.Add(a, uint32(aS)))
	fe = pg
	goto c9
da:
	m.StepsLeft = b - 1
	pi = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, aJ, as, aH)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		u = bu
		v = bv
		w = aH
		x = c4
		y = fe
		z = aJ
		A = as
		B = fa
		C = fb
		D = aQ
		E = bx
		F = aR
		G = aS
		H = by
		I = bz
		J = bA
		K = bB
		L = bC
		N = bD
		O = bE
		P = bF
		Q = 28
		goto a
	}
	gQ = pi
	goto db
dc:
	ff = c4
	bX = gQ
	bY = c4 + aJ
	goto j
de:
	jm = -1
	jn = aJ + 1
	goto df
dg:
	pn = base.B2i32(bX == 62)
	if bX == 62 {
		gR = pn
		gS = bX
		fg = bY
		goto u
	}
	jo = base.B2i32(uint32(bY) < uint32(as))
	if uint32(bY) < uint32(as) {
		gN = jo
		gO = bX
		aJ = bY
		goto c2
	}
	jp = jo
	goto dh
di:
	jq = gR
	goto dj
dk:
	jr = a0
	goto dl
dm:
	if uint32(c7) < uint32(bH) {
		j3 = dS
		j4 = dT
		j5 = dU
		j6 = c5
		j7 = dV
		j8 = dW
		j9 = dX
		ka = c8
		kb = dY
		kc = dZ
		kd = c6
		ke = d0
		kf = d1
		kg = d2
		kh = d3
		ki = bH
		kj = d4
		kk = cw
		kl = d5
		km = d6
		kn = c7
		ko = d7
		goto ds
	}
	fh = 0
	js = int32(uint32(bH) >> 3)
	fi = bH & 7
	jt = base.B2i32(fi == fh)
	if jt == fh {
		goto e2
	}
	gT = fh
	jw = jt
e3:
	ps = int32(int64(c6<<(uint(fi)%32)) | int64(gT))
	*(*uint8)(unsafe.Add(a, uint32(cw+js))) = uint8(ps)
	jx = c5
	jy = gT
	jz = fh
	jA = c8
	jB = fi
	jC = bH + 1
	jD = jw
	goto dn
e2:
	ju = -1
	jv = int32(int64(ju<<(uint(fi)%32)) ^ int64(ju))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(js+cw))))
	gT = jv & pr
	jw = jv
	goto e3
do:
	jE = base.B2i32(uint32(U) < uint32(V))
	if uint32(U) < uint32(V) {
		g = X
		o = Y
		d = Z
		fB = jE
		aM = U
		fC = aa
		c = V
		df = ab
		R = ac
		k = ad
		T = ae
		p = af
		f = ag
		e = ah
		t = ai
		h = aj
		q = ak
		i = al
		r = am
		l = an
		n = ao
		j = ap
		goto O
	}
	jF = jE
	goto dp
dr:
	gV = fj + 12
	pv = *(*int32)(unsafe.Add(a, uint32(gV)))
	if pv == 0 {
		goto y
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(gV)))
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(gV))) = j1
	if j0 == j1 {
		goto y
	}
	j2 = j0 + 4
	pw = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, pw)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = fj + 16
	m.StepsLeft = b
	return gU
dt:
	py = *(*int32)(unsafe.Add(a, _consts[53]))
	gW = py
	goto du
dv:
	m.StepsLeft = b - 1
	Fn3962(m, gW, 16808654, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		u = gW
		v = j4
		w = j5
		x = j6
		y = j7
		z = j8
		A = j9
		B = ka
		C = kb
		D = kd
		E = ke
		F = kf
		G = kg
		H = kh
		I = ki
		J = kj
		K = kk
		L = kl
		N = km
		O = kn
		P = ko
		Q = 29
		goto a
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8390(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hi, qz, g, qA, bm, hj, aU, qB, am, qC, qD, qE, bn, qF, h, d4 int32
	var qG, qH, bo, hk, d5, an, f, hl, bp, cC, qI, d6, hm, d7, bq, w int32
	var br, aV, hn, d8, bs, ao, ho, hp, bt, hq, hr, hs, bu, ht, hu, d9 int32
	var H, cD, aW, cE, i, hv, hw, ea, eb, ec, ed, ee, ef, hx, hy, eg int32
	var hz, hA, hB, eh, ei, ej, ek, hC, bv, hD, hE, ap, Z, hF, cF, hG int32
	var qJ, hH, hI, el, cG, hJ, qK, hK, hL, cH, qL, em, hM, en, qM, cI int32
	var eo, bw, ep, eq, hN, qN, hO, hP, er, bx, es, hQ, hR, qO, hS, et int32
	var qP, eu, cJ, hT, ev, qQ, hU, hV, hW, hX, by, bz, aX, hY, aY, hZ int32
	var qR, qS, h0, qT, aa, aZ, S, aq, cK, cL, ew, ex, bA, h1, h2, ey int32
	var qU, h3, a0, h4, h5, h6, ar, qV, bB, h7, ez, eA, h8, h9, ia, ib int32
	var eB, eC, bC, cM, bD, eD, bE, ic, eE, id, eF, as, I, bF, ie, T int32
	var bG, ig, ih, bH, cN, ii, ij, ik, a1, il, im, in, eG, qW, io, a2 int32
	var ip, iq, ir, at, qX, bI, is, eH, eI, it, iu, iv, iw, eJ, eK, bJ int32
	var cO, bK, eL, bL, ix, eM, iy, eN, au, J, bM, iz, U, bN, iA, iB int32
	var bO, cP, iC, iD, iE, cQ, iF, n, q, eO, av, iG, iH, eP, qY, iI int32
	var a3, iJ, iK, iL, aw, qZ, bP, iM, eQ, eR, iN, iO, iP, iQ, eS, eT int32
	var bQ, cR, bR, eU, bS, iR, eV, iS, eW, ax, K, bT, iT, V, bU, iU int32
	var iV, bV, cS, iW, iX, iY, cT, r, iZ, i0, i1, i2, cU, eX, i3, i4 int32
	var q0, bW, q1, eY, a4, q2, eZ, a5, q3, e0, a6, q4, e1, e2, i5, i6 int32
	var i7, i8, bX, e3, e4, bY, bZ, b0, e5, cV, q5, i9, e6, cW, e7, ja int32
	var jb, jc, jd, je, jf, cX, ab, jg, e8, e9, jh, fa, ji, jj, jk, jl int32
	var jm, fb, fc, jn, jo, jp, fd, jq, jr, fe, cY, o, ff, cZ, q6, js int32
	var fg, c0, fh, jt, ju, jv, jw, jx, jy, c1, ac, jz, fi, fj, jA, fk int32
	var jB, jC, jD, jE, jF, fl, fm, jG, jH, jI, fn, jJ, jK, fo, c2, c int32
	var jL, fp, jM, jN, c3, jO, jP, jQ, fq, jR, a7, fr, jS, jT, jU, ay int32
	var jV, jW, jX, jY, jZ, j0, j1, c4, j2, j3, q7, j4, q8, fs, b1, j5 int32
	var j6, q9, ft, c5, a8, j7, j8, a9, fu, j9, ka, kb, az, kc, kd, ke int32
	var kf, kg, kh, ki, c6, kj, kk, ra, kl, rb, fv, b2, km, kn, rc, fw int32
	var c7, c8, j, p, x, aA, ko, ba, fx, kp, kq, kr, aB, ks, kt, ku int32
	var kv, kw, kx, ky, c9, kz, kA, rd, kB, re, fy, b3, kC, kD, rf, fz int32
	var da, W, kE, fA, kF, db, kG, kH, kI, kJ, kK, kL, fB, b4, l, kM int32
	var kN, kO, kP, L, kQ, b5, kR, fC, kS, fD, fE, rg, kT, dc, dd, fF int32
	var kU, kV, rh, ri, kW, fG, fH, rj, kX, kY, b6, b7, b8, kZ, k0, k1 int32
	var fI, fJ, k2, k3, de, fK, k4, k5, k6, k7, rk, k8, fL, fM, rl, k9 int32
	var la, fN, b9, lb, rm, rn, df, lc, bb, fO, ld, le, lf, aC, lg, lh int32
	var li, lj, lk, ll, lm, dg, ln, lo, ro, lp, rp, fP, ca, lq, lr, rq int32
	var fQ, dh, di, fR, dj, rr, ls, fS, dk, fT, lt, lu, lv, lw, lx, ly int32
	var dl, ad, lz, fU, fV, lA, fW, lB, lC, lD, lE, lF, fX, fY, lG, lH int32
	var lI, fZ, lJ, lK, f0, dm, ae, lL, f1, s, rs, f2, lM, dn, f3, rt int32
	var lN, f4, lO, lP, lQ, lR, lS, lT, do, aD, lU, f5, f6, lV, lW, lX int32
	var f7, lY, lZ, dp, l6, l7, l8, e, d, k, y, f8, l9, ma, mb, mc int32
	var N, md, cb, me, f9, mf, ga, gb, ru, mg, dq, dr, gc, mh, mi, rv int32
	var rw, mj, gd, ge, rx, mk, ml, cc, cd, ce, mm, mn, mo, gf, gg, mp int32
	var mq, ds, gh, mr, ms, mt, mu, ry, mv, gi, gj, rz, mw, mx, gk, X int32
	var my, mz, rA, mA, mB, mC, mD, gl, mE, gm, mF, mG, mH, cf, cg, rB int32
	var rC, mI, mJ, mK, mL, gn, mM, gp, mN, mO, mP, aE, t, rD, mQ, rE int32
	var rF, dt, gq, rG, mR, gr, mS, mT, mU, mV, mW, mX, du, aF, mY, gs int32
	var gt, mZ, m0, m1, gu, m2, m3, u, m4, gv, m5, m6, dv, m7, m8, m9 int32
	var rH, na, nb, bc, gw, nc, nd, ne, aG, nf, ng, nh, ni, nj, nk, nl int32
	var dw, nm, nn, rI, no, rJ, gx, ch, np, nq, rK, gy, dx, aH, nr, bd int32
	var gz, ns, nt, nu, aI, nv, nw, nx, ny, nz, nA, nB, dy, nC, nD, rL int32
	var nE, rM, gA, ci, nF, nG, rN, gB, dz, cj, nH, be, gC, nI, nJ, nK int32
	var aJ, nL, nM, nN, nO, nP, nQ, nR, dA, nS, nT, rO, nU, rP, gD, ck int32
	var nV, nW, rQ, gE, dB, cl, nX, bf, gF, nY, nZ, n0, aK, n1, n2, n3 int32
	var n4, n5, n6, n7, dC, n8, n9, rR, oa, rS, gG, cm, ob, oc, rT, gH int32
	var dD, dE, od, oe, bg, af, bh, cn, of, dF, gI, rU, og, gJ, oh, oi int32
	var oj, ok, ol, om, dG, aL, on, gK, gL, oo, op, oq, gM, or, os, z int32
	var ot, gN, ou, ov, dH, ow, ox, oy, gO, oz, rV, aM, aN, gP, rW, co int32
	var cp, cq, dI, dJ, gQ, gR, rX, oA, oB, rY, oC, oD, bi, bj, bk, ag int32
	var ah, ai, aj, Y, ak, aO, dK, dL, cr, dM, cs, dN, oE, dO, dP, dQ int32
	var dR, rZ, oF, aP, aQ, aR, A, O, P, Q, B, R, v, C, D, oG int32
	var E, F int32
	var ct, r0, al, oH, cu, oI, oJ, r1, oK, r2, dS, oL, r3, oM, r4, oN int64
	var gS, oO, oP, r5, oQ, oR, gT, cv, oS, oT, r6, oU, r7, dT, oV, r8 int64
	var oW, r9, oX, gU, oY, oZ, sa, o0, o1, gV, cw, o2, o3, sb, o4, sc int64
	var dU, o5, sd, o6, se, o7, gW, o8, o9, sf, pa, pb, gX, pc, pd, pe int64
	var sg, sh, pf, pg, ph, pi, si, sj, pj, cx, pk, pl, sk, pm, sl, dV int64
	var pn, sm, po, sn, pp, gY, pq, pr, so, ps, pt, gZ, pu, pv, pw, sp int64
	var sq, px, py, pz, pA, sr, ss, pB, cy, pC, pD, st, pE, su, dW, pF int64
	var sv, pG, sw, pH, g0, pI, pJ, sx, pK, pL, g1, cz, pM, pN, sy, pO int64
	var sz, dX, pP, sA, pQ, sB, pR, g2, pS, pT, sC, pU, pV, g3, cA, pW int64
	var pX, sD, pY, sE, dY, pZ, sF, p0, sG, p1, g4, p2, p3, sH, p4, p5 int64
	var g5, cB, p6, p7, sI, p8, sJ, dZ, p9, sK, qa, sL, qb, g6, qc, qd int64
	var sM, qe, qf, g7 int64
	var qg, G, d0, sN, qh, qi, g8, sO, g9, qj, sP, qk, ha, sQ, hb, bl float64
	var aS, d1, ql, qm, qn, qo, hc, hd, qp, qq, qr, qs, qt, d2, qu, qv float64
	var he, d3, aT, hf, qw, qx, hg, hh, qy float64
	_, _, _, _, _, _, _, _, _, _ = qA, qI, qV, qX, qZ, q1, q2, q3, q4, rD
	hi = 0
	qz = m.G0
	g = qz - 16
	m.G0 = g
	ct = base.I64_reinterpret_f64(l0)
	r0 = int64(uint64(ct) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(r0)
	qg = base.F64_abs(l0)
	qA = base.B2i32(ct < 0)
	if ct < 0 {
		goto a4
	}
	al = ct
a5:
	bm = base.I32_wrap_i64(int64(uint64(al) >> 32))
	hj = 2146435072
	if bm&hj == hj {
		goto a6
	}
	if ct < 0 {
		goto a7
	}
	G = l0
a8:
	if base.F64_eq(G, float64(0)) != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	h = Fn8384(m, G, g+8, g+12)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		cs = g
		goto g
	}
	d4 = int32(uint32(bm)>>20) & 2047
	if d4 != 0 {
		goto ba
	}
	qG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	qH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = qG + qH
	if 33 <= bo+1074 {
		goto bb
	}
	hk = base.I32_wrap_i64(al) << (uint(-1042-bo) % 32)
bc:
	oH = base.I64_reinterpret_f64(base.F64_convert_i32_u(hk)) - 139611588448485376
	d5 = bo - 1
bd:
	d0 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(d5), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(oH), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	an = base.I32_trunc_sat_f64_s(d0) - base.F64_ne(d0, base.F64_trunc(d0))&base.F64_lt(d0, float64(0))
	if 22 < uint32(an) {
		f = an
		goto J
	}
	sN = *(*float64)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[54])))
	if base.F64_lt(G, sN) == 0 {
		f = an
		goto J
	}
	f = an - 1
J:
	hl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = hl + (d5 ^ -1)
	cC = 0
	qI = base.B2i32(cC <= bp)
	if cC <= bp {
		goto be
	}
	d6 = cC
bf:
	hm = 0
	if cC <= bp {
		goto bg
	}
	d7 = hm - bp
bh:
	if 0 <= f {
		goto bi
	}
	bq = d6
	w = d7 - f
	br = hi
	aV = 0 - f
bj:
	hn = -1
	d8 = 1
	if uint32(l1) <= 9 {
		goto bk
	}
	bs = 0
bl:
	if uint32(bs) < 6 {
		goto bm
	}
	ao = bs - 4
bn:
	switch ao - 2 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		ho = d8
		goto K
	case 3:
		hq = d8
		goto L
	default:
		d9 = 18
		H = hn
		cD = d8
		aW = hn
		cE = hi
	}
M:
	m.StepsLeft = b - 1
	i = Fn9833(m, d9+1)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto bq
	}
	if 5 < uint32(bs) {
		goto h
	}
	if 14 < uint32(H) {
		goto h
	}
	if 0 < f {
		goto br
	}
	eg = 2
	if f == 0 {
		goto bs
	}
	hz = 0
	hA = hz - f
	sP = *(*float64)(unsafe.Add(a, uint32(hA&15<<3)+uint32(_consts[54])))
	qk = base.F64_mul(G, sP)
	hB = hA >> 4
	if hB == hz {
		bv = eg
		bl = qk
		goto s
	}
	eh = hB
	ei = 18081984
	ej = eg
	ha = qk
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh&1 != 0 {
		goto bu
	}
	ek = ej
	hb = ha
bv:
	hC = eh >> 1
	if hC != 0 {
		eh = hC
		ei = ei + 8
		ej = ek
		ha = hb
		goto bt
	}
	bv = ek
	bl = hb
s:
	if H <= 0 {
		goto t
	}
	if uint32(an) < 23 {
		goto t
	}
	if base.F64_lt(bl, float64(1)) == 0 {
		goto t
	}
	if aW <= 0 {
		goto h
	}
	hD = 1
	hE = bv + hD
	ap = aW
	aS = base.F64_mul(bl, float64(10))
	Z = f - hD
bw:
	d1 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(hE), aS), float64(7))) - 234187180623265792)
	if ap == 0 {
		goto bx
	}
	cF = i + 1
	qm = *(*float64)(unsafe.Add(a, uint32(ap<<3)+uint32(_consts[55])))
	if cD != 0 {
		goto by
	}
	cH = base.I32_trunc_sat_f64_s(aS)
	qL = cH + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qL)
	qt = base.F64_mul(qm, d1)
	d2 = base.F64_sub(aS, base.F64_convert_i32_s(cH))
	if base.F64_eq(d2, float64(0)) != 0 {
		bw = cF
		ep = cH
		d3 = d2
		goto N
	}
	if ap == 1 {
		bw = cF
		ep = cH
		d3 = d2
		goto N
	}
	em = 1
	hM = ap
	qu = d2
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qv = base.F64_mul(qu, float64(10))
	en = base.I32_trunc_sat_f64_s(qv)
	qM = en + 48
	*(*uint8)(unsafe.Add(a, uint32(em+i))) = uint8(qM)
	cI = em + 1
	he = base.F64_sub(qv, base.F64_convert_i32_s(en))
	if base.F64_ne(he, float64(0)) != 0 {
		goto bA
	}
	eo = cI
bB:
	if cI != eo {
		em = cI
		hM = eo
		qu = he
		goto bz
	}
	bw = cI + i
	ep = en
	d3 = he
N:
	if base.F64_gt(d3, base.F64_add(qt, float64(0.5))) != 0 {
		bz = bw
		aX = Z
		goto i
	}
	if base.F64_lt(d3, base.F64_sub(float64(0.5), qt)) == 0 {
		goto bC
	}
	eq = bw + 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = eq - 1
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(eq-2))))
	if qN == 48 {
		eq = hN
		goto bD
	}
	v = hN
	C = h
	D = Z
a:
	m.StepsLeft = b - 1
	Fn9834(m, C)
	a = m.M
	b = m.StepsLeft
	oG = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(oG)
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + 1
	if l5 == oG {
		E = i
		F = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	E = i
	F = g
b:
	m.G0 = F + 16
	m.StepsLeft = b
	return E
c:
	if P != 0 {
		goto bE
	}
bF:
	if A == 0 {
		v = O
		C = Q
		D = R
		goto a
	}
	if B == 0 {
		goto O
	}
	if A == B {
		goto O
	}
	m.StepsLeft = b - 1
	Fn9834(m, B)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	Fn9834(m, A)
	a = m.M
	b = m.StepsLeft
	v = O
	C = Q
	D = R
	goto a
d:
	A = aP
	O = i
	P = aQ
	Q = aR
	B = 0
	R = cE ^ -1
	goto c
k:
	rZ = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(rZ)
	oF = 1
	A = dO
	O = i + oF
	P = dP
	Q = dQ
	B = 0
	R = dR + oF
	goto c
bG:
	dN = 0
	if H < dN {
		goto bH
	}
	oE = 0
	if base.F64_le(G, base.F64_mul(aT, float64(5))) != 0 {
		aP = dN
		aQ = oE
		aR = h
		goto d
	}
	dO = dN
	dP = oE
	dQ = h
	dR = f
	goto k
g:
	E = 0
	F = cs
	goto b
a4:
	al = base.I64_reinterpret_f64(qg)
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	if base.I32_wrap_i64(al) != 0 {
		goto P
	}
	if bm&1048575 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	aU = Fn9833(m, 9)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		cs = g
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+1)) = 34186468354778734
	qB = 73
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(qB)
	if l5 == 0 {
		E = aU
		F = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aU + 8
	E = aU
	F = g
	goto b
P:
	m.StepsLeft = b - 1
	am = Fn9833(m, 4)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		cs = g
		goto g
	}
	qC = 78
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(qC)
	qD = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(am)+1)) = uint16(qD)
	qE = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(am)+3)) = uint8(qE)
	if l5 == 0 {
		E = am
		F = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = am + 3
	E = am
	F = g
	goto b
a7:
	G = qg
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	bn = Fn9833(m, 2)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		cs = g
		goto g
	}
	qF = 48
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(qF)
	if l5 == 0 {
		E = bn
		F = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bn + 1
	E = bn
	F = g
	goto b
ba:
	oH = al&4503599627370495 | 4607182418800017408
	d5 = d4 - 1023
	goto bd
bb:
	hk = int32(int64(bm<<(uint(-1010-bo)%32)) | int64(int32(uint32(base.I32_wrap_i64(al))>>(uint(bo+1042)%32))))
	goto bc
be:
	d6 = bp
	goto bf
bg:
	d7 = hm
	goto bh
bi:
	bq = d6 + f
	w = d7
	br = f
	aV = 0
	goto bj
L:
	hr = 0
	hs = f + 1
	bu = l2 + hs
	if base.B2i32(hs < hr) != base.B2i32(bu < l2) {
		goto bI
	}
	ht = 1
	if bu <= ht {
		goto bJ
	}
	hu = bu
bK:
	d9 = hu
	H = bu
	cD = hq
	aW = bu - 1
	cE = l2
	goto M
bp:
	hq = 0
	goto L
K:
	hp = 1
	if l2 <= hp {
		goto bL
	}
	bt = l2
bM:
	d9 = bt
	H = bt
	cD = ho
	aW = bt
	cE = bt
	goto M
bo:
	ho = 0
	goto K
bk:
	bs = l1
	goto bl
bm:
	ao = bs
	goto bn
bL:
	bt = hp
	goto bM
bI:
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
	E = hr
	F = g
	goto b
bJ:
	hu = ht
	goto bK
bq:
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
	E = 0
	F = g
	goto b
l:
	if cr != 0 {
		goto bN
	}
bO:
	m.StepsLeft = b - 1
	Fn9834(m, i)
	a = m.M
	b = m.StepsLeft
	cs = dM
	goto g
m:
	if w <= 0 {
		ew = aZ
		ex = S
		bA = w
		goto Q
	}
	if S <= 0 {
		ew = aZ
		ex = S
		bA = w
		goto Q
	}
	if uint32(w) < uint32(S) {
		goto bP
	}
	cL = S
bQ:
	ew = aZ - cL
	ex = S - cL
	bA = w - cL
Q:
	if aV <= 0 {
		n = aa
		q = h
		goto u
	}
	if aq == 0 {
		goto bR
	}
	im = 0
	in = aV & 3
	if in != 0 {
		goto bS
	}
	a2 = h
bT:
	ip = int32(uint32(aV) >> 2)
	if ip == 0 {
		goto bU
	}
	iq = *(*int32)(unsafe.Add(a, _consts[58]))
	if iq != 0 {
		goto bV
	}
	ir = *(*int32)(unsafe.Add(a, _consts[58]))
	if ir != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	at = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto bX
	}
	if a2 != 0 {
		iD = a2
		goto R
	}
v:
	iE = 0
bY:
	cQ = iE
S:
	if cQ != 0 {
		n = aa
		q = cQ
		goto u
	}
	iF = 0
	Y = aa
	ak = iF
	aO = iF
n:
	if Y == 0 {
		cr = ak
		dM = g
		goto l
	}
	if aO == 0 {
		dK = Y
		dL = ak
		goto w
	}
	if Y == aO {
		dK = Y
		dL = ak
		goto w
	}
	m.StepsLeft = b - 1
	Fn9834(m, aO)
	a = m.M
	b = m.StepsLeft
	dK = Y
	dL = ak
w:
	m.StepsLeft = b - 1
	Fn9834(m, dK)
	a = m.M
	b = m.StepsLeft
	cr = dL
	dM = g
	goto l
i:
	hY = 1
	aY = bz - hY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if hZ != 57 {
		goto b0
	}
	if aY != i {
		aY = aY - 1
		goto bZ
	}
	qR = 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qR)
	qS = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qS)
	v = i + hY
	C = h
	D = aX + 1
	goto a
T:
	aT = *(*float64)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[54])))
	hS = 0
	if base.B2i32(cE < hS)&base.B2i32(H <= hS) != 0 {
		goto bG
	}
	et = base.I32_trunc_sat_f64_s(base.F64_div(G, aT))
	qP = et + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qP)
	eu = i + 1
	hf = base.F64_sub(G, base.F64_mul(base.F64_convert_i32_s(et), aT))
	if base.F64_eq(hf, float64(0)) != 0 {
		v = eu
		C = h
		D = f
		goto a
	}
	if H != 1 {
		goto b1
	}
	hh = hf
	hX = et
	by = eu
b2:
	qy = base.F64_add(hh, hh)
	if base.F64_lt(aT, qy) != 0 {
		goto b3
	}
	if base.F64_ne(qy, aT) != 0 {
		v = by
		C = h
		D = f
		goto a
	}
	if hX&1 == 0 {
		v = by
		C = h
		D = f
		goto a
	}
	bz = by
	aX = f
	goto i
b4:
	hR = 0
	if 14 < f {
		goto b5
	}
	qO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qO < 0 {
		aa = hR
		aZ = w
		S = bq
		aq = er
		cK = 1
		goto m
	}
	goto T
b6:
	m.StepsLeft = b - 1
	bx = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		cr = h
		dM = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bx+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(bx+4))) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(bx+12))) = 4294967296
	if d4 != 0 {
		goto b7
	}
	es = hO + 1075
b8:
	hQ = 0
	aa = bx
	aZ = es + w
	S = es + bq
	aq = hQ
	cK = hQ
	goto m
bC:
	er = 1
	if ep&er == 0 {
		goto b4
	}
	bz = bw
	aX = Z
	goto i
h:
	hO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(f <= 14)&base.B2i32(0 <= hO) != 0 {
		goto T
	}
	if cD != 0 {
		goto b6
	}
	hP = 0
	aa = hP
	aZ = w
	S = bq
	aq = 1
	cK = hP
	goto m
br:
	hv = int32(uint32(f) >> 4)
	hw = 3
	if f&256 == 0 {
		goto b9
	}
	ea = hv & 15
	eb = hw
	qh = base.F64_div(G, float64(1e+256))
ca:
	qi = *(*float64)(unsafe.Add(a, uint32(f&15<<(uint(hw)%32))+uint32(_consts[54])))
	if ea != 0 {
		goto cb
	}
	hy = eb
	qj = qi
cc:
	bv = hy
	bl = base.F64_div(qh, qj)
	goto s
b9:
	ea = hv
	eb = 2
	qh = G
	goto ca
cb:
	ec = ea
	ed = 18081984
	ee = eb
	g8 = qi
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec&1 != 0 {
		goto ce
	}
	ef = ee
	g9 = g8
cf:
	hx = int32(uint32(ec) >> 1)
	if hx != 0 {
		ec = hx
		ed = ed + 8
		ee = ef
		g8 = g9
		goto cd
	}
	hy = ef
	qj = g9
	goto cc
ce:
	sO = *(*float64)(unsafe.Add(a, uint32(ed)))
	ef = ee + 1
	g9 = base.F64_mul(g8, sO)
	goto cf
bs:
	bv = eg
	bl = G
	goto s
bu:
	sQ = *(*float64)(unsafe.Add(a, uint32(ei)))
	ek = ej + 1
	hb = base.F64_mul(ha, sQ)
	goto bv
t:
	hE = bv
	ap = H
	aS = bl
	Z = f
	goto bw
bx:
	hF = 0
	ql = base.F64_add(aS, float64(-5))
	if base.F64_lt(d1, ql) != 0 {
		goto cg
	}
	if base.F64_lt(ql, base.F64_neg(d1)) == 0 {
		goto h
	}
	aP = hF
	aQ = 0
	aR = h
	goto d
cg:
	dO = hF
	dP = 0
	dQ = h
	dR = Z
	goto k
by:
	hG = base.I32_trunc_sat_f64_s(aS)
	qJ = hG + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qJ)
	qn = base.F64_sub(aS, base.F64_convert_i32_s(hG))
	qo = base.F64_sub(base.F64_div(float64(0.5), qm), d1)
	if base.F64_lt(qn, qo) != 0 {
		goto ch
	}
	hH = 1
	if ap <= hH {
		goto ci
	}
	hI = ap
cj:
	el = hI - 1
	cG = cF
	hc = qn
	hd = qo
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_lt(base.F64_sub(float64(1), hc), hd) != 0 {
		bz = cG
		aX = Z
		goto i
	}
	if el == 0 {
		goto h
	}
	qp = float64(10)
	qq = base.F64_mul(hc, qp)
	hJ = base.I32_trunc_sat_f64_s(qq)
	qK = hJ + 48
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(qK)
	hK = 1
	hL = cG + hK
	qr = base.F64_sub(qq, base.F64_convert_i32_s(hJ))
	qs = base.F64_mul(hd, qp)
	if base.F64_lt(qr, qs) == 0 {
		el = el - hK
		cG = hL
		hc = qr
		hd = qs
		goto ck
	}
	v = hL
	C = h
	D = Z
	goto a
ch:
	v = cF
	C = h
	D = Z
	goto a
ci:
	hI = hH
	goto cj
bA:
	eo = hM
	goto bB
b7:
	es = 54 - hl
	goto b8
b5:
	aa = hR
	aZ = w
	S = bq
	aq = er
	cK = 1
	goto m
b1:
	qw = hf
	cJ = eu
	hT = H - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qx = base.F64_mul(qw, float64(10))
	ev = base.I32_trunc_sat_f64_s(base.F64_div(qx, aT))
	qQ = ev + 48
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(qQ)
	hg = base.F64_sub(qx, base.F64_mul(base.F64_convert_i32_s(ev), aT))
	if base.F64_eq(hg, float64(0)) != 0 {
		goto cm
	}
	hU = 1
	hV = cJ + hU
	hW = hT - hU
	if hW != 0 {
		qw = hg
		cJ = hV
		hT = hW
		goto cl
	}
	hh = hg
	hX = ev
	by = hV
	goto b2
cm:
	v = cJ + 1
	C = h
	D = f
	goto a
b3:
	bz = by
	aX = f
	goto i
b0:
	h0 = 1
	qT = hZ + h0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(qT)
	v = aY + h0
	C = h
	D = aX
	goto a
bP:
	cL = w
	goto bQ
u:
	eO = 0
	m.StepsLeft = b - 1
	av = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if av == eO {
		Y = n
		ak = q
		aO = eO
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(av+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(av+4))) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(av+12))) = 4294967296
	if 0 < br {
		goto cn
	}
	r = av
co:
	iZ = base.I32_wrap_i64(al)
	i0 = 0
	i1 = base.B2i32(1 < ao)&aq | base.B2i32(iZ|bm&1048575 != i0) | base.B2i32(uint64(al) < 9007199254740992)
	i2 = base.B2i32(i1 == i0)
	cU = ex + i2
	eX = ew + i2
	if br != 0 {
		goto cp
	}
	i7 = 1
cq:
	i8 = (i7 + cU) & 31
	if i8 != 0 {
		goto cr
	}
	bX = 0
cs:
	if 5 <= uint32(bX) {
		goto ct
	}
	if bX == 4 {
		bY = eX
		bZ = cU
		b0 = bA
		goto U
	}
	e4 = bX + 28
	bY = eX + e4
	bZ = e4 + cU
	b0 = e4 + bA
U:
	if bY <= 0 {
		o = q
		goto V
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	cV = q + 20
	q5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if q5 != 0 {
		goto W
	}
	if 2 <= e5 {
		goto W
	}
	cY = q
X:
	if cY != 0 {
		o = cY
		goto V
	}
	bi = n
	bj = r
	bk = 0
j:
	ag = bi
	ah = bj
	ai = 0
	aj = bk
e:
	m.StepsLeft = b - 1
	Fn9834(m, ah)
	a = m.M
	b = m.StepsLeft
	Y = ag
	ak = ai
	aO = aj
	goto n
bR:
	h1 = 0
	h2 = aV & 3
	if h2 != 0 {
		goto cu
	}
	a0 = aa
cv:
	h4 = int32(uint32(aV) >> 2)
	if h4 == 0 {
		goto cw
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if h5 != 0 {
		goto cx
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if h6 != 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	ar = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto cz
	}
	if a0 != 0 {
		ij = a0
		goto Y
	}
x:
	ik = 0
cA:
	a1 = ik
Z:
	if a1 == 0 {
		cr = h
		dM = g
		goto l
	}
	m.StepsLeft = b - 1
	il = Fn8386(m, a1, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, h)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		goto cB
	}
	dK = a1
	dL = 0
	goto w
cu:
	ey = 0
	qU = *(*int32)(unsafe.Add(a, uint32(h2<<2)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	h3 = Fn8383(m, aa, qU, ey)
	a = m.M
	b = m.StepsLeft
	if h3 == ey {
		ik = ey
		goto cA
	}
	a0 = h3
	goto cv
cw:
	a1 = a0
	goto Z
Y:
	m.StepsLeft = b - 1
	Fn9834(m, ij)
	a = m.M
	b = m.StepsLeft
	goto x
aa:
	eB = a0
	bC = a0
	bD = h8
	bE = ia
	eE = h9
	eF = h4
	ib = eB
	eC = bC
	cM = bD
	eD = bE
	ic = eE
	id = eF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD == 0 {
		goto cC
	}
	as = eC
	I = cM
	bF = id
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF&1 == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	ie = Fn8386(m, as, I)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto cE
	}
cF:
	if ie == 0 {
		goto x
	}
	T = ie
cG:
	bG = int32(uint32(bF) >> 1)
	if bG == 0 {
		goto cH
	}
	ig = *(*int32)(unsafe.Add(a, uint32(I)))
	if ig != 0 {
		as = T
		I = ig
		bF = bG
		goto y
	}
	ih = *(*int32)(unsafe.Add(a, uint32(I)))
	if ih != 0 {
		as = T
		I = ih
		bF = bG
		goto y
	}
	m.StepsLeft = b - 1
	bH = Fn8386(m, I, I)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto cI
	}
	if T == 0 {
		goto x
	}
	ij = T
	goto Y
z:
	h8 = ez
	h9 = eA
	ia = 1
	goto aa
cx:
	ez = h5
	eA = h1
	goto z
cy:
	ez = h6
	eA = h1
	goto z
cz:
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(ar+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(ar+16))) = 2684354560001
	qV = 18733376
	bB = *(*int32)(unsafe.Add(a, _consts[58]))
	if bB != 0 {
		goto cJ
	}
	h7 = ar
cK:
	*(*int32)(unsafe.Add(a, _consts[58])) = h7
	if bB == 0 {
		ez = ar
		eA = bB
		goto z
	}
	h8 = ar
	h9 = bB
	ia = 0
	goto aa
cJ:
	h7 = bB
	goto cK
cC:
	m.StepsLeft = b - 1
	Fn9834(m, cM)
	a = m.M
	b = m.StepsLeft
	bC = ib
	bD = ic
	bE = 1
	eC = bC
	cM = bD
	eD = bE
	goto ab
cL:
	eB = T
	bC = T
	bD = bH
	bE = 0
	eE = cN
	eF = bG
	ib = eB
	eC = bC
	cM = bD
	eD = bE
	ic = eE
	id = eF
	goto ab
cD:
	T = as
	goto cG
cE:
	m.StepsLeft = b - 1
	Fn9834(m, as)
	a = m.M
	b = m.StepsLeft
	goto cF
cH:
	a1 = T
	goto Z
cI:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if cN != 0 {
		goto cM
	}
	ii = bH
cN:
	*(*int32)(unsafe.Add(a, uint32(I))) = ii
	if cN != 0 {
		goto cL
	}
	as = T
	I = bH
	bF = bG
	goto y
cM:
	ii = cN
	goto cN
cB:
	n = a1
	q = il
	goto u
bS:
	eG = 0
	qW = *(*int32)(unsafe.Add(a, uint32(in<<2)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	io = Fn8383(m, h, qW, eG)
	a = m.M
	b = m.StepsLeft
	if io == eG {
		iE = eG
		goto bY
	}
	a2 = io
	goto bT
bU:
	cQ = a2
	goto S
R:
	m.StepsLeft = b - 1
	Fn9834(m, iD)
	a = m.M
	b = m.StepsLeft
	goto v
ac:
	eJ = a2
	bJ = a2
	bK = it
	bL = iv
	eM = iu
	eN = ip
	iw = eJ
	eK = bJ
	cO = bK
	eL = bL
	ix = eM
	iy = eN
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 0 {
		goto cO
	}
	au = eK
	J = cO
	bM = iy
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM&1 == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	iz = Fn8386(m, au, J)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto cQ
	}
cR:
	if iz == 0 {
		goto v
	}
	U = iz
cS:
	bN = int32(uint32(bM) >> 1)
	if bN == 0 {
		goto cT
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if iA != 0 {
		au = U
		J = iA
		bM = bN
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(J)))
	if iB != 0 {
		au = U
		J = iB
		bM = bN
		goto A
	}
	m.StepsLeft = b - 1
	bO = Fn8386(m, J, J)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto cU
	}
	if U == 0 {
		goto v
	}
	iD = U
	goto R
B:
	it = eH
	iu = eI
	iv = 1
	goto ac
bV:
	eH = iq
	eI = im
	goto B
bW:
	eH = ir
	eI = im
	goto B
bX:
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(at+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(at+16))) = 2684354560001
	qX = 18733376
	bI = *(*int32)(unsafe.Add(a, _consts[58]))
	if bI != 0 {
		goto cV
	}
	is = at
cW:
	*(*int32)(unsafe.Add(a, _consts[58])) = is
	if bI == 0 {
		eH = at
		eI = bI
		goto B
	}
	it = at
	iu = bI
	iv = 0
	goto ac
cV:
	is = bI
	goto cW
cO:
	m.StepsLeft = b - 1
	Fn9834(m, cO)
	a = m.M
	b = m.StepsLeft
	bJ = iw
	bK = ix
	bL = 1
	eK = bJ
	cO = bK
	eL = bL
	goto ad
cX:
	eJ = U
	bJ = U
	bK = bO
	bL = 0
	eM = cP
	eN = bN
	iw = eJ
	eK = bJ
	cO = bK
	eL = bL
	ix = eM
	iy = eN
	goto ad
cP:
	U = au
	goto cS
cQ:
	m.StepsLeft = b - 1
	Fn9834(m, au)
	a = m.M
	b = m.StepsLeft
	goto cR
cT:
	cQ = U
	goto S
cU:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if cP != 0 {
		goto cY
	}
	iC = bO
cZ:
	*(*int32)(unsafe.Add(a, uint32(J))) = iC
	if cP != 0 {
		goto cX
	}
	au = U
	J = bO
	bM = bN
	goto A
cY:
	iC = cP
	goto cZ
cn:
	iG = 0
	iH = br & 3
	if iH != 0 {
		goto c0
	}
	a3 = av
c1:
	iJ = int32(uint32(br) >> 2)
	if iJ == 0 {
		goto c2
	}
	iK = *(*int32)(unsafe.Add(a, _consts[58]))
	if iK != 0 {
		goto c3
	}
	iL = *(*int32)(unsafe.Add(a, _consts[58]))
	if iL != 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	aw = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto c5
	}
	if a3 != 0 {
		iX = a3
		goto ae
	}
C:
	iY = 0
c6:
	cT = iY
af:
	if cT == 0 {
		Y = n
		ak = q
		aO = eO
		goto n
	}
	r = cT
	goto co
c0:
	eP = 0
	qY = *(*int32)(unsafe.Add(a, uint32(iH<<2)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	iI = Fn8383(m, av, qY, eP)
	a = m.M
	b = m.StepsLeft
	if iI == eP {
		iY = eP
		goto c6
	}
	a3 = iI
	goto c1
c2:
	cT = a3
	goto af
ae:
	m.StepsLeft = b - 1
	Fn9834(m, iX)
	a = m.M
	b = m.StepsLeft
	goto C
ag:
	eS = a3
	bQ = a3
	bR = iN
	bS = iP
	eV = iO
	eW = iJ
	iQ = eS
	eT = bQ
	cR = bR
	eU = bS
	iR = eV
	iS = eW
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eU == 0 {
		goto c7
	}
	ax = eT
	K = cR
	bT = iS
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT&1 == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	iT = Fn8386(m, ax, K)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto c9
	}
da:
	if iT == 0 {
		goto C
	}
	V = iT
db:
	bU = int32(uint32(bT) >> 1)
	if bU == 0 {
		goto dc
	}
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	if iU != 0 {
		ax = V
		K = iU
		bT = bU
		goto D
	}
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if iV != 0 {
		ax = V
		K = iV
		bT = bU
		goto D
	}
	m.StepsLeft = b - 1
	bV = Fn8386(m, K, K)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto dd
	}
	if V == 0 {
		goto C
	}
	iX = V
	goto ae
E:
	iN = eQ
	iO = eR
	iP = 1
	goto ag
c3:
	eQ = iK
	eR = iG
	goto E
c4:
	eQ = iL
	eR = iG
	goto E
c5:
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = 2684354560001
	qZ = 18733376
	bP = *(*int32)(unsafe.Add(a, _consts[58]))
	if bP != 0 {
		goto de
	}
	iM = aw
df:
	*(*int32)(unsafe.Add(a, _consts[58])) = iM
	if bP == 0 {
		eQ = aw
		eR = bP
		goto E
	}
	iN = aw
	iO = bP
	iP = 0
	goto ag
de:
	iM = bP
	goto df
c7:
	m.StepsLeft = b - 1
	Fn9834(m, cR)
	a = m.M
	b = m.StepsLeft
	bQ = iQ
	bR = iR
	bS = 1
	eT = bQ
	cR = bR
	eU = bS
	goto ah
dg:
	eS = V
	bQ = V
	bR = bV
	bS = 0
	eV = cS
	eW = bU
	iQ = eS
	eT = bQ
	cR = bR
	eU = bS
	iR = eV
	iS = eW
	goto ah
c8:
	V = ax
	goto db
c9:
	m.StepsLeft = b - 1
	Fn9834(m, ax)
	a = m.M
	b = m.StepsLeft
	goto da
dc:
	cT = V
	goto af
dd:
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if cS != 0 {
		goto dh
	}
	iW = bV
di:
	*(*int32)(unsafe.Add(a, uint32(K))) = iW
	if cS != 0 {
		goto dg
	}
	ax = V
	K = bV
	bT = bU
	goto D
dh:
	iW = cS
	goto di
cp:
	i3 = 16
	i4 = r + i3
	q0 = *(*int32)(unsafe.Add(a, uint32(i4)))
	bW = *(*int32)(unsafe.Add(a, uint32(i4+q0<<2)))
	q1 = base.B2i32(uint32(bW) < 65536)
	if uint32(bW) < 65536 {
		goto dj
	}
	eY = 0
dk:
	if uint32(bW) < 65536 {
		goto dl
	}
	a4 = bW
dm:
	q2 = base.B2i32(uint32(a4) < 16777216)
	if uint32(a4) < 16777216 {
		goto dn
	}
	eZ = eY
do:
	if uint32(a4) < 16777216 {
		goto dp
	}
	a5 = a4
dq:
	q3 = base.B2i32(uint32(a5) < 268435456)
	if uint32(a5) < 268435456 {
		goto dr
	}
	e0 = eZ
ds:
	if uint32(a5) < 268435456 {
		goto dt
	}
	a6 = a5
du:
	q4 = base.B2i32(uint32(a6) < 1073741824)
	if uint32(a6) < 1073741824 {
		goto dv
	}
	e1 = e0
dw:
	if uint32(a6) < 1073741824 {
		goto dx
	}
	e2 = a6
dy:
	if uint32(e2) < 1073741824 {
		goto dz
	}
	i5 = e1 + 1
dA:
	if e2 < 0 {
		goto dB
	}
	i6 = i5
dC:
	i7 = 32 - i6
	goto cq
dj:
	eY = i3
	goto dk
dl:
	a4 = bW << 16
	goto dm
dn:
	eZ = eY | 8
	goto do
dp:
	a5 = a4 << 8
	goto dq
dr:
	e0 = eZ | 4
	goto ds
dt:
	a6 = a5 << 4
	goto du
dv:
	e1 = e0 | 2
	goto dw
dx:
	e2 = a6 << 2
	goto dy
dz:
	i5 = 32
	goto dA
dB:
	i6 = e1
	goto dC
cr:
	bX = 32 - i8
	goto cs
ct:
	e3 = bX - 4
	bY = eX + e3
	bZ = e3 + cU
	b0 = e3 + bA
	goto U
V:
	if bZ <= 0 {
		c = r
		goto ai
	}
	ff = *(*int32)(unsafe.Add(a, uint32(r+16)))
	cZ = r + 20
	q6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if q6 != 0 {
		goto aj
	}
	if 2 <= ff {
		goto aj
	}
	c2 = r
ak:
	if c2 != 0 {
		c = c2
		goto ai
	}
	Y = n
	ak = o
	aO = 0
	goto n
W:
	i9 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	e6 = int32(uint32(bY) >> 5)
	cW = e5 + e6
	e7 = cW + 1
	ja = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ja < e7 {
		goto dD
	}
	cX = i9
dE:
	m.StepsLeft = b - 1
	ab = Fn9833(m, int32(int64(int32(4)<<(uint(cX)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = int32(1) << (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = cX
	jg = ab + 20
	if e6 != 0 {
		goto dG
	}
	e9 = jg
dH:
	jh = e5 << 2
	fa = bY & 31
	if fa == 0 {
		goto dI
	}
	jm = 0
	fb = e9
	fc = cV
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = int32(int64(jn<<(uint(fa)%32)) | int64(jm))
	jo = 4
	jp = fb + jo
	fd = int32(uint32(jn) >> (uint(32-fa) % 32))
	jq = fc + jo
	if uint32(jq) < uint32(jh+cV) {
		jm = fd
		fb = jp
		fc = jq
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = fd
	if fd != 0 {
		goto dK
	}
	jr = cW
dL:
	fe = jr
al:
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = fe
	m.StepsLeft = b - 1
	Fn9834(m, q)
	a = m.M
	b = m.StepsLeft
	cY = ab
	goto X
dD:
	jb = ja
	jc = i9
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = 1
	je = jc + jd
	jf = jb << (uint(jd) % 32)
	if jf < e7 {
		jb = jf
		jc = je
		goto dM
	}
	cX = je
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn9834(m, q)
	a = m.M
	b = m.StepsLeft
	cY = 0
	goto X
dG:
	e8 = e6 << 2
	if e8 != 0 {
		goto dN
	}
dO:
	e9 = e8 + ab + 20
	goto dH
dN:
	base.MemoryFill(m, jg, int32(0), e8)
	goto dO
dI:
	ji = q + jh + 20
	jj = q + 24
	if uint32(jj) < uint32(ji) {
		goto dP
	}
	jk = jj
dQ:
	jl = (jk-q-21)&-4 + 4
	if jl == 0 {
		fe = cW
		goto al
	}
	base.MemoryCopy(m, e9, cV, jl)
	fe = cW
	goto al
dP:
	jk = ji
	goto dQ
dK:
	jr = e7
	goto dL
ai:
	if uint32(an) < 23 {
		goto o
	}
	jL = 16
	fp = *(*int32)(unsafe.Add(a, uint32(o+jL)))
	jM = c + jL
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if fp == jN {
		goto dR
	}
	if 0 <= fp-jN {
		goto o
	}
dS:
	fq = 0
	jR = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a7 <= jR {
		goto dT
	}
	fr = a7
dU:
	jS = fr & 3
	jT = o + 20
	cu = base.I64_extend_i32_s(int32(10))
	oI = base.I64_extend_i32_s(fq)
	if 4 <= a7 {
		goto dV
	}
	j1 = jT
	oO = oI
dW:
	c4 = j1
	j2 = jS
	oP = oO
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(c4))))
	oQ = r5*cu + oP
	*(*uint32)(unsafe.Add(a, uint32(c4))) = uint32(oQ)
	oR = int64(uint64(oQ) >> 32)
	j3 = j2 - 1
	if j3 != 0 {
		c4 = c4 + 4
		j2 = j3
		oP = oR
		goto dX
	}
	gT = oR
dY:
	if gT == 0 {
		goto dZ
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a7 < q7 {
		goto d0
	}
	j4 = 4
	q8 = *(*int32)(unsafe.Add(a, uint32(o+j4)))
	fs = q8 + 1
	m.StepsLeft = b - 1
	b1 = Fn9833(m, int32(int64(j4<<(uint(fs)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto d1
	}
	j5 = 8
	*(*int32)(unsafe.Add(a, uint32(b1+j5))) = int32(1) << (uint(fs) % 32)
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = fs
	j6 = b1 + 12
	*(*int64)(unsafe.Add(a, uint32(j6))) = 0
	q9 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ft = q9<<2 + j5
	if ft == 0 {
		goto am
	}
	if ft == 0 {
		goto am
	}
	base.MemoryCopy(m, j6, o+12, ft)
am:
	m.StepsLeft = b - 1
	Fn9834(m, o)
	a = m.M
	b = m.StepsLeft
	c5 = b1
d2:
	*(*uint32)(unsafe.Add(a, uint32(c5+a7<<2+20))) = uint32(gT)
	*(*int32)(unsafe.Add(a, uint32(c5+16))) = a7 + 1
	a8 = c5
an:
	if a8 == 0 {
		bi = n
		bj = c
		bk = fq
		goto j
	}
	j7 = f - 1
	if aq != 0 {
		j = n
		p = a8
		x = j7
		aA = aW
		goto F
	}
	j8 = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a9 <= j8 {
		goto d3
	}
	fu = a9
d4:
	j9 = fu & 3
	ka = n + 20
	cv = base.I64_extend_i32_s(int32(10))
	oS = base.I64_extend_i32_s(int32(0))
	if 4 <= a9 {
		goto d5
	}
	ki = ka
	oY = oS
d6:
	c6 = ki
	kj = j9
	oZ = oY
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = int64(*(*uint32)(unsafe.Add(a, uint32(c6))))
	o0 = sa*cv + oZ
	*(*uint32)(unsafe.Add(a, uint32(c6))) = uint32(o0)
	o1 = int64(uint64(o0) >> 32)
	kk = kj - 1
	if kk != 0 {
		c6 = c6 + 4
		kj = kk
		oZ = o1
		goto d7
	}
	gV = o1
d8:
	if gV == 0 {
		goto d9
	}
	ra = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 < ra {
		goto ea
	}
	kl = 4
	rb = *(*int32)(unsafe.Add(a, uint32(n+kl)))
	fv = rb + 1
	m.StepsLeft = b - 1
	b2 = Fn9833(m, int32(int64(kl<<(uint(fv)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto eb
	}
	km = 8
	*(*int32)(unsafe.Add(a, uint32(b2+km))) = int32(1) << (uint(fv) % 32)
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = fv
	kn = b2 + 12
	*(*int64)(unsafe.Add(a, uint32(kn))) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(n+16)))
	fw = rc<<2 + km
	if fw == 0 {
		goto ao
	}
	if fw == 0 {
		goto ao
	}
	base.MemoryCopy(m, kn, n+12, fw)
ao:
	m.StepsLeft = b - 1
	Fn9834(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = b2
ec:
	*(*uint32)(unsafe.Add(a, uint32(c7+a9<<2+20))) = uint32(gV)
	*(*int32)(unsafe.Add(a, uint32(c7+16))) = a9 + 1
	c8 = c7
ap:
	if c8 != 0 {
		j = c8
		p = a8
		x = j7
		aA = aW
		goto F
	}
	ag = 0
	ah = c
	ai = a8
	aj = fq
	goto e
aj:
	js = *(*int32)(unsafe.Add(a, uint32(r+4)))
	fg = int32(uint32(bZ) >> 5)
	c0 = ff + fg
	fh = c0 + 1
	jt = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if jt < fh {
		goto ed
	}
	c1 = js
ee:
	m.StepsLeft = b - 1
	ac = Fn9833(m, int32(int64(int32(4)<<(uint(c1)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = int32(1) << (uint(c1) % 32)
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = c1
	jz = ac + 20
	if fg != 0 {
		goto eg
	}
	fj = jz
eh:
	jA = ff << 2
	fk = bZ & 31
	if fk == 0 {
		goto ei
	}
	jF = 0
	fl = fj
	fm = cZ
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = int32(int64(jG<<(uint(fk)%32)) | int64(jF))
	jH = 4
	jI = fl + jH
	fn = int32(uint32(jG) >> (uint(32-fk) % 32))
	jJ = fm + jH
	if uint32(jJ) < uint32(jA+cZ) {
		jF = fn
		fl = jI
		fm = jJ
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = fn
	if fn != 0 {
		goto ek
	}
	jK = c0
el:
	fo = jK
aq:
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = fo
	m.StepsLeft = b - 1
	Fn9834(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = ac
	goto ak
ed:
	ju = jt
	jv = js
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = 1
	jx = jv + jw
	jy = ju << (uint(jw) % 32)
	if jy < fh {
		ju = jy
		jv = jx
		goto em
	}
	c1 = jx
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn9834(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = 0
	goto ak
eg:
	fi = fg << 2
	if fi != 0 {
		goto en
	}
eo:
	fj = fi + ac + 20
	goto eh
en:
	base.MemoryFill(m, jz, int32(0), fi)
	goto eo
ei:
	jB = r + jA + 20
	jC = r + 24
	if uint32(jC) < uint32(jB) {
		goto ep
	}
	jD = jC
eq:
	jE = (jD-r-21)&-4 + 4
	if jE == 0 {
		fo = c0
		goto aq
	}
	base.MemoryCopy(m, fj, cZ, jE)
	fo = c0
	goto aq
ep:
	jD = jB
	goto eq
ek:
	jK = fh
	goto el
F:
	if 0 < aA {
		goto er
	}
	switch ao - 3 {
	case 0, 2:
		goto es
	default:
	}
er:
	if aq != 0 {
		goto et
	}
	if b0 <= 0 {
		goto eu
	}
	fR = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dj = j + 20
	rr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if rr != 0 {
		goto ar
	}
	if 2 <= fR {
		goto ar
	}
	dm = j
as:
	if dm == 0 {
		oC = p
		goto at
	}
	ae = dm
ev:
	if i1 != 0 {
		l6 = ae
		goto au
	}
	lL = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+lL)))
	m.StepsLeft = b - 1
	s = Fn9833(m, int32(int64(lL<<(uint(f1)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto ew
	}
ex:
	if s == 0 {
		goto ey
	}
	rs = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	f2 = rs<<2 + 8
	if f2 == 0 {
		goto av
	}
	if f2 == 0 {
		goto av
	}
	lM = 12
	base.MemoryCopy(m, s+lM, ae+lM, f2)
av:
	dn = *(*int32)(unsafe.Add(a, uint32(s+16)))
	f3 = s + 20
	rt = *(*int32)(unsafe.Add(a, uint32(f3)))
	if rt != 0 {
		goto aw
	}
	if 2 <= dn {
		goto aw
	}
	dp = s
ax:
	if dp != 0 {
		l6 = dp
		goto au
	}
	ag = 0
	ah = c
	ai = p
	aj = ae
	goto e
o:
	j = n
	p = o
	x = f
	aA = H
	goto F
dR:
	c3 = fp << 2
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c3+o+16)))
	jP = *(*int32)(unsafe.Add(a, uint32(jM+c3)))
	if jO != jP {
		goto eA
	}
	jQ = c3 - 4
	if uint32(o+20) < uint32(o+jQ+20) {
		c3 = jQ
		goto ez
	}
	goto o
eA:
	if uint32(jP) <= uint32(jO) {
		goto o
	}
	goto dS
dT:
	fr = jR
	goto dU
dV:
	jU = fr & 2147483644
	ay = jT
	oJ = oI
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	oK = r1*cu + oJ
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(oK)
	jV = 4
	jW = ay + jV
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(jW))))
	dS = 32
	oL = r2*cu + int64(uint64(oK)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jW))) = uint32(oL)
	jX = ay + 8
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(jX))))
	oM = r3*cu + int64(uint64(oL)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jX))) = uint32(oM)
	jY = ay + 12
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(jY))))
	oN = r4*cu + int64(uint64(oM)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jY))) = uint32(oN)
	gS = int64(uint64(oN) >> (uint(dS) % 64))
	jZ = ay + 16
	j0 = jU - jV
	if j0 != 0 {
		jU = j0
		ay = jZ
		oJ = gS
		goto eB
	}
	if jS == 0 {
		gT = gS
		goto dY
	}
	j1 = jZ
	oO = gS
	goto dW
dZ:
	a8 = o
	goto an
d0:
	c5 = o
	goto d2
d1:
	m.StepsLeft = b - 1
	Fn9834(m, o)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	goto an
d3:
	fu = j8
	goto d4
d5:
	kb = fu & 2147483644
	az = ka
	oT = oS
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	oU = r6*cv + oT
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(oU)
	kc = 4
	kd = az + kc
	r7 = int64(*(*uint32)(unsafe.Add(a, uint32(kd))))
	dT = 32
	oV = r7*cv + int64(uint64(oU)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(kd))) = uint32(oV)
	ke = az + 8
	r8 = int64(*(*uint32)(unsafe.Add(a, uint32(ke))))
	oW = r8*cv + int64(uint64(oV)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(ke))) = uint32(oW)
	kf = az + 12
	r9 = int64(*(*uint32)(unsafe.Add(a, uint32(kf))))
	oX = r9*cv + int64(uint64(oW)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(kf))) = uint32(oX)
	gU = int64(uint64(oX) >> (uint(dT) % 64))
	kg = az + 16
	kh = kb - kc
	if kh != 0 {
		kb = kh
		az = kg
		oT = gU
		goto eC
	}
	if j9 == 0 {
		gV = gU
		goto d8
	}
	ki = kg
	oY = gU
	goto d6
d9:
	c8 = n
	goto ap
ea:
	c7 = n
	goto ec
eb:
	m.StepsLeft = b - 1
	Fn9834(m, n)
	a = m.M
	b = m.StepsLeft
	c8 = 0
	goto ap
es:
	if aA < 0 {
		aP = j
		aQ = c
		aR = p
		goto d
	}
	ko = 1
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ba <= ko {
		goto eD
	}
	fx = ba
eE:
	kp = fx & 3
	kq = c + 20
	cw = base.I64_extend_i32_s(int32(5))
	o2 = base.I64_extend_i32_s(int32(0))
	if 4 <= ba {
		goto eF
	}
	ky = kq
	o8 = o2
eG:
	c9 = ky
	kz = kp
	o9 = o8
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = int64(*(*uint32)(unsafe.Add(a, uint32(c9))))
	pa = sf*cw + o9
	*(*uint32)(unsafe.Add(a, uint32(c9))) = uint32(pa)
	pb = int64(uint64(pa) >> 32)
	kA = kz - 1
	if kA != 0 {
		c9 = c9 + 4
		kz = kA
		o9 = pb
		goto eH
	}
	gX = pb
eI:
	if gX == 0 {
		goto eJ
	}
	rd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ba < rd {
		goto eK
	}
	kB = 4
	re = *(*int32)(unsafe.Add(a, uint32(c+kB)))
	fy = re + 1
	m.StepsLeft = b - 1
	b3 = Fn9833(m, int32(int64(kB<<(uint(fy)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto eL
	}
	kC = 8
	*(*int32)(unsafe.Add(a, uint32(b3+kC))) = int32(1) << (uint(fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = fy
	kD = b3 + 12
	*(*int64)(unsafe.Add(a, uint32(kD))) = 0
	rf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fz = rf<<2 + kC
	if fz == 0 {
		goto ay
	}
	if fz == 0 {
		goto ay
	}
	base.MemoryCopy(m, kD, c+12, fz)
ay:
	m.StepsLeft = b - 1
	Fn9834(m, c)
	a = m.M
	b = m.StepsLeft
	da = b3
eM:
	*(*uint32)(unsafe.Add(a, uint32(da+ba<<2+20))) = uint32(gX)
	*(*int32)(unsafe.Add(a, uint32(da+16))) = ba + 1
	W = da
az:
	kE = 16
	fA = *(*int32)(unsafe.Add(a, uint32(p+kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(W+kE)))
	if fA == kF {
		goto eN
	}
	if 0 < fA-kF {
		dO = j
		dP = W
		dQ = p
		dR = x
		goto k
	}
	aP = j
	aQ = W
	aR = p
	goto d
eD:
	fx = ko
	goto eE
eF:
	kr = fx & 2147483644
	aB = kq
	o3 = o2
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	o4 = sb*cw + o3
	*(*uint32)(unsafe.Add(a, uint32(aB))) = uint32(o4)
	ks = 4
	kt = aB + ks
	sc = int64(*(*uint32)(unsafe.Add(a, uint32(kt))))
	dU = 32
	o5 = sc*cw + int64(uint64(o4)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(kt))) = uint32(o5)
	ku = aB + 8
	sd = int64(*(*uint32)(unsafe.Add(a, uint32(ku))))
	o6 = sd*cw + int64(uint64(o5)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(ku))) = uint32(o6)
	kv = aB + 12
	se = int64(*(*uint32)(unsafe.Add(a, uint32(kv))))
	o7 = se*cw + int64(uint64(o6)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(kv))) = uint32(o7)
	gW = int64(uint64(o7) >> (uint(dU) % 64))
	kw = aB + 16
	kx = kr - ks
	if kx != 0 {
		kr = kx
		aB = kw
		o3 = gW
		goto eO
	}
	if kp == 0 {
		gX = gW
		goto eI
	}
	ky = kw
	o8 = gW
	goto eG
eJ:
	W = c
	goto az
eK:
	da = c
	goto eM
eL:
	m.StepsLeft = b - 1
	Fn9834(m, c)
	a = m.M
	b = m.StepsLeft
	W = 0
	goto az
eN:
	db = fA << 2
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = 16
	kH = *(*int32)(unsafe.Add(a, uint32(db+p+kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(db+W+kG)))
	if kH != kI {
		goto eQ
	}
	kJ = db - 4
	if uint32(p+20) < uint32(p+kJ+20) {
		db = kJ
		goto eP
	}
	aP = j
	aQ = W
	aR = p
	goto d
eQ:
	if uint32(kH) < uint32(kI) {
		aP = j
		aQ = W
		aR = p
		goto d
	}
	dO = j
	dP = W
	dQ = p
	dR = x
	goto k
at:
	oD = 0
	ag = oD
	ah = c
	ai = oC
	aj = oD
	goto e
p:
	dJ = dI
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = dJ - 1
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	if gR != 57 {
		goto eS
	}
	if i != gQ {
		dJ = gQ
		goto eR
	}
	rX = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(rX)
	A = co
	O = i + 1
	P = c
	Q = cp
	B = cq
	R = x + 1
	goto c
G:
	rW = 57
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(rW)
	co = e
	cp = gP
	cq = k
	dI = y + 1
	goto p
f:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aN)
	A = e
	O = y + 1
	P = c
	Q = aM
	B = k
	R = x
	goto c
H:
	if t == 57 {
		gP = u
		goto G
	}
	aM = u
	aN = X + 49
	goto f
eT:
	if gv-m6 <= 0 {
		aM = u
		aN = t
		goto f
	}
	goto H
aA:
	dF = *(*int32)(unsafe.Add(a, uint32(af+16)))
	gI = af + 20
	rU = *(*int32)(unsafe.Add(a, uint32(gI)))
	if rU != 0 {
		goto aB
	}
	if 2 <= dF {
		goto aB
	}
	z = af
aC:
	if z == 0 {
		bi = bg
		bj = c
		bk = bh
		goto j
	}
	ot = 16
	gN = *(*int32)(unsafe.Add(a, uint32(z+ot)))
	ou = c + ot
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	if gN == ov {
		goto eU
	}
	if 0 < gN-ov {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
aD:
	gO = cn + 1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = gO - 1
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(gO-2))))
	if rV == 48 {
		gO = oz
		goto eV
	}
	A = bg
	O = oz
	P = c
	Q = z
	B = bh
	R = x
	goto c
et:
	kK = 1
	if aA <= kK {
		goto eW
	}
	kL = aA
eX:
	fB = kL - 1
	b4 = i
	l = p
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = 0
	kM = 16
	kN = *(*int32)(unsafe.Add(a, uint32(l+kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(c+kM)))
	if kN < kO {
		b9 = 0
		goto q
	}
	kP = 20
	L = l + kP
	kQ = 1
	b5 = kO - kQ
	kR = b5 << 2
	fC = L + kR
	kS = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = c + kP
	fE = fD + kR
	rg = *(*int32)(unsafe.Add(a, uint32(fE)))
	kT = rg + kQ
	dc = base.I32_div_u_s(kS, kT)
	if uint32(kS) < uint32(kT) {
		b7 = kN
		b8 = b5
		goto aE
	}
	dd = L
	fF = fD
	pd = pc
	pe = pc
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = int64(*(*uint32)(unsafe.Add(a, uint32(dd))))
	sh = int64(*(*uint32)(unsafe.Add(a, uint32(fF))))
	pf = sh*base.I64_extend_i32_u(dc) + pe
	pg = sg - (pd + pf&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(dd))) = uint32(pg)
	kU = 4
	ph = 32
	kV = fF + kU
	if uint32(kV) <= uint32(fE) {
		dd = dd + kU
		fF = kV
		pd = int64(uint64(pg)>>(uint(ph)%64)) & 1
		pe = int64(uint64(pf) >> (uint(ph) % 64))
		goto eZ
	}
	rh = *(*int32)(unsafe.Add(a, uint32(fC)))
	if rh != 0 {
		goto e0
	}
	kW = fC - 4
	if uint32(kW) <= uint32(L) {
		goto e1
	}
	fG = b5
	fH = kW
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(fH)))
	if rj != 0 {
		b6 = fG
		goto aF
	}
	kX = fG - 1
	kY = fH - 4
	if uint32(L) < uint32(kY) {
		fG = kX
		fH = kY
		goto e2
	}
	b6 = kX
aF:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = b6
	b7 = b6
	b8 = b6
aE:
	kZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if kZ == b7 {
		goto e3
	}
	if b7-kZ < 0 {
		b9 = dc
		goto q
	}
aG:
	de = L
	fK = fD
	pi = 0
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	si = int64(*(*uint32)(unsafe.Add(a, uint32(de))))
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(fK))))
	pj = si - (pi + sj)
	*(*uint32)(unsafe.Add(a, uint32(de))) = uint32(pj)
	k4 = 4
	k5 = fK + k4
	if uint32(k5) <= uint32(fE) {
		de = de + k4
		fK = k5
		pi = int64(uint64(pj)>>32) & 1
		goto e4
	}
	k6 = dc + 1
	k7 = L + b8<<2
	rk = *(*int32)(unsafe.Add(a, uint32(k7)))
	if rk != 0 {
		b9 = k6
		goto q
	}
	k8 = k7 - 4
	if uint32(k8) <= uint32(L) {
		fN = b8
		goto aH
	}
	fL = k8
	fM = b8
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rl = *(*int32)(unsafe.Add(a, uint32(fL)))
	if rl != 0 {
		fN = fM
		goto aH
	}
	k9 = fM - 1
	la = fL - 4
	if uint32(L) < uint32(la) {
		fL = la
		fM = k9
		goto e5
	}
	fN = k9
aH:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = fN
	b9 = k6
q:
	lb = b9 + 48
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(lb)
	rm = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if rm != 0 {
		goto aI
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if 2 <= rn {
		goto aI
	}
	A = j
	O = b4 + 1
	P = c
	Q = l
	B = 0
	R = x
	goto c
eW:
	kL = kK
	goto eX
e6:
	bg = j
	af = l
	bh = 0
	cn = b4 + 1
	of = lb
	goto aA
e0:
	ri = *(*int32)(unsafe.Add(a, uint32(l+16)))
	b7 = ri
	b8 = b5
	goto aE
e1:
	b6 = b5
	goto aF
e3:
	k0 = b7 << 2
	k1 = L + k0
	fI = c + k0 + 16
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = k1 - 4
	k2 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	k3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if k2 != k3 {
		goto e8
	}
	if uint32(L) < uint32(fJ) {
		k1 = fJ
		fI = fI - 4
		goto e7
	}
	goto aG
e8:
	if uint32(k3) <= uint32(k2) {
		goto aG
	}
	b9 = dc
	goto q
aI:
	if fB == 0 {
		goto e6
	}
	df = 1
	lc = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bb <= df {
		goto e9
	}
	fO = bb
fa:
	ld = fO & 3
	le = l + 20
	cx = base.I64_extend_i32_s(int32(10))
	pk = base.I64_extend_i32_s(lc)
	if 4 <= bb {
		goto fb
	}
	lm = le
	pq = pk
fc:
	dg = lm
	ln = ld
	pr = pq
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = int64(*(*uint32)(unsafe.Add(a, uint32(dg))))
	ps = so*cx + pr
	*(*uint32)(unsafe.Add(a, uint32(dg))) = uint32(ps)
	pt = int64(uint64(ps) >> 32)
	lo = ln - 1
	if lo != 0 {
		dg = dg + 4
		ln = lo
		pr = pt
		goto fd
	}
	gZ = pt
fe:
	if gZ == 0 {
		goto ff
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bb < ro {
		goto fg
	}
	lp = 4
	rp = *(*int32)(unsafe.Add(a, uint32(l+lp)))
	fP = rp + 1
	m.StepsLeft = b - 1
	ca = Fn9833(m, int32(int64(lp<<(uint(fP)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto fh
	}
	lq = 8
	*(*int32)(unsafe.Add(a, uint32(ca+lq))) = int32(1) << (uint(fP) % 32)
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = fP
	lr = ca + 12
	*(*int64)(unsafe.Add(a, uint32(lr))) = 0
	rq = *(*int32)(unsafe.Add(a, uint32(l+16)))
	fQ = rq<<2 + lq
	if fQ == 0 {
		goto aJ
	}
	if fQ == 0 {
		goto aJ
	}
	base.MemoryCopy(m, lr, l+12, fQ)
aJ:
	m.StepsLeft = b - 1
	Fn9834(m, l)
	a = m.M
	b = m.StepsLeft
	dh = ca
fi:
	*(*uint32)(unsafe.Add(a, uint32(dh+bb<<2+20))) = uint32(gZ)
	*(*int32)(unsafe.Add(a, uint32(dh+16))) = bb + 1
	di = dh
aK:
	if di == 0 {
		bi = j
		bj = c
		bk = lc
		goto j
	}
	fB = fB - df
	b4 = b4 + df
	l = di
	goto eY
e9:
	fO = df
	goto fa
fb:
	lf = fO & 2147483644
	aC = le
	pl = pk
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	pm = sk*cx + pl
	*(*uint32)(unsafe.Add(a, uint32(aC))) = uint32(pm)
	lg = 4
	lh = aC + lg
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(lh))))
	dV = 32
	pn = sl*cx + int64(uint64(pm)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(lh))) = uint32(pn)
	li = aC + 8
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(li))))
	po = sm*cx + int64(uint64(pn)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(li))) = uint32(po)
	lj = aC + 12
	sn = int64(*(*uint32)(unsafe.Add(a, uint32(lj))))
	pp = sn*cx + int64(uint64(po)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(lj))) = uint32(pp)
	gY = int64(uint64(pp) >> (uint(dV) % 64))
	lk = aC + 16
	ll = lf - lg
	if ll != 0 {
		lf = ll
		aC = lk
		pl = gY
		goto fj
	}
	if ld == 0 {
		gZ = gY
		goto fe
	}
	lm = lk
	pq = gY
	goto fc
ff:
	di = l
	goto aK
fg:
	dh = l
	goto fi
fh:
	m.StepsLeft = b - 1
	Fn9834(m, l)
	a = m.M
	b = m.StepsLeft
	di = 0
	goto aK
eu:
	ae = j
	goto ev
ar:
	ls = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fS = int32(uint32(b0) >> 5)
	dk = fR + fS
	fT = dk + 1
	lt = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if lt < fT {
		goto fk
	}
	dl = ls
fl:
	m.StepsLeft = b - 1
	ad = Fn9833(m, int32(int64(int32(4)<<(uint(dl)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = int32(1) << (uint(dl) % 32)
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = dl
	lz = ad + 20
	if fS != 0 {
		goto fn
	}
	fV = lz
fo:
	lA = fR << 2
	fW = b0 & 31
	if fW == 0 {
		goto fp
	}
	lF = 0
	fX = fV
	fY = dj
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = int32(int64(lG<<(uint(fW)%32)) | int64(lF))
	lH = 4
	lI = fX + lH
	fZ = int32(uint32(lG) >> (uint(32-fW) % 32))
	lJ = fY + lH
	if uint32(lJ) < uint32(lA+dj) {
		lF = fZ
		fX = lI
		fY = lJ
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(lI))) = fZ
	if fZ != 0 {
		goto fr
	}
	lK = dk
fs:
	f0 = lK
aL:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = f0
	m.StepsLeft = b - 1
	Fn9834(m, j)
	a = m.M
	b = m.StepsLeft
	dm = ad
	goto as
fk:
	lu = lt
	lv = ls
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = 1
	lx = lv + lw
	ly = lu << (uint(lw) % 32)
	if ly < fT {
		lu = ly
		lv = lx
		goto ft
	}
	dl = lx
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn9834(m, j)
	a = m.M
	b = m.StepsLeft
	dm = 0
	goto as
fn:
	fU = fS << 2
	if fU != 0 {
		goto fu
	}
fv:
	fV = fU + ad + 20
	goto fo
fu:
	base.MemoryFill(m, lz, int32(0), fU)
	goto fv
fp:
	lB = j + lA + 20
	lC = j + 24
	if uint32(lC) < uint32(lB) {
		goto fw
	}
	lD = lC
fx:
	lE = (lD-j-21)&-4 + 4
	if lE == 0 {
		f0 = dk
		goto aL
	}
	base.MemoryCopy(m, fV, dj, lE)
	f0 = dk
	goto aL
fw:
	lD = lB
	goto fx
fr:
	lK = fT
	goto fs
au:
	l7 = 1
	l8 = iZ & l7
	e = l6
	d = p
	k = ae
	y = i
	f8 = l7
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = 0
	l9 = 16
	ma = *(*int32)(unsafe.Add(a, uint32(d+l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(c+l9)))
	if ma < mb {
		X = 0
		goto r
	}
	mc = 20
	N = d + mc
	md = 1
	cb = mb - md
	me = cb << 2
	f9 = N + me
	mf = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = c + mc
	gb = ga + me
	ru = *(*int32)(unsafe.Add(a, uint32(gb)))
	mg = ru + md
	dq = base.I32_div_u_s(mf, mg)
	if uint32(mf) < uint32(mg) {
		cd = ma
		ce = cb
		goto aM
	}
	dr = N
	gc = ga
	pv = pu
	pw = pu
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(dr))))
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(gc))))
	px = sq*base.I64_extend_i32_u(dq) + pw
	py = sp - (pv + px&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(dr))) = uint32(py)
	mh = 4
	pz = 32
	mi = gc + mh
	if uint32(mi) <= uint32(gb) {
		dr = dr + mh
		gc = mi
		pv = int64(uint64(py)>>(uint(pz)%64)) & 1
		pw = int64(uint64(px) >> (uint(pz) % 64))
		goto fz
	}
	rv = *(*int32)(unsafe.Add(a, uint32(f9)))
	if rv != 0 {
		goto fA
	}
	mj = f9 - 4
	if uint32(mj) <= uint32(N) {
		goto fB
	}
	gd = cb
	ge = mj
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ge)))
	if rx != 0 {
		cc = gd
		goto aN
	}
	mk = gd - 1
	ml = ge - 4
	if uint32(N) < uint32(ml) {
		gd = mk
		ge = ml
		goto fC
	}
	cc = mk
aN:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = cc
	cd = cc
	ce = cc
aM:
	mm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if mm == cd {
		goto fD
	}
	if cd-mm < 0 {
		X = dq
		goto r
	}
aO:
	ds = N
	gh = ga
	pA = 0
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	ss = int64(*(*uint32)(unsafe.Add(a, uint32(gh))))
	pB = sr - (pA + ss)
	*(*uint32)(unsafe.Add(a, uint32(ds))) = uint32(pB)
	mr = 4
	ms = gh + mr
	if uint32(ms) <= uint32(gb) {
		ds = ds + mr
		gh = ms
		pA = int64(uint64(pB)>>32) & 1
		goto fE
	}
	mt = dq + 1
	mu = N + ce<<2
	ry = *(*int32)(unsafe.Add(a, uint32(mu)))
	if ry != 0 {
		X = mt
		goto r
	}
	mv = mu - 4
	if uint32(mv) <= uint32(N) {
		gk = ce
		goto aP
	}
	gi = mv
	gj = ce
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = *(*int32)(unsafe.Add(a, uint32(gi)))
	if rz != 0 {
		gk = gj
		goto aP
	}
	mw = gj - 1
	mx = gi - 4
	if uint32(N) < uint32(mx) {
		gi = mx
		gj = mw
		goto fF
	}
	gk = mw
aP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = gk
	X = mt
r:
	my = 16
	mz = d + my
	rA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(k+my)))
	mB = rA - mA
	if mB != 0 {
		cf = mB
		goto aQ
	}
	mC = d + 20
	mD = mA << 2
	gl = mD + k + 16
	mE = mC + mD
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = mE - 4
	mF = *(*int32)(unsafe.Add(a, uint32(gm)))
	mG = *(*int32)(unsafe.Add(a, uint32(gl)))
	if mF != mG {
		goto fH
	}
	if uint32(mC) < uint32(gm) {
		gl = gl - 4
		mE = gm
		goto fG
	}
	cf = 0
aQ:
	m.StepsLeft = b - 1
	cg = Fn8388(m, c, e)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		ag = e
		ah = c
		ai = d
		aj = k
		goto e
	}
	rB = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	if rB != 0 {
		goto fI
	}
	rC = *(*int32)(unsafe.Add(a, uint32(mz)))
	mI = *(*int32)(unsafe.Add(a, uint32(cg+16)))
	mJ = rC - mI
	if mJ != 0 {
		aE = mJ
		goto I
	}
	mK = d + 20
	mL = mI << 2
	gn = mL + cg + 16
	mM = mK + mL
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = mM - 4
	mN = *(*int32)(unsafe.Add(a, uint32(gp)))
	mO = *(*int32)(unsafe.Add(a, uint32(gn)))
	if mN != mO {
		goto fK
	}
	if uint32(mK) < uint32(gp) {
		gn = gn - 4
		mM = gp
		goto fJ
	}
	aE = 0
I:
	t = X + 48
	m.StepsLeft = b - 1
	Fn9834(m, cg)
	a = m.M
	b = m.StepsLeft
	rD = base.B2i32(ao == 1)
	if ao == 1 {
		goto aR
	}
	if aE|l8 != 0 {
		goto aR
	}
	if t == 57 {
		gP = d
		goto G
	}
	if 0 < cf {
		goto fL
	}
	mQ = t
fM:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(mQ)
	A = e
	O = y + 1
	P = c
	Q = d
	B = k
	R = x
	goto c
ew:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = int32(1) << (uint(f1) % 32)
	*(*int32)(unsafe.Add(a, uint32(s+4))) = f1
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 0
	goto ex
ey:
	ag = 0
	ah = c
	ai = p
	aj = ae
	goto e
aw:
	lN = *(*int32)(unsafe.Add(a, uint32(s+4)))
	f4 = dn + 1
	lO = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if lO < f4 {
		goto fN
	}
	do = lN
fO:
	m.StepsLeft = b - 1
	aD = Fn9833(m, int32(int64(int32(4)<<(uint(do)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = int32(1) << (uint(do) % 32)
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = do
	lU = 0
	f5 = aD + 20
	f6 = f3
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = lV<<1 | lU
	lW = 4
	lX = f5 + lW
	f7 = int32(uint32(lV) >> 31)
	lY = f6 + lW
	if uint32(lY) < uint32(dn<<2+f3) {
		lU = f7
		f5 = lX
		f6 = lY
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(lX))) = f7
	if f7 != 0 {
		goto fR
	}
	lZ = dn + 0
fS:
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = lZ
	m.StepsLeft = b - 1
	Fn9834(m, s)
	a = m.M
	b = m.StepsLeft
	dp = aD
	goto ax
fN:
	lP = lO
	lQ = lN
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = 1
	lS = lQ + lR
	lT = lP << (uint(lR) % 32)
	if lT < f4 {
		lP = lT
		lQ = lS
		goto fT
	}
	do = lS
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn9834(m, s)
	a = m.M
	b = m.StepsLeft
	dp = 0
	goto ax
fR:
	lZ = f4
	goto fS
fA:
	rw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cd = rw
	ce = cb
	goto aM
fB:
	cc = cb
	goto aN
fD:
	mn = cd << 2
	mo = N + mn
	gf = c + mn + 16
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = mo - 4
	mp = *(*int32)(unsafe.Add(a, uint32(gg)))
	mq = *(*int32)(unsafe.Add(a, uint32(gf)))
	if mp != mq {
		goto fV
	}
	if uint32(N) < uint32(gg) {
		mo = gg
		gf = gf - 4
		goto fU
	}
	goto aO
fV:
	if uint32(mq) <= uint32(mp) {
		goto aO
	}
	X = dq
	goto r
fH:
	if uint32(mF) < uint32(mG) {
		goto fW
	}
	mH = 1
fX:
	cf = mH
	goto aQ
fW:
	mH = -1
	goto fX
fI:
	aE = 1
	goto I
fK:
	if uint32(mN) < uint32(mO) {
		goto fY
	}
	mP = 1
fZ:
	aE = mP
	goto I
fY:
	mP = -1
	goto fZ
aR:
	if 0 <= cf {
		goto f0
	}
f1:
	rE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if rE == 0 {
		goto f2
	}
	if aE <= 0 {
		aM = d
		aN = t
		goto f
	}
f3:
	dt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gq = d + 20
	rG = *(*int32)(unsafe.Add(a, uint32(gq)))
	if rG != 0 {
		goto aS
	}
	if 2 <= dt {
		goto aS
	}
	u = d
aT:
	if u == 0 {
		bi = e
		bj = c
		bk = k
		goto j
	}
	m4 = 16
	gv = *(*int32)(unsafe.Add(a, uint32(u+m4)))
	m5 = c + m4
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	if gv != m6 {
		goto eT
	}
	dv = gv << 2
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(dv+u+16)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m5+dv)))
	if m7 != m8 {
		goto f5
	}
	m9 = dv - 4
	if uint32(u+20) < uint32(u+m9+20) {
		dv = m9
		goto f4
	}
	if X&1 == 0 {
		aM = u
		aN = t
		goto f
	}
	goto H
fL:
	mQ = X + 49
	goto fM
aU:
	if 0 < aE {
		goto f6
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(t)
	na = y + 1
	if f8 == aA {
		bg = e
		af = d
		bh = k
		cn = na
		of = t
		goto aA
	}
	nb = 1
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bc <= nb {
		goto f7
	}
	gw = bc
f8:
	nc = gw & 3
	nd = d + 20
	cy = base.I64_extend_i32_s(int32(10))
	pC = base.I64_extend_i32_s(int32(0))
	if 4 <= bc {
		goto f9
	}
	nl = nd
	pI = pC
ga:
	dw = nl
	nm = nc
	pJ = pI
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sx = int64(*(*uint32)(unsafe.Add(a, uint32(dw))))
	pK = sx*cy + pJ
	*(*uint32)(unsafe.Add(a, uint32(dw))) = uint32(pK)
	pL = int64(uint64(pK) >> 32)
	nn = nm - 1
	if nn != 0 {
		dw = dw + 4
		nm = nn
		pJ = pL
		goto gb
	}
	g1 = pL
gc:
	if g1 == 0 {
		goto gd
	}
	rI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bc < rI {
		goto ge
	}
	no = 4
	rJ = *(*int32)(unsafe.Add(a, uint32(d+no)))
	gx = rJ + 1
	m.StepsLeft = b - 1
	ch = Fn9833(m, int32(int64(no<<(uint(gx)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto gf
	}
	np = 8
	*(*int32)(unsafe.Add(a, uint32(ch+np))) = int32(1) << (uint(gx) % 32)
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = gx
	nq = ch + 12
	*(*int64)(unsafe.Add(a, uint32(nq))) = 0
	rK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gy = rK<<2 + np
	if gy == 0 {
		goto aV
	}
	if gy == 0 {
		goto aV
	}
	base.MemoryCopy(m, nq, d+12, gy)
aV:
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	dx = ch
gg:
	*(*uint32)(unsafe.Add(a, uint32(dx+bc<<2+20))) = uint32(g1)
	*(*int32)(unsafe.Add(a, uint32(dx+16))) = bc + 1
	aH = dx
aW:
	if aH == 0 {
		bi = e
		bj = c
		bk = k
		goto j
	}
	if e == k {
		goto gh
	}
	nH = 1
	be = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if be <= nH {
		goto gi
	}
	gC = be
gj:
	nI = gC & 3
	nJ = k + 20
	cA = base.I64_extend_i32_s(int32(10))
	pW = base.I64_extend_i32_s(int32(0))
	if 4 <= be {
		goto gk
	}
	nR = nJ
	p2 = pW
gl:
	dA = nR
	nS = nI
	p3 = p2
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = int64(*(*uint32)(unsafe.Add(a, uint32(dA))))
	p4 = sH*cA + p3
	*(*uint32)(unsafe.Add(a, uint32(dA))) = uint32(p4)
	p5 = int64(uint64(p4) >> 32)
	nT = nS - 1
	if nT != 0 {
		dA = dA + 4
		nS = nT
		p3 = p5
		goto gm
	}
	g5 = p5
gn:
	if g5 == 0 {
		goto gp
	}
	rO = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be < rO {
		goto gq
	}
	nU = 4
	rP = *(*int32)(unsafe.Add(a, uint32(k+nU)))
	gD = rP + 1
	m.StepsLeft = b - 1
	ck = Fn9833(m, int32(int64(nU<<(uint(gD)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto gr
	}
	nV = 8
	*(*int32)(unsafe.Add(a, uint32(ck+nV))) = int32(1) << (uint(gD) % 32)
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = gD
	nW = ck + 12
	*(*int64)(unsafe.Add(a, uint32(nW))) = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	gE = rQ<<2 + nV
	if gE == 0 {
		goto aX
	}
	if gE == 0 {
		goto aX
	}
	base.MemoryCopy(m, nW, k+12, gE)
aX:
	m.StepsLeft = b - 1
	Fn9834(m, k)
	a = m.M
	b = m.StepsLeft
	dB = ck
gs:
	*(*uint32)(unsafe.Add(a, uint32(dB+be<<2+20))) = uint32(g5)
	*(*int32)(unsafe.Add(a, uint32(dB+16))) = be + 1
	cl = dB
aY:
	if cl == 0 {
		goto gt
	}
	nX = 1
	bf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bf <= nX {
		goto gu
	}
	gF = bf
gv:
	nY = gF & 3
	nZ = e + 20
	cB = base.I64_extend_i32_s(int32(10))
	p6 = base.I64_extend_i32_s(int32(0))
	if 4 <= bf {
		goto gw
	}
	n7 = nZ
	qc = p6
gx:
	dC = n7
	n8 = nY
	qd = qc
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sM = int64(*(*uint32)(unsafe.Add(a, uint32(dC))))
	qe = sM*cB + qd
	*(*uint32)(unsafe.Add(a, uint32(dC))) = uint32(qe)
	qf = int64(uint64(qe) >> 32)
	n9 = n8 - 1
	if n9 != 0 {
		dC = dC + 4
		n8 = n9
		qd = qf
		goto gy
	}
	g7 = qf
gz:
	if g7 == 0 {
		goto gA
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bf < rR {
		goto gB
	}
	oa = 4
	rS = *(*int32)(unsafe.Add(a, uint32(e+oa)))
	gG = rS + 1
	m.StepsLeft = b - 1
	cm = Fn9833(m, int32(int64(oa<<(uint(gG)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto gC
	}
	ob = 8
	*(*int32)(unsafe.Add(a, uint32(cm+ob))) = int32(1) << (uint(gG) % 32)
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = gG
	oc = cm + 12
	*(*int64)(unsafe.Add(a, uint32(oc))) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	gH = rT<<2 + ob
	if gH == 0 {
		goto aZ
	}
	if gH == 0 {
		goto aZ
	}
	base.MemoryCopy(m, oc, e+12, gH)
aZ:
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	dD = cm
gD:
	*(*uint32)(unsafe.Add(a, uint32(dD+bf<<2+20))) = uint32(g7)
	*(*int32)(unsafe.Add(a, uint32(dD+16))) = bf + 1
	dE = dD
a0:
	if dE != 0 {
		od = dE
		oe = cl
		goto a1
	}
	ag = 0
	ah = c
	ai = aH
	aj = cl
	goto e
f0:
	if ao == 1 {
		goto aU
	}
	if cf|l8 != 0 {
		goto aU
	}
	goto f1
f2:
	if aE <= 0 {
		aM = d
		aN = t
		goto f
	}
	rF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if 1 < rF {
		goto f3
	}
	aM = d
	aN = t
	goto f
aS:
	mR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gr = dt + 1
	mS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if mS < gr {
		goto gE
	}
	du = mR
gF:
	m.StepsLeft = b - 1
	aF = Fn9833(m, int32(int64(int32(4)<<(uint(du)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = int32(1) << (uint(du) % 32)
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = du
	mY = 0
	gs = aF + 20
	gt = gq
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = mZ<<1 | mY
	m0 = 4
	m1 = gs + m0
	gu = int32(uint32(mZ) >> 31)
	m2 = gt + m0
	if uint32(m2) < uint32(dt<<2+gq) {
		mY = gu
		gs = m1
		gt = m2
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(m1))) = gu
	if gu != 0 {
		goto gI
	}
	m3 = dt + 0
gJ:
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = m3
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	u = aF
	goto aT
gE:
	mT = mS
	mU = mR
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = 1
	mW = mU + mV
	mX = mT << (uint(mV) % 32)
	if mX < gr {
		mT = mX
		mU = mW
		goto gK
	}
	du = mW
	goto gF
gG:
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto aT
gI:
	m3 = gr
	goto gJ
f5:
	if uint32(m8) <= uint32(m7) {
		goto H
	}
	aM = u
	aN = t
	goto f
f6:
	if t == 57 {
		gP = d
		goto G
	}
	rH = X + 49
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(rH)
	A = e
	O = y + 1
	P = c
	Q = d
	B = k
	R = x
	goto c
f7:
	gw = nb
	goto f8
f9:
	ne = gw & 2147483644
	aG = nd
	pD = pC
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	st = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	pE = st*cy + pD
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(pE)
	nf = 4
	ng = aG + nf
	su = int64(*(*uint32)(unsafe.Add(a, uint32(ng))))
	dW = 32
	pF = su*cy + int64(uint64(pE)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(ng))) = uint32(pF)
	nh = aG + 8
	sv = int64(*(*uint32)(unsafe.Add(a, uint32(nh))))
	pG = sv*cy + int64(uint64(pF)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(nh))) = uint32(pG)
	ni = aG + 12
	sw = int64(*(*uint32)(unsafe.Add(a, uint32(ni))))
	pH = sw*cy + int64(uint64(pG)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(ni))) = uint32(pH)
	g0 = int64(uint64(pH) >> (uint(dW) % 64))
	nj = aG + 16
	nk = ne - nf
	if nk != 0 {
		ne = nk
		aG = nj
		pD = g0
		goto gL
	}
	if nc == 0 {
		g1 = g0
		goto gc
	}
	nl = nj
	pI = g0
	goto ga
gd:
	aH = d
	goto aW
ge:
	dx = d
	goto gg
gf:
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto aW
a1:
	e = od
	d = aH
	k = oe
	y = na
	f8 = f8 + 1
	goto fy
gh:
	nr = 1
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bd <= nr {
		goto gM
	}
	gz = bd
gN:
	ns = gz & 3
	nt = e + 20
	cz = base.I64_extend_i32_s(int32(10))
	pM = base.I64_extend_i32_s(int32(0))
	if 4 <= bd {
		goto gO
	}
	nB = nt
	pS = pM
gP:
	dy = nB
	nC = ns
	pT = pS
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = int64(*(*uint32)(unsafe.Add(a, uint32(dy))))
	pU = sC*cz + pT
	*(*uint32)(unsafe.Add(a, uint32(dy))) = uint32(pU)
	pV = int64(uint64(pU) >> 32)
	nD = nC - 1
	if nD != 0 {
		dy = dy + 4
		nC = nD
		pT = pV
		goto gQ
	}
	g3 = pV
gR:
	if g3 == 0 {
		goto gS
	}
	rL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bd < rL {
		goto gT
	}
	nE = 4
	rM = *(*int32)(unsafe.Add(a, uint32(e+nE)))
	gA = rM + 1
	m.StepsLeft = b - 1
	ci = Fn9833(m, int32(int64(nE<<(uint(gA)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto gU
	}
	nF = 8
	*(*int32)(unsafe.Add(a, uint32(ci+nF))) = int32(1) << (uint(gA) % 32)
	*(*int32)(unsafe.Add(a, uint32(ci+4))) = gA
	nG = ci + 12
	*(*int64)(unsafe.Add(a, uint32(nG))) = 0
	rN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	gB = rN<<2 + nF
	if gB == 0 {
		goto a2
	}
	if gB == 0 {
		goto a2
	}
	base.MemoryCopy(m, nG, e+12, gB)
a2:
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	dz = ci
gV:
	*(*uint32)(unsafe.Add(a, uint32(dz+bd<<2+20))) = uint32(g3)
	*(*int32)(unsafe.Add(a, uint32(dz+16))) = bd + 1
	cj = dz
a3:
	if cj == 0 {
		oC = aH
		goto at
	}
	od = cj
	oe = cj
	goto a1
gM:
	gz = nr
	goto gN
gO:
	nu = gz & 2147483644
	aI = nt
	pN = pM
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	pO = sy*cz + pN
	*(*uint32)(unsafe.Add(a, uint32(aI))) = uint32(pO)
	nv = 4
	nw = aI + nv
	sz = int64(*(*uint32)(unsafe.Add(a, uint32(nw))))
	dX = 32
	pP = sz*cz + int64(uint64(pO)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(nw))) = uint32(pP)
	nx = aI + 8
	sA = int64(*(*uint32)(unsafe.Add(a, uint32(nx))))
	pQ = sA*cz + int64(uint64(pP)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(nx))) = uint32(pQ)
	ny = aI + 12
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(ny))))
	pR = sB*cz + int64(uint64(pQ)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(ny))) = uint32(pR)
	g2 = int64(uint64(pR) >> (uint(dX) % 64))
	nz = aI + 16
	nA = nu - nv
	if nA != 0 {
		nu = nA
		aI = nz
		pN = g2
		goto gW
	}
	if ns == 0 {
		g3 = g2
		goto gR
	}
	nB = nz
	pS = g2
	goto gP
gS:
	cj = e
	goto a3
gT:
	dz = e
	goto gV
gU:
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	cj = 0
	goto a3
gi:
	gC = nH
	goto gj
gk:
	nK = gC & 2147483644
	aJ = nJ
	pX = pW
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = int64(*(*uint32)(unsafe.Add(a, uint32(aJ))))
	pY = sD*cA + pX
	*(*uint32)(unsafe.Add(a, uint32(aJ))) = uint32(pY)
	nL = 4
	nM = aJ + nL
	sE = int64(*(*uint32)(unsafe.Add(a, uint32(nM))))
	dY = 32
	pZ = sE*cA + int64(uint64(pY)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nM))) = uint32(pZ)
	nN = aJ + 8
	sF = int64(*(*uint32)(unsafe.Add(a, uint32(nN))))
	p0 = sF*cA + int64(uint64(pZ)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nN))) = uint32(p0)
	nO = aJ + 12
	sG = int64(*(*uint32)(unsafe.Add(a, uint32(nO))))
	p1 = sG*cA + int64(uint64(p0)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nO))) = uint32(p1)
	g4 = int64(uint64(p1) >> (uint(dY) % 64))
	nP = aJ + 16
	nQ = nK - nL
	if nQ != 0 {
		nK = nQ
		aJ = nP
		pX = g4
		goto gX
	}
	if nI == 0 {
		g5 = g4
		goto gn
	}
	nR = nP
	p2 = g4
	goto gl
gp:
	cl = k
	goto aY
gq:
	dB = k
	goto gs
gr:
	m.StepsLeft = b - 1
	Fn9834(m, k)
	a = m.M
	b = m.StepsLeft
	cl = 0
	goto aY
gt:
	ag = e
	ah = c
	ai = aH
	aj = 0
	goto e
gu:
	gF = nX
	goto gv
gw:
	n0 = gF & 2147483644
	aK = nZ
	p7 = p6
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	p8 = sI*cB + p7
	*(*uint32)(unsafe.Add(a, uint32(aK))) = uint32(p8)
	n1 = 4
	n2 = aK + n1
	sJ = int64(*(*uint32)(unsafe.Add(a, uint32(n2))))
	dZ = 32
	p9 = sJ*cB + int64(uint64(p8)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n2))) = uint32(p9)
	n3 = aK + 8
	sK = int64(*(*uint32)(unsafe.Add(a, uint32(n3))))
	qa = sK*cB + int64(uint64(p9)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n3))) = uint32(qa)
	n4 = aK + 12
	sL = int64(*(*uint32)(unsafe.Add(a, uint32(n4))))
	qb = sL*cB + int64(uint64(qa)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n4))) = uint32(qb)
	g6 = int64(uint64(qb) >> (uint(dZ) % 64))
	n5 = aK + 16
	n6 = n0 - n1
	if n6 != 0 {
		n0 = n6
		aK = n5
		p7 = g6
		goto gY
	}
	if nY == 0 {
		g7 = g6
		goto gz
	}
	n7 = n5
	qc = g6
	goto gx
gA:
	dE = e
	goto a0
gB:
	dD = e
	goto gD
gC:
	m.StepsLeft = b - 1
	Fn9834(m, e)
	a = m.M
	b = m.StepsLeft
	dE = 0
	goto a0
aB:
	og = *(*int32)(unsafe.Add(a, uint32(af+4)))
	gJ = dF + 1
	oh = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if oh < gJ {
		goto gZ
	}
	dG = og
g0:
	m.StepsLeft = b - 1
	aL = Fn9833(m, int32(int64(int32(4)<<(uint(dG)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(aL+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = int32(1) << (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = dG
	on = 0
	gK = aL + 20
	gL = gI
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = oo<<1 | on
	op = 4
	oq = gK + op
	gM = int32(uint32(oo) >> 31)
	or = gL + op
	if uint32(or) < uint32(dF<<2+gI) {
		on = gM
		gK = oq
		gL = or
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(oq))) = gM
	if gM != 0 {
		goto g3
	}
	os = dF + 0
g4:
	*(*int32)(unsafe.Add(a, uint32(aL+16))) = os
	m.StepsLeft = b - 1
	Fn9834(m, af)
	a = m.M
	b = m.StepsLeft
	z = aL
	goto aC
gZ:
	oi = oh
	oj = og
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = 1
	ol = oj + ok
	om = oi << (uint(ok) % 32)
	if om < gJ {
		oi = om
		oj = ol
		goto g5
	}
	dG = ol
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn9834(m, af)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto aC
g3:
	os = gJ
	goto g4
eU:
	dH = gN << 2
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = *(*int32)(unsafe.Add(a, uint32(dH+z+16)))
	ox = *(*int32)(unsafe.Add(a, uint32(ou+dH)))
	if ow != ox {
		goto g7
	}
	oy = dH - 4
	if uint32(z+20) < uint32(z+oy+20) {
		dH = oy
		goto g6
	}
	if of&1 != 0 {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
	goto aD
g7:
	if uint32(ox) <= uint32(ow) {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
	goto aD
eS:
	oA = 0
	if cK&base.B2i32(gR&1 == oA) == oA {
		goto g8
	}
g9:
	A = co
	O = dJ
	P = c
	Q = cp
	B = cq
	R = x
	goto c
g8:
	oB = 1
	rY = gR + oB
	*(*uint8)(unsafe.Add(a, uint32(dJ-oB))) = uint8(rY)
	goto g9
bN:
	m.StepsLeft = b - 1
	Fn9834(m, cr)
	a = m.M
	b = m.StepsLeft
	goto bO
bH:
	aP = dN
	aQ = 0
	aR = h
	goto d
bE:
	m.StepsLeft = b - 1
	Fn9834(m, P)
	a = m.M
	b = m.StepsLeft
	goto bF
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, nh, ni, nj, nk, nl, P, nm, nn, no, np, nq, nr, ns, nt, nu int32
	var nv, nw, nx, ny, x, W, e, d, hU, hV, hW, hX, ew, D, E, F int32
	var G, nz, nA, nB, nC, nD, nE, nF, f, nG, nH, hY, ex, c, nI, hZ int32
	var cE, aS, h0, nJ, cF, nK, h1, nL, cG, H, cH, K, nM, cI, nN, nO int32
	var ey, ez, nP, h2, nQ, cJ, nR, eA, nS, bo, aw, nT, nU, nV, ax, eB int32
	var nW, h3, nX, h4, cK, X, ay, nY, eC, nZ, n0, n1, n2, n3, bp, n4 int32
	var n5, n6, n7, n8, bq, az, cL, h5, eD, n9, oa, ob, oc, od, oe, of int32
	var eE, og, oh, h6, Q, oi, h7, oj, h8, eF, ok, ol, eG, h9, om, cM int32
	var on, eH, ia, oo, op, eI, oq, or, ib, os, eJ, ot, ic, id, ie, ig int32
	var ou, ih, ii, ij, ov, ow, ox, oy, oz, oA, br, oB, oC, oD, ik, il int32
	var oE, cN, oF, cO, oG, oH, eK, eL, oI, oJ, oK, oL, oM, oN, im, oO int32
	var oP, cP, eM, oQ, oR, oS, oT, oU, oV, oW, oX, in, oY, oZ, io, o0 int32
	var o1, o2, o3, o4, o5, o6, ip, o7, o8, o9, iq, pa, eN, pb, cQ, pc int32
	var pd, eO, pe, pf, bs, cR, pg, cS, ph, pi, pj, pk, pl, bt, pm, pn int32
	var po, pp, pq, eP, cT, ir, eQ, is, pr, ps, pt, pu, pv, pw, px, eR int32
	var py, it, eS, eT, eU, pz, iu, pA, pB, aT, pC, iv, pD, pE, iw, eV int32
	var pF, ix, pG, pH, iy, iz, iA, pI, pJ, pK, pL, pM, pN, bu, pO, pP int32
	var pQ, iB, pR, cU, pS, iC, pT, pU, pV, pW, pX, eW, pY, pZ, p0, eX int32
	var eY, iD, p1, p2, p3, p4, p5, p6, p7, eZ, p8, p9, bv, qa, cV, cW int32
	var qb, iE, qc, qd, iF, qe, cX, qf, e0, qg, qh, iG, qi, iH, iI, qj int32
	var qk, ql, qm, qn, qo, e1, qp, qq, qr, iJ, qs, e2, qt, iK, iL, iM int32
	var iN, qu, qv, y, bw, aU, aI, qw, cY, qx, qy, qz, qA, qB, qC, e3 int32
	var qD, qE, qF, cZ, c0, e4, qG, qH, qI, qJ, qK, qL, qM, e5, qN, iO int32
	var e6, qO, qP, qQ, qR, qS, e7, qT, qU, qV, aJ, aV, iP, qW, qX, qY int32
	var qZ, q0, q1, q2, iQ, q3, e8, q4, e9, iR, iS, iT, iU, iV, iW, iX int32
	var c1, fa, q5, iY, iZ, q6, q7, i0, q8, q9, ra, rb, rc, rd, re, rf int32
	var fb, rg, rh, ri, i1, rj, fc, rk, rl, rm, rn, i2, i3, ro, i4, rp int32
	var i5, i6, rq, rr, rs, rt, ru, rv, fd, rw, rx, ry, rz, rA, fe, rB int32
	var i7, i8, c2, aW, bx, rC, rD, rE, rF, i9, rG, c3, rH, c4, rI, rJ int32
	var rK, rL, rM, by, rN, rO, rP, rQ, rR, ff, c5, ja, fg, jb, rS, rT int32
	var rU, rV, rW, rX, rY, fh, rZ, jc, fi, fj, fk, r0, jd, r1, r2, aX int32
	var r3, je, r4, r5, jf, fl, r6, jg, r7, r8, jh, ji, jj, r9, sa, sb int32
	var sc, sd, se, bz, sf, sg, sh, jk, si, L, sj, fm, jl, Y, jm, ae int32
	var af, jn, ag, jo, Z, R, sk, jp, fn, aY, sl, sm, sn, jq, jr, so int32
	var bA, aK, sp, js, sq, jt, sr, ss, ju, jv, st, su, jw, c6, sv, jx int32
	var sw, sx, sy, sz, sA, fo, sB, sC, sD, fp, bB, fq, sE, sF, sG, sH int32
	var sI, sJ, sK, fr, sL, sM, c7, sN, jy, jz, sO, sP, c8, sQ, sR, fs int32
	var sS, sT, jA, sU, jB, sV, jC, jD, jE, sW, sX, sY, sZ, s0, s1, ft int32
	var s2, s3, s4, jF, s5, jG, s6, s7, s8, bC, s9, jH, ta, tb, tc, td int32
	var te, fu, tf, tg, th, fv, fw, jI, ti, tj, tk, tl, tm, tn, to, fx int32
	var tp, tq, bD, tr, c9, da, ts, jJ, tt, tu, jK, tv, db, tw, fy, tx int32
	var ty, jL, tz, jM, jN, tA, tB, tC, tD, tE, tF, fz, tG, tH, tI, jO int32
	var tJ, fA, tK, dc, aL, fB, tL, jP, bE, dd, tM, tN, tO, tP, tQ, tR int32
	var tS, tT, tU, de, tV, tW, tX, tY, tZ, t0, t1, t2, jQ, jR, t3, t4 int32
	var jS, t5, t6, t7, t8, t9, ua, jT, ub, uc, ud, ue, uf, jU, ug, jV int32
	var bF, uh, df, ui, fC, bG, uj, fD, jW, uk, ul, fE, jX, um, un, fF int32
	var jY, uo, up, jZ, dg, uq, fG, fH, aZ, bH, ur, j0, us, j1, ut, uu int32
	var uv, uw, ux, fI, uy, uz, uA, fJ, bI, fK, uB, uC, uD, uE, uF, uG int32
	var uH, fL, uI, uJ, dh, uK, j2, j3, uL, uM, di, uN, uO, fM, uP, uQ int32
	var j4, uR, j5, uS, j6, j7, j8, uT, uU, uV, uW, uX, uY, fN, uZ, u0 int32
	var u1, j9, u2, fO, u3, fP, u4, u5, u6, u7, u8, fQ, u9, va, vb, fR int32
	var ap, ka, vc, vd, ve, vf, vg, vh, vi, fS, vj, vk, fT, kb, dj, vl int32
	var vm, vn, kc, vo, vp, fU, vq, dk, vr, vs, kd, vt, ke, vu, kf, kg int32
	var vv, vw, vx, vy, vz, vA, fV, vB, vC, vD, kh, vE, ki, vF, kj, fW int32
	var fX, fY, vG, kk, fZ, f0, f1, f2, f3, f4, f5, f6, f7, vH, vI, dl int32
	var vJ, vK, vL, S, f8, f9, bJ, aM, z, aa, A, B, C, vM, kl, vN int32
	var bK, v, vO, km, vP, vQ, bL, kn, ab, ga, vR, dm, vS, vT, vU, vV int32
	var vW, gb, vX, vY, vZ, aA, bM, ko, v0, v1, v2, v3, v4, v5, v6, gc int32
	var v7, a0, v8, v9, kp, kq, kr, dn, do, wa, gd, ks, wb, kt, wc, wd int32
	var we, ku, wf, kv, wg, dp, dq, wh, kw, wi, wj, kx, ky, kz, wk, wl int32
	var wm, wn, wo, wp, ge, wq, wr, ws, kA, wt, T, wu, kB, dr, wv, kC int32
	var ww, kD, ds, wx, gf, wy, wz, wA, wB, wC, bN, wD, wE, wF, wG, wH int32
	var bO, aB, dt, kE, gg, wI, wJ, wK, wL, wM, wN, wO, gh, wP, wQ, kF int32
	var U, wR, kG, wS, kH, gi, wT, wU, gj, kI, wV, du, wW, gk, kJ, wX int32
	var wY, gl, wZ, w0, kK, w1, gm, w2, kL, kM, kN, kO, w3, kP, kQ, kR int32
	var w4, w5, w6, w7, w8, w9, bP, xa, xb, xc, kS, xd, aC, xe, dv, xf int32
	var xg, gn, gp, xh, xi, xj, xk, xl, xm, kT, xn, xo, dw, gq, xp, xq int32
	var xr, xs, xt, xu, xv, xw, kU, xx, xy, kV, xz, xA, xB, xC, xD, xE int32
	var xF, kW, xG, xH, xI, kX, xJ, gr, xK, dx, xL, xM, gs, xN, xO, bQ int32
	var dy, xP, dz, xQ, xR, xS, xT, xU, bR, xV, xW, xX, xY, xZ, gt, dA int32
	var kY, gu, kZ, x0, x1, x2, x3, x4, x5, x6, gv, x7, k0, gw, gx, gy int32
	var x8, k1, x9, ya, a1, yb, k2, yc, yd, k3, gz, ye, k4, yf, yg, k5 int32
	var k6, k7, yh, yi, yj, yk, yl, ym, bS, yn, yo, yp, k8, yq, dB, yr int32
	var k9, ys, yt, yu, yv, yw, gA, yx, yy, yz, gB, gC, la, yA, yB, yC int32
	var yD, yE, yF, yG, gD, yH, yI, bT, yJ, dC, dD, yK, lb, yL, yM, lc int32
	var yN, dE, yO, gE, yP, yQ, ld, yR, le, lf, yS, yT, yU, yV, yW, yX int32
	var gF, yY, yZ, y0, lg, y1, gG, y2, N, aN, bU, y3, lh, y4, bV, aq int32
	var y5, li, y6, y7, y8, y9, za, a2, zb, zc, zd, ze, zf, zg, I, bW int32
	var bX, lj, bY, O, zh, zi, zj, zk, zl, zm, zn, ac, zo, a3, zp, zq int32
	var lk, ll, dF, bZ, gH, zr, b0, lm, gI, gJ, gK, zs, ln, zt, zu, lo int32
	var gL, zv, lp, lq, zw, lr, ls, b1, dG, zx, lt, gM, zy, lu, lv, dH int32
	var gN, ad, zz, gO, zA, zB, zC, zD, zE, b2, zF, zG, zH, zI, zJ, gP int32
	var gQ, dI, lw, lx, zK, zL, zM, zN, zO, zP, zQ, ly, zR, zS, gR, lz int32
	var zT, zU, zV, gS, gT, zW, lA, zX, zY, lB, zZ, z0, z1, z2, z3, z4 int32
	var z5, b3, z6, z7, z8, lC, lD, z9, w, Aa, lE, Ab, Ac, gU, gV, ao int32
	var b4, dJ, Ad, gW, gX, Ae, Af, gY, Ag, lF, gZ, b5, dK, Ah, g0, g1 int32
	var Ai, Aj, g2, Ak, lG, g3, b6, dL, Al, g4, g5, Am, An, g6, Ao, lH int32
	var g7, ar, aD, Ap, Aq, Ar, As, lI, g8, a4, aO, At, Au, Av, Aw, Ax int32
	var Ay, lJ, Az, lK, lL, dM, b7, AA, AB, AC, a5, AD, AE, AF, AG, AH int32
	var AI, AJ, AK, AL, g9, AM, AN, AO, AP, AQ, AR, AS, AT, lM, AU, AV int32
	var AW, AX, AY, AZ, A0, lN, A1, A2, A3, A4, A5, A6, A7, b8, dN, dO int32
	var dP, dQ, dR, A8, A9, Ba, ah, ai, aj, ak, al, am, an, Bb, Bc, Bd int32
	var Be, Bf, Bg, a6, Bh, Bi, Bj, lO, Bk, aE, Bl, dS, Bm, ha, hb, Bn int32
	var Bo, hc, Bp, lP, hd, dT, he, a7, Bq, hf, hg, Br, Bs, hh, Bt, lQ int32
	var Bu, b9, a8, Bv, Bw, Bx, aP, By, lR, dU, Bz, BA, BB, BC, lS, dV int32
	var hi, ca, cb, cc, cd, BD, BE, BF, ce, hj, cf, BG, dW, BH, BI, BJ int32
	var BK, BL, cg, BM, BN, BO, BP, BQ, hk, dX, lT, hl, lU, BR, BS, BT int32
	var BU, BV, BW, BX, hm, BY, lV, hn, ho, hp, BZ, lW, B0, B1, a9, B2 int32
	var lX, B3, B4, lY, hq, B5, lZ, B6, B7, l4, l5, l6, B8, B9, Ca, Cb int32
	var Cc, Cd, ch, Ce, Cf, Cg, l7, Ch, dY, Ci, l8, Cj, Ck, Cl, Cm, Cn int32
	var hr, Co, Cp, Cq, hs, ht, l9, Cr, Cs, Ct, Cu, Cv, Cw, Cx, hu, Cy int32
	var Cz, ci, CA, dZ, d0, CB, ma, CC, CD, mb, CE, d1, CF, hv, CG, CH int32
	var mc, CI, md, me, CJ, CK, CL, CM, CN, CO, hw, CP, CQ, CR, mf, CS int32
	var hx, CT, ba, mg, bb, aF, d2, as, bc, bd, be, bf, bg, bh, bi, bj int32
	var CU, mh, CV, CW, CX, cj, d3, CY, d4, CZ, C0, C1, C2, C3, ck, C4 int32
	var C5, C6, C7, C8, hy, d5, mi, hz, mj, C9, Da, Db, Dc, Dd, De, Df int32
	var hA, Dg, mk, hB, hC, hD, Dh, ml, Di, Dj, bk, Dk, mm, Dl, Dm, mn int32
	var hE, Dn, mo, Do, Dp, mp, mq, mr, Dq, Dr, Ds, Dt, Du, Dv, cl, Dw int32
	var Dx, Dy, ms, Dz, d6, DA, mt, DB, DC, DD, DE, DF, hF, DG, DH, DI int32
	var hG, hH, mu, DJ, DK, DL, DM, DN, DO, DP, hI, DQ, DR, cm, DS, d7 int32
	var d8, DT, mv, DU, DV, mw, DW, d9, DX, hJ, DY, DZ, mx, D0, my, mz int32
	var D1, D2, D3, D4, D5, D6, hK, D7, D8, D9, mA, Ea, mB, mC, mD, mE int32
	var hL, hM, mF, mG, mH, mI, mJ, mK, mL, mM, mN, Eb, cn, hN, at, co int32
	var bl, au, cp, cq, cr, cs, ct, cu, cv, cw, Ec, Ed, ea, Ee, Ef, Eg int32
	var Eh, Ei, Ej, mO, Ek, El, eb, hO, Em, En, Eo, Ep, Eq, Er, Es, Et int32
	var mP, Eu, Ev, mQ, Ew, Ex, Ey, Ez, EA, EB, EC, mR, ED, EE, EF, mS int32
	var EG, hP, EH, ec, EI, EJ, EK, mT, mU, mV, mW, mX, hQ, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, EL, EM, m6, bm, m7, cx, cy, cz, ed, aQ, m8 int32
	var ee, ef, eg, eh, ei, ej, EN, m9, EO, ek, cA, EP, EQ, ER, aR, ES int32
	var na, hR, ET, EU, EV, EW, nb, nc, av, hS, el, em, cB, bn, en, eo int32
	var ep, eq, er, es, et, eu, EX, ev, EY, EZ, E0, E1, E2, E3, E4, E5 int32
	var E6, E7, E8, E9, hT, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, nd, Fi, Fj int32
	var Fk, Fl, Fm, Fn, Fo, ne, Fp, Fq, Fr, Fs, Ft, Fu, Fv, aG, aH, Fw int32
	var nf, cC, cD, Fx, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, Fy, Fz, FA, FB, FC, FD, V, FE, FF, FG int32
	var FH, ng, FI int64
	J = 0
	nh = m.G1
	if nh == 2 {
		goto az
	}
	x = l0
	W = l1
	e = l2
	d = l3
	hU = J
	hV = J
	hW = J
	hX = J
	ew = J
	D = J
	E = J
	F = J
	G = J
aA:
	nz = m.G1
	if nz == 2 {
		goto aB
	}
	f = J
aC:
	nG = m.G1
	if nG == 0 {
		goto aD
	}
	ex = hU
	c = hV
aE:
	nI = m.G1
	if nI == 0 {
		goto aF
	}
	cG = ex
	H = hW
	cH = hX
	K = ew
aG:
	nM = m.G1
	if nM == 0 {
		goto aH
	}
	cI = cG
aI:
	nN = m.G1
	if nN == 0 {
		goto aJ
	}
	ez = cI
aK:
	nP = m.G1
	h2 = 0
	if base.B2i32(nP == h2)|base.B2i32(f == h2) != 0 {
		goto aL
	}
aM:
	cJ = ez
i:
	nR = m.G1
	if nR != 0 {
		goto aN
	}
	eA = H
aO:
	nS = m.G1
	if nS == 0 {
		goto aP
	}
	cK = W
	X = eA
	ay = cH
aQ:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(f == 1) != 0 {
		goto aR
	}
	cN = cK
aS:
	oF = m.G1
	if oF == 0 {
		goto aT
	}
	cO = cN
aU:
	oG = m.G1
	if oG == 0 {
		goto aV
	}
	eL = cO
aW:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(f == 2) != 0 {
		goto aX
	}
	eN = eL
aY:
	pb = m.G1
	if pb == 0 {
		goto aZ
	}
	cQ = eN
a0:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(f == 3) != 0 {
		goto a1
	}
a2:
	eO = cQ
n:
	pe = m.G1
	if pe == 0 {
		goto a3
	}
	bs = x
	cR = eO
a4:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(f == 4) != 0 {
		goto a5
	}
	cU = cR
a6:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	e2 = bs
a8:
	qt = m.G1
	if qt == 0 {
		goto a9
	}
	iK = e2
	iL = cU
	iM = X
	iN = ay
ba:
	qu = m.G1
	if qu == 0 {
		goto bb
	}
bc:
	y = iK
	bw = iL
	aU = iM
	aI = iN
d:
	qw = m.G1
	if qw != 0 {
		goto bd
	}
	cY = c + 124
be:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(f == 6) != 0 {
		goto bf
	}
bg:
	rA = m.G1
	if rA == 0 {
		goto bh
	}
	c2 = cY
	aW = aU
	bx = aI
bi:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(f == 7) != 0 {
		goto bj
	}
bk:
	rE = m.G1
	if rE == 0 {
		goto bl
	}
	c3 = c2
bm:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(f == 8) != 0 {
		goto bn
	}
	L = K
bo:
	sj = m.G1
	if sj == 0 {
		goto bp
	}
	jl = aW
	Y = D
	jm = E
	ae = F
	af = G
bq:
	jn = c3
	ag = jl
	jo = H
	Z = bx
	R = jm
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sk = m.G1
	if sk == 0 {
		goto bs
	}
	fn = jn
	aY = jo
bt:
	sl = m.G1
	if sl == 0 {
		goto bu
	}
	bA = fn
	aK = aY
bv:
	sp = m.G1
	if bA != 0 {
		goto bw
	}
	js = 1
bx:
	if js != 0 {
		goto by
	}
	jv = bA
bz:
	st = m.G1
	if st == 0 {
		goto bA
	}
	c6 = jv
bB:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(f == 10) != 0 {
		goto bC
	}
	jG = c6
bD:
	s6 = m.G1
	if s6 == 0 {
		goto bE
	}
	bC = jG
bF:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(f == 11) != 0 {
		goto bG
	}
	fA = ag
bH:
	tK = m.G1
	if tK == 0 {
		mC = y
		mD = bC
		mE = e
		hL = d
		hM = fA
		mF = c
		mG = f
		mH = aK
		mI = Z
		mJ = L
		mK = Y
		mL = R
		mM = ae
		mN = af
		goto bI
	}
	dc = bC
	aL = fA
	fB = aK
o:
	tL = m.G1
	if tL == 0 {
		goto bJ
	}
	bE = dc
	dd = fB
bK:
	tM = m.G1
	if tM|dd == 0 {
		bF = bE >> 1
		goto bL
	}
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(f == 12) != 0 {
		goto bM
	}
	jV = bE
bN:
	bF = jV
bL:
	uh = m.G1
	if uh == 0 {
		goto bO
	}
	aZ = bF
	bH = dd
bP:
	ur = m.G1
	if bH != 0 {
		goto bQ
	}
	j0 = 1
bR:
	if j0 != 0 {
		goto bS
	}
	fW = aZ
	fX = bH
	fY = R
bT:
	vG = m.G1
	if vG == 0 {
		goto bU
	}
	kk = y
	fZ = fW
	f0 = aL
	f1 = fX
	f2 = Z
	f3 = L
	f4 = Y
	f5 = fY
	f6 = ae
	f7 = af
bV:
	vH = m.G1
	if vH == 0 {
		goto bW
	}
	dl = kk
bX:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(f == 15) != 0 {
		goto bY
	}
bZ:
	vL = m.G1
	if vL == 0 {
		goto b0
	}
	S = dl
	f8 = fZ
	f9 = f0
	bJ = f1
	aM = f2
	z = f3
	aa = f4
	A = f5
	B = f6
	C = f7
p:
	vM = m.G1
	if vM == 0 {
		goto b1
	}
	bK = f8
	v = f9
b2:
	vO = m.G1
	if vO == 0 {
		goto b3
	}
	ab = bK
	ga = bJ
b4:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(f == 16) != 0 {
		goto b5
	}
	T = aM
b6:
	wu = m.G1
	if wu == 0 {
		goto b7
	}
	dr = ga
b8:
	wv = m.G1
	if wv == 0 {
		goto b9
	}
	ds = dr
ca:
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(f == 17) != 0 {
		goto cb
	}
	aC = ds
cc:
	xe = m.G1
	if xe == 0 {
		goto cd
	}
	dv = S
ce:
	xf = m.G1
	if xf == 0 {
		goto cf
	}
	gp = dv
cg:
	xh = m.G1
	if base.B2i32(xh == 0)|base.B2i32(f == 18) != 0 {
		goto ch
	}
	gr = gp
ci:
	xK = m.G1
	if xK == 0 {
		goto cj
	}
	dx = gr
ck:
	xL = m.G1
	if base.B2i32(xL == 0)|base.B2i32(f == 19) != 0 {
		goto cl
	}
cm:
	gs = dx
q:
	xN = m.G1
	if xN == 0 {
		goto cn
	}
	bQ = gs
	dy = ab
co:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(f == 20) != 0 {
		goto cp
	}
	dB = dy
cq:
	yr = m.G1
	if base.B2i32(yr == 0)|base.B2i32(f == 21) != 0 {
		goto cr
	}
	gG = bQ
cs:
	y2 = m.G1
	if y2 == 0 {
		goto ct
	}
	N = gG
	aN = dB
	bU = aC
e:
	y3 = m.G1
	if y3 == 0 {
		goto cu
	}
	bV = bU
	aq = aa
cv:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(f == 22) != 0 {
		goto cw
	}
	aE = T
cx:
	Bl = m.G1
	if Bl == 0 {
		goto cy
	}
	dS = aN
cz:
	Bm = m.G1
	if Bm == 0 {
		goto cA
	}
	hb = dS
cB:
	Bn = m.G1
	if base.B2i32(Bn == 0)|base.B2i32(f == 23) != 0 {
		goto cC
	}
cD:
	hc = hb
r:
	Bp = m.G1
	if Bp == 0 {
		goto cE
	}
	dT = hc
	he = bV
	a7 = aE
cF:
	Bq = m.G1
	if Bq == 0 {
		goto cG
	}
	hg = dT
cH:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(f == 24) != 0 {
		goto cI
	}
cJ:
	hh = hg
s:
	Bt = m.G1
	if Bt == 0 {
		goto cK
	}
	b9 = hh
	a8 = he
cL:
	Bv = m.G1
	if base.B2i32(Bv == 0)|base.B2i32(f == 25) != 0 {
		goto cM
	}
	aP = a7
cN:
	By = m.G1
	if By == 0 {
		goto cO
	}
	dU = e
cP:
	Bz = m.G1
	if base.B2i32(Bz == 0)|base.B2i32(f == 26) != 0 {
		goto cQ
	}
cR:
	BB = m.G1
	if BB == 0 {
		goto cS
	}
	dV = N
	hi = b9
	ca = dU
	cb = a8
	cc = aP
	cd = aq
t:
	BD = m.G1
	if BD == 0 {
		goto cT
	}
	ce = dV
	hj = hi
	cf = v
cU:
	BG = m.G1
	if base.B2i32(BG == 0)|base.B2i32(f == 27) != 0 {
		goto cV
	}
	dY = hj
cW:
	Ci = m.G1
	if base.B2i32(Ci == 0)|base.B2i32(f == 28) != 0 {
		goto cX
	}
	hx = ce
cY:
	CT = m.G1
	if CT == 0 {
		goto cZ
	}
	ba = hx
	mg = dY
	bb = ca
	aF = d
	d2 = cf
	as = c
	bc = f
	bd = cb
	be = cc
	bf = z
	bg = cd
	bh = A
	bi = B
	bj = C
c0:
	CU = m.G1
	if CU == 0 {
		goto c1
	}
	cj = mg
	d3 = d2
c2:
	CY = m.G1
	if base.B2i32(CY == 0)|base.B2i32(bc == 29) != 0 {
		goto c3
	}
	d6 = d3
c4:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(bc == 30) != 0 {
		goto c5
	}
	mB = d6
c6:
	mC = ba
	mD = cj
	mE = bb
	hL = aF
	hM = mB
	mF = as
	mG = bc
	mH = bd
	mI = be
	mJ = bf
	mK = bg
	mL = bh
	mM = bi
	mN = bj
bI:
	Eb = m.G1
	if Eb == 0 {
		goto c7
	}
c8:
	cn = mC
	hN = mD
	at = mE
	co = hL
	bl = hM
	au = mF
	cp = mG
	cq = mH
	cr = mI
	cs = mJ
	ct = mK
	cu = mL
	cv = mM
	cw = mN
u:
	Ec = m.G1
	if Ec == 0 {
		goto c9
	}
	ea = hN
da:
	Ee = m.G1
	if base.B2i32(Ee == 0)|base.B2i32(cp == 31) != 0 {
		goto db
	}
	hP = cn
dc:
	EH = m.G1
	if EH == 0 {
		goto dd
	}
	ec = hP
de:
	EI = m.G1
	if base.B2i32(EI == 0)|base.B2i32(cp == 32) != 0 {
		goto df
	}
dg:
	EK = m.G1
	if EK == 0 {
		goto dh
	}
	mT = ec
	mU = ea
	mV = at
	mW = co
	mX = bl
	hQ = au
	mY = cp
	mZ = cq
	m0 = cr
	m1 = cs
	m2 = ct
	m3 = cu
	m4 = cv
	m5 = cw
di:
	EL = m.G1
	if EL != 0 {
		goto dj
	}
	EM = *(*int32)(unsafe.Add(a, uint32(hQ)+148))
	m6 = EM
dk:
	bm = mT
	m7 = mU
	cx = mV
	cy = mW
	cz = hQ
	ed = mY
	aQ = mZ
	m8 = m0
	ee = m1
	ef = m2
	eg = m3
	eh = m4
	ei = m5
	ej = m6
dl:
	EN = m.G1
	if EN == 0 {
		goto dm
	}
	ek = m7
	cA = m8
dn:
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(ed == 33) != 0 {
		goto do
	}
	aR = ej
dp:
	ES = m.G1
	if ES == 0 {
		goto dq
	}
	hR = ek
dr:
	ET = m.G1
	if base.B2i32(ET == 0)|base.B2i32(ed == 34) != 0 {
		goto ds
	}
dt:
	EV = m.G1
	if EV == 0 {
		goto du
	}
	nc = hR
dv:
	av = bm
	hS = nc
	el = cx
	em = cy
	cB = aR
	bn = cz
	en = ed
	eo = aQ
	ep = cA
	eq = ee
	er = ef
	es = eg
	et = eh
	eu = ei
v:
	EX = m.G1
	if EX != 0 {
		goto dw
	}
	ev = base.B2i32(av == 0)
dx:
	EY = m.G1
	if EY == 0 {
		goto dy
	}
dz:
	E0 = m.G1
	if base.B2i32(E0 == 0)|base.B2i32(en == 35) != 0 {
		goto dA
	}
f:
	E2 = m.G1
	if base.B2i32(E2 == 0)|base.B2i32(en == 36) != 0 {
		goto dB
	}
dC:
	Fv = m.G1
	if Fv == 0 {
		goto dD
	}
	aG = cB
	aH = bn
c:
	Fw = m.G1
	if Fw != 0 {
		goto dE
	}
	nf = 0
dF:
	cC = nf
	cD = aH
g:
	Fx = m.G1
	if Fx == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 52
	nl = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(P)))
	nn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	no = *(*int32)(unsafe.Add(a, uint32(P)+12))
	np = *(*int32)(unsafe.Add(a, uint32(P)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(P)+20))
	nr = *(*int32)(unsafe.Add(a, uint32(P)+24))
	ns = *(*int32)(unsafe.Add(a, uint32(P)+28))
	nt = *(*int32)(unsafe.Add(a, uint32(P)+32))
	nu = *(*int32)(unsafe.Add(a, uint32(P)+36))
	nv = *(*int32)(unsafe.Add(a, uint32(P)+40))
	nw = *(*int32)(unsafe.Add(a, uint32(P)+44))
	nx = *(*int32)(unsafe.Add(a, uint32(P)+48))
	ny = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = nm
	W = ny
	e = nn
	d = no
	hU = np
	hV = nq
	hW = nr
	hX = ns
	ew = nt
	D = nu
	E = nv
	F = nw
	G = nx
	goto aA
a:
	Fy = m.G2
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	*(*int32)(unsafe.Add(a, uint32(Fz))) = u
	FA = m.G2
	FB = m.G2
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	*(*int32)(unsafe.Add(a, uint32(FA))) = FC + 4
	FD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(FD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = t
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG + 52
	m.StepsLeft = b
	return 0
aB:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 4
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	f = nF
	goto aC
aD:
	nH = m.G0
	hY = nH - 160
	m.G0 = hY
	ex = x
	c = hY
	goto aE
aF:
	hZ = ex
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(hZ+20)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	h0 = base.B2i32(aS == 3)
	if aS == 3 {
		goto dI
	}
	switch aS - 1 {
	case 0, 1:
		S = x
		f8 = W
		f9 = cE
		bJ = h0
		aM = aS
		z = ew
		aa = D
		A = E
		B = F
		C = G
		goto p
	default:
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	nK = base.B2i32(cF == 0)
	if cF == 0 {
		S = x
		f8 = W
		f9 = nK
		bJ = h0
		aM = aS
		z = cF
		aa = D
		A = E
		B = F
		C = G
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	cG = nL
	H = h1
	cH = aS
	K = cF
	goto aG
dI:
	nJ = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	hZ = nJ
	goto dH
aH:
	if cG != 0 {
		kk = x
		fZ = W
		f0 = cG
		f1 = H
		f2 = cH
		f3 = K
		f4 = D
		f5 = E
		f6 = F
		f7 = G
		goto bV
	}
	cI = base.B2i32(W == 10)
	goto aI
aJ:
	if cI != 0 {
		cJ = cI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = W
	nO = base.B2i32(W == 0)
	if W == 0 {
		cJ = nO
		goto i
	}
	ey = W & 3
	if ey != 0 {
		cJ = ey
		goto i
	}
	ez = ey
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4436(m, x, W)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		g = x
		h = W
		i = e
		j = d
		k = ez
		l = c
		n = H
		o = cH
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 0
		goto a
	}
	goto aM
aN:
	eA = cJ
	goto aO
aP:
	bo = eA
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	nT = base.B2i32(aw == 3)
	if aw == 3 {
		goto dK
	}
	if aw == 2 {
		iK = x
		iL = nT
		iM = bo
		iN = aw
		goto ba
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(eB)
	nW = base.B2i32(ax == eB)
	if ax == eB {
		y = x
		bw = nW
		aU = ax
		aI = aw
		goto d
	}
	h3 = ax & 3
	if h3 != 0 {
		y = x
		bw = h3
		aU = ax
		aI = aw
		goto d
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	h4 = nX & 1
	if h4 != 0 {
		y = x
		bw = h4
		aU = ax
		aI = aw
		goto d
	}
	cK = c + 143
	X = ax
	ay = aw
	goto aQ
dK:
	nU = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU+20)))
	bo = nV
	goto dJ
aR:
	eC = 0
	nZ = m.G1
	if nZ == 2 {
		goto dL
	}
	bq = X
	az = e
	cL = cK
	h5 = eC
	eD = eC
dM:
	n9 = m.G1
	if n9 == 2 {
		goto dN
	}
	eE = eC
dO:
	og = m.G1
	if og == 0 {
		goto dP
	}
	Q = h5
dQ:
	oi = m.G1
	if az != 0 {
		goto dR
	}
	h7 = 1
dS:
	if h7 != 0 {
		goto dT
	}
	cM = bq
dU:
	on = m.G1
	if on == 0 {
		goto dV
	}
	eI = eD
dW:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(eE == 1) != 0 {
		goto dX
	}
	eJ = cM
dY:
	ot = m.G1
	if ot != 0 {
		goto dZ
	}
	if eJ == 0 {
		goto w
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+28)))
	if ic != 0 {
		goto x
	}
	id = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if id == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = id
	FH = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(az+4))) = FH
x:
	if cL == 0 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(ic)
w:
	ie = base.B2i32(eJ == 0)
d0:
	ig = ie
d1:
	ou = m.G1
	if ou == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	il = 1
	oE = m.G1
	if oE == il {
		g = x
		h = cK
		i = e
		j = d
		k = X
		l = c
		n = H
		o = ay
		p = K
		q = D
		r = E
		s = F
		t = G
		u = il
		goto a
	}
	cN = ik
	goto aS
dL:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 20
	n3 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(n3)))
	n4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	n5 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	n7 = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	n8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = n4
	az = n8
	cL = n5
	h5 = n6
	eD = n7
	goto dM
z:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = ij
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ih
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = ii
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 20
	ik = 0
	goto y
dN:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 4
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	eE = of
	goto dO
dP:
	oh = m.G0
	h6 = oh - 32
	m.G0 = h6
	Q = h6
	goto dQ
dR:
	h7 = oi
	goto dS
dT:
	oj = m.G1
	h8 = 0
	if base.B2i32(oj == h8)|base.B2i32(eE == h8) != 0 {
		goto d3
	}
	eG = bq
d4:
	h9 = 0
	om = m.G1
	if om == h9 {
		ig = base.B2i32(eG == h9)
		goto d1
	}
	cM = eG
	goto dU
d3:
	eF = 0
	m.StepsLeft = b - 1
	ok = Fn6629(m, bq, 3693, eF, eF)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		ih = bq
		ii = eD
		ij = eF
		goto z
	}
	eG = ok
	goto d4
dV:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = eH
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(eH)
	*(*uint16)(unsafe.Add(a, uint32(Q)+30)) = uint16(eH)
	ia = 12
	oo = *(*int32)(unsafe.Add(a, uint32(az+ia)))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = oo
	op = int32(*(*uint8)(unsafe.Add(a, uint32(az+17))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+29)) = uint8(op)
	eI = Q + ia
	goto dW
dX:
	m.StepsLeft = b - 1
	or = Fn6629(m, cM, 3693, eI, 0)
	a = m.M
	b = m.StepsLeft
	ib = 1
	os = m.G1
	if os == ib {
		ih = cM
		ii = eI
		ij = ib
		goto z
	}
	eJ = or
	goto dY
dZ:
	ie = az
	goto d0
d2:
	m.G0 = Q + 32
	ik = ig
	goto y
aT:
	if cN != 0 {
		y = x
		bw = cN
		aU = X
		aI = ay
		goto d
	}
	cO = base.B2i32(e == 0)
	goto aU
aV:
	if cO != 0 {
		eO = cO
		goto n
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	eK = oH & 1
	if eK != 0 {
		eO = eK
		goto n
	}
	eL = eK
	goto aW
aX:
	oJ = m.G1
	if oJ == 2 {
		goto d5
	}
	cP = X
	eM = e
d6:
	oQ = m.G1
	oR = m.G1
	if oR == 2 {
		goto d7
	}
	in = 0
d8:
	if base.B2i32(oQ == 0)|base.B2i32(in == 0) != 0 {
		goto d9
	}
	io = cP
ea:
	o0 = m.G1
	if o0 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pa = m.G1
	if pa == 1 {
		g = x
		h = eL
		i = e
		j = d
		k = X
		l = c
		n = H
		o = ay
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 2
		goto a
	}
	eN = iq
	goto aY
d5:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 8
	oN = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(oN)))
	oO = *(*int32)(unsafe.Add(a, uint32(im)))
	oP = *(*int32)(unsafe.Add(a, uint32(im)+4))
	cP = oO
	eM = oP
	goto d6
ec:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = 0
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = cP
	*(*int32)(unsafe.Add(a, uint32(ip)+4)) = eM
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 8
	iq = 0
	goto A
d7:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	in = oX
	goto d8
d9:
	m.StepsLeft = b - 1
	oY = Fn6624(m, cP, eM)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		goto ec
	}
	io = oY
	goto ea
eb:
	iq = io
	goto A
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eN
	cQ = c + 112
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6626(m, e, 16974797, cQ)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		g = x
		h = cQ
		i = e
		j = d
		k = X
		l = c
		n = H
		o = ay
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 3
		goto a
	}
	goto a2
a3:
	if d == 0 {
		aG = X
		aH = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = x
	pf = *(*int32)(unsafe.Add(a, _consts[60]))
	bs = pf
	cR = c + 96
	goto a4
a5:
	cS = 0
	ph = m.G1
	if ph == 2 {
		goto ed
	}
	eP = 16995371
	cT = cR
	ir = cS
	eQ = cS
	is = cS
ee:
	pr = m.G1
	if pr == 2 {
		goto ef
	}
	eR = cS
eg:
	py = m.G1
	if py == 0 {
		goto eh
	}
	eT = ir
	eU = is
ei:
	pz = m.G1
	iu = 0
	if base.B2i32(pz == iu)|base.B2i32(eR == iu) != 0 {
		goto ej
	}
	aT = eT
ek:
	pC = m.G1
	if pC == 0 {
		goto el
	}
	eV = eQ
em:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(eR == 1) != 0 {
		goto en
	}
eo:
	pH = m.G1
	if pH == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pR = m.G1
	if pR == 1 {
		g = bs
		h = cR
		i = e
		j = d
		k = X
		l = c
		n = H
		o = ay
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 4
		goto a
	}
	cU = iB
	goto a6
ed:
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk - 20
	pl = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(pl)))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)))
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	po = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	pq = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eP = pm
	cT = pq
	ir = pn
	eQ = po
	is = pp
	goto ee
C:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = iA
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = eP
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = iy
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = eU
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 20
	iB = 0
	goto B
ef:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	eR = px
	goto eg
eh:
	it = m.G0
	eS = it - 16
	m.G0 = eS
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = cT
	eT = it
	eU = eS
	goto ei
ej:
	m.StepsLeft = b - 1
	pA = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		iy = eT
		iz = eQ
		iA = 0
		goto C
	}
	aT = pA
	goto ek
el:
	iv = aT + 16
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if pD&32 != 0 {
		goto eq
	}
	iw = iv
er:
	eV = iw
	goto em
eq:
	pE = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = pE
	goto er
en:
	m.StepsLeft = b - 1
	Fn7414(m, aT, eV, eP, cT)
	a = m.M
	b = m.StepsLeft
	ix = 1
	pG = m.G1
	if pG == ix {
		iy = aT
		iz = eV
		iA = ix
		goto C
	}
	goto eo
ep:
	m.G0 = eU + 16
	iB = aT
	goto B
a7:
	iC = 0
	pT = m.G1
	if pT == 2 {
		goto es
	}
	eX = bs
	eY = cU
	iD = iC
et:
	p1 = m.G1
	if p1 == 2 {
		goto eu
	}
	eZ = iC
ev:
	p8 = m.G1
	if p8 == 0 {
		goto ew
	}
	cV = eY
	cW = iD
ex:
	qb = m.G1
	iE = 0
	if base.B2i32(qb == iE)|base.B2i32(eZ == iE) != 0 {
		goto ey
	}
	iF = cV
ez:
	qe = m.G1
	if qe != 0 {
		goto eA
	}
	cX = cW + 8
eB:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(eZ == 1) != 0 {
		goto eC
	}
	iG = cX
eD:
	qi = m.G1
	if qi == 0 {
		goto eE
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qs = m.G1
	if qs == 1 {
		g = bs
		h = cU
		i = e
		j = d
		k = X
		l = c
		n = H
		o = ay
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 5
		goto a
	}
	e2 = iJ
	goto a8
es:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 12
	pX = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(eW)))
	pZ = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = pY
	eY = p0
	iD = pZ
	goto et
E:
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = iI
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn + 4
	qo = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = eX
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = iH
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = cW
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr + 12
	iJ = 0
	goto D
eu:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 4
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	eZ = p7
	goto ev
ew:
	p9 = m.G0
	bv = p9 - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = eY
	qa = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = qa
	cV = bv + 8
	cW = bv
	goto ex
ey:
	m.StepsLeft = b - 1
	qc = Fn7575(m, cV)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		iH = cV
		iI = 0
		goto E
	}
	iF = qc
	goto ez
eA:
	cX = iF
	goto eB
eC:
	e0 = 1
	m.StepsLeft = b - 1
	qg = Fn6056(m, e0, cX, eX)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == e0 {
		iH = cX
		iI = e0
		goto E
	}
	iG = qg
	goto eD
eE:
	m.G0 = cW + 16
	iJ = iG
	goto D
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	aG = X
	aH = c
	goto c
bb:
	qv = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(qv)
	goto bc
bd:
	cY = bw
	goto be
bf:
	qy = m.G1
	if qy == 2 {
		goto eF
	}
	cZ = cY
	c0 = K
	e4 = J
eG:
	qG = m.G1
	if qG == 2 {
		goto eH
	}
	e5 = J
eI:
	qN = m.G1
	iO = 0
	if base.B2i32(qN == iO)|base.B2i32(e5 == iO) != 0 {
		goto eJ
	}
	fc = e4
eK:
	rk = m.G1
	rl = m.G1
	if rl != 0 {
		goto eL
	}
	rm = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(rm+86))))
	i2 = base.B2i32(rn&1 == 0)
eM:
	if i2 != 0 {
		goto eN
	}
	i3 = 1
eO:
	if i3 != 0 {
		goto eP
	}
F:
	rz = m.G1
	if rz == 1 {
		g = y
		h = cY
		i = e
		j = d
		k = aU
		l = c
		n = H
		o = aI
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 6
		goto a
	}
	goto bg
eF:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 12
	qC = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(qC)))
	qD = *(*int32)(unsafe.Add(a, uint32(e3)))
	qE = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	cZ = qD
	c0 = qF
	e4 = qE
	goto eG
G:
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = i6
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 4
	rv = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cZ
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = i5
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry + 12
	goto F
eH:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 4
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	e5 = qM
	goto eI
eJ:
	e6 = 0
	qO = m.G1
	if qO == 2 {
		goto eQ
	}
	aJ = cZ
	aV = e6
	iP = e6
eR:
	qW = m.G1
	if qW == 2 {
		goto eS
	}
	iQ = e6
eT:
	q3 = m.G1
	if q3 == 0 {
		goto eU
	}
	e8 = iP
eV:
	q4 = m.G1
	if q4 == 0 {
		goto eW
	}
	c1 = aV
	fa = e8
eX:
	q5 = m.G1
	iY = 0
	if base.B2i32(q5 == iY)|base.B2i32(iQ == iY) != 0 {
		goto eY
	}
	i0 = c1
eZ:
	q8 = m.G1
	if q8 == 0 {
		goto e0
	}
H:
	q9 = m.G1
	if q9 == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	rj = m.G1
	if rj == 1 {
		i5 = e4
		i6 = 0
		goto G
	}
	fc = i1
	goto eK
eQ:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 12
	qS = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(e7)))
	qU = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	aJ = qT
	aV = qU
	iP = qV
	goto eR
e2:
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = 0
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 4
	rf = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aJ
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = fa
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 12
	i1 = 0
	goto I
eS:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	iQ = q2
	goto eT
eU:
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = ng
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ng
	e8 = base.B2i32(aV <= 0)
	goto eV
eW:
	if e8 != 0 {
		goto H
	}
	e9 = 2
	iR = 3
	iS = int32(uint32(aV) >> (uint(iR) % 32))
	iT = iS | int32(uint32(int32(uint32(aV)>>(uint(e9)%32))|aV|iS)>>(uint(e9)%32))
	iU = 4
	iV = iT | int32(uint32(iT)>>(uint(iU)%32))
	iW = iV | int32(uint32(iV)>>8)
	iX = (iW|int32(uint32(iW)>>16))<<(uint(e9)%32) + iU
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iX
	c1 = iX << (uint(iR) % 32)
	fa = aJ + 12
	goto eX
eY:
	iZ = 1
	m.StepsLeft = b - 1
	q6 = Fn4444(m, iZ, c1)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == iZ {
		goto e2
	}
	i0 = q6
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(fa))) = i0
	goto H
e1:
	i1 = aJ
	goto I
eL:
	i2 = fc
	goto eM
eN:
	i3 = rk
	goto eO
eP:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(e5 == 1) != 0 {
		goto e3
	}
e4:
	goto F
e3:
	m.StepsLeft = b - 1
	Fn5650(m, c0, 0, cZ)
	a = m.M
	b = m.StepsLeft
	i4 = 1
	rp = m.G1
	if rp == i4 {
		i5 = fc
		i6 = i4
		goto G
	}
	goto e4
bh:
	fe = 0
	rB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	i7 = base.B2i32(fe < rB)
	if i7 == fe {
		bm = y
		m7 = i7
		cx = e
		cy = d
		cz = c
		ed = f
		aQ = H
		m8 = aI
		ee = K
		ef = D
		eg = E
		eh = F
		ei = G
		ej = fe
		goto dl
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = i8
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	c2 = c + 124
	aW = c + 144
	bx = i8
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn7947(m, c2, 4740, aW)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		g = y
		h = c2
		i = e
		j = d
		k = aW
		l = c
		n = H
		o = bx
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 7
		goto a
	}
	goto bk
bl:
	rF = *(*int32)(unsafe.Add(a, uint32(c+136)))
	m.StepsLeft = b - 1
	Fn4510(m, rF)
	a = m.M
	b = m.StepsLeft
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	rG = base.B2i32(i9 == 0)
	if i9 == 0 {
		ba = y
		mg = rG
		bb = e
		aF = d
		d2 = aW
		as = c
		bc = f
		bd = H
		be = bx
		bf = K
		bg = D
		bh = E
		bi = F
		bj = G
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16882298
	c3 = c + 80
	goto bm
bn:
	c4 = 0
	rI = m.G1
	if rI == 2 {
		goto e5
	}
	ff = 16809424
	c5 = c3
	ja = c4
	fg = c4
	jb = c4
e6:
	rS = m.G1
	if rS == 2 {
		goto e7
	}
	fh = c4
e8:
	rZ = m.G1
	if rZ == 0 {
		goto e9
	}
	fj = ja
	fk = jb
fa:
	r0 = m.G1
	jd = 0
	if base.B2i32(r0 == jd)|base.B2i32(fh == jd) != 0 {
		goto fb
	}
	aX = fj
fc:
	r3 = m.G1
	if r3 == 0 {
		goto fd
	}
	fl = fg
fe:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(fh == 1) != 0 {
		goto ff
	}
fg:
	r8 = m.G1
	if r8 == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	si = m.G1
	if si == 1 {
		g = y
		h = c3
		i = e
		j = d
		k = aW
		l = c
		n = H
		o = bx
		p = K
		q = D
		r = E
		s = F
		t = G
		u = 8
		goto a
	}
	L = jk
	goto bo
e5:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 20
	rM = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(by)))
	rO = *(*int32)(unsafe.Add(a, uint32(by)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(by)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	rR = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ff = rN
	c5 = rR
	ja = rO
	fg = rP
	jb = rQ
	goto e6
K:
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = jj
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 4
	se = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ff
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = jh
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ji
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = fk
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh + 20
	jk = 0
	goto J
e7:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	fh = rY
	goto e8
e9:
	jc = m.G0
	fi = jc - 16
	m.G0 = fi
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = c5
	fj = jc
	fk = fi
	goto fa
fb:
	m.StepsLeft = b - 1
	r1 = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		jh = fj
		ji = fg
		jj = 0
		goto K
	}
	aX = r1
	goto fc
fd:
	je = aX + 16
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if r4&32 != 0 {
		goto fi
	}
	jf = je
fj:
	fl = jf
	goto fe
fi:
	r5 = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = r5
	goto fj
ff:
	m.StepsLeft = b - 1
	Fn7414(m, aX, fl, ff, c5)
	a = m.M
	b = m.StepsLeft
	jg = 1
	r7 = m.G1
	if r7 == jg {
		jh = aX
		ji = fl
		jj = jg
		goto K
	}
	goto fg
fh:
	m.G0 = fk + 16
	jk = aX
	goto J
bp:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jl = 0
	Y = fm + 12
	jm = 16975098
	ae = fm
	af = fm + 20
	goto bq
bs:
	jp = *(*int32)(unsafe.Add(a, uint32(ae)))
	fn = jp & 8192
	aY = jp
	goto bt
bu:
	if fn == 0 {
		goto fk
	}
	jq = base.B2i32(uint32(ag) < uint32(int32(uint32(aY)>>15)&127))
	if uint32(ag) < uint32(int32(uint32(aY)>>15)&127) {
		dc = Y
		aL = ag
		fB = jq
		goto o
	}
	jr = jq
fl:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bA = base.B2i32(so != 44)
	aK = jr
	goto bv
fk:
	sm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if sm <= ag {
		jr = aY
		goto fl
	}
	sn = *(*int32)(unsafe.Add(a, uint32(af)))
	dc = sn
	aL = ag
	fB = aY
	goto o
bw:
	js = sp
	goto bx
by:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(f == 9) != 0 {
		goto fm
	}
	ju = bA
fn:
	jv = ju
	goto bz
fm:
	jt = 1
	m.StepsLeft = b - 1
	sr = Fn7534(m, L, 16975013, jt)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == jt {
		g = y
		h = bA
		i = e
		j = d
		k = ag
		l = c
		n = aK
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 9
		goto a
	}
	ju = sr
	goto fn
bA:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if su&1 != 0 {
		goto fo
	}
	jw = 16956827
fp:
	c6 = jw
	goto bB
fo:
	jw = 16956771
	goto fp
bC:
	jx = 0
	sw = m.G1
	if sw == 2 {
		goto fq
	}
	fp = L
	bB = c6
	fq = jx
fr:
	sE = m.G1
	if sE == 2 {
		goto fs
	}
	fr = jx
ft:
	sL = m.G1
	if sL == 0 {
		goto fu
	}
	c7 = fp
fv:
	sN = m.G1
	jy = 0
	if base.B2i32(sN == jy)|base.B2i32(fr == jy) != 0 {
		goto fw
	}
fx:
	sP = m.G1
	if sP == 0 {
		goto fy
	}
	c8 = c7
fz:
	sQ = m.G1
	if sQ == 0 {
		goto fA
	}
	fs = fq
fB:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(fr == 1) != 0 {
		goto fC
	}
	jB = c8
fD:
	sV = m.G1
	if sV == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	s5 = m.G1
	if s5 == 1 {
		g = y
		h = c6
		i = e
		j = d
		k = ag
		l = c
		n = aK
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 10
		goto a
	}
	jG = jF
	goto bD
fq:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 12
	sA = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = *(*int32)(unsafe.Add(a, uint32(fo)))
	sC = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	fp = sB
	bB = sC
	fq = sD
	goto fr
M:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = jE
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = jC
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ft)+8)) = jD
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 12
	jF = 0
	goto L
fs:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 4
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	fr = sK
	goto ft
fu:
	if bB != 0 {
		c8 = fp
		goto fz
	}
	sM = *(*int32)(unsafe.Add(a, _consts[50]))
	c7 = sM
	goto fv
fw:
	jz = 0
	m.StepsLeft = b - 1
	Fn3962(m, c7, 16845058, jz)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		jC = c7
		jD = fq
		jE = jz
		goto M
	}
	goto fx
fy:
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	m.StepsLeft = b - 1
	sR = Fn9825(m, bB)
	a = m.M
	b = m.StepsLeft
	fs = sR
	goto fB
fC:
	m.StepsLeft = b - 1
	sT = Fn7534(m, c8, bB, fs)
	a = m.M
	b = m.StepsLeft
	jA = 1
	sU = m.G1
	if sU == jA {
		jC = c8
		jD = fs
		jE = jA
		goto M
	}
	jB = sT
	goto fD
fE:
	jF = jB
	goto L
bE:
	s7 = base.B2i32(d == 0)
	if d == 0 {
		cn = y
		hN = s7
		at = e
		co = d
		bl = ag
		au = c
		cp = f
		cq = aK
		cr = Z
		cs = L
		ct = Y
		cu = R
		cv = ae
		cw = af
		goto u
	}
	s8 = *(*int32)(unsafe.Add(a, _consts[60]))
	bC = s8
	goto bF
bG:
	jH = 0
	ta = m.G1
	if ta == 2 {
		goto fF
	}
	fv = bC
	fw = L
	jI = jH
fG:
	ti = m.G1
	if ti == 2 {
		goto fH
	}
	fx = jH
fI:
	tp = m.G1
	if tp == 0 {
		goto fJ
	}
	c9 = fw
	da = jI
fK:
	ts = m.G1
	jJ = 0
	if base.B2i32(ts == jJ)|base.B2i32(fx == jJ) != 0 {
		goto fL
	}
	jK = c9
fM:
	tv = m.G1
	if tv != 0 {
		goto fN
	}
	db = da + 8
fO:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(fx == 1) != 0 {
		goto fP
	}
	jL = db
fQ:
	tz = m.G1
	if tz == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	tJ = m.G1
	if tJ == 1 {
		g = y
		h = bC
		i = e
		j = d
		k = ag
		l = c
		n = aK
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 11
		goto a
	}
	fA = jO
	goto bH
fF:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 12
	te = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(fu)))
	tg = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	th = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = tf
	fw = th
	jI = tg
	goto fG
O:
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = jN
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 4
	tF = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fv
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = da
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI + 12
	jO = 0
	goto N
fH:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	fx = to
	goto fI
fJ:
	tq = m.G0
	bD = tq - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fw
	tr = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = tr
	c9 = bD + 8
	da = bD
	goto fK
fL:
	m.StepsLeft = b - 1
	tt = Fn7575(m, c9)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		jM = c9
		jN = 0
		goto O
	}
	jK = tt
	goto fM
fN:
	db = jK
	goto fO
fP:
	fy = 1
	m.StepsLeft = b - 1
	tx = Fn6056(m, fy, db, fv)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == fy {
		jM = db
		jN = fy
		goto O
	}
	jL = tx
	goto fQ
fR:
	m.G0 = da + 16
	jO = jL
	goto N
bJ:
	jP = *(*int32)(unsafe.Add(a, uint32(dc+Z)))
	bE = jP
	dd = base.B2i32(jP&1 == 0)
	goto bK
bM:
	tO = m.G1
	if tO == 2 {
		goto fS
	}
	de = bE
fT:
	tV = m.G1
	tW = m.G1
	if tW == 2 {
		goto fU
	}
	jQ = 0
fV:
	if base.B2i32(tV == 0)|base.B2i32(jQ == 0) != 0 {
		goto fW
	}
	jS = de
fX:
	t5 = m.G1
	if t5 == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ug = m.G1
	if ug == 1 {
		g = y
		h = bE
		i = e
		j = d
		k = aL
		l = c
		n = dd
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 12
		goto a
	}
	jV = jU
	goto bN
fS:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	de = tU
	goto fT
fZ:
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t7))) = jR
	t8 = m.G2
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	jT = 4
	*(*int32)(unsafe.Add(a, uint32(t8))) = ua + jT
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = de
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + jT
	jU = 0
	goto P
fU:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 4
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	jQ = t2
	goto fV
fW:
	jR = 0
	m.StepsLeft = b - 1
	t3 = Fn5895(m, de, jR)
	a = m.M
	b = m.StepsLeft
	t4 = m.G1
	if t4 == 1 {
		goto fZ
	}
	jS = t3
	goto fX
fY:
	jU = jS
	goto P
bO:
	df = 0
	ui = m.G0
	fC = ui - 16
	if 174 < uint32(bF) {
		goto f0
	}
	bG = bF
f1:
	if bG == 0 {
		fG = df
		goto Q
	}
	uj = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(uj) <= uint32(bG) {
		fG = df
		goto Q
	}
	fD = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = fD
	jW = fD + 20
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(fD+16))))
	if uk&1 == 0 {
		goto f2
	}
	fE = jW
f3:
	jX = int32(uint32(bG) >> 9)
	um = *(*int32)(unsafe.Add(a, uint32(fE)))
	if uint32(um) <= uint32(jX) {
		dg = df
		goto R
	}
	un = *(*int32)(unsafe.Add(a, uint32(fE+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(un+jX<<2)))
	if fF == 0 {
		dg = df
		goto R
	}
	jY = fF + 20
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(fF+16))))
	if uo&1 != 0 {
		goto f4
	}
	up = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = up
f5:
	dg = jZ + bG&511<<3 + 8
R:
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = fC + 12
	if dg == 0 {
		goto f6
	}
	uq = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	fG = uq
Q:
	fH = fG
f7:
	aZ = fH
	bH = base.B2i32(fH == 0)
	goto bP
f0:
	bG = int32(uint32(bF) >> 4)
	goto f1
f2:
	ul = *(*int32)(unsafe.Add(a, uint32(jW)))
	fE = ul
	goto f3
f4:
	jZ = jY
	goto f5
f6:
	fH = 0
	goto f7
bQ:
	j0 = ur
	goto bR
bS:
	us = m.G1
	if base.B2i32(us == 0)|base.B2i32(f == 13) != 0 {
		goto f8
	}
	fO = bH
f9:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(f == 14) != 0 {
		goto ga
	}
	ki = aZ
gb:
	vF = m.G1
	if vF != 0 {
		goto gc
	}
	kj = 16992332
gd:
	fW = ki
	fX = fO
	fY = kj
	goto bT
f8:
	j1 = 0
	ut = m.G1
	if ut == 2 {
		goto ge
	}
	fJ = L
	bI = R
	fK = j1
gf:
	uB = m.G1
	if uB == 2 {
		goto gg
	}
	fL = j1
gh:
	uI = m.G1
	if uI == 0 {
		goto gi
	}
	dh = fJ
gj:
	uK = m.G1
	j2 = 0
	if base.B2i32(uK == j2)|base.B2i32(fL == j2) != 0 {
		goto gk
	}
gl:
	uM = m.G1
	if uM == 0 {
		goto gm
	}
	di = dh
gn:
	uN = m.G1
	if uN == 0 {
		goto gp
	}
	fM = fK
gq:
	uP = m.G1
	if base.B2i32(uP == 0)|base.B2i32(fL == 1) != 0 {
		goto gr
	}
	j5 = di
gs:
	uS = m.G1
	if uS == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	u2 = m.G1
	if u2 == 1 {
		g = y
		h = aZ
		i = e
		j = d
		k = aL
		l = c
		n = bH
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 13
		goto a
	}
	fO = j9
	goto f9
ge:
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw - 12
	ux = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(ux)))
	uy = *(*int32)(unsafe.Add(a, uint32(fI)))
	uz = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	fJ = uy
	bI = uz
	fK = uA
	goto gf
T:
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = j8
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 4
	uY = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = j6
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = j7
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 + 12
	j9 = 0
	goto S
gg:
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE - 4
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	fL = uH
	goto gh
gi:
	if bI != 0 {
		di = fJ
		goto gn
	}
	uJ = *(*int32)(unsafe.Add(a, _consts[50]))
	dh = uJ
	goto gj
gk:
	j3 = 0
	m.StepsLeft = b - 1
	Fn3962(m, dh, 16845058, j3)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		j6 = dh
		j7 = fK
		j8 = j3
		goto T
	}
	goto gl
gm:
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	m.StepsLeft = b - 1
	uO = Fn9825(m, bI)
	a = m.M
	b = m.StepsLeft
	fM = uO
	goto gq
gr:
	m.StepsLeft = b - 1
	uQ = Fn7534(m, di, bI, fM)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	uR = m.G1
	if uR == j4 {
		j6 = di
		j7 = fM
		j8 = j4
		goto T
	}
	j5 = uQ
	goto gs
gt:
	j9 = j5
	goto S
ga:
	fP = 0
	u4 = m.G1
	if u4 == 2 {
		goto gu
	}
	fR = L
	ap = aZ
	ka = fP
gv:
	vc = m.G1
	if vc == 2 {
		goto gw
	}
	fS = fP
gx:
	vj = m.G1
	if vj == 0 {
		goto gy
	}
	kb = fP
	dj = ka
gz:
	vl = m.G1
	if vl == 0 {
		goto gA
	}
gB:
	vn = m.G1
	kc = 0
	if base.B2i32(vn == kc)|base.B2i32(fS == kc) != 0 {
		goto gC
	}
	fU = ap
gD:
	vq = m.G1
	if vq == 0 {
		goto gE
	}
gF:
	dk = fU
gG:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(fS == 1) != 0 {
		goto gH
	}
	ke = dk
gI:
	vu = m.G1
	if vu == 0 {
		goto gJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	vE = m.G1
	if vE == 1 {
		g = y
		h = aZ
		i = e
		j = d
		k = aL
		l = c
		n = fO
		o = Z
		p = L
		q = Y
		r = R
		s = ae
		t = af
		u = 14
		goto a
	}
	ki = kh
	goto gb
gu:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 12
	u8 = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(u8)))
	u9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	va = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	vb = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	fR = u9
	ap = va
	ka = vb
	goto gv
V:
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = kg
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 4
	vA = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fR
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = kf
	*(*int32)(unsafe.Add(a, uint32(fV)+8)) = dj
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 12
	kh = 0
	goto U
gw:
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf - 4
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	fS = vi
	goto gx
gy:
	vk = m.G0
	fT = vk - 16
	m.G0 = fT
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = ap
	kb = base.B2i32(ap == 0)
	dj = fT
	goto gz
gA:
	if kb != 0 {
		goto W
	}
	if ap&3 != 0 {
		goto W
	}
	vm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if vm&31 == 5 {
		dk = ap
		goto gG
	}
W:
	goto gB
gC:
	m.StepsLeft = b - 1
	vo = Fn6063(m, ap, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		kf = ap
		kg = 0
		goto V
	}
	fU = vo
	goto gD
gE:
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = fU
	goto gF
gH:
	m.StepsLeft = b - 1
	vs = Fn7602(m, fR, dk)
	a = m.M
	b = m.StepsLeft
	kd = 1
	vt = m.G1
	if vt == kd {
		kf = dk
		kg = kd
		goto V
	}
	ke = vs
	goto gI
gJ:
	m.G0 = dj + 16
	kh = ke
	goto U
gc:
	kj = R
	goto gd
bU:
	jn = fW
	ag = aL + 1
	jo = fX
	Z = Z + 4
	R = fY
	goto br
bW:
	vI = *(*int32)(unsafe.Add(a, _consts[13]))
	dl = vI
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3962(m, dl, 16795064, 0)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		g = dl
		h = fZ
		i = e
		j = d
		k = f0
		l = c
		n = f1
		o = f2
		p = f3
		q = f4
		r = f5
		s = f6
		t = f7
		u = 15
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	kl = *(*int32)(unsafe.Add(a, uint32(S+20)))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	bK = vN - 1
	v = kl
	goto b2
b3:
	switch bK {
	case 0:
	case 1:
		av = S
		hS = bK
		el = e
		em = d
		cB = v
		bn = c
		en = f
		eo = bJ
		ep = aM
		eq = z
		er = aa
		es = A
		et = B
		eu = C
		goto v
	default:
		dV = S
		hi = bK
		ca = e
		cb = bJ
		cc = aM
		cd = aa
		goto t
	}
	km = *(*int32)(unsafe.Add(a, uint32(v+12)))
	vP = *(*int32)(unsafe.Add(a, uint32(km+8)))
	if vP == 3522 {
		goto gK
	}
	bL = 0
gL:
	kn = base.B2i32(bL&-3 == 0)
	if bL&-3 == 0 {
		dV = S
		hi = bL
		ca = e
		cb = kn
		cc = aM
		cd = aa
		goto t
	}
	ab = bL
	ga = kn
	goto b4
gK:
	vQ = *(*int32)(unsafe.Add(a, uint32(km+12)))
	bL = vQ
	goto gL
b5:
	dm = 0
	vS = m.G1
	if vS == 2 {
		goto gM
	}
	aA = ab
	bM = dm
	ko = dm
gN:
	v0 = m.G1
	if v0 == 2 {
		goto gO
	}
	gc = dm
gP:
	v7 = m.G1
	if v7 != 0 {
		goto gQ
	}
	a0 = base.B2i32(aA == 0)
gR:
	v8 = m.G1
	if v8 == 0 {
		goto gS
	}
	kr = dm
	dn = bM
	do = a0
gT:
	wa = m.G1
	if wa == 0 {
		goto gU
	}
gV:
	wb = m.G1
	kt = 0
	if base.B2i32(wb == kt)|base.B2i32(gc == kt) != 0 {
		goto gW
	}
gX:
	wd = m.G1
	if wd == 0 {
		goto gY
	}
gZ:
	we = m.G1
	if we == 0 {
		goto g0
	}
	dp = dn
	dq = do
j:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(gc == 1) != 0 {
		goto g1
	}
g2:
	wj = m.G1
	if wj == 0 {
		goto g3
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	wt = m.G1
	if wt == 1 {
		g = S
		h = ab
		i = e
		j = d
		k = v
		l = c
		n = ga
		o = aM
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 16
		goto a
	}
	T = kA
	goto b6
gM:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 12
	vW = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(vW)))
	vX = *(*int32)(unsafe.Add(a, uint32(gb)))
	vY = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	aA = vX
	bM = vZ
	ko = vY
	goto gN
Y:
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = kz
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 4
	wp = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = aA
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = kx
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 12
	kA = 0
	goto X
gO:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 4
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	gc = v6
	goto gP
gQ:
	a0 = ko
	goto gR
gS:
	if a0 != 0 {
		dp = bM
		dq = a0
		goto j
	}
	if aA&3 != 0 {
		dp = bM
		dq = a0
		goto j
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if v9&31 != 12 {
		dp = bM
		dq = a0
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	kq = kp & -2
	kr = kq
	dn = kp
	do = kq
	goto gT
gU:
	gd = kr
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gd == 18068064 {
		goto gZ
	}
	ks = *(*int32)(unsafe.Add(a, uint32(gd+52)))
	if ks != 0 {
		gd = ks
		goto g4
	}
	goto gV
gW:
	m.StepsLeft = b - 1
	Fn3988(m, do, 18068064)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		kx = dn
		ky = do
		kz = 0
		goto Y
	}
	goto gX
gY:
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	ku = aA + 20
	if dn&1 != 0 {
		goto g5
	}
	wf = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = wf
g6:
	wg = *(*int32)(unsafe.Add(a, uint32(kv)))
	kA = wg
	goto X
g5:
	kv = ku
	goto g6
g1:
	m.StepsLeft = b - 1
	Fn3989(m, aA, 16891610)
	a = m.M
	b = m.StepsLeft
	kw = 1
	wi = m.G1
	if wi == kw {
		kx = dp
		ky = dq
		kz = kw
		goto Y
	}
	goto g2
g3:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(kB)
	dr = base.B2i32(T == kB)
	goto b8
b9:
	if dr != 0 {
		N = S
		aN = ab
		bU = dr
		goto e
	}
	kC = T & 3
	if kC != 0 {
		N = S
		aN = ab
		bU = kC
		goto e
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	kD = ww & 1
	if kD != 0 {
		N = S
		aN = ab
		bU = kD
		goto e
	}
	ds = c + 124
	goto ca
cb:
	gf = 0
	wy = m.G1
	if wy == 2 {
		goto g7
	}
	bO = T
	aB = e
	dt = ds
	kE = gf
	gg = gf
g8:
	wI = m.G1
	if wI == 2 {
		goto g9
	}
	gh = gf
ha:
	wP = m.G1
	if wP == 0 {
		goto hb
	}
	U = kE
hc:
	wR = m.G1
	if aB != 0 {
		goto hd
	}
	kG = 1
he:
	if kG != 0 {
		goto hf
	}
	du = bO
hg:
	wW = m.G1
	if wW == 0 {
		goto hh
	}
	gl = gg
hi:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(gh == 1) != 0 {
		goto hj
	}
	gm = du
hk:
	w2 = m.G1
	if w2 != 0 {
		goto hl
	}
	if gm == 0 {
		goto Z
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+28)))
	if kL != 0 {
		goto aa
	}
	kM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if kM == 2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = kM
	FI = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(aB+4))) = FI
aa:
	if dt == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(kL)
Z:
	kN = base.B2i32(gm == 0)
hm:
	kO = kN
hn:
	w3 = m.G1
	if w3 == 0 {
		goto ho
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	xd = m.G1
	if xd == 1 {
		g = S
		h = ab
		i = e
		j = d
		k = v
		l = c
		n = ds
		o = T
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 17
		goto a
	}
	aC = kS
	goto cc
g7:
	wz = m.G2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wz))) = wB - 20
	wC = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(wC)))
	wD = *(*int32)(unsafe.Add(a, uint32(bN)))
	wE = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	wG = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	wH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = wD
	aB = wH
	dt = wE
	kE = wF
	gg = wG
	goto g8
ac:
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w5))) = kR
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 + 4
	w9 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(w9)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = kP
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = kQ
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 20
	kS = 0
	goto ab
g9:
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL - 4
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	gh = wO
	goto ha
hb:
	wQ = m.G0
	kF = wQ - 32
	m.G0 = kF
	U = kF
	goto hc
hd:
	kG = wR
	goto he
hf:
	wS = m.G1
	kH = 0
	if base.B2i32(wS == kH)|base.B2i32(gh == kH) != 0 {
		goto hp
	}
	gj = bO
hq:
	kI = 0
	wV = m.G1
	if wV == kI {
		kO = base.B2i32(gj == kI)
		goto hn
	}
	du = gj
	goto hg
hp:
	gi = 0
	m.StepsLeft = b - 1
	wT = Fn6629(m, bO, 3693, gi, gi)
	a = m.M
	b = m.StepsLeft
	wU = m.G1
	if wU == 1 {
		kP = bO
		kQ = gg
		kR = gi
		goto ac
	}
	gj = wT
	goto hq
hh:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = gk
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 2
	*(*uint8)(unsafe.Add(a, uint32(U)+28)) = uint8(gk)
	*(*uint16)(unsafe.Add(a, uint32(U)+30)) = uint16(gk)
	kJ = 12
	wX = *(*int32)(unsafe.Add(a, uint32(aB+kJ)))
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = wX
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+17))))
	*(*uint8)(unsafe.Add(a, uint32(U)+29)) = uint8(wY)
	gl = U + kJ
	goto hi
hj:
	m.StepsLeft = b - 1
	w0 = Fn6629(m, du, 3693, gl, 0)
	a = m.M
	b = m.StepsLeft
	kK = 1
	w1 = m.G1
	if w1 == kK {
		kP = du
		kQ = gl
		kR = kK
		goto ac
	}
	gm = w0
	goto hk
hl:
	kN = aB
	goto hm
ho:
	m.G0 = U + 32
	kS = kO
	goto ab
cd:
	if aC != 0 {
		N = S
		aN = ab
		bU = aC
		goto e
	}
	dv = base.B2i32(e == 0)
	goto ce
cf:
	if dv != 0 {
		gs = dv
		goto q
	}
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	gn = xg & 1
	if gn != 0 {
		gs = gn
		goto q
	}
	gp = gn
	goto cg
ch:
	xi = m.G1
	if xi == 2 {
		goto hr
	}
	dw = T
	gq = e
hs:
	xp = m.G1
	xq = m.G1
	if xq == 2 {
		goto ht
	}
	kU = 0
hu:
	if base.B2i32(xp == 0)|base.B2i32(kU == 0) != 0 {
		goto hv
	}
	kV = dw
hw:
	xz = m.G1
	if xz == 0 {
		goto hx
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	xJ = m.G1
	if xJ == 1 {
		g = gp
		h = ab
		i = e
		j = d
		k = v
		l = c
		n = aC
		o = T
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 18
		goto a
	}
	gr = kX
	goto ci
hr:
	xj = m.G2
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = xl - 8
	xm = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(xm)))
	xn = *(*int32)(unsafe.Add(a, uint32(kT)))
	xo = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	dw = xn
	gq = xo
	goto hs
hy:
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = 0
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + 4
	xF = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = dw
	*(*int32)(unsafe.Add(a, uint32(kW)+4)) = gq
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 8
	kX = 0
	goto ad
ht:
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt - 4
	xu = m.G2
	xv = *(*int32)(unsafe.Add(a, uint32(xu)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	kU = xw
	goto hu
hv:
	m.StepsLeft = b - 1
	xx = Fn6624(m, dw, gq)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		goto hy
	}
	kV = xx
	goto hw
hx:
	kX = kV
	goto ad
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gr
	dx = c + 32
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn6626(m, e, 16974751, dx)
	a = m.M
	b = m.StepsLeft
	xM = m.G1
	if xM == 1 {
		g = dx
		h = ab
		i = e
		j = d
		k = v
		l = c
		n = aC
		o = T
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 19
		goto a
	}
	goto cm
cn:
	if d == 0 {
		aG = v
		aH = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	xO = *(*int32)(unsafe.Add(a, _consts[60]))
	bQ = xO
	dy = c + 16
	goto co
cp:
	dz = 0
	xQ = m.G1
	if xQ == 2 {
		goto hz
	}
	gt = 16882221
	dA = dy
	kY = dz
	gu = dz
	kZ = dz
hA:
	x0 = m.G1
	if x0 == 2 {
		goto hB
	}
	gv = dz
hC:
	x7 = m.G1
	if x7 == 0 {
		goto hD
	}
	gx = kY
	gy = kZ
hE:
	x8 = m.G1
	k1 = 0
	if base.B2i32(x8 == k1)|base.B2i32(gv == k1) != 0 {
		goto hF
	}
	a1 = gx
hG:
	yb = m.G1
	if yb == 0 {
		goto hH
	}
	gz = gu
hI:
	ye = m.G1
	if base.B2i32(ye == 0)|base.B2i32(gv == 1) != 0 {
		goto hJ
	}
hK:
	yg = m.G1
	if yg == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	yq = m.G1
	if yq == 1 {
		g = bQ
		h = dy
		i = e
		j = d
		k = v
		l = c
		n = aC
		o = T
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 20
		goto a
	}
	dB = k8
	goto cq
hz:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 20
	xU = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(xU)))
	xV = *(*int32)(unsafe.Add(a, uint32(bR)))
	xW = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	xX = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	xY = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	xZ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gt = xV
	dA = xZ
	kY = xW
	gu = xX
	kZ = xY
	goto hA
af:
	yh = m.G2
	yi = *(*int32)(unsafe.Add(a, uint32(yh)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = k7
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl + 4
	ym = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = gt
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = k5
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = k6
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = gy
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + 20
	k8 = 0
	goto ae
hB:
	x1 = m.G2
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x1))) = x3 - 4
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	gv = x6
	goto hC
hD:
	k0 = m.G0
	gw = k0 - 16
	m.G0 = gw
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = dA
	gx = k0
	gy = gw
	goto hE
hF:
	m.StepsLeft = b - 1
	x9 = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
		k5 = gx
		k6 = gu
		k7 = 0
		goto af
	}
	a1 = x9
	goto hG
hH:
	k2 = a1 + 16
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	if yc&32 != 0 {
		goto hM
	}
	k3 = k2
hN:
	gz = k3
	goto hI
hM:
	yd = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = yd
	goto hN
hJ:
	m.StepsLeft = b - 1
	Fn7414(m, a1, gz, gt, dA)
	a = m.M
	b = m.StepsLeft
	k4 = 1
	yf = m.G1
	if yf == k4 {
		k5 = a1
		k6 = gz
		k7 = k4
		goto af
	}
	goto hK
hL:
	m.G0 = gy + 16
	k8 = a1
	goto ae
cr:
	k9 = 0
	ys = m.G1
	if ys == 2 {
		goto hO
	}
	gB = bQ
	gC = dB
	la = k9
hP:
	yA = m.G1
	if yA == 2 {
		goto hQ
	}
	gD = k9
hR:
	yH = m.G1
	if yH == 0 {
		goto hS
	}
	dC = gC
	dD = la
hT:
	yK = m.G1
	lb = 0
	if base.B2i32(yK == lb)|base.B2i32(gD == lb) != 0 {
		goto hU
	}
	lc = dC
hV:
	yN = m.G1
	if yN != 0 {
		goto hW
	}
	dE = dD + 8
hX:
	yO = m.G1
	if base.B2i32(yO == 0)|base.B2i32(gD == 1) != 0 {
		goto hY
	}
	ld = dE
hZ:
	yR = m.G1
	if yR == 0 {
		goto h0
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	y1 = m.G1
	if y1 == 1 {
		g = bQ
		h = dB
		i = e
		j = d
		k = v
		l = c
		n = aC
		o = T
		p = z
		q = aa
		r = A
		s = B
		t = C
		u = 21
		goto a
	}
	gG = lg
	goto cs
hO:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 12
	yw = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(yw)))
	yx = *(*int32)(unsafe.Add(a, uint32(gA)))
	yy = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	yz = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gB = yx
	gC = yz
	la = yy
	goto hP
ah:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = lf
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gB
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = le
	*(*int32)(unsafe.Add(a, uint32(gF)+8)) = dD
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 12
	lg = 0
	goto ag
hQ:
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD - 4
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	gD = yG
	goto hR
hS:
	yI = m.G0
	bT = yI - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = gC
	yJ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = yJ
	dC = bT + 8
	dD = bT
	goto hT
hU:
	m.StepsLeft = b - 1
	yL = Fn7575(m, dC)
	a = m.M
	b = m.StepsLeft
	yM = m.G1
	if yM == 1 {
		le = dC
		lf = 0
		goto ah
	}
	lc = yL
	goto hV
hW:
	dE = lc
	goto hX
hY:
	gE = 1
	m.StepsLeft = b - 1
	yP = Fn6056(m, gE, dE, gB)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == gE {
		le = dE
		lf = gE
		goto ah
	}
	ld = yP
	goto hZ
h0:
	m.G0 = dD + 16
	lg = ld
	goto ag
ct:
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	cC = 0
	cD = c
	goto g
cu:
	lh = v + 12
	y4 = *(*int32)(unsafe.Add(a, uint32(lh)))
	bV = lh
	aq = y4
	goto cv
cw:
	li = 0
	y6 = m.G1
	if y6 == 2 {
		goto h1
	}
	I = aN
	bW = li
	bX = li
	lj = J
	bY = J
	O = aq
h2:
	zh = m.G1
	if zh == 2 {
		goto h3
	}
	ac = J
h4:
	zo = m.G1
	if zo != 0 {
		goto h5
	}
	a3 = base.B2i32(I == 0)
h6:
	zp = m.G1
	if zp == 0 {
		goto h7
	}
	dF = bW
	bZ = bX
	gH = a3
h8:
	zr = m.G1
	if zr == 0 {
		goto h9
	}
	gJ = gH
	gK = bY
ia:
	zs = m.G1
	ln = 0
	if base.B2i32(zs == ln)|base.B2i32(ac == ln) != 0 {
		goto ib
	}
ic:
	zu = m.G1
	if zu == 0 {
		goto id
	}
	lo = gJ
	gL = gK
ie:
	zv = m.G1
	if zv == 0 {
		goto ig
	}
	dH = I
	gN = dF
	ad = lo
ih:
	zz = m.G1
	if base.B2i32(zz == 0)|base.B2i32(ac == 1) != 0 {
		goto ii
	}
	w = bZ
ij:
	Aa = m.G1
	if Aa == 0 {
		goto ik
	}
	ao = dH
	b4 = gN
	dJ = gL
il:
	Ad = m.G1
	if Ad == 0 {
		goto im
	}
	gX = dJ
in:
	Ae = m.G1
	if base.B2i32(Ae == 0)|base.B2i32(ac == 2) != 0 {
		goto io
	}
ip:
	gY = gX
ai:
	Ag = m.G1
	if Ag == 0 {
		goto iq
	}
	b5 = b4
	dK = gY
ir:
	Ah = m.G1
	if Ah == 0 {
		goto is
	}
	g1 = dK
it:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(ac == 3) != 0 {
		goto iu
	}
iv:
	g2 = g1
aj:
	Ak = m.G1
	if Ak == 0 {
		goto iw
	}
	b6 = b5
	dL = g2
ix:
	Al = m.G1
	if Al == 0 {
		goto iy
	}
	g5 = dL
iz:
	Am = m.G1
	if base.B2i32(Am == 0)|base.B2i32(ac == 4) != 0 {
		goto iA
	}
iB:
	g6 = g5
ak:
	Ao = m.G1
	if Ao == 0 {
		goto iC
	}
	ar = b6
	aD = g6
iD:
	Ap = m.G1
	if Ap == 0 {
		goto iE
	}
iF:
	Aq = m.G1
	if base.B2i32(Aq == 0)|base.B2i32(ac == 5) != 0 {
		goto iG
	}
k:
	As = m.G1
	if As == 0 {
		goto iH
	}
	a4 = ao
	aO = ad
iI:
	At = m.G1
	if At == 0 {
		goto iJ
	}
iK:
	Au = m.G1
	if base.B2i32(Au == 0)|base.B2i32(ac == 6) != 0 {
		goto iL
	}
l:
	Aw = m.G1
	if base.B2i32(Aw == 0)|base.B2i32(ac == 7) != 0 {
		goto iM
	}
	lJ = a4
iN:
	Az = m.G1
	if Az == 0 {
		goto iO
	}
	dM = lJ
	b7 = O
iP:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(ac == 8) != 0 {
		goto iQ
	}
	a5 = dM
iR:
	AD = m.G1
	if AD == 0 {
		goto iS
	}
iT:
	AE = m.G1
	if base.B2i32(AE == 0)|base.B2i32(ac == 9) != 0 {
		goto iU
	}
iV:
	A7 = m.G1
	if A7 == 0 {
		lO = a5
		goto al
	}
	b8 = a5
	dN = ar
	dO = w
	dP = aO
	dQ = aD
	dR = b7
m:
	A8 = m.G1
	if base.B2i32(A8 == 0)|base.B2i32(ac == 10) != 0 {
		goto iW
	}
iX:
	Ba = m.G1
	if Ba == 0 {
		goto iY
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Bk = m.G1
	if Bk == 1 {
		g = N
		h = aN
		i = e
		j = d
		k = v
		l = c
		n = bV
		o = T
		p = z
		q = aq
		r = A
		s = B
		t = C
		u = 22
		goto a
	}
	aE = lO
	goto cx
h1:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 24
	za = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(za)))
	zb = *(*int32)(unsafe.Add(a, uint32(a2)))
	zc = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	zd = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ze = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	zf = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	I = zb
	bW = zd
	bX = zg
	lj = zc
	bY = ze
	O = zf
	goto h2
b:
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = an
	Bd = m.G2
	Be = m.G2
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf + 4
	Bg = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ah
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = aj
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj + 24
	lO = 0
	goto al
h3:
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk - 4
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	ac = zn
	goto h4
h5:
	a3 = lj
	goto h6
h7:
	if a3 != 0 {
		b8 = I
		dN = bW
		dO = bX
		dP = a3
		dQ = bY
		dR = O
		goto m
	}
	if I&3 != 0 {
		b8 = I
		dN = bW
		dO = bX
		dP = a3
		dQ = bY
		dR = O
		goto m
	}
	zq = *(*int32)(unsafe.Add(a, uint32(I)))
	if zq&31 != 12 {
		b8 = I
		dN = bW
		dO = bX
		dP = a3
		dQ = bY
		dR = O
		goto m
	}
	lk = *(*int32)(unsafe.Add(a, uint32(I+16)))
	ll = lk & -2
	dF = ll
	bZ = lk
	gH = ll
	goto h8
h9:
	b0 = gH
iZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = base.B2i32(b0 == 18068064)
	if b0 == 18068064 {
		lo = b0
		gL = lm
		goto ie
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if gI != 0 {
		b0 = gI
		goto iZ
	}
	gJ = gI
	gK = lm
	goto ia
ib:
	m.StepsLeft = b - 1
	Fn3988(m, dF, 18068064)
	a = m.M
	b = m.StepsLeft
	zt = m.G1
	if zt == 1 {
		ah = I
		ai = dF
		aj = bZ
		ak = gJ
		al = gK
		am = O
		an = 0
		goto b
	}
	goto ic
id:
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	lp = I + 20
	lq = bZ & 1
	if lq == 0 {
		goto i0
	}
	lr = lp
i1:
	if I == 0 {
		goto am
	}
	if I&3 != 0 {
		goto am
	}
	b1 = I + 4
h:
	dG = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dG == 0 {
		goto i2
	}
	zx = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	if zx&8220 != 0 {
		goto i3
	}
	lu = dG
i4:
	lv = lu
i5:
	dH = lv
	gN = lq
	ad = lr
	goto ih
i0:
	zw = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = zw
	goto i1
am:
	switch I {
	case 0:
		b1 = 18731348
		goto h
	default:
	case 2:
		goto i6
	case 6:
		goto i7
	}
	if I&1 != 0 {
		goto i8
	}
	ls = 18732892
i9:
	b1 = ls
	goto h
i7:
	b1 = 18731344
	goto h
i6:
	b1 = 18731340
	goto h
i8:
	ls = 18731276
	goto i9
i2:
	lv = 0
	goto i5
i3:
	lt = dG
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(lt+20)))
	zy = int32(*(*uint16)(unsafe.Add(a, uint32(gM))))
	if zy&8220 != 0 {
		lt = gM
		goto ja
	}
	lu = gM
	goto i4
ii:
	gO = 0
	zA = m.G1
	if zA == 2 {
		goto jb
	}
	gP = dH
	gQ = 20
	dI = 18068064
	lw = gO
	lx = gO
jc:
	zK = m.G1
	if zK == 2 {
		goto jd
	}
	ly = gO
je:
	zR = m.G1
	if zR == 0 {
		goto jf
	}
	gS = lw
	gT = lx
jg:
	zW = m.G1
	lA = 0
	if base.B2i32(zW == lA)|base.B2i32(ly == lA) != 0 {
		goto jh
	}
	lB = dI
ji:
	zZ = m.G1
	if zZ == 0 {
		goto jj
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	lD = 1
	z9 = m.G1
	if z9 == lD {
		ah = dH
		ai = gN
		aj = bZ
		ak = ad
		al = gL
		am = O
		an = lD
		goto b
	}
	w = lC
	goto ij
jb:
	zB = m.G2
	zC = m.G2
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	*(*int32)(unsafe.Add(a, uint32(zB))) = zD - 20
	zE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(zE)))
	zF = *(*int32)(unsafe.Add(a, uint32(b2)))
	zG = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	zH = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	zI = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	zJ = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	gP = zF
	gQ = zG
	dI = zH
	lw = zJ
	lx = zI
	goto jc
jk:
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = 0
	z2 = m.G2
	z3 = m.G2
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = z4 + 4
	z5 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = gP
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = gS
	z6 = m.G2
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z6))) = z8 + 20
	lC = 0
	goto an
jd:
	zL = m.G2
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN - 4
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	ly = zQ
	goto je
jf:
	zS = m.G0
	gR = zS - 16
	m.G0 = gR
	lz = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = lz
	zT = *(*int32)(unsafe.Add(a, uint32(lz+28)))
	zU = *(*int32)(unsafe.Add(a, uint32(zT+12)))
	zV = *(*int32)(unsafe.Add(a, uint32(zU+328)))
	gS = zV
	gT = gR
	goto jg
jh:
	m.StepsLeft = b - 1
	zX = Fn4443(m, gS, gP, gQ, dI)
	a = m.M
	b = m.StepsLeft
	zY = m.G1
	if zY == 1 {
		goto jk
	}
	lB = zX
	goto ji
jj:
	m.G0 = gT + 16
	lC = lB
	goto an
ik:
	lE = w + 20
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if Ab&1 == 0 {
		goto jl
	}
	gU = lE
jm:
	gV = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	ao = gU
	b4 = gV
	dJ = base.B2i32(gV == 0)
	goto il
jl:
	Ac = *(*int32)(unsafe.Add(a, uint32(lE)))
	gU = Ac
	goto jm
im:
	if dJ != 0 {
		gY = dJ
		goto ai
	}
	gW = b4 & 3
	if gW != 0 {
		gY = gW
		goto ai
	}
	gX = gW
	goto in
io:
	m.StepsLeft = b - 1
	Fn4436(m, w, b4)
	a = m.M
	b = m.StepsLeft
	Af = m.G1
	if Af == 1 {
		ah = ao
		ai = b4
		aj = w
		ak = ad
		al = gX
		am = O
		an = 2
		goto b
	}
	goto ip
iq:
	lF = 4
	gZ = *(*int32)(unsafe.Add(a, uint32(ad+lF)))
	*(*int32)(unsafe.Add(a, uint32(ao+lF))) = gZ
	b5 = gZ
	dK = base.B2i32(gZ == 0)
	goto ir
is:
	if dK != 0 {
		g2 = dK
		goto aj
	}
	g0 = b5 & 3
	if g0 != 0 {
		g2 = g0
		goto aj
	}
	g1 = g0
	goto it
iu:
	m.StepsLeft = b - 1
	Fn4436(m, w, b5)
	a = m.M
	b = m.StepsLeft
	Aj = m.G1
	if Aj == 1 {
		ah = ao
		ai = b5
		aj = w
		ak = ad
		al = g1
		am = O
		an = 3
		goto b
	}
	goto iv
iw:
	lG = 8
	g3 = *(*int32)(unsafe.Add(a, uint32(ad+lG)))
	*(*int32)(unsafe.Add(a, uint32(ao+lG))) = g3
	b6 = g3
	dL = base.B2i32(g3 == 0)
	goto ix
iy:
	if dL != 0 {
		g6 = dL
		goto ak
	}
	g4 = b6 & 3
	if g4 != 0 {
		g6 = g4
		goto ak
	}
	g5 = g4
	goto iz
iA:
	m.StepsLeft = b - 1
	Fn4436(m, w, b6)
	a = m.M
	b = m.StepsLeft
	An = m.G1
	if An == 1 {
		ah = ao
		ai = b6
		aj = w
		ak = ad
		al = g5
		am = O
		an = 4
		goto b
	}
	goto iB
iC:
	lH = 12
	g7 = *(*int32)(unsafe.Add(a, uint32(ad+lH)))
	*(*int32)(unsafe.Add(a, uint32(ao+lH))) = g7
	ar = g7
	aD = base.B2i32(g7 == 0)
	goto iD
iE:
	if aD != 0 {
		goto k
	}
	if ar&3 != 0 {
		goto k
	}
	goto iF
iG:
	m.StepsLeft = b - 1
	Fn4436(m, w, ar)
	a = m.M
	b = m.StepsLeft
	Ar = m.G1
	if Ar == 1 {
		ah = ao
		ai = ar
		aj = w
		ak = ad
		al = aD
		am = O
		an = 5
		goto b
	}
	goto k
iH:
	lI = 16
	g8 = *(*int32)(unsafe.Add(a, uint32(ad+lI)))
	*(*int32)(unsafe.Add(a, uint32(ao+lI))) = g8
	a4 = g8
	aO = base.B2i32(g8 == 0)
	goto iI
iJ:
	if aO != 0 {
		goto l
	}
	if a4&3 != 0 {
		goto l
	}
	goto iK
iL:
	m.StepsLeft = b - 1
	Fn4436(m, w, a4)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		ah = a4
		ai = ar
		aj = w
		ak = aO
		al = aD
		am = O
		an = 6
		goto b
	}
	goto l
iM:
	m.StepsLeft = b - 1
	Ax = Fn6627(m, w)
	a = m.M
	b = m.StepsLeft
	Ay = m.G1
	if Ay == 1 {
		ah = a4
		ai = ar
		aj = w
		ak = aO
		al = aD
		am = O
		an = 7
		goto b
	}
	lJ = Ax
	goto iN
iO:
	lK = 16
	lL = *(*int32)(unsafe.Add(a, uint32(O+lK)))
	dM = lL >> (uint(lK) % 32)
	b7 = base.I32_extend16_s(lL)
	goto iP
iQ:
	m.StepsLeft = b - 1
	AB = Fn6382(m, 3522, w, b7, dM)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		ah = dM
		ai = ar
		aj = w
		ak = aO
		al = aD
		am = b7
		an = 8
		goto b
	}
	a5 = AB
	goto iR
iS:
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = 0
	goto iT
iU:
	AF = m.G1
	if AF == 2 {
		goto jn
	}
	g9 = a5
jo:
	AM = m.G1
	AN = m.G1
	if AN == 2 {
		goto jp
	}
	lM = 0
jq:
	if base.B2i32(AM == 0)|base.B2i32(lM == 0) != 0 {
		goto jr
	}
js:
	AV = m.G1
	if AV == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	A6 = m.G1
	if A6 == 1 {
		ah = a5
		ai = ar
		aj = w
		ak = aO
		al = aD
		am = b7
		an = 9
		goto b
	}
	goto iV
jn:
	AG = m.G2
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = AI - 4
	AJ = m.G2
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	g9 = AL
	goto jo
jt:
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = 0
	AY = m.G2
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	lN = 4
	*(*int32)(unsafe.Add(a, uint32(AY))) = A0 + lN
	A1 = m.G2
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = g9
	A3 = m.G2
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = A5 + lN
	goto ao
jp:
	AO = m.G2
	AP = m.G2
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = AQ - 4
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	lM = AT
	goto jq
jr:
	m.StepsLeft = b - 1
	Fn6599(m, g9)
	a = m.M
	b = m.StepsLeft
	AU = m.G1
	if AU == 1 {
		goto jt
	}
	goto js
iW:
	m.StepsLeft = b - 1
	Fn3989(m, b8, 16891610)
	a = m.M
	b = m.StepsLeft
	A9 = m.G1
	if A9 == 1 {
		ah = b8
		ai = dN
		aj = dO
		ak = dP
		al = dQ
		am = dR
		an = 10
		goto b
	}
	goto iX
iY:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(bV))) = aE
	dS = base.B2i32(aE == 0)
	goto cz
cA:
	if dS != 0 {
		hc = dS
		goto r
	}
	ha = aE & 3
	if ha != 0 {
		hc = ha
		goto r
	}
	hb = ha
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4436(m, N, aE)
	a = m.M
	b = m.StepsLeft
	Bo = m.G1
	if Bo == 1 {
		g = N
		h = hb
		i = e
		j = d
		k = v
		l = c
		n = bV
		o = aE
		p = z
		q = aq
		r = A
		s = B
		t = C
		u = 23
		goto a
	}
	goto cD
cE:
	lP = aE + 12
	hd = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(v+4))) = hd
	dT = base.B2i32(hd == 0)
	he = lP
	a7 = hd
	goto cF
cG:
	if dT != 0 {
		hh = dT
		goto s
	}
	hf = a7 & 3
	if hf != 0 {
		hh = hf
		goto s
	}
	hg = hf
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4436(m, N, a7)
	a = m.M
	b = m.StepsLeft
	Bs = m.G1
	if Bs == 1 {
		g = N
		h = hg
		i = e
		j = d
		k = v
		l = c
		n = he
		o = a7
		p = z
		q = aq
		r = A
		s = B
		t = C
		u = 24
		goto a
	}
	goto cJ
cK:
	lQ = v + 8
	Bu = *(*int32)(unsafe.Add(a, uint32(lQ)))
	b9 = lQ
	a8 = Bu
	goto cL
cM:
	m.StepsLeft = b - 1
	Bw = Fn8806(m, N, a8, 0, e, d)
	a = m.M
	b = m.StepsLeft
	Bx = m.G1
	if Bx == 1 {
		g = N
		h = b9
		i = e
		j = d
		k = v
		l = c
		n = a8
		o = a7
		p = z
		q = aq
		r = A
		s = B
		t = C
		u = 25
		goto a
	}
	aP = Bw
	goto cN
cO:
	if aP == 0 {
		aG = v
		aH = c
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = lR
	dU = lR
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4436(m, N, aP)
	a = m.M
	b = m.StepsLeft
	BA = m.G1
	if BA == 1 {
		g = N
		h = b9
		i = dU
		j = d
		k = v
		l = c
		n = a8
		o = aP
		p = z
		q = aq
		r = A
		s = B
		t = C
		u = 26
		goto a
	}
	goto cR
cS:
	BC = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	lS = BC | 1024
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(lS)
	av = N
	hS = lS
	el = dU
	em = d
	cB = v
	bn = c
	en = f
	eo = a8
	ep = aP
	eq = z
	er = aq
	es = A
	et = B
	eu = C
	goto v
cT:
	BE = base.B2i32(d == 0)
	if d == 0 {
		aG = v
		aH = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	BF = *(*int32)(unsafe.Add(a, _consts[60]))
	ce = BF
	hj = BE
	cf = 0
	goto cU
cV:
	dW = 0
	BH = m.G1
	if BH == 2 {
		goto ju
	}
	hk = 16992604
	dX = c
	lT = dW
	hl = dW
	lU = dW
jv:
	BR = m.G1
	if BR == 2 {
		goto jw
	}
	hm = dW
jx:
	BY = m.G1
	if BY == 0 {
		goto jy
	}
	ho = lT
	hp = lU
jz:
	BZ = m.G1
	lW = 0
	if base.B2i32(BZ == lW)|base.B2i32(hm == lW) != 0 {
		goto jA
	}
	a9 = ho
jB:
	B2 = m.G1
	if B2 == 0 {
		goto jC
	}
	hq = hl
jD:
	B5 = m.G1
	if base.B2i32(B5 == 0)|base.B2i32(hm == 1) != 0 {
		goto jE
	}
jF:
	B7 = m.G1
	if B7 == 0 {
		goto jG
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Ch = m.G1
	if Ch == 1 {
		g = ce
		h = hj
		i = ca
		j = d
		k = cf
		l = c
		n = cb
		o = cc
		p = z
		q = cd
		r = A
		s = B
		t = C
		u = 27
		goto a
	}
	dY = l7
	goto cW
ju:
	BI = m.G2
	BJ = m.G2
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = BK - 20
	BL = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(BL)))
	BM = *(*int32)(unsafe.Add(a, uint32(cg)))
	BN = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	BO = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	BP = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	BQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	hk = BM
	dX = BQ
	lT = BN
	hl = BO
	lU = BP
	goto jv
aq:
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B9))) = l6
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc + 4
	Cd = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = hp
	Ce = m.G2
	Cf = m.G2
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cg + 20
	l7 = 0
	goto ap
jw:
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU - 4
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	hm = BX
	goto jx
jy:
	lV = m.G0
	hn = lV - 16
	m.G0 = hn
	*(*int32)(unsafe.Add(a, uint32(hn)+12)) = dX
	ho = lV
	hp = hn
	goto jz
jA:
	m.StepsLeft = b - 1
	B0 = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	B1 = m.G1
	if B1 == 1 {
		l4 = ho
		l5 = hl
		l6 = 0
		goto aq
	}
	a9 = B0
	goto jB
jC:
	lX = a9 + 16
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if B3&32 != 0 {
		goto jH
	}
	lY = lX
jI:
	hq = lY
	goto jD
jH:
	B4 = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = B4
	goto jI
jE:
	m.StepsLeft = b - 1
	Fn7414(m, a9, hq, hk, dX)
	a = m.M
	b = m.StepsLeft
	lZ = 1
	B6 = m.G1
	if B6 == lZ {
		l4 = a9
		l5 = hq
		l6 = lZ
		goto aq
	}
	goto jF
jG:
	m.G0 = hp + 16
	l7 = a9
	goto ap
cX:
	l8 = 0
	Cj = m.G1
	if Cj == 2 {
		goto jJ
	}
	hs = ce
	ht = dY
	l9 = l8
jK:
	Cr = m.G1
	if Cr == 2 {
		goto jL
	}
	hu = l8
jM:
	Cy = m.G1
	if Cy == 0 {
		goto jN
	}
	dZ = ht
	d0 = l9
jO:
	CB = m.G1
	ma = 0
	if base.B2i32(CB == ma)|base.B2i32(hu == ma) != 0 {
		goto jP
	}
	mb = dZ
jQ:
	CE = m.G1
	if CE != 0 {
		goto jR
	}
	d1 = d0 + 8
jS:
	CF = m.G1
	if base.B2i32(CF == 0)|base.B2i32(hu == 1) != 0 {
		goto jT
	}
	mc = d1
jU:
	CI = m.G1
	if CI == 0 {
		goto jV
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	CS = m.G1
	if CS == 1 {
		g = ce
		h = dY
		i = ca
		j = d
		k = cf
		l = c
		n = cb
		o = cc
		p = z
		q = cd
		r = A
		s = B
		t = C
		u = 28
		goto a
	}
	hx = mf
	goto cY
jJ:
	Ck = m.G2
	Cl = m.G2
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = Cm - 12
	Cn = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(Cn)))
	Co = *(*int32)(unsafe.Add(a, uint32(hr)))
	Cp = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	hs = Co
	ht = Cq
	l9 = Cp
	goto jK
as:
	CJ = m.G2
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = me
	CL = m.G2
	CM = m.G2
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	*(*int32)(unsafe.Add(a, uint32(CL))) = CN + 4
	CO = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hs
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = md
	*(*int32)(unsafe.Add(a, uint32(hw)+8)) = d0
	CP = m.G2
	CQ = m.G2
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(CP))) = CR + 12
	mf = 0
	goto ar
jL:
	Cs = m.G2
	Ct = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Cs))) = Cu - 4
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	hu = Cx
	goto jM
jN:
	Cz = m.G0
	ci = Cz - 16
	m.G0 = ci
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ht
	CA = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = CA
	dZ = ci + 8
	d0 = ci
	goto jO
jP:
	m.StepsLeft = b - 1
	CC = Fn7575(m, dZ)
	a = m.M
	b = m.StepsLeft
	CD = m.G1
	if CD == 1 {
		md = dZ
		me = 0
		goto as
	}
	mb = CC
	goto jQ
jR:
	d1 = mb
	goto jS
jT:
	hv = 1
	m.StepsLeft = b - 1
	CG = Fn6056(m, hv, d1, hs)
	a = m.M
	b = m.StepsLeft
	CH = m.G1
	if CH == hv {
		md = d1
		me = hv
		goto as
	}
	mc = CG
	goto jU
jV:
	m.G0 = d0 + 16
	mf = mc
	goto ar
cZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = hx
	cC = cf
	cD = c
	goto g
c1:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(as)+152)))
	CV = base.B2i32(mh&1 == 0)
	if mh&1 == 0 {
		mT = ba
		mU = CV
		mV = bb
		mW = aF
		mX = d2
		hQ = as
		mY = bc
		mZ = bd
		m0 = be
		m1 = bf
		m2 = bg
		m3 = bh
		m4 = bi
		m5 = bj
		goto di
	}
	CW = base.B2i32(aF == 0)
	if aF == 0 {
		cn = ba
		hN = CW
		at = bb
		co = aF
		bl = d2
		au = as
		cp = bc
		cq = bd
		cr = be
		cs = bf
		ct = bg
		cu = bh
		cv = bi
		cw = bj
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = 16882298
	CX = *(*int32)(unsafe.Add(a, _consts[60]))
	cj = CX
	d3 = as - -64
	goto c2
c3:
	d4 = 0
	CZ = m.G1
	if CZ == 2 {
		goto jW
	}
	hy = 16956735
	d5 = d3
	mi = d4
	hz = d4
	mj = d4
jX:
	C9 = m.G1
	if C9 == 2 {
		goto jY
	}
	hA = d4
jZ:
	Dg = m.G1
	if Dg == 0 {
		goto j0
	}
	hC = mi
	hD = mj
j1:
	Dh = m.G1
	ml = 0
	if base.B2i32(Dh == ml)|base.B2i32(hA == ml) != 0 {
		goto j2
	}
	bk = hC
j3:
	Dk = m.G1
	if Dk == 0 {
		goto j4
	}
	hE = hz
j5:
	Dn = m.G1
	if base.B2i32(Dn == 0)|base.B2i32(hA == 1) != 0 {
		goto j6
	}
j7:
	Dp = m.G1
	if Dp == 0 {
		goto j8
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Dz = m.G1
	if Dz == 1 {
		g = ba
		h = cj
		i = bb
		j = aF
		k = d3
		l = as
		n = bd
		o = be
		p = bf
		q = bg
		r = bh
		s = bi
		t = bj
		u = 29
		goto a
	}
	d6 = ms
	goto c4
jW:
	C0 = m.G2
	C1 = m.G2
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)))
	*(*int32)(unsafe.Add(a, uint32(C0))) = C2 - 20
	C3 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(C3)))
	C4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	C5 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	C6 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	C7 = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	C8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	hy = C4
	d5 = C8
	mi = C5
	hz = C6
	mj = C7
	goto jX
au:
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = mr
	Ds = m.G2
	Dt = m.G2
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	*(*int32)(unsafe.Add(a, uint32(Ds))) = Du + 4
	Dv = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(Dv)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = hy
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = mp
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = mq
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = hD
	Dw = m.G2
	Dx = m.G2
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	*(*int32)(unsafe.Add(a, uint32(Dw))) = Dy + 20
	ms = 0
	goto at
jY:
	Da = m.G2
	Db = m.G2
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)))
	*(*int32)(unsafe.Add(a, uint32(Da))) = Dc - 4
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	hA = Df
	goto jZ
j0:
	mk = m.G0
	hB = mk - 16
	m.G0 = hB
	*(*int32)(unsafe.Add(a, uint32(hB)+12)) = d5
	hC = mk
	hD = hB
	goto j1
j2:
	m.StepsLeft = b - 1
	Di = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	Dj = m.G1
	if Dj == 1 {
		mp = hC
		mq = hz
		mr = 0
		goto au
	}
	bk = Di
	goto j3
j4:
	mm = bk + 16
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if Dl&32 != 0 {
		goto j9
	}
	mn = mm
ka:
	hE = mn
	goto j5
j9:
	Dm = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = Dm
	goto ka
j6:
	m.StepsLeft = b - 1
	Fn7414(m, bk, hE, hy, d5)
	a = m.M
	b = m.StepsLeft
	mo = 1
	Do = m.G1
	if Do == mo {
		mp = bk
		mq = hE
		mr = mo
		goto au
	}
	goto j7
j8:
	m.G0 = hD + 16
	ms = bk
	goto at
c5:
	mt = 0
	DB = m.G1
	if DB == 2 {
		goto kb
	}
	hG = cj
	hH = d6
	mu = mt
kc:
	DJ = m.G1
	if DJ == 2 {
		goto kd
	}
	hI = mt
ke:
	DQ = m.G1
	if DQ == 0 {
		goto kf
	}
	d7 = hH
	d8 = mu
kg:
	DT = m.G1
	mv = 0
	if base.B2i32(DT == mv)|base.B2i32(hI == mv) != 0 {
		goto kh
	}
	mw = d7
ki:
	DW = m.G1
	if DW != 0 {
		goto kj
	}
	d9 = d8 + 8
kk:
	DX = m.G1
	if base.B2i32(DX == 0)|base.B2i32(hI == 1) != 0 {
		goto kl
	}
	mx = d9
km:
	D0 = m.G1
	if D0 == 0 {
		goto kn
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Ea = m.G1
	if Ea == 1 {
		g = ba
		h = cj
		i = bb
		j = aF
		k = d6
		l = as
		n = bd
		o = be
		p = bf
		q = bg
		r = bh
		s = bi
		t = bj
		u = 30
		goto a
	}
	mB = mA
	goto c6
kb:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 12
	DF = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(DF)))
	DG = *(*int32)(unsafe.Add(a, uint32(hF)))
	DH = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	DI = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = DG
	hH = DI
	mu = DH
	goto kc
aw:
	D1 = m.G2
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)))
	*(*int32)(unsafe.Add(a, uint32(D2))) = mz
	D3 = m.G2
	D4 = m.G2
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	*(*int32)(unsafe.Add(a, uint32(D3))) = D5 + 4
	D6 = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(D6)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hG
	*(*int32)(unsafe.Add(a, uint32(hK)+4)) = my
	*(*int32)(unsafe.Add(a, uint32(hK)+8)) = d8
	D7 = m.G2
	D8 = m.G2
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)))
	*(*int32)(unsafe.Add(a, uint32(D7))) = D9 + 12
	mA = 0
	goto av
kd:
	DK = m.G2
	DL = m.G2
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = DM - 4
	DN = m.G2
	DO = *(*int32)(unsafe.Add(a, uint32(DN)))
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	hI = DP
	goto ke
kf:
	DR = m.G0
	cm = DR - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = hH
	DS = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = DS
	d7 = cm + 8
	d8 = cm
	goto kg
kh:
	m.StepsLeft = b - 1
	DU = Fn7575(m, d7)
	a = m.M
	b = m.StepsLeft
	DV = m.G1
	if DV == 1 {
		my = d7
		mz = 0
		goto aw
	}
	mw = DU
	goto ki
kj:
	d9 = mw
	goto kk
kl:
	hJ = 1
	m.StepsLeft = b - 1
	DY = Fn6056(m, hJ, d9, hG)
	a = m.M
	b = m.StepsLeft
	DZ = m.G1
	if DZ == hJ {
		my = d9
		mz = hJ
		goto aw
	}
	mx = DY
	goto km
kn:
	m.G0 = d8 + 16
	mA = mx
	goto av
c7:
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	goto c8
c9:
	Ed = base.B2i32(at == 0)
	if at == 0 {
		aG = bl
		aH = au
		goto c
	}
	ea = Ed
	goto da
db:
	Ef = m.G1
	if Ef == 2 {
		goto ko
	}
	eb = cn
	hO = at
kp:
	Em = m.G1
	En = m.G1
	if En == 2 {
		goto kq
	}
	mP = 0
kr:
	if base.B2i32(Em == 0)|base.B2i32(mP == 0) != 0 {
		goto ks
	}
	mQ = eb
kt:
	Ew = m.G1
	if Ew == 0 {
		goto ku
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	EG = m.G1
	if EG == 1 {
		g = cn
		h = ea
		i = at
		j = co
		k = bl
		l = au
		n = cq
		o = cr
		p = cs
		q = ct
		r = cu
		s = cv
		t = cw
		u = 31
		goto a
	}
	hP = mS
	goto dc
ko:
	Eg = m.G2
	Eh = m.G2
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)))
	*(*int32)(unsafe.Add(a, uint32(Eg))) = Ei - 8
	Ej = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(Ej)))
	Ek = *(*int32)(unsafe.Add(a, uint32(mO)))
	El = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	eb = Ek
	hO = El
	goto kp
kv:
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ey))) = 0
	Ez = m.G2
	EA = m.G2
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	*(*int32)(unsafe.Add(a, uint32(Ez))) = EB + 4
	EC = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(EC)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = eb
	*(*int32)(unsafe.Add(a, uint32(mR)+4)) = hO
	ED = m.G2
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(ED))) = EF + 8
	mS = 0
	goto ax
kq:
	Eo = m.G2
	Ep = m.G2
	Eq = *(*int32)(unsafe.Add(a, uint32(Ep)))
	*(*int32)(unsafe.Add(a, uint32(Eo))) = Eq - 4
	Er = m.G2
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	Et = *(*int32)(unsafe.Add(a, uint32(Es)))
	mP = Et
	goto kr
ks:
	m.StepsLeft = b - 1
	Eu = Fn6622(m, eb, hO)
	a = m.M
	b = m.StepsLeft
	Ev = m.G1
	if Ev == 1 {
		goto kv
	}
	mQ = Eu
	goto kt
ku:
	mS = mQ
	goto ax
dd:
	*(*int32)(unsafe.Add(a, uint32(au)+48)) = hP
	ec = au + 48
	goto de
df:
	m.StepsLeft = b - 1
	Fn6626(m, at, 16994049, ec)
	a = m.M
	b = m.StepsLeft
	EJ = m.G1
	if EJ == 1 {
		g = ec
		h = ea
		i = at
		j = co
		k = bl
		l = au
		n = cq
		o = cr
		p = cs
		q = ct
		r = cu
		s = cv
		t = cw
		u = 32
		goto a
	}
	goto dg
dh:
	cC = 0
	cD = au
	goto g
dj:
	m6 = mX
	goto dk
dm:
	m9 = aQ + 8
	EO = *(*int32)(unsafe.Add(a, uint32(m9)))
	ek = EO
	cA = m9
	goto dn
do:
	m.StepsLeft = b - 1
	EQ = Fn8806(m, bm, ek, ej, cx, cy)
	a = m.M
	b = m.StepsLeft
	ER = m.G1
	if ER == 1 {
		g = bm
		h = ek
		i = cx
		j = cy
		k = ej
		l = cz
		n = aQ
		o = cA
		p = ee
		q = ef
		r = eg
		s = eh
		t = ei
		u = 33
		goto a
	}
	aR = EQ
	goto dp
dq:
	if aR == 0 {
		aG = aR
		aH = cz
		goto c
	}
	na = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = na
	hR = na
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn4436(m, bm, aR)
	a = m.M
	b = m.StepsLeft
	EU = m.G1
	if EU == 1 {
		g = bm
		h = hR
		i = cx
		j = cy
		k = aR
		l = cz
		n = aQ
		o = cA
		p = ee
		q = ef
		r = eg
		s = eh
		t = ei
		u = 34
		goto a
	}
	goto dt
du:
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	nb = EW | 1024
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(nb)
	nc = nb
	goto dv
dw:
	ev = hS
	goto dx
dy:
	if ev != 0 {
		goto f
	}
	if av&3 != 0 {
		goto f
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if EZ&8 != 0 {
		goto f
	}
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn8400(m, av)
	a = m.M
	b = m.StepsLeft
	E1 = m.G1
	if E1 == 1 {
		g = av
		h = ev
		i = el
		j = em
		k = cB
		l = bn
		n = eo
		o = ep
		p = eq
		q = er
		r = es
		s = et
		t = eu
		u = 35
		goto a
	}
	goto f
dB:
	E3 = m.G1
	if E3 == 2 {
		goto kw
	}
	hT = av
kx:
	Fa = m.G1
	Fb = m.G1
	if Fb == 2 {
		goto ky
	}
	nd = 0
kz:
	if base.B2i32(Fa == 0)|base.B2i32(nd == 0) != 0 {
		goto kA
	}
kB:
	Fj = m.G1
	if Fj == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fu = m.G1
	if Fu == 1 {
		g = av
		h = ev
		i = el
		j = em
		k = cB
		l = bn
		n = eo
		o = ep
		p = eq
		q = er
		r = es
		s = et
		t = eu
		u = 36
		goto a
	}
	goto dC
kw:
	E4 = m.G2
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	*(*int32)(unsafe.Add(a, uint32(E4))) = E6 - 4
	E7 = m.G2
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)))
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	hT = E9
	goto kx
kC:
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = 0
	Fm = m.G2
	Fn = m.G2
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	ne = 4
	*(*int32)(unsafe.Add(a, uint32(Fm))) = Fo + ne
	Fp = m.G2
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)))
	*(*int32)(unsafe.Add(a, uint32(Fq))) = hT
	Fr = m.G2
	Fs = m.G2
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	*(*int32)(unsafe.Add(a, uint32(Fr))) = Ft + ne
	goto ay
ky:
	Fc = m.G2
	Fd = m.G2
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	*(*int32)(unsafe.Add(a, uint32(Fc))) = Fe - 4
	Ff = m.G2
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	nd = Fh
	goto kz
kA:
	m.StepsLeft = b - 1
	Fn6599(m, hT)
	a = m.M
	b = m.StepsLeft
	Fi = m.G1
	if Fi == 1 {
		goto kC
	}
	goto kB
dD:
	cC = 1
	cD = bn
	goto g
dE:
	nf = aG
	goto dF
dG:
	m.G0 = cD + 160
	m.StepsLeft = b
	return cC
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, kb, kc, kd, ke, kf, j, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, h, k, g, af, E, ai, gX int32
	var gY, gZ, g0, g1, g2, g3, bP, er, bQ, bR, l, ky, kz, kA, kB, kC int32
	var kD, kE, B, kF, g4, g5, es, g6, kG, g7, kH, g8, g9, ha, hb, cu int32
	var bS, et, eu, aj, v, bT, kI, kJ, hc, kK, hd, kL, kM, kN, c, cv int32
	var bU, d, cw, kO, he, kP, kQ, hf, hg, kR, kS, cx, cy, kT, hh, kU int32
	var kV, kW, kX, kY, au, kZ, k0, k1, k2, k3, k4, k5, k6, hi, aR, av int32
	var hj, ev, aS, hk, hl, k7, k8, k9, la, lb, lc, ld, aw, le, lf, hm int32
	var lg, lh, li, ax, ak, cz, cA, lj, lk, cB, ll, hn, lm, ln, ew, lo int32
	var ho, hp, lp, hq, hr, hs, ht, ex, cC, aT, lq, lr, hu, ls, ey, lt int32
	var hv, hw, lu, lv, hx, lw, hy, hz, ez, bV, lx, ly, lz, lA, lB, lC int32
	var lD, lE, cD, lF, lG, lH, lI, lJ, lK, lL, hA, lM, lN, cE, lO, hB int32
	var lP, lQ, hC, lR, lS, lT, lU, lV, lW, hD, lX, lY, lZ, l6, l7, eA int32
	var l8, al, l9, ma, bW, mb, eB, mc, md, me, mf, mg, hE, mh, mi, br int32
	var hF, mj, mk, ml, mm, mn, mo, mp, hG, mq, mr, eC, ms, cF, mt, mu int32
	var eD, hH, hI, mv, hJ, mw, mx, hK, my, mz, mA, mB, mC, mD, mE, mF int32
	var mG, mH, hL, mI, mJ, mK, cG, mL, bX, mM, mN, mO, bY, mP, cH, mQ int32
	var mR, mS, hM, cI, mT, cJ, mU, mV, mW, mX, mY, bZ, mZ, m0, m1, m2 int32
	var m3, b0, bs, hN, hO, eE, m4, m5, m6, m7, m8, m9, na, cK, nb, nc int32
	var hP, nd, ne, eF, ay, nf, cL, ng, hQ, nh, ni, cM, nj, nk, cN, nl int32
	var nm, hR, nn, eG, no, np, nq, eH, eI, eJ, nr, hS, ns, nt, nu, eK int32
	var eL, eM, eN, eO, nv, nw, nx, ny, nz, nA, b1, nB, nC, nD, nE, nF int32
	var hT, nG, nH, cO, nI, nJ, nK, nL, nM, b2, nN, nO, nP, nQ, nR, b3 int32
	var bt, hU, hV, eP, nS, nT, nU, nV, nW, nX, nY, cP, nZ, n0, hW, n1 int32
	var n2, eQ, az, n3, cQ, n4, hX, n5, n6, cR, n7, n8, cS, n9, oa, hY int32
	var ob, eR, oc, od, oe, eS, eT, eU, of, hZ, og, oh, oi, eV, eW, eX int32
	var eY, eZ, oj, ok, ol, om, on, oo, b4, op, oq, or, os, ot, aU, aV int32
	var aW, aX, aY, aZ, ou, ov, ow, ox, oy, oz, aA, oA, oB, oC, oD, cT int32
	var cU, oE, cV, e0, oF, h0, h1, oG, h2, h3, h4, bu, i, e, q, n int32
	var r, s, oH, oI, oJ, oK, oL, h5, h6, oM, h7, h8, cW, a0, cX, oN int32
	var h9, oO, oP, e1, oQ, ia, ib, oR, oS, ic, id, oT, oU, oV, oW, oX int32
	var b5, ie, cY, ig, oY, ih, ii, oZ, cZ, C, ij, ik, il, o0, o1, o2 int32
	var o3, e2, e3, u, c0, w, x, o4, o5, o6, ab, y, o7, o8, bv, a1 int32
	var im, o9, e4, in, b6, e5, io, pa, ip, c1, iq, ir, is, it, iu, iv int32
	var pb, pc, iw, F, bw, bx, aB, e6, pd, ix, pe, e7, e8, e9, b7, pf int32
	var pg, a2, c2, by, a3, iy, fa, ph, fb, iz, pi, b8, b9, fc, ca, pj int32
	var iA, c3, pk, iB, iC, iD, iE, aC, cb, fd, ac, c4, a4, cc, bz, pl int32
	var a5, pm, cd, fe, pn, po, iF, iG, ff, pp, aD, aE, aF, aG, a6, a7 int32
	var pq, pr, ps, c5, pt, ce, fg, iH, pu, iI, c6, iJ, iK, a8, aH, a9 int32
	var ba, bb, pv, pw, aI, px, fh, py, pz, iL, pA, c7, pB, cf, fi, iM int32
	var pC, iN, c8, iO, iP, iQ, iR, c9, da, db, dc, cg, dd, de, df, dg int32
	var pD, iS, iT, bA, bB, bC, bD, bE, bF, bG, bH, bI, pE, dh, di, iU int32
	var pF, pG, pH, fj, fk, fl, iV, iW, bJ, iX, iY, fm, iZ, i0, fn, i1 int32
	var i2, i3, pI, i4, pJ, i5, pK, i6, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, pL, i7, pM, pN, pO, pP, pQ, pR int32
	var pS, i8, pT, pU, pV, pW, pX, pY, pZ, i9, p0, p1, ja, jb, fE, p2 int32
	var jc, jd, p3, p4, p5, p6, p7, p8, p9, je, qa, qb, qc, qd, qe, qf int32
	var qg, dj, dk, jf, fF, fG, fH, ch, fI, dl, fJ, fK, fL, fM, fN, fO int32
	var fP, qh, qi, dm, qj, qk, ql, ci, fQ, dn, do, dp, dq, cj, ck, cl int32
	var cm, dr, ds, dt, du, dv, dw, qm, qn, dx, qo, qp, qq, fR, fS, fT int32
	var fU, fV, fW, dy, fX, fY, fZ, f0, f1, f2, f3, f4, f5, qr, jg, qs int32
	var qt, qu, qv, qw, jh, qx, qy, f6, ji, qz, qA, qB, qC, qD, qE, qF int32
	var jj, qG, qH, dz, qI, f7, f8, qJ, jk, qK, qL, qM, qN, qO, qP, qQ int32
	var qR, jl, qS, qT, qU, qV, qW, f9, dA, ga, gb, gc, dB, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, qX, jm, jn, jo, dC, dD, dE, cn, dF int32
	var dG, co, dH, dI, dJ, dK, dL, dM, dN, qY, gn, jp, qZ, jq, dO, jr int32
	var js, jt, dP, cp, dQ, dR, dS, dT, dU, dV, cq, dW, dX, dY, dZ, d0 int32
	var d1, d2, q0, ju, jv, bc, bd, am, be, aJ, bf, bg, ad, bh, an, bi int32
	var bj, bk, bl, bm, bn, q1, gp, jw, jx, bK, jy, jz, gq, jA, jB, jC int32
	var gr, jD, jE, jF, q2, jG, q3, jH, q4, bo, ao, z, A, bL, t, ap int32
	var aq, ar, aK, ae, aL, aM, aN, aO, aP, q5, jI, q6, cr, q7, d3, q8 int32
	var cs, q9, d4, ra, d5, rb, gs, rc, rd, re, d6, d7, d8, d9, rf, rg int32
	var rh, jJ, gt, ag, bM, bN, ri, jK, rj, jL, jM, jN, gu, gv, gw, rk int32
	var jO, jP, jQ, jR, jS, bO, jT, gx, rl, jU, rm, rn, ro, rp, ea, eb int32
	var ec, ed, ee, rq, rr, rs, gy, rt, jV, jW, jX, gz, gA, jY, ru, jZ int32
	var j0, gB, gC, gD, gE, gF, gG, rv, gH, gI, gJ, gK, j1, j2, rw, rx int32
	var ry, j3, rz, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, rA, rB, rC, rD, rE, rF, o, rG, rH, rI int32
	var j4, rJ, rK, gL, ef, j5, gM, gN, rL, ct, eg, ah, f, j6, j7, D int64
	var j8, as, eh, ei, j9, ej, rM, gO, gP, gQ, gR, gS, ek, el, gT, gU int64
	var gV, gW, em, en, eo, ep, bp, bq, eq, ka, at, aQ, Z, aa int64
	_, _ = ns, og
	p = 0
	j4 = 0
	kb = m.G1
	if kb == 2 {
		goto D
	}
	h = l0
	k = l1
	g = l2
	af = l3
	E = l4
	ai = l5
	gX = p
	gY = p
	gZ = p
	g0 = p
	g1 = p
	g2 = p
	g3 = p
	bP = p
	er = p
	bQ = p
	bR = p
	l = p
	gL = j4
	ef = j4
E:
	ky = m.G1
	if ky == 2 {
		goto F
	}
	B = p
G:
	kF = m.G1
	if kF == 0 {
		goto H
	}
	cu = gX
	bS = gY
	et = gZ
	eu = g0
	aj = g1
	v = g2
	bT = g3
I:
	kI = m.G1
	if kI == 0 {
		goto J
	}
	c = cu
	cv = bS
	bU = et
	d = eu
	cw = er
	gN = gL
K:
	kO = m.G1
	if kO == 0 {
		goto L
	}
	cx = cv
	cy = bU
M:
	kT = m.G1
	hh = 0
	if base.B2i32(kT == hh)|base.B2i32(B == hh) != 0 {
		goto N
	}
O:
	cT = cx
	cU = cy
g:
	oE = m.G1
	if oE == 0 {
		goto P
	}
	bu = cT
	i = cU
	e = bT
	q = bP
	n = cw
	r = bQ
	s = bR
	ah = gN
	f = ef
Q:
	oH = m.G1
	if oH == 0 {
		goto R
	}
	cW = af
	a0 = bu
	cX = aj
S:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(B == 1) != 0 {
		goto T
	}
U:
	oP = m.G1
	if oP == 0 {
		goto V
	}
	C = cW
	ij = ai
	ik = a0
	il = cX
W:
	o0 = m.G1
	if o0 == 0 {
		goto X
	}
	u = E
	c0 = ij
	w = ik
	x = il
	D = ah
Y:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(B == 2) != 0 {
		goto Z
	}
aa:
	o6 = m.G1
	if o6 == 0 {
		goto ab
	}
	ir = C
	is = u
	it = c0
	iu = w
	iv = x
	j8 = D
ac:
	pb = m.G1
	if pb != 0 {
		goto ad
	}
	pc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	iw = pc
ae:
	F = ir
	bw = is
	bx = iu
	aB = iv
	as = j8
	e6 = iw
af:
	pd = m.G1
	if pd == 0 {
		goto ag
	}
	aC = k
	cb = e6
	fd = bx
	ac = q
	c4 = n
	a4 = r
	cc = s
	bz = l
ah:
	pl = m.G1
	if pl == 0 {
		goto ai
	}
	aD = bw
	aE = cb
	aF = fd
	aG = i
	a6 = aB
	a7 = c4
aj:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(B == 3) != 0 {
		goto ak
	}
al:
	ps = m.G1
	if ps == 0 {
		goto am
	}
	iK = aD
	a8 = aE
	aH = aF
	a9 = aG
	ba = a6
	bb = a7
an:
	pv = m.G1
	if pv == 0 {
		goto ao
	}
	aI = iK
ap:
	px = m.G1
	if base.B2i32(px == 0)|base.B2i32(B == 4) != 0 {
		goto aq
	}
ar:
	pz = m.G1
	if pz == 0 {
		goto as
	}
	iP = h
	iQ = aC
	iR = c
at:
	c9 = iP
	da = iQ
	db = aI
	dc = a8
	cg = iR
	dd = aH
	de = a9
	df = ba
	dg = bb
h:
	pD = m.G1
	if pD == 0 {
		goto au
	}
	iT = c9
av:
	bA = iT
	bB = da
	bC = db
	bD = dc
	bE = cg
	bF = dd
	bG = de
	bH = df
	bI = dg
d:
	pE = m.G1
	if pE == 0 {
		goto aw
	}
	fo = bA
	fp = bB
	fq = F
	fr = bC
	fs = bD
	ft = bE
	fu = bF
	fv = bG
	fw = d
	fx = bH
	fy = e
	fz = ac
	fA = bI
	fB = a4
	fC = cc
	fD = bz
	gP = as
	gQ = f
ax:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(B == 5) != 0 {
		goto ay
	}
az:
	qg = m.G1
	if qg == 0 {
		goto aA
	}
	dj = fo
	dk = fp
	jf = fq
	fF = fr
	fG = fs
	fH = ft
	ch = fu
	fI = fv
	dl = fw
	fJ = fx
	fK = fy
	fL = fz
	fM = fA
	fN = fB
	fO = fC
	fP = fD
	gR = gP
	gS = gQ
aB:
	qh = m.G1
	if qh == 0 {
		goto aC
	}
	dm = jf
aD:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(B == 6) != 0 {
		goto aE
	}
aF:
	ql = m.G1
	if ql == 0 {
		goto aG
	}
	ci = dj
	fQ = dk
	dn = dm
	do = fF
	dp = fG
	dq = fH
	cj = ch
	ck = fI
	cl = dl
	cm = fJ
	dr = fK
	ds = fL
	dt = fM
	du = fN
	dv = fO
	dw = fP
	ek = gR
	el = gS
p:
	qm = m.G1
	if qm == 0 {
		goto aH
	}
	dx = fQ
aI:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(B == 7) != 0 {
		goto aJ
	}
aK:
	qq = m.G1
	if qq == 0 {
		goto aL
	}
	fR = ci
	fS = dx
	fT = dn
	fU = do
	fV = dp
	fW = dq
	dy = cj
	fX = ck
	fY = cl
	fZ = cm
	f0 = dr
	f1 = ds
	f2 = dt
	f3 = du
	f4 = dv
	f5 = dw
	gT = ek
	gU = el
aM:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(B == 8) != 0 {
		goto aN
	}
aO:
	qW = m.G1
	if qW == 0 {
		goto aP
	}
	f9 = fR
	dA = fS
	ga = fT
	gb = fU
	gc = fV
	dB = fW
	gd = dy
	ge = fX
	gf = fY
	gg = fZ
	gh = f0
	gi = f1
	gj = f2
	gk = f3
	gl = f4
	gm = f5
	gV = gT
	gW = gU
aQ:
	qX = m.G1
	if qX == 0 {
		goto aR
	}
	jm = dB
aS:
	jn = f9
	jo = dA
	dC = ga
	dD = gb
	dE = gc
	cn = jm
	dF = gd
	dG = ge
	co = gf
	dH = gg
	dI = gh
	dJ = gi
	dK = gj
	dL = gk
	dM = gl
	dN = gm
	em = gV
	en = gW
aT:
	qY = m.G1
	if qY == 0 {
		goto aU
	}
	js = jn
	jt = jo
aV:
	dP = js
	cp = jt
	dQ = dC
	dR = dD
	dS = dE
	dT = cn
	dU = dF
	dV = dG
	cq = co
	dW = dH
	dX = dI
	dY = dJ
	dZ = dK
	d0 = dL
	d1 = dM
	d2 = dN
	eo = em
	ep = en
i:
	q0 = m.G1
	if q0 == 0 {
		goto aW
	}
	jv = dP
aX:
	bc = jv
	bd = cp
	am = dQ
	be = dR
	aJ = dS
	bf = dT
	bg = dU
	ad = dV
	bh = cq
	an = dW
	bi = dX
	bj = dY
	bk = dZ
	bl = d0
	bm = d1
	bn = d2
	bp = eo
	bq = ep
c:
	q1 = m.G1
	if q1 == 0 {
		goto aY
	}
	bo = bc
	ao = bd
	z = am
	A = be
	bL = aJ
	t = bf
	ap = bg
	aq = ad
	ar = bh
	aK = an
	ae = bi
	aL = bj
	aM = bk
	aN = bl
	aO = bm
	aP = bn
	at = bp
	aQ = bq
e:
	q5 = m.G1
	if q5 == 0 {
		goto aZ
	}
	cr = bL
a0:
	q7 = m.G1
	if q7 == 0 {
		goto a1
	}
	d3 = bo
a2:
	q8 = m.G1
	if q8 == 0 {
		goto a3
	}
	d6 = d3
	d7 = ao
	d8 = g
	d9 = ap
a4:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(B == 9) != 0 {
		goto a5
	}
	jJ = d7
a6:
	gt = d6
	ag = jJ
	bM = d8
	bN = d9
q:
	ri = m.G1
	if ri == 0 {
		goto a7
	}
	jN = gt
	gu = ag
	gv = bM
	gw = bN
a8:
	rk = m.G1
	if rk == 0 {
		goto a9
	}
	jQ = jN
	jR = gu
ba:
	jS = jQ
	bO = jR
	jT = gv
	gx = gw
bb:
	rl = m.G1
	if rl == 0 {
		goto bc
	}
	ea = jS
	eb = bO
	ec = jT
	ed = z
	ee = A
bd:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(B == 10) != 0 {
		goto be
	}
	gy = eb
bf:
	rt = m.G1
	if rt == 0 {
		goto bg
	}
	jV = ea
	jW = gy
	jX = ec
	gz = ed
	gA = ee
	jY = gx
bh:
	ru = m.G1
	if ru == 0 {
		goto bi
	}
	j0 = jV
bj:
	gB = j0
	gC = jW
	gD = jX
	gE = gz
	gF = gA
	gG = jY
r:
	rv = m.G1
	if rv == 0 {
		goto bk
	}
	gH = gB
	gI = gC
	gJ = gD
	gK = gE
	j1 = gF
	j2 = gG
bl:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(B == 11) != 0 {
		goto bm
	}
	j3 = t
bn:
	rz = m.G1
	if rz == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 88
	kf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(j)))
	kh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	km = *(*int32)(unsafe.Add(a, uint32(j)+28))
	kn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ko = *(*int32)(unsafe.Add(a, uint32(j)+36))
	kp = *(*int32)(unsafe.Add(a, uint32(j)+40))
	kq = *(*int32)(unsafe.Add(a, uint32(j)+44))
	kr = *(*int32)(unsafe.Add(a, uint32(j)+48))
	rJ = *(*int64)(unsafe.Add(a, uint32(j)+52))
	ks = *(*int32)(unsafe.Add(a, uint32(j)+60))
	kt = *(*int32)(unsafe.Add(a, uint32(j)+64))
	ku = *(*int32)(unsafe.Add(a, uint32(j)+68))
	kv = *(*int32)(unsafe.Add(a, uint32(j)+72))
	rK = *(*int64)(unsafe.Add(a, uint32(j)+76))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = kg
	k = kx
	g = kh
	af = ki
	E = kj
	ai = kk
	gX = kl
	gY = km
	gZ = ko
	g0 = kn
	g1 = kp
	g2 = kq
	g3 = kr
	bP = ks
	er = kt
	bQ = ku
	bR = kv
	l = kw
	gL = rJ
	ef = rK
	goto E
a:
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = Y
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 4
	rF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(o)+52)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(o)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = X
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI + 88
	m.StepsLeft = b
	return 0
F:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	B = kE
	goto G
H:
	g4 = m.G0
	g5 = 4
	es = *(*int32)(unsafe.Add(a, uint32(g+g5)))
	g6 = 8
	kG = *(*int32)(unsafe.Add(a, uint32(es+g6)))
	g7 = 2
	kH = *(*int32)(unsafe.Add(a, uint32(es+g5)))
	g8 = kH << (uint(g7) % 32)
	g9 = 28
	ha = kG<<(uint(g7)%32) + af + g8 + g9
	hb = *(*int32)(unsafe.Add(a, uint32(h+g6)))
	cu = base.B2i32(uint32(hb-g9) <= uint32(ha))
	bS = es
	et = ha
	eu = g8
	aj = g4
	v = g4
	bT = hb
	goto I
J:
	if cu != 0 {
		fo = h
		fp = k
		fq = af
		fr = E
		fs = ai
		ft = cu
		fu = bS
		fv = et
		fw = eu
		fx = aj
		fy = bT
		fz = bP
		fA = er
		fB = bQ
		fC = bR
		fD = l
		gP = gL
		gQ = ef
		goto ax
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	j5 = *(*int64)(unsafe.Add(a, uint32(bS+16)))
	hc = base.I32_wrap_i64(j5)
	gM = j5 & 1
	kK = base.B2i32(gM == 0)
	if gM == 0 {
		goto bp
	}
	hd = bS + 17
bq:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+1)))
	kM = *(*int32)(unsafe.Add(a, uint32(k)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	c = kN
	cv = kL & 16
	bU = hc
	d = kJ
	cw = kK
	gN = gM
	goto K
bp:
	hd = hc
	goto bq
L:
	if cv != 0 {
		cT = cv
		cU = bU
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(k+8)))
	kP = base.B2i32(he == 0)
	if he == 0 {
		cT = kP
		cU = bU
		goto g
	}
	if c&1 != 0 {
		goto br
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hf = kQ
bs:
	hg = hf & 1280
	if hg != 0 {
		cT = hg
		cU = bU
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bT)))
	kS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cx = kS
	cy = kR
	goto M
br:
	hf = int32(uint32(c) >> 4)
	goto bs
N:
	kU = m.G1
	if kU == 2 {
		goto bt
	}
	hi = p
	aR = cy
	av = cx
	hj = p
	ev = p
	aS = g
	hk = p
	hl = p
bu:
	k7 = m.G1
	if k7 == 2 {
		goto bv
	}
	aw = p
bw:
	le = m.G1
	if le == 0 {
		goto bx
	}
	ax = hi
	ak = hj
	cz = hk
	cA = hl
by:
	lj = m.G1
	if lj == 0 {
		goto bz
	}
	cB = ev
bA:
	ll = m.G1
	hn = 0
	if base.B2i32(ll == hn)|base.B2i32(aw == hn) != 0 {
		goto bB
	}
	ew = cB
bC:
	lo = m.G1
	if ew != 0 {
		goto bD
	}
	ho = 1
bE:
	if ho == 0 {
		goto f
	}
	hp = ew
bF:
	lp = m.G1
	if lp == 0 {
		goto bG
	}
	ex = ax
	cC = aR
	aT = hp
bH:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(aw == 1) != 0 {
		goto bI
	}
	ey = cC
bJ:
	lt = m.G1
	if lt == 0 {
		goto bK
	}
	ez = ex
	bV = ey
bL:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(aw == 2) != 0 {
		goto bM
	}
	al = ez
bN:
	l9 = m.G1
	if l9 == 0 {
		goto bO
	}
	bW = av
bP:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(aw == 3) != 0 {
		goto bQ
	}
	bX = aS
bR:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(aw == 4) != 0 {
		goto bS
	}
	bY = bV
bT:
	mP = m.G1
	if mP != 0 {
		goto bU
	}
	cH = base.B2i32(al == 2)
bV:
	mQ = m.G1
	if mQ == 0 {
		goto bW
	}
	cI = cH
bX:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(aw == 5) != 0 {
		goto bY
	}
bZ:
	nF = m.G1
	if nF == 0 {
		goto f
	}
	hT = cI
b0:
	nG = m.G1
	if nG == 0 {
		goto b1
	}
b2:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(aw == 6) != 0 {
		goto b3
	}
f:
	ot = m.G1
	if ot == 0 {
		goto b4
	}
s:
	oD = m.G1
	if oD == 1 {
		G = h
		H = k
		I = g
		J = af
		K = E
		L = ai
		N = c
		O = cx
		P = cy
		Q = d
		R = aj
		S = bT
		T = bP
		U = cw
		V = bQ
		W = bR
		X = l
		Z = gN
		aa = ef
		Y = 0
		goto a
	}
	goto O
bt:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 32
	kY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(au)))
	k0 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	k3 = *(*int32)(unsafe.Add(a, uint32(au)+24))
	k4 = *(*int32)(unsafe.Add(a, uint32(au)+28))
	k5 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	hi = k0
	aR = k6
	av = kZ
	hj = k1
	ev = k2
	aS = k5
	hk = k3
	hl = k4
	goto bu
b:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = aZ
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aW
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = cz
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = cA
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 32
	goto s
bv:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	aw = ld
	goto bw
bx:
	lf = m.G0
	hm = lf - 32
	m.G0 = hm
	lg = *(*int32)(unsafe.Add(a, _consts[33]))
	lh = *(*int32)(unsafe.Add(a, _consts[63]))
	li = *(*int32)(unsafe.Add(a, uint32(av+8)))
	ax = li
	ak = hm
	cz = lg + 692
	cA = base.B2i32(int32(uint32(lh)>>4)&1 == 0)
	goto by
bz:
	if cA != 0 {
		hp = ev
		goto bF
	}
	lk = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	cB = lk
	goto bA
bB:
	m.StepsLeft = b - 1
	lm = Fn7467(m, cz, cB)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		aU = ax
		aV = aR
		aW = av
		aX = cB
		aY = aS
		aZ = 0
		goto b
	}
	ew = lm
	goto bC
bD:
	ho = lo
	goto bE
bG:
	hq = 24
	hr = aR&-16777216 ^ ax<<(uint(hq)%32)
	hs = 8
	ht = int32(uint32(ax) >> (uint(hq) % 32))
	ex = ht
	cC = hr | ((ax<<(uint(hs)%32)^aR)&16711680 | ((int32(uint32(ax)>>(uint(hs)%32))^aR)&65280 | (ht ^ aR&255)))
	aT = hr
	goto bH
bI:
	m.StepsLeft = b - 1
	lr = Fn7469(m, cz, cC)
	a = m.M
	b = m.StepsLeft
	hu = 1
	ls = m.G1
	if ls == hu {
		aU = ex
		aV = cC
		aW = av
		aX = aT
		aY = aS
		aZ = hu
		goto b
	}
	ey = lr
	goto bJ
bK:
	if ey != 0 {
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, _consts[30]))
	if hv != 0 {
		goto b5
	}
	hw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = hw
	lu = *(*int32)(unsafe.Add(a, uint32(hw+28)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu+12)))
	hx = lv
b6:
	lw = *(*int32)(unsafe.Add(a, uint32(hx+312)))
	hy = base.B2i32(lw&-3 == 0)
	hz = hy & (cA ^ -1)
	if hz != 0 {
		goto f
	}
	ez = hy
	bV = hz
	goto bL
b5:
	hx = hv
	goto b6
bM:
	ly = m.G1
	if ly == 2 {
		goto b7
	}
	cD = av
b8:
	lF = m.G1
	if lF == 2 {
		goto b9
	}
	hA = 0
ca:
	lM = m.G1
	if lM == 0 {
		goto cb
	}
	cE = cD
cc:
	lO = m.G1
	hB = 0
	if base.B2i32(lO == hB)|base.B2i32(hA == hB) != 0 {
		goto cd
	}
	hC = cE
ce:
	lR = m.G1
	if lR == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l8 = m.G1
	if l8 == 1 {
		aU = ez
		aV = bV
		aW = av
		aX = aT
		aY = aS
		aZ = 2
		goto b
	}
	al = eA
	goto bN
b7:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cD = lE
	goto b8
cg:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	hD = 4
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + hD
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = cE
	lZ = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l7 + hD
	eA = 0
	goto j
b9:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	hA = lL
	goto ca
cb:
	if cD != 0 {
		lN = *(*int32)(unsafe.Add(a, uint32(cD+8)))
		cE = lN
		goto cc
	}
	eA = 2
	goto j
cd:
	m.StepsLeft = b - 1
	lP = Fn6420(m, cE)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		goto cg
	}
	hC = lP
	goto ce
cf:
	eA = hC
	goto j
bO:
	ma = *(*int32)(unsafe.Add(a, uint32(av+4)))
	bW = ma
	goto bP
bQ:
	eB = 0
	mc = m.G1
	if mc == 2 {
		goto ch
	}
	br = aS
	hF = eB
ci:
	mj = m.G1
	if mj == 2 {
		goto cj
	}
	hG = eB
ck:
	mq = m.G1
	mr = m.G1
	if mr != 0 {
		goto cl
	}
	eC = *(*int32)(unsafe.Add(a, uint32(br+4)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(eC+86))))
	if ms&32 == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(eC+108)))
	if cF == 0 {
		goto t
	}
	if br != cF {
		goto cm
	}
t:
	mt = *(*int32)(unsafe.Add(a, uint32(eC+32)))
	cG = mt
k:
	mL = m.G1
	if mL == 1 {
		aU = al
		aV = bV
		aW = bW
		aX = aT
		aY = aS
		aZ = 3
		goto b
	}
	bX = cG
	goto bR
ch:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 8
	mg = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(hE)))
	mi = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	br = mh
	hF = mi
	goto ci
cn:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = br
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = eD
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 8
	cG = 0
	goto k
cj:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 4
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	hG = mp
	goto ck
cl:
	eD = hF
	hH = eB
co:
	if hH != 0 {
		goto cp
	}
	hI = 1
cq:
	if hI != 0 {
		goto cr
	}
cs:
	mz = m.G1
	if mz == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	mu = *(*int32)(unsafe.Add(a, _consts[64]))
	eD = cF
	hH = base.B2i32(mu != cF)
	goto co
cp:
	hI = mq
	goto cq
cr:
	mv = m.G1
	hJ = 0
	if base.B2i32(mv == hJ)|base.B2i32(hG == hJ) != 0 {
		goto cu
	}
	hK = br
cv:
	my = m.G1
	if my == 0 {
		goto cw
	}
	goto cs
cu:
	m.StepsLeft = b - 1
	mw = Fn5638(m, br)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto cn
	}
	hK = mw
	goto cv
cw:
	cG = hK
	goto k
ct:
	mA = *(*int32)(unsafe.Add(a, uint32(eD+4)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA+32)))
	cG = mB
	goto k
bS:
	m.StepsLeft = b - 1
	mN = Fn9015(m, bW, bX)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		aU = al
		aV = bV
		aW = bW
		aX = aT
		aY = bX
		aZ = 4
		goto b
	}
	bY = mN
	goto bT
bU:
	cH = bW
	goto bV
bW:
	if cH != 0 {
		hT = cH
		goto b0
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if mR&32 != 0 {
		goto cx
	}
	mS = *(*int32)(unsafe.Add(a, uint32(al+20)))
	hM = mS
cy:
	rL = *(*int64)(unsafe.Add(a, uint32(hM)))
	*(*int64)(unsafe.Add(a, uint32(ak)+20)) = rL
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bY
	cI = ak + 16
	goto bX
cx:
	hM = al + 12
	goto cy
bY:
	cJ = 0
	mU = m.G1
	if mU == 2 {
		goto cz
	}
	b0 = 16898747
	bs = cI
	hN = cJ
	hO = cJ
	eE = cJ
cA:
	m4 = m.G1
	if m4 == 2 {
		goto cB
	}
	cK = cJ
cC:
	nb = m.G1
	if nb == 0 {
		goto cD
	}
	eF = hN
	ay = hO
cE:
	nf = m.G1
	if nf == 0 {
		goto cF
	}
	cL = eF
cG:
	ng = m.G1
	hQ = 0
	if base.B2i32(ng == hQ)|base.B2i32(cK == hQ) != 0 {
		goto cH
	}
	cM = cL
cI:
	nj = m.G1
	if nj == 0 {
		goto cJ
	}
	cN = eE
cK:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(cK == 1) != 0 {
		goto cL
	}
	eG = bs
cM:
	no = m.G1
	if no == 0 {
		goto cN
	}
	eH = b0
	eI = eG
	eJ = cM
cO:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(cK == 2) != 0 {
		goto cP
	}
u:
	nu = m.G1
	if nu == 0 {
		goto cQ
	}
v:
	nE = m.G1
	if nE == 1 {
		aU = al
		aV = bY
		aW = cI
		aX = aT
		aY = bX
		aZ = 5
		goto b
	}
	goto bZ
cz:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 20
	mY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	m1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	m3 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = mZ
	bs = m3
	hN = m0
	hO = m1
	eE = m2
	goto cA
l:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = eO
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = eK
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = eN
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 20
	goto v
cB:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	cK = na
	goto cC
cD:
	nc = m.G0
	hP = nc - 16
	m.G0 = hP
	m.StepsLeft = b - 1
	nd = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	eF = base.B2i32(ne == 2)
	ay = hP
	goto cE
cF:
	if eF != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bs
	cL = ay + 8
	goto cG
cH:
	m.StepsLeft = b - 1
	nh = Fn8798(m, cL)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == 1 {
		eK = b0
		eL = bs
		eM = cL
		eN = eE
		eO = 0
		goto l
	}
	cM = nh
	goto cI
cJ:
	nk = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cN = nk
	goto cK
cL:
	m.StepsLeft = b - 1
	nm = Fn3969(m, 0, cM, cN, b0, bs)
	a = m.M
	b = m.StepsLeft
	hR = 1
	nn = m.G1
	if nn == hR {
		eK = b0
		eL = bs
		eM = cM
		eN = cN
		eO = hR
		goto l
	}
	eG = nm
	goto cM
cN:
	np = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = eG
	nq = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = np
	eI = nq
	eJ = ay + 12
	goto cO
cP:
	hS = 1
	m.StepsLeft = b - 1
	ns = Fn8681(m, eH, eI, hS, eJ)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == hS {
		eK = eH
		eL = eI
		eM = eJ
		eN = cN
		eO = 2
		goto l
	}
	goto u
cQ:
	m.G0 = ay + 16
	goto v
b1:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bY
	goto b2
b3:
	cO = 0
	nI = m.G1
	if nI == 2 {
		goto cR
	}
	b3 = 16854228
	bt = ak
	hU = cO
	hV = cO
	eP = cO
cS:
	nS = m.G1
	if nS == 2 {
		goto cT
	}
	cP = cO
cU:
	nZ = m.G1
	if nZ == 0 {
		goto cV
	}
	eQ = hU
	az = hV
cW:
	n3 = m.G1
	if n3 == 0 {
		goto cX
	}
	cQ = eQ
cY:
	n4 = m.G1
	hX = 0
	if base.B2i32(n4 == hX)|base.B2i32(cP == hX) != 0 {
		goto cZ
	}
	cR = cQ
c0:
	n7 = m.G1
	if n7 == 0 {
		goto c1
	}
	cS = eP
c2:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(cP == 1) != 0 {
		goto c3
	}
	eR = bt
c4:
	oc = m.G1
	if oc == 0 {
		goto c5
	}
	eS = b3
	eT = eR
	eU = cR
c6:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(cP == 2) != 0 {
		goto c7
	}
w:
	oi = m.G1
	if oi == 0 {
		goto c8
	}
x:
	os = m.G1
	if os == 1 {
		aU = al
		aV = bY
		aW = hT
		aX = aT
		aY = bX
		aZ = 6
		goto b
	}
	goto f
cR:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 20
	nM = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(b2)))
	nO = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	nR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = nN
	bt = nR
	hU = nO
	hV = nP
	eP = nQ
	goto cS
m:
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = eZ
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 4
	oo = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = eV
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = eY
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 20
	goto x
cT:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	cP = nY
	goto cU
cV:
	n0 = m.G0
	hW = n0 - 16
	m.G0 = hW
	m.StepsLeft = b - 1
	n1 = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	eQ = base.B2i32(n2 == 2)
	az = hW
	goto cW
cX:
	if eQ != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bt
	cQ = az + 8
	goto cY
cZ:
	m.StepsLeft = b - 1
	n5 = Fn8798(m, cQ)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		eV = b3
		eW = bt
		eX = cQ
		eY = eP
		eZ = 0
		goto m
	}
	cR = n5
	goto c0
c1:
	n8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cS = n8
	goto c2
c3:
	m.StepsLeft = b - 1
	oa = Fn3969(m, 0, cR, cS, b3, bt)
	a = m.M
	b = m.StepsLeft
	hY = 1
	ob = m.G1
	if ob == hY {
		eV = b3
		eW = bt
		eX = cR
		eY = cS
		eZ = hY
		goto m
	}
	eR = oa
	goto c4
c5:
	od = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = eR
	oe = *(*int32)(unsafe.Add(a, _consts[2]))
	eS = od
	eT = oe
	eU = az + 12
	goto c6
c7:
	hZ = 1
	m.StepsLeft = b - 1
	og = Fn8681(m, eS, eT, hZ, eU)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == hZ {
		eV = eS
		eW = eT
		eX = eU
		eY = cS
		eZ = 2
		goto m
	}
	goto w
c8:
	m.G0 = az + 16
	goto x
b4:
	m.G0 = ak + 32
	goto s
P:
	cV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ct = *(*int64)(unsafe.Add(a, uint32(cV+16)))
	eg = ct & 1
	e0 = c & 1
	if e0 != 0 {
		goto c9
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h0 = oF
da:
	if h0&64 != 0 {
		goto db
	}
	h1 = base.I32_wrap_i64(ct)
	oG = base.B2i32(eg == 0)
	if eg == 0 {
		goto dc
	}
	h2 = cV + 17
dd:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(h2))))
	h4 = h3 & 24958
	bu = cV
	i = h1
	e = e0
	q = h4
	n = h3
	r = oG
	s = base.B2i32(h4 == 0)
	ah = eg
	f = ct
	goto Q
c9:
	h0 = int32(uint32(c) >> 4)
	goto da
db:
	bo = h
	ao = k
	z = af
	A = E
	bL = ai
	t = c
	ap = cV
	aq = base.I32_wrap_i64(ct)
	ar = d
	aK = aj
	ae = e0
	aL = bP
	aM = cw
	aN = bQ
	aO = bR
	aP = l
	at = eg
	aQ = ct
	goto e
dc:
	h2 = h1
	goto dd
R:
	if s == 0 {
		goto de
	}
	oL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	h5 = base.I32_wrap_i64(ah)
	if h5 == 0 {
		goto df
	}
	h7 = h5
	h8 = int32(uint32(i) >> 24)
dg:
	cW = oL
	a0 = h8
	cX = h7
	goto S
de:
	oI = base.B2i32(q == 2)
	if q == 2 {
		C = af
		ij = oI
		ik = bu
		il = aj
		goto W
	}
	oJ = base.B2i32(n&24700 != 16)
	if n&24700 != 16 {
		bo = h
		ao = k
		z = af
		A = E
		bL = oJ
		t = c
		ap = bu
		aq = i
		ar = d
		aK = aj
		ae = e
		aL = q
		aM = n
		aN = r
		aO = s
		aP = l
		at = ah
		aQ = f
		goto e
	}
	oK = base.B2i32(e == 0)
	if e == 0 {
		ir = af
		is = E
		it = oK
		iu = bu
		iv = aj
		j8 = ah
		goto ac
	}
	F = af
	bw = E
	bx = bu
	aB = aj
	as = ah
	e6 = int32(uint32(c) >> 4)
	goto af
df:
	h6 = i + 8
	oM = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = h6
	h8 = oM
	goto dg
T:
	m.StepsLeft = b - 1
	Fn8876(m, cW, k, c, a0)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	oO = m.G1
	if oO == h9 {
		G = h
		H = k
		I = g
		J = cW
		K = E
		L = ai
		N = c
		O = a0
		P = i
		Q = d
		R = cX
		S = e
		T = q
		U = n
		V = r
		W = s
		X = l
		Z = ah
		aa = f
		Y = h9
		goto a
	}
	goto U
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	oQ = base.B2i32(a0 != e1)
	if a0 != e1 {
		dj = h
		dk = e1
		jf = oQ
		fF = E
		fG = ai
		fH = c
		ch = a0
		fI = i
		dl = d
		fJ = cX
		fK = e
		fL = q
		fM = n
		fN = r
		fO = s
		fP = l
		gR = ah
		gS = f
		goto aB
	}
	if e == 0 {
		goto dh
	}
	if c&528 != 0 {
		goto di
	}
	ib = int32(uint32(c) >> 4)
dj:
	if ib&4 != 0 {
		goto y
	}
	oR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	ic = 786432
	if oS&ic != ic {
		goto y
	}
	m.G0 = v
	m.StepsLeft = b
	return 0
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ia&8225 == 0 {
		ib = ia
		goto dj
	}
	m.G0 = v
	m.StepsLeft = b
	return 0
di:
	m.G0 = v
	m.StepsLeft = b
	return 0
y:
	id = *(*int32)(unsafe.Add(a, uint32(g+4)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(id+85))))
	if oT&2 == 0 {
		goto z
	}
	oU = *(*int32)(unsafe.Add(a, _consts[65]))
	if oU != 0 {
		goto z
	}
	oV = *(*int32)(unsafe.Add(a, uint32(id)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV+4)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = oX
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = b5 | 524288
	if b5 != ie {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 4782
	m.G0 = v
	m.StepsLeft = b
	return 0
z:
	if e != 0 {
		goto dn
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ih = oY
do:
	if ih&128 != 0 {
		goto dp
	}
	ii = 4784
	if 3 < E {
		cZ = ii
		goto n
	}
	if 5 < ai {
		cZ = ii
		goto n
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(E*24+ai<<2)+uint32(_consts[66])))
	cZ = oZ
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cZ
	m.G0 = v
	m.StepsLeft = b
	return 0
dl:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5 == cY {
		goto dq
	}
	ig = cY
dr:
	*(*int32)(unsafe.Add(a, uint32(d))) = ig
	if cY != b5 {
		b5 = cY
		goto dk
	}
	goto dm
dq:
	ig = ie
	goto dr
dn:
	ih = int32(uint32(c) >> 4)
	goto do
dp:
	cZ = 4783
	goto n
X:
	o1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if base.I32_wrap_i64(ah) == 0 {
		goto ds
	}
	j6 = int64(uint64(f) >> 56)
	e2 = int32(uint32(i) >> 24)
	j7 = j6
	e3 = base.I32_wrap_i64(j6)
dt:
	u = e3
	c0 = o1
	w = e2
	x = e3 + e2
	D = j7
	goto Y
ds:
	o2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	o3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	e2 = o2
	j7 = ah
	e3 = o3
	goto dt
Z:
	m.StepsLeft = b - 1
	Fn8876(m, c0, k, c, x)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		G = h
		H = k
		I = g
		J = C
		K = u
		L = c0
		N = c
		O = w
		P = i
		Q = d
		R = x
		S = e
		T = q
		U = n
		V = r
		W = s
		X = l
		Z = D
		aa = f
		Y = 2
		goto a
	}
	goto aa
ab:
	ab = *(*int32)(unsafe.Add(a, uint32(k+16)))
	y = ab - w
	o7 = base.B2i32(y < 0)
	if y < 0 {
		ci = h
		fQ = o7
		dn = C
		do = u
		dp = y
		dq = c
		cj = w
		ck = ab
		cl = d
		cm = x
		dr = e
		ds = q
		dt = n
		du = r
		dv = s
		dw = l
		ek = D
		el = f
		goto p
	}
	o8 = base.B2i32(u < y)
	if u < y {
		ci = h
		fQ = o8
		dn = C
		do = u
		dp = y
		dq = c
		cj = w
		ck = ab
		cl = d
		cm = x
		dr = e
		ds = q
		dt = n
		du = r
		dv = s
		dw = l
		ek = D
		el = f
		goto p
	}
	if e == 0 {
		goto du
	}
	e4 = c & 528
	in = base.B2i32(c&2048 == 0)
	if c&2048 == 0 {
		f9 = in
		dA = e4
		ga = C
		gb = u
		gc = y
		dB = c
		gd = w
		ge = ab
		gf = d
		gg = x
		gh = e
		gi = q
		gj = n
		gk = r
		gl = s
		gm = l
		gV = D
		gW = f
		goto aQ
	}
	if e4 != 0 {
		bc = in
		bd = e4
		am = C
		be = u
		aJ = y
		bf = c
		bg = w
		ad = ab
		bh = d
		an = x
		bi = e
		bj = q
		bk = n
		bl = r
		bm = s
		bn = l
		bp = D
		bq = f
		goto c
	}
	b6 = int32(uint32(c) >> 4)
dv:
	e5 = 4785
	io = b6 & 4
	if io != 0 {
		dP = io
		cp = e5
		dQ = C
		dR = u
		dS = y
		dT = b6
		dU = w
		dV = ab
		cq = d
		dW = x
		dX = e
		dY = q
		dZ = n
		d0 = r
		d1 = s
		d2 = l
		eo = D
		ep = f
		goto i
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ip = *(*int32)(unsafe.Add(a, uint32(pa)))
	c1 = 786432
	iq = base.B2i32(ip&c1 == c1)
	if ip&c1 == c1 {
		bc = iq
		bd = e5
		am = C
		be = u
		aJ = y
		bf = b6
		bg = w
		ad = ab
		bh = d
		an = x
		bi = e
		bj = q
		bk = n
		bl = r
		bm = s
		bn = l
		bp = D
		bq = f
		goto c
	}
	dP = iq
	cp = e5
	dQ = C
	dR = u
	dS = y
	dT = b6
	dU = w
	dV = ab
	cq = d
	dW = x
	dX = e
	dY = q
	dZ = n
	d0 = r
	d1 = s
	d2 = l
	eo = D
	ep = f
	goto i
du:
	bv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a1 = bv & 8225
	if bv&128 == 0 {
		goto dw
	}
	o9 = base.B2i32(a1 == 0)
	if a1 == 0 {
		b6 = bv
		goto dv
	}
	bc = o9
	bd = a1
	am = C
	be = u
	aJ = y
	bf = bv
	bg = w
	ad = ab
	bh = d
	an = x
	bi = e
	bj = q
	bk = n
	bl = r
	bm = s
	bn = l
	bp = D
	bq = f
	goto c
dw:
	im = base.B2i32(a1 == 0)
	if a1 == 0 {
		jn = im
		jo = a1
		dC = C
		dD = u
		dE = y
		cn = bv
		dF = w
		dG = ab
		co = d
		dH = x
		dI = e
		dJ = q
		dK = n
		dL = r
		dM = s
		dN = l
		em = D
		en = f
		goto aT
	}
	bc = im
	bd = a1
	am = C
	be = u
	aJ = y
	bf = bv
	bg = w
	ad = ab
	bh = d
	an = x
	bi = e
	bj = q
	bk = n
	bl = r
	bm = s
	bn = l
	bp = D
	bq = f
	goto c
ad:
	iw = it
	goto ae
ag:
	ix = e6 & 1
	if ix != 0 {
		bo = h
		ao = k
		z = F
		A = bw
		bL = ix
		t = c
		ap = bx
		aq = i
		ar = d
		aK = aB
		ae = e
		aL = q
		aM = n
		aN = r
		aO = s
		aP = l
		at = as
		aQ = f
		goto e
	}
	if r == 0 {
		goto dx
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e9 = 0
	b7 = i + 24
	if b7 == e9 {
		a2 = e8
		c2 = e7
		by = b7
		a3 = e9
		goto o
	}
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if pf&48 == 0 {
		a2 = e8
		c2 = e7
		by = b7
		a3 = e9
		goto o
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b7)))
	a2 = e8
	c2 = e7
	by = b7
	a3 = pg
o:
	iy = 1
	if e == 0 {
		goto dy
	}
dz:
	iz = 0
	b8 = iz
	b9 = iy
	fc = iz
A:
	ca = c2 - (fc + a2)
	if ca < 0 {
		bo = h
		ao = k
		z = F
		A = bw
		bL = a2
		t = c
		ap = bx
		aq = i
		ar = d
		aK = aB
		ae = e
		aL = ca
		aM = by
		aN = b8
		aO = a3
		aP = b9
		at = as
		aQ = f
		goto e
	}
	if base.I32_wrap_i64(as) == 0 {
		goto dA
	}
	iA = base.I32_wrap_i64(int64(uint64(f) >> 56))
dB:
	if iA < ca {
		bo = h
		ao = k
		z = F
		A = bw
		bL = a2
		t = c
		ap = bx
		aq = i
		ar = d
		aK = aB
		ae = e
		aL = ca
		aM = by
		aN = b8
		aO = a3
		aP = b9
		at = as
		aQ = f
		goto e
	}
	eh = *(*int64)(unsafe.Add(a, uint32(bx+16)))
	c3 = base.I32_wrap_i64(eh)
	if c3&1 == 0 {
		goto dC
	}
	iB = 255
	iC = base.I32_wrap_i64(int64(uint64(eh)>>56)) + int32(uint32(c3)>>24) + base.I32_wrap_i64(int64(uint64(eh)>>32))&iB + int32(uint32(c3)>>10)&1 + base.I32_wrap_i64(int64(uint64(eh)>>48))&iB
dD:
	iD = 2
	iE = F + iC<<(uint(iD)%32)
	aC = iE - a3<<(uint(iD)%32)
	cb = a2
	fd = iE
	ac = ca
	c4 = by
	a4 = b8
	cc = a3
	bz = b9
	goto ah
dx:
	pe = *(*int32)(unsafe.Add(a, uint32(k+16)))
	a2 = int32(uint32(i) >> 24)
	c2 = pe
	by = n
	a3 = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
	goto o
dE:
	pi = *(*int32)(unsafe.Add(a, uint32(fb)))
	b8 = fb
	b9 = 0
	fc = pi
	goto A
dy:
	fa = 0
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if ph&32 == fa {
		b8 = fa
		b9 = iy
		fc = fa
		goto A
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fb != 0 {
		goto dE
	}
	goto dz
dA:
	pj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	iA = pj
	goto dB
dC:
	pk = *(*int32)(unsafe.Add(a, uint32(c3+32)))
	iC = pk
	goto dD
ai:
	if bz != 0 {
		iK = bw
		a8 = cb
		aH = fd
		a9 = i
		ba = aB
		bb = c4
		goto an
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	pm = base.B2i32(1073741824 <= uint32(a5))
	if 1073741824 <= uint32(a5) {
		fR = h
		fS = aC
		fT = F
		fU = pm
		fV = cb
		fW = c
		dy = a5
		fX = i
		fY = d
		fZ = aB
		f0 = e
		f1 = ac
		f2 = c4
		f3 = a4
		f4 = cc
		f5 = bz
		gT = as
		gU = f
		goto aM
	}
	cd = a5 << 2
	fe = aB - (cd+15)&-16
	m.G0 = fe
	pn = base.B2i32(a5 == 0)
	if a5 == 0 {
		ff = pn
		goto B
	}
	po = base.B2i32(cd == 0)
	if cd == 0 {
		ff = po
		goto B
	}
	iF = 2
	iG = ac << (uint(iF) % 32)
	base.MemoryCopy(m, fe, iG+(cb<<(uint(iF)%32)+F), cd)
	ff = iG
B:
	pp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aD = a4 + 8
	aE = pp
	aF = a5
	aG = fe
	a6 = ff
	a7 = cd
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8903(m, h, g, aE, aG, aF, aD, aC)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		G = h
		H = aC
		I = g
		J = F
		K = aD
		L = aE
		N = c
		O = aF
		P = aG
		Q = d
		R = a6
		S = e
		T = ac
		U = a7
		V = a4
		W = cc
		X = bz
		Z = as
		aa = f
		Y = 3
		goto a
	}
	goto al
am:
	if e == 0 {
		goto dF
	}
	ce = int32(uint32(c) >> 4)
dG:
	fg = 4786
	iH = ce & 4
	if iH != 0 {
		c9 = iH
		da = ce
		db = aD
		dc = aE
		cg = fg
		dd = aF
		de = aG
		df = a6
		dg = a7
		goto h
	}
	pu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	iI = *(*int32)(unsafe.Add(a, uint32(pu)))
	c6 = 786432
	iJ = base.B2i32(iI&c6 != c6)
	if iI&c6 != c6 {
		c9 = iJ
		da = ce
		db = aD
		dc = aE
		cg = fg
		dd = aF
		de = aG
		df = a6
		dg = a7
		goto h
	}
	bA = iJ
	bB = ce
	bC = aD
	bD = aE
	bE = fg
	bF = aF
	bG = aG
	bH = a6
	bI = a7
	goto d
dF:
	c5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pt = base.B2i32(c5&8192 == 0)
	if c5&8192 == 0 {
		ce = c5
		goto dG
	}
	bA = pt
	bB = c5
	bC = aD
	bD = aE
	bE = c
	bF = aF
	bG = aG
	bH = a6
	bI = a7
	goto d
ao:
	pw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aI = pw
	goto ap
aq:
	fh = 0
	m.StepsLeft = b - 1
	Fn8903(m, h, g, aI, fh, fh, fh, aC)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		G = h
		H = aC
		I = g
		J = F
		K = aI
		L = a8
		N = c
		O = aH
		P = a9
		Q = d
		R = ba
		S = e
		T = ac
		U = bb
		V = a4
		W = cc
		X = bz
		Z = as
		aa = f
		Y = 4
		goto a
	}
	goto ar
as:
	iL = *(*int32)(unsafe.Add(a, uint32(aH)))
	pA = base.B2i32(iL != 1)
	if iL != 1 {
		bA = pA
		bB = aC
		bC = aI
		bD = a8
		bE = c
		bF = aH
		bG = a9
		bH = ba
		bI = bb
		goto d
	}
	if e == 0 {
		goto dH
	}
	cf = int32(uint32(c) >> 4)
dI:
	fi = 4787
	iM = cf & 4
	if iM != 0 {
		c9 = iM
		da = cf
		db = aI
		dc = a8
		cg = fi
		dd = aH
		de = a9
		df = ba
		dg = bb
		goto h
	}
	pC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	iN = *(*int32)(unsafe.Add(a, uint32(pC)))
	c8 = 786432
	iO = base.B2i32(iN&c8 == c8)
	if iN&c8 == c8 {
		bA = iO
		bB = cf
		bC = aI
		bD = a8
		bE = fi
		bF = aH
		bG = a9
		bH = ba
		bI = bb
		goto d
	}
	iP = iO
	iQ = cf
	iR = fi
	goto at
dH:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pB = base.B2i32(c7&8192 == 0)
	if c7&8192 == 0 {
		cf = c7
		goto dI
	}
	bA = pB
	bB = c7
	bC = aI
	bD = a8
	bE = c
	bF = aH
	bG = a9
	bH = ba
	bI = bb
	goto d
au:
	iS = d + 12
	*(*int32)(unsafe.Add(a, uint32(iS))) = cg
	iT = iS
	goto av
aw:
	dh = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ei = *(*int64)(unsafe.Add(a, uint32(dh+16)))
	di = base.I32_wrap_i64(ei)
	j9 = ei & 1
	if j9 == 0 {
		goto dJ
	}
	iU = dh + 17
dK:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	if pF&2 != 0 {
		goto dL
	}
	i6 = 0
dM:
	m.G0 = v
	m.StepsLeft = b
	return i6
dJ:
	iU = di
	goto dK
dL:
	if j9 == 0 {
		goto dN
	}
	fj = int32(uint32(di) >> 24)
	fk = base.I32_wrap_i64(int64(uint64(ei) >> 56))
dO:
	fl = fk - ac
	if 0 < fl {
		goto dP
	}
	gO = ei
dQ:
	i3 = base.I32_wrap_i64(gO)
	if i3&1 == 0 {
		goto dR
	}
	i4 = base.I32_wrap_i64(int64(uint64(gO) >> 56))
dS:
	pJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	i5 = 2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ+(i4^-1)<<(uint(i5)%32)+ac<<(uint(i5)%32))))
	i6 = pK
	goto dM
dN:
	pG = *(*int32)(unsafe.Add(a, uint32(di+8)))
	pH = *(*int32)(unsafe.Add(a, uint32(di+12)))
	fj = pG
	fk = pH
	goto dO
dP:
	iV = fl & 7
	if uint32(ac-fk) <= 4294967288 {
		goto dT
	}
	iZ = 0
dU:
	i0 = 2
	fn = F + (fj<<2 + iZ<<(uint(i0)%32) + ac<<(uint(i0)%32))
	i1 = iV
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = 2
	i2 = i1 - 1
	if i2 != 0 {
		fn = fn + 4
		i1 = i2
		goto dV
	}
dW:
	rM = *(*int64)(unsafe.Add(a, uint32(dh+16)))
	gO = rM
	goto dQ
dT:
	iW = 2
	bJ = F + fj<<(uint(iW)%32) + ac<<(uint(iW)%32)
	iX = 0
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bJ))) = ej
	*(*int64)(unsafe.Add(a, uint32(bJ+24))) = ej
	*(*int64)(unsafe.Add(a, uint32(bJ+16))) = ej
	iY = 8
	*(*int64)(unsafe.Add(a, uint32(bJ+iY))) = ej
	fm = iX - iY
	if 0-fl&2147483640 != fm {
		bJ = bJ + 32
		iX = fm
		goto dX
	}
	if iV == 0 {
		goto dW
	}
	iZ = 0 - fm
	goto dU
dR:
	pI = *(*int32)(unsafe.Add(a, uint32(i3+12)))
	i4 = pI
	goto dS
ay:
	i7 = 0
	pM = m.G1
	if pM == 2 {
		goto dY
	}
	i8 = i7
dZ:
	pT = m.G1
	if pT == 2 {
		goto d0
	}
	i9 = i7
d1:
	p0 = m.G1
	if p0 == 0 {
		goto d2
	}
	fE = i8
d3:
	p2 = m.G1
	jc = 0
	if base.B2i32(p2 == jc)|base.B2i32(i9 == jc) != 0 {
		goto d4
	}
d5:
	p4 = m.G1
	if p4 == 0 {
		goto d6
	}
d7:
	qf = m.G1
	if qf == 1 {
		G = fo
		H = fp
		I = g
		J = fq
		K = fr
		L = fs
		N = ft
		O = fu
		P = fv
		Q = fw
		R = fx
		S = fy
		T = fz
		U = fA
		V = fB
		W = fC
		X = fD
		Z = gP
		aa = gQ
		Y = 5
		goto a
	}
	goto az
dY:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	i8 = pS
	goto dZ
d8:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = 0
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	je = 4
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + je
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = fE
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + je
	goto d7
d0:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	i9 = pZ
	goto d1
d2:
	p1 = m.G0
	ja = p1 - 16
	m.G0 = ja
	jb = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ja)+12)) = jb
	fE = jb
	goto d3
d4:
	jd = 1
	m.StepsLeft = b - 1
	Fn8566(m, fE, jd)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == jd {
		goto d8
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	qi = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	dm = qi
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn8906(m, dj, g, dm, dk, ch, ch)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		G = dj
		H = dk
		I = g
		J = dm
		K = fF
		L = fG
		N = fH
		O = ch
		P = fI
		Q = dl
		R = fJ
		S = fK
		T = fL
		U = fM
		V = fN
		W = fO
		X = fP
		Z = gR
		aa = gS
		Y = 6
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	qn = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	dx = qn
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn8906(m, ci, g, dx, ck, cj, cm)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		G = ci
		H = dx
		I = g
		J = dn
		K = do
		L = dp
		N = dq
		O = cj
		P = ck
		Q = cl
		R = cm
		S = dr
		T = ds
		U = dt
		V = du
		W = dv
		X = dw
		Z = ek
		aa = el
		Y = 7
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	jg = 0
	qs = m.G1
	if qs == 2 {
		goto d9
	}
	f6 = 4
	ji = jg
ea:
	qz = m.G1
	if qz == 2 {
		goto eb
	}
	jj = jg
ec:
	qG = m.G1
	if qG == 0 {
		goto ed
	}
	f7 = f6
	f8 = ji
ee:
	qJ = m.G1
	jk = 0
	if base.B2i32(qJ == jk)|base.B2i32(jj == jk) != 0 {
		goto ef
	}
eg:
	qL = m.G1
	if qL == 0 {
		goto eh
	}
ei:
	qV = m.G1
	if qV == 1 {
		G = fR
		H = fS
		I = g
		J = fT
		K = fU
		L = fV
		N = fW
		O = dy
		P = fX
		Q = fY
		R = fZ
		S = f0
		T = f1
		U = f2
		V = f3
		W = f4
		X = f5
		Z = gT
		aa = gU
		Y = 8
		goto a
	}
	goto aO
d9:
	qt = m.G2
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = qv - 8
	qw = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = *(*int32)(unsafe.Add(a, uint32(jh)))
	qy = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	f6 = qx
	ji = qy
	goto ea
ej:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = 0
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = f7
	*(*int32)(unsafe.Add(a, uint32(jl)+4)) = f8
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 8
	goto ei
eb:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	jj = qF
	goto ec
ed:
	qH = m.G0
	dz = qH - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz))) = f6
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = dy
	qI = *(*int32)(unsafe.Add(a, _consts[50]))
	f7 = qI
	f8 = dz
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3962(m, f7, 16957968, f8)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		goto ej
	}
	goto eg
eh:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if dA != 0 {
		bc = f9
		bd = dA
		am = ga
		be = gb
		aJ = gc
		bf = dB
		bg = gd
		ad = ge
		bh = gf
		an = gg
		bi = gh
		bj = gi
		bk = gj
		bl = gk
		bm = gl
		bn = gm
		bp = gV
		bq = gW
		goto c
	}
	jm = int32(uint32(dB) >> 4)
	goto aS
aU:
	gn = 4788
	jp = cn & 4
	if jp != 0 {
		dP = jp
		cp = gn
		dQ = dC
		dR = dD
		dS = dE
		dT = cn
		dU = dF
		dV = dG
		cq = co
		dW = dH
		dX = dI
		dY = dJ
		dZ = dK
		d0 = dL
		d1 = dM
		d2 = dN
		eo = em
		ep = en
		goto i
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(co+8)))
	jq = *(*int32)(unsafe.Add(a, uint32(qZ)))
	dO = 786432
	jr = base.B2i32(jq&dO == dO)
	if jq&dO == dO {
		bc = jr
		bd = gn
		am = dC
		be = dD
		aJ = dE
		bf = cn
		bg = dF
		ad = dG
		bh = co
		an = dH
		bi = dI
		bj = dJ
		bk = dK
		bl = dL
		bm = dM
		bn = dN
		bp = em
		bq = en
		goto c
	}
	js = jr
	jt = gn
	goto aV
aW:
	ju = cq + 12
	*(*int32)(unsafe.Add(a, uint32(ju))) = cp
	jv = ju
	goto aX
aY:
	gp = an - ad
	if gp <= 0 {
		goto C
	}
	jw = gp & 7
	jx = 0
	if uint32(ad-an) <= 4294967288 {
		goto ek
	}
	jA = jx
el:
	jB = 2
	jC = jw
	gr = am + (jA<<(uint(jB)%32) + ad<<(uint(jB)%32))
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = 2
	jD = jC - 1
	if jD != 0 {
		jC = jD
		gr = gr + 4
		goto em
	}
C:
	jE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ka = *(*int64)(unsafe.Add(a, uint32(jE+16)))
	jF = base.I32_wrap_i64(ka)
	if jF&1 == 0 {
		goto en
	}
	jG = base.I32_wrap_i64(int64(uint64(ka) >> 56))
eo:
	q3 = *(*int32)(unsafe.Add(a, uint32(jE)))
	jH = 2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3+(jG^-1)<<(uint(jH)%32)+aJ<<(uint(jH)%32))))
	m.G0 = v
	m.StepsLeft = b
	return q4
ek:
	bK = am + ad<<2
	jy = jx
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 8589934594
	*(*int64)(unsafe.Add(a, uint32(bK))) = eq
	*(*int64)(unsafe.Add(a, uint32(bK+24))) = eq
	*(*int64)(unsafe.Add(a, uint32(bK+16))) = eq
	jz = 8
	*(*int64)(unsafe.Add(a, uint32(bK+jz))) = eq
	gq = jy + jz
	if gq != gp&2147483640 {
		bK = bK + 32
		jy = gq
		goto ep
	}
	if jw == 0 {
		goto C
	}
	jA = gq
	goto el
en:
	q2 = *(*int32)(unsafe.Add(a, uint32(jF+12)))
	jG = q2
	goto eo
aZ:
	if at == 0 {
		goto eq
	}
	jI = ap + 17
er:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+1)))
	cr = base.B2i32(q6&32 == 0)
	goto a0
eq:
	jI = aq
	goto er
a1:
	if cr != 0 {
		gH = bo
		gI = ao
		gJ = g
		gK = z
		j1 = A
		j2 = ap
		goto bl
	}
	d3 = base.B2i32(ae == 0)
	goto a2
a3:
	if d3 == 0 {
		goto es
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t+12)))
	q9 = base.B2i32(cs&8192 == 0)
	if cs&8192 == 0 {
		jN = q9
		gu = ao
		gv = g
		gw = cs
		goto a8
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ra = *(*int32)(unsafe.Add(a, uint32(ao)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ra+8)))
	if d5&1 != 0 {
		goto et
	}
	rb = *(*int32)(unsafe.Add(a, uint32(d5+16)))
	gs = rb
eu:
	rc = base.B2i32(gs == d4)
	if gs == d4 {
		gt = rc
		ag = d5
		bM = d4
		bN = cs
		goto q
	}
	rd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	re = *(*int32)(unsafe.Add(a, uint32(t+8)))
	d6 = re
	d7 = rd
	d8 = d4
	d9 = cs
	goto a4
es:
	gt = d3
	ag = t
	bM = g
	bN = ap
	goto q
et:
	gs = int32(uint32(d5)>>1) & 7
	goto eu
a5:
	m.StepsLeft = b - 1
	rg = Fn8908(m, d6, d9, d8, d7)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		G = d6
		H = d7
		I = d8
		J = z
		K = A
		L = cr
		N = t
		O = d9
		P = aq
		Q = ar
		R = aK
		S = ae
		T = aL
		U = aM
		V = aN
		W = aO
		X = aP
		Z = at
		aa = aQ
		Y = 9
		goto a
	}
	jJ = rg
	goto a6
a7:
	if ag&1 != 0 {
		goto ev
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	jL = rj & 4
	if jL != 0 {
		jS = jL
		bO = ag
		jT = bM
		gx = bN
		goto bb
	}
	jM = z + A<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(jM))) = ag
	if ae != 0 {
		gB = jM
		gC = ag
		gD = bM
		gE = z
		gF = A
		gG = bN
		goto r
	}
	m.G0 = v
	m.StepsLeft = b
	return 0
ev:
	jK = z + A<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(jK))) = ag
	if ae != 0 {
		gB = jK
		gC = ag
		gD = bM
		gE = z
		gF = A
		gG = bN
		goto r
	}
	m.G0 = v
	m.StepsLeft = b
	return 0
a9:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	jP = base.B2i32(jO&4 == 0)
	if jO&4 == 0 {
		jV = jP
		jW = gu
		jX = gv
		gz = z
		gA = A
		jY = gw
		goto bh
	}
	jQ = jP
	jR = t
	goto ba
bc:
	jU = 4
	rm = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	rn = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	ro = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	rp = *(*int32)(unsafe.Add(a, uint32(bO+jU)))
	ea = z + A<<2 - jU
	eb = rp
	ec = rm
	ed = rn
	ee = ro
	goto bd
be:
	m.StepsLeft = b - 1
	rr = Fn8908(m, ec, ed, ee, eb)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		G = ea
		H = eb
		I = ec
		J = ed
		K = ee
		L = cr
		N = t
		O = gx
		P = aq
		Q = ar
		R = aK
		S = ae
		T = aL
		U = aM
		V = aN
		W = aO
		X = aP
		Z = at
		aa = aQ
		Y = 10
		goto a
	}
	gy = rr
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(ea))) = gy
	m.G0 = v
	m.StepsLeft = b
	return 0
bi:
	jZ = gz + gA<<2 - 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = t
	j0 = jZ
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 4789
	m.G0 = v
	m.StepsLeft = b
	return 0
bm:
	m.StepsLeft = b - 1
	rx = Fn8910(m, gH, gJ, gI, t, gK, 0)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		G = gH
		H = gI
		I = gJ
		J = gK
		K = j1
		L = cr
		N = t
		O = j2
		P = aq
		Q = ar
		R = aK
		S = ae
		T = aL
		U = aM
		V = aN
		W = aO
		X = aP
		Z = at
		aa = aQ
		Y = 11
		goto a
	}
	j3 = rx
	goto bn
bo:
	m.G0 = v
	m.StepsLeft = b
	return j3
}
func Fn9441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, i9, ja, jb, jc, jd, P, je, jf, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, jv, I, Z, aa, aQ, ab, gs, gt int32
	var gu, gv, L, J, G, A, B, C, D, E, F, jw, jx, jy, jz, jA int32
	var jB, jC, e, jD, jE, gw, b, ex, jF, c4, ey, ez, eA, gx, eB, c5 int32
	var c6, jG, gy, jH, jI, eC, jJ, gz, gA, V, jK, gB, a0, W, jL, gC int32
	var b8, jM, gD, jN, jO, c7, jP, jQ, jR, b9, jS, bb, jT, jU, jV, bc int32
	var jW, jX, jY, ca, cb, cc, cd, jZ, j0, j1, aT, bd, by, eD, c8, c9 int32
	var j2, j3, j4, ce, j5, be, j6, j7, j8, bf, j9, ka, kb, cf, cg, ch int32
	var ci, kc, kd, ke, ae, aR, aU, bg, aS, gE, kf, gF, da, aV, kg, kh int32
	var ki, aJ, kj, gG, eE, cj, kk, kl, km, gH, bh, gI, kn, eF, ko, gJ int32
	var gK, ck, bz, bA, bB, kp, kq, kr, bi, ks, kt, ku, cl, cm, cn, co int32
	var kv, kw, kx, bj, bk, bC, bl, bD, bE, db, bF, ky, cp, dc, kz, kA int32
	var kB, eG, kC, a1, bm, a2, bG, bH, gL, bI, bJ, dd, bK, kD, gM, de int32
	var kE, kF, kG, df, kH, kI, kJ, eH, kK, bL, bM, cq, bN, bO, dg, cr int32
	var cs, dh, ct, kL, di, eI, kM, kN, kO, gN, d, bn, dj, dk, a3, a4 int32
	var bP, bo, H, bQ, kP, dl, kQ, eJ, gO, kR, dm, cu, z, kS, kT, kU int32
	var gP, kV, dn, eK, X, kW, gQ, gR, gS, gT, Q, N, O, R, S, T int32
	var bp, do, ac, eL, aW, ad, Y, kX, kY, kZ, k0, af, k1, eM, k2, k3 int32
	var k4, k5, k6, gU, k7, k8, bR, gV, k9, la, lb, lc, ld, le, lf, gW int32
	var lg, cv, gX, lh, gY, li, eN, lj, gZ, lk, ll, g0, lm, g1, ln, lo int32
	var g2, eO, lp, lq, lr, ls, lt, lu, lv, g3, lw, lx, ly, eP, lz, dp int32
	var lA, lB, g4, dq, eQ, lC, eR, lD, lE, dr, ds, eS, lF, lG, eT, eU int32
	var eV, lH, lI, g5, lJ, g6, lK, g7, g8, lL, lM, dt, du, dv, cw, lN int32
	var dw, lO, lP, lQ, lR, lS, cx, lT, lU, lV, lW, lX, dx, eW, eX, g9 int32
	var eY, lY, lZ, l5, l6, l7, l8, l9, ha, ma, hb, bq, hc, mb, mc, eZ int32
	var hd, he, dy, md, hf, me, mf, hg, bS, mg, mh, mi, mj, mk, ml, mm int32
	var mn, cy, mo, mp, mq, hh, mr, a5, ms, e0, cz, hi, hj, hk, hl, hm int32
	var cA, dz, dA, mt, mu, mv, ag, dB, a6, ah, mw, mx, bT, my, hn, mz int32
	var mA, mB, mC, mD, cB, mE, ho, hp, mF, hq, cC, cD, e1, mG, mH, mI int32
	var e2, e3, e4, e5, mJ, mK, mL, hr, br, e6, dC, bU, mM, e7, hs, dD int32
	var bV, cE, mN, ht, dE, mO, mP, hu, e8, mQ, hv, hw, hx, dF, dG, cF int32
	var a7, bW, ap, cG, ai, aj, ak, al, am, an, mR, mS, dH, a8, mT, mU int32
	var mV, mW, mX, dI, aX, aY, mY, bs, hy, e9, dJ, mZ, hz, m0, hA, hB int32
	var hC, hD, hE, m1, m2, m3, dK, bX, bY, cH, dL, bZ, b0, b1, m4, m5 int32
	var m6, m7, m8, m9, aK, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var dM, hF, fa, fb, fc, fd, fe, ff, fg, fh, fi, nl, nm, nn, no, np int32
	var nq, nr, hG, ns, hH, bt, hI, nt, nu, fj, hJ, hK, dN, nv, hL, nw int32
	var nx, hM, aq, ny, nz, nA, nB, nC, nD, nE, nF, aL, nG, nH, nI, hN int32
	var nJ, dO, nK, hO, hP, fk, fl, aZ, fm, fn, fo, a9, bu, nL, fp, cI int32
	var fq, hQ, hR, hS, hT, hU, fr, hV, hW, nM, hX, hY, nN, hZ, h0, h1 int32
	var nO, nP, nQ, dP, cJ, cK, cL, dQ, cM, cN, cO, nR, cP, nS, nT, nU int32
	var nV, nW, aM, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, dR, fs int32
	var ft, fu, fv, fw, fx, fy, fz, h2, fA, n8, n9, oa, ob, oc, od, oe int32
	var h3, of, h4, bv, h5, og, oh, fB, h6, h7, dS, oi, h8, oj, ok, h9 int32
	var ar, ol, om, on, oo, op, oq, or, os, aN, ot, ou, ov, ia, ow, fC int32
	var ox, ib, ic, id, ie, ig, ih, b2, dT, dU, dV, dW, cQ, oy, oz, oA int32
	var cR, cS, cT, cU, oB, oC, oD, b3, dX, dY, dZ, d0, bw, d1, d2, b4 int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, oE, ii, oF, ij, ik, oG, d3, d4 int32
	var d5, d6, d7, d8, d9, oH, c3, oI, oJ, oK, oL, oM, aO, oN, oO, oP int32
	var oQ, oR, oS, oT, oU, oV, oW, oX, ea, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, il, fL, oY, oZ, o0, o1, o2, o3, o4, im, o5, in, bx, io, o6 int32
	var o7, fM, ip, iq, eb, o8, ir, o9, pa, is, as, pb, pc, pd, pe, pf int32
	var pg, ph, pi, aP, pj, pk, pl, it, pm, iu, at, au, av, aw, ax, ao int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, pn, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, po, iv, pp int32
	var pq, pr, ps, pt, pu, pv, iw, pw, px, py, pz, pA, pB, pC, ix, pD int32
	var pE, b5, f4, pF, iy, pG, pH, pI, pJ, pK, pL, pM, pN, iz, pO, pP int32
	var pQ, pR, pS, pT, pU, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, pV, iA, pW, pX, pY, pZ, p0, p1 int32
	var p2, iB, p3, p4, p5, p6, p7, p8, p9, iC, qa, qb, f5, qc, iD, iE int32
	var qd, qe, qf, qg, qh, qi, qj, qk, iF, ql, qm, qn, qo, qp, qq, qr int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, qs, iG, qt, qu, qv, qw, qx, qy, qz, iH, qA, qB, qC int32
	var qD, qE, qF, qG, iI, qH, qI, b6, gq, qJ, iJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, iK, qS, qT, qU, qV, qW, qX, qY, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, qZ, i4 int32
	var q0, q1, q2, q3, q4, q5, q6, i5, q7, q8, q9, ra, rb, rc, rd, i6 int32
	var re, rf, b7, gr, rg, i7, rh, ri, rj, rk, rl, rm, rn, ro, i8, rp int32
	var rq, rr, rs, rt, ru, rv, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, rw, rx, ry, rz, rA, rB, U int32
	var rC, rD, rE int32
	var rF, rG, ev, rH, rI, rJ, rK, rL, rM, ew, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, ba, rV, rW, rX, rY, rZ, r0 int64
	_, _, _, _ = pG, qd, qK, rh
	K = 0
	i9 = m.G1
	if i9 == 2 {
		goto w
	}
	I = l0
	Z = l1
	aa = l2
	aQ = l3
	ab = l4
	gs = K
	gt = K
	gu = K
	gv = K
	L = K
	J = K
	G = K
	A = K
	B = K
	C = K
	D = K
	E = K
	F = K
x:
	jw = m.G1
	if jw == 2 {
		goto y
	}
	e = K
z:
	jD = m.G1
	if jD == 0 {
		goto A
	}
	b = gs
	ex = gt
B:
	jF = m.G1
	if jF|ex == 0 {
		goto C
	}
	eB = ex
	c5 = gu
	c6 = gv
D:
	jG = m.G1
	gy = 0
	if base.B2i32(jG == gy)|base.B2i32(e == gy) != 0 {
		goto E
	}
	eC = eB
F:
	jJ = m.G1
	if jJ == 0 {
		at = I
		au = Z
		av = aa
		aw = aQ
		ax = ab
		ao = eC
		ay = c5
		az = c6
		aA = L
		aB = J
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	gz = eC
	gA = c5
	V = c6
G:
	jK = m.G1
	if jK == 0 {
		goto H
	}
	a0 = gz
	W = gA
I:
	jL = m.G1
	if jL == 0 {
		goto J
	}
	b8 = a0
K:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	jO = m.G1
	if jO != 0 {
		goto N
	}
	c7 = I + 184
O:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	b9 = c7
Q:
	jS = m.G1
	if jS != 0 {
		goto R
	}
	bb = (ab + 1) & 65535
S:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	bc = b8
U:
	jW = m.G1
	if jW == 0 {
		goto V
	}
	ca = I
	cb = Z
	cc = aa
	cd = b9
W:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	j1 = m.G1
	if j1 == 0 {
		at = ca
		au = cb
		av = cc
		aw = cd
		ax = bb
		ao = bc
		ay = W
		az = V
		aA = L
		aB = J
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	aT = ca
	bd = cb
	by = cc
	eD = cd
	c8 = bb
	c9 = bc
Z:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	ce = eD
ab:
	j5 = m.G1
	if j5 != 0 {
		goto ac
	}
	be = (c8 + 1) & 65535
ad:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	bf = c9
af:
	j9 = m.G1
	if j9 == 0 {
		goto ag
	}
	cf = aT
	cg = bd
	ch = by
	ci = ce
ah:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	ke = m.G1
	if ke == 0 {
		at = cf
		au = cg
		av = ch
		aw = ci
		ax = be
		ao = bf
		ay = W
		az = V
		aA = L
		aB = J
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	ae = cf
	aR = cg
	aU = ch
	bg = ci
	aS = be
	gE = bf
ak:
	kf = m.G1
	if kf == 0 {
		goto al
	}
	da = gE
	aV = W
am:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	aJ = da
ao:
	kj = m.G1
	if kj == 0 {
		goto ap
	}
	eE = V
	cj = L
aq:
	kk = m.G1
	if kk == 0 {
		goto ar
	}
	ck = bg
	bz = eE
	bA = cj
	bB = J
as:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	bi = aJ
au:
	ks = m.G1
	if ks == 0 {
		goto av
	}
	cl = ae
	cm = aR
	cn = aU
	co = ck
aw:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	kx = m.G1
	if kx == 0 {
		at = cl
		au = cm
		av = cn
		aw = co
		ax = aS
		ao = bi
		ay = aV
		az = bz
		aA = bA
		aB = bB
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	bj = cl
	bk = cm
	bC = cn
	bl = co
	bD = bi
	bE = bz
	db = bA
	bF = bB
c:
	ky = m.G1
	if ky == 0 {
		goto az
	}
	cp = aV
	dc = db
aA:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	eG = bD
aC:
	kC = m.G1
	if kC == 0 {
		d = bj
		bn = bk
		dj = bC
		dk = bl
		a3 = aS
		a4 = eG
		bP = cp
		bo = bE
		H = dc
		bQ = bF
		goto h
	}
	a1 = bj
	bm = bk
	a2 = bC
	bG = bl
	bH = aS
	gL = eG
	bI = cp
	bJ = bE
	dd = dc
	bK = bF
aD:
	kD = m.G1
	if kD == 0 {
		goto aE
	}
	de = gL
aF:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	kG = m.G1
	if kG != 0 {
		goto aI
	}
	df = 1
aJ:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 13) != 0 {
		goto aK
	}
	eH = de
aL:
	kK = m.G1
	if kK == 0 {
		d = a1
		bn = bm
		dj = a2
		dk = bG
		a3 = bH
		a4 = eH
		bP = bI
		bo = bJ
		H = df
		bQ = bK
		goto h
	}
	bL = a1
	bM = bm
	cq = a2
	bN = bG
	bO = bH
	dg = eH
	cr = bI
	cs = bJ
	dh = df
	ct = bK
d:
	kL = m.G1
	if kL == 0 {
		goto aM
	}
	di = dg
	eI = dh
aN:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
	gN = di
aP:
	d = bL
	bn = bM
	dj = cq
	dk = bN
	a3 = bO
	a4 = gN
	bP = cr
	bo = cs
	H = eI
	bQ = ct
h:
	kP = m.G1
	if kP != 0 {
		goto aQ
	}
	dl = base.B2i32(uint32(dj) < 2)
aR:
	kQ = m.G1
	if kQ == 0 {
		goto aS
	}
	dm = dl
	cu = dk
	z = G
aT:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 15) != 0 {
		goto aU
	}
aV:
	kU = m.G1
	if kU == 0 {
		goto aW
	}
	dn = dm
	eK = bP
	X = bQ
aX:
	kW = m.G1
	if kW == 0 {
		goto aY
	}
	gR = dn
	gS = a4
	gT = eK
	Q = bo
	N = A
	O = B
	R = D
	S = E
	T = F
aZ:
	bp = bn
	do = gR
	ac = cu
	eL = a3
	aW = gS
	ad = gT
	Y = C
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(e == 16) != 0 {
		goto a1
	}
a2:
	kZ = m.G1
	if kZ == 0 {
		goto a3
	}
	af = eL
a4:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(e == 17) != 0 {
		goto a5
	}
	dp = do
a6:
	lA = m.G1
	if lA == 0 {
		goto a7
	}
	dq = bp
	eQ = dp
a8:
	lC = m.G1
	if lC == 0 {
		goto a9
	}
	dr = dq
	ds = eQ
	eS = aW
ba:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(e == 18) != 0 {
		goto bb
	}
bc:
	eT = dr
	eU = ds
	eV = eS
bd:
	lH = m.G1
	if lH == 0 {
		goto be
	}
	dt = eT
	du = eU
	dv = af
	cw = eV
bf:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 19) != 0 {
		goto bg
	}
	a5 = dv
bh:
	ms = m.G1
	if ms == 0 {
		goto bi
	}
	cA = dt
	dz = du
	dA = cw
bj:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(e == 20) != 0 {
		goto bk
	}
bl:
	mv = m.G1
	if mv == 0 {
		goto bm
	}
	ag = cA
	dB = dz
	a6 = a5
	ah = dA
e:
	mw = m.G1
	if mw == 0 {
		goto bn
	}
	bT = dB
bo:
	my = m.G1
	if bT != 0 {
		goto bp
	}
	hn = 1
bq:
	if hn != 0 {
		goto br
	}
	e2 = bT
	e3 = ac
	e4 = a6
	e5 = ad
bs:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 24) != 0 {
		goto bt
	}
	hr = e2
bu:
	br = hr
	e6 = e3
	dC = e4
	bU = e5
i:
	mM = m.G1
	if mM == 0 {
		goto bv
	}
	dD = e6
	bV = dC
	cE = Y
bw:
	mN = m.G1
	if mN == 0 {
		goto bx
	}
	dE = dD
by:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(e == 25) != 0 {
		goto bz
	}
bA:
	hu = br
	e8 = dE
bB:
	mQ = m.G1
	if mQ == 0 {
		goto bC
	}
	hx = hu
bD:
	dF = ag
	dG = hx
	cF = e8
	a7 = bV
	bW = ah
	ap = bU
	cG = Q
	ai = N
	aj = O
	ak = cE
	al = R
	am = S
	an = T
f:
	mR = m.G1
	if mR == 0 {
		goto bE
	}
	dH = dF
	a8 = dG
bF:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(e == 26) != 0 {
		goto bG
	}
bH:
	mV = m.G1
	if mV == 0 {
		goto bI
	}
	dI = dH
	aX = cF
	aY = cG
bJ:
	mY = m.G1
	if mY == 0 {
		goto bK
	}
	dK = dI
	bX = a8
	bY = aX
	cH = a7
	dL = bW
	bZ = ap
	b0 = aY
	b1 = X
bL:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(e == 27) != 0 {
		goto bM
	}
	dO = dL
bN:
	nK = m.G1
	if nK == 0 {
		goto bO
	}
	fk = dK
	fl = bX
	aZ = bY
	fm = cH
	fn = dO
	fo = bZ
	a9 = b0
	bu = b1
j:
	nL = m.G1
	if nL == 0 {
		goto bP
	}
	dP = fk
	cJ = fl
	cK = aZ
	cL = fm
	dQ = fn
	cM = fo
	cN = a9
	cO = H
bQ:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 28) != 0 {
		goto bR
	}
	fC = dQ
bS:
	ox = m.G1
	if ox != 0 {
		goto bT
	}
	ib = base.B2i32(bu&1 == 0)
	if bu&1 == 0 {
		at = d
		au = ib
		av = cJ
		aw = cK
		ax = cL
		ao = fC
		ay = cM
		az = cN
		aA = cO
		aB = bu
		aC = z
		aD = ai
		aE = aj
		aF = ak
		aG = al
		aH = am
		aI = an
		goto b
	}
	ic = ib
	id = 220
bU:
	ie = ic
	ig = cJ
	ih = cK
	b2 = fC
	dT = cM
	dU = cN
	dV = cO
	dW = bu
	cQ = id
bV:
	oy = m.G1
	if oy == 0 {
		goto bW
	}
	cR = d
	cS = ie
	cT = ig
	cU = ih
bX:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(e == 29) != 0 {
		goto bY
	}
bZ:
	oD = m.G1
	if oD == 0 {
		at = cR
		au = cS
		av = cT
		aw = cU
		ax = cQ
		ao = b2
		ay = dT
		az = dU
		aA = dV
		aB = dW
		aC = z
		aD = ai
		aE = aj
		aF = ak
		aG = al
		aH = am
		aI = an
		goto b
	}
	b3 = cR
	dX = cS
	dY = cT
	dZ = cU
	d0 = cQ
	bw = b2
	d1 = dT
	d2 = dU
	b4 = dV
	cV = dW
	cW = z
	cX = ai
	cY = aj
	cZ = ak
	c0 = al
	c1 = am
	c2 = an
k:
	oE = m.G1
	if oE == 0 {
		goto b0
	}
	d3 = b3
	d4 = dX
	d5 = dY
	d6 = dZ
	d7 = d0
	d8 = d1
	d9 = d2
b1:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(e == 30) != 0 {
		goto b2
	}
	iu = bw
b3:
	at = d3
	au = d4
	av = d5
	aw = d6
	ax = d7
	ao = iu
	ay = d8
	az = d9
	aA = b4
	aB = cV
	aC = cW
	aD = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	aI = c2
b:
	pn = m.G1
	if pn == 0 {
		goto b4
	}
	fN = at
	fO = au
	fP = av
	fQ = aw
	fR = ax
	fS = ao
	fT = ay
	fU = az
	fV = aA
	fW = aB
	fX = aC
	fY = aD
	fZ = aE
	f0 = aF
	f1 = aG
	f2 = aH
	f3 = aI
b5:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(e == 31) != 0 {
		goto b6
	}
b7:
	pU = m.G1
	if pU == 0 {
		goto b8
	}
	ec = fN
	ed = fO
	ee = fP
	ef = fQ
	eg = fR
	eh = b
	ei = fS
	ej = e
	ek = fT
	el = fU
	em = fV
	en = fW
	eo = fX
	ep = fY
	eq = fZ
	er = f0
	es = f1
	et = f2
	eu = f3
l:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(ej == 32) != 0 {
		goto b9
	}
ca:
	qr = m.G1
	if qr == 0 {
		goto cb
	}
	f6 = ec
	f7 = ed
	f8 = ee
	f9 = ef
	ga = eg
	gb = eh
	gc = ei
	gd = ej
	ge = ek
	gf = el
	gg = em
	gh = en
	gi = eo
	gj = ep
	gk = eq
	gl = er
	gm = es
	gn = et
	gp = eu
cc:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(gd == 33) != 0 {
		goto cd
	}
ce:
	qY = m.G1
	if qY == 0 {
		goto cf
	}
	iL = f6
	iM = f7
	iN = f8
	iO = f9
	iP = ga
	iQ = gb
	iR = gc
	iS = gd
	iT = ge
	iU = gf
	iV = gg
	iW = gh
	iX = gi
	iY = gj
	iZ = gk
	i0 = gl
	i1 = gm
	i2 = gn
	i3 = gp
cg:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(iS == 34) != 0 {
		goto ch
	}
ci:
	rv = m.G1
	if rv == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 72
	jd = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(P)))
	jf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(P)+20))
	jj = *(*int32)(unsafe.Add(a, uint32(P)+24))
	jk = *(*int32)(unsafe.Add(a, uint32(P)+28))
	jl = *(*int32)(unsafe.Add(a, uint32(P)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(P)+36))
	jn = *(*int32)(unsafe.Add(a, uint32(P)+40))
	jo = *(*int32)(unsafe.Add(a, uint32(P)+44))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+48))
	jq = *(*int32)(unsafe.Add(a, uint32(P)+52))
	jr = *(*int32)(unsafe.Add(a, uint32(P)+56))
	js = *(*int32)(unsafe.Add(a, uint32(P)+60))
	jt = *(*int32)(unsafe.Add(a, uint32(P)+64))
	ju = *(*int32)(unsafe.Add(a, uint32(P)+68))
	jv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	I = je
	Z = jv
	aa = jf
	aQ = jg
	ab = jh
	gs = ji
	gt = jj
	gu = jk
	gv = jl
	L = jm
	J = jn
	G = jo
	A = jp
	B = jq
	C = jr
	D = js
	E = jt
	F = ju
	goto x
a:
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = y
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA + 4
	rB = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(U)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(U)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = x
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE + 72
	m.StepsLeft = c
	return 0
y:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	e = jC
	goto z
A:
	jE = m.G0
	gw = jE - 176
	m.G0 = gw
	b = gw
	ex = base.B2i32(9999 < uint32(ab))
	goto B
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(I+468)))
	ey = *(*int32)(unsafe.Add(a, uint32(I+464)))
	ez = b - ey
	if uint32(b) < uint32(ey) {
		goto ck
	}
	eA = ez
cl:
	gx = base.B2i32(uint32(eA) <= uint32(c4))
	if uint32(eA) <= uint32(c4) {
		gz = gx
		gA = c4
		V = ez
		goto G
	}
	eB = gx
	c5 = c4
	c6 = ez
	goto D
ck:
	eA = ey - b
	goto cl
E:
	m.StepsLeft = c - 1
	jH = Fn9372(m, I, ab)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		f = I
		g = Z
		h = aa
		i = aQ
		j = ab
		k = b
		l = eB
		n = c5
		o = c6
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 0
		goto a
	}
	eC = jH
	goto F
H:
	gB = *(*int32)(unsafe.Add(a, uint32(I+196)))
	a0 = gB
	W = gB - 153
	goto I
J:
	switch W {
	case 0:
		ae = I
		aR = Z
		aU = aa
		bg = aQ
		aS = ab
		gE = a0
		goto ak
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		bL = I
		bM = Z
		cq = aa
		bN = aQ
		bO = ab
		dg = a0
		cr = W
		cs = V
		dh = L
		ct = J
		goto d
	case 12:
		a1 = I
		bm = Z
		a2 = aa
		bG = aQ
		bH = ab
		gL = a0
		bI = W
		bJ = V
		dd = L
		bK = J
		goto aD
	case 13:
		aT = I
		bd = Z
		by = aa
		eD = aQ
		c8 = ab
		c9 = a0
		goto Z
	default:
	}
	gC = base.B2i32(a0 != 116)
	if a0 != 116 {
		bL = I
		bM = Z
		cq = aa
		bN = aQ
		bO = ab
		dg = gC
		cr = W
		cs = V
		dh = L
		ct = J
		goto d
	}
	b8 = gC
	goto K
L:
	m.StepsLeft = c - 1
	Fn9339(m, I)
	a = m.M
	c = m.StepsLeft
	gD = 1
	jN = m.G1
	if jN == gD {
		f = I
		g = Z
		h = aa
		i = aQ
		j = ab
		k = b
		l = b8
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = gD
		goto a
	}
	goto M
N:
	c7 = aQ
	goto O
P:
	m.StepsLeft = c - 1
	jQ = Fn9485(m, I, c7)
	a = m.M
	c = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		f = I
		g = Z
		h = aa
		i = c7
		j = ab
		k = b
		l = b8
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 2
		goto a
	}
	b9 = jQ
	goto Q
R:
	bb = ab
	goto S
T:
	m.StepsLeft = c - 1
	jU = Fn9495(m, I, Z, b9, bb)
	a = m.M
	c = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = I
		g = Z
		h = aa
		i = b9
		j = bb
		k = b
		l = b8
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 3
		goto a
	}
	bc = jU
	goto U
V:
	if aa&1 != 0 {
		at = I
		au = Z
		av = aa
		aw = b9
		ax = bb
		ao = bc
		ay = W
		az = V
		aA = L
		aB = J
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	jY = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	ca = I + 276
	cb = I + 4
	cc = jX
	cd = jY
	goto W
X:
	m.StepsLeft = c - 1
	Fn9195(m, cb, ca, cc, cd, 234)
	a = m.M
	c = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		f = ca
		g = cb
		h = cc
		i = cd
		j = bb
		k = b
		l = bc
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 4
		goto a
	}
	goto Y
aa:
	m.StepsLeft = c - 1
	j3 = Fn9496(m, aT, bd)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		f = aT
		g = bd
		h = by
		i = eD
		j = c8
		k = b
		l = c9
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 5
		goto a
	}
	ce = j3
	goto ab
ac:
	be = c8
	goto ad
ae:
	m.StepsLeft = c - 1
	j7 = Fn9495(m, aT, bd, ce, be)
	a = m.M
	c = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		f = aT
		g = bd
		h = by
		i = ce
		j = be
		k = b
		l = c9
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 6
		goto a
	}
	bf = j7
	goto af
ag:
	if by&1 != 0 {
		at = aT
		au = bd
		av = by
		aw = ce
		ax = be
		ao = bf
		ay = W
		az = V
		aA = L
		aB = J
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	kb = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	cf = aT + 276
	cg = aT + 4
	ch = ka
	ci = kb
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn9195(m, cg, cf, ch, ci, 234)
	a = m.M
	c = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		f = cf
		g = cg
		h = ch
		i = ci
		j = be
		k = b
		l = bf
		n = W
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 7
		goto a
	}
	goto aj
al:
	gF = aS + 1
	da = gF & 65535
	aV = gF
	goto am
an:
	m.StepsLeft = c - 1
	kh = Fn9497(m, ae, aR, 6, bg, da)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		f = ae
		g = aR
		h = aU
		i = bg
		j = aS
		k = b
		l = da
		n = aV
		o = V
		p = L
		q = J
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 8
		goto a
	}
	aJ = kh
	goto ao
ap:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	eE = base.B2i32(gG != 87)
	cj = gG
	goto aq
ar:
	if eE != 0 {
		goto cm
	}
	bh = 2
cn:
	gI = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	kn = base.B2i32(bh != gI)
	if bh != gI {
		bj = ae
		bk = aR
		bC = aU
		bl = bg
		bD = aJ
		bE = kn
		db = bh
		bF = J
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aJ+32)))
	ko = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+(eF+ko)-1))))
	gK = base.B2i32(gJ != 58)
	if gJ != 58 {
		bj = ae
		bk = aR
		bC = aU
		bl = bg
		bD = aJ
		bE = gK
		db = bh
		bF = eF
		goto c
	}
	ck = aV & 65535
	bz = gK
	bA = bh
	bB = eF
	goto as
cm:
	kl = base.B2i32(cj != 144)
	if cj != 144 {
		bj = ae
		bk = aR
		bC = aU
		bl = bg
		bD = aJ
		bE = kl
		db = cj
		bF = J
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	if km != 0 {
		goto co
	}
	gH = 1
cp:
	bh = gH
	goto cn
co:
	gH = 2
	goto cp
at:
	m.StepsLeft = c - 1
	kq = Fn9495(m, ae, aR, aJ, ck)
	a = m.M
	c = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		f = ae
		g = aR
		h = aU
		i = ck
		j = aS
		k = b
		l = aJ
		n = aV
		o = bz
		p = bA
		q = bB
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 9
		goto a
	}
	bi = kq
	goto au
av:
	if aU&1 != 0 {
		at = ae
		au = aR
		av = aU
		aw = ck
		ax = aS
		ao = bi
		ay = aV
		az = bz
		aA = bA
		aB = bB
		aC = G
		aD = A
		aE = B
		aF = C
		aG = D
		aH = E
		aI = F
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	ku = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	cl = ae + 276
	cm = ae + 4
	cn = kt
	co = ku
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn9195(m, cm, cl, cn, co, 234)
	a = m.M
	c = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		f = cl
		g = cm
		h = cn
		i = co
		j = aS
		k = b
		l = bi
		n = aV
		o = bz
		p = bA
		q = bB
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 10
		goto a
	}
	goto ay
az:
	cp = aV & 65535
	dc = 0
	goto aA
aB:
	m.StepsLeft = c - 1
	kA = Fn9498(m, bj, bk, bD, bl, cp)
	a = m.M
	c = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		f = bj
		g = bk
		h = bC
		i = bl
		j = aS
		k = b
		l = bD
		n = cp
		o = bE
		p = dc
		q = bF
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 11
		goto a
	}
	eG = kA
	goto aC
aE:
	gM = base.B2i32(a2 == 0)
	if a2 == 0 {
		bL = a1
		bM = bm
		cq = a2
		bN = bG
		bO = bH
		dg = gM
		cr = bI
		cs = bJ
		dh = dd
		ct = bK
		goto d
	}
	de = gM
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn9339(m, a1)
	a = m.M
	c = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		f = a1
		g = bm
		h = a2
		i = bG
		j = bH
		k = b
		l = de
		n = bI
		o = bJ
		p = dd
		q = bK
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 12
		goto a
	}
	goto aH
aI:
	df = dd
	goto aJ
aK:
	m.StepsLeft = c - 1
	kI = Fn9499(m, a1, bm)
	a = m.M
	c = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		f = a1
		g = bm
		h = a2
		i = bG
		j = bH
		k = b
		l = de
		n = bI
		o = bJ
		p = df
		q = bK
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 13
		goto a
	}
	eH = kI
	goto aL
aM:
	di = (bO + 1) & 65535
	eI = 0
	goto aN
aO:
	m.StepsLeft = c - 1
	kN = Fn9498(m, bL, bM, 0, bN, di)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		f = bL
		g = bM
		h = cq
		i = bN
		j = bO
		k = b
		l = di
		n = cr
		o = cs
		p = eI
		q = ct
		r = G
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 14
		goto a
	}
	gN = kN
	goto aP
aQ:
	dl = dj
	goto aR
aS:
	if dl != 0 {
		b3 = d
		dX = bn
		dY = dl
		dZ = dk
		d0 = a3
		bw = a4
		d1 = bP
		d2 = bo
		b4 = H
		cV = bQ
		cW = G
		cX = A
		cY = B
		cZ = C
		c0 = D
		c1 = E
		c2 = F
		goto k
	}
	eJ = d + 196
	gO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	kR = base.B2i32(gO != 3)
	if gO != 3 {
		b3 = d
		dX = bn
		dY = eJ
		dZ = kR
		d0 = a3
		bw = a4
		d1 = bP
		d2 = bo
		b4 = H
		cV = bQ
		cW = G
		cX = A
		cY = B
		cZ = C
		c0 = D
		c1 = E
		c2 = F
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	dm = eJ
	cu = b + 128
	z = d + 156
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn9224(m, z, cu, a4)
	a = m.M
	c = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		f = d
		g = bn
		h = dm
		i = cu
		j = a3
		k = b
		l = a4
		n = bP
		o = bo
		p = H
		q = bQ
		r = z
		s = A
		t = B
		u = C
		v = D
		w = E
		x = F
		y = 15
		goto a
	}
	goto aV
aW:
	gP = 0
	kV = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = base.B2i32(kV != 3)
	eK = gP
	X = gP
	goto aX
aY:
	if dn != 0 {
		dF = bn
		dG = dn
		cF = cu
		a7 = a3
		bW = a4
		ap = eK
		cG = bo
		ai = A
		aj = B
		ak = C
		al = D
		am = E
		an = F
		goto f
	}
	gQ = a3 + 1
	gR = gQ
	gS = d + 196
	gT = 0
	Q = gQ & 65535
	N = d + 276
	O = d + 4
	R = d + 188
	S = d + 192
	T = d + 172
	goto aZ
a1:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		f = d
		g = bp
		h = do
		i = ac
		j = eL
		k = b
		l = aW
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 16
		goto a
	}
	goto a2
a3:
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	af = k0
	goto a4
a5:
	eM = 0
	k2 = m.G1
	if k2 == 2 {
		goto cq
	}
	bR = af
	gV = eM
cr:
	k9 = m.G1
	if k9 == 2 {
		goto cs
	}
	gW = eM
ct:
	lg = m.G1
	if lg == 0 {
		goto cu
	}
	cv = gV
	gX = eM
cv:
	lh = m.G1
	if lh == 0 {
		goto cw
	}
	eN = bR
cx:
	lj = m.G1
	gZ = 0
	if base.B2i32(lj == gZ)|base.B2i32(gW == gZ) != 0 {
		goto cy
	}
cz:
	ll = m.G1
	if ll == 0 {
		goto cA
	}
	g0 = eN
cB:
	lm = m.G1
	if lm == 0 {
		goto cC
	}
	g1 = g0
cD:
	ln = m.G1
	if ln == 0 {
		goto cE
	}
	g2 = cv
cF:
	eO = g2
m:
	lp = m.G1
	if lp == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lz = m.G1
	if lz == 1 {
		f = d
		g = bp
		h = do
		i = ac
		j = af
		k = b
		l = aW
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 17
		goto a
	}
	dp = eP
	goto a6
cq:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 8
	k6 = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(gU)))
	k8 = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	bR = k7
	gV = k8
	goto cr
cH:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = 0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = eN
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = cv
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 8
	eP = 0
	goto g
cs:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	gW = lf
	goto ct
cu:
	cv = 0
	gX = bR - 1
	goto cv
cw:
	switch gX {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		eO = cv
		goto m
	default:
		g1 = bR
		goto cD
	case 26, 156, 158, 159, 160, 161, 162, 163:
		g0 = bR
		goto cB
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bR*12)+uint32(_consts[67])))
	li = base.B2i32(gY == 0)
	if gY == 0 {
		eO = cv
		goto m
	}
	eN = li
	goto cx
cy:
	m.StepsLeft = c - 1
	Fn9721(m, 16916261, 16908044, 13365, 16834270)
	a = m.M
	c = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto cH
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	eP = 1
	goto g
cE:
	lo = *(*int32)(unsafe.Add(a, uint32(g1*12)+uint32(_consts[67])))
	g2 = base.B2i32(lo == 0)
	goto cF
cG:
	eP = eO
	goto g
a7:
	if dp != 0 {
		ag = bp
		dB = dp
		a6 = af
		ah = aW
		goto e
	}
	lB = base.B2i32(uint32(af-165) < 2)
	if uint32(af-165) < 2 {
		ag = bp
		dB = lB
		a6 = af
		ah = aW
		goto e
	}
	g4 = base.B2i32(af == 38)
	if af == 38 {
		ag = bp
		dB = g4
		a6 = af
		ah = aW
		goto e
	}
	dq = base.B2i32(ad&1 == 0)
	eQ = g4
	goto a8
a9:
	if dq != 0 {
		eT = dq
		eU = eQ
		eV = aW
		goto bd
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d+188)))
	lD = *(*int32)(unsafe.Add(a, uint32(d+172)))
	lE = *(*int32)(unsafe.Add(a, uint32(d+192)))
	dr = eR - lD
	ds = lE - eR
	eS = eR
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn9195(m, O, N, dr, ds, 242)
	a = m.M
	c = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		f = d
		g = dr
		h = ds
		i = ac
		j = af
		k = b
		l = eS
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 18
		goto a
	}
	goto bc
be:
	lI = *(*int32)(unsafe.Add(a, uint32(d+184)))
	if lI != 3 {
		fN = d
		fO = eT
		fP = eU
		fQ = ac
		fR = af
		fS = eV
		fT = ad
		fU = Q
		fV = H
		fW = X
		fX = z
		fY = N
		fZ = O
		f0 = Y
		f1 = R
		f2 = S
		f3 = T
		goto b5
	}
	g5 = d + 28
	lJ = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = lJ + 1
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	lK = *(*int32)(unsafe.Add(a, uint32(d+192)))
	g7 = d + 188
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lK - g8
	lL = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g8 - lL
	lM = *(*int32)(unsafe.Add(a, uint32(d)))
	rF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rF
	dt = b + 120
	du = g7
	dv = lM
	cw = g6
	goto bf
bg:
	dw = 0
	lO = m.G1
	if lO == 2 {
		goto cI
	}
	dx = dv
	eW = cw
	eX = dt
	g9 = dw
	eY = dw
cJ:
	lY = m.G1
	if lY == 2 {
		goto cK
	}
	ha = dw
cL:
	ma = m.G1
	if ma == 0 {
		goto cM
	}
	bq = g9
	hc = dw
cN:
	mb = m.G1
	if mb == 0 {
		goto cO
	}
cP:
	md = m.G1
	hf = 0
	if base.B2i32(md == hf)|base.B2i32(ha == hf) != 0 {
		goto cQ
	}
	hg = bq
cR:
	bS = hg
cS:
	mg = m.G1
	if mg == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	mr = m.G1
	if mr == 1 {
		f = d
		g = dt
		h = du
		i = ac
		j = dv
		k = b
		l = cw
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 19
		goto a
	}
	a5 = hh
	goto bh
cI:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 20
	lS = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(cx)))
	lU = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	lX = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	dx = lT
	eW = lX
	eX = lV
	g9 = lW
	eY = lU
	goto cJ
cU:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = dx
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = bq
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 20
	hh = 0
	goto n
cK:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ha = l9
	goto cL
cM:
	hb = *(*int32)(unsafe.Add(a, uint32(dx)))
	bq = hb
	hc = base.B2i32(hb == 0)
	goto cN
cO:
	if hc != 0 {
		goto o
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	hd = mc - eZ
	he = bq + eZ
	dy = (-12 - he) & 3
	if uint32(hd) < uint32(dy) {
		goto o
	}
	if !(uint32(hd-dy) < 16) {
		*(*int32)(unsafe.Add(a, uint32(bq+8))) = dy + eZ + 16
		bS = dy + (he + 12)
		goto cS
	}
o:
	goto cP
cQ:
	m.StepsLeft = c - 1
	me = Fn9150(m, dx, 16, 4)
	a = m.M
	c = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		goto cU
	}
	hg = me
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = eW
	*(*uint16)(unsafe.Add(a, uint32(bS)+2)) = uint16(eY)
	mh = 71
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(mh)
	rG = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = rG
	hh = bS
	goto n
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e0 == -1 {
		ec = d
		ed = e0
		ee = du
		ef = ac
		eg = a5
		eh = b
		ei = cw
		ej = e
		ek = ad
		el = Q
		em = H
		en = X
		eo = z
		ep = N
		eq = O
		er = Y
		es = R
		et = S
		eu = T
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hi = 0
	hj = base.B2i32(cz&31 == hi)
	if hj != hi {
		cA = b + 128
		dz = hj
		dA = cz
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = a5
	hk = cz + 4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hk
	hl = 1
	hm = e0 + hl
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hm
	dF = hm
	dG = hk
	cF = ac
	a7 = a5
	bW = cz
	ap = hl
	cG = Q
	ai = N
	aj = O
	ak = Y
	al = R
	am = S
	an = T
	goto f
bk:
	m.StepsLeft = c - 1
	Fn9224(m, z, cA, a5)
	a = m.M
	c = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		f = d
		g = cA
		h = dz
		i = ac
		j = a5
		k = b
		l = dA
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 20
		goto a
	}
	goto bl
bm:
	dF = cA
	dG = dz
	cF = ac
	a7 = a5
	bW = dA
	ap = 1
	cG = Q
	ai = N
	aj = O
	ak = Y
	al = R
	am = S
	an = T
	goto f
bn:
	mx = *(*int32)(unsafe.Add(a, uint32(ah)))
	bT = base.B2i32(mx != 165)
	goto bo
bp:
	hn = my
	goto bq
br:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(e == 21) != 0 {
		goto cV
	}
cW:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 22) != 0 {
		goto cX
	}
	cB = bT
cY:
	mE = m.G1
	if mE == 0 {
		goto cZ
	}
	cC = ac
	cD = a6
	e1 = ad
c0:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(e == 23) != 0 {
		goto c1
	}
c2:
	mI = m.G1
	if mI == 0 {
		goto c3
	}
	e2 = cB
	e3 = cC
	e4 = cD
	e5 = e1
	goto bs
cV:
	m.StepsLeft = c - 1
	Fn9339(m, d)
	a = m.M
	c = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		f = d
		g = ag
		h = bT
		i = ac
		j = a6
		k = b
		l = ah
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 21
		goto a
	}
	goto cW
cX:
	m.StepsLeft = c - 1
	mC = Fn9499(m, d, ag)
	a = m.M
	c = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		f = d
		g = ag
		h = bT
		i = ac
		j = a6
		k = b
		l = ah
		n = ad
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 22
		goto a
	}
	cB = mC
	goto cY
cZ:
	ho = ad & 1
	if ho != 0 {
		hp = *(*int32)(unsafe.Add(a, uint32(R)))
		mF = *(*int32)(unsafe.Add(a, uint32(T)))
		hq = *(*int32)(unsafe.Add(a, uint32(S)))
		cC = hp - mF
		cD = hq - hp
		e1 = hq
		goto c0
	}
	br = cB
	e6 = ho
	dC = a6
	bU = 1
	goto i
c1:
	m.StepsLeft = c - 1
	Fn9195(m, O, N, cC, cD, 242)
	a = m.M
	c = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		f = d
		g = ag
		h = cB
		i = cC
		j = cD
		k = b
		l = ah
		n = e1
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 23
		goto a
	}
	goto c2
c3:
	br = cB
	e6 = cC
	dC = cD
	bU = 1
	goto i
bt:
	m.StepsLeft = c - 1
	mK = Fn9498(m, d, ag, 0, 224, Q)
	a = m.M
	c = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		f = d
		g = ag
		h = e2
		i = e3
		j = e4
		k = b
		l = ah
		n = e5
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = Y
		v = R
		w = S
		x = T
		y = 24
		goto a
	}
	hr = mK
	goto bu
bv:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e7 == -1 {
		ec = d
		ed = ag
		ee = br
		ef = e7
		eg = dC
		eh = b
		ei = ah
		ej = e
		ek = bU
		el = Q
		em = H
		en = X
		eo = z
		ep = N
		eq = O
		er = Y
		es = R
		et = S
		eu = T
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dD = e7
	bV = hs
	cE = base.B2i32(hs&31 == 0)
	goto bw
bx:
	if cE != 0 {
		dE = b + 128
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV + 4
	ht = dD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ht
	hu = ht
	e8 = dD
	goto bB
bz:
	m.StepsLeft = c - 1
	Fn9224(m, z, dE, br)
	a = m.M
	c = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		f = d
		g = ag
		h = br
		i = dE
		j = bV
		k = b
		l = ah
		n = bU
		o = Q
		p = H
		q = X
		r = z
		s = N
		t = O
		u = cE
		v = R
		w = S
		x = T
		y = 25
		goto a
	}
	goto bA
bC:
	hv = *(*int32)(unsafe.Add(a, uint32(ah)))
	hw = base.B2i32(hv == 3)
	if hv == 3 {
		bp = ag
		do = hw
		ac = e8
		eL = bV
		aW = ah
		ad = bU
		Y = cE
		goto a0
	}
	hx = hw
	goto bD
bE:
	mS = *(*int32)(unsafe.Add(a, uint32(d)))
	dH = mS
	a8 = b + 128
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn9225(m, z, dH, a8)
	a = m.M
	c = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		f = d
		g = dH
		h = a8
		i = cF
		j = a7
		k = b
		l = bW
		n = ap
		o = cG
		p = H
		q = X
		r = z
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = an
		y = 26
		goto a
	}
	goto bH
bI:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dI = base.B2i32(H == 0)
	aX = mX
	aY = mW
	goto bJ
bK:
	if dI != 0 {
		fk = dI
		fl = a8
		aZ = aX
		fm = a7
		fn = bW
		fo = ap
		a9 = aY
		bu = X
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aY+aX<<2-4)))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	e9 = base.B2i32(hy != 140)
	if hy != 140 {
		fk = e9
		fl = a8
		aZ = aX
		fm = a7
		fn = bs
		fo = ap
		a9 = aY
		bu = ap
		goto j
	}
	if uint32(aX) <= 1 {
		f6 = d
		f7 = e9
		f8 = a8
		f9 = aX
		ga = a7
		gb = b
		gc = bs
		gd = e
		ge = ap
		gf = aY
		gg = H
		gh = ap
		gi = z
		gj = ai
		gk = aj
		gl = ak
		gm = al
		gn = am
		gp = an
		goto cc
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	if mZ != 140 {
		iL = d
		iM = e9
		iN = a8
		iO = aX
		iP = dJ
		iQ = b
		iR = bs
		iS = e
		iT = ap
		iU = aY
		iV = H
		iW = ap
		iX = z
		iY = ai
		iZ = aj
		i0 = ak
		i1 = al
		i2 = am
		i3 = an
		goto cg
	}
	hz = d + 28
	m0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = m0 + 1
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	hB = aX - 2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hB
	if hB != 0 {
		goto c4
	}
	hC = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hC
	hD = 8
	hE = *(*int32)(unsafe.Add(a, uint32(dJ+hD)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hE
	m1 = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bs+hD)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m1 + (m2 - hE)
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	m3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	rH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rI
	dK = hA
	bX = m3
	bY = b + 72
	cH = dJ
	dL = bs
	bZ = b - -64
	b0 = b + 56
	b1 = b + 48
	goto bL
c4:
	hC = aY + 4
	goto c5
bM:
	m5 = m.G1
	if m5 == 2 {
		goto c6
	}
	dM = bX
	hF = K
	fa = dK
	fb = bY
	fc = cH
	fd = bZ
	fe = dL
	ff = b0
	fg = b1
	fh = K
	fi = K
c7:
	nl = m.G1
	if nl == 2 {
		goto c8
	}
	hG = K
c9:
	ns = m.G1
	if ns == 0 {
		goto da
	}
	bt = hF
	hI = K
db:
	nt = m.G1
	if nt == 0 {
		goto dc
	}
dd:
	nv = m.G1
	hL = 0
	if base.B2i32(nv == hL)|base.B2i32(hG == hL) != 0 {
		goto de
	}
	hM = bt
df:
	aq = hM
dg:
	ny = m.G1
	if ny == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	nJ = m.G1
	if nJ == 1 {
		f = d
		g = dK
		h = bX
		i = bY
		j = cH
		k = b
		l = dL
		n = bZ
		o = b0
		p = H
		q = b1
		r = z
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = an
		y = 27
		goto a
	}
	dO = hN
	goto bN
c6:
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 - 44
	m9 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(aK)))
	nb = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	ne = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	nf = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	ng = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	nh = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	ni = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	nj = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	nk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dM = na
	hF = nj
	fa = nk
	fb = nc
	fc = ne
	fd = nf
	fe = ng
	ff = nh
	fg = ni
	fh = nd
	fi = nb
	goto c7
di:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = 0
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = dM
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = fh
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = fd
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = fe
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = ff
	*(*int32)(unsafe.Add(a, uint32(aL)+36)) = fg
	*(*int32)(unsafe.Add(a, uint32(aL)+40)) = bt
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 44
	hN = 0
	goto p
c8:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	hG = nr
	goto c9
da:
	hH = *(*int32)(unsafe.Add(a, uint32(dM)))
	bt = hH
	hI = base.B2i32(hH == 0)
	goto db
dc:
	if hI != 0 {
		goto q
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	hJ = nu - fj
	hK = bt + fj
	dN = (-12 - hK) & 3
	if uint32(hJ) < uint32(dN) {
		goto q
	}
	if !(uint32(hJ-dN) < 52) {
		*(*int32)(unsafe.Add(a, uint32(bt+8))) = dN + fj + 52
		aq = dN + (hK + 12)
		goto dg
	}
q:
	goto dd
de:
	m.StepsLeft = c - 1
	nw = Fn9150(m, dM, 52, 4)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto di
	}
	hM = nw
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = fe
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = fc
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = fh
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fa
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(fi)
	nz = 53
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(nz)
	rJ = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(aq)+44)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(ff)))
	*(*int64)(unsafe.Add(a, uint32(aq)+36)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(fb)))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = rM
	hN = aq
	goto p
bO:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hP = base.B2i32(hO != 2)
	if hO != 2 {
		at = d
		au = hP
		av = bX
		aw = bY
		ax = cH
		ao = dO
		ay = bZ
		az = b0
		aA = H
		aB = b1
		aC = z
		aD = ai
		aE = aj
		aF = ak
		aG = al
		aH = am
		aI = an
		goto b
	}
	ie = hP
	ig = bX
	ih = bY
	b2 = dO
	dT = bZ
	dU = b0
	dV = H
	dW = b1
	cQ = 233
	goto bV
bP:
	if aZ != 0 {
		goto dj
	}
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	fr = aZ
	hV = 0
dl:
	hW = d + 28
	nM = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = nM + 1
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fr
	if fr != 0 {
		goto dm
	}
	hY = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hY
	nN = *(*int32)(unsafe.Add(a, uint32(a9)))
	hZ = 8
	h0 = *(*int32)(unsafe.Add(a, uint32(nN+hZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(a9+aZ<<2-4)))
	nO = *(*int32)(unsafe.Add(a, uint32(h1+hZ)))
	nP = *(*int32)(unsafe.Add(a, uint32(h1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nO - h0 + nP
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ew
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	rN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	rO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rP
	dP = b + 112
	cJ = b + 104
	cK = b + 96
	cL = nQ
	dQ = hX
	cM = hV
	cN = b + 88
	cO = b + 80
	goto bQ
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ + (cI ^ -1)
	if cI != aZ-1 {
		goto do
	}
	hU = 0
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hU
	fr = cI
	hV = hQ
	goto dl
dj:
	fp = a9 + 4
	cI = 0
	fq = a9
dq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(fq)))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	if hR == 71 {
		goto r
	}
	if hR == 140 {
		goto r
	}
	hS = 4
	hT = cI + 1
	if hT != aZ {
		fp = fp + hS
		cI = hT
		fq = fq + hS
		goto dq
	}
	goto dk
do:
	hU = fp
	goto dp
dm:
	hY = a9
	goto dn
bR:
	cP = 0
	nS = m.G1
	if nS == 2 {
		goto dr
	}
	dR = cL
	fs = dQ
	ft = dP
	fu = cP
	fv = cJ
	fw = cM
	fx = cK
	fy = cN
	fz = cO
	h2 = cP
	fA = cP
ds:
	n8 = m.G1
	if n8 == 2 {
		goto dt
	}
	h3 = cP
du:
	of = m.G1
	if of == 0 {
		goto dv
	}
	bv = h2
	h5 = cP
dw:
	og = m.G1
	if og == 0 {
		goto dx
	}
dy:
	oi = m.G1
	h8 = 0
	if base.B2i32(oi == h8)|base.B2i32(h3 == h8) != 0 {
		goto dz
	}
	h9 = bv
dA:
	ar = h9
dB:
	ol = m.G1
	if ol == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ow = m.G1
	if ow == 1 {
		f = d
		g = dP
		h = cJ
		i = cK
		j = cL
		k = b
		l = dQ
		n = cM
		o = cN
		p = cO
		q = bu
		r = z
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = an
		y = 28
		goto a
	}
	fC = ia
	goto bS
dr:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 44
	nW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(aM)))
	nY = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	n2 = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	n3 = *(*int32)(unsafe.Add(a, uint32(aM)+28))
	n4 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	n5 = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	n6 = *(*int32)(unsafe.Add(a, uint32(aM)+40))
	n7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dR = nX
	fs = n7
	ft = nZ
	fu = n0
	fv = n1
	fw = n2
	fx = n3
	fy = n4
	fz = n5
	h2 = n6
	fA = nY
	goto ds
dD:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = 0
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ft
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = fw
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = fx
	*(*int32)(unsafe.Add(a, uint32(aN)+32)) = fy
	*(*int32)(unsafe.Add(a, uint32(aN)+36)) = fz
	*(*int32)(unsafe.Add(a, uint32(aN)+40)) = bv
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 44
	ia = 0
	goto s
dt:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	h3 = oe
	goto du
dv:
	h4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	bv = h4
	h5 = base.B2i32(h4 == 0)
	goto dw
dx:
	if h5 != 0 {
		goto t
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	fB = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	h6 = oh - fB
	h7 = bv + fB
	dS = (-12 - h7) & 3
	if uint32(h6) < uint32(dS) {
		goto t
	}
	if !(uint32(h6-dS) < 56) {
		*(*int32)(unsafe.Add(a, uint32(bv+8))) = dS + fB + 56
		ar = dS + (h7 + 12)
		goto dB
	}
t:
	goto dy
dz:
	m.StepsLeft = c - 1
	oj = Fn9150(m, dR, 56, 4)
	a = m.M
	c = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		goto dD
	}
	h9 = oj
	goto dA
dC:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = fw
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = fu
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fs
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(fA)
	om = 7
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(om)
	rQ = *(*int64)(unsafe.Add(a, uint32(fz)))
	*(*int64)(unsafe.Add(a, uint32(ar)+48)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(fv)))
	*(*int64)(unsafe.Add(a, uint32(ar)+20)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(ft)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = rU
	ia = ar
	goto s
bT:
	ic = dP
	id = cL
	goto bU
bW:
	oz = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	oA = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	cR = d + 276
	cS = d + 4
	cT = oz
	cU = oA
	goto bX
bY:
	m.StepsLeft = c - 1
	Fn9195(m, cS, cR, cT, cU, cQ)
	a = m.M
	c = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		f = cR
		g = cS
		h = cT
		i = cU
		j = cQ
		k = b
		l = b2
		n = dT
		o = dU
		p = dV
		q = dW
		r = z
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = an
		y = 29
		goto a
	}
	goto bZ
b0:
	if b4 == 0 {
		at = b3
		au = dX
		av = dY
		aw = dZ
		ax = d0
		ao = bw
		ay = d1
		az = d2
		aA = b4
		aB = cV
		aC = cW
		aD = cX
		aE = cY
		aF = cZ
		aG = c0
		aH = c1
		aI = c2
		goto b
	}
	ii = b3 + 28
	oF = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = oF + 1
	*(*int32)(unsafe.Add(a, uint32(ii))) = ij
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	ik = 8
	rV = *(*int64)(unsafe.Add(a, uint32(bw+ik)))
	oG = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rV
	d3 = oG
	d4 = b + 40
	d5 = b + 32
	d6 = b + 24
	d7 = ij
	d8 = b + 16
	d9 = b + ik
	goto b1
b2:
	c3 = 0
	oI = m.G1
	if oI == 2 {
		goto dE
	}
	ea = d3
	fD = d7
	fE = d4
	fF = c3
	fG = d5
	fH = bw
	fI = d6
	fJ = d8
	fK = d9
	il = c3
	fL = c3
dF:
	oY = m.G1
	if oY == 2 {
		goto dG
	}
	im = c3
dH:
	o5 = m.G1
	if o5 == 0 {
		goto dI
	}
	bx = il
	io = c3
dJ:
	o6 = m.G1
	if o6 == 0 {
		goto dK
	}
dL:
	o8 = m.G1
	ir = 0
	if base.B2i32(o8 == ir)|base.B2i32(im == ir) != 0 {
		goto dM
	}
	is = bx
dN:
	as = is
dO:
	pb = m.G1
	if pb == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	pm = m.G1
	if pm == 1 {
		f = d3
		g = d4
		h = d5
		i = d6
		j = d7
		k = b
		l = bw
		n = d8
		o = d9
		p = b4
		q = cV
		r = cW
		s = cX
		t = cY
		u = cZ
		v = c0
		w = c1
		x = c2
		y = 30
		goto a
	}
	iu = it
	goto b3
dE:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 44
	oM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(aO)))
	oO = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	oT = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	oU = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	oV = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	oW = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	oX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ea = oN
	fD = oX
	fE = oP
	fF = oQ
	fG = oR
	fH = oS
	fI = oT
	fJ = oU
	fK = oV
	il = oW
	fL = oO
	goto dF
dQ:
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = 0
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph + 4
	pi = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = fH
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = fI
	*(*int32)(unsafe.Add(a, uint32(aP)+32)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aP)+36)) = fK
	*(*int32)(unsafe.Add(a, uint32(aP)+40)) = bx
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 44
	it = 0
	goto u
dG:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 4
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	im = o4
	goto dH
dI:
	in = *(*int32)(unsafe.Add(a, uint32(ea)))
	bx = in
	io = base.B2i32(in == 0)
	goto dJ
dK:
	if io != 0 {
		goto v
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	fM = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	ip = o7 - fM
	iq = bx + fM
	eb = (-12 - iq) & 3
	if uint32(ip) < uint32(eb) {
		goto v
	}
	if !(uint32(ip-eb) < 56) {
		*(*int32)(unsafe.Add(a, uint32(bx+8))) = eb + fM + 56
		as = eb + (iq + 12)
		goto dO
	}
v:
	goto dL
dM:
	m.StepsLeft = c - 1
	o9 = Fn9150(m, ea, 56, 4)
	a = m.M
	c = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		goto dQ
	}
	is = o9
	goto dN
dP:
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = fH
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = fF
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fD
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(fL)
	pc = 7
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(pc)
	rW = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(as)+48)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(as)+20)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = r0
	it = as
	goto u
b4:
	m.G0 = b + 176
	m.StepsLeft = c
	return ao
b6:
	iv = 0
	pp = m.G1
	if pp == 2 {
		goto dR
	}
	iw = iv
dS:
	pw = m.G1
	if pw == 2 {
		goto dT
	}
	ix = iv
dU:
	pD = m.G1
	if pD == 0 {
		goto dV
	}
	f4 = iw
dW:
	pF = m.G1
	iy = 0
	if base.B2i32(pF == iy)|base.B2i32(ix == iy) != 0 {
		goto dX
	}
dY:
	pI = m.G1
	if pI == 0 {
		goto dZ
	}
d0:
	pT = m.G1
	if pT == 1 {
		f = fN
		g = fO
		h = fP
		i = fQ
		j = fR
		k = b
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
		y = 31
		goto a
	}
	goto b7
dR:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	iw = pv
	goto dS
d1:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	iz = 4
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + iz
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = f4
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + iz
	goto d0
dT:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	ix = pC
	goto dU
dV:
	pE = m.G0
	b5 = pE - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = 4758
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = 16868823
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(b5))) = 16936274
	f4 = b5
	goto dW
dX:
	m.StepsLeft = c - 1
	pG = Fn9792(m, 18700336, 17010044, f4)
	a = m.M
	c = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		goto d1
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	iA = 0
	pW = m.G1
	if pW == 2 {
		goto d2
	}
	iB = iA
d3:
	p3 = m.G1
	if p3 == 2 {
		goto d4
	}
	iC = iA
d5:
	qa = m.G1
	if qa == 0 {
		goto d6
	}
	f5 = iB
d7:
	qc = m.G1
	iD = 0
	if base.B2i32(qc == iD)|base.B2i32(iC == iD) != 0 {
		goto d8
	}
d9:
	qf = m.G1
	if qf == 0 {
		goto ea
	}
eb:
	qq = m.G1
	if qq == 1 {
		f = ec
		g = ed
		h = ee
		i = ef
		j = eg
		k = eh
		l = ei
		n = ek
		o = el
		p = em
		q = en
		r = eo
		s = ep
		t = eq
		u = er
		v = es
		w = et
		x = eu
		y = 32
		goto a
	}
	goto ca
d2:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 4
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	iB = p2
	goto d3
ec:
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = 0
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	iF = 4
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + iF
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = f5
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + iF
	goto eb
d4:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 4
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	iC = p9
	goto d5
d6:
	qb = *(*int32)(unsafe.Add(a, _consts[68]))
	f5 = qb
	goto d7
d8:
	iE = 1
	m.StepsLeft = c - 1
	qd = Fn9797(m, 17001210, 33, iE, f5)
	a = m.M
	c = m.StepsLeft
	qe = m.G1
	if qe == iE {
		goto ec
	}
	goto d9
ea:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	iG = 0
	qt = m.G1
	if qt == 2 {
		goto ed
	}
	iH = iG
ee:
	qA = m.G1
	if qA == 2 {
		goto ef
	}
	iI = iG
eg:
	qH = m.G1
	if qH == 0 {
		goto eh
	}
	gq = iH
ei:
	qJ = m.G1
	iJ = 0
	if base.B2i32(qJ == iJ)|base.B2i32(iI == iJ) != 0 {
		goto ej
	}
ek:
	qM = m.G1
	if qM == 0 {
		goto el
	}
em:
	qX = m.G1
	if qX == 1 {
		f = f6
		g = f7
		h = f8
		i = f9
		j = ga
		k = gb
		l = gc
		n = ge
		o = gf
		p = gg
		q = gh
		r = gi
		s = gj
		t = gk
		u = gl
		v = gm
		w = gn
		x = gp
		y = 33
		goto a
	}
	goto ce
ed:
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw - 4
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	iH = qz
	goto ee
en:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = 0
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	iK = 4
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + iK
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = gq
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + iK
	goto em
ef:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 4
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	iI = qG
	goto eg
eh:
	qI = m.G0
	b6 = qI - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = 4160
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = 16869288
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(b6))) = 16947659
	gq = b6
	goto ei
ej:
	m.StepsLeft = c - 1
	qK = Fn9792(m, 18700336, 17010044, gq)
	a = m.M
	c = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		goto en
	}
	goto ek
el:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	i4 = 0
	q0 = m.G1
	if q0 == 2 {
		goto eo
	}
	i5 = i4
ep:
	q7 = m.G1
	if q7 == 2 {
		goto eq
	}
	i6 = i4
er:
	re = m.G1
	if re == 0 {
		goto es
	}
	gr = i5
et:
	rg = m.G1
	i7 = 0
	if base.B2i32(rg == i7)|base.B2i32(i6 == i7) != 0 {
		goto eu
	}
ev:
	rj = m.G1
	if rj == 0 {
		goto ew
	}
ex:
	ru = m.G1
	if ru == 1 {
		f = iL
		g = iM
		h = iN
		i = iO
		j = iP
		k = iQ
		l = iR
		n = iT
		o = iU
		p = iV
		q = iW
		r = iX
		s = iY
		t = iZ
		u = i0
		v = i1
		w = i2
		x = i3
		y = 34
		goto a
	}
	goto ci
eo:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	i5 = q6
	goto ep
ey:
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = 0
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	i8 = 4
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + i8
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = gr
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + i8
	goto ex
eq:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	i6 = rd
	goto er
es:
	rf = m.G0
	b7 = rf - 16
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = 4164
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = 16869288
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(b7))) = 16971035
	gr = b7
	goto et
eu:
	m.StepsLeft = c - 1
	rh = Fn9792(m, 18700336, 17010044, gr)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto ey
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = aa
	Y = e3
	Z = e3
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
	B = ft
	Y = iF
	Z = iG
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
	cJ = 18105752
	goto k
m:
	cN = O * 20
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[69])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
	cP = 0
	Q = aA + 18105760
	R = fG
	S = aZ << 2
	T = aA + 18105772
	U = aA + 18105768
	V = aA + 18105764
	W = aA + 18105756
	X = aA + 18105752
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
		w = B
		y = Y
		z = Z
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
	dq = 18135180
	dr = 0
	goto aN
aP:
	aC = ac * 24
	gY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
	b9 = gY & 7
	dF = 1
	if uint32(dF) < uint32(b9) {
		goto cw
	}
	dG = dF
cx:
	dH = ac & 536870911
	e6 = int64(1) << (uint(base.I64_extend_i32_u(dH)) % 64)
	ap = aC + 18135192
	dI = b9
	dJ = 0
	ad = aC + 18135188
	ae = aC + 18135168
	af = base.B2i32(dH == 6)
	ab = dG << 2
	ag = aC + 18135200
	ah = aC + 18135204
	ai = aC + 18135196
	aj = aC + 18135184
	ak = aC + 18135180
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
		w = B
		y = L
		z = J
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
	hJ = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, 304, 18136560, 2, d)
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
		w = B
		y = L
		z = J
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
	ee = 18136608
	goto bH
bJ:
	aD = al * 28
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[72])))
	et = hN & 7
	eu = 1
	if uint32(eu) < uint32(et) {
		goto cO
	}
	ev = eu
cP:
	ew = 5
	ex = al & 13
	aB = aD + 18136624
	ey = ex
	ez = 0
	ar = aD + 18136592
	as = aD + 18136612
	at = ex - ew
	au = al&1073741823 - ew
	av = aD + 18136632
	aw = aD + 18136628
	ax = aD + 18136620
	ay = aD + 18136608
	an = ev << 2
	az = aD + 18136616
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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
		w = az
		y = L
		z = J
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

//go:noinline
func dynamicOffset(i int32) int32 { return i }
