package p79

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p69"
	"math"
	"unsafe"
)

func Fn199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f2, f3, f4, f5, f6, v, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, o, bK, d, dg, dh, di, dj, dk, dl, dm, bL, gi, gj, gk int32
	var gl, gm, gn, gp, e, gq, gr, dn, aM, gs, do, bM, gt, bN, gu, gv int32
	var gw, gx, bO, c, N, s, K, t, ak, gy, gz, dp, gA, aN, aO, gB int32
	var dq, gC, dr, ds, gD, gE, gF, dt, bP, gG, du, gH, gI, gJ, dv, dw int32
	var f, bQ, gK, gL, dx, al, dy, dz, gM, am, gN, gO, gP, gQ, gR, V int32
	var gS, gT, gU, gV, gW, gX, z, W, bR, dA, dB, bS, gY, gZ, g0, g1 int32
	var g2, g3, g4, bT, g5, g6, bU, g7, X, aP, g8, dC, g9, dD, ha, hb int32
	var bV, hc, an, hd, dE, he, hf, dF, dG, O, bW, bX, hg, hh, hi, dH int32
	var aQ, dI, dJ, hj, dK, hk, hl, hm, dL, dM, hn, ho, hp, hq, dN, dO int32
	var dP, dQ, hr, hs, ht, hu, hv, hw, Y, hx, hy, hz, dR, hA, hB, hC int32
	var bY, aR, hD, hE, bZ, hF, aS, ao, hG, b0, aT, b1, aU, aV, P, hH int32
	var b2, hI, hJ, hK, hL, hM, aW, hN, hO, hP, hQ, aX, b3, b4, b5, hR int32
	var hS, hT, hU, hV, hW, hX, hY, dS, dT, hZ, h0, dU, h1, h2, h3, h4 int32
	var h5, h6, h7, aY, h8, h9, ia, dV, ib, w, ic, id, dW, dX, ap, b6 int32
	var L, Q, b7, R, ie, ig, aZ, ih, dY, ii, a0, ij, ik, il, im, in int32
	var a1, io, ip, iq, ir, Z, dZ, d0, d1, is, it, iu, iv, iw, ix, iy int32
	var b8, iz, iA, d2, iB, b9, aq, iC, iD, iE, iF, iG, iH, iI, ar, ca int32
	var iJ, d3, iK, d4, iL, iM, cb, iN, cc, iO, iP, iQ, cd, iR, iS, iT int32
	var d5, d6, iU, iV, iW, iX, iY, iZ, a2, i0, i1, i2, i3, i4, a3, d7 int32
	var d8, a4, a5, i5, i6, i7, i8, i9, ja, a6, jb, jc, jd, je, d9, ea int32
	var F, ce, jf, jg, jh, ji, jj, jk, jl, cf, jm, jn, eb, jo, a7, G int32
	var jp, ec, cg, jq, jr, x, js, ch, jt, ju, ed, as, a8, jv, ee, ci int32
	var jw, ef, a9, jx, eg, at, ba, jy, eh, cj, jz, ei, ck, cl, ej, cm int32
	var jA, ek, jB, jC, el, jD, em, en, eo, ep, jE, jF, jG, jH, jI, jJ int32
	var bb, jK, jL, jM, eq, jN, cn, jO, A, S, au, co, av, jP, jQ, aw int32
	var jR, er, jS, bc, jT, jU, jV, jW, jX, bd, jY, jZ, j0, j1, aa, es int32
	var et, eu, j2, j3, j4, j5, j6, j7, j8, cp, j9, ka, ev, kb, cq, ax int32
	var kc, kd, ke, kf, kg, kh, ki, ay, cr, kj, ew, kk, ex, kl, km, cs int32
	var kn, ct, ko, kp, kq, cu, kr, ks, kt, ey, ez, ku, kv, kw, kx, ky int32
	var kz, be, kA, kB, kC, kD, kE, az, kF, cv, kG, kH, eA, bf, kI, cw int32
	var eB, kJ, kK, cx, eC, kL, kM, cy, eD, kN, kO, eE, bg, kP, cz, cA int32
	var bh, bi, cB, bj, bk, kQ, kR, eF, eG, eH, aA, aB, bl, aC, bm, kS int32
	var bn, kT, kU, kV, kW, kX, bo, kY, kZ, k0, k1, ab, eI, eJ, eK, k2 int32
	var k3, k4, k5, k6, k7, k8, cC, k9, la, eL, lb, cD, aD, lc, ld, le int32
	var lf, lg, lh, li, aE, cE, lj, eM, lk, eN, ll, lm, cF, ln, cG, lo int32
	var lp, lq, cH, lr, ls, lt, eO, eP, lu, lv, lw, lx, ly, lz, bp, lA int32
	var lB, lC, lD, lE, lF, lG, eQ, lH, eR, q, bq, r, aF, u, lI, lJ int32
	var aG, lK, eS, lL, br, lM, lN, lO, lP, lQ, bs, lR, lS, lT, lU, H int32
	var eT, eU, cI, lV, lW, lX, lY, lZ, l3, l4, cJ, l5, l6, eV, eW, bt int32
	var cK, l7, eX, cL, l8, eY, l9, ma, cM, mb, eZ, mc, md, me, mf, e0 int32
	var bu, cN, cO, mg, mh, e1, mi, cP, mj, mk, e2, e3, e4, e5, ml, mm int32
	var mn, mo, mp, mq, bv, mr, ms, mt, e6, mu, e7, aH, mv, B, mw, e8 int32
	var mx, bw, my, e9, fa, fb, cQ, mz, fc, mA, mB, fd, I, bx, mC, mD int32
	var mE, C, mF, fe, mG, mH, mI, mJ, ff, mK, mL, mM, by, mN, mO, mP int32
	var bz, mQ, aI, mR, mS, mT, mU, mV, ac, mW, mX, mY, mZ, m0, m1, D int32
	var ad, cR, fg, fh, cS, m2, m3, m4, m5, m6, m7, m8, cT, m9, na, cU int32
	var nb, ae, bA, nc, fi, nd, fj, ne, nf, cV, ng, aJ, nh, fk, ni, nj int32
	var fl, fm, T, cW, cX, nk, nl, nm, fn, bB, fo, fp, nn, fq, no, np int32
	var nq, fr, fs, nr, ns, nt, nu, ft, fu, fv, fw, nv, nw, nx, ny, nz int32
	var nA, af, nB, nC, nD, nE, fx, nF, nG, fy, nH, bC, fz, fA, nI, fB int32
	var nJ, nK, nL, fC, cY, nM, nN, nO, nP, nQ, bD, nR, nS, nT, bE, nU int32
	var aK, nV, nW, nX, nY, nZ, ag, n0, n1, n2, n3, n4, n5, E, ah, cZ int32
	var fD, fE, c0, n6, n7, n8, n9, oa, ob, oc, c1, od, oe, c2, of, ai int32
	var bF, og, fF, oh, fG, oi, oj, c3, ok, aL, ol, fH, om, on, fI, fJ int32
	var U, c4, c5, oo, op, oq, fK, bG, fL, fM, or, fN, os, ot, ou, fO int32
	var fP, ov, ow, ox, oy, fQ, fR, fS, fT, oz, oA, oB, oC, oD, oE, aj int32
	var oF, oG, oH, oI, c6, oJ, fU, oK, oL, J, c7, c8, c9, da, oM, oN int32
	var oO, oP, fV, fW, oQ, bH, oR, oS, oT, oU, oV, oW, db, oX, oY, oZ int32
	var dc, bI, bJ, o0, o1, o2, o3, o4, o5, o6, dd, o7, o8, fX, o9, fY int32
	var pa, pb, de, pc, fZ, pd, pe, f0, f1, pf, pg, ph, pi, pj, pk, df int32
	var pl, pm, pn, po, pp, g, h, i, j, k, l, n, pq, pr, ps, pt int32
	var pu, pv, y, pw, px, py int32
	_, _, _ = iR, kr, lr
	p = 0
	f2 = m.G1
	if f2 == 2 {
		goto V
	}
	o = l0
	bK = l1
	d = l2
	dg = p
	dh = p
	di = p
	dj = p
	dk = p
	dl = p
	dm = p
	bL = p
W:
	gi = m.G1
	if gi == 2 {
		goto X
	}
	e = p
Y:
	gq = m.G1
	if gq == 0 {
		goto Z
	}
	bO = dg
	c = dh
	N = di
	s = dj
	K = dk
	t = dl
	ak = dm
aa:
	gy = m.G1
	if gy == 0 {
		goto ab
	}
	aN = bO
	aO = bL
ac:
	gB = m.G1
	if aO != 0 {
		goto ad
	}
	dq = 1
ae:
	if dq != 0 {
		goto af
	}
	bP = aN
ag:
	gG = m.G1
	if gG != 0 {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gH = 44
	*(*uint8)(unsafe.Add(a, uint32(du+bP))) = uint8(gH)
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dv = du
	dw = gJ
ai:
	f = dv
	bQ = dw
aj:
	gK = m.G1
	gL = m.G1
	if gL != 0 {
		goto ak
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	al = dx
	dy = base.B2i32(dx == 0)
al:
	if dy != 0 {
		goto am
	}
	dz = 1
an:
	if dz == 0 {
		bZ = al
		goto k
	}
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(e == 1) != 0 {
		goto ao
	}
ap:
	hB = m.G1
	if hB == 0 {
		goto aq
	}
	aR = al
ar:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 2) != 0 {
		goto as
	}
at:
	bZ = aR
k:
	hF = m.G1
	if hF == 0 {
		goto au
	}
	aS = bZ
	ao = N
av:
	hG = m.G1
	if hG == 0 {
		goto aw
	}
	aU = o
	aV = aS
	P = ao
ax:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 3) != 0 {
		goto ay
	}
	w = aU
az:
	ic = m.G1
	if ic == 0 {
		goto aA
	}
	L = w
	Q = aV
	b7 = P
	R = t
l:
	ie = m.G1
	if ie == 0 {
		goto aB
	}
	aZ = b7
aC:
	ih = m.G1
	if aZ != 0 {
		goto aD
	}
	dY = 1
aE:
	if dY != 0 {
		goto aF
	}
aG:
	i4 = m.G1
	if i4 == 0 {
		goto aH
	}
	a4 = d
	a5 = aZ
aI:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 5) != 0 {
		goto aJ
	}
	cn = L
aK:
	jO = m.G1
	if jO == 0 {
		q = cn
		bq = a4
		r = Q
		aF = a5
		u = R
		goto d
	}
	A = cn
	S = a4
	au = Q
	co = a5
	av = R
m:
	jP = m.G1
	if jP == 0 {
		goto aL
	}
	aw = co
aM:
	jR = m.G1
	if aw != 0 {
		goto aN
	}
	er = 1
aO:
	if er != 0 {
		goto aP
	}
aQ:
	kE = m.G1
	if kE == 0 {
		goto aR
	}
	bh = A
	bi = S
	cB = au
	bj = aw
	bk = av
n:
	kQ = m.G1
	if kQ == 0 {
		goto aS
	}
	eH = cB
aT:
	aA = bh
	aB = bi
	bl = eH
	aC = bj
	bm = bk
aU:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 7) != 0 {
		goto aV
	}
aW:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 8) != 0 {
		goto aX
	}
	eQ = aA
aY:
	lH = m.G1
	if lH != 0 {
		goto aZ
	}
	eR = aC
a0:
	q = eQ
	bq = aB
	r = eR
	aF = aC
	u = bm
d:
	lI = m.G1
	if lI == 0 {
		goto a1
	}
	aG = bq
a2:
	lK = m.G1
	if aG != 0 {
		goto a3
	}
	eS = 1
a4:
	if eS != 0 {
		goto a5
	}
	aH = aG
a6:
	mv = m.G1
	if mv != 0 {
		goto a7
	}
	B = base.B2i32(aH == 1048576)
a8:
	mw = m.G1
	if mw == 0 {
		goto a9
	}
	cQ = aH
ba:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(e == 10) != 0 {
		goto bb
	}
	fd = q
bc:
	I = fd
	bx = cQ
e:
	mC = m.G1
	if mC == 0 {
		goto bd
	}
	C = bx
be:
	mF = m.G1
	if C != 0 {
		goto bf
	}
	fe = 1
bg:
	if fe != 0 {
		goto bh
	}
bi:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 12) != 0 {
		goto bj
	}
o:
	mL = m.G1
	if mL == 0 {
		goto bk
	}
	by = I
bl:
	mN = m.G1
	if mN == 0 {
		goto bm
	}
	bz = by
bn:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(e == 13) != 0 {
		goto bo
	}
bp:
	fx = bz
bq:
	nF = m.G1
	nG = m.G1
	if nG != 0 {
		goto br
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = fy
	fz = base.B2i32(fy != nH)
bs:
	if fz != 0 {
		goto bt
	}
	fA = 1
bu:
	if fA != 0 {
		goto bv
	}
	cY = bC
bw:
	nM = m.G1
	if nM == 0 {
		goto bx
	}
	bD = cY
by:
	nR = m.G1
	if nR == 0 {
		goto bz
	}
	bE = bD
bA:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(e == 15) != 0 {
		goto bB
	}
bC:
	c6 = bE
bD:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(e == 16) != 0 {
		goto bE
	}
bF:
	oL = m.G1
	if oL == 0 {
		goto bG
	}
	J = c6
	c7 = C
	c8 = r
	c9 = B
	da = u
p:
	oM = m.G1
	if oM == 0 {
		goto bH
	}
bI:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(e == 17) != 0 {
		goto bJ
	}
bK:
	pp = m.G1
	if pp == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 44
	f6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(v)))
	f8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(v)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(v)+32))
	gf = *(*int32)(unsafe.Add(a, uint32(v)+36))
	gg = *(*int32)(unsafe.Add(a, uint32(v)+40))
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o = f7
	bK = gh
	d = f8
	dg = f9
	dh = ga
	di = gb
	dj = gc
	dk = gd
	dl = ge
	dm = gf
	bL = gg
	goto W
a:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = n
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = l
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 44
	m.StepsLeft = b
	return 0
X:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	e = gp
	goto Y
Z:
	gr = m.G0
	dn = gr - 16
	m.G0 = dn
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == 0 {
		goto q
	}
	if o&3 != 0 {
		goto q
	}
	gs = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = gs & 31
r:
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	gv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(aM)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bO = base.B2i32(gx != 1)
	c = gw
	N = bN
	s = aM
	K = dn
	t = gu
	ak = gv
	goto aa
q:
	do = 1
	bM = base.I32_rotl(o, int32(31))
	if base.B2i32(uint32(bM) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bM)%32))&do) == 0 {
		bN = o&do | 20
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[0])))
	bN = gt
	goto r
ab:
	if bO != 0 {
		dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
		gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aN = dp
		aO = base.B2i32(dp != gA)
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(gz)
	f = bL
	bQ = ak
	goto aj
ad:
	dq = gB
	goto ae
af:
	gC = m.G1
	dr = 0
	if base.B2i32(gC == dr)|base.B2i32(e == dr) != 0 {
		goto bM
	}
bN:
	gE = m.G1
	if gE != 0 {
		goto bO
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dt = gF
bP:
	bP = dt
	goto ag
bM:
	ds = 1
	m.StepsLeft = b - 1
	Fn192(m, c, ds)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == ds {
		g = o
		h = d
		i = aN
		j = N
		k = t
		l = aO
		n = 0
		goto a
	}
	goto bN
bO:
	dt = aN
	goto bP
ah:
	dv = aO
	dw = bP
	goto ai
ak:
	al = bQ
	dy = f
	goto al
am:
	dz = gK
	goto an
ao:
	am = 0
	gN = m.G1
	if gN == 2 {
		goto bQ
	}
	z = c
	W = al
	bR = am
	dA = am
	dB = am
	bS = am
bR:
	gY = m.G1
	if gY == 2 {
		goto bS
	}
	bT = am
bT:
	g5 = m.G1
	if g5 == 0 {
		goto bU
	}
	X = dA
	aP = dB
bV:
	g8 = m.G1
	if aP != 0 {
		goto bW
	}
	dC = 1
bX:
	if dC != 0 {
		goto bY
	}
	an = W
bZ:
	hd = m.G1
	if hd == 0 {
		goto b0
	}
	O = an
	bW = bR
	bX = aP
b1:
	hg = m.G1
	hh = m.G1
	if hh != 0 {
		goto b2
	}
	if bW != 0 {
		goto s
	}
	hi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aQ = dH
	dI = base.B2i32(uint32(O) <= uint32(hi-dH))
b3:
	if dI != 0 {
		goto b4
	}
	dJ = 1
b5:
	if dJ != 0 {
		goto b6
	}
	dM = aQ
b7:
	hn = m.G1
	if hn == 0 {
		goto b8
	}
s:
	hq = m.G1
	if hq == 0 {
		goto b9
	}
t:
	dR = 1
	hA = m.G1
	if hA == dR {
		g = o
		h = d
		i = al
		j = N
		k = t
		l = f
		n = dR
		goto a
	}
	goto ap
bQ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 24
	gR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(V)))
	gT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(V)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	z = gS
	W = gX
	bR = gT
	dA = gU
	dB = gV
	bS = gW
	goto bR
u:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = dQ
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bS
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	goto t
bS:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bT = g4
	goto bT
bU:
	g6 = m.G0
	bU = g6 - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = W
	g7 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	X = bU
	aP = base.B2i32(g7 == 0)
	goto bV
bW:
	dC = g8
	goto bX
bY:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(bT == dD) != 0 {
		goto ca
	}
	bV = W
cb:
	hc = m.G1
	if hc == 0 {
		goto cc
	}
cd:
	an = bV
	goto bZ
ca:
	m.StepsLeft = b - 1
	ha = Fn7571(m, W)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		dN = W
		dO = bR
		dP = aP
		dQ = 0
		goto u
	}
	bV = ha
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bV
	goto cd
b0:
	dE = an + 16
	he = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if he&32 != 0 {
		goto ce
	}
	dF = dE
cf:
	dG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	O = dG
	bW = base.B2i32(dG == 0)
	bX = dF
	goto b1
ce:
	hf = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hf
	goto cf
b2:
	aQ = bW
	dI = bS
	goto b3
b4:
	dJ = hg
	goto b5
b6:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bT == 1) != 0 {
		goto cg
	}
ch:
	hl = m.G1
	if hl != 0 {
		goto ci
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dL = hm
cj:
	dM = dL
	goto b7
cg:
	m.StepsLeft = b - 1
	Fn192(m, z, O)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hk = m.G1
	if hk == dK {
		dN = O
		dO = aQ
		dP = bX
		dQ = dK
		goto u
	}
	goto ch
ci:
	dL = aQ
	goto cj
b8:
	if O != 0 {
		goto ck
	}
cl:
	hp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = hp + O
	goto s
ck:
	ho = *(*int32)(unsafe.Add(a, uint32(z)+16))
	base.MemoryCopy(m, ho+dM, bX, O)
	goto cl
b9:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	m.G0 = X + 16
	goto t
aq:
	hC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if bY == 0 {
		bZ = bY
		goto k
	}
	aR = bY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn201(m, c, aR, t)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = o
		h = d
		i = aR
		j = N
		k = t
		l = f
		n = 2
		goto a
	}
	goto at
au:
	aS = 0
	ao = N - 5
	goto av
aw:
	switch ao {
	case 0:
		L = o
		Q = aS
		b7 = ao
		R = t
		goto l
	default:
	case 15:
		A = o
		S = d
		au = aS
		co = ao
		av = t
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+40)))
	if aT != 1 {
		aA = o
		aB = d
		bl = b0
		aC = aT
		bm = t
		goto aU
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	if b1&-3 == 0 {
		J = o
		c7 = d
		c8 = b1
		c9 = aT
		da = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	aU = K + 8
	aV = b1
	P = aT
	goto ax
ay:
	b2 = 2
	hI = m.G1
	if hI == b2 {
		goto cm
	}
	aX = aV
	b3 = b2
	b4 = aU
	b5 = b2
cn:
	hR = m.G1
	hS = m.G1
	if hS == 2 {
		goto co
	}
	dS = 0
cp:
	if base.B2i32(hR == 0)|base.B2i32(dS == 0) != 0 {
		goto cq
	}
	dU = aX
cr:
	h1 = m.G1
	if h1 == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ib = m.G1
	if ib == 1 {
		g = aU
		h = d
		i = aV
		j = P
		k = t
		l = f
		n = 3
		goto a
	}
	w = dV
	goto az
cm:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 16
	hM = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(aW)))
	hO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = hN
	b3 = hO
	b4 = hP
	b5 = hQ
	goto cn
ct:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = dT
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b5
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dV = 0
	goto v
co:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	dS = hY
	goto cp
cq:
	dT = 0
	m.StepsLeft = b - 1
	hZ = Fn6420(m, aX, b3, b4, b5, dT)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		goto ct
	}
	dU = hZ
	goto cr
cs:
	dV = dU
	goto v
aA:
	if w == 0 {
		goto w
	}
	if w&3 != 0 {
		goto w
	}
	id = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = id & 31
cu:
	b6 = 1
	switch ap - 5 {
	case 0:
		L = w
		Q = b6
		b7 = P
		R = ap
		goto l
	default:
		bh = w
		bi = d
		cB = b6
		bj = P
		bk = ap
		goto n
	case 15:
		A = w
		S = d
		au = b6
		co = P
		av = ap
		goto m
	}
w:
	dW = base.I32_rotl(w, int32(31))
	if uint32(dW) <= 5 {
		goto cv
	}
cw:
	ap = w&1 | 20
	goto cu
cv:
	dX = int32(1) << (uint(dW) % 32) & 43
	if dX != 0 {
		bh = w
		bi = d
		cB = dX
		bj = P
		bk = t
		goto n
	}
	goto cw
aB:
	ig = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = base.B2i32(ig == 5)
	goto aC
aD:
	dY = ih
	goto aE
aF:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 4) != 0 {
		goto cx
	}
cy:
	goto aG
cx:
	a0 = 0
	ij = m.G1
	if ij == 2 {
		goto cz
	}
	Z = d
	dZ = a0
	d0 = a0
	d1 = a0
cA:
	is = m.G1
	if is == 2 {
		goto cB
	}
	b8 = a0
cC:
	iz = m.G1
	if iz == 0 {
		goto cD
	}
	b9 = dZ
	aq = d0
cE:
	iC = m.G1
	if iC == 0 {
		goto cF
	}
	ar = b9
	ca = d1
cG:
	iJ = m.G1
	if ar != 0 {
		goto cH
	}
	d3 = 1
cI:
	if d3 != 0 {
		goto cJ
	}
	cc = ar
cK:
	iO = m.G1
	if iO == 0 {
		goto cL
	}
cM:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(b8 == 1) != 0 {
		goto cN
	}
f:
	iT = m.G1
	if iT == 0 {
		goto cO
	}
x:
	i3 = m.G1
	if i3 == 1 {
		g = L
		h = d
		i = Q
		j = aZ
		k = R
		l = f
		n = 4
		goto a
	}
	goto cy
cz:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 16
	in = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(a1)))
	ip = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	Z = io
	dZ = ir
	d0 = ip
	d1 = iq
	goto cA
y:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = d6
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = ca
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	goto x
cB:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	b8 = iy
	goto cC
cD:
	iA = m.G0
	d2 = iA - 16
	m.G0 = d2
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+13)))
	b9 = iB
	aq = d2
	goto cE
cF:
	if b9 != 0 {
		goto f
	}
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+13)) = uint8(iD)
	iE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+36)))
	if iG != 0 {
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	iI = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = iI
	ca = iH
	goto cG
cH:
	d3 = iJ
	goto cI
cJ:
	iK = m.G1
	d4 = 0
	if base.B2i32(iK == d4)|base.B2i32(b8 == d4) != 0 {
		goto cP
	}
	cb = ar
cQ:
	iN = m.G1
	if iN == 0 {
		goto cR
	}
cS:
	cc = cb
	goto cK
cP:
	m.StepsLeft = b - 1
	iL = Fn7938(m, 16856998, 18)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		d5 = ar
		d6 = 0
		goto y
	}
	cb = iL
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, _consts[2])) = cb
	goto cS
cL:
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = iP
	goto cM
cN:
	cd = 1
	m.StepsLeft = b - 1
	iR = Fn8624(m, ca, cc, cd, aq)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == cd {
		d5 = cc
		d6 = cd
		goto y
	}
	goto f
cO:
	m.G0 = aq + 16
	goto x
aH:
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d8 = base.B2i32(a3 == d7)
	if a3 == d7 {
		q = L
		bq = d8
		r = Q
		aF = a3
		u = R
		goto d
	}
	a4 = d8
	a5 = a3
	goto aI
aJ:
	i6 = m.G1
	if i6 == 2 {
		goto cT
	}
	d9 = p
	ea = p
	F = L
	ce = p
cU:
	jf = m.G1
	if jf == 2 {
		goto cV
	}
	cf = p
cW:
	jm = m.G1
	if jm == 0 {
		goto cX
	}
	a7 = d9
	G = ea
cY:
	jp = m.G1
	ec = 0
	if base.B2i32(jp == ec)|base.B2i32(cf == ec) != 0 {
		goto cZ
	}
	x = a7
c0:
	js = m.G1
	if js != 0 {
		goto c1
	}
	ch = base.B2i32(x == 0)
c2:
	jt = m.G1
	if jt == 0 {
		goto c3
	}
	cl = x
	ej = F
	cm = ch
c4:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(cf == 1) != 0 {
		goto c5
	}
c6:
	jC = m.G1
	if jC == 0 {
		goto c7
	}
	el = cl
c8:
	jD = m.G1
	if jD == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jN = m.G1
	if jN == 1 {
		g = L
		h = a4
		i = Q
		j = a5
		k = R
		l = f
		n = 5
		goto a
	}
	cn = eq
	goto aK
cT:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 16
	ja = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(a6)))
	jc = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	je = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	d9 = je
	ea = jc
	F = jb
	ce = jd
	goto cU
A:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = ep
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = en
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = eo
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 16
	eq = 0
	goto z
cV:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cf = jl
	goto cW
cX:
	jn = m.G0
	eb = jn - 32
	m.G0 = eb
	jo = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = jo
	G = eb
	goto cY
cZ:
	cg = 0
	m.StepsLeft = b - 1
	jq = Fn8624(m, F, a7, cg, cg)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		em = a7
		en = F
		eo = ce
		ep = cg
		goto A
	}
	x = jq
	goto c0
c1:
	ch = ce
	goto c2
c3:
	if ch != 0 {
		goto B
	}
	if x&3 != 0 {
		goto B
	}
	ju = *(*int32)(unsafe.Add(a, uint32(x)))
	if ju&31 == 5 {
		el = x
		goto c8
	}
B:
	if F == 0 {
		goto C
	}
	if F&3 != 0 {
		goto C
	}
	as = F + 4
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a8 == 0 {
		goto da
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if jv&8220 != 0 {
		goto db
	}
	ef = a8
dc:
	a9 = ef
dd:
	jx = *(*int32)(unsafe.Add(a, _consts[5]))
	if x == 0 {
		goto D
	}
	if x&3 != 0 {
		goto D
	}
	at = x + 4
c:
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	if ba == 0 {
		goto de
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if jy&8220 != 0 {
		goto df
	}
	ei = ba
dg:
	ck = ei
dh:
	*(*int32)(unsafe.Add(a, uint32(G+16))) = ck
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 16811108
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16860609
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	cl = ck
	ej = a9
	cm = jx
	goto c4
C:
	switch F {
	case 0:
		as = 18723972
		goto b
	default:
	case 2:
		goto di
	case 6:
		goto dj
	}
	if F&1 != 0 {
		goto dk
	}
	ed = 18725468
dl:
	as = ed
	goto b
dj:
	as = 18723968
	goto b
di:
	as = 18723964
	goto b
dk:
	ed = 18723900
	goto dl
da:
	a9 = 0
	goto dd
db:
	ee = a8
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ee+20)))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if jw&8220 != 0 {
		ee = ci
		goto dm
	}
	ef = ci
	goto dc
D:
	switch x {
	case 0:
		at = 18723972
		goto c
	default:
	case 2:
		goto dn
	case 6:
		goto do
	}
	if x&1 != 0 {
		goto dp
	}
	eg = 18725468
dq:
	at = eg
	goto c
do:
	at = 18723968
	goto c
dn:
	at = 18723964
	goto c
dp:
	eg = 18723900
	goto dq
de:
	ck = 0
	goto dh
df:
	eh = ba
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(eh+20)))
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if jz&8220 != 0 {
		eh = cj
		goto dr
	}
	ei = cj
	goto dg
c5:
	m.StepsLeft = b - 1
	Fn3992(m, cm, 16975186, G)
	a = m.M
	b = m.StepsLeft
	ek = 1
	jB = m.G1
	if jB == ek {
		em = cl
		en = ej
		eo = cm
		ep = ek
		goto A
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	m.G0 = G + 32
	eq = el
	goto z
aL:
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aw = base.B2i32(jQ == 20)
	goto aM
aN:
	er = jR
	goto aO
aP:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 6) != 0 {
		goto ds
	}
dt:
	goto aQ
ds:
	bc = 0
	jT = m.G1
	if jT == 2 {
		goto du
	}
	aa = S
	es = bc
	et = bc
	eu = bc
dv:
	j2 = m.G1
	if j2 == 2 {
		goto dw
	}
	cp = bc
dx:
	j9 = m.G1
	if j9 == 0 {
		goto dy
	}
	cq = es
	ax = et
dz:
	kc = m.G1
	if kc == 0 {
		goto dA
	}
	ay = cq
	cr = eu
dB:
	kj = m.G1
	if ay != 0 {
		goto dC
	}
	ew = 1
dD:
	if ew != 0 {
		goto dE
	}
	ct = ay
dF:
	ko = m.G1
	if ko == 0 {
		goto dG
	}
dH:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(cp == 1) != 0 {
		goto dI
	}
g:
	kt = m.G1
	if kt == 0 {
		goto dJ
	}
E:
	kD = m.G1
	if kD == 1 {
		g = A
		h = S
		i = au
		j = aw
		k = av
		l = f
		n = 6
		goto a
	}
	goto dt
du:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 16
	jX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(bd)))
	jZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aa = jY
	es = j1
	et = jZ
	eu = j0
	goto dv
F:
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = ez
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 4
	kz = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aa
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cr
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 16
	goto E
dw:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	cp = j8
	goto dx
dy:
	ka = m.G0
	ev = ka - 16
	m.G0 = ev
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+13)))
	cq = kb
	ax = ev
	goto dz
dA:
	if cq != 0 {
		goto g
	}
	kd = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+13)) = uint8(kd)
	ke = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+8))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf)+36)))
	if kg != 0 {
		goto g
	}
	kh = *(*int32)(unsafe.Add(a, _consts[1]))
	ki = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = ki
	cr = kh
	goto dB
dC:
	ew = kj
	goto dD
dE:
	kk = m.G1
	ex = 0
	if base.B2i32(kk == ex)|base.B2i32(cp == ex) != 0 {
		goto dK
	}
	cs = ay
dL:
	kn = m.G1
	if kn == 0 {
		goto dM
	}
dN:
	ct = cs
	goto dF
dK:
	m.StepsLeft = b - 1
	kl = Fn7938(m, 16856998, 18)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		ey = ay
		ez = 0
		goto F
	}
	cs = kl
	goto dL
dM:
	*(*int32)(unsafe.Add(a, _consts[2])) = cs
	goto dN
dG:
	kp = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = kp
	goto dH
dI:
	cu = 1
	m.StepsLeft = b - 1
	kr = Fn8624(m, cr, ct, cu, ax)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == cu {
		ey = ct
		ez = cu
		goto F
	}
	goto g
dJ:
	m.G0 = ax + 16
	goto E
aR:
	az = 0
	kF = m.G0
	cv = kF - 16
	if A == az {
		goto h
	}
	if A&3 != 0 {
		goto h
	}
	kG = *(*int32)(unsafe.Add(a, uint32(A)))
	if kG&31 != 20 {
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(A+16)))
	cA = kH
G:
	q = cA
	bq = S
	r = au
	aF = aw
	u = av
	goto d
h:
	if 44799 < uint32(A) {
		goto dO
	}
	eA = 8
dP:
	bf = int32(uint32(A) >> (uint(eA) % 32))
	if bf == 0 {
		cz = az
		goto H
	}
	kI = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(kI) <= uint32(bf) {
		cz = az
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = cw
	eB = cw + 20
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+16))))
	if kJ&1 == 0 {
		goto dQ
	}
	cx = eB
dR:
	eC = int32(uint32(bf) >> 9)
	kL = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(kL) <= uint32(eC) {
		bg = az
		goto I
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(kM+eC<<2)))
	if cy == 0 {
		bg = az
		goto I
	}
	eD = cy + 20
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cy+16))))
	if kN&1 != 0 {
		goto dS
	}
	kO = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = kO
dT:
	bg = eE + bf&511<<3 + 8
I:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cv + 12
	if bg == 0 {
		goto dU
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	cz = kP
H:
	cA = cz
	goto G
dO:
	eA = 12
	goto dP
dQ:
	kK = *(*int32)(unsafe.Add(a, uint32(eB)))
	cx = kK
	goto dR
dS:
	eE = eD
	goto dT
dU:
	cA = 0
	goto G
aS:
	kR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+40)))
	eG = base.B2i32(eF == 1)
	if eF == 1 {
		J = bh
		c7 = bi
		c8 = eG
		c9 = bj
		da = bk
		goto p
	}
	eH = eG
	goto aT
aV:
	bn = 0
	kT = m.G1
	if kT == 2 {
		goto dV
	}
	ab = aB
	eI = bn
	eJ = bn
	eK = bn
dW:
	k2 = m.G1
	if k2 == 2 {
		goto dX
	}
	cC = bn
dY:
	k9 = m.G1
	if k9 == 0 {
		goto dZ
	}
	cD = eI
	aD = eJ
d0:
	lc = m.G1
	if lc == 0 {
		goto d1
	}
	aE = cD
	cE = eK
d2:
	lj = m.G1
	if aE != 0 {
		goto d3
	}
	eM = 1
d4:
	if eM != 0 {
		goto d5
	}
	cG = aE
d6:
	lo = m.G1
	if lo == 0 {
		goto d7
	}
d8:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(cC == 1) != 0 {
		goto d9
	}
i:
	lt = m.G1
	if lt == 0 {
		goto ea
	}
J:
	lD = m.G1
	if lD == 1 {
		g = aA
		h = aB
		i = bl
		j = aC
		k = bm
		l = f
		n = 7
		goto a
	}
	goto aW
dV:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 16
	kX = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(bo)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ab = kY
	eI = k1
	eJ = kZ
	eK = k0
	goto dW
K:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = eP
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ab
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cE
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	goto J
dX:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	cC = k8
	goto dY
dZ:
	la = m.G0
	eL = la - 16
	m.G0 = eL
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+13)))
	cD = lb
	aD = eL
	goto d0
d1:
	if cD != 0 {
		goto i
	}
	ld = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+13)) = uint8(ld)
	le = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+8))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+36)))
	if lg != 0 {
		goto i
	}
	lh = *(*int32)(unsafe.Add(a, _consts[1]))
	li = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = li
	cE = lh
	goto d2
d3:
	eM = lj
	goto d4
d5:
	lk = m.G1
	eN = 0
	if base.B2i32(lk == eN)|base.B2i32(cC == eN) != 0 {
		goto eb
	}
	cF = aE
ec:
	ln = m.G1
	if ln == 0 {
		goto ed
	}
ee:
	cG = cF
	goto d6
eb:
	m.StepsLeft = b - 1
	ll = Fn7938(m, 16856998, 18)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		eO = aE
		eP = 0
		goto K
	}
	cF = ll
	goto ec
ed:
	*(*int32)(unsafe.Add(a, _consts[2])) = cF
	goto ee
d7:
	lp = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = lp
	goto d8
d9:
	cH = 1
	m.StepsLeft = b - 1
	lr = Fn8624(m, cE, cG, cH, aD)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == cH {
		eO = cG
		eP = cH
		goto K
	}
	goto i
ea:
	m.G0 = aD + 16
	goto J
aX:
	m.StepsLeft = b - 1
	lF = Fn6091(m, aA, 5, 16860609, 16811108)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		g = aA
		h = aB
		i = bl
		j = aC
		k = bm
		l = f
		n = 8
		goto a
	}
	eQ = lF
	goto aY
aZ:
	eR = bl
	goto a0
a1:
	lJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = lJ & 3145728
	goto a2
a3:
	eS = lK
	goto a4
a5:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 9) != 0 {
		goto ef
	}
	e7 = aG
eg:
	aH = e7
	goto a6
ef:
	br = 0
	lM = m.G1
	if lM == 2 {
		goto eh
	}
	H = q
	eT = br
	eU = br
	cI = br
ei:
	lV = m.G1
	if lV == 2 {
		goto ej
	}
	cJ = br
ek:
	l5 = m.G1
	if l5 == 0 {
		goto el
	}
	bt = eT
	cK = eU
em:
	l7 = m.G1
	if bt != 0 {
		goto en
	}
	eX = 1
eo:
	cL = 0
	l8 = m.G1
	if base.B2i32(l8 == cL)|base.B2i32(cJ == cL) != 0 {
		goto ep
	}
	eY = cL
eq:
	if eY != 0 {
		goto er
	}
	cM = cK
es:
	mb = m.G1
	if mb == 0 {
		goto et
	}
	bu = bt
	cN = cM
	cO = cI
eu:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(cJ == 1) != 0 {
		goto ev
	}
	cP = bu
ew:
	mj = m.G1
	if mj == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mu = m.G1
	if mu == 1 {
		g = q
		h = aG
		i = r
		j = aF
		k = u
		l = f
		n = 9
		goto a
	}
	e7 = e6
	goto eg
eh:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 16
	lQ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(bs)))
	lS = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	H = lR
	eT = lU
	eU = lS
	cI = lT
	goto ei
M:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = e5
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = H
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = e4
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 16
	e6 = 0
	goto L
ej:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	cJ = l4
	goto ek
el:
	l6 = *(*int32)(unsafe.Add(a, uint32(H)))
	eV = 127
	eW = int32(uint32(l6)>>22) & eV
	bt = base.B2i32(eW != eV)
	cK = eW
	goto em
en:
	eX = l7
	goto eo
ep:
	eY = eX
	goto eq
er:
	m.StepsLeft = b - 1
	l9 = Fn3567(m, H)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		e2 = bt
		e3 = cK
		e4 = cI
		e5 = 0
		goto M
	}
	cM = l9
	goto es
et:
	eZ = H + 16
	m.StepsLeft = b - 1
	mc = Fn3574(m, cM)
	a = m.M
	b = m.StepsLeft
	md = *(*int32)(unsafe.Add(a, uint32(H+12)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if me&32 != 0 {
		goto ey
	}
	e0 = eZ
ez:
	bu = e0
	cN = mc
	cO = md
	goto eu
ey:
	mf = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = mf
	goto ez
ev:
	m.StepsLeft = b - 1
	mh = Fn7539(m, bu, cO, cN)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	mi = m.G1
	if mi == e1 {
		e2 = bu
		e3 = cN
		e4 = cO
		e5 = e1
		goto M
	}
	cP = mh
	goto ew
ex:
	mk = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = mk&-3145729 | cP
	e6 = cP
	goto L
a7:
	B = aF
	goto a8
a9:
	if B != 0 {
		I = q
		bx = aH
		goto e
	}
	e8 = base.B2i32(aH != 2097152)
	if e8 == 0 {
		goto eA
	}
	fb = e8
eB:
	cQ = fb
	goto ba
eA:
	mx = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = int32(uint32(mx)>>22) & 127
	my = *(*int32)(unsafe.Add(a, _consts[8]))
	if bw == my {
		I = q
		bx = bw
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	fa = base.B2i32(e9 == bw)
	if e9 == bw {
		I = q
		bx = fa
		goto e
	}
	fb = fa
	goto eB
bb:
	fc = 1
	m.StepsLeft = b - 1
	mA = Fn197(m, s, q, r, fc)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == fc {
		g = q
		h = cQ
		i = r
		j = B
		k = u
		l = f
		n = 10
		goto a
	}
	fd = mA
	goto bc
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mE = *(*int32)(unsafe.Add(a, _consts[3]))
	C = base.B2i32(mD != mE)
	goto be
bf:
	fe = mF
	goto bg
bh:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(e == 11) != 0 {
		goto eC
	}
eD:
	mI = m.G1
	if mI == 0 {
		goto o
	}
	goto bi
eC:
	m.StepsLeft = b - 1
	Fn196(m, c, s, I)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		g = I
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 11
		goto a
	}
	goto eD
bj:
	ff = 1
	m.StepsLeft = b - 1
	Fn191(m, c, s, I, ff)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == ff {
		g = I
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 12
		goto a
	}
	goto o
bk:
	mM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	by = base.B2i32(mM == 0)
	goto bl
bm:
	if by != 0 {
		fx = by
		goto bq
	}
	mO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+8))
	bz = mP
	goto bn
bo:
	aI = 0
	mR = m.G1
	if mR == 2 {
		goto eE
	}
	D = c
	ad = bz
	cR = aI
	fg = aI
	fh = aI
	cS = aI
eF:
	m2 = m.G1
	if m2 == 2 {
		goto eG
	}
	cT = aI
eH:
	m9 = m.G1
	if m9 == 0 {
		goto eI
	}
	ae = fg
	bA = fh
eJ:
	nc = m.G1
	if bA != 0 {
		goto eK
	}
	fi = 1
eL:
	if fi != 0 {
		goto eM
	}
	aJ = ad
eN:
	nh = m.G1
	if nh == 0 {
		goto eO
	}
	T = aJ
	cW = cR
	cX = bA
eP:
	nk = m.G1
	nl = m.G1
	if nl != 0 {
		goto eQ
	}
	if cW != 0 {
		goto N
	}
	nm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bB = fn
	fo = base.B2i32(uint32(T) <= uint32(nm-fn))
eR:
	if fo != 0 {
		goto eS
	}
	fp = 1
eT:
	if fp != 0 {
		goto eU
	}
	fs = bB
eV:
	nr = m.G1
	if nr == 0 {
		goto eW
	}
N:
	nu = m.G1
	if nu == 0 {
		goto eX
	}
O:
	nE = m.G1
	if nE == 1 {
		g = bz
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 13
		goto a
	}
	goto bp
eE:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 24
	mV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(ac)))
	mX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	D = mW
	ad = m1
	cR = mX
	fg = mY
	fh = mZ
	cS = m0
	goto eF
P:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = fw
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = D
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = fv
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cS
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 24
	goto O
eG:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	cT = m8
	goto eH
eI:
	na = m.G0
	cU = na - 16
	m.G0 = cU
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = ad
	nb = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ae = cU
	bA = base.B2i32(nb == 0)
	goto eJ
eK:
	fi = nc
	goto eL
eM:
	nd = m.G1
	fj = 0
	if base.B2i32(nd == fj)|base.B2i32(cT == fj) != 0 {
		goto eY
	}
	cV = ad
eZ:
	ng = m.G1
	if ng == 0 {
		goto e0
	}
e1:
	aJ = cV
	goto eN
eY:
	m.StepsLeft = b - 1
	ne = Fn7571(m, ad)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		ft = ad
		fu = cR
		fv = bA
		fw = 0
		goto P
	}
	cV = ne
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cV
	goto e1
eO:
	fk = aJ + 16
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if ni&32 != 0 {
		goto e2
	}
	fl = fk
e3:
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	T = fm
	cW = base.B2i32(fm == 0)
	cX = fl
	goto eP
e2:
	nj = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = nj
	goto e3
eQ:
	bB = cW
	fo = cS
	goto eR
eS:
	fp = nk
	goto eT
eU:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(cT == 1) != 0 {
		goto e4
	}
e5:
	np = m.G1
	if np != 0 {
		goto e6
	}
	nq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fr = nq
e7:
	fs = fr
	goto eV
e4:
	m.StepsLeft = b - 1
	Fn192(m, D, T)
	a = m.M
	b = m.StepsLeft
	fq = 1
	no = m.G1
	if no == fq {
		ft = T
		fu = bB
		fv = cX
		fw = fq
		goto P
	}
	goto e5
e6:
	fr = bB
	goto e7
eW:
	if T != 0 {
		goto e8
	}
e9:
	nt = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = nt + T
	goto N
e8:
	ns = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, ns+fs, cX, T)
	goto e9
eX:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ae + 12
	m.G0 = ae + 16
	goto O
br:
	bC = fx
	fz = C
	goto bs
bt:
	fA = nF
	goto bu
bv:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(e == 14) != 0 {
		goto fa
	}
fb:
	nK = m.G1
	if nK != 0 {
		goto fc
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = nL
fd:
	cY = fC
	goto bw
fa:
	fB = 1
	m.StepsLeft = b - 1
	Fn192(m, c, fB)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == fB {
		g = bC
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 14
		goto a
	}
	goto fb
fc:
	fC = bC
	goto fd
bx:
	nN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nO = 58
	*(*uint8)(unsafe.Add(a, uint32(nN+cY))) = uint8(nO)
	nP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = nP + 1
	nQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bD = base.B2i32(nQ == 0)
	goto by
bz:
	if bD != 0 {
		c6 = bD
		goto bD
	}
	nS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	bE = nT
	goto bA
bB:
	aK = 0
	nV = m.G1
	if nV == 2 {
		goto fe
	}
	E = c
	ah = bE
	cZ = aK
	fD = aK
	fE = aK
	c0 = aK
ff:
	n6 = m.G1
	if n6 == 2 {
		goto fg
	}
	c1 = aK
fh:
	od = m.G1
	if od == 0 {
		goto fi
	}
	ai = fD
	bF = fE
fj:
	og = m.G1
	if bF != 0 {
		goto fk
	}
	fF = 1
fl:
	if fF != 0 {
		goto fm
	}
	aL = ah
fn:
	ol = m.G1
	if ol == 0 {
		goto fo
	}
	U = aL
	c4 = cZ
	c5 = bF
fp:
	oo = m.G1
	op = m.G1
	if op != 0 {
		goto fq
	}
	if c4 != 0 {
		goto Q
	}
	oq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bG = fK
	fL = base.B2i32(uint32(U) <= uint32(oq-fK))
fr:
	if fL != 0 {
		goto fs
	}
	fM = 1
ft:
	if fM != 0 {
		goto fu
	}
	fP = bG
fv:
	ov = m.G1
	if ov == 0 {
		goto fw
	}
Q:
	oy = m.G1
	if oy == 0 {
		goto fx
	}
R:
	oI = m.G1
	if oI == 1 {
		g = bE
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 15
		goto a
	}
	goto bC
fe:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 24
	nZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	n1 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	n3 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	E = n0
	ah = n5
	cZ = n1
	fD = n2
	fE = n3
	c0 = n4
	goto ff
S:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = fT
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = c0
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 24
	goto R
fg:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	c1 = oc
	goto fh
fi:
	oe = m.G0
	c2 = oe - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = ah
	of = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ai = c2
	bF = base.B2i32(of == 0)
	goto fj
fk:
	fF = og
	goto fl
fm:
	oh = m.G1
	fG = 0
	if base.B2i32(oh == fG)|base.B2i32(c1 == fG) != 0 {
		goto fy
	}
	c3 = ah
fz:
	ok = m.G1
	if ok == 0 {
		goto fA
	}
fB:
	aL = c3
	goto fn
fy:
	m.StepsLeft = b - 1
	oi = Fn7571(m, ah)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		fQ = ah
		fR = cZ
		fS = bF
		fT = 0
		goto S
	}
	c3 = oi
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c3
	goto fB
fo:
	fH = aL + 16
	om = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if om&32 != 0 {
		goto fC
	}
	fI = fH
fD:
	fJ = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	U = fJ
	c4 = base.B2i32(fJ == 0)
	c5 = fI
	goto fp
fC:
	on = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = on
	goto fD
fq:
	bG = c4
	fL = c0
	goto fr
fs:
	fM = oo
	goto ft
fu:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(c1 == 1) != 0 {
		goto fE
	}
fF:
	ot = m.G1
	if ot != 0 {
		goto fG
	}
	ou = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fO = ou
fH:
	fP = fO
	goto fv
fE:
	m.StepsLeft = b - 1
	Fn192(m, E, U)
	a = m.M
	b = m.StepsLeft
	fN = 1
	os = m.G1
	if os == fN {
		fQ = U
		fR = bG
		fS = c5
		fT = fN
		goto S
	}
	goto fF
fG:
	fO = bG
	goto fH
fw:
	if U != 0 {
		goto fI
	}
fJ:
	ox = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ox + U
	goto Q
fI:
	ow = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, ow+fP, c5, U)
	goto fJ
fx:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ai + 12
	m.G0 = ai + 16
	goto R
bE:
	fU = 1
	m.StepsLeft = b - 1
	Fn191(m, c, s, bK, fU)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == fU {
		g = c6
		h = C
		i = r
		j = B
		k = u
		l = f
		n = 16
		goto a
	}
	goto bF
bG:
	m.G0 = K + 16
	m.StepsLeft = b
	return 0
bH:
	if J == 0 {
		goto T
	}
	if J&3 != 0 {
		goto T
	}
	oN = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bH = oN
j:
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	goto bI
T:
	switch J {
	case 0:
		fW = 18723972
		goto fK
	default:
	case 2:
		goto fL
	case 6:
		goto fM
	}
	if J&1 != 0 {
		goto fN
	}
	fV = 18725468
fO:
	fW = fV
fK:
	oQ = *(*int32)(unsafe.Add(a, uint32(fW)))
	bH = oQ
	goto j
fM:
	oP = *(*int32)(unsafe.Add(a, _consts[10]))
	bH = oP
	goto j
fL:
	oO = *(*int32)(unsafe.Add(a, _consts[11]))
	bH = oO
	goto j
fN:
	fV = 18723900
	goto fO
bJ:
	oS = m.G1
	if oS == 2 {
		goto fP
	}
	dc = J
	bI = 16923244
	bJ = K
fQ:
	o0 = m.G1
	if o0 == 2 {
		goto fR
	}
	dd = 0
fS:
	o7 = m.G1
	if o7 == 0 {
		goto fT
	}
fU:
	o9 = m.G1
	fY = 0
	if base.B2i32(o9 == fY)|base.B2i32(dd == fY) != 0 {
		goto fV
	}
	de = bI
fW:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(dd == 1) != 0 {
		goto fX
	}
fY:
	pe = m.G1
	if pe == 0 {
		goto fZ
	}
f0:
	po = m.G1
	if po == 1 {
		g = J
		h = c7
		i = c8
		j = c9
		k = da
		l = f
		n = 17
		goto a
	}
	goto bK
fP:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(db)))
	oY = *(*int32)(unsafe.Add(a, uint32(db)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dc = oX
	bI = oY
	bJ = oZ
	goto fQ
U:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = f1
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = f0
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bJ
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 12
	goto f0
fR:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	dd = o6
	goto fS
fT:
	o8 = m.G0
	fX = o8 - 16
	m.G0 = fX
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = bJ
	goto fU
fV:
	m.StepsLeft = b - 1
	pa = Fn7447(m, bI, bJ)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		f0 = bI
		f1 = 0
		goto U
	}
	de = pa
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn202(m, dc, de)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	pd = m.G1
	if pd == fZ {
		f0 = de
		f1 = fZ
		goto U
	}
	goto fY
fZ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, e7, e8, e9, fa, fb, P, fc, fd, fe, ff, fg, fh, fi, c, f int32
	var g, d, c1, c2, c3, fj, fk, fl, fm, fn, fo, fp, h, fq, fr, c4 int32
	var aN, C, e, fs, ft, c5, fu, c6, A, c7, I, fv, fw, c8, c9, aO int32
	var fx, da, fy, fz, aP, fA, db, ai, dc, aj, aQ, aR, fB, dd, bK, fC int32
	var fD, fE, fF, fG, ak, fH, fI, fJ, fK, fL, al, aS, am, de, bL, fM int32
	var fN, fO, fP, fQ, fR, fS, aT, fT, fU, bM, an, fV, df, fW, fX, aU int32
	var fY, fZ, f0, ao, aV, f1, dg, f2, f3, dh, f4, bN, f5, bO, f6, f7 int32
	var di, f8, f9, ga, gb, gc, bP, bQ, bR, bS, gd, ge, gf, gg, gh, gi int32
	var ap, gj, gk, gl, gm, gn, i, T, E, gp, aW, gq, gr, gs, gt, gu int32
	var bT, gv, gw, gx, bU, aq, dj, gy, gz, gA, gB, gC, gD, gE, dk, gF int32
	var gG, dl, dm, dn, do, bV, ar, dp, dq, gH, gI, dr, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, bW, gR, gS, gT, ds, dt, gU, aX, gV, du, bX, dv int32
	var gW, dw, bY, gX, dx, bZ, dy, gY, dz, b0, gZ, dA, b1, aY, g0, dB int32
	var b2, g1, aZ, as, dC, g2, b3, dD, g3, dE, dF, g4, b4, dG, g5, dH int32
	var b5, g6, dI, dJ, b6, dK, dL, b7, a0, g7, dM, dN, g8, dO, b8, g9 int32
	var dP, ha, b9, ca, a1, cb, cc, hb, dQ, dR, cd, ce, cf, a2, dS, hc int32
	var dT, hd, he, at, au, dU, hf, cg, dV, hg, dW, dX, dY, hh, ch, dZ int32
	var hi, d0, ci, U, cj, hj, hk, ck, hl, hm, a3, hn, ho, hp, n, hq int32
	var d1, hr, hs, H, cl, av, ht, cm, cn, hu, d2, d3, co, cp, cq, a4 int32
	var d4, hv, d5, hw, hx, aw, ax, d6, hy, cr, d7, hz, d8, d9, ea, hA int32
	var cs, eb, hB, ec, ct, V, cu, hC, hD, ay, cv, a5, hE, hF, a6, hG int32
	var hH, hI, o, hJ, ed, hK, hL, a7, ee, ef, hM, a8, hN, az, a9, ba int32
	var hO, bb, hP, cw, aA, hQ, cx, eg, hR, hS, cy, eh, hT, hU, cz, ei int32
	var hV, hW, ej, bc, hX, cA, cB, bd, hY, cC, hZ, h0, h1, h2, h3, aB int32
	var h4, h5, h6, h7, h8, aC, be, aD, ek, cD, h9, ia, ib, ic, id, ie int32
	var ig, bf, ih, ii, cE, aE, ij, el, ik, il, bg, im, in, io, aF, bh int32
	var ip, em, iq, ir, en, is, cF, it, cG, iu, iv, eo, iw, ix, iy, iz int32
	var iA, cH, cI, cJ, cK, iB, iC, iD, iE, iF, iG, aG, iH, iI, iJ, iK int32
	var iL, W, bi, bj, X, ep, cL, bk, cM, iM, iN, bl, iO, iP, iQ, p int32
	var iR, eq, iS, iT, Y, bm, bn, Z, er, cN, bo, cO, iU, iV, bp, iW int32
	var iX, iY, q, iZ, es, i0, i1, aa, bq, br, ab, et, bs, bt, cP, i2 int32
	var i3, bu, i4, i5, i6, k, i7, eu, i8, i9, ac, bv, bw, ad, ev, cQ int32
	var bx, cR, ja, jb, by, jc, jd, je, r, jf, ew, jg, jh, ex, ey, ez int32
	var eA, eB, eC, eD, eE, ji, eF, l, J, K, F, j, L, B, G, jj int32
	var jk, jl, bz, jm, bA, jn, eG, bB, jo, cS, ae, eH, eI, eJ, eK, cT int32
	var eL, eM, eN, cU, eO, eP, jp, aH, eQ, jq, bC, bD, aI, jr, eR, js int32
	var jt, ju, jv, jw, bE, jx, jy, jz, jA, bF, cV, cW, eS, jB, jC, jD int32
	var jE, jF, jG, jH, eT, jI, jJ, cX, jK, eU, jL, jM, eV, jN, jO, jP int32
	var jQ, jR, jS, jT, bG, jU, jV, jW, eW, jX, cY, jY, jZ, j0, bH, bI int32
	var bJ, j1, j2, j3, cZ, j4, j5, eX, eY, N, aJ, aK, O, af, aL, ag int32
	var aM, j6, j7, c0, j8, j9, ka, D, kb, eZ, kc, kd, Q, R, ke, s int32
	var t, u, v, w, x, y, z, kf, kg, kh, ki, kj, kk, S, kl, km int32
	var kn int32
	var e0, ko, kp, e1, kq, kr, e2, ks, kt, e3, ku, kv, e4, kw, kx, e5 int64
	var ky, kz, e6, kA, kB int64
	_, _ = f8, iw
	ah = 0
	e7 = m.G1
	if e7 == 2 {
		goto K
	}
	c = l0
	f = l1
	g = l2
	d = l3
	c1 = ah
	c2 = ah
	c3 = ah
L:
	fj = m.G1
	if fj == 2 {
		goto M
	}
	h = ah
N:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	aN = c1
	C = c2
	e = c3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	A = aN
	c7 = ah
	I = C
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	c9 = c7
	aO = I
T:
	fx = m.G1
	if fx == 0 {
		goto U
	}
	aP = aO
V:
	fA = m.G1
	if fA == 0 {
		goto W
	}
	aj = f
	aQ = A
	aR = aP
X:
	fB = m.G1
	dd = 0
	if base.B2i32(fB == dd)|base.B2i32(h == dd) != 0 {
		goto Y
	}
Z:
	gn = m.G1
	if gn == 0 {
		N = c
		aJ = aj
		aK = g
		O = d
		af = aQ
		aL = aR
		ag = e
		aM = h
		goto d
	}
	i = aj
	T = aQ
	E = aR
e:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	aX = T
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	aY = aX
ad:
	g0 = m.G1
	if g0 == 0 {
		goto ae
	}
	cj = aY
af:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
ah:
	ck = cj
q:
	hl = m.G1
	if hl == 0 {
		goto ai
	}
	a3 = ck
aj:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	n = a3
al:
	hq = m.G1
	if hq == 0 {
		goto am
	}
	H = i
	cl = n
	av = E
r:
	ht = m.G1
	if ht == 0 {
		goto an
	}
	cu = cl
ao:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
aq:
	ay = H
	cv = cu
	a5 = av
s:
	hE = m.G1
	if hE == 0 {
		goto ar
	}
	a6 = cv
as:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 5) != 0 {
		goto at
	}
	o = a6
au:
	hJ = m.G1
	if hJ == 0 {
		goto av
	}
	a7 = ay
	ee = o
	ef = a5
aw:
	hM = m.G1
	if hM == 0 {
		goto ax
	}
	az = a7
	a9 = ee
	ba = ef
ay:
	hO = m.G1
	if hO == 0 {
		goto az
	}
	bd = az
aA:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
aC:
	iL = m.G1
	if iL == 0 {
		N = c
		aJ = bd
		aK = g
		O = d
		af = a9
		aL = ba
		ag = e
		aM = h
		goto d
	}
	W = c
	bi = bd
	bj = g
	X = d
	ep = a9
	cL = ba
	bk = e
	cM = h
aD:
	iM = m.G1
	if iM == 0 {
		goto aE
	}
	bl = ep
aF:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cM == 7) != 0 {
		goto aG
	}
	p = bl
aH:
	iR = m.G1
	if iR == 0 {
		goto aI
	}
	Y = W
	bm = bi
	bn = bj
	Z = X
	er = p
	cN = cL
	bo = bk
	cO = cM
aJ:
	iU = m.G1
	if iU == 0 {
		goto aK
	}
	bp = er
aL:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(cO == 8) != 0 {
		goto aM
	}
	q = bp
aN:
	iZ = m.G1
	if iZ == 0 {
		goto aO
	}
	aa = Y
	bq = bm
	br = bn
	ab = Z
	et = q
	bs = cN
	bt = bo
	cP = cO
aP:
	i2 = m.G1
	if i2 == 0 {
		goto aQ
	}
	bu = et
aR:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(cP == 9) != 0 {
		goto aS
	}
	k = bu
aT:
	i7 = m.G1
	if i7 == 0 {
		goto aU
	}
	ac = aa
	bv = bq
	bw = br
	ad = ab
	ev = k
	cQ = bs
	bx = bt
	cR = cP
aV:
	ja = m.G1
	if ja == 0 {
		goto aW
	}
	by = ev
aX:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cR == 10) != 0 {
		goto aY
	}
	r = by
aZ:
	jf = m.G1
	if jf == 0 {
		goto a0
	}
	ex = ac
	ey = bv
	ez = bw
	eA = ad
	eB = r
	eC = cQ
	eD = bx
	eE = cR
a1:
	ji = m.G1
	if ji != 0 {
		goto a2
	}
	eF = 16850027
a3:
	l = ex
	J = ey
	K = ez
	F = eA
	j = eF
	L = eC
	B = eD
	G = eE
b:
	jj = m.G1
	if jj == 0 {
		goto a4
	}
	bC = J
	bD = K
	aI = L
a5:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(G == 11) != 0 {
		goto a6
	}
	cY = j
a7:
	jY = m.G1
	if jY == 0 {
		goto a8
	}
	bH = bC
	bI = bD
	bJ = cY
a9:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(G == 12) != 0 {
		goto ba
	}
	cZ = bH
bb:
	j4 = m.G1
	if j4 == 0 {
		goto bc
	}
	eY = cZ
bd:
	N = l
	aJ = eY
	aK = bI
	O = F
	af = bJ
	aL = aI
	ag = B
	aM = G
d:
	j6 = m.G1
	if j6 == 0 {
		goto be
	}
	c0 = aJ
bf:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(aM == 13) != 0 {
		goto bg
	}
	D = af
bh:
	kb = m.G1
	if kb == 0 {
		goto bi
	}
bj:
	Q = D
	R = ag
c:
	ke = m.G1
	if ke == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 28
	fb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	fd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(P)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(P)+24))
	c = fc
	f = fd
	g = fe
	d = ff
	c1 = fg
	c2 = fh
	c3 = fi
	goto L
a:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = z
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = y
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 28
	m.StepsLeft = b
	return 0
M:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	h = fp
	goto N
O:
	fr = m.G0
	c4 = fr - 48
	m.G0 = c4
	aN = 16863266
	C = f - 288
	e = c4
	goto P
Q:
	switch C {
	case 0:
		l = c
		J = f
		K = g
		F = d
		j = aN
		L = C
		B = e
		G = h
		goto b
	case 1:
		ex = c
		ey = f
		ez = g
		eA = d
		eB = aN
		eC = C
		eD = e
		eE = h
		goto a1
	case 2:
		goto bl
	case 3:
		goto bm
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bn
	case 16:
		goto bo
	case 17:
		goto bp
	case 18:
		goto bq
	default:
	}
	ft = base.B2i32(f == 0)
	if f == 0 {
		N = c
		aJ = f
		aK = g
		O = d
		af = ft
		aL = C
		ag = e
		aM = h
		goto d
	}
bn:
	c5 = f & 14
	fu = base.B2i32(174 < uint32(f))
	if 174 < uint32(f) {
		goto br
	}
	c6 = -1
bs:
	A = c5
	c7 = fu
	I = c6
	goto R
bq:
	l = c
	J = f
	K = g
	F = d
	j = 16912598
	L = C
	B = e
	G = h
	goto b
bo:
	l = c
	J = f
	K = g
	F = d
	j = 16912684
	L = C
	B = e
	G = h
	goto b
bp:
	l = c
	J = f
	K = g
	F = d
	j = 16912773
	L = C
	B = e
	G = h
	goto b
bm:
	l = c
	J = f
	K = g
	F = d
	j = 16872688
	L = C
	B = e
	G = h
	goto b
bl:
	l = c
	J = f
	K = g
	F = d
	j = 16866419
	L = C
	B = e
	G = h
	goto b
br:
	c6 = int32(uint32(c5) >> 1)
	goto bs
S:
	switch I {
	case 0:
	case 1:
		Y = c
		bm = f
		bn = g
		Z = d
		er = A
		cN = I
		bo = e
		cO = h
		goto aJ
	default:
		az = f
		a9 = A
		ba = I
		goto ay
	case 3:
		W = c
		bi = f
		bj = g
		X = d
		ep = A
		cL = I
		bk = e
		cM = h
		goto aD
	case 5:
		a7 = f
		ee = A
		ef = I
		goto aw
	case 6:
		ac = c
		bv = f
		bw = g
		ad = d
		ev = A
		cQ = I
		bx = e
		cR = h
		goto aV
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c8 = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	c9 = base.B2i32(uint32(c8) < 2)
	aO = c8
	goto T
U:
	if c9 != 0 {
		H = f
		cl = A
		av = aO
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	fy = base.B2i32(da == 0)
	if da == 0 {
		H = f
		cl = A
		av = fy
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+216))
	aP = base.B2i32(fz <= 0)
	goto V
W:
	if aP != 0 {
		i = f
		T = A
		E = aP
		goto e
	}
	db = base.B2i32(uint32(f) < 3904)
	if uint32(f) < 3904 {
		i = f
		T = A
		E = db
		goto e
	}
	if A != 0 {
		i = f
		T = A
		E = db
		goto e
	}
	ai = int32(uint32(f)>>4) - 243
	dc = base.B2i32(9 < uint32(ai))
	if 9 < uint32(ai) {
		i = f
		T = ai
		E = dc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = e + 16
	aQ = ai
	aR = dc
	goto X
Y:
	bK = 0
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	al = c
	aS = 16904141
	am = aj
	de = bK
	bL = bK
bu:
	fM = m.G1
	if fM == 2 {
		goto bv
	}
	aT = bK
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	an = de
by:
	fV = m.G1
	df = 0
	if base.B2i32(fV == df)|base.B2i32(aT == df) != 0 {
		goto bz
	}
	aU = aS
bA:
	fY = m.G1
	if fY == 0 {
		goto bB
	}
	ao = am
	aV = bL
bC:
	f1 = m.G1
	if ao != 0 {
		goto bD
	}
	dg = 1
bE:
	if dg != 0 {
		goto bF
	}
	bO = ao
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
bI:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aT == 2) != 0 {
		goto bJ
	}
bK:
	ga = m.G1
	if ga == 0 {
		goto bL
	}
t:
	gm = m.G1
	if gm == 1 {
		s = c
		t = aj
		u = g
		v = d
		w = aQ
		x = aR
		y = e
		z = 0
		goto a
	}
	goto Z
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ak)))
	fI = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = fH
	aS = fL
	am = fI
	de = fJ
	bL = fK
	goto bu
h:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bS
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bR
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	goto t
bv:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	aT = fS
	goto bw
bx:
	fU = m.G0
	bM = fU - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = am
	an = bM
	goto by
bz:
	m.StepsLeft = b - 1
	fW = Fn7447(m, aS, am)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		bP = aS
		bQ = am
		bR = bL
		bS = 0
		goto h
	}
	aU = fW
	goto bA
bB:
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+256))
	f0 = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = f0
	aV = fZ
	goto bC
bD:
	dg = f1
	goto bE
bF:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aT == 1) != 0 {
		goto bM
	}
	bN = ao
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
bP:
	bO = bN
	goto bG
bM:
	m.StepsLeft = b - 1
	f3 = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	dh = 1
	f4 = m.G1
	if f4 == dh {
		bP = aU
		bQ = ao
		bR = aV
		bS = dh
		goto h
	}
	bN = f3
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[12])) = bN
	goto bP
bH:
	*(*int32)(unsafe.Add(a, uint32(an))) = aU
	goto bI
bJ:
	di = 1
	m.StepsLeft = b - 1
	f8 = Fn8624(m, aV, bO, di, an)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == di {
		bP = aU
		bQ = bO
		bR = aV
		bS = 2
		goto h
	}
	goto bK
bL:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(al)+240)))
	gc = gb | 4096
	*(*uint16)(unsafe.Add(a, uint32(al)+240)) = uint16(gc)
	m.G0 = an + 16
	goto t
aa:
	aW = 0
	gq = m.G1
	if gq == 2 {
		goto bQ
	}
	bU = c
	aq = i
	dj = aW
bR:
	gy = m.G1
	if gy == 2 {
		goto bS
	}
	dk = aW
bT:
	gF = m.G1
	if gF == 0 {
		goto bU
	}
	bV = aq
	ar = dj
	dp = aW
	dq = aW
bV:
	gH = m.G1
	if gH == 0 {
		goto bW
	}
bX:
	gI = m.G1
	dr = 0
	if base.B2i32(gI == dr)|base.B2i32(dk == dr) != 0 {
		goto bY
	}
u:
	gK = m.G1
	if gK == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dt = 1
	gU = m.G1
	if gU == dt {
		s = c
		t = i
		u = g
		v = d
		w = T
		x = E
		y = e
		z = dt
		goto a
	}
	aX = ds
	goto ab
bQ:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bT)))
	gw = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	bU = gv
	aq = gw
	dj = gx
	goto bR
b0:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ar
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	ds = 0
	goto v
bS:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	dk = gE
	goto bT
bU:
	gG = m.G0
	dl = gG - 16
	m.G0 = dl
	dm = 0
	dn = int32(uint32(aq)>>4) - 243
	do = base.B2i32(aq&14 == dm) & base.B2i32(3903 < uint32(aq)) & base.B2i32(uint32(dn) < 10)
	bV = do
	ar = dl
	dp = base.B2i32(do == dm)
	dq = dn
	goto bV
bW:
	if dp != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn946(m, bU, 16827439, ar)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto b0
	}
	goto u
bZ:
	m.G0 = ar + 16
	ds = bV
	goto v
ac:
	if aX != 0 {
		N = c
		aJ = i
		aK = g
		O = d
		af = aX
		aL = E
		ag = e
		aM = h
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bX = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(bX) < 2 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dv <= 0 {
		goto w
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bX)))
	dw = dv
	bY = gW
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i == gX {
		b1 = 1
		goto x
	}
	dx = dw - 1
	if dx != 0 {
		dw = dx
		bY = bY + 4
		goto b1
	}
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if uint32(bZ) < 2 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if dy <= 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dz = dy
	b0 = gY
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if i == gZ {
		b1 = 1
		goto x
	}
	dA = dz - 1
	if dA != 0 {
		dz = dA
		b0 = b0 + 4
		goto b2
	}
y:
	b1 = 0
x:
	aY = b1
	goto ad
ae:
	if aY != 0 {
		ck = aY
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+128)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	if 2 <= uint32(b2) {
		goto b3
	}
	dI = b2
b4:
	dJ = 0
	if dI != 1 {
		ca = dJ
		goto i
	}
	if uint32(i) < 3904 {
		goto z
	}
	if i&14 != 0 {
		goto z
	}
	if 4294967285 < uint32(int32(uint32(i)>>4)-253) {
		ca = dJ
		goto i
	}
z:
	b6 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(c+236)))
	if dK == b6 {
		b9 = b6
		goto A
	}
	dL = dK
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(dL+b7)))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+84))))
	dM = g7 & 31
	if base.B2i32(uint32(b7) <= uint32(dM-b7))&base.B2i32(dM != 2) != 0 {
		b9 = b6
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if dN == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	dO = dN
	b8 = g8
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if i != g9 {
		goto b7
	}
	b9 = 1
A:
	a1 = b9
C:
	if a1 != 0 {
		ck = a1
		goto q
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hb = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	dR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if dR == cb {
		at = dQ
		au = cb
		goto j
	}
	cd = dQ
	ce = hb
	cf = dR
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if 2 <= uint32(a2) {
		goto b9
	}
	if a2 != 1 {
		at = cd
		au = cf
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	he = Fn5430(m, i, hd)
	a = m.M
	b = m.StepsLeft
	U = he
k:
	if U != 0 {
		ay = i
		cv = U
		a5 = E
		goto s
	}
	cj = U
	goto af
i:
	a1 = ca
	goto C
ca:
	ca = 1
	goto i
b3:
	g1 = *(*int32)(unsafe.Add(a, uint32(dB)))
	aZ = b2
	as = g1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < 2 {
		goto D
	}
	dC = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if dC <= 0 {
		goto D
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(as)))
	b3 = g2
	dD = dC
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if i == g3 {
		goto cd
	}
	dE = dD - 1
	if dE != 0 {
		b3 = b3 + 4
		dD = dE
		goto cc
	}
D:
	dF = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if 0 < dF {
		goto ce
	}
cf:
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	g6 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if 1 < uint32(b5) {
		aZ = b5
		as = g6
		goto cb
	}
	dI = b5
	goto b4
cd:
	a1 = 1
	goto C
ce:
	g4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b4 = 0
	dG = dF
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b4+g4)))
	if g5 == i {
		goto ca
	}
	dH = dG - 1
	if dH != 0 {
		b4 = b4 + 4
		dG = dH
		goto cg
	}
	goto cf
B:
	ha = *(*int32)(unsafe.Add(a, uint32(a0+104)))
	dL = ha
	goto b5
b7:
	dP = dO - 1
	if dP != 0 {
		dO = dP
		b8 = b8 + 4
		goto b6
	}
	goto B
j:
	if uint32(at) < 2 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if dU <= 0 {
		goto E
	}
	hf = *(*int32)(unsafe.Add(a, uint32(at)))
	cg = hf
	dV = dU
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cg)))
	if i == hg {
		goto ci
	}
	dW = dV - 1
	if dW != 0 {
		cg = cg + 4
		dV = dW
		goto ch
	}
E:
	dX = 0
	if uint32(au) < 2 {
		ci = dX
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if dY <= 0 {
		ci = dX
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = 0
	dZ = dY
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ch+hh)))
	if hi == i {
		goto ck
	}
	d0 = dZ - 1
	if d0 != 0 {
		ch = ch + 4
		dZ = d0
		goto cj
	}
	U = 0
	goto k
b9:
	dS = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ce != 0 {
		goto cl
	}
	dT = 0
cm:
	if a2 != 0 {
		cd = dS
		ce = dT
		cf = a2
		goto b8
	}
	at = dS
	au = cb
	goto j
cl:
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	dT = hc
	goto cm
ci:
	U = 1
	goto k
l:
	U = ci
	goto k
ck:
	ci = 1
	goto l
ag:
	m.StepsLeft = b - 1
	Fn893(m, c, i)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		s = c
		t = i
		u = g
		v = d
		w = cj
		x = E
		y = e
		z = 2
		goto a
	}
	goto ah
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a3 = hm
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn5867(m, a3, 26, 32)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		s = c
		t = i
		u = g
		v = d
		w = a3
		x = E
		y = e
		z = 3
		goto a
	}
	n = ho
	goto al
am:
	e0 = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = e0
	*(*int64)(unsafe.Add(a, uint32(n+12))) = e0
	*(*int32)(unsafe.Add(a, uint32(n+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = 6656
	ko = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = kp
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = i
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d1 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(n)))
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n))) = hr&32767 | hs<<15
	Q = n
	R = e
	goto c
an:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hu = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	d3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if d3 == cm {
		aw = d2
		ax = cm
		goto m
	}
	co = d2
	cp = hu
	cq = d3
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if 2 <= uint32(a4) {
		goto co
	}
	if a4 != 1 {
		aw = co
		ax = cq
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+236))
	m.StepsLeft = b - 1
	hx = Fn5430(m, H, hw)
	a = m.M
	b = m.StepsLeft
	V = hx
n:
	if V != 0 {
		ay = H
		cv = V
		a5 = av
		goto s
	}
	cu = V
	goto ao
m:
	if uint32(aw) < 2 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if d6 <= 0 {
		goto F
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aw)))
	cr = hy
	d7 = d6
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cr)))
	if H == hz {
		goto cq
	}
	d8 = d7 - 1
	if d8 != 0 {
		cr = cr + 4
		d7 = d8
		goto cp
	}
F:
	d9 = 0
	if uint32(ax) < 2 {
		ct = d9
		goto o
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ea <= 0 {
		ct = d9
		goto o
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ax)))
	cs = 0
	eb = ea
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cs+hA)))
	if hB == H {
		goto cs
	}
	ec = eb - 1
	if ec != 0 {
		cs = cs + 4
		eb = ec
		goto cr
	}
	V = 0
	goto n
co:
	d4 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if cp != 0 {
		goto ct
	}
	d5 = 0
cu:
	if a4 != 0 {
		co = d4
		cp = d5
		cq = a4
		goto cn
	}
	aw = d4
	ax = cm
	goto m
ct:
	hv = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	d5 = hv
	goto cu
cq:
	V = 1
	goto n
o:
	V = ct
	goto n
cs:
	ct = 1
	goto o
ap:
	m.StepsLeft = b - 1
	Fn893(m, c, H)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		s = c
		t = H
		u = g
		v = d
		w = cu
		x = av
		y = e
		z = 4
		goto a
	}
	goto aq
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a6 = hF
	goto as
at:
	m.StepsLeft = b - 1
	hH = Fn5867(m, a6, 25, 32)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		s = c
		t = ay
		u = g
		v = d
		w = a6
		x = a5
		y = e
		z = 5
		goto a
	}
	o = hH
	goto au
av:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(o+4))) = e1
	*(*int64)(unsafe.Add(a, uint32(o+12))) = e1
	*(*int32)(unsafe.Add(a, uint32(o+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = 6400
	kq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = kr
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ay
	ed = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ed + 1
	hK = *(*int32)(unsafe.Add(a, uint32(o)))
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = hK&32767 | hL<<15
	Q = o
	R = e
	goto c
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	hN = base.B2i32(a8&8 == 0)
	if a8&8 == 0 {
		aa = c
		bq = a7
		br = g
		ab = d
		et = hN
		bs = a8
		bt = e
		cP = h
		goto aP
	}
	l = c
	J = a7
	K = g
	F = d
	j = 16791318
	L = a8
	B = e
	G = h
	goto b
az:
	bb = 0
	hP = m.G0
	cw = hP - 16
	if 174 < uint32(az) {
		goto cv
	}
	aA = az
cw:
	if aA == 0 {
		cA = bb
		goto G
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(hQ) <= uint32(aA) {
		cA = bb
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = cx
	eg = cx + 20
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cx+16))))
	if hR&1 == 0 {
		goto cx
	}
	cy = eg
cy:
	eh = int32(uint32(aA) >> 9)
	hT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(hT) <= uint32(eh) {
		bc = bb
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(hU+eh<<2)))
	if cz == 0 {
		bc = bb
		goto H
	}
	ei = cz + 20
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(cz+16))))
	if hV&1 != 0 {
		goto cz
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = hW
cA:
	bc = ej + aA&511<<3 + 8
H:
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cw + 12
	if bc == 0 {
		goto cB
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cA = hX
G:
	cB = cA
cC:
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	bd = cB
	goto aA
cv:
	aA = int32(uint32(az) >> 4)
	goto cw
cx:
	hS = *(*int32)(unsafe.Add(a, uint32(eg)))
	cy = hS
	goto cy
cz:
	ej = ei
	goto cA
cB:
	cB = 0
	goto cC
aB:
	cC = 0
	hZ = m.G1
	if hZ == 2 {
		goto cD
	}
	aC = c
	be = 16796246
	aD = e
	ek = cC
	cD = cC
cE:
	h9 = m.G1
	if h9 == 2 {
		goto cF
	}
	bf = cC
cG:
	ih = m.G1
	if ih == 0 {
		goto cH
	}
	aE = ek
cI:
	ij = m.G1
	el = 0
	if base.B2i32(ij == el)|base.B2i32(bf == el) != 0 {
		goto cJ
	}
	bg = be
cK:
	im = m.G1
	if im == 0 {
		goto cL
	}
	aF = aD
	bh = cD
cM:
	ip = m.G1
	if aF != 0 {
		goto cN
	}
	em = 1
cO:
	if em != 0 {
		goto cP
	}
	cG = aF
cQ:
	iu = m.G1
	if iu == 0 {
		goto cR
	}
cS:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(bf == 2) != 0 {
		goto cT
	}
cU:
	iy = m.G1
	if iy == 0 {
		goto cV
	}
I:
	iK = m.G1
	if iK == 1 {
		s = c
		t = bd
		u = g
		v = d
		w = a9
		x = ba
		y = e
		z = 6
		goto a
	}
	goto aC
cD:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 20
	h3 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = h4
	be = h8
	aD = h5
	ek = h6
	cD = h7
	goto cE
p:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = cK
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = cJ
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 20
	goto I
cF:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	bf = ig
	goto cG
cH:
	ii = m.G0
	cE = ii - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = aD
	aE = cE
	goto cI
cJ:
	m.StepsLeft = b - 1
	ik = Fn7447(m, be, aD)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		cH = be
		cI = aD
		cJ = cD
		cK = 0
		goto p
	}
	bg = ik
	goto cK
cL:
	in = *(*int32)(unsafe.Add(a, uint32(aC)+256))
	io = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = io
	bh = in
	goto cM
cN:
	em = ip
	goto cO
cP:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bf == 1) != 0 {
		goto cW
	}
	cF = aF
cX:
	it = m.G1
	if it == 0 {
		goto cY
	}
cZ:
	cG = cF
	goto cQ
cW:
	m.StepsLeft = b - 1
	ir = Fn7938(m, 16824006, 13)
	a = m.M
	b = m.StepsLeft
	en = 1
	is = m.G1
	if is == en {
		cH = bg
		cI = aF
		cJ = bh
		cK = en
		goto p
	}
	cF = ir
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[12])) = cF
	goto cZ
cR:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bg
	goto cS
cT:
	eo = 1
	m.StepsLeft = b - 1
	iw = Fn8624(m, bh, cG, eo, aE)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == eo {
		cH = bg
		cI = cG
		cJ = bh
		cK = 2
		goto p
	}
	goto cU
cV:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+240)))
	iA = iz | 4096
	*(*uint16)(unsafe.Add(a, uint32(aC)+240)) = uint16(iA)
	m.G0 = aE + 16
	goto I
aE:
	iN = *(*int32)(unsafe.Add(a, uint32(W)+204))
	bl = iN
	goto aF
aG:
	m.StepsLeft = b - 1
	iP = Fn5867(m, bl, 27, 32)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		s = W
		t = bi
		u = bj
		v = X
		w = bl
		x = cL
		y = bk
		z = 7
		goto a
	}
	p = iP
	goto aH
aI:
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(p+4))) = e2
	*(*int64)(unsafe.Add(a, uint32(p+12))) = e2
	*(*int32)(unsafe.Add(a, uint32(p+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 6912
	ks = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bi
	eq = *(*int32)(unsafe.Add(a, uint32(W)+208))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(W)+208)) = eq + 1
	iS = *(*int32)(unsafe.Add(a, uint32(p)))
	iT = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = iS&32767 | iT<<15
	Q = p
	R = bk
	goto c
aK:
	iV = *(*int32)(unsafe.Add(a, uint32(Y)+204))
	bp = iV
	goto aL
aM:
	m.StepsLeft = b - 1
	iX = Fn5867(m, bp, 28, 32)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		s = Y
		t = bm
		u = bn
		v = Z
		w = bp
		x = cN
		y = bo
		z = 8
		goto a
	}
	q = iX
	goto aN
aO:
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = e3
	*(*int64)(unsafe.Add(a, uint32(q+12))) = e3
	*(*int32)(unsafe.Add(a, uint32(q+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = 7168
	ku = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bm
	es = *(*int32)(unsafe.Add(a, uint32(Y)+208))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(Y)+208)) = es + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(q)))
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i0&32767 | i1<<15
	Q = q
	R = bo
	goto c
aQ:
	i3 = *(*int32)(unsafe.Add(a, uint32(aa)+204))
	bu = i3
	goto aR
aS:
	m.StepsLeft = b - 1
	i5 = Fn5867(m, bu, 29, 40)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		s = aa
		t = bq
		u = br
		v = ab
		w = bu
		x = bs
		y = bt
		z = 9
		goto a
	}
	k = i5
	goto aT
aU:
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = e4
	*(*int64)(unsafe.Add(a, uint32(k+12))) = e4
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 7424
	kw = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = int32(uint32(bs)>>6) & 3
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = br
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bq
	eu = *(*int32)(unsafe.Add(a, uint32(aa)+208))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(aa)+208)) = eu + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i8&32767 | i9<<15
	Q = k
	R = bt
	goto c
aW:
	jb = *(*int32)(unsafe.Add(a, uint32(ac)+204))
	by = jb
	goto aX
aY:
	m.StepsLeft = b - 1
	jd = Fn5867(m, by, 30, 32)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		s = ac
		t = bv
		u = bw
		v = ad
		w = by
		x = cQ
		y = bx
		z = 10
		goto a
	}
	r = jd
	goto aZ
a0:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(r+4))) = e5
	*(*int64)(unsafe.Add(a, uint32(r+12))) = e5
	*(*int32)(unsafe.Add(a, uint32(r+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = 7680
	ky = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bv
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+208))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ew
	*(*int32)(unsafe.Add(a, uint32(ac)+208)) = ew + 1
	jg = *(*int32)(unsafe.Add(a, uint32(r)))
	jh = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(r))) = jg&32767 | jh<<15
	Q = r
	R = bx
	goto c
a2:
	eF = eB
	goto a3
a4:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if j&3 == 0 {
		ae = j
		goto f
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jl == 0 {
		goto c0
	}
	bz = j + 1
	if bz&3 == 0 {
		ae = bz
		goto f
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if jm == 0 {
		aH = bz
		goto g
	}
	bA = j + 2
	if bA&3 == 0 {
		ae = bA
		goto f
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if jn == 0 {
		aH = bA
		goto g
	}
	eG = 3
	bB = j + eG
	if bB&eG == 0 {
		ae = bB
		goto f
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if jo == 0 {
		aH = bB
		goto g
	}
	cS = j + 4
	if cS&3 != 0 {
		aH = cS
		goto g
	}
	ae = cS
f:
	eH = ae - 5
	eI = ae - 4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 4
	eK = eH + eJ
	cT = eI + eJ
	eL = *(*int32)(unsafe.Add(a, uint32(cT)))
	eM = -2139062144
	if (16843008-eL|eL)&eM == eM {
		eH = eK
		eI = cT
		goto c1
	}
	eN = eK
	cU = cT
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 1
	eP = eN + eO
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if jp != 0 {
		eN = eP
		cU = cU + eO
		goto c2
	}
	aH = eP
g:
	eQ = aH - j
c3:
	jq = *(*int32)(unsafe.Add(a, uint32(l)+156))
	bC = jk
	bD = eQ
	aI = jq
	goto a5
c0:
	eQ = 0
	goto c3
a6:
	eR = 0
	js = m.G1
	if js == 2 {
		goto c4
	}
	bF = j
	cV = bD
	cW = aI
	eS = eR
c5:
	jB = m.G1
	if jB == 2 {
		goto c6
	}
	eT = eR
c7:
	jI = m.G1
	if jI == 0 {
		goto c8
	}
	cX = eS
c9:
	jK = m.G1
	eU = 0
	if base.B2i32(jK == eU)|base.B2i32(eT == eU) != 0 {
		goto da
	}
	eV = bF
db:
	jN = m.G1
	if jN == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	jX = m.G1
	if jX == 1 {
		s = l
		t = bC
		u = bD
		v = F
		w = j
		x = aI
		y = B
		z = 11
		goto a
	}
	cY = eW
	goto a7
c4:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 16
	jw = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = *(*int32)(unsafe.Add(a, uint32(bE)))
	jy = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = jx
	cV = jy
	cW = jz
	eS = jA
	goto c5
dd:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = 0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cX
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	eW = 0
	goto J
c6:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	eT = jH
	goto c7
c8:
	jJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = jJ
	goto c9
da:
	m.StepsLeft = b - 1
	jL = Fn7526(m, cX, bF, cV, cW)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto dd
	}
	eV = jL
	goto db
dc:
	eW = eV
	goto J
a8:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)+256))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cY
	j0 = *(*int32)(unsafe.Add(a, _consts[13]))
	bH = j0
	bI = jZ
	bJ = B + 32
	goto a9
ba:
	m.StepsLeft = b - 1
	j2 = Fn8624(m, bI, bH, 2, bJ)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		s = l
		t = bH
		u = bI
		v = F
		w = bJ
		x = aI
		y = B
		z = 12
		goto a
	}
	cZ = j2
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+272)) = cZ
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+240)))
	eX = j5 | 4096
	*(*uint16)(unsafe.Add(a, uint32(l)+240)) = uint16(eX)
	eY = eX
	goto bd
be:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)+204))
	c0 = j7
	goto bf
bg:
	m.StepsLeft = b - 1
	j9 = Fn5867(m, c0, 108, 24)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		s = N
		t = c0
		u = aK
		v = O
		w = af
		x = aL
		y = ag
		z = 13
		goto a
	}
	D = j9
	goto bh
bi:
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(D+4))) = e6
	*(*int64)(unsafe.Add(a, uint32(D+12))) = e6
	*(*int32)(unsafe.Add(a, uint32(D+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = 27648
	kA = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = kB
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+208))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = eZ
	*(*int32)(unsafe.Add(a, uint32(N)+208)) = eZ + 1
	kc = *(*int32)(unsafe.Add(a, uint32(D)))
	kd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(D))) = kc&32767 | kd<<15
	goto bj
bk:
	m.G0 = R + 48
	m.StepsLeft = b
	return Q
}
func Fn1282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cC, cD, cE, cF, cG, C, cH, cI, cJ, cK, cL, cM, e, g, O int32
	var bo, P, Q, cN, cO, cP, cQ, cR, cS, cT, j, cU, R, cV, bp, bq int32
	var br, bs, x, bt, y, aP, cW, S, bu, aQ, aR, aS, cX, bv, cY, cZ int32
	var T, bw, c0, bx, c1, U, c2, by, bz, aT, V, z, f, c3, am, aU int32
	var aV, c4, bA, c5, c6, bB, c7, bC, c8, W, aW, i, D, X, c9, bD int32
	var Y, Z, da, db, dc, dd, de, df, E, dg, dh, di, dj, dk, dl, h int32
	var bE, d, bF, bG, bH, dm, dn, do, dp, dq, dr, ds, A, dt, l, aX int32
	var du, dv, dw, an, dx, ao, bI, bJ, aY, ap, aq, ar, aZ, w, dy, bK int32
	var bL, dz, dA, c, dB, dC, dD, dE, as, at, au, dF, dG, bM, dH, a0 int32
	var dI, dJ, dK, dL, av, aw, ax, dM, bN, dN, dO, a1, dP, dQ, dR, dS int32
	var ay, az, aA, dT, dU, dV, a2, dW, dX, dY, dZ, aB, aC, aD, d0, bO int32
	var d1, d2, aa, d3, bP, a3, a4, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var bQ, ed, ee, bR, ef, eg, eh, bS, ei, ej, ek, bT, el, em, bU, en int32
	var eo, ep, bV, n, eq, F, G, H, I, J, er, es, et, eu, ev, ew int32
	var K, ex, ey, ez, a5, eA, aE, eB, bW, bX, aF, aG, ab, eC, bY, eD int32
	var bZ, eE, eF, eG, eH, eI, b0, eJ, eK, ac, b1, eL, eM, eN, eO, eP int32
	var eQ, eR, b2, eS, eT, a6, eU, b3, eV, eW, b4, eX, eY, eZ, e0, e1 int32
	var e2, e3, b5, e4, e5, e6, b6, e7, b7, a7, e8, b8, b9, B, aH, e9 int32
	var ca, fa, fb, cb, fc, aI, aJ, fd, a8, fe, ff, fg, fh, fi, aK, fj int32
	var fk, fl, fm, aL, a9, cc, cd, fn, fo, fp, fq, fr, fs, ft, ce, fu int32
	var fv, fw, ba, bb, fx, cf, fy, fz, cg, fA, fB, fC, fD, fE, fF, fG int32
	var aM, fH, fI, fJ, ch, fK, o, fL, ci, fM, fN, bc, fO, cj, ck, cl int32
	var cm, cn, fP, co, cp, cq, cr, cs, ct, fQ, ad, ae, af, ag, ah, fR int32
	var fS, fT, L, ai, aj, ak, al, fU, fV, fW, bd, be, bf, bg, bh, fX int32
	var fY, aN, fZ, f0, f1, cu, bi, bj, bk, bl, bm, f2, f3, aO, f4, f5 int32
	var f6, cv, cw, bn, cx, cy, cz, f7, f8, f9, p, q, r, s, t, u int32
	var v, ga, gb, gc, gd, ge, gf, N, gg, gh, gi int32
	var gj, cA, gk, gl, gm, gn, cB int64
	_ = d8
	k = 0
	cC = m.G1
	if cC == 2 {
		goto l
	}
	e = l0
	g = l1
	O = k
	bo = k
	P = k
	Q = k
m:
	cN = m.G1
	if cN == 2 {
		goto n
	}
	j = k
o:
	cU = m.G1
	if cU != 0 {
		goto p
	}
	R = base.B2i32(e == 0)
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	x = O
	bt = R
	y = P
	aP = Q
s:
	cW = m.G1
	if cW == 0 {
		goto t
	}
	aR = bt
	aS = aP
u:
	cX = m.G1
	bv = 0
	if base.B2i32(cX == bv)|base.B2i32(j == bv) != 0 {
		goto v
	}
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	T = aR
	bw = aS
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	aT = x
	V = T
	z = y
	f = bw
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
	aV = aT
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	bB = aV
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	i = g
	D = bB
	X = V
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
	Y = X
	Z = z
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 2) != 0 {
		goto L
	}
	aE = D
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	aF = aE
	aG = Y
	ab = Z
O:
	eC = m.G1
	if aG != 0 {
		goto P
	}
	bY = 1
Q:
	if bY != 0 {
		goto R
	}
	a7 = aF
S:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	B = a7
	aH = aG
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	aI = aH
	aJ = ab
W:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
	o = aI
Y:
	fL = m.G1
	if fL == 0 {
		goto Z
	}
	cj = B
	ck = aJ
aa:
	cl = cj
	cm = o
	cn = ck
ab:
	fP = m.G1
	if fP == 0 {
		goto ac
	}
	cp = i
ad:
	cq = cp
	cr = cl
	cs = cm
	ct = cn
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	ad = cq
	ae = cr
	af = cs
	ag = ct
	ah = f
d:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(j == 5) != 0 {
		goto ag
	}
ah:
	fT = m.G1
	if fT == 0 {
		goto ai
	}
	L = ad
	ai = ae
	aj = af
	ak = ag
	al = ah
e:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
ak:
	fW = m.G1
	if fW == 0 {
		goto al
	}
	bd = L
	be = ai
	bf = aj
	bg = ak
	bh = al
am:
	fX = m.G1
	if fX == 0 {
		goto an
	}
	aN = e
ao:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(j == 7) != 0 {
		goto ap
	}
aq:
	f1 = m.G1
	if f1 == 0 {
		goto ar
	}
	cu = aN
	bi = bd
	bj = be
	bk = bf
	bl = bg
	bm = bh
as:
	f2 = m.G1
	if f2 == 0 {
		goto at
	}
	aO = cu
au:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(j == 8) != 0 {
		goto av
	}
aw:
	f6 = m.G1
	if f6 == 0 {
		goto ax
	}
	cv = aO
	cw = bi
	bn = bj
	cx = bk
	cy = bl
	cz = bm
ay:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(j == 9) != 0 {
		goto az
	}
aA:
	f9 = m.G1
	if f9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	cI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = cH
	g = cM
	O = cJ
	bo = cI
	P = cK
	Q = cL
	goto m
a:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = v
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = u
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 24
	m.StepsLeft = b
	return 0
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	j = cT
	goto o
p:
	R = bo
	goto q
r:
	if R != 0 {
		ad = g
		ae = O
		af = R
		ag = P
		ah = Q
		goto d
	}
	if e&3 != 0 {
		ad = g
		ae = O
		af = R
		ag = P
		ah = Q
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = base.B2i32(bp&31 != 12)
	if bp&31 != 12 {
		ad = g
		ae = O
		af = bq
		ag = P
		ah = Q
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = br & -2
	x = br
	bt = bq
	y = bs
	aP = bs
	goto s
t:
	S = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = base.B2i32(S == 17923448)
	if S == 17923448 {
		T = bu
		bw = S
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if aQ != 0 {
		S = aQ
		goto aC
	}
	aR = bu
	aS = aQ
	goto u
v:
	m.StepsLeft = b - 1
	Fn4018(m, y, 17923448)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		p = e
		q = g
		r = x
		s = aR
		t = y
		u = aS
		v = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bx = e + 20
	if x&1 == 0 {
		goto aD
	}
	U = bx
aE:
	if g == 0 {
		L = g
		ai = x
		aj = T
		ak = y
		al = U
		goto e
	}
	if g&3 != 0 {
		L = g
		ai = x
		aj = T
		ak = y
		al = U
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c2&31 != 12 {
		L = g
		ai = x
		aj = T
		ak = y
		al = U
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = by & -2
	aT = bz
	V = bz
	z = by
	f = U
	goto A
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	U = c1
	goto aE
B:
	am = aT
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 17923448 {
		bB = am
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if aU != 0 {
		am = aU
		goto aF
	}
	aV = aU
	goto C
D:
	m.StepsLeft = b - 1
	Fn4018(m, V, 17923448)
	a = m.M
	b = m.StepsLeft
	bA = 1
	c5 = m.G1
	if c5 == bA {
		p = e
		q = g
		r = aV
		s = V
		t = z
		u = f
		v = bA
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bC = g + 20
	if z&1 == 0 {
		goto aG
	}
	W = bC
aH:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	if aW&1 == 0 {
		bd = W
		be = aW
		bf = V
		bg = z
		bh = f
		goto am
	}
	i = W
	D = aW
	X = base.B2i32(W == f)
	goto I
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	W = c8
	goto aH
J:
	if X != 0 {
		cq = i
		cr = D
		cs = X
		ct = z
		goto ae
	}
	if D&64 != 0 {
		cu = e
		bi = i
		bj = D
		bk = X
		bl = z
		bm = f
		goto as
	}
	bD = 20
	Y = i + bD
	Z = f + bD
	goto K
L:
	db = m.G1
	if db == 2 {
		goto aI
	}
	h = Y
	bE = k
	d = Z
	bF = k
	bG = k
	bH = k
aJ:
	dm = m.G1
	if dm == 2 {
		goto aK
	}
	A = k
aL:
	dt = m.G1
	if dt == 0 {
		goto aM
	}
	l = bE
	aX = bH
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	ap = h
	aq = l
	ar = bF
	aZ = bG
	w = aX
aP:
	dy = m.G1
	bK = 0
	if base.B2i32(dy == bK)|base.B2i32(A == bK) != 0 {
		goto aQ
	}
	c = ap
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	as = aq
	at = ar
	au = aZ
aT:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(A == 1) != 0 {
		goto aU
	}
	a0 = as
aV:
	dI = m.G1
	if dI == 0 {
		goto aW
	}
	av = a0
	aw = at
	ax = au
aX:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(A == 2) != 0 {
		goto aY
	}
	a1 = av
aZ:
	dP = m.G1
	if dP == 0 {
		goto a0
	}
	ay = a1
	az = aw
	aA = ax
a1:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(A == 3) != 0 {
		goto a2
	}
	a2 = ay
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	aB = a2
	aC = az
	aD = aA
a5:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(A == 4) != 0 {
		goto a6
	}
	aa = aB
a7:
	d3 = m.G1
	if d3 == 0 {
		goto a8
	}
	a3 = aC
	a4 = aD
a9:
	d4 = m.G1
	if d4 == 0 {
		goto ba
	}
bb:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(A == 5) != 0 {
		goto bc
	}
bd:
	ea = m.G1
	if ea == 0 {
		a5 = -4
		goto f
	}
be:
	eb = m.G1
	if eb == 0 {
		goto bf
	}
	bV = aa
bg:
	n = bV
b:
	eq = m.G1
	if eq == 0 {
		a5 = n
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eA = m.G1
	if eA == 1 {
		p = e
		q = i
		r = D
		s = Y
		t = Z
		u = f
		v = 2
		goto a
	}
	aE = a5
	goto M
aI:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 24
	df = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	di = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h = dk
	bE = dl
	d = dg
	bF = dh
	bG = di
	bH = dj
	goto aJ
c:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = J
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = w
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 24
	a5 = 0
	goto f
aK:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	A = ds
	goto aL
aM:
	l = -2
	aX = base.B2i32(h == 0)
	goto aN
aO:
	if aX != 0 {
		n = l
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if dv == 0 {
		n = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if dw == 0 {
		n = l
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if an == 0 {
		n = l
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(an)))
	if dx != h {
		n = l
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bI = ao - 57
	switch bI {
	case 0, 12, 16, 34, 46, 56:
		aY = bI
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		n = l
		goto b
	default:
	}
	bJ = base.B2i32(ao == 666)
	if ao == 666 {
		aY = bJ
		goto h
	}
	if ao != 42 {
		n = l
		goto b
	}
	aY = bJ
h:
	if d == 0 {
		n = l
		goto b
	}
	gj = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = gj
	cA = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cA
	gk = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = gn
	cB = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cB
	ap = base.I32_wrap_i64(cA)
	aq = -4
	ar = base.I32_wrap_i64(cB)
	aZ = aY
	w = an
	goto aP
aQ:
	bL = 1
	m.StepsLeft = b - 1
	dz = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, bL, 5828)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bL {
		F = ap
		G = aq
		H = ar
		I = aZ
		J = 0
		goto c
	}
	c = dz
	goto aR
aS:
	if c == 0 {
		n = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	base.MemoryCopy(m, c, w, int32(5828))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	dC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	as = dE
	at = dC
	au = dD
	goto aT
aU:
	m.StepsLeft = b - 1
	dG = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, at, 2)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dH = m.G1
	if dH == bM {
		F = c
		G = as
		H = at
		I = au
		J = bM
		goto c
	}
	a0 = dG
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	av = dL
	aw = dJ
	ax = dK
	goto aX
aY:
	bN = 2
	m.StepsLeft = b - 1
	dN = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, aw, bN)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		F = c
		G = av
		H = aw
		I = ax
		J = bN
		goto c
	}
	a1 = dN
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ay = dS
	az = dQ
	aA = dR
	goto a1
a2:
	m.StepsLeft = b - 1
	dU = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, az, 2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		F = c
		G = ay
		H = az
		I = aA
		J = 3
		goto c
	}
	a2 = dU
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a2
	dX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = dZ
	aC = dX
	aD = dY
	goto a5
a6:
	bO = 4
	m.StepsLeft = b - 1
	d1 = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, aC, bO)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		F = c
		G = aB
		H = aC
		I = aD
		J = bO
		goto c
	}
	aa = d1
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	bP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a3 = bP
	a4 = base.B2i32(bP == 0)
	goto a9
ba:
	if a4 != 0 {
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d5 == 0 {
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d6 == 0 {
		goto g
	}
	if aa != 0 {
		goto be
	}
g:
	goto bb
bc:
	m.StepsLeft = b - 1
	d8 = Fn1231(m, d)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		F = c
		G = aa
		H = a3
		I = a4
		J = 5
		goto c
	}
	goto bd
bf:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = ec << 1
	if bQ != 0 {
		goto bh
	}
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = ee << 1
	if bR != 0 {
		goto bj
	}
bk:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bS = eh << 1
	if bS != 0 {
		goto bl
	}
bm:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	bT = ek << 2
	if bT != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+2864)) = c + 2684
	*(*int32)(unsafe.Add(a, uint32(c)+2852)) = c + 2440
	*(*int32)(unsafe.Add(a, uint32(c)+2840)) = c + 148
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = bU + en
	eo = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bU + (eo - ep)
	bV = 0
	goto bg
bh:
	ed = *(*int32)(unsafe.Add(a, uint32(w)+56))
	base.MemoryCopy(m, a3, ed, bQ)
	goto bi
bj:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eg = *(*int32)(unsafe.Add(a, uint32(w)+64))
	base.MemoryCopy(m, ef, eg, bR)
	goto bk
bl:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ej = *(*int32)(unsafe.Add(a, uint32(w)+68))
	base.MemoryCopy(m, ei, ej, bS)
	goto bm
bn:
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	em = *(*int32)(unsafe.Add(a, uint32(w)+8))
	base.MemoryCopy(m, el, em, bT)
	goto bo
N:
	if aE != 0 {
		cv = e
		cw = i
		bn = aE
		cx = Y
		cy = Z
		cz = f
		goto ay
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = 2
	aF = bX
	aG = base.B2i32(bW == bX)
	ab = bW
	goto O
P:
	bY = eC
	goto Q
R:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 3) != 0 {
		goto bp
	}
	b7 = aF
bq:
	a7 = b7
	goto S
bp:
	bZ = 0
	eE = m.G1
	if eE == 2 {
		goto br
	}
	ac = ab
	b1 = bZ
bs:
	eL = m.G1
	if eL == 2 {
		goto bt
	}
	b2 = bZ
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	a6 = b1
bw:
	eU = m.G1
	b3 = 0
	if base.B2i32(eU == b3)|base.B2i32(b2 == b3) != 0 {
		goto bx
	}
	b4 = ac
by:
	eX = m.G1
	if eX == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e7 = m.G1
	if e7 == 1 {
		p = e
		q = i
		r = aF
		s = aG
		t = ab
		u = f
		v = 3
		goto a
	}
	b7 = b6
	goto bq
br:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	eK = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ac = eJ
	b1 = eK
	goto bs
bA:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ac
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = a6
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	b6 = 0
	goto i
bt:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	b2 = eR
	goto bu
bv:
	m.StepsLeft = b - 1
	eT = Fn6056(m, ac)
	a = m.M
	b = m.StepsLeft
	a6 = eT
	goto bw
bx:
	m.StepsLeft = b - 1
	eV = Fn7556(m, a6, ac)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bA
	}
	b4 = eV
	goto by
bz:
	b6 = b4
	goto i
T:
	b8 = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = b9
	aH = base.B2i32(b9 == b8)
	goto U
V:
	if aH != 0 {
		cl = B
		cm = aH
		cn = ab
		goto ab
	}
	ca = B + 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fa&32 != 0 {
		goto bB
	}
	cb = ca
bC:
	fc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aI = fc
	aJ = cb
	goto W
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = fb
	goto bC
X:
	a8 = 0
	fe = m.G1
	if fe == 2 {
		goto bD
	}
	aL = aJ
	a9 = aI
	cc = a8
	cd = a8
bE:
	fn = m.G1
	if fn == 2 {
		goto bF
	}
	ce = a8
bG:
	fu = m.G1
	if fu == 0 {
		goto bH
	}
	ba = cc
	bb = cd
bI:
	fx = m.G1
	cf = 0
	if base.B2i32(fx == cf)|base.B2i32(ce == cf) != 0 {
		goto bJ
	}
	cg = aL
bK:
	fA = m.G1
	if fA == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fK = m.G1
	if fK == 1 {
		p = e
		q = i
		r = B
		s = aI
		t = aJ
		u = f
		v = 4
		goto a
	}
	o = ch
	goto Y
bD:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	fk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = fj
	a9 = fk
	cc = fm
	cd = fl
	goto bE
bM:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ba
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	ch = 0
	goto j
bF:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ce = ft
	goto bG
bH:
	fv = *(*int32)(unsafe.Add(a, _consts[16]))
	fw = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = fw
	bb = fv
	goto bI
bJ:
	m.StepsLeft = b - 1
	fy = Fn7526(m, ba, aL, a9, bb)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bM
	}
	cg = fy
	goto bK
bL:
	ch = cg
	goto j
Z:
	if o == 0 {
		goto k
	}
	if o&3 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	ci = o + 16
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if fM&32 != 0 {
		goto bN
	}
	bc = ci
bO:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bc + fO
	cj = o
	ck = bc
	goto aa
bN:
	fN = *(*int32)(unsafe.Add(a, uint32(ci)))
	bc = fN
	goto bO
ac:
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	cp = co
	goto ad
af:
	m.StepsLeft = b
	return e
ag:
	m.StepsLeft = b - 1
	Fn4019(m, e, 16848225)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		p = e
		q = ad
		r = ae
		s = af
		t = ag
		u = ah
		v = 5
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4019(m, L, 16848225)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		p = e
		q = L
		r = ai
		s = aj
		t = ak
		u = al
		v = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fY = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = fY
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3992(m, aN, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		p = aN
		q = bd
		r = be
		s = bf
		t = bg
		u = bh
		v = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	f3 = *(*int32)(unsafe.Add(a, _consts[18]))
	aO = f3
	goto au
av:
	m.StepsLeft = b - 1
	Fn3992(m, aO, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		p = aO
		q = bi
		r = bj
		s = bk
		t = bl
		u = bm
		v = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn1349(m, bn, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		p = cv
		q = cw
		r = bn
		s = cx
		t = cy
		u = cz
		v = 9
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dl, dm, dn, do, dp, B, dq, dr, ds, dt, du, dv, dw, f, q int32
	var r, bG, S, T, U, dx, dy, dz, dA, dB, dC, dD, t, dE, G, dF int32
	var dG, bH, bI, al, aU, H, dH, V, bJ, aV, aW, aX, dI, bK, dJ, dK int32
	var bL, W, dL, bM, dM, aY, bN, s, am, X, dN, an, dO, aZ, bO, dP int32
	var a0, ao, ap, aq, ar, dQ, a1, a2, dR, bP, dS, dT, dU, bQ, bR, dV int32
	var bS, bT, bU, bV, bW, as, at, a3, Y, Z, au, aa, a4, dW, av, dX int32
	var dY, dZ, d0, d1, I, d2, d3, d4, d5, d6, d7, bX, bY, u, bZ, aw int32
	var ab, d8, d9, ea, eb, ec, ed, ee, b0, ef, g, a5, eg, eh, ei, ac int32
	var ej, a6, ax, ek, el, b1, a7, c, J, em, b2, b3, en, b4, eo, ay int32
	var b5, ep, a8, az, eq, b6, er, es, b7, et, a9, eu, ev, ew, ex, b8 int32
	var ba, ey, b9, ez, ad, ca, eA, cb, d, cc, cd, ce, aA, cf, cg, ch int32
	var ci, cj, ck, cl, C, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, eB, cD, cE, cF, cG, aB, cH, cI, cJ, cK int32
	var cL, cM, cN, D, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, eC, bb, c4, c5, aC, eD, eE, eF, eG, c6, e, eH int32
	var eI, eJ, eK, eL, eM, eN, K, eO, eP, eQ, c7, eR, L, N, w, x int32
	var y, z, eS, eT, ae, af, eU, c8, c9, aD, aE, bc, eV, eW, eX, v int32
	var bd, da, eY, db, dc, O, E, P, eZ, e0, e1, ag, e2, e3, e4, e5 int32
	var e6, ah, e7, e8, e9, fa, fb, ai, Q, dd, de, be, fc, fd, fe, ff int32
	var fg, fh, fi, aF, fj, fk, df, fl, fm, bf, A, fn, aG, fo, dg, fp int32
	var fq, aH, fr, fs, aI, ft, fu, dh, fv, bg, fw, fx, fy, bh, bi, bj int32
	var fz, di, fA, fB, fC, bk, bl, bm, bn, bo, fD, fE, fF, fG, fH, fI int32
	var aj, fJ, fK, fL, fM, fN, fO, fP, fQ, bp, bq, aJ, br, fR, fS, aK int32
	var fT, fU, fV, dj, bs, bt, bu, bv, bw, bx, by, fW, fX, aL, fY, fZ int32
	var f0, dk, bz, bA, bB, bC, bD, bE, bF, f1, f2, aM, f3, f4, f5, ak int32
	var aN, aO, aP, aQ, aR, aS, aT, f6, f7, f8, h, i, j, k, l, n int32
	var o, p, f9, ga, gb, gc, gd, ge, F, gf, gg, gh int32
	_ = fA
	R = 0
	dl = m.G1
	if dl == 2 {
		goto l
	}
	f = l0
	q = l1
	r = l2
	bG = R
	S = R
	T = R
	U = R
m:
	dx = m.G1
	if dx == 2 {
		goto n
	}
	t = R
o:
	dE = m.G1
	if dE != 0 {
		goto p
	}
	G = base.B2i32(f == 0)
q:
	dF = m.G1
	if dF == 0 {
		goto r
	}
	al = G
	aU = S
	H = T
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	aW = aU
	aX = U
u:
	dI = m.G1
	bK = 0
	if base.B2i32(dI == bK)|base.B2i32(t == bK) != 0 {
		goto v
	}
w:
	dK = m.G1
	if dK == 0 {
		goto x
	}
	bL = aW
	W = aX
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	s = f
	am = al
	X = bL
A:
	dN = m.G1
	if dN == 0 {
		goto B
	}
	an = am
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	a0 = q
	ao = r
	ap = an
	aq = X
	ar = H
E:
	dQ = m.G1
	if dQ|a0 == 0 {
		goto F
	}
	a2 = a0
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
I:
	dT = m.G1
	if dT == 0 {
		goto J
	}
	bQ = a2
K:
	bR = bQ
L:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	bU = ap
	bV = aq
	bW = ar
N:
	as = s
	at = bR
	a3 = ao
	Y = bU
	Z = bV
	au = t
	aa = bW
	a4 = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(au == 2) != 0 {
		goto P
	}
	L = as
	N = a3
	w = Y
	x = Z
	y = au
	z = aa
Q:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	ae = at
	af = a4
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	aD = L
	aE = ae
	bc = N
U:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(y == 3) != 0 {
		goto V
	}
W:
	eX = m.G1
	if eX == 0 {
		goto X
	}
	v = aD
	bd = aE
	da = bc
Y:
	eY = m.G1
	if eY == 0 {
		goto Z
	}
	O = bd
	E = da
	P = af
aa:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(y == 4) != 0 {
		goto ab
	}
ac:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(y == 5) != 0 {
		goto ad
	}
ae:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(y == 6) != 0 {
		goto af
	}
ag:
	fP = m.G1
	if fP == 0 {
		goto ah
	}
	bp = v
	bq = O
	aJ = E
	br = P
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	aK = bp
ak:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(y == 7) != 0 {
		goto al
	}
am:
	fV = m.G1
	if fV == 0 {
		goto an
	}
	dj = aK
	bs = bq
	bt = aJ
	bu = w
	bv = x
	bw = y
	bx = z
	by = br
ao:
	fW = m.G1
	if fW == 0 {
		goto ap
	}
	aL = dj
aq:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bw == 8) != 0 {
		goto ar
	}
as:
	f0 = m.G1
	if f0 == 0 {
		goto at
	}
	dk = aL
	bz = bs
	bA = bt
	bB = bu
	bC = bv
	bD = bw
	bE = bx
	bF = by
au:
	f1 = m.G1
	if f1 == 0 {
		goto av
	}
	aM = dk
aw:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(bD == 9) != 0 {
		goto ax
	}
ay:
	f5 = m.G1
	if f5 == 0 {
		goto az
	}
	ak = aM
	aN = bz
	aO = bA
	aP = bB
	aQ = bC
	aR = bD
	aS = bE
	aT = bF
c:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(aR == 10) != 0 {
		goto aA
	}
aB:
	f8 = m.G1
	if f8 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 28
	dp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	du = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = dq
	q = dw
	r = dr
	bG = ds
	S = dt
	T = du
	U = dv
	goto m
b:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = p
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = o
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 28
	m.StepsLeft = b
	return 0
n:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	t = dD
	goto o
p:
	G = bG
	goto q
r:
	if G != 0 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	if f&3 != 0 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if dG&31 != 12 {
		ak = f
		aN = q
		aO = r
		aP = G
		aQ = S
		aR = t
		aS = T
		aT = U
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = bH & -2
	al = bI
	aU = bI
	H = bH
	goto s
t:
	V = aU
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = base.B2i32(V == 17923448)
	if V == 17923448 {
		bL = V
		W = bJ
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if aV != 0 {
		V = aV
		goto aD
	}
	aW = aV
	aX = bJ
	goto u
v:
	m.StepsLeft = b - 1
	Fn4018(m, al, 17923448)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		h = f
		i = q
		j = r
		k = al
		l = aW
		n = H
		o = aX
		p = 0
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bM = f + 20
	if H&1 == 0 {
		goto aE
	}
	aY = bM
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aY
	am = base.B2i32(bN&1 == 0)
	X = bN
	goto A
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(bM)))
	aY = dM
	goto aF
B:
	if am != 0 {
		dk = s
		bz = q
		bA = r
		bB = am
		bC = X
		bD = t
		bE = H
		bF = W
		goto au
	}
	an = X & 64
	goto C
D:
	if an != 0 {
		dj = s
		bs = q
		bt = r
		bu = an
		bv = X
		bw = t
		bx = H
		by = W
		goto ao
	}
	aZ = 2
	bO = 1
	dP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = base.B2i32(dP == aZ)
	ao = r >> (uint(bO) % 32)
	ap = q >> (uint(bO) % 32)
	aq = base.B2i32(r == aZ)
	ar = base.B2i32(q == aZ)
	goto E
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if a1 != 0 {
		bR = a1
		goto L
	}
	a2 = a1
	goto G
H:
	m.StepsLeft = b - 1
	Fn1359(m, s)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dS = m.G1
	if dS == bP {
		h = s
		i = a2
		j = ao
		k = ap
		l = aq
		n = ar
		o = W
		p = bP
		goto b
	}
	goto I
J:
	dU = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bQ = dU
	goto K
M:
	if ar != 0 {
		goto aG
	}
	bS = ap
aH:
	if aq != 0 {
		goto aI
	}
	bT = ao
aJ:
	bU = s + 20
	bV = bT
	bW = bS
	goto N
aG:
	bS = -1
	goto aH
aI:
	bT = 0
	goto aJ
P:
	av = 0
	dX = m.G1
	if dX == 2 {
		goto aK
	}
	bX = av
	bY = av
	u = Y
	bZ = av
	aw = aa
	ab = Z
aL:
	d8 = m.G1
	if d8 == 2 {
		goto aM
	}
	b0 = av
aN:
	ef = m.G1
	if ef == 0 {
		goto aO
	}
	g = bY
	a5 = bZ
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	b1 = bX
	a7 = g
	c = a5
	J = aw
aR:
	em = m.G1
	if em == 0 {
		goto aS
	}
	a8 = b1
	az = a7
aT:
	eq = m.G1
	b6 = 0
	if base.B2i32(eq == b6)|base.B2i32(b0 == b6) != 0 {
		goto aU
	}
	b7 = a8
aV:
	et = m.G1
	if et == 0 {
		goto aW
	}
	b8 = az
aX:
	ba = b8
e:
	ey = m.G1
	if ey == 0 {
		goto aY
	}
	c6 = ba
aZ:
	e = c6
a:
	eH = m.G1
	if eH == 0 {
		c7 = e
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eR = m.G1
	if eR == 1 {
		h = as
		i = at
		j = a3
		k = Y
		l = Z
		n = aa
		o = a4
		p = 2
		goto b
	}
	L = as
	N = c7
	w = Y
	x = Z
	y = au
	z = aa
	goto Q
aK:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bX = d7
	bY = d6
	u = d2
	bZ = d5
	aw = d3
	ab = d4
	goto aL
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a8
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	c7 = 0
	goto f
aM:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b0 = ee
	goto aN
aO:
	g = -2
	a5 = base.B2i32(u == 0)
	goto aP
aQ:
	if a5 != 0 {
		e = g
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if eh == 0 {
		e = g
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if ei == 0 {
		e = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if ac == 0 {
		e = g
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ej != u {
		e = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	switch a6 - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = g
		goto a
	default:
	}
	if a6 == 666 {
		goto g
	}
	if a6 != 42 {
		e = g
		goto a
	}
g:
	if 4 < uint32(ab) {
		e = g
		goto a
	}
	if aw == -1 {
		goto a1
	}
	ax = aw
a2:
	ek = base.B2i32(9 < uint32(ax))
	if 9 < uint32(ax) {
		e = g
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(ac)+136))
	b1 = ek
	a7 = base.B2i32(el != ab)
	c = ac
	J = ax
	goto aR
a1:
	ax = 6
	goto a2
aS:
	if a7 == 0 {
		goto a3
	}
a4:
	ay = -2
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ep = base.B2i32(b5 == ay)
	if b5 == ay {
		ba = ay
		goto e
	}
	a8 = ep
	az = ay
	goto aT
a3:
	b2 = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(J*b2)+uint32(_consts[19])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b4 = *(*int32)(unsafe.Add(a, uint32(en*b2)+uint32(_consts[19])))
	eo = base.B2i32(b3 == b4)
	if b3 == b4 {
		ba = eo
		goto e
	}
	goto a4
aU:
	m.StepsLeft = b - 1
	er = Fn1234(m, u, 5)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a0
	}
	b7 = er
	goto aV
aW:
	if b7 == -2 {
		e = az
		goto a
	}
	a9 = -5
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eu != 0 {
		e = a9
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ev-ew != 0-ex {
		e = a9
		goto a
	}
	b8 = a9
	goto aX
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if b9 != J {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ab
	c6 = 0
	goto aZ
a5:
	if b9 != 0 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	switch ez {
	case 0:
		goto h
	case 1:
		goto a7
	default:
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bb = eC<<1 - 2
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(bb+c4))) = uint16(c5)
	if bb == c5 {
		goto i
	}
	base.MemoryFill(m, c4, int32(0), bb)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = J
	aC = J * 12
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[21]))))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eD
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eE
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[23]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eF
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eG
	goto a6
a7:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ca = 1
	eA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cb = eA + ad<<(uint(ca)%32)
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cc = ad & 3
	if cc != 0 {
		goto a8
	}
	cj = ad
	ck = cb
a9:
	if 3 <= uint32(ad-ca) {
		goto ba
	}
bb:
	cC = 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cD = eB + d<<(uint(cC)%32)
	cE = d & 3
	if cE == 0 {
		goto bc
	}
	cF = cE
	cG = cD
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cG - 2
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cI = cH - d
	if uint32(cI) <= uint32(cH) {
		goto be
	}
	cJ = 0
bf:
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cJ)
	cK = cF - 1
	if cK != 0 {
		cF = cK
		cG = aB
		goto bd
	}
	cL = d & -4
	cM = aB
bg:
	if 3 <= uint32(d-cC) {
		goto bh
	}
bi:
	goto i
a8:
	cd = cc
	ce = cb
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = ce - 2
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	cg = cf - d
	if uint32(cg) <= uint32(cf) {
		goto bk
	}
	ch = 0
bl:
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(ch)
	ci = cd - 1
	if ci != 0 {
		cd = ci
		ce = aA
		goto bj
	}
	cj = ad & -4
	ck = aA
	goto a9
bk:
	ch = cg
	goto bl
ba:
	cl = cj
	C = ck - 8
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	cn = cm - d
	if uint32(cn) <= uint32(cm) {
		goto bn
	}
	co = 0
bo:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(co)
	cp = C + 6
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = cq - d
	if uint32(cr) <= uint32(cq) {
		goto bp
	}
	cs = 0
bq:
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(cs)
	ct = C + 4
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	cv = cu - d
	if uint32(cv) <= uint32(cu) {
		goto br
	}
	cw = 0
bs:
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(cw)
	cx = C + 2
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	cz = cy - d
	if uint32(cz) <= uint32(cy) {
		goto bt
	}
	cA = 0
bu:
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(cA)
	cB = cl - 4
	if cB != 0 {
		cl = cB
		C = C - 8
		goto bm
	}
	goto bb
bn:
	co = cn
	goto bo
bp:
	cs = cr
	goto bq
br:
	cw = cv
	goto bs
bt:
	cA = cz
	goto bu
bc:
	cL = d
	cM = cD
	goto bg
be:
	cJ = cI
	goto bf
bh:
	cN = cL
	D = cM - 8
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cP = cO - d
	if uint32(cP) <= uint32(cO) {
		goto bw
	}
	cQ = 0
bx:
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cQ)
	cR = D + 6
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	cT = cS - d
	if uint32(cT) <= uint32(cS) {
		goto by
	}
	cU = 0
bz:
	*(*uint16)(unsafe.Add(a, uint32(cR))) = uint16(cU)
	cV = D + 4
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	cX = cW - d
	if uint32(cX) <= uint32(cW) {
		goto bA
	}
	cY = 0
bB:
	*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(cY)
	cZ = D + 2
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	c1 = c0 - d
	if uint32(c1) <= uint32(c0) {
		goto bC
	}
	c2 = 0
bD:
	*(*uint16)(unsafe.Add(a, uint32(cZ))) = uint16(c2)
	c3 = cN - 4
	if c3 != 0 {
		cN = c3
		D = D - 8
		goto bv
	}
	goto bi
bw:
	cQ = cP
	goto bx
by:
	cU = cT
	goto bz
bA:
	cY = cX
	goto bB
bC:
	c2 = c1
	goto bD
R:
	eT = *(*int32)(unsafe.Add(a, uint32(L)+36))
	ae = at - eT
	af = base.B2i32(N == -5)
	goto S
T:
	if af != 0 {
		v = L
		bd = ae
		da = N
		goto Y
	}
	if N != 0 {
		bp = L
		bq = ae
		aJ = N
		br = af
		goto ai
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	aD = c8
	aE = c9 + ae
	bc = c9
	goto U
V:
	m.StepsLeft = b - 1
	Fn7560(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = aD
		i = aE
		j = bc
		k = w
		l = x
		n = z
		o = af
		p = 3
		goto b
	}
	goto W
X:
	m.StepsLeft = b
	return 2
Z:
	db = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	O = dc + bd
	E = db
	P = dc
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7560(m, E, O)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 4
		goto b
	}
	goto ac
ad:
	ag = 0
	e2 = m.G1
	if e2 == 2 {
		goto bE
	}
	ai = 16920460
	Q = ag
	dd = ag
	de = ag
	be = ag
bF:
	fc = m.G1
	if fc == 2 {
		goto bG
	}
	aF = ag
bH:
	fj = m.G1
	if fj == 0 {
		goto bI
	}
	bf = dd
	A = de
bJ:
	fn = m.G1
	if fn == 0 {
		goto bK
	}
	aG = bf
bL:
	fo = m.G1
	dg = 0
	if base.B2i32(fo == dg)|base.B2i32(aF == dg) != 0 {
		goto bM
	}
	aH = aG
bN:
	fr = m.G1
	if fr == 0 {
		goto bO
	}
	aI = be
bP:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aF == 1) != 0 {
		goto bQ
	}
	bg = Q
bR:
	fw = m.G1
	if fw == 0 {
		goto bS
	}
	bh = ai
	bi = bg
	bj = aH
bT:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aF == 2) != 0 {
		goto bU
	}
j:
	fC = m.G1
	if fC == 0 {
		goto bV
	}
k:
	fM = m.G1
	if fM == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 5
		goto b
	}
	goto ae
bE:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = e7
	Q = fb
	dd = e8
	de = e9
	be = fa
	goto bF
d:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bo
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bn
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	goto k
bG:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aF = fi
	goto bH
bI:
	fk = m.G0
	df = fk - 16
	m.G0 = df
	m.StepsLeft = b - 1
	fl = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bf = base.B2i32(fm&-3 == 0)
	A = df
	goto bJ
bK:
	if bf != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	aG = A + 8
	goto bL
bM:
	m.StepsLeft = b - 1
	fp = Fn8829(m, aG)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bk = ai
		bl = Q
		bm = aG
		bn = be
		bo = 0
		goto d
	}
	aH = fp
	goto bN
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aI = fs
	goto bP
bQ:
	m.StepsLeft = b - 1
	fu = Fn3999(m, 0, aH, aI, ai, Q)
	a = m.M
	b = m.StepsLeft
	dh = 1
	fv = m.G1
	if fv == dh {
		bk = ai
		bl = Q
		bm = aH
		bn = aI
		bo = dh
		goto d
	}
	bg = fu
	goto bR
bS:
	fx = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bg
	fy = *(*int32)(unsafe.Add(a, _consts[26]))
	bh = fx
	bi = fy
	bj = A + 12
	goto bT
bU:
	di = 1
	m.StepsLeft = b - 1
	fA = Fn8711(m, bh, bi, di, bj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == di {
		bk = bh
		bl = bi
		bm = bj
		bn = aI
		bo = 2
		goto d
	}
	goto j
bV:
	m.G0 = A + 16
	goto k
af:
	m.StepsLeft = b - 1
	Fn1359(m, v)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = v
		i = O
		j = E
		k = w
		l = x
		n = z
		o = P
		p = 6
		goto b
	}
	goto ag
ah:
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	as = v
	at = fQ
	a3 = E
	Y = w
	Z = x
	au = y
	aa = z
	a4 = P
	goto O
aj:
	fS = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	aK = fS
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1349(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = aK
		i = bq
		j = aJ
		k = w
		l = x
		n = z
		o = br
		p = 7
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	fX = *(*int32)(unsafe.Add(a, _consts[18]))
	aL = fX
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3992(m, aL, 16802571, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		h = aL
		i = bs
		j = bt
		k = bu
		l = bv
		n = bx
		o = by
		p = 8
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	f2 = *(*int32)(unsafe.Add(a, _consts[17]))
	aM = f2
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3992(m, aM, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		h = aM
		i = bz
		j = bA
		k = bB
		l = bC
		n = bE
		o = bF
		p = 9
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn4019(m, ak, 16848225)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		h = ak
		i = aN
		j = aO
		k = aP
		l = aQ
		n = aS
		o = aT
		p = 10
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c8, c9, da, db, dc, J, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, c, e, h, d, Y, b7, Z, aa, b8, v, dn, do, dp, dq, dr int32
	var ds, dt, f, du, dv, b9, aC, g, dw, ca, cb, dx, cc, cd, aD, F int32
	var bd, dy, ab, ce, be, bf, bg, dz, cf, dA, dB, G, cg, dC, ch, aE int32
	var dD, Q, dE, dF, ci, cj, dG, aF, z, dH, dI, ck, cl, cm, dJ, bh int32
	var ac, dK, cn, dL, dM, co, dN, bi, dO, aG, dP, dQ, ad, dR, dS, dT int32
	var I, dU, dV, ae, dW, cp, dX, dY, dZ, bj, d0, af, d1, d2, aH, d3 int32
	var d4, d5, D, d6, d7, cq, aI, d8, d9, bk, cr, bl, ea, aJ, bm, eb int32
	var ec, bn, cs, bo, ed, ct, cu, cv, bp, ee, aK, cw, cx, cy, cz, cA int32
	var bq, br, bs, bt, ef, eg, aL, eh, ei, ej, cB, L, bu, bv, bw, ek int32
	var el, cC, ag, aM, em, cD, bx, en, cE, cF, aN, aO, eo, ep, eq, cG int32
	var cH, by, bz, bA, N, er, es, cI, ah, aP, et, cJ, bB, eu, cK, cL int32
	var aQ, aR, ev, ew, ex, R, ai, aj, ak, al, am, an, ey, ez, eA, cM int32
	var bC, bD, bE, bF, bG, bH, eB, eC, aS, eD, eE, eF, bI, aT, bJ, bK int32
	var bL, bM, bN, eG, eH, eI, aU, ao, S, T, U, V, W, eJ, eK, ap int32
	var eL, aV, eM, eN, eO, eP, eQ, aW, eR, eS, eT, eU, P, cN, cO, cP int32
	var eV, eW, eX, eY, eZ, e0, e1, cQ, e2, e3, bO, cR, aq, e4, e5, bP int32
	var aX, bQ, bR, e6, cS, e7, e8, aY, e9, cT, fa, fb, bS, fc, fd, fe int32
	var ff, fg, fh, aZ, fi, fj, fk, cU, fl, a0, fm, fn, fo, fp, ar, as int32
	var at, au, av, aw, ax, fq, fr, fs, A, ay, w, x, a1, E, B, u int32
	var y, H, ft, cV, C, a2, fu, fv, a3, fw, bT, fx, fy, cW, bU, fz int32
	var az, fA, cX, fB, fC, fD, bV, fE, bW, fF, fG, a4, fH, fI, fJ, bX int32
	var fK, cY, a5, fL, cZ, fM, fN, fO, a6, fP, c0, fQ, aA, fR, c1, fS int32
	var fT, fU, bY, fV, bZ, fW, fX, a7, fY, fZ, f0, a8, f1, f2, f3, f4 int32
	var aB, f5, c2, f6, f7, f8, b0, f9, b1, ga, gb, a9, gc, gd, ge, b2 int32
	var gf, c3, b3, X, gg, gh, gi, ba, gj, gk, gl, b4, b5, gm, gn, bb int32
	var bc, gp, gq, gr, c4, c5, c6, c7, gs, gt, b6, gu, gv, gw, i, j int32
	var k, l, n, o, p, q, r, s, t, gx, gy, gz, gA, gB, gC, K int32
	var gD, gE, gF int32
	O = 0
	c8 = m.G1
	if c8 == 2 {
		goto q
	}
	c = l0
	e = l1
	h = l2
	d = l3
	Y = O
	b7 = O
	Z = O
	aa = O
	b8 = O
	v = O
r:
	dn = m.G1
	if dn == 2 {
		goto s
	}
	f = O
t:
	du = m.G1
	if du == 0 {
		goto u
	}
	aC = b7
	g = b8
v:
	dw = m.G1
	if dw == 0 {
		goto w
	}
	aD = aC
	F = Z
	bd = aa
x:
	dy = m.G1
	if dy == 0 {
		goto y
	}
	bf = Y
	bg = bd
z:
	dz = m.G1
	cf = 0
	if base.B2i32(dz == cf)|base.B2i32(f == cf) != 0 {
		goto A
	}
B:
	dB = m.G1
	if dB == 0 {
		goto C
	}
	G = bf
	cg = bg
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	aF = aD
	z = cg
F:
	dH = m.G1
	if dH == 0 {
		goto G
	}
	bh = aF
	ac = F
H:
	dK = m.G1
	if ac != 0 {
		goto I
	}
	cn = 1
J:
	if cn != 0 {
		goto K
	}
	aG = ac
L:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	ad = bh
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	I = G
P:
	dU = m.G1
	if dU == 0 {
		goto Q
	}
	ae = aG
R:
	dW = m.G1
	if ae != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	af = ae
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	aH = ad
X:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	D = v
Z:
	d6 = m.G1
	if d6 == 0 {
		goto aa
	}
	ct = I
	cu = aH
	cv = af
	bp = D
ab:
	ee = m.G1
	if ee == 0 {
		goto ac
	}
	cy = ct
	cz = cu
	cA = cv
ad:
	bq = cy
	br = cz
	bs = cA
	bt = bp
ae:
	ef = m.G1
	if ef == 0 {
		goto af
	}
	aL = c
ag:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
ai:
	ej = m.G1
	if ej == 0 {
		goto aj
	}
	cB = aL
	L = bq
	bu = br
	bv = bs
	bw = bt
ak:
	ek = m.G1
	if ek == 0 {
		goto al
	}
	aN = cB
	aO = e
am:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
ao:
	eq = m.G1
	if eq == 0 {
		goto ap
	}
	cG = aN
	cH = aO
	by = L
	bz = bu
	bA = bv
	N = bw
aq:
	er = m.G1
	if er == 0 {
		goto ar
	}
	aQ = cG
	aR = cH
as:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
au:
	ex = m.G1
	if ex == 0 {
		goto av
	}
	R = aQ
	ai = aR
	aj = by
	ak = bz
	al = bA
	am = z
	an = N
e:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
ax:
	eA = m.G1
	if eA == 0 {
		goto ay
	}
	cM = R
	bC = ai
	bD = aj
	bE = ak
	bF = al
	bG = am
	bH = an
az:
	eB = m.G1
	if eB == 0 {
		goto aA
	}
	aS = cM
aB:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	eF = m.G1
	if eF == 0 {
		goto aE
	}
	bI = aS
	aT = bC
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
aF:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 10) != 0 {
		goto aG
	}
aH:
	eI = m.G1
	if eI == 0 {
		goto aI
	}
	aU = bI
	ao = aT
	S = bJ
	T = bK
	U = bL
	V = bM
	W = bN
f:
	eJ = m.G1
	if eJ == 0 {
		goto aJ
	}
	ap = aU
aK:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 11) != 0 {
		goto aL
	}
	a0 = ao
aM:
	fm = m.G1
	if fm == 0 {
		goto aN
	}
aO:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 12) != 0 {
		goto aP
	}
aQ:
	fp = m.G1
	if fp == 0 {
		goto aR
	}
	ar = ap
	as = a0
	at = S
	au = T
	av = U
	aw = V
	ax = W
g:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
aT:
	fs = m.G1
	if fs == 0 {
		goto aU
	}
	A = ar
	ay = as
	w = h
	x = d
	a1 = at
	E = au
	B = av
	u = aw
	y = g
	H = ax
h:
	ft = m.G1
	if ft == 0 {
		goto aV
	}
	C = ay
	a2 = a1
aW:
	fu = m.G1
	if fu == 0 {
		goto aX
	}
	a3 = a2
aY:
	fw = m.G1
	if fw == 0 {
		goto aZ
	}
	bT = a3
a0:
	fx = m.G1
	if fx == 0 {
		goto a1
	}
	az = bT
a2:
	fA = m.G1
	if az != 0 {
		goto a3
	}
	cX = 1
a4:
	if cX != 0 {
		goto a5
	}
	bW = az
a6:
	fF = m.G1
	if fF == 0 {
		goto a7
	}
	a4 = bW
a8:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 15) != 0 {
		goto a9
	}
	bX = a4
ba:
	fK = m.G1
	if fK != 0 {
		goto bb
	}
	cY = base.B2i32(bX&-3 != 0)
bc:
	a5 = cY
k:
	fL = m.G1
	if fL == 0 {
		goto bd
	}
be:
	cZ = a5
bf:
	fM = m.G1
	if fM == 0 {
		goto bg
	}
	a6 = cZ
bh:
	fP = m.G1
	if fP == 0 {
		goto bi
	}
	aA = a6
bj:
	fR = m.G1
	if aA != 0 {
		goto bk
	}
	c1 = 1
bl:
	if c1 != 0 {
		goto bm
	}
	bZ = aA
bn:
	fW = m.G1
	if fW == 0 {
		goto bo
	}
	a7 = bZ
bp:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 17) != 0 {
		goto bq
	}
	a8 = a7
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	aB = a8
bt:
	f5 = m.G1
	if aB != 0 {
		goto bu
	}
	c2 = 1
bv:
	if c2 != 0 {
		goto bw
	}
	b1 = aB
bx:
	ga = m.G1
	if ga == 0 {
		goto by
	}
	a9 = b1
bz:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 19) != 0 {
		goto bA
	}
	b2 = x
bB:
	gf = m.G1
	if gf != 0 {
		goto bC
	}
	c3 = base.B2i32(b2&-3 != 0)
bD:
	b3 = a9
	X = c3
bE:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 20) != 0 {
		goto bF
	}
bG:
	gi = m.G1
	if gi != 0 {
		goto bH
	}
	ba = u + 8
bI:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 21) != 0 {
		goto bJ
	}
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	b4 = X
	b5 = ba
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bb = A
	bc = C
bO:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 22) != 0 {
		goto bP
	}
bQ:
	gr = m.G1
	if gr == 0 {
		goto bR
	}
	c4 = bb
	c5 = bc
	c6 = b4
	c7 = b5
bS:
	gs = m.G1
	if gs == 0 {
		goto bT
	}
	b6 = c4
bU:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 23) != 0 {
		goto bV
	}
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 40
	dc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	de = *(*int32)(unsafe.Add(a, uint32(J)+8))
	df = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+20))
	di = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(J)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = dd
	e = dm
	h = de
	d = df
	Y = dg
	b7 = dh
	Z = di
	aa = dj
	b8 = dk
	v = dl
	goto r
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = t
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = s
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 40
	m.StepsLeft = b
	return 0
s:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	f = dt
	goto t
u:
	dv = m.G0
	b9 = dv + -64
	m.G0 = b9
	aC = base.B2i32(c == 0)
	g = b9
	goto v
w:
	if aC != 0 {
		R = c
		ai = e
		aj = Y
		ak = aC
		al = Z
		am = aa
		an = v
		goto e
	}
	ca = c & 3
	if ca != 0 {
		R = c
		ai = e
		aj = Y
		ak = ca
		al = Z
		am = aa
		an = v
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(cb&31 != 12)
	if cb&31 != 12 {
		R = c
		ai = e
		aj = Y
		ak = dx
		al = Z
		am = aa
		an = v
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = cc & -2
	aD = cd
	F = cc
	bd = cd
	goto x
y:
	ab = bd
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = base.B2i32(ab == 17923860)
	if ab == 17923860 {
		G = ce
		cg = ab
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if be != 0 {
		ab = be
		goto bY
	}
	bf = ce
	bg = be
	goto z
A:
	m.StepsLeft = b - 1
	Fn4018(m, aD, 17923860)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = e
		k = h
		l = d
		n = bf
		o = aD
		p = F
		q = bg
		r = g
		s = v
		t = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ch = c + 20
	if F&1 == 0 {
		goto bZ
	}
	Q = ch
b0:
	dE = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		bI = c
		aT = e
		bJ = G
		bK = dE
		bL = F
		bM = Q
		bN = v
		goto aF
	}
	dF = base.B2i32(h == 0)
	if h == 0 {
		aU = c
		ao = e
		S = G
		T = dF
		U = F
		V = Q
		W = v
		goto f
	}
	ci = h & 3
	if ci != 0 {
		aU = c
		ao = e
		S = G
		T = ci
		U = F
		V = Q
		W = v
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	dG = base.B2i32(cj&30 != 2)
	if cj&30 != 2 {
		aU = c
		ao = e
		S = G
		T = dG
		U = F
		V = Q
		W = v
		goto f
	}
	aF = base.B2i32(d == 2)
	z = Q
	goto F
bZ:
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	dD = base.B2i32(aE == 0)
	if aE == 0 {
		cM = c
		bC = e
		bD = G
		bE = dD
		bF = F
		bG = aE
		bH = v
		goto az
	}
	Q = aE
	goto b0
G:
	if aF != 0 {
		ct = G
		cu = aF
		cv = F
		bp = v
		goto ab
	}
	dI = base.B2i32(d == 0)
	if d == 0 {
		ar = c
		as = e
		at = G
		au = dI
		av = F
		aw = z
		ax = v
		goto g
	}
	ck = d & 3
	if ck != 0 {
		ar = c
		as = e
		at = G
		au = ck
		av = F
		aw = z
		ax = v
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = base.B2i32(cl&31 != 8)
	if cl&31 != 8 {
		ar = c
		as = e
		at = G
		au = cm
		av = F
		aw = z
		ax = v
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[27]))
	bh = cm
	ac = dJ
	goto H
I:
	cn = dK
	goto J
K:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 1) != 0 {
		goto b1
	}
	bi = ac
b2:
	dO = m.G1
	if dO == 0 {
		goto b3
	}
b4:
	aG = bi
	goto L
b1:
	m.StepsLeft = b - 1
	dM = Fn7938(m, 16828705, 6)
	a = m.M
	b = m.StepsLeft
	co = 1
	dN = m.G1
	if dN == co {
		i = c
		j = e
		k = h
		l = d
		n = G
		o = bh
		p = ac
		q = z
		r = g
		s = v
		t = co
		goto a
	}
	bi = dM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[27])) = bi
	goto b4
M:
	m.StepsLeft = b - 1
	dQ = Fn7944(m, aG)
	a = m.M
	b = m.StepsLeft
	ad = dQ
	goto N
O:
	m.StepsLeft = b - 1
	dS = Fn4759(m, d, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = c
		j = e
		k = h
		l = d
		n = G
		o = ad
		p = aG
		q = z
		r = g
		s = v
		t = 2
		goto a
	}
	I = dS
	goto P
Q:
	dV = *(*int32)(unsafe.Add(a, _consts[28]))
	ae = dV
	goto R
S:
	cp = dW
	goto T
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 3) != 0 {
		goto b5
	}
	bj = ae
b6:
	d0 = m.G1
	if d0 == 0 {
		goto b7
	}
b8:
	af = bj
	goto V
b5:
	m.StepsLeft = b - 1
	dY = Fn7938(m, 16828646, 8)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = c
		j = e
		k = h
		l = d
		n = I
		o = ad
		p = ae
		q = z
		r = g
		s = v
		t = 3
		goto a
	}
	bj = dY
	goto b6
b7:
	*(*int32)(unsafe.Add(a, _consts[28])) = bj
	goto b8
W:
	m.StepsLeft = b - 1
	d2 = Fn7944(m, af)
	a = m.M
	b = m.StepsLeft
	aH = d2
	goto X
Y:
	m.StepsLeft = b - 1
	d4 = Fn4759(m, d, aH)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		i = c
		j = e
		k = h
		l = d
		n = I
		o = aH
		p = af
		q = z
		r = g
		s = v
		t = 4
		goto a
	}
	D = d4
	goto Z
aa:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cq = d7 & 8
	if cq != 0 {
		bq = I
		br = cq
		bs = af
		bt = D
		goto ae
	}
	aI = 2
	if I != aI {
		goto b9
	}
	aJ = aI
ca:
	bm = base.B2i32(D == 2)
	if D == 2 {
		A = c
		ay = e
		w = h
		x = d
		a1 = bm
		E = aI
		B = aJ
		u = z
		y = g
		H = D
		goto h
	}
	if D == 0 {
		goto i
	}
	if D&3 != 0 {
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if eb&31 != 12 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bn = ec & -2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == 18073440 {
		bo = 6
		goto cc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bn+52)))
	if cs != 0 {
		bn = cs
		goto cb
	}
i:
	bo = 0
cc:
	ed = base.B2i32(bo == 0)
	if bo == 0 {
		cG = c
		cH = e
		by = bm
		bz = ed
		bA = aJ
		N = D
		goto aq
	}
	A = c
	ay = e
	w = h
	x = d
	a1 = bm
	E = D
	B = aJ
	u = z
	y = g
	H = D
	goto h
b9:
	if I == 0 {
		goto j
	}
	if I&3 != 0 {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d8&31 != 12 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	bk = d9 & -2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 18073440 {
		bl = 6
		goto ce
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bk+52)))
	if cr != 0 {
		bk = cr
		goto cd
	}
j:
	bl = 0
ce:
	ea = base.B2i32(bl == 0)
	if bl == 0 {
		cB = c
		L = I
		bu = aI
		bv = ea
		bw = D
		goto ak
	}
	aJ = I
	goto ca
ac:
	aK = 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cx = base.B2i32(cw&8 == 0)
	if cw&8 == 0 {
		A = c
		ay = e
		w = h
		x = d
		a1 = cx
		E = aK
		B = aK
		u = z
		y = g
		H = bp
		goto h
	}
	cy = cx
	cz = aK
	cA = aK
	goto ad
af:
	eg = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = eg
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3992(m, aL, 16778636, 0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		i = aL
		j = e
		k = h
		l = d
		n = bq
		o = br
		p = bs
		q = z
		r = g
		s = bt
		t = 5
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	el = *(*int32)(unsafe.Add(a, _consts[5]))
	if L == 0 {
		goto l
	}
	if L&3 != 0 {
		goto l
	}
	ag = L + 4
b:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aM == 0 {
		goto cf
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if em&8220 != 0 {
		goto cg
	}
	cE = aM
ch:
	cF = cE
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cF
	aN = el
	aO = g + 48
	goto am
l:
	switch L {
	case 0:
		ag = 18723972
		goto b
	default:
	case 2:
		goto cj
	case 6:
		goto ck
	}
	if L&1 != 0 {
		goto cl
	}
	cC = 18725468
cm:
	ag = cC
	goto b
ck:
	ag = 18723968
	goto b
cj:
	ag = 18723964
	goto b
cl:
	cC = 18723900
	goto cm
cf:
	cF = 0
	goto ci
cg:
	cD = aM
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if en&8220 != 0 {
		cD = bx
		goto cn
	}
	cE = bx
	goto ch
an:
	m.StepsLeft = b - 1
	Fn3992(m, aN, 16969293, aO)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aN
		j = aO
		k = h
		l = d
		n = L
		o = bu
		p = bv
		q = z
		r = g
		s = bw
		t = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	if N == 0 {
		goto m
	}
	if N&3 != 0 {
		goto m
	}
	ah = N + 4
c:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aP == 0 {
		goto co
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if et&8220 != 0 {
		goto cp
	}
	cK = aP
cq:
	cL = cK
cr:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cL
	aQ = es
	aR = g + 32
	goto as
m:
	switch N {
	case 0:
		ah = 18723972
		goto c
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if N&1 != 0 {
		goto cu
	}
	cI = 18725468
cv:
	ah = cI
	goto c
ct:
	ah = 18723968
	goto c
cs:
	ah = 18723964
	goto c
cu:
	cI = 18723900
	goto cv
co:
	cL = 0
	goto cr
cp:
	cJ = aP
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if eu&8220 != 0 {
		cJ = bB
		goto cw
	}
	cK = bB
	goto cq
at:
	m.StepsLeft = b - 1
	Fn3992(m, aQ, 16969293, aR)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = aQ
		j = aR
		k = h
		l = d
		n = by
		o = bz
		p = bA
		q = z
		r = g
		s = N
		t = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn4019(m, R, 16778620)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = R
		j = ai
		k = h
		l = d
		n = aj
		o = ak
		p = al
		q = am
		r = g
		s = an
		t = 8
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eC = *(*int32)(unsafe.Add(a, _consts[30]))
	aS = eC
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3992(m, aS, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		i = aS
		j = bC
		k = h
		l = d
		n = bD
		o = bE
		p = bF
		q = bG
		r = g
		s = bH
		t = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn3995(m, aT, 21)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		i = bI
		j = aT
		k = h
		l = d
		n = bJ
		o = bK
		p = bL
		q = bM
		r = g
		s = bN
		t = 10
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eK = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = eK
	goto aK
aL:
	aV = 0
	eM = m.G1
	if eM == 2 {
		goto cx
	}
	P = h
	cN = aV
	cO = aV
	cP = aV
cy:
	eV = m.G1
	if eV == 2 {
		goto cz
	}
	cQ = aV
cA:
	e2 = m.G1
	if e2 == 0 {
		goto cB
	}
	bP = P
	aX = cN
	bQ = cO
	bR = cP
cC:
	e6 = m.G1
	cS = 0
	if base.B2i32(e6 == cS)|base.B2i32(cQ == cS) != 0 {
		goto cD
	}
	aY = aX
cE:
	e9 = m.G1
	if e9 == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		i = ap
		j = ao
		k = h
		l = d
		n = S
		o = T
		p = U
		q = V
		r = g
		s = W
		t = 11
		goto a
	}
	a0 = cU
	goto aM
cx:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	eS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	P = eR
	cN = eS
	cO = eU
	cP = eT
	goto cy
cG:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	cU = 0
	goto n
cz:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cQ = e1
	goto cA
cB:
	e3 = m.G0
	bO = e3 - 16
	m.G0 = bO
	if P == 0 {
		goto o
	}
	if P&3 != 0 {
		goto o
	}
	aq = P + 4
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	e5 = Fn6055(m, e4)
	a = m.M
	b = m.StepsLeft
	bP = 0
	aX = e5
	bQ = bO + 15
	bR = bO
	goto cC
o:
	switch P {
	case 0:
		aq = 18723972
		goto d
	default:
	case 2:
		goto cH
	case 6:
		goto cI
	}
	if P&1 != 0 {
		goto cJ
	}
	cR = 18725468
cK:
	aq = cR
	goto d
cI:
	aq = 18723968
	goto d
cH:
	aq = 18723964
	goto d
cJ:
	cR = 18723900
	goto cK
cD:
	m.StepsLeft = b - 1
	e7 = Fn8429(m, aX, bQ, 4643)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto cG
	}
	aY = e7
	goto cE
cF:
	if aY == 2 {
		bS = bP
		goto p
	}
	cT = aY + 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if fa&32 == 0 {
		bS = cT
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cT)))
	bS = fb
p:
	m.G0 = bR + 16
	cU = bS
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3992(m, ap, 16953360, g)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		i = ap
		j = a0
		k = h
		l = d
		n = S
		o = T
		p = U
		q = V
		r = g
		s = W
		t = 12
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn3995(m, d, 8)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = ar
		j = as
		k = h
		l = d
		n = at
		o = au
		p = av
		q = aw
		r = g
		s = ax
		t = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cV = ay >> 1
	C = cV
	a2 = base.B2i32(uint32(cV-128) <= 4294967039)
	goto aW
aX:
	if a2 != 0 {
		b4 = x
		b5 = a2
		goto bM
	}
	fv = *(*int32)(unsafe.Add(a, _consts[31]))
	a3 = base.B2i32(fv != w)
	goto aY
aZ:
	if a3 != 0 {
		cZ = a3
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	bT = base.B2i32(x != 2)
	goto a0
a1:
	if bT == 0 {
		goto cL
	}
	cW = -3
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+13)) = uint8(base.B2i32(B&cW != bU))
	if x&cW == bU {
		a5 = bU
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, _consts[32]))
	az = fz
	goto a2
cL:
	fy = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+13)) = uint8(fy)
	a5 = 0
	goto k
a3:
	cX = fA
	goto a4
a5:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 14) != 0 {
		goto cM
	}
	bV = az
cN:
	fE = m.G1
	if fE == 0 {
		goto cO
	}
cP:
	bW = bV
	goto a6
cM:
	m.StepsLeft = b - 1
	fC = Fn7938(m, 16859177, 25)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = A
		j = C
		k = w
		l = x
		n = az
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 14
		goto a
	}
	bV = fC
	goto cN
cO:
	*(*int32)(unsafe.Add(a, _consts[32])) = bV
	goto cP
a7:
	m.StepsLeft = b - 1
	fG = Fn7944(m, bW)
	a = m.M
	b = m.StepsLeft
	a4 = fG
	goto a8
a9:
	m.StepsLeft = b - 1
	fI = Fn4759(m, x, a4)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a4
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 15
		goto a
	}
	bX = fI
	goto ba
bb:
	cY = bX
	goto bc
bd:
	*(*uint8)(unsafe.Add(a, uint32(u)+14)) = uint8(a5)
	goto be
bg:
	fN = *(*int32)(unsafe.Add(a, _consts[33]))
	if w == fN {
		goto cQ
	}
cR:
	a6 = x & -3
	goto bh
cQ:
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fO)
	goto cR
bi:
	c0 = 0
	if a6 == c0 {
		b3 = a6
		X = c0
		goto bE
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[34]))
	aA = fQ
	goto bj
bk:
	c1 = fR
	goto bl
bm:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 16) != 0 {
		goto cS
	}
	bY = aA
cT:
	fV = m.G1
	if fV == 0 {
		goto cU
	}
cV:
	bZ = bY
	goto bn
cS:
	m.StepsLeft = b - 1
	fT = Fn7938(m, 16843766, 27)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = A
		j = C
		k = w
		l = x
		n = aA
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 16
		goto a
	}
	bY = fT
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[34])) = bY
	goto cV
bo:
	m.StepsLeft = b - 1
	fX = Fn7944(m, bZ)
	a = m.M
	b = m.StepsLeft
	a7 = fX
	goto bp
bq:
	m.StepsLeft = b - 1
	fZ = Fn4759(m, x, a7)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a7
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 17
		goto a
	}
	a8 = fZ
	goto br
bs:
	if a8&-3 != 0 {
		goto cW
	}
cX:
	f4 = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = f4
	goto bt
cW:
	f2 = *(*int32)(unsafe.Add(a, _consts[33]))
	if f2 != w {
		c4 = A
		c5 = C
		c6 = x
		c7 = a8
		goto bS
	}
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(f3)
	goto cX
bu:
	c2 = f5
	goto bv
bw:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 18) != 0 {
		goto cY
	}
	b0 = aB
cZ:
	f9 = m.G1
	if f9 == 0 {
		goto c0
	}
c1:
	b1 = b0
	goto bx
cY:
	m.StepsLeft = b - 1
	f7 = Fn7938(m, 16866147, 9)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = A
		j = C
		k = w
		l = x
		n = aB
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 18
		goto a
	}
	b0 = f7
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[35])) = b0
	goto c1
by:
	m.StepsLeft = b - 1
	gb = Fn7944(m, b1)
	a = m.M
	b = m.StepsLeft
	a9 = gb
	goto bz
bA:
	m.StepsLeft = b - 1
	gd = Fn4759(m, x, a9)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		i = A
		j = C
		k = w
		l = x
		n = a9
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 19
		goto a
	}
	b2 = gd
	goto bB
bC:
	c3 = b2
	goto bD
bF:
	m.StepsLeft = b - 1
	Fn1470(m, A, u, w, C, X, B)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		i = A
		j = C
		k = w
		l = X
		n = b3
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 20
		goto a
	}
	goto bG
bH:
	ba = b3
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn1554(m, A, ba, w, C, X, E)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = A
		j = C
		k = w
		l = X
		n = ba
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 21
		goto a
	}
	goto bK
bL:
	m.G0 = y - -64
	m.StepsLeft = b
	return 2
bN:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = C
	gn = *(*int32)(unsafe.Add(a, _consts[36]))
	bb = gn
	bc = y + 16
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn3992(m, bb, 16977293, bc)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		i = bb
		j = bc
		k = w
		l = b4
		n = b5
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 22
		goto a
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	gt = *(*int32)(unsafe.Add(a, _consts[30]))
	b6 = gt
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3992(m, b6, 16803368, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		i = b6
		j = c5
		k = w
		l = c6
		n = c7
		o = E
		p = B
		q = u
		r = y
		s = H
		t = 23
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fe, ff, fg, fh, fi, z, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, c, e, bF, d, G, cY, cZ, X, x, w, ft, fu, fv, fw, fx int32
	var fy, fz, f, fA, c0, at, aO, Y, ah, fB, c1, bG, fC, fD, fE, fF int32
	var fG, c2, fH, fI, aP, c3, fJ, fK, fL, fM, fN, fO, fP, c4, fQ, c5 int32
	var Z, c6, fR, fS, fT, c7, fU, fV, bH, fW, c8, fX, fY, fZ, f0, f1 int32
	var f2, f3, c9, f4, f5, f6, da, f7, db, f8, aQ, f9, bI, ga, gb, gc int32
	var gd, ge, dc, gf, gg, aR, dd, gh, gi, gj, gk, gl, gm, gn, de, gp int32
	var df, aa, dg, gq, gr, gs, dh, gt, gu, bJ, gv, di, gw, gx, gy, gz int32
	var gA, gB, gC, dj, gD, gE, gF, dk, dl, gG, dm, gH, ai, gI, gJ, dn int32
	var do, aS, bK, ab, gK, au, dp, bL, bM, bN, gL, gM, gN, dq, aj, gO int32
	var dr, gP, aT, bO, bP, g, gQ, aU, gR, gS, gT, gU, gV, bQ, gW, gX int32
	var gY, H, av, ds, gZ, g0, g1, g2, g3, g4, g5, bR, g6, ak, g7, g8 int32
	var dt, du, dv, aV, aW, g9, bS, dw, ha, dx, hb, hc, hd, dy, he, dz int32
	var aX, aY, hf, dA, hg, hh, dB, dC, dD, hi, hj, hk, hl, hm, hn, bT int32
	var ho, hp, hq, dE, hr, h, hs, aZ, ht, hu, hv, hw, hx, bU, hy, hz int32
	var hA, I, aw, dF, hB, hC, hD, hE, hF, hG, hH, bV, hI, al, hJ, hK int32
	var dG, dH, dI, a0, a1, hL, bW, dJ, hM, dK, hN, hO, hP, dL, hQ, dM int32
	var a2, a3, hR, dN, hS, hT, dO, dP, dQ, hU, hV, hW, hX, hY, hZ, bX int32
	var h0, h1, h2, dR, h3, J, h4, h5, a4, h6, am, a5, h7, bY, h8, h9 int32
	var ia, ib, ic, bZ, id, ie, ig, a6, dS, dT, ih, ii, ij, ik, il, im int32
	var in, dU, io, dV, a7, ac, ip, dW, b0, b1, b2, iq, dX, ir, is, a8 int32
	var it, iu, dY, dZ, d0, iv, d1, iw, d2, ix, iy, iz, iA, iB, iC, b3 int32
	var iD, iE, iF, d3, iG, C, iH, iI, ax, a9, iJ, b4, iK, iL, iM, iN int32
	var iO, b5, iP, iQ, iR, ba, d4, d5, iS, iT, iU, iV, iW, iX, iY, d6 int32
	var iZ, d7, bb, ad, i0, d8, b6, b7, b8, i1, d9, i2, i3, bc, i4, i5 int32
	var ea, eb, ec, i6, ed, i7, ee, i8, i9, ja, jb, jc, jd, b9, je, jf int32
	var jg, ef, jh, K, ji, jj, jk, jl, jm, jn, L, jo, jp, jq, jr, js int32
	var jt, ju, v, eg, u, ca, A, cb, cc, jv, jw, jx, jy, jz, jA, jB int32
	var D, jC, jD, ay, eh, jE, ei, ej, ek, jF, el, jG, jH, jI, bd, jJ int32
	var be, jK, em, bf, jL, cd, an, en, eo, ep, eq, ce, er, es, et, cf int32
	var eu, ev, jM, az, cg, ew, ch, ex, ci, ae, ao, jN, jO, ey, jP, i int32
	var jQ, jR, jS, ez, jT, jU, cj, ap, jV, jW, jX, af, jY, jZ, j0, N int32
	var j1, eA, aA, j2, j3, j4, eB, j5, j6, j7, bg, j8, j9, bh, ka, kb int32
	var kc, ck, kd, ke, eC, kf, kg, eD, eE, eF, eG, cl, kh, ki, cm, kj int32
	var kk, eH, kl, cn, km, kn, O, P, Q, R, S, T, U, ko, kp, kq int32
	var kr, ks, kt, V, ku, kv, kw, aB, kx, aC, ky, ag, kz, aq, kA, kB int32
	var kC, kD, bi, kE, co, cp, kF, kG, bj, kH, eI, cq, bk, kI, kJ, ar int32
	var kK, aD, kL, kM, kN, kO, kP, cr, kQ, kR, kS, as, eJ, eK, kT, kU int32
	var kV, kW, kX, kY, kZ, cs, k0, k1, eL, aE, E, ct, k2, eM, eN, eO int32
	var k3, bl, bm, k4, eP, k5, k6, k7, eQ, k8, k9, aF, bn, la, lb, lc int32
	var ld, eR, bo, le, eS, lf, lg, lh, li, lj, lk, cu, ll, lm, ln, eT int32
	var lo, bp, lp, lq, eU, eV, eW, eX, lr, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, ls, lt, lu, bq, br, bs, bt, bu, bv, bw, bx, lv, lw, lx, ly int32
	var lz, lA, lB, lC, by, lD, lE, lF, lG, lH, lI, lJ, cv, lK, eY, lL int32
	var lM, bz, lN, lO, eZ, lP, e0, lQ, e1, e2, lR, lS, lT, lU, lV, e3 int32
	var lW, lX, lY, lZ, l5, e4, l6, bA, l7, l8, l9, e5, cw, cx, cy, cz int32
	var cA, cB, cC, cD, ma, mb, bB, mc, md, me, e6, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, mf, mg, bC, mh, mi, mj, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, mk, ml, mm, mn, mo, mp, mq, mr, bD, ms, mt, mu, mv, mw int32
	var mx, my, cV, mz, e7, mA, mB, bE, mC, mD, e8, mE, e9, mF, fa, fb int32
	var mG, mH, mI, mJ, mK, fc, mL, mM, mN, mO, mP, fd, mQ, cW, mR, mS int32
	var mT, j, k, l, n, o, p, q, r, s, t, mU, mV, mW, mX, mY int32
	var mZ, B, m0, m1, m2 int32
	var m3, cX, F, W int64
	_, _ = ke, kf
	y = 0
	fe = m.G1
	if fe == 2 {
		goto F
	}
	c = l0
	e = l1
	bF = l2
	d = l3
	G = l4
	cY = y
	cZ = y
	X = y
	x = y
	w = y
G:
	ft = m.G1
	if ft == 2 {
		goto H
	}
	f = y
I:
	fA = m.G1
	if fA == 0 {
		goto J
	}
	aO = bF
	Y = cY
	ah = cZ
K:
	fB = m.G1
	c1 = 0
	if base.B2i32(fB == c1)|base.B2i32(f == c1) != 0 {
		goto L
	}
	db = aO
M:
	f8 = m.G1
	if f8 != 0 {
		goto N
	}
	aQ = ah + 8
O:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	dm = aQ
Q:
	gH = m.G1
	if gH != 0 {
		goto R
	}
	ai = base.B2i32(c == 0)
S:
	gI = m.G1
	if gI == 0 {
		goto T
	}
	aS = ai
	bK = G
	ab = Y
U:
	gK = m.G1
	if gK == 0 {
		goto V
	}
	bM = bK
	bN = X
W:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	gN = m.G1
	if gN == 0 {
		goto Z
	}
	dq = bM
	aj = bN
aa:
	gO = m.G1
	if gO == 0 {
		goto ab
	}
	bP = aS
	g = dq
ac:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	h = bP
ae:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	J = ab
ag:
	h4 = m.G1
	if h4 == 0 {
		goto ah
	}
	am = aj
	a5 = x
ai:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	C = a5
ak:
	iH = m.G1
	if iH == 0 {
		goto al
	}
	ax = J
	a9 = w
am:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 6) != 0 {
		goto an
	}
	K = a9
ao:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	aC = ax
aq:
	ky = m.G1
	if ky != 0 {
		goto ar
	}
	ag = base.B2i32(aC == 0)
as:
	kz = m.G1
	if kz == 0 {
		goto at
	}
	aq = aC
au:
	kA = m.G1
	if kA == 0 {
		goto av
	}
aw:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
f:
	kD = m.G1
	if kD == 0 {
		goto ay
	}
	bi = e
az:
	kE = m.G1
	if kE == 0 {
		goto aA
	}
	cp = bi
aB:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	bj = cp
l:
	kH = m.G1
	if kH == 0 {
		goto aE
	}
	cq = bj
	bk = aq
aF:
	kI = m.G1
	if kI == 0 {
		goto aG
	}
	ar = g
aH:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(f == 10) != 0 {
		goto aI
	}
	bp = cq
aJ:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(f == 11) != 0 {
		goto aK
	}
aL:
	eU = bp
	eV = d
	eW = ar
	eX = bk
aM:
	lr = m.G1
	if lr == 0 {
		goto aN
	}
	aG = eU
	aH = h
	aI = eV
	aJ = eW
	aK = eX
	aL = ag
	aM = C
	aN = K
g:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
aP:
	lu = m.G1
	if lu == 0 {
		goto aQ
	}
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
aR:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
	bA = c
aT:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	l9 = m.G1
	if l9 == 0 {
		goto aW
	}
	e5 = bA
	cw = bq
	cx = br
	cy = bs
	cz = bt
	cA = bu
	cB = bv
	cC = bw
	cD = bx
aX:
	ma = m.G1
	if ma == 0 {
		goto aY
	}
	bB = e5
aZ:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(f == 15) != 0 {
		goto a0
	}
a1:
	me = m.G1
	if me == 0 {
		goto a2
	}
	e6 = bB
	cE = cw
	cF = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
a3:
	mf = m.G1
	if mf == 0 {
		goto a4
	}
	bC = e6
a5:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(f == 16) != 0 {
		goto a6
	}
a7:
	mj = m.G1
	if mj == 0 {
		goto a8
	}
	cM = bC
	cN = cE
	cO = cF
	cP = cG
	cQ = cH
	cR = cI
	cS = cJ
	cT = cK
	cU = cL
a9:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(f == 17) != 0 {
		goto ba
	}
	cW = cM
bb:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(f == 18) != 0 {
		goto bc
	}
bd:
	mT = m.G1
	if mT == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 40
	fi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(z)))
	fk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = fj
	e = fs
	bF = fk
	d = fl
	G = fm
	cY = fn
	cZ = fo
	X = fp
	x = fq
	w = fr
	goto G
a:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = t
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 40
	m.StepsLeft = b
	return 0
H:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto I
J:
	c0 = m.G0
	at = c0 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bF
	aO = at + 12
	Y = c0
	ah = at
	goto K
L:
	bG = 0
	fC = m.G1
	if fC == 2 {
		goto bf
	}
	aP = aO
	c3 = bG
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	c4 = bG
bi:
	fQ = m.G1
	if fQ == 0 {
		goto bj
	}
	Z = c3
	c6 = bG
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
bm:
	fT = m.G1
	c7 = 0
	if base.B2i32(fT == c7)|base.B2i32(c4 == c7) != 0 {
		goto bn
	}
	bH = Z
bo:
	fW = m.G1
	if fW == 0 {
		goto bp
	}
bq:
	c8 = bH
br:
	fX = m.G1
	if fX == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f7 = m.G1
	if f7 == 1 {
		j = c
		k = e
		l = aO
		n = d
		o = G
		p = Y
		q = X
		r = x
		s = w
		t = 0
		goto a
	}
	db = da
	goto M
bf:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(c2)))
	fI = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aP = fH
	c3 = fI
	goto bg
bt:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aP
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = Z
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 8
	da = 0
	goto m
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	c4 = fP
	goto bi
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	Z = c5
	c6 = base.B2i32(c5 == 0)
	goto bk
bl:
	if c6 != 0 {
		goto n
	}
	if Z&3 != 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fS&31 == 5 {
		c8 = Z
		goto br
	}
n:
	goto bm
bn:
	m.StepsLeft = b - 1
	fU = Fn6093(m, Z, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bt
	}
	bH = fU
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH
	goto bq
bs:
	da = c8
	goto m
N:
	aQ = db
	goto O
P:
	bI = 0
	ga = m.G1
	if ga == 2 {
		goto bu
	}
	aR = aQ
	dd = bI
bv:
	gh = m.G1
	if gh == 2 {
		goto bw
	}
	de = bI
bx:
	gp = m.G1
	if gp == 0 {
		goto by
	}
	aa = dd
	dg = bI
bz:
	gq = m.G1
	if gq == 0 {
		goto bA
	}
bB:
	gs = m.G1
	dh = 0
	if base.B2i32(gs == dh)|base.B2i32(de == dh) != 0 {
		goto bC
	}
	bJ = aa
bD:
	gv = m.G1
	if gv == 0 {
		goto bE
	}
bF:
	di = bJ
bG:
	gw = m.G1
	if gw == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = 1
	gG = m.G1
	if gG == dl {
		j = c
		k = e
		l = aQ
		n = d
		o = G
		p = Y
		q = X
		r = x
		s = w
		t = dl
		goto a
	}
	dm = dk
	goto Q
bu:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(dc)))
	gg = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aR = gf
	dd = gg
	goto bv
bI:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aR
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = aa
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	dk = 0
	goto o
bw:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	de = gn
	goto bx
by:
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	aa = df
	dg = base.B2i32(df == 0)
	goto bz
bA:
	if dg != 0 {
		goto p
	}
	if aa&3 != 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gr&31 == 5 {
		di = aa
		goto bG
	}
p:
	goto bB
bC:
	m.StepsLeft = b - 1
	gt = Fn6093(m, aa, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bI
	}
	bJ = gt
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bJ
	goto bF
bH:
	dk = di
	goto o
R:
	ai = dm
	goto S
T:
	if ai != 0 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	if c&3 != 0 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gJ&31 != 12 {
		aG = e
		aH = ai
		aI = d
		aJ = G
		aK = Y
		aL = X
		aM = x
		aN = w
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = dn & -2
	aS = dn
	bK = do
	ab = do
	goto U
V:
	au = bK
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = base.B2i32(au == 17924052)
	if au == 17924052 {
		dq = au
		aj = dp
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(au)+52))
	if bL != 0 {
		au = bL
		goto bJ
	}
	bM = bL
	bN = dp
	goto W
X:
	m.StepsLeft = b - 1
	Fn4018(m, ab, 17924052)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		j = c
		k = e
		l = aS
		n = d
		o = bM
		p = ab
		q = bN
		r = x
		s = w
		t = 2
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dr = c + 20
	if aS&1 == 0 {
		goto bK
	}
	aT = dr
bL:
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bO != 0 {
		bq = e
		br = bO
		bs = d
		bt = aT
		bu = ab
		bv = aj
		bw = x
		bx = w
		goto aR
	}
	bP = bO
	g = aT
	goto ac
bK:
	gP = *(*int32)(unsafe.Add(a, uint32(dr)))
	aT = gP
	goto bL
ad:
	aU = 0
	gR = m.G1
	if gR == 2 {
		goto bM
	}
	H = e
	av = aU
	ds = aU
bN:
	gZ = m.G1
	if gZ == 2 {
		goto bO
	}
	bR = aU
bP:
	g6 = m.G1
	if g6 != 0 {
		goto bQ
	}
	ak = base.B2i32(H == 0)
bR:
	g7 = m.G1
	if g7 == 0 {
		goto bS
	}
	dv = aU
	aV = av
	aW = ak
bT:
	g9 = m.G1
	if g9 == 0 {
		goto bU
	}
bV:
	ha = m.G1
	dx = 0
	if base.B2i32(ha == dx)|base.B2i32(bR == dx) != 0 {
		goto bW
	}
bX:
	hc = m.G1
	if hc == 0 {
		goto bY
	}
bZ:
	hd = m.G1
	if hd == 0 {
		goto b0
	}
	aX = aV
	aY = aW
h:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(bR == 1) != 0 {
		goto b1
	}
b2:
	hh = m.G1
	if hh == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hr = m.G1
	if hr == 1 {
		j = c
		k = e
		l = bP
		n = d
		o = g
		p = ab
		q = aj
		r = x
		s = w
		t = 3
		goto a
	}
	h = dE
	goto ae
bM:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	gX = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	H = gW
	av = gY
	ds = gX
	goto bN
r:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = dD
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = H
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = dB
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	dE = 0
	goto q
bO:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bR = g5
	goto bP
bQ:
	ak = ds
	goto bR
bS:
	if ak != 0 {
		aX = av
		aY = ak
		goto h
	}
	if H&3 != 0 {
		aX = av
		aY = ak
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if g8&31 != 12 {
		aX = av
		aY = ak
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(H)+16))
	du = dt & -2
	dv = du
	aV = dt
	aW = du
	goto bT
bU:
	bS = dv
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 17924116 {
		goto bZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	if dw != 0 {
		bS = dw
		goto b4
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4018(m, aW, 17924116)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		dB = aV
		dC = aW
		dD = 0
		goto r
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	dy = H + 20
	if aV&1 != 0 {
		goto b5
	}
	he = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = he
b6:
	dE = dz
	goto q
b5:
	dz = dy
	goto b6
b1:
	m.StepsLeft = b - 1
	Fn4019(m, H, 16873642)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hg = m.G1
	if hg == dA {
		dB = aX
		dC = aY
		dD = dA
		goto r
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aZ = 0
	ht = m.G1
	if ht == 2 {
		goto b7
	}
	I = d
	aw = aZ
	dF = aZ
b8:
	hB = m.G1
	if hB == 2 {
		goto b9
	}
	bV = aZ
ca:
	hI = m.G1
	if hI != 0 {
		goto cb
	}
	al = base.B2i32(I == 0)
cc:
	hJ = m.G1
	if hJ == 0 {
		goto cd
	}
	dI = aZ
	a0 = aw
	a1 = al
ce:
	hL = m.G1
	if hL == 0 {
		goto cf
	}
cg:
	hM = m.G1
	dK = 0
	if base.B2i32(hM == dK)|base.B2i32(bV == dK) != 0 {
		goto ch
	}
ci:
	hO = m.G1
	if hO == 0 {
		goto cj
	}
ck:
	hP = m.G1
	if hP == 0 {
		goto cl
	}
	a2 = a0
	a3 = a1
i:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bV == 1) != 0 {
		goto cm
	}
cn:
	hT = m.G1
	if hT == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h3 = m.G1
	if h3 == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ab
		q = aj
		r = x
		s = w
		t = 4
		goto a
	}
	J = dR
	goto ag
b7:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 12
	hx = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(bU)))
	hz = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	I = hy
	aw = hA
	dF = hz
	goto b8
t:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dQ
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dO
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 12
	dR = 0
	goto s
b9:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bV = hH
	goto ca
cb:
	al = dF
	goto cc
cd:
	if al != 0 {
		a2 = aw
		a3 = al
		goto i
	}
	if I&3 != 0 {
		a2 = aw
		a3 = al
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(I)))
	if hK&31 != 12 {
		a2 = aw
		a3 = al
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dH = dG & -2
	dI = dH
	a0 = dG
	a1 = dH
	goto ce
cf:
	bW = dI
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 17924116 {
		goto ck
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	if dJ != 0 {
		bW = dJ
		goto cp
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4018(m, a1, 17924116)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		dO = a0
		dP = a1
		dQ = 0
		goto t
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	dL = I + 20
	if a0&1 != 0 {
		goto cq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = hQ
cr:
	dR = dM
	goto s
cq:
	dM = dL
	goto cr
cm:
	m.StepsLeft = b - 1
	Fn4019(m, I, 16873642)
	a = m.M
	b = m.StepsLeft
	dN = 1
	hS = m.G1
	if hS == dN {
		dO = a2
		dP = a3
		dQ = dN
		goto t
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	h5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if h5 == 0 {
		e5 = c
		cw = e
		cx = h
		cy = d
		cz = g
		cA = J
		cB = aj
		cC = x
		cD = w
		goto aX
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 == 0 {
		e6 = c
		cE = e
		cF = h
		cG = d
		cH = g
		cI = J
		cJ = a4
		cK = x
		cL = w
		goto a3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if h6 != 0 {
		cM = c
		cN = e
		cO = h
		cP = d
		cQ = g
		cR = J
		cS = a4
		cT = x
		cU = w
		goto a9
	}
	am = a4
	a5 = ah + 12
	goto ai
aj:
	bY = 0
	h8 = m.G1
	if h8 == 2 {
		goto cs
	}
	a6 = a5
	dS = bY
	dT = bY
ct:
	ih = m.G1
	if ih == 2 {
		goto cu
	}
	dU = bY
cv:
	io = m.G1
	if io == 0 {
		goto cw
	}
	a7 = dS
	ac = dT
cx:
	ip = m.G1
	if ip == 0 {
		goto cy
	}
	b2 = a7
cz:
	iq = m.G1
	dX = 0
	if base.B2i32(iq == dX)|base.B2i32(dU == dX) != 0 {
		goto cA
	}
	a8 = ac
cB:
	it = m.G1
	if it == 0 {
		goto cC
	}
	dY = b2
cD:
	dZ = dY
	d0 = a8
cE:
	iv = m.G1
	if iv == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iG = m.G1
	if iG == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = J
		q = am
		r = a5
		s = w
		t = 5
		goto a
	}
	C = d3
	goto ak
cs:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	a6 = id
	dS = ig
	dT = ie
	goto ct
cG:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = a6
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	d3 = 0
	goto u
cu:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	dU = in
	goto cv
cw:
	dV = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = base.B2i32(dV == 0)
	ac = dV
	goto cx
cy:
	if a7 != 0 {
		b1 = a7
		goto v
	}
	dW = ac & 3
	if dW != 0 {
		b1 = dW
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b0&31 == 5 {
		dZ = b0
		d0 = ac
		goto cE
	}
	b1 = b0
v:
	b2 = b1
	goto cz
cA:
	m.StepsLeft = b - 1
	ir = Fn6093(m, ac, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cG
	}
	a8 = ir
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8
	iu = *(*int32)(unsafe.Add(a, uint32(a8)))
	dY = iu
	goto cD
cF:
	d1 = d0 + 16
	if dZ&8192 != 0 {
		goto cH
	}
	d2 = d1
cI:
	d3 = d2
	goto u
cH:
	iw = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = iw
	goto cI
al:
	iI = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = iI
	a9 = ah + 8
	goto am
an:
	b4 = 0
	iK = m.G1
	if iK == 2 {
		goto cJ
	}
	ba = a9
	d4 = b4
	d5 = b4
cK:
	iS = m.G1
	if iS == 2 {
		goto cL
	}
	d6 = b4
cM:
	iZ = m.G1
	if iZ == 0 {
		goto cN
	}
	bb = d4
	ad = d5
cO:
	i0 = m.G1
	if i0 == 0 {
		goto cP
	}
	b8 = bb
cQ:
	i1 = m.G1
	d9 = 0
	if base.B2i32(i1 == d9)|base.B2i32(d6 == d9) != 0 {
		goto cR
	}
	bc = ad
cS:
	i4 = m.G1
	if i4 == 0 {
		goto cT
	}
	ea = b8
cU:
	eb = ea
	ec = bc
cV:
	i6 = m.G1
	if i6 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jh = m.G1
	if jh == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ax
		q = am
		r = C
		s = a9
		t = 6
		goto a
	}
	K = ef
	goto ao
cJ:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(b5)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ba = iP
	d4 = iR
	d5 = iQ
	goto cK
cX:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ba
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 12
	ef = 0
	goto w
cL:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	d6 = iY
	goto cM
cN:
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = base.B2i32(d7 == 0)
	ad = d7
	goto cO
cP:
	if bb != 0 {
		b7 = bb
		goto x
	}
	d8 = ad & 3
	if d8 != 0 {
		b7 = d8
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b6&31 == 5 {
		eb = b6
		ec = ad
		goto cV
	}
	b7 = b6
x:
	b8 = b7
	goto cQ
cR:
	m.StepsLeft = b - 1
	i2 = Fn6093(m, ad, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cX
	}
	bc = i2
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc
	i5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	ea = i5
	goto cU
cW:
	ed = ec + 16
	if eb&8192 != 0 {
		goto cY
	}
	ee = ed
cZ:
	ef = ee
	goto w
cY:
	i7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = i7
	goto cZ
ap:
	jj = m.G1
	if jj == 2 {
		goto c0
	}
	v = am
	eg = y
	u = C
	ca = y
	A = ax
	cb = y
	cc = K
	cX = 0
c1:
	jv = m.G1
	if jv == 2 {
		goto c2
	}
	D = y
c3:
	jC = m.G1
	jD = m.G1
	if jD != 0 {
		goto c4
	}
	ay = base.B2i32(v != A)
c5:
	if ay != 0 {
		goto c6
	}
	eh = 1
c7:
	if eh != 0 {
		goto c8
	}
c9:
	jH = m.G1
	if jH == 0 {
		goto da
	}
	ci = ay
	ae = ca
	ao = cb
	F = cX
db:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(D == 1) != 0 {
		goto dc
	}
	i = ci
dd:
	jQ = m.G1
	if jQ == 0 {
		goto de
	}
df:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(D == 2) != 0 {
		goto dg
	}
dh:
	ez = 0
	jT = m.G1
	if jT == ez {
		aB = ez
		goto c
	}
di:
	jU = m.G1
	if jU == 0 {
		goto dj
	}
	ap = ao
dk:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(D == 3) != 0 {
		goto dl
	}
	af = ae
dm:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(D == 4) != 0 {
		goto dn
	}
	N = u
do:
	j1 = m.G1
	if j1 == 0 {
		goto dp
	}
	aA = A
dq:
	j2 = m.G1
	if j2 == 0 {
		goto dr
	}
ds:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(D == 5) != 0 {
		goto dt
	}
j:
	j6 = m.G1
	if j6 == 0 {
		goto du
	}
	bg = v
dv:
	j8 = m.G1
	if j8 == 0 {
		goto dw
	}
	bh = bg
dx:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(D == 6) != 0 {
		goto dy
	}
	ck = bh
dz:
	kd = m.G1
	if kd == 0 {
		goto dA
	}
	eE = ck
	eF = N
dB:
	eG = eE
	cl = eF
dC:
	kh = m.G1
	if kh == 0 {
		goto dD
	}
	cm = eG
dE:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(D == 7) != 0 {
		goto dF
	}
dG:
	eH = 0
	kl = m.G1
	if kl == eH {
		aB = eH
		goto c
	}
	cn = cl
dH:
	km = m.G1
	if km == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	kx = m.G1
	if kx == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = ax
		q = am
		r = C
		s = K
		t = 7
		goto a
	}
	aC = aB
	goto aq
c0:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 36
	jn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(L)))
	jp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(L)+16))
	js = *(*int32)(unsafe.Add(a, uint32(L)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m3 = *(*int64)(unsafe.Add(a, uint32(L)+28))
	ju = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = jo
	eg = jr
	u = ju
	ca = js
	A = jp
	cb = jt
	cc = jq
	cX = m3
	goto c1
b:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = U
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(V))) = O
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = W
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 36
	aB = 0
	goto c
c2:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	D = jB
	goto c3
c4:
	ay = eg
	goto c5
c6:
	eh = jC
	goto c7
c8:
	jE = m.G1
	ei = 0
	if base.B2i32(jE == ei)|base.B2i32(D == ei) != 0 {
		goto dJ
	}
dK:
	el = 0
	jG = m.G1
	if jG == el {
		aB = el
		goto c
	}
	goto c9
dJ:
	ej = 1
	ek = 0
	m.StepsLeft = b - 1
	Fn1736(m, v, ej, 16797186, ek)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == ej {
		O = v
		P = ay
		Q = u
		R = ca
		S = A
		T = cb
		W = cX
		U = ek
		goto b
	}
	goto dK
da:
	if u != 0 {
		goto dL
	}
	ew = ay
	ch = 0
dM:
	ex = ch + 53
	ci = ew
	ae = ch
	ao = ex
	F = base.I64_extend_i32_u(ex)
	goto db
dL:
	if u&3 == 0 {
		an = u
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if jI == 0 {
		goto dN
	}
	bd = u + 1
	if bd&3 == 0 {
		an = bd
		goto d
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if jJ == 0 {
		az = bd
		goto e
	}
	be = u + 2
	if be&3 == 0 {
		an = be
		goto d
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if jK == 0 {
		az = be
		goto e
	}
	em = 3
	bf = u + em
	if bf&em == 0 {
		an = bf
		goto d
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if jL == 0 {
		az = bf
		goto e
	}
	cd = u + 4
	if cd&3 != 0 {
		az = cd
		goto e
	}
	an = cd
d:
	en = an - 5
	eo = an - 4
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 4
	eq = en + ep
	ce = eo + ep
	er = *(*int32)(unsafe.Add(a, uint32(ce)))
	es = -2139062144
	if (16843008-er|er)&es == es {
		en = eq
		eo = ce
		goto dO
	}
	et = eq
	cf = ce
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = 1
	ev = et + eu
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jM != 0 {
		et = ev
		cf = cf + eu
		goto dP
	}
	az = ev
e:
	cg = az - u
dQ:
	ew = cg
	ch = cg & 1073741823
	goto dM
dN:
	cg = 0
	goto dQ
dc:
	m.StepsLeft = b - 1
	jO = Fn1668(m, F)
	a = m.M
	b = m.StepsLeft
	ey = 1
	jP = m.G1
	if jP == ey {
		O = v
		P = ci
		Q = u
		R = ae
		S = A
		T = ao
		W = F
		U = ey
		goto b
	}
	i = jO
	goto dd
de:
	if i != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	goto df
dg:
	m.StepsLeft = b - 1
	Fn1731(m, v, 7)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		O = v
		P = i
		Q = u
		R = ae
		S = A
		T = ao
		W = F
		U = 2
		goto b
	}
	goto dh
dj:
	if ao != 0 {
		goto dR
	}
dS:
	cj = i + 52
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cj
	if ae != 0 {
		goto dT
	}
dU:
	ap = cj
	goto dk
dR:
	base.MemoryFill(m, i, int32(0), ao)
	goto dS
dT:
	base.MemoryCopy(m, cj, u, ae)
	goto dU
dl:
	m.StepsLeft = b - 1
	jW = Fn1737(m, v, v, u)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		O = v
		P = i
		Q = u
		R = ae
		S = A
		T = ap
		W = F
		U = 3
		goto b
	}
	af = jW
	goto dm
dn:
	m.StepsLeft = b - 1
	jZ = Fn1737(m, v, A, cc)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		O = v
		P = i
		Q = u
		R = af
		S = A
		T = ap
		W = F
		U = 4
		goto b
	}
	N = jZ
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eA
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	aA = base.B2i32(N == eA)
	goto dq
dr:
	if aA != 0 {
		goto j
	}
	if af == 0 {
		goto j
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if j3 == 0 {
		cn = N
		goto dH
	}
	goto ds
dt:
	eB = 1
	m.StepsLeft = b - 1
	Fn1736(m, v, eB, 16872118, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == eB {
		O = v
		P = i
		Q = N
		R = af
		S = aA
		T = ap
		W = F
		U = 5
		goto b
	}
	goto j
du:
	j7 = *(*int32)(unsafe.Add(a, _consts[37]))
	bg = base.B2i32(j7 == 0)
	goto dv
dw:
	if bg != 0 {
		eG = bg
		cl = N
		goto dC
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[38]))
	bh = j9
	goto dx
dy:
	m.StepsLeft = b - 1
	kb = m.T0[bh].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		O = bh
		P = i
		Q = N
		R = af
		S = aA
		T = ap
		W = F
		U = 6
		goto b
	}
	ck = kb
	goto dz
dA:
	ke = 18698216
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = eC - ck
	kf = 18698252
	kg = *(*int32)(unsafe.Add(a, _consts[40]))
	eD = kg - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = eD
	eE = eD
	eF = eC
	goto dB
dD:
	ki = *(*int32)(unsafe.Add(a, _consts[41]))
	cm = ki
	goto dE
dF:
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		O = cm
		P = i
		Q = cl
		R = af
		S = aA
		T = ap
		W = F
		U = 7
		goto b
	}
	goto dG
dI:
	kn = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = kn + 1
	aB = i
	goto c
ar:
	ag = am
	goto as
at:
	if ag != 0 {
		cq = e
		bk = aC
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aq = base.B2i32(e == 0)
	goto au
av:
	if aq != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		j = c
		k = e
		l = h
		n = d
		o = g
		p = aq
		q = ag
		r = C
		s = K
		t = 8
		goto a
	}
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	bi = base.B2i32(d == 0)
	goto az
aA:
	if bi != 0 {
		bj = bi
		goto l
	}
	co = d & 3
	if co != 0 {
		bj = co
		goto l
	}
	cp = co
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4466(m, c, d)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		j = c
		k = cp
		l = h
		n = d
		o = g
		p = aq
		q = ag
		r = C
		s = K
		t = 9
		goto a
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	eI = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eI
	eU = bj
	eV = eI
	eW = g
	eX = aq
	goto aM
aG:
	kJ = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = kJ
	goto aH
aI:
	aD = 0
	kL = m.G1
	if kL == 2 {
		goto dV
	}
	as = ar
	eJ = aD
	eK = aD
dW:
	kT = m.G1
	if kT == 2 {
		goto dX
	}
	cs = aD
dY:
	k0 = m.G1
	if k0 == 0 {
		goto dZ
	}
	aE = eJ
	E = eK
	ct = aD
d0:
	k2 = m.G1
	if k2 == 0 {
		goto d1
	}
	eN = ct
	eO = aD
d2:
	k3 = m.G1
	if k3 == 0 {
		goto d3
	}
	bl = as
	bm = aE
d4:
	k4 = m.G1
	eP = 0
	if base.B2i32(k4 == eP)|base.B2i32(cs == eP) != 0 {
		goto d5
	}
d6:
	k6 = m.G1
	if k6 == 0 {
		goto d7
	}
d8:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(cs == 1) != 0 {
		goto d9
	}
ea:
	k9 = m.G1
	if k9 == 0 {
		bo = bm
		goto k
	}
	aF = bl
	bn = bm
y:
	la = m.G1
	if la == 0 {
		goto eb
	}
	eR = bn
ec:
	bo = eR
k:
	le = m.G1
	if le == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lo = m.G1
	if lo == 1 {
		j = c
		k = cq
		l = h
		n = d
		o = ar
		p = bk
		q = ag
		r = C
		s = K
		t = 10
		goto a
	}
	bp = eT
	goto aJ
dV:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 12
	kP = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	kR = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	as = kQ
	eJ = kS
	eK = kR
	goto dW
A:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = eS
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bl
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bm
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	eT = 0
	goto z
dX:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	cs = kZ
	goto dY
dZ:
	k1 = m.G0
	eL = k1 - 32
	m.G0 = eL
	aE = 7
	E = eL
	ct = base.B2i32(as == 0)
	goto d0
d1:
	if ct != 0 {
		bo = aE
		goto k
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+93)))
	eN = eM
	eO = eM - 109
	goto d2
d3:
	switch eO {
	case 0, 9:
		aF = as
		bn = aE
		goto y
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ee
	default:
	}
	if eN == 186 {
		aF = as
		bn = aE
		goto y
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 16894996
	bl = E + 16
	bm = 21
	goto d4
d5:
	m.StepsLeft = b - 1
	Fn1657(m, 21, 16826212, bl)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		eS = 0
		goto A
	}
	goto d6
d7:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(E))) = 16871380
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1657(m, 21, 16912874, E)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	k8 = m.G1
	if k8 == eQ {
		eS = eQ
		goto A
	}
	goto ea
eb:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+83)))
	if lb != 0 {
		bo = bn
		goto k
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	ld = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	eR = lc & ld
	goto ec
ed:
	m.G0 = E + 32
	eT = bo
	goto z
aK:
	m.StepsLeft = b - 1
	Fn1555(m, ar, bp)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		j = c
		k = bp
		l = h
		n = d
		o = ar
		p = bk
		q = ag
		r = C
		s = K
		t = 11
		goto a
	}
	goto aL
aN:
	m.G0 = ah + 16
	m.StepsLeft = b
	return c
aO:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16832700)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		j = c
		k = aG
		l = aH
		n = aI
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = 12
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	lw = m.G1
	if lw == 2 {
		goto ef
	}
	by = 16839122
eg:
	lD = m.G1
	if lD == 2 {
		goto eh
	}
	cv = 0
ei:
	lK = m.G1
	eY = 0
	if base.B2i32(lK == eY)|base.B2i32(cv == eY) != 0 {
		goto ej
	}
	bz = by
ek:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(cv == 1) != 0 {
		goto el
	}
	e0 = bz
em:
	lQ = m.G1
	if lQ == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l6 = m.G1
	if l6 == 1 {
		j = c
		k = bq
		l = br
		n = bs
		o = bt
		p = bu
		q = bv
		r = bw
		s = bx
		t = 13
		goto a
	}
	bA = e4
	goto aT
ef:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	by = lC
	goto eg
C:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = e2
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	e3 = 4
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + e3
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = e1
	lY = m.G2
	lZ = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l5 + e3
	e4 = 0
	goto B
eh:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cv = lJ
	goto ei
ej:
	m.StepsLeft = b - 1
	lL = Fn7546(m, by)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		e1 = by
		e2 = 0
		goto C
	}
	bz = lL
	goto ek
el:
	m.StepsLeft = b - 1
	lO = Fn8434(m, bz)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	lP = m.G1
	if lP == eZ {
		e1 = bz
		e2 = eZ
		goto C
	}
	e0 = lO
	goto em
en:
	e4 = e0
	goto B
aU:
	m.StepsLeft = b - 1
	Fn3992(m, bA, 16895703, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		j = bA
		k = bq
		l = br
		n = bs
		o = bt
		p = bu
		q = bv
		r = bw
		s = bx
		t = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	mb = *(*int32)(unsafe.Add(a, _consts[30]))
	bB = mb
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3992(m, bB, 16873493, 0)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		j = bB
		k = cw
		l = cx
		n = cy
		o = cz
		p = cA
		q = cB
		r = cC
		s = cD
		t = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	mg = *(*int32)(unsafe.Add(a, _consts[30]))
	bC = mg
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3992(m, bC, 16873458, 0)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		j = bC
		k = cE
		l = cF
		n = cG
		o = cH
		p = cI
		q = cJ
		r = cK
		s = cL
		t = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ml = m.G1
	if ml == 2 {
		goto eo
	}
	bD = 16838445
ep:
	ms = m.G1
	if ms == 2 {
		goto eq
	}
	cV = 0
er:
	mz = m.G1
	e7 = 0
	if base.B2i32(mz == e7)|base.B2i32(cV == e7) != 0 {
		goto es
	}
	bE = bD
et:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(cV == 1) != 0 {
		goto eu
	}
	e9 = bE
ev:
	mF = m.G1
	if mF == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	mQ = m.G1
	if mQ == 1 {
		j = cM
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = 17
		goto a
	}
	cW = fd
	goto bb
eo:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	bD = mr
	goto ep
E:
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = fb
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	fc = 4
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + fc
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = fa
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + fc
	fd = 0
	goto D
eq:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	cV = my
	goto er
es:
	m.StepsLeft = b - 1
	mA = Fn7546(m, bD)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		fa = bD
		fb = 0
		goto E
	}
	bE = mA
	goto et
eu:
	m.StepsLeft = b - 1
	mD = Fn8434(m, bE)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	mE = m.G1
	if mE == e8 {
		fa = bE
		fb = e8
		goto E
	}
	e9 = mD
	goto ev
ew:
	fd = e9
	goto D
bc:
	m.StepsLeft = b - 1
	Fn3992(m, cW, 16865059, 0)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		j = cW
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		q = cS
		r = cT
		s = cU
		t = 18
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cr, i, S, d, ak, al, aW, cs, am, T, aX, ct, z, D, aY, aZ int32
	var cu, a0, a1, an, cv, cw, cx, a2, a3, a4, p, cy, a5, cz, a6, cA int32
	var a7, cB, cC, cD, cE, ao, ap, E, cF, aq, cG, ar, as, a8, q, cH int32
	var k, U, e, F, n, f, a9, V, ba, bb, at, bc, cI, au, av, cJ int32
	var bd, A, G, be, bf, cK, bg, bh, aw, cL, cM, cN, bi, bj, bk, r int32
	var cO, bl, cP, bm, cQ, bn, cR, cS, cT, cU, ax, ay, H, cV, az, cW int32
	var aA, aB, bo, s, cX, bp, bq, I, br, aC, cY, bs, cZ, j, aD, J int32
	var c0, l, c1, t, c2, c3, c4, c5, c6, bt, bu, c7, W, aE, c8, bv int32
	var bw, bx, by, aF, bz, aG, K, L, X, bA, c9, bB, bC, bD, Y, Z int32
	var da, db, dc, dd, de, df, dg, dh, aa, di, dj, u, bE, aH, bF, dk int32
	var o, bG, N, aI, dl, B, aJ, bH, dm, v, w, bI, ab, h, ac, bJ int32
	var ad, bK, dn, bL, bM, aK, do, bN, O, ae, bO, bP, bQ, bR, bS, dp int32
	var aL, bT, aM, dq, af, dr, ds, bU, bV, bW, dt, P, bX, ag, du, bY int32
	var bZ, b0, ah, b1, dv, b2, g, ai, b3, b4, aN, b5, dw, aO, aP, dx int32
	var b6, C, Q, b7, b8, dy, b9, ca, aQ, dz, dA, dB, cb, cc, cd, x int32
	var dC, ce, dD, cf, dE, cg, dF, dG, dH, dI, aR, aS, R, dJ, aT, dK int32
	var aU, aV, ch, y, dL, ci, cj, aj, ck, b int32
	var cl, cm, cn, co, cp, cq int64
	_ = cZ
	cr = m.G0
	i = cr - 16
	m.G0 = i
	if 1001 <= uint32(l3) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) <= uint32(l1) {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	al = int32(uint32(ak) >> 4)
	if 192 <= uint32(ak) {
		goto C
	}
	am = al
	T = 1
D:
	aX = am & 255
	cl = base.I64_extend_i32_u(T) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(am)&255)
	if uint64(cl) <= uint64(base.I64_extend_i32_u(S)) {
		k = aX
		U = T
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(S-ct)) < uint64(cl) {
		goto g
	}
	k = aX
	U = T
p:
	e = l1 + U
	if l2 != e+k {
		goto E
	}
	F = 0
	n = ak & 15
	switch n {
	case 0, 1, 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5, 6:
		goto I
	case 7:
		goto J
	case 8, 9:
		goto K
	case 10:
		b = F
		goto a
	case 11:
		goto L
	case 12:
		goto M
	default:
	}
	b = l1 + 1
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return b
B:
	b = l1 + 1
	goto a
N:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = cH
	U = q
	goto p
g:
	b = l1 + 1
	goto a
O:
	z = i + 12
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch al - 13 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	a2 = l1 + 8
	if uint32(D) <= uint32(a2) {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = a4 + l1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if cy != 0 {
		goto S
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if cz != 0 {
		goto T
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if cA != 0 {
		goto U
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	if cB != 0 {
		ar = 0
		as = 0
		goto q
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	ao = cC<<16 | cD<<24 | cE<<8
	ap = a2 + a4
	E = 9
r:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = ao | cF
	cm = base.I64_extend_i32_u(E) + (base.I64_extend_i32_u(aq) + base.I64_extend_i32_u(l1))
	if uint64(cm) <= uint64(base.I64_extend_i32_u(D)) {
		ar = E
		as = aq
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(D-cG)) < uint64(cm) {
		goto l
	}
	ar = E
	as = aq
q:
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	q = ar
c:
	if q != 0 {
		goto N
	}
	goto g
C:
	if al != 12 {
		goto O
	}
	aW = l1 + 1
	if uint32(S) <= uint32(aW) {
		goto g
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	am = cs
	T = 2
	goto D
l:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	q = a8
	goto c
Q:
	a0 = l1 + 4
	if uint32(D) <= uint32(a0) {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = a1 + l1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(an+2))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an+1))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(an+3))))
	ao = cv<<16 | cw<<24 | cx<<8
	ap = a0 + a1
	E = 5
	goto r
P:
	aY = l1 + 2
	if uint32(D) <= uint32(aY) {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ+1))))
	ao = cu << 8
	ap = aZ + aY
	E = 3
	goto r
R:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	q = a3
	goto c
S:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	q = a5
	goto c
T:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	q = a6
	goto c
U:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	q = a7
	goto c
E:
	b = l1 + 1
	goto a
L:
	if uint32(l2) <= uint32(e) {
		b = F
		goto a
	}
	g = e
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) <= uint32(g) {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+g))))
	aN = int32(uint32(b4) >> 4)
	if 192 <= uint32(b4) {
		goto W
	}
	aO = aN
	aP = 1
X:
	cp = base.I64_extend_i32_u(aP) + (base.I64_extend_i32_u(g) + base.I64_extend_i32_u(aO)&255)
	if uint64(base.I64_extend_i32_u(ai)) < uint64(cp) {
		goto Y
	}
Z:
	b6 = aO & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b6
	ci = b6
	cj = aP
aa:
	aj = cj + g + ci
	if uint32(l2) < uint32(aj) {
		goto ab
	}
	m.StepsLeft = c - 1
	ck = Fn2194(m, l0, g, aj, l3+1)
	a = m.M
	c = m.StepsLeft
	if ck != 0 {
		b = ck
		goto a
	}
	if uint32(aj) < uint32(l2) {
		g = aj
		goto V
	}
	b = 0
	goto a
J:
	if uint32(l2) <= uint32(e) {
		b = F
		goto a
	}
	ah = e
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+d))))
	if b1 != 39 {
		goto ad
	}
ae:
	b2 = ah + 1
	if l2 != b2 {
		ah = b2
		goto ac
	}
	b = F
	goto a
F:
	bZ = 1
	if k+U != bZ {
		goto af
	}
	b0 = 0
ag:
	b = b0
	goto a
G:
	if k == 0 {
		goto ah
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bV == 45 {
		goto ai
	}
	P = e
	bX = bV
aj:
	if base.B2i32(bX&255 == 48)&base.B2i32(uint32(P) < uint32(l2-1)) == 0 {
		goto ak
	}
	b = P + 1
	goto a
H:
	if uint32(k) <= 2 {
		goto al
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if bR == 45 {
		goto am
	}
	aL = e
	bT = bR
an:
	if bT&255 != 48 {
		goto ao
	}
	aM = aL + 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aL+d+1))))
	if dq|32 != 120 {
		b = aM
		goto a
	}
	if uint32(l2) <= uint32(aM) {
		goto ap
	}
	af = aM
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(af+d))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[42]))))
	if ds&8 == 0 {
		goto ar
	}
	bU = af + 1
	if uint32(bU) < uint32(l2) {
		af = bU
		goto aq
	}
	b = 0
	goto a
I:
	if uint32(k) <= 1 {
		goto as
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	if aH == 45 {
		goto at
	}
	o = e
	bG = aH
au:
	N = 0
	switch bG&255 - 46 {
	case 0:
		goto av
	default:
		v = o
		w = N
	case 2:
		goto aw
	}
d:
	if uint32(v) < uint32(l2) {
		goto ax
	}
	bP = w
ay:
	if bP&255 != 0 {
		goto az
	}
	bQ = l1 + 1
aA:
	b = bQ
	goto a
K:
	if uint32(l2) <= uint32(e) {
		b = F
		goto a
	}
	cZ = base.B2i32(n != 8)
	j = e
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = j + d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if J == 39 {
		goto aC
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[43]))))
	if c0 != 0 {
		goto aD
	}
	if J == 34 {
		goto aE
	}
	if uint32(J) <= 31 {
		goto aF
	}
	l = j + 1
	if J != 92 {
		b = l
		goto a
	}
	if uint32(l2) <= uint32(l) {
		b = l
		goto a
	}
	c1 = 16787721
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if c2 == t&255 {
		goto aG
	}
	c3 = 16787722
	c4 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if c4 == t&255 {
		K = c3
		L = 8
		goto i
	}
	c5 = 16787723
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if c6 == t&255 {
		K = c5
		L = 7
		goto i
	}
	bt = 6
	bu = 16787724
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if c7 == t&255 {
		bz = bu
		aG = bt
		goto aH
	}
	W = bu
	aE = bt
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = c8 ^ t&255*16843009
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		K = W
		L = aE
		goto i
	}
	bx = 4
	by = W + bx
	aF = aE - bx
	if 3 < uint32(aF) {
		W = by
		aE = aF
		goto aI
	}
	bz = by
	aG = aF
aH:
	if aG == 0 {
		goto aJ
	}
	K = bz
	L = aG
i:
	X = K
	bA = L
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if t&255 == c9 {
		goto aL
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		X = X + bB
		bA = bC
		goto aK
	}
aJ:
	bD = 0
aM:
	if bD != 0 {
		u = l
		goto b
	}
	if t == 117 {
		goto aN
	}
	if n != 9 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = c - 1
	di = Fn2204(m, aD, l2-j, i+8)
	a = m.M
	c = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dj == 629145 {
		b = l
		goto a
	}
	u = di + j - 1
b:
	bE = u + 1
	if uint32(bE) < uint32(l2) {
		j = bE
		goto aB
	}
	b = 0
	goto a
j:
	b = f + 1
	goto a
M:
	if uint32(l2) <= uint32(e) {
		goto s
	}
	f = e
	a9 = -1
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) <= uint32(f) {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+f))))
	at = int32(uint32(bb) >> 4)
	if 192 <= uint32(bb) {
		goto aP
	}
	au = at
	av = 1
aQ:
	cn = base.I64_extend_i32_u(av) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(au)&255)
	if uint64(base.I64_extend_i32_u(V)) < uint64(cn) {
		goto aR
	}
aS:
	bd = au & 255
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bd
	bp = bd
	bq = av
aT:
	I = bq + f + bp
	if uint32(l2) < uint32(I) {
		goto aU
	}
	br = 1
	aC = a9 + br
	if aC&br != 0 {
		goto t
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	if 4294967291 < uint32(cY&15-11) {
		goto t
	}
	b = f + 1
	goto a
s:
	b = 0
	goto a
aV:
	if aC&1 != 0 {
		goto s
	}
	b = I + 1
	goto a
aW:
	A = i + 12
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch at - 13 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	bi = f + 8
	if uint32(G) <= uint32(bi) {
		goto aZ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = bk + f
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	if cO != 0 {
		goto a0
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if cP != 0 {
		goto a1
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if cQ != 0 {
		goto a2
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	if cR != 0 {
		aA = 0
		aB = 0
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	ax = cS<<16 | cT<<24 | cU<<8
	ay = bi + bk
	H = 9
v:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = ax | cV
	co = base.I64_extend_i32_u(H) + (base.I64_extend_i32_u(az) + base.I64_extend_i32_u(f))
	if uint64(co) <= uint64(base.I64_extend_i32_u(G)) {
		aA = H
		aB = az
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(G-cW)) < uint64(co) {
		goto m
	}
	aA = H
	aB = az
u:
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	s = aA
e:
	if s == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = cX
	bq = s
	goto aT
aP:
	if at != 12 {
		goto aW
	}
	bc = f + 1
	if uint32(V) <= uint32(bc) {
		goto j
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ba))))
	au = cI
	av = 2
	goto aQ
aR:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(V-cJ)) < uint64(cn) {
		goto j
	}
	goto aS
m:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	s = bo
	goto e
aY:
	bg = f + 4
	if uint32(G) <= uint32(bg) {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = bh + f
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aw+2))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	ax = cL<<16 | cM<<24 | cN<<8
	ay = bg + bh
	H = 5
	goto v
aX:
	be = f + 2
	if uint32(G) <= uint32(be) {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(f+bf+1))))
	ax = cK << 8
	ay = bf + be
	H = 3
	goto v
aZ:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	s = bj
	goto e
a0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	s = bl
	goto e
a1:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	s = bm
	goto e
a2:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	s = bn
	goto e
aU:
	b = f + 1
	goto a
t:
	m.StepsLeft = c - 1
	bs = Fn2194(m, l0, f, I, l3+1)
	a = m.M
	c = m.StepsLeft
	if bs != 0 {
		b = bs
		goto a
	}
	if uint32(I) < uint32(l2) {
		f = I
		a9 = aC
		goto aO
	}
	goto aV
aC:
	u = j
	goto b
aD:
	u = j
	goto b
aE:
	if n == 8 {
		b = j + 1
		goto a
	}
	u = j
	goto b
aF:
	if n == 8 {
		b = j + 1
		goto a
	}
	u = j
	goto b
aG:
	K = c1
	L = 9
	goto i
aL:
	bD = X
	goto aM
aN:
	if uint32(l2) <= uint32(j+5) {
		b = l
		goto a
	}
	Y = 0
	Z = aD + 2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[42]))))
	if db&8 == Y {
		aa = Y
		goto n
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[42]))))
	if dd&8 == 0 {
		aa = Y
		goto n
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[42]))))
	if df&8 == 0 {
		aa = Y
		goto n
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[42]))))
	aa = int32(uint32(dh)>>3) & 1
n:
	if aa != 0 {
		u = l
		goto b
	}
	b = l
	goto a
as:
	b = l1 + 1
	goto a
a3:
	b = l1 + 1
	goto a
at:
	if k == 2 {
		goto a3
	}
	bF = e + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d+bF))))
	o = bF
	bG = dk
	goto au
aw:
	if n == 5 {
		goto a4
	}
	bH = o + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d+bH))))
	if 245 < uint32((dm-58)&255) {
		b = bH
		goto a
	}
	v = o
	w = N
	goto d
av:
	aI = o + 1
	if n == 5 {
		b = aI
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aI+d))))
	if uint32((dl-58)&255) < 246 {
		b = aI
		goto a
	}
	v = o + 2
	w = 1
	goto d
a4:
	B = o + 1
	if uint32(l2) < uint32(o+3) {
		b = B
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B+d))))
	if aJ == 46 {
		goto a5
	}
	if aJ == 69 {
		goto a6
	}
	if aJ == 101 {
		v = B
		w = N
		goto d
	}
	b = B
	goto a
a5:
	v = B
	w = N
	goto d
a6:
	v = B
	w = N
	goto d
ax:
	bI = 1
	ab = l2 - bI
	h = v
	ac = w
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bJ = h + d
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if 245 < uint32((ad-58)&255) {
		bN = ac
		goto w
	}
	if ad == 101 {
		goto x
	}
	if ad == 69 {
		goto x
	}
	if ad != 46 {
		goto a8
	}
	if ac&255 != 0 {
		goto a9
	}
	bK = 1
	if n != 5 {
		bN = bK
		goto w
	}
	if h == ab {
		goto ba
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+1))))
	if 245 < uint32((dn-58)&255) {
		O = bK
		ae = h
		goto k
	}
	bL = h
bb:
	b = bL + 1
	goto a
bc:
	bP = O
	goto ay
k:
	bO = ae + 1
	if uint32(bO) < uint32(l2) {
		h = bO
		ac = O
		goto a7
	}
	goto bc
w:
	O = bN
	ae = h
	goto k
a8:
	b = h + 1
	goto a
x:
	if ac&255 == 2 {
		goto y
	}
	if h == e {
		goto y
	}
	if base.B2i32(aH != 45)|base.B2i32(h != e+bI) != 0 {
		goto bd
	}
y:
	b = h + 1
	goto a
a9:
	b = h + 1
	goto a
ba:
	bL = ab
	goto bb
bd:
	if h == ab {
		goto be
	}
	bM = 2
	aK = h + 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+aK))))
	switch do - 43 {
	case 0, 2:
		goto bf
	default:
		O = bM
		ae = h
		goto k
	}
be:
	b = l2
	goto a
bf:
	if ab != aK {
		O = bM
		ae = aK
		goto k
	}
	b = h + 2
	goto a
az:
	bQ = 0
	goto aA
al:
	b = l1 + 1
	goto a
am:
	if k != 3 {
		bS = e + 1
		dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
		aL = bS
		bT = dp
		goto an
	}
	b = l1 + 1
	goto a
ao:
	b = l1 + 1
	goto a
ap:
	b = 0
	goto a
ar:
	b = af + 1
	goto a
ah:
	b = l1 + 1
	goto a
bg:
	b = l1 + 1
	goto a
bh:
	ag = P
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ag+d))))
	if uint32((du-58)&255) < 246 {
		goto bj
	}
	bY = ag + 1
	if uint32(bY) < uint32(l2) {
		ag = bY
		goto bi
	}
	b = 0
	goto a
ai:
	if k == 1 {
		goto bg
	}
	bW = e + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d+bW))))
	P = bW
	bX = dt
	goto aj
ak:
	if uint32(P) < uint32(l2) {
		goto bh
	}
	b = 0
	goto a
bj:
	b = ag + 1
	goto a
af:
	b0 = l1 + bZ
	goto ag
bk:
	b = ah + 1
	goto a
ad:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[43]))))
	if dv == 0 {
		goto bk
	}
	goto ae
h:
	b = g + 1
	goto a
bl:
	C = i + 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aN - 13 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	cb = g + 8
	if uint32(Q) <= uint32(cb) {
		goto bo
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = cd + g
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if dC != 0 {
		goto bp
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	if dD != 0 {
		goto bq
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	if dE != 0 {
		goto br
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if dF != 0 {
		aU = 0
		aV = 0
		goto z
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	aR = dG<<16 | dH<<24 | dI<<8
	aS = cb + cd
	R = 9
A:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = aR | dJ
	cq = base.I64_extend_i32_u(R) + (base.I64_extend_i32_u(aT) + base.I64_extend_i32_u(g))
	if uint64(cq) <= uint64(base.I64_extend_i32_u(Q)) {
		aU = R
		aV = aT
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-dK)) < uint64(cq) {
		goto o
	}
	aU = R
	aV = aT
z:
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	y = aU
f:
	if y == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ci = dL
	cj = y
	goto aa
W:
	if aN != 12 {
		goto bl
	}
	b5 = g + 1
	if uint32(ai) <= uint32(b5) {
		goto h
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+b3))))
	aO = dw
	aP = 2
	goto X
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(ai-dx)) < uint64(cp) {
		goto h
	}
	goto Z
o:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ch
	y = ch
	goto f
bn:
	b9 = g + 4
	if uint32(Q) <= uint32(b9) {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = ca + g
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	aR = dz<<16 | dA<<24 | dB<<8
	aS = b9 + ca
	R = 5
	goto A
bm:
	b7 = g + 2
	if uint32(Q) <= uint32(b7) {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g+b8+1))))
	aR = dy << 8
	aS = b8 + b7
	R = 3
	goto A
bo:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	y = cc
	goto f
bp:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ce
	y = ce
	goto f
bq:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	y = cf
	goto f
br:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	y = cg
	goto f
ab:
	b = g + 1
	goto a
}
func Fn2223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, do, dp, dq, dr, ds, n, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, I, g, af, d, ag, bP, bQ, ah, ai, bR, dD, dE, dF, dG, dH int32
	var dI, dJ, j, dK, bS, bT, dL, bU, c, J, dM, bV, bW, aP, bX, bY int32
	var bZ, aj, b0, dN, dO, b1, b2, aQ, b3, aR, dP, b4, b5, D, b6, dQ int32
	var dR, aS, K, aT, b7, dS, dT, b8, b9, ca, aU, ak, L, al, cb, dU int32
	var aV, aW, aX, am, dV, aY, cc, cd, ce, cf, aZ, a0, a1, a2, dW, an int32
	var N, ao, h, i, dX, dY, dZ, ap, d0, aq, d1, cg, ar, d2, a3, E int32
	var ch, ci, cj, ck, a4, cl, cm, cn, a5, co, cp, d3, O, a6, cq, a7 int32
	var F, d4, cr, d5, d6, e, d7, d8, d9, ea, as, y, eb, cs, ec, ed int32
	var ee, ef, ct, eg, cu, eh, P, ei, cv, ej, ek, el, em, en, at, eo int32
	var ep, au, eq, er, es, a8, et, eu, ev, ew, ex, cw, cx, cy, a9, ey int32
	var ez, av, eA, eB, Q, B, A, eC, eD, R, eE, cz, eF, eG, eH, f int32
	var eI, S, eJ, eK, eL, cA, eM, eN, cB, eO, cC, cD, ba, T, eP, cE int32
	var eQ, eR, bb, bc, eS, eT, eU, cF, cG, C, eV, eW, eX, eY, eZ, aw int32
	var ax, ay, e0, e1, U, V, W, X, e2, e3, cH, bd, be, bf, bg, e4 int32
	var cI, cJ, cK, cL, bh, cM, cN, e5, cO, cP, bi, cQ, cR, cS, cT, bj int32
	var bk, cU, e6, e7, cV, cW, bl, cX, cY, cZ, c0, c1, G, e8, e9, bm int32
	var Y, bn, c2, fa, fb, c3, bo, c4, az, aA, Z, aa, fc, c5, bp, bq int32
	var br, bs, bt, fd, fe, c6, bu, aB, aC, bv, k, ff, fg, aD, c7, c8 int32
	var c9, bw, da, db, bx, dc, dd, de, by, fh, aE, fi, fj, df, dg, bz int32
	var dh, bA, bB, di, dj, H, fk, fl, bC, ab, bD, dk, fm, fn, dl, bE int32
	var bF, bG, bH, bI, bJ, fo, dm, fp, bK, bL, bM, ac, fq, bN, aF, ad int32
	var aG, aH, aI, aJ, fr, fs, ft, fu, dn, aK, fv, o, p, q, r, s int32
	var t, u, fw, fx, fy, fz, fA, fB, v, fC, fD, fE int32
	var fF, aL, l, w, ae, aM, bO, aN, fG, fH, aO, x int64
	_, _ = eu, ew
	z = 0
	do = m.G1
	if do == 2 {
		goto p
	}
	I = l0
	g = l1
	af = l2
	d = l3
	ag = z
	bP = z
	bQ = z
	ah = z
	ai = z
	bR = z
	aL = 0
q:
	dD = m.G1
	if dD == 2 {
		goto r
	}
	j = z
s:
	dK = m.G1
	if dK == 0 {
		goto t
	}
	bU = bP
	c = bQ
	J = bR
u:
	dM = m.G1
	if dM == 0 {
		goto v
	}
	an = af
	N = ag
	ao = bU
	h = ah
	i = ai
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	a7 = an
	F = ao
	l = aL
y:
	d4 = m.G1
	cr = 0
	if base.B2i32(d4 == cr)|base.B2i32(j == cr) != 0 {
		goto z
	}
	e = N
A:
	d7 = m.G1
	if d7 == 0 {
		goto B
	}
	as = a7
	y = F
C:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	P = as
G:
	ei = m.G1
	if P != 0 {
		goto H
	}
	cv = 1
I:
	if cv != 0 {
		goto J
	}
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	at = P
M:
	eo = m.G1
	if eo == 0 {
		goto N
	}
	au = at
O:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
	a8 = y
Q:
	et = m.G1
	if et == 0 {
		goto R
	}
	cx = au
S:
	cy = cx
	a9 = a8
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	av = cy
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	Q = av
	B = e
	A = a9
	w = l
b:
	eC = m.G1
	if eC == 0 {
		goto Y
	}
	R = Q
Z:
	eE = m.G1
	if R != 0 {
		goto aa
	}
	cz = 1
ab:
	if cz != 0 {
		goto ac
	}
	cH = R
	bd = B
	be = A
	bf = h
	bg = i
ad:
	e4 = m.G1
	if e4 == 0 {
		goto ae
	}
	cJ = cH
af:
	cK = cJ
	cL = bd
	bh = be
	cM = bf
	cN = bg
	aM = w
ag:
	e5 = m.G1
	if e5 == 0 {
		goto ah
	}
	bp = cK
	bq = cL
	br = bh
	bs = cM
	bt = cN
	bO = aM
k:
	fd = m.G1
	if fd != 0 {
		goto ai
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = fe
aj:
	bu = bq
	aB = br
	aC = bs
	bv = bt
	aN = bO
	k = c6
ak:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	aF = g
	ad = k
	aG = bu
	aH = aB
	aI = aC
	aJ = bv
	aO = aN
e:
	fr = m.G1
	if fr == 0 {
		goto am
	}
an:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(j == 10) != 0 {
		goto ao
	}
ap:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	dn = ad
ar:
	aK = dn
f:
	fv = m.G1
	if fv == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 48
	ds = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fF = *(*int64)(unsafe.Add(a, uint32(n)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = dt
	g = dC
	af = du
	d = dv
	ag = dw
	bP = dx
	bQ = dy
	ah = dz
	ai = dA
	bR = dB
	aL = fF
	goto q
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = u
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = x
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 48
	m.StepsLeft = b
	return 0
r:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	j = dJ
	goto s
t:
	bS = m.G0
	bT = bS - 16
	m.G0 = bT
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = bS
	c = dL
	J = bT
	goto u
v:
	if af == 0 {
		goto at
	}
	aY = af
	cc = ag
	cd = ah
	ce = ai
au:
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cf != 0 {
		aK = aY
		goto f
	}
	aZ = cc
	a0 = cf
	a1 = cd
	a2 = ce
l:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+300))
	an = base.B2i32(dW == 0)
	N = aZ
	ao = a0
	h = a1
	i = a2
	goto w
at:
	if d != 0 {
		goto av
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = ag
	aW = ah
	aX = ai
	am = dU
aw:
	dV = base.B2i32(am == 0)
	if am == 0 {
		aZ = aV
		a0 = dV
		a1 = aW
		a2 = aX
		goto l
	}
	aY = am
	cc = aV
	cd = aW
	ce = aX
	goto au
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bV == 0 {
		goto ax
	}
	bW = bV
	aP = d + 1
	bX = z
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = (bX + bW&223) * -1640531535
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bZ != 0 {
		bW = bZ
		aP = aP + 1
		bX = bY
		goto ay
	}
	aj = bY
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if b0 != 0 {
		goto aA
	}
	b2 = c + 460
	aQ = c + 464
aB:
	b3 = 18698612
	aR = *(*int32)(unsafe.Add(a, uint32(b2)))
	dP = base.B2i32(aR == 0)
	if aR == 0 {
		aU = dP
		ak = aQ
		L = b3
		goto g
	}
	b4 = aR
	b5 = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dQ = base.B2i32(aj != b6)
	if aj != b6 {
		b9 = dQ
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aS = dR
	K = d
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aT == b7 {
		goto aE
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[48]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[48]))))
	if dS != dT {
		b9 = K
		goto m
	}
aF:
	b8 = 1
	aS = aS + b8
	K = K + b8
	goto aD
ax:
	aj = z
	goto az
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+456))
	dO = base.I32_rem_u_s(aj, dN)
	b1 = b0 + dO<<3
	b2 = b1
	aQ = b1 + 4
	goto aB
g:
	al = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if al == 0 {
		aZ = al
		a0 = aU
		a1 = ak
		a2 = L
		goto l
	}
	cb = 20
	aV = al
	aW = ak
	aX = L
	am = al + g*cb - cb
	goto aw
aG:
	aU = b9
	ak = D
	L = b3
	goto g
m:
	ca = b4 - 1
	if ca != 0 {
		b4 = ca
		b5 = D
		goto aC
	}
	goto aG
aE:
	if aT != 0 {
		goto aF
	}
	aU = K
	ak = D
	L = D
	goto g
x:
	if an != 0 {
		Q = an
		B = N
		A = ao
		w = aL
		goto b
	}
	dY = base.B2i32(d == 0)
	if d == 0 {
		bp = dY
		bq = N
		br = ao
		bs = h
		bt = i
		bO = aL
		goto k
	}
	if d&3 == 0 {
		E = d
		goto c
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dZ == 0 {
		goto aH
	}
	ap = d + 1
	if ap&3 == 0 {
		E = ap
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if d0 == 0 {
		O = ap
		goto d
	}
	aq = d + 2
	if aq&3 == 0 {
		E = aq
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d1 == 0 {
		O = aq
		goto d
	}
	cg = 3
	ar = d + cg
	if ar&cg == 0 {
		E = ar
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d2 == 0 {
		O = ar
		goto d
	}
	a3 = d + 4
	if a3&3 != 0 {
		O = a3
		goto d
	}
	E = a3
c:
	ch = E - 5
	ci = E - 4
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 4
	ck = ch + cj
	a4 = ci + cj
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	cm = -2139062144
	if (16843008-cl|cl)&cm == cm {
		ch = ck
		ci = a4
		goto aI
	}
	cn = ck
	a5 = a4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 1
	cp = cn + co
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if d3 != 0 {
		cn = cp
		a5 = a5 + co
		goto aJ
	}
	O = cp
d:
	a6 = O - d
aK:
	cq = a6 + 1
	a7 = a6
	F = cq
	l = base.I64_extend_i32_u(cq)
	goto y
aH:
	a6 = 0
	goto aK
z:
	m.StepsLeft = b - 1
	d5 = Fn1683(m, c, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = g
		p = a7
		q = N
		r = F
		s = h
		t = i
		x = l
		u = 0
		goto a
	}
	e = d5
	goto A
B:
	d8 = base.B2i32(e == 0)
	if e == 0 {
		cK = d8
		cL = e
		bh = F
		cM = h
		cN = i
		aM = l
		goto ag
	}
	if F != 0 {
		goto aL
	}
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+308))
	as = ea
	y = d9
	goto C
aL:
	base.MemoryCopy(m, e, d, F)
	goto aM
D:
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, as, c, g, e)
	a = m.M
	b = m.StepsLeft
	cs = 1
	ec = m.G1
	if ec == cs {
		o = g
		p = as
		q = e
		r = y
		s = h
		t = i
		x = l
		u = cs
		goto a
	}
	goto E
F:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ee) <= uint32(e) {
		goto aN
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(ef) <= uint32(e) {
		goto aO
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(eg)) {
		cu = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = cu
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		Q = cu
		B = e
		A = y
		w = l
		goto b
	}
aN:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+552))
	P = base.B2i32(eh == 0)
	goto G
aO:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	Q = ct
	B = e
	A = y
	w = l
	goto b
H:
	cv = ei
	goto I
J:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(j == 2) != 0 {
		goto aP
	}
aQ:
	el = m.G1
	if el == 0 {
		Q = P
		B = e
		A = y
		w = l
		goto b
	}
	goto K
aP:
	m.StepsLeft = b - 1
	Fn1662(m, c, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		o = g
		p = P
		q = e
		r = y
		s = h
		t = i
		x = l
		u = 2
		goto a
	}
	goto aQ
L:
	en = *(*int32)(unsafe.Add(a, _consts[37]))
	at = base.B2i32(en == 0)
	goto M
N:
	if at != 0 {
		cy = at
		a9 = y
		goto T
	}
	ep = *(*int32)(unsafe.Add(a, _consts[38]))
	au = ep
	goto O
P:
	m.StepsLeft = b - 1
	er = m.T0[au].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = g
		p = au
		q = e
		r = y
		s = h
		t = i
		x = l
		u = 3
		goto a
	}
	a8 = er
	goto Q
R:
	eu = 18698216
	ev = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ev - a8
	ew = 18698252
	ex = *(*int32)(unsafe.Add(a, _consts[40]))
	cw = ex - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = cw
	cx = cw
	goto S
U:
	ez = *(*int32)(unsafe.Add(a, _consts[41]))
	av = ez
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		o = g
		p = av
		q = e
		r = a9
		s = h
		t = i
		x = l
		u = 4
		goto a
	}
	goto X
Y:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+304))
	R = base.B2i32(eD == 0)
	goto Z
aa:
	cz = eE
	goto ab
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(j == 5) != 0 {
		goto aR
	}
	f = B
aS:
	eI = m.G1
	if eI != 0 {
		goto aT
	}
	S = base.B2i32(f == 0)
aU:
	eJ = m.G1
	if eJ == 0 {
		goto aV
	}
aW:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(j == 6) != 0 {
		goto aX
	}
	cB = S
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
	ba = cB
	T = A
a0:
	eP = m.G1
	if eP == 0 {
		goto a1
	}
	bc = ba
a2:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(j == 7) != 0 {
		goto a3
	}
	cF = T
a4:
	cG = bc
	C = cF
a5:
	eV = m.G1
	if eV == 0 {
		goto a6
	}
	aw = cG
	ax = h
	ay = i
a7:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 8) != 0 {
		goto a8
	}
a9:
	U = aw
	V = C
	W = ax
	X = ay
h:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 9) != 0 {
		goto ba
	}
bb:
	cH = U
	bd = f
	be = V
	bf = W
	bg = X
	goto ad
aR:
	m.StepsLeft = b - 1
	eG = Fn1683(m, c, 40)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		o = g
		p = R
		q = B
		r = A
		s = h
		t = i
		x = w
		u = 5
		goto a
	}
	f = eG
	goto aS
aT:
	S = R
	goto aU
aV:
	if S != 0 {
		U = S
		V = A
		W = h
		X = i
		goto h
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	eK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(eK)
	goto aW
aX:
	cA = 1
	m.StepsLeft = b - 1
	eM = Fn1728(m, f, d, -1, cA, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == cA {
		o = g
		p = S
		q = f
		r = A
		s = h
		t = i
		x = w
		u = 6
		goto a
	}
	cB = eM
	goto aY
aZ:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cD = 514
	ba = base.B2i32(cC&cD != cD)
	T = cC
	goto a0
a1:
	if ba != 0 {
		goto bc
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	eQ = base.B2i32(cE != 2)
	if cE == 2 {
		eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
		cG = eQ
		C = eR
		goto a5
	}
bc:
	bb = T & 1
	if bb != 0 {
		U = bb
		V = T
		W = h
		X = i
		goto h
	}
	bc = bb
	goto a2
a3:
	m.StepsLeft = b - 1
	eT = Fn1676(m, f, 2)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		o = g
		p = bc
		q = f
		r = T
		s = h
		t = i
		x = w
		u = 7
		goto a
	}
	cF = eT
	goto a4
a6:
	eW = base.B2i32(C == 0)
	if C == 0 {
		U = eW
		V = C
		W = h
		X = i
		goto h
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+304))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+308))
	aw = eZ
	ax = eX
	ay = eY
	goto a7
a8:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32, int32, int32))(m, aw, c, ax, C)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		o = g
		p = aw
		q = f
		r = C
		s = ax
		t = ay
		x = w
		u = 8
		goto a
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1786(m, f)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = g
		p = U
		q = f
		r = V
		s = W
		t = X
		x = w
		u = 9
		goto a
	}
	goto bb
ae:
	cI = base.B2i32(d == 0)
	if d == 0 {
		bp = cI
		bq = bd
		br = be
		bs = bf
		bt = bg
		bO = w
		goto k
	}
	cJ = cI
	goto af
ah:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cO == 0 {
		goto bd
	}
	cP = cO
	bi = d + 1
	cQ = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = (cQ + cP&223) * -1640531535
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cT = bi + 1
	if cS != 0 {
		cP = cS
		bi = cT
		cQ = cR
		goto be
	}
	bj = cT
	bk = cR
bf:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if cU != 0 {
		goto bg
	}
	cW = c + 460
	bl = c + 464
bh:
	cX = 18698612
	cY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cY == 0 {
		az = bj
		aA = bl
		Z = cX
		goto i
	}
	cZ = cY
	c0 = bj
	c1 = bl
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c1)))
	e8 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bk != e8 {
		bo = c0
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bm = e9
	Y = d
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bn == c2 {
		goto bk
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[48]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[48]))))
	if fa != fb {
		bo = Y
		goto n
	}
bl:
	c3 = 1
	bm = bm + c3
	Y = Y + c3
	goto bj
bd:
	bj = bh
	bk = 0
	goto bf
bg:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	e7 = base.I32_rem_u_s(bk, e6)
	cV = cU + e7<<3
	cW = cV
	bl = cV + 4
	goto bh
i:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fc = base.B2i32(aa == 0)
	if aa == 0 {
		aF = g
		ad = fc
		aG = aa
		aH = az
		aI = aA
		aJ = Z
		aO = aM
		goto e
	}
	c5 = 20
	bu = aa
	aB = az
	aC = aA
	bv = Z
	aN = aM
	k = aa + g*c5 - c5
	goto ak
bm:
	az = bo
	aA = G
	Z = cX
	goto i
n:
	c4 = cZ - 1
	if c4 != 0 {
		cZ = c4
		c0 = bo
		c1 = G
		goto bi
	}
	goto bm
bk:
	if bn != 0 {
		goto bl
	}
	az = Y
	aA = G
	Z = G
	goto i
ai:
	c6 = bp
	goto aj
al:
	if k == 0 {
		aF = g
		ad = k
		aG = bu
		aH = aB
		aI = aC
		aJ = bv
		aO = aN
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fg != 0 {
		aK = k
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	c7 = g
	c8 = aB
	c9 = aC
	bw = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto bo
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = c7
	bL = c8
	bM = c9
	ac = fp
bp:
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if fq == 0 {
		goto bq
	}
	fG = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(k))) = fH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	aK = k
	goto f
bo:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if da == 0 {
		goto br
	}
	db = da
	bx = aD + 1
	dc = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = (dc + db&223) * -1640531535
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if de != 0 {
		db = de
		bx = bx + 1
		dc = dd
		goto bs
	}
	by = dd
bt:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[49]))))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if aE != 0 {
		goto bu
	}
	dg = c + 460
	bz = c + 464
bv:
	dh = 18698612
	bA = *(*int32)(unsafe.Add(a, uint32(dg)))
	if bA == 0 {
		bG = bA
		bH = aE
		bI = bz
		bJ = dh
		goto j
	}
	bB = bA
	di = aE
	dj = bz
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(dj)))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != fk {
		bE = di
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bC = fl
	ab = aD
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bD == dk {
		goto by
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[48]))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[48]))))
	if fm != fn {
		bE = ab
		goto o
	}
bz:
	dl = 1
	bC = bC + dl
	ab = ab + dl
	goto bx
br:
	by = 0
	goto bt
bu:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+456))
	fj = base.I32_rem_u_s(by, fi)
	df = aE + fj<<3
	dg = df
	bz = df + 4
	goto bv
j:
	fo = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dm = 20
	bK = bG
	bL = bH
	bM = bI
	ac = fo + fh*dm - dm
	goto bp
bA:
	bG = bF
	bH = bE
	bI = H
	bJ = dh
	goto j
o:
	bF = bB - 1
	if bF != 0 {
		bB = bF
		di = bE
		dj = H
		goto bw
	}
	goto bA
by:
	if bD != 0 {
		goto bz
	}
	bG = bB
	bH = ab
	bI = H
	bJ = H
	goto j
bq:
	bN = bw + 1
	if bN == 3 {
		aF = bK
		ad = k
		aG = ac
		aH = bL
		aI = bM
		aJ = bN
		aO = aN
		goto e
	}
	c7 = bK
	c8 = bL
	c9 = bM
	bw = bN
	goto bn
am:
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1724(m, I, 16818203, J)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		o = aF
		p = ad
		q = aG
		r = aH
		s = aI
		t = aJ
		x = aO
		u = 10
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 257
	dn = 0
	goto ar
as:
	m.G0 = J + 16
	m.StepsLeft = b
	return aK
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dT, dU, dV, dW, dX, d, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, e, i, C, T, j, b3, av, b4 int32
	var n, o, D, b5, E, p, F, b6, b7, ef, eg, eh, ei, ej, ek, el int32
	var k, em, en, eo, ep, ab, eq, er, b8, bu, aI, c, aw, J, ax, es int32
	var et, eu, aJ, ev, b9, ew, ca, cb, ex, cc, cd, ey, ay, ac, g, ez int32
	var ce, eA, cf, cg, eB, eC, bv, eD, ch, eE, ci, ad, cj, ck, cl, cm int32
	var cn, eF, co, eG, az, ae, eH, cp, eI, eJ, cq, eK, bw, eL, cr, eM int32
	var cs, ct, af, cu, cv, cw, cx, cy, aA, bx, eN, eO, ag, eP, eQ, cz int32
	var aB, U, cA, cB, eR, cC, aK, eS, by, bz, aL, bA, G, ah, K, eT int32
	var cD, cE, cF, cG, ai, cH, eU, cI, cJ, eV, eW, eX, bB, bC, eY, cK int32
	var bD, cL, eZ, aC, aj, aD, ak, e0, cM, e1, e2, e3, bE, e4, bF, e5 int32
	var cN, al, cO, cP, cQ, bG, bH, e6, aM, cR, cS, cT, aN, cU, aO, aP int32
	var aQ, e7, cV, e8, aE, aR, e9, cW, fa, aS, fb, fc, fd, fe, ff, V int32
	var fg, fh, fi, fj, fk, fl, fm, H, aT, aU, aV, aW, bI, cX, fn, fo int32
	var fp, fq, fr, fs, ft, cY, fu, fv, cZ, fw, aX, c0, c1, fx, c2, fy int32
	var fz, bJ, fA, aY, fB, fC, W, bK, bL, fD, fE, fF, fG, c3, fH, fI int32
	var fJ, fK, fL, fM, fN, X, fO, fP, fQ, c4, fR, bM, fS, aZ, fT, c5 int32
	var c6, am, c7, c8, c9, bN, a0, bO, a1, fU, fV, fW, da, fX, db, bP int32
	var fY, fZ, dc, f0, dd, de, df, dg, dh, bQ, di, dj, dk, dl, an, L int32
	var N, O, P, Q, ao, R, S, Y, f1, f2, a2, Z, f3, f4, f5, ap int32
	var f6, f7, a3, f8, dm, dn, do, l, dp, bR, bS, aq, bT, aF, dq, f9 int32
	var dr, ga, I, aa, gb, gc, a4, gd, a5, bU, ds, dt, du, ar, ge, a6 int32
	var a7, a8, gf, gg, gh, bV, bW, dv, dw, dx, dy, bX, dz, gi, dA, dB int32
	var bY, a9, ba, bb, gj, gk, bc, bd, aG, gl, dC, gm, be, as, at, bf int32
	var bg, dD, dE, gn, dF, gp, gq, gr, gs, gt, aH, dG, bZ, bh, bi, bj int32
	var bk, gu, dH, dI, bl, dJ, dK, dL, dM, dN, bm, bn, b0, b1, bo, bp int32
	var bq, br, gv, gw, au, gx, gy, gz, bs, gA, gB, dO, bt, dP, dQ, gC int32
	var dR, gD, gE, dS, b2, gF, gG, q, r, s, t, u, v, w, x, y int32
	var z, A, B, gH, gI, gJ, gK, gL, gM, f, gN, gO, gP int32
	_ = gp
	h = 0
	dT = m.G1
	if dT == 2 {
		goto j
	}
	e = l0
	i = l1
	C = l2
	T = l3
	j = l4
	b3 = h
	av = h
	b4 = h
	n = h
	o = h
	D = h
	b5 = h
	E = h
	p = h
	F = h
	b6 = h
	b7 = h
k:
	ef = m.G1
	if ef == 2 {
		goto l
	}
	k = h
m:
	em = m.G1
	if em == 0 {
		goto n
	}
	aI = b3
	c = b4
	aw = b5
	J = b6
	ax = b7
o:
	es = m.G1
	if es == 0 {
		goto p
	}
	aJ = aI
q:
	ev = m.G1
	if ev == 0 {
		goto r
	}
	ay = T
	ac = aJ
	g = av
s:
	ez = m.G1
	if ay != 0 {
		goto t
	}
	ce = 1
u:
	if ce != 0 {
		goto v
	}
	ch = ay
w:
	eE = m.G1
	if eE == 0 {
		goto x
	}
	ck = ch
	cl = ac
y:
	cm = ck
	cn = cl
z:
	eF = m.G1
	if eF == 0 {
		goto A
	}
	az = cm
	ae = cn
B:
	eH = m.G1
	if az != 0 {
		goto C
	}
	cp = 1
D:
	if cp != 0 {
		goto E
	}
	cr = az
F:
	eM = m.G1
	if eM == 0 {
		goto G
	}
	cv = cr
	cw = j
	cx = ae
H:
	cy = cv
	aA = cw
	bx = cx
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	aB = cy
	U = aA
	cA = bx
	cB = g
K:
	eR = m.G1
	if eR == 0 {
		goto L
	}
	aL = cA
	bA = cB
	G = D
	ah = E
	K = F
M:
	eT = m.G1
	if eT == 0 {
		goto N
	}
	cD = o
O:
	cE = aL
	cF = bA
	cG = n
	ai = cD
	cH = p
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto Q
	}
	aC = cE
	aj = cF
	aD = cG
	ak = cH
R:
	e0 = m.G1
	if aD != 0 {
		goto S
	}
	cM = 1
T:
	if cM != 0 {
		goto U
	}
	bF = aC
V:
	e5 = m.G1
	if e5 == 0 {
		goto W
	}
	cO = aj
	cP = aD
X:
	cQ = bF
	bG = cO
	bH = cP
Y:
	e6 = m.G1
	if e6 == 0 {
		goto Z
	}
	cS = cQ
	cT = ai
aa:
	aN = cS
	cU = bG
	aO = bH
	aP = cT
	aQ = ak
ab:
	e7 = m.G1
	if e7 == 0 {
		goto ac
	}
	aE = aB
	aR = cU
ad:
	e9 = m.G1
	if aE != 0 {
		goto ae
	}
	cW = 1
af:
	if cW != 0 {
		goto ag
	}
	aZ = aR
ah:
	fT = m.G1
	if fT == 0 {
		goto ai
	}
	c7 = aE
	c8 = U
	c9 = aN
aj:
	bN = c7
	a0 = c8
	bO = c9
	a1 = aZ
ak:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(k == 4) != 0 {
		goto al
	}
	da = bN
am:
	fX = m.G1
	if fX == 0 {
		goto an
	}
	di = da
	dj = a0
	dk = bO
	dl = aO
ao:
	an = di
	L = dj
	N = dk
	O = a1
	P = dl
	Q = aP
	ao = G
	R = ah
	S = aQ
	Y = K
b:
	f1 = m.G1
	if f1 == 0 {
		goto ap
	}
	a2 = an
	Z = ao
aq:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	ap = Y
as:
	f6 = m.G1
	if f6 == 0 {
		goto at
	}
	a3 = a2
au:
	f8 = m.G1
	if f8 == 0 {
		goto av
	}
	dn = a3
	do = R
aw:
	l = dn
	dp = L
	bR = N
	bS = O
	aq = P
	bT = Q
	aF = do
	dq = S
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if f9 == 0 {
		goto ay
	}
	I = dp
	aa = dq
az:
	gb = m.G1
	gc = m.G1
	if gc != 0 {
		goto aA
	}
	if I != 0 {
		bZ = I
		bh = bR
		bi = bS
		bj = aq
		bk = bT
		goto d
	}
	a4 = base.I32_extend16_s(l)
	if a4 < 0 {
		bc = I
		bd = aq
		aG = a4
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if gd&32 == 0 {
		bc = I
		bd = aq
		aG = a4
		goto c
	}
	if l&65535 == 0 {
		goto aB
	}
	a5 = 0
	if 3 <= uint32(l-1) {
		goto aC
	}
	dv = I
	dw = a5
	dx = a5
aD:
	dy = dw
	bX = aa + dx*12 + 10
	dz = aF & 3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	dA = 1
	dB = dy + int32(uint32(gi^-1)>>5)&dA
	bY = dz - dA
	if bY != 0 {
		dy = dB
		bX = bX + 12
		dz = bY
		goto aE
	}
	a9 = dv
	ba = dB
	bb = bY
e:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aa+a4*12)+10)))
	if gj&32 == 0 {
		goto aF
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(C)+36)))
	bc = a9
	bd = bb
	aG = gk + (l - ba)
c:
	gl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	be = bc
	as = dC
	at = gl + base.I32_extend16_s(aG)
	bf = bd
	bg = aG
	dD = base.B2i32(dC < gm)
aG:
	if dD != 0 {
		goto aH
	}
	dE = 1
aI:
	if dE != 0 {
		goto aJ
	}
aK:
	gs = m.G1
	if gs == 0 {
		goto aL
	}
	dG = as
aM:
	bZ = be
	bh = dG
	bi = at
	bj = bf
	bk = bg
d:
	gu = m.G1
	if gu == 0 {
		goto aN
	}
	dL = l
	dM = bZ
	dN = aF
aO:
	bm = dL
	bn = dM
	b0 = bh
	b1 = bi
	bo = bj
	bp = bk
	bq = dN
	br = aa
aP:
	gv = m.G1
	if gv == 0 {
		goto aQ
	}
	au = i
aR:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(k == 7) != 0 {
		goto aS
	}
	bs = b1
aT:
	gA = m.G1
	gB = m.G1
	if gB != 0 {
		goto aU
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bt = dO
	dP = base.B2i32(dO == 0)
aV:
	if dP != 0 {
		goto aW
	}
	dQ = 1
aX:
	if dQ != 0 {
		goto aY
	}
	b2 = Z
aZ:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(k == 9) != 0 {
		goto a0
	}
f:
	m.StepsLeft = b
	return
j:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 68
	dX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = dY
	i = ee
	C = dZ
	T = d0
	j = d1
	b3 = d2
	av = d3
	b4 = d4
	n = d5
	o = d6
	D = d9
	b5 = d7
	E = d8
	p = ea
	F = ec
	b6 = eb
	b7 = ed
	goto k
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = B
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = ax
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 68
	m.StepsLeft = b
	return
l:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	k = el
	goto m
n:
	en = *(*int32)(unsafe.Add(a, uint32(i)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = i
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eq == 0 {
		bu = ab
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if er == T {
		bu = ab
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if b8 != 0 {
		ab = b8
		goto a1
	}
	bu = 0
g:
	aI = base.B2i32(T == 0)
	c = ep
	aw = bu
	J = en
	ax = eo
	goto o
p:
	if aI != 0 {
		an = T
		L = j
		N = aI
		O = av
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	et = base.B2i32(j == J)
	if j == J {
		an = T
		L = j
		N = et
		O = av
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	aJ = eu & 128
	goto q
r:
	if aJ != 0 {
		aB = T
		U = j
		cA = aJ
		cB = av
		goto K
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if b9 == 0 {
		goto a2
	}
	cb = b9 - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(cb)
	ex = *(*int32)(unsafe.Add(a, uint32(cb&255<<2+e)+132))
	cc = ex
a3:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = base.B2i32(cd < ey)
	ac = cd
	g = cc
	goto s
a2:
	ew = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ca = ew + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	cc = ca
	goto a3
t:
	ce = ez
	goto u
v:
	eA = m.G1
	cf = 0
	if base.B2i32(eA == cf)|base.B2i32(k == cf) != 0 {
		goto a4
	}
	bv = ay
a5:
	eD = m.G1
	if eD == 0 {
		cm = bv
		cn = ac
		goto z
	}
	ch = bv
	goto w
a4:
	cg = 0
	m.StepsLeft = b - 1
	eB = Fn1857(m, c, 144, j, g, cg)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		q = i
		r = ay
		s = j
		t = ac
		u = g
		v = n
		w = o
		x = D
		y = E
		z = p
		A = F
		B = cg
		goto a
	}
	bv = eB
	goto a5
x:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ac + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ad = ci + ac*20
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ad))) = 144
	ck = ci
	cl = ad
	goto y
A:
	co = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	az = base.B2i32(co < eG)
	ae = co
	goto B
C:
	cp = eH
	goto D
E:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(k == 1) != 0 {
		goto a6
	}
	bw = az
a7:
	eL = m.G1
	if eL == 0 {
		cy = bw
		aA = j
		bx = ae
		goto I
	}
	cr = bw
	goto F
a6:
	m.StepsLeft = b - 1
	eJ = Fn1857(m, c, 29, J, 0, g)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eK = m.G1
	if eK == cq {
		q = i
		r = az
		s = j
		t = ae
		u = g
		v = n
		w = o
		x = D
		y = E
		z = p
		A = F
		B = cq
		goto a
	}
	bw = eJ
	goto a7
G:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ae + 1
	cs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ct = ae * 20
	af = cs + ct
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(af))) = 29
	cv = cs
	cw = ct
	cx = af
	goto H
J:
	eO = base.B2i32(g == 0)
	if g == 0 {
		an = eO
		L = aA
		N = bx
		O = g
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	eP = base.B2i32(7 < uint32(ag))
	if 7 < uint32(ag) {
		an = eP
		L = aA
		N = ag
		O = g
		P = n
		Q = o
		ao = D
		R = E
		S = p
		Y = F
		goto b
	}
	eQ = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(eQ)
	cz = ag<<2 + e
	*(*int32)(unsafe.Add(a, uint32(cz)+132)) = g
	an = cz
	L = aA
	N = ag
	O = g
	P = n
	Q = o
	ao = D
	R = E
	S = p
	Y = F
	goto b
L:
	cC = C + 8
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+55)))
	if eS&3 != 2 {
		cC = aK + 20
		goto a8
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+50)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = by + bz
	aL = base.B2i32(bz == 0)
	bA = by
	G = bz
	ah = aK
	K = by + 1
	goto M
N:
	if aL != 0 {
		aN = aL
		cU = bA
		aO = n
		aP = o
		aQ = p
		goto ab
	}
	cD = 0
	goto O
Q:
	cI = -1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+52)))
	if cJ == 0 {
		bD = cI
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(eW+ai<<1))))
	bB = 0
	bC = eV
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if eY == eX {
		goto ba
	}
	cK = bB + 1
	if cJ != cK {
		bB = cK
		bC = bC + 2
		goto a9
	}
	bD = cI
h:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = ai + K
	aj = cL
	aD = base.B2i32(cL < eZ)
	ak = bD
	goto R
ba:
	bD = bB
	goto h
S:
	cM = e0
	goto T
U:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(k == 2) != 0 {
		goto bb
	}
	bE = aC
bc:
	e4 = m.G1
	if e4 == 0 {
		cQ = bE
		bG = aj
		bH = aD
		goto Y
	}
	bF = bE
	goto V
bb:
	m.StepsLeft = b - 1
	e2 = Fn1857(m, c, 95, U, ak, aC)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		q = i
		r = aB
		s = U
		t = aC
		u = aj
		v = aD
		w = ai
		x = G
		y = ah
		z = ak
		A = K
		B = 2
		goto a
	}
	bE = e2
	goto bc
W:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	al = cN + aj*20
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(al))) = 95
	cO = al
	cP = cN
	goto X
Z:
	aM = ai + 1
	cR = base.B2i32(G != aM)
	if G != aM {
		cE = cR
		cF = bG
		cG = bH
		ai = aM
		cH = ak
		goto P
	}
	cS = cR
	cT = aM
	goto aa
ac:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aE = base.B2i32(cV < e8)
	aR = cV
	goto ad
ae:
	cW = e9
	goto af
ag:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 3) != 0 {
		goto bd
	}
	bM = aR
be:
	fS = m.G1
	if fS == 0 {
		bN = aE
		a0 = U
		bO = aN
		a1 = bM
		goto ak
	}
	aZ = bM
	goto ah
bd:
	aS = 0
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	H = c
	aT = 28
	aU = J
	aV = aS
	aW = K
	bI = G
	cX = aS
bg:
	fn = m.G1
	if fn == 2 {
		goto bh
	}
	cY = aS
bi:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto bj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+112))
	aX = cZ
	c0 = base.B2i32(cZ < fw)
bk:
	if c0 != 0 {
		goto bl
	}
	c1 = 1
bm:
	if c1 != 0 {
		goto bn
	}
	aY = aX
bo:
	fB = m.G1
	if fB == 0 {
		goto bp
	}
bq:
	bL = aY
br:
	fD = m.G1
	if fD == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fR = m.G1
	if fR == 1 {
		q = i
		r = aE
		s = U
		t = aN
		u = aR
		v = aO
		w = aP
		x = G
		y = ah
		z = aQ
		A = K
		B = 3
		goto a
	}
	bM = c4
	goto be
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 28
	ff = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(V)))
	fh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(V)+24))
	H = fg
	aT = fh
	aU = fi
	aV = fj
	aW = fk
	bI = fl
	cX = fm
	goto bg
bt:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = aX
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 28
	c4 = 0
	goto i
bh:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cY = ft
	goto bi
bj:
	aX = cX
	c0 = aS
	goto bk
bl:
	c1 = fu
	goto bm
bn:
	fx = m.G1
	c2 = 0
	if base.B2i32(fx == c2)|base.B2i32(cY == c2) != 0 {
		goto bu
	}
	bJ = aX
bv:
	fA = m.G1
	if fA == 0 {
		bL = bJ
		goto br
	}
	aY = bJ
	goto bo
bu:
	m.StepsLeft = b - 1
	fy = Fn1857(m, H, aT, aU, aV, aW)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bt
	}
	bJ = fy
	goto bv
bp:
	*(*int32)(unsafe.Add(a, uint32(H)+108)) = aY + 1
	fC = *(*int32)(unsafe.Add(a, uint32(H)+104))
	W = fC + aY*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aU
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(bK)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(W)+1)) = uint8(bK)
	goto bq
bs:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF == 0 {
		goto bw
	}
bx:
	c4 = bL
	goto i
bw:
	fG = *(*int32)(unsafe.Add(a, uint32(H)+104))
	c3 = fG + bL*20
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = bI
	fH = 253
	*(*uint8)(unsafe.Add(a, uint32(c3)+1)) = uint8(fH)
	goto bx
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aZ + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c6 = aZ * 20
	am = c5 + c6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(am))) = 64796
	c7 = c5
	c8 = c6
	c9 = am
	goto aj
al:
	m.StepsLeft = b - 1
	fV = Fn2288(m, c, 71, 11, 2, 0, 16873373, -1)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = i
		r = bN
		s = a0
		t = bO
		u = a1
		v = aO
		w = aP
		x = G
		y = ah
		z = aQ
		A = K
		B = 4
		goto a
	}
	da = fV
	goto am
an:
	db = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if db != 0 {
		goto by
	}
	bP = e
bz:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+27)))
	fZ = fY | 2
	*(*uint16)(unsafe.Add(a, uint32(bP)+27)) = uint16(fZ)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+83)))
	if dd == 0 {
		goto bA
	}
	dg = dd
	dh = a0
	bQ = 18698632
bB:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = dc
	di = dg
	dj = dh
	dk = bQ
	dl = dc
	goto ao
by:
	bP = db
	goto bz
bA:
	de = *(*int32)(unsafe.Add(a, uint32(c)+104))
	df = a1 * 20
	dg = de
	dh = df
	bQ = de + df
	goto bB
ap:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a2 = f2
	Z = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	f4 = Fn2441(m, ax, a2, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		q = i
		r = a2
		s = L
		t = N
		u = O
		v = P
		w = Q
		x = Z
		y = R
		z = S
		A = Y
		B = 5
		goto a
	}
	ap = f4
	goto as
at:
	f7 = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	a3 = base.B2i32(f7 <= 0)
	goto au
av:
	if a3 != 0 {
		bm = a3
		bn = L
		b0 = N
		b1 = O
		bo = P
		bp = Q
		bq = R
		br = S
		goto aP
	}
	dm = 0
	dn = dm
	do = dm
	goto aw
ay:
	dr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dr+l*12)+5)))
	I = base.B2i32(ga != 69)
	aa = dr
	goto az
aA:
	be = I
	as = bR
	at = bS
	bf = aq
	bg = bT
	dD = I
	goto aG
aB:
	a9 = I
	ba = 0
	bb = aq
	goto e
aC:
	bU = l & 3
	ds = l & 2147450876
	dt = a5
	du = a5
	ar = aa + 46
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(ar-36))))
	a6 = -1
	a7 = 5
	a8 = 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ar-24))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(ar-12))))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	bV = int32(uint32(ge^a6)>>(uint(a7)%32))&a8 + dt + int32(uint32(gf^a6)>>(uint(a7)%32))&a8 + int32(uint32(gg^a6)>>(uint(a7)%32))&a8 + int32(uint32(gh^a6)>>(uint(a7)%32))&a8
	bW = du + 4
	if bW != ds {
		dt = bV
		du = bW
		ar = ar + 48
		goto bC
	}
	if bU == 0 {
		a9 = bU
		ba = bV
		bb = ds
		goto e
	}
	dv = bU
	dw = bV
	dx = bW
	goto aD
aF:
	bc = a9
	bd = bb
	aG = ba
	goto c
aH:
	dE = gb
	goto aI
aJ:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(k == 6) != 0 {
		goto bD
	}
bE:
	gr = m.G1
	if gr == 0 {
		bZ = be
		bh = as
		bi = at
		bj = bf
		bk = bg
		goto d
	}
	goto aK
bD:
	dF = 0
	m.StepsLeft = b - 1
	gp = Fn1857(m, c, 88, at, dF, dF)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		q = i
		r = l
		s = be
		t = as
		u = at
		v = bf
		w = bg
		x = Z
		y = aF
		z = aa
		A = ap
		B = 6
		goto a
	}
	goto bE
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = as + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = gt + as*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aH))) = 88
	dG = aH
	goto aM
aN:
	dH = 1
	dI = aF + dH
	bl = l + dH
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	dK = base.B2i32(bl < dJ)
	if bl < dJ {
		l = bl
		dp = dK
		bR = bh
		bS = bi
		aq = bj
		bT = bk
		aF = dI
		dq = aa
		goto ax
	}
	dL = bl
	dM = dK
	dN = dI
	goto aO
aQ:
	gw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	au = gw
	goto aR
aS:
	m.StepsLeft = b - 1
	gy = Fn2329(m, ax, au, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		q = au
		r = bm
		s = bn
		t = b0
		u = b1
		v = bo
		w = bp
		x = Z
		y = bq
		z = br
		A = ap
		B = 7
		goto a
	}
	bs = gy
	goto aT
aU:
	bt = b0
	dP = au
	goto aV
aW:
	dQ = gA
	goto aX
aY:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(k == 8) != 0 {
		goto bF
	}
	dS = Z
bG:
	b2 = dS
	goto aZ
bF:
	dR = 0
	m.StepsLeft = b - 1
	gD = Fn2310(m, ax, bt, dR, dR)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		q = au
		r = bm
		s = bn
		t = bt
		u = bs
		v = bo
		w = bp
		x = Z
		y = bq
		z = br
		A = ap
		B = 8
		goto a
	}
	dS = gD
	goto bG
a0:
	m.StepsLeft = b - 1
	Fn2256(m, e, ap, bs, b2, 2, aw)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		q = au
		r = bm
		s = bn
		t = bt
		u = bs
		v = bo
		w = bp
		x = b2
		y = bq
		z = br
		A = ap
		B = 9
		goto a
	}
	goto f
	goto f
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, hS, hT, hU, hV, hW, E, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, am, d8, w, d9, ea, eb, ec, O, ed, U, h7, h8, h9, ia, ib int32
	var ic, id, h, ie, ee, cr, ef, eg, as, cs, at, au, P, ig, eh, ih int32
	var ii, ei, aX, ej, ij, ek, el, ct, cu, cv, cw, ik, em, il, im, in int32
	var io, ip, en, iq, ir, bu, bv, is, it, iu, iv, iw, ix, iy, iz, eo int32
	var iA, iB, ep, iC, iD, iE, iF, iG, iH, iI, iJ, eq, iK, iL, iM, cx int32
	var iN, er, iO, es, iP, et, eu, aY, aA, D, A, f, iQ, cy, iR, ev int32
	var iS, iT, cz, ew, aZ, ex, iU, ey, cA, cB, cC, iV, iW, iX, iY, iZ int32
	var i0, ez, i1, i2, bw, bx, i3, i4, i5, i6, i7, i8, i9, ja, eA, jb int32
	var jc, eB, jd, je, jf, jg, jh, ji, jj, jk, eC, jl, jm, jn, cD, eD int32
	var jo, eE, by, Q, d, jp, jq, bz, jr, js, bA, jt, a0, ju, jv, jw int32
	var jx, jy, a1, jz, jA, jB, jC, jD, x, eF, eG, cE, bB, jE, jF, jG int32
	var jH, jI, jJ, jK, cF, jL, eH, an, bC, jM, jN, aB, bD, jO, cG, jP int32
	var eI, eJ, eK, bE, bF, jQ, eL, eM, jR, jS, cH, jT, eN, jU, jV, jW int32
	var jX, eO, jY, eP, eQ, bG, bH, cI, cJ, jZ, j0, j1, bI, eR, eS, cK int32
	var j2, eT, j3, j4, j5, cL, j6, j7, eU, eV, j8, eW, eX, eY, eZ, e0 int32
	var j9, ka, kb, kc, kd, ke, a2, kf, kg, kh, aC, ki, bJ, kj, kk, a3 int32
	var kl, a4, km, kn, ko, kp, kq, a5, kr, ks, kt, ku, kv, y, e1, e2 int32
	var cM, bK, kw, kx, ky, kz, kA, kB, kC, cN, kD, e3, ao, bL, kE, kF int32
	var aD, bM, kG, cO, kH, e4, e5, e6, bN, bO, kI, e7, e8, kJ, kK, cP int32
	var kL, e9, kM, kN, kO, kP, fa, kQ, fb, fc, bP, bQ, cQ, cR, kR, kS int32
	var kT, bR, fd, fe, cS, kU, ff, kV, kW, kX, cT, kY, kZ, fg, fh, k0 int32
	var fi, fj, fk, fl, fm, k1, k2, k3, k4, k5, k6, a6, k7, k8, k9, aE int32
	var la, cU, lb, fn, cV, av, lc, cW, ld, cX, bS, cY, ap, aw, le, bT int32
	var bU, lf, fo, fp, lg, cZ, fq, c0, c1, c2, c3, lh, fr, li, lj, fs int32
	var bV, aF, aq, lk, V, ll, a7, ft, fu, lm, ln, fv, c4, c5, bW, c6 int32
	var c7, lo, fw, lp, lq, fx, bX, bY, bZ, b0, b1, b2, a8, lr, fy, fz int32
	var c8, c9, da, db, dc, dd, ls, fA, R, a9, ba, W, de, B, lt, G int32
	var lu, lv, lw, b3, lx, b4, ly, fB, lz, lA, lB, lC, lD, fC, lE, lF int32
	var aG, df, lG, lH, lI, lJ, lK, lL, lM, dg, lN, lO, fD, lP, bb, fE int32
	var fF, lQ, fG, lR, lS, lT, lU, lV, dh, lW, fH, lX, H, di, lY, lZ int32
	var l3, l4, fI, l5, fJ, dj, l6, fK, l7, l8, fL, fM, bc, l9, fN, fO int32
	var fP, fQ, ma, mb, mc, md, me, mf, fR, mg, mh, mi, mj, mk, c, ml int32
	var fS, fT, dk, bd, mm, fU, mn, mo, dl, dm, mp, fV, mq, mr, fW, fX int32
	var j, ms, mt, fY, dn, i, mu, fZ, mv, mw, f0, mx, f1, f2, do, dp int32
	var dq, my, mz, mA, mB, mC, mD, f3, mE, mF, b5, b6, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, f4, mO, mP, f5, mQ, mR, mS, mT, mU, mV, mW, mX int32
	var f6, mY, mZ, m0, dr, m1, f7, aH, z, m2, m3, be, m4, m5, m6, e int32
	var m7, f8, f9, ds, ar, m8, ga, m9, na, b7, nb, b8, nc, gb, nd, ne int32
	var nf, ng, nh, gc, ni, nj, aI, dt, nk, nl, nm, nn, no, np, nq, du int32
	var nr, ns, gd, nt, bf, ge, gf, nu, gg, nv, nw, nx, ny, nz, dv, nA int32
	var gh, nB, I, dw, nC, nD, nE, nF, gi, nG, gj, dx, nH, gk, nI, nJ int32
	var gl, gm, bg, nK, gn, gp, gq, gr, nL, nM, nN, nO, nP, nQ, gs, nR int32
	var nS, nT, nU, nV, dy, nW, gt, nX, nY, gu, dz, J, nZ, b9, n0, gv int32
	var n1, n2, n3, n4, n5, gw, n6, n7, aJ, dA, n8, n9, oa, ob, oc, od int32
	var oe, dB, of, og, gx, oh, bh, gy, gz, oi, gA, oj, ok, ol, om, on int32
	var dC, oo, gB, op, K, dD, oq, or, os, ot, gC, ou, gD, dE, ov, gE int32
	var ow, ox, gF, gG, bi, oy, gH, gI, gJ, gK, oz, oA, oB, oC, oD, oE int32
	var gL, oF, oG, oH, oI, oJ, gM, oK, S, gN, oL, oM, gO, oN, gP, gQ int32
	var dF, ca, cb, dG, oO, oP, oQ, oR, oS, oT, gR, oU, oV, cc, cd, oW int32
	var oX, oY, oZ, o0, o1, o2, o3, gS, o4, o5, gT, o6, o7, o8, o9, pa int32
	var pb, pc, pd, gU, pe, pf, pg, dH, ph, dI, pi, dJ, ce, gV, bj, cf int32
	var cg, gW, bk, ch, pj, ci, bl, gX, gY, gZ, ax, X, Y, Z, aa, C int32
	var ab, T, L, pk, g0, pl, g1, dK, bm, g2, cj, pm, dL, dM, g3, pn int32
	var po, g4, dN, g5, dO, pp, dP, bn, bo, g6, g7, pq, bp, g8, pr, g9 int32
	var ha, hb, hc, hd, he, ac, ad, ae, af, ag, ah, ai, aj, ak, ps, hf int32
	var pt, pu, pv, pw, px, hg, py, pz, aK, dQ, pA, pB, pC, pD, pE, pF int32
	var pG, dR, pH, pI, hh, pJ, bq, hi, hj, pK, hk, pL, pM, pN, pO, pP int32
	var dS, pQ, hl, pR, N, dT, pS, pT, pU, pV, hm, pW, hn, dU, pX, ho int32
	var pY, pZ, hp, hq, br, p0, hr, hs, ht, hu, p1, p2, p3, p4, p5, p6 int32
	var hv, p7, p8, p9, qa, qb, dV, dW, dX, dY, dZ, d0, d1, d2, d3, qc int32
	var hw, hx, hy, ck, cl, bs, d4, cm, cn, co, cp, cq, qd, qe, hz, qf int32
	var aL, hA, hB, qg, hC, qh, qi, qj, qk, ql, hD, qm, aM, qn, qo, qp int32
	var qq, qr, qs, qt, hE, qu, qv, qw, hF, hG, d5, qx, hH, qy, qz, qA int32
	var qB, qC, qD, qE, qF, qG, hI, qH, qI, qJ, qK, qL, qM, qN, qO, hJ int32
	var ay, aN, aO, aP, aQ, aR, az, aS, aT, qP, qQ, qR, qS, k, l, n int32
	var o, p, q, r, s, t, u, qT, qU, qV, qW, qX, qY, F, qZ, q0 int32
	var q1 int32
	var hK, q2, q3, hL, hM, hN, hO, hP, aU, bt, hQ, g, d6, hR, aV, q4 int64
	var d7, aW, v int64
	al = 0
	hK = 0
	hS = m.G1
	if hS == 2 {
		goto H
	}
	am = l0
	d8 = l1
	w = l2
	d9 = al
	ea = al
	eb = al
	ec = al
	O = al
	ed = al
	U = al
	hL = hK
	hM = hK
I:
	h7 = m.G1
	if h7 == 2 {
		goto J
	}
	h = al
K:
	ie = m.G1
	if ie == 0 {
		goto L
	}
	as = d8
	cs = d9
	at = ea
	au = eb
	P = ec
	aU = hL
	bt = hM
M:
	ig = m.G1
	if ig == 0 {
		goto N
	}
	cu = as
	cv = cs
	cw = ed
O:
	ik = m.G1
	em = 0
	if base.B2i32(ik == em)|base.B2i32(h == em) != 0 {
		goto P
	}
	er = cw
Q:
	iO = m.G1
	if iO == 0 {
		goto R
	}
	et = at
	eu = au
S:
	aY = cu
	aA = cv
	D = et
	A = eu
	f = er
j:
	iQ = m.G1
	if iQ != 0 {
		goto T
	}
	cy = base.B2i32(D&2 == 0)
U:
	iR = m.G1
	if iR == 0 {
		goto V
	}
	cB = cy
	cC = aA
W:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	eE = P
Y:
	by = cB
	Q = cC
	d = eE
m:
	jp = m.G1
	if jp == 0 {
		goto Z
	}
	bz = by
	g = aU
aa:
	jr = m.G1
	if jr == 0 {
		goto ab
	}
	bA = bz
ac:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 2) != 0 {
		goto ad
	}
	bJ = D
ae:
	kj = m.G1
	if kj == 0 {
		goto af
	}
	a3 = bA
ag:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	cU = U
ai:
	lb = m.G1
	if lb == 0 {
		bX = a3
		bY = w
		bZ = Q
		b0 = bJ
		b1 = A
		b2 = O
		a8 = cU
		goto t
	}
	fn = a3
	cV = bJ
	av = cU
aj:
	lc = m.G1
	if lc == 0 {
		goto ak
	}
	bS = fn
	cY = cV
	ap = A
	aw = O
al:
	le = m.G1
	if le == 0 {
		goto am
	}
	c1 = bS
	c2 = Q
	c3 = cY
an:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(h == 4) != 0 {
		goto ao
	}
	fs = c3
ap:
	bV = c1
	aF = c2
	aq = fs
n:
	lk = m.G1
	if lk == 0 {
		goto aq
	}
	c5 = bV
	bW = w
	c6 = aF
	c7 = ap
ar:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	fx = av
at:
	bX = c5
	bY = bW
	bZ = c6
	b0 = aq
	b1 = c7
	b2 = aw
	a8 = fx
t:
	lr = m.G1
	if lr == 0 {
		goto au
	}
	fy = b2
av:
	fz = bX
	c8 = bY
	c9 = bZ
	da = b0
	db = b1
	dc = fy
	dd = a8
aw:
	ls = m.G1
	if ls == 0 {
		goto ax
	}
	fA = fz
	R = c8
	a9 = c9
	ba = da
	W = db
	de = dc
	B = dd
ay:
	lt = m.G1
	if lt != 0 {
		goto az
	}
	G = 0
aA:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(h == 6) != 0 {
		goto aB
	}
	b3 = de
aC:
	lx = m.G1
	if lx == 0 {
		goto aD
	}
	b4 = b3
aE:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(h == 7) != 0 {
		goto aF
	}
aG:
	mk = m.G1
	if mk == 0 {
		ay = G
		aN = R
		aO = a9
		aP = ba
		aQ = W
		aR = d
		az = b4
		aS = f
		aT = B
		aW = g
		goto k
	}
	c = b4
aH:
	ml = m.G1
	if ml == 0 {
		goto aI
	}
	dk = a9
	bd = ba
aJ:
	mm = m.G1
	if mm == 0 {
		goto aK
	}
	dm = dk
aL:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(h == 8) != 0 {
		goto aM
	}
	fW = bd
aN:
	fX = dm
	j = fW
aO:
	ms = m.G1
	if ms == 0 {
		goto aP
	}
	dn = fX
	i = W
aQ:
	mu = m.G1
	if mu == 0 {
		goto aR
	}
	dp = dn
	dq = f
aS:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(h == 9) != 0 {
		goto aT
	}
	f7 = dq
aU:
	aH = dp
	z = f7
l:
	m2 = m.G1
	if m2 == 0 {
		goto aV
	}
	be = R
aW:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(h == 10) != 0 {
		goto aX
	}
	e = aH
aY:
	m7 = m.G1
	if m7 == 0 {
		goto aZ
	}
	ds = G
	ar = be
a0:
	m8 = m.G1
	if m8 == 0 {
		goto a1
	}
	b7 = ds
a2:
	nb = m.G1
	if nb == 0 {
		goto a3
	}
	b8 = b7
a4:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(h == 11) != 0 {
		goto a5
	}
a6:
	nV = m.G1
	if nV == 0 {
		ay = b8
		aN = ar
		aO = e
		aP = j
		aQ = i
		aR = d
		az = c
		aS = z
		aT = B
		aW = g
		goto k
	}
	dy = b8
a7:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(h == 12) != 0 {
		goto a8
	}
	gu = B
a9:
	dz = dy
	J = gu
ba:
	nZ = m.G1
	if nZ == 0 {
		goto bb
	}
	b9 = dz
bc:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
be:
	oJ = m.G1
	if oJ == 0 {
		ay = b9
		aN = ar
		aO = e
		aP = j
		aQ = i
		aR = d
		az = c
		aS = z
		aT = J
		aW = g
		goto k
	}
	gM = b9
bf:
	oK = m.G1
	if oK == 0 {
		goto bg
	}
	ca = gM
	cb = ar
	dG = d
bh:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(h == 14) != 0 {
		goto bi
	}
	dI = dG
bj:
	pi = m.G1
	if pi == 0 {
		ax = ca
		X = cb
		Y = e
		Z = j
		aa = i
		C = dI
		ab = c
		T = z
		L = J
		goto b
	}
	dJ = ca
	ce = cb
	gV = e
	bj = j
	cf = i
	cg = dI
	gW = c
	bk = z
	ch = J
bk:
	pj = m.G1
	if pj == 0 {
		goto bl
	}
	gX = dJ
	gY = gV
	gZ = gW
bm:
	ax = gX
	X = ce
	Y = gY
	Z = bj
	aa = cf
	C = cg
	ab = gZ
	T = bk
	L = ch
b:
	pk = m.G1
	if pk == 0 {
		goto bn
	}
	ac = ax
	ad = X
	ae = Y
	af = Z
	ag = aa
	ah = C
	ai = ab
	aj = T
	ak = L
c:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(h == 15) != 0 {
		goto bo
	}
bp:
	qb = m.G1
	if qb == 0 {
		ay = ac
		aN = ad
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		az = ai
		aS = aj
		aT = ak
		aW = g
		goto k
	}
	dV = ac
	dW = ad
	dX = ae
	dY = af
	dZ = ag
	d0 = ah
	d1 = ai
	d2 = aj
	d3 = ak
	d6 = g
u:
	qc = m.G1
	if qc == 0 {
		goto bq
	}
	hx = dX
	hy = d1
	hR = d6
br:
	ck = dV
	cl = dW
	bs = hx
	d4 = dY
	cm = dZ
	cn = d0
	co = hy
	cp = d2
	cq = d3
	aV = hR
v:
	qd = m.G1
	qe = m.G1
	if qe != 0 {
		goto bs
	}
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+17)))
	aL = hz
	hA = base.B2i32(qf&144 == 0)
bt:
	if hA != 0 {
		goto bu
	}
	hB = 1
bv:
	if hB != 0 {
		goto bw
	}
bx:
	qM = m.G1
	if qM == 0 {
		goto by
	}
w:
	qO = m.G1
	if qO != 0 {
		goto bz
	}
	hJ = bs
bA:
	ay = hJ
	aN = cl
	aO = bs
	aP = aL
	aQ = cm
	aR = cn
	az = co
	aS = cp
	aT = cq
	aW = aV
k:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(h == 17) != 0 {
		goto bB
	}
bC:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(h == 18) != 0 {
		goto bD
	}
o:
	m.StepsLeft = b
	return
H:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 56
	hW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(E)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+36))
	q2 = *(*int64)(unsafe.Add(a, uint32(E)+40))
	q3 = *(*int64)(unsafe.Add(a, uint32(E)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	am = hX
	d8 = h6
	w = hY
	d9 = hZ
	ea = h0
	eb = h1
	ec = h2
	O = h3
	ed = h4
	U = h5
	hL = q2
	hM = q3
	goto I
a:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = u
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = t
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bt
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 56
	m.StepsLeft = b
	return
J:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	h = id
	goto K
L:
	hN = 1
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+16)))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef)+16)))
	hO = hN<<(uint(base.I64_extend_i32_u(cr))%64) | hN<<(uint(base.I64_extend_i32_u(eg))%64)
	hP = hO & -6148914691236517206
	if hP != 0 {
		goto o
	}
	as = cr
	cs = base.B2i32(cr&2 == 0)
	at = eg
	au = ef
	P = ee
	aU = hP
	bt = hO
	goto M
N:
	if cs != 0 {
		goto bE
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	ih = base.B2i32(eh != 1)
	if eh == 1 {
		ii = *(*int32)(unsafe.Add(a, uint32(P)+12))
		aY = as
		aA = ih
		D = at
		A = au
		f = ii
		goto j
	}
bE:
	ei = 0
	aX = base.B2i32(as&16 == ei)
	if aX == ei {
		goto bF
	}
	el = 0
	ct = as & 1
	if ct != 0 {
		aY = ct
		aA = aX
		D = at
		A = au
		f = el
		goto j
	}
	cu = ct
	cv = aX
	cw = el
	goto O
bF:
	ej = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ij = base.B2i32(as&1024 == 0)
	if as&1024 == 0 {
		aY = ij
		aA = aX
		D = at
		A = au
		f = ej
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = ek
	aA = aX
	D = at
	A = au
	f = ej + ek
	goto j
P:
	il = m.G1
	if il == 2 {
		goto bG
	}
	bu = P
	bv = 1
bH:
	is = m.G1
	it = m.G1
	if it == 2 {
		goto bI
	}
	eo = 0
bJ:
	if base.B2i32(is == 0)|base.B2i32(eo == 0) != 0 {
		goto bK
	}
	ep = bv
bL:
	iC = m.G1
	if iC == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iN = m.G1
	if iN == 1 {
		k = cu
		l = w
		n = cv
		o = at
		p = au
		q = P
		r = O
		s = cw
		t = U
		v = aU
		u = 0
		goto a
	}
	er = cx
	goto Q
bG:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 8
	ip = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(en)))
	ir = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bu = iq
	bv = ir
	goto bH
bN:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bu
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = bv
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	cx = 0
	goto p
bI:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	eo = iz
	goto bJ
bK:
	m.StepsLeft = b - 1
	iA = Fn1676(m, bu, bv)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto bN
	}
	ep = iA
	goto bL
bM:
	if ep != 0 {
		iD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
		cx = iD
		goto p
	}
	cx = 0
	goto p
R:
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(es)+16)))
	et = iP
	eu = es
	goto S
T:
	cy = aY
	goto U
V:
	if cy != 0 {
		goto bO
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	iS = base.B2i32(ev != 1)
	if ev == 1 {
		iT = *(*int32)(unsafe.Add(a, uint32(A)+12))
		by = iS
		Q = aA
		d = iT
		goto m
	}
bO:
	cz = D & 65535
	ew = 0
	aZ = base.B2i32(D&16 == ew)
	if aZ == ew {
		goto bP
	}
	cA = cz & 1
	if cA != 0 {
		dV = cA
		dW = w
		dX = aZ
		dY = D
		dZ = A
		d0 = P
		d1 = O
		d2 = f
		d3 = U
		d6 = aU
		goto u
	}
	cB = cA
	cC = aZ
	goto W
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(A)+12))
	iU = base.B2i32(cz&1024 == 0)
	if cz&1024 == 0 {
		by = iU
		Q = aZ
		d = ex
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	by = ey
	Q = aZ
	d = ex + ey
	goto m
X:
	iW = m.G1
	if iW == 2 {
		goto bQ
	}
	bw = A
	bx = 1
bR:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto bS
	}
	eA = 0
bT:
	if base.B2i32(i3 == 0)|base.B2i32(eA == 0) != 0 {
		goto bU
	}
	eB = bx
bV:
	jd = m.G1
	if jd == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eD = 1
	jo = m.G1
	if jo == eD {
		k = cB
		l = w
		n = cC
		o = D
		p = A
		q = P
		r = O
		s = f
		t = U
		v = aU
		u = eD
		goto a
	}
	eE = cD
	goto Y
bQ:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 8
	i0 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bw = i1
	bx = i2
	goto bR
bX:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bw
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = bx
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 8
	cD = 0
	goto q
bS:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eA = ja
	goto bT
bU:
	m.StepsLeft = b - 1
	jb = Fn1676(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto bX
	}
	eB = jb
	goto bV
bW:
	if eB != 0 {
		je = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cD = je
		goto q
	}
	cD = 0
	goto q
Z:
	jq = base.B2i32(d <= 0)
	if d <= 0 {
		dV = jq
		dW = w
		dX = Q
		dY = D
		dZ = A
		d0 = d
		d1 = O
		d2 = f
		d3 = U
		d6 = aU
		goto u
	}
	hQ = bt & -281474976776194
	bz = base.B2i32(hQ != 0)
	g = hQ
	goto aa
ab:
	if bz != 0 {
		fn = bz
		cV = D
		av = U
		goto aj
	}
	js = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = js
	goto ac
ad:
	a0 = 0
	ju = m.G1
	if ju == 2 {
		goto bY
	}
	x = bA
	eF = a0
	eG = a0
	cE = a0
	bB = a0
bZ:
	jE = m.G1
	if jE == 2 {
		goto b0
	}
	cF = a0
b1:
	jL = m.G1
	if jL == 0 {
		goto b2
	}
	an = eF
	bC = eG
b3:
	jM = m.G1
	if jM == 0 {
		goto b4
	}
	aB = bC
	bD = cE
b5:
	jO = m.G1
	if jO == 0 {
		goto b6
	}
	bE = bD
	bF = bB
b7:
	jQ = m.G1
	eL = 0
	if base.B2i32(jQ == eL)|base.B2i32(cF == eL) != 0 {
		goto b8
	}
	cH = an
b9:
	jT = m.G1
	if jT == 0 {
		goto ca
	}
	eP = cH
	eQ = aB
cb:
	bG = eP
	bH = eQ
	cI = bE
	cJ = bF
x:
	jZ = m.G1
	if jZ == 0 {
		goto cc
	}
	bI = bG
	eR = bH
	eS = cI
	cK = cJ
cd:
	j2 = m.G1
	if j2 == 0 {
		goto ce
	}
cf:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(cF == 1) != 0 {
		goto cg
	}
	eU = cK
ch:
	eV = eU
ci:
	j8 = m.G1
	if j8 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ki = m.G1
	if ki == 1 {
		k = bA
		l = w
		n = Q
		o = D
		p = A
		q = d
		r = O
		s = f
		t = U
		v = g
		u = 2
		goto a
	}
	bJ = aC
	goto ae
bY:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 20
	jy = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(a1)))
	jA = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	x = jz
	eF = jD
	eG = jA
	cE = jB
	bB = jC
	goto bZ
y:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = e0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = x
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = eZ
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 20
	aC = 0
	goto d
b0:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cF = jK
	goto b1
b2:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	an = eH
	bC = base.B2i32(eH&18 == 0)
	goto b3
b4:
	if bC != 0 {
		bI = an
		eR = bC
		eS = cE
		cK = bB
		goto cd
	}
	jN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aB = jN
	bD = base.B2i32(an&1024 == 0)
	goto b5
b6:
	if bD != 0 {
		bG = an
		bH = aB
		cI = bD
		cJ = bB
		goto x
	}
	cG = 0
	jP = *(*int32)(unsafe.Add(a, uint32(x)))
	eI = jP + aB
	if eI <= cG {
		goto ck
	}
	eK = eI
cl:
	bE = eK
	bF = cG
	goto b7
ck:
	eJ = 1
	if an&16 == 0 {
		bG = an
		bH = aB
		cI = eJ
		cJ = cG
		goto x
	}
	eK = eJ
	goto cl
b8:
	eM = 1
	m.StepsLeft = b - 1
	jR = Fn1725(m, x, bE, eM)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == eM {
		eW = an
		eX = aB
		eY = bE
		eZ = bF
		e0 = 0
		goto y
	}
	cH = jR
	goto b9
ca:
	if cH != 0 {
		eV = bF
		goto ci
	}
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if eN != 0 {
		goto cm
	}
cn:
	jW = *(*int32)(unsafe.Add(a, uint32(x)))
	jX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = jW + jX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = eO
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	eP = jY & -1537
	eQ = eO
	goto cb
cm:
	jU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	base.MemoryFill(m, jU+jV, int32(0), eN)
	goto cn
cc:
	j0 = bG | 16
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(j0)
	if bH != 0 {
		j1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aC = j1
		goto d
	}
	aC = 0
	goto d
ce:
	eT = 514
	if bI&eT != eT {
		goto co
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if j3 == 1 {
		j4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aC = j4
		goto d
	}
co:
	if bI&1 == 0 {
		goto cf
	}
	aC = 0
	goto d
cg:
	cL = 1
	m.StepsLeft = b - 1
	j6 = Fn1676(m, x, cL)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == cL {
		eW = bI
		eX = eR
		eY = eS
		eZ = cK
		e0 = cL
		goto y
	}
	eU = j6
	goto ch
cj:
	aC = eV
	goto d
af:
	kk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = kk
	goto ag
ah:
	a4 = 0
	km = m.G1
	if km == 2 {
		goto cp
	}
	y = a3
	e1 = a4
	e2 = a4
	cM = a4
	bK = a4
cq:
	kw = m.G1
	if kw == 2 {
		goto cr
	}
	cN = a4
cs:
	kD = m.G1
	if kD == 0 {
		goto ct
	}
	ao = e1
	bL = e2
cu:
	kE = m.G1
	if kE == 0 {
		goto cv
	}
	aD = bL
	bM = cM
cw:
	kG = m.G1
	if kG == 0 {
		goto cx
	}
	bN = bM
	bO = bK
cy:
	kI = m.G1
	e7 = 0
	if base.B2i32(kI == e7)|base.B2i32(cN == e7) != 0 {
		goto cz
	}
	cP = ao
cA:
	kL = m.G1
	if kL == 0 {
		goto cB
	}
	fb = cP
	fc = aD
cC:
	bP = fb
	bQ = fc
	cQ = bN
	cR = bO
z:
	kR = m.G1
	if kR == 0 {
		goto cD
	}
	bR = bP
	fd = bQ
	fe = cQ
	cS = cR
cE:
	kU = m.G1
	if kU == 0 {
		goto cF
	}
cG:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(cN == 1) != 0 {
		goto cH
	}
	fg = cS
cI:
	fh = fg
cJ:
	k0 = m.G1
	if k0 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	la = m.G1
	if la == 1 {
		k = a3
		l = w
		n = Q
		o = bJ
		p = A
		q = d
		r = O
		s = f
		t = U
		v = g
		u = 3
		goto a
	}
	cU = aE
	goto ai
cp:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 20
	kq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(a5)))
	ks = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	kv = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	y = kr
	e1 = kv
	e2 = ks
	cM = kt
	bK = ku
	goto cq
A:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = fm
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fl
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 20
	aE = 0
	goto e
cr:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	cN = kC
	goto cs
ct:
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	ao = e3
	bL = base.B2i32(e3&18 == 0)
	goto cu
cv:
	if bL != 0 {
		bR = ao
		fd = bL
		fe = cM
		cS = bK
		goto cE
	}
	kF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = kF
	bM = base.B2i32(ao&1024 == 0)
	goto cw
cx:
	if bM != 0 {
		bP = ao
		bQ = aD
		cQ = bM
		cR = bK
		goto z
	}
	cO = 0
	kH = *(*int32)(unsafe.Add(a, uint32(y)))
	e4 = kH + aD
	if e4 <= cO {
		goto cL
	}
	e6 = e4
cM:
	bN = e6
	bO = cO
	goto cy
cL:
	e5 = 1
	if ao&16 == 0 {
		bP = ao
		bQ = aD
		cQ = e5
		cR = cO
		goto z
	}
	e6 = e5
	goto cM
cz:
	e8 = 1
	m.StepsLeft = b - 1
	kJ = Fn1725(m, y, bN, e8)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == e8 {
		fi = ao
		fj = aD
		fk = bN
		fl = bO
		fm = 0
		goto A
	}
	cP = kJ
	goto cA
cB:
	if cP != 0 {
		fh = bO
		goto cJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e9 != 0 {
		goto cN
	}
cO:
	kO = *(*int32)(unsafe.Add(a, uint32(y)))
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fa = kO + kP
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fa
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	fb = kQ & -1537
	fc = fa
	goto cC
cN:
	kM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	base.MemoryFill(m, kM+kN, int32(0), e9)
	goto cO
cD:
	kS = bP | 16
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(kS)
	if bQ != 0 {
		kT = *(*int32)(unsafe.Add(a, uint32(y)+8))
		aE = kT
		goto e
	}
	aE = 0
	goto e
cF:
	ff = 514
	if bR&ff != ff {
		goto cP
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if kV == 1 {
		kW = *(*int32)(unsafe.Add(a, uint32(y)+8))
		aE = kW
		goto e
	}
cP:
	if bR&1 == 0 {
		goto cG
	}
	aE = 0
	goto e
cH:
	cT = 1
	m.StepsLeft = b - 1
	kY = Fn1676(m, y, cT)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == cT {
		fi = bR
		fj = fd
		fk = fe
		fl = cS
		fm = cT
		goto A
	}
	fg = kY
	goto cI
cK:
	aE = fh
	goto e
ak:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	ld = base.B2i32(bt&281474976776193 != 0)
	if bt&281474976776193 != 0 {
		fA = ld
		R = w
		a9 = Q
		ba = cV
		W = cW
		de = O
		B = av
		goto ay
	}
	cX = 0
	bS = base.B2i32(cW == cX)
	cY = cX
	ap = cW
	aw = cX
	goto al
am:
	if bS != 0 {
		bV = bS
		aF = Q
		aq = cY
		goto n
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	bU = 514
	lf = base.B2i32(bT&bU != bU)
	if bT&bU != bU {
		cZ = lf
		goto B
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	fp = base.B2i32(fo != 1)
	if fo != 1 {
		cZ = fp
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bV = bT
	aF = fp
	aq = lg
	goto n
B:
	fq = 0
	c0 = bT & 1
	if c0 != 0 {
		bV = c0
		aF = cZ
		aq = fq
		goto n
	}
	c1 = c0
	c2 = cZ
	c3 = fq
	goto an
ao:
	fr = 1
	m.StepsLeft = b - 1
	li = Fn1676(m, ap, fr)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == fr {
		k = c1
		l = w
		n = c2
		o = c3
		p = ap
		q = d
		r = aw
		s = f
		t = av
		v = g
		u = 4
		goto a
	}
	fs = li
	goto ap
aq:
	V = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ll = base.B2i32(V == 0)
	if V == 0 {
		fz = ll
		c8 = V
		c9 = aF
		da = aq
		db = ap
		dc = aw
		dd = av
		goto aw
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+16)))
	ft = 514
	if a7&ft != ft {
		goto cQ
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	lm = base.B2i32(fu != 1)
	if fu == 1 {
		ln = *(*int32)(unsafe.Add(a, uint32(V)+8))
		bX = lm
		bY = V
		bZ = aF
		b0 = aq
		b1 = a7
		b2 = aw
		a8 = ln
		goto t
	}
cQ:
	fv = 0
	c4 = a7 & 1
	if c4 != 0 {
		ac = fv
		ad = V
		ae = c4
		af = aq
		ag = a7
		ah = d
		ai = aw
		aj = f
		ak = av
		goto c
	}
	c5 = fv
	bW = V
	c6 = c4
	c7 = a7
	goto ar
as:
	fw = 1
	m.StepsLeft = b - 1
	lp = Fn1676(m, bW, fw)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == fw {
		k = c5
		l = bW
		n = c6
		o = aq
		p = c7
		q = d
		r = aw
		s = f
		t = av
		v = g
		u = 5
		goto a
	}
	fx = lp
	goto at
au:
	if a8 != 0 {
		dJ = bX
		ce = bY
		gV = bZ
		bj = b0
		cf = b1
		cg = d
		gW = b2
		bk = f
		ch = a8
		goto bk
	}
	fy = 0
	goto av
ax:
	ac = 0
	ad = c8
	ae = c9
	af = da
	ag = db
	ah = d
	ai = dc
	aj = f
	ak = dd
	goto c
az:
	G = fA
	goto aA
aB:
	m.StepsLeft = b - 1
	lv = Fn1796(m, W)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		k = G
		l = R
		n = a9
		o = ba
		p = W
		q = d
		r = de
		s = f
		t = B
		v = g
		u = 6
		goto a
	}
	b3 = lv
	goto aC
aD:
	if b3 != 0 {
		c = b3
		goto aH
	}
	b4 = 0
	goto aE
aF:
	fB = 0
	lz = m.G1
	if lz == 2 {
		goto cR
	}
	aG = am
	df = fB
cS:
	lG = m.G1
	if lG == 2 {
		goto cT
	}
	dg = fB
cU:
	lN = m.G1
	lO = m.G1
	if lO != 0 {
		goto cV
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+17)))
	bb = fD
	fE = base.B2i32(lP&144 == 0)
cW:
	if fE != 0 {
		goto cX
	}
	fF = 1
cY:
	if fF != 0 {
		goto cZ
	}
c0:
	lU = m.G1
	if lU == 0 {
		goto c1
	}
c2:
	dh = bb
c3:
	lW = m.G1
	if lW == 0 {
		goto c4
	}
	H = aG
	di = dh
c5:
	lY = m.G1
	if lY == 0 {
		goto c6
	}
	dj = di
c7:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(dg == 1) != 0 {
		goto c8
	}
c9:
	l8 = m.G1
	if l8 == 0 {
		goto da
	}
f:
	mj = m.G1
	if mj == 1 {
		k = G
		l = R
		n = a9
		o = ba
		p = W
		q = d
		r = b4
		s = f
		t = B
		v = g
		u = 7
		goto a
	}
	goto aG
cR:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 8
	lD = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(fC)))
	lF = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	aG = lE
	df = lF
	goto cS
C:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = fQ
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fO
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = fP
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 8
	goto f
cT:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	dg = lM
	goto cU
cV:
	bb = df
	fE = df
	goto cW
cX:
	fF = lN
	goto cY
cZ:
	lQ = m.G1
	fG = 0
	if base.B2i32(lQ == fG)|base.B2i32(dg == fG) != 0 {
		goto db
	}
dc:
	lS = m.G1
	if lS == 0 {
		goto dd
	}
	goto c0
db:
	m.StepsLeft = b - 1
	Fn1729(m, bb)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		fO = aG
		fP = bb
		fQ = 0
		goto C
	}
	goto dc
dd:
	lT = *(*int32)(unsafe.Add(a, uint32(aG)))
	dh = lT
	goto c3
c1:
	lV = 1
	*(*uint16)(unsafe.Add(a, uint32(bb)+16)) = uint16(lV)
	goto c2
c4:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 7
	fH = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+83)))
	H = fH
	di = lX
	goto c5
c6:
	if di != 0 {
		goto f
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+84)))
	if lZ != 0 {
		goto f
	}
	l3 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+83)) = uint8(l3)
	l4 = *(*int32)(unsafe.Add(a, uint32(H)+220))
	if 0 < l4 {
		goto de
	}
df:
	fI = 0
	*(*uint16)(unsafe.Add(a, uint32(H)+332)) = uint16(fI)
	l5 = *(*int32)(unsafe.Add(a, uint32(H)+328))
	*(*int32)(unsafe.Add(a, uint32(H)+328)) = l5 + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+288))
	if fJ == fI {
		goto f
	}
	dj = fJ
	goto c7
de:
	*(*int32)(unsafe.Add(a, uint32(H)+320)) = 1
	goto df
c8:
	m.StepsLeft = b - 1
	Fn1724(m, dj, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	fK = 1
	l7 = m.G1
	if l7 == fK {
		fO = H
		fP = dj
		fQ = fK
		goto C
	}
	goto c9
da:
	fL = *(*int32)(unsafe.Add(a, uint32(H)+288))
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = 7
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+164))
	if fM == 0 {
		goto f
	}
	bc = fM
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 7
	l9 = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	*(*int32)(unsafe.Add(a, uint32(bc)+40)) = l9 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+164))
	if fN != 0 {
		bc = fN
		goto dg
	}
	goto f
aI:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	fT = 514
	dk = base.B2i32(fS&fT != fT)
	bd = fS
	goto aJ
aK:
	if dk != 0 {
		goto dh
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	mn = base.B2i32(fU != 1)
	if fU == 1 {
		mo = *(*int32)(unsafe.Add(a, uint32(c)+8))
		fX = mn
		j = mo
		goto aO
	}
dh:
	dl = bd & 1
	if dl != 0 {
		ac = G
		ad = R
		ae = dl
		af = bd
		ag = W
		ah = d
		ai = c
		aj = f
		ak = B
		goto c
	}
	dm = dl
	goto aL
aM:
	fV = 1
	m.StepsLeft = b - 1
	mq = Fn1676(m, c, fV)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == fV {
		k = G
		l = R
		n = dm
		o = bd
		p = W
		q = d
		r = c
		s = f
		t = B
		v = g
		u = 8
		goto a
	}
	fW = mq
	goto aN
aP:
	mt = base.B2i32(j == 0)
	if j == 0 {
		ac = G
		ad = R
		ae = mt
		af = j
		ag = W
		ah = d
		ai = c
		aj = f
		ak = B
		goto c
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	dn = base.B2i32(fY&2 == 0)
	i = fY
	goto aQ
aR:
	if dn != 0 {
		goto di
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	mv = base.B2i32(fZ != 1)
	if fZ == 1 {
		mw = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aH = mv
		z = mw
		goto l
	}
di:
	if i&16 != 0 {
		goto dj
	}
	f2 = 0
	do = i & 1
	if do != 0 {
		aH = do
		z = f2
		goto l
	}
	dp = do
	dq = f2
	goto aS
dj:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mx = base.B2i32(i&1024 == 0)
	if i&1024 == 0 {
		aH = mx
		z = f0
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = f1
	z = f0 + f1
	goto l
aT:
	mz = m.G1
	if mz == 2 {
		goto dk
	}
	b5 = c
	b6 = 1
dl:
	mG = m.G1
	mH = m.G1
	if mH == 2 {
		goto dm
	}
	f4 = 0
dn:
	if base.B2i32(mG == 0)|base.B2i32(f4 == 0) != 0 {
		goto do
	}
	f5 = b6
dp:
	mQ = m.G1
	if mQ == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m1 = m.G1
	if m1 == 1 {
		k = G
		l = R
		n = dp
		o = j
		p = i
		q = d
		r = c
		s = dq
		t = B
		v = g
		u = 9
		goto a
	}
	f7 = dr
	goto aU
dk:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 8
	mD = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(f3)))
	mF = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	b5 = mE
	b6 = mF
	goto dl
dr:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = b5
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = b6
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 8
	dr = 0
	goto r
dm:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	f4 = mN
	goto dn
do:
	m.StepsLeft = b - 1
	mO = Fn1676(m, b5, b6)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		goto dr
	}
	f5 = mO
	goto dp
dq:
	if f5 != 0 {
		mR = *(*int32)(unsafe.Add(a, uint32(b5)+12))
		dr = mR
		goto r
	}
	dr = 0
	goto r
aV:
	m3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	be = m3
	goto aW
aX:
	m.StepsLeft = b - 1
	m5 = Fn1796(m, be)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		k = G
		l = be
		n = aH
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 10
		goto a
	}
	e = m5
	goto aY
aZ:
	if e == 0 {
		ac = G
		ad = be
		ae = e
		af = j
		ag = i
		ah = d
		ai = c
		aj = z
		ak = B
		goto c
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	f9 = 514
	ds = base.B2i32(f8&f9 != f9)
	ar = f8
	goto a0
a1:
	if ds != 0 {
		goto ds
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m9 = base.B2i32(ga != 1)
	if ga == 1 {
		na = *(*int32)(unsafe.Add(a, uint32(e)+8))
		dz = m9
		J = na
		goto ba
	}
ds:
	b7 = base.B2i32(ar&1 == 0)
	goto a2
a3:
	if b7 != 0 {
		dy = b7
		goto a7
	}
	b8 = e
	goto a4
a5:
	gb = 0
	nd = m.G1
	if nd == 2 {
		goto dt
	}
	aI = am
	dt = gb
du:
	nk = m.G1
	if nk == 2 {
		goto dv
	}
	du = gb
dw:
	nr = m.G1
	ns = m.G1
	if ns != 0 {
		goto dx
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+17)))
	bf = gd
	ge = base.B2i32(nt&144 == 0)
dy:
	if ge != 0 {
		goto dz
	}
	gf = 1
dA:
	if gf != 0 {
		goto dB
	}
dC:
	ny = m.G1
	if ny == 0 {
		goto dD
	}
dE:
	dv = bf
dF:
	nA = m.G1
	if nA == 0 {
		goto dG
	}
	I = aI
	dw = dv
dH:
	nC = m.G1
	if nC == 0 {
		goto dI
	}
	dx = dw
dJ:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(du == 1) != 0 {
		goto dK
	}
dL:
	nJ = m.G1
	if nJ == 0 {
		goto dM
	}
g:
	nU = m.G1
	if nU == 1 {
		k = b8
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 11
		goto a
	}
	goto a6
dt:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 8
	nh = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(gc)))
	nj = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	aI = ni
	dt = nj
	goto du
D:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = gr
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gp
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = gq
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	goto g
dv:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	du = nq
	goto dw
dx:
	bf = dt
	ge = dt
	goto dy
dz:
	gf = nr
	goto dA
dB:
	nu = m.G1
	gg = 0
	if base.B2i32(nu == gg)|base.B2i32(du == gg) != 0 {
		goto dN
	}
dO:
	nw = m.G1
	if nw == 0 {
		goto dP
	}
	goto dC
dN:
	m.StepsLeft = b - 1
	Fn1729(m, bf)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		gp = aI
		gq = bf
		gr = 0
		goto D
	}
	goto dO
dP:
	nx = *(*int32)(unsafe.Add(a, uint32(aI)))
	dv = nx
	goto dF
dD:
	nz = 1
	*(*uint16)(unsafe.Add(a, uint32(bf)+16)) = uint16(nz)
	goto dE
dG:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = 7
	gh = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+83)))
	I = gh
	dw = nB
	goto dH
dI:
	if dw != 0 {
		goto g
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+84)))
	if nD != 0 {
		goto g
	}
	nE = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+83)) = uint8(nE)
	nF = *(*int32)(unsafe.Add(a, uint32(I)+220))
	if 0 < nF {
		goto dQ
	}
dR:
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+332)) = uint16(gi)
	nG = *(*int32)(unsafe.Add(a, uint32(I)+328))
	*(*int32)(unsafe.Add(a, uint32(I)+328)) = nG + 1
	gj = *(*int32)(unsafe.Add(a, uint32(I)+288))
	if gj == gi {
		goto g
	}
	dx = gj
	goto dJ
dQ:
	*(*int32)(unsafe.Add(a, uint32(I)+320)) = 1
	goto dR
dK:
	m.StepsLeft = b - 1
	Fn1724(m, dx, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	gk = 1
	nI = m.G1
	if nI == gk {
		gp = I
		gq = dx
		gr = gk
		goto D
	}
	goto dL
dM:
	gl = *(*int32)(unsafe.Add(a, uint32(I)+288))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = 7
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+164))
	if gm == 0 {
		goto g
	}
	bg = gm
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = 7
	nK = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	*(*int32)(unsafe.Add(a, uint32(bg)+40)) = nK + 1
	gn = *(*int32)(unsafe.Add(a, uint32(bg)+164))
	if gn != 0 {
		bg = gn
		goto dS
	}
	goto g
a8:
	gt = 1
	m.StepsLeft = b - 1
	nX = Fn1676(m, e, gt)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == gt {
		k = dy
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = B
		v = g
		u = 12
		goto a
	}
	gu = nX
	goto a9
bb:
	if J != 0 {
		gM = dz
		goto bf
	}
	b9 = e
	goto bc
bd:
	gv = 0
	n1 = m.G1
	if n1 == 2 {
		goto dT
	}
	aJ = am
	dA = gv
dU:
	n8 = m.G1
	if n8 == 2 {
		goto dV
	}
	dB = gv
dW:
	of = m.G1
	og = m.G1
	if og != 0 {
		goto dX
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+17)))
	bh = gx
	gy = base.B2i32(oh&144 == 0)
dY:
	if gy != 0 {
		goto dZ
	}
	gz = 1
d0:
	if gz != 0 {
		goto d1
	}
d2:
	om = m.G1
	if om == 0 {
		goto d3
	}
d4:
	dC = bh
d5:
	oo = m.G1
	if oo == 0 {
		goto d6
	}
	K = aJ
	dD = dC
d7:
	oq = m.G1
	if oq == 0 {
		goto d8
	}
	dE = dD
d9:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(dB == 1) != 0 {
		goto ea
	}
eb:
	ox = m.G1
	if ox == 0 {
		goto ec
	}
h:
	oI = m.G1
	if oI == 1 {
		k = b9
		l = ar
		n = e
		o = j
		p = i
		q = d
		r = c
		s = z
		t = J
		v = g
		u = 13
		goto a
	}
	goto be
dT:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 8
	n5 = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	n7 = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	aJ = n6
	dA = n7
	goto dU
E:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = gK
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gI
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = gJ
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	goto h
dV:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	dB = oe
	goto dW
dX:
	bh = dA
	gy = dA
	goto dY
dZ:
	gz = of
	goto d0
d1:
	oi = m.G1
	gA = 0
	if base.B2i32(oi == gA)|base.B2i32(dB == gA) != 0 {
		goto ed
	}
ee:
	ok = m.G1
	if ok == 0 {
		goto ef
	}
	goto d2
ed:
	m.StepsLeft = b - 1
	Fn1729(m, bh)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		gI = aJ
		gJ = bh
		gK = 0
		goto E
	}
	goto ee
ef:
	ol = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dC = ol
	goto d5
d3:
	on = 1
	*(*uint16)(unsafe.Add(a, uint32(bh)+16)) = uint16(on)
	goto d4
d6:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = 7
	gB = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+83)))
	K = gB
	dD = op
	goto d7
d8:
	if dD != 0 {
		goto h
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(K)+84)))
	if or != 0 {
		goto h
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+83)) = uint8(os)
	ot = *(*int32)(unsafe.Add(a, uint32(K)+220))
	if 0 < ot {
		goto eg
	}
eh:
	gC = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+332)) = uint16(gC)
	ou = *(*int32)(unsafe.Add(a, uint32(K)+328))
	*(*int32)(unsafe.Add(a, uint32(K)+328)) = ou + 1
	gD = *(*int32)(unsafe.Add(a, uint32(K)+288))
	if gD == gC {
		goto h
	}
	dE = gD
	goto d9
eg:
	*(*int32)(unsafe.Add(a, uint32(K)+320)) = 1
	goto eh
ea:
	m.StepsLeft = b - 1
	Fn1724(m, dE, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	gE = 1
	ow = m.G1
	if ow == gE {
		gI = K
		gJ = dE
		gK = gE
		goto E
	}
	goto eb
ec:
	gF = *(*int32)(unsafe.Add(a, uint32(K)+288))
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = 7
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+164))
	if gG == 0 {
		goto h
	}
	bi = gG
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 7
	oy = *(*int32)(unsafe.Add(a, uint32(bi)+40))
	*(*int32)(unsafe.Add(a, uint32(bi)+40)) = oy + 1
	gH = *(*int32)(unsafe.Add(a, uint32(bi)+164))
	if gH != 0 {
		bi = gH
		goto ei
	}
	goto h
bg:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if S&2 == 0 {
		goto ej
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	oL = base.B2i32(gN != 1)
	if gN == 1 {
		oM = *(*int32)(unsafe.Add(a, uint32(e)+12))
		ax = oL
		X = S
		Y = e
		Z = j
		aa = i
		C = oM
		ab = c
		T = z
		L = J
		goto b
	}
ej:
	if S&16 != 0 {
		goto ek
	}
	gQ = 0
	dF = S & 1
	if dF != 0 {
		ax = dF
		X = S
		Y = e
		Z = j
		aa = i
		C = gQ
		ab = c
		T = z
		L = J
		goto b
	}
	ca = dF
	cb = S
	dG = gQ
	goto bh
ek:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oN = base.B2i32(S&1024 == 0)
	if S&1024 == 0 {
		ax = oN
		X = S
		Y = e
		Z = j
		aa = i
		C = gO
		ab = c
		T = z
		L = J
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = gP
	X = S
	Y = e
	Z = j
	aa = i
	C = gO + gP
	ab = c
	T = z
	L = J
	goto b
bi:
	oP = m.G1
	if oP == 2 {
		goto el
	}
	cc = e
	cd = 1
em:
	oW = m.G1
	oX = m.G1
	if oX == 2 {
		goto en
	}
	gS = 0
eo:
	if base.B2i32(oW == 0)|base.B2i32(gS == 0) != 0 {
		goto ep
	}
	gT = cd
eq:
	o6 = m.G1
	if o6 == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ph = m.G1
	if ph == 1 {
		k = ca
		l = cb
		n = e
		o = j
		p = i
		q = dG
		r = c
		s = z
		t = J
		v = g
		u = 14
		goto a
	}
	dI = dH
	goto bj
el:
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS - 8
	oT = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(oT)))
	oU = *(*int32)(unsafe.Add(a, uint32(gR)))
	oV = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	cc = oU
	cd = oV
	goto em
es:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = 0
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cc
	*(*int32)(unsafe.Add(a, uint32(gU)+4)) = cd
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 8
	dH = 0
	goto s
en:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	gS = o3
	goto eo
ep:
	m.StepsLeft = b - 1
	o4 = Fn1676(m, cc, cd)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		goto es
	}
	gT = o4
	goto eq
er:
	if gT != 0 {
		o7 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
		dH = o7
		goto s
	}
	dH = 0
	goto s
bl:
	ci = 0
	if bk == ci {
		goto et
	}
	bl = 0
	if bj == bl {
		ac = bl
		ad = ce
		ae = bl
		af = bj
		ag = cf
		ah = cg
		ai = ci
		aj = bk
		ak = ch
		goto c
	}
	gX = bl
	gY = bl
	gZ = ci
	goto bm
et:
	ax = dJ
	X = ce
	Y = 0
	Z = bj
	aa = cf
	C = cg
	ab = ci
	T = bk
	L = ch
	goto b
bn:
	g0 = base.B2i32(C <= T)
	if g0 == 0 {
		goto eu
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	g1 = X
	dK = 1
	bm = Z
	g2 = aa
	cj = T
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if pm == pl {
		goto ew
	}
ex:
	dP = 1
	bn = bm + dP
	bo = cj + dP
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto ez
	}
	g6 = 1
	g7 = bo - g6
	pq = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if pq < -64 {
		bn = bn + g6
		bo = g7
		goto ey
	}
	bp = g7
eA:
	g8 = bo - 2
	pr = base.B2i32(C < bp)
	if C < bp {
		g1 = bp
		dK = dK + dP
		bm = bn
		g2 = bo
		cj = g8
		goto ev
	}
	g9 = pr
	ha = bp
	hb = 0
	hc = bn
	hd = bo
	he = g8
eB:
	ck = g9
	cl = ha
	bs = Y
	d4 = hc
	cm = hd
	cn = C
	co = ab
	cp = he
	cq = L
	aV = base.I64_extend_i32_u(hb)
	goto v
eu:
	ck = g0
	cl = X
	bs = Y
	d4 = Z
	cm = aa
	cn = C
	co = ab
	cp = T
	cq = L
	aV = 0
	goto v
ew:
	if C != 0 {
		goto eC
	}
eD:
	dO = 0
eE:
	pp = base.B2i32(dO == 0)
	if dO == 0 {
		g9 = pp
		ha = g1
		hb = dK
		hc = bm
		hd = g2
		he = cj
		goto eB
	}
	goto ex
eC:
	dL = bm
	dM = L
	g3 = C
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	g4 = pn - po
	if g4 != 0 {
		dO = g4
		goto eE
	}
	dN = 1
	g5 = g3 - dN
	if g5 != 0 {
		dL = dL + dN
		dM = dM + dN
		g3 = g5
		goto eF
	}
	goto eD
ez:
	bp = cj
	goto eA
bo:
	hf = 0
	pt = m.G1
	if pt == 2 {
		goto eG
	}
	aK = am
	dQ = hf
eH:
	pA = m.G1
	if pA == 2 {
		goto eI
	}
	dR = hf
eJ:
	pH = m.G1
	pI = m.G1
	if pI != 0 {
		goto eK
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aK)))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+17)))
	bq = hh
	hi = base.B2i32(pJ&144 == 0)
eL:
	if hi != 0 {
		goto eM
	}
	hj = 1
eN:
	if hj != 0 {
		goto eO
	}
eP:
	pO = m.G1
	if pO == 0 {
		goto eQ
	}
eR:
	dS = bq
eS:
	pQ = m.G1
	if pQ == 0 {
		goto eT
	}
	N = aK
	dT = dS
eU:
	pS = m.G1
	if pS == 0 {
		goto eV
	}
	dU = dT
eW:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(dR == 1) != 0 {
		goto eX
	}
eY:
	pZ = m.G1
	if pZ == 0 {
		goto eZ
	}
i:
	qa = m.G1
	if qa == 1 {
		k = ac
		l = ad
		n = ae
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		v = g
		u = 15
		goto a
	}
	goto bp
eG:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 8
	px = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(hg)))
	pz = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	aK = py
	dQ = pz
	goto eH
F:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = hu
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hs
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = ht
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 8
	goto i
eI:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	dR = pG
	goto eJ
eK:
	bq = dQ
	hi = dQ
	goto eL
eM:
	hj = pH
	goto eN
eO:
	pK = m.G1
	hk = 0
	if base.B2i32(pK == hk)|base.B2i32(dR == hk) != 0 {
		goto e0
	}
e1:
	pM = m.G1
	if pM == 0 {
		goto e2
	}
	goto eP
e0:
	m.StepsLeft = b - 1
	Fn1729(m, bq)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		hs = aK
		ht = bq
		hu = 0
		goto F
	}
	goto e1
e2:
	pN = *(*int32)(unsafe.Add(a, uint32(aK)))
	dS = pN
	goto eS
eQ:
	pP = 1
	*(*uint16)(unsafe.Add(a, uint32(bq)+16)) = uint16(pP)
	goto eR
eT:
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = 7
	hl = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+83)))
	N = hl
	dT = pR
	goto eU
eV:
	if dT != 0 {
		goto i
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+84)))
	if pT != 0 {
		goto i
	}
	pU = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+83)) = uint8(pU)
	pV = *(*int32)(unsafe.Add(a, uint32(N)+220))
	if 0 < pV {
		goto e3
	}
e4:
	hm = 0
	*(*uint16)(unsafe.Add(a, uint32(N)+332)) = uint16(hm)
	pW = *(*int32)(unsafe.Add(a, uint32(N)+328))
	*(*int32)(unsafe.Add(a, uint32(N)+328)) = pW + 1
	hn = *(*int32)(unsafe.Add(a, uint32(N)+288))
	if hn == hm {
		goto i
	}
	dU = hn
	goto eW
e3:
	*(*int32)(unsafe.Add(a, uint32(N)+320)) = 1
	goto e4
eX:
	m.StepsLeft = b - 1
	Fn1724(m, dU, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ho = 1
	pY = m.G1
	if pY == ho {
		hs = N
		ht = dU
		hu = ho
		goto F
	}
	goto eY
eZ:
	hp = *(*int32)(unsafe.Add(a, uint32(N)+288))
	*(*int32)(unsafe.Add(a, uint32(hp)+12)) = 7
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+164))
	if hq == 0 {
		goto i
	}
	br = hq
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 7
	p0 = *(*int32)(unsafe.Add(a, uint32(br)+40))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = p0 + 1
	hr = *(*int32)(unsafe.Add(a, uint32(br)+164))
	if hr != 0 {
		br = hr
		goto e5
	}
	goto i
bq:
	hw = 0
	hx = hw
	hy = hw
	hR = 1
	goto br
bs:
	aL = d4
	hA = am
	goto bt
bu:
	hB = qd
	goto bv
bw:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(h == 16) != 0 {
		goto e6
	}
e7:
	qL = m.G1
	if qL == 0 {
		goto w
	}
	goto bx
e6:
	hC = 0
	qh = m.G1
	if qh == 2 {
		goto e8
	}
	aM = aL
	d7 = aV
e9:
	qn = m.G1
	if qn == 2 {
		goto fa
	}
	hE = hC
fb:
	qu = m.G1
	qv = m.G1
	if qv != 0 {
		goto fc
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	hF = base.B2i32(qw&144 == 0)
fd:
	if hF != 0 {
		goto fe
	}
	hG = 1
ff:
	d5 = 0
	qx = m.G1
	if base.B2i32(qx == d5)|base.B2i32(hE == d5) != 0 {
		goto fg
	}
	hH = d5
fh:
	if hH != 0 {
		goto fi
	}
fj:
	qz = m.G1
	if qz == 0 {
		goto fk
	}
G:
	qK = m.G1
	if qK == 1 {
		k = ck
		l = cl
		n = bs
		o = aL
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		v = aV
		u = 16
		goto a
	}
	goto e7
e8:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 12
	ql = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(hD)))
	q4 = *(*int64)(unsafe.Add(a, uint32(hD)+4))
	aM = qm
	d7 = q4
	goto e9
fl:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = aM
	*(*int64)(unsafe.Add(a, uint32(hI)+4)) = d7
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 12
	goto G
fa:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	hE = qt
	goto fb
fc:
	hF = hC
	goto fd
fe:
	hG = qu
	goto ff
fg:
	hH = hG
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn1729(m, aM)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		goto fl
	}
	goto fj
fk:
	qA = 4
	*(*uint16)(unsafe.Add(a, uint32(aM)+16)) = uint16(qA)
	*(*int64)(unsafe.Add(a, uint32(aM))) = d7
	goto G
by:
	qN = 4
	*(*uint16)(unsafe.Add(a, uint32(aL)+16)) = uint16(qN)
	*(*int64)(unsafe.Add(a, uint32(aL))) = aV
	goto w
bz:
	hJ = ck
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1786(m, az)
	a = m.M
	b = m.StepsLeft
	qQ = m.G1
	if qQ == 1 {
		k = ay
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = az
		s = aS
		t = aT
		v = aW
		u = 17
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1786(m, ay)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		k = ay
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = az
		s = aS
		t = aT
		v = aW
		u = 18
		goto a
	}
	goto o
	goto o
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dv, dw, dx, dy, dz, y, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, d, c, aM, f, bv, cj, ak, ck, bw, I, B, C int32
	var h, dN, dO, dP, dQ, dR, dS, dT, i, dU, dV, bx, dW, al, e, dX int32
	var cl, cm, dY, dZ, J, d0, d1, aN, d2, d3, cn, d4, j, d5, d6, am int32
	var d7, co, d8, d9, ea, aO, eb, cp, cq, ec, cr, T, ed, ee, ef, g int32
	var eg, cs, ct, eh, aP, an, ei, ej, ek, aQ, el, em, aR, U, en, eo int32
	var ep, aS, eq, aT, er, cu, cv, cw, cx, V, W, cy, es, et, aU, ao int32
	var eu, ev, ew, aV, ex, ey, by, cz, aW, cA, cB, cC, cD, cE, cF, aX int32
	var aY, aZ, ez, eA, a0, eB, eC, eD, bz, eE, X, Y, Z, aa, eF, eG int32
	var a1, eH, eI, a2, eJ, eK, eL, bA, eM, eN, cG, eO, eP, cH, cI, cJ int32
	var cK, bB, eQ, eR, a3, eS, eT, a4, bC, bD, bE, bF, eU, cL, cM, cN int32
	var z, cO, ap, aq, eV, cP, eW, cQ, eX, a5, ar, D, eY, eZ, e0, as int32
	var e1, cR, e2, cS, cT, L, cU, cV, cW, e3, e4, a6, at, ab, K, e5 int32
	var e6, e7, a7, e8, cX, a8, a9, e9, N, au, cY, cZ, c0, ba, bG, bb int32
	var bH, bI, fa, fb, av, O, P, fc, fd, c1, bc, c2, c3, bJ, bK, fe int32
	var aw, bd, be, bf, bg, ff, c4, bL, bh, ac, ax, ay, fg, fh, Q, ad int32
	var fi, fj, fk, ae, fl, fm, bi, fn, bj, bM, bN, c5, bk, bl, c6, c7 int32
	var bO, bm, bP, c8, c9, da, db, bQ, bR, bS, bT, bU, dc, fo, bV, bW int32
	var bX, bY, R, bZ, dd, de, fp, fq, fr, fs, ft, fu, fv, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, fw, df, az, aA, aB, af, aC, aD, aE int32
	var aF, aG, aH, fx, fy, fz, k, l, n, o, p, q, r, s, t, u int32
	var v, fA, fB, fC, fD, fE, fF, A, fG, fH, fI int32
	var fJ, E, dg, ca, bn, dh, di, bo, dj, bp, ag, cb, aI, aJ, fK, fL float64
	var dk, ah, fM, cc, cd, bq, br, fN, dl, dm, dn, fO, do, dp, fP, dq float64
	var ce, dr, fQ, ds, cf, ai, cg, aK, w float64
	var fR, S, dt, F, fS, fT, bs, fU, bt, du, bu, aj, ch, G, fV, ci int64
	var aL, x int64
	_, _ = eN, eO
	H = 0
	dv = m.G1
	if dv == 2 {
		goto j
	}
	d = l0
	c = l1
	aM = l2
	f = l3
	bv = l4
	cj = H
	ak = H
	ck = H
	bw = H
	I = H
	B = H
	C = H
	h = H
	E = float64(0)
	S = 0
k:
	dN = m.G1
	if dN == 2 {
		goto l
	}
	i = H
m:
	dU = m.G1
	if dU == 0 {
		goto n
	}
	al = cj
	e = ck
o:
	dX = m.G1
	cl = 0
	if base.B2i32(dX == cl)|base.B2i32(i == cl) != 0 {
		goto p
	}
	J = bw
q:
	d0 = m.G1
	if d0 == 0 {
		goto r
	}
	aN = al
s:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	j = ak
u:
	d5 = m.G1
	if d5 == 0 {
		goto v
	}
	am = aN
w:
	d7 = m.G1
	if am != 0 {
		goto x
	}
	co = 1
y:
	if co != 0 {
		goto z
	}
	cq = am
A:
	ec = m.G1
	if ec == 0 {
		goto B
	}
	T = cq
	F = S
C:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	g = J
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	aP = T
	an = I
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aQ = aP
I:
	el = m.G1
	if el == 0 {
		goto J
	}
	aR = aQ
	U = an
K:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
	aS = aR
M:
	eq = m.G1
	if eq == 0 {
		goto N
	}
	aT = aS
	ca = E
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	cv = U
	cw = B
Q:
	cx = aT
	V = cv
	W = cw
	cy = C
	bn = ca
	bs = F
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto S
	}
	aU = cx
	ao = cy
T:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
	aV = aU
V:
	ex = m.G1
	if ex == 0 {
		goto W
	}
	cB = aV
	cC = V
	cD = W
	cE = ao
	dj = bn
	du = bs
X:
	cF = cB
	aX = cC
	aY = cD
	aZ = cE
	bp = dj
	bu = du
Y:
	ez = m.G1
	if ez == 0 {
		goto Z
	}
	a0 = cF
aa:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	bz = a0
ac:
	eE = m.G1
	if eE == 0 {
		a4 = bz
		bC = j
		bD = aX
		bE = aY
		bF = aZ
		cb = bp
		ch = bu
		goto ad
	}
	X = bz
	Y = aX
	Z = aY
	aa = aZ
	ag = bp
	aj = bu
d:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
	a1 = j
af:
	eH = m.G1
	if eH == 0 {
		goto ag
	}
	a2 = a1
ah:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 8) != 0 {
		goto ai
	}
	bA = a2
aj:
	eM = m.G1
	if eM == 0 {
		goto ak
	}
	cI = bA
	cJ = Y
al:
	cK = cI
	bB = cJ
am:
	eQ = m.G1
	if eQ == 0 {
		goto an
	}
	a3 = cK
ao:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
aq:
	a4 = X
	bC = a3
	bD = bB
	bE = Z
	bF = aa
	cb = ag
	ch = aj
ad:
	eU = m.G1
	if a4 != 0 {
		goto ar
	}
	cL = 1
as:
	if cL == 0 {
		az = d
		aA = c
		aB = f
		af = a4
		aC = bC
		aD = g
		aE = bD
		aF = bE
		aG = bF
		aH = h
		aK = cb
		aL = ch
		goto b
	}
	cM = a4
	cN = bC
	z = g
	cO = bD
	ap = bE
	aq = bF
	aI = cb
	G = ch
at:
	eV = m.G1
	if eV == 0 {
		goto au
	}
	a5 = cM
	ar = cN
	D = cO
av:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 10) != 0 {
		goto aw
	}
	as = a5
ax:
	e1 = m.G1
	if e1 == 0 {
		goto ay
	}
	cS = ar
az:
	cT = as
	L = cS
	cU = ap
	cV = aq
	cW = h
	aJ = aI
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto aB
	}
	a6 = cT
	at = cU
	ab = cV
	K = cW
aC:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 11) != 0 {
		goto aD
	}
	a7 = a6
aE:
	e8 = m.G1
	if e8 == 0 {
		goto aF
	}
	a8 = a7
	a9 = at
aG:
	e9 = m.G1
	if e9 == 0 {
		goto aH
	}
	bb = a8
	bH = a9
	bI = ab
aI:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(i == 12) != 0 {
		goto aJ
	}
	dk = aJ
aK:
	av = bb
	O = bH
	P = bI
	ah = dk
c:
	fc = m.G1
	if fc == 0 {
		goto aL
	}
	bJ = av
	bK = L
	cd = ah
aM:
	fe = m.G1
	if fe == 0 {
		bL = bJ
		bh = bK
		ac = O
		ax = P
		ay = K
		br = cd
		goto aN
	}
	aw = bJ
	bd = bK
	be = O
	bf = P
	bg = K
	bq = cd
f:
	ff = m.G1
	if aw != 0 {
		goto aO
	}
	c4 = 1
aP:
	if c4 == 0 {
		az = d
		aA = c
		aB = f
		af = aw
		aC = bd
		aD = z
		aE = D
		aF = be
		aG = bf
		aH = bg
		aK = bq
		aL = G
		goto b
	}
	bL = aw
	bh = bd
	ac = be
	ax = bf
	ay = bg
	br = bq
aN:
	fg = m.G1
	if fg == 0 {
		goto aQ
	}
	Q = d
	ad = f
aR:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(i == 13) != 0 {
		goto aS
	}
	ae = bL
aT:
	fl = m.G1
	fm = m.G1
	if fm != 0 {
		goto aU
	}
	if ae != 0 {
		az = Q
		aA = c
		aB = ad
		af = ae
		aC = bh
		aD = z
		aE = D
		aF = ac
		aG = ax
		aH = ay
		aK = br
		aL = G
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if bi <= 0 {
		goto aV
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fN = *(*float64)(unsafe.Add(a, uint32(z)+8))
	dl = base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(fn), float64(0.75)), fN), float64(0.25))
	bj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bi == 1 {
		goto aW
	}
	bM = bi & 1
	bN = bi & 2147483646
	dm = base.F64_mul(dl, float64(1.2))
	c5 = 0
	bk = bj
	bl = D
	dn = float64(0)
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 8
	fO = *(*float64)(unsafe.Add(a, uint32(bk+c6)))
	do = *(*float64)(unsafe.Add(a, uint32(bl+c6)))
	dp = float64(2.2)
	fP = *(*float64)(unsafe.Add(a, uint32(bk)))
	dq = *(*float64)(unsafe.Add(a, uint32(bl)))
	ce = base.F64_add(base.F64_mul(fO, base.F64_div(base.F64_mul(do, dp), base.F64_add(dm, do))), base.F64_add(base.F64_mul(fP, base.F64_div(base.F64_mul(dq, dp), base.F64_add(dm, dq))), dn))
	c7 = 16
	bO = bk + c7
	bm = c5 + 2
	if bN != bm {
		c5 = bm
		bk = bO
		bl = bl + c7
		dn = ce
		goto aX
	}
	if bM == 0 {
		bQ = bm
		bR = bN
		bS = bj
		bT = bO
		bU = bM
		cf = ce
		goto g
	}
	bP = bm
	c8 = bN
	c9 = bO
	da = bM
	dr = ce
aY:
	db = bP << 3
	fQ = *(*float64)(unsafe.Add(a, uint32(db+bj)))
	ds = *(*float64)(unsafe.Add(a, uint32(db+D)))
	bQ = bP
	bR = c8
	bS = bj
	bT = c9
	bU = da
	cf = base.F64_add(base.F64_mul(fQ, base.F64_div(base.F64_mul(ds, float64(2.2)), base.F64_add(base.F64_mul(dl, float64(1.2)), ds))), dr)
g:
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+17)))
	bV = bQ
	bW = bR
	bX = bS
	bY = bT
	R = dc
	bZ = bU
	ai = cf
	dd = base.B2i32(fo&144 == 0)
aZ:
	if dd != 0 {
		goto a0
	}
	de = 1
a1:
	if de != 0 {
		goto a2
	}
a3:
	fs = m.G1
	if fs == 0 {
		goto a4
	}
h:
	fu = m.G1
	if fu == 0 {
		goto a5
	}
	b0 = bV
	b1 = bW
	b2 = bX
	b3 = bY
	b4 = R
	b5 = z
	b6 = D
	b7 = bZ
	b8 = ax
	b9 = ay
	cg = ai
	ci = G
i:
	fw = m.G1
	if fw != 0 {
		goto a6
	}
	df = 7
a7:
	az = b0
	aA = b1
	aB = b2
	af = df
	aC = b4
	aD = b5
	aE = b6
	aF = b7
	aG = b8
	aH = b9
	aK = cg
	aL = ci
b:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 15) != 0 {
		goto a8
	}
e:
	fz = m.G1
	if fz == 0 {
		goto a9
	}
ba:
	m.StepsLeft = b
	return
j:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 68
	dz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fJ = *(*float64)(unsafe.Add(a, uint32(y)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dI = *(*int32)(unsafe.Add(a, uint32(y)+44))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+48))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+52))
	fR = *(*int64)(unsafe.Add(a, uint32(y)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(y)+64))
	dM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = dA
	c = dM
	aM = dB
	f = dC
	bv = dD
	cj = dE
	ak = dF
	ck = dG
	bw = dH
	I = dI
	B = dJ
	C = dK
	h = dL
	E = fJ
	S = fR
	goto k
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = v
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = e
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = t
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = u
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 68
	m.StepsLeft = b
	return
l:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	i = dT
	goto m
n:
	dV = m.G0
	bx = dV - 32
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(d)+60))
	al = dW
	e = bx
	goto o
p:
	cm = 0
	m.StepsLeft = b - 1
	dY = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = d
		l = c
		n = f
		o = al
		p = ak
		q = bw
		r = I
		s = B
		t = C
		u = h
		w = E
		x = S
		v = cm
		goto a
	}
	J = dY
	goto q
r:
	if J != 0 {
		cM = al
		cN = ak
		z = J
		cO = I
		ap = B
		aq = C
		aI = E
		G = S
		goto at
	}
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dt
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dt
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = d1
	goto s
t:
	m.StepsLeft = b - 1
	d3 = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cn = 1
	d4 = m.G1
	if d4 == cn {
		k = d
		l = c
		n = f
		o = aN
		p = ak
		q = J
		r = I
		s = B
		t = C
		u = h
		w = E
		x = S
		v = cn
		goto a
	}
	j = d3
	goto u
v:
	d6 = *(*int32)(unsafe.Add(a, _consts[50]))
	am = d6
	goto w
x:
	co = d7
	goto y
z:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 2) != 0 {
		goto bb
	}
	aO = am
bc:
	eb = m.G1
	if aO != 0 {
		goto bd
	}
	cp = 1
be:
	if cp == 0 {
		b0 = d
		b1 = c
		b2 = f
		b3 = aO
		b4 = j
		b5 = J
		b6 = I
		b7 = B
		b8 = C
		b9 = h
		cg = E
		ci = S
		goto i
	}
	cq = aO
	goto A
bb:
	m.StepsLeft = b - 1
	d9 = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = d
		l = c
		n = f
		o = am
		p = j
		q = J
		r = I
		s = B
		t = C
		u = h
		w = E
		x = S
		v = 2
		goto a
	}
	aO = d9
	goto bc
bd:
	cp = eb
	goto be
B:
	cr = j<<4 + 24
	T = cr
	F = base.I64_extend_i32_u(cr)
	goto C
D:
	m.StepsLeft = b - 1
	ee = Fn1668(m, F)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = d
		l = c
		n = f
		o = T
		p = j
		q = J
		r = I
		s = B
		t = C
		u = h
		w = E
		x = F
		v = 3
		goto a
	}
	g = ee
	goto E
F:
	if g == 0 {
		b0 = d
		b1 = c
		b2 = f
		b3 = T
		b4 = j
		b5 = g
		b6 = I
		b7 = B
		b8 = C
		b9 = h
		cg = E
		ci = F
		goto i
	}
	if T != 0 {
		goto bf
	}
bg:
	cs = 24
	ct = g + cs
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j<<3 + ct
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = e + cs
	an = eh
	goto G
bf:
	base.MemoryFill(m, g, int32(0), T)
	goto bg
H:
	m.StepsLeft = b - 1
	ej = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = d
		l = c
		n = f
		o = aP
		p = j
		q = g
		r = an
		s = B
		t = C
		u = h
		w = E
		x = F
		v = 4
		goto a
	}
	aQ = ej
	goto I
J:
	if aQ != 0 {
		X = aQ
		Y = an
		Z = B
		aa = C
		ag = E
		aj = F
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = e + 16
	U = em
	goto K
L:
	m.StepsLeft = b - 1
	eo = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, -1, aR)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		k = d
		l = c
		n = f
		o = aR
		p = j
		q = g
		r = U
		s = B
		t = C
		u = h
		w = E
		x = F
		v = 5
		goto a
	}
	aS = eo
	goto M
N:
	if aS != 0 {
		X = aS
		Y = U
		Z = B
		aa = C
		ag = E
		aj = F
		goto d
	}
	fS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	fT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dg = base.F64_div(base.F64_convert_i64_s(fS), base.F64_convert_i64_s(fT))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = dg
	aT = base.B2i32(j <= 0)
	ca = dg
	goto O
P:
	if aT != 0 {
		cF = aT
		aX = U
		aY = B
		aZ = C
		bp = ca
		bu = F
		goto Y
	}
	cu = 0
	cv = cu
	cw = cu
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aU = e + 8
	ao = et
	goto T
U:
	m.StepsLeft = b - 1
	ev = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, V, aU, 1274)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		k = d
		l = c
		n = f
		o = aU
		p = j
		q = g
		r = V
		s = W
		t = ao
		u = h
		w = bn
		x = bs
		v = 6
		goto a
	}
	aV = ev
	goto V
W:
	if aV != 0 {
		X = aV
		Y = V
		Z = W
		aa = ao
		ag = bn
		aj = bs
		goto d
	}
	fU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dh = float64(0.5)
	m.StepsLeft = b - 1
	di = Fn9783(m, base.F64_div(base.F64_add(base.F64_convert_i64_s(fU-bt), dh), base.F64_add(base.F64_convert_i64_s(bt), dh)))
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(g)+16))
	by = base.F64_le(di, float64(0))
	if by != 0 {
		goto bh
	}
	bo = di
bi:
	*(*float64)(unsafe.Add(a, uint32(W+ey))) = bo
	cz = W + 8
	aW = V + 1
	cA = base.B2i32(aW != j)
	if aW != j {
		cx = cA
		V = aW
		W = cz
		cy = by
		bn = bo
		bs = bt
		goto R
	}
	cB = cA
	cC = aW
	cD = cz
	cE = by
	dj = bo
	du = bt
	goto X
bh:
	bo = float64(1e-06)
	goto bi
Z:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a0 = eA
	goto aa
ab:
	m.StepsLeft = b - 1
	eC = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, g, 1146)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		k = d
		l = c
		n = f
		o = a0
		p = j
		q = g
		r = aX
		s = aY
		t = aZ
		u = h
		w = bp
		x = bu
		v = 7
		goto a
	}
	bz = eC
	goto ac
ae:
	eG = *(*int32)(unsafe.Add(a, _consts[37]))
	a1 = base.B2i32(eG == 0)
	goto af
ag:
	if a1 != 0 {
		cK = a1
		bB = Y
		goto am
	}
	eI = *(*int32)(unsafe.Add(a, _consts[38]))
	a2 = eI
	goto ah
ai:
	m.StepsLeft = b - 1
	eK = m.T0[a2].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		k = d
		l = c
		n = f
		o = X
		p = a2
		q = g
		r = Y
		s = Z
		t = aa
		u = h
		w = ag
		x = aj
		v = 8
		goto a
	}
	bA = eK
	goto aj
ak:
	eN = 18698216
	cG = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = cG - bA
	eO = 18698252
	eP = *(*int32)(unsafe.Add(a, _consts[40]))
	cH = eP - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = cH
	cI = cH
	cJ = cG
	goto al
an:
	eR = *(*int32)(unsafe.Add(a, _consts[41]))
	a3 = eR
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		k = d
		l = c
		n = f
		o = X
		p = a3
		q = g
		r = bB
		s = Z
		t = aa
		u = h
		w = ag
		x = aj
		v = 9
		goto a
	}
	goto aq
ar:
	cL = eU
	goto as
au:
	cP = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	cQ = eW << 3
	if cQ != 0 {
		goto bj
	}
bk:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = e + 4
	ar = eX
	D = cP
	goto av
bj:
	base.MemoryFill(m, cP, int32(0), cQ)
	goto bk
aw:
	m.StepsLeft = b - 1
	eZ = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		k = d
		l = c
		n = f
		o = a5
		p = ar
		q = z
		r = D
		s = ap
		t = aq
		u = h
		w = aI
		x = G
		v = 10
		goto a
	}
	as = eZ
	goto ax
ay:
	if as != 0 {
		aw = as
		bd = ar
		be = ap
		bf = aq
		bg = h
		bq = aI
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e2 = base.B2i32(cR <= 0)
	if cR <= 0 {
		aw = as
		bd = e2
		be = ap
		bf = aq
		bg = h
		bq = aI
		goto f
	}
	cS = 0
	goto az
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a6 = e + 24
	at = e + 16
	ab = e + 8
	K = e4
	goto aC
aD:
	m.StepsLeft = b - 1
	e6 = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, L, a6, at, ab)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		k = d
		l = c
		n = f
		o = a6
		p = L
		q = z
		r = D
		s = at
		t = ab
		u = K
		w = aJ
		x = G
		v = 11
		goto a
	}
	a7 = e6
	goto aE
aF:
	if a7 != 0 {
		az = d
		aA = c
		aB = f
		af = a7
		aC = L
		aD = z
		aE = D
		aF = at
		aG = ab
		aH = K
		aK = aJ
		aL = G
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = cX
	a9 = base.B2i32(cX < f)
	goto aG
aH:
	if a9 == 0 {
		av = a8
		O = a9
		P = ab
		ah = float64(1)
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(a8<<2+bv)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(N)+16)))
	cY = 0
	cZ = base.B2i32(au&8 == cY)
	if cZ == cY {
		goto bl
	}
	c0 = 0
	ba = base.B2i32(au&36 == c0)
	if ba == c0 {
		goto bm
	}
	bG = au & 18
	if bG == 0 {
		av = N
		O = bG
		P = ba
		ah = float64(0)
		goto c
	}
	bb = N
	bH = bG
	bI = ba
	goto aI
bl:
	fK = *(*float64)(unsafe.Add(a, uint32(N)))
	av = N
	O = au
	P = cZ
	ah = fK
	goto c
bm:
	fV = *(*int64)(unsafe.Add(a, uint32(N)))
	av = N
	O = au
	P = ba
	ah = base.F64_convert_i64_s(fV)
	goto c
aJ:
	m.StepsLeft = b - 1
	fL = Fn1675(m, bb)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		k = d
		l = c
		n = f
		o = bb
		p = L
		q = z
		r = D
		s = bH
		t = bI
		u = K
		w = aJ
		x = G
		v = 12
		goto a
	}
	dk = fL
	goto aK
aL:
	fd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c1 = D + fd<<3
	fM = *(*float64)(unsafe.Add(a, uint32(c1)))
	cc = base.F64_add(ah, fM)
	*(*float64)(unsafe.Add(a, uint32(c1))) = cc
	bc = L + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = base.B2i32(bc < c2)
	if bc < c2 {
		cT = c3
		L = bc
		cU = O
		cV = P
		cW = K
		aJ = cc
		goto aA
	}
	bJ = c3
	bK = bc
	cd = cc
	goto aM
aO:
	c4 = ff
	goto aP
aQ:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Q = fh
	ad = e + 24
	goto aR
aS:
	m.StepsLeft = b - 1
	fj = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, -1, ad)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = Q
		l = c
		n = ad
		o = bL
		p = bh
		q = z
		r = D
		s = ac
		t = ax
		u = ay
		w = br
		x = G
		v = 13
		goto a
	}
	ae = fj
	goto aT
aU:
	bV = Q
	bW = c
	bX = ad
	bY = ae
	R = bh
	bZ = ac
	ai = br
	dd = Q
	goto aZ
aV:
	bQ = Q
	bR = c
	bS = ad
	bT = ae
	bU = ac
	cf = float64(0)
	goto g
aW:
	bP = 0
	c8 = c
	c9 = ae
	da = ac
	dr = float64(0)
	goto aY
a0:
	de = fl
	goto a1
a2:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(i == 14) != 0 {
		goto bn
	}
bo:
	fr = m.G1
	if fr == 0 {
		goto h
	}
	goto a3
bn:
	m.StepsLeft = b - 1
	Fn1729(m, R)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = bV
		l = bW
		n = bX
		o = bY
		p = R
		q = z
		r = D
		s = bZ
		t = ax
		u = ay
		w = ai
		x = G
		v = 14
		goto a
	}
	goto bo
a4:
	ft = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(ft)
	goto h
a5:
	if base.F64_ne(ai, ai) != 0 {
		goto e
	}
	fv = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(fv)
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_neg(ai)
	goto e
a6:
	df = b3
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3001(m, aM, af)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		k = az
		l = aA
		n = aB
		o = af
		p = aC
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		w = aK
		x = aL
		v = 15
		goto a
	}
	goto e
a9:
	m.G0 = e + 32
	goto ba
}
func Fn3000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, fL, fM, fN, fO, fP, o, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, c, bN, cX, cY, s, E, cZ, bO, i, j, k, f1, f2, f3 int32
	var f4, f5, f6, f7, p, f8, f9, c0, bP, bQ, d, ga, Y, c1, c2, aN int32
	var bR, aO, gb, e, bS, bT, bU, gc, bV, aP, gd, bW, c3, ge, c4, bX int32
	var l, aQ, gf, gg, aR, gh, aS, gi, c5, aT, gj, bY, Z, c6, c7, c8 int32
	var c9, bZ, da, db, dc, b0, dd, de, gk, aq, df, dg, aU, b1, gl, dh int32
	var gm, gn, aV, gp, di, dj, dk, dl, gq, dm, F, G, aW, gr, gs, aX int32
	var gt, dn, b2, gu, aY, gv, do, H, dp, gw, aZ, gx, a0, gy, dq, a1 int32
	var gz, b3, aa, dr, ds, dt, du, b4, dv, dw, dx, b5, dy, dz, gA, ar int32
	var dA, b6, dB, a2, b7, as, gB, gC, dC, gD, ab, gE, U, at, au, gF int32
	var g, gG, gH, a3, gI, a4, gJ, dD, a5, gK, b8, ac, dE, dF, dG, dH int32
	var b9, dI, dJ, dK, ca, dL, dM, gL, av, dN, dO, a6, cb, cc, gM, gN int32
	var gO, a7, gP, dP, dQ, ad, ae, aw, gQ, dR, dS, O, P, a8, gR, dT int32
	var gS, dU, dV, cd, ce, gT, h, gU, gV, a9, gW, ba, gX, dW, bb, gY int32
	var cf, af, dX, dY, dZ, d0, cg, d1, d2, d3, ch, d4, d5, gZ, ax, d6 int32
	var d7, bc, ci, cj, g0, g1, g2, bd, g3, d8, d9, ck, cl, cm, g4, ag int32
	var be, bf, n, g5, bg, g6, ea, I, eb, g7, bh, g8, bi, g9, ec, bj int32
	var ha, cn, ah, ed, ee, ef, eg, co, eh, ei, ej, cp, ek, el, hb, ay int32
	var em, cq, en, bk, az, aA, hc, hd, he, aB, hf, aC, bl, bm, hg, eo int32
	var ep, cr, hh, eq, hi, cs, bn, hj, er, bo, es, et, eu, ev, ew, hk int32
	var hl, hm, hn, aD, aE, ai, aj, Q, ho, hp, hq, R, hr, ex, hs, bp int32
	var ct, ht, hu, hv, hw, hx, hy, bq, br, bs, ak, hz, hA, hB, cu, hC int32
	var al, bt, hD, ey, ez, V, cv, eA, eB, eC, eD, eE, eF, eG, eH, cw int32
	var cx, bu, bv, bw, hE, hF, aF, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, hG, eS, f, W, S, J, K, L, N, hH, hI, hJ, bx, hK, eT int32
	var T, aG, hL, eU, cy, hM, cz, eV, t, eW, hN, by, hO, bz, hP, eX int32
	var bA, hQ, cA, am, eY, eZ, e0, e1, cB, e2, e3, e4, cC, e5, e6, hR int32
	var aH, e7, e8, e9, bB, cD, cE, hS, hT, hU, bC, hV, fa, fb, cF, cG int32
	var cH, hW, bD, an, aI, hX, q, hY, bE, hZ, bF, h0, fc, bG, h1, cI int32
	var ao, fd, fe, ff, fg, cJ, fh, fi, fj, cK, fk, fl, h2, aJ, cL, fm int32
	var bH, cM, cN, h3, h4, h5, bI, h6, fn, fo, cO, cP, cQ, h7, fp, aK int32
	var fq, fr, h8, fs, ft, u, fu, h9, bJ, ia, bK, ib, fv, bL, ic, cR int32
	var ap, fw, fx, fy, fz, cS, fA, fB, fC, cT, fD, fE, id, aL, fF, cU int32
	var fG, fH, cV, fI, ie, ig, ih, bM, ii, fJ, fK, cW, ij, aM, ik, v int32
	var w, x, y, z, A, B, C, D, il, im, in, io, ip, iq, r, ir int32
	var is, it int32
	X = 0
	fL = m.G1
	if fL == 2 {
		goto G
	}
	c = l0
	bN = l1
	cX = l2
	cY = l3
	s = l4
	E = l5
	cZ = X
	bO = X
	i = X
	j = X
	k = X
H:
	f1 = m.G1
	if f1 == 2 {
		goto I
	}
	p = X
J:
	f8 = m.G1
	if f8 == 0 {
		goto K
	}
	bP = bN
	bQ = cX
	d = cY
L:
	ga = m.G1
	if ga == 0 {
		goto M
	}
	e = bP
	bS = bQ
	bT = cZ
	bU = bO
N:
	gc = m.G1
	if gc == 0 {
		goto O
	}
	bX = bS
	l = bT
	aQ = bU
P:
	gf = m.G1
	if gf == 0 {
		goto Q
	}
	aU = bX
	b1 = aQ
R:
	gl = m.G1
	dh = 0
	if base.B2i32(gl == dh)|base.B2i32(p == dh) != 0 {
		goto S
	}
	aV = aU
T:
	gp = m.G1
	if gp == 0 {
		goto U
	}
	dj = aV
V:
	dk = dj
	dl = b1
W:
	gq = m.G1
	if gq == 0 {
		goto X
	}
	dm = l
Y:
	F = dk
	G = dm
	aW = dl
t:
	gr = m.G1
	if gr == 0 {
		goto Z
	}
	aX = aW
aa:
	gt = m.G1
	if gt == 0 {
		goto ab
	}
	b2 = aX
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	a2 = F
	b7 = G
	as = b2
ae:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(p == 1) != 0 {
		goto af
	}
	ab = b7
ag:
	gE = m.G1
	if gE == 0 {
		goto ah
	}
	U = a2
	at = ab
	au = as
u:
	gF = m.G1
	if gF == 0 {
		goto ai
	}
	a6 = U
	cb = at
	cc = au
aj:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(p == 2) != 0 {
		goto ak
	}
	a7 = a6
al:
	gP = m.G1
	if gP == 0 {
		goto am
	}
	dQ = a7
an:
	ad = dQ
	ae = cb
	aw = cc
v:
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	O = ad
	P = ae
	a8 = aw
x:
	gR = m.G1
	if gR == 0 {
		goto ap
	}
	cd = s
	ce = a8
aq:
	gT = m.G1
	if gT == 0 {
		goto ar
	}
	bc = O
	ci = cd
	cj = P
as:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(p == 3) != 0 {
		goto at
	}
	bd = bc
au:
	g3 = m.G1
	if g3 == 0 {
		goto av
	}
	d9 = bd
aw:
	ck = d9
	cl = ci
	cm = cj
y:
	g4 = m.G1
	if g4 == 0 {
		goto ax
	}
ay:
	ag = ck
	be = cl
	bf = cm
	n = ce
z:
	g5 = m.G1
	if g5 == 0 {
		goto az
	}
	bk = ag
	az = be
	aA = bf
aA:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(p == 4) != 0 {
		goto aB
	}
	aB = bk
aC:
	hf = m.G1
	if hf == 0 {
		goto aD
	}
	aC = aB
	bl = az
	bm = aA
A:
	hg = m.G1
	if hg == 0 {
		goto aE
	}
aF:
	eo = aC
	ep = bl
	cr = bm
aG:
	hh = m.G1
	if hh == 0 {
		goto aH
	}
	cs = eo
	bn = ep
aI:
	hj = m.G1
	if bn != 0 {
		goto aJ
	}
	er = 1
aK:
	if er != 0 {
		goto aL
	}
	eM = cs
	eN = bn
	eO = cr
	eP = i
	eQ = j
	eR = k
aM:
	hG = m.G1
	if hG != 0 {
		goto aN
	}
	eS = 0
aO:
	f = eS
	W = eN
	S = eO
	J = n
	K = eP
	L = eQ
	N = eR
b:
	hH = m.G1
	if hH == 0 {
		goto aP
	}
	bx = W
aQ:
	hK = m.G1
	if hK == 0 {
		goto aR
	}
	T = bx
	aG = S
aS:
	hL = m.G1
	if hL == 0 {
		goto aT
	}
	cy = e
aU:
	hM = m.G1
	if hM == 0 {
		goto aV
	}
	bB = cy
	cD = f
	cE = T
aW:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(p == 7) != 0 {
		goto aX
	}
	bC = cD
aY:
	hV = m.G1
	if hV == 0 {
		goto aZ
	}
	fb = bC
a0:
	cF = bB
	cG = fb
	cH = cE
B:
	hW = m.G1
	if hW == 0 {
		goto a1
	}
a2:
	bD = cF
	an = cG
	aI = cH
C:
	hX = m.G1
	if hX == 0 {
		goto a3
	}
	bH = bD
	cM = an
	cN = aI
a4:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 8) != 0 {
		goto a5
	}
	bI = cM
a6:
	h6 = m.G1
	if h6 == 0 {
		goto a7
	}
	fo = bI
a8:
	cO = bH
	cP = fo
	cQ = cN
D:
	h7 = m.G1
	if h7 == 0 {
		goto a9
	}
ba:
	fp = cO
	aK = cP
	fq = cQ
	fr = aG
bb:
	h8 = m.G1
	if h8 == 0 {
		goto bc
	}
	fH = fp
	cV = aK
	fI = fq
bd:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(p == 9) != 0 {
		goto be
	}
	bM = cV
bf:
	ii = m.G1
	if ii == 0 {
		goto bg
	}
	fK = bM
bh:
	cW = fK
E:
	ij = m.G1
	if ij == 0 {
		goto bi
	}
bj:
	aM = cW
c:
	ik = m.G1
	if ik == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 44
	fP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(o)))
	fR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(o)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(o)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = fQ
	bN = f0
	cX = fR
	cY = fS
	s = fT
	E = fU
	cZ = fV
	bO = fW
	i = fX
	j = fY
	k = fZ
	goto H
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = D
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = C
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 44
	m.StepsLeft = b
	return 0
I:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	p = f7
	goto J
K:
	f9 = m.G0
	c0 = f9 - 144
	m.G0 = c0
	bP = bN & 1
	bQ = 0
	d = c0
	goto L
M:
	if bP != 0 {
		aM = bQ
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c1 < 0 {
		aO = bO
		goto w
	}
	c2 = 0
	if c1 < Y {
		aM = c2
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = base.B2i32(Y < aN)
	if Y < aN {
		aM = c2
		goto c
	}
	if aN == 0 {
		aO = bR
		goto w
	}
	if Y != aN {
		aO = bR
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	aO = bR
w:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	e = Y
	bS = gb
	bT = 1
	bU = aO
	goto N
O:
	if bS == 0 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bV < e {
		goto bm
	}
bn:
	bW = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ge = base.B2i32(s <= c3)
	if s <= c3 {
		F = bW
		G = bW
		aW = ge
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = bW
	l = c4
	aQ = base.B2i32(c4 == 0)
	goto P
bl:
	F = 0
	G = bT
	aW = bU
	goto t
bm:
	aP = 0
	gd = base.B2i32(aP <= bV)
	if aP <= bV {
		F = aP
		G = aP
		aW = gd
		goto t
	}
	goto bn
Q:
	if aQ != 0 {
		dk = bX
		dl = aQ
		goto W
	}
	if l&3 == 0 {
		Z = l
		goto d
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gg == 0 {
		goto bo
	}
	aR = l + 1
	if aR&3 == 0 {
		Z = aR
		goto d
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gh == 0 {
		aq = aR
		goto e
	}
	aS = l + 2
	if aS&3 == 0 {
		Z = aS
		goto d
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gi == 0 {
		aq = aS
		goto e
	}
	c5 = 3
	aT = l + c5
	if aT&c5 == 0 {
		Z = aT
		goto d
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gj == 0 {
		aq = aT
		goto e
	}
	bY = l + 4
	if bY&3 != 0 {
		aq = bY
		goto e
	}
	Z = bY
d:
	c6 = Z - 5
	c7 = Z - 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 4
	c9 = c6 + c8
	bZ = c7 + c8
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	db = -2139062144
	if (16843008-da|da)&db == db {
		c6 = c9
		c7 = bZ
		goto bp
	}
	dc = c9
	b0 = bZ
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = 1
	de = dc + dd
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gk != 0 {
		dc = de
		b0 = b0 + dd
		goto bq
	}
	aq = de
e:
	df = aq - l
br:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = df
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dg
	aU = d + 112
	b1 = dg
	goto R
bo:
	df = 0
	goto br
S:
	m.StepsLeft = b - 1
	gm = Fn1688(m, 16811200, aU)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		v = e
		w = aU
		x = s
		y = l
		z = b1
		A = i
		B = j
		C = k
		D = 0
		goto a
	}
	aV = gm
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aV
	if aV != 0 {
		goto bs
	}
	di = 7
bt:
	dj = di
	goto V
bs:
	di = 0
	goto bt
X:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	dm = 1
	goto Y
Z:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = base.B2i32(gs != e)
	goto aa
ab:
	if aX != 0 {
		O = F
		P = G
		a8 = aX
		goto x
	}
	dn = base.B2i32(G == 0)
	if G == 0 {
		O = F
		P = G
		a8 = dn
		goto x
	}
	b2 = dn
	goto ac
ad:
	if F != 0 {
		U = F
		at = G
		au = b2
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gv = base.B2i32(aY == 0)
	if aY == 0 {
		U = F
		at = aY
		au = gv
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = do + aY
	dp = s - do
	if dp < 0 {
		goto bu
	}
	b6 = dp
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dB
	a2 = d + 80
	b7 = b6
	as = dB
	goto ae
bu:
	if H&3 == 0 {
		aa = H
		goto f
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if gw == 0 {
		goto bw
	}
	aZ = H + 1
	if aZ&3 == 0 {
		aa = aZ
		goto f
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gx == 0 {
		ar = aZ
		goto g
	}
	a0 = H + 2
	if a0&3 == 0 {
		aa = a0
		goto f
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gy == 0 {
		ar = a0
		goto g
	}
	dq = 3
	a1 = H + dq
	if a1&dq == 0 {
		aa = a1
		goto f
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gz == 0 {
		ar = a1
		goto g
	}
	b3 = H + 4
	if b3&3 != 0 {
		ar = b3
		goto g
	}
	aa = b3
f:
	dr = aa - 5
	ds = aa - 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 4
	du = dr + dt
	b4 = ds + dt
	dv = *(*int32)(unsafe.Add(a, uint32(b4)))
	dw = -2139062144
	if (16843008-dv|dv)&dw == dw {
		dr = du
		ds = b4
		goto bx
	}
	dx = du
	b5 = b4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = 1
	dz = dx + dy
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if gA != 0 {
		dx = dz
		b5 = b5 + dy
		goto by
	}
	ar = dz
g:
	dA = ar - H
bz:
	b6 = dA
	goto bv
bw:
	dA = 0
	goto bz
af:
	m.StepsLeft = b - 1
	gC = Fn1688(m, 16811200, a2)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gD = m.G1
	if gD == dC {
		v = e
		w = a2
		x = s
		y = b7
		z = as
		A = i
		B = j
		C = k
		D = dC
		goto a
	}
	ab = gC
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ab
	if ab != 0 {
		U = 0
		at = ab
		au = as
		goto u
	}
	ad = 7
	ae = ab
	aw = as
	goto v
ai:
	if U != 0 {
		ad = U
		ae = at
		aw = au
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = base.B2i32(g == 0)
	if g == 0 {
		ad = U
		ae = g
		aw = gG
		goto v
	}
	if g&3 == 0 {
		ac = g
		goto h
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gH == 0 {
		goto bA
	}
	a3 = g + 1
	if a3&3 == 0 {
		ac = a3
		goto h
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if gI == 0 {
		av = a3
		goto i
	}
	a4 = g + 2
	if a4&3 == 0 {
		ac = a4
		goto h
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gJ == 0 {
		av = a4
		goto i
	}
	dD = 3
	a5 = g + dD
	if a5&dD == 0 {
		ac = a5
		goto h
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if gK == 0 {
		av = a5
		goto i
	}
	b8 = g + 4
	if b8&3 != 0 {
		av = b8
		goto i
	}
	ac = b8
h:
	dE = ac - 5
	dF = ac - 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = 4
	dH = dE + dG
	b9 = dF + dG
	dI = *(*int32)(unsafe.Add(a, uint32(b9)))
	dJ = -2139062144
	if (16843008-dI|dI)&dJ == dJ {
		dE = dH
		dF = b9
		goto bB
	}
	dK = dH
	ca = b9
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = 1
	dM = dK + dL
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if gL != 0 {
		dK = dM
		ca = ca + dL
		goto bC
	}
	av = dM
i:
	dN = av - g
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dO
	a6 = d - -64
	cb = g
	cc = dO
	goto aj
bA:
	dN = 0
	goto bD
ak:
	m.StepsLeft = b - 1
	gN = Fn1688(m, 16811200, a6)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		v = e
		w = a6
		x = s
		y = cb
		z = cc
		A = i
		B = j
		C = k
		D = 2
		goto a
	}
	a7 = gN
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a7
	if a7 != 0 {
		goto bE
	}
	dP = 7
bF:
	dQ = dP
	goto an
bE:
	dP = 0
	goto bF
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = base.B2i32(dR != e)
	if dR != e {
		f = ad
		W = dS
		S = ae
		J = aw
		K = i
		L = j
		N = k
		goto b
	}
	ag = ad
	be = dS
	bf = ae
	n = c + 48
	goto z
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gS = base.B2i32(dT != e)
	if dT != e {
		f = O
		W = gS
		S = P
		J = a8
		K = i
		L = j
		N = k
		goto b
	}
	dU = c + 48
	dV = base.B2i32(P == 0)
	if P == 0 {
		ag = O
		be = dV
		bf = P
		n = dU
		goto z
	}
	cd = dV
	ce = dU
	goto aq
ar:
	if O != 0 {
		ck = O
		cl = cd
		cm = P
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gU = base.B2i32(h == 0)
	if h == 0 {
		ck = O
		cl = h
		cm = gU
		goto y
	}
	if h&3 == 0 {
		af = h
		goto j
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gV == 0 {
		goto bG
	}
	a9 = h + 1
	if a9&3 == 0 {
		af = a9
		goto j
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gW == 0 {
		ax = a9
		goto k
	}
	ba = h + 2
	if ba&3 == 0 {
		af = ba
		goto j
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if gX == 0 {
		ax = ba
		goto k
	}
	dW = 3
	bb = h + dW
	if bb&dW == 0 {
		af = bb
		goto j
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gY == 0 {
		ax = bb
		goto k
	}
	cf = h + 4
	if cf&3 != 0 {
		ax = cf
		goto k
	}
	af = cf
j:
	dX = af - 5
	dY = af - 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 4
	d0 = dX + dZ
	cg = dY + dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	d2 = -2139062144
	if (16843008-d1|d1)&d2 == d2 {
		dX = d0
		dY = cg
		goto bH
	}
	d3 = d0
	ch = cg
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	d5 = d3 + d4
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if gZ != 0 {
		d3 = d5
		ch = ch + d4
		goto bI
	}
	ax = d5
k:
	d6 = ax - h
bJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d6
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = d7
	bc = d + 96
	ci = h
	cj = d7
	goto as
bG:
	d6 = 0
	goto bJ
at:
	m.StepsLeft = b - 1
	g1 = Fn1688(m, 16811200, bc)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		v = e
		w = bc
		x = ci
		y = cj
		z = ce
		A = i
		B = j
		C = k
		D = 3
		goto a
	}
	bd = g1
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bd
	if bd != 0 {
		goto bK
	}
	d8 = 7
bL:
	d9 = d8
	goto aw
bK:
	d8 = 0
	goto bL
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	goto ay
az:
	if ag != 0 {
		aC = ag
		bl = be
		bm = bf
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g6 = base.B2i32(bg == 0)
	if bg == 0 {
		aC = ag
		bl = bg
		bm = g6
		goto A
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = ea + bg
	eb = E - ea
	if eb < 0 {
		goto bM
	}
	cq = eb
bN:
	en = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	bk = d + 48
	az = cq
	aA = en
	goto aA
bM:
	if I&3 == 0 {
		ah = I
		goto l
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if g7 == 0 {
		goto bO
	}
	bh = I + 1
	if bh&3 == 0 {
		ah = bh
		goto l
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if g8 == 0 {
		ay = bh
		goto m
	}
	bi = I + 2
	if bi&3 == 0 {
		ah = bi
		goto l
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if g9 == 0 {
		ay = bi
		goto m
	}
	ec = 3
	bj = I + ec
	if bj&ec == 0 {
		ah = bj
		goto l
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if ha == 0 {
		ay = bj
		goto m
	}
	cn = I + 4
	if cn&3 != 0 {
		ay = cn
		goto m
	}
	ah = cn
l:
	ed = ah - 5
	ee = ah - 4
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 4
	eg = ed + ef
	co = ee + ef
	eh = *(*int32)(unsafe.Add(a, uint32(co)))
	ei = -2139062144
	if (16843008-eh|eh)&ei == ei {
		ed = eg
		ee = co
		goto bP
	}
	ej = eg
	cp = co
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 1
	el = ej + ek
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if hb != 0 {
		ej = el
		cp = cp + ek
		goto bQ
	}
	ay = el
m:
	em = ay - I
bR:
	cq = em
	goto bN
bO:
	em = 0
	goto bR
aB:
	m.StepsLeft = b - 1
	hd = Fn1688(m, 16811200, bk)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		v = e
		w = bk
		x = az
		y = aA
		z = n
		A = i
		B = j
		C = k
		D = 4
		goto a
	}
	aB = hd
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aB
	if aB != 0 {
		eo = aB
		ep = az
		cr = aA
		goto aG
	}
	f = 7
	W = az
	S = aA
	J = n
	K = i
	L = j
	N = k
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	if aC != 0 {
		f = aC
		W = bl
		S = bm
		J = n
		K = i
		L = j
		N = k
		goto b
	}
	goto aF
aH:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = -1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cs = eq
	bn = base.B2i32(hi <= eq)
	goto aI
aJ:
	er = hj
	goto aK
aL:
	bo = cs
	es = bn
	et = cr
	eu = i
	ev = j
	ew = k
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = m.G1
	if hk == 0 {
		goto bT
	}
	aD = es
	aE = et
	ai = eu
	aj = ev
	Q = ew
bU:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(p == 5) != 0 {
		goto bV
	}
	R = bo
bW:
	hr = m.G1
	if hr == 0 {
		goto bX
	}
	bp = aD
	ct = aE
bY:
	ht = m.G1
	if ht == 0 {
		goto bZ
	}
	bq = bp
	br = ct
	bs = ai
	ak = aj
b0:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(p == 6) != 0 {
		goto b1
	}
	cu = br
b2:
	hC = m.G1
	if hC == 0 {
		goto b3
	}
	eE = R
	eF = bq
	eG = cu
	eH = bs
b4:
	cw = eE
	cx = eF
	bu = eG
	bv = eH
	bw = ak
F:
	hE = m.G1
	if hE == 0 {
		goto b5
	}
	eK = cw
	eL = cx
b6:
	eM = eK
	eN = eL
	eO = bu
	eP = bv
	eQ = bw
	eR = Q
	goto aM
bT:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+36))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = hn
	aE = d + 140
	ai = d + 136
	aj = d + 132
	Q = hm
	goto bU
bV:
	m.StepsLeft = b - 1
	hp = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aD, bo, aE, ai, aj)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		v = e
		w = bo
		x = aD
		y = aE
		z = n
		A = ai
		B = aj
		C = Q
		D = 5
		goto a
	}
	R = hp
	goto bW
bX:
	if R != 0 {
		f = R
		W = aD
		S = aE
		J = n
		K = ai
		L = aj
		N = Q
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+136))
	bp = base.B2i32(ex != hs)
	ct = ex
	goto bY
bZ:
	if bp != 0 {
		cw = R
		cx = bp
		bu = ct
		bv = ai
		bw = aj
		goto F
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+140))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+28))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+132))
	bq = hy
	br = hu
	bs = hv
	ak = hx
	goto b0
b1:
	m.StepsLeft = b - 1
	hA = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, br, bs)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		v = e
		w = R
		x = bq
		y = br
		z = n
		A = bs
		B = ak
		C = Q
		D = 6
		goto a
	}
	cu = hA
	goto b2
b3:
	al = bq + cu - 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+132))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ey = 0
	ez = base.B2i32(ey <= hD)
	if ez == ey {
		goto b7
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = base.B2i32(V < bt)
	if V < bt {
		f = R
		W = al
		S = cv
		J = n
		K = V
		L = ak
		N = Q
		goto b
	}
	eA = base.B2i32(al <= V)
	if al <= V {
		cw = eA
		cx = al
		bu = cv
		bv = V
		bw = ak
		goto F
	}
	eB = eA
	eC = cv
	eD = V
b8:
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	eE = eB
	eF = al
	eG = eC
	eH = eD
	goto b4
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bt
	eB = R
	eC = bt
	eD = ez
	goto b8
b5:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = hF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aF
	eI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eJ = base.B2i32(aF < eI)
	if aF < eI {
		bo = aF
		es = eJ
		et = bu
		eu = bv
		ev = bw
		ew = Q
		goto bS
	}
	eK = aF
	eL = eJ
	goto b6
aN:
	eS = eM
	goto aO
aP:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hI != e {
		aM = f
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = base.B2i32(hJ == 0)
	goto aQ
aR:
	if bx != 0 {
		fp = e
		aK = f
		fq = bx
		fr = S
		goto bb
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = eT
	aG = base.B2i32(eT < 0)
	goto aS
aT:
	if aG != 0 {
		bD = e
		an = f
		aI = T
		goto C
	}
	eU = base.B2i32(e < T)
	if e < T {
		bD = eU
		an = f
		aI = T
		goto C
	}
	cy = eU
	goto aU
aV:
	if f != 0 {
		cF = cy
		cG = f
		cH = T
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cz == 0 {
		cF = cz
		cG = f
		cH = T
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = eV + cz
	eW = E - eV
	if eW < 0 {
		goto b9
	}
	e8 = eW
ca:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e8
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e9
	bB = d + 32
	cD = t
	cE = e9
	goto aW
b9:
	if t&3 == 0 {
		am = t
		goto n
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if hN == 0 {
		goto cb
	}
	by = t + 1
	if by&3 == 0 {
		am = by
		goto n
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if hO == 0 {
		aH = by
		goto o
	}
	bz = t + 2
	if bz&3 == 0 {
		am = bz
		goto n
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if hP == 0 {
		aH = bz
		goto o
	}
	eX = 3
	bA = t + eX
	if bA&eX == 0 {
		am = bA
		goto n
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if hQ == 0 {
		aH = bA
		goto o
	}
	cA = t + 4
	if cA&3 != 0 {
		aH = cA
		goto o
	}
	am = cA
n:
	eY = am - 5
	eZ = am - 4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = 4
	e1 = eY + e0
	cB = eZ + e0
	e2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	e3 = -2139062144
	if (16843008-e2|e2)&e3 == e3 {
		eY = e1
		eZ = cB
		goto cc
	}
	e4 = e1
	cC = cB
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 1
	e6 = e4 + e5
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if hR != 0 {
		e4 = e6
		cC = cC + e5
		goto cd
	}
	aH = e6
o:
	e7 = aH - t
ce:
	e8 = e7
	goto ca
cb:
	e7 = 0
	goto ce
aX:
	m.StepsLeft = b - 1
	hT = Fn1688(m, 16811200, bB)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		v = bB
		w = cD
		x = cE
		y = aG
		z = J
		A = K
		B = L
		C = N
		D = 7
		goto a
	}
	bC = hT
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bC
	if bC != 0 {
		goto cf
	}
	fa = 7
cg:
	fb = fa
	goto a0
cf:
	fa = 0
	goto cg
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	goto a2
a3:
	if an != 0 {
		cO = bD
		cP = an
		cQ = aI
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		cO = q
		cP = an
		cQ = aI
		goto D
	}
	if q&3 == 0 {
		ao = q
		goto p
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hY == 0 {
		goto ch
	}
	bE = q + 1
	if bE&3 == 0 {
		ao = bE
		goto p
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if hZ == 0 {
		aJ = bE
		goto q
	}
	bF = q + 2
	if bF&3 == 0 {
		ao = bF
		goto p
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if h0 == 0 {
		aJ = bF
		goto q
	}
	fc = 3
	bG = q + fc
	if bG&fc == 0 {
		ao = bG
		goto p
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if h1 == 0 {
		aJ = bG
		goto q
	}
	cI = q + 4
	if cI&3 != 0 {
		aJ = cI
		goto q
	}
	ao = cI
p:
	fd = ao - 5
	fe = ao - 4
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = 4
	fg = fd + ff
	cJ = fe + ff
	fh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	fi = -2139062144
	if (16843008-fh|fh)&fi == fi {
		fd = fg
		fe = cJ
		goto ci
	}
	fj = fg
	cK = cJ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 1
	fl = fj + fk
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if h2 != 0 {
		fj = fl
		cK = cK + fk
		goto cj
	}
	aJ = fl
q:
	cL = aJ - q
ck:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fm
	bH = d + 16
	cM = cL
	cN = fm
	goto a4
ch:
	cL = 0
	goto ck
a5:
	m.StepsLeft = b - 1
	h4 = Fn1688(m, 16811200, bH)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		v = bH
		w = cM
		x = cN
		y = aG
		z = J
		A = K
		B = L
		C = N
		D = 8
		goto a
	}
	bI = h4
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	if bI != 0 {
		goto cl
	}
	fn = 7
cm:
	fo = fn
	goto a8
cl:
	fn = 0
	goto cm
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto ba
bc:
	if aK != 0 {
		cW = aK
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fs == 0 {
		cW = aK
		goto E
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = ft + fs
	fu = E - ft
	if fu < 0 {
		goto cn
	}
	cU = fu
co:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(d))) = fG
	fH = cU
	cV = u
	fI = fG
	goto bd
cn:
	if u&3 == 0 {
		ap = u
		goto r
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h9 == 0 {
		goto cp
	}
	bJ = u + 1
	if bJ&3 == 0 {
		ap = bJ
		goto r
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if ia == 0 {
		aL = bJ
		goto s
	}
	bK = u + 2
	if bK&3 == 0 {
		ap = bK
		goto r
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ib == 0 {
		aL = bK
		goto s
	}
	fv = 3
	bL = u + fv
	if bL&fv == 0 {
		ap = bL
		goto r
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ic == 0 {
		aL = bL
		goto s
	}
	cR = u + 4
	if cR&3 != 0 {
		aL = cR
		goto s
	}
	ap = cR
r:
	fw = ap - 5
	fx = ap - 4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 4
	fz = fw + fy
	cS = fx + fy
	fA = *(*int32)(unsafe.Add(a, uint32(cS)))
	fB = -2139062144
	if (16843008-fA|fA)&fB == fB {
		fw = fz
		fx = cS
		goto cq
	}
	fC = fz
	cT = cS
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = 1
	fE = fC + fD
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if id != 0 {
		fC = fE
		cT = cT + fD
		goto cr
	}
	aL = fE
s:
	fF = aL - u
cs:
	cU = fF
	goto co
cp:
	fF = 0
	goto cs
be:
	m.StepsLeft = b - 1
	ig = Fn1688(m, 16811200, d)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		v = fH
		w = cV
		x = fI
		y = fr
		z = J
		A = K
		B = L
		C = N
		D = 9
		goto a
	}
	bM = ig
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM
	if bM != 0 {
		goto ct
	}
	fJ = 7
cu:
	fK = fJ
	goto bh
ct:
	fJ = 0
	goto cu
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	goto bj
bk:
	m.G0 = d + 144
	m.StepsLeft = b
	return aM
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, dr, ds, dt, du, dv, s, dw, dx, dy, dz, dA, dB, dC, e, t int32
	var d, aU, o, b7, b8, dD, dE, dF, dG, dH, dI, dJ, g, dK, b9, ca int32
	var bA, U, dL, cb, aV, dM, dN, dO, dP, dQ, aW, dR, dS, dT, dU, r int32
	var H, V, cc, dV, dW, dX, dY, dZ, d0, d1, bB, d2, I, d3, d4, cd int32
	var ce, cf, aX, aY, d5, bC, cg, d6, ch, d7, d8, d9, ci, ea, cj, aZ int32
	var a0, eb, ec, bD, ed, ck, ee, ef, cl, cm, cn, co, eg, eh, ei, ej int32
	var ek, el, a1, em, en, eo, cp, ep, c, eq, a2, er, a3, cq, cr, cs int32
	var bE, es, et, ct, eu, bF, ev, cu, ew, ex, a4, ey, ez, eA, eB, eC int32
	var eD, cv, eE, eF, a5, bG, eG, eH, eI, eJ, eK, eL, eM, eN, cw, eO int32
	var eP, cx, eQ, eR, eS, eT, eU, eV, eW, cy, eX, eY, eZ, cz, e0, f int32
	var e1, cA, a6, e2, bH, cB, u, e3, v, e4, w, e5, x, e6, y, e7 int32
	var z, e8, A, e9, B, fa, cC, p, W, fb, fc, fd, fe, cD, bI, ff int32
	var C, fg, D, fh, cE, a7, X, fi, fj, fk, fl, cF, bJ, fm, cG, a8 int32
	var Y, fn, fo, fp, fq, cH, bK, fr, cI, fs, bL, ft, bM, fu, a9, q int32
	var Z, fv, fw, cJ, fx, fy, fz, fA, fB, cK, fC, fD, ba, cL, fE, fF int32
	var fG, fH, fI, fJ, fK, cM, fL, fM, bN, fN, cN, fO, fP, cO, fQ, fR int32
	var fS, fT, fU, fV, fW, cP, fX, fY, fZ, cQ, f0, cR, bb, f1, f2, cS int32
	var f3, f4, f5, f6, f7, cT, f8, f9, bc, cU, ga, gb, gc, gd, ge, gf int32
	var gg, cV, gh, gi, bO, gj, cW, gk, gl, cX, gm, gn, gp, gq, gr, gs int32
	var gt, cY, gu, gv, gw, cZ, gx, bd, gy, gz, c0, gA, gB, gC, gD, gE int32
	var c1, gF, gG, be, c2, gH, gI, gJ, gK, gL, gM, gN, c3, gO, gP, bP int32
	var gQ, c4, gR, gS, c5, gT, gU, gV, gW, gX, gY, gZ, c6, g0, g1, g2 int32
	var c7, g3, E, g4, c8, g5, c9, F, g6, da, g7, g8, g9, bf, ha, hb int32
	var hc, hd, he, hf, bQ, hg, hh, hi, bg, bR, bh, hj, hk, hl, hm, hn int32
	var ho, hp, bS, hq, db, hr, hs, ht, dc, hu, hv, dd, hw, hx, hy, hz int32
	var hA, hB, bT, hC, hD, hE, de, hF, df, hG, hH, bi, hI, hJ, hK, hL int32
	var hM, hN, bU, hO, hP, hQ, bj, bk, bl, hR, hS, hT, hU, hV, hW, hX int32
	var bm, hY, dg, hZ, h0, bn, h1, dh, h2, h3, h4, h5, h6, bV, bW, h7 int32
	var h8, h9, ia, ib, ic, bX, id, ie, ig, di, ih, dj, ii, dk, ij, dl int32
	var bY, bo, ik, il, im, in, io, ip, bZ, iq, ir, is, bp, bq, b0, it int32
	var iu, iv, iw, ix, iy, iz, br, iA, dm, iB, iC, bs, iD, dn, iE, iF int32
	var iG, iH, iI, b1, b2, iJ, iK, iL, iM, iN, iO, b3, iP, iQ, iR, iS int32
	var iT, aa, ab, ac, ad, iU, iV, bt, iW, iX, iY, ae, J, af, ag, ah int32
	var iZ, i0, i1, b4, ai, b5, b6, do, i2, i3, dp, i4, dq, bu, i5, i6 int32
	var i7, aj, ak, al, K, am, i8, i9, ja, an, ao, ap, L, aq, jb, jc int32
	var jd, ar, as, at, N, au, je, jf, jg, av, aw, ax, O, ay, jh, ji int32
	var jj, az, aA, aB, P, aC, jk, jl, jm, aD, aE, aF, Q, aG, jn, jo int32
	var jp, aH, aI, aJ, R, aK, jq, jr, js, aL, aM, aN, S, aO, jt, ju int32
	var jv, aP, aQ, aR, T, aS, jw, jx, jy, bv, bw, bx, aT, by, jz, jA int32
	var jB, h, i, j, k, l, n, jC, jD, jE, jF, jG, jH, G, jI, jJ int32
	var jK int32
	_, _, _ = ht, h4, iG
	bz = 0
	dr = m.G1
	if dr == 2 {
		goto A
	}
	e = l0
	t = l1
	d = l2
	aU = l3
	o = l4
	b7 = bz
	b8 = bz
B:
	dD = m.G1
	if dD == 2 {
		goto C
	}
	g = bz
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	bA = b7
	U = b8
F:
	dL = m.G1
	cb = 0
	if base.B2i32(dL == cb)|base.B2i32(g == cb) != 0 {
		goto G
	}
	c = bA
H:
	eq = m.G1
	if eq == 0 {
		goto I
	}
	a2 = aU
J:
	er = m.G1
	if er == 0 {
		goto K
	}
	bE = a2
L:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	bF = bE
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
P:
	cu = bF
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	a4 = cu
S:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 2) != 0 {
		goto T
	}
	f = a4
U:
	e1 = m.G1
	if e1 == 0 {
		goto V
	}
	p = f
	W = o
W:
	fb = m.G1
	if fb|p == 0 {
		bI = W >> 1
		goto X
	}
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 3) != 0 {
		goto Y
	}
	cD = W
Z:
	bI = cD
X:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	a7 = p
	X = bI
ab:
	fi = m.G1
	if fi|a7 == 0 {
		bJ = X >> 1
		goto ac
	}
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	cF = X
ae:
	bJ = cF
ac:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	a8 = a7
	Y = bJ
ag:
	fn = m.G1
	if fn|a8 == 0 {
		bK = Y >> 1
		goto ah
	}
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	cH = Y
aj:
	bK = cH
ah:
	fr = m.G1
	if fr == 0 {
		goto ak
	}
	a9 = d
	q = a8
	Z = bK
al:
	fv = m.G1
	if fv|a9 != 0 {
		goto am
	}
	bb = 2
an:
	f1 = m.G1
	if f1 == 0 {
		goto ao
	}
ap:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	bd = bb
ar:
	gy = m.G1
	if gy == 0 {
		goto as
	}
at:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
	E = bd
av:
	g4 = m.G1
	if g4 == 0 {
		goto aw
	}
	F = Z
ax:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 9) != 0 {
		goto ay
	}
az:
	g8 = m.G1
	if g8 == 0 {
		goto aA
	}
	bf = E
aB:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(g == 10) != 0 {
		goto aC
	}
	df = bf
aD:
	hG = m.G1
	if hG == 0 {
		goto aE
	}
	bi = df
aF:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(g == 11) != 0 {
		goto aG
	}
	dj = bi
aH:
	ii = m.G1
	if ii == 0 {
		goto aI
	}
	bY = dj
	bo = c
aJ:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
aL:
	iT = m.G1
	if iT == 0 {
		goto aM
	}
	aa = bY
	ab = q
	ac = F
	ad = bo
b:
	iU = m.G1
	if iU == 0 {
		goto aN
	}
	bt = e
aO:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(g == 13) != 0 {
		goto aP
	}
aQ:
	iY = m.G1
	if iY == 0 {
		goto aR
	}
	ae = bt
	J = aa
	af = ab
	ag = ac
	ah = ad
c:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(g == 14) != 0 {
		goto aS
	}
aT:
	i1 = m.G1
	if i1 == 0 {
		goto aU
	}
	b4 = ae
	ai = J
	b5 = af
	b6 = ag
	do = ah
aV:
	i2 = m.G1
	if i2 == 0 {
		goto aW
	}
	bu = do
aX:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(g == 15) != 0 {
		goto aY
	}
aZ:
	i7 = m.G1
	if i7 == 0 {
		goto a0
	}
	aj = b4
	ak = ai
	al = b5
	K = b6
	am = bu
d:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 16) != 0 {
		goto a1
	}
a2:
	ja = m.G1
	if ja == 0 {
		goto a3
	}
	an = aj
	ao = ak
	ap = al
	L = K
	aq = am
e:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(g == 17) != 0 {
		goto a4
	}
a5:
	jd = m.G1
	if jd == 0 {
		goto a6
	}
	ar = an
	as = ao
	at = ap
	N = L
	au = aq
f:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(g == 18) != 0 {
		goto a7
	}
a8:
	jg = m.G1
	if jg == 0 {
		goto a9
	}
	av = ar
	aw = as
	ax = at
	O = N
	ay = au
g:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(g == 19) != 0 {
		goto ba
	}
bb:
	jj = m.G1
	if jj == 0 {
		goto bc
	}
	az = av
	aA = aw
	aB = ax
	P = O
	aC = ay
h:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 20) != 0 {
		goto bd
	}
be:
	jm = m.G1
	if jm == 0 {
		goto bf
	}
	aD = az
	aE = aA
	aF = aB
	Q = P
	aG = aC
i:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(g == 21) != 0 {
		goto bg
	}
bh:
	jp = m.G1
	if jp == 0 {
		goto bi
	}
	aH = aD
	aI = aE
	aJ = aF
	R = Q
	aK = aG
j:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(g == 22) != 0 {
		goto bj
	}
bk:
	js = m.G1
	if js == 0 {
		goto bl
	}
	aL = aH
	aM = aI
	aN = aJ
	S = R
	aO = aK
k:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(g == 23) != 0 {
		goto bm
	}
bn:
	jv = m.G1
	if jv == 0 {
		goto bo
	}
	aP = aL
	aQ = aM
	aR = aN
	T = S
	aS = aO
l:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(g == 24) != 0 {
		goto bp
	}
bq:
	jy = m.G1
	if jy == 0 {
		goto br
	}
	bv = aP
	bw = aQ
	bx = aR
	aT = T
	by = aS
m:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(g == 25) != 0 {
		goto bs
	}
bt:
	jB = m.G1
	if jB == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 28
	dv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = dw
	t = dC
	d = dx
	aU = dy
	o = dz
	b7 = dA
	b8 = dB
	goto B
a:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = U
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 28
	m.StepsLeft = b
	return 0
C:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	g = dJ
	goto D
E:
	b9 = m.G0
	ca = b9 - 16
	m.G0 = ca
	bA = b9
	U = ca
	goto F
G:
	aV = 0
	dM = m.G1
	if dM == 2 {
		goto bv
	}
	r = e
	H = 17963284
	V = aV
	cc = aV
bw:
	dV = m.G1
	if dV == 2 {
		goto bx
	}
	bB = aV
by:
	d2 = m.G1
	if d2 != 0 {
		goto bz
	}
	I = base.B2i32(r == 0)
bA:
	d3 = m.G1
	if d3 == 0 {
		goto bB
	}
	cf = aV
	aX = V
	aY = I
bC:
	d5 = m.G1
	if d5 == 0 {
		goto bD
	}
bE:
	d6 = m.G1
	ch = 0
	if base.B2i32(d6 == ch)|base.B2i32(bB == ch) != 0 {
		goto bF
	}
bG:
	d8 = m.G1
	if d8 == 0 {
		goto bH
	}
bI:
	d9 = m.G1
	if d9 == 0 {
		goto bJ
	}
	aZ = aX
	a0 = aY
n:
	eb = m.G1
	if eb == 0 {
		goto bK
	}
	bD = H
bL:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(bB == 1) != 0 {
		goto bM
	}
bN:
	ef = m.G1
	if ef == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ep = m.G1
	if ep == 1 {
		h = e
		i = d
		j = aU
		k = o
		l = bA
		n = 0
		goto a
	}
	c = cp
	goto H
bv:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 16
	dQ = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	dS = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	r = dR
	H = dS
	V = dU
	cc = dT
	goto bw
r:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = co
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = r
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cm
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	cp = 0
	goto q
bx:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bB = d1
	goto by
bz:
	I = cc
	goto bA
bB:
	if I != 0 {
		aZ = V
		a0 = I
		goto n
	}
	if r&3 != 0 {
		aZ = V
		a0 = I
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if d4&31 != 12 {
		aZ = V
		a0 = I
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ce = cd & -2
	cf = ce
	aX = cd
	aY = ce
	goto bC
bD:
	bC = cf
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == bC {
		goto bI
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bC+52)))
	if cg != 0 {
		bC = cg
		goto bP
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4018(m, aY, H)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		cl = H
		cm = aX
		cn = aY
		co = 0
		goto r
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	ci = r + 20
	if aX&1 != 0 {
		goto bQ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = ea
bR:
	cp = cj
	goto q
bQ:
	cj = ci
	goto bR
bK:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = ec
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4019(m, r, bD)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ee = m.G1
	if ee == ck {
		cl = bD
		cm = aZ
		cn = a0
		co = ck
		goto r
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	a2 = base.B2i32(o == 2)
	goto J
K:
	if a2 != 0 {
		cu = a2
		goto Q
	}
	a3 = base.B2i32(o&255 == 14)
	if a3 == 0 {
		goto bS
	}
	cs = a3
bT:
	bE = cs
	goto L
bS:
	if o == 0 {
		aa = d
		ab = a3
		ac = o
		ad = c
		goto b
	}
	if o&3 != 0 {
		aa = d
		ab = a3
		ac = o
		ad = c
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	cr = base.B2i32(cq&31 != 20)
	if cq&31 != 20 {
		aa = d
		ab = cr
		ac = o
		ad = c
		goto b
	}
	cs = cr
	goto bT
M:
	m.StepsLeft = b - 1
	et = Fn7931(m, o)
	a = m.M
	b = m.StepsLeft
	ct = 1
	eu = m.G1
	if eu == ct {
		h = e
		i = d
		j = bE
		k = o
		l = c
		n = ct
		goto a
	}
	bF = et
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	goto P
R:
	ex = *(*int32)(unsafe.Add(a, _consts[51]))
	a4 = ex
	goto S
T:
	ez = m.G1
	if ez == 2 {
		goto bU
	}
	a5 = t
	bG = a4
bV:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bW
	}
	cw = 0
bX:
	if base.B2i32(eG == 0)|base.B2i32(cw == 0) != 0 {
		goto bY
	}
	cx = a5
bZ:
	eQ = m.G1
	if eQ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e0 = m.G1
	if e0 == 1 {
		h = e
		i = d
		j = a4
		k = o
		l = c
		n = 2
		goto a
	}
	f = cz
	goto U
bU:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(cv)))
	eF = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	a5 = eE
	bG = eF
	goto bV
b1:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bG
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	cz = 0
	goto s
bW:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cw = eN
	goto bX
bY:
	m.StepsLeft = b - 1
	eO = Fn8484(m, a5, bG, 2)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto b1
	}
	cx = eO
	goto bZ
b0:
	cz = cx
	goto s
V:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = base.B2i32(f&-3 != cA)
	if d == cA {
		ae = e
		J = d
		af = f
		ag = o
		ah = c
		goto c
	}
	if d&3 != 0 {
		ae = e
		J = d
		af = f
		ag = o
		ah = c
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6&31 != 7 {
		ae = e
		J = d
		af = f
		ag = a6
		ah = c
		goto c
	}
	if a6&8192 != 0 {
		goto b2
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = e2
b3:
	if 2 <= uint32(bH-13) {
		b4 = e
		ai = d
		b5 = f
		b6 = bH
		do = c
		goto aV
	}
	cB = 0
	m.StepsLeft = b - 1
	u = Fn3086(m, d, cB)
	a = m.M
	b = m.StepsLeft
	if u == cB {
		aj = e
		ak = d
		al = f
		K = u
		am = c
		goto d
	}
	if u&3 != 0 {
		aj = e
		ak = d
		al = f
		K = u
		am = c
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if e3&31 != 7 {
		aj = e
		ak = d
		al = f
		K = u
		am = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	m.StepsLeft = b - 1
	v = Fn3086(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		an = e
		ao = d
		ap = f
		L = v
		aq = c
		goto e
	}
	if v&3 != 0 {
		an = e
		ao = d
		ap = f
		L = v
		aq = c
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if e4&31 != 7 {
		an = e
		ao = d
		ap = f
		L = v
		aq = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	m.StepsLeft = b - 1
	w = Fn3086(m, d, 2)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		ar = e
		as = d
		at = f
		N = w
		au = c
		goto f
	}
	if w&3 != 0 {
		ar = e
		as = d
		at = f
		N = w
		au = c
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if e5&31 != 7 {
		ar = e
		as = d
		at = f
		N = w
		au = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	m.StepsLeft = b - 1
	x = Fn3086(m, d, 3)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		av = e
		aw = d
		ax = f
		O = x
		ay = c
		goto g
	}
	if x&3 != 0 {
		av = e
		aw = d
		ax = f
		O = x
		ay = c
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e6&31 != 7 {
		av = e
		aw = d
		ax = f
		O = x
		ay = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	m.StepsLeft = b - 1
	y = Fn3086(m, d, 4)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		az = e
		aA = d
		aB = f
		P = y
		aC = c
		goto h
	}
	if y&3 != 0 {
		az = e
		aA = d
		aB = f
		P = y
		aC = c
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if e7&31 != 7 {
		az = e
		aA = d
		aB = f
		P = y
		aC = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	m.StepsLeft = b - 1
	z = Fn3086(m, d, 5)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		aD = e
		aE = d
		aF = f
		Q = z
		aG = c
		goto i
	}
	if z&3 != 0 {
		aD = e
		aE = d
		aF = f
		Q = z
		aG = c
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e8&31 != 7 {
		aD = e
		aE = d
		aF = f
		Q = z
		aG = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	m.StepsLeft = b - 1
	A = Fn3086(m, d, 6)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		aH = e
		aI = d
		aJ = f
		R = A
		aK = c
		goto j
	}
	if A&3 != 0 {
		aH = e
		aI = d
		aJ = f
		R = A
		aK = c
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e9&31 != 7 {
		aH = e
		aI = d
		aJ = f
		R = A
		aK = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	m.StepsLeft = b - 1
	B = Fn3086(m, d, 7)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		aL = e
		aM = d
		aN = f
		S = B
		aO = c
		goto k
	}
	if B&3 != 0 {
		aL = e
		aM = d
		aN = f
		S = B
		aO = c
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(B)))
	if fa&31 != 7 {
		aL = e
		aM = d
		aN = f
		S = B
		aO = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	m.StepsLeft = b - 1
	cC = Fn3086(m, d, 8)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(cC&1 == 0)
	W = cC
	goto W
b2:
	bH = int32(uint32(a6)>>15) & 127
	goto b3
Y:
	m.StepsLeft = b - 1
	fd = Fn5900(m, W)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = e
		i = d
		j = p
		k = W
		l = c
		n = 3
		goto a
	}
	cD = fd
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bI
	m.StepsLeft = b - 1
	C = Fn3086(m, d, 9)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		aP = e
		aQ = d
		aR = p
		T = C
		aS = c
		goto l
	}
	if C&3 != 0 {
		aP = e
		aQ = d
		aR = p
		T = C
		aS = c
		goto l
	}
	fg = *(*int32)(unsafe.Add(a, uint32(C)))
	if fg&31 != 7 {
		aP = e
		aQ = d
		aR = p
		T = C
		aS = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	m.StepsLeft = b - 1
	D = Fn3086(m, d, 10)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		bv = e
		bw = d
		bx = p
		aT = D
		by = c
		goto m
	}
	if D&3 != 0 {
		bv = e
		bw = d
		bx = p
		aT = D
		by = c
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if fh&31 != 8 {
		bv = e
		bw = d
		bx = p
		aT = D
		by = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	m.StepsLeft = b - 1
	cE = Fn3086(m, d, 11)
	a = m.M
	b = m.StepsLeft
	a7 = base.B2i32(cE&1 == 0)
	X = cE
	goto ab
ad:
	m.StepsLeft = b - 1
	fk = Fn5900(m, X)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = e
		i = d
		j = a7
		k = X
		l = c
		n = 4
		goto a
	}
	cF = fk
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bJ
	m.StepsLeft = b - 1
	cG = Fn3086(m, d, 12)
	a = m.M
	b = m.StepsLeft
	a8 = base.B2i32(cG&1 == 0)
	Y = cG
	goto ag
ai:
	m.StepsLeft = b - 1
	fp = Fn5900(m, Y)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		h = e
		i = d
		j = a8
		k = Y
		l = c
		n = 5
		goto a
	}
	cH = fp
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bK
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&8192 != 0 {
		goto b4
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = fs
b5:
	if 14 <= bL {
		goto b6
	}
	bM = 1
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bM
	fu = *(*int32)(unsafe.Add(a, uint32(c)+116))
	a9 = fu
	q = bL
	Z = bM
	goto al
b4:
	bL = int32(uint32(cI)>>15) & 127
	goto b5
b6:
	m.StepsLeft = b - 1
	ft = Fn3086(m, d, 13)
	a = m.M
	b = m.StepsLeft
	bM = base.B2i32(ft&-3 != 0)
	goto b7
am:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 6) != 0 {
		goto b8
	}
	cR = a9
b9:
	bb = cR
	goto an
b8:
	cJ = 0
	fx = m.G1
	if fx == 2 {
		goto ca
	}
	ba = 64
	cL = cJ
cb:
	fE = m.G1
	if fE == 2 {
		goto cc
	}
	cM = cJ
cd:
	fL = m.G1
	if fL == 0 {
		goto ce
	}
	bN = cL
cf:
	fN = m.G1
	cN = 0
	if base.B2i32(fN == cN)|base.B2i32(cM == cN) != 0 {
		goto cg
	}
	cO = ba
ch:
	fQ = m.G1
	if fQ == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f0 = m.G1
	if f0 == 1 {
		h = e
		i = a9
		j = q
		k = Z
		l = c
		n = 6
		goto a
	}
	cR = cQ
	goto b9
ca:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cK)))
	fD = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ba = fC
	cL = fD
	goto cb
cj:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ba
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = bN
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 8
	cQ = 0
	goto t
cc:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cM = fK
	goto cd
ce:
	fM = *(*int32)(unsafe.Add(a, _consts[52]))
	bN = fM
	goto cf
cg:
	m.StepsLeft = b - 1
	fO = Fn3062(m, bN, ba)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto cj
	}
	cO = fO
	goto ch
ci:
	cQ = cO
	goto t
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	goto ap
aq:
	cS = 0
	f3 = m.G1
	if f3 == 2 {
		goto ck
	}
	bc = 64
	cU = cS
cl:
	ga = m.G1
	if ga == 2 {
		goto cm
	}
	cV = cS
cn:
	gh = m.G1
	if gh == 0 {
		goto co
	}
	bO = cU
cp:
	gj = m.G1
	cW = 0
	if base.B2i32(gj == cW)|base.B2i32(cV == cW) != 0 {
		goto cq
	}
	cX = bc
cr:
	gm = m.G1
	if gm == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gx = m.G1
	if gx == 1 {
		h = e
		i = bb
		j = q
		k = Z
		l = c
		n = 7
		goto a
	}
	bd = cZ
	goto ar
ck:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bc = f8
	cU = f9
	goto cl
ct:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bc
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bO
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	cZ = 0
	goto u
cm:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cV = gg
	goto cn
co:
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	bO = gi
	goto cp
cq:
	m.StepsLeft = b - 1
	gk = Fn3062(m, bO, bc)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto ct
	}
	cX = gk
	goto cr
cs:
	cZ = cX
	goto u
as:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bd
	goto at
au:
	c0 = 0
	gA = m.G1
	if gA == 2 {
		goto cu
	}
	be = 64
	c2 = c0
cv:
	gH = m.G1
	if gH == 2 {
		goto cw
	}
	c3 = c0
cx:
	gO = m.G1
	if gO == 0 {
		goto cy
	}
	bP = c2
cz:
	gQ = m.G1
	c4 = 0
	if base.B2i32(gQ == c4)|base.B2i32(c3 == c4) != 0 {
		goto cA
	}
	c5 = be
cB:
	gT = m.G1
	if gT == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g3 = m.G1
	if g3 == 1 {
		h = e
		i = bd
		j = q
		k = Z
		l = c
		n = 8
		goto a
	}
	E = c7
	goto av
cu:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(c1)))
	gG = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	be = gF
	c2 = gG
	goto cv
cD:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = be
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bP
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	c7 = 0
	goto v
cw:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	c3 = gN
	goto cx
cy:
	gP = *(*int32)(unsafe.Add(a, _consts[52]))
	bP = gP
	goto cz
cA:
	m.StepsLeft = b - 1
	gR = Fn3062(m, bP, be)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto cD
	}
	c5 = gR
	goto cB
cC:
	c7 = c5
	goto v
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c8&8192 != 0 {
		goto cE
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c9 = g5
cF:
	F = c9
	goto ax
cE:
	c9 = int32(uint32(c8)>>15) & 127
	goto cF
ay:
	da = 1
	m.StepsLeft = b - 1
	Fn3074(m, E, F, da)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == da {
		h = e
		i = E
		j = q
		k = F
		l = c
		n = 9
		goto a
	}
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[53]))
	bf = g9
	goto aB
aC:
	hb = m.G1
	if hb == 2 {
		goto cG
	}
	bg = t
	bR = bf
	bh = 1
cH:
	hj = m.G1
	if hj == 2 {
		goto cI
	}
	bS = 0
cJ:
	hq = m.G1
	db = 0
	if base.B2i32(hq == db)|base.B2i32(bS == db) != 0 {
		goto cK
	}
cL:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bS == 1) != 0 {
		goto cM
	}
cN:
	hv = m.G1
	if hv == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hF = m.G1
	if hF == 1 {
		h = e
		i = bf
		j = q
		k = F
		l = c
		n = 10
		goto a
	}
	df = de
	goto aD
cG:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 12
	hf = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	hh = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bg = hg
	bR = hh
	bh = hi
	goto cH
x:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = dd
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bg
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bh
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	de = 0
	goto w
cI:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bS = hp
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn8497(m, bg)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		dd = 0
		goto x
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	ht = Fn8500(m, bg, bR, bh)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hu = m.G1
	if hu == dc {
		dd = dc
		goto x
	}
	goto cN
cO:
	de = bh
	goto w
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 2
	hH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bi = hH
	goto aF
aG:
	hJ = m.G1
	if hJ == 2 {
		goto cP
	}
	bj = t
	bk = 16854945
	bl = bi
cQ:
	hR = m.G1
	if hR == 2 {
		goto cR
	}
	bm = 0
cS:
	hY = m.G1
	dg = 0
	if base.B2i32(hY == dg)|base.B2i32(bm == dg) != 0 {
		goto cT
	}
	bn = bk
cU:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bm == 1) != 0 {
		goto cV
	}
cW:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bm == 2) != 0 {
		goto cX
	}
cY:
	h6 = m.G1
	if h6 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ih = m.G1
	if ih == 1 {
		h = e
		i = bi
		j = q
		k = F
		l = c
		n = 11
		goto a
	}
	dj = di
	goto aH
cP:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 12
	hN = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = *(*int32)(unsafe.Add(a, uint32(bU)))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	bj = hO
	bk = hP
	bl = hQ
	goto cQ
o:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bW
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bj
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bl
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 12
	di = 0
	goto y
cR:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bm = hX
	goto cS
cT:
	m.StepsLeft = b - 1
	hZ = Fn7939(m, bk)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		bV = bk
		bW = 0
		goto o
	}
	bn = hZ
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn8497(m, bj)
	a = m.M
	b = m.StepsLeft
	dh = 1
	h2 = m.G1
	if h2 == dh {
		bV = bn
		bW = dh
		goto o
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	h4 = Fn8500(m, bj, bn, bl)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		bV = bn
		bW = 2
		goto o
	}
	goto cY
cZ:
	di = bl
	goto y
aI:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if dk != 0 {
		goto c0
	}
	dl = 2
c1:
	bY = dk
	bo = dl
	goto aJ
c0:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dl = ij
	goto c1
aK:
	il = m.G1
	if il == 2 {
		goto c2
	}
	bp = t
	bq = 16854953
	b0 = bo
c3:
	it = m.G1
	if it == 2 {
		goto c4
	}
	br = 0
c5:
	iA = m.G1
	dm = 0
	if base.B2i32(iA == dm)|base.B2i32(br == dm) != 0 {
		goto c6
	}
	bs = bq
c7:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(br == 1) != 0 {
		goto c8
	}
c9:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(br == 2) != 0 {
		goto da
	}
db:
	iI = m.G1
	if iI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iS = m.G1
	if iS == 1 {
		h = e
		i = bY
		j = q
		k = F
		l = bo
		n = 12
		goto a
	}
	goto aL
c2:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 12
	ip = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ir = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	is = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	bp = iq
	bq = ir
	b0 = is
	goto c3
p:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = b2
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = bp
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	goto z
c4:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	br = iz
	goto c5
c6:
	m.StepsLeft = b - 1
	iB = Fn7939(m, bq)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		b1 = bq
		b2 = 0
		goto p
	}
	bs = iB
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn8497(m, bp)
	a = m.M
	b = m.StepsLeft
	dn = 1
	iE = m.G1
	if iE == dn {
		b1 = bs
		b2 = dn
		goto p
	}
	goto c9
da:
	m.StepsLeft = b - 1
	iG = Fn8500(m, bp, bs, b0)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		b1 = bs
		b2 = 2
		goto p
	}
	goto db
aM:
	m.G0 = U + 16
	m.StepsLeft = b
	return e
aN:
	iV = *(*int32)(unsafe.Add(a, _consts[5]))
	bt = iV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3992(m, bt, 16848848, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		h = bt
		i = aa
		j = ab
		k = ac
		l = ad
		n = 13
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn3995(m, J, 7)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = ae
		i = J
		j = af
		k = ag
		l = ah
		n = 14
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	i3 = *(*int32)(unsafe.Add(a, _consts[54]))
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dp&8192 != 0 {
		goto dc
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dq = i4
dd:
	*(*int32)(unsafe.Add(a, uint32(U))) = dq
	bu = i3
	goto aX
dc:
	dq = int32(uint32(dp)>>15) & 127
	goto dd
aY:
	m.StepsLeft = b - 1
	Fn3992(m, bu, 16894307, U)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		h = b4
		i = ai
		j = b5
		k = b6
		l = bu
		n = 15
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn3995(m, K, 7)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = aj
		i = ak
		j = al
		k = K
		l = am
		n = 16
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn3995(m, L, 7)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		h = an
		i = ao
		j = ap
		k = L
		l = aq
		n = 17
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	Fn3995(m, N, 7)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		h = ar
		i = as
		j = at
		k = N
		l = au
		n = 18
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	Fn3995(m, O, 7)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		h = av
		i = aw
		j = ax
		k = O
		l = ay
		n = 19
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	Fn3995(m, P, 7)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		h = az
		i = aA
		j = aB
		k = P
		l = aC
		n = 20
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	Fn3995(m, Q, 7)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		h = aD
		i = aE
		j = aF
		k = Q
		l = aG
		n = 21
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.StepsLeft = b - 1
	Fn3995(m, R, 7)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		h = aH
		i = aI
		j = aJ
		k = R
		l = aK
		n = 22
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.StepsLeft = b - 1
	Fn3995(m, S, 7)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = aL
		i = aM
		j = aN
		k = S
		l = aO
		n = 23
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.StepsLeft = b - 1
	Fn3995(m, T, 7)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		h = aP
		i = aQ
		j = aR
		k = T
		l = aS
		n = 24
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.StepsLeft = b - 1
	Fn3995(m, aT, 8)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = bv
		i = bw
		j = bx
		k = aT
		l = by
		n = 25
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, fv, fw, fx, fy, fz, f, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, d, bd, dg, ac, ad, cp, ae, af, aC, I, J int32
	var dh, K, L, fO, fP, fQ, fR, fS, fT, fU, A, fV, di, dj, cq, e int32
	var fW, dk, fX, fY, c, fZ, f0, U, aD, f1, dl, f2, be, f3, f4, f5 int32
	var f6, f7, ag, f8, f9, ga, gb, gc, gd, ah, bf, bg, dm, dn, do, ge int32
	var gf, gg, gh, gi, gj, gk, cr, gl, gm, bh, dp, dq, gn, gp, gq, bi int32
	var aE, cs, gr, dr, ds, gs, gt, N, gu, gv, dt, ai, ct, bj, cu, gw int32
	var du, dv, dw, dx, gx, dy, dz, dA, dB, dC, gy, dD, gz, gA, dE, dF int32
	var dG, dH, dI, gB, gC, gD, gE, gF, gG, aj, gH, gI, gJ, dJ, dK, gK int32
	var cv, gL, cw, gM, dL, aF, gN, cx, gO, gP, gQ, gR, gS, ak, gT, gU int32
	var gV, gW, gX, gY, cy, bk, bl, bm, dM, dN, gZ, g0, g1, g2, g3, g4 int32
	var g5, cz, g6, g7, cA, dO, g8, g9, ha, bn, bo, cB, hb, dP, dQ, hc int32
	var hd, O, he, hf, dR, bp, bq, cC, hg, dS, dT, dU, hh, dV, dW, dX int32
	var dY, hi, dZ, hj, hk, d0, d1, d2, d3, hl, hm, hn, ho, hp, hq, al int32
	var hr, hs, ht, d4, hu, aG, hv, d5, d6, br, bs, hw, hx, hy, cD, hz int32
	var d7, d8, d9, g, hA, cE, hB, cF, bt, cG, aH, hC, cH, ea, hD, cI int32
	var aI, bu, bv, aJ, hE, eb, cJ, ec, P, ed, Q, V, am, bw, ee, ef int32
	var eg, eh, B, hF, ei, hG, hH, ej, hI, ek, el, em, en, C, D, eo int32
	var an, ep, hJ, aK, eq, hK, hL, er, es, et, hM, bx, by, bz, bA, hN int32
	var hO, hP, bB, hQ, eu, ev, hR, ew, ex, ey, E, ez, ao, eA, hS, eB int32
	var cK, ap, hT, eC, hU, hV, eD, eE, eF, bC, bD, hW, hX, hY, cL, hZ int32
	var bE, bF, aL, h0, h1, bG, bH, bI, h2, h3, h4, bJ, h5, eG, eH, bK int32
	var aM, aN, aO, h6, h7, cM, bL, cN, aP, aQ, cO, bM, bN, bO, bP, h8 int32
	var h9, eI, bQ, cP, cQ, ia, cR, ib, ic, id, ie, ig, cS, ih, ii, ij int32
	var cT, eJ, cU, ik, il, im, in, io, ip, iq, cV, ir, is, bR, it, eK int32
	var iu, iv, aR, iw, eL, ix, iy, eM, cW, iz, iA, eN, iB, iC, eO, eP int32
	var eQ, iD, iE, iF, iG, iH, iI, cX, iJ, iK, iL, eR, iM, aq, iN, eS int32
	var eT, eU, F, R, W, bS, eV, aS, eW, X, G, ar, as, Y, S, at int32
	var au, iO, eX, bT, bU, iP, eY, iQ, iR, iS, eZ, e0, e1, e2, e3, av int32
	var aT, T, aw, e4, e5, iT, bV, iU, iV, iW, e6, e7, iX, cY, Z, iY int32
	var bW, iZ, i0, i1, i2, i3, aU, i4, i5, i6, i7, i8, j, cZ, e8, e9 int32
	var aV, i9, ja, jb, jc, jd, je, jf, bX, jg, fa, c0, ax, bY, aW, jh int32
	var ji, fb, fc, c1, aX, aY, jj, bZ, c2, c3, jk, fd, jl, jm, fe, jn int32
	var ff, jo, fg, b0, b1, jp, jq, fh, jr, c4, js, aZ, b2, b3, b4, jt int32
	var ju, jv, c5, c6, c7, c8, c9, jw, jx, jy, jz, jA, jB, a0, jC, jD int32
	var jE, fi, jF, da, jG, jH, a1, fj, jI, jJ, jK, fk, db, jL, b5, b6 int32
	var a2, a3, a4, b7, dc, b8, a5, b9, ca, cb, a6, cc, cd, jM, jN, ce int32
	var jO, cf, jP, jQ, jR, jS, jT, a7, jU, jV, jW, jX, jY, H, ay, a8 int32
	var fl, a9, jZ, j0, j1, j2, j3, j4, j5, ba, j6, az, j7, j8, fm, fn int32
	var dd, aA, aB, j9, cg, de, df, ka, fo, kb, kc, fp, kd, fq, ke, fr int32
	var ch, kf, kg, fs, kh, bb, ki, kj, kk, kl, ci, cj, ck, km, kn, ko int32
	var cl, cm, cn, co, kp, kq, kr, ks, kt, ku, bc, kv, kw, kx, ft, ky int32
	var fu, kz, aa, ab, kA, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, kB, kC, kD, kE, kF, kG, h, kH, kI, kJ int32
	_ = iA
	i = 0
	fv = m.G1
	if fv == 2 {
		goto w
	}
	d = l0
	bd = l1
	dg = i
	ac = i
	ad = i
	cp = i
	ae = i
	af = i
	aC = i
	I = i
	J = i
	dh = i
	K = i
	L = i
x:
	fO = m.G1
	if fO == 2 {
		goto y
	}
	A = i
z:
	fV = m.G1
	if fV == 0 {
		goto A
	}
	cq = dg
	e = dh
B:
	fW = m.G1
	dk = 0
	if base.B2i32(fW == dk)|base.B2i32(A == dk) != 0 {
		goto C
	}
	c = cp
D:
	fZ = m.G1
	if fZ == 0 {
		goto E
	}
	U = bd
	aD = cq
F:
	f1 = m.G1
	if aD != 0 {
		goto G
	}
	dl = 1
H:
	if dl != 0 {
		goto I
	}
	cw = aC
J:
	gM = m.G1
	if gM == 0 {
		goto K
	}
	aF = aD
L:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(A == 2) != 0 {
		goto M
	}
	aG = cw
N:
	hv = m.G1
	if hv == 0 {
		goto O
	}
	br = U
	bs = ac
P:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(A == 3) != 0 {
		goto Q
	}
	cD = aF
R:
	hz = m.G1
	if hz == 0 {
		goto S
	}
T:
	d7 = br
	d8 = cD
	d9 = bs
	g = aG
U:
	hA = m.G1
	if hA == 0 {
		goto V
	}
	bt = d7
	cG = d8
	aH = d9
W:
	hC = m.G1
	if hC == 0 {
		goto X
	}
	aI = cG
	bu = ad
	bv = ae
	aJ = af
Y:
	hE = m.G1
	if hE == 0 {
		goto Z
	}
	ec = aI
	P = aJ
	ed = I
	Q = J
	V = K
	am = L
aa:
	bw = bt
	ee = ec
	ef = aH
	eg = bu
	eh = bv
	B = ed
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = m.G1
	if hF == 0 {
		goto ac
	}
	el = bw
	em = ee
	en = ef
	C = eg
ad:
	D = el
	eo = em
	an = en
	ep = eh
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = m.G1
	if hJ == 0 {
		goto af
	}
	bx = D
	by = eo
	bz = an
	bA = ep
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(A == 4) != 0 {
		goto ah
	}
	bB = by
ai:
	hQ = m.G1
	if hQ == 0 {
		goto aj
	}
	ev = bB
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	ex = bx
	ey = bz
am:
	E = ex
	ez = ev
	ao = ey
	eA = bA
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = m.G1
	if hS == 0 {
		goto ao
	}
	cK = ez
	ap = eA
ap:
	hT = m.G1
	if hT == 0 {
		goto aq
	}
	bC = cK
	bD = ap
ar:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(A == 5) != 0 {
		goto as
	}
	cL = E
at:
	hZ = m.G1
	if hZ == 0 {
		bK = cL
		aM = bC
		aN = ao
		aO = bD
		goto e
	}
	bE = cL
	bF = bC
	aL = bD
k:
	h0 = m.G1
	if h0 == 0 {
		goto au
	}
	bG = bE
	bH = bF
	bI = ao
av:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(A == 6) != 0 {
		goto aw
	}
	bJ = bH
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	eH = bJ
az:
	bK = bG
	aM = eH
	aN = bI
	aO = aL
e:
	h6 = m.G1
	if h6 == 0 {
		goto aA
	}
	cM = bK
	bL = aM
	cN = aN
	aP = C
	aQ = aO
	cO = P
	bM = B
	bN = Q
	bO = V
	bP = am
l:
	h8 = m.G1
	if h8 == 0 {
		goto aB
	}
	bQ = cM
	cP = cN
	cQ = cO
aC:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(A == 7) != 0 {
		goto aD
	}
	aq = bQ
aE:
	iN = m.G1
	if iN == 0 {
		goto aF
	}
	eS = aq
	eT = bL
	eU = bN
aG:
	F = d
	R = eS
	W = eT
	bS = cP
	eV = aP
	aS = c
	eW = aQ
	X = cQ
	G = g
	ar = A
	as = bM
	Y = eU
	S = e
	at = bO
	au = bP
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = m.G1
	if iO == 0 {
		goto aI
	}
	bT = eV
	bU = eW
aJ:
	iP = m.G1
	if iP == 0 {
		goto aK
	}
	e1 = R
	e2 = bS
	e3 = bT
	av = bU
	aT = X
aL:
	T = e1
	aw = e2
	e4 = e3
	e5 = aS
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = m.G1
	if iT == 0 {
		goto aN
	}
	cY = e4
	Z = e5
aO:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ar == 8) != 0 {
		goto aP
	}
	da = cY
aQ:
	jG = m.G1
	jH = m.G1
	if jH != 0 {
		goto aR
	}
	a1 = base.B2i32(da == 0)
aS:
	if a1 != 0 {
		goto aT
	}
	fj = 1
aU:
	if fj != 0 {
		goto aV
	}
	db = Z
aW:
	jL = m.G1
	if jL == 0 {
		goto aX
	}
	b5 = F
	b6 = T
	a2 = W
	a3 = aw
	a4 = a1
	b7 = db
	dc = av
	b8 = aT
	a5 = G
	b9 = ar
	ca = as
	cb = Y
	a6 = S
	cc = at
	cd = au
m:
	jM = m.G1
	if jM == 0 {
		goto aY
	}
	ce = dc
aZ:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(b9 == 10) != 0 {
		goto a0
	}
	fu = ce
a1:
	kz = m.G1
	if kz == 0 {
		goto a2
	}
	aa = a5
	ab = a6
b:
	kA = m.G1
	if kA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 56
	fz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = fA
	bd = fN
	dg = fB
	ac = fC
	ad = fD
	cp = fF
	ae = fE
	af = fG
	aC = fH
	I = fI
	J = fJ
	dh = fK
	K = fL
	L = fM
	goto x
a:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = z
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = y
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 56
	m.StepsLeft = b
	return 0
y:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	A = fU
	goto z
A:
	di = m.G0
	dj = di - 16
	m.G0 = dj
	cq = di
	e = dj
	goto B
C:
	m.StepsLeft = b - 1
	fX = Fn6093(m, bd, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = d
		l = bd
		n = cq
		o = ac
		p = ad
		q = cp
		r = ae
		s = af
		t = aC
		u = I
		v = J
		w = e
		x = K
		y = L
		z = 0
		goto a
	}
	c = fX
	goto D
E:
	f0 = *(*int32)(unsafe.Add(a, _consts[52]))
	U = f0
	aD = 0
	goto F
G:
	dl = f1
	goto H
I:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(A == 1) != 0 {
		goto a4
	}
	cv = aC
a5:
	gL = m.G1
	if gL == 0 {
		d7 = U
		d8 = aD
		d9 = ac
		g = cv
		goto U
	}
	cw = cv
	goto J
a4:
	be = 0
	f3 = m.G1
	if f3 == 2 {
		goto a6
	}
	ah = U
	bf = 8199
	bg = 24
	dm = be
	dn = be
	do = be
a7:
	ge = m.G1
	if ge == 2 {
		goto a8
	}
	cr = be
a9:
	gl = m.G1
	if gl == 0 {
		goto ba
	}
	bi = dm
	aE = dn
	cs = do
bb:
	gr = m.G1
	dr = 0
	if base.B2i32(gr == dr)|base.B2i32(cr == dr) != 0 {
		goto bc
	}
	N = bg
bd:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto be
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if N&3 != 0 {
		ct = ah
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai&31 != 26 {
		ct = ai
		goto f
	}
	if ai&127002 == 53274 {
		ct = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai & -131078
	dv = ai
	dw = dt
	dx = aE
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	dy = dv
	dz = dw
	dA = dx
	dB = base.B2i32(gx&64 == 0)
bg:
	if dB != 0 {
		goto bh
	}
	dC = 1
bi:
	if dC != 0 {
		goto bj
	}
bk:
	gA = m.G1
	if gA == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dK = 1
	gK = m.G1
	if gK == dK {
		k = d
		l = U
		n = aD
		o = ac
		p = ad
		q = c
		r = ae
		s = af
		t = aC
		u = I
		v = J
		w = e
		x = K
		y = L
		z = dK
		goto a
	}
	cv = dJ
	goto a5
a6:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = f8
	bf = gd
	bg = f9
	dm = ga
	dn = gb
	do = gc
	goto a7
o:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = dI
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = cs
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dJ = 0
	goto n
a8:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cr = gk
	goto a9
ba:
	gm = m.G0
	bh = gm - 16
	m.G0 = bh
	dp = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dp
	dq = 12
	gn = *(*int32)(unsafe.Add(a, uint32(dp+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+dq)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	bi = bh
	aE = gq
	cs = bh + dq
	goto bb
bc:
	ds = 1
	m.StepsLeft = b - 1
	gs = Fn4459(m, aE, ah, bf, ds, bg, cs)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == ds {
		dE = ah
		dF = bf
		dG = bg
		dH = aE
		dI = 0
		goto o
	}
	N = gs
	goto bd
be:
	dy = ah
	dz = bf
	dA = aE
	dB = ah
	goto bg
f:
	bj = int32(uint32(dt-12) >> 2)
	cu = 127
	gw = base.B2i32(uint32(bj) < uint32(cu))
	if uint32(bj) < uint32(cu) {
		goto bm
	}
	du = cu
bn:
	*(*int32)(unsafe.Add(a, uint32(N+8))) = du<<19 | 1610612736
	dv = ct
	dw = bj
	dx = gw
	goto bf
bm:
	du = bj
	goto bn
bh:
	dC = gu
	goto bi
bj:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(cr == 1) != 0 {
		goto bo
	}
bp:
	goto bk
bo:
	m.StepsLeft = b - 1
	Fn4460(m, N)
	a = m.M
	b = m.StepsLeft
	dD = 1
	gz = m.G1
	if gz == dD {
		dE = dy
		dF = dz
		dG = N
		dH = dA
		dI = dD
		goto o
	}
	goto bp
bl:
	m.G0 = bi + 16
	dJ = N
	goto n
K:
	dL = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dL
	aF = dL
	goto L
M:
	cx = 0
	gO = m.G1
	if gO == 2 {
		goto bq
	}
	cy = aF
	bk = U
	bl = 7
	bm = 24
	dM = cx
	dN = cx
br:
	gZ = m.G1
	if gZ == 2 {
		goto bs
	}
	cz = cx
bt:
	g6 = m.G1
	if g6 == 0 {
		goto bu
	}
	bn = cy
	bo = dM
	cB = dN
bv:
	hb = m.G1
	dP = 0
	if base.B2i32(hb == dP)|base.B2i32(cz == dP) != 0 {
		goto bw
	}
	O = bn
bx:
	he = m.G1
	hf = m.G1
	if hf != 0 {
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if O&3 != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)))
	if bp&31 != 26 {
		goto g
	}
	if bp&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bp & -131078
	dT = bp
	dU = dR
bz:
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	dV = dT
	dW = dU
	dX = base.B2i32(hh&64 == 0)
bA:
	if dX != 0 {
		goto bB
	}
	dY = 1
bC:
	if dY != 0 {
		goto bD
	}
bE:
	hk = m.G1
	if hk == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hu = m.G1
	if hu == 1 {
		k = d
		l = U
		n = aF
		o = ac
		p = ad
		q = c
		r = ae
		s = af
		t = cw
		u = I
		v = J
		w = e
		x = K
		y = L
		z = 2
		goto a
	}
	aG = d4
	goto N
bq:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 24
	gS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	gU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cy = gT
	bk = gY
	bl = gU
	bm = gV
	dM = gW
	dN = gX
	goto br
q:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = d3
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = cB
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 24
	d4 = 0
	goto p
bs:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cz = g5
	goto bt
bu:
	g7 = m.G0
	cA = g7 - 16
	m.G0 = cA
	dO = 12
	g8 = *(*int32)(unsafe.Add(a, uint32(cy+28)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+dO)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+328)))
	bn = ha
	bo = cA
	cB = cA + dO
	goto bv
bw:
	dQ = 1
	m.StepsLeft = b - 1
	hc = Fn4459(m, bn, bk, bl, dQ, bm, cB)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == dQ {
		d0 = bn
		d1 = bl
		d2 = bm
		d3 = 0
		goto q
	}
	O = hc
	goto bx
by:
	dV = bl
	dW = bm
	dX = bk
	goto bA
g:
	bq = int32(uint32(dR-12) >> 2)
	cC = 127
	hg = base.B2i32(uint32(bq) < uint32(cC))
	if uint32(bq) < uint32(cC) {
		goto bG
	}
	dS = cC
bH:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = dS<<19 | 1610612736
	dT = hg
	dU = bq
	goto bz
bG:
	dS = bq
	goto bH
bB:
	dY = he
	goto bC
bD:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(cz == 1) != 0 {
		goto bI
	}
bJ:
	goto bE
bI:
	m.StepsLeft = b - 1
	Fn4460(m, O)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	hj = m.G1
	if hj == dZ {
		d0 = O
		d1 = dV
		d2 = dW
		d3 = dZ
		goto q
	}
	goto bJ
bF:
	m.G0 = bo + 16
	d4 = O
	goto p
O:
	d5 = aG + 20
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = aG + 12
	*(*int64)(unsafe.Add(a, uint32(d6))) = 0
	br = d5
	bs = d6
	goto P
Q:
	m.StepsLeft = b - 1
	hx = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		k = d
		l = br
		n = aF
		o = bs
		p = ad
		q = c
		r = ae
		s = af
		t = aG
		u = I
		v = J
		w = e
		x = K
		y = L
		z = 3
		goto a
	}
	cD = hx
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = cD
	goto T
V:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE&8192 != 0 {
		goto bK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cF = hB
bL:
	bt = cE
	cG = base.B2i32(cF == 0)
	aH = cF
	goto W
bK:
	cF = int32(uint32(cE)>>15) & 127
	goto bL
X:
	if cG != 0 {
		aa = g
		ab = e
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = cH & 8192
	if ea != 0 {
		goto bM
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cI = hD
bN:
	if cI == 0 {
		aa = g
		ab = e
		goto b
	}
	aI = cI
	bu = cH
	bv = ea
	aJ = base.B2i32(16 < aH)
	goto Y
bM:
	cI = int32(uint32(cH)>>15) & 127
	goto bN
Z:
	if aJ != 0 {
		cM = bt
		bL = aI
		cN = aH
		aP = bu
		aQ = bv
		cO = aJ
		bM = I
		bN = J
		bO = K
		bP = L
		goto l
	}
	eb = base.B2i32(16 < aI)
	if 16 < aI {
		cM = bt
		bL = eb
		cN = aH
		aP = bu
		aQ = bv
		cO = aJ
		bM = I
		bN = J
		bO = K
		bP = L
		goto l
	}
	cJ = 12
	ec = eb
	P = c + cJ
	ed = 0
	Q = g + cJ
	V = d + cJ
	am = d + 20
	goto aa
ac:
	ei = bw & 8192
	if ei == 0 {
		goto bO
	}
	if int32(uint32(bw)>>15)&127 <= B {
		aa = g
		ab = e
		goto b
	}
	ej = V
bP:
	hI = *(*int32)(unsafe.Add(a, uint32(ej+B<<2)))
	ek = 0
	el = ek
	em = ei
	en = ek
	C = hI
	goto ad
bO:
	hG = *(*int32)(unsafe.Add(a, uint32(V)))
	if hG <= B {
		aa = g
		ab = e
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(am)))
	ej = hH
	goto bP
af:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&8192 == 0 {
		goto bQ
	}
	er = base.B2i32(uint32(int32(uint32(aK)>>15)&127) <= uint32(D))
	if uint32(int32(uint32(aK)>>15)&127) <= uint32(D) {
		bK = D
		aM = P
		aN = an
		aO = er
		goto e
	}
	es = P
	et = er
bR:
	hM = *(*int32)(unsafe.Add(a, uint32(es+an)))
	bx = D + 1
	by = hM
	bz = an + 4
	bA = et
	goto ag
bQ:
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	hK = base.B2i32(eq <= D)
	if eq <= D {
		bK = D
		aM = hK
		aN = an
		aO = aK
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	es = hL
	et = aK
	goto bR
ah:
	m.StepsLeft = b - 1
	hO = Fn3137(m, C, by)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		k = d
		l = bx
		n = by
		o = bz
		p = C
		q = c
		r = bA
		s = P
		t = g
		u = B
		v = Q
		w = e
		x = V
		y = am
		z = 4
		goto a
	}
	bB = hO
	goto ai
aj:
	eu = base.B2i32(bB == 0)
	if bB == 0 {
		D = bx
		eo = eu
		an = bz
		ep = bA
		goto ae
	}
	ev = eu
	goto ak
al:
	ew = 0
	ex = ew
	ey = ew
	goto am
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = eB & 8192
	ap = eB
	goto ap
aq:
	if cK == 0 {
		goto bS
	}
	eD = base.B2i32(uint32(E) < uint32(int32(uint32(ap)>>15)&127))
	if uint32(E) < uint32(int32(uint32(ap)>>15)&127) {
		bE = E
		bF = Q
		aL = eD
		goto k
	}
	eE = Q
	eF = eD
bT:
	bC = eE
	bD = eF
	goto ar
bS:
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	hU = base.B2i32(eC <= E)
	if eC <= E {
		eE = hU
		eF = ap
		goto bT
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bE = E
	bF = hV
	aL = ap
	goto k
as:
	m.StepsLeft = b - 1
	hX = Fn3076(m, g, C)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		k = d
		l = E
		n = bC
		o = ao
		p = C
		q = c
		r = bD
		s = P
		t = g
		u = B
		v = Q
		w = e
		x = V
		y = am
		z = 5
		goto a
	}
	cL = hX
	goto at
au:
	h1 = *(*int32)(unsafe.Add(a, uint32(bF+ao)))
	bG = bE + 1
	bH = h1
	bI = ao + 4
	goto av
aw:
	m.StepsLeft = b - 1
	h3 = Fn3137(m, C, bH)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		k = d
		l = bG
		n = bH
		o = bI
		p = C
		q = c
		r = aL
		s = P
		t = g
		u = B
		v = Q
		w = e
		x = V
		y = am
		z = 6
		goto a
	}
	bJ = h3
	goto ax
ay:
	eG = base.B2i32(bJ == 0)
	if bJ == 0 {
		E = bG
		ez = eG
		ao = bI
		eA = aL
		goto an
	}
	eH = eG
	goto az
aA:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = h7
	ee = aM
	ef = aN
	eg = C
	eh = aO
	B = B + 1
	goto ab
aB:
	if aQ != 0 {
		goto bU
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eI = h9
bV:
	bQ = eI
	cP = 0
	cQ = c + 12
	goto aC
bU:
	eI = int32(uint32(aP)>>15) & 127
	goto bV
aD:
	cR = 0
	ib = m.G1
	if ib == 2 {
		goto bW
	}
	cT = bQ
	eJ = cR
	cU = cR
bX:
	ik = m.G1
	if ik == 2 {
		goto bY
	}
	cV = cR
bZ:
	ir = m.G1
	if ir == 0 {
		goto b0
	}
	bR = eJ
b1:
	it = m.G1
	eK = 0
	if base.B2i32(it == eK)|base.B2i32(cV == eK) != 0 {
		goto b2
	}
	aR = bR
b3:
	iw = m.G1
	if iw == 0 {
		goto b4
	}
	cW = cU
b5:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(cV == 1) != 0 {
		goto b6
	}
b7:
	iC = m.G1
	if iC == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iM = m.G1
	if iM == 1 {
		k = d
		l = bQ
		n = bL
		o = cP
		p = aP
		q = c
		r = aQ
		s = cQ
		t = g
		u = bM
		v = bN
		w = e
		x = bO
		y = bP
		z = 7
		goto a
	}
	aq = eR
	goto aE
bW:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(cS)))
	ii = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = ih
	eJ = ij
	cU = ii
	goto bX
s:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = eQ
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cT
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = eP
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	eR = 0
	goto r
bY:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cV = iq
	goto bZ
b0:
	is = *(*int32)(unsafe.Add(a, _consts[57]))
	bR = is
	goto b1
b2:
	m.StepsLeft = b - 1
	iu = Fn4472(m, bR, 24, 18080124)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		eO = bR
		eP = cU
		eQ = 0
		goto s
	}
	aR = iu
	goto b3
b4:
	eL = aR + 20
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if ix&1 != 0 {
		goto b9
	}
	iy = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = iy
ca:
	cW = eM
	goto b5
b9:
	eM = eL
	goto ca
b6:
	m.StepsLeft = b - 1
	iA = Fn7491(m, cW, 18080196, cT)
	a = m.M
	b = m.StepsLeft
	eN = 1
	iB = m.G1
	if iB == eN {
		eO = aR
		eP = cW
		eQ = eN
		goto s
	}
	goto b7
b8:
	eR = aR
	goto r
aF:
	if aq == 0 {
		goto t
	}
	if aq&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 0
t:
	eS = 0
	eT = aq
	eU = c + 20
	goto aG
aI:
	eX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bT = eX & 8192
	bU = eX
	goto aJ
aK:
	if bT == 0 {
		goto cb
	}
	iS = base.B2i32(uint32(R) < uint32(int32(uint32(bU)>>15)&127))
	if uint32(R) < uint32(int32(uint32(bU)>>15)&127) {
		b5 = F
		b6 = R
		a2 = W
		a3 = bS
		a4 = X
		b7 = aS
		dc = iS
		b8 = X
		a5 = G
		b9 = ar
		ca = as
		cb = Y
		a6 = S
		cc = at
		cd = au
		goto m
	}
	eZ = X
cc:
	e0 = 0
	e1 = e0
	e2 = e0
	e3 = eZ
	av = F + 12
	aT = F + 20
	goto aL
cb:
	eY = *(*int32)(unsafe.Add(a, uint32(X)))
	iQ = base.B2i32(eY <= R)
	if eY <= R {
		eZ = bT
		goto cc
	}
	iR = *(*int32)(unsafe.Add(a, uint32(Y)))
	b5 = F
	b6 = R
	a2 = W
	a3 = bS
	a4 = iR
	b7 = aS
	dc = iQ
	b8 = X
	a5 = G
	b9 = ar
	ca = as
	cb = Y
	a6 = S
	cc = at
	cd = au
	goto m
aN:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if bV&8192 == 0 {
		goto cd
	}
	iW = base.B2i32(uint32(int32(uint32(bV)>>15)&127) <= uint32(T))
	if uint32(int32(uint32(bV)>>15)&127) <= uint32(T) {
		aa = G
		ab = S
		goto b
	}
	e6 = iW
	e7 = av
ce:
	iX = *(*int32)(unsafe.Add(a, uint32(aw+e7)))
	cY = e6
	Z = iX
	goto aO
cd:
	iU = *(*int32)(unsafe.Add(a, uint32(av)))
	if iU <= T {
		aa = G
		ab = S
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aT)))
	e6 = bV
	e7 = iV
	goto ce
aP:
	bW = 0
	iZ = m.G1
	if iZ == 2 {
		goto cf
	}
	j = W
	cZ = Z
	e8 = bW
	e9 = bW
	aV = bW
cg:
	i9 = m.G1
	if i9 == 2 {
		goto ch
	}
	bX = bW
ci:
	jg = m.G1
	if jg == 0 {
		goto cj
	}
	ax = cZ
	bY = e8
	aW = e9
ck:
	jh = m.G1
	if jh == 0 {
		goto cl
	}
	c1 = ax
	aX = aW
	aY = aV
cm:
	jj = m.G1
	if jj == 0 {
		goto cn
	}
	c3 = c1
co:
	jk = m.G1
	fd = 0
	if base.B2i32(jk == fd)|base.B2i32(bX == fd) != 0 {
		goto cp
	}
cq:
	jm = m.G1
	if jm == 0 {
		goto cr
	}
	fe = c3
cs:
	jn = m.G1
	if jn == 0 {
		goto ct
	}
	b0 = j
	b1 = fe
cu:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(bX == 1) != 0 {
		goto cv
	}
	c4 = b0
cw:
	js = m.G1
	if js == 0 {
		goto cx
	}
	aZ = c4
	b2 = b1
	b3 = aX
	b4 = aY
h:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(bX == 2) != 0 {
		goto cy
	}
cz:
	jv = m.G1
	if jv == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jF = m.G1
	if jF == 1 {
		k = F
		l = T
		n = W
		o = aw
		p = cY
		q = Z
		r = av
		s = aT
		t = G
		u = as
		v = Y
		w = S
		x = at
		y = au
		z = 8
		goto a
	}
	da = fi
	goto aQ
cf:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 20
	i3 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	i5 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	j = i4
	cZ = i8
	e8 = i5
	e9 = i6
	aV = i7
	goto cg
i:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = c9
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = c8
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 20
	fi = 0
	goto u
ch:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	bX = jf
	goto ci
cj:
	fa = m.G0
	c0 = fa - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = cZ
	ax = base.B2i32(j == 0)
	bY = c0
	aW = fa
	goto ck
cl:
	if ax != 0 {
		aZ = j
		b2 = ax
		b3 = aW
		b4 = aV
		goto h
	}
	if j&3 != 0 {
		aZ = j
		b2 = ax
		b3 = aW
		b4 = aV
		goto h
	}
	ji = *(*int32)(unsafe.Add(a, uint32(j)))
	if ji&31 != 12 {
		aZ = j
		b2 = ax
		b3 = aW
		b4 = aV
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j+16)))
	fc = fb & -2
	c1 = fc
	aX = fc
	aY = fb
	goto cm
cn:
	bZ = c1
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 18080124 {
		fe = bZ
		goto cs
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bZ+52)))
	if c2 != 0 {
		bZ = c2
		goto cB
	}
	c3 = c2
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4018(m, aX, 18080124)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		c5 = j
		c6 = c3
		c7 = aX
		c8 = aY
		c9 = 0
		goto i
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	ff = j + 20
	if aY&1 != 0 {
		goto cC
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = jo
cD:
	b0 = fg
	b1 = bY + 12
	goto cu
cC:
	fg = ff
	goto cD
cv:
	m.StepsLeft = b - 1
	jq = Fn7501(m, b0, b1)
	a = m.M
	b = m.StepsLeft
	fh = 1
	jr = m.G1
	if jr == fh {
		c5 = b0
		c6 = b1
		c7 = aX
		c8 = aY
		c9 = fh
		goto i
	}
	c4 = jq
	goto cw
cx:
	m.G0 = bY + 16
	fi = base.B2i32(c4 != 0)
	goto u
cy:
	m.StepsLeft = b - 1
	Fn4019(m, aZ, 16796388)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		c5 = aZ
		c6 = b2
		c7 = b3
		c8 = b4
		c9 = 2
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	a1 = da
	goto aS
aT:
	fj = jG
	goto aU
aV:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(ar == 9) != 0 {
		goto cE
	}
	fk = Z
cF:
	db = fk
	goto aW
cE:
	m.StepsLeft = b - 1
	jJ = Fn3076(m, G, Z)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		k = F
		l = T
		n = W
		o = aw
		p = a1
		q = Z
		r = av
		s = aT
		t = G
		u = as
		v = Y
		w = S
		x = at
		y = au
		z = 9
		goto a
	}
	fk = jJ
	goto cF
aX:
	T = T + 1
	aw = aw + 4
	e4 = a1
	e5 = db
	goto aM
aY:
	jN = *(*int32)(unsafe.Add(a, uint32(a3+a4)))
	ce = jN
	goto aZ
a0:
	cf = 0
	jP = m.G1
	if jP == 2 {
		goto cG
	}
	H = a2
	ay = ce
	a8 = cf
	fl = cf
	a9 = cf
cH:
	jZ = m.G1
	if jZ == 2 {
		goto cI
	}
	ba = cf
cJ:
	j6 = m.G1
	if j6 != 0 {
		goto cK
	}
	az = base.B2i32(H == 0)
cL:
	j7 = m.G1
	if j7 == 0 {
		goto cM
	}
	dd = a8
	aA = az
	aB = a9
cN:
	j9 = m.G1
	if j9 == 0 {
		goto cO
	}
	df = dd
cP:
	ka = m.G1
	fo = 0
	if base.B2i32(ka == fo)|base.B2i32(ba == fo) != 0 {
		goto cQ
	}
cR:
	kc = m.G1
	if kc == 0 {
		goto cS
	}
	fp = df
cT:
	kd = m.G1
	if kd == 0 {
		goto cU
	}
	ch = fp
cV:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(ba == 1) != 0 {
		goto cW
	}
	bb = ch
cX:
	ki = m.G1
	if ki == 0 {
		goto cY
	}
cZ:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(ba == 2) != 0 {
		goto c0
	}
c:
	kl = m.G1
	if kl == 0 {
		goto c1
	}
	ci = bb
	cj = aA
	ck = aB
j:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(ba == 3) != 0 {
		goto c2
	}
c3:
	ko = m.G1
	if ko == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ky = m.G1
	if ky == 1 {
		k = b5
		l = b6
		n = a2
		o = a3
		p = a4
		q = b7
		r = ce
		s = b8
		t = a5
		u = ca
		v = cb
		w = a6
		x = cc
		y = cd
		z = 10
		goto a
	}
	fu = ft
	goto a1
cG:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 20
	jT = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(a7)))
	jV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	H = jU
	ay = jY
	a8 = jV
	fl = jW
	a9 = jX
	goto cH
d:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = co
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = H
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cn
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 20
	ft = 0
	goto v
cI:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ba = j5
	goto cJ
cK:
	az = fl
	goto cL
cM:
	if az != 0 {
		ci = a8
		cj = az
		ck = a9
		goto j
	}
	if H&3 != 0 {
		ci = a8
		cj = az
		ck = a9
		goto j
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if j8&31 != 12 {
		ci = a8
		cj = az
		ck = a9
		goto j
	}
	fm = *(*int32)(unsafe.Add(a, uint32(H+16)))
	fn = fm & -2
	dd = fn
	aA = fn
	aB = fm
	goto cN
cO:
	cg = dd
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 18080124 {
		fp = cg
		goto cT
	}
	de = *(*int32)(unsafe.Add(a, uint32(cg+52)))
	if de != 0 {
		cg = de
		goto c5
	}
	df = de
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4018(m, aA, 18080124)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cl = df
		cm = aA
		cn = aB
		co = 0
		goto d
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	fq = H + 20
	if aB&1 != 0 {
		goto c6
	}
	ke = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = ke
c7:
	ch = fr
	goto cV
c6:
	fr = fq
	goto c7
cW:
	m.StepsLeft = b - 1
	kg = Fn7499(m, ch, ay)
	a = m.M
	b = m.StepsLeft
	fs = 1
	kh = m.G1
	if kh == fs {
		cl = ch
		cm = aA
		cn = aB
		co = fs
		goto d
	}
	bb = kg
	goto cX
cY:
	if bb != 0 {
		goto c
	}
	if ay == 0 {
		goto c
	}
	if ay&3 != 0 {
		goto c
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4466(m, H, ay)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		cl = bb
		cm = aA
		cn = aB
		co = 2
		goto d
	}
	goto c
c1:
	ft = base.B2i32(bb == 0)
	goto v
c2:
	m.StepsLeft = b - 1
	Fn4019(m, H, 16796388)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		cl = ci
		cm = cj
		cn = ck
		co = 3
		goto d
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	F = b5
	R = b6 + 1
	W = a2
	bS = a3 + 4
	eV = a4
	aS = b7
	eW = fu
	X = b8
	G = a5
	ar = b9
	as = ca
	Y = cb
	S = a6
	at = cc
	au = cd
	goto aH
a3:
	m.G0 = ab + 16
	m.StepsLeft = b
	return aa
}
func Fn3194(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ex, ey, ez, eA, eB, t, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, c, cL, a2, V, W, y, z, E, X, A, eM, eN, eO, eP, eQ int32
	var eR, eS, q, eT, Y, eU, a3, a4, a5, eV, cM, eW, cN, eX, eY, eZ int32
	var cO, a6, e0, cP, e1, cQ, e2, cR, bQ, cS, e3, e4, cT, cU, a7, bR int32
	var a8, at, u, e5, cV, cW, cX, cY, e6, cZ, c0, bS, a9, bT, e7, bU int32
	var e8, e9, fa, fb, fc, bV, fd, fe, ff, bW, c1, bX, fg, fh, fi, fj int32
	var fk, fl, fm, bY, fn, fo, ba, fp, c2, fq, fr, au, fs, c3, ft, fu int32
	var c4, bZ, fv, fw, c5, fx, fy, c6, c7, c8, fz, fA, fB, fC, fD, fE int32
	var b0, fF, fG, fH, c9, da, fI, Z, fJ, db, fK, dc, fL, bb, bc, b1 int32
	var b2, F, fM, fN, fO, v, fP, dd, O, P, de, aa, av, G, df, fQ int32
	var dg, b3, ab, fR, b4, b5, b6, dh, di, dj, fS, dk, bd, fT, b7, b8 int32
	var b9, fU, fV, fW, ca, fX, Q, be, R, H, fY, fZ, dl, f0, dm, I int32
	var f1, f2, f3, bf, f4, bg, f5, f6, f7, f8, f9, aw, ga, gb, gc, gd int32
	var ge, B, ac, ax, dn, ay, gf, gg, gh, gi, gj, gk, gl, az, gm, ad int32
	var gn, gp, do, dp, cb, ae, af, gq, bh, cc, cd, gr, dq, gs, gt, dr int32
	var gu, ds, gv, dt, bi, gw, gx, du, gy, aA, gz, gA, gB, gC, bj, bk int32
	var bl, gD, gE, gF, bm, bn, bo, bp, gG, gH, gI, gJ, gK, gL, aB, gM int32
	var gN, gO, dv, gP, ce, gQ, gR, aC, dw, gS, gT, gU, dx, cf, gV, ag int32
	var cg, dy, dz, ch, ci, cj, ck, cl, gW, dA, dB, gX, dC, dD, cm, bq int32
	var cn, co, gY, cp, gZ, g0, g1, g2, g3, cq, g4, g5, g6, cr, dE, cs int32
	var g7, g8, g9, ha, hb, hc, hd, ct, he, hf, br, hg, dF, hh, hi, aD int32
	var hj, dG, hk, hl, dH, cu, hm, hn, dI, ho, hp, dJ, dK, dL, hq, hr int32
	var hs, ht, hu, hv, cv, hw, hx, hy, dM, hz, ah, hA, dN, dO, dP, dQ int32
	var d, dR, C, r, aE, dS, S, J, w, K, T, hB, dT, cw, ai, hC int32
	var dU, hD, hE, dV, dW, dX, bs, U, hF, bt, hG, hH, hI, hJ, hK, cx int32
	var hL, hM, hN, L, aF, dY, hO, hP, hQ, hR, hS, hT, hU, cy, hV, aj int32
	var hW, hX, dZ, d0, d1, bu, bv, hY, cz, d2, hZ, d3, h0, h1, h2, d4 int32
	var h3, d5, h4, bw, bx, h5, d6, h6, h7, d7, d8, d9, h8, h9, ia, ib int32
	var ic, id, cA, ie, ig, ih, ea, ii, N, ij, ak, ik, eb, by, bz, il int32
	var ec, im, in, io, ip, ed, aG, iq, ee, al, ef, eg, aH, ir, eh, is int32
	var cB, ei, it, iu, aI, bA, ej, ek, el, em, bB, bC, bD, iv, iw, ix int32
	var iy, iz, iA, iB, iC, cC, iD, iE, iF, cD, cE, cF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, en, iO, iP, iQ, iR, iS, iT, iU, cG, iV, iW, iX int32
	var iY, iZ, bE, aJ, aK, am, aL, i0, i1, bF, i2, bG, i3, i4, i5, i6 int32
	var i7, aM, i8, i9, ja, jb, jc, D, an, aN, eo, aO, jd, je, jf, jg int32
	var jh, ji, jj, aP, jk, ao, jl, jm, ep, eq, cH, ap, aq, jn, bH, cI int32
	var cJ, jo, er, jp, jq, es, jr, et, js, eu, bI, jt, ju, ev, jv, aQ int32
	var jw, jx, jy, jz, bJ, bK, bL, jA, jB, jC, bM, bN, bO, bP, jD, jE int32
	var jF, jG, jH, jI, aR, jJ, jK, jL, ew, jM, cK, jN, ar, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, as, a0, jO, jP, jQ, a1, jR, e, f, g, h int32
	var i, j, k, l, n, o, p, jS, jT, jU, jV, jW, jX, x, jY, jZ int32
	var j0 int32
	_, _ = fw, hn
	s = 0
	ex = m.G1
	if ex == 2 {
		goto y
	}
	c = l0
	cL = s
	a2 = s
	V = s
	W = s
	y = s
	z = s
	E = s
	X = s
	A = s
z:
	eM = m.G1
	if eM == 2 {
		goto A
	}
	q = s
B:
	eT = m.G1
	if eT != 0 {
		goto C
	}
	Y = base.B2i32(c == 0)
D:
	eU = m.G1
	if eU == 0 {
		goto E
	}
	a4 = Y
	a5 = a2
F:
	eV = m.G1
	if a4 != 0 {
		goto G
	}
	cM = 1
H:
	if cM != 0 {
		goto I
	}
	a6 = a5
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	a7 = a4
	bR = a6
	a8 = V
	at = W
	u = X
L:
	e5 = m.G1
	if e5 == 0 {
		goto M
	}
	bS = a7
	a9 = bR
	bT = a8
N:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 1) != 0 {
		goto O
	}
	Z = bS
P:
	fJ = m.G1
	if fJ == 0 {
		goto Q
	}
	bb = Z
	bc = a9
	b1 = bT
	b2 = at
	F = E
R:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	v = z
T:
	fP = m.G1
	if fP == 0 {
		goto U
	}
	dd = bc
	O = A
V:
	P = c
	de = bb
	aa = dd
	av = b1
	G = b2
	df = y
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = m.G1
	if fQ == 0 {
		goto X
	}
	b3 = de
	ab = df
Y:
	fR = m.G1
	if fR == 0 {
		goto Z
	}
	b7 = b3
	b8 = aa
	b9 = av
aa:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(q == 3) != 0 {
		goto ab
	}
	ca = P
ac:
	fX = m.G1
	if fX == 0 {
		goto ad
	}
	Q = ca
	be = b7
	R = b8
	H = b9
l:
	fY = m.G1
	if fY == 0 {
		goto ae
	}
	I = be
af:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(q == 4) != 0 {
		goto ag
	}
	bf = ab
ah:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(q == 5) != 0 {
		goto ai
	}
	ce = bf
aj:
	gQ = m.G1
	gR = m.G1
	if gR != 0 {
		goto ak
	}
	aC = base.B2i32(ce == 0)
al:
	if aC != 0 {
		goto am
	}
	dw = 1
an:
	if dw != 0 {
		goto ao
	}
	cf = I
ap:
	gV = m.G1
	if gV == 0 {
		goto aq
	}
	ag = Q
	cg = cf
	dy = R
	dz = H
	ch = G
	ci = aC
	cj = v
	ck = F
	cl = O
ar:
	gW = m.G1
	if gW == 0 {
		goto as
	}
	cm = cg
	bq = dy
	cn = dz
	co = ch
at:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(q == 7) != 0 {
		goto au
	}
	ah = cm
av:
	hA = m.G1
	if hA == 0 {
		goto aw
	}
	dO = bq
	dP = cj
	dQ = ck
ax:
	d = ag
	dR = ah
	C = dO
	r = cn
	aE = co
	dS = ci
	S = q
	J = dP
	w = dQ
	K = u
	T = cl
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto az
	}
	cw = dR
	ai = dS
aA:
	hC = m.G1
	if hC == 0 {
		goto aB
	}
	bs = cw
	U = ai
aC:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(S == 8) != 0 {
		goto aD
	}
	N = aE
aE:
	ij = m.G1
	if ij == 0 {
		goto aF
	}
	by = bs
	bz = C
aG:
	il = m.G1
	if by != 0 {
		goto aH
	}
	ec = 1
aI:
	if ec != 0 {
		goto aJ
	}
	aG = bz
aK:
	iq = m.G1
	if iq == 0 {
		goto aL
	}
	bB = by
	bC = aG
	bD = r
aM:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(S == 10) != 0 {
		goto aN
	}
aO:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(S == 11) != 0 {
		goto aP
	}
aQ:
	iZ = m.G1
	if iZ == 0 {
		goto aR
	}
	bE = bB
	aJ = bC
	aK = bD
	am = N
	aL = U
m:
	i0 = m.G1
	if i0 == 0 {
		goto aS
	}
	bF = bE
aT:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(S == 12) != 0 {
		goto aU
	}
	cK = bF
aV:
	jN = m.G1
	if jN == 0 {
		goto aW
	}
	ar = d
	aS = cK
	aT = aJ
	aU = aK
	aV = am
	aW = aL
	aX = S
	aY = J
	aZ = w
	as = K
	a0 = T
b:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aX == 13) != 0 {
		goto aX
	}
aY:
	jQ = m.G1
	if jQ == 0 {
		goto aZ
	}
	a1 = as
c:
	jR = m.G1
	if jR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 40
	eB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	eD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(t)+36))
	eL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = eC
	cL = eL
	a2 = eD
	V = eE
	W = eF
	y = eG
	z = eI
	E = eH
	X = eJ
	A = eK
	goto z
a:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = p
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = o
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 40
	m.StepsLeft = b
	return 0
A:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	q = eS
	goto B
C:
	Y = cL
	goto D
E:
	if Y != 0 {
		ar = c
		aS = Y
		aT = a2
		aU = V
		aV = W
		aW = y
		aX = q
		aY = z
		aZ = E
		as = X
		a0 = A
		goto b
	}
	if c&3 != 0 {
		ar = c
		aS = Y
		aT = a2
		aU = V
		aV = W
		aW = y
		aX = q
		aY = z
		aZ = E
		as = X
		a0 = A
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&2048 != 0 {
		ar = c
		aS = Y
		aT = a3
		aU = V
		aV = W
		aW = y
		aX = q
		aY = z
		aZ = E
		as = X
		a0 = A
		goto b
	}
	a4 = base.B2i32(a3&16415 != 16389)
	a5 = a3
	goto F
G:
	cM = eV
	goto H
I:
	eW = m.G1
	cN = 0
	if base.B2i32(eW == cN)|base.B2i32(q == cN) != 0 {
		goto a1
	}
a2:
	eY = m.G1
	if eY != 0 {
		goto a3
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = eZ
a4:
	a6 = cO
	goto J
a1:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		e = c
		f = a4
		g = a5
		h = V
		i = W
		j = y
		k = z
		l = E
		n = X
		o = A
		p = 0
		goto a
	}
	goto a2
a3:
	cO = a5
	goto a4
K:
	cP = 2
	if a6&8192 != 0 {
		goto a5
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cQ = e1
a6:
	if cQ < 2 {
		a1 = cP
		goto c
	}
	e2 = m.G0
	cR = 16
	bQ = e2 - cR
	m.G0 = bQ
	cS = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = cS
	e3 = *(*int32)(unsafe.Add(a, uint32(cS+8)))
	m.StepsLeft = b - 1
	e4 = Fn8587(m, e3)
	a = m.M
	b = m.StepsLeft
	m.G0 = bQ + cR
	cT = base.B2i32(e4 != 0)
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = cU
	bR = cT
	a8 = base.B2i32(cT == 0)
	at = cU & 8192
	u = cP
	goto L
a5:
	cQ = int32(uint32(a6)>>15) & 127
	goto a6
M:
	if a8 != 0 {
		ag = c
		cg = a7
		dy = bR
		dz = a8
		ch = at
		ci = y
		cj = z
		ck = E
		cl = A
		goto ar
	}
	cV = 0
	cW = base.B2i32(at == cV)
	if cW == cV {
		goto a7
	}
	cY = c + 12
	e6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	c0 = e6
a8:
	bS = cZ
	a9 = c0
	bT = cW
	goto N
a7:
	cX = int32(uint32(a7) >> 15)
	cZ = cX
	c0 = cX & 127
	goto a8
O:
	bU = 0
	e8 = m.G1
	if e8 == 2 {
		goto a9
	}
	bW = a9
	c1 = bU
	bX = bU
ba:
	fg = m.G1
	if fg == 2 {
		goto bb
	}
	bY = bU
bc:
	fn = m.G1
	if fn == 0 {
		goto bd
	}
	ba = c1
be:
	fp = m.G1
	c2 = 0
	if base.B2i32(fp == c2)|base.B2i32(bY == c2) != 0 {
		goto bf
	}
	au = ba
bg:
	fs = m.G1
	if fs == 0 {
		goto bh
	}
	bZ = bX
bi:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bY == 1) != 0 {
		goto bj
	}
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	da = 1
	fI = m.G1
	if fI == da {
		e = c
		f = bS
		g = a9
		h = bT
		i = at
		j = y
		k = z
		l = E
		n = u
		o = A
		p = da
		goto a
	}
	Z = c9
	goto P
a9:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bV)))
	fe = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = fd
	c1 = ff
	bX = fe
	goto ba
o:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = c8
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = c7
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	c9 = 0
	goto n
bb:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bY = fm
	goto bc
bd:
	fo = *(*int32)(unsafe.Add(a, _consts[57]))
	ba = fo
	goto be
bf:
	m.StepsLeft = b - 1
	fq = Fn4472(m, ba, 24, 18080124)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		c6 = ba
		c7 = bX
		c8 = 0
		goto o
	}
	au = fq
	goto bg
bh:
	c3 = au + 20
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if ft&1 != 0 {
		goto bm
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fu
bn:
	bZ = c4
	goto bi
bm:
	c4 = c3
	goto bn
bj:
	m.StepsLeft = b - 1
	fw = Fn7491(m, bZ, 18080196, bW)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fx = m.G1
	if fx == c5 {
		c6 = au
		c7 = bZ
		c8 = c5
		goto o
	}
	goto bk
bl:
	c9 = au
	goto n
Q:
	if Z == 0 {
		goto p
	}
	if Z&3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = 0
p:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db&8192 != 0 {
		goto bo
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dc = fK
bp:
	fL = *(*int32)(unsafe.Add(a, _consts[52]))
	bb = fL
	bc = dc
	b1 = c + 12
	b2 = 0
	F = Z
	goto R
bo:
	dc = int32(uint32(db)>>15) & 127
	goto bp
S:
	m.StepsLeft = b - 1
	fN = Fn3062(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = bb
		g = bc
		h = b1
		i = b2
		j = y
		k = z
		l = F
		n = u
		o = A
		p = 2
		goto a
	}
	v = fN
	goto T
U:
	dd = 0
	O = c + 20
	goto V
X:
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	b3 = dg
	ab = dg & 8192
	goto Y
Z:
	if ab == 0 {
		goto bq
	}
	b5 = int32(uint32(b3)>>15) & 127
	if uint32(aa) < uint32(b5) {
		Q = P
		be = b5
		R = aa
		H = av
		goto l
	}
	b6 = b5
br:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if dh&8192 != 0 {
		goto bs
	}
	dj = v + 12
	fS = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = dj
	bd = fS
bt:
	fT = base.B2i32(bd == b6)
	if bd == b6 {
		a1 = u
		goto c
	}
	b7 = fT
	b8 = bd
	b9 = dk
	goto aa
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b4 <= aa {
		b6 = b4
		goto br
	}
	Q = P
	be = b4
	R = aa
	H = av
	goto l
bs:
	di = int32(uint32(dh) >> 15)
	dk = di
	bd = di & 127
	goto bt
ab:
	m.StepsLeft = b - 1
	fV = Fn3124(m, P, v)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		e = P
		f = b7
		g = b8
		h = b9
		i = G
		j = ab
		k = v
		l = F
		n = u
		o = O
		p = 3
		goto a
	}
	ca = fV
	goto ac
ad:
	m.StepsLeft = b
	return ca
ae:
	if be != 0 {
		goto bu
	}
	dm = 2
bv:
	I = dm
	goto af
bu:
	if ab != 0 {
		goto bw
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	dl = fZ
bx:
	f0 = *(*int32)(unsafe.Add(a, uint32(dl+G)))
	dm = f0
	goto bv
bw:
	dl = H
	goto bx
ag:
	m.StepsLeft = b - 1
	f2 = Fn8776(m, I)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		e = Q
		f = I
		g = R
		h = H
		i = G
		j = ab
		k = v
		l = F
		n = u
		o = O
		p = 4
		goto a
	}
	bf = f2
	goto ah
ai:
	bg = 0
	f5 = m.G1
	if f5 == 2 {
		goto by
	}
	B = F
	ac = bf
	ax = bg
	dn = bg
	ay = bg
bz:
	gf = m.G1
	if gf == 2 {
		goto bA
	}
	az = bg
bB:
	gm = m.G1
	if gm != 0 {
		goto bC
	}
	ad = base.B2i32(B == 0)
bD:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	cb = ax
	ae = ad
	af = ay
bF:
	gq = m.G1
	if gq == 0 {
		goto bG
	}
	cd = cb
bH:
	gr = m.G1
	dq = 0
	if base.B2i32(gr == dq)|base.B2i32(az == dq) != 0 {
		goto bI
	}
bJ:
	gt = m.G1
	if gt == 0 {
		goto bK
	}
	dr = cd
bL:
	gu = m.G1
	if gu == 0 {
		goto bM
	}
	bi = dr
bN:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(az == 1) != 0 {
		goto bO
	}
	aA = bi
bP:
	gz = m.G1
	if gz == 0 {
		goto bQ
	}
bR:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(az == 2) != 0 {
		goto bS
	}
d:
	gC = m.G1
	if gC == 0 {
		goto bT
	}
	bj = aA
	bk = ae
	bl = af
h:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(az == 3) != 0 {
		goto bU
	}
bV:
	gF = m.G1
	if gF == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gP = m.G1
	if gP == 1 {
		e = Q
		f = I
		g = R
		h = H
		i = G
		j = bf
		k = v
		l = F
		n = u
		o = O
		p = 5
		goto a
	}
	ce = dv
	goto aj
by:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 20
	f9 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aw)))
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	B = ga
	ac = ge
	ax = gb
	dn = gc
	ay = gd
	goto bz
e:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = bp
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = B
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bo
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 20
	dv = 0
	goto q
bA:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	az = gl
	goto bB
bC:
	ad = dn
	goto bD
bE:
	if ad != 0 {
		bj = ax
		bk = ad
		bl = ay
		goto h
	}
	if B&3 != 0 {
		bj = ax
		bk = ad
		bl = ay
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	if gp&31 != 12 {
		bj = ax
		bk = ad
		bl = ay
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dp = do & -2
	cb = dp
	ae = dp
	af = do
	goto bF
bG:
	bh = cb
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 18080124 {
		dr = bh
		goto bL
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bh+52)))
	if cc != 0 {
		bh = cc
		goto bX
	}
	cd = cc
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4018(m, ae, 18080124)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		bm = cd
		bn = ae
		bo = af
		bp = 0
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	ds = B + 20
	if af&1 != 0 {
		goto bY
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = gv
bZ:
	bi = dt
	goto bN
bY:
	dt = ds
	goto bZ
bO:
	m.StepsLeft = b - 1
	gx = Fn7499(m, bi, ac)
	a = m.M
	b = m.StepsLeft
	du = 1
	gy = m.G1
	if gy == du {
		bm = bi
		bn = ae
		bo = af
		bp = du
		goto e
	}
	aA = gx
	goto bP
bQ:
	if aA != 0 {
		goto d
	}
	if ac == 0 {
		goto d
	}
	if ac&3 != 0 {
		goto d
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn4466(m, B, ac)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		bm = aA
		bn = ae
		bo = af
		bp = 2
		goto e
	}
	goto d
bT:
	dv = base.B2i32(aA == 0)
	goto q
bU:
	m.StepsLeft = b - 1
	Fn4019(m, B, 16796388)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		bm = bj
		bn = bk
		bo = bl
		bp = 3
		goto e
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aC = ce
	goto al
am:
	dw = gQ
	goto an
ao:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(q == 6) != 0 {
		goto b0
	}
	dx = I
b1:
	cf = dx
	goto ap
b0:
	m.StepsLeft = b - 1
	gT = Fn3076(m, v, I)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		e = Q
		f = I
		g = R
		h = H
		i = G
		j = aC
		k = v
		l = F
		n = u
		o = O
		p = 6
		goto a
	}
	dx = gT
	goto b1
aq:
	P = Q
	de = cf
	aa = R + 1
	av = H
	G = G + 4
	df = aC
	goto W
as:
	if ch != 0 {
		goto b2
	}
	dB = ag + 12
	gX = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = dB
	dD = gX
b3:
	cm = dC
	bq = dD
	cn = ag + 12
	co = 0
	goto at
b2:
	dA = int32(uint32(cg) >> 15)
	dC = dA
	dD = dA & 127
	goto b3
au:
	cp = 0
	gZ = m.G1
	if gZ == 2 {
		goto b4
	}
	cr = bq
	dE = cp
	cs = cp
b5:
	g7 = m.G1
	if g7 == 2 {
		goto b6
	}
	ct = cp
b7:
	he = m.G1
	if he == 0 {
		goto b8
	}
	br = dE
b9:
	hg = m.G1
	dF = 0
	if base.B2i32(hg == dF)|base.B2i32(ct == dF) != 0 {
		goto ca
	}
	aD = br
cb:
	hj = m.G1
	if hj == 0 {
		goto cc
	}
	cu = cs
cd:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ct == 1) != 0 {
		goto ce
	}
cf:
	hp = m.G1
	if hp == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hz = m.G1
	if hz == 1 {
		e = ag
		f = cm
		g = bq
		h = cn
		i = co
		j = ci
		k = cj
		l = ck
		n = u
		o = cl
		p = 7
		goto a
	}
	ah = dM
	goto av
b4:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	cr = g4
	dE = g6
	cs = g5
	goto b5
s:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = dL
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cr
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = dK
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	dM = 0
	goto r
b6:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	ct = hd
	goto b7
b8:
	hf = *(*int32)(unsafe.Add(a, _consts[57]))
	br = hf
	goto b9
ca:
	m.StepsLeft = b - 1
	hh = Fn4472(m, br, 24, 18080124)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		dJ = br
		dK = cs
		dL = 0
		goto s
	}
	aD = hh
	goto cb
cc:
	dG = aD + 20
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aD+16))))
	if hk&1 != 0 {
		goto ch
	}
	hl = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = hl
ci:
	cu = dH
	goto cd
ch:
	dH = dG
	goto ci
ce:
	m.StepsLeft = b - 1
	hn = Fn7491(m, cu, 18080196, cr)
	a = m.M
	b = m.StepsLeft
	dI = 1
	ho = m.G1
	if ho == dI {
		dJ = aD
		dK = cu
		dL = dI
		goto s
	}
	goto cf
cg:
	dM = aD
	goto r
aw:
	dN = 0
	if ah == dN {
		goto t
	}
	if ah&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 0
t:
	dO = dN
	dP = ag + 20
	dQ = ah
	goto ax
az:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = dT & 8192
	ai = dT
	goto aA
aB:
	if cw == 0 {
		goto cj
	}
	dV = base.B2i32(uint32(C) < uint32(int32(uint32(ai)>>15)&127))
	if uint32(C) < uint32(int32(uint32(ai)>>15)&127) {
		bE = r
		aJ = C
		aK = r
		am = aE
		aL = dV
		goto m
	}
	dW = r
	dX = dV
ck:
	bs = dW
	U = dX
	goto aC
cj:
	dU = *(*int32)(unsafe.Add(a, uint32(r)))
	hD = base.B2i32(dU <= C)
	if dU <= C {
		dW = hD
		dX = ai
		goto ck
	}
	hE = *(*int32)(unsafe.Add(a, uint32(J)))
	bE = hE
	aJ = C
	aK = r
	am = aE
	aL = ai
	goto m
aD:
	bt = 0
	hG = m.G1
	if hG == 2 {
		goto cl
	}
	L = w
	aF = bt
	dY = bt
cm:
	hO = m.G1
	if hO == 2 {
		goto cn
	}
	cy = bt
co:
	hV = m.G1
	if hV != 0 {
		goto cp
	}
	aj = base.B2i32(L == 0)
cq:
	hW = m.G1
	if hW == 0 {
		goto cr
	}
	d1 = bt
	bu = aF
	bv = aj
cs:
	hY = m.G1
	if hY == 0 {
		goto ct
	}
cu:
	hZ = m.G1
	d3 = 0
	if base.B2i32(hZ == d3)|base.B2i32(cy == d3) != 0 {
		goto cv
	}
cw:
	h1 = m.G1
	if h1 == 0 {
		goto cx
	}
cy:
	h2 = m.G1
	if h2 == 0 {
		goto cz
	}
	bw = bu
	bx = bv
i:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(cy == 1) != 0 {
		goto cA
	}
cB:
	h7 = m.G1
	if h7 == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ii = m.G1
	if ii == 1 {
		e = d
		f = bs
		g = C
		h = r
		i = aE
		j = U
		k = J
		l = w
		n = K
		o = T
		p = 8
		goto a
	}
	N = ea
	goto aE
cl:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 12
	hK = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cx)))
	hM = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	L = hL
	aF = hN
	dY = hM
	goto cm
v:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = d9
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = L
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = d7
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 12
	ea = 0
	goto u
cn:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cy = hU
	goto co
cp:
	aj = dY
	goto cq
cr:
	if aj != 0 {
		bw = aF
		bx = aj
		goto i
	}
	if L&3 != 0 {
		bw = aF
		bx = aj
		goto i
	}
	hX = *(*int32)(unsafe.Add(a, uint32(L)))
	if hX&31 != 12 {
		bw = aF
		bx = aj
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	d0 = dZ & -2
	d1 = d0
	bu = dZ
	bv = d0
	goto cs
ct:
	cz = d1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz == 18080124 {
		goto cy
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cz+52)))
	if d2 != 0 {
		cz = d2
		goto cD
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn4018(m, bv, 18080124)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		d7 = bu
		d8 = bv
		d9 = 0
		goto v
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	d4 = L + 20
	if bu&1 != 0 {
		goto cE
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = h3
cF:
	h4 = *(*int32)(unsafe.Add(a, uint32(d5+12)))
	ea = h4
	goto u
cE:
	d5 = d4
	goto cF
cA:
	m.StepsLeft = b - 1
	Fn4019(m, L, 16796388)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	h6 = m.G1
	if h6 == d6 {
		d7 = bw
		d8 = bx
		d9 = d6
		goto v
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&8192 != 0 {
		goto cG
	}
	ik = *(*int32)(unsafe.Add(a, uint32(r)))
	eb = ik
cH:
	if eb == N {
		a1 = K
		goto c
	}
	if ak&2048 != 0 {
		ar = d
		aS = bs
		aT = ak
		aU = r
		aV = N
		aW = U
		aX = S
		aY = J
		aZ = w
		as = K
		a0 = T
		goto b
	}
	by = base.B2i32(ak&16415 != 16389)
	bz = ak
	goto aG
cG:
	eb = int32(uint32(ak)>>15) & 127
	goto cH
aH:
	ec = il
	goto aI
aJ:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(S == 9) != 0 {
		goto cI
	}
cJ:
	io = m.G1
	if io != 0 {
		goto cK
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	ed = ip
cL:
	aG = ed
	goto aK
cI:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		e = d
		f = by
		g = bz
		h = r
		i = N
		j = U
		k = J
		l = w
		n = K
		o = T
		p = 9
		goto a
	}
	goto cJ
cK:
	ed = bz
	goto cL
aL:
	if aG&8192 != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	al = aG
cN:
	ef = 0
	eg = base.B2i32(al&4096 == ef)
	if eg == ef {
		goto cO
	}
	ek = eg
	el = al
	em = r
cP:
	bB = ek
	bC = el
	bD = em
	goto aM
cM:
	ee = aG & -4161537
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	al = ee
	goto cN
cO:
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ir = base.B2i32(aH == 0)
	if aH == 0 {
		aI = al
		bA = ir
		goto j
	}
	eh = aH & 3
	if eh != 0 {
		aI = al
		bA = eh
		goto j
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	cB = is & 8
	if cB != 0 {
		aI = al
		bA = cB
		goto j
	}
	ei = aH + 16
	it = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = it - 1
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = iu
	bA = cB
j:
	ej = aI&-12289 | 8192
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	ek = ej
	el = aI
	em = bA
	goto cP
aN:
	m.StepsLeft = b - 1
	Fn3075(m, d, N)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		e = d
		f = bB
		g = bC
		h = bD
		i = N
		j = U
		k = J
		l = w
		n = K
		o = T
		p = 10
		goto a
	}
	goto aO
aP:
	iy = m.G1
	if iy == 2 {
		goto cQ
	}
	cD = d
	cE = w
	cF = 1749
cR:
	iG = m.G1
	iH = m.G1
	if iH == 2 {
		goto cS
	}
	en = 0
cT:
	if base.B2i32(iG == 0)|base.B2i32(en == 0) != 0 {
		goto cU
	}
w:
	iY = m.G1
	if iY == 1 {
		e = d
		f = bB
		g = bC
		h = bD
		i = N
		j = U
		k = J
		l = w
		n = K
		o = T
		p = 11
		goto a
	}
	goto aQ
cQ:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 12
	iC = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(cC)))
	iE = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cD = iF
	cE = iD
	cF = iE
	goto cR
cV:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = 0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	goto w
cS:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	en = iN
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn7303(m, cE, cF, cD)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto cV
	}
	goto w
aR:
	a1 = d
	goto c
aS:
	i1 = *(*int32)(unsafe.Add(a, uint32(bE+am)))
	bF = i1
	goto aT
aU:
	bG = 0
	i3 = m.G1
	if i3 == 2 {
		goto cW
	}
	D = w
	an = bF
	aN = bG
	eo = bG
	aO = bG
cX:
	jd = m.G1
	if jd == 2 {
		goto cY
	}
	aP = bG
cZ:
	jk = m.G1
	if jk != 0 {
		goto c0
	}
	ao = base.B2i32(D == 0)
c1:
	jl = m.G1
	if jl == 0 {
		goto c2
	}
	cH = aN
	ap = ao
	aq = aO
c3:
	jn = m.G1
	if jn == 0 {
		goto c4
	}
	cJ = cH
c5:
	jo = m.G1
	er = 0
	if base.B2i32(jo == er)|base.B2i32(aP == er) != 0 {
		goto c6
	}
c7:
	jq = m.G1
	if jq == 0 {
		goto c8
	}
	es = cJ
c9:
	jr = m.G1
	if jr == 0 {
		goto da
	}
	bI = es
db:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(aP == 1) != 0 {
		goto dc
	}
	aQ = bI
dd:
	jw = m.G1
	if jw == 0 {
		goto de
	}
df:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(aP == 2) != 0 {
		goto dg
	}
f:
	jz = m.G1
	if jz == 0 {
		goto dh
	}
	bJ = aQ
	bK = ap
	bL = aq
k:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(aP == 3) != 0 {
		goto di
	}
dj:
	jC = m.G1
	if jC == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jM = m.G1
	if jM == 1 {
		e = d
		f = bF
		g = aJ
		h = aK
		i = am
		j = aL
		k = J
		l = w
		n = K
		o = T
		p = 12
		goto a
	}
	cK = ew
	goto aV
cW:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 20
	i7 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	i9 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	D = i8
	an = jc
	aN = i9
	eo = ja
	aO = jb
	goto cX
g:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = bP
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = D
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bO
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 20
	ew = 0
	goto x
cY:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	aP = jj
	goto cZ
c0:
	ao = eo
	goto c1
c2:
	if ao != 0 {
		bJ = aN
		bK = ao
		bL = aO
		goto k
	}
	if D&3 != 0 {
		bJ = aN
		bK = ao
		bL = aO
		goto k
	}
	jm = *(*int32)(unsafe.Add(a, uint32(D)))
	if jm&31 != 12 {
		bJ = aN
		bK = ao
		bL = aO
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eq = ep & -2
	cH = eq
	ap = eq
	aq = ep
	goto c3
c4:
	bH = cH
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 18080124 {
		es = bH
		goto c9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if cI != 0 {
		bH = cI
		goto dl
	}
	cJ = cI
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn4018(m, ap, 18080124)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		bM = cJ
		bN = ap
		bO = aq
		bP = 0
		goto g
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	et = D + 20
	if aq&1 != 0 {
		goto dm
	}
	js = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = js
dn:
	bI = eu
	goto db
dm:
	eu = et
	goto dn
dc:
	m.StepsLeft = b - 1
	ju = Fn7499(m, bI, an)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jv = m.G1
	if jv == ev {
		bM = bI
		bN = ap
		bO = aq
		bP = ev
		goto g
	}
	aQ = ju
	goto dd
de:
	if aQ != 0 {
		goto f
	}
	if an == 0 {
		goto f
	}
	if an&3 != 0 {
		goto f
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn4466(m, D, an)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		bM = aQ
		bN = ap
		bO = aq
		bP = 2
		goto g
	}
	goto f
dh:
	ew = base.B2i32(aQ == 0)
	goto x
di:
	m.StepsLeft = b - 1
	Fn4019(m, D, 16796388)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		bM = bJ
		bN = bK
		bO = bL
		bP = 3
		goto g
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dR = cK
	C = aJ + 1
	r = aK
	aE = am + 4
	dS = aL
	goto ay
aX:
	m.StepsLeft = b - 1
	Fn4102(m, ar)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		e = ar
		f = aS
		g = aT
		h = aU
		i = aV
		j = aW
		k = aY
		l = aZ
		n = as
		o = a0
		p = 13
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b
	return a1
}
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, fW, fX, fY, fZ, f0, x, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, t, bF, a2, d0, ad, ae, aE, a3, T, af int32
	var U, d1, V, W, X, gg, gh, gi, gj, gk, gl, gm, c, gn, d2, cV int32
	var bG, a4, gp, d3, gq, gr, A, gs, gt, d4, gu, Y, d5, gv, bH, gw int32
	var gx, gy, gz, d6, w, gA, a5, gB, gC, gD, gE, d7, C, gF, cW, gG int32
	var gH, gI, gJ, gK, bI, gL, gM, gN, gO, aF, am, d8, d9, gP, gQ, gR int32
	var gS, gT, gU, gV, a6, gW, gX, ea, E, bJ, gY, eb, gZ, ec, g0, g1 int32
	var cX, g2, J, g3, a7, g4, g5, g6, g7, ed, g8, cY, g9, a8, ha, bK int32
	var bL, hb, hc, hd, he, hf, bM, hg, ee, hh, hi, ef, cZ, hj, bN, bO int32
	var bP, bQ, hk, hl, hm, hn, ho, hp, bR, hq, hr, hs, eg, ht, aG, eh int32
	var hu, bS, hv, hw, hx, hy, ei, ag, hz, c0, hA, hB, ej, ek, y, bT int32
	var c1, ah, hC, el, hD, c2, hE, hF, hG, hH, hI, bU, hJ, hK, hL, hM int32
	var c3, bV, em, a9, hN, hO, hP, hQ, hR, hS, hT, aH, hU, en, hV, bW int32
	var eo, an, K, ep, hW, bX, hX, eq, er, es, bY, hY, et, eu, hZ, h0 int32
	var bZ, h1, h2, ev, h3, c4, h4, aI, ba, h5, h6, h7, bb, h8, ew, ex int32
	var b0, bc, ey, h9, c5, ez, eA, b1, b2, b3, ia, ib, ic, b4, id, ie int32
	var ig, eB, ih, bd, be, bf, bg, bh, ii, ij, ik, il, im, in, b5, io int32
	var ip, iq, c6, ir, c7, is, eC, it, eD, bi, c8, eE, L, c9, da, db int32
	var dc, dd, u, v, iu, eF, de, eG, eH, eI, iv, bj, ao, aJ, b6, aK int32
	var iw, eJ, ix, iy, Z, iz, iA, iB, bk, eK, eL, iC, eM, eN, aL, b7 int32
	var b8, df, iD, iE, iF, bl, iG, b9, iH, eO, ca, iI, iJ, iK, eP, eQ int32
	var eR, iL, eS, eT, D, aa, aM, F, N, O, P, iM, eU, dg, iN, eV int32
	var eW, dh, ap, ab, iO, eX, iP, cb, iQ, di, iR, iS, aN, iT, dj, iU int32
	var dk, eY, eZ, cc, bm, bn, iV, iW, iX, bo, iY, dl, iZ, i0, i1, i2 int32
	var i3, cd, i4, i5, i6, i7, aO, aq, e0, e1, i8, i9, ja, jb, jc, jd int32
	var je, bp, jf, jg, e2, G, ce, jh, e3, ji, e4, jj, jk, dm, jl, Q int32
	var jm, bq, jn, jo, jp, jq, e5, jr, dn, js, br, jt, cf, cg, ju, jv int32
	var jw, jx, jy, ch, jz, e6, jA, jB, e7, do, jC, ci, cj, ck, cl, jD int32
	var jE, jF, jG, jH, jI, cm, jJ, jK, jL, e8, jM, ar, jN, jO, jP, bs int32
	var jQ, e9, fa, bt, cn, dp, fb, fc, jR, fd, dq, dr, ds, co, dt, du int32
	var dv, dw, dx, dy, dz, jS, fe, jT, jU, jV, jW, jX, ff, jY, jZ, dA int32
	var fg, j0, j1, j2, j3, j4, j5, j6, fh, j7, j8, cp, j9, dB, dC, ka int32
	var fi, kb, kc, kd, ke, kf, kg, kh, ki, fj, kj, kk, kl, km, kn, fk int32
	var fl, as, at, au, av, aw, ai, ax, aj, ak, ko, fm, aP, cq, kp, fn int32
	var fo, kq, cr, kr, dD, ks, kt, aQ, ku, fp, kv, dE, fq, fr, fs, dF int32
	var bu, ay, kw, kx, ky, cs, kz, dG, kA, kB, kC, kD, kE, ct, kF, kG int32
	var kH, kI, aR, az, ft, fu, kJ, kK, kL, kM, kN, kO, kP, bv, kQ, kR int32
	var fv, H, cu, kS, fw, kT, fx, kU, kV, dH, kW, R, kX, bw, kY, kZ int32
	var k0, k1, fy, k2, dI, k3, bx, k4, cv, cw, k5, k6, k7, k8, k9, cx int32
	var la, fz, lb, lc, fA, dJ, ld, cy, cz, cA, cB, le, lf, lg, lh, li int32
	var lj, cC, lk, ll, lm, fB, ln, by, lo, lp, lq, dK, lr, cD, aS, aT int32
	var aU, aA, aB, aV, aC, aW, aX, aY, aZ, ls, lt, bz, fC, lu, dL, lv int32
	var lw, lx, ly, lz, cE, lA, lB, lC, lD, a0, aD, fD, fE, lE, lF, lG int32
	var lH, lI, lJ, lK, bA, lL, lM, fF, I, cF, lN, fG, lO, fH, lP, lQ int32
	var dM, lR, S, lS, bB, lT, lU, lV, lW, fI, lX, dN, lY, bC, lZ, cG int32
	var cH, l3, l4, l5, l6, l7, cI, l8, fJ, l9, ma, fK, dO, mb, cJ, cK int32
	var cL, cM, mc, md, me, mf, mg, mh, cN, mi, mj, mk, fL, ml, fM, cO int32
	var mm, mn, mo, fN, fO, a1, fP, dP, cP, dQ, ac, dR, dS, dT, dU, dV int32
	var mp, cQ, mq, fQ, fR, mr, bD, cR, ms, dW, mt, mu, al, mv, dX, fS int32
	var mw, cS, cT, fT, fU, dY, cU, dZ, mx, my, mz, fV, bE, mA, d, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, mB, mC, mD int32
	var mE, mF, mG, z, mH, mI, mJ int32
	B = 0
	fW = m.G1
	if fW == 2 {
		goto y
	}
	t = l0
	bF = l1
	a2 = l2
	d0 = B
	ad = B
	ae = B
	aE = B
	a3 = B
	T = B
	af = B
	U = B
	d1 = B
	V = B
	W = B
	X = B
z:
	gg = m.G1
	if gg == 2 {
		goto A
	}
	c = B
B:
	gn = m.G1
	if gn == 0 {
		goto C
	}
	bG = d0
	a4 = d1
D:
	gp = m.G1
	d3 = 0
	if base.B2i32(gp == d3)|base.B2i32(c == d3) != 0 {
		goto E
	}
	A = bF
F:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(c == 1) != 0 {
		goto G
	}
	Y = a2
H:
	d5 = 1
	gv = m.G1
	if gv != 0 {
		goto I
	}
	bH = base.B2i32(Y&d5 == 0)
J:
	gw = m.G1
	if bH|gw == 0 {
		w = Y >> (uint(d5) % 32)
		goto K
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 2) != 0 {
		goto L
	}
	d6 = a3
M:
	w = d6
K:
	gA = m.G1
	if gA != 0 {
		goto N
	}
	a5 = base.B2i32(A&1 == 0)
O:
	gB = m.G1
	if a5|gB != 0 {
		goto P
	}
	C = A >> 1
Q:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
	aG = Y
S:
	eh = 1
	hu = m.G1
	if hu != 0 {
		goto T
	}
	bS = base.B2i32(aG&eh == 0)
U:
	hv = m.G1
	if bS|hv == 0 {
		ag = aG >> (uint(eh) % 32)
		goto V
	}
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(c == 5) != 0 {
		goto W
	}
	ei = ae
X:
	ag = ei
V:
	hz = m.G1
	if hz == 0 {
		goto Y
	}
	y = aG
	bT = bS
	c1 = ad
	ah = af
Z:
	hC = m.G1
	if bT != 0 {
		goto aa
	}
	el = 1
ab:
	if el != 0 {
		goto ac
	}
	eC = A
ad:
	it = m.G1
	if it == 0 {
		goto ae
	}
	L = eC
	c9 = bT
	da = c1
	db = T
	dc = U
	dd = V
	u = W
	v = X
af:
	iu = m.G1
	if iu == 0 {
		goto ag
	}
	bj = c9
	ao = da
	aJ = db
	b6 = dc
	aK = dd
ah:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 7) != 0 {
		goto ai
	}
	Z = ag
aj:
	iz = m.G1
	if iz == 0 {
		goto ak
	}
	aL = bj
	b7 = ao
	b8 = ah
	df = b6
al:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(c == 8) != 0 {
		goto am
	}
	bl = aJ
an:
	iG = m.G1
	if iG != 0 {
		goto ao
	}
	b9 = base.B2i32(aL == 0)
ap:
	iH = m.G1
	if iH == 0 {
		goto aq
	}
	ca = aL
ar:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
	eP = bl
at:
	eQ = ca
	eR = eP
au:
	iL = m.G1
	if iL == 0 {
		goto av
	}
	eS = eQ
	eT = b9
aw:
	D = eS
	aa = b7
	aM = Z
	F = eR
	N = b8
	O = eT
	P = aK
ax:
	iM = m.G1
	if iM == 0 {
		goto ay
	}
	dh = t
	ap = L
	ab = C
az:
	iO = m.G1
	if iO == 0 {
		goto aA
	}
	cb = dh
aB:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
	aN = cb
aD:
	iT = m.G1
	if iT == 0 {
		goto aE
	}
	eY = ap
	eZ = w
aF:
	cc = aN
	bm = eY
	bn = eZ
aG:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 11) != 0 {
		goto aH
	}
	bo = cc
aI:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(c == 12) != 0 {
		goto aJ
	}
	ar = aM
aK:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(c == 13) != 0 {
		goto aL
	}
	bs = bn
aM:
	jQ = m.G1
	if jQ == 0 {
		goto aN
	}
	dq = bo
	dr = bm
	ds = D
	co = aa
	dt = ar
	du = ab
	dv = bs
	dw = F
	dx = N
	dy = O
	dz = P
aO:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(c == 14) != 0 {
		goto aP
	}
aQ:
	kn = m.G1
	if kn == 0 {
		goto aR
	}
	fk = dq
	fl = dr
	as = ds
	at = co
	au = dt
	av = du
	aw = dv
	ai = dw
	ax = dx
	aj = dy
	ak = dz
aS:
	ko = m.G1
	if ko == 0 {
		goto aT
	}
	aP = fk
	cq = fl
aU:
	kp = m.G1
	if kp == 0 {
		goto aV
	}
	cr = cq
aW:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 15) != 0 {
		goto aX
	}
	aQ = y
aY:
	ku = m.G1
	if ku == 0 {
		goto aZ
	}
	fr = aP
	fs = cr
a0:
	dF = fr
	bu = fs
	ay = aQ
a1:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(c == 16) != 0 {
		goto a2
	}
	cs = dF
a3:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(c == 17) != 0 {
		goto a4
	}
	by = cs
a5:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(c == 18) != 0 {
		goto a6
	}
	dK = bu
a7:
	lr = m.G1
	if lr == 0 {
		fO = by
		a1 = dK
		fP = ay
		dP = as
		cP = at
		dQ = au
		ac = av
		dR = aw
		dS = ai
		dT = ax
		dU = aj
		dV = ak
		goto a8
	}
	cD = by
	aS = dK
	aT = ay
	aU = as
	aA = at
	aB = au
	aV = av
	aC = aw
	aW = ai
	aX = ax
	aY = aj
	aZ = ak
h:
	ls = m.G1
	lt = m.G1
	if lt != 0 {
		goto a9
	}
	bz = base.B2i32(aA == 0)
ba:
	if bz != 0 {
		goto bb
	}
	fC = 1
bc:
	if fC != 0 {
		goto bd
	}
	cO = aC
be:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(c == 20) != 0 {
		goto bf
	}
	fN = aS
bg:
	fO = bz
	a1 = fN
	fP = aT
	dP = aU
	cP = aA
	dQ = aB
	ac = aV
	dR = cO
	dS = aW
	dT = aX
	dU = aY
	dV = aZ
a8:
	mp = m.G1
	if mp == 0 {
		goto bh
	}
	cQ = fO
bi:
	mq = m.G1
	if mq == 0 {
		goto bj
	}
	bD = cQ
	cR = fP
bk:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(c == 21) != 0 {
		goto bl
	}
	al = cR
bm:
	mv = m.G1
	if mv == 0 {
		goto bn
	}
	fT = bD
	fU = cP
bo:
	dY = fT
	cU = al
	dZ = fU
o:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(c == 22) != 0 {
		goto bp
	}
	fV = a1
bq:
	bE = fV
c:
	mA = m.G1
	if mA == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 60
	f0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(x)+40))
	gb = *(*int32)(unsafe.Add(a, uint32(x)+44))
	gc = *(*int32)(unsafe.Add(a, uint32(x)+48))
	gd = *(*int32)(unsafe.Add(a, uint32(x)+52))
	ge = *(*int32)(unsafe.Add(a, uint32(x)+56))
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	t = f1
	bF = gf
	a2 = f2
	d0 = f3
	ad = f4
	ae = f6
	aE = f5
	a3 = f7
	T = f9
	af = f8
	U = ga
	d1 = gb
	V = gc
	W = gd
	X = ge
	goto z
a:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = s
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = r
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 60
	m.StepsLeft = b
	return 0
A:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	c = gm
	goto B
C:
	d2 = m.G0
	cV = d2 - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = t
	bG = d2
	a4 = cV
	goto D
E:
	m.StepsLeft = b - 1
	gq = Fn6097(m, bF)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		d = t
		e = bF
		f = a2
		g = bG
		h = ad
		i = ae
		j = aE
		k = a3
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = 0
		goto a
	}
	A = gq
	goto F
G:
	m.StepsLeft = b - 1
	gt = Fn6097(m, a2)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	gu = m.G1
	if gu == d4 {
		d = t
		e = A
		f = a2
		g = bG
		h = ad
		i = ae
		j = aE
		k = a3
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = d4
		goto a
	}
	Y = gt
	goto H
I:
	bH = bG
	goto J
L:
	m.StepsLeft = b - 1
	gy = Fn5900(m, Y)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		d = t
		e = A
		f = Y
		g = bH
		h = ad
		i = ae
		j = aE
		k = a3
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = 2
		goto a
	}
	d6 = gy
	goto M
N:
	a5 = bH
	goto O
P:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 3) != 0 {
		goto bs
	}
	d7 = aE
bt:
	C = d7
	goto Q
bs:
	m.StepsLeft = b - 1
	gD = Fn5900(m, A)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		d = t
		e = A
		f = Y
		g = a5
		h = ad
		i = ae
		j = aE
		k = w
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = 3
		goto a
	}
	d7 = gD
	goto bt
R:
	cW = 0
	gG = m.G1
	if gG == 2 {
		goto bu
	}
	aF = A
	am = Y
	d8 = cW
	d9 = cW
bv:
	gP = m.G1
	if gP == 2 {
		goto bw
	}
	a6 = cW
bx:
	gW = m.G1
	if gW == 0 {
		goto by
	}
	E = d8
	bJ = d9
bz:
	gY = m.G1
	if bJ != 0 {
		goto bA
	}
	eb = 1
bB:
	if eb != 0 {
		goto bC
	}
	J = aF
bD:
	g3 = m.G1
	if g3 != 0 {
		goto bE
	}
	a7 = base.B2i32(J == 0)
bF:
	g4 = m.G1
	if g4 == 0 {
		goto bG
	}
bH:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bI
	}
	cY = J
bJ:
	g9 = m.G1
	if g9 == 0 {
		cZ = cY
		goto p
	}
	a8 = cY
i:
	ha = m.G1
	if ha == 0 {
		goto bK
	}
	bK = a8
	bL = am
bL:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(a6 == 2) != 0 {
		goto bM
	}
bN:
	hd = m.G1
	if hd == 0 {
		goto bO
	}
	bM = bK
bP:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(a6 == 3) != 0 {
		goto bQ
	}
	ef = bM
bR:
	cZ = ef
p:
	hj = m.G1
	if hj == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ht = m.G1
	if ht == 1 {
		d = t
		e = A
		f = Y
		g = a5
		h = ad
		i = ae
		j = C
		k = w
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = 4
		goto a
	}
	aG = eg
	goto S
bu:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 16
	gK = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bI)))
	gM = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aF = gL
	am = gO
	d8 = gM
	d9 = gN
	goto bv
d:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bQ
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bP
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	eg = 0
	goto q
bw:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	a6 = gV
	goto bx
by:
	gX = m.G0
	ea = gX - 16
	m.G0 = ea
	E = ea
	bJ = base.B2i32(aF&1 == 0)
	goto bz
bA:
	eb = gY
	goto bB
bC:
	gZ = m.G1
	ec = 0
	if base.B2i32(gZ == ec)|base.B2i32(a6 == ec) != 0 {
		goto bT
	}
	cX = aF
bU:
	g2 = m.G1
	if g2 == 0 {
		cZ = cX
		goto p
	}
	J = cX
	goto bD
bT:
	m.StepsLeft = b - 1
	g0 = Fn5917(m, aF, am)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bN = aF
		bO = am
		bP = bJ
		bQ = 0
		goto d
	}
	cX = g0
	goto bU
bE:
	a7 = bJ
	goto bF
bG:
	if a7 != 0 {
		a8 = J
		goto i
	}
	if J&2 != 0 {
		a8 = J
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if g5&31 != 10 {
		a8 = J
		goto i
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	g7 = Fn3308(m, J, am)
	a = m.M
	b = m.StepsLeft
	ed = 1
	g8 = m.G1
	if g8 == ed {
		bN = J
		bO = am
		bP = a7
		bQ = ed
		goto d
	}
	cY = g7
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	bK = E + 12
	bL = E + 8
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5882(m, bK, bL)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bN = bK
		bO = bL
		bP = a7
		bQ = 2
		goto d
	}
	goto bN
bO:
	he = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bM = hf
	goto bP
bQ:
	ee = 1
	m.StepsLeft = b - 1
	hh = Fn8624(m, bM, 43, ee, E)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == ee {
		bN = bM
		bO = bL
		bP = a7
		bQ = 3
		goto d
	}
	ef = hh
	goto bR
bS:
	m.G0 = E + 16
	eg = cZ
	goto q
T:
	bS = a5
	goto U
W:
	m.StepsLeft = b - 1
	hx = Fn5900(m, aG)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		d = t
		e = A
		f = aG
		g = bS
		h = ad
		i = ae
		j = C
		k = w
		l = T
		n = af
		o = U
		p = V
		q = W
		r = X
		s = 5
		goto a
	}
	ei = hx
	goto X
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if c0&16384 != 0 {
		goto bV
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	hB = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ej = hA
	ek = hB
bW:
	y = ek
	bT = base.B2i32(0 <= w)
	c1 = c0
	ah = ej
	goto Z
bV:
	ej = int32(uint32(c0)>>15) & 511
	ek = t + 12
	goto bW
aa:
	el = hC
	goto ab
ac:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 6) != 0 {
		goto bX
	}
	c7 = A
bY:
	is = m.G1
	if is == 0 {
		bE = c7
		goto c
	}
	eC = c7
	goto ad
bX:
	c2 = 0
	hE = m.G1
	if hE == 2 {
		goto bZ
	}
	c3 = t
	bV = A
	em = c2
	a9 = c2
b0:
	hN = m.G1
	if hN == 2 {
		goto b1
	}
	aH = c2
b2:
	hU = m.G1
	en = 1
	hV = m.G1
	if hV != 0 {
		goto b3
	}
	bW = bV & en
b4:
	if bW != 0 {
		goto b5
	}
	eo = en
b6:
	if eo != 0 {
		goto b7
	}
	b0 = c3
	bc = bV
	ey = bW
b8:
	h9 = m.G1
	if h9 == 0 {
		goto b9
	}
	b1 = bc
	b2 = ey
	b3 = a9
ca:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(aH == 3) != 0 {
		goto cb
	}
	b4 = b0
cc:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(aH == 4) != 0 {
		goto cd
	}
	eB = b4
ce:
	ih = m.G1
	if ih == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ir = m.G1
	if ir == 1 {
		d = t
		e = A
		f = y
		g = bT
		h = c1
		i = ag
		j = C
		k = w
		l = T
		n = ah
		o = U
		p = V
		q = W
		r = X
		s = 6
		goto a
	}
	c7 = c6
	goto bY
bZ:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 16
	hI = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	hK = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	c3 = hJ
	bV = hM
	em = hK
	a9 = hL
	goto b0
b:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = bh
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = bd
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = bg
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	c6 = 0
	goto j
b1:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	aH = hT
	goto b2
b3:
	bW = em
	goto b4
b5:
	eo = hU
	goto b6
b7:
	an = c3
	K = bV
	ep = bW
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW != 0 {
		goto ch
	}
	bX = base.B2i32(K == 0)
ci:
	hX = m.G1
	if hX == 0 {
		goto cj
	}
	bY = bX
ck:
	hY = m.G1
	et = 0
	if base.B2i32(hY == et)|base.B2i32(aH == et) != 0 {
		goto cl
	}
	bZ = an
cm:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(aH == 1) != 0 {
		goto cn
	}
	c4 = bZ
co:
	h4 = m.G1
	if h4 == 0 {
		goto cp
	}
	aI = c4
	ba = bY
k:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(aH == 2) != 0 {
		goto cq
	}
	bb = K
cr:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
	ex = ba
ct:
	b0 = aI
	bc = bb
	ey = ex
	goto b8
ch:
	bX = ep
	goto ci
cj:
	if bX != 0 {
		aI = an
		ba = bX
		goto k
	}
	eq = K & 2
	if eq != 0 {
		aI = an
		ba = eq
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(K)))
	es = base.B2i32(er&31 != 10)
	if er&31 != 10 {
		aI = an
		ba = es
		goto k
	}
	bY = es
	goto ck
cl:
	eu = 0
	m.StepsLeft = b - 1
	hZ = Fn3334(m, an, eu, K)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		bd = an
		be = K
		bf = bY
		bg = a9
		bh = eu
		goto b
	}
	bZ = hZ
	goto cm
cn:
	m.StepsLeft = b - 1
	h2 = Fn3266(m, bZ)
	a = m.M
	b = m.StepsLeft
	ev = 1
	h3 = m.G1
	if h3 == ev {
		bd = bZ
		be = K
		bf = bY
		bg = a9
		bh = ev
		goto b
	}
	c4 = h2
	goto co
cp:
	c6 = c4
	goto j
cq:
	m.StepsLeft = b - 1
	h6 = Fn6097(m, K)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		bd = aI
		be = K
		bf = ba
		bg = a9
		bh = 2
		goto b
	}
	bb = h6
	goto cr
cs:
	ew = base.B2i32(bb&1 == 0)
	if bb&1 == 0 {
		an = aI
		K = bb
		ep = ew
		goto cg
	}
	ex = ew
	goto ct
b9:
	c5 = 31
	ez = bc >> (uint(c5) % 32)
	eA = bc>>1 ^ ez - ez
	b1 = eA & c5
	b2 = int32(uint32(bc) >> (uint(c5) % 32))
	b3 = int32(uint32(eA) >> 5)
	goto ca
cb:
	m.StepsLeft = b - 1
	ib = Fn3327(m, b0, b2, b3, b1)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		bd = b0
		be = b1
		bf = b2
		bg = b3
		bh = 3
		goto b
	}
	b4 = ib
	goto cc
cd:
	m.StepsLeft = b - 1
	ie = Fn3266(m, b4)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bd = b4
		be = b1
		bf = b2
		bg = b3
		bh = 4
		goto b
	}
	eB = ie
	goto ce
cf:
	c6 = eB
	goto j
ae:
	eD = 1
	if w == 0 {
		bE = eD
		goto c
	}
	if ag <= 0 {
		bE = eD
		goto c
	}
	bi = 0
	if bi < C {
		goto cu
	}
	c8 = bi
cv:
	eE = int32(uint32(c8) >> 5)
	L = eE
	c9 = 0
	da = bi
	db = 1
	dc = bi
	dd = bi
	u = c8
	v = base.B2i32(uint32(ah) <= uint32(eE))
	goto af
cu:
	c8 = C
	goto cv
ag:
	if v != 0 {
		D = c9
		aa = da
		aM = ag
		F = db
		N = ah
		O = dc
		P = dd
		goto ax
	}
	eF = 5
	if uint32(int32(uint32(ag-1)>>(uint(eF)%32))) < uint32(ah) {
		goto cw
	}
	de = ah << (uint(eF) % 32)
cx:
	eG = 1
	eH = base.I32_div_s(de-eG, int32(32))
	eI = eH + eG
	iv = *(*int32)(unsafe.Add(a, _consts[33]))
	bj = iv
	ao = eI - L
	aJ = eI
	b6 = eH
	aK = de
	goto ah
cw:
	de = ag
	goto cx
ai:
	eJ = 1
	m.StepsLeft = b - 1
	ix = Fn3251(m, bj, ao, eJ)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == eJ {
		d = t
		e = L
		f = y
		g = bj
		h = ao
		i = ag
		j = C
		k = w
		l = aJ
		n = ah
		o = b6
		p = aK
		q = u
		r = v
		s = 7
		goto a
	}
	Z = ix
	goto aj
ak:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if iA&64 != 0 {
		goto cy
	}
	iB = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	bk = iB
cz:
	if 1073741824 <= uint32(ao) {
		dq = t
		dr = L
		ds = bj
		co = ao
		dt = Z
		du = C
		dv = w
		dw = aJ
		dx = bk
		dy = b6
		dz = aK
		goto aO
	}
	eK = u & 31
	if L == aJ {
		goto r
	}
	eL = ao << 2
	if eL == 0 {
		goto r
	}
	base.MemoryCopy(m, bk, L<<2+y, eL)
r:
	iC = *(*int32)(unsafe.Add(a, uint32(bk)))
	eM = -1
	eN = iC & int32(int64(eM<<(uint(eK)%32))^int64(eM))
	aL = eK
	b7 = base.B2i32(eN == 0)
	b8 = bk
	df = eN
	goto al
cy:
	bk = Z + 12
	goto cz
am:
	m.StepsLeft = b - 1
	iE = Fn3266(m, Z)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		d = t
		e = L
		f = y
		g = aL
		h = b7
		i = Z
		j = C
		k = w
		l = aJ
		n = b8
		o = df
		p = aK
		q = u
		r = v
		s = 8
		goto a
	}
	bl = iE
	goto an
ao:
	b9 = df
	goto ap
aq:
	if b9 != 0 {
		eQ = aL
		eR = bl
		goto au
	}
	eO = 1
	ca = aL<<(uint(eO)%32) | eO
	goto ar
as:
	m.StepsLeft = b - 1
	iJ = Fn5962(m, bl, ca)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		d = t
		e = L
		f = y
		g = ca
		h = b7
		i = Z
		j = C
		k = w
		l = bl
		n = b8
		o = b9
		p = aK
		q = u
		r = v
		s = 9
		goto a
	}
	eP = iJ
	goto at
av:
	eS = L
	eT = u
	goto aw
ay:
	eU = C >> 31
	dg = eU & (0 - C)
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	eV = iN & 32
	if eV != 0 {
		fk = eV
		fl = eU
		as = D
		at = aa
		au = aM
		av = dg
		aw = w
		ai = F
		ax = N
		aj = O
		ak = P
		goto aS
	}
	eW = w - dg
	dh = base.B2i32(1073741823 < uint32(eW))
	ap = eW
	ab = dg
	goto az
aA:
	if dh != 0 {
		iP = *(*int32)(unsafe.Add(a, _consts[33]))
		cb = iP
		goto aB
	}
	eX = 1
	cc = ap<<(uint(eX)%32) | eX
	bm = ap
	bn = w
	goto aG
aC:
	di = 1
	m.StepsLeft = b - 1
	iR = Fn3251(m, cb, di, di)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == di {
		d = cb
		e = ap
		f = y
		g = D
		h = aa
		i = aM
		j = ab
		k = w
		l = F
		n = N
		o = O
		p = P
		q = u
		r = v
		s = 10
		goto a
	}
	aN = iR
	goto aD
aE:
	dj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if dj&16384 != 0 {
		goto cA
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = ap
	dk = 1
cB:
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = dk
	eY = dk
	eZ = dj
	goto aF
cA:
	*(*int32)(unsafe.Add(a, uint32(aN))) = dj&-16744449 | 32768
	dk = ap
	goto cB
aH:
	m.StepsLeft = b - 1
	iW = Fn5961(m, 3, cc)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		d = cc
		e = bm
		f = y
		g = D
		h = aa
		i = aM
		j = ab
		k = bn
		l = F
		n = N
		o = O
		p = P
		q = u
		r = v
		s = 11
		goto a
	}
	bo = iW
	goto aI
aJ:
	dl = 0
	iZ = m.G1
	if iZ == 2 {
		goto cC
	}
	aO = bo
	aq = 3
	e0 = dl
	e1 = dl
cD:
	i8 = m.G1
	if i8 == 2 {
		goto cE
	}
	bp = dl
cF:
	jf = m.G1
	if jf == 0 {
		goto cG
	}
	G = e0
	ce = e1
cH:
	jh = m.G1
	if ce != 0 {
		goto cI
	}
	e3 = 1
cJ:
	if e3 != 0 {
		goto cK
	}
	Q = aO
cL:
	jm = m.G1
	if jm != 0 {
		goto cM
	}
	bq = base.B2i32(Q == 0)
cN:
	jn = m.G1
	if jn == 0 {
		goto cO
	}
cP:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(bp == 1) != 0 {
		goto cQ
	}
	dn = Q
cR:
	js = m.G1
	if js == 0 {
		do = dn
		goto s
	}
	br = dn
l:
	jt = m.G1
	if jt == 0 {
		goto cS
	}
	cf = br
	cg = aq
cT:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bp == 2) != 0 {
		goto cU
	}
cV:
	jw = m.G1
	if jw == 0 {
		goto cW
	}
	ch = cf
cX:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bp == 3) != 0 {
		goto cY
	}
	e7 = ch
cZ:
	do = e7
s:
	jC = m.G1
	if jC == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jM = m.G1
	if jM == 1 {
		d = bo
		e = bm
		f = y
		g = D
		h = aa
		i = aM
		j = ab
		k = bn
		l = F
		n = N
		o = O
		p = P
		q = u
		r = v
		s = 12
		goto a
	}
	ar = e8
	goto aK
cC:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 16
	i3 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	i5 = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	aO = i4
	aq = i7
	e0 = i5
	e1 = i6
	goto cD
e:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = cl
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ci
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ck
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 16
	e8 = 0
	goto t
cE:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	bp = je
	goto cF
cG:
	jg = m.G0
	e2 = jg - 16
	m.G0 = e2
	G = e2
	ce = base.B2i32(aO&1 == 0)
	goto cH
cI:
	e3 = jh
	goto cJ
cK:
	ji = m.G1
	e4 = 0
	if base.B2i32(ji == e4)|base.B2i32(bp == e4) != 0 {
		goto c1
	}
	dm = aO
c2:
	jl = m.G1
	if jl == 0 {
		do = dm
		goto s
	}
	Q = dm
	goto cL
c1:
	m.StepsLeft = b - 1
	jj = Fn5918(m, aO, aq)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		ci = aO
		cj = aq
		ck = ce
		cl = 0
		goto e
	}
	dm = jj
	goto c2
cM:
	bq = ce
	goto cN
cO:
	if bq != 0 {
		br = Q
		goto l
	}
	if Q&2 != 0 {
		br = Q
		goto l
	}
	jo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jo&31 != 10 {
		br = Q
		goto l
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	jq = Fn3313(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	jr = m.G1
	if jr == e5 {
		ci = Q
		cj = aq
		ck = bq
		cl = e5
		goto e
	}
	dn = jq
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aq
	cf = G + 12
	cg = G + 8
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn5882(m, cf, cg)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		ci = cf
		cj = cg
		ck = bq
		cl = 2
		goto e
	}
	goto cV
cW:
	jx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ch = jy
	goto cX
cY:
	e6 = 1
	m.StepsLeft = b - 1
	jA = Fn8624(m, ch, 45, e6, G)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == e6 {
		ci = ch
		cj = cg
		ck = bq
		cl = 3
		goto e
	}
	e7 = jA
	goto cZ
c0:
	m.G0 = G + 16
	e8 = do
	goto t
aL:
	m.StepsLeft = b - 1
	jO = Fn5960(m, F, ar)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		d = bo
		e = bm
		f = y
		g = D
		h = aa
		i = ar
		j = ab
		k = bn
		l = F
		n = N
		o = O
		p = P
		q = u
		r = v
		s = 13
		goto a
	}
	bs = jO
	goto aM
aN:
	e9 = base.B2i32(D == 0)
	fa = e9 | (aa ^ 1)
	if fa != 0 {
		cD = fa
		aS = e9
		aT = y
		aU = D
		aA = aa
		aB = ar
		aV = ab
		aC = bs
		aW = F
		aX = N
		aY = O
		aZ = P
		goto h
	}
	bt = 1
	cn = y
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(cn)))
	fb = base.B2i32(dp == 0)
	if dp != 0 {
		cD = bt
		aS = dp
		aT = cn
		aU = D
		aA = fb
		aB = ar
		aV = ab
		aC = bs
		aW = F
		aX = N
		aY = O
		aZ = P
		goto h
	}
	fc = cn + 4
	jR = base.B2i32(uint32(bt) < uint32(D))
	fd = bt + 1
	if uint32(bt) < uint32(D) {
		bt = fd
		cn = fc
		goto c3
	}
	cD = fd
	aS = jR
	aT = fc
	aU = D
	aA = fb
	aB = ar
	aV = ab
	aC = bs
	aW = F
	aX = N
	aY = O
	aZ = P
	goto h
aP:
	fe = 0
	jT = m.G1
	if jT == 2 {
		goto c4
	}
	dA = 4
	fg = fe
c5:
	j0 = m.G1
	if j0 == 2 {
		goto c6
	}
	fh = fe
c7:
	j7 = m.G1
	if j7 == 0 {
		goto c8
	}
	dB = dA
	dC = fg
c9:
	ka = m.G1
	fi = 0
	if base.B2i32(ka == fi)|base.B2i32(fh == fi) != 0 {
		goto da
	}
db:
	kc = m.G1
	if kc == 0 {
		goto dc
	}
dd:
	km = m.G1
	if km == 1 {
		d = dq
		e = dr
		f = y
		g = ds
		h = co
		i = dt
		j = du
		k = dv
		l = dw
		n = dx
		o = dy
		p = dz
		q = u
		r = v
		s = 14
		goto a
	}
	goto aQ
c4:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 8
	jX = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(ff)))
	jZ = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	dA = jY
	fg = jZ
	goto c5
de:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = dB
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = dC
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 8
	goto dd
c6:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	fh = j6
	goto c7
c8:
	j8 = m.G0
	cp = j8 - 16
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp))) = dA
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = co
	j9 = *(*int32)(unsafe.Add(a, _consts[30]))
	dB = j9
	dC = cp
	goto c9
da:
	m.StepsLeft = b - 1
	Fn3992(m, dB, 16958657, dC)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fm = ak - aj
	aP = fm
	cq = base.B2i32(1073741823 < uint32(fm))
	goto aU
aV:
	if cq != 0 {
		kq = *(*int32)(unsafe.Add(a, _consts[33]))
		cr = kq
		goto aW
	}
	fn = 1
	fo = aP << (uint(fn) % 32)
	dF = fo
	bu = cq
	ay = fo | fn
	goto a1
aX:
	dD = 1
	m.StepsLeft = b - 1
	ks = Fn3251(m, cr, dD, dD)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == dD {
		d = aP
		e = cr
		f = y
		g = as
		h = at
		i = au
		j = av
		k = aw
		l = ai
		n = ax
		o = aj
		p = ak
		q = u
		r = v
		s = 15
		goto a
	}
	aQ = ks
	goto aY
aZ:
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fp&16384 != 0 {
		goto df
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = aP
	dE = 1
dg:
	fq = aQ + 12
	*(*int32)(unsafe.Add(a, uint32(fq))) = dE
	fr = dE
	fs = fq
	goto a0
df:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fp&-16744449 | 32768
	dE = aP
	goto dg
a2:
	m.StepsLeft = b - 1
	kx = Fn5961(m, 3, ay)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		d = dF
		e = bu
		f = ay
		g = as
		h = at
		i = au
		j = av
		k = aw
		l = ai
		n = ax
		o = aj
		p = ak
		q = u
		r = v
		s = 16
		goto a
	}
	cs = kx
	goto a3
a4:
	dG = 0
	kA = m.G1
	if kA == 2 {
		goto dh
	}
	aR = cs
	az = 3
	ft = dG
	fu = dG
di:
	kJ = m.G1
	if kJ == 2 {
		goto dj
	}
	bv = dG
dk:
	kQ = m.G1
	if kQ == 0 {
		goto dl
	}
	H = ft
	cu = fu
dm:
	kS = m.G1
	if cu != 0 {
		goto dn
	}
	fw = 1
do:
	if fw != 0 {
		goto dp
	}
	R = aR
dq:
	kX = m.G1
	if kX != 0 {
		goto dr
	}
	bw = base.B2i32(R == 0)
ds:
	kY = m.G1
	if kY == 0 {
		goto dt
	}
du:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bv == 1) != 0 {
		goto dv
	}
	dI = R
dw:
	k3 = m.G1
	if k3 == 0 {
		dJ = dI
		goto u
	}
	bx = dI
m:
	k4 = m.G1
	if k4 == 0 {
		goto dx
	}
	cv = bx
	cw = az
dy:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(bv == 2) != 0 {
		goto dz
	}
dA:
	k7 = m.G1
	if k7 == 0 {
		goto dB
	}
	cx = cv
dC:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(bv == 3) != 0 {
		goto dD
	}
	fA = cx
dE:
	dJ = fA
u:
	ld = m.G1
	if ld == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ln = m.G1
	if ln == 1 {
		d = cs
		e = bu
		f = ay
		g = as
		h = at
		i = au
		j = av
		k = aw
		l = ai
		n = ax
		o = aj
		p = ak
		q = u
		r = v
		s = 17
		goto a
	}
	by = fB
	goto a5
dh:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 16
	kE = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(ct)))
	kG = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aR = kF
	az = kI
	ft = kG
	fu = kH
	goto di
f:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = cB
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cy
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = cA
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	fB = 0
	goto v
dj:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bv = kP
	goto dk
dl:
	kR = m.G0
	fv = kR - 16
	m.G0 = fv
	H = fv
	cu = base.B2i32(aR&1 == 0)
	goto dm
dn:
	fw = kS
	goto do
dp:
	kT = m.G1
	fx = 0
	if base.B2i32(kT == fx)|base.B2i32(bv == fx) != 0 {
		goto dG
	}
	dH = aR
dH:
	kW = m.G1
	if kW == 0 {
		dJ = dH
		goto u
	}
	R = dH
	goto dq
dG:
	m.StepsLeft = b - 1
	kU = Fn5918(m, aR, az)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		cy = aR
		cz = az
		cA = cu
		cB = 0
		goto f
	}
	dH = kU
	goto dH
dr:
	bw = cu
	goto ds
dt:
	if bw != 0 {
		bx = R
		goto m
	}
	if R&2 != 0 {
		bx = R
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if kZ&31 != 10 {
		bx = R
		goto m
	}
	goto du
dv:
	m.StepsLeft = b - 1
	k1 = Fn3313(m, R, az)
	a = m.M
	b = m.StepsLeft
	fy = 1
	k2 = m.G1
	if k2 == fy {
		cy = R
		cz = az
		cA = bw
		cB = fy
		goto f
	}
	dI = k1
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = az
	cv = H + 12
	cw = H + 8
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5882(m, cv, cw)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		cy = cv
		cz = cw
		cA = bw
		cB = 2
		goto f
	}
	goto dA
dB:
	k8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cx = k9
	goto dC
dD:
	fz = 1
	m.StepsLeft = b - 1
	lb = Fn8624(m, cx, 45, fz, H)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == fz {
		cy = cx
		cz = cw
		cA = bw
		cB = 3
		goto f
	}
	fA = lb
	goto dE
dF:
	m.G0 = H + 16
	fB = dJ
	goto v
a6:
	m.StepsLeft = b - 1
	lp = Fn5959(m, ai, by)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		d = by
		e = bu
		f = ay
		g = as
		h = at
		i = au
		j = av
		k = aw
		l = ai
		n = ax
		o = aj
		p = ak
		q = u
		r = v
		s = 18
		goto a
	}
	dK = lp
	goto a7
a9:
	bz = cD
	goto ba
bb:
	fC = ls
	goto bc
bd:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(c == 19) != 0 {
		goto dI
	}
	fM = aC
dJ:
	cO = fM
	goto be
dI:
	dL = 0
	lv = m.G1
	if lv == 2 {
		goto dK
	}
	a0 = aC
	aD = 3
	fD = dL
	fE = dL
dL:
	lE = m.G1
	if lE == 2 {
		goto dM
	}
	bA = dL
dN:
	lL = m.G1
	if lL == 0 {
		goto dO
	}
	I = fD
	cF = fE
dP:
	lN = m.G1
	if cF != 0 {
		goto dQ
	}
	fG = 1
dR:
	if fG != 0 {
		goto dS
	}
	S = a0
dT:
	lS = m.G1
	if lS != 0 {
		goto dU
	}
	bB = base.B2i32(S == 0)
dV:
	lT = m.G1
	if lT == 0 {
		goto dW
	}
dX:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bA == 1) != 0 {
		goto dY
	}
	dN = S
dZ:
	lY = m.G1
	if lY == 0 {
		dO = dN
		goto w
	}
	bC = dN
n:
	lZ = m.G1
	if lZ == 0 {
		goto d0
	}
	cG = bC
	cH = aD
d1:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(bA == 2) != 0 {
		goto d2
	}
d3:
	l5 = m.G1
	if l5 == 0 {
		goto d4
	}
	cI = cG
d5:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(bA == 3) != 0 {
		goto d6
	}
	fK = cI
d7:
	dO = fK
w:
	mb = m.G1
	if mb == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ml = m.G1
	if ml == 1 {
		d = bz
		e = aS
		f = aT
		g = aU
		h = aA
		i = aB
		j = aV
		k = aC
		l = aW
		n = aX
		o = aY
		p = aZ
		q = u
		r = v
		s = 19
		goto a
	}
	fM = fL
	goto dJ
dK:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(cE)))
	lB = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	a0 = lA
	aD = lD
	fD = lB
	fE = lC
	goto dL
g:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = cM
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cL
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 16
	fL = 0
	goto x
dM:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	bA = lK
	goto dN
dO:
	lM = m.G0
	fF = lM - 16
	m.G0 = fF
	I = fF
	cF = base.B2i32(a0&1 == 0)
	goto dP
dQ:
	fG = lN
	goto dR
dS:
	lO = m.G1
	fH = 0
	if base.B2i32(lO == fH)|base.B2i32(bA == fH) != 0 {
		goto d9
	}
	dM = a0
ea:
	lR = m.G1
	if lR == 0 {
		dO = dM
		goto w
	}
	S = dM
	goto dT
d9:
	m.StepsLeft = b - 1
	lP = Fn5917(m, a0, aD)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		cJ = a0
		cK = aD
		cL = cF
		cM = 0
		goto g
	}
	dM = lP
	goto ea
dU:
	bB = cF
	goto dV
dW:
	if bB != 0 {
		bC = S
		goto n
	}
	if S&2 != 0 {
		bC = S
		goto n
	}
	lU = *(*int32)(unsafe.Add(a, uint32(S)))
	if lU&31 != 10 {
		bC = S
		goto n
	}
	goto dX
dY:
	m.StepsLeft = b - 1
	lW = Fn3308(m, S, aD)
	a = m.M
	b = m.StepsLeft
	fI = 1
	lX = m.G1
	if lX == fI {
		cJ = S
		cK = aD
		cL = bB
		cM = fI
		goto g
	}
	dN = lW
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aD
	cG = I + 12
	cH = I + 8
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn5882(m, cG, cH)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		cJ = cG
		cK = cH
		cL = bB
		cM = 2
		goto g
	}
	goto d3
d4:
	l6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cI = l7
	goto d5
d6:
	fJ = 1
	m.StepsLeft = b - 1
	l9 = Fn8624(m, cI, 43, fJ, I)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == fJ {
		cJ = cI
		cK = cH
		cL = bB
		cM = 3
		goto g
	}
	fK = l9
	goto d7
d8:
	m.G0 = I + 16
	fL = dO
	goto x
bf:
	m.StepsLeft = b - 1
	mn = Fn5959(m, cO, aB)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = bz
		e = aS
		f = aT
		g = aU
		h = aA
		i = aB
		j = aV
		k = cO
		l = aW
		n = aX
		o = aY
		p = aZ
		q = u
		r = v
		s = 20
		goto a
	}
	fN = mn
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a4 + 12
	if ac == 0 {
		bE = a1
		goto c
	}
	cQ = base.B2i32(ac+1073741824 < 0)
	goto bi
bj:
	if cQ != 0 {
		fR = ac >> 31
		mr = *(*int32)(unsafe.Add(a, _consts[33]))
		bD = ac ^ fR - fR
		cR = mr
		goto bk
	}
	fQ = 1
	dY = cQ
	cU = ac<<(uint(fQ)%32) | fQ
	dZ = cP
	goto o
bl:
	dW = 1
	m.StepsLeft = b - 1
	mt = Fn3251(m, cR, dW, dW)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == dW {
		d = bD
		e = a1
		f = cR
		g = dP
		h = cP
		i = dQ
		j = ac
		k = dR
		l = dS
		n = dT
		o = dU
		p = dV
		q = u
		r = v
		s = 21
		goto a
	}
	al = mt
	goto bm
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if dX&16384 != 0 {
		goto eb
	}
	mw = *(*int32)(unsafe.Add(a, uint32(al+16)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = bD
	cS = 1
	cT = dX
ec:
	*(*int32)(unsafe.Add(a, uint32(al+12))) = cS
	if 0 <= ac {
		dY = cS
		cU = al
		dZ = cT
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cT & -8193
	fT = cS
	fU = cT
	goto bo
eb:
	fS = dX&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	cS = bD
	cT = fS
	goto ec
bp:
	m.StepsLeft = b - 1
	my = Fn5961(m, a1, cU)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		d = dY
		e = a1
		f = cU
		g = dP
		h = dZ
		i = dQ
		j = ac
		k = dR
		l = dS
		n = dT
		o = dU
		p = dV
		q = u
		r = v
		s = 22
		goto a
	}
	fV = my
	goto bq
br:
	m.G0 = a4 + 16
	m.StepsLeft = b
	return bE
}
func Fn4745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eH, eI, eJ, eK, eL, C, eM, eN, eO, eP, eQ, eR, eS, eT, c int32
	var h, cw, cx, cy, cz, br, aq, eU, eV, eW, eX, eY, eZ, e0, u, e1 int32
	var e2, cA, e3, bs, e4, e5, e6, e7, bt, cB, e8, bu, cC, e9, fa, cD int32
	var cE, cF, cG, bv, fb, cH, fc, fd, bw, fe, cI, W, aO, X, ar, ff int32
	var bx, cJ, cK, aP, as, cL, by, cM, cN, aQ, bz, bA, at, aR, bB, bC int32
	var fg, fh, au, cO, fi, fj, bD, bE, bF, bG, cP, fk, cQ, fl, fm, cR int32
	var cS, cT, fn, aS, bH, fo, bI, fp, cU, aT, aU, D, fq, cV, fr, fs int32
	var cW, ft, fu, cX, cY, cZ, c0, I, y, c1, bJ, Y, bK, fv, fw, aV int32
	var fx, fy, c2, fz, aW, aX, E, fA, c3, fB, fC, c4, av, aY, fD, bL int32
	var bM, fE, fF, bN, fG, Z, fH, bO, aZ, bP, fI, fJ, aw, ax, ay, fK int32
	var c5, c6, c7, bQ, c8, c9, da, fL, a0, az, aA, aB, aa, aC, aD, fM int32
	var a1, fN, fO, fP, fQ, fR, fS, f, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, db, dc, dd, de, df int32
	var v, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, bR, bS, gc, gd int32
	var ge, gf, gg, gh, gi, a2, gj, dr, ds, dt, du, bT, dv, dw, aE, bU int32
	var gk, dx, gl, dy, ab, ac, dz, ad, dA, aF, bV, F, dB, aG, a3, aH int32
	var aI, aJ, gm, dC, dD, bW, aK, ae, gn, gp, gq, gr, a4, a5, J, gs int32
	var dE, gt, gu, aL, gv, dF, bX, bY, gw, dG, gx, dH, w, z, p, q int32
	var A, x, r, s, t, gy, gz, gA, a6, e, gB, bZ, b0, dI, dJ, gC int32
	var dK, dL, dM, dN, i, l, j, k, dO, n, o, dP, gD, gE, b1, a7 int32
	var gF, dQ, a8, dR, gG, gH, gI, gJ, a9, ba, gK, gL, dS, gM, aM, gN int32
	var dT, gO, dU, gP, dV, dW, dX, dY, dZ, aN, d0, gQ, d1, bb, d2, bc int32
	var d3, d4, d5, b2, b3, gR, bd, G, af, K, gS, gT, d6, b4, be, bf int32
	var bg, bh, bi, bj, gU, gV, gW, ag, gX, gY, gZ, d7, ah, ai, aj, ak int32
	var al, am, an, ao, g0, g1, d8, d9, ea, eb, bk, ec, ed, ee, ef, eg int32
	var eh, g2, b5, g3, ei, g4, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, g5, g6, g7, g8, g9, ha, g, hb, hc, hd, ej, he, ch, ek, el int32
	var em, en, eo, ep, eq, er, hf, bl, ci, es, cj, ck, cl, cm, cn, co int32
	var hg, et, bm, bn, hh, cp, hi, hj, hk, hl, hm, bo, hn, ho, hp, hq int32
	var B, L, eu, ev, hr, hs, ht, hu, hv, hw, hx, ew, hy, cq, hz, cr int32
	var cs, ap, hA, ex, hB, hC, ct, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var bp, hM, hN, hO, hP, bq, ey, ez, eA, eB, eC, eD, eE, eF, hQ, hR int32
	var cu, hS, N, O, P, Q, R, S, T, U, V, hT, hU, hV, hW, hX int32
	var hY, H, hZ, h0, h1, eG int32
	var h2, h3, h4, cv, h5, h6 int64
	d = 0
	eH = m.G1
	if eH == 2 {
		goto p
	}
	c = l0
	h = l1
	cw = d
	cx = d
	cy = d
	cz = d
	br = d
	aq = d
q:
	eU = m.G1
	if eU == 2 {
		goto r
	}
	u = d
s:
	e1 = m.G1
	if e1 == 0 {
		goto t
	}
	W = cw
	aO = cx
	X = cy
	ar = cz
u:
	ff = m.G1
	if ff == 0 {
		goto v
	}
	aT = W
	aU = aO
	D = br
w:
	fq = m.G1
	cV = 0
	if base.B2i32(fq == cV)|base.B2i32(u == cV) != 0 {
		goto x
	}
	cW = aT
y:
	ft = m.G1
	if ft == 0 {
		goto z
	}
	cY = h
	cZ = cW
	c0 = ar
A:
	I = cY
	y = cZ
	c1 = aU
	bJ = X
	Y = c0
	bK = aq
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto C
	}
	aV = c1
D:
	fx = m.G1
	if fx == 0 {
		goto E
	}
	aW = aV
	aX = bJ
	E = bK
F:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
H:
	fC = m.G1
	if fC == 0 {
		goto I
	}
	av = aW
	aY = aX
J:
	fD = m.G1
	if fD == 0 {
		goto K
	}
	bM = aY
L:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
N:
	bN = bM
i:
	fG = m.G1
	if fG == 0 {
		goto O
	}
	aZ = av
	bP = bN
P:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(u == 3) != 0 {
		goto Q
	}
R:
	aw = aZ
	ax = bP
	ay = E
e:
	fK = m.G1
	if fK == 0 {
		goto S
	}
	c8 = I
	c9 = y
	da = Y
T:
	fL = m.G1
	if fL == 0 {
		cu = c
		goto j
	}
	a0 = c8
	az = c9
	aA = aw
	aB = ax
	aa = da
	aC = D
	aD = ay
U:
	fM = m.G1
	if fM == 0 {
		goto V
	}
	a1 = a0
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
	ch = c
	ek = a1
	el = az
	em = aA
	en = aB
	eo = aa
	ep = u
	eq = aC
	er = aD
Y:
	hf = m.G1
	if hf == 0 {
		goto Z
	}
	bl = ch
	ci = ek
	es = el
	cj = em
	ck = en
	cl = eo
	cm = ep
	cn = eq
	co = er
aa:
	hg = m.G1
	if hg == 0 {
		goto ab
	}
	bm = ci
	bn = es
ac:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cm == 5) != 0 {
		goto ad
	}
ae:
	bq = bl
	ey = bm
	ez = bn
	eA = cj
	eB = ck
	eC = cl
	eD = cm
	eE = cn
	eF = co
af:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(eD == 6) != 0 {
		goto ag
	}
ah:
	cu = bq
j:
	hS = m.G1
	if hS == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 32
	eL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	eN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = eM
	h = eT
	cw = eN
	cx = eO
	cy = eP
	cz = eQ
	br = eR
	aq = eS
	goto q
b:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = V
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = N
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = U
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 32
	m.StepsLeft = b
	return 0
r:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	u = e0
	goto s
t:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = e2 & 16777216
	if cA != 0 {
		goto aj
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 & -16777217
ak:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 != 26 {
		goto d
	}
	if bt&127002 == 53274 {
		goto d
	}
	if bt&131072 != 0 {
		goto al
	}
	cB = 1610612736
am:
	bu = cB
an:
	cC = 66584576
	if bu&cC != cC {
		goto ao
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+16))))
	cD = fa
ap:
	cE = cD - 20
	cF = 39
	if uint32(cE) < uint32(cF) {
		goto aq
	}
	cG = cF
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if bv&32768 == 0 {
		goto as
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h+28)))
	cH = fb
at:
	if uint32(int32(uint32(cG)>>3)) < uint32(cH) {
		goto au
	}
	bw = bv
av:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = 32768
	W = bw
	aO = bw & cI
	X = cA
	ar = fe & cI
	goto u
aj:
	e3 = m.G0
	bs = e3 - 16
	m.G0 = bs
	e4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if e4 == 0 {
		goto aw
	}
ax:
	m.G0 = bs + 16
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 | 16777216
	goto ak
aw:
	e5 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = e5
	goto ax
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bu = e8
	goto an
al:
	cB = 1879048193
	goto am
ao:
	cD = int32(uint32(bu)>>17)&508 + 12
	goto ap
aq:
	cG = cE
	goto ar
as:
	cH = int32(uint32(bv)>>16) & 15
	goto at
au:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fc | 32768
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = fd
	goto av
v:
	if aO != 0 {
		a0 = h
		az = W
		aA = aO
		aB = X
		aa = ar
		aC = br
		aD = aq
		goto U
	}
	bx = c + 16
	if ar == 0 {
		goto ay
	}
	if X != 0 {
		goto az
	}
	cU = 17967648
aA:
	aT = int32(uint32(W)>>16) & 15
	aU = cU
	D = bx
	goto w
ay:
	cJ = 15
	cK = int32(uint32(W)>>20) & cJ
	aP = int32(uint32(W)>>16) & cJ
	if cK != aP {
		goto aB
	}
	cT = h + 16
	fn = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = fn
	if aP == 0 {
		bH = cK
		goto k
	}
	aS = aP << 3
	if aS == 0 {
		bH = aS
		goto k
	}
	eG = 20
	base.MemoryCopy(m, c+eG, h+eG, aS)
	bH = aS
k:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = fo&-15728641 | aP<<20
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	fp = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fp&983040 | bI&-983041
	bq = c
	ey = h
	ez = bI
	eA = bH
	eB = X
	eC = cT
	eD = u
	eE = bx
	eF = aq
	goto af
aB:
	as = 0
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	by = int32(uint32(cL) >> 20)
	cM = by & 15
	if cM == as {
		goto f
	}
	cN = 16
	aQ = h + cN
	bz = c + 20
	bA = c + cN
	if cM != 1 {
		goto aC
	}
	bF = as
	bG = as
aD:
	cP = bG + aQ
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if fk == 0 {
		goto f
	}
	cQ = 3
	h4 = *(*int64)(unsafe.Add(a, uint32(h+20+bG<<(uint(cQ)%32))))
	*(*int64)(unsafe.Add(a, uint32(bz+bF<<(uint(cQ)%32)))) = h4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(bF+bA))) = uint8(fl)
f:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = 16
	cS = int32(uint32(cL)>>(uint(cR)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(c))) = fm&-16711681 | cS<<20 | cS<<(uint(cR)%32)
	m.StepsLeft = b
	return c
aC:
	at = as
	aR = 0
	bB = as
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB + aQ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fg != 0 {
		goto aF
	}
	au = at
aG:
	cO = bC + 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if fi != 0 {
		goto aH
	}
	bD = au
aI:
	bE = bB + 2
	if by&14 != bE {
		at = bD
		aR = aR + 16
		bB = bE
		goto aE
	}
	if by&1 == 0 {
		goto f
	}
	bF = bD
	bG = bE
	goto aD
aF:
	h2 = *(*int64)(unsafe.Add(a, uint32(aR+aQ+4)))
	*(*int64)(unsafe.Add(a, uint32(bz+at<<3))) = h2
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	*(*uint8)(unsafe.Add(a, uint32(at+bA))) = uint8(fh)
	au = at + 1
	goto aG
aH:
	h3 = *(*int64)(unsafe.Add(a, uint32(aR+aQ+12)))
	*(*int64)(unsafe.Add(a, uint32(bz+au<<3))) = h3
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	*(*uint8)(unsafe.Add(a, uint32(au+bA))) = uint8(fj)
	bD = au + 1
	goto aI
az:
	cU = 17967536
	goto aA
x:
	m.StepsLeft = b - 1
	fr = Fn7449(m, D, aU, aT)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		N = c
		O = h
		P = aT
		Q = aU
		R = X
		S = ar
		T = D
		U = aq
		V = 0
		goto b
	}
	cW = fr
	goto y
z:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = int32(uint32(fu)>>20) & 15
	if cX == 0 {
		cu = c
		goto j
	}
	cY = h + 16
	cZ = h + 24
	c0 = cX
	goto A
C:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aV = base.B2i32(fw == 0)
	goto D
E:
	if aV != 0 {
		aw = aV
		ax = bJ
		ay = bK
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y)))
	c2 = y - 4
	fz = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = c2
	aX = fz
	E = fy
	goto F
G:
	m.StepsLeft = b - 1
	Fn7470(m, D, aX, E)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fB = m.G1
	if fB == c3 {
		N = c
		O = I
		P = y
		Q = aW
		R = aX
		S = Y
		T = D
		U = E
		V = c3
		goto b
	}
	goto H
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	av = c4
	aY = base.B2i32(c4 == 0)
	goto J
K:
	if aY != 0 {
		bN = aY
		goto i
	}
	bL = av & 3
	if bL != 0 {
		bN = bL
		goto i
	}
	bM = bL
	goto L
M:
	m.StepsLeft = b - 1
	Fn4466(m, c, av)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		N = c
		O = I
		P = y
		Q = av
		R = bM
		S = Y
		T = D
		U = E
		V = 2
		goto b
	}
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	fH = base.B2i32(Z == 0)
	if Z == 0 {
		aw = Z
		ax = fH
		ay = E
		goto e
	}
	bO = Z & 3
	if bO != 0 {
		aw = Z
		ax = bO
		ay = E
		goto e
	}
	aZ = Z
	bP = bO
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4466(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		N = c
		O = I
		P = y
		Q = aZ
		R = bP
		S = Y
		T = D
		U = E
		V = 3
		goto b
	}
	goto R
S:
	c5 = 1
	c6 = I + c5
	c7 = y + 8
	bQ = Y - c5
	if bQ != 0 {
		I = c6
		y = c7
		c1 = aw
		bJ = ax
		Y = bQ
		bK = ay
		goto B
	}
	c8 = c6
	c9 = c7
	da = bQ
	goto T
V:
	if aa != 0 {
		bl = c
		ci = a0
		es = az
		cj = aA
		ck = aB
		cl = aa
		cm = u
		cn = aC
		co = aD
		goto aa
	}
	a1 = a0 + 16
	goto W
X:
	fO = m.G1
	if fO == 2 {
		goto aJ
	}
	db = d
	dc = d
	dd = d
	de = d
	df = d
	v = a1
	dg = d
	dh = d
	di = d
	dj = d
	dk = d
	dl = d
	dm = d
	dn = d
	do = d
	dp = d
	dq = d
	bR = c
	bS = 2619
aK:
	gc = m.G1
	if gc == 2 {
		goto aL
	}
	a2 = d
aM:
	gj = m.G1
	if gj == 0 {
		goto aN
	}
	bT = db
	dv = dc
	dw = df
	aE = dj
	bU = dn
aO:
	gk = m.G1
	if gk == 0 {
		goto aP
	}
	dy = dg
	ab = dh
	ac = di
aQ:
	dz = bT
	ad = dv
	dA = dd
	aF = de
	bV = dw
	F = dy
	dB = dk
	aG = dl
	a3 = dm
	aH = do
	aI = dp
	aJ = dq
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto aS
	}
	bW = dz
	aK = dA
	ae = dB
aT:
	gn = m.G1
	if gn == 0 {
		goto aU
	}
	a4 = bW
	a5 = aK
	J = bV
aV:
	gs = m.G1
	dE = 0
	if base.B2i32(gs == dE)|base.B2i32(a2 == dE) != 0 {
		goto aW
	}
	aL = a3
aX:
	gv = m.G1
	if gv == 0 {
		goto aY
	}
	bX = a4
	bY = a5
aZ:
	gw = m.G1
	if gw|bX == 0 {
		goto a0
	}
	dH = bX
a1:
	w = dH
	z = ad
	p = bY
	q = aF
	A = F
	x = aG
	r = aH
	s = aI
	t = aJ
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if gy == 0 {
		goto a2
	}
	a6 = z
	e = A
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	dL = w
	dM = a6
	dN = p
	i = x
	l = r
	j = s
	k = t
a5:
	dO = dL
	n = dM
	o = dN
	dP = q
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto a7
	}
	b1 = dO
	a7 = dP
a8:
	gF = m.G1
	if gF == 0 {
		goto a9
	}
	a9 = b1
	ba = a7
ba:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(a2 == 1) != 0 {
		goto bb
	}
	aM = a9
bc:
	gN = m.G1
	if gN == 0 {
		goto bd
	}
	dY = aM
	dZ = ba
be:
	aN = dY
	d0 = dZ
bf:
	gQ = m.G1
	if gQ == 0 {
		goto bg
	}
	d4 = aN
	d5 = n
	b2 = o
	b3 = d0
bh:
	gR = m.G1
	if gR == 0 {
		goto bi
	}
	bd = d4
	G = d5
	af = b2
	K = b3
l:
	gS = m.G1
	if gS == 0 {
		goto bj
	}
	d6 = bd
	b4 = G
	be = af
	bf = K
	bg = i
	bh = l
	bi = j
	bj = k
bk:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(a2 == 2) != 0 {
		goto bl
	}
	ag = b4
bm:
	gX = m.G1
	if gX == 0 {
		goto bn
	}
bo:
	gZ = m.G1
	if gZ != 0 {
		goto bp
	}
	d7 = ag - 2
bq:
	ah = d7
	ai = be
	aj = bf
	ak = e
	al = bg
	am = bh
	an = bi
	ao = bj
c:
	g0 = m.G1
	if g0 == 0 {
		goto br
	}
	d8 = J
bs:
	d9 = ah
	ea = ai
	eb = aj
	bk = d8
	ec = ak
	ed = al
	ee = aL
	ef = am
	eg = an
	eh = ao
bt:
	g2 = m.G1
	if g2 == 0 {
		goto bu
	}
g:
	ei = 0
	g4 = m.G1
	if g4 == ei {
		ej = ei
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	he = m.G1
	if he == 1 {
		N = c
		O = a1
		P = az
		Q = aA
		R = aB
		S = aa
		T = aC
		U = aD
		V = 4
		goto b
	}
	ch = c
	ek = ej
	el = az
	em = aA
	en = aB
	eo = aa
	ep = u
	eq = aC
	er = aD
	goto Y
aJ:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 76
	fS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	fU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	db = gb
	dc = fU
	dd = fV
	de = fW
	df = fX
	v = fT
	dg = fY
	dh = fZ
	di = f0
	dj = f1
	dk = f2
	dl = f3
	dm = f5
	dn = f4
	do = f6
	dp = f7
	dq = f8
	bR = ga
	bS = f9
	goto aK
h:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = cg
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cc
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cd
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = cf
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 76
	ej = 0
	goto m
aL:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	a2 = gi
	goto aM
aN:
	dr = v + 4
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = v + 16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bT = base.B2i32(uint32(du) <= uint32(ds))
	dv = ds
	dw = du
	aE = dt
	bU = dr
	goto aO
aP:
	if bT != 0 {
		goto g
	}
	dx = v + 20
	gl = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = gl
	ab = v + 3
	ac = dx
	goto aQ
aS:
	dC = F + ad*12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bW = base.B2i32(dD == -1)
	aK = dC
	ae = dD
	goto aT
aU:
	if bW != 0 {
		d9 = ad
		ea = aK
		eb = aF
		bk = bV
		ec = F
		ed = aG
		ee = a3
		ef = aH
		eg = aI
		eh = aJ
		goto bt
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	gq = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a4 = gr
	a5 = gq
	J = gp
	goto aV
aW:
	m.StepsLeft = b - 1
	gt = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, a5, ae, bR)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		b6 = a4
		b7 = ad
		b8 = a5
		b9 = aF
		ca = F
		cb = aG
		cc = a3
		cd = aH
		ce = aI
		cf = aJ
		cg = 0
		goto h
	}
	aL = gt
	goto aX
aY:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bX = base.B2i32(dF != a4)
	bY = dF
	goto aZ
a0:
	dG = *(*int32)(unsafe.Add(a, uint32(ac)))
	gx = base.B2i32(F == dG)
	if F == dG {
		ah = ad
		ai = bY
		aj = aF
		ak = F
		al = aG
		am = aH
		an = aI
		ao = aJ
		goto c
	}
	dH = gx
	goto a1
a2:
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a6 = base.B2i32(4 < uint32(gA))
	e = gz
	goto a3
a4:
	if a6 != 0 {
		d6 = w
		b4 = a6
		be = p
		bf = q
		bg = x
		bh = r
		bi = s
		bj = t
		goto bk
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(uint32(b0) <= uint32(bZ)) {
		dI = 12
		dJ = v + dI
		gC = *(*int32)(unsafe.Add(a, uint32(dJ)))
		dK = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		dL = dK
		dM = bZ
		dN = e + bZ*dI
		i = b0
		l = dJ
		j = gC
		k = dK
		goto a5
	}
	ah = -1
	ai = p
	aj = q
	ak = e
	al = b0
	am = r
	an = s
	ao = t
	goto c
a7:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = 0
	a7 = base.B2i32(ae != gE)
	goto a8
a9:
	if a7 != 0 {
		aN = b1
		d0 = a7
		goto bf
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a8 = base.B2i32(J != dQ)
	if a8 != 0 {
		gI = *(*int32)(unsafe.Add(a, uint32(v+8)))
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
		a9 = dQ
		ba = gJ
		goto ba
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	gG = base.B2i32(e != dR)
	if e != dR {
		w = gG
		z = n
		p = o
		q = a8
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	gH = base.B2i32(n == -2)
	if n == -2 {
		w = gH
		z = n
		p = o
		q = a8
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	ah = n
	ai = o
	aj = a8
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bb:
	m.StepsLeft = b - 1
	gL = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, J, a9)
	a = m.M
	b = m.StepsLeft
	dS = 1
	gM = m.G1
	if gM == dS {
		b6 = a9
		b7 = n
		b8 = o
		b9 = ba
		ca = e
		cb = i
		cc = aL
		cd = l
		ce = j
		cf = k
		cg = dS
		goto h
	}
	aM = gL
	goto bc
bd:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	gO = base.B2i32(k != dT)
	if k != dT {
		w = aM
		z = n
		p = o
		q = gO
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	gP = base.B2i32(i != dU)
	if i != dU {
		w = aM
		z = n
		p = o
		q = gP
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dV = base.B2i32(aM == 0)
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	dX = base.B2i32(j != dW)
	if j != dW {
		w = dV
		z = n
		p = o
		q = dX
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	dY = dV
	dZ = dX
	goto be
bg:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = base.B2i32(e != d1)
	if e != d1 {
		bd = aN
		G = n
		af = o
		K = bb
		goto l
	}
	if aN != 0 {
		bd = aN
		G = n
		af = o
		K = bb
		goto l
	}
	d2 = o + 12
	bc = n + 1
	d3 = base.B2i32(i != bc)
	if i != bc {
		dO = d3
		n = bc
		o = d2
		dP = bb
		goto a6
	}
	d4 = d3
	d5 = bc
	b2 = d2
	b3 = bb
	goto bh
bi:
	ah = -1
	ai = b2
	aj = b3
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bj:
	if K != 0 {
		w = bd
		z = G
		p = af
		q = K
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	gT = base.B2i32(G == -2)
	if G == -2 {
		w = gT
		z = G
		p = af
		q = K
		A = e
		x = i
		r = l
		s = j
		t = k
		goto a
	}
	ah = G
	ai = af
	aj = K
	ak = e
	al = i
	am = l
	an = j
	ao = k
	goto c
bl:
	m.StepsLeft = b - 1
	gV = Fn7464(m, v, ae, J)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		b6 = d6
		b7 = b4
		b8 = be
		b9 = bf
		ca = e
		cb = bg
		cc = aL
		cd = bh
		ce = bi
		cf = bj
		cg = 2
		goto h
	}
	ag = gV
	goto bm
bn:
	gY = base.B2i32(ag == -2)
	if ag == -2 {
		w = gY
		z = ag
		p = be
		q = bf
		A = e
		x = bg
		r = bh
		s = bi
		t = bj
		goto a
	}
	goto bo
bp:
	d7 = ag
	goto bq
br:
	if aL == 1 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	d8 = g1
	goto bs
bu:
	b5 = d9 + 1
	g3 = base.B2i32(uint32(b5) < uint32(bk))
	if uint32(b5) < uint32(bk) {
		dz = g3
		ad = b5
		dA = ea
		aF = eb
		bV = bk
		F = ec
		dB = ae
		aG = ed
		a3 = ee
		aH = ef
		aI = eg
		aJ = eh
		goto aR
	}
	goto g
Z:
	m.StepsLeft = b
	return ch
ab:
	et = 16
	bm = ci + et
	bn = bl + et
	goto ac
ad:
	cp = 0
	hi = m.G1
	if hi == 2 {
		goto bv
	}
	B = bn
	L = bm
	eu = cp
	ev = cp
bw:
	hr = m.G1
	if hr == 2 {
		goto bx
	}
	ew = cp
by:
	hy = m.G1
	if hy == 0 {
		goto bz
	}
	cs = eu
	ap = ev
bA:
	hA = m.G1
	ex = 0
	if base.B2i32(hA == ex)|base.B2i32(ew == ex) != 0 {
		goto bB
	}
	ct = cs
bC:
	hD = m.G1
	if hD == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hP = m.G1
	if hP == 1 {
		N = bl
		O = bm
		P = bn
		Q = cj
		R = ck
		S = cl
		T = cn
		U = co
		V = 5
		goto b
	}
	goto ae
bv:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(bo)))
	ho = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	B = hn
	L = ho
	eu = hq
	ev = hp
	goto bw
bE:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = B
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cs
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	goto n
bx:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ew = hx
	goto by
bz:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 5 <= uint32(cq) {
		goto bF
	}
	cr = 0
bG:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cv
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(B))) = cv
	cs = cr
	ap = int32(int64(cr) + int64(int32(12)<<(uint(cq)%32)))
	goto bA
bF:
	hz = *(*int32)(unsafe.Add(a, uint32(cq<<3)+uint32(_consts[59])))
	cr = hz << 2
	goto bG
bB:
	m.StepsLeft = b - 1
	hB = Fn4591(m, ap)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto bE
	}
	ct = hB
	goto bC
bD:
	hE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = hE
	h5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(B))) = h6
	*(*int32)(unsafe.Add(a, uint32(B+20))) = ct
	if ap == 0 {
		goto o
	}
	if ap == 0 {
		goto o
	}
	hF = *(*int32)(unsafe.Add(a, uint32(L+20)))
	base.MemoryCopy(m, ct, hF, ap)
o:
	goto n
ag:
	m.StepsLeft = b - 1
	Fn4543(m, bq)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		N = bq
		O = ey
		P = ez
		Q = eA
		R = eB
		S = eC
		T = eE
		U = eF
		V = 6
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b
	return cu
}
func Fn5057(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d3, d4, d5, d6, d7, z, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, c, e, cb, at, au, cc, cd, ce, Y, Z, cf, ej, ek, el int32
	var em, en, eo, ep, g, eq, er, cg, es, et, eu, ev, ah, d, v, L int32
	var a9, ew, av, ch, ci, cj, ba, bb, ex, ck, ey, ez, cl, cm, cn, N int32
	var eA, ai, eB, eC, eD, co, eE, eF, aw, ax, aa, ay, eG, cp, eH, eI int32
	var eJ, eK, eL, az, eM, eN, eO, eP, bc, bd, be, cq, eQ, eR, eS, eT int32
	var eU, eV, eW, cr, eX, eY, ab, bf, aA, aB, eZ, cs, ct, e0, e1, aC int32
	var e2, cu, e3, cv, e4, e5, e6, e7, e8, e9, aD, fa, fb, fc, cw, cx int32
	var fd, C, fe, aj, cy, ff, bg, fg, fh, cz, ak, bh, aE, aF, fi, aG int32
	var fj, fk, fl, bi, fm, cA, cB, cC, bj, al, O, Q, R, fn, fo, fp int32
	var aH, fq, fr, fs, aI, cD, cE, cF, cG, bk, aJ, ft, bl, fu, fv, fw int32
	var fx, fy, bm, fz, fA, fB, am, cH, cI, fC, fD, fE, fF, fG, fH, fI int32
	var cJ, fJ, cK, fK, aK, aL, fL, cL, bn, fM, fN, S, fO, bo, cM, fP int32
	var cN, cO, fQ, fR, fS, fT, fU, fV, bp, fW, fX, fY, cP, fZ, cQ, G int32
	var H, f, j, I, f0, bq, cR, cS, br, aM, x, f1, f2, f3, cT, bs int32
	var ac, f4, f5, an, f6, cU, f7, f8, f9, bt, ga, bu, gb, ad, gc, gd int32
	var ge, aN, gf, gg, gh, bv, cV, cW, bw, cX, bx, aO, gi, by, gj, gk int32
	var gl, gm, gn, bz, gp, gq, gr, ao, cY, cZ, gs, gt, gu, gv, gw, gx int32
	var gy, c0, gz, c1, gA, aP, aQ, gB, c2, bA, gC, gD, T, gE, bB, c3 int32
	var gF, c4, c5, gG, gH, gI, gJ, gK, gL, bC, gM, gN, gO, c6, gP, c7 int32
	var P, y, h, gQ, gR, bD, c8, c9, gS, gT, da, D, gU, gV, gW, aR int32
	var gX, db, dc, gY, bE, gZ, g0, g1, g2, g3, bF, g4, g5, g6, ap, dd int32
	var de, g7, g8, g9, ha, hb, hc, hd, df, he, dg, hf, aS, aT, hg, dh int32
	var bG, hh, hi, U, hj, bH, di, hk, dj, dk, hl, hm, hn, ho, hp, hq int32
	var bI, hr, hs, ht, dl, hu, dm, bJ, aq, hv, aU, hw, hx, hy, hz, hA int32
	var hB, aV, hC, hD, hE, hF, bK, dn, do, bL, hG, hH, hI, hJ, hK, hL int32
	var hM, dp, hN, hO, aW, hP, aX, bM, bN, hQ, dq, hR, hS, hT, hU, hV int32
	var aY, hW, hX, hY, hZ, aZ, bO, bP, bQ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, dr, ds, h8, h9, dt, ia, ib, ic, id, ie, ig, ih, a0, ii, ij int32
	var ik, du, il, dv, im, in, io, ip, iq, ir, is, a1, it, iu, iv, dw int32
	var iw, ae, ix, iy, dx, dy, dz, V, A, E, F, iz, dA, ar, iA, dB int32
	var iB, iC, iD, bR, iE, bS, iF, a2, iG, iH, iI, dC, W, af, iJ, a3 int32
	var dD, a4, iK, bT, iL, iM, iN, iO, iP, bU, iQ, iR, iS, as, dE, dF int32
	var iT, iU, iV, iW, iX, iY, iZ, dG, i0, dH, i1, a5, a6, i2, dI, bV int32
	var i3, i4, X, i5, bW, dJ, i6, dK, dL, i7, i8, i9, ja, jb, jc, bX int32
	var jd, je, jf, dM, jg, dN, J, i, K, jh, ji, dO, jj, dP, dQ, dR int32
	var bY, bZ, jk, jl, jm, jn, jo, jp, jq, jr, b0, js, jt, ju, jv, jw int32
	var jx, jy, jz, dS, jA, jB, jC, jD, jE, jF, jG, dT, jH, jI, jJ, jK int32
	var jL, jM, jN, b1, jO, a7, jP, jQ, jR, jS, jT, jU, jV, jW, ag, jX int32
	var jY, jZ, j0, j1, j2, j3, dU, dV, j4, j5, dW, j6, j7, dX, j8, j9 int32
	var ka, kb, kc, kd, dY, ke, kf, kg, kh, ki, b2, kj, b3, kk, kl, b4 int32
	var km, kn, ko, kp, kq, kr, b5, ks, kt, ku, a8, b6, b7, kv, kw, kx int32
	var ky, kz, kA, kB, b8, kC, dZ, kD, kE, b9, kF, d0, kG, kH, d1, d2 int32
	var kI, kJ, kK, kL, kM, kN, ca, kO, kP, kQ, kR, kS, k, l, n, o int32
	var p, q, r, s, t, u, kT, kU, kV, kW, kX, kY, B, kZ, k0, k1 int32
	w = 0
	d3 = m.G1
	if d3 == 2 {
		goto r
	}
	c = l0
	e = l1
	cb = w
	at = w
	au = w
	cc = w
	cd = w
	ce = w
	Y = w
	Z = w
	cf = w
s:
	ej = m.G1
	if ej == 2 {
		goto t
	}
	g = w
u:
	eq = m.G1
	if eq == 0 {
		goto v
	}
	ah = cb
	d = cc
	v = cd
	L = ce
	a9 = cf
w:
	ew = m.G1
	if ew == 0 {
		goto x
	}
	ba = ah
	bb = at
y:
	ex = m.G1
	ck = 0
	if base.B2i32(ex == ck)|base.B2i32(g == ck) != 0 {
		goto z
	}
	cl = au
A:
	cm = ba
	cn = bb
	N = cl
B:
	eA = m.G1
	if eA == 0 {
		goto C
	}
	aw = cm
	ax = cn
	aa = Y
	ay = Z
D:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	C = ax
F:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	cz = aw
	ak = C
	bh = N
	aE = aa
	aF = ay
H:
	fi = m.G1
	if fi == 0 {
		goto I
	}
	aG = cz
J:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bi = bh
L:
	fm = m.G1
	if fm == 0 {
		goto M
	}
	cC = aG
N:
	bj = cC
	al = ak
	O = bi
	Q = aE
	R = aF
O:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
	aH = bj
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	bk = aH
	aJ = al
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	cQ = O
U:
	G = bk
	H = aJ
	f = cQ
	j = Q
	I = R
b:
	f0 = m.G1
	if f0 == 0 {
		goto V
	}
	br = G
	aM = H
	x = I
W:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	f3 = m.G1
	if f3 == 0 {
		goto Z
	}
	bs = br
	ac = aM
aa:
	f4 = m.G1
	if f4 == 0 {
		goto ab
	}
	an = bs
ac:
	f6 = m.G1
	if an != 0 {
		goto ad
	}
	cU = 1
ae:
	if cU != 0 {
		goto af
	}
	bu = an
ag:
	gb = m.G1
	if gb != 0 {
		goto ah
	}
	ad = 1
ai:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	aN = bu
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	bx = aN
	aO = f
am:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
	c7 = aO
ao:
	P = bx
	y = ad
	h = c7
c:
	gQ = m.G1
	if gQ == 0 {
		goto ap
	}
	D = v
aq:
	gU = m.G1
	if gU == 0 {
		goto ar
	}
	aR = P
as:
	gX = m.G1
	if gX|aR == 0 {
		goto at
	}
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	dm = j
av:
	bJ = aR
	aq = dm
aw:
	hv = m.G1
	if hv != 0 {
		goto ax
	}
	aU = 0
ay:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(g == 10) != 0 {
		goto az
	}
	ae = D
aA:
	ix = m.G1
	if ix == 0 {
		goto aB
	}
	dy = bJ
	dz = aU
aC:
	V = dy
	A = dz
	E = ae
	F = aq
e:
	iz = m.G1
	if iz == 0 {
		goto aD
	}
	ar = V
aE:
	iA = m.G1
	if ar != 0 {
		goto aF
	}
	dB = 1
aG:
	if dB != 0 {
		goto aH
	}
	bS = d
aI:
	iF = m.G1
	if iF != 0 {
		goto aJ
	}
	a2 = L + 12
aK:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 12) != 0 {
		goto aL
	}
	dC = bS
aM:
	W = a2
	af = dC
aN:
	iJ = m.G1
	if iJ == 0 {
		goto aO
	}
	a4 = af
aP:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 13) != 0 {
		goto aQ
	}
	dN = h
aR:
	J = W
	i = dN
	K = a4
d:
	jh = m.G1
	if jh == 0 {
		goto aS
	}
	bZ = e
aT:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 14) != 0 {
		goto aU
	}
aV:
	jN = m.G1
	if jN == 0 {
		goto aW
	}
	b1 = bZ
g:
	jO = m.G1
	if jO == 0 {
		goto aX
	}
	a7 = b1
h:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(g == 15) != 0 {
		goto aY
	}
	b3 = a7
aZ:
	kk = m.G1
	if kk == 0 {
		goto a0
	}
	b4 = c
a1:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 16) != 0 {
		goto a2
	}
a3:
	kS = m.G1
	if kS == 0 {
		goto a4
	}
	m.StepsLeft = b
	return
r:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 44
	d7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = d8
	e = ei
	cb = d9
	at = ea
	au = eb
	cc = ec
	cd = ed
	ce = ee
	Y = ef
	Z = eg
	cf = eh
	goto s
a:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = u
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = a9
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 44
	m.StepsLeft = b
	return
t:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	g = ep
	goto u
v:
	er = m.G0
	cg = er - 16
	m.G0 = cg
	es = *(*int32)(unsafe.Add(a, uint32(c+12)))
	et = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(c+104)))
	ah = ev
	d = eu
	v = et
	L = cg
	a9 = es
	goto w
x:
	if ah == 0 {
		cm = ah
		cn = at
		N = 2
		goto B
	}
	if e == 0 {
		goto a5
	}
	ci = ah
	cj = at
a6:
	ba = ci
	bb = cj
	goto y
a5:
	av = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ch = base.B2i32(av != 2)
	if av != 2 {
		cz = ch
		ak = av
		bh = au
		aE = Y
		aF = Z
		goto H
	}
	ci = ch
	cj = av
	goto a6
z:
	m.StepsLeft = b - 1
	ey = Fn5285(m, c, e)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		k = c
		l = e
		n = ba
		o = bb
		p = au
		q = d
		r = v
		s = Y
		t = Z
		u = 0
		goto a
	}
	cl = ey
	goto A
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c+40)))
	eB = base.B2i32(ai == 0)
	if ai == 0 {
		G = eB
		H = ai
		f = N
		j = Y
		I = Z
		goto b
	}
	eC = base.B2i32(e == 0)
	if e == 0 {
		bj = eC
		al = ai
		O = N
		Q = Y
		R = Z
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	co = c + 36
	eE = *(*int32)(unsafe.Add(a, uint32(co)))
	eF = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aw = eE + eF
	ax = ai
	aa = co
	ay = eD
	goto D
E:
	cp = 0
	eH = m.G1
	if eH == 2 {
		goto a7
	}
	bc = ay
	bd = aw
	be = ax
	cq = cp
a8:
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	cr = cp
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	bf = bd
	aA = be
	aB = cq
bc:
	eZ = m.G1
	cs = 0
	if base.B2i32(eZ == cs)|base.B2i32(cr == cs) != 0 {
		goto bd
	}
	aC = aA
be:
	e2 = m.G1
	if e2 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cx = 1
	fd = m.G1
	if fd == cx {
		k = c
		l = e
		n = aw
		o = ax
		p = N
		q = d
		r = v
		s = aa
		t = ay
		u = cx
		goto a
	}
	C = cw
	goto F
a7:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	eN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bc = eM
	bd = eN
	be = eO
	cq = eP
	goto a8
bg:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	cw = 0
	goto i
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	cr = eW
	goto ba
bb:
	eY = m.G0
	ab = eY - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bd
	bf = ab + 8
	aA = ab + 4
	aB = ab
	goto bc
bd:
	ct = 1
	m.StepsLeft = b - 1
	e0 = Fn9714(m, bc, bf, ct, aA)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == ct {
		goto bg
	}
	aC = e0
	goto be
bf:
	if aC != 0 {
		goto bh
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cv = e3
bi:
	m.G0 = aB + 16
	cw = cv
	goto i
bh:
	if aC == 76 {
		goto bj
	}
	cu = aC
bk:
	*(*int32)(unsafe.Add(a, _consts[60])) = cu
	cv = -1
	goto bi
bj:
	cu = 8
	goto bk
G:
	aj = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cy = base.B2i32(C < aj)
	if cy == 0 {
		goto bl
	}
	ff = base.B2i32(C < 0)
	if C < 0 {
		G = ff
		H = C
		f = N
		j = aa
		I = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aj - C
	bg = c + 36
	fg = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = C + fg
	fh = 18889332
	*(*int32)(unsafe.Add(a, _consts[60])) = 6
	G = fh
	H = C
	f = N
	j = bg
	I = aj
	goto b
bl:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	G = cy
	H = C
	f = N
	j = aa
	I = aj
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	aG = L + 4
	goto J
K:
	m.StepsLeft = b - 1
	fk = Fn8032(m, ak, 2824, aG)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		k = c
		l = e
		n = aG
		o = ak
		p = bh
		q = d
		r = v
		s = aE
		t = aF
		u = 2
		goto a
	}
	bi = fk
	goto L
M:
	cA = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cB = base.B2i32(cA == 0)
	if cA == 0 {
		G = cB
		H = ak
		f = bi
		j = aE
		I = aF
		goto b
	}
	cC = cB
	goto N
P:
	m.StepsLeft = b - 1
	fo = Fn5016(m, c)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		k = c
		l = e
		n = bj
		o = al
		p = O
		q = d
		r = v
		s = Q
		t = R
		u = 3
		goto a
	}
	aH = fo
	goto Q
R:
	fr = base.B2i32(0 <= aH)
	if 0 <= aH {
		G = fr
		H = al
		f = O
		j = Q
		I = R
		goto b
	}
	fs = base.B2i32(O != 2)
	if O != 2 {
		G = fs
		H = al
		f = O
		j = Q
		I = R
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[60]))
	cD = 0
	cE = base.B2i32(aI+1073741824 < cD)
	if cE != cD {
		bk = cE
		aJ = aI
		goto S
	}
	cF = 1
	cG = aI << (uint(cF) % 32)
	G = cG
	H = aI
	f = cG | cF
	j = Q
	I = R
	goto b
T:
	bl = 0
	fu = m.G1
	if fu == 2 {
		goto bm
	}
	am = aJ
	cH = bl
	cI = bl
bn:
	fC = m.G1
	if fC == 2 {
		goto bo
	}
	cJ = bl
bp:
	fJ = m.G1
	if fJ == 0 {
		goto bq
	}
	aK = cH
	aL = cI
br:
	fL = m.G1
	cL = 0
	if base.B2i32(fL == cL)|base.B2i32(cJ == cL) != 0 {
		goto bs
	}
	S = aK
bt:
	fO = m.G1
	if fO == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fZ = m.G1
	if fZ == 1 {
		k = c
		l = e
		n = bk
		o = aJ
		p = O
		q = d
		r = v
		s = Q
		t = R
		u = 4
		goto a
	}
	cQ = cP
	goto U
bm:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bm)))
	fA = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	am = fz
	cH = fA
	cI = fB
	goto bn
bv:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aL
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cP = 0
	goto j
bo:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cJ = fI
	goto bp
bq:
	cK = am >> 31
	fK = *(*int32)(unsafe.Add(a, _consts[33]))
	aK = fK
	aL = cK ^ am - cK
	goto br
bs:
	bn = 1
	m.StepsLeft = b - 1
	fM = Fn3251(m, aK, bn, bn)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == bn {
		goto bv
	}
	S = fM
	goto bt
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if bo&16384 != 0 {
		goto bw
	}
	fP = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aL
	cN = bo
	cO = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = cO
	if am < 0 {
		goto by
	}
bz:
	cP = S
	goto j
bw:
	cM = bo&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	cN = cM
	cO = aL
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(S))) = cN & -8193
	goto bz
V:
	*(*int64)(unsafe.Add(a, uint32(c+4))) = -4294967296
	bq = c + 12
	cR = *(*int32)(unsafe.Add(a, uint32(bq)))
	cS = cR & -4
	*(*int32)(unsafe.Add(a, uint32(bq))) = cS
	br = bq
	aM = cR
	x = cS
	goto W
X:
	m.StepsLeft = b - 1
	Fn8113(m, c)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		k = c
		l = e
		n = br
		o = aM
		p = f
		q = d
		r = v
		s = j
		t = x
		u = 5
		goto a
	}
	goto Y
Z:
	cT = base.B2i32(d < 3)
	bs = cT
	ac = cT | int32(uint32(aM&65536)>>16)
	goto aa
ab:
	if ac != 0 {
		P = bs
		y = ac
		h = f
		goto c
	}
	f5 = base.B2i32(v == 0)
	if v == 0 {
		P = f5
		y = ac
		h = f
		goto c
	}
	an = base.B2i32(e == 0)
	goto ac
ad:
	cU = f6
	goto ae
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 6) != 0 {
		goto bA
	}
	bt = an
bB:
	ga = m.G1
	if ga == 0 {
		goto bC
	}
	bu = bt
	goto ag
bA:
	m.StepsLeft = b - 1
	f8 = Fn9803(m, v)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = c
		l = e
		n = an
		o = ac
		p = f
		q = d
		r = v
		s = j
		t = x
		u = 6
		goto a
	}
	bt = f8
	goto bB
bC:
	P = bt
	y = 1
	h = f
	goto c
ah:
	ad = ac
	goto ai
aj:
	m.StepsLeft = b - 1
	gd = Fn8091(m, 2825, v, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		k = c
		l = e
		n = bu
		o = ad
		p = f
		q = d
		r = v
		s = j
		t = x
		u = 7
		goto a
	}
	aN = gd
	goto ak
al:
	gg = base.B2i32(0 <= aN)
	if 0 <= aN {
		P = gg
		y = ad
		h = f
		goto c
	}
	gh = base.B2i32(f != 2)
	if f != 2 {
		P = gh
		y = ad
		h = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[60]))
	cV = 0
	cW = base.B2i32(bv+1073741824 < cV)
	if cW != cV {
		bx = cW
		aO = bv
		goto am
	}
	bw = 1
	cX = bv << (uint(bw) % 32)
	P = cX
	y = bw
	h = cX | bw
	goto c
an:
	by = 0
	gj = m.G1
	if gj == 2 {
		goto bD
	}
	ao = aO
	cY = by
	cZ = by
bE:
	gs = m.G1
	if gs == 2 {
		goto bF
	}
	c0 = by
bG:
	gz = m.G1
	if gz == 0 {
		goto bH
	}
	aP = cY
	aQ = cZ
bI:
	gB = m.G1
	c2 = 0
	if base.B2i32(gB == c2)|base.B2i32(c0 == c2) != 0 {
		goto bJ
	}
	T = aP
bK:
	gE = m.G1
	if gE == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gP = m.G1
	if gP == 1 {
		k = c
		l = e
		n = bx
		o = ad
		p = aO
		q = d
		r = v
		s = j
		t = x
		u = 8
		goto a
	}
	c7 = c6
	goto ao
bD:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bz)))
	gq = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	ao = gp
	cY = gq
	cZ = gr
	goto bE
bM:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aQ
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 12
	c6 = 0
	goto k
bF:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	c0 = gy
	goto bG
bH:
	c1 = ao >> 31
	gA = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = gA
	aQ = c1 ^ ao - c1
	goto bI
bJ:
	bA = 1
	m.StepsLeft = b - 1
	gC = Fn3251(m, aP, bA, bA)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == bA {
		goto bM
	}
	T = gC
	goto bK
bL:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if bB&16384 != 0 {
		goto bN
	}
	gF = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = aQ
	c4 = bB
	c5 = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = c5
	if ao < 0 {
		goto bP
	}
bQ:
	c6 = T
	goto k
bN:
	c3 = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	c4 = c3
	c5 = aQ
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(T))) = c4 & -8193
	goto bQ
ap:
	gR = m.G0
	bD = gR - 16
	m.G0 = bD
	c8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	gS = *(*int32)(unsafe.Add(a, uint32(c9+248)))
	if gS == 0 {
		goto bR
	}
	da = 2
bS:
	m.G0 = bD + 16
	D = da
	goto aq
bR:
	gT = *(*int32)(unsafe.Add(a, uint32(c9+244)))
	da = gT
	goto bS
ar:
	if y != 0 {
		V = P
		A = y
		E = D
		F = j
		goto e
	}
	gV = base.B2i32(d < 0)
	if d < 0 {
		V = gV
		A = y
		E = D
		F = j
		goto e
	}
	gW = base.B2i32(D == 2)
	if D == 2 {
		V = gW
		A = y
		E = D
		F = j
		goto e
	}
	aR = base.B2i32(1073741823 < uint32(d))
	goto as
at:
	db = 1
	dc = d << (uint(db) % 32)
	bJ = dc
	aq = dc | db
	goto aw
au:
	bE = 0
	gZ = m.G1
	if gZ == 2 {
		goto bT
	}
	ap = d
	dd = bE
	de = bE
bU:
	g7 = m.G1
	if g7 == 2 {
		goto bV
	}
	df = bE
bW:
	he = m.G1
	if he == 0 {
		goto bX
	}
	aS = dd
	aT = de
bY:
	hg = m.G1
	dh = 0
	if base.B2i32(hg == dh)|base.B2i32(df == dh) != 0 {
		goto bZ
	}
	U = aS
b0:
	hj = m.G1
	if hj == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hu = m.G1
	if hu == 1 {
		k = c
		l = e
		n = aR
		o = y
		p = h
		q = d
		r = D
		s = j
		t = x
		u = 9
		goto a
	}
	dm = dl
	goto av
bT:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ap = g4
	dd = g5
	de = g6
	goto bU
b2:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ap
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	dl = 0
	goto l
bV:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	df = hd
	goto bW
bX:
	dg = ap >> 31
	hf = *(*int32)(unsafe.Add(a, _consts[33]))
	aS = hf
	aT = dg ^ ap - dg
	goto bY
bZ:
	bG = 1
	m.StepsLeft = b - 1
	hh = Fn3251(m, aS, bG, bG)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == bG {
		goto b2
	}
	U = hh
	goto b0
b1:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if bH&16384 != 0 {
		goto b3
	}
	hk = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = aT
	dj = bH
	dk = 1
b4:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dk
	if ap < 0 {
		goto b5
	}
b6:
	dl = U
	goto l
b3:
	di = bH&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = di
	dj = di
	dk = aT
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(U))) = dj & -8193
	goto b6
ax:
	aU = y
	goto ay
az:
	hx = m.G1
	if hx == 2 {
		goto b7
	}
	bK = aq
	dn = w
	do = w
	bL = D
b8:
	hG = m.G1
	if hG == 2 {
		goto b9
	}
	dp = w
ca:
	hN = m.G1
	if hN == 0 {
		goto cb
	}
	aX = bK
	bM = dn
	bN = do
cc:
	hQ = m.G1
	dq = 0
	if base.B2i32(hQ == dq)|base.B2i32(dp == dq) != 0 {
		goto cd
	}
	dv = aX
ce:
	im = m.G1
	if im == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iw = m.G1
	if iw == 1 {
		k = c
		l = e
		n = bJ
		o = aU
		p = h
		q = d
		r = D
		s = aq
		t = x
		u = 10
		goto a
	}
	ae = dw
	goto aA
b7:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 16
	hB = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(aV)))
	hD = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bK = hD
	dn = hF
	do = hE
	bL = hC
	goto b8
cg:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bM
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 16
	dw = 0
	goto m
b9:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dp = hM
	goto ca
cb:
	hO = m.G0
	aW = hO - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bK
	hP = *(*int32)(unsafe.Add(a, _consts[61]))
	aX = hP
	bM = aW + 12
	bN = aW
	goto cc
cd:
	hR = m.G1
	if hR == 2 {
		goto ch
	}
	aZ = bL
	bO = aX
	bP = 1
	bQ = bM
ci:
	h0 = m.G1
	h1 = m.G1
	if h1 == 2 {
		goto cj
	}
	dr = 0
ck:
	if base.B2i32(h0 == 0)|base.B2i32(dr == 0) != 0 {
		goto cl
	}
	dt = aZ
cm:
	ia = m.G1
	if ia == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	il = m.G1
	if il == 1 {
		goto cg
	}
	dv = du
	goto ce
ch:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 16
	hV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(aY)))
	hX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = hW
	bO = hX
	bP = hY
	bQ = hZ
	goto ci
co:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ds
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bQ
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	du = 0
	goto n
cj:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	dr = h7
	goto ck
cl:
	ds = 0
	m.StepsLeft = b - 1
	h8 = Fn8636(m, aZ, bO, bP, bQ, 10, ds)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		goto co
	}
	dt = h8
	goto cm
cn:
	du = dt
	goto n
cf:
	m.G0 = bN + 16
	dw = dv
	goto m
aB:
	iy = base.B2i32(ae == 10)
	if ae == 10 {
		V = iy
		A = aU
		E = ae
		F = aq
		goto e
	}
	dx = ae & -3
	dy = dx
	dz = base.B2i32(dx != 0)
	goto aC
aD:
	if A != 0 {
		J = V
		i = h
		K = d
		goto d
	}
	if d < 0 {
		J = V
		i = h
		K = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	dA = 1
	ar = base.B2i32(int32(uint32(a9^-1)>>(uint(dA)%32))&dA|e == 0)
	goto aE
aF:
	dB = iA
	goto aG
aH:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(g == 11) != 0 {
		goto cp
	}
	bR = d
cq:
	iE = m.G1
	if iE == 0 {
		W = ar
		af = bR
		goto aN
	}
	bS = bR
	goto aI
cp:
	m.StepsLeft = b - 1
	iC = Fn9708(m, d)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		k = c
		l = e
		n = ar
		o = A
		p = h
		q = d
		r = E
		s = F
		t = x
		u = 11
		goto a
	}
	bR = iC
	goto cq
aJ:
	a2 = ar
	goto aK
aL:
	m.StepsLeft = b - 1
	iH = Fn8091(m, 2826, a2, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		k = c
		l = e
		n = a2
		o = A
		p = h
		q = bS
		r = E
		s = F
		t = x
		u = 12
		goto a
	}
	dC = iH
	goto aM
aO:
	if 0 <= af {
		J = W
		i = h
		K = af
		goto d
	}
	if e != 0 {
		J = W
		i = h
		K = af
		goto d
	}
	if h != 2 {
		J = W
		i = h
		K = af
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	if !(0 <= a3+1073741824) {
		a4 = a3
		goto aP
	}
	dD = 1
	J = W
	i = a3<<(uint(dD)%32) | dD
	K = a3
	goto d
aQ:
	bT = 0
	iL = m.G1
	if iL == 2 {
		goto cr
	}
	as = a4
	dE = bT
	dF = bT
cs:
	iT = m.G1
	if iT == 2 {
		goto ct
	}
	dG = bT
cu:
	i0 = m.G1
	if i0 == 0 {
		goto cv
	}
	a5 = dE
	a6 = dF
cw:
	i2 = m.G1
	dI = 0
	if base.B2i32(i2 == dI)|base.B2i32(dG == dI) != 0 {
		goto cx
	}
	X = a5
cy:
	i5 = m.G1
	if i5 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jg = m.G1
	if jg == 1 {
		k = c
		l = e
		n = W
		o = A
		p = h
		q = a4
		r = E
		s = F
		t = x
		u = 13
		goto a
	}
	dN = dM
	goto aR
cr:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	iR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	as = iQ
	dE = iR
	dF = iS
	goto cs
cA:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = as
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = a6
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	dM = 0
	goto o
ct:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dG = iZ
	goto cu
cv:
	dH = as >> 31
	i1 = *(*int32)(unsafe.Add(a, _consts[33]))
	a5 = i1
	a6 = dH ^ as - dH
	goto cw
cx:
	bV = 1
	m.StepsLeft = b - 1
	i3 = Fn3251(m, a5, bV, bV)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == bV {
		goto cA
	}
	X = i3
	goto cy
cz:
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if bW&16384 != 0 {
		goto cB
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = a6
	dK = bW
	dL = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = dL
	if as < 0 {
		goto cD
	}
cE:
	dM = X
	goto o
cB:
	dJ = bW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ
	dK = dJ
	dL = a6
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(X))) = dK & -8193
	goto cE
aS:
	if e != 0 {
		b1 = e
		goto g
	}
	ji = base.B2i32(i == 2)
	if i == 2 {
		b1 = ji
		goto g
	}
	dO = i & 1
	if dO != 0 {
		a7 = dO
		goto h
	}
	jj = base.B2i32(i == 0)
	if i == 0 {
		bY = jj
		goto p
	}
	dP = i & 2
	if dP != 0 {
		bY = dP
		goto p
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	dR = base.B2i32(dQ&31 == 10)
	if dQ&31 == 10 {
		a7 = dR
		goto h
	}
	bY = dR
p:
	bZ = bY
	goto aT
aU:
	jl = m.G1
	if jl == 2 {
		goto cF
	}
	b0 = i
cG:
	js = m.G1
	jt = m.G1
	if jt == 2 {
		goto cH
	}
	dS = 0
cI:
	if base.B2i32(js == 0)|base.B2i32(dS == 0) != 0 {
		goto cJ
	}
cK:
	jB = m.G1
	if jB == 0 {
		goto cL
	}
cM:
	jM = m.G1
	if jM == 1 {
		k = c
		l = bZ
		n = J
		o = A
		p = i
		q = K
		r = E
		s = F
		t = x
		u = 14
		goto a
	}
	goto aV
cF:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	b0 = jr
	goto cG
cN:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + dT
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = b0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + dT
	goto cM
cH:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dS = jz
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4133(m, b0, 6, 10)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = L + 16
	m.StepsLeft = b
	return
aY:
	jQ = m.G1
	if jQ == 2 {
		goto cO
	}
	ag = i
cP:
	jX = m.G1
	if jX == 2 {
		goto cQ
	}
	dU = 0
cR:
	dV = 1
	j4 = m.G1
	if base.B2i32(j4 == 0)&(ag&dV) != 0 {
		b2 = ag >> (uint(dV) % 32)
		goto f
	}
	j5 = m.G1
	dW = 0
	if base.B2i32(j5 == dW)|base.B2i32(dU == dW) != 0 {
		goto cS
	}
	dX = ag
cT:
	j8 = m.G1
	if j8 == 0 {
		b2 = dX
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	kj = m.G1
	if kj == 1 {
		k = c
		l = a7
		n = J
		o = A
		p = i
		q = K
		r = E
		s = F
		t = x
		u = 15
		goto a
	}
	b3 = b2
	goto aZ
cO:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	ag = jW
	goto cP
cU:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	dY = 4
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + dY
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = ag
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + dY
	b2 = 0
	goto f
cQ:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	dU = j3
	goto cR
cS:
	m.StepsLeft = b - 1
	j6 = Fn5900(m, ag)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cU
	}
	dX = j6
	goto cT
a0:
	kl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b4 = kl
	goto a1
a2:
	kn = m.G1
	if kn == 2 {
		goto cV
	}
	a8 = 16856788
	b6 = b3
	b7 = b4
cW:
	kv = m.G1
	if kv == 2 {
		goto cX
	}
	b8 = 0
cY:
	kC = m.G1
	dZ = 0
	if base.B2i32(kC == dZ)|base.B2i32(b8 == dZ) != 0 {
		goto cZ
	}
	b9 = a8
c0:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(b8 == 1) != 0 {
		goto c1
	}
c2:
	kH = m.G1
	if kH == 0 {
		goto c3
	}
c4:
	kR = m.G1
	if kR == 1 {
		k = b4
		l = b3
		n = J
		o = A
		p = i
		q = K
		r = E
		s = F
		t = x
		u = 16
		goto a
	}
	goto a3
cV:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(b5)))
	kt = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	a8 = ks
	b6 = kt
	b7 = ku
	goto cW
q:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = d2
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = d1
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b7
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 12
	goto c4
cX:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	b8 = kB
	goto cY
cZ:
	m.StepsLeft = b - 1
	kD = Fn4098(m, a8, b6, b7)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		d1 = a8
		d2 = 0
		goto q
	}
	b9 = kD
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4121(m, b9)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	kG = m.G1
	if kG == d0 {
		d1 = b9
		d2 = d0
		goto q
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b3, b4, b5, b6, b7, v, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, g, E, d, u, a8, a9, aJ, ba, S, aK, ci, cj, ck, cl, cm int32
	var cn, co, i, cp, cq, bb, aL, bc, cr, cs, bd, aM, T, h, ct, be int32
	var cu, cv, f, cw, cx, bf, bg, bh, cy, cz, cA, bi, bj, cB, U, V int32
	var e, cC, bk, cD, bl, cE, F, cF, aN, bm, cG, cH, W, X, b, Y int32
	var cI, bn, cJ, cK, G, cL, bo, bp, cM, cN, cO, Z, aa, ab, cP, bq int32
	var cQ, cR, H, cS, br, bs, cT, cU, ac, I, aO, cV, bt, cW, cX, cY int32
	var cZ, c0, aP, c1, c2, c3, ad, z, bu, c4, c5, c6, c7, c8, c9, da int32
	var ae, db, dc, aQ, t, dd, bv, aR, de, bw, df, dg, af, dh, di, dj int32
	var ag, dk, dl, bx, dm, aS, dn, ah, aT, do, dp, dq, by, dr, aU, aV int32
	var aW, ds, dt, du, dv, dw, dx, aX, dy, dz, dA, bz, dB, aY, dC, ai int32
	var aj, dD, bA, dE, dF, J, dG, bB, dH, dI, ak, al, am, dJ, bC, dK int32
	var dL, K, dM, bD, dN, dO, an, ao, ap, dP, bE, dQ, dR, L, dS, bF int32
	var bG, dT, dU, aq, ar, aZ, dV, bH, bI, dW, dX, N, dY, bJ, dZ, d0 int32
	var bK, as, O, at, au, d1, bL, d2, d3, P, d4, bM, d5, d6, av, aw int32
	var x, d7, bN, d8, d9, Q, ea, bO, eb, ec, ax, ay, az, ed, bP, ee int32
	var ef, A, eg, bQ, eh, ei, aA, aB, ej, bR, ek, el, B, em, bS, en int32
	var eo, aC, aD, ep, bT, eq, er, C, es, bU, a0, bV, et, bW, aE, a1 int32
	var a2, aF, eu, bX, ev, ew, D, ex, a3, ey, ez, aG, aH, a4, eA, bY int32
	var eB, eC, R, eD, a5, eE, eF, a6, a7, bZ, eG, b0, eH, eI, aI, eJ int32
	var b1, j, k, l, n, o, p, q, r, s, eK, eL, eM, eN, eO, eP int32
	var w, eQ, eR, eS int32
	var b2 int64
	y = 0
	b3 = m.G1
	if b3 == 2 {
		goto e
	}
	g = l0
	E = l1
	d = l2
	u = l3
	a8 = y
	a9 = y
	aJ = y
	ba = y
	S = y
	aK = y
f:
	ci = m.G1
	if ci == 2 {
		goto g
	}
	i = y
h:
	cp = m.G1
	if cp == 0 {
		goto i
	}
	aM = a8
	T = a9
	h = ba
j:
	ct = m.G1
	be = 0
	if base.B2i32(ct == be)|base.B2i32(i == be) != 0 {
		goto k
	}
	f = aJ
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	U = aM
	V = T
	e = aK
n:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	F = U
p:
	cF = m.G1
	if cF == 0 {
		goto q
	}
	W = E
	X = F
	b = V
	Y = S
r:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	G = X
t:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	Z = W
	aa = G
	ab = Y
v:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	H = aa
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	ac = Z
	I = H
	aO = ab
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 4) != 0 {
		goto A
	}
	aY = aO
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	ai = ac
	aj = aY
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto E
	}
	J = I
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	ak = ai
	al = J
	am = aj
H:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 6) != 0 {
		goto I
	}
	K = al
J:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	an = ak
	ao = K
	ap = am
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(i == 7) != 0 {
		goto M
	}
	L = ao
N:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	aq = an
	ar = L
	aZ = ap
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 8) != 0 {
		goto Q
	}
	N = ar
R:
	dY = m.G1
	if dY == 0 {
		goto S
	}
	as = aq
	O = u
	at = N
	au = aZ
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 9) != 0 {
		goto U
	}
	P = at
V:
	d4 = m.G1
	if d4 == 0 {
		goto W
	}
	av = as
	aw = P
	x = au
X:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 10) != 0 {
		goto Y
	}
	Q = aw
Z:
	ea = m.G1
	if ea == 0 {
		goto aa
	}
	ax = av
	ay = O
	az = Q
ab:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 11) != 0 {
		goto ac
	}
	A = az
ad:
	eg = m.G1
	if eg == 0 {
		goto ae
	}
	aA = ax
	aB = ay
af:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 12) != 0 {
		goto ag
	}
	B = A
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	aC = aA
	aD = aB
aj:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 13) != 0 {
		goto ak
	}
	C = B
al:
	es = m.G1
	if es == 0 {
		goto am
	}
	aE = aC
	a1 = aD
	a2 = C
	aF = f
an:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 14) != 0 {
		goto ao
	}
	D = aF
ap:
	ex = m.G1
	if ex == 0 {
		goto aq
	}
	aG = aE
	aH = a1
	a4 = a2
ar:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(i == 15) != 0 {
		goto as
	}
	R = D
at:
	eD = m.G1
	if eD == 0 {
		goto au
	}
	a6 = aG
	a7 = d
	bZ = a4
av:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 16) != 0 {
		goto aw
	}
	aI = g
ax:
	eJ = m.G1
	if eJ == 0 {
		goto ay
	}
az:
	m.StepsLeft = c
	return
e:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 40
	b7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = b8
	E = ch
	d = b9
	u = ca
	a8 = cb
	a9 = cc
	aJ = cd
	ba = ce
	S = cf
	aK = cg
	goto f
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = s
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 40
	m.StepsLeft = c
	return
g:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	i = co
	goto h
i:
	cq = m.G0
	bb = cq - 144
	m.G0 = bb
	aL = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cr = base.B2i32(bc&16 == aL)
	if bc&16 == aL {
		goto aA
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bd = cs
aB:
	aM = cr
	T = bd + 44
	h = bb
	goto j
aA:
	bd = aL
	goto aB
k:
	m.StepsLeft = c - 1
	cu = Fn5417(m, T, 36)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		j = E
		k = d
		l = u
		n = aM
		o = T
		p = aJ
		q = S
		r = aK
		s = 0
		goto a
	}
	f = cu
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	cx = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bf = cx + 68
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + 1
	b2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = b2
	*(*int64)(unsafe.Add(a, uint32(f+16))) = b2
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bg
	bh = f + 32
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cz = cy & 192
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cz)
	if d != 0 {
		goto aC
	}
	bi = -1
aD:
	bj = d + 20
	cB = *(*int32)(unsafe.Add(a, uint32(bj)))
	U = cB
	V = bi
	e = bj
	goto n
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = cA >> 15
	goto aD
o:
	bk = 0
	m.StepsLeft = c - 1
	cD = Fn5413(m, g, V, U, 18, bk, bk)
	a = m.M
	c = m.StepsLeft
	bl = 1
	cE = m.G1
	if cE == bl {
		j = E
		k = d
		l = u
		n = U
		o = V
		p = f
		q = S
		r = e
		s = bl
		goto a
	}
	F = cD
	goto p
q:
	aN = E + 12
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bm
	*(*int32)(unsafe.Add(a, uint32(aN))) = F
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = F
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = f
	W = cH >> 15
	X = cG
	b = aN
	Y = h + 128
	goto r
s:
	bn = 1
	m.StepsLeft = c - 1
	cJ = Fn5416(m, g, W, X, 21, bn, Y)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == bn {
		j = W
		k = d
		l = u
		n = X
		o = b
		p = f
		q = Y
		r = e
		s = 2
		goto a
	}
	G = cJ
	goto t
u:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = G
	bp = f + 28
	cM = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cM + 1
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 3
	Z = cO >> 15
	aa = cN
	ab = h + 112
	goto v
w:
	bq = 1
	m.StepsLeft = c - 1
	cQ = Fn5416(m, g, Z, aa, 16, bq, ab)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == bq {
		j = Z
		k = d
		l = u
		n = aa
		o = b
		p = f
		q = ab
		r = e
		s = 3
		goto a
	}
	H = cQ
	goto x
y:
	br = H + 8
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = H
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = cU
	I = cT
	aO = br
	goto z
A:
	bt = 0
	cW = m.G1
	if cW == 2 {
		goto aE
	}
	ad = 16866440
	z = 30
	bu = bt
aF:
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	ae = bt
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	t = bu
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	aR = ad
aL:
	de = m.G1
	bw = 0
	if base.B2i32(de == bw)|base.B2i32(ae == bw) != 0 {
		goto aM
	}
aN:
	dg = m.G1
	if dg == 0 {
		goto aO
	}
	af = aR
c:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	ag = af
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ae == 1) != 0 {
		goto aR
	}
	aS = ag
aS:
	dn = m.G1
	if dn == 0 {
		goto aT
	}
	ah = aS
	aT = z
aU:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ae == 2) != 0 {
		goto aV
	}
	by = ah
aW:
	dr = m.G1
	if dr == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		j = ac
		k = d
		l = u
		n = I
		o = b
		p = f
		q = aO
		r = e
		s = 4
		goto a
	}
	aY = bz
	goto B
aE:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ad = c1
	z = c3
	bu = c2
	goto aF
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aW
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = t
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	bz = 0
	goto d
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ae = da
	goto aH
aI:
	dc = m.G0
	aQ = dc - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 1610612736
	t = aQ
	goto aJ
aK:
	if ad != 0 {
		af = ad
		goto c
	}
	bv = 17012825
	if z == 0 {
		af = bv
		goto c
	}
	aR = bv
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn4016(m, 16908723, 755, 16820251, 16951081)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		aU = aR
		aV = z
		aW = 0
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	di = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = di
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+30)) = uint16(dj)
	ag = t + 4
	goto aQ
aR:
	m.StepsLeft = c - 1
	dl = Fn7528(m, ag)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dm = m.G1
	if dm == bx {
		aU = ag
		aV = z
		aW = bx
		goto b
	}
	aS = dl
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aS
	ah = t + 4
	aT = t + 30
	goto aU
aV:
	m.StepsLeft = c - 1
	dp = Fn7512(m, 18725424, ah, aT)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aU = ah
		aV = aT
		aW = 2
		goto b
	}
	by = dp
	goto aW
aX:
	m.G0 = t + 32
	bz = by
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = aY
	ai = ac >> 15
	aj = h + 96
	goto D
E:
	bA = 1
	m.StepsLeft = c - 1
	dE = Fn5416(m, g, ai, I, 7, bA, aj)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == bA {
		j = ai
		k = d
		l = u
		n = I
		o = b
		p = f
		q = aj
		r = e
		s = 5
		goto a
	}
	J = dE
	goto F
G:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bB
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = J
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 7
	ak = dI >> 15
	al = dH
	am = h + 80
	goto H
I:
	bC = 1
	m.StepsLeft = c - 1
	dK = Fn5416(m, g, ak, al, 59, bC, am)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == bC {
		j = ak
		k = d
		l = u
		n = al
		o = b
		p = f
		q = am
		r = e
		s = 6
		goto a
	}
	K = dK
	goto J
K:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = K
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 11
	an = dO >> 15
	ao = dN
	ap = h - -64
	goto L
M:
	bE = 1
	m.StepsLeft = c - 1
	dQ = Fn5416(m, g, an, ao, 59, bE, ap)
	a = m.M
	c = m.StepsLeft
	dR = m.G1
	if dR == bE {
		j = an
		k = d
		l = u
		n = ao
		o = b
		p = f
		q = ap
		r = e
		s = 7
		goto a
	}
	L = dQ
	goto N
O:
	bF = L + 8
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = L
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = dU >> 15
	ar = dT
	aZ = bF
	goto P
Q:
	bH = 0
	bI = 1
	m.StepsLeft = c - 1
	dW = Fn5454(m, g, aq, ar, 173, 7, bH, bI, bH)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == bI {
		j = aq
		k = d
		l = u
		n = ar
		o = b
		p = f
		q = aZ
		r = e
		s = 8
		goto a
	}
	N = dW
	goto R
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = N
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = u << 1
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bK + 5
	as = d0 >> 15
	O = bK
	at = dZ
	au = h + 48
	goto T
U:
	bL = 1
	m.StepsLeft = c - 1
	d2 = Fn5416(m, g, as, at, 60, bL, au)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == bL {
		j = as
		k = d
		l = O
		n = at
		o = b
		p = f
		q = au
		r = e
		s = 9
		goto a
	}
	P = d2
	goto V
W:
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = P
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	av = d6 >> 15
	aw = d5
	x = h + 32
	goto X
Y:
	bN = 1
	m.StepsLeft = c - 1
	d8 = Fn5416(m, g, av, aw, 7, bN, x)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == bN {
		j = av
		k = d
		l = O
		n = aw
		o = b
		p = f
		q = x
		r = e
		s = 10
		goto a
	}
	Q = d8
	goto Z
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bO
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(bO+4))) = Q
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O + 9
	ax = ec >> 15
	ay = h + 16
	az = eb
	goto ab
ac:
	bP = 1
	m.StepsLeft = c - 1
	ee = Fn5416(m, g, ax, az, 60, bP, ay)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == bP {
		j = ax
		k = d
		l = ay
		n = az
		o = b
		p = f
		q = x
		r = e
		s = 11
		goto a
	}
	A = ee
	goto ad
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(bQ+4))) = A
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = ei >> 15
	aB = eh
	goto af
ag:
	bR = 0
	m.StepsLeft = c - 1
	ek = Fn5413(m, g, aA, aB, 9, bR, bR)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		j = aA
		k = d
		l = aB
		n = A
		o = b
		p = f
		q = x
		r = e
		s = 12
		goto a
	}
	B = ek
	goto ah
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = B
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = eo >> 15
	aD = en
	goto aj
ak:
	bT = 0
	m.StepsLeft = c - 1
	eq = Fn5413(m, g, aC, aD, 9, bT, bT)
	a = m.M
	c = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = aC
		k = d
		l = aD
		n = B
		o = b
		p = f
		q = x
		r = e
		s = 13
		goto a
	}
	C = eq
	goto al
am:
	bU = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C+bU))) = a0
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(a0+bV))) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(f+bU))) = C
	*(*int32)(unsafe.Add(a, uint32(C+bV))) = f
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
	aE = bW >> 15
	a1 = a0
	a2 = bW
	aF = et
	goto an
ao:
	bX = 1
	m.StepsLeft = c - 1
	ev = Fn5416(m, g, aE, aF, 60, bX, h)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == bX {
		j = aE
		k = d
		l = a1
		n = a2
		o = b
		p = aF
		q = x
		r = e
		s = 14
		goto a
	}
	D = ev
	goto ap
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = D
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = ez >> 15
	aH = ey
	a4 = a3
	goto ar
as:
	bY = 0
	m.StepsLeft = c - 1
	eB = Fn5413(m, g, aG, aH, 9, bY, bY)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = aG
		k = d
		l = aH
		n = a4
		o = b
		p = D
		q = x
		r = e
		s = 15
		goto a
	}
	R = eB
	goto at
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = R
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = eE >> 15
	a7 = eF
	bZ = a5
	goto av
aw:
	b0 = 0
	m.StepsLeft = c - 1
	eH = Fn5413(m, g, a6, a7, 9, b0, b0)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = a6
		k = a7
		l = aH
		n = bZ
		o = b
		p = R
		q = x
		r = e
		s = 16
		goto a
	}
	aI = eH
	goto ax
ay:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = b1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	*(*int32)(unsafe.Add(a, uint32(b1+4))) = aI
	m.G0 = h + 144
	goto az
}
func Fn5922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, fK, fL, fM, fN, fO, F, fP, fQ, fR, fS, fT, fU, fV, fW, aH int32
	var aI, aJ, c, c2, c3, G, aK, fX, fY, fZ, f0, f1, f2, f3, d, f4 int32
	var f5, c4, ak, e, f6, U, f7, c5, f8, a6, aL, f9, c6, bM, ga, gb int32
	var gc, gd, ge, al, gf, gg, gh, gi, gj, gk, bN, a7, a8, a9, c7, c8 int32
	var gl, gm, gn, gp, gq, gr, gs, bO, gt, gu, bP, c9, gv, gw, gx, ba int32
	var bb, bQ, gy, da, db, gz, gA, X, gB, gC, dc, bc, bd, bR, gD, dd int32
	var de, df, gE, dg, dh, di, dj, gF, dk, gG, gH, dl, dm, dn, do, gI int32
	var gJ, gK, gL, gM, gN, am, gO, gP, gQ, dp, gR, H, gS, gT, dq, bS int32
	var gU, dr, gV, gW, bT, bU, ds, gX, bV, bW, dt, gY, du, dv, dw, bX int32
	var bY, dx, dy, dz, be, bZ, b0, b1, b2, gZ, dA, g0, g1, g2, g3, g4 int32
	var dB, g5, g6, bf, dC, g7, g8, g9, ha, hb, hc, hd, dD, he, hf, bg int32
	var hg, dE, b3, hh, hi, an, hj, dF, hk, dG, hl, hm, hn, ho, hp, hq int32
	var dH, hr, hs, ht, dI, hu, b4, hv, I, x, u, dJ, Y, hw, b5, hx int32
	var dK, hy, dL, hz, hA, dM, dN, dO, b6, ad, hB, dP, hC, hD, hE, hF int32
	var hG, b7, hH, hI, y, dQ, hJ, hK, hL, hM, hN, hO, hP, ao, hQ, b8 int32
	var hR, hS, dR, dS, b9, hT, dT, hU, hV, dU, hW, hX, ap, hY, hZ, dV int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, dW, h9, ia, dX, ib, aM, aN int32
	var ic, id, ie, ig, ih, ii, ca, ij, ik, il, im, in, dY, io, ip, iq int32
	var ir, is, cb, it, iu, z, dZ, iv, iw, ix, iy, iz, iA, iB, aq, iC int32
	var cc, iD, iE, d0, d1, cd, iF, d2, iG, iH, d3, iI, iJ, ar, iK, iL int32
	var d4, iM, iN, iO, iP, iQ, iR, iS, iT, iU, d5, iV, iW, d6, iX, aO int32
	var aP, iY, iZ, i0, i1, i2, i3, ce, i4, i5, i6, i7, i8, i9, d7, ja int32
	var jb, jc, jd, je, cf, jf, jg, A, d8, jh, ji, jj, jk, jl, jm, jn int32
	var as, jo, cg, jp, jq, d9, ea, ch, jr, eb, js, jt, ec, ju, jv, at int32
	var jw, jx, ed, jy, jz, jA, jB, jC, jD, jE, jF, jG, ee, jH, jI, ef int32
	var jJ, aQ, aR, jK, jL, jM, jN, jO, jP, ci, jQ, jR, jS, jT, jU, cj int32
	var jV, eg, eh, ei, bh, aS, ej, ek, el, jW, bi, aT, bj, jX, ck, jY int32
	var jZ, j0, j1, j2, au, j3, j4, j5, j6, j7, j8, cl, bk, bl, bm, em int32
	var en, j9, ka, kb, kc, kd, ke, kf, cm, kg, kh, cn, eo, ki, kj, kk int32
	var bn, bo, co, kl, ep, eq, km, kn, Z, ko, kp, er, bp, bq, cp, kq int32
	var es, et, eu, kr, ev, ew, ex, ey, ks, ez, kt, ku, eA, eB, eC, eD int32
	var kv, kw, kx, ky, kz, kA, av, kB, kC, kD, eE, kE, J, kF, kG, eF int32
	var cq, kH, kI, kJ, eG, cr, cs, ct, kK, eH, eI, eJ, cu, kL, eK, kM int32
	var kN, kO, kP, kQ, eL, kR, cv, kS, kT, kU, kV, kW, kX, kY, cw, kZ int32
	var eM, k0, k1, br, k2, k3, eN, k4, eO, k5, eP, eQ, k6, k7, k8, k9 int32
	var la, lb, eR, lc, ld, le, eS, lf, cx, lg, aa, ab, w, bs, lh, ae int32
	var af, li, eT, lj, lk, bt, ll, eU, lm, ln, cy, lo, aU, lp, eV, lq int32
	var bu, aV, lr, cz, ls, lt, lu, lv, lw, aw, lx, ly, lz, lA, lB, lC int32
	var cA, bv, bw, bx, eW, eX, lD, lE, lF, lG, lH, lI, lJ, cB, lK, lL int32
	var cC, eY, lM, lN, lO, by, bz, cD, lP, eZ, e0, lQ, lR, ac, lS, lT int32
	var e1, bA, bB, cE, lU, e2, e3, e4, lV, e5, e6, e7, e8, lW, e9, lX int32
	var lY, fa, fb, fc, fd, lZ, l4, l5, l6, l7, l8, ax, l9, ma, mb, fe int32
	var mc, K, md, me, ff, cF, mf, mg, mh, fg, fh, fi, mi, fj, O, P int32
	var bC, R, mj, bD, mk, fk, ml, mm, cG, mn, fl, bE, cH, mo, fm, mp int32
	var mq, bF, mr, ag, ms, fn, mt, mu, V, mv, ay, mw, bG, mx, fo, my int32
	var mz, cI, mA, aW, mB, fp, mC, mD, cJ, mE, bH, mF, fq, mG, mH, cK int32
	var mI, fr, fs, mJ, mK, ft, mL, mM, fu, f, mN, g, h, i, j, k int32
	var l, n, o, mO, mP, mQ, mR, mS, mT, L, mU, mV, mW int32
	var bI, mX, mY, mZ, m0, S, T, Q, W, m1, ah, m2, m3, cL, cM, m4 float64
	var cN, cO, fv, m5, aX, az, v, m6, ai, m7, m8, cP, cQ, m9, cR, cS float64
	var fw, na, aY, aA, t, bJ, nb, aj, nc, nd, cT, cU, ne, cV, cW, fx float64
	var nf, aZ, aB, N, fy, fz, fA, fB, cX, a0, fC, a1, cY, a2, fD, fE float64
	var fF, bK, cZ, a3, fG, fH, aC, aD, a4, aE, fI, fJ, a5, bL, aF, c0 float64
	var ng, c1, B, C, D, E, p, q, r, s float64
	aG = 0
	bI = float64(0)
	fK = m.G1
	if fK == 2 {
		goto A
	}
	aH = l0
	aI = l1
	aJ = l2
	c = l3
	c2 = aG
	c3 = aG
	G = aG
	aK = aG
	S = bI
	T = bI
	Q = bI
	W = bI
B:
	fX = m.G1
	if fX == 2 {
		goto C
	}
	d = aG
D:
	f4 = m.G1
	if f4 == 0 {
		goto E
	}
	ak = c2
	e = c3
F:
	f6 = m.G1
	if f6 == 0 {
		goto G
	}
	U = aJ
H:
	f7 = m.G1
	if f7 == 0 {
		goto I
	}
	a6 = aH
	aL = aI
J:
	f9 = m.G1
	c6 = 0
	if base.B2i32(f9 == c6)|base.B2i32(d == c6) != 0 {
		goto K
	}
	H = ak
L:
	gS = m.G1
	if gS == 0 {
		goto M
	}
	bS = a6
N:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 1) != 0 {
		goto O
	}
P:
	gW = m.G1
	if gW == 0 {
		f = H
		goto b
	}
	bT = bS
	bU = aL
	ds = H
Q:
	gX = m.G1
	if gX == 0 {
		goto R
	}
	be = bT
	bZ = bU
	b0 = U
	b1 = ds
	b2 = aK
S:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	b4 = b1
U:
	hv = m.G1
	if hv == 0 {
		f = b4
		goto b
	}
	I = be
	x = bZ
	u = b0
	dJ = b4
	Y = b2
V:
	hw = m.G1
	if hw != 0 {
		goto W
	}
	b5 = base.B2i32(I == 0)
X:
	hx = m.G1
	if hx == 0 {
		goto Y
	}
	ad = b5
Z:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	v = W
ab:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	t = T
ad:
	i8 = m.G1
	if i8 != 0 {
		goto ae
	}
	bJ = math.Float64frombits(uint64(0x7ff0000000000000))
af:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	N = Q
ah:
	jU = m.G1
	if jU != 0 {
		goto ai
	}
	cj = base.F64_eq(N, float64(0))
aj:
	jV = m.G1
	if jV == 0 {
		goto ak
	}
	bi = cj
	aT = x
	bj = u
	a5 = bJ
	bL = N
al:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
	J = ad
an:
	kF = m.G1
	if kF == 0 {
		goto ao
	}
	cq = bi
ap:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	kJ = m.G1
	if kJ == 0 {
		f = J
		goto b
	}
	eG = cq
	cr = aT
	cs = bj
	ct = J
	aF = a5
	c0 = bL
as:
	kK = m.G1
	if kK == 0 {
		goto at
	}
	cu = eG
au:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 8) != 0 {
		goto av
	}
	cx = ct
aw:
	lg = m.G1
	if lg == 0 {
		f = cx
		goto b
	}
	aa = cu
	ab = cr
	w = cs
	bs = cx
	B = aF
	C = t
	D = c0
	E = v
j:
	lh = m.G1
	if lh == 0 {
		goto ax
	}
	ae = bs
	af = Y
ay:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 9) != 0 {
		goto az
	}
	bt = G
aA:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	cy = bt
aC:
	lo = m.G1
	if lo != 0 {
		goto aD
	}
	aU = cy + 1
aE:
	lp = m.G1
	if lp == 0 {
		goto aF
	}
	bu = aa
	aV = ab
aG:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
	K = ae
aI:
	md = m.G1
	if md == 0 {
		goto aJ
	}
	cF = bu
aK:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	mh = m.G1
	if mh == 0 {
		f = K
		goto b
	}
	fg = cF
	fh = aV
	fi = K
aN:
	mi = m.G1
	if mi != 0 {
		goto aO
	}
	fj = 60
aP:
	O = fg
	P = fh
	bC = fi
	R = fj
aQ:
	mj = m.G1
	if mj == 0 {
		goto aR
	}
	bD = aU
aS:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
	cG = bD
aU:
	mn = m.G1
	if mn == 0 {
		goto aV
	}
	bE = bC
	cH = cG
aW:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(d == 14) != 0 {
		goto aX
	}
	bF = bE
aY:
	mr = m.G1
	if mr == 0 {
		goto aZ
	}
	ag = cH
a0:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(d == 15) != 0 {
		goto a1
	}
	V = bF
a2:
	mv = m.G1
	if mv != 0 {
		goto a3
	}
	ay = base.B2i32(c == 0)
a4:
	mw = m.G1
	if mw == 0 {
		goto a5
	}
	bG = w
a6:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 16) != 0 {
		goto a7
	}
	cI = bG
a8:
	mA = m.G1
	if mA == 0 {
		goto a9
	}
	aW = cI
ba:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 17) != 0 {
		goto bb
	}
	cJ = O
bc:
	mE = m.G1
	if mE == 0 {
		goto bd
	}
	bH = cJ
be:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(d == 18) != 0 {
		goto bf
	}
	cK = bH
bg:
	mI = m.G1
	if mI|cK&-3 == 0 {
		f = V
		goto b
	}
	fr = cK
	fs = aW
bh:
	mJ = m.G1
	if mJ == 0 {
		goto bi
	}
bj:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d == 19) != 0 {
		goto bk
	}
	fu = V
bl:
	f = fu
b:
	mN = m.G1
	if mN == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + -64
	fO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	mX = *(*float64)(unsafe.Add(a, uint32(F)+20))
	fT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(F)+32))
	mY = *(*float64)(unsafe.Add(a, uint32(F)+36))
	mZ = *(*float64)(unsafe.Add(a, uint32(F)+44))
	m0 = *(*float64)(unsafe.Add(a, uint32(F)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(F)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = fP
	aI = fW
	aJ = fQ
	c = fR
	c2 = fS
	c3 = fT
	G = fU
	aK = fV
	S = mX
	T = mY
	Q = mZ
	W = m0
	goto B
a:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = o
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(L)+36)) = q
	*(*float64)(unsafe.Add(a, uint32(L)+44)) = r
	*(*float64)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = n
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - -64
	m.StepsLeft = b
	return 0
C:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	d = f3
	goto D
E:
	f5 = m.G0
	c4 = f5 - 112
	m.G0 = c4
	ak = base.B2i32(aH&aI&aJ&1 == 0)
	e = c4
	goto F
G:
	if ak != 0 {
		I = aH
		x = aI
		u = aJ
		dJ = ak
		Y = aK
		goto V
	}
	U = aJ >> 1
	goto H
I:
	if U != 0 {
		bT = aH
		bU = aI
		ds = ak
		goto Q
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = c5
	f8 = *(*int32)(unsafe.Add(a, _consts[62]))
	a6 = c5
	aL = f8
	goto J
K:
	bM = 0
	ga = m.G1
	if ga == 2 {
		goto bn
	}
	bN = a6
	a7 = aL
	a8 = 4
	a9 = 20
	c7 = bM
	c8 = bM
bo:
	gl = m.G1
	if gl == 2 {
		goto bp
	}
	bO = bM
bq:
	gt = m.G1
	if gt == 0 {
		goto br
	}
	ba = bN
	bb = c7
	bQ = c8
bs:
	gy = m.G1
	da = 0
	if base.B2i32(gy == da)|base.B2i32(bO == da) != 0 {
		goto bt
	}
	X = ba
bu:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto bv
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if X&3 != 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if bc&31 != 26 {
		goto k
	}
	if bc&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc & -131078
	de = bc
	df = dc
bw:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	dg = de
	dh = df
	di = base.B2i32(gE&64 == 0)
bx:
	if di != 0 {
		goto by
	}
	dj = 1
bz:
	if dj != 0 {
		goto bA
	}
bB:
	gH = m.G1
	if gH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gR = m.G1
	if gR == 1 {
		g = a6
		h = aL
		i = U
		j = c
		k = ak
		l = G
		n = aK
		p = S
		q = T
		r = Q
		s = W
		o = 0
		goto a
	}
	H = dp
	goto L
bn:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 24
	ge = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(al)))
	gg = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(al)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bN = gf
	a7 = gk
	a8 = gg
	a9 = gh
	c7 = gi
	c8 = gj
	goto bo
p:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = do
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dl
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = bQ
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	dp = 0
	goto o
bp:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bO = gs
	goto bq
br:
	gu = m.G0
	bP = gu - 16
	m.G0 = bP
	c9 = 12
	gv = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+c9)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+328)))
	ba = gx
	bb = bP
	bQ = bP + c9
	goto bs
bt:
	db = 1
	m.StepsLeft = b - 1
	gz = Fn4459(m, ba, a7, a8, db, a9, bQ)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == db {
		dl = ba
		dm = a8
		dn = a9
		do = 0
		goto p
	}
	X = gz
	goto bu
bv:
	dg = a8
	dh = a9
	di = a7
	goto bx
k:
	bd = int32(uint32(dc-12) >> 2)
	bR = 127
	gD = base.B2i32(uint32(bd) < uint32(bR))
	if uint32(bd) < uint32(bR) {
		goto bD
	}
	dd = bR
bE:
	*(*int32)(unsafe.Add(a, uint32(X+8))) = dd<<19 | 1610612736
	de = gD
	df = bd
	goto bw
bD:
	dd = bd
	goto bE
by:
	dj = gB
	goto bz
bA:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bO == 1) != 0 {
		goto bF
	}
bG:
	goto bB
bF:
	m.StepsLeft = b - 1
	Fn4460(m, X)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gG = m.G1
	if gG == dk {
		dl = X
		dm = dg
		dn = dh
		do = dk
		goto p
	}
	goto bG
bC:
	m.G0 = bb + 16
	dp = X
	goto o
M:
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 9218868437227405312
	if H == 0 {
		f = H
		goto b
	}
	if H&3 != 0 {
		f = H
		goto b
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	dq = gT & 8
	if dq != 0 {
		f = H
		goto b
	}
	bS = dq
	goto N
O:
	m.StepsLeft = b - 1
	Fn8430(m, H)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gV = m.G1
	if gV == dr {
		g = bS
		h = aL
		i = U
		j = c
		k = H
		l = G
		n = aK
		p = S
		q = T
		r = Q
		s = W
		o = dr
		goto a
	}
	goto P
R:
	bV = 1
	bW = 0
	dt = bU>>(uint(bV)%32) - bT>>(uint(bV)%32)
	gY = base.B2i32(U < bW)
	if U < bW {
		goto bH
	}
	du = dt
bI:
	dv = 0
	dw = du - base.B2i32(c != dv)
	if dw < dv {
		f = bV
		goto b
	}
	bX = U >> 31
	bY = base.I32_div_u_s(dw, bX^U-bX)
	dx = bY + 1
	dy = base.B2i32(1073741822 < uint32(bY))
	if dy == 0 {
		goto bJ
	}
	be = dx
	bZ = dy
	b0 = bY
	b1 = bX
	b2 = gY
	goto S
bH:
	du = bW - dt
	goto bI
bJ:
	dz = 1
	f = dx<<(uint(dz)%32) | dz
	goto b
T:
	dA = 0
	g0 = m.G1
	if g0 == 2 {
		goto bK
	}
	bf = be
	dC = dA
bL:
	g7 = m.G1
	if g7 == 2 {
		goto bM
	}
	dD = dA
bN:
	he = m.G1
	if he == 0 {
		goto bO
	}
	bg = dC
bP:
	hg = m.G1
	dE = 0
	if base.B2i32(hg == dE)|base.B2i32(dD == dE) != 0 {
		goto bQ
	}
	an = bg
bR:
	hj = m.G1
	if hj == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hu = m.G1
	if hu == 1 {
		g = be
		h = bZ
		i = b0
		j = c
		k = b1
		l = G
		n = b2
		p = S
		q = T
		r = Q
		s = W
		o = 2
		goto a
	}
	b4 = dI
	goto U
bK:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	g6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bf = g5
	dC = g6
	goto bL
bT:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bf
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = bg
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 8
	dI = 0
	goto q
bM:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dD = hd
	goto bN
bO:
	hf = *(*int32)(unsafe.Add(a, _consts[33]))
	bg = hf
	goto bP
bQ:
	b3 = 1
	m.StepsLeft = b - 1
	hh = Fn3251(m, bg, b3, b3)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == b3 {
		goto bT
	}
	an = hh
	goto bR
bS:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if dF&16384 != 0 {
		goto bU
	}
	hk = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = bf
	dG = 1
bV:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = dG
	dI = an
	goto q
bU:
	*(*int32)(unsafe.Add(a, uint32(an))) = dF&-16744449 | 32768
	dG = bf
	goto bV
W:
	b5 = dJ
	goto X
Y:
	if b5 != 0 {
		goto r
	}
	if I&3 != 0 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	hy = base.B2i32(dK&31 == 4)
	if dK&31 == 4 {
		b6 = hy
		goto s
	}
r:
	if x == 0 {
		goto t
	}
	if x&3 != 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	hz = base.B2i32(dL&31 == 4)
	if dL&31 == 4 {
		b6 = hz
		goto s
	}
t:
	hA = base.B2i32(u == 0)
	if u == 0 {
		aa = I
		ab = x
		w = u
		bs = hA
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	dM = u & 3
	if dM != 0 {
		aa = I
		ab = x
		w = u
		bs = dM
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	dO = base.B2i32(dN&31 != 4)
	if dN&31 != 4 {
		aa = I
		ab = x
		w = u
		bs = dO
		B = S
		C = T
		D = Q
		E = W
		goto j
	}
	b6 = dO
s:
	ad = b6
	goto Z
aa:
	dP = 0
	hC = m.G1
	if hC == 2 {
		goto bW
	}
	y = I
	dQ = dP
	ah = float64(0)
bX:
	hJ = m.G1
	if hJ == 2 {
		goto bY
	}
	ao = dP
bZ:
	hQ = m.G1
	if hQ != 0 {
		goto b0
	}
	b8 = base.B2i32(y == 0)
b1:
	hR = m.G1
	if hR == 0 {
		goto b2
	}
	b9 = b8
b3:
	hT = m.G1
	dT = 0
	if base.B2i32(hT == dT)|base.B2i32(ao == dT) != 0 {
		goto b4
	}
b5:
	hV = m.G1
	if hV == 0 {
		goto b6
	}
	dU = b9
b7:
	hW = m.G1
	if hW == 0 {
		goto b8
	}
	ap = dU
b9:
	hY = m.G1
	if hY == 0 {
		goto ca
	}
cb:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(ao == 1) != 0 {
		goto cc
	}
	cL = ah
cd:
	h1 = m.G1
	if h1 == 0 {
		goto ce
	}
	cM = cL
cf:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ao == 2) != 0 {
		goto cg
	}
	cN = cM
ch:
	h4 = m.G1
	if h4 == 0 {
		goto ci
	}
	cO = cN
cj:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ao == 3) != 0 {
		goto ck
	}
cl:
	h7 = m.G1
	if h7 == 0 {
		goto cm
	}
	fv = cO
cn:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(ao == 4) != 0 {
		goto co
	}
	dX = y
cp:
	ib = m.G1
	if ib == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	im = m.G1
	if im == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = S
		q = T
		r = Q
		s = W
		o = 3
		goto a
	}
	v = az
	goto ab
bW:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 16
	hG = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)))
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	m1 = *(*float64)(unsafe.Add(a, uint32(b7)+8))
	y = hH
	dQ = hI
	ah = m1
	goto bX
f:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = aN
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = y
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aM
	*(*float64)(unsafe.Add(a, uint32(ca)+8)) = aX
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 16
	az = float64(0)
	goto c
bY:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ao = hP
	goto bZ
b0:
	b8 = dQ
	goto b1
b2:
	if b8 == 0 {
		goto cr
	}
cs:
	dR = 0
	dS = base.B2i32(y&1 == dR)
	if dS == dR {
		goto ct
	}
	b9 = dS
	goto b3
cr:
	hS = base.B2i32(y&3 == 0)
	if y&3 == 0 {
		dU = hS
		goto b7
	}
	goto cs
ct:
	az = base.F64_convert_i32_s(y >> 1)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn4035(m, y, 16798879)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		aM = b9
		aX = ah
		aN = 0
		goto f
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	hX = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = hX&31 - 4
	goto b9
ca:
	switch ap {
	case 0:
		goto cu
	case 1:
		cO = ah
		goto cj
	default:
		fv = ah
		goto cn
	case 6:
	case 11:
		cM = ah
		goto cf
	}
	goto cb
cu:
	m2 = *(*float64)(unsafe.Add(a, uint32(y+12)))
	az = m2
	goto c
cc:
	m.StepsLeft = b - 1
	m3 = Fn3299(m, y)
	a = m.M
	b = m.StepsLeft
	dV = 1
	h0 = m.G1
	if h0 == dV {
		aM = ap
		aX = ah
		aN = dV
		goto f
	}
	cL = m3
	goto cd
ce:
	az = cL
	goto c
cg:
	m.StepsLeft = b - 1
	m4 = Fn6114(m, y)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		aM = ap
		aX = cM
		aN = 2
		goto f
	}
	cN = m4
	goto ch
ci:
	az = cN
	goto c
ck:
	m.StepsLeft = b - 1
	Fn4035(m, y, 16798879)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		aM = ap
		aX = cO
		aN = 3
		goto f
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	dW = 4
	m.StepsLeft = b - 1
	h9 = Fn6093(m, y, dW, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		aM = ap
		aX = fv
		aN = dW
		goto f
	}
	dX = h9
	goto cp
cq:
	m5 = *(*float64)(unsafe.Add(a, uint32(dX+12)))
	az = m5
	goto c
ac:
	dY = 0
	io = m.G1
	if io == 2 {
		goto cv
	}
	z = x
	dZ = dY
	ai = float64(0)
cw:
	iv = m.G1
	if iv == 2 {
		goto cx
	}
	aq = dY
cy:
	iC = m.G1
	if iC != 0 {
		goto cz
	}
	cc = base.B2i32(z == 0)
cA:
	iD = m.G1
	if iD == 0 {
		goto cB
	}
	cd = cc
cC:
	iF = m.G1
	d2 = 0
	if base.B2i32(iF == d2)|base.B2i32(aq == d2) != 0 {
		goto cD
	}
cE:
	iH = m.G1
	if iH == 0 {
		goto cF
	}
	d3 = cd
cG:
	iI = m.G1
	if iI == 0 {
		goto cH
	}
	ar = d3
cI:
	iK = m.G1
	if iK == 0 {
		goto cJ
	}
cK:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aq == 1) != 0 {
		goto cL
	}
	cP = ai
cM:
	iN = m.G1
	if iN == 0 {
		goto cN
	}
	cQ = cP
cO:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(aq == 2) != 0 {
		goto cP
	}
	cR = cQ
cQ:
	iQ = m.G1
	if iQ == 0 {
		goto cR
	}
	cS = cR
cS:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(aq == 3) != 0 {
		goto cT
	}
cU:
	iT = m.G1
	if iT == 0 {
		goto cV
	}
	fw = cS
cW:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(aq == 4) != 0 {
		goto cX
	}
	d6 = z
cY:
	iX = m.G1
	if iX == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i7 = m.G1
	if i7 == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = S
		q = T
		r = Q
		s = v
		o = 4
		goto a
	}
	t = aA
	goto ad
cv:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 16
	is = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(cb)))
	iu = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m6 = *(*float64)(unsafe.Add(a, uint32(cb)+8))
	z = it
	dZ = iu
	ai = m6
	goto cw
g:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aP
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = z
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aO
	*(*float64)(unsafe.Add(a, uint32(ce)+8)) = aY
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 16
	aA = float64(0)
	goto d
cx:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aq = iB
	goto cy
cz:
	cc = dZ
	goto cA
cB:
	if cc == 0 {
		goto c0
	}
c1:
	d0 = 0
	d1 = base.B2i32(z&1 == d0)
	if d1 == d0 {
		goto c2
	}
	cd = d1
	goto cC
c0:
	iE = base.B2i32(z&3 == 0)
	if z&3 == 0 {
		d3 = iE
		goto cG
	}
	goto c1
c2:
	aA = base.F64_convert_i32_s(z >> 1)
	goto d
cD:
	m.StepsLeft = b - 1
	Fn4035(m, z, 16798879)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aO = cd
		aY = ai
		aP = 0
		goto g
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	iJ = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = iJ&31 - 4
	goto cI
cJ:
	switch ar {
	case 0:
		goto c3
	case 1:
		cS = ai
		goto cS
	default:
		fw = ai
		goto cW
	case 6:
	case 11:
		cQ = ai
		goto cO
	}
	goto cK
c3:
	m7 = *(*float64)(unsafe.Add(a, uint32(z+12)))
	aA = m7
	goto d
cL:
	m.StepsLeft = b - 1
	m8 = Fn3299(m, z)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	iM = m.G1
	if iM == d4 {
		aO = ar
		aY = ai
		aP = d4
		goto g
	}
	cP = m8
	goto cM
cN:
	aA = cP
	goto d
cP:
	m.StepsLeft = b - 1
	m9 = Fn6114(m, z)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		aO = ar
		aY = cQ
		aP = 2
		goto g
	}
	cR = m9
	goto cQ
cR:
	aA = cR
	goto d
cT:
	m.StepsLeft = b - 1
	Fn4035(m, z, 16798879)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		aO = ar
		aY = cS
		aP = 3
		goto g
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	d5 = 4
	m.StepsLeft = b - 1
	iV = Fn6093(m, z, d5, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		aO = ar
		aY = fw
		aP = d5
		goto g
	}
	d6 = iV
	goto cY
cZ:
	na = *(*float64)(unsafe.Add(a, uint32(d6+12)))
	aA = na
	goto d
ae:
	bJ = S
	goto af
ag:
	d7 = 0
	ja = m.G1
	if ja == 2 {
		goto c4
	}
	A = u
	d8 = d7
	aj = float64(0)
c5:
	jh = m.G1
	if jh == 2 {
		goto c6
	}
	as = d7
c7:
	jo = m.G1
	if jo != 0 {
		goto c8
	}
	cg = base.B2i32(A == 0)
c9:
	jp = m.G1
	if jp == 0 {
		goto da
	}
	ch = cg
db:
	jr = m.G1
	eb = 0
	if base.B2i32(jr == eb)|base.B2i32(as == eb) != 0 {
		goto dc
	}
dd:
	jt = m.G1
	if jt == 0 {
		goto de
	}
	ec = ch
df:
	ju = m.G1
	if ju == 0 {
		goto dg
	}
	at = ec
dh:
	jw = m.G1
	if jw == 0 {
		goto di
	}
dj:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(as == 1) != 0 {
		goto dk
	}
	cT = aj
dl:
	jz = m.G1
	if jz == 0 {
		goto dm
	}
	cU = cT
dn:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(as == 2) != 0 {
		goto do
	}
	cV = cU
dp:
	jC = m.G1
	if jC == 0 {
		goto dq
	}
	cW = cV
dr:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(as == 3) != 0 {
		goto ds
	}
dt:
	jF = m.G1
	if jF == 0 {
		goto du
	}
	fx = cW
dv:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(as == 4) != 0 {
		goto dw
	}
	ef = A
dx:
	jJ = m.G1
	if jJ == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jT = m.G1
	if jT == 1 {
		g = I
		h = x
		i = u
		j = c
		k = ad
		l = G
		n = Y
		p = bJ
		q = t
		r = Q
		s = v
		o = 5
		goto a
	}
	N = aB
	goto ah
c4:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 16
	je = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	jg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nb = *(*float64)(unsafe.Add(a, uint32(cf)+8))
	A = jf
	d8 = jg
	aj = nb
	goto c5
h:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = aR
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = A
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = aQ
	*(*float64)(unsafe.Add(a, uint32(ci)+8)) = aZ
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 16
	aB = float64(0)
	goto e
c6:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	as = jn
	goto c7
c8:
	cg = d8
	goto c9
da:
	if cg == 0 {
		goto dz
	}
dA:
	d9 = 0
	ea = base.B2i32(A&1 == d9)
	if ea == d9 {
		goto dB
	}
	ch = ea
	goto db
dz:
	jq = base.B2i32(A&3 == 0)
	if A&3 == 0 {
		ec = jq
		goto df
	}
	goto dA
dB:
	aB = base.F64_convert_i32_s(A >> 1)
	goto e
dc:
	m.StepsLeft = b - 1
	Fn4035(m, A, 16798879)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		aQ = ch
		aZ = aj
		aR = 0
		goto h
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	jv = *(*int32)(unsafe.Add(a, uint32(A)))
	at = jv&31 - 4
	goto dh
di:
	switch at {
	case 0:
		goto dC
	case 1:
		cW = aj
		goto dr
	default:
		fx = aj
		goto dv
	case 6:
	case 11:
		cU = aj
		goto dn
	}
	goto dj
dC:
	nc = *(*float64)(unsafe.Add(a, uint32(A+12)))
	aB = nc
	goto e
dk:
	m.StepsLeft = b - 1
	nd = Fn3299(m, A)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jy = m.G1
	if jy == ed {
		aQ = at
		aZ = aj
		aR = ed
		goto h
	}
	cT = nd
	goto dl
dm:
	aB = cT
	goto e
do:
	m.StepsLeft = b - 1
	ne = Fn6114(m, A)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		aQ = at
		aZ = cU
		aR = 2
		goto h
	}
	cV = ne
	goto dp
dq:
	aB = cV
	goto e
ds:
	m.StepsLeft = b - 1
	Fn4035(m, A, 16798879)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		aQ = at
		aZ = cW
		aR = 3
		goto h
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	ee = 4
	m.StepsLeft = b - 1
	jH = Fn6093(m, A, ee, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		aQ = at
		aZ = fx
		aR = ee
		goto h
	}
	ef = jH
	goto dx
dy:
	nf = *(*float64)(unsafe.Add(a, uint32(ef+12)))
	aB = nf
	goto e
ai:
	cj = I
	goto aj
ak:
	if cj == 0 {
		goto dD
	}
	ek = u
	fI = bJ
	fJ = N
dE:
	el = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = el
	jW = *(*int32)(unsafe.Add(a, _consts[62]))
	bi = el
	aT = jW
	bj = ek
	a5 = fI
	bL = fJ
	goto al
dD:
	fy = base.F64_abs(N)
	if base.F64_eq(fy, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto dF
	}
	fz = base.F64_sub(t, v)
	fA = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(v), base.F64_abs(t)), base.F64_abs(fz)), fy), float64(2.220446049250313e-16))
	fB = float64(0.5)
	if base.F64_gt(fA, fB) != 0 {
		goto dG
	}
	cX = fA
dH:
	a0 = base.F64_div(fz, N)
	if c != 0 {
		goto dI
	}
	fF = float64(0)
	if base.F64_lt(a0, fF) != 0 {
		bh = x
		aS = u
		a4 = N
		aE = fF
		goto l
	}
	bK = base.F64_floor(base.F64_add(a0, cX))
	cZ = base.F64_add(bK, float64(1))
	a3 = base.F64_add(base.F64_mul(cZ, N), v)
	if base.F64_gt(t, v) != 0 {
		goto dJ
	}
	if base.F64_le(t, a3) != 0 {
		goto dK
	}
	fG = bK
dL:
	if base.F64_lt(t, v) != 0 {
		goto dM
	}
	fH = bK
dN:
	aC = fH
	aD = a3
i:
	bh = x
	aS = u
	a4 = aD
	aE = base.F64_add(aC, float64(1))
l:
	ej = base.F64_ne(base.F64_abs(aE), math.Float64frombits(uint64(0x7ff0000000000000)))
	if ej != 0 {
		eG = ej
		cr = bh
		cs = aS
		ct = ad
		aF = aE
		c0 = a4
		goto as
	}
	ek = aS
	fI = aE
	fJ = a4
	goto dE
dF:
	eg = base.F64_le(t, v)
	eh = base.F64_gt(N, float64(0))
	if eh != 0 {
		goto dO
	}
	ei = eg
dP:
	bh = eg
	aS = eh
	a4 = N
	aE = base.F64_convert_i32_u(ei)
	goto l
dO:
	ei = base.F64_ge(t, v)
	goto dP
dG:
	cX = fB
	goto dH
dI:
	fC = float64(0)
	if base.F64_le(a0, fC) != 0 {
		bh = x
		aS = u
		a4 = N
		aE = fC
		goto l
	}
	if base.F64_lt(a0, float64(1)) != 0 {
		goto dQ
	}
	a1 = base.F64_floor(base.F64_sub(a0, cX))
dR:
	cY = base.F64_add(a1, float64(1))
	a2 = base.F64_add(base.F64_mul(cY, N), v)
	if base.F64_gt(t, v) != 0 {
		goto dS
	}
	if base.F64_lt(t, a2) != 0 {
		goto dT
	}
	fD = a1
dU:
	if base.F64_lt(t, v) != 0 {
		goto dV
	}
	fE = a1
dW:
	aC = fE
	aD = a2
	goto i
dQ:
	a1 = float64(0)
	goto dR
dS:
	if base.F64_gt(t, a2) == 0 {
		aC = a1
		aD = a2
		goto i
	}
	aC = cY
	aD = a2
	goto i
dT:
	fD = cY
	goto dU
dV:
	fE = fD
	goto dW
dJ:
	if base.F64_ge(t, a3) == 0 {
		aC = bK
		aD = a3
		goto i
	}
	aC = cZ
	aD = a3
	goto i
dK:
	fG = cZ
	goto dL
dM:
	fH = fG
	goto dN
am:
	ck = 0
	jY = m.G1
	if jY == 2 {
		goto dX
	}
	cl = bi
	bk = aT
	bl = 4
	bm = 20
	em = ck
	en = ck
dY:
	j9 = m.G1
	if j9 == 2 {
		goto dZ
	}
	cm = ck
d0:
	kg = m.G1
	if kg == 0 {
		goto d1
	}
	bn = cl
	bo = em
	co = en
d2:
	kl = m.G1
	ep = 0
	if base.B2i32(kl == ep)|base.B2i32(cm == ep) != 0 {
		goto d3
	}
	Z = bn
d4:
	ko = m.G1
	kp = m.G1
	if kp != 0 {
		goto d5
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if Z&3 != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bp&31 != 26 {
		goto m
	}
	if bp&127002 == 53274 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp & -131078
	et = bp
	eu = er
d6:
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	ev = et
	ew = eu
	ex = base.B2i32(kr&64 == 0)
d7:
	if ex != 0 {
		goto d8
	}
	ey = 1
d9:
	if ey != 0 {
		goto ea
	}
eb:
	ku = m.G1
	if ku == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kE = m.G1
	if kE == 1 {
		g = bi
		h = aT
		i = bj
		j = c
		k = ad
		l = G
		n = Y
		p = a5
		q = t
		r = bL
		s = v
		o = 6
		goto a
	}
	J = eE
	goto an
dX:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 24
	j2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(au)))
	j4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	j7 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cl = j3
	bk = j8
	bl = j4
	bm = j5
	em = j6
	en = j7
	goto dY
v:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = eD
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eA
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = co
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 24
	eE = 0
	goto u
dZ:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	cm = kf
	goto d0
d1:
	kh = m.G0
	cn = kh - 16
	m.G0 = cn
	eo = 12
	ki = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki+eo)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj+328)))
	bn = kk
	bo = cn
	co = cn + eo
	goto d2
d3:
	eq = 1
	m.StepsLeft = b - 1
	km = Fn4459(m, bn, bk, bl, eq, bm, co)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == eq {
		eA = bn
		eB = bl
		eC = bm
		eD = 0
		goto v
	}
	Z = km
	goto d4
d5:
	ev = bl
	ew = bm
	ex = bk
	goto d7
m:
	bq = int32(uint32(er-12) >> 2)
	cp = 127
	kq = base.B2i32(uint32(bq) < uint32(cp))
	if uint32(bq) < uint32(cp) {
		goto ed
	}
	es = cp
ee:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = es<<19 | 1610612736
	et = kq
	eu = bq
	goto d6
ed:
	es = bq
	goto ee
d8:
	ey = ko
	goto d9
ea:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(cm == 1) != 0 {
		goto ef
	}
eg:
	goto eb
ef:
	m.StepsLeft = b - 1
	Fn4460(m, Z)
	a = m.M
	b = m.StepsLeft
	ez = 1
	kt = m.G1
	if kt == ez {
		eA = Z
		eB = ev
		eC = ew
		eD = ez
		goto v
	}
	goto eg
ec:
	m.G0 = bo + 16
	eE = Z
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(J+12))) = a5
	if J == 0 {
		f = J
		goto b
	}
	if J&3 != 0 {
		f = J
		goto b
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	eF = kG & 8
	if eF != 0 {
		f = J
		goto b
	}
	cq = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8430(m, J)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		g = cq
		h = aT
		i = bj
		j = c
		k = J
		l = G
		n = Y
		p = a5
		q = t
		r = bL
		s = v
		o = 7
		goto a
	}
	goto ar
at:
	eH = 0
	eI = base.B2i32(base.F64_lt(aF, float64(1.073741824e+09)) == eH)
	if eI != eH {
		cu = eI
		goto au
	}
	eJ = 1
	f = base.I32_trunc_sat_f64_s(aF)<<(uint(eJ)%32) | eJ
	goto b
av:
	eK = 0
	kM = m.G1
	if kM == 2 {
		goto eh
	}
	c1 = aF
	cv = eK
ei:
	kS = m.G1
	if kS == 2 {
		goto ej
	}
	cw = eK
ek:
	kZ = m.G1
	eM = 0
	if base.B2i32(kZ == eM)|base.B2i32(cw == eM) != 0 {
		goto el
	}
	br = cv
em:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(cw == 1) != 0 {
		goto en
	}
	eO = br
eo:
	k5 = m.G1
	if k5 == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lf = m.G1
	if lf == 1 {
		g = cu
		h = cr
		i = cs
		j = c
		k = ct
		l = G
		n = Y
		p = aF
		q = t
		r = c0
		s = v
		o = 8
		goto a
	}
	cx = eS
	goto aw
eh:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 12
	kQ = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(kQ)))
	ng = *(*float64)(unsafe.Add(a, uint32(eL)))
	kR = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	c1 = ng
	cv = kR
	goto ei
x:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eQ
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*float64)(unsafe.Add(a, uint32(eR))) = c1
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = eP
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	eS = 0
	goto w
ej:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	cw = kY
	goto ek
el:
	m.StepsLeft = b - 1
	k0 = Fn3298(m, c1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eP = cv
		eQ = 0
		goto x
	}
	br = k0
	goto em
en:
	m.StepsLeft = b - 1
	k3 = Fn3266(m, br)
	a = m.M
	b = m.StepsLeft
	eN = 1
	k4 = m.G1
	if k4 == eN {
		eP = br
		eQ = eN
		goto x
	}
	eO = k3
	goto eo
ep:
	eS = eO
	goto w
ax:
	ae = 1
	af = 62
	goto ay
az:
	eT = 1
	m.StepsLeft = b - 1
	lj = Fn5884(m, w, eT, 135)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == eT {
		g = aa
		h = ab
		i = w
		j = c
		k = ae
		l = G
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 9
		goto a
	}
	bt = lj
	goto aA
aB:
	eU = 1
	m.StepsLeft = b - 1
	lm = Fn3262(m, bt, w, eU)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == eU {
		g = aa
		h = ab
		i = w
		j = c
		k = ae
		l = bt
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 10
		goto a
	}
	cy = lm
	goto aC
aD:
	aU = cy
	goto aE
aF:
	switch aU {
	case 0:
		fg = aa
		fh = ab
		fi = ae
		goto aN
	case 1:
	default:
		O = aa
		P = ab
		bC = ae
		R = af
		goto aQ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = eV
	lq = *(*int32)(unsafe.Add(a, _consts[62]))
	bu = eV
	aV = lq
	goto aG
aH:
	cz = 0
	ls = m.G1
	if ls == 2 {
		goto eq
	}
	cA = bu
	bv = aV
	bw = 4
	bx = 20
	eW = cz
	eX = cz
er:
	lD = m.G1
	if lD == 2 {
		goto es
	}
	cB = cz
et:
	lK = m.G1
	if lK == 0 {
		goto eu
	}
	by = cA
	bz = eW
	cD = eX
ev:
	lP = m.G1
	eZ = 0
	if base.B2i32(lP == eZ)|base.B2i32(cB == eZ) != 0 {
		goto ew
	}
	ac = by
ex:
	lS = m.G1
	lT = m.G1
	if lT != 0 {
		goto ey
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if ac&3 != 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bA&31 != 26 {
		goto n
	}
	if bA&127002 == 53274 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA & -131078
	e3 = bA
	e4 = e1
ez:
	lV = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	e5 = e3
	e6 = e4
	e7 = base.B2i32(lV&64 == 0)
eA:
	if e7 != 0 {
		goto eB
	}
	e8 = 1
eC:
	if e8 != 0 {
		goto eD
	}
eE:
	lY = m.G1
	if lY == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mc = m.G1
	if mc == 1 {
		g = bu
		h = aV
		i = w
		j = c
		k = ae
		l = aU
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 11
		goto a
	}
	K = fe
	goto aI
eq:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 24
	lw = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(aw)))
	ly = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	lC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cA = lx
	bv = lC
	bw = ly
	bx = lz
	eW = lA
	eX = lB
	goto er
z:
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fd
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 4
	l8 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cD
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 24
	fe = 0
	goto y
es:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cB = lJ
	goto et
eu:
	lL = m.G0
	cC = lL - 16
	m.G0 = cC
	eY = 12
	lM = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM+eY)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN+328)))
	by = lO
	bz = cC
	cD = cC + eY
	goto ev
ew:
	e0 = 1
	m.StepsLeft = b - 1
	lQ = Fn4459(m, by, bv, bw, e0, bx, cD)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == e0 {
		fa = by
		fb = bw
		fc = bx
		fd = 0
		goto z
	}
	ac = lQ
	goto ex
ey:
	e5 = bw
	e6 = bx
	e7 = bv
	goto eA
n:
	bB = int32(uint32(e1-12) >> 2)
	cE = 127
	lU = base.B2i32(uint32(bB) < uint32(cE))
	if uint32(bB) < uint32(cE) {
		goto eG
	}
	e2 = cE
eH:
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = e2<<19 | 1610612736
	e3 = lU
	e4 = bB
	goto ez
eG:
	e2 = bB
	goto eH
eB:
	e8 = lS
	goto eC
eD:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(cB == 1) != 0 {
		goto eI
	}
eJ:
	goto eE
eI:
	m.StepsLeft = b - 1
	Fn4460(m, ac)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	lX = m.G1
	if lX == e9 {
		fa = ac
		fb = e5
		fc = e6
		fd = e9
		goto z
	}
	goto eJ
eF:
	m.G0 = bz + 16
	fe = ac
	goto y
aJ:
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 9218868437227405312
	if K == 0 {
		f = K
		goto b
	}
	if K&3 != 0 {
		f = K
		goto b
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ff = me & 8
	if ff != 0 {
		f = K
		goto b
	}
	cF = ff
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8430(m, K)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		g = cF
		h = aV
		i = w
		j = c
		k = K
		l = aU
		n = af
		p = B
		q = C
		r = D
		s = E
		o = 12
		goto a
	}
	goto aM
aO:
	fj = af
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = P
	bD = e + 96
	goto aS
aT:
	fk = 1
	m.StepsLeft = b - 1
	ml = Fn8624(m, O, R, fk, bD)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fk {
		g = O
		h = P
		i = w
		j = c
		k = bC
		l = bD
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 13
		goto a
	}
	cG = ml
	goto aU
aV:
	fl = cG & -3
	if fl != 0 {
		f = bC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = O
	bE = e + 80
	cH = fl
	goto aW
aX:
	fm = 1
	m.StepsLeft = b - 1
	mp = Fn8624(m, P, 45, fm, bE)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == fm {
		g = O
		h = P
		i = w
		j = c
		k = bE
		l = cH
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 14
		goto a
	}
	bF = mp
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	ag = e - -64
	goto a0
a1:
	fn = 1
	m.StepsLeft = b - 1
	mt = Fn8624(m, bF, 3697, fn, ag)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == fn {
		g = O
		h = P
		i = w
		j = c
		k = bF
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 15
		goto a
	}
	V = mt
	goto a2
a3:
	ay = c
	goto a4
a5:
	if ay != 0 {
		fr = O
		fs = w
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = w
	bG = e + 48
	goto a6
a7:
	fo = 1
	m.StepsLeft = b - 1
	my = Fn8624(m, V, 42, fo, bG)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == fo {
		g = O
		h = P
		i = bG
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 16
		goto a
	}
	cI = my
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cI
	aW = e + 32
	goto ba
bb:
	fp = 1
	m.StepsLeft = b - 1
	mC = Fn8624(m, O, 43, fp, aW)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == fp {
		g = O
		h = P
		i = aW
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 17
		goto a
	}
	cJ = mC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cJ
	bH = e + 16
	goto be
bf:
	fq = 1
	m.StepsLeft = b - 1
	mG = Fn8624(m, P, R, fq, bH)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == fq {
		g = bH
		h = P
		i = aW
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 18
		goto a
	}
	cK = mG
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto bj
bk:
	ft = 1
	m.StepsLeft = b - 1
	mL = Fn8624(m, V, 43, ft, e)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == ft {
		g = fr
		h = P
		i = fs
		j = ay
		k = V
		l = ag
		n = R
		p = B
		q = C
		r = D
		s = E
		o = 19
		goto a
	}
	fu = mL
	goto bl
bm:
	m.G0 = e + 112
	m.StepsLeft = b
	return f
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fm, fn, fo, fp, fq, R, fr, fs, ft, fu, fv, fw, k, bO, i int32
	var de, bP, df, fx, fy, fz, fA, fB, fC, fD, J, fE, dg, aO, ai, aj int32
	var d, fF, dh, bQ, fG, fH, fI, fJ, fK, aP, fL, fM, fN, fO, aQ, ak int32
	var bR, bS, fP, fQ, fR, fS, fT, fU, fV, al, fW, di, fX, fY, E, fZ int32
	var f0, bT, am, f1, f2, f3, aR, f4, dj, f5, f6, an, f7, f8, f9, bU int32
	var ga, dk, gb, gc, gd, ge, aS, aT, aU, aV, gf, gg, gh, gi, gj, gk int32
	var aW, gl, gm, gn, dl, gp, S, gq, gr, gs, aX, gt, bV, gu, gv, gw int32
	var gx, gy, bW, gz, gA, gB, bX, dm, bY, gC, gD, gE, gF, gG, gH, gI int32
	var ao, gJ, gK, ap, aY, bZ, gL, dn, do, gM, gN, aq, gO, ar, gP, b0 int32
	var b1, gQ, dp, gR, gS, K, gT, gU, gV, gW, gX, as, gY, gZ, g0, dq int32
	var g1, aZ, a0, a1, g2, g3, g4, g5, g6, g7, b2, g8, g9, ha, dr, ds int32
	var hb, b3, hc, dt, T, hd, a2, he, du, hf, hg, at, hh, dv, hi, b4 int32
	var hj, dw, hk, dx, hl, a3, F, hm, dy, hn, ho, a4, hp, au, hq, hr int32
	var a5, hs, ht, hu, hv, hw, hx, l, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, dz, p, dA, dB, dC, c, dD, e, dE, b5, q, dF int32
	var hK, hL, hM, hN, hO, hP, hQ, n, hR, hS, a6, B, av, b6, dG, a7 int32
	var hT, dH, b7, hU, b8, hV, dI, hW, hX, dJ, a8, a9, ba, dK, dL, b9 int32
	var ca, cb, cc, f, D, aw, cd, ce, hY, bb, dM, hZ, h0, h1, dN, dO int32
	var dP, dQ, ax, r, g, h2, dR, bc, h3, dS, ay, h4, h5, h6, h7, h8 int32
	var L, h9, ia, ib, ic, id, ie, ig, cf, az, cg, dT, dU, bd, be, ih int32
	var ii, ij, ik, il, im, in, bf, io, ip, dV, bg, bh, iq, ir, bi, is int32
	var dW, dX, it, iu, aA, iv, dY, bj, iw, dZ, ix, d0, iy, U, iz, d1 int32
	var iA, d2, ch, ci, iB, iC, iD, cj, iE, ck, cl, cm, cn, co, iF, iG int32
	var iH, iI, iJ, iK, N, iL, iM, iN, d3, iO, d4, O, d5, iP, d6, bk int32
	var C, iQ, d7, iR, iS, iT, iU, iV, d8, iW, iX, cp, cq, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, d9, ea, i6, i7, bl, i8, eb, i9, ja, V, jb int32
	var jc, jd, je, jf, jg, jh, ec, ji, jj, jk, ed, ee, jl, aB, jm, bm int32
	var jn, jo, jp, aC, jq, jr, js, jt, ju, jv, W, jw, jx, jy, jz, jA int32
	var jB, bn, cr, cs, ct, cu, cv, jC, jD, jE, jF, jG, jH, jI, jJ, ef int32
	var cw, jK, jL, eg, jM, jN, jO, jP, jQ, jR, jS, X, jT, jU, jV, eh int32
	var jW, cx, jX, aD, bo, jY, ei, jZ, j0, j1, j2, j3, cy, j4, j5, j6 int32
	var bp, P, ej, j7, j8, j9, ka, kb, kc, kd, bq, ke, kf, cz, j, kg int32
	var ek, cA, kh, el, ki, kj, br, kk, kl, km, bs, kn, ko, em, kp, cB int32
	var kq, bt, cC, kr, ks, kt, en, ku, cD, cE, cF, kv, kw, kx, ky, kz int32
	var kA, cG, kB, kC, kD, eo, kE, Y, kF, aE, kG, kH, kI, kJ, kK, G int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, aF, cH, bu, cI, cJ, cK, cL, cM int32
	var kT, kU, kV, kW, kX, kY, kZ, aG, k0, ep, k1, k2, cN, k3, eq, k4 int32
	var aH, Z, aI, k5, k6, er, bv, k7, k8, es, k9, bw, la, lb, lc, cO int32
	var ld, cP, le, lf, et, lg, bx, by, bz, bA, lh, li, lj, lk, ll, lm int32
	var H, ln, lo, lp, eu, lq, ev, aJ, ew, bB, lr, ex, bC, ls, ey, ez int32
	var eA, lt, cQ, lu, lv, lw, lx, bD, Q, ly, lz, lA, I, lB, cR, aK int32
	var bE, lC, cS, cT, lD, lE, cU, lF, eB, eC, eD, eE, aL, cV, aM, lG int32
	var lH, lI, lJ, eF, lK, lL, eG, cW, bF, bG, bH, lM, lN, bI, lO, lP int32
	var lQ, eH, lR, lS, eI, cX, eJ, eK, eL, eM, eN, eO, eP, lT, eQ, cY int32
	var eR, eS, eT, eU, eV, eW, lU, eX, lV, lW, lX, lY, lZ, eY, l3, l4 int32
	var cZ, eZ, l5, l6, l7, l8, l9, ma, mb, e0, mc, md, bJ, me, c0, c1 int32
	var mf, e1, mg, mh, mi, mj, mk, ml, mm, mn, e2, mo, mp, mq, mr, ms int32
	var s, t, u, v, w, x, y, z, A, mt, mu, mv, mw, mx, my, o int32
	var mz, mA, mB, e3, mC, e4, mD, mE, e5, mF, c2, mG, e6, mH, e7, mI int32
	var e8, e9, fa, bK, bL, mJ, bM, mK, c3, c4, mL, mM, c5, mN, c6, fb int32
	var fc, fd, aN, fe, mO, mP, ff, c7, mQ, mR, mS, mT, mU, mV, c8, mW int32
	var mX, mY, bN, c9, da, mZ, m0, m1, m2, m3, m4, m5, db, m6, fg, m7 int32
	var m8, dc, m9, fh, na, nb, fi, fj, nc, nd, ne, nf, ng, nh, dd, ni int32
	var nj, nk, nl, nm, aa, ab, ac, ad, ae, af, ag, nn, no, np, nq, nr int32
	var ns, ah, nt, nu, nv int32
	var fk, fl int64
	_, _ = lb, lP
	h = 0
	fm = m.G1
	if fm == 2 {
		goto C
	}
	k = l0
	bO = l1
	i = l2
	de = h
	bP = h
	df = h
D:
	fx = m.G1
	if fx == 2 {
		goto E
	}
	J = h
F:
	fE = m.G1
	if fE == 0 {
		goto G
	}
	ai = bO
	aj = de
	d = df
H:
	fF = m.G1
	dh = 0
	if base.B2i32(fF == dh)|base.B2i32(J == dh) != 0 {
		goto I
	}
	S = bP
J:
	gq = m.G1
	if gq == 0 {
		goto K
	}
L:
	gr = m.G1
	if gr == 0 {
		goto M
	}
	aX = ai
N:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(J == 1) != 0 {
		goto O
	}
	b3 = S
P:
	hc = m.G1
	if hc == 0 {
		goto Q
	}
R:
	dt = aX
	T = b3
S:
	hd = m.G1
	if hd != 0 {
		goto T
	}
	a2 = base.B2i32(4294967152 <= uint32(T-4048))
U:
	he = m.G1
	if he == 0 {
		goto V
	}
	a3 = a2
	F = aj
W:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(J == 2) != 0 {
		goto X
	}
	a4 = a3
Y:
	hp = m.G1
	if hp != 0 {
		goto Z
	}
	au = base.B2i32(a4 == 0)
aa:
	hq = m.G1
	if hq == 0 {
		goto ab
	}
	a5 = a4
ac:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(J == 3) != 0 {
		goto ad
	}
	e4 = a5
ae:
	mD = m.G1
	if mD != 0 {
		goto af
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if mE == 3 {
		goto ag
	}
	e6 = F
ah:
	mH = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	e7 = mH + 4
	mI = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = e7
	e9 = mI
ai:
	fa = e8
	bK = e4
	bL = e9
aj:
	mJ = m.G1
	if mJ == 0 {
		goto ak
	}
	bM = fa
al:
	mK = m.G1
	if mK == 0 {
		goto am
	}
	c4 = bM
an:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(J == 4) != 0 {
		goto ao
	}
ap:
	c5 = c4
j:
	mN = m.G1
	if mN == 0 {
		goto aq
	}
	c6 = c5
	fb = bK
	fc = i
	fd = bL
	aN = au
	fe = d
ar:
	mO = m.G1
	if mO == 0 {
		goto as
	}
	c7 = fb
at:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(J == 5) != 0 {
		goto au
	}
av:
	nm = m.G1
	if nm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 24
	fq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	fs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(R)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k = fr
	bO = fw
	i = fs
	de = ft
	bP = fv
	df = fu
	goto D
b:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = ag
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aa
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ae
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 24
	m.StepsLeft = b
	return 0
E:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	J = fD
	goto F
G:
	dg = m.G0
	aO = dg - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bO
	ai = aO + 12
	aj = dg
	d = aO
	goto H
I:
	bQ = 0
	fG = m.G1
	if fG == 2 {
		goto ax
	}
	aQ = k
	ak = ai
	bR = bQ
	bS = bQ
ay:
	fP = m.G1
	if fP == 2 {
		goto az
	}
	al = bQ
aA:
	fW = m.G1
	di = 0
	if base.B2i32(fW == di)|base.B2i32(al == di) != 0 {
		goto aB
	}
	E = bR
aC:
	fZ = m.G1
	if fZ == 0 {
		goto aD
	}
	bT = ak
	am = bS
aE:
	f1 = m.G1
	if f1 == 0 {
		goto aF
	}
	aR = bT
aG:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(al == 1) != 0 {
		goto aH
	}
aI:
	f6 = m.G1
	if f6 == 0 {
		goto aJ
	}
	an = aR
aK:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(al == 2) != 0 {
		goto aL
	}
	bU = am
aM:
	ga = m.G1
	if bU != 0 {
		goto aN
	}
	dk = 1
aO:
	if dk == 0 {
		goto k
	}
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(al == 3) != 0 {
		goto aP
	}
aQ:
	gd = m.G1
	if gd == 0 {
		goto aR
	}
k:
	ge = m.G1
	if ge == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gp = m.G1
	if gp == 1 {
		aa = k
		ab = ai
		ac = i
		ad = aj
		ae = bP
		af = d
		ag = 0
		goto b
	}
	S = dl
	goto J
ax:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 16
	fK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(aP)))
	fM = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = fL
	ak = fO
	bR = fM
	bS = fN
	goto ay
c:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aV
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aU
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	dl = 0
	goto l
az:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	al = fV
	goto aA
aB:
	m.StepsLeft = b - 1
	fX = Fn7956(m, ak)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aS = ak
		aT = bR
		aU = bS
		aV = 0
		goto c
	}
	E = fX
	goto aC
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = f0
	am = base.B2i32(E == 0)
	goto aE
aF:
	if am != 0 {
		an = bT
		goto aK
	}
	m.StepsLeft = b - 1
	f2 = Fn7953(m, E)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	f3 = Fn4009(m, E)
	a = m.M
	b = m.StepsLeft
	aR = f3
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6162(m, 16819967, aQ, aR)
	a = m.M
	b = m.StepsLeft
	dj = 1
	f5 = m.G1
	if f5 == dj {
		aS = aR
		aT = E
		aU = am
		aV = dj
		goto c
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	f8 = Fn7966(m, an)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		aS = an
		aT = E
		aU = am
		aV = 2
		goto c
	}
	bU = f8
	goto aM
aN:
	dk = ga
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn6162(m, 16819967, aQ, an)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aS = an
		aT = E
		aU = bU
		aV = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dl = E
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	goto L
M:
	if S != 0 {
		dt = ai
		T = S
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = gs
	goto N
O:
	bV = 0
	gu = m.G1
	if gu == 2 {
		goto aT
	}
	bX = aX
	dm = bV
	bY = bV
aU:
	gC = m.G1
	if gC == 2 {
		goto aV
	}
	ao = bV
aW:
	gJ = m.G1
	if gJ == 0 {
		goto aX
	}
	aY = bX
	bZ = dm
aY:
	gL = m.G1
	dn = 0
	if base.B2i32(gL == dn)|base.B2i32(ao == dn) != 0 {
		goto aZ
	}
	aq = aY
a0:
	gO = m.G1
	if gO != 0 {
		goto a1
	}
	ar = base.B2i32(aq&1 == 0)
a2:
	gP = m.G1
	if gP == 0 {
		goto a3
	}
	b1 = aq
a4:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(ao == 1) != 0 {
		goto a5
	}
a6:
	gS = m.G1
	if gS == 0 {
		goto a7
	}
	K = b1
a8:
	gT = m.G1
	if gT == 0 {
		goto a9
	}
ba:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(ao == 2) != 0 {
		goto bb
	}
bc:
	gX = m.G1
	if gX == 0 {
		goto bd
	}
	as = K
m:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ao == 3) != 0 {
		goto be
	}
	dq = as
bf:
	g1 = m.G1
	if g1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ds = 1
	hb = m.G1
	if hb == ds {
		aa = k
		ab = aX
		ac = i
		ad = aj
		ae = S
		af = d
		ag = ds
		goto b
	}
	b3 = dr
	goto P
aT:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bW)))
	gA = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = gz
	dm = gB
	bY = gA
	goto aU
d:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = a1
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = a0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	dr = 0
	goto n
aV:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	ao = gI
	goto aW
aX:
	gK = m.G0
	ap = gK - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	aY = ap + 8 | 1
	bZ = ap
	goto aY
aZ:
	do = 0
	m.StepsLeft = b - 1
	gM = Fn7512(m, 18690632, aY, do)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aZ = aY
		a0 = bY
		a1 = do
		goto d
	}
	aq = gM
	goto a0
a1:
	ar = bY
	goto a2
a3:
	if ar != 0 {
		K = aq
		goto a8
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aq&-2)))
	if b0&255 == 14 {
		as = b0
		goto m
	}
	b1 = b0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gR = m.G1
	if gR == dp {
		aZ = b1
		a0 = ar
		a1 = dp
		goto d
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if K == 0 {
		goto o
	}
	if K&2 != 0 {
		goto o
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)))
	if gU&31 == 20 {
		as = K
		goto m
	}
o:
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4012(m, 16846957, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aZ = K
		a0 = ar
		a1 = 2
		goto d
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	gZ = Fn7931(m, as)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aZ = as
		a0 = ar
		a1 = 3
		goto d
	}
	dq = gZ
	goto bf
bg:
	m.G0 = bZ + 16
	dr = dq
	goto n
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b3
	goto R
T:
	a2 = dt
	goto U
V:
	if a2 != 0 {
		c6 = k
		fb = a2
		fc = i
		fd = aj
		aN = T
		fe = d
		goto ar
	}
	du = k + 20
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if hf&1 == 0 {
		goto bh
	}
	at = du
bi:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if hh == 3 {
		goto bj
	}
	dw = at
bk:
	hk = *(*int32)(unsafe.Add(a, uint32(dw+8)))
	dx = 4
	hl = *(*int32)(unsafe.Add(a, uint32(hk+dx)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hl
	a3 = d + dx
	F = at
	goto W
bh:
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	at = hg
	goto bi
bj:
	dv = at
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(hi+20)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hj == 3 {
		dv = b4
		goto bl
	}
	dw = b4
	goto bk
X:
	dy = 1
	m.StepsLeft = b - 1
	hn = Fn6527(m, a3, T, dy)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == dy {
		aa = k
		ab = a3
		ac = i
		ad = F
		ae = T
		af = d
		ag = 2
		goto b
	}
	a4 = hn
	goto Y
Z:
	au = T
	goto aa
ab:
	if au != 0 {
		a5 = d + 8
		goto ac
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = k
	bK = a4
	bL = hr
	goto aj
ad:
	ht = m.G1
	if ht == 2 {
		goto bm
	}
	dz = h
	p = 1
	dA = h
	dB = h
	dC = h
	c = F
	dD = h
	e = k
	dE = h
	b5 = h
	q = a5
	dF = h
bn:
	hK = m.G1
	if hK == 2 {
		goto bo
	}
	n = h
bp:
	hR = m.G1
	if hR == 0 {
		goto bq
	}
	b9 = 0
	ca = dz
	cb = dA
	cc = dB
	f = dC
	D = dD
	aw = dE
	cd = b5
	ce = dF
br:
	hY = m.G1
	if hY == 0 {
		goto bs
	}
	dQ = b9
	ax = ca
	r = cb
	g = cd
bt:
	h2 = m.G1
	if h2 == 0 {
		goto bu
	}
	bc = aw
bv:
	h3 = m.G1
	dS = 0
	if base.B2i32(h3 == dS)|base.B2i32(n == dS) != 0 {
		goto bw
	}
	d4 = ax
bx:
	O = d4
	d5 = bc
by:
	iP = m.G1
	if iP == 0 {
		goto bz
	}
	bk = p
	C = d5
bA:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(n == 1) != 0 {
		goto bB
	}
	aB = O
bC:
	jm = m.G1
	if jm != 0 {
		goto bD
	}
	bm = base.B2i32(r == 0)
bE:
	jn = m.G1
	if jn == 0 {
		goto bF
	}
	aC = bm
bG:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(n == 2) != 0 {
		goto bH
	}
	cx = aB
bI:
	jX = m.G1
	if jX == 0 {
		aJ = cx
		ew = aC
		bB = r
		goto bJ
	}
	aD = cx
	bo = aC
bK:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(n == 3) != 0 {
		goto bL
	}
	Y = r
bM:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(n == 4) != 0 {
		goto bN
	}
	ev = aD
bO:
	aJ = ev
	ew = bo
	bB = Y
bJ:
	lr = m.G1
	if lr == 0 {
		goto bP
	}
	cQ = ew
bQ:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(n == 5) != 0 {
		goto bR
	}
bS:
	lw = m.G1
	if lw == 0 {
		goto bT
	}
	bD = cQ
	Q = q
bU:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(n == 6) != 0 {
		goto bV
	}
	I = bB
bW:
	lB = m.G1
	if lB == 0 {
		goto bX
	}
	aK = aJ
	bE = bD
bY:
	lC = m.G1
	if lC == 0 {
		goto bZ
	}
	cT = bE
b0:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(n == 7) != 0 {
		goto b1
	}
b2:
	cU = cT
p:
	lF = m.G1
	if lF == 0 {
		goto b3
	}
	aL = aK
	cV = cU
	aM = c
b4:
	lG = m.G1
	if lG == 0 {
		goto b5
	}
b6:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(n == 8) != 0 {
		goto b7
	}
f:
	lJ = m.G1
	if lJ == 0 {
		goto b8
	}
	cW = aL
	bF = cV
	bG = e
	bH = C
b9:
	lM = m.G1
	if lM == 0 {
		goto ca
	}
	bI = bG
cb:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(n == 9) != 0 {
		goto cc
	}
cd:
	eH = bI
ce:
	lR = m.G1
	if lR == 0 {
		goto cf
	}
	eI = cW
cg:
	cX = eI
	eJ = bF
	eK = I
	eL = aM
	eM = eH
	eN = bH
	eO = g
	eP = Q
ch:
	lT = m.G1
	if lT == 0 {
		goto ci
	}
	eQ = cX
	cY = eJ
	eR = eK
	eS = eL
	eT = eM
	eU = eN
	eV = eO
	eW = eP
cj:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(n == 10) != 0 {
		goto ck
	}
cl:
	ms = m.G1
	if ms == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mC = m.G1
	if mC == 1 {
		aa = k
		ab = a5
		ac = i
		ad = F
		ae = au
		af = d
		ag = 3
		goto b
	}
	e4 = e3
	goto ae
bm:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 48
	hx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(l)))
	hz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(l)+32))
	hH = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(l)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dz = hC
	p = hA
	dA = hD
	dB = hJ
	dC = hE
	c = hz
	dD = hF
	e = hy
	dE = hG
	b5 = hH
	q = hB
	dF = hI
	goto bn
a:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = A
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cc
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 48
	e3 = 0
	goto q
bo:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	n = hQ
	goto bp
bq:
	hS = m.G0
	a6 = hS - 48
	m.G0 = a6
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = 0
	dG = base.B2i32(B&3 == b6) & base.B2i32(B != b6)
	if dG&base.B2i32(av&31 == 5) == b6 {
		goto cn
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if hX != 0 {
		goto co
	}
	dJ = B
cp:
	a8 = b5
	a9 = B
	ba = dJ
g:
	dK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dK
	dL = 0
	b9 = base.B2i32(p < dL)
	ca = dL
	cb = av
	cc = ba
	f = a6
	D = dK
	aw = a6
	cd = a8
	ce = a9
	goto br
cn:
	a7 = av & 8192
	if a7 != 0 {
		goto cq
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dH = hT
cr:
	b7 = *(*int32)(unsafe.Add(a, uint32(dH)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if hU != 0 {
		a8 = a7
		a9 = b7
		ba = 2
		goto g
	}
	if dG != 0 {
		goto cs
	}
	b8 = a7
ct:
	if b8 != 0 {
		goto cu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(B+20)))
	dI = hV
cv:
	hW = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	a8 = b8
	a9 = b7
	ba = hW
	goto g
cq:
	dH = B + 12
	goto cr
cs:
	if av&31 == 5 {
		a8 = a7
		a9 = b7
		ba = B
		goto g
	}
	b8 = av & 8192
	goto ct
cu:
	dI = B + 12
	goto cv
co:
	dJ = 2
	goto cp
bs:
	if b9 != 0 {
		cX = ca
		eJ = p
		eK = cb
		eL = c
		eM = e
		eN = aw
		eO = cd
		eP = q
		goto ch
	}
	bb = c
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if dM != 3 {
		goto cx
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0+20)))
	bb = h1
	goto cw
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	dO = p << 2
	dP = dO + 4
	dQ = base.B2i32(1023 < uint32(dP))
	ax = dP
	r = dN
	g = dO
	goto bt
cy:
	dN = 0
	goto r
cx:
	switch dM - 1 {
	case 0, 1:
		goto cy
	default:
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	dN = hZ
	goto r
bu:
	if dQ != 0 {
		bc = f + 4
		goto bv
	}
	dR = aw - (ax+15)&-16
	m.G0 = dR
	O = dR
	d5 = aw
	goto by
bw:
	ay = 0
	h4 = m.G1
	if h4 == 2 {
		goto cz
	}
	cf = bc
	az = ax
	cg = 1
	dT = ay
	dU = ay
	bd = ay
	be = ay
cA:
	ih = m.G1
	if ih == 2 {
		goto cB
	}
	bf = ay
cC:
	io = m.G1
	if io == 0 {
		goto cD
	}
	bg = dT
	bh = dU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	bi = cf
cG:
	is = m.G1
	dW = 0
	if base.B2i32(is == dW)|base.B2i32(bf == dW) != 0 {
		goto cH
	}
cI:
	iu = m.G1
	if iu == 0 {
		goto cJ
	}
	aA = bi
cK:
	iv = m.G1
	if iv == 0 {
		goto cL
	}
	bj = bg
cM:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bf == 1) != 0 {
		goto cN
	}
	U = bj
cO:
	iz = m.G1
	if iz == 0 {
		goto cP
	}
	ch = bd
	ci = be
cQ:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bf == 2) != 0 {
		goto cR
	}
	cj = aA
cS:
	iE = m.G1
	if iE == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iO = m.G1
	if iO == 1 {
		s = ax
		t = p
		u = r
		v = c
		w = e
		x = bc
		y = g
		z = q
		A = 0
		goto a
	}
	d4 = d3
	goto bx
cz:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 28
	h8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ia = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(L)+16))
	id = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(L)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cf = h9
	az = ig
	cg = ia
	dT = ib
	dU = ic
	bd = id
	be = ie
	goto cA
h:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = co
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = cn
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	d3 = 0
	goto s
cB:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bf = in
	goto cC
cD:
	ip = m.G0
	dV = ip - 16
	m.G0 = dV
	bg = base.B2i32(0 <= az)
	bh = dV
	goto cE
cF:
	if bg != 0 {
		aA = cf
		goto cK
	}
	ir = *(*int32)(unsafe.Add(a, _consts[30]))
	bi = ir
	goto cG
cH:
	dX = 0
	m.StepsLeft = b - 1
	Fn3992(m, bi, 16965469, dX)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ck = bi
		cl = bg
		cm = bd
		cn = be
		co = dX
		goto h
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	dY = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dY
	bj = dY
	goto cM
cN:
	dZ = 0
	m.StepsLeft = b - 1
	ix = Fn4458(m, bj, dZ, 32794, 1610612736, dZ, 16)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	iy = m.G1
	if iy == d0 {
		ck = aA
		cl = bj
		cm = bd
		cn = be
		co = d0
		goto h
	}
	U = ix
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	d1 = U + 12
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(iA)
	d2 = U + 4
	*(*int64)(unsafe.Add(a, uint32(d2))) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = U
	ch = d1
	ci = d2
	goto cQ
cR:
	m.StepsLeft = b - 1
	iC = Fn4591(m, az)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		ck = aA
		cl = U
		cm = ch
		cn = ci
		co = 2
		goto h
	}
	cj = iC
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = az
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(cg)
	m.G0 = bh + 16
	d3 = cj
	goto s
bz:
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	d6 = base.B2i32(1073741824 <= uint32(p))
	if 1073741824 <= uint32(p) {
		eQ = O
		cY = p
		eR = r
		eS = c
		eT = e
		eU = d6
		eV = g
		eW = q
		goto cj
	}
	if p == 0 {
		goto t
	}
	if g == 0 {
		goto t
	}
	base.MemoryCopy(m, O+4, q, g)
t:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(f+12))) = fk
	*(*int64)(unsafe.Add(a, uint32(f+20))) = fk
	*(*int32)(unsafe.Add(a, uint32(f+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	bk = f + 8
	C = d6
	goto bA
bB:
	d7 = 0
	iR = m.G1
	if iR == 2 {
		goto cU
	}
	cp = bk
	cq = d7
cV:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto cW
	}
	d9 = d7
cX:
	if base.B2i32(iY == 0)|base.B2i32(d9 == 0) != 0 {
		goto cY
	}
	bl = cq
cZ:
	i8 = m.G1
	if i8 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ee = 1
	jl = m.G1
	if jl == ee {
		s = O
		t = bk
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = ee
		goto a
	}
	aB = ed
	goto bC
cU:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(d8)))
	iX = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	cp = iW
	cq = iX
	goto cV
c1:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = ea
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = cp
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = cq
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	ed = 0
	goto u
cW:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	d9 = i5
	goto cX
cY:
	ea = 0
	m.StepsLeft = b - 1
	i6 = Fn4472(m, ea, 32, 18079932)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto c1
	}
	bl = i6
	goto cZ
c0:
	eb = bl + 20
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if i9&1 == 0 {
		goto c2
	}
	V = eb
c3:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(V+21))) = fl
	jb = 15
	*(*uint8)(unsafe.Add(a, uint32(V+20))) = uint8(jb)
	*(*int64)(unsafe.Add(a, uint32(V+12))) = fl
	*(*int32)(unsafe.Add(a, uint32(V+8))) = cp
	*(*int32)(unsafe.Add(a, uint32(V+28))) = 0
	ed = bl
	goto u
c2:
	ja = *(*int32)(unsafe.Add(a, uint32(eb)))
	V = ja
	goto c3
bD:
	bm = bk
	goto bE
bF:
	if bm != 0 {
		aD = aB
		bo = bm
		goto bK
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+32)))
	aC = jp
	goto bG
bH:
	jr = m.G1
	if jr == 2 {
		goto c4
	}
	bn = aB
	cr = aC
	cs = ce
	ct = cc
	cu = r
	cv = 6
c5:
	jC = m.G1
	jD = m.G1
	if jD == 2 {
		goto c6
	}
	ef = 0
c7:
	if base.B2i32(jC == 0)|base.B2i32(ef == 0) != 0 {
		goto c8
	}
	eg = bn
c9:
	jM = m.G1
	if jM == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jW = m.G1
	if jW == 1 {
		s = aB
		t = aC
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 2
		goto a
	}
	cx = eh
	goto bI
c4:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 24
	jv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(W)))
	jx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bn = jw
	cr = jx
	cs = jy
	ct = jz
	cu = jA
	cv = jB
	goto c5
db:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cw
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = cv
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 24
	eh = 0
	goto v
c6:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	ef = jJ
	goto c7
c8:
	cw = 0
	m.StepsLeft = b - 1
	jK = Fn5655(m, bn, cr, cs, ct, cw, cu, cw, cv, 18690240, 2)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		goto db
	}
	eg = jK
	goto c9
da:
	eh = eg
	goto v
bL:
	ei = 0
	jZ = m.G1
	if jZ == 2 {
		goto dc
	}
	bp = 16940019
	P = 6
	ej = ei
dd:
	j7 = m.G1
	if j7 == 2 {
		goto de
	}
	bq = ei
df:
	ke = m.G1
	if ke == 0 {
		goto dg
	}
	j = ej
dh:
	kg = m.G1
	if kg == 0 {
		goto di
	}
	cA = bp
dj:
	kh = m.G1
	el = 0
	if base.B2i32(kh == el)|base.B2i32(bq == el) != 0 {
		goto dk
	}
dl:
	kj = m.G1
	if kj == 0 {
		goto dm
	}
	br = cA
w:
	kk = m.G1
	if kk == 0 {
		goto dn
	}
	bs = br
do:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(bq == 1) != 0 {
		goto dp
	}
	cB = bs
dq:
	kq = m.G1
	if kq == 0 {
		goto dr
	}
	bt = cB
	cC = P
ds:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(bq == 2) != 0 {
		goto dt
	}
	en = bt
du:
	ku = m.G1
	if ku == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kE = m.G1
	if kE == 1 {
		s = aD
		t = bo
		u = r
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 3
		goto a
	}
	Y = eo
	goto bM
dc:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 12
	j3 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	bp = j4
	P = j6
	ej = j5
	goto dd
i:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = cF
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = j
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 12
	eo = 0
	goto x
de:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	bq = kd
	goto df
dg:
	kf = m.G0
	cz = kf - 32
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = 1610612736
	j = cz
	goto dh
di:
	if bp != 0 {
		br = bp
		goto w
	}
	ek = 17012825
	if P == 0 {
		br = ek
		goto w
	}
	cA = ek
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn4016(m, 16908723, 755, 16820251, 16951081)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		cD = cA
		cE = P
		cF = 0
		goto i
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	kl = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = kl
	km = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(km)
	bs = j + 4
	goto do
dp:
	m.StepsLeft = b - 1
	ko = Fn7528(m, bs)
	a = m.M
	b = m.StepsLeft
	em = 1
	kp = m.G1
	if kp == em {
		cD = bs
		cE = P
		cF = em
		goto i
	}
	cB = ko
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cB
	bt = j + 4
	cC = j + 30
	goto ds
dt:
	m.StepsLeft = b - 1
	ks = Fn7512(m, 18725424, bt, cC)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		cD = bt
		cE = cC
		cF = 2
		goto i
	}
	en = ks
	goto du
dv:
	m.G0 = j + 32
	eo = en
	goto x
bN:
	aE = 0
	kG = m.G1
	if kG == 2 {
		goto dw
	}
	aF = aD
	cH = Y
	bu = Y
	cI = Y
	cJ = aE
	cK = aE
	cL = aE
	cM = aE
dx:
	kT = m.G1
	if kT == 2 {
		goto dy
	}
	aG = aE
dz:
	k0 = m.G1
	ep = 0
	if base.B2i32(k0 == ep)|base.B2i32(aG == ep) != 0 {
		goto dA
	}
	cN = cJ
dB:
	k3 = m.G1
	if k3 == 0 {
		goto dC
	}
	aH = cN
	Z = cK
	aI = cM
dD:
	k5 = m.G1
	if k5 == 0 {
		goto dE
	}
	bv = aH
dF:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(aG == 1) != 0 {
		goto dG
	}
	bw = bv
dH:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(aG == 2) != 0 {
		goto dI
	}
dJ:
	cO = bw
y:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(aG == 3) != 0 {
		goto dK
	}
	et = aF
dL:
	lg = m.G1
	if lg == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lq = m.G1
	if lq == 1 {
		s = aD
		t = bo
		u = Y
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 4
		goto a
	}
	ev = eu
	goto bO
dw:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 32
	kK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(G)))
	kM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aF = kL
	cH = kS
	bu = kM
	cI = kN
	cJ = kP
	cK = kQ
	cL = kO
	cM = kR
	goto dx
e:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = bA
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = bz
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 32
	eu = 0
	goto z
dy:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aG = kZ
	goto dz
dA:
	m.StepsLeft = b - 1
	k1 = Fn7264(m, aF)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		bx = cJ
		by = cK
		bz = cM
		bA = 0
		goto e
	}
	cN = k1
	goto dB
dC:
	eq = *(*int32)(unsafe.Add(a, uint32(cN+16)))
	m.StepsLeft = b - 1
	k4 = Fn8124(m)
	a = m.M
	b = m.StepsLeft
	aH = eq
	Z = k4
	aI = base.B2i32(eq < 0)
	goto dD
dE:
	if aI != 0 {
		cO = aH
		goto y
	}
	if Z&-3 == 0 {
		cO = aH
		goto y
	}
	m.StepsLeft = b - 1
	k6 = Fn8191(m)
	a = m.M
	b = m.StepsLeft
	if k6&8 != 0 {
		goto dN
	}
	er = aH
dO:
	bv = er
	goto dF
dN:
	er = 0
	goto dO
dG:
	m.StepsLeft = b - 1
	k8 = Fn8192(m, bv)
	a = m.M
	b = m.StepsLeft
	es = 1
	k9 = m.G1
	if k9 == es {
		bx = bv
		by = Z
		bz = aI
		bA = es
		goto e
	}
	bw = k8
	goto dH
dI:
	m.StepsLeft = b - 1
	lb = Fn4774(m, Z, bu, bw)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		bx = bw
		by = Z
		bz = aI
		bA = 2
		goto e
	}
	goto dJ
dK:
	cP = 0
	m.StepsLeft = b - 1
	le = Fn5655(m, aF, cH, bu, cI, cP, cL, cP, cP, 18690240, 2)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		bx = cO
		by = Z
		bz = aI
		bA = 3
		goto e
	}
	et = le
	goto dL
dM:
	eu = et
	goto z
bP:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ex
	bC = f + 4
	ls = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ls == ex {
		goto A
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bC)))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = ez
	if ey == ez {
		goto A
	}
	eA = ey + 4
	lt = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, lt)
	a = m.M
	b = m.StepsLeft
A:
	cQ = bC
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn8791(m, D, aJ, 0, c)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		s = aJ
		t = cQ
		u = bB
		v = c
		w = e
		x = C
		y = g
		z = q
		A = 5
		goto a
	}
	goto bS
bT:
	lx = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bD = lx
	Q = c + 12
	goto bU
bV:
	m.StepsLeft = b - 1
	lz = Fn8792(m, D, bD, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		s = aJ
		t = bD
		u = bB
		v = c
		w = e
		x = C
		y = g
		z = Q
		A = 6
		goto a
	}
	I = lz
	goto bW
bX:
	cR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	aK = cR
	bE = base.B2i32(cR == 0)
	goto bY
bZ:
	if bE != 0 {
		cU = bE
		goto p
	}
	cS = aK & 3
	if cS != 0 {
		cU = cS
		goto p
	}
	cT = cS
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4466(m, e, aK)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		s = aK
		t = cT
		u = I
		v = c
		w = e
		x = C
		y = g
		z = Q
		A = 7
		goto a
	}
	goto b2
b3:
	eB = 8
	eC = c + eB
	eD = *(*int32)(unsafe.Add(a, uint32(I+eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(eD+4)))
	aL = eE
	cV = eC
	aM = base.B2i32(eE == 0)
	goto b4
b5:
	if aM != 0 {
		goto f
	}
	if aL&3 != 0 {
		goto f
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4466(m, e, aL)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		s = aL
		t = cV
		u = I
		v = aM
		w = e
		x = C
		y = g
		z = Q
		A = 8
		goto a
	}
	goto f
b8:
	eF = D + 8
	lK = *(*int32)(unsafe.Add(a, uint32(eF)))
	lL = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(D+20)))
	cW = eG
	bF = eF
	bG = base.B2i32(lL&(eG^-1) == 0)
	bH = lK
	goto b9
ca:
	if bG != 0 {
		eH = bG
		goto ce
	}
	lN = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bI = lN
	goto cb
cc:
	m.StepsLeft = b - 1
	lP = Fn8012(m, bI, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		s = cW
		t = bF
		u = I
		v = aM
		w = bI
		x = bH
		y = g
		z = Q
		A = 9
		goto a
	}
	goto cd
cf:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 28
	lS = *(*int32)(unsafe.Add(a, uint32(I+12)))
	eI = lS
	goto cg
ci:
	m.G0 = f + 48
	e3 = cX
	goto q
ck:
	eX = 0
	lV = m.G1
	if lV == 2 {
		goto dP
	}
	cZ = 4
	eZ = eX
dQ:
	l5 = m.G1
	if l5 == 2 {
		goto dR
	}
	e0 = eX
dS:
	mc = m.G1
	if mc == 0 {
		goto dT
	}
	c0 = cZ
	c1 = eZ
dU:
	mf = m.G1
	e1 = 0
	if base.B2i32(mf == e1)|base.B2i32(e0 == e1) != 0 {
		goto dV
	}
dW:
	mh = m.G1
	if mh == 0 {
		goto dX
	}
dY:
	mr = m.G1
	if mr == 1 {
		s = eQ
		t = cY
		u = eR
		v = eS
		w = eT
		x = eU
		y = eV
		z = eW
		A = 10
		goto a
	}
	goto cl
dP:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 8
	lZ = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(eY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	cZ = l3
	eZ = l4
	goto dQ
dZ:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = 0
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = c0
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = c1
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 8
	goto dY
dR:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	e0 = mb
	goto dS
dT:
	md = m.G0
	bJ = md - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cY
	me = *(*int32)(unsafe.Add(a, _consts[30]))
	c0 = me
	c1 = bJ
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn3992(m, c0, 16958657, c1)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		goto dZ
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e8 = k
	e9 = F
	goto ai
ag:
	e5 = F
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(e5+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(mF+20)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if mG == 3 {
		e5 = c2
		goto d0
	}
	e6 = c2
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(bK))) = i
	bM = base.B2i32(i == 0)
	goto al
am:
	if bM != 0 {
		c5 = bM
		goto j
	}
	c3 = i & 3
	if c3 != 0 {
		c5 = c3
		goto j
	}
	c4 = c3
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4466(m, bL, i)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		aa = c4
		ab = bK
		ac = i
		ad = bL
		ae = au
		af = d
		ag = 4
		goto b
	}
	goto ap
aq:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
as:
	if aN&1 != 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	mP = Fn7944(m, aN)
	a = m.M
	b = m.StepsLeft
	ff = mP
d2:
	c7 = ff
	goto at
d1:
	ff = aN<<8 | 14
	goto d2
au:
	mR = m.G1
	if mR == 2 {
		goto d3
	}
	bN = 16881809
	c9 = c6
	da = c7
d4:
	mZ = m.G1
	if mZ == 2 {
		goto d5
	}
	db = 0
d6:
	m6 = m.G1
	fg = 0
	if base.B2i32(m6 == fg)|base.B2i32(db == fg) != 0 {
		goto d7
	}
	dc = bN
d8:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(db == 1) != 0 {
		goto d9
	}
ea:
	nb = m.G1
	if nb == 0 {
		goto eb
	}
ec:
	nl = m.G1
	if nl == 1 {
		aa = c6
		ab = c7
		ac = fc
		ad = fd
		ae = aN
		af = fe
		ag = 5
		goto b
	}
	goto av
d3:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 12
	mV = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(c8)))
	mX = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	bN = mW
	c9 = mX
	da = mY
	goto d4
B:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = fj
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = fi
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = da
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 12
	goto ec
d5:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	db = m5
	goto d6
d7:
	m.StepsLeft = b - 1
	m7 = Fn7537(m, bN)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		fi = bN
		fj = 0
		goto B
	}
	dc = m7
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn4120(m, dc, c9, da)
	a = m.M
	b = m.StepsLeft
	fh = 1
	na = m.G1
	if na == fh {
		fi = dc
		fj = fh
		goto B
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, hs, ht, hu, hv, hw, K, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, T, cz, eR, cA, cB, eS, cC, ad int32
	var cD, O, G, A, B, C, D, E, F, hO, hP, hQ, hR, hS, hT, hU int32
	var g, hV, hW, eT, eU, aK, bd, hX, eV, cE, hY, eW, eX, aj, be, hZ int32
	var eY, bf, h0, h1, h2, h3, h4, bg, h5, h6, h7, h8, bh, eZ, e0, e1 int32
	var h9, ia, ib, ic, id, ie, ig, cF, ih, ii, cG, bi, bj, cH, ij, e2 int32
	var ik, il, bk, im, in, e3, e4, io, ip, e5, iq, e6, e7, ir, e8, e9 int32
	var is, it, iu, iv, iw, ix, bl, iy, iz, iA, fa, iB, H, iC, iD, fb int32
	var fc, iE, an, ae, e, ac, d, iF, aL, iG, bm, iH, iI, iJ, iK, iL int32
	var aM, iM, iN, iO, iP, iQ, cI, bn, fd, cJ, fe, iR, iS, iT, iU, iV int32
	var iW, iX, cK, iY, ff, cL, cM, cN, iZ, fg, i0, i1, aA, i2, fh, i3 int32
	var i4, fi, cO, i5, fj, i6, i7, fk, fl, fm, i8, i9, ja, jb, jc, jd int32
	var aN, je, jf, jg, fn, fo, jh, cP, ji, V, fp, jj, bo, jk, jl, jm int32
	var bp, bq, jn, jo, br, jp, jq, cQ, fq, cR, jr, js, bs, bt, bu, cS int32
	var cT, jt, ju, jv, jw, jx, jy, cU, jz, jA, jB, bv, cV, bw, jC, jD int32
	var jE, jF, jG, jH, jI, cW, jJ, fr, jK, jL, bx, jM, fs, jN, jO, ft int32
	var fu, jP, jQ, jR, jS, jT, jU, cX, jV, jW, jX, fv, jY, fw, aO, ao int32
	var aB, ak, ap, jZ, aP, j0, by, j1, j2, j3, j4, j5, aQ, j6, j7, j8 int32
	var j9, ka, cY, bz, fx, cZ, fy, kb, kc, kd, ke, kf, kg, kh, c0, ki int32
	var fz, c1, c2, c3, kj, fA, kk, kl, aC, km, fB, kn, ko, fC, c4, kp int32
	var fD, kq, kr, fE, fF, fG, ks, kt, ku, kv, kw, kx, aR, ky, kz, kA int32
	var fH, kB, c5, kC, c, fI, aS, bA, U, kD, aT, kE, fJ, fK, fL, bB int32
	var bC, kF, aU, kG, kH, kI, kJ, kK, aq, kL, kM, kN, kO, kP, kQ, kR int32
	var c6, aV, c7, fM, fN, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ int32
	var k0, fO, bG, bH, k1, k2, bI, k3, fP, fQ, k4, k5, aW, k6, fR, bJ int32
	var k7, fS, k8, fT, k9, aD, la, fU, lb, fV, c8, c9, lc, ld, le, da int32
	var lf, db, dc, dd, de, df, lg, lh, li, lj, lk, ll, ar, lm, ln, lo int32
	var fW, lp, fX, aE, fY, L, P, lq, bK, lr, aX, ls, lt, lu, lv, lw int32
	var bL, lx, ly, lz, lA, aY, fZ, f0, f1, lB, lC, lD, lE, lF, lG, lH int32
	var f2, lI, lJ, dg, dh, f3, af, di, bM, f4, lK, lL, dj, lM, f5, lN int32
	var lO, lP, lQ, f6, f7, lR, lS, lT, lU, lV, lW, lX, bN, lY, lZ, l1 int32
	var f8, l2, dk, l3, f9, aZ, l4, l5, l6, l7, l8, a0, l9, ma, mb, mc int32
	var md, bO, ga, gb, gc, gd, me, mf, mg, mh, mi, mj, mk, bP, ml, mm int32
	var ge, gf, gg, dl, mn, mo, a1, a2, a3, bQ, mp, gh, bR, mq, gi, mr int32
	var ms, a4, mt, gj, aF, gk, mu, gl, bS, mv, mw, gm, mx, aG, my, dm int32
	var mz, gn, mA, mB, dn, mC, mD, gp, mE, do, dp, dq, dr, mF, mG, mH int32
	var mI, mJ, mK, a5, mL, mM, mN, gq, mO, bT, mP, mQ, mR, f, mS, ds int32
	var mT, mU, mV, mW, mX, dt, mY, mZ, m0, du, ag, gr, m1, m2, m3, m4 int32
	var m5, m6, m7, dv, m8, m9, dw, gs, bU, na, nb, nc, gt, nd, ne, dx int32
	var nf, bV, ng, nh, gu, ni, gv, nj, gw, gx, nk, nl, nm, nn, no, np int32
	var dy, nq, nr, ns, gy, nt, gz, nu, nv, a6, gA, nw, gB, nx, ny, gC int32
	var nz, a7, I, nA, nB, aH, nC, nD, nE, bW, nF, nG, bX, nH, dz, dA int32
	var nI, nJ, bY, bZ, as, al, nK, nL, nM, nN, nO, nP, dB, nQ, nR, nS int32
	var b0, dC, b1, nT, nU, nV, nW, nX, nY, nZ, dD, n0, gD, n1, n2, b2 int32
	var n3, gE, n4, n5, gF, gG, n6, n7, n8, n9, oa, ob, dE, oc, od, oe int32
	var gH, of, ah, og, gI, dF, oh, oi, oj, b3, ok, ol, om, dG, on, at int32
	var au, av, aw, oo, op, oq, gJ, gK, dH, dI, dJ, or, gL, gM, gN, gO int32
	var gP, W, X, Y, Z, aa, dK, Q, S, R, dL, ab, ai, os, gQ, ot int32
	var ou, gR, ov, gS, b4, am, ow, ox, b5, oy, oz, oA, dM, oB, dN, oC int32
	var oD, gT, oE, oF, oG, oH, oI, b6, oJ, oK, oL, oM, dO, dP, a8, gU int32
	var oN, oO, oP, oQ, oR, oS, oT, gV, oU, oV, dQ, dR, oW, gW, oX, oY int32
	var gX, oZ, o0, o1, o2, o3, o4, o5, b7, o6, o7, o8, gY, o9, gZ, dS int32
	var pa, g0, pb, pc, b8, pd, pe, aI, pf, pg, b9, ph, pi, ca, pj, pk int32
	var dT, dU, pl, pm, cb, dV, a9, ba, pn, po, pp, pq, pr, ps, dW, pt int32
	var pu, pv, cc, dX, cd, pw, px, py, pz, pA, pB, pC, dY, pD, g1, pE int32
	var pF, ce, pG, g2, pH, pI, g3, g4, pJ, pK, pL, pM, pN, pO, dZ, pP int32
	var pQ, pR, g5, pS, bb, pT, g6, g7, aJ, ax, ay, az, pU, pV, pW, d0 int32
	var pX, d1, bc, cf, cg, pY, pZ, p0, ch, p1, p2, p3, g8, d2, d3, d4 int32
	var p4, g9, ha, ci, hb, hc, hd, he, hf, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p5, hg, p6, p7, hh, p8, cw, p9, hi, hj int32
	var hk, qa, hl, d5, d6, cx, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, qb, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, qc, hm, qd, qe, qf, qg, qh, hn, qi, qj, ey, ho, qk, ql int32
	var qm, qn, qo, qp, qq, hp, qr, qs, cy, qt, ez, eA, qu, hq, qv, qw int32
	var qx, qy, qz, qA, qB, qC, hr, qD, qE, qF, qG, qH, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, qI, qJ, eQ, qK, qL int32
	var qM, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, qN, qO, qP, qQ, qR, qS, N, qT, qU, qV int32
	_, _ = lN, p2
	J = 0
	hs = m.G1
	if hs == 2 {
		goto F
	}
	T = l0
	cz = J
	eR = J
	cA = J
	cB = J
	eS = J
	cC = J
	ad = J
	cD = J
	O = J
	G = J
	A = J
	B = J
	C = J
	D = J
	E = J
	F = J
G:
	hO = m.G1
	if hO == 2 {
		goto H
	}
	g = J
I:
	hV = m.G1
	if hV == 0 {
		goto J
	}
	aj = eR
	be = eS
K:
	hZ = m.G1
	eY = 0
	if base.B2i32(hZ == eY)|base.B2i32(g == eY) != 0 {
		goto L
	}
	H = cB
M:
	iC = m.G1
	if iC == 0 {
		goto N
	}
	an = cz
	ae = cA
	e = be
	ac = cC
	d = cD
O:
	iF = m.G1
	if iF == 0 {
		goto P
	}
	aL = T
Q:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	cP = aj
S:
	ji = m.G1
	if ji == 0 {
		d5 = aL
		d6 = an
		cx = cP
		d7 = ae
		d8 = H
		d9 = ac
		ea = ad
		eb = O
		ec = G
		ed = A
		ee = B
		ef = C
		eg = D
		eh = E
		ei = F
		goto h
	}
	V = aL
	fp = cP
T:
	jj = m.G1
	if jj != 0 {
		goto U
	}
	bo = base.B2i32(V == 2)
V:
	jk = m.G1
	if jk == 0 {
		goto W
	}
	bs = V
	bt = an
	bu = bo
	cS = ae
	cT = ac
X:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	fw = cS
Z:
	aO = bs
	ao = bt
	aB = bu
	ak = fw
	ap = cT
c:
	jZ = m.G1
	if jZ == 0 {
		goto aa
	}
	aP = aO
ab:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	c5 = aB
ad:
	kC = m.G1
	if kC == 0 {
		d5 = aP
		d6 = ao
		cx = c5
		d7 = ak
		d8 = H
		d9 = ap
		ea = ad
		eb = O
		ec = G
		ed = A
		ee = B
		ef = C
		eg = D
		eh = E
		ei = F
		goto h
	}
	c = aP
	fI = ao
	aS = c5
	bA = ak
	U = ap
ae:
	kD = m.G1
	if kD != 0 {
		goto af
	}
	aT = base.B2i32(127 < uint32(d))
ag:
	kE = m.G1
	if kE == 0 {
		goto ah
	}
	bB = aS
	bC = ad
ai:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 4) != 0 {
		goto aj
	}
	fX = bA
ak:
	aE = aT
	fY = bB
	L = fX
	P = bC
al:
	lq = m.G1
	if lq == 0 {
		goto am
	}
	bK = fY
an:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(g == 5) != 0 {
		goto ao
	}
	dk = bK
ap:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(g == 6) != 0 {
		goto aq
	}
	bT = dk
ar:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	f = bT
at:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
	gz = aE
av:
	nu = m.G1
	nv = m.G1
	if nv != 0 {
		goto aw
	}
	a6 = base.B2i32(d == 0)
ax:
	if a6 != 0 {
		goto ay
	}
	gA = 1
az:
	if gA == 0 {
		cj = a6
		ck = L
		cl = H
		cm = U
		cn = P
		co = O
		cp = G
		cq = A
		cr = B
		cs = C
		ct = D
		cu = E
		cv = F
		goto i
	}
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
	gC = a6
aB:
	nz = m.G1
	if nz == 0 {
		goto aC
	}
	a7 = gC
	I = O
aD:
	nA = m.G1
	if nA == 0 {
		goto aE
	}
	bY = a7
	bZ = H
	as = U
	al = G
aF:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
	ah = bZ
aH:
	og = m.G1
	if og == 0 {
		goto aI
	}
	dF = bY
aJ:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 11) != 0 {
		goto aK
	}
	b3 = dF
aL:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
	dG = b3
aN:
	on = m.G1
	if on == 0 {
		gK = dG
		dH = ah
		dI = as
		dJ = al
		goto aO
	}
	at = dG
	au = ah
	av = as
	aw = al
b:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(g == 13) != 0 {
		goto aP
	}
	gJ = at
aQ:
	gK = gJ
	dH = au
	dI = av
	dJ = aw
aO:
	or = m.G1
	if or == 0 {
		goto aR
	}
	gM = gK
	gN = L
	gO = dH
	gP = dI
	W = B
	X = C
	Y = D
	Z = E
	aa = F
aS:
	dK = gM
	Q = gN
	S = gO
	R = gP
	dL = P
	ab = dJ
	ai = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 14) != 0 {
		goto aU
	}
	gR = dK
aV:
	ov = m.G1
	if ov == 0 {
		goto aW
	}
	b4 = gR
	am = dL
aX:
	ow = m.G1
	if ow == 0 {
		goto aY
	}
	b5 = b4
aZ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(g == 15) != 0 {
		goto a0
	}
	dM = b5
a1:
	oB = m.G1
	if oB == 0 {
		dS = dM
		goto a2
	}
	dN = dM
a3:
	oC = m.G1
	if oC == 0 {
		goto a4
	}
a5:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(g == 16) != 0 {
		goto a6
	}
	gZ = dN
a7:
	dS = gZ
a2:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(g == 17) != 0 {
		goto a8
	}
	b8 = dS
a9:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	cb = b8
	dV = am
	a9 = ab
	ba = ai
bb:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(g == 18) != 0 {
		goto bc
	}
	bb = dV
bd:
	pT = m.G1
	if pT == 0 {
		goto be
	}
	g7 = cb
bf:
	aJ = g7
	ax = bb
	ay = a9
	az = ba
d:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(g == 19) != 0 {
		goto bg
	}
	d0 = aJ
bh:
	pX = m.G1
	if pX == 0 {
		g8 = d0
		d2 = ax
		d3 = ay
		d4 = az
		goto bi
	}
	d1 = d0
	bc = ax
	cf = ay
	cg = az
bj:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(g == 20) != 0 {
		goto bk
	}
	ch = d1
bl:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 21) != 0 {
		goto bm
	}
bn:
	g8 = ch
	d2 = bc
	d3 = cf
	d4 = cg
bi:
	p4 = m.G1
	if p4 == 0 {
		goto bo
	}
	hc = g8
	hd = Q
	he = S
	hf = R
bp:
	cj = hc
	ck = hd
	cl = he
	cm = hf
	cn = d2
	co = I
	cp = d3
	cq = d4
	cr = W
	cs = X
	ct = Y
	cu = Z
	cv = aa
i:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(g == 22) != 0 {
		goto bq
	}
	hh = c
br:
	p8 = m.G1
	if p8 == 0 {
		goto bs
	}
	hl = hh
bt:
	d5 = hl
	d6 = cj
	cx = f
	d7 = ck
	d8 = cl
	d9 = cm
	ea = cn
	eb = co
	ec = cp
	ed = cq
	ee = cr
	ef = cs
	eg = ct
	eh = cu
	ei = cv
h:
	qb = m.G1
	if qb == 0 {
		goto bu
	}
	ej = d5
	ek = d6
	el = cx
	em = d7
	en = d8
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
bv:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(g == 23) != 0 {
		goto bw
	}
bx:
	qH = m.G1
	if qH == 0 {
		goto by
	}
	eB = ej
	eC = ek
	eD = el
	eE = em
	eF = en
	eG = eo
	eH = ep
	eI = eq
	eJ = er
	eK = es
	eL = et
	eM = eu
	eN = ev
	eO = ew
	eP = ex
j:
	qI = m.G1
	if qI == 0 {
		goto bz
	}
	eQ = eB
bA:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(g == 24) != 0 {
		goto bB
	}
bC:
	qM = m.G1
	if qM == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 68
	hw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(K)))
	hy = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(K)+24))
	hD = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hE = *(*int32)(unsafe.Add(a, uint32(K)+32))
	hF = *(*int32)(unsafe.Add(a, uint32(K)+36))
	hG = *(*int32)(unsafe.Add(a, uint32(K)+40))
	hH = *(*int32)(unsafe.Add(a, uint32(K)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(K)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(K)+56))
	hL = *(*int32)(unsafe.Add(a, uint32(K)+60))
	hM = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	T = hx
	cz = hN
	eR = hy
	cA = hB
	cB = hA
	eS = hz
	cC = hC
	ad = hD
	cD = hE
	O = hF
	G = hG
	A = hH
	B = hI
	C = hJ
	D = hK
	E = hL
	F = hM
	goto G
a:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = z
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = y
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 68
	m.StepsLeft = b
	return 0
H:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	g = hU
	goto I
J:
	hW = m.G0
	eT = hW - 48
	m.G0 = eT
	if T == 0 {
		goto k
	}
	if T&3 != 0 {
		goto k
	}
	aK = T + 4
e:
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bd == 0 {
		goto bE
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if hX&8220 != 0 {
		goto bF
	}
	eW = bd
bG:
	eX = eW
bH:
	aj = eT
	be = eX
	goto K
k:
	switch T {
	case 0:
		aK = 18723972
		goto e
	default:
	case 2:
		goto bI
	case 6:
		goto bJ
	}
	if T&1 != 0 {
		goto bK
	}
	eU = 18725468
bL:
	aK = eU
	goto e
bJ:
	aK = 18723968
	goto e
bI:
	aK = 18723964
	goto e
bK:
	eU = 18723900
	goto bL
bE:
	eX = 0
	goto bH
bF:
	eV = bd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(eV+20)))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if hY&8220 != 0 {
		eV = cE
		goto bM
	}
	eW = cE
	goto bG
L:
	bf = 0
	h0 = m.G1
	if h0 == 2 {
		goto bN
	}
	bh = be
	eZ = bf
	e0 = bf
	e1 = bf
bO:
	h9 = m.G1
	if h9 == 2 {
		goto bP
	}
	cF = bf
bQ:
	ih = m.G1
	if ih == 0 {
		goto bR
	}
	bi = eZ
	bj = e0
	cH = e1
bS:
	ij = m.G1
	e2 = 0
	if base.B2i32(ij == e2)|base.B2i32(cF == e2) != 0 {
		goto bT
	}
	bk = bh
bU:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto bV
	}
	e3 = base.B2i32(bk == 2)
bW:
	if e3 != 0 {
		goto bX
	}
	e4 = 1
bY:
	if e4 != 0 {
		goto bZ
	}
	e7 = bi
b0:
	ir = m.G1
	if ir == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iB = m.G1
	if iB == 1 {
		h = T
		i = cz
		j = aj
		k = cA
		l = cB
		n = be
		o = cC
		p = ad
		q = cD
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 0
		goto a
	}
	H = fa
	goto M
bN:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = h5
	eZ = h8
	e0 = h6
	e1 = h7
	goto bO
m:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = e9
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = e8
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bi
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	fa = 0
	goto l
bP:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cF = ig
	goto bQ
bR:
	ii = m.G0
	cG = ii - 16
	m.G0 = cG
	bi = 2
	bj = cG + 15
	cH = cG
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn8429(m, bh, bj, 4643)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		e8 = bh
		e9 = 0
		goto m
	}
	bk = ik
	goto bU
bV:
	e3 = bj
	goto bW
bX:
	e4 = im
	goto bY
bZ:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(cF == 1) != 0 {
		goto b2
	}
	e6 = bi
b3:
	e7 = e6
	goto b0
b2:
	m.StepsLeft = b - 1
	ip = Fn7559(m, bk)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	iq = m.G1
	if iq == e5 {
		e8 = bk
		e9 = e5
		goto m
	}
	e6 = ip
	goto b3
b1:
	m.G0 = cH + 16
	fa = e7
	goto l
N:
	iD = *(*int32)(unsafe.Add(a, uint32(T+28)))
	fb = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = fb
	fc = T + 16
	iE = *(*int32)(unsafe.Add(a, uint32(fc)))
	an = fc
	ae = fb
	e = aj
	ac = iE
	d = iD
	goto O
P:
	switch ac {
	case 0:
	default:
		c = T
		fI = an
		aS = aj
		bA = ae
		U = ac
		goto ae
	case 2:
		V = T
		fp = aj
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	aL = e + 16
	goto Q
R:
	bm = 0
	iH = m.G1
	if iH == 2 {
		goto b4
	}
	cI = 16940056
	bn = aL
	fd = bm
	cJ = bm
	fe = bm
b5:
	iR = m.G1
	if iR == 2 {
		goto b6
	}
	cK = bm
b7:
	iY = m.G1
	if iY == 0 {
		goto b8
	}
	cM = fd
	cN = fe
b9:
	iZ = m.G1
	fg = 0
	if base.B2i32(iZ == fg)|base.B2i32(cK == fg) != 0 {
		goto ca
	}
	aA = cM
cb:
	i2 = m.G1
	if i2 == 0 {
		goto cc
	}
	cO = cJ
cd:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(cK == 1) != 0 {
		goto ce
	}
cf:
	i7 = m.G1
	if i7 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fo = 1
	jh = m.G1
	if jh == fo {
		h = aL
		i = an
		j = aj
		k = ae
		l = H
		n = e
		o = ac
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = fo
		goto a
	}
	cP = fn
	goto S
b4:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 20
	iL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(aM)))
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cI = iM
	bn = iQ
	fd = iN
	cJ = iO
	fe = iP
	goto b5
o:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = fm
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = fl
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cN
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 20
	fn = 0
	goto n
b6:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cK = iX
	goto b7
b8:
	ff = m.G0
	cL = ff - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bn
	cM = ff
	cN = cL
	goto b9
ca:
	m.StepsLeft = b - 1
	i0 = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		fk = cM
		fl = cJ
		fm = 0
		goto o
	}
	aA = i0
	goto cb
cc:
	fh = aA + 16
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if i3&32 != 0 {
		goto ch
	}
	fi = fh
ci:
	cO = fi
	goto cd
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = i4
	goto ci
ce:
	m.StepsLeft = b - 1
	Fn7444(m, aA, cO, cI, bn)
	a = m.M
	b = m.StepsLeft
	fj = 1
	i6 = m.G1
	if i6 == fj {
		fk = aA
		fl = cO
		fm = fj
		goto o
	}
	goto cf
cg:
	m.G0 = cN + 16
	fn = aA
	goto n
U:
	bo = fp
	goto V
W:
	if bo != 0 {
		aO = V
		ao = an
		aB = bo
		ak = ae
		ap = ac
		goto c
	}
	jl = base.B2i32(d <= 0)
	if d <= 0 {
		aO = V
		ao = an
		aB = jl
		ak = ae
		ap = ac
		goto c
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if jm&32 == 0 {
		goto cj
	}
	jo = *(*int32)(unsafe.Add(a, uint32(V+44)))
	br = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = base.B2i32(br == -1)
	if br == -1 {
		aO = V
		ao = jp
		aB = br
		ak = ae
		ap = ac
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(V+48)))
	cQ = br
	fq = ac
	cR = jq
ck:
	jr = *(*int32)(unsafe.Add(a, uint32(V+12)))
	js = *(*int32)(unsafe.Add(a, uint32(cR)))
	bs = js - cQ
	bt = jr
	bu = cQ
	cS = cR
	cT = fq
	goto X
cj:
	bp = V + 36
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	jn = base.B2i32(bq == -1)
	if bq == -1 {
		aO = V
		ao = jn
		aB = bq
		ak = ae
		ap = bp
		goto c
	}
	cQ = bq
	fq = bp
	cR = bp + d<<2
	goto ck
Y:
	ju = m.G1
	if ju == 2 {
		goto cl
	}
	bv = bt
	cV = bu
	bw = bs
cm:
	jC = m.G1
	if jC == 2 {
		goto cn
	}
	cW = 0
co:
	jJ = m.G1
	fr = 0
	if base.B2i32(jJ == fr)|base.B2i32(cW == fr) != 0 {
		goto cp
	}
	bx = bw
cq:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(cW == 1) != 0 {
		goto cr
	}
cs:
	jO = m.G1
	if jO == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jY = m.G1
	if jY == 1 {
		h = bs
		i = bt
		j = bu
		k = cS
		l = H
		n = e
		o = cT
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 2
		goto a
	}
	fw = fv
	goto Z
cl:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 12
	jy = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(cU)))
	jA = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	bv = jz
	cV = jA
	bw = jB
	goto cm
q:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = fu
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bv
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = ft
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	fv = 0
	goto p
cn:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	cW = jI
	goto co
cp:
	m.StepsLeft = b - 1
	jK = Fn7621(m, bv, cV, bw)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		ft = bw
		fu = 0
		goto q
	}
	bx = jK
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn7607(m, bx, bv)
	a = m.M
	b = m.StepsLeft
	fs = 1
	jN = m.G1
	if jN == fs {
		ft = bx
		fu = fs
		goto q
	}
	goto cs
ct:
	fv = bx
	goto p
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	aP = e + 32
	goto ab
ac:
	by = 0
	j1 = m.G1
	if j1 == 2 {
		goto cu
	}
	cY = 16940937
	bz = aP
	fx = by
	cZ = by
	fy = by
cv:
	kb = m.G1
	if kb == 2 {
		goto cw
	}
	c0 = by
cx:
	ki = m.G1
	if ki == 0 {
		goto cy
	}
	c2 = fx
	c3 = fy
cz:
	kj = m.G1
	fA = 0
	if base.B2i32(kj == fA)|base.B2i32(c0 == fA) != 0 {
		goto cA
	}
	aC = c2
cB:
	km = m.G1
	if km == 0 {
		goto cC
	}
	c4 = cZ
cD:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(c0 == 1) != 0 {
		goto cE
	}
cF:
	kr = m.G1
	if kr == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kB = m.G1
	if kB == 1 {
		h = aP
		i = ao
		j = aB
		k = ak
		l = H
		n = e
		o = ap
		p = ad
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 3
		goto a
	}
	c5 = fH
	goto ad
cu:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 20
	j5 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cY = j6
	bz = ka
	fx = j7
	cZ = j8
	fy = j9
	goto cv
s:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = fG
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cY
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = c3
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 20
	fH = 0
	goto r
cw:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	c0 = kh
	goto cx
cy:
	fz = m.G0
	c1 = fz - 16
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = bz
	c2 = fz
	c3 = c1
	goto cz
cA:
	m.StepsLeft = b - 1
	kk = Fn7557(m, 120)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		fE = c2
		fF = cZ
		fG = 0
		goto s
	}
	aC = kk
	goto cB
cC:
	fB = aC + 16
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if kn&32 != 0 {
		goto cH
	}
	fC = fB
cI:
	c4 = fC
	goto cD
cH:
	ko = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = ko
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn7444(m, aC, c4, cY, bz)
	a = m.M
	b = m.StepsLeft
	fD = 1
	kq = m.G1
	if kq == fD {
		fE = aC
		fF = c4
		fG = fD
		goto s
	}
	goto cF
cG:
	m.G0 = c3 + 16
	fH = aC
	goto r
af:
	aT = fI
	goto ag
ah:
	if aT == 0 {
		goto cJ
	}
	if 536870912 <= uint32(d) {
		ej = c
		ek = aT
		el = aS
		em = bA
		en = H
		eo = U
		ep = ad
		eq = O
		er = G
		es = A
		et = B
		eu = C
		ev = D
		ew = E
		ex = F
		goto bv
	}
	bB = e + 44
	bC = d << 3
	goto ai
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	fJ = d << 3
	fK = (fJ + 15) & -16
	fL = aS - fK
	m.G0 = fL
	aE = fK
	fY = aS
	L = fL
	P = fJ
	goto al
aj:
	aU = 0
	kG = m.G1
	if kG == 2 {
		goto cK
	}
	c6 = bB
	aV = bC
	c7 = 1
	fM = aU
	fN = aU
	bD = aU
	bE = aU
cL:
	kS = m.G1
	if kS == 2 {
		goto cM
	}
	bF = aU
cN:
	kZ = m.G1
	if kZ == 0 {
		goto cO
	}
	bG = fM
	bH = fN
cP:
	k1 = m.G1
	if k1 == 0 {
		goto cQ
	}
	bI = c6
cR:
	k3 = m.G1
	fP = 0
	if base.B2i32(k3 == fP)|base.B2i32(bF == fP) != 0 {
		goto cS
	}
cT:
	k5 = m.G1
	if k5 == 0 {
		goto cU
	}
	aW = bI
cV:
	k6 = m.G1
	if k6 == 0 {
		goto cW
	}
	bJ = bG
cX:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(bF == 1) != 0 {
		goto cY
	}
	aD = bJ
cZ:
	la = m.G1
	if la == 0 {
		goto c0
	}
	c8 = bD
	c9 = bE
c1:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(bF == 2) != 0 {
		goto c2
	}
	da = aW
c3:
	lf = m.G1
	if lf == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	lp = m.G1
	if lp == 1 {
		h = c
		i = aT
		j = bB
		k = bA
		l = H
		n = e
		o = U
		p = bC
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 4
		goto a
	}
	fX = fW
	goto ak
cK:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 28
	kK = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(aq)))
	kM = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c6 = kL
	aV = kR
	c7 = kM
	fM = kN
	fN = kO
	bD = kP
	bE = kQ
	goto cL
f:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = df
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = de
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 28
	fW = 0
	goto t
cM:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	bF = kY
	goto cN
cO:
	k0 = m.G0
	fO = k0 - 16
	m.G0 = fO
	bG = base.B2i32(0 <= aV)
	bH = fO
	goto cP
cQ:
	if bG != 0 {
		aW = c6
		goto cV
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[30]))
	bI = k2
	goto cR
cS:
	fQ = 0
	m.StepsLeft = b - 1
	Fn3992(m, bI, 16965469, fQ)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		db = bI
		dc = bG
		dd = bD
		de = bE
		df = fQ
		goto f
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	fR = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fR
	bJ = fR
	goto cX
cY:
	fS = 0
	m.StepsLeft = b - 1
	k8 = Fn4458(m, bJ, fS, 32794, 1610612736, fS, 16)
	a = m.M
	b = m.StepsLeft
	fT = 1
	k9 = m.G1
	if k9 == fT {
		db = aW
		dc = bJ
		dd = bD
		de = bE
		df = fT
		goto f
	}
	aD = k8
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	fU = aD + 12
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(lb)
	fV = aD + 4
	*(*int64)(unsafe.Add(a, uint32(fV))) = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = aD
	c8 = fU
	c9 = fV
	goto c1
c2:
	m.StepsLeft = b - 1
	ld = Fn4591(m, aV)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		db = aW
		dc = aD
		dd = c8
		de = c9
		df = 2
		goto f
	}
	da = ld
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c7)
	m.G0 = bH + 16
	fW = da
	goto t
am:
	if P != 0 {
		goto c5
	}
c6:
	bK = U + 20
	goto an
c5:
	base.MemoryFill(m, L, int32(0), P)
	goto c6
ao:
	aX = 0
	ls = m.G1
	if ls == 2 {
		goto c7
	}
	aY = bK
	fZ = aX
	f0 = aX
	f1 = aX
c8:
	lB = m.G1
	if lB == 2 {
		goto c9
	}
	f2 = aX
da:
	lI = m.G1
	if lI == 0 {
		goto db
	}
	af = fZ
	di = f0
	bM = f1
	f4 = aX
dc:
	lK = m.G1
	if lK == 0 {
		goto dd
	}
	dj = aY
de:
	lM = m.G1
	f5 = 0
	if base.B2i32(lM == f5)|base.B2i32(f2 == f5) != 0 {
		goto df
	}
dg:
	lP = m.G1
	if lP == 0 {
		goto dh
	}
	f6 = bM
di:
	f7 = f6
dj:
	lR = m.G1
	if lR == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	l2 = m.G1
	if l2 == 1 {
		h = c
		i = aE
		j = bK
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 5
		goto a
	}
	dk = f8
	goto ap
c7:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 16
	lw = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(bL)))
	ly = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aY = lx
	fZ = ly
	f0 = lA
	f1 = lz
	goto c8
dl:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = di
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 16
	f8 = 0
	goto u
c9:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	f2 = lH
	goto da
db:
	lJ = m.G0
	dg = lJ - 32
	m.G0 = dg
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(dg)+24)) = dh
	f3 = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	af = dg
	di = f3
	bM = dh
	f4 = base.B2i32(f3 == dh)
	goto dc
dd:
	if f4 != 0 {
		f7 = bM
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 3992
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aY
	lL = *(*int32)(unsafe.Add(a, uint32(aY+60)))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = lL
	dj = af + 12
	goto de
df:
	m.StepsLeft = b - 1
	lN = Fn7479(m, di, 3996, dj)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dl
	}
	goto dg
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	f6 = lQ
	goto di
dk:
	m.G0 = af + 32
	f8 = f7
	goto u
aq:
	f9 = 2
	aZ = 0
	l4 = m.G1
	if l4 == f9 {
		goto dm
	}
	bO = f9
	ga = aZ
	gb = aZ
	gc = aZ
	gd = aZ
dn:
	me = m.G1
	if me == 2 {
		goto do
	}
	bP = aZ
dp:
	ml = m.G1
	if ml == 0 {
		goto dq
	}
	a1 = ga
	a2 = gb
	a3 = gc
	bQ = gd
dr:
	mp = m.G1
	if mp == 0 {
		goto ds
	}
	bR = bO
dt:
	mq = m.G1
	gi = 0
	if base.B2i32(mq == gi)|base.B2i32(bP == gi) != 0 {
		goto du
	}
	a4 = a1
dv:
	mt = m.G1
	if mt == 0 {
		goto dw
	}
	aF = bR
	gk = a4
dx:
	mu = m.G1
	if mu == 0 {
		goto dy
	}
	bS = gk
dz:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(bP == 1) != 0 {
		goto dA
	}
	aG = bS
dB:
	my = m.G1
	if my == 0 {
		goto dC
	}
	dm = a2
dD:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
	dn = aF
dF:
	mC = m.G1
	if mC == 0 {
		goto dG
	}
dH:
	gp = aG
dI:
	mE = m.G1
	if mE == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mO = m.G1
	if mO == 1 {
		h = c
		i = aE
		j = dk
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 6
		goto a
	}
	bT = gq
	goto ar
dm:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 20
	l8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ma = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	md = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bO = l9
	ga = md
	gb = ma
	gc = mb
	gd = mc
	goto dn
g:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = dr
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = do
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bQ
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 20
	gq = 0
	goto v
do:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	bP = mk
	goto dp
dq:
	mm = m.G0
	ge = mm - 16
	m.G0 = ge
	gf = bO + 17
	gg = 24
	if uint32(gg) < uint32(gf) {
		goto dK
	}
	dl = gg
dL:
	m.StepsLeft = b - 1
	mn = Fn4578(m, dl)
	a = m.M
	b = m.StepsLeft
	mo = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = base.B2i32(mn == 0)
	a2 = dl
	a3 = ge
	bQ = mo
	goto dr
dK:
	dl = gf
	goto dL
ds:
	if a1 != 0 {
		aF = bO
		gk = a1
		goto dx
	}
	gh = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = gh
	bR = gh
	goto dt
du:
	m.StepsLeft = b - 1
	mr = Fn4461(m, bR, bQ, 5, a2)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		do = bR
		dp = a1
		dq = a2
		dr = 0
		goto g
	}
	a4 = mr
	goto dv
dw:
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = gj
	gp = a4
	goto dI
dy:
	gl = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = gl
	bS = gl
	goto dz
dA:
	m.StepsLeft = b - 1
	mw = Fn4461(m, bS, bQ, 8197, 24)
	a = m.M
	b = m.StepsLeft
	gm = 1
	mx = m.G1
	if mx == gm {
		do = aF
		dp = bS
		dq = a2
		dr = gm
		goto g
	}
	aG = mw
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(aG+20))) = aF
	*(*int64)(unsafe.Add(a, uint32(aG+12))) = 0
	dm = aG + 16
	goto dD
dE:
	gn = 1
	m.StepsLeft = b - 1
	mA = Fn4616(m, aF, gn)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == gn {
		do = aF
		dp = aG
		dq = dm
		dr = 2
		goto g
	}
	dn = mA
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	mD = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(mD)
	goto dH
dJ:
	m.G0 = a3 + 16
	gq = gp
	goto v
as:
	m.StepsLeft = b - 1
	mQ = Fn7564(m, bT, 16941830, 2)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		h = c
		i = aE
		j = bT
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 7
		goto a
	}
	f = mQ
	goto at
au:
	ds = 0
	mT = m.G1
	if mT == 2 {
		goto dM
	}
	du = f
	ag = H
	gr = ds
dN:
	m1 = m.G1
	if m1 == 2 {
		goto dO
	}
	dv = ds
dP:
	m8 = m.G1
	if m8 == 0 {
		goto dQ
	}
	gs = ds
	bU = gr
dR:
	na = m.G1
	if na == 0 {
		goto dS
	}
dT:
	nc = m.G1
	gt = 0
	if base.B2i32(nc == gt)|base.B2i32(dv == gt) != 0 {
		goto dU
	}
	dx = ag
dV:
	nf = m.G1
	if nf == 0 {
		goto dW
	}
dX:
	bV = dx
dY:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(dv == 1) != 0 {
		goto dZ
	}
	gv = bV
d0:
	nj = m.G1
	if nj == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nt = m.G1
	if nt == 1 {
		h = c
		i = aE
		j = f
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 8
		goto a
	}
	gz = gy
	goto av
dM:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 12
	mX = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(dt)))
	mZ = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = mY
	ag = mZ
	gr = m0
	goto dN
x:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gx
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = du
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = bU
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	gy = 0
	goto w
dO:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	dv = m7
	goto dP
dQ:
	m9 = m.G0
	dw = m9 - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = ag
	gs = base.B2i32(ag == 0)
	bU = dw
	goto dR
dS:
	if gs != 0 {
		goto y
	}
	if ag&3 != 0 {
		goto y
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if nb&31 == 5 {
		bV = ag
		goto dY
	}
y:
	goto dT
dU:
	m.StepsLeft = b - 1
	nd = Fn6093(m, ag, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		gw = ag
		gx = 0
		goto x
	}
	dx = nd
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dx
	goto dX
dZ:
	m.StepsLeft = b - 1
	nh = Fn7632(m, du, bV)
	a = m.M
	b = m.StepsLeft
	gu = 1
	ni = m.G1
	if ni == gu {
		gw = bV
		gx = gu
		goto x
	}
	gv = nh
	goto d0
d1:
	m.G0 = bU + 16
	gy = gv
	goto w
aw:
	a6 = gz
	goto ax
ay:
	gA = nu
	goto az
aA:
	gB = 1
	m.StepsLeft = b - 1
	nx = Fn7564(m, f, 16993179, gB)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == gB {
		h = c
		i = a6
		j = f
		k = L
		l = H
		n = e
		o = U
		p = P
		q = d
		r = O
		s = G
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 9
		goto a
	}
	gC = nx
	goto aB
aC:
	a7 = base.B2i32(c == 2)
	I = c + 36
	goto aD
aE:
	if a7 != 0 {
		at = a7
		au = H
		av = U
		aw = G
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if nB == 0 {
		eB = c
		eC = a7
		eD = f
		eE = L
		eF = H
		eG = U
		eH = P
		eI = I
		eJ = G
		eK = A
		eL = B
		eM = C
		eN = D
		eO = E
		eP = F
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nC = base.B2i32(aH <= 0)
	if aH <= 0 {
		at = nC
		au = H
		av = aH
		aw = G
		goto b
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if nD&32 != 0 {
		goto d2
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	nH = base.B2i32(bX == -1)
	if bX == -1 {
		at = nH
		au = bX
		av = aH
		aw = G
		goto b
	}
	dz = bX
	dA = I + aH<<2
d3:
	nI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	nJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	bY = nJ - dz
	bZ = dz
	as = dA
	al = nI
	goto aF
d2:
	nE = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bW = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = base.B2i32(bW == -1)
	if bW == -1 {
		at = nF
		au = bW
		av = aH
		aw = G
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dz = bW
	dA = nG
	goto d3
aG:
	nL = m.G1
	if nL == 2 {
		goto d4
	}
	b0 = al
	dC = bZ
	b1 = bY
d5:
	nT = m.G1
	if nT == 2 {
		goto d6
	}
	dD = 0
d7:
	n0 = m.G1
	gD = 0
	if base.B2i32(n0 == gD)|base.B2i32(dD == gD) != 0 {
		goto d8
	}
	b2 = b1
d9:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dD == 1) != 0 {
		goto ea
	}
eb:
	n5 = m.G1
	if n5 == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	of = m.G1
	if of == 1 {
		h = c
		i = bY
		j = f
		k = L
		l = bZ
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 10
		goto a
	}
	ah = gH
	goto aH
d4:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 12
	nP = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	nR = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	b0 = nQ
	dC = nR
	b1 = nS
	goto d5
A:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gG
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = b0
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+8)) = gF
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 12
	gH = 0
	goto z
d6:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dD = nZ
	goto d7
d8:
	m.StepsLeft = b - 1
	n1 = Fn7621(m, b0, dC, b1)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		gF = b1
		gG = 0
		goto A
	}
	b2 = n1
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn7607(m, b2, b0)
	a = m.M
	b = m.StepsLeft
	gE = 1
	n4 = m.G1
	if n4 == gE {
		gF = b2
		gG = gE
		goto A
	}
	goto eb
ec:
	gH = b2
	goto z
aI:
	gI = base.B2i32(ah == 2)
	if ah == 2 {
		at = gI
		au = ah
		av = as
		aw = al
		goto b
	}
	dF = gI
	goto aJ
aK:
	m.StepsLeft = b - 1
	oi = Fn7659(m, ah)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		h = c
		i = dF
		j = f
		k = L
		l = ah
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 11
		goto a
	}
	b3 = oi
	goto aL
aM:
	m.StepsLeft = b - 1
	ol = Fn7632(m, f, b3)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		h = c
		i = b3
		j = f
		k = L
		l = ah
		n = e
		o = as
		p = P
		q = d
		r = I
		s = al
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 12
		goto a
	}
	dG = ol
	goto aN
aP:
	m.StepsLeft = b - 1
	op = Fn7564(m, f, 16850099, 3)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		h = c
		i = at
		j = f
		k = L
		l = au
		n = e
		o = av
		p = P
		q = d
		r = I
		s = aw
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 13
		goto a
	}
	gJ = op
	goto aQ
aR:
	gL = base.B2i32(d == 1)
	if d == 1 {
		cj = gL
		ck = L
		cl = dH
		cm = dI
		cn = P
		co = I
		cp = dJ
		cq = A
		cr = B
		cs = C
		ct = D
		cu = E
		cv = F
		goto i
	}
	gM = gL
	gN = 1
	gO = L + 12
	gP = 40
	W = base.B2i32(c == 2)
	X = c + 16
	Y = c + 28
	Z = c + 44
	aa = c + 48
	goto aS
aU:
	gQ = 1
	m.StepsLeft = b - 1
	ot = Fn7564(m, f, 16993179, gQ)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gQ {
		h = c
		i = dK
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = dL
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 14
		goto a
	}
	gR = ot
	goto aV
aW:
	gS = *(*int32)(unsafe.Add(a, uint32(S-4)))
	b4 = base.B2i32(gS == 0)
	am = gS
	goto aX
aY:
	if b4 != 0 {
		dN = b4
		goto a3
	}
	ox = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = ox
	goto aZ
a0:
	m.StepsLeft = b - 1
	oz = Fn7564(m, f, am, b5)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		h = c
		i = b5
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 15
		goto a
	}
	dM = oz
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	goto a5
a6:
	gT = 0
	oE = m.G1
	if oE == 2 {
		goto ed
	}
	dO = f
	dP = 16906969
	a8 = e
	gU = gT
ee:
	oN = m.G1
	if oN == 2 {
		goto ef
	}
	gV = gT
eg:
	oU = m.G1
	if oU == 0 {
		goto eh
	}
	dR = gU
ei:
	oW = m.G1
	gW = 0
	if base.B2i32(oW == gW)|base.B2i32(gV == gW) != 0 {
		goto ej
	}
	gX = a8
ek:
	oZ = m.G1
	if oZ == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o9 = m.G1
	if o9 == 1 {
		h = c
		i = dN
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 16
		goto a
	}
	gZ = gY
	goto a7
ed:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 16
	oI = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	oK = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	dO = oJ
	dP = oK
	a8 = oL
	gU = oM
	goto ee
em:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = 0
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dO
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dR
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 16
	gY = 0
	goto B
ef:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	gV = oT
	goto eg
eh:
	oV = m.G0
	dQ = oV - 16
	m.G0 = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = a8
	dR = dQ
	goto ei
ej:
	m.StepsLeft = b - 1
	oX = Fn7439(m, dO, dP, a8)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto em
	}
	gX = oX
	goto ek
el:
	m.G0 = dR + 16
	gY = gX
	goto B
a8:
	g0 = 1
	m.StepsLeft = b - 1
	pb = Fn7564(m, f, 16944777, g0)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == g0 {
		h = c
		i = dS
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = am
		q = d
		r = I
		s = ab
		t = ai
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 17
		goto a
	}
	b8 = pb
	goto a9
ba:
	if W != 0 {
		aJ = b8
		ax = am
		ay = ab
		az = ai
		goto d
	}
	pe = *(*int32)(unsafe.Add(a, uint32(X)))
	if pe == 0 {
		eB = c
		eC = b8
		eD = f
		eE = Q
		eF = S
		eG = R
		eH = am
		eI = I
		eJ = ab
		eK = ai
		eL = W
		eM = X
		eN = Y
		eO = Z
		eP = aa
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	pf = base.B2i32(aI <= Q)
	if aI <= Q {
		aJ = pf
		ax = aI
		ay = ab
		az = ai
		goto d
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if pg&32 == 0 {
		goto en
	}
	pi = *(*int32)(unsafe.Add(a, uint32(Z)))
	ca = *(*int32)(unsafe.Add(a, uint32(R+pi-36)))
	pj = base.B2i32(ca == -1)
	if ca == -1 {
		aJ = pj
		ax = aI
		ay = ab
		az = ca
		goto d
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aa)))
	dT = ca
	dU = pk
eo:
	pl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pm = *(*int32)(unsafe.Add(a, uint32(R+dU-36)))
	cb = pm - dT
	dV = dU
	a9 = pl
	ba = dT
	goto bb
en:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+R)))
	ph = base.B2i32(b9 == -1)
	if b9 == -1 {
		aJ = ph
		ax = aI
		ay = ab
		az = b9
		goto d
	}
	dT = b9
	dU = I + aI<<2
	goto eo
bc:
	po = m.G1
	if po == 2 {
		goto ep
	}
	cc = a9
	dX = ba
	cd = cb
eq:
	pw = m.G1
	if pw == 2 {
		goto er
	}
	dY = 0
es:
	pD = m.G1
	g1 = 0
	if base.B2i32(pD == g1)|base.B2i32(dY == g1) != 0 {
		goto et
	}
	ce = cd
eu:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(dY == 1) != 0 {
		goto ev
	}
ew:
	pI = m.G1
	if pI == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	pS = m.G1
	if pS == 1 {
		h = c
		i = cb
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = dV
		q = d
		r = I
		s = a9
		t = ba
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 18
		goto a
	}
	bb = g5
	goto bd
ep:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 12
	ps = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(dW)))
	pu = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	cc = pt
	dX = pu
	cd = pv
	goto eq
D:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = g4
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cc
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = g3
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 12
	g5 = 0
	goto C
er:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	dY = pC
	goto es
et:
	m.StepsLeft = b - 1
	pE = Fn7621(m, cc, dX, cd)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		g3 = cd
		g4 = 0
		goto D
	}
	ce = pE
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn7607(m, ce, cc)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	pH = m.G1
	if pH == g2 {
		g3 = ce
		g4 = g2
		goto D
	}
	goto ew
ex:
	g5 = ce
	goto C
be:
	g6 = base.B2i32(bb != 2)
	if bb != 2 {
		d1 = g6
		bc = bb
		cf = a9
		cg = ba
		goto bj
	}
	g7 = g6
	goto bf
bg:
	m.StepsLeft = b - 1
	pV = Fn7564(m, f, 16850099, 3)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		h = c
		i = aJ
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = ax
		q = d
		r = I
		s = ay
		t = az
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 19
		goto a
	}
	d0 = pV
	goto bh
bk:
	m.StepsLeft = b - 1
	pZ = Fn7659(m, bc)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		h = c
		i = d1
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cf
		t = cg
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 20
		goto a
	}
	ch = pZ
	goto bl
bm:
	m.StepsLeft = b - 1
	p2 = Fn7632(m, f, ch)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = c
		i = ch
		j = f
		k = Q
		l = S
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cf
		t = cg
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 21
		goto a
	}
	goto bn
bo:
	g9 = S + 8
	ha = R + 4
	ci = Q + 1
	hb = base.B2i32(d != ci)
	if d != ci {
		dK = hb
		Q = ci
		S = g9
		R = ha
		dL = d2
		ab = d3
		ai = d4
		goto aT
	}
	hc = hb
	hd = ci
	he = g9
	hf = ha
	goto bp
bq:
	hg = 1
	m.StepsLeft = b - 1
	p6 = Fn7564(m, f, 16940973, hg)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == hg {
		h = c
		i = cj
		j = f
		k = ck
		l = cl
		n = e
		o = cm
		p = cn
		q = d
		r = co
		s = cp
		t = cq
		u = cr
		v = cs
		w = ct
		x = cu
		y = cv
		z = 22
		goto a
	}
	hh = p6
	goto br
bs:
	cw = e + 44
	p9 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if p9 == 0 {
		goto E
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cw)))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = hj
	if hi == hj {
		goto E
	}
	hk = hi + 4
	qa = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, qa)
	a = m.M
	b = m.StepsLeft
E:
	hl = cw
	goto bt
bu:
	m.G0 = e + 48
	m.StepsLeft = b
	return cx
bw:
	hm = 0
	qd = m.G1
	if qd == 2 {
		goto ey
	}
	ey = d
	ho = hm
ez:
	qk = m.G1
	if qk == 2 {
		goto eA
	}
	hp = hm
eB:
	qr = m.G1
	if qr == 0 {
		goto eC
	}
	ez = ey
	eA = ho
eD:
	qu = m.G1
	hq = 0
	if base.B2i32(qu == hq)|base.B2i32(hp == hq) != 0 {
		goto eE
	}
eF:
	qw = m.G1
	if qw == 0 {
		goto eG
	}
eH:
	qG = m.G1
	if qG == 1 {
		h = ej
		i = ek
		j = el
		k = em
		l = en
		n = e
		o = eo
		p = ep
		q = d
		r = eq
		s = er
		t = es
		u = et
		v = eu
		w = ev
		x = ew
		y = ex
		z = 23
		goto a
	}
	goto bx
ey:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 8
	qh = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(hn)))
	qj = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ey = qi
	ho = qj
	goto ez
eI:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ez
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = eA
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 8
	goto eH
eA:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	hp = qq
	goto eB
eC:
	qs = m.G0
	cy = qs - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = ey
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = 8
	qt = *(*int32)(unsafe.Add(a, _consts[30]))
	ez = qt
	eA = cy
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn3992(m, ez, 16958657, eA)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		goto eI
	}
	goto eF
eG:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	qJ = *(*int32)(unsafe.Add(a, _consts[5]))
	eQ = qJ
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3992(m, eQ, 16909890, 0)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		h = eQ
		i = eC
		j = eD
		k = eE
		l = eF
		n = e
		o = eG
		p = eH
		q = d
		r = eI
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = eO
		y = eP
		z = 24
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fe, ff, fg, fh, fi, s, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, f, c, an, U, V, aV, cB, cC, cD, aW, aX, fu, fv, fw int32
	var fx, fy, fz, fA, g, fB, fC, cE, cF, fD, aY, ao, i, fE, cG, cH int32
	var cI, cJ, W, L, fF, cK, N, cL, fG, cM, aZ, cN, fH, fI, a0, a1 int32
	var cO, cP, cQ, cR, cS, a2, cT, cU, a3, cV, cW, a4, cX, cY, fJ, a5 int32
	var fK, cZ, O, fL, a6, a7, d, fM, c0, fN, fO, e, fP, fQ, a8, fR int32
	var c1, X, fS, c2, fT, ap, c3, fU, fV, fW, fX, fY, aq, fZ, f0, f1 int32
	var f2, z, a9, ba, bb, f3, f4, f5, f6, f7, f8, f9, ar, ga, c4, c5 int32
	var gb, gc, D, gd, c6, ge, c7, gf, c8, E, bc, gg, gh, c9, gi, da int32
	var gj, bd, gk, be, db, dc, dd, de, df, dg, dh, di, as, bf, dj, gl int32
	var dk, gm, gn, dl, gp, gq, bg, bh, bi, bj, bk, gr, gs, gt, gu, gv int32
	var gw, at, gx, gy, gz, dm, dn, gA, F, gB, do, gC, Y, au, gD, bl int32
	var gE, gF, gG, gH, gI, bm, gJ, gK, gL, t, dp, dq, gM, gN, gO, gP int32
	var gQ, gR, gS, dr, gT, gU, ds, bn, P, gV, gW, bo, gX, bp, dt, gY int32
	var gZ, bq, du, dv, g0, g1, br, dw, g2, g3, dx, av, dy, bs, g4, dz int32
	var g5, g6, bt, g7, Z, g8, dA, bu, g9, ha, hb, hc, hd, he, hf, bv int32
	var hg, hh, hi, dB, hj, G, hk, bw, hl, hm, hn, ho, hp, aw, hq, hr int32
	var hs, ht, aa, bx, dC, dD, hu, hv, hw, hx, hy, hz, hA, dE, hB, hC int32
	var dF, by, dG, hD, hE, dH, dI, bz, bA, ab, hF, dJ, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, ax, hO, hP, hQ, dK, hR, bB, hS, bC, bD, bE, hT int32
	var hU, hV, bF, hW, dL, ac, ay, hX, hY, az, hZ, bG, h0, h1, h2, h3 int32
	var h4, bH, h5, h6, h7, u, dM, dN, h8, h9, ia, ib, ic, id, ie, dO int32
	var ig, ih, dP, bI, Q, ii, ij, bJ, ik, bK, dQ, il, im, bL, dR, dS int32
	var in, io, bM, dT, ip, iq, dU, aA, dV, bN, ir, dW, is, it, bO, iu int32
	var ad, iv, dX, bP, iw, ix, iy, iz, iA, iB, iC, bQ, iD, iE, iF, dY int32
	var iG, R, iH, bR, iI, iJ, iK, iL, iM, aB, iN, iO, iP, iQ, ae, bS int32
	var dZ, d0, iR, iS, iT, iU, iV, iW, iX, d1, iY, iZ, d2, bT, d3, i0 int32
	var i1, d4, d5, bU, bV, af, i2, d6, i3, i4, i5, i6, i7, i8, i9, ja int32
	var aC, jb, jc, jd, d7, je, d8, jf, jg, d9, bW, ea, jh, H, eb, aD int32
	var ec, bX, ed, bY, bZ, ji, ee, aE, ag, jj, ef, jk, aF, jl, jm, b0 int32
	var jn, v, eg, b1, eh, S, T, jo, I, jp, ei, ej, jq, ek, b2, el int32
	var jr, js, b3, b4, em, en, eo, ep, eq, b5, er, es, b6, et, eu, b7 int32
	var ev, ew, jt, b8, ex, ey, b9, ah, ez, ju, ai, ca, A, jv, jw, jx int32
	var x, jy, aj, jz, eA, jA, aG, eB, jB, jC, jD, jE, jF, aH, jG, jH int32
	var jI, jJ, B, cb, cc, cd, jK, jL, jM, jN, jO, jP, jQ, aI, jR, eC int32
	var eD, jS, jT, J, jU, eE, jV, eF, jW, eG, K, ce, jX, jY, eH, jZ int32
	var eI, j0, cf, j1, cg, eJ, eK, eL, eM, eN, eO, eP, eQ, aJ, ch, eR int32
	var j2, eS, j3, j4, eT, j5, j6, ci, cj, ck, cl, cm, j7, j8, j9, ka int32
	var kb, kc, aK, kd, ke, kf, eU, kg, h, kh, eV, ki, aL, aM, kj, cn int32
	var kk, kl, km, kn, ko, aN, kp, kq, kr, ks, co, cp, eW, eX, kt, ku int32
	var kv, kw, kx, ky, kz, eY, kA, kB, eZ, cq, e0, kC, kD, e1, cr, ak int32
	var kE, e2, kF, kG, kH, kI, kJ, kK, kL, kM, aO, kN, kO, kP, e3, kQ int32
	var e4, kR, cs, kS, ct, cu, aP, kT, kU, aQ, aR, aS, kV, kW, kX, al int32
	var cv, kY, cw, kZ, k0, k1, k2, k3, aT, k4, k5, k6, k7, cx, cy, e5 int32
	var e6, k8, k9, la, lb, lc, ld, le, e7, lf, lg, e8, cz, e9, lh, li int32
	var fa, cA, am, lj, fb, lk, ll, lm, ln, lo, lp, lq, lr, aU, ls, lt int32
	var lu, lv, lw, lx, y, ly, j, k, l, n, o, p, q, r, lz, lA int32
	var lB, lC, lD, lE, w, lF, lG, lH int32
	var fc, fd int64
	C = 0
	fe = m.G1
	if fe == 2 {
		goto A
	}
	f = l0
	c = l1
	an = l2
	U = l3
	V = l4
	aV = C
	cB = C
	cC = C
	cD = C
	aW = C
	aX = C
B:
	fu = m.G1
	if fu == 2 {
		goto C
	}
	g = C
D:
	fB = m.G1
	if fB == 0 {
		goto E
	}
	aY = cB
	ao = cC
	i = cD
F:
	fE = m.G1
	if ao != 0 {
		goto G
	}
	cG = 1
H:
	if cG != 0 {
		goto I
	}
	v = f
	eg = aV
	b1 = aY
	eh = ao
	S = aW
	T = aX
J:
	jo = m.G1
	if jo == 0 {
		goto K
	}
	ai = eg
	ca = b1
	A = eh
L:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(g == 8) != 0 {
		goto M
	}
	x = ca
N:
	jy = m.G1
	if jy == 0 {
		goto O
	}
	aj = c
P:
	jz = m.G1
	if aj != 0 {
		goto Q
	}
	eA = 1
R:
	if eA == 0 {
		aQ = aj
		aR = ai
		aS = A
		goto c
	}
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 9) != 0 {
		goto S
	}
	h = ai
T:
	kh = m.G1
	if kh == 0 {
		goto U
	}
	aL = aj
	aM = A
V:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 10) != 0 {
		goto W
	}
	e4 = aL
X:
	kR = m.G1
	if kR == 0 {
		goto Y
	}
	cu = e4
	aP = aM
Z:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(g == 11) != 0 {
		goto aa
	}
ab:
	aQ = cu
	aR = h
	aS = aP
c:
	kV = m.G1
	if kV == 0 {
		goto ac
	}
	al = v
	cv = aQ
ad:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(g == 12) != 0 {
		goto ae
	}
af:
	lw = m.G1
	if lw == 0 {
		goto ag
	}
ah:
	y = x
b:
	ly = m.G1
	if ly == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 44
	fi = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = fj
	c = ft
	an = fk
	U = fl
	V = fm
	aV = fn
	cB = fp
	cC = fo
	cD = fq
	aW = fr
	aX = fs
	goto B
a:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = r
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = q
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 44
	m.StepsLeft = b
	return 0
C:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	g = fA
	goto D
E:
	fC = m.G0
	cE = fC - 16
	m.G0 = cE
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cF)
	fD = *(*int32)(unsafe.Add(a, _consts[58]))
	aY = cF
	ao = fD
	i = cE
	goto F
G:
	cG = fE
	goto H
I:
	cH = aV
	cI = aY
	cJ = ao
	W = aW
	L = aX
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	a6 = cH
	a7 = cI
	d = cJ
al:
	fM = m.G1
	c0 = 0
	if base.B2i32(fM == c0)|base.B2i32(g == c0) != 0 {
		goto am
	}
	e = a7
an:
	fP = m.G1
	if fP == 0 {
		goto ao
	}
	a8 = a6
ap:
	fR = m.G1
	if fR == 0 {
		goto aq
	}
	X = a8
ar:
	fS = m.G1
	if X != 0 {
		goto as
	}
	c2 = 1
at:
	if c2 != 0 {
		goto au
	}
	bC = X
	bD = W
	bE = L
av:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
	bF = bD
ax:
	hW = m.G1
	if hW == 0 {
		goto ay
	}
az:
	dL = bC
	ac = bF
	ay = bE
aA:
	hX = m.G1
	if hX == 0 {
		goto aB
	}
	az = dL
aC:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
	R = az
aE:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(g == 6) != 0 {
		goto aF
	}
	d8 = R
aG:
	jf = m.G1
	if jf == 0 {
		goto aH
	}
aI:
	d9 = d8
	bW = ac
	ea = ay
aJ:
	jh = m.G1
	if jh == 0 {
		goto aK
	}
	bX = d9
	ed = d
	bY = bW
	bZ = ea
aL:
	ji = m.G1
	if ji == 0 {
		goto aM
	}
	aE = f
	ag = ed
aN:
	jj = m.G1
	if jj == 0 {
		goto aO
	}
	aF = aE
aP:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(g == 7) != 0 {
		goto aQ
	}
aR:
	b0 = aF
h:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	v = b0
	eg = bX
	b1 = e
	eh = ag
	S = bY
	T = bZ
	goto J
ak:
	cK = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == cK {
		O = cK
		goto i
	}
	if N&1 != 0 {
		goto aT
	}
	aZ = 0
	cN = N + 20
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if fH&1 == aZ {
		goto aU
	}
	a0 = cN
aV:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 <= 0 {
		a5 = aZ
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	cP = 2
	cQ = cO + a1<<(uint(cP)%32)
	cR = 1
	cS = a1 - cR
	a2 = cS & c
	cT = *(*int32)(unsafe.Add(a, uint32(cQ+a2<<(uint(cP)%32))))
	if int32(uint32(cT)>>(uint(cR)%32)) != c {
		goto aW
	}
	cY = a2
aX:
	fJ = *(*int32)(unsafe.Add(a, uint32(cO+cY<<2)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fJ
	a5 = 1
j:
	fK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a5 != 0 {
		goto aY
	}
	cZ = 0
aZ:
	O = cZ
i:
	fL = base.B2i32(V == 0)
	if V == 0 {
		y = O
		goto b
	}
	if O != 0 {
		y = O
		goto b
	}
	a6 = fL
	a7 = O
	d = N
	goto al
aT:
	cL = N & -2
	fG = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	if fG == c {
		goto a0
	}
	cM = 0
a1:
	O = cM
	goto i
a0:
	cM = cL
	goto a1
aU:
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	a0 = fI
	goto aV
aW:
	cU = a2
	a3 = 1
	cV = cT
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&1 == 0 {
		a5 = aZ
		goto j
	}
	cW = 1
	a4 = (cU + a3) & cS
	cX = *(*int32)(unsafe.Add(a, uint32(cQ+a4<<2)))
	if c != int32(uint32(cX)>>(uint(cW)%32)) {
		cU = a4
		a3 = a3 + cW
		cV = cX
		goto a2
	}
	cY = a4
	goto aX
aY:
	cZ = fK
	goto aZ
am:
	m.StepsLeft = b - 1
	fN = Fn7401(m, c, f, an)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = f
		k = c
		l = a6
		n = a7
		o = d
		p = W
		q = L
		r = 0
		goto a
	}
	e = fN
	goto an
ao:
	fQ = base.B2i32(e == 0)
	if e == 0 {
		y = e
		goto b
	}
	a8 = fQ
	goto ap
aq:
	if d != 0 {
		X = base.B2i32(d&1 == 0)
		goto ar
	}
	c1 = e | 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c1
	d9 = a8
	bW = c1
	ea = L
	goto aJ
as:
	c2 = fS
	goto at
au:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 1) != 0 {
		goto a3
	}
	F = W
a4:
	gB = m.G1
	if gB == 0 {
		goto a5
	}
	Y = X
	au = L
a6:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 2) != 0 {
		goto a7
	}
	G = au
a8:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 3) != 0 {
		goto a9
	}
	bB = Y
ba:
	hS = m.G1
	if hS == 0 {
		dL = bB
		ac = F
		ay = G
		goto aA
	}
	bC = bB
	bD = F
	bE = G
	goto av
a3:
	ap = 0
	c3 = 2
	fU = m.G1
	if fU == c3 {
		goto bb
	}
	z = c3
	a9 = ap
	ba = ap
	bb = ap
bc:
	f3 = m.G1
	if f3 == 2 {
		goto bd
	}
	ar = ap
be:
	ga = m.G1
	c4 = 0
	if base.B2i32(ga == c4)|base.B2i32(ar == c4) != 0 {
		goto bf
	}
	D = bb
bg:
	gd = m.G1
	if gd == 0 {
		goto bh
	}
	E = a9
	bc = ba
bi:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(ar == 1) != 0 {
		goto bj
	}
	da = bc
bk:
	gj = m.G1
	if gj == 0 {
		goto bl
	}
	bd = da
bm:
	gk = m.G1
	if gk == 0 {
		goto bn
	}
	as = z
	bf = E
	dj = bd
bo:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(ar == 2) != 0 {
		goto bp
	}
	dl = as
bq:
	gp = m.G1
	if gp == 0 {
		goto br
	}
k:
	gq = m.G1
	if gq == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dn = 1
	gA = m.G1
	if gA == dn {
		j = f
		k = c
		l = X
		n = e
		o = d
		p = W
		q = L
		r = dn
		goto a
	}
	F = dm
	goto a4
bb:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	z = fZ
	a9 = f0
	ba = f2
	bb = f1
	goto bc
d:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bk
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	dm = 0
	goto l
bd:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ar = f9
	goto be
bf:
	c5 = 0
	m.StepsLeft = b - 1
	gb = Fn4472(m, c5, 16, 18083008)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bg = z
		bh = a9
		bi = ba
		bj = bb
		bk = c5
		goto d
	}
	D = gb
	goto bg
bh:
	c6 = D + 20
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	c7 = ge & 1
	if c7 != 0 {
		goto bt
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = gf
bu:
	E = c8
	bc = c7
	goto bi
bt:
	c8 = c6
	goto bu
bj:
	m.StepsLeft = b - 1
	gh = Fn6630(m, D)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gi = m.G1
	if gi == c9 {
		bg = z
		bh = E
		bi = bc
		bj = D
		bk = c9
		goto d
	}
	da = gh
	goto bk
bl:
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(E))) = fc
	bd = base.B2i32(z <= 0)
	goto bm
bn:
	if bd != 0 {
		goto k
	}
	be = 2
	db = 3
	dc = int32(uint32(z) >> (uint(db) % 32))
	dd = int32(uint32(int32(uint32(z)>>(uint(be)%32))|z|dc)>>(uint(be)%32)) | dc
	de = 4
	df = int32(uint32(dd)>>(uint(de)%32)) | dd
	dg = int32(uint32(df)>>8) | df
	dh = int32(uint32(dg) >> 16)
	di = (dh|dg)<<(uint(be)%32) + de
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	as = di << (uint(db) % 32)
	bf = E + 12
	dj = dh
	goto bo
bp:
	dk = 1
	m.StepsLeft = b - 1
	gm = Fn4474(m, dk, as)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == dk {
		bg = as
		bh = bf
		bi = dj
		bj = D
		bk = 2
		goto d
	}
	dl = gm
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dl
	goto k
bs:
	dm = D
	goto l
a5:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	do = d & -2
	gC = *(*int32)(unsafe.Add(a, uint32(do+4)))
	Y = do
	au = gC
	goto a6
a7:
	bl = 0
	gE = m.G1
	if gE == 2 {
		goto bv
	}
	t = au
	dp = bl
	dq = bl
bw:
	gM = m.G1
	if gM == 2 {
		goto bx
	}
	dr = bl
by:
	gT = m.G1
	if gT == 0 {
		goto bz
	}
	bn = dp
	P = dq
bA:
	gV = m.G1
	if gV == 0 {
		goto bB
	}
	bo = bn
bC:
	gX = m.G1
	if gX == 0 {
		goto bD
	}
	bs = bo
bE:
	g4 = m.G1
	dz = 0
	if base.B2i32(g4 == dz)|base.B2i32(dr == dz) != 0 {
		goto bF
	}
	bt = t
bG:
	g7 = m.G1
	if g7 == 0 {
		bu = bt
		goto m
	}
	Z = bt
e:
	g8 = m.G1
	if g8 != 0 {
		goto bH
	}
	dA = Z<<4 | 15
bI:
	bu = dA
m:
	g9 = m.G1
	if g9 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hj = m.G1
	if hj == 1 {
		j = f
		k = c
		l = Y
		n = e
		o = d
		p = F
		q = au
		r = 2
		goto a
	}
	G = dB
	goto a8
bv:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	gK = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	t = gJ
	dp = gL
	dq = gK
	goto bw
bK:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = P
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	dB = 0
	goto n
bx:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	dr = gS
	goto by
bz:
	gU = m.G0
	ds = gU - 16
	m.G0 = ds
	bn = base.B2i32(uint32(t) < 175)
	P = ds
	goto bA
bB:
	if bn != 0 {
		bu = t
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = base.B2i32(uint32(gW) <= uint32(t))
	goto bC
bD:
	if bo != 0 {
		Z = t
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bp
	dt = bp + 20
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if gY&1 == 0 {
		goto bL
	}
	bq = dt
bM:
	du = 0
	dv = int32(uint32(t) >> 9)
	g0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(g0) <= uint32(dv) {
		av = du
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = *(*int32)(unsafe.Add(a, uint32(g1+dv<<2)))
	if br == 0 {
		av = du
		goto o
	}
	dw = br + 20
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(br+16))))
	if g2&1 != 0 {
		goto bN
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = g3
bO:
	av = dx + t&511<<3 + 8
o:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = P + 12
	if av == 0 {
		Z = t
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == 0 {
		Z = t
		goto e
	}
	bs = dy
	goto bE
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	bq = gZ
	goto bM
bN:
	dx = dw
	goto bO
bF:
	m.StepsLeft = b - 1
	g5 = Fn7931(m, bs)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto bK
	}
	bt = g5
	goto bG
bH:
	dA = Z
	goto bI
bJ:
	m.G0 = P + 16
	dB = bu
	goto n
a9:
	bw = 0
	hl = m.G1
	if hl == 2 {
		goto bP
	}
	aa = F
	bx = Y
	dC = bw
	dD = bw
bQ:
	hu = m.G1
	if hu == 2 {
		goto bR
	}
	dE = bw
bS:
	hB = m.G1
	if hB == 0 {
		goto bT
	}
	bz = aa
	bA = dC
	ab = dD
bU:
	hF = m.G1
	dJ = 0
	if base.B2i32(hF == dJ)|base.B2i32(dE == dJ) != 0 {
		goto bV
	}
bW:
	hH = m.G1
	if hH == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hR = m.G1
	if hR == 1 {
		j = f
		k = c
		l = Y
		n = e
		o = d
		p = F
		q = G
		r = 3
		goto a
	}
	bB = dK
	goto ba
bP:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 16
	hp = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(aw)))
	hr = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aa = hq
	bx = hr
	dC = ht
	dD = hs
	goto bQ
bY:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bA
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 16
	dK = 0
	goto p
bR:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	dE = hA
	goto bS
bT:
	hC = m.G0
	dF = 16
	by = hC - dF
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aa
	dG = aa + 20
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dF))))
	if hD&1 == 0 {
		goto bZ
	}
	dH = dG
b0:
	if 174 < uint32(G) {
		goto b1
	}
	dI = G
b2:
	bz = dI
	bA = dH
	ab = by
	goto bU
bZ:
	hE = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = hE
	goto b0
b1:
	dI = int32(uint32(G) >> 4)
	goto b2
bV:
	m.StepsLeft = b - 1
	Fn7975(m, bA, bz, bx)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto bY
	}
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	m.G0 = ab + 16
	dK = 1
	goto p
aw:
	m.StepsLeft = b - 1
	hU = Fn7983(m, d)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = f
		k = c
		l = bC
		n = e
		o = d
		p = bD
		q = bE
		r = 4
		goto a
	}
	bF = hU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bF
	goto az
aB:
	hY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	az = hY
	goto aC
aD:
	bG = 0
	h0 = m.G1
	if h0 == 2 {
		goto b3
	}
	u = az
	dM = bG
	dN = bG
b4:
	h8 = m.G1
	if h8 == 2 {
		goto b5
	}
	dO = bG
b6:
	ig = m.G1
	if ig == 0 {
		goto b7
	}
	bI = dM
	Q = dN
b8:
	ii = m.G1
	if ii == 0 {
		goto b9
	}
	bJ = bI
ca:
	ik = m.G1
	if ik == 0 {
		goto cb
	}
	bN = bJ
cc:
	ir = m.G1
	dW = 0
	if base.B2i32(ir == dW)|base.B2i32(dO == dW) != 0 {
		goto cd
	}
	bO = u
ce:
	iu = m.G1
	if iu == 0 {
		bP = bO
		goto q
	}
	ad = bO
f:
	iv = m.G1
	if iv != 0 {
		goto cf
	}
	dX = ad<<4 | 15
cg:
	bP = dX
q:
	iw = m.G1
	if iw == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iG = m.G1
	if iG == 1 {
		j = f
		k = c
		l = az
		n = e
		o = d
		p = ac
		q = ay
		r = 5
		goto a
	}
	R = dY
	goto aE
b3:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	u = h5
	dM = h7
	dN = h6
	goto b4
ci:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = u
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = Q
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	dY = 0
	goto r
b5:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	dO = ie
	goto b6
b7:
	ih = m.G0
	dP = ih - 16
	m.G0 = dP
	bI = base.B2i32(uint32(u) < 175)
	Q = dP
	goto b8
b9:
	if bI != 0 {
		bP = u
		goto q
	}
	ij = *(*int32)(unsafe.Add(a, _consts[6]))
	bJ = base.B2i32(uint32(ij) <= uint32(u))
	goto ca
cb:
	if bJ != 0 {
		ad = u
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bK
	dQ = bK + 20
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	if il&1 == 0 {
		goto cj
	}
	bL = dQ
ck:
	dR = 0
	dS = int32(uint32(u) >> 9)
	in = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(in) <= uint32(dS) {
		aA = dR
		goto s
	}
	io = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(io+dS<<2)))
	if bM == 0 {
		aA = dR
		goto s
	}
	dT = bM + 20
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if ip&1 != 0 {
		goto cl
	}
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = iq
cm:
	aA = dU + u&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	if aA == 0 {
		ad = u
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dV == 0 {
		ad = u
		goto f
	}
	bN = dV
	goto cc
cj:
	im = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bL = im
	goto ck
cl:
	dU = dT
	goto cm
cd:
	m.StepsLeft = b - 1
	is = Fn7931(m, bN)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto ci
	}
	bO = is
	goto ce
cf:
	dX = ad
	goto cg
ch:
	m.G0 = Q + 16
	dY = bP
	goto r
aF:
	bR = 0
	iI = m.G1
	if iI == 2 {
		goto cn
	}
	ae = ac
	bS = e
	dZ = bR
	d0 = bR
co:
	iR = m.G1
	if iR == 2 {
		goto cp
	}
	d1 = bR
cq:
	iY = m.G1
	if iY == 0 {
		goto cr
	}
	bU = ae
	bV = dZ
	af = d0
cs:
	i2 = m.G1
	d6 = 0
	if base.B2i32(i2 == d6)|base.B2i32(d1 == d6) != 0 {
		goto ct
	}
cu:
	i4 = m.G1
	if i4 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	je = m.G1
	if je == 1 {
		j = f
		k = c
		l = R
		n = e
		o = d
		p = ac
		q = ay
		r = 6
		goto a
	}
	d8 = d7
	goto aG
cn:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	iO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ae = iN
	bS = iO
	dZ = iQ
	d0 = iP
	goto co
cw:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bV
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 16
	d7 = 0
	goto t
cp:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	d1 = iX
	goto cq
cr:
	iZ = m.G0
	d2 = 16
	bT = iZ - d2
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ae
	d3 = ae + 20
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d2))))
	if i0&1 == 0 {
		goto cx
	}
	d4 = d3
cy:
	if 174 < uint32(R) {
		goto cz
	}
	d5 = R
cA:
	bU = d5
	bV = d4
	af = bT
	goto cs
cx:
	i1 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = i1
	goto cy
cz:
	d5 = int32(uint32(R) >> 4)
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn7975(m, bV, bU, bS)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto cw
	}
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	m.G0 = af + 16
	d7 = 1
	goto t
aH:
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jg)
	goto aI
aK:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = base.B2i32(d == H)
	if d == H {
		goto cB
	}
	aD = H
cC:
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	ec = base.B2i32(H != d)
	if H != d {
		cH = H
		cI = e
		cJ = ec
		W = aD
		L = eb
		goto aj
	}
	bX = H
	ed = ec
	bY = aD
	bZ = eb
	goto aL
cB:
	aD = bW
	goto cC
aM:
	ee = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = base.B2i32(ee == 0)
	ag = ee
	goto aN
aO:
	if aE != 0 {
		b0 = aE
		goto h
	}
	ef = ag & 3
	if ef != 0 {
		b0 = ef
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, _consts[63]))
	aF = jk
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4466(m, aF, ag)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		j = aF
		k = c
		l = bX
		n = e
		o = ag
		p = bY
		q = bZ
		r = 7
		goto a
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	y = e
	goto b
K:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	jp = base.B2i32(I == 0)
	if I == 0 {
		b9 = jp
		ah = b1
		goto u
	}
	if I&1 != 0 {
		goto cD
	}
	b2 = 0
	el = I + 20
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if jr&1 == b2 {
		goto cE
	}
	b3 = el
cF:
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 <= 0 {
		b8 = b2
		goto v
	}
	em = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	en = 2
	eo = em + b4<<(uint(en)%32)
	ep = 1
	eq = b4 - ep
	b5 = eq & c
	er = *(*int32)(unsafe.Add(a, uint32(eo+b5<<(uint(en)%32))))
	if int32(uint32(er)>>(uint(ep)%32)) != c {
		goto cG
	}
	ew = b5
cH:
	jt = *(*int32)(unsafe.Add(a, uint32(em+ew<<2)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = jt
	b8 = 1
v:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b8 != 0 {
		goto cI
	}
	ey = 0
cJ:
	b9 = ex
	ah = ey
u:
	if V == 0 {
		y = ah
		goto b
	}
	if ah != 0 {
		y = ah
		goto b
	}
	ez = 0
	ju = *(*int32)(unsafe.Add(a, _consts[64]))
	if 524286 < uint32(ju) {
		y = ez
		goto b
	}
	ai = b9
	ca = ez
	A = I
	goto L
cD:
	ei = I & -2
	ej = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	jq = base.B2i32(ej == c)
	if ej == c {
		goto cK
	}
	ek = 0
cL:
	b9 = jq
	ah = ek
	goto u
cK:
	ek = ei
	goto cL
cE:
	js = *(*int32)(unsafe.Add(a, uint32(el)))
	b3 = js
	goto cF
cG:
	es = b5
	b6 = 1
	et = er
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et&1 == 0 {
		b8 = b2
		goto v
	}
	eu = 1
	b7 = (es + b6) & eq
	ev = *(*int32)(unsafe.Add(a, uint32(eo+b7<<2)))
	if c != int32(uint32(ev)>>(uint(eu)%32)) {
		es = b7
		b6 = b6 + eu
		et = ev
		goto cM
	}
	ew = b7
	goto cH
cI:
	ey = ex
	goto cJ
M:
	m.StepsLeft = b - 1
	jw = Fn7401(m, c, v, an)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		j = v
		k = c
		l = ai
		n = ca
		o = A
		p = S
		q = T
		r = 8
		goto a
	}
	x = jw
	goto N
O:
	if A != 0 {
		aj = base.B2i32(A&1 == 0)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x | 1
	y = x
	goto b
Q:
	eA = jz
	goto R
S:
	aG = 0
	eB = 2
	jB = m.G1
	if jB == eB {
		goto cN
	}
	B = eB
	cb = aG
	cc = aG
	cd = aG
cO:
	jK = m.G1
	if jK == 2 {
		goto cP
	}
	aI = aG
cQ:
	jR = m.G1
	eC = 0
	if base.B2i32(jR == eC)|base.B2i32(aI == eC) != 0 {
		goto cR
	}
	J = cd
cS:
	jU = m.G1
	if jU == 0 {
		goto cT
	}
	K = cb
	ce = cc
cU:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aI == 1) != 0 {
		goto cV
	}
	eI = ce
cW:
	j0 = m.G1
	if j0 == 0 {
		goto cX
	}
	cf = eI
cY:
	j1 = m.G1
	if j1 == 0 {
		goto cZ
	}
	aJ = B
	ch = K
	eR = cf
c0:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(aI == 2) != 0 {
		goto c1
	}
	eT = aJ
c2:
	j5 = m.G1
	if j5 == 0 {
		goto c3
	}
w:
	j6 = m.G1
	if j6 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kg = m.G1
	if kg == 1 {
		j = v
		k = aj
		l = ai
		n = x
		o = A
		p = S
		q = T
		r = 9
		goto a
	}
	h = eU
	goto T
cN:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(aH)))
	jH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = jG
	cb = jH
	cc = jJ
	cd = jI
	goto cO
g:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = cm
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cl
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	eU = 0
	goto x
cP:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	aI = jQ
	goto cQ
cR:
	eD = 0
	m.StepsLeft = b - 1
	jS = Fn4472(m, eD, 16, 18083008)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		ci = B
		cj = cb
		ck = cc
		cl = cd
		cm = eD
		goto g
	}
	J = jS
	goto cS
cT:
	eE = J + 20
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	eF = jV & 1
	if eF != 0 {
		goto c5
	}
	jW = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = jW
c6:
	K = eG
	ce = eF
	goto cU
c5:
	eG = eE
	goto c6
cV:
	m.StepsLeft = b - 1
	jY = Fn6630(m, J)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jZ = m.G1
	if jZ == eH {
		ci = B
		cj = K
		ck = ce
		cl = J
		cm = eH
		goto g
	}
	eI = jY
	goto cW
cX:
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = fd
	*(*int64)(unsafe.Add(a, uint32(K))) = fd
	cf = base.B2i32(B <= 0)
	goto cY
cZ:
	if cf != 0 {
		goto w
	}
	cg = 2
	eJ = 3
	eK = int32(uint32(B) >> (uint(eJ) % 32))
	eL = int32(uint32(int32(uint32(B)>>(uint(cg)%32))|B|eK)>>(uint(cg)%32)) | eK
	eM = 4
	eN = int32(uint32(eL)>>(uint(eM)%32)) | eL
	eO = int32(uint32(eN)>>8) | eN
	eP = int32(uint32(eO) >> 16)
	eQ = (eP|eO)<<(uint(cg)%32) + eM
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	aJ = eQ << (uint(eJ) % 32)
	ch = K + 12
	eR = eP
	goto c0
c1:
	eS = 1
	m.StepsLeft = b - 1
	j3 = Fn4474(m, eS, aJ)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == eS {
		ci = aJ
		cj = ch
		ck = eR
		cl = J
		cm = 2
		goto g
	}
	eT = j3
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(ch))) = eT
	goto w
c4:
	eU = J
	goto x
U:
	eV = A & -2
	ki = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	aL = ki
	aM = eV
	goto V
W:
	cn = 0
	kk = m.G1
	if kk == 2 {
		goto c7
	}
	co = aL
	cp = aM
	eW = cn
	eX = cn
c8:
	kt = m.G1
	if kt == 2 {
		goto c9
	}
	eY = cn
da:
	kA = m.G1
	if kA == 0 {
		goto db
	}
	cr = eW
	ak = eX
dc:
	kE = m.G1
	e2 = 0
	if base.B2i32(kE == e2)|base.B2i32(eY == e2) != 0 {
		goto dd
	}
de:
	kG = m.G1
	if kG == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kQ = m.G1
	if kQ == 1 {
		j = v
		k = aL
		l = h
		n = x
		o = aM
		p = S
		q = T
		r = 10
		goto a
	}
	e4 = e3
	goto X
c7:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 16
	ko = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	co = kp
	cp = kq
	eW = ks
	eX = kr
	goto c8
dg:
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = 0
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 4
	kM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = co
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cr
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 16
	e3 = 0
	goto y
c9:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	eY = kz
	goto da
db:
	kB = m.G0
	eZ = 16
	cq = kB - eZ
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = h
	e0 = h + 20
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(h+eZ))))
	if kC&1 != 0 {
		goto dh
	}
	kD = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = kD
di:
	cr = e1
	ak = cq
	goto dc
dh:
	e1 = e0
	goto di
dd:
	m.StepsLeft = b - 1
	Fn7975(m, cr, co, cp)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		goto dg
	}
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	m.G0 = ak + 16
	e3 = 1
	goto y
Y:
	cs = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	kS = base.B2i32(h == 0)
	if h == 0 {
		aQ = kS
		aR = h
		aS = cs
		goto c
	}
	ct = h & 3
	if ct != 0 {
		aQ = ct
		aR = h
		aS = cs
		goto c
	}
	cu = ct
	aP = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4466(m, aP, h)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		j = v
		k = cu
		l = h
		n = x
		o = aP
		p = S
		q = T
		r = 11
		goto a
	}
	goto ab
ac:
	kW = *(*int32)(unsafe.Add(a, uint32(x+4)))
	kX = *(*int32)(unsafe.Add(a, uint32(v)))
	al = kX
	cv = kW
	goto ad
ae:
	cw = 0
	kZ = m.G1
	if kZ == 2 {
		goto dj
	}
	cx = cv
	cy = x
	e5 = cw
	e6 = cw
dk:
	k8 = m.G1
	if k8 == 2 {
		goto dl
	}
	e7 = cw
dm:
	lf = m.G1
	if lf == 0 {
		goto dn
	}
	cA = e5
	am = e6
do:
	lj = m.G1
	fb = 0
	if base.B2i32(lj == fb)|base.B2i32(e7 == fb) != 0 {
		goto dp
	}
dq:
	ll = m.G1
	if ll == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lv = m.G1
	if lv == 1 {
		j = al
		k = cv
		l = aR
		n = x
		o = aS
		p = S
		q = T
		r = 12
		goto a
	}
	goto af
dj:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 16
	k3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	cx = k4
	cy = k5
	e5 = k7
	e6 = k6
	goto dk
ds:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cA
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 16
	goto z
dl:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	e7 = le
	goto dm
dn:
	lg = m.G0
	e8 = 16
	cz = lg - e8
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = al
	e9 = al + 20
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(al+e8))))
	if lh&1 != 0 {
		goto dt
	}
	li = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = li
du:
	cA = fa
	am = cz
	goto do
dt:
	fa = e9
	goto du
dp:
	m.StepsLeft = b - 1
	Fn7975(m, cA, cx, cy)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto ds
	}
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = am + 12
	m.G0 = am + 16
	goto z
ag:
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(lx)
	goto ah
ai:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
}
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c8, c9, da, db, dc, k, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, g, f, ao, bD, bE, bF, Z, a3, bG, bH, a4, a5 int32
	var aa, dq, dr, ds, dt, du, dv, dw, s, dx, dy, ap, dz, dA, dB, bI int32
	var bJ, aq, a6, v, i, n, dC, bK, a7, dD, bL, dE, dF, ar, dG, bM int32
	var bN, bO, dH, dI, a8, dJ, dK, bP, a9, ab, c, d, dL, dM, bQ, ba int32
	var j, dN, dO, bR, dP, bb, dQ, bc, dR, bS, bT, bd, bU, be, bV, ac int32
	var as, dS, bf, bW, dT, r, t, ad, K, dU, bX, dV, dW, bY, bZ, b0 int32
	var at, bg, b1, Q, dX, au, b2, av, aw, dY, dZ, d0, ax, d1, b3, d2 int32
	var b4, b5, L, d3, b6, b7, ae, bh, b8, d4, ay, b9, az, aA, d5, d6 int32
	var d7, aB, d8, ca, d9, aC, cb, cc, ea, N, af, ag, aD, ah, eb, ec int32
	var ed, aE, ee, aF, ai, u, aG, cd, aH, aI, aj, aJ, ef, aK, ak, eg int32
	var eh, ei, aL, ej, ek, aM, R, e, bi, o, aN, S, aO, el, em, en int32
	var bj, T, U, ce, bk, cf, cg, ch, ci, eo, cj, ck, cl, bl, V, cm int32
	var ep, aP, eq, er, es, cn, co, bm, bn, cp, cq, cr, cs, ct, cu, aQ int32
	var cv, bo, aR, O, aS, al, cw, aT, cx, aU, et, bp, cy, cz, cA, cB int32
	var p, eu, W, cC, bq, cD, cE, cF, cG, ev, cH, cI, cJ, br, X, cK int32
	var ew, aV, ex, ey, ez, cL, cM, bs, bt, cN, cO, cP, cQ, cR, cS, aW int32
	var cT, bu, aX, Y, bv, bw, cU, aY, cV, aZ, eA, cW, cX, cY, bx, am int32
	var eB, cZ, eC, c0, c1, eD, c2, a0, a1, eE, eF, eG, w, eH, by, eI int32
	var a2, eJ, eK, eL, an, eM, c3, bz, c4, bA, bB, bC, eN, c5, c6, P int32
	var x, eO, c7, h, eP, y, z, A, B, C, D, E, F, G, H, I int32
	var J, eQ, eR, eS, eT, eU, eV, l, eW, eX, eY int32
	q = 0
	c8 = m.G1
	if c8 == 2 {
		goto o
	}
	g = l0
	f = l1
	ao = l2
	bD = q
	bE = q
	bF = q
	Z = q
	a3 = q
	bG = q
	bH = q
	a4 = q
	a5 = q
	aa = q
p:
	dq = m.G1
	if dq == 2 {
		goto q
	}
	s = q
r:
	dx = m.G1
	if dx == 0 {
		goto s
	}
	aq = bD
	a6 = bE
	v = bF
	i = bG
	n = bH
t:
	dC = m.G1
	if aq != 0 {
		goto u
	}
	bK = 1
v:
	a7 = 0
	dD = m.G1
	if base.B2i32(dD == a7)|base.B2i32(s == a7) != 0 {
		goto w
	}
	bL = a7
x:
	if bL != 0 {
		goto y
	}
	ar = a6
z:
	dG = m.G1
	if dG == 0 {
		goto A
	}
	a9 = aq
	ab = ar
	c = a3
	d = a4
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	ba = a9
	j = a5
D:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
	bb = ab
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bc = base.B2i32(bb == 0)
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	ac = ba
	as = bc
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	r = as
	t = v
	ad = Z
	K = aa
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	b0 = g
	at = ad
N:
	bg = b0
	b1 = f
	Q = ac
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto P
	}
	av = bg
	aw = b1
Q:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(s == 2) != 0 {
		goto R
	}
	ax = Q
S:
	d1 = m.G1
	if ax != 0 {
		goto T
	}
	b3 = 1
U:
	if b3 == 0 {
		bg = av
		b1 = aw
		Q = ax
		goto O
	}
	d2 = m.G1
	if d2 == 0 {
		h = r
		goto a
	}
	b4 = av
	b5 = aw
	L = ax
V:
	d3 = m.G1
	if d3 == 0 {
		goto W
	}
	b6 = b4
	b7 = b5
X:
	ae = b6
	bh = b7
	b8 = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	az = bh
	aA = b8
aa:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 3) != 0 {
		goto ab
	}
	aB = ae
ac:
	d8 = m.G1
	if aB != 0 {
		goto ad
	}
	ca = 1
ae:
	if ca == 0 {
		ae = aB
		bh = az
		b8 = aA
		goto Y
	}
	d9 = m.G1
	if d9 == 0 {
		h = r
		goto a
	}
	aC = aB
	cb = az
	cc = aA
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	N = aC
	af = cb
	ag = L
	aD = at
	ah = cc
e:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(s == 4) != 0 {
		goto ah
	}
	aE = aD
ai:
	ee = m.G1
	if ee == 0 {
		goto aj
	}
	ai = N
	u = af
	aG = ag
	cd = r
	aH = t
	aI = aE
	aj = ah
	aJ = K
ak:
	ef = m.G1
	if ef == 0 {
		goto al
	}
	ak = cd
am:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(s == 5) != 0 {
		goto an
	}
	aL = ai
ao:
	ej = m.G1
	if ej == 0 {
		goto ap
	}
	aM = aL
	R = u
	e = aG
	bi = ak
	o = aH
	aN = aI
	S = aj
	aO = aJ
f:
	el = m.G1
	if el == 0 {
		goto aq
	}
	a0 = aM
	a1 = bi
ar:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(s == 6) != 0 {
		goto as
	}
	w = a0
at:
	eH = m.G1
	if eH == 0 {
		goto au
	}
	a2 = R
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(s == 7) != 0 {
		goto aw
	}
	an = a2
ax:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
	bA = w
	bB = an
	bC = a1
g:
	eN = m.G1
	if eN == 0 {
		goto az
	}
	c5 = bA
	c6 = bC
aA:
	P = c5
	x = c6
c:
	eO = m.G1
	if eO == 0 {
		goto aB
	}
	c7 = x
aC:
	h = c7
a:
	eP = m.G1
	if eP == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 52
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	df = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	di = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	do = *(*int32)(unsafe.Add(a, uint32(k)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = dd
	f = dp
	ao = de
	bD = dg
	bE = df
	bF = di
	Z = dn
	a3 = dj
	bG = dk
	bH = dh
	a4 = dl
	a5 = dm
	aa = do
	goto p
b:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = J
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = I
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 52
	m.StepsLeft = b
	return 0
q:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	s = dw
	goto r
s:
	dy = m.G0
	ap = dy - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	dz = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = 127
	bJ = int32(uint32(dB)>>22) & bI
	aq = base.B2i32(bJ != bI)
	a6 = bJ
	v = dA
	i = dz
	n = ap
	goto t
u:
	bK = dC
	goto v
w:
	bL = bK
	goto x
y:
	m.StepsLeft = b - 1
	dE = Fn3567(m, g)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		y = g
		z = f
		A = aq
		B = a6
		C = v
		D = Z
		E = a3
		F = i
		G = a4
		H = a5
		I = aa
		J = 0
		goto b
	}
	ar = dE
	goto z
A:
	bM = g + 16
	bN = 0
	if ar < bN {
		a8 = bN
		goto h
	}
	bO = ar & 16777215
	dH = *(*int32)(unsafe.Add(a, _consts[65]))
	if dH <= bO {
		a8 = 0
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[66])))
	a8 = dI
h:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dJ&32 != 0 {
		goto aE
	}
	bP = bM
aF:
	a9 = base.B2i32(f == -2147483648)
	ab = 0
	c = bP
	d = a8
	goto B
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(bM)))
	bP = dK
	goto aF
C:
	if a9 != 0 {
		h = ab
		goto a
	}
	dM = base.B2i32(v < 0)
	if v < 0 {
		h = ab
		goto a
	}
	if i != 0 {
		goto aG
	}
	bQ = 0
aH:
	ba = dM
	j = bQ
	goto D
aG:
	bQ = v
	goto aH
E:
	m.StepsLeft = b - 1
	dO = Fn7601(m, g)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dP = m.G1
	if dP == bR {
		y = g
		z = f
		A = ba
		B = ab
		C = v
		D = Z
		E = c
		F = i
		G = d
		H = j
		I = aa
		J = bR
		goto b
	}
	bb = dO
	goto F
G:
	bc = bb
	goto H
I:
	if bc != 0 {
		ac = c + i
		as = base.B2i32(0 <= f)
		goto J
	}
	if i < f {
		goto aI
	}
	if f < 0 {
		goto aJ
	}
	bd = f
aK:
	bU = 0
	be = i - bd
	if be < bU {
		h = bU
		goto a
	}
	if uint32(j) < uint32(be) {
		goto aL
	}
	bV = be
aM:
	P = bd + c
	x = bV
	goto c
aI:
	h = 0
	goto a
aJ:
	bS = 0
	bT = f + i
	if bT < bS {
		h = bS
		goto a
	}
	bd = bT
	goto aK
aL:
	bV = j
	goto aM
K:
	if as != 0 {
		ai = g
		u = f
		aG = ac
		cd = as
		aH = v
		aI = Z
		aj = i
		aJ = aa
		goto ak
	}
	bf = 0 - f
	if uint32(j) < uint32(bf) {
		goto aN
	}
	bW = bf
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 0
	t = bW
	ad = bf
	K = base.B2i32(dT&3145728 != 2097152)
	goto L
aN:
	bW = j
	goto aO
M:
	if K != 0 {
		N = g
		af = f
		ag = ac
		aD = ad
		ah = i
		goto e
	}
	bX = 8
	dV = base.I32_div_s(i, bX)
	dW = *(*int32)(unsafe.Add(a, uint32(d+bX)))
	bY = base.I32_div_s(dV, dW)
	bZ = base.B2i32(bY <= ad)
	if bY <= ad {
		N = g
		af = f
		ag = ac
		aD = bZ
		ah = i
		goto e
	}
	b0 = 1 - f
	at = bZ
	goto N
P:
	au = bg - 1
	b2 = base.B2i32(au <= t)
	if au <= t {
		b4 = au
		b5 = b2
		L = Q
		goto V
	}
	av = au
	aw = b2
	goto Q
R:
	m.StepsLeft = b - 1
	dZ = Fn7104(m, d, c, Q, Q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		y = av
		z = aw
		A = Q
		B = r
		C = t
		D = at
		E = c
		F = i
		G = d
		H = j
		I = K
		J = 2
		goto b
	}
	ax = dZ
	goto S
T:
	b3 = d1
	goto U
W:
	if L == 0 {
		h = r
		goto a
	}
	b6 = L
	b7 = t + 1
	goto X
Z:
	ay = bh - 1
	b9 = base.B2i32(ay <= 0)
	if ay <= 0 {
		aC = ae
		cb = ay
		cc = b9
		goto af
	}
	az = ay
	aA = b9
	goto aa
ab:
	m.StepsLeft = b - 1
	d6 = Fn7104(m, d, c, ae, L)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		y = ae
		z = az
		A = L
		B = r
		C = t
		D = at
		E = c
		F = aA
		G = d
		H = j
		I = K
		J = 3
		goto b
	}
	aB = d6
	goto ac
ad:
	ca = d8
	goto ae
ag:
	P = aC
	x = L - aC
	goto c
ah:
	m.StepsLeft = b - 1
	ec = Fn7600(m, N, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		y = N
		z = af
		A = ag
		B = r
		C = t
		D = aD
		E = c
		F = ah
		G = d
		H = j
		I = K
		J = 4
		goto b
	}
	aE = ec
	goto ai
aj:
	aF = af + aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aF
	if aF < 0 {
		h = r
		goto a
	}
	if j != 0 {
		aM = N
		R = aF
		e = ag
		bi = r
		o = t
		aN = aE
		S = ah
		aO = K
		goto f
	}
	bA = N
	bB = aF
	bC = r
	goto g
al:
	aK = 0
	if base.B2i32(u != aK)&base.B2i32(aj < u) != 0 {
		h = aK
		goto a
	}
	if j != 0 {
		aM = ai
		R = u
		e = aG
		bi = aK
		o = aH
		aN = aI
		S = aj
		aO = aJ
		goto f
	}
	ak = aK
	goto am
an:
	m.StepsLeft = b - 1
	eh = Fn7600(m, ai, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		y = ai
		z = u
		A = aG
		B = ak
		C = aH
		D = aI
		E = c
		F = aj
		G = d
		H = j
		I = aJ
		J = 5
		goto b
	}
	aL = eh
	goto ao
ap:
	ek = base.B2i32(u <= aL)
	if u <= aL {
		bA = ek
		bB = u
		bC = ak
		goto g
	}
	h = ak
	goto a
aq:
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if em&3145728 != 2097152 {
		goto i
	}
	en = *(*int32)(unsafe.Add(a, _consts[67]))
	if d != en {
		goto i
	}
	bj = n + 4
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	if e-c < 9 {
		goto aP
	}
	if T < 9 {
		goto aQ
	}
	U = (c + 3) & -4
	if uint32(U) <= uint32(c) {
		bm = T
		goto j
	}
	ce = (U - c) & 3
	if ce == 0 {
		goto aR
	}
	bk = c
	cf = T
	cg = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = bk + ch
	eo = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	cj = cf - base.B2i32(-65 < eo)
	ck = cg - ch
	if ck != 0 {
		bk = ci
		cf = cj
		cg = ck
		goto aS
	}
	cl = ci
	bl = cj
aT:
	if 4294967292 < uint32(c-U) {
		bm = bl
		goto j
	}
	V = cl
	cm = bl
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = -65
	eq = int32(*(*int8)(unsafe.Add(a, uint32(V+1))))
	er = int32(*(*int8)(unsafe.Add(a, uint32(V+2))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(V+3))))
	cn = cm - base.B2i32(aP < ep) - base.B2i32(aP < eq) - base.B2i32(aP < er) - base.B2i32(aP < es)
	co = V + 4
	if co != U {
		V = co
		cm = cn
		goto aU
	}
	bm = cn
j:
	bn = U
	cp = U
	cq = bm
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	cs = 7
	ct = (int32(uint32(cr)>>6) | int32(uint32(cr^-1)>>(uint(cs)%32))) & 16843009
	cu = int32(uint32(ct)>>8) + ct
	aQ = cq - (int32(uint32(cu)>>16)+cu)&cs
	cv = 4
	bo = cp + cv
	aR = bn + cv
	if uint32(e&-4) <= uint32(aR) {
		O = aR
		aS = bo
		al = aQ
		goto d
	}
	if 3 < aQ {
		bn = aR
		cp = bo
		cq = aQ
		goto aV
	}
	O = aR
	aS = bo
	al = aQ
d:
	if uint32(O) < uint32(e) {
		goto aW
	}
	cA = O
	cB = al
aX:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cB
	p = cA
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < eu {
		h = 0
		goto a
	}
	if o < 9 {
		goto k
	}
	if e-p < 9 {
		goto k
	}
	W = (p + 3) & -4
	if uint32(W) <= uint32(p) {
		bs = o
		goto l
	}
	cC = (W - p) & 3
	if cC == 0 {
		goto aZ
	}
	bq = p
	cD = cC
	cE = o
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = bq + cF
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	cH = cE - base.B2i32(-65 < ev)
	cI = cD - cF
	if cI != 0 {
		bq = cG
		cD = cI
		cE = cH
		goto a0
	}
	cJ = cG
	br = cH
a1:
	if 4294967292 < uint32(p-W) {
		bs = br
		goto l
	}
	X = cJ
	cK = br
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aV = -65
	ex = int32(*(*int8)(unsafe.Add(a, uint32(X+1))))
	ey = int32(*(*int8)(unsafe.Add(a, uint32(X+2))))
	ez = int32(*(*int8)(unsafe.Add(a, uint32(X+3))))
	cL = cK - base.B2i32(aV < ew) - base.B2i32(aV < ex) - base.B2i32(aV < ey) - base.B2i32(aV < ez)
	cM = X + 4
	if cM != W {
		X = cM
		cK = cL
		goto a2
	}
	bs = cL
l:
	bt = W
	cN = W
	cO = bs
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bt)))
	cQ = 7
	cR = (int32(uint32(cP)>>6) | int32(uint32(cP^-1)>>(uint(cQ)%32))) & 16843009
	cS = int32(uint32(cR)>>8) + cR
	aW = cO - (int32(uint32(cS)>>16)+cS)&cQ
	cT = 4
	bu = cN + cT
	aX = bt + cT
	if uint32(e&-4) <= uint32(aX) {
		Y = aX
		bv = bu
		bw = aW
		goto m
	}
	if 3 < aW {
		bt = aX
		cN = bu
		cO = aW
		goto a3
	}
	Y = aX
	bv = bu
	bw = aW
m:
	if uint32(e) <= uint32(Y) {
		bx = Y
		goto n
	}
	cU = e - bv
	aY = Y
	cV = cU
	aZ = bw
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if -64 <= eA {
		goto a5
	}
	cW = aZ
a6:
	cX = 1
	cY = cV - cX
	if cY != 0 {
		aY = aY + cX
		cV = cY
		aZ = cW
		goto a4
	}
	bx = Y + cU
n:
	P = p
	x = bx - p
	goto c
i:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cZ = base.B2i32(am != eB)
	if cZ == 0 {
		goto a7
	}
	a0 = n + 4
	a1 = cZ
	goto ar
aP:
	O = c
	aS = c
	al = T
	goto d
aQ:
	O = c
	aS = c
	al = T
	goto d
aR:
	cl = c
	bl = T
	goto aT
aW:
	cw = e - aS
	aT = O
	cx = cw
	aU = al
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if -64 <= et {
		goto a9
	}
	bp = aU
ba:
	cy = 1
	cz = cx - cy
	if cz != 0 {
		aT = aT + cy
		cx = cz
		aU = bp
		goto a8
	}
	cA = O + cw
	cB = bp
	goto aX
a9:
	if aU != 0 {
		bp = aU - 1
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	p = aT
	goto aY
k:
	Y = p
	bv = p
	bw = o
	goto m
aZ:
	cJ = p
	br = o
	goto a1
a5:
	if aZ == 0 {
		bx = aY
		goto n
	}
	cW = aZ - 1
	goto a6
a7:
	eC = base.I32_div_s(S, am)
	if eC < R {
		goto bb
	}
	c0 = am * R
	c1 = S - c0
	eD = base.I32_div_s(c1, am)
	if eD < o {
		goto bc
	}
	c2 = am * o
bd:
	P = c0 + c
	x = c2
	goto c
bb:
	h = 0
	goto a
bc:
	c2 = c1
	goto bd
as:
	m.StepsLeft = b - 1
	eF = Fn7618(m, c, e, a0, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		y = a0
		z = R
		A = e
		B = a1
		C = o
		D = aN
		E = c
		F = S
		G = d
		H = j
		I = aO
		J = 6
		goto b
	}
	w = eF
	goto at
au:
	if w != e {
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
		a2 = n + 12
		goto av
	}
	by = 0
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eI <= by {
		P = w
		x = by
		goto c
	}
	h = by
	goto a
aw:
	m.StepsLeft = b - 1
	eK = Fn7618(m, w, e, a2, d)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		y = w
		z = a2
		A = e
		B = a1
		C = o
		D = aN
		E = c
		F = S
		G = d
		H = j
		I = aO
		J = 7
		goto b
	}
	an = eK
	goto ax
ay:
	if uint32(e) < uint32(an) {
		goto be
	}
	c3 = an
bf:
	if an != 0 {
		goto bg
	}
	bz = 0
bh:
	if bz != 0 {
		goto bi
	}
	c4 = e
bj:
	P = w
	x = c4 - w
	goto c
be:
	c3 = e
	goto bf
bg:
	bz = c3
	goto bh
bi:
	c4 = bz
	goto bj
az:
	c5 = bB + c
	c6 = 0
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(ao))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = n + 8
	c7 = P
	goto aC
aD:
	m.G0 = n + 16
	m.StepsLeft = b
	return h
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, et, eu, ev, ew, ex, B, ey, ez, eA, eB, eC, eD, eE, eF, p int32
	var q, n, cR, cS, cT, H, w, eG, eH, eI, eJ, eK, eL, eM, d, eN int32
	var eO, cU, cV, z, c, av, eP, aw, eQ, cW, cX, cY, by, bz, eR, cZ int32
	var eS, S, T, eT, eU, eV, eW, eX, eY, eZ, e0, aa, e1, e2, e3, e4 int32
	var e5, e6, e7, c0, e8, e9, fa, bA, fb, c1, c2, fc, fd, fe, ff, fg int32
	var fh, fi, c3, fj, fk, fl, fm, fn, c4, fo, fp, c5, fq, fr, fs, ft int32
	var fu, fv, fw, I, fx, fy, fz, fA, fB, fC, fD, bB, fE, bC, fF, fG int32
	var c6, c7, c8, bD, fH, c9, fI, fJ, fK, da, fL, fM, db, fN, fO, fP int32
	var fQ, fR, dc, fS, fT, fU, fV, fW, fX, dd, ax, fY, ab, fZ, de, f0 int32
	var s, bE, f1, bF, bG, df, f2, f3, ac, J, t, f4, f5, f6, ay, f7 int32
	var bH, K, az, f8, dg, dh, di, bI, bJ, f9, ga, gb, bK, gc, ad, bL int32
	var gd, ge, gf, dj, gg, ae, aA, L, N, O, gh, gi, gj, U, gk, gl int32
	var gm, aB, af, gn, bM, gp, gq, gr, gs, gt, dk, gu, gv, u, dl, gw int32
	var gx, gy, gz, gA, gB, gC, dm, gD, aC, dn, gE, gF, bN, bO, gG, do int32
	var gH, gI, dp, aD, gJ, gK, gL, gM, gN, gO, gP, dq, gQ, gR, gS, aE int32
	var gT, bP, gU, aF, gV, gW, gX, bQ, bR, bS, bT, aG, bU, bV, gY, dr int32
	var ds, bW, bX, bY, bZ, b0, b1, b2, gZ, aH, aI, aJ, ag, aK, aL, aM int32
	var g0, g1, g2, dt, ah, x, C, du, D, E, b3, g3, dv, ai, aN, g4 int32
	var g5, g6, g7, dw, b4, g8, b5, P, aO, g9, dx, dy, dz, b6, b7, ha int32
	var hb, hc, b8, hd, aP, V, he, hf, dA, aj, W, hg, hh, hi, hj, dB int32
	var b9, hk, ca, dC, cb, aQ, cc, hl, hm, hn, dD, aR, aS, aT, aU, aV int32
	var aW, ak, ho, dE, dF, o, cd, X, A, y, hp, aX, aY, hq, hr, hs int32
	var ht, aZ, al, Y, hu, hv, hw, hx, a0, hy, a1, dG, hz, dH, dI, hA int32
	var dJ, hB, dK, dL, a2, am, a3, an, hC, dM, hD, hE, hF, dN, a4, hG int32
	var dO, dP, hH, hI, ce, hJ, a5, a6, hK, hL, hM, cf, hN, a7, a8, a9 int32
	var Z, hO, ao, hP, hQ, hR, hS, hT, ap, hU, hV, hW, hX, hY, r, dQ int32
	var dR, cg, ch, hZ, h0, h1, h2, h3, h4, h5, ba, h6, dS, bb, bc, h7 int32
	var dT, h8, dU, h9, ia, F, ib, bd, ci, be, bf, ic, dV, dW, bg, bh int32
	var id, dX, ie, ig, dY, ih, dZ, cj, ii, ij, d0, ik, d1, d2, ck, cl int32
	var il, im, in, io, d3, Q, ip, d4, cm, cn, co, cp, cq, iq, ir, is int32
	var it, iu, iv, aq, iw, ix, iy, iz, iA, d5, d6, iB, ar, as, bi, iC int32
	var d7, iD, iE, iF, bj, iG, iH, iI, iJ, iK, iL, d8, iM, iN, at, au int32
	var iO, iP, iQ, iR, iS, iT, iU, cr, iV, d9, iW, ea, eb, iX, iY, cs int32
	var iZ, bk, i0, i1, ct, i2, i3, ec, i4, ed, i5, ee, ef, eg, i6, i7 int32
	var i8, i9, ja, jb, eh, jc, jd, je, cu, jf, ei, jg, jh, ej, bl, ji int32
	var jj, jk, jl, jm, bm, bn, bo, bp, jn, jo, jp, bq, cv, cw, cx, cy int32
	var cz, cA, jq, jr, js, cB, cC, cD, cE, cF, cG, cH, jt, ju, br, jv int32
	var jw, jx, ek, bs, el, cI, cJ, cK, cL, jy, jz, jA, bt, bu, jB, cM int32
	var jC, jD, jE, jF, jG, em, jH, jI, v, en, jJ, jK, jL, jM, jN, jO int32
	var jP, eo, jQ, bv, ep, jR, jS, cN, cO, jT, eq, jU, jV, er, bw, jW int32
	var jX, jY, jZ, j0, j1, j2, es, j3, j4, j5, bx, j6, cP, j7, cQ, j8 int32
	var j9, ka, e, f, g, h, i, j, k, l, kb, kc, kd, ke, kf, kg int32
	var G, kh, ki, kj int32
	R = 0
	et = m.G1
	if et == 2 {
		goto y
	}
	p = l0
	q = l1
	n = l2
	cR = R
	cS = R
	cT = R
	H = R
	w = R
z:
	eG = m.G1
	if eG == 2 {
		goto A
	}
	d = R
B:
	eN = m.G1
	if eN == 0 {
		goto C
	}
	z = cR
	c = cS
	av = cT
D:
	eP = m.G1
	if eP == 0 {
		goto E
	}
	aw = av
F:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	by = z
	bz = aw
H:
	eR = m.G1
	cZ = 0
	if base.B2i32(eR == cZ)|base.B2i32(d == cZ) != 0 {
		goto I
	}
J:
	S = by
	T = bz
f:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
L:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
N:
	dd = S
	ax = T
O:
	fY = m.G1
	if fY != 0 {
		goto P
	}
	ab = base.B2i32(uint32(p-6) <= 4294967291)
Q:
	fZ = m.G1
	if fZ == 0 {
		goto R
	}
	s = ab
	bE = ax
S:
	f1 = m.G1
	if f1 == 0 {
		goto T
	}
	ac = bE
	J = H
	t = w
U:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	ay = s
W:
	f7 = m.G1
	if f7 == 0 {
		goto X
	}
	K = ay
	az = ac
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	bJ = az
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	bK = K
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
ae:
	ad = bK
	bL = bJ
af:
	gd = m.G1
	if gd == 0 {
		goto ag
	}
	ae = p
	aA = q
	L = ad
	N = bL
	O = J
ah:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	U = aA
aj:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aB = ae
	af = n
al:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
	bP = aB
an:
	gU = m.G1
	if gU == 0 {
		goto ao
	}
	aF = bP
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
ar:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	bQ = aF
	bR = U
	bS = af
	bT = L
	aG = N
	bU = O
	bV = t
at:
	gY = m.G1
	if gY == 0 {
		goto au
	}
	ds = aG
av:
	bW = bQ
	bX = bR
	bY = bS
	bZ = bT
	b0 = ds
	b1 = bU
	b2 = bV
aw:
	gZ = m.G1
	if gZ == 0 {
		ah = bW
		x = bX
		C = bY
		du = b0
		D = b1
		E = b2
		b3 = bZ >> 1
		goto ax
	}
	aH = bW
	aI = bX
	aJ = bY
	ag = bZ
	aK = b0
	aL = b1
	aM = b2
n:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	dt = ag
az:
	ah = aH
	x = aI
	C = aJ
	du = aK
	D = aL
	E = aM
	b3 = dt
ax:
	g3 = m.G1
	if g3 == 0 {
		goto aA
	}
	ai = b3
	aN = du
aB:
	g4 = m.G1
	if g4|aN == 0 {
		b4 = ai >> 1
		goto aC
	}
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	dw = ai
aE:
	b4 = dw
aC:
	g8 = m.G1
	if g8 == 0 {
		goto aF
	}
	P = b4
	aO = aN
aG:
	g9 = m.G1
	if g9 == 0 {
		goto aH
	}
	b7 = aO
aI:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 10) != 0 {
		goto aJ
	}
	b8 = P
aK:
	hd = m.G1
	if hd == 0 {
		goto aL
	}
aM:
	aP = b8
	V = b7
aN:
	he = m.G1
	if he == 0 {
		goto aO
	}
	aj = ah
	W = aP
aP:
	hg = m.G1
	if hg|W == 0 {
		b9 = aj >> 1
		goto aQ
	}
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
	dB = aj
aS:
	b9 = dB
aQ:
	hk = m.G1
	if hk == 0 {
		goto aT
	}
	aQ = b9
	cc = x
aU:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(d == 12) != 0 {
		goto aV
	}
	dD = aQ
aW:
	aR = cc
	aS = C
	aT = W
	aU = V
	aV = D
	aW = E
	ak = dD
g:
	ho = m.G1
	if ho == 0 {
		goto aX
	}
aY:
	dE = ak
	dF = aR
	o = aS
	cd = aT
	X = aU
	A = aV
	y = aW
aZ:
	hp = m.G1
	if hp == 0 {
		goto a0
	}
	aX = dE
	aY = dF
a1:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 13) != 0 {
		goto a2
	}
a3:
	hs = m.G1
	if hs == 0 {
		goto a4
	}
	aZ = aX
	al = aY
	Y = cd
a5:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(d == 14) != 0 {
		goto a6
	}
a7:
	hw = m.G1
	if hw == 0 {
		goto a8
	}
	a0 = aZ
a9:
	hy = m.G1
	if hy == 0 {
		goto ba
	}
	a2 = a0
	am = al
	a3 = Y
	an = X
bb:
	hC = m.G1
	if a3 != 0 {
		goto bc
	}
	dM = 1
bd:
	if dM != 0 {
		goto be
	}
	a4 = a2
bf:
	hG = m.G1
	if hG == 0 {
		goto bg
	}
	a5 = a4
	a6 = a3
bh:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
	cf = a5
bj:
	hN = m.G1
	if hN == 0 {
		goto bk
	}
bl:
	a7 = cf
	a8 = am
	a9 = a6
	Z = an
o:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 17) != 0 {
		goto bm
	}
bn:
	iA = m.G1
	if iA == 0 {
		goto bo
	}
	ar = a7
	as = a8
	bi = a9
bp:
	iC = m.G1
	if as != 0 {
		goto bq
	}
	d7 = 1
br:
	if d7 != 0 {
		goto bs
	}
	bl = ar
bt:
	ji = m.G1
	if ji == 0 {
		goto bu
	}
	bm = as
	bn = bi
	bo = Z
	bp = A
bv:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 20) != 0 {
		goto bw
	}
bx:
	jp = m.G1
	if jp == 0 {
		goto by
	}
	bq = bl
	cv = bm
	cw = o
	cx = bn
	cy = bo
	cz = bp
	cA = y
bz:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(d == 21) != 0 {
		goto bA
	}
bB:
	js = m.G1
	if js == 0 {
		goto bC
	}
	cB = bq
	cC = cv
	cD = cw
	cE = cx
	cF = cy
	cG = cz
	cH = cA
bD:
	jt = m.G1
	if jt == 0 {
		goto bE
	}
	br = cB
bF:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 22) != 0 {
		goto bG
	}
bH:
	jx = m.G1
	if jx == 0 {
		goto bI
	}
	ek = br
	bs = cC
	el = cD
	cI = cE
	cJ = cF
	cK = cG
	cL = cH
bJ:
	jy = m.G1
	if jy == 0 {
		goto bK
	}
	bt = ek
	bu = el
bL:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 23) != 0 {
		goto bM
	}
	cP = bt
bN:
	j7 = m.G1
	if j7 == 0 {
		goto bO
	}
	cQ = cP
bP:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 24) != 0 {
		goto bQ
	}
bR:
	ka = m.G1
	if ka == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 32
	ex = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = ey
	q = eF
	n = ez
	cR = eA
	cS = eB
	cT = eC
	H = eD
	w = eE
	goto z
a:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = l
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = k
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 32
	m.StepsLeft = b
	return 0
A:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	d = eM
	goto B
C:
	eO = m.G0
	cU = eO + -64
	m.G0 = cU
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	z = cV
	c = cU
	av = base.B2i32(cV&542720 == 0)
	goto D
E:
	if av != 0 {
		dd = z
		ax = av
		goto O
	}
	aw = base.B2i32(n == 0)
	goto F
G:
	if aw != 0 {
		S = z
		T = aw
		goto f
	}
	cW = n & 3
	if cW != 0 {
		S = z
		T = cW
		goto f
	}
	cX = base.B2i32(z&16415 != 16389)
	if z&16415 != 16389 {
		S = z
		T = cX
		goto f
	}
	cY = z & -16411
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	by = cY
	bz = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn4104(m, n)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = p
		f = q
		g = n
		h = by
		i = bz
		j = H
		k = w
		l = 0
		goto a
	}
	goto J
K:
	eU = m.G1
	if eU == 2 {
		goto bT
	}
	aa = n
bU:
	e1 = m.G1
	if e1 == 2 {
		goto bV
	}
	c0 = 0
bW:
	e8 = m.G1
	if e8 == 0 {
		goto bX
	}
	bA = aa
bY:
	fb = m.G1
	c1 = 0
	if base.B2i32(fb == c1)|base.B2i32(c0 == c1) != 0 {
		goto bZ
	}
b0:
	fd = m.G1
	if fd == 0 {
		goto b1
	}
c:
	c4 = 1
	fo = m.G1
	if fo == c4 {
		e = p
		f = q
		g = n
		h = S
		i = T
		j = H
		k = w
		l = c4
		goto a
	}
	goto L
bT:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aa = e0
	goto bU
b2:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = c2
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + c3
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bA
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + c3
	goto c
bV:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	c0 = e7
	goto bW
bX:
	if aa == 0 {
		goto c
	}
	if aa&3 != 0 {
		goto c
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if e9&8 == 0 {
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, _consts[68]))
	bA = fa
	goto bY
bZ:
	c2 = 0
	m.StepsLeft = b - 1
	Fn3992(m, bA, 16901203, c2)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto b2
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c5 = 0
	fq = m.G1
	if fq == 2 {
		goto b3
	}
	I = n
b4:
	fx = m.G1
	if fx == 2 {
		goto b5
	}
	bB = c5
b6:
	fE = m.G1
	if fE != 0 {
		goto b7
	}
	bC = base.B2i32(I == 0)
b8:
	fF = m.G1
	fG = m.G1
	if fG != 0 {
		goto b9
	}
	if bC != 0 {
		goto h
	}
	if I&3 != 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c6&2048 != 0 {
		goto h
	}
	c7 = base.B2i32(c6&16415 != 16389)
ca:
	if c7 != 0 {
		goto cb
	}
	c8 = 1
cc:
	bD = 0
	fH = m.G1
	if base.B2i32(fH == bD)|base.B2i32(bB == bD) != 0 {
		goto cd
	}
	c9 = bD
ce:
	if c9 != 0 {
		goto cf
	}
cg:
	fJ = m.G1
	if fJ == 0 {
		goto p
	}
h:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(bB == 1) != 0 {
		goto ch
	}
ci:
	fM = m.G1
	if fM == 0 {
		goto cj
	}
p:
	fX = m.G1
	if fX == 1 {
		e = p
		f = q
		g = n
		h = S
		i = T
		j = H
		k = w
		l = 2
		goto a
	}
	goto N
b3:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	I = fw
	goto b4
q:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = db
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + dc
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = I
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + dc
	goto p
b5:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bB = fD
	goto b6
b7:
	bC = c5
	goto b8
b9:
	c7 = bC
	goto ca
cb:
	c8 = fF
	goto cc
cd:
	c9 = c8
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn7563(m, I)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		db = 0
		goto q
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4102(m, I)
	a = m.M
	b = m.StepsLeft
	da = 1
	fL = m.G1
	if fL == da {
		db = da
		goto q
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ab = dd
	goto Q
R:
	if ab != 0 {
		bq = p
		cv = q
		cw = n
		cx = ab
		cy = ax
		cz = H
		cA = w
		goto bz
	}
	de = 2
	if base.B2i32(p != 5)&base.B2i32(uint32(de) <= uint32(p-de)) != 0 {
		cB = p
		cC = q
		cD = n
		cE = ab
		cF = ax
		cG = H
		cH = w
		goto bD
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(q)))
	s = f0
	bE = base.B2i32(p == 2)
	goto S
T:
	if bE != 0 {
		goto i
	}
	bF = s & 1
	bG = base.B2i32(p != 3)
	if p != 3 {
		bQ = p
		bR = q
		bS = n
		bT = s
		aG = bF
		bU = bG
		bV = w
		goto at
	}
	if bF != 0 {
		bW = p
		bX = q
		bY = n
		bZ = s
		b0 = bF
		b1 = bG
		b2 = w
		goto aw
	}
	if s == 0 {
		goto i
	}
	if s&2 != 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	f2 = base.B2i32(df&31 == 10)
	if df&31 == 10 {
		aH = p
		aI = q
		aJ = n
		ag = s
		aK = f2
		aL = bG
		aM = w
		goto n
	}
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ac = c + 60
	J = c + 56
	t = f3
	goto U
V:
	m.StepsLeft = b - 1
	f5 = Fn6818(m, s, ac, J, t, 2)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = p
		f = q
		g = n
		h = s
		i = ac
		j = J
		k = t
		l = 3
		goto a
	}
	ay = f5
	goto W
X:
	if ay == 0 {
		ek = p
		bs = q
		el = n
		cI = ay
		cJ = ac
		cK = J
		cL = t
		goto bJ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bH
	K = bH
	az = base.B2i32(bH == 0)
	goto Y
Z:
	if az != 0 {
		bI = az
		goto r
	}
	dg = K & 3
	if dg != 0 {
		bI = dg
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = base.B2i32(dh&31 == 5)
	if dh&31 == 5 {
		ad = K
		bL = di
		goto af
	}
	bI = di
r:
	bJ = bI
	goto aa
ab:
	m.StepsLeft = b - 1
	ga = Fn6093(m, K, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = p
		f = q
		g = n
		h = K
		i = bJ
		j = J
		k = t
		l = 4
		goto a
	}
	bK = ga
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bK
	goto ae
ag:
	if p != 2 {
		gf = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		dj = q + 8
		gg = *(*int32)(unsafe.Add(a, uint32(dj)))
		ae = dj
		aA = gg
		L = gf
		N = c + 52
		O = c + 48
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aR = q
	aS = n
	aT = ad
	aU = bL
	aV = J
	aW = t
	ak = ge
	goto g
ai:
	m.StepsLeft = b - 1
	gi = Fn6818(m, aA, N, O, L, 2)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = ae
		f = aA
		g = n
		h = L
		i = N
		j = O
		k = t
		l = 5
		goto a
	}
	U = gi
	goto aj
ak:
	if U != 0 {
		dE = ae
		dF = U
		o = n
		cd = L
		X = N
		A = O
		y = t
		goto aZ
	}
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	gm = *(*int32)(unsafe.Add(a, uint32(ae)))
	aB = gm
	af = gl
	goto al
am:
	bM = 0
	gp = m.G1
	if gp == 2 {
		goto ck
	}
	u = aB
	dl = bM
cl:
	gw = m.G1
	if gw == 2 {
		goto cm
	}
	dm = bM
cn:
	gD = m.G1
	if gD == 0 {
		goto co
	}
	aC = dl
	dn = bM
cp:
	gE = m.G1
	if gE == 0 {
		goto cq
	}
	bO = aC
cr:
	gG = m.G1
	do = 0
	if base.B2i32(gG == do)|base.B2i32(dm == do) != 0 {
		goto cs
	}
	dp = bO
ct:
	aD = dp
j:
	gJ = m.G1
	if gJ == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gT = m.G1
	if gT == 1 {
		e = aB
		f = U
		g = af
		h = L
		i = N
		j = O
		k = t
		l = 6
		goto a
	}
	bP = aE
	goto an
ck:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(dk)))
	gv = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	u = gu
	dl = gv
	goto cl
cv:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = u
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bO
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	aE = 0
	goto d
cm:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	dm = gC
	goto cn
co:
	if u == 2 {
		goto cw
	}
	if u&1 != 0 {
		goto cx
	}
	aC = 16849060
	dn = base.B2i32(u&254 == 14)
	goto cp
cw:
	aE = 16850099
	goto d
cx:
	aE = 16829624
	goto d
cq:
	if dn != 0 {
		aD = aC
		goto j
	}
	if u == 0 {
		goto s
	}
	if u&2 != 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)))
	if gF&31 == 20 {
		aD = aC
		goto j
	}
s:
	if u == 6 {
		goto cy
	}
	bN = 16872704
cz:
	switch u {
	case 0, 6:
		aD = bN
		goto j
	default:
	}
	bO = bN
	goto cr
cy:
	bN = 16866535
	goto cz
cs:
	m.StepsLeft = b - 1
	gH = Fn8439(m, u)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto cv
	}
	dp = gH
	goto ct
cu:
	aE = aD
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP
	aF = c + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3992(m, af, 16966963, aF)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = aF
		f = U
		g = af
		h = L
		i = N
		j = O
		k = t
		l = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dr = base.B2i32(aG == 0)
	if aG == 0 {
		aH = bQ
		aI = bR
		aJ = bS
		ag = bT
		aK = dr
		aL = bU
		aM = bV
		goto n
	}
	ds = dr
	goto av
ay:
	m.StepsLeft = b - 1
	g1 = Fn5900(m, ag)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = aH
		f = aI
		g = aJ
		h = ag
		i = aK
		j = aL
		k = aM
		l = 8
		goto a
	}
	dt = g1
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b3
	dv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ai = dv
	aN = base.B2i32(dv&1 == 0)
	goto aB
aD:
	m.StepsLeft = b - 1
	g6 = Fn5900(m, ai)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		e = ah
		f = x
		g = C
		h = ai
		i = aN
		j = D
		k = E
		l = 9
		goto a
	}
	dw = g6
	goto aE
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b4
	P = b5
	aO = base.B2i32(b5 == 0)
	goto aG
aH:
	if aO != 0 {
		b6 = aO
		goto t
	}
	dx = P & 3
	if dx != 0 {
		b6 = dx
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P)))
	dz = base.B2i32(dy&31 == 5)
	if dy&31 == 5 {
		aP = P
		V = dz
		goto aN
	}
	b6 = dz
t:
	b7 = b6
	goto aI
aJ:
	m.StepsLeft = b - 1
	hb = Fn6093(m, P, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		e = ah
		f = x
		g = C
		h = P
		i = b7
		j = D
		k = E
		l = 10
		goto a
	}
	b8 = hb
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b8
	goto aM
aO:
	if ah != 3 {
		dA = *(*int32)(unsafe.Add(a, uint32(x+12)))
		aj = dA
		W = base.B2i32(dA&1 == 0)
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	aR = x
	aS = C
	aT = aP
	aU = V
	aV = D
	aW = E
	ak = hf
	goto g
aR:
	m.StepsLeft = b - 1
	hi = Fn5900(m, aj)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		e = aj
		f = x
		g = C
		h = W
		i = V
		j = D
		k = E
		l = 11
		goto a
	}
	dB = hi
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dC = 0
	cb = base.B2i32(ca&1 == dC)
	if cb != dC {
		aQ = ca
		cc = cb
		goto aU
	}
	aR = cb
	aS = C
	aT = W
	aU = V
	aV = D
	aW = E
	ak = ca >> 1
	goto g
aV:
	m.StepsLeft = b - 1
	hm = Fn5900(m, aQ)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		e = aQ
		f = cc
		g = C
		h = W
		i = V
		j = D
		k = E
		l = 12
		goto a
	}
	dD = hm
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	goto aY
a0:
	aX = c + 60
	aY = c + 56
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn7828(m, o, aX, aY)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		e = aX
		f = aY
		g = o
		h = cd
		i = X
		j = A
		k = y
		l = 13
		goto a
	}
	goto a3
a4:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = ht
	al = c + 52
	Y = c + 48
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn7828(m, aZ, al, Y)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		e = aZ
		f = al
		g = o
		h = Y
		i = X
		j = A
		k = y
		l = 14
		goto a
	}
	goto a7
a8:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = base.B2i32(o != hx)
	goto a9
ba:
	if a0 != 0 {
		a7 = a0
		a8 = al
		a9 = Y
		Z = X
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hz = base.B2i32(a1 == dG)
	if a1 == dG {
		a7 = hz
		a8 = a1
		a9 = Y
		Z = X
		goto o
	}
	dH = o + 16
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if dI&8192 != 0 {
		goto cA
	}
	dJ = dH
cB:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = 127
	dL = int32(uint32(dI)>>22) & dK
	a2 = dL
	am = a1
	a3 = base.B2i32(dL != dK)
	an = dJ + hB
	goto bb
cA:
	hA = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = hA
	goto cB
bc:
	dM = hC
	goto bd
be:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 15) != 0 {
		goto cC
	}
	dN = a2
cD:
	a4 = dN
	goto bf
cC:
	m.StepsLeft = b - 1
	hE = Fn3567(m, o)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		e = a2
		f = am
		g = o
		h = a3
		i = an
		j = A
		k = y
		l = 15
		goto a
	}
	dN = hE
	goto cD
bg:
	dO = 0
	if a4 < dO {
		ce = dO
		goto u
	}
	dP = a4 & 16777215
	hH = *(*int32)(unsafe.Add(a, _consts[65]))
	if hH <= dP {
		ce = 0
		goto u
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dP<<4)+uint32(_consts[66])))
	ce = hI
u:
	hJ = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = ce
	a6 = hJ
	goto bh
bi:
	m.StepsLeft = b - 1
	hL = Fn7526(m, a6, an, am, a5)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		e = a5
		f = am
		g = o
		h = a6
		i = an
		j = A
		k = y
		l = 16
		goto a
	}
	cf = hL
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cf
	goto bl
bm:
	ao = 0
	hP = m.G1
	if hP == 2 {
		goto cE
	}
	r = o
	dQ = ao
	dR = ao
	cg = ao
	ch = ao
cF:
	hZ = m.G1
	if hZ == 2 {
		goto cG
	}
	ba = ao
cH:
	h6 = m.G1
	if h6 == 0 {
		goto cI
	}
	bb = dQ
	bc = dR
cJ:
	h7 = m.G1
	if bc != 0 {
		goto cK
	}
	dT = 1
cL:
	if dT == 0 {
		Q = bb
		goto b
	}
	h8 = m.G1
	dU = 0
	if base.B2i32(h8 == dU)|base.B2i32(ba == dU) != 0 {
		goto cM
	}
cN:
	ia = m.G1
	if ia == 0 {
		goto cO
	}
	bd = bb
	ci = bc
	be = cg
	bf = ch
cP:
	ic = m.G1
	if ic == 0 {
		goto cQ
	}
	bg = bd
	bh = ci
cR:
	id = m.G1
	if bh != 0 {
		goto cS
	}
	dX = 1
cT:
	if dX != 0 {
		goto cU
	}
	cj = bg
cV:
	ii = m.G1
	if ii == 0 {
		goto cW
	}
	d1 = cj
	d2 = bh
cX:
	ck = d1
	cl = d2
cY:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(ba == 2) != 0 {
		goto cZ
	}
c0:
	in = m.G1
	if in == 0 {
		goto c1
	}
	d3 = ck
c2:
	Q = d3
b:
	ip = m.G1
	d4 = 3145728
	if base.B2i32(ip == 0)&base.B2i32(Q&d4 == d4) != 0 {
		goto c3
	}
v:
	iz = m.G1
	if iz == 1 {
		e = a7
		f = a8
		g = o
		h = a9
		i = Z
		j = A
		k = y
		l = 17
		goto a
	}
	goto bn
cE:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(ap)))
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	r = hU
	dQ = hY
	dR = hV
	cg = hX
	ch = hW
	goto cF
k:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = cq
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = co
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 20
	goto v
cG:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	ba = h5
	goto cH
cI:
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = dS
	bc = base.B2i32(dS&1074288640 == 0)
	goto cJ
cK:
	dT = h7
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn7530(m, r)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		cm = bb
		cn = bc
		co = cg
		cp = ch
		cq = 0
		goto k
	}
	goto cN
cO:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F&8192 == 0 {
		Q = F
		goto b
	}
	if r == 0 {
		Q = F
		goto b
	}
	if r&3 != 0 {
		Q = F
		goto b
	}
	if F&1073745920 == 0 {
		Q = F
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bd = F
	ci = 1
	be = base.B2i32(uint32(F&532676608) < 12582912)
	bf = ib
	goto cP
cQ:
	if be != 0 {
		ck = bd
		cl = ci
		goto cY
	}
	dV = 127
	dW = int32(uint32(bd)>>22) & dV
	bg = dW
	bh = base.B2i32(dW != dV)
	goto cR
cS:
	dX = id
	goto cT
cU:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(ba == 1) != 0 {
		goto c4
	}
	dZ = bg
c5:
	cj = dZ
	goto cV
c4:
	m.StepsLeft = b - 1
	ig = Fn3567(m, r)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ih = m.G1
	if ih == dY {
		cm = bg
		cn = bh
		co = be
		cp = bf
		cq = dY
		goto k
	}
	dZ = ig
	goto c5
cW:
	m.StepsLeft = b - 1
	ij = Fn3574(m, cj)
	a = m.M
	b = m.StepsLeft
	d0 = ij + 12
	ik = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = d0
	d2 = ik
	goto cX
cZ:
	m.StepsLeft = b - 1
	Fn7520(m, r, bf, 0, cl)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		cm = ck
		cn = cl
		co = be
		cp = bf
		cq = 2
		goto k
	}
	goto c0
c1:
	io = *(*int32)(unsafe.Add(a, uint32(r)))
	d3 = io
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(r))) = Q & -3145729
	goto v
bo:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iB = *(*int32)(unsafe.Add(a, uint32(d6)))
	ar = d6
	as = base.B2i32((d5^iB)&532676608 == 0)
	bi = d5
	goto bp
bq:
	d7 = iC
	goto br
bs:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 18) != 0 {
		goto c6
	}
	bj = ar
c7:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 19) != 0 {
		goto c8
	}
	ei = bj
c9:
	jg = m.G1
	if jg != 0 {
		goto da
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ej = jh
db:
	bl = ej
	goto bt
c6:
	m.StepsLeft = b - 1
	iE = Fn3601(m, o, ar)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		e = ar
		f = as
		g = o
		h = bi
		i = Z
		j = A
		k = y
		l = 18
		goto a
	}
	bj = iE
	goto c7
c8:
	iH = m.G1
	if iH == 2 {
		goto dc
	}
	at = o
	au = bj
dd:
	iO = m.G1
	if iO == 2 {
		goto de
	}
	cr = 0
df:
	iV = m.G1
	if au != 0 {
		goto dg
	}
	d9 = 1
dh:
	if d9 != 0 {
		goto di
	}
	bk = at
dj:
	i0 = m.G1
	if i0 == 0 {
		goto dk
	}
	ct = au
dl:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(cr == 1) != 0 {
		goto dm
	}
	ed = bk
dn:
	i5 = m.G1
	if i5 == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jf = m.G1
	if jf == 1 {
		e = bj
		f = as
		g = o
		h = bi
		i = Z
		j = A
		k = y
		l = 19
		goto a
	}
	ei = cu
	goto c9
dc:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 8
	iL = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(d8)))
	iN = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	at = iM
	au = iN
	goto dd
w:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = eg
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ee
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ef
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 8
	cu = 0
	goto l
de:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	cr = iU
	goto df
dg:
	d9 = iV
	goto dh
di:
	iW = m.G1
	ea = 0
	if base.B2i32(iW == ea)|base.B2i32(cr == ea) != 0 {
		goto dp
	}
	cs = at
dq:
	iZ = m.G1
	if iZ == 0 {
		goto dr
	}
	bk = cs
	goto dj
dp:
	eb = 0
	m.StepsLeft = b - 1
	iX = Fn3596(m, at, eb)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		ee = at
		ef = au
		eg = eb
		goto w
	}
	cs = iX
	goto dq
dr:
	cu = cs
	goto l
dk:
	i1 = *(*int32)(unsafe.Add(a, uint32(au+68)))
	ct = i1 & 16777215
	goto dl
dm:
	m.StepsLeft = b - 1
	i3 = Fn3596(m, bk, ct)
	a = m.M
	b = m.StepsLeft
	ec = 1
	i4 = m.G1
	if i4 == ec {
		ee = bk
		ef = ct
		eg = ec
		goto w
	}
	ed = i3
	goto dn
do:
	cu = ed
	goto l
da:
	ej = ei
	goto db
bu:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bm = jm
	bn = jj
	bo = jk
	bp = jl
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn7652(m, o, bm, bn, bl, bo, bp)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = bl
		f = bm
		g = o
		h = bn
		i = bo
		j = bp
		k = y
		l = 20
		goto a
	}
	goto bx
by:
	m.G0 = c - -64
	m.StepsLeft = b
	return o
bA:
	m.StepsLeft = b - 1
	Fn8600(m, bq, 2, 5)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		e = bq
		f = cv
		g = cw
		h = cx
		i = cy
		j = cz
		k = cA
		l = 21
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	ju = *(*int32)(unsafe.Add(a, _consts[30]))
	br = ju
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3992(m, br, 16970526, c)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		e = br
		f = cC
		g = cD
		h = cE
		i = cF
		j = cG
		k = cH
		l = 22
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	jz = *(*int32)(unsafe.Add(a, _consts[5]))
	jA = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = jA
	bu = jz
	goto bL
bM:
	cM = 0
	jC = m.G1
	if jC == 2 {
		goto ds
	}
	v = bt
	en = cM
dt:
	jJ = m.G1
	if jJ == 2 {
		goto du
	}
	eo = cM
dv:
	jQ = m.G1
	if jQ == 0 {
		goto dw
	}
	bv = en
	ep = cM
dx:
	jR = m.G1
	if jR == 0 {
		goto dy
	}
	cO = bv
dz:
	jT = m.G1
	eq = 0
	if base.B2i32(jT == eq)|base.B2i32(eo == eq) != 0 {
		goto dA
	}
	er = cO
dB:
	bw = er
m:
	jW = m.G1
	if jW == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j6 = m.G1
	if j6 == 1 {
		e = bt
		f = bs
		g = bu
		h = cI
		i = cJ
		j = cK
		k = cL
		l = 23
		goto a
	}
	cP = bx
	goto bN
ds:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 8
	jG = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(em)))
	jI = *(*int32)(unsafe.Add(a, uint32(em)+4))
	v = jH
	en = jI
	goto dt
dD:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(es))) = v
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = cO
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 8
	bx = 0
	goto e
du:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eo = jP
	goto dv
dw:
	if v == 2 {
		goto dE
	}
	if v&1 != 0 {
		goto dF
	}
	bv = 16849060
	ep = base.B2i32(v&254 == 14)
	goto dx
dE:
	bx = 16850099
	goto e
dF:
	bx = 16829624
	goto e
dy:
	if ep != 0 {
		bw = bv
		goto m
	}
	if v == 0 {
		goto x
	}
	if v&2 != 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(v)))
	if jS&31 == 20 {
		bw = bv
		goto m
	}
x:
	if v == 6 {
		goto dG
	}
	cN = 16872704
dH:
	switch v {
	case 0, 6:
		bw = cN
		goto m
	default:
	}
	cO = cN
	goto dz
dG:
	cN = 16866535
	goto dH
dA:
	m.StepsLeft = b - 1
	jU = Fn8439(m, v)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto dD
	}
	er = jU
	goto dB
dC:
	bx = bw
	goto e
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cQ = c + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3992(m, bu, 16966963, cQ)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		e = cQ
		f = bs
		g = bu
		h = cI
		i = cJ
		j = cK
		k = cL
		l = 24
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dX, dY, dZ, d0, d1, g, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, k, a7, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ee int32
	var ef, eg, eh, ei, ej, ek, Q, el, em, cd, ce, en, eo, ep, eq, er int32
	var a8, cf, a9, cg, ch, ci, cj, l, I, R, ah, ck, ba, bb, cl, cm int32
	var bc, bd, ai, aj, es, cn, S, be, et, co, bf, q, eu, cp, cq, ev int32
	var bg, r, ak, ew, cr, bh, bi, J, K, ex, ey, ez, al, eA, cs, bj int32
	var eB, eC, eD, eE, eF, am, eG, eH, eI, eJ, bk, bl, ct, bm, eK, eL int32
	var eM, eN, eO, eP, eQ, cu, eR, eS, bn, eT, cv, bo, eU, eV, eW, eX int32
	var eY, T, eZ, e0, e1, e2, e3, bp, bq, an, cw, cx, e4, e5, e6, e7 int32
	var e8, e9, fa, cy, fb, fc, br, cz, fd, fe, ff, bs, bt, fg, cA, fh int32
	var fi, cB, fj, fk, fl, fm, fn, fo, fp, U, fq, fr, fs, cC, ft, ao int32
	var fu, cD, fv, fw, ap, fx, fy, fz, fA, fB, fC, fD, aq, fE, fF, fG int32
	var cE, fH, ar, fI, fJ, cF, as, fK, fL, V, fM, s, fN, fO, fP, fQ int32
	var fR, i, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bu, cG, cH, cI, bv int32
	var t, cJ, cK, u, f1, f2, f3, f4, f5, f6, f7, n, f8, f9, d, bw int32
	var bx, ga, gb, W, gc, by, cL, cM, cN, bz, cO, gd, cP, ge, bA, bB int32
	var e, X, at, v, Y, w, gf, cQ, gg, gh, x, gi, gj, gk, gl, gm int32
	var gn, gp, cR, gq, gr, c, cS, gs, gt, bC, gu, gv, gw, gx, gy, gz int32
	var gA, gB, cT, gC, cU, gD, bD, gE, cV, gF, gG, gH, gI, gJ, gK, gL int32
	var cW, gM, gN, gO, cX, cY, gP, o, gQ, gR, au, av, aw, gS, cZ, gT int32
	var gU, gV, gW, gX, ax, gY, gZ, g0, g1, ay, bE, bF, bG, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, c0, c1, ha, hb, c2, hc, hd, he, hf, hg, hh int32
	var hi, az, hj, hk, hl, c3, hm, bH, hn, ho, hp, aA, bI, aB, aC, hq int32
	var hr, Z, hs, aa, ht, hu, hv, hw, hx, aD, hy, hz, hA, hB, aE, c4 int32
	var c5, c6, hC, hD, hE, hF, hG, hH, hI, c7, hJ, hK, c8, c9, da, db int32
	var hL, dc, dd, de, hM, hN, hO, bJ, df, bK, bL, bM, dg, dh, bN, hP int32
	var di, hQ, hR, hS, hT, hU, hV, hW, hX, aF, hY, hZ, h0, dj, h1, bO int32
	var h2, h3, h4, aG, aH, h5, ab, h6, h7, h8, h9, ia, L, ib, ic, id int32
	var ie, ig, ih, N, ac, dk, dl, dm, dn, ii, ij, ik, il, im, in, io int32
	var bP, ip, do, dp, bQ, dq, aI, dr, ad, iq, ir, is, aJ, it, iu, iv int32
	var aK, iw, ix, aL, iy, ds, dt, iz, iA, du, iB, dv, dw, iC, dx, iD int32
	var iE, iF, dy, aM, iG, iH, dz, dA, iI, iJ, iK, iL, iM, iN, O, iO int32
	var iP, iQ, iR, P, aN, bR, aO, aP, bS, bT, iS, iT, bU, iU, dB, bV int32
	var bW, dC, iV, ae, iW, iX, aQ, iY, iZ, dD, i0, i1, bX, y, i2, i3 int32
	var i4, aR, i5, i6, aS, i7, i8, i9, dE, ja, dF, jb, jc, jd, je, jf int32
	var jg, jh, ji, bY, jj, jk, jl, jm, jn, jo, jp, dG, jq, dH, jr, bZ int32
	var js, dI, jt, ju, jv, jw, jx, jy, jz, dJ, jA, jB, jC, jD, jE, jF int32
	var jG, z, A, B, C, D, E, F, G, H, jH, jI, jJ, jK, jL, jM int32
	var j, jN, jO, jP, dK, dL, jQ, dM, jR, p, dN, af, ag, jS, jT, aT int32
	var jU, jV, jW, dO, jX, dP, jY, jZ, j0, dQ, j1, aU, dR, j2, b0, aV int32
	var b1, j3, j4, aW, aX, aY, aZ, j5, j6, dS, j7, a0, a1, a2, a3, a4 int32
	var a5, j8, j9, ka, kb, kc, kd, h, ke, kf, kg int32
	var dT, a6, kh, dU, dV, dW, b2, ki, kj int64
	_, _ = iz, i8
	f = 0
	dT = 0
	dX = m.G1
	if dX == 2 {
		goto o
	}
	k = l0
	a7 = f
	b3 = f
	b4 = f
	b5 = f
	b6 = f
	b7 = f
	b8 = f
	b9 = f
	ca = f
	cb = f
	cc = f
p:
	ee = m.G1
	if ee == 2 {
		goto q
	}
	Q = f
r:
	el = m.G1
	if el == 0 {
		goto s
	}
	ci = k
	cj = a7
	l = b4
	I = b5
	R = b8
	ah = b9
	ck = ca
	ba = cc
	dU = dT
	dV = dT
t:
	bb = ci
	cl = cj
	cm = b3
	bc = b6
	bd = b7
	ai = ck
	aj = cb
	dW = dU
	b2 = dV
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto v
	}
	S = bb
	be = cl
w:
	et = m.G1
	if et == 0 {
		goto x
	}
	bf = be
	q = cm
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	bg = bf
	r = bc
	ak = bd
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	bi = bg
	J = ak
	K = aj
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	al = bi
E:
	eA = m.G1
	cs = 0
	if base.B2i32(eA == cs)|base.B2i32(Q == cs) != 0 {
		goto F
	}
	ar = al
G:
	fI = m.G1
	if fI == 0 {
		goto H
	}
	cF = ar
I:
	as = cF
J:
	fK = m.G1
	if fK == 0 {
		goto K
	}
	V = q
L:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(Q == 1) != 0 {
		goto M
	}
	dM = as
N:
	jR = m.G1
	if jR == 0 {
		goto O
	}
	p = dM
	dN = V
	af = J
	ag = K
P:
	jS = m.G1
	if jS == 0 {
		goto Q
	}
	aT = dN
R:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(Q == 2) != 0 {
		goto S
	}
	dO = aT
T:
	jX = m.G1
	if jX == 0 {
		goto U
	}
	b0 = p
	aV = dO
	b1 = r
V:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(Q == 3) != 0 {
		goto W
	}
X:
	aW = aV
	aX = b1
	aY = af
	aZ = ag
d:
	j5 = m.G1
	if j5 == 0 {
		goto Y
	}
Z:
	j7 = m.G1
	if j7 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 48
	d1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = d2
	a7 = ed
	b3 = d3
	b4 = d4
	b5 = d5
	b6 = d6
	b7 = d7
	b8 = d8
	b9 = d9
	ca = ea
	cb = eb
	cc = ec
	goto p
b:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = a5
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ba
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 48
	m.StepsLeft = b
	return 0
q:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	Q = ek
	goto r
s:
	em = m.G0
	cd = 16
	ce = em - cd
	m.G0 = ce
	en = *(*int32)(unsafe.Add(a, uint32(k+140)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+cd)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+220)))
	er = *(*int32)(unsafe.Add(a, _consts[69]))
	a6 = *(*int64)(unsafe.Add(a, uint32(er+192)))
	a8 = k + 152
	kh = *(*int64)(unsafe.Add(a, uint32(a8)))
	if a6 != kh {
		goto ab
	}
	cg = a7
ac:
	ch = k + 132
	ci = ch
	cj = cg
	l = ce
	I = ch
	R = eq
	ah = a8
	ck = 0
	ba = k + 136
	dU = a6
	dV = a6
	goto t
ab:
	*(*int64)(unsafe.Add(a, uint32(a8))) = a6
	cf = k + 136
	a9 = k + 132
	*(*int32)(unsafe.Add(a, uint32(cf))) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9
	cg = cf
	goto ac
v:
	cn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dW != b2 {
		goto ad
	}
ae:
	S = cn
	be = base.B2i32(cn == I)
	goto w
ad:
	*(*int64)(unsafe.Add(a, uint32(ah))) = b2
	*(*int32)(unsafe.Add(a, uint32(ba))) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = I
	goto ae
x:
	if be != 0 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bf = base.B2i32(co == 0)
	q = co
	goto y
z:
	if bf != 0 {
		aW = q
		aX = bc
		aY = bd
		aZ = aj
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q+28)))
	cq = cp + 244
	ev = *(*int32)(unsafe.Add(a, uint32(cq)))
	bg = cp
	r = cq
	ak = base.B2i32(ev == 2)
	goto A
B:
	if ak != 0 {
		p = bg
		dN = q
		af = ak
		ag = aj
		goto P
	}
	cr = S + 12
	bh = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bh
	bi = bh
	J = cr
	K = base.B2i32(bh != 2)
	goto C
D:
	if K != 0 {
		as = bi
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	al = ez
	goto E
F:
	bj = 0
	eB = m.G1
	if eB == 2 {
		goto af
	}
	bk = R
	bl = bj
	ct = bj
	bm = al
ag:
	eK = m.G1
	if eK == 2 {
		goto ah
	}
	cu = bj
ai:
	eR = m.G1
	if eR == 0 {
		goto aj
	}
	bn = ct
ak:
	eT = m.G1
	cv = 0
	if base.B2i32(eT == cv)|base.B2i32(cu == cv) != 0 {
		goto al
	}
	ao = bl
am:
	fu = m.G1
	if fu == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		a0 = al
		a1 = q
		a2 = r
		a3 = J
		a4 = K
		a5 = 0
		goto b
	}
	ar = cE
	goto G
af:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(am)))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bk = eH
	bl = eJ
	ct = eI
	bm = eG
	goto ag
ao:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	cE = 0
	goto h
ah:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cu = eQ
	goto ai
aj:
	eS = *(*int32)(unsafe.Add(a, _consts[70]))
	bn = eS
	goto ak
al:
	bo = 0
	eU = m.G1
	if eU == 2 {
		goto ap
	}
	bp = bn
	bq = 12
	an = 18079996
	cw = bo
	cx = bo
aq:
	e4 = m.G1
	if e4 == 2 {
		goto ar
	}
	cy = bo
as:
	fb = m.G1
	if fb == 0 {
		goto at
	}
	bs = cw
	bt = cx
au:
	fg = m.G1
	cA = 0
	if base.B2i32(fg == cA)|base.B2i32(cy == cA) != 0 {
		goto av
	}
	cB = an
aw:
	fj = m.G1
	if fj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		goto ao
	}
	ao = cC
	goto am
ap:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 20
	eY = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	e0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	bp = eZ
	bq = e0
	an = e1
	cw = e3
	cx = e2
	goto aq
ay:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bs
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	cC = 0
	goto i
ar:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cy = fa
	goto as
at:
	fc = m.G0
	br = fc - 16
	m.G0 = br
	cz = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cz
	fd = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+328)))
	bs = ff
	bt = br
	goto au
av:
	m.StepsLeft = b - 1
	fh = Fn4473(m, bs, bp, bq, an)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto ay
	}
	cB = fh
	goto aw
ax:
	m.G0 = bt + 16
	cC = cB
	goto i
an:
	cD = ao + 20
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if fv&1 == 0 {
		goto az
	}
	ap = cD
aA:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+8))) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = bk
	cE = ao
	goto h
az:
	fw = *(*int32)(unsafe.Add(a, uint32(cD)))
	ap = fw
	goto aA
H:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cF = fJ
	goto I
K:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	V = fL
	goto L
M:
	s = 0
	fN = m.G1
	if fN == 2 {
		goto aB
	}
	bu = as
	cG = s
	cH = s
	cI = s
	bv = R
	t = V
	cJ = s
	cK = s
	u = s
aC:
	f1 = m.G1
	if f1 == 2 {
		goto aD
	}
	n = s
aE:
	f8 = m.G1
	if f8 == 0 {
		goto aF
	}
	bB = bu
	e = cG
	X = cH
	at = cI
	v = bv
	Y = cJ
	w = cK
aG:
	gf = m.G1
	cQ = 0
	if base.B2i32(gf == cQ)|base.B2i32(n == cQ) != 0 {
		goto aH
	}
	x = bB
aI:
	gi = m.G1
	if gi == 0 {
		goto aJ
	}
aK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(n == 1) != 0 {
		goto aL
	}
	o = at
aM:
	gQ = m.G1
	if gQ == 0 {
		goto aN
	}
	au = x
	av = X
	aw = Y
aO:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(n == 2) != 0 {
		goto aP
	}
	bH = t
aQ:
	hn = m.G1
	if hn == 0 {
		goto aR
	}
	aA = au
	bI = av
	aB = bH
	aC = aw
aS:
	hq = m.G1
	if hq == 0 {
		goto aT
	}
	Z = v
aU:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(n == 3) != 0 {
		goto aV
	}
	bO = bI
aW:
	h2 = m.G1
	if h2 == 0 {
		goto aX
	}
	aG = w
	aH = u
aY:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(n == 4) != 0 {
		goto aZ
	}
a0:
	P = aA
	aN = bO
	bR = Z
	aO = aB
	aP = aC
	bS = aG
	bT = aH
a1:
	iS = m.G1
	if iS == 0 {
		goto a2
	}
	bX = P
	y = bR
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	aR = bX
a5:
	i5 = m.G1
	if i5 == 0 {
		goto a6
	}
	aS = aR
a7:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(n == 5) != 0 {
		goto a8
	}
a9:
	dE = aS
ba:
	ja = m.G1
	if ja == 0 {
		goto bb
	}
	dF = dE
bc:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(n == 6) != 0 {
		goto bd
	}
be:
	jG = m.G1
	if jG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = 1
	jQ = m.G1
	if jQ == dL {
		a0 = as
		a1 = V
		a2 = r
		a3 = J
		a4 = K
		a5 = dL
		goto b
	}
	dM = dK
	goto N
aB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 36
	fR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = f0
	cG = fU
	cH = fX
	cI = fV
	bv = fT
	t = fS
	cJ = fW
	cK = fY
	u = fZ
	goto aC
a:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = H
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = G
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 36
	dK = 0
	goto j
aD:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	n = f7
	goto aE
aF:
	f9 = m.G0
	d = f9 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bu
	bw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bw
	bx = bw + 20
	ga = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb | 2
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(W+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gc
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	by = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	cL = 12
	cM = *(*int32)(unsafe.Add(a, uint32(W+cL)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(W+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(cN+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	gd = *(*int32)(unsafe.Add(a, uint32(cN+cL)))
	cP = base.B2i32(cO != gd)
	if cP == by {
		goto bg
	}
	bA = by
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	bB = bA
	e = d
	X = bz
	at = cP
	v = W
	Y = cM
	w = cO
	goto aG
bg:
	ge = *(*int32)(unsafe.Add(a, uint32(bz+48)))
	bA = ge
	goto bh
aH:
	m.StepsLeft = b - 1
	gg = Fn4591(m, 24600)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		z = bB
		A = X
		B = at
		C = v
		D = t
		E = Y
		F = w
		G = u
		H = 0
		goto a
	}
	x = gg
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	goto aK
aL:
	gk = m.G1
	if gk == 2 {
		goto bi
	}
	c = x
	cS = 0
bj:
	gs = m.G0
	gt = m.G1
	if gt != 0 {
		goto bk
	}
	bC = gs
bl:
	gu = m.G1
	gv = m.G1
	if gv == 2 {
		goto bm
	}
	cT = 0
bn:
	if base.B2i32(gu == 0)|base.B2i32(cT == 0) != 0 {
		goto bo
	}
	cV = c
bp:
	gF = m.G1
	if gF == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cY = 1
	gP = m.G1
	if gP == cY {
		z = x
		A = X
		B = at
		C = v
		D = t
		E = Y
		F = w
		G = u
		H = cY
		goto a
	}
	o = cX
	goto aM
br:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = c
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bC
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	cX = 0
	goto k
bi:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(cR)))
	gr = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	c = gq
	cS = gr
	goto bj
bk:
	bC = cS
	goto bl
bm:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cT = gB
	goto bn
bo:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	switch gC {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	case 3:
		goto bu
	}
	m.StepsLeft = b - 1
	Fn9752(m, 16981889, 16908617, 108, 16851544)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gE = m.G1
	if gE == 1 {
		goto br
	}
	cV = bD
	goto bp
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	m.StepsLeft = b - 1
	Fn9861(m, c)
	a = m.M
	b = m.StepsLeft
	bD = -1
	goto e
bu:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = 2
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	bD = gD
	goto e
bt:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = 2
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = cU
	bD = cU
	goto e
bq:
	m.G0 = bC
	cX = cV
	goto k
aN:
	if o != 0 {
		aA = x
		bI = X
		aB = t
		aC = Y
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = e
	gR = *(*int32)(unsafe.Add(a, _consts[76]))
	au = gR
	av = 0
	aw = e + 40
	goto aO
aP:
	cZ = 2
	gT = m.G1
	if gT == cZ {
		goto bv
	}
	ay = t
	bE = au
	bF = cZ
	bG = aw
bw:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto bx
	}
	c0 = 0
by:
	if base.B2i32(g2 == 0)|base.B2i32(c0 == 0) != 0 {
		goto bz
	}
	c2 = ay
bA:
	hc = m.G1
	if hc == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hm = m.G1
	if hm == 1 {
		z = au
		A = av
		B = o
		C = v
		D = t
		E = aw
		F = w
		G = u
		H = 2
		goto a
	}
	bH = c3
	goto aQ
bv:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(ax)))
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = gY
	bE = gZ
	bF = g0
	bG = g1
	goto bw
bC:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bG
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	c3 = 0
	goto l
bx:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	c0 = g9
	goto by
bz:
	c1 = 1
	m.StepsLeft = b - 1
	ha = Fn8648(m, ay, bE, bF, bG, c1)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == c1 {
		goto bC
	}
	c2 = ha
	goto bA
bB:
	c3 = c2
	goto l
aR:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = ho
	aN = av
	bR = v
	aO = bH
	aP = hp
	bS = w
	bT = u
	goto a1
aT:
	hr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Z = hr
	goto aU
aV:
	aa = 0
	ht = m.G1
	if ht == 2 {
		goto bD
	}
	aE = Z
	c4 = aa
	c5 = aa
	c6 = aa
bE:
	hC = m.G1
	if hC == 2 {
		goto bF
	}
	c7 = aa
bG:
	hJ = m.G1
	hK = m.G1
	if hK != 0 {
		goto bH
	}
	c8 = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(aE+c8)))
	da = 16
	db = c9 + da
	hL = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+da)))
	hM = *(*int32)(unsafe.Add(a, uint32(de+44)))
	hN = *(*int32)(unsafe.Add(a, uint32(dd+c8)))
	if hM == hN {
		goto bI
	}
	bJ = dc
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(c9+20)))
	bK = hL
	bL = df
	bM = bJ
	dg = base.B2i32(bJ == df)
bK:
	if dg != 0 {
		goto bL
	}
	dh = 1
bM:
	bN = 0
	hP = m.G1
	if base.B2i32(hP == bN)|base.B2i32(c7 == bN) != 0 {
		goto bN
	}
	di = bN
bO:
	if di != 0 {
		goto bP
	}
bQ:
	hR = m.G1
	if hR == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h1 = m.G1
	if h1 == 1 {
		z = aA
		A = bI
		B = o
		C = Z
		D = aB
		E = aC
		F = w
		G = u
		H = 3
		goto a
	}
	bO = dj
	goto aW
bD:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 16
	hx = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(aD)))
	hz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = hy
	c4 = hB
	c5 = hz
	c6 = hA
	goto bE
bS:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bK
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 16
	dj = 0
	goto m
bF:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c7 = hI
	goto bG
bH:
	bK = c4
	bL = c5
	bM = c6
	dg = aa
	goto bK
bI:
	hO = *(*int32)(unsafe.Add(a, uint32(de+48)))
	bJ = hO
	goto bJ
bL:
	dh = hJ
	goto bM
bN:
	di = dh
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn9091(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto bS
	}
	goto bQ
bR:
	dj = bK
	goto m
aX:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = h3
	aH = h4
	goto aY
aZ:
	ab = 0
	h6 = m.G1
	if h6 == 2 {
		goto bT
	}
	N = aG
	ac = aH
	dk = ab
	dl = ab
	dm = ab
	dn = ab
bU:
	ii = m.G1
	if ii == 2 {
		goto bV
	}
	bP = ab
bW:
	ip = m.G1
	if ip == 0 {
		goto bX
	}
	bQ = dk
	dq = dm
	aI = dn
bY:
	dr = dl
	ad = dq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = m.G1
	if iq == 0 {
		goto b0
	}
	aJ = dr
b1:
	it = m.G1
	if it == 0 {
		goto b2
	}
	aK = aJ
b3:
	iw = m.G1
	if iw == 0 {
		goto b4
	}
	aL = aK
b5:
	iy = m.G1
	ds = 0
	if base.B2i32(iy == ds)|base.B2i32(bP == ds) != 0 {
		goto b6
	}
b7:
	du = aL
b8:
	iB = m.G1
	if iB == 0 {
		goto b9
	}
	dw = du
ca:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bP == 1) != 0 {
		goto cb
	}
cc:
	iE = m.G1
	if iE == 0 {
		goto cd
	}
	dy = ad
ce:
	aM = dy
cf:
	iG = m.G1
	if iG == 0 {
		goto cg
	}
f:
	iR = m.G1
	if iR == 1 {
		z = aA
		A = bO
		B = o
		C = Z
		D = aB
		E = aC
		F = aG
		G = aH
		H = 4
		goto a
	}
	goto a0
bT:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 24
	ia = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(L)))
	ic = *(*int32)(unsafe.Add(a, uint32(L)+4))
	id = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(L)+20))
	N = ib
	ac = ic
	dk = ih
	dl = id
	dm = ie
	dn = ig
	goto bU
n:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = dA
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bQ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 24
	goto f
bV:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	bP = io
	goto bW
bX:
	do = N + 8
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp == ac {
		goto f
	}
	bQ = N + 20
	dq = dp
	aI = do
	goto bY
b0:
	ir = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	aJ = base.B2i32(is&2147418113 == 1431633921)
	goto b1
b2:
	if aJ != 0 {
		dw = aJ
		goto ca
	}
	iu = *(*int32)(unsafe.Add(a, uint32(N+16)))
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aK = base.B2i32(iu&(iv^-1) == 0)
	goto b3
b4:
	if aK != 0 {
		du = aK
		goto b8
	}
	ix = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aL = ix
	goto b5
b6:
	dt = 0
	m.StepsLeft = b - 1
	iz = Fn8012(m, aL, dt)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		dz = aL
		dA = dt
		goto n
	}
	goto b7
b9:
	dv = ad + 28
	*(*int32)(unsafe.Add(a, uint32(aI))) = dv
	aM = dv
	goto cf
cb:
	m.StepsLeft = b - 1
	Fn8786(m)
	a = m.M
	b = m.StepsLeft
	dx = 1
	iD = m.G1
	if iD == dx {
		dz = dw
		dA = dx
		goto n
	}
	goto cc
cd:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)))
	dy = iF
	goto ce
cg:
	iH = base.B2i32(ac != aM)
	if ac != aM {
		dr = iH
		ad = aM
		goto bZ
	}
	goto f
a2:
	*(*int32)(unsafe.Add(a, uint32(bR+12))) = aP
	iT = m.G0
	bU = iT - 16
	m.G0 = bU
	if P == 0 {
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, _consts[69]))
	if iU != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn9848(m, P)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bU + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dD = iZ + 20
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(dD))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bX = dD
	y = i1
	goto a3
ch:
	dB = *(*int32)(unsafe.Add(a, _consts[58]))
	if dB == 0 {
		goto ci
	}
	ae = dB
cj:
	if ae == 0 {
		aQ = ae
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, _consts[77]))
	if iW != 0 {
		aQ = ae
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ae+328)))
	m.StepsLeft = b - 1
	Fn4537(m, iX, P)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	iY = Fn4447(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, iY, P)
	a = m.M
	b = m.StepsLeft
	goto g
ci:
	bV = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bV
	bW = 0
	if bV == bW {
		aQ = bW
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	if dC == 0 {
		aQ = bW
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	ae = iV
	goto cj
a4:
	if o != 0 {
		dF = bX
		goto bc
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	i4 = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aR = base.B2i32(i3&(i4^-1) == 0)
	goto a5
a6:
	if aR != 0 {
		dE = aR
		goto ba
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aS = i6
	goto a7
a8:
	m.StepsLeft = b - 1
	i8 = Fn8012(m, aS, 0)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		z = aS
		A = aN
		B = o
		C = y
		D = aO
		E = aP
		F = bS
		G = bT
		H = 5
		goto a
	}
	goto a9
bb:
	m.G0 = e + 48
	dK = aO
	goto j
bd:
	jc = m.G1
	if jc == 2 {
		goto ck
	}
	bY = y
cl:
	jj = m.G1
	if jj == 2 {
		goto cm
	}
	dG = 0
cn:
	jq = m.G1
	if jq == 0 {
		goto co
	}
	bZ = bY
cp:
	js = m.G1
	dI = 0
	if base.B2i32(js == dI)|base.B2i32(dG == dI) != 0 {
		goto cq
	}
cr:
	ju = m.G1
	if ju == 0 {
		goto cs
	}
ct:
	jF = m.G1
	if jF == 1 {
		z = dF
		A = aN
		B = o
		C = y
		D = aO
		E = aP
		F = bS
		G = bT
		H = 6
		goto a
	}
	goto be
ck:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	bY = ji
	goto cl
cu:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = 0
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dJ
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = bZ
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + dJ
	goto ct
cm:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	dG = jp
	goto cn
co:
	dH = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	*(*int32)(unsafe.Add(a, uint32(dH+16))) = aN
	jr = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	bZ = jr
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn9660(m, bZ)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cu
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	aW = V
	aX = r
	aY = J
	aZ = K
	goto d
Q:
	jT = *(*int32)(unsafe.Add(a, uint32(p+180)))
	aT = jT
	goto R
S:
	m.StepsLeft = b - 1
	jV = Fn3076(m, aT, R)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		a0 = p
		a1 = aT
		a2 = r
		a3 = af
		a4 = ag
		a5 = 2
		goto b
	}
	dO = jV
	goto T
U:
	dP = p + 160
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	jZ = jY & 127
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(jZ)
	j0 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	dQ = j0 + 16
	j1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j1 | 2
	aU = *(*int32)(unsafe.Add(a, uint32(p+192)))
	dR = base.B2i32(aU == 0)
	if aU == 0 {
		aW = aU
		aX = dR
		aY = af
		aZ = ag
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(p+196)))
	b0 = j2
	aV = aU
	b1 = dR
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, b0)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		a0 = b0
		a1 = aV
		a2 = b1
		a3 = af
		a4 = ag
		a5 = 3
		goto b
	}
	goto X
Y:
	ki = *(*int64)(unsafe.Add(a, uint32(ah)))
	j6 = *(*int32)(unsafe.Add(a, _consts[69]))
	dS = j6 + 192
	kj = *(*int64)(unsafe.Add(a, uint32(dS)))
	bb = S
	cl = dS
	cm = aW
	bc = aX
	bd = aY
	ai = ai + 1
	aj = aZ
	dW = ki
	b2 = kj
	goto u
aa:
	m.G0 = l + 16
	m.StepsLeft = b
	return ai
}
func Fn8122(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e2, e3, e4, e5, e6, e, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, d, cJ, cK, cL, bd, be, bf, bg, bh, cM, bi int32
	var bj, bk, bl, fl, fm, fn, fo, fp, fq, fr, p, fs, ft, bm, bn, cN int32
	var ab, ax, c, ay, fu, bo, fv, bp, bq, fw, cO, fx, fy, fz, cP, cQ int32
	var cR, cS, f, fA, k, o, q, r, s, br, bs, bt, bu, bv, bw, fB int32
	var cT, bx, cU, fC, by, fD, ac, ad, t, Q, az, fE, fF, cV, cW, cX int32
	var fG, cY, cZ, fH, c0, fI, fJ, c1, fK, fL, bz, aA, bA, aB, fM, fN int32
	var fO, fP, fQ, fR, c2, fS, fT, g, c3, fU, fV, bB, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, c4, f4, c5, f5, bC, f6, c6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, ge, gf, gg, c8, c9, gh, da, gi, gj, gk, gl, gm, db int32
	var gn, dc, gp, aC, bD, bE, gq, gr, gs, gt, gu, gv, dd, aD, ae, af int32
	var ag, aE, ah, gw, bF, gx, gy, gz, gA, gB, V, gC, gD, gE, gF, gG int32
	var gH, aF, aG, aH, aI, W, de, gI, gJ, gK, gL, gM, gN, gO, bG, gP int32
	var gQ, df, R, dg, gR, dh, bH, gS, di, gT, gU, bI, gV, bJ, gW, gX int32
	var dj, gY, dk, bK, gZ, dl, dm, g0, g1, g2, g3, g4, g5, X, g6, g7 int32
	var g8, dn, g9, ai, ha, hb, hc, hd, do, dp, bL, bM, bN, bO, aJ, bP int32
	var he, Y, dq, aK, dr, ds, bQ, hf, hg, hh, dt, hi, du, bR, hj, dv int32
	var hk, aL, aM, hl, hm, dw, dx, dy, dz, dA, dB, dC, bS, bT, bU, bV int32
	var l, bW, hn, ho, dD, dE, dF, bX, dG, dH, hp, dI, u, bY, dJ, n int32
	var v, hq, bZ, hr, b0, dK, hs, ht, b1, hu, dL, dM, dN, b2, Z, hv int32
	var dO, hw, hx, b3, hy, hz, b4, dP, hA, hB, hC, aj, dQ, aN, b5, hD int32
	var aO, hE, hF, hG, hH, hI, aP, hJ, hK, hL, hM, aQ, dR, dS, b6, hN int32
	var hO, hP, hQ, hR, hS, hT, b7, hU, hV, dT, hW, aR, ak, hX, dU, b8 int32
	var hY, hZ, aS, h0, b9, h1, h2, aT, h3, ca, h4, h5, dV, dW, h6, dX int32
	var dY, dZ, h7, h8, h9, ia, ib, ic, aU, id, ie, ig, d0, ih, d1, aV int32
	var aW, O, ii, d2, cb, al, ij, ik, cc, d3, cd, il, im, in, io, aX int32
	var ip, d4, ce, iq, ir, is, d5, d6, d7, it, cf, iu, d8, d9, am, ea int32
	var aY, iv, iw, eb, ec, ed, cg, ee, ef, ix, eg, eh, ei, P, aZ, ch int32
	var S, iy, iz, iA, ej, ek, iB, iC, ci, iD, el, em, en, cj, ck, iE int32
	var eo, iF, iG, cl, iH, iI, iJ, iK, iL, cm, cn, iM, a0, iN, iO, iP int32
	var iQ, iR, a1, iS, iT, iU, iV, a2, ep, eq, co, iW, iX, iY, iZ, i0 int32
	var i1, i2, cp, i3, i4, er, i5, a3, an, i6, es, cq, i7, i8, cr, i9 int32
	var cs, ja, jb, ct, jc, cu, jd, je, jf, et, eu, ev, jg, jh, ji, jj int32
	var jk, jl, a4, jm, jn, jo, jp, jq, jr, js, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, jt, ju, jv, jw, jx, jy, h, jz int32
	var jA, jB int32
	var ew, jC, jD, ex, cv, cw, cx, a5, ey, ao, ez, cy, eA, eB, eC, eD int64
	var cz, a6, eE, ap, eF, cA, eG, eH, eI, eJ, cB, eK, jE, eL, eM, jF int64
	var eN, cC, cD, a7, cE, jG, aq, cF, eO, eP, cG, eQ, T, U, eR, eS int64
	var eT, eU, eV, eW, eX, a8, a9, eY, jH, ba, bb, ar, K, jI, i, jJ int64
	var cH, bc, eZ, as, jK, aa, e0, e1, cI, at, au, av, aw, L, N int64
	_ = jd
	j = 0
	ew = 0
	e2 = m.G1
	if e2 == 2 {
		goto t
	}
	d = l0
	cJ = j
	cK = j
	cL = j
	bd = j
	be = j
	bf = j
	bg = j
	bh = j
	cM = j
	bi = j
	bj = j
	bk = j
	bl = j
	ex = ew
	cv = ew
u:
	fl = m.G1
	if fl == 2 {
		goto v
	}
	p = j
w:
	fs = m.G1
	if fs == 0 {
		goto x
	}
	ab = cJ
	ax = cK
	c = cL
	ay = cM
	cw = ex
y:
	fu = m.G1
	if fu == 0 {
		goto z
	}
	bp = ab
	bq = ax
	a7 = cw
	cE = cv
A:
	fw = m.G1
	cO = 0
	if base.B2i32(fw == cO)|base.B2i32(p == cO) != 0 {
		goto B
	}
	aq = cE
C:
	fy = m.G1
	if fy == 0 {
		goto D
	}
	cP = bp
	cQ = ay
	eP = a7
E:
	cR = cP
	cS = bq
	f = cQ
	cG = eP
	eQ = aq
F:
	fA = m.G1
	if fA == 0 {
		goto G
	}
	k = bg
	o = bi
	q = bj
	r = bk
	s = bl
H:
	br = cR
	bs = cS
	bt = bd
	bu = be
	bv = bf
	bw = bh
	T = cG
	U = eQ
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = m.G1
	if fB == 0 {
		goto I
	}
	ac = br
	ad = bs
	t = bt
	Q = bu
	az = bv
J:
	fE = m.G1
	if fE == 0 {
		goto g
	}
	aA = ac
	bA = ad
	aB = bw
K:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	da = aA
M:
	gi = m.G1
	if gi == 0 {
		goto N
	}
	aC = da
	bD = bA
	bE = az
O:
	gq = m.G1
	if gq == 0 {
		goto P
	}
	aD = aC
	ae = bD
	af = t
	ag = Q
	aE = bE
	ah = aB
	a8 = T
	a9 = U
Q:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
	ai = aD
S:
	ha = m.G1
	if ha == 0 {
		goto T
	}
	do = ai
	dp = aE
U:
	bL = do
	bM = ae
	bN = af
	bO = ag
	aJ = dp
	bP = ah
	ba = a8
	bb = a9
h:
	he = m.G1
	if he == 0 {
		goto V
	}
	dy = bL
	dz = bM
	dA = bN
	dB = bO
	dC = bP
W:
	bS = dy
	bT = dz
	bU = dA
	bV = dB
	l = aJ
	bW = dC
	ar = ba
	K = bb
i:
	hn = m.G1
	if hn == 0 {
		goto X
	}
	u = bS
	bY = bT
	dJ = bU
	n = bV
	v = bW
Y:
	hq = m.G1
	if hq == 0 {
		goto Z
	}
	b2 = bY
	Z = dJ
aa:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
	b3 = b2
ac:
	hy = m.G1
	if hy == 0 {
		goto ad
	}
	aN = u
	b5 = b3
ae:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	d1 = aN
ag:
	aV = d1
	aW = b5
	O = Z
c:
	ii = m.G1
	if ii == 0 {
		goto ah
	}
	cb = aV
	al = aW
	i = ar
ai:
	ij = m.G1
	if ij == 0 {
		goto aj
	}
	cd = cb
ak:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(p == 5) != 0 {
		goto al
	}
	cH = K
am:
	in = m.G1
	if in == 0 {
		goto an
	}
	aX = cd
	as = cH
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	ce = aX
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(p == 6) != 0 {
		goto ar
	}
	aa = as
as:
	is = m.G1
	if is != 0 {
		goto at
	}
	d5 = base.B2i32(uint64(i) < uint64(aa))
	if uint64(i) < uint64(aa) {
		aY = d5
		av = i
		aw = aa
		goto d
	}
	d6 = d5
	e0 = i - aa
au:
	d7 = d6
	e1 = aa
	cI = e0
av:
	it = m.G1
	if it == 0 {
		goto aw
	}
ax:
	cf = d7
	at = cI
	au = e1
j:
	iu = m.G1
	if iu == 0 {
		goto ay
	}
	aY = cf
	av = at
	aw = au
d:
	iv = m.G1
	if iv == 0 {
		goto az
	}
	ei = d
	P = aY
	aZ = al
	ch = O
	S = k
aA:
	iy = m.G1
	if iy == 0 {
		goto aB
	}
	cj = ei
	ck = aZ
aC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(p == 7) != 0 {
		goto aD
	}
	cl = cj
aE:
	iH = m.G1
	if iH == 0 {
		goto aF
	}
	cn = P
aG:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(p == 8) != 0 {
		goto aH
	}
b:
	jq = m.G1
	if jq == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 72
	e6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jC = *(*int64)(unsafe.Add(a, uint32(e)+20))
	jD = *(*int64)(unsafe.Add(a, uint32(e)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fh = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = e7
	cJ = fk
	cK = e8
	cL = e9
	bd = fa
	be = fb
	bf = fc
	bg = fd
	bh = fe
	cM = ff
	bi = fg
	bj = fh
	bk = fi
	bl = fj
	ex = jC
	cv = jD
	goto u
a:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = J
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = I
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 72
	m.StepsLeft = b
	return 0
v:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	p = fr
	goto w
x:
	ft = m.G0
	bm = ft - 80
	m.G0 = bm
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = bn
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	ab = cN
	ax = base.B2i32(cN == bn)
	c = bm
	ay = bn
	cw = 0
	goto y
z:
	if ax != 0 {
		cR = ab
		cS = ax
		f = ay
		cG = cw
		eQ = cv
		goto F
	}
	cx = *(*int64)(unsafe.Add(a, uint32(ab)))
	a5 = 0
	ey = 1000000000
	ao = 32
	ez = int64(uint64(cx) >> (uint(ao) % 64))
	cy = 4294967295
	eA = cx & cy
	eB = ey * eA
	eC = int64(uint64(eB)>>(uint(ao)%64)) + ey*ez
	eD = eA*a5 + eC&cy
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx*a5 + a5 + a5*ez + int64(uint64(eC)>>(uint(ao)%64)) + int64(uint64(eD)>>(uint(ao)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = eB&cy | eD<<(uint(ao)%64)
	bo = c + 16
	cz = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	a6 = 0
	eE = 1000
	ap = 32
	eF = int64(uint64(cz) >> (uint(ap) % 64))
	cA = 4294967295
	eG = cz & cA
	eH = eE * eG
	eI = int64(uint64(eH)>>(uint(ap)%64)) + eE*eF
	eJ = eG*a6 + eI&cA
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = cz*a6 + a6 + a6*eF + int64(uint64(eI)>>(uint(ap)%64)) + int64(uint64(eJ)>>(uint(ap)%64))
	*(*int64)(unsafe.Add(a, uint32(bo))) = eH&cA | eJ<<(uint(ap)%64)
	cB = -1
	eK = *(*int64)(unsafe.Add(a, uint32(c)))
	jE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eL = eK + jE
	if uint64(eL) < uint64(eK) {
		goto aJ
	}
	eM = eL
aK:
	jF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if jF != 0 {
		goto aL
	}
	eN = eM
aM:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fv = base.B2i32(cC != 0)
	if cC != 0 {
		goto aN
	}
	cD = eN
aO:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cD
	bp = fv
	bq = bo
	a7 = cD
	cE = cC
	goto A
aJ:
	eM = cB
	goto aK
aL:
	eN = cB
	goto aM
aN:
	cD = cB
	goto aO
B:
	m.StepsLeft = b - 1
	jG = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		w = d
		x = bp
		y = bq
		z = bd
		A = be
		B = bf
		C = bg
		D = bh
		E = ay
		F = bi
		G = bj
		H = bk
		I = bl
		L = a7
		N = cE
		J = 0
		goto a
	}
	aq = jG
	goto C
D:
	cF = a7 + aq
	fz = base.B2i32(uint64(cF) < uint64(aq))
	if uint64(cF) < uint64(aq) {
		goto aP
	}
	eO = cF
aQ:
	cP = fz
	cQ = c - -64
	eP = eO
	goto E
aP:
	eO = -1
	goto aQ
G:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cG
	k = d + 4
	o = d + 8
	q = d + 8220
	r = d + 4120
	s = d + 20
	goto H
I:
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cT
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = bx + 160
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fC & 3
	by = *(*int32)(unsafe.Add(a, uint32(bx+24)))
	fD = *(*int32)(unsafe.Add(a, uint32(by+20)))
	ac = fD ^ cT
	ad = by + 16
	t = bx
	Q = cU
	az = by + 84
	goto J
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ad)))
	cV = 0
	cW = base.B2i32(fF&ac == cV)
	if cW == cV {
		goto aR
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cX == 0 {
		goto aS
	}
	cZ = cX
aT:
	*(*int32)(unsafe.Add(a, uint32(t+196))) = t
	*(*int32)(unsafe.Add(a, uint32(t+192))) = 0
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	c0 = 1
	fI = fH&252 | c0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(t+168))) = c + 52
	fJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	c1 = fJ + 172
	fK = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fK + c0
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(fL+24)))
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79]))) = 0
	aA = bz + 112
	bA = bz + 24708
	aB = cZ
	goto K
aR:
	bS = ac
	bT = ad
	bU = t
	bV = Q
	l = 27
	bW = cW
	ar = T
	K = U
	goto i
aS:
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	cY = fG & ac
	if cY != 0 {
		goto g
	}
	cZ = cY
	goto aT
L:
	fN = m.G1
	if fN == 2 {
		goto aU
	}
	g = aA
	c3 = 0
aV:
	fU = m.G0
	fV = m.G1
	if fV != 0 {
		goto aW
	}
	bB = fU
aX:
	fW = m.G1
	fX = m.G1
	if fX == 2 {
		goto aY
	}
	c4 = 0
aZ:
	if base.B2i32(fW == 0)|base.B2i32(c4 == 0) != 0 {
		goto a0
	}
	c6 = g
a1:
	f7 = m.G1
	if f7 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c9 = 1
	gh = m.G1
	if gh == c9 {
		w = d
		x = aA
		y = bA
		z = t
		A = Q
		B = az
		C = k
		D = aB
		E = f
		F = o
		G = q
		H = r
		I = s
		L = T
		N = U
		J = c9
		goto a
	}
	da = c8
	goto M
a3:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = g
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bB
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	c8 = 0
	goto k
aU:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(c2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	g = fS
	c3 = fT
	goto aV
aW:
	bB = c3
	goto aX
aY:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c4 = f3
	goto aZ
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	switch f4 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	case 3:
		goto a6
	}
	m.StepsLeft = b - 1
	Fn9752(m, 16981889, 16908617, 108, 16851544)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f6 = m.G1
	if f6 == 1 {
		goto a3
	}
	c6 = bC
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 24584
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	m.StepsLeft = b - 1
	Fn9861(m, g)
	a = m.M
	b = m.StepsLeft
	bC = -1
	goto e
a6:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = 2
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	bC = f5
	goto e
a5:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = 2
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = c5
	bC = c5
	goto e
a2:
	m.G0 = bB
	c8 = c6
	goto k
N:
	gj = *(*int32)(unsafe.Add(a, uint32(k)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+24)))
	gl = m.G0
	*(*int32)(unsafe.Add(a, uint32(gk+104))) = gl - 4
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	db = *(*int32)(unsafe.Add(a, uint32(gm+24)))
	gn = *(*int32)(unsafe.Add(a, uint32(db+20)))
	dc = gn ^ -1
	gp = *(*int32)(unsafe.Add(a, uint32(db+16)))
	aC = dc & gp & 10
	bD = dc
	bE = 27
	goto O
P:
	if aC != 0 {
		bL = aC
		bM = bD
		bN = t
		bO = Q
		aJ = bE
		bP = aB
		ba = T
		bb = U
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto a7
	}
	eW = T
	eX = U
	dd = 0
a8:
	aD = dd
	ae = gr
	af = gs
	ag = gt
	aE = 0
	ah = gu
	a8 = eW
	a9 = eX
	goto Q
a7:
	eR = *(*int64)(unsafe.Add(a, uint32(f)))
	eS = 1000000000
	eT = base.I64_div_u_s(eR, eS)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eT
	eU = eT * eS
	gv = base.I32_div_u_s(base.I32_wrap_i64(eR-eU), int32(1000))
	eV = base.I64_extend_i32_u(gv)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eV
	eW = eV
	eX = eU
	dd = c + 32
	goto a8
R:
	bF = 0
	gx = m.G1
	if gx == 2 {
		goto a9
	}
	aF = ah
	aG = ag
	aH = af
	aI = ae
	W = aD
	de = bF
ba:
	gI = m.G1
	if gI == 2 {
		goto bb
	}
	bG = bF
bc:
	gP = m.G1
	if gP == 0 {
		goto bd
	}
	R = de
	dg = bF
be:
	gR = m.G1
	if gR == 0 {
		goto bf
	}
	bH = W
bg:
	gS = m.G1
	di = 0
	if base.B2i32(gS == di)|base.B2i32(bG == di) != 0 {
		goto bh
	}
	bI = bH
bi:
	gV = m.G1
	if gV == 0 {
		bK = bI
		goto l
	}
	bJ = bI
bj:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bG == 1) != 0 {
		goto bk
	}
	dk = bJ
bl:
	bK = dk
l:
	gZ = m.G1
	if gZ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g9 = m.G1
	if g9 == 1 {
		w = d
		x = aD
		y = ae
		z = af
		A = ag
		B = aE
		C = k
		D = ah
		E = f
		F = o
		G = q
		H = r
		I = s
		L = a8
		N = a9
		J = 2
		goto a
	}
	ai = dn
	goto S
a9:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 24
	gB = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(V)))
	gD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(V)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aF = gC
	aG = gD
	aH = gE
	aI = gF
	W = gG
	de = gH
	goto ba
n:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = dm
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = R
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 24
	dn = 0
	goto m
bb:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bG = gO
	goto bc
bd:
	gQ = m.G0
	df = gQ - 16
	m.G0 = df
	R = df
	dg = base.B2i32(W == 0)
	goto be
bf:
	if dg != 0 {
		bJ = W
		goto bj
	}
	eY = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if !(1000000 <= uint64(eY)) {
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
		jH = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(R))) = jH
		dh = base.I32_wrap_i64(eY) * 1000
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = dh
		bH = dh
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	bK = -1
	goto l
bh:
	m.StepsLeft = b - 1
	gT = Fn9689(m, aF, aG, aH, aI, R)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		dl = bH
		dm = 0
		goto n
	}
	bI = gT
	goto bi
bk:
	m.StepsLeft = b - 1
	gX = Fn9689(m, aF, aG, aH, aI, 0)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gY = m.G1
	if gY == dj {
		dl = bJ
		dm = dj
		goto n
	}
	dk = gX
	goto bl
bm:
	m.G0 = R + 16
	dn = bK
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ai
	hb = base.B2i32(0 <= ai)
	if 0 <= ai {
		bL = hb
		bM = ae
		bN = af
		bO = ag
		aJ = aE
		bP = ah
		ba = a8
		bb = a9
		goto h
	}
	hc = 18889332
	hd = *(*int32)(unsafe.Add(a, _consts[60]))
	do = hc
	dp = hd
	goto U
V:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(Y+192))) = 0
	dq = Y + 24
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = Y + 12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bQ = ds + 228
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aK != hf {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK
	hg = *(*int32)(unsafe.Add(a, uint32(ds+244)))
	if hg != 0 {
		goto bp
	}
	bR = bQ
bq:
	*(*int32)(unsafe.Add(a, uint32(Y+168))) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(dr)))
	dv = hj + 172
	hk = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = hk - 1
	aL = Y + 160
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	hl = base.B2i32(aM&3 != 1)
	if aM&3 != 1 {
		bS = aL
		bT = aM
		bU = hl
		bV = bR
		l = aJ
		bW = aK
		ar = ba
		K = bb
		goto i
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	dw = hm & 3
	dx = dw | aM&252
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dx)
	dy = aL
	dz = dx
	dA = dw
	dB = bR
	dC = aK
	goto W
bn:
	*(*int32)(unsafe.Add(a, uint32(Y+164))) = 0
	goto bo
bp:
	hh = *(*int32)(unsafe.Add(a, uint32(dq)))
	dt = hh + 16
	hi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = hi | 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	bR = du
	goto bq
X:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	dD = *(*int32)(unsafe.Add(a, uint32(ho+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+180)))
	bX = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = 0
	dH = base.B2i32(bX&8192 == dG)
	if dH == dG {
		goto br
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	dI = hp
bs:
	u = dD
	bY = dI
	dJ = bX
	n = dE
	v = dH
	goto Y
br:
	dI = int32(uint32(bX)>>15) & 127
	goto bs
Z:
	if bY == 0 {
		goto bt
	}
	dK = n + 160
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	ht = hs & 127
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(ht)
	b1 = u + 16
	hu = *(*int32)(unsafe.Add(a, uint32(b1)))
	dL = hu | 2
	*(*int32)(unsafe.Add(a, uint32(b1))) = dL
	dM = b1
	dN = dL
bu:
	b2 = dM
	Z = dN
	goto aa
bt:
	bZ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hr = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b0 = bZ & (hr ^ -1)
	if b0 != 0 {
		dM = b0
		dN = bZ
		goto bu
	}
	aV = u
	aW = b0
	O = bZ
	goto c
ab:
	dO = 1
	m.StepsLeft = b - 1
	hw = Fn8012(m, n, dO)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == dO {
		w = d
		x = u
		y = b2
		z = Z
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = ar
		N = K
		J = 3
		goto a
	}
	b3 = hw
	goto ac
ad:
	if b3 == 0 {
		goto bv
	}
bw:
	hB = *(*int32)(unsafe.Add(a, uint32(n+248)))
	if hB != 0 {
		goto bx
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n+244)))
	aj = hC
by:
	dQ = base.B2i32(aj == 2)
	if aj == 2 {
		aV = aj
		aW = dQ
		O = Z
		goto c
	}
	aN = aj
	b5 = dQ
	goto ae
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u+20)))
	b4 = hz ^ -1
	dP = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hA = base.B2i32(b4&dP&10 == 0)
	if b4&dP&10 == 0 {
		aV = hA
		aW = b4
		O = Z
		goto c
	}
	goto bw
bx:
	aj = 2
	goto by
af:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto bz
	}
	aQ = aN
	dR = aO
	dS = aO
	b6 = aO
bA:
	hN = m.G1
	if hN == 2 {
		goto bB
	}
	b7 = aO
bC:
	hU = m.G1
	if hU == 0 {
		goto bD
	}
	aR = dR
	ak = dS
bE:
	hX = m.G1
	dU = 0
	if base.B2i32(hX == dU)|base.B2i32(b7 == dU) != 0 {
		goto bF
	}
	aS = aR
bG:
	h0 = m.G1
	if h0 != 0 {
		goto bH
	}
	b9 = base.B2i32(aS != 10)
bI:
	h1 = m.G1
	if h1 == 0 {
		goto bJ
	}
	aT = aS
bK:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(b7 == 1) != 0 {
		goto bL
	}
	dV = aT
bM:
	dW = dV
bN:
	h6 = m.G1
	if h6 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ih = m.G1
	if ih == 1 {
		w = d
		x = aN
		y = b5
		z = Z
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = ar
		N = K
		J = 4
		goto a
	}
	d1 = d0
	goto ag
bz:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 16
	hI = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	hK = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = hJ
	dR = hM
	dS = hK
	b6 = hL
	goto bA
p:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = dZ
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dY
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 16
	d0 = 0
	goto o
bB:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	b7 = hT
	goto bC
bD:
	hV = m.G0
	dT = hV - 16
	m.G0 = dT
	hW = *(*int32)(unsafe.Add(a, _consts[80]))
	aR = hW
	ak = dT
	goto bE
bF:
	b8 = 0
	m.StepsLeft = b - 1
	hY = Fn8761(m, aQ, aR, b8, b8)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		dX = aR
		dY = b6
		dZ = b8
		goto p
	}
	aS = hY
	goto bG
bH:
	b9 = b6
	goto bI
bJ:
	if b9 != 0 {
		dW = aS
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	h2 = *(*int32)(unsafe.Add(a, _consts[81]))
	aT = h2
	goto bK
bL:
	ca = 1
	m.StepsLeft = b - 1
	h4 = Fn8624(m, aQ, aT, ca, ak)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == ca {
		dX = aT
		dY = b9
		dZ = ca
		goto p
	}
	dV = h4
	goto bM
bO:
	m.G0 = ak + 16
	d0 = dW
	goto o
ah:
	jI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cb = d2
	al = base.B2i32(0 <= d2)
	i = jI
	goto ai
aj:
	if al != 0 {
		aX = cb
		as = K
		goto ao
	}
	ik = base.B2i32(l != 27)
	if l != 27 {
		aY = ik
		av = i
		aw = K
		goto d
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cc
	d3 = base.B2i32(f == cc)
	if f == cc {
		cf = d3
		at = i
		au = K
		goto j
	}
	cd = d3
	goto ak
al:
	m.StepsLeft = b - 1
	jJ = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		w = d
		x = cd
		y = al
		z = O
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = i
		N = K
		J = 5
		goto a
	}
	cH = jJ
	goto am
an:
	bc = i - cH
	io = base.B2i32(uint64(i) < uint64(bc))
	if uint64(i) < uint64(bc) {
		goto bP
	}
	eZ = bc
bQ:
	d7 = io
	e1 = bc
	cI = eZ
	goto av
bP:
	eZ = 0
	goto bQ
ap:
	if aX != 0 {
		aY = aX
		av = i
		aw = as
		goto d
	}
	d4 = base.B2i32(f == 0)
	if f == 0 {
		cf = d4
		at = i
		au = as
		goto j
	}
	ce = d4
	goto aq
ar:
	m.StepsLeft = b - 1
	jK = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		w = d
		x = ce
		y = al
		z = O
		A = n
		B = l
		C = k
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = i
		N = as
		J = 6
		goto a
	}
	aa = jK
	goto as
at:
	d6 = ce
	e0 = i
	goto au
aw:
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	goto ax
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d8 != 0 {
		goto bR
	}
bS:
	d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if d9 != 0 {
		goto bT
	}
bU:
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ea = base.B2i32(am == 0)
	if am == 0 {
		br = am
		bs = ea
		bt = O
		bu = n
		bv = l
		bw = v
		T = at
		U = au
		goto f
	}
	base.MemoryCopy(m, am, q, int32(4100))
	br = am
	bs = ea
	bt = O
	bu = n
	bv = l
	bw = v
	T = at
	U = au
	goto f
bR:
	base.MemoryCopy(m, d8, s, int32(4100))
	goto bS
bT:
	base.MemoryCopy(m, d9, r, int32(4100))
	goto bU
az:
	iw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(iw+24)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+180)))
	cg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if cg&8192 != 0 {
		goto bV
	}
	ef = ed + 12
	ix = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = ef
	eh = ix
bW:
	ei = eg
	P = eb
	aZ = eh
	ch = cg
	S = ec
	goto aA
bV:
	ee = int32(uint32(cg) >> 15)
	eg = ee
	eh = ee & 127
	goto bW
aB:
	if aZ == 0 {
		goto bX
	}
	ek = S + 160
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	iC = iB & 127
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(iC)
	ci = P + 16
	iD = *(*int32)(unsafe.Add(a, uint32(ci)))
	el = iD | 2
	*(*int32)(unsafe.Add(a, uint32(ci))) = el
	em = el
	en = ci
bY:
	cj = em
	ck = en
	goto aC
bX:
	iz = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iA = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ej = iz & (iA ^ -1)
	if ej != 0 {
		em = ej
		en = aZ
		goto bY
	}
	goto b
aD:
	eo = 1
	m.StepsLeft = b - 1
	iF = Fn8012(m, S, eo)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == eo {
		w = cj
		x = P
		y = ck
		z = ch
		A = n
		B = l
		C = S
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = av
		N = aw
		J = 7
		goto a
	}
	cl = iF
	goto aE
aF:
	if cl == 0 {
		goto bZ
	}
b0:
	iK = *(*int32)(unsafe.Add(a, uint32(S+248)))
	if iK != 0 {
		goto b1
	}
	iL = *(*int32)(unsafe.Add(a, uint32(S+244)))
	cm = iL
b2:
	if cm == 2 {
		goto b
	}
	cn = cm
	goto aG
bZ:
	iI = *(*int32)(unsafe.Add(a, uint32(P+16)))
	iJ = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if iI&(iJ^-1)&10 == 0 {
		goto b
	}
	goto b0
b1:
	cm = 2
	goto b2
aH:
	a0 = 0
	iN = m.G1
	if iN == 2 {
		goto b3
	}
	a2 = cn
	ep = a0
	eq = a0
	co = a0
b4:
	iW = m.G1
	if iW == 2 {
		goto b5
	}
	cp = a0
b6:
	i3 = m.G1
	if i3 == 0 {
		goto b7
	}
	a3 = ep
	an = eq
b8:
	i6 = m.G1
	es = 0
	if base.B2i32(i6 == es)|base.B2i32(cp == es) != 0 {
		goto b9
	}
	cr = a3
ca:
	i9 = m.G1
	if i9 != 0 {
		goto cb
	}
	cs = base.B2i32(cr != 10)
cc:
	ja = m.G1
	if ja == 0 {
		goto cd
	}
	ct = cr
ce:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cp == 1) != 0 {
		goto cf
	}
q:
	jf = m.G1
	if jf == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jp = m.G1
	if jp == 1 {
		w = cl
		x = cn
		y = ck
		z = ch
		A = n
		B = l
		C = S
		D = v
		E = f
		F = o
		G = q
		H = r
		I = s
		L = av
		N = aw
		J = 8
		goto a
	}
	goto b
b3:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 16
	iR = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(a1)))
	iT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = iS
	ep = iV
	eq = iT
	co = iU
	goto b4
s:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ev
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = eu
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	goto r
b5:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	cp = i2
	goto b6
b7:
	i4 = m.G0
	er = i4 - 16
	m.G0 = er
	i5 = *(*int32)(unsafe.Add(a, _consts[80]))
	a3 = i5
	an = er
	goto b8
b9:
	cq = 0
	m.StepsLeft = b - 1
	i7 = Fn8761(m, a2, a3, cq, cq)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		et = a3
		eu = co
		ev = cq
		goto s
	}
	cr = i7
	goto ca
cb:
	cs = co
	goto cc
cd:
	if cs != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	jb = *(*int32)(unsafe.Add(a, _consts[81]))
	ct = jb
	goto ce
cf:
	cu = 1
	m.StepsLeft = b - 1
	jd = Fn8624(m, a2, ct, cu, an)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == cu {
		et = ct
		eu = cs
		ev = cu
		goto s
	}
	goto q
cg:
	m.G0 = an + 16
	goto r
aI:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jr < 0 {
		goto ch
	}
ci:
	js = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.G0 = c + 80
	m.StepsLeft = b
	return js
ch:
	*(*int32)(unsafe.Add(a, _consts[60])) = l
	goto ci
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f5, f6, f7, f8, f9, H, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, K, c, u, a9, dp, bS, aI, dq, aJ, aK, aL, aM, gm int32
	var gn, gp, gq, gr, gs, gt, e, gu, dr, ds, bT, L, gv, dt, du, gw int32
	var gx, ba, dv, gy, ah, gz, gA, dw, gB, bb, gC, dx, F, ai, W, bU int32
	var aN, bc, bV, aj, gD, gE, gF, ac, gG, gH, bW, gI, bX, dy, dz, bY int32
	var ak, gJ, bZ, gK, gL, gM, gN, gO, dA, gP, gQ, dB, dC, gR, gS, gT int32
	var gU, gV, gW, gX, dD, gY, gZ, dE, g0, bd, be, g1, g2, dF, bf, g3 int32
	var dG, g4, g5, dH, b0, g6, g7, g8, g9, ha, hb, hc, dI, hd, he, hf int32
	var dJ, hg, S, hh, hi, hj, hk, dK, al, bg, hl, bh, hm, hn, aO, bi int32
	var aP, ho, hp, hq, bj, hr, hs, dL, am, bk, bl, bm, dM, ht, dN, bn int32
	var b1, bo, aQ, hu, bp, b2, b3, b4, dO, dP, dQ, dR, dS, T, t, v int32
	var w, x, I, y, hv, hw, U, dT, hx, bq, hy, hz, hA, hB, hC, aR int32
	var hD, hE, hF, hG, hH, Q, R, dU, dV, dW, hI, hJ, hK, hL, hM, hN int32
	var hO, br, hP, hQ, dX, ad, b5, hR, hS, hT, b6, hU, hV, b7, hW, hX int32
	var hY, bs, b8, b9, hZ, dY, h0, h1, bt, h2, h3, bu, h4, h5, dZ, h6 int32
	var ca, h7, h8, h9, ia, ib, cb, cc, cd, ic, id, ie, ig, ih, ii, aS int32
	var ij, ik, il, im, in, bv, io, ip, d0, iq, d1, ir, ce, cf, d2, d3 int32
	var d4, is, d5, d6, it, cg, d7, d8, iu, iv, d9, ea, ch, ci, iw, ix int32
	var iy, eb, an, iz, ec, V, iA, iB, iC, aT, d, aU, iD, iE, iF, cj int32
	var ck, ed, ee, iG, iH, iI, iJ, cl, ef, eg, iK, iL, eh, ao, iM, bw int32
	var bx, aV, iN, ei, iO, iP, iQ, iR, ej, X, iS, by, iT, ek, iU, iV int32
	var iW, O, iX, iY, iZ, el, i0, i1, i2, aW, G, i3, i4, cm, i5, i6 int32
	var i7, i8, i9, em, ja, jb, en, eo, jc, jd, je, jf, jg, jh, ji, ep int32
	var jj, jk, eq, jl, bz, bA, jm, jn, er, bB, jo, es, jp, jq, et, cn int32
	var jr, js, jt, ju, jv, jw, jx, eu, jy, jz, jA, ev, jB, Y, jC, jD int32
	var ew, co, cp, cq, jE, jF, jG, ex, cr, ap, jH, ey, cs, z, jI, ct int32
	var ez, jJ, jK, cu, cv, bC, eA, eB, eC, eD, eE, cw, eF, eG, eH, cx int32
	var eI, cy, eJ, eK, jL, aX, cz, jM, eL, jN, jO, jP, jQ, jR, cA, jS int32
	var jT, jU, cB, cC, cD, jV, jW, jX, jY, jZ, j0, j1, eM, j2, bD, j3 int32
	var eN, j4, j5, eO, j6, j7, j8, j9, ka, kb, kc, cE, kd, ke, kf, eP int32
	var kg, C, kh, eQ, cF, ki, kj, kk, eR, D, kl, eS, km, eT, bE, kn int32
	var ko, kp, kq, kr, bF, ks, kt, ku, kv, Z, cG, cH, cI, kw, kx, ky int32
	var kz, kA, kB, kC, bG, kD, eU, eV, kE, kF, ae, kG, eW, kH, eX, kI int32
	var eY, cJ, af, kJ, kK, eZ, kL, e0, kM, cK, kN, cL, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, bH, e9, cM, kO, fa, kP, kQ, fb, kR, kS, cN, cO int32
	var cP, cQ, cR, kT, kU, kV, kW, kX, kY, bI, kZ, k0, k1, fc, k2, cS int32
	var k3, aY, k4, k5, k6, fd, fe, k7, cT, k8, k9, la, lb, lc, aZ, ld int32
	var le, lf, lg, lh, aq, a0, ar, ff, fg, li, lj, lk, ll, lm, ln, lo int32
	var cU, lp, lq, fh, cV, fi, lr, ls, fj, fk, bJ, cW, a1, lt, fl, lu int32
	var lv, cX, lw, lx, fm, ly, lz, fn, fo, lA, lB, lC, lD, lE, lF, a2 int32
	var lG, lH, lI, fp, lJ, cY, lK, cZ, lL, lM, lN, fq, E, A, lO, c0 int32
	var lP, lQ, lR, lS, lT, a3, lU, lV, lW, lX, lY, as, a4, at, fr, fs int32
	var lZ, l3, l4, l5, l6, l7, l8, c1, l9, ma, ft, c2, fu, mb, mc, fv int32
	var fw, bK, c3, a5, md, fx, me, mf, c4, mg, mh, fy, mi, mj, fz, fA int32
	var mk, ml, mm, mn, mo, mp, a6, mq, mr, ms, fB, mt, fC, mu, mv, mw int32
	var a7, mx, my, c5, mz, mA, mB, mC, mD, fD, mE, mF, fE, fF, mG, mH int32
	var mI, mJ, mK, mL, mM, fG, mN, mO, fH, mP, bL, bM, mQ, mR, fI, bN int32
	var mS, fJ, mT, mU, fK, c6, mV, mW, mX, mY, mZ, m0, m1, fL, m2, m3 int32
	var m4, fM, m5, aa, m6, m7, fN, c7, c8, c9, m8, m9, na, fO, da, ab int32
	var nb, nc, db, bO, nd, ne, nf, fP, fQ, fR, fS, fT, ng, nh, fU, fV int32
	var au, av, aw, ax, ay, ni, nj, ag, az, aA, aB, aC, aD, aE, nk, nl int32
	var nm, bP, aF, dc, dd, de, df, dg, nn, no, bQ, np, dh, a8, nq, di int32
	var fW, nr, ns, dj, fX, nt, nu, dk, fY, nv, nw, fZ, bR, nx, dl, dm int32
	var dn, f0, ny, nz, nA, f, g, h, i, j, k, l, n, o, p, q int32
	var r, nB, nC, nD, nE, nF, nG, J, nH, nI, nJ int32
	var nK, N, aG, f1, do, aH, f2, f3, B, nL, nM, f4, nN, nO, s int64
	_ = nj
	P = 0
	f5 = m.G1
	if f5 == 2 {
		goto N
	}
	K = l0
	c = l1
	u = l2
	a9 = P
	dp = P
	bS = P
	aI = P
	dq = P
	aJ = P
	aK = P
	aL = P
	aM = P
	N = 0
O:
	gm = m.G1
	if gm == 2 {
		goto P
	}
	e = P
Q:
	gu = m.G1
	if gu == 0 {
		goto R
	}
	bT = dp
	L = dq
S:
	gv = m.G1
	dt = 0
	if base.B2i32(gv == dt)|base.B2i32(e == dt) != 0 {
		goto T
	}
	ba = bT
U:
	if ba != 0 {
		goto V
	}
	dv = 0
W:
	gy = m.G1
	if gy != 0 {
		goto X
	}
	ah = dv
Y:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	bb = a9
aa:
	gC = m.G1
	if gC == 0 {
		goto ab
	}
	dx = ba
ac:
	F = bb
	ai = dx
	W = ah
	bU = aI
	aN = aJ
	bc = aK
	bV = aL
	aj = aM
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
	ac = bV
af:
	gG = m.G1
	if gG == 0 {
		goto ag
	}
	bW = bU
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	bY = bW
	ak = bc
aj:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 3) != 0 {
		goto ak
	}
	S = aN
al:
	hh = m.G1
	if hh == 0 {
		goto am
	}
	al = bY
	bg = aj
an:
	hl = m.G1
	if hl == 0 {
		goto ao
	}
	aO = S
	bi = ak
	aP = bg
ap:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 4) != 0 {
		goto aq
	}
	bj = bi
ar:
	hr = m.G1
	if hr == 0 {
		goto as
	}
	dL = al
at:
	am = dL
	bk = aO
	bl = bj
	bm = aP
e:
	if am != 0 {
		goto au
	}
	dM = F + 16
av:
	ht = m.G1
	if ht != 0 {
		goto aw
	}
	dN = dM
ax:
	bn = bk
	b1 = bl
	bo = bm
	aQ = dN
n:
	hu = m.G1
	if hu == 0 {
		goto ay
	}
	dO = F
	dP = ai
	dQ = W
	dR = b1
az:
	dS = dO
	T = dP
	t = dQ
	v = aQ
	w = bn
	x = dR
	I = ac
	y = bo
aA:
	hv = m.G1
	hw = m.G1
	if hw != 0 {
		goto aB
	}
	U = base.B2i32(T == 0)
aC:
	if U != 0 {
		goto aD
	}
	dT = 1
aE:
	if dT != 0 {
		goto aF
	}
	V = K
	f2 = N
aG:
	iA = m.G1
	if iA == 0 {
		goto aH
	}
	d = V
	aU = T
	B = f2
aI:
	iD = m.G1
	if iD == 0 {
		goto aJ
	}
	ao = aU
aK:
	iM = m.G1
	if iM == 0 {
		goto aL
	}
	bx = U
	aV = ao
aM:
	iN = m.G1
	if aV != 0 {
		goto aN
	}
	ei = 1
aO:
	if ei != 0 {
		goto aP
	}
	X = bx
aQ:
	iS = m.G1
	if iS == 0 {
		goto aR
	}
	by = aV
aS:
	iT = m.G1
	if by != 0 {
		goto aT
	}
	ek = 1
aU:
	if ek != 0 {
		goto aV
	}
aW:
	iW = m.G1
	if iW != 0 {
		goto aX
	}
	O = L + 12
aY:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	el = u
a0:
	i0 = m.G1
	if i0 == 0 {
		goto a1
	}
	aW = el
	G = I
a2:
	i3 = m.G1
	if i3|aW == 0 {
		cr = aW
		ap = d + 16
		goto o
	}
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 10) != 0 {
		goto a3
	}
	Y = X
a4:
	jC = m.G1
	if jC == 0 {
		goto a5
	}
	cq = aW
a6:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 11) != 0 {
		goto a7
	}
	ex = Y
a8:
	cr = cq
	ap = ex
o:
	jH = m.G1
	if jH == 0 {
		goto a9
	}
	cs = cr
	z = t
ba:
	jI = m.G1
	if jI|cs == 0 {
		goto bb
	}
	cz = cs
bc:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(e == 12) != 0 {
		goto bd
	}
	C = ap
be:
	kh = m.G1
	if kh == 0 {
		goto bf
	}
	cF = cz
bg:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(e == 13) != 0 {
		goto bh
	}
bi:
	kk = m.G1
	if kk == 0 {
		goto bj
	}
	D = cF
bk:
	kl = m.G1
	if z != 0 {
		goto bl
	}
	eS = 1
bm:
	if eS != 0 {
		goto bn
	}
	aY = O
bo:
	k4 = m.G1
	k5 = m.G1
	if k5 != 0 {
		goto bp
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[58]))
	fd = base.B2i32(k6 == 0)
bq:
	if fd != 0 {
		goto br
	}
	fe = 1
bs:
	if fe != 0 {
		goto bt
	}
	cZ = d
bu:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 16) != 0 {
		goto bv
	}
	fq = aY
bw:
	E = cZ
	A = fq
bx:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(e == 17) != 0 {
		goto by
	}
	fC = c
bz:
	mu = m.G1
	if mu == 0 {
		goto bA
	}
	a7 = fC
bB:
	mx = m.G1
	if mx|a7 == 0 {
		da = a7
		ab = E + 16
		goto p
	}
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(e == 18) != 0 {
		goto bC
	}
	aa = C
bD:
	m6 = m.G1
	if m6 == 0 {
		goto bE
	}
	c9 = a7
bF:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(e == 19) != 0 {
		goto bG
	}
	fO = aa
bH:
	da = c9
	ab = fO
p:
	nb = m.G1
	if nb == 0 {
		goto bI
	}
	bO = da
bJ:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(e == 20) != 0 {
		goto bK
	}
bL:
	nf = m.G1
	if nf == 0 {
		au = E
		av = bO
		aw = D
		ax = ab
		ay = A
		goto b
	}
	fP = E
	fQ = bO
	fR = D
	fS = ab
	fT = A
bM:
	ng = m.G1
	if ng == 0 {
		goto bN
	}
	fV = fP
bO:
	au = fV
	av = fQ
	aw = fR
	ax = fS
	ay = fT
b:
	ni = m.G1
	if ni == 0 {
		goto bP
	}
	ag = au
	az = av
	aA = aw
	aB = ax
	aC = ay
	aD = z
	aE = G
d:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 21) != 0 {
		goto bQ
	}
bR:
	nm = m.G1
	if nm == 0 {
		goto bS
	}
	bP = ag
	aF = az
	dc = aA
	dd = aB
	de = aC
	df = aD
	dg = aE
q:
	nn = m.G1
	if nn == 0 {
		goto bT
	}
	dn = dd
	f0 = df
bU:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(e == 22) != 0 {
		goto bV
	}
bW:
	nA = m.G1
	if nA == 0 {
		goto bX
	}
	m.StepsLeft = b
	return
N:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 56
	f9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(H)))
	gb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gg = *(*int32)(unsafe.Add(a, uint32(H)+28))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+32))
	gi = *(*int32)(unsafe.Add(a, uint32(H)+36))
	gj = *(*int32)(unsafe.Add(a, uint32(H)+40))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+44))
	nK = *(*int64)(unsafe.Add(a, uint32(H)+48))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	K = ga
	c = gl
	u = gb
	a9 = gc
	dp = gd
	bS = ge
	aI = gf
	dq = gg
	aJ = gh
	aK = gi
	aL = gj
	aM = gk
	N = nK
	goto O
a:
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = r
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 4
	nG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = s
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 56
	m.StepsLeft = b
	return
P:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	e = gt
	goto Q
R:
	dr = m.G0
	ds = dr - 16
	m.G0 = ds
	bT = dr
	L = ds
	goto S
T:
	du = 0
	m.StepsLeft = b - 1
	gw = Fn8565(m, K, c, du)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = K
		g = c
		h = u
		i = a9
		j = bT
		k = bS
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		s = N
		r = du
		goto a
	}
	ba = gw
	goto U
V:
	dv = K
	goto W
X:
	ah = bS
	goto Y
Z:
	m.StepsLeft = b - 1
	gA = Fn8566(m, K)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gB = m.G1
	if gB == dw {
		f = K
		g = c
		h = u
		i = a9
		j = ba
		k = ah
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		s = N
		r = dw
		goto a
	}
	bb = gA
	goto aa
ab:
	if bb != 0 {
		dx = ah
		goto ac
	}
	dS = bb
	T = ah
	t = ah
	v = aI
	w = aJ
	x = aK
	I = aL
	y = aM
	goto aA
ae:
	m.StepsLeft = b - 1
	gE = Fn8565(m, F, c, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		f = K
		g = c
		h = u
		i = F
		j = ai
		k = W
		l = bU
		n = aN
		o = bc
		p = bV
		q = aj
		s = N
		r = 2
		goto a
	}
	ac = gE
	goto af
ag:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bW = base.B2i32(gH&1 == 0)
	goto ah
ai:
	if bW == 0 {
		goto bY
	}
	dz = bc
bZ:
	bn = aN
	b1 = dz
	bo = aj
	aQ = F + 16
	goto n
b0:
	bY = dy
	ak = bX
	goto aj
bY:
	bX = F + 96
	dy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dy != 0 {
		goto b0
	}
	dz = bX
	goto bZ
ak:
	bZ = 0
	gK = m.G1
	if gK == 2 {
		goto b1
	}
	dB = bZ
	dC = bZ
b2:
	gR = m.G1
	if gR == 2 {
		goto b3
	}
	dD = bZ
b4:
	gY = m.G1
	if gY == 0 {
		goto b5
	}
	bd = dB
	be = dC
b6:
	g1 = m.G1
	if g1 == 0 {
		goto b7
	}
	bf = bd
b8:
	g3 = m.G1
	dG = 0
	if base.B2i32(g3 == dG)|base.B2i32(dD == dG) != 0 {
		goto b9
	}
	dH = bf
ca:
	b0 = dH
r:
	g6 = m.G1
	if g6 == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hg = m.G1
	if hg == 1 {
		f = K
		g = c
		h = u
		i = F
		j = ai
		k = W
		l = bY
		n = aN
		o = ak
		p = ac
		q = aj
		s = N
		r = 3
		goto a
	}
	S = dJ
	goto al
b1:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dA)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = gP
	dC = gQ
	goto b2
cc:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bf
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = be
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 8
	dJ = 0
	goto s
b3:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	dD = gX
	goto b4
b5:
	gZ = m.G0
	dE = gZ - 16
	m.G0 = dE
	g0 = *(*int32)(unsafe.Add(a, _consts[82]))
	bd = g0
	be = dE
	goto b6
b7:
	if bd == 0 {
		goto cd
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[83]))
	if g2 == 0 {
		b0 = bd
		goto r
	}
	dF = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dF
	bf = dF
	goto b8
cd:
	b0 = 18708096
	goto r
b9:
	m.StepsLeft = b - 1
	g4 = Fn8864(m, bf)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto cc
	}
	dH = g4
	goto ca
cb:
	m.G0 = be + 16
	dJ = b0
	goto s
am:
	if S == 0 {
		goto t
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(S+72))))
	if hi != 0 {
		goto t
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(S+73))))
	if hj == 0 {
		bn = S
		b1 = ak
		bo = aj
		aQ = F + 16
		goto n
	}
t:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	dK = 0
	al = dK
	bg = base.B2i32(hk&1 == dK)
	goto an
ao:
	if bg != 0 {
		am = al
		bk = S
		bl = ak
		bm = bg
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	hm = base.B2i32(bh == 0)
	if bh == 0 {
		am = al
		bk = S
		bl = bh
		bm = hm
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)))
	aO = hn
	bi = bh
	aP = L + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	hp = Fn7463(m, bi, aO, aP)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		f = K
		g = c
		h = u
		i = F
		j = ai
		k = W
		l = al
		n = aO
		o = bi
		p = ac
		q = aP
		s = N
		r = 4
		goto a
	}
	bj = hp
	goto ar
as:
	if bj == 0 {
		am = al
		bk = aO
		bl = bj
		bm = aP
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dL = hs
	goto at
au:
	dM = am
	goto av
aw:
	dN = am
	goto ax
ay:
	if W != 0 {
		goto ce
	}
	bp = F
cf:
	if ac != 0 {
		goto cg
	}
	b2 = W
ch:
	if ac != 0 {
		goto ci
	}
	b3 = ai
cj:
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if b4 != 0 {
		F = b4
		ai = b3
		W = b2
		bU = aQ
		aN = bn
		bc = bp
		bV = ac
		aj = bo
		goto ad
	}
	dO = b4
	dP = b3
	dQ = b2
	dR = bp
	goto az
ce:
	bp = W
	goto cf
cg:
	b2 = bp
	goto ch
ci:
	b3 = F
	goto cj
aB:
	U = dS
	goto aC
aD:
	dT = hv
	goto aE
aF:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 5) != 0 {
		goto ck
	}
cl:
	in = m.G1
	if in != 0 {
		goto cm
	}
	bv = base.B2i32(t == 0)
cn:
	io = m.G1
	if io == 0 {
		goto co
	}
	ci = bv
	do = N
cp:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(e == 6) != 0 {
		goto cq
	}
	eb = ci
cr:
	an = eb
	aH = do
c:
	iz = m.G1
	if iz != 0 {
		goto cs
	}
	ec = T
ct:
	V = ec
	f2 = aH
	goto aG
ck:
	bq = 0
	hy = m.G1
	if hy == 2 {
		goto cu
	}
	Q = t
	R = T
	dU = bq
	dV = bq
	dW = bq
cv:
	hI = m.G1
	if hI == 2 {
		goto cw
	}
	br = bq
cx:
	hP = m.G1
	if hP == 0 {
		goto cy
	}
	ad = dV
	b5 = dW
cz:
	hR = m.G1
	if hR == 0 {
		goto cA
	}
	bs = Q
	b8 = dU
	b9 = b5
cB:
	hZ = m.G1
	dY = 0
	if base.B2i32(hZ == dY)|base.B2i32(br == dY) != 0 {
		goto cC
	}
	bt = bs
cD:
	h2 = m.G1
	if h2 == 0 {
		goto cE
	}
	bu = R
cF:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(br == 1) != 0 {
		goto cG
	}
	ca = bu
cH:
	h7 = m.G1
	if h7 == 0 {
		goto cI
	}
cJ:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(br == 2) != 0 {
		goto cK
	}
cL:
	ia = m.G1
	if ia == 0 {
		goto cM
	}
f:
	ib = m.G1
	if ib == 0 {
		goto cN
	}
u:
	im = m.G1
	if im == 1 {
		f = K
		g = c
		h = u
		i = U
		j = T
		k = t
		l = v
		n = w
		o = x
		p = I
		q = y
		s = N
		r = 5
		goto a
	}
	goto cl
cu:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 20
	hC = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(aR)))
	hE = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	Q = hD
	R = hE
	dU = hH
	dV = hF
	dW = hG
	goto cv
g:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = cd
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cb
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = b8
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	goto u
cw:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	br = hO
	goto cx
cy:
	hQ = m.G0
	dX = hQ - 16
	m.G0 = dX
	ad = dX
	b5 = base.B2i32(Q == 0)
	goto cz
cA:
	if b5 != 0 {
		goto f
	}
	if Q == R {
		goto f
	}
	if Q&3 != 0 {
		b6 = Q
		goto v
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if hS&31 != 28 {
		b6 = Q
		goto v
	}
	hT = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	b6 = hT
v:
	if R&3 != 0 {
		b7 = R
		goto w
	}
	hU = *(*int32)(unsafe.Add(a, uint32(R)))
	if hU&31 != 28 {
		b7 = R
		goto w
	}
	hV = *(*int32)(unsafe.Add(a, uint32(R+4)))
	b7 = hV
w:
	if b6 == b7 {
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	hX = Fn4009(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hY = Fn8568(m, Q)
	a = m.M
	b = m.StepsLeft
	bs = hY
	b8 = hX
	b9 = hW
	goto cB
cC:
	m.StepsLeft = b - 1
	h0 = Fn8437(m, bs)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		cb = bs
		cc = R
		cd = 0
		goto g
	}
	bt = h0
	goto cD
cE:
	m.StepsLeft = b - 1
	h3 = Fn8568(m, R)
	a = m.M
	b = m.StepsLeft
	bu = h3
	goto cF
cG:
	m.StepsLeft = b - 1
	h5 = Fn8437(m, bu)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	h6 = m.G1
	if h6 == dZ {
		cb = bt
		cc = bu
		cd = dZ
		goto g
	}
	ca = h5
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn3992(m, b9, 16993977, ad)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		cb = bt
		cc = ca
		cd = 2
		goto g
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ad + 16
	goto u
cm:
	bv = K
	goto cn
co:
	if bv != 0 {
		an = bv
		aH = N
		goto c
	}
	ip = base.B2i32(T == t)
	if T == t {
		an = ip
		aH = N
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	iq = base.B2i32(d0&31 != 2)
	if d0&31 != 2 {
		an = iq
		aH = N
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(t+80)))
	if aG == 0 {
		goto cO
	}
	it = m.G0
	cg = it - 16
	m.G0 = cg
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if d7 != 0 {
		goto cP
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = d8
	iu = *(*int32)(unsafe.Add(a, uint32(d8+28)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu+12)))
	d9 = iv
cQ:
	f1 = *(*int64)(unsafe.Add(a, uint32(d9+8)))
	m.G0 = cg + 16
	ea = base.B2i32(base.B2i32(aG == f1) == 0)
	if base.B2i32(aG == f1) == 0 {
		an = ea
		aH = aG
		goto c
	}
	ch = ea
x:
	ci = ch
	do = aG
	goto cp
cO:
	d1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if d1 != 0 {
		ch = d1
		goto x
	}
	ir = m.G0
	ce = 16
	cf = ir - ce
	m.G0 = cf
	d2 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+12)))
	is = *(*int32)(unsafe.Add(a, uint32(d3+ce)))
	d5 = *(*int32)(unsafe.Add(a, uint32(is+32)))
	m.G0 = cf + ce
	d6 = base.B2i32(d5 == d4)
	if d5 == d4 {
		ch = d6
		goto x
	}
	an = d6
	aH = aG
	goto c
cP:
	d9 = d7
	goto cQ
cq:
	m.StepsLeft = b - 1
	ix = Fn8488(m, t, c, 10)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = ci
		g = c
		h = u
		i = U
		j = T
		k = t
		l = v
		n = w
		o = x
		p = I
		q = y
		s = do
		r = 6
		goto a
	}
	eb = ix
	goto cr
cs:
	ec = an
	goto ct
aH:
	if V == 0 {
		aT = V
		goto h
	}
	if V&3 != 0 {
		aT = V
		goto h
	}
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	if iB&31 != 28 {
		aT = V
		goto h
	}
	iC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	aT = iC
h:
	f3 = *(*int64)(unsafe.Add(a, uint32(aT+80)))
	d = aT
	aU = base.B2i32(f3 != 0)
	B = f3
	goto aI
aJ:
	if aU == 0 {
		goto cR
	}
	iJ = m.G0
	cl = iJ - 16
	m.G0 = cl
	ef = *(*int32)(unsafe.Add(a, _consts[58]))
	if ef != 0 {
		goto cS
	}
	eg = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = eg
	iK = *(*int32)(unsafe.Add(a, uint32(eg+28)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+12)))
	eh = iL
cT:
	nL = *(*int64)(unsafe.Add(a, uint32(eh+8)))
	m.G0 = cl + 16
	if base.B2i32(B == nL) == 0 {
		bP = d
		aF = c
		dc = u
		dd = U
		de = aU
		df = t
		dg = I
		goto q
	}
y:
	ao = base.B2i32(d == 0)
	goto aK
cR:
	iE = *(*int32)(unsafe.Add(a, _consts[58]))
	if iE != 0 {
		goto y
	}
	iF = m.G0
	cj = 16
	ck = iF - cj
	m.G0 = ck
	ed = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	iG = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	iH = *(*int32)(unsafe.Add(a, uint32(ee+cj)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH+32)))
	m.G0 = ck + cj
	if iI == iG {
		goto y
	}
	bP = d
	aF = c
	dc = u
	dd = U
	de = aU
	df = t
	dg = I
	goto q
cS:
	eh = ef
	goto cT
aL:
	if ao != 0 {
		ag = d
		az = c
		aA = u
		aB = U
		aC = ao
		aD = t
		aE = I
		goto d
	}
	if d&3 != 0 {
		ag = d
		az = c
		aA = u
		aB = U
		aC = ao
		aD = t
		aE = I
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&2048 != 0 {
		ag = d
		az = c
		aA = u
		aB = bw
		aC = ao
		aD = t
		aE = I
		goto d
	}
	bx = bw
	aV = base.B2i32(bw&16415 != 16389)
	goto aM
aN:
	ei = iN
	goto aO
aP:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 7) != 0 {
		goto cU
	}
cV:
	iQ = m.G1
	if iQ != 0 {
		goto cW
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	ej = iR
cX:
	X = ej
	goto aQ
cU:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		f = d
		g = c
		h = u
		i = bx
		j = aV
		k = t
		l = v
		n = w
		o = x
		p = I
		q = y
		s = B
		r = 7
		goto a
	}
	goto cV
cW:
	ej = bx
	goto cX
aR:
	if X&2048 != 0 {
		ag = d
		az = c
		aA = u
		aB = X
		aC = aV
		aD = t
		aE = I
		goto d
	}
	by = base.B2i32(X&16415 != 16389)
	goto aS
aT:
	ek = iT
	goto aU
aV:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 8) != 0 {
		goto cY
	}
cZ:
	goto aW
cY:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = d
		g = c
		h = u
		i = X
		j = by
		k = t
		l = v
		n = w
		o = x
		p = I
		q = y
		s = B
		r = 8
		goto a
	}
	goto cZ
aX:
	O = by
	goto aY
aZ:
	m.StepsLeft = b - 1
	iY = Fn8501(m, d, c, u, O)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		f = d
		g = c
		h = u
		i = X
		j = O
		k = t
		l = v
		n = w
		o = x
		p = I
		q = y
		s = B
		r = 9
		goto a
	}
	el = iY
	goto a0
a1:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aW = base.B2i32(i2&64 == 0)
	G = i1
	goto a2
a3:
	cm = 0
	i5 = m.G1
	if i5 == 2 {
		goto c0
	}
	en = cm
	eo = cm
c1:
	jc = m.G1
	if jc == 2 {
		goto c2
	}
	ep = cm
c3:
	jj = m.G1
	if jj == 0 {
		goto c4
	}
	bz = en
	bA = eo
c5:
	jm = m.G1
	if jm == 0 {
		goto c6
	}
	bB = bz
c7:
	jo = m.G1
	es = 0
	if base.B2i32(jo == es)|base.B2i32(ep == es) != 0 {
		goto c8
	}
	et = bB
c9:
	cn = et
z:
	jr = m.G1
	if jr == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jB = m.G1
	if jB == 1 {
		f = d
		g = c
		h = aW
		i = X
		j = O
		k = t
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 10
		goto a
	}
	Y = ev
	goto a4
c0:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 8
	i9 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(em)))
	jb = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = ja
	eo = jb
	goto c1
db:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = 0
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bB
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = bA
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 8
	ev = 0
	goto A
c2:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	ep = ji
	goto c3
c4:
	jk = m.G0
	eq = jk - 16
	m.G0 = eq
	jl = *(*int32)(unsafe.Add(a, _consts[82]))
	bz = jl
	bA = eq
	goto c5
c6:
	if bz == 0 {
		goto dc
	}
	jn = *(*int32)(unsafe.Add(a, _consts[83]))
	if jn == 0 {
		cn = bz
		goto z
	}
	er = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = er
	bB = er
	goto c7
dc:
	cn = 18708096
	goto z
c8:
	m.StepsLeft = b - 1
	jp = Fn8864(m, bB)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto db
	}
	et = jp
	goto c9
da:
	m.G0 = bA + 16
	ev = cn
	goto A
a5:
	jD = base.B2i32(Y == 0)
	if Y == 0 {
		cp = jD
		goto i
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(Y+72))))
	if ew != 0 {
		cp = ew
		goto i
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(Y+73))))
	if co != 0 {
		cp = co
		goto i
	}
	cr = co
	ap = d + 16
	goto o
i:
	cq = cp
	goto a6
a7:
	m.StepsLeft = b - 1
	jF = Fn3391(m, d, Y)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		f = d
		g = c
		h = cq
		i = Y
		j = O
		k = t
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 11
		goto a
	}
	ex = jF
	goto a8
a9:
	ey = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	cs = base.B2i32(ey == 0)
	z = ey
	goto ba
bb:
	ct = 0
	ez = z + 20
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if jJ&1 == ct {
		goto dd
	}
	cu = ez
de:
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv <= 0 {
		aX = ct
		goto B
	}
	if 174 < uint32(c) {
		goto df
	}
	bC = c
dg:
	eA = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	eB = 2
	eC = eA + cv<<(uint(eB)%32)
	eD = 1
	eE = cv - eD
	cw = bC & eE
	eF = *(*int32)(unsafe.Add(a, uint32(eC+cw<<(uint(eB)%32))))
	if bC != int32(uint32(eF)>>(uint(eD)%32)) {
		goto dh
	}
	eK = cw
di:
	jL = *(*int32)(unsafe.Add(a, uint32(eA+eK<<2)))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = jL
	aX = 1
B:
	if aX != 0 {
		fP = d
		fQ = c
		fR = aX
		fS = ap
		fT = O
		goto bM
	}
	cz = aX
	goto bc
dd:
	jK = *(*int32)(unsafe.Add(a, uint32(ez)))
	cu = jK
	goto de
df:
	bC = int32(uint32(c) >> 4)
	goto dg
dh:
	eG = cw
	eH = eF
	cx = 1
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eH&1 == 0 {
		aX = ct
		goto B
	}
	eI = 1
	cy = (eG + cx) & eE
	eJ = *(*int32)(unsafe.Add(a, uint32(eC+cy<<2)))
	if bC != int32(uint32(eJ)>>(uint(eI)%32)) {
		eG = cy
		eH = eJ
		cx = cx + eI
		goto dj
	}
	eK = cy
	goto di
bd:
	eL = 0
	jN = m.G1
	if jN == 2 {
		goto dk
	}
	cB = 9
	cC = eL
	cD = 24
dl:
	jV = m.G1
	if jV == 2 {
		goto dm
	}
	eM = eL
dn:
	j2 = m.G1
	if j2 == 0 {
		goto do
	}
	bD = cB
dp:
	j3 = m.G1
	eN = 0
	if base.B2i32(j3 == eN)|base.B2i32(eM == eN) != 0 {
		goto dq
	}
	eO = bD
dr:
	j6 = m.G1
	if j6 == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kg = m.G1
	if kg == 1 {
		f = d
		g = c
		h = cz
		i = ap
		j = O
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 12
		goto a
	}
	C = eP
	goto be
dk:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 12
	jR = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(cA)))
	jT = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cB = jS
	cC = jT
	cD = jU
	goto dl
dt:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = 0
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bD
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cD
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	eP = 0
	goto C
dm:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 4
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	eM = j1
	goto dn
do:
	bD = cB<<12 | 256 | 26
	goto dp
dq:
	m.StepsLeft = b - 1
	j4 = Fn4462(m, cC, bD, cD)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		goto dt
	}
	eO = j4
	goto dr
ds:
	eP = eO
	goto C
bf:
	eQ = C + 20
	*(*int32)(unsafe.Add(a, uint32(eQ))) = d
	cF = eQ
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4466(m, C, d)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		f = d
		g = c
		h = cF
		i = C
		j = O
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 13
		goto a
	}
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(C+16))) = 0
	eR = C + 8
	nM = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(eR))) = nM
	D = eR
	goto bk
bl:
	eS = kl
	goto bm
bn:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 14) != 0 {
		goto du
	}
	cS = O
dv:
	k3 = m.G1
	if k3 == 0 {
		E = d
		A = cS
		goto bx
	}
	aY = cS
	goto bo
du:
	eT = 2
	bE = 0
	kn = m.G1
	if kn == eT {
		goto dw
	}
	Z = eT
	cG = bE
	cH = bE
	cI = bE
dx:
	kw = m.G1
	if kw == 2 {
		goto dy
	}
	bG = bE
dz:
	kD = m.G1
	eU = 0
	if base.B2i32(kD == eU)|base.B2i32(bG == eU) != 0 {
		goto dA
	}
	ae = cI
dB:
	kG = m.G1
	if kG == 0 {
		goto dC
	}
	cJ = cG
	af = cH
dD:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(bG == 1) != 0 {
		goto dE
	}
	e0 = cJ
dF:
	kM = m.G1
	if kM == 0 {
		goto dG
	}
	cK = e0
dH:
	kN = m.G1
	if kN == 0 {
		goto dI
	}
	bH = Z
	e9 = cK
	cM = af
dJ:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(bG == 2) != 0 {
		goto dK
	}
	fb = bH
dL:
	kR = m.G1
	if kR == 0 {
		goto dM
	}
D:
	kS = m.G1
	if kS == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	k2 = m.G1
	if k2 == 1 {
		f = d
		g = c
		h = D
		i = C
		j = O
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 14
		goto a
	}
	cS = fc
	goto dv
dw:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 16
	kr = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bF)))
	kt = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	Z = ks
	cG = kv
	cH = kt
	cI = ku
	goto dx
j:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = cR
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = cQ
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 16
	fc = 0
	goto E
dy:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	bG = kC
	goto dz
dA:
	eV = 0
	m.StepsLeft = b - 1
	kE = Fn4472(m, eV, 16, 18083072)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		cN = Z
		cO = cG
		cP = cH
		cQ = cI
		cR = eV
		goto j
	}
	ae = kE
	goto dB
dC:
	eW = ae + 20
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	eX = kH & 1
	if eX != 0 {
		goto dO
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = kI
dP:
	cJ = eX
	af = eY
	goto dD
dO:
	eY = eW
	goto dP
dE:
	m.StepsLeft = b - 1
	kK = Fn6630(m, ae)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	kL = m.G1
	if kL == eZ {
		cN = Z
		cO = cJ
		cP = af
		cQ = ae
		cR = eZ
		goto j
	}
	e0 = kK
	goto dF
dG:
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = f4
	*(*int64)(unsafe.Add(a, uint32(af))) = f4
	cK = base.B2i32(Z <= 0)
	goto dH
dI:
	if cK != 0 {
		goto D
	}
	cL = 2
	e1 = 3
	e2 = int32(uint32(Z) >> (uint(e1) % 32))
	e3 = e2 | int32(uint32(int32(uint32(Z)>>(uint(cL)%32))|Z|e2)>>(uint(cL)%32))
	e4 = 4
	e5 = e3 | int32(uint32(e3)>>(uint(e4)%32))
	e6 = e5 | int32(uint32(e5)>>8)
	e7 = int32(uint32(e6) >> 16)
	e8 = (e6|e7)<<(uint(cL)%32) + e4
	*(*int32)(unsafe.Add(a, uint32(af))) = e8
	bH = e8 << (uint(e1) % 32)
	e9 = e7
	cM = af + 12
	goto dJ
dK:
	fa = 1
	m.StepsLeft = b - 1
	kP = Fn4474(m, fa, bH)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == fa {
		cN = bH
		cO = e9
		cP = cM
		cQ = ae
		cR = 2
		goto j
	}
	fb = kP
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(cM))) = fb
	goto D
dN:
	fc = ae
	goto E
bp:
	fd = D
	goto bq
br:
	fe = k4
	goto bs
bt:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 15) != 0 {
		goto dQ
	}
	cY = d
dR:
	lK = m.G1
	if lK == 0 {
		au = cY
		av = c
		aw = D
		ax = C
		ay = aY
		goto b
	}
	cZ = cY
	goto bu
dQ:
	cT = 0
	k8 = m.G1
	if k8 == 2 {
		goto dS
	}
	aq = z
	a0 = c
	ar = C
	ff = cT
	fg = cT
dT:
	li = m.G1
	if li == 2 {
		goto dU
	}
	cU = cT
dV:
	lp = m.G1
	if lp == 0 {
		goto dW
	}
	bJ = a0
	cW = ff
	a1 = fg
dX:
	lt = m.G1
	fl = 0
	if base.B2i32(lt == fl)|base.B2i32(cU == fl) != 0 {
		goto dY
	}
dZ:
	lv = m.G1
	if lv == 0 {
		goto d0
	}
	cX = bJ
d1:
	lw = m.G1
	if lw == 0 {
		goto d2
	}
d3:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(cU == 1) != 0 {
		goto d4
	}
k:
	lz = m.G1
	if lz == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lJ = m.G1
	if lJ == 1 {
		f = d
		g = c
		h = D
		i = C
		j = aY
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 15
		goto a
	}
	cY = fp
	goto dR
dS:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 20
	lc = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aZ)))
	le = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	aq = ld
	a0 = le
	ar = lf
	ff = lh
	fg = lg
	goto dT
G:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = fo
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aq
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = cW
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 20
	fp = 0
	goto F
dU:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	cU = lo
	goto dV
dW:
	lq = m.G0
	fh = 16
	cV = lq - fh
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = aq
	fi = aq + 20
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(aq+fh))))
	if lr&1 == 0 {
		goto d6
	}
	fj = fi
d7:
	if 174 < uint32(a0) {
		goto d8
	}
	fk = a0
d9:
	bJ = fk
	cW = fj
	a1 = cV
	goto dX
d6:
	ls = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = ls
	goto d7
d8:
	fk = int32(uint32(a0) >> 4)
	goto d9
dY:
	m.StepsLeft = b - 1
	Fn7975(m, cW, bJ, ar)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		fn = bJ
		fo = 0
		goto G
	}
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a1 + 12
	cX = base.B2i32(ar == 0)
	goto d1
d2:
	if cX != 0 {
		goto k
	}
	if ar&3 != 0 {
		goto k
	}
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn4466(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	fm = 1
	ly = m.G1
	if ly == fm {
		fn = cX
		fo = fm
		goto G
	}
	goto k
d5:
	m.G0 = a1 + 16
	fp = 1
	goto F
bv:
	m.StepsLeft = b - 1
	lM = Fn7997(m, z)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		f = cZ
		g = c
		h = D
		i = C
		j = aY
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 16
		goto a
	}
	fq = lM
	goto bw
by:
	c0 = 0
	lP = m.G1
	if lP == 2 {
		goto ea
	}
	as = A
	a4 = c
	at = C
	fr = c0
	fs = c0
eb:
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	c1 = c0
ed:
	l9 = m.G1
	if l9 == 0 {
		goto ee
	}
	bK = a4
	c3 = fr
	a5 = fs
ef:
	md = m.G1
	fx = 0
	if base.B2i32(md == fx)|base.B2i32(c1 == fx) != 0 {
		goto eg
	}
eh:
	mf = m.G1
	if mf == 0 {
		goto ei
	}
	c4 = bK
ej:
	mg = m.G1
	if mg == 0 {
		goto ek
	}
el:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(c1 == 1) != 0 {
		goto em
	}
l:
	mj = m.G1
	if mj == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	mt = m.G1
	if mt == 1 {
		f = E
		g = c
		h = D
		i = C
		j = A
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 17
		goto a
	}
	fC = fB
	goto bz
ea:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 20
	lT = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(a3)))
	lV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	as = lU
	a4 = lV
	at = lW
	fr = lY
	fs = lX
	goto eb
I:
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = fA
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 4
	mp = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = as
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = c3
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 20
	fB = 0
	goto H
ec:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	c1 = l8
	goto ed
ee:
	ma = m.G0
	ft = 16
	c2 = ma - ft
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = as
	fu = as + 20
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(as+ft))))
	if mb&1 == 0 {
		goto eo
	}
	fv = fu
ep:
	if 174 < uint32(a4) {
		goto eq
	}
	fw = a4
er:
	bK = fw
	c3 = fv
	a5 = c2
	goto ef
eo:
	mc = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = mc
	goto ep
eq:
	fw = int32(uint32(a4) >> 4)
	goto er
eg:
	m.StepsLeft = b - 1
	Fn7975(m, c3, bK, at)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		fz = bK
		fA = 0
		goto I
	}
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a5 + 12
	c4 = base.B2i32(at == 0)
	goto ej
ek:
	if c4 != 0 {
		goto l
	}
	if at&3 != 0 {
		goto l
	}
	goto el
em:
	m.StepsLeft = b - 1
	Fn4466(m, as, at)
	a = m.M
	b = m.StepsLeft
	fy = 1
	mi = m.G1
	if mi == fy {
		fz = c4
		fA = fy
		goto I
	}
	goto l
en:
	m.G0 = a5 + 16
	fB = 1
	goto H
bA:
	mv = base.B2i32(A == z)
	if A == z {
		au = E
		av = mv
		aw = D
		ax = C
		ay = A
		goto b
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	a7 = base.B2i32(mw&64 == 0)
	goto bB
bC:
	c5 = 0
	mz = m.G1
	if mz == 2 {
		goto es
	}
	fE = c5
	fF = c5
et:
	mG = m.G1
	if mG == 2 {
		goto eu
	}
	fG = c5
ev:
	mN = m.G1
	if mN == 0 {
		goto ew
	}
	bL = fE
	bM = fF
ex:
	mQ = m.G1
	if mQ == 0 {
		goto ey
	}
	bN = bL
ez:
	mS = m.G1
	fJ = 0
	if base.B2i32(mS == fJ)|base.B2i32(fG == fJ) != 0 {
		goto eA
	}
	fK = bN
eB:
	c6 = fK
J:
	mV = m.G1
	if mV == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m5 = m.G1
	if m5 == 1 {
		f = E
		g = a7
		h = D
		i = C
		j = A
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 18
		goto a
	}
	aa = fM
	goto bD
es:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 8
	mD = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(fD)))
	mF = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fE = mE
	fF = mF
	goto et
eD:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = 0
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bN
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = bM
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 8
	fM = 0
	goto K
eu:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	fG = mM
	goto ev
ew:
	mO = m.G0
	fH = mO - 16
	m.G0 = fH
	mP = *(*int32)(unsafe.Add(a, _consts[82]))
	bL = mP
	bM = fH
	goto ex
ey:
	if bL == 0 {
		goto eE
	}
	mR = *(*int32)(unsafe.Add(a, _consts[83]))
	if mR == 0 {
		c6 = bL
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fI
	bN = fI
	goto ez
eE:
	c6 = 18708096
	goto J
eA:
	m.StepsLeft = b - 1
	mT = Fn8864(m, bN)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto eD
	}
	fK = mT
	goto eB
eC:
	m.G0 = bM + 16
	fM = c6
	goto K
bE:
	m7 = base.B2i32(aa == 0)
	if aa == 0 {
		c8 = m7
		goto m
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(aa+72))))
	if fN != 0 {
		c8 = fN
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+73))))
	if c7 != 0 {
		c8 = c7
		goto m
	}
	da = c7
	ab = E + 16
	goto p
m:
	c9 = c8
	goto bF
bG:
	m.StepsLeft = b - 1
	m9 = Fn3391(m, E, aa)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		f = E
		g = c9
		h = D
		i = aa
		j = A
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 19
		goto a
	}
	fO = m9
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(ab+32))) = A
	nc = base.B2i32(A == 0)
	if A == 0 {
		au = E
		av = nc
		aw = D
		ax = ab
		ay = A
		goto b
	}
	db = A & 3
	if db != 0 {
		au = E
		av = db
		aw = D
		ax = ab
		ay = A
		goto b
	}
	bO = db
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4466(m, E, A)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		f = E
		g = bO
		h = D
		i = ab
		j = A
		k = z
		l = v
		n = w
		o = x
		p = G
		q = y
		s = B
		r = 20
		goto a
	}
	goto bL
bN:
	nh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fU = nh + 8
	nN = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(fU))) = nN
	fV = fU
	goto bO
bP:
	if G&1 != 0 {
		goto eF
	}
eG:
	m.G0 = L + 16
	m.StepsLeft = b
	return
eF:
	nj = 18690656
	nO = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, _consts[84])) = nO + 1
	goto eG
bQ:
	m.StepsLeft = b - 1
	Fn4102(m, ag)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = ag
		g = az
		h = aA
		i = aB
		j = aC
		k = aD
		l = v
		n = w
		o = x
		p = aE
		q = y
		s = B
		r = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	no = *(*int32)(unsafe.Add(a, _consts[85]))
	bQ = 0
	np = m.G0
	dh = np - 16
	if 174 < uint32(aF) {
		goto eH
	}
	a8 = aF
eI:
	if a8 == 0 {
		dl = bQ
		goto L
	}
	nq = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(nq) <= uint32(a8) {
		dl = bQ
		goto L
	}
	di = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = di
	fW = di + 20
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(di+16))))
	if nr&1 == 0 {
		goto eJ
	}
	dj = fW
eK:
	fX = int32(uint32(a8) >> 9)
	nt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(nt) <= uint32(fX) {
		bR = bQ
		goto M
	}
	nu = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(nu+fX<<2)))
	if dk == 0 {
		bR = bQ
		goto M
	}
	fY = dk + 20
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(dk+16))))
	if nv&1 != 0 {
		goto eL
	}
	nw = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = nw
eM:
	bR = fZ + a8&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = dh + 12
	if bR == 0 {
		goto eN
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	dl = nx
L:
	dm = dl
eO:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	dn = no
	f0 = dm
	goto bU
eH:
	a8 = int32(uint32(aF) >> 4)
	goto eI
eJ:
	ns = *(*int32)(unsafe.Add(a, uint32(fW)))
	dj = ns
	goto eK
eL:
	fZ = fY
	goto eM
eN:
	dm = 0
	goto eO
bV:
	m.StepsLeft = b - 1
	Fn3992(m, dn, 16820898, L)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		f = bP
		g = aF
		h = dc
		i = dn
		j = de
		k = f0
		l = v
		n = w
		o = x
		p = dg
		q = y
		s = B
		r = 22
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, di, dj, dk, dl, dm, j, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, h, g, d, c, W, by, bz, bA, bB, w, F, X, dz int32
	var dA, dB, dC, dD, dE, dF, G, dG, bC, bD, bE, dH, aT, f, x, Y int32
	var dI, ax, dJ, dK, bF, aU, ay, bG, dL, p, aV, e, t, dM, dN, dO int32
	var H, az, bH, y, bI, aW, aX, aY, aA, aB, aC, dP, bJ, dQ, dR, aZ int32
	var dS, n, a0, bK, bL, dT, dU, i, o, Z, dV, u, a1, dW, bM, bN int32
	var aD, dX, bO, a2, a3, a4, a5, dY, dZ, bP, d0, bQ, a6, aE, d1, A int32
	var B, C, D, d2, bR, I, z, d3, J, aa, ab, K, bS, ac, ad, ae int32
	var af, ag, ah, d4, bT, d5, d6, d7, d8, d9, ea, eb, bU, ec, ed, ee int32
	var ef, eg, eh, ei, bV, ej, ek, a7, el, bW, bX, em, en, eo, ep, eq int32
	var er, es, et, bY, eu, ev, ew, ex, ey, ez, eA, L, E, N, O, P int32
	var Q, R, eB, eC, eD, bZ, b0, aF, a8, b1, a9, aG, ai, eE, b2, aH int32
	var ba, b3, b4, bb, eF, aI, eG, eH, b5, b6, bc, eI, eJ, bd, aJ, be int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aK, ci, cj, ck, cl int32
	var cm, bf, eK, cn, bg, co, cp, cq, bh, cr, cs, ct, cu, cv, bi, cw int32
	var cx, S, cy, bj, cz, bk, aL, cA, bl, bm, bn, cB, cC, cD, cE, cF int32
	var cG, cH, aj, cI, T, q, eL, cJ, eM, cK, eN, r, U, aM, cL, aN int32
	var aO, cM, cN, cO, cP, cQ, bo, aP, aQ, cR, ak, cS, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, s, eZ, e0, bp, e1, k, cT, bq, br int32
	var bs, aR, cU, cV, cW, cX, cY, bt, al, e2, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, e3, c8, e4, e5, e6, e7, e8, e9, fa, c9, fb, fc, fd int32
	var fe, ff, fg, fh, da, fi, fj, V, bu, fk, db, fl, fm, fn, fo, fp int32
	var fq, fr, fs, dc, ft, fu, fv, fw, fx, fy, fz, am, an, ao, ap, aq int32
	var ar, as, at, au, fA, fB, fC, fD, fE, fF, l, fG, fH, fI int32
	var fJ, av, fK, fL, fM, fN, fO, bv, dd, fP, de, bw, df, fQ, fR, fS int64
	var fT, aS, dg, bx, fU, fV, fW, dh, aw, fX, fY, fZ, f0, f1, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	_, _ = em, fl
	v = 0
	di = m.G1
	if di == 2 {
		goto n
	}
	h = l0
	g = l1
	d = l2
	c = l3
	W = l4
	by = v
	bz = v
	bA = v
	bB = v
	w = v
	F = v
	X = v
o:
	dz = m.G1
	if dz == 2 {
		goto p
	}
	G = v
q:
	dG = m.G1
	if dG == 0 {
		goto r
	}
	aT = by
	f = bz
	x = bA
	Y = bB
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ax = aT
u:
	dJ = m.G1
	if dJ == 0 {
		goto v
	}
	p = ax
	aV = Y
	e = F
	t = X
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	aA = x
	aB = aV
	aC = w
y:
	dP = m.G1
	bJ = 0
	if base.B2i32(dP == bJ)|base.B2i32(G == bJ) != 0 {
		goto z
	}
	aZ = p
A:
	dS = m.G1
	if dS == 0 {
		A = aZ
		B = aA
		C = aB
		D = aC
		goto b
	}
	n = aZ
	a0 = aA
	bK = aB
	bL = aC
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	i = a0
	o = bK
	Z = bL
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	a4 = n
	a5 = Z
F:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(G == 1) != 0 {
		goto G
	}
	bQ = a4
H:
	a6 = a5
	aE = bQ
I:
	d1 = m.G1
	if d1 == 0 {
		goto J
	}
K:
	A = aE
	B = i
	C = o
	D = a6
b:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	ac = A
	ad = B
	ae = C
	af = D
	ag = e
	ah = t
g:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(G == 2) != 0 {
		goto M
	}
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	L = ac
	E = f
	N = ad
	O = ae
	P = af
	Q = ag
	R = ah
f:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(G == 3) != 0 {
		goto P
	}
	bZ = N
Q:
	b0 = L
	aF = E
	a8 = O
	b1 = P
	a9 = Q
	aG = R
	ai = bZ
R:
	eE = m.G1
	if eE == 0 {
		goto S
	}
	cb = h
	cc = b0
	cd = aF
	ce = a8
	cf = b1
	cg = a9
T:
	ch = cb
	aK = cc
	ci = cd
	cj = ai
	ck = ce
	cl = cf
	cm = cg
	bf = aG
U:
	eK = m.G1
	if eK == 0 {
		goto V
	}
	c0 = ch
	c1 = aK
	c2 = ci
	c3 = cj
	c4 = ck
	c5 = cl
	c6 = cm
	c7 = bf
W:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(G == 4) != 0 {
		goto X
	}
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 48
	dm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+28))
	du = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = dn
	g = dy
	d = do
	c = dp
	W = dq
	by = dr
	bz = ds
	bA = dt
	bB = du
	w = dv
	F = dw
	X = dx
	goto o
c:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = au
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = at
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 48
	m.StepsLeft = b
	return 0
p:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	G = dF
	goto q
r:
	bC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bD = int32(uint32(bC) >> 2)
	bE = bD * 3
	dH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aT = base.B2i32(uint32(bE) <= uint32(dH))
	f = bC
	x = bD
	Y = bE
	goto s
t:
	if aT != 0 {
		ax = base.B2i32(1073741824 <= uint32(f))
		goto u
	}
	ch = h
	aK = f - 1
	ci = f
	cj = x
	ck = Y
	cl = w
	cm = F
	bf = X
	goto U
v:
	if ax != 0 {
		ac = ax
		ad = x
		ae = Y
		af = w
		ag = F
		ah = X
		goto g
	}
	dK = base.B2i32(268435456 <= uint32(f))
	if 268435456 <= uint32(f) {
		ac = dK
		ad = x
		ae = Y
		af = w
		ag = F
		ah = X
		goto g
	}
	bF = 1
	aU = f << (uint(bF) % 32)
	ay = aU - int32(uint32(f)>>(uint(bF)%32))
	bG = base.B2i32(536870912 <= uint32(ay))
	if 536870912 <= uint32(ay) {
		ac = ay
		ad = x
		ae = bG
		af = w
		ag = F
		ah = aU
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	p = dL
	aV = bG
	e = ay << 3
	t = aU
	goto w
x:
	if f != 0 {
		n = p
		a0 = x
		bK = aV
		bL = w
		goto B
	}
	dN = base.B2i32(p == 0)
	if p == 0 {
		aW = x
		aX = dN
		aY = w
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	az = dO - H
	bH = p + H
	y = (-12 - bH) & 3
	if uint32(az) < uint32(y) {
		aW = y
		aX = H
		aY = az
		goto h
	}
	bI = base.B2i32(uint32(az-y) < uint32(e))
	if uint32(az-y) < uint32(e) {
		aW = y
		aX = H
		aY = bI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = y + H
	A = bH + 12 + y
	B = y
	C = H
	D = bI
	goto b
h:
	aA = aW
	aB = aX
	aC = aY
	goto y
z:
	m.StepsLeft = b - 1
	dQ = Fn9181(m, h, e, 4)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		am = h
		an = p
		ao = f
		ap = aA
		aq = aB
		ar = aC
		as = e
		at = t
		au = 0
		goto c
	}
	aZ = dQ
	goto A
C:
	dU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	i = (f - a0) << 3
	o = dU
	Z = base.B2i32(n == 0)
	goto D
E:
	if Z == 0 {
		goto aa
	}
	bN = base.B2i32(uint32(i) < uint32(e))
	if uint32(i) < uint32(e) {
		a2 = bN
		a3 = Z
		goto i
	}
	L = bN
	E = f << 4
	N = i
	O = o
	P = Z
	Q = e
	R = t
	goto f
i:
	a4 = a2
	a5 = a3
	goto F
ab:
	aD = (0 - a1) & 3
	dX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bO = dX - u
	if uint32(bO) < uint32(aD) {
		a2 = n
		a3 = u
		goto i
	}
	if uint32(bO-aD) < uint32(e) {
		a2 = n
		a3 = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aD + (u + e)
	a6 = u
	aE = aD + a1
	goto I
aa:
	u = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a1 = u + n + 12
	if a1 != i+o {
		goto ac
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bM = u - i
	if !(uint32(dW-bM) < uint32(e)) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = e + bM
		A = o
		B = i
		C = o
		D = u
		goto b
	}
ac:
	if uint32(i) < uint32(e) {
		goto ab
	}
	A = o
	B = i
	C = o
	D = u
	goto b
G:
	m.StepsLeft = b - 1
	dZ = Fn9181(m, h, e, 4)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d0 = m.G1
	if d0 == bP {
		am = h
		an = a4
		ao = f
		ap = i
		aq = o
		ar = a5
		as = e
		at = t
		au = bP
		goto c
	}
	bQ = dZ
	goto H
J:
	if i == 0 {
		A = aE
		B = i
		C = o
		D = a6
		goto b
	}
	base.MemoryCopy(m, aE, o, i)
	goto K
L:
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(g+bR))) = A
	I = f << (uint(bR) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		L = z
		E = I
		N = B
		O = C
		P = D
		Q = e
		R = t
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	J = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aa = d3 - J
	ab = z + J
	K = (-12 - ab) & 3
	if uint32(aa) < uint32(K) {
		L = z
		E = I
		N = K
		O = aa
		P = ab
		Q = J
		R = t
		goto f
	}
	if uint32(aa-K) < uint32(I) {
		L = z
		E = I
		N = K
		O = aa
		P = ab
		Q = J
		R = t
		goto f
	}
	bS = I + J + K
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bS
	b0 = bS
	aF = I
	a8 = aa
	b1 = ab
	a9 = J
	aG = t
	ai = K + (ab + 12)
	goto R
M:
	bT = 0
	d5 = m.G1
	if d5 == 2 {
		goto ad
	}
	bU = bT
ae:
	ec = m.G1
	if ec == 2 {
		goto af
	}
	bV = bT
ag:
	ej = m.G1
	if ej == 0 {
		goto ah
	}
	a7 = bU
ai:
	el = m.G1
	bW = 0
	if base.B2i32(el == bW)|base.B2i32(bV == bW) != 0 {
		goto aj
	}
ak:
	eo = m.G1
	if eo == 0 {
		goto al
	}
am:
	ez = m.G1
	if ez == 1 {
		am = h
		an = ac
		ao = f
		ap = ad
		aq = ae
		ar = af
		as = ag
		at = ah
		au = 2
		goto c
	}
	goto N
ad:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bU = eb
	goto ae
an:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bY = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bY
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = a7
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bY
	goto am
af:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bV = ei
	goto ag
ah:
	ek = *(*int32)(unsafe.Add(a, _consts[86]))
	a7 = ek
	goto ai
aj:
	bX = 1
	m.StepsLeft = b - 1
	em = Fn9813(m, 17002014, 33, bX, a7)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bX {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	eC = Fn9181(m, h, E, 4)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		am = h
		an = L
		ao = E
		ap = N
		aq = O
		ar = P
		as = Q
		at = R
		au = 3
		goto c
	}
	bZ = eC
	goto Q
S:
	if aF != 0 {
		goto ao
	}
ap:
	b2 = aG - 1
	aH = g + 12
	ba = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ba != 0 {
		goto aq
	}
	b7 = h
	b8 = ba
	b9 = a8
	ca = a9
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	cb = b7
	cc = b2
	cd = b8
	ce = b9
	cf = aH
	cg = ca
	goto T
ao:
	base.MemoryFill(m, ai, int32(0), aF)
	goto ap
aq:
	b3 = h
	b4 = ba
	bb = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = eF + bb<<3
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eG&1073741823 != 0 {
		goto at
	}
	bd = b3
	aJ = b4
au:
	be = bb + 1
	if uint32(be) < uint32(aJ) {
		b3 = bd
		b4 = aJ
		bb = be
		goto as
	}
	b7 = bd
	b8 = aJ
	b9 = aI
	ca = be
	goto ar
at:
	eH = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	b5 = eH
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = b2 & b5
	bc = ai + b6<<3
	eI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eI&1073741823 != 0 {
		b5 = b6 + 1
		goto av
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = fJ
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bd = bc
	aJ = eJ
	goto au
V:
	av = base.I64_extend_i32_u(c)
	if uint32(c) <= 8 {
		goto aw
	}
	if 17 <= uint32(c) {
		goto ax
	}
	fV = *(*int64)(unsafe.Add(a, uint32(d+c-8)))
	fW = *(*int64)(unsafe.Add(a, uint32(d)))
	dh = 5871781006564002453
	aw = (fV ^ (fW^av)*dh) * dh
j:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = base.I32_wrap_i64(int64(uint64(aw)>>32) ^ aw)
	cA = aK & aL
	bl = bk + cA<<3
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm & 1073741823
	if bn != 0 {
		goto ay
	}
	aR = bl
	cU = bn
	cV = bm
	cW = bk
	cX = bf
az:
	cY = g + 8
	bt = *(*int32)(unsafe.Add(a, uint32(cY)))
	al = bt + 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = al
	if uint32(al) < 1073741824 {
		goto aA
	}
	c0 = al
	c1 = bt
	c2 = aR
	c3 = cU
	c4 = aL
	c5 = cV
	c6 = cW
	c7 = cX
	goto W
aw:
	if 4 <= uint32(c) {
		goto aB
	}
	if c == 0 {
		bv = 0
		goto k
	}
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	cn = 1
	fN = int64(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(c)>>(uint(cn)%32))))))
	fO = int64(*(*uint8)(unsafe.Add(a, uint32(d+c-cn))))
	bv = fM | fN<<8 | fO<<16 ^ av
k:
	aw = bv * 5871781006564002453
	goto j
aB:
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(d+c-4))))
	bv = fK | fL<<32 ^ av
	goto k
ax:
	bg = c - 8
	co = 24
	if bg&co == co {
		goto aC
	}
	cp = 3
	cq = c
	bh = d
	cr = (int32(uint32(bg)>>(uint(cp)%32)) + 1) & cp
	dd = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 8
	ct = cq - cs
	cu = bh + cs
	fP = *(*int64)(unsafe.Add(a, uint32(bh)))
	de = (fP ^ dd) * 5871781006564002453
	cv = cr - 1
	if cv != 0 {
		cq = ct
		bh = cu
		cr = cv
		dd = de
		goto aD
	}
	bi = ct
	cw = cu
	bw = de
aE:
	if 24 <= uint32(bg) {
		goto aF
	}
	cz = bi
	bx = bw
aG:
	if cz == 0 {
		aw = bx
		goto j
	}
	fU = *(*int64)(unsafe.Add(a, uint32(d+c-8)))
	aw = (fU ^ bx) * 5871781006564002453
	goto j
aC:
	bi = c
	cw = d
	bw = av
	goto aE
aF:
	cx = bi
	S = cw
	df = bw
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(S+24)))
	fR = *(*int64)(unsafe.Add(a, uint32(S+16)))
	fS = *(*int64)(unsafe.Add(a, uint32(S+8)))
	fT = *(*int64)(unsafe.Add(a, uint32(S)))
	aS = 5871781006564002453
	dg = (fQ ^ (fR^(fS^(fT^df)*aS)*aS)*aS) * aS
	cy = 32
	bj = cx - cy
	if 7 < uint32(bj) {
		cx = bj
		S = S + cy
		df = dg
		goto aH
	}
	cz = bj
	bx = dg
	goto aG
ay:
	cB = 8
	cC = c - cB
	cD = c - 4
	cE = 2
	cF = c - cE
	cG = base.B2i32(uint32(c) < 17)
	cH = cA
	aj = bl
	cI = bn
	T = bm
	q = bk
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if eL != aL {
		k = q
		goto a
	}
	cJ = 4
	eM = *(*int32)(unsafe.Add(a, uint32(g+cJ)))
	cK = eM + cI<<3
	eN = *(*int32)(unsafe.Add(a, uint32(cK-cJ)))
	if eN != c {
		k = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(cK-8)))
	if cG == 0 {
		goto aJ
	}
	if base.B2i32(uint32(c) < uint32(cB)) == 0 {
		goto aK
	}
	if 4 <= uint32(c) {
		goto aL
	}
	if base.B2i32(uint32(c) < uint32(cE)) == 0 {
		goto aM
	}
	if c != 1 {
		s = T
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eX != eY {
		k = q
		goto a
	}
	s = T
d:
	if W == 1 {
		bp = s
		goto l
	}
	if s&-1073741824 != 1073741824 {
		bp = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = s&1073741823 | W<<30
	eZ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(eZ+s<<3-8))) = d
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bp = e0
l:
	m.StepsLeft = b
	return bp & 1073741823
aN:
	aR = bq
	cU = bs
	cV = br
	cW = k
	cX = cG
	goto az
a:
	cT = aK & (cH + 1)
	bq = k + cT<<3
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = br & 1073741823
	if bs != 0 {
		cH = cT
		aj = bq
		cI = bs
		T = br
		q = k
		goto aI
	}
	goto aN
aO:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	k = e1
	goto a
aJ:
	U = 0
	if 32 <= uint32(c) {
		goto aP
	}
	bo = U
aQ:
	aP = c - 8
	if uint32(aP) <= uint32(bo) {
		goto m
	}
	aQ = bo
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(r+aQ)))
	f6 = *(*int64)(unsafe.Add(a, uint32(d+aQ)))
	if f5 == f6 {
		goto aS
	}
	cS = 0
aT:
	if cS == 0 {
		goto aO
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = eO
	goto d
e:
	cS = ak
	goto aT
aP:
	aM = U
	cL = c
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = d + aM
	fX = *(*int64)(unsafe.Add(a, uint32(aN)))
	aO = r + aM
	fY = *(*int64)(unsafe.Add(a, uint32(aO)))
	if fX != fY {
		ak = U
		goto e
	}
	cM = 8
	fZ = *(*int64)(unsafe.Add(a, uint32(aN+cM)))
	f0 = *(*int64)(unsafe.Add(a, uint32(aO+cM)))
	if fZ != f0 {
		ak = U
		goto e
	}
	cN = 16
	f1 = *(*int64)(unsafe.Add(a, uint32(aN+cN)))
	f2 = *(*int64)(unsafe.Add(a, uint32(aO+cN)))
	if f1 != f2 {
		ak = U
		goto e
	}
	cO = 24
	f3 = *(*int64)(unsafe.Add(a, uint32(aN+cO)))
	f4 = *(*int64)(unsafe.Add(a, uint32(aO+cO)))
	if f3 != f4 {
		ak = U
		goto e
	}
	cP = 32
	cQ = cL - cP
	if 31 < uint32(cQ) {
		aM = aM + cP
		cL = cQ
		goto aU
	}
	bo = c & -32
	goto aQ
m:
	f7 = *(*int64)(unsafe.Add(a, uint32(r+aP)))
	f8 = *(*int64)(unsafe.Add(a, uint32(d+aP)))
	ak = base.B2i32(f7 == f8)
	goto e
aS:
	cR = aQ + 8
	if uint32(cR) < uint32(aP) {
		aQ = cR
		goto aR
	}
	goto m
aK:
	f9 = *(*int64)(unsafe.Add(a, uint32(r)))
	ga = *(*int64)(unsafe.Add(a, uint32(d)))
	if f9 != ga {
		k = q
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(r+cC)))
	gc = *(*int64)(unsafe.Add(a, uint32(cC+d)))
	if gb == gc {
		s = T
		goto d
	}
	k = q
	goto a
aL:
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eP != eQ {
		k = q
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(r+cD)))
	eS = *(*int32)(unsafe.Add(a, uint32(cD+d)))
	if eR == eS {
		s = T
		goto d
	}
	k = q
	goto a
aM:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if eT != eU {
		k = q
		goto a
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(r+cF))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(cF+d))))
	if eV == eW {
		s = T
		goto d
	}
	k = q
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(aR))) = W<<30 | al
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aL
	e2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cZ = e2 + bt<<3
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cZ))) = d
	m.StepsLeft = b
	return al
X:
	c8 = 0
	e4 = m.G1
	if e4 == 2 {
		goto aV
	}
	c9 = c8
aW:
	fb = m.G1
	if fb == 2 {
		goto aX
	}
	da = c8
aY:
	fi = m.G1
	if fi == 0 {
		goto aZ
	}
	bu = c9
a0:
	fk = m.G1
	db = 0
	if base.B2i32(fk == db)|base.B2i32(da == db) != 0 {
		goto a1
	}
a2:
	fn = m.G1
	if fn == 0 {
		goto a3
	}
a4:
	fy = m.G1
	if fy == 1 {
		am = c0
		an = c1
		ao = c2
		ap = c3
		aq = c4
		ar = c5
		as = c6
		at = c7
		au = 4
		goto c
	}
	goto Y
aV:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	c9 = fa
	goto aW
a5:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + dc
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bu
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + dc
	goto a4
aX:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	da = fh
	goto aY
aZ:
	fj = m.G0
	V = fj - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 377
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16787936
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16908665
	*(*int32)(unsafe.Add(a, uint32(V))) = 16972486
	bu = V
	goto a0
a1:
	m.StepsLeft = b - 1
	fl = Fn9808(m, 18692992, 17010848, bu)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var D, cu, cv, cw, cx, cy, l, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var c, E, f, g, a9, ba, bb, bc, bd, cI, cJ, cK, cL, cM, cN, cO int32
	var n, cP, cQ, be, bf, bg, bh, b, A, p, e, W, cR, bi, cS, X int32
	var cT, bj, cU, Y, q, cV, cW, Q, Z, F, cX, cY, cZ, c0, bk, aa int32
	var R, S, c1, bl, c2, c3, bm, c4, G, bn, T, c5, c6, bo, bp, aG int32
	var ab, ac, ad, c7, bq, br, aH, aI, aJ, aK, c8, bs, c9, da, db, dc int32
	var dd, de, df, bt, dg, dh, di, dj, dk, dl, dm, bu, dn, do, H, aL int32
	var dp, bv, dq, dr, ds, dt, du, dv, dw, dx, bw, dy, dz, dA, dB, dC int32
	var bx, dD, dE, aM, aN, aO, aP, dF, by, dG, dH, dI, dJ, dK, dL, dM int32
	var bz, dN, dO, dP, dQ, dR, dS, dT, bA, dU, dV, I, aQ, dW, bB, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, bC, d5, d6, d7, d8, d9, ea, eb, h int32
	var J, j, K, k, ec, bD, B, i, ed, bE, bF, ee, ef, bG, aR, aS int32
	var eg, eh, bH, bI, bJ, bK, bL, ei, bM, ej, ae, af, ag, ah, ai, ek int32
	var el, em, L, bN, aj, ak, bO, en, bP, bQ, eo, ep, bR, aT, aU, eq int32
	var er, bS, bT, bU, bV, bW, es, bX, et, al, am, an, ao, ap, eu, ev int32
	var ew, N, bY, aq, ar, bZ, ex, b0, b1, ey, ez, b2, aV, aW, eA, eB int32
	var b3, b4, b5, b6, b7, eC, b8, eD, as, at, au, av, aw, eE, eF, eG int32
	var O, b9, ax, ay, ca, eH, cb, cc, eI, eJ, cd, aX, aY, eK, eL, ce int32
	var cf, cg, ch, ci, eM, cj, eN, az, aA, aB, aC, aD, eO, eP, eQ, C int32
	var aZ, U, V, a0, a1, aE, a2, eR, ck, cl, eS, eT, cm, a3, a4, eU int32
	var eV, cn, co, cp, cq, cr, eW, cs, eX, a5, aF, a6, a7, a8, eY, eZ int32
	var e0, ct, P, e1, r, s, t, u, v, w, x, y, z, e2, e3, e4 int32
	var e5, e6, e7, o, e8, e9, fa int32
	var fb, fc, fd, fe, ff int64
	_, _ = dq, dX
	D = 0
	cu = m.G1
	if cu == 2 {
		goto f
	}
	c = l0
	E = l1
	f = l2
	g = l3
	a9 = D
	ba = D
	bb = D
	bc = D
	bd = D
g:
	cI = m.G1
	if cI == 2 {
		goto h
	}
	n = D
i:
	cP = m.G1
	if cP == 0 {
		goto j
	}
	b = a9
	A = ba
	p = bb
	e = bc
	W = bd
k:
	cR = m.G1
	if cR == 0 {
		goto l
	}
	Y = E
	q = W
m:
	cV = m.G1
	if cV == 0 {
		goto n
	}
	aa = Y
	R = A
	S = p
o:
	c1 = m.G1
	bl = 0
	if base.B2i32(c1 == bl)|base.B2i32(n == bl) != 0 {
		goto p
	}
q:
	c3 = m.G1
	if c3 == 0 {
		goto r
	}
	G = aa
	bn = R
	T = S
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	bp = bn
u:
	aG = G
	ab = bp
	ac = T
	ad = e
d:
	c7 = m.G1
	if c7 == 0 {
		goto v
	}
	aH = aG
	aI = ab
	aJ = ac
	aK = ad
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	dE = m.G1
	if dE == 0 {
		goto z
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
A:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	eb = m.G1
	if eb == 0 {
		goto D
	}
	h = aM
	J = aN
	j = aO
	K = aP
	k = q
c:
	ec = m.G1
	if ec == 0 {
		goto E
	}
	B = J
	i = K
F:
	ed = m.G1
	if ed == 0 {
		goto G
	}
	ae = c
	af = h
	ag = f
	ah = g
	ai = B
H:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	em = m.G1
	if em == 0 {
		goto K
	}
	L = ae
	bN = af
	aj = ag
	ak = ah
	bO = ai
L:
	en = m.G1
	if en == 0 {
		goto M
	}
	al = L
	am = bN
	an = aj
	ao = ak
	ap = bO
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(n == 4) != 0 {
		goto O
	}
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	N = al
	bY = am
	aq = an
	ar = ao
	bZ = ap
R:
	ex = m.G1
	if ex == 0 {
		goto S
	}
	as = N
	at = bY
	au = aq
	av = ar
	aw = bZ
T:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto U
	}
V:
	eG = m.G1
	if eG == 0 {
		goto W
	}
	O = as
	b9 = at
	ax = au
	ay = av
	ca = aw
X:
	eH = m.G1
	if eH == 0 {
		goto Y
	}
	az = O
	aA = b9
	aB = ax
	aC = ay
	aD = ca
Z:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(n == 6) != 0 {
		goto aa
	}
ab:
	eQ = m.G1
	if eQ == 0 {
		goto ac
	}
	C = az
	aZ = aA
	U = aB
	V = aC
	a0 = aD
	a1 = j
	aE = i
	a2 = k
e:
	eR = m.G1
	if eR == 0 {
		goto ad
	}
	a5 = C
	aF = aZ
	a6 = U
	a7 = V
	a8 = a0
ae:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(n == 7) != 0 {
		goto af
	}
ag:
	e0 = m.G1
	if e0 != 0 {
		goto ah
	}
	ct = 10
ai:
	P = ct
b:
	e1 = m.G1
	if e1 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 36
	cy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	c = cz
	E = cA
	f = cB
	g = cC
	a9 = cD
	ba = cE
	bb = cH
	bc = cF
	bd = cG
	goto g
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = z
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = w
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 36
	m.StepsLeft = d
	return 0
h:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	n = cO
	goto i
j:
	cQ = m.G0
	be = cQ + -64
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(c+176)))
	bg = c + 204
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	b = be
	A = bg
	p = bf
	e = bh
	W = base.B2i32(uint32(bf) <= uint32(bh))
	goto k
l:
	if W != 0 {
		h = E
		J = A
		j = p
		K = e
		k = W
		goto c
	}
	bi = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch cS - 10 {
	case 0:
		bj = bi
	default:
		h = E
		J = A
		j = p
		K = e
		k = bi
		goto c
	case 3:
		goto ak
	}
al:
	cU = *(*int32)(unsafe.Add(a, uint32(c+212)))
	Y = cU
	q = bj
	goto m
ak:
	X = e + 1
	if uint32(p) <= uint32(X) {
		h = E
		J = A
		j = p
		K = e
		k = X
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cT != 10 {
		h = E
		J = A
		j = p
		K = e
		k = X
		goto c
	}
	bj = 2
	goto al
n:
	if Y != 0 {
		G = Y
		bn = A
		T = p
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+172)))
	Q = q + (e - cW)
	Z = c + 380
	F = *(*int32)(unsafe.Add(a, uint32(Z)))
	if F != 0 {
		goto am
	}
an:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+384)))
	if uint32(F) < uint32(cZ) {
		goto ao
	}
	aa = c + 4
	R = Q
	S = Z
	goto o
am:
	cX = *(*int32)(unsafe.Add(a, uint32(c+388)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+F<<2-4)))
	if uint32(Q) <= uint32(cY) {
		aH = F
		aI = Q
		aJ = Z
		aK = e
		goto w
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c+380))) = F + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c+388)))
	bk = c0 + F<<2
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	aG = bk
	ab = Q
	ac = Z
	ad = e
	goto d
p:
	m.StepsLeft = d - 1
	Fn9245(m, aa, S, R)
	a = m.M
	d = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		r = c
		s = aa
		t = f
		u = g
		v = R
		w = S
		x = e
		y = q
		z = 0
		goto a
	}
	goto q
r:
	bm = c + 204
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	aG = bm
	ab = R
	ac = S
	ad = c4
	goto d
t:
	c6 = base.B2i32(uint32(T) < uint32(G))
	if uint32(T) < uint32(G) {
		aM = G
		aN = c6
		aO = T
		aP = e
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+212))) = 0
	bo = c + 208
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = bo
	goto u
v:
	bq = c + 204
	br = ad + q
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	C = c
	aZ = bq
	U = f
	V = g
	a0 = ab
	a1 = ac
	aE = br
	a2 = q
	goto e
x:
	bs = 0
	c9 = m.G1
	if c9 == 2 {
		goto ap
	}
	bt = bs
aq:
	dg = m.G1
	if dg == 2 {
		goto ar
	}
	bu = bs
as:
	dn = m.G1
	if dn == 0 {
		goto at
	}
	aL = bt
au:
	dp = m.G1
	bv = 0
	if base.B2i32(dp == bv)|base.B2i32(bu == bv) != 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
ay:
	bx = 1
	dD = m.G1
	if dD == bx {
		r = c
		s = aH
		t = f
		u = g
		v = aI
		w = aJ
		x = aK
		y = q
		z = bx
		goto a
	}
	goto y
ap:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bt = df
	goto aq
az:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + bw
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aL
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bw
	goto ay
ar:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bu = dm
	goto as
at:
	do = m.G0
	H = do - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 16892623
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 16858069
	*(*int32)(unsafe.Add(a, uint32(H))) = 16913077
	aL = H
	goto au
av:
	m.StepsLeft = d - 1
	dq = Fn9808(m, 18692992, 17010848, aL)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = 0
	dG = m.G1
	if dG == 2 {
		goto aA
	}
	bz = by
aB:
	dN = m.G1
	if dN == 2 {
		goto aC
	}
	bA = by
aD:
	dU = m.G1
	if dU == 0 {
		goto aE
	}
	aQ = bz
aF:
	dW = m.G1
	bB = 0
	if base.B2i32(dW == bB)|base.B2i32(bA == bB) != 0 {
		goto aG
	}
aH:
	dZ = m.G1
	if dZ == 0 {
		goto aI
	}
aJ:
	ea = m.G1
	if ea == 1 {
		r = c
		s = aM
		t = f
		u = g
		v = aN
		w = aO
		x = aP
		y = q
		z = 2
		goto a
	}
	goto C
aA:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bz = dM
	goto aB
aK:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bC
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aQ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bC
	goto aJ
aC:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bA = dT
	goto aD
aE:
	dV = m.G0
	I = dV - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 16892919
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(I))) = 16892958
	aQ = I
	goto aF
aG:
	m.StepsLeft = d - 1
	dX = Fn9808(m, 18692992, 17010848, aQ)
	a = m.M
	d = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bD = K + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bD
	B = h - 9
	i = bD
	goto F
G:
	switch B {
	case 0:
		O = c
		b9 = h
		ax = f
		ay = g
		ca = B
		goto X
	case 1:
		C = c
		aZ = h
		U = f
		V = g
		a0 = B
		a1 = j
		aE = i
		a2 = k
		goto e
	case 2:
		N = c
		bY = h
		aq = f
		ar = g
		bZ = B
		goto R
	case 3:
		L = c
		bN = h
		aj = f
		ak = g
		bO = B
		goto L
	case 4:
	default:
		P = h
		goto b
	}
	bE = 3
	bF = 0
	if f&bE == bF {
		goto aL
	}
	ee = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(ee)
	ef = 92
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ef)
	if f&1 != 0 {
		goto aM
	}
	bG = 77
aN:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(bG)
	aR = bE
	aS = b + 59
aO:
	if g != 0 {
		goto aP
	}
	bJ = bF
aQ:
	bK = bJ + aR
	bL = b + 56
	ei = 29276
	*(*uint16)(unsafe.Add(a, uint32(bK+bL))) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 2
	bM = *(*int32)(unsafe.Add(a, uint32(c+200)))
	ej = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	fb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fb
	ae = c + 264
	af = i - bM
	ag = c + 4
	ah = bM - ej
	ai = b + 40
	goto H
aL:
	aR = 0
	aS = b + 56
	goto aO
aM:
	bG = 67
	goto aN
aP:
	eg = 92
	*(*uint8)(unsafe.Add(a, uint32(b+56+aR))) = uint8(eg)
	eh = 45
	*(*uint8)(unsafe.Add(a, uint32(aS+2))) = uint8(eh)
	bH = 1
	if g&bH != 0 {
		goto aR
	}
	bI = 77
aS:
	*(*uint8)(unsafe.Add(a, uint32(aS+bH))) = uint8(bI)
	bJ = 3
	goto aQ
aR:
	bI = 67
	goto aS
I:
	m.StepsLeft = d - 1
	Fn9230(m, ag, ae, ah, af, 319, ai)
	a = m.M
	d = m.StepsLeft
	el = m.G1
	if el == 1 {
		r = ae
		s = af
		t = ag
		u = ah
		v = ai
		w = j
		x = i
		y = k
		z = 3
		goto a
	}
	goto J
K:
	P = 13
	goto b
M:
	bP = 3
	bQ = 0
	if aj&bP == bQ {
		goto aT
	}
	eo = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(eo)
	ep = 92
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ep)
	if aj&1 != 0 {
		goto aU
	}
	bR = 77
aV:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(bR)
	aT = bP
	aU = b + 59
aW:
	if ak != 0 {
		goto aX
	}
	bU = bQ
aY:
	bV = bU + aT
	bW = b + 56
	es = 26204
	*(*uint16)(unsafe.Add(a, uint32(bV+bW))) = uint16(es)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV + 2
	bX = *(*int32)(unsafe.Add(a, uint32(L+200)))
	et = *(*int32)(unsafe.Add(a, uint32(L+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	fc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fc
	al = L + 264
	am = i - bX
	an = L + 4
	ao = bX - et
	ap = b + 32
	goto N
aT:
	aT = 0
	aU = b + 56
	goto aW
aU:
	bR = 67
	goto aV
aX:
	eq = 92
	*(*uint8)(unsafe.Add(a, uint32(b+56+aT))) = uint8(eq)
	er = 45
	*(*uint8)(unsafe.Add(a, uint32(aU+2))) = uint8(er)
	bS = 1
	if ak&bS != 0 {
		goto aZ
	}
	bT = 77
a0:
	*(*uint8)(unsafe.Add(a, uint32(aU+bS))) = uint8(bT)
	bU = 3
	goto aY
aZ:
	bT = 67
	goto a0
O:
	m.StepsLeft = d - 1
	Fn9230(m, an, al, ao, am, 319, ap)
	a = m.M
	d = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		r = al
		s = am
		t = an
		u = ao
		v = ap
		w = j
		x = i
		y = k
		z = 4
		goto a
	}
	goto P
Q:
	P = 12
	goto b
S:
	b0 = 3
	b1 = 0
	if aq&b0 == b1 {
		goto a1
	}
	ey = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(ey)
	ez = 92
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ez)
	if aq&1 != 0 {
		goto a2
	}
	b2 = 77
a3:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(b2)
	aV = b0
	aW = b + 59
a4:
	if ar != 0 {
		goto a5
	}
	b5 = b1
a6:
	b6 = b5 + aV
	b7 = b + 56
	eC = 30300
	*(*uint16)(unsafe.Add(a, uint32(b6+b7))) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + 2
	b8 = *(*int32)(unsafe.Add(a, uint32(N+200)))
	eD = *(*int32)(unsafe.Add(a, uint32(N+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	fd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	as = N + 264
	at = i - b8
	au = N + 4
	av = b8 - eD
	aw = b + 24
	goto T
a1:
	aV = 0
	aW = b + 56
	goto a4
a2:
	b2 = 67
	goto a3
a5:
	eA = 92
	*(*uint8)(unsafe.Add(a, uint32(b+56+aV))) = uint8(eA)
	eB = 45
	*(*uint8)(unsafe.Add(a, uint32(aW+2))) = uint8(eB)
	b3 = 1
	if ar&b3 != 0 {
		goto a7
	}
	b4 = 77
a8:
	*(*uint8)(unsafe.Add(a, uint32(aW+b3))) = uint8(b4)
	b5 = 3
	goto a6
a7:
	b4 = 67
	goto a8
U:
	m.StepsLeft = d - 1
	Fn9230(m, au, as, av, at, 319, aw)
	a = m.M
	d = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		r = as
		s = at
		t = au
		u = av
		v = aw
		w = j
		x = i
		y = k
		z = 5
		goto a
	}
	goto V
W:
	P = 11
	goto b
Y:
	cb = 3
	cc = 0
	if ax&cb == cc {
		goto a9
	}
	eI = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(eI)
	eJ = 92
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(eJ)
	if ax&1 != 0 {
		goto ba
	}
	cd = 77
bb:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(cd)
	aX = cb
	aY = b + 59
bc:
	if ay != 0 {
		goto bd
	}
	cg = cc
be:
	ch = cg + aX
	ci = b + 56
	eM = 29788
	*(*uint16)(unsafe.Add(a, uint32(ch+ci))) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch + 2
	cj = *(*int32)(unsafe.Add(a, uint32(O+200)))
	eN = *(*int32)(unsafe.Add(a, uint32(O+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	fe = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	az = O + 264
	aA = i - cj
	aB = O + 4
	aC = cj - eN
	aD = b + 16
	goto Z
a9:
	aX = 0
	aY = b + 56
	goto bc
ba:
	cd = 67
	goto bb
bd:
	eK = 92
	*(*uint8)(unsafe.Add(a, uint32(b+56+aX))) = uint8(eK)
	eL = 45
	*(*uint8)(unsafe.Add(a, uint32(aY+2))) = uint8(eL)
	ce = 1
	if ay&ce != 0 {
		goto bf
	}
	cf = 77
bg:
	*(*uint8)(unsafe.Add(a, uint32(aY+ce))) = uint8(cf)
	cg = 3
	goto be
bf:
	cf = 67
	goto bg
aa:
	m.StepsLeft = d - 1
	Fn9230(m, aB, az, aC, aA, 319, aD)
	a = m.M
	d = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		r = az
		s = aA
		t = aB
		u = aC
		v = aD
		w = j
		x = i
		y = k
		z = 6
		goto a
	}
	goto ab
ac:
	P = 9
	goto b
ad:
	ck = 3
	cl = 0
	if U&ck == cl {
		goto bh
	}
	eS = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(eS)
	eT = 92
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(eT)
	if U&1 != 0 {
		goto bi
	}
	cm = 77
bj:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(cm)
	a3 = ck
	a4 = b + 59
bk:
	if V != 0 {
		goto bl
	}
	cp = cl
bm:
	cq = cp + a3
	cr = b + 56
	eW = 28252
	*(*uint16)(unsafe.Add(a, uint32(cq+cr))) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq + 2
	cs = *(*int32)(unsafe.Add(a, uint32(C+200)))
	eX = *(*int32)(unsafe.Add(a, uint32(C+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	ff = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	a5 = C + 264
	aF = aE - cs
	a6 = C + 4
	a7 = cs - eX
	a8 = b + 8
	goto ae
bh:
	a3 = 0
	a4 = b + 56
	goto bk
bi:
	cm = 67
	goto bj
bl:
	eU = 92
	*(*uint8)(unsafe.Add(a, uint32(b+56+a3))) = uint8(eU)
	eV = 45
	*(*uint8)(unsafe.Add(a, uint32(a4+2))) = uint8(eV)
	cn = 1
	if V&cn != 0 {
		goto bn
	}
	co = 77
bo:
	*(*uint8)(unsafe.Add(a, uint32(a4+cn))) = uint8(co)
	cp = 3
	goto bm
bn:
	co = 67
	goto bo
af:
	m.StepsLeft = d - 1
	Fn9230(m, a6, a5, a7, aF, 319, a8)
	a = m.M
	d = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		r = a5
		s = aF
		t = a6
		u = a7
		v = a8
		w = a1
		x = aE
		y = a2
		z = 7
		goto a
	}
	goto ag
ah:
	ct = aF
	goto ai
aj:
	m.G0 = b - -64
	m.StepsLeft = d
	return P
}
