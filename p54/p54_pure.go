package p54

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p44"
	"math"
	"unsafe"
)

func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, kj, kk, kl, km, kn, N, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, c, aM, e, hU, hV, hW int32
	var ej, cG, cH, ek, cI, el, cJ, cK, cL, em, en, eo, ep, kH, kI, kJ int32
	var kK, kL, kM, kN, f, kO, kP, hX, hY, cM, cN, d, kQ, bL, kR, bM int32
	var eq, kS, er, bN, kT, es, bO, kU, et, bP, kV, eu, bQ, kW, ev, bf int32
	var hZ, kX, cO, h0, ew, kY, bg, ex, aN, ae, S, h1, E, K, L, G int32
	var W, H, I, J, O, B, C, D, F, kZ, k0, h2, h3, k1, k2, k3 int32
	var k4, k5, ey, k6, k7, X, h4, k8, k9, la, lb, lc, ld, le, bh, lf int32
	var ez, lg, lh, h5, h6, eA, li, h7, lj, lk, h8, ll, lm, bi, ln, lo int32
	var h9, lp, lq, lr, ls, lt, lu, lv, lw, lx, ia, ly, lz, ib, lA, bR int32
	var bS, lB, lC, lD, lE, lF, lG, eB, lH, lI, lJ, lK, lL, ic, id, ie int32
	var ig, eC, eD, lM, bT, lN, lO, lP, lQ, lR, bU, lS, lT, lU, lV, lW int32
	var bV, bj, ih, ii, eE, lX, lY, lZ, l3, l4, l5, l6, cP, l7, l8, ij int32
	var l9, ma, eF, aY, mb, cQ, mc, ik, md, me, cR, mf, mg, cS, mh, mi int32
	var il, mj, eG, mk, ml, mm, eH, eI, eJ, mn, im, mo, mp, mq, eK, eL int32
	var eM, eN, eO, mr, ms, mt, mu, mv, mw, bW, mx, my, mz, in, mA, mB int32
	var cT, mC, cU, mD, mE, mF, cV, mG, mH, bX, mI, mJ, mK, mL, mM, bY int32
	var mN, mO, mP, mQ, mR, bZ, bk, io, ip, eP, mS, mT, mU, mV, mW, mX int32
	var mY, cW, mZ, m0, iq, m1, m2, eQ, aZ, m3, cX, m4, ir, m5, m6, cY int32
	var m7, m8, cZ, m9, na, is, nb, eR, nc, nd, ne, eS, eT, eU, nf, it int32
	var ng, nh, ni, eV, eW, eX, eY, eZ, nj, nk, nl, nm, nn, no, b0, np int32
	var nq, nr, ns, iu, nt, nu, c0, nv, nw, nx, c1, ny, nz, c2, nA, nB int32
	var nC, bl, iv, nD, c3, nE, nF, nG, nH, iw, a6, nI, ix, aC, e0, nJ int32
	var nK, iy, iz, iA, iB, bm, iC, iD, iE, iF, iG, nL, c4, bn, nM, iH int32
	var nN, nO, c5, nP, iI, b1, bo, nQ, e1, iJ, ai, b2, a0, af, nR, nS int32
	var c6, nT, nU, nV, c7, nW, nX, c8, nY, nZ, n0, bp, iK, n1, c9, n2 int32
	var n3, n4, n5, iL, a7, n6, iM, T, e2, n7, n8, iN, iO, iP, iQ, bq int32
	var iR, iS, iT, iU, iV, n9, da, br, oa, iW, ob, oc, db, od, iX, bs int32
	var bt, oe, iY, iZ, i0, aj, b3, a1, aU, Y, Z, of, og, dc, oh, oi int32
	var oj, dd, ok, ol, de, om, on, oo, bu, i1, op, df, oq, or, os, ot int32
	var i2, a2, ou, i3, U, e3, ov, ow, i4, i5, i6, i7, bv, i8, i9, ja int32
	var jb, jc, ox, dg, b4, oy, jd, oz, oA, dh, oB, je, bw, bx, oC, jf int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var oD, jg, oE, oF, oG, oH, oI, e4, oJ, oK, oL, dy, e5, e6, oM, oN int32
	var oO, oP, oQ, oR, oS, e7, oT, jh, oU, oV, e8, oW, ji, oX, oY, jj int32
	var jk, oZ, o0, o1, o2, o3, o4, e9, o5, o6, o7, o8, o9, jl, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, pa, pb, dz int32
	var dA, pc, pd, pe, jm, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, fE, pf, pg, dB, ph, pi, pj, jn, jo, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, pk, pl, dC, dD int32
	var pm, pn, po, jp, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, pp, pq, dE, pr, ps, pt, jq, jr, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, pu, pv, dF, dG, pw int32
	var px, py, js, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, pz, pA, dH, pB, pC, pD, aa, ak, by, aV, al, aO, am int32
	var ab, an, ao, ap, aF, aq, ar, as, at, au, pE, pF, dI, pG, pH, pI int32
	var gG, pJ, dJ, pK, dK, pL, pM, pN, bz, jt, pO, dL, pP, pQ, pR, pS int32
	var ju, a3, pT, jv, R, gH, pU, pV, jw, jx, jy, jz, bA, jA, jB, jC int32
	var jD, jE, pW, dM, b5, pX, jF, pY, pZ, dN, p0, jG, bB, bC, p1, jH int32
	var gI, gJ, gK, gL, p2, p3, dO, dP, p4, p5, p6, jI, gM, gN, gO, gP int32
	var gQ, p7, p8, dQ, p9, qa, qb, dR, b6, dS, dT, dU, dV, qc, jJ, b7 int32
	var gR, gS, gT, b8, bD, bE, gU, b9, a8, gV, gW, bF, ca, cb, cc, cd int32
	var qd, qe, dW, dX, dY, ce, dZ, d0, qf, qg, qh, d1, qi, jK, jL, jM int32
	var aG, aW, av, aw, jN, jO, cf, aX, d2, aP, aQ, jP, ax, ay, az, aA int32
	var qj, d3, aR, aS, ag, qk, ql, qm, d4, qn, qo, a4, qp, bG, qq, gX int32
	var cg, qr, d5, d6, aH, aI, d7, qs, jQ, d8, gY, qt, jR, qu, qv, jS int32
	var jT, V, a5, qw, jU, gZ, qx, qy, g0, aD, a9, ba, d9, bb, qz, g1 int32
	var qA, qB, qC, qD, qE, ch, qF, qG, qH, qI, qJ, g2, g3, ea, jV, jW int32
	var qK, qL, qM, qN, qO, qP, qQ, jX, qR, qS, g4, jY, qT, qU, qV, g5 int32
	var g6, qW, jZ, qX, qY, j0, qZ, q0, q1, q2, q3, q4, q5, ci, q6, q7 int32
	var q8, j1, q9, aE, ra, j2, rb, rc, g7, j3, rd, re, rf, bc, aJ, bH int32
	var bd, bI, rg, rh, ri, rj, g8, g9, rk, rl, j4, j5, j6, j7, j8, j9 int32
	var ka, rm, eb, rn, kb, ro, rp, ec, rq, kc, cj, rr, rs, rt, kd, ed int32
	var ck, ru, ke, kf, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, rv, rw, ee, ef, rx, ry, rz, kg, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, rA, rB, eg int32
	var rC, rD, rE, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, rF, rG, hH, rH, rI, rJ, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, rK, rL int32
	var rM, rN, rO, rP, P, rQ, rR, rS int32
	var rT, eh, aT, rU, be, rV, rW, hI, hJ, rX, hK, hL, kh, rY, cD, bJ float64
	var aK, ki, bK, aL, rZ, ah, ac, ei, hM, hN, hO, hP, hQ, hR, aB, cE float64
	var ad, hS, hT, cF, A float64
	_, _ = mo, ng
	Q = 0
	kj = m.G1
	if kj == 2 {
		goto I
	}
	c = l0
	aM = l1
	e = l2
	hU = Q
	hV = Q
	hW = Q
	ej = Q
	eh = float64(0)
	cG = Q
	cH = Q
	ek = Q
	cI = Q
	el = Q
	cJ = Q
	cK = Q
	cL = Q
	em = Q
	en = Q
	eo = Q
	ep = Q
J:
	kH = m.G1
	if kH == 2 {
		goto K
	}
	f = Q
L:
	kO = m.G1
	if kO == 0 {
		goto M
	}
	cM = hU
	cN = hV
	d = hW
N:
	kQ = m.G1
	if kQ == 0 {
		goto O
	}
	aN = aM
	ae = cM
	S = cN
	h1 = Q
	E = ej
	aT = eh
	K = cG
	L = cH
	G = ek
	W = cI
	H = el
	I = cJ
	J = cK
	O = cL
	B = em
	C = en
	D = eo
	F = ep
P:
	kZ = m.G1
	if kZ == 0 {
		goto Q
	}
R:
	k0 = m.G1
	h2 = 0
	if base.B2i32(k0 == h2)|base.B2i32(f == h2) != 0 {
		goto S
	}
	aK = aT
T:
	lL = m.G1
	if lL == 0 {
		goto U
	}
	eD = aN
V:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 1) != 0 {
		goto W
	}
X:
	mB = m.G1
	if mB != 0 {
		goto Y
	}
	ki = float64(2.299161e+06)
Z:
	cT = eD
	bK = ki
k:
	mC = m.G1
	if mC != 0 {
		goto aa
	}
	cU = d + 184
ab:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	cV = cU
ad:
	mG = m.G1
	if mG == 0 {
		goto ae
	}
af:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 3) != 0 {
		goto ag
	}
t:
	iu = cV
	aL = bK
ah:
	nt = m.G1
	if nt == 0 {
		goto ai
	}
	c0 = iu
aj:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 4) != 0 {
		goto ak
	}
	c1 = c0
al:
	ny = m.G1
	if ny == 0 {
		goto am
	}
	c2 = c1
an:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
	bl = c2
ap:
	iv = 1
	nD = m.G1
	if nD != 0 {
		goto aq
	}
	c3 = base.B2i32(bl&iv == 0)
ar:
	nE = m.G1
	if c3|nE == 0 {
		a6 = bl >> (uint(iv) % 32)
		goto as
	}
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(f == 6) != 0 {
		goto at
	}
	iw = W
au:
	a6 = iw
as:
	nI = m.G1
	if nI == 0 {
		goto av
	}
	aC = bl
	e0 = c3
aw:
	nJ = m.G1
	if nJ == 0 {
		goto ax
	}
	c4 = e0
	bn = S
ay:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(f == 7) != 0 {
		goto az
	}
	c5 = c4
aA:
	nP = m.G1
	if nP == 0 {
		goto aB
	}
	b1 = c5
	bo = bn
e:
	nQ = m.G1
	if nQ == 0 {
		goto aC
	}
	iJ = b1
aD:
	ai = aC
	b2 = iJ
	a0 = bo
	ah = aL
	af = a6
f:
	nR = m.G1
	if nR == 0 {
		goto aE
	}
	c6 = b2
aF:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 8) != 0 {
		goto aG
	}
	c7 = c6
aH:
	nW = m.G1
	if nW == 0 {
		goto aI
	}
	c8 = c7
aJ:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(f == 9) != 0 {
		goto aK
	}
	bp = c8
aL:
	iK = 1
	n1 = m.G1
	if n1 != 0 {
		goto aM
	}
	c9 = base.B2i32(bp&iK == 0)
aN:
	n2 = m.G1
	if c9|n2 == 0 {
		a7 = bp >> (uint(iK) % 32)
		goto aO
	}
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	iL = O
aQ:
	a7 = iL
aO:
	n6 = m.G1
	if n6 == 0 {
		goto aR
	}
	T = bp
	e2 = c9
aS:
	n7 = m.G1
	if n7 == 0 {
		goto aT
	}
	da = e2
	br = L
aU:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(f == 11) != 0 {
		goto aV
	}
	db = da
aW:
	od = m.G1
	if od == 0 {
		goto aX
	}
	bs = db
	bt = br
g:
	oe = m.G1
	if oe == 0 {
		goto aY
	}
	iZ = ai
	i0 = T
aZ:
	aj = iZ
	b3 = i0
	a1 = bs
	ac = ah
	aU = bt
	Y = af
	Z = a7
h:
	of = m.G1
	if of == 0 {
		goto a0
	}
	dc = b3
a1:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(f == 12) != 0 {
		goto a2
	}
	dd = dc
a3:
	ok = m.G1
	if ok == 0 {
		goto a4
	}
	de = dd
a5:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(f == 13) != 0 {
		goto a6
	}
	bu = de
a7:
	i1 = 1
	op = m.G1
	if op != 0 {
		goto a8
	}
	df = base.B2i32(bu&i1 == 0)
a9:
	oq = m.G1
	if df|oq == 0 {
		a2 = bu >> (uint(i1) % 32)
		goto ba
	}
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
	i2 = aU
bc:
	a2 = i2
ba:
	ou = m.G1
	if ou == 0 {
		goto bd
	}
	U = bu
	e3 = df
be:
	ov = m.G1
	if ov == 0 {
		goto bf
	}
	dg = e3
	b4 = K
bg:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 15) != 0 {
		goto bh
	}
	dh = dg
bi:
	oB = m.G1
	if dh != 0 {
		goto bj
	}
	je = 1
bk:
	if je == 0 {
		aa = c
		ak = aj
		by = U
		aV = dh
		al = E
		aB = ac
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
		goto c
	}
	bw = dh
	bx = b4
l:
	oC = m.G1
	if oC == 0 {
		goto bl
	}
	di = aj
	dj = U
	dk = bw
	dl = E
	ei = ac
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
u:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(f == 16) != 0 {
		goto bm
	}
bn:
	o9 = m.G1
	if o9 == 0 {
		goto bo
	}
	jl = di
	fa = dj
	fb = dk
	fc = dl
	hM = ei
	fd = dm
	fe = dn
	ff = do
	fg = dp
	fh = dq
	fi = dr
	fj = ds
	fk = dt
	fl = du
	fm = dv
	fn = dw
	fo = dx
bp:
	pa = m.G1
	if pa == 0 {
		goto bq
	}
	dz = c
	dA = jl
br:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(f == 17) != 0 {
		goto bs
	}
bt:
	pe = m.G1
	if pe == 0 {
		goto bu
	}
	jm = dz
	fp = dA
	fq = fa
	fr = fb
	fs = fc
	hN = hM
	ft = fd
	fu = fe
	fv = ff
	fw = fg
	fx = fh
	fy = fi
	fz = fj
	fA = fk
	fB = fl
	fC = fm
	fD = fn
	fE = fo
bv:
	pf = m.G1
	if pf == 0 {
		goto bw
	}
	dB = jm
bx:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(f == 18) != 0 {
		goto by
	}
bz:
	pj = m.G1
	if pj == 0 {
		goto bA
	}
	jn = dB
	jo = fp
	fF = fq
	fG = fr
	fH = fs
	hO = hN
	fI = ft
	fJ = fu
	fK = fv
	fL = fw
	fM = fx
	fN = fy
	fO = fz
	fP = fA
	fQ = fB
	fR = fC
	fS = fD
	fT = fE
bB:
	pk = m.G1
	if pk == 0 {
		goto bC
	}
	dC = jn
	dD = jo
bD:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
bF:
	po = m.G1
	if po == 0 {
		goto bG
	}
	jp = dC
	fU = dD
	fV = fF
	fW = fG
	fX = fH
	hP = hO
	fY = fI
	fZ = fJ
	f0 = fK
	f1 = fL
	f2 = fM
	f3 = fN
	f4 = fO
	f5 = fP
	f6 = fQ
	f7 = fR
	f8 = fS
	f9 = fT
bH:
	pp = m.G1
	if pp == 0 {
		goto bI
	}
	dE = jp
bJ:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 20) != 0 {
		goto bK
	}
bL:
	pt = m.G1
	if pt == 0 {
		goto bM
	}
	jq = dE
	jr = fU
	ga = fV
	gb = fW
	gc = fX
	hQ = hP
	gd = fY
	ge = fZ
	gf = f0
	gg = f1
	gh = f2
	gi = f3
	gj = f4
	gk = f5
	gl = f6
	gm = f7
	gn = f8
	gp = f9
bN:
	pu = m.G1
	if pu == 0 {
		goto bO
	}
	dF = jq
	dG = jr
bP:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(f == 21) != 0 {
		goto bQ
	}
bR:
	py = m.G1
	if py == 0 {
		goto bS
	}
	js = dF
	gq = dG
	gr = ga
	gs = gb
	gt = gc
	hR = hQ
	gu = gd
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
bT:
	pz = m.G1
	if pz == 0 {
		goto bU
	}
	dH = js
bV:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(f == 22) != 0 {
		goto bW
	}
bX:
	pD = m.G1
	if pD == 0 {
		goto bY
	}
	aa = dH
	ak = gq
	by = gr
	aV = gs
	al = gt
	aB = hR
	aO = gu
	am = gv
	ab = gw
	an = gx
	ao = gy
	ap = gz
	aF = gA
	aq = gB
	ar = gC
	as = gD
	at = gE
	au = gF
c:
	pE = m.G1
	if pE == 0 {
		goto bZ
	}
	dI = by
b0:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(f == 23) != 0 {
		goto b1
	}
	gG = dI
b2:
	pJ = m.G1
	if pJ != 0 {
		goto b3
	}
	dJ = base.B2i32(gG&-3 == 0)
b4:
	pK = m.G1
	if pK == 0 {
		goto b5
	}
	dK = dJ
b6:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(f == 24) != 0 {
		goto b7
	}
	bz = dK
b8:
	jt = 1
	pO = m.G1
	if pO != 0 {
		goto b9
	}
	dL = base.B2i32(bz&jt == 0)
ca:
	pP = m.G1
	if dL|pP == 0 {
		a3 = bz >> (uint(jt) % 32)
		goto cb
	}
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(f == 25) != 0 {
		goto cc
	}
	ju = aO
cd:
	a3 = ju
cb:
	pT = m.G1
	if pT == 0 {
		goto ce
	}
	R = bz
	gH = dL
cf:
	pU = m.G1
	if pU == 0 {
		goto cg
	}
	dM = gH
	b5 = aF
ch:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(f == 26) != 0 {
		goto ci
	}
	dN = dM
cj:
	p0 = m.G1
	if dN != 0 {
		goto ck
	}
	jG = 1
cl:
	if jG == 0 {
		dR = aa
		b6 = ak
		dS = R
		dT = dN
		dU = a3
		dV = b5
		goto m
	}
	bB = dN
	bC = b5
n:
	p1 = m.G1
	if p1 == 0 {
		goto cm
	}
	gI = R
	gJ = bB
	gK = a3
	gL = bC
cn:
	p2 = m.G1
	if p2 == 0 {
		goto co
	}
	dO = aa
	dP = ak
cp:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(f == 27) != 0 {
		goto cq
	}
cr:
	p6 = m.G1
	if p6 == 0 {
		goto cs
	}
	jI = dO
	gM = dP
	gN = gI
	gO = gJ
	gP = gK
	gQ = gL
ct:
	p7 = m.G1
	if p7 == 0 {
		goto cu
	}
	dQ = jI
cv:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(f == 28) != 0 {
		goto cw
	}
cx:
	qb = m.G1
	if qb == 0 {
		goto cy
	}
	dR = dQ
	b6 = gM
	dS = gN
	dT = gO
	dU = gP
	dV = gQ
m:
	qc = m.G1
	if qc != 0 {
		goto cz
	}
	jJ = b6
cA:
	b7 = jJ
	gR = b6
	gS = dS
	gT = dT
	b8 = al
	cE = aB
	bD = dU
	bE = am
	gU = ab
	b9 = an
	a8 = ao
	gV = ap
	gW = dV
	bF = aq
	ca = ar
	cb = as
	cc = at
	cd = au
v:
	qd = m.G1
	if qd == 0 {
		goto cB
	}
	dW = gR
	dX = gS
	dY = gT
	ce = gU
	dZ = gV
	d0 = gW
cC:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(f == 29) != 0 {
		goto cD
	}
	d1 = b7
cE:
	qi = m.G1
	if qi == 0 {
		goto cF
	}
	jL = d1
cG:
	jM = jL
	aG = dW
	aW = dX
	av = dY
	aw = b8
	ad = cE
	jN = bD
	jO = bE
	cf = ce
	aX = b9
	d2 = a8
	aP = dZ
	aQ = d0
	jP = bF
	ax = ca
	ay = cb
	az = cc
	aA = cd
cH:
	qj = m.G1
	if qj == 0 {
		goto cI
	}
	d3 = jM
	aR = jN
	aS = jO
	ag = jP
cJ:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(f == 30) != 0 {
		goto cK
	}
	d4 = d3
cL:
	qn = m.G1
	if qn == 0 {
		goto cM
	}
	d5 = d4
	d6 = aW
	aH = cf
	aI = aX
	d7 = d2
cN:
	qs = m.G1
	if qs == 0 {
		goto cO
	}
	d8 = d5
	gY = d7
cP:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(f == 31) != 0 {
		goto cQ
	}
	jS = aG
cR:
	jT = d8
	V = jS
	a5 = gY
cS:
	qw = m.G1
	if qw == 0 {
		goto cT
	}
	g0 = jT
	aD = d6
	a9 = aR
	ba = aS
	d9 = aP
	bb = aQ
cU:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(f == 32) != 0 {
		goto cV
	}
	aE = av
cW:
	ra = m.G1
	if ra == 0 {
		goto cX
	}
	aJ = g0
	bH = e
	bd = aD
	bI = d9
cY:
	rg = m.G1
	if rg == 0 {
		goto cZ
	}
c0:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(f == 33) != 0 {
		goto c1
	}
o:
	rj = m.G1
	if rj == 0 {
		goto c2
	}
	g9 = aJ
c3:
	rk = m.G1
	if rk == 0 {
		goto c4
	}
	eb = g9
c5:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(f == 34) != 0 {
		goto c6
	}
	ec = eb
c7:
	rq = m.G1
	if ec != 0 {
		goto c8
	}
	kc = 1
c9:
	if kc == 0 {
		ed = ec
		ck = aE
		goto p
	}
	cj = ec
q:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(f == 35) != 0 {
		goto da
	}
	kd = aE
db:
	ed = cj
	ck = kd
p:
	ru = m.G1
	if ru == 0 {
		goto dc
	}
	ke = ed
	kf = V
	ha = bH
	hb = bd
	hc = ck
	hd = aw
	hS = ad
	he = a9
	hf = ba
	hg = aH
	hh = aI
	hi = a5
	hj = bI
	hk = bb
	hl = ag
	hm = ax
	hn = ay
	ho = az
	hp = aA
dd:
	rv = m.G1
	if rv == 0 {
		goto de
	}
	ee = ke
	ef = kf
df:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(f == 36) != 0 {
		goto dg
	}
dh:
	rz = m.G1
	if rz == 0 {
		goto di
	}
	kg = ee
	hq = ef
	hr = ha
	hs = hb
	ht = hc
	hu = hd
	hT = hS
	hv = he
	hw = hf
	hx = hg
	hy = hh
	hz = hi
	hA = hj
	hB = hk
	hC = hl
	hD = hm
	hE = hn
	hF = ho
	hG = hp
dj:
	rA = m.G1
	if rA == 0 {
		goto dk
	}
	eg = kg
dl:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(f == 37) != 0 {
		goto dm
	}
dn:
	rE = m.G1
	if rE == 0 {
		goto do
	}
	cl = eg
	cm = hq
	cn = hr
	co = hs
	cp = ht
	cq = hu
	cF = hT
	cr = hv
	cs = hw
	ct = hx
	cu = hy
	cv = hz
	cw = hA
	cx = hB
	cy = hC
	cz = hD
	cA = hE
	cB = hF
	cC = hG
i:
	rF = m.G1
	if rF == 0 {
		goto dp
	}
	hH = cl
dq:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(f == 38) != 0 {
		goto dr
	}
ds:
	rJ = m.G1
	if rJ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 84
	kn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(N)))
	kp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(N)+16))
	kt = *(*int32)(unsafe.Add(a, uint32(N)+20))
	rT = *(*float64)(unsafe.Add(a, uint32(N)+24))
	ku = *(*int32)(unsafe.Add(a, uint32(N)+32))
	kv = *(*int32)(unsafe.Add(a, uint32(N)+36))
	kw = *(*int32)(unsafe.Add(a, uint32(N)+40))
	kx = *(*int32)(unsafe.Add(a, uint32(N)+44))
	ky = *(*int32)(unsafe.Add(a, uint32(N)+48))
	kz = *(*int32)(unsafe.Add(a, uint32(N)+52))
	kA = *(*int32)(unsafe.Add(a, uint32(N)+56))
	kB = *(*int32)(unsafe.Add(a, uint32(N)+60))
	kC = *(*int32)(unsafe.Add(a, uint32(N)+64))
	kD = *(*int32)(unsafe.Add(a, uint32(N)+68))
	kE = *(*int32)(unsafe.Add(a, uint32(N)+72))
	kF = *(*int32)(unsafe.Add(a, uint32(N)+76))
	kG = *(*int32)(unsafe.Add(a, uint32(N)+80))
	c = ko
	aM = kp
	e = kq
	hU = kr
	hV = ks
	hW = kt
	ej = kG
	eh = rT
	cG = ku
	cH = kv
	ek = kw
	cI = kx
	el = ky
	cJ = kz
	cK = kA
	cL = kB
	em = kC
	en = kD
	eo = kE
	ep = kF
	goto J
a:
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = z
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 4
	rP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(rP)))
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
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 84
	m.StepsLeft = b
	return 0
K:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	f = kN
	goto L
M:
	kP = m.G0
	hX = kP - 192
	m.G0 = hX
	hY = 0
	cM = hY
	cN = base.B2i32(c < hY)
	d = hX
	goto N
O:
	if cN != 0 {
		di = aM
		dj = cM
		dk = cN
		dl = ej
		ei = eh
		dm = cG
		dn = cH
		do = ek
		dp = cI
		dq = el
		dr = cJ
		ds = cK
		dt = cL
		du = em
		dv = en
		dw = eo
		dx = ep
		goto u
	}
	bL = 2
	if c != 0 {
		goto du
	}
	bM = cM
	eq = bL
dv:
	if uint32(c) <= uint32(bM) {
		er = bL
		bN = bM
		goto dw
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bM<<2+aM)))
	er = kS
	bN = bM + 1
dw:
	if uint32(c) <= uint32(bN) {
		goto dx
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bN<<2+aM)))
	es = kT
	bO = bN + 1
dy:
	if uint32(c) <= uint32(bO) {
		goto dz
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bO<<2+aM)))
	et = kU
	bP = bO + 1
dA:
	if uint32(c) <= uint32(bP) {
		goto dB
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bP<<2+aM)))
	eu = kV
	bQ = bP + 1
dC:
	if uint32(c) <= uint32(bQ) {
		goto dD
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bQ<<2+aM)))
	ev = kW
	bf = bQ + 1
dE:
	if uint32(c) <= uint32(bf) {
		goto dF
	}
	hZ = bf << 2
	kX = *(*int32)(unsafe.Add(a, uint32(hZ+aM)))
	cO = bf + 1
	h0 = hZ
	ew = kX
dG:
	kY = base.B2i32(c != cO)
	if c != cO {
		di = kY
		dj = cO
		dk = h0
		dl = ew
		ei = eh
		dm = cG
		dn = cH
		do = er
		dp = cI
		dq = eq
		dr = cJ
		ds = cK
		dt = cL
		du = et
		dv = es
		dw = eu
		dx = ev
		goto u
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bg
	ex = 1
	aN = ex
	ae = bg
	S = bg
	h1 = c - ex
	E = ew
	aT = float64(2.299161e+06)
	K = c
	L = bg
	G = er
	W = bg
	H = eq
	I = ex
	J = -9423
	O = bg
	B = et
	C = es
	D = eu
	F = ev
	goto P
du:
	kR = *(*int32)(unsafe.Add(a, uint32(aM)))
	bM = 1
	eq = kR
	goto dv
dx:
	es = 2
	bO = bN
	goto dy
dz:
	et = bL
	bP = bO
	goto dA
dB:
	eu = 2
	bQ = bP
	goto dC
dD:
	ev = bL
	bf = bQ
	goto dE
dF:
	cO = bf
	h0 = bf
	ew = bL
	goto dG
Q:
	switch h1 {
	case 0:
		b7 = c
		gR = aN
		gS = ae
		gT = S
		b8 = E
		cE = aT
		bD = K
		bE = L
		gU = G
		b9 = W
		a8 = H
		gV = I
		gW = J
		bF = O
		ca = B
		cb = C
		cc = D
		cd = F
		goto v
	case 1:
		aa = c
		ak = aN
		by = ae
		aV = S
		al = E
		aB = aT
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
		goto c
	case 2:
		aj = aN
		b3 = ae
		a1 = S
		ac = aT
		aU = L
		Y = W
		Z = O
		goto h
	case 3:
		ai = aN
		b2 = ae
		a0 = S
		ah = aT
		af = W
		goto f
	case 4:
		iu = aN
		aL = aT
		goto ah
	case 5:
		cT = aN
		bK = aT
		goto k
	case 6:
	default:
		jM = c
		aG = aN
		aW = ae
		av = S
		aw = E
		ad = aT
		jN = K
		jO = L
		cf = G
		aX = W
		d2 = H
		aP = I
		aQ = J
		jP = O
		ax = B
		ay = C
		az = D
		aA = F
		goto cH
	}
	goto R
S:
	h3 = 0
	k1 = m.G1
	if k1 == 2 {
		goto dH
	}
	X = E
	h4 = h3
	be = float64(0)
dI:
	k8 = m.G1
	if k8 == 2 {
		goto dJ
	}
	bh = h3
dK:
	lf = m.G1
	if lf != 0 {
		goto dL
	}
	ez = base.B2i32(X == 0)
dM:
	lg = m.G1
	if lg == 0 {
		goto dN
	}
	eA = ez
dO:
	li = m.G1
	h7 = 0
	if base.B2i32(li == h7)|base.B2i32(bh == h7) != 0 {
		goto dP
	}
dQ:
	lk = m.G1
	if lk == 0 {
		goto dR
	}
	h8 = eA
dS:
	ll = m.G1
	if ll == 0 {
		goto dT
	}
	bi = h8
dU:
	ln = m.G1
	if ln == 0 {
		goto dV
	}
dW:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(bh == 1) != 0 {
		goto dX
	}
	hI = be
dY:
	lq = m.G1
	if lq == 0 {
		goto dZ
	}
	hJ = hI
d0:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(bh == 2) != 0 {
		goto d1
	}
	hK = hJ
d2:
	lt = m.G1
	if lt == 0 {
		goto d3
	}
	hL = hK
d4:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(bh == 3) != 0 {
		goto d5
	}
d6:
	lw = m.G1
	if lw == 0 {
		goto d7
	}
	kh = hL
d8:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(bh == 4) != 0 {
		goto d9
	}
	ib = X
ea:
	lA = m.G1
	if lA == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	lK = m.G1
	if lK == 1 {
		g = c
		h = aN
		i = e
		j = ae
		k = S
		l = E
		A = aT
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
		z = 0
		goto a
	}
	aK = bJ
	goto T
dH:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 16
	k5 = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ey)))
	rU = *(*float64)(unsafe.Add(a, uint32(ey)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	X = k6
	h4 = k7
	be = rU
	goto dI
d:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = bS
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = X
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = bR
	*(*float64)(unsafe.Add(a, uint32(eB)+8)) = cD
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 16
	bJ = float64(0)
	goto b
dJ:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	bh = le
	goto dK
dL:
	ez = h4
	goto dM
dN:
	if ez == 0 {
		goto ec
	}
ed:
	h5 = 0
	h6 = base.B2i32(X&1 == h5)
	if h6 == h5 {
		goto ee
	}
	eA = h6
	goto dO
ec:
	lh = base.B2i32(X&3 == 0)
	if X&3 == 0 {
		h8 = lh
		goto dS
	}
	goto ed
ee:
	bJ = base.F64_convert_i32_s(X >> 1)
	goto b
dP:
	m.StepsLeft = b - 1
	Fn5161(m, X, 25187920)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		bR = eA
		cD = be
		bS = 0
		goto d
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	lm = *(*int32)(unsafe.Add(a, uint32(X)))
	bi = lm&31 - 4
	goto dU
dV:
	switch bi {
	case 0:
		goto ef
	case 1:
		hL = be
		goto d4
	default:
		kh = be
		goto d8
	case 6:
	case 11:
		hJ = be
		goto d0
	}
	goto dW
ef:
	rV = *(*float64)(unsafe.Add(a, uint32(X+12)))
	bJ = rV
	goto b
dX:
	m.StepsLeft = b - 1
	rW = Fn4295(m, X)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	lp = m.G1
	if lp == h9 {
		bR = bi
		cD = be
		bS = h9
		goto d
	}
	hI = rW
	goto dY
dZ:
	bJ = hI
	goto b
d1:
	m.StepsLeft = b - 1
	rX = Fn7722(m, X)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		bR = bi
		cD = hJ
		bS = 2
		goto d
	}
	hK = rX
	goto d2
d3:
	bJ = hK
	goto b
d5:
	m.StepsLeft = b - 1
	Fn5161(m, X, 25187920)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		bR = bi
		cD = hL
		bS = 3
		goto d
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	ia = 4
	m.StepsLeft = b - 1
	ly = Fn7699(m, X, ia, 25187920, 3505)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		bR = bi
		cD = kh
		bS = ia
		goto d
	}
	ib = ly
	goto ea
eb:
	rY = *(*float64)(unsafe.Add(a, uint32(ib+12)))
	bJ = rY
	goto b
U:
	ic = base.F64_ne(aK, aK)
	if ic != 0 {
		eC = ic
		goto w
	}
	id = base.F64_eq(base.F64_abs(aK), math.Float64frombits(uint64(0x7ff0000000000000)))
	if id != 0 {
		cT = id
		bK = aK
		goto k
	}
	ie = base.F64_lt(aK, float64(2.298874e+06))
	if ie != 0 {
		eC = ie
		goto w
	}
	ig = base.B2i32(base.F64_gt(aK, float64(2.426355e+06)) == 0)
	if base.F64_gt(aK, float64(2.426355e+06)) == 0 {
		cT = ig
		bK = aK
		goto k
	}
	eC = ig
w:
	eD = eC
	goto V
W:
	bT = 0
	lN = m.G1
	if lN == 2 {
		goto eg
	}
	bV = 25289662
	bj = bT
	ih = bT
	ii = bT
	eE = bT
eh:
	lX = m.G1
	if lX == 2 {
		goto ei
	}
	cP = bT
ej:
	l7 = m.G1
	if l7 == 0 {
		goto ek
	}
	eF = ih
	aY = ii
el:
	mb = m.G1
	if mb == 0 {
		goto em
	}
	cQ = eF
en:
	mc = m.G1
	ik = 0
	if base.B2i32(mc == ik)|base.B2i32(cP == ik) != 0 {
		goto eo
	}
	cR = cQ
ep:
	mf = m.G1
	if mf == 0 {
		goto eq
	}
	cS = eE
er:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(cP == 1) != 0 {
		goto es
	}
	eG = bj
et:
	mk = m.G1
	if mk == 0 {
		goto eu
	}
	eH = bV
	eI = eG
	eJ = cR
ev:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(cP == 2) != 0 {
		goto ew
	}
x:
	mq = m.G1
	if mq == 0 {
		goto ex
	}
y:
	in = 1
	mA = m.G1
	if mA == in {
		g = c
		h = eD
		i = e
		j = ae
		k = S
		l = E
		A = aK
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
		z = in
		goto a
	}
	goto X
eg:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bU)))
	lT = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = lS
	bj = lW
	ih = lT
	ii = lU
	eE = lV
	goto eh
r:
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = eO
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 4
	mw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = eK
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = eN
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 20
	goto y
ei:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	cP = l6
	goto ej
ek:
	l8 = m.G0
	ij = l8 - 16
	m.G0 = ij
	m.StepsLeft = b - 1
	l9 = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	eF = base.B2i32(ma&-3 == 0)
	aY = ij
	goto el
em:
	if eF != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bj
	cQ = aY + 8
	goto en
eo:
	m.StepsLeft = b - 1
	md = Fn11179(m, cQ)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		eK = bV
		eL = bj
		eM = cQ
		eN = eE
		eO = 0
		goto r
	}
	cR = md
	goto ep
eq:
	mg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	cS = mg
	goto er
es:
	m.StepsLeft = b - 1
	mi = Fn5107(m, 0, cR, cS, bV, bj)
	a = m.M
	b = m.StepsLeft
	il = 1
	mj = m.G1
	if mj == il {
		eK = bV
		eL = bj
		eM = cR
		eN = cS
		eO = il
		goto r
	}
	eG = mi
	goto et
eu:
	ml = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = eG
	mm = *(*int32)(unsafe.Add(a, _consts[2]))
	eH = ml
	eI = mm
	eJ = aY + 12
	goto ev
ew:
	im = 1
	m.StepsLeft = b - 1
	mo = Fn11034(m, eH, eI, im, eJ)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == im {
		eK = eH
		eL = eI
		eM = eJ
		eN = cS
		eO = 2
		goto r
	}
	goto x
ex:
	m.G0 = aY + 16
	goto y
Y:
	ki = aK
	goto Z
aa:
	cU = cT
	goto ab
ac:
	m.StepsLeft = b - 1
	mE = Fn534(m, F, cU)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		g = c
		h = cU
		i = e
		j = ae
		k = S
		l = E
		A = bK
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
		z = 2
		goto a
	}
	cV = mE
	goto ad
ae:
	if cV != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = 0
	goto af
ag:
	bX = 0
	mI = m.G1
	if mI == 2 {
		goto ey
	}
	bZ = 25289717
	bk = bX
	io = bX
	ip = bX
	eP = bX
ez:
	mS = m.G1
	if mS == 2 {
		goto eA
	}
	cW = bX
eB:
	mZ = m.G1
	if mZ == 0 {
		goto eC
	}
	eQ = io
	aZ = ip
eD:
	m3 = m.G1
	if m3 == 0 {
		goto eE
	}
	cX = eQ
eF:
	m4 = m.G1
	ir = 0
	if base.B2i32(m4 == ir)|base.B2i32(cW == ir) != 0 {
		goto eG
	}
	cY = cX
eH:
	m7 = m.G1
	if m7 == 0 {
		goto eI
	}
	cZ = eP
eJ:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(cW == 1) != 0 {
		goto eK
	}
	eR = bk
eL:
	nc = m.G1
	if nc == 0 {
		goto eM
	}
	eS = bZ
	eT = eR
	eU = cY
eN:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(cW == 2) != 0 {
		goto eO
	}
z:
	ni = m.G1
	if ni == 0 {
		goto eP
	}
A:
	ns = m.G1
	if ns == 1 {
		g = c
		h = cV
		i = e
		j = ae
		k = S
		l = E
		A = bK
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
		z = 3
		goto a
	}
	goto t
ey:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 20
	mM = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(bY)))
	mO = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	mQ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = mN
	bk = mR
	io = mO
	ip = mP
	eP = mQ
	goto ez
s:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = eZ
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = eV
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = eY
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 20
	goto A
eA:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	cW = mY
	goto eB
eC:
	m0 = m.G0
	iq = m0 - 16
	m.G0 = iq
	m.StepsLeft = b - 1
	m1 = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	eQ = base.B2i32(m2&-3 == 0)
	aZ = iq
	goto eD
eE:
	if eQ != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bk
	cX = aZ + 8
	goto eF
eG:
	m.StepsLeft = b - 1
	m5 = Fn11179(m, cX)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		eV = bZ
		eW = bk
		eX = cX
		eY = eP
		eZ = 0
		goto s
	}
	cY = m5
	goto eH
eI:
	m8 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cZ = m8
	goto eJ
eK:
	m.StepsLeft = b - 1
	na = Fn5107(m, 0, cY, cZ, bZ, bk)
	a = m.M
	b = m.StepsLeft
	is = 1
	nb = m.G1
	if nb == is {
		eV = bZ
		eW = bk
		eX = cY
		eY = cZ
		eZ = is
		goto s
	}
	eR = na
	goto eL
eM:
	nd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = eR
	ne = *(*int32)(unsafe.Add(a, _consts[2]))
	eS = nd
	eT = ne
	eU = aZ + 12
	goto eN
eO:
	it = 1
	m.StepsLeft = b - 1
	ng = Fn11034(m, eS, eT, it, eU)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == it {
		eV = eS
		eW = eT
		eX = eU
		eY = cZ
		eZ = 2
		goto s
	}
	goto z
eP:
	m.G0 = aZ + 16
	goto A
ai:
	nu = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = nu
	goto aj
ak:
	m.StepsLeft = b - 1
	nw = Fn7675(m, D, c0)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = c
		h = c0
		i = e
		j = ae
		k = S
		l = E
		A = aL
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
		z = 4
		goto a
	}
	c1 = nw
	goto al
am:
	nz = base.B2i32(c1&-3 == 0)
	if c1&-3 == 0 {
		jl = nz
		fa = ae
		fb = S
		fc = E
		hM = aL
		fd = K
		fe = L
		ff = G
		fg = W
		fh = H
		fi = I
		fj = J
		fk = O
		fl = B
		fm = C
		fn = D
		fo = F
		goto bp
	}
	c2 = d + 188
	goto an
ao:
	m.StepsLeft = b - 1
	nB = Fn535(m, D, c2)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		g = c
		h = c2
		i = e
		j = ae
		k = S
		l = E
		A = aL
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
		z = 5
		goto a
	}
	bl = nB
	goto ap
aq:
	c3 = ae
	goto ar
at:
	m.StepsLeft = b - 1
	nG = Fn7484(m, bl)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		g = c
		h = bl
		i = e
		j = c3
		k = S
		l = E
		A = aL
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
		z = 6
		goto a
	}
	iw = nG
	goto au
av:
	ix = *(*int32)(unsafe.Add(a, uint32(d)+188))
	aC = ix
	e0 = base.B2i32(ix == 0)
	goto aw
ax:
	if e0 != 0 {
		goto B
	}
	if aC&3 != 0 {
		goto B
	}
	nK = *(*int32)(unsafe.Add(a, uint32(aC)))
	bm = S
	iC = nK & 31
eQ:
	iD = iC - 10
	switch iD {
	case 0:
		b1 = iD
		bo = bm
		goto e
	default:
	case 5:
		goto eR
	case 11:
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 1
	nL = *(*int32)(unsafe.Add(a, _consts[4]))
	c4 = d + 160
	bn = nL
	goto ay
eR:
	iF = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	iG = base.B2i32(iF != 1)
	if iF != 1 {
		b1 = iG
		bo = bm
		goto e
	}
	ai = 1
	b2 = iG
	a0 = bm
	ah = aL
	af = a6
	goto f
eS:
	iE = base.B2i32(2 <= uint32(aC))
	if 2 <= uint32(aC) {
		b1 = iE
		bo = bm
		goto e
	}
	ai = 1
	b2 = iE
	a0 = bm
	ah = aL
	af = a6
	goto f
B:
	iy = base.I32_rotl(aC, int32(31))
	iz = base.B2i32(5 < uint32(iy))
	iA = 1
	if iA<<(uint(iy)%32)&43 != 0 {
		goto eU
	}
	iB = iA
eV:
	if iB == 0 {
		goto eT
	}
	bm = iz
	iC = aC&1 | 20
	goto eQ
eU:
	iB = iz
	goto eV
az:
	iH = 1
	m.StepsLeft = b - 1
	nN = Fn10915(m, aC, bn, iH, c4)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == iH {
		g = c
		h = aC
		i = e
		j = c4
		k = bn
		l = E
		A = aL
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
		z = 7
		goto a
	}
	c5 = nN
	goto aA
aB:
	iI = base.B2i32(c5 == 0)
	if c5 == 0 {
		b1 = iI
		bo = bn
		goto e
	}
	ai = 1
	b2 = iI
	a0 = bn
	ah = aL
	af = a6
	goto f
aC:
	rZ = *(*float64)(unsafe.Add(a, _consts[5]))
	e1 = base.F64_lt(rZ, base.F64_convert_i32_u(c))
	if e1 != 0 {
		jm = c
		fp = aC
		fq = e1
		fr = bo
		fs = E
		hN = aL
		ft = K
		fu = L
		fv = G
		fw = a6
		fx = H
		fy = I
		fz = J
		fA = O
		fB = B
		fC = C
		fD = D
		fE = F
		goto bv
	}
	iJ = e1
	goto aD
aE:
	nS = *(*int32)(unsafe.Add(a, _consts[3]))
	c6 = nS
	goto aF
aG:
	m.StepsLeft = b - 1
	nU = Fn7675(m, B, c6)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		g = c
		h = ai
		i = e
		j = c6
		k = a0
		l = E
		A = ah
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
		z = 8
		goto a
	}
	c7 = nU
	goto aH
aI:
	nX = base.B2i32(c7&-3 == 0)
	if c7&-3 == 0 {
		jn = c
		jo = ai
		fF = nX
		fG = a0
		fH = E
		hO = ah
		fI = K
		fJ = L
		fK = G
		fL = af
		fM = H
		fN = I
		fO = J
		fP = O
		fQ = B
		fR = C
		fS = D
		fT = F
		goto bB
	}
	c8 = d + 188
	goto aJ
aK:
	m.StepsLeft = b - 1
	nZ = Fn536(m, B, c8)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		g = c
		h = ai
		i = e
		j = c8
		k = a0
		l = E
		A = ah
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
		z = 9
		goto a
	}
	bp = nZ
	goto aL
aM:
	c9 = a0
	goto aN
aP:
	m.StepsLeft = b - 1
	n4 = Fn7484(m, bp)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g = c
		h = ai
		i = e
		j = bp
		k = c9
		l = E
		A = ah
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
		z = 10
		goto a
	}
	iL = n4
	goto aQ
aR:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+188))
	T = iM
	e2 = base.B2i32(iM == 0)
	goto aS
aT:
	if e2 != 0 {
		goto C
	}
	if T&3 != 0 {
		goto C
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(T)))
	bq = L
	iR = n8 & 31
eW:
	iS = iR - 10
	switch iS {
	case 0:
		bs = iS
		bt = bq
		goto g
	default:
	case 5:
		goto eX
	case 11:
		goto eY
	}
eZ:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 1
	n9 = *(*int32)(unsafe.Add(a, _consts[4]))
	da = d + 144
	br = n9
	goto aU
eX:
	iU = *(*int32)(unsafe.Add(a, uint32(T+12)))
	iV = base.B2i32(iU != 1)
	if iU != 1 {
		bs = iV
		bt = bq
		goto g
	}
	aj = ai
	b3 = T
	a1 = iV
	ac = ah
	aU = bq
	Y = af
	Z = a7
	goto h
eY:
	iT = base.B2i32(2 <= uint32(T))
	if 2 <= uint32(T) {
		bs = iT
		bt = bq
		goto g
	}
	aj = ai
	b3 = T
	a1 = iT
	ac = ah
	aU = bq
	Y = af
	Z = a7
	goto h
C:
	iN = base.I32_rotl(T, int32(31))
	iO = base.B2i32(5 < uint32(iN))
	iP = 1
	if iP<<(uint(iN)%32)&43 != 0 {
		goto e0
	}
	iQ = iP
e1:
	if iQ == 0 {
		goto eZ
	}
	bq = iO
	iR = T&1 | 20
	goto eW
e0:
	iQ = iO
	goto e1
aV:
	iW = 1
	m.StepsLeft = b - 1
	ob = Fn10915(m, T, br, iW, da)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == iW {
		g = c
		h = ai
		i = e
		j = T
		k = da
		l = E
		A = ah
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
		z = 11
		goto a
	}
	db = ob
	goto aW
aX:
	iX = base.B2i32(db == 0)
	if db == 0 {
		bs = iX
		bt = br
		goto g
	}
	aj = ai
	b3 = T
	a1 = iX
	ac = ah
	aU = br
	Y = af
	Z = a7
	goto h
aY:
	iY = base.B2i32(5 <= uint32(c))
	if 5 <= uint32(c) {
		jp = c
		fU = T
		fV = iY
		fW = bs
		fX = E
		hP = ah
		fY = K
		fZ = bt
		f0 = G
		f1 = af
		f2 = H
		f3 = I
		f4 = J
		f5 = a7
		f6 = B
		f7 = C
		f8 = D
		f9 = F
		goto bH
	}
	iZ = T
	i0 = iY
	goto aZ
a0:
	og = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = og
	goto a1
a2:
	m.StepsLeft = b - 1
	oi = Fn7675(m, C, dc)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		g = c
		h = aj
		i = e
		j = dc
		k = a1
		l = E
		A = ac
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
		z = 12
		goto a
	}
	dd = oi
	goto a3
a4:
	ol = base.B2i32(dd&-3 == 0)
	if dd&-3 == 0 {
		jq = c
		jr = aj
		ga = ol
		gb = a1
		gc = E
		hQ = ac
		gd = K
		ge = aU
		gf = G
		gg = Y
		gh = H
		gi = I
		gj = J
		gk = Z
		gl = B
		gm = C
		gn = D
		gp = F
		goto bN
	}
	de = d + 188
	goto a5
a6:
	m.StepsLeft = b - 1
	on = Fn537(m, C, de)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		g = c
		h = aj
		i = e
		j = de
		k = a1
		l = E
		A = ac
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
		z = 13
		goto a
	}
	bu = on
	goto a7
a8:
	df = a1
	goto a9
bb:
	m.StepsLeft = b - 1
	os = Fn7484(m, bu)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		g = c
		h = aj
		i = e
		j = bu
		k = df
		l = E
		A = ac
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
		z = 14
		goto a
	}
	i2 = os
	goto bc
bd:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	U = i3
	e3 = base.B2i32(i3 == 0)
	goto be
bf:
	if e3 != 0 {
		goto D
	}
	if U&3 != 0 {
		goto D
	}
	ow = *(*int32)(unsafe.Add(a, uint32(U)))
	bv = K
	i8 = ow & 31
e2:
	i9 = i8 - 10
	switch i9 {
	case 0:
		bw = i9
		bx = bv
		goto l
	default:
	case 5:
		goto e3
	case 11:
		goto e4
	}
e5:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 1
	ox = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = d + 128
	b4 = ox
	goto bg
e3:
	jb = *(*int32)(unsafe.Add(a, uint32(U+12)))
	jc = base.B2i32(jb != 1)
	if jb != 1 {
		bw = jc
		bx = bv
		goto l
	}
	aa = c
	ak = aj
	by = U
	aV = jc
	al = E
	aB = ac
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
	goto c
e4:
	ja = base.B2i32(uint32(U) < 2)
	if uint32(U) < 2 {
		aa = c
		ak = aj
		by = U
		aV = ja
		al = E
		aB = ac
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
		goto c
	}
	bw = ja
	bx = bv
	goto l
D:
	i4 = base.I32_rotl(U, int32(31))
	i5 = base.B2i32(5 < uint32(i4))
	i6 = 1
	if i6<<(uint(i4)%32)&43 != 0 {
		goto e6
	}
	i7 = i6
e7:
	if i7 == 0 {
		goto e5
	}
	bv = i5
	i8 = U&1 | 20
	goto e2
e6:
	i7 = i5
	goto e7
bh:
	jd = 1
	m.StepsLeft = b - 1
	oz = Fn10915(m, U, b4, jd, dg)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == jd {
		g = c
		h = aj
		i = e
		j = U
		k = dg
		l = E
		A = ac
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
		z = 15
		goto a
	}
	dh = oz
	goto bi
bj:
	je = oB
	goto bk
bl:
	jf = base.B2i32(4 <= uint32(c))
	if 4 <= uint32(c) {
		js = c
		gq = U
		gr = jf
		gs = bw
		gt = E
		hR = ac
		gu = bx
		gv = a2
		gw = G
		gx = Y
		gy = H
		gz = I
		gA = J
		gB = Z
		gC = B
		gD = C
		gE = D
		gF = F
		goto bT
	}
	aa = c
	ak = U
	by = jf
	aV = bw
	al = E
	aB = ac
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
	goto c
bm:
	jg = 0
	oE = m.G1
	if oE == 2 {
		goto e8
	}
	dy = c
	e5 = jg
	e6 = 7
e9:
	oM = m.G1
	if oM == 2 {
		goto fa
	}
	e7 = jg
fb:
	oT = m.G1
	jh = 0
	if base.B2i32(oT == jh)|base.B2i32(e7 == jh) != 0 {
		goto fc
	}
	e8 = dy
fd:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(e7 == 1) != 0 {
		goto fe
	}
ff:
	oY = m.G1
	if oY == 0 {
		goto fg
	}
fh:
	o8 = m.G1
	if o8 == 1 {
		g = c
		h = di
		i = e
		j = dj
		k = dk
		l = dl
		A = ei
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
		z = 16
		goto a
	}
	goto bn
e8:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 12
	oI = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(e4)))
	oK = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	dy = oJ
	e5 = oK
	e6 = oL
	goto e9
E:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = jk
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = jj
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = e6
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 12
	goto fh
fa:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 4
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	e7 = oS
	goto fb
fc:
	m.StepsLeft = b - 1
	oU = Fn10881(m, dy, e5, e6)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		jj = dy
		jk = 0
		goto E
	}
	e8 = oU
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn5273(m, e8)
	a = m.M
	b = m.StepsLeft
	ji = 1
	oX = m.G1
	if oX == ji {
		jj = e8
		jk = ji
		goto E
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25282984
	pb = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = d + 32
	dA = pb
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5099(m, dA, 25361406, dz)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		g = dz
		h = dA
		i = e
		j = fa
		k = fb
		l = fc
		A = hM
		n = fd
		o = fe
		p = ff
		q = fg
		r = fh
		s = fi
		t = fj
		u = fk
		v = fl
		w = fm
		x = fn
		y = fo
		z = 17
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	pg = *(*int32)(unsafe.Add(a, _consts[6]))
	dB = pg
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5099(m, dB, 25231190, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		g = dB
		h = fp
		i = e
		j = fq
		k = fr
		l = fs
		A = hN
		n = ft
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
		z = 18
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25258531
	pl = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = d + 48
	dD = pl
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5099(m, dD, 25361406, dC)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == 1 {
		g = dC
		h = dD
		i = e
		j = fF
		k = fG
		l = fH
		A = hO
		n = fI
		o = fJ
		p = fK
		q = fL
		r = fM
		s = fN
		t = fO
		u = fP
		v = fQ
		w = fR
		x = fS
		y = fT
		z = 19
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	pq = *(*int32)(unsafe.Add(a, _consts[6]))
	dE = pq
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5099(m, dE, 25231190, 0)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		g = dE
		h = fU
		i = e
		j = fV
		k = fW
		l = fX
		A = hP
		n = fY
		o = fZ
		p = f0
		q = f1
		r = f2
		s = f3
		t = f4
		u = f5
		v = f6
		w = f7
		x = f8
		y = f9
		z = 20
		goto a
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 25209648
	pv = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = d - -64
	dG = pv
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5099(m, dG, 25361406, dF)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		g = dF
		h = dG
		i = e
		j = ga
		k = gb
		l = gc
		A = hQ
		n = gd
		o = ge
		p = gf
		q = gg
		r = gh
		s = gi
		t = gj
		u = gk
		v = gl
		w = gm
		x = gn
		y = gp
		z = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	pA = *(*int32)(unsafe.Add(a, _consts[6]))
	dH = pA
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5099(m, dH, 25231190, 0)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		g = dH
		h = gq
		i = e
		j = gr
		k = gs
		l = gt
		A = hR
		n = gu
		o = gv
		p = gw
		q = gx
		r = gy
		s = gz
		t = gA
		u = gB
		v = gC
		w = gD
		x = gE
		y = gF
		z = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	pF = *(*int32)(unsafe.Add(a, _consts[3]))
	dI = pF
	goto b0
b1:
	m.StepsLeft = b - 1
	pH = Fn7675(m, ab, dI)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == 1 {
		g = aa
		h = ak
		i = e
		j = dI
		k = aV
		l = al
		A = aB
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
		z = 23
		goto a
	}
	gG = pH
	goto b2
b3:
	dJ = gG
	goto b4
b5:
	if dJ != 0 {
		gI = dJ
		gJ = aV
		gK = aO
		gL = aF
		goto cn
	}
	dK = d + 188
	goto b6
b7:
	m.StepsLeft = b - 1
	pM = Fn504(m, ab, dK)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		g = aa
		h = ak
		i = e
		j = dK
		k = aV
		l = al
		A = aB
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
		z = 24
		goto a
	}
	bz = pM
	goto b8
b9:
	dL = aV
	goto ca
cc:
	m.StepsLeft = b - 1
	pR = Fn7484(m, bz)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		g = aa
		h = ak
		i = e
		j = bz
		k = dL
		l = al
		A = aB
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
		z = 25
		goto a
	}
	ju = pR
	goto cd
ce:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+188))
	R = jv
	gH = base.B2i32(jv == 0)
	goto cf
cg:
	if gH != 0 {
		goto F
	}
	if R&3 != 0 {
		goto F
	}
	pV = *(*int32)(unsafe.Add(a, uint32(R)))
	bA = aF
	jA = pV & 31
fi:
	jB = jA - 10
	switch jB {
	case 0:
		bB = jB
		bC = bA
		goto n
	default:
	case 5:
		goto fj
	case 11:
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	pW = *(*int32)(unsafe.Add(a, _consts[4]))
	dM = d + 112
	b5 = pW
	goto ch
fj:
	jD = *(*int32)(unsafe.Add(a, uint32(R+12)))
	jE = base.B2i32(jD != 1)
	if jD != 1 {
		bB = jE
		bC = bA
		goto n
	}
	dR = aa
	b6 = ak
	dS = R
	dT = jE
	dU = a3
	dV = bA
	goto m
fk:
	jC = base.B2i32(uint32(R) < 2)
	if uint32(R) < 2 {
		dR = aa
		b6 = ak
		dS = R
		dT = jC
		dU = a3
		dV = bA
		goto m
	}
	bB = jC
	bC = bA
	goto n
F:
	jw = base.I32_rotl(R, int32(31))
	jx = base.B2i32(5 < uint32(jw))
	jy = 1
	if jy<<(uint(jw)%32)&43 != 0 {
		goto fm
	}
	jz = jy
fn:
	if jz == 0 {
		goto fl
	}
	bA = jx
	jA = R&1 | 20
	goto fi
fm:
	jz = jx
	goto fn
ci:
	jF = 1
	m.StepsLeft = b - 1
	pY = Fn10915(m, R, b5, jF, dM)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == jF {
		g = aa
		h = ak
		i = e
		j = R
		k = dM
		l = al
		A = aB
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
		z = 26
		goto a
	}
	dN = pY
	goto cj
ck:
	jG = p0
	goto cl
cm:
	jH = base.B2i32(base.B2i32(uint32(aa) < 3) == 0)
	if base.B2i32(uint32(aa) < 3) == 0 {
		jI = R
		gM = jH
		gN = R
		gO = bB
		gP = a3
		gQ = bC
		goto ct
	}
	b7 = R
	gR = jH
	gS = R
	gT = bB
	b8 = al
	cE = aB
	bD = a3
	bE = am
	gU = ab
	b9 = an
	a8 = ao
	gV = ap
	gW = bC
	bF = aq
	ca = ar
	cb = as
	cc = at
	cd = au
	goto v
co:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25170204
	p3 = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = d + 80
	dP = p3
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5099(m, dP, 25361406, dO)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = dO
		h = dP
		i = e
		j = gI
		k = gJ
		l = al
		A = aB
		n = gK
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = gL
		u = aq
		v = ar
		w = as
		x = at
		y = au
		z = 27
		goto a
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	p8 = *(*int32)(unsafe.Add(a, _consts[6]))
	dQ = p8
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5099(m, dQ, 25231190, 0)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		g = dQ
		h = gM
		i = e
		j = gN
		k = gO
		l = al
		A = aB
		n = gP
		o = am
		p = ab
		q = an
		r = ao
		s = ap
		t = gQ
		u = aq
		v = ar
		w = as
		x = at
		y = au
		z = 28
		goto a
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	jJ = dR
	goto cA
cB:
	qe = *(*int32)(unsafe.Add(a, _consts[3]))
	dW = b7
	dX = bE
	dY = bF
	ce = qe
	dZ = bD
	d0 = a8
	goto cC
cD:
	m.StepsLeft = b - 1
	qg = Fn7675(m, a8, ce)
	a = m.M
	b = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		g = b7
		h = dW
		i = e
		j = dX
		k = dY
		l = b8
		A = cE
		n = bD
		o = bE
		p = ce
		q = b9
		r = a8
		s = dZ
		t = d0
		u = bF
		v = ca
		w = cb
		x = cc
		y = cd
		z = 29
		goto a
	}
	d1 = qg
	goto cE
cF:
	jK = base.B2i32(d1&-3 == 0)
	if d1&-3 == 0 {
		ke = jK
		kf = dW
		ha = e
		hb = dX
		hc = dY
		hd = b8
		hS = cE
		he = bD
		hf = bE
		hg = ce
		hh = b9
		hi = a8
		hj = dZ
		hk = d0
		hl = bF
		hm = ca
		hn = cb
		ho = cc
		hp = cd
		goto dd
	}
	jL = jK
	goto cG
cI:
	d3 = d + 168
	aR = d + 180
	aS = d + 176
	ag = d + 172
	goto cJ
cK:
	m.StepsLeft = b - 1
	ql = Fn500(m, aQ, aP, ad, aR, aS, ag, d3)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		g = d3
		h = aG
		i = e
		j = aW
		k = av
		l = aw
		A = ad
		n = aR
		o = aS
		p = cf
		q = aX
		r = d2
		s = aP
		t = aQ
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		z = 30
		goto a
	}
	d4 = ql
	goto cL
cM:
	qo = base.B2i32(d4 == 0)
	if d4 == 0 {
		kg = qo
		hq = aG
		hr = e
		hs = aW
		ht = av
		hu = aw
		hT = ad
		hv = aR
		hw = aS
		hx = cf
		hy = aX
		hz = d2
		hA = aP
		hB = aQ
		hC = ag
		hD = ax
		hE = ay
		hF = az
		hG = aA
		goto dj
	}
	if aW < 0 {
		goto fo
	}
	a4 = aW
fp:
	qp = base.B2i32(24 < uint32(a4))
	if 24 < uint32(a4) {
		cl = qp
		cm = aG
		cn = e
		co = aW
		cp = av
		cq = aw
		cF = ad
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
		goto i
	}
	if av < 0 {
		goto fq
	}
	bG = av
fr:
	qq = base.B2i32(59 < uint32(bG))
	if 59 < uint32(bG) {
		cl = qq
		cm = aG
		cn = e
		co = aW
		cp = av
		cq = aw
		cF = ad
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
		goto i
	}
	gX = aX + 60
	if aX < 0 {
		goto fs
	}
	cg = aX
ft:
	qr = base.B2i32(59 < uint32(cg))
	if 59 < uint32(cg) {
		cl = qr
		cm = aG
		cn = e
		co = gX
		cp = av
		cq = aw
		cF = ad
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
		goto i
	}
	d5 = base.B2i32(a4 != 24)
	d6 = gX
	aH = bG
	aI = cg
	d7 = a4
	goto cN
fo:
	a4 = aW + 24
	goto fp
fq:
	bG = av + 60
	goto fr
fs:
	cg = gX
	goto ft
cO:
	if d5 != 0 {
		jT = d5
		V = aG
		a5 = d7
		goto cS
	}
	jQ = aH | aI
	if jQ != 0 {
		cl = jQ
		cm = aG
		cn = e
		co = d6
		cp = av
		cq = aw
		cF = ad
		cr = aR
		cs = aS
		ct = aH
		cu = aI
		cv = d7
		cw = aP
		cx = aQ
		cy = ag
		cz = ax
		cA = ay
		cB = az
		cC = aA
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
	d8 = d + 16
	gY = 0
	goto cP
cQ:
	jR = 1
	m.StepsLeft = b - 1
	qu = Fn10915(m, aG, 43, jR, d8)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == jR {
		g = d8
		h = aG
		i = e
		j = d6
		k = av
		l = aw
		A = ad
		n = aR
		o = aS
		p = aH
		q = aI
		r = gY
		s = aP
		t = aQ
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		z = 31
		goto a
	}
	jS = qu
	goto cR
cT:
	jU = *(*int32)(unsafe.Add(a, uint32(d)+184))
	gZ = aI + aH*60 + a5*3600 - jU
	qx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	qy = *(*int32)(unsafe.Add(a, uint32(d)+180))
	g0 = gZ
	aD = qy
	a9 = base.B2i32(86399 < uint32(gZ))
	ba = qx
	d9 = base.B2i32(0 <= gZ)
	bb = jU
	goto cU
cV:
	g1 = 0
	qA = m.G1
	if qA == 2 {
		goto fu
	}
	g2 = e
	g3 = 36
	ea = 25603588
	jV = g1
	jW = g1
fv:
	qK = m.G1
	if qK == 2 {
		goto fw
	}
	jX = g1
fx:
	qR = m.G1
	if qR == 0 {
		goto fy
	}
	g5 = jV
	g6 = jW
fz:
	qW = m.G1
	jZ = 0
	if base.B2i32(qW == jZ)|base.B2i32(jX == jZ) != 0 {
		goto fA
	}
	j0 = ea
fB:
	qZ = m.G1
	if qZ == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q9 = m.G1
	if q9 == 1 {
		g = g0
		h = V
		i = e
		j = aD
		k = av
		l = aw
		A = ad
		n = a9
		o = ba
		p = aH
		q = aI
		r = a5
		s = d9
		t = bb
		u = ag
		v = ax
		w = ay
		x = az
		y = aA
		z = 32
		goto a
	}
	aE = j1
	goto cW
fu:
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD - 20
	qE = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(qE)))
	qF = *(*int32)(unsafe.Add(a, uint32(ch)))
	qG = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	qJ = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	g2 = qF
	g3 = qG
	ea = qH
	jV = qJ
	jW = qI
	goto fv
fD:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = 0
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = g2
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = g3
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = g6
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = g5
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 20
	j1 = 0
	goto G
fw:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	jX = qQ
	goto fx
fy:
	qS = m.G0
	g4 = qS - 16
	m.G0 = g4
	m.StepsLeft = b - 1
	jY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = jY
	qT = *(*int32)(unsafe.Add(a, uint32(jY+28)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT+12)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU+328)))
	g5 = qV
	g6 = g4
	goto fz
fA:
	m.StepsLeft = b - 1
	qX = Fn5676(m, g5, g2, g3, ea)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		goto fD
	}
	j0 = qX
	goto fB
fC:
	m.G0 = g6 + 16
	j1 = j0
	goto G
cX:
	j2 = aE + 20
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if rb&1 == 0 {
		goto fE
	}
	g7 = j2
fF:
	if d9 != 0 {
		goto fG
	}
	j3 = -1
fH:
	if aD == 0 {
		bc = aD
		goto j
	}
	if aD&3 != 0 {
		bc = aD
		goto j
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if rd&31 != 15 {
		bc = aD
		goto j
	}
	re = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if re != 3 {
		bc = aD
		goto j
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	bc = rf
j:
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = bc
	aJ = g7
	bH = base.B2i32(bc == 0)
	bd = bc
	bI = ba + j3
	goto cY
fE:
	rc = *(*int32)(unsafe.Add(a, uint32(j2)))
	g7 = rc
	goto fF
fG:
	j3 = a9
	goto fH
cZ:
	if bH != 0 {
		goto o
	}
	if bd&3 != 0 {
		goto o
	}
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5669(m, aE, bd)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		g = aJ
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		A = ad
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
		z = 33
		goto a
	}
	goto o
c2:
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = 1
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = g8
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = g8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 137
	*(*float32)(unsafe.Add(a, uint32(aJ)+12)) = base.F32_demote_f64(ad)
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aI | (aH<<6 | a5<<12)
	g9 = base.B2i32(V == g8)
	goto c3
c4:
	if g9 != 0 {
		goto H
	}
	if V&3 != 0 {
		goto H
	}
	rl = *(*int32)(unsafe.Add(a, uint32(V)))
	j6 = rl & 31
fI:
	j7 = j6 - 10
	switch j7 {
	case 0:
		cj = j7
		goto q
	default:
	case 5:
		goto fJ
	case 11:
		goto fK
	}
fL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	rm = *(*int32)(unsafe.Add(a, _consts[4]))
	eb = rm
	goto c5
fJ:
	j9 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	ka = base.B2i32(j9 != 1)
	if j9 != 1 {
		cj = ka
		goto q
	}
	ed = ka
	ck = aE
	goto p
fK:
	j8 = base.B2i32(2 <= uint32(V))
	if 2 <= uint32(V) {
		cj = j8
		goto q
	}
	ed = j8
	ck = aE
	goto p
H:
	j4 = base.I32_rotl(V, int32(31))
	if int32(1)<<(uint(j4)%32)&43 != 0 {
		goto fM
	}
	j5 = 0
fN:
	if j5 != 0 {
		goto fL
	}
	j6 = V&1 | 20
	goto fI
fM:
	j5 = base.B2i32(uint32(j4) <= 5)
	goto fN
c6:
	kb = 1
	m.StepsLeft = b - 1
	ro = Fn10915(m, V, eb, kb, d)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == kb {
		g = eb
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		A = ad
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
		z = 34
		goto a
	}
	ec = ro
	goto c7
c8:
	kc = rq
	goto c9
da:
	m.StepsLeft = b - 1
	rs = Fn432(m, aE, V)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		g = cj
		h = V
		i = bH
		j = bd
		k = aE
		l = aw
		A = ad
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
		z = 35
		goto a
	}
	kd = rs
	goto db
dc:
	m.G0 = d + 192
	m.StepsLeft = b
	return ck
de:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25221362
	rw = *(*int32)(unsafe.Add(a, _consts[0]))
	ee = d + 96
	ef = rw
	goto df
dg:
	m.StepsLeft = b - 1
	Fn5099(m, ef, 25361406, ee)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		g = ee
		h = ef
		i = ha
		j = hb
		k = hc
		l = hd
		A = hS
		n = he
		o = hf
		p = hg
		q = hh
		r = hi
		s = hj
		t = hk
		u = hl
		v = hm
		w = hn
		x = ho
		y = hp
		z = 36
		goto a
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	rB = *(*int32)(unsafe.Add(a, _consts[6]))
	eg = rB
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5099(m, eg, 25261546, 0)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		g = eg
		h = hq
		i = hr
		j = hs
		k = ht
		l = hu
		A = hT
		n = hv
		o = hw
		p = hx
		q = hy
		r = hz
		s = hA
		t = hB
		u = hC
		v = hD
		w = hE
		x = hF
		y = hG
		z = 37
		goto a
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	rG = *(*int32)(unsafe.Add(a, _consts[6]))
	hH = rG
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5099(m, hH, 25261546, 0)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		g = hH
		h = cm
		i = cn
		j = co
		k = cp
		l = cq
		A = cF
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
		z = 38
		goto a
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1804(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var J, eu, ev, ew, ex, ey, ac, ez, eA, eB, eC, c, o, bc, bd, eD int32
	var eE, eF, eG, eH, eI, eJ, R, eK, ay, r, eL, eM, eN, g, eO, L int32
	var eP, be, eQ, eR, eS, eT, bf, eU, bg, bh, bi, eV, eW, bj, eX, eY int32
	var bk, bl, eZ, e0, e1, e2, bm, az, aA, s, e3, e4, e5, e6, e7, e8 int32
	var aB, bn, bo, e9, aC, aD, fa, bp, bq, fb, S, ad, b, aE, aF, aG int32
	var fc, fd, fe, ff, fg, br, fh, aH, bs, ae, fi, bt, fj, af, fk, bu int32
	var fl, bv, fm, fn, fo, bw, ag, fp, bx, fq, by, fr, fs, bz, ft, bA int32
	var fu, bB, fv, aI, fw, D, bC, bD, t, fx, fy, fz, fA, fB, fC, bE int32
	var fD, fE, fF, aJ, aK, fG, bF, aL, fH, fI, bG, fJ, fK, bH, fL, fM int32
	var P, bI, T, fN, U, bJ, fO, bK, fP, bL, fQ, bM, fR, bN, bO, fS int32
	var bP, bQ, bR, bS, bT, fT, bU, fU, fV, E, bV, bW, u, fW, fX, fY int32
	var fZ, f0, f1, bX, f2, f3, bY, bZ, f4, f5, b0, f6, b1, f7, b2, f8 int32
	var b3, f9, b4, ga, b5, ah, gb, gc, gd, b6, ge, gf, gg, gh, b7, gi int32
	var gj, gk, b8, gl, gm, gn, b9, ca, gp, cb, cc, cd, ce, cf, gq, cg int32
	var gr, gs, gt, aM, gu, ch, ci, gv, gw, cj, gx, gy, gz, gA, gB, ck int32
	var gC, gD, gE, gF, gG, gH, cl, cm, cn, N, gI, co, aN, cp, ai, gJ int32
	var gK, gL, gM, aO, gN, gO, gP, gQ, gR, gS, h, cq, cr, cs, gT, gU int32
	var ct, gV, gW, cu, cv, gX, gY, gZ, g0, cw, cx, cy, v, g1, g2, g3 int32
	var g4, g5, g6, cz, g7, g8, aP, cA, cB, V, g9, ha, hb, hc, aQ, hd int32
	var he, hf, hg, hh, hi, i, cC, cD, cE, hj, hk, cF, hl, hm, cG, cH int32
	var hn, ho, hp, hq, cI, cJ, cK, w, hr, hs, ht, hu, hv, hw, cL, hx int32
	var hy, aR, cM, cN, hz, hA, hB, W, aj, cO, cP, hC, hD, aS, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, X, cQ, ak, hM, hN, hO, hP, hQ, j, cR int32
	var cS, cT, hR, hS, cU, hT, hU, cV, cW, hV, hW, hX, hY, cX, cY, cZ int32
	var x, hZ, h0, h1, h2, h3, h4, c0, h5, h6, h7, c1, aT, c2, Y, c3 int32
	var c4, h8, c5, h9, ia, ib, c6, ic, id, ie, ig, ih, ii, Z, c7, al int32
	var ij, ik, il, im, in, k, c8, c9, da, io, ip, db, iq, ir, dc, dd int32
	var is, it, iu, iv, de, df, dg, y, iw, ix, iy, iz, iA, iB, dh, iC int32
	var iD, iE, di, aU, dj, aa, dk, dl, iF, dm, iG, iH, iI, dn, iJ, iK int32
	var iL, iM, iN, iO, do, F, dp, dq, z, iP, iQ, iR, iS, iT, iU, dr int32
	var iV, iW, aV, ds, iX, iY, dt, iZ, i0, i1, aW, i2, G, du, dv, A int32
	var i3, i4, i5, i6, i7, i8, dw, i9, ja, jb, am, ab, Q, aX, jc, dx int32
	var jd, aY, aZ, an, a0, je, n, p, d, ao, dy, jf, jg, jh, ji, jj int32
	var jk, ap, jl, dz, jm, jn, dA, K, jo, jp, jq, jr, a1, a2, dB, dC int32
	var js, dD, jt, ju, dE, dF, a3, aq, dG, dH, jv, dI, jw, jx, dJ, jy int32
	var a4, ar, dK, dL, jz, dM, jA, jB, dN, dO, jC, jD, jE, dP, as, at int32
	var jF, dQ, dR, dS, jG, dT, jH, jI, dU, dV, jJ, dW, a5, a6, dX, dY int32
	var jK, dZ, jL, jM, d0, jN, a7, d1, au, jO, d2, jP, d3, jQ, jR, d4 int32
	var jS, jT, jU, jV, a8, d5, jW, jX, a9, H, d6, d7, B, jY, jZ, j0 int32
	var j1, j2, j3, d8, j4, d9, l, av, f, aw, j5, ea, ba, eb, O, j6 int32
	var ec, j7, j8, ed, j9, ee, ka, kb, ef, kc, kd, eg, ke, kf, eh, kg int32
	var kh, ki, ei, kj, kk, kl, ej, bb, km, kn, ek, ko, kp, el, kq, em int32
	var kr, en, eo, ks, I, ep, eq, C, kt, ku, kv, kw, kx, ky, er, kz int32
	var es, kA, et, q, kB, kC, kD, kE, kF, kG, kH, ax, kI, kJ, kK int32
	J = 0
	eu = m.G1
	if eu == 2 {
		goto J
	}
	c = l0
	o = l1
	bc = J
	bd = J
K:
	eD = m.G1
	if eD == 2 {
		goto L
	}
	R = J
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	ay = bc
	r = bd
O:
	eL = m.G1
	if eL == 0 {
		goto P
	}
	b = ay
	aE = r
	aF = J
	aG = J
Q:
	fc = m.G1
	if fc == 0 {
		goto R
	}
	n = c
	p = o
	d = b
	ao = aE
	dy = R
S:
	jf = m.G1
	if jf == 0 {
		goto T
	}
	ap = ao
U:
	jl = m.G1
	dz = 0
	if base.B2i32(jl == dz)|base.B2i32(dy == dz) != 0 {
		goto V
	}
	dA = ap
W:
	K = dA
d:
	jo = m.G1
	if jo == 0 {
		goto X
	}
	l = n
	av = p
	f = d
	aw = K
e:
	j5 = m.G1
	if j5 == 0 {
		goto Y
	}
	et = aw
Z:
	q = et
a:
	kB = m.G1
	if kB == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	c = ez
	o = eA
	bc = eB
	bd = eC
	goto K
ab:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = n
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ap
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 16
	m.StepsLeft = e
	return 0
L:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	R = eJ
	goto M
N:
	ay = base.B2i32(c == 0)
	r = -2
	goto O
P:
	if ay != 0 {
		q = r
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eM == 0 {
		q = r
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eN == 0 {
		q = r
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		q = r
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	if eO != c {
		q = r
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch L - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		q = r
		goto a
	default:
	}
	if L == 666 {
		goto h
	}
	if L != 42 {
		q = r
		goto a
	}
h:
	if 5 < uint32(o) {
		q = r
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eP == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be != 0 {
		goto ac
	}
ad:
	if o == 4 {
		goto j
	}
	if L != 666 {
		goto j
	}
i:
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eR
	m.StepsLeft = e
	return -2
j:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eS == 0 {
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	eU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if eU != 0 {
		goto af
	}
	if be != 0 {
		S = L
		ad = J
		goto b
	}
	if o == 4 {
		S = L
		ad = J
		goto b
	}
	if o == 5 {
		goto ag
	}
	bp = 0
ah:
	if 4 < bf {
		goto ai
	}
	bq = 0
aj:
	if bf<<1+bq < o<<1+bp {
		S = L
		ad = J
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fb
	m.StepsLeft = e
	return -5
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eQ == 0 {
		goto i
	}
	goto ad
ae:
	eT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eT
	m.StepsLeft = e
	return -5
b:
	b = g
	aE = base.B2i32(S == 42)
	aF = S
	aG = ad
	goto Q
af:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if bg == 16 {
		goto ak
	}
	if bg < 8 {
		goto al
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bl + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+eZ))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = uint16(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	bm = e2 - 8
am:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = bm
al:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(aA) < uint32(az) {
		goto an
	}
	s = az
ao:
	if s == 0 {
		aC = az
		aD = aA
		goto k
	}
	if s != 0 {
		goto ap
	}
aq:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e5 + s
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e6 + s
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e7 + s
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = e8 - s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = bn - s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bo
	if s != bn {
		aC = aB
		aD = bo
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e9
	aC = aB
	aD = 0
k:
	if aC != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = -1
	m.StepsLeft = e
	return 0
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bh + bi
	eV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(bh+eV))) = uint8(eW)
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bj + bi
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+eX))) = uint8(eY)
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = uint16(bk)
	bm = bk
	goto am
an:
	s = aA
	goto ao
ap:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, e3, e4, s)
	goto aq
ar:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = fa
	ad = aD
	goto b
ag:
	bp = -9
	goto ah
ai:
	bq = -9
	goto aj
R:
	if aE == 0 {
		goto as
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ff == 0 {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = 0
	fh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < fh {
		ae = br
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH < 2 {
		ae = br
		goto f
	}
	if uint32(aH) < 6 {
		ae = 64
		goto f
	}
	if aH == 6 {
		goto au
	}
	bs = 192
av:
	ae = bs
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG + 1
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = ae | (fg<<12 - 30720)
	fj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fj != 0 {
		goto aw
	}
	af = bt
ax:
	fk = int32(uint32(af) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(fi+aG))) = uint8(fk)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + 1
	fl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = 31
	fm = base.I32_rem_u_s(af, bv)
	fn = fm | af ^ bv
	*(*uint8)(unsafe.Add(a, uint32(fl+bu))) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fo != 0 {
		goto ay
	}
az:
	aI = 0
	m.StepsLeft = e - 1
	fw = Fn1789(m, aI, aI, aI)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fw
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = e - 1
	Fn1829(m, D)
	a = m.M
	e = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bC) < uint32(bD) {
		goto aA
	}
	t = bD
aB:
	if t == 0 {
		goto l
	}
	if t != 0 {
		goto aC
	}
aD:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fz + t
	fA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = fA + t
	fB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fB + t
	fC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fC - t
	bE = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bE - t
	if bE != t {
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = fD
l:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fE != 0 {
		goto aE
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = fF
aF:
	if aJ == 57 {
		goto aG
	}
	cl = aJ
aH:
	switch cl - 69 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	case 22:
		goto o
	case 34:
		goto p
	}
q:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jb != 0 {
		aY = c
		aZ = o
		an = b
		a0 = R
		goto r
	}
	am = c
	ab = o
	Q = b
	aX = R
aI:
	jc = *(*int32)(unsafe.Add(a, uint32(Q)+116))
	if jc != 0 {
		aY = am
		aZ = ab
		an = Q
		a0 = aX
		goto r
	}
	if ab == 0 {
		goto aJ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jd = base.B2i32(dx == 666)
	if dx == 666 {
		l = am
		av = ab
		f = Q
		aw = jd
		goto e
	}
	aY = am
	aZ = ab
	an = Q
	a0 = aX
r:
	je = *(*int32)(unsafe.Add(a, uint32(an)+132))
	n = aY
	p = aZ
	d = an
	ao = je
	dy = a0
	goto S
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
p:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
	if iN != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = e - 1
	Fn1829(m, G)
	a = m.M
	e = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(du) < uint32(dv) {
		goto aP
	}
	A = dv
aQ:
	if A == 0 {
		goto t
	}
	if A != 0 {
		goto aR
	}
aS:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i5 + A
	i6 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i6 + A
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i7 + A
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i8 - A
	dw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = dw - A
	if dw != A {
		goto t
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i9
t:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ja == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
o:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+36))
	if ih == 0 {
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = ii
aT:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al == ij {
		goto aU
	}
	aU = al
	dj = c7
	aa = Z
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk + dl
	iF = *(*int32)(unsafe.Add(a, uint32(dj)+36))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk+iF))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + dl
	iG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iG+aU))) = uint8(dm)
	if dm != 0 {
		Z = aa
		goto aT
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+44))
	if iI == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(dn) <= uint32(aa) {
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	iL = Fn1793(m, iJ, aa+iK, dn-aa)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iL
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto p
n:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+28))
	if hK != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto o
m:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if cn != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
as:
	if aF != 666 {
		aJ = aF
		goto aF
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fd == 0 {
		am = c
		ab = o
		Q = b
		aX = R
		goto aI
	}
	fe = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fe
	m.StepsLeft = e
	return -5
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	goto q
au:
	bs = 128
	goto av
aw:
	af = bt | 32
	goto ax
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw + ag
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fq = int32(uint32(bx) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(fp+bw))) = uint8(fq)
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by + ag
	fr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fs = int32(uint32(bx) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(fr+by))) = uint8(fs)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz + ag
	ft = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fu = int32(uint32(bA) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ft+bz))) = uint8(fu)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + ag
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fv+bB))) = uint8(bA)
	goto az
aA:
	t = bC
	goto aB
aC:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, fx, fy, t)
	goto aD
aG:
	aK = 0
	m.StepsLeft = e - 1
	fG = Fn1793(m, aK, aK, aK)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fG
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF + aL
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fI = 31
	*(*uint8)(unsafe.Add(a, uint32(fH+bF))) = uint8(fI)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG + aL
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fK = 139
	*(*uint8)(unsafe.Add(a, uint32(fJ+bG))) = uint8(fK)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + aL
	fL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fM = 8
	*(*uint8)(unsafe.Add(a, uint32(fL+bH))) = uint8(fM)
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P == 0 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + 1
	bZ = 2
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(P)))
	b0 = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if f6 != 0 {
		goto a1
	}
	b1 = b0
a2:
	f7 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if f7 != 0 {
		goto a3
	}
	b2 = 0
a4:
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if f8 != 0 {
		goto a5
	}
	b3 = 0
a6:
	f9 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if f9 != 0 {
		goto a7
	}
	b4 = 0
a8:
	ga = base.B2i32(f5 != b0) | b1 | b2 | b3 | b4
	*(*uint8)(unsafe.Add(a, uint32(f4+bY))) = uint8(ga)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + ah
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	*(*uint8)(unsafe.Add(a, uint32(gb+b5))) = uint8(gd)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6 + ah
	ge = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	gh = int32(uint32(gg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ge+b6))) = uint8(gh)
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7 + ah
	gi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(gj)+6)))
	*(*uint8)(unsafe.Add(a, uint32(gi+b7))) = uint8(gk)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8 + ah
	gl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+7)))
	*(*uint8)(unsafe.Add(a, uint32(gl+b8))) = uint8(gn)
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b9 != 9 {
		goto a9
	}
	cd = bZ
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	gq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(gq+ce))) = uint8(cd)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + cf
	gr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	*(*uint8)(unsafe.Add(a, uint32(gr+cg))) = uint8(gt)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if gu != 0 {
		goto bb
	}
	ck = aM
bc:
	gC = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	if gC != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto m
bf:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = gH
	goto aH
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bI + T
	fN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(fN+bI))) = uint8(U)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ + T
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fO+bJ))) = uint8(U)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK + T
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fP+bK))) = uint8(U)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL + T
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fQ+bL))) = uint8(U)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bM + T
	fR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fR+bM))) = uint8(U)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN != 9 {
		goto bg
	}
	bR = 2
bh:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(fT+bS))) = uint8(bR)
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU + bT
	fU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fV = 3
	*(*uint8)(unsafe.Add(a, uint32(fU+bU))) = uint8(fV)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = e - 1
	Fn1829(m, E)
	a = m.M
	e = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bV) < uint32(bW) {
		goto bi
	}
	u = bW
bj:
	if u == 0 {
		goto u
	}
	if u != 0 {
		goto bk
	}
bl:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fY + u
	fZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fZ + u
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f0 + u
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f1 - u
	bX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bX - u
	if bX != u {
		goto u
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = f2
u:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f3 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	m.StepsLeft = e
	return 0
bg:
	bO = 4
	fS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < fS {
		goto bm
	}
	bP = 0
bn:
	if bN < 2 {
		goto bo
	}
	bQ = bP
bp:
	bR = bQ
	goto bh
bm:
	bP = bO
	goto bn
bo:
	bQ = bO
	goto bp
bi:
	u = bV
	goto bj
bk:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, fW, fX, u)
	goto bl
a1:
	b1 = bZ
	goto a2
a3:
	b2 = 4
	goto a4
a5:
	b3 = 8
	goto a6
a7:
	b4 = 16
	goto a8
a9:
	ca = 4
	gp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < gp {
		goto bq
	}
	cb = 0
br:
	if b9 < 2 {
		goto bs
	}
	cc = cb
bt:
	cd = cc
	goto ba
bq:
	cb = ca
	goto br
bs:
	cc = ca
	goto bt
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch + ci
	gv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	*(*uint8)(unsafe.Add(a, uint32(gv+ch))) = uint8(gw)
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + ci
	gx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+20))
	gA = int32(uint32(gz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(gx+cj))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ck = gB
	goto bc
bd:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = e - 1
	gG = Fn1793(m, gD, gE, gF)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gG
	goto be
aY:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+20)))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aN = gI - co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cp) < uint32(N+aN) {
		goto bu
	}
	W = N
	aj = aN
	cO = cn
	cP = co
bv:
	if aj != 0 {
		goto bw
	}
bx:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = aj + hD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	hE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+44))
	if hF == 0 {
		goto v
	}
	if uint32(aS) <= uint32(W) {
		goto v
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	hI = Fn1793(m, hG, hH+W, aS-W)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hI
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto aZ
bu:
	ai = cp - N
	if ai != 0 {
		goto by
	}
bz:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	gN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
	if gO == 0 {
		goto w
	}
	if uint32(aO) <= uint32(N) {
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	gR = Fn1793(m, gP, gQ+N, aO-N)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gR
w:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + gS
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if cq == 16 {
		goto bA
	}
	if cq < 8 {
		goto bB
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cv + 1
	gX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cv+gX))) = uint8(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = uint16(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	cw = g0 - 8
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = cw
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cx) < uint32(cy) {
		goto bD
	}
	v = cy
bE:
	if v == 0 {
		goto x
	}
	if v != 0 {
		goto bF
	}
bG:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g3 + v
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g4 + v
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g5 + v
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g6 - v
	cz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cz - v
	if v != cz {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g7
x:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g8 != 0 {
		goto s
	}
	aP = aN - ai
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cA) < uint32(aP) {
		goto bH
	}
	cN = aP
bI:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+16))
	W = 0
	aj = cN
	cO = hB
	cP = hz
	goto bv
by:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, gJ+N, gL+gM, ai)
	goto bz
bA:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cr + cs
	gT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cr+gT))) = uint8(gU)
	ct = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ct + cs
	gV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(ct+gV))) = uint8(gW)
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = uint16(cu)
	cw = cu
	goto bC
bD:
	v = cx
	goto bE
bF:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, g1, g2, v)
	goto bG
bH:
	cB = aP
	V = cA
bJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if V != 0 {
		goto bK
	}
bL:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	hd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+44))
	if he == 0 {
		goto y
	}
	if aQ == 0 {
		goto y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	hh = Fn1793(m, hf, hg, aQ)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hh
y:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + hi
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if cC == 16 {
		goto bM
	}
	if cC < 8 {
		goto bN
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cH + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cH+hn))) = uint8(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = uint16(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	cI = hq - 8
bO:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = cI
bN:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cJ) < uint32(cK) {
		goto bP
	}
	w = cK
bQ:
	if w == 0 {
		goto z
	}
	if w != 0 {
		goto bR
	}
bS:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ht + w
	hu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hu + w
	hv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hv + w
	hw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hw - w
	cL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cL - w
	if w != cL {
		goto z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hx
z:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hy != 0 {
		goto s
	}
	aR = cB - V
	cM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cM) < uint32(aR) {
		cB = aR
		V = cM
		goto bJ
	}
	cN = aR
	goto bI
bK:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, g9, hb+hc, V)
	goto bL
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cD + cE
	hj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cD+hj))) = uint8(hk)
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cF + cE
	hl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(cF+hl))) = uint8(hm)
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))) = uint16(cG)
	cI = cG
	goto bO
bP:
	w = cJ
	goto bQ
bR:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, hr, hs, w)
	goto bS
bw:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, hC+W, cO+cP, aj)
	goto bx
aW:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = hL
bT:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak == hM {
		goto bU
	}
	aT = ak
	c2 = cQ
	Y = X
bV:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3 + c4
	h8 = *(*int32)(unsafe.Add(a, uint32(c2)+28))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+h8))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + c4
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(h9+aT))) = uint8(c5)
	if c5 != 0 {
		X = Y
		goto bT
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+44))
	if ib == 0 {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c6) <= uint32(Y) {
		goto A
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+48))
	id = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	ie = Fn1793(m, ic, Y+id, c6-Y)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ie
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto aX
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(cQ)+44))
	if hN == 0 {
		goto B
	}
	if uint32(ak) <= uint32(X) {
		goto B
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	hQ = Fn1793(m, hO, X+hP, ak-X)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hQ
B:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if cR == 16 {
		goto bW
	}
	if cR < 8 {
		goto bX
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cW + 1
	hV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cW+hV))) = uint8(hW)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = uint16(hX)
	hY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	cX = hY - 8
bY:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = cX
bX:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(cY) < uint32(cZ) {
		goto bZ
	}
	x = cZ
b0:
	if x == 0 {
		goto C
	}
	if x != 0 {
		goto b1
	}
b2:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h1 + x
	h2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h2 + x
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h3 + x
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h4 - x
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c0 - x
	if x != c0 {
		goto C
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h5
C:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h6 != 0 {
		goto aM
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c1 = 0
	aT = c1
	c2 = h7
	Y = c1
	goto bV
bW:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cS + cT
	hR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(cS+hR))) = uint8(hS)
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cU + cT
	hT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(cU+hT))) = uint8(hU)
	cV = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = uint16(cV)
	cX = cV
	goto bY
bZ:
	x = cY
	goto b0
b1:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, hZ, h0, x)
	goto b2
aU:
	ik = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	if ik == 0 {
		goto D
	}
	if uint32(al) <= uint32(Z) {
		goto D
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+48))
	im = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = e - 1
	in = Fn1793(m, il, Z+im, al-Z)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = in
D:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if c8 == 16 {
		goto b3
	}
	if c8 < 8 {
		goto b4
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dd + 1
	is = *(*int32)(unsafe.Add(a, uint32(k)+8))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(dd+is))) = uint8(it)
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = uint16(iu)
	iv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	de = iv - 8
b5:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9]))) = de
b4:
	df = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(df) < uint32(dg) {
		goto b6
	}
	y = dg
b7:
	if y == 0 {
		goto E
	}
	if y != 0 {
		goto b8
	}
b9:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iy + y
	iz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iz + y
	iA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iA + y
	iB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iB - y
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dh - y
	if y != dh {
		goto E
	}
	iC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iC
E:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iD != 0 {
		goto aL
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	di = 0
	aU = di
	dj = iE
	aa = di
	goto aV
b3:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	da = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c9 + da
	io = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(c9+io))) = uint8(ip)
	db = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = db + da
	iq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(db+iq))) = uint8(ir)
	dc = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = uint16(dc)
	de = dc
	goto b5
b6:
	y = df
	goto b7
b8:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, iw, ix, y)
	goto b9
aN:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(iO) < uint32(do+2) {
		goto ca
	}
	aV = do
cb:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + ds
	iX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*uint8)(unsafe.Add(a, uint32(iX+aV))) = uint8(iY)
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt + ds
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i1 = int32(uint32(i0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iZ+dt))) = uint8(i1)
	aW = 0
	m.StepsLeft = e - 1
	i2 = Fn1793(m, aW, aW, aW)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i2
	goto aO
ca:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = e - 1
	Fn1829(m, F)
	a = m.M
	e = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(dp) < uint32(dq) {
		goto cc
	}
	z = dq
cd:
	if z == 0 {
		goto F
	}
	if z != 0 {
		goto ce
	}
cf:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iR + z
	iS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = iS + z
	iT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iT + z
	iU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iU - z
	dr = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dr - z
	if dr != z {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = iV
F:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iW != 0 {
		goto aK
	}
	aV = 0
	goto cb
cc:
	z = dp
	goto cd
ce:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	base.MemoryCopy(m, iP, iQ, z)
	goto cf
aP:
	A = du
	goto aQ
aR:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	base.MemoryCopy(m, i3, i4, A)
	goto aS
aJ:
	m.StepsLeft = e
	return 0
T:
	if ao == 0 {
		goto cg
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)+136))
	switch jh - 2 {
	case 0:
		goto ch
	case 1:
		goto ci
	default:
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ao*12)+uint32(_consts[12])))
	ap = jk
	goto U
cg:
	m.StepsLeft = e - 1
	jg = Fn1807(m, d, p)
	a = m.M
	e = m.StepsLeft
	K = jg
	goto d
ci:
	m.StepsLeft = e - 1
	jj = Fn1809(m, d, p)
	a = m.M
	e = m.StepsLeft
	K = jj
	goto d
ch:
	m.StepsLeft = e - 1
	ji = Fn1808(m, d, p)
	a = m.M
	e = m.StepsLeft
	K = ji
	goto d
V:
	m.StepsLeft = e - 1
	jm = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	e = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto ab
	}
	dA = jm
	goto W
X:
	if K&-2 == 2 {
		goto cj
	}
ck:
	if K&-3 == 0 {
		goto cl
	}
	jq = base.B2i32(K != 1)
	if K != 1 {
		l = n
		av = p
		f = d
		aw = jq
		goto e
	}
	switch p - 1 {
	case 0:
		goto cm
	default:
	case 4:
		goto c
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if 14 <= at {
		goto cn
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	dW = int32(int64(jJ) | int64(as<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dW)
	a5 = dW
	a6 = at + 3
co:
	if 9 <= a6 {
		goto cp
	}
	if a6 <= 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d0 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(d0+jN))) = uint8(a5)
G:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = a7
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(a7)
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d1 + au
	jO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(d1+jO))) = uint8(as)
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d2 + au
	jP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(d2+jP))) = uint8(a7)
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d3 + au
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jR = 65535
	*(*uint8)(unsafe.Add(a, uint32(d3+jQ))) = uint8(jR)
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4 + au
	jS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jT = 255
	*(*uint8)(unsafe.Add(a, uint32(d4+jS))) = uint8(jT)
	jU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jU + as
	if p != 3 {
		goto c
	}
	jV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	a8 = jV<<1 - 2
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jW = 0
	*(*uint16)(unsafe.Add(a, uint32(a8+d5))) = uint16(jW)
	if a8 != 0 {
		goto cq
	}
cr:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if jX != 0 {
		goto c
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = a9
c:
	H = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = e - 1
	Fn1829(m, H)
	a = m.M
	e = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(d6) < uint32(d7) {
		goto cs
	}
	B = d7
ct:
	if B == 0 {
		goto H
	}
	if B != 0 {
		goto cu
	}
cv:
	j0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j0 + B
	j1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j1 + B
	j2 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j2 + B
	j3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j3 - B
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = d8 - B
	if d8 != B {
		goto H
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j4
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d9 != 0 {
		l = n
		av = p
		f = d
		aw = d9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -1
	m.StepsLeft = e
	return 0
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 666
	goto ck
cl:
	jp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if jp != 0 {
		q = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -1
	m.StepsLeft = e
	return 0
cm:
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	a2 = int32(int64(jr) | int64(int32(2)<<(uint(a1)%32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(a2)
	if 14 <= a1 {
		goto cw
	}
	a3 = a2
	aq = a1 + 3
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = aq
	if 10 <= aq {
		goto cy
	}
	a4 = a3
	ar = aq + 7
cz:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = ar
	if ar == 16 {
		goto cA
	}
	if ar < 8 {
		goto cB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO + 1
	jC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dO+jC))) = uint8(a4)
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(jD)
	jE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	dP = jE - 8
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = dP
cB:
	goto c
cw:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB + dC
	js = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dB+js))) = uint8(a2)
	dD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dD + dC
	jt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(dD+jt))) = uint8(ju)
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	dF = int32(base.Ui32(int32(2)) >> (uint(16-dE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dF)
	a3 = dF
	aq = dE - 13
	goto cx
cy:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dG + dH
	jv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dG+jv))) = uint8(a3)
	dI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dI + dH
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(dI+jw))) = uint8(jx)
	dJ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dJ)
	jy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	a4 = dJ
	ar = jy - 9
	goto cz
cA:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dK + dL
	jz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dK+jz))) = uint8(a4)
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dM + dL
	jA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(dM+jA))) = uint8(jB)
	dN = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dN)
	dP = dN
	goto cC
cn:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	dQ = int32(int64(jF) | int64(as<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dR + dS
	jG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dR+jG))) = uint8(dQ)
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dT + dS
	jH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(dT+jH))) = uint8(jI)
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	dV = int32(base.Ui32(int32(0)) >> (uint(16-dU) % 32))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = uint16(dV)
	a5 = dV
	a6 = dU - 13
	goto co
cp:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dX + dY
	jK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dX+jK))) = uint8(a5)
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dZ + dY
	jL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(dZ+jL))) = uint8(jM)
	goto G
cq:
	base.MemoryFill(m, d5, int32(0), a8)
	goto cr
cs:
	B = d6
	goto ct
cu:
	jY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, jY, jZ, B)
	goto cv
Y:
	if av != 4 {
		goto cD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ea <= 0 {
		q = 1
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ea == 2 {
		goto cE
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ej + bb
	km = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kn = int32(uint32(ba) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(km+ej))) = uint8(kn)
	ek = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ek + bb
	ko = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kp = int32(uint32(ba) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ko+ek))) = uint8(kp)
	el = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = el + bb
	kq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	em = *(*int32)(unsafe.Add(a, uint32(l)+48))
	kr = int32(uint32(em) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(el+kq))) = uint8(kr)
	en = em
cF:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eo + 1
	ks = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(ks+eo))) = uint8(en)
	I = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = e - 1
	Fn1829(m, I)
	a = m.M
	e = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(I)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(ep) < uint32(eq) {
		goto cG
	}
	C = eq
cH:
	if C == 0 {
		goto I
	}
	if C != 0 {
		goto cI
	}
cJ:
	kv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = kv + C
	kw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = kw + C
	kx = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = kx + C
	ky = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ky - C
	er = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = er - C
	if er != C {
		goto I
	}
	kz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = kz
I:
	es = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 0 < es {
		goto cK
	}
cL:
	kA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	et = base.B2i32(kA == 0)
	goto Z
cD:
	m.StepsLeft = e
	return 0
cE:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eb + O
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*uint8)(unsafe.Add(a, uint32(j6+eb))) = uint8(ba)
	ec = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ec + O
	j7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	ed = 8
	j9 = int32(uint32(j8) >> (uint(ed) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ec+j7))) = uint8(j9)
	ee = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ee + O
	ka = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	*(*uint8)(unsafe.Add(a, uint32(ee+ka))) = uint8(kb)
	ef = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ef + O
	kc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+51)))
	*(*uint8)(unsafe.Add(a, uint32(ef+kc))) = uint8(kd)
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eg + O
	ke = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*uint8)(unsafe.Add(a, uint32(eg+ke))) = uint8(kf)
	eh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eh + O
	kg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ki = int32(uint32(kh) >> (uint(ed) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eh+kg))) = uint8(ki)
	ei = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ei + O
	kj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+10)))
	*(*uint8)(unsafe.Add(a, uint32(ei+kj))) = uint8(kk)
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+11)))
	en = kl
	goto cF
cG:
	C = ep
	goto cH
cI:
	kt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, kt, ku, C)
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0 - es
	goto cL
aa:
	m.StepsLeft = e
	return q
}
func Fn2517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aU, aV, aW, aX, aY, s, aZ, a0, a1, a2, a3, c, ag, ah, ai int32
	var E, a4, a5, a6, a7, a8, a9, ba, f, t, aj, ak, bb, bc, F, d int32
	var bd, al, be, bf, G, bg, bh, am, u, v, bi, an, bj, bk, ao, bl int32
	var H, bm, bn, T, bo, U, ap, bp, aq, bq, w, V, n, br, bs, ar int32
	var as, at, e, W, au, bt, bu, x, bv, bw, bx, y, by, q, bz, bA int32
	var bB, I, bC, av, bD, bE, bF, X, bG, aw, z, r, bH, ax, bI, bJ int32
	var bK, Y, ay, bL, o, J, g, bM, K, bN, L, az, aA, aB, A, N int32
	var aC, bO, bP, O, bQ, bR, bS, bT, bU, bV, aD, bW, bX, P, Q, bY int32
	var bZ, b0, b1, b2, b3, b4, aE, b5, b6, aF, b7, b8, aG, b9, ca, cb int32
	var cc, cd, ce, cf, aH, cg, ch, ci, Z, cj, aa, ck, aI, ab, R, aJ int32
	var aK, aL, aM, cl, cm, aN, ac, B, ad, cn, co, ae, cp, aO, cq, cr int32
	var aP, cs, aQ, aR, ct, af, aS, p, cu, aT, S, cv, h, i, j, k int32
	var l, cw, cx, cy, cz, cA, cB, C, cC, cD, cE int32
	D = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	c = l0
	ag = l1
	ah = D
	ai = D
	E = D
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	f = D
j:
	t = ag
	aj = ah
	ak = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto l
	}
	F = aj
	d = ak
m:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(f == al) != 0 {
		goto n
	}
	G = t
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	u = G
	v = F
q:
	bi = m.G1
	if v != 0 {
		goto r
	}
	an = 1
s:
	if an == 0 {
		T = u
		goto e
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	H = u
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	T = H
e:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	ap = T
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	w = ap
	V = v
	n = E
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	at = d
B:
	e = w
	W = V
	au = at
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt == 0 {
		goto D
	}
	x = au
E:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	y = W
G:
	by = m.G1
	if by == 0 {
		goto H
	}
	q = x
I:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	I = y
K:
	bC = m.G1
	if I != 0 {
		goto L
	}
	av = 1
M:
	if av == 0 {
		S = q
		goto c
	}
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	X = I
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	z = X
	r = q
Q:
	bH = m.G1
	if z != 0 {
		goto R
	}
	ax = 1
S:
	if ax != 0 {
		goto T
	}
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	ay = e
W:
	bL = m.G1
	if bL == 0 {
		p = r
		goto b
	}
	o = ay
	J = z
	g = r
X:
	bM = m.G1
	if bM != 0 {
		goto Y
	}
	K = base.B2i32(o == 0)
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	az = o
	aA = J
	aB = K
ab:
	A = az
	N = aA
	aC = aB
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	O = aC
ae:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	aa = O
ag:
	ck = m.G1
	if ck == 0 {
		goto ah
	}
	aK = A
	aL = N
	aM = aa
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
	aN = aL
ak:
	ac = aK
	B = aN
	ad = aM
f:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	ae = ac
am:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aP = c
ao:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	aQ = B
	aR = g
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	aS = aR
as:
	p = aS
b:
	cu = m.G1
	if cu != 0 {
		goto at
	}
	aT = 0
au:
	S = aT
c:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aZ
	ag = a3
	ah = a1
	ai = a0
	E = a2
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = l
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto j
l:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = bc
	d = t
	goto m
n:
	m.StepsLeft = b - 1
	be = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = t
		i = F
		j = d
		k = E
		l = 0
		goto a
	}
	G = be
	goto o
p:
	if G != 0 {
		goto aw
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bh&129 != 0 {
		p = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = am
	v = base.B2i32(am == 0)
	goto q
aw:
	m.StepsLeft = b
	return G & 2
r:
	an = bi
	goto s
t:
	m.StepsLeft = b - 1
	bk = Fn2517(m, c, u)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bl = m.G1
	if bl == ao {
		h = u
		i = v
		j = d
		k = E
		l = ao
		goto a
	}
	H = bk
	goto u
v:
	bn = base.B2i32(H == 0)
	if H == 0 {
		T = bn
		goto e
	}
	m.StepsLeft = b
	return 2
w:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U != 0 {
		t = U
		aj = v
		ak = d
		goto k
	}
	ap = U
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = bq
	V = aq
	n = base.B2i32(aq&4096 == 0)
	goto z
A:
	if n != 0 {
		o = w
		J = V
		g = d
		goto X
	}
	bs = base.B2i32(w == 0)
	if w == 0 {
		p = bs
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = base.B2i32(ar == 0)
	if ar == 0 {
		p = as
		goto b
	}
	at = as
	goto B
D:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = bu
	goto E
F:
	m.StepsLeft = b - 1
	bw = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = e
		i = W
		j = x
		k = n
		l = 2
		goto a
	}
	y = bw
	goto G
H:
	if y != 0 {
		aQ = y
		aR = x
		goto aq
	}
	q = 2
	goto I
J:
	m.StepsLeft = b - 1
	bA = Fn2925(m, c, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = e
		i = y
		j = q
		k = n
		l = 3
		goto a
	}
	I = bA
	goto K
L:
	av = bC
	goto M
N:
	m.StepsLeft = b - 1
	bE = Fn2926(m, c, e)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		h = e
		i = I
		j = q
		k = n
		l = 4
		goto a
	}
	X = bE
	goto O
P:
	if X != 0 {
		S = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = base.B2i32(aw == 0)
	r = aw
	goto Q
R:
	ax = bH
	goto S
T:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto ax
	}
ay:
	goto U
ax:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		h = e
		i = z
		j = r
		k = n
		l = 5
		goto a
	}
	goto ay
V:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if Y != 0 {
		e = Y
		W = z
		au = r
		goto C
	}
	ay = Y
	goto W
Y:
	K = n
	goto Z
aa:
	if K != 0 {
		ac = o
		B = J
		ad = K
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L <= 0 {
		ac = o
		B = J
		ad = L
		goto f
	}
	az = o + 8
	aA = L + 1
	aB = L
	goto ab
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	O = bP
	goto ae
af:
	bR = m.G1
	if bR == 2 {
		goto az
	}
	P = c
	Q = O
aA:
	bY = m.G1
	if bY == 2 {
		goto aB
	}
	aE = 0
aC:
	b5 = m.G1
	if b5|Q == 0 {
		goto aD
	}
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(aE == aF) != 0 {
		goto aE
	}
	aG = P
aF:
	b9 = m.G1
	if b9 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		h = A
		i = N
		j = g
		k = O
		l = 6
		goto a
	}
	aa = Z
	goto ag
az:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	P = bW
	Q = bX
	goto aA
aH:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = P
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = Q
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	Z = 0
	goto d
aB:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aE = b4
	goto aC
aD:
	Z = 0
	goto d
aE:
	m.StepsLeft = b - 1
	b7 = Fn2517(m, P, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aH
	}
	aG = b7
	goto aF
aG:
	Z = aG
	goto d
ah:
	if aa != 0 {
		goto aI
	}
	aI = A + 16
	ab = 1
	R = N - ab
	aJ = base.B2i32(ab < R)
	if ab < R {
		A = aI
		N = R
		aC = aJ
		goto ac
	}
	aK = aI
	aL = R
	aM = aJ
	goto ai
aI:
	m.StepsLeft = b
	return 2
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = cm
	goto ak
al:
	if B&16777216 == 0 {
		p = g
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ae = co
	goto am
an:
	aO = 1
	m.StepsLeft = b - 1
	cq = Fn2927(m, c, ae, aO)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aO {
		h = ae
		i = B
		j = g
		k = ad
		l = 7
		goto a
	}
	aP = cq
	goto ao
ap:
	if aP == 0 {
		p = g
		goto b
	}
	m.StepsLeft = b
	return 2
ar:
	af = 2
	if aQ&af != 0 {
		S = af
		goto c
	}
	aS = af
	goto as
at:
	aT = p
	goto au
av:
	m.StepsLeft = b
	return S
}
func Fn2531(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn2517(m, c, d)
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
func Fn2650(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2925(m *base.Module, l0 int32, l1 int32) int32 {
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
	cd = Fn2517(m, I, J)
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
	cu = Fn2517(m, d, t)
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
	cT = Fn2517(m, S, T)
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
	da = Fn2517(m, d, v)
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
	dE = Fn2517(m, ar, aa)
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
	dX = Fn2517(m, d, z)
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
	if ac == 1485 {
		ad = f
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto a4
	}
	if ac != 1486 {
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
	if ac == 1486 {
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
	d3 = Fn2927(m, d, aB, 0)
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
func Fn2926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, j, x, K int32
	var L, N, O, aB, aC, aD, aE, aF, aG, aH, y, aI, P, z, k, aJ int32
	var A, aK, Q, R, S, B, T, c, g, U, aL, V, C, h, i, aM int32
	var aN, aO, l, aP, W, aQ, aR, D, aS, aT, X, E, aU, F, aV, n int32
	var aW, o, Y, Z, aa, ab, p, q, ac, aX, aY, r, aZ, a0, a1, a2 int32
	var a3, a4, ad, a5, a6, s, t, a7, a8, a9, ba, bb, bc, bd, ae, be int32
	var bf, af, bg, bh, ag, bi, bj, bk, bl, bm, bn, bo, ah, bp, bq, br int32
	var G, ai, bs, H, bt, I, u, aj, ak, al, v, w, bu, J, bv, bw int32
	var am, an, ao, ap, bx, by, bz, bA, bB, bC, e, bD, bE, bF int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	j = l0
	x = l1
	K = f
	L = f
	N = f
	O = f
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	y = f
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	z = x
	k = K
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	Q = z
	R = L
	S = O
l:
	B = Q
	T = k
	c = R
	g = N
	U = S
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto n
	}
	C = B
	h = T
	i = U
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	l = C
q:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(y == W) != 0 {
		goto r
	}
	D = l
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	X = D
u:
	E = X
v:
	aU = m.G1
	if aU != 0 {
		goto w
	}
	F = base.B2i32(E&8 == 0)
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	Z = F
	aa = h
	ab = g
z:
	p = Z
	q = aa
	ac = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto B
	}
	r = ac
C:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto D
	}
	H = r
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	ak = q
	al = H
G:
	v = ak
	w = al
a:
	bu = m.G1
	if bu == 0 {
		goto H
	}
b:
	bw = m.G1
	if bw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = av
	x = aA
	K = aw
	L = ax
	N = ay
	O = az
	goto f
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ap
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = aH
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(x)+24))
	z = base.B2i32(P == 0)
	k = P
	goto j
k:
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = base.B2i32(A <= 0)
	if A <= 0 {
		goto b
	}
	Q = A
	R = k + 8
	S = aK
	goto l
n:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	C = V
	h = base.B2i32(V&4 == 0)
	i = B
	goto o
p:
	if h != 0 {
		E = C
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn2928(m, j, l)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		am = l
		an = h
		ao = g
		ap = 0
		goto d
	}
	D = aQ
	goto s
t:
	if D == 0 {
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
		X = aT
		goto u
	}
	m.StepsLeft = b
	return 2
w:
	F = E
	goto x
y:
	if F != 0 {
		v = h
		w = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = base.B2i32(n == 0)
	if n == 0 {
		v = aW
		w = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = base.B2i32(o <= 0)
	if o <= 0 {
		v = o
		w = Y
		goto a
	}
	Z = n + 8
	aa = o + 1
	ab = Y
	goto z
B:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aY
	goto C
D:
	a0 = m.G1
	if a0 == 2 {
		goto J
	}
	s = j
	t = r
K:
	a7 = m.G1
	if a7 == 2 {
		goto L
	}
	ae = 0
M:
	be = m.G1
	if be|t == 0 {
		goto N
	}
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(ae == af) != 0 {
		goto O
	}
	ag = s
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bs = m.G1
	if bs == ai {
		am = p
		an = q
		ao = r
		ap = ai
		goto d
	}
	H = G
	goto E
J:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	s = a5
	t = a6
	goto K
R:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	G = 0
	goto c
L:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = bd
	goto M
N:
	G = 0
	goto c
O:
	m.StepsLeft = b - 1
	bg = Fn2517(m, s, t)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto R
	}
	ag = bg
	goto P
Q:
	G = ag
	goto c
F:
	if H != 0 {
		goto S
	}
	I = 1
	u = q - I
	aj = base.B2i32(I < u)
	if I < u {
		p = p + 16
		q = u
		ac = aj
		goto A
	}
	ak = u
	al = aj
	goto G
S:
	m.StepsLeft = b
	return 2
H:
	J = 1
	bv = base.B2i32(J < i)
	if J < i {
		B = i - J
		T = v
		c = c + 48
		g = w
		U = bv
		goto m
	}
	goto b
I:
	m.StepsLeft = b
	return 0
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bM = Fn2517(m, B, C)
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
	cl = Fn2517(m, J, K)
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
	cC = Fn2517(m, d, p)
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
	cJ = Fn2517(m, d, q)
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
	cQ = Fn2517(m, d, r)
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
func Fn2928(m *base.Module, l0 int32, l1 int32) int32 {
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
	bv = Fn2925(m, c, f)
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
	bF = Fn2928(m, c, E)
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
	ca = Fn2517(m, ab, J)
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
func Fn2929(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = Fn2517(m, j, h)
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
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o0, o1, o2, o3, o4, c, o5, o6, o7, o8, o9, pa, pb, pc, pd int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, cl, eP int32
	var jH, bK, eQ, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, pI, pJ, pK, pL, pM, pN, pO, kg, pP, pQ, hI int32
	var pR, pS, cm, hJ, hK, pT, pU, hL, hM, eR, pV, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, n, B, G, H, ku, I, J, kv int32
	var hN, f, eS, hO, eT, aG, eU, au, W, eV, X, Y, o, hP, av, Z int32
	var aw, aa, ab, K, ax, ac, L, N, C, ad, ae, af, ag, ah, O, ai int32
	var pW, hQ, hR, pX, kw, pY, kx, da, ky, hS, pZ, p0, p1, kz, p2, p3 int32
	var hT, eW, hU, i, y, p4, kA, hV, eX, ay, az, hW, p, p5, eY, p6 int32
	var bL, eZ, p7, P, hX, kB, kC, kD, p8, e0, kE, kF, kG, kH, hY, p9 int32
	var kI, hZ, kJ, kK, qa, e1, kL, qb, kM, aA, e2, h0, z, qc, kN, qd int32
	var qe, db, qf, qg, kO, cn, co, kP, e3, qh, kQ, kR, h1, h2, kS, kT int32
	var kU, kV, kW, kX, e4, D, cp, dc, qi, qj, kY, qk, e5, ql, kZ, qm int32
	var qn, e6, e7, qo, qp, h3, h4, k0, qq, k1, h5, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, bM, la, dd, aN, bN, qr, de, qs, lb, qt, qu, qv, bO int32
	var e8, qw, qx, qy, e9, qz, qA, qB, qC, lc, df, aj, qD, h6, qE, qF int32
	var qG, qH, qI, fa, qJ, qK, qL, qM, dg, bP, ld, h7, qN, qO, qP, qQ int32
	var qR, qS, qT, fb, qU, qV, fc, qW, dh, qX, fd, le, lf, qY, h8, lg int32
	var h9, di, fe, qZ, lh, q0, q1, dj, q2, dk, li, lj, q3, dl, q4, ff int32
	var lk, ll, q5, ia, lm, ib, fg, ic, q6, q7, ln, q8, fh, q9, lo, bQ int32
	var cq, bR, ra, rb, rc, lp, id, rd, ie, ig, ih, ii, re, rf, rg, rh int32
	var ri, rj, fi, rk, rl, rm, lq, rn, cr, ro, rp, rq, rr, fj, fk, cs int32
	var ct, fl, rs, dm, rt, ru, fm, lr, ij, ls, rv, lt, dn, do, dp, dq int32
	var dr, ds, rw, A, q, r, s, t, u, v, rx, lu, lv, ry, rz, lw int32
	var cu, lx, cv, cw, cx, cy, cz, rA, fn, rB, cA, rC, dt, ly, rD, cB int32
	var rE, lz, rF, fo, cC, cD, du, fp, dv, dw, rG, rH, rI, fq, rJ, lA int32
	var lB, ik, lC, lD, lE, lF, il, lG, rK, im, bS, rL, in, cE, rM, io int32
	var lH, fr, lI, rN, ip, iq, ir, is, it, iu, iv, rO, iw, lJ, lK, lL int32
	var ix, iy, iz, iA, iB, iC, iD, iE, rP, fs, lM, lN, lO, lP, lQ, dx int32
	var bT, ft, fu, lR, fv, cF, lS, fw, dy, fx, ak, g, Q, lT, dz, aO int32
	var lU, iF, fy, fz, bU, bV, fA, bW, iG, aH, dA, cG, bX, fB, dB, fC int32
	var R, fD, dC, dD, dE, fE, fF, rQ, lV, iH, dF, cH, rR, rS, iI, fG int32
	var iJ, lW, fH, lX, lY, lZ, l7, iK, l8, l9, fI, rT, ma, mb, dG, dH int32
	var dI, dJ, rU, iL, dK, mc, fJ, md, bY, rV, rW, fK, me, mf, mg, mh int32
	var mi, mj, rX, mk, rY, ml, dL, dM, dN, dO, dP, dQ, fL, iM, iN, iO int32
	var iP, cI, aB, al, rZ, mm, iQ, iR, fM, cJ, iS, aI, r0, fN, r1, fO int32
	var fP, fQ, r2, cK, iT, mn, mo, mp, r3, mq, r4, mr, ms, iU, mt, aP int32
	var iV, aC, cL, E, j, r5, r6, mu, mv, iW, mw, mx, r7, fR, fS, r8 int32
	var my, mz, fT, r9, dR, sa, iX, iY, iZ, i0, i1, fU, fV, dS, fW, sb int32
	var sc, sd, fX, se, mA, i2, i3, fY, mB, sf, aD, sg, sh, si, dT, fZ int32
	var sj, sk, sl, f0, sm, sn, so, mC, sp, sq, sr, dU, dV, f1, i4, i5 int32
	var mD, ss, mE, i6, f2, cM, bZ, st, su, sv, i7, i8, f3, mF, i9, ja int32
	var jb, mG, mH, f4, cN, cO, cP, cQ, mI, mJ, mK, sw, sx, sy, mL, sz int32
	var sA, mM, mN, mO, aJ, am, an, ao, S, ap, aq, sB, sC, mP, mQ, mR int32
	var mS, cR, b0, b1, b2, b3, b4, b5, b6, b7, sD, sE, mT, jc, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, sF, mU, gh, mV, mW, mX int32
	var mY, dW, dX, dY, dZ, gi, d0, d1, d2, d3, b8, d4, d5, d6, d7, d8 int32
	var cS, d9, ea, eb, ec, cT, ed, cU, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, sG, mZ, cV, gj, gk, gl, jd int32
	var gm, gn, gp, gq, ar, gr, ev, gs, gt, gu, gv, gw, gx, gy, gz, ew int32
	var gA, gB, gC, gD, gE, gF, ex, gG, gH, gI, gJ, gK, gL, ey, gM, gN int32
	var gO, gP, ez, sH, je, sI, m0, jf, gQ, aK, b9, sJ, jg, sK, m1, jh int32
	var aL, sL, m2, m3, sM, ji, cW, sN, jj, sO, jk, jl, sP, m4, jm, m5 int32
	var m6, gR, gS, gT, gU, sQ, jn, gV, gW, gX, sR, sS, sT, sU, sV, eA int32
	var eB, eC, sW, gY, gZ, g0, g1, sX, sY, m7, m8, m9, na, sZ, nb, nc int32
	var nd, ne, nf, ng, nh, ni, eD, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, g2, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, s0, jo, s1, nM, ca, cb, cX, s2, nN, jp, nO int32
	var s3, jq, g3, s4, nP, aQ, aR, s5, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var s6, s7, s8, s9, ta, tb, d, tc, td, te int32
	var as, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, nQ, nR, nS, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, jr, js, jt int64
	var ju, n7, n8, n9, oa, jv, cc, g4, k, l, g5, g6, at, g7, F, T int64
	var ob, oc, od, g8, U, oe, cd, aM, h, of, og, oh, oi, aE, bw, oj int64
	var g9, ce, cf, ok, w, x, ha, ol, cY, cg, cZ, c0, c1, tq, om, on int64
	var hb, bx, hc, hd, c2, eE, he, hf, hg, hh, hi, oo, V, op, oq, aF int64
	var tr, or, c3, os, ot, hj, ou, ch, ci, hk, hl, hm, eF, hn, eG, eH int64
	var c4, eI, eJ, eK, eL, c5, eM, ov, jw, ho, hp, hq, c6, hr, hs, ht int64
	var hu, hv, hw, ow, jx, hx, ox, hy, c7, cj, oy, oz, oA, oB, jy, eN int64
	var hz, jz, jA, oC, jB, hA, jC, oD, oE, c8, oF, jD, oG, oH, hB, hC int64
	var hD, oI, oJ, jE, oK, oL, oM, oN, oO, oP, hE, hF, oQ, oR, oS, oT int64
	var eO, hG, hH, oU, by, ck, c9, oV, oW, oX, oY, jF, oZ, jG, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	_ = sS
	e = 0
	as = 0
	o0 = m.G1
	if o0 == 2 {
		goto D
	}
	cl = l0
	eP = l1
	jH = l2
	bK = l3
	eQ = l4
	jI = l5
	jJ = l6
	jK = e
	jL = e
	jM = e
	jN = e
	nQ = as
	jO = e
	jP = e
	nR = as
	nS = as
	jQ = e
	jR = e
	jS = e
	jT = e
	jU = e
	jV = e
	nT = as
	nU = as
	jW = e
	jX = e
	nV = as
	jY = e
	jZ = e
	nW = as
	j0 = e
	j1 = e
	j2 = e
	j3 = e
	nX = as
	nY = as
	j4 = e
	j5 = e
	j6 = e
	nZ = as
	j7 = e
	j8 = e
	n0 = as
	j9 = e
	ka = e
	kb = e
	kc = e
	kd = e
	ke = e
	kf = e
E:
	pI = m.G1
	if pI == 2 {
		goto F
	}
	kg = e
G:
	pP = m.G1
	if pP == 0 {
		goto H
	}
	cm = jM
	hJ = jT
	hK = j6
I:
	pT = m.G1
	if pT == 0 {
		goto J
	}
	n6 = nQ
	jr = nR
	hM = hJ
	js = nU
	eR = jW
	jt = nZ
K:
	pV = m.G1
	if pV == 0 {
		goto L
	}
	kj = jO
	kk = hM
	n7 = nT
	n8 = nW
	kl = j3
	n9 = nX
	km = j7
	kn = j8
	oa = n0
	ko = ka
	kp = kb
	kq = kc
	kr = kd
	ks = ke
	kt = kf
M:
	n = cl
	B = eP
	G = jH
	H = bK
	ku = eQ
	I = jI
	J = jJ
	kv = jK
	hN = jL
	f = cm
	eS = jN
	jv = n6
	hO = kj
	eT = jP
	cc = jr
	g4 = nS
	aG = jQ
	eU = jR
	au = jS
	W = kk
	eV = jU
	X = jV
	k = n7
	l = js
	Y = kg
	o = eR
	hP = jX
	g5 = nV
	av = jY
	Z = jZ
	g6 = n8
	aw = j0
	aa = j1
	ab = j2
	K = kl
	at = n9
	g7 = nY
	ax = j4
	ac = j5
	L = hK
	F = jt
	N = km
	C = kn
	T = oa
	ad = j9
	ae = ko
	af = kp
	ag = kq
	ah = kr
	O = ks
	ai = kt
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = m.G1
	if pW == 0 {
		goto O
	}
	hQ = ku
	g8 = jv
	hR = hO
	U = g6
P:
	pX = m.G1
	if pX == 0 {
		goto Q
	}
	hT = hQ
	eW = kv
	hU = hN
	i = hR
	y = hP
R:
	p4 = m.G1
	if p4 == 0 {
		goto S
	}
	oe = g8
	cd = g7
T:
	kA = hT
	hV = eW
	eX = hU
	ay = eS
	aM = oe
	az = eT
	h = cc
	of = g4
	hW = eU
	p = eV
	og = g5
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = m.G1
	if p5 == 0 {
		goto V
	}
	eY = kA
	aE = of
	bw = og
W:
	p6 = m.G1
	if p6 == 0 {
		goto X
	}
	aA = eY
	e2 = hV
	h0 = eX
	z = hW
Y:
	qc = m.G1
	kN = 0
	if base.B2i32(qc == kN)|base.B2i32(Y == kN) != 0 {
		goto Z
	}
	db = e2
aa:
	qf = m.G1
	if qf == 0 {
		goto ab
	}
	kO = h0
ac:
	cn = db
	co = kO
	kP = ay
	e3 = az
	oj = aE
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qh = m.G1
	if qh == 0 {
		goto ae
	}
	e4 = cn
	D = co
	cp = kP
	dc = e3
	ce = oj
af:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
	e5 = e4
ah:
	ql = m.G1
	if e5 != 0 {
		goto ai
	}
	kZ = 1
aj:
	if kZ == 0 {
		cn = e5
		co = D
		kP = cp
		e3 = dc
		oj = ce
		goto ad
	}
	qm = m.G1
	if qm == 0 {
		goto ak
	}
	k6 = e5
	k7 = cp
	k8 = dc
	k9 = p
al:
	bM = k6
	la = D
	dd = k7
	aN = k8
	cf = ce
	bN = k9
am:
	qr = m.G1
	if qr != 0 {
		goto an
	}
	de = base.B2i32(aN&130 == 0)
ao:
	qs = m.G1
	if qs == 0 {
		goto ap
	}
	bO = aA
	e8 = de
aq:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(Y == 2) != 0 {
		goto ar
	}
	e9 = e8
as:
	qz = m.G1
	if qz == 0 {
		goto at
	}
	df = e9
	aj = dd
au:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(Y == 3) != 0 {
		goto av
	}
	cr = bO
aw:
	ro = m.G1
	if ro == 0 {
		goto ax
	}
	dn = cr
	do = bM
	dp = df
	dq = aj
	dr = z
	ds = bN
h:
	rw = m.G1
	if rw != 0 {
		goto ay
	}
	ok = h | bw
az:
	A = dn
	q = do
	r = dp
	s = dq
	t = aN
	w = ok
	x = cf
	u = dr
	v = ds
a:
	rx = m.G1
	if rx == 0 {
		goto aA
	}
	lv = A
	ol = aM
aB:
	ry = m.G1
	if ry == 0 {
		goto aC
	}
	lw = lv
aD:
	cu = lw
	lx = q
	cv = r
	cw = s
	cY = ol
	cx = t
	cg = w
	cZ = x
	cy = u
	cz = v
	c0 = bw
	c1 = cd
aE:
	rA = m.G1
	if rA == 0 {
		goto aF
	}
	fn = lx
aG:
	rB = m.G1
	if rB == 0 {
		goto aH
	}
	cA = fn
aI:
	rC = m.G1
	if rC == 0 {
		goto aJ
	}
	fo = cu
	cC = cA
	cD = cv
	du = aG
	fp = au
	dv = aw
	dw = ax
aK:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(Y == 4) != 0 {
		goto aL
	}
	fq = fo
aM:
	rJ = m.G1
	if rJ == 0 {
		goto aN
	}
	ik = fq
	lC = cC
	lD = cD
	lE = du
	lF = fp
	il = dv
	lG = dw
aO:
	rK = m.G1
	if rK == 0 {
		goto aP
	}
	ip = ik
	iq = lC
	ir = lD
	is = lE
	it = lF
	iu = il
	iv = lG
p:
	rO = m.G1
	if rO == 0 {
		goto aQ
	}
	lJ = it
	lK = iu
	lL = iv
aR:
	ix = ip
	iy = iq
	iz = ir
	iA = is
	iB = lJ
	iC = av
	iD = lK
	iE = lL
q:
	rP = m.G1
	if rP == 0 {
		goto aS
	}
	lM = cx
	om = cg
	on = c0
	lN = iC
	lO = ab
	lP = ac
	lQ = ad
aT:
	dx = n
	bT = B
	ft = G
	fu = H
	lR = ix
	fv = I
	cF = J
	lS = iy
	fw = iz
	dy = f
	fx = cw
	hb = cY
	ak = i
	g = lM
	bx = om
	hc = cZ
	Q = iA
	lT = cy
	dz = iB
	aO = W
	lU = cz
	iF = X
	hd = k
	c2 = l
	fy = Y
	fz = o
	bU = y
	eE = on
	bV = lN
	fA = Z
	he = U
	bW = iD
	iG = aa
	aH = lO
	dA = K
	hf = at
	hg = c1
	cG = iE
	bX = lP
	fB = L
	hh = F
	dB = N
	fC = C
	hi = T
	R = lQ
	fD = ae
	dC = af
	dD = ag
	dE = ah
	fE = O
	fF = ai
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = m.G1
	if rQ == 0 {
		goto aV
	}
	iH = lR
	dF = lT
	cH = lU
aW:
	rR = m.G1
	if rR == 0 {
		goto aX
	}
	fL = iH
	iM = lS
	iN = fw
	iO = fx
	iP = dF
	cI = dz
	aB = iF
	al = iG
aY:
	rZ = m.G1
	if rZ == 0 {
		goto aZ
	}
	oo = hb
a0:
	mm = fL
	iQ = iM
	iR = iN
	fM = iO
	V = oo
	op = hc
	cJ = iP
	iS = cH
	aI = fA
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = m.G1
	if r0 == 0 {
		goto a2
	}
	fN = mm
	aF = op
a3:
	r1 = m.G1
	if r1 == 0 {
		goto a4
	}
	aP = fN
	iV = iQ
	aC = iR
	cL = fM
	E = cJ
	j = iS
a5:
	r5 = m.G1
	if r5 == 0 {
		goto a6
	}
	fU = aP
	fV = iV
	dS = cL
	fW = aI
a7:
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(fy == 5) != 0 {
		goto a8
	}
	fX = fU
a9:
	se = m.G1
	if fX != 0 {
		goto ba
	}
	mA = 1
bb:
	if mA == 0 {
		aJ = fX
		am = fV
		an = aC
		ao = dS
		S = E
		ap = j
		aq = fW
		goto b
	}
	i2 = fX
	i3 = fV
	fY = dS
	mB = fW
bc:
	sf = m.G1
	if sf != 0 {
		goto bd
	}
	aD = base.B2i32(aB == -1)
be:
	sg = m.G1
	if sg == 0 {
		goto bf
	}
	dT = i2
	fZ = i3
bg:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(fy == 6) != 0 {
		goto bh
	}
	f0 = fZ
bi:
	sm = m.G1
	if sm == 0 {
		goto bj
	}
	i6 = dT
	f2 = f0
	cM = aC
	bZ = fY
r:
	st = m.G1
	if st == 0 {
		goto bk
	}
	aJ = i6
	am = f2
	an = cM
	ao = bZ
	S = E
	ap = j
	aq = aD
b:
	sB = m.G1
	if sB == 0 {
		goto bl
	}
	mR = aJ
	ou = V
	mS = S
bm:
	cR = mR
	b0 = am
	b1 = an
	b2 = ao
	ch = ou
	ci = aF
	b3 = mS
	b4 = ap
	b5 = aq
	b6 = aH
	b7 = R
e:
	sD = m.G1
	if sD == 0 {
		goto bn
	}
	jc = cR
	f5 = b0
	f6 = b1
	f7 = b2
	hk = ch
	hl = bx
	hm = ci
	f8 = b3
	f9 = cI
	ga = b4
	gb = aB
	gc = bV
	gd = b5
	ge = al
	gf = b6
	gg = b7
s:
	sF = m.G1
	if sF == 0 {
		goto bo
	}
	mW = jc
	mX = g
	mY = bX
bp:
	dW = dx
	dX = bT
	dY = ft
	dZ = fu
	gi = mW
	d0 = fv
	d1 = cF
	d2 = f5
	d3 = f6
	b8 = dy
	d4 = f7
	eF = hk
	d5 = ak
	d6 = mX
	hn = hl
	eG = hm
	d7 = Q
	d8 = f8
	cS = f9
	d9 = aO
	ea = ga
	eb = gb
	eH = hd
	c4 = c2
	ec = fy
	cT = fz
	ed = bU
	eI = eE
	cU = gc
	ee = gd
	eJ = he
	ef = bW
	eg = ge
	eh = gf
	ei = dA
	eK = hf
	eL = hg
	ej = cG
	ek = mY
	el = fB
	c5 = hh
	em = dB
	en = fC
	eM = hi
	eo = gg
	ep = fD
	eq = dC
	er = dD
	es = dE
	et = fE
	eu = fF
m:
	sG = m.G1
	if sG == 0 {
		goto bq
	}
	cV = dW
	gj = dX
	gk = dY
	gl = dZ
	jd = gi
	gm = d0
	gn = d1
	gp = d2
	gq = d3
	ar = b8
	gr = d4
	jw = eF
	ev = d5
	gs = d6
	ho = hn
	hp = eG
	gt = d7
	gu = d8
	gv = cS
	gw = d9
	gx = ea
	gy = eb
	hq = eH
	c6 = c4
	gz = ec
	ew = cT
	gA = ed
	hr = eI
	gB = cU
	gC = ee
	hs = eJ
	gD = ef
	gE = eg
	gF = eh
	ex = ei
	ht = eK
	hu = eL
	gG = ej
	gH = ek
	gI = el
	hv = c5
	gJ = em
	gK = en
	hw = eM
	gL = eo
	ey = ep
	gM = eq
	gN = er
	gO = es
	gP = et
	ez = eu
t:
	sH = m.G1
	if sH == 0 {
		goto br
	}
	je = jd
	jx = jw
	hx = ht
bs:
	sI = m.G1
	if sI == 0 {
		goto bt
	}
	ox = jx
	hy = hu
bu:
	m0 = je
	jf = gp
	gQ = gq
	aK = gr
	c7 = ox
	cj = ho
	oy = hp
	b9 = gu
	oz = hr
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sJ = m.G1
	if sJ == 0 {
		goto bw
	}
	jg = m0
	jy = oy
	eN = oz
bx:
	sK = m.G1
	if sK == 0 {
		goto by
	}
	jh = jg
	aL = jf
	hz = jy
bz:
	sL = m.G1
	if sL == 0 {
		goto bA
	}
	jn = jh
	gV = gQ
	gW = aK
	jC = hz
	gX = b9
bB:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(gz == 7) != 0 {
		goto bC
	}
bD:
	sU = m.G1
	if sU == 0 {
		goto bE
	}
	oE = jC
bF:
	eA = gV
	eB = gW
	c8 = oE
	eC = gX
i:
	sW = m.G1
	if sW == 0 {
		goto bG
	}
	oG = cj
	oH = c8
bH:
	gY = aL
	gZ = eA
	g0 = eB
	hB = oG
	hC = oH
	g1 = eC
u:
	sX = m.G1
	if sX == 0 {
		goto bI
	}
	oI = c7
bJ:
	m7 = gY
	m8 = gZ
	m9 = g0
	oJ = oI
	jE = hB
	oK = hC
	na = g1
	oL = eN
	oM = hy
bK:
	sZ = m.G1
	if sZ == 0 {
		goto bL
	}
bM:
	nb = cV
	nc = gj
	nd = gk
	ne = gl
	nf = gm
	ng = gn
	nh = m7
	ni = m8
	eD = ar
	nj = m9
	oN = oJ
	nk = ev
	nl = gs
	oO = jE
	oP = oK
	nm = gt
	nn = na
	no = gv
	np = gw
	nq = gx
	nr = gy
	hE = hq
	hF = c6
	ns = gz
	g2 = ew
	nt = gA
	oQ = oL
	nu = gB
	nv = gC
	oR = hs
	nw = gD
	nx = gE
	ny = gF
	nz = ex
	oS = hx
	oT = oM
	nA = gG
	nB = gH
	nC = gI
	eO = hv
	nD = gJ
	nE = gK
	hG = hw
	nF = gL
	nG = ey
	nH = gM
	nI = gN
	nJ = gO
	nK = gP
	nL = ez
bN:
	s0 = m.G1
	if s0 == 0 {
		goto bO
	}
	nM = nh
	oU = oO
bP:
	ca = nM
	cb = eD
	by = oU
	ck = hF
	cX = g2
	c9 = eO
f:
	s2 = m.G1
	if base.B2i32(s2 == 0)&base.B2i32(by != c9) != 0 {
		jq = ca
		g3 = cb
		oX = by
		oY = ck
		goto bQ
	}
	nN = ca
	jp = cb
	oV = by
	oW = ck
	nO = cX
bR:
	s3 = m.G1
	if s3 == 0 {
		goto bS
	}
	jq = nN
	g3 = jp
	oX = oV
	oY = oW
bQ:
	s4 = m.G1
	if s4 == 0 {
		goto bT
	}
	nP = jq
bU:
	aQ = nP
	aR = g3
d:
	s5 = m.G1
	if s5 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 244
	o4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(o4)))
	o5 = *(*int32)(unsafe.Add(a, uint32(c)))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	pd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pe = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tf = *(*int64)(unsafe.Add(a, uint32(c)+44))
	pf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	tg = *(*int64)(unsafe.Add(a, uint32(c)+56))
	pg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	th = *(*int64)(unsafe.Add(a, uint32(c)+68))
	ph = *(*int32)(unsafe.Add(a, uint32(c)+76))
	pi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	pk = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	pm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+100))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+108))
	pn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	po = *(*int32)(unsafe.Add(a, uint32(c)+120))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+124))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+132))
	pq = *(*int32)(unsafe.Add(a, uint32(c)+136))
	tl = *(*int64)(unsafe.Add(a, uint32(c)+140))
	pr = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ps = *(*int32)(unsafe.Add(a, uint32(c)+152))
	pt = *(*int32)(unsafe.Add(a, uint32(c)+156))
	pu = *(*int32)(unsafe.Add(a, uint32(c)+160))
	tm = *(*int64)(unsafe.Add(a, uint32(c)+164))
	tn = *(*int64)(unsafe.Add(a, uint32(c)+172))
	pv = *(*int32)(unsafe.Add(a, uint32(c)+180))
	pw = *(*int32)(unsafe.Add(a, uint32(c)+184))
	px = *(*int32)(unsafe.Add(a, uint32(c)+188))
	to = *(*int64)(unsafe.Add(a, uint32(c)+192))
	py = *(*int32)(unsafe.Add(a, uint32(c)+200))
	pz = *(*int32)(unsafe.Add(a, uint32(c)+204))
	tp = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+220))
	pC = *(*int32)(unsafe.Add(a, uint32(c)+224))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+228))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+232))
	pF = *(*int32)(unsafe.Add(a, uint32(c)+236))
	pG = *(*int32)(unsafe.Add(a, uint32(c)+240))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = o5
	eP = pH
	jH = o6
	bK = o7
	eQ = o8
	jI = o9
	jJ = pa
	jK = pb
	jL = pc
	jM = pd
	jN = pe
	nQ = tf
	jO = pf
	jP = pg
	nR = tg
	nS = th
	jQ = ph
	jR = pi
	jS = pj
	jT = pk
	jU = pl
	jV = pm
	nT = ti
	nU = tj
	jW = pn
	jX = po
	nV = tk
	jY = pp
	jZ = pq
	nW = tl
	j0 = pr
	j1 = pt
	j2 = ps
	j3 = pu
	nX = tm
	nY = tn
	j4 = pv
	j5 = pw
	j6 = px
	nZ = to
	j7 = py
	j8 = pz
	n0 = tp
	j9 = pA
	ka = pB
	kb = pC
	kc = pD
	kd = pE
	ke = pF
	kf = pG
	goto E
c:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = bv
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a3
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ba
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = bC
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = be
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = bG
	*(*int64)(unsafe.Add(a, uint32(d)+172)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = bn
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = bu
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 244
	m.StepsLeft = b
	return 0
F:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	kg = pO
	goto G
H:
	pQ = m.G0
	hI = pQ - 112
	m.G0 = hI
	pR = *(*int32)(unsafe.Add(a, uint32(cl)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int64)(unsafe.Add(a, uint32(hI)+8)) = 0
	cm = hI
	hJ = base.B2i32(eQ == 0)
	hK = pS
	goto I
J:
	if hJ != 0 {
		goto bW
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+120)))
	if pU&64 != 0 {
		aQ = 0
		aR = cm
		goto d
	}
bW:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if !(63 < uint32(hL)) {
		n1 = *(*int64)(unsafe.Add(a, uint32(cm)+8))
		n2 = -1
		n3 = base.I64_extend_i32_u(hL)
		n4 = n2 << (uint(n3) % 64)
		n5 = n4 ^ n2
		n6 = n4
		jr = n1
		hM = base.B2i32(uint64(n1) < uint64(n5))
		js = n3
		eR = hL
		jt = n5
		goto K
	}
	aQ = 0
	aR = cm
	goto d
L:
	if hM == 0 {
		goto bX
	}
	if bK&2051 != 0 {
		goto bY
	}
	kh = 386
bZ:
	ju = 0
	ki = 0
	kj = ki
	kk = base.B2i32(eR == ki)
	n7 = ju
	n8 = ju
	kl = eP + 8
	n9 = ju
	km = kh
	kn = cl + 80
	oa = base.I64_extend_i32_u(eQ)
	ko = cl + 496
	kp = bK & 64
	kq = bK & 128
	kr = bK & 192
	ks = bK & 2048
	kt = cl + 508
	goto M
bX:
	ca = 0
	cb = cm
	by = jr
	ck = js
	cX = eR
	c9 = jt
	goto f
bY:
	kh = 387
	goto bZ
O:
	if k != 0 {
		goto b0
	}
	oc = jv
	od = g6
b1:
	hQ = base.B2i32(uint64(T) <= uint64(k))
	g8 = oc
	hR = I
	U = od
	goto P
b0:
	ob = *(*int64)(unsafe.Add(a, uint32(hO)+8))
	oc = ob
	od = g6 | ob
	goto b1
Q:
	if hQ == 0 {
		goto b2
	}
	da = hR
b3:
	ky = *(*int32)(unsafe.Add(a, uint32(da)+40))
	if ky&1024 != 0 {
		goto b4
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+16)))
	kz = p1 * 48
	p2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(kz+p2)+24))
	hT = ky
	eW = base.B2i32(o == 0)
	hU = kz
	i = da
	y = p3
	goto R
b2:
	kw = base.I32_wrap_i64(k) << 2
	pY = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+pY)))
	if O != 0 {
		nb = n
		nc = B
		nd = G
		ne = H
		nf = I
		ng = J
		nh = kw
		ni = hN
		eD = f
		nj = eS
		oN = g8
		nk = kx
		nl = eT
		oO = cc
		oP = g4
		nm = aG
		nn = eU
		no = au
		np = W
		nq = eV
		nr = X
		hE = k
		hF = l
		ns = Y
		g2 = o
		nt = hP
		oQ = g5
		nu = av
		nv = Z
		oR = U
		nw = aw
		nx = aa
		ny = ab
		nz = K
		oS = at
		oT = g7
		nA = ax
		nB = ac
		nC = L
		eO = F
		nD = N
		nE = C
		hG = T
		nF = ad
		nG = ae
		nH = af
		nI = ag
		nJ = ah
		nK = O
		nL = ai
		goto bN
	}
	da = kx
	goto b3
b4:
	hS = 1
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(da)+29)))
	if pZ == 0 {
		ca = hS
		cb = f
		by = cc
		ck = l
		cX = o
		c9 = F
		goto f
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if B != p0 {
		ca = hS
		cb = f
		by = cc
		ck = l
		cX = o
		c9 = F
		goto f
	}
	nN = hS
	jp = f
	oV = cc
	oW = l
	nO = o
	goto bR
S:
	if eW != 0 {
		cu = hT
		lx = eW
		cv = hU
		cw = eS
		cY = g8
		cx = eT
		cg = cc
		cZ = g4
		cy = eU
		cz = eV
		c0 = g5
		c1 = g7
		goto aE
	}
	oe = 0
	cd = U ^ -1
	goto T
V:
	oh = int64(1) << (uint(aM) % 64)
	oi = oh & h
	eY = base.B2i32(oi != 0)
	aE = oi
	bw = oh
	goto W
X:
	if eY != 0 {
		A = eY
		q = hV
		r = eX
		s = ay
		t = az
		w = h
		x = aE
		u = hW
		v = p
		goto a
	}
	bL = K + base.I32_wrap_i64(aM)<<4
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	p7 = base.B2i32(eZ == 0)
	if eZ == 0 {
		A = eZ
		q = p7
		r = eX
		s = ay
		t = az
		w = h
		x = aE
		u = bL
		v = p
		goto a
	}
	P = eZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kB = base.B2i32(hX&532480 == 0)
	if hX&532480 == 0 {
		goto b6
	}
	kC = 0
	kD = base.B2i32(hX&524288 == kC)
	if kD == kC {
		goto b7
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	kE = base.B2i32(e0 != 114)
	if e0 != 114 {
		kI = e0
		hZ = kE
		goto v
	}
	kF = e0
	kG = kE
	kH = P + 12
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(kH)))
	if hY != 0 {
		P = hY
		goto b5
	}
	A = hY
	q = kF
	r = kG
	s = ay
	t = az
	w = h
	x = aE
	u = bL
	v = p
	goto a
v:
	kJ = kI&255 - 168
	switch kJ {
	case 0, 2:
		goto b9
	default:
		A = P
		q = kJ
		r = hZ
		s = ay
		t = az
		w = h
		x = aE
		u = bL
		v = p
		goto a
	}
b6:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	kI = p9
	hZ = kB
	goto v
b7:
	p8 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kF = kD
	kG = kB
	kH = p8 + 8
	goto b8
b9:
	kK = *(*int32)(unsafe.Add(a, uint32(P)+28))
	qa = base.B2i32(y != kK)
	if y != kK {
		A = P
		q = qa
		r = hZ
		s = ay
		t = az
		w = h
		x = aE
		u = bL
		v = p
		goto a
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+32)))
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(kL)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = kL
	qb = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(qb)
	kM = base.B2i32(e1 == 65534)
	if e1 == 65534 {
		A = P
		q = e1
		r = kM
		s = ay
		t = az
		w = h
		x = aE
		u = bL
		v = p
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(e1)
	aA = P
	e2 = f + 16
	h0 = kM
	z = bL
	goto Y
Z:
	m.StepsLeft = b - 1
	qd = Fn3405(m, e2)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		aS = n
		aT = B
		aU = G
		aV = H
		aW = aA
		aX = I
		aY = J
		aZ = e2
		a0 = h0
		a1 = f
		a2 = ay
		bz = aM
		a3 = i
		a4 = az
		bA = h
		bB = aE
		a5 = aG
		a6 = z
		a7 = au
		a8 = W
		a9 = p
		ba = X
		bC = k
		bD = l
		bb = o
		bc = y
		bE = bw
		bd = av
		be = Z
		bF = U
		bf = aw
		bg = aa
		bh = ab
		bi = K
		bG = at
		bH = cd
		bj = ax
		bk = ac
		bl = L
		bI = F
		bm = N
		bn = C
		bJ = T
		bo = ad
		bp = ae
		bq = af
		br = ag
		bs = ah
		bt = O
		bu = ai
		bv = 0
		goto c
	}
	db = qd
	goto aa
ab:
	qg = base.B2i32(db == 0)
	if db == 0 {
		A = aA
		q = db
		r = qg
		s = ay
		t = az
		w = h
		x = aE
		u = z
		v = p
		goto a
	}
	kO = 0
	goto ac
ae:
	g9 = *(*int64)(unsafe.Add(a, uint32(cn)+32))
	kQ = base.B2i32(cd&g9 != 0)
	if kQ == 0 {
		goto ca
	}
	kV = co
	kW = kQ
	kX = e3
cb:
	e4 = f + 16
	D = kV
	cp = kW
	dc = kX
	ce = g9
	goto af
ca:
	kR = base.B2i32(g9 != 0)
	if kR == 0 {
		goto cc
	}
	kS = kR
	kT = e3
cd:
	if co != 0 {
		goto ce
	}
	kU = cn
cf:
	kV = kU
	kW = kS
	kX = kT
	goto cb
cc:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+12)))
	h2 = h1 & 130
	if h2 != 0 {
		bM = cn
		la = co
		dd = h2
		aN = h1
		cf = g9
		bN = p
		goto am
	}
	kS = h2
	kT = h1
	goto cd
ce:
	kU = co
	goto cf
ag:
	m.StepsLeft = b - 1
	qj = Fn3405(m, e4)
	a = m.M
	b = m.StepsLeft
	kY = 1
	qk = m.G1
	if qk == kY {
		aS = n
		aT = B
		aU = G
		aV = H
		aW = aA
		aX = I
		aY = J
		aZ = e4
		a0 = D
		a1 = f
		a2 = cp
		bz = aM
		a3 = i
		a4 = dc
		bA = h
		bB = ce
		a5 = aG
		a6 = z
		a7 = au
		a8 = W
		a9 = p
		ba = X
		bC = k
		bD = l
		bb = o
		bc = y
		bE = bw
		bd = av
		be = Z
		bF = U
		bf = aw
		bg = aa
		bh = ab
		bi = K
		bG = at
		bH = cd
		bj = ax
		bk = ac
		bl = L
		bI = F
		bm = N
		bn = C
		bJ = T
		bo = ad
		bp = ae
		bq = af
		br = ag
		bs = ah
		bt = O
		bu = ai
		bv = kY
		goto c
	}
	e5 = qj
	goto ah
ai:
	kZ = ql
	goto aj
ak:
	qn = base.B2i32(D == 0)
	if D == 0 {
		A = aA
		q = qn
		r = D
		s = cp
		t = dc
		w = h
		x = ce
		u = z
		v = p
		goto a
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+12)))
	if e6 != 1 {
		k4 = cp
		k5 = p
		goto w
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+44)))
	qo = base.B2i32(e7 == 0)
	if e7 == 0 {
		A = aA
		q = qo
		r = D
		s = e7
		t = e6
		w = h
		x = ce
		u = z
		v = p
		goto a
	}
	qp = *(*int32)(unsafe.Add(a, uint32(i)+52))
	h3 = qp
	h4 = e7
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(h3)))
	qq = base.B2i32(k0 == D)
	if k0 == D {
		k4 = h4
		k5 = qq
		goto w
	}
	k1 = h3 + 4
	h5 = h4 - 1
	k2 = 0
	k3 = base.B2i32(h5 == k2)
	if k3 == k2 {
		h3 = k1
		h4 = h5
		goto cg
	}
	A = aA
	q = k1
	r = D
	s = h5
	t = e6
	w = h
	x = ce
	u = z
	v = k3
	goto a
w:
	k6 = D
	k7 = k4
	k8 = e6
	k9 = k5
	goto al
an:
	de = la
	goto ao
ap:
	if de != 0 {
		dn = aA
		do = bM
		dp = de
		dq = dd
		dr = z
		ds = bN
		goto h
	}
	lb = int32(*(*int16)(unsafe.Add(a, uint32(aA)+32)))
	qt = base.B2i32(lb < 0)
	if lb < 0 {
		dn = qt
		do = bM
		dp = de
		dq = dd
		dr = z
		ds = bN
		goto h
	}
	qu = *(*int32)(unsafe.Add(a, uint32(z)))
	qv = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = qv
	e8 = qu
	goto aq
ar:
	m.StepsLeft = b - 1
	qx = Fn2565(m, bO, e8)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		aS = n
		aT = B
		aU = G
		aV = H
		aW = bO
		aX = I
		aY = J
		aZ = bM
		a0 = e8
		a1 = f
		a2 = dd
		bz = aM
		a3 = i
		a4 = aN
		bA = h
		bB = cf
		a5 = aG
		a6 = z
		a7 = au
		a8 = W
		a9 = bN
		ba = X
		bC = k
		bD = l
		bb = o
		bc = y
		bE = bw
		bd = av
		be = Z
		bF = U
		bf = aw
		bg = aa
		bh = ab
		bi = K
		bG = at
		bH = cd
		bj = ax
		bk = ac
		bl = L
		bI = F
		bm = N
		bn = C
		bJ = T
		bo = ad
		bp = ae
		bq = af
		br = ag
		bs = ah
		bt = O
		bu = ai
		bv = 2
		goto c
	}
	e9 = qx
	goto as
at:
	qA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if e9 != 0 {
		goto ch
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bO)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+8))
	lc = qC
ci:
	df = lc
	aj = qA
	goto au
ch:
	lc = e9
	goto ci
av:
	h6 = 0
	qE = m.G1
	if qE == 2 {
		goto cj
	}
	dg = bO
	bP = aj
	ld = h6
	h7 = h6
ck:
	qN = m.G1
	if qN == 2 {
		goto cl
	}
	fb = h6
cm:
	qU = m.G1
	if qU == 0 {
		goto cn
	}
	fc = ld
co:
	qW = m.G1
	if qW == 0 {
		goto cp
	}
	h9 = bP
	di = fc
	fe = h7
cq:
	qZ = m.G1
	lh = 0
	if base.B2i32(qZ == lh)|base.B2i32(fb == lh) != 0 {
		goto cr
	}
	dj = h9
cs:
	q2 = m.G1
	if q2 == 0 {
		goto ct
	}
	dk = dj
	li = di
	lj = fe
cu:
	q3 = m.G1
	if q3 == 0 {
		goto cv
	}
	ib = dk
	fg = li
	ic = lj
cw:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(fb == 1) != 0 {
		goto cx
	}
	fh = ib
cy:
	q9 = m.G1
	if fh != 0 {
		goto cz
	}
	lo = 1
cA:
	if lo == 0 {
		id = fh
		goto x
	}
	bQ = fh
	cq = fg
	bR = ic
g:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(fb == 2) != 0 {
		goto cB
	}
	lp = bQ
cC:
	id = lp
x:
	rd = m.G1
	if rd == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	rn = m.G1
	if rn == 1 {
		aS = n
		aT = B
		aU = G
		aV = H
		aW = bO
		aX = I
		aY = J
		aZ = bM
		a0 = df
		a1 = f
		a2 = aj
		bz = aM
		a3 = i
		a4 = aN
		bA = h
		bB = cf
		a5 = aG
		a6 = z
		a7 = au
		a8 = W
		a9 = bN
		ba = X
		bC = k
		bD = l
		bb = o
		bc = y
		bE = bw
		bd = av
		be = Z
		bF = U
		bf = aw
		bg = aa
		bh = ab
		bi = K
		bG = at
		bH = cd
		bj = ax
		bk = ac
		bl = L
		bI = F
		bm = N
		bn = C
		bJ = T
		bo = ad
		bp = ae
		bq = af
		br = ag
		bs = ah
		bt = O
		bu = ai
		bv = 3
		goto c
	}
	cr = lq
	goto aw
cj:
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH - 16
	qI = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(qI)))
	qJ = *(*int32)(unsafe.Add(a, uint32(fa)))
	qK = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	dg = qJ
	bP = qM
	ld = qK
	h7 = qL
	goto ck
n:
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = ii
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 4
	rj = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = dg
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = ih
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 16
	lq = 0
	goto y
cl:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	fb = qT
	goto cm
cn:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+5)))
	fc = base.B2i32(qV&4 == 0)
	goto co
cp:
	if fc != 0 {
		dk = bP
		li = fc
		lj = h7
		goto cu
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+5)))
	if qX&2 != 0 {
		goto cE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	le = 0
	lf = base.B2i32(fd == le)
	if lf == le {
		goto cF
	}
	lg = lf
cG:
	h9 = lg
	di = dh
	fe = fd
	goto cq
cE:
	bQ = bP
	cq = dh
	bR = dh
	goto g
cF:
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+5)))
	h8 = qY & 2
	if h8 != 0 {
		bQ = h8
		cq = dh
		bR = fd
		goto g
	}
	lg = h8
	goto cG
cr:
	m.StepsLeft = b - 1
	q0 = Fn2565(m, dg, di)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		ie = h9
		ig = di
		ih = fe
		ii = 0
		goto n
	}
	dj = q0
	goto cs
ct:
	if dj == 0 {
		bQ = dj
		cq = di
		bR = fe
		goto g
	}
	id = dj
	goto x
cv:
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+5)))
	if q4&2 != 0 {
		goto cH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	lk = 0
	ll = base.B2i32(ff == lk)
	if ll == lk {
		goto cI
	}
	lm = ll
cJ:
	ib = lm
	fg = dl
	ic = ff
	goto cw
cH:
	bQ = dk
	cq = dl
	bR = dl
	goto g
cI:
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+5)))
	ia = q5 & 2
	if ia != 0 {
		bQ = ia
		cq = dl
		bR = ff
		goto g
	}
	lm = ia
	goto cJ
cx:
	m.StepsLeft = b - 1
	q7 = Fn2565(m, dg, fg)
	a = m.M
	b = m.StepsLeft
	ln = 1
	q8 = m.G1
	if q8 == ln {
		ie = ib
		ig = fg
		ih = ic
		ii = ln
		goto n
	}
	fh = q7
	goto cy
cz:
	lo = q9
	goto cA
cB:
	m.StepsLeft = b - 1
	rb = Fn2565(m, dg, bR)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		ie = bQ
		ig = cq
		ih = bR
		ii = 2
		goto n
	}
	lp = rb
	goto cC
cD:
	lq = id
	goto y
ax:
	rp = base.B2i32(cr == 0)
	if cr == 0 {
		A = cr
		q = rp
		r = df
		s = aj
		t = aN
		w = h
		x = cf
		u = z
		v = bN
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(cr)))
	rr = *(*int32)(unsafe.Add(a, uint32(df)))
	fj = rq
	fk = rr
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	fl = base.B2i32(cs != ct)
	if fl == 0 {
		goto cL
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[14]))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[14]))))
	rv = base.B2i32(ij != ls)
	if ij != ls {
		A = fj
		q = fk
		r = rv
		s = aj
		t = aN
		w = h
		x = cf
		u = ct
		v = ij
		goto a
	}
cM:
	lt = 1
	fj = fj + lt
	fk = fk + lt
	goto cK
cL:
	if cs != 0 {
		goto cM
	}
	rs = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	m.StepsLeft = b - 1
	dm = Fn3230(m, rs)
	a = m.M
	b = m.StepsLeft
	rt = base.B2i32(dm == 0)
	if dm == 0 {
		dn = dm
		do = rt
		dp = cs
		dq = aj
		dr = ct
		ds = fl
		goto h
	}
	ru = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	fm = Fn3230(m, ru)
	a = m.M
	b = m.StepsLeft
	lr = base.B2i32(fm != dm)
	if fm != dm {
		A = lr
		q = fm
		r = cs
		s = aj
		t = aN
		w = h
		x = cf
		u = ct
		v = fl
		goto a
	}
	dn = lr
	do = fm
	dp = cs
	dq = aj
	dr = ct
	ds = fl
	goto h
ay:
	ok = h
	goto az
aA:
	ha = aM + 1
	lu = base.B2i32(l != ha)
	if l != ha {
		kA = lu
		hV = q
		eX = r
		ay = s
		aM = ha
		az = t
		h = w
		of = x
		hW = u
		p = v
		og = bw
		goto U
	}
	lv = lu
	ol = ha
	goto aB
aC:
	rz = *(*int32)(unsafe.Add(a, uint32(i)+40))
	lw = rz
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cg
	fn = cu & 4096
	goto aG
aH:
	if fn != 0 {
		cV = n
		gj = B
		gk = G
		gl = H
		jd = cu
		gm = I
		gn = J
		gp = fn
		gq = cv
		ar = f
		gr = cw
		jw = cY
		ev = i
		gs = cx
		ho = cg
		hp = cZ
		gt = aG
		gu = cy
		gv = au
		gw = W
		gx = cz
		gy = X
		hq = k
		c6 = l
		gz = Y
		ew = o
		gA = y
		hr = c0
		gB = av
		gC = Z
		hs = U
		gD = aw
		gE = aa
		gF = ab
		ex = K
		ht = at
		hu = c1
		gG = ax
		gH = ac
		gI = L
		hv = F
		gJ = N
		gK = C
		hw = T
		gL = ad
		ey = ae
		gM = af
		gN = ag
		gO = ah
		gP = O
		ez = ai
		goto t
	}
	cA = base.B2i32(cu&256 == 0)
	goto aI
aJ:
	if cA != 0 {
		ik = cu
		lC = cA
		lD = cv
		lE = aG
		lF = au
		il = aw
		lG = ax
		goto aO
	}
	dt = 0
	ly = *(*int32)(unsafe.Add(a, uint32(i)+36))
	rD = base.B2i32(ly == dt)
	if ly == dt {
		ip = rD
		iq = cA
		ir = cv
		is = dt
		it = au
		iu = aw
		iv = ax
		goto p
	}
	cB = 1
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+123)))
	lz = rE & 16
	if lz != 0 {
		ix = lz
		iy = cA
		iz = cv
		iA = dt
		iB = cB
		iC = av
		iD = cB
		iE = cB
		goto q
	}
	rF = *(*int32)(unsafe.Add(a, uint32(n)))
	fo = rF
	cC = base.I32_wrap_i64(k)
	cD = f + 8
	du = dt
	fp = cB
	dv = cB
	dw = cB
	goto aK
aL:
	m.StepsLeft = b - 1
	rH = Fn3484(m, fo, i, cC, y, B, J, cD, H)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		aS = n
		aT = B
		aU = G
		aV = H
		aW = fo
		aX = I
		aY = J
		aZ = cC
		a0 = cD
		a1 = f
		a2 = cw
		bz = cY
		a3 = i
		a4 = cx
		bA = cg
		bB = cZ
		a5 = du
		a6 = cy
		a7 = fp
		a8 = W
		a9 = cz
		ba = X
		bC = k
		bD = l
		bb = o
		bc = y
		bE = c0
		bd = av
		be = Z
		bF = U
		bf = dv
		bg = aa
		bh = ab
		bi = K
		bG = at
		bH = c1
		bj = dw
		bk = ac
		bl = L
		bI = F
		bm = N
		bn = C
		bJ = T
		bo = ad
		bp = ae
		bq = af
		br = ag
		bs = ah
		bt = O
		bu = ai
		bv = 4
		goto c
	}
	fq = rH
	goto aM
aN:
	lA = base.B2i32(fq == 0)
	if fq == 0 {
		ip = lA
		iq = cC
		ir = cD
		is = du
		it = fp
		iu = dv
		iv = dw
		goto p
	}
	lB = 0
	dW = n
	dX = B
	dY = G
	dZ = H
	gi = lA
	d0 = I
	d1 = J
	d2 = cC
	d3 = cD
	b8 = f
	d4 = cw
	eF = cY
	d5 = i
	d6 = cx
	hn = cg
	eG = cZ
	d7 = du
	d8 = cy
	cS = lB
	d9 = W
	ea = cz
	eb = X
	eH = k
	c4 = l
	ec = Y
	cT = o
	ed = y
	eI = c0
	cU = lB
	ee = Z
	eJ = U
	ef = dv
	eg = aa
	eh = ab
	ei = K
	eK = at
	eL = c1
	ej = dw
	ek = ac
	el = L
	c5 = F
	em = N
	en = C
	eM = T
	eo = ad
	ep = ae
	eq = af
	er = ag
	es = ah
	et = O
	eu = ai
	goto m
aP:
	im = 0
	bS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if bS == im {
		aQ = im
		aR = f
		goto d
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+55)))
	in = rL & 4
	if in != 0 {
		aQ = im
		aR = f
		goto d
	}
	cE = 0
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+54)))
	io = base.B2i32(rM != cE)
	lH = io & base.B2i32(ik&32768 == cE)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+52)))
	lI = base.B2i32(fr == cE)
	if fr == cE {
		dW = n
		dX = B
		dY = G
		dZ = H
		gi = lI
		d0 = I
		d1 = J
		d2 = io
		d3 = in
		b8 = f
		d4 = cw
		eF = cY
		d5 = i
		d6 = cx
		hn = cg
		eG = cZ
		d7 = bS
		d8 = cy
		cS = lH
		d9 = W
		ea = cz
		eb = X
		eH = k
		c4 = l
		ec = Y
		cT = o
		ed = y
		eI = c0
		cU = cE
		ee = Z
		eJ = U
		ef = il
		eg = aa
		eh = ab
		ei = K
		eK = at
		eL = c1
		ej = fr
		ek = ac
		el = L
		c5 = F
		em = N
		en = C
		eM = T
		eo = ad
		ep = ae
		eq = af
		er = ag
		es = ah
		et = O
		eu = ai
		goto m
	}
	rN = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+50)))
	ix = lI
	iy = io
	iz = in
	iA = bS
	iB = lH
	iC = cE
	iD = rN
	iE = fr
	goto q
aQ:
	iw = 1
	lJ = iw
	lK = iw
	lL = iw
	goto aR
aS:
	fs = 0
	tq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	lM = fs
	om = tq
	on = int64(1) << (uint(k) % 64)
	lN = fs
	lO = fs
	lP = 4
	lQ = fs
	goto aT
aV:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+24)))
	iH = base.B2i32(uint32(g) < uint32(lV))
	dF = 1
	cH = lV
	goto aW
aX:
	if iH == 0 {
		goto cN
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+46)))
	if uint32(g) < uint32(rS) {
		dG = aO
		dH = fw
		dI = fx
		dJ = dF
		goto j
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	fG = *(*int32)(unsafe.Add(a, uint32(iI+g<<2)))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(fG)+12)))
	lW = 0
	fH = base.B2i32(dB&iJ == lW)
	if fH == lW {
		goto cO
	}
	lZ = 1
	if iJ&lZ == 0 {
		goto cP
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	iK = iI + bX
	l8 = cH
	l9 = fH
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = l8 - 1
	if fI == g {
		goto cR
	}
	rT = *(*int32)(unsafe.Add(a, uint32(iK)))
	ma = *(*int32)(unsafe.Add(a, uint32(rT)))
	mb = base.B2i32(l7 != ma)
	if l7 != ma {
		iK = iK + 4
		l8 = fI
		l9 = mb
		goto cQ
	}
	dG = 1
	dH = fI
	dI = mb
	dJ = 0
j:
	if Q != 0 {
		goto cS
	}
	mf = 0
	mg = dz & 255
	dL = mg
	dM = dH
	dN = dI
	dO = -1
	dP = mf
	dQ = base.B2i32(mg != mf)
k:
	fL = dG
	iM = dL
	iN = dM
	iO = dN
	iP = dJ
	cI = dQ
	aB = dO
	al = dP
	goto aY
cN:
	dG = aO
	dH = fw
	dI = fx
	dJ = dF
	goto j
cO:
	lX = iJ & 384
	if lX != 0 {
		goto cT
	}
	lY = dz
cU:
	jc = lX
	f5 = iI
	f6 = fG
	f7 = fH
	hk = hb
	hl = bx
	hm = hc
	f8 = dF
	f9 = lY
	ga = cH
	gb = iF
	gc = bV
	gd = fA
	ge = iG
	gf = aH
	gg = R
	goto s
cT:
	lY = 0
	goto cU
cP:
	dG = aO
	dH = fG
	dI = fH
	dJ = lZ
	goto j
cR:
	dG = aO
	dH = fI
	dI = l9
	dJ = 1
	goto j
cV:
	mh = 0
	mi = base.B2i32(bY < mh)
	if mi == mh {
		goto cW
	}
	dL = mi
	dM = dK
	dN = fJ
	dO = bY
	dP = fK
	dQ = base.B2i32(bY != -2)
	goto k
cS:
	rU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(rU+g<<1))))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(dK)+32)))
	fJ = base.B2i32(mc == iL)
	if mc == iL {
		goto cX
	}
	md = iL
cY:
	bY = base.I32_extend16_s(md)
	rV = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(g+rV))))
	fK = rW & 1
	me = dz & 255
	if me != 0 {
		goto cV
	}
	dL = me
	dM = dK
	dN = fJ
	dO = bY
	dP = fK
	dQ = 0
	goto k
cX:
	md = -1
	goto cY
cW:
	mj = base.B2i32(uint32(cH) <= uint32(g))
	if mj == 0 {
		dL = mj
		dM = dK
		dN = fJ
		dO = bY
		dP = fK
		dQ = 1
		goto k
	}
	rX = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	mk = bY * 12
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rX+mk)+4)))
	ml = rY & 15
	dL = ml
	dM = mk
	dN = fJ
	dO = bY
	dP = fK
	dQ = base.B2i32(ml != 0)
	goto k
aZ:
	if fL != 0 {
		cR = fL
		b0 = iM
		b1 = iN
		b2 = iO
		ch = hb
		ci = hc
		b3 = iP
		b4 = cH
		b5 = fA
		b6 = aH
		b7 = R
		goto e
	}
	oo = 0
	goto a0
a2:
	oq = int64(uint64(bx) >> (uint(V) % 64))
	fN = base.I32_wrap_i64(oq) & 1
	aF = oq
	goto a3
a4:
	if fN != 0 {
		aJ = fN
		am = iQ
		an = iR
		ao = fM
		S = cJ
		ap = iS
		aq = aI
		goto b
	}
	fO = base.I32_wrap_i64(V) << 4
	fP = dA + fO
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	r2 = base.B2i32(fQ == 0)
	if fQ == 0 {
		aJ = fQ
		am = r2
		an = fP
		ao = fM
		S = cJ
		ap = fO
		aq = aI
		goto b
	}
	cK = fQ
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	mn = base.B2i32(iT&532480 == 0)
	if iT&532480 == 0 {
		goto z
	}
	mo = 0
	mp = base.B2i32(iT&524288 == mo)
	if mp == mo {
		goto c0
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	r4 = base.B2i32(mq != 114)
	if mq != 114 {
		goto z
	}
	mr = r4
	ms = cK + 12
c1:
	iU = *(*int32)(unsafe.Add(a, uint32(ms)))
	if iU != 0 {
		cK = iU
		goto cZ
	}
	aJ = iU
	am = mr
	an = fP
	ao = mn
	S = cJ
	ap = fO
	aq = aI
	goto b
z:
	if dE != 0 {
		goto c2
	}
	mt = 0
c3:
	aP = cK
	iV = base.B2i32(aB < -1)
	aC = fP
	cL = mn
	E = mt
	j = fO
	goto a5
c0:
	r3 = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	mr = mp
	ms = r3 + 8
	goto c1
c2:
	mt = cJ
	goto c3
a6:
	if iV == 0 {
		goto c4
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(r7+g<<4)+8))
	fS = aP
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+5)))
	if r8&32 == 0 {
		mz = fS
		goto c6
	}
	my = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if my != 0 {
		fS = my
		goto c5
	}
	mz = 0
c6:
	fT = 0
	r9 = base.B2i32(fR == fT)
	if fR == fT {
		iZ = fR
		i0 = fT
		i1 = r9
		goto A
	}
	dR = fR
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+5)))
	iX = sa & 32
	if iX == 0 {
		goto c8
	}
	iY = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if iY != 0 {
		dR = iY
		goto c7
	}
	iZ = iY
	i0 = fT
	i1 = iX
A:
	fU = mz
	fV = iZ
	dS = i0
	fW = i1
	goto a7
c4:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	mu = r6 - 168
	switch mu {
	case 0, 2:
	default:
		aJ = aP
		am = mu
		an = aC
		ao = cL
		S = E
		ap = j
		aq = aI
		goto b
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	iW = base.B2i32(bU != mv)
	if bU != mv {
		aJ = aP
		am = iW
		an = aC
		ao = cL
		S = E
		ap = j
		aq = aI
		goto b
	}
	mw = int32(*(*int16)(unsafe.Add(a, uint32(aP)+32)))
	mx = base.B2i32(aB != mw)
	if aB != mw {
		aJ = mx
		am = iW
		an = aC
		ao = cL
		S = E
		ap = j
		aq = aI
		goto b
	}
	i2 = mx
	i3 = iW
	fY = cL
	mB = aI
	goto bc
c8:
	iZ = dR
	i0 = dR
	i1 = iX
	goto A
a8:
	m.StepsLeft = b - 1
	sc = Fn3334(m, 0, fU, dS, bU)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		aS = dx
		aT = bT
		aU = ft
		aV = fu
		aW = fU
		aX = fv
		aY = cF
		aZ = fV
		a0 = aC
		a1 = dy
		a2 = dS
		bz = V
		a3 = ak
		a4 = g
		bA = bx
		bB = aF
		a5 = Q
		a6 = E
		a7 = cI
		a8 = aO
		a9 = j
		ba = aB
		bC = hd
		bD = c2
		bb = fz
		bc = bU
		bE = eE
		bd = bV
		be = fW
		bF = he
		bf = bW
		bg = al
		bh = aH
		bi = dA
		bG = hf
		bH = hg
		bj = cG
		bk = bX
		bl = fB
		bI = hh
		bm = dB
		bn = fC
		bJ = hi
		bo = R
		bp = fD
		bq = dC
		br = dD
		bs = dE
		bt = fE
		bu = fF
		bv = 5
		goto c
	}
	fX = sc
	goto a9
ba:
	mA = se
	goto bb
bd:
	aD = mB
	goto be
bf:
	if aD != 0 {
		i6 = i2
		f2 = i3
		cM = aC
		bZ = fY
		goto r
	}
	sh = *(*int32)(unsafe.Add(a, uint32(aC)))
	si = *(*int32)(unsafe.Add(a, uint32(dx)))
	dT = si
	fZ = sh
	goto bg
bh:
	m.StepsLeft = b - 1
	sk = Fn2565(m, dT, fZ)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		aS = dx
		aT = bT
		aU = ft
		aV = fu
		aW = dT
		aX = fv
		aY = cF
		aZ = fZ
		a0 = aC
		a1 = dy
		a2 = fY
		bz = V
		a3 = ak
		a4 = g
		bA = bx
		bB = aF
		a5 = Q
		a6 = E
		a7 = cI
		a8 = aO
		a9 = j
		ba = aB
		bC = hd
		bD = c2
		bb = fz
		bc = bU
		bE = eE
		bd = bV
		be = aD
		bF = he
		bf = bW
		bg = al
		bh = aH
		bi = dA
		bG = hf
		bH = hg
		bj = cG
		bk = bX
		bl = fB
		bI = hh
		bm = dB
		bn = fC
		bJ = hi
		bo = R
		bp = fD
		bq = dC
		br = dD
		bs = dE
		bt = fE
		bu = fF
		bv = 6
		goto c
	}
	f0 = sk
	goto bi
bj:
	if f0 == 0 {
		goto c9
	}
	mC = f0
da:
	sp = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	sq = *(*int32)(unsafe.Add(a, uint32(sp+g<<2)))
	sr = *(*int32)(unsafe.Add(a, uint32(mC)))
	dU = sq
	dV = sr
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if f1 == i4 {
		goto dc
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[14]))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[14]))))
	ss = base.B2i32(i5 != mD)
	if i5 != mD {
		aJ = dU
		am = dV
		an = ss
		ao = i5
		S = E
		ap = j
		aq = aD
		goto b
	}
dd:
	mE = 1
	dU = dU + mE
	dV = dV + mE
	goto db
c9:
	sn = *(*int32)(unsafe.Add(a, uint32(dT)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)+8))
	mC = so
	goto da
dc:
	if f1 != 0 {
		goto dd
	}
	i6 = dU
	f2 = dV
	cM = f1
	bZ = i4
	goto r
bk:
	if dD != 0 {
		goto de
	}
df:
	if dC != 0 {
		goto dg
	}
	if aH != 0 {
		goto dh
	}
	i9 = 1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bT+j)+16)))
	jb = ja & i9
	mG = al ^ jb
	mH = base.B2i32(jb == al)
	if jb == al {
		f4 = ja
		cN = mH
		cO = cM
		c3 = aF
		cP = i9
		cQ = mG
		goto o
	}
	tr = *(*int64)(unsafe.Add(a, uint32(cF)))
	or = eE | tr
	*(*int64)(unsafe.Add(a, uint32(cF))) = or
	f4 = ja
	cN = mH
	cO = cM
	c3 = or
	cP = i9
	cQ = mG
o:
	mI = 0
	mJ = base.B2i32(f4&2 == mI)
	if mJ == mI {
		goto di
	}
	mN = mJ
dj:
	os = int64(1) << (uint(V) % 64)
	ot = bx | os
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = ot
	if aD != 0 {
		goto dk
	}
	mO = bV
dl:
	jc = mN
	f5 = cN
	f6 = cO
	f7 = bZ
	hk = os
	hl = ot
	hm = c3
	f8 = E
	f9 = cI
	ga = j
	gb = aB
	gc = mO
	gd = aD
	ge = al
	gf = cP
	gg = cQ
	goto s
de:
	su = g + 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+30)) = uint16(su)
	goto df
dg:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(bT+j)+16)))
	f4 = sv
	cN = f2
	cO = cM
	c3 = aF
	cP = aH
	cQ = R
	goto o
dh:
	i7 = 1
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(bT+j)+16)))
	f3 = i8 & i7
	mF = base.B2i32(f3 == (al^R)&255)
	if f3 == (al^R)&255 {
		f4 = i8
		cN = mF
		cO = f3
		c3 = aF
		cP = i7
		cQ = R
		goto o
	}
	cR = i8
	b0 = mF
	b1 = f3
	b2 = bZ
	ch = V
	ci = aF
	b3 = E
	b4 = j
	b5 = aD
	b6 = i7
	b7 = R
	goto e
di:
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+24)))
	sw = base.B2i32(g != mK)
	if g != mK {
		cR = sw
		b0 = cN
		b1 = cO
		b2 = bZ
		ch = V
		ci = c3
		b3 = E
		b4 = j
		b5 = aD
		b6 = cP
		b7 = cQ
		goto e
	}
	if uint32(g) < uint32(bW) {
		goto B
	}
	sx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(sx)+28)))
	if sy&128 == 0 {
		goto B
	}
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+55)))
	sz = base.B2i32(mL&3 == 2)
	if mL&3 == 2 {
		cR = sz
		b0 = cN
		b1 = cO
		b2 = bZ
		ch = V
		ci = c3
		b3 = E
		b4 = j
		b5 = aD
		b6 = cP
		b7 = cQ
		goto e
	}
B:
	sA = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	mM = sA | 524288
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = mM
	mN = mM
	goto dj
dk:
	mO = 1
	goto dl
bl:
	sC = base.B2i32(S&255 == 0)
	if S&255 == 0 {
		cR = sC
		b0 = am
		b1 = an
		b2 = ao
		ch = V
		ci = aF
		b3 = S
		b4 = ap
		b5 = aq
		b6 = aH
		b7 = R
		goto e
	}
	mP = 1
	hj = V + 1
	mQ = base.B2i32(uint64(hj) < uint64(c2))
	if uint64(hj) < uint64(c2) {
		mm = mQ
		iQ = am
		iR = an
		fM = ao
		V = hj
		op = aF
		cJ = mP
		iS = ap
		aI = aq
		goto a1
	}
	mR = mQ
	ou = hj
	mS = mP
	goto bm
bn:
	sE = base.B2i32(uint32(g) < uint32(bW))
	if uint32(g) < uint32(bW) {
		goto dm
	}
	mT = cI
dn:
	dW = dx
	dX = bT
	dY = ft
	dZ = fu
	gi = sE
	d0 = fv
	d1 = cF
	d2 = b0
	d3 = b1
	b8 = dy
	d4 = b2
	eF = ch
	d5 = ak
	d6 = g
	hn = bx
	eG = ci
	d7 = Q
	d8 = b3
	cS = mT
	d9 = aO
	ea = b4
	eb = aB
	eH = hd
	c4 = c2
	ec = fy
	cT = fz
	ed = bU
	eI = eE
	cU = bV
	ee = b5
	eJ = he
	ef = bW
	eg = al
	eh = b6
	ei = dA
	eK = hf
	eL = hg
	ej = cG
	ek = bX
	el = fB
	c5 = hh
	em = dB
	en = fC
	eM = hi
	eo = b7
	ep = fD
	eq = dC
	er = dD
	es = dE
	et = fE
	eu = fF
	goto m
dm:
	mT = 0
	goto dn
bo:
	mU = bX + 4
	gh = g + 1
	mV = base.B2i32(cG != gh)
	if cG != gh {
		lR = mV
		lS = f5
		fw = f6
		fx = f7
		hb = hk
		g = gh
		bx = hl
		hc = hm
		lT = f8
		dz = f9
		lU = ga
		iF = gb
		bV = gc
		fA = gd
		iG = ge
		aH = gf
		bX = mU
		R = gg
		goto aU
	}
	mW = mV
	mX = gh
	mY = mU
	goto bp
bq:
	ov = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	mZ = (cS | cU) & 255
	if mZ != 0 {
		cV = dW
		gj = dX
		gk = dY
		gl = dZ
		jd = mZ
		gm = d0
		gn = d1
		gp = d2
		gq = d3
		ar = b8
		gr = d4
		jw = eF
		ev = d5
		gs = d6
		ho = ov
		hp = eG
		gt = d7
		gu = d8
		gv = cS
		gw = d9
		gx = ea
		gy = eb
		hq = eH
		c6 = c4
		gz = ec
		ew = cT
		gA = ed
		hr = eI
		gB = cU
		gC = ee
		hs = eJ
		gD = ef
		gE = eg
		gF = eh
		ex = ei
		ht = eK
		hu = eL
		gG = ej
		gH = ek
		gI = el
		hv = c5
		gJ = em
		gK = en
		hw = eM
		gL = eo
		ey = ep
		gM = eq
		gN = er
		gO = es
		gP = et
		ez = eu
		goto t
	}
	ca = 1
	cb = b8
	by = ov
	ck = c4
	cX = cT
	c9 = c5
	goto f
br:
	ow = *(*int64)(unsafe.Add(a, uint32(ev)+8))
	je = base.B2i32(ew == 0)
	jx = ow
	hx = ht | ow
	goto bs
bt:
	if je != 0 {
		m7 = gp
		m8 = gq
		m9 = gr
		oJ = jx
		jE = ho
		oK = hp
		na = gu
		oL = hr
		oM = hu
		goto bK
	}
	ox = 0
	hy = hx ^ -1
	goto bu
bw:
	oA = int64(1) << (uint(c7) % 64)
	oB = oA & cj
	jg = base.B2i32(oB != 0)
	jy = oB
	eN = oA
	goto bx
by:
	if jg != 0 {
		gY = jf
		gZ = gQ
		g0 = aK
		hB = cj
		hC = jy
		g1 = b9
		goto u
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_wrap_i64(c7)<<4)))
	jh = base.B2i32(m1 == 0)
	aL = m1
	hz = 0
	goto bz
bA:
	if jh != 0 {
		eA = gQ
		eB = aK
		c8 = hz
		eC = b9
		goto i
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	sM = base.B2i32(m3 != 168)
	if m3 != 168 {
		gR = sM
		goto C
	}
	ji = m2 & 32
	if ji != 0 {
		gR = ji
		goto C
	}
	jz = 1
	cW = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	sN = *(*int32)(unsafe.Add(a, uint32(cV)+504))
	if cW == sN {
		eA = ji
		eB = aK
		c8 = jz
		eC = cW
		goto i
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cV)+500))
	sO = base.B2i32(jj < 2)
	if jj < 2 {
		gS = sO
		gT = aK
		hA = jz
		gU = cW
		goto l
	}
	jk = ez
	jl = jj - 1
	jA = jz
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(jk)))
	m4 = base.B2i32(cW == sP)
	if m4 == 0 {
		goto dp
	}
	eA = jl
	eB = m4
	c8 = int64(1) << (uint(jA) % 64)
	eC = cW
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 1462
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = 1463
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 0
	sQ = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+36)) = uint16(sQ)
	jn = ar + 16
	gV = gS
	gW = gT
	jC = hA
	gX = gU
	goto bB
C:
	if m2&8454144 != 0 {
		gS = gR
		gT = aK
		hA = hz
		gU = b9
		goto l
	}
	m.StepsLeft = b - 1
	jB = Fn3446(m, ey, aL)
	a = m.M
	b = m.StepsLeft
	if jB != 0 {
		eA = gR
		eB = aK
		c8 = jB
		eC = b9
		goto i
	}
	gS = gR
	gT = aK
	hA = jB
	gU = b9
	goto l
dp:
	oC = jA + 1
	jm = jl - 1
	m5 = 0
	m6 = base.B2i32(jm == m5)
	if m6 == m5 {
		jk = jk + 4
		jl = jm
		jA = oC
		goto do
	}
	gS = jm
	gT = m6
	hA = oC
	gU = cW
	goto l
bC:
	m.StepsLeft = b - 1
	sS = Fn2517(m, jn, aL)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		aS = cV
		aT = gj
		aU = gk
		aV = gl
		aW = jn
		aX = gm
		aY = gn
		aZ = aL
		a0 = gV
		a1 = ar
		a2 = gW
		bz = c7
		a3 = ev
		a4 = gs
		bA = cj
		bB = jC
		a5 = gt
		a6 = gX
		a7 = gv
		a8 = gw
		a9 = gx
		ba = gy
		bC = hq
		bD = c6
		bb = ew
		bc = gA
		bE = eN
		bd = gB
		be = gC
		bF = hs
		bf = gD
		bg = gE
		bh = gF
		bi = ex
		bG = hx
		bH = hy
		bj = gG
		bk = gH
		bl = gI
		bI = hv
		bm = gJ
		bn = gK
		bJ = hw
		bo = gL
		bp = ey
		bq = gM
		br = gN
		bs = gO
		bt = gP
		bu = ez
		bv = 7
		goto c
	}
	goto bD
bE:
	oD = 0
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+36)))
	if sV == 0 {
		gY = aL
		gZ = gV
		g0 = gW
		hB = cj
		hC = oD
		g1 = gX
		goto u
	}
	oE = oD
	goto bF
bG:
	oF = 0
	if c8&hy == oF {
		goto dq
	}
	jD = oF
dr:
	oG = cj | jD
	oH = jD
	goto bH
dq:
	jD = eN
	goto dr
bI:
	hD = c7 + 1
	sY = base.B2i32(c6 != hD)
	if c6 != hD {
		m0 = sY
		jf = gY
		gQ = gZ
		aK = g0
		c7 = hD
		cj = hB
		oy = hC
		b9 = g1
		oz = eN
		goto bv
	}
	oI = hD
	goto bJ
bL:
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = jE
	goto bM
bO:
	jo = 0
	hH = *(*int64)(unsafe.Add(a, uint32(eD)+8))
	if uint64(eO) <= uint64(hH) {
		ca = jo
		cb = eD
		by = hH
		ck = hF
		cX = g2
		c9 = eO
		goto f
	}
	s1 = base.B2i32(uint64(hE) < uint64(hG))
	if uint64(hE) < uint64(hG) {
		n = nb
		B = nc
		G = nd
		H = ne
		ku = s1
		I = nf
		J = ng
		kv = jo
		hN = ni
		f = eD
		eS = nj
		jv = oN
		hO = nk
		eT = nl
		cc = hH
		g4 = oP
		aG = nm
		eU = nn
		au = no
		W = np
		eV = nq
		X = nr
		k = hE + 1
		l = hF
		Y = ns
		o = g2
		hP = nt
		g5 = oQ
		av = nu
		Z = nv
		g6 = oR
		aw = nw
		aa = nx
		ab = ny
		K = nz
		at = oS
		g7 = oT
		ax = nA
		ac = nB
		L = nC
		F = eO
		N = nD
		C = nE
		T = hG
		ad = nF
		ae = nG
		af = nH
		ag = nI
		ah = nJ
		O = nK
		ai = nL
		goto N
	}
	nM = jo
	oU = hH
	goto bP
bS:
	aQ = nO
	aR = jp
	goto d
bT:
	if jq == 0 {
		goto ds
	}
	jF = oY
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jF < 2 {
		goto du
	}
	oZ = -1
	jG = jF - 1
	if oX|oZ<<(uint(jG)%64) != oZ {
		jF = jG
		goto dt
	}
	nP = base.I32_wrap_i64(jG)
	goto bU
ds:
	aQ = 255
	aR = g3
	goto d
du:
	aQ = 0
	aR = g3
	goto d
bV:
	m.G0 = aR + 112
	m.StepsLeft = b
	return base.I32_extend8_s(aQ)
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, iL, iM, iN, iO, iP, P, iQ, iR, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, a6, bB, b5, ff, dE, fg, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, i8, i9, ja, jb, jc int32
	var jd, je, h, jf, jg, fh, b, dR, jh, ji, b6, jj, fi, fj, jk, jl int32
	var e, jm, jn, fk, fl, b7, fm, jo, fn, fo, f, i, fp, j, k, l int32
	var n, o, p, L, N, dS, fq, dT, fr, g, jp, dU, b8, fs, ft, dV int32
	var aT, a7, W, jq, fu, jr, js, dW, dX, jt, dY, ju, jv, fv, dZ, d int32
	var jw, jx, b9, jy, ca, jz, fw, cb, jA, d0, a8, fx, fy, fz, fA, d1 int32
	var fB, fC, fD, d2, fE, fF, jB, bC, fG, jC, cc, cd, jD, bD, jE, fH int32
	var jF, jG, d3, jH, fI, ce, jI, cf, jJ, jK, jL, aE, cg, jM, jN, fJ int32
	var jO, jP, d4, jQ, ch, jR, bE, jS, fK, jT, jU, jV, jW, jX, ci, jY int32
	var jZ, j0, j1, aU, d5, a9, d6, j2, j3, j4, j5, j6, j7, j8, j9, fL int32
	var ka, kb, fM, kc, kd, ke, kf, kg, kh, ki, kj, kk, cj, kl, km, kn int32
	var ko, kp, fN, kq, fO, fP, fQ, fR, fS, bF, kr, ck, ks, bG, kt, fT int32
	var fU, ku, kv, kw, kx, ky, cl, kz, kA, kB, kC, aV, d7, ba, d8, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, fV, kL, kM, fW, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, cm, kW, kX, kY, kZ, k0, fX, k1, fY, k2, fZ, k3 int32
	var q, f0, k4, k5, d9, k6, bH, f1, f2, f3, ea, k7, k8, f4, k9, cn int32
	var bI, la, bJ, lb, f5, lc, ld, le, lf, lg, co, lh, li, lj, lk, aW int32
	var eb, bb, ec, ll, lm, ln, lo, lp, lq, lr, ls, f6, lt, lu, f7, lv int32
	var lw, lx, ly, lz, lA, lB, lC, lD, cp, lE, lF, lG, lH, lI, f8, lJ int32
	var f9, ga, gb, gc, aF, lK, lL, cq, lM, lN, gd, lO, cr, lP, bK, lQ int32
	var ge, lR, lS, lT, lU, lV, cs, lW, lX, lY, lZ, aX, ed, bc, ee, l3 int32
	var l4, l5, l6, l7, l8, l9, ma, gf, mb, mc, gg, md, me, mf, mg, mh int32
	var mi, mj, mk, ml, ct, mm, mn, mo, mp, mq, gh, mr, gi, gj, cu, ms int32
	var mt, cv, mu, bL, mv, gk, mw, mx, my, mz, mA, cw, mB, mC, mD, mE int32
	var aY, ef, bd, eg, mF, mG, mH, mI, mJ, mK, mL, mM, gl, mN, mO, gm int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, cx, mY, mZ, m0, m1, m2, gn int32
	var m3, gp, gq, gr, gs, gt, gu, cy, m4, cz, m5, bM, m6, gv, m7, m8 int32
	var m9, na, nb, cA, nc, nd, ne, nf, aZ, eh, be, ei, ng, nh, ni, nj int32
	var nk, nl, nm, nn, gw, no, np, gx, nq, nr, ns, nt, nu, nv, nw, nx int32
	var ny, cB, nz, nA, nB, nC, nD, gy, nE, gz, nF, gA, nG, au, aP, av int32
	var nH, nI, nJ, nK, Y, nL, aG, nM, nN, cC, nO, gB, nP, nQ, gC, nR int32
	var nS, cD, nT, nU, cE, nV, nW, nX, ej, nY, nZ, n0, n1, n2, gD, gE int32
	var gF, cF, n3, n4, bN, n5, n6, n7, bO, cG, n8, gG, n9, oa, ob, oc int32
	var od, gH, oe, of, bf, ek, og, oh, oi, oj, ok, ol, om, el, on, oo int32
	var gI, op, bP, gJ, gK, oq, gL, or, os, ot, ou, ov, em, ow, gM, ox int32
	var ar, en, oy, oz, oA, oB, gN, oC, gO, eo, oD, gP, oE, oF, gQ, gR int32
	var bQ, oG, gS, gT, gU, gV, oH, oI, oJ, oK, oL, oM, gW, oN, oO, oP int32
	var oQ, oR, gX, gY, gZ, g0, g1, g2, oS, oT, Z, aa, aH, ab, as, ak int32
	var oU, cH, oV, bR, oW, ep, oX, oY, oZ, o0, o1, eq, o2, o3, o4, bg int32
	var er, es, o5, o6, o7, o8, o9, pa, pb, pc, g3, g4, pd, pe, g5, pf int32
	var pg, ph, pi, pj, pk, pl, pm, et, pn, po, pp, pq, pr, g6, ps, g7 int32
	var pt, g8, pu, g9, ha, hb, eu, pv, pw, px, cI, py, hc, pz, pA, cJ int32
	var pB, pC, cK, pD, pE, cL, hd, pF, bh, cM, pG, pH, cN, pI, pJ, pK int32
	var ev, pL, pM, pN, pO, pP, he, hf, hg, pQ, pR, cO, pS, pT, ew, ex int32
	var pU, pV, O, R, hh, ey, ac, S, pW, pX, aI, pY, cP, pZ, cQ, p0 int32
	var p1, cR, p2, p3, p4, hi, p5, cS, p6, hj, p7, p8, p9, cT, qa, qb int32
	var cU, hk, qc, cV, bi, qd, qe, cW, qf, qg, qh, ez, qi, qj, qk, ql int32
	var qm, hl, hm, hn, eA, qn, qo, cX, qp, qq, eB, eC, cY, qr, cZ, qs int32
	var qt, ho, qu, bS, c0, aQ, qv, qw, qx, qy, hp, qz, c1, qA, qB, hq int32
	var eD, hr, bj, qC, c2, qD, qE, eE, hs, qF, bT, eF, qG, bU, qH, ht int32
	var qI, qJ, qK, qL, qM, eG, qN, qO, qP, bk, eH, eI, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, hu, hv, qY, qZ, hw, q0, q1, q2, q3, q4, q5, q6 int32
	var q7, eJ, q8, q9, ra, rb, rc, eK, rd, re, bl, c3, rf, c4, rg, rh int32
	var ri, eL, rj, hx, c5, aw, rk, bm, rl, c6, rm, rn, eM, hy, ro, bV int32
	var eN, rp, bW, rq, hz, rr, rs, rt, ru, rv, eO, rw, rx, ry, bn, eP int32
	var eQ, rz, rA, rB, rC, rD, rE, rF, rG, hA, hB, rH, rI, hC, rJ, rK int32
	var rL, rM, rN, rO, rP, rQ, eR, rR, rS, rT, rU, rV, eS, rW, rX, a0 int32
	var c7, rY, rZ, bX, r0, hD, r1, r2, r3, r4, r5, c8, r6, r7, r8, r9 int32
	var a1, eT, bo, eU, sa, sb, sc, sd, se, sf, sg, sh, hE, si, sj, hF int32
	var sk, sl, sm, sn, so, sp, sq, sr, ss, c9, st, su, sv, sw, sx, da int32
	var bY, sy, sz, sA, hG, hH, sB, hI, sC, hJ, hK, hL, al, a2, am, sD int32
	var db, hM, bp, bq, sE, dc, sF, bZ, sG, hN, sH, sI, sJ, sK, sL, eV int32
	var sM, sN, sO, br, eW, eX, sP, sQ, sR, sS, sT, sU, sV, sW, hO, hP int32
	var sX, sY, hQ, sZ, s0, s1, s2, s3, s4, s5, s6, eY, s7, s8, s9, ta int32
	var tb, hR, tc, td, hS, te, hT, hU, tf, b0, tg, hV, th, ti, dd, tj int32
	var tk, hW, hX, hY, at, ad, ae, an, V, af, ag, tl, tm, b1, tn, to int32
	var de, tp, df, bs, tq, tr, dg, ts, tt, tu, eZ, tv, tw, tx, ty, tz int32
	var hZ, h0, h1, e0, tA, tB, dh, tC, tD, e1, e2, e3, tE, tF, tG, tH int32
	var tI, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, tJ, tK, tL, tM, tN, tO, Q, tP, tQ, tR int32
	var e4, tS, tT, tU, e5, e6, e7, aJ, ax, ay, h2, tV, h3, e8, h4, h5 int64
	var h6, bt, di, h7, dj, tW, tX, tY, a3, a4, h8, b2, tZ, t0, h9, aR int64
	var az, aA, t1, ia, t2, ib, t3, t4, t5, ic, id, ie, bu, bv, ig, b3 int64
	var t6, t7, ih, aB, aC, aD, ii, ij, ik, aK, aL, ah, il, im, bw, dk int64
	var in, io, ip, b4, t8, iq, ir, dl, e9, is, dm, fa, aS, X, T, fb int64
	var it, dn, do, bx, iu, iv, aM, iw, dp, ix, iy, iz, by, bz, dq, bA int64
	var iA, aN, iB, dr, iC, iD, iE, ds, dt, fc, du, dv, dw, dx, dy, t9 int64
	var dz, dA, dB, fd, iF, iG, ua, iH, iI, aO, ao, ap, iJ, ub, a5, iK int64
	var aq, ai, aj, dC, dD, fe, I, J, K int64
	_, _, _, _, _, _, _, _ = nZ, n1, pM, pO, qj, ql, tw, ty
	U = 0
	e4 = 0
	iL = m.G1
	if iL == 2 {
		goto B
	}
	a6 = l0
	bB = l1
	b5 = l2
	ff = U
	dE = U
	fg = U
	dF = U
	e5 = e4
	dG = U
	e6 = e4
	dH = U
	dI = U
	e7 = e4
	dJ = U
	dK = U
	dL = U
	dM = U
	dN = U
	dO = U
	dP = U
	dQ = U
C:
	i8 = m.G1
	if i8 == 2 {
		goto D
	}
	h = U
E:
	jf = m.G1
	if jf == 0 {
		goto F
	}
	b = ff
	dR = fg
G:
	jh = m.G1
	if jh == 0 {
		goto H
	}
	b6 = dR
I:
	jj = m.G1
	fi = 0
	if base.B2i32(jj == fi)|base.B2i32(h == fi) != 0 {
		goto J
	}
	e = dH
K:
	jm = m.G1
	if jm == 0 {
		goto L
	}
	fo = b6
	f = dI
	i = dJ
	fp = dK
	j = dL
	k = dM
	l = dN
	n = dO
	o = dP
	p = dQ
M:
	L = a6
	N = bB
	dS = dE
	fq = fo
	dT = dF
	aJ = e5
	fr = dG
	ax = e6
	ay = e7
	g = fp
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jp = m.G1
	if jp == 0 {
		goto O
	}
	dV = dS
	aT = fq
	a7 = dT
	W = fr
P:
	jq = m.G1
	if jq == 0 {
		goto Q
	}
	dX = dV
R:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	fv = aT
T:
	dZ = dX
	d = fv
U:
	jw = m.G1
	if jw == 0 {
		goto V
	}
	cc = dZ
	cd = a7
W:
	jD = m.G1
	if jD == 0 {
		goto X
	}
	bD = cc
Y:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 2) != 0 {
		goto Z
	}
	d3 = cd
aa:
	jH = m.G1
	if jH == 0 {
		O = L
		R = N
		hh = bD
		ey = d
		ac = d3
		aS = aJ
		S = W
		X = ax
		T = ay
		goto ab
	}
	fI = bD
	ce = d3
ac:
	jI = m.G1
	if jI != 0 {
		goto ad
	}
	cf = base.B2i32(n == 0)
ae:
	jJ = m.G1
	if jJ == 0 {
		goto af
	}
	aE = cf
	cg = ce
	e8 = aJ
ag:
	jM = m.G1
	if jM == 0 {
		goto ah
	}
	d4 = cg
	bt = ax
	di = ay
ai:
	jQ = m.G1
	if jQ == 0 {
		goto aj
	}
	ch = d4
	dj = e8
ak:
	jR = m.G1
	if jR == 0 {
		goto al
	}
	bE = ch
am:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(h == 3) != 0 {
		goto an
	}
ao:
	kp = m.G1
	if kp == 0 {
		goto ap
	}
	fN = bE
aq:
	kq = m.G1
	if kq == 0 {
		goto ar
	}
	fS = fN
as:
	bF = fS
	a3 = dj
	a4 = di
l:
	kr = m.G1
	if kr == 0 {
		goto at
	}
	ck = aE
	b2 = bt
au:
	ks = m.G1
	if ks == 0 {
		goto av
	}
	bG = ck
aw:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 4) != 0 {
		goto ax
	}
ay:
	k0 = m.G1
	if k0 == 0 {
		Z = L
		aa = N
		aH = bG
		ab = d
		as = bF
		aK = a3
		ak = W
		aL = b2
		ah = a4
		goto c
	}
	fX = bG
az:
	k1 = m.G1
	if k1 == 0 {
		goto aA
	}
	q = fX
	f0 = bF
	aR = a3
	az = b2
	aA = a4
aB:
	k4 = m.G1
	if k4 == 0 {
		goto aC
	}
	d9 = f0
aD:
	k6 = m.G1
	if k6 == 0 {
		goto aE
	}
	cn = d9
	bI = W
aF:
	la = m.G1
	if la == 0 {
		goto aG
	}
	bJ = cn
aH:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
aJ:
	lI = m.G1
	if lI == 0 {
		Z = L
		aa = N
		aH = q
		ab = d
		as = bJ
		aK = aR
		ak = bI
		aL = az
		ah = aA
		goto c
	}
	f8 = bJ
aK:
	lJ = m.G1
	if lJ == 0 {
		goto aL
	}
	gc = f8
	aF = bI
aM:
	lK = m.G1
	if lK == 0 {
		goto aN
	}
	cq = gc
aO:
	lM = m.G1
	if lM == 0 {
		goto aP
	}
	cr = cq
aQ:
	lP = m.G1
	if lP == 0 {
		goto aR
	}
	bK = cr
aS:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(h == 6) != 0 {
		goto aT
	}
aU:
	mq = m.G1
	if mq == 0 {
		Z = L
		aa = N
		aH = q
		ab = d
		as = bK
		aK = aR
		ak = aF
		aL = az
		ah = aA
		goto c
	}
	gh = bK
aV:
	mr = m.G1
	if mr == 0 {
		goto aW
	}
	cu = gh
h:
	ms = m.G1
	if ms == 0 {
		goto aX
	}
	cv = cu
aY:
	mu = m.G1
	if mu == 0 {
		goto aZ
	}
	bL = cv
a0:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(h == 7) != 0 {
		goto a1
	}
a2:
	m2 = m.G1
	if m2 == 0 {
		goto a3
	}
	gn = bL
a4:
	m3 = m.G1
	if m3 != 0 {
		goto a5
	}
	gp = 0
	gq = base.B2i32(q == gp)
	if gq == gp {
		goto a6
	}
a7:
	gr = q + 2
	ic = base.I64_extend_i32_u(gr)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ic
	gs = gr
	gt = gq
	id = ic
	ie = 100
a8:
	gu = gs
	cy = gt
	bu = id
	bv = ie
a9:
	m4 = m.G1
	if m4 == 0 {
		goto ba
	}
	cz = gu
	b3 = aA
bb:
	m5 = m.G1
	if m5 == 0 {
		goto bc
	}
	bM = cz
bd:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(h == 8) != 0 {
		goto be
	}
bf:
	nD = m.G1
	if nD == 0 {
		Z = L
		aa = N
		aH = bM
		ab = d
		as = cy
		aK = bu
		ak = aF
		aL = bv
		ah = b3
		goto c
	}
	gy = bM
bg:
	nE = m.G1
	if nE == 0 {
		goto bh
	}
	au = gy
	aP = cy
	aB = bu
	av = aF
	aC = bv
	aD = b3
bi:
	nH = m.G1
	if nH == 0 {
		goto bj
	}
bk:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(h == 9) != 0 {
		goto bl
	}
	Y = d
bm:
	nL = m.G1
	if nL == 0 {
		goto bn
	}
	aG = N
bo:
	nM = m.G1
	if nM == 0 {
		goto bp
	}
	cC = L
bq:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(h == 10) != 0 {
		goto br
	}
	gC = cC
bs:
	nR = m.G1
	if nR == 0 {
		goto bt
	}
	cD = gC
bu:
	nT = m.G1
	if nT == 0 {
		goto bv
	}
	cE = cD
bw:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(h == 11) != 0 {
		goto bx
	}
	ej = aP
by:
	nY = m.G1
	if nY == 0 {
		goto bz
	}
	gE = cE
bA:
	gF = gE
	cF = ej
bB:
	n3 = m.G1
	if n3 == 0 {
		goto bC
	}
	bN = gF
bD:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(h == 12) != 0 {
		goto bE
	}
bF:
	n7 = m.G1
	if n7 == 0 {
		at = bN
		ad = aG
		ae = au
		an = Y
		V = cF
		aq = aB
		af = av
		ai = aC
		aj = aD
		ag = g
		goto b
	}
	bO = bN
	cG = cF
bG:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(h == 13) != 0 {
		goto bH
	}
bI:
	oR = m.G1
	if oR == 0 {
		at = bO
		ad = aG
		ae = au
		an = Y
		V = cG
		aq = aB
		af = av
		ai = aC
		aj = aD
		ag = g
		goto b
	}
	gX = bO
	gY = aG
	gZ = au
	g0 = Y
	g1 = cG
	ii = aB
	g2 = av
	ij = aC
	ik = aD
bJ:
	oS = m.G1
	if oS == 0 {
		goto bK
	}
bL:
	Z = gX
	aa = gY
	aH = gZ
	ab = g0
	as = g1
	aK = ii
	ak = g2
	aL = ij
	ah = ik
c:
	oU = m.G1
	if oU == 0 {
		goto bM
	}
	cH = aH
	bw = aK
	dk = aL
bN:
	oV = m.G1
	if oV == 0 {
		goto bO
	}
	bR = cH
bP:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(h == 14) != 0 {
		goto bQ
	}
bR:
	pr = m.G1
	if pr == 0 {
		hb = bR
		eu = as
		b4 = dk
		goto bS
	}
	g6 = bR
bT:
	ps = m.G1
	if ps == 0 {
		goto bU
	}
	g9 = g6
	ha = as
	ip = dk
bV:
	hb = g9
	eu = ha
	b4 = ip
bS:
	pv = m.G1
	if pv == 0 {
		goto bW
	}
	cI = hb
	dl = bw
bX:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(h == 15) != 0 {
		goto bY
	}
	cJ = eu
bZ:
	pB = m.G1
	if pB == 0 {
		goto b0
	}
	cK = cI
b1:
	pD = m.G1
	if pD == 0 {
		goto b2
	}
	bh = cK
	dm = dl
	cM = ak
b3:
	pG = m.G1
	if pG == 0 {
		goto b4
	}
	cN = cM
b5:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(h == 16) != 0 {
		goto b6
	}
	ev = cN
b7:
	pL = m.G1
	if pL == 0 {
		goto b8
	}
	hf = ev
b9:
	hg = hf
ca:
	pQ = m.G1
	if pQ == 0 {
		goto cb
	}
	cO = hg
cc:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(h == 17) != 0 {
		goto cd
	}
ce:
	ew = bh
	fa = dm
	ex = cO
m:
	pU = m.G1
	if pU == 0 {
		goto cf
	}
cg:
	O = Z
	R = aa
	hh = ew
	ey = ab
	ac = cJ
	aS = fa
	S = ex
	X = b4
	T = ah
ab:
	pW = m.G1
	if pW == 0 {
		goto ch
	}
	aI = hh
ci:
	pY = m.G1
	if pY == 0 {
		goto cj
	}
	cP = ey
ck:
	pZ = m.G1
	if pZ == 0 {
		goto cl
	}
	cQ = cP
cm:
	p0 = m.G1
	if p0 == 0 {
		goto cn
	}
	cR = cQ
co:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(h == 18) != 0 {
		goto cp
	}
	hi = cR
cq:
	p5 = m.G1
	if p5 != 0 {
		goto cr
	}
	cS = b + 16
cs:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(h == 19) != 0 {
		goto ct
	}
cu:
	p8 = m.G1
	if p8 == 0 {
		goto cv
	}
	cT = cS
cw:
	qa = m.G1
	if qa == 0 {
		goto cx
	}
	cV = aI
	bi = cT
	dn = aS
cy:
	qd = m.G1
	if qd == 0 {
		goto cz
	}
	cW = cV
cA:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(h == 20) != 0 {
		goto cB
	}
	ez = ac
cC:
	qi = m.G1
	if qi == 0 {
		goto cD
	}
	hm = cW
cE:
	hn = hm
	eA = ez
cF:
	qn = m.G1
	if qn == 0 {
		goto cG
	}
	cX = hn
cH:
	qp = m.G1
	if base.B2i32(qp == 0)|base.B2i32(h == 21) != 0 {
		goto cI
	}
cJ:
	eB = cX
	eC = bi
	cY = eA
	do = dn
n:
	qr = m.G1
	if qr == 0 {
		goto cK
	}
	bS = eB
	c0 = eC
	aQ = cY
	bx = do
cL:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(h == 22) != 0 {
		goto cM
	}
cN:
	qx = m.G1
	if qx == 0 {
		goto cO
	}
	eD = bS
	hr = c0
	bj = aQ
	iu = bx
cP:
	qC = m.G1
	if qC == 0 {
		goto cQ
	}
	c2 = hr
	aM = iu
cR:
	qD = m.G1
	if qD == 0 {
		goto cS
	}
	bT = eD
	eF = c2
	dp = X
cT:
	qG = m.G1
	if qG == 0 {
		goto cU
	}
	bU = eF
cV:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(h == 23) != 0 {
		goto cW
	}
cX:
	rc = m.G1
	if rc == 0 {
		bl = bT
		c3 = bU
		by = aM
		bz = dp
		goto i
	}
	eK = bU
cY:
	rd = m.G1
	if rd == 0 {
		goto cZ
	}
	iz = aM
c0:
	bl = bT
	c3 = eK
	by = iz
	bz = dp
i:
	rf = m.G1
	if rf != 0 {
		goto c1
	}
	c4 = b + 16
c2:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(h == 24) != 0 {
		goto c3
	}
	eL = c4
c4:
	rj = m.G1
	if rj == 0 {
		al = bl
		a2 = eL
		am = bj
		aO = by
		ao = bz
		ap = T
		goto d
	}
	hx = bl
	c5 = eL
	aw = bj
	dq = by
	bA = bz
c5:
	rk = m.G1
	if rk != 0 {
		goto c6
	}
	bm = base.B2i32(aw != -2)
c7:
	rl = m.G1
	if rl == 0 {
		goto c8
	}
	c6 = c5
	aN = dq
c9:
	rm = m.G1
	if rm == 0 {
		goto da
	}
	bV = bm
	eN = c6
	dr = bA
db:
	rp = m.G1
	if rp == 0 {
		goto dc
	}
	bW = eN
dd:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(h == 25) != 0 {
		goto de
	}
df:
	rV = m.G1
	if rV == 0 {
		a0 = bV
		c7 = bW
		ds = aN
		dt = dr
		goto j
	}
	eS = bW
dg:
	rW = m.G1
	if rW == 0 {
		goto dh
	}
	iE = aN
di:
	a0 = bV
	c7 = eS
	ds = iE
	dt = dr
j:
	rY = m.G1
	if rY == 0 {
		goto dj
	}
	bX = c7
	dw = ds
	dx = dt
	dy = T
dk:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(h == 26) != 0 {
		goto dl
	}
dm:
	sx = m.G1
	if sx == 0 {
		al = a0
		a2 = bX
		am = aw
		aO = dw
		ao = dx
		ap = dy
		goto d
	}
	da = a0
	bY = bX
	dz = dw
	dA = dx
	dB = dy
dn:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(h == 27) != 0 {
		goto do
	}
dp:
	sA = m.G1
	if sA == 0 {
		at = O
		ad = R
		ae = da
		an = bY
		V = aw
		aq = dz
		af = S
		ai = dA
		aj = dB
		ag = g
		goto b
	}
	hG = da
	hH = bY
	fd = dz
	iF = dA
	iG = dB
dq:
	sB = m.G1
	if sB == 0 {
		goto dr
	}
	hK = hG
	hL = hH
	iI = fd
ds:
	al = hK
	a2 = hL
	am = aw
	aO = iI
	ao = iF
	ap = iG
d:
	sD = m.G1
	if sD == 0 {
		goto dt
	}
	bp = a2
	bq = g
du:
	sE = m.G1
	if sE == 0 {
		goto dv
	}
	dc = R
	a5 = aO
dw:
	sF = m.G1
	if sF == 0 {
		goto dx
	}
	bZ = dc
dy:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(h == 28) != 0 {
		goto dz
	}
dA:
	tb = m.G1
	if tb == 0 {
		hU = bZ
		goto dB
	}
	hR = bZ
dC:
	tc = m.G1
	if tc == 0 {
		goto dD
	}
	hT = hR
dE:
	hU = hT
dB:
	tf = m.G1
	if tf != 0 {
		goto dF
	}
	b0 = b + 16
dG:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(h == 29) != 0 {
		goto dH
	}
dI:
	ti = m.G1
	if ti == 0 {
		goto dJ
	}
	hX = O
	hY = bp
dK:
	at = hX
	ad = b0
	ae = al
	an = hY
	V = am
	aq = a5
	af = S
	ai = ao
	aj = ap
	ag = bq
b:
	tl = m.G1
	if tl == 0 {
		goto dL
	}
	b1 = at
dM:
	tn = m.G1
	if tn == 0 {
		goto dN
	}
	df = b1
	bs = an
	dD = aq
dO:
	tq = m.G1
	if tq == 0 {
		goto dP
	}
	dg = df
dQ:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(h == 30) != 0 {
		goto dR
	}
	eZ = V
dS:
	tv = m.G1
	if tv == 0 {
		goto dT
	}
	h0 = dg
dU:
	h1 = h0
	e0 = eZ
dV:
	tA = m.G1
	if tA == 0 {
		goto dW
	}
	dh = h1
dX:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(h == 31) != 0 {
		goto dY
	}
dZ:
	e1 = dh
	e2 = bs
	e3 = e0
	fe = dD
o:
	tE = m.G1
	if tE == 0 {
		goto d0
	}
d1:
	tG = m.G1
	if base.B2i32(tG == 0)|base.B2i32(h == 32) != 0 {
		goto d2
	}
k:
	tI = m.G1
	if tI == 0 {
		goto d3
	}
d4:
	m.StepsLeft = c
	return
B:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 96
	iP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(P)))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(P)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(P)+24))
	tS = *(*int64)(unsafe.Add(a, uint32(P)+28))
	iW = *(*int32)(unsafe.Add(a, uint32(P)+36))
	tT = *(*int64)(unsafe.Add(a, uint32(P)+40))
	iX = *(*int32)(unsafe.Add(a, uint32(P)+48))
	iY = *(*int32)(unsafe.Add(a, uint32(P)+52))
	tU = *(*int64)(unsafe.Add(a, uint32(P)+56))
	iZ = *(*int32)(unsafe.Add(a, uint32(P)+64))
	i0 = *(*int32)(unsafe.Add(a, uint32(P)+68))
	i1 = *(*int32)(unsafe.Add(a, uint32(P)+72))
	i2 = *(*int32)(unsafe.Add(a, uint32(P)+76))
	i3 = *(*int32)(unsafe.Add(a, uint32(P)+80))
	i4 = *(*int32)(unsafe.Add(a, uint32(P)+84))
	i5 = *(*int32)(unsafe.Add(a, uint32(P)+88))
	i6 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	i7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a6 = iQ
	bB = i7
	b5 = iR
	ff = iS
	dE = iT
	fg = iU
	dF = iV
	e5 = tS
	dG = iW
	e6 = tT
	dH = iX
	dI = iY
	e7 = tU
	dJ = iZ
	dK = i0
	dL = i1
	dM = i2
	dN = i3
	dO = i4
	dP = i5
	dQ = i6
	goto C
a:
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = H
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 4
	tO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(Q)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(Q)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(Q)+92)) = G
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 96
	m.StepsLeft = c
	return
D:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	h = je
	goto E
F:
	jg = m.G0
	fh = jg - 144
	m.G0 = fh
	b = fh
	dR = base.B2i32(bB < 2)
	goto G
H:
	if dR != 0 {
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = ji
	goto I
J:
	fj = 0
	m.StepsLeft = c - 1
	jk = Fn3641(m, a6, b6, fj)
	a = m.M
	c = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		r = a6
		s = bB
		t = dE
		u = b6
		v = dF
		I = e5
		w = dG
		J = e6
		x = dH
		y = dI
		K = e7
		z = dJ
		A = dK
		B = dL
		C = dM
		D = dN
		E = dO
		F = dP
		G = dQ
		H = fj
		goto a
	}
	e = jk
	goto K
L:
	if e == 0 {
		goto k
	}
	jn = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(jn)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	fk = b + 42
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	fl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	fm = base.B2i32(bB == 2)
	if fm == 0 {
		goto d5
	}
d6:
	fn = 1
	fo = fl
	f = fk
	i = b7
	fp = fn
	j = fm
	k = b7 & 18
	l = b7 & fn
	n = b7 & 3
	o = b + 43
	p = b + 44
	goto M
d5:
	jo = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	goto d6
O:
	dU = g<<2 + b5
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if b8 == 0 {
		at = L
		ad = N
		ae = dS
		an = b8
		V = dT
		aq = aJ
		af = dU
		ai = ax
		aj = ay
		ag = g
		goto b
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+16)))
	ft = 514
	dV = base.B2i32(fs&ft != ft)
	aT = b8
	a7 = fs
	W = dU
	goto P
Q:
	if dV != 0 {
		goto d7
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+18)))
	jr = base.B2i32(fu != 1)
	if fu == 1 {
		js = *(*int32)(unsafe.Add(a, uint32(aT)+8))
		dZ = jr
		d = js
		goto U
	}
d7:
	dW = a7 & 1
	if dW != 0 {
		at = L
		ad = N
		ae = dW
		an = aT
		V = a7
		aq = aJ
		af = W
		ai = ax
		aj = ay
		ag = g
		goto b
	}
	dX = dW
	goto R
S:
	dY = 1
	m.StepsLeft = c - 1
	ju = Fn2311(m, aT, dY)
	a = m.M
	c = m.StepsLeft
	jv = m.G1
	if jv == dY {
		r = L
		s = N
		t = dX
		u = aT
		v = a7
		I = aJ
		w = W
		J = ax
		x = e
		y = f
		K = ay
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = dY
		goto a
	}
	fv = ju
	goto T
V:
	if d == 0 {
		at = L
		ad = N
		ae = dZ
		an = d
		V = a7
		aq = aJ
		af = W
		ai = ax
		aj = ay
		ag = g
		goto b
	}
	if d&3 == 0 {
		a8 = d
		goto f
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jx == 0 {
		goto d8
	}
	b9 = d + 1
	if b9&3 == 0 {
		a8 = b9
		goto f
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if jy == 0 {
		bC = b9
		goto g
	}
	ca = d + 2
	if ca&3 == 0 {
		a8 = ca
		goto f
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if jz == 0 {
		bC = ca
		goto g
	}
	fw = 3
	cb = d + fw
	if cb&fw == 0 {
		a8 = cb
		goto f
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if jA == 0 {
		bC = cb
		goto g
	}
	d0 = d + 4
	if d0&3 != 0 {
		bC = d0
		goto g
	}
	a8 = d0
f:
	fx = a8 - 5
	fy = a8 - 4
d9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fz = 4
	fA = fx + fz
	d1 = fy + fz
	fB = *(*int32)(unsafe.Add(a, uint32(d1)))
	fC = -2139062144
	if (16843008-fB|fB)&fC == fC {
		fx = fA
		fy = d1
		goto d9
	}
	fD = fA
	d2 = d1
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fE = 1
	fF = fD + fE
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if jB != 0 {
		fD = fF
		d2 = d2 + fE
		goto ea
	}
	bC = fF
g:
	fG = bC - d
eb:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cc = base.B2i32(jC != 36)
	cd = fG
	goto W
d8:
	fG = 0
	goto eb
X:
	if cc != 0 {
		fI = cc
		ce = cd
		goto ac
	}
	bD = d + 1
	goto Y
Z:
	fH = 0
	m.StepsLeft = c - 1
	jF = Fn2954(m, e, fH, bD, fH)
	a = m.M
	c = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		r = L
		s = N
		t = bD
		u = d
		v = cd
		I = aJ
		w = W
		J = ax
		x = e
		y = f
		K = ay
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 2
		goto a
	}
	d3 = jF
	goto aa
ad:
	cf = fI
	goto ae
af:
	if cf != 0 {
		au = cf
		aP = ce
		aB = aJ
		av = W
		aC = ax
		aD = ay
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	jK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(jK)
	h2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	jL = *(*int32)(unsafe.Add(a, uint32(W)))
	tV = int64(*(*uint16)(unsafe.Add(a, uint32(jL)+16)))
	h3 = int64(1) << (uint(tV) % 64) & 1347440720
	aE = ce & 1073741823
	cg = base.B2i32(h3 == h2)
	e8 = h3
	goto ag
ah:
	if cg != 0 {
		q = aE
		f0 = cg
		aR = e8
		az = ax
		aA = ay
		goto aB
	}
	h4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h4
	jN = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(jN)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	jO = base.B2i32(fJ != 45)
	if fJ != 45 {
		goto ec
	}
	h5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h5
	jP = 35
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(jP)
	h6 = h5
ed:
	d4 = jO
	bt = h6
	di = 100
	goto ai
ec:
	h6 = h4
	goto ed
aj:
	if aE != 0 {
		h7 = bt + base.I64_extend_i32_u(aE)
		ch = base.B2i32(uint64(h7) < 100)
		dj = h7
		goto ak
	}
	bF = d4
	a3 = bt
	a4 = di
	goto l
al:
	if ch != 0 {
		fN = ch
		goto aq
	}
	bE = b + 16
	goto am
an:
	fK = 0
	jT = m.G1
	if jT == 2 {
		goto ee
	}
	aU = bE
	d5 = d
	a9 = aE
	d6 = fK
ef:
	j2 = m.G1
	j3 = m.G1
	if j3 == 2 {
		goto eg
	}
	fL = fK
eh:
	if base.B2i32(j2 == 0)|base.B2i32(fL == 0) != 0 {
		goto ei
	}
	fM = d6
ej:
	kc = m.G1
	if kc|fM == 0 {
		goto ek
	}
p:
	ko = m.G1
	if ko == 1 {
		r = L
		s = N
		t = aE
		u = d
		v = bE
		I = dj
		w = W
		J = bt
		x = e
		y = f
		K = di
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 3
		goto a
	}
	goto ao
ee:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 16
	jX = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(ci)))
	jZ = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aU = jY
	d5 = jZ
	a9 = j0
	d6 = j1
	goto ef
el:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aU
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = d6
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 16
	goto p
eg:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	fL = j9
	goto eh
ei:
	m.StepsLeft = c - 1
	ka = Fn2982(m, aU, a9)
	a = m.M
	c = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto el
	}
	fM = ka
	goto ej
ek:
	if a9 != 0 {
		goto em
	}
en:
	tW = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = tW + base.I64_extend_i32_u(a9)
	goto p
em:
	kd = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	base.MemoryCopy(m, kd+ke, d5, a9)
	goto en
ap:
	tX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	tY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bF = bE
	a3 = tY
	a4 = tX
	goto l
ar:
	fO = 0
	fP = base.B2i32(aE == fO)
	if fP == fO {
		goto eo
	}
	fR = fP
ep:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dj
	fS = fR
	goto as
eo:
	fQ = f + base.I32_wrap_i64(bt)
	base.MemoryCopy(m, fQ, d, aE)
	fR = fQ
	goto ep
at:
	h8 = a3 + 2
	ck = base.B2i32(uint64(h8) < uint64(a4))
	b2 = h8
	goto au
av:
	if ck != 0 {
		fX = ck
		goto az
	}
	bG = b + 16
	goto aw
ax:
	fT = 2
	fU = 0
	ku = m.G1
	if ku == fT {
		goto eq
	}
	aV = bG
	d7 = 25304023
	ba = fT
	d8 = fU
er:
	kD = m.G1
	kE = m.G1
	if kE == 2 {
		goto es
	}
	fV = fU
et:
	if base.B2i32(kD == 0)|base.B2i32(fV == 0) != 0 {
		goto eu
	}
	fW = d8
ev:
	kN = m.G1
	if kN|fW == 0 {
		goto ew
	}
q:
	kZ = m.G1
	if kZ == 1 {
		r = L
		s = N
		t = bG
		u = d
		v = bF
		I = a3
		w = W
		J = b2
		x = e
		y = f
		K = a4
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 4
		goto a
	}
	goto ay
eq:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 16
	ky = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(cl)))
	kA = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aV = kz
	d7 = kA
	ba = kB
	d8 = kC
	goto er
ex:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aV
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = d8
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 16
	goto q
es:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	fV = kK
	goto et
eu:
	m.StepsLeft = c - 1
	kL = Fn2982(m, aV, ba)
	a = m.M
	c = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		goto ex
	}
	fW = kL
	goto ev
ew:
	if ba != 0 {
		goto ey
	}
ez:
	tZ = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = tZ + base.I64_extend_i32_u(ba)
	goto q
ey:
	kO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	base.MemoryCopy(m, kO+kP, d7, ba)
	goto ez
aA:
	fY = base.I32_wrap_i64(a3)
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fZ = fY + k2
	k3 = 93
	*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(k3)
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	h9 = t0 + 2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h9
	Z = L
	aa = N
	aH = fZ
	ab = d
	as = fY
	aK = h9
	ak = W
	aL = b2
	ah = a4
	goto c
aC:
	k5 = base.B2i32(q == 0)
	if q == 0 {
		gX = L
		gY = N
		gZ = q
		g0 = d
		g1 = k5
		ii = aR
		g2 = W
		ij = az
		ik = aA
		goto bJ
	}
	d9 = 0
	goto aD
aE:
	bH = d9
eA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bH))))
	if f1 != 95 {
		goto eB
	}
eC:
	ea = bH + 1
	k7 = base.B2i32(ea != q)
	if ea != q {
		bH = ea
		goto eA
	}
	f4 = k7
eD:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	k9 = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(k9)
	cn = base.B2i32(uint32(q) < 99)
	bI = f4
	goto aF
eE:
	k8 = base.B2i32(q != bH)
	if q != bH {
		gc = k8
		aF = f3
		goto aM
	}
	f4 = f3
	goto eD
eB:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[15]))))
	f3 = base.B2i32(f2&6 == 0)
	if f2&6 == 0 {
		goto eE
	}
	goto eC
aG:
	if cn != 0 {
		f8 = cn
		goto aK
	}
	bJ = b + 16
	goto aH
aI:
	f5 = 0
	lc = m.G1
	if lc == 2 {
		goto eF
	}
	aW = bJ
	eb = d
	bb = q
	ec = f5
eG:
	ll = m.G1
	lm = m.G1
	if lm == 2 {
		goto eH
	}
	f6 = f5
eI:
	if base.B2i32(ll == 0)|base.B2i32(f6 == 0) != 0 {
		goto eJ
	}
	f7 = ec
eK:
	lv = m.G1
	if lv|f7 == 0 {
		goto eL
	}
r:
	lH = m.G1
	if lH == 1 {
		r = L
		s = N
		t = q
		u = d
		v = bJ
		I = aR
		w = bI
		J = az
		x = e
		y = f
		K = aA
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 5
		goto a
	}
	goto aJ
eF:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 16
	lg = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(co)))
	li = *(*int32)(unsafe.Add(a, uint32(co)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(co)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aW = lh
	eb = li
	bb = lj
	ec = lk
	goto eG
eM:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aW
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = ec
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	goto r
eH:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	f6 = ls
	goto eI
eJ:
	m.StepsLeft = c - 1
	lt = Fn2982(m, aW, bb)
	a = m.M
	c = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		goto eM
	}
	f7 = lt
	goto eK
eL:
	if bb != 0 {
		goto eN
	}
eO:
	t1 = *(*int64)(unsafe.Add(a, uint32(aW)+16))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = t1 + base.I64_extend_i32_u(bb)
	goto r
eN:
	lw = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	base.MemoryCopy(m, lw+lx, eb, bb)
	goto eO
aL:
	f9 = 0
	ga = base.B2i32(q == f9)
	if ga == f9 {
		goto eP
	}
eQ:
	gb = q + 1
	ia = base.I64_extend_i32_u(gb)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ia
	Z = L
	aa = N
	aH = gb
	ab = d
	as = ga
	aK = ia
	ak = bI
	aL = az
	ah = aA
	goto c
eP:
	base.MemoryCopy(m, o, d, q)
	goto eQ
aN:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cq = base.B2i32(lL != 91)
	goto aO
aP:
	if cq != 0 {
		cu = cq
		goto h
	}
	lN = base.B2i32(uint32(q) < 3)
	if uint32(q) < 3 {
		cu = lN
		goto h
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(q+d-1))))
	lO = base.B2i32(gd != 93)
	if gd != 93 {
		cu = lO
		goto h
	}
	cr = base.B2i32(uint32(q) < 100)
	goto aQ
aR:
	if cr != 0 {
		gh = cr
		goto aV
	}
	bK = b + 16
	goto aS
aT:
	ge = 0
	lR = m.G1
	if lR == 2 {
		goto eR
	}
	aX = bK
	ed = d
	bc = q
	ee = ge
eS:
	l3 = m.G1
	l4 = m.G1
	if l4 == 2 {
		goto eT
	}
	gf = ge
eU:
	if base.B2i32(l3 == 0)|base.B2i32(gf == 0) != 0 {
		goto eV
	}
	gg = ee
eW:
	md = m.G1
	if md|gg == 0 {
		goto eX
	}
s:
	mp = m.G1
	if mp == 1 {
		r = L
		s = N
		t = q
		u = d
		v = bK
		I = aR
		w = aF
		J = az
		x = e
		y = f
		K = aA
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 6
		goto a
	}
	goto aU
eR:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 16
	lV = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(cs)))
	lX = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = lW
	ed = lX
	bc = lY
	ee = lZ
	goto eS
eY:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aX
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = ee
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 16
	goto s
eT:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 4
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	gf = ma
	goto eU
eV:
	m.StepsLeft = c - 1
	mb = Fn2982(m, aX, bc)
	a = m.M
	c = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		goto eY
	}
	gg = mb
	goto eW
eX:
	if bc != 0 {
		goto eZ
	}
e0:
	t2 = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = t2 + base.I64_extend_i32_u(bc)
	goto s
eZ:
	me = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	base.MemoryCopy(m, me+mf, ed, bc)
	goto e0
aW:
	gi = 0
	gj = base.B2i32(q == gi)
	if gj == gi {
		goto e1
	}
e2:
	ib = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ib
	Z = L
	aa = N
	aH = q
	ab = d
	as = gj
	aK = ib
	ak = aF
	aL = az
	ah = aA
	goto c
e1:
	base.MemoryCopy(m, f, d, q)
	goto e2
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 2
	mt = 8750
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(mt)
	cv = base.B2i32(uint32(q) < 98)
	goto aY
aZ:
	if cv != 0 {
		gn = cv
		goto a4
	}
	bL = b + 16
	goto a0
a1:
	gk = 0
	mw = m.G1
	if mw == 2 {
		goto e3
	}
	aY = bL
	ef = d
	bd = q
	eg = gk
e4:
	mF = m.G1
	mG = m.G1
	if mG == 2 {
		goto e5
	}
	gl = gk
e6:
	if base.B2i32(mF == 0)|base.B2i32(gl == 0) != 0 {
		goto e7
	}
	gm = eg
e8:
	mP = m.G1
	if mP|gm == 0 {
		goto e9
	}
t:
	m1 = m.G1
	if m1 == 1 {
		r = L
		s = N
		t = q
		u = d
		v = bL
		I = aR
		w = aF
		J = az
		x = e
		y = f
		K = aA
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 7
		goto a
	}
	goto a2
e3:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 16
	mA = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(cw)))
	mC = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aY = mB
	ef = mC
	bd = mD
	eg = mE
	goto e4
fa:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aY
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = eg
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 16
	goto t
e5:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	gl = mM
	goto e6
e7:
	m.StepsLeft = c - 1
	mN = Fn2982(m, aY, bd)
	a = m.M
	c = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		goto fa
	}
	gm = mN
	goto e8
e9:
	if bd != 0 {
		goto fb
	}
fc:
	t3 = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = t3 + base.I64_extend_i32_u(bd)
	goto t
fb:
	mQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	base.MemoryCopy(m, mQ+mR, ef, bd)
	goto fc
a3:
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gu = q
	cy = bL
	bu = t4
	bv = t5
	goto a9
a5:
	gs = q
	gt = gn
	id = aR
	ie = az
	goto a8
a6:
	base.MemoryCopy(m, p, d, q)
	goto a7
ba:
	ig = bu + 1
	cz = base.B2i32(uint64(ig) < uint64(bv))
	b3 = ig
	goto bb
bc:
	if cz != 0 {
		gy = cz
		goto bg
	}
	bM = b + 16
	goto bd
be:
	gv = 0
	m7 = m.G1
	if m7 == 2 {
		goto fd
	}
	aZ = bM
	eh = 25375246
	be = 1
	ei = gv
fe:
	ng = m.G1
	nh = m.G1
	if nh == 2 {
		goto ff
	}
	gw = gv
fg:
	if base.B2i32(ng == 0)|base.B2i32(gw == 0) != 0 {
		goto fh
	}
	gx = ei
fi:
	nq = m.G1
	if nq|gx == 0 {
		goto fj
	}
u:
	nC = m.G1
	if nC == 1 {
		r = L
		s = N
		t = bM
		u = d
		v = cy
		I = bu
		w = aF
		J = bv
		x = e
		y = f
		K = b3
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 8
		goto a
	}
	goto bf
fd:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 16
	nb = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(cA)))
	nd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aZ = nc
	eh = nd
	be = ne
	ei = nf
	goto fe
fk:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 4
	ny = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = ei
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 16
	goto u
ff:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	gw = nn
	goto fg
fh:
	m.StepsLeft = c - 1
	no = Fn2982(m, aZ, be)
	a = m.M
	c = m.StepsLeft
	np = m.G1
	if np == 1 {
		goto fk
	}
	gx = no
	goto fi
fj:
	if be != 0 {
		goto fl
	}
fm:
	t6 = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = t6 + base.I64_extend_i32_u(be)
	goto u
fl:
	nr = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	base.MemoryCopy(m, nr+ns, eh, be)
	goto fm
bh:
	gz = base.I32_wrap_i64(bu)
	nF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gA = gz + nF
	nG = 34
	*(*uint8)(unsafe.Add(a, uint32(gA))) = uint8(nG)
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ih = t7 + 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ih
	Z = L
	aa = N
	aH = gA
	ab = d
	as = gz
	aK = ih
	ak = aF
	aL = bv
	ah = b3
	goto c
bj:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto bk
bl:
	m.StepsLeft = c - 1
	nJ = Fn2323(m, 25313188, b)
	a = m.M
	c = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		r = L
		s = N
		t = au
		u = d
		v = aP
		I = aB
		w = av
		J = aC
		x = e
		y = f
		K = aD
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 9
		goto a
	}
	Y = nJ
	goto bm
bn:
	if L == 0 {
		at = L
		ad = N
		ae = au
		an = Y
		V = aP
		aq = aB
		af = av
		ai = aC
		aj = aD
		ag = g
		goto b
	}
	aG = base.B2i32(Y == 0)
	goto bo
bp:
	if aG != 0 {
		bO = L
		cG = aP
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 1
	nN = *(*int32)(unsafe.Add(a, uint32(L)))
	cC = nN
	goto bq
br:
	gB = 1
	m.StepsLeft = c - 1
	nP = Fn2366(m, cC, Y, -1, gB, -1)
	a = m.M
	c = m.StepsLeft
	nQ = m.G1
	if nQ == gB {
		r = cC
		s = aG
		t = au
		u = Y
		v = aP
		I = aB
		w = av
		J = aC
		x = e
		y = f
		K = aD
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 10
		goto a
	}
	gC = nP
	goto bs
bt:
	nS = *(*int32)(unsafe.Add(a, _consts[16]))
	cD = base.B2i32(nS == 0)
	goto bu
bv:
	if cD != 0 {
		gF = cD
		cF = aP
		goto bB
	}
	nU = *(*int32)(unsafe.Add(a, _consts[17]))
	cE = nU
	goto bw
bx:
	m.StepsLeft = c - 1
	nW = m.T0[cE].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	c = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		r = cE
		s = aG
		t = au
		u = Y
		v = aP
		I = aB
		w = av
		J = aC
		x = e
		y = f
		K = aD
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 11
		goto a
	}
	ej = nW
	goto by
bz:
	nZ = 28492568
	n0 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = n0 - ej
	n1 = 28492604
	n2 = *(*int32)(unsafe.Add(a, _consts[19]))
	gD = n2 - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = gD
	gE = gD
	goto bA
bC:
	n4 = *(*int32)(unsafe.Add(a, _consts[20]))
	bN = n4
	goto bD
bE:
	m.StepsLeft = c - 1
	m.T0[bN].(func(*base.Module, int32))(m, Y)
	a = m.M
	c = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		r = bN
		s = aG
		t = au
		u = Y
		v = cF
		I = aB
		w = av
		J = aC
		x = e
		y = f
		K = aD
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 12
		goto a
	}
	goto bF
bH:
	gG = 0
	n9 = m.G1
	if n9 == 2 {
		goto fn
	}
	bf = bO
	ek = gG
fo:
	og = m.G1
	if og == 2 {
		goto fp
	}
	el = gG
fq:
	on = m.G1
	oo = m.G1
	if oo != 0 {
		goto fr
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+17)))
	bP = gI
	gJ = base.B2i32(op&144 == 0)
fs:
	if gJ != 0 {
		goto ft
	}
	gK = 1
fu:
	if gK != 0 {
		goto fv
	}
fw:
	ou = m.G1
	if ou == 0 {
		goto fx
	}
fy:
	em = bP
fz:
	ow = m.G1
	if ow == 0 {
		goto fA
	}
	ar = bf
	en = em
fB:
	oy = m.G1
	if oy == 0 {
		goto fC
	}
	eo = en
fD:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(el == 1) != 0 {
		goto fE
	}
fF:
	oF = m.G1
	if oF == 0 {
		goto fG
	}
e:
	oQ = m.G1
	if oQ == 1 {
		r = bO
		s = aG
		t = au
		u = Y
		v = cG
		I = aB
		w = av
		J = aC
		x = e
		y = f
		K = aD
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 13
		goto a
	}
	goto bI
fn:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(gH)))
	of = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	bf = oe
	ek = of
	goto fo
v:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = gV
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gT
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = gU
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 8
	goto e
fp:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	el = om
	goto fq
fr:
	bP = ek
	gJ = ek
	goto fs
ft:
	gK = on
	goto fu
fv:
	oq = m.G1
	gL = 0
	if base.B2i32(oq == gL)|base.B2i32(el == gL) != 0 {
		goto fH
	}
fI:
	os = m.G1
	if os == 0 {
		goto fJ
	}
	goto fw
fH:
	m.StepsLeft = c - 1
	Fn2367(m, bP)
	a = m.M
	c = m.StepsLeft
	or = m.G1
	if or == 1 {
		gT = bf
		gU = bP
		gV = 0
		goto v
	}
	goto fI
fJ:
	ot = *(*int32)(unsafe.Add(a, uint32(bf)))
	em = ot
	goto fz
fx:
	ov = 1
	*(*uint16)(unsafe.Add(a, uint32(bP)+16)) = uint16(ov)
	goto fy
fA:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = 7
	gM = *(*int32)(unsafe.Add(a, uint32(em)+20))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+83)))
	ar = gM
	en = ox
	goto fB
fC:
	if en != 0 {
		goto e
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+84)))
	if oz != 0 {
		goto e
	}
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+83)) = uint8(oA)
	oB = *(*int32)(unsafe.Add(a, uint32(ar)+220))
	if 0 < oB {
		goto fK
	}
fL:
	gN = 0
	*(*uint16)(unsafe.Add(a, uint32(ar)+332)) = uint16(gN)
	oC = *(*int32)(unsafe.Add(a, uint32(ar)+328))
	*(*int32)(unsafe.Add(a, uint32(ar)+328)) = oC + 1
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+288))
	if gO == gN {
		goto e
	}
	eo = gO
	goto fD
fK:
	*(*int32)(unsafe.Add(a, uint32(ar)+320)) = 1
	goto fL
fE:
	m.StepsLeft = c - 1
	Fn2362(m, eo, 25167818, 0)
	a = m.M
	c = m.StepsLeft
	gP = 1
	oE = m.G1
	if oE == gP {
		gT = ar
		gU = eo
		gV = gP
		goto v
	}
	goto fF
fG:
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)+288))
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = 7
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+164))
	if gR == 0 {
		goto e
	}
	bQ = gR
fM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = 7
	oG = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	*(*int32)(unsafe.Add(a, uint32(bQ)+40)) = oG + 1
	gS = *(*int32)(unsafe.Add(a, uint32(bQ)+164))
	if gS != 0 {
		bQ = gS
		goto fM
	}
	goto e
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	oT = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(oT)
	goto bL
bM:
	il = *(*int64)(unsafe.Add(a, uint32(b)+32))
	im = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cH = base.B2i32(uint64(il) < uint64(im))
	bw = il
	dk = im
	goto bN
bO:
	if cH != 0 {
		g6 = cH
		goto bT
	}
	bR = b + 16
	goto bP
bQ:
	ep = 0
	oX = m.G1
	if oX == 2 {
		goto fN
	}
	bg = bR
	er = ep
	es = ep
fO:
	o5 = m.G1
	o6 = m.G1
	if o6 == 2 {
		goto fP
	}
	g3 = ep
fQ:
	if base.B2i32(o5 == 0)|base.B2i32(g3 == 0) != 0 {
		goto fR
	}
	g5 = es
fS:
	pf = m.G1
	if pf|g5 == 0 {
		goto fT
	}
w:
	pq = m.G1
	if pq == 1 {
		r = Z
		s = aa
		t = bR
		u = ab
		v = as
		I = bw
		w = ak
		J = dk
		x = e
		y = f
		K = ah
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 14
		goto a
	}
	goto bR
fN:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 12
	o1 = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(eq)))
	o3 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	bg = o2
	er = o3
	es = o4
	goto fO
fU:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bg
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(et)+8)) = es
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 12
	goto w
fP:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	g3 = pc
	goto fQ
fR:
	g4 = 1
	m.StepsLeft = c - 1
	pd = Fn2982(m, bg, g4)
	a = m.M
	c = m.StepsLeft
	pe = m.G1
	if pe == g4 {
		goto fU
	}
	g5 = pd
	goto fS
fT:
	in = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = in + 1
	pg = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*uint8)(unsafe.Add(a, uint32(pg+base.I32_wrap_i64(in)))) = uint8(er)
	goto w
bU:
	io = bw + 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = io
	g7 = base.I32_wrap_i64(bw)
	pt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g8 = g7 + pt
	pu = 0
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(pu)
	g9 = g8
	ha = g7
	ip = io
	goto bV
bW:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pw == 0 {
		goto fV
	}
	ir = bw
fW:
	px = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cI = px
	dl = ir
	goto bX
fV:
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iq = t8 - 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iq
	ir = iq
	goto fW
bY:
	hc = 0
	m.StepsLeft = c - 1
	pz = Fn2954(m, e, hc, cI, hc)
	a = m.M
	c = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		r = Z
		s = aa
		t = cI
		u = ab
		v = eu
		I = dl
		w = ak
		J = b4
		x = e
		y = f
		K = ah
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 15
		goto a
	}
	cJ = pz
	goto bZ
b0:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	cK = pC
	goto b1
b2:
	if cK != 0 {
		ew = cK
		fa = dl
		ex = ak
		goto m
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cL = pE - 8
	e9 = *(*int64)(unsafe.Add(a, uint32(cL)))
	hd = base.B2i32(uint64(e9) < 2)
	if hd != 0 {
		pF = *(*int32)(unsafe.Add(a, _consts[16]))
		bh = cL
		dm = e9
		cM = base.B2i32(pF == 0)
		goto b3
	}
	is = e9 - 1
	*(*int64)(unsafe.Add(a, uint32(cL))) = is
	ew = cL
	fa = is
	ex = hd
	goto m
b4:
	if cM != 0 {
		hg = cM
		goto ca
	}
	pH = *(*int32)(unsafe.Add(a, _consts[17]))
	cN = pH
	goto b5
b6:
	m.StepsLeft = c - 1
	pJ = m.T0[cN].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	c = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		r = Z
		s = aa
		t = bh
		u = ab
		v = cJ
		I = dm
		w = cN
		J = b4
		x = e
		y = f
		K = ah
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 16
		goto a
	}
	ev = pJ
	goto b7
b8:
	pM = 28492568
	pN = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = pN - ev
	pO = 28492604
	pP = *(*int32)(unsafe.Add(a, _consts[19]))
	he = pP - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = he
	hf = he
	goto b9
cb:
	pR = *(*int32)(unsafe.Add(a, _consts[20]))
	cO = pR
	goto cc
cd:
	m.StepsLeft = c - 1
	m.T0[cO].(func(*base.Module, int32))(m, bh)
	a = m.M
	c = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		r = Z
		s = aa
		t = bh
		u = ab
		v = cJ
		I = dm
		w = cO
		J = b4
		x = e
		y = f
		K = ah
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 17
		goto a
	}
	goto ce
cf:
	pV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(pV)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	goto cg
ch:
	pX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = base.B2i32(uint32(pX) <= uint32(ac))
	goto ci
cj:
	if aI != 0 {
		hx = aI
		c5 = ey
		aw = ac
		dq = aS
		bA = X
		goto c5
	}
	cP = base.B2i32(R != 2)
	goto ck
cl:
	if cP != 0 {
		eD = aI
		hr = cP
		bj = ac
		iu = aS
		goto cP
	}
	cQ = base.B2i32(l == 0)
	goto cm
cn:
	if cQ != 0 {
		bS = aI
		c0 = cQ
		aQ = ac
		bx = aS
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	p1 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(p1)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	cR = b + 16
	goto co
cp:
	m.StepsLeft = c - 1
	p3 = Fn2987(m, e, ac, cR)
	a = m.M
	c = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		r = O
		s = R
		t = aI
		u = cR
		v = ac
		I = aS
		w = S
		J = X
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 18
		goto a
	}
	hi = p3
	goto cq
cr:
	cS = hi
	goto cs
ct:
	hj = 0
	m.StepsLeft = c - 1
	Fn2988(m, cS, hj, hj)
	a = m.M
	c = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		r = O
		s = R
		t = aI
		u = cS
		v = ac
		I = aS
		w = S
		J = X
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 19
		goto a
	}
	goto cu
cv:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	cT = p9
	goto cw
cx:
	if cT != 0 {
		eB = aI
		eC = cT
		cY = ac
		do = aS
		goto n
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cU = qb - 8
	fb = *(*int64)(unsafe.Add(a, uint32(cU)))
	hk = base.B2i32(uint64(fb) < 2)
	if hk != 0 {
		qc = *(*int32)(unsafe.Add(a, _consts[16]))
		cV = base.B2i32(qc == 0)
		bi = cU
		dn = fb
		goto cy
	}
	it = fb - 1
	*(*int64)(unsafe.Add(a, uint32(cU))) = it
	eB = hk
	eC = cU
	cY = ac
	do = it
	goto n
cz:
	if cV != 0 {
		hn = cV
		eA = ac
		goto cF
	}
	qe = *(*int32)(unsafe.Add(a, _consts[17]))
	cW = qe
	goto cA
cB:
	m.StepsLeft = c - 1
	qg = m.T0[cW].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	c = m.StepsLeft
	qh = m.G1
	if qh == 1 {
		r = O
		s = R
		t = cW
		u = bi
		v = ac
		I = dn
		w = S
		J = X
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 20
		goto a
	}
	ez = qg
	goto cC
cD:
	qj = 28492568
	qk = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = qk - ez
	ql = 28492604
	qm = *(*int32)(unsafe.Add(a, _consts[19]))
	hl = qm - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = hl
	hm = hl
	goto cE
cG:
	qo = *(*int32)(unsafe.Add(a, _consts[20]))
	cX = qo
	goto cH
cI:
	m.StepsLeft = c - 1
	m.T0[cX].(func(*base.Module, int32))(m, bi)
	a = m.M
	c = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		r = O
		s = R
		t = cX
		u = bi
		v = eA
		I = dn
		w = S
		J = X
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 21
		goto a
	}
	goto cJ
cK:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	qs = 74
	*(*uint8)(unsafe.Add(a, uint32(cZ)+19)) = uint8(qs)
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+16)))
	ho = qt | 2048
	*(*uint16)(unsafe.Add(a, uint32(cZ)+16)) = uint16(ho)
	qu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(qu)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	al = ho
	a2 = cZ
	am = cY
	aO = do
	ao = X
	ap = T
	goto d
cM:
	m.StepsLeft = c - 1
	Fn2961(m, e, aQ, O, 0)
	a = m.M
	c = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		r = O
		s = R
		t = bS
		u = c0
		v = aQ
		I = bx
		w = S
		J = X
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 22
		goto a
	}
	goto cN
cO:
	if k != 0 {
		al = bS
		a2 = c0
		am = aQ
		aO = bx
		ao = X
		ap = T
		goto d
	}
	qy = *(*int32)(unsafe.Add(a, uint32(e)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+qy))))
	qz = base.B2i32(uint32(hp&15) < 11)
	if uint32(hp&15) < 11 {
		al = bS
		a2 = qz
		am = aQ
		aO = bx
		ao = X
		ap = T
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	qA = 74
	*(*uint8)(unsafe.Add(a, uint32(c1)+19)) = uint8(qA)
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+16)))
	hq = qB | 2048
	*(*uint16)(unsafe.Add(a, uint32(c1)+16)) = uint16(hq)
	al = hq
	a2 = c1
	am = aQ
	aO = bx
	ao = X
	ap = T
	goto d
cQ:
	iv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c2 = base.B2i32(iv == 0)
	aM = iv
	goto cR
cS:
	if c2 != 0 {
		bl = eD
		c3 = c2
		by = aM
		bz = X
		goto i
	}
	qE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eE = qE + base.I32_wrap_i64(aM)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eE-1))))
	qF = base.B2i32(hs&223 == 91)
	if hs&223 == 91 {
		bl = qF
		c3 = eE
		by = aM
		bz = X
		goto i
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bT = base.B2i32(uint64(aM) < uint64(iw))
	eF = eE
	dp = iw
	goto cT
cU:
	if bT != 0 {
		eK = eF
		goto cY
	}
	bU = b + 16
	goto cV
cW:
	ht = 0
	qI = m.G1
	if qI == 2 {
		goto fX
	}
	bk = bU
	eH = 44
	eI = ht
fY:
	qQ = m.G1
	qR = m.G1
	if qR == 2 {
		goto fZ
	}
	hu = ht
f0:
	if base.B2i32(qQ == 0)|base.B2i32(hu == 0) != 0 {
		goto f1
	}
	hw = eI
f2:
	q0 = m.G1
	if q0|hw == 0 {
		goto f3
	}
x:
	rb = m.G1
	if rb == 1 {
		r = O
		s = R
		t = bT
		u = bU
		v = bj
		I = aM
		w = S
		J = dp
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 23
		goto a
	}
	goto cX
fX:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 12
	qM = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(eG)))
	qO = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	bk = qN
	eH = qO
	eI = qP
	goto fY
f4:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = 0
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bk
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = eI
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 12
	goto x
fZ:
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU - 4
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	hu = qX
	goto f0
f1:
	hv = 1
	m.StepsLeft = c - 1
	qY = Fn2982(m, bk, hv)
	a = m.M
	c = m.StepsLeft
	qZ = m.G1
	if qZ == hv {
		goto f4
	}
	hw = qY
	goto f2
f3:
	ix = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = ix + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*uint8)(unsafe.Add(a, uint32(q1+base.I32_wrap_i64(ix)))) = uint8(eH)
	goto x
cZ:
	iy = aM + 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iy
	re = 44
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(re)
	iz = iy
	goto c0
c1:
	c4 = c3
	goto c2
c3:
	m.StepsLeft = c - 1
	rh = Fn2987(m, e, bj, c4)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		r = O
		s = R
		t = bl
		u = c4
		v = bj
		I = by
		w = S
		J = bz
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 24
		goto a
	}
	eL = rh
	goto c4
c6:
	bm = hx
	goto c7
c8:
	if bm != 0 {
		da = bm
		bY = c5
		dz = dq
		dA = bA
		dB = T
		goto dn
	}
	if j != 0 {
		at = O
		ad = R
		ae = bm
		an = c5
		V = aw
		aq = dq
		af = S
		ai = bA
		aj = T
		ag = g
		goto b
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c6 = base.B2i32(iA == 0)
	aN = iA
	goto c9
da:
	if c6 != 0 {
		a0 = bm
		c7 = c6
		ds = aN
		dt = bA
		goto j
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eM = rn + base.I32_wrap_i64(aN)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(eM-1))))
	ro = base.B2i32(hy&223 == 91)
	if hy&223 == 91 {
		a0 = ro
		c7 = eM
		ds = aN
		dt = bA
		goto j
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bV = base.B2i32(uint64(aN) < uint64(iB))
	eN = eM
	dr = iB
	goto db
dc:
	if bV != 0 {
		eS = eN
		goto dg
	}
	bW = b + 16
	goto dd
de:
	hz = 0
	rr = m.G1
	if rr == 2 {
		goto f5
	}
	bn = bW
	eP = 44
	eQ = hz
f6:
	rz = m.G1
	rA = m.G1
	if rA == 2 {
		goto f7
	}
	hA = hz
f8:
	if base.B2i32(rz == 0)|base.B2i32(hA == 0) != 0 {
		goto f9
	}
	hC = eQ
ga:
	rJ = m.G1
	if rJ|hC == 0 {
		goto gb
	}
y:
	rU = m.G1
	if rU == 1 {
		r = O
		s = R
		t = bV
		u = bW
		v = aw
		I = aN
		w = S
		J = dr
		x = e
		y = f
		K = T
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 25
		goto a
	}
	goto df
f5:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 12
	rv = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(eO)))
	rx = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bn = rw
	eP = rx
	eQ = ry
	goto f6
gc:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = 0
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bn
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = eQ
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 12
	goto y
f7:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	hA = rG
	goto f8
f9:
	hB = 1
	m.StepsLeft = c - 1
	rH = Fn2982(m, bn, hB)
	a = m.M
	c = m.StepsLeft
	rI = m.G1
	if rI == hB {
		goto gc
	}
	hC = rH
	goto ga
gb:
	iC = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = iC + 1
	rK = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*uint8)(unsafe.Add(a, uint32(rK+base.I32_wrap_i64(iC)))) = uint8(eP)
	goto y
dh:
	iD = aN + 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iD
	rX = 44
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(rX)
	iE = iD
	goto di
dj:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	du = fc + 4
	dv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	rZ = base.B2i32(uint64(du) < uint64(dv))
	if uint64(du) < uint64(dv) {
		hG = a0
		hH = rZ
		fd = fc
		iF = du
		iG = dv
		goto dq
	}
	bX = b + 16
	dw = fc
	dx = du
	dy = dv
	goto dk
dl:
	hD = 0
	r1 = m.G1
	if r1 == 2 {
		goto gd
	}
	a1 = bX
	eT = 25239499
	bo = 4
	eU = hD
ge:
	sa = m.G1
	sb = m.G1
	if sb == 2 {
		goto gf
	}
	hE = hD
gg:
	if base.B2i32(sa == 0)|base.B2i32(hE == 0) != 0 {
		goto gh
	}
	hF = eU
gi:
	sk = m.G1
	if sk|hF == 0 {
		goto gj
	}
z:
	sw = m.G1
	if sw == 1 {
		r = O
		s = R
		t = a0
		u = bX
		v = aw
		I = dw
		w = S
		J = dx
		x = e
		y = f
		K = dy
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 26
		goto a
	}
	goto dm
gd:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 16
	r5 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	r7 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = r6
	eT = r7
	bo = r8
	eU = r9
	goto ge
gk:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = 0
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a1
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = eU
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 16
	goto z
gf:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	hE = sh
	goto gg
gh:
	m.StepsLeft = c - 1
	si = Fn2982(m, a1, bo)
	a = m.M
	c = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		goto gk
	}
	hF = si
	goto gi
gj:
	if bo != 0 {
		goto gl
	}
gm:
	t9 = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = t9 + base.I64_extend_i32_u(bo)
	goto z
gl:
	sl = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	base.MemoryCopy(m, sl+sm, eT, bo)
	goto gm
do:
	m.StepsLeft = c - 1
	Fn2966(m, O, bY, aw)
	a = m.M
	c = m.StepsLeft
	sz = m.G1
	if sz == 1 {
		r = O
		s = R
		t = da
		u = bY
		v = aw
		I = dz
		w = S
		J = dA
		x = e
		y = f
		K = dB
		z = i
		A = g
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 27
		goto a
	}
	goto dp
dr:
	hI = base.I32_wrap_i64(fd)
	sC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hJ = hI + sC
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 1819047278
	ua = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iH = ua + 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iH
	hK = hI
	hL = hJ
	iI = iH
	goto ds
dt:
	db = g + 1
	hM = base.B2i32(db != R)
	if db != R {
		L = O
		N = R
		dS = al
		fq = hM
		dT = am
		aJ = aO
		fr = S
		ax = ao
		ay = ap
		g = db
		goto N
	}
	bp = hM
	bq = db
	goto du
dv:
	if R == 2 {
		at = O
		ad = R
		ae = al
		an = bp
		V = am
		aq = aO
		af = S
		ai = ao
		aj = ap
		ag = bq
		goto b
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ub = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = base.B2i32(uint64(iJ) < uint64(ub))
	a5 = iJ
	goto dw
dx:
	if dc != 0 {
		hR = dc
		goto dC
	}
	bZ = b + 16
	goto dy
dz:
	hN = 0
	sH = m.G1
	if sH == 2 {
		goto gn
	}
	br = bZ
	eW = 93
	eX = hN
gp:
	sP = m.G1
	sQ = m.G1
	if sQ == 2 {
		goto gq
	}
	hO = hN
gr:
	if base.B2i32(sP == 0)|base.B2i32(hO == 0) != 0 {
		goto gs
	}
	hQ = eX
gt:
	sZ = m.G1
	if sZ|hQ == 0 {
		goto gu
	}
A:
	ta = m.G1
	if ta == 1 {
		r = O
		s = bZ
		t = al
		u = bp
		v = am
		I = a5
		w = S
		J = ao
		x = e
		y = f
		K = ap
		z = i
		A = bq
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 28
		goto a
	}
	goto dA
gn:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 12
	sL = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(eV)))
	sN = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	sO = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	br = sM
	eW = sN
	eX = sO
	goto gp
gv:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = 0
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = br
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(eY)+8)) = eX
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 12
	goto A
gq:
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT - 4
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	hO = sW
	goto gr
gs:
	hP = 1
	m.StepsLeft = c - 1
	sX = Fn2982(m, br, hP)
	a = m.M
	c = m.StepsLeft
	sY = m.G1
	if sY == hP {
		goto gv
	}
	hQ = sX
	goto gt
gu:
	iK = *(*int64)(unsafe.Add(a, uint32(br)+16))
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = iK + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	*(*uint8)(unsafe.Add(a, uint32(s0+base.I32_wrap_i64(iK)))) = uint8(eW)
	goto A
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a5 + 1
	td = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hS = td + base.I32_wrap_i64(a5)
	te = 93
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(te)
	hT = hS
	goto dE
dF:
	b0 = hU
	goto dG
dH:
	hV = 0
	m.StepsLeft = c - 1
	Fn2988(m, b0, hV, hV)
	a = m.M
	c = m.StepsLeft
	th = m.G1
	if th == 1 {
		r = O
		s = b0
		t = al
		u = bp
		v = am
		I = a5
		w = S
		J = ao
		x = e
		y = f
		K = ap
		z = i
		A = bq
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 29
		goto a
	}
	goto dI
dJ:
	if i&16 != 0 {
		at = O
		ad = b0
		ae = al
		an = bp
		V = am
		aq = a5
		af = S
		ai = ao
		aj = ap
		ag = bq
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	tj = 74
	*(*uint8)(unsafe.Add(a, uint32(dd)+19)) = uint8(tj)
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+16)))
	hW = tk | 2048
	*(*uint16)(unsafe.Add(a, uint32(dd)+16)) = uint16(hW)
	hX = hW
	hY = dd
	goto dK
dL:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	b1 = tm
	goto dM
dN:
	if b1 != 0 {
		e1 = b1
		e2 = an
		e3 = V
		fe = aq
		goto o
	}
	to = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = to - 8
	dC = *(*int64)(unsafe.Add(a, uint32(de)))
	if !(2 <= uint64(dC)) {
		tp = *(*int32)(unsafe.Add(a, _consts[16]))
		df = base.B2i32(tp == 0)
		bs = de
		dD = dC
		goto dO
	}
	*(*int64)(unsafe.Add(a, uint32(de))) = dC - 1
	e1 = b1
	e2 = de
	e3 = V
	fe = dC
	goto o
dP:
	if df != 0 {
		h1 = df
		e0 = V
		goto dV
	}
	tr = *(*int32)(unsafe.Add(a, _consts[17]))
	dg = tr
	goto dQ
dR:
	m.StepsLeft = c - 1
	tt = m.T0[dg].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	c = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		r = dg
		s = ad
		t = ae
		u = bs
		v = V
		I = dD
		w = af
		J = ai
		x = e
		y = f
		K = aj
		z = i
		A = ag
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 30
		goto a
	}
	eZ = tt
	goto dS
dT:
	tw = 28492568
	tx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = tx - eZ
	ty = 28492604
	tz = *(*int32)(unsafe.Add(a, _consts[19]))
	hZ = tz - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = hZ
	h0 = hZ
	goto dU
dW:
	tB = *(*int32)(unsafe.Add(a, _consts[20]))
	dh = tB
	goto dX
dY:
	m.StepsLeft = c - 1
	m.T0[dh].(func(*base.Module, int32))(m, bs)
	a = m.M
	c = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		r = dh
		s = ad
		t = ae
		u = bs
		v = e0
		I = dD
		w = af
		J = ai
		x = e
		y = f
		K = aj
		z = i
		A = ag
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 31
		goto a
	}
	goto dZ
d0:
	tF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(tF)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	goto d1
d2:
	m.StepsLeft = c - 1
	Fn2995(m, e)
	a = m.M
	c = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		r = e1
		s = ad
		t = ae
		u = e2
		v = e3
		I = fe
		w = af
		J = ai
		x = e
		y = f
		K = aj
		z = i
		A = ag
		B = j
		C = k
		D = l
		E = n
		F = o
		G = p
		H = 32
		goto a
	}
	goto k
d3:
	m.G0 = b + 144
	goto d4
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, m8, m9, na, nb, nc, E, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	var nm, nn, no, np, nq, bi, dk, cg, fP, iG, iH, ad, iI, iJ, ae, iK int32
	var af, iL, w, nr, ns, nt, nu, nv, nw, nx, v, ny, nz, iM, iN, iO int32
	var nA, iP, aR, dl, c, L, aS, ag, nB, iQ, nC, iR, nD, bj, dm, fQ int32
	var ch, nE, iS, nF, iT, iU, nG, nH, nI, nJ, nK, iV, nL, bk, nM, nN int32
	var nO, nP, nQ, nR, nS, iW, nT, nU, nV, iX, iY, fR, nW, iZ, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, n5, i0, n6, n7, n8, n9, oa, ob, oc, dn int32
	var do, bl, dp, od, dq, oe, i1, of, bm, dr, og, i2, oh, i3, oi, oj int32
	var ok, ol, om, i4, on, bn, oo, op, oq, or, os, ot, ou, i5, ov, ow int32
	var ox, i6, i7, fS, oy, i8, oz, oA, oB, oC, oD, oE, oF, oG, oH, i9 int32
	var oI, oJ, oK, ja, oL, oM, oN, oO, d, x, oP, ci, oQ, ds, dt, oR int32
	var du, dv, oS, at, dw, cj, fT, oT, jb, jc, jd, je, jf, au, jg, bo int32
	var aT, jh, ji, jj, av, jk, jl, jm, oU, jn, oV, jo, jp, oW, jq, fU int32
	var fV, dx, aU, aw, ah, oX, ck, oY, oZ, jr, o0, js, dy, fW, dz, o1 int32
	var jt, dA, cl, cm, cn, o2, o3, o4, fX, o5, o6, ju, jv, jw, fY, o7 int32
	var jx, o8, jy, jz, jA, aV, bp, co, ai, aj, o9, cp, aW, pa, pb, pc int32
	var dB, jB, jC, jD, fZ, f0, f1, f2, pd, f3, f4, aX, f5, dC, ak, B int32
	var jE, C, z, pe, f6, jF, pf, jG, dD, bq, A, F, pg, dE, cq, ph int32
	var pi, pj, X, pk, pl, pm, dF, N, pn, jH, po, pp, ax, pq, pr, dG int32
	var ps, pt, dH, pu, pv, pw, f7, px, py, pz, pA, pB, jI, jJ, jK, al int32
	var pC, pD, br, pE, pF, pG, pH, y, pI, pJ, pK, f8, pL, dI, pM, pN int32
	var f9, pO, aY, cr, pP, jL, pQ, pR, pS, dJ, pT, jM, jN, pU, jO, dK int32
	var pV, pW, pX, dL, pY, jP, dM, ga, pZ, bs, dN, p0, jQ, jR, gb, dO int32
	var cs, p1, p2, dP, p3, gc, jS, jT, jU, jV, aZ, jW, bt, gd, bu, dQ int32
	var dR, p4, dS, dT, p5, dU, p6, jX, jY, jZ, j0, ge, dV, p7, p8, ay int32
	var gf, gg, p9, gh, qa, dW, gi, qb, qc, qd, ct, cu, qe, dX, j1, j2 int32
	var gj, gk, qf, gl, qg, qh, qi, qj, qk, j3, ql, qm, O, dY, qn, qo int32
	var qp, qq, qr, qs, qt, j4, qu, qv, dZ, j5, qw, qx, j6, d0, qy, j7 int32
	var qz, gm, gn, gp, qA, j8, qB, qC, j9, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, ka, qL, qM, qN, gq, qO, kb, kc, gr, qP, kd, gs, gt, gu, qQ int32
	var qR, ke, kf, d1, kg, kh, ki, kj, kk, kl, km, gv, gw, gx, gy, gz int32
	var gA, gB, qS, gC, gD, gE, gF, gG, gH, gI, gJ, qT, qU, qV, kn, bv int32
	var a0, bw, bx, by, bz, bA, bB, bC, qW, ko, kp, gK, d2, d3, d4, d5 int32
	var kq, d6, d7, qX, qY, gL, kr, ks, d8, d9, ea, cv, az, kt, qZ, cw int32
	var cx, gM, cy, ku, gN, kv, q0, kw, kx, ky, kz, kA, kB, gO, gP, eb int32
	var ec, ed, gQ, kC, kD, kE, kF, kG, kH, gR, gS, gT, gU, gV, gW, q1 int32
	var q2, q3, gX, q4, kI, kJ, kK, gY, kL, kM, kN, kO, kP, kQ, kR, q5 int32
	var Y, P, kS, D, kT, ee, aA, aB, aC, aD, am, aE, q6, gZ, q7, q8 int32
	var kU, q9, kV, g0, ef, ra, kW, rb, rc, cz, rd, re, eg, aF, rf, eh int32
	var rg, rh, ri, rj, rk, cA, rl, rm, rn, ro, rp, ab, bD, g1, kX, kY int32
	var rq, rr, rs, rt, ru, rv, rw, g2, rx, ei, ej, ry, cB, rz, kZ, k0 int32
	var k1, k2, k3, ek, g3, g4, rA, k4, rB, g5, g6, g7, bE, rC, k5, k6 int32
	var k7, rD, g8, k8, rE, rF, rG, el, em, rH, g9, rI, ha, rJ, rK, k9 int32
	var rL, la, lb, rM, rN, lc, ld, le, lf, lg, rO, rP, rQ, rR, rS, rT int32
	var cC, rU, rV, rW, lh, rX, aG, rY, rZ, en, r0, li, lj, hb, r1, cD int32
	var r2, r3, r4, r5, r6, bF, r7, r8, r9, sa, sb, sc, hc, ac, lk, ll int32
	var hd, he, sd, se, sf, sg, sh, si, sj, hf, sk, eo, bG, sl, lm, sm int32
	var ln, sn, so, ep, sp, lo, hg, cE, sq, sr, ss, lp, st, lq, hh, su int32
	var hi, sv, sw, lr, eq, sx, ls, lt, er, sy, lu, lv, lw, lx, sz, sA int32
	var sB, sC, sD, sE, bH, sF, sG, sH, ly, sI, es, sJ, sK, lz, sL, cF int32
	var bI, bJ, sM, sN, sO, cG, sP, sQ, sR, et, eu, sS, lA, sT, hj, hk int32
	var sU, cH, cI, bK, cJ, cK, sV, sW, sX, lB, hl, hm, ev, hn, ho, sY int32
	var an, cL, hp, ew, hq, hr, ex, ey, ez, bL, eA, eB, eC, sZ, s0, s1 int32
	var s2, eD, eE, eF, s3, s4, s5, lC, hs, ht, hu, hv, hw, hx, hy, eG int32
	var hz, hA, hB, hC, hD, hE, hF, s6, s7, lD, ao, aH, hG, cM, eH, eI int32
	var Q, eJ, aI, eK, U, eL, eM, eN, eO, s8, s9, ta, tb, lE, lF, lG int32
	var ap, lH, lI, V, lJ, lK, H, bM, aq, bN, tc, lL, td, lM, lN, te int32
	var ar, eP, bO, a1, tf, tg, th, lO, ti, lP, eQ, eR, tj, lQ, lR, lS int32
	var eS, cN, eT, eU, cO, cP, tk, tl, tm, hH, tn, hI, lT, lU, lV, lW int32
	var lX, to, lY, lZ, l3, l4, bP, l5, eV, hJ, hK, a2, tp, cQ, tq, tr int32
	var l6, aJ, hL, as, a3, ts, l7, tt, cR, tu, l8, tv, tw, tx, eW, ty int32
	var l9, hM, tz, tA, tB, cS, tC, tD, ma, cT, eX, tE, tF, mb, eY, eZ int32
	var tG, hN, cU, e0, tH, e1, e2, e3, e4, e5, e6, e7, e8, tI, mc, bQ int32
	var e9, cV, cW, cX, cY, cZ, c0, c1, tJ, fa, md, me, mf, fb, fc, fd int32
	var fe, ff, fg, fh, fi, c2, fj, tK, aK, bR, mg, mh, hO, mi, fk, R int32
	var hP, bS, fl, W, fm, hQ, bT, tL, mj, fn, hR, hS, tM, mk, ml, fo int32
	var c3, mm, mn, mo, mp, tN, hT, tO, hU, mq, tP, tQ, c4, c5, fp, fq int32
	var tR, tS, tT, mr, hV, ms, mt, tU, tV, tW, mu, mv, mw, hW, hX, hY int32
	var hZ, h0, tX, tY, tZ, t0, mx, my, mz, bU, a4, mA, Z, S, mB, aa int32
	var mC, mD, t1, mE, t2, mF, mG, t3, bV, c6, bW, a5, t4, t5, fr, mH int32
	var t6, aL, aM, fs, a6, t7, mI, t8, c7, t9, mJ, ua, ub, uc, ft, ud int32
	var mK, fu, ue, uf, ug, c8, uh, mL, mM, h1, mN, mO, ui, mP, mQ, mR int32
	var mS, a7, bX, a8, a9, ba, aN, bb, bc, uj, fv, mT, mU, mV, uk, bY int32
	var bZ, b0, bd, b1, b2, b3, be, b4, b5, b6, b7, b8, b9, ca, ul, um int32
	var mW, h2, fw, fx, mX, h3, fy, h4, fz, h5, h6, h7, h8, h9, ia, ib int32
	var un, fA, uo, up, uq, mY, ic, id, c9, ie, cb, ig, da, ih, ii, ij int32
	var ik, il, im, in, ur, us, fB, ut, uu, fC, uv, uw, ux, io, uy, uz int32
	var uA, uB, uC, mZ, m0, m1, uD, uE, ip, uF, uG, I, J, uH, e, f int32
	var g, h, i, j, k, l, n, o, p, q, r, s, t, uI, uJ, uK int32
	var uL, uM, uN, G, uO, uP, uQ int32
	var uR, iq, uS, db, uT, ir, is, uU, dc, uV, it, bf, iu, dd, m2, de int64
	var df, bg, K, dg, fD, iv, cc, iw, cd, fE, m3, aO, uW, uX, uY, uZ int64
	var u0, fF, ix, fG, iy, dh, m4, ce, fH, aP, fI, fJ, fK, fL, di, fM int64
	var iz, m5, m6, u1, u2, u3, iA, dj, iB, iC, fN, u4, iD, fO, aQ, m7 int64
	var bh, cf, iE, iF, u int64
	_, _, _, _ = py, pA, uz, uB
	T = 0
	m8 = m.G1
	if m8 == 2 {
		goto J
	}
	bi = l0
	dk = l1
	cg = l2
	fP = T
	iG = T
	iH = T
	ad = T
	iI = T
	iJ = T
	iq = 0
	ae = T
	iK = T
	af = T
	iL = T
	w = T
K:
	nr = m.G1
	if nr == 2 {
		goto L
	}
	v = T
M:
	ny = m.G1
	if ny == 0 {
		goto N
	}
	aR = iG
	dl = iH
	c = iI
	L = iJ
	aS = iK
	ag = iL
O:
	nB = m.G1
	if nB == 0 {
		goto P
	}
	bj = bi
	dm = dk
	fQ = cg
	ch = fP
	db = iq
Q:
	nE = m.G1
	if dm != 0 {
		goto R
	}
	iS = 1
S:
	if iS != 0 {
		goto T
	}
U:
	ob = m.G1
	if ob == 0 {
		goto V
	}
	dn = bj
	do = dm
	bl = fQ
	dp = ch
	is = db
W:
	od = m.G1
	if od != 0 {
		goto X
	}
	dq = base.B2i32(bl != L)
Y:
	oe = m.G1
	if oe == 0 {
		goto Z
	}
	bm = dn
	dr = do
	dc = is
aa:
	og = m.G1
	if dr != 0 {
		goto ab
	}
	i2 = 1
ac:
	if i2 != 0 {
		goto ad
	}
ae:
	oN = m.G1
	if oN == 0 {
		goto af
	}
	d = bm
	x = dr
	bf = dc
ag:
	oP = m.G1
	if oP != 0 {
		goto ah
	}
	ci = base.B2i32(L+1 != bl)
ai:
	oQ = m.G1
	if oQ == 0 {
		goto aj
	}
	ds = bl
	dt = dp
ak:
	oR = m.G1
	if oR == 0 {
		goto al
	}
	jc = ds
	jd = dt
	je = aR
	jf = ci
	au = ad
	jg = L
	bo = aS
am:
	aT = jc
	jh = jd
	ji = je
	jj = jf
	av = jg
	iu = bf
	jk = ae
	jl = af
	jm = ag
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = m.G1
	if oU == 0 {
		goto ao
	}
	fU = jh
	fV = ji
	dx = jj
	aU = jk
	aw = jl
	ah = jm
ap:
	oX = m.G1
	if oX == 0 {
		goto aq
	}
	dy = fU
	fW = fV
	dz = dx
	de = iu
ar:
	o1 = m.G1
	if o1 == 0 {
		goto as
	}
	dA = fW
	cl = dz
	cm = aU
	cn = ah
at:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(v == 2) != 0 {
		goto au
	}
	fX = dA
av:
	o5 = m.G1
	if o5 == 0 {
		goto aw
	}
	ju = fX
	jv = cl
	jw = cm
	fY = cn
ax:
	o7 = m.G1
	if o7 == 0 {
		goto ay
	}
	jy = dy
	jz = ju
	jA = jv
az:
	aV = jy
	bp = jz
	co = jA
	df = de
	ai = jw
	aj = fY
d:
	o9 = m.G1
	if o9 == 0 {
		goto aA
	}
	cp = bp
	aW = co
	bg = df
aB:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(v == 3) != 0 {
		goto aC
	}
aD:
	pc = m.G1
	if pc == 0 {
		goto aE
	}
	fZ = aT
	f0 = aV
	f1 = cp
	f2 = av
aF:
	pd = m.G1
	if pd == 0 {
		hs = d
		ht = x
		hu = fZ
		hv = f0
		hw = f1
		hx = aW
		hy = au
		eG = c
		hz = f2
		hA = v
		ix = bg
		hB = ai
		hC = bo
		hD = aw
		hE = aj
		hF = w
		goto m
	}
	f3 = fZ
	f4 = f0
	aX = f1
	f5 = aW
	dC = au
	ak = f2
	K = bg
	B = ai
	jE = bo
	C = aw
	z = aj
aG:
	pe = m.G1
	if pe == 0 {
		goto aH
	}
	dD = f3
	bq = f4
	A = f5
	F = jE
aI:
	pg = m.G1
	if pg == 0 {
		goto aJ
	}
	dE = dD
	cq = dC
aK:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(v == 4) != 0 {
		goto aL
	}
	X = dE
aM:
	pk = m.G1
	if pk == 0 {
		goto aN
	}
	dF = aX
	N = cq
aO:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(v == 5) != 0 {
		goto aP
	}
	ax = bq
aQ:
	pq = m.G1
	if pq == 0 {
		goto aR
	}
	dG = dF
aS:
	ps = m.G1
	if ps == 0 {
		goto aT
	}
	dH = dG
aU:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(v == 6) != 0 {
		goto aV
	}
	f7 = ak
aW:
	px = m.G1
	if px == 0 {
		goto aX
	}
	jJ = dH
aY:
	jK = jJ
	al = f7
aZ:
	pC = m.G1
	if pC == 0 {
		goto a0
	}
	br = jK
a1:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(v == 7) != 0 {
		goto a2
	}
a3:
	pG = m.G1
	if pG == 0 {
		goto a4
	}
	y = X
a5:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(v == 8) != 0 {
		goto a6
	}
	f8 = br
a7:
	pL = m.G1
	if pL != 0 {
		goto a8
	}
	dI = base.B2i32(f8 != 100)
a9:
	pM = m.G1
	if pM == 0 {
		goto ba
	}
	aY = ax
	cr = dI
bb:
	pP = m.G1
	if cr != 0 {
		goto bc
	}
	jL = 1
bd:
	if jL != 0 {
		goto be
	}
	jN = cr
bf:
	pU = m.G1
	if pU == 0 {
		goto bg
	}
	dK = jN
	dg = K
bh:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(v == 10) != 0 {
		goto bi
	}
	dL = al
bj:
	pY = m.G1
	if dL != 0 {
		goto bk
	}
	jP = 1
bl:
	if jP == 0 {
		bs = dK
		dN = dL
		iv = dg
		goto bm
	}
	dM = dK
	ga = dL
	fD = dg
bn:
	pZ = m.G1
	if pZ == 0 {
		goto bo
	}
	bs = dM
	dN = ga
	iv = fD
bm:
	p0 = m.G1
	if p0 == 0 {
		goto bp
	}
	jR = N
bq:
	gb = bs
	dO = jR
	cs = dN
	cc = iv
n:
	p1 = m.G1
	if p1 == 0 {
		goto br
	}
	dP = gb
bs:
	p3 = m.G1
	if p3 == 0 {
		goto bt
	}
	jS = dP
	jT = cs
	jU = F
bu:
	jV = aY
	aZ = jS
	jW = dO
	bt = jT
	gd = B
	bu = jU
	dQ = C
	dR = w
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = m.G1
	if p4 == 0 {
		goto bw
	}
	dS = jV
	dT = jW
bx:
	p5 = m.G1
	if p5 == 0 {
		goto by
	}
	ge = dT
	dV = gd
bz:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(v == 11) != 0 {
		goto bA
	}
bB:
	ay = dS
	gf = ge
	gg = dV
o:
	p9 = m.G1
	if p9 == 0 {
		goto bC
	}
	dW = gf
	gi = gg
bD:
	qb = m.G1
	if qb == 0 {
		goto bE
	}
	ct = dW
	cu = dQ
bF:
	qe = m.G1
	if qe|cu == 0 {
		goto bG
	}
	gj = gi
	gk = dR
bH:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(v == 12) != 0 {
		goto bI
	}
	kb = gj
bJ:
	kc = gk
	gr = kb
bK:
	qP = m.G1
	if qP == 0 {
		goto bL
	}
bM:
	kd = ct
	gs = gr
	gt = cu
	gu = kc
bN:
	qQ = m.G1
	if qQ == 0 {
		goto bO
	}
	ki = aZ
	kj = kd
	kk = bt
	kl = bu
bP:
	km = ay
	gv = ki
	gw = kj
	gx = kk
	gy = gs
	gz = kl
	gA = gt
	gB = gu
bQ:
	qS = m.G1
	if qS == 0 {
		goto bR
	}
	gC = km
	gD = gv
	gE = gw
	gF = gx
	iw = cc
	gG = gy
	gH = gz
	gI = gA
	gJ = gB
bS:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(v == 13) != 0 {
		goto bT
	}
	kn = gC
bU:
	bv = y
	a0 = kn
	bw = gD
	bx = gE
	by = gF
	cd = iw
	bz = gG
	bA = gH
	bB = gI
	bC = gJ
e:
	qW = m.G1
	if a0 != 0 {
		goto bV
	}
	ko = 1
bW:
	if ko == 0 {
		kJ = x
		kK = bv
		gY = a0
		kL = bw
		kM = bx
		kN = by
		m3 = cd
		kO = bz
		kP = bA
		kQ = bB
		kR = bC
		goto bX
	}
	kp = bv
	gK = a0
	d2 = bw
	d3 = bx
	d4 = by
	fE = cd
	d5 = bz
	kq = bA
	d6 = bB
	d7 = bC
bY:
	qX = m.G1
	if qX == 0 {
		goto bZ
	}
	gR = kp
	gS = gK
	gT = d2
	gU = d3
	gV = d4
	gW = kq
b0:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(v == 14) != 0 {
		goto b1
	}
	gX = x
b2:
	q4 = m.G1
	if q4 == 0 {
		goto b3
	}
	kI = gS
b4:
	kJ = gX
	kK = gR
	gY = kI
	kL = gT
	kM = gU
	kN = gV
	m3 = fE
	kO = d5
	kP = gW
	kQ = d6
	kR = d7
bX:
	q5 = m.G1
	if q5 == 0 {
		goto b5
	}
	Y = kJ
	P = kK
	kS = gY
	D = kL
	kT = A
	ee = kM
	aA = kN
	aO = m3
	aB = kO
	aC = kP
	aD = kQ
	am = z
	aE = kR
b6:
	q6 = m.G1
	if q6 == 0 {
		goto b7
	}
	g0 = kS
	ef = kT
b8:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(v == 15) != 0 {
		goto b9
	}
	cz = g0
ca:
	rd = m.G1
	if rd == 0 {
		goto cb
	}
	eg = ef
	aF = ee
cc:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(v == 16) != 0 {
		goto cd
	}
	aG = cz
ce:
	rY = m.G1
	if rY == 0 {
		goto cf
	}
	en = eg
cg:
	r0 = m.G1
	if r0 == 0 {
		goto ch
	}
	hb = en
ci:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(v == 17) != 0 {
		goto cj
	}
	es = hb
ck:
	sJ = m.G1
	if sJ == 0 {
		goto cl
	}
	cF = d
	bI = es
	bJ = aF
cm:
	sM = m.G1
	if base.B2i32(sM == 0)|base.B2i32(v == 18) != 0 {
		goto cn
	}
	cG = aG
co:
	sP = m.G1
	if sP == 0 {
		goto cp
	}
	et = cF
	eu = P
cq:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(v == 19) != 0 {
		goto cr
	}
cs:
	hj = et
	hk = eu
ct:
	sU = m.G1
	if sU == 0 {
		goto cu
	}
	cH = hj
	cI = hk
	bK = cG
	cJ = bI
	cK = bJ
g:
	sV = m.G1
	if base.B2i32(sV == 0)|base.B2i32(v == 20) != 0 {
		goto cv
	}
cw:
	sX = m.G1
	if sX != 0 {
		goto cx
	}
	lB = 0
cy:
	hl = cH
	hm = cI
	ev = lB
	hn = cJ
	ho = cK
p:
	sY = m.G1
	if sY == 0 {
		goto cz
	}
	an = hl
	cL = Y
	hp = hm
	ew = ev
	hq = D
	hr = hn
	ex = ho
	ey = aA
	fF = aO
	ez = aB
	bL = aC
	eA = aD
	eB = am
	eC = aE
q:
	sZ = m.G1
	if sZ == 0 {
		goto cA
	}
	eD = hp
	eE = hq
	eF = hr
cB:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(v == 21) != 0 {
		goto cC
	}
cD:
	s5 = m.G1
	if s5 == 0 {
		goto cE
	}
	hs = an
	ht = cL
	hu = eD
	hv = ew
	hw = eE
	hx = eF
	hy = ex
	eG = c
	hz = ey
	hA = v
	ix = fF
	hB = ez
	hC = bL
	hD = eA
	hE = eB
	hF = eC
m:
	s6 = m.G1
	if s6 != 0 {
		goto cF
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(eG)+32))
	lD = s7
cG:
	ao = hs
	aH = ht
	hG = hu
	cM = hv
	eH = hw
	eI = hy
	Q = eG
	eJ = hz
	aI = hA
	fG = ix
	eK = hB
	U = hC
	eL = hD
	eM = hE
	eN = hF
	eO = lD
cH:
	s8 = m.G1
	if s8 == 0 {
		goto cI
	}
	lE = hG
	lF = eK
	lG = eM
cJ:
	ap = lE
	lH = cM
	lI = eH
	V = eO
	lJ = eI
	lK = eJ
	iy = fG
	H = lF
	bM = eL
	aq = lG
	bN = eN
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = m.G1
	if tc == 0 {
		goto cL
	}
	ar = lH
	eP = lI
	bO = lJ
	a1 = lK
cM:
	tf = m.G1
	if tf == 0 {
		goto cN
	}
	eQ = eP
	eR = bO
	ce = iy
cO:
	tj = m.G1
	if tj == 0 {
		goto cP
	}
	eS = ar
	cN = eQ
	eT = eR
	eU = a1
	cO = bM
	cP = bN
cQ:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(aI == 22) != 0 {
		goto cR
	}
	hH = eS
cS:
	tn = m.G1
	if tn == 0 {
		bP = hH
		l5 = cN
		eV = eT
		hJ = eU
		hK = cO
		a2 = cP
		goto cT
	}
	hI = hH
	lT = cN
	lU = eT
	lV = eU
	lW = cO
	lX = cP
cU:
	to = m.G1
	if to == 0 {
		goto cV
	}
	lZ = hI
	l3 = lU
	l4 = lV
cW:
	bP = lZ
	l5 = lT
	eV = l3
	hJ = l4
	hK = lW
	a2 = lX
cT:
	tp = m.G1
	if tp == 0 {
		goto cX
	}
	aJ = l5
	hL = eV
	as = hJ
	a3 = hK
cY:
	ts = m.G1
	if ts == 0 {
		goto cZ
	}
	cR = hL
	aP = ce
c0:
	tu = m.G1
	if cR != 0 {
		goto c1
	}
	l8 = 1
c2:
	if l8 != 0 {
		goto c3
	}
	hM = cR
c4:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(aI == 24) != 0 {
		goto c5
	}
	cS = hM
c6:
	tC = m.G1
	if tC == 0 {
		goto c7
	}
	ma = H
c8:
	cT = cS
	fI = aP
	eX = ma
c9:
	tE = m.G1
	if tE == 0 {
		goto da
	}
	eY = cT
	fJ = fI
	eZ = eX
r:
	tG = m.G1
	if tG == 0 {
		goto db
	}
	hN = V
	cU = eY
	fK = fJ
	e0 = eZ
s:
	tH = m.G1
	if tH == 0 {
		goto dc
	}
	e1 = bP
	e2 = aJ
	e3 = hN
	e4 = cU
	e5 = as
	fL = fK
	e6 = e0
	e7 = a3
	e8 = a2
h:
	tI = m.G1
	if tI != 0 {
		goto dd
	}
	mc = 0
de:
	bQ = mc
	e9 = e2
	cV = e3
	cW = e4
	cX = e5
	di = fL
	cY = e6
	cZ = e7
	c0 = aq
	c1 = e8
t:
	tJ = m.G1
	if tJ == 0 {
		goto df
	}
	me = ap
	mf = e9
dg:
	fb = me
	fc = bQ
	fd = mf
	fe = cV
	ff = cW
	fg = cX
	fM = di
	fh = cY
	fi = cZ
	c2 = c0
	fj = c1
u:
	tK = m.G1
	if tK == 0 {
		goto dh
	}
	aK = ao
	bR = aH
	mg = fb
	mh = fc
	hO = fd
	mi = fe
	fk = ff
	R = Q
	hP = fg
	bS = aI
	iz = fM
	fl = fh
	W = U
	fm = fi
	hQ = c2
	bT = fj
di:
	tL = m.G1
	if tL == 0 {
		goto dj
	}
	fn = mg
	hR = mh
	hS = mi
dk:
	tM = m.G1
	if tM == 0 {
		goto dl
	}
	mk = fn
	ml = hR
dm:
	fo = mk
	c3 = ml
	mm = hO
	mn = hS
	mo = hP
	m5 = iz
	mp = hQ
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = m.G1
	if tN == 0 {
		goto do
	}
	c4 = mm
	c5 = mn
	fp = mo
	dj = m5
	fq = mp
dp:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(bS == 25) != 0 {
		goto dq
	}
dr:
	tT = m.G1
	if tT == 0 {
		goto ds
	}
	ms = fo
	mt = c3
dt:
	tU = m.G1
	if tU == 0 {
		goto du
	}
	mu = mt
	mv = c5
dv:
	mw = ms
	hW = mu
	hX = c4
	hY = mv
	hZ = fp
	iB = dj
	h0 = fq
dw:
	tX = m.G1
	if tX == 0 {
		goto dx
	}
	mx = mw
	my = fk
	mz = fl
dy:
	bU = mx
	a4 = hW
	mA = hX
	Z = hY
	S = my
	mB = hZ
	iC = iB
	aa = mz
	mC = fm
	mD = h0
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t1 = m.G1
	if t1 == 0 {
		goto dA
	}
	bV = mA
	c6 = mB
	bW = mC
	a5 = mD
dB:
	t4 = m.G1
	if t4 == 0 {
		goto dC
	}
	aL = bV
	aM = c6
	iD = iC
	fs = bW
	a6 = a5
dD:
	t7 = m.G1
	if t7 == 0 {
		goto dE
	}
	aQ = iD
	c7 = fs
dF:
	t9 = m.G1
	if c7 != 0 {
		goto dG
	}
	mJ = 1
dH:
	if mJ == 0 {
		fu = c7
		goto v
	}
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(bS == 26) != 0 {
		goto dI
	}
	ft = c7
dJ:
	ud = m.G1
	if ud == 0 {
		goto dK
	}
	fu = ft
v:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(bS == 27) != 0 {
		goto dL
	}
	c8 = fu
dM:
	uh = m.G1
	if uh == 0 {
		goto dN
	}
	mL = Z
	mM = S
dO:
	h1 = mL
	mN = mM
	m7 = aQ
	mO = c8
dP:
	ui = m.G1
	if ui == 0 {
		goto dQ
	}
	mR = aa
	mS = mO
dR:
	a7 = a4
	bX = aL
	a8 = h1
	a9 = mN
	ba = aM
	bh = m7
	aN = mR
	bb = mS
	bc = a6
c:
	uj = m.G1
	if uj == 0 {
		goto dS
	}
	mU = bU
	mV = bX
dT:
	uk = m.G1
	if uk == 0 {
		goto dU
	}
dV:
	bY = aK
	bZ = bR
	b0 = mU
	bd = a7
	b1 = mV
	b2 = a8
	b3 = a9
	be = R
	b4 = ba
	b5 = bS
	cf = bh
	b6 = aN
	b7 = W
	b8 = bb
	b9 = bc
	ca = bT
f:
	ul = m.G1
	if ul == 0 {
		goto dW
	}
	mW = b0
dX:
	h2 = bY
	fw = bZ
	fx = mW
	mX = bd
	h3 = b1
	fy = b2
	h4 = b3
	fz = be
	h5 = b4
	h6 = b5
	iE = cf
	h7 = b6
	h8 = b7
	h9 = b8
	ia = b9
	ib = ca
dY:
	un = m.G1
	if un != 0 {
		goto dZ
	}
	fA = 0
d0:
	uo = m.G1
	if base.B2i32(uo == 0)|base.B2i32(h6 == 28) != 0 {
		goto d1
	}
d2:
	uq = m.G1
	if uq == 0 {
		I = fA
		J = fz
		goto b
	}
	mY = h2
	ic = fw
	id = fx
	c9 = fA
	ie = h3
	cb = fy
	ig = h4
	da = fz
	ih = h5
	ii = h6
	iF = iE
	ij = h7
	ik = h8
	il = h9
	im = ia
	in = ib
d3:
	ur = m.G1
	if ur == 0 {
		goto d4
	}
	fB = mY
d5:
	ut = m.G1
	if ut == 0 {
		goto d6
	}
	fC = fB
d7:
	uv = m.G1
	if base.B2i32(uv == 0)|base.B2i32(ii == 29) != 0 {
		goto d8
	}
	io = fC
d9:
	uy = m.G1
	if uy == 0 {
		goto ea
	}
	m0 = io
eb:
	m1 = m0
ec:
	uD = m.G1
	if uD == 0 {
		goto ed
	}
	ip = m1
ee:
	uF = m.G1
	if base.B2i32(uF == 0)|base.B2i32(ii == 30) != 0 {
		goto ef
	}
eg:
	I = c9
	J = da
b:
	uH = m.G1
	if uH == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + -64
	nc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(E)))
	ne = *(*int32)(unsafe.Add(a, uint32(E)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(E)+16))
	nh = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ni = *(*int32)(unsafe.Add(a, uint32(E)+24))
	nj = *(*int32)(unsafe.Add(a, uint32(E)+28))
	nk = *(*int32)(unsafe.Add(a, uint32(E)+32))
	uR = *(*int64)(unsafe.Add(a, uint32(E)+36))
	nl = *(*int32)(unsafe.Add(a, uint32(E)+44))
	nm = *(*int32)(unsafe.Add(a, uint32(E)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(E)+52))
	no = *(*int32)(unsafe.Add(a, uint32(E)+56))
	np = *(*int32)(unsafe.Add(a, uint32(E)+60))
	nq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = nd
	dk = nq
	cg = ne
	fP = ng
	iG = nf
	iH = nh
	ad = ni
	iI = nj
	iJ = nk
	iq = uR
	ae = nl
	iK = nm
	af = no
	iL = nn
	w = np
	goto K
a:
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = t
	uK = m.G2
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = uM + 4
	uN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = s
	uO = m.G2
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uO))) = uQ - -64
	m.StepsLeft = b
	return 0
L:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	v = nx
	goto M
N:
	nz = m.G0
	iM = nz - 48
	m.G0 = iM
	iN = *(*int32)(unsafe.Add(a, uint32(bi)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(iO)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	aR = iO
	dl = base.B2i32(iP != 3)
	c = iM
	L = nA
	aS = iP
	ag = iN
	goto O
P:
	if dl != 0 {
		dn = bi
		do = dk
		bl = cg
		dp = fP
		is = iq
		goto W
	}
	iQ = 0
	nC = base.B2i32(cg != L)
	if cg != L {
		I = iQ
		J = c
		goto b
	}
	uS = *(*int64)(unsafe.Add(a, uint32(bi)+64))
	iR = *(*int32)(unsafe.Add(a, uint32(dk)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+17)))
	bj = iR
	dm = base.B2i32(nD&144 == 0)
	fQ = nC
	ch = iQ
	db = uS
	goto Q
R:
	iS = nE
	goto S
T:
	nF = m.G1
	iT = 0
	if base.B2i32(nF == iT)|base.B2i32(v == iT) != 0 {
		goto ei
	}
ej:
	oa = m.G1
	if oa == 0 {
		I = ch
		J = c
		goto b
	}
	goto U
ei:
	iU = 0
	nG = m.G1
	if nG == 2 {
		goto ek
	}
	bk = bj
	ir = db
el:
	nM = m.G1
	if nM == 2 {
		goto em
	}
	iW = iU
en:
	nT = m.G1
	nU = m.G1
	if nU != 0 {
		goto eo
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+17)))
	iX = base.B2i32(nV&144 == 0)
ep:
	if iX != 0 {
		goto eq
	}
	iY = 1
er:
	fR = 0
	nW = m.G1
	if base.B2i32(nW == fR)|base.B2i32(iW == fR) != 0 {
		goto es
	}
	iZ = fR
et:
	if iZ != 0 {
		goto eu
	}
ev:
	nY = m.G1
	if nY == 0 {
		goto ew
	}
w:
	n9 = m.G1
	if n9 == 1 {
		e = bj
		f = dm
		g = fQ
		h = ch
		i = aR
		j = dl
		k = ad
		l = c
		n = L
		u = db
		o = ae
		p = aS
		q = af
		r = ag
		s = w
		t = 0
		goto a
	}
	goto ej
ek:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 12
	nK = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(iV)))
	uT = *(*int64)(unsafe.Add(a, uint32(iV)+4))
	bk = nL
	ir = uT
	goto el
ex:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = 0
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 4
	n5 = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = bk
	*(*int64)(unsafe.Add(a, uint32(i0)+4)) = ir
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 12
	goto w
em:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	iW = nS
	goto en
eo:
	iX = iU
	goto ep
eq:
	iY = nT
	goto er
es:
	iZ = iY
	goto et
eu:
	m.StepsLeft = b - 1
	Fn2367(m, bk)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		goto ex
	}
	goto ev
ew:
	nZ = 4
	*(*uint16)(unsafe.Add(a, uint32(bk)+16)) = uint16(nZ)
	*(*int64)(unsafe.Add(a, uint32(bk))) = ir
	goto w
V:
	oc = 4
	*(*uint16)(unsafe.Add(a, uint32(bj)+16)) = uint16(oc)
	*(*int64)(unsafe.Add(a, uint32(bj))) = db
	I = ch
	J = c
	goto b
X:
	dq = dl
	goto Y
Z:
	if dq != 0 {
		d = dn
		x = do
		bf = is
		goto ag
	}
	uU = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(do)))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+17)))
	bm = i1
	dr = base.B2i32(of&144 == 0)
	dc = uU
	goto aa
ab:
	i2 = og
	goto ac
ad:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(v == 1) != 0 {
		goto ey
	}
ez:
	oM = m.G1
	if oM == 0 {
		goto eA
	}
	goto ae
ey:
	i3 = 0
	oi = m.G1
	if oi == 2 {
		goto eB
	}
	bn = bm
	it = dc
eC:
	oo = m.G1
	if oo == 2 {
		goto eD
	}
	i5 = i3
eE:
	ov = m.G1
	ow = m.G1
	if ow != 0 {
		goto eF
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+17)))
	i6 = base.B2i32(ox&144 == 0)
eG:
	if i6 != 0 {
		goto eH
	}
	i7 = 1
eI:
	fS = 0
	oy = m.G1
	if base.B2i32(oy == fS)|base.B2i32(i5 == fS) != 0 {
		goto eJ
	}
	i8 = fS
eK:
	if i8 != 0 {
		goto eL
	}
eM:
	oA = m.G1
	if oA == 0 {
		goto eN
	}
x:
	ja = 1
	oL = m.G1
	if oL == ja {
		e = bm
		f = dr
		g = bl
		h = dp
		i = aR
		j = dq
		k = ad
		l = c
		n = L
		u = dc
		o = ae
		p = aS
		q = af
		r = ag
		s = w
		t = ja
		goto a
	}
	goto ez
eB:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 12
	om = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(om)))
	on = *(*int32)(unsafe.Add(a, uint32(i4)))
	uV = *(*int64)(unsafe.Add(a, uint32(i4)+4))
	bn = on
	it = uV
	goto eC
eO:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = bn
	*(*int64)(unsafe.Add(a, uint32(i9)+4)) = it
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 12
	goto x
eD:
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or - 4
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	i5 = ou
	goto eE
eF:
	i6 = i3
	goto eG
eH:
	i7 = ov
	goto eI
eJ:
	i8 = i7
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn2367(m, bn)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto eO
	}
	goto eM
eN:
	oB = 4
	*(*uint16)(unsafe.Add(a, uint32(bn)+16)) = uint16(oB)
	*(*int64)(unsafe.Add(a, uint32(bn))) = it
	goto x
eA:
	I = 0
	J = c
	goto b
af:
	oO = 4
	*(*uint16)(unsafe.Add(a, uint32(bm)+16)) = uint16(oO)
	*(*int64)(unsafe.Add(a, uint32(bm))) = dc
	I = 0
	J = c
	goto b
ah:
	ci = dq
	goto ai
aj:
	if ci != 0 {
		Y = x
		P = bl
		kS = dp
		D = aR
		kT = ci
		ee = ad
		aA = L
		aO = bf
		aB = ae
		aC = aS
		aD = af
		am = ag
		aE = w
		goto b6
	}
	ds = aS - 1
	dt = 0
	goto ak
al:
	switch ds {
	case 0, 3:
		f3 = ds
		f4 = dt
		aX = aR
		f5 = ci
		dC = ad
		ak = L
		K = bf
		B = ae
		jE = aS
		C = af
		z = ag
		goto aG
	case 1:
	default:
		I = dt
		J = c
		goto b
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dv != 0 {
		goto eP
	}
	at = du
eQ:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	switch cj {
	case 0:
		aK = d
		bR = x
		mg = du
		mh = dv
		hO = cj
		mi = dw
		fk = ad
		R = c
		hP = L
		bS = v
		iz = bf
		fl = ae
		W = at
		fm = af
		hQ = ag
		bT = w
		goto di
	default:
		h2 = d
		fw = x
		fx = du
		mX = dv
		h3 = cj
		fy = dw
		h4 = ad
		fz = c
		h5 = L
		h6 = v
		iE = bf
		h7 = ae
		h8 = at
		h9 = af
		ia = ag
		ib = w
		goto dY
	case 2:
		goto eR
	}
eP:
	oS = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	at = oS
	goto eQ
eR:
	fT = 0
	oT = base.B2i32(at < 2)
	if at < 2 {
		ao = d
		aH = x
		hG = oT
		cM = fT
		eH = cj
		eI = ad
		Q = c
		eJ = L
		aI = v
		fG = bf
		eK = ae
		U = at
		eL = af
		eM = ag
		eN = w
		eO = fT
		goto cH
	}
	jb = 1
	jc = 0
	jd = fT
	je = cj
	jf = dw
	au = at - jb
	jg = jb
	bo = at
	goto am
ao:
	jn = *(*int32)(unsafe.Add(a, uint32(d)+52))
	oV = *(*int32)(unsafe.Add(a, uint32(jn)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(oV+aT)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	oW = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	jq = 0
	fU = jq
	fV = jq
	dx = jn
	aU = jp
	aw = oW
	ah = jo
	goto ap
aq:
	if aw != 0 {
		aV = fU
		bp = fV
		co = dx
		df = iu
		ai = aU
		aj = ah
		goto d
	}
	ck = 0
	dd = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	oY = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	m2 = *(*int64)(unsafe.Add(a, uint32(oY)+24))
	oZ = base.B2i32(dd != m2)
	if dd != m2 {
		aV = ck
		bp = ck
		co = oZ
		df = dd
		ai = aU
		aj = ah
		goto d
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	o0 = base.B2i32(jr <= 0)
	if jr <= 0 {
		aV = ck
		bp = ck
		co = o0
		df = dd
		ai = aU
		aj = ah
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	dy = js
	fW = ck
	dz = base.B2i32(js == 0)
	de = dd
	goto ar
as:
	if dz != 0 {
		ju = fW
		jv = dz
		jw = aU
		fY = ah
		goto ax
	}
	jt = 24
	dA = dy + jt
	cl = ah + 20
	cm = c + jt
	cn = c + 28
	goto at
au:
	m.StepsLeft = b - 1
	o3 = Fn3737(m, cl, de, dA, cn, cm)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = d
		f = x
		g = aT
		h = dy
		i = dA
		j = cl
		k = au
		l = c
		n = av
		u = de
		o = cm
		p = bo
		q = aw
		r = cn
		s = w
		t = 2
		goto a
	}
	fX = o3
	goto av
aw:
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = o6
	bp = fX
	co = cl
	df = de
	ai = cm
	aj = cn
	goto d
ay:
	jx = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	o8 = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	jy = o8
	jz = 0
	jA = jx
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bp
	cp = c + 32
	aW = c + 44
	bg = base.I64_extend_i32_s(aV)
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3738(m, aW, cp, bg)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		e = d
		f = x
		g = aT
		h = aV
		i = cp
		j = aW
		k = au
		l = c
		n = av
		u = bg
		o = ai
		p = bo
		q = aw
		r = aj
		s = w
		t = 3
		goto a
	}
	goto aD
aE:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dB != 0 {
		hs = d
		ht = x
		hu = aT
		hv = dB
		hw = cp
		hx = aW
		hy = au
		eG = c
		hz = av
		hA = v
		ix = bg
		hB = ai
		hC = bo
		hD = aw
		hE = aj
		hF = w
		goto m
	}
	jB = aT + 4
	jC = base.B2i32(av < au)
	jD = av + 1
	if av < au {
		aT = jB
		jh = dB
		ji = jC
		jj = aW
		av = jD
		iu = bg
		jk = ai
		jl = aw
		jm = aj
		goto an
	}
	fZ = jB
	f0 = dB
	f1 = jC
	f2 = jD
	goto aF
aH:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if f6 != 0 {
		an = d
		cL = x
		hp = f3
		ew = f4
		hq = aX
		hr = f5
		ex = dC
		ey = ak
		fF = K
		ez = B
		bL = f6
		eA = C
		eB = z
		eC = w
		goto q
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jF
	pf = *(*int32)(unsafe.Add(a, uint32(d)+72))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dD = base.B2i32(jG == jF)
	bq = jG
	A = pf
	F = f6
	goto aI
aJ:
	if dD != 0 {
		kp = dD
		gK = bq
		d2 = aX
		d3 = dC
		d4 = ak
		fE = K
		d5 = B
		kq = F
		d6 = C
		d7 = w
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	dE = c + 32
	cq = c + 16
	goto aK
aL:
	m.StepsLeft = b - 1
	pi = Fn3723(m, dE, 25204267, cq)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		e = d
		f = x
		g = dE
		h = bq
		i = aX
		j = A
		k = cq
		l = c
		n = ak
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 4
		goto a
	}
	X = pi
	goto aM
aN:
	if X != 0 {
		pm = *(*int32)(unsafe.Add(a, uint32(aX)))
		dF = pm
		N = c + 44
		goto aO
	}
	pl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bv = X
	a0 = pl
	bw = aX
	bx = cq
	by = ak
	cd = K
	bz = B
	bA = F
	bB = C
	bC = w
	goto e
aP:
	jH = 0
	m.StepsLeft = b - 1
	po = Fn2349(m, dF, X, -1, 161, jH, N, jH)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		e = d
		f = x
		g = X
		h = bq
		i = dF
		j = A
		k = N
		l = c
		n = ak
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 5
		goto a
	}
	ax = po
	goto aQ
aR:
	pr = *(*int32)(unsafe.Add(a, _consts[16]))
	dG = base.B2i32(pr == 0)
	goto aS
aT:
	if dG != 0 {
		jK = dG
		al = ak
		goto aZ
	}
	pt = *(*int32)(unsafe.Add(a, _consts[17]))
	dH = pt
	goto aU
aV:
	m.StepsLeft = b - 1
	pv = m.T0[dH].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		e = d
		f = x
		g = X
		h = ax
		i = dH
		j = A
		k = N
		l = c
		n = ak
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 6
		goto a
	}
	f7 = pv
	goto aW
aX:
	py = 28492568
	pz = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = pz - f7
	pA = 28492604
	pB = *(*int32)(unsafe.Add(a, _consts[19]))
	jI = pB - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = jI
	jJ = jI
	goto aY
a0:
	pD = *(*int32)(unsafe.Add(a, _consts[20]))
	br = pD
	goto a1
a2:
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		e = d
		f = x
		g = X
		h = ax
		i = br
		j = A
		k = N
		l = c
		n = al
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 7
		goto a
	}
	goto a3
a4:
	if ax != 0 {
		bv = X
		a0 = ax
		bw = br
		bx = N
		by = al
		cd = K
		bz = B
		bA = F
		bB = C
		bC = w
		goto e
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = pH
	goto a5
a6:
	m.StepsLeft = b - 1
	pJ = Fn2350(m, y)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		e = d
		f = x
		g = y
		h = ax
		i = br
		j = A
		k = N
		l = c
		n = al
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 8
		goto a
	}
	f8 = pJ
	goto a7
a8:
	dI = f8
	goto a9
ba:
	if dI != 0 {
		gC = ax
		gD = dI
		gE = N
		gF = al
		iw = K
		gG = B
		gH = F
		gI = C
		gJ = w
		goto bS
	}
	if y != 0 {
		goto eS
	}
	f9 = 0
eT:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f9
	pO = *(*int32)(unsafe.Add(a, _consts[21]))
	aY = f9
	cr = pO
	goto bb
eS:
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	f9 = pN
	goto eT
bc:
	jL = pP
	goto bd
be:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(v == 9) != 0 {
		goto eU
	}
	dJ = cr
eV:
	pT = m.G1
	if dJ != 0 {
		goto eW
	}
	jM = 1
eX:
	if jM == 0 {
		dM = dJ
		ga = al
		fD = K
		goto bn
	}
	jN = dJ
	goto bf
eU:
	m.StepsLeft = b - 1
	pR = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		e = d
		f = x
		g = y
		h = aY
		i = cr
		j = A
		k = N
		l = c
		n = al
		u = K
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 9
		goto a
	}
	dJ = pR
	goto eV
eW:
	jM = pT
	goto eX
bg:
	jO = aY << 2
	dK = jO
	dg = base.I64_extend_i32_u(jO)
	goto bh
bi:
	m.StepsLeft = b - 1
	pW = Fn2302(m, dg)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		e = d
		f = x
		g = y
		h = aY
		i = dK
		j = A
		k = N
		l = c
		n = al
		u = dg
		o = B
		p = F
		q = C
		r = z
		s = w
		t = 10
		goto a
	}
	dL = pW
	goto bj
bk:
	jP = pY
	goto bl
bo:
	if aY != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
		bv = y
		a0 = 7
		bw = dM
		bx = N
		by = ga
		cd = fD
		bz = B
		bA = F
		bB = C
		bC = w
		goto e
	}
	gb = dM
	dO = N
	cs = 0
	cc = fD
	goto n
bp:
	jQ = base.B2i32(bs == 0)
	if bs == 0 {
		gb = bs
		dO = jQ
		cs = dN
		cc = iv
		goto n
	}
	base.MemoryFill(m, dN, int32(0), bs)
	jR = jQ
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = cs
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dP = base.B2i32(p2 <= 0)
	goto bs
bt:
	if dP != 0 {
		km = aY
		gv = dP
		gw = dO
		gx = cs
		gy = B
		gz = F
		gA = C
		gB = w
		goto bQ
	}
	gc = 0
	jS = gc
	jT = gc
	jU = gc
	goto bu
bw:
	dS = 27723240
	dT = base.B2i32(y == 0)
	goto bx
by:
	if dT != 0 {
		ay = dS
		gf = dT
		gg = gd
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y)+120))
	p6 = base.B2i32(dU == 0)
	if dU == 0 {
		jZ = p6
		goto y
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(y)+144)))
	jY = base.B2i32(uint32(jX) <= uint32(aZ))
	if uint32(jX) <= uint32(aZ) {
		jZ = jY
		goto y
	}
	ay = dU + bu
	gf = jY
	gg = dU
	goto o
y:
	j0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(j0)+64)) = 25
	ge = jZ
	dV = j0
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2370(m, dV, 25)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		e = d
		f = x
		g = y
		h = dS
		i = aZ
		j = A
		k = ge
		l = c
		n = bt
		u = cc
		o = dV
		p = bu
		q = dQ
		r = z
		s = dR
		t = 11
		goto a
	}
	goto bB
bC:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+16)))
	if gh&8192 != 0 {
		goto eY
	}
eZ:
	dW = base.B2i32(y == 0)
	gi = gh
	goto bD
eY:
	qa = gh&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(ay)+16)) = uint16(qa)
	goto eZ
bE:
	if dW != 0 {
		kd = dW
		gs = gi
		gt = dQ
		gu = dR
		goto bN
	}
	qc = *(*int32)(unsafe.Add(a, uint32(y)+36))
	qd = *(*int32)(unsafe.Add(a, uint32(y)))
	ct = qd
	cu = qc
	goto bF
bG:
	dX = 0
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+83)))
	j2 = base.B2i32(j1 == dX)
	if j1 == dX {
		kc = j2
		gr = dX
		goto bK
	}
	gj = dX
	gk = j2
	goto bH
bI:
	gl = 0
	qg = m.G1
	if qg == 2 {
		goto e0
	}
	O = ct
	dY = cu
e1:
	qn = m.G1
	if qn == 2 {
		goto e2
	}
	j4 = gl
e3:
	qu = m.G1
	if qu == 0 {
		goto e4
	}
	dZ = gl
	j5 = gl
e5:
	qw = m.G1
	if qw == 0 {
		goto e6
	}
	gp = dY
e7:
	qA = m.G1
	j8 = 0
	if base.B2i32(qA == j8)|base.B2i32(j4 == j8) != 0 {
		goto e8
	}
e9:
	qC = m.G1
	if qC == 0 {
		goto fa
	}
	j9 = gp
fb:
	qD = m.G1
	if qD == 0 {
		goto fc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	qO = m.G1
	if qO == 1 {
		e = d
		f = x
		g = y
		h = ay
		i = aZ
		j = A
		k = ct
		l = c
		n = bt
		u = cc
		o = gj
		p = bu
		q = cu
		r = z
		s = gk
		t = 12
		goto a
	}
	kb = gq
	goto bJ
e0:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 8
	qk = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qk)))
	ql = *(*int32)(unsafe.Add(a, uint32(j3)))
	qm = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	O = ql
	dY = qm
	goto e1
fd:
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = 0
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 4
	qK = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = O
	*(*int32)(unsafe.Add(a, uint32(ka)+4)) = gp
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 8
	gq = 0
	goto i
e2:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	j4 = qt
	goto e3
e4:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+83)))
	dZ = qv
	j5 = base.B2i32(dY == 3082)
	goto e5
e6:
	if j5|dZ&255 == 0 {
		j9 = dY
		goto fb
	}
	qx = base.B2i32(dZ&255 == 0)
	if dZ&255 == 0 {
		gn = qx
		goto z
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(O)+220))
	if j6 != 0 {
		gn = j6
		goto z
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+320)) = d0
	*(*uint8)(unsafe.Add(a, uint32(O)+83)) = uint8(d0)
	qy = *(*int32)(unsafe.Add(a, uint32(O)+328))
	j7 = qy - 1
	*(*int32)(unsafe.Add(a, uint32(O)+328)) = j7
	if j7 == d0 {
		goto fe
	}
	gm = d0
ff:
	*(*uint16)(unsafe.Add(a, uint32(O)+332)) = uint16(gm)
	gn = gm
z:
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = 7
	gp = gn
	goto e7
fe:
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(O)+334)))
	gm = qz
	goto ff
e8:
	m.StepsLeft = b - 1
	Fn2370(m, O, 7)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		goto fd
	}
	goto e9
fa:
	gq = 7
	goto i
fc:
	qE = *(*int32)(unsafe.Add(a, uint32(O)+72))
	gq = j9 & qE
	goto i
bL:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = gr
	goto bM
bO:
	qR = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(bt+qR))) = ay
	ke = bt + 4
	kf = bu + 40
	d1 = aZ + 1
	kg = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kh = base.B2i32(d1 < kg)
	if d1 < kg {
		jV = ay
		aZ = d1
		jW = kh
		bt = ke
		gd = gs
		bu = kf
		dQ = gt
		dR = gu
		goto bv
	}
	ki = d1
	kj = kh
	kk = ke
	kl = kf
	goto bP
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = y
	bv = y
	a0 = 0
	bw = gv
	bx = gw
	by = gx
	cd = cc
	bz = gy
	bA = gz
	bB = gA
	bC = gB
	goto e
bT:
	m.StepsLeft = b - 1
	qU = Fn2356(m, y)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		e = d
		f = x
		g = y
		h = gC
		i = gD
		j = A
		k = gE
		l = c
		n = gF
		u = iw
		o = gG
		p = gH
		q = gI
		r = z
		s = gJ
		t = 13
		goto a
	}
	kn = qU
	goto bU
bV:
	ko = qW
	goto bW
bZ:
	qY = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gL = *(*int32)(unsafe.Add(a, uint32(qY)+40))
	kr = 0
	ks = base.B2i32(gL == kr)
	if ks == kr {
		goto fg
	}
	kC = ks
	kD = gK
	kE = d2
	kF = d3
	kG = d4
	kH = gL
fh:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	gR = kC
	gS = kD
	gT = kE
	gU = kF
	gV = kG
	gW = kH
	goto b0
fg:
	d8 = d2
	d9 = d3
	ea = d4
	cv = gL
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if A == 0 {
		goto fj
	}
	qZ = base.B2i32(az == 0)
	if az == 0 {
		gO = qZ
		gP = az
		eb = d8
		ec = d9
		ed = ea
		goto j
	}
	cw = A
	cx = az
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	ku = base.B2i32(gM != cy)
	if ku == 0 {
		goto fl
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[14]))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[14]))))
	q0 = base.B2i32(gN != kv)
	if gN != kv {
		gO = cw
		gP = cx
		eb = q0
		ec = gN
		ed = cy
		goto j
	}
fm:
	kw = 1
	cw = cw + kw
	cx = cx + kw
	goto fk
fn:
	kC = gO
	kD = gP
	kE = eb
	kF = ec
	kG = ed
	kH = gQ
	goto fh
j:
	gQ = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if gQ != 0 {
		d8 = eb
		d9 = ec
		ea = ed
		cv = gQ
		goto fi
	}
	goto fn
A:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = cv
	an = d
	cL = x
	hp = kx
	ew = ky
	hq = kz
	hr = A
	ex = kA
	ey = kB
	fF = fE
	ez = d5
	bL = cv
	eA = d6
	eB = z
	eC = d7
	goto q
fj:
	kt = base.B2i32(az == 0)
	if az == 0 {
		kx = kt
		ky = az
		kz = d8
		kA = d9
		kB = ea
		goto A
	}
	gO = kt
	gP = az
	eb = d8
	ec = d9
	ed = ea
	goto j
fl:
	if cy != 0 {
		goto fm
	}
	kx = cw
	ky = cx
	kz = gM
	kA = ku
	kB = cy
	goto A
b1:
	m.StepsLeft = b - 1
	q2 = Fn2323(m, 25205630, c)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		e = d
		f = x
		g = gR
		h = gS
		i = gT
		j = A
		k = gU
		l = c
		n = gV
		u = fE
		o = d5
		p = gW
		q = d6
		r = z
		s = d7
		t = 14
		goto a
	}
	gX = q2
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = gX
	kI = 1
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	I = gY
	J = c
	goto b
b7:
	gZ = 0
	q7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	q8 = int32(*(*uint16)(unsafe.Add(a, uint32(q7)+16)))
	kU = 1025
	if q8&kU == kU {
		I = gZ
		J = c
		goto b
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if q9 == 1 {
		I = gZ
		J = c
		goto b
	}
	kV = am + 8
	*(*int32)(unsafe.Add(a, uint32(D)+164)) = kV
	g0 = gZ
	ef = kV
	goto b8
b9:
	kW = 1
	m.StepsLeft = b - 1
	rb = Fn3739(m, d, kW)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == kW {
		e = d
		f = Y
		g = P
		h = g0
		i = D
		j = ef
		k = ee
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 15
		goto a
	}
	cz = rb
	goto ca
cb:
	if cz != 0 {
		hl = d
		hm = P
		ev = cz
		hn = ef
		ho = ee
		goto p
	}
	re = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eg = re
	aF = P + 1
	goto cc
cd:
	eh = 0
	rg = m.G1
	if rg == 2 {
		goto fo
	}
	ab = eg
	bD = aF
	g1 = eh
	kX = eh
	kY = eh
fp:
	rq = m.G1
	if rq == 2 {
		goto fq
	}
	g2 = eh
fr:
	rx = m.G1
	if rx == 0 {
		goto fs
	}
	ei = kX
	ej = kY
ft:
	ry = m.G1
	if ry == 0 {
		goto fu
	}
	ek = bD
	g3 = g1
	g4 = ei
fv:
	rA = m.G1
	k4 = 0
	if base.B2i32(rA == k4)|base.B2i32(g2 == k4) != 0 {
		goto fw
	}
fx:
	g5 = ek
	g6 = g3
	g7 = g4
	bE = ej
B:
	rC = m.G1
	if rC == 0 {
		goto fy
	}
	g8 = g5
	k8 = g7
fz:
	rE = m.G1
	if rE == 0 {
		goto fA
	}
	el = g8
	em = g6
fB:
	rH = m.G1
	if rH|em == 0 {
		goto fC
	}
	ha = k8
fD:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(g2 == 1) != 0 {
		goto fE
	}
	la = ha
fF:
	lb = la
fG:
	rM = m.G1
	if rM == 0 {
		goto fH
	}
C:
	rN = m.G1
	if rN == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rX = m.G1
	if rX == 1 {
		e = d
		f = Y
		g = P
		h = cz
		i = D
		j = eg
		k = aF
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 16
		goto a
	}
	aG = lh
	goto ce
fo:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 20
	rk = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(cA)))
	rm = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	ab = rl
	bD = rm
	g1 = rp
	kX = rn
	kY = ro
	goto fp
E:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = lg
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ab
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = le
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = lf
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = ld
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 20
	lh = 0
	goto D
fq:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	g2 = rw
	goto fr
fs:
	ei = base.B2i32(ab == 0)
	ej = 27723240
	goto ft
fu:
	if ei != 0 {
		g5 = bD
		g6 = g1
		g7 = ei
		bE = ej
		goto B
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+120))
	rz = base.B2i32(cB == 0)
	if cB == 0 {
		k2 = rz
		goto F
	}
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+144)))
	k0 = base.B2i32(uint32(kZ) <= uint32(bD))
	if uint32(kZ) <= uint32(bD) {
		k2 = k0
		goto F
	}
	k1 = bD * 40
	g5 = k1
	g6 = k0
	g7 = cB
	bE = cB + k1
	goto B
F:
	k3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k3)+64)) = 25
	ek = k3
	g3 = k2
	g4 = cB
	goto fv
fw:
	m.StepsLeft = b - 1
	Fn2370(m, ek, 25)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == 1 {
		lc = ek
		ld = g3
		le = g4
		lf = ej
		lg = 0
		goto E
	}
	goto fx
fy:
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+16)))
	k6 = 0
	k7 = base.B2i32(k5&8192 == k6)
	if k7 == k6 {
		goto fJ
	}
fK:
	g8 = base.B2i32(ab == 0)
	k8 = k7
	goto fz
fJ:
	rD = k5&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(bE)+16)) = uint16(rD)
	goto fK
fA:
	if g8 != 0 {
		goto C
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	rG = *(*int32)(unsafe.Add(a, uint32(ab)))
	el = rG
	em = rF
	goto fB
fC:
	g9 = 0
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(el)+83)))
	if rI == g9 {
		lb = g9
		goto fG
	}
	ha = g9
	goto fD
fE:
	m.StepsLeft = b - 1
	rK = Fn2361(m, el, em)
	a = m.M
	b = m.StepsLeft
	k9 = 1
	rL = m.G1
	if rL == k9 {
		lc = el
		ld = em
		le = ha
		lf = bE
		lg = k9
		goto E
	}
	la = rK
	goto fF
fH:
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = lb
	goto C
fI:
	lh = bE
	goto D
cf:
	rZ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	en = base.B2i32(rZ == 0)
	goto cg
ch:
	if en != 0 {
		cH = d
		cI = P
		bK = aG
		cJ = en
		cK = aF
		goto g
	}
	li = *(*int32)(unsafe.Add(a, uint32(D)+36))
	lj = base.B2i32(li != 2)
	if li != 2 {
		cH = d
		cI = P
		bK = aG
		cJ = lj
		cK = aF
		goto g
	}
	hb = lj
	goto ci
cj:
	cD = 0
	r2 = m.G1
	if r2 == 2 {
		goto fL
	}
	hc = D
	ac = aG
	lk = cD
	ll = cD
	hd = cD
	he = cD
fM:
	sd = m.G1
	if sd == 2 {
		goto fN
	}
	hf = cD
fO:
	sk = m.G1
	if sk == 0 {
		goto fP
	}
	eo = lk
	bG = ll
fQ:
	sl = m.G1
	if eo != 0 {
		goto fR
	}
	lm = 1
fS:
	if lm == 0 {
		er = bG
		goto k
	}
	sm = m.G1
	ln = 0
	if base.B2i32(sm == ln)|base.B2i32(hf == ln) != 0 {
		goto fT
	}
	ep = he
fU:
	sp = m.G1
	if sp == 0 {
		goto fV
	}
	hg = eo
	cE = hd
fW:
	sq = m.G1
	if sq == 0 {
		goto fX
	}
	hh = hg
fY:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(hf == 1) != 0 {
		goto fZ
	}
	lr = hh
f0:
	eq = lr
l:
	sx = m.G1
	if sx == 0 {
		goto f1
	}
	lt = bG
f2:
	er = lt
k:
	sy = m.G1
	if sy == 0 {
		goto f3
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	sI = m.G1
	if sI == 1 {
		e = d
		f = Y
		g = P
		h = aG
		i = D
		j = hb
		k = aF
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 17
		goto a
	}
	es = ly
	goto ck
fL:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 24
	r6 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	r8 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	r9 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	sa = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	sb = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	sc = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hc = r7
	ac = sc
	lk = r8
	ll = r9
	hd = sa
	he = sb
	goto fM
H:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = lx
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = hc
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = lu
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = lv
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = lw
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 24
	ly = 0
	goto G
fN:
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg - 4
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	hf = sj
	goto fO
fP:
	uW = int64(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	eo = base.B2i32(int64(1)<<(uint(uW)%64)&281474976776193 == 0)
	bG = 0
	goto fQ
fR:
	lm = sl
	goto fS
fT:
	m.StepsLeft = b - 1
	sn = Fn2436(m, ac)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == 1 {
		lu = eo
		lv = hd
		lw = he
		lx = 0
		goto H
	}
	ep = sn
	goto fU
fV:
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+16)))
	hg = base.B2i32(lo&2 == 0)
	cE = lo
	goto fW
fX:
	if hg != 0 {
		goto f4
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	if sr == 1 {
		ss = *(*int32)(unsafe.Add(a, uint32(ac)+12))
		eq = ss
		goto l
	}
f4:
	if cE&16 != 0 {
		goto f5
	}
	lq = cE & 1
	if lq != 0 {
		er = bG
		goto k
	}
	hh = lq
	goto fY
f5:
	lp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if cE&1024 == 0 {
		eq = lp
		goto l
	}
	st = *(*int32)(unsafe.Add(a, uint32(ac)))
	eq = lp + st
	goto l
fZ:
	hi = 1
	m.StepsLeft = b - 1
	sv = Fn2440(m, ac, hi)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == hi {
		lu = hh
		lv = cE
		lw = ep
		lx = hi
		goto H
	}
	lr = sv
	goto f0
f1:
	if eq < 17 {
		er = bG
		goto k
	}
	uX = *(*int64)(unsafe.Add(a, uint32(ep)))
	ls = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	uY = *(*int64)(unsafe.Add(a, uint32(ls)+56))
	uZ = *(*int64)(unsafe.Add(a, uint32(ep+8)))
	u0 = *(*int64)(unsafe.Add(a, uint32(ls - -64)))
	lt = base.B2i32(uX^uY|(uZ^u0) == 0)
	goto f2
f3:
	ly = er
	goto G
cl:
	sK = base.B2i32(es == 0)
	if es == 0 {
		cH = d
		cI = P
		bK = aG
		cJ = sK
		cK = aF
		goto g
	}
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = lz
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lz
	sL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cF = sL
	bI = c + 32
	bJ = c + 44
	goto cm
cn:
	m.StepsLeft = b - 1
	sN = Fn3740(m, D, cF, P, bI, bJ)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		e = cF
		f = Y
		g = P
		h = aG
		i = D
		j = bI
		k = bJ
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 18
		goto a
	}
	cG = sN
	goto co
cp:
	if cG != 0 {
		hj = cF
		hk = P
		goto ct
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	et = sR
	eu = sQ
	goto cq
cr:
	lA = 1
	m.StepsLeft = b - 1
	Fn2451(m, Y, et, eu, lA, -1)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == lA {
		e = et
		f = Y
		g = eu
		h = cG
		i = D
		j = bI
		k = bJ
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 19
		goto a
	}
	goto cs
cu:
	*(*int64)(unsafe.Add(a, uint32(D)+100)) = 0
	hl = hj
	hm = hk
	ev = cG
	hn = bI
	ho = bJ
	goto p
cv:
	m.StepsLeft = b - 1
	Fn2462(m, Y, bK)
	a = m.M
	b = m.StepsLeft
	sW = m.G1
	if sW == 1 {
		e = cH
		f = Y
		g = cI
		h = bK
		i = D
		j = cJ
		k = cK
		l = c
		n = aA
		u = aO
		o = aB
		p = aC
		q = aD
		r = am
		s = aE
		t = 20
		goto a
	}
	goto cw
cx:
	lB = bK
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(D)+164)) = 0
	I = ev
	J = c
	goto b
cA:
	*(*int32)(unsafe.Add(a, uint32(an)+96)) = bL
	s0 = *(*int32)(unsafe.Add(a, uint32(an)+88))
	s1 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(an)+84))
	eD = s2
	eE = s1
	eF = s0
	goto cB
cC:
	m.StepsLeft = b - 1
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32))(m, 27743796, an, cL, eD, eF)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		e = an
		f = cL
		g = eD
		h = ew
		i = eE
		j = eF
		k = ex
		l = c
		n = ey
		u = fF
		o = ez
		p = bL
		q = eA
		r = eB
		s = eC
		t = 21
		goto a
	}
	goto cD
cE:
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(an)+96)) = lC
	I = lC
	J = c
	goto b
cF:
	lD = hx
	goto cG
cI:
	if cM != 0 {
		bY = ao
		bZ = aH
		b0 = hG
		bd = cM
		b1 = eH
		b2 = eO
		b3 = eI
		be = Q
		b4 = eJ
		b5 = aI
		cf = fG
		b6 = eK
		b7 = U
		b8 = eL
		b9 = eM
		ca = eN
		goto f
	}
	s9 = base.B2i32(U <= 0)
	if U <= 0 {
		bY = ao
		bZ = aH
		b0 = s9
		bd = cM
		b1 = eH
		b2 = eO
		b3 = eI
		be = Q
		b4 = eJ
		b5 = aI
		cf = fG
		b6 = eK
		b7 = U
		b8 = eL
		b9 = eM
		ca = eN
		goto f
	}
	ta = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	tb = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	lE = 0
	lF = ta
	lG = tb
	goto cJ
cL:
	lL = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	td = *(*int32)(unsafe.Add(a, uint32(lL)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(td+ap<<2)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	te = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	ar = lM
	eP = lN
	bO = te
	a1 = lL
	goto cM
cN:
	if bO != 0 {
		e1 = ar
		e2 = eP
		e3 = V
		e4 = bO
		e5 = a1
		fL = iy
		e6 = H
		e7 = bM
		e8 = bN
		goto h
	}
	dh = *(*int64)(unsafe.Add(a, uint32(eP)+24))
	tg = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m4 = *(*int64)(unsafe.Add(a, uint32(tg)+24))
	th = base.B2i32(dh != m4)
	if dh != m4 {
		e1 = ar
		e2 = th
		e3 = V
		e4 = bO
		e5 = a1
		fL = dh
		e6 = H
		e7 = bM
		e8 = bN
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ti = base.B2i32(lO <= 0)
	if lO <= 0 {
		e1 = ar
		e2 = ti
		e3 = V
		e4 = bO
		e5 = a1
		fL = dh
		e6 = H
		e7 = bM
		e8 = bN
		goto h
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	eQ = lP
	eR = base.B2i32(lP == 0)
	ce = dh
	goto cO
cP:
	if eR != 0 {
		hI = ar
		lT = eQ
		lU = eR
		lV = a1
		lW = bM
		lX = bN
		goto cU
	}
	lQ = 24
	lR = Q + lQ
	lS = Q + 28
	eS = lS
	cN = eQ + lQ
	eT = lS
	eU = lR
	cO = ar + 20
	cP = lR
	goto cQ
cR:
	m.StepsLeft = b - 1
	tl = Fn3737(m, cO, ce, cN, eS, cP)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		e = ao
		f = aH
		g = ap
		h = eS
		i = cN
		j = V
		k = eT
		l = Q
		n = eU
		u = ce
		o = H
		p = U
		q = cO
		r = aq
		s = cP
		t = 22
		goto a
	}
	hH = tl
	goto cS
cV:
	lY = *(*int32)(unsafe.Add(a, uint32(hI)+36))
	lZ = 0
	l3 = lY + 8
	l4 = lY + 12
	goto cW
cX:
	cQ = *(*int32)(unsafe.Add(a, uint32(hJ)))
	tq = base.B2i32(cQ == 0)
	if cQ == 0 {
		bQ = bP
		e9 = tq
		cV = V
		cW = eV
		cX = cQ
		di = ce
		cY = H
		cZ = hK
		c0 = aq
		c1 = a2
		goto t
	}
	tr = *(*int32)(unsafe.Add(a, uint32(eV)))
	l6 = cQ + aq
	aJ = l6
	hL = base.B2i32(uint32(H) < uint32(l6))
	as = cQ
	a3 = tr
	goto cY
cZ:
	if hL == 0 {
		goto f6
	}
	if H != 0 {
		goto f7
	}
	l7 = 64
f8:
	fH = base.I64_extend_i32_s(l7)
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fH) < uint64(base.I64_extend_i32_u(aJ)) {
		fH = fH << 1
		goto f9
	}
	tt = *(*int32)(unsafe.Add(a, _consts[21]))
	cR = tt
	aP = fH
	goto c0
f6:
	cT = V
	fI = ce
	eX = H
	goto c9
f7:
	l7 = H
	goto f8
c1:
	l8 = tu
	goto c2
c3:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(aI == 23) != 0 {
		goto ga
	}
	eW = cR
gb:
	ty = m.G1
	if eW != 0 {
		goto gc
	}
	l9 = 1
gd:
	if l9 == 0 {
		eY = eW
		fJ = aP
		eZ = H
		goto r
	}
	hM = eW
	goto c4
ga:
	m.StepsLeft = b - 1
	tw = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		e = ao
		f = aH
		g = ap
		h = bP
		i = aJ
		j = V
		k = cR
		l = Q
		n = as
		u = aP
		o = H
		p = U
		q = a3
		r = aq
		s = a2
		t = 23
		goto a
	}
	eW = tw
	goto gb
gc:
	l9 = ty
	goto gd
c5:
	m.StepsLeft = b - 1
	tA = Fn2305(m, V, aP)
	a = m.M
	b = m.StepsLeft
	tB = m.G1
	if tB == 1 {
		e = ao
		f = aH
		g = ap
		h = bP
		i = aJ
		j = V
		k = hM
		l = Q
		n = as
		u = aP
		o = H
		p = U
		q = a3
		r = aq
		s = a2
		t = 24
		goto a
	}
	cS = tA
	goto c6
c7:
	tD = base.B2i32(cS == 0)
	if cS == 0 {
		eY = cS
		fJ = aP
		eZ = tD
		goto r
	}
	ma = base.I32_wrap_i64(aP)
	goto c8
da:
	tF = base.B2i32(as == 0)
	if as == 0 {
		hN = tF
		cU = cT
		fK = fI
		e0 = eX
		goto s
	}
	mb = cT + aq
	base.MemoryCopy(m, mb, a3, as)
	hN = mb
	cU = cT
	fK = fI
	e0 = eX
	goto s
db:
	fb = ap
	fc = 7
	fd = aJ
	fe = V
	ff = eY
	fg = as
	fM = fJ
	fh = eZ
	fi = a3
	c2 = aq
	fj = a2
	goto u
dc:
	bQ = bP
	e9 = aJ
	cV = cU
	cW = cU
	cX = as
	di = fK
	cY = e0
	cZ = a3
	c0 = aJ
	c1 = a2
	goto t
dd:
	mc = e1
	goto de
df:
	if bQ != 0 {
		fb = ap
		fc = bQ
		fd = e9
		fe = cV
		ff = cW
		fg = cX
		fM = di
		fh = cY
		fi = cZ
		c2 = c0
		fj = c1
		goto u
	}
	fa = ap + 1
	md = base.B2i32(fa < U)
	if fa < U {
		ap = fa
		lH = bQ
		lI = md
		V = cV
		lJ = cW
		lK = cX
		iy = di
		H = cY
		bM = cZ
		aq = c0
		bN = c1
		goto cK
	}
	me = fa
	mf = md
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = c2
	bY = ao
	bZ = aH
	b0 = fb
	bd = fc
	b1 = fd
	b2 = fe
	b3 = ff
	be = Q
	b4 = fg
	b5 = aI
	cf = fM
	b6 = fh
	b7 = U
	b8 = fi
	b9 = c2
	ca = fj
	goto f
dj:
	mj = 0
	fn = base.B2i32(W < 2)
	hR = mj
	hS = mj
	goto dk
dl:
	if fn != 0 {
		mw = fn
		hW = hR
		hX = hO
		hY = hS
		hZ = hP
		iB = iz
		h0 = hQ
		goto dw
	}
	mk = W - 1
	ml = 0
	goto dm
do:
	m6 = 0
	hT = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	tO = *(*int32)(unsafe.Add(a, uint32(hT)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(c3+tO)))
	mq = *(*int32)(unsafe.Add(a, uint32(hU)))
	tP = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	if tP != 0 {
		iA = m6
		goto I
	}
	u1 = *(*int64)(unsafe.Add(a, uint32(mq)+24))
	tQ = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	u2 = *(*int64)(unsafe.Add(a, uint32(tQ)+24))
	if u1 != u2 {
		iA = m6
		goto I
	}
	u3 = int64(*(*int32)(unsafe.Add(a, uint32(hU)+8)))
	iA = u3
I:
	c4 = R + 32
	c5 = R + 44
	fp = hT
	dj = iA
	fq = hU
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3738(m, c5, c4, dj)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		e = aK
		f = bR
		g = fo
		h = c3
		i = c4
		j = c5
		k = fk
		l = R
		n = fp
		u = dj
		o = fl
		p = W
		q = fm
		r = fq
		s = bT
		t = 25
		goto a
	}
	goto dr
ds:
	mr = c3 + 4
	hV = fo - 1
	if hV != 0 {
		fo = hV
		c3 = mr
		mm = c4
		mn = c5
		mo = fp
		m5 = dj
		mp = fq
		goto dn
	}
	ms = hV
	mt = mr
	goto dt
du:
	tV = *(*int32)(unsafe.Add(a, uint32(R)+32))
	tW = *(*int32)(unsafe.Add(a, uint32(R)+44))
	mu = tW
	mv = tV
	goto dv
dx:
	tY = base.B2i32(W <= 0)
	if W <= 0 {
		bY = aK
		bZ = bR
		b0 = tY
		bd = hW
		b1 = hX
		b2 = hY
		b3 = fk
		be = R
		b4 = hZ
		b5 = bS
		cf = iB
		b6 = fl
		b7 = W
		b8 = fm
		b9 = h0
		ca = bT
		goto f
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(R)+40))
	t0 = *(*int32)(unsafe.Add(a, uint32(R)+36))
	mx = 0
	my = tZ
	mz = t0
	goto dy
dA:
	mE = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	t2 = *(*int32)(unsafe.Add(a, uint32(mE)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(t2+bU<<2)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	t3 = *(*int32)(unsafe.Add(a, uint32(mG)+4))
	bV = mG
	c6 = mE
	bW = t3
	a5 = mF
	goto dB
dC:
	if bW != 0 {
		a7 = a4
		bX = bV
		a8 = Z
		a9 = S
		ba = c6
		bh = iC
		aN = aa
		bb = bW
		bc = a5
		goto c
	}
	fN = *(*int64)(unsafe.Add(a, uint32(bV)+24))
	t5 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	u4 = *(*int64)(unsafe.Add(a, uint32(t5)+24))
	if fN != u4 {
		a7 = a4
		bX = bV
		a8 = Z
		a9 = S
		ba = c6
		bh = fN
		aN = aa
		bb = bW
		bc = a5
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if fr == 0 {
		a7 = a4
		bX = bV
		a8 = Z
		a9 = S
		ba = fr
		bh = fN
		aN = aa
		bb = bW
		bc = a5
		goto c
	}
	mH = fr + aa
	t6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aL = mH
	aM = fr
	iD = fN
	fs = base.B2i32(uint32(mH) <= uint32(S))
	a6 = t6
	goto dD
dE:
	if fs != 0 {
		h1 = Z
		mN = S
		m7 = iD
		mO = fs
		goto dP
	}
	if S != 0 {
		goto ge
	}
	mI = 64
gf:
	fO = base.I64_extend_i32_s(mI)
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(fO) < uint64(base.I64_extend_i32_u(aL)) {
		fO = fO << 1
		goto gg
	}
	t8 = *(*int32)(unsafe.Add(a, _consts[21]))
	aQ = fO
	c7 = t8
	goto dF
ge:
	mI = S
	goto gf
dG:
	mJ = t9
	goto dH
dI:
	m.StepsLeft = b - 1
	ub = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		e = aK
		f = bR
		g = bU
		h = a4
		i = aL
		j = Z
		k = S
		l = R
		n = aM
		u = aQ
		o = aa
		p = W
		q = c7
		r = a6
		s = bT
		t = 26
		goto a
	}
	ft = ub
	goto dJ
dK:
	mK = base.B2i32(ft == 0)
	if ft == 0 {
		fu = mK
		goto v
	}
	a7 = 7
	bX = aL
	a8 = Z
	a9 = S
	ba = aM
	bh = aQ
	aN = aa
	bb = mK
	bc = a6
	goto c
dL:
	m.StepsLeft = b - 1
	uf = Fn2305(m, Z, aQ)
	a = m.M
	b = m.StepsLeft
	ug = m.G1
	if ug == 1 {
		e = aK
		f = bR
		g = bU
		h = a4
		i = aL
		j = Z
		k = S
		l = R
		n = aM
		u = aQ
		o = aa
		p = W
		q = fu
		r = a6
		s = bT
		t = 27
		goto a
	}
	c8 = uf
	goto dM
dN:
	if c8 != 0 {
		mL = c8
		mM = base.I32_wrap_i64(aQ)
		goto dO
	}
	a7 = 7
	bX = aL
	a8 = Z
	a9 = S
	ba = aM
	bh = aQ
	aN = aa
	bb = c8
	bc = a6
	goto c
dQ:
	mP = 0
	mQ = base.B2i32(aM == mP)
	if mQ == mP {
		goto gh
	}
gi:
	mR = aL
	mS = mQ
	goto dR
gh:
	base.MemoryCopy(m, h1+aa, a6, aM)
	goto gi
dS:
	fv = bU + 1
	mT = base.B2i32(W != fv)
	if W != fv {
		bU = fv
		a4 = a7
		mA = mT
		Z = a8
		S = a9
		mB = ba
		iC = bh
		aa = aN
		mC = bb
		mD = bc
		goto dz
	}
	mU = fv
	mV = mT
	goto dT
dU:
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = aN
	goto dV
dW:
	if bd != 0 {
		mY = bY
		ic = bZ
		id = b0
		c9 = bd
		ie = b1
		cb = b2
		ig = b3
		da = be
		ih = b4
		ii = b5
		iF = cf
		ij = b6
		ik = b7
		il = b8
		im = b9
		in = ca
		goto d3
	}
	um = *(*int32)(unsafe.Add(a, uint32(be)+36))
	mW = um
	goto dX
dZ:
	fA = mX
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2451(m, fw, fy, fx, 0, 1448)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		e = h2
		f = fw
		g = fx
		h = fA
		i = h3
		j = fy
		k = h4
		l = fz
		n = h5
		u = iE
		o = h7
		p = h8
		q = h9
		r = ia
		s = ib
		t = 28
		goto a
	}
	goto d2
d4:
	if cb == 0 {
		I = c9
		J = da
		goto b
	}
	us = *(*int32)(unsafe.Add(a, _consts[16]))
	fB = base.B2i32(us == 0)
	goto d5
d6:
	if fB != 0 {
		m1 = fB
		goto ec
	}
	uu = *(*int32)(unsafe.Add(a, _consts[17]))
	fC = uu
	goto d7
d8:
	m.StepsLeft = b - 1
	uw = m.T0[fC].(func(*base.Module, int32) int32)(m, cb)
	a = m.M
	b = m.StepsLeft
	ux = m.G1
	if ux == 1 {
		e = fC
		f = ic
		g = id
		h = c9
		i = ie
		j = cb
		k = ig
		l = da
		n = ih
		u = iF
		o = ij
		p = ik
		q = il
		r = im
		s = in
		t = 29
		goto a
	}
	io = uw
	goto d9
ea:
	uz = 28492568
	uA = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = uA - io
	uB = 28492604
	uC = *(*int32)(unsafe.Add(a, _consts[19]))
	mZ = uC - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = mZ
	m0 = mZ
	goto eb
ed:
	uE = *(*int32)(unsafe.Add(a, _consts[20]))
	ip = uE
	goto ee
ef:
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32))(m, cb)
	a = m.M
	b = m.StepsLeft
	uG = m.G1
	if uG == 1 {
		e = ip
		f = ic
		g = id
		h = c9
		i = ie
		j = cb
		k = ig
		l = da
		n = ih
		u = iF
		o = ij
		p = ik
		q = il
		r = im
		s = in
		t = 30
		goto a
	}
	goto eg
eh:
	m.G0 = J + 48
	m.StepsLeft = b
	return I
}
func Fn3748(m *base.Module, l0 int32) int32 {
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
	gS = m1
	cS = k
	cT = k
	ad = k
	cU = k
	cV = k
	ae = k
	au = m1
	eT = k
	cW = k
	cX = k
	ax = k
	af = k
	ag = k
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
	m3 = cE
	ig = ae
	bX = af
	bY = ag
ah:
	ih = fd
	fg = dd
	fh = fe
	bD = ie
	fi = aC
	ii = ff
	bj = m3
	bq = ab
	fj = ad
	br = aD
	ac = ig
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
	bk = bj
	bc = br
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
	cK = bk
	d0 = lM
	d1 = R
	d2 = bc
	d3 = lN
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
	bm = eQ
	bg = bX
	bh = bY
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
	eR = a6
	eq = a5
	er = bd
	es = be
	et = bf
	eS = bm
	eu = V
	ev = bg
	ew = bh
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
	cL = eR
	cr = eq
	cs = er
	ct = es
	cu = et
	cM = eS
	cv = eu
	cw = ev
	cx = ew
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
	gX = cL
	gw = cr
	gx = cs
	gy = ct
	gz = cu
	gY = cM
	gA = cv
	gB = cw
	gC = cx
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
	av = gX
	an = gw
	ao = gx
	ap = gy
	aq = gz
	aw = gY
	ar = gA
	as = gB
	at = gC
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
	gS = qS
	cS = nl
	cT = nm
	ad = nn
	cU = no
	cV = np
	ae = nq
	au = qT
	eT = nr
	cW = ns
	cX = nt
	ax = nu
	af = nv
	ag = nw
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
	qU = Fn3798(m, g)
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
		O = gS
		A = cS
		B = cT
		C = ad
		D = cU
		E = cV
		F = ae
		P = au
		G = eT
		H = cW
		I = cX
		J = ax
		K = af
		L = ag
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
	nO = Fn3837(m, g, 10)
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
		O = by
		A = cS
		B = cT
		C = ad
		D = cU
		E = cV
		F = ae
		P = au
		G = n
		H = cW
		I = cX
		J = ax
		K = af
		L = ag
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
	eR = by
	eq = ab
	er = ad
	es = aD
	et = ae
	eS = au
	eu = ax
	ev = af
	ew = ag
	goto bu
c0:
	n2 = *(*int32)(unsafe.Add(a, _consts[21]))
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
		gX = by
		gw = ab
		gx = ad
		gy = aD
		gz = ae
		gY = au
		gA = ax
		gB = af
		gC = ag
		goto B
	}
	hW = da
	goto Z
c1:
	m.StepsLeft = b - 1
	n5 = Fn2296(m)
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
		O = by
		A = ab
		B = j
		C = ad
		D = h
		E = aD
		F = ae
		P = au
		G = n
		H = q
		I = o
		J = ax
		K = af
		L = ag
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
	oa = Fn2302(m, cE)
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
		O = cE
		A = ab
		B = j
		C = ad
		D = h
		E = aD
		F = ae
		P = au
		G = n
		H = q
		I = o
		J = ax
		K = af
		L = ag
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
		gX = cE
		gw = ab
		gx = ad
		gy = aD
		gz = ae
		gY = au
		gA = ax
		gB = af
		gC = ag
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
		bm = au
		bg = af
		bh = ag
		a6 = 1
		goto aL
	}
	ie = dd + de
	m3 = 0
	ig = 0
	bX = j - 1
	bY = d + 32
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
	cK = bj
	d0 = bq
	d1 = fj
	d2 = br
	d3 = ac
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
	om = *(*int32)(unsafe.Add(a, _consts[21]))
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
	op = Fn2296(m)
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
		O = bj
		A = bq
		B = j
		C = R
		D = h
		E = br
		F = ac
		P = bN
		G = n
		H = q
		I = o
		J = V
		K = bX
		L = bY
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
	ou = Fn2302(m, cF)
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
		O = bj
		A = bq
		B = j
		C = R
		D = h
		E = br
		F = ac
		P = cF
		G = n
		H = q
		I = o
		J = V
		K = bX
		L = bY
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
	cK = bj
	d0 = bq - Q
	d1 = R
	d2 = br
	d3 = ac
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
		bk = bj
		bc = br
		bl = cG
		goto o
	}
	i7 = du
	i8 = Q
	bG = dt
	i9 = a8
	cH = bj
	bH = 0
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
		bk = cH
		bc = bH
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
		bk = cI
		bc = bH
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
		bk = cI
		bc = bH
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
		cH = cI
		bH = lz
		gV = cJ
		goto dH
	}
	bI = ly
	a9 = a3
	ba = ce
	bb = bs
	a4 = 0
	bk = cI
	bc = lz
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
		cK = bk
		d0 = f8
		d1 = R
		d2 = bc
		d3 = ac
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
		bj = bk
		bq = f8
		fj = R
		br = bc
		ac = dT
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
		cL = a6
		cr = a5
		cs = bd
		ct = be
		cu = bf
		cM = bm
		cv = V
		cw = bg
		cx = bh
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
	o3 = *(*int32)(unsafe.Add(a, _consts[16]))
	d9 = base.B2i32(o3 == 0)
	goto aW
aX:
	if d9 != 0 {
		ge = ch
		l2 = d9
		goto a3
	}
	o5 = *(*int32)(unsafe.Add(a, _consts[17]))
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
		O = a6
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		P = bm
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		N = 6
		goto a
	}
	gd = o7
	goto a0
a1:
	pa = 28492568
	pb = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = pb - gd
	pc = 28492604
	pd = *(*int32)(unsafe.Add(a, _consts[19]))
	lZ = pd - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = lZ
	l1 = lZ
	goto a2
a4:
	pf = *(*int32)(unsafe.Add(a, _consts[20]))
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
		O = a6
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		P = bm
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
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
	pm = *(*int32)(unsafe.Add(a, _consts[16]))
	eh = base.B2i32(pm == 0)
	goto bf
bg:
	if eh != 0 {
		mf = eh
		gg = ee
		goto bm
	}
	po = *(*int32)(unsafe.Add(a, _consts[17]))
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
		O = a6
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		P = bm
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
		N = 8
		goto a
	}
	gf = pq
	goto bj
bk:
	pt = 28492568
	mb = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = mb - gf
	pu = 28492604
	pv = *(*int32)(unsafe.Add(a, _consts[19]))
	mc = pv - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = mc
	md = mc
	me = mb
	goto bl
bn:
	px = *(*int32)(unsafe.Add(a, _consts[20]))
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
		O = a6
		A = a5
		B = j
		C = bd
		D = h
		E = be
		F = bf
		P = bm
		G = n
		H = q
		I = o
		J = V
		K = bg
		L = bh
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
		av = a6
		an = a5
		ao = bd
		ap = be
		aq = bf
		aw = bm
		ar = V
		as = bg
		at = bh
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
	Fn3765(m, ck, 25372965, c)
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
		O = eR
		A = eq
		B = j
		C = er
		D = h
		E = es
		F = et
		P = eS
		G = n
		H = q
		I = o
		J = eu
		K = ev
		L = ew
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
	av = eR
	an = eq
	ao = er
	ap = es
	aq = et
	aw = eS
	ar = eu
	as = ev
	at = ew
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
		av = cL
		an = cr
		ao = cs
		ap = ct
		aq = cu
		aw = cM
		ar = cv
		as = cw
		at = cx
		goto p
	}
	mv = mu
	goto fh
bD:
	m.StepsLeft = b - 1
	pI = Fn3743(m, n, ey)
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
		O = cL
		A = cr
		B = j
		C = cs
		D = h
		E = ct
		F = cu
		P = cM
		G = n
		H = q
		I = o
		J = cv
		K = cw
		L = cx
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
	av = cL
	an = cr
	ao = cs
	ap = ct
	aq = cu
	aw = cM
	ar = cv
	as = cw
	at = cx
	goto p
bG:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 7
	mw = 0
	goto bH
bI:
	pN = *(*int32)(unsafe.Add(a, _consts[16]))
	eB = base.B2i32(pN == 0)
	goto bJ
bK:
	if eB != 0 {
		mB = eB
		gE = bv
		goto bQ
	}
	pP = *(*int32)(unsafe.Add(a, _consts[17]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		N = 12
		goto a
	}
	gD = pR
	goto bN
bO:
	pU = 28492568
	mx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = mx - gD
	pV = 28492604
	pW = *(*int32)(unsafe.Add(a, _consts[19]))
	my = pW - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = my
	mz = my
	mA = mx
	goto bP
bR:
	pY = *(*int32)(unsafe.Add(a, _consts[20]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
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
	p7 = *(*int32)(unsafe.Add(a, _consts[16]))
	eH = base.B2i32(p7 == 0)
	goto b3
b4:
	if eH != 0 {
		gL = cz
		mK = eH
		goto ca
	}
	p9 = *(*int32)(unsafe.Add(a, _consts[17]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		N = 14
		goto a
	}
	gK = qb
	goto b7
b8:
	qe = 28492568
	qf = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = qf - gK
	qg = 28492604
	qh = *(*int32)(unsafe.Add(a, _consts[19]))
	mI = qh - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = mI
	mJ = mI
	goto b9
cb:
	qj = *(*int32)(unsafe.Add(a, _consts[20]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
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
	qq = *(*int32)(unsafe.Add(a, _consts[16]))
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
	qs = *(*int32)(unsafe.Add(a, _consts[17]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
		N = 16
		goto a
	}
	gO = qu
	goto cq
cr:
	qx = 28492568
	qy = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = qy - gO
	qz = 28492604
	qA = *(*int32)(unsafe.Add(a, _consts[19]))
	mV = qA - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = mV
	mW = mV
	goto cs
cu:
	qC = *(*int32)(unsafe.Add(a, _consts[20]))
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
		O = av
		A = an
		B = j
		C = ao
		D = h
		E = ap
		F = aq
		P = aw
		G = n
		H = q
		I = o
		J = ar
		K = as
		L = at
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
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, uQ, uR, uS, uT, uU, j, uV, uW, uX, uY, uZ, u0, u1, u2, u3 int32
	var u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj int32
	var vk, vl, vm, vn, e, s, l, ax, n, ao, fw, br, k1, k2, k3, bs int32
	var cx, k4, k5, k6, k7, cy, cz, cA, cB, ap, ay, az, cC, cD, G, k8 int32
	var k9, vo, vp, vq, vr, vs, vt, vu, E, vv, vw, cE, la, lb, fx, lc int32
	var cF, ld, le, c, d, a5, bM, i, o, q, u, v, vx, fy, vy, lf int32
	var vz, cG, cH, vA, lg, bN, vB, vC, vD, vE, vF, a6, vG, vH, vI, vJ int32
	var vK, vL, vM, fz, bO, fA, lh, li, cI, cJ, vN, vO, vP, vQ, vR, vS int32
	var vT, cK, vU, vV, lj, cL, cM, vW, vX, cN, vY, lk, ll, vZ, v0, bP int32
	var v1, lm, cO, v2, ln, v3, lo, v4, a7, v5, lp, v6, lq, fB, fC, v7 int32
	var v8, v9, fD, wa, fE, fF, fG, fH, fI, wb, wc, wd, we, wf, wg, a8 int32
	var wh, wi, wj, lr, wk, ls, lt, lu, wl, lv, f, aq, wm, lw, aO, cP int32
	var bQ, aA, A, cQ, cR, cS, lx, fJ, fK, fL, ly, fM, lz, lA, lB, fN int32
	var fO, lC, lD, lE, lF, lG, fP, lH, fQ, lI, fR, cT, cU, fS, lJ, lK int32
	var lL, lM, lN, fT, fU, fV, lO, lP, bt, lQ, lR, aP, cV, fW, lS, fX int32
	var fY, lT, wn, lU, lV, fZ, lW, f0, lX, f1, cW, cX, wo, f2, wp, lY int32
	var wq, lZ, wr, l8, l9, cY, ma, bu, f3, bR, a9, bS, f4, mb, mc, md int32
	var f5, me, mf, mg, cZ, mh, ws, mi, f6, mj, mk, bT, ml, ba, wt, c0 int32
	var mm, mn, wu, mo, wv, f7, ww, mp, mq, bv, bw, bx, by, c1, f8, f9 int32
	var ga, gb, h, bU, gc, w, aQ, ar, as, wx, c2, bV, bW, bX, bY, bZ int32
	var wy, wz, mr, wA, c3, wB, wC, wD, wE, wF, wG, wH, c4, c5, c6, c7 int32
	var c8, c9, wI, wJ, da, db, dc, dd, de, df, wK, ms, mt, mu, mv, gd int32
	var ge, wL, gf, dg, dh, di, mw, gg, gh, gi, mx, gj, my, mz, mA, gk int32
	var gl, mB, mC, mD, mE, mF, gm, mG, gn, mH, gp, dj, dk, gq, mI, mJ int32
	var mK, mL, mM, gr, gs, gt, mN, mO, mP, mQ, aR, dl, gu, mR, gv, gw int32
	var mS, wM, mT, mU, gx, mV, gy, mW, gz, dm, dn, wN, gA, wO, mX, wP int32
	var mY, wQ, mZ, m0, do, m1, bz, m2, b0, b1, gB, m3, m4, m5, m6, m7 int32
	var dp, m8, wR, gC, gD, m9, bb, wS, dq, na, nb, wT, nc, wU, nd, wV int32
	var ne, nf, dr, b2, b3, b4, aS, b5, b6, wW, wX, wY, ds, wZ, w0, w1 int32
	var w2, w3, w4, w5, dt, du, dv, dw, dx, dy, dz, dA, w6, w7, ng, dB int32
	var dC, dD, nh, dE, dF, dG, w8, b7, w9, ni, nj, nk, nl, nm, nn, no int32
	var np, nq, b8, dH, b9, xa, bA, bc, ca, gE, nr, ns, dI, xb, dJ, dK int32
	var xc, nt, dL, nu, nv, nw, gF, dM, nx, xd, ny, dN, xe, nz, nA, cb int32
	var nB, xf, nC, nD, bd, xg, dO, nE, nF, xh, nG, xi, gG, xj, nH, nI int32
	var gH, nJ, nK, nL, nM, nN, nO, nP, be, aT, aU, aV, aW, x, aX, aY int32
	var aZ, xk, xl, nQ, dP, aB, g, dQ, cc, a0, cd, a1, a2, ce, cf, cg int32
	var xm, xn, xo, dR, xp, xq, xr, xs, xt, xu, xv, dS, dT, dU, dV, dW int32
	var dX, xw, xx, nR, nS, nT, nU, nV, nW, xy, gI, gJ, bf, dY, dZ, d0 int32
	var nX, gK, gL, gM, nY, gN, nZ, gO, gP, gQ, n0, n1, n2, n3, aC, gR int32
	var gS, n4, n5, gT, gU, xz, n6, n7, gV, n8, gW, n9, gX, d1, d2, xA int32
	var gY, xB, oa, xC, ob, xD, oc, od, d3, oe, of, d4, og, oh, gZ, bg int32
	var d5, d6, d7, oi, g0, g1, g2, oj, g3, ok, g4, g5, g6, ol, om, on int32
	var oo, aD, g7, g8, op, oq, g9, ha, xE, or, os, hb, ot, hc, ou, hd int32
	var d8, d9, xF, he, xG, ov, xH, ow, xI, ox, oy, ea, oz, oA, eb, oB int32
	var hf, hg, bh, ec, ed, ee, oC, hh, hi, hj, oD, hk, oE, hl, hm, hn int32
	var oF, oG, oH, oI, aE, ho, hp, oJ, oK, hq, hr, xJ, oL, oM, hs, oN int32
	var ht, oO, hu, ef, eg, xK, hv, xL, oP, xM, oQ, xN, oR, oS, eh, oT int32
	var oU, ei, oV, oW, F, p, ch, ej, ci, cj, ck, cl, cm, cn, xO, xP int32
	var xQ, ek, xR, xS, xT, xU, xV, xW, xX, el, em, en, eo, ep, eq, xY int32
	var xZ, oX, oY, oZ, o0, o1, o2, x0, r, er, hw, hx, bi, es, et, eu int32
	var o3, hy, hz, hA, o4, hB, o5, hC, hD, hE, o6, o7, o8, o9, aF, hF int32
	var hG, pa, pb, hH, hI, x1, pc, pd, hJ, pe, hK, pf, hL, ev, ew, x2 int32
	var hM, x3, pg, x4, ph, x5, pi, pj, ex, pk, pl, ey, pm, pn, at, hN int32
	var aG, bj, ez, eA, eB, po, hO, hP, hQ, pp, hR, pq, hS, hT, hU, pr int32
	var ps, co, pt, pu, aH, hV, hW, pv, pw, hX, hY, x6, px, py, hZ, pz int32
	var h0, pA, h1, eC, eD, x7, h2, x8, pB, x9, pC, ya, pD, pE, eE, pF int32
	var pG, eF, h3, h4, au, h5, aI, bk, eG, eH, eI, pH, h6, h7, h8, pI int32
	var h9, pJ, ia, ib, ic, pK, pL, cp, pM, pN, aJ, id, pO, pP, ie, ig int32
	var yb, pQ, pR, ih, pS, ii, pT, ij, eJ, eK, yc, ik, yd, pU, ye, pV int32
	var yf, pW, pX, eL, pY, il, eM, yg, pZ, p0, p1, y, B, eN, eO, eP int32
	var p2, im, in, io, p3, p4, p5, p6, p7, p8, ip, iq, p9, qa, qb, qc int32
	var qd, ir, qe, is, qf, it, eQ, eR, iu, qg, qh, qi, qj, qk, iv, iw int32
	var ix, ql, qm, bB, qn, a3, iy, qo, iz, iA, qp, yh, qq, qr, iB, qs int32
	var iC, qt, iD, eS, eT, yi, iE, yj, qu, yk, qv, yl, qw, qx, eU, qy int32
	var qz, iF, iG, av, iH, aK, bl, eV, eW, eX, qA, iI, iJ, iK, qB, iL int32
	var qC, iM, iN, iO, qD, qE, cq, qF, qG, aL, iP, qH, qI, iQ, iR, ym int32
	var qJ, qK, iS, qL, iT, qM, iU, eY, eZ, yn, iV, yo, qN, yp, qO, yq int32
	var qP, qQ, e0, qR, qS, qT, qU, iW, qV, qW, e1, cr, qX, qY, iX, qZ int32
	var q0, q1, iY, q2, yr, q3, e2, cs, q4, q5, iZ, q6, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ys, q7 int32
	var yt, yu, yv, yw, yx, q8, yy, yz, ji, q9, yA, yB, yC, yD, yE, yF int32
	var yG, ra, yH, yI, e3, yJ, jj, jk, yK, rb, yL, yM, yN, yO, yP, yQ int32
	var yR, yS, rc, yT, yU, yV, yW, yX, jl, jm, jn, jo, jp, rd, jq, re int32
	var jr, js, rf, rg, rh, jt, ju, jv, jw, ri, rj, rk, rl, rm, rn, ro int32
	var rp, rq, rr, rs, rt, yY, ru, yZ, y0, y1, y2, y3, rv, y4, y5, jx int32
	var rw, y6, y7, y8, y9, za, zb, zc, rx, zd, ze, e4, zf, jy, jz, zg int32
	var ry, zh, zi, zj, zk, zl, zm, zn, zo, rz, zp, zq, zr, zs, zt, jA int32
	var rA, jB, jC, jD, jE, jF, ct, jG, jH, jI, zu, rB, rC, jJ, rD, e5 int32
	var e6, jK, e7, jL, jM, jN, jO, jP, zv, rE, rF, rG, rH, e8, jQ, jR int32
	var jS, jT, jU, bm, jV, cu, bC, e9, zw, rI, fa, jW, jX, jY, jZ, rJ int32
	var j0, rK, j1, rL, j2, j3, j4, zx, j5, j6, fb, rM, j7, rN, j8, j9 int32
	var ka, kb, zy, rO, rP, bn, bD, bE, bF, bG, fc, aM, bo, zz, rQ, fd int32
	var kc, bp, bH, bI, bq, aw, a4, aN, zA, rR, rS, kd, rT, rU, rV, fe int32
	var cv, rW, rX, ke, rY, rZ, r0, kf, ff, kg, z, zB, zC, kh, zD, ki int32
	var r1, zE, r2, zF, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, zG, zH, zI, zJ, zK, zL, k, zM, zN, zO int32
	var r3, zP, zQ, C, D, kj, r4, zR, zS, r5, zT, zU, r6, r7, kk, r8 int64
	var zV, zW, r9, bJ, sa, zX, sb, sc, kl, sd, zY, se, fg, zZ, sf, z0 int64
	var sg, z1, sh, si, sj, sk, z2, sl, sm, km, kn, sn, z3, z4, so, z5 int64
	var z6, sp, sq, ko, sr, z7, z8, ss, bK, st, z9, su, sv, kp, sw, Aa int64
	var sx, fh, Ab, sy, Ac, sz, Ad, sA, sB, sC, sD, Ae, sE, sF, kq, kr int64
	var sG, Af, Ag, sH, Ah, Ai, sI, sJ, ks, sK, Aj, Ak, sL, fi, sM, Al int64
	var sN, sO, kt, sP, ku, sQ, Am, An, sR, Ao, Ap, sS, sT, kv, sU, Aq int64
	var Ar, sV, fj, sW, As, sX, sY, kw, sZ, kx, s0, At, Au, s1, Av, Aw int64
	var s2, s3, ky, s4, Ax, Ay, s5, fk, s6, Az, s7, s8, kz, s9, kA, ta int64
	var AA, AB, tb, AC, AD, tc, td, kB, te, AE, AF, tf, fl, tg, AG, th int64
	var ti, kC, tj, kD, tk, AH, AI, tl, AJ, AK, tm, tn, kE, to, AL, AM int64
	var tp, fm, tq, AN, tr, ts, kF, tt, kG, tu, AO, AP, tv, AQ, AR, tw int64
	var tx, kH, ty, AS, AT, tz, fn, tA, AU, tB, tC, tD, kI, tE, AV, AW int64
	var tF, AX, AY, tG, tH, kJ, tI, AZ, A0, tJ, bL, tK, A1, tL, tM, kK int64
	var tN, A2, tO, fo, A3, tP, A4, tQ, A5, tR, tS, tT, tU, A6, tV, tW int64
	var kL, kM, tX, A7, A8, tY, A9, Ba, tZ, t0, kN, t1, Bb, Bc, t2, fp int64
	var t3, Bd, t4, t5, t6, fq, t7, t8, t9, Be, ua, Bf, ub, uc, Bg, ud int64
	var Bh, ue, kO, fr, uf, ug, uh, Bi, ui, Bj, uj, uk, Bk, ul, Bl, um int64
	var kP, kQ, kR, kS, kT, kU, fs, Bm, kV, kW, Bn, un, uo, cw, kX, up int64
	var Bo, uq, ur, kY, us, kZ, ut, Bp, uu, uv, Bq, uw, ux, ft, uy, Br int64
	var uz, uA, k0, uB, uC, uD, Bs, uE, Bt, uF, uG, Bu, uH, Bv, uI, fu int64
	var uJ, Bw, uK, uL, Bx, uM, fv, uN, By, uO, uP, am, an int64
	t = 0
	r3 = 0
	uQ = m.G1
	if uQ == 2 {
		goto X
	}
	e = l0
	s = l1
	l = l2
	ax = l3
	n = l4
	ao = l5
	fw = l6
	br = l7
	k1 = t
	k2 = t
	C = r3
	k3 = t
	bs = t
	cx = t
	k4 = t
	k5 = t
	k6 = t
	k7 = t
	cy = t
	cz = t
	cA = t
	D = r3
	cB = t
	ap = t
	ay = t
	az = t
	cC = t
	cD = t
	G = t
	k8 = t
	k9 = t
Y:
	vo = m.G1
	if vo == 2 {
		goto Z
	}
	E = t
aa:
	vv = m.G1
	if vv == 0 {
		goto ab
	}
	c = k1
	d = k2
	a5 = k3
	bM = k4
	i = k5
	o = k6
	q = k7
	u = k8
	v = k9
ac:
	vx = m.G1
	if vx == 0 {
		goto ad
	}
	fy = fw
ae:
	vy = m.G1
	if vy == 0 {
		goto af
	}
	cG = fy
	cH = br
ag:
	vA = m.G1
	lg = 0
	if base.B2i32(vA == lg)|base.B2i32(E == lg) != 0 {
		goto ah
	}
	ls = cG
ai:
	lt = ls
	lu = cH
aj:
	wl = m.G1
	if wl != 0 {
		goto ak
	}
	lv = i
al:
	f = lt
	aq = lv
am:
	wm = m.G1
	if wm == 0 {
		goto an
	}
	c1 = ax
	f8 = ao
	f9 = a5
	ga = bs
	gb = cx
	h = bM
	bU = cy
	gc = cz
	w = cA
	aQ = cB
	ar = cC
	as = cD
ao:
	wx = m.G1
	if wx == 0 {
		goto ap
	}
	c2 = c1
	bV = f8
	bW = f9
	bX = ga
	bY = gb
	bZ = gc
aq:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(E == 1) != 0 {
		goto ar
	}
	c3 = c2
as:
	wB = m.G1
	if wB == 0 {
		goto at
	}
	c4 = c3
	c5 = bV
	c6 = bW
	c7 = bX
	c8 = bY
	c9 = bZ
au:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(E == 2) != 0 {
		goto av
	}
aw:
	da = c4
	db = c5
	dc = c6
	dd = c7
	de = c8
	df = c9
ax:
	wK = m.G1
	if wK == 0 {
		goto ay
	}
	ms = da
	mt = db
	mu = dc
	mv = dd
	gd = de
	ge = df
az:
	wL = m.G1
	if wL == 0 {
		goto aA
	}
	dr = ms
	b2 = mt
	b3 = mu
	b4 = mv
	aS = gd
	b5 = bU
	b6 = ge
aB:
	wW = m.G1
	if base.B2i32(wW == 0)|base.B2i32(E == 3) != 0 {
		goto aC
	}
	ds = dr
aD:
	wZ = m.G1
	if wZ == 0 {
		goto aE
	}
	dt = ds
	du = b2
	dv = b3
	dw = b4
	dx = b5
	dy = b6
	dz = aQ
	dA = ap
aF:
	w6 = m.G1
	if base.B2i32(w6 == 0)|base.B2i32(E == 4) != 0 {
		goto aG
	}
aH:
	ng = dt
	dB = du
	dC = dv
	dD = dw
	nh = dx
	dE = dy
	dF = dz
	dG = dA
aI:
	w8 = m.G1
	if w8 == 0 {
		goto aJ
	}
	nj = ng
	nk = nh
aK:
	nl = nj
	nm = dB
	nn = dC
	no = dD
	np = aS
	nq = nk
	b8 = dE
	dH = dF
	b9 = dG
aL:
	xa = m.G1
	if xa == 0 {
		goto aM
	}
	nJ = nl
	nK = nm
	nL = nn
	nM = no
	nN = np
	nO = nq
	nP = dH
aN:
	be = nJ
	aT = nK
	aU = nL
	aV = nM
	aW = nN
	x = nO
	aX = b8
	aY = nP
	aZ = b9
d:
	xk = m.G1
	if xk == 0 {
		goto aO
	}
	aB = be
	g = aT
	dQ = aq
	cc = aU
	a0 = aV
	cd = aW
	a1 = aX
	a2 = aY
	ce = aZ
	cf = ay
	cg = az
aP:
	xm = m.G1
	if base.B2i32(xm == 0)|base.B2i32(E == 5) != 0 {
		goto aQ
	}
	dR = dQ
aR:
	xp = m.G1
	if xp == 0 {
		goto aS
	}
	dS = dR
	dT = cc
	dU = cd
	dV = ce
	dW = cf
	dX = cg
aT:
	xw = m.G1
	if base.B2i32(xw == 0)|base.B2i32(E == 6) != 0 {
		goto aU
	}
aV:
	nR = dS
	nS = dT
	nT = dU
	nU = dV
	nV = dW
	nW = dX
aW:
	xy = m.G1
	if xy == 0 {
		goto aX
	}
	F = nR
	p = nS
	ch = nT
	ej = w
	ci = nU
	cj = nV
	ck = nW
	cl = ar
	cm = as
	cn = G
aY:
	xO = m.G1
	if base.B2i32(xO == 0)|base.B2i32(E == 7) != 0 {
		goto aZ
	}
	ek = ej
a0:
	xR = m.G1
	if xR == 0 {
		goto a1
	}
	el = ek
	em = cj
	en = ck
	eo = cl
	ep = cm
	eq = cn
a2:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(E == 8) != 0 {
		goto a3
	}
a4:
	oX = el
	oY = em
	oZ = en
	o0 = eo
	o1 = ep
	o2 = eq
a5:
	x0 = m.G1
	if x0 == 0 {
		goto a6
	}
	i0 = aB
	i1 = g
	i2 = f
	i3 = F
	i4 = p
	i5 = a0
	i6 = ch
	i7 = h
	i8 = x
	i9 = a1
	ja = oX
	jb = a2
	jc = ci
	jd = oY
	je = oZ
	jf = o0
	jg = o1
	jh = o2
a7:
	ys = m.G1
	if base.B2i32(ys == 0)|base.B2i32(E == 9) != 0 {
		goto a8
	}
a9:
	yX = m.G1
	if yX == 0 {
		goto ba
	}
	jl = e
	jm = s
	jn = l
	jo = i0
	jp = n
	rd = i1
	jq = i2
	re = i3
	jr = c
	js = d
	kQ = C
	rf = i4
	rg = i5
	rh = i6
	jt = i7
	ju = i
	jv = o
	jw = q
	ri = i8
	rj = i9
	rk = ja
	kR = D
	rl = jb
	rm = jc
	rn = jd
	ro = je
	rp = jf
	rq = jg
	rr = jh
	rs = u
	rt = v
bb:
	yY = m.G1
	if base.B2i32(yY == 0)|base.B2i32(E == 10) != 0 {
		goto bc
	}
bd:
	zt = m.G1
	if zt == 0 {
		goto be
	}
	jA = jl
	rA = jm
	jB = jn
	jC = jo
	jD = jp
	jE = jq
	jF = js
	kS = kQ
	ct = jt
	jG = ju
	jH = jv
	jI = jw
	kT = kR
bf:
	zu = m.G1
	if zu == 0 {
		goto bg
	}
	rC = rA
bh:
	jJ = jA
	rD = rC
	e5 = jB
	e6 = jC
	jK = jD
	e7 = jE
	jL = jF
	kU = kS
	jM = ct
	jN = jG
	jO = jH
	jP = jI
	fs = kT
bi:
	zv = m.G1
	if zv == 0 {
		goto bj
	}
	rH = rD
	uo = kU
bk:
	e8 = jJ
	jQ = rH
	jR = e5
	jS = e6
	jT = jK
	jU = e7
	bm = jL
	cw = uo
	jV = jM
	cu = jN
	bC = jO
	e9 = jP
	kX = fs
z:
	zw = m.G1
	if zw == 0 {
		goto bl
	}
	jX = e8
	jY = jQ
	jZ = jR
	rJ = jS
	j0 = jT
	rK = jU
	j1 = bm
	kY = cw
	rL = jV
	j2 = cu
	j3 = bC
	j4 = e9
	us = kX
bm:
	zx = m.G1
	if zx|rL == 0 {
		bn = jX
		bD = jY
		bE = jZ
		bF = j0
		bG = j1
		ft = kY
		fc = j2
		aM = j3
		bo = j4
		goto A
	}
	j5 = jX
	j6 = jY
	fb = jZ
	rM = rJ
	j7 = j0
	rN = rK
	j8 = j1
	kZ = kY
	j9 = j2
	ka = j3
	kb = j4
	ut = us
bn:
	zy = m.G1
	if zy == 0 {
		goto bo
	}
	ux = kZ
bp:
	bn = j5
	bD = j6
	bE = fb
	bF = j7
	bG = j8
	ft = ux
	fc = j9
	aM = ka
	bo = kb
A:
	zz = m.G1
	if zz == 0 {
		goto bq
	}
br:
	bp = bn
	bH = bD
	bI = bE
	bq = bF
	aw = bG
	a4 = aM
	aN = bo
h:
	zA = m.G1
	if zA == 0 {
		goto bs
	}
bt:
	z = aw
a:
	zB = m.G1
	if zB == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b
	return
X:
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT - 132
	uU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(uU)))
	uV = *(*int32)(unsafe.Add(a, uint32(j)))
	uW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	uX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	uY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	u0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	u1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	u2 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	u3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	zP = *(*int64)(unsafe.Add(a, uint32(j)+40))
	u4 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	u5 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	u6 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	u7 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u8 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	u9 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	va = *(*int32)(unsafe.Add(a, uint32(j)+72))
	vb = *(*int32)(unsafe.Add(a, uint32(j)+76))
	vc = *(*int32)(unsafe.Add(a, uint32(j)+80))
	vd = *(*int32)(unsafe.Add(a, uint32(j)+84))
	zQ = *(*int64)(unsafe.Add(a, uint32(j)+88))
	ve = *(*int32)(unsafe.Add(a, uint32(j)+96))
	vf = *(*int32)(unsafe.Add(a, uint32(j)+100))
	vg = *(*int32)(unsafe.Add(a, uint32(j)+104))
	vh = *(*int32)(unsafe.Add(a, uint32(j)+108))
	vi = *(*int32)(unsafe.Add(a, uint32(j)+112))
	vj = *(*int32)(unsafe.Add(a, uint32(j)+116))
	vk = *(*int32)(unsafe.Add(a, uint32(j)+120))
	vl = *(*int32)(unsafe.Add(a, uint32(j)+124))
	vm = *(*int32)(unsafe.Add(a, uint32(j)+128))
	vn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = uV
	s = vn
	l = uW
	ax = uX
	n = uY
	ao = uZ
	fw = u0
	br = u1
	k1 = u2
	k2 = u3
	C = zP
	k3 = u4
	bs = u5
	cx = u6
	k4 = u7
	k5 = u8
	k6 = u9
	k7 = va
	cy = vb
	cz = vc
	cA = vd
	D = zQ
	cB = ve
	ap = vf
	ay = vg
	az = vh
	cC = vi
	cD = vj
	G = vk
	k8 = vl
	k9 = vm
	goto Y
b:
	zG = m.G2
	zH = *(*int32)(unsafe.Add(a, uint32(zG)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = al
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK + 4
	zL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = R
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = ab
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+124)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = ak
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO + 132
	m.StepsLeft = b
	return
Z:
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr - 4
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	E = vu
	goto aa
ab:
	vw = m.G0
	cE = vw - 32
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = 0
	la = 1
	lb = ao & la
	if lb != 0 {
		goto bw
	}
	lc = ax
	cF = ao
	ld = la
bx:
	le = int32(uint32(cF) >> 1)
	c = le
	d = cE
	a5 = cE
	bM = base.B2i32(uint32(le) <= uint32(br))
	i = cF & -2
	o = lc
	q = cF
	u = ld
	v = lb
	goto ac
bw:
	fx = ao - 1
	lc = ax - base.B2i32(uint32(fx) < uint32(ax))
	cF = fx
	ld = base.B2i32(uint32(ax) <= uint32(fx))
	goto bx
ad:
	if bM != 0 {
		f = fw
		aq = br
		goto am
	}
	fy = base.B2i32(255 < uint32(q))
	goto ae
af:
	if fy == 0 {
		goto by
	}
	vz = base.B2i32(1073741824 <= uint32(q))
	if 1073741824 <= uint32(q) {
		i0 = ax
		i1 = ao
		i2 = vz
		i3 = br
		i4 = a5
		i5 = bs
		i6 = cx
		i7 = bM
		i8 = cy
		i9 = cz
		ja = cA
		jb = cB
		jc = ap
		jd = ay
		je = az
		jf = cC
		jg = cD
		jh = G
		goto a7
	}
	cG = d + 4
	cH = i << 2
	goto ag
by:
	lf = a5 - (i<<2+15)&-16
	m.G0 = lf
	lt = lf
	lu = br
	goto aj
ah:
	bN = 0
	vB = m.G1
	if vB == 2 {
		goto bz
	}
	fz = cG
	bO = cH
	fA = 1
	lh = bN
	li = bN
	cI = bN
	cJ = bN
bA:
	vN = m.G1
	if vN == 2 {
		goto bB
	}
	cK = bN
bC:
	vU = m.G1
	if vU == 0 {
		goto bD
	}
	cL = lh
	cM = li
bE:
	vW = m.G1
	if vW == 0 {
		goto bF
	}
	cN = fz
bG:
	vY = m.G1
	lk = 0
	if base.B2i32(vY == lk)|base.B2i32(cK == lk) != 0 {
		goto bH
	}
bI:
	v0 = m.G1
	if v0 == 0 {
		goto bJ
	}
	bP = cN
bK:
	v1 = m.G1
	if v1 == 0 {
		goto bL
	}
	cO = cL
bM:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(cK == 1) != 0 {
		goto bN
	}
	a7 = cO
bO:
	v5 = m.G1
	if v5 == 0 {
		goto bP
	}
	fB = cI
	fC = cJ
bQ:
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(cK == 2) != 0 {
		goto bR
	}
	fD = bP
bS:
	wa = m.G1
	if wa == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	wk = m.G1
	if wk == 1 {
		H = e
		I = s
		J = l
		K = ax
		L = n
		N = ao
		O = cG
		P = cH
		Q = c
		R = d
		am = C
		S = a5
		T = bs
		U = cx
		V = bM
		W = i
		X = o
		Y = q
		Z = cy
		aa = cz
		ab = cA
		an = D
		ac = cB
		ad = ap
		ae = ay
		af = az
		ag = cC
		ah = cD
		ai = G
		aj = u
		ak = v
		al = 0
		goto b
	}
	ls = lr
	goto ai
bz:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 28
	vF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(vF)))
	vG = *(*int32)(unsafe.Add(a, uint32(a6)))
	vH = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	vJ = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	vK = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	vL = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	vM = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fz = vG
	bO = vM
	fA = vH
	lh = vI
	li = vJ
	cI = vK
	cJ = vL
	goto bA
l:
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = fI
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf + 4
	wg = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = fE
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = fH
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj + 28
	lr = 0
	goto B
bB:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	cK = vT
	goto bC
bD:
	vV = m.G0
	lj = vV - 16
	m.G0 = lj
	cL = base.B2i32(0 <= bO)
	cM = lj
	goto bE
bF:
	if cL != 0 {
		bP = fz
		goto bK
	}
	vX = *(*int32)(unsafe.Add(a, _consts[22]))
	cN = vX
	goto bG
bH:
	ll = 0
	m.StepsLeft = b - 1
	Fn5099(m, cN, 25357498, ll)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == 1 {
		fE = cN
		fF = cL
		fG = cI
		fH = cJ
		fI = ll
		goto l
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = b - 1
	lm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = lm
	cO = lm
	goto bM
bN:
	ln = 0
	m.StepsLeft = b - 1
	v3 = Fn5661(m, cO, ln, 32794, 1610612736, ln, 16)
	a = m.M
	b = m.StepsLeft
	lo = 1
	v4 = m.G1
	if v4 == lo {
		fE = bP
		fF = cO
		fG = cI
		fH = cJ
		fI = lo
		goto l
	}
	a7 = v3
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5671(m, a7)
	a = m.M
	b = m.StepsLeft
	lp = a7 + 12
	v6 = 0
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(v6)
	lq = a7 + 4
	*(*int64)(unsafe.Add(a, uint32(lq))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = a7
	fB = lp
	fC = lq
	goto bQ
bR:
	m.StepsLeft = b - 1
	v8 = Fn5838(m, bO)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		fE = bP
		fF = a7
		fG = fB
		fH = fC
		fI = 2
		goto l
	}
	fD = v8
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(fA)
	m.G0 = cM + 16
	lr = fD
	goto B
ak:
	lv = lu
	goto al
an:
	lw = base.B2i32(ax == ao) & base.B2i32(l == n)
	aO = 0
	cP = c << 2
	bQ = cP + l
	aA = o - c
	kj = base.I64_extend_i32_s(aO)
	if uint32(c) < uint32(aA) {
		goto bU
	}
	A = aA
bV:
	if A == 0 {
		bJ = kj
		goto C
	}
	if A != 1 {
		goto bW
	}
	r8 = kj
	ly = aO
bX:
	fM = ly << 2
	zV = int64(*(*uint32)(unsafe.Add(a, uint32(l+fM))))
	zW = int64(*(*uint32)(unsafe.Add(a, uint32(bQ+fM))))
	r9 = zV - zW + r8
	*(*uint32)(unsafe.Add(a, uint32(e+fM))) = uint32(r9)
	bJ = r9 >> 32
C:
	if uint32(c) < uint32(aA) {
		goto bY
	}
	if uint32(c) <= uint32(aA) {
		km = bJ
		bt = A
		goto D
	}
	lN = A << 2
	fT = l + lN
	sk = bJ
	fU = A
	fV = e + lN
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sk == 0 {
		aP = fU
		goto E
	}
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(fT))))
	sl = z2 - 1
	*(*uint32)(unsafe.Add(a, uint32(fV))) = uint32(sl)
	lO = 4
	sm = sl >> 32
	lP = fU + 1
	if c != lP {
		fT = fT + lO
		sk = sm
		fU = lP
		fV = fV + lO
		goto bZ
	}
	km = sm
	bt = c
D:
	if km == 0 {
		aP = bt
		goto E
	}
	lQ = 1
	if uint32(c) <= uint32(bt) {
		bu = lQ
		goto e
	}
	lR = (c - bt) << 2
	if lR == 0 {
		bu = lQ
		goto e
	}
	base.MemoryFill(m, e+bt<<2, int32(255), lR)
	f3 = 1
b0:
	if f3 == 0 {
		goto b1
	}
	if c == 0 {
		bv = ao
		bw = a5
		bx = bs
		by = aO
		goto i
	}
	bR = 0
	a9 = e
	bS = c + 3
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if f4 != 0 {
		goto b3
	}
	mb = a9 + 4
	mc = bS + 3
	md = bR + 1
	if c != md {
		bR = md
		a9 = mb
		bS = mc
		goto b2
	}
	bv = mb
	bw = mc
	bx = f4
	by = aO
i:
	c1 = base.B2i32(lw == 0)
	f8 = bv
	f9 = bw
	ga = bx
	gb = by
	h = e + cP
	bU = cP
	gc = f3
	w = n + cP
	aQ = lw
	ar = bQ
	as = aA
	goto ao
bU:
	A = c
	goto bV
bW:
	cQ = e
	r4 = kj
	cR = bQ
	cS = l
	lx = aO
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zR = int64(*(*uint32)(unsafe.Add(a, uint32(cS))))
	zS = int64(*(*uint32)(unsafe.Add(a, uint32(cR))))
	r5 = zR - zS + r4
	*(*uint32)(unsafe.Add(a, uint32(cQ))) = uint32(r5)
	fJ = 4
	zT = int64(*(*uint32)(unsafe.Add(a, uint32(cS+fJ))))
	zU = int64(*(*uint32)(unsafe.Add(a, uint32(cR+fJ))))
	r6 = 32
	r7 = zT - zU + r5>>(uint(r6)%64)
	*(*uint32)(unsafe.Add(a, uint32(cQ+fJ))) = uint32(r7)
	kk = r7 >> (uint(r6) % 64)
	fK = 8
	fL = lx + 2
	if A&-2 != fL {
		cQ = cQ + fK
		r4 = kk
		cR = cR + fK
		cS = cS + fK
		lx = fL
		goto b4
	}
	if A&1 == 0 {
		bJ = kk
		goto C
	}
	r8 = kk
	ly = fL
	goto bX
e:
	f3 = bu
	goto b0
E:
	cV = 0
	if base.B2i32(e == l)&base.B2i32(c == c) != 0 {
		bu = cV
		goto e
	}
	if uint32(aP) < uint32(c) {
		goto b5
	}
	cY = aP
b6:
	if uint32(c) <= uint32(cY) {
		bu = cV
		goto e
	}
	ma = (c - cY) << 2
	if ma == 0 {
		bu = cV
		goto e
	}
	base.MemoryFill(m, e+cY<<2, int32(0), ma)
	bu = cV
	goto e
bY:
	lz = (aA - A) & 3
	if lz == 0 {
		goto b7
	}
	lA = A << 2
	lB = A
	sa = bJ
	fN = bQ + lA
	fO = e + lA
	lC = lz
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(fN))))
	sb = sa - zX
	*(*uint32)(unsafe.Add(a, uint32(fO))) = uint32(sb)
	lD = 4
	lE = 1
	lF = lB + lE
	sc = sb >> 32
	lG = lC - lE
	if lG != 0 {
		lB = lF
		sa = sc
		fN = fN + lD
		fO = fO + lD
		lC = lG
		goto b8
	}
	fP = lF
	kl = sc
b9:
	if uint32(A-aA) <= 4294967292 {
		goto ca
	}
	sj = kl
cb:
	km = sj
	bt = aA
	goto D
b7:
	fP = A
	kl = bJ
	goto b9
ca:
	lH = fP << 2
	fQ = bQ
	lI = fP
	sd = kl
	fR = e
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = lH + fR
	cU = fQ + lH
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(cU))))
	se = sd - zY
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(se)
	fS = 4
	fg = 32
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(cU+fS))))
	sf = se>>(uint(fg)%64) - zZ
	*(*uint32)(unsafe.Add(a, uint32(cT+fS))) = uint32(sf)
	lJ = 8
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(cU+lJ))))
	sg = sf>>(uint(fg)%64) - z0
	*(*uint32)(unsafe.Add(a, uint32(cT+lJ))) = uint32(sg)
	lK = 12
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(cU+lK))))
	sh = sg>>(uint(fg)%64) - z1
	*(*uint32)(unsafe.Add(a, uint32(cT+lK))) = uint32(sh)
	si = sh >> (uint(fg) % 64)
	lL = 16
	lM = lI + fS
	if aA != lM {
		fQ = fQ + lL
		lI = lM
		sd = si
		fR = fR + lL
		goto cc
	}
	sj = si
	goto cb
b5:
	fW = (c - aP) & 3
	if fW != 0 {
		goto cd
	}
	fZ = aP
ce:
	if uint32(aP-c) <= 4294967292 {
		goto cf
	}
cg:
	cY = c
	goto b6
cd:
	lS = aP << 2
	fX = l + lS
	fY = e + lS
	lT = fW
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = wn
	lU = 4
	lV = lT - 1
	if lV != 0 {
		fX = fX + lU
		fY = fY + lU
		lT = lV
		goto ch
	}
	fZ = aP + fW
	goto ce
cf:
	lW = fZ << 2
	f0 = l
	lX = fZ
	f1 = e
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = f1 + lW
	cX = f0 + lW
	wo = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = wo
	f2 = 4
	wp = *(*int32)(unsafe.Add(a, uint32(cX+f2)))
	*(*int32)(unsafe.Add(a, uint32(cW+f2))) = wp
	lY = 8
	wq = *(*int32)(unsafe.Add(a, uint32(cX+lY)))
	*(*int32)(unsafe.Add(a, uint32(cW+lY))) = wq
	lZ = 12
	wr = *(*int32)(unsafe.Add(a, uint32(cX+lZ)))
	*(*int32)(unsafe.Add(a, uint32(cW+lZ))) = wr
	l8 = 16
	l9 = lX + f2
	if c != l9 {
		f0 = f0 + l8
		lX = l9
		f1 = f1 + l8
		goto ci
	}
	goto cg
b1:
	bv = ao
	bw = a5
	bx = bs
	by = 1
	goto i
b3:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0 - f4
	f5 = bR + 1
	if uint32(c) <= uint32(f5) {
		bv = a9
		bw = bS
		bx = f5
		by = aO
		goto i
	}
	me = c - bR
	if (me-1)&3 != 0 {
		goto cj
	}
	mj = a9
	mk = bS
	bT = f5
ck:
	if uint32(me-2) < 3 {
		bv = mj
		bw = mk
		bx = bT
		by = aO
		goto i
	}
	ml = c - bT
	ba = bT<<2 + e
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ba)))
	c0 = -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wt ^ c0
	mm = 4
	mn = ba + mm
	wu = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = wu ^ c0
	mo = ba + 8
	wv = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = wv ^ c0
	f7 = ba + 12
	ww = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ww ^ c0
	mp = ba + 16
	mq = ml - mm
	if mq != 0 {
		ml = mq
		ba = mp
		goto cl
	}
	bv = mp
	bw = f7
	bx = bT
	by = aO
	goto i
cj:
	mf = 0
	mg = mf - bS&3
	cZ = a9 + 4
	mh = mf
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ws = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ws ^ -1
	mi = cZ + 4
	f6 = mh - 1
	if f6 != mg {
		cZ = mi
		mh = f6
		goto cm
	}
	mj = mi
	mk = mg
	bT = bR - f6 + 1
	goto ck
ap:
	if c1 != 0 {
		ms = c1
		mt = f8
		mu = f9
		mv = ga
		gd = gb
		ge = gc
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	c2 = d + 28
	bV = d + 24
	bW = d + 20
	bX = d + 8
	bY = d + 16
	bZ = d + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	wz = Fn4241(m, c2, bV, bW, bY, bZ, bX)
	a = m.M
	b = m.StepsLeft
	mr = 1
	wA = m.G1
	if wA == mr {
		H = e
		I = s
		J = l
		K = c2
		L = n
		N = bV
		O = f
		P = aq
		Q = c
		R = d
		am = C
		S = bW
		T = bX
		U = bY
		V = h
		W = i
		X = o
		Y = q
		Z = bU
		aa = bZ
		ab = w
		an = D
		ac = aQ
		ad = ap
		ae = ay
		af = az
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = mr
		goto b
	}
	c3 = wz
	goto as
at:
	if c3 != 0 {
		da = c3
		db = bV
		dc = bW
		dd = bX
		de = bY
		df = bZ
		goto ax
	}
	wC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	wD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	wE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	wF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	wG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	wH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c4 = wH
	c5 = wC
	c6 = wD
	c7 = wG
	c8 = wE
	c9 = wF
	goto au
av:
	m.StepsLeft = b - 1
	Fn4242(m, c4, c5, c6, c8, c9, c7, f, aq)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		H = e
		I = s
		J = l
		K = c4
		L = n
		N = c5
		O = f
		P = aq
		Q = c
		R = d
		am = C
		S = c6
		T = c7
		U = c8
		V = h
		W = i
		X = o
		Y = q
		Z = bU
		aa = c9
		ab = w
		an = D
		ac = aQ
		ad = ap
		ae = ay
		af = az
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = 2
		goto b
	}
	goto aw
ay:
	if i != 0 {
		nl = da
		nm = db
		nn = dc
		no = dd
		np = de
		nq = bU
		b8 = df
		dH = aQ
		b9 = ap
		goto aL
	}
	be = da
	aT = db
	aU = dc
	aV = dd
	aW = de
	x = 0
	aX = df
	aY = aQ
	aZ = ap
	goto d
aA:
	gf = 0
	kn = base.I64_extend_i32_s(gf)
	if c == 0 {
		bK = kn
		goto F
	}
	if c != 1 {
		goto cn
	}
	sr = kn
	mx = gf
co:
	gj = mx << 2
	z7 = int64(*(*uint32)(unsafe.Add(a, uint32(n+gj))))
	z8 = int64(*(*uint32)(unsafe.Add(a, uint32(w+gj))))
	ss = z7 - z8 + sr
	*(*uint32)(unsafe.Add(a, uint32(f+gj))) = uint32(ss)
	bK = ss >> 32
F:
	if uint32(c) < uint32(c) {
		goto cp
	}
	if uint32(c) <= uint32(c) {
		kq = bK
		goto G
	}
	mM = c << 2
	gr = n + mM
	sD = bK
	gs = c
	gt = f + mM
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sD == 0 {
		aR = gs
		goto H
	}
	Ae = int64(*(*uint32)(unsafe.Add(a, uint32(gr))))
	sE = Ae - 1
	*(*uint32)(unsafe.Add(a, uint32(gt))) = uint32(sE)
	mN = 4
	sF = sE >> 32
	mO = gs + 1
	if c != mO {
		gr = gr + mN
		sD = sF
		gs = mO
		gt = gt + mN
		goto cq
	}
	kq = sF
G:
	if kq == 0 {
		aR = c
		goto H
	}
	mP = 1
	if uint32(c) <= uint32(c) {
		bz = mP
		goto f
	}
	mQ = (c - c) << 2
	if mQ == 0 {
		bz = mP
		goto f
	}
	base.MemoryFill(m, f+c<<2, int32(255), mQ)
	m2 = 1
cr:
	if m2 != 0 {
		goto cs
	}
	nf = gd
ct:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	dr = d + 28
	b2 = d + 24
	b3 = d + 20
	b4 = d + 12
	aS = nf
	b5 = d + 8
	b6 = d + 16
	goto aB
cn:
	dg = f
	sn = kn
	dh = w
	di = n
	mw = gf
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(di))))
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(dh))))
	so = z3 - z4 + sn
	*(*uint32)(unsafe.Add(a, uint32(dg))) = uint32(so)
	gg = 4
	z5 = int64(*(*uint32)(unsafe.Add(a, uint32(di+gg))))
	z6 = int64(*(*uint32)(unsafe.Add(a, uint32(dh+gg))))
	sp = 32
	sq = z5 - z6 + so>>(uint(sp)%64)
	*(*uint32)(unsafe.Add(a, uint32(dg+gg))) = uint32(sq)
	ko = sq >> (uint(sp) % 64)
	gh = 8
	gi = mw + 2
	if c&-2 != gi {
		dg = dg + gh
		sn = ko
		dh = dh + gh
		di = di + gh
		mw = gi
		goto cu
	}
	if c&1 == 0 {
		bK = ko
		goto F
	}
	sr = ko
	mx = gi
	goto co
f:
	m2 = bz
	goto cr
H:
	dl = 0
	if base.B2i32(f == n)&base.B2i32(c == c) != 0 {
		bz = dl
		goto f
	}
	if uint32(aR) < uint32(c) {
		goto cv
	}
	do = aR
cw:
	if uint32(c) <= uint32(do) {
		bz = dl
		goto f
	}
	m1 = (c - do) << 2
	if m1 == 0 {
		bz = dl
		goto f
	}
	base.MemoryFill(m, f+do<<2, int32(0), m1)
	bz = dl
	goto f
cp:
	my = (c - c) & 3
	if my == 0 {
		goto cx
	}
	mz = c << 2
	mA = c
	st = bK
	gk = w + mz
	gl = f + mz
	mB = my
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z9 = int64(*(*uint32)(unsafe.Add(a, uint32(gk))))
	su = st - z9
	*(*uint32)(unsafe.Add(a, uint32(gl))) = uint32(su)
	mC = 4
	mD = 1
	mE = mA + mD
	sv = su >> 32
	mF = mB - mD
	if mF != 0 {
		mA = mE
		st = sv
		gk = gk + mC
		gl = gl + mC
		mB = mF
		goto cy
	}
	gm = mE
	kp = sv
cz:
	if uint32(c-c) <= 4294967292 {
		goto cA
	}
	sC = kp
cB:
	kq = sC
	goto G
cx:
	gm = c
	kp = bK
	goto cz
cA:
	mG = gm << 2
	gn = w
	mH = gm
	sw = kp
	gp = f
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = mG + gp
	dk = gn + mG
	Aa = int64(*(*uint32)(unsafe.Add(a, uint32(dk))))
	sx = sw - Aa
	*(*uint32)(unsafe.Add(a, uint32(dj))) = uint32(sx)
	gq = 4
	fh = 32
	Ab = int64(*(*uint32)(unsafe.Add(a, uint32(dk+gq))))
	sy = sx>>(uint(fh)%64) - Ab
	*(*uint32)(unsafe.Add(a, uint32(dj+gq))) = uint32(sy)
	mI = 8
	Ac = int64(*(*uint32)(unsafe.Add(a, uint32(dk+mI))))
	sz = sy>>(uint(fh)%64) - Ac
	*(*uint32)(unsafe.Add(a, uint32(dj+mI))) = uint32(sz)
	mJ = 12
	Ad = int64(*(*uint32)(unsafe.Add(a, uint32(dk+mJ))))
	sA = sz>>(uint(fh)%64) - Ad
	*(*uint32)(unsafe.Add(a, uint32(dj+mJ))) = uint32(sA)
	sB = sA >> (uint(fh) % 64)
	mK = 16
	mL = mH + gq
	if c != mL {
		gn = gn + mK
		mH = mL
		sw = sB
		gp = gp + mK
		goto cC
	}
	sC = sB
	goto cB
cv:
	gu = (c - aR) & 3
	if gu != 0 {
		goto cD
	}
	gx = aR
cE:
	if uint32(aR-c) <= 4294967292 {
		goto cF
	}
cG:
	do = c
	goto cw
cD:
	mR = aR << 2
	gv = n + mR
	gw = f + mR
	mS = gu
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wM = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = wM
	mT = 4
	mU = mS - 1
	if mU != 0 {
		gv = gv + mT
		gw = gw + mT
		mS = mU
		goto cH
	}
	gx = aR + gu
	goto cE
cF:
	mV = gx << 2
	gy = n
	mW = gx
	gz = f
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = gz + mV
	dn = gy + mV
	wN = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = wN
	gA = 4
	wO = *(*int32)(unsafe.Add(a, uint32(dn+gA)))
	*(*int32)(unsafe.Add(a, uint32(dm+gA))) = wO
	mX = 8
	wP = *(*int32)(unsafe.Add(a, uint32(dn+mX)))
	*(*int32)(unsafe.Add(a, uint32(dm+mX))) = wP
	mY = 12
	wQ = *(*int32)(unsafe.Add(a, uint32(dn+mY)))
	*(*int32)(unsafe.Add(a, uint32(dm+mY))) = wQ
	mZ = 16
	m0 = mW + gA
	if c != m0 {
		gy = gy + mZ
		mW = m0
		gz = gz + mZ
		goto cI
	}
	goto cG
cs:
	if c == 0 {
		goto k
	}
	b0 = 0
	b1 = f
	gB = c + 3
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if m3 != 0 {
		goto cK
	}
	m4 = b0 + 1
	if c != m4 {
		b0 = m4
		b1 = b1 + 4
		gB = gB + 3
		goto cJ
	}
k:
	nf = ge
	goto ct
cK:
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0 - m3
	m5 = b0 + 1
	if uint32(c) <= uint32(m5) {
		goto k
	}
	m6 = c - b0
	if (m6-1)&3 != 0 {
		goto cL
	}
	gD = m5
cM:
	if uint32(m6-2) < 3 {
		goto k
	}
	m9 = c - gD
	bb = f + gD<<2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wS = *(*int32)(unsafe.Add(a, uint32(bb)))
	dq = -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = wS ^ dq
	na = 4
	nb = bb + na
	wT = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = wT ^ dq
	nc = bb + 8
	wU = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = wU ^ dq
	nd = bb + 12
	wV = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = wV ^ dq
	ne = m9 - na
	if ne != 0 {
		m9 = ne
		bb = bb + 16
		goto cN
	}
	goto k
cL:
	m7 = 0
	dp = b1 + 4
	m8 = m7
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wR = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = wR ^ -1
	gC = m8 - 1
	if gC != m7-gB&3 {
		dp = dp + 4
		m8 = gC
		goto cO
	}
	gD = b0 - gC + 1
	goto cM
aC:
	m.StepsLeft = b - 1
	wX = Fn4241(m, dr, b2, b3, b6, b4, b5)
	a = m.M
	b = m.StepsLeft
	wY = m.G1
	if wY == 1 {
		H = e
		I = s
		J = l
		K = dr
		L = n
		N = b2
		O = f
		P = aq
		Q = c
		R = d
		am = C
		S = b3
		T = b4
		U = aS
		V = h
		W = i
		X = o
		Y = q
		Z = b5
		aa = b6
		ab = w
		an = D
		ac = aQ
		ad = ap
		ae = ay
		af = az
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = 3
		goto b
	}
	ds = wX
	goto aD
aE:
	if ds != 0 {
		ng = ds
		dB = b2
		dC = b3
		dD = b4
		nh = b5
		dE = b6
		dF = aQ
		dG = ap
		goto aI
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	w1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dt = w5
	du = w0
	dv = w1
	dw = w3
	dx = w4
	dy = w2
	dz = c<<2 + f
	dA = aq - c
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4242(m, dt, du, dv, dy, dw, dx, dz, dA)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		H = e
		I = s
		J = l
		K = dt
		L = n
		N = du
		O = f
		P = aq
		Q = c
		R = d
		am = C
		S = dv
		T = dw
		U = aS
		V = h
		W = i
		X = o
		Y = q
		Z = dx
		aa = dy
		ab = w
		an = D
		ac = dz
		ad = dA
		ae = ay
		af = az
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = 4
		goto b
	}
	goto aH
aJ:
	b7 = 0
	w9 = base.B2i32(i == b7)
	if i == b7 {
		be = w9
		aT = dB
		aU = dC
		aV = dD
		aW = aS
		x = b7
		aX = dE
		aY = dF
		aZ = dG
		goto d
	}
	ni = base.B2i32(aS == 0)
	if aS == 0 {
		be = ni
		aT = dB
		aU = dC
		aV = dD
		aW = aS
		x = b7
		aX = dE
		aY = dF
		aZ = dG
		goto d
	}
	nj = ni
	nk = b7
	goto aK
aM:
	bA = 0
	bc = h
	ca = c<<1 ^ 3
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if gE != 0 {
		goto cQ
	}
	nr = bc + 4
	ns = ca + 3
	dI = bA + 1
	xb = base.B2i32(i != dI)
	if i != dI {
		bA = dI
		bc = nr
		ca = ns
		goto cP
	}
	be = dI
	aT = nr
	aU = ns
	aV = gE
	aW = xb
	x = 0
	aX = b8
	aY = dH
	aZ = b9
	goto d
cQ:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0 - gE
	dJ = 1
	dK = bA + dJ
	xc = base.B2i32(uint32(i) <= uint32(dK))
	if uint32(i) <= uint32(dK) {
		be = bA
		aT = bc
		aU = ca
		aV = dK
		aW = xc
		x = dJ
		aX = b8
		aY = dH
		aZ = b9
		goto d
	}
	nt = i - bA
	dL = nt - 2
	nu = 0
	nv = base.B2i32((nt-1)&3 == nu)
	if nv == nu {
		goto cR
	}
	nz = bc
	nA = ca
	cb = dK
	nB = nv
cS:
	xf = base.B2i32(uint32(dL) < 3)
	if uint32(dL) < 3 {
		be = xf
		aT = nz
		aU = nA
		aV = cb
		aW = nB
		x = dJ
		aX = b8
		aY = dL
		aZ = b9
		goto d
	}
	nC = 2
	nD = cb - i
	bd = cb<<(uint(nC)%32) + c<<(uint(nC)%32) + e
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = *(*int32)(unsafe.Add(a, uint32(bd)))
	dO = -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = xg ^ dO
	nE = 4
	nF = bd + nE
	xh = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = xh ^ dO
	nG = bd + 8
	xi = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = xi ^ dO
	gG = bd + 12
	xj = *(*int32)(unsafe.Add(a, uint32(gG)))
	nH = xj ^ dO
	*(*int32)(unsafe.Add(a, uint32(gG))) = nH
	nI = bd + 16
	gH = nD + nE
	if gH != 0 {
		nD = gH
		bd = nI
		goto cT
	}
	nJ = gH
	nK = nI
	nL = gG
	nM = cb
	nN = nH
	nO = dJ
	nP = dL
	goto aN
cR:
	nw = 0
	gF = nw - ca&3
	dM = bc + 4
	nx = nw
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xd = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = xd ^ -1
	ny = dM + 4
	dN = nx - 1
	xe = base.B2i32(dN != gF)
	if dN != gF {
		dM = ny
		nx = dN
		goto cU
	}
	nz = ny
	nA = gF
	cb = bA - dN + 1
	nB = xe
	goto cS
aO:
	xl = base.B2i32(q < 0)
	if q < 0 {
		jl = e
		jm = s
		jn = l
		jo = xl
		jp = n
		rd = aT
		jq = f
		re = aq
		jr = c
		js = d
		kQ = C
		rf = aU
		rg = aV
		rh = aW
		jt = h
		ju = i
		jv = o
		jw = q
		ri = x
		rj = aX
		rk = w
		kR = D
		rl = aY
		rm = aZ
		rn = ay
		ro = az
		rp = ar
		rq = as
		rr = G
		rs = u
		rt = v
		goto bb
	}
	nQ = 2
	dP = c << (uint(nQ) % 32)
	if c == 0 {
		goto I
	}
	if dP == 0 {
		goto I
	}
	base.MemoryCopy(m, f, h, dP)
I:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	aB = dP
	g = e + i<<(uint(nQ)%32)
	dQ = d + 28
	cc = d + 24
	a0 = c * 3
	cd = d + 20
	a1 = dP + f
	a2 = aq - c
	ce = d + 16
	cf = d + 12
	cg = d + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	xn = Fn4241(m, dQ, cc, cd, ce, cf, cg)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		H = e
		I = s
		J = l
		K = aB
		L = n
		N = g
		O = f
		P = dQ
		Q = c
		R = d
		am = C
		S = cc
		T = a0
		U = cd
		V = h
		W = i
		X = o
		Y = q
		Z = x
		aa = a1
		ab = w
		an = D
		ac = a2
		ad = ce
		ae = cf
		af = cg
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = 5
		goto b
	}
	dR = xn
	goto aR
aS:
	if dR != 0 {
		nR = dR
		nS = cc
		nT = cd
		nU = ce
		nV = cf
		nW = cg
		goto aW
	}
	xq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	xr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	xs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	xu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	xv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dS = xv
	dT = xq
	dU = xr
	dV = xs
	dW = xt
	dX = xu
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4242(m, dS, dT, dU, dV, dW, dX, a1, a2)
	a = m.M
	b = m.StepsLeft
	xx = m.G1
	if xx == 1 {
		H = e
		I = s
		J = l
		K = aB
		L = n
		N = g
		O = f
		P = dS
		Q = c
		R = d
		am = C
		S = dT
		T = a0
		U = dU
		V = h
		W = i
		X = o
		Y = q
		Z = x
		aa = a1
		ab = w
		an = D
		ac = a2
		ad = dV
		ae = dW
		af = dX
		ag = ar
		ah = as
		ai = G
		aj = u
		ak = v
		al = 6
		goto b
	}
	goto aV
aX:
	gI = 0
	if uint32(c) <= uint32(c) {
		goto cV
	}
	gJ = e
	bf = f
cW:
	kr = base.I64_extend_i32_u(gI)
	if c == 0 {
		fi = kr
		goto J
	}
	if c != 1 {
		goto cX
	}
	sK = kr
	nY = gI
cY:
	gN = nY << 2
	Aj = int64(*(*uint32)(unsafe.Add(a, uint32(gN+bf))))
	Ak = int64(*(*uint32)(unsafe.Add(a, uint32(gJ+gN))))
	sL = Aj + (sK + Ak)
	*(*uint32)(unsafe.Add(a, uint32(f+gN))) = uint32(sL)
	fi = int64(uint64(sL) >> 32)
J:
	if uint32(c) < uint32(c) {
		goto cZ
	}
	kt = fi
c0:
	if uint32(c) < uint32(c) {
		goto c1
	}
	sP = kt
c2:
	d4 = base.B2i32(sP != 0)
m:
	og = d4
c3:
	oh = 0
	if uint32(c) <= uint32(c) {
		goto c4
	}
	gZ = h
	bg = g
c5:
	ku = base.I64_extend_i32_u(og)
	if c == 0 {
		fj = ku
		goto K
	}
	if c != 1 {
		goto c6
	}
	sU = ku
	oj = oh
c7:
	g3 = oj << 2
	Aq = int64(*(*uint32)(unsafe.Add(a, uint32(g3+bg))))
	Ar = int64(*(*uint32)(unsafe.Add(a, uint32(gZ+g3))))
	sV = Aq + (sU + Ar)
	*(*uint32)(unsafe.Add(a, uint32(g+g3))) = uint32(sV)
	fj = int64(uint64(sV) >> 32)
K:
	if uint32(c) < uint32(c) {
		goto c8
	}
	kw = fj
c9:
	if uint32(c) < uint32(c) {
		goto da
	}
	sZ = kw
db:
	eb = base.B2i32(sZ != 0)
n:
	oB = eb
dc:
	hf = 0
	if uint32(c) <= uint32(c) {
		goto dd
	}
	hg = f
	bh = h
de:
	kx = base.I64_extend_i32_u(hf)
	if c == 0 {
		fk = kx
		goto L
	}
	if c != 1 {
		goto df
	}
	s4 = kx
	oD = hf
dg:
	hk = oD << 2
	Ax = int64(*(*uint32)(unsafe.Add(a, uint32(hk+bh))))
	Ay = int64(*(*uint32)(unsafe.Add(a, uint32(hg+hk))))
	s5 = Ax + (s4 + Ay)
	*(*uint32)(unsafe.Add(a, uint32(h+hk))) = uint32(s5)
	fk = int64(uint64(s5) >> 32)
L:
	if uint32(c) < uint32(c) {
		goto dh
	}
	kz = fk
di:
	if uint32(c) < uint32(c) {
		goto dj
	}
	s9 = kz
dk:
	ei = base.B2i32(s9 != 0)
o:
	oV = ei
dl:
	if c == 0 {
		goto M
	}
	if aB == 0 {
		goto M
	}
	base.MemoryCopy(m, f, g, aB)
M:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	oW = s - i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = oW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	F = oW
	p = e + a0<<2
	ch = oB
	ej = d + 28
	ci = oV
	cj = d + 16
	ck = d + 12
	cl = d + 24
	cm = d + 20
	cn = d + 8
	goto aY
cV:
	gJ = f
	bf = e
	goto cW
cX:
	dY = gJ
	dZ = f
	d0 = bf
	sG = kr
	nX = gI
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Af = int64(*(*uint32)(unsafe.Add(a, uint32(d0))))
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(dY))))
	sH = Af + (sG + Ag)
	*(*uint32)(unsafe.Add(a, uint32(dZ))) = uint32(sH)
	gK = 4
	Ah = int64(*(*uint32)(unsafe.Add(a, uint32(d0+gK))))
	Ai = int64(*(*uint32)(unsafe.Add(a, uint32(dY+gK))))
	sI = 32
	sJ = Ah + (Ai + int64(uint64(sH)>>(uint(sI)%64)))
	*(*uint32)(unsafe.Add(a, uint32(dZ+gK))) = uint32(sJ)
	ks = int64(uint64(sJ) >> (uint(sI) % 64))
	gL = 8
	gM = nX + 2
	if c&-2 != gM {
		dY = dY + gL
		dZ = dZ + gL
		d0 = d0 + gL
		sG = ks
		nX = gM
		goto dm
	}
	if c&1 == 0 {
		fi = ks
		goto J
	}
	sK = ks
	nY = gM
	goto cY
p:
	gR = 0
	if base.B2i32(f == bf)&base.B2i32(c == c) != 0 {
		d4 = gR
		goto m
	}
	if uint32(aC) < uint32(c) {
		goto dn
	}
	d3 = aC
do:
	if uint32(c) <= uint32(d3) {
		d4 = gR
		goto m
	}
	oe = (c - d3) << 2
	if oe == 0 {
		d4 = gR
		goto m
	}
	of = 0
	base.MemoryFill(m, f+d3<<2, of, oe)
	og = of
	goto c3
cZ:
	nZ = c << 2
	gO = bf + nZ
	gP = f + nZ
	gQ = c
	sM = fi
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sM == 0 {
		aC = gQ
		goto p
	}
	Al = int64(*(*uint32)(unsafe.Add(a, uint32(gO))))
	sN = Al + 1
	*(*uint32)(unsafe.Add(a, uint32(gP))) = uint32(sN)
	n0 = 4
	sO = int64(uint64(sN) >> 32)
	n1 = gQ + 1
	if c != n1 {
		gO = gO + n0
		gP = gP + n0
		gQ = n1
		sM = sO
		goto dp
	}
	kt = sO
	goto c0
c1:
	if kt == 0 {
		aC = c
		goto p
	}
	n2 = 1
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = n2
	n3 = c + n2
	if n3 != c {
		aC = n3
		goto p
	}
	sP = 0
	goto c2
dn:
	gS = (c - aC) & 3
	if gS != 0 {
		goto dq
	}
	gV = aC
dr:
	if uint32(aC-c) <= 4294967292 {
		goto ds
	}
dt:
	d3 = c
	goto do
dq:
	n4 = aC << 2
	n5 = gS
	gT = bf + n4
	gU = f + n4
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xz = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = xz
	n6 = 4
	n7 = n5 - 1
	if n7 != 0 {
		n5 = n7
		gT = gT + n6
		gU = gU + n6
		goto du
	}
	gV = gS + aC
	goto dr
ds:
	n8 = gV << 2
	gW = f
	n9 = c - gV
	gX = bf
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = gW + n8
	d2 = n8 + gX
	xA = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = xA
	gY = 4
	xB = *(*int32)(unsafe.Add(a, uint32(d2+gY)))
	*(*int32)(unsafe.Add(a, uint32(d1+gY))) = xB
	oa = 8
	xC = *(*int32)(unsafe.Add(a, uint32(d2+oa)))
	*(*int32)(unsafe.Add(a, uint32(d1+oa))) = xC
	ob = 12
	xD = *(*int32)(unsafe.Add(a, uint32(d2+ob)))
	*(*int32)(unsafe.Add(a, uint32(d1+ob))) = xD
	oc = 16
	od = n9 - gY
	if od != 0 {
		gW = gW + oc
		n9 = od
		gX = gX + oc
		goto dv
	}
	goto dt
c4:
	gZ = g
	bg = h
	goto c5
c6:
	d5 = gZ
	d6 = g
	d7 = bg
	sQ = ku
	oi = oh
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Am = int64(*(*uint32)(unsafe.Add(a, uint32(d7))))
	An = int64(*(*uint32)(unsafe.Add(a, uint32(d5))))
	sR = Am + (sQ + An)
	*(*uint32)(unsafe.Add(a, uint32(d6))) = uint32(sR)
	g0 = 4
	Ao = int64(*(*uint32)(unsafe.Add(a, uint32(d7+g0))))
	Ap = int64(*(*uint32)(unsafe.Add(a, uint32(d5+g0))))
	sS = 32
	sT = Ao + (Ap + int64(uint64(sR)>>(uint(sS)%64)))
	*(*uint32)(unsafe.Add(a, uint32(d6+g0))) = uint32(sT)
	kv = int64(uint64(sT) >> (uint(sS) % 64))
	g1 = 8
	g2 = oi + 2
	if c&-2 != g2 {
		d5 = d5 + g1
		d6 = d6 + g1
		d7 = d7 + g1
		sQ = kv
		oi = g2
		goto dw
	}
	if c&1 == 0 {
		fj = kv
		goto K
	}
	sU = kv
	oj = g2
	goto c7
q:
	g7 = 0
	if base.B2i32(g == bg)&base.B2i32(c == c) != 0 {
		eb = g7
		goto n
	}
	if uint32(aD) < uint32(c) {
		goto dx
	}
	ea = aD
dy:
	if uint32(c) <= uint32(ea) {
		eb = g7
		goto n
	}
	oz = (c - ea) << 2
	if oz == 0 {
		eb = g7
		goto n
	}
	oA = 0
	base.MemoryFill(m, g+ea<<2, oA, oz)
	oB = oA
	goto dc
c8:
	ok = c << 2
	g4 = bg + ok
	g5 = g + ok
	g6 = c
	sW = fj
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sW == 0 {
		aD = g6
		goto q
	}
	As = int64(*(*uint32)(unsafe.Add(a, uint32(g4))))
	sX = As + 1
	*(*uint32)(unsafe.Add(a, uint32(g5))) = uint32(sX)
	ol = 4
	sY = int64(uint64(sX) >> 32)
	om = g6 + 1
	if c != om {
		g4 = g4 + ol
		g5 = g5 + ol
		g6 = om
		sW = sY
		goto dz
	}
	kw = sY
	goto c9
da:
	if kw == 0 {
		aD = c
		goto q
	}
	on = 1
	*(*int32)(unsafe.Add(a, uint32(g+c<<2))) = on
	oo = c + on
	if oo != c {
		aD = oo
		goto q
	}
	sZ = 0
	goto db
dx:
	g8 = (c - aD) & 3
	if g8 != 0 {
		goto dA
	}
	hb = aD
dB:
	if uint32(aD-c) <= 4294967292 {
		goto dC
	}
dD:
	ea = c
	goto dy
dA:
	op = aD << 2
	oq = g8
	g9 = bg + op
	ha = g + op
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xE = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = xE
	or = 4
	os = oq - 1
	if os != 0 {
		oq = os
		g9 = g9 + or
		ha = ha + or
		goto dE
	}
	hb = g8 + aD
	goto dB
dC:
	ot = hb << 2
	hc = g
	ou = c - hb
	hd = bg
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = hc + ot
	d9 = ot + hd
	xF = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = xF
	he = 4
	xG = *(*int32)(unsafe.Add(a, uint32(d9+he)))
	*(*int32)(unsafe.Add(a, uint32(d8+he))) = xG
	ov = 8
	xH = *(*int32)(unsafe.Add(a, uint32(d9+ov)))
	*(*int32)(unsafe.Add(a, uint32(d8+ov))) = xH
	ow = 12
	xI = *(*int32)(unsafe.Add(a, uint32(d9+ow)))
	*(*int32)(unsafe.Add(a, uint32(d8+ow))) = xI
	ox = 16
	oy = ou - he
	if oy != 0 {
		hc = hc + ox
		ou = oy
		hd = hd + ox
		goto dF
	}
	goto dD
dd:
	hg = h
	bh = f
	goto de
df:
	ec = hg
	ed = h
	ee = bh
	s0 = kx
	oC = hf
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	At = int64(*(*uint32)(unsafe.Add(a, uint32(ee))))
	Au = int64(*(*uint32)(unsafe.Add(a, uint32(ec))))
	s1 = At + (s0 + Au)
	*(*uint32)(unsafe.Add(a, uint32(ed))) = uint32(s1)
	hh = 4
	Av = int64(*(*uint32)(unsafe.Add(a, uint32(ee+hh))))
	Aw = int64(*(*uint32)(unsafe.Add(a, uint32(ec+hh))))
	s2 = 32
	s3 = Av + (Aw + int64(uint64(s1)>>(uint(s2)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ed+hh))) = uint32(s3)
	ky = int64(uint64(s3) >> (uint(s2) % 64))
	hi = 8
	hj = oC + 2
	if c&-2 != hj {
		ec = ec + hi
		ed = ed + hi
		ee = ee + hi
		s0 = ky
		oC = hj
		goto dG
	}
	if c&1 == 0 {
		fk = ky
		goto L
	}
	s4 = ky
	oD = hj
	goto dg
r:
	ho = 0
	if base.B2i32(h == bh)&base.B2i32(c == c) != 0 {
		ei = ho
		goto o
	}
	if uint32(aE) < uint32(c) {
		goto dH
	}
	eh = aE
dI:
	if uint32(c) <= uint32(eh) {
		ei = ho
		goto o
	}
	oT = (c - eh) << 2
	if oT == 0 {
		ei = ho
		goto o
	}
	oU = 0
	base.MemoryFill(m, h+eh<<2, oU, oT)
	oV = oU
	goto dl
dh:
	oE = c << 2
	hl = bh + oE
	hm = h + oE
	hn = c
	s6 = fk
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s6 == 0 {
		aE = hn
		goto r
	}
	Az = int64(*(*uint32)(unsafe.Add(a, uint32(hl))))
	s7 = Az + 1
	*(*uint32)(unsafe.Add(a, uint32(hm))) = uint32(s7)
	oF = 4
	s8 = int64(uint64(s7) >> 32)
	oG = hn + 1
	if c != oG {
		hl = hl + oF
		hm = hm + oF
		hn = oG
		s6 = s8
		goto dJ
	}
	kz = s8
	goto di
dj:
	if kz == 0 {
		aE = c
		goto r
	}
	oH = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = oH
	oI = c + oH
	if oI != c {
		aE = oI
		goto r
	}
	s9 = 0
	goto dk
dH:
	hp = (c - aE) & 3
	if hp != 0 {
		goto dK
	}
	hs = aE
dL:
	if uint32(aE-c) <= 4294967292 {
		goto dM
	}
dN:
	eh = c
	goto dI
dK:
	oJ = aE << 2
	oK = hp
	hq = bh + oJ
	hr = h + oJ
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = xJ
	oL = 4
	oM = oK - 1
	if oM != 0 {
		oK = oM
		hq = hq + oL
		hr = hr + oL
		goto dO
	}
	hs = hp + aE
	goto dL
dM:
	oN = hs << 2
	ht = h
	oO = c - hs
	hu = bh
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = ht + oN
	eg = oN + hu
	xK = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = xK
	hv = 4
	xL = *(*int32)(unsafe.Add(a, uint32(eg+hv)))
	*(*int32)(unsafe.Add(a, uint32(ef+hv))) = xL
	oP = 8
	xM = *(*int32)(unsafe.Add(a, uint32(eg+oP)))
	*(*int32)(unsafe.Add(a, uint32(ef+oP))) = xM
	oQ = 12
	xN = *(*int32)(unsafe.Add(a, uint32(eg+oQ)))
	*(*int32)(unsafe.Add(a, uint32(ef+oQ))) = xN
	oR = 16
	oS = oO - hv
	if oS != 0 {
		ht = ht + oR
		oO = oS
		hu = hu + oR
		goto dP
	}
	goto dN
aZ:
	m.StepsLeft = b - 1
	xP = Fn4241(m, ej, cl, cm, cj, ck, cn)
	a = m.M
	b = m.StepsLeft
	xQ = m.G1
	if xQ == 1 {
		H = e
		I = s
		J = l
		K = aB
		L = n
		N = g
		O = f
		P = F
		Q = c
		R = d
		am = C
		S = p
		T = a0
		U = ch
		V = h
		W = i
		X = o
		Y = q
		Z = x
		aa = a1
		ab = ej
		an = D
		ac = a2
		ad = ci
		ae = cj
		af = ck
		ag = cl
		ah = cm
		ai = cn
		aj = u
		ak = v
		al = 7
		goto b
	}
	ek = xP
	goto a0
a1:
	if ek != 0 {
		oX = ek
		oY = cj
		oZ = ck
		o0 = cl
		o1 = cm
		o2 = cn
		goto a5
	}
	xS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	xT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	xU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	xV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	xW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	xX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	el = xX
	em = xU
	en = xV
	eo = xS
	ep = xT
	eq = xW
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4242(m, el, eo, ep, em, en, eq, a1, a2)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		H = e
		I = s
		J = l
		K = aB
		L = n
		N = g
		O = f
		P = F
		Q = c
		R = d
		am = C
		S = p
		T = a0
		U = ch
		V = h
		W = i
		X = o
		Y = q
		Z = x
		aa = a1
		ab = el
		an = D
		ac = a2
		ad = ci
		ae = em
		af = en
		ag = eo
		ah = ep
		ai = eq
		aj = u
		ak = v
		al = 8
		goto b
	}
	goto a4
a6:
	r = s - a0
	if uint32(aB) < uint32(s) {
		goto dQ
	}
	er = r
dR:
	hw = 0
	if uint32(c) <= uint32(c) {
		goto dS
	}
	hx = g
	bi = h
dT:
	kA = base.I64_extend_i32_u(hw)
	if c == 0 {
		fl = kA
		goto N
	}
	if c != 1 {
		goto dU
	}
	te = kA
	o4 = hw
dV:
	hB = o4 << 2
	AE = int64(*(*uint32)(unsafe.Add(a, uint32(hB+bi))))
	AF = int64(*(*uint32)(unsafe.Add(a, uint32(hx+hB))))
	tf = AE + (te + AF)
	*(*uint32)(unsafe.Add(a, uint32(h+hB))) = uint32(tf)
	fl = int64(uint64(tf) >> 32)
N:
	if uint32(c) < uint32(c) {
		goto dW
	}
	kC = fl
dX:
	if uint32(c) < uint32(c) {
		goto dY
	}
	tj = kC
dZ:
	ey = base.B2i32(tj != 0)
s:
	pm = ey
d0:
	pn = 0
	if uint32(c) <= uint32(er) {
		goto d1
	}
	at = c
	hN = p
	aG = er
	bj = g
d2:
	kD = base.I64_extend_i32_u(pm)
	if aG == 0 {
		fm = kD
		goto O
	}
	if aG != 1 {
		goto d3
	}
	to = kD
	pp = pn
d4:
	hR = pp << 2
	AL = int64(*(*uint32)(unsafe.Add(a, uint32(hR+bj))))
	AM = int64(*(*uint32)(unsafe.Add(a, uint32(hN+hR))))
	tp = AL + (to + AM)
	*(*uint32)(unsafe.Add(a, uint32(g+hR))) = uint32(tp)
	fm = int64(uint64(tp) >> 32)
O:
	if uint32(aG) < uint32(at) {
		goto d5
	}
	co = aG
	kF = fm
d6:
	if uint32(co) < uint32(c) {
		goto d7
	}
	tt = kF
d8:
	eF = base.B2i32(tt != 0)
t:
	h3 = eF
d9:
	h4 = 0
	if uint32(F) <= uint32(c) {
		goto ea
	}
	au = F
	h5 = f
	aI = c
	bk = g
eb:
	kG = base.I64_extend_i32_u(h4)
	if aI == 0 {
		fn = kG
		goto P
	}
	if aI != 1 {
		goto ec
	}
	ty = kG
	pI = h4
ed:
	h9 = pI << 2
	AS = int64(*(*uint32)(unsafe.Add(a, uint32(h9+bk))))
	AT = int64(*(*uint32)(unsafe.Add(a, uint32(h5+h9))))
	tz = AS + (ty + AT)
	*(*uint32)(unsafe.Add(a, uint32(g+h9))) = uint32(tz)
	fn = int64(uint64(tz) >> 32)
P:
	if uint32(aI) < uint32(au) {
		goto ee
	}
	cp = aI
	tD = fn
ef:
	if uint32(cp) < uint32(F) {
		goto eg
	}
j:
	if s == i {
		goto u
	}
	if ci == 0 {
		goto u
	}
	il = i ^ -1 + s
	eM = g
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yg = *(*int32)(unsafe.Add(a, uint32(eM)))
	pZ = yg + 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = pZ
	if pZ != 0 {
		goto u
	}
	if il != 0 {
		il = il - 1
		eM = eM + 4
		goto eh
	}
u:
	p0 = ch + h3
	p1 = p0 - x
	if p1 < 0 {
		goto ei
	}
	if p0 == x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p1
	qz = d + 28
	iF = 1
	iG = 0
	if uint32(r) <= uint32(iF) {
		goto ej
	}
	av = r
	iH = qz
	aK = iF
	bl = p
ek:
	kM = base.I64_extend_i32_u(iG)
	if aK == 0 {
		fp = kM
		goto Q
	}
	if aK != 1 {
		goto el
	}
	t1 = kM
	qB = iG
em:
	iL = qB << 2
	Bb = int64(*(*uint32)(unsafe.Add(a, uint32(iL+bl))))
	Bc = int64(*(*uint32)(unsafe.Add(a, uint32(iH+iL))))
	t2 = Bb + (t1 + Bc)
	*(*uint32)(unsafe.Add(a, uint32(p+iL))) = uint32(t2)
	fp = int64(uint64(t2) >> 32)
Q:
	if uint32(aK) < uint32(av) {
		goto en
	}
	cq = aK
	t6 = fp
eo:
	if uint32(cq) < uint32(r) {
		goto ep
	}
c:
	if u == 0 {
		goto eq
	}
	if v == 0 {
		z = d
		goto a
	}
	qZ = q << 2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ+n)))
	if q0 == 0 {
		z = d
		goto a
	}
	if o == 0 {
		z = d
		goto a
	}
	q1 = s - q
	iY = e + qZ
	fr = base.I64_extend_i32_u(q0)
	uf = 0
	q2 = 0
	yr = base.B2i32(o == 1)
	if o == 1 {
		jJ = e
		rD = yr
		e5 = l
		e6 = q2
		jK = n
		e7 = iY
		jL = d
		kU = uf
		jM = h3
		jN = q1
		jO = o
		jP = q
		fs = fr
		goto bi
	}
	q3 = q2
	e2 = l
	cs = iY
	ug = uf
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uh = 0
	Bi = int64(*(*uint32)(unsafe.Add(a, uint32(e2))))
	ui = Bi*fr + ug
	if ui != uh {
		goto es
	}
	uk = uh
et:
	Bk = int64(*(*uint32)(unsafe.Add(a, uint32(e2+4))))
	ul = uk + fr*Bk
	if ul == 0 {
		goto eu
	}
	q4 = cs + 4
	Bl = int64(*(*uint32)(unsafe.Add(a, uint32(q4))))
	um = Bl + ul
	*(*uint32)(unsafe.Add(a, uint32(q4))) = uint32(um)
	kP = int64(uint64(um) >> 32)
ev:
	q5 = 8
	iZ = q3 + 2
	q6 = base.B2i32(o&-2 == iZ)
	if q6 == 0 {
		q3 = iZ
		e2 = e2 + q5
		cs = cs + q5
		ug = kP
		goto er
	}
	jA = e
	rA = q6
	jB = l
	jC = iZ
	jD = n
	jE = iY
	jF = d
	kS = kP
	ct = o & 1
	jG = q1
	jH = o
	jI = q
	kT = fr
	goto bf
dQ:
	er = c
	goto dR
dS:
	hx = h
	bi = g
	goto dT
dU:
	es = hx
	et = h
	eu = bi
	ta = kA
	o3 = hw
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AA = int64(*(*uint32)(unsafe.Add(a, uint32(eu))))
	AB = int64(*(*uint32)(unsafe.Add(a, uint32(es))))
	tb = AA + (ta + AB)
	*(*uint32)(unsafe.Add(a, uint32(et))) = uint32(tb)
	hy = 4
	AC = int64(*(*uint32)(unsafe.Add(a, uint32(eu+hy))))
	AD = int64(*(*uint32)(unsafe.Add(a, uint32(es+hy))))
	tc = 32
	td = AC + (AD + int64(uint64(tb)>>(uint(tc)%64)))
	*(*uint32)(unsafe.Add(a, uint32(et+hy))) = uint32(td)
	kB = int64(uint64(td) >> (uint(tc) % 64))
	hz = 8
	hA = o3 + 2
	if c&-2 != hA {
		es = es + hz
		et = et + hz
		eu = eu + hz
		ta = kB
		o3 = hA
		goto ew
	}
	if c&1 == 0 {
		fl = kB
		goto N
	}
	te = kB
	o4 = hA
	goto dV
v:
	hF = 0
	if base.B2i32(h == bi)&base.B2i32(c == c) != 0 {
		ey = hF
		goto s
	}
	if uint32(aF) < uint32(c) {
		goto ex
	}
	ex = aF
ey:
	if uint32(c) <= uint32(ex) {
		ey = hF
		goto s
	}
	pk = (c - ex) << 2
	if pk == 0 {
		ey = hF
		goto s
	}
	pl = 0
	base.MemoryFill(m, h+ex<<2, pl, pk)
	pm = pl
	goto d0
dW:
	o5 = c << 2
	hC = bi + o5
	hD = h + o5
	hE = c
	tg = fl
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tg == 0 {
		aF = hE
		goto v
	}
	AG = int64(*(*uint32)(unsafe.Add(a, uint32(hC))))
	th = AG + 1
	*(*uint32)(unsafe.Add(a, uint32(hD))) = uint32(th)
	o6 = 4
	ti = int64(uint64(th) >> 32)
	o7 = hE + 1
	if c != o7 {
		hC = hC + o6
		hD = hD + o6
		hE = o7
		tg = ti
		goto ez
	}
	kC = ti
	goto dX
dY:
	if kC == 0 {
		aF = c
		goto v
	}
	o8 = 1
	*(*int32)(unsafe.Add(a, uint32(h+c<<2))) = o8
	o9 = c + o8
	if o9 != c {
		aF = o9
		goto v
	}
	tj = 0
	goto dZ
ex:
	hG = (c - aF) & 3
	if hG != 0 {
		goto eA
	}
	hJ = aF
eB:
	if uint32(aF-c) <= 4294967292 {
		goto eC
	}
eD:
	ex = c
	goto ey
eA:
	pa = aF << 2
	pb = hG
	hH = bi + pa
	hI = h + pa
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = x1
	pc = 4
	pd = pb - 1
	if pd != 0 {
		pb = pd
		hH = hH + pc
		hI = hI + pc
		goto eE
	}
	hJ = hG + aF
	goto eB
eC:
	pe = hJ << 2
	hK = h
	pf = c - hJ
	hL = bi
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = hK + pe
	ew = pe + hL
	x2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = x2
	hM = 4
	x3 = *(*int32)(unsafe.Add(a, uint32(ew+hM)))
	*(*int32)(unsafe.Add(a, uint32(ev+hM))) = x3
	pg = 8
	x4 = *(*int32)(unsafe.Add(a, uint32(ew+pg)))
	*(*int32)(unsafe.Add(a, uint32(ev+pg))) = x4
	ph = 12
	x5 = *(*int32)(unsafe.Add(a, uint32(ew+ph)))
	*(*int32)(unsafe.Add(a, uint32(ev+ph))) = x5
	pi = 16
	pj = pf - hM
	if pj != 0 {
		hK = hK + pi
		pf = pj
		hL = hL + pi
		goto eF
	}
	goto eD
d1:
	at = er
	hN = g
	aG = c
	bj = p
	goto d2
d3:
	ez = hN
	eA = g
	eB = bj
	tk = kD
	po = pn
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AH = int64(*(*uint32)(unsafe.Add(a, uint32(eB))))
	AI = int64(*(*uint32)(unsafe.Add(a, uint32(ez))))
	tl = AH + (tk + AI)
	*(*uint32)(unsafe.Add(a, uint32(eA))) = uint32(tl)
	hO = 4
	AJ = int64(*(*uint32)(unsafe.Add(a, uint32(eB+hO))))
	AK = int64(*(*uint32)(unsafe.Add(a, uint32(ez+hO))))
	tm = 32
	tn = AJ + (AK + int64(uint64(tl)>>(uint(tm)%64)))
	*(*uint32)(unsafe.Add(a, uint32(eA+hO))) = uint32(tn)
	kE = int64(uint64(tn) >> (uint(tm) % 64))
	hP = 8
	hQ = po + 2
	if aG&-2 != hQ {
		ez = ez + hP
		eA = eA + hP
		eB = eB + hP
		tk = kE
		po = hQ
		goto eG
	}
	if aG&1 == 0 {
		fm = kE
		goto O
	}
	to = kE
	pp = hQ
	goto d4
w:
	hV = 0
	if base.B2i32(g == bj)&base.B2i32(c == at) != 0 {
		eF = hV
		goto t
	}
	if uint32(aH) < uint32(at) {
		goto eH
	}
	eE = aH
eI:
	if uint32(c) <= uint32(eE) {
		eF = hV
		goto t
	}
	pF = (c - eE) << 2
	if pF == 0 {
		eF = hV
		goto t
	}
	pG = 0
	base.MemoryFill(m, g+eE<<2, pG, pF)
	h3 = pG
	goto d9
d5:
	pq = aG << 2
	hS = bj + pq
	hT = g + pq
	hU = aG
	tq = fm
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tq == 0 {
		aH = hU
		goto w
	}
	AN = int64(*(*uint32)(unsafe.Add(a, uint32(hS))))
	tr = AN + 1
	*(*uint32)(unsafe.Add(a, uint32(hT))) = uint32(tr)
	pr = 4
	ts = int64(uint64(tr) >> 32)
	ps = hU + 1
	if at != ps {
		hS = hS + pr
		hT = hT + pr
		hU = ps
		tq = ts
		goto eJ
	}
	co = at
	kF = ts
	goto d6
d7:
	if kF == 0 {
		aH = co
		goto w
	}
	pt = 1
	*(*int32)(unsafe.Add(a, uint32(g+co<<2))) = pt
	pu = co + pt
	if pu != c {
		aH = pu
		goto w
	}
	tt = 0
	goto d8
eH:
	hW = (at - aH) & 3
	if hW != 0 {
		goto eK
	}
	hZ = aH
eL:
	if uint32(aH-at) <= 4294967292 {
		goto eM
	}
eN:
	eE = at
	goto eI
eK:
	pv = aH << 2
	pw = hW
	hX = bj + pv
	hY = g + pv
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = x6
	px = 4
	py = pw - 1
	if py != 0 {
		pw = py
		hX = hX + px
		hY = hY + px
		goto eO
	}
	hZ = hW + aH
	goto eL
eM:
	pz = hZ << 2
	h0 = g
	pA = at - hZ
	h1 = bj
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = h0 + pz
	eD = pz + h1
	x7 = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = x7
	h2 = 4
	x8 = *(*int32)(unsafe.Add(a, uint32(eD+h2)))
	*(*int32)(unsafe.Add(a, uint32(eC+h2))) = x8
	pB = 8
	x9 = *(*int32)(unsafe.Add(a, uint32(eD+pB)))
	*(*int32)(unsafe.Add(a, uint32(eC+pB))) = x9
	pC = 12
	ya = *(*int32)(unsafe.Add(a, uint32(eD+pC)))
	*(*int32)(unsafe.Add(a, uint32(eC+pC))) = ya
	pD = 16
	pE = pA - h2
	if pE != 0 {
		h0 = h0 + pD
		pA = pE
		h1 = h1 + pD
		goto eP
	}
	goto eN
ea:
	au = c
	h5 = g
	aI = F
	bk = f
	goto eb
ec:
	eG = h5
	eH = g
	eI = bk
	tu = kG
	pH = h4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AO = int64(*(*uint32)(unsafe.Add(a, uint32(eI))))
	AP = int64(*(*uint32)(unsafe.Add(a, uint32(eG))))
	tv = AO + (tu + AP)
	*(*uint32)(unsafe.Add(a, uint32(eH))) = uint32(tv)
	h6 = 4
	AQ = int64(*(*uint32)(unsafe.Add(a, uint32(eI+h6))))
	AR = int64(*(*uint32)(unsafe.Add(a, uint32(eG+h6))))
	tw = 32
	tx = AQ + (AR + int64(uint64(tv)>>(uint(tw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(eH+h6))) = uint32(tx)
	kH = int64(uint64(tx) >> (uint(tw) % 64))
	h7 = 8
	h8 = pH + 2
	if aI&-2 != h8 {
		eG = eG + h7
		eH = eH + h7
		eI = eI + h7
		tu = kH
		pH = h8
		goto eQ
	}
	if aI&1 == 0 {
		fn = kH
		goto P
	}
	ty = kH
	pI = h8
	goto ed
x:
	if base.B2i32(g == bk)&base.B2i32(F == au) != 0 {
		goto j
	}
	if uint32(aJ) < uint32(au) {
		goto eR
	}
	eL = aJ
eS:
	if uint32(F) <= uint32(eL) {
		goto j
	}
	pY = (F - eL) << 2
	if pY == 0 {
		goto j
	}
	base.MemoryFill(m, g+eL<<2, int32(0), pY)
	goto j
ee:
	pJ = aI << 2
	ia = bk + pJ
	ib = g + pJ
	ic = aI
	tA = fn
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tA == 0 {
		aJ = ic
		goto x
	}
	AU = int64(*(*uint32)(unsafe.Add(a, uint32(ia))))
	tB = AU + 1
	*(*uint32)(unsafe.Add(a, uint32(ib))) = uint32(tB)
	pK = 4
	tC = int64(uint64(tB) >> 32)
	pL = ic + 1
	if au != pL {
		ia = ia + pK
		ib = ib + pK
		ic = pL
		tA = tC
		goto eT
	}
	cp = au
	tD = tC
	goto ef
eg:
	if tD == 0 {
		aJ = cp
		goto x
	}
	pM = 1
	*(*int32)(unsafe.Add(a, uint32(g+cp<<2))) = pM
	pN = cp + pM
	if pN != F {
		aJ = pN
		goto x
	}
	goto j
eR:
	id = (au - aJ) & 3
	if id != 0 {
		goto eU
	}
	ih = aJ
eV:
	if uint32(aJ-au) <= 4294967292 {
		goto eW
	}
eX:
	eL = au
	goto eS
eU:
	pO = aJ << 2
	pP = id
	ie = bk + pO
	ig = g + pO
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yb = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = yb
	pQ = 4
	pR = pP - 1
	if pR != 0 {
		pP = pR
		ie = ie + pQ
		ig = ig + pQ
		goto eY
	}
	ih = id + aJ
	goto eV
eW:
	pS = ih << 2
	ii = g
	pT = au - ih
	ij = bk
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = ii + pS
	eK = pS + ij
	yc = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = yc
	ik = 4
	yd = *(*int32)(unsafe.Add(a, uint32(eK+ik)))
	*(*int32)(unsafe.Add(a, uint32(eJ+ik))) = yd
	pU = 8
	ye = *(*int32)(unsafe.Add(a, uint32(eK+pU)))
	*(*int32)(unsafe.Add(a, uint32(eJ+pU))) = ye
	pV = 12
	yf = *(*int32)(unsafe.Add(a, uint32(eK+pV)))
	*(*int32)(unsafe.Add(a, uint32(eJ+pV))) = yf
	pW = 16
	pX = pT - ik
	if pX != 0 {
		ii = ii + pW
		pT = pX
		ij = ij + pW
		goto eZ
	}
	goto eX
ei:
	y = 0
	kI = base.I64_extend_i32_s(int32(-1))
	if uint32(r) < uint32(y) {
		goto e0
	}
	B = y
e1:
	if B == 0 {
		bL = kI
		goto R
	}
	if B != 1 {
		goto e2
	}
	tI = kI
	p3 = y
e3:
	p4 = p3 << 2
	p5 = p + p4
	AZ = int64(*(*uint32)(unsafe.Add(a, uint32(p5))))
	A0 = int64(*(*uint32)(unsafe.Add(a, uint32(y+p4))))
	tJ = AZ - A0 + tI
	*(*uint32)(unsafe.Add(a, uint32(p5))) = uint32(tJ)
	bL = tJ >> 32
R:
	if uint32(r) < uint32(y) {
		goto e4
	}
	if uint32(r) <= uint32(y) {
		kL = bL
		bB = B
		goto S
	}
	qk = p + B<<2
	iv = qk
	tU = bL
	iw = B
	ix = qk
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tU == 0 {
		a3 = iw
		goto T
	}
	A6 = int64(*(*uint32)(unsafe.Add(a, uint32(iv))))
	tV = A6 - 1
	*(*uint32)(unsafe.Add(a, uint32(ix))) = uint32(tV)
	ql = 4
	tW = tV >> 32
	qm = iw + 1
	if r != qm {
		iv = iv + ql
		tU = tW
		iw = qm
		ix = ix + ql
		goto e5
	}
	kL = tW
	bB = r
S:
	if kL == 0 {
		a3 = bB
		goto T
	}
	if uint32(r) <= uint32(bB) {
		goto g
	}
	qn = (r - bB) << 2
	if qn == 0 {
		goto g
	}
	base.MemoryFill(m, p+bB<<2, int32(255), qn)
e6:
	goto c
e0:
	B = r
	goto e1
e2:
	eN = p
	tE = kI
	eO = y
	eP = p
	p2 = y
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AV = int64(*(*uint32)(unsafe.Add(a, uint32(eP))))
	AW = int64(*(*uint32)(unsafe.Add(a, uint32(eO))))
	tF = AV - AW + tE
	*(*uint32)(unsafe.Add(a, uint32(eN))) = uint32(tF)
	im = 4
	AX = int64(*(*uint32)(unsafe.Add(a, uint32(eP+im))))
	AY = int64(*(*uint32)(unsafe.Add(a, uint32(eO+im))))
	tG = 32
	tH = AX - AY + tF>>(uint(tG)%64)
	*(*uint32)(unsafe.Add(a, uint32(eN+im))) = uint32(tH)
	kJ = tH >> (uint(tG) % 64)
	in = 8
	io = p2 + 2
	if B&-2 != io {
		eN = eN + in
		tE = kJ
		eO = eO + in
		eP = eP + in
		p2 = io
		goto e7
	}
	if B&1 == 0 {
		bL = kJ
		goto R
	}
	tI = kJ
	p3 = io
	goto e3
g:
	goto e6
T:
	if base.B2i32(p == p)&base.B2i32(r == r) != 0 {
		goto g
	}
	if uint32(a3) < uint32(r) {
		goto e8
	}
	eU = a3
e9:
	if uint32(r) <= uint32(eU) {
		goto g
	}
	qy = (r - eU) << 2
	if qy == 0 {
		goto g
	}
	base.MemoryFill(m, p+eU<<2, int32(0), qy)
	goto g
e4:
	p6 = (y - B) & 3
	if p6 == 0 {
		goto fa
	}
	p7 = B << 2
	p8 = B
	tK = bL
	ip = y + p7
	iq = p + p7
	p9 = p6
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A1 = int64(*(*uint32)(unsafe.Add(a, uint32(ip))))
	tL = tK - A1
	*(*uint32)(unsafe.Add(a, uint32(iq))) = uint32(tL)
	qa = 4
	qb = 1
	qc = p8 + qb
	tM = tL >> 32
	qd = p9 - qb
	if qd != 0 {
		p8 = qc
		tK = tM
		ip = ip + qa
		iq = iq + qa
		p9 = qd
		goto fb
	}
	ir = qc
	kK = tM
fc:
	if uint32(B-y) <= 4294967292 {
		goto fd
	}
	tT = kK
fe:
	kL = tT
	bB = y
	goto S
fa:
	ir = B
	kK = bL
	goto fc
fd:
	qe = ir << 2
	is = y
	qf = ir
	tN = kK
	it = p
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = qe + it
	eR = is + qe
	A2 = int64(*(*uint32)(unsafe.Add(a, uint32(eR))))
	tO = tN - A2
	*(*uint32)(unsafe.Add(a, uint32(eQ))) = uint32(tO)
	iu = 4
	fo = 32
	A3 = int64(*(*uint32)(unsafe.Add(a, uint32(eR+iu))))
	tP = tO>>(uint(fo)%64) - A3
	*(*uint32)(unsafe.Add(a, uint32(eQ+iu))) = uint32(tP)
	qg = 8
	A4 = int64(*(*uint32)(unsafe.Add(a, uint32(eR+qg))))
	tQ = tP>>(uint(fo)%64) - A4
	*(*uint32)(unsafe.Add(a, uint32(eQ+qg))) = uint32(tQ)
	qh = 12
	A5 = int64(*(*uint32)(unsafe.Add(a, uint32(eR+qh))))
	tR = tQ>>(uint(fo)%64) - A5
	*(*uint32)(unsafe.Add(a, uint32(eQ+qh))) = uint32(tR)
	tS = tR >> (uint(fo) % 64)
	qi = 16
	qj = qf + iu
	if y != qj {
		is = is + qi
		qf = qj
		tN = tS
		it = it + qi
		goto ff
	}
	tT = tS
	goto fe
e8:
	iy = (r - a3) & 3
	if iy != 0 {
		goto fg
	}
	iB = a3
fh:
	if uint32(a3-r) <= 4294967292 {
		goto fi
	}
fj:
	eU = r
	goto e9
fg:
	qo = p + a3<<2
	iz = qo
	iA = qo
	qp = iy
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yh = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = yh
	qq = 4
	qr = qp - 1
	if qr != 0 {
		iz = iz + qq
		iA = iA + qq
		qp = qr
		goto fk
	}
	iB = a3 + iy
	goto fh
fi:
	qs = iB << 2
	iC = p
	qt = iB
	iD = p
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = iD + qs
	eT = iC + qs
	yi = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = yi
	iE = 4
	yj = *(*int32)(unsafe.Add(a, uint32(eT+iE)))
	*(*int32)(unsafe.Add(a, uint32(eS+iE))) = yj
	qu = 8
	yk = *(*int32)(unsafe.Add(a, uint32(eT+qu)))
	*(*int32)(unsafe.Add(a, uint32(eS+qu))) = yk
	qv = 12
	yl = *(*int32)(unsafe.Add(a, uint32(eT+qv)))
	*(*int32)(unsafe.Add(a, uint32(eS+qv))) = yl
	qw = 16
	qx = qt + iE
	if r != qx {
		iC = iC + qw
		qt = qx
		iD = iD + qw
		goto fl
	}
	goto fj
ej:
	av = iF
	iH = p
	aK = r
	bl = qz
	goto ek
el:
	eV = iH
	eW = p
	eX = bl
	tX = kM
	qA = iG
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A7 = int64(*(*uint32)(unsafe.Add(a, uint32(eX))))
	A8 = int64(*(*uint32)(unsafe.Add(a, uint32(eV))))
	tY = A7 + (tX + A8)
	*(*uint32)(unsafe.Add(a, uint32(eW))) = uint32(tY)
	iI = 4
	A9 = int64(*(*uint32)(unsafe.Add(a, uint32(eX+iI))))
	Ba = int64(*(*uint32)(unsafe.Add(a, uint32(eV+iI))))
	tZ = 32
	t0 = A9 + (Ba + int64(uint64(tY)>>(uint(tZ)%64)))
	*(*uint32)(unsafe.Add(a, uint32(eW+iI))) = uint32(t0)
	kN = int64(uint64(t0) >> (uint(tZ) % 64))
	iJ = 8
	iK = qA + 2
	if aK&-2 != iK {
		eV = eV + iJ
		eW = eW + iJ
		eX = eX + iJ
		tX = kN
		qA = iK
		goto fm
	}
	if aK&1 == 0 {
		fp = kN
		goto Q
	}
	t1 = kN
	qB = iK
	goto em
y:
	if base.B2i32(p == bl)&base.B2i32(r == av) != 0 {
		goto c
	}
	if uint32(aL) < uint32(av) {
		goto fn
	}
	e0 = aL
fo:
	if uint32(r) <= uint32(e0) {
		goto c
	}
	qR = (r - e0) << 2
	if qR == 0 {
		goto c
	}
	base.MemoryFill(m, p+e0<<2, int32(0), qR)
	goto c
en:
	qC = aK << 2
	iM = bl + qC
	iN = p + qC
	iO = aK
	t3 = fp
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t3 == 0 {
		aL = iO
		goto y
	}
	Bd = int64(*(*uint32)(unsafe.Add(a, uint32(iM))))
	t4 = Bd + 1
	*(*uint32)(unsafe.Add(a, uint32(iN))) = uint32(t4)
	qD = 4
	t5 = int64(uint64(t4) >> 32)
	qE = iO + 1
	if av != qE {
		iM = iM + qD
		iN = iN + qD
		iO = qE
		t3 = t5
		goto fp
	}
	cq = av
	t6 = t5
	goto eo
ep:
	if t6 == 0 {
		aL = cq
		goto y
	}
	qF = 1
	*(*int32)(unsafe.Add(a, uint32(p+cq<<2))) = qF
	qG = cq + qF
	if qG != r {
		aL = qG
		goto y
	}
	goto c
fn:
	iP = (av - aL) & 3
	if iP != 0 {
		goto fq
	}
	iS = aL
fr:
	if uint32(aL-av) <= 4294967292 {
		goto fs
	}
ft:
	e0 = av
	goto fo
fq:
	qH = aL << 2
	qI = iP
	iQ = bl + qH
	iR = p + qH
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = ym
	qJ = 4
	qK = qI - 1
	if qK != 0 {
		qI = qK
		iQ = iQ + qJ
		iR = iR + qJ
		goto fu
	}
	iS = iP + aL
	goto fr
fs:
	qL = iS << 2
	iT = p
	qM = av - iS
	iU = bl
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = iT + qL
	eZ = qL + iU
	yn = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = yn
	iV = 4
	yo = *(*int32)(unsafe.Add(a, uint32(eZ+iV)))
	*(*int32)(unsafe.Add(a, uint32(eY+iV))) = yo
	qN = 8
	yp = *(*int32)(unsafe.Add(a, uint32(eZ+qN)))
	*(*int32)(unsafe.Add(a, uint32(eY+qN))) = yp
	qO = 12
	yq = *(*int32)(unsafe.Add(a, uint32(eZ+qO)))
	*(*int32)(unsafe.Add(a, uint32(eY+qO))) = yq
	qP = 16
	qQ = qM - iV
	if qQ != 0 {
		iT = iT + qP
		qM = qQ
		iU = iU + qP
		goto fv
	}
	goto ft
eq:
	qS = q << 2
	qT = *(*int32)(unsafe.Add(a, uint32(qS+n)))
	if qT == 0 {
		bp = e
		bH = s
		bI = l
		bq = n
		aw = d
		a4 = o
		aN = q
		goto h
	}
	if o == 0 {
		bp = e
		bH = s
		bI = l
		bq = n
		aw = d
		a4 = o
		aN = q
		goto h
	}
	qU = s - q
	iW = e + qS
	fq = base.I64_extend_i32_u(qT)
	t7 = 0
	qV = 0
	if o == 1 {
		j5 = e
		j6 = s
		fb = l
		rM = qV
		j7 = n
		rN = iW
		j8 = d
		kZ = t7
		j9 = qU
		ka = o
		kb = q
		ut = fq
		goto bn
	}
	qW = qV
	e1 = l
	cr = iW
	t8 = t7
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t9 = 0
	Be = int64(*(*uint32)(unsafe.Add(a, uint32(e1))))
	ua = Be*fq + t8
	if ua != t9 {
		goto fx
	}
	uc = t9
fy:
	Bg = int64(*(*uint32)(unsafe.Add(a, uint32(e1+4))))
	ud = uc + fq*Bg
	if ud == 0 {
		goto fz
	}
	qX = cr + 4
	Bh = int64(*(*uint32)(unsafe.Add(a, uint32(qX))))
	ue = Bh + ud
	*(*uint32)(unsafe.Add(a, uint32(qX))) = uint32(ue)
	kO = int64(uint64(ue) >> 32)
fA:
	qY = 8
	iX = qW + 2
	if iX != o&-2 {
		qW = iX
		e1 = e1 + qY
		cr = cr + qY
		t8 = kO
		goto fw
	}
	jX = e
	jY = s
	jZ = l
	rJ = iX
	j0 = n
	rK = iW
	j1 = d
	kY = kO
	rL = o & 1
	j2 = qU
	j3 = o
	j4 = q
	us = fq
	goto bm
fx:
	Bf = int64(*(*uint32)(unsafe.Add(a, uint32(cr))))
	ub = Bf + ua
	*(*uint32)(unsafe.Add(a, uint32(cr))) = uint32(ub)
	uc = int64(uint64(ub) >> 32)
	goto fy
fz:
	kO = 0
	goto fA
es:
	Bj = int64(*(*uint32)(unsafe.Add(a, uint32(cs))))
	uj = Bj + ui
	*(*uint32)(unsafe.Add(a, uint32(cs))) = uint32(uj)
	uk = int64(uint64(uj) >> 32)
	goto et
eu:
	kP = 0
	goto ev
a8:
	q7 = 0
	yt = m.G1
	if yt == 2 {
		goto fB
	}
	ji = i
	q9 = q7
fC:
	yA = m.G1
	if yA == 2 {
		goto fD
	}
	ra = q7
fE:
	yH = m.G1
	if yH == 0 {
		goto fF
	}
	jj = ji
	jk = q9
fG:
	yK = m.G1
	rb = 0
	if base.B2i32(yK == rb)|base.B2i32(ra == rb) != 0 {
		goto fH
	}
fI:
	yM = m.G1
	if yM == 0 {
		goto fJ
	}
fK:
	yW = m.G1
	if yW == 1 {
		H = e
		I = s
		J = l
		K = i0
		L = n
		N = i1
		O = i2
		P = i3
		Q = c
		R = d
		am = C
		S = i4
		T = i5
		U = i6
		V = i7
		W = i
		X = o
		Y = q
		Z = i8
		aa = i9
		ab = ja
		an = D
		ac = jb
		ad = jc
		ae = jd
		af = je
		ag = jf
		ah = jg
		ai = jh
		aj = u
		ak = v
		al = 9
		goto b
	}
	goto a9
fB:
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw - 8
	yx = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(yx)))
	yy = *(*int32)(unsafe.Add(a, uint32(q8)))
	yz = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	ji = yy
	q9 = yz
	goto fC
fL:
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = 0
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 4
	yS = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = jj
	*(*int32)(unsafe.Add(a, uint32(rc)+4)) = jk
	yT = m.G2
	yU = m.G2
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = yV + 8
	goto fK
fD:
	yB = m.G2
	yC = m.G2
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = yD - 4
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	ra = yG
	goto fE
fF:
	yI = m.G0
	e3 = yI - 16
	m.G0 = e3
	*(*int32)(unsafe.Add(a, uint32(e3))) = ji
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = 4
	yJ = *(*int32)(unsafe.Add(a, _consts[22]))
	jj = yJ
	jk = e3
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn5099(m, jj, 25350671, jk)
	a = m.M
	b = m.StepsLeft
	yL = m.G1
	if yL == 1 {
		goto fL
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ru = 0
	yZ = m.G1
	if yZ == 2 {
		goto fM
	}
	jx = 4
	rw = ru
fN:
	y6 = m.G1
	if y6 == 2 {
		goto fO
	}
	rx = ru
fP:
	zd = m.G1
	if zd == 0 {
		goto fQ
	}
	jy = jx
	jz = rw
fR:
	zg = m.G1
	ry = 0
	if base.B2i32(zg == ry)|base.B2i32(rx == ry) != 0 {
		goto fS
	}
fT:
	zi = m.G1
	if zi == 0 {
		goto fU
	}
fV:
	zs = m.G1
	if zs == 1 {
		H = jl
		I = jm
		J = jn
		K = jo
		L = jp
		N = rd
		O = jq
		P = re
		Q = jr
		R = js
		am = kQ
		S = rf
		T = rg
		U = rh
		V = jt
		W = ju
		X = jv
		Y = jw
		Z = ri
		aa = rj
		ab = rk
		an = kR
		ac = rl
		ad = rm
		ae = rn
		af = ro
		ag = rp
		ah = rq
		ai = rr
		aj = rs
		ak = rt
		al = 10
		goto b
	}
	goto bd
fM:
	y0 = m.G2
	y1 = m.G2
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y2 - 8
	y3 = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = *(*int32)(unsafe.Add(a, uint32(rv)))
	y5 = *(*int32)(unsafe.Add(a, uint32(rv)+4))
	jx = y4
	rw = y5
	goto fN
fW:
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = 0
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn + 4
	zo = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = jy
	*(*int32)(unsafe.Add(a, uint32(rz)+4)) = jz
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 8
	goto fV
fO:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	rx = zc
	goto fP
fQ:
	ze = m.G0
	e4 = ze - 16
	m.G0 = e4
	*(*int32)(unsafe.Add(a, uint32(e4))) = jx
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = jr
	zf = *(*int32)(unsafe.Add(a, _consts[22]))
	jy = zf
	jz = e4
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn5099(m, jy, 25350671, jz)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto fW
	}
	goto fT
fU:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	rB = base.B2i32(ct == 0)
	if ct == 0 {
		e8 = jA
		jQ = rB
		jR = jB
		jS = jC
		jT = jD
		jU = jE
		bm = jF
		cw = kS
		jV = ct
		cu = jG
		bC = jH
		e9 = jI
		kX = kT
		goto z
	}
	rC = rB
	goto bh
bj:
	rE = e6 << 2
	Bm = int64(*(*uint32)(unsafe.Add(a, uint32(rE+e5))))
	kV = fs*Bm + kU
	kW = 0
	rF = base.B2i32(kV == kW)
	if kV == kW {
		e8 = jJ
		jQ = rF
		jR = e5
		jS = e6
		jT = jK
		jU = e7
		bm = jL
		cw = kW
		jV = jM
		cu = jN
		bC = jO
		e9 = jP
		kX = fs
		goto z
	}
	rG = rE + e7
	Bn = int64(*(*uint32)(unsafe.Add(a, uint32(rG))))
	un = kV + Bn
	*(*uint32)(unsafe.Add(a, uint32(rG))) = uint32(un)
	rH = rF
	uo = int64(uint64(un) >> 32)
	goto bk
bl:
	if uint32(cu) <= uint32(bC) {
		z = bm
		goto a
	}
	if cw == 0 {
		z = bm
		goto a
	}
	rI = 2
	fa = e9<<(uint(rI)%32) + bC<<(uint(rI)%32) + e8
	jW = bC + 1
	up = cw
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bo = int64(*(*uint32)(unsafe.Add(a, uint32(fa))))
	uq = Bo + up
	*(*uint32)(unsafe.Add(a, uint32(fa))) = uint32(uq)
	if uint32(cu) <= uint32(jW) {
		z = bm
		goto a
	}
	ur = int64(uint64(uq) >> 32)
	if ur != 0 {
		fa = fa + 4
		jW = jW + 1
		up = ur
		goto fX
	}
	z = bm
	goto a
bo:
	rO = rM << 2
	Bp = int64(*(*uint32)(unsafe.Add(a, uint32(rO+fb))))
	uu = ut*Bp + kZ
	uv = 0
	if uu == uv {
		bn = j5
		bD = j6
		bE = fb
		bF = j7
		bG = j8
		ft = uv
		fc = j9
		aM = ka
		bo = kb
		goto A
	}
	rP = rO + rN
	Bq = int64(*(*uint32)(unsafe.Add(a, uint32(rP))))
	uw = uu + Bq
	*(*uint32)(unsafe.Add(a, uint32(rP))) = uint32(uw)
	ux = int64(uint64(uw) >> 32)
	goto bp
bq:
	if uint32(fc) <= uint32(aM) {
		bp = bn
		bH = bD
		bI = bE
		bq = bF
		aw = bG
		a4 = aM
		aN = bo
		goto h
	}
	if ft == 0 {
		bp = bn
		bH = bD
		bI = bE
		bq = bF
		aw = bG
		a4 = aM
		aN = bo
		goto h
	}
	rQ = 2
	fd = bo<<(uint(rQ)%32) + aM<<(uint(rQ)%32) + bn
	kc = aM + 1
	uy = ft
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Br = int64(*(*uint32)(unsafe.Add(a, uint32(fd))))
	uz = Br + uy
	*(*uint32)(unsafe.Add(a, uint32(fd))) = uint32(uz)
	if uint32(fc) <= uint32(kc) {
		bp = bn
		bH = bD
		bI = bE
		bq = bF
		aw = bG
		a4 = aM
		aN = bo
		goto h
	}
	uA = int64(uint64(uz) >> 32)
	if uA != 0 {
		fd = fd + 4
		kc = kc + 1
		uy = uA
		goto fY
	}
	goto br
bs:
	rR = a4 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(rR+bI)))
	if rS == 0 {
		z = aw
		goto a
	}
	kd = aN + 1
	rT = bH - a4
	rU = bp + rR
	k0 = base.I64_extend_i32_u(rS)
	uB = 0
	if aN == 0 {
		goto fZ
	}
	rV = 0
	fe = bq
	cv = rU
	uC = uB
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = 0
	Bs = int64(*(*uint32)(unsafe.Add(a, uint32(fe))))
	uE = Bs*k0 + uC
	if uE != uD {
		goto f1
	}
	uG = uD
f2:
	Bu = int64(*(*uint32)(unsafe.Add(a, uint32(fe+4))))
	uH = uG + k0*Bu
	if uH == 0 {
		goto f3
	}
	rW = cv + 4
	Bv = int64(*(*uint32)(unsafe.Add(a, uint32(rW))))
	uI = Bv + uH
	*(*uint32)(unsafe.Add(a, uint32(rW))) = uint32(uI)
	fu = int64(uint64(uI) >> 32)
f4:
	rX = 8
	ke = rV + 2
	if kd&-2 != ke {
		rV = ke
		fe = fe + rX
		cv = cv + rX
		uC = fu
		goto f0
	}
	if kd&1 == 0 {
		fv = fu
		goto U
	}
	rY = ke
	uJ = fu
f5:
	rZ = rY << 2
	Bw = int64(*(*uint32)(unsafe.Add(a, uint32(rZ+bq))))
	uK = k0*Bw + uJ
	uL = 0
	if uK == uL {
		fv = uL
		goto U
	}
	r0 = rZ + rU
	Bx = int64(*(*uint32)(unsafe.Add(a, uint32(r0))))
	uM = uK + Bx
	*(*uint32)(unsafe.Add(a, uint32(r0))) = uint32(uM)
	fv = int64(uint64(uM) >> 32)
U:
	if uint32(rT) <= uint32(kd) {
		z = aw
		goto a
	}
	if fv == 0 {
		z = aw
		goto a
	}
	kf = 2
	ff = a4<<(uint(kf)%32) + aN<<(uint(kf)%32) + bp + 4
	kg = aN + kf
	uN = fv
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	By = int64(*(*uint32)(unsafe.Add(a, uint32(ff))))
	uO = By + uN
	*(*uint32)(unsafe.Add(a, uint32(ff))) = uint32(uO)
	if uint32(rT) <= uint32(kg) {
		z = aw
		goto a
	}
	uP = int64(uint64(uO) >> 32)
	if uP != 0 {
		ff = ff + 4
		kg = kg + 1
		uN = uP
		goto f6
	}
	goto bt
fZ:
	rY = 0
	uJ = uB
	goto f5
f1:
	Bt = int64(*(*uint32)(unsafe.Add(a, uint32(cv))))
	uF = Bt + uE
	*(*uint32)(unsafe.Add(a, uint32(cv))) = uint32(uF)
	uG = int64(uint64(uF) >> 32)
	goto f2
f3:
	fu = 0
	goto f4
bu:
	zC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if zC != 0 {
		goto f7
	}
V:
	m.G0 = z + 32
	goto bv
f7:
	kh = z + 4
	zD = *(*int32)(unsafe.Add(a, uint32(kh)))
	if zD == 0 {
		goto W
	}
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(kh))) = r1
	if ki == r1 {
		goto W
	}
	zE = *(*int32)(unsafe.Add(a, uint32(ki+8)))
	r2 = ki + 4
	zF = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int64)(unsafe.Add(a, uint32(r2))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, zF, zE)
	a = m.M
	b = m.StepsLeft
W:
	goto V
	goto V
}
func Fn5997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, oK, oL, oM, oN, oO, n, oP, oQ, oR, oS, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd int32
	var S, eT, eU, jY, eV, jZ, eW, eX, eY, eZ, e0, e1, e2, e3, e4, j0 int32
	var e5, e6, e7, e8, e9, fa, ac, ad, ae, pe, pf, pg, ph, pi, pj, pk int32
	var o, pl, pm, aA, j1, j2, fb, c, co, Z, pn, po, j3, U, bd, j4 int32
	var fc, V, fd, cp, cq, cr, cs, ct, cu, cv, cw, fe, ff, cx, cy, cz int32
	var pp, j5, pq, fg, pr, j6, j7, j8, cA, cB, fh, af, aa, ps, j9, pt int32
	var fi, ka, ag, kb, X, ak, al, kc, kd, ke, kf, ah, kg, kh, ki, kj int32
	var kk, kl, pu, cC, km, cD, pv, kn, fj, fk, pw, px, ko, kp, d, bC int32
	var bD, aB, aw, fl, ab, T, W, ai, py, kq, pz, pA, kr, pB, ks, cE int32
	var pC, kt, pD, cF, pE, ku, fm, cG, cH, aq, pF, pG, fn, kv, pH, kw int32
	var kx, pI, ky, f, cI, fo, pJ, kz, kA, pK, pL, pM, pN, pO, cJ, pP int32
	var pQ, pR, pS, fp, fq, bE, kB, pT, pU, pV, pW, pX, pY, pZ, kC, p0 int32
	var p1, fr, fs, p2, kD, p3, p4, kE, p5, p6, p7, p8, p9, qa, qb, cK int32
	var qc, qd, qe, kF, qf, kG, qg, qh, kH, kI, kJ, ft, qi, cL, qj, qk int32
	var ql, fu, kK, qm, kL, kM, qn, kN, g, cM, qo, kO, qp, qq, qr, qs int32
	var qt, cN, qu, qv, qw, qx, fv, fw, bF, kP, qy, qz, qA, qB, qC, qD int32
	var qE, kQ, qF, qG, fx, fy, qH, kR, qI, qJ, kS, qK, qL, qM, qN, qO int32
	var qP, qQ, cO, qR, qS, qT, kT, kU, qU, kV, qV, qW, kW, kX, fz, qX int32
	var kY, fA, cP, qY, cQ, qZ, q0, q1, q2, kZ, fB, q3, k0, q4, fC, q5 int32
	var k1, fD, k2, q6, q7, q8, k3, q9, be, cR, bf, ax, ra, k4, cS, fE int32
	var rb, rc, rd, re, k5, cT, bG, rf, cU, rg, k6, k7, fF, rh, cV, ri int32
	var rj, rk, rl, rm, cW, rn, ro, rp, rq, bg, k8, k9, la, rr, rs, rt int32
	var ru, rv, rw, rx, fG, ry, rz, cX, lb, an, fH, rA, lc, fI, fJ, ld int32
	var rB, cY, fK, rC, fL, rD, rE, rF, fM, fN, rG, le, rH, rI, rJ, rK int32
	var lf, rL, rM, rN, lg, rO, rP, rQ, rR, rS, rT, cZ, rU, rV, rW, rX int32
	var fO, rY, lh, rZ, fP, r0, li, bh, fQ, lj, fR, r1, lk, bH, c0, c1 int32
	var r2, r3, r4, c2, bi, bj, at, au, r5, r6, ll, c3, r7, lm, r8, r9 int32
	var sa, sb, sc, c4, sd, se, sf, sg, fS, fT, bI, ln, sh, si, sj, sk int32
	var sl, sm, sn, lo, so, sp, fU, fV, sq, lp, sr, ss, lq, st, su, sv int32
	var sw, sx, sy, sz, c5, sA, sB, sC, lr, sD, ls, sE, sF, lt, sG, lu int32
	var lv, fW, aC, sH, sI, lw, sJ, c6, a4, sK, sL, fX, lx, sM, ly, lz int32
	var sN, lA, h, c7, sO, lB, sP, sQ, sR, sS, sT, c8, sU, sV, sW, sX int32
	var fY, fZ, bJ, lC, sY, sZ, s0, s1, s2, s3, s4, lD, s5, s6, f0, f1 int32
	var s7, lE, s8, s9, lF, ta, tb, tc, td, te, tf, tg, c9, th, ti, tj int32
	var lG, tk, lH, tl, tm, lI, lJ, lK, tn, to, tp, lL, da, db, tq, tr int32
	var ts, f2, tt, f3, lM, tu, lN, tv, bK, dc, dd, tw, tx, ty, de, tz int32
	var tA, f4, lO, tB, lP, lQ, tC, lR, i, lS, df, tD, lT, tE, tF, tG int32
	var tH, tI, dg, tJ, tK, tL, tM, f5, f6, bL, lU, tN, tO, tP, tQ, tR int32
	var tS, tT, lV, tU, tV, f7, f8, tW, lW, tX, tY, lX, tZ, t0, t1, t2 int32
	var t3, t4, t5, dh, t6, t7, t8, lY, t9, lZ, ua, ub, l2, l3, a5, aD int32
	var aE, aF, aG, aH, uc, di, l4, l5, l6, ud, ue, l7, dj, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, uf, l8, l9, gn, gp int32
	var bM, gq, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, ug, uh, ui, a6, aI, uj, uk, ul, um, un, bk, uo, ma, up, dk int32
	var b2, dl, uq, b3, ur, us, bl, dm, ut, gr, uu, b4, dn, do, uv, uw int32
	var mb, ux, uy, uz, uA, mc, uB, md, dp, dq, gs, uC, uD, me, dr, gt int32
	var gu, uE, uF, b5, bm, bn, uG, uH, ds, uI, uJ, mf, am, ao, dt, mg int32
	var gv, gw, gx, gy, mh, gz, gA, ay, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, mi, uK, gM, mj, du, gN, aj, uL, mk, a7, ml, dv, dw int32
	var mm, b6, Y, b7, b8, gO, b9, ca, cb, cc, dx, dy, cd, ce, cf, mn int32
	var uM, mo, mp, gP, dz, az, uN, mq, ar, mr, uO, uP, dA, uQ, uR, gQ int32
	var ms, uS, mt, mu, uT, mv, j, dB, uU, mw, uV, uW, uX, uY, uZ, dC int32
	var u0, u1, u2, u3, gR, gS, cg, mx, u4, u5, u6, u7, u8, u9, va, my int32
	var vb, vc, gT, gU, vd, mz, ve, vf, mA, vg, vh, vi, vj, vk, vl, vm int32
	var dD, vn, vo, vp, mB, vq, mC, gV, vr, gW, mD, mE, gX, vs, mF, dE int32
	var aJ, vt, gY, mG, mH, vu, mI, dF, gZ, g0, bo, aK, av, vv, mJ, mK int32
	var mL, dG, ch, mM, mN, mO, g1, mP, vw, mQ, g2, dH, vx, g3, mR, vy int32
	var mS, vz, mT, mU, mV, g4, mW, g5, mX, g6, vA, vB, dI, bp, bq, aL int32
	var br, a8, bs, aM, bt, bu, a9, bv, bw, vC, mY, mZ, m0, m1, ap, vD int32
	var m2, vE, g7, vF, dJ, ci, vG, vH, g8, m3, vI, m4, m5, vJ, m6, k int32
	var dK, vK, m7, vL, vM, vN, vO, vP, dL, vQ, vR, vS, vT, g9, ha, cj int32
	var m8, vU, vV, vW, vX, vY, vZ, v0, m9, v1, v2, hb, hc, v3, na, v4 int32
	var v5, nb, v6, v7, v8, v9, wa, wb, wc, dM, wd, we, wf, nc, wg, nd int32
	var ne, wh, dN, nf, ng, hd, wi, dO, wj, wk, wl, wm, wn, wo, nh, wp int32
	var wq, he, dP, wr, ws, wt, wu, wv, ww, wx, ni, wy, wz, nj, wA, nk int32
	var wB, wC, wD, wE, wF, wG, wH, wI, nl, wJ, wK, wL, wM, wN, ck, hf int32
	var cl, wO, nm, nn, no, dQ, hg, dR, bx, hh, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, wP, d2, np, nq, nr, hi, ns, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, wQ, d3, nt, nu, nv, e int32
	var nw, hy, aN, aO, aP, aQ, by, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, wR, d4, nx, ny, ba, wS, wT, wU, wV, nz, nA, nB, nC int32
	var nD, nE, hz, nF, nG, nH, nI, nJ, nK, nL, nM, nN, wW, wX, nO, nP int32
	var nQ, nR, wY, nS, nT, nU, nV, nW, d5, wZ, w0, w1, w2, w3, d6, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, hY, w4, nX, w5, w6, w7, w8, w9, nY int32
	var xa, xb, hZ, d7, xc, xd, xe, xf, xg, xh, xi, nZ, xj, xk, n0, xl int32
	var n1, xm, xn, xo, xp, xq, xr, xs, xt, n2, xu, xv, xw, xx, xy, n3 int32
	var h0, h1, bz, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, d8, im, in, xz, d9, xA, xB, xC, xD, xE int32
	var xF, n4, xG, xH, io, ea, xI, xJ, xK, xL, xM, xN, xO, n5, xP, xQ int32
	var n6, xR, n7, xS, xT, xU, xV, xW, xX, xY, xZ, n8, x0, x1, x2, x3 int32
	var x4, n9, eb, ip, bb, ec, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, ed, iI, iJ, x5, ee, x6, x7, x8 int32
	var x9, ya, yb, oa, yc, yd, iK, ef, ye, yf, yg, yh, yi, yj, yk, ob int32
	var yl, ym, oc, yn, od, yo, yp, yq, yr, ys, yt, yu, yv, oe, yw, yx int32
	var yy, yz, yA, l, of, eg, as, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, cm, et, eu, ev, ew, ex, ey, ez, eA, eB, yB, yC, yD int32
	var yE, yF, yG, yH, yI, yJ, yK, yL, eC, yM, og, yN, yO, yP, yQ, yR int32
	var eD, yS, yT, yU, yV, iL, iM, cn, oh, yW, yX, yY, yZ, y0, y1, y2 int32
	var oi, y3, y4, iN, iO, y5, oj, y6, y7, ok, y8, y9, za, zb, zc, zd int32
	var ze, eE, zf, zg, zh, ol, zi, iP, zj, zk, zl, zm, zn, zo, zp, zq int32
	var zr, zs, zt, zu, zv, zw, zx, zy, zz, eF, zA, zB, zC, zD, zE, zF int32
	var om, zG, zH, iQ, eG, zI, zJ, zK, zL, zM, zN, zO, on, zP, zQ, oo int32
	var zR, op, zS, zT, zU, zV, zW, zX, zY, zZ, oq, z0, z1, z2, z3, z4 int32
	var or, eH, eI, bA, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, z5, eJ, z6, z7, z8, z9 int32
	var Aa, Ab, os, Ac, Ad, jd, eK, Ae, Af, Ag, Ah, Ai, Aj, Ak, ot, Al int32
	var Am, ou, An, ov, Ao, Ap, Aq, Ar, As, At, Au, Av, ow, Aw, Ax, Ay int32
	var Az, AA, ox, eL, eM, bB, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, AB, eN, AC, AD int32
	var AE, AF, AG, AH, oy, AI, AJ, jA, eO, AK, AL, AM, AN, AO, AP, AQ int32
	var oz, AR, AS, oA, AT, oB, AU, AV, AW, AX, AY, AZ, A0, A1, oC, A2 int32
	var A3, A4, A5, A6, a3, eP, jB, bc, jC, jD, jE, jF, jG, eQ, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, A7, A8 int32
	var A9, Ba, Bb, Bc, oD, oE, Bd, Be, Bf, Bg, Bh, Bi, oF, Bj, Bk, jX int32
	var eR, Bl, Bm, Bn, Bo, Bp, Bq, Br, oG, Bs, Bt, oH, Bu, oI, Bv, Bw int32
	var Bx, By, Bz, BA, BB, BC, oJ, BD, BE, BF, BG, BH, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, BI, BJ, BK, BL, BM, BN, p, BO, BP, BQ int32
	var eS, BR, BS, BT, BU, BV int64
	q = 0
	oK = m.G1
	if oK == 2 {
		goto W
	}
	S = l0
	eT = l1
	eU = q
	jY = q
	eV = q
	jZ = q
	eW = q
	eX = q
	eY = q
	eZ = q
	e0 = q
	e1 = q
	e2 = q
	e3 = q
	e4 = q
	j0 = q
	e5 = q
	e6 = q
	e7 = q
	e8 = q
	e9 = q
	fa = q
	ac = q
	ad = q
	ae = q
X:
	pe = m.G1
	if pe == 2 {
		goto Y
	}
	o = q
Z:
	pl = m.G1
	if pl == 0 {
		goto aa
	}
	fb = eT
	c = jY
	co = jZ
	Z = j0
ab:
	pn = m.G1
	if pn == 0 {
		goto ac
	}
	j3 = co
	U = e1
ad:
	bd = fb
	j4 = eU
	fc = eV
	V = j3
	fd = eW
	cp = eX
	cq = eY
	cr = eZ
	cs = e0
	ct = e2
	cu = e3
	cv = e4
	cw = e5
	fe = e6
	ff = e7
	cx = e8
	cy = e9
	cz = fa
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = m.G1
	if pp == 0 {
		goto af
	}
	cA = j4
	cB = fc
	fh = fd
	af = fe
	aa = ff
ag:
	ps = m.G1
	if ps == 0 {
		goto ah
	}
	ka = bd
	ag = cp
	kb = cq
	X = ct
	ak = cx
	al = cz
ai:
	kc = ka
	kd = cA
	ke = cB
	kf = fh
	ah = kb
	kg = cr
	kh = cs
	ki = cu
	kj = cv
	kk = cw
	kl = cy
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pu = m.G1
	if pu == 0 {
		goto ak
	}
	d = kc
	bC = kd
	bD = ke
	aB = kf
	aw = kg
	fl = kh
	ab = ki
	T = kj
	W = kk
	ai = kl
al:
	py = m.G1
	if py == 0 {
		goto am
	}
	cG = bC
	cH = bD
	aq = fl
an:
	pF = m.G1
	if pF == 0 {
		goto ao
	}
	cI = cG
	fo = cH
ap:
	pJ = m.G1
	kz = 0
	if base.B2i32(pJ == kz)|base.B2i32(o == kz) != 0 {
		goto aq
	}
	kG = cI
ar:
	qg = m.G1
	if qg == 0 {
		goto as
	}
	kI = kG
at:
	kJ = kI
	ft = fo
au:
	qi = m.G1
	if qi != 0 {
		goto av
	}
	cL = base.B2i32(W == 0)
aw:
	qj = m.G1
	if qj == 0 {
		goto ax
	}
	cM = cL
ay:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(o == 1) != 0 {
		goto az
	}
	kV = cM
aA:
	qV = m.G1
	if qV == 0 {
		goto aB
	}
	kX = kV
aC:
	fz = kX
p:
	qX = m.G1
	if qX == 0 {
		goto aD
	}
	fA = fz
	cP = ft
aE:
	qY = m.G1
	if qY == 0 {
		goto aF
	}
	cQ = fA
aG:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(o == 2) != 0 {
		goto aH
	}
aI:
	q1 = m.G1
	if q1 == 0 {
		goto aJ
	}
	kZ = cQ
aK:
	fB = kZ
aL:
	q3 = m.G1
	if q3 == 0 {
		goto aM
	}
	be = fB
	cR = cP
	bf = aB
	ax = aw
aN:
	ra = m.G1
	if ra == 0 {
		goto aO
	}
	cS = be
	fE = cR
aP:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(o == 3) != 0 {
		goto aQ
	}
aR:
	rd = m.G1
	if rd == 0 {
		goto aS
	}
	k5 = cS
aT:
	cT = k5
	bG = fE
q:
	rf = m.G1
	if rf != 0 {
		goto aU
	}
	cU = base.B2i32(cT == 1)
aV:
	rg = m.G1
	if rg == 0 {
		goto aW
	}
	fF = cU
aX:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(o == 4) != 0 {
		goto aY
	}
aZ:
	fO = fF
r:
	rY = m.G1
	if rY == 0 {
		goto a0
	}
	bH = fO
	c0 = bG
	c1 = bf
a1:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(o == 5) != 0 {
		goto a2
	}
a3:
	r4 = m.G1
	if r4 == 0 {
		a5 = d
		aD = bH
		aE = c0
		aF = c1
		aG = ax
		aH = aq
		goto h
	}
	c2 = bH
	bi = c0
	bj = c1
	at = ax
	au = aq
s:
	r5 = m.G1
	if r5 == 0 {
		goto a4
	}
	c3 = c2
a5:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(o == 6) != 0 {
		goto a6
	}
	ls = c3
a7:
	sE = m.G1
	if sE == 0 {
		goto a8
	}
	lu = ls
	lv = bj
a9:
	fW = lu
	aC = lv
t:
	sH = m.G1
	if sH == 0 {
		goto ba
	}
	c6 = fW
	a4 = bi
bb:
	sK = m.G1
	if sK == 0 {
		goto bc
	}
	c7 = c6
bd:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(o == 7) != 0 {
		goto be
	}
	lH = c7
bf:
	tl = m.G1
	if tl == 0 {
		goto bg
	}
	lJ = lH
bh:
	lK = lJ
bi:
	tn = m.G1
	if tn == 0 {
		goto bj
	}
	da = lK
	db = aC
bk:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(o == 8) != 0 {
		goto bl
	}
	f2 = db
bm:
	tt = m.G1
	if tt == 0 {
		goto bn
	}
	bK = da
	dc = a4
	dd = f2
bo:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(o == 9) != 0 {
		goto bp
	}
	de = dc
bq:
	tz = m.G1
	if tz == 0 {
		goto br
	}
	df = d
bs:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(o == 10) != 0 {
		goto bt
	}
	lZ = df
bu:
	ua = m.G1
	if ua == 0 {
		goto bv
	}
	l3 = lZ
bw:
	a5 = l3
	aD = bK
	aE = de
	aF = dd
	aG = at
	aH = au
h:
	uc = m.G1
	if uc == 0 {
		goto bx
	}
	l5 = a5
	l6 = ah
by:
	ud = m.G1
	if ud == 0 {
		goto bz
	}
	l7 = l5
bA:
	dj = l7
	f9 = aD
	ga = aE
	gb = aF
	gc = ag
	gd = l6
	ge = aG
	gf = aH
	gg = X
	gh = ab
	gi = T
	gj = W
	gk = ak
	gl = ai
	gm = al
bB:
	uf = m.G1
	if uf == 0 {
		goto bC
	}
	l9 = V
bD:
	gn = dj
	gp = f9
	bM = ga
	gq = l9
	bN = gb
	bO = gc
	bP = gd
	bQ = ge
	bR = gf
	bS = U
	bT = gg
	bU = gh
	bV = gi
	bW = gj
	bX = af
	bY = aa
	bZ = gk
	b0 = gl
	b1 = gm
u:
	ug = m.G1
	if ug == 0 {
		goto bE
	}
	a6 = gn
	aI = gp
bF:
	uj = m.G1
	if uj == 0 {
		goto bG
	}
	dr = a6
	gt = aI
	gu = gq
bH:
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(o == 11) != 0 {
		goto bI
	}
bJ:
	b5 = dr
	bm = gt
	bn = gu
i:
	uG = m.G1
	if uG == 0 {
		goto bK
	}
	ds = b5
bL:
	uI = m.G1
	if uI == 0 {
		goto bM
	}
	mf = bR
	am = Z
	ao = ae
bN:
	dt = S
	mg = ds
	gv = bm
	gw = bM
	gx = bn
	gy = bN
	mh = bO
	gz = bP
	gA = bQ
	ay = mf
	gB = bS
	gC = bT
	gD = bU
	gE = bV
	gF = bW
	gG = bX
	gH = bY
	gI = bZ
	gJ = b0
	gK = b1
	gL = ac
	mi = ad
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uK = m.G1
	if uK == 0 {
		goto bP
	}
	du = mg
	gN = mh
	aj = mi
bQ:
	uL = m.G1
	if du != 0 {
		goto bR
	}
	mk = 1
bS:
	if mk != 0 {
		goto bT
	}
	e = dt
	nw = du
	hy = gv
	aN = gw
	aO = gx
	aP = gy
	aQ = gN
	by = gz
	aR = gA
	aS = gB
	aT = gC
	aU = gD
	aV = gE
	aW = gF
	aX = gG
	aY = gH
	aZ = gI
	a0 = gJ
	a1 = gK
	a2 = gL
bU:
	wR = m.G1
	if wR == 0 {
		goto bV
	}
	ny = nw
	ba = ay
bW:
	wS = m.G1
	if wS == 0 {
		goto bX
	}
	hB = e
	hC = ny
	hD = hy
	hE = aN
	hF = aO
	hG = aP
	hH = aQ
	hI = by
	hJ = aR
	hK = ba
	hL = aS
	hM = aT
	hN = aU
	hO = aV
	hP = am
	hQ = aW
	hR = aX
	hS = aY
	hT = aZ
	hU = a0
	hV = a1
	hW = a2
	hX = aj
	hY = ao
bY:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(o == 15) != 0 {
		goto bZ
	}
b0:
	xy = m.G1
	if xy == 0 {
		goto b1
	}
	n3 = hB
	h0 = hC
	h1 = hD
	bz = c
	h2 = hE
	h3 = hF
	h4 = hG
	h5 = o
	h6 = hH
	h7 = hI
	h8 = hJ
	h9 = hK
	ia = hL
	ib = hM
	ic = hN
	id = hO
	ie = hP
	ig = hQ
	ih = hR
	ii = hS
	ij = hT
	ik = hU
	il = hV
	d8 = hW
	im = hX
	in = hY
b2:
	xz = m.G1
	if xz == 0 {
		goto b3
	}
	d9 = n3
b4:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(h5 == 16) != 0 {
		goto b5
	}
b6:
	x4 = m.G1
	if x4 == 0 {
		goto b7
	}
	n9 = d9
	eb = h0
	ip = h1
	bb = bz
	ec = h2
	iq = h3
	ir = h4
	is = h5
	it = h6
	iu = h7
	iv = h8
	iw = h9
	ix = ia
	iy = ib
	iz = ic
	iA = id
	iB = ie
	iC = ig
	iD = ih
	iE = ii
	iF = ij
	iG = ik
	iH = il
	ed = d8
	iI = im
	iJ = in
b8:
	x5 = m.G1
	if x5 == 0 {
		goto b9
	}
	ee = n9
ca:
	x6 = m.G1
	if base.B2i32(x6 == 0)|base.B2i32(is == 17) != 0 {
		goto cb
	}
cc:
	yA = m.G1
	if yA == 0 {
		goto cd
	}
	l = ee
	of = eb
	eg = ip
	as = bb
	eh = ec
	ei = iq
	ej = ir
	ek = is
	el = it
	em = iu
	en = iv
	eo = iw
	ep = ix
	eq = iy
	er = iz
	es = iA
	cm = iB
	et = iC
	eu = iD
	ev = iE
	ew = iF
	ex = iG
	ey = iH
	ez = ed
	eA = iI
	eB = iJ
ce:
	yB = m.G1
	if yB == 0 {
		goto cf
	}
	eC = of
cg:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(ek == 18) != 0 {
		goto ch
	}
	iP = eC
ci:
	zj = m.G1
	if zj == 0 {
		goto cj
	}
	eF = l
ck:
	zA = m.G1
	if base.B2i32(zA == 0)|base.B2i32(ek == 19) != 0 {
		goto cl
	}
cm:
	z4 = m.G1
	if z4 == 0 {
		goto cn
	}
	or = eF
	eH = iP
	eI = eg
	bA = as
	iR = eh
	iS = ei
	iT = ej
	iU = ek
	iV = el
	iW = em
	iX = en
	iY = eo
	iZ = ep
	i0 = eq
	i1 = er
	i2 = es
	i3 = cm
	i4 = et
	i5 = eu
	i6 = ev
	i7 = ew
	i8 = ex
	i9 = ey
	ja = ez
	jb = eA
	jc = eB
co:
	z5 = m.G1
	if z5 == 0 {
		goto cp
	}
	eJ = or
cq:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(iU == 20) != 0 {
		goto cr
	}
cs:
	AA = m.G1
	if AA == 0 {
		goto ct
	}
	ox = eJ
	eL = eH
	eM = eI
	bB = bA
	je = iR
	jf = iS
	jg = iT
	jh = iU
	ji = iV
	jj = iW
	jk = iX
	jl = iY
	jm = iZ
	jn = i0
	jo = i1
	jp = i2
	jq = i3
	jr = i4
	js = i5
	jt = i6
	ju = i7
	jv = i8
	jw = i9
	jx = ja
	jy = jb
	jz = jc
cu:
	AB = m.G1
	if AB == 0 {
		goto cv
	}
	eN = ox
cw:
	AC = m.G1
	if base.B2i32(AC == 0)|base.B2i32(jh == 21) != 0 {
		goto cx
	}
cy:
	A6 = m.G1
	if A6 == 0 {
		goto cz
	}
	a3 = eN
	eP = eL
	jB = eM
	bc = bB
	jC = je
	jD = jf
	jE = jg
	jF = jh
	jG = ji
	eQ = jj
	jH = jk
	jI = jl
	jJ = jm
	jK = jn
	jL = jo
	jM = jp
	jN = jq
	jO = jr
	jP = js
	jQ = jt
	jR = ju
	jS = jv
	jT = jw
	jU = jx
	jV = jy
	jW = jz
v:
	A7 = m.G1
	if A7 == 0 {
		goto cA
	}
	oE = jB
cB:
	Bd = m.G1
	if base.B2i32(Bd == 0)|base.B2i32(jF == 22) != 0 {
		goto cC
	}
cD:
	BH = m.G1
	if BH == 0 {
		goto cE
	}
	m.StepsLeft = b
	return
W:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 100
	oO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(n)))
	oQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	oV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oW = *(*int32)(unsafe.Add(a, uint32(n)+32))
	oX = *(*int32)(unsafe.Add(a, uint32(n)+36))
	oY = *(*int32)(unsafe.Add(a, uint32(n)+40))
	oZ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	o0 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	o1 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	o3 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	o4 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o5 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	o6 = *(*int32)(unsafe.Add(a, uint32(n)+72))
	o7 = *(*int32)(unsafe.Add(a, uint32(n)+76))
	o8 = *(*int32)(unsafe.Add(a, uint32(n)+80))
	o9 = *(*int32)(unsafe.Add(a, uint32(n)+84))
	pa = *(*int32)(unsafe.Add(a, uint32(n)+88))
	pb = *(*int32)(unsafe.Add(a, uint32(n)+92))
	pc = *(*int32)(unsafe.Add(a, uint32(n)+96))
	pd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = oP
	eT = pd
	eU = oQ
	jY = oR
	eV = oS
	jZ = oT
	eW = oU
	eX = oV
	eY = oW
	eZ = oX
	e0 = oY
	e1 = oZ
	e2 = o0
	e3 = o1
	e4 = o2
	j0 = o3
	e5 = o4
	e6 = o5
	e7 = o6
	e8 = o7
	e9 = o8
	fa = o9
	ac = pa
	ad = pb
	ae = pc
	goto X
g:
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = R
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 4
	BN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+96)) = Q
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + 100
	m.StepsLeft = b
	return
Y:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	o = pk
	goto Z
aa:
	pm = m.G0
	aA = pm - 272
	m.G0 = aA
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+236)) = eS
	*(*int64)(unsafe.Add(a, uint32(aA)+260)) = eS
	*(*int64)(unsafe.Add(a, uint32(aA)+252)) = eS
	*(*int64)(unsafe.Add(a, uint32(aA)+244)) = eS
	*(*int32)(unsafe.Add(a, uint32(aA)+232)) = S
	*(*uint8)(unsafe.Add(a, uint32(aA)+236)) = uint8(eT)
	j1 = S + 524
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	fb = j2
	c = aA
	co = base.B2i32(j2 == 0)
	Z = j1
	goto ab
ac:
	if co != 0 {
		gn = fb
		gp = eU
		bM = eV
		gq = co
		bN = eW
		bO = eX
		bP = eY
		bQ = eZ
		bR = e0
		bS = e1
		bT = e2
		bU = e3
		bV = e4
		bW = e5
		bX = e6
		bY = e7
		bZ = e8
		b0 = e9
		b1 = fa
		goto u
	}
	po = *(*int32)(unsafe.Add(a, _consts[23]))
	j3 = 0
	U = po
	goto ad
af:
	j5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	pq = base.B2i32(uint32(j5) <= uint32(V))
	if uint32(j5) <= uint32(V) {
		gn = bd
		gp = pq
		bM = fc
		gq = V
		bN = fd
		bO = cp
		bP = cq
		bQ = cr
		bR = cs
		bS = U
		bT = ct
		bU = cu
		bV = cv
		bW = cw
		bX = fe
		bY = ff
		bZ = cx
		b0 = cy
		b1 = cz
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(V<<2+bd+8)))
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(fg+18))))
	j6 = fg + 16
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(j6))))
	j8 = pr * j7
	cA = fg
	cB = base.B2i32(j8 == 0)
	fh = j6
	af = j7
	aa = j8
	goto ag
ah:
	if cB != 0 {
		dj = bd
		f9 = cA
		ga = cB
		gb = fh
		gc = cp
		gd = cq
		ge = cr
		gf = cs
		gg = ct
		gh = cu
		gi = cv
		gj = cw
		gk = cx
		gl = cy
		gm = cz
		goto bB
	}
	j9 = cA + 4
	pt = *(*int32)(unsafe.Add(a, uint32(j9)))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ka = j9
	ag = fi + 556
	kb = 0
	X = fi
	ak = pt
	al = fi + 1400
	goto ai
ak:
	cC = ah + ak
	km = cC & -65536
	cD = *(*int32)(unsafe.Add(a, uint32(km)))
	BR = *(*int64)(unsafe.Add(a, uint32(cD+8)))
	pv = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	kn = base.I32_wrap_i64(int64(uint64(BR*base.I64_extend_i32_u(cC-pv)) >> 48))
	fj = int32(1) << (uint(kn) % 32)
	fk = int32(uint32(kn)>>5)<<2 + cD
	pw = *(*int32)(unsafe.Add(a, uint32(fk+1596)))
	px = *(*int32)(unsafe.Add(a, uint32(fk+1340)))
	ko = *(*int32)(unsafe.Add(a, uint32(cC)))
	kp = ko & 31
	d = cC
	bC = cD
	bD = kp
	aB = ko
	aw = fj
	fl = base.B2i32(30 < uint32(kp))
	ab = km
	T = fj & px
	W = fj & pw
	ai = fk
	goto al
am:
	if fl == 0 {
		goto cF
	}
cG:
	pz = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if pz == 0 {
		goto w
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bC+36)))
	if X == pA {
		goto w
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	pB = base.B2i32(kr&128 == 0)
	if kr&128 == 0 {
		cF = pB
		goto k
	}
w:
	ks = *(*int32)(unsafe.Add(a, uint32(X+1340)))
	cE = base.B2i32(ks == 0)
	if ks == 0 {
		cF = cE
		goto k
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(bC+28))))
	if pC&1 == 0 {
		cF = cE
		goto k
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ai+316)))
	pD = base.B2i32(aw&kt == 0)
	if aw&kt == 0 {
		c2 = pD
		bi = bD
		bj = aB
		at = aw
		au = cE
		goto s
	}
	cF = cE
k:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	pE = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = pE + 1
	ku = 0
	fm = base.B2i32(T != ku)
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(fm)
	cG = fm
	cH = base.B2i32(aB&256 == ku) ^ fm
	aq = cF
	goto an
cF:
	kq = int32(1) << (uint(bD) % 32) & 1610612737
	if kq != 0 {
		c2 = bC
		bi = bD
		bj = aB
		at = aw
		au = kq
		goto s
	}
	goto cG
ao:
	if cH != 0 {
		kJ = cG
		ft = cH
		goto au
	}
	if d == 0 {
		goto x
	}
	if d&3 != 0 {
		goto x
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d)))
	kv = pG & 31
cH:
	switch kv {
	case 0:
		ky = 25320830
		goto y
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	default:
	case 17:
		goto cX
	case 18:
		goto cY
	case 19:
		goto cZ
	case 20:
		goto c0
	case 21:
		goto c1
	case 22:
		goto c2
	case 26:
		goto c3
	case 28:
		goto c4
	case 29:
		goto c5
	case 30:
		goto c6
	}
	f = 25227328
a:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = cG
	cI = c + 176
	fo = f
	goto ap
y:
	f = ky
	goto a
c7:
	pI = *(*int32)(unsafe.Add(a, uint32(fn<<2)+uint32(_consts[25])))
	ky = pI
	goto y
x:
	fn = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fn) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fn)%32))&1) != 0 {
		goto c7
	}
	kv = d&1 | 20
	goto cH
cT:
	if d == 0 {
		goto c8
	}
	pH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kw = *(*int32)(unsafe.Add(a, uint32(pH&-2)))
	if kw != 0 {
		goto c9
	}
	kx = 25328799
da:
	f = kx
	goto a
c5:
	f = 25321676
	goto a
c6:
	f = 25327330
	goto a
c4:
	f = 25309185
	goto a
c3:
	f = 25313673
	goto a
c2:
	f = 25319544
	goto a
c1:
	f = 25316187
	goto a
c0:
	f = 25316417
	goto a
cZ:
	f = 25320434
	goto a
cY:
	f = 25320065
	goto a
cX:
	f = 25316794
	goto a
cW:
	f = 25317520
	goto a
cV:
	f = 25305172
	goto a
cU:
	f = 25318299
	goto a
cS:
	f = 25321384
	goto a
cR:
	f = 25316196
	goto a
cQ:
	f = 25308148
	goto a
cP:
	f = 25318267
	goto a
cO:
	f = 25304882
	goto a
cN:
	f = 25313356
	goto a
cM:
	f = 25318679
	goto a
cL:
	f = 25308288
	goto a
cK:
	f = 25321307
	goto a
cJ:
	f = 25309129
	goto a
cI:
	f = 25308272
	goto a
c8:
	f = 25328799
	goto a
c9:
	kx = kw
	goto da
aq:
	kA = 0
	pK = m.G1
	if pK == 2 {
		goto db
	}
	fp = U
	fq = 25391188
	bE = cI
	kB = kA
dc:
	pT = m.G1
	if pT == 2 {
		goto dd
	}
	kC = kA
de:
	p0 = m.G1
	if p0 == 0 {
		goto df
	}
	fs = kB
dg:
	p2 = m.G1
	kD = 0
	if base.B2i32(p2 == kD)|base.B2i32(kC == kD) != 0 {
		goto dh
	}
	kE = bE
di:
	p5 = m.G1
	if p5 == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qf = m.G1
	if qf == 1 {
		r = S
		s = d
		t = cI
		u = c
		v = fo
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 0
		goto g
	}
	kG = kF
	goto ar
db:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 16
	pO = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	pQ = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	pS = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	fp = pP
	fq = pQ
	bE = pR
	kB = pS
	goto dc
dk:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = 0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 4
	qb = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fp
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fs
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 16
	kF = 0
	goto z
dd:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 4
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	kC = pZ
	goto de
df:
	p1 = m.G0
	fr = p1 - 16
	m.G0 = fr
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = bE
	fs = fr
	goto dg
dh:
	m.StepsLeft = b - 1
	p3 = Fn12472(m, fp, fq, bE)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		goto dk
	}
	kE = p3
	goto di
dj:
	m.G0 = fs + 16
	kF = kE
	goto z
as:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kH = qh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kH
	kI = kH
	goto at
av:
	cL = kJ
	goto aw
ax:
	if cL != 0 {
		fz = cL
		goto p
	}
	qk = base.B2i32(T == 0)
	if T == 0 {
		fz = qk
		goto p
	}
	if d == 0 {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	ql = *(*int32)(unsafe.Add(a, uint32(d)))
	kK = ql & 31
dl:
	switch kK {
	case 0:
		kN = 25320830
		goto B
	case 1:
		goto dm
	case 2:
		goto dn
	case 3:
		goto do
	case 4:
		goto dp
	case 5:
		goto dq
	case 6:
		goto dr
	case 7:
		goto ds
	case 8:
		goto dt
	case 9:
		goto du
	case 10:
		goto dv
	case 11:
		goto dw
	case 12:
		goto dx
	case 13:
		goto dy
	case 14:
		goto dz
	case 15:
		goto dA
	default:
	case 17:
		goto dB
	case 18:
		goto dC
	case 19:
		goto dD
	case 20:
		goto dE
	case 21:
		goto dF
	case 22:
		goto dG
	case 26:
		goto dH
	case 28:
		goto dI
	case 29:
		goto dJ
	case 30:
		goto dK
	}
	g = 25227328
b:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	cM = c + 160
	goto ay
B:
	g = kN
	goto b
dL:
	qn = *(*int32)(unsafe.Add(a, uint32(fu<<2)+uint32(_consts[25])))
	kN = qn
	goto B
A:
	fu = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fu) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fu)%32))&1) != 0 {
		goto dL
	}
	kK = d&1 | 20
	goto dl
dx:
	if d == 0 {
		goto dM
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	kL = *(*int32)(unsafe.Add(a, uint32(qm&-2)))
	if kL != 0 {
		goto dN
	}
	kM = 25328799
dO:
	g = kM
	goto b
dJ:
	g = 25321676
	goto b
dK:
	g = 25327330
	goto b
dI:
	g = 25309185
	goto b
dH:
	g = 25313673
	goto b
dG:
	g = 25319544
	goto b
dF:
	g = 25316187
	goto b
dE:
	g = 25316417
	goto b
dD:
	g = 25320434
	goto b
dC:
	g = 25320065
	goto b
dB:
	g = 25316794
	goto b
dA:
	g = 25317520
	goto b
dz:
	g = 25305172
	goto b
dy:
	g = 25318299
	goto b
dw:
	g = 25321384
	goto b
dv:
	g = 25316196
	goto b
du:
	g = 25308148
	goto b
dt:
	g = 25318267
	goto b
ds:
	g = 25304882
	goto b
dr:
	g = 25313356
	goto b
dq:
	g = 25318679
	goto b
dp:
	g = 25308288
	goto b
do:
	g = 25321307
	goto b
dn:
	g = 25309129
	goto b
dm:
	g = 25308272
	goto b
dM:
	g = 25328799
	goto b
dN:
	kM = kL
	goto dO
az:
	kO = 0
	qp = m.G1
	if qp == 2 {
		goto dP
	}
	fv = U
	fw = 25391924
	bF = cM
	kP = kO
dQ:
	qy = m.G1
	if qy == 2 {
		goto dR
	}
	kQ = kO
dS:
	qF = m.G1
	if qF == 0 {
		goto dT
	}
	fy = kP
dU:
	qH = m.G1
	kR = 0
	if base.B2i32(qH == kR)|base.B2i32(kQ == kR) != 0 {
		goto dV
	}
	kS = bF
dW:
	qK = m.G1
	if qK == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kU = 1
	qU = m.G1
	if qU == kU {
		r = S
		s = d
		t = cM
		u = c
		v = ft
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = kU
		goto g
	}
	kV = kT
	goto aA
dP:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 16
	qt = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(qt)))
	qu = *(*int32)(unsafe.Add(a, uint32(cN)))
	qv = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	fv = qu
	fw = qv
	bF = qw
	kP = qx
	goto dQ
dY:
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = 0
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 4
	qQ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = fv
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = fy
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 16
	kT = 0
	goto C
dR:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	kQ = qE
	goto dS
dT:
	qG = m.G0
	fx = qG - 16
	m.G0 = fx
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = bF
	fy = fx
	goto dU
dV:
	m.StepsLeft = b - 1
	qI = Fn12472(m, fv, fw, bF)
	a = m.M
	b = m.StepsLeft
	qJ = m.G1
	if qJ == 1 {
		goto dY
	}
	kS = qI
	goto dW
dX:
	m.G0 = fy + 16
	kT = kS
	goto C
aB:
	qW = *(*int32)(unsafe.Add(a, uint32(c)+240))
	kW = qW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kW
	kX = kW
	goto aC
aD:
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	fA = kY
	cP = base.B2i32(kY&31 == 30)
	goto aE
aF:
	if cP != 0 {
		fB = fA
		goto aL
	}
	cQ = c + 232
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5837(m, d, 2914, cQ, 0)
	a = m.M
	b = m.StepsLeft
	q0 = m.G1
	if q0 == 1 {
		r = S
		s = d
		t = cQ
		u = c
		v = cP
		w = V
		x = aB
		y = ag
		z = ah
		A = aw
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 2
		goto g
	}
	goto aI
aJ:
	q2 = *(*int32)(unsafe.Add(a, uint32(d)))
	kZ = q2
	goto aK
aM:
	k0 = fB & 32
	if k0 != 0 {
		goto dZ
	}
d0:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	BS = *(*int64)(unsafe.Add(a, uint32(fC+8)))
	q5 = *(*int32)(unsafe.Add(a, uint32(fC+4)))
	k1 = base.I32_wrap_i64(int64(uint64(BS*base.I64_extend_i32_u(d-q5)) >> 48))
	fD = int32(1) << (uint(k1) % 32)
	k2 = int32(uint32(k1)>>5)<<2 + fC
	q6 = *(*int32)(unsafe.Add(a, uint32(k2+60)))
	if fD&q6 == 0 {
		goto D
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(k2+572)))
	if fD&q7 == 0 {
		goto D
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = q8 + 1
D:
	k3 = X + 16
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(k3))))
	be = q9 & 3
	cR = base.B2i32(k0 == 0)
	bf = k3
	ax = fD
	goto aN
dZ:
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = q4 + 1
	goto d0
aO:
	if cR != 0 {
		cT = be
		bG = cR
		goto q
	}
	k4 = base.B2i32(be == 1)
	if be == 1 {
		cT = be
		bG = k4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	cS = c + 232
	fE = k4
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5837(m, d, 2915, cS, 0)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		r = S
		s = d
		t = cS
		u = c
		v = fE
		w = V
		x = bf
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 3
		goto g
	}
	goto aR
aS:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	k5 = re & 3
	goto aT
aU:
	cU = cT
	goto aV
aW:
	if cU != 0 {
		fO = cU
		goto r
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	k7 = base.B2i32(k6&1 == 0)
	if k6&1 == 0 {
		fO = k7
		goto r
	}
	fF = k7
	goto aX
aY:
	cV = 0
	ri = m.G1
	if ri == 2 {
		goto d1
	}
	bg = d
	k8 = cV
	k9 = cV
	la = cV
d2:
	rr = m.G1
	if rr == 2 {
		goto d3
	}
	fG = cV
d4:
	ry = m.G1
	if ry == 0 {
		goto d5
	}
	an = k8
	fH = la
d6:
	rA = m.G1
	if rA == 0 {
		goto d7
	}
	fM = k9
	fN = fH
d8:
	rG = m.G1
	le = 0
	if base.B2i32(rG == le)|base.B2i32(fG == le) != 0 {
		goto d9
	}
ea:
	rI = m.G1
	if rI == 0 {
		goto eb
	}
ec:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(fG == 1) != 0 {
		goto ed
	}
ee:
	rM = m.G1
	if rM == 0 {
		goto ef
	}
l:
	rN = m.G1
	if rN == 0 {
		goto eg
	}
E:
	rX = m.G1
	if rX == 1 {
		r = S
		s = d
		t = fF
		u = c
		v = bG
		w = V
		x = bf
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 4
		goto g
	}
	goto aZ
d1:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 16
	rm = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(rm)))
	rn = *(*int32)(unsafe.Add(a, uint32(cW)))
	ro = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bg = rn
	k8 = ro
	k9 = rq
	la = rp
	goto d2
F:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = lg
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bg
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = fM
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 16
	goto E
d3:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	fG = rx
	goto d4
d5:
	rz = m.G0
	cX = rz - 32
	m.G0 = cX
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(cX)+24)) = lb
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = bg
	an = cX
	fH = base.B2i32(bg == lb)
	goto d6
d7:
	if fH != 0 {
		goto l
	}
	if bg&3 != 0 {
		goto l
	}
	lc = *(*int32)(unsafe.Add(a, _consts[26]))
	if lc != 0 {
		cY = lc
		goto m
	}
	m.StepsLeft = b - 1
	fI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = fI
	fJ = 0
	if fI == fJ {
		cY = fJ
		goto m
	}
	ld = *(*int32)(unsafe.Add(a, uint32(fI+28)))
	if ld == 0 {
		cY = fJ
		goto m
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ld+12)))
	cY = rB
m:
	fK = cY + 156
	rC = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+17)) = uint16(fL)
	*(*uint8)(unsafe.Add(a, uint32(an)+19)) = uint8(fL)
	rD = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(rD)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 2871
	*(*int32)(unsafe.Add(a, uint32(fK))) = an + 8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 20
	rE = *(*int32)(unsafe.Add(a, _consts[26]))
	if rE == fL {
		goto eh
	}
ei:
	fM = rC
	fN = fK
	goto d8
eh:
	m.StepsLeft = b - 1
	rF = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = rF
	goto ei
d9:
	m.StepsLeft = b - 1
	Fn5840(m, bg)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		lg = 0
		goto F
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM
	rJ = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if rJ <= 0 {
		goto l
	}
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn5129(m, 25273163, 0)
	a = m.M
	b = m.StepsLeft
	lf = 1
	rL = m.G1
	if rL == lf {
		lg = lf
		goto F
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.G0 = an + 32
	goto E
a0:
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	rZ = base.B2i32(lh != 1)
	if lh != 1 {
		a5 = d
		aD = rZ
		aE = bG
		aF = bf
		aG = ax
		aH = aq
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ab)))
	BT = *(*int64)(unsafe.Add(a, uint32(fP+8)))
	r0 = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	li = base.I32_wrap_i64(int64(uint64(BT*base.I64_extend_i32_u(d-r0)) >> 48))
	bh = int32(1) << (uint(li) % 32)
	fQ = int32(uint32(li)>>5)<<2 + fP
	lj = *(*int32)(unsafe.Add(a, uint32(fQ+316)))
	fR = base.B2i32(bh&lj == 0)
	if bh&lj == 0 {
		a5 = d
		aD = fQ
		aE = fR
		aF = bh
		aG = ax
		aH = aq
		goto h
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(fQ+828)))
	lk = bh & r1
	if lk != 0 {
		a5 = d
		aD = lk
		aE = fR
		aF = bh
		aG = ax
		aH = aq
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	bH = c + 232
	c0 = fR
	c1 = bh
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5837(m, d, 2916, bH, 0)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		r = S
		s = d
		t = bH
		u = c
		v = c0
		w = V
		x = c1
		y = ag
		z = ah
		A = ax
		B = aq
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 5
		goto g
	}
	goto a3
a4:
	if bi != 0 {
		fW = c2
		aC = bj
		goto t
	}
	r6 = base.B2i32(T|W == 0)
	if T|W == 0 {
		fW = r6
		aC = bj
		goto t
	}
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = base.B2i32(W != ll)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = base.B2i32(T != ll)
	c3 = c + 224
	goto a5
a6:
	lm = 0
	r8 = m.G1
	if r8 == 2 {
		goto ej
	}
	fS = U
	fT = 25390685
	bI = c3
	ln = lm
ek:
	sh = m.G1
	if sh == 2 {
		goto el
	}
	lo = lm
em:
	so = m.G1
	if so == 0 {
		goto en
	}
	fV = ln
eo:
	sq = m.G1
	lp = 0
	if base.B2i32(sq == lp)|base.B2i32(lo == lp) != 0 {
		goto ep
	}
	lq = bI
eq:
	st = m.G1
	if st == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	sD = m.G1
	if sD == 1 {
		r = S
		s = d
		t = c3
		u = c
		v = bi
		w = V
		x = bj
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 6
		goto g
	}
	ls = lr
	goto a7
ej:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 16
	sc = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(sc)))
	sd = *(*int32)(unsafe.Add(a, uint32(c4)))
	se = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	fS = sd
	fT = se
	bI = sf
	ln = sg
	goto ek
es:
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = 0
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 4
	sz = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fS
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = fV
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC + 16
	lr = 0
	goto G
el:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	lo = sn
	goto em
en:
	sp = m.G0
	fU = sp - 16
	m.G0 = fU
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = bI
	fV = fU
	goto eo
ep:
	m.StepsLeft = b - 1
	sr = Fn12472(m, fS, fT, bI)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		goto es
	}
	lq = sr
	goto eq
er:
	m.G0 = fV + 16
	lr = lq
	goto G
a8:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lt = sF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lt
	sG = *(*int32)(unsafe.Add(a, uint32(d)))
	lu = lt
	lv = sG
	goto a9
ba:
	sI = base.B2i32(aC&31 != 29)
	if aC&31 != 29 {
		a5 = d
		aD = sI
		aE = bi
		aF = aC
		aG = at
		aH = au
		goto h
	}
	lw = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = sJ + 1
	c6 = base.B2i32(aC&-131 == 29)
	a4 = base.B2i32(d&3 == lw) & base.B2i32(d != lw)
	goto bb
bc:
	if c6 != 0 {
		lK = c6
		goto bi
	}
	if d == 0 {
		goto H
	}
	if d&3 != 0 {
		goto H
	}
	sL = *(*int32)(unsafe.Add(a, uint32(d)))
	lx = sL & 31
et:
	switch lx {
	case 0:
		lA = 25320830
		goto I
	case 1:
		goto eu
	case 2:
		goto ev
	case 3:
		goto ew
	case 4:
		goto ex
	case 5:
		goto ey
	case 6:
		goto ez
	case 7:
		goto eA
	case 8:
		goto eB
	case 9:
		goto eC
	case 10:
		goto eD
	case 11:
		goto eE
	case 12:
		goto eF
	case 13:
		goto eG
	case 14:
		goto eH
	case 15:
		goto eI
	default:
	case 17:
		goto eJ
	case 18:
		goto eK
	case 19:
		goto eL
	case 20:
		goto eM
	case 21:
		goto eN
	case 22:
		goto eO
	case 26:
		goto eP
	case 28:
		goto eQ
	case 29:
		goto eR
	case 30:
		goto eS
	}
	h = 25227328
c:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = h
	c7 = c + 208
	goto bd
I:
	h = lA
	goto c
eT:
	sN = *(*int32)(unsafe.Add(a, uint32(fX<<2)+uint32(_consts[25])))
	lA = sN
	goto I
H:
	fX = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(fX) <= 5)&(int32(base.Ui32(int32(43))>>(uint(fX)%32))&1) != 0 {
		goto eT
	}
	lx = d&1 | 20
	goto et
eF:
	if d == 0 {
		goto eU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ly = *(*int32)(unsafe.Add(a, uint32(sM&-2)))
	if ly != 0 {
		goto eV
	}
	lz = 25328799
eW:
	h = lz
	goto c
eR:
	h = 25321676
	goto c
eS:
	h = 25327330
	goto c
eQ:
	h = 25309185
	goto c
eP:
	h = 25313673
	goto c
eO:
	h = 25319544
	goto c
eN:
	h = 25316187
	goto c
eM:
	h = 25316417
	goto c
eL:
	h = 25320434
	goto c
eK:
	h = 25320065
	goto c
eJ:
	h = 25316794
	goto c
eI:
	h = 25317520
	goto c
eH:
	h = 25305172
	goto c
eG:
	h = 25318299
	goto c
eE:
	h = 25321384
	goto c
eD:
	h = 25316196
	goto c
eC:
	h = 25308148
	goto c
eB:
	h = 25318267
	goto c
eA:
	h = 25304882
	goto c
ez:
	h = 25313356
	goto c
ey:
	h = 25318679
	goto c
ex:
	h = 25308288
	goto c
ew:
	h = 25321307
	goto c
ev:
	h = 25309129
	goto c
eu:
	h = 25308272
	goto c
eU:
	h = 25328799
	goto c
eV:
	lz = ly
	goto eW
be:
	lB = 0
	sP = m.G1
	if sP == 2 {
		goto eX
	}
	fY = U
	fZ = 25391444
	bJ = c7
	lC = lB
eY:
	sY = m.G1
	if sY == 2 {
		goto eZ
	}
	lD = lB
e0:
	s5 = m.G1
	if s5 == 0 {
		goto e1
	}
	f1 = lC
e2:
	s7 = m.G1
	lE = 0
	if base.B2i32(s7 == lE)|base.B2i32(lD == lE) != 0 {
		goto e3
	}
	lF = bJ
e4:
	ta = m.G1
	if ta == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tk = m.G1
	if tk == 1 {
		r = S
		s = d
		t = c7
		u = c
		v = a4
		w = V
		x = aC
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 7
		goto g
	}
	lH = lG
	goto bf
eX:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 16
	sT = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(c8)))
	sV = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	fY = sU
	fZ = sV
	bJ = sW
	lC = sX
	goto eY
e6:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = 0
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 4
	tg = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fY
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = f1
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 16
	lG = 0
	goto J
eZ:
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 - 4
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	lD = s4
	goto e0
e1:
	s6 = m.G0
	f0 = s6 - 16
	m.G0 = f0
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = bJ
	f1 = f0
	goto e2
e3:
	m.StepsLeft = b - 1
	s8 = Fn12472(m, fY, fZ, bJ)
	a = m.M
	b = m.StepsLeft
	s9 = m.G1
	if s9 == 1 {
		goto e6
	}
	lF = s8
	goto e4
e5:
	m.G0 = f1 + 16
	lG = lF
	goto J
bg:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lI = tm + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lI
	lJ = lI
	goto bh
bj:
	to = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a4 != 0 {
		goto e7
	}
	lL = 0
e8:
	da = lL
	db = to
	goto bk
e7:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lL = int32(uint32(tp) >> 7)
	goto e8
bl:
	m.StepsLeft = b - 1
	tr = Fn9464(m, db, d, 0)
	a = m.M
	b = m.StepsLeft
	ts = m.G1
	if ts == 1 {
		r = S
		s = d
		t = da
		u = c
		v = a4
		w = V
		x = db
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 8
		goto g
	}
	f2 = tr
	goto bm
bn:
	f3 = base.B2i32(f2 == 0)
	lM = f3 ^ da
	if lM != 0 {
		a5 = d
		aD = lM
		aE = a4
		aF = f3
		aG = at
		aH = au
		goto h
	}
	if a4 != 0 {
		goto e9
	}
fa:
	lN = 25185028
fb:
	tv = *(*int32)(unsafe.Add(a, uint32(ag)))
	bK = lN
	dc = tv
	dd = f3
	goto bo
e9:
	tu = *(*int32)(unsafe.Add(a, uint32(d)))
	if tu&128 != 0 {
		lN = 25185429
		goto fb
	}
	goto fa
bp:
	m.StepsLeft = b - 1
	tx = Fn9464(m, dc, d, 0)
	a = m.M
	b = m.StepsLeft
	ty = m.G1
	if ty == 1 {
		r = S
		s = d
		t = bK
		u = c
		v = dc
		w = V
		x = dd
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 9
		goto g
	}
	de = tx
	goto bq
br:
	if d == 0 {
		goto K
	}
	if d&3 != 0 {
		goto K
	}
	tA = *(*int32)(unsafe.Add(a, uint32(d)))
	lO = tA & 31
fc:
	switch lO {
	case 0:
		lR = 25320830
		goto L
	case 1:
		goto fd
	case 2:
		goto fe
	case 3:
		goto ff
	case 4:
		goto fg
	case 5:
		goto fh
	case 6:
		goto fi
	case 7:
		goto fj
	case 8:
		goto fk
	case 9:
		goto fl
	case 10:
		goto fm
	case 11:
		goto fn
	case 12:
		goto fo
	case 13:
		goto fp
	case 14:
		goto fq
	case 15:
		goto fr
	default:
	case 17:
		goto fs
	case 18:
		goto ft
	case 19:
		goto fu
	case 20:
		goto fv
	case 21:
		goto fw
	case 22:
		goto fx
	case 26:
		goto fy
	case 28:
		goto fz
	case 29:
		goto fA
	case 30:
		goto fB
	}
	i = 25227328
d:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = i
	if de != 0 {
		goto fC
	}
	lS = 25235293
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = lS
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bK
	df = c + 192
	goto bs
L:
	i = lR
	goto d
fE:
	tC = *(*int32)(unsafe.Add(a, uint32(f4<<2)+uint32(_consts[25])))
	lR = tC
	goto L
K:
	f4 = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(f4) <= 5)&(int32(base.Ui32(int32(43))>>(uint(f4)%32))&1) != 0 {
		goto fE
	}
	lO = d&1 | 20
	goto fc
fo:
	if d == 0 {
		goto fF
	}
	tB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	lP = *(*int32)(unsafe.Add(a, uint32(tB&-2)))
	if lP != 0 {
		goto fG
	}
	lQ = 25328799
fH:
	i = lQ
	goto d
fA:
	i = 25321676
	goto d
fB:
	i = 25327330
	goto d
fz:
	i = 25309185
	goto d
fy:
	i = 25313673
	goto d
fx:
	i = 25319544
	goto d
fw:
	i = 25316187
	goto d
fv:
	i = 25316417
	goto d
fu:
	i = 25320434
	goto d
ft:
	i = 25320065
	goto d
fs:
	i = 25316794
	goto d
fr:
	i = 25317520
	goto d
fq:
	i = 25305172
	goto d
fp:
	i = 25318299
	goto d
fn:
	i = 25321384
	goto d
fm:
	i = 25316196
	goto d
fl:
	i = 25308148
	goto d
fk:
	i = 25318267
	goto d
fj:
	i = 25304882
	goto d
fi:
	i = 25313356
	goto d
fh:
	i = 25318679
	goto d
fg:
	i = 25308288
	goto d
ff:
	i = 25321307
	goto d
fe:
	i = 25309129
	goto d
fd:
	i = 25308272
	goto d
fF:
	i = 25328799
	goto d
fG:
	lQ = lP
	goto fH
fC:
	lS = 25235297
	goto fD
bt:
	lT = 0
	tE = m.G1
	if tE == 2 {
		goto fI
	}
	f5 = U
	f6 = 25391850
	bL = df
	lU = lT
fJ:
	tN = m.G1
	if tN == 2 {
		goto fK
	}
	lV = lT
fL:
	tU = m.G1
	if tU == 0 {
		goto fM
	}
	f8 = lU
fN:
	tW = m.G1
	lW = 0
	if base.B2i32(tW == lW)|base.B2i32(lV == lW) != 0 {
		goto fO
	}
	lX = bL
fP:
	tZ = m.G1
	if tZ == 0 {
		goto fQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	t9 = m.G1
	if t9 == 1 {
		r = S
		s = df
		t = bK
		u = c
		v = de
		w = V
		x = dd
		y = ag
		z = ah
		A = at
		B = au
		C = U
		D = X
		E = ab
		F = T
		G = Z
		H = W
		I = af
		J = aa
		K = ak
		L = ai
		N = al
		O = ac
		P = ad
		Q = ae
		R = 10
		goto g
	}
	lZ = lY
	goto bu
fI:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 16
	tI = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(tI)))
	tJ = *(*int32)(unsafe.Add(a, uint32(dg)))
	tK = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	tL = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	tM = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	f5 = tJ
	f6 = tK
	bL = tL
	lU = tM
	goto fJ
fR:
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = 0
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 4
	t5 = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = f5
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = f6
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = f8
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 16
	lY = 0
	goto M
fK:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	lV = tT
	goto fL
fM:
	tV = m.G0
	f7 = tV - 16
	m.G0 = f7
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = bL
	f8 = f7
	goto fN
fO:
	m.StepsLeft = b - 1
	tX = Fn12472(m, f5, f6, bL)
	a = m.M
	b = m.StepsLeft
	tY = m.G1
	if tY == 1 {
		goto fR
	}
	lX = tX
	goto fP
fQ:
	m.G0 = f8 + 16
	lY = lX
	goto M
bv:
	ub = *(*int32)(unsafe.Add(a, uint32(c)+240))
	l2 = ub + 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l2
	l3 = l2
	goto bw
bx:
	di = ah + af
	l4 = base.B2i32(aa != di)
	if aa != di {
		kc = l4
		kd = aD
		ke = aE
		kf = aF
		ah = di
		kg = aG
		kh = aH
		ki = ab
		kj = T
		kk = W
		kl = ai
		goto aj
	}
	l5 = l4
	l6 = di
	goto by
bz:
	ue = *(*int32)(unsafe.Add(a, uint32(Z)))
	l7 = ue
	goto bA
bC:
	l8 = V + 1
	if dj != 0 {
		bd = dj
		j4 = f9
		fc = ga
		V = l8
		fd = gb
		cp = gc
		cq = gd
		cr = ge
		cs = gf
		ct = gg
		cu = gh
		cv = gi
		cw = gj
		fe = af
		ff = aa
		cx = gk
		cy = gl
		cz = gm
		goto ae
	}
	l9 = l8
	goto bD
bE:
	uh = *(*int32)(unsafe.Add(a, _consts[27]))
	ui = *(*int32)(unsafe.Add(a, _consts[26]))
	a6 = ui
	aI = uh
	goto bF
bG:
	if a6 == 0 {
		goto fS
	}
fT:
	ul = *(*int32)(unsafe.Add(a, uint32(aI+584)))
	if ul != 0 {
		dk = aI
		goto n
	}
	um = *(*int32)(unsafe.Add(a, _consts[28]))
	if um != 0 {
		dk = aI
		goto n
	}
	un = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if un&1 != 0 {
		dk = aI
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	uo = base.B2i32(bk == 0)
	if bk == 0 {
		b5 = a6
		bm = bk
		bn = uo
		goto i
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bk+332)))
	up = base.B2i32(ma == 0)
	if ma == 0 {
		b5 = a6
		bm = bk
		bn = up
		goto i
	}
	dk = bk
n:
	if a6 != 0 {
		bl = a6
		dm = dk
		goto fU
	}
fV:
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = b2
	dl = 0
	uq = base.B2i32(b2 == dl)
	if b2 == dl {
		b4 = dl
		dn = b2
		do = uq
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	ur = base.B2i32(b3 == 0)
	if b3 == 0 {
		b4 = dl
		dn = b3
		do = ur
		goto j
	}
	us = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	bl = us
	dm = b3
fU:
	ut = base.B2i32(bl == 0)
	if bl == 0 {
		b4 = bl
		dn = dm
		do = ut
		goto j
	}
	gr = *(*int32)(unsafe.Add(a, _consts[31]))
	if gr != 0 {
		b4 = bl
		dn = dm
		do = gr
		goto j
	}
	uu = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	dp = dm
	dq = gr
	gs = uu
fW:
	uC = base.B2i32(gs != S)
	if gs != S {
		b5 = uC
		bm = dp
		bn = dq
		goto i
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	me = uD & 128
	if me != 0 {
		b5 = me
		bm = dp
		bn = dq
		goto i
	}
	dr = c + 232
	gt = dp
	gu = dq
	goto bH
j:
	uv = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if uv == 1 {
		goto fX
	}
fY:
	if b4 == 0 {
		goto fZ
	}
	mc = b4 + 328
f0:
	uB = *(*int32)(unsafe.Add(a, uint32(mc)))
	md = uB
f1:
	dp = dn
	dq = do
	gs = md
	goto fW
fS:
	uk = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	if uk != 1 {
		goto fV
	}
	goto fT
fX:
	uw = *(*int32)(unsafe.Add(a, _consts[27]))
	mb = uw + 616
	ux = *(*int32)(unsafe.Add(a, uint32(mb)))
	if ux != 0 {
		mc = mb
		goto f0
	}
	goto fY
fZ:
	uy = *(*int32)(unsafe.Add(a, _consts[27]))
	uz = *(*int32)(unsafe.Add(a, uint32(uy+32)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz+328)))
	md = uA
	goto f1
bI:
	m.StepsLeft = b - 1
	Fn5846(m, 2917, dr)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		r = S
		s = dr
		t = gt
		u = c
		v = bM
		w = gu
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		D = bT
		E = bU
		F = bV
		G = Z
		H = bW
		I = bX
		J = bY
		K = bZ
		L = b0
		N = b1
		O = ac
		P = ad
		Q = ae
		R = 11
		goto g
	}
	goto bJ
bK:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ds = uH
	goto bL
bM:
	if ds != 0 {
		hB = S
		hC = ds
		hD = bm
		hE = bM
		hF = bn
		hG = bN
		hH = bO
		hI = bP
		hJ = bQ
		hK = bR
		hL = bS
		hM = bT
		hN = bU
		hO = bV
		hP = Z
		hQ = bW
		hR = bX
		hS = bY
		hT = bZ
		hU = b0
		hV = b1
		hW = ac
		hX = ad
		hY = ae
		goto bY
	}
	uJ = *(*int32)(unsafe.Add(a, _consts[23]))
	mf = 0
	am = uJ
	ao = S + 1400
	goto bN
bP:
	gM = ay*88 + dt + 80
	mj = *(*int32)(unsafe.Add(a, uint32(gM)))
	du = base.B2i32(mj == gM)
	gN = mj
	aj = gM
	goto bQ
bR:
	mk = uL
	goto bS
bT:
	a7 = dt
	ml = du
	dv = gv
	dw = gw
	mm = gx
	b6 = gy
	Y = gN
	b7 = gz
	b8 = gA
	gO = gB
	b9 = gC
	ca = gD
	cb = gE
	cc = gF
	dx = gG
	dy = gH
	cd = gI
	ce = gJ
	cf = gK
	mn = gL
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uM = m.G1
	if uM == 0 {
		goto f3
	}
	gP = ml
	dz = mm
	az = mn
f4:
	uN = m.G1
	if dz != 0 {
		goto f5
	}
	mq = 1
f6:
	if mq != 0 {
		goto f7
	}
	mE = gP
	gX = dz
f8:
	vs = m.G1
	if vs == 0 {
		goto f9
	}
	dE = mE
	aJ = gO
ga:
	vt = m.G1
	if vt == 0 {
		goto gb
	}
	dF = dE
	gZ = dv
	g0 = dw
	bo = gX
	aK = dx
	av = dy
gc:
	vv = m.G1
	if vv == 0 {
		goto gd
	}
	dI = dF
	bp = gZ
	bq = g0
	aL = b6
	br = b7
	a8 = b8
	bs = b9
	aM = ca
	bt = cb
	bu = cc
	a9 = cd
	bv = ce
	bw = cf
ge:
	vC = m.G1
	if vC == 0 {
		goto gf
	}
	mZ = dI
gg:
	m0 = a7
	m1 = mZ
	ap = bo
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = m.G1
	if vD == 0 {
		goto gi
	}
	dJ = m0
	ci = m1
gj:
	vG = m.G1
	if vG == 0 {
		goto gk
	}
	dK = dJ
gl:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(o == 13) != 0 {
		goto gm
	}
	nd = dK
gn:
	ne = nd
gp:
	wh = m.G1
	if wh == 0 {
		goto gq
	}
	ng = ne
	hd = ap
gr:
	wi = m.G1
	if wi == 0 {
		goto gs
	}
	dO = ng
gt:
	wj = m.G1
	if base.B2i32(wj == 0)|base.B2i32(o == 14) != 0 {
		goto gu
	}
gv:
	wN = m.G1
	if wN == 0 {
		goto gw
	}
	ck = dO
	hf = ci
	cl = hd
N:
	wO = m.G1
	if wO == 0 {
		goto gx
	}
	no = hf
gy:
	dQ = ck
	hg = no
	dR = bp
	bx = bq
	hh = cl
	dS = aL
	dT = br
	dU = a8
	dV = bs
	dW = aM
	dX = bt
	dY = bu
	dZ = a9
	d0 = bv
	d1 = bw
O:
	wP = m.G1
	if wP == 0 {
		goto gz
	}
	nq = hg
	nr = hh
gA:
	hi = dQ
	ns = nq
	hj = dR
	hk = bx
	hl = nr
	hm = dS
	hn = dT
	ho = dU
	hp = dV
	hq = dW
	hr = dX
	hs = dY
	ht = aK
	hu = av
	hv = dZ
	hw = d0
	hx = d1
gB:
	wQ = m.G1
	if wQ == 0 {
		goto gC
	}
	nu = ns
	nv = Y
gD:
	e = hi
	nw = nu
	hy = hj
	aN = hk
	aO = hl
	aP = hm
	aQ = nv
	by = hn
	aR = ho
	aS = aJ
	aT = hp
	aU = hq
	aV = hr
	aW = hs
	aX = ht
	aY = hu
	aZ = hv
	a0 = hw
	a1 = hx
	a2 = az
	goto bU
f3:
	mo = Y - 52
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	gP = mp
	dz = base.B2i32(mp == 0)
	az = mo
	goto f4
f5:
	mq = uN
	goto f6
f7:
	ar = gP
	mr = dz
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uO = m.G1
	if uO == 0 {
		goto gF
	}
	dA = mr
gG:
	uQ = m.G1
	if uQ == 0 {
		goto gH
	}
	dB = dA
gI:
	uU = m.G1
	if base.B2i32(uU == 0)|base.B2i32(o == 12) != 0 {
		goto gJ
	}
	mC = dB
gK:
	gV = mC
gL:
	vr = m.G1
	if vr == 0 {
		goto gM
	}
	mD = ar
gN:
	mE = mD
	gX = gV
	goto f8
gF:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	dA = base.B2i32(uP&31 == 0)
	goto gG
gH:
	if dA != 0 {
		gV = dA
		goto gL
	}
	if ar == 0 {
		goto P
	}
	if ar&3 != 0 {
		goto P
	}
	uR = *(*int32)(unsafe.Add(a, uint32(ar)))
	ms = uR & 31
gO:
	switch ms {
	case 0:
		mv = 25320830
		goto Q
	case 1:
		goto gP
	case 2:
		goto gQ
	case 3:
		goto gR
	case 4:
		goto gS
	case 5:
		goto gT
	case 6:
		goto gU
	case 7:
		goto gV
	case 8:
		goto gW
	case 9:
		goto gX
	case 10:
		goto gY
	case 11:
		goto gZ
	case 12:
		goto g0
	case 13:
		goto g1
	case 14:
		goto g2
	case 15:
		goto g3
	default:
	case 17:
		goto g4
	case 18:
		goto g5
	case 19:
		goto g6
	case 20:
		goto g7
	case 21:
		goto g8
	case 22:
		goto g9
	case 26:
		goto ha
	case 28:
		goto hb
	case 29:
		goto hc
	case 30:
		goto hd
	}
	j = 25227328
e:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = j
	dB = c + 144
	goto gI
Q:
	j = mv
	goto e
he:
	uT = *(*int32)(unsafe.Add(a, uint32(gQ<<2)+uint32(_consts[25])))
	mv = uT
	goto Q
P:
	gQ = base.I32_rotl(ar, int32(31))
	if base.B2i32(uint32(gQ) <= 5)&(int32(base.Ui32(int32(43))>>(uint(gQ)%32))&1) != 0 {
		goto he
	}
	ms = ar&1 | 20
	goto gO
g0:
	if ar == 0 {
		goto hf
	}
	uS = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	mt = *(*int32)(unsafe.Add(a, uint32(uS&-2)))
	if mt != 0 {
		goto hg
	}
	mu = 25328799
hh:
	j = mu
	goto e
hc:
	j = 25321676
	goto e
hd:
	j = 25327330
	goto e
hb:
	j = 25309185
	goto e
ha:
	j = 25313673
	goto e
g9:
	j = 25319544
	goto e
g8:
	j = 25316187
	goto e
g7:
	j = 25316417
	goto e
g6:
	j = 25320434
	goto e
g5:
	j = 25320065
	goto e
g4:
	j = 25316794
	goto e
g3:
	j = 25317520
	goto e
g2:
	j = 25305172
	goto e
g1:
	j = 25318299
	goto e
gZ:
	j = 25321384
	goto e
gY:
	j = 25316196
	goto e
gX:
	j = 25308148
	goto e
gW:
	j = 25318267
	goto e
gV:
	j = 25304882
	goto e
gU:
	j = 25313356
	goto e
gT:
	j = 25318679
	goto e
gS:
	j = 25308288
	goto e
gR:
	j = 25321307
	goto e
gQ:
	j = 25309129
	goto e
gP:
	j = 25308272
	goto e
hf:
	j = 25328799
	goto e
hg:
	mu = mt
	goto hh
gJ:
	mw = 0
	uV = m.G1
	if uV == 2 {
		goto hi
	}
	gR = am
	gS = 25391553
	cg = dB
	mx = mw
hj:
	u4 = m.G1
	if u4 == 2 {
		goto hk
	}
	my = mw
hl:
	vb = m.G1
	if vb == 0 {
		goto hm
	}
	gU = mx
hn:
	vd = m.G1
	mz = 0
	if base.B2i32(vd == mz)|base.B2i32(my == mz) != 0 {
		goto ho
	}
	mA = cg
hp:
	vg = m.G1
	if vg == 0 {
		goto hq
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	vq = m.G1
	if vq == 1 {
		r = a7
		s = ar
		t = dv
		u = c
		v = dw
		w = dB
		x = b6
		y = Y
		z = b7
		A = b8
		B = ay
		C = gO
		D = b9
		E = ca
		F = cb
		G = am
		H = cc
		I = dx
		J = dy
		K = cd
		L = ce
		N = cf
		O = az
		P = aj
		Q = ao
		R = 12
		goto g
	}
	mC = mB
	goto gK
hi:
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY - 16
	uZ = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(uZ)))
	u0 = *(*int32)(unsafe.Add(a, uint32(dC)))
	u1 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	u3 = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	gR = u0
	gS = u1
	cg = u2
	mx = u3
	goto hj
hr:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gR
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = gS
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = gU
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 16
	mB = 0
	goto R
hk:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 4
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	my = va
	goto hl
hm:
	vc = m.G0
	gT = vc - 16
	m.G0 = gT
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = cg
	gU = gT
	goto hn
ho:
	m.StepsLeft = b - 1
	ve = Fn12472(m, gR, gS, cg)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		goto hr
	}
	mA = ve
	goto hp
hq:
	m.G0 = gU + 16
	mB = mA
	goto R
gM:
	gW = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if gW != 0 {
		ar = gW
		mr = gV
		goto gE
	}
	mD = gW
	goto gN
f9:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(Y-24))))
	dE = mF & 2
	aJ = mF
	goto ga
gb:
	if dE != 0 {
		hi = a7
		ns = dE
		hj = dv
		hk = dw
		hl = gX
		hm = b6
		hn = b7
		ho = b8
		hp = b9
		hq = ca
		hr = cb
		hs = cc
		ht = dx
		hu = dy
		hv = cd
		hw = ce
		hx = cf
		goto gB
	}
	gY = *(*int32)(unsafe.Add(a, uint32(Y-48)))
	mG = Y - 36
	mH = int32(*(*int16)(unsafe.Add(a, uint32(mG))))
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(Y-34))))
	mI = gY + mH*vu
	dF = base.B2i32(uint32(mI) <= uint32(gY))
	gZ = mG
	g0 = 0
	bo = gY
	aK = mH
	av = mI
	goto gc
gd:
	if dF != 0 {
		dQ = a7
		hg = dF
		dR = gZ
		bx = g0
		hh = bo
		dS = b6
		dT = b7
		dU = b8
		dV = b9
		dW = ca
		dX = cb
		dY = cc
		dZ = cd
		d0 = ce
		d1 = cf
		goto O
	}
	mJ = Y + 776
	mK = Y + 8
	mL = Y + 520
	dG = 0
	ch = bo
	mM = dG
	mN = dG
	mO = dG
	g1 = dG
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ch&-65536)))
	BU = *(*int64)(unsafe.Add(a, uint32(mP+8)))
	vw = *(*int32)(unsafe.Add(a, uint32(mP+4)))
	mQ = base.I32_wrap_i64(int64(uint64(BU*base.I64_extend_i32_u(ch-vw)) >> 48))
	g2 = int32(1) << (uint(mQ) % 32)
	dH = int32(uint32(mQ)>>5) << 2
	vx = *(*int32)(unsafe.Add(a, uint32(mJ+dH)))
	g3 = g2 & vx
	mR = base.B2i32(g3 != 0)
	vy = *(*int32)(unsafe.Add(a, uint32(ch)))
	mS = base.B2i32(vy&31 == 29)
	vz = *(*int32)(unsafe.Add(a, uint32(dH+mL)))
	if vz&g2 != 0 {
		goto ht
	}
	mV = dH
	g4 = g1
hu:
	mW = mM + mS
	if g3 != 0 {
		goto hv
	}
	g5 = mN
hw:
	mX = mO + mR
	g6 = ch + aK
	vA = base.B2i32(uint32(g6) < uint32(av))
	if uint32(g6) < uint32(av) {
		ch = g6
		mM = mW
		mN = g5
		mO = mX
		g1 = g4
		goto hs
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	dI = vB
	bp = vA
	bq = mW
	aL = g5
	br = mV
	a8 = mX
	bs = mL
	aM = g4
	bt = mR
	bu = mS
	a9 = mJ
	bv = g3
	bw = mK
	goto ge
ht:
	mT = *(*int32)(unsafe.Add(a, uint32(dH+mK)))
	if mT&g2 != 0 {
		goto hx
	}
	mU = g1
hy:
	mV = mT
	g4 = mU
	goto hu
hx:
	mU = 1
	goto hy
hv:
	g5 = 1
	goto hw
gf:
	if dI != 0 {
		ck = a7
		hf = dI
		cl = bo
		goto N
	}
	mY = base.B2i32(aL == 0)
	if aL == 0 {
		ck = a7
		hf = mY
		cl = bo
		goto N
	}
	mZ = mY
	goto gg
gi:
	m2 = *(*int32)(unsafe.Add(a, uint32(ap&-65536)))
	BV = *(*int64)(unsafe.Add(a, uint32(m2+8)))
	vE = *(*int32)(unsafe.Add(a, uint32(m2+4)))
	g7 = base.I32_wrap_i64(int64(uint64(BV*base.I64_extend_i32_u(ap-vE)) >> 48))
	vF = *(*int32)(unsafe.Add(a, uint32(a9+int32(uint32(g7)>>3)&8188)))
	dJ = base.B2i32(int32(uint32(vF)>>(uint(g7)%32))&1 == 0)
	ci = g7
	goto gj
gk:
	if dJ != 0 {
		ne = dJ
		goto gp
	}
	if ap == 0 {
		goto S
	}
	if ap&3 != 0 {
		goto S
	}
	vH = *(*int32)(unsafe.Add(a, uint32(ap)))
	m3 = vH & 31
hz:
	switch m3 {
	case 0:
		m6 = 25320830
		goto T
	case 1:
		goto hA
	case 2:
		goto hB
	case 3:
		goto hC
	case 4:
		goto hD
	case 5:
		goto hE
	case 6:
		goto hF
	case 7:
		goto hG
	case 8:
		goto hH
	case 9:
		goto hI
	case 10:
		goto hJ
	case 11:
		goto hK
	case 12:
		goto hL
	case 13:
		goto hM
	case 14:
		goto hN
	case 15:
		goto hO
	default:
	case 17:
		goto hP
	case 18:
		goto hQ
	case 19:
		goto hR
	case 20:
		goto hS
	case 21:
		goto hT
	case 22:
		goto hU
	case 26:
		goto hV
	case 28:
		goto hW
	case 29:
		goto hX
	case 30:
		goto hY
	}
	k = 25227328
f:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	dK = c + 128
	goto gl
T:
	k = m6
	goto f
hZ:
	vJ = *(*int32)(unsafe.Add(a, uint32(g8<<2)+uint32(_consts[25])))
	m6 = vJ
	goto T
S:
	g8 = base.I32_rotl(ap, int32(31))
	if base.B2i32(uint32(g8) <= 5)&(int32(base.Ui32(int32(43))>>(uint(g8)%32))&1) != 0 {
		goto hZ
	}
	m3 = ap&1 | 20
	goto hz
hL:
	if ap == 0 {
		goto h0
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	m4 = *(*int32)(unsafe.Add(a, uint32(vI&-2)))
	if m4 != 0 {
		goto h1
	}
	m5 = 25328799
h2:
	k = m5
	goto f
hX:
	k = 25321676
	goto f
hY:
	k = 25327330
	goto f
hW:
	k = 25309185
	goto f
hV:
	k = 25313673
	goto f
hU:
	k = 25319544
	goto f
hT:
	k = 25316187
	goto f
hS:
	k = 25316417
	goto f
hR:
	k = 25320434
	goto f
hQ:
	k = 25320065
	goto f
hP:
	k = 25316794
	goto f
hO:
	k = 25317520
	goto f
hN:
	k = 25305172
	goto f
hM:
	k = 25318299
	goto f
hK:
	k = 25321384
	goto f
hJ:
	k = 25316196
	goto f
hI:
	k = 25308148
	goto f
hH:
	k = 25318267
	goto f
hG:
	k = 25304882
	goto f
hF:
	k = 25313356
	goto f
hE:
	k = 25318679
	goto f
hD:
	k = 25308288
	goto f
hC:
	k = 25321307
	goto f
hB:
	k = 25309129
	goto f
hA:
	k = 25308272
	goto f
h0:
	k = 25328799
	goto f
h1:
	m5 = m4
	goto h2
gm:
	m7 = 0
	vL = m.G1
	if vL == 2 {
		goto h3
	}
	g9 = am
	ha = 25391429
	cj = dK
	m8 = m7
h4:
	vU = m.G1
	if vU == 2 {
		goto h5
	}
	m9 = m7
h6:
	v1 = m.G1
	if v1 == 0 {
		goto h7
	}
	hc = m8
h8:
	v3 = m.G1
	na = 0
	if base.B2i32(v3 == na)|base.B2i32(m9 == na) != 0 {
		goto h9
	}
	nb = cj
ia:
	v6 = m.G1
	if v6 == 0 {
		goto ib
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	wg = m.G1
	if wg == 1 {
		r = dK
		s = ci
		t = bp
		u = c
		v = bq
		w = ap
		x = aL
		y = Y
		z = br
		A = a8
		B = ay
		C = aJ
		D = bs
		E = aM
		F = bt
		G = am
		H = bu
		I = aK
		J = av
		K = a9
		L = bv
		N = bw
		O = az
		P = aj
		Q = ao
		R = 13
		goto g
	}
	nd = nc
	goto gn
h3:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 16
	vP = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(vP)))
	vQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	vR = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	vS = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	g9 = vQ
	ha = vR
	cj = vS
	m8 = vT
	goto h4
ic:
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = 0
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb + 4
	wc = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = g9
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = hc
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf + 16
	nc = 0
	goto U
h5:
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX - 4
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	m9 = v0
	goto h6
h7:
	v2 = m.G0
	hb = v2 - 16
	m.G0 = hb
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = cj
	hc = hb
	goto h8
h9:
	m.StepsLeft = b - 1
	v4 = Fn12472(m, g9, ha, cj)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		goto ic
	}
	nb = v4
	goto ia
ib:
	m.G0 = hc + 16
	nc = nb
	goto U
gq:
	dN = ap + aK
	nf = base.B2i32(uint32(dN) < uint32(av))
	if uint32(dN) < uint32(av) {
		m0 = nf
		m1 = ci
		ap = dN
		goto gh
	}
	ng = nf
	hd = dN
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25404899
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = az
	dO = c + 112
	goto gt
gu:
	wk = m.G1
	if wk == 2 {
		goto id
	}
	he = 25208612
	dP = dO
ie:
	wr = m.G1
	if wr == 2 {
		goto ig
	}
	ni = 0
ih:
	wy = m.G1
	if wy == 0 {
		goto ii
	}
ij:
	wA = m.G1
	nk = 0
	if base.B2i32(wA == nk)|base.B2i32(ni == nk) != 0 {
		goto ik
	}
il:
	wC = m.G1
	if wC == 0 {
		goto im
	}
in:
	wM = m.G1
	if wM == 1 {
		r = dO
		s = ci
		t = bp
		u = c
		v = bq
		w = hd
		x = aL
		y = Y
		z = br
		A = a8
		B = ay
		C = aJ
		D = bs
		E = aM
		F = bt
		G = am
		H = bu
		I = aK
		J = av
		K = a9
		L = bv
		N = bw
		O = az
		P = aj
		Q = ao
		R = 14
		goto g
	}
	goto gv
id:
	wl = m.G2
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = wn - 8
	wo = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(wo)))
	wp = *(*int32)(unsafe.Add(a, uint32(nh)))
	wq = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	he = wp
	dP = wq
	goto ie
io:
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wE))) = 0
	wF = m.G2
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	*(*int32)(unsafe.Add(a, uint32(wF))) = wH + 4
	wI = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = he
	*(*int32)(unsafe.Add(a, uint32(nl)+4)) = dP
	wJ = m.G2
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = wL + 8
	goto in
ig:
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu - 4
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	ni = wx
	goto ih
ii:
	wz = m.G0
	nj = wz - 16
	m.G0 = nj
	*(*int32)(unsafe.Add(a, uint32(nj)+12)) = dP
	goto ij
ik:
	m.StepsLeft = b - 1
	Fn5127(m, he, dP)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		goto io
	}
	goto il
im:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gw:
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	nm = aJ & 4
	if nm != 0 {
		dQ = ck
		hg = nm
		dR = bp
		bx = bq
		hh = cl
		dS = aL
		dT = br
		dU = a8
		dV = bs
		dW = aM
		dX = bt
		dY = bu
		dZ = a9
		d0 = bv
		d1 = bw
		goto O
	}
	nn = base.B2i32(aM == 1)
	if aM == 1 {
		n3 = ck
		h0 = nn
		h1 = bp
		bz = c
		h2 = bq
		h3 = cl
		h4 = aL
		h5 = o
		h6 = Y
		h7 = br
		h8 = a8
		h9 = ay
		ia = aJ
		ib = bs
		ic = aM
		id = bt
		ie = am
		ig = bu
		ih = aK
		ii = av
		ij = a9
		ik = bv
		il = bw
		d8 = az
		im = aj
		in = ao
		goto b2
	}
	no = nn
	goto gy
gz:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y-30))))
	np = base.B2i32(bx != d2)
	if bx != d2 {
		n9 = dQ
		eb = d2
		ip = dR
		bb = c
		ec = bx
		iq = np
		ir = dS
		is = o
		it = Y
		iu = dT
		iv = dU
		iw = ay
		ix = aJ
		iy = dV
		iz = dW
		iA = dX
		iB = am
		iC = dY
		iD = aK
		iE = av
		iF = dZ
		iG = d0
		iH = d1
		ed = az
		iI = aj
		iJ = ao
		goto b8
	}
	nq = d2
	nr = np
	goto gA
gC:
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	nt = base.B2i32(aj != d3)
	if aj != d3 {
		a7 = hi
		ml = nt
		dv = hj
		dw = hk
		mm = hl
		b6 = hm
		Y = d3
		b7 = hn
		b8 = ho
		gO = aJ
		b9 = hp
		ca = hq
		cb = hr
		cc = hs
		dx = ht
		dy = hu
		cd = hv
		ce = hw
		cf = hx
		mn = az
		goto f2
	}
	nu = nt
	nv = d3
	goto gD
bV:
	d4 = ay + 1
	nx = base.B2i32(d4 != 5)
	if d4 != 5 {
		dt = e
		mg = nx
		gv = hy
		gw = aN
		gx = aO
		gy = aP
		mh = aQ
		gz = by
		gA = aR
		ay = d4
		gB = aS
		gC = aT
		gD = aU
		gE = aV
		gF = aW
		gG = aX
		gH = aY
		gI = aZ
		gJ = a0
		gK = a1
		gL = a2
		mi = aj
		goto bO
	}
	ny = nx
	ba = d4
	goto bW
bX:
	wT = *(*int32)(unsafe.Add(a, uint32(e+1340)))
	if wT != 0 {
		goto o
	}
	wU = *(*int32)(unsafe.Add(a, uint32(e+476)))
	if wU != 0 {
		goto o
	}
	wV = *(*int32)(unsafe.Add(a, _consts[26]))
	if wV == 0 {
		goto o
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)+244))
	nA = *(*int32)(unsafe.Add(a, uint32(e+392)))
	nB = *(*int32)(unsafe.Add(a, uint32(e+304)))
	nC = *(*int32)(unsafe.Add(a, uint32(e+216)))
	nD = *(*int32)(unsafe.Add(a, uint32(e+128)))
	nE = *(*int32)(unsafe.Add(a, uint32(e+40)))
	hz = *(*int32)(unsafe.Add(a, uint32(e+400)))
	nF = *(*int32)(unsafe.Add(a, uint32(e+312)))
	nG = *(*int32)(unsafe.Add(a, uint32(e+224)))
	nH = *(*int32)(unsafe.Add(a, uint32(e+136)))
	nI = *(*int32)(unsafe.Add(a, uint32(e+48)))
	nJ = *(*int32)(unsafe.Add(a, uint32(e+396)))
	nK = *(*int32)(unsafe.Add(a, uint32(e+308)))
	nL = *(*int32)(unsafe.Add(a, uint32(e+220)))
	nM = *(*int32)(unsafe.Add(a, uint32(e+132)))
	nN = *(*int32)(unsafe.Add(a, uint32(e+44)))
	wW = base.B2i32(nz != nA+(nB+(nC+(nD+nE)))-(hz+(nF+(nG+(nH+(nI+(nJ+(nK+(nL+(nM+nN))))))))))
	if nz != nA+(nB+(nC+(nD+nE)))-(hz+(nF+(nG+(nH+(nI+(nJ+(nK+(nL+(nM+nN))))))))) {
		l = e
		of = wW
		eg = hz
		as = c
		eh = aN
		ei = aO
		ej = aP
		ek = o
		el = aQ
		em = by
		en = aR
		eo = ba
		ep = aS
		eq = aT
		er = aU
		es = aV
		cm = am
		et = aW
		eu = aX
		ev = aY
		ew = aZ
		ex = a0
		ey = a1
		ez = a2
		eA = aj
		eB = ao
		goto ce
	}
o:
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	if wX&3 != 1 {
		goto ip
	}
iq:
	wY = *(*int32)(unsafe.Add(a, uint32(e+476)))
	if wY == 0 {
		goto ir
	}
is:
	m.G0 = c + 272
	m.StepsLeft = b
	return
ip:
	nO = *(*int32)(unsafe.Add(a, uint32(e+804)))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if nO != nP {
		or = e
		eH = nO
		eI = nP
		bA = c
		iR = aN
		iS = aO
		iT = aP
		iU = o
		iV = aQ
		iW = by
		iX = aR
		iY = ba
		iZ = aS
		i0 = aT
		i1 = aU
		i2 = aV
		i3 = am
		i4 = aW
		i5 = aX
		i6 = aY
		i7 = aZ
		i8 = a0
		i9 = a1
		ja = a2
		jb = aj
		jc = ao
		goto co
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(e+792)))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if nQ != nR {
		ox = e
		eL = nQ
		eM = nR
		bB = c
		je = aN
		jf = aO
		jg = aP
		jh = o
		ji = aQ
		jj = by
		jk = aR
		jl = ba
		jm = aS
		jn = aT
		jo = aU
		jp = aV
		jq = am
		jr = aW
		js = aX
		jt = aY
		ju = aZ
		jv = a0
		jw = a1
		jx = a2
		jy = aj
		jz = ao
		goto cu
	}
	goto iq
ir:
	nS = *(*int32)(unsafe.Add(a, uint32(e+552)))
	if nS == 0 {
		goto it
	}
	nT = 0
	nU = nS
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = nT + 1
	nW = *(*int32)(unsafe.Add(a, uint32(nU+4)))
	if nW != 0 {
		nT = nV
		nU = nW
		goto iu
	}
	d5 = nV
iv:
	wZ = *(*int32)(unsafe.Add(a, uint32(e+400)))
	w0 = *(*int32)(unsafe.Add(a, uint32(e+312)))
	w1 = *(*int32)(unsafe.Add(a, uint32(e+224)))
	w2 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	w3 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	d6 = wZ + (w0 + (w1 + (w2 + w3)))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if d6 != hA {
		a3 = e
		eP = d5
		jB = d6
		bc = c
		jC = aN
		jD = aO
		jE = aP
		jF = o
		jG = aQ
		eQ = hA
		jH = aR
		jI = ba
		jJ = aS
		jK = aT
		jL = aU
		jM = aV
		jN = am
		jO = aW
		jP = aX
		jQ = aY
		jR = aZ
		jS = a0
		jT = a1
		jU = a2
		jV = aj
		jW = ao
		goto v
	}
	if d5 != d6 {
		a3 = e
		eP = d5
		jB = d6
		bc = c
		jC = aN
		jD = aO
		jE = aP
		jF = o
		jG = aQ
		eQ = hA
		jH = aR
		jI = ba
		jJ = aS
		jK = aT
		jL = aU
		jM = aV
		jN = am
		jO = aW
		jP = aX
		jQ = aY
		jR = aZ
		jS = a0
		jT = a1
		jU = a2
		jV = aj
		jW = ao
		goto v
	}
	goto is
it:
	d5 = 0
	goto iv
bZ:
	nX = 0
	w5 = m.G1
	if w5 == 2 {
		goto iw
	}
	hZ = 25344240
	d7 = nX
ix:
	xc = m.G1
	if xc == 2 {
		goto iy
	}
	nZ = nX
iz:
	xj = m.G1
	if xj == 0 {
		goto iA
	}
iB:
	xl = m.G1
	n1 = 0
	if base.B2i32(xl == n1)|base.B2i32(nZ == n1) != 0 {
		goto iC
	}
iD:
	xn = m.G1
	if xn == 0 {
		goto iE
	}
iF:
	xx = m.G1
	if xx == 1 {
		r = hB
		s = hC
		t = hD
		u = c
		v = hE
		w = hF
		x = hG
		y = hH
		z = hI
		A = hJ
		B = hK
		C = hL
		D = hM
		E = hN
		F = hO
		G = hP
		H = hQ
		I = hR
		J = hS
		K = hT
		L = hU
		N = hV
		O = hW
		P = hX
		Q = hY
		R = 15
		goto g
	}
	goto b0
iw:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(nY)))
	xb = *(*int32)(unsafe.Add(a, uint32(nY)+4))
	hZ = xa
	d7 = xb
	goto ix
iG:
	xo = m.G2
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = 0
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 4
	xt = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = hZ
	*(*int32)(unsafe.Add(a, uint32(n2)+4)) = d7
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw + 8
	goto iF
iy:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	nZ = xi
	goto iz
iA:
	xk = m.G0
	n0 = xk - 16
	m.G0 = n0
	*(*int32)(unsafe.Add(a, uint32(n0)+12)) = d7
	goto iB
iC:
	m.StepsLeft = b - 1
	Fn5127(m, hZ, d7)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		goto iG
	}
	goto iD
iE:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(bz)+84)) = 25404899
	*(*int32)(unsafe.Add(a, uint32(bz)+80)) = d8
	d9 = bz + 80
	goto b4
b5:
	xB = m.G1
	if xB == 2 {
		goto iH
	}
	io = 25208521
	ea = d9
iI:
	xI = m.G1
	if xI == 2 {
		goto iJ
	}
	n5 = 0
iK:
	xP = m.G1
	if xP == 0 {
		goto iL
	}
iM:
	xR = m.G1
	n7 = 0
	if base.B2i32(xR == n7)|base.B2i32(n5 == n7) != 0 {
		goto iN
	}
iO:
	xT = m.G1
	if xT == 0 {
		goto iP
	}
iQ:
	x3 = m.G1
	if x3 == 1 {
		r = d9
		s = h0
		t = h1
		u = bz
		v = h2
		w = h3
		x = h4
		y = h6
		z = h7
		A = h8
		B = h9
		C = ia
		D = ib
		E = ic
		F = id
		G = ie
		H = ig
		I = ih
		J = ii
		K = ij
		L = ik
		N = il
		O = d8
		P = im
		Q = in
		R = 16
		goto g
	}
	goto b6
iH:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 8
	xF = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(xF)))
	xG = *(*int32)(unsafe.Add(a, uint32(n4)))
	xH = *(*int32)(unsafe.Add(a, uint32(n4)+4))
	io = xG
	ea = xH
	goto iI
iR:
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = 0
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 4
	xZ = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = io
	*(*int32)(unsafe.Add(a, uint32(n8)+4)) = ea
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 + 8
	goto iQ
iJ:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 4
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	n5 = xO
	goto iK
iL:
	xQ = m.G0
	n6 = xQ - 16
	m.G0 = n6
	*(*int32)(unsafe.Add(a, uint32(n6)+12)) = ea
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn5127(m, io, ea)
	a = m.M
	b = m.StepsLeft
	xS = m.G1
	if xS == 1 {
		goto iR
	}
	goto iO
iP:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(bb)+104)) = ec
	*(*int32)(unsafe.Add(a, uint32(bb)+100)) = eb
	*(*int32)(unsafe.Add(a, uint32(bb)+96)) = ed
	ee = bb + 96
	goto ca
cb:
	x7 = m.G1
	if x7 == 2 {
		goto iS
	}
	iK = 25295884
	ef = ee
iT:
	ye = m.G1
	if ye == 2 {
		goto iU
	}
	ob = 0
iV:
	yl = m.G1
	if yl == 0 {
		goto iW
	}
iX:
	yn = m.G1
	od = 0
	if base.B2i32(yn == od)|base.B2i32(ob == od) != 0 {
		goto iY
	}
iZ:
	yp = m.G1
	if yp == 0 {
		goto i0
	}
i1:
	yz = m.G1
	if yz == 1 {
		r = ee
		s = eb
		t = ip
		u = bb
		v = ec
		w = iq
		x = ir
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
		I = iD
		J = iE
		K = iF
		L = iG
		N = iH
		O = ed
		P = iI
		Q = iJ
		R = 17
		goto g
	}
	goto cc
iS:
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya - 8
	yb = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = *(*int32)(unsafe.Add(a, uint32(oa)))
	yd = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	iK = yc
	ef = yd
	goto iT
i2:
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = 0
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + 4
	yv = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = iK
	*(*int32)(unsafe.Add(a, uint32(oe)+4)) = ef
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy + 8
	goto i1
iU:
	yf = m.G2
	yg = m.G2
	yh = *(*int32)(unsafe.Add(a, uint32(yg)))
	*(*int32)(unsafe.Add(a, uint32(yf))) = yh - 4
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	ob = yk
	goto iV
iW:
	ym = m.G0
	oc = ym - 16
	m.G0 = oc
	*(*int32)(unsafe.Add(a, uint32(oc)+12)) = ef
	goto iX
iY:
	m.StepsLeft = b - 1
	Fn5127(m, iK, ef)
	a = m.M
	b = m.StepsLeft
	yo = m.G1
	if yo == 1 {
		goto i2
	}
	goto iZ
i0:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	yC = *(*int32)(unsafe.Add(a, uint32(l+400)))
	yD = *(*int32)(unsafe.Add(a, uint32(l+312)))
	yE = *(*int32)(unsafe.Add(a, uint32(l+224)))
	yF = *(*int32)(unsafe.Add(a, uint32(l+136)))
	yG = *(*int32)(unsafe.Add(a, uint32(l+48)))
	yH = *(*int32)(unsafe.Add(a, uint32(l+396)))
	yI = *(*int32)(unsafe.Add(a, uint32(l+308)))
	yJ = *(*int32)(unsafe.Add(a, uint32(l+220)))
	yK = *(*int32)(unsafe.Add(a, uint32(l+132)))
	yL = *(*int32)(unsafe.Add(a, uint32(l+44)))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = yH + (yI + (yJ + (yK + yL)))
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = yC + (yD + (yE + (yF + yG)))
	eC = as - -64
	goto cg
ch:
	og = 0
	yN = m.G1
	if yN == 2 {
		goto i3
	}
	iL = cm
	iM = 25394863
	cn = eC
	oh = og
i4:
	yW = m.G1
	if yW == 2 {
		goto i5
	}
	oi = og
i6:
	y3 = m.G1
	if y3 == 0 {
		goto i7
	}
	iO = oh
i8:
	y5 = m.G1
	oj = 0
	if base.B2i32(y5 == oj)|base.B2i32(oi == oj) != 0 {
		goto i9
	}
	ok = cn
ja:
	y8 = m.G1
	if y8 == 0 {
		goto jb
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	zi = m.G1
	if zi == 1 {
		r = l
		s = eC
		t = eg
		u = as
		v = eh
		w = ei
		x = ej
		y = el
		z = em
		A = en
		B = eo
		C = ep
		D = eq
		E = er
		F = es
		G = cm
		H = et
		I = eu
		J = ev
		K = ew
		L = ex
		N = ey
		O = ez
		P = eA
		Q = eB
		R = 18
		goto g
	}
	iP = ol
	goto ci
i3:
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ - 16
	yR = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(yR)))
	yS = *(*int32)(unsafe.Add(a, uint32(eD)))
	yT = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	yV = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	iL = yS
	iM = yT
	cn = yU
	oh = yV
	goto i4
jc:
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	*(*int32)(unsafe.Add(a, uint32(za))) = 0
	zb = m.G2
	zc = m.G2
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	*(*int32)(unsafe.Add(a, uint32(zb))) = zd + 4
	ze = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(ze)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = iL
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = iO
	zf = m.G2
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zf))) = zh + 16
	ol = 0
	goto V
i5:
	yX = m.G2
	yY = m.G2
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(yX))) = yZ - 4
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	oi = y2
	goto i6
i7:
	y4 = m.G0
	iN = y4 - 16
	m.G0 = iN
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = cn
	iO = iN
	goto i8
i9:
	m.StepsLeft = b - 1
	y6 = Fn12472(m, iL, iM, cn)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		goto jc
	}
	ok = y6
	goto ja
jb:
	m.G0 = iO + 16
	ol = ok
	goto V
cj:
	zk = *(*int32)(unsafe.Add(a, uint32(l+392)))
	zl = *(*int32)(unsafe.Add(a, uint32(l+304)))
	zm = *(*int32)(unsafe.Add(a, uint32(l+216)))
	zn = *(*int32)(unsafe.Add(a, uint32(l+128)))
	zo = *(*int32)(unsafe.Add(a, uint32(l+40)))
	zp = *(*int32)(unsafe.Add(a, uint32(l+400)))
	zq = *(*int32)(unsafe.Add(a, uint32(l+312)))
	zr = *(*int32)(unsafe.Add(a, uint32(l+224)))
	zs = *(*int32)(unsafe.Add(a, uint32(l+136)))
	zt = *(*int32)(unsafe.Add(a, uint32(l+48)))
	zu = *(*int32)(unsafe.Add(a, uint32(l+396)))
	zv = *(*int32)(unsafe.Add(a, uint32(l+308)))
	zw = *(*int32)(unsafe.Add(a, uint32(l+220)))
	zx = *(*int32)(unsafe.Add(a, uint32(l+44)))
	zy = *(*int32)(unsafe.Add(a, uint32(l+132)))
	*(*int32)(unsafe.Add(a, uint32(as)+48)) = zk + (zl + (zm + (zn + zo))) - (zp + (zq + (zr + (zs + (zt + (zu + (zv + (zw + (zx + zy)))))))))
	zz = *(*int32)(unsafe.Add(a, uint32(as)+244))
	*(*int32)(unsafe.Add(a, uint32(as)+52)) = zz
	eF = as + 48
	goto ck
cl:
	zB = m.G1
	if zB == 2 {
		goto jd
	}
	iQ = 25344594
	eG = eF
je:
	zI = m.G1
	if zI == 2 {
		goto jf
	}
	on = 0
jg:
	zP = m.G1
	if zP == 0 {
		goto jh
	}
ji:
	zR = m.G1
	op = 0
	if base.B2i32(zR == op)|base.B2i32(on == op) != 0 {
		goto jj
	}
jk:
	zT = m.G1
	if zT == 0 {
		goto jl
	}
jm:
	z3 = m.G1
	if z3 == 1 {
		r = eF
		s = iP
		t = eg
		u = as
		v = eh
		w = ei
		x = ej
		y = el
		z = em
		A = en
		B = eo
		C = ep
		D = eq
		E = er
		F = es
		G = cm
		H = et
		I = eu
		J = ev
		K = ew
		L = ex
		N = ey
		O = ez
		P = eA
		Q = eB
		R = 19
		goto g
	}
	goto cm
jd:
	zC = m.G2
	zD = m.G2
	zE = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(zC))) = zE - 8
	zF = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(zF)))
	zG = *(*int32)(unsafe.Add(a, uint32(om)))
	zH = *(*int32)(unsafe.Add(a, uint32(om)+4))
	iQ = zG
	eG = zH
	goto je
jn:
	zU = m.G2
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = 0
	zW = m.G2
	zX = m.G2
	zY = *(*int32)(unsafe.Add(a, uint32(zX)))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zY + 4
	zZ = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = iQ
	*(*int32)(unsafe.Add(a, uint32(oq)+4)) = eG
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 8
	goto jm
jf:
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL - 4
	zM = m.G2
	zN = *(*int32)(unsafe.Add(a, uint32(zM)))
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	on = zO
	goto jg
jh:
	zQ = m.G0
	oo = zQ - 16
	m.G0 = oo
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = eG
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn5127(m, iQ, eG)
	a = m.M
	b = m.StepsLeft
	zS = m.G1
	if zS == 1 {
		goto jn
	}
	goto jk
jl:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = eI
	*(*int32)(unsafe.Add(a, uint32(bA)+32)) = eH
	eJ = bA + 32
	goto cq
cr:
	z7 = m.G1
	if z7 == 2 {
		goto jo
	}
	jd = 25344646
	eK = eJ
jp:
	Ae = m.G1
	if Ae == 2 {
		goto jq
	}
	ot = 0
jr:
	Al = m.G1
	if Al == 0 {
		goto js
	}
jt:
	An = m.G1
	ov = 0
	if base.B2i32(An == ov)|base.B2i32(ot == ov) != 0 {
		goto ju
	}
jv:
	Ap = m.G1
	if Ap == 0 {
		goto jw
	}
jx:
	Az = m.G1
	if Az == 1 {
		r = eJ
		s = eH
		t = eI
		u = bA
		v = iR
		w = iS
		x = iT
		y = iV
		z = iW
		A = iX
		B = iY
		C = iZ
		D = i0
		E = i1
		F = i2
		G = i3
		H = i4
		I = i5
		J = i6
		K = i7
		L = i8
		N = i9
		O = ja
		P = jb
		Q = jc
		R = 20
		goto g
	}
	goto cs
jo:
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa - 8
	Ab = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = *(*int32)(unsafe.Add(a, uint32(os)))
	Ad = *(*int32)(unsafe.Add(a, uint32(os)+4))
	jd = Ac
	eK = Ad
	goto jp
jy:
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = 0
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au + 4
	Av = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = jd
	*(*int32)(unsafe.Add(a, uint32(ow)+4)) = eK
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 8
	goto jx
jq:
	Af = m.G2
	Ag = m.G2
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = Ah - 4
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	ot = Ak
	goto jr
js:
	Am = m.G0
	ou = Am - 16
	m.G0 = ou
	*(*int32)(unsafe.Add(a, uint32(ou)+12)) = eK
	goto jt
ju:
	m.StepsLeft = b - 1
	Fn5127(m, jd, eK)
	a = m.M
	b = m.StepsLeft
	Ao = m.G1
	if Ao == 1 {
		goto jy
	}
	goto jv
jw:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = eL
	eN = bB + 16
	goto cw
cx:
	AD = m.G1
	if AD == 2 {
		goto jz
	}
	jA = 25344526
	eO = eN
jA:
	AK = m.G1
	if AK == 2 {
		goto jB
	}
	oz = 0
jC:
	AR = m.G1
	if AR == 0 {
		goto jD
	}
jE:
	AT = m.G1
	oB = 0
	if base.B2i32(AT == oB)|base.B2i32(oz == oB) != 0 {
		goto jF
	}
jG:
	AV = m.G1
	if AV == 0 {
		goto jH
	}
jI:
	A5 = m.G1
	if A5 == 1 {
		r = eN
		s = eL
		t = eM
		u = bB
		v = je
		w = jf
		x = jg
		y = ji
		z = jj
		A = jk
		B = jl
		C = jm
		D = jn
		E = jo
		F = jp
		G = jq
		H = jr
		I = js
		J = jt
		K = ju
		L = jv
		N = jw
		O = jx
		P = jy
		Q = jz
		R = 21
		goto g
	}
	goto cy
jz:
	AE = m.G2
	AF = m.G2
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = AG - 8
	AH = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(AH)))
	AI = *(*int32)(unsafe.Add(a, uint32(oy)))
	AJ = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	jA = AI
	eO = AJ
	goto jA
jJ:
	AW = m.G2
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = 0
	AY = m.G2
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	*(*int32)(unsafe.Add(a, uint32(AY))) = A0 + 4
	A1 = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(A1)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = jA
	*(*int32)(unsafe.Add(a, uint32(oC)+4)) = eO
	A2 = m.G2
	A3 = m.G2
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)))
	*(*int32)(unsafe.Add(a, uint32(A2))) = A4 + 8
	goto jI
jB:
	AL = m.G2
	AM = m.G2
	AN = *(*int32)(unsafe.Add(a, uint32(AM)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = AN - 4
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)))
	oz = AQ
	goto jC
jD:
	AS = m.G0
	oA = AS - 16
	m.G0 = oA
	*(*int32)(unsafe.Add(a, uint32(oA)+12)) = eO
	goto jE
jF:
	m.StepsLeft = b - 1
	Fn5127(m, jA, eO)
	a = m.M
	b = m.StepsLeft
	AU = m.G1
	if AU == 1 {
		goto jJ
	}
	goto jG
jH:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	A8 = *(*int32)(unsafe.Add(a, uint32(a3+400)))
	A9 = *(*int32)(unsafe.Add(a, uint32(a3+312)))
	Ba = *(*int32)(unsafe.Add(a, uint32(a3+224)))
	Bb = *(*int32)(unsafe.Add(a, uint32(a3+136)))
	Bc = *(*int32)(unsafe.Add(a, uint32(a3+48)))
	oD = A8 + (A9 + (Ba + (Bb + Bc)))
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bc))) = oD
	oE = oD
	goto cB
cC:
	Be = m.G1
	if Be == 2 {
		goto jK
	}
	jX = 25344877
	eR = bc
jL:
	Bl = m.G1
	if Bl == 2 {
		goto jM
	}
	oG = 0
jN:
	Bs = m.G1
	if Bs == 0 {
		goto jO
	}
jP:
	Bu = m.G1
	oI = 0
	if base.B2i32(Bu == oI)|base.B2i32(oG == oI) != 0 {
		goto jQ
	}
jR:
	Bw = m.G1
	if Bw == 0 {
		goto jS
	}
jT:
	BG = m.G1
	if BG == 1 {
		r = a3
		s = eP
		t = oE
		u = bc
		v = jC
		w = jD
		x = jE
		y = jG
		z = eQ
		A = jH
		B = jI
		C = jJ
		D = jK
		E = jL
		F = jM
		G = jN
		H = jO
		I = jP
		J = jQ
		K = jR
		L = jS
		N = jT
		O = jU
		P = jV
		Q = jW
		R = 22
		goto g
	}
	goto cD
jK:
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh - 8
	Bi = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(Bi)))
	Bj = *(*int32)(unsafe.Add(a, uint32(oF)))
	Bk = *(*int32)(unsafe.Add(a, uint32(oF)+4))
	jX = Bj
	eR = Bk
	goto jL
jU:
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	*(*int32)(unsafe.Add(a, uint32(By))) = 0
	Bz = m.G2
	BA = m.G2
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	*(*int32)(unsafe.Add(a, uint32(Bz))) = BB + 4
	BC = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = jX
	*(*int32)(unsafe.Add(a, uint32(oJ)+4)) = eR
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF + 8
	goto jT
jM:
	Bm = m.G2
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bm))) = Bo - 4
	Bp = m.G2
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	oG = Br
	goto jN
jO:
	Bt = m.G0
	oH = Bt - 16
	m.G0 = oH
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = eR
	goto jP
jQ:
	m.StepsLeft = b - 1
	Fn5127(m, jX, eR)
	a = m.M
	b = m.StepsLeft
	Bv = m.G1
	if Bv == 1 {
		goto jU
	}
	goto jR
jS:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, ln, lo, lp, lq, lr, aa, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, aK, a7, dj int32
	var aF, aL, aP, aG, iL, gT, bq, iM, a8, br, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, lO, lP, lQ, lR, lS, lT, lU, bi, lV, lW, iN, lX, d9 int32
	var aj, lY, iO, iP, bP, aW, lZ, l7, dk, l8, iQ, l9, iR, ma, mb, a1 int32
	var mc, ea, md, iS, me, gU, gV, mf, iT, mg, dl, mh, mi, mj, mk, ml int32
	var mm, mn, mo, eb, mp, mq, mr, ms, mt, mu, mv, mw, iU, mx, my, mz int32
	var mA, mB, mC, mD, iV, mE, mF, mG, mH, mI, iW, mJ, iX, mK, iY, mL int32
	var mM, ec, gW, ed, ee, mN, iZ, mO, mP, gX, mQ, i0, i1, i2, gY, mR int32
	var mS, mT, ef, eg, eh, mU, i3, mV, mW, gZ, mX, i4, bs, dm, dn, mY int32
	var mZ, i5, m0, i6, i7, i8, do, i9, ei, m1, m2, m3, ej, m4, ja, m5 int32
	var m6, jb, ek, jc, jd, je, jf, jg, m7, el, bQ, dp, dq, dr, ds, m8 int32
	var jh, em, g0, m9, na, ji, g1, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var C, J, P, c, I, Q, F, js, jt, aH, B, R, ju, aQ, S, aI int32
	var jv, jw, E, K, L, N, O, nb, jx, jy, jz, jA, aX, aM, aJ, bj int32
	var T, nc, dt, en, bR, nd, ne, nf, jB, jC, eo, ep, eq, er, ng, jD int32
	var nh, ni, du, nj, g2, jE, jF, jG, jH, jI, g3, g4, g5, cj, nk, jJ int32
	var jK, nl, jL, nm, g6, jM, g7, jN, jO, bS, nn, jP, no, jQ, np, g8 int32
	var jR, jS, g9, nq, nr, ns, dv, dw, dx, es, dy, nt, nu, nv, jT, ha int32
	var et, aR, dz, bt, bk, jU, nw, eu, nx, ny, nz, ev, dA, dB, nA, jV int32
	var nB, nC, hb, nD, jW, hc, ck, nE, nF, jX, nG, nH, ew, bT, bU, cl int32
	var nI, ex, nJ, jY, nK, nL, hd, nM, he, nN, ey, nO, jZ, nP, nQ, j0 int32
	var cm, hf, hg, hh, nR, hi, j1, j2, j3, j4, j5, hj, dC, ez, cn, nS int32
	var dD, nT, j6, nU, nV, j7, nW, eA, eB, nX, j8, hk, j9, ka, hl, hm int32
	var nY, nZ, eC, dE, eD, eE, n0, kb, n1, n2, hn, n3, eF, ho, eG, dF int32
	var eH, eI, eJ, n4, n5, bV, bW, bX, bu, bY, bZ, eK, n6, eL, n7, n8 int32
	var eM, kc, eN, dG, eO, eP, kd, n9, hp, hq, eQ, ke, eR, dH, eS, eT int32
	var kf, oa, eU, kg, dI, eV, eW, eX, dJ, eY, dK, dL, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, ob, oc, od, kh, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, dM, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, oe, fe, of, og, oh, oi, oj, ok, ki, ol, om int32
	var hM, ff, on, oo, op, oq, or, os, ot, kj, ou, ov, kk, ow, kl, ox int32
	var oy, oz, oA, oB, oC, oD, oE, km, oF, oG, oH, oI, oJ, fg, fh, fi int32
	var fj, fk, fl, fm, fn, dN, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, oK, kn, G, aN, ab, H, W, ac, U, bv, aE, D int32
	var ad, bw, aS, bx, X, hN, by, V, Y, Z, ae, af, co, oL, fC, oM int32
	var fD, oN, hO, a2, hP, bl, bm, hQ, hR, oO, ko, fE, kp, fF, kq, kr int32
	var oP, fG, fH, oQ, hS, hT, oR, aY, a3, a4, ks, aZ, dO, aT, ak, al int32
	var oS, kt, oT, oU, oV, oW, oX, oY, oZ, o0, fI, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, ku, kv, o9, pa, kw, pb, pc, pd, pe, pf, pg, kx, ph int32
	var pi, pj, pk, pl, ky, pm, am, dP, cp, kz, pn, po, pp, fJ, pq, pr int32
	var ps, fK, pt, pu, pv, kA, pw, kB, fL, kC, fM, kD, dQ, px, fN, py int32
	var kE, pz, hU, hV, pA, pB, dR, pC, bz, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, fO, pL, pM, pN, pO, pP, pQ, pR, pS, kF, pT, pU, pV, pW, pX int32
	var pY, pZ, kG, p0, p1, p2, p3, p4, kH, p5, kI, p6, fP, p7, p8, p9 int32
	var kJ, kK, fQ, fR, fS, dS, qa, kL, qb, qc, cq, qd, hW, kM, kN, hX int32
	var hY, dT, qe, qf, qg, qh, fT, dU, dV, fU, qi, kO, qj, qk, hZ, ql int32
	var bA, h0, fV, fW, dW, bB, h1, qm, qn, qo, h2, fX, qp, kP, qq, qr int32
	var fY, b0, bC, bD, h3, qs, fZ, f0, f1, qt, kQ, qu, qv, h4, qw, h5 int32
	var kR, kS, qx, f2, f3, f4, qy, kT, qz, qA, h6, qB, ai, as, at, an int32
	var ao, au, ap, a0, aU, aV, ah, av, aO, aw, a5, aq, ax, ay, az, aA int32
	var aB, aC, aD, qC, dX, qD, qE, qF, f5, qG, kU, qH, qI, f6, b1, bE int32
	var bF, qJ, f7, f8, qK, kV, qL, qM, h7, qN, h8, kW, qO, f9, ga, qP int32
	var kX, qQ, qR, h9, qS, bG, cr, cs, bn, ct, cu, cv, ia, ib, ic, bH int32
	var cw, dY, id, gb, cx, cy, cz, bI, cA, cB, cC, cD, qT, kY, qU, qV int32
	var gc, gd, cE, cF, qW, kZ, qX, qY, dZ, qZ, ie, q0, q1, ge, d0, gf int32
	var gg, q2, k0, q3, q4, ig, q5, bJ, cG, cH, bK, cI, cJ, cK, ih, ii int32
	var ij, bL, cL, cM, cN, gh, b2, cO, cP, cQ, cR, cS, cT, cU, q6, q7 int32
	var q8, d1, gi, b3, q9, d2, gj, ra, k1, rb, rc, ik, rd, gk, il, k2 int32
	var re, im, rf, k3, rg, rh, k4, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, ri, k5 int32
	var gl, gm, gn, gp, gq, gr, gs, b4, gt, gu, gv, gw, gx, gy, gz, gA int32
	var gB, gC, di, gD, gE, gF, gG, rj, k6, k7, k8, k9, bM, d3, b5, bo int32
	var bN, b6, b7, gH, b8, a6, bp, b9, ca, gI, cb, bO, cc, cd, ce, cf int32
	var cg, ch, ci, rk, gJ, gK, la, lb, in, gL, rl, rm, rn, ro, lc, ld int32
	var gM, gN, gO, rp, le, rq, rr, d4, rs, io, ip, lf, lg, lh, li, gP int32
	var iq, ir, d5, gQ, gR, is, it, iu, iv, d6, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, rt, ru, rv, gS, iI, rw, lj, rx, ry, lk int32
	var d7, iJ, iK, rz, ll, lm, d8, rA, d, e, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, A, rB int32
	var rC, rD, rE, rF, rG, ag, rH, rI, rJ int32
	ar = 0
	ln = m.G1
	if ln == 2 {
		goto z
	}
	aK = l0
	a7 = l1
	dj = l2
	aF = l3
	aL = l4
	aP = l5
	aG = l6
	iL = ar
	gT = ar
	bq = ar
	iM = ar
	a8 = ar
	br = ar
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
	lO = m.G1
	if lO == 2 {
		goto B
	}
	bi = ar
C:
	lV = m.G1
	if lV == 0 {
		goto D
	}
	d9 = iL
	aj = iM
E:
	lY = m.G1
	if lY == 0 {
		goto F
	}
	bP = d9
	aW = gT
G:
	lZ = m.G1
	if lZ == 0 {
		goto H
	}
	dk = dj
I:
	l8 = m.G1
	if dk != 0 {
		goto J
	}
	iQ = 1
K:
	if iQ != 0 {
		goto L
	}
	i0 = a7
	i1 = dk
	i2 = bP
	gY = bq
M:
	mR = m.G1
	if mR == 0 {
		goto N
	}
	ef = i0
	eg = i1
	eh = i2
O:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(bi == 4) != 0 {
		goto P
	}
	gZ = ef
Q:
	mX = m.G1
	if mX == 0 {
		d7 = gZ
		iJ = aL
		iK = aj
		goto l
	}
	i4 = gZ
	bs = eg
	dm = eh
	dn = gY
R:
	mY = m.G1
	if mY == 0 {
		goto S
	}
	i7 = i4
	i8 = dm
T:
	do = i7
	i9 = aF
	ei = i8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = m.G1
	if m1 == 0 {
		goto V
	}
	ej = i9
W:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(bi == 5) != 0 {
		goto X
	}
Y:
	m6 = m.G1
	if m6 == 0 {
		goto Z
	}
	je = do
	jf = ej
	jg = ei
aa:
	m7 = m.G1
	if m7 == 0 {
		d8 = aj
		goto e
	}
	el = je
	bQ = bs
	dp = jf
	dq = jg
	dr = aW
	ds = dn
f:
	m8 = m.G1
	if m8 == 0 {
		goto ab
	}
	em = el
	g0 = br
ac:
	m9 = m.G1
	if m9 == 0 {
		goto ad
	}
	jj = em
	jk = ds
	jl = a9
	jm = ba
	jn = bd
	jo = be
	jp = bf
	jq = bg
	jr = bh
ae:
	C = aK
	J = jj
	P = bQ
	c = dp
	I = aL
	Q = aP
	F = aG
	js = dq
	jt = dr
	aH = jk
	B = aj
	R = bi
	ju = a8
	aQ = g0
	S = jl
	aI = jm
	jv = bb
	jw = bc
	E = jn
	K = jo
	L = jp
	N = jq
	O = jr
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = m.G1
	if nb == 0 {
		goto ag
	}
	aX = js
	aM = jt
	aJ = ju
	bj = jv
	T = jw
ah:
	nc = m.G1
	if nc == 0 {
		goto ai
	}
	en = aX
	bR = bj
aj:
	nd = m.G1
	if nd == 0 {
		goto ak
	}
	eo = en
	ep = aM
	eq = aH
	er = aQ
al:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(R == 6) != 0 {
		goto am
	}
	du = eo
an:
	nj = m.G1
	if nj == 0 {
		goto ao
	}
	jF = ep
	jG = eq
	jH = aI
ap:
	jI = du
	g3 = jF
	g4 = jG
	g5 = er
	cj = jH
aq:
	nk = m.G1
	if nk == 0 {
		goto ar
	}
	dv = jI
	dw = g3
	dx = g4
	es = aJ
	dy = g5
as:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(R == 7) != 0 {
		goto at
	}
au:
	nv = m.G1
	if nv == 0 {
		bJ = C
		cG = J
		cH = P
		bK = c
		cI = I
		cJ = Q
		cK = F
		ih = dv
		ii = dw
		ij = dx
		bL = B
		cL = R
		cM = es
		cN = dy
		gh = S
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
	jT = dv
	ha = dw
	et = dx
	aR = es
	dz = dy
	bt = cj
	bk = bR
av:
	jU = 0
	nw = m.G1
	if nw != 0 {
		goto aw
	}
	eu = base.B2i32(bt&base.B2i32(et == jU) == jU)
ax:
	nx = m.G1
	if nx == 0 {
		goto ay
	}
	ev = eu
	dA = ha
	dB = et
az:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(R == 8) != 0 {
		goto aA
	}
	hb = ev
aB:
	nD = m.G1
	if nD == 0 {
		cm = hb
		hf = dA
		hg = dB
		hh = dz
		goto n
	}
	jW = hb
	hc = dA
	ck = dB
aC:
	nE = m.G1
	if nE == 0 {
		goto aD
	}
	ew = jW
	bT = hc
	bU = ck
	cl = dz
aE:
	nI = m.G1
	if nI == 0 {
		goto aF
	}
	ex = ew
aG:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(R == 9) != 0 {
		goto aH
	}
	hd = ex
aI:
	nM = m.G1
	if nM == 0 {
		cm = hd
		hf = bT
		hg = bU
		hh = cl
		goto n
	}
	he = hd
aJ:
	nN = m.G1
	if nN == 0 {
		goto aK
	}
	ey = he
aL:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(R == 10) != 0 {
		goto aM
	}
	j0 = ey
aN:
	cm = j0
	hf = bT
	hg = bU
	hh = cl
n:
	nR = m.G1
	if nR == 0 {
		goto aO
	}
	j2 = hf
	j3 = hg
	j4 = bt
aP:
	j5 = cm
	hj = j2
	dC = j3
	ez = hh
	cn = j4
aQ:
	nS = m.G1
	if nS != 0 {
		goto aR
	}
	dD = aR + 16
aS:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(R == 11) != 0 {
		goto aT
	}
aU:
	nV = m.G1
	if nV == 0 {
		goto aV
	}
	eC = dD
	dE = hj
	eD = dC
	eE = ez
aW:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(R == 12) != 0 {
		goto aX
	}
	hn = eC
aY:
	n3 = m.G1
	if n3 == 0 {
		gl = C
		gm = J
		gn = P
		gp = c
		gq = I
		gr = Q
		gs = F
		b4 = hn
		gt = dE
		gu = eD
		gv = B
		gw = R
		gx = aR
		gy = eE
		gz = S
		gA = cn
		gB = bk
		gC = T
		di = E
		gD = K
		gE = L
		gF = N
		gG = O
		goto g
	}
	eF = hn
	ho = dE
	eG = eD
	dF = aR
	eH = eE
	eI = cn
	eJ = bk
o:
	n4 = m.G1
	if n4 == 0 {
		goto aZ
	}
	bV = eF
	bW = ho
	bX = eG
	bu = dF
	bY = eH
	bZ = eI
	eK = eJ
p:
	n6 = m.G1
	if n6 == 0 {
		goto a0
	}
	eM = bV
	kc = bW
	eN = bX
	dG = bu
	eO = bY
	eP = bZ
	kd = eK
a1:
	n9 = m.G1
	if n9 == 0 {
		goto a2
	}
	eQ = eM
	ke = kc
	eR = eN
	dH = dG
	eS = eO
	eT = eP
	kf = kd
a3:
	oa = m.G1
	if oa == 0 {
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
	eZ = ke
	e0 = eR
	e1 = B
	e2 = R
	e3 = dH
	e4 = eS
	e5 = S
	e6 = eT
	e7 = kf
	e8 = T
	e9 = E
	fa = K
	fb = L
	fc = N
	fd = O
a5:
	ob = m.G1
	if base.B2i32(ob == 0)|base.B2i32(e2 == 13) != 0 {
		goto a6
	}
a7:
	od = m.G1
	if od == 0 {
		bJ = dI
		cG = eV
		cH = eW
		bK = eX
		cI = dJ
		cJ = eY
		cK = dK
		ih = dL
		ii = eZ
		ij = e0
		bL = e1
		cL = e2
		cM = e3
		cN = e4
		gh = e5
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
	kh = dI
	hr = eV
	hs = eW
	ht = eX
	hu = dJ
	hv = eY
	hw = dK
	hx = dL
	hy = eZ
	hz = e0
	dM = e1
	hA = e2
	hB = e3
	hC = e4
	hD = e5
	hE = e6
	hF = e7
	hG = e8
	hH = e9
	hI = fa
	hJ = fb
	hK = fc
	hL = fd
a8:
	oe = m.G1
	if oe == 0 {
		goto a9
	}
	fe = kh
ba:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(hA == 14) != 0 {
		goto bb
	}
bc:
	oJ = m.G1
	if oJ == 0 {
		goto bd
	}
	fg = fe
	fh = hr
	fi = hs
	fj = ht
	fk = hu
	fl = hv
	fm = hw
	fn = hx
	dN = hy
	fo = hz
	fp = dM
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
	fB = hL
h:
	oK = m.G1
	if oK != 0 {
		goto be
	}
	kn = int32(uint32(dN&2) >> 1)
bf:
	G = fg
	aN = fh
	ab = fi
	H = fj
	W = fk
	ac = fl
	U = fm
	bv = fn
	aE = fo
	D = fp
	ad = fq
	bw = fr
	aS = fs
	bx = ft
	X = fu
	hN = fv
	by = fw
	V = fx
	Y = fy
	Z = fz
	ae = fA
	af = fB
	co = kn
q:
	oL = m.G1
	if oL == 0 {
		goto bg
	}
	aZ = co
	dO = aS
	aT = bx
	ak = hN
	al = by
bh:
	oS = m.G1
	if aT != 0 {
		goto bi
	}
	kt = 1
bj:
	if kt != 0 {
		goto bk
	}
	bA = aN
	h0 = bv
	fV = aZ
	fW = aE
	dW = bw
	bB = dO
	h1 = aT
bl:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(ad == 22) != 0 {
		goto bm
	}
bn:
	qo = m.G1
	if qo == 0 {
		goto bo
	}
	fY = h0
	b0 = fV
	bC = fW
	bD = dW
	h3 = h1
bp:
	qs = m.G1
	if qs == 0 {
		goto bq
	}
	fZ = fY
	f0 = h3
	f1 = X
br:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(ad == 23) != 0 {
		goto bs
	}
	h4 = fZ
bt:
	qw = m.G1
	if qw == 0 {
		gl = G
		gm = bA
		gn = ab
		gp = H
		gq = W
		gr = ac
		gs = U
		b4 = h4
		gt = b0
		gu = bC
		gv = D
		gw = ad
		gx = bD
		gy = bB
		gz = f0
		gA = f1
		gB = ak
		gC = al
		di = V
		gD = Y
		gE = Z
		gF = ae
		gG = af
		goto g
	}
	h5 = h4
	kR = f0
	kS = f1
bu:
	qx = m.G1
	if qx == 0 {
		goto bv
	}
	f2 = h5
	f3 = kR
	f4 = kS
bw:
	qy = m.G1
	if base.B2i32(qy == 0)|base.B2i32(ad == 24) != 0 {
		goto bx
	}
	h6 = f2
by:
	qB = m.G1
	if qB == 0 {
		gl = G
		gm = bA
		gn = ab
		gp = H
		gq = W
		gr = ac
		gs = U
		b4 = h6
		gt = b0
		gu = bC
		gv = D
		gw = ad
		gx = bD
		gy = bB
		gz = f3
		gA = f4
		gB = ak
		gC = al
		di = V
		gD = Y
		gE = Z
		gF = ae
		gG = af
		goto g
	}
	ai = G
	as = bA
	at = ab
	an = H
	ao = W
	au = ac
	ap = U
	a0 = h6
	aU = b0
	aV = bC
	ah = D
	av = ad
	aO = bD
	aw = bB
	a5 = f3
	aq = f4
	ax = ak
	ay = al
	az = V
	aA = Y
	aB = Z
	aC = ae
	aD = af
b:
	qC = m.G1
	if qC != 0 {
		goto bz
	}
	dX = 0
bA:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(av == 25) != 0 {
		goto bB
	}
bC:
	qF = m.G1
	if qF == 0 {
		goto bD
	}
	f6 = a0
	b1 = aU
	bE = aV
	bF = aO
bE:
	qJ = m.G1
	if qJ == 0 {
		goto bF
	}
	f7 = f6
	f8 = dX
bG:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(av == 26) != 0 {
		goto bH
	}
	h7 = f7
bI:
	qN = m.G1
	if qN == 0 {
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
		c7 = bF
		c8 = aw
		c9 = f8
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
	h8 = h7
	kW = f8
bJ:
	qO = m.G1
	if qO == 0 {
		goto bK
	}
	f9 = h8
	ga = kW
bL:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(av == 27) != 0 {
		goto bM
	}
	h9 = f9
bN:
	qS = m.G1
	if qS == 0 {
		cV = ai
		cW = as
		cX = at
		cY = an
		cZ = ao
		c0 = au
		c1 = ap
		c2 = h9
		c3 = b1
		c4 = bE
		c5 = ah
		c6 = av
		c7 = bF
		c8 = aw
		c9 = ga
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
	ia = h9
	ib = b1
	ic = bE
	bH = ah
	cw = av
	dY = bF
	id = aw
	gb = ga
	cx = aq
	cy = ax
	cz = ay
	bI = az
	cA = aA
	cB = aB
	cC = aC
	cD = aD
r:
	qT = m.G1
	if qT == 0 {
		goto bO
	}
	gc = ia
	gd = ib
	cE = ic
	cF = id
bP:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(cw == 28) != 0 {
		goto bQ
	}
	dZ = gc
bR:
	qZ = m.G1
	if qZ == 0 {
		goto bS
	}
	ge = dZ
	d0 = gd
	gf = dY
	gg = gb
bT:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(cw == 29) != 0 {
		goto bU
	}
	ig = ge
bV:
	q5 = m.G1
	if q5 == 0 {
		cV = bG
		cW = cr
		cX = cs
		cY = bn
		cZ = ct
		c0 = cu
		c1 = cv
		c2 = ig
		c3 = d0
		c4 = cE
		c5 = bH
		c6 = cw
		c7 = gf
		c8 = cF
		c9 = gg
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
	ih = ig
	ii = d0
	ij = cE
	bL = bH
	cL = cw
	cM = gf
	cN = cF
	gh = gg
	b2 = cx
	cO = cy
	cP = cz
	cQ = bI
	cR = cA
	cS = cB
	cT = cC
	cU = cD
m:
	q6 = m.G1
	if q6 == 0 {
		goto bW
	}
	d1 = ih
	gi = ii
	b3 = ij
bX:
	q9 = m.G1
	if q9 == 0 {
		goto bY
	}
	d2 = gi
	gj = gh
bZ:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(cL == 30) != 0 {
		goto b0
	}
	ik = d1
b1:
	rd = m.G1
	if rd == 0 {
		cV = bJ
		cW = cG
		cX = cH
		cY = bK
		cZ = cI
		c0 = cJ
		c1 = cK
		c2 = ik
		c3 = d2
		c4 = b3
		c5 = bL
		c6 = cL
		c7 = cM
		c8 = cN
		c9 = gj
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
	gk = ik
	il = d2
	k2 = gj
b2:
	re = m.G1
	if re != 0 {
		goto b3
	}
	im = 0
b4:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(cL == 31) != 0 {
		goto b5
	}
	k4 = gk
b6:
	cV = bJ
	cW = cG
	cX = cH
	cY = bK
	cZ = cI
	c0 = cJ
	c1 = cK
	c2 = k4
	c3 = il
	c4 = b3
	c5 = bL
	c6 = cL
	c7 = cM
	c8 = cN
	c9 = im
	da = b2
	db = cO
	dc = cP
	dd = cQ
	de = cR
	df = cS
	dg = cT
	dh = cU
d:
	ri = m.G1
	if ri != 0 {
		goto b7
	}
	k5 = 0
b8:
	gl = cV
	gm = cW
	gn = cX
	gp = cY
	gq = cZ
	gr = c0
	gs = c1
	b4 = c2
	gt = c3
	gu = c4
	gv = c5
	gw = c6
	gx = c7
	gy = c8
	gz = c9
	gA = k5
	gB = db
	gC = dc
	di = dd
	gD = de
	gE = df
	gF = dg
	gG = dh
g:
	rj = m.G1
	if rj == 0 {
		goto b9
	}
	k8 = gt
	k9 = gu
ca:
	bM = gl
	d3 = gm
	b5 = gn
	bo = gp
	bN = gq
	b6 = gr
	b7 = gs
	gH = b4
	b8 = k8
	a6 = k9
	bp = gv
	b9 = gw
	ca = gx
	gI = gy
	cb = gz
	bO = gA
	cc = gB
	cd = gC
	ce = di
	cf = gD
	cg = gE
	ch = gF
	ci = gG
i:
	rk = m.G1
	if rk == 0 {
		goto cb
	}
	lb = d3
	in = gH
	gL = gI
cc:
	rl = m.G1
	if rl == 0 {
		goto cd
	}
	gM = lb
	gN = b5
	gO = in
ce:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(b9 == 32) != 0 {
		goto cf
	}
	d4 = gM
cg:
	rs = m.G1
	if rs == 0 {
		goto ch
	}
	lg = gN
	lh = gO
	li = a6
ci:
	gP = bM
	iq = d4
	ir = lg
	d5 = bo
	gQ = bN
	gR = b6
	is = b7
	it = lh
	iu = b8
	iv = li
	d6 = bp
	iw = b9
	ix = ca
	iy = gL
	iz = cb
	iA = bO
	iB = cc
	iC = cd
	iD = ce
	iE = cf
	iF = cg
	iG = ch
	iH = ci
s:
	rt = m.G1
	if rt == 0 {
		goto cj
	}
	gS = iq
	iI = ir
ck:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(iw == 33) != 0 {
		goto cl
	}
	lk = gS
cm:
	d7 = lk
	iJ = gQ
	iK = d6
l:
	rz = m.G1
	if rz == 0 {
		goto cn
	}
co:
	d8 = iK
e:
	rA = m.G1
	if rA == 0 {
		goto cp
	}
cq:
	m.StepsLeft = b
	return
z:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 88
	lr = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	lx = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	lz = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	lA = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	lB = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	lC = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	lD = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	lH = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	lI = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	lJ = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	lK = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	lL = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	lM = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	lN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aK = ls
	a7 = lN
	dj = lt
	aF = lu
	aL = lv
	aP = lw
	aG = lx
	iL = ly
	gT = lz
	bq = lA
	iM = lB
	a8 = lD
	br = lC
	a9 = lF
	ba = lE
	bb = lG
	bc = lH
	bd = lI
	be = lJ
	bf = lK
	bg = lL
	bh = lM
	goto A
a:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = A
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(rG)))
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
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(ag)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+84)) = z
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 88
	m.StepsLeft = b
	return
B:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	bi = lU
	goto C
D:
	lW = m.G0
	iN = lW - 256
	m.G0 = iN
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	d9 = base.B2i32(lX != 6)
	aj = iN
	goto E
F:
	if d9 != 0 {
		el = a7
		bQ = dj
		dp = aF
		dq = d9
		dr = gT
		ds = bq
		goto f
	}
	iO = 2
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(a7+iO))))
	bP = iP
	aW = base.B2i32(iP&iO == 0)
	goto G
H:
	if aW != 0 {
		i4 = a7
		bs = dj
		dm = bP
		dn = bq
		goto R
	}
	if aP != 0 {
		d8 = aj
		goto e
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = base.B2i32(l7 == 0)
	goto I
J:
	iQ = l8
	goto K
L:
	l9 = m.G1
	iR = 0
	if base.B2i32(l9 == iR)|base.B2i32(bi == iR) != 0 {
		goto cr
	}
	a1 = a7
cs:
	mc = m.G1
	if mc != 0 {
		goto ct
	}
	ea = base.B2i32(a1 == 0)
cu:
	md = m.G1
	if md == 0 {
		goto cv
	}
	gV = ea
cw:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(bi == 1) != 0 {
		goto cx
	}
cy:
	dl = gV
j:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(bi == 2) != 0 {
		goto cz
	}
	iX = dl
cA:
	mK = m.G1
	if mK == 0 {
		goto cB
	}
	ec = a1
	gW = iX
	ed = bP
	ee = bq
cC:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(bi == 3) != 0 {
		goto cD
	}
	gX = ec
cE:
	mQ = m.G1
	if mQ == 0 {
		d7 = gX
		iJ = aL
		iK = aj
		goto l
	}
	i0 = gX
	i1 = gW
	i2 = ed
	gY = ee
	goto M
cr:
	m.StepsLeft = b - 1
	ma = Fn6894(m, aK, a7, aG)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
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
		p = a8
		q = br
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
	a1 = ma
	goto cs
ct:
	ea = dk
	goto cu
cv:
	if ea != 0 {
		dl = ea
		goto j
	}
	iS = a1 & 3
	if iS != 0 {
		dl = iS
		goto j
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+1)))
	gU = me & 8
	if gU != 0 {
		dl = gU
		goto j
	}
	gV = gU
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn10641(m, a1)
	a = m.M
	b = m.StepsLeft
	iT = 1
	mg = m.G1
	if mg == iT {
		d = aK
		e = a1
		f = gV
		g = aF
		h = aL
		i = aP
		j = aG
		k = bP
		l = aW
		n = bq
		o = aj
		p = a8
		q = br
		r = a9
		s = ba
		t = bb
		u = bc
		v = bd
		w = be
		x = bf
		y = bg
		z = bh
		A = iT
		goto a
	}
	goto cy
cz:
	mi = m.G1
	if mi == 2 {
		goto cF
	}
	eb = a1
cG:
	mp = m.G1
	mq = m.G1
	if mq == 2 {
		goto cH
	}
	iU = 0
cI:
	if base.B2i32(mp == 0)|base.B2i32(iU == 0) != 0 {
		goto cJ
	}
cK:
	my = m.G1
	if my == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mJ = m.G1
	if mJ == 1 {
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
		p = a8
		q = br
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
	iX = iW
	goto cA
cF:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	eb = mo
	goto cG
cM:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	iV = 4
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + iV
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = eb
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + iV
	iW = 0
	goto t
cH:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	iU = mw
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8395(m, eb)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		goto cM
	}
	goto cK
cL:
	iW = eb
	goto t
cB:
	iY = aF + 4
	mL = *(*int32)(unsafe.Add(a, uint32(iY)))
	mM = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aj)+240)) = a1
	ec = aj + 240
	gW = iY
	ed = mL
	ee = mM
	goto cC
cD:
	iZ = 1
	m.StepsLeft = b - 1
	mO = Fn6813(m, aK, ee, ed, 47, iZ, ec)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == iZ {
		d = aK
		e = ec
		f = gW
		g = aF
		h = aL
		i = aP
		j = aG
		k = ed
		l = aW
		n = ee
		o = aj
		p = a8
		q = br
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
	gX = mO
	goto cE
N:
	mS = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	mT = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aj)+224)) = 1
	ef = mS
	eg = aj + 224
	eh = mT
	goto O
P:
	i3 = 1
	m.StepsLeft = b - 1
	mV = Fn6813(m, aK, eh, ef, 45, i3, eg)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == i3 {
		d = aK
		e = ef
		f = eg
		g = aF
		h = aL
		i = aP
		j = aG
		k = eh
		l = aW
		n = gY
		o = aj
		p = a8
		q = br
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
	gZ = mV
	goto Q
S:
	mZ = base.B2i32(aP == 0)
	if aP == 0 {
		el = mZ
		bQ = bs
		dp = aF
		dq = dm
		dr = aW
		ds = dn
		goto f
	}
	i5 = dm & 4
	if i5 != 0 {
		el = i5
		bQ = bs
		dp = aF
		dq = dm
		dr = aW
		ds = dn
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if m0 == 0 {
		d8 = aj
		goto e
	}
	i6 = 0
	i7 = i6
	i8 = i6
	goto T
V:
	m2 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2+do)))
	ej = m3
	goto W
X:
	ja = 1
	m.StepsLeft = b - 1
	Fn6858(m, aK, ej, aL, ja, aG)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == ja {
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
		p = a8
		q = br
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
	jb = do + 4
	ek = ei + 1
	jc = *(*int32)(unsafe.Add(a, uint32(bs)))
	jd = base.B2i32(uint32(ek) < uint32(jc))
	if uint32(ek) < uint32(jc) {
		do = jb
		i9 = jd
		ei = ek
		goto U
	}
	je = jb
	jf = jd
	jg = ek
	goto aa
ab:
	jh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	em = base.B2i32(jh == 0)
	g0 = jh
	goto ac
ad:
	if em != 0 {
		gP = aK
		iq = em
		ir = bQ
		d5 = dp
		gQ = aL
		gR = aP
		is = aG
		it = dq
		iu = dr
		iv = ds
		d6 = aj
		iw = bi
		ix = a8
		iy = g0
		iz = a9
		iA = ba
		iB = bb
		iC = bc
		iD = bd
		iE = be
		iF = bf
		iG = bg
		iH = bh
		goto s
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(aG+104))))
	ji = 1
	g1 = 0
	jj = g1
	jk = g1
	jl = g1
	jm = ji
	jn = aL + 12
	jo = bQ + 4
	jp = base.B2i32(na != ji)
	jq = aG + 92
	jr = aG + 88
	goto ae
ag:
	jx = J << 2
	jy = *(*int32)(unsafe.Add(a, uint32(K)))
	jz = *(*int32)(unsafe.Add(a, uint32(jx+jy)))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	aX = jx
	aM = jA
	aJ = jz
	bj = jA - 6
	T = jy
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
		av = R
		aO = aJ
		aw = aQ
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
		ho = aM
		eG = aH
		dF = aJ
		eH = aQ
		eI = aI
		eJ = bj
		goto o
	case 79:
		eM = aX
		kc = aM
		eN = aH
		dG = aJ
		eO = aQ
		eP = aI
		kd = bj
		goto a1
	case 80:
		bV = aX
		bW = aM
		bX = aH
		bu = aJ
		bY = aQ
		bZ = aI
		eK = bj
		goto p
	case 81:
		eQ = aX
		ke = aM
		eR = aH
		dH = aJ
		eS = aQ
		eT = aI
		kf = bj
		goto a3
	case 85:
		jT = aX
		ha = aM
		et = aH
		aR = aJ
		dz = aQ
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
		av = R
		aO = aJ
		aw = aQ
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
		ho = aM
		eG = aH
		dF = aJ
		eH = aQ
		eI = aI
		eJ = dt
		goto o
	case 17:
	case 19:
		bV = aX
		bW = aM
		bX = aH
		bu = aJ
		bY = aQ
		bZ = aI
		eK = dt
		goto p
	}
	en = base.B2i32(aH == 0)
	bR = dt
	goto aj
ak:
	if en != 0 {
		jI = en
		g3 = aM
		g4 = aH
		g5 = aQ
		cj = aI
		goto aq
	}
	ne = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nf = *(*int32)(unsafe.Add(a, uint32(c)))
	jB = 1
	*(*int32)(unsafe.Add(a, uint32(B)+160)) = aH<<(uint(jB)%32) | jB
	if aI != 0 {
		goto cN
	}
	jC = 52
cO:
	eo = ne
	ep = nf
	eq = B + 160
	er = jC
	goto al
cN:
	jC = 45
	goto cO
am:
	jD = 1
	m.StepsLeft = b - 1
	nh = Fn6813(m, C, ep, eo, er, jD, eq)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == jD {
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
		p = aJ
		q = er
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
	du = nh
	goto an
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(du+8))) = g2
	*(*int32)(unsafe.Add(a, uint32(E))) = du
	jE = g2 + 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = du
	jF = jE
	jG = g2
	jH = 0
	goto ap
ar:
	jJ = *(*int32)(unsafe.Add(a, uint32(aJ+24)))
	if jJ != 0 {
		dI = C
		eV = J
		eW = P
		eX = c
		dJ = I
		eY = Q
		dK = F
		dL = jJ
		eZ = g3
		e0 = g4
		e1 = B
		e2 = R
		e3 = aJ
		e4 = g5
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
	jK = 0
	nl = *(*int32)(unsafe.Add(a, uint32(N)))
	jL = nl << 2
	nm = *(*int32)(unsafe.Add(a, uint32(O)))
	g6 = *(*int32)(unsafe.Add(a, uint32(jL+nm-16)))
	if g6 == -1 {
		goto cP
	}
	jR = F
	jS = jK
	g9 = g6
cQ:
	nq = *(*int32)(unsafe.Add(a, uint32(c)))
	nr = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ns = *(*int32)(unsafe.Add(a, uint32(jR+80)))
	dv = ns - g9
	dw = nq
	dx = jS
	es = g9
	dy = nr
	goto as
cP:
	jM = F
	g7 = jK
	jN = g6
	jO = jL
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(jM+16)))
	nn = base.B2i32(bS == 0)
	if bS == 0 {
		kh = C
		hr = J
		hs = P
		ht = c
		hu = I
		hv = Q
		hw = F
		hx = bS
		hy = nn
		hz = g7
		dM = B
		hA = R
		hB = jN
		hC = jO
		hD = S
		hE = cj
		hF = bR
		hG = T
		hH = E
		hI = K
		hJ = L
		hK = N
		hL = O
		goto a8
	}
	jP = g7 + 1
	no = *(*int32)(unsafe.Add(a, uint32(bS+92)))
	jQ = no << 2
	np = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	g8 = *(*int32)(unsafe.Add(a, uint32(jQ+np-16)))
	if g8 == -1 {
		jM = bS
		g7 = jP
		jN = g8
		jO = jQ
		goto cR
	}
	jR = bS
	jS = jP
	g9 = g8
	goto cQ
at:
	m.StepsLeft = b - 1
	Fn6863(m, C, I, dw, dy, dv, dx)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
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
		p = es
		q = dy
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
	eu = jT
	goto ax
ay:
	if eu != 0 {
		jW = eu
		hc = ha
		ck = et
		goto aC
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B)+176)) = 1
	ev = ny
	dA = B + 176
	dB = nz
	goto az
aA:
	jV = 1
	m.StepsLeft = b - 1
	nB = Fn6813(m, C, dB, ev, 45, jV, dA)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == jV {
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
		p = aR
		q = dz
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
	hb = nB
	goto aB
aD:
	nF = base.B2i32(ck == 0)
	if ck == 0 {
		j5 = nF
		hj = hc
		dC = ck
		ez = dz
		cn = bt
		goto aQ
	}
	jX = 1
	nG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nH = *(*int32)(unsafe.Add(a, uint32(c)))
	ew = ck<<(uint(jX)%32) | jX
	bT = nH
	bU = nG
	cl = base.B2i32(bt == 0)
	goto aE
aF:
	if cl != 0 {
		he = ew
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(B)+192)) = ew
	ex = B + 192
	goto aG
aH:
	jY = 1
	m.StepsLeft = b - 1
	nK = Fn6813(m, C, bT, bU, 45, jY, ex)
	a = m.M
	b = m.StepsLeft
	nL = m.G1
	if nL == jY {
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
		p = aR
		q = cl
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
	hd = nK
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = he
	ey = B + 208
	goto aL
aM:
	jZ = 1
	m.StepsLeft = b - 1
	nP = Fn6813(m, C, bT, bU, 52, jZ, ey)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == jZ {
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
		p = aR
		q = cl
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
	j0 = nP
	goto aN
aO:
	hi = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(cm+8))) = hi
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	j1 = hi + 4
	*(*int32)(unsafe.Add(a, uint32(j1))) = cm
	j2 = j1
	j3 = hi
	j4 = 0
	goto aP
aR:
	dD = j5
	goto aS
aT:
	j6 = 0
	m.StepsLeft = b - 1
	Fn6895(m, C, aR, dD, j6, 10, j6, I, F)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		d = C
		e = J
		f = P
		g = c
		h = I
		i = Q
		j = F
		k = dD
		l = hj
		n = dC
		o = B
		p = aR
		q = ez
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
	j7 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if j7 == 0 {
		hl = dC
		hm = ez
		goto u
	}
	nW = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	eA = nW
	eB = j7
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(eA)))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(nX))))
	hk = base.B2i32(j8 != 9)
	if j8 != 9 {
		goto cT
	}
	j9 = eB - 1
	if j9 != 0 {
		eA = eA + 4
		eB = j9
		goto cS
	}
	hl = dC
	hm = hk
u:
	nY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	nZ = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = nZ
	dE = nY
	eD = hl
	eE = hm
	goto aW
cT:
	ka = 1
	if eB != 0 {
		bM = C
		d3 = J
		b5 = P
		bo = c
		bN = I
		b6 = Q
		b7 = F
		gH = eA
		b8 = eB
		a6 = ka
		bp = B
		b9 = R
		ca = aR
		gI = hk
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
	hl = ka
	hm = hk
	goto u
aX:
	kb = 0
	m.StepsLeft = b - 1
	n1 = Fn6810(m, C, eC, dE, 46, kb, kb)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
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
		p = aR
		q = eE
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
	hn = n1
	goto aY
aZ:
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(dF+2))))
	fg = C
	fh = J
	fi = P
	fj = c
	fk = I
	fl = Q
	fm = F
	fn = eF
	dN = n5
	fo = eG
	fp = B
	fq = R
	fr = dF
	fs = eH
	ft = S
	fu = eI
	fv = eJ
	fw = T
	fx = E
	fy = K
	fz = L
	fA = N
	fB = O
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
		av = R
		aO = bu
		aw = bY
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
		ad = R
		bw = bu
		aS = bY
		bx = S
		X = bZ
		hN = eL
		by = T
		V = E
		Y = K
		Z = L
		ae = N
		af = O
		co = 1
		goto q
	}
	n7 = base.B2i32(bW != 86)
	if bW != 86 {
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = bV
		aU = n7
		aV = bX
		ah = B
		av = R
		aO = bu
		aw = bY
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
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+2))))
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
	ad = R
	bw = bu
	aS = bY
	bx = S
	X = bZ
	hN = eL
	by = T
	V = E
	Y = K
	Z = L
	ae = N
	af = O
	co = int32(uint32(n8&16) >> 4)
	goto q
a2:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(dG+2))))
	hq = hp & 8192
	if hq != 0 {
		ai = C
		as = J
		at = P
		an = c
		ao = I
		au = Q
		ap = F
		a0 = eM
		aU = hp
		aV = eN
		ah = B
		av = R
		aO = dG
		aw = eO
		a5 = S
		aq = eP
		ax = hq
		ay = T
		az = E
		aA = K
		aB = L
		aC = N
		aD = O
		goto b
	}
	fg = C
	fh = J
	fi = P
	fj = c
	fk = I
	fl = Q
	fm = F
	fn = eM
	dN = hp
	fo = eN
	fp = B
	fq = R
	fr = dG
	fs = eO
	ft = S
	fu = eP
	fv = hq
	fw = T
	fx = E
	fy = K
	fz = L
	fA = N
	fB = O
	goto h
a4:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(dH+2))))
	kg = base.B2i32(eU&4 == 0)
	if eU&4 == 0 {
		fg = C
		fh = J
		fi = P
		fj = c
		fk = I
		fl = Q
		fm = F
		fn = eQ
		dN = eU
		fo = eR
		fp = B
		fq = R
		fr = dH
		fs = eS
		ft = S
		fu = eT
		fv = kg
		fw = T
		fx = E
		fy = K
		fz = L
		fA = N
		fB = O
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
	av = R
	aO = dH
	aw = eS
	a5 = S
	aq = eT
	ax = kg
	ay = T
	az = E
	aA = K
	aB = L
	aC = N
	aD = O
	goto b
a6:
	m.StepsLeft = b - 1
	Fn6858(m, dI, dL, dJ, 0, dK)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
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
		p = e3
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
	og = m.G1
	if og == 2 {
		goto cU
	}
	hM = 25175007
	ff = fe
cV:
	on = m.G1
	if on == 2 {
		goto cW
	}
	kj = 0
cX:
	ou = m.G1
	if ou == 0 {
		goto cY
	}
cZ:
	ow = m.G1
	kl = 0
	if base.B2i32(ow == kl)|base.B2i32(kj == kl) != 0 {
		goto c0
	}
c1:
	oy = m.G1
	if oy == 0 {
		goto c2
	}
c3:
	oI = m.G1
	if oI == 1 {
		d = fe
		e = hr
		f = hs
		g = ht
		h = hu
		i = hv
		j = hw
		k = hx
		l = hy
		n = hz
		o = dM
		p = hB
		q = hC
		r = hD
		s = hE
		t = hF
		u = hG
		v = hH
		w = hI
		x = hJ
		y = hK
		z = hL
		A = 14
		goto a
	}
	goto bc
cU:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 8
	ok = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = *(*int32)(unsafe.Add(a, uint32(ki)))
	om = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	hM = ol
	ff = om
	goto cV
c4:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(km))) = hM
	*(*int32)(unsafe.Add(a, uint32(km)+4)) = ff
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	goto c3
cW:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	kj = ot
	goto cX
cY:
	ov = m.G0
	kk = ov - 16
	m.G0 = kk
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = ff
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn5127(m, hM, ff)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		goto c4
	}
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	kn = dN
	goto bf
bg:
	fC = base.B2i32(uint32(aS) <= uint32(aN - -64))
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
		av = ad
		aO = bw
		aw = aS
		a5 = bx
		aq = X
		ax = fC
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	oM = base.B2i32(co == 0)
	if co == 0 {
		ai = G
		as = aN
		at = ab
		an = H
		ao = W
		au = ac
		ap = U
		a0 = bv
		aU = oM
		aV = aE
		ah = D
		av = ad
		aO = bw
		aw = aS
		a5 = bx
		aq = X
		ax = fC
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	fD = 1
	oN = base.B2i32((bx^fD)&fD == 0)
	if (bx^fD)&fD == 0 {
		ai = G
		as = aN
		at = ab
		an = H
		ao = W
		au = ac
		ap = U
		a0 = bv
		aU = oN
		aV = aE
		ah = D
		av = ad
		aO = bw
		aw = aS
		a5 = bx
		aq = X
		ax = fC
		ay = by
		az = V
		aA = Y
		aB = Z
		aC = ae
		aD = af
		goto b
	}
	hO = aN + 1
	if uint32(aS) <= uint32(hO) {
		aY = hO
		a3 = fC
		a4 = by
		goto c
	}
	a2 = hO
	hP = aN<<2 + by + 4
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(hP)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	switch bm - 54 {
	case 0, 12, 30, 46, 69:
		aY = a2
		a3 = bm
		a4 = bl
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		kr = bm
		goto c6
	case 31:
		goto c7
	case 32, 88:
		goto c8
	case 33:
		goto c9
	default:
	}
	hQ = bm - 6
	switch hQ {
	case 0, 2:
		aY = a2
		a3 = hQ
		a4 = bl
		goto c
	default:
		kr = hQ
	}
c6:
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	fG = kr
	fH = oP
v:
	oQ = base.B2i32(fH&2 == 0)
	if fH&2 == 0 {
		aY = a2
		a3 = fG
		a4 = oQ
		goto c
	}
	hS = fG
w:
	hT = a2 + 1
	oR = base.B2i32(aS != hT)
	if aS != hT {
		a2 = hT
		hP = hP + 4
		goto c5
	}
	aY = aS
	a3 = hS
	a4 = oR
c:
	ks = aY - aN
	aZ = aY
	dO = ks
	aT = base.B2i32(uint32(ks) < 64)
	ak = a3
	al = a4
	goto bh
c7:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	kq = base.B2i32(fF&8192 == 0)
	if fF&8192 == 0 {
		fG = kq
		fH = fF
		goto v
	}
	aY = a2
	a3 = kq
	a4 = fF
	goto c
c9:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(bl+2))))
	kp = base.B2i32(fE&4 == 0)
	if fE&4 == 0 {
		fG = kp
		fH = fE
		goto v
	}
	aY = a2
	a3 = kp
	a4 = fE
	goto c
c8:
	if Z != 0 {
		aY = a2
		a3 = bm
		a4 = bl
		goto c
	}
	if bm == 142 {
		hS = bm
		goto w
	}
	hR = base.B2i32(bm != 86)
	if bm != 86 {
		aY = a2
		a3 = hR
		a4 = bl
		goto c
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(bl+2))))
	ko = oO & 16
	if ko != 0 {
		hS = hR
		goto w
	}
	aY = a2
	a3 = hR
	a4 = ko
	goto c
bi:
	kt = oS
	goto bj
bk:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(ad == 15) != 0 {
		goto da
	}
	am = bw
db:
	dP = aN
	cp = bv
	kz = dO
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = m.G1
	if pn == 0 {
		goto dd
	}
	fJ = kz
de:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(ad == 16) != 0 {
		goto df
	}
	fK = fJ
dg:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(ad == 17) != 0 {
		goto dh
	}
	kA = fK
di:
	pw = m.G1
	if pw == 0 {
		goto dj
	}
	fM = dP
	kD = cp
	dQ = kA
dk:
	px = m.G1
	if px != 0 {
		goto dl
	}
	fN = base.B2i32(am == 0)
dm:
	py = m.G1
	if py == 0 {
		goto dn
	}
	hV = fN
do:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(ad == 18) != 0 {
		goto dp
	}
dq:
	dR = hV
k:
	pC = m.G1
	if pC != 0 {
		goto dr
	}
	bz = fM - 1
ds:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(ad == 19) != 0 {
		goto dt
	}
	kI = dR
du:
	p6 = m.G1
	if p6 != 0 {
		goto dv
	}
	fP = base.B2i32(aE == 0)
dw:
	p7 = m.G1
	if p7 == 0 {
		goto dx
	}
	fQ = fP
	fR = aZ
	fS = aE
	dS = dQ
dy:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(ad == 20) != 0 {
		goto dz
	}
	cq = fQ
dA:
	qd = m.G1
	if qd == 0 {
		goto dB
	}
	kN = cq
	hX = fR
	hY = fS
	dT = dS
dC:
	qe = m.G1
	if qe == 0 {
		goto dD
	}
	fT = kN
	dU = hX
	dV = hY
	fU = aT
dE:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(ad == 21) != 0 {
		goto dF
	}
	hZ = fT
dG:
	ql = m.G1
	if ql == 0 {
		cV = G
		cW = bz
		cX = ab
		cY = H
		cZ = W
		c0 = ac
		c1 = U
		c2 = hZ
		c3 = dU
		c4 = dV
		c5 = D
		c6 = ad
		c7 = am
		c8 = dT
		c9 = fU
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
	h0 = hZ
	fV = dU
	fW = dV
	dW = am
	bB = dT
	h1 = fU
	goto bl
da:
	oU = m.G1
	if oU == 2 {
		goto dH
	}
	fI = dO
dI:
	o1 = m.G1
	o2 = m.G1
	if o2 == 2 {
		goto dJ
	}
	ku = 0
dK:
	if base.B2i32(o1 == 0)|base.B2i32(ku == 0) != 0 {
		goto dL
	}
	kw = fI
dM:
	pb = m.G1
	if pb == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pm = m.G1
	if pm == 1 {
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
		p = bw
		q = dO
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
	am = ky
	goto db
dH:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	fI = o0
	goto dI
dO:
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = kv
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	kx = 4
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + kx
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = fI
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + kx
	ky = 0
	goto x
dJ:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	ku = o8
	goto dK
dL:
	kv = 0
	m.StepsLeft = b - 1
	o9 = Fn4026(m, kv, fI)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		goto dO
	}
	kw = o9
	goto dM
dN:
	ky = kw
	goto x
dd:
	po = *(*int32)(unsafe.Add(a, uint32(Y)))
	pp = *(*int32)(unsafe.Add(a, uint32(po+cp)))
	fJ = pp
	goto de
df:
	m.StepsLeft = b - 1
	pr = Fn6894(m, G, fJ, U)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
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
		p = am
		q = fJ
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
	fK = pr
	goto dg
dh:
	m.StepsLeft = b - 1
	pu = Fn4046(m, am, fK)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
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
		p = am
		q = fK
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
	kA = pu
	goto di
dj:
	kB = cp + 4
	fL = dP + 1
	kC = base.B2i32(aZ != fL)
	if aZ != fL {
		dP = fL
		cp = kB
		kz = kC
		goto dc
	}
	fM = fL
	kD = kB
	dQ = kC
	goto dk
dl:
	fN = kD
	goto dm
dn:
	if fN != 0 {
		dR = fN
		goto k
	}
	kE = am & 3
	if kE != 0 {
		dR = kE
		goto k
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	hU = pz & 8
	if hU != 0 {
		dR = hU
		goto k
	}
	hV = hU
	goto do
dp:
	m.StepsLeft = b - 1
	Fn10641(m, am)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		d = G
		e = fM
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = hV
		l = aZ
		n = aE
		o = D
		p = am
		q = dQ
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
	goto dq
dr:
	bz = fM
	goto ds
dt:
	pE = m.G1
	if pE == 2 {
		goto dP
	}
	fO = am
dQ:
	pL = m.G1
	pM = m.G1
	if pM == 2 {
		goto dR
	}
	kF = 0
dS:
	if base.B2i32(pL == 0)|base.B2i32(kF == 0) != 0 {
		goto dT
	}
dU:
	pU = m.G1
	if pU == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p5 = m.G1
	if p5 == 1 {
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
		p = am
		q = dQ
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
	kI = kH
	goto du
dP:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	fO = pK
	goto dQ
dW:
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = 0
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	kG = 4
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + kG
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = fO
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + kG
	kH = 0
	goto y
dR:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	kF = pS
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn8395(m, fO)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto dW
	}
	goto dU
dV:
	kH = fO
	goto y
dv:
	fP = kI
	goto dw
dx:
	if fP != 0 {
		kN = fP
		hX = aZ
		hY = aE
		dT = dQ
		goto dC
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	p9 = *(*int32)(unsafe.Add(a, uint32(H)))
	kJ = 1
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = aE<<(uint(kJ)%32) | kJ
	if X != 0 {
		goto dX
	}
	kK = 52
dY:
	fQ = p8
	fR = p9
	fS = D + 48
	dS = kK
	goto dy
dX:
	kK = 45
	goto dY
dz:
	kL = 1
	m.StepsLeft = b - 1
	qb = Fn6813(m, G, fR, fQ, dS, kL, fS)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == kL {
		d = G
		e = bz
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fQ
		l = fR
		n = fS
		o = D
		p = am
		q = dS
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
	cq = qb
	goto dA
dB:
	hW = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(cq+8))) = hW
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	kM = hW + 4
	*(*int32)(unsafe.Add(a, uint32(kM))) = cq
	bG = G
	cr = bz
	cs = ab
	bn = H
	ct = W
	cu = ac
	cv = U
	ia = cq
	ib = kM
	ic = hW
	bH = D
	cw = ad
	dY = am
	id = dS
	gb = aT
	cx = X
	cy = ak
	cz = al
	bI = V
	cA = Y
	cB = Z
	cC = ae
	cD = af
	goto r
dD:
	qf = base.B2i32(X == 0)
	if X == 0 {
		bG = G
		cr = bz
		cs = ab
		bn = H
		ct = W
		cu = ac
		cv = U
		ia = qf
		ib = hX
		ic = hY
		bH = D
		cw = ad
		dY = am
		id = dT
		gb = aT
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
	qg = *(*int32)(unsafe.Add(a, uint32(H+4)))
	qh = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = am
	fT = qg
	dU = D + 16
	dV = qh
	fU = 0
	goto dE
dF:
	kO = 1
	m.StepsLeft = b - 1
	qj = Fn6813(m, G, dV, fT, 47, kO, dU)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == kO {
		d = G
		e = bz
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fT
		l = dU
		n = dV
		o = D
		p = am
		q = dT
		r = fU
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
	hZ = qj
	goto dG
bm:
	m.StepsLeft = b - 1
	Fn6858(m, G, dW, W, 0, U)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = h0
		l = fV
		n = fW
		o = D
		p = dW
		q = bB
		r = h1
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
	h2 = 1
	fX = fW + h2
	qp = base.B2i32(fX < 256)
	if fX < 256 {
		bM = G
		d3 = bA
		b5 = ab
		bo = H
		bN = W
		b6 = ac
		b7 = U
		gH = qp
		b8 = fV
		a6 = fX
		bp = D
		b9 = ad
		ca = dW
		gI = bB
		cb = h2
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
	kP = 1
	qq = *(*int32)(unsafe.Add(a, uint32(H+4)))
	qr = *(*int32)(unsafe.Add(a, uint32(H)))
	fY = fX<<(uint(kP)%32) | kP
	b0 = base.B2i32(X == 0)
	bC = qq
	bD = qr
	h3 = h2
	goto bp
bq:
	if b0 != 0 {
		h5 = fY
		kR = h3
		kS = X
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = fY
	fZ = D - -64
	f0 = 1
	f1 = 0
	goto br
bs:
	kQ = 1
	m.StepsLeft = b - 1
	qu = Fn6813(m, G, bD, bC, 45, kQ, fZ)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == kQ {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = fZ
		l = b0
		n = bC
		o = D
		p = bD
		q = bB
		r = f0
		s = f1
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
	h4 = qu
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = h5
	f2 = D + 80
	f3 = 1
	f4 = 0
	goto bw
bx:
	kT = 1
	m.StepsLeft = b - 1
	qz = Fn6813(m, G, bD, bC, 52, kT, f2)
	a = m.M
	b = m.StepsLeft
	qA = m.G1
	if qA == kT {
		d = G
		e = bA
		f = ab
		g = H
		h = W
		i = ac
		j = U
		k = f2
		l = b0
		n = bC
		o = D
		p = bD
		q = bB
		r = f3
		s = f4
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
	h6 = qz
	goto by
bz:
	dX = a5
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn6858(m, ai, aO, ao, 0, ap)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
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
		p = aO
		q = aw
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
	f5 = aV + 1
	qG = base.B2i32(f5 < 256)
	if f5 < 256 {
		bM = ai
		d3 = as
		b5 = at
		bo = an
		bN = ao
		b6 = au
		b7 = ap
		gH = qG
		b8 = aU
		a6 = f5
		bp = ah
		b9 = av
		ca = aO
		gI = aw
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
	kU = 1
	qH = *(*int32)(unsafe.Add(a, uint32(an+4)))
	qI = *(*int32)(unsafe.Add(a, uint32(an)))
	f6 = f5<<(uint(kU)%32) | kU
	b1 = base.B2i32(aq == 0)
	bE = qH
	bF = qI
	goto bE
bF:
	if b1 != 0 {
		h8 = f6
		kW = dX
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+96)) = f6
	f7 = ah + 96
	f8 = 0
	goto bG
bH:
	kV = 1
	m.StepsLeft = b - 1
	qL = Fn6813(m, ai, bF, bE, 45, kV, f7)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == kV {
		d = ai
		e = as
		f = at
		g = an
		h = ao
		i = au
		j = ap
		k = f7
		l = b1
		n = bE
		o = ah
		p = bF
		q = aw
		r = f8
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
	h7 = qL
	goto bI
bK:
	*(*int32)(unsafe.Add(a, uint32(ah)+112)) = h8
	f9 = ah + 112
	ga = 0
	goto bL
bM:
	kX = 1
	m.StepsLeft = b - 1
	qQ = Fn6813(m, ai, bF, bE, 52, kX, f9)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == kX {
		d = ai
		e = as
		f = at
		g = an
		h = ao
		i = au
		j = ap
		k = f9
		l = b1
		n = bE
		o = ah
		p = bF
		q = aw
		r = ga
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
	h9 = qQ
	goto bN
bO:
	kY = bn + 4
	qU = *(*int32)(unsafe.Add(a, uint32(kY)))
	qV = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bH)+32)) = dY
	gc = qU
	gd = qV
	cE = kY
	cF = bH + 32
	goto bP
bQ:
	kZ = 1
	m.StepsLeft = b - 1
	qX = Fn6813(m, bG, gd, gc, 7, kZ, cF)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == kZ {
		d = bG
		e = cr
		f = cs
		g = bn
		h = ct
		i = cu
		j = cv
		k = gc
		l = gd
		n = cE
		o = bH
		p = dY
		q = cF
		r = gb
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
	dZ = qX
	goto bR
bS:
	ie = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = ie
	*(*int32)(unsafe.Add(a, uint32(bI))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ie+4))) = dZ
	q0 = *(*int32)(unsafe.Add(a, uint32(cE)))
	q1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ge = q1
	d0 = q0
	gf = ie
	gg = 0
	goto bT
bU:
	k0 = 0
	m.StepsLeft = b - 1
	q3 = Fn6810(m, bG, ge, d0, 51, k0, k0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		d = bG
		e = cr
		f = cs
		g = bn
		h = ct
		i = cu
		j = cv
		k = ge
		l = d0
		n = cE
		o = bH
		p = gf
		q = cF
		r = gg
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
	ig = q3
	goto bV
bW:
	q7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	q8 = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	d1 = q8
	gi = base.B2i32(b2 == 0)
	b3 = q7
	goto bX
bY:
	if gi != 0 {
		gk = d1
		il = gi
		k2 = gh
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+144)) = 6
	d2 = bL + 144
	gj = 0
	goto bZ
b0:
	k1 = 1
	m.StepsLeft = b - 1
	rb = Fn6813(m, bJ, b3, d1, 53, k1, d2)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == k1 {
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
		p = cM
		q = cN
		r = gj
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
	ik = rb
	goto b1
b3:
	im = k2
	goto b4
b5:
	k3 = 0
	m.StepsLeft = b - 1
	rg = Fn6810(m, bJ, b3, gk, 51, k3, k3)
	a = m.M
	b = m.StepsLeft
	rh = m.G1
	if rh == 1 {
		d = bJ
		e = cG
		f = cH
		g = bK
		h = cI
		i = cJ
		j = cK
		k = gk
		l = il
		n = b3
		o = bL
		p = cM
		q = cN
		r = im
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
	k4 = rg
	goto b6
b7:
	k5 = da
	goto b8
b9:
	k6 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = k6
	*(*int32)(unsafe.Add(a, uint32(di))) = b4
	k7 = k6 + 4
	*(*int32)(unsafe.Add(a, uint32(k7))) = b4
	k8 = k7
	k9 = 0
	goto ca
cb:
	gJ = d3 + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b5)))
	la = base.B2i32(uint32(gJ) < uint32(gK))
	if uint32(gJ) < uint32(gK) {
		C = bM
		J = gJ
		P = b5
		c = bo
		I = bN
		Q = b6
		F = b7
		js = la
		jt = b8
		aH = a6
		B = bp
		R = b9
		ju = ca
		aQ = gK
		S = cb
		aI = bO
		jv = cc
		jw = cd
		E = ce
		K = cf
		L = cg
		N = ch
		O = ci
		goto af
	}
	lb = gJ
	in = la
	gL = gK
	goto cc
cd:
	rm = base.B2i32(a6 == 0)
	if a6 == 0 {
		gP = bM
		iq = rm
		ir = b5
		d5 = bo
		gQ = bN
		gR = b6
		is = b7
		it = in
		iu = b8
		iv = a6
		d6 = bp
		iw = b9
		ix = ca
		iy = gL
		iz = cb
		iA = bO
		iB = cc
		iC = cd
		iD = ce
		iE = cf
		iF = cg
		iG = ch
		iH = ci
		goto s
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	ro = *(*int32)(unsafe.Add(a, uint32(bo)))
	lc = 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = a6<<(uint(lc)%32) | lc
	if bO != 0 {
		goto dZ
	}
	ld = 52
d0:
	gM = rn
	gN = ld
	gO = ro
	goto ce
dZ:
	ld = 45
	goto d0
cf:
	le = 1
	m.StepsLeft = b - 1
	rq = Fn6813(m, bM, gO, gM, gN, le, bp)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == le {
		d = bM
		e = gM
		f = gN
		g = bo
		h = bN
		i = b6
		j = b7
		k = gO
		l = b8
		n = a6
		o = bp
		p = ca
		q = gL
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
	d4 = rq
	goto cg
ch:
	io = bN + 12
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(d4+8))) = ip
	*(*int32)(unsafe.Add(a, uint32(io))) = d4
	lf = ip + 4
	*(*int32)(unsafe.Add(a, uint32(lf))) = d4
	lg = lf
	lh = io
	li = ip
	goto ci
cj:
	if gR == 0 {
		d8 = d6
		goto e
	}
	ru = *(*int32)(unsafe.Add(a, uint32(d5+4)))
	rv = *(*int32)(unsafe.Add(a, uint32(d5)))
	gS = rv
	iI = ru
	goto ck
cl:
	lj = 0
	m.StepsLeft = b - 1
	rx = Fn6810(m, gP, gS, iI, 9, lj, lj)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		d = gP
		e = gS
		f = iI
		g = d5
		h = gQ
		i = gR
		j = is
		k = it
		l = iu
		n = iv
		o = d6
		p = ix
		q = iy
		r = iz
		s = iA
		t = iB
		u = iC
		v = iD
		w = iE
		x = iF
		y = iG
		z = iH
		A = 33
		goto a
	}
	lk = rx
	goto cm
cn:
	ll = iJ + 12
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(d7+8))) = lm
	*(*int32)(unsafe.Add(a, uint32(ll))) = d7
	*(*int32)(unsafe.Add(a, uint32(lm+4))) = d7
	goto co
cp:
	m.G0 = d8 + 256
	goto cq
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, lU, lV, lW, lX, lY, W, lZ, l3, l4, l5, l6, l7, l8, l9, ma int32
	var K, G, z, hw, a3, hx, a4, a5, t, mb, mc, md, me, mf, mg, mh int32
	var u, mi, mj, a6, b3, o, mk, hy, hz, ml, hA, hB, b4, eX, b5, mm int32
	var a7, hC, eY, eZ, e0, mn, hD, mo, mp, hE, v, mq, hF, mr, e1, ms int32
	var hG, b6, e2, e3, p, b7, e4, a8, w, mt, mu, hH, mv, a9, mw, mx int32
	var b8, my, e5, e6, hI, hJ, b9, ca, cb, mz, hK, mA, e7, mB, mC, mD int32
	var mE, mF, cc, mG, mH, mI, mJ, aA, cd, hL, hM, mK, mL, mM, mN, mO int32
	var mP, mQ, e8, mR, mS, hN, ba, am, mT, mU, hO, mV, mW, hP, ce, mX int32
	var hQ, mY, mZ, e9, fa, m0, hR, m1, m2, hS, hT, hU, hV, m3, m4, m5 int32
	var m6, m7, m8, cf, m9, na, nb, hW, nc, fb, nd, ne, hX, hY, fc, cg int32
	var nf, ng, ch, hZ, ab, nh, ni, ci, nj, fd, nk, fe, aB, ff, nl, fg int32
	var nm, nn, no, np, nq, fh, nr, ns, nt, S, h0, h1, nu, nv, nw, nx int32
	var ny, nz, nA, bb, nB, nC, h2, cj, aC, nD, nE, nF, bc, nG, h3, nH int32
	var h4, nI, nJ, fi, nK, bd, nL, h5, nM, h6, nN, fj, nO, ck, nP, nQ int32
	var nR, h7, nS, nT, h8, cl, h9, nU, nV, nW, ia, nX, cm, cn, co, nY int32
	var nZ, n0, n1, n2, n3, fk, n4, n5, n6, ib, n7, fl, n8, ic, id, n9 int32
	var ie, cp, fm, oa, cq, ob, oc, od, oe, of, cr, og, oh, oi, oj, be int32
	var ig, ih, cs, ok, ol, om, on, oo, op, oq, aD, or, os, ct, cu, aE int32
	var ot, ii, ou, ov, ij, ow, ox, ik, oy, il, im, cv, aF, in, io, oz int32
	var oA, ip, oB, iq, fn, oC, oD, oE, cw, oF, oG, cx, oH, oI, oJ, ir int32
	var oK, is, cy, cz, oL, it, oM, oN, oO, iu, fo, oP, iv, fp, oQ, oR int32
	var oS, bf, bg, bh, oT, oU, oV, oW, oX, oY, cA, oZ, o0, o1, iw, o2 int32
	var cB, o3, cC, x, ix, o4, o5, cD, o6, cE, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, cF, pg, ph, pi, pj, pk, pl, pm, pn, iy, iz, po, pp int32
	var iA, pq, pr, ps, pt, pu, pv, iB, pw, px, py, pz, pA, iC, pB, iD int32
	var cG, pC, fq, cH, iE, pD, cI, pE, pF, cJ, pG, iF, fr, fs, iG, iH int32
	var cK, cL, cM, pH, iI, pI, ft, pJ, pK, pL, pM, pN, cN, pO, pP, pQ int32
	var pR, aG, cO, iJ, iK, pS, pT, pU, pV, pW, pX, pY, fu, pZ, p0, iL int32
	var bi, an, p1, p2, iM, p3, p4, iN, cP, p5, iO, p6, p7, fv, fw, p8 int32
	var iP, p9, qa, iQ, iR, iS, iT, qb, qc, qd, qe, qf, qg, cQ, qh, qi int32
	var qj, iU, qk, fx, ql, qm, iV, iW, fy, cR, qn, qo, L, iX, ao, qp int32
	var qq, iY, qr, iZ, qs, i0, i1, qt, i2, qu, fz, fA, i3, i4, cS, cT int32
	var cU, qv, i5, qw, fB, qx, qy, qz, qA, qB, cV, qC, qD, qE, qF, aH int32
	var cW, i6, i7, qG, qH, qI, qJ, qK, qL, qM, fC, qN, qO, i8, bj, ap int32
	var qP, qQ, i9, qR, qS, ja, cX, qT, jb, qU, qV, fD, fE, qW, jc, qX int32
	var qY, jd, je, jf, jg, qZ, q0, q1, q2, q3, q4, cY, q5, q6, q7, jh int32
	var q8, fF, q9, ra, ji, jj, fG, cZ, rb, rc, aI, bk, bl, bm, bn, bo int32
	var bp, rd, re, rf, jk, fH, fI, fJ, fK, fL, fM, rg, rh, c0, ri, rj int32
	var rk, jl, fN, fO, fP, fQ, fR, fS, rl, rm, c1, rn, ro, rp, jm, fT int32
	var fU, fV, fW, fX, fY, rq, rr, c2, rs, rt, ru, jn, fZ, f0, f1, f2 int32
	var f3, f4, rv, rw, c3, rx, ry, rz, jo, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, rA, rB, c4, rC, rD, rE, jp, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, rF, rG, c5, rH, rI, rJ, jq, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, rK, rL, c6, rM, rN, rO, c7, bq, c8, c9, da, br, db, dc int32
	var dd, de, rP, O, N, E, jr, js, c, s, H, q, r, rQ, gx, rR int32
	var rS, gy, jt, gz, X, A, rT, df, rU, rV, rW, dg, rX, rY, dh, rZ int32
	var ju, r0, di, dj, r1, r2, r3, gA, r4, dk, bs, dl, r5, r6, dm, r7 int32
	var jv, r8, dn, do, r9, jw, sa, sb, gB, sc, dp, bt, dq, sd, se, dr int32
	var sf, jx, sg, ds, dt, sh, si, sj, gC, sk, du, bu, gD, sl, jy, dv int32
	var dw, sm, jz, sn, dx, dy, so, sp, sq, gE, sr, jA, gF, gG, ss, st int32
	var su, dz, sv, sw, sx, ac, T, P, jB, sy, jC, jD, sz, gH, dA, F int32
	var aJ, sA, sB, jE, jF, sC, gI, sD, bv, jG, sE, aK, dB, gJ, dC, sF int32
	var sG, sH, dD, sI, sJ, dE, sK, sL, sM, gK, sN, C, B, I, aq, ar int32
	var sO, gL, sP, sQ, sR, sS, sT, gM, sU, sV, sW, U, jH, jI, sX, sY int32
	var sZ, s0, s1, s2, s3, bw, s4, s5, jJ, dF, aL, s6, s7, s8, bx, s9 int32
	var jK, ta, jL, tb, tc, gN, td, by, te, jM, tf, jN, tg, gO, th, dG int32
	var ti, tj, tk, jO, tl, tm, jP, dH, jQ, tn, to, tp, jR, tq, dI, dJ int32
	var dK, tr, ts, tt, tu, tv, tw, gP, tx, ty, tz, jS, tA, gQ, tB, jT int32
	var gR, dL, Q, Y, tC, dM, tD, jU, jV, tE, dN, tF, dO, tG, tH, tI int32
	var tJ, tK, gS, tL, tM, tN, bz, jW, jX, tO, tP, tQ, tR, tS, tT, tU int32
	var bA, tV, tW, jY, jZ, as, j0, bB, tX, tY, tZ, j1, t0, t1, gT, t2 int32
	var dP, t3, bC, t4, t5, j2, t6, dQ, t7, j3, t8, dR, t9, ua, ub, gU int32
	var uc, gV, ud, ue, uf, dS, dT, dU, ug, uh, ui, uj, uk, ul, gW, um int32
	var un, uo, j4, up, dV, uq, ur, us, ut, uu, uv, uw, ux, dW, uy, uz int32
	var uA, uB, uC, uD, uE, uF, j5, uG, uH, bD, uI, j6, uJ, uK, uL, uM int32
	var uN, uO, j7, uP, uQ, uR, uS, uT, j8, uU, ad, uV, j9, ka, kb, kc int32
	var dX, uW, gX, uX, uY, uZ, u0, u1, gY, u2, u3, u4, bE, kd, ke, u5 int32
	var u6, u7, u8, u9, va, vb, kf, vc, kg, vd, dY, dZ, ve, kh, gZ, vf int32
	var vg, at, vh, g0, ki, vi, kj, kk, vj, vk, vl, vm, vn, vo, g1, vp int32
	var vq, vr, kl, vs, g2, vt, bF, aM, bG, vu, vv, vw, km, d0, d1, Z int32
	var vx, kn, ko, d2, bH, d3, vy, kp, vz, vA, vB, kq, au, vC, vD, d4 int32
	var vE, d5, vF, vG, vH, vI, vJ, d6, vK, vL, vM, vN, bI, kr, ks, d7 int32
	var vO, vP, vQ, vR, vS, vT, vU, aN, vV, vW, d8, d9, aO, vX, kt, vY int32
	var vZ, ku, v0, v1, kv, v2, kw, kx, ea, aP, ky, kz, v3, v4, kA, v5 int32
	var kB, g3, v6, v7, v8, eb, v9, wa, ec, wb, wc, wd, kC, we, kD, ed int32
	var ee, wf, kE, wg, wh, wi, kF, g4, wj, kG, g5, wk, wl, wm, bJ, bK int32
	var bL, wn, wo, wp, wq, wr, ws, ef, wt, wu, wv, kH, ww, eg, wx, kI int32
	var wy, eh, g6, wz, wA, wB, bM, wC, kJ, wD, ei, ej, wE, wF, wG, g7 int32
	var wH, ae, R, bN, g8, af, av, wI, wJ, g9, wK, wL, wM, wN, wO, ha int32
	var wP, wQ, wR, V, kK, kL, wS, wT, wU, wV, wW, wX, wY, bO, wZ, w0 int32
	var kM, ek, aQ, w1, w2, w3, bP, w4, kN, w5, kO, w6, w7, hb, w8, bQ int32
	var w9, kP, xa, kQ, xb, hc, xc, el, xd, xe, xf, kR, xg, xh, kS, em int32
	var kT, xi, xj, xk, kU, xl, en, eo, ep, xm, xn, xo, xp, xq, xr, hd int32
	var xs, xt, xu, kV, xv, he, xw, hf, eq, hg, xx, kW, kX, kY, hh, xy int32
	var xz, xA, kZ, y, er, xB, hi, xC, es, xD, hj, xE, k0, et, k1, k2 int32
	var k3, k4, k5, k6, aw, eu, ag, k7, bR, ax, xF, k8, xG, xH, k9, xI int32
	var ev, xJ, xK, xL, ew, xM, la, aR, lb, ex, aS, xN, lc, ld, le, xO int32
	var lf, hk, lg, lh, li, lj, ay, bS, aT, ah, ai, aj, xP, xQ, ey, xR int32
	var ez, xS, xT, xU, xV, xW, eA, xX, xY, xZ, x0, bT, lk, ll, eB, x1 int32
	var x2, x3, x4, x5, x6, x7, aU, x8, x9, eC, eD, aV, ya, lm, yb, yc int32
	var ln, yd, ye, lo, yf, lp, lq, eE, aW, lr, ls, yg, yh, lt, yi, lu int32
	var hl, yj, yk, yl, eF, ym, yn, eG, yo, yp, yq, lv, yr, lw, eH, eI int32
	var ys, lx, yt, yu, yv, ly, hm, yw, lz, hn, yx, yy, yz, bU, bV, bW int32
	var yA, yB, yC, yD, yE, yF, eJ, yG, yH, yI, lA, yJ, az, yK, lB, eK int32
	var ho, yL, yM, yN, bX, yO, lC, yP, eL, eM, yQ, yR, yS, hp, yT, bY int32
	var aX, bZ, eN, aY, aZ, a0, a1, yU, lD, yV, yW, yX, yY, yZ, y0, y1 int32
	var ak, y2, y3, y4, y5, y6, y7, y8, lE, y9, lF, za, zb, zc, lG, zd int32
	var ze, lH, lI, zf, zg, zh, zi, zj, zk, lJ, zl, zm, zn, zo, zp, lK int32
	var zq, a2, zr, lL, zs, eO, hq, zt, zu, zv, eP, eQ, b0, eR, eS, eT int32
	var eU, eV, zw, zx, zy, lM, hr, eW, hs, lN, ht, lO, lP, lQ, zz, lR int32
	var zA, hu, hv, zB, zC, zD, lS, zE, J, D, zF, lT, b1, b2, zG, d int32
	var e, f, g, h, i, j, k, l, n, zH, zI, zJ, zK, zL, zM, aa int32
	var zN, zO, zP int32
	al = 0
	lU = m.G1
	if lU == 2 {
		goto V
	}
	K = l0
	G = l1
	z = l2
	hw = al
	a3 = al
	hx = al
	a4 = al
	a5 = al
	t = al
W:
	mb = m.G1
	if mb == 2 {
		goto X
	}
	u = al
Y:
	mi = m.G1
	if mi == 0 {
		goto Z
	}
	b3 = hw
	o = hx
aa:
	mk = m.G1
	if mk == 0 {
		goto ab
	}
	b4 = b3
	eX = a3
	b5 = a4
ac:
	mm = m.G1
	if mm == 0 {
		goto ad
	}
	eZ = eX
	e0 = a5
ae:
	mn = m.G1
	hD = 0
	if base.B2i32(mn == hD)|base.B2i32(u == hD) != 0 {
		goto af
	}
ag:
	mp = m.G1
	if mp == 0 {
		goto ah
	}
	hE = eZ
	v = e0
ai:
	mq = m.G1
	if mq == 0 {
		goto aj
	}
	p = K
	b7 = G
	e4 = b4
	a8 = hE
	w = b5
ak:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(u == 1) != 0 {
		goto al
	}
	a9 = b7
am:
	mw = m.G1
	if mw == 0 {
		goto an
	}
	b8 = e4
ao:
	my = m.G1
	if my == 0 {
		goto ap
	}
	b9 = a9
	ca = b8
	cb = a8
aq:
	mz = m.G1
	if ca != 0 {
		goto ar
	}
	hK = 1
as:
	if hK != 0 {
		goto at
	}
	fc = b9
	cg = cb
au:
	nf = m.G1
	if nf == 0 {
		goto av
	}
	ch = fc
	hZ = ca
	ab = cg
aw:
	nh = m.G1
	if nh == 0 {
		goto ax
	}
	ci = hZ
ay:
	nj = m.G1
	if nj == 0 {
		goto az
	}
	aB = ch
	ff = ci
aA:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(u == 3) != 0 {
		goto aB
	}
	fl = z
aC:
	n8 = m.G1
	if n8 == 0 {
		goto aD
	}
	cp = fl
	fm = ff
aE:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(u == 4) != 0 {
		goto aF
	}
	cB = aB
aG:
	o3 = m.G1
	if o3 == 0 {
		goto aH
	}
	cC = cB
	x = cp
	ix = fm
aI:
	o4 = m.G1
	if o4 == 0 {
		goto aJ
	}
	cD = ix
aK:
	o6 = m.G1
	if o6 == 0 {
		goto aL
	}
	cE = cC
aM:
	o7 = m.G1
	if o7|cE != 0 {
		goto aN
	}
	cG = x >> 1
aO:
	pC = m.G1
	if pC == 0 {
		goto aP
	}
	cI = cG
aQ:
	pE = m.G1
	if pE == 0 {
		goto aR
	}
	cJ = cD
aS:
	pG = m.G1
	if pG == 0 {
		goto aT
	}
	cK = cI
	cL = cJ
	cM = ab
aU:
	pH = m.G1
	if cL != 0 {
		goto aV
	}
	iI = 1
aW:
	if iI != 0 {
		goto aX
	}
	fy = cK
	cR = cM
aY:
	qn = m.G1
	if qn == 0 {
		goto aZ
	}
	L = fy
	iX = cL
	ao = cR
a0:
	qp = m.G1
	if qp == 0 {
		goto a1
	}
	cS = L
	cT = iX
	cU = ao
a2:
	qv = m.G1
	if cT != 0 {
		goto a3
	}
	i5 = 1
a4:
	if i5 != 0 {
		goto a5
	}
	fG = cS
	cZ = cU
a6:
	rb = m.G1
	if rb == 0 {
		goto a7
	}
	aI = p
	bk = fG
	bl = x
	bm = cT
	bn = cZ
	bo = w
	bp = v
m:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(u == 8) != 0 {
		goto a8
	}
a9:
	rf = m.G1
	if rf == 0 {
		goto ba
	}
	jk = aI
	fH = bk
	fI = bl
	fJ = bm
	fK = bn
	fL = bo
	fM = bp
bb:
	rg = m.G1
	if rg == 0 {
		goto bc
	}
	c0 = jk
bd:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(u == 9) != 0 {
		goto be
	}
bf:
	rk = m.G1
	if rk == 0 {
		goto bg
	}
	jl = c0
	fN = fH
	fO = fI
	fP = fJ
	fQ = fK
	fR = fL
	fS = fM
bh:
	rl = m.G1
	if rl == 0 {
		goto bi
	}
	c1 = jl
bj:
	rn = m.G1
	if base.B2i32(rn == 0)|base.B2i32(u == 10) != 0 {
		goto bk
	}
bl:
	rp = m.G1
	if rp == 0 {
		goto bm
	}
	jm = c1
	fT = fN
	fU = fO
	fV = fP
	fW = fQ
	fX = fR
	fY = fS
bn:
	rq = m.G1
	if rq == 0 {
		goto bo
	}
	c2 = jm
bp:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(u == 11) != 0 {
		goto bq
	}
br:
	ru = m.G1
	if ru == 0 {
		goto bs
	}
	jn = c2
	fZ = fT
	f0 = fU
	f1 = fV
	f2 = fW
	f3 = fX
	f4 = fY
bt:
	rv = m.G1
	if rv == 0 {
		goto bu
	}
	c3 = jn
bv:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(u == 12) != 0 {
		goto bw
	}
bx:
	rz = m.G1
	if rz == 0 {
		goto by
	}
	jo = c3
	f5 = fZ
	f6 = f0
	f7 = f1
	f8 = f2
	f9 = o
	ga = u
	gb = f3
	gc = f4
	gd = t
bz:
	rA = m.G1
	if rA == 0 {
		goto bA
	}
	c4 = jo
bB:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(ga == 13) != 0 {
		goto bC
	}
bD:
	rE = m.G1
	if rE == 0 {
		goto bE
	}
	jp = c4
	ge = f5
	gf = f6
	gg = f7
	gh = f8
	gi = f9
	gj = ga
	gk = gb
	gl = gc
	gm = gd
bF:
	rF = m.G1
	if rF == 0 {
		goto bG
	}
	c5 = jp
bH:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(gj == 14) != 0 {
		goto bI
	}
bJ:
	rJ = m.G1
	if rJ == 0 {
		goto bK
	}
	jq = c5
	gn = ge
	gp = gf
	gq = gg
	gr = gh
	gs = gi
	gt = gj
	gu = gk
	gv = gl
	gw = gm
bL:
	rK = m.G1
	if rK == 0 {
		goto bM
	}
	c6 = jq
bN:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(gt == 15) != 0 {
		goto bO
	}
bP:
	rO = m.G1
	if rO == 0 {
		goto bQ
	}
	c7 = c6
	bq = gn
	c8 = gp
	c9 = gq
	da = gr
	br = gs
	db = gt
	dc = gu
	dd = gv
	de = gw
n:
	rP = m.G1
	if rP == 0 {
		goto bR
	}
bS:
	O = c7
	N = bq
	E = c8
	jr = c9
	js = da
	c = br
	s = db
	H = dc
	q = dd
	r = de
bT:
	rQ = m.G1
	if rQ == 0 {
		goto bU
	}
	gx = jr
bV:
	rR = m.G1
	if rR == 0 {
		goto bW
	}
	X = gx
	A = js
bX:
	rT = m.G1
	if rT == 0 {
		goto bY
	}
	df = E
bZ:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(s == 16) != 0 {
		goto b0
	}
	dg = df
b1:
	rX = m.G1
	if rX == 0 {
		goto b2
	}
	dh = X
b3:
	rZ = m.G1
	if rZ == 0 {
		goto b4
	}
	di = O
	dj = dg
b5:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(s == 17) != 0 {
		goto b6
	}
	gA = N
b7:
	r4 = m.G1
	if r4 == 0 {
		goto b8
	}
	dk = di
	bs = gA
	dl = dj
b9:
	r5 = m.G1
	if r5 == 0 {
		goto ca
	}
	dm = dh
cb:
	r7 = m.G1
	if r7 == 0 {
		goto cc
	}
	dn = dk
	do = dl
cd:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(s == 18) != 0 {
		goto ce
	}
	gB = bs
cf:
	sc = m.G1
	if sc == 0 {
		goto cg
	}
	dp = dn
	bt = gB
	dq = do
ch:
	sd = m.G1
	if sd == 0 {
		goto ci
	}
	dr = dm
cj:
	sf = m.G1
	if sf == 0 {
		goto ck
	}
	ds = dp
	dt = dq
cl:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(s == 19) != 0 {
		goto cm
	}
	gC = bt
cn:
	sk = m.G1
	if sk == 0 {
		goto co
	}
	du = ds
	bu = gC
	gD = dt
cp:
	sl = m.G1
	if sl == 0 {
		goto cq
	}
	dv = gD
	dw = dr
cr:
	sm = m.G1
	if sm == 0 {
		goto cs
	}
	dx = du
	dy = dv
ct:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(s == 20) != 0 {
		goto cu
	}
	gE = bu
cv:
	sr = m.G1
	if sr == 0 {
		goto cw
	}
	jA = dx
	gF = gE
	gG = dy
cx:
	ss = m.G1
	if ss == 0 {
		goto cy
	}
	dz = jA
cz:
	sv = m.G1
	if base.B2i32(sv == 0)|base.B2i32(s == 21) != 0 {
		goto cA
	}
cB:
	sx = m.G1
	if sx == 0 {
		goto cC
	}
	ac = dz
	T = gF
	P = gG
	jB = dw
cD:
	sy = m.G1
	if sy == 0 {
		goto cE
	}
	dA = jB
	F = A
	aJ = H
cF:
	sA = m.G1
	if sA == 0 {
		goto cG
	}
	aK = ac
	dB = P
	gJ = dA
	dC = aJ
cH:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(s == 22) != 0 {
		goto cI
	}
	dD = dB
cJ:
	sI = m.G1
	if sI == 0 {
		goto cK
	}
	dE = gJ
cL:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(s == 23) != 0 {
		goto cM
	}
	gK = T
cN:
	sN = m.G1
	if sN == 0 {
		goto cO
	}
	C = aK
	B = gK
	I = dD
	aq = dE
	ar = dC
c:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(s == 24) != 0 {
		goto cP
	}
	gQ = F
cQ:
	tB = m.G1
	if tB == 0 {
		goto cR
	}
	dL = aq
	Q = gQ
	Y = ar
cS:
	tC = m.G1
	if tC == 0 {
		goto cT
	}
	dM = dL
cU:
	tD = m.G1
	if tD == 0 {
		goto cV
	}
	dN = dM
cW:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(s == 25) != 0 {
		goto cX
	}
	dV = dN
cY:
	uq = m.G1
	if base.B2i32(uq == 0)|base.B2i32(s == 26) != 0 {
		goto cZ
	}
	ad = Q
c0:
	uV = m.G1
	if uV == 0 {
		goto c1
	}
	dX = dV
c2:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(s == 27) != 0 {
		goto c3
	}
	g2 = Y
c4:
	vt = m.G1
	if vt == 0 {
		d0 = dX
		d1 = ad
		Z = g2
		goto o
	}
	bF = dX
	aM = ad
	bG = g2
p:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(s == 28) != 0 {
		goto c5
	}
	km = bG
c6:
	d0 = bF
	d1 = aM
	Z = km
o:
	vx = m.G1
	if vx == 0 {
		goto c7
	}
	d2 = I
	bH = d0
	d3 = d1
c8:
	vy = m.G1
	if bH != 0 {
		goto c9
	}
	kp = 1
da:
	if kp != 0 {
		goto db
	}
	au = d3
dc:
	vC = m.G1
	if vC == 0 {
		goto dd
	}
	d4 = d2
de:
	vE = m.G1
	if base.B2i32(vE == 0)|base.B2i32(s == 30) != 0 {
		goto df
	}
	eg = d4
dg:
	wx = m.G1
	if wx == 0 {
		goto dh
	}
	eh = eg
	g6 = bH
di:
	wz = m.G1
	if base.B2i32(wz == 0)|base.B2i32(s == 31) != 0 {
		goto dj
	}
	bM = eh
dk:
	wC = m.G1
	if wC == 0 {
		goto dl
	}
	ei = C
	ej = g6
dm:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(s == 32) != 0 {
		goto dn
	}
	g7 = B
do:
	wH = m.G1
	if wH == 0 {
		goto dp
	}
	ae = ei
	R = g7
	bN = bM
	g8 = ej
	af = au
	av = Z
dq:
	wI = m.G1
	if wI == 0 {
		goto dr
	}
ds:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(s == 33) != 0 {
		goto dt
	}
	he = bN
du:
	xw = m.G1
	if xw == 0 {
		goto dv
	}
	eq = he
	hg = g8
dw:
	xx = m.G1
	if xx == 0 {
		goto dx
	}
	hh = eq
dy:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(s == 34) != 0 {
		goto dz
	}
	kZ = R
dA:
	y = kZ
	er = hh
q:
	xB = m.G1
	if xB != 0 {
		goto dB
	}
	hi = base.B2i32(y&1 == 0)
dC:
	xC = m.G1
	if xC == 0 {
		goto dD
	}
	k3 = hi
	k4 = hg
	k5 = af
	k6 = av
	aw = q
	eu = r
dE:
	ag = k3
	k7 = k4
	bR = k5
	ax = k6
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xF = m.G1
	if xF == 0 {
		goto dG
	}
	ev = k7
dH:
	xJ = m.G1
	if base.B2i32(xJ == 0)|base.B2i32(s == 35) != 0 {
		goto dI
	}
	ew = ev
dJ:
	xM = m.G1
	if xM == 0 {
		goto dK
	}
	ex = ew
	aS = ax
r:
	xN = m.G1
	if xN == 0 {
		goto dL
	}
	lh = ag
	li = ex
	lj = bR
dM:
	ay = lh
	bS = li
	aT = lj
	ah = aS
	ai = aw
	aj = eu
g:
	xP = m.G1
	if xP == 0 {
		goto dN
	}
	ey = bS
dO:
	xR = m.G1
	if base.B2i32(xR == 0)|base.B2i32(s == 36) != 0 {
		goto dP
	}
	az = aT
dQ:
	yK = m.G1
	if yK == 0 {
		goto dR
	}
	eK = ay
	ho = ey
dS:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(s == 37) != 0 {
		goto dT
	}
	bX = eK
dU:
	yO = m.G1
	if yO == 0 {
		goto dV
	}
	eL = ae
	eM = ho
dW:
	yQ = m.G1
	if base.B2i32(yQ == 0)|base.B2i32(s == 38) != 0 {
		goto dX
	}
	hp = y
dY:
	yT = m.G1
	if yT == 0 {
		goto dZ
	}
	bY = eL
	aX = hp
	bZ = bX
	eN = eM
	aY = az
	aZ = ah
	a0 = ai
	a1 = aj
s:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(s == 39) != 0 {
		goto d0
	}
	a2 = bZ
d1:
	zr = m.G1
	if zr == 0 {
		goto d2
	}
	eO = bY
	hq = eN
d3:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(s == 40) != 0 {
		goto d4
	}
d5:
	zv = m.G1
	if zv == 0 {
		goto d6
	}
	eP = eO
	eQ = aX
	b0 = a2
	eR = hq
	eS = aY
	eT = aZ
	eU = a0
	eV = a1
t:
	zw = m.G1
	if base.B2i32(zw == 0)|base.B2i32(s == 41) != 0 {
		goto d7
	}
	lM = b0
d8:
	hr = eP
	eW = eQ
	hs = lM
	lN = eR
	ht = eS
	lO = eT
	lP = eU
	lQ = eV
d9:
	zz = m.G1
	if zz == 0 {
		goto ea
	}
	hu = hr
	hv = lN
eb:
	zB = m.G1
	if base.B2i32(zB == 0)|base.B2i32(s == 42) != 0 {
		goto ec
	}
	lS = eW
ed:
	zE = m.G1
	if zE == 0 {
		goto ee
	}
ef:
	J = ht
	D = c
b:
	zF = m.G1
	if zF == 0 {
		goto eg
	}
	lT = J
eh:
	b1 = lT
	b2 = D
h:
	zG = m.G1
	if zG == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 36
	lY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(lY)))
	lZ = *(*int32)(unsafe.Add(a, uint32(W)))
	l3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	l7 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	l8 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	l9 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	ma = *(*int32)(unsafe.Add(a, uint32(W)+4))
	K = lZ
	G = ma
	z = l3
	hw = l4
	a3 = l5
	hx = l6
	a4 = l7
	a5 = l8
	t = l9
	goto W
a:
	zH = m.G2
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = n
	zJ = m.G2
	zK = m.G2
	zL = *(*int32)(unsafe.Add(a, uint32(zK)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = zL + 4
	zM = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(zM)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = l
	zN = m.G2
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = zP + 36
	m.StepsLeft = b
	return 0
X:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	u = mh
	goto Y
Z:
	mj = m.G0
	a6 = mj - 80
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(a6)+56)) = z
	b3 = base.B2i32(K == 0)
	o = a6
	goto aa
ab:
	if b3 != 0 {
		aI = K
		bk = G
		bl = z
		bm = b3
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hy = K & 3
	if hy != 0 {
		aI = K
		bk = G
		bl = z
		bm = hy
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hz = *(*int32)(unsafe.Add(a, uint32(K)))
	ml = base.B2i32(hz&31 != 12)
	if hz&31 != 12 {
		aI = K
		bk = G
		bl = z
		bm = ml
		bn = a3
		bo = a4
		bp = a5
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(K+16)))
	hB = hA & -2
	b4 = hB
	eX = hB
	b5 = hA
	goto ac
ad:
	a7 = eX
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = base.B2i32(a7 == 27867932)
	if a7 == 27867932 {
		hE = a7
		v = hC
		goto ai
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a7+52)))
	if eY != 0 {
		a7 = eY
		goto ej
	}
	eZ = eY
	e0 = hC
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5139(m, b4, 27867932)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = K
		e = G
		f = z
		g = b4
		h = eZ
		i = o
		j = b5
		k = e0
		l = t
		n = 0
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	hF = K + 20
	if b5&1 == 0 {
		goto ek
	}
	e1 = hF
el:
	if G == 0 {
		goto u
	}
	if G&3 != 0 {
		goto u
	}
	ms = *(*int32)(unsafe.Add(a, uint32(G)))
	b6 = ms & 31
em:
	e2 = 1
	e3 = b6 - 7
	switch e3 {
	case 0, 4, 14:
		O = e1
		N = G
		E = z
		jr = e3
		js = e2
		c = o
		s = u
		H = b6
		q = v
		r = t
		goto bT
	default:
		b1 = e2
		b2 = o
		goto h
	case 13:
		goto en
	}
ek:
	mr = *(*int32)(unsafe.Add(a, uint32(hF)))
	e1 = mr
	goto el
u:
	hG = base.I32_rotl(G, int32(31))
	if 5 < uint32(hG) {
		goto eo
	}
	if int32(base.Ui32(int32(43))>>(uint(hG)%32))&1 != 0 {
		b1 = 1
		b2 = o
		goto h
	}
eo:
	b6 = G&1 | 20
	goto em
en:
	p = e1
	b7 = o + 60
	e4 = e3
	a8 = e2
	w = b6
	goto ak
al:
	m.StepsLeft = b - 1
	mu = Fn10050(m, b7)
	a = m.M
	b = m.StepsLeft
	hH = 1
	mv = m.G1
	if mv == hH {
		d = p
		e = b7
		f = z
		g = e4
		h = a8
		i = o
		j = w
		k = v
		l = t
		n = hH
		goto a
	}
	a9 = mu
	goto am
an:
	if a9 == 0 {
		b1 = a8
		b2 = o
		goto h
	}
	mx = *(*int32)(unsafe.Add(a, _consts[33]))
	b8 = base.B2i32(mx != a9)
	goto ao
ap:
	if b8 != 0 {
		ch = a9
		hZ = b8
		ab = a8
		goto aw
	}
	e5 = p + 32
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	hI = e6 & 8
	if hI != 0 {
		jk = p
		fH = e6
		fI = z
		fJ = hI
		fK = e5
		fL = w
		fM = v
		goto bb
	}
	hJ = e6 | 8
	*(*uint16)(unsafe.Add(a, uint32(e5))) = uint16(hJ)
	b9 = hJ
	ca = base.B2i32(z == 2)
	cb = 0
	goto aq
ar:
	hK = mz
	goto as
at:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(u == 2) != 0 {
		goto ep
	}
	fb = b9
eq:
	nd = m.G1
	if nd != 0 {
		goto er
	}
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	hX = fb << 4 & 16
	hY = ne
es:
	fc = hY
	cg = hX
	goto au
ep:
	e7 = 0
	mB = m.G1
	if mB == 2 {
		goto et
	}
	aA = z
	cd = 25194067
	hL = e7
	hM = e7
eu:
	mK = m.G1
	if mK == 2 {
		goto ev
	}
	e8 = e7
ew:
	mR = m.G1
	if mR == 0 {
		goto ex
	}
	ba = hL
	am = hM
ey:
	mT = m.G1
	if mT == 0 {
		goto ez
	}
	mU = m.G1
	hO = 0
	if base.B2i32(mU == hO)|base.B2i32(e8 == hO) != 0 {
		goto eA
	}
eB:
	mW = m.G1
	if mW != 0 {
		goto eC
	}
	hP = base.B2i32(aA != 2)
eD:
	ce = hP
v:
	mX = m.G1
	if mX == 0 {
		goto eE
	}
	hQ = ce
eF:
	mY = m.G1
	if mY == 0 {
		goto eG
	}
	e9 = aA
	fa = cd
eH:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e8 == 1) != 0 {
		goto eI
	}
eJ:
	m2 = m.G1
	if m2 == 0 {
		goto eK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nc = m.G1
	if nc == 1 {
		d = p
		e = b9
		f = z
		g = ca
		h = cb
		i = o
		j = w
		k = v
		l = t
		n = 2
		goto a
	}
	fb = hW
	goto eq
et:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 16
	mF = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(cc)))
	mH = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aA = mG
	cd = mH
	hL = mJ
	hM = mI
	goto eu
x:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = hV
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = hS
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = hU
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 16
	hW = 0
	goto w
ev:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	e8 = mQ
	goto ew
ex:
	mS = m.G0
	hN = mS - 32
	m.G0 = hN
	ba = 1
	am = hN
	goto ey
ez:
	switch aA {
	case 0:
		goto eL
	default:
	case 6:
		ce = ba
		goto v
	}
	hQ = ba
	goto eF
eL:
	ce = 0
	goto v
eA:
	m.StepsLeft = b - 1
	Fn5117(m, 27770480, am)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		hS = aA
		hT = cd
		hU = ba
		hV = 0
		goto x
	}
	goto eB
eC:
	hP = ba
	goto eD
eE:
	m.G0 = am + 32
	hW = ce
	goto w
eG:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = aA
	mZ = *(*int32)(unsafe.Add(a, _consts[22]))
	e9 = mZ
	fa = am + 16
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn5099(m, e9, 27770480, fa)
	a = m.M
	b = m.StepsLeft
	hR = 1
	m1 = m.G1
	if m1 == hR {
		hS = e9
		hT = fa
		hU = hQ
		hV = hR
		goto x
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	hX = cb
	hY = fb
	goto es
av:
	ng = cg | fc&65519
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(ng)
	J = cg
	D = o
	goto b
ax:
	ni = *(*int32)(unsafe.Add(a, _consts[34]))
	ci = base.B2i32(ni != ch)
	goto ay
az:
	if ci != 0 {
		cC = ch
		x = z
		ix = ci
		goto aI
	}
	fd = p + 32
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	fe = nk & 128
	if fe != 0 {
		jl = p
		fN = fd
		fO = z
		fP = fe
		fQ = ab
		fR = w
		fS = v
		goto bh
	}
	aB = fd
	ff = fe
	goto aA
aB:
	fg = 0
	nm = m.G1
	if nm == 2 {
		goto eM
	}
	S = z
	h0 = fg
	h1 = fg
eN:
	nu = m.G1
	if nu == 2 {
		goto eO
	}
	bb = fg
eP:
	nB = m.G1
	if nB == 0 {
		goto eQ
	}
	cj = h0
	aC = h1
eR:
	nD = m.G1
	if nD == 0 {
		goto eS
	}
	bc = cj
eT:
	nG = m.G1
	if bc != 0 {
		goto eU
	}
	h3 = 1
eV:
	if h3 != 0 {
		goto eW
	}
	bd = bc
eX:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bb == 1) != 0 {
		goto eY
	}
	fj = S
eZ:
	nO = m.G1
	if nO == 0 {
		goto e0
	}
	ck = fj
e1:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(bb == 2) != 0 {
		goto e2
	}
	h7 = ck
e3:
	nS = m.G1
	if nS == 0 {
		goto e4
	}
	h8 = h7
e5:
	cl = h8
	h9 = bd
e6:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(bb == 3) != 0 {
		goto e7
	}
	ia = cl
e8:
	nX = m.G1
	if nX == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n7 = m.G1
	if n7 == 1 {
		d = p
		e = aB
		f = z
		g = ff
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 3
		goto a
	}
	fl = ib
	goto aC
eM:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 12
	nq = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(fh)))
	ns = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	S = nr
	h0 = nt
	h1 = ns
	goto eN
i:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = co
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cm
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = aC
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 12
	ib = 0
	goto y
eO:
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx - 4
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	bb = nA
	goto eP
eQ:
	nC = m.G0
	h2 = nC - 16
	m.G0 = h2
	cj = base.B2i32(S == 0)
	aC = h2
	goto eR
eS:
	if cj != 0 {
		goto z
	}
	if S&3 != 0 {
		goto z
	}
	nE = *(*int32)(unsafe.Add(a, uint32(S)))
	if nE&31 == 5 {
		cl = S
		h9 = cj
		goto e6
	}
z:
	nF = *(*int32)(unsafe.Add(a, _consts[35]))
	bc = nF
	goto eT
eU:
	h3 = nG
	goto eV
eW:
	nH = m.G1
	h4 = 0
	if base.B2i32(nH == h4)|base.B2i32(bb == h4) != 0 {
		goto fa
	}
	fi = bc
fb:
	nK = m.G1
	if nK == 0 {
		goto fc
	}
fd:
	bd = fi
	goto eX
fa:
	m.StepsLeft = b - 1
	nI = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		cm = S
		cn = bc
		co = 0
		goto i
	}
	fi = nI
	goto fb
fc:
	*(*int32)(unsafe.Add(a, _consts[35])) = fi
	goto fd
eY:
	h5 = 0
	m.StepsLeft = b - 1
	nM = Fn11096(m, S, bd, h5, h5, S)
	a = m.M
	b = m.StepsLeft
	h6 = 1
	nN = m.G1
	if nN == h6 {
		cm = S
		cn = bd
		co = h6
		goto i
	}
	fj = nM
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fj
	ck = aC + 12
	goto e1
e2:
	m.StepsLeft = b - 1
	nQ = Fn9649(m, ck)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		cm = ck
		cn = bd
		co = 2
		goto i
	}
	h7 = nQ
	goto e3
e4:
	nT = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	h8 = nT
	goto e5
e7:
	m.StepsLeft = b - 1
	nV = Fn5460(m, cl)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		cm = cl
		cn = h9
		co = 3
		goto i
	}
	ia = nV
	goto e8
e9:
	m.G0 = aC + 16
	ib = ia
	goto y
aD:
	ic = o + 56
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = ic
	*(*int32)(unsafe.Add(a, uint32(ic))) = fl
	id = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = id
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	ie = n9 | 128
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(ie)
	cp = id
	fm = ie
	goto aE
aF:
	cq = 0
	ob = m.G1
	if ob == 2 {
		goto fe
	}
	be = cp
	ig = cq
	ih = cq
	cs = cq
ff:
	ok = m.G1
	if ok == 2 {
		goto fg
	}
	aD = cq
fh:
	or = m.G1
	if or == 0 {
		goto fi
	}
	cu = ig
	aE = ih
fj:
	ot = m.G1
	ii = 0
	if base.B2i32(ot == ii)|base.B2i32(aD == ii) != 0 {
		goto fk
	}
	ij = cu
fl:
	ow = m.G1
	ox = m.G1
	if ox != 0 {
		goto fm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	oy = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = 127
	im = int32(uint32(oy)>>22) & il
	cv = im
	aF = ik
	in = base.B2i32(im != il)
fn:
	if in != 0 {
		goto fo
	}
	io = 1
fp:
	if io != 0 {
		goto fq
	}
	fn = cv
fr:
	oC = m.G1
	if oC == 0 {
		goto fs
	}
	cw = fn
ft:
	oF = m.G1
	if oF == 0 {
		goto fu
	}
	cx = cw
fv:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(aD == 2) != 0 {
		goto fw
	}
	ir = cx
fx:
	oK = m.G1
	if oK == 0 {
		goto fy
	}
	cy = ir
	cz = aF
fz:
	oL = m.G1
	if cz != 0 {
		goto fA
	}
	it = 1
fB:
	if it != 0 {
		goto fC
	}
	fo = cy
fD:
	oP = m.G1
	if oP == 0 {
		goto fE
	}
	iv = fo
	fp = cz
fF:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(aD == 4) != 0 {
		goto fG
	}
fH:
	oS = m.G1
	if oS == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	o2 = m.G1
	if o2 == 1 {
		d = p
		e = aB
		f = cp
		g = fm
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 4
		goto a
	}
	cB = iw
	goto aG
fe:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 16
	of = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(cr)))
	oh = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	oj = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	be = og
	ig = oj
	ih = oh
	cs = oi
	goto ff
d:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = bh
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = be
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = bg
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 16
	iw = 0
	goto A
fg:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	aD = oq
	goto fh
fi:
	os = m.G0
	ct = os - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = be
	cu = ct + 12
	aE = ct
	goto fj
fk:
	m.StepsLeft = b - 1
	ou = Fn9649(m, cu)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		bf = cu
		bg = cs
		bh = 0
		goto d
	}
	ij = ou
	goto fl
fm:
	cv = ij
	aF = cs
	in = cs
	goto fn
fo:
	io = ow
	goto fp
fq:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(aD == 1) != 0 {
		goto fJ
	}
	iq = cv
fK:
	fn = iq
	goto fr
fJ:
	m.StepsLeft = b - 1
	oA = Fn4623(m, aF)
	a = m.M
	b = m.StepsLeft
	ip = 1
	oB = m.G1
	if oB == ip {
		bf = cv
		bg = aF
		bh = ip
		goto d
	}
	iq = oA
	goto fK
fs:
	m.StepsLeft = b - 1
	oD = Fn4630(m, fn)
	a = m.M
	b = m.StepsLeft
	oE = *(*int32)(unsafe.Add(a, uint32(oD+12)))
	cw = base.B2i32(2 <= oE)
	goto ft
fu:
	if cw != 0 {
		iv = cw
		fp = aF
		goto fF
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cx = oG
	goto fv
fw:
	m.StepsLeft = b - 1
	oI = Fn9657(m, cx)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		bf = cx
		bg = aF
		bh = 2
		goto d
	}
	ir = oI
	goto fx
fy:
	is = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cy = is
	cz = base.B2i32(is != be)
	goto fz
fA:
	it = oL
	goto fB
fC:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(aD == 3) != 0 {
		goto fL
	}
	iu = cy
fM:
	fo = iu
	goto fD
fL:
	m.StepsLeft = b - 1
	oN = Fn9594(m, be)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		bf = cy
		bg = cz
		bh = 3
		goto d
	}
	iu = oN
	goto fM
fE:
	m.G0 = aE + 16
	iw = fo
	goto A
fG:
	m.StepsLeft = b - 1
	Fn9552(m, fp)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		bf = iv
		bg = fp
		bh = 4
		goto d
	}
	goto fH
fI:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(cB+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+92))) = cB
	J = ab
	D = o
	goto b
aJ:
	o5 = *(*int32)(unsafe.Add(a, _consts[36]))
	cD = base.B2i32(o5 != cC)
	goto aK
aL:
	if cD != 0 {
		cI = cC
		goto aQ
	}
	cE = base.B2i32(x&1 == 0)
	goto aM
aN:
	o8 = m.G1
	if base.B2i32(o8 == 0)|base.B2i32(u == 5) != 0 {
		goto fN
	}
	iD = cE
fO:
	cG = iD
	goto aO
fN:
	o9 = m.G1
	if o9 == 2 {
		goto fP
	}
	cF = x
fQ:
	pg = m.G1
	ph = m.G1
	if ph == 2 {
		goto fR
	}
	iy = 0
fS:
	if base.B2i32(pg == 0)|base.B2i32(iy == 0) != 0 {
		goto fT
	}
	iA = cF
fU:
	pq = m.G1
	if pq == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pB = m.G1
	if pB == 1 {
		d = p
		e = cE
		f = x
		g = cD
		h = ab
		i = o
		j = w
		k = v
		l = t
		n = 5
		goto a
	}
	iD = iC
	goto fO
fP:
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc - 4
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	cF = pf
	goto fQ
fW:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = iz
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	iB = 4
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + iB
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(px))) = cF
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA + iB
	iC = 0
	goto B
fR:
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk - 4
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	iy = pn
	goto fS
fT:
	iz = 0
	m.StepsLeft = b - 1
	po = Fn7510(m, cF, iz)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		goto fW
	}
	iA = po
	goto fU
fV:
	iC = iA
	goto B
aP:
	fq = p + 32
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	iE = cH & 4
	if iE != 0 {
		jm = p
		fT = cG
		fU = fq
		fV = iE
		fW = cH
		fX = w
		fY = v
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(p+52))) = cG
	pD = cH | 4
	*(*uint16)(unsafe.Add(a, uint32(fq))) = uint16(pD)
	J = cH
	D = o
	goto b
aR:
	pF = *(*int32)(unsafe.Add(a, _consts[37]))
	cJ = base.B2i32(pF != cI)
	goto aS
aT:
	if cJ != 0 {
		L = cI
		iX = cJ
		ao = ab
		goto a0
	}
	iF = 32
	fr = p + iF
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	iG = fs & iF
	if iG != 0 {
		jn = p
		fZ = fs
		f0 = x
		f1 = iG
		f2 = fr
		f3 = w
		f4 = v
		goto bt
	}
	iH = fs | 32
	*(*uint16)(unsafe.Add(a, uint32(fr))) = uint16(iH)
	cK = iH
	cL = base.B2i32(x == 2)
	cM = 0
	goto aU
aV:
	iI = pH
	goto aW
aX:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(u == 6) != 0 {
		goto fX
	}
	fx = cK
fY:
	ql = m.G1
	if ql != 0 {
		goto fZ
	}
	qm = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	iV = fx << 6 & 64
	iW = qm
f0:
	fy = iW
	cR = iV
	goto aY
fX:
	ft = 0
	pJ = m.G1
	if pJ == 2 {
		goto f1
	}
	aG = x
	cO = 25194083
	iJ = ft
	iK = ft
f2:
	pS = m.G1
	if pS == 2 {
		goto f3
	}
	fu = ft
f4:
	pZ = m.G1
	if pZ == 0 {
		goto f5
	}
	bi = iJ
	an = iK
f6:
	p1 = m.G1
	if p1 == 0 {
		goto f7
	}
	p2 = m.G1
	iM = 0
	if base.B2i32(p2 == iM)|base.B2i32(fu == iM) != 0 {
		goto f8
	}
f9:
	p4 = m.G1
	if p4 != 0 {
		goto ga
	}
	iN = base.B2i32(aG != 2)
gb:
	cP = iN
C:
	p5 = m.G1
	if p5 == 0 {
		goto gc
	}
	iO = cP
gd:
	p6 = m.G1
	if p6 == 0 {
		goto ge
	}
	fv = aG
	fw = cO
gf:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(fu == 1) != 0 {
		goto gg
	}
gh:
	qa = m.G1
	if qa == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qk = m.G1
	if qk == 1 {
		d = p
		e = cK
		f = x
		g = cL
		h = cM
		i = o
		j = w
		k = v
		l = t
		n = 6
		goto a
	}
	fx = iU
	goto fY
f1:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 16
	pN = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(cN)))
	pP = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aG = pO
	cO = pP
	iJ = pR
	iK = pQ
	goto f2
E:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = iT
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = iQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = iR
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = iS
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 16
	iU = 0
	goto D
f3:
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV - 4
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	fu = pY
	goto f4
f5:
	p0 = m.G0
	iL = p0 - 32
	m.G0 = iL
	bi = 1
	an = iL
	goto f6
f7:
	switch aG {
	case 0:
		goto gj
	default:
	case 6:
		cP = bi
		goto C
	}
	iO = bi
	goto gd
gj:
	cP = 0
	goto C
f8:
	m.StepsLeft = b - 1
	Fn5117(m, 27770480, an)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		iQ = aG
		iR = cO
		iS = bi
		iT = 0
		goto E
	}
	goto f9
ga:
	iN = bi
	goto gb
gc:
	m.G0 = an + 32
	iU = cP
	goto D
ge:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = aG
	p7 = *(*int32)(unsafe.Add(a, _consts[22]))
	fv = p7
	fw = an + 16
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn5099(m, fv, 27770480, fw)
	a = m.M
	b = m.StepsLeft
	iP = 1
	p9 = m.G1
	if p9 == iP {
		iQ = fv
		iR = fw
		iS = iO
		iT = iP
		goto E
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	iV = cM
	iW = fx
	goto f0
aZ:
	qo = cR | fy&65471
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(qo)
	J = cR
	D = o
	goto b
a1:
	qq = *(*int32)(unsafe.Add(a, _consts[38]))
	iY = base.B2i32(qq != L)
	if iY == 0 {
		goto gk
	}
	qr = *(*int32)(unsafe.Add(a, _consts[39]))
	iZ = base.B2i32(qr != L)
	if iZ == 0 {
		goto gl
	}
	qs = *(*int32)(unsafe.Add(a, _consts[40]))
	i0 = base.B2i32(qs != L)
	if i0 == 0 {
		goto gm
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[41]))
	qt = base.B2i32(i1 == L)
	if i1 == L {
		jo = p
		f5 = L
		f6 = x
		f7 = qt
		f8 = ao
		f9 = o
		ga = u
		gb = w
		gc = v
		gd = t
		goto bz
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[42]))
	qu = base.B2i32(i2 == L)
	if i2 == L {
		jp = p
		ge = L
		gf = x
		gg = qu
		gh = ao
		gi = o
		gj = u
		gk = w
		gl = v
		gm = t
		goto bF
	}
	if L != 3617 {
		goto gn
	}
	fz = p + 32
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	i3 = fA & 8192
	if i3 != 0 {
		jq = p
		gn = fA
		gp = x
		gq = i3
		gr = fz
		gs = o
		gt = u
		gu = w
		gv = v
		gw = t
		goto bL
	}
	i4 = fA | 8192
	*(*uint16)(unsafe.Add(a, uint32(fz))) = uint16(i4)
	cS = i4
	cT = base.B2i32(x == 2)
	cU = 0
	goto a2
gk:
	c7 = p
	bq = 1
	c8 = x
	c9 = iY
	da = ao
	br = o
	db = u
	dc = w
	dd = v
	de = t
	goto n
gl:
	c7 = p
	bq = 3
	c8 = x
	c9 = iZ
	da = ao
	br = o
	db = u
	dc = w
	dd = v
	de = t
	goto n
gm:
	c7 = p
	bq = 5
	c8 = x
	c9 = i0
	da = ao
	br = o
	db = u
	dc = w
	dd = v
	de = t
	goto n
gn:
	b1 = 1
	b2 = o
	goto h
a3:
	i5 = qv
	goto a4
a5:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(u == 7) != 0 {
		goto gp
	}
	fF = cS
gq:
	q9 = m.G1
	if q9 != 0 {
		goto gr
	}
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(p+32))))
	ji = fF << 12 & 4096
	jj = ra
gs:
	fG = jj
	cZ = ji
	goto a6
gp:
	fB = 0
	qx = m.G1
	if qx == 2 {
		goto gt
	}
	aH = x
	cW = 25228762
	i6 = fB
	i7 = fB
gu:
	qG = m.G1
	if qG == 2 {
		goto gv
	}
	fC = fB
gw:
	qN = m.G1
	if qN == 0 {
		goto gx
	}
	bj = i6
	ap = i7
gy:
	qP = m.G1
	if qP == 0 {
		goto gz
	}
	qQ = m.G1
	i9 = 0
	if base.B2i32(qQ == i9)|base.B2i32(fC == i9) != 0 {
		goto gA
	}
gB:
	qS = m.G1
	if qS != 0 {
		goto gC
	}
	ja = base.B2i32(aH != 2)
gD:
	cX = ja
F:
	qT = m.G1
	if qT == 0 {
		goto gE
	}
	jb = cX
gF:
	qU = m.G1
	if qU == 0 {
		goto gG
	}
	fD = aH
	fE = cW
gH:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(fC == 1) != 0 {
		goto gI
	}
gJ:
	qY = m.G1
	if qY == 0 {
		goto gK
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q8 = m.G1
	if q8 == 1 {
		d = p
		e = cS
		f = x
		g = cT
		h = cU
		i = o
		j = w
		k = v
		l = t
		n = 7
		goto a
	}
	fF = jh
	goto gq
gt:
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA - 16
	qB = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(qB)))
	qC = *(*int32)(unsafe.Add(a, uint32(cV)))
	qD = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aH = qC
	cW = qD
	i6 = qF
	i7 = qE
	goto gu
H:
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = jg
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 + 4
	q4 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = jd
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = je
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = jf
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 16
	jh = 0
	goto G
gv:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 4
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	fC = qM
	goto gw
gx:
	qO = m.G0
	i8 = qO - 32
	m.G0 = i8
	bj = 1
	ap = i8
	goto gy
gz:
	switch aH {
	case 0:
		goto gL
	default:
	case 6:
		cX = bj
		goto F
	}
	jb = bj
	goto gF
gL:
	cX = 0
	goto F
gA:
	m.StepsLeft = b - 1
	Fn5117(m, 27770480, ap)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		jd = aH
		je = cW
		jf = bj
		jg = 0
		goto H
	}
	goto gB
gC:
	ja = bj
	goto gD
gE:
	m.G0 = ap + 32
	jh = cX
	goto G
gG:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = aH
	qV = *(*int32)(unsafe.Add(a, _consts[22]))
	fD = qV
	fE = ap + 16
	goto gH
gI:
	m.StepsLeft = b - 1
	Fn5099(m, fD, 27770480, fE)
	a = m.M
	b = m.StepsLeft
	jc = 1
	qX = m.G1
	if qX == jc {
		jd = fD
		je = fE
		jf = jb
		jg = jc
		goto H
	}
	goto gJ
gK:
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	ji = cU
	jj = fF
	goto gs
a7:
	rc = cZ | fG&61439
	*(*uint16)(unsafe.Add(a, uint32(p+32))) = uint16(rc)
	J = cZ
	D = o
	goto b
a8:
	m.StepsLeft = b - 1
	Fn5140(m, aI, 25248967)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		d = aI
		e = bk
		f = bl
		g = bm
		h = bn
		i = o
		j = bo
		k = bp
		l = t
		n = 8
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	rh = *(*int32)(unsafe.Add(a, _consts[22]))
	c0 = rh
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5099(m, c0, 25280731, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		d = c0
		e = fH
		f = fI
		g = fJ
		h = fK
		i = o
		j = fL
		k = fM
		l = t
		n = 9
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	rm = *(*int32)(unsafe.Add(a, _consts[22]))
	c1 = rm
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5099(m, c1, 25280806, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		d = c1
		e = fN
		f = fO
		g = fP
		h = fQ
		i = o
		j = fR
		k = fS
		l = t
		n = 10
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	rr = *(*int32)(unsafe.Add(a, _consts[22]))
	c2 = rr
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5099(m, c2, 25280868, 0)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == 1 {
		d = c2
		e = fT
		f = fU
		g = fV
		h = fW
		i = o
		j = fX
		k = fY
		l = t
		n = 11
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	rw = *(*int32)(unsafe.Add(a, _consts[22]))
	c3 = rw
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5099(m, c3, 25280770, 0)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		d = c3
		e = fZ
		f = f0
		g = f1
		h = f2
		i = o
		j = f3
		k = f4
		l = t
		n = 12
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	rB = *(*int32)(unsafe.Add(a, _consts[43]))
	c4 = rB
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5099(m, c4, 25267100, 0)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		d = c4
		e = f5
		f = f6
		g = f7
		h = f8
		i = f9
		j = gb
		k = gc
		l = gd
		n = 13
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	rG = *(*int32)(unsafe.Add(a, _consts[43]))
	c5 = rG
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5099(m, c5, 25267144, 0)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		d = c5
		e = ge
		f = gf
		g = gg
		h = gh
		i = gi
		j = gk
		k = gl
		l = gm
		n = 14
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	rL = *(*int32)(unsafe.Add(a, _consts[22]))
	c6 = rL
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5099(m, c6, 25280835, 0)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		d = c6
		e = gn
		f = gp
		g = gq
		h = gr
		i = gs
		j = gu
		k = gv
		l = gw
		n = 15
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(br)+60)) = bq
	goto bS
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	gx = base.B2i32(E == 0)
	goto bV
bW:
	if gx != 0 {
		goto I
	}
	if E&3 != 0 {
		goto I
	}
	rS = *(*int32)(unsafe.Add(a, uint32(E)))
	gz = rS & 31
gM:
	X = gz - 5
	A = gz
	goto bX
I:
	gy = base.I32_rotl(E, int32(31))
	if uint32(gy) <= 5 {
		goto gN
	}
gO:
	gz = E&1 | 20
	goto gM
gN:
	jt = int32(1) << (uint(gy) % 32) & 43
	if jt != 0 {
		bY = O
		aX = N
		bZ = E
		eN = jt
		aY = gy
		aZ = H
		a0 = q
		a1 = r
		goto s
	}
	goto gO
bY:
	switch X {
	case 0:
		ae = O
		R = N
		bN = E
		g8 = X
		af = A
		av = H
		goto dq
	default:
		bY = O
		aX = N
		bZ = E
		eN = X
		aY = A
		aZ = H
		a0 = q
		a1 = r
		goto s
	case 2:
		ac = O
		T = N
		P = E
		jB = X
		goto cD
	case 6:
		eP = O
		eQ = N
		b0 = E
		eR = X
		eS = A
		eT = H
		eU = q
		eV = r
		goto t
	case 15:
	case 16:
		hr = O
		eW = N
		hs = E
		lN = X
		ht = A
		lO = H
		lP = q
		lQ = r
		goto d9
	}
	df = c + 76
	goto bZ
b0:
	m.StepsLeft = b - 1
	rV = Fn10050(m, df)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		d = O
		e = N
		f = df
		g = X
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 16
		goto a
	}
	dg = rV
	goto b1
b2:
	rY = *(*int32)(unsafe.Add(a, _consts[44]))
	dh = base.B2i32(rY != dg)
	goto b3
b4:
	if dh != 0 {
		dk = O
		bs = N
		dl = dg
		goto b9
	}
	ju = O + 72
	r0 = *(*int32)(unsafe.Add(a, uint32(ju)))
	di = ju
	dj = r0
	goto b5
b6:
	m.StepsLeft = b - 1
	r2 = Fn8277(m, dj, N, 2)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		d = di
		e = N
		f = dj
		g = dh
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 17
		goto a
	}
	gA = r2
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(di))) = gA
	J = A
	D = c
	goto b
ca:
	r6 = *(*int32)(unsafe.Add(a, _consts[38]))
	dm = base.B2i32(r6 != dl)
	goto cb
cc:
	if dm != 0 {
		dp = dk
		bt = bs
		dq = dl
		goto ch
	}
	jv = dk + 68
	r8 = *(*int32)(unsafe.Add(a, uint32(jv)))
	dn = jv
	do = r8
	goto cd
ce:
	jw = 1
	m.StepsLeft = b - 1
	sa = Fn8277(m, do, bs, jw)
	a = m.M
	b = m.StepsLeft
	sb = m.G1
	if sb == jw {
		d = dn
		e = bs
		f = do
		g = dm
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 18
		goto a
	}
	gB = sa
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gB
	J = A
	D = c
	goto b
ci:
	se = *(*int32)(unsafe.Add(a, _consts[39]))
	dr = base.B2i32(se != dq)
	goto cj
ck:
	if dr != 0 {
		du = dp
		bu = bt
		gD = dq
		goto cp
	}
	jx = dp + 68
	sg = *(*int32)(unsafe.Add(a, uint32(jx)))
	ds = jx
	dt = sg
	goto cl
cm:
	m.StepsLeft = b - 1
	si = Fn8277(m, dt, bt, 3)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		d = ds
		e = bt
		f = dt
		g = dr
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 19
		goto a
	}
	gC = si
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(ds))) = gC
	J = A
	D = c
	goto b
cq:
	jy = *(*int32)(unsafe.Add(a, _consts[40]))
	dv = base.B2i32(jy != gD)
	dw = jy
	goto cr
cs:
	if dv != 0 {
		jA = du
		gF = bu
		gG = dv
		goto cx
	}
	jz = du + 68
	sn = *(*int32)(unsafe.Add(a, uint32(jz)))
	dx = jz
	dy = sn
	goto ct
cu:
	m.StepsLeft = b - 1
	sp = Fn8277(m, dy, bu, 5)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		d = dx
		e = bu
		f = dy
		g = dw
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 20
		goto a
	}
	gE = sp
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(dx))) = gE
	J = A
	D = c
	goto b
cy:
	st = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = st
	su = *(*int32)(unsafe.Add(a, _consts[22]))
	dz = su
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5099(m, dz, 25387856, c)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		d = dz
		e = gF
		f = gG
		g = dw
		h = A
		i = c
		j = H
		k = q
		l = r
		n = 21
		goto a
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	m.StepsLeft = b - 1
	jC = Fn4056(m, P, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(P)))
	if jD&8192 != 0 {
		goto gP
	}
	sz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	gH = sz
gQ:
	dA = base.B2i32(gH != 2)
	F = jC
	aJ = gH
	goto cF
gP:
	gH = int32(uint32(jD)>>15) & 127
	goto gQ
cG:
	if dA != 0 {
		C = ac
		B = T
		I = P
		aq = dA
		ar = aJ
		goto c
	}
	if F&255 != 14 {
		goto gR
	}
gS:
	gI = *(*int32)(unsafe.Add(a, _consts[45]))
	if gI&1 != 0 {
		goto gT
	}
	m.StepsLeft = b - 1
	sD = Fn10035(m, gI)
	a = m.M
	b = m.StepsLeft
	bv = sD
gU:
	jG = base.B2i32(bv != F)
	if bv != F {
		C = ac
		B = T
		I = P
		aq = jG
		ar = bv
		goto c
	}
	m.StepsLeft = b - 1
	sE = Fn4056(m, P, 1)
	a = m.M
	b = m.StepsLeft
	aK = ac + 80
	dB = sE
	gJ = jG
	dC = bv
	goto cH
gR:
	sB = base.B2i32(F == 0)
	if F == 0 {
		C = ac
		B = T
		I = P
		aq = sB
		ar = aJ
		goto c
	}
	jE = F & 3
	if jE != 0 {
		C = ac
		B = T
		I = P
		aq = jE
		ar = aJ
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(F)))
	sC = base.B2i32(jF&31 != 20)
	if jF&31 != 20 {
		C = ac
		B = T
		I = P
		aq = sC
		ar = aJ
		goto c
	}
	goto gS
gT:
	bv = gI<<8 | 14
	goto gU
cI:
	m.StepsLeft = b - 1
	sG = Fn8278(m, dB)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		d = aK
		e = T
		f = dB
		g = gJ
		h = F
		i = c
		j = dC
		k = q
		l = r
		n = 22
		goto a
	}
	dD = sG
	goto cJ
cK:
	sJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	dE = sJ
	goto cL
cM:
	m.StepsLeft = b - 1
	sL = Fn8277(m, dE, T, dD)
	a = m.M
	b = m.StepsLeft
	sM = m.G1
	if sM == 1 {
		d = aK
		e = T
		f = dD
		g = dE
		h = F
		i = c
		j = dC
		k = q
		l = r
		n = 23
		goto a
	}
	gK = sL
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	J = F
	D = c
	goto b
cP:
	gL = 0
	sP = m.G1
	if sP == 2 {
		goto gV
	}
	U = F
	jH = gL
	jI = gL
gW:
	sX = m.G1
	if sX == 2 {
		goto gX
	}
	bw = gL
gY:
	s4 = m.G1
	if s4 == 0 {
		goto gZ
	}
	dF = jH
	aL = jI
g0:
	s6 = m.G1
	if s6 == 0 {
		goto g1
	}
	bx = dF
g2:
	s9 = m.G1
	if bx != 0 {
		goto g3
	}
	jK = 1
g4:
	if jK != 0 {
		goto g5
	}
	by = bx
g6:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(bw == 1) != 0 {
		goto g7
	}
	gO = U
g8:
	th = m.G1
	if th == 0 {
		goto g9
	}
	dG = gO
ha:
	ti = m.G1
	if base.B2i32(ti == 0)|base.B2i32(bw == 2) != 0 {
		goto hb
	}
	jO = dG
hc:
	tl = m.G1
	if tl == 0 {
		goto hd
	}
	jP = jO
he:
	dH = jP
	jQ = by
hf:
	tn = m.G1
	if base.B2i32(tn == 0)|base.B2i32(bw == 3) != 0 {
		goto hg
	}
	jR = dH
hh:
	tq = m.G1
	if tq == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	tA = m.G1
	if tA == 1 {
		d = C
		e = B
		f = I
		g = aq
		h = F
		i = c
		j = ar
		k = q
		l = r
		n = 24
		goto a
	}
	gQ = jS
	goto cQ
gV:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 12
	sT = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(gM)))
	sV = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	U = sU
	jH = sW
	jI = sV
	goto gW
j:
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = dK
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 4
	tw = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = dI
	*(*int32)(unsafe.Add(a, uint32(gP)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(gP)+8)) = aL
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz + 12
	jS = 0
	goto J
gX:
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 - 4
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	bw = s3
	goto gY
gZ:
	s5 = m.G0
	jJ = s5 - 16
	m.G0 = jJ
	dF = base.B2i32(U == 0)
	aL = jJ
	goto g0
g1:
	if dF != 0 {
		goto K
	}
	if U&3 != 0 {
		goto K
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if s7&31 == 5 {
		dH = U
		jQ = dF
		goto hf
	}
K:
	s8 = *(*int32)(unsafe.Add(a, _consts[35]))
	bx = s8
	goto g2
g3:
	jK = s9
	goto g4
g5:
	ta = m.G1
	jL = 0
	if base.B2i32(ta == jL)|base.B2i32(bw == jL) != 0 {
		goto hj
	}
	gN = bx
hk:
	td = m.G1
	if td == 0 {
		goto hl
	}
hm:
	by = gN
	goto g6
hj:
	m.StepsLeft = b - 1
	tb = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	tc = m.G1
	if tc == 1 {
		dI = U
		dJ = bx
		dK = 0
		goto j
	}
	gN = tb
	goto hk
hl:
	*(*int32)(unsafe.Add(a, _consts[35])) = gN
	goto hm
g7:
	jM = 0
	m.StepsLeft = b - 1
	tf = Fn11096(m, U, by, jM, jM, U)
	a = m.M
	b = m.StepsLeft
	jN = 1
	tg = m.G1
	if tg == jN {
		dI = U
		dJ = by
		dK = jN
		goto j
	}
	gO = tf
	goto g8
g9:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = gO
	dG = aL + 12
	goto ha
hb:
	m.StepsLeft = b - 1
	tj = Fn9649(m, dG)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		dI = dG
		dJ = by
		dK = 2
		goto j
	}
	jO = tj
	goto hc
hd:
	tm = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	jP = tm
	goto he
hg:
	m.StepsLeft = b - 1
	to = Fn5460(m, dH)
	a = m.M
	b = m.StepsLeft
	tp = m.G1
	if tp == 1 {
		dI = dH
		dJ = jQ
		dK = 3
		goto j
	}
	jR = to
	goto hh
hi:
	m.G0 = aL + 16
	jS = jR
	goto J
cR:
	jT = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jT
	*(*int32)(unsafe.Add(a, uint32(jT))) = gQ
	m.StepsLeft = b - 1
	gR = Fn4056(m, I, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gR
	dL = base.B2i32(gR == 2)
	Q = gR
	Y = 134217729
	goto cS
cT:
	if dL != 0 {
		d0 = dL
		d1 = Q
		Z = Y
		goto o
	}
	dM = base.B2i32(Q == 0)
	goto cU
cV:
	if dM != 0 {
		bF = dM
		aM = Q
		bG = Y
		goto p
	}
	jU = Q & 3
	if jU != 0 {
		bF = jU
		aM = Q
		bG = Y
		goto p
	}
	jV = *(*int32)(unsafe.Add(a, uint32(Q)))
	tE = base.B2i32(jV&31 != 5)
	if jV&31 != 5 {
		bF = tE
		aM = Q
		bG = Y
		goto p
	}
	dN = c + 68
	goto cW
cX:
	dO = 0
	tG = m.G1
	if tG == 2 {
		goto hn
	}
	bz = dN
	jW = dO
	jX = dO
ho:
	tO = m.G1
	if tO == 2 {
		goto hp
	}
	bA = dO
hq:
	tV = m.G1
	if tV == 0 {
		goto hr
	}
	as = jW
	j0 = dO
	bB = jX
hs:
	tX = m.G1
	if tX == 0 {
		goto ht
	}
hu:
	tZ = m.G1
	j1 = 0
	if base.B2i32(tZ == j1)|base.B2i32(bA == j1) != 0 {
		goto hv
	}
	gT = as
hw:
	t2 = m.G1
	if t2 == 0 {
		goto hx
	}
hy:
	dP = gT
hz:
	t3 = m.G1
	if t3 != 0 {
		goto hA
	}
	bC = bB + 12
hB:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(bA == 1) != 0 {
		goto hC
	}
	dQ = dP
hD:
	t7 = m.G1
	if t7 == 0 {
		goto hE
	}
	dR = dQ
hF:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(bA == 2) != 0 {
		goto hG
	}
hH:
	ub = m.G1
	if ub == 0 {
		goto hI
	}
	gU = dR
hJ:
	uc = m.G1
	if uc == 0 {
		goto hK
	}
	gV = gU
hL:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(bA == 3) != 0 {
		goto hM
	}
hN:
	uf = m.G1
	if uf == 0 {
		goto hO
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	up = m.G1
	if up == 1 {
		d = C
		e = B
		f = I
		g = dN
		h = Q
		i = c
		j = Y
		k = q
		l = r
		n = 25
		goto a
	}
	dV = j4
	goto cY
hn:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 12
	tK = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = *(*int32)(unsafe.Add(a, uint32(gS)))
	tM = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	bz = tL
	jW = tM
	jX = tN
	goto ho
k:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = dU
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + 4
	ul = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = dS
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(gW)+8)) = bB
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo + 12
	j4 = 0
	goto L
hp:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	bA = tU
	goto hq
hr:
	tW = m.G0
	jY = tW - 16
	m.G0 = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	as = jZ
	j0 = base.B2i32(jZ == 0)
	bB = jY
	goto hs
ht:
	if j0 != 0 {
		goto M
	}
	if as&3 != 0 {
		goto M
	}
	tY = *(*int32)(unsafe.Add(a, uint32(as)))
	if tY&31 == 5 {
		dP = as
		goto hz
	}
M:
	goto hu
hv:
	m.StepsLeft = b - 1
	t0 = Fn7699(m, as, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	t1 = m.G1
	if t1 == 1 {
		dS = bz
		dT = as
		dU = 0
		goto k
	}
	gT = t0
	goto hw
hx:
	*(*int32)(unsafe.Add(a, uint32(bz))) = gT
	goto hy
hA:
	bC = bz
	goto hB
hC:
	m.StepsLeft = b - 1
	t5 = Fn9659(m, dP, bC)
	a = m.M
	b = m.StepsLeft
	j2 = 1
	t6 = m.G1
	if t6 == j2 {
		dS = bC
		dT = dP
		dU = j2
		goto k
	}
	dQ = t5
	goto hD
hE:
	if dQ != 0 {
		gU = dQ
		goto hJ
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[22]))
	t8 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if t8 != 0 {
		gV = j3
		goto hL
	}
	dR = j3
	goto hF
hG:
	m.StepsLeft = b - 1
	Fn5099(m, dR, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.G1
	if ua == 1 {
		dS = bC
		dT = dR
		dU = 2
		goto k
	}
	goto hH
hI:
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	m.G0 = bB + 16
	j4 = gU
	goto L
hM:
	m.StepsLeft = b - 1
	Fn5099(m, gV, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		dS = bC
		dT = gV
		dU = 3
		goto k
	}
	goto hN
hO:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	ur = m.G1
	if ur == 2 {
		goto hP
	}
	dW = dV
hQ:
	uy = m.G1
	uz = m.G1
	if uz == 2 {
		goto hR
	}
	j5 = 0
hS:
	if base.B2i32(uy == 0)|base.B2i32(j5 == 0) != 0 {
		goto hT
	}
	bD = dW
hU:
	uI = m.G1
	if uI == 0 {
		goto hV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	uU = m.G1
	if uU == 1 {
		d = C
		e = B
		f = I
		g = dV
		h = Q
		i = c
		j = Y
		k = q
		l = r
		n = 26
		goto a
	}
	ad = j8
	goto c0
hP:
	us = m.G2
	ut = m.G2
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(us))) = uu - 4
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	dW = ux
	goto hQ
hW:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = 0
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	j7 = 4
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + j7
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = dW
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + j7
	j8 = 0
	goto N
hR:
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC - 4
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	j5 = uF
	goto hS
hT:
	m.StepsLeft = b - 1
	uG = Fn6391(m, dW)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		goto hW
	}
	bD = uG
	goto hU
hV:
	j6 = bD << 4
	uJ = *(*int32)(unsafe.Add(a, uint32(bD&3<<2)+uint32(_consts[46])))
	j8 = uJ | (j6&16384 | (int32(uint32(bD)>>6)&1 | j6&32768 | bD<<5&4096))
	goto N
c1:
	j9 = 0
	ka = base.B2i32(ad+1073741824 < j9)
	if ka != j9 {
		dX = ka
		goto c2
	}
	kb = 1
	kc = ad << (uint(kb) % 32)
	d0 = kc
	d1 = ad
	Z = kc | kb
	goto o
c3:
	gX = 0
	uX = m.G1
	if uX == 2 {
		goto hX
	}
	bE = ad
	kd = gX
	ke = gX
hY:
	u5 = m.G1
	if u5 == 2 {
		goto hZ
	}
	kf = gX
h0:
	vc = m.G1
	if vc == 0 {
		goto h1
	}
	dY = kd
	dZ = ke
h2:
	ve = m.G1
	kh = 0
	if base.B2i32(ve == kh)|base.B2i32(kf == kh) != 0 {
		goto h3
	}
	at = dY
h4:
	vh = m.G1
	if vh == 0 {
		goto h5
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	vs = m.G1
	if vs == 1 {
		d = C
		e = B
		f = I
		g = dX
		h = ad
		i = c
		j = Y
		k = q
		l = r
		n = 27
		goto a
	}
	g2 = kl
	goto c4
hX:
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 - 12
	u1 = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(u1)))
	u2 = *(*int32)(unsafe.Add(a, uint32(gY)))
	u3 = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	bE = u2
	kd = u3
	ke = u4
	goto hY
h6:
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vk))) = 0
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 4
	vo = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = bE
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(g1)+8)) = dZ
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 12
	kl = 0
	goto O
hZ:
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 - 4
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	kf = vb
	goto h0
h1:
	kg = bE >> 31
	vd = *(*int32)(unsafe.Add(a, _consts[47]))
	dY = vd
	dZ = kg ^ bE - kg
	goto h2
h3:
	gZ = 1
	m.StepsLeft = b - 1
	vf = Fn4236(m, dY, gZ, gZ)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == gZ {
		goto h6
	}
	at = vf
	goto h4
h5:
	g0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if g0&16384 != 0 {
		goto h7
	}
	vi = *(*int32)(unsafe.Add(a, uint32(at+16)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = dZ
	kj = g0
	kk = 1
h8:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = kk
	if bE < 0 {
		goto h9
	}
ia:
	kl = at
	goto O
h7:
	ki = g0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(at))) = ki
	kj = ki
	kk = dZ
	goto h8
h9:
	*(*int32)(unsafe.Add(a, uint32(at))) = kj & -8193
	goto ia
c5:
	m.StepsLeft = b - 1
	vv = Fn7704(m, aM)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		d = C
		e = B
		f = I
		g = bF
		h = aM
		i = c
		j = bG
		k = q
		l = r
		n = 28
		goto a
	}
	km = vv
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	kn = 2
	m.StepsLeft = b - 1
	ko = Fn4056(m, I, kn)
	a = m.M
	b = m.StepsLeft
	d2 = ko
	bH = base.B2i32(ko == kn)
	d3 = 841
	goto c8
c9:
	kp = vy
	goto da
db:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(s == 29) != 0 {
		goto ib
	}
	kq = d3
ic:
	au = kq
	goto dc
ib:
	m.StepsLeft = b - 1
	vA = Fn7704(m, d2)
	a = m.M
	b = m.StepsLeft
	vB = m.G1
	if vB == 1 {
		d = C
		e = B
		f = d2
		g = bH
		h = d3
		i = c
		j = Z
		k = q
		l = r
		n = 29
		goto a
	}
	kq = vA
	goto ic
dd:
	vD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d4 = vD
	goto de
df:
	d5 = 0
	vF = m.G1
	if vF == 2 {
		goto id
	}
	bI = d4
	kr = d5
	ks = d5
	d7 = d5
ie:
	vO = m.G1
	if vO == 2 {
		goto ig
	}
	aN = d5
ih:
	vV = m.G1
	if vV == 0 {
		goto ii
	}
	d9 = kr
	aO = ks
ij:
	vX = m.G1
	kt = 0
	if base.B2i32(vX == kt)|base.B2i32(aN == kt) != 0 {
		goto ik
	}
	ku = d9
il:
	v0 = m.G1
	v1 = m.G1
	if v1 != 0 {
		goto im
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = 127
	kx = int32(uint32(v2)>>22) & kw
	ea = kx
	aP = kv
	ky = base.B2i32(kx != kw)
in:
	if ky != 0 {
		goto io
	}
	kz = 1
ip:
	if kz != 0 {
		goto iq
	}
	g3 = ea
ir:
	v6 = m.G1
	if v6 == 0 {
		goto is
	}
	eb = g3
it:
	v9 = m.G1
	if v9 == 0 {
		goto iu
	}
	ec = eb
iv:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(aN == 2) != 0 {
		goto iw
	}
	kC = ec
ix:
	we = m.G1
	if we == 0 {
		goto iy
	}
	ed = kC
	ee = aP
iz:
	wf = m.G1
	if ee != 0 {
		goto iA
	}
	kE = 1
iB:
	if kE != 0 {
		goto iC
	}
	g4 = ed
iD:
	wj = m.G1
	if wj == 0 {
		goto iE
	}
	kG = g4
	g5 = ee
iF:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(aN == 4) != 0 {
		goto iG
	}
iH:
	wm = m.G1
	if wm == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ww = m.G1
	if ww == 1 {
		d = C
		e = B
		f = d4
		g = bH
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 30
		goto a
	}
	eg = kH
	goto dg
id:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 16
	vJ = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(d6)))
	vL = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	vM = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	vN = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	bI = vK
	kr = vN
	ks = vL
	d7 = vM
	goto ie
e:
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = bL
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + 4
	ws = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bI
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = bK
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 16
	kH = 0
	goto P
ig:
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR - 4
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	aN = vU
	goto ih
ii:
	vW = m.G0
	d8 = vW - 16
	m.G0 = d8
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = bI
	d9 = d8 + 12
	aO = d8
	goto ij
ik:
	m.StepsLeft = b - 1
	vY = Fn9649(m, d9)
	a = m.M
	b = m.StepsLeft
	vZ = m.G1
	if vZ == 1 {
		bJ = d9
		bK = d7
		bL = 0
		goto e
	}
	ku = vY
	goto il
im:
	ea = ku
	aP = d7
	ky = d7
	goto in
io:
	kz = v0
	goto ip
iq:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(aN == 1) != 0 {
		goto iJ
	}
	kB = ea
iK:
	g3 = kB
	goto ir
iJ:
	m.StepsLeft = b - 1
	v4 = Fn4623(m, aP)
	a = m.M
	b = m.StepsLeft
	kA = 1
	v5 = m.G1
	if v5 == kA {
		bJ = ea
		bK = aP
		bL = kA
		goto e
	}
	kB = v4
	goto iK
is:
	m.StepsLeft = b - 1
	v7 = Fn4630(m, g3)
	a = m.M
	b = m.StepsLeft
	v8 = *(*int32)(unsafe.Add(a, uint32(v7+12)))
	eb = base.B2i32(2 <= v8)
	goto it
iu:
	if eb != 0 {
		kG = eb
		g5 = aP
		goto iF
	}
	wa = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ec = wa
	goto iv
iw:
	m.StepsLeft = b - 1
	wc = Fn9657(m, ec)
	a = m.M
	b = m.StepsLeft
	wd = m.G1
	if wd == 1 {
		bJ = ec
		bK = aP
		bL = 2
		goto e
	}
	kC = wc
	goto ix
iy:
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ed = kD
	ee = base.B2i32(kD != bI)
	goto iz
iA:
	kE = wf
	goto iB
iC:
	wg = m.G1
	if base.B2i32(wg == 0)|base.B2i32(aN == 3) != 0 {
		goto iL
	}
	kF = ed
iM:
	g4 = kF
	goto iD
iL:
	m.StepsLeft = b - 1
	wh = Fn9594(m, bI)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		bJ = ed
		bK = ee
		bL = 3
		goto e
	}
	kF = wh
	goto iM
iE:
	m.G0 = aO + 16
	kH = g4
	goto P
iG:
	m.StepsLeft = b - 1
	Fn9552(m, g5)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		bJ = kG
		bK = g5
		bL = 4
		goto e
	}
	goto iH
iI:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	kI = eg + 4
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	wy = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = wy
	eh = c + 16
	g6 = kI
	goto di
dj:
	m.StepsLeft = b - 1
	wA = Fn4028(m, 4, eh)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		d = C
		e = B
		f = eh
		g = g6
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 31
		goto a
	}
	bM = wA
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = 0
	kJ = C + 76
	wD = *(*int32)(unsafe.Add(a, uint32(kJ)))
	ei = kJ
	ej = wD
	goto dm
dn:
	m.StepsLeft = b - 1
	wF = Fn8277(m, ej, B, bM)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		d = ei
		e = B
		f = bM
		g = ej
		h = au
		i = c
		j = Z
		k = q
		l = r
		n = 32
		goto a
	}
	g7 = wF
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(ei))) = g7
	J = au
	D = c
	goto b
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bN
	goto ds
dt:
	g9 = 0
	wK = m.G1
	if wK == 2 {
		goto iN
	}
	V = bN
	kK = g9
	kL = g9
iO:
	wS = m.G1
	if wS == 2 {
		goto iP
	}
	bO = g9
iQ:
	wZ = m.G1
	if wZ == 0 {
		goto iR
	}
	ek = kK
	aQ = kL
iS:
	w1 = m.G1
	if w1 == 0 {
		goto iT
	}
	bP = ek
iU:
	w4 = m.G1
	if bP != 0 {
		goto iV
	}
	kN = 1
iW:
	if kN != 0 {
		goto iX
	}
	bQ = bP
iY:
	w9 = m.G1
	if base.B2i32(w9 == 0)|base.B2i32(bO == 1) != 0 {
		goto iZ
	}
	hc = V
i0:
	xc = m.G1
	if xc == 0 {
		goto i1
	}
	el = hc
i2:
	xd = m.G1
	if base.B2i32(xd == 0)|base.B2i32(bO == 2) != 0 {
		goto i3
	}
	kR = el
i4:
	xg = m.G1
	if xg == 0 {
		goto i5
	}
	kS = kR
i6:
	em = kS
	kT = bQ
i7:
	xi = m.G1
	if base.B2i32(xi == 0)|base.B2i32(bO == 3) != 0 {
		goto i8
	}
	kU = em
i9:
	xl = m.G1
	if xl == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xv = m.G1
	if xv == 1 {
		d = ae
		e = R
		f = bN
		g = g8
		h = af
		i = c
		j = av
		k = q
		l = r
		n = 33
		goto a
	}
	he = kV
	goto du
iN:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 12
	wO = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = *(*int32)(unsafe.Add(a, uint32(ha)))
	wQ = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	wR = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	V = wP
	kK = wR
	kL = wQ
	goto iO
l:
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = ep
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 4
	xr = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = en
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(hd)+8)) = aQ
	xs = m.G2
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = xu + 12
	kV = 0
	goto Q
iP:
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV - 4
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	bO = wY
	goto iQ
iR:
	w0 = m.G0
	kM = w0 - 16
	m.G0 = kM
	ek = base.B2i32(V == 0)
	aQ = kM
	goto iS
iT:
	if ek != 0 {
		goto R
	}
	if V&3 != 0 {
		goto R
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if w2&31 == 5 {
		em = V
		kT = ek
		goto i7
	}
R:
	w3 = *(*int32)(unsafe.Add(a, _consts[35]))
	bP = w3
	goto iU
iV:
	kN = w4
	goto iW
iX:
	w5 = m.G1
	kO = 0
	if base.B2i32(w5 == kO)|base.B2i32(bO == kO) != 0 {
		goto jb
	}
	hb = bP
jc:
	w8 = m.G1
	if w8 == 0 {
		goto jd
	}
je:
	bQ = hb
	goto iY
jb:
	m.StepsLeft = b - 1
	w6 = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		en = V
		eo = bP
		ep = 0
		goto l
	}
	hb = w6
	goto jc
jd:
	*(*int32)(unsafe.Add(a, _consts[35])) = hb
	goto je
iZ:
	kP = 0
	m.StepsLeft = b - 1
	xa = Fn11096(m, V, bQ, kP, kP, V)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	xb = m.G1
	if xb == kQ {
		en = V
		eo = bQ
		ep = kQ
		goto l
	}
	hc = xa
	goto i0
i1:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = hc
	el = aQ + 12
	goto i2
i3:
	m.StepsLeft = b - 1
	xe = Fn9649(m, el)
	a = m.M
	b = m.StepsLeft
	xf = m.G1
	if xf == 1 {
		en = el
		eo = bQ
		ep = 2
		goto l
	}
	kR = xe
	goto i4
i5:
	xh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	kS = xh
	goto i6
i8:
	m.StepsLeft = b - 1
	xj = Fn5460(m, em)
	a = m.M
	b = m.StepsLeft
	xk = m.G1
	if xk == 1 {
		en = em
		eo = kT
		ep = 3
		goto l
	}
	kU = xj
	goto i9
ja:
	m.G0 = aQ + 16
	kV = kU
	goto Q
dv:
	hf = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hf
	*(*int32)(unsafe.Add(a, uint32(hf))) = he
	eq = base.B2i32(R == 0)
	hg = hf
	goto dw
dx:
	if eq != 0 {
		y = R
		er = eq
		goto q
	}
	kW = R & 3
	if kW != 0 {
		y = R
		er = kW
		goto q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(R)))
	kY = base.B2i32(kX&31 != 11)
	if kX&31 != 11 {
		y = R
		er = kY
		goto q
	}
	hh = kY
	goto dy
dz:
	m.StepsLeft = b - 1
	xz = Fn8278(m, R)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		d = ae
		e = R
		f = hh
		g = hg
		h = af
		i = c
		j = av
		k = q
		l = r
		n = 34
		goto a
	}
	kZ = xz
	goto dA
dB:
	hi = er
	goto dC
dD:
	if hi == 0 {
		goto jf
	}
jg:
	hj = 134217729
	xE = base.B2i32(y == 0)
	if y == 0 {
		ay = hj
		bS = xE
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	k0 = y & 3
	if k0 != 0 {
		ay = hj
		bS = k0
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	k1 = base.B2i32(et&31 != 7)
	if et&31 != 7 {
		ay = hj
		bS = k1
		aT = af
		ah = et
		ai = q
		aj = r
		goto g
	}
	k2 = 0
	k3 = k2
	k4 = k1
	k5 = k2
	k6 = et
	aw = y + 12
	eu = y + 20
	goto dE
jf:
	es = 1
	xD = base.B2i32(uint32(y>>(uint(es)%32)-es) < 2)
	if uint32(y>>(uint(es)%32)-es) < 2 {
		ay = 536944641
		bS = xD
		aT = af
		ah = av
		ai = q
		aj = r
		goto g
	}
	goto jg
dG:
	if ax&8192 == 0 {
		goto jh
	}
	if uint32(int32(uint32(ax)>>15)&127) <= uint32(ag) {
		ex = aw
		aS = ax
		goto r
	}
	k9 = aw
ji:
	xI = *(*int32)(unsafe.Add(a, uint32(k9+bR)))
	ev = xI
	goto dH
jh:
	k8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	xG = base.B2i32(k8 <= ag)
	if k8 <= ag {
		ex = xG
		aS = ax
		goto r
	}
	xH = *(*int32)(unsafe.Add(a, uint32(eu)))
	k9 = xH
	goto ji
dI:
	m.StepsLeft = b - 1
	xK = Fn8278(m, ev)
	a = m.M
	b = m.StepsLeft
	xL = m.G1
	if xL == 1 {
		d = ae
		e = y
		f = ag
		g = ev
		h = bR
		i = c
		j = ax
		k = aw
		l = eu
		n = 35
		goto a
	}
	ew = xK
	goto dJ
dK:
	la = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = 1
	lb = base.B2i32(uint32(aR) < uint32(ew>>(uint(aR)%32)-aR))
	if uint32(aR) < uint32(ew>>(uint(aR)%32)-aR) {
		ex = lb
		aS = la
		goto r
	}
	ag = ag + 1
	k7 = lb
	bR = bR + 4
	ax = la
	goto dF
dL:
	lc = 0
	ld = base.B2i32(aS&8192 == lc)
	if ld == lc {
		goto jj
	}
	xO = *(*int32)(unsafe.Add(a, uint32(aw)))
	lf = ld
	hk = xO
jk:
	if hk == ag {
		goto jl
	}
	lg = 134217729
jm:
	lh = lg
	li = lf
	lj = hk
	goto dM
jj:
	le = int32(uint32(aS) >> 15)
	lf = le
	hk = le & 127
	goto jk
jl:
	lg = 536944641
	goto jm
dN:
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ey = xQ
	goto dO
dP:
	ez = 0
	xS = m.G1
	if xS == 2 {
		goto jn
	}
	bT = ey
	lk = ez
	ll = ez
	eB = ez
jo:
	x1 = m.G1
	if x1 == 2 {
		goto jp
	}
	aU = ez
jq:
	x8 = m.G1
	if x8 == 0 {
		goto jr
	}
	eD = lk
	aV = ll
js:
	ya = m.G1
	lm = 0
	if base.B2i32(ya == lm)|base.B2i32(aU == lm) != 0 {
		goto jt
	}
	ln = eD
ju:
	yd = m.G1
	ye = m.G1
	if ye != 0 {
		goto jv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	yf = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = 127
	lq = int32(uint32(yf)>>22) & lp
	eE = lq
	aW = lo
	lr = base.B2i32(lq != lp)
jw:
	if lr != 0 {
		goto jx
	}
	ls = 1
jy:
	if ls != 0 {
		goto jz
	}
	hl = eE
jA:
	yj = m.G1
	if yj == 0 {
		goto jB
	}
	eF = hl
jC:
	ym = m.G1
	if ym == 0 {
		goto jD
	}
	eG = eF
jE:
	yo = m.G1
	if base.B2i32(yo == 0)|base.B2i32(aU == 2) != 0 {
		goto jF
	}
	lv = eG
jG:
	yr = m.G1
	if yr == 0 {
		goto jH
	}
	eH = lv
	eI = aW
jI:
	ys = m.G1
	if eI != 0 {
		goto jJ
	}
	lx = 1
jK:
	if lx != 0 {
		goto jL
	}
	hm = eH
jM:
	yw = m.G1
	if yw == 0 {
		goto jN
	}
	lz = hm
	hn = eI
jO:
	yx = m.G1
	if base.B2i32(yx == 0)|base.B2i32(aU == 4) != 0 {
		goto jP
	}
jQ:
	yz = m.G1
	if yz == 0 {
		goto jR
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	yJ = m.G1
	if yJ == 1 {
		d = ae
		e = y
		f = ay
		g = ey
		h = aT
		i = c
		j = ah
		k = ai
		l = aj
		n = 36
		goto a
	}
	az = lA
	goto dQ
jn:
	xT = m.G2
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = xV - 16
	xW = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(xW)))
	xX = *(*int32)(unsafe.Add(a, uint32(eA)))
	xY = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	xZ = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	x0 = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	bT = xX
	lk = x0
	ll = xY
	eB = xZ
	goto jo
f:
	yA = m.G2
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	*(*int32)(unsafe.Add(a, uint32(yB))) = bW
	yC = m.G2
	yD = m.G2
	yE = *(*int32)(unsafe.Add(a, uint32(yD)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = yE + 4
	yF = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bT
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(eJ)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = bV
	yG = m.G2
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = yI + 16
	lA = 0
	goto S
jp:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	aU = x7
	goto jq
jr:
	x9 = m.G0
	eC = x9 - 16
	m.G0 = eC
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = bT
	eD = eC + 12
	aV = eC
	goto js
jt:
	m.StepsLeft = b - 1
	yb = Fn9649(m, eD)
	a = m.M
	b = m.StepsLeft
	yc = m.G1
	if yc == 1 {
		bU = eD
		bV = eB
		bW = 0
		goto f
	}
	ln = yb
	goto ju
jv:
	eE = ln
	aW = eB
	lr = eB
	goto jw
jx:
	ls = yd
	goto jy
jz:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(aU == 1) != 0 {
		goto jS
	}
	lu = eE
jT:
	hl = lu
	goto jA
jS:
	m.StepsLeft = b - 1
	yh = Fn4623(m, aW)
	a = m.M
	b = m.StepsLeft
	lt = 1
	yi = m.G1
	if yi == lt {
		bU = eE
		bV = aW
		bW = lt
		goto f
	}
	lu = yh
	goto jT
jB:
	m.StepsLeft = b - 1
	yk = Fn4630(m, hl)
	a = m.M
	b = m.StepsLeft
	yl = *(*int32)(unsafe.Add(a, uint32(yk+12)))
	eF = base.B2i32(2 <= yl)
	goto jC
jD:
	if eF != 0 {
		lz = eF
		hn = aW
		goto jO
	}
	yn = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	eG = yn
	goto jE
jF:
	m.StepsLeft = b - 1
	yp = Fn9657(m, eG)
	a = m.M
	b = m.StepsLeft
	yq = m.G1
	if yq == 1 {
		bU = eG
		bV = aW
		bW = 2
		goto f
	}
	lv = yp
	goto jG
jH:
	lw = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	eH = lw
	eI = base.B2i32(lw != bT)
	goto jI
jJ:
	lx = ys
	goto jK
jL:
	yt = m.G1
	if base.B2i32(yt == 0)|base.B2i32(aU == 3) != 0 {
		goto jU
	}
	ly = eH
jV:
	hm = ly
	goto jM
jU:
	m.StepsLeft = b - 1
	yu = Fn9594(m, bT)
	a = m.M
	b = m.StepsLeft
	yv = m.G1
	if yv == 1 {
		bU = eH
		bV = eI
		bW = 3
		goto f
	}
	ly = yu
	goto jV
jN:
	m.G0 = aV + 16
	lA = hm
	goto S
jP:
	m.StepsLeft = b - 1
	Fn9552(m, hn)
	a = m.M
	b = m.StepsLeft
	yy = m.G1
	if yy == 1 {
		bU = lz
		bV = hn
		bW = 4
		goto f
	}
	goto jQ
jR:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	lB = az + 4
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 8589935433
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = az
	eK = c + 32
	ho = lB
	goto dS
dT:
	m.StepsLeft = b - 1
	yM = Fn4028(m, 4, eK)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		d = ae
		e = y
		f = eK
		g = ho
		h = az
		i = c
		j = ah
		k = ai
		l = aj
		n = 37
		goto a
	}
	bX = yM
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = 0
	lC = ae + 76
	yP = *(*int32)(unsafe.Add(a, uint32(lC)))
	eL = lC
	eM = yP
	goto dW
dX:
	m.StepsLeft = b - 1
	yR = Fn8277(m, eM, y, bX)
	a = m.M
	b = m.StepsLeft
	yS = m.G1
	if yS == 1 {
		d = eL
		e = y
		f = bX
		g = eM
		h = az
		i = c
		j = ah
		k = ai
		l = aj
		n = 38
		goto a
	}
	hp = yR
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(eL))) = hp
	J = az
	D = c
	goto b
d0:
	lD = 0
	yV = m.G1
	if yV == 2 {
		goto jW
	}
	ak = bZ
jX:
	y2 = m.G1
	if y2 == 2 {
		goto jY
	}
	lE = lD
jZ:
	y9 = m.G1
	if y9 != 0 {
		goto j0
	}
	lF = base.B2i32(ak == 0)
j1:
	za = m.G1
	if za == 0 {
		goto j2
	}
j3:
	zc = m.G1
	lG = 0
	if base.B2i32(zc == lG)|base.B2i32(lE == lG) != 0 {
		goto j4
	}
	lH = ak
j5:
	lI = lH
j6:
	zf = m.G1
	if zf == 0 {
		goto j7
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	zq = m.G1
	if zq == 1 {
		d = bY
		e = aX
		f = bZ
		g = eN
		h = aY
		i = c
		j = aZ
		k = a0
		l = a1
		n = 39
		goto a
	}
	a2 = lK
	goto d1
jW:
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY - 4
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	ak = y1
	goto jX
j8:
	zg = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(zg)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = 0
	zi = m.G2
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	lJ = 4
	*(*int32)(unsafe.Add(a, uint32(zi))) = zk + lJ
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = ak
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + lJ
	lK = 0
	goto T
jY:
	y3 = m.G2
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y5 - 4
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	lE = y8
	goto jZ
j0:
	lF = lD
	goto j1
j2:
	if lF != 0 {
		goto U
	}
	if ak&3 != 0 {
		goto U
	}
	zb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if zb&31 == 11 {
		lI = ak
		goto j6
	}
U:
	goto j3
j4:
	m.StepsLeft = b - 1
	zd = Fn7702(m, ak, 11, 25314182, 3441)
	a = m.M
	b = m.StepsLeft
	ze = m.G1
	if ze == 1 {
		goto j8
	}
	lH = zd
	goto j5
j7:
	lK = lI
	goto T
d2:
	lL = base.B2i32(a2 != 2)
	if a2 != 2 {
		eP = bY
		eQ = aX
		b0 = a2
		eR = lL
		eS = aY
		eT = aZ
		eU = a0
		eV = a1
		goto t
	}
	zs = *(*int32)(unsafe.Add(a, _consts[22]))
	eO = zs
	hq = lL
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn5099(m, eO, 25231207, 0)
	a = m.M
	b = m.StepsLeft
	zu = m.G1
	if zu == 1 {
		d = eO
		e = aX
		f = a2
		g = hq
		h = aY
		i = c
		j = aZ
		k = a0
		l = a1
		n = 40
		goto a
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	zx = Fn8278(m, b0)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		d = eP
		e = eQ
		f = b0
		g = eR
		h = eS
		i = c
		j = eT
		k = eU
		l = eV
		n = 41
		goto a
	}
	lM = zx
	goto d8
ea:
	lR = hr + 68
	zA = *(*int32)(unsafe.Add(a, uint32(lR)))
	hu = lR
	hv = zA
	goto eb
ec:
	m.StepsLeft = b - 1
	zC = Fn8277(m, hv, eW, hs)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		d = hu
		e = eW
		f = hs
		g = hv
		h = ht
		i = c
		j = lO
		k = lP
		l = lQ
		n = 42
		goto a
	}
	lS = zC
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(hu))) = lS
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = D - -64
	lT = 0
	goto eh
ei:
	m.G0 = b2 + 80
	m.StepsLeft = b
	return b1
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, kp, kq, kr, ks, kt, W, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, bZ, cy, bI, c9 int32
	var gY, gZ, g0, d8, d9, g1, ea, g2, eb, ec, ed, ee, fk, ef, g3, g4 int32
	var fl, kP, kQ, kR, kS, kT, kU, kV, eg, kW, kX, fm, g5, fn, da, eh int32
	var db, ei, cz, dc, ej, kY, g6, g7, ek, kZ, g8, cA, k0, k1, k2, k3 int32
	var k4, b0, k5, k6, k7, k8, k9, la, lb, fo, dd, fp, g9, ha, el, em int32
	var lc, ld, le, lf, lg, lh, li, en, lj, lk, hb, eo, ep, ll, lm, eq int32
	var ln, hc, hd, lo, lp, de, lq, he, er, lr, hf, ls, hg, lt, b1, lu int32
	var hh, lv, hi, fq, fr, lw, lx, ly, fs, lz, ft, fu, fv, fw, fx, lA int32
	var lB, lC, lD, lE, lF, b2, lG, lH, lI, hj, lJ, hk, hl, fy, fz, lK int32
	var lL, hm, es, et, lM, hn, ho, fA, hp, hq, hr, hs, ht, hu, hv, hw int32
	var g, o, d, fB, aM, fC, c, df, R, k, T, p, f, e, t, h int32
	var q, i, r, l, n, j, lN, hx, hy, lO, lP, hz, lQ, cB, lR, lS int32
	var lT, fD, eu, lU, lV, lW, hA, bh, bJ, lX, aA, lY, hB, hC, hD, hE int32
	var fE, aC, ev, lZ, l4, fF, l5, hF, l6, l7, l8, b3, l9, ma, mb, ew int32
	var mc, md, me, hG, mf, hH, b4, hI, aw, mg, bK, mh, hJ, mi, mj, fG int32
	var mk, hK, ml, mm, mn, b5, mo, mp, mq, ex, mr, ms, mt, hL, mu, hM int32
	var ey, fH, fI, mv, hN, hO, fJ, aD, ez, mw, mx, fK, my, hP, mz, mA int32
	var mB, b6, mC, mD, mE, eA, mF, mG, mH, hQ, mI, hR, eB, eC, cC, mJ int32
	var mK, hS, hT, bi, bj, bk, mL, hU, az, cD, ax, hV, mM, hW, eD, hX int32
	var hY, mN, hZ, aB, mO, mP, h0, fL, cE, aE, eE, h1, mQ, h2, fM, mR int32
	var fN, mS, h3, mT, mU, mV, cF, mW, eF, mX, mY, eG, mZ, m0, m1, fO int32
	var m2, h4, m3, h5, h6, dg, fP, cG, m4, h7, h8, fQ, fR, m5, S, fS int32
	var b7, s, m6, h9, eH, ar, m7, ia, m8, m9, na, b8, nb, nc, nd, b9 int32
	var ne, nf, ng, be, nh, dh, ni, ib, fT, bL, nj, nk, nl, cH, nm, nn int32
	var no, eI, di, np, nq, nr, fU, ns, ic, id, eJ, eK, nt, dj, nu, ie int32
	var nv, fV, nw, ig, ih, ii, ij, aN, ik, bl, il, nx, bM, bN, bm, im int32
	var in, io, bO, bP, bQ, bR, bS, fW, bf, fX, ny, ip, iq, nz, nA, nB int32
	var cI, nC, nD, nE, eL, fY, nF, nG, nH, ir, dk, av, nI, cJ, nJ, is int32
	var it, dl, nK, iu, nL, nM, nN, ca, nO, nP, nQ, eM, nR, nS, nT, fZ int32
	var nU, eN, f0, nV, f1, iv, nW, iw, f2, ix, nX, iy, dm, cb, bn, nY int32
	var iz, f3, nZ, dn, do, dp, dq, cK, dr, ds, dt, du, n0, iA, f4, f5 int32
	var f6, f7, eO, f8, f9, ga, gb, n1, iB, bo, gc, cc, cL, gd, dv, cM int32
	var cN, cO, n2, ge, iC, gf, n3, gg, gh, gi, gj, gk, gl, iD, iE, gm int32
	var n4, iF, iG, iH, iI, iJ, gn, iK, iL, iM, n5, iN, iO, bp, aF, cd int32
	var gp, ce, bq, cP, cQ, dw, n6, gq, eP, n7, iP, n8, n9, oa, eQ, ob int32
	var iQ, iR, oc, eR, dx, od, oe, of, gr, og, iS, iT, iU, oh, gs, oi int32
	var iV, iW, iX, iY, gt, gu, gv, eS, ay, bT, aO, aP, bg, cf, oj, eT int32
	var gw, gx, dy, cR, cS, dz, ok, eU, eV, eW, eX, eY, ol, iZ, gy, gz int32
	var cT, cU, cV, om, on, oo, cg, op, eZ, oq, or, dA, os, ot, ou, gA int32
	var ov, gB, i0, ow, ch, ci, cj, cW, bU, e0, ck, e1, br, cl, bV, cm int32
	var cn, co, cp, cq, bs, cr, bt, cs, ct, cu, ox, i1, i2, dB, dC, cv int32
	var i3, e2, gC, aK, dD, dE, dF, dG, dH, cX, cY, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, oy, oz, e3, i4, gD, aG, gE, oA, oB, gF, oC, i5, oD int32
	var oE, oF, cZ, oG, e4, oH, oI, e5, oJ, oK, oL, gG, oM, i6, oN, i7 int32
	var i8, c0, bW, c1, oO, oP, i9, ja, gH, dQ, e6, oQ, bu, bv, aH, cw int32
	var aI, jb, as, e7, c2, bw, aQ, bx, aR, aS, by, bz, bA, bB, bC, bD int32
	var bE, bF, oR, jc, gI, oS, gJ, oT, jd, oU, oV, oW, c3, oX, oY, oZ int32
	var gK, e8, o0, o1, o2, je, dR, gL, bG, o3, o4, jf, jg, jh, ji, o5 int32
	var jj, gM, e9, fa, fb, o6, o7, fc, jk, gN, gO, aJ, o8, o9, gP, pa int32
	var jl, pb, pc, pd, c4, pe, fd, pf, pg, fe, ph, pi, pj, gQ, pk, jm int32
	var pl, jn, jo, ff, bX, bY, pm, pn, jp, jq, gR, gS, fg, po, jr, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, aL, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, pp, js, dS, dT, dU, c5, dV, dW, dX, dY, dZ int32
	var c6, d0, d1, d2, d3, bH, d4, cx, d5, d6, c7, d7, c8, pq, fh, jt int32
	var fi, ju, jv, jw, pr, gT, jx, ps, jy, jz, jA, jB, jC, jD, jE, X int32
	var Y, Z, at, U, aa, V, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, pt, jF, jG, jH, gU, jI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, fj, jZ, j0, pu, gV int32
	var pv, gW, j1, pw, j2, px, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, py, pz, gX, pA int32
	var pB, pC, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, pD, pE, pF, pG, pH, pI, aq, pJ int32
	var pK, pL int32
	au = 0
	kp = m.G1
	if kp == 2 {
		goto z
	}
	bZ = l0
	cy = l1
	bI = l2
	c9 = l3
	gY = au
	gZ = au
	g0 = au
	d8 = au
	d9 = au
	g1 = au
	ea = au
	g2 = au
	eb = au
	ec = au
	ed = au
	ee = au
	fk = au
	ef = au
	g3 = au
	g4 = au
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
	da = gY
	eh = gZ
	db = g0
	ei = g1
	cz = g2
	dc = g3
	ej = g4
E:
	kY = m.G1
	if kY == 0 {
		goto F
	}
	ek = da
G:
	kZ = m.G1
	g8 = 0
	if base.B2i32(kZ == g8)|base.B2i32(eg == g8) != 0 {
		goto H
	}
	hk = fk
I:
	hl = ek
	fy = ei
	fz = hk
J:
	lK = m.G1
	if lK == 0 {
		goto K
	}
	es = hl
	et = fl
L:
	lM = m.G1
	if lM == 0 {
		goto M
	}
	hp = c9
	hq = es
	hr = d9
	hs = fy
	ht = ea
	hu = cz
	hv = eb
	hw = ed
N:
	g = bZ
	o = cy
	d = bI
	fB = hp
	aM = hq
	fC = eh
	c = db
	df = d8
	R = hr
	k = eg
	T = hs
	p = ht
	f = hu
	e = hv
	t = ec
	h = hw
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
	hA = eu
V:
	bh = fD
	bJ = hA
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
	hE = aM
aa:
	fE = bh
	aC = hE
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
	b3 = ev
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
	hG = ew
ai:
	mf = m.G1
	if mf != 0 {
		goto aj
	}
	hH = aC + b3
ak:
	b4 = hG
	hI = b3
	aw = hH
al:
	mg = m.G1
	if mg != 0 {
		goto am
	}
	bK = b4 - 67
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
	b5 = bK
as:
	mo = m.G1
	if mo == 0 {
		goto at
	}
	ex = b4
au:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(k == 6) != 0 {
		goto av
	}
	hL = ex
aw:
	mu = m.G1
	if mu != 0 {
		goto ax
	}
	hM = aw + b5
ay:
	ey = hL
	fH = b5
	fI = hM
az:
	mv = m.G1
	if mv == 0 {
		goto aA
	}
	hO = ey
aB:
	fJ = hO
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
	b6 = ez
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
	hQ = eA
aJ:
	mI = m.G1
	if mI != 0 {
		goto aK
	}
	hR = aD + b6
aL:
	eB = hQ
	eC = b6
	cC = hR
aM:
	mJ = m.G1
	if mJ == 0 {
		goto aN
	}
	hT = eB
aO:
	bi = hT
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
	hV = aA
aQ:
	mM = m.G1
	if mM == 0 {
		goto aR
	}
	aB = hV
aS:
	mO = m.G1
	if mO == 0 {
		goto aT
	}
	cE = R
aU:
	aE = az
	eE = ax
	h1 = T
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = m.G1
	if mQ == 0 {
		goto aW
	}
	fM = h1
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
	h4 = fO
a7:
	m3 = m.G1
	if m3 != 0 {
		goto a8
	}
	h5 = -1
	h6 = aE + 1
a9:
	dg = h5
	fP = cF
	cG = h6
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
	b7 = cE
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
	ia = 1
bh:
	if ia != 0 {
		goto bi
	}
	ic = eH
	id = aB
	eJ = b7
	eK = t
bj:
	nt = m.G1
	if nt == 0 {
		goto bk
	}
	ih = ic
	ii = id
	ij = eJ
bl:
	aN = ih
	ik = ii
	bl = ij
	il = eK
bm:
	nx = m.G1
	if nx == 0 {
		goto bn
	}
	io = S
	bO = ik
	bP = bl
	bQ = il
	bR = q
	bS = r
bo:
	fW = io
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
	ir = eL
bw:
	dk = ir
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
	iu = 1
bD:
	if iu == 0 {
		eN = dl
		f0 = cJ
		goto p
	}
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(k == 17) != 0 {
		goto bE
	}
	ca = cJ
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
		cb = av
		bn = ca + av
		goto e
	}
	eN = fZ
	f0 = ca
p:
	nV = m.G1
	if nV == 0 {
		dm = eN
		cb = av
		bn = av + 1
		goto e
	}
	f1 = eN
	iv = f0
bK:
	nW = m.G1
	if nW == 0 {
		goto bL
	}
	iw = f1
	f2 = iv
	ix = av
bM:
	nX = m.G1
	if nX != 0 {
		goto bN
	}
	iy = f2 + 1
bO:
	dm = iw
	cb = ix
	bn = iy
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
		aa = cb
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
	dp = cb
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
	cc = f6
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
	gi = cc
	gj = cL
	gk = gd
	gl = dv
	iD = cM
	iE = cN
	gm = cO
bV:
	n4 = m.G1
	if n4 == 0 {
		goto bW
	}
	iF = gg
	iG = gh
	iH = gi
	iI = gj
	iJ = gk
	gn = gl
	iK = iD
	iL = iE
	iM = gm
bX:
	n5 = m.G1
	if n5 == 0 {
		goto bY
	}
	iN = iK
	iO = iL
bZ:
	bp = iF
	aF = iG
	cd = iH
	gp = iI
	ce = iJ
	bq = gn
	cP = iN
	cQ = iO
	dw = iM
r:
	n6 = m.G1
	if n6 == 0 {
		goto b0
	}
	eP = gp
b1:
	n7 = m.G1
	if cd != 0 {
		goto b2
	}
	iP = 1
b3:
	if iP != 0 {
		goto b4
	}
	iS = cd
	iT = eP
	iU = ce
b5:
	oh = m.G1
	if oh == 0 {
		goto b6
	}
	iW = iS
	iX = iT
	iY = iU
b7:
	gt = iW
	gu = iX
	gv = iY
s:
	eS = aF
	ay = gt
	bT = gu
	aO = gv
	aP = cP
	bg = cQ
	cf = dw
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
	cV = cf
b9:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(k == 21) != 0 {
		goto ca
	}
	cg = gy
cb:
	op = m.G1
	if op != 0 {
		goto cc
	}
	eZ = base.B2i32(cg <= 0)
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
	i0 = gA
cj:
	ow = m.G1
	if ow == 0 {
		goto ck
	}
	ch = g
	ci = o
	cj = d
	cW = bp
	bU = cg
	e0 = ay
	ck = c
	e1 = gB
	br = i0
	cl = k
	bV = bq
	cm = p
	cn = f
	co = e
	cp = cT
	cq = h
	bs = cU
	cr = i
	bt = cV
	cs = l
	ct = n
	cu = j
h:
	ox = m.G1
	if ox == 0 {
		goto cl
	}
	dB = ch
	dC = ci
	cv = cj
	i3 = cW
	e2 = bU
	gC = e0
	aK = ck
	dD = e1
	dE = br
	dF = cl
	dG = bV
	dH = cm
	cX = cn
	cY = co
	dI = cp
	dJ = cq
	dK = bs
	dL = cr
	dM = bt
	dN = cs
	dO = ct
	dP = cu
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
	i4 = 1
cq:
	if i4 == 0 {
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
	i6 = gG
cC:
	oN = m.G1
	if oN == 0 {
		goto cD
	}
	i7 = i6
	i8 = aG
cE:
	c0 = i7
	bW = i8
	c1 = cZ
i:
	oO = m.G1
	if oO == 0 {
		goto cF
	}
	ja = c0
cG:
	gH = ja
	dQ = bW
	e6 = c1
t:
	oQ = m.G1
	if oQ == 0 {
		goto cH
	}
	bu = dB
	bv = dC
	aH = cv
	cw = gH
	aI = dQ
	jb = e6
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
	gI = jb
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
	je = c2
cR:
	dR = gK
	gL = e8
	bG = je
cS:
	o3 = m.G1
	if o3 == 0 {
		goto cT
	}
	jg = dR
	jh = gL
	ji = bG
cU:
	o5 = m.G1
	if o5 != 0 {
		goto cV
	}
	jj = aI + 1
cW:
	gM = aI
	e9 = jj
	fa = jh
	fb = ji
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
	jk = 1
c1:
	if jk == 0 {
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
	jm = gQ
dd:
	pl = m.G1
	if pl == 0 {
		goto de
	}
	jn = jm
	jo = aJ
df:
	ff = c4
	bX = jn
	bY = jo
j:
	pm = m.G1
	if pm == 0 {
		goto dg
	}
	jq = ff
dh:
	gR = jq
	gS = bX
	fg = bY
u:
	po = m.G1
	if po != 0 {
		goto di
	}
	jr = fg
dj:
	aT = bu
	aU = bv
	aV = aH
	aW = jr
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
	js = aL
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
	cx = a9
	d5 = ba
	d6 = bb
	c7 = bc
	d7 = bd
	c8 = js
k:
	pq = m.G1
	if pq == 0 {
		goto dm
	}
	jy = dV
	jz = dW
	jA = dY
	jB = c6
	jC = d3
	jD = bH
	jE = d4
dn:
	X = dS
	Y = dT
	Z = dU
	at = c5
	U = jy
	aa = jz
	V = dX
	ab = c8
	ac = jA
	ad = dZ
	ae = jB
	af = d0
	ag = d1
	ah = d2
	ai = jC
	aj = jD
	ak = jE
	al = cx
	am = d5
	an = d6
	ao = c7
	ap = d7
b:
	pt = m.G1
	if pt == 0 {
		goto do
	}
	jG = at
dp:
	jH = X
	gU = Y
	jI = Z
	jJ = jG
	jK = U
	jL = aa
	jM = V
	jN = ab
	jO = ac
	jP = ad
	jQ = ae
	jR = af
	jS = ag
	jT = ah
	jU = ai
	jV = aj
	jW = ak
	jX = al
	jY = am
	fj = an
	jZ = ao
	j0 = ap
dq:
	pu = m.G1
	if pu == 0 {
		goto dr
	}
	j3 = jH
	j4 = gU
	j5 = jI
	j6 = jJ
	j7 = jK
	j8 = jL
	j9 = jM
	ka = jN
	kb = jO
	kc = jP
	kd = jQ
	ke = jR
	kf = jS
	kg = jT
	kh = jU
	ki = jV
	kj = jW
	kk = jX
	kl = jY
	km = fj
	kn = jZ
	ko = j0
ds:
	py = m.G1
	if py == 0 {
		goto dt
	}
	gX = j3
du:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(kc == 29) != 0 {
		goto dv
	}
dw:
	pC = m.G1
	if pC == 0 {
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
	cy = kO
	bI = kv
	c9 = kw
	gY = kx
	gZ = ky
	g0 = kz
	d8 = kA
	d9 = kB
	g1 = kC
	ea = kD
	g2 = kE
	eb = kF
	ec = kG
	ed = kH
	ee = kI
	fk = kJ
	ef = kK
	g3 = kL
	g4 = kM
	fl = kN
	goto A
a:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = Q
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(pI)))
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
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 84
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
	g5 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	fn = base.I32_div_u_s(int32(uint32(cy)>>1), g5)
	da = fm
	eh = g5
	db = bZ + cy
	ei = base.B2i32(8183 < uint32(fn))
	cz = int32(uint32(fn+8) >> 3)
	dc = fm
	ej = fn
	goto E
F:
	if ei != 0 {
		ek = dc + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = 0
	g6 = (cz + 15) & 1073741808
	g7 = da - g6
	m.G0 = g7
	hl = da
	fy = g6
	fz = g7
	goto J
H:
	cA = 0
	k0 = m.G1
	if k0 == 2 {
		goto dy
	}
	fo = ek
	dd = cz
	fp = cA
	g9 = cA
	ha = cA
	el = cA
	em = cA
dz:
	lc = m.G1
	if lc == 2 {
		goto dA
	}
	en = cA
dB:
	lj = m.G1
	if lj == 0 {
		goto dC
	}
	eo = g9
	ep = ha
dD:
	ll = m.G1
	if ll == 0 {
		goto dE
	}
	eq = fo
dF:
	ln = m.G1
	hc = 0
	if base.B2i32(ln == hc)|base.B2i32(en == hc) != 0 {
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
	b1 = er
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
		v = cy
		w = bI
		x = c9
		y = ek
		z = eh
		A = db
		B = d8
		C = d9
		D = ei
		E = ea
		F = cz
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
	hk = hj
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
	g9 = k7
	ha = k8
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
	b2 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ft
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = fv
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fw
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 28
	hj = 0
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
	hb = lk - 16
	m.G0 = hb
	eo = base.B2i32(0 <= dd)
	ep = hb
	goto dD
dE:
	if eo != 0 {
		de = fo
		goto dJ
	}
	lm = *(*int32)(unsafe.Add(a, _consts[22]))
	eq = lm
	goto dF
dG:
	hd = 0
	m.StepsLeft = b - 1
	Fn5099(m, eq, 25357498, hd)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		ft = eq
		fu = eo
		fv = el
		fw = em
		fx = hd
		goto l
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	he = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ep)+12)) = he
	er = he
	goto dL
dM:
	hf = 0
	m.StepsLeft = b - 1
	ls = Fn5661(m, er, hf, 32794, 1610612736, hf, 16)
	a = m.M
	b = m.StepsLeft
	hg = 1
	lt = m.G1
	if lt == hg {
		ft = de
		fu = er
		fv = el
		fw = em
		fx = hg
		goto l
	}
	b1 = ls
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5671(m, b1)
	a = m.M
	b = m.StepsLeft
	hh = b1 + 12
	lv = 0
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(lv)
	hi = b1 + 4
	*(*int64)(unsafe.Add(a, uint32(hi))) = 0
	*(*int32)(unsafe.Add(a, uint32(de))) = b1
	fq = hh
	fr = hi
	goto dP
dQ:
	m.StepsLeft = b - 1
	lx = Fn5838(m, dd)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		ft = de
		fu = b1
		fv = fq
		fw = fr
		fx = 2
		goto l
	}
	fs = lx
	goto dR
dS:
	*(*int32)(unsafe.Add(a, uint32(b1+8))) = dd
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(fp)
	m.G0 = ep + 16
	hj = fs
	goto v
K:
	if bI == 0 {
		goto dT
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bI+68)))
	hm = lL & 16777215
dU:
	es = base.B2i32(uint32(db) <= uint32(bZ))
	et = hm
	goto L
dT:
	hm = 0
	goto dU
M:
	if es != 0 {
		jH = bZ
		gU = cy
		jI = bI
		jJ = c9
		jK = es
		jL = eh
		jM = db
		jN = d8
		jO = d9
		jP = eg
		jQ = fy
		jR = ea
		jS = cz
		jT = eb
		jU = ec
		jV = ed
		jW = ee
		jX = fz
		jY = ef
		fj = dc
		jZ = ej
		j0 = et
		goto dq
	}
	hn = 1
	ho = int32(uint32(c9) >> (uint(hn) % 32))
	fA = 0
	hp = ho
	hq = bZ
	hr = fA
	hs = ho & hn
	ht = fA
	hu = base.B2i32(2 < uint32(et))
	hv = bI + 20
	hw = fA
	goto N
P:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	if 0 <= hx {
		goto dV
	}
	hy = -1
dW:
	bh = aM + 1
	bJ = hy
	goto W
dV:
	hy = hx
	goto dW
Q:
	m.StepsLeft = b - 1
	lP = Fn4668(m, aM, c, d)
	a = m.M
	b = m.StepsLeft
	hz = 1
	lQ = m.G1
	if lQ == hz {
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
		Q = hz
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
	hA = lV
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
	hE = bh
	goto aa
dX:
	hB = base.B2i32(bJ != -1)
	if bJ != -1 {
		az = bh
		cD = aM
		ax = bJ
		hV = hB
		goto aQ
	}
	if R != 0 {
		goto dZ
	}
	hC = p
d0:
	X = g
	Y = o
	Z = d
	at = bh
	U = bh
	aa = bJ
	V = c
	ab = hB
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
dZ:
	hC = 0
	goto d0
dY:
	if R != 0 {
		goto d1
	}
	hD = p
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
	af = hD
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
	hD = 0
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
	hF = -1
d4:
	b4 = hF
	hI = l5
	aw = aC + 1
	goto al
d3:
	hF = fF
	goto d4
ad:
	m.StepsLeft = b - 1
	l7 = Fn4668(m, aC, c, d)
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
	b3 = l7
	goto ae
af:
	ma = base.B2i32(b3 <= 0)
	if b3 <= 0 {
		dn = ma
		do = aC
		dp = b3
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
		z = b3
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
	hG = md
	goto ai
aj:
	hH = aC
	goto ak
am:
	bK = hI
	goto an
ao:
	switch bK {
	case 0, 10:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		bi = b4
		bj = aw
		bk = bK
		goto d
	default:
	}
	hJ = base.B2i32(b4 == 99)
	if b4 == 99 {
		fJ = hJ
		aD = aw
		ez = bK
		goto aC
	}
	bi = hJ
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
	hK = -1
d6:
	ey = hK
	fH = mk
	fI = aw + 1
	goto az
d5:
	hK = fG
	goto d6
ar:
	m.StepsLeft = b - 1
	mm = Fn4668(m, aw, c, d)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		u = g
		v = o
		w = d
		x = b4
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
	b5 = mm
	goto as
at:
	mp = base.B2i32(b5 <= 0)
	if b5 <= 0 {
		dn = mp
		do = aw
		dp = b5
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
		Q = 6
		goto a
	}
	hL = ms
	goto aw
ax:
	hM = aw
	goto ay
aA:
	hN = base.B2i32(ey != 45)
	if ey != 45 {
		bi = hN
		bj = fI
		bk = fH
		goto d
	}
	hO = hN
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
	hP = -1
d8:
	eB = hP
	eC = my
	cC = aD + 1
	goto aM
d7:
	hP = fK
	goto d8
aE:
	m.StepsLeft = b - 1
	mA = Fn4668(m, aD, c, d)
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
	b6 = mA
	goto aF
aG:
	mD = base.B2i32(b6 <= 0)
	if b6 <= 0 {
		dn = mD
		do = aD
		dp = b6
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
		z = b6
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
	hQ = mG
	goto aJ
aK:
	hR = aD
	goto aL
aN:
	mK = base.B2i32(eB != 92)
	if eB != 92 {
		bi = mK
		bj = cC
		bk = eC
		goto d
	}
	hS = base.B2i32(uint32(cC) < uint32(c))
	if uint32(cC) < uint32(c) {
		fE = hS
		aC = cC
		ev = eC
		goto ab
	}
	hT = hS
	goto aO
aP:
	if R != 0 {
		goto d9
	}
	hU = p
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
	af = hU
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
	hU = 0
	goto ea
aR:
	hW = 0
	eD = base.B2i32(R == hW)
	if eD != hW {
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
	hX = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = eD
	ac = R + hX
	ad = k
	ae = T
	af = hX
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
	hY = 0
ed:
	mN = base.B2i32(ax == 94)
	if ax == 94 {
		goto ee
	}
	hZ = 0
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
ec:
	hY = 2
	goto ed
ee:
	hZ = hY
	goto ef
aT:
	switch aB {
	case 0:
		goto eg
	case 1, 2, 3, 4:
		bo = az
		gc = cD
		cc = ax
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
		b7 = R
		s = T
		goto bd
	default:
	}
	mP = base.B2i32(ax != 91)
	if ax != 91 {
		bo = az
		gc = mP
		cc = ax
		cL = aB
		gd = R
		dv = T
		cM = t
		cN = q
		cO = r
		goto q
	}
	h0 = 1
	X = g
	Y = o
	Z = d
	at = az
	U = az
	aa = ax
	V = c
	ab = aB
	ac = h0
	ad = k
	ae = T
	af = h0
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
	h2 = base.B2i32(uint32(aE) < uint32(c))
	if h2 != 0 {
		fM = h2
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
	h3 = -1
ei:
	dg = h3
	fP = mS
	cG = aE + 1
	goto o
eh:
	h3 = fN
	goto ei
aZ:
	m.StepsLeft = b - 1
	mU = Fn4668(m, aE, c, d)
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
		h4 = eF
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
	h5 = h4
	h6 = aE
	goto a9
ba:
	h7 = 1
	h8 = base.B2i32(dg != 10)
	if dg != 10 {
		aE = cG
		eE = h8
		h1 = h7
		goto aV
	}
	fQ = h8
	fR = h7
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
	h9 = base.B2i32(uint32(c) <= uint32(S))
	if uint32(c) <= uint32(S) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = h9
		aY = fS
		aZ = c
		a0 = aB
		a1 = b7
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
	eH = h9
	ar = base.B2i32(uint32(j) < 3)
	goto bf
bg:
	ia = m7
	goto bh
bi:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(k == 11) != 0 {
		goto ej
	}
	b8 = eH
ek:
	nb = m.G1
	if nb == 0 {
		goto el
	}
	b9 = aB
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
	fT = b8
	bL = b7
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
	di = b9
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
		ik = di
		bl = fU
		il = be
		goto bm
	}
	ic = eI
	id = di
	eJ = fU
	eK = be
	goto bj
ej:
	m.StepsLeft = b - 1
	m9 = Fn4668(m, S, c, d)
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
		C = b7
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
	b8 = m9
	goto ek
el:
	nc = base.B2i32(b8 <= 0)
	if b8 <= 0 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = b8
		aY = ar
		aZ = c
		a0 = nc
		a1 = b7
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
	b9 = nd
	goto em
en:
	m.StepsLeft = b - 1
	nf = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, S, c, d)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		u = g
		v = o
		w = d
		x = S
		y = b8
		z = ar
		A = c
		B = b9
		C = b7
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
	dh = S + b8
	ni = base.B2i32(uint32(c) <= uint32(dh))
	if uint32(c) <= uint32(dh) {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ni
		aY = ar
		aZ = c
		a0 = b9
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
	ib = base.B2i32(be != 63)
	if be != 63 {
		aT = g
		aU = o
		aV = d
		aW = S
		aX = ib
		aY = ar
		aZ = c
		a0 = b9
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
	fT = ib
	bL = dh
	goto eq
er:
	m.StepsLeft = b - 1
	nk = Fn4668(m, bL, c, d)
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
		B = b9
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
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	nv = base.B2i32(ie != 63)
	if ie != 63 {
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
	ig = -1
ey:
	ih = S + 2
	ii = nw
	ij = ig
	goto bl
ex:
	ig = fV
	goto ey
bn:
	bM = 0
	bN = 1
	bm = bl - 35
	switch bm {
	case 0:
	default:
		ch = g
		ci = o
		cj = d
		cW = S
		bU = aN
		e0 = ar
		ck = c
		e1 = bm
		br = bl
		cl = k
		bV = s
		cm = p
		cn = f
		co = e
		cp = bN
		cq = h
		bs = s
		cr = i
		bt = bM
		cs = l
		ct = n
		cu = j
		goto h
	case 4:
		dB = g
		dC = o
		cv = d
		i3 = S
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
		cd = ar
		gp = bm
		ce = bl
		bq = s
		cP = bN
		cQ = s
		dw = bM
		goto r
	case 25:
		bu = g
		bv = o
		aH = d
		cw = S
		aI = aN
		jb = ar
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
		iF = S
		iG = aN
		iH = ar
		iI = bm
		iJ = bl
		gn = s
		iK = bN
		iL = s
		iM = bM
		goto bX
	case 85:
		gg = S
		gh = aN
		gi = ar
		gj = bm
		gk = bl
		gl = s
		iD = bN
		iE = s
		gm = bM
		goto bV
	}
	im = 0
	in = base.B2i32(uint32(c) <= uint32(aN))
	if uint32(c) <= uint32(aN) {
		X = g
		Y = o
		Z = d
		at = in
		U = aN
		aa = ar
		V = c
		ab = bm
		ac = im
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
	io = in
	bO = bm
	bP = im
	bQ = bN
	bR = s
	bS = bM
	goto bo
bq:
	ip = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if 0 <= ip {
		goto ez
	}
	iq = -1
eA:
	dk = iq
	av = bf + 1
	goto bx
ez:
	iq = ip
	goto eA
br:
	m.StepsLeft = b - 1
	nA = Fn4668(m, bf, c, d)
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
		iw = cI
		f2 = bf
		ix = nD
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
	ir = nG
	goto bw
by:
	cJ = bf
	goto bz
bA:
	if cJ == 0 {
		goto eB
	}
	it = base.B2i32(uint32(av) < uint32(c))
	if it == 0 {
		dm = it
		cb = av
		bn = av
		goto e
	}
	dl = base.B2i32(f == 0)
	goto bB
eB:
	is = base.B2i32(dk == 41)
	if dk == 41 {
		f1 = is
		iv = cJ
		goto bK
	}
	dm = is
	cb = av
	bn = av
	goto e
bC:
	iu = nK
	goto bD
bE:
	m.StepsLeft = b - 1
	nM = Fn4668(m, av, c, d)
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
	ca = nM
	goto bF
bG:
	nP = base.B2i32(ca <= 0)
	if ca <= 0 {
		eN = nP
		f0 = ca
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
		y = ca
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
	iy = f2
	goto bO
bP:
	iz = base.B2i32(uint32(bn) < uint32(c))
	if uint32(bn) < uint32(c) {
		fW = iz
		bf = bn
		fX = cb
		goto bp
	}
	f3 = iz
	goto bQ
bR:
	if cK != 0 {
		goto eC
	}
	iA = p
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
	af = iA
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
	iA = 0
	goto eD
bT:
	if eO != 0 {
		goto eE
	}
	iB = p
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
	af = iB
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
	iB = 0
	goto eF
bU:
	ge = 0
	if cc != 41 {
		goto eG
	}
	if h == 0 {
		goto eH
	}
	iC = 1
	gf = h - iC
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(gf)>>3)))))
	X = g
	Y = o
	Z = d
	at = bo
	U = bo
	aa = cc
	V = c
	ab = cL
	ac = ge
	ad = k
	ae = int32(uint32(n3)>>(uint(gf&7)%32)) & iC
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
	aa = cc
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
	aa = cc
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
	cd = gi
	gp = gj
	ce = gk
	bq = gl
	cP = 0
	cQ = 1
	dw = gm
	goto r
bY:
	iN = 0
	iO = gn
	goto bZ
b0:
	gq = base.B2i32(uint32(aF) < uint32(c))
	if gq != 0 {
		eP = gq
		goto b1
	}
	ch = g
	ci = o
	cj = d
	cW = bp
	bU = aF
	e0 = cd
	ck = c
	e1 = gq
	br = ce
	cl = k
	bV = bq
	cm = p
	cn = f
	co = e
	cp = cP
	cq = h
	bs = cQ
	cr = i
	bt = 1
	cs = l
	ct = n
	cu = j
	goto h
b2:
	iP = n7
	goto b3
b4:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(k == 19) != 0 {
		goto eI
	}
	eQ = cd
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
	gr = ce
eN:
	og = m.G1
	if og == 0 {
		gt = eR
		gu = dx
		gv = gr
		goto s
	}
	iS = eR
	iT = dx
	iU = gr
	goto b5
eI:
	m.StepsLeft = b - 1
	n9 = Fn4668(m, aF, c, d)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		u = g
		v = o
		w = d
		x = bp
		y = aF
		z = cd
		A = c
		B = eP
		C = ce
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
	iQ = 0
	iR = base.B2i32(iQ < eQ)
	if iR != iQ {
		oc = *(*int32)(unsafe.Add(a, uint32(e)))
		eR = aF + eQ
		dx = oc
		goto eL
	}
	gt = aF + 1
	gu = iR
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
		C = ce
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
	iV = -1
eP:
	iW = aF + 1
	iX = oi
	iY = iV
	goto b7
eO:
	iV = gs
	goto eP
b8:
	switch aO - 105 {
	case 0, 4:
		dy = bT
		cR = aP
		cS = bg
		dz = cf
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
	dz = cf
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
	ch = g
	ci = o
	cj = d
	cW = bp
	bU = ay
	e0 = ay
	ck = c
	e1 = eU
	br = aO
	cl = k
	bV = bq
	cm = p
	cn = f
	co = e
	cp = eV
	cq = h
	bs = eW
	cr = i
	bt = eX
	cs = l
	ct = n
	cu = j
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
	dz = cf
	goto m
eS:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	ol = base.B2i32(0 <= eY)
	if 0 <= eY {
		goto eT
	}
	iZ = -1
eU:
	eS = eY
	ay = ay + 1
	bT = ol
	aO = iZ
	aP = cR
	bg = cS
	cf = dz
	goto g
eT:
	iZ = eY
	goto eU
ca:
	m.StepsLeft = b - 1
	on = Fn4668(m, ay, c, d)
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
	cg = on
	goto cb
cc:
	eZ = gz
	goto cd
ce:
	if eZ != 0 {
		gB = eZ
		i0 = aO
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
		y = cg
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
	eS = cg
	ay = cg + ay
	bT = dA
	aO = gA
	aP = cT
	bg = cU
	cf = cV
	goto g
ck:
	eS = cg
	ay = ay + 1
	bT = gB
	aO = -1
	aP = cT
	bg = cU
	cf = cV
	goto g
cl:
	i1 = base.B2i32(br != 58)
	if i1 == 0 {
		goto eV
	}
	i2 = base.B2i32(bt&base.B2i32(br == 41) == 0)
	if bt&base.B2i32(br == 41) == 0 {
		dS = ch
		dT = ci
		dU = cj
		c5 = cW
		dV = bU
		dW = i2
		dX = ck
		dY = br
		dZ = cl
		c6 = bV
		d0 = cm
		d1 = cn
		d2 = co
		d3 = cp
		bH = cq
		d4 = bs
		cx = cr
		d5 = bt
		d6 = cs
		c7 = ct
		d7 = cu
		c8 = bV
		goto k
	}
	X = ch
	Y = ci
	Z = cj
	at = cW
	U = bU
	aa = i2
	V = ck
	ab = bV
	ac = 0
	ad = cl
	ae = bs
	af = cm
	ag = cn
	ah = co
	ai = cp
	aj = cq
	ak = bs
	al = cr
	am = bt
	an = cs
	ao = ct
	ap = cu
	goto b
eV:
	dS = ch
	dT = ci
	dU = cj
	c5 = bU
	dV = bU
	dW = i1
	dX = ck
	dY = br
	dZ = cl
	c6 = bV
	d0 = cm
	d1 = cn
	d2 = co
	d3 = cp
	bH = cq
	d4 = bs
	cx = cr
	d5 = bt
	d6 = cs
	c7 = ct
	d7 = cu
	c8 = bs
	goto k
cn:
	e3 = i3
	goto co
cp:
	i4 = oy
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
	i5 = -1
eX:
	c0 = i5
	bW = aG + 1
	c1 = oC
	goto i
eW:
	i5 = gF
	goto eX
ct:
	m.StepsLeft = b - 1
	oE = Fn4668(m, aG, aK, cv)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		u = dB
		v = dC
		w = cv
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
		i6 = e4
		goto cC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cY)))
	e5 = oI
	goto cy
cz:
	m.StepsLeft = b - 1
	oK = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, aG, aK, cv)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		u = dB
		v = dC
		w = cv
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
	i7 = -1
	i8 = aG + 1
	goto cE
cF:
	oP = base.B2i32(c0 == 39)
	if c0 == 39 {
		gH = oP
		dQ = bW
		e6 = c1
		goto t
	}
	i9 = base.B2i32(uint32(bW) < uint32(aK))
	if uint32(bW) < uint32(aK) {
		gD = i9
		aG = bW
		gE = c1
		goto cr
	}
	ja = i9
	goto cG
cH:
	aT = dB
	aU = dC
	aV = cv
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
	jc = base.B2i32(uint32(as) <= uint32(aI))
	if uint32(as) <= uint32(aI) {
		aT = bu
		aU = bv
		aV = aH
		aW = cw
		aX = aI
		aY = jc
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
	gI = jc
	goto cK
cL:
	gJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	oT = base.B2i32(0 <= gJ)
	if 0 <= gJ {
		goto eY
	}
	jd = -1
eZ:
	dR = aI + 1
	gL = oT
	bG = jd
	goto cS
eY:
	jd = gJ
	goto eZ
cM:
	m.StepsLeft = b - 1
	oV = Fn4668(m, aI, as, aH)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		u = bu
		v = bv
		w = aH
		x = cw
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
		jg = c3
		jh = oY
		ji = c2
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
		x = cw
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
	je = o1
	goto cR
cT:
	o4 = base.B2i32(bG == 33)
	if bG == 33 {
		aT = bu
		aU = bv
		aV = aH
		aW = cw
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
	jf = base.B2i32(bG == 61)
	if bG == 61 {
		dS = bu
		dT = bv
		dU = aH
		c5 = cw
		dV = jf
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
		cx = bB
		d5 = bC
		d6 = bD
		c7 = bE
		d7 = bF
		c8 = aQ
		goto k
	}
	gM = jf
	e9 = dR
	fa = aQ
	fb = bG
	goto cX
cV:
	jj = jg
	goto cW
cY:
	fc = cw
	goto cZ
c0:
	jk = o6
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
	jl = -1
e1:
	ff = pa
	bX = jl
	bY = aJ + 1
	goto j
e0:
	jl = gP
	goto e1
c4:
	m.StepsLeft = b - 1
	pc = Fn4668(m, aJ, as, aH)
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
		jm = fd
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
	jn = -1
	jo = aJ + 1
	goto df
dg:
	pn = base.B2i32(bX == 62)
	if bX == 62 {
		gR = pn
		gS = bX
		fg = bY
		goto u
	}
	jp = base.B2i32(uint32(bY) < uint32(as))
	if uint32(bY) < uint32(as) {
		gN = jp
		gO = bX
		aJ = bY
		goto c2
	}
	jq = jp
	goto dh
di:
	jr = gR
	goto dj
dk:
	js = a0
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
		kk = cx
		kl = d5
		km = d6
		kn = c7
		ko = d7
		goto ds
	}
	fh = 0
	jt = int32(uint32(bH) >> 3)
	fi = bH & 7
	ju = base.B2i32(fi == fh)
	if ju == fh {
		goto e2
	}
	gT = fh
	jx = ju
e3:
	ps = int32(int64(c6<<(uint(fi)%32)) | int64(gT))
	*(*uint8)(unsafe.Add(a, uint32(cx+jt))) = uint8(ps)
	jy = c5
	jz = gT
	jA = fh
	jB = c8
	jC = fi
	jD = bH + 1
	jE = jx
	goto dn
e2:
	jv = -1
	jw = int32(int64(jv<<(uint(fi)%32)) ^ int64(jv))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(jt+cx))))
	gT = jw & pr
	jx = jw
	goto e3
do:
	jF = base.B2i32(uint32(U) < uint32(V))
	if uint32(U) < uint32(V) {
		g = X
		o = Y
		d = Z
		fB = jF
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
	jG = jF
	goto dp
dr:
	gV = fj + 12
	pv = *(*int32)(unsafe.Add(a, uint32(gV)))
	if pv == 0 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(gV))) = j1
	if gW == j1 {
		goto y
	}
	pw = *(*int32)(unsafe.Add(a, uint32(gW+8)))
	j2 = gW + 4
	px = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int64)(unsafe.Add(a, uint32(j2))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, px, pw)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = fj + 16
	m.StepsLeft = b
	return gU
dt:
	pz = *(*int32)(unsafe.Add(a, _consts[48]))
	gX = pz
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5099(m, gX, 25198094, 0)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		u = gX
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
func Fn10627(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hh, qA, g, qB, bm, hi, aU, qC, am, qD, qE, qF, bn, qG, h, d4 int32
	var qH, qI, bo, hj, d5, an, f, hk, bp, cC, qJ, d6, hl, d7, bq, w int32
	var br, aV, hm, d8, bs, ao, hn, ho, bt, hp, hq, hr, bu, hs, ht, d9 int32
	var H, cD, aW, cE, i, hu, hv, ea, eb, ec, ed, ee, ef, hw, hx, eg int32
	var hy, hz, hA, eh, ei, ej, ek, hB, bv, hC, hD, Z, ap, hE, cF, hF int32
	var qK, hG, hH, el, cG, hI, qL, hJ, hK, cH, qM, em, hL, en, qN, cI int32
	var eo, bw, ep, eq, hM, qO, hN, hO, er, bx, es, hP, hQ, qP, hR, et int32
	var qQ, eu, cJ, hS, ev, qR, hT, hU, hV, hW, by, bz, aX, hX, aY, hY int32
	var qS, qT, hZ, qU, aa, aZ, S, aq, cK, cL, ew, ex, bA, h0, h1, ey int32
	var qV, h2, a0, h3, h4, h5, ar, qW, bB, h6, ez, eA, h7, h8, h9, ia int32
	var eB, eC, bC, cM, bD, eD, bE, ib, eE, ic, eF, as, I, bF, id, T int32
	var bG, ie, ig, bH, cN, ih, ii, ij, a1, ik, il, im, eG, qX, in, a2 int32
	var io, ip, iq, at, qY, bI, ir, eH, eI, is, it, iu, iv, eJ, eK, bJ int32
	var cO, bK, eL, bL, iw, eM, ix, eN, au, J, bM, iy, U, bN, iz, iA int32
	var bO, cP, iB, iC, iD, cQ, iE, n, q, iF, av, iG, iH, iI, eO, qZ int32
	var iJ, a3, iK, iL, iM, aw, q0, bP, iN, eP, eQ, iO, iP, iQ, iR, eR int32
	var eS, bQ, cR, bR, eT, bS, iS, eU, iT, eV, ax, K, bT, iU, V, bU int32
	var iV, iW, bV, cS, iX, iY, iZ, cT, r, i0, i1, i2, i3, cU, eW, i4 int32
	var i5, q1, bW, q2, eX, a4, q3, eY, a5, q4, eZ, a6, q5, e0, e1, i6 int32
	var i7, i8, i9, bX, e2, e3, bY, bZ, b0, e4, cV, q6, ja, e5, cW, e6 int32
	var jb, jc, jd, je, jf, jg, cX, ab, jh, e7, e8, ji, e9, jj, jk, jl int32
	var jm, jn, fa, fb, jo, jp, jq, fc, jr, js, fd, cY, o, fe, cZ, q7 int32
	var jt, ff, c0, fg, ju, jv, jw, jx, jy, jz, c1, ac, jA, fh, fi, jB int32
	var fj, jC, jD, jE, jF, jG, fk, fl, jH, jI, jJ, fm, jK, jL, fn, c2 int32
	var c, jM, fo, jN, jO, c3, jP, jQ, jR, fp, jS, a7, fq, jT, jU, jV int32
	var ay, jW, jX, jY, jZ, j0, j1, j2, c4, j3, j4, q8, j5, q9, fr, b1 int32
	var j6, j7, ra, fs, c5, a8, j8, j9, a9, ft, ka, kb, kc, az, kd, ke int32
	var kf, kg, kh, ki, kj, c6, kk, kl, rb, km, rc, fu, b2, kn, ko, rd int32
	var fv, c7, c8, j, p, x, aA, kp, ba, fw, kq, kr, ks, aB, kt, ku int32
	var kv, kw, kx, ky, kz, c9, kA, kB, re, kC, rf, fx, b3, kD, kE, rg int32
	var fy, da, W, kF, fz, kG, db, kH, kI, kJ, kK, kL, kM, fA, b4, l int32
	var kN, kO, kP, kQ, L, kR, b5, kS, fB, kT, fC, fD, rh, kU, dc, dd int32
	var fE, kV, kW, ri, rj, kX, fF, fG, rk, kY, kZ, b6, b7, b8, k0, k1 int32
	var k2, fH, fI, k3, k4, de, fJ, k5, k6, k7, k8, rl, k9, fK, fL, rm int32
	var la, lb, fM, b9, lc, rn, ro, df, ld, bb, fN, le, lf, lg, aC, lh int32
	var li, lj, lk, ll, lm, ln, dg, lo, lp, rp, lq, rq, fO, ca, lr, ls int32
	var rr, fP, dh, di, fQ, dj, rs, lt, fR, dk, fS, lu, lv, lw, lx, ly int32
	var lz, dl, ad, lA, fT, fU, lB, fV, lC, lD, lE, lF, lG, fW, fX, lH int32
	var lI, lJ, fY, lK, lL, fZ, dm, ae, lM, f0, s, rt, f1, lN, dn, f2 int32
	var ru, lO, f3, lP, lQ, lR, lS, lT, lU, do, aD, lV, f4, f5, lW, lX int32
	var lY, f6, lZ, l6, dp, l7, l8, l9, e, d, k, y, f7, ma, mb, mc int32
	var md, N, me, cb, mf, f8, mg, f9, ga, rv, mh, dq, dr, gb, mi, mj int32
	var rw, rx, mk, gc, gd, ry, ml, mm, cc, cd, ce, mn, mo, mp, ge, gf int32
	var mq, mr, ds, gg, ms, mt, mu, mv, rz, mw, gh, gi, rA, mx, my, gj int32
	var X, mz, mA, rB, mB, mC, mD, mE, gk, mF, gl, mG, mH, mI, cf, cg int32
	var rC, rD, mJ, mK, mL, mM, gm, mN, gn, mO, mP, mQ, aE, t, rE, mR int32
	var rF, rG, dt, gp, rH, mS, gq, mT, mU, mV, mW, mX, mY, du, aF, mZ int32
	var gr, gs, m0, m1, m2, gt, m3, m4, u, m5, gu, m6, m7, dv, m8, m9 int32
	var na, rI, nb, nc, bc, gv, nd, ne, nf, aG, ng, nh, ni, nj, nk, nl int32
	var nm, dw, nn, no, rJ, np, rK, gw, ch, nq, nr, rL, gx, dx, aH, ns int32
	var bd, gy, nt, nu, nv, aI, nw, nx, ny, nz, nA, nB, nC, dy, nD, nE int32
	var rM, nF, rN, gz, ci, nG, nH, rO, gA, dz, cj, nI, be, gB, nJ, nK int32
	var nL, aJ, nM, nN, nO, nP, nQ, nR, nS, dA, nT, nU, rP, nV, rQ, gC int32
	var ck, nW, nX, rR, gD, dB, cl, nY, bf, gE, nZ, n0, n1, aK, n2, n3 int32
	var n4, n5, n6, n7, n8, dC, n9, oa, rS, ob, rT, gF, cm, oc, od, rU int32
	var gG, dD, dE, oe, of, bg, af, bh, cn, og, dF, gH, rV, oh, gI, oi int32
	var oj, ok, ol, om, on, dG, aL, oo, gJ, gK, op, oq, or, gL, os, ot int32
	var z, ou, gM, ov, ow, dH, ox, oy, oz, gN, oA, rW, aM, aN, gO, rX int32
	var co, cp, cq, dI, dJ, gP, gQ, rY, oB, oC, rZ, oD, oE, bi, bj, bk int32
	var ag, ah, ai, aj, Y, ak, aO, dK, dL, cr, dM, cs, dN, oF, dO, dP int32
	var dQ, dR, r0, oG, aP, aQ, aR, A, O, P, Q, B, R, v, C, D int32
	var oH, E, F int32
	var ct, r1, al, oI, cu, oJ, oK, r2, oL, r3, dS, oM, r4, oN, r5, oO int64
	var gR, oP, oQ, r6, oR, oS, gS, cv, oT, oU, r7, oV, r8, dT, oW, r9 int64
	var oX, sa, oY, gT, oZ, o0, sb, o1, o2, gU, cw, o3, o4, sc, o5, sd int64
	var dU, o6, se, o7, sf, o8, gV, o9, pa, sg, pb, pc, gW, pd, pe, pf int64
	var sh, si, pg, ph, pi, pj, sj, sk, pk, cx, pl, pm, sl, pn, sm, dV int64
	var po, sn, pp, so, pq, gX, pr, ps, sp, pt, pu, gY, pv, pw, px, sq int64
	var sr, py, pz, pA, pB, ss, st, pC, cy, pD, pE, su, pF, sv, dW, pG int64
	var sw, pH, sx, pI, gZ, pJ, pK, sy, pL, pM, g0, cz, pN, pO, sz, pP int64
	var sA, dX, pQ, sB, pR, sC, pS, g1, pT, pU, sD, pV, pW, g2, cA, pX int64
	var pY, sE, pZ, sF, dY, p0, sG, p1, sH, p2, g3, p3, p4, sI, p5, p6 int64
	var g4, cB, p7, p8, sJ, p9, sK, dZ, qa, sL, qb, sM, qc, g5, qd, qe int64
	var sN, qf, qg, g6 int64
	var qh, G, d0, sO, qi, qj, g7, sP, g8, qk, sQ, ql, g9, sR, ha, bl float64
	var aS, d1, qm, qn, qo, qp, hb, hc, qq, qr, qs, qt, qu, d2, qv, qw float64
	var hd, d3, aT, he, qx, qy, hf, hg, qz float64
	_, _, _, _, _, _, _, _, _, _ = qB, qJ, qW, qY, q0, q2, q3, q4, q5, rE
	hh = 0
	qA = m.G0
	g = qA - 16
	m.G0 = g
	ct = base.I64_reinterpret_f64(l0)
	r1 = int64(uint64(ct) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(r1)
	qh = base.F64_abs(l0)
	qB = base.B2i32(ct < 0)
	if ct < 0 {
		goto a4
	}
	al = ct
a5:
	bm = base.I32_wrap_i64(int64(uint64(al) >> 32))
	hi = 2146435072
	if bm&hi == hi {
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
	h = Fn10620(m, G, g+8, g+12)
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
	qH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = qH + qI
	if 33 <= bo+1074 {
		goto bb
	}
	hj = base.I32_wrap_i64(al) << (uint(-1042-bo) % 32)
bc:
	oI = base.I64_reinterpret_f64(base.F64_convert_i32_u(hj)) - 139611588448485376
	d5 = bo - 1
bd:
	d0 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(d5), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(oI), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	an = base.I32_trunc_sat_f64_s(d0) - base.F64_ne(d0, base.F64_trunc(d0))&base.F64_lt(d0, float64(0))
	if 22 < uint32(an) {
		f = an
		goto J
	}
	sO = *(*float64)(unsafe.Add(a, uint32(an<<3)+uint32(_consts[49])))
	if base.F64_lt(G, sO) == 0 {
		f = an
		goto J
	}
	f = an - 1
J:
	hk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = hk + (d5 ^ -1)
	cC = 0
	qJ = base.B2i32(cC <= bp)
	if cC <= bp {
		goto be
	}
	d6 = cC
bf:
	hl = 0
	if cC <= bp {
		goto bg
	}
	d7 = hl - bp
bh:
	if 0 <= f {
		goto bi
	}
	bq = d6
	w = d7 - f
	br = hh
	aV = 0 - f
bj:
	hm = -1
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
		hn = d8
		goto K
	case 3:
		hp = d8
		goto L
	default:
		d9 = 18
		H = hm
		cD = d8
		aW = hm
		cE = hh
	}
M:
	m.StepsLeft = b - 1
	i = Fn12768(m, d9+1)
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
	hy = 0
	hz = hy - f
	sQ = *(*float64)(unsafe.Add(a, uint32(hz&15<<3)+uint32(_consts[49])))
	ql = base.F64_mul(G, sQ)
	hA = hz >> 4
	if hA == hy {
		bv = eg
		bl = ql
		goto s
	}
	eh = hA
	ei = 27881584
	ej = eg
	g9 = ql
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh&1 != 0 {
		goto bu
	}
	ek = ej
	ha = g9
bv:
	hB = eh >> 1
	if hB != 0 {
		eh = hB
		ei = ei + 8
		ej = ek
		g9 = ha
		goto bt
	}
	bv = ek
	bl = ha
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
	hC = 1
	hD = bv + hC
	aS = base.F64_mul(bl, float64(10))
	Z = f - hC
	ap = aW
bw:
	d1 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(hD), aS), float64(7))) - 234187180623265792)
	if ap == 0 {
		goto bx
	}
	cF = i + 1
	qn = *(*float64)(unsafe.Add(a, uint32(ap<<3)+uint32(_consts[50])))
	if cD != 0 {
		goto by
	}
	cH = base.I32_trunc_sat_f64_s(aS)
	qM = cH + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qM)
	qu = base.F64_mul(qn, d1)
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
	qv = d2
	hL = ap
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qw = base.F64_mul(qv, float64(10))
	en = base.I32_trunc_sat_f64_s(qw)
	qN = en + 48
	*(*uint8)(unsafe.Add(a, uint32(em+i))) = uint8(qN)
	cI = em + 1
	hd = base.F64_sub(qw, base.F64_convert_i32_s(en))
	if base.F64_ne(hd, float64(0)) != 0 {
		goto bA
	}
	eo = cI
bB:
	if cI != eo {
		em = cI
		qv = hd
		hL = eo
		goto bz
	}
	bw = cI + i
	ep = en
	d3 = hd
N:
	if base.F64_gt(d3, base.F64_add(qu, float64(0.5))) != 0 {
		bz = bw
		aX = Z
		goto i
	}
	if base.F64_lt(d3, base.F64_sub(float64(0.5), qu)) == 0 {
		goto bC
	}
	eq = bw + 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = eq - 1
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eq-2))))
	if qO == 48 {
		eq = hM
		goto bD
	}
	v = hM
	C = h
	D = Z
a:
	m.StepsLeft = b - 1
	Fn12771(m, C)
	a = m.M
	b = m.StepsLeft
	oH = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(oH)
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + 1
	if l5 == oH {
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
O:
	if A == 0 {
		v = O
		C = Q
		D = R
		goto a
	}
	if B == 0 {
		goto bF
	}
	if A != B {
		m.StepsLeft = b - 1
		Fn12771(m, B)
		a = m.M
		b = m.StepsLeft
	}
bF:
	m.StepsLeft = b - 1
	Fn12771(m, A)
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
	r0 = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r0)
	oG = 1
	A = dO
	O = i + oG
	P = dP
	Q = dQ
	B = 0
	R = dR + oG
	goto c
bG:
	dN = 0
	if H < dN {
		goto bH
	}
	oF = 0
	if base.F64_le(G, base.F64_mul(aT, float64(5))) != 0 {
		aP = dN
		aQ = oF
		aR = h
		goto d
	}
	dO = dN
	dP = oF
	dQ = h
	dR = f
	goto k
g:
	E = 0
	F = cs
	goto b
a4:
	al = base.I64_reinterpret_f64(qh)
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
	aU = Fn12768(m, 9)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		cs = g
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+1)) = 34186468354778734
	qC = 73
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(qC)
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
	am = Fn12768(m, 4)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		cs = g
		goto g
	}
	qD = 78
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(qD)
	qE = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(am)+1)) = uint16(qE)
	qF = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(am)+3)) = uint8(qF)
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
	G = qh
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	bn = Fn12768(m, 2)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		cs = g
		goto g
	}
	qG = 48
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(qG)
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
	oI = al&4503599627370495 | 4607182418800017408
	d5 = d4 - 1023
	goto bd
bb:
	hj = int32(int64(bm<<(uint(-1010-bo)%32)) | int64(int32(uint32(base.I32_wrap_i64(al))>>(uint(bo+1042)%32))))
	goto bc
be:
	d6 = bp
	goto bf
bg:
	d7 = hl
	goto bh
bi:
	bq = d6 + f
	w = d7
	br = f
	aV = 0
	goto bj
L:
	hq = 0
	hr = f + 1
	bu = l2 + hr
	if base.B2i32(hr < hq) != base.B2i32(bu < l2) {
		goto bI
	}
	hs = 1
	if bu <= hs {
		goto bJ
	}
	ht = bu
bK:
	d9 = ht
	H = bu
	cD = hp
	aW = bu - 1
	cE = l2
	goto M
bp:
	hp = 0
	goto L
K:
	ho = 1
	if l2 <= ho {
		goto bL
	}
	bt = l2
bM:
	d9 = bt
	H = bt
	cD = hn
	aW = bt
	cE = bt
	goto M
bo:
	hn = 0
	goto K
bk:
	bs = l1
	goto bl
bm:
	ao = bs
	goto bn
bL:
	bt = ho
	goto bM
bI:
	m.StepsLeft = b - 1
	Fn12771(m, h)
	a = m.M
	b = m.StepsLeft
	E = hq
	F = g
	goto b
bJ:
	ht = hs
	goto bK
bq:
	m.StepsLeft = b - 1
	Fn12771(m, h)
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
	Fn12771(m, i)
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
	il = 0
	im = aV & 3
	if im != 0 {
		goto bS
	}
	a2 = h
bT:
	io = int32(uint32(aV) >> 2)
	if io == 0 {
		goto bU
	}
	ip = *(*int32)(unsafe.Add(a, _consts[53]))
	if ip != 0 {
		goto bV
	}
	iq = *(*int32)(unsafe.Add(a, _consts[53]))
	if iq != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	at = Fn12767(m, 28)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto bX
	}
	if a2 != 0 {
		iC = a2
		goto R
	}
v:
	iD = 0
bY:
	cQ = iD
S:
	if cQ != 0 {
		n = aa
		q = cQ
		goto u
	}
	iE = 0
	Y = aa
	ak = iE
	aO = iE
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
	Fn12771(m, aO)
	a = m.M
	b = m.StepsLeft
	dK = Y
	dL = ak
w:
	m.StepsLeft = b - 1
	Fn12771(m, dK)
	a = m.M
	b = m.StepsLeft
	cr = dL
	dM = g
	goto l
i:
	hX = 1
	aY = bz - hX
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if hY != 57 {
		goto b0
	}
	if aY != i {
		aY = aY - 1
		goto bZ
	}
	qS = 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qS)
	qT = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qT)
	v = i + hX
	C = h
	D = aX + 1
	goto a
T:
	aT = *(*float64)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[49])))
	hR = 0
	if base.B2i32(cE < hR)&base.B2i32(H <= hR) != 0 {
		goto bG
	}
	et = base.I32_trunc_sat_f64_s(base.F64_div(G, aT))
	qQ = et + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qQ)
	eu = i + 1
	he = base.F64_sub(G, base.F64_mul(base.F64_convert_i32_s(et), aT))
	if base.F64_eq(he, float64(0)) != 0 {
		v = eu
		C = h
		D = f
		goto a
	}
	if H != 1 {
		goto b1
	}
	hg = he
	hW = et
	by = eu
b2:
	qz = base.F64_add(hg, hg)
	if base.F64_lt(aT, qz) != 0 {
		goto b3
	}
	if base.F64_ne(qz, aT) != 0 {
		v = by
		C = h
		D = f
		goto a
	}
	if hW&1 == 0 {
		v = by
		C = h
		D = f
		goto a
	}
	bz = by
	aX = f
	goto i
b4:
	hQ = 0
	if 14 < f {
		goto b5
	}
	qP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qP < 0 {
		aa = hQ
		aZ = w
		S = bq
		aq = er
		cK = 1
		goto m
	}
	goto T
b6:
	m.StepsLeft = b - 1
	bx = Fn12768(m, 28)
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
	es = hN + 1075
b8:
	hP = 0
	aa = bx
	aZ = es + w
	S = es + bq
	aq = hP
	cK = hP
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
	hN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(f <= 14)&base.B2i32(0 <= hN) != 0 {
		goto T
	}
	if cD != 0 {
		goto b6
	}
	hO = 0
	aa = hO
	aZ = w
	S = bq
	aq = 1
	cK = hO
	goto m
br:
	hu = int32(uint32(f) >> 4)
	hv = 3
	if f&256 == 0 {
		goto b9
	}
	ea = hu & 15
	eb = hv
	qi = base.F64_div(G, float64(1e+256))
ca:
	qj = *(*float64)(unsafe.Add(a, uint32(f&15<<(uint(hv)%32))+uint32(_consts[49])))
	if ea != 0 {
		goto cb
	}
	hx = eb
	qk = qj
cc:
	bv = hx
	bl = base.F64_div(qi, qk)
	goto s
b9:
	ea = hu
	eb = 2
	qi = G
	goto ca
cb:
	ec = ea
	ed = 27881584
	ee = eb
	g7 = qj
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec&1 != 0 {
		goto ce
	}
	ef = ee
	g8 = g7
cf:
	hw = int32(uint32(ec) >> 1)
	if hw != 0 {
		ec = hw
		ed = ed + 8
		ee = ef
		g7 = g8
		goto cd
	}
	hx = ef
	qk = g8
	goto cc
ce:
	sP = *(*float64)(unsafe.Add(a, uint32(ed)))
	ef = ee + 1
	g8 = base.F64_mul(g7, sP)
	goto cf
bs:
	bv = eg
	bl = G
	goto s
bu:
	sR = *(*float64)(unsafe.Add(a, uint32(ei)))
	ek = ej + 1
	ha = base.F64_mul(g9, sR)
	goto bv
t:
	hD = bv
	aS = bl
	Z = f
	ap = H
	goto bw
bx:
	hE = 0
	qm = base.F64_add(aS, float64(-5))
	if base.F64_lt(d1, qm) != 0 {
		goto cg
	}
	if base.F64_lt(qm, base.F64_neg(d1)) == 0 {
		goto h
	}
	aP = hE
	aQ = 0
	aR = h
	goto d
cg:
	dO = hE
	dP = 0
	dQ = h
	dR = Z
	goto k
by:
	hF = base.I32_trunc_sat_f64_s(aS)
	qK = hF + 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(qK)
	qo = base.F64_sub(aS, base.F64_convert_i32_s(hF))
	qp = base.F64_sub(base.F64_div(float64(0.5), qn), d1)
	if base.F64_lt(qo, qp) != 0 {
		goto ch
	}
	hG = 1
	if ap <= hG {
		goto ci
	}
	hH = ap
cj:
	el = hH - 1
	cG = cF
	hb = qo
	hc = qp
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_lt(base.F64_sub(float64(1), hb), hc) != 0 {
		bz = cG
		aX = Z
		goto i
	}
	if el == 0 {
		goto h
	}
	qq = float64(10)
	qr = base.F64_mul(hb, qq)
	hI = base.I32_trunc_sat_f64_s(qr)
	qL = hI + 48
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(qL)
	hJ = 1
	hK = cG + hJ
	qs = base.F64_sub(qr, base.F64_convert_i32_s(hI))
	qt = base.F64_mul(hc, qq)
	if base.F64_lt(qs, qt) == 0 {
		el = el - hJ
		cG = hK
		hb = qs
		hc = qt
		goto ck
	}
	v = hK
	C = h
	D = Z
	goto a
ch:
	v = cF
	C = h
	D = Z
	goto a
ci:
	hH = hG
	goto cj
bA:
	eo = hL
	goto bB
b7:
	es = 54 - hk
	goto b8
b5:
	aa = hQ
	aZ = w
	S = bq
	aq = er
	cK = 1
	goto m
b1:
	qx = he
	cJ = eu
	hS = H - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = base.F64_mul(qx, float64(10))
	ev = base.I32_trunc_sat_f64_s(base.F64_div(qy, aT))
	qR = ev + 48
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(qR)
	hf = base.F64_sub(qy, base.F64_mul(base.F64_convert_i32_s(ev), aT))
	if base.F64_eq(hf, float64(0)) != 0 {
		goto cm
	}
	hT = 1
	hU = cJ + hT
	hV = hS - hT
	if hV != 0 {
		qx = hf
		cJ = hU
		hS = hV
		goto cl
	}
	hg = hf
	hW = ev
	by = hU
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
	hZ = 1
	qU = hY + hZ
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(qU)
	v = aY + hZ
	C = h
	D = aX
	goto a
bP:
	cL = w
	goto bQ
u:
	iF = 0
	m.StepsLeft = b - 1
	av = Fn12768(m, 28)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		Y = n
		ak = q
		aO = iF
		goto n
	}
	iG = 1
	*(*int32)(unsafe.Add(a, uint32(av+20))) = iG
	*(*int64)(unsafe.Add(a, uint32(av+4))) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(av+12))) = 4294967296
	if 0 < br {
		goto cn
	}
	r = av
co:
	i0 = base.I32_wrap_i64(al)
	i1 = 0
	i2 = base.B2i32(1 < ao)&aq | base.B2i32(i0|bm&1048575 != i1) | base.B2i32(uint64(al) < 9007199254740992)
	i3 = base.B2i32(i2 == i1)
	cU = ex + i3
	eW = ew + i3
	if br != 0 {
		goto cp
	}
	i8 = iG
cq:
	i9 = (cU + i8) & 31
	if i9 != 0 {
		goto cr
	}
	bX = 0
cs:
	if 5 <= uint32(bX) {
		goto ct
	}
	if bX == 4 {
		bY = eW
		bZ = cU
		b0 = bA
		goto U
	}
	e3 = bX + 28
	bY = eW + e3
	bZ = e3 + cU
	b0 = e3 + bA
U:
	if bY <= 0 {
		o = q
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	cV = q + 20
	q6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if q6 != 0 {
		goto W
	}
	if 2 <= e4 {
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
	Fn12771(m, ah)
	a = m.M
	b = m.StepsLeft
	Y = ag
	ak = ai
	aO = aj
	goto n
bR:
	h0 = 0
	h1 = aV & 3
	if h1 != 0 {
		goto cu
	}
	a0 = aa
cv:
	h3 = int32(uint32(aV) >> 2)
	if h3 == 0 {
		goto cw
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if h4 != 0 {
		goto cx
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if h5 != 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	ar = Fn12767(m, 28)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto cz
	}
	if a0 != 0 {
		ii = a0
		goto Y
	}
x:
	ij = 0
cA:
	a1 = ij
Z:
	if a1 == 0 {
		cr = h
		dM = g
		goto l
	}
	m.StepsLeft = b - 1
	ik = Fn10622(m, a1, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12771(m, h)
	a = m.M
	b = m.StepsLeft
	if ik != 0 {
		goto cB
	}
	dK = a1
	dL = 0
	goto w
cu:
	ey = 0
	qV = *(*int32)(unsafe.Add(a, uint32(h1<<2)+uint32(_consts[54])))
	m.StepsLeft = b - 1
	h2 = Fn10619(m, aa, qV, ey)
	a = m.M
	b = m.StepsLeft
	if h2 == ey {
		ij = ey
		goto cA
	}
	a0 = h2
	goto cv
cw:
	a1 = a0
	goto Z
Y:
	m.StepsLeft = b - 1
	Fn12770(m, ii)
	a = m.M
	b = m.StepsLeft
	goto x
aa:
	eB = a0
	bC = a0
	bD = h7
	bE = h9
	eE = h8
	eF = h3
	ia = eB
	eC = bC
	cM = bD
	eD = bE
	ib = eE
	ic = eF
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
	bF = ic
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF&1 == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	id = Fn10622(m, as, I)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto cE
	}
cF:
	if id == 0 {
		goto x
	}
	T = id
cG:
	bG = int32(uint32(bF) >> 1)
	if bG == 0 {
		goto cH
	}
	ie = *(*int32)(unsafe.Add(a, uint32(I)))
	if ie != 0 {
		as = T
		I = ie
		bF = bG
		goto y
	}
	ig = *(*int32)(unsafe.Add(a, uint32(I)))
	if ig != 0 {
		as = T
		I = ig
		bF = bG
		goto y
	}
	m.StepsLeft = b - 1
	bH = Fn10622(m, I, I)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto cI
	}
	if T == 0 {
		goto x
	}
	ii = T
	goto Y
z:
	h7 = ez
	h8 = eA
	h9 = 1
	goto aa
cx:
	ez = h4
	eA = h0
	goto z
cy:
	ez = h5
	eA = h0
	goto z
cz:
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(ar+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(ar+16))) = 2684354560001
	qW = 28520512
	bB = *(*int32)(unsafe.Add(a, _consts[53]))
	if bB != 0 {
		goto cJ
	}
	h6 = ar
cK:
	*(*int32)(unsafe.Add(a, _consts[53])) = h6
	if bB == 0 {
		ez = ar
		eA = bB
		goto z
	}
	h7 = ar
	h8 = bB
	h9 = 0
	goto aa
cJ:
	h6 = bB
	goto cK
cC:
	m.StepsLeft = b - 1
	Fn12770(m, cM)
	a = m.M
	b = m.StepsLeft
	bC = ia
	bD = ib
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
	ia = eB
	eC = bC
	cM = bD
	eD = bE
	ib = eE
	ic = eF
	goto ab
cD:
	T = as
	goto cG
cE:
	m.StepsLeft = b - 1
	Fn12770(m, as)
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
	ih = bH
cN:
	*(*int32)(unsafe.Add(a, uint32(I))) = ih
	if cN != 0 {
		goto cL
	}
	as = T
	I = bH
	bF = bG
	goto y
cM:
	ih = cN
	goto cN
cB:
	n = a1
	q = ik
	goto u
bS:
	eG = 0
	qX = *(*int32)(unsafe.Add(a, uint32(im<<2)+uint32(_consts[54])))
	m.StepsLeft = b - 1
	in = Fn10619(m, h, qX, eG)
	a = m.M
	b = m.StepsLeft
	if in == eG {
		iD = eG
		goto bY
	}
	a2 = in
	goto bT
bU:
	cQ = a2
	goto S
R:
	m.StepsLeft = b - 1
	Fn12770(m, iC)
	a = m.M
	b = m.StepsLeft
	goto v
ac:
	eJ = a2
	bJ = a2
	bK = is
	bL = iu
	eM = it
	eN = io
	iv = eJ
	eK = bJ
	cO = bK
	eL = bL
	iw = eM
	ix = eN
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
	bM = ix
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM&1 == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	iy = Fn10622(m, au, J)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto cQ
	}
cR:
	if iy == 0 {
		goto v
	}
	U = iy
cS:
	bN = int32(uint32(bM) >> 1)
	if bN == 0 {
		goto cT
	}
	iz = *(*int32)(unsafe.Add(a, uint32(J)))
	if iz != 0 {
		au = U
		J = iz
		bM = bN
		goto A
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if iA != 0 {
		au = U
		J = iA
		bM = bN
		goto A
	}
	m.StepsLeft = b - 1
	bO = Fn10622(m, J, J)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto cU
	}
	if U == 0 {
		goto v
	}
	iC = U
	goto R
B:
	is = eH
	it = eI
	iu = 1
	goto ac
bV:
	eH = ip
	eI = il
	goto B
bW:
	eH = iq
	eI = il
	goto B
bX:
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(at+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(at+16))) = 2684354560001
	qY = 28520512
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	if bI != 0 {
		goto cV
	}
	ir = at
cW:
	*(*int32)(unsafe.Add(a, _consts[53])) = ir
	if bI == 0 {
		eH = at
		eI = bI
		goto B
	}
	is = at
	it = bI
	iu = 0
	goto ac
cV:
	ir = bI
	goto cW
cO:
	m.StepsLeft = b - 1
	Fn12770(m, cO)
	a = m.M
	b = m.StepsLeft
	bJ = iv
	bK = iw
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
	iv = eJ
	eK = bJ
	cO = bK
	eL = bL
	iw = eM
	ix = eN
	goto ad
cP:
	U = au
	goto cS
cQ:
	m.StepsLeft = b - 1
	Fn12770(m, au)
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
	iB = bO
cZ:
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	if cP != 0 {
		goto cX
	}
	au = U
	J = bO
	bM = bN
	goto A
cY:
	iB = cP
	goto cZ
cn:
	iH = 0
	iI = br & 3
	if iI != 0 {
		goto c0
	}
	a3 = av
c1:
	iK = int32(uint32(br) >> 2)
	if iK == 0 {
		goto c2
	}
	iL = *(*int32)(unsafe.Add(a, _consts[53]))
	if iL != 0 {
		goto c3
	}
	iM = *(*int32)(unsafe.Add(a, _consts[53]))
	if iM != 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	aw = Fn12767(m, 28)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto c5
	}
	if a3 != 0 {
		iY = a3
		goto ae
	}
C:
	iZ = 0
c6:
	cT = iZ
af:
	if cT == 0 {
		Y = n
		ak = q
		aO = iF
		goto n
	}
	r = cT
	goto co
c0:
	eO = 0
	qZ = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[54])))
	m.StepsLeft = b - 1
	iJ = Fn10619(m, av, qZ, eO)
	a = m.M
	b = m.StepsLeft
	if iJ == eO {
		iZ = eO
		goto c6
	}
	a3 = iJ
	goto c1
c2:
	cT = a3
	goto af
ae:
	m.StepsLeft = b - 1
	Fn12770(m, iY)
	a = m.M
	b = m.StepsLeft
	goto C
ag:
	eR = a3
	bQ = a3
	bR = iO
	bS = iQ
	eU = iP
	eV = iK
	iR = eR
	eS = bQ
	cR = bR
	eT = bS
	iS = eU
	iT = eV
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eT == 0 {
		goto c7
	}
	ax = eS
	K = cR
	bT = iT
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT&1 == 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	iU = Fn10622(m, ax, K)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto c9
	}
da:
	if iU == 0 {
		goto C
	}
	V = iU
db:
	bU = int32(uint32(bT) >> 1)
	if bU == 0 {
		goto dc
	}
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if iV != 0 {
		ax = V
		K = iV
		bT = bU
		goto D
	}
	iW = *(*int32)(unsafe.Add(a, uint32(K)))
	if iW != 0 {
		ax = V
		K = iW
		bT = bU
		goto D
	}
	m.StepsLeft = b - 1
	bV = Fn10622(m, K, K)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto dd
	}
	if V == 0 {
		goto C
	}
	iY = V
	goto ae
E:
	iO = eP
	iP = eQ
	iQ = 1
	goto ag
c3:
	eP = iL
	eQ = iH
	goto E
c4:
	eP = iM
	eQ = iH
	goto E
c5:
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(aw+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(aw+16))) = 2684354560001
	q0 = 28520512
	bP = *(*int32)(unsafe.Add(a, _consts[53]))
	if bP != 0 {
		goto de
	}
	iN = aw
df:
	*(*int32)(unsafe.Add(a, _consts[53])) = iN
	if bP == 0 {
		eP = aw
		eQ = bP
		goto E
	}
	iO = aw
	iP = bP
	iQ = 0
	goto ag
de:
	iN = bP
	goto df
c7:
	m.StepsLeft = b - 1
	Fn12770(m, cR)
	a = m.M
	b = m.StepsLeft
	bQ = iR
	bR = iS
	bS = 1
	eS = bQ
	cR = bR
	eT = bS
	goto ah
dg:
	eR = V
	bQ = V
	bR = bV
	bS = 0
	eU = cS
	eV = bU
	iR = eR
	eS = bQ
	cR = bR
	eT = bS
	iS = eU
	iT = eV
	goto ah
c8:
	V = ax
	goto db
c9:
	m.StepsLeft = b - 1
	Fn12770(m, ax)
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
	iX = bV
di:
	*(*int32)(unsafe.Add(a, uint32(K))) = iX
	if cS != 0 {
		goto dg
	}
	ax = V
	K = bV
	bT = bU
	goto D
dh:
	iX = cS
	goto di
cp:
	i4 = 16
	i5 = r + i4
	q1 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bW = *(*int32)(unsafe.Add(a, uint32(i5+q1<<2)))
	q2 = base.B2i32(uint32(bW) < 65536)
	if uint32(bW) < 65536 {
		goto dj
	}
	eX = 0
dk:
	if uint32(bW) < 65536 {
		goto dl
	}
	a4 = bW
dm:
	q3 = base.B2i32(uint32(a4) < 16777216)
	if uint32(a4) < 16777216 {
		goto dn
	}
	eY = eX
do:
	if uint32(a4) < 16777216 {
		goto dp
	}
	a5 = a4
dq:
	q4 = base.B2i32(uint32(a5) < 268435456)
	if uint32(a5) < 268435456 {
		goto dr
	}
	eZ = eY
ds:
	if uint32(a5) < 268435456 {
		goto dt
	}
	a6 = a5
du:
	q5 = base.B2i32(uint32(a6) < 1073741824)
	if uint32(a6) < 1073741824 {
		goto dv
	}
	e0 = eZ
dw:
	if uint32(a6) < 1073741824 {
		goto dx
	}
	e1 = a6
dy:
	if uint32(e1) < 1073741824 {
		goto dz
	}
	i6 = e0 + 1
dA:
	if e1 < 0 {
		goto dB
	}
	i7 = i6
dC:
	i8 = 32 - i7
	goto cq
dj:
	eX = i4
	goto dk
dl:
	a4 = bW << 16
	goto dm
dn:
	eY = eX | 8
	goto do
dp:
	a5 = a4 << 8
	goto dq
dr:
	eZ = eY | 4
	goto ds
dt:
	a6 = a5 << 4
	goto du
dv:
	e0 = eZ | 2
	goto dw
dx:
	e1 = a6 << 2
	goto dy
dz:
	i6 = 32
	goto dA
dB:
	i7 = e0
	goto dC
cr:
	bX = 32 - i9
	goto cs
ct:
	e2 = bX - 4
	bY = eW + e2
	bZ = e2 + cU
	b0 = e2 + bA
	goto U
V:
	if bZ <= 0 {
		c = r
		goto ai
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r+16)))
	cZ = r + 20
	q7 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if q7 != 0 {
		goto aj
	}
	if 2 <= fe {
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
	ja = *(*int32)(unsafe.Add(a, uint32(q+4)))
	e5 = int32(uint32(bY) >> 5)
	cW = e4 + e5
	e6 = cW + 1
	jb = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if jb < e6 {
		goto dD
	}
	cX = ja
dE:
	m.StepsLeft = b - 1
	ab = Fn12767(m, int32(int64(int32(4)<<(uint(cX)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = int32(1) << (uint(cX) % 32)
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = cX
	jh = ab + 20
	if e5 != 0 {
		goto dG
	}
	e8 = jh
dH:
	ji = e4 << 2
	e9 = bY & 31
	if e9 == 0 {
		goto dI
	}
	jn = 0
	fa = e8
	fb = cV
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = int32(int64(jo<<(uint(e9)%32)) | int64(jn))
	jp = 4
	jq = fa + jp
	fc = int32(uint32(jo) >> (uint(32-e9) % 32))
	jr = fb + jp
	if uint32(jr) < uint32(ji+cV) {
		jn = fc
		fa = jq
		fb = jr
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = fc
	if fc != 0 {
		goto dK
	}
	js = cW
dL:
	fd = js
al:
	*(*int32)(unsafe.Add(a, uint32(ab+16))) = fd
	m.StepsLeft = b - 1
	Fn12770(m, q)
	a = m.M
	b = m.StepsLeft
	cY = ab
	goto X
dD:
	jc = jb
	jd = ja
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = 1
	jf = jd + je
	jg = jc << (uint(je) % 32)
	if jg < e6 {
		jc = jg
		jd = jf
		goto dM
	}
	cX = jf
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn12770(m, q)
	a = m.M
	b = m.StepsLeft
	cY = 0
	goto X
dG:
	e7 = e5 << 2
	if e7 != 0 {
		goto dN
	}
dO:
	e8 = e7 + ab + 20
	goto dH
dN:
	base.MemoryFill(m, jh, int32(0), e7)
	goto dO
dI:
	jj = q + ji + 20
	jk = q + 24
	if uint32(jk) < uint32(jj) {
		goto dP
	}
	jl = jk
dQ:
	jm = (jl-q-21)&-4 + 4
	if jm == 0 {
		fd = cW
		goto al
	}
	base.MemoryCopy(m, e8, cV, jm)
	fd = cW
	goto al
dP:
	jl = jj
	goto dQ
dK:
	js = e6
	goto dL
ai:
	if uint32(an) < 23 {
		goto o
	}
	jM = 16
	fo = *(*int32)(unsafe.Add(a, uint32(o+jM)))
	jN = c + jM
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	if fo == jO {
		goto dR
	}
	if 0 <= fo-jO {
		goto o
	}
dS:
	fp = 0
	jS = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if a7 <= jS {
		goto dT
	}
	fq = a7
dU:
	jT = fq & 3
	jU = o + 20
	cu = base.I64_extend_i32_s(int32(10))
	oJ = base.I64_extend_i32_s(fp)
	if 4 <= a7 {
		goto dV
	}
	j2 = jU
	oP = oJ
dW:
	c4 = j2
	oQ = oP
	j3 = jT
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = int64(*(*uint32)(unsafe.Add(a, uint32(c4))))
	oR = r6*cu + oQ
	*(*uint32)(unsafe.Add(a, uint32(c4))) = uint32(oR)
	oS = int64(uint64(oR) >> 32)
	j4 = j3 - 1
	if j4 != 0 {
		c4 = c4 + 4
		oQ = oS
		j3 = j4
		goto dX
	}
	gS = oS
dY:
	if gS == 0 {
		goto dZ
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a7 < q8 {
		goto d0
	}
	j5 = 4
	q9 = *(*int32)(unsafe.Add(a, uint32(o+j5)))
	fr = q9 + 1
	m.StepsLeft = b - 1
	b1 = Fn12767(m, int32(int64(j5<<(uint(fr)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto d1
	}
	j6 = 8
	*(*int32)(unsafe.Add(a, uint32(b1+j6))) = int32(1) << (uint(fr) % 32)
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = fr
	j7 = b1 + 12
	*(*int64)(unsafe.Add(a, uint32(j7))) = 0
	ra = *(*int32)(unsafe.Add(a, uint32(o+16)))
	fs = ra<<2 + j6
	if fs == 0 {
		goto am
	}
	if fs == 0 {
		goto am
	}
	base.MemoryCopy(m, j7, o+12, fs)
am:
	m.StepsLeft = b - 1
	Fn12770(m, o)
	a = m.M
	b = m.StepsLeft
	c5 = b1
d2:
	*(*uint32)(unsafe.Add(a, uint32(c5+a7<<2+20))) = uint32(gS)
	*(*int32)(unsafe.Add(a, uint32(c5+16))) = a7 + 1
	a8 = c5
an:
	if a8 == 0 {
		bi = n
		bj = c
		bk = fp
		goto j
	}
	j8 = f - 1
	if aq != 0 {
		j = n
		p = a8
		x = j8
		aA = aW
		goto F
	}
	j9 = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if a9 <= j9 {
		goto d3
	}
	ft = a9
d4:
	ka = ft & 3
	kb = n + 20
	cv = base.I64_extend_i32_s(int32(10))
	oT = base.I64_extend_i32_s(int32(0))
	if 4 <= a9 {
		goto d5
	}
	kj = kb
	oZ = oT
d6:
	c6 = kj
	o0 = oZ
	kk = ka
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int64(*(*uint32)(unsafe.Add(a, uint32(c6))))
	o1 = sb*cv + o0
	*(*uint32)(unsafe.Add(a, uint32(c6))) = uint32(o1)
	o2 = int64(uint64(o1) >> 32)
	kl = kk - 1
	if kl != 0 {
		c6 = c6 + 4
		o0 = o2
		kk = kl
		goto d7
	}
	gU = o2
d8:
	if gU == 0 {
		goto d9
	}
	rb = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 < rb {
		goto ea
	}
	km = 4
	rc = *(*int32)(unsafe.Add(a, uint32(n+km)))
	fu = rc + 1
	m.StepsLeft = b - 1
	b2 = Fn12767(m, int32(int64(km<<(uint(fu)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto eb
	}
	kn = 8
	*(*int32)(unsafe.Add(a, uint32(b2+kn))) = int32(1) << (uint(fu) % 32)
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = fu
	ko = b2 + 12
	*(*int64)(unsafe.Add(a, uint32(ko))) = 0
	rd = *(*int32)(unsafe.Add(a, uint32(n+16)))
	fv = rd<<2 + kn
	if fv == 0 {
		goto ao
	}
	if fv == 0 {
		goto ao
	}
	base.MemoryCopy(m, ko, n+12, fv)
ao:
	m.StepsLeft = b - 1
	Fn12770(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = b2
ec:
	*(*uint32)(unsafe.Add(a, uint32(c7+a9<<2+20))) = uint32(gU)
	*(*int32)(unsafe.Add(a, uint32(c7+16))) = a9 + 1
	c8 = c7
ap:
	if c8 != 0 {
		j = c8
		p = a8
		x = j8
		aA = aW
		goto F
	}
	ag = 0
	ah = c
	ai = a8
	aj = fp
	goto e
aj:
	jt = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ff = int32(uint32(bZ) >> 5)
	c0 = fe + ff
	fg = c0 + 1
	ju = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if ju < fg {
		goto ed
	}
	c1 = jt
ee:
	m.StepsLeft = b - 1
	ac = Fn12767(m, int32(int64(int32(4)<<(uint(c1)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = int32(1) << (uint(c1) % 32)
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = c1
	jA = ac + 20
	if ff != 0 {
		goto eg
	}
	fi = jA
eh:
	jB = fe << 2
	fj = bZ & 31
	if fj == 0 {
		goto ei
	}
	jG = 0
	fk = fi
	fl = cZ
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = int32(int64(jH<<(uint(fj)%32)) | int64(jG))
	jI = 4
	jJ = fk + jI
	fm = int32(uint32(jH) >> (uint(32-fj) % 32))
	jK = fl + jI
	if uint32(jK) < uint32(jB+cZ) {
		jG = fm
		fk = jJ
		fl = jK
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = fm
	if fm != 0 {
		goto ek
	}
	jL = c0
el:
	fn = jL
aq:
	*(*int32)(unsafe.Add(a, uint32(ac+16))) = fn
	m.StepsLeft = b - 1
	Fn12770(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = ac
	goto ak
ed:
	jv = ju
	jw = jt
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = 1
	jy = jw + jx
	jz = jv << (uint(jx) % 32)
	if jz < fg {
		jv = jz
		jw = jy
		goto em
	}
	c1 = jy
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn12770(m, r)
	a = m.M
	b = m.StepsLeft
	c2 = 0
	goto ak
eg:
	fh = ff << 2
	if fh != 0 {
		goto en
	}
eo:
	fi = fh + ac + 20
	goto eh
en:
	base.MemoryFill(m, jA, int32(0), fh)
	goto eo
ei:
	jC = r + jB + 20
	jD = r + 24
	if uint32(jD) < uint32(jC) {
		goto ep
	}
	jE = jD
eq:
	jF = (jE-r-21)&-4 + 4
	if jF == 0 {
		fn = c0
		goto aq
	}
	base.MemoryCopy(m, fi, cZ, jF)
	fn = c0
	goto aq
ep:
	jE = jC
	goto eq
ek:
	jL = fg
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
	fQ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dj = j + 20
	rs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if rs != 0 {
		goto ar
	}
	if 2 <= fQ {
		goto ar
	}
	dm = j
as:
	if dm == 0 {
		oD = p
		goto at
	}
	ae = dm
ev:
	if i2 != 0 {
		l7 = ae
		goto au
	}
	lM = 4
	f0 = *(*int32)(unsafe.Add(a, uint32(ae+lM)))
	m.StepsLeft = b - 1
	s = Fn12767(m, int32(int64(lM<<(uint(f0)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto ew
	}
ex:
	if s == 0 {
		goto ey
	}
	rt = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	f1 = rt<<2 + 8
	if f1 == 0 {
		goto av
	}
	if f1 == 0 {
		goto av
	}
	lN = 12
	base.MemoryCopy(m, s+lN, ae+lN, f1)
av:
	dn = *(*int32)(unsafe.Add(a, uint32(s+16)))
	f2 = s + 20
	ru = *(*int32)(unsafe.Add(a, uint32(f2)))
	if ru != 0 {
		goto aw
	}
	if 2 <= dn {
		goto aw
	}
	dp = s
ax:
	if dp != 0 {
		l7 = dp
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
	c3 = fo << 2
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c3+o+16)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jN+c3)))
	if jP != jQ {
		goto eA
	}
	jR = c3 - 4
	if uint32(o+20) < uint32(o+jR+20) {
		c3 = jR
		goto ez
	}
	goto o
eA:
	if uint32(jQ) <= uint32(jP) {
		goto o
	}
	goto dS
dT:
	fq = jS
	goto dU
dV:
	jV = fq & 2147483644
	ay = jU
	oK = oJ
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	oL = r2*cu + oK
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(oL)
	jW = 4
	jX = ay + jW
	r3 = int64(*(*uint32)(unsafe.Add(a, uint32(jX))))
	dS = 32
	oM = r3*cu + int64(uint64(oL)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jX))) = uint32(oM)
	jY = ay + 8
	r4 = int64(*(*uint32)(unsafe.Add(a, uint32(jY))))
	oN = r4*cu + int64(uint64(oM)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jY))) = uint32(oN)
	jZ = ay + 12
	r5 = int64(*(*uint32)(unsafe.Add(a, uint32(jZ))))
	oO = r5*cu + int64(uint64(oN)>>(uint(dS)%64))
	*(*uint32)(unsafe.Add(a, uint32(jZ))) = uint32(oO)
	gR = int64(uint64(oO) >> (uint(dS) % 64))
	j0 = ay + 16
	j1 = jV - jW
	if j1 != 0 {
		jV = j1
		ay = j0
		oK = gR
		goto eB
	}
	if jT == 0 {
		gS = gR
		goto dY
	}
	j2 = j0
	oP = gR
	goto dW
dZ:
	a8 = o
	goto an
d0:
	c5 = o
	goto d2
d1:
	m.StepsLeft = b - 1
	Fn12770(m, o)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	goto an
d3:
	ft = j9
	goto d4
d5:
	kc = ft & 2147483644
	az = kb
	oU = oT
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	oV = r7*cv + oU
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(oV)
	kd = 4
	ke = az + kd
	r8 = int64(*(*uint32)(unsafe.Add(a, uint32(ke))))
	dT = 32
	oW = r8*cv + int64(uint64(oV)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(ke))) = uint32(oW)
	kf = az + 8
	r9 = int64(*(*uint32)(unsafe.Add(a, uint32(kf))))
	oX = r9*cv + int64(uint64(oW)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(kf))) = uint32(oX)
	kg = az + 12
	sa = int64(*(*uint32)(unsafe.Add(a, uint32(kg))))
	oY = sa*cv + int64(uint64(oX)>>(uint(dT)%64))
	*(*uint32)(unsafe.Add(a, uint32(kg))) = uint32(oY)
	gT = int64(uint64(oY) >> (uint(dT) % 64))
	kh = az + 16
	ki = kc - kd
	if ki != 0 {
		kc = ki
		az = kh
		oU = gT
		goto eC
	}
	if ka == 0 {
		gU = gT
		goto d8
	}
	kj = kh
	oZ = gT
	goto d6
d9:
	c8 = n
	goto ap
ea:
	c7 = n
	goto ec
eb:
	m.StepsLeft = b - 1
	Fn12770(m, n)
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
	kp = 1
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ba <= kp {
		goto eD
	}
	fw = ba
eE:
	kq = fw & 3
	kr = c + 20
	cw = base.I64_extend_i32_s(int32(5))
	o3 = base.I64_extend_i32_s(int32(0))
	if 4 <= ba {
		goto eF
	}
	kz = kr
	o9 = o3
eG:
	c9 = kz
	pa = o9
	kA = kq
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sg = int64(*(*uint32)(unsafe.Add(a, uint32(c9))))
	pb = sg*cw + pa
	*(*uint32)(unsafe.Add(a, uint32(c9))) = uint32(pb)
	pc = int64(uint64(pb) >> 32)
	kB = kA - 1
	if kB != 0 {
		c9 = c9 + 4
		pa = pc
		kA = kB
		goto eH
	}
	gW = pc
eI:
	if gW == 0 {
		goto eJ
	}
	re = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ba < re {
		goto eK
	}
	kC = 4
	rf = *(*int32)(unsafe.Add(a, uint32(c+kC)))
	fx = rf + 1
	m.StepsLeft = b - 1
	b3 = Fn12767(m, int32(int64(kC<<(uint(fx)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto eL
	}
	kD = 8
	*(*int32)(unsafe.Add(a, uint32(b3+kD))) = int32(1) << (uint(fx) % 32)
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = fx
	kE = b3 + 12
	*(*int64)(unsafe.Add(a, uint32(kE))) = 0
	rg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fy = rg<<2 + kD
	if fy == 0 {
		goto ay
	}
	if fy == 0 {
		goto ay
	}
	base.MemoryCopy(m, kE, c+12, fy)
ay:
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	da = b3
eM:
	*(*uint32)(unsafe.Add(a, uint32(da+ba<<2+20))) = uint32(gW)
	*(*int32)(unsafe.Add(a, uint32(da+16))) = ba + 1
	W = da
az:
	kF = 16
	fz = *(*int32)(unsafe.Add(a, uint32(p+kF)))
	kG = *(*int32)(unsafe.Add(a, uint32(W+kF)))
	if fz == kG {
		goto eN
	}
	if 0 < fz-kG {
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
	fw = kp
	goto eE
eF:
	ks = fw & 2147483644
	aB = kr
	o4 = o3
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sc = int64(*(*uint32)(unsafe.Add(a, uint32(aB))))
	o5 = sc*cw + o4
	*(*uint32)(unsafe.Add(a, uint32(aB))) = uint32(o5)
	kt = 4
	ku = aB + kt
	sd = int64(*(*uint32)(unsafe.Add(a, uint32(ku))))
	dU = 32
	o6 = sd*cw + int64(uint64(o5)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(ku))) = uint32(o6)
	kv = aB + 8
	se = int64(*(*uint32)(unsafe.Add(a, uint32(kv))))
	o7 = se*cw + int64(uint64(o6)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(kv))) = uint32(o7)
	kw = aB + 12
	sf = int64(*(*uint32)(unsafe.Add(a, uint32(kw))))
	o8 = sf*cw + int64(uint64(o7)>>(uint(dU)%64))
	*(*uint32)(unsafe.Add(a, uint32(kw))) = uint32(o8)
	gV = int64(uint64(o8) >> (uint(dU) % 64))
	kx = aB + 16
	ky = ks - kt
	if ky != 0 {
		ks = ky
		aB = kx
		o4 = gV
		goto eO
	}
	if kq == 0 {
		gW = gV
		goto eI
	}
	kz = kx
	o9 = gV
	goto eG
eJ:
	W = c
	goto az
eK:
	da = c
	goto eM
eL:
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	W = 0
	goto az
eN:
	db = fz << 2
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = 16
	kI = *(*int32)(unsafe.Add(a, uint32(db+p+kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(db+W+kH)))
	if kI != kJ {
		goto eQ
	}
	kK = db - 4
	if uint32(p+20) < uint32(p+kK+20) {
		db = kK
		goto eP
	}
	aP = j
	aQ = W
	aR = p
	goto d
eQ:
	if uint32(kI) < uint32(kJ) {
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
	oE = 0
	ag = oE
	ah = c
	ai = oD
	aj = oE
	goto e
p:
	dJ = dI
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = dJ - 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	if gQ != 57 {
		goto eS
	}
	if i != gP {
		dJ = gP
		goto eR
	}
	rY = 49
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(rY)
	A = co
	O = i + 1
	P = c
	Q = cp
	B = cq
	R = x + 1
	goto c
G:
	rX = 57
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(rX)
	co = e
	cp = gO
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
		gO = u
		goto G
	}
	aM = u
	aN = X + 49
	goto f
eT:
	if gu-m7 <= 0 {
		aM = u
		aN = t
		goto f
	}
	goto H
aA:
	dF = *(*int32)(unsafe.Add(a, uint32(af+16)))
	gH = af + 20
	rV = *(*int32)(unsafe.Add(a, uint32(gH)))
	if rV != 0 {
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
	ou = 16
	gM = *(*int32)(unsafe.Add(a, uint32(z+ou)))
	ov = c + ou
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	if gM == ow {
		goto eU
	}
	if 0 < gM-ow {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
aD:
	gN = cn + 1
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = gN - 1
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(gN-2))))
	if rW == 48 {
		gN = oA
		goto eV
	}
	A = bg
	O = oA
	P = c
	Q = z
	B = bh
	R = x
	goto c
et:
	kL = 1
	if aA <= kL {
		goto eW
	}
	kM = aA
eX:
	fA = kM - 1
	b4 = i
	l = p
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = 0
	kN = 16
	kO = *(*int32)(unsafe.Add(a, uint32(l+kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(c+kN)))
	if kO < kP {
		b9 = 0
		goto q
	}
	kQ = 20
	L = l + kQ
	kR = 1
	b5 = kP - kR
	kS = b5 << 2
	fB = L + kS
	kT = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = c + kQ
	fD = fC + kS
	rh = *(*int32)(unsafe.Add(a, uint32(fD)))
	kU = rh + kR
	dc = base.I32_div_u_s(kT, kU)
	if uint32(kT) < uint32(kU) {
		b7 = kO
		b8 = b5
		goto aE
	}
	dd = L
	fE = fC
	pe = pd
	pf = pd
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sh = int64(*(*uint32)(unsafe.Add(a, uint32(dd))))
	si = int64(*(*uint32)(unsafe.Add(a, uint32(fE))))
	pg = si*base.I64_extend_i32_u(dc) + pf
	ph = sh - (pe + pg&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(dd))) = uint32(ph)
	kV = 4
	pi = 32
	kW = fE + kV
	if uint32(kW) <= uint32(fD) {
		dd = dd + kV
		fE = kW
		pe = int64(uint64(ph)>>(uint(pi)%64)) & 1
		pf = int64(uint64(pg) >> (uint(pi) % 64))
		goto eZ
	}
	ri = *(*int32)(unsafe.Add(a, uint32(fB)))
	if ri != 0 {
		goto e0
	}
	kX = fB - 4
	if uint32(kX) <= uint32(L) {
		goto e1
	}
	fF = b5
	fG = kX
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = *(*int32)(unsafe.Add(a, uint32(fG)))
	if rk != 0 {
		b6 = fF
		goto aF
	}
	kY = fF - 1
	kZ = fG - 4
	if uint32(L) < uint32(kZ) {
		fF = kY
		fG = kZ
		goto e2
	}
	b6 = kY
aF:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = b6
	b7 = b6
	b8 = b6
aE:
	k0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k0 == b7 {
		goto e3
	}
	if b7-k0 < 0 {
		b9 = dc
		goto q
	}
aG:
	de = L
	pj = 0
	fJ = fC
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(de))))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(fJ))))
	pk = sj - (pj + sk)
	*(*uint32)(unsafe.Add(a, uint32(de))) = uint32(pk)
	k5 = 4
	k6 = fJ + k5
	if uint32(k6) <= uint32(fD) {
		de = de + k5
		pj = int64(uint64(pk)>>32) & 1
		fJ = k6
		goto e4
	}
	k7 = dc + 1
	k8 = L + b8<<2
	rl = *(*int32)(unsafe.Add(a, uint32(k8)))
	if rl != 0 {
		b9 = k7
		goto q
	}
	k9 = k8 - 4
	if uint32(k9) <= uint32(L) {
		fM = b8
		goto aH
	}
	fK = k9
	fL = b8
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rm = *(*int32)(unsafe.Add(a, uint32(fK)))
	if rm != 0 {
		fM = fL
		goto aH
	}
	la = fL - 1
	lb = fK - 4
	if uint32(L) < uint32(lb) {
		fK = lb
		fL = la
		goto e5
	}
	fM = la
aH:
	*(*int32)(unsafe.Add(a, uint32(l+16))) = fM
	b9 = k7
q:
	lc = b9 + 48
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(lc)
	rn = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if rn != 0 {
		goto aI
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if 2 <= ro {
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
	kM = kL
	goto eX
e6:
	bg = j
	af = l
	bh = 0
	cn = b4 + 1
	og = lc
	goto aA
e0:
	rj = *(*int32)(unsafe.Add(a, uint32(l+16)))
	b7 = rj
	b8 = b5
	goto aE
e1:
	b6 = b5
	goto aF
e3:
	k1 = b7 << 2
	k2 = L + k1
	fH = c + k1 + 16
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = k2 - 4
	k3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	k4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if k3 != k4 {
		goto e8
	}
	if uint32(L) < uint32(fI) {
		k2 = fI
		fH = fH - 4
		goto e7
	}
	goto aG
e8:
	if uint32(k4) <= uint32(k3) {
		goto aG
	}
	b9 = dc
	goto q
aI:
	if fA == 0 {
		goto e6
	}
	df = 1
	ld = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bb <= df {
		goto e9
	}
	fN = bb
fa:
	le = fN & 3
	lf = l + 20
	cx = base.I64_extend_i32_s(int32(10))
	pl = base.I64_extend_i32_s(ld)
	if 4 <= bb {
		goto fb
	}
	ln = lf
	pr = pl
fc:
	dg = ln
	ps = pr
	lo = le
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(dg))))
	pt = sp*cx + ps
	*(*uint32)(unsafe.Add(a, uint32(dg))) = uint32(pt)
	pu = int64(uint64(pt) >> 32)
	lp = lo - 1
	if lp != 0 {
		dg = dg + 4
		ps = pu
		lo = lp
		goto fd
	}
	gY = pu
fe:
	if gY == 0 {
		goto ff
	}
	rp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bb < rp {
		goto fg
	}
	lq = 4
	rq = *(*int32)(unsafe.Add(a, uint32(l+lq)))
	fO = rq + 1
	m.StepsLeft = b - 1
	ca = Fn12767(m, int32(int64(lq<<(uint(fO)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ca == 0 {
		goto fh
	}
	lr = 8
	*(*int32)(unsafe.Add(a, uint32(ca+lr))) = int32(1) << (uint(fO) % 32)
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = fO
	ls = ca + 12
	*(*int64)(unsafe.Add(a, uint32(ls))) = 0
	rr = *(*int32)(unsafe.Add(a, uint32(l+16)))
	fP = rr<<2 + lr
	if fP == 0 {
		goto aJ
	}
	if fP == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ls, l+12, fP)
aJ:
	m.StepsLeft = b - 1
	Fn12770(m, l)
	a = m.M
	b = m.StepsLeft
	dh = ca
fi:
	*(*uint32)(unsafe.Add(a, uint32(dh+bb<<2+20))) = uint32(gY)
	*(*int32)(unsafe.Add(a, uint32(dh+16))) = bb + 1
	di = dh
aK:
	if di == 0 {
		bi = j
		bj = c
		bk = ld
		goto j
	}
	fA = fA - df
	b4 = b4 + df
	l = di
	goto eY
e9:
	fN = df
	goto fa
fb:
	lg = fN & 2147483644
	aC = lf
	pm = pl
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	pn = sl*cx + pm
	*(*uint32)(unsafe.Add(a, uint32(aC))) = uint32(pn)
	lh = 4
	li = aC + lh
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(li))))
	dV = 32
	po = sm*cx + int64(uint64(pn)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(li))) = uint32(po)
	lj = aC + 8
	sn = int64(*(*uint32)(unsafe.Add(a, uint32(lj))))
	pp = sn*cx + int64(uint64(po)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(lj))) = uint32(pp)
	lk = aC + 12
	so = int64(*(*uint32)(unsafe.Add(a, uint32(lk))))
	pq = so*cx + int64(uint64(pp)>>(uint(dV)%64))
	*(*uint32)(unsafe.Add(a, uint32(lk))) = uint32(pq)
	gX = int64(uint64(pq) >> (uint(dV) % 64))
	ll = aC + 16
	lm = lg - lh
	if lm != 0 {
		lg = lm
		aC = ll
		pm = gX
		goto fj
	}
	if le == 0 {
		gY = gX
		goto fe
	}
	ln = ll
	pr = gX
	goto fc
ff:
	di = l
	goto aK
fg:
	dh = l
	goto fi
fh:
	m.StepsLeft = b - 1
	Fn12770(m, l)
	a = m.M
	b = m.StepsLeft
	di = 0
	goto aK
eu:
	ae = j
	goto ev
ar:
	lt = *(*int32)(unsafe.Add(a, uint32(j+4)))
	fR = int32(uint32(b0) >> 5)
	dk = fQ + fR
	fS = dk + 1
	lu = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if lu < fS {
		goto fk
	}
	dl = lt
fl:
	m.StepsLeft = b - 1
	ad = Fn12767(m, int32(int64(int32(4)<<(uint(dl)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = int32(1) << (uint(dl) % 32)
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = dl
	lA = ad + 20
	if fR != 0 {
		goto fn
	}
	fU = lA
fo:
	lB = fQ << 2
	fV = b0 & 31
	if fV == 0 {
		goto fp
	}
	lG = 0
	fW = fU
	fX = dj
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = int32(int64(lH<<(uint(fV)%32)) | int64(lG))
	lI = 4
	lJ = fW + lI
	fY = int32(uint32(lH) >> (uint(32-fV) % 32))
	lK = fX + lI
	if uint32(lK) < uint32(lB+dj) {
		lG = fY
		fW = lJ
		fX = lK
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(lJ))) = fY
	if fY != 0 {
		goto fr
	}
	lL = dk
fs:
	fZ = lL
aL:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = fZ
	m.StepsLeft = b - 1
	Fn12770(m, j)
	a = m.M
	b = m.StepsLeft
	dm = ad
	goto as
fk:
	lv = lu
	lw = lt
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = 1
	ly = lw + lx
	lz = lv << (uint(lx) % 32)
	if lz < fS {
		lv = lz
		lw = ly
		goto ft
	}
	dl = ly
	goto fl
fm:
	m.StepsLeft = b - 1
	Fn12770(m, j)
	a = m.M
	b = m.StepsLeft
	dm = 0
	goto as
fn:
	fT = fR << 2
	if fT != 0 {
		goto fu
	}
fv:
	fU = fT + ad + 20
	goto fo
fu:
	base.MemoryFill(m, lA, int32(0), fT)
	goto fv
fp:
	lC = j + lB + 20
	lD = j + 24
	if uint32(lD) < uint32(lC) {
		goto fw
	}
	lE = lD
fx:
	lF = (lE-j-21)&-4 + 4
	if lF == 0 {
		fZ = dk
		goto aL
	}
	base.MemoryCopy(m, fU, dj, lF)
	fZ = dk
	goto aL
fw:
	lE = lC
	goto fx
fr:
	lL = fS
	goto fs
au:
	l8 = 1
	l9 = i0 & l8
	e = l7
	d = p
	k = ae
	y = i
	f7 = l8
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = 0
	ma = 16
	mb = *(*int32)(unsafe.Add(a, uint32(d+ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(c+ma)))
	if mb < mc {
		X = 0
		goto r
	}
	md = 20
	N = d + md
	me = 1
	cb = mc - me
	mf = cb << 2
	f8 = N + mf
	mg = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = c + md
	ga = f9 + mf
	rv = *(*int32)(unsafe.Add(a, uint32(ga)))
	mh = rv + me
	dq = base.I32_div_u_s(mg, mh)
	if uint32(mg) < uint32(mh) {
		cd = mb
		ce = cb
		goto aM
	}
	dr = N
	gb = f9
	pw = pv
	px = pv
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(dr))))
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(gb))))
	py = sr*base.I64_extend_i32_u(dq) + px
	pz = sq - (pw + py&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(dr))) = uint32(pz)
	mi = 4
	pA = 32
	mj = gb + mi
	if uint32(mj) <= uint32(ga) {
		dr = dr + mi
		gb = mj
		pw = int64(uint64(pz)>>(uint(pA)%64)) & 1
		px = int64(uint64(py) >> (uint(pA) % 64))
		goto fz
	}
	rw = *(*int32)(unsafe.Add(a, uint32(f8)))
	if rw != 0 {
		goto fA
	}
	mk = f8 - 4
	if uint32(mk) <= uint32(N) {
		goto fB
	}
	gc = cb
	gd = mk
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ry != 0 {
		cc = gc
		goto aN
	}
	ml = gc - 1
	mm = gd - 4
	if uint32(N) < uint32(mm) {
		gc = ml
		gd = mm
		goto fC
	}
	cc = ml
aN:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = cc
	cd = cc
	ce = cc
aM:
	mn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if mn == cd {
		goto fD
	}
	if cd-mn < 0 {
		X = dq
		goto r
	}
aO:
	ds = N
	pB = 0
	gg = f9
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ss = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	st = int64(*(*uint32)(unsafe.Add(a, uint32(gg))))
	pC = ss - (pB + st)
	*(*uint32)(unsafe.Add(a, uint32(ds))) = uint32(pC)
	ms = 4
	mt = gg + ms
	if uint32(mt) <= uint32(ga) {
		ds = ds + ms
		pB = int64(uint64(pC)>>32) & 1
		gg = mt
		goto fE
	}
	mu = dq + 1
	mv = N + ce<<2
	rz = *(*int32)(unsafe.Add(a, uint32(mv)))
	if rz != 0 {
		X = mu
		goto r
	}
	mw = mv - 4
	if uint32(mw) <= uint32(N) {
		gj = ce
		goto aP
	}
	gh = mw
	gi = ce
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = *(*int32)(unsafe.Add(a, uint32(gh)))
	if rA != 0 {
		gj = gi
		goto aP
	}
	mx = gi - 1
	my = gh - 4
	if uint32(N) < uint32(my) {
		gh = my
		gi = mx
		goto fF
	}
	gj = mx
aP:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = gj
	X = mu
r:
	mz = 16
	mA = d + mz
	rB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(k+mz)))
	mC = rB - mB
	if mC != 0 {
		cf = mC
		goto aQ
	}
	mD = d + 20
	mE = mB << 2
	gk = mE + k + 16
	mF = mD + mE
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = mF - 4
	mG = *(*int32)(unsafe.Add(a, uint32(gl)))
	mH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if mG != mH {
		goto fH
	}
	if uint32(mD) < uint32(gl) {
		gk = gk - 4
		mF = gl
		goto fG
	}
	cf = 0
aQ:
	m.StepsLeft = b - 1
	cg = Fn10624(m, c, e)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		ag = e
		ah = c
		ai = d
		aj = k
		goto e
	}
	rC = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	if rC != 0 {
		goto fI
	}
	rD = *(*int32)(unsafe.Add(a, uint32(mA)))
	mJ = *(*int32)(unsafe.Add(a, uint32(cg+16)))
	mK = rD - mJ
	if mK != 0 {
		aE = mK
		goto I
	}
	mL = d + 20
	mM = mJ << 2
	gm = mM + cg + 16
	mN = mL + mM
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = mN - 4
	mO = *(*int32)(unsafe.Add(a, uint32(gn)))
	mP = *(*int32)(unsafe.Add(a, uint32(gm)))
	if mO != mP {
		goto fK
	}
	if uint32(mL) < uint32(gn) {
		gm = gm - 4
		mN = gn
		goto fJ
	}
	aE = 0
I:
	t = X + 48
	m.StepsLeft = b - 1
	Fn12771(m, cg)
	a = m.M
	b = m.StepsLeft
	rE = base.B2i32(ao == 1)
	if ao == 1 {
		goto aR
	}
	if aE|l9 != 0 {
		goto aR
	}
	if t == 57 {
		gO = d
		goto G
	}
	if 0 < cf {
		goto fL
	}
	mR = t
fM:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(mR)
	A = e
	O = y + 1
	P = c
	Q = d
	B = k
	R = x
	goto c
ew:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = int32(1) << (uint(f0) % 32)
	*(*int32)(unsafe.Add(a, uint32(s+4))) = f0
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 0
	goto ex
ey:
	ag = 0
	ah = c
	ai = p
	aj = ae
	goto e
aw:
	lO = *(*int32)(unsafe.Add(a, uint32(s+4)))
	f3 = dn + 1
	lP = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if lP < f3 {
		goto fN
	}
	do = lO
fO:
	m.StepsLeft = b - 1
	aD = Fn12767(m, int32(int64(int32(4)<<(uint(do)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = int32(1) << (uint(do) % 32)
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = do
	lV = 0
	f4 = aD + 20
	f5 = f2
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = lW<<1 | lV
	lX = 4
	lY = f4 + lX
	f6 = int32(uint32(lW) >> 31)
	lZ = f5 + lX
	if uint32(lZ) < uint32(dn<<2+f2) {
		lV = f6
		f4 = lY
		f5 = lZ
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = f6
	if f6 != 0 {
		goto fR
	}
	l6 = dn + 0
fS:
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = l6
	m.StepsLeft = b - 1
	Fn12770(m, s)
	a = m.M
	b = m.StepsLeft
	dp = aD
	goto ax
fN:
	lQ = lP
	lR = lO
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = 1
	lT = lR + lS
	lU = lQ << (uint(lS) % 32)
	if lU < f3 {
		lQ = lU
		lR = lT
		goto fT
	}
	do = lT
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn12770(m, s)
	a = m.M
	b = m.StepsLeft
	dp = 0
	goto ax
fR:
	l6 = f3
	goto fS
fA:
	rx = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cd = rx
	ce = cb
	goto aM
fB:
	cc = cb
	goto aN
fD:
	mo = cd << 2
	mp = N + mo
	ge = c + mo + 16
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = mp - 4
	mq = *(*int32)(unsafe.Add(a, uint32(gf)))
	mr = *(*int32)(unsafe.Add(a, uint32(ge)))
	if mq != mr {
		goto fV
	}
	if uint32(N) < uint32(gf) {
		mp = gf
		ge = ge - 4
		goto fU
	}
	goto aO
fV:
	if uint32(mr) <= uint32(mq) {
		goto aO
	}
	X = dq
	goto r
fH:
	if uint32(mG) < uint32(mH) {
		goto fW
	}
	mI = 1
fX:
	cf = mI
	goto aQ
fW:
	mI = -1
	goto fX
fI:
	aE = 1
	goto I
fK:
	if uint32(mO) < uint32(mP) {
		goto fY
	}
	mQ = 1
fZ:
	aE = mQ
	goto I
fY:
	mQ = -1
	goto fZ
aR:
	if 0 <= cf {
		goto f0
	}
f1:
	rF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if rF == 0 {
		goto f2
	}
	if aE <= 0 {
		aM = d
		aN = t
		goto f
	}
f3:
	dt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gp = d + 20
	rH = *(*int32)(unsafe.Add(a, uint32(gp)))
	if rH != 0 {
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
	m5 = 16
	gu = *(*int32)(unsafe.Add(a, uint32(u+m5)))
	m6 = c + m5
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	if gu != m7 {
		goto eT
	}
	dv = gu << 2
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dv+u+16)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m6+dv)))
	if m8 != m9 {
		goto f5
	}
	na = dv - 4
	if uint32(u+20) < uint32(u+na+20) {
		dv = na
		goto f4
	}
	if X&1 == 0 {
		aM = u
		aN = t
		goto f
	}
	goto H
fL:
	mR = X + 49
	goto fM
aU:
	if 0 < aE {
		goto f6
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(t)
	nb = y + 1
	if f7 == aA {
		bg = e
		af = d
		bh = k
		cn = nb
		og = t
		goto aA
	}
	nc = 1
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bc <= nc {
		goto f7
	}
	gv = bc
f8:
	nd = gv & 3
	ne = d + 20
	cy = base.I64_extend_i32_s(int32(10))
	pD = base.I64_extend_i32_s(int32(0))
	if 4 <= bc {
		goto f9
	}
	nm = ne
	pJ = pD
ga:
	dw = nm
	pK = pJ
	nn = nd
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = int64(*(*uint32)(unsafe.Add(a, uint32(dw))))
	pL = sy*cy + pK
	*(*uint32)(unsafe.Add(a, uint32(dw))) = uint32(pL)
	pM = int64(uint64(pL) >> 32)
	no = nn - 1
	if no != 0 {
		dw = dw + 4
		pK = pM
		nn = no
		goto gb
	}
	g0 = pM
gc:
	if g0 == 0 {
		goto gd
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bc < rJ {
		goto ge
	}
	np = 4
	rK = *(*int32)(unsafe.Add(a, uint32(d+np)))
	gw = rK + 1
	m.StepsLeft = b - 1
	ch = Fn12767(m, int32(int64(np<<(uint(gw)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto gf
	}
	nq = 8
	*(*int32)(unsafe.Add(a, uint32(ch+nq))) = int32(1) << (uint(gw) % 32)
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = gw
	nr = ch + 12
	*(*int64)(unsafe.Add(a, uint32(nr))) = 0
	rL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gx = rL<<2 + nq
	if gx == 0 {
		goto aV
	}
	if gx == 0 {
		goto aV
	}
	base.MemoryCopy(m, nr, d+12, gx)
aV:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	dx = ch
gg:
	*(*uint32)(unsafe.Add(a, uint32(dx+bc<<2+20))) = uint32(g0)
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
	nI = 1
	be = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if be <= nI {
		goto gi
	}
	gB = be
gj:
	nJ = gB & 3
	nK = k + 20
	cA = base.I64_extend_i32_s(int32(10))
	pX = base.I64_extend_i32_s(int32(0))
	if 4 <= be {
		goto gk
	}
	nS = nK
	p3 = pX
gl:
	dA = nS
	p4 = p3
	nT = nJ
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = int64(*(*uint32)(unsafe.Add(a, uint32(dA))))
	p5 = sI*cA + p4
	*(*uint32)(unsafe.Add(a, uint32(dA))) = uint32(p5)
	p6 = int64(uint64(p5) >> 32)
	nU = nT - 1
	if nU != 0 {
		dA = dA + 4
		p4 = p6
		nT = nU
		goto gm
	}
	g4 = p6
gn:
	if g4 == 0 {
		goto gp
	}
	rP = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be < rP {
		goto gq
	}
	nV = 4
	rQ = *(*int32)(unsafe.Add(a, uint32(k+nV)))
	gC = rQ + 1
	m.StepsLeft = b - 1
	ck = Fn12767(m, int32(int64(nV<<(uint(gC)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto gr
	}
	nW = 8
	*(*int32)(unsafe.Add(a, uint32(ck+nW))) = int32(1) << (uint(gC) % 32)
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = gC
	nX = ck + 12
	*(*int64)(unsafe.Add(a, uint32(nX))) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(k+16)))
	gD = rR<<2 + nW
	if gD == 0 {
		goto aX
	}
	if gD == 0 {
		goto aX
	}
	base.MemoryCopy(m, nX, k+12, gD)
aX:
	m.StepsLeft = b - 1
	Fn12770(m, k)
	a = m.M
	b = m.StepsLeft
	dB = ck
gs:
	*(*uint32)(unsafe.Add(a, uint32(dB+be<<2+20))) = uint32(g4)
	*(*int32)(unsafe.Add(a, uint32(dB+16))) = be + 1
	cl = dB
aY:
	if cl == 0 {
		goto gt
	}
	nY = 1
	bf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bf <= nY {
		goto gu
	}
	gE = bf
gv:
	nZ = gE & 3
	n0 = e + 20
	cB = base.I64_extend_i32_s(int32(10))
	p7 = base.I64_extend_i32_s(int32(0))
	if 4 <= bf {
		goto gw
	}
	n8 = n0
	qd = p7
gx:
	dC = n8
	qe = qd
	n9 = nZ
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = int64(*(*uint32)(unsafe.Add(a, uint32(dC))))
	qf = sN*cB + qe
	*(*uint32)(unsafe.Add(a, uint32(dC))) = uint32(qf)
	qg = int64(uint64(qf) >> 32)
	oa = n9 - 1
	if oa != 0 {
		dC = dC + 4
		qe = qg
		n9 = oa
		goto gy
	}
	g6 = qg
gz:
	if g6 == 0 {
		goto gA
	}
	rS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bf < rS {
		goto gB
	}
	ob = 4
	rT = *(*int32)(unsafe.Add(a, uint32(e+ob)))
	gF = rT + 1
	m.StepsLeft = b - 1
	cm = Fn12767(m, int32(int64(ob<<(uint(gF)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto gC
	}
	oc = 8
	*(*int32)(unsafe.Add(a, uint32(cm+oc))) = int32(1) << (uint(gF) % 32)
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = gF
	od = cm + 12
	*(*int64)(unsafe.Add(a, uint32(od))) = 0
	rU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	gG = rU<<2 + oc
	if gG == 0 {
		goto aZ
	}
	if gG == 0 {
		goto aZ
	}
	base.MemoryCopy(m, od, e+12, gG)
aZ:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	dD = cm
gD:
	*(*uint32)(unsafe.Add(a, uint32(dD+bf<<2+20))) = uint32(g6)
	*(*int32)(unsafe.Add(a, uint32(dD+16))) = bf + 1
	dE = dD
a0:
	if dE != 0 {
		oe = dE
		of = cl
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
	if cf|l9 != 0 {
		goto aU
	}
	goto f1
f2:
	if aE <= 0 {
		aM = d
		aN = t
		goto f
	}
	rG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if 1 < rG {
		goto f3
	}
	aM = d
	aN = t
	goto f
aS:
	mS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	gq = dt + 1
	mT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if mT < gq {
		goto gE
	}
	du = mS
gF:
	m.StepsLeft = b - 1
	aF = Fn12767(m, int32(int64(int32(4)<<(uint(du)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = int32(1) << (uint(du) % 32)
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = du
	mZ = 0
	gr = aF + 20
	gs = gp
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = m0<<1 | mZ
	m1 = 4
	m2 = gr + m1
	gt = int32(uint32(m0) >> 31)
	m3 = gs + m1
	if uint32(m3) < uint32(dt<<2+gp) {
		mZ = gt
		gr = m2
		gs = m3
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = gt
	if gt != 0 {
		goto gI
	}
	m4 = dt + 0
gJ:
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = m4
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	u = aF
	goto aT
gE:
	mU = mT
	mV = mS
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = 1
	mX = mV + mW
	mY = mU << (uint(mW) % 32)
	if mY < gq {
		mU = mY
		mV = mX
		goto gK
	}
	du = mX
	goto gF
gG:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto aT
gI:
	m4 = gq
	goto gJ
f5:
	if uint32(m9) <= uint32(m8) {
		goto H
	}
	aM = u
	aN = t
	goto f
f6:
	if t == 57 {
		gO = d
		goto G
	}
	rI = X + 49
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(rI)
	A = e
	O = y + 1
	P = c
	Q = d
	B = k
	R = x
	goto c
f7:
	gv = nc
	goto f8
f9:
	nf = gv & 2147483644
	aG = ne
	pE = pD
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	su = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	pF = su*cy + pE
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(pF)
	ng = 4
	nh = aG + ng
	sv = int64(*(*uint32)(unsafe.Add(a, uint32(nh))))
	dW = 32
	pG = sv*cy + int64(uint64(pF)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(nh))) = uint32(pG)
	ni = aG + 8
	sw = int64(*(*uint32)(unsafe.Add(a, uint32(ni))))
	pH = sw*cy + int64(uint64(pG)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(ni))) = uint32(pH)
	nj = aG + 12
	sx = int64(*(*uint32)(unsafe.Add(a, uint32(nj))))
	pI = sx*cy + int64(uint64(pH)>>(uint(dW)%64))
	*(*uint32)(unsafe.Add(a, uint32(nj))) = uint32(pI)
	gZ = int64(uint64(pI) >> (uint(dW) % 64))
	nk = aG + 16
	nl = nf - ng
	if nl != 0 {
		nf = nl
		aG = nk
		pE = gZ
		goto gL
	}
	if nd == 0 {
		g0 = gZ
		goto gc
	}
	nm = nk
	pJ = gZ
	goto ga
gd:
	aH = d
	goto aW
ge:
	dx = d
	goto gg
gf:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 0
	goto aW
a1:
	e = oe
	d = aH
	k = of
	y = nb
	f7 = f7 + 1
	goto fy
gh:
	ns = 1
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bd <= ns {
		goto gM
	}
	gy = bd
gN:
	nt = gy & 3
	nu = e + 20
	cz = base.I64_extend_i32_s(int32(10))
	pN = base.I64_extend_i32_s(int32(0))
	if 4 <= bd {
		goto gO
	}
	nC = nu
	pT = pN
gP:
	dy = nC
	pU = pT
	nD = nt
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = int64(*(*uint32)(unsafe.Add(a, uint32(dy))))
	pV = sD*cz + pU
	*(*uint32)(unsafe.Add(a, uint32(dy))) = uint32(pV)
	pW = int64(uint64(pV) >> 32)
	nE = nD - 1
	if nE != 0 {
		dy = dy + 4
		pU = pW
		nD = nE
		goto gQ
	}
	g2 = pW
gR:
	if g2 == 0 {
		goto gS
	}
	rM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bd < rM {
		goto gT
	}
	nF = 4
	rN = *(*int32)(unsafe.Add(a, uint32(e+nF)))
	gz = rN + 1
	m.StepsLeft = b - 1
	ci = Fn12767(m, int32(int64(nF<<(uint(gz)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto gU
	}
	nG = 8
	*(*int32)(unsafe.Add(a, uint32(ci+nG))) = int32(1) << (uint(gz) % 32)
	*(*int32)(unsafe.Add(a, uint32(ci+4))) = gz
	nH = ci + 12
	*(*int64)(unsafe.Add(a, uint32(nH))) = 0
	rO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	gA = rO<<2 + nG
	if gA == 0 {
		goto a2
	}
	if gA == 0 {
		goto a2
	}
	base.MemoryCopy(m, nH, e+12, gA)
a2:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	dz = ci
gV:
	*(*uint32)(unsafe.Add(a, uint32(dz+bd<<2+20))) = uint32(g2)
	*(*int32)(unsafe.Add(a, uint32(dz+16))) = bd + 1
	cj = dz
a3:
	if cj == 0 {
		oD = aH
		goto at
	}
	oe = cj
	of = cj
	goto a1
gM:
	gy = ns
	goto gN
gO:
	nv = gy & 2147483644
	aI = nu
	pO = pN
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = int64(*(*uint32)(unsafe.Add(a, uint32(aI))))
	pP = sz*cz + pO
	*(*uint32)(unsafe.Add(a, uint32(aI))) = uint32(pP)
	nw = 4
	nx = aI + nw
	sA = int64(*(*uint32)(unsafe.Add(a, uint32(nx))))
	dX = 32
	pQ = sA*cz + int64(uint64(pP)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(nx))) = uint32(pQ)
	ny = aI + 8
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(ny))))
	pR = sB*cz + int64(uint64(pQ)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(ny))) = uint32(pR)
	nz = aI + 12
	sC = int64(*(*uint32)(unsafe.Add(a, uint32(nz))))
	pS = sC*cz + int64(uint64(pR)>>(uint(dX)%64))
	*(*uint32)(unsafe.Add(a, uint32(nz))) = uint32(pS)
	g1 = int64(uint64(pS) >> (uint(dX) % 64))
	nA = aI + 16
	nB = nv - nw
	if nB != 0 {
		nv = nB
		aI = nA
		pO = g1
		goto gW
	}
	if nt == 0 {
		g2 = g1
		goto gR
	}
	nC = nA
	pT = g1
	goto gP
gS:
	cj = e
	goto a3
gT:
	dz = e
	goto gV
gU:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	cj = 0
	goto a3
gi:
	gB = nI
	goto gj
gk:
	nL = gB & 2147483644
	aJ = nK
	pY = pX
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sE = int64(*(*uint32)(unsafe.Add(a, uint32(aJ))))
	pZ = sE*cA + pY
	*(*uint32)(unsafe.Add(a, uint32(aJ))) = uint32(pZ)
	nM = 4
	nN = aJ + nM
	sF = int64(*(*uint32)(unsafe.Add(a, uint32(nN))))
	dY = 32
	p0 = sF*cA + int64(uint64(pZ)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nN))) = uint32(p0)
	nO = aJ + 8
	sG = int64(*(*uint32)(unsafe.Add(a, uint32(nO))))
	p1 = sG*cA + int64(uint64(p0)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nO))) = uint32(p1)
	nP = aJ + 12
	sH = int64(*(*uint32)(unsafe.Add(a, uint32(nP))))
	p2 = sH*cA + int64(uint64(p1)>>(uint(dY)%64))
	*(*uint32)(unsafe.Add(a, uint32(nP))) = uint32(p2)
	g3 = int64(uint64(p2) >> (uint(dY) % 64))
	nQ = aJ + 16
	nR = nL - nM
	if nR != 0 {
		nL = nR
		aJ = nQ
		pY = g3
		goto gX
	}
	if nJ == 0 {
		g4 = g3
		goto gn
	}
	nS = nQ
	p3 = g3
	goto gl
gp:
	cl = k
	goto aY
gq:
	dB = k
	goto gs
gr:
	m.StepsLeft = b - 1
	Fn12770(m, k)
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
	gE = nY
	goto gv
gw:
	n1 = gE & 2147483644
	aK = n0
	p8 = p7
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sJ = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	p9 = sJ*cB + p8
	*(*uint32)(unsafe.Add(a, uint32(aK))) = uint32(p9)
	n2 = 4
	n3 = aK + n2
	sK = int64(*(*uint32)(unsafe.Add(a, uint32(n3))))
	dZ = 32
	qa = sK*cB + int64(uint64(p9)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n3))) = uint32(qa)
	n4 = aK + 8
	sL = int64(*(*uint32)(unsafe.Add(a, uint32(n4))))
	qb = sL*cB + int64(uint64(qa)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n4))) = uint32(qb)
	n5 = aK + 12
	sM = int64(*(*uint32)(unsafe.Add(a, uint32(n5))))
	qc = sM*cB + int64(uint64(qb)>>(uint(dZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(n5))) = uint32(qc)
	g5 = int64(uint64(qc) >> (uint(dZ) % 64))
	n6 = aK + 16
	n7 = n1 - n2
	if n7 != 0 {
		n1 = n7
		aK = n6
		p8 = g5
		goto gY
	}
	if nZ == 0 {
		g6 = g5
		goto gz
	}
	n8 = n6
	qd = g5
	goto gx
gA:
	dE = e
	goto a0
gB:
	dD = e
	goto gD
gC:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	dE = 0
	goto a0
aB:
	oh = *(*int32)(unsafe.Add(a, uint32(af+4)))
	gI = dF + 1
	oi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if oi < gI {
		goto gZ
	}
	dG = oh
g0:
	m.StepsLeft = b - 1
	aL = Fn12767(m, int32(int64(int32(4)<<(uint(dG)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(aL+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = int32(1) << (uint(dG) % 32)
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = dG
	oo = 0
	gJ = aL + 20
	gK = gH
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = op<<1 | oo
	oq = 4
	or = gJ + oq
	gL = int32(uint32(op) >> 31)
	os = gK + oq
	if uint32(os) < uint32(dF<<2+gH) {
		oo = gL
		gJ = or
		gK = os
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(or))) = gL
	if gL != 0 {
		goto g3
	}
	ot = dF + 0
g4:
	*(*int32)(unsafe.Add(a, uint32(aL+16))) = ot
	m.StepsLeft = b - 1
	Fn12770(m, af)
	a = m.M
	b = m.StepsLeft
	z = aL
	goto aC
gZ:
	oj = oi
	ok = oh
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = 1
	om = ok + ol
	on = oj << (uint(ol) % 32)
	if on < gI {
		oj = on
		ok = om
		goto g5
	}
	dG = om
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn12770(m, af)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto aC
g3:
	ot = gI
	goto g4
eU:
	dH = gM << 2
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dH+z+16)))
	oy = *(*int32)(unsafe.Add(a, uint32(ov+dH)))
	if ox != oy {
		goto g7
	}
	oz = dH - 4
	if uint32(z+20) < uint32(z+oz+20) {
		dH = oz
		goto g6
	}
	if og&1 != 0 {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
	goto aD
g7:
	if uint32(oy) <= uint32(ox) {
		co = bg
		cp = z
		cq = bh
		dI = cn
		goto p
	}
	goto aD
eS:
	oB = 0
	if cK&base.B2i32(gQ&1 == oB) == oB {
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
	oC = 1
	rZ = gQ + oC
	*(*uint8)(unsafe.Add(a, uint32(dJ-oC))) = uint8(rZ)
	goto g9
bN:
	m.StepsLeft = b - 1
	Fn12771(m, cr)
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
	Fn12771(m, P)
	a = m.M
	b = m.StepsLeft
	goto O
	goto O
}
func Fn12075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, kK, kL, kM, kN, kO, X, kP, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ak int32
	var dx, dy, g3, g4, fe, g5, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, g6, fs, ft, fu, ld, le, lf, lg, lh, li, lj, fv, lk int32
	var ll, dz, g7, g8, g9, bR, fw, fx, fy, lm, ha, ln, lo, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var e, fz, fA, c, aV, V, ay, I, F, G, H, ab, J, O, L, K int32
	var W, N, P, ac, Q, R, S, T, U, lp, aK, lq, lr, aF, dA, ls int32
	var hu, lt, hv, lu, lv, dB, hw, hx, hy, aW, hz, lw, lx, dC, ly, bv int32
	var lz, hA, lA, lB, lC, hB, lD, hC, bS, bT, dD, lE, lF, lG, hD, dE int32
	var hE, lH, lI, lJ, dF, bU, bV, lK, hF, lL, lM, lN, lO, lP, hG, lQ int32
	var lR, dG, dH, lS, lT, lU, lV, lW, lX, lY, hH, lZ, l3, hI, hJ, l4 int32
	var hK, l5, l6, l7, hL, l8, hM, l9, ma, mb, mc, md, me, hN, mf, mg int32
	var mh, mi, mj, dI, dJ, mk, ml, mm, hO, hP, dK, dL, aG, ax, mn, hQ int32
	var bW, aC, mo, mp, mq, bX, mr, ms, mt, mu, aL, mv, hR, mw, mx, bw int32
	var my, dM, mz, mA, mB, dN, dO, mC, mD, hS, hT, mE, fB, hU, fC, fD int32
	var bY, mF, mG, mH, mI, mJ, hV, dP, bx, aD, aE, mK, mL, hW, bZ, hX int32
	var hY, b0, hZ, mM, h0, fE, h1, mN, fF, mO, b1, dQ, b2, dR, mP, mQ int32
	var mR, fG, dS, b3, aX, mS, b4, mT, mU, mV, mW, by, mX, h2, mY, mZ int32
	var aY, m0, m1, m2, m3, dT, dU, m4, m5, dV, aJ, dW, dX, m6, m7, h3 int32
	var m8, fH, m9, h4, na, nb, h5, h6, b5, b6, b7, b8, nc, dY, nd, ne int32
	var nf, ng, nh, aZ, ni, nj, nk, nl, nm, nn, no, dZ, fI, fJ, fK, fL int32
	var fM, h7, np, nq, nr, ns, nt, nu, nv, h8, nw, h9, a0, ia, nx, ny int32
	var fN, ib, ic, d0, nz, id, nA, nB, ie, aM, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, a1, nK, nL, nM, ig, nN, fO, nO, fP, d1, d2, bz, bA, aN int32
	var nP, d3, nQ, ih, nR, ii, d4, d5, fQ, nS, nT, nU, nV, ij, ik, a2 int32
	var d6, nW, il, d7, nX, nY, d8, d9, nZ, n0, n1, im, fR, fS, n2, in int32
	var n3, n4, ea, eb, n5, n6, n7, io, ip, iq, ir, n8, is, n9, oa, ob int32
	var it, fT, oc, iu, od, oe, fU, of, iv, b9, ec, ca, cb, cc, ed, og int32
	var fV, oh, oi, oj, ok, ol, bB, om, on, oo, op, oq, or, ee, fW, fX int32
	var fY, fZ, iw, os, ot, ou, ov, ow, ox, oy, ix, oz, iy, a3, iz, oA int32
	var oB, f0, iA, iB, ef, oC, iC, oD, oE, iD, a4, oF, oG, oH, oI, oJ int32
	var oK, oL, oM, bC, oN, oO, oP, iE, oQ, f1, oR, eg, eh, f2, f3, f4 int32
	var f5, f6, oS, oT, oU, iF, iG, bD, iH, f7, ei, ej, ek, bE, oV, iI int32
	var oW, f8, oX, f9, iJ, iK, iL, iM, iN, bF, ga, cd, ce, cf, cg, ch int32
	var bG, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, oY, iO, iP, gb, oZ, o0, Y, iQ, az, d, gc, ap, gd, ae int32
	var af, ag, al, aw, ah, ad, ai, am, aq, an, aj, ar, ao, as, at, au int32
	var av, o1, el, o2, iR, o3, iS, em, en, ge, o4, o5, iT, gf, bH, o6 int32
	var iU, eo, o7, iV, o8, o9, cz, pa, pb, cA, iW, pc, bI, pd, pe, pf int32
	var pg, ph, aO, pi, pj, pk, pl, pm, pn, po, pp, aP, bJ, ep, iX, gg int32
	var iY, iZ, gh, pq, pr, ps, pt, pu, pv, pw, gi, px, py, cB, i0, aH int32
	var eq, er, pz, i1, pA, pB, pC, pD, i2, gj, es, pE, et, i3, pF, pG int32
	var pH, gk, gl, gm, gn, i4, i5, gp, pI, i6, pJ, pK, i7, i8, i9, ja int32
	var jb, jc, jd, je, pL, pM, pN, pO, pP, pQ, aQ, pR, pS, pT, pU, pV int32
	var pW, pX, cC, pY, pZ, p0, p1, a5, p2, jf, p3, p4, bK, p5, eu, p6 int32
	var p7, p8, ev, ew, p9, qa, jg, jh, qb, ji, jj, cD, ex, qc, qd, qe int32
	var aA, qf, jk, qg, qh, qi, qj, jl, bL, qk, gq, ql, gr, gs, jm, ey int32
	var a6, a7, qm, jn, ez, qn, qo, jo, qp, qq, cE, qr, jp, qs, qt, qu int32
	var jq, qv, eA, eB, qw, qx, qy, jr, gt, gu, qz, js, qA, qB, eC, eD int32
	var qC, qD, qE, jt, ju, jv, jw, qF, jx, qG, qH, qI, jy, gv, qJ, jz int32
	var qK, qL, gw, qM, jA, eE, eF, eG, eH, eI, gx, qN, gy, qO, qP, qQ int32
	var qR, qS, bM, qT, qU, qV, qW, qX, qY, eJ, gz, gA, gB, gC, jB, qZ int32
	var q0, q1, q2, q3, q4, q5, jC, q6, jD, a8, jE, q7, q8, gD, jF, jG int32
	var eK, q9, jH, ra, rb, jI, a9, rc, rd, re, rf, rg, rh, ri, rj, bN int32
	var rk, rl, rm, jJ, rn, jK, aR, eL, aI, aS, ba, bb, bc, aT, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ro int32
	var eM, rp, rq, rr, jL, rs, gE, jM, rt, ru, jN, bu, gF, bO, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, rv, rw, c1, jO, rx, ry, rz, jP, rA, jQ, jR, jS int32
	var c2, rB, jT, jU, bP, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, rC, rD, rE int32
	var aB, jV, eN, aU, jW, eO, jX, jY, dr, ds, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, rF, rG, rH, rI, dt, du, dv int32
	var dw, rJ, jZ, rK, rL, rM, rN, rO, j0, rP, rQ, e4, e5, rR, rS, rT int32
	var rU, rV, rW, rX, j1, rY, rZ, j2, j3, r0, j4, r1, r2, r3, j5, r4 int32
	var j6, r5, r6, r7, r8, r9, sa, j7, sb, sc, sd, se, sf, e6, e7, sg int32
	var sh, si, j8, sj, j9, gG, ka, kb, kc, e8, kd, ke, bQ, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, e9, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, sk, fa, fb, sl, sm, sn, g1, so, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, sp, kE, sq, sr, ss, st, su, sv, sw, kF, sx, sy, sz int32
	var sA, sB, sC, sD, kG, sE, sF, g2, sG, kH, kI, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, kJ, sP, sQ, sR, sS, sT, sU, sV, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, sW, sX, sY, sZ, s0, s1, Z, s2, s3, s4 int32
	var s5, s6, s7, s8, s9, ta, fc, tb, tc, td, te, fd, tf, tg, th, ti int64
	var tj, tk, tl int64
	_ = sH
	aa = 0
	kK = m.G1
	if kK == 2 {
		goto z
	}
	ak = l0
	dx = l1
	dy = l2
	g3 = aa
	g4 = aa
	fe = aa
	g5 = aa
	ff = aa
	fg = aa
	fh = aa
	fi = aa
	fj = aa
	fk = aa
	fl = aa
	fm = aa
	fn = aa
	fo = aa
	fp = aa
	fq = aa
	fr = aa
	g6 = aa
	fs = aa
	ft = aa
	fu = aa
A:
	ld = m.G1
	if ld == 2 {
		goto B
	}
	fv = aa
C:
	lk = m.G1
	if lk == 0 {
		goto D
	}
	bR = g3
	fw = g4
	fx = g5
	fy = g6
E:
	lm = m.G1
	ha = 0
	if base.B2i32(lm == ha)|base.B2i32(fv == ha) != 0 {
		goto F
	}
G:
	lo = m.G1
	if lo == 0 {
		goto H
	}
	hf = dx
	hg = ff
	hh = fg
	hi = fh
	hj = fj
	hk = fk
	hl = fl
	hm = fm
	hn = fn
	ho = fo
	hp = fp
	hq = fr
	hr = fs
	hs = ft
	ht = fu
I:
	e = ak
	fz = hf
	fA = dy
	c = bR
	aV = fw
	V = fv
	ay = fe
	I = fx
	F = hg
	G = hh
	H = hi
	ab = fi
	J = hj
	O = hk
	L = hl
	K = hm
	W = hn
	N = ho
	P = hp
	ac = fq
	Q = hq
	R = fy
	S = hr
	T = hs
	U = ht
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = m.G1
	if lp == 0 {
		goto J
	}
	aF = fz
	dA = fA
K:
	ls = m.G1
	if aF != 0 {
		goto L
	}
	hu = 1
M:
	if hu != 0 {
		goto N
	}
	aW = dA
	hz = aV
O:
	lw = m.G1
	if lw == 0 {
		goto P
	}
	dC = hz
Q:
	ly = m.G1
	if ly == 0 {
		goto R
	}
	bv = dC
S:
	lz = m.G1
	if bv != 0 {
		goto T
	}
	hA = 1
U:
	if hA != 0 {
		goto V
	}
	hD = aF
	dE = aW
	hE = bv
W:
	lH = m.G1
	if lH == 0 {
		goto X
	}
	dF = hD
	bU = hE
	bV = ay
Y:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(V == 4) != 0 {
		goto Z
	}
aa:
	mj = m.G1
	if mj == 0 {
		goto ab
	}
	dI = dF
	dJ = dE
ac:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(V == 5) != 0 {
		goto ad
	}
ae:
	mm = m.G1
	if mm == 0 {
		goto af
	}
	hP = dI
ag:
	dK = hP
	dL = dJ
	aG = bU
	ax = bV
b:
	mn = m.G1
	if mn == 0 {
		goto ah
	}
	bW = dK
	aC = dL
ai:
	mo = m.G1
	if mo == 0 {
		goto aj
	}
	bX = bW
ak:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(V == 6) != 0 {
		goto al
	}
am:
	mt = m.G1
	if mt == 0 {
		goto an
	}
	aL = aC
ao:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(V == 7) != 0 {
		goto ap
	}
	bw = bX
aq:
	my = m.G1
	if my != 0 {
		goto ar
	}
	dM = base.B2i32(bw == 0)
as:
	mz = m.G1
	if mz == 0 {
		goto at
	}
	dN = bw
	dO = dM
au:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(V == 8) != 0 {
		goto av
	}
aw:
	hS = dN
	hT = dO
ax:
	mE = m.G1
	if mE == 0 {
		goto ay
	}
	fC = hS
	fD = aL
	bY = hT
az:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(V == 9) != 0 {
		goto aA
	}
aB:
	mH = m.G1
	if mH == 0 {
		goto aC
	}
	dP = fC
	bx = fD
	aD = ax
	aE = ac
aD:
	mK = m.G1
	if mK == 0 {
		goto aE
	}
	b1 = dP
	dQ = bx
	b2 = bY
	dR = ab
aF:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(V == 10) != 0 {
		goto aG
	}
aH:
	mR = m.G1
	if mR == 0 {
		goto aI
	}
	fG = b1
	dS = dQ
	b3 = b2
	aX = dR
f:
	mS = m.G1
	if mS != 0 {
		goto aJ
	}
	b4 = c + 120
aK:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(V == 11) != 0 {
		goto aL
	}
aM:
	mV = m.G1
	if mV == 0 {
		goto aN
	}
	by = dS
aO:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(V == 12) != 0 {
		goto aP
	}
	aY = b4
aQ:
	m0 = m.G1
	if m0 == 0 {
		goto aR
	}
	dT = aY
	dU = b3
aS:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(V == 13) != 0 {
		goto aT
	}
aU:
	dV = dT
	aJ = by
	dW = dU
	dX = aX
c:
	m6 = m.G1
	if m6 == 0 {
		goto aV
	}
	b5 = dV
	b6 = dW
	b7 = aD
	b8 = dX
aW:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(V == 14) != 0 {
		goto aX
	}
	fO = aJ
aY:
	nO = m.G1
	if nO == 0 {
		aR = e
		eL = b5
		aI = fO
		aS = c
		ba = b6
		bb = V
		bc = b7
		aT = I
		bd = F
		be = G
		bf = H
		bg = b8
		bh = J
		bi = O
		bj = L
		bk = K
		bl = W
		bm = N
		bn = P
		bo = aE
		bp = Q
		bq = R
		br = S
		bs = T
		bt = U
		goto d
	}
	fP = b5
	d1 = fO
	d2 = b6
	bz = b7
	bA = b8
	aN = aE
g:
	nP = m.G1
	if nP != 0 {
		goto aZ
	}
	d3 = base.B2i32(W == 0)
a0:
	nQ = m.G1
	if nQ == 0 {
		goto a1
	}
	d4 = d3
	d5 = d1
	fQ = d2
a2:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(V == 15) != 0 {
		goto a3
	}
a4:
	nU = m.G1
	if nU == 0 {
		goto a5
	}
	ij = d5
a6:
	ik = d4
	a2 = ij
	d6 = fQ
a7:
	nW = m.G1
	if nW == 0 {
		goto a8
	}
	d7 = ik
a9:
	nX = m.G1
	if nX == 0 {
		goto ba
	}
	d8 = d7
	d9 = a2
bb:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(V == 16) != 0 {
		goto bc
	}
	im = d8
bd:
	fR = im
	fS = d9
h:
	n2 = m.G1
	if n2 == 0 {
		goto be
	}
	ea = fR
	eb = fS
bf:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(V == 17) != 0 {
		goto bg
	}
bh:
	n7 = m.G1
	if n7 == 0 {
		goto bi
	}
	b9 = ea
	ec = eb
	ca = d6
	cb = bz
	cc = bA
	ed = W
bj:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(V == 18) != 0 {
		goto bk
	}
	f1 = ec
bl:
	oR = m.G1
	if oR == 0 {
		aR = e
		eL = b9
		aI = f1
		aS = c
		ba = ca
		bb = V
		bc = cb
		aT = I
		bd = F
		be = G
		bf = H
		bg = cc
		bh = J
		bi = O
		bj = L
		bk = K
		bl = ed
		bm = N
		bn = P
		bo = aN
		bp = Q
		bq = R
		br = S
		bs = T
		bt = U
		goto d
	}
	eg = b9
	eh = f1
	f2 = ca
	f3 = cb
	f4 = cc
	f5 = ed
	f6 = aN
bm:
	oS = m.G1
	if oS != 0 {
		goto bn
	}
	oT = base.B2i32(eg != 144)
	if eg != 144 {
		bF = e
		ga = oT
		cd = eh
		ce = c
		cf = f2
		cg = V
		ch = f3
		bG = I
		ci = F
		cj = G
		ck = H
		cl = f4
		cm = J
		cn = O
		co = L
		cp = K
		cq = f5
		cr = N
		cs = P
		ct = f6
		cu = Q
		cv = R
		cw = S
		cx = T
		cy = U
		goto i
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eh+20)))
	if oU != 0 {
		goto bo
	}
	iF = 1
bp:
	iG = iF
bq:
	bD = eh
	iH = f2
	f7 = f3
	ei = f4
	ej = f5
	ek = f6
	bE = iG
br:
	oV = m.G1
	if oV == 0 {
		goto bs
	}
	iL = bE
	iM = iH
	iN = f7
bt:
	bF = e
	ga = iL
	cd = bD
	ce = c
	cf = iM
	cg = V
	ch = iN
	bG = I
	ci = F
	cj = G
	ck = H
	cl = ei
	cm = J
	cn = O
	co = L
	cp = K
	cq = ej
	cr = N
	cs = P
	ct = ek
	cu = Q
	cv = R
	cw = S
	cx = T
	cy = U
i:
	oY = m.G1
	if oY == 0 {
		goto bu
	}
	gb = ga
bv:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(cg == 19) != 0 {
		goto bw
	}
bx:
	Y = bF
	iQ = gb
	az = cd
	d = ce
	gc = cf
	ap = cg
	gd = ch
	ae = bG
	af = ci
	ag = cj
	al = ck
	aw = cl
	ah = cm
	ad = cn
	ai = co
	am = cp
	aq = cq
	an = cr
	aj = cs
	ar = ct
	ao = cu
	as = cv
	at = cw
	au = cx
	av = cy
by:
	o1 = m.G1
	if o1 != 0 {
		goto bz
	}
	el = base.B2i32(aq == 0)
bA:
	o2 = m.G1
	if o2 == 0 {
		goto bB
	}
	em = el
	en = gc
	ge = gd
bC:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(ap == 20) != 0 {
		goto bD
	}
bE:
	iT = em
	gf = en
	bH = ge
bF:
	o6 = m.G1
	if o6 == 0 {
		goto bG
	}
	eo = iT
bH:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(ap == 21) != 0 {
		goto bI
	}
	cz = eo
bJ:
	pa = m.G1
	pb = m.G1
	if pb != 0 {
		goto bK
	}
	cA = base.B2i32(cz == 0)
bL:
	if cA != 0 {
		goto bM
	}
	iW = 1
bN:
	if iW != 0 {
		goto bO
	}
bP:
	pV = m.G1
	if pV == 0 {
		goto bQ
	}
	cC = cz
bR:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(ap == 23) != 0 {
		goto bS
	}
bT:
	p0 = m.G1
	if p0 == 0 {
		goto bU
	}
	a5 = cA
bV:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(ap == 24) != 0 {
		goto bW
	}
	bK = cC
bX:
	p5 = m.G1
	if p5 != 0 {
		goto bY
	}
	eu = base.B2i32(bK == 0)
bZ:
	p6 = m.G1
	if p6 == 0 {
		goto b0
	}
	ev = bK
	ew = eu
b1:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(ap == 25) != 0 {
		goto b2
	}
b3:
	jg = ev
	jh = ew
b4:
	qb = m.G1
	if qb == 0 {
		goto b5
	}
	cD = jg
	ex = jh
b6:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(ap == 26) != 0 {
		goto b7
	}
	aA = az
b8:
	qf = m.G1
	if qf == 0 {
		goto b9
	}
	ey = cD
	a6 = a5
	a7 = ex
ca:
	qm = m.G1
	if qm == 0 {
		goto cb
	}
	ez = ey
cc:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(ap == 27) != 0 {
		goto cd
	}
ce:
	jo = ez
cf:
	qp = m.G1
	if qp == 0 {
		goto cg
	}
	cE = jo
ch:
	qr = m.G1
	if cE != 0 {
		goto ci
	}
	jp = 1
cj:
	if jp == 0 {
		gt = cE
		gu = aA
		goto j
	}
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(ap == 28) != 0 {
		goto ck
	}
cl:
	qu = m.G1
	if qu == 0 {
		goto cm
	}
	eA = cE
	eB = aA
cn:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(ap == 29) != 0 {
		goto co
	}
	jr = eA
cp:
	gt = jr
	gu = eB
j:
	qz = m.G1
	if qz == 0 {
		goto cq
	}
	eC = gt
	eD = gu
cr:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(ap == 30) != 0 {
		goto cs
	}
ct:
	qE = m.G1
	if qE == 0 {
		goto cu
	}
	eE = eC
	eF = eD
	eG = a6
	eH = a7
	eI = aw
	gx = aq
cv:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(ap == 31) != 0 {
		goto cw
	}
	jK = eF
cx:
	aR = Y
	eL = eE
	aI = jK
	aS = d
	ba = eG
	bb = ap
	bc = eH
	aT = ae
	bd = af
	be = ag
	bf = al
	bg = eI
	bh = ah
	bi = ad
	bj = ai
	bk = am
	bl = gx
	bm = an
	bn = aj
	bo = ar
	bp = ao
	bq = as
	br = at
	bs = au
	bt = av
d:
	ro = m.G1
	if ro != 0 {
		goto cy
	}
	eM = aS + 72
cz:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(bb == 32) != 0 {
		goto cA
	}
cB:
	rr = m.G1
	if rr == 0 {
		goto cC
	}
	jM = eM
cD:
	rt = m.G1
	if rt == 0 {
		goto cE
	}
	jN = aI
cF:
	bu = aR
	gF = jM
	bO = jN
	cF = aS
	cG = ba
	cH = bb
	cI = bc
	cJ = aT
	cK = bd
	cL = be
	cM = bf
	cN = bg
	cO = bh
	cP = bi
	cQ = bj
	cR = bk
	cS = bl
	cT = bm
	cU = bn
	cV = bo
	cW = bp
	cX = bq
	cY = br
	cZ = bs
	c0 = bt
k:
	rv = m.G1
	rw = m.G1
	if rw != 0 {
		goto cG
	}
	c1 = base.B2i32(bO != 15)
cH:
	if c1 != 0 {
		goto cI
	}
	jO = 1
cJ:
	if jO != 0 {
		goto cK
	}
	jS = c1
	c2 = bO
cL:
	rB = m.G1
	if rB == 0 {
		goto cM
	}
	jU = jS
cN:
	bP = bu
	c3 = jU
	c4 = c2
	c5 = cF
	c6 = cG
	c7 = cH
	c8 = cI
	c9 = cJ
	da = cK
	db = cL
	dc = cM
	dd = cN
	de = cO
	df = cP
	dg = cQ
	dh = cR
	di = cS
	dj = cT
	dk = cU
	dl = cV
	dm = cW
	dn = cX
	do = cY
	dp = cZ
	dq = c0
l:
	rC = m.G1
	if base.B2i32(rC == 0)|base.B2i32(c7 == 34) != 0 {
		goto cO
	}
cP:
	rE = m.G1
	if rE == 0 {
		e8 = bP
		kd = c3
		ke = c4
		bQ = c5
		gH = c6
		gI = c7
		gJ = c8
		gK = c9
		gL = da
		gM = db
		gN = dc
		gO = dd
		gP = de
		e9 = df
		gQ = dg
		gR = dh
		gS = di
		gT = dj
		gU = dk
		gV = dl
		gW = dm
		gX = dn
		gY = do
		gZ = dp
		g0 = dq
		goto cQ
	}
	aB = bP
	jV = c3
	eN = c4
	aU = c5
	jW = c6
	eO = c7
	jX = c8
	jY = c9
	dr = da
	ds = db
	eP = dc
	eQ = dd
	eR = de
	eS = df
	eT = dg
	eU = dh
	eV = di
	eW = dj
	eX = dk
	eY = dl
	eZ = dm
	e0 = dn
	e1 = do
	e2 = dp
	e3 = dq
cR:
	rF = m.G1
	if rF == 0 {
		goto cS
	}
	dt = jV
	du = jW
	dv = jX
	dw = jY
cT:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(eO == 35) != 0 {
		goto cU
	}
cV:
	sf = m.G1
	if sf == 0 {
		goto cW
	}
	e6 = dt
	e7 = eN
cX:
	sg = m.G1
	if base.B2i32(sg == 0)|base.B2i32(eO == 36) != 0 {
		goto cY
	}
cZ:
	si = m.G1
	if si == 0 {
		goto c0
	}
	kb = e6
	kc = e7
c1:
	e8 = aB
	kd = kb
	ke = kc
	bQ = aU
	gH = du
	gI = eO
	gJ = dv
	gK = dw
	gL = dr
	gM = ds
	gN = eP
	gO = eQ
	gP = eR
	e9 = eS
	gQ = eT
	gR = eU
	gS = eV
	gT = eW
	gU = eX
	gV = eY
	gW = eZ
	gX = e0
	gY = e1
	gZ = e2
	g0 = e3
cQ:
	sk = m.G1
	if sk == 0 {
		goto c2
	}
	fa = kd
	fb = ke
c3:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(gI == 37) != 0 {
		goto c4
	}
	g1 = fb
c5:
	so = m.G1
	if so == 0 {
		goto c6
	}
	kf = e8
	kg = fa
	kh = g1
	ki = bQ
	kj = gH
	kk = gI
	kl = gJ
	km = gK
	kn = gL
	ko = gM
	kp = gN
	kq = gO
	kr = gP
	ks = e9
	kt = gQ
	ku = gR
	kv = gS
	kw = gT
	kx = gU
	ky = gV
	kz = gW
	kA = gX
	kB = gY
	kC = gZ
	kD = g0
c7:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(kk == 38) != 0 {
		goto c8
	}
c9:
	sV = m.G1
	if sV == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 96
	kO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(X)))
	kQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(X)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(X)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(X)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(X)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(X)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(X)+40))
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	k3 = *(*int32)(unsafe.Add(a, uint32(X)+60))
	k4 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	k5 = *(*int32)(unsafe.Add(a, uint32(X)+68))
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+72))
	k7 = *(*int32)(unsafe.Add(a, uint32(X)+76))
	k8 = *(*int32)(unsafe.Add(a, uint32(X)+80))
	k9 = *(*int32)(unsafe.Add(a, uint32(X)+84))
	la = *(*int32)(unsafe.Add(a, uint32(X)+88))
	lb = *(*int32)(unsafe.Add(a, uint32(X)+92))
	lc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ak = kP
	dx = lc
	dy = kQ
	g3 = kR
	g4 = kS
	fe = kT
	g5 = kU
	ff = kV
	fg = kW
	fh = kX
	fi = kZ
	fj = k0
	fk = k1
	fl = k2
	fm = k3
	fn = kY
	fo = k4
	fp = k5
	fq = k6
	fr = k7
	g6 = k8
	fs = k9
	ft = la
	fu = lb
	goto A
a:
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = E
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 4
	s1 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(Z)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+92)) = D
	s2 = m.G2
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4 + 96
	m.StepsLeft = b
	return 0
B:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	fv = lj
	goto C
D:
	ll = m.G0
	dz = ll - 176
	m.G0 = dz
	g7 = ak + 204
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(dz)+96)) = g8
	g9 = ak + 196
	s5 = *(*int64)(unsafe.Add(a, uint32(g9)))
	*(*int64)(unsafe.Add(a, uint32(dz)+88)) = s5
	bR = dz
	fw = g8
	fx = g9
	fy = g7
	goto E
F:
	m.StepsLeft = b - 1
	Fn12017(m, ak)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		f = ak
		g = dx
		h = dy
		i = bR
		j = fw
		k = fe
		l = fx
		n = ff
		o = fg
		p = fh
		q = fi
		r = fj
		s = fk
		t = fl
		u = fm
		v = fn
		w = fo
		x = fp
		y = fq
		z = fr
		A = fy
		B = fs
		C = ft
		D = fu
		E = 0
		goto a
	}
	goto G
H:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+80)) = hb
	*(*int64)(unsafe.Add(a, uint32(bR)+72)) = 0
	hc = 4
	hd = dx & hc
	he = dy + 1
	hf = he
	hg = ak + 276
	hh = ak + hc
	hi = ak + 172
	hj = ak + 28
	hk = ak + 184
	hl = he & 65535
	hm = ak + 192
	hn = hb
	ho = ak + 188
	hp = ak + 156
	hq = hd
	hr = ak + 288
	hs = hd | 2
	ht = ak + 200
	goto I
J:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	lq = base.B2i32(aK == 1)
	if aK == 1 {
		bu = e
		gF = lq
		bO = aK
		cF = c
		cG = aV
		cH = V
		cI = ay
		cJ = I
		cK = F
		cL = G
		cM = H
		cN = ab
		cO = J
		cP = O
		cQ = L
		cR = K
		cS = W
		cT = N
		cU = P
		cV = ac
		cW = Q
		cX = R
		cY = S
		cZ = T
		c0 = U
		goto k
	}
	lr = base.B2i32(aK == 37)
	if aK == 37 {
		bu = e
		gF = lr
		bO = aK
		cF = c
		cG = aV
		cH = V
		cI = ay
		cJ = I
		cK = F
		cL = G
		cM = H
		cN = ab
		cO = J
		cP = O
		cQ = L
		cR = K
		cS = W
		cT = N
		cU = P
		cV = ac
		cW = Q
		cX = R
		cY = S
		cZ = T
		c0 = U
		goto k
	}
	aF = base.B2i32(aK != 15)
	dA = aK
	goto K
L:
	hu = ls
	goto M
N:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(V == 1) != 0 {
		goto db
	}
dc:
	lv = m.G1
	if lv == 0 {
		goto dd
	}
	hx = dA
	hy = aV
de:
	aW = hx
	hz = hy
	goto O
db:
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
	hv = 1
	lu = m.G1
	if lu == hv {
		f = e
		g = aF
		h = dA
		i = c
		j = aV
		k = ay
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = hv
		goto a
	}
	goto dc
dd:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	hw = base.B2i32(dB == 37)
	if dB == 37 {
		bP = e
		c3 = aF
		c4 = dB
		c5 = c
		c6 = hw
		c7 = V
		c8 = ay
		c9 = I
		da = F
		db = G
		dc = H
		dd = ab
		de = J
		df = O
		dg = L
		dh = K
		di = W
		dj = N
		dk = P
		dl = ac
		dm = Q
		dn = R
		do = S
		dp = T
		dq = U
		goto l
	}
	hx = dB
	hy = hw
	goto de
P:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dC = base.B2i32(lx == 0)
	goto Q
R:
	if dC != 0 {
		dK = aF
		dL = aW
		aG = dC
		ax = ay
		goto b
	}
	bv = base.B2i32(aW != 3)
	goto S
T:
	hA = lz
	goto U
V:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(V == 2) != 0 {
		goto df
	}
dg:
	lC = m.G1
	if lC == 0 {
		goto dh
	}
	bS = aF
	bT = aW
	dD = bv
di:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(V == 3) != 0 {
		goto dj
	}
dk:
	lG = m.G1
	if lG == 0 {
		dK = bS
		dL = bT
		aG = dD
		ax = ay
		goto b
	}
	hD = bS
	dE = bT
	hE = dD
	goto W
df:
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		f = e
		g = aF
		h = aW
		i = c
		j = bv
		k = ay
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 2
		goto a
	}
	goto dg
dh:
	if aF != 0 {
		dK = aF
		dL = aW
		aG = bv
		ax = ay
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(N)))
	lD = *(*int32)(unsafe.Add(a, uint32(H)))
	hC = *(*int32)(unsafe.Add(a, uint32(K)))
	bS = hB - lD
	bT = hC - hB
	dD = hC
	goto di
dj:
	m.StepsLeft = b - 1
	Fn11712(m, G, F, bS, bT, 146)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		f = e
		g = bS
		h = bT
		i = c
		j = dD
		k = ay
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 3
		goto a
	}
	goto dk
X:
	lI = *(*int32)(unsafe.Add(a, uint32(K)))
	lJ = *(*int32)(unsafe.Add(a, uint32(H)))
	dF = lJ
	bU = lI
	bV = c - -64
	goto Y
Z:
	hF = 0
	lL = m.G1
	if lL == 2 {
		goto dl
	}
	dG = bV
	dH = dE
dm:
	lS = m.G1
	if lS == 2 {
		goto dn
	}
	hH = hF
do:
	lZ = m.G1
	l3 = m.G1
	if l3 != 0 {
		goto dp
	}
	hI = base.B2i32(4294967125 < uint32(dH-171))
dq:
	if hI != 0 {
		goto dr
	}
	hJ = 1
ds:
	if hJ != 0 {
		goto dt
	}
du:
	l7 = m.G1
	if l7 == 0 {
		goto dv
	}
m:
	mi = m.G1
	if mi == 1 {
		f = e
		g = dF
		h = dE
		i = c
		j = bU
		k = bV
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 4
		goto a
	}
	goto aa
dl:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 8
	lP = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(hG)))
	lR = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	dG = lQ
	dH = lR
	goto dm
dw:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = 0
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = dG
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = dH
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	goto m
dn:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	hH = lY
	goto do
dp:
	hI = hF
	goto dq
dr:
	hJ = lZ
	goto ds
dt:
	l4 = m.G1
	hK = 0
	if base.B2i32(l4 == hK)|base.B2i32(hH == hK) != 0 {
		goto dx
	}
dy:
	l6 = m.G1
	if l6 == 0 {
		goto dz
	}
	goto du
dx:
	m.StepsLeft = b - 1
	Fn12616(m, 25374025, 25299270, 723, 25249757)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		goto dw
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	hL = dH << 1
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(hL)+uint32(_consts[55]))))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(hL)+uint32(_consts[56]))))
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = l8 - hM
	*(*int32)(unsafe.Add(a, uint32(dG))) = hM + 27900512
	goto m
ab:
	s6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = s6
	dI = bU - dF
	dJ = c + 56
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11718(m, G, F, dI, 0, 28, dJ)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		f = e
		g = dI
		h = dJ
		i = c
		j = bU
		k = bV
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 5
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(N))) = hO
	hP = hO
	goto ag
ah:
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bW = hQ - 165
	aC = hQ
	goto ai
aj:
	switch bW {
	case 0:
		fC = bW
		fD = aC
		bY = aG
		goto az
	case 1:
		fP = bW
		d1 = aC
		d2 = aG
		bz = ax
		bA = ab
		aN = ac
		goto g
	default:
	}
	mp = base.B2i32(aC == 116)
	if aC == 116 {
		fP = mp
		d1 = aC
		d2 = aG
		bz = ax
		bA = ab
		aN = ac
		goto g
	}
	mq = base.B2i32(aC == 37)
	if aC == 37 {
		bP = e
		c3 = mq
		c4 = aC
		c5 = c
		c6 = aG
		c7 = V
		c8 = ax
		c9 = I
		da = F
		db = G
		dc = H
		dd = ab
		de = J
		df = O
		dg = L
		dh = K
		di = W
		dj = N
		dk = P
		dl = ac
		dm = Q
		dn = R
		do = S
		dp = T
		dq = U
		goto l
	}
	bX = c + 120
	goto ak
al:
	m.StepsLeft = b - 1
	Fn12057(m, bX, e, 14, T, 26, L)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		f = e
		g = bX
		h = aC
		i = c
		j = aG
		k = ax
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 6
		goto a
	}
	goto am
an:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aL = mu
	goto ao
ap:
	hR = 1
	m.StepsLeft = b - 1
	mw = Fn12159(m, e, aL, hR)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == hR {
		f = e
		g = bX
		h = aL
		i = c
		j = aG
		k = ax
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 7
		goto a
	}
	bw = mw
	goto aq
ar:
	dM = aG
	goto as
at:
	if dM != 0 {
		hS = bw
		hT = dM
		goto ax
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	mB = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dN = mB
	dO = mA
	goto au
av:
	m.StepsLeft = b - 1
	Fn11712(m, G, F, dO, dN, 295)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		f = e
		g = dN
		h = aL
		i = c
		j = dO
		k = ax
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 8
		goto a
	}
	goto aw
ay:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	hU = base.B2i32(fB != 87)
	if fB != 87 {
		eg = fB
		eh = aL
		f2 = hU
		f3 = ax
		f4 = ab
		f5 = W
		f6 = ac
		goto bm
	}
	bD = aL
	iH = hU
	f7 = ax
	ei = ab
	ej = W
	ek = ac
	bE = 2
	goto br
aA:
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f = e
		g = fC
		h = fD
		i = c
		j = bY
		k = ax
		l = I
		n = F
		o = G
		p = H
		q = ab
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = ac
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 9
		goto a
	}
	goto aB
aC:
	mI = *(*int32)(unsafe.Add(a, uint32(K)))
	mJ = *(*int32)(unsafe.Add(a, uint32(N)))
	hV = *(*int32)(unsafe.Add(a, uint32(I)))
	dP = hV - 1
	bx = hV
	aD = mJ
	aE = mI
	goto aD
aE:
	switch dP {
	case 0, 2:
		goto dA
	case 1:
		fG = dP
		dS = bx
		b3 = bY
		aX = ab
		goto f
	default:
	}
	mL = base.B2i32(bx != 37)
	if bx != 37 {
		fG = mL
		dS = bx
		b3 = bY
		aX = ab
		goto f
	}
dA:
	hW = S
	bZ = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = hW
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = 19
	b0 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if b0 == 0 {
		fF = hY
		goto n
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b0+30))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b0+28))))
	if mM&1 == 0 {
		goto dD
	}
	h0 = 1
	if hZ&h0 == 0 {
		hW = b0
		bZ = h0
		goto dB
	}
	fE = 0
	h1 = 8
	mN = base.B2i32(bZ&1 == fE)
	if bZ&1 == fE {
		dV = mN
		aJ = fE
		dW = h1
		dX = bZ
		goto c
	}
	fF = h1
n:
	mO = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = aD - mO
	dQ = aE - aD
	b2 = fF
	dR = bZ
	goto aF
dD:
	if hZ&1 == 0 {
		hX = b0
		goto dC
	}
	fF = hY
	goto n
aG:
	m.StepsLeft = b - 1
	Fn11712(m, G, F, b1, dQ, b2)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = e
		g = b1
		h = dQ
		i = c
		j = b2
		k = aD
		l = I
		n = F
		o = G
		p = H
		q = dR
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aE
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 10
		goto a
	}
	goto aH
aI:
	dV = b1
	aJ = 0
	dW = b2
	dX = dR
	goto c
aJ:
	b4 = fG
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn12057(m, b4, e, 14, Q, 27, L)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		f = e
		g = b4
		h = dS
		i = c
		j = b3
		k = aD
		l = I
		n = F
		o = G
		p = H
		q = aX
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aE
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 11
		goto a
	}
	goto aM
aN:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+120))
	by = mW
	goto aO
aP:
	h2 = 1
	m.StepsLeft = b - 1
	mY = Fn12159(m, e, by, h2)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == h2 {
		f = e
		g = b4
		h = by
		i = c
		j = b3
		k = aD
		l = I
		n = F
		o = G
		p = H
		q = aX
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aE
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 12
		goto a
	}
	aY = mY
	goto aQ
aR:
	m1 = base.B2i32(aY == 0)
	if aY == 0 {
		dV = aY
		aJ = by
		dW = m1
		dX = aX
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	dT = m3
	dU = m2
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn11712(m, G, F, dU, dT, 295)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		f = e
		g = dT
		h = by
		i = c
		j = dU
		k = aD
		l = I
		n = F
		o = G
		p = H
		q = aX
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aE
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 13
		goto a
	}
	goto aU
aV:
	m7 = *(*int32)(unsafe.Add(a, uint32(J)))
	h3 = m7 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	m8 = *(*int32)(unsafe.Add(a, uint32(H)))
	fH = aD - m8
	m9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 0 {
		goto dE
	}
	na = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	nb = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	h5 = aE - aD
	h6 = na + (nb - fH)
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = h6
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h5
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fH
	s7 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s8
	b5 = c + 32
	b6 = h3
	b7 = c + 24
	b8 = m9
	goto aW
dE:
	h4 = aE - aD
	h5 = h4
	h6 = h4
	goto dF
aX:
	dY = 0
	nd = m.G1
	if nd == 2 {
		goto dG
	}
	dZ = b8
	fI = b6
	fJ = dY
	fK = b5
	fL = b7
	fM = aJ
	h7 = dY
dH:
	np = m.G1
	if np == 2 {
		goto dI
	}
	h8 = dY
dJ:
	nw = m.G1
	if nw == 0 {
		goto dK
	}
	a0 = h7
	ia = dY
dL:
	nx = m.G1
	if nx == 0 {
		goto dM
	}
dN:
	nz = m.G1
	id = 0
	if base.B2i32(nz == id)|base.B2i32(h8 == id) != 0 {
		goto dO
	}
	ie = a0
dP:
	aM = ie
dQ:
	nC = m.G1
	if nC == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nN = m.G1
	if nN == 1 {
		f = e
		g = b5
		h = aJ
		i = c
		j = b6
		k = b7
		l = I
		n = F
		o = G
		p = H
		q = b8
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aE
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 14
		goto a
	}
	fO = ig
	goto aY
dG:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 28
	nh = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(aZ)))
	nj = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	nk = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	nl = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	no = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	dZ = ni
	fI = no
	fJ = nj
	fK = nk
	fL = nl
	fM = nm
	h7 = nn
	goto dH
dS:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dZ
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = fK
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = fL
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = a0
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 28
	ig = 0
	goto o
dI:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	h8 = nv
	goto dJ
dK:
	h9 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	a0 = h9
	ia = base.B2i32(h9 == 0)
	goto dL
dM:
	if ia != 0 {
		goto p
	}
	ny = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	ib = ny - fN
	ic = a0 + fN
	d0 = (-12 - ic) & 3
	if uint32(ib) < uint32(d0) {
		goto p
	}
	if !(uint32(ib-d0) < 28) {
		*(*int32)(unsafe.Add(a, uint32(a0+8))) = d0 + fN + 28
		aM = d0 + (ic + 12)
		goto dQ
	}
p:
	goto dN
dO:
	m.StepsLeft = b - 1
	nA = Fn11646(m, dZ, 28, 4)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		goto dS
	}
	ie = nA
	goto dP
dR:
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = fM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = fI
	*(*uint16)(unsafe.Add(a, uint32(aM)+2)) = uint16(fJ)
	nD = 140
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(nD)
	s9 = *(*int64)(unsafe.Add(a, uint32(fL)))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(fK)))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ta
	ig = aM
	goto o
aZ:
	d3 = fP
	goto a0
a1:
	if d3 != 0 {
		ik = d3
		a2 = d1
		d6 = d2
		goto a7
	}
	ih = *(*int32)(unsafe.Add(a, uint32(U)))
	nR = *(*int32)(unsafe.Add(a, uint32(H)))
	ii = *(*int32)(unsafe.Add(a, uint32(R)))
	d4 = ih - nR
	d5 = ii - ih
	fQ = ii
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn11712(m, G, F, d4, d5, 116)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		f = e
		g = d4
		h = d5
		i = c
		j = fQ
		k = bz
		l = I
		n = F
		o = G
		p = H
		q = bA
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aN
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 15
		goto a
	}
	goto a4
a5:
	nV = *(*int32)(unsafe.Add(a, uint32(I)))
	ij = nV
	goto a6
a8:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = il
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = il
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fc
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fc
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fc
	d7 = a2 - 1
	goto a9
ba:
	switch d7 {
	case 0, 1, 5, 14, 16, 18, 36:
		fR = d7
		fS = a2
		goto h
	case 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto dT
	default:
	}
	nY = base.B2i32(a2 == 85)
	if a2 == 85 {
		fR = nY
		fS = a2
		goto h
	}
dT:
	d8 = c + 120
	d9 = c + 152
	goto bb
bc:
	m.StepsLeft = b - 1
	n0 = Fn12185(m, e, d8, d9, L)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		f = e
		g = d8
		h = d9
		i = c
		j = d6
		k = bz
		l = I
		n = F
		o = G
		p = H
		q = bA
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aN
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 16
		goto a
	}
	im = n0
	goto bd
be:
	in = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if in != 0 {
		goto dU
	}
dV:
	n4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = n4
	eb = c + 152
	goto bf
dU:
	n3 = *(*int32)(unsafe.Add(a, uint32(c+136)))
	m.StepsLeft = b - 1
	Fn5863(m, n3, in<<4)
	a = m.M
	b = m.StepsLeft
	goto dV
bg:
	m.StepsLeft = b - 1
	Fn11755(m, P, ea, eb)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		f = e
		g = ea
		h = eb
		i = c
		j = d6
		k = bz
		l = I
		n = F
		o = G
		p = H
		q = bA
		r = J
		s = O
		t = L
		u = K
		v = W
		w = N
		x = P
		y = aN
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 17
		goto a
	}
	goto bh
bi:
	io = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if io == 0 {
		goto dW
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+io<<2-4)))
	n8 = *(*int32)(unsafe.Add(a, uint32(ir+12)))
	is = 8
	n9 = *(*int32)(unsafe.Add(a, uint32(ir+is)))
	oa = *(*int32)(unsafe.Add(a, uint32(iq)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa+is)))
	it = n8 + n9
	fT = ob
dX:
	oc = *(*int32)(unsafe.Add(a, uint32(J)))
	iu = oc + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iu
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = it - fT
	od = *(*int32)(unsafe.Add(a, uint32(e)))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = tc
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+161)))
	if oe != 0 {
		goto dY
	}
	fU = 4
dZ:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(c)+162)))
	if of != 0 {
		goto d0
	}
	iv = fU | 8
d1:
	b9 = iv
	ec = od
	ca = iu
	cb = c + 48
	cc = c + 40
	ed = 1
	goto bj
dW:
	ip = 0
	it = ip
	fT = ip
	goto dX
dY:
	fU = 0
	goto dZ
d0:
	iv = fU
	goto d1
bk:
	fV = 0
	oh = m.G1
	if oh == 2 {
		goto d2
	}
	ee = ec
	fW = ca
	fX = b9
	fY = cb
	fZ = cc
	iw = fV
d3:
	os = m.G1
	if os == 2 {
		goto d4
	}
	ix = fV
d5:
	oz = m.G1
	if oz == 0 {
		goto d6
	}
	a3 = iw
	iz = fV
d7:
	oA = m.G1
	if oA == 0 {
		goto d8
	}
d9:
	oC = m.G1
	iC = 0
	if base.B2i32(oC == iC)|base.B2i32(ix == iC) != 0 {
		goto ea
	}
	iD = a3
eb:
	a4 = iD
ec:
	oF = m.G1
	if oF == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	oQ = m.G1
	if oQ == 1 {
		f = e
		g = b9
		h = ec
		i = c
		j = ca
		k = cb
		l = I
		n = F
		o = G
		p = H
		q = cc
		r = J
		s = O
		t = L
		u = K
		v = ed
		w = N
		x = P
		y = aN
		z = Q
		A = R
		B = S
		C = T
		D = U
		E = 18
		goto a
	}
	f1 = iE
	goto bl
d2:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 24
	ol = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ol)))
	om = *(*int32)(unsafe.Add(a, uint32(bB)))
	on = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	oo = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	op = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	or = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ee = om
	fW = or
	fX = on
	fY = oo
	fZ = op
	iw = oq
	goto d3
ee:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = 0
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ee
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = fW
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fY
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = a3
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 24
	iE = 0
	goto q
d4:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	ix = oy
	goto d5
d6:
	iy = *(*int32)(unsafe.Add(a, uint32(ee)))
	a3 = iy
	iz = base.B2i32(iy == 0)
	goto d7
d8:
	if iz != 0 {
		goto r
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	iA = oB - f0
	iB = a3 + f0
	ef = (-12 - iB) & 3
	if uint32(iA) < uint32(ef) {
		goto r
	}
	if !(uint32(iA-ef) < 24) {
		*(*int32)(unsafe.Add(a, uint32(a3+8))) = ef + f0 + 24
		a4 = ef + (iB + 12)
		goto ec
	}
r:
	goto d9
ea:
	m.StepsLeft = b - 1
	oD = Fn11646(m, ee, 24, 4)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		goto ee
	}
	iD = oD
	goto eb
ed:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = fW
	*(*uint16)(unsafe.Add(a, uint32(a4)+2)) = uint16(fX)
	oG = 91
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(oG)
	td = *(*int64)(unsafe.Add(a, uint32(fZ)))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = td
	te = *(*int64)(unsafe.Add(a, uint32(fY)))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = te
	iE = a4
	goto q
bn:
	iG = eg
	goto bq
bo:
	iF = 2
	goto bp
bs:
	iI = *(*int32)(unsafe.Add(a, uint32(bD+36)))
	oW = base.B2i32(iI != bE)
	if iI != bE {
		bF = e
		ga = bE
		cd = bD
		ce = c
		cf = oW
		cg = V
		ch = f7
		bG = I
		ci = F
		cj = G
		ck = H
		cl = ei
		cm = J
		cn = O
		co = L
		cp = K
		cq = ej
		cr = N
		cs = P
		ct = ek
		cu = Q
		cv = R
		cw = S
		cx = T
		cy = U
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	oX = *(*int32)(unsafe.Add(a, uint32(H)))
	f9 = f8 + oX
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(f9+bE-1))))
	iK = base.B2i32(iJ == 58)
	if iJ == 58 {
		Y = e
		iQ = iK
		az = bD
		d = c
		gc = f9
		ap = V
		gd = f8
		ae = I
		af = F
		ag = G
		al = H
		aw = ei
		ah = J
		ad = O
		ai = L
		am = K
		aq = ej
		an = N
		aj = P
		ar = ek
		ao = Q
		as = R
		at = S
		au = T
		av = U
		goto by
	}
	iL = iK
	iM = f9
	iN = f8
	goto bt
bu:
	iO = *(*int32)(unsafe.Add(a, uint32(bG)))
	iP = base.B2i32(iO != 57)
	if iO != 57 {
		aR = bF
		eL = iP
		aI = cd
		aS = ce
		ba = cf
		bb = cg
		bc = ch
		aT = bG
		bd = ci
		be = cj
		bf = ck
		bg = cl
		bh = cm
		bi = cn
		bj = co
		bk = cp
		bl = cq
		bm = cr
		bn = cs
		bo = ct
		bp = cu
		bq = cv
		br = cw
		bs = cx
		bt = cy
		goto d
	}
	gb = iP
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn12017(m, bF)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == 1 {
		f = bF
		g = gb
		h = cd
		i = ce
		j = cf
		k = ch
		l = bG
		n = ci
		o = cj
		p = ck
		q = cl
		r = cm
		s = cn
		t = co
		u = cp
		v = cq
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = 19
		goto a
	}
	goto bx
bz:
	el = iQ
	goto bA
bB:
	if el != 0 {
		iT = el
		gf = gc
		bH = gd
		goto bF
	}
	iR = *(*int32)(unsafe.Add(a, uint32(an)))
	o3 = *(*int32)(unsafe.Add(a, uint32(al)))
	iS = *(*int32)(unsafe.Add(a, uint32(am)))
	em = iS - iR
	en = iR - o3
	ge = iS
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn11712(m, ag, af, en, em, 116)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		f = Y
		g = em
		h = az
		i = d
		j = en
		k = ge
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 20
		goto a
	}
	goto bE
bG:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = iU
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = fd
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = iU
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = fd
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = fd
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = fd
	eo = d + 120
	goto bH
bI:
	iV = 1
	m.StepsLeft = b - 1
	o8 = Fn12310(m, Y, eo, az, iV)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == iV {
		f = Y
		g = eo
		h = az
		i = d
		j = gf
		k = bH
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 21
		goto a
	}
	cz = o8
	goto bJ
bK:
	cA = gf
	goto bL
bM:
	iW = pa
	goto bN
bO:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(ap == 22) != 0 {
		goto ef
	}
eg:
	goto bP
ef:
	bI = 0
	pd = m.G1
	if pd == 2 {
		goto eh
	}
	aP = Y
	bJ = cz
	ep = az
	iX = bI
	gg = bI
	iY = bI
	iZ = bI
	gh = bI
ei:
	pq = m.G1
	if pq == 2 {
		goto ej
	}
	gi = bI
ek:
	px = m.G1
	if px == 0 {
		goto el
	}
	aH = iX
	eq = iY
	er = iZ
em:
	pz = m.G1
	i1 = 0
	if base.B2i32(pz == i1)|base.B2i32(gi == i1) != 0 {
		goto en
	}
eo:
	pB = m.G1
	if pB == 0 {
		goto ep
	}
	gk = aP
	gl = bJ
	gm = ep
	gn = gg
	i4 = eq
	i5 = er
	gp = gh
eq:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(gi == 1) != 0 {
		goto er
	}
es:
	pK = m.G1
	if pK == 0 {
		goto et
	}
s:
	pU = m.G1
	if pU == 1 {
		f = Y
		g = cz
		h = az
		i = d
		j = cA
		k = bH
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 22
		goto a
	}
	goto eg
eh:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 32
	ph = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ph)))
	pi = *(*int32)(unsafe.Add(a, uint32(aO)))
	pj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	pn = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	po = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	pp = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	aP = pi
	bJ = pj
	ep = pk
	iX = pl
	gg = pp
	iY = pm
	iZ = pn
	gh = po
	goto ei
t:
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = je
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 4
	pQ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i7
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = i9
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = jb
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = jc
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = jd
	*(*int32)(unsafe.Add(a, uint32(aQ)+28)) = ja
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 32
	goto s
ej:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	gi = pw
	goto ek
el:
	py = m.G0
	cB = py - 32
	m.G0 = cB
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(cB)+24)) = i0
	*(*int64)(unsafe.Add(a, uint32(cB)+16)) = 0
	aH = cB
	eq = cB + 16
	er = i0
	goto em
en:
	m.StepsLeft = b - 1
	Fn12317(m, eq, aP, bJ)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		i7 = aP
		i8 = bJ
		i9 = ep
		ja = gg
		jb = eq
		jc = er
		jd = gh
		je = 0
		goto t
	}
	goto eo
ep:
	pC = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	pD = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	i2 = aH + 16
	m.StepsLeft = b - 1
	gj = Fn11652(m, i2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn11653(m, i2)
	a = m.M
	b = m.StepsLeft
	if es != 0 {
		goto eu
	}
	et = er
ev:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = gj
	if et != 0 {
		goto ew
	}
	i3 = es
ex:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = i3
	pF = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	pG = *(*int32)(unsafe.Add(a, uint32(aP+452)))
	m.StepsLeft = b - 1
	pH = Fn11742(m, aP+380, pF, pG)
	a = m.M
	b = m.StepsLeft
	tf = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(aH))) = tf
	gk = aP + 264
	gl = pH
	gm = aP + 4
	gn = pD
	i4 = es
	i5 = et
	gp = pC
	goto eq
eu:
	m.StepsLeft = b - 1
	pE = Fn11935(m, gj, 0, es)
	a = m.M
	b = m.StepsLeft
	et = pE
	goto ev
ew:
	i3 = et - gj
	goto ex
er:
	m.StepsLeft = b - 1
	Fn11720(m, gm, gk, gn, gp, 313, aH, gl)
	a = m.M
	b = m.StepsLeft
	i6 = 1
	pJ = m.G1
	if pJ == i6 {
		i7 = gk
		i8 = gl
		i9 = gm
		ja = gn
		jb = i4
		jc = i5
		jd = gp
		je = i6
		goto t
	}
	goto es
et:
	m.StepsLeft = b - 1
	Fn11675(m, aH+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + 32
	goto s
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	pW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if pW == 57 {
		goto ey
	}
ez:
	cC = d + 168
	goto bR
ey:
	pX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = pX
	tg = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = tg
	goto ez
bS:
	m.StepsLeft = b - 1
	Fn12057(m, cC, Y, 14, ao, 135, ai)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		f = Y
		g = cC
		h = az
		i = d
		j = cA
		k = bH
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 23
		goto a
	}
	goto bT
bU:
	p1 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	a5 = p1
	goto bV
bW:
	jf = 1
	m.StepsLeft = b - 1
	p3 = Fn12159(m, Y, a5, jf)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == jf {
		f = Y
		g = cC
		h = az
		i = d
		j = a5
		k = bH
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 24
		goto a
	}
	bK = p3
	goto bX
bY:
	eu = bH
	goto bZ
b0:
	if eu != 0 {
		jg = bK
		jh = eu
		goto b4
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	ev = p8
	ew = p7
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn11712(m, ag, af, ew, ev, 295)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
		f = Y
		g = ev
		h = az
		i = d
		j = a5
		k = ew
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 25
		goto a
	}
	goto b3
b5:
	ji = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if ji != 0 {
		goto eA
	}
	jj = 0
eB:
	cD = jj
	ex = ji
	goto b6
eA:
	jj = d + 104
	goto eB
b7:
	m.StepsLeft = b - 1
	qd = Fn12022(m, Y, az, cD, a5)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		f = Y
		g = cD
		h = az
		i = d
		j = a5
		k = ex
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 26
		goto a
	}
	aA = qd
	goto b8
b9:
	jk = 2
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(aA+jk))))
	if qg&jk == 0 {
		goto eC
	}
eD:
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if qi != 8 {
		gq = cD
		goto u
	}
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+162)) = uint8(qj)
	jl = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	if bL == 144 {
		gr = bL
		goto v
	}
	if bL != 87 {
		gq = bL
		goto u
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(jl+2))))
	if qk&4 == 0 {
		gr = bL
		goto v
	}
	gq = bL
u:
	ql = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(ql)
	gr = gq
v:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if gs == -1 {
		kf = Y
		kg = gr
		kh = aA
		ki = d
		kj = gs
		kk = ap
		kl = ex
		km = ae
		kn = af
		ko = ag
		kp = al
		kq = aw
		kr = ah
		ks = ad
		kt = ai
		ku = am
		kv = aq
		kw = an
		kx = aj
		ky = ar
		kz = ao
		kA = as
		kB = at
		kC = au
		kD = av
		goto c7
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ey = jm
	a6 = gs
	a7 = base.B2i32(jm&31 == 0)
	goto ca
eC:
	qh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(qh)
	goto eD
cb:
	if a7 != 0 {
		ez = d + 152
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = ey + 4
	jn = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = jn
	jo = jn
	goto cf
cd:
	m.StepsLeft = b - 1
	Fn11754(m, aj, ez, aA)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		f = Y
		g = ez
		h = aA
		i = d
		j = a6
		k = a7
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 27
		goto a
	}
	goto ce
cg:
	qq = *(*int32)(unsafe.Add(a, uint32(ae)))
	cE = base.B2i32(qq != 3)
	goto ch
ci:
	jp = qr
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn12017(m, Y)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == 1 {
		f = Y
		g = cE
		h = aA
		i = d
		j = a6
		k = a7
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 28
		goto a
	}
	goto cl
cm:
	jq = *(*int32)(unsafe.Add(a, uint32(ae)))
	qv = base.B2i32(jq == 37)
	if jq == 37 {
		gt = qv
		gu = aA
		goto j
	}
	eA = d + 120
	eB = d + 152
	goto cn
co:
	m.StepsLeft = b - 1
	qx = Fn12185(m, Y, eA, eB, ai)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		f = Y
		g = eA
		h = eB
		i = d
		j = a6
		k = a7
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 29
		goto a
	}
	jr = qx
	goto cp
cq:
	js = *(*int32)(unsafe.Add(a, uint32(d+144)))
	if js != 0 {
		goto eE
	}
eF:
	qB = *(*int32)(unsafe.Add(a, uint32(Y)))
	eC = qB
	eD = d + 152
	goto cr
eE:
	qA = *(*int32)(unsafe.Add(a, uint32(d+136)))
	m.StepsLeft = b - 1
	Fn5863(m, qA, js<<4)
	a = m.M
	b = m.StepsLeft
	goto eF
cs:
	m.StepsLeft = b - 1
	Fn11755(m, aj, eC, eD)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == 1 {
		f = Y
		g = eC
		h = eD
		i = d
		j = a6
		k = a7
		l = ae
		n = af
		o = ag
		p = al
		q = aw
		r = ah
		s = ad
		t = ai
		u = am
		v = aq
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 30
		goto a
	}
	goto ct
cu:
	jt = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if jt == 0 {
		goto eG
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d)+156))
	jw = *(*int32)(unsafe.Add(a, uint32(jv+jt<<2-4)))
	qF = *(*int32)(unsafe.Add(a, uint32(jw+12)))
	jx = 8
	qG = *(*int32)(unsafe.Add(a, uint32(jw+jx)))
	qH = *(*int32)(unsafe.Add(a, uint32(jv)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+jx)))
	jy = qF + qG
	gv = qI
eH:
	qJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	jz = qJ + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jz
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = gv
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = jy - gv
	qK = *(*int32)(unsafe.Add(a, uint32(Y)))
	th = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ti
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+161)))
	if qL != 0 {
		goto eI
	}
	gw = 4
eJ:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+162)))
	if qM != 0 {
		goto eK
	}
	jA = gw | 8
eL:
	eE = jz
	eF = qK
	eG = jA
	eH = d + 16
	eI = d + 8
	gx = 1
	goto cv
eG:
	ju = 0
	jy = ju
	gv = ju
	goto eH
eI:
	gw = 0
	goto eJ
eK:
	jA = gw
	goto eL
cw:
	gy = 0
	qO = m.G1
	if qO == 2 {
		goto eM
	}
	eJ = eF
	gz = eE
	gA = eG
	gB = eH
	gC = eI
	jB = gy
eN:
	qZ = m.G1
	if qZ == 2 {
		goto eO
	}
	jC = gy
eP:
	q6 = m.G1
	if q6 == 0 {
		goto eQ
	}
	a8 = jB
	jE = gy
eR:
	q7 = m.G1
	if q7 == 0 {
		goto eS
	}
eT:
	q9 = m.G1
	jH = 0
	if base.B2i32(q9 == jH)|base.B2i32(jC == jH) != 0 {
		goto eU
	}
	jI = a8
eV:
	a9 = jI
eW:
	rc = m.G1
	if rc == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	rn = m.G1
	if rn == 1 {
		f = Y
		g = eE
		h = eF
		i = d
		j = eG
		k = eH
		l = ae
		n = af
		o = ag
		p = al
		q = eI
		r = ah
		s = ad
		t = ai
		u = am
		v = gx
		w = an
		x = aj
		y = ar
		z = ao
		A = as
		B = at
		C = au
		D = av
		E = 31
		goto a
	}
	jK = jJ
	goto cx
eM:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 24
	qS = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(qS)))
	qT = *(*int32)(unsafe.Add(a, uint32(bM)))
	qU = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	qW = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	qX = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	qY = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eJ = qT
	gz = qY
	gA = qU
	gB = qV
	gC = qW
	jB = qX
	goto eN
eY:
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = 0
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 4
	rj = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = gC
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = a8
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 24
	jJ = 0
	goto w
eO:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 4
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	jC = q5
	goto eP
eQ:
	jD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	a8 = jD
	jE = base.B2i32(jD == 0)
	goto eR
eS:
	if jE != 0 {
		goto x
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	gD = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	jF = q8 - gD
	jG = a8 + gD
	eK = (-12 - jG) & 3
	if uint32(jF) < uint32(eK) {
		goto x
	}
	if !(uint32(jF-eK) < 24) {
		*(*int32)(unsafe.Add(a, uint32(a8+8))) = eK + gD + 24
		a9 = eK + (jG + 12)
		goto eW
	}
x:
	goto eT
eU:
	m.StepsLeft = b - 1
	ra = Fn11646(m, eJ, 24, 4)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		goto eY
	}
	jI = ra
	goto eV
eX:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = gz
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(gA)
	rd = 91
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(rd)
	tj = *(*int64)(unsafe.Add(a, uint32(gC)))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = tk
	jJ = a9
	goto w
cy:
	eM = eL
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn12187(m, aR, eM, aI)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == 1 {
		f = aR
		g = eM
		h = aI
		i = aS
		j = ba
		k = bc
		l = aT
		n = bd
		o = be
		p = bf
		q = bg
		r = bh
		s = bi
		t = bj
		u = bk
		v = bl
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = bt
		E = 32
		goto a
	}
	goto cB
cC:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	rs = base.B2i32(jL != 51)
	if jL != 51 {
		e = aR
		fz = rs
		fA = aI
		c = aS
		aV = ba
		V = bb
		ay = bc
		I = aT
		F = bd
		G = be
		H = bf
		ab = bg
		J = bh
		O = bi
		L = bj
		K = bk
		W = bl
		N = bm
		P = bn
		ac = bo
		Q = bp
		R = bq
		S = br
		T = bs
		U = bt
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	if gE != 0 {
		e = aR
		fz = gE
		fA = aI
		c = aS
		aV = ba
		V = bb
		ay = bc
		I = aT
		F = bd
		G = be
		H = bf
		ab = bg
		J = bh
		O = bi
		L = bj
		K = bk
		W = bl
		N = bm
		P = bn
		ac = bo
		Q = bp
		R = bq
		S = br
		T = bs
		U = bt
		goto e
	}
	jM = gE
	goto cD
cE:
	ru = *(*int32)(unsafe.Add(a, uint32(aT)))
	jN = ru
	goto cF
cG:
	c1 = gF
	goto cH
cI:
	jO = rv
	goto cJ
cK:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(cH == 33) != 0 {
		goto eZ
	}
e0:
	rz = m.G1
	if rz != 0 {
		goto e1
	}
	jP = bu + 196
	rA = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = jP
	jR = rA
e2:
	jS = jQ
	c2 = jR
	goto cL
eZ:
	m.StepsLeft = b - 1
	Fn12017(m, bu)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		f = bu
		g = c1
		h = bO
		i = cF
		j = cG
		k = cI
		l = cJ
		n = cK
		o = cL
		p = cM
		q = cN
		r = cO
		s = cP
		t = cQ
		u = cR
		v = cS
		w = cT
		x = cU
		y = cV
		z = cW
		A = cX
		B = cY
		C = cZ
		D = c0
		E = 33
		goto a
	}
	goto e0
e1:
	jQ = c1
	jR = bO
	goto e2
cM:
	jT = base.B2i32(c2 != 37)
	if c2 != 37 {
		aB = bu
		jV = jT
		eN = c2
		aU = cF
		jW = cG
		eO = cH
		jX = cI
		jY = cJ
		dr = cK
		ds = cL
		eP = cM
		eQ = cN
		eR = cO
		eS = cP
		eT = cQ
		eU = cR
		eV = cS
		eW = cT
		eX = cU
		eY = cV
		eZ = cW
		e0 = cX
		e1 = cY
		e2 = cZ
		e3 = c0
		goto cR
	}
	jU = jT
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn12017(m, bP)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		f = bP
		g = c3
		h = c4
		i = c5
		j = c6
		k = c8
		l = c9
		n = da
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
		z = dm
		A = dn
		B = do
		C = dp
		D = dq
		E = 34
		goto a
	}
	goto cP
cS:
	rG = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	rH = *(*int32)(unsafe.Add(a, uint32(aB+204)))
	rI = *(*int32)(unsafe.Add(a, uint32(aB+200)))
	dt = rI
	du = rG
	dv = aU + 120
	dw = rH
	goto cT
cU:
	jZ = 0
	rK = m.G1
	if rK == 2 {
		goto e3
	}
	e4 = dv
	e5 = eN
e4:
	rR = m.G1
	if rR == 2 {
		goto e5
	}
	j1 = jZ
e6:
	rY = m.G1
	rZ = m.G1
	if rZ != 0 {
		goto e7
	}
	j2 = base.B2i32(4294967125 < uint32(e5-171))
e8:
	if j2 != 0 {
		goto e9
	}
	j3 = 1
fa:
	if j3 != 0 {
		goto fb
	}
fc:
	r3 = m.G1
	if r3 == 0 {
		goto fd
	}
y:
	se = m.G1
	if se == 1 {
		f = aB
		g = dt
		h = eN
		i = aU
		j = du
		k = dv
		l = dw
		n = dr
		o = ds
		p = eP
		q = eQ
		r = eR
		s = eS
		t = eT
		u = eU
		v = eV
		w = eW
		x = eX
		y = eY
		z = eZ
		A = e0
		B = e1
		C = e2
		D = e3
		E = 35
		goto a
	}
	goto cV
e3:
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN - 8
	rO = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(rO)))
	rP = *(*int32)(unsafe.Add(a, uint32(j0)))
	rQ = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	e4 = rP
	e5 = rQ
	goto e4
fe:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = e4
	*(*int32)(unsafe.Add(a, uint32(j7)+4)) = e5
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 8
	goto y
e5:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	j1 = rX
	goto e6
e7:
	j2 = jZ
	goto e8
e9:
	j3 = rY
	goto fa
fb:
	r0 = m.G1
	j4 = 0
	if base.B2i32(r0 == j4)|base.B2i32(j1 == j4) != 0 {
		goto ff
	}
fg:
	r2 = m.G1
	if r2 == 0 {
		goto fh
	}
	goto fc
ff:
	m.StepsLeft = b - 1
	Fn12616(m, 25374025, 25299270, 723, 25249757)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == 1 {
		goto fe
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	j5 = e5 << 1
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(j5)+uint32(_consts[55]))))
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(j5)+uint32(_consts[56]))))
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = r4 - j6
	*(*int32)(unsafe.Add(a, uint32(e4))) = j6 + 27900512
	goto y
cW:
	tl = *(*int64)(unsafe.Add(a, uint32(aU)+120))
	*(*int64)(unsafe.Add(a, uint32(aU))) = tl
	e6 = dw - dt
	e7 = dt - du
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn11718(m, ds, dr, e7, e6, 29, aU)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		f = aB
		g = e6
		h = e7
		i = aU
		j = du
		k = dv
		l = dw
		n = dr
		o = ds
		p = eP
		q = eQ
		r = eR
		s = eS
		t = eT
		u = eU
		v = eV
		w = eW
		x = eX
		y = eY
		z = eZ
		A = e0
		B = e1
		C = e2
		D = e3
		E = 36
		goto a
	}
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(aB+184))) = 0
	j8 = 192
	sj = *(*int32)(unsafe.Add(a, uint32(aB+196)))
	if sj == 1 {
		goto fi
	}
	j9 = j8
fj:
	gG = *(*int32)(unsafe.Add(a, uint32(j9+aB)))
	*(*int32)(unsafe.Add(a, uint32(aB+j8))) = gG
	ka = aB + 188
	*(*int32)(unsafe.Add(a, uint32(ka))) = gG
	kb = ka
	kc = gG
	goto c1
fi:
	j9 = 204
	goto fj
c2:
	fa = bQ + 88
	fb = bQ + 72
	goto c3
c4:
	m.StepsLeft = b - 1
	sm = Fn12188(m, e8, fa, fb, e9)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		f = e8
		g = fa
		h = fb
		i = bQ
		j = gH
		k = gJ
		l = gK
		n = gL
		o = gM
		p = gN
		q = gO
		r = gP
		s = e9
		t = gQ
		u = gR
		v = gS
		w = gT
		x = gU
		y = gV
		z = gW
		A = gX
		B = gY
		C = gZ
		D = g0
		E = 37
		goto a
	}
	g1 = sm
	goto c5
c6:
	m.G0 = bQ + 176
	m.StepsLeft = b
	return g1
c8:
	kE = 0
	sq = m.G1
	if sq == 2 {
		goto fk
	}
	kF = kE
fl:
	sx = m.G1
	if sx == 2 {
		goto fm
	}
	kG = kE
fn:
	sE = m.G1
	if sE == 0 {
		goto fo
	}
	g2 = kF
fp:
	sG = m.G1
	kH = 0
	if base.B2i32(sG == kH)|base.B2i32(kG == kH) != 0 {
		goto fq
	}
fr:
	sJ = m.G1
	if sJ == 0 {
		goto fs
	}
ft:
	sU = m.G1
	if sU == 1 {
		f = kf
		g = kg
		h = kh
		i = ki
		j = kj
		k = kl
		l = km
		n = kn
		o = ko
		p = kp
		q = kq
		r = kr
		s = ks
		t = kt
		u = ku
		v = kv
		w = kw
		x = kx
		y = ky
		z = kz
		A = kA
		B = kB
		C = kC
		D = kD
		E = 38
		goto a
	}
	goto c9
fk:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	kF = sw
	goto fl
fu:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = 0
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	kJ = 4
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + kJ
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = g2
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + kJ
	goto ft
fm:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 4
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	kG = sD
	goto fn
fo:
	sF = *(*int32)(unsafe.Add(a, _consts[23]))
	g2 = sF
	goto fp
fq:
	kI = 1
	m.StepsLeft = b - 1
	sH = Fn12712(m, 25394043, 33, kI, g2)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == kI {
		goto fu
	}
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
da:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12134(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, fb, fc, fd, fe, ff, e, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, c, ah, dN, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, fK, fL, fM, fN, fO, fP, fQ, s, fR, fS, dO, b, fT int32
	var dP, fU, fV, dQ, fW, dR, dS, dT, j, t, h, k, l, i, n, o int32
	var p, q, r, u, v, w, x, y, z, A, B, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, fX, dU, aS, ai, aT, an, aj, ak, al, am, fY, dV, aq int32
	var aU, fZ, dW, f0, dX, f1, bu, aN, f2, dY, f3, f4, dZ, d0, cY, f5 int32
	var f6, f7, cZ, f8, d1, bv, f9, d2, ga, bw, gb, bx, gc, d3, gd, ge int32
	var aO, gf, gg, d4, gh, d5, d6, aV, a7, gi, gj, gk, gl, gm, gn, d7 int32
	var a8, a9, gp, by, gq, bz, gr, gs, bA, gt, bB, gu, gv, gw, d8, ba int32
	var bC, bD, gx, c0, d9, gy, ea, eb, ec, gz, c1, c2, ed, ee, ef, eg int32
	var eh, c3, gA, ei, gB, ej, ek, gC, el, gD, aW, bE, aX, aY, aZ, a0 int32
	var a1, a2, gE, c4, gF, gG, gH, gI, gJ, aA, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, bF, c5, c6, c7, c8, c9, da, db, em, gT, gU, gV, gW int32
	var gX, gY, gZ, en, g0, eo, aP, ep, g1, g2, dc, eq, er, bG, g3, es int32
	var g4, g5, et, ar, g6, g7, g8, g9, ha, hb, hc, hd, aB, he, hf, hg int32
	var eu, hh, bH, hi, hj, hk, hl, bI, ao, bb, bc, bd, be, bf, bg, hm int32
	var bJ, hn, ho, ev, ew, hp, ex, hq, ey, ez, eA, bK, bL, bh, a3, aJ int32
	var aK, aL, aM, hr, dd, hs, ht, hu, hv, hw, aC, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, bM, de, df, dg, dh, di, dj, dk, eB, hG, hH, hI int32
	var hJ, hK, hL, hM, eC, hN, eD, aQ, eE, hO, hP, dl, eF, eG, bN, hQ int32
	var eH, hR, hS, eI, as, hT, hU, hV, hW, hX, hY, hZ, h0, aD, h1, h2 int32
	var h3, eJ, h4, aE, h5, h6, bO, h7, bi, h8, eK, h9, ia, ib, bP, ic int32
	var eL, id, eM, ie, bj, ig, bk, bQ, eN, dm, eO, bR, dn, do, ih, ii int32
	var bS, bT, bl, a4, aF, aG, aH, aI, ij, ik, il, at, im, in, bU, io int32
	var bm, ip, eP, iq, ir, is, bV, it, eQ, iu, eR, iv, bn, iw, bo, bW int32
	var eS, dp, eT, bp, bX, bY, ix, iy, iz, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, iA, iB, iC, bq, ap, au, av, aw, ax, ay, az, iD, iE, b7, iF int32
	var b8, iG, eU, iH, iI, a5, iJ, iK, dq, iL, iM, eV, br, b9, iN, iO int32
	var iP, eW, ca, cb, iQ, iR, cc, iS, iT, dr, bs, aR, iU, iV, eX, cd int32
	var a6, iW, iX, ds, iY, iZ, ce, bt, dt, i0, i1, i2, eY, du, cf, cg int32
	var ch, i3, i4, i5, eZ, dv, e0, i6, e1, i7, ci, cj, i8, i9, ja, e2 int32
	var e3, dw, dx, ck, jb, cl, cm, cn, jc, jd, je, dy, jf, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, jg, e4, jh, ji, jj, jk, jl int32
	var jm, jn, e5, jo, jp, jq, jr, js, jt, ju, e6, jv, jw, dL, jx, e7 int32
	var e8, jy, jz, jA, jB, jC, jD, jE, jF, e9, jG, jH, jI, jJ, jK, jL int32
	var jM, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, jN int32
	var jO, jP, jQ, jR, jS, f, jT, jU, jV int32
	var jW, dM, fa, co, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, kf int64
	_ = jy
	g = 0
	fb = m.G1
	if fb == 2 {
		goto q
	}
	c = l0
	ah = l1
	dN = g
	cp = g
	cq = g
	cr = g
	cs = g
	ct = g
	cu = g
	cv = g
	cw = g
	cx = g
	cy = g
	cz = g
	cA = g
	cB = g
	cC = g
	cD = g
	cE = g
	cF = g
	cG = g
	cH = g
	cI = g
	cJ = g
	cK = g
	cL = g
	cM = g
	cN = g
	cO = g
	cP = g
r:
	fK = m.G1
	if fK == 2 {
		goto s
	}
	s = g
t:
	fR = m.G1
	if fR == 0 {
		goto u
	}
	b = dN
v:
	fT = m.G1
	dP = 0
	if base.B2i32(fT == dP)|base.B2i32(s == dP) != 0 {
		goto w
	}
x:
	fV = m.G1
	if fV == 0 {
		goto y
	}
	dT = cp
	j = cs
	t = cu
	h = cv
	k = cw
	l = cx
	i = cy
	n = cD
	o = cE
	p = cF
	q = cG
	r = cH
	u = cI
	v = cJ
	w = cK
	x = cL
	y = cM
	z = cN
	A = cO
	B = cP
z:
	cQ = dT
	cR = cq
	cS = cr
	cT = ct
	cU = cz
	cV = cA
	cW = cB
	cX = cC
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fX = m.G1
	if fX != 0 {
		goto A
	}
	dU = 0
B:
	aS = cQ
	ai = dU
	aT = cS
	an = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fY = m.G1
	if fY == 0 {
		goto C
	}
	aq = aS
	aU = aT
D:
	fZ = m.G1
	if fZ == 0 {
		goto E
	}
	bu = aq
	aN = aU
F:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	f4 = m.G1
	if f4 == 0 {
		goto I
	}
	cY = bu
J:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(s == 2) != 0 {
		goto K
	}
	cZ = cY
L:
	f8 = m.G1
	if f8 == 0 {
		aS = cZ
		aT = aN
		goto b
	}
	d1 = cZ
	bv = aN
M:
	f9 = m.G1
	if f9 == 0 {
		goto N
	}
	bw = d1
O:
	gb = m.G1
	if gb == 0 {
		goto P
	}
	bx = bw
Q:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(s == 3) != 0 {
		goto R
	}
	aO = bx
S:
	gf = m.G1
	if gf == 0 {
		goto T
	}
	aV = bv
	a7 = an
U:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(s == 4) != 0 {
		goto V
	}
W:
	gk = m.G1
	if gk == 0 {
		goto X
	}
Y:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(s == 5) != 0 {
		goto Z
	}
aa:
	gn = m.G1
	if gn == 0 {
		aS = aO
		aT = aV
		an = a7
		goto b
	}
	d7 = aO
	a8 = aV
	a9 = a7
ab:
	gp = m.G1
	if gp != 0 {
		goto ac
	}
	by = base.B2i32(ai == 0)
ad:
	gq = m.G1
	if gq == 0 {
		goto ae
	}
	bz = by
af:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(s == 6) != 0 {
		goto ag
	}
ah:
	bA = bz
ai:
	gt = m.G1
	if gt != 0 {
		goto aj
	}
	bB = 0
ak:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(s == 7) != 0 {
		goto al
	}
am:
	gw = m.G1
	if gw == 0 {
		aS = bA
		ai = bB
		aT = a8
		an = a9
		goto b
	}
	d8 = bA
	ba = bB
	bC = a8
	bD = a9
an:
	gx = m.G1
	if gx == 0 {
		goto ao
	}
	aW = d8
	bE = ba
	aX = bC
	aY = bD
	aZ = aj
	a0 = ak
	a1 = al
	a2 = am
ap:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(s == 8) != 0 {
		goto aq
	}
	bH = bE
ar:
	hi = m.G1
	if hi == 0 {
		goto as
	}
at:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(s == 9) != 0 {
		goto au
	}
av:
	hl = m.G1
	if hl == 0 {
		aS = aW
		ai = bH
		aT = aX
		an = aY
		aj = aZ
		ak = a0
		al = a1
		am = a2
		goto b
	}
	bI = aW
	ao = bH
	bb = aX
	bc = aY
	bd = aZ
	be = a0
	bf = a1
	bg = a2
c:
	hm = m.G1
	if hm != 0 {
		goto aw
	}
	bJ = base.B2i32(ao == 0)
ax:
	hn = m.G1
	if hn == 0 {
		goto ay
	}
	bK = bJ
	bL = ao
	bh = bb
	a3 = bc
	aJ = bd
	aK = be
	aL = bf
	aM = bg
az:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(s == 10) != 0 {
		goto aA
	}
	aE = bK
aB:
	h5 = m.G1
	if h5 == 0 {
		goto aC
	}
	bO = bL
aD:
	h7 = m.G1
	if h7 == 0 {
		goto aE
	}
	bi = bO
aF:
	h8 = m.G1
	if bi != 0 {
		goto aG
	}
	eK = 1
aH:
	if eK != 0 {
		goto aI
	}
	eM = bi
aJ:
	ie = m.G1
	if ie == 0 {
		goto aK
	}
aL:
	bj = eM
d:
	ig = m.G1
	if ig == 0 {
		goto aM
	}
	bR = bj
	dn = bh
	do = a3
aN:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(s == 12) != 0 {
		goto aO
	}
aP:
	bS = aE
	bT = bR
	bl = dn
	a4 = do
	aF = aJ
	aG = aK
	aH = aL
	aI = aM
g:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(s == 13) != 0 {
		goto aQ
	}
	at = bS
aR:
	im = m.G1
	if im == 0 {
		goto aS
	}
	bU = bT
aT:
	io = m.G1
	if io == 0 {
		goto aU
	}
	bm = bU
aV:
	ip = m.G1
	if bm != 0 {
		goto aW
	}
	eP = 1
aX:
	if eP != 0 {
		goto aY
	}
	eR = bm
aZ:
	iv = m.G1
	if iv == 0 {
		goto a0
	}
a1:
	bn = eR
e:
	iw = m.G1
	if iw == 0 {
		goto a2
	}
	bp = bn
	bX = bl
	bY = a4
a3:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(s == 15) != 0 {
		goto a4
	}
a5:
	iz = m.G1
	if iz == 0 {
		cQ = at
		cR = bp
		cS = bX
		cT = bY
		cU = aF
		cV = aG
		cW = aH
		cX = aI
		goto f
	}
	bZ = at
	b0 = bp
	b1 = bX
	b2 = bY
	b3 = aF
	b4 = aG
	b5 = aH
	b6 = aI
a6:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(s == 16) != 0 {
		goto a7
	}
a8:
	iC = m.G1
	if iC == 0 {
		aS = bZ
		ai = b0
		aT = b1
		an = b2
		aj = b3
		ak = b4
		al = b5
		am = b6
		goto b
	}
	bq = bZ
	ap = b0
	au = b1
	av = b2
	aw = b3
	ax = b4
	ay = b5
	az = b6
h:
	iD = m.G1
	if iD == 0 {
		goto a9
	}
	b7 = ah
ba:
	iF = m.G1
	if iF == 0 {
		goto bb
	}
	b8 = b7
bc:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(s == 17) != 0 {
		goto bd
	}
	a5 = bq
be:
	iJ = m.G1
	if iJ == 0 {
		goto bf
	}
	br = b8
	b9 = t
bg:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(s == 18) != 0 {
		goto bh
	}
bi:
	iP = m.G1
	if iP == 0 {
		dr = br
		bs = a5
		aR = b9
		goto i
	}
	eW = br
	ca = a5
	cb = b9
bj:
	iQ = m.G1
	if iQ == 0 {
		goto bk
	}
	cc = eW
bl:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(s == 19) != 0 {
		goto bm
	}
bn:
	dr = cc
	bs = ca
	aR = cb
i:
	iU = m.G1
	if iU == 0 {
		goto bo
	}
	cd = dr
	a6 = j
bp:
	iW = m.G1
	if iW == 0 {
		goto bq
	}
	ce = cd
	bt = bs
	dt = a6
br:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(s == 20) != 0 {
		goto bs
	}
bt:
	i2 = m.G1
	if i2 == 0 {
		goto bu
	}
	cf = ce
	cg = bt
	ch = dt
bv:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(s == 21) != 0 {
		goto bw
	}
bx:
	i5 = m.G1
	if i5 == 0 {
		dw = cf
		dx = cg
		ck = ch
		goto j
	}
	eZ = cf
	dv = cg
	e0 = ch
by:
	i6 = m.G1
	if i6 == 0 {
		goto bz
	}
	ci = eZ
	cj = e0
bA:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(s == 22) != 0 {
		goto bB
	}
bC:
	ja = m.G1
	if ja == 0 {
		goto bD
	}
	e3 = ci
bE:
	dw = e3
	dx = dv
	ck = cj
j:
	jb = m.G1
	if jb == 0 {
		goto bF
	}
	cl = dw
	cm = dx
	cn = ap
bG:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(s == 23) != 0 {
		goto bH
	}
	dy = c
bI:
	jf = m.G1
	if jf == 0 {
		goto bJ
	}
	dz = dy
	dA = cl
	dB = cm
	dC = cn
	dD = au
	dE = ck
	dF = av
	dG = aR
	dH = aw
	dI = ax
	dJ = ay
	dK = az
k:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(s == 24) != 0 {
		goto bK
	}
bL:
	jM = m.G1
	if jM == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 120
	ff = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+80))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+100))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+108))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+112))
	fI = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = fg
	ah = fJ
	dN = fh
	cp = fi
	cq = fj
	cr = fk
	cs = fl
	ct = fm
	cu = fn
	cv = fo
	cw = fp
	cx = fq
	cy = fr
	cz = fs
	cA = ft
	cB = fu
	cC = fv
	cD = fw
	cE = fx
	cF = fy
	cG = fz
	cH = fA
	cI = fB
	cJ = fC
	cK = fD
	cL = fE
	cM = fF
	cN = fG
	cO = fH
	cP = fI
	goto r
a:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ag
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = af
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 120
	m.StepsLeft = d
	return 0
s:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	s = fQ
	goto t
u:
	fS = m.G0
	dO = fS - 176
	m.G0 = dO
	b = dO
	goto v
w:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		C = c
		D = ah
		E = cp
		F = cq
		G = cr
		H = cs
		I = ct
		J = cu
		K = cv
		L = cw
		N = cx
		O = cy
		P = cz
		Q = cA
		R = cB
		S = cC
		T = cD
		U = cE
		V = cF
		W = cG
		X = cH
		Y = cI
		Z = cJ
		aa = cK
		ab = cL
		ac = cM
		ad = cN
		ae = cO
		af = cP
		ag = 0
		goto a
	}
	goto x
y:
	dQ = c + 192
	fW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fW
	dR = c + 184
	jW = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dS = ah + 1
	dT = dS
	j = c + 196
	t = dR
	h = c + 28
	k = c + 276
	l = c + 4
	i = c + 416
	n = c + 156
	o = b + 112
	p = c + 486
	q = c + 172
	r = c + 456
	u = dQ
	v = dS & 65535
	w = c + 477
	x = c + 188
	y = c + 200
	z = c + 204
	A = c + 420
	B = c + 336
	goto z
A:
	dU = cR
	goto B
C:
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = dV
	aU = dV - 154
	goto D
E:
	switch aU {
	case 0:
		d8 = aq
		ba = ai
		bC = aU
		bD = an
		goto an
	case 1:
		bq = aq
		ap = ai
		au = aU
		av = an
		aw = aj
		ax = ak
		ay = al
		az = am
		goto h
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto bN
	case 13:
		d1 = aq
		bv = aU
		goto M
	default:
	}
	dW = base.B2i32(uint32(aq-52) < 2)
	if uint32(aq-52) < 2 {
		bI = aq
		ao = ai
		bb = dW
		bc = an
		bd = aj
		be = ak
		bf = al
		bg = am
		goto c
	}
	f0 = base.B2i32(aq == 1)
	if aq == 1 {
		bq = f0
		ap = ai
		au = dW
		av = an
		aw = aj
		ax = ak
		ay = al
		az = am
		goto h
	}
bN:
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = dX
	aN = dX - f1
	goto F
G:
	m.StepsLeft = d - 1
	Fn11712(m, l, k, aN, 0, 180)
	a = m.M
	d = m.StepsLeft
	dY = 1
	f3 = m.G1
	if f3 == dY {
		C = c
		D = ah
		E = bu
		F = ai
		G = aN
		H = j
		I = an
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = dY
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	d0 = base.B2i32(dZ != 68)
	if dZ != 68 {
		bZ = d0
		b0 = ai
		b1 = aN
		b2 = an
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		goto a6
	}
	cY = d0
	goto J
K:
	m.StepsLeft = d - 1
	f6 = Fn12059(m, c, ah, 0)
	a = m.M
	d = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		C = c
		D = ah
		E = cY
		F = ai
		G = aN
		H = j
		I = an
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 2
		goto a
	}
	cZ = f6
	goto L
N:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	ga = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = base.B2i32(ga == d2)
	goto O
P:
	if bw != 0 {
		d7 = bw
		a8 = bv
		a9 = an
		goto ab
	}
	bx = b + 104
	goto Q
R:
	d3 = 0
	m.StepsLeft = d - 1
	gd = Fn12194(m, c, d3, t, bx, d3)
	a = m.M
	d = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		C = c
		D = ah
		E = bx
		F = ai
		G = bv
		H = j
		I = an
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 3
		goto a
	}
	aO = gd
	goto S
T:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if gg == 1 {
		goto bO
	}
	d6 = an
bP:
	aV = b + 120
	a7 = d6
	goto U
bO:
	d4 = aO + 2
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	d5 = gh & 65533
	*(*uint16)(unsafe.Add(a, uint32(d4))) = uint16(d5)
	d6 = d5
	goto bP
V:
	m.StepsLeft = d - 1
	Fn12187(m, c, aV, aO)
	a = m.M
	d = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		C = c
		D = ah
		E = aO
		F = ai
		G = aV
		H = j
		I = a7
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 4
		goto a
	}
	goto W
X:
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	goto Y
Z:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		C = c
		D = ah
		E = aO
		F = ai
		G = aV
		H = j
		I = a7
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 5
		goto a
	}
	goto aa
ac:
	by = d7
	goto ad
ae:
	if by != 0 {
		bA = by
		goto ai
	}
	bz = b + 120
	goto af
ag:
	m.StepsLeft = d - 1
	Fn12209(m, c, bz, ai)
	a = m.M
	d = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		C = c
		D = ah
		E = bz
		F = ai
		G = a8
		H = j
		I = a9
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 6
		goto a
	}
	goto ah
aj:
	bB = ai
	goto ak
al:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		C = c
		D = ah
		E = bA
		F = bB
		G = a8
		H = j
		I = a9
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aj
		Q = ak
		R = al
		S = am
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 7
		goto a
	}
	goto am
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c0 != 0 {
		bI = c0
		ao = ba
		bb = bC
		bc = bD
		bd = aj
		be = ak
		bf = al
		bg = am
		goto c
	}
	if ba != 0 {
		bI = c0
		ao = ba
		bb = bC
		bc = bD
		bd = aj
		be = ak
		bf = al
		bg = am
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if d9 != 0 {
		goto bQ
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ec == eb {
		goto bR
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)))
	c1 = gz
	c2 = ec - 1
bS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ed = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	ee = 0
	if ed < ee {
		goto bT
	}
	ef = 1
	if c2 != 0 {
		c1 = c1 + ef
		c2 = c2 - ef
		goto bS
	}
bT:
	eg = base.B2i32(ee <= ed)
bU:
	if eg != 0 {
		goto bV
	}
	eh = eb
bW:
	c3 = eh
l:
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	ei = gA + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	gB = *(*int32)(unsafe.Add(a, uint32(z)))
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	ek = gB - ej
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ek
	gC = *(*int32)(unsafe.Add(a, uint32(q)))
	el = ej - gC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	jX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	jY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	jZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jZ
	aW = c3 | 2
	bE = ei
	aX = gD
	aY = b + 40
	aZ = b + 32
	a0 = b + 24
	a1 = b + 16
	a2 = b + 8
	goto ap
bQ:
	if d9 == 27891584 {
		c3 = 4
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(B)))
	if gy == 27891596 {
		goto bX
	}
	ea = 0
bY:
	c3 = ea
	goto l
bX:
	ea = 8
	goto bY
bR:
	eg = 1
	goto bU
bV:
	eh = 16
	goto bW
aq:
	c4 = 0
	gF = m.G1
	if gF == 2 {
		goto bZ
	}
	bF = aX
	c5 = bE
	c6 = aW
	c7 = aY
	c8 = aZ
	c9 = a0
	da = a1
	db = a2
	em = c4
b0:
	gT = m.G1
	if gT == 2 {
		goto b1
	}
	en = c4
b2:
	g0 = m.G1
	if g0 == 0 {
		goto b3
	}
	aP = em
	ep = c4
b4:
	g1 = m.G1
	if g1 == 0 {
		goto b5
	}
b6:
	g3 = m.G1
	es = 0
	if base.B2i32(g3 == es)|base.B2i32(en == es) != 0 {
		goto b7
	}
	et = aP
b8:
	ar = et
b9:
	g6 = m.G1
	if g6 == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hh = m.G1
	if hh == 1 {
		C = c
		D = ah
		E = aW
		F = bE
		G = aX
		H = j
		I = aY
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aZ
		Q = a0
		R = a1
		S = a2
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 8
		goto a
	}
	bH = eu
	goto ar
bZ:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 36
	gJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	gL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bF = gK
	c5 = gS
	c6 = gL
	c7 = gM
	c8 = gN
	c9 = gO
	da = gP
	db = gQ
	em = gR
	goto b0
cb:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bF
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = db
	*(*int32)(unsafe.Add(a, uint32(aB)+32)) = aP
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 36
	eu = 0
	goto m
b1:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	en = gZ
	goto b2
b3:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	aP = eo
	ep = base.B2i32(eo == 0)
	goto b4
b5:
	if ep != 0 {
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	eq = g2 - dc
	er = aP + dc
	bG = (-12 - er) & 3
	if uint32(eq) < uint32(bG) {
		goto n
	}
	if !(uint32(eq-bG) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aP+8))) = bG + dc + 48
		ar = bG + (er + 12)
		goto b9
	}
n:
	goto b6
b7:
	m.StepsLeft = d - 1
	g4 = Fn11646(m, bF, 48, 4)
	a = m.M
	d = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto cb
	}
	et = g4
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = c5
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(c6)
	g7 = 144
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(g7)
	j0 = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = j4
	eu = ar
	goto m
as:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 27899768
	goto at
au:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		C = c
		D = ah
		E = aW
		F = bH
		G = aX
		H = j
		I = aY
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aZ
		Q = a0
		R = a1
		S = a2
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 9
		goto a
	}
	goto av
aw:
	bJ = bI
	goto ax
ay:
	if bJ != 0 {
		bS = bJ
		bT = ao
		bl = bb
		a4 = bc
		aF = bd
		aG = be
		aH = bf
		aI = bg
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)))
	ev = 1
	ew = ho + ev
	*(*int32)(unsafe.Add(a, uint32(h))) = ew
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ao+2))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	j5 = *(*int64)(unsafe.Add(a, uint32(ao+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(ao+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(ao+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j7
	ey = 32
	j8 = *(*int64)(unsafe.Add(a, uint32(ao+ey)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(ao+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j9
	if ex == ev {
		goto cc
	}
	ez = 0
cd:
	if ex == 255 {
		goto ce
	}
	eA = ez
cf:
	bK = hp&12 | eA
	bL = b + 80
	bh = ew
	a3 = b + 72
	aJ = hq
	aK = b - -64
	aL = b + 56
	aM = b + 48
	goto az
cc:
	ez = 18
	goto cd
ce:
	eA = ey
	goto cf
aA:
	dd = 0
	hs = m.G1
	if hs == 2 {
		goto cg
	}
	bM = aJ
	de = bh
	df = bK
	dg = bL
	dh = a3
	di = aK
	dj = aL
	dk = aM
	eB = dd
ch:
	hG = m.G1
	if hG == 2 {
		goto ci
	}
	eC = dd
cj:
	hN = m.G1
	if hN == 0 {
		goto ck
	}
	aQ = eB
	eE = dd
cl:
	hO = m.G1
	if hO == 0 {
		goto cm
	}
cn:
	hQ = m.G1
	eH = 0
	if base.B2i32(hQ == eH)|base.B2i32(eC == eH) != 0 {
		goto co
	}
	eI = aQ
cp:
	as = eI
cq:
	hT = m.G1
	if hT == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h4 = m.G1
	if h4 == 1 {
		C = c
		D = ah
		E = bK
		F = bL
		G = bh
		H = j
		I = a3
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aJ
		Q = aK
		R = aL
		S = aM
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 10
		goto a
	}
	aE = eJ
	goto aB
cg:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 36
	hw = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(aC)))
	hy = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	hD = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bM = hx
	de = hF
	df = hy
	dg = hz
	dh = hA
	di = hB
	dj = hC
	dk = hD
	eB = hE
	goto ch
cs:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = dj
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = dk
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = aQ
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 36
	eJ = 0
	goto o
ci:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	eC = hM
	goto cj
ck:
	eD = *(*int32)(unsafe.Add(a, uint32(bM)))
	aQ = eD
	eE = base.B2i32(eD == 0)
	goto cl
cm:
	if eE != 0 {
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	eF = hP - dl
	eG = aQ + dl
	bN = (-12 - eG) & 3
	if uint32(eF) < uint32(bN) {
		goto p
	}
	if !(uint32(eF-bN) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aQ+8))) = bN + dl + 48
		as = bN + (eG + 12)
		goto cq
	}
p:
	goto cn
co:
	m.StepsLeft = d - 1
	hR = Fn11646(m, bM, 48, 4)
	a = m.M
	d = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cs
	}
	eI = hR
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = de
	*(*uint16)(unsafe.Add(a, uint32(as)+2)) = uint16(df)
	hU = 142
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(hU)
	ka = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = ke
	eJ = as
	goto o
aC:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bO = base.B2i32(h6 != 1)
	goto aD
aE:
	if bO != 0 {
		bj = bO
		goto d
	}
	bi = base.B2i32(aE == 0)
	goto aF
aG:
	eK = h8
	goto aH
aI:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(s == 11) != 0 {
		goto ct
	}
	bP = bi
cu:
	ic = m.G1
	if ic == 0 {
		goto cv
	}
	eM = bP
	goto aJ
ct:
	m.StepsLeft = d - 1
	ia = Fn12191(m, c, aE, o)
	a = m.M
	d = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		C = c
		D = ah
		E = aE
		F = bi
		G = bh
		H = j
		I = a3
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aJ
		Q = aK
		R = aL
		S = aM
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 11
		goto a
	}
	bP = ia
	goto cu
cv:
	eL = base.B2i32(bP != 2)
	if bP != 2 {
		bj = eL
		goto d
	}
	id = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(id)
	bj = eL
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk == -1 {
		dz = c
		dA = ah
		dB = aE
		dC = bj
		dD = bk
		dE = j
		dF = a3
		dG = t
		dH = aJ
		dI = aK
		dJ = aL
		dK = aM
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eN = 0
	dm = base.B2i32(bQ&31 == eN)
	if dm != eN {
		bR = b + 104
		dn = bk
		do = dm
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ + 4
	eO = bk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	bS = eO
	bT = bQ
	bl = bk
	a4 = dm
	aF = aJ
	aG = aK
	aH = aL
	aI = aM
	goto g
aO:
	m.StepsLeft = d - 1
	Fn11754(m, n, bR, aE)
	a = m.M
	d = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		C = c
		D = ah
		E = aE
		F = bR
		G = dn
		H = j
		I = do
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aJ
		Q = aK
		R = aL
		S = aM
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 12
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = d - 1
	ik = Fn12138(m, c, v)
	a = m.M
	d = m.StepsLeft
	il = m.G1
	if il == 1 {
		C = c
		D = ah
		E = bS
		F = bT
		G = bl
		H = j
		I = a4
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aF
		Q = aG
		R = aH
		S = aI
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 13
		goto a
	}
	at = ik
	goto aR
aS:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bU = base.B2i32(in != 1)
	goto aT
aU:
	if bU != 0 {
		bn = bU
		goto e
	}
	bm = base.B2i32(at == 0)
	goto aV
aW:
	eP = ip
	goto aX
aY:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(s == 14) != 0 {
		goto cw
	}
	bV = bm
cx:
	it = m.G1
	if it == 0 {
		goto cy
	}
	eR = bV
	goto aZ
cw:
	m.StepsLeft = d - 1
	ir = Fn12191(m, c, at, o)
	a = m.M
	d = m.StepsLeft
	is = m.G1
	if is == 1 {
		C = c
		D = ah
		E = at
		F = bm
		G = bl
		H = j
		I = a4
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aF
		Q = aG
		R = aH
		S = aI
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 14
		goto a
	}
	bV = ir
	goto cx
cy:
	eQ = base.B2i32(bV != 2)
	if bV != 2 {
		bn = eQ
		goto e
	}
	iu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(iu)
	bn = eQ
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto a1
a2:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo == -1 {
		dz = c
		dA = ah
		dB = at
		dC = bn
		dD = bo
		dE = j
		dF = a4
		dG = t
		dH = aF
		dI = aG
		dJ = aH
		dK = aI
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eS = 0
	dp = base.B2i32(bW&31 == eS)
	if dp != eS {
		bp = b + 104
		bX = bo
		bY = dp
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW + 4
	eT = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eT
	cQ = eT
	cR = bW
	cS = bo
	cT = dp
	cU = aF
	cV = aG
	cW = aH
	cX = aI
	goto f
a4:
	m.StepsLeft = d - 1
	Fn11754(m, n, bp, at)
	a = m.M
	d = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		C = c
		D = ah
		E = at
		F = bp
		G = bX
		H = j
		I = bY
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aF
		Q = aG
		R = aH
		S = aI
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 15
		goto a
	}
	goto a5
a7:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		C = c
		D = ah
		E = bZ
		F = b0
		G = b1
		H = j
		I = b2
		J = t
		K = h
		L = k
		N = l
		O = i
		P = b3
		Q = b4
		R = b5
		S = b6
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 16
		goto a
	}
	goto a8
a9:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = base.B2i32(iE == 0)
	goto ba
bb:
	if b7 != 0 {
		eW = b7
		ca = bq
		cb = t
		goto bj
	}
	b8 = b + 104
	goto bc
bd:
	eU = 0
	m.StepsLeft = d - 1
	iH = Fn12194(m, c, eU, t, b8, eU)
	a = m.M
	d = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		C = c
		D = b8
		E = bq
		F = ap
		G = au
		H = j
		I = av
		J = t
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 17
		goto a
	}
	a5 = iH
	goto be
bf:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if iK == 1 {
		goto cz
	}
	eV = t
cA:
	br = b + 120
	b9 = eV
	goto bg
cz:
	dq = a5 + 2
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	iM = iL & 65533
	*(*uint16)(unsafe.Add(a, uint32(dq))) = uint16(iM)
	eV = dq
	goto cA
bh:
	m.StepsLeft = d - 1
	Fn12187(m, c, br, a5)
	a = m.M
	d = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		C = c
		D = br
		E = a5
		F = ap
		G = au
		H = j
		I = av
		J = b9
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 18
		goto a
	}
	goto bi
bk:
	iR = base.B2i32(ap == 0)
	if ap == 0 {
		dr = iR
		bs = ca
		aR = cb
		goto i
	}
	cc = b + 120
	goto bl
bm:
	m.StepsLeft = d - 1
	Fn12209(m, c, cc, ap)
	a = m.M
	d = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		C = c
		D = cc
		E = ca
		F = ap
		G = au
		H = j
		I = av
		J = cb
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 19
		goto a
	}
	goto bn
bo:
	iV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iV
	kf = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kf
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = base.B2i32(eX == 155)
	a6 = eX
	goto bp
bq:
	if cd != 0 {
		cf = cd
		cg = bs
		ch = a6
		goto bv
	}
	iX = base.B2i32(a6 != 1)
	if a6 != 1 {
		eZ = iX
		dv = bs
		e0 = a6
		goto by
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iY = *(*int32)(unsafe.Add(a, uint32(c+172)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ce = ds - iY
	bt = iZ - ds
	dt = ds
	goto br
bs:
	m.StepsLeft = d - 1
	Fn11712(m, l, k, ce, bt, 181)
	a = m.M
	d = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		C = c
		D = ce
		E = bt
		F = ap
		G = au
		H = dt
		I = av
		J = aR
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 20
		goto a
	}
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eY = c + 192
	du = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	dw = eY
	dx = bt
	ck = du
	goto j
bw:
	m.StepsLeft = d - 1
	Fn12017(m, c)
	a = m.M
	d = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		C = c
		D = cf
		E = cg
		F = ap
		G = au
		H = ch
		I = av
		J = aR
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 21
		goto a
	}
	goto bx
bz:
	e1 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	i7 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ci = e1 - i7
	cj = e1
	goto bA
bB:
	m.StepsLeft = d - 1
	Fn11712(m, l, k, ci, 0, 181)
	a = m.M
	d = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		C = c
		D = ci
		E = dv
		F = ap
		G = au
		H = cj
		I = av
		J = aR
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 22
		goto a
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	e2 = c + 188
	*(*int32)(unsafe.Add(a, uint32(e2))) = cj
	e3 = e2
	goto bE
bF:
	cl = b + 136
	cm = b + 120
	cn = b + 88
	goto bG
bH:
	m.StepsLeft = d - 1
	jd = Fn12188(m, c, cl, cm, cn)
	a = m.M
	d = m.StepsLeft
	je = m.G1
	if je == 1 {
		C = c
		D = cl
		E = cm
		F = cn
		G = au
		H = ck
		I = av
		J = aR
		K = h
		L = k
		N = l
		O = i
		P = aw
		Q = ax
		R = ay
		S = az
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 23
		goto a
	}
	dy = jd
	goto bI
bJ:
	m.G0 = b + 176
	m.StepsLeft = d
	return dy
bK:
	e4 = 0
	jh = m.G1
	if jh == 2 {
		goto cB
	}
	e5 = e4
cC:
	jo = m.G1
	if jo == 2 {
		goto cD
	}
	e6 = e4
cE:
	jv = m.G1
	if jv == 0 {
		goto cF
	}
	dL = e5
cG:
	jx = m.G1
	e7 = 0
	if base.B2i32(jx == e7)|base.B2i32(e6 == e7) != 0 {
		goto cH
	}
cI:
	jA = m.G1
	if jA == 0 {
		goto cJ
	}
cK:
	jL = m.G1
	if jL == 1 {
		C = dz
		D = dA
		E = dB
		F = dC
		G = dD
		H = dE
		I = dF
		J = dG
		K = h
		L = k
		N = l
		O = i
		P = dH
		Q = dI
		R = dJ
		S = dK
		T = n
		U = o
		V = p
		W = q
		X = r
		Y = u
		Z = v
		aa = w
		ab = x
		ac = y
		ad = z
		ae = A
		af = B
		ag = 24
		goto a
	}
	goto bL
cB:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	e5 = jn
	goto cC
cL:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = 0
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	e9 = 4
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + e9
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = dL
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + e9
	goto cK
cD:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	e6 = ju
	goto cE
cF:
	jw = *(*int32)(unsafe.Add(a, _consts[23]))
	dL = jw
	goto cG
cH:
	e8 = 1
	m.StepsLeft = d - 1
	jy = Fn12712(m, 25394043, 33, e8, dL)
	a = m.M
	d = m.StepsLeft
	jz = m.G1
	if jz == e8 {
		goto cL
	}
	goto cI
cJ:
	m.StepsLeft = d - 1
	Fn12559(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	base.Wasm_trap_unreachable()
	for {
	}
}
