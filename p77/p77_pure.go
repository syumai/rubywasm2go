package p77

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p67"
	"math"
	"unsafe"
)

func Fn145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ga, gb, gc, gd, ge, n, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, aD, af, ag, V, b8, aE, bl, aF, aG int32
	var aH, b9, bm, eb, aI, ec, aJ, gw, gx, gy, gz, gA, gB, gC, aK, gD int32
	var gE, gF, ed, ee, bn, aL, aM, gG, ef, aN, gH, gI, gJ, gK, gL, aO int32
	var gM, gN, gO, gP, gQ, bo, eg, eh, ei, ej, gR, gS, gT, gU, gV, gW int32
	var gX, bp, gY, gZ, ek, el, em, ca, g0, g1, aP, aQ, aR, bq, g2, en int32
	var br, g3, eo, g4, g5, aS, g6, ep, am, eq, g7, er, bs, g8, g9, es int32
	var ha, an, hb, cb, hc, bt, hd, he, cc, hf, hg, et, hh, cd, ce, cf int32
	var cg, hi, hj, hk, hl, hm, hn, aT, ho, hp, hq, eu, hr, ah, hs, ht int32
	var bu, hu, hv, ev, hw, ew, hx, ex, hy, hz, ch, bv, ci, cj, hA, ey int32
	var ez, f, i, ck, j, eA, g, ai, eB, p, bw, cl, q, r, s, k int32
	var t, l, hB, hC, cm, d, hD, bx, cn, eC, co, eD, by, hE, Z, eE int32
	var hF, eF, aU, eG, eH, aV, hG, eI, aW, eJ, eK, aX, hH, cp, aY, eL int32
	var eM, aZ, hI, eN, eO, O, P, aa, hJ, bz, cq, hK, eP, eQ, eR, eS int32
	var cr, cs, bA, ao, ap, bB, eT, hL, eU, eV, eW, W, eX, hM, ct, eY int32
	var eZ, S, e, c, Q, L, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cu int32
	var hW, cv, hX, bC, hY, bD, hZ, e0, e1, h, aq, bE, h0, e2, cw, h1 int32
	var h2, h3, h4, h5, h6, cx, h7, h8, h9, cy, cz, cA, ia, ib, ic, id int32
	var ie, ig, ih, ii, e3, e4, ij, ik, il, im, in, io, ip, iq, cB, ir int32
	var is, it, iu, iv, e5, iw, a0, ix, e6, iy, iz, cC, iA, cD, iB, cE int32
	var iC, cF, iD, a1, e7, e8, e9, cG, cH, iE, iF, iG, iH, iI, iJ, cI int32
	var iK, iL, iM, cJ, cK, cL, iN, iO, iP, iQ, iR, iS, iT, iU, fa, fb int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, cM, i3, i4, i5, i6, i7, ar, as int32
	var i8, a2, fc, i9, fd, fe, ff, ja, jb, fg, fh, fi, fj, at, cN, fk int32
	var cO, cP, jc, cQ, cR, jd, je, jf, fl, fm, fn, fo, fp, fq, jg, jh int32
	var fr, fs, ft, fu, fv, ji, fw, bF, au, a3, a4, av, jj, fx, R, aj int32
	var T, ak, jk, bG, jl, cS, a5, jm, jn, jo, jp, jq, jr, js, cT, jt int32
	var ju, jv, cU, cV, cW, jw, jx, jy, jz, jA, jB, jC, jD, fy, fz, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, cX, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, cY, jX, jY, jZ, cZ, c0, c1, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, fA, fB, j8, j9, ka, kb, kc, kd, ke, kf, c2, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, c3, kr, ks, kt, c4, c5, c6, ku int32
	var kv, kw, kx, ky, kz, kA, kB, fC, fD, kC, kD, kE, kF, kG, kH, kI int32
	var kJ, c7, kK, kL, kM, kN, kO, c8, kP, kQ, c9, da, kR, kS, kT, kU int32
	var kV, kW, db, kX, kY, kZ, dc, dd, de, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, fE, fF, k8, k9, la, lb, lc, ld, le, lf, df, lg, lh, li, lj int32
	var lk, dg, bH, a6, aw, bI, bJ, ll, bK, fG, fH, dh, bL, di, dj, dk int32
	var dl, lm, ln, lo, lp, lq, lr, dm, ls, lt, lu, dn, do, dp, lv, lw int32
	var lx, ly, lz, lA, lB, lC, fI, fJ, lD, lE, lF, lG, lH, lI, lJ, lK int32
	var dq, lL, lM, lN, lO, lP, dr, bM, ds, dt, du, dv, lQ, lR, lS, lT int32
	var lU, lV, dw, lW, lX, lY, dx, dy, dz, lZ, l6, l7, l8, l9, ma, mb int32
	var mc, fK, fL, md, me, mf, mg, mh, mi, mj, mk, dA, ml, mm, mn, mo int32
	var mp, dB, dC, dD, dE, bN, dF, mq, mr, ms, mt, mu, mv, dG, mw, mx int32
	var my, dH, dI, dJ, mz, mA, mB, mC, mD, mE, mF, mG, fM, fN, mH, mI int32
	var mJ, mK, mL, mM, mN, mO, dK, mP, mQ, mR, mS, mT, dL, dM, dN, bO int32
	var dO, dP, mU, mV, mW, mX, mY, mZ, dQ, m0, m1, m2, dR, dS, dT, m3 int32
	var m4, m5, m6, m7, m8, m9, na, fO, fP, nb, nc, nd, ne, nf, ng, nh int32
	var ni, dU, nj, nk, nl, nm, nn, ab, X, Y, ac, ad, ae, no, fQ, fR int32
	var bP, bQ, ax, ay, dV, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, np, fS, fT, dW, a7, a8, a9, ba, bb, az, bc, bd, be, bf, U int32
	var aA, aB, bg, aC, bh, nq, b3, nr, ns, nt, fU, nu, bi, fV, nv, dX int32
	var nw, nx, ny, nz, nA, dY, nB, nC, nD, dZ, fW, d0, nE, nF, nG, nH int32
	var nI, nJ, nK, b4, nL, nM, bj, b5, d1, nN, fX, fY, nO, nP, bk, nQ int32
	var b6, nR, d2, d3, nS, fZ, nT, nU, al, nV, nW, nX, nY, nZ, d4, n0 int32
	var d5, d6, d7, n1, n2, n3, n4, n5, n6, d8, n7, n8, n9, f0, oa, d9 int32
	var ob, ea, oc, f1, od, f2, f3, oe, of, og, oh, oi, oj, ok, ol, b7 int32
	var om, on, oo, op, oq, or, os, ot, f4, ou, ov, f5, ow, ox, oy, oz int32
	var oA, oB, f6, oC, oD, oE, oF, oG, f7, oH, f8, f9, oI, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, oJ, oK int32
	var oL, oM, oN, oO, o, oP, oQ, oR int32
	N = 0
	ga = m.G1
	if ga == 2 {
		goto u
	}
	aD = l0
	af = l1
	ag = l2
	V = l3
	b8 = l4
	aE = l5
	bl = N
	aF = N
	aG = N
	aH = N
	b9 = N
	bm = N
	eb = N
	aI = N
	ec = N
	aJ = N
v:
	gw = m.G1
	if gw == 2 {
		goto w
	}
	aK = N
x:
	gD = m.G1
	if gD == 0 {
		goto y
	}
	bn = b8
	aL = eb
	aM = ec
z:
	gG = m.G1
	ef = 0
	if base.B2i32(gG == ef)|base.B2i32(aK == ef) != 0 {
		goto A
	}
	ah = b9
B:
	hs = m.G1
	if hs == 0 {
		goto C
	}
	bu = bn
D:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aK == 1) != 0 {
		goto E
	}
	ew = bu
F:
	hx = m.G1
	if hx == 0 {
		goto G
	}
	bv = ew
	ci = bl
	cj = bm
H:
	hA = m.G1
	if hA == 0 {
		goto I
	}
	ey = aI
	ez = aJ
J:
	f = aD
	i = af
	ck = ag
	j = V
	eA = bv
	g = aE
	ai = ci
	eB = aF
	p = aK
	bw = aG
	cl = aH
	q = ah
	r = cj
	s = aL
	k = ey
	t = aM
	l = ez
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto L
	}
	cm = ck
	d = eB
M:
	hD = m.G1
	if hD == 0 {
		goto N
	}
	S = cm
	e = eA
	c = ai
	Q = bw
	L = cl
O:
	hN = m.G1
	if hN == 0 {
		goto P
	}
	h = S
	aq = Q
	bE = L
Q:
	h0 = m.G1
	if h0 == 0 {
		goto R
	}
	cw = bE
S:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(p == 2) != 0 {
		goto T
	}
U:
	iv = m.G1
	if iv == 0 {
		goto V
	}
	e5 = cw
W:
	iw = m.G1
	if iw == 0 {
		goto X
	}
	cG = aq
	cH = e5
Y:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	i7 = m.G1
	if i7 == 0 {
		goto ab
	}
	ar = cG
	as = cH
ac:
	i8 = m.G1
	if i8 == 0 {
		goto ad
	}
	fi = e
	fj = d
ae:
	at = h
	cN = fi
	fk = fj
	cO = ar
	cP = as
af:
	jc = m.G1
	if jc == 0 {
		goto ag
	}
	fm = at
	fn = cN
	fo = fk
	fp = cO
	fq = cP
ah:
	jg = m.G1
	if jg == 0 {
		goto ai
	}
aj:
	fr = fm
	fs = fn
	ft = fo
	fu = fp
	fv = fq
ak:
	ji = m.G1
	if ji != 0 {
		goto al
	}
	fw = 1
am:
	bF = fr
	au = fs
	a3 = fu
	a4 = fv
	av = fw
e:
	jj = m.G1
	if jj == 0 {
		goto an
	}
	fx = bF
	R = au
	aj = av
	T = a3
	ak = a4
ao:
	jk = m.G1
	if jk != 0 {
		goto ap
	}
	bG = base.B2i32(31 < uint32(T))
aq:
	jl = m.G1
	if jl == 0 {
		goto ar
	}
	a5 = bG
as:
	jm = m.G1
	if jm == 0 {
		goto at
	}
au:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(p == 4) != 0 {
		goto av
	}
aw:
	jQ = m.G1
	if jQ == 0 {
		goto ax
	}
ay:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(p == 5) != 0 {
		goto az
	}
aA:
	kk = m.G1
	if kk == 0 {
		goto aB
	}
aC:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(p == 6) != 0 {
		goto aD
	}
aE:
	kO = m.G1
	if kO == 0 {
		goto aF
	}
	c8 = a5
h:
	kP = m.G1
	if kP == 0 {
		goto aG
	}
	da = c8
aH:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(p == 7) != 0 {
		goto aI
	}
aJ:
	lk = m.G1
	if lk == 0 {
		goto aK
	}
	dg = da
	bH = R
	a6 = c
	aw = aj
	bI = T
	bJ = ak
i:
	ll = m.G1
	if ll == 0 {
		goto aL
	}
	dh = dg
	bL = bH
	di = a6
	dj = aw
	dk = bI
	dl = bJ
aM:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(p == 8) != 0 {
		goto aN
	}
aO:
	lP = m.G1
	if lP == 0 {
		goto aP
	}
	dr = dh
	bM = bL
	ds = di
	dt = dj
	du = dk
	dv = dl
aQ:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(p == 9) != 0 {
		goto aR
	}
aS:
	mp = m.G1
	if mp == 0 {
		goto aT
	}
	dB = dr
	dC = bM
	dD = ds
	dE = dt
	bN = du
	dF = dv
aU:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(p == 10) != 0 {
		goto aV
	}
aW:
	mT = m.G1
	if mT == 0 {
		goto aX
	}
	dL = dB
	dM = dC
	dN = dD
	bO = dE
	dO = bN
	dP = dF
aY:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(p == 11) != 0 {
		goto aZ
	}
a0:
	nn = m.G1
	if nn == 0 {
		goto a1
	}
	ab = dL
	X = dM
	Y = dN
	ac = bO
	ad = dO
	ae = dP
b:
	no = m.G1
	if no == 0 {
		goto a2
	}
	fQ = ab
	fR = Y
a3:
	bP = f
	bQ = i
	ax = fQ
	ay = j
	dV = X
	bR = g
	bS = fR
	bT = ac
	bU = p
	bV = ad
	bW = ae
	bX = q
	bY = r
	bZ = s
	b0 = k
	b1 = t
	b2 = l
j:
	np = m.G1
	if np == 0 {
		goto a4
	}
	fT = dV
a5:
	dW = bP
	a7 = bQ
	a8 = ax
	a9 = ay
	ba = fT
	bb = bR
	az = bS
	bc = bT
	bd = bU
	be = bV
	bf = bW
	U = bX
	aA = bY
	aB = bZ
	bg = b0
	aC = b1
	bh = b2
k:
	nq = m.G1
	if nq != 0 {
		goto a6
	}
	b3 = az - aA
a7:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(bd == 12) != 0 {
		goto a8
	}
a9:
	nt = m.G1
	fU = 1
	nu = m.G1
	if nu != 0 {
		goto ba
	}
	bi = base.B2i32(aB&fU == 0)
bb:
	if bi != 0 {
		goto bc
	}
	fV = fU
bd:
	if fV != 0 {
		goto be
	}
	ea = bi
bf:
	oc = m.G1
	f1 = 1
	od = m.G1
	if od != 0 {
		goto bg
	}
	f2 = base.B2i32(aC&f1 == 0)
bh:
	if f2 != 0 {
		goto bi
	}
	f3 = f1
bj:
	if f3 != 0 {
		goto bk
	}
	f9 = U
bl:
	oI = m.G1
	if oI == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + -64
	ge = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(n)))
	gg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(n)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(n)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	gn = *(*int32)(unsafe.Add(a, uint32(n)+36))
	gp = *(*int32)(unsafe.Add(a, uint32(n)+40))
	gq = *(*int32)(unsafe.Add(a, uint32(n)+44))
	gr = *(*int32)(unsafe.Add(a, uint32(n)+48))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(n)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(n)+60))
	gv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = gf
	af = gv
	ag = gg
	V = gh
	b8 = gi
	aE = gj
	bl = gk
	aF = gl
	aG = gm
	aH = gn
	b9 = gp
	bm = gq
	eb = gr
	aI = gs
	ec = gt
	aJ = gu
	goto v
a:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = K
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = J
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - -64
	m.StepsLeft = b
	return 0
w:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	aK = gC
	goto x
y:
	if b8 == 0 {
		goto bn
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+22)))
	ed = gF
	ee = 1
bo:
	bn = V - ag
	aL = ed
	aM = ee
	goto z
bn:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(af)+23)))
	ed = 0
	ee = gE
	goto bo
A:
	aN = 0
	gH = m.G1
	if gH == 2 {
		goto bp
	}
	bo = bn
	eg = aN
	eh = aN
	ei = aN
	ej = aN
bq:
	gR = m.G1
	if gR == 2 {
		goto br
	}
	bp = aN
bs:
	gY = m.G1
	if gY == 0 {
		goto bt
	}
	aP = eg
	aQ = eh
	aR = ei
	bq = ej
bu:
	g2 = m.G1
	if g2 == 0 {
		goto bv
	}
	br = bo
bw:
	g3 = m.G1
	eo = 0
	if base.B2i32(g3 == eo)|base.B2i32(bp == eo) != 0 {
		goto bx
	}
	aS = aP
by:
	g6 = m.G1
	if g6 == 0 {
		goto bz
	}
	am = br
	eq = aS
bA:
	g7 = m.G1
	if g7 == 0 {
		goto bB
	}
	bs = eq
bC:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bp == 1) != 0 {
		goto bD
	}
	an = bs
bE:
	hb = m.G1
	if hb == 0 {
		goto bF
	}
	cb = aQ
bG:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bp == 2) != 0 {
		goto bH
	}
	cc = am
bI:
	hf = m.G1
	if hf == 0 {
		goto bJ
	}
bK:
	et = an
bL:
	hh = m.G1
	if hh == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hr = m.G1
	if hr == 1 {
		u = aD
		v = af
		w = ag
		x = V
		y = bn
		z = aE
		A = bl
		B = aF
		C = aG
		D = aH
		E = b9
		F = bm
		G = aL
		H = aI
		I = aM
		J = aJ
		K = 0
		goto a
	}
	ah = eu
	goto B
bp:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 20
	gL = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(aO)))
	gN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bo = gM
	eg = gQ
	eh = gN
	ei = gO
	ej = gP
	goto bq
f:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cg
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cd
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = bq
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 20
	eu = 0
	goto l
br:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bp = gX
	goto bs
bt:
	gZ = m.G0
	ek = gZ - 16
	m.G0 = ek
	el = bo + 17
	em = 24
	if uint32(em) < uint32(el) {
		goto bN
	}
	ca = em
bO:
	m.StepsLeft = b - 1
	g0 = Fn5802(m, ca)
	a = m.M
	b = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = base.B2i32(g0 == 0)
	aQ = ca
	aR = ek
	bq = g1
	goto bu
bN:
	ca = el
	goto bO
bv:
	if aP != 0 {
		am = bo
		eq = aP
		goto bA
	}
	m.StepsLeft = b - 1
	en = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = en
	br = en
	goto bw
bx:
	m.StepsLeft = b - 1
	g4 = Fn5648(m, br, bq, 5, aQ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cd = br
		ce = aP
		cf = aQ
		cg = 0
		goto f
	}
	aS = g4
	goto by
bz:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+16))) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = ep
	et = aS
	goto bL
bB:
	m.StepsLeft = b - 1
	er = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = er
	bs = er
	goto bC
bD:
	m.StepsLeft = b - 1
	g9 = Fn5648(m, bs, bq, 8197, 24)
	a = m.M
	b = m.StepsLeft
	es = 1
	ha = m.G1
	if ha == es {
		cd = am
		ce = bs
		cf = aQ
		cg = es
		goto f
	}
	an = g9
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(an+20))) = am
	*(*int64)(unsafe.Add(a, uint32(an+12))) = 0
	cb = an + 16
	goto bG
bH:
	bt = 1
	m.StepsLeft = b - 1
	hd = Fn5850(m, bt, am, bt, bt)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == bt {
		cd = am
		ce = an
		cf = cb
		cg = 2
		goto f
	}
	cc = hd
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(hg)
	goto bK
bM:
	m.G0 = aR + 16
	eu = et
	goto l
C:
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	bu = ht
	goto D
E:
	m.StepsLeft = b - 1
	hv = Fn4640(m, ah, bu)
	a = m.M
	b = m.StepsLeft
	ev = 1
	hw = m.G1
	if hw == ev {
		u = aD
		v = af
		w = ag
		x = V
		y = bu
		z = aE
		A = bl
		B = aF
		C = aG
		D = aH
		E = ah
		F = bm
		G = aL
		H = aI
		I = aM
		J = aJ
		K = ev
		goto a
	}
	ew = hv
	goto F
G:
	ex = ah + 16
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if hy&32 != 0 {
		goto bP
	}
	ch = ex
bQ:
	bv = base.B2i32(uint32(V) <= uint32(ag))
	ci = ch
	cj = ch
	goto H
bP:
	hz = *(*int32)(unsafe.Add(a, uint32(ex)))
	ch = hz
	goto bQ
I:
	if bv != 0 {
		dW = aD
		a7 = af
		a8 = ag
		a9 = V
		ba = bv
		bb = aE
		az = ci
		bc = aF
		bd = aK
		be = aG
		bf = aH
		U = ah
		aA = cj
		aB = aL
		bg = aI
		aC = aM
		bh = aJ
		goto k
	}
	ey = V - 6
	ez = V - 4
	goto J
L:
	hC = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = hC - 1
	d = ck
	goto M
N:
	bx = cm
	cn = cl
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == -1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	eC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eC + 4
	co = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = base.B2i32(uint32(co) < uint32(d))
	if uint32(co) < uint32(d) {
		bx = bx - 1
		cn = eD
		goto bR
	}
	W = co
	eX = eD
bT:
	hM = base.B2i32(W == 0)
	if W == 0 {
		dg = hM
		bH = W
		a6 = ai
		aw = d
		bI = bw
		bJ = eX
		goto i
	}
	if uint32(d) < uint32(W) {
		goto bU
	}
	eY = ai
bV:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	S = W + 1
	e = W
	c = eY
	Q = eZ
	L = eZ - 34
	goto O
bS:
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hE = base.B2i32(by == 0)
	if by == 0 {
		dg = by
		bH = hE
		a6 = ai
		aw = d
		bI = bw
		bJ = cn
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by - 1
	Z = j - d
	eE = 0
	if d&3 == eE {
		goto m
	}
	if Z == 0 {
		goto m
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hF == 92 {
		goto bW
	}
	eF = 1
	aU = Z - eF
	eG = 0
	eH = base.B2i32(aU != eG)
	aV = d + eF
	if aV&3 == eG {
		O = aV
		P = aU
		aa = eH
		goto c
	}
	if aU == 0 {
		O = aV
		P = aU
		aa = eH
		goto c
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if hG == 92 {
		ao = aV
		ap = aU
		goto d
	}
	eI = 2
	aW = Z - eI
	eJ = 0
	eK = base.B2i32(aW != eJ)
	aX = d + eI
	if aX&3 == eJ {
		O = aX
		P = aW
		aa = eK
		goto c
	}
	if aW == 0 {
		O = aX
		P = aW
		aa = eK
		goto c
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hH == 92 {
		ao = aX
		ap = aW
		goto d
	}
	cp = 3
	aY = Z - cp
	eL = 0
	eM = base.B2i32(aY != eL)
	aZ = d + cp
	if aZ&cp == eL {
		O = aZ
		P = aY
		aa = eM
		goto c
	}
	if aY == 0 {
		O = aZ
		P = aY
		aa = eM
		goto c
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if hI == 92 {
		ao = aZ
		ap = aY
		goto d
	}
	eN = 4
	eO = Z - eN
	O = d + eN
	P = eO
	aa = base.B2i32(eO != 0)
c:
	if aa == 0 {
		goto n
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if hJ == 92 {
		cs = O
		bA = P
		goto o
	}
	if uint32(P) < 4 {
		cs = O
		bA = P
		goto o
	}
	bz = O
	cq = P
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bz)))
	eP = hK ^ 1549556828
	eQ = -2139062144
	if (16843008-eP|eP)&eQ != eQ {
		ao = bz
		ap = cq
		goto d
	}
	eR = 4
	eS = bz + eR
	cr = cq - eR
	if 3 < uint32(cr) {
		bz = eS
		cq = cr
		goto bX
	}
	cs = eS
	bA = cr
o:
	if bA == 0 {
		goto n
	}
	ao = cs
	ap = bA
d:
	bB = ao
	eT = ap
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if 92 == hL {
		goto bZ
	}
	eU = 1
	eV = eT - eU
	if eV != 0 {
		bB = bB + eU
		eT = eV
		goto bY
	}
n:
	eW = 0
b0:
	W = eW
	eX = cn
	goto bT
m:
	O = d
	P = Z
	aa = base.B2i32(Z != eE)
	goto c
bW:
	ao = d
	ap = Z
	goto d
bZ:
	eW = bB
	goto b0
bU:
	ct = W - d
	if ct != 0 {
		goto b1
	}
b2:
	eY = ct + ai
	goto bV
b1:
	base.MemoryCopy(m, ai, d, ct)
	goto b2
P:
	switch L {
	case 0, 13:
		bP = f
		bQ = i
		ax = S
		ay = j
		dV = e
		bR = g
		bS = c
		bT = d
		bU = p
		bV = Q
		bW = L
		bX = q
		bY = r
		bZ = s
		b0 = k
		b1 = t
		b2 = l
		goto j
	default:
		fx = S
		R = e
		aj = d
		T = Q
		ak = L
		goto ao
	case 58:
		goto b3
	case 64:
		goto b4
	case 68:
		goto b5
	case 76:
		goto b6
	case 80:
		goto b7
	case 82:
		goto b8
	case 83:
	}
	hU = base.B2i32(uint32(l) < uint32(e+2))
	if uint32(l) < uint32(e+2) {
		dh = hU
		bL = e
		di = c
		dj = d
		dk = Q
		dl = L
		goto aM
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(hV)+uint32(_consts[2]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(hW)+uint32(_consts[2]))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(hX)+uint32(_consts[2]))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(hY)+uint32(_consts[2]))))
	hZ = base.B2i32(cu|(cv|(bC|bD)) < 0)
	if cu|(cv|(bC|bD)) < 0 {
		dr = bC
		bM = e
		ds = c
		dt = d
		du = bD
		dv = hZ
		goto aQ
	}
	e0 = cu | (bD<<12 | bC<<8 | cv<<4)
	e1 = e0 & 64512
	h = e0
	aq = e1
	bE = base.B2i32(e1 == 55296)
	goto Q
b5:
	hT = 12
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hT)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
b4:
	hS = 8
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hS)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
b8:
	hR = 9
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hR)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
b7:
	hQ = 13
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hQ)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
b6:
	hP = 10
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hP)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
b3:
	hO = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hO)
	ab = S
	X = e
	Y = c
	ac = d
	ad = Q
	ae = L
	goto b
R:
	if bE != 0 {
		e5 = bE
		goto W
	}
	e2 = base.B2i32(aq != 56320)
	if aq != 56320 {
		ar = aq
		as = e2
		goto ac
	}
	cw = e2
	goto S
T:
	h2 = m.G1
	if h2 == 2 {
		goto b9
	}
	cy = 25201951
	cz = f
	cA = d
ca:
	ia = m.G1
	ib = m.G1
	if ib == 2 {
		goto cb
	}
	e3 = 0
cc:
	if base.B2i32(ia == 0)|base.B2i32(e3 == 0) != 0 {
		goto cd
	}
ce:
	ik = m.G1
	if ik == 0 {
		goto cf
	}
cg:
	iu = m.G1
	if iu == 1 {
		u = f
		v = i
		w = h
		x = j
		y = e
		z = g
		A = c
		B = d
		C = aq
		D = cw
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 2
		goto a
	}
	goto U
b9:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 12
	h6 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	cy = h7
	cz = h8
	cA = h9
	goto ca
ch:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = e4
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cA
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 12
	goto cg
cb:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	e3 = ii
	goto cc
cd:
	e4 = 0
	m.StepsLeft = b - 1
	Fn138(m, cy, cz, cA, e4)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		goto ch
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	a0 = e + 6
	ix = base.B2i32(uint32(k) < uint32(a0))
	if uint32(k) < uint32(a0) {
		e9 = ix
		goto p
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	iy = base.B2i32(e6 != 30044)
	if e6 != 30044 {
		e9 = iy
		goto p
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(iz)+uint32(_consts[2]))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(iA)+uint32(_consts[2]))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	cE = int32(*(*int8)(unsafe.Add(a, uint32(iB)+uint32(_consts[2]))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(iC)+uint32(_consts[2]))))
	iD = base.B2i32(cC|(cD|(cE|cF)) < 0)
	if cC|(cD|(cE|cF)) < 0 {
		dB = h
		dC = e
		dD = c
		dE = d
		bN = a0
		dF = iD
		goto aU
	}
	a1 = cC | (cF<<12 | cE<<8 | cD<<4)
	e7 = base.B2i32(a1&64512 != 56320)
	if a1&64512 != 56320 {
		dL = h
		dM = e
		dN = c
		bO = d
		dO = a1
		dP = e7
		goto aY
	}
	e8 = h << 10 & 1047552
	at = e8 | a1&1023 + 65536
	cN = e + 11
	fk = e8
	cO = a1
	cP = e7
	goto af
p:
	cG = a0
	cH = e9
	goto Y
Z:
	iF = m.G1
	if iF == 2 {
		goto ci
	}
	cJ = 25201890
	cK = f
	cL = d
cj:
	iN = m.G1
	iO = m.G1
	if iO == 2 {
		goto ck
	}
	fa = 0
cl:
	if base.B2i32(iN == 0)|base.B2i32(fa == 0) != 0 {
		goto cm
	}
cn:
	iW = m.G1
	if iW == 0 {
		goto co
	}
cp:
	i6 = m.G1
	if i6 == 1 {
		u = f
		v = i
		w = h
		x = j
		y = e
		z = g
		A = c
		B = d
		C = cG
		D = cH
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 3
		goto a
	}
	goto aa
ci:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 12
	iJ = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(cI)))
	iL = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cJ = iK
	cK = iL
	cL = iM
	goto cj
cq:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = fb
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cL
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	goto cp
ck:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	fa = iU
	goto cl
cm:
	fb = 0
	m.StepsLeft = b - 1
	Fn138(m, cJ, cK, cL, fb)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto cq
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	a2 = e + 5
	fc = base.B2i32(127 < uint32(h))
	if fc == 0 {
		goto cr
	}
	if uint32(h) <= 2047 {
		goto cs
	}
	if uint32(h) <= 65535 {
		goto ct
	}
	fh = base.B2i32(2097151 < uint32(h))
	if 2097151 < uint32(h) {
		fm = h
		fn = a2
		fo = fh
		fp = ar
		fq = as
		goto ah
	}
	fi = a2
	fj = fh
	goto ae
cr:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	fr = h
	fs = a2
	ft = fc
	fu = ar
	fv = as
	goto ak
cs:
	i9 = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i9)
	fd = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fd)
	bF = fd
	au = a2
	a3 = ar
	a4 = as
	av = 2
	goto e
ct:
	fe = 63
	ff = 128
	ja = h&fe | ff
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ja)
	jb = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jb)
	fg = int32(uint32(h)>>6)&fe | ff
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fg)
	bF = fg
	au = a2
	a3 = ar
	a4 = as
	av = 3
	goto e
ag:
	cQ = 63
	cR = 128
	jd = at&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(jd)
	je = int32(uint32(at)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(je)
	jf = int32(uint32(at)>>6)&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jf)
	fl = int32(uint32(at)>>12)&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(fl)
	bF = fl
	au = cN
	a3 = cO
	a4 = cP
	av = 4
	goto e
ai:
	jh = 63
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jh)
	goto aj
al:
	fw = ft
	goto am
an:
	bP = f
	bQ = i
	ax = au + 1
	ay = j
	dV = au
	bR = g
	bS = c + av
	bT = av
	bU = p
	bV = a3
	bW = a4
	bX = q
	bY = r
	bZ = s
	b0 = k
	b1 = t
	b2 = l
	goto j
ap:
	bG = fx
	goto aq
ar:
	if bG != 0 {
		c8 = bG
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if cS != 0 {
		c8 = cS
		goto h
	}
	a5 = cS
	goto as
at:
	switch T {
	case 0:
		goto ay
	default:
		goto aC
	case 10:
	}
	goto au
av:
	jo = m.G1
	if jo == 2 {
		goto cu
	}
	cU = 25205968
	cV = f
	cW = R
cv:
	jw = m.G1
	jx = m.G1
	if jx == 2 {
		goto cw
	}
	fy = 0
cx:
	if base.B2i32(jw == 0)|base.B2i32(fy == 0) != 0 {
		goto cy
	}
cz:
	jF = m.G1
	if jF == 0 {
		goto cA
	}
cB:
	jP = m.G1
	if jP == 1 {
		u = f
		v = i
		w = a5
		x = j
		y = R
		z = g
		A = c
		B = aj
		C = T
		D = ak
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 4
		goto a
	}
	goto aw
cu:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 12
	js = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(cT)))
	ju = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cU = jt
	cV = ju
	cW = jv
	goto cv
cC:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = fz
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cU
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = cW
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 12
	goto cB
cw:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	fy = jD
	goto cx
cy:
	fz = 0
	m.StepsLeft = b - 1
	Fn138(m, cU, cV, cW, fz)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto cC
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jS = m.G1
	if jS == 2 {
		goto cD
	}
	cZ = 25206023
	c0 = f
	c1 = R
cE:
	j0 = m.G1
	j1 = m.G1
	if j1 == 2 {
		goto cF
	}
	fA = 0
cG:
	if base.B2i32(j0 == 0)|base.B2i32(fA == 0) != 0 {
		goto cH
	}
cI:
	j9 = m.G1
	if j9 == 0 {
		goto cJ
	}
cK:
	kj = m.G1
	if kj == 1 {
		u = f
		v = i
		w = a5
		x = j
		y = R
		z = g
		A = c
		B = aj
		C = T
		D = ak
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 5
		goto a
	}
	goto aA
cD:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 12
	jW = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(cY)))
	jY = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = jX
	c0 = jY
	c1 = jZ
	goto cE
cL:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = fB
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = c1
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	goto cK
cF:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	fA = j7
	goto cG
cH:
	fB = 0
	m.StepsLeft = b - 1
	Fn138(m, cZ, c0, c1, fB)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		goto cL
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	km = m.G1
	if km == 2 {
		goto cM
	}
	c4 = 25205883
	c5 = f
	c6 = R
cN:
	ku = m.G1
	kv = m.G1
	if kv == 2 {
		goto cO
	}
	fC = 0
cP:
	if base.B2i32(ku == 0)|base.B2i32(fC == 0) != 0 {
		goto cQ
	}
cR:
	kD = m.G1
	if kD == 0 {
		goto cS
	}
cT:
	kN = m.G1
	if kN == 1 {
		u = f
		v = i
		w = a5
		x = j
		y = R
		z = g
		A = c
		B = aj
		C = T
		D = ak
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 6
		goto a
	}
	goto aE
cM:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 12
	kq = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(c3)))
	ks = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	c4 = kr
	c5 = ks
	c6 = kt
	goto cN
cU:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = fD
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c4
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c6
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	goto cT
cO:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	fC = kB
	goto cP
cQ:
	fD = 0
	m.StepsLeft = b - 1
	Fn138(m, c4, c5, c6, fD)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto cU
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+21)))
	c9 = base.B2i32(kQ != 1)
	if c9 != 0 {
		da = c9
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	ab = c9
	X = R
	Y = c
	ac = aj
	ad = T
	ae = ak
	goto b
aI:
	kS = m.G1
	if kS == 2 {
		goto cV
	}
	dc = 25205929
	dd = f
	de = R
cW:
	k0 = m.G1
	k1 = m.G1
	if k1 == 2 {
		goto cX
	}
	fE = 0
cY:
	if base.B2i32(k0 == 0)|base.B2i32(fE == 0) != 0 {
		goto cZ
	}
c0:
	k9 = m.G1
	if k9 == 0 {
		goto c1
	}
c2:
	lj = m.G1
	if lj == 1 {
		u = f
		v = i
		w = da
		x = j
		y = R
		z = g
		A = c
		B = aj
		C = T
		D = ak
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 7
		goto a
	}
	goto aJ
cV:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 12
	kW = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(db)))
	kY = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dc = kX
	dd = kY
	de = kZ
	goto cW
c3:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = fF
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = de
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 12
	goto c2
cX:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fE = k7
	goto cY
cZ:
	fF = 0
	m.StepsLeft = b - 1
	Fn138(m, dc, dd, de, fF)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto c3
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bK = j - aw
	fG = 0
	fH = base.B2i32(bK == fG)
	if fH == fG {
		goto c4
	}
c5:
	dW = fH
	a7 = i
	a8 = bK
	a9 = j
	ba = bH
	bb = g
	az = bK + a6
	bc = aw
	bd = p
	be = bI
	bf = bJ
	U = q
	aA = r
	aB = s
	bg = k
	aC = t
	bh = l
	goto k
c4:
	base.MemoryCopy(m, a6, aw, bK)
	goto c5
aN:
	ln = m.G1
	if ln == 2 {
		goto c6
	}
	dn = 25201985
	do = f
	dp = bL
c7:
	lv = m.G1
	lw = m.G1
	if lw == 2 {
		goto c8
	}
	fI = 0
c9:
	if base.B2i32(lv == 0)|base.B2i32(fI == 0) != 0 {
		goto da
	}
db:
	lE = m.G1
	if lE == 0 {
		goto dc
	}
dd:
	lO = m.G1
	if lO == 1 {
		u = f
		v = i
		w = dh
		x = j
		y = bL
		z = g
		A = di
		B = dj
		C = dk
		D = dl
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 8
		goto a
	}
	goto aO
c6:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 12
	lr = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(dm)))
	lt = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	dn = ls
	do = lt
	dp = lu
	goto c7
de:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = fJ
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dp
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 12
	goto dd
c8:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fI = lC
	goto c9
da:
	fJ = 0
	m.StepsLeft = b - 1
	Fn138(m, dn, do, dp, fJ)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	lR = m.G1
	if lR == 2 {
		goto df
	}
	dx = 25201985
	dy = f
	dz = bM
dg:
	lZ = m.G1
	l6 = m.G1
	if l6 == 2 {
		goto dh
	}
	fK = 0
di:
	if base.B2i32(lZ == 0)|base.B2i32(fK == 0) != 0 {
		goto dj
	}
dk:
	me = m.G1
	if me == 0 {
		goto dl
	}
dm:
	mo = m.G1
	if mo == 1 {
		u = f
		v = i
		w = dr
		x = j
		y = bM
		z = g
		A = ds
		B = dt
		C = du
		D = dv
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 9
		goto a
	}
	goto aS
df:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 12
	lV = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(dw)))
	lX = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	dx = lW
	dy = lX
	dz = lY
	goto dg
dn:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = fL
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dx
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dz
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 12
	goto dm
dh:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	fK = mc
	goto di
dj:
	fL = 0
	m.StepsLeft = b - 1
	Fn138(m, dx, dy, dz, fL)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto dn
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	mr = m.G1
	if mr == 2 {
		goto do
	}
	dH = 25201985
	dI = f
	dJ = bN
dp:
	mz = m.G1
	mA = m.G1
	if mA == 2 {
		goto dq
	}
	fM = 0
dr:
	if base.B2i32(mz == 0)|base.B2i32(fM == 0) != 0 {
		goto ds
	}
dt:
	mI = m.G1
	if mI == 0 {
		goto du
	}
dv:
	mS = m.G1
	if mS == 1 {
		u = f
		v = i
		w = dB
		x = j
		y = dC
		z = g
		A = dD
		B = dE
		C = bN
		D = dF
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 10
		goto a
	}
	goto aW
do:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 12
	mv = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(dG)))
	mx = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	my = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	dH = mw
	dI = mx
	dJ = my
	goto dp
dw:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = fN
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dH
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = dJ
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 12
	goto dv
dq:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	fM = mG
	goto dr
ds:
	fN = 0
	m.StepsLeft = b - 1
	Fn138(m, dH, dI, dJ, fN)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto dw
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	mV = m.G1
	if mV == 2 {
		goto dx
	}
	dR = 25201922
	dS = f
	dT = bO
dy:
	m3 = m.G1
	m4 = m.G1
	if m4 == 2 {
		goto dz
	}
	fO = 0
dA:
	if base.B2i32(m3 == 0)|base.B2i32(fO == 0) != 0 {
		goto dB
	}
dC:
	nc = m.G1
	if nc == 0 {
		goto dD
	}
dE:
	nm = m.G1
	if nm == 1 {
		u = f
		v = i
		w = dL
		x = j
		y = dM
		z = g
		A = dN
		B = bO
		C = dO
		D = dP
		E = q
		F = r
		G = s
		H = k
		I = t
		J = l
		K = 11
		goto a
	}
	goto a0
dx:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 12
	mZ = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	dR = m0
	dS = m1
	dT = m2
	goto dy
dF:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = fP
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dR
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = dT
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 12
	goto dE
dz:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	fO = na
	goto dA
dB:
	fP = 0
	m.StepsLeft = b - 1
	Fn138(m, dR, dS, dT, fP)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto dF
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	fQ = X + 2
	fR = Y + 1
	goto a3
a4:
	fS = base.B2i32(uint32(ax) < uint32(ay))
	if uint32(ax) < uint32(ay) {
		f = bP
		i = bQ
		ck = ax
		j = ay
		eA = fS
		g = bR
		ai = bS
		eB = bT
		p = bU
		bw = bV
		cl = bW
		q = bX
		r = bY
		s = bZ
		k = b0
		t = b1
		l = b2
		goto K
	}
	fT = fS
	goto a5
a6:
	b3 = dW
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn9565(m, U, b3)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		u = b3
		v = a7
		w = a8
		x = a9
		y = ba
		z = bb
		A = az
		B = bc
		C = be
		D = bf
		E = U
		F = aA
		G = aB
		H = bg
		I = aC
		J = bh
		K = 12
		goto a
	}
	goto a9
ba:
	bi = b3
	goto bb
bc:
	fV = nt
	goto bd
be:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(bd == 13) != 0 {
		goto dG
	}
	d9 = bi
dH:
	ob = m.G1
	if ob == 0 {
		goto dI
	}
	ea = d9
	goto bf
dG:
	dX = 0
	nw = m.G1
	if nw == 2 {
		goto dJ
	}
	dZ = U
	fW = dX
	d0 = dX
dK:
	nE = m.G1
	if nE == 2 {
		goto dL
	}
	b4 = dX
dM:
	nL = m.G1
	if nL == 0 {
		goto dN
	}
	b5 = dZ
	d1 = fW
dO:
	nN = m.G1
	fX = 0
	if base.B2i32(nN == fX)|base.B2i32(b4 == fX) != 0 {
		goto dP
	}
	bk = b5
dQ:
	nQ = m.G1
	if nQ != 0 {
		goto dR
	}
	b6 = base.B2i32(bk&1 == 0)
dS:
	nR = m.G1
	if nR == 0 {
		goto dT
	}
	d3 = bk
dU:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(b4 == 1) != 0 {
		goto dV
	}
dW:
	nU = m.G1
	if nU == 0 {
		goto dX
	}
	al = d3
dY:
	nV = m.G1
	if nV == 0 {
		goto dZ
	}
d0:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(b4 == 2) != 0 {
		goto d1
	}
d2:
	nZ = m.G1
	if nZ == 0 {
		goto d3
	}
	d4 = al
q:
	n0 = m.G1
	if n0 == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	oa = m.G1
	if oa == 1 {
		u = bi
		v = a7
		w = a8
		x = a9
		y = ba
		z = bb
		A = az
		B = bc
		C = be
		D = bf
		E = U
		F = aA
		G = aB
		H = bg
		I = aC
		J = bh
		K = 13
		goto a
	}
	d9 = f0
	goto dH
dJ:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 12
	nA = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(dY)))
	nC = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = nB
	fW = nD
	d0 = nC
	goto dK
g:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = d7
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d5
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d6
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 12
	f0 = 0
	goto r
dL:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	b4 = nK
	goto dM
dN:
	nM = m.G0
	bj = nM - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	b5 = bj + 8 | 1
	d1 = bj
	goto dO
dP:
	fY = 1
	m.StepsLeft = b - 1
	nO = Fn9502(m, 28477080, b5, fY)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == fY {
		d5 = b5
		d6 = d0
		d7 = 0
		goto g
	}
	bk = nO
	goto dQ
dR:
	b6 = d0
	goto dS
dT:
	if b6 != 0 {
		al = bk
		goto dY
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bk&-2)))
	if d2&255 == 14 {
		d4 = d2
		goto q
	}
	d3 = d2
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	nT = m.G1
	if nT == fZ {
		d5 = d3
		d6 = b6
		d7 = fZ
		goto g
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	if al == 0 {
		goto s
	}
	if al&2 != 0 {
		goto s
	}
	nW = *(*int32)(unsafe.Add(a, uint32(al)))
	if nW&31 == 20 {
		d4 = al
		goto q
	}
s:
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		d5 = al
		d6 = b6
		d7 = 2
		goto g
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	m.G0 = d1 + 16
	f0 = d4
	goto r
dI:
	m.StepsLeft = b
	return d9
bg:
	f2 = ea
	goto bh
bi:
	f3 = oc
	goto bj
bk:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(bd == 14) != 0 {
		goto d5
	}
	f8 = U
d6:
	f9 = f8
	goto bl
d5:
	of = m.G1
	if of == 2 {
		goto d7
	}
	b7 = U
d8:
	om = m.G1
	on = m.G1
	if on == 2 {
		goto d9
	}
	f4 = 0
ea:
	if base.B2i32(om == 0)|base.B2i32(f4 == 0) != 0 {
		goto eb
	}
	f5 = b7
ec:
	ow = m.G1
	if ow == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	oH = m.G1
	if oH == 1 {
		u = ea
		v = a7
		w = a8
		x = a9
		y = ba
		z = bb
		A = az
		B = bc
		C = be
		D = bf
		E = U
		F = aA
		G = aB
		H = bg
		I = aC
		J = bh
		K = 14
		goto a
	}
	f8 = f7
	goto d6
d7:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	b7 = ol
	goto d8
ee:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = 0
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	f6 = 4
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + f6
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = b7
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + f6
	f7 = 0
	goto t
d9:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	f4 = ot
	goto ea
eb:
	m.StepsLeft = b - 1
	ou = Fn9523(m, b7)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		goto ee
	}
	f5 = ou
	goto ec
ed:
	f7 = f5
	goto t
bm:
	m.StepsLeft = b
	return f9
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, g8, g9, ha, hb, hc, ac, hd, he, hf, hg, hh, hi, a4, y, l int32
	var dp, dq, dr, hj, hk, hl, hm, hn, ho, hp, d, hq, hr, hs, J, n int32
	var o, ht, ad, hu, hv, ds, dt, bY, hw, du, dv, hx, hy, hz, hA, hB int32
	var dw, hC, hD, N, dx, hE, hF, hG, hH, hI, hJ, hK, dy, hL, hM, bZ int32
	var hN, hO, b0, hP, dz, dA, hQ, hR, dB, dC, hS, hT, hU, hV, hW, hX int32
	var hY, dD, hZ, h0, h1, dE, h2, dF, au, z, h3, av, b1, b2, a5, h4 int32
	var dG, h5, h6, a6, A, dH, h7, h8, a7, h9, dI, O, ae, ia, ib, dJ int32
	var dK, b3, ic, dL, id, ie, ig, ih, ii, dM, ij, ik, P, dN, il, im int32
	var in, io, ip, iq, ir, dO, is, it, b4, iu, iv, b5, iw, dP, dQ, ix int32
	var iy, dR, dS, iz, iA, iB, iC, iD, iE, iF, dT, iG, iH, iI, dU, iJ int32
	var dV, B, Q, iK, aw, b6, a8, b7, iL, iM, iN, a9, C, p, dW, iO int32
	var iP, K, q, iQ, af, iR, iS, dX, dY, b8, iT, dZ, iU, iV, iW, iX int32
	var iY, d0, iZ, i0, R, d1, i1, i2, i3, i4, i5, i6, i7, d2, i8, i9 int32
	var b9, ja, jb, ca, jc, d3, d4, jd, je, d5, d6, jf, jg, jh, ji, jj int32
	var jk, jl, d7, jm, jn, jo, d8, jp, d9, ax, D, jq, ay, cb, cc, ba int32
	var jr, js, jt, bb, E, ea, ju, jv, bc, jw, eb, S, ag, jx, jy, ec int32
	var ed, cd, jz, ee, jA, jB, jC, jD, jE, ef, jF, jG, T, eg, jH, jI int32
	var jJ, jK, jL, jM, jN, eh, jO, jP, ce, jQ, jR, cf, jS, ei, ej, jT int32
	var jU, ek, el, jV, jW, jX, jY, jZ, j0, j1, em, j2, j3, j4, en, j5 int32
	var eo, F, U, j6, az, cg, bd, ch, j7, j8, j9, be, G, c, ep, ka int32
	var kb, L, x, kc, ah, kd, ke, eq, er, ci, kf, es, kg, kh, ki, kj int32
	var kk, et, kl, km, V, eu, kn, ko, kp, kq, kr, ks, kt, ev, ku, kv int32
	var cj, kw, kx, ck, ky, ew, ex, kz, kA, ey, ez, kB, kC, kD, kE, kF int32
	var kG, kH, eA, kI, kJ, kK, eB, kL, eC, aA, H, kM, aB, cl, cm, bf int32
	var kN, kO, kP, k, aC, eD, kQ, kR, aD, kS, eE, kT, cn, kU, kV, kW int32
	var kX, kY, eF, kZ, k0, W, eG, k1, k2, k3, k4, k5, k6, k7, co, k8 int32
	var k9, eH, ai, cp, la, eI, lb, lc, eJ, ld, le, eK, aE, lf, lg, bg int32
	var lh, eL, li, lj, cq, lk, eM, eN, ll, lm, ln, lo, lp, lq, eO, lr int32
	var ls, lt, eP, lu, bh, lv, eQ, lw, lx, ly, lz, lA, lB, lC, cr, lD int32
	var lE, lF, lG, lH, lI, lJ, cs, lK, eR, aj, eS, lL, eT, lM, eU, lN int32
	var lO, lP, eV, lQ, lR, eW, lS, lT, lU, lV, lW, eX, lX, lY, lZ, l3 int32
	var l4, l5, l6, X, l7, l8, eY, l9, eZ, ma, Y, mb, e0, mc, ct, md int32
	var me, mf, mg, mh, e1, mi, mj, Z, e2, mk, ml, mm, mn, mo, mp, mq int32
	var cu, mr, ms, e3, ak, cv, mt, e4, mu, mv, e5, mw, mx, e6, aF, my int32
	var mz, bi, mA, e7, mB, mC, cw, mD, e8, e9, mE, mF, mG, mH, mI, mJ int32
	var fa, mK, mL, mM, fb, mN, bj, mO, fc, mP, mQ, mR, mS, mT, mU, mV int32
	var cx, mW, mX, mY, mZ, m0, m1, m2, cy, m3, fd, al, fe, m4, ff, m5 int32
	var fg, m6, m7, m8, fh, m9, na, fi, nb, nc, nd, ne, nf, fj, ng, nh int32
	var ni, nj, nk, nl, nm, r, nn, no, cz, np, fk, nq, fl, nr, fm, ns int32
	var fn, nt, aG, I, nu, aH, nv, fo, nw, fp, nx, ny, nz, nA, nB, fq int32
	var nC, nD, aa, fr, nE, nF, nG, nH, nI, nJ, nK, bk, nL, nM, cA, nN int32
	var nO, aI, nP, fs, nQ, ft, nR, nS, cB, nT, bl, nU, fu, nV, fv, nW int32
	var aJ, nX, nY, nZ, bm, n0, n1, n2, cC, n3, cD, cE, cF, n4, n5, n6 int32
	var n7, n8, n9, fw, oa, ob, oc, fx, od, fy, aK, oe, fz, of, og, oh int32
	var oi, oj, ok, ol, cG, om, on, oo, op, oq, or, os, cH, ot, fA, am int32
	var fB, ou, fC, ov, fD, ow, ox, oy, fE, oz, oA, fF, oB, oC, oD, oE int32
	var oF, fG, oG, oH, oI, oJ, oK, oL, oM, aL, oN, oO, oP, oQ, oR, oS int32
	var fH, oT, oU, cI, an, oV, oW, oX, oY, oZ, o0, o1, fI, o2, fJ, cJ int32
	var fK, o3, o4, fL, o5, o6, o7, o8, o9, pa, pb, fM, pc, pd, pe, pf int32
	var pg, bn, fN, ph, pi, ab, pj, ao, pk, fO, pl, pm, pn, po, pp, pq int32
	var pr, ap, ps, pt, pu, pv, pw, px, py, fP, pz, pA, fQ, pB, pC, fR int32
	var pD, bo, pE, fS, fT, pF, pG, bp, pH, pI, pJ, pK, pL, pM, fU, pN int32
	var pO, pP, pQ, pR, fV, pS, bq, pT, pU, pV, pW, pX, pY, fW, pZ, p0 int32
	var cK, aq, p1, p2, p3, p4, p5, p6, p7, fX, p8, fY, cL, fZ, p9, qa int32
	var f0, qb, qc, qd, qe, qf, qg, qh, f1, qi, qj, qk, ql, qm, aM, f2 int32
	var qn, qo, aN, qp, f3, qq, ar, qr, qs, qt, qu, qv, aO, qw, qx, qy int32
	var qz, qA, f4, f5, f6, cM, br, qB, qC, qD, qE, qF, qG, qH, bs, qI int32
	var qJ, f7, qK, qL, aP, bt, bu, qM, f8, qN, f9, qO, qP, cN, qQ, bv int32
	var qR, ga, bw, qS, qT, gb, qU, aQ, qV, gc, gd, cO, cP, qW, qX, qY int32
	var ge, qZ, gf, q0, cQ, cR, cS, cT, q1, q2, q3, q4, q5, q6, aR, q7 int32
	var q8, q9, gg, ra, as, rb, bx, rc, rd, re, s, t, u, v, w, rf int32
	var by, aS, bz, bA, bB, rg, gh, rh, ri, rj, rk, rl, cU, rm, rn, ro int32
	var aT, cV, gi, rp, rq, rr, rs, rt, ru, rv, cW, rw, rx, bC, gj, ry int32
	var gk, gl, rz, rA, rB, rC, cX, rD, gm, rE, rF, gn, gp, rG, rH, rI int32
	var rJ, rK, rL, cY, rM, rN, rO, rP, rQ, bD, aU, bE, bF, bG, rR, gq int32
	var rS, rT, rU, rV, rW, cZ, rX, rY, rZ, aV, c0, gr, r0, r1, r2, r3 int32
	var r4, r5, r6, c1, r7, r8, bH, gs, r9, gt, gu, sa, sb, sc, sd, c2 int32
	var se, gv, sf, sg, gw, gx, sh, si, sj, sk, sl, sm, c3, sn, so, sp int32
	var sq, sr, bI, aW, bJ, bK, bL, ss, gy, st, su, sv, sw, sx, c4, sy int32
	var sz, sA, aX, c5, gz, sB, sC, sD, sE, sF, sG, sH, c6, sI, sJ, bM int32
	var gA, sK, gB, gC, sL, sM, sN, sO, c7, sP, gD, sQ, sR, gE, gF, sS int32
	var sT, sU, sV, sW, sX, c8, sY, sZ, s0, s1, s2, bN, aY, bO, bP, bQ int32
	var s3, gG, s4, s5, s6, s7, s8, c9, s9, ta, tb, aZ, da, gH, tc, td int32
	var te, tf, tg, th, ti, db, tj, tk, bR, gI, tl, gJ, gK, tm, tn, to int32
	var tp, dc, tq, gL, tr, ts, gM, gN, tt, tu, tv, tw, tx, ty, dd, tz int32
	var tA, tB, tC, tD, bS, a0, bT, bU, bV, tE, gO, tF, tG, tH, tI, tJ int32
	var de, tK, tL, tM, a1, df, gP, tN, tO, tP, tQ, tR, tS, tT, dg, tU int32
	var tV, bW, gQ, tW, gR, gS, tX, tY, tZ, t0, dh, t1, gT, t2, t3, gU int32
	var gV, t4, t5, t6, t7, t8, t9, di, ua, ub, uc, ud, ue, gW, dj, gX int32
	var gY, gZ, uf, g0, ug, uh, ui, uj, uk, dk, ul, um, un, a2, dl, g1 int32
	var uo, up, uq, ur, us, ut, uu, dm, uv, uw, bX, g2, ux, g3, g4, uy int32
	var uz, uA, uB, dn, uC, g5, uD, uE, g6, g7, uF, uG, uH, uI, uJ, uK int32
	var do, uL, uM, uN, uO, uP, e, f, g, h, i, j, uQ, uR, uS, uT int32
	var uU, uV, at, uW, uX, uY int32
	_ = rd
	a3 = 0
	g8 = m.G1
	if g8 == 2 {
		goto Z
	}
	a4 = l0
	y = l1
	l = l2
	dp = a3
	dq = a3
	dr = a3
aa:
	hj = m.G1
	if hj == 2 {
		goto ab
	}
	d = a3
ac:
	hq = m.G1
	if hq == 0 {
		goto ad
	}
	J = dp
	n = dq
	o = dr
ae:
	ht = m.G1
	if ht == 0 {
		goto af
	}
	ad = a4
ag:
	hu = m.G1
	if hu == 0 {
		goto ah
	}
	bY = ad
ai:
	hw = m.G1
	du = 0
	if base.B2i32(hw == du)|base.B2i32(d == du) != 0 {
		goto aj
	}
	dF = J
ak:
	au = bY
	z = dF
k:
	h3 = m.G1
	if h3 == 0 {
		goto al
	}
	b2 = au
	a5 = y
am:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(d == 1) != 0 {
		goto an
	}
ao:
	h6 = m.G1
	if h6 == 0 {
		goto ap
	}
	a6 = b2
	A = a5
	dH = z
aq:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	a7 = dH
as:
	h9 = m.G1
	if h9 == 0 {
		goto at
	}
	O = a6
	ae = a7
au:
	ia = m.G1
	if ia == 0 {
		goto av
	}
	b3 = ae
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
	dV = O
ay:
	B = dV
	Q = b3
l:
	iK = m.G1
	if iK == 0 {
		goto az
	}
	a8 = A
	b7 = l
aA:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 3) != 0 {
		goto aB
	}
aC:
	iN = m.G1
	if iN == 0 {
		goto aD
	}
	a9 = B
	C = a8
	p = b7
	dW = Q
aE:
	iO = m.G1
	if iO == 0 {
		goto aF
	}
	K = dW
	q = o
aG:
	iQ = m.G1
	if iQ == 0 {
		goto aH
	}
	af = a9
aI:
	iR = m.G1
	if iR == 0 {
		goto aJ
	}
	b8 = af
aK:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 4) != 0 {
		goto aL
	}
	d9 = K
aM:
	ax = b8
	D = d9
m:
	jq = m.G1
	if jq == 0 {
		goto aN
	}
	cc = ax
	ba = C
aO:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 5) != 0 {
		goto aP
	}
aQ:
	jt = m.G1
	if jt == 0 {
		goto aR
	}
	bb = cc
	E = ba
	ea = D
aS:
	ju = m.G1
	if ju == 0 {
		goto aT
	}
	bc = ea
aU:
	jw = m.G1
	if jw == 0 {
		goto aV
	}
	S = bb
	ag = bc
aW:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	cd = ag
aY:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(d == 6) != 0 {
		goto aZ
	}
	eo = S
a0:
	F = eo
	U = cd
n:
	j6 = m.G1
	if j6 == 0 {
		goto a1
	}
	bd = E
	ch = p
a2:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(d == 7) != 0 {
		goto a3
	}
a4:
	j9 = m.G1
	if j9 == 0 {
		goto a5
	}
	be = F
	G = bd
	c = ch
	ep = U
a6:
	ka = m.G1
	if ka == 0 {
		goto a7
	}
	L = ep
	x = q
a8:
	kc = m.G1
	if kc == 0 {
		goto a9
	}
	ah = be
ba:
	kd = m.G1
	if kd == 0 {
		goto bb
	}
	ci = ah
bc:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 8) != 0 {
		goto bd
	}
	eC = L
be:
	aA = ci
	H = eC
o:
	kM = m.G1
	if kM == 0 {
		goto bf
	}
	cm = aA
	bf = G
bg:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(d == 9) != 0 {
		goto bh
	}
bi:
	kP = m.G1
	if kP == 0 {
		goto bj
	}
	k = cm
	aC = bf
	eD = H
bk:
	kQ = m.G1
	if kQ == 0 {
		goto bl
	}
	aD = eD
bm:
	kS = m.G1
	if aD != 0 {
		goto bn
	}
	eE = 1
bo:
	if eE != 0 {
		goto bp
	}
	X = aC
bq:
	l7 = m.G1
	if l7 == 0 {
		goto br
	}
	Y = aD
bs:
	mb = m.G1
	if Y != 0 {
		goto bt
	}
	e0 = 1
bu:
	if e0 != 0 {
		goto bv
	}
	r = X
bw:
	nn = m.G1
	if nn == 0 {
		goto bx
	}
	aG = Y
	I = x
by:
	nu = m.G1
	if nu == 0 {
		goto bz
	}
	aH = k
bA:
	nv = m.G1
	if aH != 0 {
		goto bB
	}
	fo = 1
bC:
	if fo != 0 {
		goto bD
	}
	aK = aG
bE:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d == 15) != 0 {
		goto bF
	}
bG:
	oM = m.G1
	if oM != 0 {
		goto bH
	}
	aL = n + 20
bI:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 16) != 0 {
		goto bJ
	}
bK:
	pg = m.G1
	if pg == 0 {
		goto bL
	}
	bn = aL
	fN = aK
bM:
	ph = m.G1
	if ph == 0 {
		goto bN
	}
	ab = fN
bO:
	pj = m.G1
	if pj == 0 {
		goto bP
	}
	ao = bn
bQ:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(d == 17) != 0 {
		goto bR
	}
	bq = r
bS:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(d == 18) != 0 {
		goto bT
	}
bU:
	qm = m.G1
	if qm == 0 {
		goto bV
	}
	aM = ao
	f2 = bq
bW:
	qn = m.G1
	if qn == 0 {
		goto bX
	}
	aN = f2
bY:
	qp = m.G1
	if aN != 0 {
		goto bZ
	}
	f3 = 1
b0:
	if f3 != 0 {
		goto b1
	}
	bx = aN
b2:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(d == 20) != 0 {
		goto b3
	}
b4:
	s = aM
	t = bx
	u = c
	v = ab
	w = I
b:
	rf = m.G1
	if rf == 0 {
		goto b5
	}
	by = s
	aS = t
	bz = u
	bA = v
	bB = w
p:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(d == 21) != 0 {
		goto b6
	}
b7:
	rQ = m.G1
	if rQ == 0 {
		goto b8
	}
	bD = by
	aU = aS
	bE = bz
	bF = bA
	bG = bB
q:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(d == 22) != 0 {
		goto b9
	}
ca:
	sr = m.G1
	if sr == 0 {
		goto cb
	}
	bI = bD
	aW = aU
	bJ = bE
	bK = bF
	bL = bG
r:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(d == 23) != 0 {
		goto cc
	}
cd:
	s2 = m.G1
	if s2 == 0 {
		goto ce
	}
	bN = bI
	aY = aW
	bO = bJ
	bP = bK
	bQ = bL
s:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(d == 24) != 0 {
		goto cf
	}
cg:
	tD = m.G1
	if tD == 0 {
		goto ch
	}
	bS = bN
	a0 = aY
	bT = bO
	bU = bP
	bV = bQ
t:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(d == 25) != 0 {
		goto ci
	}
cj:
	ue = m.G1
	if ue == 0 {
		goto ck
	}
	gW = bS
	dj = a0
	gX = bT
	gY = bU
	gZ = bV
cl:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(d == 26) != 0 {
		goto cm
	}
cn:
	uP = m.G1
	if uP == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 24
	hc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	he = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a4 = hd
	y = hi
	l = he
	dp = hf
	dq = hg
	dr = hh
	goto aa
a:
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = j
	uS = m.G2
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = uU + 4
	uV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = i
	uW = m.G2
	uX = m.G2
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	*(*int32)(unsafe.Add(a, uint32(uW))) = uY + 24
	m.StepsLeft = b
	return 0
ab:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	d = hp
	goto ac
ad:
	hr = *(*int32)(unsafe.Add(a, uint32(l)))
	hs = *(*int32)(unsafe.Add(a, _consts[3]))
	J = 0
	n = hr
	o = base.B2i32(hs != a4)
	goto ae
af:
	if o != 0 {
		a6 = a4
		A = y
		dH = J
		goto aq
	}
	ad = base.B2i32(y&-3 == 0)
	goto ag
ah:
	if ad != 0 {
		au = ad
		z = J
		goto k
	}
	if y&3 != 0 {
		by = ad
		aS = y
		bz = l
		bA = J
		bB = o
		goto p
	}
	hv = *(*int32)(unsafe.Add(a, uint32(y)))
	if hv&31 != 5 {
		by = ad
		aS = y
		bz = l
		bA = J
		bB = o
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dt = base.B2i32(ds == 0)
	if ds == 0 {
		au = dt
		z = J
		goto k
	}
	bY = dt
	goto ai
aj:
	dv = 0
	hx = m.G1
	if hx == 2 {
		goto cp
	}
	N = y
	dx = dv
cq:
	hE = m.G1
	if hE == 2 {
		goto cr
	}
	dy = dv
cs:
	hL = m.G1
	if hL == 0 {
		goto ct
	}
	bZ = dx
cu:
	hN = m.G1
	if hN == 0 {
		goto cv
	}
	b0 = bZ
cw:
	hP = m.G1
	dz = 0
	if base.B2i32(hP == dz)|base.B2i32(dy == dz) != 0 {
		goto cx
	}
	dB = N
cy:
	dC = dB
cz:
	hS = m.G1
	if hS == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h2 = m.G1
	if h2 == 1 {
		e = bY
		f = y
		g = l
		h = J
		i = o
		j = 0
		goto a
	}
	dF = dE
	goto ak
cp:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 8
	hB = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(dw)))
	hD = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	N = hC
	dx = hD
	goto cq
cB:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = N
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = b0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	dE = 0
	goto u
cr:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	dy = hK
	goto cs
ct:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	bZ = base.B2i32(hM&18432 == 2048)
	goto cu
cv:
	if bZ != 0 {
		dC = N
		goto cz
	}
	m.StepsLeft = b - 1
	hO = Fn7626(m, N)
	a = m.M
	b = m.StepsLeft
	b0 = hO
	goto cw
cx:
	dA = 1
	m.StepsLeft = b - 1
	hQ = Fn9531(m, b0, N, dA)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dA {
		goto cB
	}
	dB = hQ
	goto cy
cA:
	dE = dC
	goto u
al:
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if av&-3 == 0 {
		s = au
		t = av
		u = l
		v = z
		w = o
		goto b
	}
	if z == 0 {
		s = au
		t = av
		u = l
		v = z
		w = o
		goto b
	}
	b1 = z & 3
	if b1 != 0 {
		s = b1
		t = av
		u = l
		v = z
		w = o
		goto b
	}
	b2 = b1
	a5 = av
	goto am
an:
	m.StepsLeft = b - 1
	Fn5653(m, a5, z)
	a = m.M
	b = m.StepsLeft
	dG = 1
	h5 = m.G1
	if h5 == dG {
		e = b2
		f = a5
		g = l
		h = z
		i = o
		j = dG
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b
	return 0
ar:
	h8 = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = base.B2i32(h8 != a6)
	goto as
at:
	if a7 != 0 {
		a9 = a6
		C = A
		p = l
		dW = a7
		goto aE
	}
	dI = 0
	O = dI
	ae = base.B2i32(A&-3 == dI)
	goto au
av:
	if ae != 0 {
		B = O
		Q = ae
		goto l
	}
	if A&3 != 0 {
		bD = O
		aU = A
		bE = l
		bF = ae
		bG = o
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if ib&31 != 5 {
		bD = O
		aU = A
		bE = l
		bF = ae
		bG = o
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = base.B2i32(dJ == 0)
	if dJ == 0 {
		B = O
		Q = dK
		goto l
	}
	b3 = dK
	goto aw
ax:
	dL = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	P = A
	dN = dL
cD:
	il = m.G1
	if il == 2 {
		goto cE
	}
	dO = dL
cF:
	is = m.G1
	if is == 0 {
		goto cG
	}
	b4 = dN
cH:
	iu = m.G1
	if iu == 0 {
		goto cI
	}
	b5 = b4
cJ:
	iw = m.G1
	dP = 0
	if base.B2i32(iw == dP)|base.B2i32(dO == dP) != 0 {
		goto cK
	}
	dR = P
cL:
	dS = dR
cM:
	iz = m.G1
	if iz == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iJ = m.G1
	if iJ == 1 {
		e = O
		f = A
		g = l
		h = b3
		i = o
		j = 2
		goto a
	}
	dV = dU
	goto ay
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(dM)))
	ik = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	P = ij
	dN = ik
	goto cD
cO:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = P
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = b5
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 8
	dU = 0
	goto v
cE:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	dO = ir
	goto cF
cG:
	it = *(*int32)(unsafe.Add(a, uint32(P)))
	b4 = base.B2i32(it&18432 == 2048)
	goto cH
cI:
	if b4 != 0 {
		dS = P
		goto cM
	}
	m.StepsLeft = b - 1
	iv = Fn7626(m, P)
	a = m.M
	b = m.StepsLeft
	b5 = iv
	goto cJ
cK:
	dQ = 1
	m.StepsLeft = b - 1
	ix = Fn9531(m, b5, P, dQ)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == dQ {
		goto cO
	}
	dR = ix
	goto cL
cN:
	dU = dS
	goto v
az:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	if aw&-3 == 0 {
		s = B
		t = aw
		u = l
		v = Q
		w = o
		goto b
	}
	if B == 0 {
		s = B
		t = aw
		u = l
		v = Q
		w = o
		goto b
	}
	b6 = B & 3
	if b6 != 0 {
		s = B
		t = aw
		u = b6
		v = Q
		w = o
		goto b
	}
	a8 = aw
	b7 = b6
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5653(m, a8, B)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		e = B
		f = a8
		g = b7
		h = Q
		i = o
		j = 3
		goto a
	}
	goto aC
aD:
	m.StepsLeft = b
	return 0
aF:
	iP = *(*int32)(unsafe.Add(a, _consts[5]))
	K = 0
	q = base.B2i32(iP != a9)
	goto aG
aH:
	if q != 0 {
		bb = a9
		E = C
		ea = K
		goto aS
	}
	af = base.B2i32(C&-3 == 0)
	goto aI
aJ:
	if af != 0 {
		ax = af
		D = K
		goto m
	}
	if C&3 != 0 {
		bI = af
		aW = C
		bJ = p
		bK = K
		bL = q
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(C)))
	if iS&31 != 5 {
		bI = af
		aW = C
		bJ = p
		bK = K
		bL = q
		goto r
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dY = base.B2i32(dX == 0)
	if dX == 0 {
		ax = dY
		D = K
		goto m
	}
	b8 = dY
	goto aK
aL:
	dZ = 0
	iU = m.G1
	if iU == 2 {
		goto cP
	}
	R = C
	d1 = dZ
cQ:
	i1 = m.G1
	if i1 == 2 {
		goto cR
	}
	d2 = dZ
cS:
	i8 = m.G1
	if i8 == 0 {
		goto cT
	}
	b9 = d1
cU:
	ja = m.G1
	if ja == 0 {
		goto cV
	}
	ca = b9
cW:
	jc = m.G1
	d3 = 0
	if base.B2i32(jc == d3)|base.B2i32(d2 == d3) != 0 {
		goto cX
	}
	d5 = R
cY:
	d6 = d5
cZ:
	jf = m.G1
	if jf == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jp = m.G1
	if jp == 1 {
		e = b8
		f = C
		g = p
		h = K
		i = q
		j = 4
		goto a
	}
	d9 = d8
	goto aM
cP:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 8
	iY = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(d0)))
	i0 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	R = iZ
	d1 = i0
	goto cQ
c1:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = R
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = ca
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 8
	d8 = 0
	goto w
cR:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	d2 = i7
	goto cS
cT:
	i9 = *(*int32)(unsafe.Add(a, uint32(R)))
	b9 = base.B2i32(i9&18432 == 2048)
	goto cU
cV:
	if b9 != 0 {
		d6 = R
		goto cZ
	}
	m.StepsLeft = b - 1
	jb = Fn7626(m, R)
	a = m.M
	b = m.StepsLeft
	ca = jb
	goto cW
cX:
	d4 = 1
	m.StepsLeft = b - 1
	jd = Fn9531(m, ca, R, d4)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == d4 {
		goto c1
	}
	d5 = jd
	goto cY
c0:
	d8 = d6
	goto w
aN:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	if ay&-3 == 0 {
		s = ax
		t = ay
		u = p
		v = D
		w = q
		goto b
	}
	if D == 0 {
		s = ax
		t = ay
		u = p
		v = D
		w = q
		goto b
	}
	cb = D & 3
	if cb != 0 {
		s = cb
		t = ay
		u = p
		v = D
		w = q
		goto b
	}
	cc = cb
	ba = ay
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5653(m, ba, D)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		e = cc
		f = ba
		g = p
		h = D
		i = q
		j = 5
		goto a
	}
	goto aQ
aR:
	m.StepsLeft = b
	return 0
aT:
	jv = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = base.B2i32(jv != bb)
	goto aU
aV:
	if bc != 0 {
		be = bb
		G = E
		c = p
		ep = bc
		goto a6
	}
	eb = 0
	S = eb
	ag = base.B2i32(E&-3 == eb)
	goto aW
aX:
	if ag != 0 {
		F = S
		U = ag
		goto n
	}
	if E&3 != 0 {
		bN = S
		aY = E
		bO = p
		bP = ag
		bQ = q
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(E)))
	if jy&31 != 5 {
		bN = S
		aY = E
		bO = p
		bP = ag
		bQ = q
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ed = base.B2i32(ec == 0)
	if ec == 0 {
		F = S
		U = ed
		goto n
	}
	cd = ed
	goto aY
aZ:
	ee = 0
	jA = m.G1
	if jA == 2 {
		goto c2
	}
	T = E
	eg = ee
c3:
	jH = m.G1
	if jH == 2 {
		goto c4
	}
	eh = ee
c5:
	jO = m.G1
	if jO == 0 {
		goto c6
	}
	ce = eg
c7:
	jQ = m.G1
	if jQ == 0 {
		goto c8
	}
	cf = ce
c9:
	jS = m.G1
	ei = 0
	if base.B2i32(jS == ei)|base.B2i32(eh == ei) != 0 {
		goto da
	}
	ek = T
db:
	el = ek
dc:
	jV = m.G1
	if jV == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j5 = m.G1
	if j5 == 1 {
		e = S
		f = E
		g = p
		h = cd
		i = q
		j = 6
		goto a
	}
	eo = en
	goto a0
c2:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(ef)))
	jG = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	T = jF
	eg = jG
	goto c3
de:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(em))) = T
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = cf
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 8
	en = 0
	goto x
c4:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	eh = jN
	goto c5
c6:
	jP = *(*int32)(unsafe.Add(a, uint32(T)))
	ce = base.B2i32(jP&18432 == 2048)
	goto c7
c8:
	if ce != 0 {
		el = T
		goto dc
	}
	m.StepsLeft = b - 1
	jR = Fn7626(m, T)
	a = m.M
	b = m.StepsLeft
	cf = jR
	goto c9
da:
	ej = 1
	m.StepsLeft = b - 1
	jT = Fn9531(m, cf, T, ej)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == ej {
		goto de
	}
	ek = jT
	goto db
dd:
	en = el
	goto x
a1:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	if az&-3 == 0 {
		s = F
		t = az
		u = p
		v = U
		w = q
		goto b
	}
	if F == 0 {
		s = F
		t = az
		u = p
		v = U
		w = q
		goto b
	}
	cg = F & 3
	if cg != 0 {
		s = F
		t = az
		u = cg
		v = U
		w = q
		goto b
	}
	bd = az
	ch = cg
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5653(m, bd, F)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		e = F
		f = bd
		g = ch
		h = U
		i = q
		j = 7
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b
	return 0
a7:
	kb = *(*int32)(unsafe.Add(a, _consts[7]))
	L = 0
	x = base.B2i32(kb != be)
	goto a8
a9:
	if x != 0 {
		k = be
		aC = G
		eD = L
		goto bk
	}
	ah = base.B2i32(G&-3 == 0)
	goto ba
bb:
	if ah != 0 {
		aA = ah
		H = L
		goto o
	}
	if G&3 != 0 {
		bS = ah
		a0 = G
		bT = c
		bU = L
		bV = x
		goto t
	}
	ke = *(*int32)(unsafe.Add(a, uint32(G)))
	if ke&31 != 5 {
		bS = ah
		a0 = G
		bT = c
		bU = L
		bV = x
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	er = base.B2i32(eq == 0)
	if eq == 0 {
		aA = er
		H = L
		goto o
	}
	ci = er
	goto bc
bd:
	es = 0
	kg = m.G1
	if kg == 2 {
		goto df
	}
	V = G
	eu = es
dg:
	kn = m.G1
	if kn == 2 {
		goto dh
	}
	ev = es
di:
	ku = m.G1
	if ku == 0 {
		goto dj
	}
	cj = eu
dk:
	kw = m.G1
	if kw == 0 {
		goto dl
	}
	ck = cj
dm:
	ky = m.G1
	ew = 0
	if base.B2i32(ky == ew)|base.B2i32(ev == ew) != 0 {
		goto dn
	}
	ey = V
do:
	ez = ey
dp:
	kB = m.G1
	if kB == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kL = m.G1
	if kL == 1 {
		e = ci
		f = G
		g = c
		h = L
		i = x
		j = 8
		goto a
	}
	eC = eB
	goto be
df:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 8
	kk = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(et)))
	km = *(*int32)(unsafe.Add(a, uint32(et)+4))
	V = kl
	eu = km
	goto dg
dr:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = V
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ck
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	eB = 0
	goto y
dh:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ev = kt
	goto di
dj:
	kv = *(*int32)(unsafe.Add(a, uint32(V)))
	cj = base.B2i32(kv&18432 == 2048)
	goto dk
dl:
	if cj != 0 {
		ez = V
		goto dp
	}
	m.StepsLeft = b - 1
	kx = Fn7626(m, V)
	a = m.M
	b = m.StepsLeft
	ck = kx
	goto dm
dn:
	ex = 1
	m.StepsLeft = b - 1
	kz = Fn9531(m, ck, V, ex)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == ex {
		goto dr
	}
	ey = kz
	goto do
dq:
	eB = ez
	goto y
bf:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
	if aB&-3 == 0 {
		s = aA
		t = aB
		u = c
		v = H
		w = x
		goto b
	}
	if H == 0 {
		s = aA
		t = aB
		u = c
		v = H
		w = x
		goto b
	}
	cl = H & 3
	if cl != 0 {
		s = cl
		t = aB
		u = c
		v = H
		w = x
		goto b
	}
	cm = cl
	bf = aB
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5653(m, bf, H)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		e = cm
		f = bf
		g = c
		h = H
		i = x
		j = 9
		goto a
	}
	goto bi
bj:
	m.StepsLeft = b
	return 0
bl:
	kR = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = base.B2i32(kR != k)
	goto bm
bn:
	eE = kS
	goto bo
bp:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 10) != 0 {
		goto ds
	}
	bh = aC
dt:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 11) != 0 {
		goto du
	}
dv:
	l6 = m.G1
	if l6 == 0 {
		goto dw
	}
	X = bh
	goto bq
ds:
	cn = 0
	kU = m.G1
	if kU == 2 {
		goto dx
	}
	W = aC
	eG = cn
dy:
	k1 = m.G1
	if k1 == 2 {
		goto dz
	}
	co = cn
dA:
	k8 = m.G1
	if k8 == 0 {
		goto dB
	}
	ai = eG
	cp = cn
dC:
	la = m.G1
	if la != 0 {
		goto dD
	}
	if cp == 0 {
		goto dE
	}
	eI = base.B2i32(W&1 == 0)
dF:
	lb = m.G1
	if eI|lb == 0 {
		goto dG
	}
	lc = m.G1
	eJ = 0
	if base.B2i32(lc == eJ)|base.B2i32(co == eJ) != 0 {
		goto dH
	}
	eK = W
dI:
	aE = eK
dJ:
	lf = m.G1
	if lf == 0 {
		goto dK
	}
	bg = aE
dL:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(co == 1) != 0 {
		goto dM
	}
dN:
	lj = m.G1
	if lj == 0 {
		goto dO
	}
	cq = bg
z:
	lk = m.G1
	if lk == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lu = m.G1
	if lu == 1 {
		e = k
		f = aC
		g = c
		h = aD
		i = x
		j = 10
		goto a
	}
	bh = eP
	goto dt
dx:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 8
	kY = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(eF)))
	k0 = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	W = kZ
	eG = k0
	goto dy
B:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = eN
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eM
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = ai
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 8
	eP = 0
	goto A
dz:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	co = k7
	goto dA
dB:
	k9 = m.G0
	eH = k9 - 16
	m.G0 = eH
	ai = eH
	cp = W & -3
	goto dC
dD:
	eI = cp
	goto dF
dE:
	cq = 0
	goto z
dG:
	aE = W >> 1
	goto dJ
dH:
	m.StepsLeft = b - 1
	ld = Fn7454(m, W)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		eM = W
		eN = 0
		goto B
	}
	eK = ld
	goto dI
dK:
	if 0 <= aE {
		cq = aE
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 25249125
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aE
	lg = *(*int32)(unsafe.Add(a, _consts[9]))
	bg = lg
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn5083(m, bg, 25360512, ai)
	a = m.M
	b = m.StepsLeft
	eL = 1
	li = m.G1
	if li == eL {
		eM = bg
		eN = eL
		goto B
	}
	goto dN
dO:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.G0 = ai + 16
	eP = cq
	goto A
du:
	eQ = 0
	lw = m.G1
	if lw == 2 {
		goto dQ
	}
	cr = c
dR:
	lD = m.G1
	if lD == 2 {
		goto dS
	}
	cs = eQ
dT:
	lK = m.G1
	if lK == 0 {
		goto dU
	}
	aj = cr
	eS = eQ
dV:
	lL = m.G1
	if lL == 0 {
		goto dW
	}
dX:
	lM = m.G1
	eU = 0
	if base.B2i32(lM == eU)|base.B2i32(cs == eU) != 0 {
		goto dY
	}
e:
	lO = m.G1
	if lO == 0 {
		goto C
	}
D:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(cs == 1) != 0 {
		goto dZ
	}
d0:
	lR = m.G1
	if lR == 0 {
		goto d1
	}
C:
	l5 = m.G1
	if l5 == 1 {
		e = k
		f = bh
		g = c
		h = aD
		i = x
		j = 11
		goto a
	}
	goto dv
dQ:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	cr = lC
	goto dR
E:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = eW
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	eX = 4
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + eX
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = aj
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + eX
	goto C
dS:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	cs = lJ
	goto dT
dU:
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aj = eR
	eS = base.B2i32(eR&-3 == 0)
	goto dV
dW:
	if eS != 0 {
		goto e
	}
	if aj&3 != 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if eT&2048 != 0 {
		goto D
	}
	if eT&16415 != 16389 {
		goto e
	}
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn9568(m, aj)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		eW = 0
		goto E
	}
	goto e
dZ:
	m.StepsLeft = b - 1
	Fn5227(m, aj)
	a = m.M
	b = m.StepsLeft
	eV = 1
	lQ = m.G1
	if lQ == eV {
		eW = eV
		goto E
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bh
	m.StepsLeft = b
	return 0
br:
	l8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if k == l8 {
		goto d2
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if k == l9 {
		goto d3
	}
	ma = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = base.B2i32(ma != k)
	goto bs
d2:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+37)) = uint8(base.B2i32(X&-3 != eY))
	m.StepsLeft = b
	return eY
d3:
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+38)) = uint8(base.B2i32(X&-3 != eZ))
	m.StepsLeft = b
	return eZ
bt:
	e0 = mb
	goto bu
bv:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 12) != 0 {
		goto d4
	}
	bj = X
d5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 13) != 0 {
		goto d6
	}
d7:
	nm = m.G1
	if nm == 0 {
		goto d8
	}
	r = bj
	goto bw
d4:
	ct = 0
	md = m.G1
	if md == 2 {
		goto d9
	}
	Z = X
	e2 = ct
ea:
	mk = m.G1
	if mk == 2 {
		goto eb
	}
	cu = ct
ec:
	mr = m.G1
	if mr == 0 {
		goto ed
	}
	ak = e2
	cv = ct
ee:
	mt = m.G1
	if mt != 0 {
		goto ef
	}
	if cv == 0 {
		goto eg
	}
	e4 = base.B2i32(Z&1 == 0)
eh:
	mu = m.G1
	if e4|mu == 0 {
		goto ei
	}
	mv = m.G1
	e5 = 0
	if base.B2i32(mv == e5)|base.B2i32(cu == e5) != 0 {
		goto ej
	}
	e6 = Z
ek:
	aF = e6
el:
	my = m.G1
	if my == 0 {
		goto em
	}
	bi = aF
en:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(cu == 1) != 0 {
		goto eo
	}
ep:
	mC = m.G1
	if mC == 0 {
		goto eq
	}
	cw = bi
F:
	mD = m.G1
	if mD == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	mN = m.G1
	if mN == 1 {
		e = k
		f = X
		g = c
		h = Y
		i = x
		j = 12
		goto a
	}
	bj = fb
	goto d5
d9:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 8
	mh = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(e1)))
	mj = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	Z = mi
	e2 = mj
	goto ea
H:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = e9
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = e8
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = ak
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 8
	fb = 0
	goto G
eb:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	cu = mq
	goto ec
ed:
	ms = m.G0
	e3 = ms - 16
	m.G0 = e3
	ak = e3
	cv = Z & -3
	goto ee
ef:
	e4 = cv
	goto eh
eg:
	cw = 0
	goto F
ei:
	aF = Z >> 1
	goto el
ej:
	m.StepsLeft = b - 1
	mw = Fn7454(m, Z)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e8 = Z
		e9 = 0
		goto H
	}
	e6 = mw
	goto ek
em:
	if 0 <= aF {
		cw = aF
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 25246124
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aF
	mz = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = mz
	goto en
eo:
	m.StepsLeft = b - 1
	Fn5083(m, bi, 25360512, ak)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	mB = m.G1
	if mB == e7 {
		e8 = bi
		e9 = e7
		goto H
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	m.G0 = ak + 16
	fb = cw
	goto G
d6:
	fc = 0
	mP = m.G1
	if mP == 2 {
		goto es
	}
	cx = c
et:
	mW = m.G1
	if mW == 2 {
		goto eu
	}
	cy = fc
ev:
	m3 = m.G1
	if m3 == 0 {
		goto ew
	}
	al = cx
	fe = fc
ex:
	m4 = m.G1
	if m4 == 0 {
		goto ey
	}
ez:
	m5 = m.G1
	fg = 0
	if base.B2i32(m5 == fg)|base.B2i32(cy == fg) != 0 {
		goto eA
	}
f:
	m7 = m.G1
	if m7 == 0 {
		goto I
	}
J:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(cy == 1) != 0 {
		goto eB
	}
eC:
	na = m.G1
	if na == 0 {
		goto eD
	}
I:
	nl = m.G1
	if nl == 1 {
		e = k
		f = bj
		g = c
		h = Y
		i = x
		j = 13
		goto a
	}
	goto d7
es:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 4
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	cx = mV
	goto et
K:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = fi
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	fj = 4
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + fj
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = al
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + fj
	goto I
eu:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	cy = m2
	goto ev
ew:
	fd = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	al = fd
	fe = base.B2i32(fd&-3 == 0)
	goto ex
ey:
	if fe != 0 {
		goto f
	}
	if al&3 != 0 {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if ff&2048 != 0 {
		goto J
	}
	if ff&16415 != 16389 {
		goto f
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn9568(m, al)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		fi = 0
		goto K
	}
	goto f
eB:
	m.StepsLeft = b - 1
	Fn5227(m, al)
	a = m.M
	b = m.StepsLeft
	fh = 1
	m9 = m.G1
	if m9 == fh {
		fi = fh
		goto K
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bj
	m.StepsLeft = b
	return 0
bx:
	no = *(*int32)(unsafe.Add(a, _consts[13]))
	if k == no {
		goto eE
	}
	np = *(*int32)(unsafe.Add(a, _consts[14]))
	if k == np {
		goto eF
	}
	nq = *(*int32)(unsafe.Add(a, _consts[15]))
	if k == nq {
		goto eG
	}
	nr = *(*int32)(unsafe.Add(a, _consts[16]))
	if k == nr {
		goto eH
	}
	ns = *(*int32)(unsafe.Add(a, _consts[17]))
	if k == ns {
		goto eI
	}
	nt = *(*int32)(unsafe.Add(a, _consts[18]))
	aG = 0
	I = base.B2i32(nt != k)
	goto by
eE:
	if r&1 == 0 {
		gW = k
		dj = r
		gX = c
		gY = Y
		gZ = x
		goto cl
	}
	cz = r >> 1
	if cz <= 0 {
		s = k
		t = cz
		u = c
		v = Y
		w = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cz
	m.StepsLeft = b
	return 0
eF:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+39)) = uint8(base.B2i32(r&-3 != fk))
	m.StepsLeft = b
	return fk
eG:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+40)) = uint8(base.B2i32(r&-3 != fl))
	m.StepsLeft = b
	return fl
eH:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(base.B2i32(r&-3 != fm))
	m.StepsLeft = b
	return fm
eI:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+41)) = uint8(base.B2i32(r&-3 != fn))
	m.StepsLeft = b
	return fn
bz:
	if I != 0 {
		bn = k
		fN = aG
		goto bM
	}
	aH = base.B2i32(r&-3 == 0)
	goto bA
bB:
	fo = nv
	goto bC
bD:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(d == 14) != 0 {
		goto eJ
	}
	fy = aG
eK:
	aK = fy
	goto bE
eJ:
	fp = 0
	nx = m.G1
	if nx == 2 {
		goto eL
	}
	aa = r
	fr = fp
eM:
	nE = m.G1
	if nE == 2 {
		goto eN
	}
	bk = fp
eO:
	nL = m.G1
	if nL == 0 {
		goto eP
	}
	cA = fr
eQ:
	nN = m.G1
	if nN == 0 {
		goto eR
	}
	aI = cA
eS:
	nP = m.G1
	if aI != 0 {
		goto eT
	}
	fs = 1
eU:
	if fs != 0 {
		goto eV
	}
	bl = aI
eW:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(bk == 1) != 0 {
		goto eX
	}
	aJ = aa
eY:
	nX = m.G1
	if nX == 0 {
		goto eZ
	}
	bm = aJ
e0:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(bk == 2) != 0 {
		goto e1
	}
e2:
	n2 = m.G1
	if n2 == 0 {
		goto e3
	}
	cC = bm
L:
	n3 = m.G1
	if n3 == 0 {
		goto e4
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	od = m.G1
	if od == 1 {
		e = aH
		f = r
		g = c
		h = aG
		i = I
		j = 14
		goto a
	}
	fy = fx
	goto eK
eL:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 8
	nB = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(fq)))
	nD = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	aa = nC
	fr = nD
	goto eM
g:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = cF
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cD
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = cE
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 8
	fx = 0
	goto M
eN:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	bk = nK
	goto eO
eP:
	m.StepsLeft = b - 1
	nM = Fn8086(m, aa)
	a = m.M
	b = m.StepsLeft
	cA = nM
	goto eQ
eR:
	if cA != 0 {
		cC = aa
		goto L
	}
	nO = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = nO
	goto eS
eT:
	fs = nP
	goto eU
eV:
	nQ = m.G1
	ft = 0
	if base.B2i32(nQ == ft)|base.B2i32(bk == ft) != 0 {
		goto e5
	}
	cB = aI
e6:
	nT = m.G1
	if nT == 0 {
		goto e7
	}
e8:
	bl = cB
	goto eW
e5:
	m.StepsLeft = b - 1
	nR = Fn9997(m, 25297716, 7)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		cD = aa
		cE = aI
		cF = 0
		goto g
	}
	cB = nR
	goto e6
e7:
	*(*int32)(unsafe.Add(a, _consts[19])) = cB
	goto e8
eX:
	fu = 0
	m.StepsLeft = b - 1
	nV = Fn11065(m, aa, bl, fu, fu)
	a = m.M
	b = m.StepsLeft
	fv = 1
	nW = m.G1
	if nW == fv {
		cD = aa
		cE = bl
		cF = fv
		goto g
	}
	aJ = nV
	goto eY
eZ:
	if aJ != 10 {
		goto e9
	}
fa:
	nZ = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = nZ
	goto e0
e9:
	m.StepsLeft = b - 1
	nY = Fn8086(m, aJ)
	a = m.M
	b = m.StepsLeft
	if nY != 0 {
		cC = aJ
		goto L
	}
	goto fa
e1:
	m.StepsLeft = b - 1
	Fn5083(m, bm, 25298060, 0)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		cD = bm
		cE = bl
		cF = 2
		goto g
	}
	goto e2
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	fx = cC
	goto M
bF:
	fz = 0
	of = m.G1
	if of == 2 {
		goto fb
	}
	cG = c
fc:
	om = m.G1
	if om == 2 {
		goto fd
	}
	cH = fz
fe:
	ot = m.G1
	if ot == 0 {
		goto ff
	}
	am = cG
	fB = fz
fg:
	ou = m.G1
	if ou == 0 {
		goto fh
	}
fi:
	ov = m.G1
	fD = 0
	if base.B2i32(ov == fD)|base.B2i32(cH == fD) != 0 {
		goto fj
	}
h:
	ox = m.G1
	if ox == 0 {
		goto N
	}
O:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(cH == 1) != 0 {
		goto fk
	}
fl:
	oA = m.G1
	if oA == 0 {
		goto fm
	}
N:
	oL = m.G1
	if oL == 1 {
		e = aH
		f = r
		g = c
		h = aK
		i = I
		j = 15
		goto a
	}
	goto bG
fb:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	cG = ol
	goto fc
P:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = fF
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	fG = 4
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + fG
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = am
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + fG
	goto N
fd:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	cH = os
	goto fe
ff:
	fA = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	am = fA
	fB = base.B2i32(fA&-3 == 0)
	goto fg
fh:
	if fB != 0 {
		goto h
	}
	if am&3 != 0 {
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if fC&2048 != 0 {
		goto O
	}
	if fC&16415 != 16389 {
		goto h
	}
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn9568(m, am)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		fF = 0
		goto P
	}
	goto h
fk:
	m.StepsLeft = b - 1
	Fn5227(m, am)
	a = m.M
	b = m.StepsLeft
	fE = 1
	oz = m.G1
	if oz == fE {
		fF = fE
		goto P
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	aL = aH
	goto bI
bJ:
	oO = m.G1
	if oO == 2 {
		goto fn
	}
	cI = c
	an = aK
fo:
	oV = m.G1
	if oV == 2 {
		goto fp
	}
	fI = 0
fq:
	o2 = m.G1
	if o2 == 0 {
		goto fr
	}
	cJ = cI
	fK = aL
fs:
	o3 = m.G1
	if o3 == 0 {
		goto ft
	}
fu:
	o4 = m.G1
	fL = 0
	if base.B2i32(o4 == fL)|base.B2i32(fI == fL) != 0 {
		goto fv
	}
c:
	pf = m.G1
	if pf == 1 {
		e = aL
		f = r
		g = c
		h = aK
		i = I
		j = 16
		goto a
	}
	goto bK
fn:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 8
	oS = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(fH)))
	oU = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	cI = oT
	an = oU
	goto fo
fw:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cJ
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = an
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 8
	goto c
fp:
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY - 4
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	fI = o1
	goto fq
fr:
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = an
	cJ = fJ
	fK = base.B2i32(fJ&-3 == 0)
	goto fs
ft:
	if fK != 0 {
		goto c
	}
	if an == 0 {
		goto c
	}
	if an&3 != 0 {
		goto c
	}
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn5653(m, cJ, an)
	a = m.M
	b = m.StepsLeft
	o5 = m.G1
	if o5 == 1 {
		goto fw
	}
	goto c
bL:
	m.StepsLeft = b
	return 0
bN:
	pi = *(*int32)(unsafe.Add(a, _consts[21]))
	ab = base.B2i32(pi != bn)
	goto bO
bP:
	if ab != 0 {
		aM = bn
		f2 = r
		goto bW
	}
	ao = n + 44
	goto bQ
bR:
	fO = 0
	pl = m.G1
	if pl == 2 {
		goto fx
	}
	ap = r
fy:
	ps = m.G1
	if ps == 2 {
		goto fz
	}
	fP = fO
fA:
	pz = m.G1
	if pz == 0 {
		goto fB
	}
	fQ = fO
fC:
	pB = m.G1
	if pB == 0 {
		goto fD
	}
	bo = ap
fE:
	pE = m.G1
	fS = 0
	if base.B2i32(pE == fS)|base.B2i32(fP == fS) != 0 {
		goto fF
	}
fG:
	pG = m.G1
	if pG == 0 {
		goto fH
	}
	bp = bo
i:
	pH = m.G1
	if pH == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	pS = m.G1
	if pS == 1 {
		e = ao
		f = r
		g = c
		h = ab
		i = I
		j = 17
		goto a
	}
	bq = fV
	goto bS
fx:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 4
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ap = pr
	goto fy
fJ:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = fT
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	fU = 4
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + fU
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = bo
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + fU
	fV = 0
	goto Q
fz:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	fP = py
	goto fA
fB:
	m.StepsLeft = b - 1
	pA = Fn8086(m, ap)
	a = m.M
	b = m.StepsLeft
	fQ = pA
	goto fC
fD:
	if fQ != 0 {
		bp = ap
		goto i
	}
	if ap == 6 {
		goto fK
	}
	fR = 0
	if ap&-3 == fR {
		bp = fR
		goto i
	}
	pD = *(*int32)(unsafe.Add(a, _consts[20]))
	bo = pD
	goto fE
fK:
	pC = *(*int32)(unsafe.Add(a, _consts[22]))
	bp = pC
	goto i
fF:
	fT = 0
	m.StepsLeft = b - 1
	Fn5083(m, bo, 25298007, fT)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		goto fJ
	}
	goto fG
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	fV = bp
	goto Q
bT:
	pU = m.G1
	if pU == 2 {
		goto fL
	}
	cK = c
	aq = bq
fM:
	p1 = m.G1
	if p1 == 2 {
		goto fN
	}
	fX = 0
fO:
	p8 = m.G1
	if p8 == 0 {
		goto fP
	}
	cL = cK
	fZ = ao
fQ:
	p9 = m.G1
	if p9 == 0 {
		goto fR
	}
fS:
	qa = m.G1
	f0 = 0
	if base.B2i32(qa == f0)|base.B2i32(fX == f0) != 0 {
		goto fT
	}
d:
	ql = m.G1
	if ql == 1 {
		e = ao
		f = bq
		g = c
		h = ab
		i = I
		j = 18
		goto a
	}
	goto bU
fL:
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX - 8
	pY = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	p0 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	cK = pZ
	aq = p0
	goto fM
fU:
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = 0
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg + 4
	qh = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cL
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = aq
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk + 8
	goto d
fN:
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 - 4
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	fX = p7
	goto fO
fP:
	fY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	cL = fY
	fZ = base.B2i32(fY&-3 == 0)
	goto fQ
fR:
	if fZ != 0 {
		goto d
	}
	if aq == 0 {
		goto d
	}
	if aq&3 != 0 {
		goto d
	}
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn5653(m, cL, aq)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		goto fU
	}
	goto d
bV:
	m.StepsLeft = b
	return 0
bX:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = qo
	goto bY
bZ:
	f3 = qp
	goto b0
b1:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(d == 19) != 0 {
		goto fV
	}
	as = aN
fW:
	rb = m.G1
	if rb == 0 {
		goto fX
	}
fY:
	bx = as
	goto b2
fV:
	ar = 0
	qr = m.G1
	if qr == 2 {
		goto fZ
	}
	f4 = ar
	f5 = ar
	f6 = ar
	cM = ar
	br = ar
f0:
	qB = m.G1
	if qB == 2 {
		goto f1
	}
	bs = ar
f2:
	qI = m.G1
	if qI == 0 {
		goto f3
	}
	aP = f4
	bt = f5
	bu = f6
f4:
	qM = m.G1
	if bt != 0 {
		goto f5
	}
	f8 = 1
f6:
	if f8 != 0 {
		goto f7
	}
	bv = aP
f8:
	qR = m.G1
	if qR == 0 {
		goto f9
	}
	bw = bt
ga:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(bs == 1) != 0 {
		goto gb
	}
	aQ = bv
gc:
	qV = m.G1
	if qV == 0 {
		goto gd
	}
	cO = bw
	cP = br
ge:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(bs == 2) != 0 {
		goto gf
	}
	ge = cM
gg:
	qZ = m.G1
	if qZ == 0 {
		goto gh
	}
gi:
	gf = aQ
gj:
	q0 = m.G1
	if q0 == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ra = m.G1
	if ra == 1 {
		e = aM
		f = aN
		g = c
		h = ab
		i = I
		j = 19
		goto a
	}
	as = gg
	goto fW
fZ:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 20
	qv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(aO)))
	qx = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	qz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	qA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f4 = qw
	f5 = qA
	f6 = qx
	cM = qz
	br = qy
	goto f0
j:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = cT
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cM
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 20
	gg = 0
	goto R
f1:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 4
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	bs = qH
	goto f2
f3:
	qJ = m.G0
	f7 = qJ - 16
	m.G0 = f7
	qK = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	qL = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	aP = qK
	bt = base.B2i32(qL == 0)
	bu = f7
	goto f4
f5:
	f8 = qM
	goto f6
f7:
	qN = m.G1
	f9 = 0
	if base.B2i32(qN == f9)|base.B2i32(bs == f9) != 0 {
		goto gl
	}
	cN = aP
gm:
	qQ = m.G1
	if qQ == 0 {
		gf = cN
		goto gj
	}
	bv = cN
	goto f8
gl:
	m.StepsLeft = b - 1
	qO = Fn5649(m, aP, 8199, 24)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		cQ = aP
		cR = bt
		cS = br
		cT = 0
		goto j
	}
	cN = qO
	goto gm
f9:
	m.StepsLeft = b - 1
	ga = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ga
	bw = ga
	goto ga
gb:
	m.StepsLeft = b - 1
	qT = Fn5648(m, bw, bv, 7, 24)
	a = m.M
	b = m.StepsLeft
	gb = 1
	qU = m.G1
	if qU == gb {
		cQ = bv
		cR = bw
		cS = br
		cT = gb
		goto j
	}
	aQ = qT
	goto gc
gd:
	gc = aQ + 20
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = aQ + 12
	*(*int64)(unsafe.Add(a, uint32(gd))) = 0
	cO = gc
	cP = gd
	goto ge
gf:
	m.StepsLeft = b - 1
	qX = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		cQ = aQ
		cR = cO
		cS = cP
		cT = 2
		goto j
	}
	ge = qX
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	*(*int32)(unsafe.Add(a, uint32(cO))) = ge
	goto gi
gk:
	m.G0 = bu + 16
	gg = gf
	goto R
fX:
	if as == 0 {
		goto S
	}
	if as&3 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	goto fY
b3:
	m.StepsLeft = b - 1
	rd = Fn4031(m, bx, aM)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		e = aM
		f = bx
		g = c
		h = ab
		i = I
		j = 20
		goto a
	}
	goto b4
b5:
	m.StepsLeft = b
	return 0
b6:
	gh = 0
	rh = m.G1
	if rh == 2 {
		goto gn
	}
	aT = aS
	cV = 5
	gi = gh
gp:
	rp = m.G1
	if rp == 2 {
		goto gq
	}
	cW = gh
gr:
	rw = m.G1
	rx = m.G1
	if rx != 0 {
		goto gs
	}
	bC = base.B2i32(aT != 10)
gt:
	if bC != 0 {
		goto gu
	}
	gj = 1
gv:
	if gj != 0 {
		goto gw
	}
gx:
	rB = m.G1
	if rB == 0 {
		goto gy
	}
	cX = bC
gz:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(cW == 1) != 0 {
		goto gA
	}
gB:
	rF = m.G1
	if rF == 0 {
		goto gC
	}
gD:
	rP = m.G1
	if rP == 1 {
		e = by
		f = aS
		g = bz
		h = bA
		i = bB
		j = 21
		goto a
	}
	goto b7
gn:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 12
	rl = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(rl)))
	rm = *(*int32)(unsafe.Add(a, uint32(cU)))
	rn = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	aT = rm
	cV = rn
	gi = ro
	goto gp
T:
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = gp
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 4
	rL = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aT
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = gn
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO + 12
	goto gD
gq:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	cW = rv
	goto gr
gs:
	bC = gi
	goto gt
gu:
	gj = rw
	goto gv
gw:
	ry = m.G1
	gk = 0
	if base.B2i32(ry == gk)|base.B2i32(cW == gk) != 0 {
		goto gE
	}
gF:
	rA = m.G1
	if rA == 0 {
		goto gG
	}
	goto gx
gE:
	gl = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, gl)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		gn = bC
		gp = gl
		goto T
	}
	goto gF
gG:
	base.Wasm_trap_unreachable()
	for {
	}
gy:
	m.StepsLeft = b - 1
	rC = Fn5127(m, aT)
	a = m.M
	b = m.StepsLeft
	cX = rC
	goto gz
gA:
	m.StepsLeft = b - 1
	Fn5126(m, aT, cX, cV)
	a = m.M
	b = m.StepsLeft
	gm = 1
	rE = m.G1
	if rE == gm {
		gn = cX
		gp = gm
		goto T
	}
	goto gB
gC:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gq = 0
	rS = m.G1
	if rS == 2 {
		goto gH
	}
	aV = aU
	c0 = 5
	gr = gq
gI:
	r0 = m.G1
	if r0 == 2 {
		goto gJ
	}
	c1 = gq
gK:
	r7 = m.G1
	r8 = m.G1
	if r8 != 0 {
		goto gL
	}
	bH = base.B2i32(aV != 10)
gM:
	if bH != 0 {
		goto gN
	}
	gs = 1
gO:
	if gs != 0 {
		goto gP
	}
gQ:
	sc = m.G1
	if sc == 0 {
		goto gR
	}
	c2 = bH
gS:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(c1 == 1) != 0 {
		goto gT
	}
gU:
	sg = m.G1
	if sg == 0 {
		goto gV
	}
gW:
	sq = m.G1
	if sq == 1 {
		e = bD
		f = aU
		g = bE
		h = bF
		i = bG
		j = 22
		goto a
	}
	goto ca
gH:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 12
	rW = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	rY = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	aV = rX
	c0 = rY
	gr = rZ
	goto gI
U:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = gx
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aV
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = gw
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 12
	goto gW
gJ:
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 - 4
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	c1 = r6
	goto gK
gL:
	bH = gr
	goto gM
gN:
	gs = r7
	goto gO
gP:
	r9 = m.G1
	gt = 0
	if base.B2i32(r9 == gt)|base.B2i32(c1 == gt) != 0 {
		goto gX
	}
gY:
	sb = m.G1
	if sb == 0 {
		goto gZ
	}
	goto gQ
gX:
	gu = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, gu)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == 1 {
		gw = bH
		gx = gu
		goto U
	}
	goto gY
gZ:
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	m.StepsLeft = b - 1
	sd = Fn5127(m, aV)
	a = m.M
	b = m.StepsLeft
	c2 = sd
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn5126(m, aV, c2, c0)
	a = m.M
	b = m.StepsLeft
	gv = 1
	sf = m.G1
	if sf == gv {
		gw = c2
		gx = gv
		goto U
	}
	goto gU
gV:
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	gy = 0
	st = m.G1
	if st == 2 {
		goto g0
	}
	aX = aW
	c5 = 5
	gz = gy
g1:
	sB = m.G1
	if sB == 2 {
		goto g2
	}
	c6 = gy
g3:
	sI = m.G1
	sJ = m.G1
	if sJ != 0 {
		goto g4
	}
	bM = base.B2i32(aX != 10)
g5:
	if bM != 0 {
		goto g6
	}
	gA = 1
g7:
	if gA != 0 {
		goto g8
	}
g9:
	sN = m.G1
	if sN == 0 {
		goto ha
	}
	c7 = bM
hb:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(c6 == 1) != 0 {
		goto hc
	}
hd:
	sR = m.G1
	if sR == 0 {
		goto he
	}
hf:
	s1 = m.G1
	if s1 == 1 {
		e = bI
		f = aW
		g = bJ
		h = bK
		i = bL
		j = 23
		goto a
	}
	goto cd
g0:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 12
	sx = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(c4)))
	sz = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	sA = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	aX = sy
	c5 = sz
	gz = sA
	goto g1
V:
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = gF
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 4
	sX = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = gE
	sY = m.G2
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = s0 + 12
	goto hf
g2:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 4
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	c6 = sH
	goto g3
g4:
	bM = gz
	goto g5
g6:
	gA = sI
	goto g7
g8:
	sK = m.G1
	gB = 0
	if base.B2i32(sK == gB)|base.B2i32(c6 == gB) != 0 {
		goto hg
	}
hh:
	sM = m.G1
	if sM == 0 {
		goto hi
	}
	goto g9
hg:
	gC = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, gC)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		gE = bM
		gF = gC
		goto V
	}
	goto hh
hi:
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	m.StepsLeft = b - 1
	sO = Fn5127(m, aX)
	a = m.M
	b = m.StepsLeft
	c7 = sO
	goto hb
hc:
	m.StepsLeft = b - 1
	Fn5126(m, aX, c7, c5)
	a = m.M
	b = m.StepsLeft
	gD = 1
	sQ = m.G1
	if sQ == gD {
		gE = c7
		gF = gD
		goto V
	}
	goto hd
he:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	gG = 0
	s4 = m.G1
	if s4 == 2 {
		goto hj
	}
	aZ = aY
	da = 5
	gH = gG
hk:
	tc = m.G1
	if tc == 2 {
		goto hl
	}
	db = gG
hm:
	tj = m.G1
	tk = m.G1
	if tk != 0 {
		goto hn
	}
	bR = base.B2i32(aZ != 10)
ho:
	if bR != 0 {
		goto hp
	}
	gI = 1
hq:
	if gI != 0 {
		goto hr
	}
hs:
	to = m.G1
	if to == 0 {
		goto ht
	}
	dc = bR
hu:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(db == 1) != 0 {
		goto hv
	}
hw:
	ts = m.G1
	if ts == 0 {
		goto hx
	}
hy:
	tC = m.G1
	if tC == 1 {
		e = bN
		f = aY
		g = bO
		h = bP
		i = bQ
		j = 24
		goto a
	}
	goto cg
hj:
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 - 12
	s8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	s9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	ta = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	aZ = s9
	da = ta
	gH = tb
	goto hk
W:
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = gN
	tv = m.G2
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tv))) = tx + 4
	ty = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = gM
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB + 12
	goto hy
hl:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 4
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	db = ti
	goto hm
hn:
	bR = gH
	goto ho
hp:
	gI = tj
	goto hq
hr:
	tl = m.G1
	gJ = 0
	if base.B2i32(tl == gJ)|base.B2i32(db == gJ) != 0 {
		goto hz
	}
hA:
	tn = m.G1
	if tn == 0 {
		goto hB
	}
	goto hs
hz:
	gK = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, gK)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		gM = bR
		gN = gK
		goto W
	}
	goto hA
hB:
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	m.StepsLeft = b - 1
	tp = Fn5127(m, aZ)
	a = m.M
	b = m.StepsLeft
	dc = tp
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn5126(m, aZ, dc, da)
	a = m.M
	b = m.StepsLeft
	gL = 1
	tr = m.G1
	if tr == gL {
		gM = dc
		gN = gL
		goto W
	}
	goto hw
hx:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	gO = 0
	tF = m.G1
	if tF == 2 {
		goto hC
	}
	a1 = a0
	df = 5
	gP = gO
hD:
	tN = m.G1
	if tN == 2 {
		goto hE
	}
	dg = gO
hF:
	tU = m.G1
	tV = m.G1
	if tV != 0 {
		goto hG
	}
	bW = base.B2i32(a1 != 10)
hH:
	if bW != 0 {
		goto hI
	}
	gQ = 1
hJ:
	if gQ != 0 {
		goto hK
	}
hL:
	tZ = m.G1
	if tZ == 0 {
		goto hM
	}
	dh = bW
hN:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(dg == 1) != 0 {
		goto hO
	}
hP:
	t3 = m.G1
	if t3 == 0 {
		goto hQ
	}
hR:
	ud = m.G1
	if ud == 1 {
		e = bS
		f = a0
		g = bT
		h = bU
		i = bV
		j = 25
		goto a
	}
	goto cj
hC:
	tG = m.G2
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = tI - 12
	tJ = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tK = *(*int32)(unsafe.Add(a, uint32(de)))
	tL = *(*int32)(unsafe.Add(a, uint32(de)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(de)+8))
	a1 = tK
	df = tL
	gP = tM
	goto hD
X:
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = gV
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 4
	t9 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(t9)))
	*(*int32)(unsafe.Add(a, uint32(di))) = a1
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = gU
	ua = m.G2
	ub = m.G2
	uc = *(*int32)(unsafe.Add(a, uint32(ub)))
	*(*int32)(unsafe.Add(a, uint32(ua))) = uc + 12
	goto hR
hE:
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ - 4
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	dg = tT
	goto hF
hG:
	bW = gP
	goto hH
hI:
	gQ = tU
	goto hJ
hK:
	tW = m.G1
	gR = 0
	if base.B2i32(tW == gR)|base.B2i32(dg == gR) != 0 {
		goto hS
	}
hT:
	tY = m.G1
	if tY == 0 {
		goto hU
	}
	goto hL
hS:
	gS = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, gS)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		gU = bW
		gV = gS
		goto X
	}
	goto hT
hU:
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	m.StepsLeft = b - 1
	t0 = Fn5127(m, a1)
	a = m.M
	b = m.StepsLeft
	dh = t0
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn5126(m, a1, dh, df)
	a = m.M
	b = m.StepsLeft
	gT = 1
	t2 = m.G1
	if t2 == gT {
		gU = dh
		gV = gT
		goto X
	}
	goto hP
hQ:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	g0 = 0
	ug = m.G1
	if ug == 2 {
		goto hV
	}
	a2 = dj
	dl = 21
	g1 = g0
hW:
	uo = m.G1
	if uo == 2 {
		goto hX
	}
	dm = g0
hY:
	uv = m.G1
	uw = m.G1
	if uw != 0 {
		goto hZ
	}
	bX = base.B2i32(a2 != 10)
h0:
	if bX != 0 {
		goto h1
	}
	g2 = 1
h2:
	if g2 != 0 {
		goto h3
	}
h4:
	uA = m.G1
	if uA == 0 {
		goto h5
	}
	dn = bX
h6:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(dm == 1) != 0 {
		goto h7
	}
h8:
	uE = m.G1
	if uE == 0 {
		goto h9
	}
ia:
	uO = m.G1
	if uO == 1 {
		e = gW
		f = dj
		g = gX
		h = gY
		i = gZ
		j = 26
		goto a
	}
	goto cn
hV:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 12
	uk = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(dk)))
	um = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	un = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	a2 = ul
	dl = um
	g1 = un
	goto hW
Y:
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = g7
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 4
	uK = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a2
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = g6
	uL = m.G2
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = uN + 12
	goto ia
hX:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 4
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	dm = uu
	goto hY
hZ:
	bX = g1
	goto h0
h1:
	g2 = uv
	goto h2
h3:
	ux = m.G1
	g3 = 0
	if base.B2i32(ux == g3)|base.B2i32(dm == g3) != 0 {
		goto ib
	}
ic:
	uz = m.G1
	if uz == 0 {
		goto id
	}
	goto h4
ib:
	g4 = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, g4)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == 1 {
		g6 = bX
		g7 = g4
		goto Y
	}
	goto ic
id:
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	m.StepsLeft = b - 1
	uB = Fn5127(m, a2)
	a = m.M
	b = m.StepsLeft
	dn = uB
	goto h6
h7:
	m.StepsLeft = b - 1
	Fn5126(m, a2, dn, dl)
	a = m.M
	b = m.StepsLeft
	g5 = 1
	uD = m.G1
	if uD == g5 {
		g6 = dn
		g7 = g5
		goto Y
	}
	goto h8
h9:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fn, fo, fp, fq, fr, A, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, w, ay, cS, cT, az, aA, B, C, D, I, x, E int32
	var J, fF, fG, fH, fI, fJ, fK, fL, e, fM, fN, bV, bp, d, fO, cU int32
	var cV, fP, cW, cX, bW, bq, N, fQ, aB, cY, bX, bY, bZ, fR, cZ, fS int32
	var fT, c0, U, fU, c1, c2, fV, c3, Q, b0, fW, fX, c4, fY, b1, fZ int32
	var aC, f0, f1, f2, f3, H, f4, f5, c5, c6, f6, c7, c8, b2, br, bs int32
	var f7, aD, c9, b3, b4, b5, f8, f9, ga, da, db, gb, dc, dd, gc, de int32
	var df, dg, bt, c, bu, Y, Z, gd, ge, gf, aE, K, gg, dh, gh, gi int32
	var gj, b6, gk, L, gl, gm, gn, O, gp, di, bv, an, gq, dj, gr, aa int32
	var gs, gt, gu, dk, dl, b7, dm, b8, dn, do, dp, dq, dr, ds, dt, b9 int32
	var gv, gw, du, dv, dw, gx, dx, gy, gz, dy, gA, dz, dA, ca, gB, bw int32
	var gC, gD, gE, gF, gG, bx, gH, gI, gJ, y, dB, dC, gK, gL, gM, gN int32
	var gO, gP, gQ, dD, gR, gS, dE, dF, by, dG, R, gT, gU, gV, cb, dH int32
	var dI, aF, dJ, dK, cc, dL, dM, gW, dN, dO, cd, gX, dP, gY, gZ, dQ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, bz, hc, hd, he int32
	var hf, ce, cf, ao, ap, hg, hh, dR, bA, bB, P, hi, dS, hj, ab, cg int32
	var hk, hl, hm, dT, dU, ch, dV, ci, dW, dX, dY, dZ, d0, d1, d2, cj int32
	var hn, ho, d3, d4, d5, hp, d6, hq, hr, d7, hs, d8, d9, ck, cl, ht int32
	var bC, hu, hv, hw, hx, hy, bD, hz, hA, hB, z, ea, eb, hC, hD, hE int32
	var hF, hG, hH, hI, ec, hJ, hK, ed, ee, bE, ef, S, hL, hM, hN, cm int32
	var eg, eh, aG, ei, ej, cn, ek, el, hO, em, en, co, hP, eo, hQ, hR int32
	var ep, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, bF, h4, h5 int32
	var h6, h7, h8, h9, eq, cp, T, cq, cr, ia, bG, aq, er, es, ib, ic int32
	var aH, et, eu, cs, ev, ew, ex, ey, ez, eA, bH, aI, bI, ct, eB, id int32
	var ie, aJ, eC, eD, cu, eE, eF, eG, eH, eI, cv, cw, eJ, cx, ar, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, ig, ih, ii, as, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, ij, ik, il, cy, V, ac, cz, ad, bJ, ae, a0, af, ag int32
	var ah, ai, im, cA, eK, cB, eL, in, a1, a2, at, io, eM, ip, iq, ir int32
	var cC, is, bK, it, a3, iu, eN, iv, iw, cD, ix, a4, a5, a6, a7, a8 int32
	var au, a9, ba, bb, bc, bd, be, iy, eO, iz, iA, iB, iC, iD, cE, iE int32
	var iF, iG, bL, cF, eP, iH, iI, iJ, iK, iL, iM, iN, eQ, iO, iP, cG int32
	var iQ, eR, iR, iS, eS, iT, iU, iV, iW, iX, iY, iZ, cH, i0, i1, i2 int32
	var eT, i3, eU, cI, aj, bf, v, bM, bg, cJ, bh, bN, bi, bj, bk, bl int32
	var i4, bO, i5, eV, i6, i7, bP, i8, i9, bQ, bR, ja, eW, jb, jc, jd int32
	var je, eX, eY, cK, jf, eZ, e0, e1, cL, jg, jh, ji, e2, jj, f, g int32
	var h, i, j, k, l, n, o, p, q, r, s, t, jk, jl, jm, jn int32
	var jo, jp, F, jq, jr, js int32
	var jt, W, ju, X, ak, jv, av, bS, e3, e4, e5, e6, e7, e8, cM, e9 float64
	var fa, cN, jw, cO, jx, fb, aw, jy, ax, bT, fc, fd, fe, ff, fg, fh float64
	var cP, fi, fj, cQ, jz, cR, jA, fk, al, bm, bn, am, bo, bU, u float64
	var fl, fm int64
	G = 0
	fn = m.G1
	if fn == 2 {
		goto o
	}
	w = l0
	ay = G
	cS = G
	cT = G
	az = G
	aA = G
	B = G
	W = float64(0)
	C = G
	D = G
	I = G
	x = G
	E = G
	J = G
p:
	fF = m.G1
	if fF == 2 {
		goto q
	}
	e = G
r:
	fM = m.G1
	if fM == 0 {
		goto s
	}
	bp = cS
	d = cT
t:
	fO = m.G1
	if fO == 0 {
		goto u
	}
	bW = ay
	bq = bp
	N = az
v:
	fQ = m.G1
	if fQ == 0 {
		goto w
	}
	bY = bW
	bZ = aA
x:
	fR = m.G1
	cZ = 0
	if base.B2i32(fR == cZ)|base.B2i32(e == cZ) != 0 {
		goto y
	}
z:
	fT = m.G1
	if fT == 0 {
		goto A
	}
	c0 = bY
	U = bZ
B:
	fU = m.G1
	if fU == 0 {
		goto C
	}
	Q = c0
	b0 = bq
D:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	b1 = b0
F:
	fZ = m.G1
	if fZ != 0 {
		goto G
	}
	aC = base.B2i32(b1 == 0)
H:
	f0 = m.G1
	if f0 == 0 {
		goto I
	}
	X = W
J:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	H = w
L:
	f4 = m.G1
	if f4 == 0 {
		goto M
	}
	b2 = Q
	br = aC
	bs = N
N:
	f7 = m.G1
	if f7 == 0 {
		goto O
	}
	b4 = b2
	b5 = U
P:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	ga = m.G1
	if ga == 0 {
		goto S
	}
	da = b4
	db = b5
T:
	gb = m.G1
	if gb == 0 {
		goto U
	}
	df = da
	dg = br
V:
	bt = H
	c = df
	bu = dg
	Y = bs
	Z = db
	ak = X
W:
	gd = m.G1
	if gd == 0 {
		goto X
	}
	aE = I
	K = J
Y:
	gg = m.G1
	if aE != 0 {
		goto Z
	}
	dh = 1
aa:
	if dh != 0 {
		goto ab
	}
	L = aE
ac:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	O = E
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	bv = bt
	an = bu
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	aa = bv
ai:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	av = ak
ak:
	gu = m.G1
	if gu == 0 {
		goto al
	}
	ca = aa
	cN = av
am:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	ce = ca
	cf = an
	ao = Y
	ap = Z
	aw = cN
e:
	hg = m.G1
	if hg == 0 {
		goto ap
	}
	bA = ce
	bB = cf
	P = x
aq:
	hi = m.G1
	if hi == 0 {
		goto ar
	}
	ab = bA
	cg = bB
as:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
	ax = aw
au:
	hm = m.G1
	if hm == 0 {
		goto av
	}
	ck = ab
	cl = cg
	cQ = ax
aw:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
ay:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	eq = cl
aA:
	cp = ck
	T = eq
	cq = ao
	cr = ap
	al = cQ
f:
	ia = m.G1
	if ia == 0 {
		goto aB
	}
	ar = cp
	aK = c
	aL = T
	aM = cq
	aN = cr
	bm = al
	aO = L
	aP = P
	aQ = O
	aR = K
b:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
aD:
	ii = m.G1
	if ii == 0 {
		goto aE
	}
	as = ar
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	bn = bm
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
c:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	il = m.G1
	if il == 0 {
		goto aH
	}
	cy = as
	V = aS
	ac = aT
	cz = aU
	ad = aV
	bJ = B
	am = bn
	ae = C
	a0 = D
	af = aW
	ag = aX
	ah = aY
	ai = aZ
g:
	im = m.G1
	if im == 0 {
		goto aI
	}
	a1 = cy
	a2 = cz
	at = bJ
aJ:
	io = m.G1
	if a1 != 0 {
		goto aK
	}
	eM = 1
aL:
	if eM != 0 {
		goto aM
	}
	bK = a1
aN:
	it = m.G1
	if it == 0 {
		goto aO
	}
	a3 = a0
aP:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
	cD = bK
aR:
	ix = m.G1
	if ix == 0 {
		cI = cD
		aj = V
		bf = ac
		v = d
		bM = a2
		bg = ad
		cJ = at
		bU = am
		bh = ae
		bN = a3
		bi = af
		bj = ag
		bk = ah
		bl = ai
		goto aS
	}
	a4 = cD
	a5 = V
	a6 = ac
	a7 = a2
	a8 = ad
	au = at
	bo = am
	a9 = ae
	ba = a3
	bb = af
	bc = ag
	bd = ah
	be = ai
d:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
	eU = a4
aU:
	cI = eU
	aj = a5
	bf = a6
	v = d
	bM = a7
	bg = a8
	cJ = au
	bU = bo
	bh = a9
	bN = ba
	bi = bb
	bj = bc
	bk = bd
	bl = be
aS:
	i4 = m.G1
	if i4 == 0 {
		goto aV
	}
	bO = cI
aW:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(e == 15) != 0 {
		goto aX
	}
	bP = bM
aY:
	i8 = m.G1
	if i8 == 0 {
		goto aZ
	}
	bQ = bO
	bR = cJ
a0:
	ja = m.G1
	if bR != 0 {
		goto a1
	}
	eW = 1
a2:
	if eW != 0 {
		goto a3
	}
	cK = bQ
a4:
	jf = m.G1
	if jf == 0 {
		goto a5
	}
	cL = aj
a6:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 17) != 0 {
		goto a7
	}
	e2 = cL
a8:
	jj = m.G1
	if jj == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 60
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	ft = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jt = *(*float64)(unsafe.Add(a, uint32(A)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+40))
	fz = *(*int32)(unsafe.Add(a, uint32(A)+44))
	fA = *(*int32)(unsafe.Add(a, uint32(A)+48))
	fB = *(*int32)(unsafe.Add(a, uint32(A)+52))
	fC = *(*int32)(unsafe.Add(a, uint32(A)+56))
	fD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	w = fs
	ay = fE
	cS = fD
	cT = ft
	az = fu
	aA = fv
	B = fw
	W = jt
	C = fx
	D = fy
	I = fz
	x = fA
	E = fC
	J = fB
	goto p
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = t
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = l
	*(*float64)(unsafe.Add(a, uint32(F)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = r
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 60
	m.StepsLeft = b
	return 0
q:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	e = fL
	goto r
s:
	fN = m.G0
	bV = fN - 80
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(bV)+64)) = w
	bp = base.B2i32(w == 0)
	d = bV
	goto t
u:
	if bp != 0 {
		ar = w
		aK = ay
		aL = bp
		aM = az
		aN = aA
		bm = W
		aO = I
		aP = x
		aQ = E
		aR = J
		goto b
	}
	cU = w & 3
	if cU != 0 {
		ar = w
		aK = ay
		aL = cU
		aM = az
		aN = aA
		bm = W
		aO = I
		aP = x
		aQ = E
		aR = J
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	fP = base.B2i32(cV&31 != 12)
	if cV&31 != 12 {
		ar = w
		aK = ay
		aL = fP
		aM = az
		aN = aA
		bm = W
		aO = I
		aP = x
		aQ = E
		aR = J
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cX = cW & -2
	bW = cX
	bq = cX
	N = cW
	goto v
w:
	aB = bW
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = base.B2i32(aB == 25603396)
	if aB == 25603396 {
		c0 = aB
		U = cY
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if bX != 0 {
		aB = bX
		goto ba
	}
	bY = bX
	bZ = cY
	goto x
y:
	m.StepsLeft = b - 1
	Fn5123(m, bq, 25603396)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = w
		g = bY
		h = bq
		i = d
		j = N
		k = bZ
		l = B
		u = W
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		t = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c1 = w + 20
	c2 = N & 1
	if c2 != 0 {
		goto bb
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = fV
bc:
	Q = c3
	b0 = c2
	goto D
bb:
	c3 = c1
	goto bc
E:
	m.StepsLeft = b - 1
	fX = Fn512(m, Q)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fY = m.G1
	if fY == c4 {
		f = w
		g = Q
		h = b0
		i = d
		j = N
		k = U
		l = B
		u = W
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		t = c4
		goto a
	}
	b1 = fX
	goto F
G:
	aC = b1
	goto H
I:
	if aC != 0 {
		bt = w
		c = Q
		bu = aC
		Y = N
		Z = U
		ak = W
		goto W
	}
	ju = *(*float64)(unsafe.Add(a, _consts[24]))
	X = ju
	goto J
K:
	m.StepsLeft = b - 1
	f2 = Fn514(m, w, X)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = w
		g = Q
		h = aC
		i = d
		j = N
		k = U
		l = B
		u = X
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		t = 2
		goto a
	}
	H = f2
	goto L
M:
	f5 = base.B2i32(H == 0)
	if H == 0 {
		as = H
		aS = Q
		aT = f5
		aU = N
		aV = U
		bn = X
		aW = I
		aX = x
		aY = E
		aZ = J
		goto c
	}
	c5 = H & 3
	if c5 != 0 {
		as = H
		aS = Q
		aT = c5
		aU = N
		aV = U
		bn = X
		aW = I
		aX = x
		aY = E
		aZ = J
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	f6 = base.B2i32(c6&31 != 12)
	if c6&31 != 12 {
		as = H
		aS = Q
		aT = f6
		aU = N
		aV = U
		bn = X
		aW = I
		aX = x
		aY = E
		aZ = J
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c8 = c7 & -2
	b2 = c8
	br = c8
	bs = c7
	goto N
O:
	aD = b2
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = base.B2i32(aD == 25603396)
	if aD == 25603396 {
		da = aD
		db = c9
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	if b3 != 0 {
		aD = b3
		goto bd
	}
	b4 = b3
	b5 = c9
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5123(m, br, 25603396)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = H
		g = b4
		h = br
		i = d
		j = bs
		k = b5
		l = B
		u = X
		n = C
		o = D
		p = I
		q = x
		r = E
		s = J
		t = 3
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dc = H + 20
	dd = bs & 1
	if dd == 0 {
		goto be
	}
	de = dc
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = H
	df = de
	dg = dd
	goto V
be:
	gc = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = gc
	goto bf
X:
	ge = *(*int32)(unsafe.Add(a, _consts[25]))
	gf = *(*int32)(unsafe.Add(a, _consts[26]))
	aE = gf
	K = ge
	goto Y
Z:
	dh = gg
	goto aa
ab:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 4) != 0 {
		goto bg
	}
	b6 = aE
bh:
	gk = m.G1
	if gk == 0 {
		goto bi
	}
bj:
	L = b6
	goto ac
bg:
	m.StepsLeft = b - 1
	gi = Fn9997(m, 25172468, 3)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = bt
		g = c
		h = bu
		i = d
		j = Y
		k = Z
		l = B
		u = ak
		n = C
		o = D
		p = aE
		q = x
		r = E
		s = K
		t = 4
		goto a
	}
	b6 = gi
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[26])) = b6
	goto bj
ad:
	m.StepsLeft = b - 1
	gm = Fn505(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = bt
		g = c
		h = bu
		i = d
		j = Y
		k = Z
		l = B
		u = ak
		n = C
		o = D
		p = L
		q = x
		r = E
		s = K
		t = 5
		goto a
	}
	O = gm
	goto ae
af:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = di
	an = di & 128
	goto ag
ah:
	if an != 0 {
		ca = bv
		cN = ak
		goto am
	}
	dj = bv & 4
	if dj != 0 {
		ce = dj
		cf = an
		ao = Y
		ap = Z
		aw = ak
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = gr
	goto ai
aj:
	m.StepsLeft = b - 1
	jv = Fn507(m, c)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = aa
		g = c
		h = an
		i = d
		j = Y
		k = Z
		l = B
		u = ak
		n = C
		o = D
		p = L
		q = x
		r = O
		s = K
		t = 6
		goto a
	}
	av = jv
	goto ak
al:
	dk = d + 76
	dl = d + 72
	b7 = d + 68
	bS = base.F64_convert_i32_s(aa)
	if uint32(aa-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(av, bS) == 0)&base.F64_ne(av, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	dm = aa << 2
	b8 = dm - 6884477
	if b8 < 0 {
		goto bk
	}
	dq = 146097
	dr = base.I32_div_u_s(b8, dq)
	ds = b8 - dr*dq
	dt = dr
bl:
	fl = base.I64_extend_i32_u(ds|3) * 2939745
	b9 = base.I32_wrap_i64(fl)
	gv = base.B2i32(3598247879 < uint32(b9))
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.I32_wrap_i64(int64(uint64(fl)>>32)) + dt*100 + gv
	gw = base.I32_div_u_s(b9, int32(11758980))
	du = gw*2141 + 197913
	dv = int32(uint32(du) >> 16)
	if 3598247879 < uint32(b9) {
		goto bm
	}
	dw = dv
bn:
	*(*int32)(unsafe.Add(a, uint32(dl))) = dw
	gx = base.I32_div_u_s(du&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b7))) = gx + 1
bo:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gA | 4
	dz = dy << 22
	dA = dz | gz<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dA
	ce = dA
	cf = dz
	ao = dy
	ap = b7
	aw = av
	goto e
h:
	if base.F64_gt(av, bS) == 0 {
		goto bp
	}
	e4 = bS
bq:
	e5 = base.F64_add(e4, float64(1524))
	e6 = float64(365.25)
	e7 = base.F64_floor(base.F64_div(base.F64_add(e5, float64(-122.1)), e6))
	e8 = base.F64_sub(e5, base.F64_floor(base.F64_mul(e7, e6)))
	cM = base.F64_floor(base.F64_div(e8, float64(30.6001)))
	dx = base.F64_le(cM, float64(13))
	if dx != 0 {
		goto br
	}
	e9 = float64(-4715)
bs:
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.I32_trunc_sat_f64_s(base.F64_add(e7, e9))
	if dx != 0 {
		goto bt
	}
	fa = float64(-13)
bu:
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.I32_trunc_sat_f64_s(base.F64_add(cM, fa))
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.I32_trunc_sat_f64_s(base.F64_sub(e8, base.F64_floor(base.F64_mul(cM, float64(30.6001)))))
	goto bo
bk:
	dn = 6884476 - dm
	do = 146097
	dp = base.I32_div_u_s(dn, do)
	ds = dp*do - dn + 146096
	dt = dp ^ -1
	goto bl
bm:
	dw = dv - 12
	goto bn
bp:
	e3 = base.F64_floor(base.F64_div(base.F64_add(bS, float64(-1.86721625e+06)), float64(36524.25)))
	e4 = base.F64_sub(base.F64_add(e3, base.F64_convert_i32_s(aa+1)), base.F64_floor(base.F64_mul(e3, float64(0.25))))
	goto bq
br:
	e9 = float64(-4716)
	goto bs
bt:
	fa = float64(-1)
	goto bu
an:
	bw = 0
	gC = m.G1
	if gC == 2 {
		goto bv
	}
	y = c
	dB = bw
	dC = bw
	cO = float64(0)
bw:
	gK = m.G1
	if gK == 2 {
		goto bx
	}
	dD = bw
by:
	gR = m.G1
	if gR == 0 {
		goto bz
	}
	by = dB
	dG = bw
	R = dC
bA:
	gT = m.G1
	if gT == 0 {
		goto bB
	}
	cd = by
bC:
	gX = m.G1
	dP = 0
	if base.B2i32(gX == dP)|base.B2i32(dD == dP) != 0 {
		goto bD
	}
	fb = cO
bE:
	gZ = m.G1
	if gZ == 0 {
		goto bF
	}
i:
	g5 = m.G1
	if g5 == 0 {
		goto bG
	}
j:
	hf = m.G1
	if hf == 1 {
		f = ca
		g = c
		h = an
		i = d
		j = Y
		k = Z
		l = B
		u = cN
		n = C
		o = D
		p = L
		q = x
		r = O
		s = K
		t = 7
		goto a
	}
	goto ao
bv:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(bx)))
	gI = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jw = *(*float64)(unsafe.Add(a, uint32(bx)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	y = gH
	dB = gJ
	dC = gI
	cO = jw
	goto bw
bH:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = y
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(bz)+12)) = cO
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 20
	goto j
bx:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dD = gQ
	goto by
bz:
	gS = m.G0
	dE = gS - 16
	m.G0 = dE
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	by = dF
	dG = dF & 4
	R = dE
	goto bA
bB:
	if dG != 0 {
		goto i
	}
	if by&2 != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = by | 2
	cb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dH = 63
	dI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aF = cb&dH - dI + int32(uint32(cb)>>12)&31*3600 + int32(uint32(cb)>>6)&dH*60
	dJ = 86400
	if 86399 < uint32(aF) {
		goto bJ
	}
	dK = aF
bK:
	if aF < 0 {
		goto bL
	}
	cc = dK
bM:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cc
	dL = cc
	dM = dI
bN:
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dN = dL + dM
	if dN < 0 {
		goto bO
	}
	dO = base.B2i32(86399 < uint32(dN))
bP:
	cd = gW + dO
	goto bC
bI:
	gU = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dL = gV
	dM = gU
	goto bN
bJ:
	dK = aF - dJ
	goto bK
bL:
	cc = aF + dJ
	goto bM
bO:
	dO = -1
	goto bP
bD:
	m.StepsLeft = b - 1
	jx = Fn510(m, y)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bH
	}
	fb = jx
	goto bE
bF:
	dQ = 4
	m.StepsLeft = b - 1
	Fn508(m, cd, fb, R+12, R+8, R+dQ)
	a = m.M
	b = m.StepsLeft
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g1 | dQ
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = g2&131071 | g3<<22 | g4<<17
	goto i
bG:
	m.G0 = R + 16
	goto j
ap:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = dR
	bB = dR & 128
	P = hh
	goto aq
ar:
	if bB != 0 {
		ck = bA
		cl = bB
		cQ = aw
		goto aw
	}
	dS = bA & 4
	if dS != 0 {
		cp = dS
		T = P
		cq = ao
		cr = ap
		al = aw
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = hj
	cg = P
	goto as
at:
	m.StepsLeft = b - 1
	jy = Fn507(m, c)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = ab
		g = c
		h = cg
		i = d
		j = ao
		k = ap
		l = B
		u = aw
		n = C
		o = D
		p = L
		q = P
		r = O
		s = K
		t = 8
		goto a
	}
	ax = jy
	goto au
av:
	dT = d + 76
	dU = d + 72
	ch = d + 68
	bT = base.F64_convert_i32_s(ab)
	if uint32(ab-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(ax, bT) == 0)&base.F64_ne(ax, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	dV = ab << 2
	ci = dV - 6884477
	if ci < 0 {
		goto bQ
	}
	dZ = 146097
	d0 = base.I32_div_u_s(ci, dZ)
	d1 = ci - d0*dZ
	d2 = d0
bR:
	fm = base.I64_extend_i32_u(d1|3) * 2939745
	cj = base.I32_wrap_i64(fm)
	hn = base.B2i32(3598247879 < uint32(cj))
	*(*int32)(unsafe.Add(a, uint32(dT))) = base.I32_wrap_i64(int64(uint64(fm)>>32)) + d2*100 + hn
	ho = base.I32_div_u_s(cj, int32(11758980))
	d3 = ho*2141 + 197913
	d4 = int32(uint32(d3) >> 16)
	if 3598247879 < uint32(cj) {
		goto bS
	}
	d5 = d4
bT:
	*(*int32)(unsafe.Add(a, uint32(dU))) = d5
	hp = base.I32_div_u_s(d3&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ch))) = hp + 1
bU:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hs | 4
	d8 = hr << 17
	d9 = d8 | d7<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d9
	cp = d8
	T = d9
	cq = d7
	cr = ch
	al = ax
	goto f
k:
	if base.F64_gt(ax, bT) == 0 {
		goto bV
	}
	fd = bT
bW:
	fe = base.F64_add(fd, float64(1524))
	ff = float64(365.25)
	fg = base.F64_floor(base.F64_div(base.F64_add(fe, float64(-122.1)), ff))
	fh = base.F64_sub(fe, base.F64_floor(base.F64_mul(fg, ff)))
	cP = base.F64_floor(base.F64_div(fh, float64(30.6001)))
	d6 = base.F64_le(cP, float64(13))
	if d6 != 0 {
		goto bX
	}
	fi = float64(-4715)
bY:
	*(*int32)(unsafe.Add(a, uint32(dT))) = base.I32_trunc_sat_f64_s(base.F64_add(fg, fi))
	if d6 != 0 {
		goto bZ
	}
	fj = float64(-13)
b0:
	*(*int32)(unsafe.Add(a, uint32(dU))) = base.I32_trunc_sat_f64_s(base.F64_add(cP, fj))
	*(*int32)(unsafe.Add(a, uint32(ch))) = base.I32_trunc_sat_f64_s(base.F64_sub(fh, base.F64_floor(base.F64_mul(cP, float64(30.6001)))))
	goto bU
bQ:
	dW = 6884476 - dV
	dX = 146097
	dY = base.I32_div_u_s(dW, dX)
	d1 = dY*dX - dW + 146096
	d2 = dY ^ -1
	goto bR
bS:
	d5 = d4 - 12
	goto bT
bV:
	fc = base.F64_floor(base.F64_div(base.F64_add(bT, float64(-1.86721625e+06)), float64(36524.25)))
	fd = base.F64_sub(base.F64_add(fc, base.F64_convert_i32_s(ab+1)), base.F64_floor(base.F64_mul(fc, float64(0.25))))
	goto bW
bX:
	fi = float64(-4716)
	goto bY
bZ:
	fj = float64(-1)
	goto b0
ax:
	bC = 0
	hu = m.G1
	if hu == 2 {
		goto b1
	}
	z = c
	ea = bC
	eb = bC
	cR = float64(0)
b2:
	hC = m.G1
	if hC == 2 {
		goto b3
	}
	ec = bC
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
	bE = ea
	ef = bC
	S = eb
b6:
	hL = m.G1
	if hL == 0 {
		goto b7
	}
	co = bE
b8:
	hP = m.G1
	eo = 0
	if base.B2i32(hP == eo)|base.B2i32(ec == eo) != 0 {
		goto b9
	}
	fk = cR
ca:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
l:
	hX = m.G1
	if hX == 0 {
		goto cc
	}
m:
	h7 = m.G1
	if h7 == 1 {
		f = ck
		g = c
		h = cl
		i = d
		j = ao
		k = ap
		l = B
		u = cQ
		n = C
		o = D
		p = L
		q = P
		r = O
		s = K
		t = 9
		goto a
	}
	goto ay
b1:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 20
	hy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bD)))
	hA = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	jz = *(*float64)(unsafe.Add(a, uint32(bD)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	z = hz
	ea = hB
	eb = hA
	cR = jz
	goto b2
cd:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = z
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(bF)+12)) = cR
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 20
	goto m
b3:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ec = hI
	goto b4
b5:
	hK = m.G0
	ed = hK - 16
	m.G0 = ed
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = ee
	ef = ee & 4
	S = ed
	goto b6
b7:
	if ef != 0 {
		goto l
	}
	if bE&2 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bE | 2
	cm = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eg = 63
	eh = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aG = cm&eg - eh + int32(uint32(cm)>>12)&31*3600 + int32(uint32(cm)>>6)&eg*60
	ei = 86400
	if 86399 < uint32(aG) {
		goto cf
	}
	ej = aG
cg:
	if aG < 0 {
		goto ch
	}
	cn = ej
ci:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cn
	ek = cn
	el = eh
cj:
	hO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	em = ek + el
	if em < 0 {
		goto ck
	}
	en = base.B2i32(86399 < uint32(em))
cl:
	co = hO + en
	goto b8
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ek = hN
	el = hM
	goto cj
cf:
	ej = aG - ei
	goto cg
ch:
	cn = aG + ei
	goto ci
ck:
	en = -1
	goto cl
b9:
	m.StepsLeft = b - 1
	jA = Fn510(m, z)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cd
	}
	fk = jA
	goto ca
cb:
	ep = 4
	m.StepsLeft = b - 1
	Fn508(m, co, fk, S+12, S+8, S+ep)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hT | ep
	hU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = hU&131071 | hV<<22 | hW<<17
	goto l
cc:
	m.G0 = S + 16
	goto m
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eq = h9
	goto aA
aB:
	bG = 1
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = base.B2i32(aq&128 == 0)
	if aq&128 == 0 {
		a4 = aq
		a5 = c
		a6 = T
		a7 = bG
		a8 = bG
		au = bG
		bo = al
		a9 = bG
		ba = er
		bb = L
		bc = P
		bd = O
		be = K
		goto d
	}
	if aq&8 != 0 {
		goto cm
	}
	es = aq | 8
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	ib = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = ib + ic
	et = 86400
	if 86399 < uint32(aH) {
		goto cn
	}
	eu = aH
co:
	if aH < 0 {
		goto cp
	}
	cs = eu
cq:
	ev = 3600
	ew = base.I32_div_s(cs, ev)
	ex = cs - ew*ev
	ey = 60
	ez = base.I32_div_s(base.I32_extend16_s(ex), ey)
	eA = T&66977792 | ew<<12 | base.I32_extend16_s(ex-ez*ey) | base.I32_extend16_s(ez)<<6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eA
	bH = es
	aI = eA
cr:
	bI = 1
	ct = int32(uint32(aI)>>11)&62 | bI
	if bH&8 != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH | 8
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = id + ie
	eC = 86400
	if 86399 < uint32(aJ) {
		goto ct
	}
	eD = aJ
cu:
	if aJ < 0 {
		goto cv
	}
	cu = eD
cw:
	eE = 3600
	eF = base.I32_div_s(cu, eE)
	eG = cu - eF*eE
	eH = 60
	eI = base.I32_div_s(base.I32_extend16_s(eG), eH)
	cv = eI * eH
	cw = aI&66977792 | eF<<12 | base.I32_extend16_s(eG-cv) | base.I32_extend16_s(eI)<<6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cw
	eJ = int32(uint32(cw)>>5)&126 | 1
	cx = bH & 128
	if cx != 0 {
		cy = cx
		V = c
		ac = T
		cz = bI
		ad = eJ
		bJ = cw
		am = al
		ae = ct
		a0 = cv
		af = L
		ag = P
		ah = O
		ai = K
		goto g
	}
	a4 = cx
	a5 = c
	a6 = T
	a7 = bI
	a8 = eJ
	au = 1
	bo = al
	a9 = ct
	ba = cv
	bb = L
	bc = P
	bd = O
	be = K
	goto d
cm:
	bH = aq
	aI = T
	goto cr
cn:
	eu = aH - et
	goto co
cp:
	cs = aH + et
	goto cq
cs:
	eB = int32(uint32(aI)>>5) & 126
	cy = eB
	V = c
	ac = T
	cz = bI
	ad = eB | 1
	bJ = aI
	am = al
	ae = ct
	a0 = er
	af = L
	ag = P
	ah = O
	ai = K
	goto g
ct:
	eD = aJ - eC
	goto cu
cv:
	cu = aJ + eC
	goto cw
aC:
	m.StepsLeft = b - 1
	Fn5124(m, ar, 25261644)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = ar
		g = aK
		h = aL
		i = d
		j = aM
		k = aN
		l = B
		u = bm
		n = C
		o = D
		p = aO
		q = aP
		r = aQ
		s = aR
		t = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn5124(m, as, 25261644)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		f = as
		g = aS
		h = aT
		i = d
		j = aU
		k = aV
		l = B
		u = bn
		n = C
		o = D
		p = aW
		q = aX
		r = aY
		s = aZ
		t = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cA = 1
	eK = bJ<<(uint(cA)%32)&126 | cA
	cB = *(*int32)(unsafe.Add(a, uint32(V)+32))
	eL = cB & cA
	if eL != 0 {
		a4 = eL
		a5 = V
		a6 = ac
		a7 = eK
		a8 = ad
		au = cB
		bo = am
		a9 = ae
		ba = a0
		bb = af
		bc = ag
		bd = ah
		be = ai
		goto d
	}
	in = *(*int32)(unsafe.Add(a, _consts[27]))
	a1 = in
	a2 = eK
	at = cB
	goto aJ
aK:
	eM = io
	goto aL
aM:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 12) != 0 {
		goto cx
	}
	cC = a1
cy:
	is = m.G1
	if is == 0 {
		goto cz
	}
cA:
	bK = cC
	goto aN
cx:
	m.StepsLeft = b - 1
	iq = Fn9997(m, 25224606, 3)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		f = a1
		g = V
		h = ac
		i = d
		j = a2
		k = ad
		l = at
		u = am
		n = ae
		o = a0
		p = af
		q = ag
		r = ah
		s = ai
		t = 12
		goto a
	}
	cC = iq
	goto cy
cz:
	*(*int32)(unsafe.Add(a, _consts[27])) = cC
	goto cA
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2000000001
	a3 = d + 48
	goto aP
aQ:
	eN = 1
	m.StepsLeft = b - 1
	iv = Fn10885(m, at, bK, eN, a3)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == eN {
		f = bK
		g = V
		h = ac
		i = d
		j = a2
		k = ad
		l = at
		u = am
		n = ae
		o = a3
		p = af
		q = ag
		r = ah
		s = ai
		t = 13
		goto a
	}
	cD = iv
	goto aR
aT:
	eO = 0
	iz = m.G1
	if iz == 2 {
		goto cB
	}
	bL = au
	cF = 2000000001
	eP = eO
cC:
	iH = m.G1
	if iH == 2 {
		goto cD
	}
	eQ = eO
cE:
	iO = m.G1
	if iO == 0 {
		goto cF
	}
	cG = eP
cG:
	iQ = m.G1
	eR = 0
	if base.B2i32(iQ == eR)|base.B2i32(eQ == eR) != 0 {
		goto cH
	}
	eS = bL
cI:
	iT = m.G1
	if iT == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i3 = m.G1
	if i3 == 1 {
		f = a4
		g = a5
		h = a6
		i = d
		j = a7
		k = a8
		l = au
		u = bo
		n = a9
		o = ba
		p = bb
		q = bc
		r = bd
		s = be
		t = 14
		goto a
	}
	eU = eT
	goto aU
cB:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(cE)))
	iF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bL = iE
	cF = iF
	eP = iG
	goto cC
cK:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bL
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cG
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 12
	eT = 0
	goto n
cD:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	eQ = iN
	goto cE
cF:
	iP = *(*int32)(unsafe.Add(a, _consts[28]))
	cG = iP
	goto cG
cH:
	m.StepsLeft = b - 1
	iR = Fn8668(m, cG, bL, cF)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cK
	}
	eS = iR
	goto cI
cJ:
	eT = eS
	goto n
aV:
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = cI
	bO = v + 32
	goto aW
aX:
	eV = 1
	m.StepsLeft = b - 1
	i6 = Fn10885(m, bM, 43, eV, bO)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == eV {
		f = bO
		g = aj
		h = bf
		i = v
		j = bM
		k = bg
		l = cJ
		u = bU
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		t = 15
		goto a
	}
	bP = i6
	goto aY
aZ:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bQ = 1
	bR = base.B2i32(i9&128 == 0)
	goto a0
a1:
	eW = ja
	goto a2
a3:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 16) != 0 {
		goto cL
	}
cM:
	jd = m.G1
	if jd != 0 {
		goto cN
	}
	je = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	eX = 1
	eY = je<<(uint(eX)%32) | eX
cO:
	cK = eY
	goto a4
cL:
	m.StepsLeft = b - 1
	Fn513(m, aj)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		f = bQ
		g = aj
		h = bf
		i = v
		j = bP
		k = bg
		l = bR
		u = bU
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		t = 16
		goto a
	}
	goto cM
cN:
	eY = bQ
	goto cO
a5:
	eZ = v + 24
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cK
	*(*int32)(unsafe.Add(a, uint32(v+20))) = bP
	e0 = 16
	*(*int32)(unsafe.Add(a, uint32(v+e0))) = bg
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	e1 = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = int32(uint32(bf)>>(uint(e0)%32))&62 | e1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(bj)>>21)&30 | e1
	cL = eZ
	goto a6
a7:
	m.StepsLeft = b - 1
	jh = Fn10885(m, bl, bi, 7, v)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = cK
		g = cL
		h = bf
		i = v
		j = bP
		k = bg
		l = bR
		u = bU
		n = bh
		o = bN
		p = bi
		q = bj
		r = bk
		s = bl
		t = 17
		goto a
	}
	e2 = jh
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = v - -64
	m.G0 = v + 80
	m.StepsLeft = b
	return e2
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, fs, ft, fu, fv, fw, F, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, O, aD, bg, dn, G, cr, do, x, A, ad, y, fI, fJ, fK int32
	var fL, fM, fN, fO, H, fP, fQ, cs, I, c, fR, dp, dq, dr, fS, fT int32
	var ds, fU, bh, e, fV, bi, fW, bj, dt, bk, aZ, J, fX, du, dv, fY int32
	var dw, bl, bm, bn, fZ, bo, f0, f1, f2, f3, f4, ct, f5, f6, f7, a0 int32
	var dx, dy, f8, f9, ga, gb, gc, gd, ge, a1, gf, gg, dz, dA, an, dB int32
	var a2, gh, gi, gj, dC, gk, gl, cu, gm, bp, gn, a3, gp, gq, dD, gr int32
	var bq, gs, dE, gt, br, gu, gv, gw, cv, gx, cw, gy, gz, gA, bs, bt int32
	var bu, gB, gC, gD, gE, gF, gG, cx, gH, gI, gJ, dF, dG, gK, aE, gL int32
	var gM, dH, cy, bv, aF, bw, cz, aG, gN, bx, aH, gO, dI, by, a4, a5 int32
	var gP, bz, gQ, gR, gS, gT, dJ, aI, gU, bA, gV, gW, bB, cA, gX, gY int32
	var gZ, dK, ae, a6, bC, aJ, af, g0, g1, ao, dL, bD, g2, ap, cB, aK int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, g3, dX, dY, dZ, bE int32
	var aq, bF, a7, ar, as, g4, bG, d0, a8, d1, d2, g5, d3, d4, d5, C int32
	var d, B, P, u, K, f, g6, d6, d7, d8, d9, ea, eb, bH, E, g7 int32
	var bI, g8, g9, ha, hb, hc, bJ, hd, he, hf, hg, bK, cC, ec, ed, hh int32
	var hi, hj, hk, hl, hm, hn, ee, ho, hp, hq, cD, cE, hr, ef, hs, ht int32
	var eg, hu, hv, hw, hx, hy, hz, hA, bL, hB, hC, hD, eh, hE, a9, hF int32
	var ei, hG, hH, ej, hI, hJ, v, h, hK, ek, hL, hM, hN, L, hO, hP int32
	var cF, el, at, au, av, aL, hQ, hR, em, en, eo, ep, eq, er, bM, aw int32
	var bN, aM, ai, hS, hT, es, hU, et, eu, ev, ew, ex, hV, bO, bP, bQ int32
	var cG, ey, bR, hW, hX, hY, ba, bS, bT, bU, bV, bW, bX, hZ, ez, h0 int32
	var h1, h2, h3, h4, cH, h5, h6, h7, bY, cI, cJ, h8, h9, ia, ib, ic int32
	var id, ie, cK, ig, eA, ih, ii, cL, ij, eB, ik, il, eC, eD, im, in int32
	var io, ip, iq, ir, cM, is, it, iu, iv, iw, aN, j, bZ, aO, aP, aQ int32
	var z, aR, w, ix, eE, cN, cO, cP, bb, aj, cQ, b0, b1, eF, eG, eH int32
	var cR, b2, cS, iy, cT, cU, cV, ak, ag, ax, ah, al, b3, eI, iz, iA int32
	var iB, eJ, iC, iD, eK, eL, eM, eN, eO, iE, cW, cX, cY, eP, eQ, eR int32
	var bc, eS, cZ, bd, b4, b5, c0, iF, eT, b6, b7, b8, c1, b9, ca, eU int32
	var c2, c3, c4, ay, cb, az, eV, eW, eX, cc, aA, cd, aS, am, iG, iH int32
	var eY, iI, eZ, e0, e1, e2, e3, iJ, aB, be, aT, c5, ce, iK, iL, e4 int32
	var cf, cg, aU, ch, iM, aV, iN, e5, e6, ci, c6, c7, c8, cj, c9, da int32
	var db, iO, ck, iP, iQ, iR, iS, iT, aW, iU, iV, iW, iX, iY, iZ, aC int32
	var cl, dc, cm, e7, e8, i0, i1, i2, i3, i4, i5, i6, e9, i7, i8, fa int32
	var cn, D, i9, fb, fc, ja, fd, dd, de, df, jb, fe, jc, jd, dg, je int32
	var jf, jg, dh, jh, ji, jj, jk, jl, jm, jn, aX, jo, jp, jq, ff, jr int32
	var fg, k, l, n, o, p, q, i, r, g, s, t, js, jt, ju, co int32
	var jv, cp, jw, fh, cq, jx, di, aY, fi, fj, fk, fl, dj, fm, fn, fo int32
	var dk, fp, fq, jy, bf, fr, dl, dm, jz, jA, jB, jC, jD, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, jE, jF, jG, jH, jI, jJ, N int32
	var jK, jL, jM int32
	_ = jA
	ac = 0
	fs = m.G1
	if fs == 2 {
		goto y
	}
	O = l0
	aD = l1
	bg = l2
	dn = ac
	G = ac
	cr = ac
	do = ac
	x = ac
	A = ac
	ad = ac
	y = ac
z:
	fI = m.G1
	if fI == 2 {
		goto A
	}
	H = ac
B:
	fP = m.G1
	if fP == 0 {
		goto C
	}
	I = dn
	c = do
D:
	fR = m.G1
	dp = 0
	if base.B2i32(fR == dp)|base.B2i32(H == dp) != 0 {
		goto E
	}
F:
	fT = m.G1
	if fT == 0 {
		goto G
	}
	bh = bg
	e = cr
H:
	fV = m.G1
	if fV == 0 {
		goto I
	}
	bi = bh
J:
	fW = m.G1
	if fW == 0 {
		goto K
	}
	bk = O
	aZ = aD
	J = bi
L:
	fX = m.G1
	if fX == 0 {
		goto M
	}
	bl = bk
	bm = aZ
	bn = ad
N:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(H == 1) != 0 {
		goto O
	}
	aE = bl
P:
	gL = m.G1
	if gL == 0 {
		goto Q
	}
	by = aE
	a4 = bm
	a5 = bn
g:
	gP = m.G1
	if gP != 0 {
		goto R
	}
	bz = base.B2i32(J&1 == 0)
S:
	gQ = m.G1
	if bz|gQ != 0 {
		goto T
	}
	aI = J >> 1
U:
	gU = m.G1
	if gU == 0 {
		goto V
	}
	bB = bz
	cA = a5
W:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(H == 3) != 0 {
		goto X
	}
Y:
	gZ = m.G1
	if gZ == 0 {
		goto Z
	}
	dK = bB
	ae = aI
	a6 = J
	bC = I
	aJ = G
	af = cA
aa:
	g0 = m.G1
	if g0 == 0 {
		goto ab
	}
	dR = dK
	dS = ae
	dT = a6
	dU = bC
	dV = aJ
	dW = af
ac:
	g3 = m.G1
	if g3 == 0 {
		goto ad
	}
	dY = dS
	dZ = dW
ae:
	bE = dR
	aq = dY
	bF = dT
	a7 = dU
	ar = dV
	as = dZ
h:
	g4 = m.G1
	if g4 == 0 {
		goto af
	}
	d3 = bE
	d4 = bF
	d5 = a7
ag:
	C = d3
	d = aq
	B = d4
	P = d5
	u = ar
	K = A
	f = as
c:
	g6 = m.G1
	if g6 == 0 {
		goto ah
	}
	bH = C
	E = P
ai:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(H == 4) != 0 {
		goto aj
	}
	a9 = bH
ak:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	v = a9
	h = K
am:
	hK = m.G1
	if B != 0 {
		goto an
	}
	ek = 1
ao:
	if ek != 0 {
		goto ap
	}
	bR = B
aq:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(H == 6) != 0 {
		goto ar
	}
as:
	hY = m.G1
	if hY == 0 {
		k = v
		l = d
		n = bR
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	ba = v
	bS = d
	bT = bR
	bU = E
	bV = u
	bW = h
	bX = f
l:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(H == 7) != 0 {
		goto at
	}
au:
	iw = m.G1
	if iw == 0 {
		goto av
	}
	aN = ba
	j = bS
	bZ = bT
	aO = bU
	aP = bV
	aQ = x
	z = bW
	aR = bX
	w = y
i:
	ix = m.G1
	if ix == 0 {
		goto aw
	}
	ci = aN
	c6 = j
	c7 = bZ
	c8 = aO
	cj = aP
	c9 = e
	da = aQ
	db = aR
ax:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(H == 8) != 0 {
		goto ay
	}
	fg = ci
az:
	k = fg
	l = c6
	n = c7
	o = c8
	p = cj
	q = c9
	i = c
	r = da
	g = z
	s = db
	t = w
a:
	js = m.G1
	if js == 0 {
		goto aA
	}
	dl = k
	dm = l
aB:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(H == 9) != 0 {
		goto aC
	}
aD:
	jC = m.G1
	if jC == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 44
	fw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(F)))
	fy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fE = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fG = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	O = fx
	aD = fH
	bg = fy
	dn = fz
	G = fA
	cr = fB
	do = fC
	x = fD
	A = fE
	ad = fF
	y = fG
	goto z
b:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = ab
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = aa
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 44
	m.StepsLeft = b
	return 0
A:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	H = fO
	goto B
C:
	fQ = m.G0
	cs = fQ - 32
	m.G0 = cs
	I = cs + 24
	c = cs
	goto D
E:
	dq = 0
	dr = 1
	m.StepsLeft = b - 1
	Fn650(m, I, bg, dq, dr)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == dr {
		Q = O
		R = aD
		S = bg
		T = I
		U = G
		V = cr
		W = c
		X = x
		Y = A
		Z = ad
		aa = y
		ab = dq
		goto b
	}
	goto F
G:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	fU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fU
	bh = base.B2i32(O < 0)
	e = ds
	goto H
I:
	if bh != 0 {
		ba = O
		bS = aD
		bT = bh
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bi = base.B2i32(O == 0)
	goto J
K:
	if bi != 0 {
		dR = O
		dS = aD
		dT = bi
		dU = I
		dV = G
		dW = ad
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	dt = base.B2i32(O != 1)
	if O != 1 {
		ba = O
		bS = dt
		bT = bj
		bU = I
		bV = G
		bW = A
		bX = ad
		goto l
	}
	bk = base.B2i32(bj == 0)
	aZ = dt
	J = bj
	goto L
M:
	if bk != 0 {
		by = bk
		a4 = aZ
		a5 = ad
		goto g
	}
	du = J & 3
	if du != 0 {
		by = du
		a4 = aZ
		a5 = ad
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	fY = base.B2i32(dv&31 != 5)
	if dv&31 != 5 {
		by = fY
		a4 = aZ
		a5 = ad
		goto g
	}
	dw = 0
	bl = c + 12
	bm = dw
	bn = dw
	goto N
O:
	bo = 0
	f0 = m.G1
	if f0 == 2 {
		goto aF
	}
	a0 = bl
	dx = bo
	dy = bo
aG:
	f8 = m.G1
	if f8 == 2 {
		goto aH
	}
	a1 = bo
aI:
	gf = m.G1
	if gf == 0 {
		goto aJ
	}
	an = dx
	dB = bo
	a2 = dy
aK:
	gh = m.G1
	if gh == 0 {
		goto aL
	}
aM:
	gj = m.G1
	dC = 0
	if base.B2i32(gj == dC)|base.B2i32(a1 == dC) != 0 {
		goto aN
	}
	cu = an
aO:
	gm = m.G1
	if gm == 0 {
		goto aP
	}
aQ:
	bp = cu
aR:
	gn = m.G1
	if gn != 0 {
		goto aS
	}
	a3 = a2 + 12
aT:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(a1 == 1) != 0 {
		goto aU
	}
	bq = bp
aV:
	gs = m.G1
	if gs == 0 {
		goto aW
	}
	br = bq
aX:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(a1 == 2) != 0 {
		goto aY
	}
aZ:
	gw = m.G1
	if gw == 0 {
		goto a0
	}
	cv = br
a1:
	gx = m.G1
	if gx == 0 {
		goto a2
	}
	cw = cv
a3:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(a1 == 3) != 0 {
		goto a4
	}
a5:
	gA = m.G1
	if gA == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dG = 1
	gK = m.G1
	if gK == dG {
		Q = bl
		R = bm
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = bn
		aa = y
		ab = dG
		goto b
	}
	aE = dF
	goto P
aF:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 12
	f4 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	a0 = f5
	dx = f6
	dy = f7
	goto aG
d:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bu
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = bs
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = a2
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 12
	dF = 0
	goto m
aH:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	a1 = ge
	goto aI
aJ:
	gg = m.G0
	dz = gg - 16
	m.G0 = dz
	dA = *(*int32)(unsafe.Add(a, uint32(a0)))
	an = dA
	dB = base.B2i32(dA == 0)
	a2 = dz
	goto aK
aL:
	if dB != 0 {
		goto n
	}
	if an&3 != 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if gi&31 == 5 {
		bp = an
		goto aR
	}
n:
	goto aM
aN:
	m.StepsLeft = b - 1
	gk = Fn7669(m, an, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		bs = a0
		bt = an
		bu = 0
		goto d
	}
	cu = gk
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cu
	goto aQ
aS:
	a3 = a0
	goto aT
aU:
	m.StepsLeft = b - 1
	gq = Fn9629(m, bp, a3)
	a = m.M
	b = m.StepsLeft
	dD = 1
	gr = m.G1
	if gr == dD {
		bs = a3
		bt = bp
		bu = dD
		goto d
	}
	bq = gq
	goto aV
aW:
	if bq != 0 {
		cv = bq
		goto a1
	}
	dE = *(*int32)(unsafe.Add(a, _consts[9]))
	gt = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gt != 0 {
		cw = dE
		goto a3
	}
	br = dE
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5083(m, br, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bs = a3
		bt = br
		bu = 2
		goto d
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = a2 + 16
	dF = cv
	goto m
a4:
	m.StepsLeft = b - 1
	Fn5083(m, cw, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bs = a3
		bt = cw
		bu = 3
		goto d
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch gM - 32 {
	case 0:
		goto a7
	default:
		cy = aE
		bv = bn
	case 11:
		goto a8
	}
o:
	aF = cy
	bw = bm
	cz = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	gN = base.B2i32(aG == 0)
	if aG == 0 {
		bE = aF
		aq = bw
		bF = aG
		a7 = gN
		ar = cz
		as = bv
		goto h
	}
	bx = aF + 1
	if aG == 32 {
		aF = bx
		goto j
	}
	aH = base.I32_extend8_s(aG)
	gO = base.B2i32(4294967290 < uint32(aH-14))
	if 4294967290 < uint32(aH-14) {
		aF = bx
		cz = gO
		goto j
	}
	dI = base.B2i32(uint32(aH-58) < 4294967286)
	if uint32(aH-58) < 4294967286 {
		dK = bx
		ae = bw
		a6 = aG
		bC = aH
		aJ = dI
		af = bv
		goto aa
	}
	aF = bx
	bw = aH + bw*10 - 48
	cz = dI
	goto j
a8:
	cy = aE + 1
	bv = 2
	goto o
a7:
	dH = 1
	cy = aE + dH
	bv = dH
	goto o
R:
	bz = by
	goto S
T:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(H == 2) != 0 {
		goto a9
	}
	dJ = a4
ba:
	aI = dJ
	goto U
a9:
	m.StepsLeft = b - 1
	gS = Fn7454(m, J)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		Q = bz
		R = a4
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = a5
		aa = y
		ab = 2
		goto b
	}
	dJ = gS
	goto ba
V:
	bA = 0
	gV = base.B2i32(bA < aI)
	if bA < aI {
		bE = gV
		aq = aI
		bF = J
		a7 = I
		ar = G
		as = bA
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, _consts[9]))
	bB = gW
	cA = bA
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, bB, 25255506, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		Q = bB
		R = aI
		S = J
		T = I
		U = G
		V = e
		W = c
		X = x
		Y = A
		Z = cA
		aa = y
		ab = 3
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	g1 = base.B2i32(a6&223 != 70)
	if a6&223 != 70 {
		bE = g1
		aq = ae
		bF = a6
		a7 = bC
		ar = aJ
		as = af
		goto h
	}
	ao = 0
	if e == ao {
		goto bb
	}
	dL = 32
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch bD {
	case 0, 3:
		C = dL
		d = ae
		B = ao
		P = bD
		u = aJ
		K = A
		f = af
		goto c
	case 1, 2:
		goto bc
	default:
	}
	g2 = base.B2i32(bD == 65533)
	if bD == 65533 {
		C = dL
		d = ae
		B = ao
		P = g2
		u = aJ
		K = A
		f = af
		goto c
	}
bc:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = ap*9 + 11
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dM = 0
	dN = base.B2i32(dM <= aK)
	if dN == dM {
		goto bd
	}
	dP = base.B2i32(uint32(aK) <= uint32(ap))
	if uint32(aK) <= uint32(ap) {
		C = cB
		d = ae
		B = ao
		P = aK
		u = ap
		K = dP
		f = af
		goto c
	}
	dQ = (aK - ap) * 9
	C = dQ + cB
	d = ae
	B = ao
	P = dQ
	u = ap
	K = dP
	f = af
	goto c
bb:
	C = 24
	d = ae
	B = ao
	P = bC
	u = aJ
	K = A
	f = af
	goto c
bd:
	dO = aK * -9
	C = dO + cB
	d = ae
	B = ao
	P = dO
	u = ap
	K = dN
	f = af
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	dX = 0
	dY = dX
	dZ = dX
	goto ae
af:
	bG = 1
	if e == 0 {
		goto be
	}
	d0 = 32
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	switch a8 {
	case 0, 3:
		C = d0
		d = aq
		B = bG
		P = a8
		u = ar
		K = A
		f = as
		goto c
	case 1, 2:
		d2 = a8
		goto bf
	default:
	}
	d1 = base.B2i32(a8 == 65533)
	if a8 == 65533 {
		C = d0
		d = aq
		B = bG
		P = d1
		u = ar
		K = A
		f = as
		goto c
	}
	d2 = d1
bf:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d3 = g5*9 + 25
	d4 = bG
	d5 = d2
	goto ag
be:
	C = 24
	d = aq
	B = bG
	P = a7
	u = ar
	K = A
	f = as
	goto c
ah:
	d6 = 0
	d7 = base.B2i32(d == d6)
	if d7 == d6 {
		goto bg
	}
	ea = C
	eb = d7
bh:
	bH = ea
	E = eb
	goto ai
bg:
	d8 = 1
	d9 = base.I32_div_u_s(C+d-d8, d)
	ea = d9 + C + d8
	eb = d9
	goto bh
aj:
	bI = 0
	g8 = m.G1
	if g8 == 2 {
		goto bi
	}
	bK = bI
	cC = bH
	ec = bI
	ed = bI
bj:
	hh = m.G1
	if hh == 2 {
		goto bk
	}
	ee = bI
bl:
	ho = m.G1
	if ho == 0 {
		goto bm
	}
	cD = ec
	cE = ed
bn:
	hr = m.G1
	ef = 0
	if base.B2i32(hr == ef)|base.B2i32(ee == ef) != 0 {
		goto bo
	}
	eg = bK
bp:
	hu = m.G1
	if hu == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hE = m.G1
	if hE == 1 {
		Q = bH
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = K
		Z = f
		aa = y
		ab = 4
		goto b
	}
	a9 = eh
	goto ak
bi:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 16
	hc = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	he = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = hd
	cC = he
	ec = hg
	ed = hf
	goto bj
br:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cD
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 16
	eh = 0
	goto p
bk:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ee = hn
	goto bl
bm:
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	hq = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	cD = hp
	cE = hq
	goto bn
bo:
	m.StepsLeft = b - 1
	hs = Fn9524(m, cD, bK, cC, cE)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto br
	}
	eg = hs
	goto bp
bq:
	eh = eg
	goto p
al:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a9
	ei = a9 + 16
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	if hG&32 != 0 {
		goto bs
	}
	ej = ei
bt:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	v = hJ
	h = ej
	goto am
bs:
	hH = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = hH
	goto bt
an:
	ek = hK
	goto ao
ap:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(H == 5) != 0 {
		goto bu
	}
	L = B
bv:
	hO = m.G1
	if hO == 0 {
		goto bw
	}
	bR = L
	goto aq
bu:
	m.StepsLeft = b - 1
	hM = Fn746(m, e, h, v, f)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		Q = v
		R = d
		S = B
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 5
		goto b
	}
	L = hM
	goto bv
bw:
	if L != 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	hP = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if hP < 0 {
		goto bx
	}
	switch f - 1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
		at = v
		au = h
	}
bA:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aL {
		goto bB
	}
	if at == 0 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hQ = 48
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(hQ)
	if at == 1 {
		k = at
		l = d
		n = L
		o = E
		p = au
		q = e
		i = c
		r = aL
		g = h
		s = f
		t = av
		goto a
	}
	hR = 46
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(hR)
	em = 2
	en = at - em
	eo = au + em
	if 0 <= aL {
		goto bC
	}
	ep = en
	eq = d
	er = eo
	bM = aL
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = ep
	bN = 9
	aM = eq
	ai = er
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 0 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	if d == 0 {
		goto q
	}
	if aM != 0 {
		goto q
	}
	hS = 32
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hS)
	if aw == 1 {
		k = aw
		l = d
		n = bN
		o = aM
		p = ai
		q = e
		i = c
		r = bM
		g = h
		s = f
		t = av
		goto a
	}
	hT = 48
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(hT)
	es = 2
	ew = aw - es
	ex = ai + es
bF:
	hV = base.I32_rem_u_s(aM+1, d)
	bO = ew
	bP = hV
	bQ = ex
bG:
	cG = bN - 1
	if cG != 0 {
		aw = bO
		bN = cG
		aM = bP
		ai = bQ
		goto bE
	}
	ey = bM + 1
	if ey != 0 {
		ep = bO
		eq = bP
		er = bQ
		bM = ey
		goto bD
	}
	aN = bO
	j = d
	bZ = cG
	aO = bP
	aP = bQ
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cF)
	el = 1
	at = v - el
	au = h + el
	goto bA
bx:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = u
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cF = 45
	goto k
bz:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cF = 43
	goto k
by:
	if v == 0 {
		k = v
		l = d
		n = L
		o = E
		p = h
		q = e
		i = c
		r = x
		g = h
		s = f
		t = y
		goto a
	}
	cF = 32
	goto k
bB:
	aN = at
	j = d
	bZ = L
	aO = d
	aP = au
	aQ = aL
	z = h
	aR = f
	w = av
	goto i
bC:
	aN = en
	j = d
	bZ = L
	aO = d
	aP = eo
	aQ = 0
	z = h
	aR = f
	w = av
	goto i
q:
	hU = 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hU)
	et = 1
	eu = aw - et
	ev = ai + et
	if d == 0 {
		bO = eu
		bP = aM
		bQ = ev
		goto bG
	}
	ew = eu
	ex = ev
	goto bF
ar:
	m.StepsLeft = b - 1
	Fn747(m, e, h, v, d, f)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		Q = v
		R = d
		S = bR
		T = E
		U = u
		V = e
		W = c
		X = x
		Y = h
		Z = f
		aa = y
		ab = 6
		goto b
	}
	goto as
at:
	ez = 0
	h0 = m.G1
	if h0 == 2 {
		goto bH
	}
	bY = ba
	cI = ez
	cJ = 1
bI:
	h8 = m.G1
	if h8 == 2 {
		goto bJ
	}
	cK = ez
bK:
	ig = m.G1
	eA = 0
	if base.B2i32(ig == eA)|base.B2i32(cK == eA) != 0 {
		goto bL
	}
	cL = bY
bM:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(cK == 1) != 0 {
		goto bN
	}
bO:
	il = m.G1
	if il == 0 {
		goto bP
	}
bQ:
	iv = m.G1
	if iv == 1 {
		Q = ba
		R = bS
		S = bT
		T = bU
		U = bV
		V = e
		W = c
		X = x
		Y = bW
		Z = bX
		aa = y
		ab = 7
		goto b
	}
	goto au
bH:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bY = h5
	cI = h6
	cJ = h7
	goto bI
r:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = eD
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eC
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 12
	goto bQ
bJ:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	cK = ie
	goto bK
bL:
	m.StepsLeft = b - 1
	ih = Fn10851(m, bY, cI, cJ)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		eC = bY
		eD = 0
		goto r
	}
	cL = ih
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn5257(m, cL)
	a = m.M
	b = m.StepsLeft
	eB = 1
	ik = m.G1
	if ik == eB {
		eC = cL
		eD = eB
		goto r
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if w != 0 {
		goto bR
	}
	c2 = aN
	c3 = aO
	c4 = aP
	ay = e
	cb = aQ
	az = aR
bS:
	if 0 < cb {
		goto bT
	}
	cf = c2
	cg = c3
	aU = c4
	ch = cb
bU:
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(iM)
	aV = aU - 1
	iN = base.B2i32(uint32(aV) <= uint32(z))
	if uint32(aV) <= uint32(z) {
		k = cf
		l = iN
		n = aV
		o = cg
		p = aU
		q = ay
		i = c
		r = ch
		g = z
		s = az
		t = w
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	e6 = base.B2i32(e5 != 46)
	if e5 != 46 {
		k = cf
		l = e6
		n = aV
		o = cg
		p = aU
		q = ay
		i = c
		r = ch
		g = z
		s = az
		t = w
		goto a
	}
	ci = cf
	c6 = e6
	c7 = aV
	c8 = cg
	cj = aU
	c9 = ay
	da = ch
	db = az
	goto ax
bR:
	eE = 1
	cN = aN
	cO = aO
	cP = aP
	bb = 0
	aj = aQ
	cQ = aR
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+16+bb<<2)))
	b1 = 100000000
	if aj <= 0 {
		cU = b1
		cV = cO
		goto s
	}
	if bb != 0 {
		cU = b1
		cV = cO
		goto s
	}
	if 99999999 < uint32(b0) {
		goto bW
	}
	eF = b1
	eG = 0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = eG + 1
	cR = base.I32_div_u_s(eF, int32(10))
	if uint32(b0) < uint32(cR) {
		eF = cR
		eG = eH
		goto bX
	}
	b2 = cR
	cS = eH
bY:
	if j != 0 {
		goto bZ
	}
	cT = cS
b0:
	if b2 == 0 {
		bc = cN
		eS = b2
		cZ = cT
		bd = cP
		b4 = b0
		b5 = cQ
		goto b1
	}
	cU = b2
	cV = cT
s:
	ak = cN
	ag = cU
	ax = cV
	ah = cP
	al = b0
	b3 = cQ
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 0
	if base.B2i32(al != eI)|(base.B2i32(uint32(bb) < uint32(w-eE))|base.B2i32(0 < aj)) == eI {
		goto b3
	}
	if ak == 0 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b3
		t = w
		goto a
	}
	if j == 0 {
		goto t
	}
	if ax != 0 {
		goto t
	}
	iz = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(iz)
	if ak == 1 {
		k = ak
		l = j
		n = ag
		o = ax
		p = ah
		q = al
		i = c
		r = aj
		g = z
		s = b3
		t = w
		goto a
	}
	iA = base.I32_div_u_s(al, ag)
	iB = iA + 48
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(iB)
	eJ = 2
	eN = ak - eJ
	eO = ah + eJ
b4:
	iE = base.I32_rem_u_s(ax+1, j)
	cW = eN
	cX = iE
	cY = eO
b5:
	eP = base.I32_rem_u_s(al, ag)
	eQ = base.B2i32(9 < uint32(ag))
	eR = base.I32_div_u_s(ag, int32(10))
	if 9 < uint32(ag) {
		ak = cW
		ag = eR
		ax = cX
		ah = cY
		al = eP
		b3 = eQ
		goto b2
	}
	bc = cW
	eS = eR
	cZ = cX
	bd = cY
	b4 = eP
	b5 = eQ
b1:
	c0 = aj - 1
	if c0 != 0 {
		b6 = bc
		b7 = cZ
		b8 = bd
		c1 = b4
		b9 = c0
		ca = b5
		goto u
	}
	if bc == 0 {
		k = bc
		l = j
		n = eS
		o = cZ
		p = bd
		q = b4
		i = c
		r = c0
		g = z
		s = b5
		t = w
		goto a
	}
	iF = 46
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(iF)
	eT = 1
	b6 = bc - eT
	b7 = j
	b8 = bd + eT
	c1 = b4
	b9 = 0
	ca = b5
u:
	eU = bb + 1
	if w != eU {
		cN = b6
		cO = b7
		cP = b8
		bb = eU
		aj = b9
		cQ = ca
		goto bV
	}
	c2 = b6
	c3 = b7
	c4 = b8
	ay = c1
	cb = b9
	az = ca
	goto bS
bW:
	b2 = b1
	cS = 0
	goto bY
bZ:
	iy = base.I32_rem_u_s(aj*9-cS, j)
	cT = j<<(uint(eE)%32) - iy
	goto b0
b3:
	b6 = ak
	b7 = ax
	b8 = ah
	c1 = al
	b9 = aj - 1
	ca = b3
	goto u
t:
	iC = base.I32_div_u_s(al, ag)
	iD = iC + 48
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(iD)
	eK = 1
	eL = ak - eK
	eM = ah + eK
	if j == 0 {
		cW = eL
		cX = ax
		cY = eM
		goto b5
	}
	eN = eL
	eO = eM
	goto b4
bT:
	eV = c2
	eW = c3
	eX = c4
	cc = cb
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = eV
	cd = 9
	aS = eW
	am = eX
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		k = aA
		l = j
		n = cd
		o = aS
		p = am
		q = ay
		i = c
		r = cc
		g = z
		s = az
		t = w
		goto a
	}
	if j == 0 {
		goto v
	}
	if aS != 0 {
		goto v
	}
	iG = 32
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(iG)
	if aA == 1 {
		k = aA
		l = j
		n = cd
		o = aS
		p = am
		q = ay
		i = c
		r = cc
		g = z
		s = az
		t = w
		goto a
	}
	iH = 48
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(iH)
	eY = 2
	e2 = aA - eY
	e3 = am + eY
b8:
	iJ = base.I32_rem_u_s(aS+1, j)
	aB = e2
	be = iJ
	aT = e3
b9:
	c5 = cd - 1
	if c5 != 0 {
		aA = aB
		cd = c5
		aS = be
		am = aT
		goto b7
	}
	ce = cc - 1
	if ce != 0 {
		eV = aB
		eW = be
		eX = aT
		cc = ce
		goto b6
	}
	iK = base.B2i32(aB == 0)
	if aB == 0 {
		k = aB
		l = iK
		n = c5
		o = be
		p = aT
		q = ay
		i = c
		r = ce
		g = z
		s = az
		t = w
		goto a
	}
	iL = 46
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(iL)
	e4 = 1
	cf = aB - e4
	cg = be
	aU = aT + e4
	ch = ce
	goto bU
v:
	iI = 48
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(iI)
	eZ = 1
	e0 = aA - eZ
	e1 = am + eZ
	if j == 0 {
		aB = e0
		be = aS
		aT = e1
		goto b9
	}
	e2 = e0
	e3 = e1
	goto b8
ay:
	ck = 0
	iP = m.G1
	if iP == 2 {
		goto ca
	}
	aC = cj
	cl = ci
	dc = 25343442
	cm = ck
	e7 = ck
	e8 = ck
cb:
	i0 = m.G1
	if i0 == 2 {
		goto cc
	}
	e9 = ck
cd:
	i7 = m.G1
	if i7 == 0 {
		goto ce
	}
	cn = e7
	D = e8
cf:
	i9 = m.G1
	if i9 == 0 {
		goto cg
	}
	de = cl
	df = cn
ch:
	jb = m.G1
	fe = 0
	if base.B2i32(jb == fe)|base.B2i32(e9 == fe) != 0 {
		goto ci
	}
	dg = df
cj:
	je = m.G1
	if je == 0 {
		goto ck
	}
cl:
	dh = dg
w:
	jh = m.G1
	if jh == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jr = m.G1
	if jr == 1 {
		Q = ci
		R = c6
		S = c7
		T = c8
		U = cj
		V = c9
		W = c
		X = da
		Y = z
		Z = db
		aa = w
		ab = 8
		goto b
	}
	fg = ff
	goto az
ca:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 24
	iT = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(aW)))
	iV = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	aC = iU
	cl = iV
	dc = iW
	cm = iX
	e7 = iZ
	e8 = iY
	goto cb
cn:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = 0
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aC
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = df
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 24
	ff = 0
	goto x
cc:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	e9 = i6
	goto cd
ce:
	i8 = m.G0
	fa = i8 - 32
	m.G0 = fa
	cn = base.B2i32(aC == 0)
	D = fa
	goto cf
cg:
	if cn == 0 {
		goto co
	}
	fc = cn
cp:
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	ja = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(ja)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4464
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fd
	if aC != 0 {
		goto cq
	}
	dd = fd
cr:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dd
	de = D + 4
	df = fc
	goto ch
co:
	fb = -1
	if cl <= 0 {
		dh = fb
		goto w
	}
	fc = fb
	goto cp
cq:
	dd = cl - 1
	goto cr
ci:
	m.StepsLeft = b - 1
	jc = Fn9411(m, de, dc, cm)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		goto cn
	}
	dg = jc
	goto cj
ck:
	if aC == 0 {
		dh = dg
		goto w
	}
	jf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(jf))) = uint8(jg)
	goto cl
cm:
	m.G0 = D + 32
	ff = dh
	goto x
aA:
	jt = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if g&3 == 0 {
		aY = g
		goto e
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ju == 0 {
		goto cs
	}
	co = g + 1
	if co&3 == 0 {
		aY = co
		goto e
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if jv == 0 {
		bf = co
		goto f
	}
	cp = g + 2
	if cp&3 == 0 {
		aY = cp
		goto e
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if jw == 0 {
		bf = cp
		goto f
	}
	fh = 3
	cq = g + fh
	if cq&fh == 0 {
		aY = cq
		goto e
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jx == 0 {
		bf = cq
		goto f
	}
	di = g + 4
	if di&3 != 0 {
		bf = di
		goto f
	}
	aY = di
e:
	fi = aY - 5
	fj = aY - 4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 4
	fl = fi + fk
	dj = fj + fk
	fm = *(*int32)(unsafe.Add(a, uint32(dj)))
	fn = -2139062144
	if (16843008-fm|fm)&fn == fn {
		fi = fl
		fj = dj
		goto ct
	}
	fo = fl
	dk = dj
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = 1
	fq = fo + fp
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if jy != 0 {
		fo = fq
		dk = dk + fp
		goto cu
	}
	bf = fq
f:
	fr = bf - g
cv:
	dl = jt
	dm = fr
	goto aB
cs:
	fr = 0
	goto cv
aC:
	m.StepsLeft = b - 1
	jA = Fn9527(m, dl, dm)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		Q = dl
		R = dm
		S = n
		T = o
		U = p
		V = q
		W = i
		X = r
		Y = g
		Z = s
		aa = t
		ab = 9
		goto b
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 16
	jD = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.G0 = i + 32
	m.StepsLeft = b
	return jD
}
func Fn2386(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ch, ci, cj, ck, cl, p, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var c, aZ, a0, a1, a2, a3, a4, a5, a6, cv, cw, cx, cy, cz, cA, cB int32
	var d, cC, cD, aA, aB, cE, cF, cG, cH, cI, a7, z, n, S, A, e int32
	var B, F, G, cJ, cK, T, cL, cM, U, cN, a8, cO, cP, aC, cQ, cR int32
	var cS, cT, cU, a9, ba, bb, cV, cW, V, cX, bc, cY, aD, cZ, aE, W int32
	var c0, bd, v, be, bf, c1, c2, c3, X, s, c4, c5, Y, c6, c7, c8 int32
	var aF, c9, da, db, dc, dd, bg, bh, bi, de, df, H, dg, dh, di, bj int32
	var bk, aG, aH, dj, bl, Z, dk, bm, I, bn, bo, dl, dm, J, K, dn int32
	var do, dp, aI, bp, bq, aa, L, dq, ab, dr, ds, ac, dt, du, ad, dv int32
	var dw, dx, aJ, dy, dz, br, dA, dB, bs, bt, bu, bv, aK, dC, dD, ae int32
	var dE, dF, bw, aL, dG, af, l, dH, bx, by, w, bz, dI, dJ, dK, t int32
	var ag, dL, dM, ah, dN, dO, dP, aM, dQ, dR, dS, dT, dU, bA, bB, bC int32
	var dV, dW, N, dX, dY, dZ, bD, aN, bE, aO, d0, ai, d1, bF, bG, O int32
	var bH, d2, bI, x, aj, d3, d4, d5, aP, ak, d6, d7, al, d8, aQ, bJ int32
	var P, bK, q, d9, am, ea, eb, an, ec, ed, ao, ee, ef, eg, aR, eh int32
	var ei, bL, ej, ek, bM, bN, bO, aS, bP, el, em, ap, en, eo, aT, bQ int32
	var ep, eq, aq, bR, bS, bT, y, er, es, et, ar, u, eu, ev, as, ew int32
	var ex, ey, aU, ez, eA, eB, eC, eD, bU, bV, bW, eE, eF, Q, eG, eH int32
	var eI, bX, bY, bZ, b0, eJ, eK, b1, b2, at, R, C, eL, eM, au, eN int32
	var eO, av, eP, eQ, eR, aV, eS, eT, eU, eV, eW, b3, b4, b5, eX, eY int32
	var aw, eZ, e0, b6, e1, aW, aX, e2, b7, b8, D, b9, e3, e4, e5, ax int32
	var E, e6, e7, ay, e8, e9, fa, aY, fb, fc, fd, fe, ff, ca, cb, cc int32
	var fg, fh, az, fi, fj, fk, fl, cd, ce, fm, fn, f, g, h, i, j int32
	var k, fo, fp, fq, fr, fs, ft, r, fu, fv, fw int32
	var cf, cg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cT, da, dc, dz, dA, dR, dT, ei, ej, eA, eC, eT, eV, fc, fe
	o = 0
	ch = m.G1
	if ch == 2 {
		goto c
	}
	c = l0
	aZ = o
	a0 = o
	a1 = o
	a2 = o
	a3 = o
	a4 = o
	a5 = o
	a6 = o
d:
	cv = m.G1
	if cv == 2 {
		goto e
	}
	d = o
f:
	cC = m.G1
	if cC == 0 {
		goto g
	}
	z = aZ
	n = a0
	S = a1
	A = a2
	e = a3
	B = a4
	F = a5
	G = a6
h:
	cJ = m.G1
	if cJ == 0 {
		goto i
	}
	T = S
j:
	cL = m.G1
	if cL == 0 {
		goto k
	}
	U = T
l:
	cN = m.G1
	a8 = 0
	if base.B2i32(cN == a8)|base.B2i32(d == a8) != 0 {
		goto m
	}
	aC = U
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	ba = aC
p:
	bb = ba
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	V = bb
s:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	aD = V
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	W = A
x:
	c0 = m.G1
	if W != 0 {
		goto y
	}
	bd = 1
z:
	if bd != 0 {
		goto A
	}
	bk = z
	aG = aD
	aH = W
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	Z = bk
D:
	dk = m.G1
	if dk == 0 {
		goto E
	}
	bm = Z
F:
	I = bm
	bn = aG
	bo = aH
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto H
	}
	J = bn
	K = bo
I:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	bp = I
M:
	bq = bp
	aa = J
	L = K
N:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	ab = base.B2i32(F == 0)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	ac = ab
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	ad = ac
T:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aJ = ad
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	bt = aJ
	bu = L
X:
	bv = bt
	aK = bu
Y:
	dC = m.G1
	if dC == 0 {
		goto Z
	}
	ae = bv
aa:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	bw = ae
	aL = aK
ad:
	dG = m.G1
	if dG == 0 {
		goto ae
	}
	af = bw
	l = aa
af:
	dH = m.G1
	if af != 0 {
		goto ag
	}
	bx = 1
ah:
	if bx != 0 {
		goto ai
	}
	aN = af
	bE = n
	aO = aL
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	ai = bE
al:
	d1 = m.G1
	if d1 == 0 {
		goto am
	}
	bF = ai
an:
	bG = aN
	O = bF
	bH = aO
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	x = bG
	aj = bH
aq:
	d3 = m.G1
	if d3 == 0 {
		goto ar
	}
	ak = aj
as:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
au:
	al = ak
b:
	d8 = m.G1
	if d8 == 0 {
		goto av
	}
	bJ = O
aw:
	P = x
	bK = bJ
	q = al
ax:
	d9 = m.G1
	if d9 != 0 {
		goto ay
	}
	am = base.B2i32(G == 0)
az:
	ea = m.G1
	if ea == 0 {
		goto aA
	}
	an = am
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	ao = an
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	aR = ao
aF:
	eh = m.G1
	if eh == 0 {
		goto aG
	}
	bN = P
	bO = aR
aH:
	aS = bN
	bP = bO
aI:
	el = m.G1
	if el == 0 {
		goto aJ
	}
	ap = bP
aK:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	aT = aS
	bQ = ap
aN:
	ep = m.G1
	eq = m.G1
	if eq != 0 {
		goto aO
	}
	aq = base.B2i32(e == 0)
aP:
	if aq != 0 {
		goto aQ
	}
	bR = 1
aR:
	if bR != 0 {
		goto aS
	}
	bY = aT
	bZ = aq
	b0 = e
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
	at = bY
	R = bZ
	C = b0
aV:
	eL = m.G1
	if eL == 0 {
		goto aW
	}
	au = at
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	av = au
aZ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	aV = av
a1:
	eS = m.G1
	if eS == 0 {
		goto a2
	}
	b4 = aV
a3:
	b5 = b4
a4:
	eX = m.G1
	if eX == 0 {
		goto a5
	}
	aw = b5
a6:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 15) != 0 {
		goto a7
	}
a8:
	b6 = aw
a9:
	e1 = m.G1
	if e1 == 0 {
		goto ba
	}
	aX = b6
bb:
	e2 = m.G1
	if aX != 0 {
		goto bc
	}
	b7 = 1
bd:
	if b7 != 0 {
		goto be
	}
bf:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
bh:
	m.StepsLeft = b
	return
c:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	co = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cm
	aZ = cu
	a0 = cn
	a1 = cp
	a2 = co
	a3 = cq
	a4 = cr
	a5 = cs
	a6 = ct
	goto d
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = k
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = G
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 36
	m.StepsLeft = b
	return
e:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d = cB
	goto f
g:
	cD = m.G0
	aA = cD - 576
	m.G0 = aA
	aB = 0
	base.MemoryFill(m, aA+8, aB, int32(568))
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cf
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cf
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = cG
	n = cF
	S = base.B2i32(a7 == aB)
	A = a7
	e = cI
	B = aA
	F = cE
	G = cH
	goto h
i:
	if S != 0 {
		aD = S
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	T = base.B2i32(cK == 0)
	goto j
k:
	if T != 0 {
		bb = T
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, _consts[30]))
	U = cM
	goto l
m:
	m.StepsLeft = b - 1
	cO = m.T0[U].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = z
		g = n
		h = U
		i = A
		j = e
		k = 0
		goto a
	}
	aC = cO
	goto n
o:
	cR = 28484856
	cS = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cS - aC
	cT = 28484892
	cU = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = cU - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a9
	ba = a9
	goto p
r:
	cW = *(*int32)(unsafe.Add(a, _consts[33]))
	V = cW
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cY = m.G1
	if cY == bc {
		f = z
		g = n
		h = V
		i = A
		j = e
		k = bc
		goto a
	}
	goto u
w:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	W = base.B2i32(z == aE)
	goto x
y:
	bd = c0
	goto z
A:
	v = z
	be = aD
	bf = W
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto bj
	}
	X = be
	s = bf
bk:
	c4 = m.G1
	if c4 == 0 {
		goto bl
	}
	Y = X
bm:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 2) != 0 {
		goto bn
	}
	aF = Y
bo:
	c9 = m.G1
	if c9 == 0 {
		goto bp
	}
	bh = aF
bq:
	bi = bh
br:
	de = m.G1
	if de == 0 {
		goto bs
	}
	H = bi
bt:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 3) != 0 {
		goto bu
	}
bv:
	di = m.G1
	if di == 0 {
		goto bw
	}
	bj = v
bx:
	bk = bj
	aG = H
	aH = s
	goto B
bj:
	c2 = *(*int32)(unsafe.Add(a, _consts[29]))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	X = base.B2i32(c2 == 0)
	s = c3
	goto bk
bl:
	if X != 0 {
		bi = X
		goto br
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = c5
	goto bm
bn:
	m.StepsLeft = b - 1
	c7 = m.T0[Y].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = v
		g = n
		h = Y
		i = s
		j = e
		k = 2
		goto a
	}
	aF = c7
	goto bo
bp:
	da = 28484856
	db = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = db - aF
	dc = 28484892
	dd = *(*int32)(unsafe.Add(a, _consts[32]))
	bg = dd - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bg
	bh = bg
	goto bq
bs:
	df = *(*int32)(unsafe.Add(a, _consts[33]))
	H = df
	goto bt
bu:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = v
		g = n
		h = H
		i = s
		j = e
		k = 3
		goto a
	}
	goto bv
bw:
	if s != 0 {
		v = s
		be = H
		bf = s
		goto bi
	}
	bj = s
	goto bx
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	Z = base.B2i32(n == bl)
	goto D
E:
	if Z != 0 {
		bq = Z
		aa = aG
		L = aH
		goto N
	}
	bm = n
	goto F
H:
	dm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = dm
	K = B + 8
	goto I
J:
	m.StepsLeft = b - 1
	Fn2271(m, K, J)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		f = I
		g = n
		h = J
		i = K
		j = e
		k = 4
		goto a
	}
	goto K
L:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	if aI != 0 {
		I = aI
		bn = J
		bo = K
		goto G
	}
	bp = aI
	goto M
O:
	ab = bq
	goto P
Q:
	if ab != 0 {
		bw = ab
		aL = L
		goto ad
	}
	ds = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = base.B2i32(ds == 0)
	goto R
S:
	if ac != 0 {
		bv = ac
		aK = L
		goto Y
	}
	du = *(*int32)(unsafe.Add(a, _consts[30]))
	ad = du
	goto T
U:
	m.StepsLeft = b - 1
	dw = m.T0[ad].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		f = ad
		g = n
		h = aa
		i = L
		j = e
		k = 5
		goto a
	}
	aJ = dw
	goto V
W:
	dz = 28484856
	br = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = br - aJ
	dA = 28484892
	dB = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = dB - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bs
	bt = bs
	bu = br
	goto X
Z:
	dD = *(*int32)(unsafe.Add(a, _consts[33]))
	ae = dD
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = ae
		g = n
		h = aa
		i = aK
		j = e
		k = 6
		goto a
	}
	goto ac
ae:
	af = base.B2i32(n == 0)
	l = c + 8
	goto af
ag:
	bx = dH
	goto ah
ai:
	by = af
	w = n
	bz = aL
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto bz
	}
	t = by
	ag = bz
bA:
	dL = m.G1
	if dL == 0 {
		goto bB
	}
	ah = ag
bC:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 7) != 0 {
		goto bD
	}
	aM = ah
bE:
	dQ = m.G1
	if dQ == 0 {
		goto bF
	}
	bB = aM
bG:
	bC = bB
bH:
	dV = m.G1
	if dV == 0 {
		goto bI
	}
	N = bC
bJ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(d == 8) != 0 {
		goto bK
	}
bL:
	dZ = m.G1
	if dZ == 0 {
		goto bM
	}
	bD = w
bN:
	aN = t
	bE = bD
	aO = N
	goto aj
bz:
	dJ = *(*int32)(unsafe.Add(a, _consts[29]))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	t = dK
	ag = base.B2i32(dJ == 0)
	goto bA
bB:
	if ag != 0 {
		bC = ag
		goto bH
	}
	dM = *(*int32)(unsafe.Add(a, _consts[30]))
	ah = dM
	goto bC
bD:
	m.StepsLeft = b - 1
	dO = m.T0[ah].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = t
		g = w
		h = l
		i = ah
		j = e
		k = 7
		goto a
	}
	aM = dO
	goto bE
bF:
	dR = 28484856
	dS = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = dS - aM
	dT = 28484892
	dU = *(*int32)(unsafe.Add(a, _consts[32]))
	bA = dU - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bA
	bB = bA
	goto bG
bI:
	dW = *(*int32)(unsafe.Add(a, _consts[33]))
	N = dW
	goto bJ
bK:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = t
		g = w
		h = l
		i = N
		j = e
		k = 8
		goto a
	}
	goto bL
bM:
	if t != 0 {
		by = t
		w = t
		bz = N
		goto by
	}
	bD = t
	goto bN
ak:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cg
	*(*int64)(unsafe.Add(a, uint32(l))) = cg
	ai = base.B2i32(e == 0)
	goto al
am:
	if ai != 0 {
		P = aN
		bK = ai
		q = aO
		goto ax
	}
	bF = e
	goto an
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	x = bI
	aj = base.B2i32(bI == 0)
	goto aq
ar:
	if aj != 0 {
		al = aj
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+560))
	if d4 == 0 {
		goto bO
	}
bP:
	ak = B + 8
	goto as
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	aP = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aP
	if aP != 0 {
		al = aP
		goto b
	}
	goto bP
at:
	m.StepsLeft = b - 1
	Fn2272(m, ak, x)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = x
		g = O
		h = l
		i = ak
		j = e
		k = 9
		goto a
	}
	goto au
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ != 0 {
		bG = x
		O = aQ
		bH = al
		goto ao
	}
	bJ = aQ
	goto aw
ay:
	am = bK
	goto az
aA:
	if am != 0 {
		aT = P
		bQ = am
		goto aN
	}
	eb = *(*int32)(unsafe.Add(a, _consts[29]))
	an = base.B2i32(eb == 0)
	goto aB
aC:
	if an != 0 {
		aS = P
		bP = an
		goto aI
	}
	ed = *(*int32)(unsafe.Add(a, _consts[30]))
	ao = ed
	goto aD
aE:
	m.StepsLeft = b - 1
	ef = m.T0[ao].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = P
		g = ao
		h = l
		i = q
		j = e
		k = 10
		goto a
	}
	aR = ef
	goto aF
aG:
	ei = 28484856
	bL = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bL - aR
	ej = 28484892
	ek = *(*int32)(unsafe.Add(a, _consts[32]))
	bM = ek - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bM
	bN = bL
	bO = bM
	goto aH
aJ:
	em = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = em
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = aS
		g = ap
		h = l
		i = q
		j = e
		k = 11
		goto a
	}
	goto aM
aO:
	aq = bQ
	goto aP
aQ:
	bR = ep
	goto aR
aS:
	bS = aT
	bT = aq
	y = e
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto bR
	}
	ar = bS
	u = bT
bS:
	eu = m.G1
	if eu == 0 {
		goto bT
	}
	as = ar
bU:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 12) != 0 {
		goto bV
	}
	aU = as
bW:
	ez = m.G1
	if ez == 0 {
		goto bX
	}
	bV = aU
bY:
	bW = bV
bZ:
	eE = m.G1
	if eE == 0 {
		goto b0
	}
	Q = bW
b1:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 13) != 0 {
		goto b2
	}
b3:
	eI = m.G1
	if eI == 0 {
		goto b4
	}
	bX = y
b5:
	bY = Q
	bZ = u
	b0 = bX
	goto aT
bR:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	et = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = base.B2i32(et == 0)
	u = es
	goto bS
bT:
	if ar != 0 {
		bW = ar
		goto bZ
	}
	ev = *(*int32)(unsafe.Add(a, _consts[30]))
	as = ev
	goto bU
bV:
	m.StepsLeft = b - 1
	ex = m.T0[as].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = as
		g = u
		h = l
		i = q
		j = y
		k = 12
		goto a
	}
	aU = ex
	goto bW
bX:
	eA = 28484856
	eB = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = eB - aU
	eC = 28484892
	eD = *(*int32)(unsafe.Add(a, _consts[32]))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bU
	bV = bU
	goto bY
b0:
	eF = *(*int32)(unsafe.Add(a, _consts[33]))
	Q = eF
	goto b1
b2:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = Q
		g = u
		h = l
		i = q
		j = y
		k = 13
		goto a
	}
	goto b3
b4:
	if u != 0 {
		bS = Q
		bT = u
		y = u
		goto bQ
	}
	bX = u
	goto b5
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	at = base.B2i32(b2 == b1)
	R = eK
	C = b2
	goto aV
aW:
	if at != 0 {
		b6 = at
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, _consts[29]))
	au = base.B2i32(eM == 0)
	goto aX
aY:
	if au != 0 {
		b5 = au
		goto a4
	}
	eO = *(*int32)(unsafe.Add(a, _consts[30]))
	av = eO
	goto aZ
a0:
	m.StepsLeft = b - 1
	eQ = m.T0[av].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		f = av
		g = R
		h = l
		i = q
		j = C
		k = 14
		goto a
	}
	aV = eQ
	goto a1
a2:
	eT = 28484856
	eU = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = eU - aV
	eV = 28484892
	eW = *(*int32)(unsafe.Add(a, _consts[32]))
	b3 = eW - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = b3
	b4 = b3
	goto a3
a5:
	eY = *(*int32)(unsafe.Add(a, _consts[33]))
	aw = eY
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = aw
		g = R
		h = l
		i = q
		j = C
		k = 15
		goto a
	}
	goto a8
ba:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aW
	aX = base.B2i32(R == aW)
	goto bb
bc:
	b7 = e2
	goto bd
be:
	b8 = aX
	D = R
	b9 = C
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto b7
	}
	ax = b8
	E = b9
b8:
	e6 = m.G1
	if e6 == 0 {
		goto b9
	}
	ay = ax
ca:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 16) != 0 {
		goto cb
	}
	aY = ay
cc:
	fb = m.G1
	if fb == 0 {
		goto cd
	}
	cb = aY
ce:
	cc = cb
cf:
	fg = m.G1
	if fg == 0 {
		goto cg
	}
	az = cc
ch:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 17) != 0 {
		goto ci
	}
cj:
	fk = m.G1
	if fk == 0 {
		goto ck
	}
cl:
	goto bf
b7:
	e4 = *(*int32)(unsafe.Add(a, uint32(D)))
	e5 = *(*int32)(unsafe.Add(a, _consts[29]))
	ax = base.B2i32(e5 == 0)
	E = e4
	goto b8
b9:
	if ax != 0 {
		cc = ax
		goto cf
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[30]))
	ay = e7
	goto ca
cb:
	m.StepsLeft = b - 1
	e9 = m.T0[ay].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		f = ay
		g = D
		h = l
		i = q
		j = E
		k = 16
		goto a
	}
	aY = e9
	goto cc
cd:
	fc = 28484856
	fd = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = fd - aY
	fe = 28484892
	ff = *(*int32)(unsafe.Add(a, _consts[32]))
	ca = ff - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ca
	cb = ca
	goto ce
cg:
	fh = *(*int32)(unsafe.Add(a, _consts[33]))
	az = fh
	goto ch
ci:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = az
		g = D
		h = l
		i = q
		j = E
		k = 17
		goto a
	}
	goto cj
ck:
	if E != 0 {
		b8 = az
		D = E
		b9 = E
		goto b6
	}
	goto cl
bg:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cd
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c)+78)))
	if ce&1 != 0 {
		goto cm
	}
cn:
	fn = ce & 65526
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(fn)
	m.G0 = B + 576
	goto bh
cm:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fm + 1
	goto cn
}
func Fn2491(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var q, j, ap, aq, B, ar, r, as, at, C, s, au, D, av, E, F int64
	var aw, ax, ay, d, g, G, az, aA, aB, H, I, t, J, aC, aD, c int64
	var bl, bm, bn, bo, aE, aF, aG, u, aH, K, aI, aJ, e, aK, aL, v int64
	var L, N, aM, O, h, P, f, aN, aO, i int64
	var k, bp, aP, Q, bq, aQ, br, bs, R, bt, bu, bv, aR, w, aS, bw int32
	var aT, bx, by, bz, bA, bB, aU, bC, aV, bD, aW, aX, bE, bF, bG, S int32
	var T, bH, U, aY, V, bI, aZ, a0, W, bJ, X, x, a1, bK, bL, a2 int32
	var bM, bN, Y, a3, bO, bP, bQ, a4, a5, a6, y, Z, bR, bS, bT, aa int32
	var ab, bU, bV, a7, a8, bW, bX, a9, ac, ba, bY, ad, ae, bZ, b0, af int32
	var b1, b2, z, A, l, bb, bc, bd, b3, be, ag, n, ah, ai, bf, aj int32
	var ak, bg, al, bh, o, bi, bj, bk, b4, am, an, p, b5, ao, b6, b7 int32
	q = 0
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))))
	switch bp {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 27:
		e = j
		goto b
	case 3:
		goto h
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 18:
		goto K
	case 19:
		goto L
	case 20:
		goto M
	case 21:
		goto N
	case 22:
		goto O
	case 23:
		goto P
	case 24:
		goto Q
	case 25:
		goto R
	case 26:
		goto S
	default:
	case 29:
		goto T
	case 30:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
a:
	i = 1
c:
	m.StepsLeft = b
	return i
d:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[35]))))
	if b5&70 == 0 {
		i = f
		goto c
	}
	ao = base.I32_wrap_i64(f) + l0 + 1
	aN = f
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	aO = aN + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[35]))))
	if b7&70 != 0 {
		ao = ao + 1
		aN = aO
		goto V
	}
	i = aO
	goto c
f:
	z = 0
	v = q
	A = aX
	l = aW
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((A-58)&255) <= 245 {
		goto X
	}
	bd = l
Y:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+(l0+1)))))
	z = z + 1
	v = v + 1
	A = b3
	l = bd
	goto W
b:
	af = l0 + base.I32_wrap_i64(e)
	aK = e - 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = aK + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[35]))))
	if b2&70 != 0 {
		af = af + 1
		aK = aL
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aL
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 110
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return 0
U:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bZ != 187 {
		e = j
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b0 != 191 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return 3
v:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bX != 39 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 155
	a9 = l0 + 1
	aG = 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aG + 1
	ac = a9 + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[35]))))
	if bY&8 != 0 {
		a9 = ac
		aG = u
		goto aa
	}
	if ba == 39 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	ad = ac
	K = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 0 {
		goto j
	}
	if ae == 39 {
		goto j
	}
	ad = ad + 1
	K = K + 1
	goto ad
w:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[34]))))
	if 2 < uint32(bN) {
		e = j
		goto b
	}
	Y = l0 + 2
	aD = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aD + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[34]))))
	if uint32(bO) < 3 {
		Y = Y + 1
		aD = c
		goto ae
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[35]))))
	if bP&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(c)-1))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[36]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[36]))))
	bn = base.I64_rem_s(bl*3^bm<<2^c, int64(127))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bn))+uint32(_consts[37]))))
	if a5 != 0 {
		goto ag
	}
k:
	m.StepsLeft = b
	return c
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aZ == 0 {
		goto ah
	}
	a0 = aZ
	d = 1
	g = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = a0 & 255
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	if bJ&70 != 0 {
		goto aj
	}
	if W != 40 {
		goto l
	}
	if g <= 0 {
		goto l
	}
	X = l0 + base.I32_wrap_i64(d) + 1
	G = d + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if x == 0 {
		goto al
	}
	az = G + 1
	if x != 41 {
		goto am
	}
an:
	if x == 41 {
		i = az
		goto c
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return G
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	V = l0 + 1
	ax = q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 246 <= uint32((bI-58)&255) {
		V = V + 1
		ax = ay
		goto ao
	}
	i = ay
	goto c
ap:
	U = l0 + 1
	F = 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY == 0 {
		goto ar
	}
	aw = F + 1
	if aY != 93 {
		U = U + 1
		F = aw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return aw
h:
	aW = 156
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX != 48 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bE|32 != 120 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[35]))))
	if bG&8 == 0 {
		goto f
	}
	S = l0 + 3
	E = 3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[35]))))
	if bH&8 == 0 {
		goto at
	}
au:
	S = S + 1
	E = E + 1
	goto as
S:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 245 < uint32((bD-58)&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 142
	goto a
av:
	if k == 39 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return s
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return av
ax:
	C = 1
	aU = aP
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aU&255 {
		goto az
	}
	au = C
aA:
	D = au + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(D)))))
	if aV != 0 {
		C = D
		aU = aV
		goto ay
	}
	av = D
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 115
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 103
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	goto a
C:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bB != 124 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 112
	m.StepsLeft = b
	return 2
H:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bA != 61 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
F:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bz - 61 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch by - 60 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 54
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bx == 61 {
		goto aI
	}
	at = 1
aJ:
	m.StepsLeft = b
	return at
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 111
	goto a
I:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bv != 42 {
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aR == 0 {
		goto i
	}
	w = l0 + 3
	r = 3
	aS = aR
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS&255 == 42 {
		goto aL
	}
aM:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aT == 0 {
		as = r
		goto n
	}
	w = w + 1
	r = r + 1
	aS = aT
	goto aK
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 109
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 107
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 22
	goto a
D:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bs - 45 {
	case 0:
		goto aN
	default:
	case 17:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 108
	goto a
z:
	Q = l0 + 1
	ap = q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aQ = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[35]))))
	if br&aQ != 0 {
		Q = Q + aQ
		ap = aq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	m.StepsLeft = b
	return aq
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aP != 0 {
		goto ax
	}
	av = 1
	goto m
B:
	if k != 93 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	m.StepsLeft = b
	return 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 113
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bu == 62 {
		goto aQ
	}
	ar = 2
aR:
	m.StepsLeft = b
	return ar
aN:
	R = l0 + 2
	B = 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch bt {
	case 0, 10:
		goto aT
	default:
	}
	R = R + 1
	B = B + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return B
aQ:
	ar = 3
	goto aR
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	m.StepsLeft = b
	return as
aU:
	as = r + 1
	goto n
aL:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw == 47 {
		goto aU
	}
	goto aM
aI:
	at = 2
	goto aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 105
	m.StepsLeft = b
	return 2
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	m.StepsLeft = b
	return 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 56
	m.StepsLeft = b
	return 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 106
	m.StepsLeft = b
	return 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 58
	m.StepsLeft = b
	return 2
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 104
	goto a
az:
	s = C + 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(s)))))
	if bC != k {
		goto av
	}
	au = s
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 118
	m.StepsLeft = b
	return s
at:
	if T != 95 {
		f = E
		p = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return F
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	m.StepsLeft = b
	return aC
ah:
	aC = 1
	goto o
aV:
	if J != 0 {
		i = t
		goto c
	}
	aC = t
	goto o
g:
	goto aV
p:
	I = aB + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(I)))))
	if a2 != 0 {
		a0 = a2
		d = I
		g = H
		goto ai
	}
	t = I
	J = H
	goto g
aj:
	aB = d
	H = g + 1
	goto p
l:
	if W != 58 {
		t = d
		J = g
		goto g
	}
	aA = d + 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(aA)))))
	if bL != 58 {
		t = d
		J = g
		goto g
	}
	aB = aA
	H = g
	goto p
am:
	a1 = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	if bK&a1 == 0 {
		X = X + a1
		G = az
		goto ak
	}
	goto an
af:
	e = c + 1
	goto b
q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bW
	goto k
ag:
	a6 = a5
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = a6 & 255
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))))
	if c != bo {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[40]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[41]))))
	if a4&223 != bR {
		goto e
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[42]))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bS != bT&223 {
		goto e
	}
	if c < 3 {
		goto q
	}
	aa = Z + 27711570
	ab = l0 + 2
	aE = c - 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bU != bV&223 {
		goto e
	}
	a7 = 1
	aF = aE - 1
	if aF != 0 {
		aa = aa + a7
		ab = ab + a7
		aE = aF
		goto aX
	}
	goto q
e:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[43]))))
	if a8 != 0 {
		a6 = a8
		goto aW
	}
	goto k
r:
	m.StepsLeft = b
	return aJ + aI
ab:
	aH = 1
	if u&aH == 0 {
		aI = u
		aJ = aH
		goto r
	}
	goto ac
aY:
	aI = K
	aJ = base.I64_extend_i32_u(base.B2i32(ae != 0))
	goto r
j:
	goto aY
s:
	if (o|32)&255 != 101 {
		f = h
		p = o
		goto d
	}
	bj = l0 + bh
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+1))))
	if uint32((bk-58)&255) <= 245 {
		goto aZ
	}
a0:
	if bi == 156 {
		goto a1
	}
a2:
	am = base.I32_wrap_i64(h) + l0 + 2
	P = h + 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((an-58)&255) <= 245 {
		goto a4
	}
a5:
	am = am + 1
	P = P + 1
	goto a3
t:
	n = be
	N = v
	ai = 154
	aj = l
	ag = n
	L = N
	ah = ai
	bf = aj
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 0 {
		goto a6
	}
	ak = base.I32_wrap_i64(L)
	aM = L
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = ak + 1
	O = aM + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(l0+1)))))
	if 245 < uint32((al-58)&255) {
		ak = bg
		aM = O
		goto a7
	}
	if al&255 != 95 {
		bh = bg
		h = O
		o = al
		bi = bf
		goto s
	}
	n = 0
	N = O
	ai = 183
	ag = n
	L = N
	ah = ai
	goto u
a8:
	be = 1
	goto t
X:
	bb = A & 255
	if bb == 95 {
		bc = 183
		*(*int32)(unsafe.Add(a, uint32(l1))) = bc
		bd = bc
		goto Y
	}
	if bb != 46 {
		bh = z
		h = v
		o = A
		bi = l
		goto s
	}
	if l != 156 {
		goto a8
	}
	be = 0
	goto t
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	n = 1
	aj = ah
	ag = n
	bf = aj
	goto u
aZ:
	switch bk - 43 {
	case 0, 2:
	default:
		f = h
		p = o
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+2))))
	if uint32((b4-58)&255) < 246 {
		f = h
		p = o
		goto d
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 154
	goto a2
a4:
	if an&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 183
		goto a5
	}
	f = P
	p = an
	goto d
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b3 = 28485252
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
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[36]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[36]))))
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
	d5 = Fn2303(m, c, l)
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
	Fn2275(m, c, e)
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
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	at = base.B2i32(en == 0)
	goto M
N:
	if at != 0 {
		cy = at
		a9 = y
		goto T
	}
	ep = *(*int32)(unsafe.Add(a, _consts[30]))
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
	eu = 28484856
	ev = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ev - a8
	ew = 28484892
	ex = *(*int32)(unsafe.Add(a, _consts[32]))
	cw = ex - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = cw
	cx = cw
	goto S
U:
	ez = *(*int32)(unsafe.Add(a, _consts[33]))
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
	eG = Fn2303(m, c, 40)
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
	eM = Fn2351(m, f, d, -1, cA, 0)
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
	eT = Fn2296(m, f, 2)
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
	Fn2415(m, f)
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
	cX = 28485252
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[36]))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[36]))))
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
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[44]))))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if aE != 0 {
		goto bu
	}
	dg = c + 460
	bz = c + 464
bv:
	dh = 28485252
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
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[36]))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[36]))))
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
	Fn2347(m, I, 25207483, J)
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
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, eK, eL, eM, eN, eO, B, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, c, d, C, cz, ar, as, at, cA, aR, S, L, e0, e1, e2 int32
	var e3, e4, e5, e6, j, e7, e8, cB, e9, aS, e, fa, fb, cC, cD, aT int32
	var bM, fc, cE, cF, ae, cG, au, cH, av, fd, cI, fe, aU, af, ff, aV int32
	var fg, cJ, fh, fi, cK, fj, cL, cM, fk, cN, cO, cP, aw, fl, cQ, aW int32
	var cR, cS, cT, cU, cV, aX, bN, aY, aZ, fm, fn, fo, a0, fp, a1, a2 int32
	var fq, cW, cX, ag, cY, cZ, T, ah, bO, c0, ax, c1, fr, c2, fs, ay int32
	var N, ft, a3, fu, fv, c3, fw, c4, fx, c5, fy, fz, c6, K, fA, c7 int32
	var a4, c8, c9, a5, a6, fB, fC, a7, bP, fD, bQ, da, bR, db, dc, dd int32
	var a8, a9, l, ba, D, h, f, fE, bS, bb, bT, fF, fG, de, bU, df int32
	var dg, fH, bc, bV, bd, fI, dh, bW, di, bX, be, bY, fJ, fK, dj, bZ int32
	var dk, b0, b1, dl, dm, b2, dn, do, bf, bg, ai, fL, dp, fM, fN, fO int32
	var fP, fQ, dq, fR, fS, U, dr, fT, fU, fV, fW, fX, fY, fZ, ds, f0 int32
	var f1, bh, f2, dt, f3, du, dv, b3, f4, dw, f5, f6, dx, dy, f7, f8 int32
	var f9, ga, gb, gc, gd, dz, ge, gf, gg, dA, gh, I, gi, O, gj, gk int32
	var i, gl, gm, gn, az, gp, dB, gq, gr, gs, dC, dD, gt, gu, gv, gw int32
	var V, gx, gy, gz, dE, b4, aA, P, gA, gB, gC, bi, gD, gE, b5, gF int32
	var dF, dG, gG, b6, bj, W, bk, gH, b7, gI, gJ, gK, gL, gM, aj, gN int32
	var gO, gP, gQ, gR, gS, X, bl, bm, bn, bo, b8, gT, gU, gV, gW, gX int32
	var gY, gZ, dH, g0, g1, dI, g2, aB, dJ, dK, g3, dL, g4, g5, b9, g6 int32
	var ca, g7, g8, Y, cb, g9, ha, hb, hc, hd, he, ak, hf, hg, hh, cc int32
	var hi, dM, hj, hk, cd, hl, dN, hm, dO, aC, bp, bq, hn, ho, hp, dP int32
	var hq, dQ, dR, aD, dS, dT, dU, dV, dW, hr, hs, dX, dY, dZ, ce, d0 int32
	var d1, d2, d3, d4, d5, ht, d6, cf, Q, br, bs, aE, Z, aa, hu, hv int32
	var bt, hw, d7, d8, d9, hx, hy, aF, al, am, R, hz, ea, hA, cg, hB int32
	var hC, hD, hE, hF, ch, hG, hH, hI, bu, aG, eb, hJ, hK, hL, hM, hN int32
	var hO, hP, ci, hQ, hR, hS, ec, hT, aH, ed, ee, hU, ef, eg, hV, hW int32
	var hX, hY, cj, hZ, eh, ei, h0, ej, h1, h2, ek, el, h3, h4, h5, h6 int32
	var h7, h8, ck, h9, ia, ib, ic, id, ie, ig, bv, ih, em, ii, ij, ik int32
	var il, bw, bx, im, en, in, io, ip, iq, ir, by, is, it, iu, iv, ab int32
	var bz, bA, cl, iw, ix, iy, iz, iA, iB, iC, eo, iD, iE, ep, iF, aI int32
	var eq, er, iG, es, cm, iH, iI, cn, iJ, co, iK, iL, an, cp, iM, iN int32
	var iO, iP, iQ, iR, bB, iS, iT, iU, cq, iV, et, bC, bD, bE, bF, iW int32
	var iX, bG, iY, iZ, i0, k, g, E, n, F, G, o, p, A, i1, eu int32
	var ev, bH, ao, ap, i2, cr, i3, cs, i4, ew, i5, i6, bI, bJ, ac, aJ int32
	var aK, i7, ex, i8, ey, i9, ja, ct, jb, bK, jc, jd, aL, ez, eA, je int32
	var eB, eC, bL, eD, eE, jf, jg, jh, ji, jj, eF, eG, eH, cu, cv, cw int32
	var cx, jk, jl, jm, eI, ad, aM, aN, aO, aP, jn, aq, jo, jp, aQ, jq int32
	var jr, js, cy, jt, q, r, s, t, u, v, w, x, y, z, ju, jv int32
	var jw, jx, jy, jz, H, jA, jB, jC int32
	var eJ int64
	J = 0
	eK = m.G1
	if eK == 2 {
		goto o
	}
	c = l0
	d = l1
	C = l2
	cz = J
	ar = J
	as = J
	at = J
	cA = J
	aR = J
	S = J
	L = J
p:
	e0 = m.G1
	if e0 == 2 {
		goto q
	}
	j = J
r:
	e7 = m.G1
	if e7 == 0 {
		goto s
	}
	aS = cz
	e = cA
t:
	fa = m.G1
	if fa == 0 {
		goto u
	}
	aT = aS
	bM = aR
v:
	fc = m.G1
	if fc == 0 {
		goto w
	}
	cE = aT
	cF = as
x:
	ae = cE
	cG = ar
	au = cF
	cH = at
	av = bM
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = m.G1
	if fd == 0 {
		goto z
	}
	aU = cG
	af = cH
A:
	ff = m.G1
	if ff == 0 {
		goto B
	}
	aV = aU
C:
	fg = m.G1
	cJ = 0
	if base.B2i32(fg == cJ)|base.B2i32(j == cJ) != 0 {
		goto D
	}
	cK = aV
E:
	fj = m.G1
	if fj == 0 {
		goto F
	}
	cN = cK
	cO = av
G:
	cP = cN
	aw = cO
H:
	fl = m.G1
	if fl == 0 {
		goto I
	}
	cS = ae
	cT = cP
	cU = au
J:
	cV = cS
	aX = cT
	bN = cU
	aY = af
	aZ = aw
K:
	fm = m.G1
	if fm == 0 {
		goto L
	}
	a0 = cV
M:
	fp = m.G1
	if fp == 0 {
		goto N
	}
	cX = a0
	ag = aX
	cY = bN
	cZ = aZ
	T = S
O:
	ah = cX
	bO = cY
	c0 = aY
	ax = cZ
	c1 = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	ay = c0
	N = c1
R:
	ft = m.G1
	if ft == 0 {
		goto S
	}
	a3 = bO
T:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	c4 = a3
V:
	fx = m.G1
	if fx == 0 {
		goto W
	}
	c6 = c4
X:
	K = c6
Y:
	fA = m.G1
	if fA == 0 {
		goto Z
	}
	c9 = ah
	a5 = ay
	a6 = ax
aa:
	fB = m.G1
	if fB == 0 {
		goto ab
	}
	db = c9
	dc = ag
	dd = K
ac:
	a8 = db
	a9 = dc
	l = dd
	ba = a5
	D = a6
	h = T
	f = N
d:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	bc = a8
	bV = a9
	bd = ba
ae:
	fI = m.G1
	if fI == 0 {
		goto af
	}
	bf = bc
	bg = bV
	ai = bd
ag:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 2) != 0 {
		goto ah
	}
	I = D
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 3) != 0 {
		goto aj
	}
	i = bf
ak:
	gl = m.G1
	if gl == 0 {
		goto al
	}
	az = bg
am:
	gp = m.G1
	if az != 0 {
		goto an
	}
	dB = 1
ao:
	if dB != 0 {
		goto ap
	}
	dD = az
aq:
	gt = m.G1
	if gt == 0 {
		goto ar
	}
	b4 = dD
	aA = l
	P = ai
as:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(j == 5) != 0 {
		goto at
	}
	bi = b4
au:
	gD = m.G1
	if gD == 0 {
		goto av
	}
	bj = bi
	W = aA
	bk = h
aw:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 6) != 0 {
		goto ax
	}
	dM = bj
ay:
	hj = m.G1
	if hj == 0 {
		goto az
	}
	aC = dM
	bp = I
	bq = bk
aA:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(j == 7) != 0 {
		goto aB
	}
	dP = d
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
	dR = dP
	aD = i
	dS = aC
	dT = W
	dU = P
	dV = bp
	dW = bq
aE:
	hr = m.G1
	if hr == 0 {
		goto aF
	}
	dY = dS
	dZ = dU
aG:
	ce = dR
	d0 = aD
	d1 = dY
	d2 = dT
	d3 = dZ
	d4 = dV
	d5 = dW
aH:
	ht = m.G1
	if ht != 0 {
		goto aI
	}
	d6 = ce
aJ:
	cf = ce
	Q = d6
	br = d1
	bs = d2
	aE = d3
	Z = d4
	aa = d5
g:
	hu = m.G1
	if hu == 0 {
		goto aK
	}
	bt = cf
aL:
	hw = m.G1
	if hw == 0 {
		goto aM
	}
	aF = bt
	al = br
	am = bs
	R = aE
aN:
	hz = m.G1
	if al != 0 {
		goto aO
	}
	ea = 1
aP:
	if ea != 0 {
		goto aQ
	}
aR:
	ie = m.G1
	if ie == 0 {
		goto aS
	}
	bv = aF
aT:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(j == 9) != 0 {
		goto aU
	}
aV:
	ij = m.G1
	if ij == 0 {
		goto aW
	}
	bw = bv
	bx = al
aX:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(j == 10) != 0 {
		goto aY
	}
	et = bw
aZ:
	bC = et
	bD = bx
	bE = am
	bF = R
h:
	iW = m.G1
	if iW == 0 {
		goto a0
	}
	bG = c
a1:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(j == 11) != 0 {
		goto a2
	}
a3:
	i0 = m.G1
	if i0 == 0 {
		cy = Q
		goto i
	}
	k = bG
	g = bC
	E = Q
	n = bD
	F = bE
	G = bF
	o = Z
	p = aa
	A = f
b:
	i1 = m.G1
	if i1 == 0 {
		goto a4
	}
	bH = E
	ao = F
	ap = G
a5:
	i2 = m.G1
	if i2 == 0 {
		goto a6
	}
	bI = bH
	bJ = n
	ac = ao
	aJ = o
	aK = p
a7:
	i7 = m.G1
	if aK != 0 {
		goto a8
	}
	ex = 1
a9:
	if ex != 0 {
		goto ba
	}
	bK = bJ
bb:
	jc = m.G1
	if jc == 0 {
		goto bc
	}
	ez = bK
bd:
	eA = ez
be:
	je = m.G1
	if je == 0 {
		goto bf
	}
	eH = bI
	cu = eA
	cv = ac
	cw = aJ
	cx = aK
bg:
	jk = m.G1
	if jk == 0 {
		goto bh
	}
	eI = eH
bi:
	ad = eI
	aM = cu
	aN = cv
	aO = cw
	aP = cx
c:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(j == 13) != 0 {
		goto bj
	}
	aQ = ad
bk:
	jq = m.G1
	if jq == 0 {
		goto bl
	}
bm:
	cy = aQ
i:
	jt = m.G1
	if jt == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 44
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(B)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(B)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = eP
	d = eZ
	C = eQ
	cz = eR
	ar = eS
	as = eT
	at = eU
	cA = eV
	aR = eW
	S = eX
	L = eY
	goto p
a:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = z
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = y
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 44
	m.StepsLeft = b
	return 0
q:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	j = e6
	goto r
s:
	e8 = m.G0
	cB = e8 - 32
	m.G0 = cB
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	aS = e9 & 64
	e = cB
	goto t
u:
	if aS != 0 {
		k = c
		g = d
		E = aS
		n = ar
		F = as
		G = at
		o = aR
		p = S
		A = L
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+201)))
	if cC != 0 {
		k = c
		g = d
		E = cC
		n = ar
		F = as
		G = at
		o = aR
		p = S
		A = L
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	aT = base.B2i32(cD <= 0)
	bM = cD
	goto v
w:
	if aT != 0 {
		cV = aT
		aX = ar
		bN = as
		aY = at
		aZ = bM
		goto K
	}
	cE = C + 8
	cF = 0
	goto x
z:
	cI = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1458
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1459
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	fe = 6
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(fe)
	aU = base.B2i32(cI == 0)
	af = cI
	goto A
B:
	if aU != 0 {
		cP = aU
		aw = av
		goto H
	}
	aV = e + 4
	goto C
D:
	m.StepsLeft = b - 1
	fh = Fn2502(m, aV, af)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		q = c
		r = d
		s = ae
		t = aV
		u = au
		v = af
		w = av
		x = S
		y = L
		z = 0
		goto a
	}
	cK = fh
	goto E
F:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		k = c
		g = d
		E = ae
		n = cM
		F = au
		G = af
		o = av
		p = S
		A = L
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	cN = cM
	cO = fk
	goto G
I:
	cQ = ae + 16
	aW = au + 1
	cR = base.B2i32(aW < aw)
	if aW < aw {
		ae = cQ
		cG = cR
		au = aW
		cH = af
		av = aw
		goto y
	}
	cS = cQ
	cT = cR
	cU = aW
	goto J
L:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	a0 = fo
	goto M
N:
	if a0 != 0 {
		a8 = a0
		a9 = aX
		l = bN
		ba = aY
		D = aZ
		h = S
		f = L
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	fq = base.B2i32(a2 <= 0)
	if a2 <= 0 {
		a8 = fq
		a9 = aX
		l = a2
		ba = aY
		D = aZ
		h = a1
		f = L
		goto d
	}
	cW = a1 + 8
	cX = cW
	ag = cW
	cY = a2
	cZ = 0
	T = a1
	goto O
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1458
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1459
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	fs = 6
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(fs)
	ay = c2
	N = base.B2i32(c2 == 0)
	goto R
S:
	if N != 0 {
		K = bO
		goto Y
	}
	a3 = e + 4
	goto T
U:
	m.StepsLeft = b - 1
	fv = Fn2502(m, a3, ay)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fw = m.G1
	if fw == c3 {
		q = c
		r = d
		s = ah
		t = ag
		u = a3
		v = ay
		w = ax
		x = T
		y = N
		z = c3
		goto a
	}
	c4 = fv
	goto V
W:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	fy = base.B2i32(c5 == 0)
	if c5 == 0 {
		k = c
		g = d
		E = ah
		n = ag
		F = fy
		G = ay
		o = ax
		p = T
		A = N
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	c6 = fz
	goto X
Z:
	c7 = ah + 16
	a4 = ax + 1
	c8 = base.B2i32(a4 < K)
	if a4 < K {
		ah = c7
		bO = K
		c0 = c8
		ax = a4
		c1 = N
		goto P
	}
	c9 = c7
	a5 = c8
	a6 = a4
	goto aa
ab:
	fC = base.B2i32(K <= 0)
	if K <= 0 {
		a8 = fC
		a9 = ag
		l = K
		ba = a5
		D = a6
		h = T
		f = N
		goto d
	}
	a7 = ag
	bP = K
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	bQ = Fn3215(m, fD)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		k = c
		g = d
		E = bQ
		n = a7
		F = bP
		G = a5
		o = a6
		p = T
		A = N
		goto b
	}
	da = a7 + 16
	bR = bP - 1
	if bR != 0 {
		a7 = da
		bP = bR
		goto bo
	}
	db = bQ
	dc = da
	dd = bR
	goto ac
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < bS {
		goto bp
	}
	df = bS
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(dg)))
	bc = dg
	bV = fH
	bd = df
	goto ae
bp:
	bb = C + 8
	bT = bS
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+5)))
	de = fG & 2
	if de != 0 {
		k = c
		g = d
		E = bb
		n = de
		F = l
		G = bT
		o = D
		p = h
		A = f
		goto b
	}
	bU = bT - 1
	if bU != 0 {
		bb = bb + 16
		bT = bU
		goto br
	}
	df = bU
	goto bq
af:
	if bV == 0 {
		goto bs
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	dm = base.B2i32(dl == 0)
	if dl == 0 {
		dR = d
		aD = bc
		dS = dm
		dT = l
		dU = bd
		dV = D
		dW = h
		goto aE
	}
	k = c
	g = d
	E = bc
	n = dm
	F = l
	G = bd
	o = D
	p = h
	A = f
	goto b
j:
	bf = dn
	bg = do
	ai = 0
	goto ag
bt:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if b2 != 0 {
		k = c
		g = d
		E = b2
		n = b0
		F = l
		G = bZ
		o = D
		p = h
		A = f
		goto b
	}
	dn = b2
	do = b0
	goto j
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = 0
	bX = base.B2i32(bW <= di)
	if bX == di {
		goto bu
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	if b1 != 0 {
		k = c
		g = d
		E = b1
		n = bX
		F = l
		G = bW
		o = D
		p = h
		A = f
		goto b
	}
	dn = b1
	do = bX
	goto j
bu:
	be = dh + 8
	bY = bW
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(be)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+5)))
	dj = fK & 2
	if dj != 0 {
		k = c
		g = d
		E = be
		n = dj
		F = l
		G = bY
		o = D
		p = h
		A = f
		goto b
	}
	bZ = bY - 1
	dk = 0
	b0 = base.B2i32(bZ == dk)
	if b0 == dk {
		be = be + 16
		bY = bZ
		goto bv
	}
	goto bt
ah:
	dp = 0
	fM = m.G1
	if fM == 2 {
		goto bw
	}
	U = c
	dr = dp
bx:
	fT = m.G1
	if fT == 2 {
		goto by
	}
	ds = dp
bz:
	f0 = m.G1
	if f0 == 0 {
		goto bA
	}
	bh = dr
bB:
	f2 = m.G1
	if f2 == 0 {
		goto bC
	}
	b3 = bh
bD:
	f4 = m.G1
	dw = 0
	if base.B2i32(f4 == dw)|base.B2i32(ds == dw) != 0 {
		goto bE
	}
	dx = b3
bF:
	dy = dx
bG:
	f7 = m.G1
	if f7 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gh = m.G1
	if gh == 1 {
		q = c
		r = d
		s = bf
		t = bg
		u = l
		v = ai
		w = D
		x = h
		y = f
		z = 2
		goto a
	}
	I = dA
	goto ai
bw:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(dq)))
	fS = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	U = fR
	dr = fS
	goto bx
bI:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = U
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = b3
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	dA = 0
	goto k
by:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	ds = fZ
	goto bz
bA:
	f1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bh = f1
	goto bB
bC:
	if bh != 0 {
		dy = bh
		goto bG
	}
	dt = *(*int32)(unsafe.Add(a, uint32(U)+112))
	if dt == 0 {
		goto bJ
	}
	dv = dt
bK:
	b3 = dv
	goto bD
bJ:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+27)))
	du = f3 | 128
	*(*uint16)(unsafe.Add(a, uint32(U)+27)) = uint16(du)
	dv = du
	goto bK
bE:
	m.StepsLeft = b - 1
	f5 = Fn2503(m, U)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bI
	}
	dx = f5
	goto bF
bH:
	dA = dy
	goto k
aj:
	O = 0
	m.StepsLeft = b - 1
	gj = Fn3009(m, c, O, O, O, O, O, O, O, O)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		q = c
		r = d
		s = bf
		t = bg
		u = l
		v = ai
		w = I
		x = h
		y = f
		z = 3
		goto a
	}
	i = gj
	goto ak
al:
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+24)))
	az = gn & 16
	goto am
an:
	dB = gp
	goto ao
ap:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(j == 4) != 0 {
		goto bL
	}
	dC = az
bM:
	dD = dC
	goto aq
bL:
	m.StepsLeft = b - 1
	gr = Fn2917(m, c)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		q = c
		r = d
		s = i
		t = az
		u = l
		v = ai
		w = I
		x = h
		y = f
		z = 4
		goto a
	}
	dC = gr
	goto bM
ar:
	gu = base.B2i32(i == 0)
	if i == 0 {
		ce = d
		d0 = i
		d1 = gu
		d2 = l
		d3 = ai
		d4 = I
		d5 = h
		goto aH
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = gv
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gw)
	V = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	gx = 139
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gy | 512
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = 2
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(V)+21)))
	dE = gz | 64
	*(*uint16)(unsafe.Add(a, uint32(V)+21)) = uint16(dE)
	b4 = dE
	aA = V
	P = V + 8
	goto as
at:
	m.StepsLeft = b - 1
	gB = Fn3148(m, c, P, d, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		q = c
		r = d
		s = i
		t = b4
		u = aA
		v = P
		w = I
		x = h
		y = f
		z = 5
		goto a
	}
	bi = gB
	goto au
av:
	gE = base.B2i32(bi == 0)
	if bi == 0 {
		cf = d
		Q = i
		br = gE
		bs = aA
		aE = P
		Z = I
		aa = h
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	gF = *(*int32)(unsafe.Add(a, uint32(I)+108))
	dF = 1
	dG = gF + dF
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = dG
	gG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = gG + dF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b6
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b6
	bj = b6
	W = b5
	bk = dG
	goto aw
ax:
	b7 = 0
	gI = m.G1
	if gI == 2 {
		goto bN
	}
	X = I
	bl = 11
	bm = bj
	bn = b7
	bo = bk
	b8 = b7
bO:
	gT = m.G1
	if gT == 2 {
		goto bP
	}
	dH = b7
bQ:
	g0 = m.G1
	g1 = m.G1
	if g1 != 0 {
		goto bR
	}
	dI = *(*int32)(unsafe.Add(a, uint32(X)+108))
	g2 = *(*int32)(unsafe.Add(a, uint32(X)+112))
	aB = dI
	dJ = base.B2i32(dI < g2)
bS:
	if dJ != 0 {
		goto bT
	}
	dK = 1
bU:
	if dK != 0 {
		goto bV
	}
	ca = X
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hi = m.G1
	if hi == 1 {
		q = c
		r = d
		s = i
		t = bj
		u = W
		v = P
		w = I
		x = bk
		y = f
		z = 6
		goto a
	}
	dM = cc
	goto ay
bN:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 24
	gM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	X = gN
	bl = gO
	bm = gP
	bn = gQ
	bo = gR
	b8 = gS
	goto bO
bY:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = X
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = aB
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 24
	cc = 0
	goto e
bP:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dH = gZ
	goto bQ
bR:
	aB = b8
	dJ = b8
	goto bS
bT:
	dK = g0
	goto bU
bV:
	g3 = m.G1
	dL = 0
	if base.B2i32(g3 == dL)|base.B2i32(dH == dL) != 0 {
		goto bZ
	}
	b9 = X
b0:
	g6 = m.G1
	if g6 == 0 {
		goto b1
	}
	ca = b9
	goto bW
bZ:
	m.StepsLeft = b - 1
	g4 = Fn2518(m, X, bl, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto bY
	}
	b9 = g4
	goto b0
b1:
	cc = b9
	goto e
bX:
	*(*int32)(unsafe.Add(a, uint32(ca)+108)) = aB + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(ca)+104))
	Y = g8 + aB*20
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bm
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(cb)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(cb)
	cc = aB
	goto e
az:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hl | 1024
	dN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cd + dN + 2
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eJ
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = eJ
	hm = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(hm)
	dO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dN + 3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cd
	aC = e + 4
	bp = cd
	bq = dO
	goto aA
aB:
	m.StepsLeft = b - 1
	ho = Fn3005(m, c, d, aC)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		q = c
		r = d
		s = i
		t = aC
		u = W
		v = P
		w = bp
		x = bq
		y = f
		z = 7
		goto a
	}
	dP = ho
	goto aC
aD:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dQ
	cf = dQ
	Q = i
	br = aC
	bs = W
	aE = P
	Z = bp
	aa = bq
	goto g
aF:
	hs = *(*int32)(unsafe.Add(a, uint32(aD)+40))
	dX = hs + 1
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = dX
	dY = dX
	dZ = aD + 8
	goto aG
aI:
	d6 = d0
	goto aJ
aK:
	hv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bt = hv
	goto aL
aM:
	if bt != 0 {
		bC = bt
		bD = br
		bE = bs
		bF = aE
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	hx = *(*int32)(unsafe.Add(a, uint32(d9)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	aF = d9
	al = base.B2i32(d7 == hy)
	am = d7
	R = d8
	goto aN
aO:
	ea = hz
	goto aP
aQ:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(j == 8) != 0 {
		goto b2
	}
b3:
	id = m.G1
	if id == 0 {
		bC = aF
		bD = al
		bE = am
		bF = R
		goto h
	}
	goto aR
b2:
	cg = 0
	hB = m.G1
	if hB == 2 {
		goto b4
	}
	bu = c
	aG = aF
	eb = cg
b5:
	hJ = m.G1
	if hJ == 2 {
		goto b6
	}
	ci = cg
b7:
	hQ = m.G1
	hR = m.G1
	if hR != 0 {
		goto b8
	}
	hS = m.G0
	ec = hS - 16
	m.G0 = ec
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+5)))
	aH = ec
	ed = base.B2i32(hT&2 == 0)
b9:
	if ed != 0 {
		goto ca
	}
	ee = 1
cb:
	if ee != 0 {
		goto cc
	}
cd:
	hX = m.G1
	if hX == 0 {
		goto ce
	}
	ei = aG
cf:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(ci == 1) != 0 {
		goto cg
	}
l:
	h2 = m.G1
	if h2 == 0 {
		goto ch
	}
m:
	ic = m.G1
	if ic == 1 {
		q = c
		r = aF
		s = Q
		t = al
		u = am
		v = R
		w = Z
		x = aa
		y = f
		z = 8
		goto a
	}
	goto b3
b4:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ch)))
	hH = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	bu = hG
	aG = hH
	eb = hI
	goto b5
n:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = el
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bu
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = aH
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 12
	goto m
b6:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ci = hP
	goto b7
b8:
	aH = eb
	ed = cg
	goto b9
ca:
	ee = hQ
	goto cb
cc:
	hU = m.G1
	ef = 0
	if base.B2i32(hU == ef)|base.B2i32(ci == ef) != 0 {
		goto ci
	}
cj:
	hW = m.G1
	if hW == 0 {
		goto l
	}
	goto cd
ci:
	eg = 0
	m.StepsLeft = b - 1
	Fn2347(m, bu, 25196026, eg)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		ek = aG
		el = eg
		goto n
	}
	goto cj
ce:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cj = (hY + 120) & 255
	if uint32(cj) <= 2 {
		goto ck
	}
	eh = 25314983
cl:
	*(*int32)(unsafe.Add(a, uint32(aH))) = eh
	ei = cj
	goto cf
ck:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj<<2)+uint32(_consts[45])))
	eh = hZ
	goto cl
cg:
	m.StepsLeft = b - 1
	Fn2347(m, bu, 25195727, aH)
	a = m.M
	b = m.StepsLeft
	ej = 1
	h1 = m.G1
	if h1 == ej {
		ek = ei
		el = ej
		goto n
	}
	goto l
ch:
	m.G0 = aH + 16
	goto m
aS:
	ig = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bv = ig
	goto aT
aU:
	em = 0
	m.StepsLeft = b - 1
	Fn3182(m, c, C, bv, em, em)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		q = c
		r = bv
		s = Q
		t = al
		u = am
		v = R
		w = Z
		x = aa
		y = f
		z = 9
		goto a
	}
	goto aV
aW:
	ik = *(*int32)(unsafe.Add(a, uint32(R)+8))
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = il
	bx = ik
	goto aX
aY:
	en = 0
	in = m.G1
	if in == 2 {
		goto cm
	}
	ab = bw
	bz = 12
	bA = bx
	cl = en
cn:
	iw = m.G1
	if iw == 2 {
		goto co
	}
	eo = en
cp:
	iD = m.G1
	iE = m.G1
	if iE != 0 {
		goto cq
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	iF = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	aI = ep
	eq = base.B2i32(ep < iF)
cr:
	if eq != 0 {
		goto cs
	}
	er = 1
ct:
	if er != 0 {
		goto cu
	}
	co = ab
cv:
	iK = m.G1
	if iK == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iV = m.G1
	if iV == 1 {
		q = c
		r = bw
		s = Q
		t = bx
		u = am
		v = R
		w = Z
		x = aa
		y = f
		z = 10
		goto a
	}
	et = cq
	goto aZ
cm:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 16
	ir = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(by)))
	it = *(*int32)(unsafe.Add(a, uint32(by)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ab = is
	bz = it
	bA = iu
	cl = iv
	goto cn
cx:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = cm
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = aI
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	cq = 0
	goto f
co:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	eo = iC
	goto cp
cq:
	aI = cl
	eq = cl
	goto cr
cs:
	er = iD
	goto ct
cu:
	iG = m.G1
	es = 0
	if base.B2i32(iG == es)|base.B2i32(eo == es) != 0 {
		goto cy
	}
	cn = ab
cz:
	iJ = m.G1
	if iJ == 0 {
		goto cA
	}
	co = cn
	goto cv
cy:
	cm = 0
	m.StepsLeft = b - 1
	iH = Fn2518(m, ab, bz, bA, cm, cm)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto cx
	}
	cn = iH
	goto cz
cA:
	cq = cn
	goto f
cw:
	*(*int32)(unsafe.Add(a, uint32(co)+108)) = aI + 1
	iL = *(*int32)(unsafe.Add(a, uint32(co)+104))
	an = iL + aI*20
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bA
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(cp)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(an)+1)) = uint8(cp)
	cq = aI
	goto f
a0:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = iX
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2524(m, bG, C)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		q = bG
		r = bC
		s = Q
		t = bD
		u = bE
		v = bF
		w = Z
		x = aa
		y = f
		z = 11
		goto a
	}
	goto a3
a4:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bH = base.B2i32(ev == 0)
	ao = ev
	ap = eu
	goto a5
a6:
	if bH != 0 {
		eH = bH
		cu = n
		cv = ao
		cw = o
		cx = p
		goto bg
	}
	cr = 512
	if ao <= 0 {
		ad = cr
		aM = n
		aN = ao
		aO = o
		aP = p
		goto c
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+21)))
	if i3&4 == 0 {
		ad = cr
		aM = n
		aN = ao
		aO = o
		aP = p
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(cs)+108))
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+8))
	bI = cr
	bJ = ew
	ac = cs
	aJ = i6
	aK = base.B2i32(ew < i4)
	goto a7
a8:
	ex = i7
	goto a9
ba:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(j == 12) != 0 {
		goto cB
	}
	ct = bJ
cC:
	jb = m.G1
	if jb == 0 {
		eA = ct
		goto be
	}
	bK = ct
	goto bb
cB:
	ey = 0
	m.StepsLeft = b - 1
	i9 = Fn2518(m, ac, 69, aJ, ey, ey)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		q = k
		r = g
		s = bI
		t = bJ
		u = ac
		v = ap
		w = aJ
		x = aK
		y = A
		z = 12
		goto a
	}
	ct = i9
	goto cC
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+108)) = bK + 1
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	aL = jd + bK*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL))) = 69
	ez = aL
	goto bd
bf:
	eB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+32)) = eC
	*(*uint8)(unsafe.Add(a, uint32(eB)+19)) = uint8(eC)
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(bL)+108))
	eE = 28485272
	jf = *(*int32)(unsafe.Add(a, uint32(bL)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+83)))
	if jg != 0 {
		goto cD
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bL)+104))
	ji = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	eF = 20
	eG = jh + jj*eF - eF
cE:
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = eD
	ad = bI
	aM = eD
	aN = bL
	aO = eE
	aP = aK
	goto c
cD:
	eG = eE
	goto cE
bh:
	jl = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if jl != 0 {
		jm = *(*int32)(unsafe.Add(a, uint32(g)+4))
		eI = jm & 1536
		goto bi
	}
	ad = 1536
	aM = cu
	aN = cv
	aO = cw
	aP = cx
	goto c
bj:
	aq = 0
	m.StepsLeft = b - 1
	jo = Fn3009(m, k, C, aq, aq, aq, aq, aq, ad, aq)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		q = k
		r = g
		s = ad
		t = aM
		u = aN
		v = ap
		w = aO
		x = aP
		y = A
		z = 13
		goto a
	}
	aQ = jo
	goto bk
bl:
	jr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = jr & -1025
	if aQ != 0 {
		*(*int32)(unsafe.Add(a, uint32(aQ)+44)) = g
		js = 136
		*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(js)
		goto bm
	}
	cy = g
	goto i
bn:
	m.G0 = e + 32
	m.StepsLeft = b
	return cy
}
func Fn3873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ej, ek, el, em, en, z, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, c, d, cC, aC, cD, aD, cE, K, L, a2, N, ez, eA, eB int32
	var eC, eD, eE, eF, f, eG, eH, cF, cG, Z, a3, g, eI, eJ, cH, eK int32
	var cI, cJ, bK, O, eL, cK, eM, eN, h, eO, aJ, eP, cL, eQ, eR, cM int32
	var aK, eS, cN, eT, aE, a4, aF, eU, cO, eV, eW, eX, a5, eY, eZ, a6 int32
	var e0, e1, e2, bL, e3, e4, e5, e6, e7, cP, cQ, a7, cR, e8, e9, aL int32
	var fa, fb, fc, bM, bN, bO, bP, a8, fd, bQ, bR, fe, ff, bS, a9, bT int32
	var aG, aM, cS, fg, fh, cT, bU, fi, fj, cU, fk, ba, bb, bV, bW, bX int32
	var bY, bZ, b0, fl, fm, cV, cW, j, cX, cY, cZ, b1, c0, c1, I, c2 int32
	var fn, c3, k, c4, c5, bc, c6, aN, J, aO, fo, c7, b2, fp, fq, fr int32
	var e, fs, aP, ft, c8, fu, fv, c9, aQ, fw, da, fx, bd, aH, aa, fy int32
	var fz, fA, fB, be, fC, fD, bf, fE, fF, fG, b3, fH, fI, fJ, fK, fL int32
	var db, dc, dd, aR, fM, fN, bg, fO, fP, fQ, de, df, dg, dh, b4, fR int32
	var di, E, ab, F, fS, dj, fT, fU, b5, bh, bi, aS, dk, fV, ac, bj int32
	var aT, aU, fW, fX, bk, fY, fZ, f0, b6, f1, f2, f3, f4, f5, dl, dm int32
	var dn, bl, f6, f7, bm, f8, f9, ga, do, dp, bn, b7, bo, bp, bq, br int32
	var bs, gb, dq, dr, ds, ad, aI, P, ae, af, ag, ah, ai, gc, dt, du int32
	var dv, dw, A, aV, W, aj, Q, ak, gd, dx, al, bt, ge, gf, bu, gg int32
	var gh, bv, gi, gj, gk, b8, gl, gm, gn, gp, gq, dy, dz, dA, b9, gr int32
	var gs, bw, gt, gu, ca, cb, gv, gw, cc, gx, gy, dB, gz, cd, aW, ce int32
	var gA, dC, dD, dE, dF, cf, cg, ch, bx, gB, gC, gD, ci, am, cj, by int32
	var gE, R, S, ck, dG, dH, dI, cl, dJ, aX, dK, bz, dL, cm, dM, dN int32
	var cn, bA, dO, dP, dQ, dR, dS, dT, gF, dU, T, co, cp, gG, B, cq int32
	var cr, cs, aY, bB, U, ct, dV, dW, dX, cu, dY, aZ, dZ, bC, d0, cv int32
	var d1, d2, cw, bD, d3, d4, d5, d6, d7, gH, d8, gI, a0, bE, bF, d9 int32
	var ea, eb, ec, X, Y, an, ao, ap, aq, ar, as, at, au, gJ, gK, gL int32
	var l, n, o, p, q, r, s, t, u, v, w, gM, gN, gO, gP, gQ int32
	var gR, C, gS, gT, gU int32
	var ed, gV, gW, bG, bH, ee, gX, G, V, cx, a1, cy, cz, ef, bI, eg int64
	var eh, D, cA, gY, gZ, i, ei, cB, av, bJ, aw, ax, ay, az, aA, aB int64
	var x, y int64
	_, _, _, _, _, _, _, _ = e4, e6, fI, fK, f2, f4, gm, gp
	H = 0
	ed = 0
	ej = m.G1
	if ej == 2 {
		goto j
	}
	c = l0
	d = l1
	cC = H
	aC = H
	cD = H
	aD = H
	cE = H
	bG = ed
	K = H
	L = H
	a2 = H
	N = H
	bH = ed
k:
	ez = m.G1
	if ez == 2 {
		goto l
	}
	f = H
m:
	eG = m.G1
	if eG == 0 {
		goto n
	}
	Z = cC
	a3 = cD
	g = cE
o:
	eI = m.G1
	if eI == 0 {
		goto p
	}
	bK = a3
	G = bG
	O = a2
	V = bH
q:
	eL = m.G1
	cK = 0
	if base.B2i32(eL == cK)|base.B2i32(f == cK) != 0 {
		goto r
	}
	h = bK
s:
	eO = m.G1
	if eO == 0 {
		goto t
	}
	aE = Z
	a4 = aC
	aF = aD
u:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	eW = m.G1
	if eW == 0 {
		goto x
	}
	a5 = a4
y:
	eY = m.G1
	if eY == 0 {
		goto z
	}
	a6 = a5
A:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	bL = aE
C:
	e3 = m.G1
	if e3 == 0 {
		goto D
	}
	cQ = a6
E:
	a7 = bL
	cR = cQ
F:
	e8 = m.G1
	if e8 == 0 {
		goto G
	}
	aL = cR
H:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	fc = m.G1
	if fc == 0 {
		X = c
		Y = d
		an = a7
		ao = aL
		ap = h
		aq = aF
		aA = G
		ar = K
		as = L
		at = O
		au = N
		aB = V
		goto d
	}
	bM = a7
	bN = aL
	bO = h
	bP = aF
	cx = G
	a8 = O
	a1 = V
g:
	fd = m.G1
	if fd == 0 {
		goto K
	}
	ba = bM
	bb = bN
	bV = bO
	bW = bP
	cz = cx
	bX = K
	bY = L
	bZ = a8
	b0 = N
L:
	fl = m.G1
	if fl == 0 {
		goto M
	}
	cW = bV
	ef = cz
	j = bY
	cX = bZ
N:
	cY = ba
	cZ = bb
	b1 = cW
	c0 = bW
	bI = ef
	c1 = bX
	I = cX
	c2 = b0
	eg = a1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto P
	}
	k = cZ
	c4 = b1
	eh = bI
	c5 = c1
Q:
	bc = cY
	c6 = c4
	aN = c0
	D = eh
	J = c5
	aO = c2
	cA = eg
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto S
	}
	b2 = c6
	i = cA
T:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	e = bc
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	bd = b2
	aH = aN
	aa = aO
X:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	fA = m.G1
	if fA == 0 {
		goto aa
	}
	be = bd
ab:
	fC = m.G1
	if fC == 0 {
		goto ac
	}
	bf = be
ad:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	b3 = aH
af:
	fH = m.G1
	if fH == 0 {
		goto ag
	}
	dc = bf
ah:
	dd = dc
	aR = b3
ai:
	fM = m.G1
	if fM == 0 {
		goto aj
	}
	bg = dd
ak:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	fQ = m.G1
	if fQ == 0 {
		goto an
	}
	dh = bg
	cB = D
	b4 = J
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	di = dh
	E = aR
	av = cB
	ab = b4
	F = aa
aq:
	fS = m.G1
	if fS == 0 {
		goto ar
	}
	ac = e
	bj = k
	aT = di
	aU = I
as:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	bk = bj
au:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
	b6 = ab
aw:
	f1 = m.G1
	if f1 == 0 {
		goto ax
	}
	dm = bk
ay:
	dn = dm
	bl = b6
az:
	f6 = m.G1
	if f6 == 0 {
		goto aA
	}
	bm = dn
aB:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	ga = m.G1
	if ga == 0 {
		goto aE
	}
	dp = bm
aF:
	bn = ac
	b7 = dp
	bo = aT
	bp = E
	bJ = av
	bq = bl
	br = aU
	bs = F
h:
	gb = m.G1
	if gb == 0 {
		goto aG
	}
	ds = b7
aH:
	ad = bn
	aI = ds
	P = bo
	ae = bp
	aw = bJ
	af = bq
	ag = j
	ah = br
	ai = bs
	ax = i
e:
	gc = m.G1
	if gc == 0 {
		goto aI
	}
	du = aI
aJ:
	dv = ad
	dw = du
	A = P
	aV = ae
	ay = aw
	W = af
	aj = ag
	Q = ah
	ak = ai
	az = ax
aK:
	gd = m.G1
	if gd == 0 {
		goto aL
	}
	al = dv
	bt = dw
aM:
	ge = m.G1
	if ge == 0 {
		goto aN
	}
	bu = bt
aO:
	gg = m.G1
	if gg == 0 {
		goto aP
	}
	bv = bu
aQ:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 10) != 0 {
		goto aR
	}
	b8 = aV
aS:
	gl = m.G1
	if gl == 0 {
		goto aT
	}
	dz = bv
aU:
	dA = dz
	b9 = b8
aV:
	gr = m.G1
	if gr == 0 {
		goto aW
	}
	bw = dA
aX:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 11) != 0 {
		goto aY
	}
aZ:
	ca = bw
	cb = b9
a0:
	gv = m.G1
	if gv == 0 {
		goto a1
	}
	cd = al
	aW = ca
	ce = cb
a2:
	gA = m.G1
	if gA == 0 {
		goto a3
	}
	cf = c
	cg = d
	ch = cd
	bx = ce
a4:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 12) != 0 {
		goto a5
	}
a6:
	gD = m.G1
	if gD == 0 {
		goto i
	}
	ci = cf
	am = cg
	cj = ch
	by = bx
a7:
	gE = m.G1
	if gE == 0 {
		goto a8
	}
	d9 = cj
	ea = by
	eb = W
	ec = aj
a9:
	X = ci
	Y = am
	an = d9
	ao = aW
	ap = A
	aq = ea
	aA = ay
	ar = eb
	as = ec
	at = Q
	au = ak
	aB = az
d:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 13) != 0 {
		goto ba
	}
i:
	gL = m.G1
	if gL == 0 {
		goto bb
	}
bc:
	m.StepsLeft = b
	return
j:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 60
	en = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	er = *(*int32)(unsafe.Add(a, uint32(z)+16))
	es = *(*int32)(unsafe.Add(a, uint32(z)+20))
	et = *(*int32)(unsafe.Add(a, uint32(z)+24))
	gV = *(*int64)(unsafe.Add(a, uint32(z)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+36))
	ev = *(*int32)(unsafe.Add(a, uint32(z)+40))
	ew = *(*int32)(unsafe.Add(a, uint32(z)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+48))
	gW = *(*int64)(unsafe.Add(a, uint32(z)+52))
	ey = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = eo
	d = ey
	cC = ep
	aC = eq
	cD = er
	aD = es
	cE = et
	bG = gV
	K = eu
	L = ev
	a2 = ew
	N = ex
	bH = gW
	goto k
a:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = w
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(C)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(C)+52)) = y
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 60
	m.StepsLeft = b
	return
l:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	f = eF
	goto m
n:
	eH = m.G0
	cF = eH + -64
	m.G0 = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	Z = cG
	a3 = base.B2i32(cG == 0)
	g = cF
	goto o
p:
	if a3 != 0 {
		bM = Z
		bN = aC
		bO = a3
		bP = aD
		cx = bG
		a8 = a2
		a1 = bH
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = *(*int32)(unsafe.Add(a, uint32(eJ)+116))
	eK = base.B2i32(cH != 4)
	if cH != 4 {
		bM = Z
		bN = aC
		bO = eK
		bP = aD
		cx = bG
		a8 = a2
		a1 = bH
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ee = base.I64_extend_i32_s(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	gX = int64(*(*uint32)(unsafe.Add(a, uint32(cJ))))
	bK = cJ
	G = ee + gX<<37
	O = cI
	V = ee
	goto q
r:
	m.StepsLeft = b - 1
	eM = Fn3822(m, c, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		l = c
		n = d
		o = Z
		p = aC
		q = bK
		r = aD
		x = G
		s = K
		t = L
		u = O
		v = N
		y = V
		w = 0
		goto a
	}
	h = eM
	goto s
t:
	if h == 0 {
		X = c
		Y = d
		an = Z
		ao = aC
		ap = h
		aq = aD
		aA = G
		ar = K
		as = L
		at = O
		au = N
		aB = V
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aJ <= 3 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+2)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+3)))
	cM = eQ<<8 | eR
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cM
	aK = cM
be:
	if 4 <= aK {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 267
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = eT
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = G
	aE = cN
	a4 = g + 32
	aF = aJ
	goto u
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = eP
	goto be
bf:
	eS = base.B2i32(aK <= aJ)
	if aK <= aJ {
		dv = aK
		dw = eS
		A = h
		aV = aJ
		ay = G
		W = K
		aj = L
		Q = O
		ak = N
		az = V
		goto aK
	}
	goto bg
v:
	m.StepsLeft = b - 1
	Fn3750(m, aE, 25372852, a4)
	a = m.M
	b = m.StepsLeft
	cO = 1
	eV = m.G1
	if eV == cO {
		l = c
		n = d
		o = aE
		p = a4
		q = h
		r = aF
		x = G
		s = K
		t = L
		u = O
		v = N
		y = V
		w = cO
		goto a
	}
	goto w
x:
	eX = *(*int32)(unsafe.Add(a, _consts[29]))
	a5 = base.B2i32(eX == 0)
	goto y
z:
	if a5 != 0 {
		a7 = aE
		cR = a5
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[30]))
	a6 = eZ
	goto A
B:
	m.StepsLeft = b - 1
	e1 = m.T0[a6].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		l = c
		n = d
		o = aE
		p = a6
		q = h
		r = aF
		x = G
		s = K
		t = L
		u = O
		v = N
		y = V
		w = 2
		goto a
	}
	bL = e1
	goto C
D:
	e4 = 28484856
	e5 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = e5 - bL
	e6 = 28484892
	e7 = *(*int32)(unsafe.Add(a, _consts[32]))
	cP = e7 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = cP
	cQ = cP
	goto E
G:
	e9 = *(*int32)(unsafe.Add(a, _consts[33]))
	aL = e9
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		l = c
		n = d
		o = a7
		p = aL
		q = h
		r = aF
		x = G
		s = K
		t = L
		u = O
		v = N
		y = V
		w = 3
		goto a
	}
	goto J
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bR == fe {
		goto bh
	}
	bS = 4
bi:
	a9 = bS + 8
	bT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aG = bS
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aG + 1
	cS = int32(*(*int8)(unsafe.Add(a, uint32(aG+bT))))
	fg = base.B2i32(0 <= cS)
	if 0 <= cS {
		cT = aG
		bU = fg
		goto bk
	}
	fh = base.B2i32(aG < a9)
	if aG < a9 {
		aG = aM
		goto bj
	}
	cT = aM
	bU = fh
bk:
	cy = base.I64_extend_i32_s(aM)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cy
	fi = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if fj < fi {
		X = c
		Y = d
		an = cT
		ao = bR
		ap = bQ
		aq = aM
		aA = cy
		ar = bT
		as = bU
		at = a8
		au = a9
		aB = a1
		goto d
	}
	cU = 0
	fk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = fk
	bb = bR
	bV = cU
	bW = aM
	cz = cy
	bX = bT
	bY = bU
	bZ = cU
	b0 = a9
	goto L
bh:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bS = ff
	goto bi
M:
	if ba != 0 {
		ad = ba
		aI = bb
		P = bV
		ae = bW
		aw = cz
		af = bX
		ag = bY
		ah = bZ
		ai = b0
		ax = a1
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = 0
	cW = cV
	ef = base.I64_extend_i32_s(bb)
	j = fm
	cX = cV
	goto N
P:
	c3 = base.I32_wrap_i64(bI)
	k = b1
	c4 = c3
	eh = bI + 1
	c5 = c3 + 1
	goto Q
S:
	gY = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	c7 = base.B2i32(D-1 < gY)
	if c7 != 0 {
		gZ = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
		b2 = c7
		i = gZ<<37 + D
		goto T
	}
	ad = bc
	aI = k
	P = k
	ae = aN
	aw = D
	af = J
	ag = j
	ah = I
	ai = aO
	ax = cA
	goto e
U:
	m.StepsLeft = b - 1
	fq = Fn3822(m, c, i)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = c
		n = d
		o = bc
		p = k
		q = b2
		r = aN
		x = D
		s = J
		t = j
		u = I
		v = aO
		y = i
		w = 4
		goto a
	}
	e = fq
	goto V
W:
	if e == 0 {
		goto bl
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP <= 3 {
		goto bm
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+2)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+3)))
	c9 = fu<<8 | fv
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c9
	aQ = c9
bn:
	if 4 <= aQ {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 267
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	fx = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = fx
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i
	bd = g + 16
	aH = da
	aa = aP
	goto X
bl:
	bn = e
	b7 = k
	bo = k
	bp = aN
	bJ = D
	bq = J
	br = I
	bs = aO
	goto h
bm:
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = ft
	goto bn
bo:
	fw = base.B2i32(aQ <= aP)
	if aQ <= aP {
		di = fw
		E = aQ
		av = D
		ab = J
		F = aP
		goto aq
	}
	goto bp
Y:
	m.StepsLeft = b - 1
	Fn3750(m, aH, 25372852, bd)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		l = c
		n = d
		o = e
		p = k
		q = bd
		r = aH
		x = D
		s = J
		t = j
		u = I
		v = aa
		y = i
		w = 5
		goto a
	}
	goto Z
aa:
	fB = *(*int32)(unsafe.Add(a, _consts[29]))
	be = base.B2i32(fB == 0)
	goto ab
ac:
	if be != 0 {
		dd = be
		aR = aH
		goto ai
	}
	fD = *(*int32)(unsafe.Add(a, _consts[30]))
	bf = fD
	goto ad
ae:
	m.StepsLeft = b - 1
	fF = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		l = c
		n = d
		o = e
		p = k
		q = bf
		r = aH
		x = D
		s = J
		t = j
		u = I
		v = aa
		y = i
		w = 6
		goto a
	}
	b3 = fF
	goto af
ag:
	fI = 28484856
	fJ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = fJ - b3
	fK = 28484892
	fL = *(*int32)(unsafe.Add(a, _consts[32]))
	db = fL - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = db
	dc = db
	goto ah
aj:
	fN = *(*int32)(unsafe.Add(a, _consts[33]))
	bg = fN
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[bg].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		l = c
		n = d
		o = e
		p = k
		q = bg
		r = aR
		x = D
		s = J
		t = j
		u = I
		v = aa
		y = i
		w = 7
		goto a
	}
	goto am
an:
	de = J + 1
	ei = D + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dg = base.B2i32(df == 0)
	if df == 0 {
		bc = e
		c6 = dg
		aN = aR
		D = ei
		J = de
		aO = aa
		cA = i
		goto R
	}
	dh = dg
	cB = ei
	b4 = de
	goto ao
ap:
	ad = e
	aI = k
	P = k
	ae = aR
	aw = cB
	af = b4
	ag = j
	ah = I
	ai = aa
	ax = i
	goto e
ar:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	b5 = fT | fU
	if b5 != 0 {
		goto bq
	}
	bh = k
br:
	if b5 != 0 {
		goto bs
	}
	bi = I
bt:
	if b5 != 0 {
		goto bu
	}
	aS = e
bv:
	if aS == 0 {
		goto bw
	}
	fV = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = aS
	bj = base.B2i32(fV == 0)
	aT = bh
	aU = bi
	goto as
bq:
	bh = e
	goto br
bs:
	bi = ab
	goto bt
bu:
	aS = k
	goto bv
bw:
	dk = base.B2i32(F <= E)
	if F <= E {
		bn = aS
		b7 = dk
		bo = bh
		bp = E
		bJ = av
		bq = ab
		br = bi
		bs = F
		goto h
	}
	ad = aS
	aI = dk
	P = bh
	ae = E
	aw = av
	af = ab
	ag = j
	ah = bi
	ai = F
	ax = i
	goto e
at:
	if bj != 0 {
		dn = bj
		bl = ab
		goto az
	}
	fX = *(*int32)(unsafe.Add(a, _consts[30]))
	bk = fX
	goto au
av:
	m.StepsLeft = b - 1
	fZ = m.T0[bk].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		l = c
		n = d
		o = ac
		p = bk
		q = aT
		r = E
		x = av
		s = ab
		t = j
		u = aU
		v = F
		y = i
		w = 8
		goto a
	}
	b6 = fZ
	goto aw
ax:
	f2 = 28484856
	f3 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = f3 - b6
	f4 = 28484892
	f5 = *(*int32)(unsafe.Add(a, _consts[32]))
	dl = f5 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = dl
	dm = dl
	goto ay
aA:
	f7 = *(*int32)(unsafe.Add(a, _consts[33]))
	bm = f7
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		l = c
		n = d
		o = ac
		p = bm
		q = aT
		r = E
		x = av
		s = bl
		t = j
		u = aU
		v = F
		y = i
		w = 9
		goto a
	}
	goto aD
aE:
	do = base.B2i32(E < F)
	if E < F {
		ad = ac
		aI = do
		P = aT
		ae = E
		aw = av
		af = bl
		ag = j
		ah = aU
		ai = F
		ax = i
		goto e
	}
	dp = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dr = base.B2i32(dq == 0)
	if dq == 0 {
		cY = bn
		cZ = dr
		b1 = bo
		c0 = bp
		bI = bJ
		c1 = bq
		I = br
		c2 = bs
		eg = i
		goto O
	}
	ds = dr
	goto aH
aI:
	dt = base.B2i32(P == 0)
	if P == 0 {
		X = c
		Y = d
		an = ad
		ao = dt
		ap = P
		aq = ae
		aA = aw
		ar = af
		as = ag
		at = ah
		au = ai
		aB = ax
		goto d
	}
	du = dt
	goto aJ
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = dx
	bt = base.B2i32(dx == 0)
	goto aM
aN:
	if bt != 0 {
		ca = bt
		cb = aV
		goto a0
	}
	gf = *(*int32)(unsafe.Add(a, _consts[29]))
	bu = base.B2i32(gf == 0)
	goto aO
aP:
	if bu != 0 {
		dA = bu
		b9 = aV
		goto aV
	}
	gh = *(*int32)(unsafe.Add(a, _consts[30]))
	bv = gh
	goto aQ
aR:
	m.StepsLeft = b - 1
	gj = m.T0[bv].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		l = c
		n = d
		o = al
		p = bv
		q = A
		r = aV
		x = ay
		s = W
		t = aj
		u = Q
		v = ak
		y = az
		w = 10
		goto a
	}
	b8 = gj
	goto aS
aT:
	gm = 28484856
	gn = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gn - b8
	gp = 28484892
	gq = *(*int32)(unsafe.Add(a, _consts[32]))
	dy = gq - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = dy
	dz = dy
	goto aU
aW:
	gs = *(*int32)(unsafe.Add(a, _consts[33]))
	bw = gs
	goto aX
aY:
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		l = c
		n = d
		o = al
		p = bw
		q = A
		r = b9
		x = ay
		s = W
		t = aj
		u = Q
		v = ak
		y = az
		w = 11
		goto a
	}
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	gw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if gw != 0 {
		X = c
		Y = d
		an = al
		ao = ca
		ap = A
		aq = cb
		aA = ay
		ar = W
		as = aj
		at = Q
		au = ak
		aB = az
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+1)))
	dB = gx<<8 | gy
	gz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cd = cc
	aW = base.B2i32(dB < gz)
	ce = dB
	goto a2
a3:
	if aW != 0 {
		ci = c
		am = d
		cj = cd
		by = ce
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 267
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	cf = dF
	cg = dC
	ch = dD
	bx = dE
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3750(m, bx, 25373038, g)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		l = cf
		n = cg
		o = ch
		p = aW
		q = A
		r = bx
		x = ay
		s = W
		t = aj
		u = Q
		v = ak
		y = az
		w = 12
		goto a
	}
	goto a6
a8:
	R = cj + by
	S = am + 88
	ck = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= ck {
		goto bx
	}
	dG = 255
	dH = ck & dG
	dI = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	cl = dI & dG
	if 0 <= dI {
		goto by
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	aX = (dJ&127 | dH<<14) & 2080895
	if 0 <= dJ {
		goto bz
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	bz = (cl<<14 | dK&127) & 2080895
	if 0 <= dK {
		goto bA
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	cm = dL | aX<<14
	dM = base.I32_extend8_s(dL)
	if 0 <= dM {
		goto bB
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(R)+5)))
	cn = dN&255 | bz<<14
	bA = bz | aX<<7
	if 0 <= dN {
		goto bC
	}
	dO = int32(*(*int8)(unsafe.Add(a, uint32(R)+6)))
	dP = dO&255 | cm<<14
	if 0 <= dO {
		goto bD
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(R)+7)))
	dS = dR&255 | cn<<14
	dT = dP & 2080895
	if 0 <= dR {
		goto bE
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	dU = 15
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(dS<<8&532709120|(gF|dT<<(uint(dU)%32))) | base.I64_extend_i32_u(int32(uint32(dM)>>3)&dU|bA<<4)<<32
	T = 9
b:
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = base.I64_extend_i32_u(T + by)
	co = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cp <= co {
		goto bF
	}
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	B = co + gG
	cq = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	cr = cq & 255
	if 0 <= cq {
		a0 = cr
		bE = cq
		bF = W
		goto f
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	aY = cs & 255
	if 0 <= cs {
		goto bG
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 0 <= bB {
		goto bH
	}
	U = g + 56
	ct = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if 0 <= ct {
		goto bI
	}
	dV = 255
	dW = ct & dV
	dX = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	cu = dX & dV
	if 0 <= dX {
		goto bJ
	}
	dY = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	aZ = (dY&127 | dW<<14) & 2080895
	if 0 <= dY {
		goto bK
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	bC = (cu<<14 | dZ&127) & 2080895
	if 0 <= dZ {
		goto bL
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	cv = d0 | aZ<<14
	d1 = base.I32_extend8_s(d0)
	if 0 <= d1 {
		goto bM
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(B)+5)))
	cw = d2&255 | bC<<14
	bD = bC | aZ<<7
	if 0 <= d2 {
		goto bN
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(B)+6)))
	d4 = d3&255 | cv<<14
	if 0 <= d3 {
		goto bO
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(B)+7)))
	d6 = d5&255 | cw<<14
	d7 = d4 & 2080895
	if 0 <= d5 {
		goto bP
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	d8 = 15
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(d6<<8&532709120|(gH|d7<<(uint(d8)%32))) | base.I64_extend_i32_u(int32(uint32(d1)>>3)&d8|bD<<4)<<32
c:
	gI = *(*int32)(unsafe.Add(a, uint32(g)+56))
	a0 = gI & 2147483647
	bE = bB
	bF = aY
f:
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = a0
	d9 = a0
	ea = bE
	eb = bF
	ec = B
	goto a9
bx:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(ck) & 255
	T = 1
	goto b
by:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(dH<<7&16256 | cl)
	T = 2
	goto b
bz:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(aX | cl<<7&16256)
	T = 3
	goto b
bA:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(bz | aX<<7)
	T = 4
	goto b
bB:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(cm|bz<<7) | base.I64_extend_i32_u(int32(uint32(aX)>>18))<<32
	T = 5
	goto b
bC:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(cn|cm<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bA)>>18))<<32
	T = 6
	goto b
bD:
	dQ = 7
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(dP&-266354561|cn<<(uint(dQ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bA)>>11))<<32
	T = dQ
	goto b
bE:
	*(*int64)(unsafe.Add(a, uint32(S))) = base.I64_extend_i32_u(dS&-266354561|dT<<7) | base.I64_extend_i32_u(int32(uint32(bA)>>4))<<32
	T = 8
	goto b
bF:
	*(*int32)(unsafe.Add(a, uint32(am)+52)) = cp + 1
	X = ci
	Y = am
	an = co
	ao = aW
	ap = A
	aq = cp
	aA = ay
	ar = W
	as = aj
	at = Q
	au = ak
	aB = az
	goto d
bG:
	a0 = aY | cr<<7&16256
	bE = cs
	bF = aY
	goto f
bH:
	a0 = bB | (aY<<7&16256 | cr<<14&2080768)
	bE = bB
	bF = aY
	goto f
bI:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(ct) & 255
	goto c
bJ:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(dW<<7&16256 | cu)
	goto c
bK:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(aZ | cu<<7&16256)
	goto c
bL:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(bC | aZ<<7)
	goto c
bM:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(cv|bC<<7) | base.I64_extend_i32_u(int32(uint32(aZ)>>18))<<32
	goto c
bN:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(cw|cv<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bD)>>18))<<32
	goto c
bO:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(d4&-266354561|cw<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bD)>>11))<<32
	goto c
bP:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(d6&-266354561|d7<<7) | base.I64_extend_i32_u(int32(uint32(bD)>>4))<<32
	goto c
ba:
	m.StepsLeft = b - 1
	Fn3823(m, X, Y)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		l = X
		n = Y
		o = an
		p = ao
		q = ap
		r = aq
		x = aA
		s = ar
		t = as
		u = at
		v = au
		y = aB
		w = 13
		goto a
	}
	goto i
bb:
	m.G0 = g - -64
	goto bc
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, d, G, H, aR, aS, aT, aU, I, J, aV, K int32
	var L, N, O, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, aW, aX, b4 int32
	var b5, aY, az, c, P, ag, j, b6, b7, ah, b8, aZ, ai, Q, b9, ca int32
	var aj, cb, cc, R, cd, a0, a1, ce, cf, a2, cg, ch, a3, a4, aA, ci int32
	var cj, ck, ak, al, cl, cm, a5, cn, aB, co, a6, aC, aD, cp, cq, a7 int32
	var cr, a8, cs, a9, ba, aE, aF, ct, cu, cv, aG, bb, aH, cw, cx, cy int32
	var am, cz, bc, bd, be, bf, k, o, aI, bg, p, B, h, i, cA, cB int32
	var cC, cD, aJ, aK, cE, aL, cF, cG, an, C, ao, cH, cI, cJ, ap, cK int32
	var bh, cL, cM, cN, S, T, D, l, cO, bi, cP, cQ, cR, aq, cS, bj int32
	var bk, cT, bl, U, ar, as, cU, cV, cW, V, W, cX, cY, cZ, aM, c0 int32
	var at, bm, bn, c1, c2, c3, c4, c5, c6, au, av, aw, ax, c7, c8, c9 int32
	var bo, X, Y, Z, aa, ab, ac, da, ad, bp, bq, br, bs, bt, db, dc int32
	var E, dd, de, ay, df, aN, dg, dh, bu, aO, bv, di, bw, bx, dj, dk int32
	var dl, dm, by, bz, aP, q, r, s, t, u, v, w, x, y, z, dn int32
	var do, dp, dq, dr, ds, f, dt, du, dv int32
	var dw, ae, dx, dy, aQ, bA, dz, bB, af, F, A int64
	g = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	d = l0
	G = l1
	H = l2
	aR = g
	aS = g
	aT = g
	aU = g
	I = g
	J = g
	aV = g
	K = g
	ae = 0
	L = g
	N = g
	O = g
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	n = g
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	az = aR
	c = aS
	P = aT
	ag = aU
	j = aV
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ah = az
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	ai = ah
	Q = ag
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	aj = ai
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	R = aj
s:
	cd = m.G1
	a0 = 0
	if base.B2i32(cd == a0)|base.B2i32(n == a0) != 0 {
		goto t
	}
	aQ = ae
u:
	cf = m.G1
	if cf == 0 {
		aA = R
		af = aQ
		goto d
	}
	a2 = R
	bA = aQ
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	a4 = a2
	bB = bA
x:
	aA = a4
	af = bB
d:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ak = aA
	al = P
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aB = ak
B:
	co = m.G1
	if co == 0 {
		E = aB
		goto b
	}
	a6 = aB
	aC = al
	aD = Q
	F = af
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	aH = a6
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	am = aH
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = aC
	be = aD
I:
	bf = am
	k = bd
	o = be
	aI = I
	bg = J
	p = K
	B = L
	h = N
	i = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto K
	}
	aJ = bf
	aK = bg
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	an = aJ
	C = aI
	ao = aK
N:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	ap = an
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	S = ap
	T = C
	D = ao
	l = B
R:
	cO = m.G1
	if S != 0 {
		goto S
	}
	bi = 1
T:
	if bi != 0 {
		goto U
	}
	bk = S
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	U = bk
	ar = T
	as = p
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	V = ar
	W = as
Z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 5) != 0 {
		goto aa
	}
	aM = U
ab:
	c0 = m.G1
	if c0 == 0 {
		X = aM
		Y = V
		Z = W
		aa = l
		ab = h
		ac = i
		goto c
	}
	at = aM
	bm = V
	bn = W
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	au = bm
	av = bn
	aw = h
	ax = i
ae:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 6) != 0 {
		goto af
	}
	bo = at
ag:
	X = bo
	Y = au
	Z = av
	aa = l
	ab = aw
	ac = ax
c:
	da = m.G1
	if da == 0 {
		goto ah
	}
ai:
	ad = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
al:
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto am
	}
an:
	ay = E
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + -64
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dw = *(*int64)(unsafe.Add(a, uint32(e)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bH
	G = bU
	H = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	I = bN
	J = bO
	aV = bP
	K = bQ
	ae = dw
	L = bR
	N = bS
	O = bT
	goto g
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - -64
	m.StepsLeft = b
	return 0
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto i
j:
	b3 = m.G0
	aW = b3 - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 0
	az = aY
	c = b4
	P = aX
	ag = base.B2i32(b5&4 == aY)
	j = aW
	goto k
l:
	if ag != 0 {
		ay = az
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ah = base.B2i32(b7 == 0)
	goto m
n:
	if ah != 0 {
		a6 = ah
		aC = P
		aD = ag
		F = ae
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = base.B2i32(aZ == 0)
	Q = aZ
	goto o
p:
	if ai != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
		aj = base.B2i32(ca < 5)
		goto q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	aA = ai
	af = dx
	goto d
r:
	if aj != 0 {
		a2 = aj
		bA = ae
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = cc
	goto s
t:
	a1 = 0
	m.StepsLeft = b - 1
	dy = Fn2336(m, R, a1)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = R
		r = P
		s = Q
		t = I
		u = J
		v = K
		A = ae
		w = L
		x = N
		y = O
		z = a1
		goto a
	}
	aQ = dy
	goto u
w:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	a4 = a3
	bB = dz
	goto x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cj
	al = ck
	goto z
A:
	m.StepsLeft = b - 1
	cm = Fn3893(m, ak, af, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cn = m.G1
	if cn == a5 {
		q = ak
		r = al
		s = Q
		t = I
		u = J
		v = K
		A = af
		w = L
		x = N
		y = O
		z = a5
		goto a
	}
	aB = cm
	goto B
D:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cq != 0 {
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a8 <= 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = 0
	ba = a8
	aE = a9
	aF = a9
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cs))))
	if ct == 0 {
		goto au
	}
	aG = ba
av:
	bb = aE + 1
	if bb < aG {
		ba = aG
		aE = bb
		aF = aF + 4
		goto at
	}
	E = 0
	goto b
aw:
	aH = cr
	goto E
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = base.B2i32(a7 != 3)
	if a7 != 3 {
		goto aw
	}
	goto ar
as:
	E = 0
	goto b
au:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+cu))) = -1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = cv
	goto av
F:
	m.StepsLeft = b - 1
	cx = Fn3724(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = aH
		r = aC
		s = aD
		t = I
		u = J
		v = K
		A = F
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	am = cx
	goto G
H:
	if am != 0 {
		E = am
		goto b
	}
	bc = 0
	bd = bc
	be = bc
	goto I
K:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if !(cB <= k) {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+k))))
		aJ = 0
		aK = cD
		goto L
	}
	E = 0
	goto b
M:
	if aK != 0 {
		ad = aJ
		bp = aI
		bq = p
		br = B
		bs = h
		bt = i
		goto aj
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o+cF))) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	an = cG
	C = j + 8
	ao = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	cI = Fn3725(m, c, an, k, ao, C)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = an
		r = k
		s = o
		t = C
		u = ao
		v = p
		A = F
		w = B
		x = h
		y = i
		z = 3
		goto a
	}
	ap = cI
	goto P
Q:
	if ap != 0 {
		X = ap
		Y = C
		Z = p
		aa = B
		ab = h
		ac = i
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bh != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
		cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
		cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
		S = cN
		T = cL
		D = bh
		l = cM
		goto R
	}
	X = 0
	Y = C
	Z = p
	aa = B
	ab = h
	ac = i
	goto c
S:
	bi = cO
	goto T
U:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto ax
	}
	aq = S
ay:
	cS = m.G1
	if aq != 0 {
		goto az
	}
	bj = 1
aA:
	if bj == 0 {
		X = aq
		Y = T
		Z = p
		aa = l
		ab = h
		ac = i
		goto c
	}
	bk = aq
	goto V
ax:
	m.StepsLeft = b - 1
	cQ = Fn3742(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		q = S
		r = k
		s = o
		t = T
		u = D
		v = p
		A = F
		w = l
		x = h
		y = i
		z = 4
		goto a
	}
	aq = cQ
	goto ay
az:
	bj = cS
	goto aA
W:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	U = o + T
	ar = bl
	as = base.B2i32(bl == 0)
	goto X
Y:
	if as != 0 {
		at = U
		bm = ar
		bn = as
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	V = cW
	W = cV
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, W, U, 8, D, l, 1604)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = U
		r = k
		s = o
		t = V
		u = D
		v = W
		A = F
		w = l
		x = h
		y = i
		z = 5
		goto a
	}
	aM = cY
	goto ab
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	au = c6
	av = c2
	aw = c3
	ax = c5
	goto ae
af:
	m.StepsLeft = b - 1
	c8 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, au, at, 8, D, l, av, aw, 1604)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = at
		r = k
		s = o
		t = au
		u = D
		v = av
		A = F
		w = l
		x = aw
		y = ax
		z = 6
		goto a
	}
	bo = c8
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ai
ak:
	dc = base.B2i32(ad == 0)
	if ad == 0 {
		bf = ad
		k = k + 1
		o = o + 4
		aI = bp
		bg = dc
		p = bq
		B = br
		h = bs
		i = bt
		goto J
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = de & -5
	goto an
ap:
	if G < 0 {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dk <= G {
		goto aC
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	by = ay
	bz = dm
aD:
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	aP = by
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
aB:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dg <= aN {
		aP = ay
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 0
	aO = dh
	bv = aN
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(aO)))
	bw = bv + di
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	bx = bu + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx < dj {
		bu = bx
		aO = aO + 4
		bv = bw
		goto aE
	}
	aP = ay
	goto e
aC:
	by = 25
	bz = 0
	goto aD
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, fg, fh, fi, fj, fk, B, fl, fm, fn, fo, fp, fq, fr, fs, aj int32
	var aA, s, cR, K, C, cS, r, ft, fu, fv, fw, fx, fy, fz, g, fA int32
	var fB, cT, L, f, fC, fD, cU, q, aB, fE, cV, fF, aC, fG, cW, bX int32
	var fH, cX, cY, fI, fJ, cZ, fK, bY, fL, c0, c1, Q, fM, c2, fN, bZ int32
	var c, fO, c3, b0, fP, b1, fQ, fR, fS, fT, fU, c4, fV, fW, c5, c6 int32
	var fX, fY, fZ, f0, f1, f2, f3, c7, f4, f5, c8, f6, aD, aE, f7, f8 int32
	var c9, aF, f9, da, ga, gb, db, b2, gc, gd, ge, gf, gg, gh, gi, dc int32
	var gj, gk, gl, dd, de, gm, u, gn, gp, gq, gr, df, R, aG, gs, aH int32
	var gt, gu, aI, ak, al, gv, gw, gx, aJ, gy, dg, gz, dh, di, S, aK int32
	var aL, aM, gA, dj, dk, dl, dm, aN, D, v, aO, gB, gC, d, gD, b3 int32
	var gE, gF, gG, gH, gI, dn, gJ, gK, b4, b5, gL, gM, gN, gO, gP, gQ int32
	var gR, b6, gS, do, gT, gU, b7, gV, gW, dp, gX, T, gY, dq, dr, gZ int32
	var g0, g1, g2, g3, g4, ds, g5, g6, g7, dt, g8, b8, g9, aP, ha, hb int32
	var aQ, hc, hd, b9, he, du, ca, hf, cb, hg, hh, hi, hj, hk, dv, hl int32
	var hm, dw, dx, hn, ho, hp, hq, hr, hs, ht, dy, hu, hv, dz, hw, aR int32
	var aS, hx, hy, dA, aT, hz, dB, hA, hB, dC, cc, hC, hD, hE, hF, hG int32
	var hH, hI, dD, hJ, hK, hL, dE, hM, w, hN, hO, hP, hQ, dF, U, aU int32
	var hR, aV, hS, hT, aW, am, an, hU, hV, hW, aX, hX, dG, hY, dH, dI int32
	var V, aY, aZ, a0, hZ, dJ, dK, dL, dM, cd, N, x, a1, h0, dN, a2 int32
	var a3, h1, a4, h2, h3, a5, h4, h5, a6, h6, ce, dO, cf, h7, cg, h8 int32
	var h9, ia, ib, ic, dP, id, ie, dQ, dR, ig, ih, ii, ij, ik, il, im int32
	var dS, in, io, dT, ip, a7, a8, iq, ir, dU, a9, is, dV, it, iu, dW int32
	var ch, iv, iw, ix, iy, iz, iA, iB, dX, iC, iD, iE, dY, iF, y, iG int32
	var iH, dZ, iI, d0, W, ba, iJ, ci, iK, bb, ao, ap, iL, iM, iN, bc int32
	var iO, d1, iP, d2, d3, X, bd, be, bf, d4, iQ, d5, cj, ck, cl, cm int32
	var bg, iR, iS, d6, Y, bh, bi, bj, t, iT, iU, d7, d8, d9, e, bk int32
	var Z, E, iV, aq, bl, aa, iW, cn, iX, co, ea, eb, cp, ab, iY, cq int32
	var iZ, i0, i1, i2, i3, ec, i4, i5, ed, ee, i6, i7, i8, i9, ja, jb int32
	var jc, ef, jd, je, eg, jf, bm, bn, jg, jh, eh, bo, ji, ei, jj, jk int32
	var ej, cr, jl, jm, jn, jo, jp, jq, jr, ek, js, jt, ju, el, jv, z int32
	var jw, jx, jy, jz, em, ac, bp, jA, bq, jB, jC, br, ar, as, jD, jE int32
	var jF, bs, jG, en, jH, eo, ep, ad, bt, bu, bv, jI, eq, er, es, et int32
	var cs, at, au, bw, jJ, bx, jK, by, bz, jL, jM, ct, av, bA, ae, jN int32
	var jO, bB, jP, cu, cv, eu, ev, cw, af, jQ, cx, jR, jS, jT, jU, jV int32
	var ew, jW, jX, ex, ey, jY, jZ, j0, j1, j2, j3, j4, ez, j5, j6, eA int32
	var j7, bC, bD, j8, j9, eB, bE, ka, eC, kb, kc, eD, cy, kd, ke, kf int32
	var kg, kh, ki, kj, eE, kk, kl, km, eF, kn, A, ko, kp, eG, kq, eH int32
	var ag, bF, kr, bG, ks, kt, bH, aw, ax, ku, kv, kw, bI, kx, eI, ky int32
	var eJ, eK, ah, bJ, bK, bL, eL, kz, eM, cz, bM, bN, bO, bP, kA, cA int32
	var cB, eN, eO, ai, O, F, G, H, I, kB, kC, kD, bQ, kE, eP, kF int32
	var kG, kH, kI, kJ, eQ, kK, kL, bR, eR, kM, kN, kO, kP, kQ, kR, kS int32
	var eS, kT, kU, cC, kV, eT, kW, kX, eU, kY, kZ, k0, k1, k2, k3, k4 int32
	var eV, k5, k6, k7, eW, k8, ay, k9, la, bS, lb, eX, lc, ld, le, lf int32
	var lg, bT, lh, li, lj, lk, cD, cE, bU, eY, ll, lm, ln, lo, lp, lq int32
	var lr, eZ, ls, lt, az, cF, cG, lu, e0, cH, lv, lw, e1, lx, ly, lz int32
	var lA, lB, lC, lD, bV, lE, lF, lG, e2, lH, e3, lI, cI, lJ, cJ, lK int32
	var e4, cK, e5, e6, e7, e8, e9, fa, lL, fb, lM, lN, lO, lP, lQ, cL int32
	var lR, lS, lT, bW, cM, cN, lU, lV, lW, lX, lY, lZ, l3, cO, l4, fc int32
	var l5, l6, cP, l7, fd, l8, l9, fe, ff, ma, mb, mc, md, me, mf, cQ int32
	var mg, mh, mi, mj, mk, h, i, j, k, l, n, o, p, ml, mm, mn int32
	var mo, mp, mq, J, mr, ms, mt int32
	P = 0
	fg = m.G1
	if fg == 2 {
		goto J
	}
	aj = l0
	aA = l1
	s = l2
	cR = P
	K = P
	C = P
	cS = P
	r = P
K:
	ft = m.G1
	if ft == 2 {
		goto L
	}
	g = P
M:
	fA = m.G1
	if fA == 0 {
		goto N
	}
	L = cR
	f = cS
O:
	fC = m.G1
	if fC == 0 {
		goto P
	}
	q = aj
	aB = aA
Q:
	fE = m.G1
	if fE == 0 {
		goto R
	}
	aC = aB
S:
	fG = m.G1
	if aC != 0 {
		goto T
	}
	cW = 1
U:
	bX = 0
	fH = m.G1
	if base.B2i32(fH == bX)|base.B2i32(g == bX) != 0 {
		goto V
	}
	cX = bX
W:
	if cX != 0 {
		goto X
	}
	cZ = aC
Y:
	fK = m.G1
	if fK == 0 {
		goto Z
	}
	bY = cZ
i:
	fL = m.G1
	if fL == 0 {
		goto aa
	}
	c1 = bY
ab:
	Q = c1
c:
	fM = m.G1
	if fM == 0 {
		goto ac
	}
	bZ = Q
	c = s
ad:
	fO = m.G1
	if fO == 0 {
		goto ae
	}
	b0 = bZ
af:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	u = L
ah:
	gn = m.G1
	if gn == 0 {
		goto ai
	}
	R = b0
	aG = K
aj:
	gs = m.G1
	if gs == 0 {
		goto ak
	}
	aI = u
	ak = aG
	al = C
al:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(g == 2) != 0 {
		goto am
	}
	aJ = aI
an:
	gy = m.G1
	if gy == 0 {
		goto ao
	}
	dh = R
	di = aJ
ap:
	S = dh
	aK = di
	aL = ak
	aM = al
d:
	gA = m.G1
	if gA != 0 {
		goto aq
	}
	dj = c + 16
	if S != 0 {
		goto ar
	}
	dk = dj
as:
	dl = dj
	dm = dk
at:
	aN = dl
	D = aL
	v = aM
	aO = dm
j:
	gB = m.G1
	if gB == 0 {
		goto au
	}
	d = aO
av:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 3) != 0 {
		goto aw
	}
	b8 = aN
ax:
	g9 = m.G1
	if g9 == 0 {
		goto ay
	}
	aP = b8
az:
	ha = m.G1
	if ha == 0 {
		goto aA
	}
	aQ = aP
aB:
	hc = m.G1
	if hc == 0 {
		goto aC
	}
	b9 = aQ
aD:
	he = m.G1
	if he == 0 {
		goto aE
	}
	ca = b9
aF:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 4) != 0 {
		goto aG
	}
	w = D
aH:
	hN = m.G1
	if hN == 0 {
		goto aI
	}
	U = ca
	aU = v
aJ:
	hR = m.G1
	if hR == 0 {
		goto aK
	}
	aW = w
	am = aU
	an = r
aL:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(g == 5) != 0 {
		goto aM
	}
	aX = aW
aN:
	hX = m.G1
	if hX == 0 {
		goto aO
	}
	dH = U
	dI = aX
aP:
	V = dH
	aY = dI
	aZ = am
	a0 = an
e:
	hZ = m.G1
	if hZ != 0 {
		goto aQ
	}
	dJ = d + 16
	if V != 0 {
		goto aR
	}
	dK = dJ
aS:
	dL = dJ
	dM = dK
aT:
	cd = dL
	N = aZ
	x = a0
	a1 = dM
k:
	h0 = m.G1
	if h0 == 0 {
		goto aU
	}
	a2 = a1
	a3 = cd
aV:
	h1 = m.G1
	if h1 == 0 {
		goto aW
	}
	a4 = a3
aX:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 6) != 0 {
		goto aY
	}
aZ:
	a5 = a4
a0:
	h4 = m.G1
	if h4 == 0 {
		goto a1
	}
	a6 = a2
a2:
	h6 = m.G1
	if h6 == 0 {
		goto a3
	}
	cf = a6
a4:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 7) != 0 {
		goto a5
	}
	y = a5
a6:
	iG = m.G1
	if iG == 0 {
		goto a7
	}
	W = cf
	ba = N
a8:
	iJ = m.G1
	if iJ == 0 {
		goto a9
	}
	bb = y
	ao = ba
	ap = x
ba:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(g == 8) != 0 {
		goto bb
	}
	bc = bb
bc:
	iO = m.G1
	if iO == 0 {
		goto bd
	}
	d2 = W
	d3 = bc
be:
	X = d2
	bd = d3
	be = ao
	bf = ap
f:
	if X != 0 {
		goto bf
	}
	d4 = c + 16
bg:
	iQ = m.G1
	if iQ != 0 {
		goto bh
	}
	d5 = d4
bi:
	cj = X
	ck = bd
	cl = be
	cm = bf
	bg = d5
l:
	iR = m.G1
	if iR == 0 {
		goto bj
	}
	d6 = bg
bk:
	Y = d6
	bh = cj
	bi = ck
	bj = cl
	t = cm
bl:
	iT = m.G1
	if iT == 0 {
		goto bm
	}
	d8 = q
bn:
	d9 = d8
	e = Y
	bk = bh
	Z = bi
	E = bj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = m.G1
	if iV == 0 {
		goto bp
	}
	bl = d9
	aa = bk
bq:
	iW = m.G1
	if iW == 0 {
		goto br
	}
	cn = bl
bs:
	iX = m.G1
	if iX == 0 {
		goto bt
	}
	cp = cn
	ab = Z
bu:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 9) != 0 {
		goto bv
	}
	z = aa
bw:
	jw = m.G1
	if jw == 0 {
		goto bx
	}
	ac = cp
	bp = E
by:
	jA = m.G1
	if jA == 0 {
		goto bz
	}
	br = z
	ar = ab
	as = bp
bA:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(g == 10) != 0 {
		goto bB
	}
	bs = br
bC:
	jG = m.G1
	if jG == 0 {
		goto bD
	}
	eo = ac
	ep = bs
bE:
	ad = eo
	bt = ep
	bu = ar
	bv = as
g:
	jI = m.G1
	if jI != 0 {
		goto bF
	}
	eq = e + 16
	if ad != 0 {
		goto bG
	}
	er = eq
bH:
	es = eq
	et = er
bI:
	cs = es
	at = bu
	au = bv
	bw = et
m:
	jJ = m.G1
	if jJ == 0 {
		goto bJ
	}
	by = bw
	bz = cs
bK:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 11) != 0 {
		goto bL
	}
bM:
	ct = by
	av = bz
	bA = at
	ae = au
n:
	jN = m.G1
	if jN == 0 {
		goto bN
	}
	bB = ct
bO:
	jP = m.G1
	if jP == 0 {
		goto bP
	}
	cw = bB
	af = bA
bQ:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 12) != 0 {
		goto bR
	}
	A = av
bS:
	ko = m.G1
	if ko == 0 {
		goto bT
	}
	ag = cw
	bF = ae
bU:
	kr = m.G1
	if kr == 0 {
		goto bV
	}
	bH = A
	aw = af
	ax = bF
bW:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(g == 13) != 0 {
		goto bX
	}
	bI = bH
bY:
	kx = m.G1
	if kx == 0 {
		goto bZ
	}
	eJ = ag
	eK = bI
b0:
	ah = eJ
	bJ = eK
	bK = aw
	bL = ax
h:
	if ah != 0 {
		goto b1
	}
	eL = e + 16
b2:
	kz = m.G1
	if kz != 0 {
		goto b3
	}
	eM = eL
b4:
	cz = ah
	bM = bJ
	bN = bK
	bO = bL
	bP = eM
o:
	kA = m.G1
	if kA == 0 {
		goto b5
	}
	eN = cz
	eO = bP
b6:
	ai = eN
	O = eO
	F = bM
	G = bN
	H = bO
	I = t
b:
	kB = m.G1
	if kB == 0 {
		goto b7
	}
	bQ = ai
b8:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(g == 14) != 0 {
		goto b9
	}
	ay = O
ca:
	k9 = m.G1
	if k9 == 0 {
		goto cb
	}
	bS = bQ
cc:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(g == 15) != 0 {
		goto cd
	}
	e3 = bS
ce:
	lI = m.G1
	if lI == 0 {
		goto cf
	}
	cK = e3
	e5 = d
	e6 = ay
	e7 = F
	e8 = G
	e9 = H
	fa = I
cg:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(g == 16) != 0 {
		goto ch
	}
ci:
	mk = m.G1
	if mk == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = fl
	aA = fs
	s = fm
	cR = fn
	K = fo
	C = fp
	cS = fq
	r = fr
	goto K
a:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = p
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 32
	m.StepsLeft = b
	return 0
L:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	g = fz
	goto M
N:
	fB = m.G0
	cT = fB - 16
	m.G0 = cT
	L = base.B2i32(2 <= uint32(aj))
	f = cT
	goto O
P:
	if L != 0 {
		cK = aj
		e5 = aA
		e6 = s
		e7 = L
		e8 = K
		e9 = C
		fa = r
		goto cg
	}
	if aj != 0 {
		goto ck
	}
	cU = 1
cl:
	q = cU
	aB = base.B2i32(s == 0)
	goto Q
ck:
	fD = *(*int32)(unsafe.Add(a, uint32(aA)))
	cU = base.B2i32(fD&-3 != 0)
	goto cl
R:
	if aB != 0 {
		bY = aB
		goto i
	}
	cV = s & 3
	if cV != 0 {
		bY = cV
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = base.B2i32(fF&8223 != 8194)
	goto S
T:
	cW = fG
	goto U
V:
	cX = cW
	goto W
X:
	cY = 1
	m.StepsLeft = b - 1
	fI = Fn4449(m, s, cY, 10)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == cY {
		h = q
		i = aC
		j = s
		k = L
		l = K
		n = C
		o = r
		p = 0
		goto a
	}
	cZ = fI
	goto Y
Z:
	Q = s + 4
	goto c
aa:
	switch s {
	case 0:
		Q = 28510708
		goto c
	default:
	case 2:
		goto cm
	case 6:
		goto cn
	}
	if s&1 != 0 {
		goto co
	}
	c0 = 28512220
cp:
	c1 = c0
	goto ab
cn:
	Q = 28510704
	goto c
cm:
	Q = 28510700
	goto c
co:
	c0 = 28510636
	goto cp
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2)))
	bZ = base.B2i32(fN&1 == 0)
	c = c2
	goto ad
ae:
	if bZ == 0 {
		goto cq
	}
cr:
	aN = L
	D = K
	v = C
	aO = c + 16
	goto j
cs:
	b0 = c3
	goto af
cq:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if c3 != 0 {
		goto cs
	}
	goto cr
ag:
	b1 = 0
	fQ = m.G1
	if fQ == 2 {
		goto ct
	}
	c5 = b1
	c6 = b1
cu:
	fX = m.G1
	if fX == 2 {
		goto cv
	}
	c7 = b1
cw:
	f4 = m.G1
	if f4 == 0 {
		goto cx
	}
	aD = c5
	aE = c6
cy:
	f7 = m.G1
	if f7 == 0 {
		goto cz
	}
	aF = aD
cA:
	f9 = m.G1
	da = 0
	if base.B2i32(f9 == da)|base.B2i32(c7 == da) != 0 {
		goto cB
	}
	db = aF
cC:
	b2 = db
p:
	gc = m.G1
	if gc == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	de = 1
	gm = m.G1
	if gm == de {
		h = q
		i = b0
		j = c
		k = L
		l = K
		n = C
		o = r
		p = de
		goto a
	}
	u = dd
	goto ah
ct:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 8
	fU = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(c4)))
	fW = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	c5 = fV
	c6 = fW
	goto cu
cE:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aF
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = aE
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 8
	dd = 0
	goto q
cv:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c7 = f3
	goto cw
cx:
	f5 = m.G0
	c8 = f5 - 16
	m.G0 = c8
	f6 = *(*int32)(unsafe.Add(a, _consts[46]))
	aD = f6
	aE = c8
	goto cy
cz:
	if aD == 0 {
		goto cF
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if f8 == 0 {
		b2 = aD
		goto p
	}
	m.StepsLeft = b - 1
	c9 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c9
	aF = c9
	goto cA
cF:
	b2 = 28494832
	goto p
cB:
	m.StepsLeft = b - 1
	ga = Fn11198(m, aF)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto cE
	}
	db = ga
	goto cC
cD:
	m.G0 = aE + 16
	dd = b2
	goto q
ai:
	if u == 0 {
		goto r
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if gp != 0 {
		goto r
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if gq == 0 {
		aN = u
		D = K
		v = C
		aO = c + 16
		goto j
	}
r:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	df = 0
	R = df
	aG = base.B2i32(gr&1 == df)
	goto aj
ak:
	if aG != 0 {
		S = R
		aK = u
		aL = aG
		aM = C
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gt = base.B2i32(aH == 0)
	if aH == 0 {
		S = R
		aK = u
		aL = aH
		aM = gt
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = gu
	ak = aH
	al = f + 4
	goto al
am:
	m.StepsLeft = b - 1
	gw = Fn9434(m, ak, aI, al)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = q
		i = R
		j = c
		k = aI
		l = ak
		n = al
		o = r
		p = 2
		goto a
	}
	aJ = gw
	goto an
ao:
	dg = base.B2i32(aJ == 0)
	if aJ == 0 {
		S = R
		aK = dg
		aL = ak
		aM = al
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = gz
	di = dg
	goto ap
aq:
	dl = aK
	dm = S
	goto at
ar:
	dk = S
	goto as
au:
	gC = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	d = gC
	goto av
aw:
	b3 = 0
	gE = m.G1
	if gE == 2 {
		goto cG
	}
	b4 = b3
	b5 = b3
cH:
	gL = m.G1
	if gL == 2 {
		goto cI
	}
	b6 = b3
cJ:
	gS = m.G1
	do = 0
	if base.B2i32(gS == do)|base.B2i32(b6 == do) != 0 {
		goto cK
	}
	b7 = b5
cL:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(b6 == 1) != 0 {
		goto cM
	}
	T = b4
cN:
	gY = m.G1
	if gY == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g8 = m.G1
	if g8 == 1 {
		h = q
		i = d
		j = c
		k = aN
		l = D
		n = v
		o = r
		p = 3
		goto a
	}
	b8 = dt
	goto ax
cG:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	gK = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	b4 = gJ
	b5 = gK
	goto cH
t:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = dr
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = b4
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = dq
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 8
	dt = 0
	goto s
cI:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	b6 = gR
	goto cJ
cK:
	m.StepsLeft = b - 1
	gT = Fn5822(m, 48)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		dq = b5
		dr = 0
		goto t
	}
	b7 = gT
	goto cL
cM:
	m.StepsLeft = b - 1
	gW = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gX = m.G1
	if gX == dp {
		dq = b7
		dr = dp
		goto t
	}
	T = gW
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = b7
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 27868112
	*(*int64)(unsafe.Add(a, uint32(T))) = 770
	dt = T
	goto s
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b8
	aP = base.B2i32(c == 0)
	goto az
aA:
	if aP != 0 {
		ai = q
		O = c
		F = aP
		G = D
		H = v
		I = r
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(hb&8223 != 8194)
	goto aB
aC:
	if aQ != 0 {
		Y = c
		bh = aQ
		bi = D
		bj = v
		t = r
		goto bl
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b9 = base.B2i32(hd&1 == 0)
	goto aD
aE:
	if b9 == 0 {
		goto cP
	}
cQ:
	cd = D
	N = v
	x = r
	a1 = d + 16
	goto k
cR:
	ca = du
	goto aF
cP:
	du = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if du != 0 {
		goto cR
	}
	goto cQ
aG:
	cb = 0
	hg = m.G1
	if hg == 2 {
		goto cS
	}
	dw = cb
	dx = cb
cT:
	hn = m.G1
	if hn == 2 {
		goto cU
	}
	dy = cb
cV:
	hu = m.G1
	if hu == 0 {
		goto cW
	}
	aR = dw
	aS = dx
cX:
	hx = m.G1
	if hx == 0 {
		goto cY
	}
	aT = aR
cZ:
	hz = m.G1
	dB = 0
	if base.B2i32(hz == dB)|base.B2i32(dy == dB) != 0 {
		goto c0
	}
	dC = aT
c1:
	cc = dC
u:
	hC = m.G1
	if hC == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hM = m.G1
	if hM == 1 {
		h = q
		i = d
		j = c
		k = ca
		l = D
		n = v
		o = r
		p = 4
		goto a
	}
	w = dE
	goto aH
cS:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(dv)))
	hm = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	dw = hl
	dx = hm
	goto cT
c3:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aT
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = aS
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 8
	dE = 0
	goto v
cU:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dy = ht
	goto cV
cW:
	hv = m.G0
	dz = hv - 16
	m.G0 = dz
	hw = *(*int32)(unsafe.Add(a, _consts[46]))
	aR = hw
	aS = dz
	goto cX
cY:
	if aR == 0 {
		goto c4
	}
	hy = *(*int32)(unsafe.Add(a, _consts[47]))
	if hy == 0 {
		cc = aR
		goto u
	}
	m.StepsLeft = b - 1
	dA = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dA
	aT = dA
	goto cZ
c4:
	cc = 28494832
	goto u
c0:
	m.StepsLeft = b - 1
	hA = Fn11198(m, aT)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		goto c3
	}
	dC = hA
	goto c1
c2:
	m.G0 = aS + 16
	dE = cc
	goto v
aI:
	if w == 0 {
		goto w
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if hO != 0 {
		goto w
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if hP == 0 {
		cd = w
		N = v
		x = r
		a1 = d + 16
		goto k
	}
w:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dF = 0
	U = dF
	aU = base.B2i32(hQ&1 == dF)
	goto aJ
aK:
	if aU != 0 {
		V = U
		aY = w
		aZ = aU
		a0 = r
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+96)))
	hS = base.B2i32(aV == 0)
	if aV == 0 {
		V = U
		aY = w
		aZ = aV
		a0 = hS
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = hT
	am = aV
	an = f + 12
	goto aL
aM:
	m.StepsLeft = b - 1
	hV = Fn9434(m, am, aW, an)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = q
		i = d
		j = c
		k = U
		l = aW
		n = am
		o = an
		p = 5
		goto a
	}
	aX = hV
	goto aN
aO:
	dG = base.B2i32(aX == 0)
	if aX == 0 {
		V = U
		aY = dG
		aZ = am
		a0 = an
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dH = hY
	dI = dG
	goto aP
aQ:
	dL = aY
	dM = V
	goto aT
aR:
	dK = V
	goto aS
aU:
	dN = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	a2 = dN
	a3 = base.B2i32(dN == 0)
	goto aV
aW:
	if a3 != 0 {
		a5 = a3
		goto a0
	}
	a4 = f + 4
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn10043(m, a2, 2136, a4)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		h = q
		i = d
		j = c
		k = a2
		l = a4
		n = N
		o = x
		p = 6
		goto a
	}
	goto aZ
a1:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a6 = base.B2i32(h5&1 == 0)
	goto a2
a3:
	if a6 == 0 {
		goto c5
	}
	dO = a6
c6:
	cj = dO
	ck = a5
	cl = N
	cm = x
	bg = c + 16
	goto l
c7:
	cf = ce
	goto a4
c5:
	ce = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ce != 0 {
		goto c7
	}
	dO = ce
	goto c6
a5:
	cg = 0
	h8 = m.G1
	if h8 == 2 {
		goto c8
	}
	dQ = cg
	dR = cg
c9:
	ig = m.G1
	if ig == 2 {
		goto da
	}
	dS = cg
db:
	in = m.G1
	if in == 0 {
		goto dc
	}
	a7 = dQ
	a8 = dR
dd:
	iq = m.G1
	if iq == 0 {
		goto de
	}
	a9 = a7
df:
	is = m.G1
	dV = 0
	if base.B2i32(is == dV)|base.B2i32(dS == dV) != 0 {
		goto dg
	}
	dW = a9
dh:
	ch = dW
x:
	iv = m.G1
	if iv == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iF = m.G1
	if iF == 1 {
		h = q
		i = d
		j = c
		k = cf
		l = a5
		n = N
		o = x
		p = 7
		goto a
	}
	y = dY
	goto a6
c8:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 8
	ic = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(dP)))
	ie = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = id
	dR = ie
	goto c9
dj:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = a9
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = a8
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	dY = 0
	goto y
da:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dS = im
	goto db
dc:
	io = m.G0
	dT = io - 16
	m.G0 = dT
	ip = *(*int32)(unsafe.Add(a, _consts[46]))
	a7 = ip
	a8 = dT
	goto dd
de:
	if a7 == 0 {
		goto dk
	}
	ir = *(*int32)(unsafe.Add(a, _consts[47]))
	if ir == 0 {
		ch = a7
		goto x
	}
	m.StepsLeft = b - 1
	dU = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = dU
	a9 = dU
	goto df
dk:
	ch = 28494832
	goto x
dg:
	m.StepsLeft = b - 1
	it = Fn11198(m, a9)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto dj
	}
	dW = it
	goto dh
di:
	m.G0 = a8 + 16
	dY = ch
	goto y
a7:
	if y == 0 {
		goto z
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if iH != 0 {
		goto z
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if dZ == 0 {
		cj = dZ
		ck = y
		cl = N
		cm = x
		bg = c + 16
		goto l
	}
z:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	d0 = 0
	W = d0
	ba = base.B2i32(iI&1 == d0)
	goto a8
a9:
	if ba != 0 {
		X = W
		bd = y
		be = ba
		bf = x
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ci == 0 {
		X = W
		bd = y
		be = ci
		bf = x
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(y)))
	bb = iK
	ao = ci
	ap = f + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	iM = Fn9434(m, ao, bb, ap)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		h = q
		i = d
		j = c
		k = W
		l = bb
		n = ao
		o = ap
		p = 8
		goto a
	}
	bc = iM
	goto bc
bd:
	d1 = base.B2i32(bc == 0)
	if bc == 0 {
		X = W
		bd = d1
		be = ao
		bf = ap
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d2 = iP
	d3 = d1
	goto be
bf:
	d4 = X
	goto bg
bh:
	d5 = c
	goto bi
bj:
	iS = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	d6 = iS
	goto bk
bm:
	iU = base.B2i32(q == 0)
	if q == 0 {
		ai = iU
		O = Y
		F = bh
		G = bi
		H = bj
		I = t
		goto b
	}
	d7 = base.B2i32(Y == 0)
	if Y == 0 {
		ai = d7
		O = Y
		F = bh
		G = bi
		H = bj
		I = t
		goto b
	}
	d8 = d7
	goto bn
bp:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&8223 != 8194 {
		goto dl
	}
dm:
	bl = aq
	aa = base.B2i32(d == e)
	goto bq
dl:
	if e&3 != 0 {
		ai = aq
		O = e
		F = bk
		G = Z
		H = E
		I = t
		goto b
	}
	if aq&31 != 28 {
		ai = aq
		O = e
		F = bk
		G = Z
		H = E
		I = t
		goto b
	}
	goto dm
br:
	if aa != 0 {
		ct = bl
		av = aa
		bA = Z
		ae = E
		goto n
	}
	cn = base.B2i32(bl&65536 == 0)
	goto bs
bt:
	if cn == 0 {
		goto dn
	}
	eb = Z
do:
	cs = aa
	at = eb
	au = E
	bw = e + 16
	goto m
dp:
	cp = ea
	ab = co
	goto bu
dn:
	co = e + 96
	ea = *(*int32)(unsafe.Add(a, uint32(co)))
	if ea != 0 {
		goto dp
	}
	eb = co
	goto do
bv:
	cq = 0
	iZ = m.G1
	if iZ == 2 {
		goto dq
	}
	ed = cq
	ee = cq
dr:
	i6 = m.G1
	if i6 == 2 {
		goto ds
	}
	ef = cq
dt:
	jd = m.G1
	if jd == 0 {
		goto du
	}
	bm = ed
	bn = ee
dv:
	jg = m.G1
	if jg == 0 {
		goto dw
	}
	bo = bm
dx:
	ji = m.G1
	ei = 0
	if base.B2i32(ji == ei)|base.B2i32(ef == ei) != 0 {
		goto dy
	}
	ej = bo
dz:
	cr = ej
A:
	jl = m.G1
	if jl == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jv = m.G1
	if jv == 1 {
		h = cp
		i = d
		j = e
		k = aa
		l = ab
		n = E
		o = t
		p = 9
		goto a
	}
	z = el
	goto bw
dq:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = i4
	ee = i5
	goto dr
dB:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bo
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = bn
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 8
	el = 0
	goto B
ds:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ef = jc
	goto dt
du:
	je = m.G0
	eg = je - 16
	m.G0 = eg
	jf = *(*int32)(unsafe.Add(a, _consts[46]))
	bm = jf
	bn = eg
	goto dv
dw:
	if bm == 0 {
		goto dC
	}
	jh = *(*int32)(unsafe.Add(a, _consts[47]))
	if jh == 0 {
		cr = bm
		goto A
	}
	m.StepsLeft = b - 1
	eh = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = eh
	bo = eh
	goto dx
dC:
	cr = 28494832
	goto A
dy:
	m.StepsLeft = b - 1
	jj = Fn11198(m, bo)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto dB
	}
	ej = jj
	goto dz
dA:
	m.G0 = bn + 16
	el = cr
	goto B
bx:
	if z == 0 {
		goto C
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if jx != 0 {
		goto C
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if jy == 0 {
		cs = z
		at = ab
		au = E
		bw = e + 16
		goto m
	}
C:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	em = 0
	ac = em
	bp = base.B2i32(jz&1 == em)
	goto by
bz:
	if bp != 0 {
		ad = ac
		bt = z
		bu = ab
		bv = bp
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	jB = base.B2i32(bq == 0)
	if bq == 0 {
		ad = ac
		bt = z
		bu = bq
		bv = jB
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, uint32(z)))
	br = jC
	ar = bq
	as = f + 12
	goto bA
bB:
	m.StepsLeft = b - 1
	jE = Fn9434(m, ar, br, as)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		h = ac
		i = d
		j = e
		k = br
		l = ar
		n = as
		o = t
		p = 10
		goto a
	}
	bs = jE
	goto bC
bD:
	en = base.B2i32(bs == 0)
	if bs == 0 {
		ad = ac
		bt = en
		bu = ar
		bv = as
		goto g
	}
	jH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = jH
	ep = en
	goto bE
bF:
	es = bt
	et = ad
	goto bI
bG:
	er = ad
	goto bH
bJ:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	jK = base.B2i32(bx == 0)
	if bx == 0 {
		ct = bx
		av = jK
		bA = at
		ae = au
		goto n
	}
	by = bx
	bz = f + 4
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10043(m, by, 2136, bz)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		h = by
		i = d
		j = e
		k = bz
		l = at
		n = au
		o = t
		p = 11
		goto a
	}
	goto bM
bN:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bB = base.B2i32(jO&1 == 0)
	goto bO
bP:
	if bB == 0 {
		goto dD
	}
	eu = bB
	ev = bA
dE:
	cz = eu
	bM = av
	bN = ev
	bO = ae
	bP = e + 16
	goto o
dF:
	cw = cv
	af = cu
	goto bQ
dD:
	cu = e + 96
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv != 0 {
		goto dF
	}
	eu = cv
	ev = cu
	goto dE
bR:
	cx = 0
	jR = m.G1
	if jR == 2 {
		goto dG
	}
	ex = cx
	ey = cx
dH:
	jY = m.G1
	if jY == 2 {
		goto dI
	}
	ez = cx
dJ:
	j5 = m.G1
	if j5 == 0 {
		goto dK
	}
	bC = ex
	bD = ey
dL:
	j8 = m.G1
	if j8 == 0 {
		goto dM
	}
	bE = bC
dN:
	ka = m.G1
	eC = 0
	if base.B2i32(ka == eC)|base.B2i32(ez == eC) != 0 {
		goto dO
	}
	eD = bE
dP:
	cy = eD
D:
	kd = m.G1
	if kd == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	kn = m.G1
	if kn == 1 {
		h = cw
		i = d
		j = e
		k = av
		l = af
		n = ae
		o = t
		p = 12
		goto a
	}
	A = eF
	goto bS
dG:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(ew)))
	jX = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ex = jW
	ey = jX
	goto dH
dR:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = bD
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 8
	eF = 0
	goto E
dI:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	ez = j4
	goto dJ
dK:
	j6 = m.G0
	eA = j6 - 16
	m.G0 = eA
	j7 = *(*int32)(unsafe.Add(a, _consts[46]))
	bC = j7
	bD = eA
	goto dL
dM:
	if bC == 0 {
		goto dS
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if j9 == 0 {
		cy = bC
		goto D
	}
	m.StepsLeft = b - 1
	eB = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = eB
	bE = eB
	goto dN
dS:
	cy = 28494832
	goto D
dO:
	m.StepsLeft = b - 1
	kb = Fn11198(m, bE)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto dR
	}
	eD = kb
	goto dP
dQ:
	m.G0 = bD + 16
	eF = cy
	goto E
bT:
	if A == 0 {
		goto F
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(A+72))))
	if kp != 0 {
		goto F
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(A+73))))
	if eG == 0 {
		cz = eG
		bM = A
		bN = af
		bO = ae
		bP = e + 16
		goto o
	}
F:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	eH = 0
	ag = eH
	bF = base.B2i32(kq&1 == eH)
	goto bU
bV:
	if bF != 0 {
		ah = ag
		bJ = A
		bK = af
		bL = bF
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	ks = base.B2i32(bG == 0)
	if bG == 0 {
		ah = ag
		bJ = A
		bK = bG
		bL = ks
		goto h
	}
	kt = *(*int32)(unsafe.Add(a, uint32(A)))
	bH = kt
	aw = bG
	ax = f + 12
	goto bW
bX:
	m.StepsLeft = b - 1
	kv = Fn9434(m, aw, bH, ax)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		h = ag
		i = d
		j = e
		k = bH
		l = aw
		n = ax
		o = t
		p = 13
		goto a
	}
	bI = kv
	goto bY
bZ:
	eI = base.B2i32(bI == 0)
	if bI == 0 {
		ah = ag
		bJ = eI
		bK = aw
		bL = ax
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eJ = ky
	eK = eI
	goto b0
b1:
	eL = ah
	goto b2
b3:
	eM = e
	goto b4
b5:
	cA = bP + 4
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB != 0 {
		d9 = cA
		e = cB
		bk = bM
		Z = bN
		E = bO
		goto bo
	}
	eN = cA
	eO = cB
	goto b6
b7:
	kC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC+12)))
	bQ = kD
	goto b8
b9:
	eP = 0
	kF = m.G1
	if kF == 2 {
		goto dT
	}
	bR = bQ
	eR = eP
dU:
	kM = m.G1
	if kM == 2 {
		goto dV
	}
	eS = eP
dW:
	kT = m.G1
	if kT == 0 {
		goto dX
	}
	cC = eR
dY:
	kV = m.G1
	eT = 0
	if base.B2i32(kV == eT)|base.B2i32(eS == eT) != 0 {
		goto dZ
	}
	eU = bR
d0:
	kY = m.G1
	if kY == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k8 = m.G1
	if k8 == 1 {
		h = bQ
		i = d
		j = O
		k = F
		l = G
		n = H
		o = I
		p = 14
		goto a
	}
	ay = eW
	goto ca
dT:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 8
	kJ = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	kL = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	bR = kK
	eR = kL
	goto dU
d2:
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = 0
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 4
	k4 = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = bR
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = cC
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 8
	eW = 0
	goto G
dV:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	eS = kS
	goto dW
dX:
	kU = *(*int32)(unsafe.Add(a, _consts[23]))
	cC = kU
	goto dY
dZ:
	m.StepsLeft = b - 1
	kW = Fn4011(m, cC, bR)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto d2
	}
	eU = kW
	goto d0
d1:
	eW = eU
	goto G
cb:
	la = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = la
	goto cc
cd:
	eX = 0
	lc = m.G1
	if lc == 2 {
		goto d3
	}
	cD = bS
	cE = 2135
	bU = ay
	eY = eX
d4:
	ll = m.G1
	if ll == 2 {
		goto d5
	}
	eZ = eX
d6:
	ls = m.G1
	if ls == 0 {
		goto d7
	}
	cF = cE
	cG = eY
d8:
	lu = m.G1
	e0 = 0
	if base.B2i32(lu == e0)|base.B2i32(eZ == e0) != 0 {
		goto d9
	}
	e1 = bU
ea:
	lx = m.G1
	if lx == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	lH = m.G1
	if lH == 1 {
		h = bS
		i = d
		j = ay
		k = F
		l = G
		n = H
		o = I
		p = 15
		goto a
	}
	e3 = e2
	goto ce
d3:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 16
	lg = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(bT)))
	li = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	cD = lh
	cE = li
	bU = lj
	eY = lk
	goto d4
ec:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = cH
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cD
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = cG
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	e2 = 0
	goto H
d5:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	eZ = lr
	goto d6
d7:
	lt = m.G0
	az = lt - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = cE
	cF = az + 8
	cG = az
	goto d8
d9:
	cH = 0
	m.StepsLeft = b - 1
	lv = Fn9454(m, cD, 4467, cH, cF, cH)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto ec
	}
	e1 = lv
	goto ea
eb:
	m.G0 = cG + 16
	e2 = e1
	goto H
cf:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(cI+20)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if 5 <= uint32(cJ) {
		goto ed
	}
	e4 = 0
ee:
	m.StepsLeft = b - 1
	Fn5847(m, lJ, int32(int64(e4)+int64(int32(12)<<(uint(cJ)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, cI, 24)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 16
	m.StepsLeft = b
	return ay
ed:
	lK = *(*int32)(unsafe.Add(a, uint32(cJ<<3)+uint32(_consts[48])))
	e4 = lK << 2
	goto ee
ch:
	fb = 0
	lM = m.G1
	if lM == 2 {
		goto ef
	}
	bW = cK
	cM = fb
	cN = 1
eg:
	lU = m.G1
	if lU == 2 {
		goto eh
	}
	cO = fb
ei:
	l4 = m.G1
	fc = 0
	if base.B2i32(l4 == fc)|base.B2i32(cO == fc) != 0 {
		goto ej
	}
	cP = bW
ek:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(cO == 1) != 0 {
		goto el
	}
em:
	l9 = m.G1
	if l9 == 0 {
		goto en
	}
eo:
	mj = m.G1
	if mj == 1 {
		h = cK
		i = e5
		j = e6
		k = e7
		l = e8
		n = e9
		o = fa
		p = 16
		goto a
	}
	goto ci
ef:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 12
	lQ = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(cL)))
	lS = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	bW = lR
	cM = lS
	cN = lT
	goto eg
I:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = ff
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fe
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cN
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 12
	goto eo
eh:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	cO = l3
	goto ei
ej:
	m.StepsLeft = b - 1
	l5 = Fn10851(m, bW, cM, cN)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		fe = bW
		ff = 0
		goto I
	}
	cP = l5
	goto ek
el:
	m.StepsLeft = b - 1
	Fn5257(m, cP)
	a = m.M
	b = m.StepsLeft
	fd = 1
	l8 = m.G1
	if l8 == fd {
		fe = cP
		ff = fd
		goto I
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, fh, fi, fj, fk, fl, K, fm, fn, fo, fp, fq, fr, fs, bE, y int32
	var t, E, cM, cN, cO, ft, fu, fv, fw, fx, fy, fz, d, fA, fB, cP int32
	var cQ, aD, aE, L, fC, cR, cS, fD, bF, bG, fE, cT, cU, fF, fG, fH int32
	var fI, fJ, cV, fK, fL, bH, bI, fM, fN, fO, fP, fQ, fR, fS, fT, cW int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, cX, f2, f3, f4, f5, f6, e, U int32
	var f7, aF, f8, cY, cZ, f9, aG, ga, gb, c0, gc, aH, gd, ge, c1, f int32
	var aI, F, gf, aJ, gg, c2, c3, gh, aK, gi, gj, gk, aL, gl, gm, c4 int32
	var g, aM, N, gn, aN, gp, c5, c6, gq, V, c7, gr, q, aO, gs, G int32
	var gt, bJ, c8, c9, da, gu, aP, gv, aQ, gw, db, dc, bK, ak, gx, aR int32
	var gy, gz, gA, gB, gC, al, gD, gE, gF, gG, gH, W, aS, dd, de, df int32
	var gI, gJ, gK, gL, gM, gN, gO, bL, gP, gQ, O, dg, am, aT, aU, gR int32
	var dh, gS, gT, an, gU, bM, gV, bN, aV, gW, gX, di, aW, dj, gY, bO int32
	var gZ, g0, bP, g1, dk, dl, dm, g2, dn, do, dp, g3, g4, g5, g6, g7 int32
	var g8, ao, g9, ha, hb, dq, hc, ap, hd, bQ, bR, he, bS, dr, aX, aY int32
	var hf, hg, ds, c, B, u, hh, aZ, hi, dt, du, hj, X, dv, hk, r int32
	var a0, hl, H, hm, bT, dw, dx, dy, hn, a1, ho, a2, hp, dz, dA, bU int32
	var aq, hq, a3, hr, hs, ht, hu, hv, ar, hw, hx, hy, hz, hA, Y, a4 int32
	var dB, dC, dD, hB, hC, hD, hE, hF, hG, hH, bV, hI, hJ, P, dE, as int32
	var a5, a6, hK, dF, hL, hM, at, hN, bW, hO, bX, a7, hP, hQ, dG, a8 int32
	var dH, hR, bY, hS, hT, bZ, hU, dI, dJ, dK, hV, dL, dM, dN, hW, hX int32
	var hY, hZ, h0, h1, au, h2, h3, h4, dO, h5, av, h6, b0, b1, h7, b2 int32
	var dP, a9, ba, h8, h9, dQ, h, C, x, ia, bb, ib, dR, dS, ic, id int32
	var dT, dU, dV, b3, b4, ie, b5, ig, ih, ii, ij, ik, dW, il, im, v int32
	var dX, in, io, ip, iq, ir, is, it, dY, iu, dZ, iv, iw, ix, iy, bc int32
	var d0, iz, Z, d1, iA, iB, b6, b7, iC, d2, d3, iD, iE, d4, iF, d5 int32
	var b8, iG, iH, iI, iJ, iK, iL, iM, d6, iN, iO, iP, aw, iQ, bd, iR int32
	var iS, aa, iT, iU, be, iV, iW, iX, D, iY, s, iZ, bf, i0, d7, b9 int32
	var i1, i2, ca, i3, bg, i4, d8, i5, i6, bh, i7, cb, i8, cc, i9, ja int32
	var jb, jc, jd, d9, je, jf, cd, ea, jg, jh, ji, jj, jk, jl, jm, eb int32
	var jn, I, ec, jo, jp, jq, ab, bi, ed, jr, ac, ee, js, jt, ce, cf int32
	var ju, ef, eg, jv, jw, eh, jx, ei, cg, jy, jz, jA, jB, jC, jD, jE int32
	var ej, jF, jG, jH, ax, jI, bj, jJ, ad, jK, jL, bk, jM, jN, jO, Q int32
	var jP, ek, jQ, el, jR, jS, jT, bl, jU, em, ch, jV, jW, jX, jY, jZ int32
	var ci, j0, j1, j2, R, en, eo, j3, j4, j5, j6, j7, j8, j9, cj, ka int32
	var kb, ep, ck, bm, kc, kd, bn, ke, eq, kf, kg, cl, kh, ki, bo, kj int32
	var er, kk, kl, cm, km, es, et, eu, ev, kn, ko, kp, kq, kr, ks, cn int32
	var kt, ku, kv, kw, kx, co, ky, kz, kA, cp, kB, p, cq, kC, bp, kD int32
	var kE, bq, kF, kG, kH, br, kI, ew, cr, kJ, cs, kK, kL, kM, kN, kO int32
	var ex, kP, kQ, z, ey, kR, kS, kT, kU, kV, kW, kX, ct, kY, ez, cu int32
	var ae, kZ, eA, k0, k1, k2, k3, eB, k4, k5, cv, k6, af, k7, k8, bs int32
	var k9, eC, la, eD, lb, eE, lc, eF, bt, ld, eG, eH, eI, le, lf, lg int32
	var lh, li, lj, eJ, lk, ll, lm, cw, ln, cx, lo, lp, ay, eK, lq, cy int32
	var lr, ls, lt, lu, lv, eL, lw, lx, A, eM, ly, lz, lA, lB, lC, lD int32
	var lE, cz, lF, eN, cA, ag, lG, eO, lH, lI, lJ, lK, eP, lL, lM, cB int32
	var lN, ah, lO, lP, bu, lQ, eQ, lR, eR, lS, eS, lT, eT, bv, lU, eU int32
	var eV, eW, lV, lW, lX, lY, lZ, l4, eX, l5, l6, l7, cC, l8, bw, l9 int32
	var eY, az, ma, mb, bx, mc, cD, md, me, mf, mg, mh, cE, mi, mj, mk int32
	var by, eZ, e0, ml, mm, mn, mo, mp, mq, mr, cF, ms, mt, cG, e1, bz int32
	var cH, mu, e2, mv, mw, J, mx, cI, my, mz, mA, e3, mB, mC, e4, e5 int32
	var e6, mD, mE, mF, mG, mH, mI, cJ, mJ, mK, mL, e7, mM, bA, mN, mO int32
	var mP, bB, mQ, mR, mS, cK, mT, S, bC, mU, ai, e8, mV, e9, mW, fa int32
	var fb, fc, fd, mX, fe, ff, aA, bD, aB, aj, mY, cL, mZ, m0, m1, fg int32
	var w, m2, i, j, k, l, n, o, m3, m4, m5, m6, m7, m8, T, m9 int32
	var na, nb int32
	var nc, nd, ne, nf float64
	aC = 0
	fh = m.G1
	if fh == 2 {
		goto Z
	}
	bE = l0
	y = l1
	t = l2
	E = l3
	cM = aC
	cN = aC
	cO = aC
aa:
	ft = m.G1
	if ft == 2 {
		goto ab
	}
	d = aC
ac:
	fA = m.G1
	if fA == 0 {
		goto ad
	}
	aD = cM
	aE = cN
	L = cO
ae:
	fC = m.G1
	if fC == 0 {
		goto af
	}
	bF = bE
	bG = aE
ag:
	fE = m.G1
	cT = 0
	if base.B2i32(fE == cT)|base.B2i32(d == cT) != 0 {
		goto ah
	}
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	e = bF
	U = bG
ak:
	f7 = m.G1
	if f7 != 0 {
		goto al
	}
	aF = base.B2i32(y == 0)
am:
	f8 = m.G1
	if f8 == 0 {
		goto an
	}
	aG = aF
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 1) != 0 {
		goto ap
	}
	aH = y
aq:
	gd = m.G1
	if gd == 0 {
		goto ar
	}
	c1 = U
as:
	f = aH
	aI = aG
	F = c1
l:
	gf = m.G1
	if gf != 0 {
		goto at
	}
	aJ = base.B2i32(t == 0)
au:
	gg = m.G1
	if gg == 0 {
		goto av
	}
	aK = aJ
aw:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
	aL = t
ay:
	gl = m.G1
	if gl == 0 {
		goto az
	}
	c4 = F
aA:
	g = aL
	aM = aK
	N = c4
m:
	gn = m.G1
	if gn != 0 {
		goto aB
	}
	aN = base.B2i32(f == 0)
aC:
	gp = m.G1
	if gp == 0 {
		goto aD
	}
	q = aN
	aO = N
aE:
	gs = m.G1
	if gs == 0 {
		goto aF
	}
	ak = aO
aG:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 3) != 0 {
		goto aH
	}
	ap = q
aI:
	hd = m.G1
	if hd == 0 {
		goto aJ
	}
	bQ = ap
	bR = ak
aK:
	he = m.G1
	if he == 0 {
		goto aL
	}
	dr = bQ
aM:
	aX = dr
	aY = bR
n:
	hf = m.G1
	if hf == 0 {
		goto aN
	}
	ds = f
aO:
	c = ds
	B = aX
	u = aY
c:
	hh = m.G1
	if hh != 0 {
		goto aP
	}
	aZ = base.B2i32(g == 0)
aQ:
	hi = m.G1
	if hi == 0 {
		goto aR
	}
	r = aZ
	a0 = u
aS:
	hl = m.G1
	if hl == 0 {
		goto aT
	}
	aq = a0
aU:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(d == 4) != 0 {
		goto aV
	}
	av = r
aW:
	h6 = m.G1
	if h6 == 0 {
		goto aX
	}
	b0 = av
	b1 = aq
aY:
	h7 = m.G1
	if h7 == 0 {
		goto aZ
	}
	dP = b0
a0:
	a9 = dP
	ba = b1
o:
	h8 = m.G1
	if h8 == 0 {
		goto a1
	}
	dQ = g
a2:
	h = dQ
	C = a9
	x = ba
d:
	ia = m.G1
	if ia != 0 {
		goto a3
	}
	bb = base.B2i32(c == 0)
a4:
	ib = m.G1
	if ib == 0 {
		goto a5
	}
	b4 = bb
a6:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 5) != 0 {
		goto a7
	}
	bd = b4
a8:
	iR = m.G1
	if iR == 0 {
		goto a9
	}
	aa = bd
e:
	iT = m.G1
	if iT == 0 {
		goto ba
	}
	be = aa
bb:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 6) != 0 {
		goto bc
	}
	D = be
bd:
	iY = m.G1
	if iY != 0 {
		goto be
	}
	s = base.B2i32(h != 10)
bf:
	iZ = m.G1
	if iZ == 0 {
		goto bg
	}
	bf = h
bh:
	i0 = m.G1
	if i0 == 0 {
		goto bi
	}
	b9 = bf
bj:
	i1 = m.G1
	if i1 == 0 {
		goto bk
	}
	bg = b9
bl:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 7) != 0 {
		goto bm
	}
	bh = bg
bn:
	i7 = m.G1
	if i7 == 0 {
		goto bo
	}
	cb = bh
bp:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 8) != 0 {
		goto bq
	}
	bj = cb
br:
	jJ = m.G1
	if jJ == 0 {
		goto bs
	}
	ad = bj
f:
	jK = m.G1
	if jK == 0 {
		goto bt
	}
	bk = ad
bu:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 9) != 0 {
		goto bv
	}
	Q = bk
bw:
	jP = m.G1
	if Q != 0 {
		goto bx
	}
	ek = 1
by:
	if ek == 0 {
		fb = e
		fc = Q
		fd = D
		goto bz
	}
	jQ = m.G1
	if E != 0 {
		goto bA
	}
	el = 1
bB:
	if el != 0 {
		goto bC
	}
	co = D
bD:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 12) != 0 {
		goto bE
	}
	cp = co
bF:
	kB = m.G1
	if kB == 0 {
		w = cp
		goto b
	}
	p = Q
	cq = cp
bG:
	kC = m.G1
	if kC != 0 {
		goto bH
	}
	bp = base.B2i32(cq == 0)
bI:
	kD = m.G1
	if kD == 0 {
		goto bJ
	}
	bq = bp
bK:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 13) != 0 {
		goto bL
	}
	br = bq
bM:
	kI = m.G1
	if kI == 0 {
		goto bN
	}
	cr = br
bO:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 14) != 0 {
		goto bP
	}
	cx = cr
bQ:
	lo = m.G1
	lp = m.G1
	if lp != 0 {
		goto bR
	}
	ay = base.B2i32(cx == 0)
bS:
	if ay != 0 {
		goto bT
	}
	eK = 1
bU:
	if eK != 0 {
		goto bV
	}
	az = ay
bW:
	ma = m.G1
	if ma == 0 {
		goto bX
	}
	bx = e
bY:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 16) != 0 {
		goto bZ
	}
	bA = bx
b0:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(d == 17) != 0 {
		goto b1
	}
	bB = bA
b2:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 18) != 0 {
		goto b3
	}
	cK = az
b4:
	mT = m.G1
	if mT == 0 {
		w = cK
		goto b
	}
	S = bB
	bC = cK
p:
	mU = m.G1
	if mU == 0 {
		goto b5
	}
	fb = S
	fc = p
	fd = bC
bz:
	mX = m.G1
	if mX == 0 {
		goto b6
	}
	fe = fc
	ff = fd
b7:
	aA = fb
	bD = c
	aB = fe
	aj = ff
q:
	mY = m.G1
	if mY == 0 {
		goto b8
	}
	cL = bD
b9:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(d == 19) != 0 {
		goto ca
	}
	fg = aj
cb:
	w = fg
b:
	m2 = m.G1
	if m2 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 28
	fl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	fn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bE = fm
	y = fs
	t = fn
	E = fo
	cM = fp
	cN = fq
	cO = fr
	goto aa
a:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = o
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = L
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 28
	m.StepsLeft = b
	return 0
ab:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	d = fz
	goto ac
ad:
	fB = m.G0
	cP = fB - 16
	m.G0 = cP
	cQ = 2
	aD = cQ
	aE = base.B2i32(y == cQ)
	L = cP
	goto ae
af:
	if aE == 0 {
		goto cd
	}
	cS = aE
ce:
	fD = base.B2i32(E == 0)
	if E == 0 {
		w = aD
		goto b
	}
	bF = fD
	bG = cS
	goto ag
cd:
	cR = base.B2i32(t != 2)
	if t != 2 {
		e = bE
		U = cR
		goto ak
	}
	cS = cR
	goto ce
ah:
	cU = 2
	fF = m.G1
	if fF == cU {
		goto cf
	}
	bH = cU
	bI = 25171269
cg:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto ch
	}
	cW = 0
ci:
	if base.B2i32(fM == 0)|base.B2i32(cW == 0) != 0 {
		goto cj
	}
ck:
	fV = m.G1
	if fV == 0 {
		goto cl
	}
cm:
	f5 = m.G1
	if f5 == 1 {
		i = bF
		j = y
		k = t
		l = aD
		n = bG
		o = 0
		goto a
	}
	goto ai
cf:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cV)))
	fL = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	bH = fK
	bI = fL
	goto cg
cn:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bH
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = bI
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	goto cm
ch:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cW = fT
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5146(m, bH, bI, 25176534)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto cn
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aF = aD
	goto am
an:
	if aF != 0 {
		f = y
		aI = aF
		F = U
		goto l
	}
	cY = y & 3
	if cY != 0 {
		f = y
		aI = cY
		F = U
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	f9 = base.B2i32(cZ&31 != 5)
	if cZ&31 != 5 {
		f = y
		aI = f9
		F = U
		goto l
	}
	aG = 2
	goto ao
ap:
	m.StepsLeft = b - 1
	gb = Fn4593(m, y, E)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gc = m.G1
	if gc == c0 {
		i = e
		j = y
		k = t
		l = aG
		n = U
		o = c0
		goto a
	}
	aH = gb
	goto aq
ar:
	ge = base.B2i32(aH == 2)
	if aH == 2 {
		w = aG
		goto b
	}
	c1 = ge
	goto as
at:
	aJ = aI
	goto au
av:
	if aJ != 0 {
		g = t
		aM = aJ
		N = F
		goto m
	}
	c2 = t & 3
	if c2 != 0 {
		g = t
		aM = c2
		N = F
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	gh = base.B2i32(c3&31 != 5)
	if c3&31 != 5 {
		g = t
		aM = gh
		N = F
		goto m
	}
	aK = 2
	goto aw
ax:
	m.StepsLeft = b - 1
	gj = Fn4593(m, t, E)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = e
		j = f
		k = t
		l = aK
		n = F
		o = 2
		goto a
	}
	aL = gj
	goto ay
az:
	gm = base.B2i32(aL == 2)
	if aL == 2 {
		w = aK
		goto b
	}
	c4 = gm
	goto aA
aB:
	aN = aM
	goto aC
aD:
	if aN != 0 {
		c = f
		B = aN
		u = N
		goto c
	}
	c5 = f & 3
	if c5 != 0 {
		c = f
		B = c5
		u = N
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	gq = base.B2i32(c6&31 != 14)
	if c6&31 != 14 {
		c = f
		B = gq
		u = N
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if V == 0 {
		goto y
	}
	if V&3 != 0 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	gr = base.B2i32(c7&31 == 4)
	if c7&31 == 4 {
		c = f
		B = V
		u = gr
		goto c
	}
y:
	q = V
	aO = V & 1
	goto aE
aF:
	if aO != 0 {
		bJ = aO
		goto z
	}
	G = q & 2
	if q == 0 {
		goto A
	}
	if G != 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(q)))
	switch gt&31 - 4 {
	case 0:
		bQ = q
		bR = G
		goto aK
	default:
	case 6:
		bJ = G
		goto z
	case 11:
		goto co
	}
A:
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if gu&32 != 0 {
		bK = G
		goto B
	}
	aP = 0
	gv = base.B2i32(base.B2i32(G == aP) == base.B2i32(q == aP))
	if base.B2i32(G == aP) == base.B2i32(q == aP) {
		c = f
		B = q
		u = gv
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	if aQ == gw {
		bK = aQ
		goto B
	}
	db = *(*int32)(unsafe.Add(a, _consts[51]))
	dc = base.B2i32(db == aQ)
	if db == aQ {
		c = f
		B = q
		u = dc
		goto c
	}
	bK = dc
B:
	ak = bK
	goto aG
co:
	c9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	da = base.B2i32(c9 == 1)
	if c9 == 1 {
		aX = da
		aY = G
		goto n
	}
	c = f
	B = da
	u = G
	goto c
z:
	c8 = base.B2i32(q == 1)
	if q == 1 {
		aX = c8
		aY = bJ
		goto n
	}
	c = f
	B = c8
	u = bJ
	goto c
aH:
	aR = 0
	gy = m.G1
	if gy == 2 {
		goto cp
	}
	W = q
	aS = 1
	dd = aR
	de = aR
	df = aR
cq:
	gI = m.G1
	if gI == 2 {
		goto cr
	}
	bL = aR
cs:
	gP = m.G1
	if gP == 0 {
		goto ct
	}
	am = dd
	aT = de
	aU = df
cu:
	gR = m.G1
	dh = 0
	if base.B2i32(gR == dh)|base.B2i32(bL == dh) != 0 {
		goto cv
	}
	an = aT
cw:
	gU = m.G1
	if gU != 0 {
		goto cx
	}
	bM = base.B2i32(an == 0)
cy:
	gV = m.G1
	if gV == 0 {
		goto cz
	}
	dj = an
cA:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(bL == 1) != 0 {
		goto cB
	}
	bP = W
cC:
	g1 = m.G1
	if g1 != 0 {
		goto cD
	}
	if bP&-3 != 0 {
		goto cE
	}
	dk = 0
cF:
	dl = dk
cG:
	dm = dl
cH:
	g2 = m.G1
	if g2 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hc = m.G1
	if hc == 1 {
		i = e
		j = f
		k = g
		l = q
		n = ak
		o = 3
		goto a
	}
	ap = dq
	goto aI
cp:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 20
	gC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(al)))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	W = gD
	aS = gH
	dd = gE
	de = gF
	df = gG
	goto cq
D:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = dp
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = W
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = do
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 20
	dq = 0
	goto C
cr:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bL = gO
	goto cs
ct:
	gQ = m.G0
	O = gQ - 32
	m.G0 = O
	dg = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = dg
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 303130
	am = O
	aT = dg
	aU = O + 8
	goto cu
cv:
	m.StepsLeft = b - 1
	gS = Fn10884(m, aT, W, 140, aU)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		dn = aT
		do = aU
		dp = 0
		goto D
	}
	an = gS
	goto cw
cx:
	bM = aU
	goto cy
cz:
	if bM != 0 {
		aW = an
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bN == 0 {
		aW = bN
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gW&15 != 1 {
		aW = aV
		goto i
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if gX != 3714 {
		aW = aV
		goto i
	}
	if W == aS {
		goto cJ
	}
	di = 0
cK:
	dm = di
	goto cH
i:
	*(*int32)(unsafe.Add(a, uint32(am))) = aS
	dj = aW
	goto cA
cJ:
	di = 6
	goto cK
cB:
	bO = 1
	m.StepsLeft = b - 1
	gZ = Fn10885(m, W, 140, bO, am)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == bO {
		dn = dj
		do = bM
		dp = bO
		goto D
	}
	bP = gZ
	goto cC
cD:
	dl = bP
	goto cG
cE:
	dk = 6
	goto cF
cI:
	m.G0 = am + 32
	dq = dm
	goto C
aJ:
	if ap != 0 {
		aX = ap
		aY = ak
		goto n
	}
	c = f
	B = ap
	u = ak
	goto c
aL:
	nc = *(*float64)(unsafe.Add(a, uint32(bQ+12)))
	bS = base.F64_ne(nc, float64(0))
	if bS != 0 {
		c = f
		B = bS
		u = bR
		goto c
	}
	dr = bS
	goto aM
aN:
	hg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ds = hg
	goto aO
aP:
	aZ = B
	goto aQ
aR:
	if aZ != 0 {
		h = g
		C = aZ
		x = u
		goto d
	}
	dt = g & 3
	if dt != 0 {
		h = g
		C = dt
		x = u
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	hj = base.B2i32(du&31 != 14)
	if du&31 != 14 {
		h = g
		C = hj
		x = u
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if X == 0 {
		goto E
	}
	if X&3 != 0 {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(X)))
	hk = base.B2i32(dv&31 == 4)
	if dv&31 == 4 {
		h = g
		C = X
		x = hk
		goto d
	}
E:
	r = X
	a0 = X & 1
	goto aS
aT:
	if a0 != 0 {
		bT = a0
		goto F
	}
	H = r & 2
	if r == 0 {
		goto G
	}
	if H != 0 {
		goto G
	}
	hm = *(*int32)(unsafe.Add(a, uint32(r)))
	switch hm&31 - 4 {
	case 0:
		b0 = r
		b1 = H
		goto aY
	default:
	case 6:
		bT = H
		goto F
	case 11:
		goto cL
	}
G:
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hn&32 != 0 {
		bU = H
		goto H
	}
	a1 = 0
	ho = base.B2i32(base.B2i32(H == a1) == base.B2i32(r == a1))
	if base.B2i32(H == a1) == base.B2i32(r == a1) {
		h = g
		C = r
		x = ho
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	hp = *(*int32)(unsafe.Add(a, _consts[0]))
	if a2 == hp {
		bU = a2
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, _consts[51]))
	dA = base.B2i32(dz == a2)
	if dz == a2 {
		h = g
		C = r
		x = dA
		goto d
	}
	bU = dA
H:
	aq = bU
	goto aU
cL:
	dx = *(*int32)(unsafe.Add(a, uint32(r+12)))
	dy = base.B2i32(dx == 1)
	if dx == 1 {
		a9 = dy
		ba = H
		goto o
	}
	h = g
	C = dy
	x = H
	goto d
F:
	dw = base.B2i32(r == 1)
	if r == 1 {
		a9 = dw
		ba = bT
		goto o
	}
	h = g
	C = dw
	x = bT
	goto d
aV:
	a3 = 0
	hr = m.G1
	if hr == 2 {
		goto cM
	}
	Y = r
	a4 = 1
	dB = a3
	dC = a3
	dD = a3
cN:
	hB = m.G1
	if hB == 2 {
		goto cO
	}
	bV = a3
cP:
	hI = m.G1
	if hI == 0 {
		goto cQ
	}
	as = dB
	a5 = dC
	a6 = dD
cR:
	hK = m.G1
	dF = 0
	if base.B2i32(hK == dF)|base.B2i32(bV == dF) != 0 {
		goto cS
	}
	at = a5
cT:
	hN = m.G1
	if hN != 0 {
		goto cU
	}
	bW = base.B2i32(at == 0)
cV:
	hO = m.G1
	if hO == 0 {
		goto cW
	}
	dH = at
cX:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(bV == 1) != 0 {
		goto cY
	}
	bZ = Y
cZ:
	hU = m.G1
	if hU != 0 {
		goto c0
	}
	if bZ&-3 != 0 {
		goto c1
	}
	dI = 0
c2:
	dJ = dI
c3:
	dK = dJ
c4:
	hV = m.G1
	if hV == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	h5 = m.G1
	if h5 == 1 {
		i = e
		j = c
		k = g
		l = r
		n = aq
		o = 4
		goto a
	}
	av = dO
	goto aW
cM:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 20
	hv = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(ar)))
	hx = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Y = hw
	a4 = hA
	dB = hx
	dC = hy
	dD = hz
	goto cN
J:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = dN
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(au))) = Y
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = dM
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 20
	dO = 0
	goto I
cO:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	bV = hH
	goto cP
cQ:
	hJ = m.G0
	P = hJ - 32
	m.G0 = P
	dE = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = dE
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 303130
	as = P
	a5 = dE
	a6 = P + 8
	goto cR
cS:
	m.StepsLeft = b - 1
	hL = Fn10884(m, a5, Y, 140, a6)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		dL = a5
		dM = a6
		dN = 0
		goto J
	}
	at = hL
	goto cT
cU:
	bW = a6
	goto cV
cW:
	if bW != 0 {
		a8 = at
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if bX == 0 {
		a8 = bX
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if hP&15 != 1 {
		a8 = a7
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if hQ != 3714 {
		a8 = a7
		goto j
	}
	if Y == a4 {
		goto c6
	}
	dG = 0
c7:
	dK = dG
	goto c4
j:
	*(*int32)(unsafe.Add(a, uint32(as))) = a4
	dH = a8
	goto cX
c6:
	dG = 6
	goto c7
cY:
	bY = 1
	m.StepsLeft = b - 1
	hS = Fn10885(m, Y, 140, bY, as)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == bY {
		dL = dH
		dM = bW
		dN = bY
		goto J
	}
	bZ = hS
	goto cZ
c0:
	dJ = bZ
	goto c3
c1:
	dI = 6
	goto c2
c5:
	m.G0 = as + 32
	dO = dK
	goto I
aX:
	if av != 0 {
		a9 = av
		ba = aq
		goto o
	}
	h = g
	C = av
	x = aq
	goto d
aZ:
	nd = *(*float64)(unsafe.Add(a, uint32(b0+12)))
	b2 = base.F64_ne(nd, float64(0))
	if b2 != 0 {
		h = g
		C = b2
		x = b1
		goto d
	}
	dP = b2
	goto a0
a1:
	h9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dQ = h9
	goto a2
a3:
	bb = C
	goto a4
a5:
	if bb != 0 {
		aa = bb
		goto e
	}
	dR = c & 3
	if dR != 0 {
		aa = dR
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	ic = base.B2i32(dS&31 != 14)
	if dS&31 != 14 {
		aa = ic
		goto e
	}
	if h == 10 {
		goto c8
	}
	id = base.B2i32(h == 0)
	if h == 0 {
		b3 = id
		goto K
	}
	dT = h & 3
	if dT != 0 {
		b3 = dT
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	dV = base.B2i32(dU&31 == 4)
	if dU&31 == 4 {
		aa = dV
		goto e
	}
	b3 = dV
K:
	b4 = b3
	goto a6
c8:
	w = c
	goto b
a7:
	b5 = 0
	ig = m.G1
	if ig == 2 {
		goto c9
	}
	v = h
	dX = b5
da:
	in = m.G1
	if in == 2 {
		goto db
	}
	dY = b5
dc:
	iu = m.G1
	if iu == 0 {
		goto dd
	}
	bc = dX
	d0 = b5
de:
	iz = m.G1
	if iz == 0 {
		goto df
	}
	b7 = bc
dg:
	iC = m.G1
	d2 = 0
	if base.B2i32(iC == d2)|base.B2i32(dY == d2) != 0 {
		goto dh
	}
	d4 = v
di:
	iF = m.G1
	if iF != 0 {
		goto dj
	}
	d5 = base.B2i32(d4 != 0)
dk:
	b8 = d5
L:
	iG = m.G1
	if iG == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iQ = m.G1
	if iQ == 1 {
		i = e
		j = c
		k = h
		l = b4
		n = x
		o = 5
		goto a
	}
	bd = aw
	goto a8
c9:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 8
	ik = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(dW)))
	im = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	v = il
	dX = im
	goto da
dm:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = v
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = b7
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 8
	aw = 0
	goto g
db:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dY = it
	goto dc
dd:
	if v&1 == 0 {
		goto dn
	}
do:
	aw = base.B2i32(v == 1)
	goto g
r:
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bc = iy & 32
	d0 = dZ
	goto de
dp:
	iw = *(*int32)(unsafe.Add(a, uint32(v)))
	switch iw&31 - 4 {
	case 0:
		goto dq
	default:
		goto r
	case 11:
		goto dr
	}
dn:
	dZ = v & 2
	if v == 0 {
		goto r
	}
	if dZ != 0 {
		goto r
	}
	iv = *(*int32)(unsafe.Add(a, uint32(v)))
	if iv&31 != 10 {
		goto dp
	}
	goto do
dr:
	ix = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = base.B2i32(ix == 1)
	goto g
dq:
	ne = *(*float64)(unsafe.Add(a, uint32(v+12)))
	aw = base.F64_eq(ne, float64(0))
	goto g
df:
	if bc != 0 {
		b6 = bc
		goto M
	}
	Z = 0
	if base.B2i32(d0 == Z) == base.B2i32(v == Z) {
		b8 = Z
		goto L
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	if d1 == iA {
		b6 = Z
		goto M
	}
	iB = *(*int32)(unsafe.Add(a, _consts[51]))
	if iB == d1 {
		b8 = Z
		goto L
	}
	b6 = Z
M:
	b7 = b6
	goto dg
dh:
	d3 = 1
	m.StepsLeft = b - 1
	iD = Fn10883(m, v, d3)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == d3 {
		goto dm
	}
	d4 = iD
	goto di
dj:
	d5 = b7
	goto dk
dl:
	aw = b8
	goto g
a9:
	iS = base.B2i32(bd == 0)
	if bd == 0 {
		aa = iS
		goto e
	}
	w = c
	goto b
ba:
	iU = *(*int32)(unsafe.Add(a, _consts[49]))
	be = iU
	goto bb
bc:
	m.StepsLeft = b - 1
	iW = Fn7645(m, c, be)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		i = e
		j = c
		k = h
		l = be
		n = x
		o = 6
		goto a
	}
	D = iW
	goto bd
be:
	s = x
	goto bf
bg:
	if s != 0 {
		p = h
		cq = D
		goto bG
	}
	bf = base.B2i32(D == 0)
	goto bh
bi:
	if bf != 0 {
		ad = bf
		goto f
	}
	d7 = c & 1
	if d7 != 0 {
		ad = d7
		goto f
	}
	b9 = base.B2i32(c == 0)
	goto bj
bk:
	if b9 != 0 {
		goto N
	}
	if c&2 != 0 {
		goto N
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = i2&31 - 4
	switch ca {
	case 0, 6, 11:
		ad = ca
		goto f
	default:
	case 10:
		cb = ca
		goto bp
	}
N:
	i3 = *(*int32)(unsafe.Add(a, _consts[53]))
	bg = i3
	goto bl
bm:
	d8 = 0
	m.StepsLeft = b - 1
	i5 = Fn10885(m, c, bg, d8, d8)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		i = e
		j = c
		k = bg
		l = D
		n = s
		o = 7
		goto a
	}
	bh = i5
	goto bn
bo:
	if bh != 0 {
		ad = bh
		goto f
	}
	w = c
	goto b
bq:
	cc = 0
	i9 = m.G1
	if i9 == 2 {
		goto ds
	}
	cd = c
	ea = cc
dt:
	jg = m.G1
	if jg == 2 {
		goto du
	}
	eb = cc
dv:
	jn = m.G1
	if jn == 0 {
		goto dw
	}
	ab = cd
	bi = ea
	ed = cc
dx:
	jr = m.G1
	if jr == 0 {
		goto dy
	}
	cf = bi
dz:
	ju = m.G1
	ef = 0
	if base.B2i32(ju == ef)|base.B2i32(eb == ef) != 0 {
		goto dA
	}
	eh = ab
dB:
	jx = m.G1
	if jx != 0 {
		goto dC
	}
	ei = base.B2i32(eh != 0)
dD:
	cg = ei
O:
	jy = m.G1
	if jy == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jI = m.G1
	if jI == 1 {
		i = e
		j = c
		k = cb
		l = D
		n = s
		o = 8
		goto a
	}
	bj = ax
	goto br
ds:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 8
	jd = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(d9)))
	jf = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	cd = je
	ea = jf
	goto dt
dF:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = 0
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ab
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cf
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 8
	ax = 0
	goto h
du:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	eb = jm
	goto dv
dw:
	I = *(*int32)(unsafe.Add(a, uint32(cd+16)))
	if I&1 != 0 {
		goto P
	}
	ec = I & 2
	if I == 0 {
		goto Q
	}
	if ec != 0 {
		goto Q
	}
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	switch jo&31 - 4 {
	case 0:
		goto dG
	default:
	case 6:
		goto P
	case 11:
		goto dH
	}
Q:
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	ab = I
	bi = jq & 32
	ed = ec
	goto dx
dH:
	jp = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ax = base.B2i32(jp == 1)
	goto h
dG:
	nf = *(*float64)(unsafe.Add(a, uint32(I+12)))
	ax = base.F64_eq(nf, float64(0))
	goto h
P:
	ax = base.B2i32(I == 1)
	goto h
dy:
	if bi != 0 {
		ce = bi
		goto R
	}
	ac = 0
	if base.B2i32(ed == ac) == base.B2i32(ab == ac) {
		cg = ac
		goto O
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	js = *(*int32)(unsafe.Add(a, _consts[0]))
	if ee == js {
		ce = ac
		goto R
	}
	jt = *(*int32)(unsafe.Add(a, _consts[51]))
	if jt == ee {
		cg = ac
		goto O
	}
	ce = ac
R:
	cf = ce
	goto dz
dA:
	eg = 1
	m.StepsLeft = b - 1
	jv = Fn10883(m, ab, eg)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == eg {
		goto dF
	}
	eh = jv
	goto dB
dC:
	ei = cf
	goto dD
dE:
	ax = cg
	goto h
bs:
	if bj != 0 {
		ad = bj
		goto f
	}
	w = c
	goto b
bt:
	jL = *(*int32)(unsafe.Add(a, _consts[49]))
	bk = jL
	goto bu
bv:
	m.StepsLeft = b - 1
	jN = Fn7645(m, c, bk)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		i = e
		j = c
		k = bk
		l = D
		n = s
		o = 9
		goto a
	}
	Q = jN
	goto bw
bx:
	ek = jP
	goto by
bA:
	el = jQ
	goto bB
bC:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 10) != 0 {
		goto dI
	}
	bl = D
dJ:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(d == 11) != 0 {
		goto dK
	}
dL:
	kx = m.G1
	if kx == 0 {
		w = bl
		goto b
	}
	co = bl
	goto bD
dI:
	m.StepsLeft = b - 1
	jS = Fn5299(m, 2152, c, 0)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		i = e
		j = c
		k = Q
		l = D
		n = s
		o = 10
		goto a
	}
	bl = jS
	goto dJ
dK:
	em = 2
	ch = 0
	jV = m.G1
	if jV == em {
		goto dM
	}
	R = em
	en = ch
	eo = ch
dN:
	j3 = m.G1
	if j3 == 2 {
		goto dO
	}
	cj = ch
dP:
	ka = m.G1
	if ka == 0 {
		goto dQ
	}
	ck = en
	bm = eo
dR:
	kc = m.G1
	if kc == 0 {
		goto dS
	}
	bn = ck
dT:
	ke = m.G1
	eq = 0
	if base.B2i32(ke == eq)|base.B2i32(cj == eq) != 0 {
		goto dU
	}
	cl = bn
dV:
	kh = m.G1
	if kh == 0 {
		goto dW
	}
	bo = R
dX:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(cj == 1) != 0 {
		goto dY
	}
dZ:
	kl = m.G1
	if kl == 0 {
		goto d0
	}
	cm = bo
S:
	km = m.G1
	if km == 0 {
		goto d1
	}
T:
	kw = m.G1
	if kw == 1 {
		i = e
		j = c
		k = Q
		l = bl
		n = s
		o = 11
		goto a
	}
	goto dL
dM:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 12
	jZ = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	j1 = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	R = j0
	en = j2
	eo = j1
	goto dN
U:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = ev
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = et
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = bm
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 12
	goto T
dO:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cj = j9
	goto dP
dQ:
	kb = m.G0
	ep = kb - 16
	m.G0 = ep
	ck = base.B2i32(R == 2)
	bm = ep
	goto dR
dS:
	if ck != 0 {
		cm = R
		goto S
	}
	kd = *(*int32)(unsafe.Add(a, _consts[54]))
	bn = kd
	goto dT
dU:
	m.StepsLeft = b - 1
	kf = Fn7645(m, R, bn)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		et = R
		eu = bn
		ev = 0
		goto U
	}
	cl = kf
	goto dV
dW:
	if cl != 0 {
		cm = R
		goto S
	}
	ki = *(*int32)(unsafe.Add(a, _consts[20]))
	bo = ki
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn5083(m, bo, 25377771, 0)
	a = m.M
	b = m.StepsLeft
	er = 1
	kk = m.G1
	if kk == er {
		et = bo
		eu = cl
		ev = er
		goto U
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	m.StepsLeft = b - 1
	es = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(es+76))) = cm
	m.G0 = bm + 16
	goto T
bE:
	m.StepsLeft = b - 1
	kz = Fn7667(m, c, 14, 25171269, 25298928)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		i = e
		j = c
		k = Q
		l = co
		n = s
		o = 12
		goto a
	}
	cp = kz
	goto bF
bH:
	bp = cq
	goto bI
bJ:
	if bp != 0 {
		S = e
		bC = bp
		goto p
	}
	kE = *(*int32)(unsafe.Add(a, _consts[49]))
	bq = kE
	goto bK
bL:
	m.StepsLeft = b - 1
	kG = Fn7645(m, p, bq)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		i = e
		j = c
		k = p
		l = bq
		n = s
		o = 13
		goto a
	}
	br = kG
	goto bM
bN:
	ew = base.B2i32(br == 0)
	if br == 0 {
		S = e
		bC = ew
		goto p
	}
	cr = ew
	goto bO
bP:
	cs = 0
	kK = m.G1
	if kK == 2 {
		goto d2
	}
	z = c
	ey = cs
d3:
	kR = m.G1
	if kR == 2 {
		goto d4
	}
	ct = cs
d5:
	kY = m.G1
	if kY == 0 {
		goto d6
	}
	cu = cs
	ae = ey
d7:
	kZ = m.G1
	if kZ == 0 {
		goto d8
	}
	eA = cu
d9:
	k0 = m.G1
	if k0 == 0 {
		goto ea
	}
eb:
	k3 = m.G1
	eB = 0
	if base.B2i32(k3 == eB)|base.B2i32(ct == eB) != 0 {
		goto ec
	}
	cv = z
ed:
	k6 = m.G1
	if k6 == 0 {
		goto ee
	}
	af = cv
s:
	k7 = m.G1
	if k7 == 0 {
		goto ef
	}
	bs = ae
eg:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(ct == 1) != 0 {
		goto eh
	}
	eE = af
ei:
	lc = m.G1
	if lc != 0 {
		goto ej
	}
	eF = base.B2i32(eE != 0)
ek:
	bt = eF
t:
	ld = m.G1
	if ld == 0 {
		goto el
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ln = m.G1
	if ln == 1 {
		i = e
		j = c
		k = p
		l = cr
		n = s
		o = 14
		goto a
	}
	cx = cw
	goto bQ
d2:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 8
	kO = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(ex)))
	kQ = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	z = kP
	ey = kQ
	goto d3
V:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = eI
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eG
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 8
	cw = 0
	goto u
d4:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	ct = kX
	goto d5
d6:
	ez = 1
	cu = z & ez
	ae = ez
	goto d7
d8:
	if cu != 0 {
		bt = ae
		goto t
	}
	eA = base.B2i32(z == 0)
	goto d9
ea:
	if eA != 0 {
		af = z
		goto s
	}
	if z&2 != 0 {
		af = z
		goto s
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if k1&31 == 10 {
		bt = ae
		goto t
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(z)))
	switch k2&31 - 4 {
	case 0, 11:
		bt = ae
		goto t
	default:
		af = z
		goto s
	case 10:
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	k4 = Fn4525(m, z)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		eG = z
		eH = ae
		eI = 0
		goto V
	}
	cv = k4
	goto ed
ee:
	cw = cv
	goto u
ef:
	k8 = *(*int32)(unsafe.Add(a, _consts[53]))
	bs = k8
	goto eg
eh:
	eC = 0
	m.StepsLeft = b - 1
	la = Fn10885(m, af, bs, eC, eC)
	a = m.M
	b = m.StepsLeft
	eD = 1
	lb = m.G1
	if lb == eD {
		eG = af
		eH = bs
		eI = eD
		goto V
	}
	eE = la
	goto ei
ej:
	eF = bs
	goto ek
el:
	cw = bt
	goto u
bR:
	ay = cx
	goto bS
bT:
	eK = lo
	goto bU
bV:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 15) != 0 {
		goto em
	}
	bw = ay
en:
	l9 = m.G1
	if bw != 0 {
		goto eo
	}
	eY = 1
ep:
	if eY == 0 {
		S = e
		bC = bw
		goto p
	}
	az = bw
	goto bW
em:
	cy = 0
	lr = m.G1
	if lr == 2 {
		goto eq
	}
	A = p
	eM = cy
er:
	ly = m.G1
	if ly == 2 {
		goto es
	}
	cz = cy
et:
	lF = m.G1
	if lF == 0 {
		goto eu
	}
	cA = cy
	ag = eM
ev:
	lG = m.G1
	if lG == 0 {
		goto ew
	}
	eO = cA
ex:
	lH = m.G1
	if lH == 0 {
		goto ey
	}
ez:
	lK = m.G1
	eP = 0
	if base.B2i32(lK == eP)|base.B2i32(cz == eP) != 0 {
		goto eA
	}
	cB = A
eB:
	lN = m.G1
	if lN == 0 {
		goto eC
	}
	ah = cB
v:
	lO = m.G1
	if lO == 0 {
		goto eD
	}
	bu = ag
eE:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(cz == 1) != 0 {
		goto eF
	}
	eS = ah
eG:
	lT = m.G1
	if lT != 0 {
		goto eH
	}
	eT = base.B2i32(eS != 0)
eI:
	bv = eT
w:
	lU = m.G1
	if lU == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l8 = m.G1
	if l8 == 1 {
		i = e
		j = c
		k = p
		l = ay
		n = s
		o = 15
		goto a
	}
	bw = cC
	goto en
eq:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 8
	lv = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(eL)))
	lx = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	A = lw
	eM = lx
	goto er
W:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = eW
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l4 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eU
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = eV
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 8
	cC = 0
	goto x
es:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	cz = lE
	goto et
eu:
	eN = 1
	cA = A & eN
	ag = eN
	goto ev
ew:
	if cA != 0 {
		bv = ag
		goto w
	}
	eO = base.B2i32(A == 0)
	goto ex
ey:
	if eO != 0 {
		ah = A
		goto v
	}
	if A&2 != 0 {
		ah = A
		goto v
	}
	lI = *(*int32)(unsafe.Add(a, uint32(A)))
	if lI&31 == 10 {
		bv = ag
		goto w
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(A)))
	switch lJ&31 - 4 {
	case 0, 11:
		bv = ag
		goto w
	default:
		ah = A
		goto v
	case 10:
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	lL = Fn4525(m, A)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		eU = A
		eV = ag
		eW = 0
		goto W
	}
	cB = lL
	goto eB
eC:
	cC = cB
	goto x
eD:
	lP = *(*int32)(unsafe.Add(a, _consts[53]))
	bu = lP
	goto eE
eF:
	eQ = 0
	m.StepsLeft = b - 1
	lR = Fn10885(m, ah, bu, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	eR = 1
	lS = m.G1
	if lS == eR {
		eU = ah
		eV = bu
		eW = eR
		goto W
	}
	eS = lR
	goto eG
eH:
	eT = bu
	goto eI
eJ:
	cC = bv
	goto x
eo:
	eY = l9
	goto ep
bX:
	mb = *(*int32)(unsafe.Add(a, _consts[55]))
	bx = mb
	goto bY
bZ:
	cD = 0
	md = m.G1
	if md == 2 {
		goto eK
	}
	by = bx
	eZ = cD
	e0 = cD
eL:
	ml = m.G1
	if ml == 2 {
		goto eM
	}
	cF = cD
eN:
	ms = m.G1
	if ms == 0 {
		goto eO
	}
	bz = eZ
	cH = e0
eP:
	mu = m.G1
	e2 = 0
	if base.B2i32(mu == e2)|base.B2i32(cF == e2) != 0 {
		goto eQ
	}
	J = by
eR:
	mx = m.G1
	if mx == 0 {
		goto eS
	}
	cI = bz
eT:
	my = m.G1
	if my == 0 {
		goto eU
	}
eV:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(cF == 1) != 0 {
		goto eW
	}
k:
	mC = m.G1
	if mC == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	mM = m.G1
	if mM == 1 {
		i = bx
		j = c
		k = p
		l = az
		n = s
		o = 16
		goto a
	}
	bA = e7
	goto b0
eK:
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg - 12
	mh = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(mh)))
	mi = *(*int32)(unsafe.Add(a, uint32(cE)))
	mj = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	mk = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	by = mi
	eZ = mj
	e0 = mk
	goto eL
Y:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = e6
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = e4
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = cH
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 12
	e7 = 0
	goto X
eM:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	cF = mr
	goto eN
eO:
	mt = m.G0
	cG = mt - 16
	m.G0 = cG
	m.StepsLeft = b - 1
	e1 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = e1
	bz = e1
	cH = cG
	goto eP
eQ:
	m.StepsLeft = b - 1
	mv = Fn5648(m, bz, by, 14, 20)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		e4 = by
		e5 = bz
		e6 = 0
		goto Y
	}
	J = mv
	goto eR
eS:
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 12884901889
	cI = base.B2i32(J == 0)
	goto eT
eU:
	if cI != 0 {
		goto k
	}
	if J&3 != 0 {
		goto k
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if mz&8 != 0 {
		goto k
	}
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn10611(m, J)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	mB = m.G1
	if mB == e3 {
		e4 = J
		e5 = cI
		e6 = e3
		goto Y
	}
	goto k
eX:
	m.G0 = cH + 16
	e7 = J
	goto X
b1:
	m.StepsLeft = b - 1
	mO = Fn4530(m, p, bA)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		i = bA
		j = c
		k = p
		l = az
		n = s
		o = 17
		goto a
	}
	bB = mO
	goto b2
b3:
	m.StepsLeft = b - 1
	mR = Fn4522(m, c, bB)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		i = bB
		j = c
		k = p
		l = az
		n = s
		o = 18
		goto a
	}
	cK = mR
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	ai = 2
	e8 = E | p&1
	if e8 != 0 {
		aA = S
		bD = e8
		aB = p
		aj = ai
		goto q
	}
	if p == 0 {
		w = ai
		goto b
	}
	if p&2 != 0 {
		w = ai
		goto b
	}
	mV = *(*int32)(unsafe.Add(a, uint32(p)))
	e9 = base.B2i32(mV&31 != 10)
	if e9 == 0 {
		goto eY
	}
	mW = *(*int32)(unsafe.Add(a, uint32(p)))
	fa = mW&31 - 4
	switch fa {
	case 0, 11:
		aA = S
		bD = fa
		aB = p
		aj = ai
		goto q
	default:
		w = ai
		goto b
	}
eY:
	aA = S
	bD = e9
	aB = p
	aj = ai
	goto q
b6:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	fe = 2
	ff = 1
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aB
	cL = L + 8
	goto b9
ca:
	m.StepsLeft = b - 1
	m0 = Fn4556(m, aj, cL, aA)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		i = aA
		j = cL
		k = aB
		l = aj
		n = s
		o = 19
		goto a
	}
	fg = m0
	goto cb
cc:
	m.G0 = L + 16
	m.StepsLeft = b
	return w
}
func Fn5270(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, fj, fk, fl, fm, fn, y, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, d, ci, cj, ck, cl, cm, cn, z, u, v, fy, fz, fA, fB, fC int32
	var fD, fE, e, fF, fG, D, bd, co, cp, cq, be, cr, fH, cs, fI, bf int32
	var bg, c, at, G, H, I, fJ, ct, fK, fL, J, fM, fN, cu, fO, fP int32
	var fQ, fR, fS, cv, fT, fU, au, cw, fV, fW, bh, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, cx, f5, f6, cy, f7, f8, f9, ga, gb, gc, gd, cz, ge int32
	var gf, gg, cA, cB, gh, av, gi, cC, cD, cE, bi, bj, gj, cF, gk, gl int32
	var cG, gm, gn, gp, aw, cH, gq, gr, Y, gs, Z, gt, gu, gv, gw, gx int32
	var ax, gy, gz, gA, gB, aa, cI, cJ, cK, gC, gD, gE, gF, gG, gH, gI int32
	var cL, gJ, gK, cM, cN, cO, cP, gL, cQ, cR, cS, gM, gN, gO, bk, cT int32
	var bl, bm, bn, cU, cV, bo, gP, cW, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var ay, gY, gZ, g0, cX, g1, az, g2, g3, aA, g4, g5, g6, cY, Q, bp int32
	var K, cZ, bq, g7, g8, br, g9, c0, bs, bt, c1, ha, ab, hb, hc, aB int32
	var hd, bu, c2, he, c3, bv, c4, hf, c5, hg, bw, bx, ac, L, ad, hh int32
	var hi, hj, R, hk, hl, c6, hm, hn, ho, hp, hq, c7, hr, hs, aC, c8 int32
	var ht, hu, by, hv, hw, hx, hy, hz, hA, hB, hC, c9, hD, hE, da, hF int32
	var hG, hH, hI, hJ, hK, hL, db, hM, hN, hO, dc, hP, aD, hQ, dd, aE int32
	var aF, hR, hS, de, aG, aH, aI, aJ, hT, df, hU, hV, hW, hX, hY, hZ int32
	var h0, dg, h1, h2, h3, h4, h5, h6, h7, dh, h8, di, dj, bz, h9, dk int32
	var dl, ia, ib, ic, id, ie, ig, ih, dm, ii, ij, ik, il, im, in, io int32
	var dn, bA, bB, bC, ip, iq, aK, ir, ae, is, it, iu, iv, iw, aL, ix int32
	var iy, iz, iA, af, do, dp, dq, iB, iC, iD, iE, iF, iG, iH, dr, iI int32
	var iJ, ds, dt, du, dv, iK, dw, dx, dy, iL, iM, iN, bD, dz, bE, bF int32
	var bG, dA, dB, bH, iO, dC, iP, iQ, iR, iS, iT, iU, iV, iW, aM, iX int32
	var iY, iZ, dD, i0, dE, i1, dF, dG, i2, dH, dI, dJ, dK, r, bI, i3 int32
	var dL, aN, i4, bJ, i5, dM, bK, bL, dN, i6, ag, i7, i8, aO, i9, dO int32
	var ja, dP, jb, aP, bM, p, jc, s, dQ, dR, dS, dT, w, jd, bN, dU int32
	var je, dV, bO, dW, jf, dX, jg, bP, bQ, S, T, U, jh, ji, jj, V int32
	var jk, jl, dY, jm, jn, jo, jp, jq, dZ, jr, js, aQ, d0, jt, ju, bR int32
	var jv, jw, jx, jy, jz, jA, jB, jC, d1, jD, jE, d2, jF, jG, jH, jI int32
	var jJ, jK, jL, d3, jM, jN, jO, d4, jP, bS, jQ, aR, jR, jS, aS, jT int32
	var ah, jU, jV, jW, jX, jY, aT, jZ, j0, j1, j2, ai, d5, d6, d7, j3 int32
	var j4, j5, j6, j7, j8, j9, d8, ka, kb, d9, ea, eb, ec, kc, ed, ee int32
	var ef, kd, ke, kf, bT, eg, bU, bV, bW, eh, ei, bX, kg, ej, kh, ki int32
	var kj, kk, kl, km, kn, ko, aU, kp, kq, kr, ek, ks, A, kt, ku, kv int32
	var aV, kw, bY, kx, el, bZ, b0, em, ky, aj, kz, kA, aW, kB, en, kC int32
	var q, t, aX, kD, eo, kE, kF, aY, kG, kH, kI, aZ, kJ, kK, kL, ak int32
	var kM, ep, kN, b1, kO, kP, kQ, kR, kS, eq, kT, kU, er, b2, kV, kW int32
	var kX, kY, kZ, k0, k1, b3, k2, k3, a0, k4, es, k5, k6, B, k7, k8 int32
	var b4, k9, la, et, lb, lc, ld, eu, ev, ew, le, lf, lg, lh, li, lj int32
	var ex, lk, ll, lm, ey, ln, W, lo, N, lp, lq, lr, ls, lt, lu, ez int32
	var lv, lw, a1, b5, lx, ly, lz, lA, lB, lC, lD, lE, eA, eB, lF, lG int32
	var eC, lH, eD, lI, lJ, lK, lL, lM, lN, eE, lO, lP, lQ, eF, lR, al int32
	var lS, eG, lT, lU, lV, eH, am, E, F, lW, a2, lX, lY, lZ, eI, l1 int32
	var eJ, eK, eL, eM, eN, a3, l2, l3, eO, eP, l4, eQ, X, eR, b6, eS int32
	var l5, O, l6, eT, l7, l8, eU, l9, ma, mb, an, a4, ao, mc, md, me int32
	var eV, eW, eX, eY, b7, eZ, mf, P, mg, e0, mh, mi, e1, mj, mk, ml int32
	var ap, a5, aq, mm, mn, mo, e2, e3, e4, mp, mq, e5, mr, ar, ms, b8 int32
	var mt, e6, b9, ca, e7, mu, as, mv, mw, a6, mx, e8, e9, cb, a7, a8 int32
	var a9, ba, my, fa, fb, fc, fd, cc, cd, ce, cf, cg, mz, mA, mB, bb int32
	var mC, mD, bc, mE, mF, mG, mH, mI, fe, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, ch, mR, mS, mT, mU, mV, mW, mX, mY, ff, fg, fh, mZ, m0, m1 int32
	var m2, m3, m4, m5, fi, m6, m7, m8, m9, na, nb, nc, f, g, h, i int32
	var j, k, l, n, o, nd, ne, nf, ng, nh, ni, C, nj, nk, nl int32
	_, _, _, _ = ia, la, mF, mZ
	x = 0
	fj = m.G1
	if fj == 2 {
		goto y
	}
	d = l0
	ci = x
	cj = x
	ck = x
	cl = x
	cm = x
	cn = x
	z = x
	u = x
	v = x
z:
	fy = m.G1
	if fy == 2 {
		goto A
	}
	e = x
B:
	fF = m.G1
	if fF == 0 {
		goto C
	}
	bg = ci
	c = cj
	at = ck
	G = cl
	H = cm
	I = cn
D:
	fJ = m.G1
	ct = 0
	if base.B2i32(fJ == ct)|base.B2i32(e == ct) != 0 {
		goto E
	}
	J = bg
F:
	fM = m.G1
	if fM == 0 {
		goto G
	}
H:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	av = at
J:
	gi = m.G1
	if gi == 0 {
		goto K
	}
	bi = J
	bj = av
L:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	cG = bi
N:
	gm = m.G1
	if gm == 0 {
		goto O
	}
	aw = cG
	cH = bj
P:
	gq = m.G1
	if gq == 0 {
		goto Q
	}
	Y = cH
R:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	az = H
T:
	g2 = m.G1
	if g2 == 0 {
		goto U
	}
	aA = G
V:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	cY = az
X:
	Q = aw
	bp = Y
	K = aA
	cZ = cY
	bq = I
Y:
	g7 = m.G1
	if g7 == 0 {
		goto Z
	}
	bx = Q
	ac = bp
	L = cZ
	ad = bq
aa:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	R = bx
ac:
	hk = m.G1
	if hk == 0 {
		goto ad
	}
ae:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	aD = R
ag:
	hQ = m.G1
	if hQ == 0 {
		goto ah
	}
	aG = aD
	aH = ac
	aI = ad
	aJ = z
ai:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	io = m.G1
	if io == 0 {
		dJ = aH
		dK = aI
		r = aJ
		bI = d
		goto al
	}
	dn = aG
	bA = aH
	bB = aI
	bC = aJ
am:
	ip = m.G1
	if ip == 0 {
		goto an
	}
	aK = dn
ao:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	dE = bC
aq:
	i1 = m.G1
	if i1 != 0 {
		goto ar
	}
	dF = d + 76
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dG
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dH = dG
	dI = i2
as:
	dJ = bA
	dK = dH
	r = dE
	bI = dI
al:
	i3 = m.G1
	if i3 == 0 {
		goto at
	}
	aP = bI
	bM = dJ
	p = dK
au:
	jc = m.G1
	if jc == 0 {
		goto av
	}
	s = u
aw:
	dQ = aP
	dR = bM
	dS = K
	dT = L
	w = v
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = m.G1
	if jd == 0 {
		goto ay
	}
	bQ = dQ
	S = dR
	T = dS
	U = dT
az:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	V = bQ
aB:
	jk = m.G1
	if jk == 0 {
		goto aC
	}
aD:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 10) != 0 {
		goto aE
	}
	bS = V
aF:
	jQ = m.G1
	if jQ != 0 {
		goto aG
	}
	aR = base.B2i32(bS == 0)
aH:
	jR = m.G1
	if jR == 0 {
		goto aI
	}
	aS = aR
aJ:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
	A = U
aL:
	kt = m.G1
	if kt == 0 {
		goto aM
	}
	q = aS
	t = S
	aX = T
aN:
	kD = m.G1
	if kD == 0 {
		goto aO
	}
	aY = aX
aP:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
	aZ = aY
aR:
	kJ = m.G1
	if kJ == 0 {
		goto aS
	}
	ak = aZ
aT:
	kM = m.G1
	if ak != 0 {
		goto aU
	}
	ep = 1
aV:
	if ep != 0 {
		goto aW
	}
	N = ak
aX:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	al = w
aZ:
	lS = m.G1
	if al != 0 {
		goto a0
	}
	eG = 1
a1:
	if eG == 0 {
		am = q
		E = N
		F = al
		goto b
	}
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
	eH = q
a3:
	am = eH
	E = N
	F = al
b:
	lW = m.G1
	if lW != 0 {
		goto a4
	}
	a2 = c + 44
a5:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
	eI = a2
a7:
	l1 = m.G1
	if l1 == 0 {
		goto a8
	}
	eK = eI
	eL = t
	eM = E
	eN = A
	a3 = F
a9:
	l2 = m.G1
	if l2 == 0 {
		goto ba
	}
	eQ = eK
	X = eL
bb:
	eR = eQ
	b6 = eM
	eS = eN
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = m.G1
	if l5 == 0 {
		goto bd
	}
	an = eR
	a4 = b6
	ao = eS
be:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(e == 17) != 0 {
		goto bf
	}
bg:
	me = m.G1
	if me == 0 {
		goto bh
	}
	eV = an
	eW = a4
	eX = ao
bi:
	eY = eV
	b7 = eW
	eZ = eX
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mf = m.G1
	if mf == 0 {
		goto bk
	}
	ap = eY
	a5 = b7
	aq = eZ
bl:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(e == 18) != 0 {
		goto bm
	}
bn:
	mo = m.G1
	if mo == 0 {
		goto bo
	}
	e2 = ap
	e3 = a5
	e4 = aq
bp:
	mp = m.G1
	if mp == 0 {
		goto bq
	}
	e8 = e2
	e9 = X
br:
	cb = e8
	a7 = e9
	a8 = e3
	a9 = e4
	ba = a3
l:
	my = m.G1
	if my == 0 {
		goto bs
	}
	fc = cb
bt:
	fd = fc
	cc = a7
	cd = a8
	ce = a9
	cf = s
	cg = ba
bu:
	mz = m.G1
	if mz == 0 {
		goto bv
	}
	bb = fd
bw:
	mC = m.G1
	if mC == 0 {
		goto bx
	}
	bc = bb
by:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
bA:
	mH = m.G1
	if mH == 0 {
		goto bB
	}
bC:
	fe = bc
bD:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(e == 20) != 0 {
		goto bE
	}
bF:
	nc = m.G1
	if nc == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b
	return
y:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 40
	fn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	fp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = fo
	ci = fx
	cj = fp
	ck = fq
	cl = fr
	cm = fs
	cn = ft
	z = fu
	u = fv
	v = fw
	goto z
a:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = o
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = n
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 40
	m.StepsLeft = b
	return
A:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	e = fE
	goto B
C:
	fG = m.G0
	D = fG + -64
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 10
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bd
	co = 12
	cp = *(*int32)(unsafe.Add(a, uint32(d+co)))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d+28)))
	be = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(be+44)))
	fH = *(*int32)(unsafe.Add(a, uint32(cq+co)))
	cs = base.B2i32(cr != fH)
	if cs == bd {
		goto bI
	}
	bf = bd
bJ:
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = bf
	bg = bf
	c = D
	at = cs
	G = cr
	H = be
	I = cp
	goto D
bI:
	fI = *(*int32)(unsafe.Add(a, uint32(be+48)))
	bf = fI
	goto bJ
E:
	m.StepsLeft = b - 1
	fK = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = bg
		g = at
		h = G
		i = H
		j = I
		k = z
		l = u
		n = v
		o = 0
		goto a
	}
	J = fK
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	goto H
I:
	cu = 0
	fO = m.G1
	if fO == 2 {
		goto bK
	}
	au = J
	cw = cu
bL:
	fV = m.G0
	fW = m.G1
	if fW != 0 {
		goto bM
	}
	bh = fV
bN:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bO
	}
	cx = cu
bP:
	if base.B2i32(fX == 0)|base.B2i32(cx == 0) != 0 {
		goto bQ
	}
	cy = au
bR:
	f7 = m.G1
	if f7 == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cB = 1
	gh = m.G1
	if gh == cB {
		f = J
		g = at
		h = G
		i = H
		j = I
		k = z
		l = u
		n = v
		o = cB
		goto a
	}
	av = cA
	goto J
bT:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = au
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bh
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	cA = 0
	goto m
bK:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cv)))
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	au = fT
	cw = fU
	goto bL
bM:
	bh = cw
	goto bN
bO:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cx = f4
	goto bP
bQ:
	m.StepsLeft = b - 1
	f5 = Fn12409(m, au)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bT
	}
	cy = f5
	goto bR
bS:
	m.G0 = bh
	cA = cy
	goto m
K:
	if av != 0 {
		aw = J
		cH = av
		goto P
	}
	cC = 12
	cD = d + cC
	cE = c + cC
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	bi = cD
	bj = cE
	goto L
M:
	cF = 2
	m.StepsLeft = b - 1
	gk = Fn9194(m, cF)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = bi
		g = bj
		h = G
		i = H
		j = I
		k = z
		l = u
		n = v
		o = cF
		goto a
	}
	cG = gk
	goto N
O:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = gn
	bp = d
	K = G
	cZ = H
	bq = gp
	goto Y
Q:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Y = gr
	goto R
S:
	Z = 0
	gt = m.G1
	if gt == 2 {
		goto bU
	}
	aa = Y
	cI = Z
	cJ = Z
	cK = Z
bV:
	gC = m.G1
	if gC == 2 {
		goto bW
	}
	cL = Z
bX:
	gJ = m.G1
	gK = m.G1
	if gK != 0 {
		goto bY
	}
	cM = 12
	cN = *(*int32)(unsafe.Add(a, uint32(aa+cM)))
	cO = 16
	cP = cN + cO
	gL = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+cO)))
	gM = *(*int32)(unsafe.Add(a, uint32(cS+44)))
	gN = *(*int32)(unsafe.Add(a, uint32(cR+cM)))
	if gM == gN {
		goto bZ
	}
	bk = cQ
b0:
	cT = *(*int32)(unsafe.Add(a, uint32(cN+20)))
	bl = gL
	bm = cT
	bn = bk
	cU = base.B2i32(bk == cT)
b1:
	if cU != 0 {
		goto b2
	}
	cV = 1
b3:
	bo = 0
	gP = m.G1
	if base.B2i32(gP == bo)|base.B2i32(cL == bo) != 0 {
		goto b4
	}
	cW = bo
b5:
	if cW != 0 {
		goto b6
	}
b7:
	gR = m.G1
	if gR == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g1 = m.G1
	if g1 == 1 {
		f = aw
		g = Y
		h = G
		i = H
		j = I
		k = z
		l = u
		n = v
		o = 3
		goto a
	}
	az = cX
	goto T
bU:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	gz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aa = gy
	cI = gB
	cJ = gz
	cK = gA
	goto bV
b9:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aa
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bl
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto n
bW:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	cL = gI
	goto bX
bY:
	bl = cI
	bm = cJ
	bn = cK
	cU = Z
	goto b1
bZ:
	gO = *(*int32)(unsafe.Add(a, uint32(cS+48)))
	bk = gO
	goto b0
b2:
	cV = gJ
	goto b3
b4:
	cW = cV
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn11495(m, aa, bm, bn)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto b9
	}
	goto b7
b8:
	cX = bl
	goto n
U:
	g3 = *(*int32)(unsafe.Add(a, uint32(d+76)))
	aA = g3
	goto V
W:
	m.StepsLeft = b - 1
	g5 = Fn5269(m, d, aA, az, 0)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = aw
		g = Y
		h = aA
		i = az
		j = I
		k = z
		l = u
		n = v
		o = 4
		goto a
	}
	cY = g5
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(bp+12))) = bq
	g8 = m.G0
	br = g8 - 16
	m.G0 = br
	if Q == 0 {
		goto g
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if g9 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	Fn12744(m, Q)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = br + 16
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	c2 = 12
	he = *(*int32)(unsafe.Add(a, uint32(d+c2)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = he
	c3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(c3+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	hf = *(*int32)(unsafe.Add(a, uint32(c3+c2)))
	c5 = base.B2i32(c4 != hf)
	if c5 == bu {
		goto cb
	}
	bw = bu
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	bx = bw
	ac = bv
	L = c4
	ad = c5
	goto aa
ca:
	c0 = *(*int32)(unsafe.Add(a, _consts[58]))
	if c0 == 0 {
		goto cd
	}
	ab = c0
ce:
	if ab == 0 {
		aB = ab
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, _consts[59]))
	if hb != 0 {
		aB = ab
		goto c
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	m.StepsLeft = b - 1
	Fn5747(m, hc, Q)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	hd = Fn5629(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, hd, Q)
	a = m.M
	b = m.StepsLeft
	goto g
cd:
	m.StepsLeft = b - 1
	bs = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = bs
	bt = 0
	if bs == bt {
		aB = bt
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	if c1 == 0 {
		aB = bt
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	ab = ha
	goto ce
cb:
	hg = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	bw = hg
	goto cc
ab:
	m.StepsLeft = b - 1
	hi = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		f = bx
		g = ac
		h = K
		i = L
		j = ad
		k = z
		l = u
		n = v
		o = 5
		goto a
	}
	R = hi
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	goto ae
af:
	c6 = 0
	hm = m.G1
	if hm == 2 {
		goto cf
	}
	aC = R
	c8 = c6
cg:
	ht = m.G0
	hu = m.G1
	if hu != 0 {
		goto ch
	}
	by = ht
ci:
	hv = m.G1
	hw = m.G1
	if hw == 2 {
		goto cj
	}
	c9 = c6
ck:
	if base.B2i32(hv == 0)|base.B2i32(c9 == 0) != 0 {
		goto cl
	}
	da = aC
cm:
	hF = m.G1
	if hF == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hP = m.G1
	if hP == 1 {
		f = R
		g = ac
		h = K
		i = L
		j = ad
		k = z
		l = u
		n = v
		o = 6
		goto a
	}
	aD = dc
	goto ag
co:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aC
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = by
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 8
	dc = 0
	goto o
cf:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(c7)))
	hs = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aC = hr
	c8 = hs
	goto cg
ch:
	by = c8
	goto ci
cj:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	c9 = hC
	goto ck
cl:
	m.StepsLeft = b - 1
	hD = Fn12409(m, aC)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto co
	}
	da = hD
	goto cm
cn:
	m.G0 = by
	dc = da
	goto o
ah:
	if aD != 0 {
		dn = aD
		bA = ac
		bB = ad
		bC = z
		goto am
	}
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(d+dd))) = c + dd
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(d+28)))
	hR = base.B2i32(aF == aE)
	if aF == aE {
		goto cp
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	de = hS
cq:
	aG = de
	aH = hR
	aI = aF
	aJ = aE
	goto ai
cp:
	de = aE
	goto cq
aj:
	df = 0
	hU = m.G1
	if hU == 2 {
		goto cr
	}
	dg = df
cs:
	h1 = m.G1
	if h1 == 2 {
		goto ct
	}
	dh = df
cu:
	h8 = m.G1
	if h8 == 0 {
		goto cv
	}
	bz = dg
cw:
	h9 = m.G1
	dk = 0
	if base.B2i32(h9 == dk)|base.B2i32(dh == dk) != 0 {
		goto cx
	}
h:
	in = m.G1
	if in == 1 {
		f = aG
		g = aH
		h = K
		i = L
		j = aI
		k = aJ
		l = u
		n = v
		o = 7
		goto a
	}
	goto ak
cr:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dg = h0
	goto cs
cy:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = dl
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + dm
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = bz
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + dm
	goto h
ct:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	dh = h7
	goto cu
cv:
	di = aG + 260
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	bz = dj
	goto cw
cx:
	dl = 0
	m.StepsLeft = b - 1
	ia = Fn9380(m, bz, dl)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto cy
	}
	goto h
an:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aK = iq
	goto ao
ap:
	ae = 0
	is = m.G1
	if is == 2 {
		goto cz
	}
	af = aK
	do = ae
	dp = ae
	dq = ae
cA:
	iB = m.G1
	if iB == 2 {
		goto cB
	}
	dr = ae
cC:
	iI = m.G1
	iJ = m.G1
	if iJ != 0 {
		goto cD
	}
	ds = 12
	dt = *(*int32)(unsafe.Add(a, uint32(af+ds)))
	du = 16
	dv = dt + du
	iK = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(af+28)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+du)))
	iL = *(*int32)(unsafe.Add(a, uint32(dy+44)))
	iM = *(*int32)(unsafe.Add(a, uint32(dx+ds)))
	if iL == iM {
		goto cE
	}
	bD = dw
cF:
	dz = *(*int32)(unsafe.Add(a, uint32(dt+20)))
	bE = iK
	bF = dz
	bG = bD
	dA = base.B2i32(bD == dz)
cG:
	if dA != 0 {
		goto cH
	}
	dB = 1
cI:
	bH = 0
	iO = m.G1
	if base.B2i32(iO == bH)|base.B2i32(dr == bH) != 0 {
		goto cJ
	}
	dC = bH
cK:
	if dC != 0 {
		goto cL
	}
cM:
	iQ = m.G1
	if iQ == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i0 = m.G1
	if i0 == 1 {
		f = aK
		g = bA
		h = K
		i = L
		j = bB
		k = bC
		l = u
		n = v
		o = 8
		goto a
	}
	dE = dD
	goto aq
cz:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 16
	iw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	iy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	af = ix
	do = iA
	dp = iy
	dq = iz
	goto cA
cO:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = af
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bE
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 16
	dD = 0
	goto p
cB:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dr = iH
	goto cC
cD:
	bE = do
	bF = dp
	bG = dq
	dA = ae
	goto cG
cE:
	iN = *(*int32)(unsafe.Add(a, uint32(dy+48)))
	bD = iN
	goto cF
cH:
	dB = iI
	goto cI
cJ:
	dC = dB
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn11495(m, af, bF, bG)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cO
	}
	goto cM
cN:
	dD = bE
	goto p
ar:
	dH = bB
	dI = aK
	goto as
at:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bI+12))) = dL
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i4 = m.G0
	bJ = i4 - 16
	m.G0 = bJ
	if aN == 0 {
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[57]))
	if i5 != 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	Fn12744(m, aN)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = bJ + 16
	dO = d + 76
	ja = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ja
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dP
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(dP)
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	aP = jb
	bM = dL
	p = dO
	goto au
cP:
	dM = *(*int32)(unsafe.Add(a, _consts[58]))
	if dM == 0 {
		goto cQ
	}
	ag = dM
cR:
	if ag == 0 {
		aO = ag
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, _consts[59]))
	if i7 != 0 {
		aO = ag
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	m.StepsLeft = b - 1
	Fn5747(m, i8, aN)
	a = m.M
	b = m.StepsLeft
	goto i
d:
	m.StepsLeft = b - 1
	i9 = Fn5629(m, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, i9, aN)
	a = m.M
	b = m.StepsLeft
	goto i
cQ:
	m.StepsLeft = b - 1
	bK = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = bK
	bL = 0
	if bK == bL {
		aO = bL
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	if dN == 0 {
		aO = bL
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	ag = i6
	goto cR
av:
	if aP != 0 {
		fd = aP
		cc = bM
		cd = K
		ce = L
		cf = u
		cg = v
		goto bu
	}
	s = d + 28
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	dU = 12
	je = *(*int32)(unsafe.Add(a, uint32(d+dU)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = je
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(dV+16)))
	dW = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	jf = *(*int32)(unsafe.Add(a, uint32(dV+dU)))
	dX = base.B2i32(dW != jf)
	if dX == bN {
		goto cS
	}
	bP = bN
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP
	bQ = bP
	S = dX
	T = dW
	U = bO
	goto az
cS:
	jg = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	bP = jg
	goto cT
aA:
	m.StepsLeft = b - 1
	ji = Fn5822(m, 98328)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = bQ
		g = S
		h = T
		i = U
		j = p
		k = r
		l = s
		n = w
		o = 9
		goto a
	}
	V = ji
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	goto aD
aE:
	dY = 0
	jm = m.G1
	if jm == 2 {
		goto cU
	}
	aQ = V
	d0 = dY
cV:
	jt = m.G0
	ju = m.G1
	if ju != 0 {
		goto cW
	}
	bR = jt
cX:
	jv = m.G1
	jw = m.G1
	if jw == 2 {
		goto cY
	}
	d1 = dY
cZ:
	if base.B2i32(jv == 0)|base.B2i32(d1 == 0) != 0 {
		goto c0
	}
	d2 = aQ
c1:
	jF = m.G1
	if jF == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jP = m.G1
	if jP == 1 {
		f = V
		g = S
		h = T
		i = U
		j = p
		k = r
		l = s
		n = w
		o = 10
		goto a
	}
	bS = d4
	goto aF
c3:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = 0
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = bR
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 8
	d4 = 0
	goto q
cU:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 8
	jq = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(dZ)))
	js = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	aQ = jr
	d0 = js
	goto cV
cW:
	bR = d0
	goto cX
cY:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	d1 = jC
	goto cZ
c0:
	m.StepsLeft = b - 1
	jD = Fn12409(m, aQ)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto c3
	}
	d2 = jD
	goto c1
c2:
	m.G0 = bR
	d4 = d2
	goto q
aG:
	aR = bS
	goto aH
aI:
	if aR != 0 {
		eK = aR
		eL = S
		eM = T
		eN = U
		a3 = w
		goto a9
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = jS
	goto aJ
aK:
	ah = 0
	jU = m.G1
	if jU == 2 {
		goto c4
	}
	ai = aS
	d5 = ah
	d6 = ah
	d7 = ah
c5:
	j3 = m.G1
	if j3 == 2 {
		goto c6
	}
	d8 = ah
c7:
	ka = m.G1
	kb = m.G1
	if kb != 0 {
		goto c8
	}
	d9 = 12
	ea = *(*int32)(unsafe.Add(a, uint32(ai+d9)))
	eb = 16
	ec = ea + eb
	kc = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+eb)))
	kd = *(*int32)(unsafe.Add(a, uint32(ef+44)))
	ke = *(*int32)(unsafe.Add(a, uint32(ee+d9)))
	if kd == ke {
		goto c9
	}
	bT = ed
da:
	eg = *(*int32)(unsafe.Add(a, uint32(ea+20)))
	bU = kc
	bV = eg
	bW = bT
	eh = base.B2i32(bT == eg)
db:
	if eh != 0 {
		goto dc
	}
	ei = 1
dd:
	bX = 0
	kg = m.G1
	if base.B2i32(kg == bX)|base.B2i32(d8 == bX) != 0 {
		goto de
	}
	ej = bX
df:
	if ej != 0 {
		goto dg
	}
dh:
	ki = m.G1
	if ki == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ks = m.G1
	if ks == 1 {
		f = aS
		g = S
		h = T
		i = U
		j = p
		k = r
		l = s
		n = w
		o = 11
		goto a
	}
	A = ek
	goto aL
c4:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 16
	jY = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ai = jZ
	d5 = j2
	d6 = j0
	d7 = j1
	goto c5
dj:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ai
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bU
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 16
	ek = 0
	goto r
c6:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	d8 = j9
	goto c7
c8:
	bU = d5
	bV = d6
	bW = d7
	eh = ah
	goto db
c9:
	kf = *(*int32)(unsafe.Add(a, uint32(ef+48)))
	bT = kf
	goto da
dc:
	ei = ka
	goto dd
de:
	ej = ei
	goto df
dg:
	m.StepsLeft = b - 1
	Fn11495(m, ai, bV, bW)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto dj
	}
	goto dh
di:
	ek = bU
	goto r
aM:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ku+12))) = kv
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kw = m.G0
	bY = kw - 16
	m.G0 = bY
	if aV == 0 {
		goto j
	}
	kx = *(*int32)(unsafe.Add(a, _consts[57]))
	if kx != 0 {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn12744(m, aV)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = bY + 16
	en = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kC = *(*int32)(unsafe.Add(a, uint32(p)))
	q = en
	t = kC
	aX = base.B2i32(en&-9 == 2)
	goto aN
dk:
	el = *(*int32)(unsafe.Add(a, _consts[58]))
	if el == 0 {
		goto dl
	}
	aj = el
dm:
	if aj == 0 {
		aW = aj
		goto e
	}
	kz = *(*int32)(unsafe.Add(a, _consts[59]))
	if kz != 0 {
		aW = aj
		goto e
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aj+328)))
	m.StepsLeft = b - 1
	Fn5747(m, kA, aV)
	a = m.M
	b = m.StepsLeft
	goto j
e:
	m.StepsLeft = b - 1
	kB = Fn5629(m, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, kB, aV)
	a = m.M
	b = m.StepsLeft
	goto j
dl:
	m.StepsLeft = b - 1
	bZ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	b0 = 0
	if bZ == b0 {
		aW = b0
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if em == 0 {
		aW = b0
		goto e
	}
	ky = *(*int32)(unsafe.Add(a, uint32(em+12)))
	aj = ky
	goto dm
aO:
	if aX != 0 {
		am = q
		E = aX
		F = w
		goto b
	}
	if q == 0 {
		goto s
	}
	if q&3 != 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	kE = base.B2i32(eo&31 == 26)
	if eo&31 == 26 {
		am = q
		E = kE
		F = w
		goto b
	}
s:
	kF = *(*int32)(unsafe.Add(a, _consts[54]))
	aY = kF
	goto aP
aQ:
	m.StepsLeft = b - 1
	kH = Fn7645(m, q, aY)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = q
		g = t
		h = aY
		i = A
		j = p
		k = r
		l = s
		n = w
		o = 12
		goto a
	}
	aZ = kH
	goto aR
aS:
	kK = base.B2i32(aZ == 0)
	if aZ == 0 {
		am = q
		E = kK
		F = w
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ak = kL
	goto aT
aU:
	ep = kM
	goto aV
aW:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 13) != 0 {
		goto dn
	}
	W = ak
do:
	lo = m.G1
	if lo == 0 {
		goto dp
	}
dq:
	N = W
	goto aX
dn:
	b1 = 0
	kO = m.G1
	if kO == 2 {
		goto dr
	}
	er = b1
	b2 = b1
ds:
	kV = m.G1
	if kV == 2 {
		goto dt
	}
	b3 = b1
du:
	k2 = m.G1
	if k2 == 0 {
		goto dv
	}
	a0 = er
dw:
	k4 = m.G1
	es = 0
	if base.B2i32(k4 == es)|base.B2i32(b3 == es) != 0 {
		goto dx
	}
	B = a0
dy:
	k7 = m.G1
	if k7 == 0 {
		goto dz
	}
	b4 = b2
dA:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(b3 == 1) != 0 {
		goto dB
	}
dC:
	lc = m.G1
	if lc == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ln = m.G1
	if ln == 1 {
		f = q
		g = t
		h = ak
		i = A
		j = p
		k = r
		l = s
		n = w
		o = 13
		goto a
	}
	W = ey
	goto do
dr:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 8
	kS = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(eq)))
	kU = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = kT
	b2 = kU
	goto ds
u:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = ew
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = eu
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ev
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 8
	ey = 0
	goto t
dt:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	b3 = k1
	goto du
dv:
	k3 = *(*int32)(unsafe.Add(a, _consts[60]))
	a0 = k3
	goto dw
dx:
	m.StepsLeft = b - 1
	k5 = Fn5649(m, a0, 8, 40)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		eu = a0
		ev = b2
		ew = 0
		goto u
	}
	B = k5
	goto dy
dz:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 2
	k8 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k8 | 16777216
	b4 = B + 16
	goto dA
dB:
	m.StepsLeft = b - 1
	la = Fn9418(m, b4, 27753968, 0)
	a = m.M
	b = m.StepsLeft
	et = 1
	lb = m.G1
	if lb == et {
		eu = B
		ev = b4
		ew = et
		goto u
	}
	goto dC
dD:
	ld = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ld | 32768
	m.StepsLeft = b - 1
	Fn5655(m, B)
	a = m.M
	b = m.StepsLeft
	ey = B
	goto t
dp:
	if W == 0 {
		goto v
	}
	if W&3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	goto dq
aY:
	lq = m.G1
	if lq == 2 {
		goto dE
	}
	a1 = N
	b5 = q
dF:
	lx = m.G1
	ly = m.G1
	if ly == 2 {
		goto dG
	}
	eA = 0
dH:
	if base.B2i32(lx == 0)|base.B2i32(eA == 0) != 0 {
		goto dI
	}
	eC = a1
dJ:
	lH = m.G1
	if lH == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lR = m.G1
	if lR == 1 {
		f = q
		g = t
		h = N
		i = A
		j = p
		k = r
		l = s
		n = w
		o = 14
		goto a
	}
	al = eF
	goto aZ
dE:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 8
	lu = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(ez)))
	lw = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	a1 = lv
	b5 = lw
	goto dF
dL:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = eB
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = a1
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = b5
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 8
	eF = 0
	goto w
dG:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	eA = lE
	goto dH
dI:
	eB = 0
	m.StepsLeft = b - 1
	lF = Fn6020(m, a1, b5, eB)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto dL
	}
	eC = lF
	goto dJ
dK:
	if eC != 0 {
		goto dM
	}
	eD = 0
dN:
	eF = eD
	goto w
dM:
	eD = 6
	goto dN
a0:
	eG = lS
	goto a1
a2:
	m.StepsLeft = b - 1
	lU = Fn6037(m, N, q, 6)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		f = q
		g = t
		h = N
		i = A
		j = p
		k = r
		l = s
		n = al
		o = 15
		goto a
	}
	eH = lU
	goto a3
a4:
	a2 = am
	goto a5
a6:
	m.StepsLeft = b - 1
	lY = Fn5269(m, d, t, A, a2)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		f = a2
		g = t
		h = E
		i = A
		j = p
		k = r
		l = s
		n = F
		o = 16
		goto a
	}
	eI = lY
	goto a7
a8:
	eJ = base.B2i32(t == 2)
	if t == 2 {
		cb = eJ
		a7 = t
		a8 = E
		a9 = A
		ba = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	cb = eJ
	a7 = t
	a8 = E
	a9 = A
	ba = F
	goto l
ba:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eO = 12
	eP = l3 + eO
	*(*int32)(unsafe.Add(a, uint32(eP))) = c + eO
	l4 = *(*int32)(unsafe.Add(a, uint32(p)))
	eQ = eP
	X = l4
	goto bb
bd:
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	l6 = base.B2i32(O == 0)
	if O == 0 {
		eV = O
		eW = b6
		eX = l6
		goto bi
	}
	eT = O + 8
	l7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, _consts[61])) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l8
	eU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eU
	l9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l9
	m.StepsLeft = b - 1
	Fn5847(m, O, 12)
	a = m.M
	b = m.StepsLeft
	ma = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	an = mb
	a4 = eU
	ao = ma
	goto be
bf:
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		f = an
		g = X
		h = a4
		i = ao
		j = p
		k = r
		l = s
		n = a3
		o = 17
		goto a
	}
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	eR = an
	b6 = a4
	eS = ao
	goto bc
bk:
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	mg = base.B2i32(P == 0)
	if P == 0 {
		e2 = P
		e3 = b7
		e4 = mg
		goto bp
	}
	e0 = P + 8
	mh = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, _consts[62])) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mi
	e1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e1
	mj = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mj
	m.StepsLeft = b - 1
	Fn5847(m, P, 12)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ap = ml
	a5 = e1
	aq = mk
	goto bl
bm:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		f = ap
		g = X
		h = a5
		i = aq
		j = p
		k = r
		l = s
		n = a3
		o = 18
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	eY = ap
	b7 = a5
	eZ = aq
	goto bj
bq:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(mq+12))) = e5
	mr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(mr)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ms = m.G0
	b8 = ms - 16
	m.G0 = b8
	if ar == 0 {
		goto k
	}
	mt = *(*int32)(unsafe.Add(a, _consts[57]))
	if mt != 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	Fn12744(m, ar)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = b8 + 16
	e8 = ar
	e9 = e5
	goto br
dO:
	e6 = *(*int32)(unsafe.Add(a, _consts[58]))
	if e6 == 0 {
		goto dP
	}
	as = e6
dQ:
	if as == 0 {
		a6 = as
		goto f
	}
	mv = *(*int32)(unsafe.Add(a, _consts[59]))
	if mv != 0 {
		a6 = as
		goto f
	}
	mw = *(*int32)(unsafe.Add(a, uint32(as+328)))
	m.StepsLeft = b - 1
	Fn5747(m, mw, ar)
	a = m.M
	b = m.StepsLeft
	goto k
f:
	m.StepsLeft = b - 1
	mx = Fn5629(m, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, mx, ar)
	a = m.M
	b = m.StepsLeft
	goto k
dP:
	m.StepsLeft = b - 1
	b9 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = b9
	ca = 0
	if b9 == ca {
		a6 = ca
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b9+28)))
	if e7 == 0 {
		a6 = ca
		goto f
	}
	mu = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	as = mu
	goto dQ
bs:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	fb = base.B2i32(fa != 1)
	if fa != 1 {
		dQ = fb
		dR = a7
		dS = a8
		dT = a9
		w = ba
		goto ax
	}
	fc = fb
	goto bt
bv:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(p))) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = base.B2i32(mB == 2)
	goto bw
bx:
	if bb != 0 {
		fe = bb
		goto bD
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = mD
	goto by
bz:
	m.StepsLeft = b - 1
	mF = Fn5269(m, d, bc, r, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f = bc
		g = cc
		h = cd
		i = ce
		j = p
		k = r
		l = cf
		n = cg
		o = 19
		goto a
	}
	goto bA
bB:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = mI
	goto bC
bE:
	mK = m.G1
	if mK == 2 {
		goto dR
	}
	ch = d
dS:
	mR = m.G1
	mS = m.G1
	if mS == 2 {
		goto dT
	}
	ff = 0
dU:
	if base.B2i32(mR == 0)|base.B2i32(ff == 0) != 0 {
		goto dV
	}
x:
	nb = m.G1
	if nb == 1 {
		f = fe
		g = cc
		h = cd
		i = ce
		j = p
		k = r
		l = cf
		n = cg
		o = 20
		goto a
	}
	goto bF
dR:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	ch = mQ
	goto dS
dW:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = fh
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	fi = 4
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + fi
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = ch
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + fi
	goto x
dT:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 4
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	ff = mY
	goto dU
dV:
	fg = 1
	fh = 0
	m.StepsLeft = b - 1
	mZ = Fn11505(m, ch, fg, fh, 10)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == fg {
		goto dW
	}
	goto x
bG:
	m.G0 = c - -64
	goto bH
}
func Fn5696(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, gz, gA, gB, gC, gD, d, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, f, eE, dz, eF, dA, eG, cH, dB, ax, ay, az, aA, aB, aC, dC int32
	var dD, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, g4, g5, g6, g7, g8 int32
	var g9, ha, aN, hb, eH, hc, eI, bD, bE, i, hd, aV, aW, eJ, bF, dE int32
	var dF, dG, eK, eL, eM, cI, he, dH, eN, dI, dJ, hf, cJ, eO, bG, dK int32
	var dL, dM, eP, eQ, eR, cK, hg, dN, eS, dO, dP, hh, cL, eT, bH, dQ int32
	var dR, dS, eU, eV, eW, cM, hi, dT, eX, dU, dV, hj, cN, eY, bI, dW int32
	var dX, dY, eZ, e0, e1, cO, hk, e2, e3, dZ, d0, hl, bJ, e4, bK, d1 int32
	var d2, d3, e5, e6, cP, hm, e7, d4, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, g, fo, fp, d5, bL, bM, bN, cQ int32
	var af, bO, t, j, d6, bP, bQ, o, p, k, d7, bR, q, bS, r, s int32
	var fq, bT, bU, hn, fr, fs, cR, aX, l, ho, cS, aY, bV, d8, d9, ft int32
	var hp, fu, fv, fw, fx, u, v, w, fy, ea, eb, cT, ec, aZ, h, x int32
	var a0, a1, bW, a2, a3, hq, hr, cU, hs, ht, hu, hv, hw, a4, bX, cV int32
	var bY, hx, a5, fz, ed, hy, fA, fB, fC, fD, fE, D, aO, aP, fF, fG int32
	var ee, fH, ef, fI, fJ, fK, hz, fL, fM, fN, fO, fP, aQ, a6, cW, eg int32
	var fQ, eh, ei, hA, fR, ej, cX, hB, fS, a7, ag, a8, fT, ek, cY, hC int32
	var cZ, hD, bZ, hE, el, hF, em, en, hG, hH, fU, b0, c0, b1, b2, hI int32
	var fV, hJ, hK, c1, hL, hM, fW, ah, c2, aR, aS, hN, eo, fX, ep, fY int32
	var c3, c4, hO, fZ, c5, f0, f1, eq, c6, c7, b3, c8, hP, f2, f3, c9 int32
	var f4, er, es, et, eu, hQ, ev, ai, a9, f5, aT, ba, y, z, A, B int32
	var C, hR, hS, da, n, hT, f6, hU, f7, hV, f8, f9, ga, aj, gb, b4 int32
	var gc, hW, ew, hX, gd, ge, gf, db, ex, dc, hY, dd, hZ, h0, gg, de int32
	var b5, b6, b7, h1, h2, gh, h3, df, h4, h5, gi, ey, b8, bb, b9, h6 int32
	var dg, gj, ez, eA, h7, dh, aU, di, E, ak, h8, gk, ca, dj, h9, ia int32
	var cb, ib, ic, id, dk, ie, gl, eB, cc, ig, eC, ih, dl, cd, ii, ij int32
	var ik, dm, il, gm, am, an, ao, ap, aq, ar, as, at, au, av, aw, im int32
	var gn, dn, in, gp, gq, gr, gs, gt, do, dp, dq, dr, ds, ce, dt, du int32
	var dv, dw, dx, io, cf, eD, gu, gv, F, al, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, ip, dy, gw, gx, gy, iq, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, ir, is, it, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, iu, iv, iw, ix, iy, iz, e, iA, iB, iC int32
	var iD, iE int64
	c = 0
	gz = m.G1
	if gz == 2 {
		goto h
	}
	f = l0
	eE = c
	dz = c
	eF = c
	dA = c
	eG = c
	cH = c
	dB = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	dC = c
	dD = c
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
i:
	g4 = m.G1
	if g4 == 2 {
		goto j
	}
	aN = c
k:
	hb = m.G1
	if hb == 0 {
		goto l
	}
	bD = eE
	bE = eF
	i = eG
m:
	hd = m.G1
	if hd == 0 {
		goto n
	}
	fa = bD
	fb = dz
	fc = bE
	fd = dA
	fe = cH
	ff = dB
	fg = ax
	fh = az
	fi = dC
	fj = dD
	fk = aD
	fl = aG
	fm = aI
	fn = aJ
o:
	g = f
	fo = fa
	fp = fb
	d5 = fc
	bL = fd
	bM = i
	bN = fe
	cQ = ff
	af = fg
	bO = ay
	t = aN
	j = fh
	d6 = aA
	bP = aB
	bQ = aC
	o = fi
	p = fj
	k = fk
	d7 = aE
	bR = aF
	q = fl
	bS = aH
	r = fm
	s = fn
	fq = aK
	bT = aL
	bU = aM
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn == 0 {
		goto q
	}
	cR = fo
	aX = fp
	l = fq
r:
	ho = m.G1
	if ho == 0 {
		goto s
	}
	fu = cR
	fv = d5
	fw = cQ
	fx = bO
	u = d6
	v = d7
	w = bS
t:
	fy = fu
	ea = aX
	eb = fv
	cT = bL
	ec = bM
	aZ = bN
	h = fw
	x = fx
	a0 = bP
	a1 = bQ
	bW = bR
	a2 = bT
	a3 = bU
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto v
	}
	cU = fy
w:
	hs = m.G1
	if hs == 0 {
		goto x
	}
	a4 = cU
	bX = ea
	cV = eb
	bY = ec
y:
	hx = m.G1
	if hx == 0 {
		goto z
	}
	fC = a4
	fD = cV
	fE = cT
	D = bW
	aO = a2
	aP = a3
A:
	fF = fC
	fG = bX
	ee = fD
	fH = fE
	ef = bY
	fI = aZ
	fJ = a0
	fK = a1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = m.G1
	if hz == 0 {
		goto C
	}
	fM = fF
	fN = fH
	fO = fJ
D:
	fP = fM
	aQ = fG
	a6 = ee
	cW = fN
	eg = ef
	fQ = fI
	eh = fO
	ei = fK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = m.G1
	if hA == 0 {
		goto F
	}
	ej = fP
	cX = fQ
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	fS = cW
I:
	a7 = ej
	ag = fS
	a8 = eg
	fT = cX
	ek = eh
	cY = ei
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC != 0 {
		goto K
	}
	cZ = base.B2i32(a7&1 == 0)
L:
	hD = m.G1
	if hD == 0 {
		goto M
	}
	b0 = a8
	c0 = cZ
	b1 = ek
	b2 = cY
N:
	hI = m.G1
	fV = 0
	if base.B2i32(hI == fV)|base.B2i32(t == fV) != 0 {
		goto O
	}
	c1 = c0
P:
	hL = m.G1
	if hL == 0 {
		goto Q
	}
	fW = b0
R:
	ah = fW
	c2 = c1
	aR = b1
	aS = b2
e:
	hN = m.G1
	if hN == 0 {
		goto S
	}
	fY = a7
	c3 = ag
	c4 = c2
T:
	hO = m.G1
	if hO == 0 {
		goto U
	}
	f1 = fY
	eq = c3
	c6 = ah
	c7 = c4
	b3 = aR
	c8 = aS
V:
	hP = m.G1
	if hP == 0 {
		goto W
	}
	er = f1
	es = aQ
	et = a6
	eu = eq
X:
	hQ = m.G1
	if hQ == 0 {
		am = er
		an = es
		ao = et
		ap = eu
		aq = c6
		ar = c7
		as = b3
		at = c8
		au = D
		av = aO
		aw = aP
		goto b
	}
	ev = er
	ai = es
	a9 = et
	f5 = eu
	aT = c6
	ba = c7
	y = b3
	z = c8
	A = D
	B = aO
	C = aP
Y:
	hR = m.G1
	if hR == 0 {
		goto Z
	}
	da = ev
	n = f5
aa:
	hT = m.G1
	if hT == 0 {
		goto ab
	}
	f9 = da
ac:
	ga = f9
	aj = ai
	gb = a9
	b4 = aT
	gc = ba
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW == 0 {
		goto ae
	}
	db = ga
	ex = gb
	dc = gc
af:
	hY = m.G1
	if hY == 0 {
		goto ag
	}
	de = db
	b5 = ex
	b6 = b4
	b7 = dc
ah:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(t == 1) != 0 {
		goto ai
	}
	df = de
aj:
	h4 = m.G1
	if h4 == 0 {
		goto ak
	}
	gi = b6
al:
	ey = df
	b8 = b5
	bb = gi
	b9 = b7
g:
	h6 = m.G1
	if h6 == 0 {
		goto am
	}
	ez = ey
	eA = aj
an:
	h7 = m.G1
	if h7 == 0 {
		am = ez
		an = eA
		ao = b8
		ap = n
		aq = bb
		ar = b9
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	dh = ez
	aU = eA
	di = b8
	E = bb
	ak = b9
f:
	h8 = m.G1
	if h8 == 0 {
		goto ao
	}
	ca = dh
	dj = di
ap:
	h9 = m.G1
	if h9 == 0 {
		goto aq
	}
	cb = dj
ar:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(t == 2) != 0 {
		goto as
	}
	dk = ca
at:
	ie = m.G1
	if dk != 0 {
		goto au
	}
	gl = 1
av:
	if gl == 0 {
		F = g
		al = dk
		G = aU
		H = cb
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	eB = dk
	cc = cb
aw:
	ig = m.G1
	if ig == 0 {
		goto ax
	}
	dl = eB
	cd = aU
ay:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(t == 3) != 0 {
		goto az
	}
	dm = dl
aA:
	il = m.G1
	if dm != 0 {
		goto aB
	}
	gm = 1
aC:
	if gm == 0 {
		F = g
		al = dm
		G = cd
		H = cc
		I = n
		J = E
		K = ak
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	am = dm
	an = cd
	ao = cc
	ap = n
	aq = E
	ar = ak
	as = y
	at = z
	au = A
	av = B
	aw = C
b:
	im = m.G1
	if im == 0 {
		goto aD
	}
	gq = an
	gr = ao
	gs = h
aE:
	gt = am
	do = gq
	dp = gr
	dq = ap
	dr = aq
	ds = ar
	ce = gs
	dt = as
	du = at
	dv = au
	dw = av
	dx = aw
aF:
	io = m.G1
	if io == 0 {
		goto aG
	}
	gu = gt
	gv = x
aH:
	F = g
	al = gu
	G = do
	H = dp
	I = dq
	J = dr
	K = ds
	L = ce
	N = gv
	O = t
	P = j
	Q = u
	R = dt
	S = du
	T = o
	U = p
	V = k
	W = v
	X = dv
	Y = q
	Z = w
	aa = r
	ab = s
	ac = l
	ad = dw
	ae = dx
a:
	ip = m.G1
	if ip == 0 {
		goto aI
	}
	gx = al
	gy = af
aJ:
	iq = m.G1
	if iq == 0 {
		goto aK
	}
	bc = F
	bd = gx
	be = G
	bf = H
	bg = I
	bh = J
	bi = K
	bj = L
	bk = gy
	bl = N
	bm = O
	bn = P
	bo = Q
	bp = R
	bq = S
	br = T
	bs = U
	bt = V
	bu = W
	bv = X
	bw = Y
	bx = Z
	by = aa
	bz = ab
	bA = ac
	bB = ad
	bC = ae
c:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bm == 4) != 0 {
		goto aL
	}
aM:
	it = m.G1
	if it == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 104
	gD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	gW = *(*int32)(unsafe.Add(a, uint32(d)+76))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+80))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = gE
	eE = g3
	dz = gG
	eF = gF
	dA = gH
	eG = gI
	cH = gK
	dB = gJ
	ax = gL
	ay = gO
	az = gM
	aA = gN
	aB = gP
	aC = gQ
	dC = gR
	dD = gS
	aD = gT
	aE = gV
	aF = gX
	aG = gU
	aH = gW
	aI = gY
	aJ = gZ
	aK = g0
	aL = g1
	aM = g2
	goto i
d:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = cG
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cp
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cw
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cy
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cD
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cF
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 104
	m.StepsLeft = b
	return 0
j:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	aN = ha
	goto k
l:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	hc = *(*int32)(unsafe.Add(a, uint32(eH+104)))
	m.StepsLeft = b - 1
	eI = Fn12742(m, hc<<2)
	a = m.M
	b = m.StepsLeft
	bD = base.B2i32(eI == 0)
	bE = eI
	i = eH
	goto m
n:
	if bD != 0 {
		bc = f
		bd = bD
		be = dz
		bf = bE
		bg = dA
		bh = i
		bi = cH
		bj = dB
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = dC
		bs = dD
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	aV = f + 40
	aW = f + 20
	eJ = 0
	bF = i + 80
	dE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dE != bF {
		goto aO
	}
	dH = bD
	eN = dE
	dI = eJ
	dJ = cH
aP:
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE
	hf = *(*int32)(unsafe.Add(a, uint32(i+192)))
	m.StepsLeft = b - 1
	cJ = Fn12742(m, hf<<2)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		bc = f
		bd = dH
		be = eN
		bf = cJ
		bg = dI
		bh = i
		bi = dJ
		bj = bF
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eO = 0
	bG = i + 168
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dK != bG {
		goto aQ
	}
	dN = dH
	eS = dK
	dO = eO
	dP = dJ
aR:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = dO
	*(*int32)(unsafe.Add(a, uint32(f+24))) = cJ
	hh = *(*int32)(unsafe.Add(a, uint32(i+280)))
	m.StepsLeft = b - 1
	cL = Fn12742(m, hh<<2)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		bc = f
		bd = dN
		be = eS
		bf = cL
		bg = dO
		bh = i
		bi = dP
		bj = bG
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eT = 0
	bH = i + 256
	dQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dQ != bH {
		goto aS
	}
	dT = dN
	eX = dQ
	dU = eT
	dV = dP
aT:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = dU
	*(*int32)(unsafe.Add(a, uint32(f+28))) = cL
	hj = *(*int32)(unsafe.Add(a, uint32(i+368)))
	m.StepsLeft = b - 1
	cN = Fn12742(m, hj<<2)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		bc = f
		bd = dT
		be = eX
		bf = cN
		bg = dU
		bh = i
		bi = dV
		bj = bH
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	eY = 0
	bI = i + 344
	dW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dW != bI {
		goto aU
	}
	e2 = dT
	e3 = dW
	dZ = eY
	d0 = dV
aV:
	*(*int32)(unsafe.Add(a, uint32(f+52))) = dZ
	*(*int32)(unsafe.Add(a, uint32(f+32))) = cN
	hl = *(*int32)(unsafe.Add(a, uint32(i+456)))
	m.StepsLeft = b - 1
	bJ = Fn12742(m, hl<<2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		bc = f
		bd = e2
		be = e3
		bf = bJ
		bg = dZ
		bh = i
		bi = d0
		bj = bI
		bk = ax
		bl = ay
		bm = aN
		bn = az
		bo = aA
		bp = aB
		bq = aC
		br = aV
		bs = aW
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		bx = aH
		by = aI
		bz = aJ
		bA = aK
		bB = aL
		bC = aM
		goto c
	}
	e4 = 0
	bK = i + 432
	d1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if d1 != bK {
		goto aW
	}
	e7 = d1
	d4 = e4
	e8 = d0
aX:
	*(*int32)(unsafe.Add(a, uint32(f+56))) = d4
	e9 = f + 36
	*(*int32)(unsafe.Add(a, uint32(e9))) = bJ
	fa = e9
	fb = e7
	fc = bJ
	fd = d4
	fe = e8
	ff = bK
	fg = 0
	fh = f + 8
	fi = aV
	fj = aW
	fk = i + 1340
	fl = f + 12
	fm = i + 24
	fn = f + 6
	goto o
aO:
	dF = bE
	dG = dE
	eK = eJ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG - 52
	eL = dF + 4
	eM = eK + 1
	cI = *(*int32)(unsafe.Add(a, uint32(dG)))
	he = base.B2i32(bF != cI)
	if bF != cI {
		dF = eL
		dG = cI
		eK = eM
		goto aY
	}
	dH = eL
	eN = cI
	dI = eM
	dJ = he
	goto aP
aQ:
	dL = cJ
	dM = dK
	eP = eO
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM - 52
	eQ = dL + 4
	eR = eP + 1
	cK = *(*int32)(unsafe.Add(a, uint32(dM)))
	hg = base.B2i32(bG != cK)
	if bG != cK {
		dL = eQ
		dM = cK
		eP = eR
		goto aZ
	}
	dN = eQ
	eS = cK
	dO = eR
	dP = hg
	goto aR
aS:
	dR = cL
	dS = dQ
	eU = eT
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS - 52
	eV = dR + 4
	eW = eU + 1
	cM = *(*int32)(unsafe.Add(a, uint32(dS)))
	hi = base.B2i32(bH != cM)
	if bH != cM {
		dR = eV
		dS = cM
		eU = eW
		goto a0
	}
	dT = eV
	eX = cM
	dU = eW
	dV = hi
	goto aT
aU:
	dX = cN
	dY = dW
	eZ = eY
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY - 52
	e0 = dX + 4
	e1 = eZ + 1
	cO = *(*int32)(unsafe.Add(a, uint32(dY)))
	hk = base.B2i32(bI != cO)
	if bI != cO {
		dX = e0
		dY = cO
		eZ = e1
		goto a1
	}
	e2 = e0
	e3 = cO
	dZ = e1
	d0 = hk
	goto aV
aW:
	d2 = bJ
	d3 = d1
	e5 = e4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 - 52
	e6 = e5 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d3)))
	hm = base.B2i32(bK != cP)
	if bK != cP {
		d2 = d2 + 4
		d3 = cP
		e5 = e6
		goto a2
	}
	e7 = cP
	d4 = e6
	e8 = hm
	goto aX
q:
	fr = af << 2
	fs = *(*int32)(unsafe.Add(a, uint32(o+fr)))
	cR = base.B2i32(fs == 0)
	aX = fr
	l = fs
	goto r
s:
	if cR != 0 {
		F = g
		al = cR
		G = aX
		H = d5
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = d6
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = d7
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	cS = r + af*88
	aY = cS + 56
	bV = *(*int32)(unsafe.Add(a, uint32(aY)))
	d8 = base.B2i32(bV == aY)
	if bV == aY {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = cQ
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	d9 = bV - 52
	if d9 == 0 {
		F = g
		al = bV
		G = aX
		H = d8
		I = bL
		J = bM
		K = bN
		L = d9
		N = bO
		O = t
		P = j
		Q = cS
		R = bP
		S = bQ
		T = o
		U = p
		V = k
		W = aY
		X = bR
		Y = q
		Z = bS
		aa = r
		ab = s
		ac = l
		ad = bT
		ae = bU
		goto a
	}
	ft = aX + p
	hp = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = ft
	fv = d8
	fw = d9
	fx = 0
	u = cS
	v = aY
	w = hp
	goto t
v:
	hr = *(*int32)(unsafe.Add(a, uint32(w+x<<2)))
	cU = base.B2i32(h != hr)
	goto w
x:
	if cU != 0 {
		gt = cU
		do = ea
		dp = eb
		dq = cT
		dr = ec
		ds = aZ
		ce = h
		dt = a0
		du = a1
		dv = bW
		dw = a2
		dx = a3
		goto aF
	}
	ht = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	hu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	a4 = hw
	bX = hu
	cV = base.B2i32(hv != 1)
	bY = ht
	goto y
z:
	if cV != 0 {
		ev = a4
		ai = bX
		a9 = cV
		f5 = cT
		aT = bY
		ba = aZ
		y = a0
		z = a1
		A = bW
		B = a2
		C = a3
		goto Y
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	fz = base.B2i32(a5&16 == 0)
	if a5&16 == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = bW
		av = a2
		aw = a3
		goto b
	}
	ed = int32(uint32(a4+31) >> 5)
	if ed == 0 {
		am = a4
		an = bX
		ao = fz
		ap = a5
		aq = bY
		ar = aZ
		as = a0
		at = a1
		au = ed
		av = a2
		aw = a3
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	fA = 0
	fB = base.B2i32(hy != fA)
	fC = fB
	fD = fA
	fE = a5
	D = ed
	aO = a5 & fB
	aP = h + 1340
	goto A
C:
	fL = base.I32_extend16_s(ef)
	fM = fL
	fN = aP + ee<<2
	fO = fL << 5
	goto D
F:
	fR = *(*int32)(unsafe.Add(a, uint32(cW)))
	ej = fR
	cX = base.B2i32(fR == 0)
	goto G
H:
	if cX != 0 {
		f1 = ej
		eq = cW
		c6 = eg
		c7 = cX
		b3 = eh
		c8 = ei
		goto V
	}
	fS = aQ
	goto I
K:
	cZ = fT
	goto L
M:
	if cZ != 0 {
		ah = a8
		c2 = cZ
		aR = ek
		aS = cY
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hE = base.B2i32(bZ == 0)
	if bZ == 0 {
		ah = a8
		c2 = hE
		aR = bZ
		aS = cY
		goto e
	}
	if aO != 0 {
		goto a3
	}
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	fU = base.I32_extend16_s(a8)
	b0 = fU
	c0 = fU + ag
	b1 = bZ
	b2 = hH
	goto N
a3:
	el = *(*int32)(unsafe.Add(a, uint32(ag&-65536)))
	iD = *(*int64)(unsafe.Add(a, uint32(el+8)))
	hF = *(*int32)(unsafe.Add(a, uint32(el+4)))
	em = base.I32_wrap_i64(int64(uint64(iD*base.I64_extend_i32_u(ag-hF)) >> 48))
	en = *(*int32)(unsafe.Add(a, uint32(el+int32(uint32(em)>>3)&8188+316)))
	hG = base.B2i32(int32(uint32(en)>>(uint(em)%32))&1 == 0)
	if int32(uint32(en)>>(uint(em)%32))&1 == 0 {
		ah = a8
		c2 = hG
		aR = bZ
		aS = en
		goto e
	}
	goto a4
O:
	m.StepsLeft = b - 1
	hJ = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ag, c0, b0, b2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cg = g
		ch = a7
		ci = aQ
		cj = a6
		ck = ag
		cl = b0
		cm = c0
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = b1
		ct = b2
		cu = o
		cv = p
		cw = k
		cx = v
		cy = D
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = aO
		cF = aP
		cG = 0
		goto d
	}
	c1 = hJ
	goto P
Q:
	if c1 != 0 {
		F = g
		al = a7
		G = aQ
		H = a6
		I = ag
		J = b0
		K = c1
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = b1
		S = b2
		T = o
		U = p
		V = k
		W = v
		X = D
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = aO
		ae = aP
		goto a
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	fW = hM
	goto R
S:
	eo = base.I32_extend16_s(ah)
	fX = ag + eo
	ep = int32(uint32(a7) >> 1)
	if ep != 0 {
		a7 = ep
		ag = fX
		a8 = ah
		fT = eo
		ek = aR
		cY = aS
		goto J
	}
	fY = ep
	c3 = fX
	c4 = eo
	goto T
U:
	fZ = aQ + base.I32_extend16_s(ah)<<5
	c5 = a6 + 1
	f0 = base.B2i32(uint32(c5) < uint32(D))
	if uint32(c5) < uint32(D) {
		fF = f0
		fG = fZ
		ee = c5
		fH = c3
		ef = ah
		fI = c4
		fJ = aR
		fK = aS
		goto B
	}
	am = f0
	an = fZ
	ao = c5
	ap = c3
	aq = ah
	ar = c4
	as = aR
	at = aS
	au = D
	av = aO
	aw = aP
	goto b
W:
	f2 = aQ + b3
	f3 = eq + 4
	c9 = a6 + 1
	f4 = base.B2i32(uint32(c9) < uint32(D))
	if uint32(c9) < uint32(D) {
		fP = f4
		aQ = f2
		a6 = c9
		cW = f3
		eg = c6
		fQ = c7
		eh = b3
		ei = c8
		goto E
	}
	er = f4
	es = f2
	et = c9
	eu = f3
	goto X
Z:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	da = base.B2i32(hS != 1)
	n = ai + ev*aT
	goto aa
ab:
	if da != 0 {
		dh = da
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	hU = base.B2i32(f6 == 0)
	if f6 == 0 {
		dh = hU
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	hV = base.B2i32(f7&1 == 0)
	if f7&1 == 0 {
		dh = hV
		aU = ai
		di = a9
		E = aT
		ak = ba
		goto f
	}
	f8 = base.B2i32(uint32(n) <= uint32(ai))
	if uint32(n) <= uint32(ai) {
		am = f8
		an = ai
		ao = a9
		ap = n
		aq = aT
		ar = ba
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	f9 = f8
	goto ac
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(aj&-65536)))
	iE = *(*int64)(unsafe.Add(a, uint32(ew+8)))
	hX = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	gd = base.I32_wrap_i64(int64(uint64(iE*base.I64_extend_i32_u(aj-hX)) >> 48))
	ge = int32(uint32(gd)>>3) & 8188
	gf = *(*int32)(unsafe.Add(a, uint32(ew+ge+316)))
	db = base.B2i32(int32(uint32(gf)>>(uint(gd)%32))&1 == 0)
	ex = gf
	dc = ge
	goto af
ag:
	if db != 0 {
		ey = db
		b8 = ex
		bb = b4
		b9 = dc
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	hZ = base.B2i32(dd == 0)
	if dd == 0 {
		ey = dd
		b8 = hZ
		bb = b4
		b9 = dc
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	gg = base.I32_extend16_s(b4)
	de = dd
	b5 = gg + aj
	b6 = gg
	b7 = h0
	goto ah
ai:
	m.StepsLeft = b - 1
	h2 = m.T0[de].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, b5, b6, b7)
	a = m.M
	b = m.StepsLeft
	gh = 1
	h3 = m.G1
	if h3 == gh {
		cg = g
		ch = de
		ci = aj
		cj = b5
		ck = n
		cl = b6
		cm = b7
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = gh
		goto d
	}
	df = h2
	goto aj
ak:
	if df != 0 {
		F = g
		al = df
		G = aj
		H = b5
		I = n
		J = b6
		K = b7
		L = h
		N = x
		O = t
		P = j
		Q = u
		R = y
		S = z
		T = o
		U = p
		V = k
		W = v
		X = A
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = B
		ae = C
		goto a
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	gi = h5
	goto al
am:
	dg = aj + base.I32_extend16_s(bb)
	gj = base.B2i32(uint32(dg) < uint32(n))
	if uint32(dg) < uint32(n) {
		ga = gj
		aj = dg
		gb = b8
		b4 = bb
		gc = b9
		goto ad
	}
	ez = gj
	eA = dg
	goto an
ao:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = gk
	dj = base.B2i32(gk == 0)
	goto ap
aq:
	if dj != 0 {
		eB = ca
		cc = dj
		goto aw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cb = ia
	goto ar
as:
	m.StepsLeft = b - 1
	ic = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, aU, n, E, cb)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		cg = g
		ch = ca
		ci = aU
		cj = cb
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 2
		goto d
	}
	dk = ic
	goto at
au:
	gl = ie
	goto av
ax:
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	if eC == 0 {
		am = eB
		an = eC
		ao = cc
		ap = n
		aq = E
		ar = ak
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dl = ih
	cd = eC
	goto ay
az:
	m.StepsLeft = b - 1
	ij = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, dl)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		cg = g
		ch = dl
		ci = cd
		cj = cc
		ck = n
		cl = E
		cm = ak
		cn = h
		co = af
		cp = x
		cq = j
		cr = u
		cs = y
		ct = z
		cu = o
		cv = p
		cw = k
		cx = v
		cy = A
		cz = q
		cA = w
		cB = r
		cC = s
		cD = l
		cE = B
		cF = C
		cG = 3
		goto d
	}
	dm = ij
	goto aA
aB:
	gm = il
	goto aC
aD:
	gn = 52
	dn = *(*int32)(unsafe.Add(a, uint32(h+gn)))
	in = base.B2i32(dn == v)
	if dn == v {
		goto a5
	}
	gp = dn - gn
a6:
	gq = dn
	gr = in
	gs = gp
	goto aE
a5:
	gp = 0
	goto a6
aG:
	cf = x + 1
	eD = base.B2i32(uint32(l) <= uint32(cf))
	if uint32(l) <= uint32(cf) {
		F = g
		al = eD
		G = do
		H = dp
		I = dq
		J = dr
		K = ds
		L = ce
		N = cf
		O = t
		P = j
		Q = u
		R = dt
		S = du
		T = o
		U = p
		V = k
		W = v
		X = dv
		Y = q
		Z = w
		aa = r
		ab = s
		ac = l
		ad = dw
		ae = dx
		goto a
	}
	if ce != 0 {
		fy = eD
		ea = do
		eb = dp
		cT = dq
		ec = dr
		aZ = ds
		h = ce
		x = cf
		a0 = dt
		a1 = du
		bW = dv
		a2 = dw
		a3 = dx
		goto u
	}
	gu = eD
	gv = cf
	goto aH
aI:
	dy = af + 1
	gw = base.B2i32(dy != 5)
	if dy != 5 {
		g = F
		fo = gw
		fp = G
		d5 = H
		bL = I
		bM = J
		bN = K
		cQ = L
		af = dy
		bO = N
		t = O
		j = P
		d6 = Q
		bP = R
		bQ = S
		o = T
		p = U
		k = V
		d7 = W
		bR = X
		q = Y
		bS = Z
		r = aa
		s = ab
		fq = ac
		bT = ad
		bU = ae
		goto p
	}
	gx = gw
	gy = dy
	goto aJ
aK:
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn5634(m)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		cg = bc
		ch = bd
		ci = be
		cj = bf
		ck = bg
		cl = bh
		cm = bi
		cn = bj
		co = bk
		cp = bl
		cq = bn
		cr = bo
		cs = bp
		ct = bq
		cu = br
		cv = bs
		cw = bt
		cx = bu
		cy = bv
		cz = bw
		cA = bx
		cB = by
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = 4
		goto d
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cG, cH, cI, cJ, cK, w, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, d, V, c, G, ad, R, S, bs, bt, bu int32
	var bv, aB, H, I, bw, c0, c1, c2, c3, c4, c5, c6, h, c7, c8, bx int32
	var aC, c9, da, by, bz, db, aD, bA, aE, ae, aF, g, af, dc, bB, dd int32
	var de, J, df, dg, bC, aG, bD, dh, bE, bF, ag, bG, W, di, dj, X int32
	var ah, z, dk, bH, dl, dm, dn, do, dp, aH, ai, aI, dq, dr, ds, f int32
	var dt, aJ, du, bI, bJ, bK, bL, aK, dv, dw, dx, dy, aL, aj, aM, K int32
	var aN, i, dz, dA, dB, e, dC, dD, bM, bN, bO, aO, dE, bP, aP, L int32
	var aQ, dF, bQ, dG, dH, dI, dJ, dK, aR, dL, dM, dN, aS, aT, aU, dO int32
	var dP, dQ, dR, dS, dT, dU, bR, dV, ak, dW, bS, dX, dY, bT, dZ, d0 int32
	var d1, d2, d3, d4, d5, aV, d6, d7, d8, bU, d9, N, ea, bV, aW, eb int32
	var bW, ec, ed, ee, ef, eg, aX, eh, ei, ej, al, aY, bX, ek, el, em int32
	var en, eo, ep, eq, bY, er, es, aZ, et, bZ, b0, eu, ev, b1, ew, ex int32
	var ey, ez, eA, eB, eC, a0, eD, eE, eF, b2, eG, am, eH, b3, eI, eJ int32
	var an, ao, eK, eL, eM, A, eN, eO, eP, b4, eQ, T, b5, eR, b6, eS int32
	var a1, eT, eU, ap, B, C, eV, eW, eX, O, eY, eZ, b7, e0, e1, a2 int32
	var e2, a3, b8, b9, ca, a4, aq, e3, a5, cb, a6, F, a7, e4, e5, e6 int32
	var y, e7, a8, cc, e8, a9, e9, fa, cd, fb, fc, ba, fd, fe, bb, ce int32
	var ff, cf, cg, fg, bc, ch, fh, bd, ar, be, fi, fj, fk, fl, fm, fn int32
	var fo, fp, as, fq, fr, fs, ft, fu, fv, fw, fx, ci, cj, fy, fz, ck int32
	var fA, fB, fC, fD, fE, fF, cl, fG, fH, fI, fJ, fK, cm, fL, D, fM int32
	var fN, bf, bg, fO, fP, Y, Z, fQ, fR, fS, at, U, fT, cn, fU, bh int32
	var bi, fV, fW, au, fX, co, bj, fY, fZ, f0, cp, f1, f2, cq, f3, f4 int32
	var av, aw, aa, f5, cr, f6, f7, P, f8, cs, ct, bk, f9, bl, ga, gb int32
	var ax, ay, bm, bn, gc, cu, gd, ge, Q, gf, az, cv, ab, gg, gh, bo int32
	var bp, aA, cw, gi, cx, gj, gk, ac, gl, cy, cz, cA, bq, gm, br, cB int32
	var cC, j, k, l, n, o, p, q, r, s, t, u, v, gn, gp, gq int32
	var gr, gs, gt, x, gu, gv, gw int32
	var cD, cE, cF int64
	E = 0
	cG = m.G1
	if cG == 2 {
		goto j
	}
	d = l0
	V = l1
	c = l2
	G = l3
	ad = l4
	R = l5
	S = l6
	bs = E
	bt = E
	bu = E
	bv = E
	aB = E
	H = E
	I = E
	bw = E
k:
	c0 = m.G1
	if c0 == 2 {
		goto l
	}
	h = E
m:
	c7 = m.G1
	if c7 == 0 {
		goto n
	}
	aE = bs
	ae = bt
	aF = bu
	g = bv
	af = bw
o:
	dc = m.G1
	bB = 0
	if base.B2i32(dc == bB)|base.B2i32(h == bB) != 0 {
		goto p
	}
	J = aE
q:
	df = m.G1
	if df == 0 {
		goto r
	}
	ag = ae
	bG = aF
	W = aB
s:
	di = m.G1
	if di == 0 {
		goto t
	}
	X = ad
	ah = J
	z = bG
u:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	ai = V
	aI = ah
y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	f = aI
A:
	dt = m.G1
	if dt == 0 {
		goto B
	}
	aj = ai
	aM = X
	K = R
	aN = S
	i = ag
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	e = aM
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	aP = aj
	L = aN
	aQ = W
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	N = aP
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	aW = aQ
K:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	am = H
M:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	an = aW
	ao = I
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	A = am
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	ap = K
	B = an
	C = ao
S:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 7) != 0 {
		goto T
	}
	O = ap
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	a6 = N
	F = L
	a7 = z
W:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 8) != 0 {
		goto X
	}
	y = a7
Y:
	e7 = m.G1
	if e7 == 0 {
		goto Z
	}
	bb = a6
	ce = f
aa:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	ar = bb
	be = ce
ac:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 9) != 0 {
		goto ad
	}
	D = be
ae:
	fM = m.G1
	if fM == 0 {
		goto af
	}
	bg = ar
ag:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 10) != 0 {
		goto ah
	}
ai:
	Y = bg
	Z = D
b:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	at = Y
	U = Z
ak:
	fT = m.G1
	if fT == 0 {
		goto al
	}
	bi = at
am:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(h == 11) != 0 {
		goto an
	}
ao:
	au = bi
d:
	fX = m.G1
	if fX == 0 {
		goto ap
	}
	bj = au
aq:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 12) != 0 {
		goto ar
	}
	cp = bj
as:
	f1 = m.G1
	if f1 == 0 {
		goto at
	}
	av = cp
	aw = e
	aa = O
au:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 13) != 0 {
		goto av
	}
	P = U
aw:
	f8 = m.G1
	if f8 == 0 {
		goto ax
	}
	ax = av
	ay = aw
	bm = i
	bn = y
ay:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 14) != 0 {
		goto az
	}
	Q = ay
aA:
	gf = m.G1
	if gf == 0 {
		goto aB
	}
	bo = ax
	bp = c
	aA = P
	cw = bm
aC:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 15) != 0 {
		goto aD
	}
	ac = d
aE:
	gl = m.G1
	if gl == 0 {
		goto aF
	}
c:
	gm = m.G1
	if gm == 0 {
		goto aG
	}
aH:
	m.StepsLeft = b
	return
j:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 60
	cK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+48))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = cL
	V = cZ
	c = cM
	G = cN
	ad = cO
	R = cP
	S = cQ
	bs = cR
	bt = cS
	bu = cT
	bv = cU
	aB = cV
	H = cX
	I = cW
	bw = cY
	goto k
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = v
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = af
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 60
	m.StepsLeft = b
	return
l:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	h = c6
	goto m
n:
	c8 = m.G0
	bx = c8 - 32
	m.G0 = bx
	aC = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	by = base.B2i32(da&16 == aC)
	if by == aC {
		goto aI
	}
	aD = aC
	bA = by
aJ:
	aE = aD
	ae = aD + 44
	aF = bA
	g = bx
	af = c9
	goto o
aI:
	bz = d + 8
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	aD = db
	bA = bz
	goto aJ
p:
	m.StepsLeft = b - 1
	dd = Fn6784(m, ae, 36)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = V
		k = c
		l = ad
		n = R
		o = S
		p = aE
		q = ae
		r = aF
		s = aB
		t = H
		u = I
		v = 0
		goto a
	}
	J = dd
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(J))) = 1
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bC = dg + 68
	aG = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aG + 1
	bD = J + 32
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = dh & 192
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	cD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(J+24))) = cD
	*(*int64)(unsafe.Add(a, uint32(J+16))) = cD
	bF = J + 12
	*(*int32)(unsafe.Add(a, uint32(bF))) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	ag = aG
	bG = bF
	W = bE
	goto s
t:
	if ad != 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G+12)))
	X = g + 20
	ah = 0
	z = dj
	goto u
v:
	m.StepsLeft = b - 1
	Fn7072(m, d, V, c, G, R, S, X, 0)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dl = m.G1
	if dl == bH {
		j = V
		k = c
		l = X
		n = R
		o = S
		p = ah
		q = ag
		r = z
		s = W
		t = H
		u = I
		v = bH
		goto a
	}
	goto w
x:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dn == 0 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if do&16 != 0 {
		goto aK
	}
	aH = ah
aL:
	ai = aH + 44
	aI = aH
	goto y
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aH = dp
	goto aL
z:
	m.StepsLeft = b - 1
	dr = Fn6784(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		j = ai
		k = c
		l = X
		n = R
		o = S
		p = aI
		q = ag
		r = z
		s = W
		t = H
		u = I
		v = 2
		goto a
	}
	f = dr
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	aJ = d + 8
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = du + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	cE = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = cE
	bL = 16
	*(*int64)(unsafe.Add(a, uint32(f+bL))) = cE
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bJ
	aK = f + 32
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dw = dv & 192
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dx&bL != 0 {
		goto aM
	}
	aL = 0
aN:
	aj = aL + 44
	aM = aL
	K = aJ
	aN = bK
	i = aK
	goto C
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = dy
	goto aN
D:
	m.StepsLeft = b - 1
	dA = Fn6784(m, aj, 36)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = aj
		k = c
		l = aM
		n = K
		o = aN
		p = f
		q = i
		r = z
		s = W
		t = H
		u = I
		v = 3
		goto a
	}
	e = dA
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = dD + 68
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO
	cF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = cF
	*(*int64)(unsafe.Add(a, uint32(e+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bN
	aO = e + 32
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bP = dE & 192
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bP)
	aP = bP
	L = aO
	aQ = bO
	goto G
H:
	bQ = 0
	dG = m.G1
	if dG == 2 {
		goto aO
	}
	aS = 4
	aT = bQ
	aU = 16
aP:
	dO = m.G1
	if dO == 2 {
		goto aQ
	}
	bR = bQ
aR:
	dV = m.G1
	if dV == 0 {
		goto aS
	}
	ak = aS
aT:
	dW = m.G1
	bS = 0
	if base.B2i32(dW == bS)|base.B2i32(bR == bS) != 0 {
		goto aU
	}
	bT = ak
aV:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d9 = m.G1
	if d9 == 1 {
		j = aP
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = aQ
		t = H
		u = I
		v = 4
		goto a
	}
	N = bU
	goto I
aO:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = dL
	aT = dM
	aU = dN
	goto aP
aX:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bU = 0
	goto e
aQ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bR = dU
	goto aR
aS:
	ak = aS<<12 | 0 | 26
	goto aT
aU:
	m.StepsLeft = b - 1
	dX = Fn5649(m, aT, ak, aU)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aX
	}
	bT = dX
	goto aV
aW:
	bU = bT
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = 0
	bV = N + 8
	*(*int32)(unsafe.Add(a, uint32(bV))) = 3429
	aW = bV
	goto K
L:
	bW = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	al = 25378436
	aY = 17
	bX = bW
aZ:
	ek = m.G1
	if ek == 2 {
		goto a0
	}
	bY = bW
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
	aZ = bX
a3:
	et = m.G1
	bZ = 0
	if base.B2i32(et == bZ)|base.B2i32(bY == bZ) != 0 {
		goto a4
	}
	b1 = al
a5:
	ew = m.G1
	if ew == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eG = m.G1
	if eG == 1 {
		j = N
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = aW
		t = H
		u = I
		v = 5
		goto a
	}
	am = b2
	goto M
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)))
	ei = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	al = eh
	aY = ei
	bX = ej
	goto aZ
a7:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = b0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = al
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	b2 = 0
	goto f
a0:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bY = eq
	goto a1
a2:
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = es
	goto a3
a4:
	b0 = 0
	m.StepsLeft = b - 1
	eu = Fn9555(m, aZ, al, aY, b0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto a7
	}
	b1 = eu
	goto a5
a6:
	b2 = b1
	goto f
N:
	b3 = d + 4
	eI = *(*int32)(unsafe.Add(a, uint32(b3)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+32)))
	an = b3
	ao = eJ
	goto O
P:
	m.StepsLeft = b - 1
	eL = Fn9663(m, am, ao)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = N
		k = c
		l = e
		n = K
		o = L
		p = f
		q = i
		r = z
		s = an
		t = am
		u = ao
		v = 6
		goto a
	}
	A = eL
	goto Q
R:
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b4+84))))
	if eQ&64 != 0 {
		a1 = 2
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto h
	}
	if T&3 != 0 {
		goto h
	}
	if b5&31 == 5 {
		a1 = T
		goto g
	}
h:
	if b5&8192 != 0 {
		goto a8
	}
	eR = *(*int32)(unsafe.Add(a, uint32(T+20)))
	b6 = eR
a9:
	eS = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	a1 = eS
g:
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+100)))
	ap = eU
	B = eP
	C = a1
	goto S
a8:
	b6 = T + 12
	goto a9
T:
	m.StepsLeft = b - 1
	eW = Fn7152(m, N, A, B, C, 0, d, 4, ap)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		j = N
		k = c
		l = e
		n = ap
		o = L
		p = f
		q = i
		r = z
		s = B
		t = A
		u = C
		v = 7
		goto a
	}
	O = eW
	goto U
V:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b7 = 249
	e0 = eZ&b7 | 2
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a2 = 4
	e2 = e1&b7 | a2
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(e2)
	a3 = 8
	*(*int32)(unsafe.Add(a, uint32(f+a3))) = z
	b8 = z + a2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(f+a2))) = b9
	*(*int32)(unsafe.Add(a, uint32(b9+a3))) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = f
	ca = G + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e
	if a4 == z {
		goto ba
	}
	aq = a4
bb:
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = aq
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = e
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = e3 | a5
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f | a5
	cb = e | a5
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	a6 = cb
	F = a4
	a7 = aq
	goto W
ba:
	aq = f
	goto bb
X:
	m.StepsLeft = b - 1
	e5 = Fn4013(m, 5, g)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = a6
		k = c
		l = e
		n = O
		o = F
		p = f
		q = i
		r = a7
		s = B
		t = A
		u = C
		v = 8
		goto a
	}
	y = e5
	goto Y
Z:
	a8 = 28
	cc = f + a8
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e8 + a9
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	fa = e9 | 8
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fa)
	cd = e + a8
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = fb + a9
	fc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ba = fc + a8
	fd = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = fd + a9
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bb = fe & 16
	ce = ba
	goto aa
ab:
	if bb == 0 {
		goto bc
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	fh = base.B2i32(ch != 2)
	if ch != 2 {
		Y = fh
		Z = bc
		goto b
	}
	bd = bc
bd:
	ar = bd + 4
	be = bd
	goto ac
bc:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, 4))
	fg = base.B2i32(cg == 2)
	if cg == 2 {
		bd = cf
		goto bd
	}
	Y = fg
	Z = cf
	goto b
ad:
	fj = m.G1
	if fj == 2 {
		goto be
	}
	as = 3
bf:
	fq = m.G1
	fr = m.G1
	if fr == 2 {
		goto bg
	}
	ci = 0
bh:
	if base.B2i32(fq == 0)|base.B2i32(ci == 0) != 0 {
		goto bi
	}
	ck = as
bj:
	fA = m.G1
	if fA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fL = m.G1
	if fL == 1 {
		j = ar
		k = c
		l = e
		n = O
		o = F
		p = be
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 9
		goto a
	}
	D = cm
	goto ae
be:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	as = fp
	goto bf
bl:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = cj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cl = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cl
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = as
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cl
	cm = 0
	goto i
bg:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	ci = fx
	goto bh
bi:
	cj = 0
	m.StepsLeft = b - 1
	fy = Fn4011(m, cj, as)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bl
	}
	ck = fy
	goto bj
bk:
	cm = ck
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	fN = base.B2i32(D == 0)
	if D == 0 {
		Y = fN
		Z = D
		goto b
	}
	bf = D & 3
	if bf != 0 {
		Y = bf
		Z = D
		goto b
	}
	bg = bf
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5653(m, d, D)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = bg
		k = c
		l = e
		n = O
		o = F
		p = D
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 10
		goto a
	}
	goto ai
aj:
	fR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+4)))
	at = base.B2i32(y == 0)
	U = fS
	goto ak
al:
	if at != 0 {
		au = at
		goto d
	}
	cn = y & 3
	if cn != 0 {
		au = cn
		goto d
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bh = fU & 8
	if bh != 0 {
		au = bh
		goto d
	}
	bi = bh
	goto am
an:
	m.StepsLeft = b - 1
	Fn10611(m, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		j = bi
		k = c
		l = e
		n = O
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 11
		goto a
	}
	goto ao
ap:
	co = y + 4
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	bj = co
	goto aq
ar:
	m.StepsLeft = b - 1
	fZ = Fn4031(m, U, y)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		j = bj
		k = c
		l = e
		n = O
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 12
		goto a
	}
	cp = fZ
	goto as
at:
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if f2 == 0 {
		goto c
	}
	cq = c + 4
	f3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	av = f4
	aw = cq
	aa = f3
	goto au
av:
	cr = 0
	m.StepsLeft = b - 1
	f6 = Fn6780(m, d, av, aa, 14, cr, cr)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = av
		k = c
		l = aw
		n = aa
		o = F
		p = U
		q = i
		r = y
		s = B
		t = A
		u = C
		v = 13
		goto a
	}
	P = f6
	goto aw
ax:
	cs = 4
	ct = P + cs
	bk = af + cs
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = f9
	*(*int32)(unsafe.Add(a, uint32(bk))) = P
	*(*int32)(unsafe.Add(a, uint32(P+8))) = af
	bl = *(*int32)(unsafe.Add(a, uint32(ct)))
	if bl != 0 {
		goto bm
	}
bn:
	ga = *(*int32)(unsafe.Add(a, uint32(aw)))
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = gb
	ay = ga
	bm = bl
	bn = bk
	goto ay
bm:
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = P
	goto bn
az:
	cu = 0
	m.StepsLeft = b - 1
	gd = Fn6780(m, d, ax, ay, 57, cu, cu)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = ax
		k = c
		l = ay
		n = aa
		o = F
		p = P
		q = bm
		r = bn
		s = B
		t = A
		u = C
		v = 14
		goto a
	}
	Q = gd
	goto aA
aB:
	az = G + 12
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = cv
	*(*int32)(unsafe.Add(a, uint32(az))) = Q
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = Q
	ab = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ab != 0 {
		goto bo
	}
bp:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	gh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bo = gg
	bp = gh
	aA = az
	cw = ab
	goto aC
bo:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(az))) = ab
	goto bp
aD:
	cx = 0
	m.StepsLeft = b - 1
	gj = Fn6780(m, d, bo, bp, 9, cx, cx)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		j = bo
		k = bp
		l = Q
		n = aa
		o = F
		p = aA
		q = cw
		r = bn
		s = B
		t = A
		u = C
		v = 15
		goto a
	}
	ac = gj
	goto aE
aF:
	cy = 8
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(ac+cy))) = cz
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(cz+cA))) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq
	*(*int32)(unsafe.Add(a, uint32(bq+cy))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac+cA))) = bq
	goto c
aG:
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cB = G + 12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(br+8))) = cC
	*(*int32)(unsafe.Add(a, uint32(cB))) = br
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = br
	m.G0 = g + 32
	goto aH
}
func Fn7086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cn, co, cp, cq, cr, r, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, f, u, N, ax, ay, bi, bj, bk, bl, bm, bn, cD, cE, cF int32
	var cG, cH, cI, cJ, g, cK, cL, U, x, bo, s, V, az, v, bp, cM int32
	var W, aA, cN, bq, X, Y, O, aB, br, bs, bt, bu, Z, aC, aD, aE int32
	var cO, aF, aa, cP, bv, ab, aG, ac, ad, cQ, ae, aH, bw, cR, bx, P int32
	var Q, cS, cT, cU, aI, af, ag, aJ, h, aK, i, e, cV, by, cW, cX int32
	var d, cY, cZ, bz, bA, bB, aL, c0, bC, aM, aN, aO, c1, bD, c2, bE int32
	var c3, C, c4, bF, aP, bG, ah, aQ, c, c5, bH, c6, c7, R, c8, bI int32
	var bJ, aR, c9, ai, aS, aT, da, bK, db, dc, y, dd, bL, bM, bN, aU int32
	var aj, de, bO, df, dg, dh, di, dj, aV, dk, dl, dm, ak, z, bP, dn int32
	var do, dp, dq, dr, ds, dt, al, du, dv, aW, q, dw, bQ, aX, dx, bR int32
	var dy, dz, am, dA, dB, dC, an, dD, dE, bS, dF, aY, dG, ao, aZ, dH int32
	var dI, dJ, bT, dK, a0, a1, a2, dL, dM, dN, dO, dP, dQ, a3, dR, dS int32
	var dT, bU, dU, a4, dV, ap, dW, bV, dX, dY, D, dZ, bW, bX, aq, a5 int32
	var d0, bY, d1, d2, E, d3, bZ, b0, ar, a6, d4, b1, d5, d6, F, d7 int32
	var b2, b3, b4, a7, a8, d8, b5, b6, d9, ea, G, eb, b7, b8, S, as int32
	var ec, b9, ed, ee, H, ef, ca, at, eg, cb, eh, ei, I, ej, a9, au int32
	var A, ek, cc, el, em, J, en, ba, bb, eo, cd, ep, eq, K, er, bc int32
	var bd, es, ce, et, eu, B, ev, cf, be, cg, av, ew, ch, ex, ey, L int32
	var ez, bf, bg, eA, ci, eB, eC, T, eD, bh, cj, eE, ck, eF, eG, aw int32
	var eH, cl, j, k, l, n, o, p, eI, eJ, eK, eL, eM, eN, t, eO int32
	var eP, eQ int32
	var cm int64
	_ = cQ
	w = 0
	cn = m.G1
	if cn == 2 {
		goto g
	}
	f = l0
	u = l1
	N = l2
	ax = l3
	ay = l4
	bi = w
	bj = w
	bk = w
	bl = w
	bm = w
	bn = w
h:
	cD = m.G1
	if cD == 2 {
		goto i
	}
	g = w
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	af = u
	ag = bi
	aJ = bj
	h = bk
	aK = bl
	i = bm
	e = bn
l:
	cV = m.G1
	by = 0
	if base.B2i32(cV == by)|base.B2i32(g == by) != 0 {
		goto m
	}
	d = aK
n:
	cY = m.G1
	if cY == 0 {
		goto o
	}
	aM = af
	aN = N
	aO = aJ
p:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	C = ag
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	ah = aM
	aQ = aN
	c = aO
t:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	R = C
v:
	c8 = m.G1
	if c8 == 0 {
		goto w
	}
	ai = ah
	aS = aQ
	aT = R
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	y = aT
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	aU = ai
	aj = aS
B:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	a4 = aU
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	ap = a4
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	D = y
H:
	dZ = m.G1
	if dZ == 0 {
		goto I
	}
	aq = ap
	a5 = aj
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	E = D
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
	ar = aq
	a6 = a5
N:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 7) != 0 {
		goto O
	}
	F = E
P:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	a7 = ar
	a8 = a6
R:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 8) != 0 {
		goto S
	}
	G = F
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	S = a7
	as = a8
V:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 9) != 0 {
		goto W
	}
	H = G
X:
	ef = m.G1
	if ef == 0 {
		goto Y
	}
	at = as
Z:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 10) != 0 {
		goto aa
	}
	I = H
ab:
	ej = m.G1
	if ej == 0 {
		goto ac
	}
	au = S
	A = at
ad:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 11) != 0 {
		goto ae
	}
	J = I
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
	bb = au
ah:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 12) != 0 {
		goto ai
	}
	K = J
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	bd = bb
al:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 13) != 0 {
		goto am
	}
	B = K
an:
	ev = m.G1
	if ev == 0 {
		goto ao
	}
	av = bd
ap:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 14) != 0 {
		goto aq
	}
	L = d
ar:
	ez = m.G1
	if ez == 0 {
		goto as
	}
	bg = B
at:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 15) != 0 {
		goto au
	}
	T = L
av:
	eD = m.G1
	if eD == 0 {
		goto aw
	}
	cj = bg
ax:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 16) != 0 {
		goto ay
	}
	aw = h
az:
	eH = m.G1
	if eH == 0 {
		goto aA
	}
aB:
	m.StepsLeft = b
	return
g:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 44
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = cs
	u = cC
	N = ct
	ax = cu
	ay = cv
	bi = cw
	bj = cx
	bk = cy
	bl = cA
	bm = cz
	bn = cB
	goto h
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = p
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = e
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 44
	m.StepsLeft = b
	return
i:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	g = cJ
	goto j
k:
	cL = m.G0
	U = cL - 144
	m.G0 = U
	x = *(*int32)(unsafe.Add(a, uint32(u - -64)))
	bo = 8
	s = *(*int32)(unsafe.Add(a, uint32(N+bo)))
	V = *(*int32)(unsafe.Add(a, uint32(u+60)))
	az = *(*int32)(unsafe.Add(a, uint32(V+bo)))
	v = *(*int32)(unsafe.Add(a, uint32(u+112)))
	bp = az + v<<2
	cM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(cM) <= uint32(s) {
		goto aC
	}
	bu = v - 8
	if uint32(v) < uint32(bu) {
		goto aD
	}
	Z = bu
aE:
	aC = v
	aD = bp - 4
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aC) <= uint32(Z) {
		aF = Z
		goto c
	}
	aE = aC - 1
	cO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(s) < uint32(cO) {
		aC = aE
		aD = aD - 4
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(u+112))) = aE
	P = Z
	Q = x + aE
b:
	cS = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cT&16 != 0 {
		goto aG
	}
	aI = 0
aH:
	af = aI + 44
	ag = P
	aJ = aI
	h = Q
	aK = s
	i = cS
	e = U
	goto l
c:
	aa = U + 136
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	bv = *(*int32)(unsafe.Add(a, uint32(V+8)))
	ab = 0
	aG = cP - 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(uint32(aG-ab)>>1) + ab
	ad = *(*int32)(unsafe.Add(a, uint32(bv+ac<<2)))
	if s == ad {
		goto aJ
	}
	cQ = base.B2i32(uint32(ad) < uint32(s))
	if uint32(ad) < uint32(s) {
		goto aK
	}
	ae = ab
aL:
	if uint32(ad) < uint32(s) {
		goto aM
	}
	aH = ac - 1
aN:
	if uint32(ae) <= uint32(aH) {
		ab = ae
		aG = aH
		goto aI
	}
	bw = ae - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + x
	cR = *(*int32)(unsafe.Add(a, uint32(bv+bw<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = s - cR
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+136))
	*(*int32)(unsafe.Add(a, uint32(u+112))) = bx - x
	P = aF
	Q = bx
	goto b
aC:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = v + 1
	if uint32(aA) < uint32(W) {
		goto aP
	}
aQ:
	P = W
	Q = x + v
	goto b
aR:
	bq = v + 9
	if uint32(bq) < uint32(W) {
		goto aS
	}
	X = W
aT:
	if uint32(X) <= uint32(aA) {
		aF = X
		goto c
	}
	Y = X - 1
	O = v
	aB = az + v<<2 + 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(s) < uint32(br) {
		goto aV
	}
	if s == br {
		goto aW
	}
	bt = O + 1
	if Y != bt {
		O = bt
		aB = aB + 4
		goto aU
	}
	aF = Y
	goto c
aP:
	cN = *(*int32)(unsafe.Add(a, uint32(aA<<2+az)))
	if uint32(cN) <= uint32(s) {
		goto aR
	}
	goto aQ
aS:
	X = bq
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(u+112))) = O
	P = Y
	Q = x + O
	goto b
aW:
	bs = O + 1
	*(*int32)(unsafe.Add(a, uint32(u+112))) = bs
	P = Y
	Q = x + bs
	goto b
aD:
	Z = 0
	goto aE
aJ:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = x + ac
	goto aO
aK:
	ae = ac + 1
	goto aL
aM:
	aH = aG
	goto aN
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aI = cU
	goto aH
m:
	m.StepsLeft = b - 1
	cW = Fn6784(m, af, 36)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = af
		k = N
		l = ag
		n = aJ
		o = aK
		p = 0
		goto a
	}
	d = cW
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bz = cZ + 68
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB
	cm = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = cm
	*(*int64)(unsafe.Add(a, uint32(d+16))) = cm
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bA
	aL = d + 32
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bC = c0 & 192
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bC)
	aM = bC
	aN = bB
	aO = aL
	goto p
q:
	bD = 0
	m.StepsLeft = b - 1
	c2 = Fn6780(m, f, h, i, 18, bD, bD)
	a = m.M
	b = m.StepsLeft
	bE = 1
	c3 = m.G1
	if c3 == bE {
		j = aM
		k = aN
		l = ag
		n = aO
		o = d
		p = bE
		goto a
	}
	C = c2
	goto r
s:
	bF = C + 8
	aP = ax + 12
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = d
	ah = e + 128
	aQ = bF
	c = aP
	goto t
u:
	bH = 1
	m.StepsLeft = b - 1
	c6 = Fn6783(m, f, h, i, 21, bH, ah)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bH {
		j = ah
		k = aQ
		l = C
		n = c
		o = d
		p = 2
		goto a
	}
	R = c6
	goto v
w:
	bI = R + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = R
	aR = d + 28
	c9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 3
	ai = e + 112
	aS = bI
	aT = aR
	goto x
y:
	bK = 1
	m.StepsLeft = b - 1
	db = Fn6783(m, f, h, i, 16, bK, ai)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bK {
		j = ai
		k = aS
		l = aT
		n = c
		o = d
		p = 3
		goto a
	}
	y = db
	goto z
A:
	bL = y + 8
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	bN = bM + 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = y
	aU = bN
	aj = bL
	goto B
C:
	bO = 0
	df = m.G1
	if df == 2 {
		goto aX
	}
	ak = 25256736
	z = 30
	bP = bO
aY:
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	al = bO
a0:
	du = m.G1
	if du == 0 {
		goto a1
	}
	q = bP
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
	aX = ak
a4:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(al == bR) != 0 {
		goto a5
	}
a6:
	dz = m.G1
	if dz == 0 {
		goto a7
	}
	am = aX
e:
	dA = m.G1
	if dA == 0 {
		goto a8
	}
	an = am
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(al == 1) != 0 {
		goto ba
	}
	aY = an
bb:
	dG = m.G1
	if dG == 0 {
		goto bc
	}
	ao = aY
	aZ = z
bd:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(al == 2) != 0 {
		goto be
	}
	bT = ao
bf:
	dK = m.G1
	if dK == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dU = m.G1
	if dU == 1 {
		j = aU
		k = aj
		l = y
		n = c
		o = d
		p = 4
		goto a
	}
	a4 = bU
	goto D
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aV)))
	dl = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ak = dk
	z = dm
	bP = dl
	goto aY
d:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a2
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = q
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bU = 0
	goto f
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	al = dt
	goto a0
a1:
	dv = m.G0
	aW = dv - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 1610612736
	q = aW
	goto a2
a3:
	if ak != 0 {
		am = ak
		goto e
	}
	bQ = 25404709
	if z == 0 {
		am = bQ
		goto e
	}
	aX = bQ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5119(m, 25299445, 755, 25209531, 25342892)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		a0 = aX
		a1 = z
		a2 = 0
		goto d
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = z
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dB
	dC = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+30)) = uint16(dC)
	an = q + 4
	goto a9
ba:
	m.StepsLeft = b - 1
	dE = Fn9528(m, an)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dF = m.G1
	if dF == bS {
		a0 = an
		a1 = z
		a2 = bS
		goto d
	}
	aY = dE
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aY
	ao = q + 4
	aZ = q + 30
	goto bd
be:
	m.StepsLeft = b - 1
	dI = Fn9502(m, 28512176, ao, aZ)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a0 = ao
		a1 = aZ
		a2 = 2
		goto d
	}
	bT = dI
	goto bf
bg:
	m.G0 = q + 32
	bU = bT
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = a4
	ap = e + 96
	goto F
G:
	bV = 1
	m.StepsLeft = b - 1
	dX = Fn6783(m, f, h, i, 7, bV, ap)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bV {
		j = ap
		k = aj
		l = y
		n = c
		o = d
		p = 5
		goto a
	}
	D = dX
	goto H
I:
	bW = D + 8
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(bX+4))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 7
	aq = e + 80
	a5 = bW
	goto J
K:
	bY = 1
	m.StepsLeft = b - 1
	d1 = Fn6783(m, f, h, i, 59, bY, aq)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bY {
		j = aq
		k = a5
		l = D
		n = c
		o = d
		p = 6
		goto a
	}
	E = d1
	goto L
M:
	bZ = E + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(b0+4))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 11
	ar = e - -64
	a6 = bZ
	goto N
O:
	b1 = 1
	m.StepsLeft = b - 1
	d5 = Fn6783(m, f, h, i, 59, b1, ar)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == b1 {
		j = ar
		k = a6
		l = E
		n = c
		o = d
		p = 7
		goto a
	}
	F = d5
	goto P
Q:
	b2 = F + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	b4 = b3 + 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = F
	a7 = b4
	a8 = b2
	goto R
S:
	b5 = 0
	b6 = 1
	m.StepsLeft = b - 1
	d9 = Fn6847(m, f, h, i, 173, 7, b5, b6, b5)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == b6 {
		j = a7
		k = a8
		l = F
		n = c
		o = d
		p = 8
		goto a
	}
	G = d9
	goto T
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b7
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = G
	b8 = ay << 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = b8 + 5
	S = b8
	as = e + 48
	goto V
W:
	b9 = 1
	m.StepsLeft = b - 1
	ed = Fn6783(m, f, h, i, 60, b9, as)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == b9 {
		j = S
		k = as
		l = G
		n = c
		o = d
		p = 9
		goto a
	}
	H = ed
	goto X
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	at = e + 32
	goto Z
aa:
	cb = 1
	m.StepsLeft = b - 1
	eh = Fn6783(m, f, h, i, 7, cb, at)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == cb {
		j = S
		k = at
		l = H
		n = c
		o = d
		p = 10
		goto a
	}
	I = eh
	goto ab
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S + 9
	au = e + 16
	A = a9
	goto ad
ae:
	cc = 1
	m.StepsLeft = b - 1
	el = Fn6783(m, f, h, i, 60, cc, au)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == cc {
		j = au
		k = A
		l = I
		n = c
		o = d
		p = 11
		goto a
	}
	J = el
	goto af
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = J
	bb = ba
	goto ah
ai:
	cd = 0
	m.StepsLeft = b - 1
	ep = Fn6780(m, f, h, i, 9, cd, cd)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		j = bb
		k = A
		l = J
		n = c
		o = d
		p = 12
		goto a
	}
	K = ep
	goto aj
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = K
	bd = bc
	goto al
am:
	ce = 0
	m.StepsLeft = b - 1
	et = Fn6780(m, f, h, i, 9, ce, ce)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		j = bd
		k = A
		l = K
		n = c
		o = d
		p = 13
		goto a
	}
	B = et
	goto an
ao:
	cf = 8
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B+cf))) = be
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(be+cg))) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d+cf))) = B
	*(*int32)(unsafe.Add(a, uint32(B+cg))) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	av = be
	goto ap
aq:
	ch = 1
	m.StepsLeft = b - 1
	ex = Fn6783(m, f, h, i, 60, ch, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == ch {
		j = av
		k = A
		l = B
		n = c
		o = d
		p = 14
		goto a
	}
	L = ex
	goto ar
as:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = L
	bg = bf
	goto at
au:
	ci = 0
	m.StepsLeft = b - 1
	eB = Fn6780(m, f, h, i, 9, ci, ci)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = av
		k = A
		l = bg
		n = c
		o = L
		p = 15
		goto a
	}
	T = eB
	goto av
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = T
	cj = bh
	goto ax
ay:
	ck = 0
	m.StepsLeft = b - 1
	eF = Fn6780(m, f, h, i, 9, ck, ck)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		j = av
		k = A
		l = cj
		n = c
		o = T
		p = 16
		goto a
	}
	aw = eF
	goto az
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = cl
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = aw
	m.G0 = e + 144
	goto aB
}
func Fn7155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, a1, a2, a3, a4, a5, U, a6, a7, a8, c, d, ar, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, k, bh, bi, bj, n, bk, as, bl, at, bm int32
	var bn, V, bo, o, bp, bq, au, H, br, bs, av, bt, W, bu, bv, bw int32
	var aw, bx, p, by, ax, bz, bA, bB, X, bC, q, bD, bE, ay, I, bF int32
	var bG, bH, Y, bI, bJ, bK, az, bL, r, bM, aA, bN, bO, bP, Z, bQ int32
	var s, bR, bS, aB, J, bT, bU, bV, aa, bW, bX, bY, aC, bZ, t, b0 int32
	var aD, b1, b2, b3, ab, b4, u, b5, b6, aE, K, b7, b8, b9, ac, ca int32
	var cb, cc, aF, cd, v, ce, aG, cf, cg, ch, ad, ci, w, cj, ck, aH int32
	var L, cl, cm, cn, ae, co, cp, cq, aI, cr, x, cs, aJ, ct, cu, cv int32
	var af, cw, y, cx, cy, aK, N, cz, cA, cB, ag, cC, cD, cE, aL, cF int32
	var z, cG, aM, cH, cI, cJ, ah, cK, A, cL, cM, aN, O, cN, cO, cP int32
	var ai, cQ, cR, cS, aO, cT, B, cU, aP, cV, cW, cX, aj, cY, C, cZ int32
	var c0, aQ, P, c1, c2, c3, ak, c4, c5, c6, aR, c7, D, c8, aS, c9 int32
	var aT, da, db, al, dc, E, dd, de, aU, Q, df, dg, dh, am, di, dj int32
	var dk, aV, dl, F, dm, aW, dn, do, dp, an, dq, G, dr, ds, aX, l int32
	var dt, du, dv, j, dw, aY, dx, dy, dz, dA, aZ, ao, dB, R, S, dC int32
	var dD, T, dE, dF, dG, a0, dH, f, g, h, i, dI, dJ, dK, dL, dM int32
	var dN, ap, dO, dP, dQ int32
	var dR, dS int64
	aq = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	c = l0
	d = l1
	ar = aq
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	e = aq
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	k = ar
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	n = k
t:
	bk = m.G1
	if n != 0 {
		goto u
	}
	as = 1
v:
	if as != 0 {
		goto w
	}
	o = n
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	H = o
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	W = H
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = W
D:
	by = m.G1
	if p != 0 {
		goto E
	}
	ax = 1
F:
	if ax != 0 {
		goto G
	}
	q = p
H:
	bD = m.G1
	if bD == 0 {
		goto I
	}
	I = q
J:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	Y = I
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	r = Y
N:
	bM = m.G1
	if r != 0 {
		goto O
	}
	aA = 1
P:
	if aA != 0 {
		goto Q
	}
	s = r
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	J = s
T:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	aa = J
V:
	bW = m.G1
	if bW == 0 {
		goto W
	}
	t = aa
X:
	b0 = m.G1
	if t != 0 {
		goto Y
	}
	aD = 1
Z:
	if aD != 0 {
		goto aa
	}
	u = t
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	K = u
ad:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
	ac = K
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	v = ac
ah:
	ce = m.G1
	if v != 0 {
		goto ai
	}
	aG = 1
aj:
	if aG != 0 {
		goto ak
	}
	w = v
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	L = w
an:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
	ae = L
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	x = ae
ar:
	cs = m.G1
	if x != 0 {
		goto as
	}
	aJ = 1
at:
	if aJ != 0 {
		goto au
	}
	y = x
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	N = y
ax:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 11) != 0 {
		goto ay
	}
	ag = N
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	z = ag
aB:
	cG = m.G1
	if z != 0 {
		goto aC
	}
	aM = 1
aD:
	if aM != 0 {
		goto aE
	}
	A = z
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	O = A
aH:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 13) != 0 {
		goto aI
	}
	ai = O
aJ:
	cQ = m.G1
	if cQ == 0 {
		goto aK
	}
	B = ai
aL:
	cU = m.G1
	if B != 0 {
		goto aM
	}
	aP = 1
aN:
	if aP != 0 {
		goto aO
	}
	C = B
aP:
	cZ = m.G1
	if cZ == 0 {
		goto aQ
	}
	P = C
aR:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 15) != 0 {
		goto aS
	}
	ak = P
aT:
	c4 = m.G1
	if c4 == 0 {
		goto aU
	}
	D = ak
aV:
	c8 = m.G1
	if D != 0 {
		goto aW
	}
	aS = 1
aX:
	if aS != 0 {
		goto aY
	}
	E = D
aZ:
	dd = m.G1
	if dd == 0 {
		goto a0
	}
	Q = E
a1:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 17) != 0 {
		goto a2
	}
	am = Q
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	F = am
a5:
	dm = m.G1
	if F != 0 {
		goto a6
	}
	aW = 1
a7:
	if aW != 0 {
		goto a8
	}
	G = F
a9:
	dr = m.G1
	if dr == 0 {
		goto ba
	}
	l = G
bb:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 19) != 0 {
		goto bc
	}
	j = d
bd:
	dw = m.G1
	if dw != 0 {
		goto be
	}
	if j == 2 {
		goto c
	}
	aY = base.B2i32(j&1 == 0)
bf:
	dx = m.G1
	if aY|dx != 0 {
		goto bg
	}
	ao = j >> 1
bh:
	dB = m.G1
	if dB == 0 {
		goto bi
	}
	R = ao
	S = l
b:
	dC = m.G1
	if dC == 0 {
		goto bj
	}
	T = c
bk:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 21) != 0 {
		goto bl
	}
bm:
	dG = m.G1
	if dG == 0 {
		goto bn
	}
	a0 = T
bo:
	dH = m.G1
	if dH == 0 {
		goto bp
	}
c:
	m.StepsLeft = b
	return
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = a6
	d = a8
	ar = a7
	goto n
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = f
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = h
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	m.StepsLeft = b
	return
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto p
q:
	switch d {
	case 0:
		goto bq
	default:
	case 2:
		goto br
	case 6:
		a0 = c
		goto bo
	}
	k = base.B2i32(d == 0)
	goto r
bq:
	*(*int64)(unsafe.Add(a, uint32(c))) = 192
	m.StepsLeft = b
	return
br:
	dR = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dR
	m.StepsLeft = b
	return
s:
	if k != 0 {
		R = d
		S = k
		goto b
	}
	if d&3 != 0 {
		R = d
		S = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi&31 != 8 {
		R = d
		S = k
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(c))) = dS
	bj = *(*int32)(unsafe.Add(a, _consts[64]))
	n = bj
	goto t
u:
	as = bk
	goto v
w:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(e == at) != 0 {
		goto bs
	}
	V = n
bt:
	bo = m.G1
	if bo == 0 {
		goto bu
	}
bv:
	o = V
	goto x
bs:
	m.StepsLeft = b - 1
	bm = Fn9997(m, 25273418, 18)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = c
		g = d
		h = n
		i = 0
		goto a
	}
	V = bm
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[64])) = V
	goto bv
y:
	if o&1 != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	bq = Fn10005(m, o)
	a = m.M
	b = m.StepsLeft
	au = bq
bx:
	H = au
	goto z
bw:
	au = o<<8 | 14
	goto bx
A:
	m.StepsLeft = b - 1
	bs = Fn6021(m, d, H)
	a = m.M
	b = m.StepsLeft
	av = 1
	bt = m.G1
	if bt == av {
		f = c
		g = d
		h = H
		i = av
		goto a
	}
	W = bs
	goto B
C:
	switch W {
	case 0:
		goto by
	default:
	case 6:
		goto bz
	}
bA:
	bx = *(*int32)(unsafe.Add(a, _consts[65]))
	p = bx
	goto D
d:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aw)
	goto bA
by:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aw = bw & -2
	goto d
bz:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aw = bv | 1
	goto d
E:
	ax = by
	goto F
G:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto bB
	}
	X = p
bC:
	bC = m.G1
	if bC == 0 {
		goto bD
	}
bE:
	q = X
	goto H
bB:
	m.StepsLeft = b - 1
	bA = Fn9997(m, 25231133, 21)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = c
		g = d
		h = p
		i = 2
		goto a
	}
	X = bA
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[65])) = X
	goto bE
I:
	if q&1 != 0 {
		goto bF
	}
	m.StepsLeft = b - 1
	bE = Fn10005(m, q)
	a = m.M
	b = m.StepsLeft
	ay = bE
bG:
	I = ay
	goto J
bF:
	ay = q<<8 | 14
	goto bG
K:
	m.StepsLeft = b - 1
	bG = Fn6021(m, d, I)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		f = c
		g = d
		h = I
		i = 3
		goto a
	}
	Y = bG
	goto L
M:
	switch Y {
	case 0:
		goto bH
	default:
	case 6:
		goto bI
	}
bJ:
	bL = *(*int32)(unsafe.Add(a, _consts[66]))
	r = bL
	goto N
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	goto bJ
bH:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	az = bK & -3
	goto e
bI:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	az = bJ | 2
	goto e
O:
	aA = bM
	goto P
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto bK
	}
	Z = r
bL:
	bQ = m.G1
	if bQ == 0 {
		goto bM
	}
bN:
	s = Z
	goto R
bK:
	m.StepsLeft = b - 1
	bO = Fn9997(m, 25231111, 21)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = c
		g = d
		h = r
		i = 4
		goto a
	}
	Z = bO
	goto bL
bM:
	*(*int32)(unsafe.Add(a, _consts[66])) = Z
	goto bN
S:
	if s&1 != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	bS = Fn10005(m, s)
	a = m.M
	b = m.StepsLeft
	aB = bS
bP:
	J = aB
	goto T
bO:
	aB = s<<8 | 14
	goto bP
U:
	m.StepsLeft = b - 1
	bU = Fn6021(m, d, J)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = c
		g = d
		h = J
		i = 5
		goto a
	}
	aa = bU
	goto V
W:
	switch aa {
	case 0:
		goto bQ
	default:
	case 6:
		goto bR
	}
bS:
	bZ = *(*int32)(unsafe.Add(a, _consts[67]))
	t = bZ
	goto X
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aC)
	goto bS
bQ:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aC = bY & -5
	goto f
bR:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aC = bX | 4
	goto f
Y:
	aD = b0
	goto Z
aa:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 6) != 0 {
		goto bT
	}
	ab = t
bU:
	b4 = m.G1
	if b4 == 0 {
		goto bV
	}
bW:
	u = ab
	goto ab
bT:
	m.StepsLeft = b - 1
	b2 = Fn9997(m, 25230150, 23)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = c
		g = d
		h = t
		i = 6
		goto a
	}
	ab = b2
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[67])) = ab
	goto bW
ac:
	if u&1 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	b6 = Fn10005(m, u)
	a = m.M
	b = m.StepsLeft
	aE = b6
bY:
	K = aE
	goto ad
bX:
	aE = u<<8 | 14
	goto bY
ae:
	m.StepsLeft = b - 1
	b8 = Fn6021(m, d, K)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		f = c
		g = d
		h = K
		i = 7
		goto a
	}
	ac = b8
	goto af
ag:
	switch ac {
	case 0:
		goto bZ
	default:
	case 6:
		goto b0
	}
b1:
	cd = *(*int32)(unsafe.Add(a, _consts[68]))
	v = cd
	goto ah
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aF)
	goto b1
bZ:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aF = cc & -9
	goto g
b0:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aF = cb | 8
	goto g
ai:
	aG = ce
	goto aj
ak:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 8) != 0 {
		goto b2
	}
	ad = v
b3:
	ci = m.G1
	if ci == 0 {
		goto b4
	}
b5:
	w = ad
	goto al
b2:
	m.StepsLeft = b - 1
	cg = Fn9997(m, 25232460, 20)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = c
		g = d
		h = v
		i = 8
		goto a
	}
	ad = cg
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[68])) = ad
	goto b5
am:
	if w&1 != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	ck = Fn10005(m, w)
	a = m.M
	b = m.StepsLeft
	aH = ck
b7:
	L = aH
	goto an
b6:
	aH = w<<8 | 14
	goto b7
ao:
	m.StepsLeft = b - 1
	cm = Fn6021(m, d, L)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = c
		g = d
		h = L
		i = 9
		goto a
	}
	ae = cm
	goto ap
aq:
	switch ae {
	case 0:
		goto b8
	default:
	case 6:
		goto b9
	}
ca:
	cr = *(*int32)(unsafe.Add(a, _consts[69]))
	x = cr
	goto ar
h:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aI)
	goto ca
b8:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aI = cq & -17
	goto h
b9:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aI = cp | 16
	goto h
as:
	aJ = cs
	goto at
au:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 10) != 0 {
		goto cb
	}
	af = x
cc:
	cw = m.G1
	if cw == 0 {
		goto cd
	}
ce:
	y = af
	goto av
cb:
	m.StepsLeft = b - 1
	cu = Fn9997(m, 25232435, 24)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = d
		h = x
		i = 10
		goto a
	}
	af = cu
	goto cc
cd:
	*(*int32)(unsafe.Add(a, _consts[69])) = af
	goto ce
aw:
	if y&1 != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	cy = Fn10005(m, y)
	a = m.M
	b = m.StepsLeft
	aK = cy
cg:
	N = aK
	goto ax
cf:
	aK = y<<8 | 14
	goto cg
ay:
	m.StepsLeft = b - 1
	cA = Fn6021(m, d, N)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = d
		h = N
		i = 11
		goto a
	}
	ag = cA
	goto az
aA:
	switch ag {
	case 0:
		goto ch
	default:
	case 6:
		goto ci
	}
cj:
	cF = *(*int32)(unsafe.Add(a, _consts[70]))
	z = cF
	goto aB
i:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	goto cj
ch:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aL = cE & -33
	goto i
ci:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aL = cD | 32
	goto i
aC:
	aM = cG
	goto aD
aE:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
	ah = z
cl:
	cK = m.G1
	if cK == 0 {
		goto cm
	}
cn:
	A = ah
	goto aF
ck:
	m.StepsLeft = b - 1
	cI = Fn9997(m, 25241202, 21)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = d
		h = z
		i = 12
		goto a
	}
	ah = cI
	goto cl
cm:
	*(*int32)(unsafe.Add(a, _consts[70])) = ah
	goto cn
aG:
	if A&1 != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	cM = Fn10005(m, A)
	a = m.M
	b = m.StepsLeft
	aN = cM
cp:
	O = aN
	goto aH
co:
	aN = A<<8 | 14
	goto cp
aI:
	m.StepsLeft = b - 1
	cO = Fn6021(m, d, O)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = d
		h = O
		i = 13
		goto a
	}
	ai = cO
	goto aJ
aK:
	switch ai {
	case 0:
		goto cq
	default:
	case 6:
		goto cr
	}
cs:
	cT = *(*int32)(unsafe.Add(a, _consts[71]))
	B = cT
	goto aL
j:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aO)
	goto cs
cq:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aO = cS & -193
	goto j
cr:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aO = cR&-193 | 64
	goto j
aM:
	aP = cU
	goto aN
aO:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 14) != 0 {
		goto ct
	}
	aj = B
cu:
	cY = m.G1
	if cY == 0 {
		goto cv
	}
cw:
	C = aj
	goto aP
ct:
	m.StepsLeft = b - 1
	cW = Fn9997(m, 25241136, 27)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = c
		g = d
		h = B
		i = 14
		goto a
	}
	aj = cW
	goto cu
cv:
	*(*int32)(unsafe.Add(a, _consts[71])) = aj
	goto cw
aQ:
	if C&1 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	c0 = Fn10005(m, C)
	a = m.M
	b = m.StepsLeft
	aQ = c0
cy:
	P = aQ
	goto aR
cx:
	aQ = C<<8 | 14
	goto cy
aS:
	m.StepsLeft = b - 1
	c2 = Fn6021(m, d, P)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = d
		h = P
		i = 15
		goto a
	}
	ak = c2
	goto aT
aU:
	switch ak {
	case 0:
		goto cz
	default:
	case 6:
		goto cA
	}
cB:
	c7 = *(*int32)(unsafe.Add(a, _consts[72]))
	D = c7
	goto aV
k:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aR)
	goto cB
cz:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = c6 & -257
	goto k
cA:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aR = c5 | 256
	goto k
aW:
	aS = c8
	goto aX
aY:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 16) != 0 {
		goto cC
	}
	al = D
cD:
	dc = m.G1
	if dc == 0 {
		goto cE
	}
cF:
	E = al
	goto aZ
cC:
	aT = 16
	m.StepsLeft = b - 1
	da = Fn9997(m, 25291743, aT)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = c
		g = d
		h = D
		i = aT
		goto a
	}
	al = da
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[72])) = al
	goto cF
a0:
	if E&1 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	de = Fn10005(m, E)
	a = m.M
	b = m.StepsLeft
	aU = de
cH:
	Q = aU
	goto a1
cG:
	aU = E<<8 | 14
	goto cH
a2:
	m.StepsLeft = b - 1
	dg = Fn6021(m, d, Q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = c
		g = d
		h = Q
		i = 17
		goto a
	}
	am = dg
	goto a3
a4:
	switch am {
	case 0:
		goto cI
	default:
	case 6:
		goto cJ
	}
cK:
	dl = *(*int32)(unsafe.Add(a, _consts[73]))
	F = dl
	goto a5
l:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aV)
	goto cK
cI:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = dk & -513
	goto l
cJ:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	aV = dj | 512
	goto l
a6:
	aW = dm
	goto a7
a8:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 18) != 0 {
		goto cL
	}
	an = F
cM:
	dq = m.G1
	if dq == 0 {
		goto cN
	}
cO:
	G = an
	goto a9
cL:
	m.StepsLeft = b - 1
	do = Fn9997(m, 25240551, 11)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = c
		g = d
		h = F
		i = 18
		goto a
	}
	an = do
	goto cM
cN:
	*(*int32)(unsafe.Add(a, _consts[73])) = an
	goto cO
ba:
	if G&1 != 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	ds = Fn10005(m, G)
	a = m.M
	b = m.StepsLeft
	aX = ds
cQ:
	l = aX
	goto bb
cP:
	aX = G<<8 | 14
	goto cQ
bc:
	m.StepsLeft = b - 1
	du = Fn6021(m, d, l)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = d
		h = l
		i = 19
		goto a
	}
	j = du
	goto bd
be:
	aY = l
	goto bf
bg:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 20) != 0 {
		goto cR
	}
	aZ = j
cS:
	ao = aZ
	goto bh
cR:
	m.StepsLeft = b - 1
	dz = Fn7454(m, j)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		f = c
		g = j
		h = l
		i = 20
		goto a
	}
	aZ = dz
	goto cS
bi:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ao
	m.StepsLeft = b
	return
bj:
	dD = *(*int32)(unsafe.Add(a, _consts[20]))
	T = dD
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25239994, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = T
		g = R
		h = S
		i = 21
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 4294967297
	goto c
}
func Fn7586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ea, eb, ec, ed, ee, E, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, K, L, cp, aL, bw, cq, q, r, z, s, t, u, er int32
	var es, et, eu, ev, ew, ex, c, ey, ez, cr, aM, O, eA, cs, ct, cu int32
	var bx, eB, cv, eC, eD, eE, eF, eG, eH, eI, aN, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, cw, eR, eS, cx, eT, eU, eV, eW, eX, eY, cy, eZ, e0 int32
	var e1, e2, e3, cz, e4, cA, A, aO, e5, cB, by, W, e6, bz, aP, e7 int32
	var cC, cD, e8, cE, aQ, aR, e9, aS, fa, fb, cF, fc, bA, fd, v, an int32
	var fe, aT, ff, aU, fg, cG, fh, fi, bB, fj, B, cH, fk, aV, ac, fl int32
	var cI, cJ, cK, bC, fm, fn, fo, cL, aW, P, fp, bD, fq, cM, cN, aX int32
	var fr, cO, cP, cQ, bE, bF, fs, ft, fu, cR, ao, C, fv, cS, fw, ap int32
	var cT, fx, fy, fz, bG, fA, I, fB, fC, cU, cV, cW, bH, fD, fE, fF int32
	var fG, fH, fI, cX, fJ, fK, aY, bI, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var cY, fT, fU, cZ, fV, fW, fX, fY, fZ, f0, f1, c0, f2, f3, f4, c1 int32
	var f5, c2, c3, x, f6, c4, f7, c5, c6, c7, bJ, f8, f9, ga, gb, gc int32
	var gd, c8, ge, gf, aZ, bK, gg, gh, gi, gj, gk, gl, gm, gn, c9, gp int32
	var gq, da, gr, gs, gt, gu, gv, gw, gx, db, gy, gz, gA, dc, gB, a0 int32
	var gC, dd, de, Q, R, gD, ad, gE, gF, gG, gH, gI, aq, gJ, gK, gL int32
	var gM, gN, df, dg, dh, bL, a1, gO, gP, gQ, gR, gS, gT, gU, a2, gV int32
	var gW, di, gX, gY, ar, a3, a4, gZ, dj, g0, dk, g1, g2, bM, g3, a5 int32
	var g4, dl, a6, g5, g6, dm, g7, as, g8, dn, do, bN, bO, g9, ha, hb int32
	var dp, hc, dq, hd, bP, bQ, bR, bS, he, hf, hg, hh, hi, hj, at, hk int32
	var hl, hm, dr, hn, ae, au, a7, a8, ho, hp, hq, S, hr, hs, ht, bT int32
	var hu, a9, bU, hv, hw, hx, ds, hy, hz, hA, dt, av, bV, bW, du, dv int32
	var dw, bX, ba, bY, hB, hC, bb, bc, hD, hE, hF, dx, bZ, b0, b1, b2 int32
	var hG, hH, bd, hI, hJ, hK, F, Y, aw, T, U, hL, af, hM, hN, hO int32
	var hP, hQ, ax, hR, hS, hT, hU, hV, dy, dz, dA, b3, be, hW, hX, hY int32
	var hZ, h0, h1, h2, bf, h3, h4, dB, h5, h6, ay, bg, bh, h7, dC, h8 int32
	var dD, h9, ia, b4, ib, bi, ic, dE, bj, id, ie, dF, ig, az, ih, dG int32
	var dH, b5, b6, ii, ij, ik, dI, il, dJ, im, b7, b8, b9, ca, in, io int32
	var ip, iq, ir, is, aA, it, iu, iv, dK, iw, y, ix, iy, iz, cb, iA int32
	var iB, bk, dL, Z, cc, iC, iD, iE, bl, iF, iG, iH, aB, iI, iJ, iK int32
	var bm, iL, dM, dN, cd, ce, iM, iN, dO, iO, iP, w, iQ, J, N, aC int32
	var aD, ag, bn, aE, aF, ah, iR, dP, dQ, dR, iS, cf, iT, cg, ch, iU int32
	var iV, iW, D, iX, dS, dT, ci, bo, iY, iZ, aG, i0, cj, dU, dV, dW int32
	var i1, X, bp, V, ck, i2, i3, i4, aH, i5, i6, i7, cl, i8, dX, dY int32
	var ai, aa, bq, aj, i9, br, ja, jb, bs, jc, jd, je, jf, dZ, d0, d1 int32
	var d2, ab, ak, d3, aI, cm, d4, jg, jh, d5, ji, d6, jj, bt, cn, jk int32
	var jl, jm, aJ, jn, jo, jp, co, jq, jr, bu, al, am, js, jt, ju, jv int32
	var jw, d7, d8, bv, d9, aK, jx, d, e, f, g, h, i, j, k, l int32
	var n, o, p, jy, jz, jA, jB, jC, jD, G, jE, jF, jG int32
	H = 0
	ea = m.G1
	if ea == 2 {
		goto r
	}
	K = l0
	L = l1
	cp = H
	aL = H
	bw = H
	cq = H
	q = H
	r = H
	z = H
	s = H
	t = H
	u = H
s:
	er = m.G1
	if er == 2 {
		goto t
	}
	c = H
u:
	ey = m.G1
	if ey == 0 {
		goto v
	}
	aM = cp
	O = cq
w:
	eA = m.G1
	if eA == 0 {
		goto x
	}
	bx = aM
y:
	eB = m.G1
	cv = 0
	if base.B2i32(eB == cv)|base.B2i32(c == cv) != 0 {
		goto z
	}
	cA = L
A:
	A = cA
	aO = bx
f:
	e5 = m.G1
	if e5 == 0 {
		goto B
	}
	by = aO
	W = bw
C:
	e6 = m.G1
	if e6 == 0 {
		goto D
	}
	aQ = by
	aR = aL
E:
	e9 = m.G1
	if e9 == 0 {
		goto F
	}
	aS = A
G:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	bA = aR
I:
	fd = m.G1
	if fd == 0 {
		aK = bA
		goto c
	}
	v = aS
	an = bA
J:
	fe = m.G1
	if fe != 0 {
		goto K
	}
	aT = base.B2i32(an == 0)
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	aU = K
N:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	bB = an
P:
	fj = m.G1
	if fj == 0 {
		aK = bB
		goto c
	}
	B = aU
	cH = bB
Q:
	fk = m.G1
	if fk == 0 {
		goto R
	}
	aV = aT
	ac = cH
S:
	fl = m.G1
	if fl == 0 {
		goto T
	}
	bC = aV
U:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
	cL = ac
W:
	aW = bC
	P = cL
g:
	fp = m.G1
	if fp != 0 {
		goto X
	}
	bD = base.B2i32(W == 0)
Y:
	fq = m.G1
	if fq == 0 {
		goto Z
	}
	bE = bD
	bF = W
aa:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	cR = bF
ac:
	ao = bE
	C = cR
d:
	fv = m.G1
	cS = 1
	fw = m.G1
	if fw != 0 {
		goto ad
	}
	ap = base.B2i32(P&cS == 0)
ae:
	if ap != 0 {
		goto af
	}
	cT = cS
ag:
	if cT != 0 {
		goto ah
	}
	I = P
ai:
	fB = m.G1
	if fB == 0 {
		goto aj
	}
	bH = ap
ak:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	c2 = I
am:
	c3 = bH
	x = c2
an:
	f6 = m.G1
	if f6 == 0 {
		goto ao
	}
	bJ = c3
ap:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(c == 7) != 0 {
		goto aq
	}
	a0 = bJ
ar:
	gC = m.G1
	if gC == 0 {
		goto as
	}
	de = a0
at:
	Q = de
	R = x
b:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	ae = R
av:
	au = B
	a7 = Q
	a8 = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 9) != 0 {
		goto aw
	}
	S = au
ax:
	hr = m.G1
	if hr == 0 {
		goto ay
	}
	a9 = a7
	bU = a8
az:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(c == 10) != 0 {
		goto aA
	}
	ds = a9
aB:
	hy = m.G1
	if hy == 0 {
		goto aC
	}
	dv = S
	dw = v
	bX = ds
	ba = ae
	bY = bU
aD:
	hB = m.G1
	if hB == 0 {
		goto aE
	}
	bb = dv
	bc = dw
aF:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 11) != 0 {
		goto aG
	}
aH:
	hF = m.G1
	if hF == 0 {
		goto aI
	}
	dx = bb
	bZ = bc
	b0 = bX
	b1 = ba
	b2 = bY
aJ:
	hG = m.G1
	if hG == 0 {
		goto aK
	}
	bd = dx
aL:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 12) != 0 {
		goto aM
	}
aN:
	hK = m.G1
	if hK == 0 {
		goto aO
	}
	F = bd
	Y = bZ
	aw = b0
	T = b1
	U = b2
k:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
	y = z
aQ:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(c == 14) != 0 {
		goto aR
	}
	cb = aw
aS:
	iA = m.G1
	iB = m.G1
	if iB != 0 {
		goto aT
	}
	bk = base.B2i32(cb != 6)
aU:
	if bk != 0 {
		goto aV
	}
	dL = 1
aW:
	if dL != 0 {
		goto aX
	}
	cd = Y
	ce = bk
aY:
	iM = m.G1
	if iM == 0 {
		goto aZ
	}
a0:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(c == 18) != 0 {
		goto a1
	}
	w = T
a2:
	iQ = m.G1
	if iQ == 0 {
		goto a3
	}
	J = ce
	N = u
a4:
	aC = F
	aD = cd
	ag = U
	bn = q
	aE = r
	aF = s
	ah = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = m.G1
	if iR == 0 {
		goto a5
	}
	cg = aC
	ch = aD
a6:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(c == 19) != 0 {
		goto a7
	}
	D = ah
a8:
	iX = m.G1
	if iX == 0 {
		goto a9
	}
	X = cg
	bp = ch
	V = ag
	ck = bn
ba:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(c == 20) != 0 {
		goto bb
	}
	aH = bp
bc:
	i5 = m.G1
	if i5 == 0 {
		goto bd
	}
	ai = aH
	aa = ck
	bq = aE
	aj = aF
be:
	i9 = m.G1
	if i9 == 0 {
		goto bf
	}
	br = bq
bg:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(c == 21) != 0 {
		goto bh
	}
bi:
	bs = br
bj:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 22) != 0 {
		goto bk
	}
bl:
	je = m.G1
	if je == 0 {
		goto bm
	}
	d0 = X
	d1 = ai
	d2 = aa
bn:
	ab = d0
	ak = d1
	d3 = V
	aI = d2
	cm = bs
	d4 = aj
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto bp
	}
	bt = d3
	cn = d4
bq:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(c == 23) != 0 {
		goto br
	}
	aJ = bt
bs:
	jn = m.G1
	if jn == 0 {
		goto bt
	}
	bu = aJ
	al = cm
	am = cn
bu:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(c == 24) != 0 {
		goto bv
	}
bw:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(c == 25) != 0 {
		goto bx
	}
by:
	jw = m.G1
	if jw == 0 {
		goto bz
	}
	aK = w
c:
	jx = m.G1
	if jx == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 48
	ee = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+24))
	el = *(*int32)(unsafe.Add(a, uint32(E)+28))
	em = *(*int32)(unsafe.Add(a, uint32(E)+32))
	en = *(*int32)(unsafe.Add(a, uint32(E)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	K = ef
	L = eq
	cp = eg
	aL = eh
	bw = ei
	cq = ej
	q = ek
	r = el
	z = em
	s = en
	t = ep
	u = eo
	goto s
a:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = p
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = n
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 48
	m.StepsLeft = b
	return 0
t:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	c = ex
	goto u
v:
	ez = m.G0
	cr = ez - 48
	m.G0 = cr
	aM = base.B2i32(L == 0)
	O = cr
	goto w
x:
	if aM != 0 {
		A = L
		aO = aM
		goto f
	}
	cs = L & 3
	if cs != 0 {
		A = L
		aO = cs
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = base.B2i32(ct&31 != 10)
	if ct&31 != 10 {
		A = L
		aO = cu
		goto f
	}
	bx = cu
	goto y
z:
	eC = m.G1
	if eC == 2 {
		goto bB
	}
	aN = L
bC:
	eJ = m.G1
	eK = m.G1
	if eK == 2 {
		goto bD
	}
	cw = 0
bE:
	if base.B2i32(eJ == 0)|base.B2i32(cw == 0) != 0 {
		goto bF
	}
	cx = aN
bG:
	eT = m.G1
	if eT == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e4 = m.G1
	if e4 == 1 {
		d = K
		e = L
		f = bx
		g = aL
		h = bw
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 0
		goto a
	}
	cA = cz
	goto A
bB:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aN = eI
	goto bC
bI:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + cy
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aN
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + cy
	cz = 0
	goto l
bD:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cw = eQ
	goto bE
bF:
	m.StepsLeft = b - 1
	eR = Fn4240(m, aN)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bI
	}
	cx = eR
	goto bG
bH:
	cz = cx
	goto l
B:
	cB = A & 1
	by = base.B2i32(cB == 0)
	W = cB
	goto C
D:
	if by == 0 {
		goto bJ
	}
	cC = aL
bK:
	if A == 0 {
		goto m
	}
	if A&3 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	e8 = base.B2i32(cD&8223 == 10)
	if cD&8223 == 10 {
		dx = K
		bZ = A
		b0 = e8
		b1 = cC
		b2 = W
		goto aJ
	}
m:
	cE = K & 1
	aQ = base.B2i32(cE&A == 0)
	aR = cE
	goto E
bJ:
	bz = 1
	aP = A >> (uint(bz) % 32)
	e7 = base.B2i32(aP <= bz)
	if aP <= bz {
		dv = K
		dw = A
		bX = e7
		ba = aP
		bY = W
		goto aD
	}
	cC = aP
	goto bK
F:
	if aQ != 0 {
		v = A
		an = aR
		goto J
	}
	aS = A >> 1
	goto G
H:
	m.StepsLeft = b - 1
	fb = Fn7587(m, K, aS)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		d = K
		e = aS
		f = aQ
		g = aR
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = cF
		goto a
	}
	bA = fb
	goto I
K:
	aT = aQ
	goto L
M:
	if aT != 0 {
		B = K
		cH = an
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = K
	aU = O + 16
	goto N
O:
	cG = 1
	m.StepsLeft = b - 1
	fh = Fn4013(m, cG, aU)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cG {
		d = aU
		e = v
		f = aT
		g = an
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 2
		goto a
	}
	bB = fh
	goto P
R:
	aV = base.B2i32(B == 0)
	ac = 2
	goto S
T:
	if aV != 0 {
		aW = aV
		P = ac
		goto g
	}
	cI = B & 2
	if cI != 0 {
		aW = cI
		P = ac
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	cK = base.B2i32(cJ&31 != 10)
	if cJ&31 != 10 {
		aW = cK
		P = ac
		goto g
	}
	bC = cK
	goto U
V:
	m.StepsLeft = b - 1
	fn = Fn4331(m, B)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		d = B
		e = v
		f = bC
		g = ac
		h = W
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 3
		goto a
	}
	cL = fn
	goto W
X:
	bD = aW
	goto Y
Z:
	if bD == 0 {
		goto bL
	}
	aX = 2
	fr = base.B2i32(v == 0)
	if v == 0 {
		ao = fr
		C = aX
		goto d
	}
	cO = v & 2
	if cO != 0 {
		ao = cO
		C = aX
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = base.B2i32(cP&31 != 10)
	if cP&31 != 10 {
		ao = cQ
		C = aX
		goto d
	}
	bE = cQ
	bF = aX
	goto aa
bL:
	cM = 1
	cN = base.I32_clz(v>>(uint(cM)%32)^v>>31) << (uint(cM) % 32)
	ao = cN
	C = 65 - cN
	goto d
ab:
	m.StepsLeft = b - 1
	ft = Fn4331(m, v)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		d = B
		e = v
		f = bE
		g = P
		h = bF
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 4
		goto a
	}
	cR = ft
	goto ac
ad:
	ap = ao
	goto ae
af:
	cT = fv
	goto ag
ah:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 5) != 0 {
		goto bM
	}
	bG = P
bN:
	fA = m.G1
	if fA == 0 {
		c3 = ap
		x = bG
		goto an
	}
	I = bG
	goto ai
bM:
	m.StepsLeft = b - 1
	fy = Fn7465(m, P, C, 47)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = B
		e = v
		f = ap
		g = P
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 5
		goto a
	}
	bG = fy
	goto bN
aj:
	fC = base.B2i32(I == 0)
	if I == 0 {
		Q = fC
		R = I
		goto b
	}
	cU = I & 2
	if cU != 0 {
		Q = cU
		R = I
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	cW = base.B2i32(cV&31 != 10)
	if cV&31 != 10 {
		Q = cW
		R = I
		goto b
	}
	bH = cW
	goto ak
al:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	aY = I
	bI = C
bP:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	cY = 0
bR:
	if base.B2i32(fL == 0)|base.B2i32(cY == 0) != 0 {
		goto bS
	}
	cZ = aY
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f5 = m.G1
	if f5 == 1 {
		d = B
		e = v
		f = bH
		g = I
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 6
		goto a
	}
	c2 = c1
	goto am
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aY = fJ
	bI = fK
	goto bP
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aY
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bI
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	c1 = 0
	goto n
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cY = fS
	goto bR
bS:
	m.StepsLeft = b - 1
	fT = Fn4305(m, aY, bI, 47)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bV
	}
	cZ = fT
	goto bT
bU:
	c1 = cZ
	goto n
ao:
	if x&1 != 0 {
		goto bW
	}
	f7 = base.B2i32(x == 0)
	if x == 0 {
		Q = f7
		R = x
		goto b
	}
	c5 = x & 2
	if c5 != 0 {
		Q = c5
		R = x
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	c7 = base.B2i32(c6&31 != 10)
	if c6&31 != 10 {
		Q = c7
		R = x
		goto b
	}
	bJ = c7
	goto ap
bW:
	c4 = base.B2i32(x < 100)
	if x < 100 {
		Q = c4
		R = x
		goto b
	}
	F = B
	Y = v
	aw = c4
	T = x
	U = C
	goto k
aq:
	f9 = m.G1
	if f9 == 2 {
		goto bX
	}
	aZ = x
	bK = 101
bY:
	gg = m.G1
	gh = m.G1
	if gh == 2 {
		goto bZ
	}
	c9 = 0
b0:
	if base.B2i32(gg == 0)|base.B2i32(c9 == 0) != 0 {
		goto b1
	}
	da = aZ
b2:
	gr = m.G1
	if gr == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gB = m.G1
	if gB == 1 {
		d = B
		e = v
		f = bJ
		g = x
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 7
		goto a
	}
	a0 = dc
	goto ar
bX:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(c8)))
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aZ = ge
	bK = gf
	goto bY
b4:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aZ
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bK
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 8
	dc = 0
	goto o
bZ:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c9 = gn
	goto b0
b1:
	m.StepsLeft = b - 1
	gp = Fn4288(m, aZ, bK, 2)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto b4
	}
	da = gp
	goto b2
b3:
	dc = da
	goto o
as:
	dd = base.B2i32(a0 == 0)
	if a0 == 0 {
		F = B
		Y = v
		aw = dd
		T = x
		U = C
		goto k
	}
	de = dd
	goto at
au:
	ad = 0
	gE = m.G1
	if gE == 2 {
		goto b5
	}
	df = ad
	dg = ad
	dh = ad
	bL = ad
	a1 = ad
b6:
	gO = m.G1
	if gO == 2 {
		goto b7
	}
	a2 = ad
b8:
	gV = m.G1
	if gV == 0 {
		goto b9
	}
	ar = df
	a3 = dg
	a4 = dh
ca:
	gZ = m.G1
	if a3 != 0 {
		goto cb
	}
	dj = 1
cc:
	if dj != 0 {
		goto cd
	}
	a5 = ar
ce:
	g4 = m.G1
	if g4 == 0 {
		goto cf
	}
	a6 = a3
cg:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(a2 == 1) != 0 {
		goto ch
	}
	as = a5
ci:
	g8 = m.G1
	if g8 == 0 {
		goto cj
	}
	bN = a6
	bO = a1
ck:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(a2 == 2) != 0 {
		goto cl
	}
	dp = bL
cm:
	hc = m.G1
	if hc == 0 {
		goto cn
	}
co:
	dq = as
cp:
	hd = m.G1
	if hd == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hn = m.G1
	if hn == 1 {
		d = B
		e = v
		f = Q
		g = R
		h = C
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 8
		goto a
	}
	ae = dr
	goto av
b5:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	gK = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	df = gJ
	dg = gN
	dh = gK
	bL = gM
	a1 = gL
	goto b6
h:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bS
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bP
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bL
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	dr = 0
	goto p
b7:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	a2 = gU
	goto b8
b9:
	gW = m.G0
	di = gW - 16
	m.G0 = di
	gX = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	gY = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	ar = gX
	a3 = base.B2i32(gY == 0)
	a4 = di
	goto ca
cb:
	dj = gZ
	goto cc
cd:
	g0 = m.G1
	dk = 0
	if base.B2i32(g0 == dk)|base.B2i32(a2 == dk) != 0 {
		goto cr
	}
	bM = ar
cs:
	g3 = m.G1
	if g3 == 0 {
		dq = bM
		goto cp
	}
	a5 = bM
	goto ce
cr:
	m.StepsLeft = b - 1
	g1 = Fn5649(m, ar, 8199, 24)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bP = ar
		bQ = a3
		bR = a1
		bS = 0
		goto h
	}
	bM = g1
	goto cs
cf:
	m.StepsLeft = b - 1
	dl = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dl
	a6 = dl
	goto cg
ch:
	m.StepsLeft = b - 1
	g6 = Fn5648(m, a6, a5, 7, 24)
	a = m.M
	b = m.StepsLeft
	dm = 1
	g7 = m.G1
	if g7 == dm {
		bP = a5
		bQ = a6
		bR = a1
		bS = dm
		goto h
	}
	as = g6
	goto ci
cj:
	dn = as + 20
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = as + 12
	*(*int64)(unsafe.Add(a, uint32(do))) = 0
	bN = dn
	bO = do
	goto ck
cl:
	m.StepsLeft = b - 1
	ha = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		bP = as
		bQ = bN
		bR = bO
		bS = 2
		goto h
	}
	dp = ha
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = dp
	goto co
cq:
	m.G0 = a4 + 16
	dr = dq
	goto p
aw:
	m.StepsLeft = b - 1
	hp = Fn7503(m, au, v)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		d = au
		e = v
		f = a7
		g = ae
		h = a8
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 9
		goto a
	}
	S = hp
	goto ax
ay:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if hs&32 != 0 {
		goto ct
	}
	ht = *(*int32)(unsafe.Add(a, uint32(S+20)))
	bT = ht
cu:
	hu = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	a9 = hu
	bU = bT
	goto az
ct:
	bT = S + 12
	goto cu
aA:
	m.StepsLeft = b - 1
	hw = Fn4031(m, ae, a9)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		d = S
		e = v
		f = a9
		g = ae
		h = bU
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 10
		goto a
	}
	ds = hw
	goto aB
aC:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if hz&32 != 0 {
		goto cv
	}
	hA = *(*int32)(unsafe.Add(a, uint32(S+20)))
	dt = hA
cw:
	av = *(*int32)(unsafe.Add(a, uint32(dt)))
	bV = 1
	bW = av & bV
	du = base.B2i32(bV < av)
	if bV < av {
		au = av
		a7 = du
		a8 = bW
		goto j
	}
	if bW != 0 {
		aK = ae
		goto c
	}
	au = av
	a7 = du
	a8 = bW
	goto j
cv:
	dt = S + 12
	goto cw
aE:
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = ba
	hC = *(*int32)(unsafe.Add(a, _consts[9]))
	bb = hC
	bc = O + 32
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5083(m, bb, 25284418, bc)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		d = bb
		e = bc
		f = bX
		g = ba
		h = bY
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	hH = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = hH
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5083(m, bd, 25171209, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		d = bd
		e = bZ
		f = b0
		g = b1
		h = b2
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	af = 0
	hM = m.G1
	if hM == 2 {
		goto cx
	}
	dy = af
	dz = af
	dA = af
	b3 = af
	be = af
cy:
	hW = m.G1
	if hW == 2 {
		goto cz
	}
	bf = af
cA:
	h3 = m.G1
	if h3 == 0 {
		goto cB
	}
	ay = dy
	bg = dz
	bh = dA
cC:
	h7 = m.G1
	if bg != 0 {
		goto cD
	}
	dC = 1
cE:
	if dC != 0 {
		goto cF
	}
	bi = ay
cG:
	ic = m.G1
	if ic == 0 {
		goto cH
	}
	bj = bg
cI:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bf == 1) != 0 {
		goto cJ
	}
	az = bi
cK:
	ih = m.G1
	if ih == 0 {
		goto cL
	}
	b5 = bj
	b6 = be
cM:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(bf == 2) != 0 {
		goto cN
	}
	dI = b3
cO:
	il = m.G1
	if il == 0 {
		goto cP
	}
cQ:
	dJ = az
cR:
	im = m.G1
	if im == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iw = m.G1
	if iw == 1 {
		d = F
		e = Y
		f = aw
		g = T
		h = U
		i = q
		j = r
		k = z
		l = s
		n = t
		o = u
		p = 13
		goto a
	}
	y = dK
	goto aQ
cx:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 20
	hQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(ax)))
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dy = hR
	dz = hV
	dA = hS
	b3 = hU
	be = hT
	goto cy
i:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = ca
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = b3
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 20
	dK = 0
	goto q
cz:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	bf = h2
	goto cA
cB:
	h4 = m.G0
	dB = h4 - 16
	m.G0 = dB
	h5 = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	h6 = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	ay = h5
	bg = base.B2i32(h6 == 0)
	bh = dB
	goto cC
cD:
	dC = h7
	goto cE
cF:
	h8 = m.G1
	dD = 0
	if base.B2i32(h8 == dD)|base.B2i32(bf == dD) != 0 {
		goto cT
	}
	b4 = ay
cU:
	ib = m.G1
	if ib == 0 {
		dJ = b4
		goto cR
	}
	bi = b4
	goto cG
cT:
	m.StepsLeft = b - 1
	h9 = Fn5649(m, ay, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		b7 = ay
		b8 = bg
		b9 = be
		ca = 0
		goto i
	}
	b4 = h9
	goto cU
cH:
	m.StepsLeft = b - 1
	dE = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dE
	bj = dE
	goto cI
cJ:
	m.StepsLeft = b - 1
	ie = Fn5648(m, bj, bi, 7, 24)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ig = m.G1
	if ig == dF {
		b7 = bi
		b8 = bj
		b9 = be
		ca = dF
		goto i
	}
	az = ie
	goto cK
cL:
	dG = az + 20
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = az + 12
	*(*int64)(unsafe.Add(a, uint32(dH))) = 0
	b5 = dG
	b6 = dH
	goto cM
cN:
	m.StepsLeft = b - 1
	ij = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		b7 = az
		b8 = b5
		b9 = b6
		ca = 2
		goto i
	}
	dI = ij
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = dI
	goto cQ
cS:
	m.G0 = bh + 16
	dK = dJ
	goto q
aR:
	m.StepsLeft = b - 1
	iy = Fn7560(m, Y, F)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		d = F
		e = Y
		f = aw
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 14
		goto a
	}
	cb = iy
	goto aS
aT:
	bk = cb
	goto aU
aV:
	dL = iA
	goto aW
aX:
	Z = Y
	cc = bk
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(c == 15) != 0 {
		goto cW
	}
	bl = cc
cX:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(c == 16) != 0 {
		goto cY
	}
	aB = Z
cZ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(c == 17) != 0 {
		goto c0
	}
	bm = bl
c1:
	iL = m.G1
	if iL == 0 {
		goto c2
	}
	dN = bm
c3:
	cd = aB
	ce = dN
	goto aY
cW:
	m.StepsLeft = b - 1
	iD = Fn4031(m, y, Z)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		d = F
		e = Z
		f = cc
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 15
		goto a
	}
	bl = iD
	goto cX
cY:
	m.StepsLeft = b - 1
	iG = Fn7466(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		d = F
		e = Z
		f = bl
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 16
		goto a
	}
	aB = iG
	goto cZ
c0:
	m.StepsLeft = b - 1
	iJ = Fn7560(m, aB, F)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		d = F
		e = aB
		f = bl
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 17
		goto a
	}
	bm = iJ
	goto c1
c2:
	dM = base.B2i32(bm == 6)
	if bm == 6 {
		Z = aB
		cc = dM
		goto cV
	}
	dN = dM
	goto c3
aZ:
	*(*int32)(unsafe.Add(a, uint32(O))) = F
	goto a0
a1:
	dO = 1
	m.StepsLeft = b - 1
	iO = Fn4013(m, dO, O)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == dO {
		d = F
		e = cd
		f = ce
		g = T
		h = U
		i = q
		j = r
		k = y
		l = s
		n = t
		o = u
		p = 18
		goto a
	}
	w = iO
	goto a2
a3:
	J = w + 12
	N = w + 20
	goto a4
a5:
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	dQ = 0
	dR = base.B2i32(dP&8192 == dQ)
	if dR == dQ {
		goto c4
	}
	iS = *(*int32)(unsafe.Add(a, uint32(y+12)))
	cf = iS
c5:
	iT = base.B2i32(cf == 0)
	if cf == 0 {
		aK = w
		goto c
	}
	cg = iT
	ch = dR
	goto a6
c4:
	cf = int32(uint32(dP)>>15) & 127
	goto c5
a7:
	m.StepsLeft = b - 1
	iV = Fn4034(m, y)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		d = cg
		e = ch
		f = J
		g = w
		h = ag
		i = bn
		j = aE
		k = y
		l = aF
		n = ah
		o = N
		p = 19
		goto a
	}
	D = iV
	goto a8
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = dS & 8192
	if dT == 0 {
		goto c6
	}
	aG = int32(uint32(dS)>>15) & 127
	i0 = base.B2i32(aG == 0)
	if aG == 0 {
		aC = i0
		aD = dT
		ag = aG
		ah = D
		goto e
	}
	cj = aG - 1
	dU = aG
	dV = J
c7:
	dW = cj << 2
	i1 = *(*int32)(unsafe.Add(a, uint32(dV+dW)))
	X = cj
	bp = i1
	V = dU
	ck = dW
	goto ba
c6:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = ci - 1
	iY = base.B2i32(bo < 0)
	if bo < 0 {
		aC = bo
		aD = iY
		ag = ci
		ah = D
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	cj = bo
	dU = ci
	dV = iZ
	goto c7
bb:
	m.StepsLeft = b - 1
	i3 = Fn7503(m, bp, D)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		d = X
		e = bp
		f = J
		g = w
		h = V
		i = ck
		j = aE
		k = y
		l = aF
		n = D
		o = N
		p = 20
		goto a
	}
	aH = i3
	goto bc
bd:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if i6&32 != 0 {
		goto c8
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	cl = i7
c9:
	i8 = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(cl)))
	dY = 1
	ai = dX
	aa = X << (uint(dY) % 32)
	bq = base.B2i32(dX == dY)
	aj = i8
	goto be
c8:
	cl = aH + 12
	goto c9
bf:
	if bq != 0 {
		bs = bq
		goto bj
	}
	br = aa | 1
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4028(m, w, br, ai)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		d = X
		e = ai
		f = J
		g = w
		h = V
		i = aa
		j = br
		k = y
		l = aj
		n = D
		o = N
		p = 21
		goto a
	}
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn4028(m, w, aa, aj)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		d = X
		e = ai
		f = J
		g = w
		h = V
		i = aa
		j = bs
		k = y
		l = aj
		n = D
		o = N
		p = 22
		goto a
	}
	goto bl
bm:
	jf = base.B2i32(X == 0)
	if X == 0 {
		aC = jf
		aD = ai
		ag = V
		bn = aa
		aE = bs
		aF = aj
		ah = D
		goto e
	}
	dZ = 1
	d0 = V<<(uint(dZ)%32) - 4
	d1 = V<<2 - 8
	d2 = V - dZ
	goto bn
bp:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	d5 = jh & 32
	if d5 != 0 {
		goto da
	}
	ji = *(*int32)(unsafe.Add(a, uint32(N)))
	d6 = ji
db:
	jj = *(*int32)(unsafe.Add(a, uint32(d6+ak)))
	bt = jj
	cn = d5
	goto bq
da:
	d6 = J
	goto db
br:
	m.StepsLeft = b - 1
	jl = Fn7503(m, bt, D)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bt
		i = aI
		j = cm
		k = y
		l = cn
		n = D
		o = N
		p = 23
		goto a
	}
	aJ = jl
	goto bs
bt:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if jo&32 != 0 {
		goto dc
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	co = jp
dd:
	jq = *(*int32)(unsafe.Add(a, uint32(co+4)))
	jr = *(*int32)(unsafe.Add(a, uint32(co)))
	bu = jr
	al = ab + 1
	am = jq
	goto bu
dc:
	co = aJ + 12
	goto dd
bv:
	m.StepsLeft = b - 1
	Fn4028(m, w, al, bu)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bu
		i = aI
		j = al
		k = y
		l = am
		n = D
		o = N
		p = 24
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn4028(m, w, ab, am)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		d = ab
		e = ak
		f = J
		g = w
		h = bu
		i = aI
		j = al
		k = y
		l = am
		n = D
		o = N
		p = 25
		goto a
	}
	goto by
bz:
	d7 = ak - 4
	d8 = ab - 2
	bv = aI - 1
	d9 = base.B2i32(bv <= 0)
	if bv <= 0 {
		aC = d8
		aD = d7
		ag = d9
		bn = bv
		aE = al
		aF = am
		ah = D
		goto e
	}
	ab = d8
	ak = d7
	d3 = d9
	aI = bv
	cm = al
	d4 = am
	goto bo
bA:
	m.G0 = O + 48
	m.StepsLeft = b
	return aK
}
func Fn8323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, gR, gS, gT, gU, gV, A, gW, gX, gY, gZ, g0, Q, R, dv, B int32
	var dw, g1, g2, g3, g4, g5, g6, g7, d, g8, g9, dx, c, am, ha, dy int32
	var hb, dz, dA, l, bn, e, hc, hd, dB, dC, he, bo, dD, dE, hf, dF int32
	var bp, dG, hg, bq, dH, dI, hh, br, hi, dJ, an, C, hj, dK, bs, hk int32
	var hl, hm, hn, ho, ao, hp, hq, hr, hs, bt, S, dL, dM, ht, hu, hv int32
	var hw, hx, hy, hz, dN, hA, hB, bu, hC, ap, bv, aq, hD, dO, hE, hF int32
	var bw, hG, dP, dQ, hH, hI, hJ, hK, hL, hM, ar, hN, hO, hP, dR, hQ int32
	var as, hR, dS, dT, dU, dV, hS, bx, dW, dX, hT, dY, D, T, hU, at int32
	var hV, by, hW, hX, hY, hZ, h0, bz, h1, h2, h3, U, dZ, d0, h4, h5 int32
	var h6, h7, h8, h9, ia, d1, ib, ic, d2, E, bA, id, bB, ie, d3, d4 int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, bC, ir, is, it, d5 int32
	var d6, iu, au, iv, iw, d7, F, ix, bD, d8, d9, iy, ea, G, V, iz int32
	var eb, iA, av, iB, iC, iD, iE, iF, bE, iG, iH, iI, aw, ec, ed, iJ int32
	var iK, iL, iM, iN, iO, iP, ee, iQ, iR, ax, bF, ay, iS, ef, eg, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, bG, i2, i3, i4, i5, i6, eh, i7 int32
	var bH, ei, ej, i8, ek, H, W, i9, az, ja, el, jb, jc, jd, je, jf int32
	var bI, jg, jh, t, em, ji, jj, jk, jl, jm, jn, jo, bJ, jp, jq, en int32
	var I, jr, eo, js, jt, bK, ju, bL, jv, jw, jx, ep, eq, jy, jz, jA int32
	var jB, jC, jD, bM, jE, jF, jG, jH, jI, jJ, aA, er, p, aB, jK, bN int32
	var es, et, jL, eu, X, Y, jM, aC, jN, jO, jP, jQ, jR, jS, ev, jT int32
	var o, jU, jV, jW, jX, jY, jZ, j0, ew, j1, ex, j2, j3, ey, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, ez, kf, kg, kh, aD, ki, aE int32
	var kj, bO, eA, eB, eC, aF, kk, bP, eD, eE, kl, eF, Z, aa, km, aG int32
	var kn, eG, ko, kp, kq, kr, ks, bQ, kt, ku, u, eH, kv, kw, kx, ky int32
	var kz, kA, kB, bR, kC, kD, eI, J, kE, eJ, kF, kG, bS, kH, bT, kI int32
	var kJ, kK, eK, eL, kL, kM, kN, kO, kP, kQ, bU, kR, kS, kT, kU, kV int32
	var kW, eM, eN, aH, eO, q, ab, kX, bV, eP, bW, kY, bX, eQ, kZ, bY int32
	var aI, aJ, k0, bZ, k1, k2, k3, k4, k5, eR, k6, k7, eS, eT, k8, k9 int32
	var la, lb, lc, ld, le, eU, lf, lg, aK, b0, aL, lh, eV, eW, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, eX, lr, ls, lt, lu, lv, eY, eZ, v int32
	var w, x, lw, aM, aN, aO, lx, ly, lz, b1, lA, K, ac, ad, lB, e0 int32
	var lC, lD, lE, lF, lG, b2, lH, lI, lJ, ae, b3, e1, lK, lL, lM, lN int32
	var lO, lP, lQ, b4, lR, lS, aP, e2, lT, e3, e4, lU, lV, lW, lX, b5 int32
	var lY, e5, lZ, l3, e6, e7, l4, l5, l6, l7, l8, l9, b6, ma, mb, mc int32
	var md, me, b7, aQ, aR, mf, aS, mg, aT, mh, mi, mj, mk, ml, af, mm int32
	var mn, mo, mp, mq, b8, aU, e8, b9, e9, mr, ms, mt, mu, mv, mw, mx int32
	var ca, my, fa, cb, cc, cd, mz, fb, mA, mB, L, mC, fc, mD, mE, fd int32
	var ce, mF, fe, mG, mH, ff, fg, fh, mI, mJ, mK, mL, mM, mN, ag, mO int32
	var mP, mQ, fi, mR, aV, mS, mT, mU, mV, mW, mX, fj, mY, mZ, aW, cf int32
	var m0, m1, m2, m3, m4, m5, m6, cg, m7, fk, m8, m9, ch, na, fl, nb int32
	var nc, fm, fn, nd, ne, nf, ng, nh, ni, fo, nj, nk, nl, nm, nn, aX int32
	var ci, cj, ck, no, fp, np, nq, nr, ns, nt, cl, nu, nv, nw, aY, cm int32
	var cn, nx, ny, nz, nA, nB, nC, nD, co, nE, fq, nF, nG, cp, nH, fr int32
	var nI, nJ, fs, ft, nK, nL, nM, nN, nO, nP, cq, nQ, nR, nS, nT, nU int32
	var fu, cr, cs, ct, nV, nW, aZ, nX, nY, nZ, n0, n1, n2, fv, n3, n4 int32
	var a0, cu, n5, n6, n7, n8, n9, oa, ob, cv, oc, fw, od, oe, cw, of int32
	var fx, og, oh, fy, fz, oi, oj, ok, ol, om, on, fA, oo, op, oq, or int32
	var os, fB, cx, cy, cz, ot, ou, a1, ov, ow, ox, oy, oz, oA, fC, oB int32
	var oC, a2, cA, oD, oE, oF, oG, oH, oI, oJ, cB, oK, fD, oL, oM, cC int32
	var oN, fE, oO, oP, fF, fG, oQ, oR, oS, oT, oU, oV, fH, oW, oX, oY int32
	var oZ, o0, fI, cD, cE, cF, o1, o2, a3, o3, o4, o5, o6, o7, o8, fJ int32
	var o9, pa, a4, cG, pb, pc, pd, pe, pf, pg, ph, cH, pi, fK, pj, pk int32
	var cI, pl, fL, pm, pn, fM, fN, po, pp, pq, pr, ps, pt, fO, pu, pv int32
	var pw, px, py, fP, cJ, cK, cL, pz, pA, a5, pB, pC, pD, pE, pF, pG int32
	var fQ, pH, pI, a6, cM, pJ, pK, pL, pM, pN, pO, pP, cN, pQ, fR, pR int32
	var pS, cO, pT, fS, pU, pV, fT, fU, pW, pX, pY, pZ, p0, p1, fV, p2 int32
	var p3, p4, p5, p6, fW, cP, cQ, cR, p7, p8, a7, p9, qa, qb, qc, qd int32
	var qe, fX, qf, qg, a8, cS, qh, qi, qj, qk, ql, qm, qn, cT, qo, fY int32
	var qp, qq, cU, qr, fZ, qs, qt, f0, f1, qu, qv, qw, qx, qy, qz, f2 int32
	var qA, qB, qC, qD, qE, f3, cV, cW, cX, qF, qG, a9, qH, qI, qJ, qK int32
	var qL, qM, f4, qN, qO, ba, cY, qP, qQ, qR, qS, qT, qU, qV, cZ, qW int32
	var f5, qX, qY, c0, qZ, f6, q0, q1, f7, f8, q2, q3, q4, q5, q6, q7 int32
	var f9, q8, q9, ra, rb, rc, bb, ga, c1, c2, rd, re, bc, rf, bd, rg int32
	var rh, ri, rj, rk, ah, rl, rm, rn, ro, rp, c3, be, gb, c4, gc, rq int32
	var rr, rs, rt, ru, rv, rw, c5, rx, gd, c6, c7, c8, ry, ge, rz, rA int32
	var N, rB, gf, rC, rD, gg, c9, rE, gh, rF, rG, gi, gj, gk, rH, rI int32
	var rJ, rK, rL, rM, ai, rN, rO, rP, gl, rQ, da, rR, rS, rT, rU, rV int32
	var rW, gm, rX, rY, bf, db, rZ, r0, r1, r2, r3, r4, r5, dc, r6, gn int32
	var r7, r8, dd, r9, gp, sa, sb, gq, gr, sc, sd, se, sf, sg, sh, gs int32
	var si, sj, sk, sl, sm, f, g, h, i, j, sn, so, sp, sq, sr, ss int32
	var O, st, su, sv int32
	var sw, n, gt, gu, gv, sx, sy, gw, gx, gy, sz, sA, gz, gA, y, bg int64
	var sB, de, sC, df, bh, sD, gB, gC, r, gD, gE, sE, P, sF, dg, sG int64
	var dh, gF, gG, gH, bi, sH, sI, di, sJ, sK, sL, dj, sM, dk, bj, sN int64
	var gI, gJ, aj, gK, ak, gL, gM, gN, gO, dl, bk, sO, sP, gP, z, dm int64
	var gQ, sQ, s, al, bl, dn, do, dp, dq, dr, ds, dt, du, k int64
	_, _, _, _, _ = ig, iT, jv, kI, li
	bm = 0
	gR = m.G1
	if gR == 2 {
		goto D
	}
	Q = l0
	R = l1
	dv = l2
	n = 0
	B = bm
	dw = bm
E:
	g1 = m.G1
	if g1 == 2 {
		goto F
	}
	d = bm
G:
	g8 = m.G1
	if g8 == 0 {
		goto H
	}
	c = dv
	am = dw
I:
	ha = m.G1
	if ha == 0 {
		goto J
	}
	l = Q
	bn = R
	e = am
K:
	hc = m.G1
	if hc == 0 {
		goto L
	}
	bp = bn
	dG = B
M:
	hg = m.G1
	if hg == 0 {
		goto N
	}
	an = bp
	C = dG
O:
	hj = m.G1
	dK = 0
	if base.B2i32(hj == dK)|base.B2i32(d == dK) != 0 {
		goto P
	}
	as = an
Q:
	hR = m.G1
	if hR == 0 {
		goto R
	}
	dU = as
	dV = C
S:
	hS = m.G1
	if hS == 0 {
		goto T
	}
	D = dU
	T = dV
U:
	hU = m.G1
	if hU == 0 {
		goto V
	}
	at = l
W:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 1) != 0 {
		goto X
	}
	au = at
Y:
	iv = m.G1
	if iv == 0 {
		goto Z
	}
	F = au
aa:
	ix = m.G1
	if ix == 0 {
		goto ab
	}
	G = D
	V = T
ac:
	iz = m.G1
	if G != 0 {
		goto ad
	}
	eb = 1
ae:
	if eb != 0 {
		goto af
	}
	bg = n
ag:
	i7 = m.G1
	if i7 == 0 {
		goto ah
	}
	H = G
	W = V
ai:
	i9 = m.G1
	if i9 == 0 {
		goto aj
	}
	az = F
ak:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 3) != 0 {
		goto al
	}
	r = bg
am:
	jI = m.G1
	if jI == 0 {
		goto an
	}
	aB = az
	P = r
ao:
	jK = m.G1
	if jK == 0 {
		goto ap
	}
	X = H
	Y = W
aq:
	jM = m.G1
	if jM == 0 {
		goto ar
	}
	aC = aB
as:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(d == 4) != 0 {
		goto at
	}
	aE = aC
au:
	kj = m.G1
	if kj == 0 {
		goto av
	}
	aF = aE
aw:
	kk = m.G1
	if kk == 0 {
		goto ax
	}
	Z = X
	aa = Y
ay:
	km = m.G1
	if km == 0 {
		goto az
	}
	aG = aF
aA:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 5) != 0 {
		goto aB
	}
	aj = P
aC:
	kV = m.G1
	if kV == 0 {
		goto aD
	}
	ab = aG
	bk = aj
aE:
	kX = m.G1
	if kX == 0 {
		goto aF
	}
	bY = ab
	aI = Z
	aJ = aa
aG:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(d == 6) != 0 {
		goto aH
	}
	z = bk
aI:
	lv = m.G1
	if lv == 0 {
		goto aJ
	}
	eZ = bY
aK:
	v = eZ
	w = aI
	s = z
	x = aJ
b:
	lw = m.G1
	if lw == 0 {
		goto aL
	}
	aM = v
	aN = w
	aO = x
aM:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 7) != 0 {
		goto aN
	}
	b1 = aM
aO:
	lA = m.G1
	if lA == 0 {
		goto aP
	}
	K = b1
	ac = aN
	al = s
	ad = aO
f:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(d == 8) != 0 {
		goto aQ
	}
aR:
	me = m.G1
	if me == 0 {
		goto aS
	}
	b7 = K
	aQ = ac
	bl = al
	aR = ad
aT:
	mf = m.G1
	if mf == 0 {
		goto aU
	}
	aS = b7
aV:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(d == 9) != 0 {
		goto aW
	}
	aV = aS
aX:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(d == 10) != 0 {
		goto aY
	}
aZ:
	nn = m.G1
	if nn == 0 {
		goto a0
	}
	aX = aV
	ci = aQ
	dn = bl
	cj = aR
	ck = e
a1:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 11) != 0 {
		goto a2
	}
a3:
	nU = m.G1
	if nU == 0 {
		goto a4
	}
	fu = aX
	cr = ci
	do = dn
	cs = cj
	ct = ck
a5:
	nV = m.G1
	if nV == 0 {
		goto a6
	}
	aZ = fu
a7:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(d == 12) != 0 {
		goto a8
	}
a9:
	os = m.G1
	if os == 0 {
		goto ba
	}
	fB = aZ
	cx = cr
	dp = do
	cy = cs
	cz = ct
bb:
	ot = m.G1
	if ot == 0 {
		goto bc
	}
	a1 = fB
bd:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(d == 13) != 0 {
		goto be
	}
bf:
	o0 = m.G1
	if o0 == 0 {
		goto bg
	}
	fI = a1
	cD = cx
	dq = dp
	cE = cy
	cF = cz
bh:
	o1 = m.G1
	if o1 == 0 {
		goto bi
	}
	a3 = fI
bj:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(d == 14) != 0 {
		goto bk
	}
bl:
	py = m.G1
	if py == 0 {
		goto bm
	}
	fP = a3
	cJ = cD
	dr = dq
	cK = cE
	cL = cF
bn:
	pz = m.G1
	if pz == 0 {
		goto bo
	}
	a5 = fP
bp:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(d == 15) != 0 {
		goto bq
	}
br:
	p6 = m.G1
	if p6 == 0 {
		goto bs
	}
	fW = a5
	cP = cJ
	ds = dr
	cQ = cK
	cR = cL
bt:
	p7 = m.G1
	if p7 == 0 {
		goto bu
	}
	a7 = fW
bv:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(d == 16) != 0 {
		goto bw
	}
bx:
	qE = m.G1
	if qE == 0 {
		goto by
	}
	f3 = a7
	cV = cP
	dt = ds
	cW = cQ
	cX = cR
bz:
	qF = m.G1
	if qF == 0 {
		goto bA
	}
	a9 = f3
bB:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(d == 17) != 0 {
		goto bC
	}
bD:
	rc = m.G1
	if rc == 0 {
		goto bE
	}
	bb = a9
	ga = cV
	du = dt
	c1 = cW
	c2 = cX
bF:
	rd = m.G1
	if rd == 0 {
		goto bG
	}
	bc = ga
bH:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(d == 18) != 0 {
		goto bI
	}
	da = bb
bJ:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(d == 19) != 0 {
		goto bK
	}
bL:
	sm = m.G1
	if sm == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 28
	gV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	sw = *(*int64)(unsafe.Add(a, uint32(A)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(A)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Q = gW
	R = g0
	dv = gX
	n = sw
	B = gY
	dw = gZ
	goto E
a:
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(so))) = j
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 4
	ss = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = i
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 28
	m.StepsLeft = b
	return 0
F:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	d = g7
	goto G
H:
	g9 = m.G0
	dx = g9 - 112
	m.G0 = dx
	c = dx
	am = base.B2i32(uint32(Q-3) <= 4294967293)
	goto I
J:
	if am != 0 {
		aX = Q
		ci = R
		dn = n
		cj = B
		ck = am
		goto a1
	}
	dy = 2
	if Q == dy {
		goto bN
	}
	dz = dy
bO:
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	l = dA
	bn = base.B2i32(dA&255 == 14)
	e = dz
	goto K
bN:
	hb = *(*int32)(unsafe.Add(a, uint32(R+4)))
	dz = hb
	goto bO
L:
	if bn == 0 {
		goto bP
	}
bQ:
	bo = *(*int32)(unsafe.Add(a, _consts[75]))
	dD = 0
	dE = base.B2i32(bo&1 == dD)
	if dE == dD {
		goto bR
	}
	m.StepsLeft = b - 1
	hf = Fn10005(m, bo)
	a = m.M
	b = m.StepsLeft
	dF = hf
bS:
	bp = base.B2i32(dF != l)
	dG = dE
	goto M
bP:
	hd = base.B2i32(l == 0)
	if l == 0 {
		K = l
		ac = hd
		al = n
		ad = B
		goto f
	}
	dB = l & 3
	if dB != 0 {
		K = l
		ac = dB
		al = n
		ad = B
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	he = base.B2i32(dC&31 != 20)
	if dC&31 != 20 {
		K = l
		ac = he
		al = n
		ad = B
		goto f
	}
	goto bQ
bR:
	dF = bo<<8 | 14
	goto bS
N:
	if bp != 0 {
		goto bT
	}
	dJ = 28450180
bU:
	an = dJ
	C = c + 32
	goto O
bT:
	bq = *(*int32)(unsafe.Add(a, _consts[76]))
	dH = 0
	dI = base.B2i32(bq&1 == dH)
	if dI == dH {
		goto bV
	}
	m.StepsLeft = b - 1
	hh = Fn10005(m, bq)
	a = m.M
	b = m.StepsLeft
	br = hh
bW:
	hi = base.B2i32(br != l)
	if br != l {
		dU = hi
		dV = dI
		goto S
	}
	dJ = 28450176
	goto bU
bV:
	br = bq<<8 | 14
	goto bW
P:
	bs = 0
	hk = m.G1
	if hk == 2 {
		goto bX
	}
	bt = an
	S = C
	dL = bs
	dM = bs
bY:
	ht = m.G1
	if ht == 2 {
		goto bZ
	}
	dN = bs
b0:
	hA = m.G1
	if hA == 0 {
		goto b1
	}
	ap = bt
	bv = dL
	aq = dM
b2:
	hD = m.G1
	dO = 0
	if base.B2i32(hD == dO)|base.B2i32(dN == dO) != 0 {
		goto b3
	}
	bw = ap
b4:
	hG = m.G1
	if hG == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hQ = m.G1
	if hQ == 1 {
		f = l
		g = an
		k = n
		h = C
		i = e
		j = 0
		goto a
	}
	as = dR
	goto Q
bX:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 16
	ho = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ao)))
	hq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	bt = hp
	S = hq
	dL = hs
	dM = hr
	goto bY
b6:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bv
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	dR = 0
	goto g
bZ:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dN = hz
	goto b0
b1:
	hB = m.G0
	bu = hB - 16
	m.G0 = bu
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	ap = hC
	bv = bu + 8
	aq = bu
	goto b2
b3:
	m.StepsLeft = b - 1
	hE = Fn12500(m, ap, 1, bv)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto b6
	}
	bw = hE
	goto b4
b5:
	if bw != 0 {
		goto b7
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dP
	gt = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	gu = 1000000000
	gv = base.I64_div_u_s(gt, gu)
	*(*int64)(unsafe.Add(a, uint32(S))) = gv
	sx = gt - gv*gu
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(sx)
	dQ = dP
b8:
	m.G0 = aq + 16
	dR = dQ
	goto g
b7:
	*(*int32)(unsafe.Add(a, _consts[74])) = bw
	dQ = -1
	goto b8
R:
	dS = base.B2i32(as == -1)
	if as == -1 {
		bb = l
		ga = dS
		du = n
		c1 = C
		c2 = e
		goto bF
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dT
	sy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = sy
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	v = dT
	w = dS
	s = n
	x = C
	goto b
T:
	bx = *(*int32)(unsafe.Add(a, _consts[77]))
	dW = 0
	dX = base.B2i32(bx&1 == dW)
	if dX == dW {
		goto b9
	}
	m.StepsLeft = b - 1
	hT = Fn10005(m, bx)
	a = m.M
	b = m.StepsLeft
	dY = hT
ca:
	D = base.B2i32(dY != l)
	T = dX
	goto U
b9:
	dY = bx<<8 | 14
	goto ca
V:
	if D != 0 {
		F = l
		goto aa
	}
	at = c + 48
	goto W
X:
	by = 0
	hW = m.G1
	if hW == 2 {
		goto cb
	}
	U = at
	dZ = by
	d0 = by
cc:
	h4 = m.G1
	if h4 == 2 {
		goto cd
	}
	d1 = by
ce:
	ib = m.G1
	if ib == 0 {
		goto cf
	}
	E = dZ
	bA = d0
cg:
	id = m.G1
	if id == 0 {
		goto ch
	}
	bB = bA
ci:
	ie = m.G1
	d3 = 0
	if base.B2i32(ie == d3)|base.B2i32(d1 == d3) != 0 {
		goto cj
	}
ck:
	ii = m.G1
	if ii == 0 {
		goto cl
	}
h:
	ik = m.G1
	if ik == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = 1
	iu = m.G1
	if iu == d6 {
		f = at
		g = D
		k = n
		h = T
		i = e
		j = d6
		goto a
	}
	au = d5
	goto Y
cb:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	U = h1
	dZ = h2
	d0 = h3
	goto cc
cn:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = d4
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = U
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bB
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 12
	d5 = 0
	goto i
cd:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	d1 = ia
	goto ce
cf:
	ic = m.G0
	d2 = ic - 16
	m.G0 = d2
	E = d2
	bA = base.B2i32(U == 0)
	goto cg
ch:
	if bA != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	bB = E + 8
	goto ci
cj:
	d4 = 0
	m.StepsLeft = b - 1
	ig = Fn12500(m, d4, 1000, bB)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto cn
	}
	goto ck
cl:
	gw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	gx = 1000000000
	gy = base.I64_div_u_s(gw, gx)
	*(*int64)(unsafe.Add(a, uint32(U))) = gy
	ij = base.I32_div_u_s(base.I32_wrap_i64(gw-gy*gx), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(ij)
	goto h
cm:
	m.G0 = E + 16
	d5 = 0
	goto i
Z:
	if au != 0 {
		fu = au
		cr = D
		do = n
		cs = T
		ct = e
		goto a5
	}
	sz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = sz
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	iw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d7 = iw * 1000
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d7
	v = d7
	w = D
	s = n
	x = T
	goto b
ab:
	bD = *(*int32)(unsafe.Add(a, _consts[78]))
	d8 = 0
	d9 = base.B2i32(bD&1 == d8)
	if d9 == d8 {
		goto co
	}
	m.StepsLeft = b - 1
	iy = Fn10005(m, bD)
	a = m.M
	b = m.StepsLeft
	ea = iy
cp:
	G = base.B2i32(ea != F)
	V = d9
	goto ac
co:
	ea = bD<<8 | 14
	goto cp
ad:
	eb = iz
	goto ae
af:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 2) != 0 {
		goto cq
	}
	y = n
cr:
	i6 = m.G1
	if i6 == 0 {
		goto cs
	}
	bg = y
	goto ag
cq:
	av = 0
	iB = m.G1
	if iB == 2 {
		goto ct
	}
	aw = av
	ec = av
	ed = av
cu:
	iJ = m.G1
	if iJ == 2 {
		goto cv
	}
	ee = av
cw:
	iQ = m.G1
	if iQ == 0 {
		goto cx
	}
	bF = ec
	ay = ed
cy:
	iS = m.G1
	ef = 0
	if base.B2i32(iS == ef)|base.B2i32(ee == ef) != 0 {
		goto cz
	}
cA:
	iV = m.G1
	if iV == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i5 = m.G1
	if i5 == 1 {
		f = F
		g = G
		k = n
		h = V
		i = e
		j = 2
		goto a
	}
	y = gA
	goto cr
ct:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 12
	iF = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(bE)))
	iH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aw = iG
	ec = iI
	ed = iH
	goto cu
cC:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = eg
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aw
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	gA = 0
	goto j
cv:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	ee = iP
	goto cw
cx:
	iR = m.G0
	ax = iR - 16
	m.G0 = ax
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 0
	bF = ax + 8
	ay = ax
	goto cy
cz:
	eg = 0
	m.StepsLeft = b - 1
	iT = Fn12500(m, eg, 1000000000, bF)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		goto cC
	}
	goto cA
cB:
	sA = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	gz = base.I64_div_u_s(sA, int64(1000000000))
	if aw != 0 {
		goto cD
	}
cE:
	m.G0 = ay + 16
	gA = gz
	goto j
cD:
	*(*int64)(unsafe.Add(a, uint32(aw))) = gz
	goto cE
cs:
	eh = base.B2i32(y == -1)
	if y == -1 {
		fB = eh
		cx = G
		dp = y
		cy = V
		cz = e
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	v = eh
	w = G
	s = y
	x = V
	goto b
ah:
	bH = *(*int32)(unsafe.Add(a, _consts[79]))
	ei = 0
	ej = base.B2i32(bH&1 == ei)
	if ej == ei {
		goto cF
	}
	m.StepsLeft = b - 1
	i8 = Fn10005(m, bH)
	a = m.M
	b = m.StepsLeft
	ek = i8
cG:
	H = base.B2i32(ek != F)
	W = ej
	goto ai
cF:
	ek = bH<<8 | 14
	goto cG
aj:
	if H != 0 {
		aB = F
		P = bg
		goto ao
	}
	az = c + 48
	goto ak
al:
	el = 0
	jb = m.G1
	if jb == 2 {
		goto cH
	}
	t = az
	em = el
	de = 0
cI:
	ji = m.G1
	if ji == 2 {
		goto cJ
	}
	bJ = el
cK:
	jp = m.G1
	if jp == 0 {
		goto cL
	}
	I = em
cM:
	jr = m.G1
	eo = 0
	if base.B2i32(jr == eo)|base.B2i32(bJ == eo) != 0 {
		goto cN
	}
	df = de
cO:
	jt = m.G1
	if jt == 0 {
		goto cP
	}
	bK = t
cQ:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bJ == 1) != 0 {
		goto cR
	}
cS:
	jx = m.G1
	if jx == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jH = m.G1
	if jH == 1 {
		f = az
		g = H
		k = bg
		h = W
		i = e
		j = 3
		goto a
	}
	r = gC
	goto am
cH:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bI)))
	sB = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	t = jg
	em = jh
	de = sB
	goto cI
l:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = eq
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ep
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = gB
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 16
	gC = 0
	goto k
cJ:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bJ = jo
	goto cK
cL:
	jq = m.G0
	en = jq - 16
	m.G0 = en
	I = en
	goto cM
cN:
	m.StepsLeft = b - 1
	sC = Fn12443(m)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		ep = t
		gB = de
		eq = 0
		goto l
	}
	df = sC
	goto cO
cP:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(t))) = df
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bh
	bK = I + 8
	goto cQ
cR:
	bL = 1
	m.StepsLeft = b - 1
	jv = Fn12500(m, bL, 0, bK)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == bL {
		ep = bK
		gB = df
		eq = bL
		goto l
	}
	goto cS
cT:
	sD = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + 16
	gC = sD
	goto k
an:
	jJ = base.B2i32(r == -1)
	if r == -1 {
		fI = jJ
		cD = H
		dq = r
		cE = W
		cF = e
		goto bh
	}
	gD = 1000000000
	gE = base.I64_div_u_s(r, gD)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gE
	sE = r - gE*gD
	*(*uint32)(unsafe.Add(a, uint32(c)+104)) = uint32(sE)
	aA = int32(*(*int16)(unsafe.Add(a, _consts[80])))
	if aA != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	p = -1
c:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_s(p)
	v = p
	w = H
	s = r
	x = W
	goto b
cU:
	if -2 < aA {
		goto cV
	}
	switch aA&255 - 1 {
	case 0:
		er = 200809
		goto cW
	case 1:
		goto cX
	default:
	case 3:
		goto cY
	case 5, 6:
		goto cZ
	case 9:
		goto c0
	case 10:
		goto c1
	}
cV:
	er = aA
cW:
	p = er
	goto c
c0:
	p = 0
	goto c
cZ:
	p = 1
	goto c
c1:
	p = 2147483647
	goto c
cY:
	p = 65536
	goto c
cX:
	p = 131072
	goto c
ap:
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	es = 0
	et = base.B2i32(bN&1 == es)
	if et == es {
		goto c2
	}
	m.StepsLeft = b - 1
	jL = Fn10005(m, bN)
	a = m.M
	b = m.StepsLeft
	eu = jL
c3:
	X = base.B2i32(eu != aB)
	Y = et
	goto aq
c2:
	eu = bN<<8 | 14
	goto c3
ar:
	if X != 0 {
		aF = aB
		goto aw
	}
	aC = c + 48
	goto as
at:
	jO = m.G1
	if jO == 2 {
		goto c4
	}
	o = aC
	dg = 0
c5:
	jU = m.G1
	if jU == 2 {
		goto c6
	}
	ew = 0
c7:
	j1 = m.G1
	if j1 != 0 {
		goto c8
	}
	ex = 0
c9:
	j2 = m.G1
	if j2 == 0 {
		goto da
	}
db:
	j3 = m.G1
	ey = 0
	if base.B2i32(j3 == ey)|base.B2i32(ew == ey) != 0 {
		goto dc
	}
	dh = dg
dd:
	j5 = m.G1
	if j5 == 0 {
		goto de
	}
df:
	j7 = m.G1
	if j7 == 0 {
		goto dg
	}
dh:
	j8 = m.G1
	if j8 == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ki = m.G1
	if ki == 1 {
		f = aC
		g = X
		k = P
		h = Y
		i = e
		j = 4
		goto a
	}
	aE = aD
	goto au
c4:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 12
	jS = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(ev)))
	sF = *(*int64)(unsafe.Add(a, uint32(ev)+4))
	o = jT
	dg = sF
	goto c5
dj:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = o
	*(*int64)(unsafe.Add(a, uint32(ez)+4)) = dg
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	aD = 0
	goto e
c6:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ew = j0
	goto c7
c8:
	ex = 1
	goto c9
da:
	switch ex {
	case 0:
	case 1:
		goto df
	default:
		goto dh
	}
	goto db
dc:
	m.StepsLeft = b - 1
	sG = Fn12443(m)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto dj
	}
	dh = sG
	goto dd
de:
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gF
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gF
	gG = 1000000000
	gH = base.I64_div_u_s(dh, gG)
	*(*int64)(unsafe.Add(a, uint32(o))) = gH
	j6 = base.I32_div_u_s(base.I32_wrap_i64(dh-gH*gG), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(j6)
	aD = 0
	goto e
dg:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(o))) = bi
	aD = 0
	goto e
di:
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	aD = -1
	goto e
av:
	if aE != 0 {
		fP = aE
		cJ = X
		dr = P
		cK = Y
		cL = e
		goto bn
	}
	sH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	sI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	di = sH + sI
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = di
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	sK = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bO = base.I32_wrap_i64(sJ + sK)
	eA = base.B2i32(bO < 1000000)
	if eA == 0 {
		goto dk
	}
	eB = bO
dl:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1000000000
	eC = eB * 1000
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eC
	v = eC
	w = eA
	s = di
	x = Y
	goto b
dk:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = di + 1
	eB = bO - 1000000
	goto dl
ax:
	bP = *(*int32)(unsafe.Add(a, _consts[82]))
	eD = 0
	eE = base.B2i32(bP&1 == eD)
	if eE == eD {
		goto dm
	}
	m.StepsLeft = b - 1
	kl = Fn10005(m, bP)
	a = m.M
	b = m.StepsLeft
	eF = kl
dn:
	Z = base.B2i32(eF != aF)
	aa = eE
	goto ay
dm:
	eF = bP<<8 | 14
	goto dn
az:
	if Z != 0 {
		ab = aF
		bk = P
		goto aE
	}
	aG = c + 48
	goto aA
aB:
	eG = 0
	ko = m.G1
	if ko == 2 {
		goto do
	}
	u = aG
	eH = eG
	dj = 0
dp:
	kv = m.G1
	if kv == 2 {
		goto dq
	}
	bR = eG
dr:
	kC = m.G1
	if kC == 0 {
		goto ds
	}
	J = eH
dt:
	kE = m.G1
	eJ = 0
	if base.B2i32(kE == eJ)|base.B2i32(bR == eJ) != 0 {
		goto du
	}
	dk = dj
dv:
	kG = m.G1
	if kG == 0 {
		goto dw
	}
	bS = u
dx:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(bR == 1) != 0 {
		goto dy
	}
dz:
	kK = m.G1
	if kK == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kU = m.G1
	if kU == 1 {
		f = aG
		g = Z
		k = P
		h = aa
		i = e
		j = 5
		goto a
	}
	aj = gJ
	goto aC
do:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 16
	ks = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	sL = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	u = kt
	eH = ku
	dj = sL
	goto dp
n:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = eL
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eK
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = J
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = gI
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 16
	gJ = 0
	goto m
dq:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	bR = kB
	goto dr
ds:
	kD = m.G0
	eI = kD - 16
	m.G0 = eI
	J = eI
	goto dt
du:
	m.StepsLeft = b - 1
	sM = Fn12443(m)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		eK = u
		gI = dj
		eL = 0
		goto n
	}
	dk = sM
	goto dv
dw:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(u))) = dk
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bj
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bj
	bS = J + 8
	goto dx
dy:
	bT = 1
	m.StepsLeft = b - 1
	kI = Fn12500(m, bT, 0, bS)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == bT {
		eK = bS
		gI = dk
		eL = bT
		goto n
	}
	goto dz
dA:
	sN = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + 16
	gJ = sN
	goto m
aD:
	kW = base.B2i32(aj == -1)
	if aj == -1 {
		fW = kW
		cP = Z
		ds = aj
		cQ = aa
		cR = e
		goto bt
	}
	gK = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ak = 1000000000
	gL = base.I64_div_u_s(gK, ak)
	gM = *(*int64)(unsafe.Add(a, uint32(c)+48))
	gN = base.I64_div_u_s(gM, ak)
	gO = gL + gN
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gO
	dl = gK - gL*ak + (gM - gN*ak)
	eM = base.I32_wrap_i64(dl)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eM
	eN = base.B2i32(uint64(dl) < uint64(ak))
	if eN == 0 {
		goto dB
	}
dC:
	aH = int32(*(*int16)(unsafe.Add(a, _consts[80])))
	if aH != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	q = -1
d:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_s(q)
	v = q
	w = eN
	s = dl
	x = aa
	goto b
dB:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gO + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eM - 1000000000
	goto dC
dD:
	if -2 < aH {
		goto dE
	}
	switch aH&255 - 1 {
	case 0:
		eO = 200809
		goto dF
	case 1:
		goto dG
	default:
	case 3:
		goto dH
	case 5, 6:
		goto dI
	case 9:
		goto dJ
	case 10:
		goto dK
	}
dE:
	eO = aH
dF:
	q = eO
	goto d
dJ:
	q = 0
	goto d
dI:
	q = 1
	goto d
dK:
	q = 2147483647
	goto d
dH:
	q = 65536
	goto d
dG:
	q = 131072
	goto d
aF:
	bV = *(*int32)(unsafe.Add(a, _consts[83]))
	eP = 0
	bW = base.B2i32(bV&1 == eP)
	if bW == eP {
		goto dL
	}
	m.StepsLeft = b - 1
	kY = Fn10005(m, bV)
	a = m.M
	b = m.StepsLeft
	bX = kY
dM:
	eQ = base.B2i32(bX != ab)
	if bX != ab {
		b7 = ab
		aQ = eQ
		bl = bk
		aR = bW
		goto aT
	}
	kZ = 28749812
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	bY = kZ
	aI = eQ
	aJ = bW
	goto aG
dL:
	bX = bV<<8 | 14
	goto dM
aH:
	bZ = 0
	k1 = m.G1
	if k1 == 2 {
		goto dN
	}
	eS = bZ
	eT = bZ
dO:
	k8 = m.G1
	if k8 == 2 {
		goto dP
	}
	eU = bZ
dQ:
	lf = m.G1
	if lf == 0 {
		goto dR
	}
	b0 = eS
	aL = eT
dS:
	lh = m.G1
	eV = 0
	if base.B2i32(lh == eV)|base.B2i32(eU == eV) != 0 {
		goto dT
	}
dU:
	lk = m.G1
	if lk == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lu = m.G1
	if lu == 1 {
		f = bY
		g = aI
		k = bk
		h = aJ
		i = e
		j = 6
		goto a
	}
	z = gP
	goto aI
dN:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 8
	k5 = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(eR)))
	k7 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = k7
	eT = k6
	goto dO
dW:
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = 0
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 4
	lq = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aL
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = b0
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 8
	gP = 0
	goto o
dP:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	eU = le
	goto dQ
dR:
	lg = m.G0
	aK = lg - 16
	m.G0 = aK
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 0
	b0 = aK + 8
	aL = aK
	goto dS
dT:
	eW = 1
	m.StepsLeft = b - 1
	li = Fn12500(m, eW, 0, b0)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == eW {
		goto dW
	}
	goto dU
dV:
	sO = *(*int64)(unsafe.Add(a, _consts[84]))
	sP = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	m.G0 = aL + 16
	gP = sP - sO
	goto o
aJ:
	eY = base.B2i32(z == -1)
	if z == -1 {
		f3 = eY
		cV = aI
		dt = z
		cW = aJ
		cX = e
		goto bz
	}
	dm = 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dm
	gQ = base.I64_div_u_s(z, dm)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gQ
	sQ = z - gQ*dm
	*(*uint32)(unsafe.Add(a, uint32(c)+104)) = uint32(sQ)
	eZ = eY
	goto aK
aL:
	aM = c + 96
	aN = c + 48
	aO = c + 80
	goto aM
aN:
	m.StepsLeft = b - 1
	ly = Fn8340(m, aM, aN, aO, e)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		f = aM
		g = aN
		k = s
		h = aO
		i = e
		j = 7
		goto a
	}
	b1 = ly
	goto aO
aP:
	m.G0 = c + 112
	m.StepsLeft = b
	return b1
aQ:
	e0 = 0
	lC = m.G1
	if lC == 2 {
		goto dX
	}
	ae = K
	b3 = 20
	e1 = e0
dY:
	lK = m.G1
	if lK == 2 {
		goto dZ
	}
	b4 = e0
d0:
	lR = m.G1
	lS = m.G1
	if lS != 0 {
		goto d1
	}
	aP = base.B2i32(ae != 10)
d2:
	if aP != 0 {
		goto d3
	}
	e2 = 1
d4:
	if e2 != 0 {
		goto d5
	}
d6:
	lW = m.G1
	if lW == 0 {
		goto d7
	}
	b5 = aP
d8:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(b4 == 1) != 0 {
		goto d9
	}
ea:
	l3 = m.G1
	if l3 == 0 {
		goto eb
	}
ec:
	md = m.G1
	if md == 1 {
		f = K
		g = ac
		k = al
		h = ad
		i = e
		j = 8
		goto a
	}
	goto aR
dX:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 12
	lG = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(lG)))
	lH = *(*int32)(unsafe.Add(a, uint32(b2)))
	lI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ae = lH
	b3 = lI
	e1 = lJ
	goto dY
p:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = e7
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ae
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = e6
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 12
	goto ec
dZ:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	b4 = lQ
	goto d0
d1:
	aP = e1
	goto d2
d3:
	e2 = lR
	goto d4
d5:
	lT = m.G1
	e3 = 0
	if base.B2i32(lT == e3)|base.B2i32(b4 == e3) != 0 {
		goto ed
	}
ee:
	lV = m.G1
	if lV == 0 {
		goto ef
	}
	goto d6
ed:
	e4 = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281064, e4)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		e6 = aP
		e7 = e4
		goto p
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	lX = Fn5127(m, ae)
	a = m.M
	b = m.StepsLeft
	b5 = lX
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn5126(m, ae, b5, b3)
	a = m.M
	b = m.StepsLeft
	e5 = 1
	lZ = m.G1
	if lZ == e5 {
		e6 = b5
		e7 = e5
		goto p
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	aS = c + 16
	goto aV
aW:
	aT = 0
	mh = m.G1
	if mh == 2 {
		goto eg
	}
	b8 = 25366660
	aU = aS
	e8 = aT
	b9 = aT
	e9 = aT
eh:
	mr = m.G1
	if mr == 2 {
		goto ei
	}
	ca = aT
ej:
	my = m.G1
	if my == 0 {
		goto ek
	}
	cc = e8
	cd = e9
el:
	mz = m.G1
	fb = 0
	if base.B2i32(mz == fb)|base.B2i32(ca == fb) != 0 {
		goto em
	}
	L = cc
en:
	mC = m.G1
	if mC == 0 {
		goto eo
	}
	ce = b9
ep:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(ca == 1) != 0 {
		goto eq
	}
er:
	mH = m.G1
	if mH == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mR = m.G1
	if mR == 1 {
		f = aS
		g = aQ
		k = bl
		h = aR
		i = e
		j = 9
		goto a
	}
	aV = fi
	goto aX
eg:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(af)))
	mn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(af)+12))
	mp = *(*int32)(unsafe.Add(a, uint32(af)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b8 = mm
	aU = mq
	e8 = mn
	b9 = mo
	e9 = mp
	goto eh
r:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = fh
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = b8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = fg
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cd
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 20
	fi = 0
	goto q
ei:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	ca = mx
	goto ej
ek:
	fa = m.G0
	cb = fa - 16
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aU
	cc = fa
	cd = cb
	goto el
em:
	m.StepsLeft = b - 1
	mA = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		ff = cc
		fg = b9
		fh = 0
		goto r
	}
	L = mA
	goto en
eo:
	fc = L + 16
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if mD&32 != 0 {
		goto et
	}
	fd = fc
eu:
	ce = fd
	goto ep
et:
	mE = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = mE
	goto eu
eq:
	m.StepsLeft = b - 1
	Fn9413(m, L, ce, b8, aU)
	a = m.M
	b = m.StepsLeft
	fe = 1
	mG = m.G1
	if mG == fe {
		ff = L
		fg = ce
		fh = fe
		goto r
	}
	goto er
es:
	m.G0 = cd + 16
	fi = L
	goto q
aY:
	mT = m.G1
	if mT == 2 {
		goto ev
	}
	aW = 28
	cf = aV
ew:
	m0 = m.G1
	if m0 == 2 {
		goto ex
	}
	cg = 0
ey:
	m7 = m.G1
	fk = 0
	if base.B2i32(m7 == fk)|base.B2i32(cg == fk) != 0 {
		goto ez
	}
	ch = aW
eA:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(cg == 1) != 0 {
		goto eB
	}
eC:
	nc = m.G1
	if nc == 0 {
		goto eD
	}
eE:
	nm = m.G1
	if nm == 1 {
		f = aV
		g = aQ
		k = bl
		h = aR
		i = e
		j = 10
		goto a
	}
	goto aZ
ev:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 8
	mX = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(fj)))
	mZ = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	aW = mY
	cf = mZ
	goto ew
s:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = fn
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fm
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = cf
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 8
	goto eE
ex:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	cg = m6
	goto ey
ez:
	m.StepsLeft = b - 1
	m8 = Fn5211(m, aW, cf)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		fm = aW
		fn = 0
		goto s
	}
	ch = m8
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn5257(m, ch)
	a = m.M
	b = m.StepsLeft
	fl = 1
	nb = m.G1
	if nb == fl {
		fm = ch
		fn = fl
		goto s
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	fp = 2
	np = m.G1
	if np == fp {
		goto eF
	}
	aY = aX
	cm = 1
	cn = fp
eG:
	nx = m.G1
	if nx == 2 {
		goto eH
	}
	co = 0
eI:
	nE = m.G1
	fq = 0
	if base.B2i32(nE == fq)|base.B2i32(co == fq) != 0 {
		goto eJ
	}
	cp = aY
eK:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(co == 1) != 0 {
		goto eL
	}
eM:
	nJ = m.G1
	if nJ == 0 {
		goto eN
	}
eO:
	nT = m.G1
	if nT == 1 {
		f = aX
		g = ci
		k = dn
		h = cj
		i = ck
		j = 11
		goto a
	}
	goto a3
eF:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 12
	nt = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(cl)))
	nv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	aY = nu
	cm = nv
	cn = nw
	goto eG
t:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = ft
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fs
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = cn
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 12
	goto eO
eH:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	co = nD
	goto eI
eJ:
	m.StepsLeft = b - 1
	nF = Fn10851(m, aY, cm, cn)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		fs = aY
		ft = 0
		goto t
	}
	cp = nF
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn5257(m, cp)
	a = m.M
	b = m.StepsLeft
	fr = 1
	nI = m.G1
	if nI == fr {
		fs = cp
		ft = fr
		goto t
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	nW = *(*int32)(unsafe.Add(a, _consts[74]))
	aZ = nW
	goto a7
a8:
	nY = m.G1
	if nY == 2 {
		goto eP
	}
	a0 = aZ
	cu = 25170201
eQ:
	n5 = m.G1
	if n5 == 2 {
		goto eR
	}
	cv = 0
eS:
	oc = m.G1
	fw = 0
	if base.B2i32(oc == fw)|base.B2i32(cv == fw) != 0 {
		goto eT
	}
	cw = a0
eU:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(cv == 1) != 0 {
		goto eV
	}
eW:
	oh = m.G1
	if oh == 0 {
		goto eX
	}
eY:
	or = m.G1
	if or == 1 {
		f = aZ
		g = cr
		k = do
		h = cs
		i = ct
		j = 12
		goto a
	}
	goto a9
eP:
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 - 8
	n2 = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = *(*int32)(unsafe.Add(a, uint32(fv)))
	n4 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	a0 = n3
	cu = n4
	goto eQ
u:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = fz
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fy
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = cu
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 8
	goto eY
eR:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	cv = ob
	goto eS
eT:
	m.StepsLeft = b - 1
	od = Fn5209(m, a0, cu)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		fy = a0
		fz = 0
		goto u
	}
	cw = od
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn5257(m, cw)
	a = m.M
	b = m.StepsLeft
	fx = 1
	og = m.G1
	if og == fx {
		fy = cw
		fz = fx
		goto u
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ou = *(*int32)(unsafe.Add(a, _consts[74]))
	a1 = ou
	goto bd
be:
	ow = m.G1
	if ow == 2 {
		goto eZ
	}
	a2 = a1
	cA = 25267468
e0:
	oD = m.G1
	if oD == 2 {
		goto e1
	}
	cB = 0
e2:
	oK = m.G1
	fD = 0
	if base.B2i32(oK == fD)|base.B2i32(cB == fD) != 0 {
		goto e3
	}
	cC = a2
e4:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(cB == 1) != 0 {
		goto e5
	}
e6:
	oP = m.G1
	if oP == 0 {
		goto e7
	}
e8:
	oZ = m.G1
	if oZ == 1 {
		f = a1
		g = cx
		k = dp
		h = cy
		i = cz
		j = 13
		goto a
	}
	goto bf
eZ:
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz - 8
	oA = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(oA)))
	oB = *(*int32)(unsafe.Add(a, uint32(fC)))
	oC = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	a2 = oB
	cA = oC
	goto e0
v:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = fG
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fF
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = cA
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 8
	goto e8
e1:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	cB = oJ
	goto e2
e3:
	m.StepsLeft = b - 1
	oL = Fn5209(m, a2, cA)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		fF = a2
		fG = 0
		goto v
	}
	cC = oL
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn5257(m, cC)
	a = m.M
	b = m.StepsLeft
	fE = 1
	oO = m.G1
	if oO == fE {
		fF = cC
		fG = fE
		goto v
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	o2 = *(*int32)(unsafe.Add(a, _consts[74]))
	a3 = o2
	goto bj
bk:
	o4 = m.G1
	if o4 == 2 {
		goto e9
	}
	a4 = a3
	cG = 25198278
fa:
	pb = m.G1
	if pb == 2 {
		goto fb
	}
	cH = 0
fc:
	pi = m.G1
	fK = 0
	if base.B2i32(pi == fK)|base.B2i32(cH == fK) != 0 {
		goto fd
	}
	cI = a4
fe:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(cH == 1) != 0 {
		goto ff
	}
fg:
	pn = m.G1
	if pn == 0 {
		goto fh
	}
fi:
	px = m.G1
	if px == 1 {
		f = a3
		g = cD
		k = dq
		h = cE
		i = cF
		j = 14
		goto a
	}
	goto bl
e9:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 8
	o8 = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	pa = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	a4 = o9
	cG = pa
	goto fa
w:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = fN
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = cG
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 8
	goto fi
fb:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	cH = ph
	goto fc
fd:
	m.StepsLeft = b - 1
	pj = Fn5209(m, a4, cG)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		fM = a4
		fN = 0
		goto w
	}
	cI = pj
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn5257(m, cI)
	a = m.M
	b = m.StepsLeft
	fL = 1
	pm = m.G1
	if pm == fL {
		fM = cI
		fN = fL
		goto w
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	pA = *(*int32)(unsafe.Add(a, _consts[74]))
	a5 = pA
	goto bp
bq:
	pC = m.G1
	if pC == 2 {
		goto fj
	}
	a6 = a5
	cM = 25274885
fk:
	pJ = m.G1
	if pJ == 2 {
		goto fl
	}
	cN = 0
fm:
	pQ = m.G1
	fR = 0
	if base.B2i32(pQ == fR)|base.B2i32(cN == fR) != 0 {
		goto fn
	}
	cO = a6
fo:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(cN == 1) != 0 {
		goto fp
	}
fq:
	pV = m.G1
	if pV == 0 {
		goto fr
	}
fs:
	p5 = m.G1
	if p5 == 1 {
		f = a5
		g = cJ
		k = dr
		h = cK
		i = cL
		j = 15
		goto a
	}
	goto br
fj:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 8
	pG = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(fQ)))
	pI = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	a6 = pH
	cM = pI
	goto fk
x:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = fU
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fT
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = cM
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 8
	goto fs
fl:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	cN = pP
	goto fm
fn:
	m.StepsLeft = b - 1
	pR = Fn5209(m, a6, cM)
	a = m.M
	b = m.StepsLeft
	pS = m.G1
	if pS == 1 {
		fT = a6
		fU = 0
		goto x
	}
	cO = pR
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn5257(m, cO)
	a = m.M
	b = m.StepsLeft
	fS = 1
	pU = m.G1
	if pU == fS {
		fT = cO
		fU = fS
		goto x
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	p8 = *(*int32)(unsafe.Add(a, _consts[74]))
	a7 = p8
	goto bv
bw:
	qa = m.G1
	if qa == 2 {
		goto ft
	}
	a8 = a7
	cS = 25198278
fu:
	qh = m.G1
	if qh == 2 {
		goto fv
	}
	cT = 0
fw:
	qo = m.G1
	fY = 0
	if base.B2i32(qo == fY)|base.B2i32(cT == fY) != 0 {
		goto fx
	}
	cU = a8
fy:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(cT == 1) != 0 {
		goto fz
	}
fA:
	qt = m.G1
	if qt == 0 {
		goto fB
	}
fC:
	qD = m.G1
	if qD == 1 {
		f = a7
		g = cP
		k = ds
		h = cQ
		i = cR
		j = 16
		goto a
	}
	goto bx
ft:
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd - 8
	qe = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(qe)))
	qf = *(*int32)(unsafe.Add(a, uint32(fX)))
	qg = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	a8 = qf
	cS = qg
	goto fu
y:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = f1
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f0
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = cS
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 8
	goto fC
fv:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 4
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	cT = qn
	goto fw
fx:
	m.StepsLeft = b - 1
	qp = Fn5209(m, a8, cS)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		f0 = a8
		f1 = 0
		goto y
	}
	cU = qp
	goto fy
fz:
	m.StepsLeft = b - 1
	Fn5257(m, cU)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	qs = m.G1
	if qs == fZ {
		f0 = cU
		f1 = fZ
		goto y
	}
	goto fA
fB:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	qG = *(*int32)(unsafe.Add(a, _consts[74]))
	a9 = qG
	goto bB
bC:
	qI = m.G1
	if qI == 2 {
		goto fD
	}
	ba = a9
	cY = 25243028
fE:
	qP = m.G1
	if qP == 2 {
		goto fF
	}
	cZ = 0
fG:
	qW = m.G1
	f5 = 0
	if base.B2i32(qW == f5)|base.B2i32(cZ == f5) != 0 {
		goto fH
	}
	c0 = ba
fI:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(cZ == 1) != 0 {
		goto fJ
	}
fK:
	q1 = m.G1
	if q1 == 0 {
		goto fL
	}
fM:
	rb = m.G1
	if rb == 1 {
		f = a9
		g = cV
		k = dt
		h = cW
		i = cX
		j = 17
		goto a
	}
	goto bD
fD:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 8
	qM = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(f4)))
	qO = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	ba = qN
	cY = qO
	goto fE
z:
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = f8
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 + 4
	q7 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f7
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = cY
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + 8
	goto fM
fF:
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS - 4
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	cZ = qV
	goto fG
fH:
	m.StepsLeft = b - 1
	qX = Fn5209(m, ba, cY)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		f7 = ba
		f8 = 0
		goto z
	}
	c0 = qX
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn5257(m, c0)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	q0 = m.G1
	if q0 == f6 {
		f7 = c0
		f8 = f6
		goto z
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	re = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	bc = re
	goto bH
bI:
	bd = 0
	rg = m.G1
	if rg == 2 {
		goto fN
	}
	c3 = 25366660
	be = c
	gb = bd
	c4 = bd
	gc = bd
fO:
	rq = m.G1
	if rq == 2 {
		goto fP
	}
	c5 = bd
fQ:
	rx = m.G1
	if rx == 0 {
		goto fR
	}
	c7 = gb
	c8 = gc
fS:
	ry = m.G1
	ge = 0
	if base.B2i32(ry == ge)|base.B2i32(c5 == ge) != 0 {
		goto fT
	}
	N = c7
fU:
	rB = m.G1
	if rB == 0 {
		goto fV
	}
	c9 = c4
fW:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(c5 == 1) != 0 {
		goto fX
	}
fY:
	rG = m.G1
	if rG == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rQ = m.G1
	if rQ == 1 {
		f = bb
		g = bc
		k = du
		h = c1
		i = c2
		j = 18
		goto a
	}
	da = gl
	goto bJ
fN:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 20
	rk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(ah)))
	rm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	rp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c3 = rl
	be = rp
	gb = rm
	c4 = rn
	gc = ro
	goto fO
B:
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = gk
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL + 4
	rM = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = c8
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 20
	gl = 0
	goto A
fP:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	c5 = rw
	goto fQ
fR:
	gd = m.G0
	c6 = gd - 16
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = be
	c7 = gd
	c8 = c6
	goto fS
fT:
	m.StepsLeft = b - 1
	rz = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	rA = m.G1
	if rA == 1 {
		gi = c7
		gj = c4
		gk = 0
		goto B
	}
	N = rz
	goto fU
fV:
	gf = N + 16
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if rC&32 != 0 {
		goto f0
	}
	gg = gf
f1:
	c9 = gg
	goto fW
f0:
	rD = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = rD
	goto f1
fX:
	m.StepsLeft = b - 1
	Fn9413(m, N, c9, c3, be)
	a = m.M
	b = m.StepsLeft
	gh = 1
	rF = m.G1
	if rF == gh {
		gi = N
		gj = c9
		gk = gh
		goto B
	}
	goto fY
fZ:
	m.G0 = c8 + 16
	gl = N
	goto A
bK:
	rS = m.G1
	if rS == 2 {
		goto f2
	}
	bf = bc
	db = da
f3:
	rZ = m.G1
	if rZ == 2 {
		goto f4
	}
	dc = 0
f5:
	r6 = m.G1
	gn = 0
	if base.B2i32(r6 == gn)|base.B2i32(dc == gn) != 0 {
		goto f6
	}
	dd = bf
f7:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(dc == 1) != 0 {
		goto f8
	}
f9:
	sb = m.G1
	if sb == 0 {
		goto ga
	}
gb:
	sl = m.G1
	if sl == 1 {
		f = da
		g = bc
		k = du
		h = c1
		i = c2
		j = 19
		goto a
	}
	goto bL
f2:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 8
	rW = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(gm)))
	rY = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	bf = rX
	db = rY
	goto f3
C:
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = gr
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 4
	sh = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gq
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = db
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk + 8
	goto gb
f4:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	dc = r5
	goto f5
f6:
	m.StepsLeft = b - 1
	r7 = Fn5211(m, bf, db)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == 1 {
		gq = bf
		gr = 0
		goto C
	}
	dd = r7
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn5257(m, dd)
	a = m.M
	b = m.StepsLeft
	gp = 1
	sa = m.G1
	if sa == gp {
		gq = dd
		gr = gp
		goto C
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hn, ho, hp, hq, hr, z, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, hD, hE, hF, Q, C, d, dx, dy, dz, aN, dA, U, V, aO int32
	var W, X, Y, hG, hH, hI, hJ, hK, hL, hM, g, hN, hO, dB, al, c int32
	var bM, hP, aP, bN, hQ, hR, bO, hS, dC, dD, dE, dF, hT, bP, hU, aQ int32
	var bQ, bR, hV, dG, dH, dI, dJ, hW, am, L, hX, dK, dL, hY, dM, aR int32
	var G, bS, ae, an, hZ, h0, aS, h1, h2, h3, h4, bT, h5, aT, Z, h6 int32
	var dN, dO, dP, dQ, dR, h7, dS, h8, h9, bU, ia, aa, ib, aU, ic, id int32
	var ie, ig, ih, dT, ii, ij, dU, dV, ik, il, im, in, io, ip, iq, dW int32
	var ir, dX, dY, dZ, ao, aV, is, bV, aW, bW, d0, d1, d2, it, iu, iv int32
	var iw, ix, d3, iy, iz, iA, iB, d4, iC, iD, d5, iE, iF, d6, bX, iG int32
	var iH, iI, iJ, iK, iL, iM, d7, iN, iO, iP, d8, d9, iQ, aX, iR, ea int32
	var bY, iS, aY, iT, iU, iV, iW, iX, ap, iY, iZ, i0, i1, i2, af, bZ int32
	var b0, eb, ec, i3, i4, i5, i6, i7, i8, i9, b1, ja, jb, ed, jc, ag int32
	var aZ, jd, ee, a0, a1, je, ef, jf, jg, eg, eh, jh, ji, ei, jj, ej int32
	var jk, ek, el, em, jl, jm, jn, jo, jp, jq, aq, jr, js, jt, en, ju int32
	var b2, jv, a2, a3, jw, eo, y, A, ep, N, b3, e, ar, D, a4, as int32
	var E, at, jx, jy, a5, jz, a6, jA, au, jB, jC, jD, jE, jF, a7, jG int32
	var jH, jI, jJ, a8, eq, er, es, jK, jL, jM, jN, jO, jP, jQ, et, jR int32
	var jS, b4, eu, ev, ew, ex, ey, jT, a9, jU, ez, ba, eA, bb, jV, eB int32
	var jW, eC, eD, eE, eF, eG, jX, b5, b6, jY, eH, b7, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, bc, j7, j8, j9, ka, eI, kb, b8, kc, kd, b9, ke int32
	var kf, kg, kh, ki, eJ, kj, ca, eK, av, kk, kl, bd, aw, eL, be, eM int32
	var bf, bg, cb, km, kn, ko, cc, kp, kq, eN, kr, cd, eO, ks, eP, kt int32
	var eQ, ce, ab, cf, ku, cg, kv, bh, kw, kx, ky, kz, kA, eR, kB, kC int32
	var eS, eT, kD, kE, kF, kG, kH, kI, kJ, eU, kK, eV, eW, eX, ax, bi int32
	var kL, ch, bj, ci, eY, eZ, e0, kM, kN, kO, kP, kQ, e1, kR, kS, kT int32
	var kU, e2, kV, kW, e3, kX, kY, e4, cj, kZ, k0, k1, k2, k3, k4, k5 int32
	var e5, k6, k7, k8, e6, k9, ck, la, cl, e7, e8, e9, fa, fb, ah, f int32
	var h, H, R, lb, lc, S, ld, fc, le, lf, cm, lg, fd, lh, I, li int32
	var fe, lj, ff, fg, fh, cn, fi, fj, co, cp, lk, ll, lm, cq, ln, fk int32
	var T, lo, fl, fm, fn, fo, fp, cr, fq, bk, cs, lp, fr, lq, fs, bl int32
	var bm, ac, lr, bn, ls, ft, lt, lu, lv, lw, lx, bo, ly, lz, lA, lB int32
	var ct, cu, ay, fu, lC, lD, lE, lF, lG, lH, lI, fv, lJ, lK, cv, cw int32
	var lL, fw, lM, lN, fx, lO, lP, lQ, lR, lS, lT, lU, bp, lV, lW, lX int32
	var fy, lY, fz, lZ, fA, fB, ai, l3, bq, l4, fC, fD, br, bs, az, fE int32
	var bt, fF, l5, l6, fG, l7, fH, fI, cx, bu, l8, fJ, l9, ma, mb, mc int32
	var md, bv, me, mf, mg, mh, cy, cz, aA, fK, mi, mj, mk, ml, mm, mn int32
	var mo, fL, mp, mq, cA, cB, mr, fM, ms, mt, fN, mu, mv, mw, mx, my int32
	var mz, mA, bw, mB, mC, mD, fO, mE, cC, mF, fP, cD, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, mG, fY, mH, fZ, f0, f1, f2, f3, f4, f5, mI, f6 int32
	var cE, bx, ad, by, bz, bA, mJ, mK, bB, mL, f7, bC, bD, mM, cF, mN int32
	var mO, mP, mQ, mR, aj, mS, mT, mU, mV, mW, mX, cG, cH, cI, bE, f8 int32
	var f9, mY, mZ, m0, m1, m2, m3, m4, ga, m5, m6, cJ, gb, cK, cL, m7 int32
	var gc, m8, m9, gd, na, nb, nc, nd, ne, nf, ng, ak, nh, ni, nj, ge int32
	var nk, gf, cM, cN, nl, aB, nm, nn, no, np, nq, aC, nr, ns, nt, nu int32
	var nv, O, bF, gg, gh, gi, nw, nx, ny, nz, nA, nB, nC, gj, nD, cO int32
	var gk, nE, nF, nG, gl, gm, gn, gp, gq, cP, bG, cQ, cR, gr, nH, cS int32
	var nI, nJ, bH, nK, gs, nL, nM, gt, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var nV, aD, nW, nX, nY, gu, nZ, cT, n0, gv, aE, aF, P, aG, aH, aI int32
	var n1, bI, n2, n3, n4, gw, n5, gx, gy, gz, n6, gA, gB, gC, gD, gE int32
	var n7, bJ, n8, cU, n9, oa, ob, oc, od, gF, oe, of, aJ, gG, og, oh int32
	var oi, oj, ok, ol, om, cV, on, oo, gH, aK, gI, op, oq, gJ, or, os int32
	var ot, ou, cW, ov, gK, ow, ox, gL, gM, oy, oz, oA, oB, oC, oD, gN int32
	var oE, oF, oG, oH, oI, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, oJ, gO, oK, oL, oM, oN, oO, gP, oP, oQ, c9, bK, oR, oS, oT int32
	var oU, oV, oW, oX, gQ, oY, oZ, gR, o0, gS, o1, o2, o3, o4, o5, o6 int32
	var o7, o8, gT, o9, pa, pb, pc, pd, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, pe, gU, pf, pg, ph, pi, pj, gV, pk int32
	var pl, dp, bL, pm, pn, po, pp, pq, pr, ps, gW, pt, pu, gX, pv, gY int32
	var pw, px, py, pz, pA, pB, pC, pD, gZ, pE, pF, pG, pH, pI, dq, g0 int32
	var g1, dr, g2, ds, g3, g4, g5, g6, g7, g8, g9, ha, hb, pJ, dt, pK int32
	var pL, pM, pN, pO, hc, pP, pQ, aL, hd, pR, pS, pT, pU, pV, pW, pX int32
	var du, pY, pZ, he, aM, hf, p0, p1, hg, p2, p3, p4, p5, dv, p6, hh int32
	var p7, p8, hi, hj, p9, qa, qb, qc, qd, qe, hk, qf, qg, qh, qi, qj int32
	var J, K, qk, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, ql, qm, qn, qo, qp, qq, B, qr, qs, qt int32
	var dw, hl, hm int64
	_ = jf
	F = 0
	hn = m.G1
	if hn == 2 {
		goto A
	}
	Q = l0
	C = l1
	d = l2
	dx = F
	dy = F
	dz = F
	aN = F
	dA = F
	U = F
	V = F
	aO = F
	W = F
	X = F
	Y = F
B:
	hG = m.G1
	if hG == 2 {
		goto C
	}
	g = F
D:
	hN = m.G1
	if hN == 0 {
		goto E
	}
	al = dx
	c = dz
	bM = dA
F:
	hP = m.G1
	if hP == 0 {
		goto G
	}
	aQ = al
	bQ = dy
	bR = bM
H:
	hV = m.G1
	if hV == 0 {
		goto I
	}
	aR = aQ
	G = bQ
	bS = aN
	ae = bR
	an = aO
J:
	hZ = m.G1
	if hZ == 0 {
		goto K
	}
	aT = aR
	Z = bS
L:
	h6 = m.G1
	if h6 == 0 {
		goto M
	}
N:
	h7 = m.G1
	dS = 0
	if base.B2i32(h7 == dS)|base.B2i32(g == dS) != 0 {
		goto O
	}
	bU = aT
P:
	ia = m.G1
	if ia == 0 {
		J = bU
		K = c
		goto b
	}
	aa = bU
Q:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	aX = aa
S:
	iR = m.G1
	if iR == 0 {
		goto T
	}
	bY = aX
U:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 2) != 0 {
		goto V
	}
	b2 = bY
W:
	jv = m.G1
	if jv == 0 {
		J = b2
		K = c
		goto b
	}
	a2 = b2
	a3 = Z
c:
	jw = m.G1
	if jw == 0 {
		goto X
	}
	eo = a2
	y = W
	A = Y
Y:
	ep = Q
	N = C
	b3 = eo
	e = G
	ar = a3
	D = ae
	a4 = U
	as = V
	E = an
	at = X
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto aa
	}
	a5 = ep
ab:
	jz = m.G1
	if jz == 0 {
		goto ac
	}
	a6 = a5
ad:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
af:
	eI = a6
ag:
	kb = m.G1
	if kb != 0 {
		goto ah
	}
	b8 = base.B2i32(E == 0)
ai:
	kc = m.G1
	if kc == 0 {
		goto aj
	}
	bf = b8
	bg = b3
	cb = ar
ak:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 4) != 0 {
		goto al
	}
	cc = bg
am:
	kp = m.G1
	if kp == 0 {
		goto an
	}
	ce = bf
	ab = cc
	cf = cb
ao:
	ku = m.G1
	if ku != 0 {
		goto ap
	}
	cg = 2
aq:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 5) != 0 {
		goto ar
	}
	ck = ce
as:
	la = m.G1
	if la != 0 {
		goto at
	}
	cl = 0
	if ck != 0 {
		goto au
	}
	e7 = 3
av:
	e8 = cl
	e9 = cl
	fa = cl
	fb = e7
aw:
	ah = e8
	f = e9
	h = cg
	H = fa
	R = fb
d:
	lb = m.G1
	if lb == 0 {
		goto ax
	}
	I = at
ay:
	li = m.G1
	fe = 0
	if I&base.B2i32(li == fe) == fe {
		goto az
	}
	gv = R
	aE = N
	aF = ah
	P = e
	aG = D
	aH = H
	aI = E
aA:
	n1 = m.G1
	if n1 != 0 {
		goto aB
	}
	bI = c + 56
aC:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(g == 11) != 0 {
		goto aD
	}
	gw = bI
aE:
	n5 = m.G1
	if n5 == 0 {
		goto aF
	}
	gz = gw
aG:
	n6 = m.G1
	if n6 == 0 {
		goto aH
	}
	bJ = gz
aI:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(g == 12) != 0 {
		goto aJ
	}
aK:
	oI = m.G1
	if oI == 0 {
		goto aL
	}
	cX = bJ
	cY = aE
	cZ = aF
	c0 = P
	c1 = f
	c2 = aG
	c3 = h
	c4 = aH
	c5 = aI
	c6 = y
	c7 = I
	c8 = A
aM:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(g == 13) != 0 {
		goto aN
	}
aO:
	pd = m.G1
	if pd == 0 {
		goto aP
	}
	da = cX
	db = cY
	dc = d
	dd = cZ
	de = c0
	df = c
	dg = c1
	dh = g
	di = c2
	dj = c3
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
aQ:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(dh == 14) != 0 {
		goto aR
	}
aS:
	pI = m.G1
	if pI == 0 {
		goto aT
	}
	dq = da
	g0 = db
	g1 = dc
	dr = dd
	g2 = de
	ds = df
	g3 = dg
	g4 = dh
	g5 = di
	g6 = dj
	g7 = dk
	g8 = dl
	g9 = dm
	ha = dn
	hb = do
aU:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(g4 == 15) != 0 {
		goto aV
	}
aW:
	qj = m.G1
	if qj == 0 {
		goto aX
	}
	J = dr
	K = ds
b:
	qk = m.G1
	if qk == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 56
	hr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(z)))
	ht = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(z)+32))
	hA = *(*int32)(unsafe.Add(a, uint32(z)+36))
	hB = *(*int32)(unsafe.Add(a, uint32(z)+40))
	hC = *(*int32)(unsafe.Add(a, uint32(z)+44))
	hD = *(*int32)(unsafe.Add(a, uint32(z)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(z)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Q = hs
	C = hF
	d = ht
	dx = hu
	dy = hv
	dz = hw
	aN = hx
	dA = hy
	U = hz
	V = hA
	aO = hB
	W = hC
	X = hD
	Y = hE
	goto B
a:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = x
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = w
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 56
	m.StepsLeft = b
	return 0
C:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	g = hM
	goto D
E:
	hO = m.G0
	dB = hO + -64
	m.G0 = dB
	al = 1
	c = dB
	bM = base.B2i32(C == 0)
	goto F
G:
	if bM != 0 {
		J = al
		K = c
		goto b
	}
	if C&3 != 0 {
		J = al
		K = c
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP&256 != 0 {
		J = al
		K = c
		goto b
	}
	bN = 0
	hQ = base.B2i32(aP&2048 == bN)
	if aP&2048 == bN {
		J = bN
		K = c
		goto b
	}
	hR = m.G0
	bO = hR - 16
	m.G0 = bO
	hS = *(*int32)(unsafe.Add(a, _consts[57]))
	dC = *(*int32)(unsafe.Add(a, _consts[58]))
	if dC != 0 {
		bP = dC
		goto e
	}
	m.StepsLeft = b - 1
	dD = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dD
	dE = 0
	dF = *(*int32)(unsafe.Add(a, uint32(dD+28)))
	if dF == dE {
		bP = dE
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	bP = hT
e:
	hU = *(*int32)(unsafe.Add(a, uint32(hS+44)))
	m.G0 = bO + 16
	aQ = base.B2i32(hU == bP)
	bQ = aP
	bR = hQ
	goto H
I:
	if aQ != 0 {
		cX = Q
		cY = C
		cZ = aQ
		c0 = bQ
		c1 = aN
		c2 = bR
		c3 = U
		c4 = V
		c5 = aO
		c6 = W
		c7 = X
		c8 = Y
		goto aM
	}
	dG = *(*int32)(unsafe.Add(a, _consts[58]))
	if dG != 0 {
		am = dG
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dH
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(dH+28)))
	if dJ == dI {
		am = dI
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	am = hW
f:
	m.StepsLeft = b - 1
	L = Fn12746(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	hX = base.B2i32(L == 0)
	if L == 0 {
		da = Q
		db = C
		dc = d
		dd = hX
		de = L
		df = c
		dg = aN
		dh = g
		di = am
		dj = U
		dk = V
		dl = aO
		dm = W
		dn = X
		do = Y
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(L+12))) = C
	*(*int32)(unsafe.Add(a, uint32(L+60))) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(L+32))) = dK
	dL = 4
	hY = 28476704
	*(*int32)(unsafe.Add(a, uint32(L+dL))) = hY
	dM = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(L))) = dM
	*(*int32)(unsafe.Add(a, _consts[85])) = L
	*(*int32)(unsafe.Add(a, uint32(dM+dL))) = L
	aR = 0
	G = L
	bS = dK
	ae = am
	an = 1
	goto J
K:
	if aR != 0 {
		a2 = aR
		a3 = bS
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[57]))
	aS = *(*int32)(unsafe.Add(a, uint32(h0+32)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aS+328)))
	h2 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if h2 != 0 {
		goto aZ
	}
	bT = 1
a0:
	h5 = base.B2i32(bT == 0)
	if bT == 0 {
		a2 = aS
		a3 = h5
		goto c
	}
	aT = aS
	Z = base.B2i32(aS != ae)
	goto L
aZ:
	h3 = *(*int32)(unsafe.Add(a, uint32(C&-65536)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+36)))
	bT = base.B2i32(h1 == h4)
	goto a0
M:
	if Z != 0 {
		aa = aT
		goto Q
	}
	dN = 28511336
	m.StepsLeft = b - 1
	Fn10084(m, dN)
	a = m.M
	b = m.StepsLeft
	dO = 4
	dP = *(*int32)(unsafe.Add(a, uint32(G+dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dQ+dO))) = dP
	m.StepsLeft = b - 1
	Fn10085(m, dN)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if dR != 0 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn5848(m, G)
	a = m.M
	b = m.StepsLeft
	goto N
a1:
	m.StepsLeft = b - 1
	Fn5848(m, dR)
	a = m.M
	b = m.StepsLeft
	goto a2
O:
	m.StepsLeft = b - 1
	h8 = Fn8470(m, C, d)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		i = Q
		j = C
		k = d
		l = aT
		n = G
		o = c
		p = Z
		q = ae
		r = U
		s = V
		t = an
		u = W
		v = X
		w = Y
		x = 0
		goto a
	}
	bU = h8
	goto P
R:
	aU = 0
	ic = m.G1
	if ic == 2 {
		goto a3
	}
	dU = aU
	dV = aU
a4:
	ik = m.G1
	if ik == 2 {
		goto a5
	}
	dW = aU
a6:
	ir = m.G1
	if ir == 0 {
		goto a7
	}
	dZ = aU
	ao = dU
	aV = dV
a8:
	is = m.G1
	if is == 0 {
		goto a9
	}
ba:
	iD = m.G1
	d5 = 0
	if base.B2i32(iD == d5)|base.B2i32(dW == d5) != 0 {
		goto bb
	}
bc:
	iF = m.G1
	if iF != 0 {
		goto bd
	}
	d6 = 1
be:
	bX = d6
g:
	iG = m.G1
	if iG == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d9 = 1
	iQ = m.G1
	if iQ == d9 {
		i = Q
		j = C
		k = d
		l = aa
		n = G
		o = c
		p = Z
		q = ae
		r = U
		s = V
		t = an
		u = W
		v = X
		w = Y
		x = d9
		goto a
	}
	aX = d8
	goto S
a3:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dT)))
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dU = ii
	dV = ij
	goto a4
bg:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ao
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = aV
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 8
	d8 = 0
	goto h
a5:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dW = iq
	goto a6
a7:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(aa+232)))
	dZ = base.B2i32(dY == dX)
	ao = dX
	aV = dY
	goto a8
a9:
	if dZ != 0 {
		bX = ao
		goto g
	}
	bV = aa + 248
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if aW == 1 {
		bX = ao
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aW
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW == aW {
		goto bi
	}
	d0 = bW
bj:
	*(*int32)(unsafe.Add(a, uint32(bV))) = d0
	if aW != bW {
		goto bh
	}
	d1 = aa - -64
	m.StepsLeft = b - 1
	Fn10084(m, d1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d2 = Fn11142(m)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto bk
	}
bl:
	iw = *(*int32)(unsafe.Add(a, _consts[87]))
	ix = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn11564(m, iw, ix)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d3 = Fn11142(m)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn10085(m, d1)
	a = m.M
	b = m.StepsLeft
	iB = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	d4 = iB + 16
	iC = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = iC | 4
	goto ba
bi:
	d0 = G
	goto bj
bk:
	it = *(*int32)(unsafe.Add(a, uint32(d2+28)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+12)))
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(iu+320))) = uint8(iv)
	goto bl
bm:
	iy = *(*int32)(unsafe.Add(a, uint32(d3+28)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy+12)))
	iA = 0
	*(*uint8)(unsafe.Add(a, uint32(iz+320))) = uint8(iA)
	goto bn
bb:
	m.StepsLeft = b - 1
	Fn10180(m, aV)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto bg
	}
	goto bc
bd:
	d6 = ao
	goto be
bf:
	d8 = bX
	goto h
T:
	ea = base.B2i32(aX == 0)
	if aX == 0 {
		a2 = ea
		a3 = Z
		goto c
	}
	bY = ea
	goto U
V:
	aY = 0
	iT = m.G1
	if iT == 2 {
		goto bo
	}
	af = G
	bZ = d
	b0 = aY
	eb = aY
	ec = aY
bp:
	i3 = m.G1
	if i3 == 2 {
		goto bq
	}
	b1 = aY
br:
	ja = m.G1
	if ja == 0 {
		goto bs
	}
	ag = eb
	aZ = ec
bt:
	jd = m.G1
	if jd == 0 {
		goto bu
	}
	a0 = b0
	a1 = aZ
bv:
	je = m.G1
	ef = 0
	if base.B2i32(je == ef)|base.B2i32(b1 == ef) != 0 {
		goto bw
	}
bx:
	eg = a0
	eh = a1
by:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b1 == 1) != 0 {
		goto bz
	}
	ej = af
bA:
	jk = m.G1
	if jk == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ju = m.G1
	if ju == 1 {
		i = Q
		j = C
		k = d
		l = bY
		n = G
		o = c
		p = Z
		q = ae
		r = U
		s = V
		t = an
		u = W
		v = X
		w = Y
		x = 2
		goto a
	}
	b2 = en
	goto W
bo:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 20
	iX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(ap)))
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	af = iY
	bZ = iZ
	b0 = i2
	eb = i0
	ec = i1
	goto bp
j:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = em
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = af
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = ek
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 20
	en = 0
	goto i
bq:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	b1 = i9
	goto br
bs:
	jb = m.G0
	ed = jb - 16
	m.G0 = ed
	jc = *(*int32)(unsafe.Add(a, uint32(af+60)))
	ag = ed
	aZ = base.B2i32(jc == 1)
	goto bt
bu:
	if aZ != 0 {
		eg = b0
		eh = aZ
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	ee = ag + 4
	a0 = ee
	a1 = ee
	goto bv
bw:
	m.StepsLeft = b - 1
	jf = Fn5301(m, 4050, a1, 4051, a0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		ek = a0
		el = a1
		em = 0
		goto j
	}
	goto bx
bz:
	m.StepsLeft = b - 1
	ji = Fn8475(m, af, bZ)
	a = m.M
	b = m.StepsLeft
	ei = 1
	jj = m.G1
	if jj == ei {
		ek = eg
		el = eh
		em = ei
		goto j
	}
	ej = ji
	goto bA
bB:
	m.G0 = ag + 16
	en = ej
	goto i
X:
	eo = c + 32
	y = c + 40
	A = Q + 80
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	jy = *(*int32)(unsafe.Add(a, _consts[58]))
	a5 = jy
	goto ab
ac:
	if a5 != 0 {
		eI = a5
		goto ag
	}
	a6 = c + 60
	goto ad
ae:
	au = 0
	jB = m.G1
	if jB == 2 {
		goto bC
	}
	a8 = a6
	eq = au
	er = au
	es = au
bD:
	jK = m.G1
	if jK == 2 {
		goto bE
	}
	et = au
bF:
	jR = m.G1
	if jR == 0 {
		goto bG
	}
	ez = au
	ba = eq
	eA = er
	bb = es
bH:
	jV = m.G1
	if jV == 0 {
		goto bI
	}
	b6 = eA
bJ:
	jY = m.G1
	eH = 0
	if base.B2i32(jY == eH)|base.B2i32(et == eH) != 0 {
		goto bK
	}
k:
	j0 = m.G1
	if j0 == 0 {
		goto bL
	}
l:
	ka = m.G1
	if ka == 1 {
		i = a6
		j = N
		k = d
		l = b3
		n = e
		o = c
		p = ar
		q = D
		r = a4
		s = as
		t = E
		u = y
		v = at
		w = A
		x = 3
		goto a
	}
	goto af
bC:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(a7)))
	jH = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = jG
	eq = jJ
	er = jH
	es = jI
	goto bD
bM:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = b7
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ba
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 16
	goto l
bE:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	et = jQ
	goto bF
bG:
	jS = m.G0
	b4 = jS - 16
	m.G0 = b4
	eu = *(*int32)(unsafe.Add(a, _consts[57]))
	ev = *(*int32)(unsafe.Add(a, _consts[58]))
	if ev != 0 {
		a9 = ev
		goto m
	}
	m.StepsLeft = b - 1
	ew = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = ew
	ex = 0
	ey = *(*int32)(unsafe.Add(a, uint32(ew+28)))
	if ey == ex {
		a9 = ex
		goto m
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ey+12)))
	a9 = jT
m:
	jU = *(*int32)(unsafe.Add(a, uint32(eu+44)))
	ez = base.B2i32(a9 != jU)
	ba = b4
	eA = a9
	bb = eu
	goto bH
bI:
	if ez == 0 {
		goto bN
	}
	eD = *(*int32)(unsafe.Add(a, _consts[58]))
	if eD != 0 {
		b5 = eD
		goto n
	}
	m.StepsLeft = b - 1
	eE = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = eE
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(eE+28)))
	if eG == eF {
		b5 = eF
		goto n
	}
	jX = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	b5 = jX
n:
	b6 = b5
	goto bJ
bN:
	eB = bb + 48
	jW = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = jW + 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	goto k
bK:
	b7 = 0
	m.StepsLeft = b - 1
	Fn11488(m, b6, bb, b7, b7, a8)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		goto bM
	}
	goto k
bL:
	m.G0 = ba + 16
	goto l
ah:
	b8 = eI
	goto ai
aj:
	if b8 == 0 {
		goto bO
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[57]))
	dw = *(*int64)(unsafe.Add(a, uint32(A)))
	if dw == 0 {
		goto bP
	}
	ca = eJ + 8
	eK = ca
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(eK)))
	kk = base.B2i32(av == ca)
	if av == ca {
		eM = kk
		goto bR
	}
	hl = *(*int64)(unsafe.Add(a, uint32(av-260)))
	kl = base.B2i32(hl != dw)
	if hl != dw {
		eK = av
		goto bQ
	}
	bd = kl
	aw = av - 268
o:
	eL = base.B2i32(D != aw)
	if eL == 0 {
		goto bS
	}
	if aw != 0 {
		ce = eL
		ab = aw
		cf = bd
		goto ao
	}
	eM = bd
bR:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = hm
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	bf = c + 32
	bg = c + 56
	cb = eM
	goto ak
bO:
	kd = m.G0
	b9 = kd - 16
	m.G0 = b9
	ke = *(*int32)(unsafe.Add(a, _consts[58]))
	if ke == 0 {
		goto bT
	}
bU:
	kg = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg+36)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh+1404)))
	m.G0 = b9 + 16
	bd = ar
	aw = ki
	goto o
bT:
	m.StepsLeft = b - 1
	kf = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = kf
	goto bU
bP:
	kj = *(*int32)(unsafe.Add(a, uint32(eJ+32)))
	bd = ar
	aw = kj
	goto o
bS:
	be = 0
	ah = be
	f = be
	h = 2
	H = be
	R = be
	goto d
al:
	m.StepsLeft = b - 1
	kn = Fn5299(m, 4019, bf, bg)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		i = bf
		j = N
		k = d
		l = bg
		n = e
		o = c
		p = cb
		q = D
		r = a4
		s = as
		t = E
		u = y
		v = at
		w = A
		x = 4
		goto a
	}
	cc = kn
	goto am
an:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eN = cc & -3
	kr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cd = eN | kr
	if cd != 0 {
		goto bV
	}
	eO = kq
bW:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cd != 0 {
		goto bX
	}
	eP = ks
bY:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cd != 0 {
		goto bZ
	}
	eQ = kt
b0:
	ah = base.B2i32(eN != 0)
	f = eP
	h = eO
	H = eQ
	R = 1
	goto d
bV:
	eO = 2
	goto bW
bX:
	eP = 0
	goto bY
bZ:
	eQ = 0
	goto b0
ap:
	cg = a4
	goto aq
ar:
	bh = 0
	kw = m.G1
	if kw == 2 {
		goto b1
	}
	eS = bh
	eT = bh
b2:
	kD = m.G1
	if kD == 2 {
		goto b3
	}
	eU = bh
b4:
	kK = m.G1
	if kK == 0 {
		goto b5
	}
	eX = bh
	ax = eS
	bi = eT
b6:
	kL = m.G1
	if kL == 0 {
		goto b7
	}
b8:
	kW = m.G1
	e3 = 0
	if base.B2i32(kW == e3)|base.B2i32(eU == e3) != 0 {
		goto b9
	}
ca:
	kY = m.G1
	if kY != 0 {
		goto cb
	}
	e4 = 1
cc:
	cj = e4
p:
	kZ = m.G1
	if kZ == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k9 = m.G1
	if k9 == 1 {
		i = ce
		j = N
		k = d
		l = ab
		n = e
		o = c
		p = cf
		q = D
		r = cg
		s = as
		t = E
		u = y
		v = at
		w = A
		x = 5
		goto a
	}
	ck = e6
	goto as
b1:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 8
	kA = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(eR)))
	kC = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = kB
	eT = kC
	goto b2
ce:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = 0
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = ax
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bi
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 8
	e6 = 0
	goto q
b3:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eU = kJ
	goto b4
b5:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, uint32(ab+232)))
	eX = base.B2i32(eW == eV)
	ax = eV
	bi = eW
	goto b6
b7:
	if eX != 0 {
		cj = ax
		goto p
	}
	ch = ab + 248
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if bj == 1 {
		cj = ax
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bj
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == bj {
		goto cg
	}
	eY = ci
ch:
	*(*int32)(unsafe.Add(a, uint32(ch))) = eY
	if bj != ci {
		goto cf
	}
	eZ = ab - -64
	m.StepsLeft = b - 1
	Fn10084(m, eZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e0 = Fn11142(m)
	a = m.M
	b = m.StepsLeft
	if e0 != 0 {
		goto ci
	}
cj:
	kP = *(*int32)(unsafe.Add(a, _consts[87]))
	kQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	Fn11564(m, kP, kQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e1 = Fn11142(m)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	Fn10085(m, eZ)
	a = m.M
	b = m.StepsLeft
	kU = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	e2 = kU + 16
	kV = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = kV | 4
	goto b8
cg:
	eY = e
	goto ch
ci:
	kM = *(*int32)(unsafe.Add(a, uint32(e0+28)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM+12)))
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(kN+320))) = uint8(kO)
	goto cj
ck:
	kR = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR+12)))
	kT = 0
	*(*uint8)(unsafe.Add(a, uint32(kS+320))) = uint8(kT)
	goto cl
b9:
	m.StepsLeft = b - 1
	Fn10180(m, bi)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		goto ce
	}
	goto ca
cb:
	e4 = ax
	goto cc
cd:
	e6 = cj
	goto q
at:
	e8 = ab
	e9 = cf
	fa = as
	fb = ck
	goto aw
au:
	e7 = 2
	goto av
ax:
	lc = *(*int32)(unsafe.Add(a, _consts[58]))
	if lc == 0 {
		goto cm
	}
cn:
	I = base.B2i32(R == 3)
	goto ay
cm:
	S = *(*int32)(unsafe.Add(a, _consts[57]))
	ld = *(*int32)(unsafe.Add(a, uint32(S+184)))
	fc = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if ld != fc {
		goto r
	}
	le = *(*int32)(unsafe.Add(a, uint32(S+188)))
	lf = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if le != lf {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10103(m, S, fc)
	a = m.M
	b = m.StepsLeft
r:
	cm = S + 48
	lg = *(*int32)(unsafe.Add(a, uint32(cm)))
	fd = lg - 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fd
	*(*int32)(unsafe.Add(a, uint32(c+60))) = fd
	lh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if lh == 0 {
		goto co
	}
cp:
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, S+40)
	a = m.M
	b = m.StepsLeft
	goto cp
az:
	lj = m.G1
	if lj == 0 {
		goto cq
	}
	co = R
	cp = ah
cr:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 6) != 0 {
		goto cs
	}
	cq = cp
ct:
	ln = m.G1
	if ln == 0 {
		J = cq
		K = c
		goto b
	}
	fk = co
	T = cq
cu:
	lo = m.G1
	if lo == 0 {
		goto cv
	}
	bk = fk
	cs = N
cw:
	lp = m.G1
	if lp == 0 {
		goto cx
	}
	bl = bk
	bm = cs
	ac = e
cy:
	lr = m.G1
	if lr == 0 {
		goto cz
	}
	bn = bl
cA:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(g == 7) != 0 {
		goto cB
	}
	fz = bn
cC:
	lZ = m.G1
	if lZ != 0 {
		goto cD
	}
	fA = ac - 4
cE:
	fB = fz
	ai = fA
cF:
	l3 = m.G1
	if l3 != 0 {
		goto cG
	}
	bq = base.B2i32(ac <= ai)
cH:
	l4 = m.G1
	if l4 == 0 {
		goto cI
	}
	fC = bq
	fD = ac
	br = D
	bs = E
cJ:
	az = fC
	fE = ai
	bt = fD
	fF = H
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = m.G1
	if l5 == 0 {
		goto cL
	}
	cx = fE
	bu = fF
cM:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(g == 8) != 0 {
		goto cN
	}
	cC = cx
cO:
	mF = m.G1
	if mF == 0 {
		goto cP
	}
	fQ = az
	fR = bt
cQ:
	fS = fQ
	fT = cC
	fU = fR
	fV = br
	fW = bu
	fX = bs
cR:
	mG = m.G1
	if mG == 0 {
		goto cS
	}
	fZ = fS
cT:
	f0 = fZ
	f1 = fT
	f2 = fU
	f3 = fV
	f4 = fW
	f5 = fX
cU:
	mI = m.G1
	if mI == 0 {
		goto cV
	}
	f6 = f0
	cE = f1
	bx = T
	ad = f2
	by = f3
	bz = f4
	bA = f5
cW:
	mJ = m.G1
	if mJ == 0 {
		goto cX
	}
	bB = f6
cY:
	mL = m.G1
	if mL == 0 {
		goto cZ
	}
	bC = bB
	bD = cE
c0:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(g == 9) != 0 {
		goto c1
	}
	gf = bC
c2:
	cM = gf
	cN = bD
c3:
	nl = m.G1
	if base.B2i32(nl == 0)|base.B2i32(g == 10) != 0 {
		goto c4
	}
	cT = bx
c5:
	n0 = m.G1
	if n0 == 0 {
		J = cT
		K = c
		goto b
	}
	gv = cM
	aE = cN
	aF = cT
	P = ad
	aG = by
	aH = bz
	aI = bA
	goto aA
cq:
	switch R - 1 {
	case 0:
		fk = R
		T = ah
		goto cu
	case 1:
		f6 = R
		cE = N
		bx = ah
		ad = e
		by = D
		bz = H
		bA = E
		goto cW
	default:
	}
	ff = 4
	fg = *(*int32)(unsafe.Add(a, uint32(e+ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	*(*int32)(unsafe.Add(a, uint32(fh+ff))) = fg
	cn = *(*int32)(unsafe.Add(a, uint32(e+48)))
	fi = 0
	fj = base.B2i32(cn == fi)
	if fj == fi {
		goto c6
	}
c7:
	m.StepsLeft = b - 1
	Fn12744(m, e)
	a = m.M
	b = m.StepsLeft
	co = fj
	cp = cn
	goto cr
c6:
	m.StepsLeft = b - 1
	Fn12744(m, cn)
	a = m.M
	b = m.StepsLeft
	goto c7
cs:
	m.StepsLeft = b - 1
	ll = Fn8470(m, N, d)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		i = co
		j = N
		k = d
		l = cp
		n = e
		o = c
		p = f
		q = D
		r = h
		s = H
		t = E
		u = y
		v = I
		w = A
		x = 6
		goto a
	}
	cq = ll
	goto ct
cv:
	fl = 4
	fm = *(*int32)(unsafe.Add(a, uint32(e+fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	*(*int32)(unsafe.Add(a, uint32(fn+fl))) = fm
	fo = *(*int32)(unsafe.Add(a, uint32(e+48)))
	fp = 0
	cr = base.B2i32(fo == fp)
	if cr == fp {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	Fn12744(m, e)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fq != 0 {
		dq = fq
		g0 = cr
		g1 = d
		dr = T
		g2 = e
		ds = c
		g3 = f
		g4 = g
		g5 = D
		g6 = h
		g7 = H
		g8 = E
		g9 = y
		ha = I
		hb = A
		goto aU
	}
	if d == 0 {
		J = T
		K = c
		goto b
	}
	if h == 2 {
		J = T
		K = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bk = base.B2i32(f == 0)
	cs = cr
	goto cw
c8:
	m.StepsLeft = b - 1
	Fn12744(m, fo)
	a = m.M
	b = m.StepsLeft
	goto c9
cx:
	if bk != 0 {
		f0 = bk
		f1 = cs
		f2 = e
		f3 = D
		f4 = H
		f5 = E
		goto cU
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	if fr&8192 != 0 {
		goto da
	}
	lq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fs = lq
db:
	bl = base.B2i32(H < 19)
	bm = 0
	ac = fs
	goto cy
da:
	fs = int32(uint32(fr)>>15) & 127
	goto db
cz:
	if bl != 0 {
		fB = bl
		ai = bm
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H - 13
	bn = c + 16
	goto cA
cB:
	ft = 0
	lt = m.G1
	if lt == 2 {
		goto dc
	}
	ct = h
	cu = 25348468
	ay = bn
	fu = ft
dd:
	lC = m.G1
	if lC == 2 {
		goto de
	}
	fv = ft
df:
	lJ = m.G1
	if lJ == 0 {
		goto dg
	}
	cw = fu
dh:
	lL = m.G1
	fw = 0
	if base.B2i32(lL == fw)|base.B2i32(fv == fw) != 0 {
		goto di
	}
	fx = ay
dj:
	lO = m.G1
	if lO == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lY = m.G1
	if lY == 1 {
		i = bn
		j = bm
		k = d
		l = T
		n = ac
		o = c
		p = f
		q = D
		r = h
		s = H
		t = E
		u = y
		v = I
		w = A
		x = 7
		goto a
	}
	fz = fy
	goto cC
dc:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 16
	lx = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(bo)))
	lz = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ct = ly
	cu = lz
	ay = lA
	fu = lB
	goto dd
dl:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ct
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cw
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 16
	fy = 0
	goto s
de:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fv = lI
	goto df
dg:
	lK = m.G0
	cv = lK - 16
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = ay
	cw = cv
	goto dh
di:
	m.StepsLeft = b - 1
	lM = Fn9408(m, ct, cu, ay)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		goto dl
	}
	fx = lM
	goto dj
dk:
	m.G0 = cw + 16
	fy = fx
	goto s
cD:
	fA = bm
	goto cE
cG:
	bq = fB
	goto cH
cI:
	if bq != 0 {
		fS = bq
		fT = ai
		fU = ac
		fV = D
		fW = H
		fX = E
		goto cR
	}
	fC = ai << 2
	fD = ac - ai
	br = f + 12
	bs = f + 20
	goto cJ
cL:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fG = l6 & 32
	if fG != 0 {
		goto dm
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	fH = l7
dn:
	fI = *(*int32)(unsafe.Add(a, uint32(fH+az)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	cx = fI
	bu = fG
	goto cM
dm:
	fH = br
	goto dn
cN:
	fJ = 0
	l9 = m.G1
	if l9 == 2 {
		goto do
	}
	cy = h
	cz = 25388531
	aA = c
	fK = fJ
dp:
	mi = m.G1
	if mi == 2 {
		goto dq
	}
	fL = fJ
dr:
	mp = m.G1
	if mp == 0 {
		goto ds
	}
	cB = fK
dt:
	mr = m.G1
	fM = 0
	if base.B2i32(mr == fM)|base.B2i32(fL == fM) != 0 {
		goto du
	}
	fN = aA
dv:
	mu = m.G1
	if mu == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mE = m.G1
	if mE == 1 {
		i = az
		j = cx
		k = d
		l = T
		n = bt
		o = c
		p = f
		q = br
		r = h
		s = bu
		t = bs
		u = y
		v = I
		w = A
		x = 8
		goto a
	}
	cC = fO
	goto cO
do:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 16
	md = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(bv)))
	mf = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	cy = me
	cz = mf
	aA = mg
	fK = mh
	goto dp
dx:
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = 0
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 4
	mA = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cy
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cB
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 16
	fO = 0
	goto t
dq:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 4
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	fL = mo
	goto dr
ds:
	mq = m.G0
	cA = mq - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = aA
	cB = cA
	goto dt
du:
	m.StepsLeft = b - 1
	ms = Fn9408(m, cy, cz, aA)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		goto dx
	}
	fN = ms
	goto dv
dw:
	m.G0 = cB + 16
	fO = fN
	goto t
cP:
	fP = az + 4
	cD = bt - 1
	if cD != 0 {
		az = fP
		fE = cC
		bt = cD
		fF = bu
		goto cK
	}
	fQ = fP
	fR = cD
	goto cQ
cS:
	fY = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fY
	mH = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = mH
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	J = T
	K = c
	goto b
cX:
	mK = *(*int32)(unsafe.Add(a, uint32(ad+60)))
	bB = base.B2i32(mK == 1)
	goto cY
cZ:
	if bB != 0 {
		cM = bB
		cN = cE
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	f7 = c + 32
	bC = f7
	bD = f7
	goto c0
c1:
	cF = 0
	mN = m.G1
	if mN == 2 {
		goto dy
	}
	cG = 4050
	cH = bC
	cI = 4051
	bE = bD
	f8 = cF
	f9 = cF
dz:
	mY = m.G1
	if mY == 2 {
		goto dA
	}
	ga = cF
dB:
	m5 = m.G1
	if m5 == 0 {
		goto dC
	}
	cK = f8
	cL = f9
dD:
	m7 = m.G1
	gc = 0
	if base.B2i32(m7 == gc)|base.B2i32(ga == gc) != 0 {
		goto dE
	}
	gd = bE
dF:
	na = m.G1
	if na == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nk = m.G1
	if nk == 1 {
		i = bC
		j = bD
		k = d
		l = bx
		n = ad
		o = c
		p = f
		q = by
		r = h
		s = bz
		t = bA
		u = y
		v = I
		w = A
		x = 9
		goto a
	}
	gf = ge
	goto c2
dy:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 24
	mR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(mR)))
	mS = *(*int32)(unsafe.Add(a, uint32(aj)))
	mT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cG = mS
	cH = mT
	cI = mU
	bE = mV
	f8 = mX
	f9 = mW
	goto dz
dH:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = cK
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 24
	ge = 0
	goto u
dA:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	ga = m4
	goto dB
dC:
	m6 = m.G0
	cJ = m6 - 16
	m.G0 = cJ
	m.StepsLeft = b - 1
	gb = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = gb
	cK = gb
	cL = cJ
	goto dD
dE:
	m.StepsLeft = b - 1
	m8 = Fn5300(m, cK, cG, cH, cI, bE)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto dH
	}
	gd = m8
	goto dF
dG:
	m.G0 = cL + 16
	ge = gd
	goto u
c4:
	aB = 0
	nm = m.G1
	if nm == 2 {
		goto dI
	}
	O = ad
	bF = d
	gg = aB
	gh = aB
	gi = aB
dJ:
	nw = m.G1
	if nw == 2 {
		goto dK
	}
	gj = aB
dL:
	nD = m.G1
	if nD == 0 {
		goto dM
	}
	cP = O
	bG = gg
	cQ = gh
	cR = gi
	gr = aB
dN:
	nH = m.G1
	if nH == 0 {
		goto dO
	}
	cS = cP
dP:
	nI = m.G1
	if nI == 0 {
		goto dQ
	}
	bH = cS
dR:
	nK = m.G1
	gs = 0
	if base.B2i32(nK == gs)|base.B2i32(gj == gs) != 0 {
		goto dS
	}
	gt = bH
dT:
	nN = m.G1
	if nN == 0 {
		goto dU
	}
v:
	nO = m.G1
	if nO == 0 {
		goto dV
	}
w:
	nP = m.G1
	if nP == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nZ = m.G1
	if nZ == 1 {
		i = cM
		j = cN
		k = d
		l = bx
		n = ad
		o = c
		p = f
		q = by
		r = h
		s = bz
		t = bA
		u = y
		v = I
		w = A
		x = 10
		goto a
	}
	cT = gu
	goto c5
dI:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 20
	nq = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(nq)))
	nr = *(*int32)(unsafe.Add(a, uint32(aC)))
	ns = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	nv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	O = nr
	bF = nv
	gg = ns
	gh = nt
	gi = nu
	goto dJ
dX:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = 0
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = cR
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 20
	gu = 0
	goto x
dK:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 4
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	gj = nC
	goto dL
dM:
	cO = O + 48
	gk = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(O+56)))
	nF = *(*int32)(unsafe.Add(a, uint32(O+52)))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(O+44))))
	gl = 28511336
	m.StepsLeft = b - 1
	Fn10084(m, gl)
	a = m.M
	b = m.StepsLeft
	gm = 4
	gn = *(*int32)(unsafe.Add(a, uint32(O+gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	*(*int32)(unsafe.Add(a, uint32(gp+gm))) = gn
	m.StepsLeft = b - 1
	Fn10085(m, gl)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gq != 0 {
		goto dY
	}
dZ:
	m.StepsLeft = b - 1
	Fn5848(m, O)
	a = m.M
	b = m.StepsLeft
	cP = base.B2i32(gk == 0)
	bG = gk
	cQ = nF
	cR = nG
	gr = nE
	goto dN
dY:
	m.StepsLeft = b - 1
	Fn5848(m, gq)
	a = m.M
	b = m.StepsLeft
	goto dZ
dO:
	if cP != 0 {
		goto w
	}
	cS = base.B2i32(bF == 0)
	goto dP
dQ:
	if cS != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	nJ = Fn4615(m, gr)
	a = m.M
	b = m.StepsLeft
	bH = nJ
	goto dR
dS:
	m.StepsLeft = b - 1
	nL = Fn9549(m, bG, cQ, bH)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto dX
	}
	gt = nL
	goto dT
dU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = gt
	goto v
dV:
	m.StepsLeft = b - 1
	Fn5848(m, bG)
	a = m.M
	b = m.StepsLeft
	goto w
dW:
	gu = cR & 1
	goto x
aB:
	bI = gv
	goto aC
aD:
	m.StepsLeft = b - 1
	n3 = Fn5299(m, 4052, 2, bI)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		i = bI
		j = aE
		k = d
		l = aF
		n = P
		o = c
		p = f
		q = aG
		r = h
		s = aH
		t = aI
		u = y
		v = I
		w = A
		x = 11
		goto a
	}
	gw = n3
	goto aE
aF:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gy = base.B2i32(gx == 0)
	if gx == 0 {
		ep = gy
		N = aE
		b3 = aF
		e = P
		ar = f
		D = aG
		a4 = h
		as = aH
		E = aI
		at = I
		goto Z
	}
	gz = gy
	goto aG
aH:
	gA = 28511336
	m.StepsLeft = b - 1
	Fn10084(m, gA)
	a = m.M
	b = m.StepsLeft
	gB = 4
	gC = *(*int32)(unsafe.Add(a, uint32(P+gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	*(*int32)(unsafe.Add(a, uint32(gD+gB))) = gC
	m.StepsLeft = b - 1
	Fn10085(m, gA)
	a = m.M
	b = m.StepsLeft
	gE = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if gE != 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	Fn5848(m, P)
	a = m.M
	b = m.StepsLeft
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bJ = n7
	goto aI
d0:
	m.StepsLeft = b - 1
	Fn5848(m, gE)
	a = m.M
	b = m.StepsLeft
	goto d1
aJ:
	cU = 0
	n9 = m.G1
	if n9 == 2 {
		goto d2
	}
	aJ = bJ
	gG = cU
d3:
	og = m.G1
	if og == 2 {
		goto d4
	}
	cV = cU
d5:
	on = m.G1
	if on == 0 {
		goto d6
	}
	aK = gG
	gI = cU
d7:
	op = m.G1
	if op == 0 {
		goto d8
	}
d9:
	oq = m.G1
	gJ = 0
	if base.B2i32(oq == gJ)|base.B2i32(cV == gJ) != 0 {
		goto ea
	}
eb:
	os = m.G1
	if os == 0 {
		goto ec
	}
ed:
	ot = m.G1
	if ot == 0 {
		goto ee
	}
	cW = aK
ef:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(cV == 1) != 0 {
		goto eg
	}
eh:
	ox = m.G1
	if ox == 0 {
		goto ei
	}
ej:
	oH = m.G1
	if oH == 1 {
		i = bJ
		j = aE
		k = d
		l = aF
		n = P
		o = c
		p = f
		q = aG
		r = h
		s = aH
		t = aI
		u = y
		v = I
		w = A
		x = 12
		goto a
	}
	goto aK
d2:
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc - 8
	od = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(od)))
	oe = *(*int32)(unsafe.Add(a, uint32(gF)))
	of = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	aJ = oe
	gG = of
	goto d3
y:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = gM
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = aJ
	*(*int32)(unsafe.Add(a, uint32(gN)+4)) = gL
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	goto ej
d4:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	cV = om
	goto d5
d6:
	oo = m.G0
	gH = oo - 16
	m.G0 = gH
	aK = gH
	gI = base.B2i32(4294967287 < uint32(aJ-9))
	goto d7
d8:
	if gI != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, aK)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		gL = aK
		gM = 0
		goto y
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	m.StepsLeft = b - 1
	ou = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	cW = ou
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5292(m, cW, aJ)
	a = m.M
	b = m.StepsLeft
	gK = 1
	ow = m.G1
	if ow == gK {
		gL = cW
		gM = gK
		goto y
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gO = 0
	oK = m.G1
	if oK == 2 {
		goto ek
	}
	c9 = 25284122
	bK = gO
el:
	oR = m.G1
	if oR == 2 {
		goto em
	}
	gQ = gO
en:
	oY = m.G1
	if oY == 0 {
		goto eo
	}
ep:
	o0 = m.G1
	gS = 0
	if base.B2i32(o0 == gS)|base.B2i32(gQ == gS) != 0 {
		goto eq
	}
er:
	o2 = m.G1
	if o2 == 0 {
		goto es
	}
et:
	pc = m.G1
	if pc == 1 {
		i = cX
		j = cY
		k = d
		l = cZ
		n = c0
		o = c
		p = c1
		q = c2
		r = c3
		s = c4
		t = c5
		u = c6
		v = c7
		w = c8
		x = 13
		goto a
	}
	goto aO
ek:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 8
	oO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(gP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	c9 = oP
	bK = oQ
	goto el
eu:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = c9
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = bK
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	goto et
em:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	gQ = oX
	goto en
eo:
	oZ = m.G0
	gR = oZ - 16
	m.G0 = gR
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = bK
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn5111(m, c9, bK)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto eu
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	gU = 0
	pf = m.G1
	if pf == 2 {
		goto ev
	}
	dp = 25167377
	bL = gU
ew:
	pm = m.G1
	if pm == 2 {
		goto ex
	}
	gW = gU
ey:
	pt = m.G1
	if pt == 0 {
		goto ez
	}
eA:
	pv = m.G1
	gY = 0
	if base.B2i32(pv == gY)|base.B2i32(gW == gY) != 0 {
		goto eB
	}
eC:
	px = m.G1
	if px == 0 {
		goto eD
	}
eE:
	pH = m.G1
	if pH == 1 {
		i = da
		j = db
		k = dc
		l = dd
		n = de
		o = df
		p = dg
		q = di
		r = dj
		s = dk
		t = dl
		u = dm
		v = dn
		w = do
		x = 14
		goto a
	}
	goto aS
ev:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 8
	pj = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(gV)))
	pl = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	dp = pk
	bL = pl
	goto ew
eF:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = 0
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 4
	pD = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = dp
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = bL
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 8
	goto eE
ex:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	gW = ps
	goto ey
ez:
	pu = m.G0
	gX = pu - 16
	m.G0 = gX
	*(*int32)(unsafe.Add(a, uint32(gX)+12)) = bL
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn5111(m, dp, bL)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto eF
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dt = 0
	pK = m.G1
	if pK == 2 {
		goto eG
	}
	aL = dq
	hd = dt
eH:
	pR = m.G1
	if pR == 2 {
		goto eI
	}
	du = dt
eJ:
	pY = m.G1
	if pY == 0 {
		goto eK
	}
	aM = hd
	hf = dt
eL:
	p0 = m.G1
	if p0 == 0 {
		goto eM
	}
eN:
	p1 = m.G1
	hg = 0
	if base.B2i32(p1 == hg)|base.B2i32(du == hg) != 0 {
		goto eO
	}
eP:
	p3 = m.G1
	if p3 == 0 {
		goto eQ
	}
eR:
	p4 = m.G1
	if p4 == 0 {
		goto eS
	}
	dv = aM
eT:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(du == 1) != 0 {
		goto eU
	}
eV:
	p8 = m.G1
	if p8 == 0 {
		goto eW
	}
eX:
	qi = m.G1
	if qi == 1 {
		i = dq
		j = g0
		k = g1
		l = dr
		n = g2
		o = ds
		p = g3
		q = g5
		r = g6
		s = g7
		t = g8
		u = g9
		v = ha
		w = hb
		x = 15
		goto a
	}
	goto aW
eG:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 8
	pO = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(hc)))
	pQ = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	aL = pP
	hd = pQ
	goto eH
z:
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = hj
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 4
	qe = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = aL
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = hi
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 8
	goto eX
eI:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	du = pX
	goto eJ
eK:
	pZ = m.G0
	he = pZ - 16
	m.G0 = he
	aM = he
	hf = base.B2i32(4294967287 < uint32(aL-9))
	goto eL
eM:
	if hf != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, aM)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		hi = aM
		hj = 0
		goto z
	}
	goto eP
eQ:
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	m.StepsLeft = b - 1
	p5 = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	dv = p5
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn5292(m, dv, aL)
	a = m.M
	b = m.StepsLeft
	hh = 1
	p7 = m.G1
	if p7 == hh {
		hi = dv
		hj = hh
		goto z
	}
	goto eV
eW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.G0 = K - -64
	m.StepsLeft = b
	return J
}
func Fn8881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, hs, ht, hu, hv, hw, K, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, T, cA, eT, cB, cC, eU, cD, ad int32
	var cE, O, G, A, B, C, D, E, F, hO, hP, hQ, hR, hS, hT, hU int32
	var g, hV, hW, eV, eW, aK, bd, hX, eX, cF, hY, eY, eZ, aj, be, hZ int32
	var e0, bf, h0, h1, h2, h3, h4, bg, h5, h6, h7, h8, bh, e1, e2, e3 int32
	var h9, ia, ib, ic, id, ie, ig, cG, ih, ii, cH, bi, bj, cI, ij, e4 int32
	var ik, il, bk, im, in, e5, e6, io, ip, e7, iq, e8, e9, ir, fa, fb int32
	var is, it, iu, iv, iw, ix, bl, iy, iz, iA, fc, iB, H, iC, iD, fd int32
	var fe, iE, an, ae, e, ac, d, iF, aL, iG, bm, iH, iI, iJ, iK, iL int32
	var aM, iM, iN, iO, iP, iQ, cJ, bn, ff, cK, fg, iR, iS, iT, iU, iV int32
	var iW, iX, cL, iY, fh, cM, cN, cO, iZ, fi, i0, i1, aB, i2, fj, i3 int32
	var i4, fk, cP, i5, fl, i6, i7, fm, fn, fo, i8, i9, ja, jb, jc, jd int32
	var aN, je, jf, jg, fp, fq, jh, cQ, ji, V, fr, jj, bo, jk, jl, jm int32
	var bp, bq, jn, jo, br, jp, jq, cR, fs, cS, jr, js, bs, bt, bu, cT int32
	var cU, jt, ju, jv, jw, jx, jy, cV, jz, jA, jB, bv, cW, bw, jC, jD int32
	var jE, jF, jG, jH, jI, cX, jJ, ft, jK, jL, bx, jM, fu, jN, jO, fv int32
	var fw, jP, jQ, jR, jS, jT, jU, cY, jV, jW, jX, fx, jY, fy, aO, ao int32
	var aC, ak, ap, jZ, aP, j0, by, j1, j2, j3, j4, j5, aQ, j6, j7, j8 int32
	var j9, ka, cZ, bz, fz, c0, fA, kb, kc, kd, ke, kf, kg, kh, c1, ki int32
	var fB, c2, c3, c4, kj, fC, kk, kl, aD, km, fD, kn, ko, fE, c5, kp int32
	var fF, kq, kr, fG, fH, fI, ks, kt, ku, kv, kw, kx, aR, ky, kz, kA int32
	var fJ, kB, c6, kC, c, fK, aS, bA, U, kD, aT, kE, fL, fM, fN, bB int32
	var bC, kF, aU, kG, kH, kI, kJ, kK, aq, kL, kM, kN, kO, kP, kQ, kR int32
	var c7, aV, c8, fO, fP, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ int32
	var k0, fQ, bG, bH, k1, k2, bI, k3, fR, fS, k4, k5, aW, k6, fT, bJ int32
	var k7, fU, k8, fV, k9, ar, la, fW, lb, fX, c9, da, lc, ld, le, db int32
	var lf, dc, dd, de, df, dg, lg, lh, li, lj, lk, ll, as, lm, ln, lo int32
	var fY, lp, fZ, aE, f0, L, P, lq, bK, lr, aX, ls, lt, lu, lv, lw int32
	var bL, lx, ly, lz, lA, aY, f1, f2, f3, lB, lC, lD, lE, lF, lG, lH int32
	var f4, lI, lJ, dh, di, f5, af, dj, bM, f6, lK, lL, dk, lM, f7, lN int32
	var lO, lP, lQ, f8, f9, lR, lS, lT, lU, lV, lW, lX, bN, lY, lZ, l1 int32
	var ga, l2, dl, l3, gb, aZ, l4, l5, l6, l7, l8, a0, l9, ma, mb, mc int32
	var md, bO, gc, gd, ge, gf, me, mf, mg, mh, mi, mj, mk, bP, ml, mm int32
	var gg, gh, gi, dm, mn, mo, a1, a2, a3, bQ, mp, gj, bR, mq, gk, mr int32
	var ms, a4, mt, gl, aF, gm, mu, gn, bS, mv, mw, gp, mx, aG, my, dn int32
	var mz, bT, mA, mB, do, mC, mD, gq, mE, dp, dq, dr, ds, mF, mG, mH int32
	var mI, mJ, mK, a5, mL, mM, mN, gr, mO, bU, mP, mQ, mR, f, mS, dt int32
	var mT, mU, mV, mW, mX, du, mY, mZ, m0, dv, ag, gs, m1, m2, m3, m4 int32
	var m5, m6, m7, dw, m8, m9, dx, gt, bV, na, nb, nc, gu, nd, ne, dy int32
	var nf, bW, ng, nh, gv, ni, gw, nj, gx, gy, nk, nl, nm, nn, no, np int32
	var dz, nq, nr, ns, gz, nt, gA, nu, nv, a6, gB, nw, gC, nx, ny, gD int32
	var nz, a7, I, nA, nB, aH, nC, nD, nE, bX, nF, nG, bY, nH, dA, dB int32
	var nI, nJ, bZ, b0, at, al, nK, nL, nM, nN, nO, nP, dC, nQ, nR, nS int32
	var b1, dD, b2, nT, nU, nV, nW, nX, nY, nZ, dE, n0, gE, n1, n2, b3 int32
	var n3, gF, n4, n5, gG, gH, n6, n7, n8, n9, oa, ob, dF, oc, od, oe int32
	var gI, of, ah, og, gJ, dG, oh, oi, oj, b4, ok, ol, om, dH, on, au int32
	var av, aw, ax, oo, op, oq, gK, gL, dI, dJ, dK, or, gM, gN, gO, gP int32
	var gQ, W, X, Y, Z, aa, dL, S, Q, R, dM, ab, ai, os, gR, ot int32
	var ou, gS, ov, gT, b5, am, ow, ox, b6, oy, oz, oA, dN, oB, dO, oC int32
	var oD, gU, oE, oF, oG, oH, oI, b7, oJ, oK, oL, oM, dP, dQ, a8, gV int32
	var oN, oO, oP, oQ, oR, oS, oT, gW, oU, oV, dR, dS, oW, gX, oX, oY int32
	var gY, oZ, o0, o1, o2, o3, o4, o5, b8, o6, o7, o8, gZ, o9, g0, dT int32
	var pa, g1, pb, pc, b9, pd, pe, aI, pf, pg, ca, ph, pi, cb, pj, pk int32
	var dU, dV, pl, pm, cc, dW, a9, ba, pn, po, pp, pq, pr, ps, dX, pt int32
	var pu, pv, cd, dY, ce, pw, px, py, pz, pA, pB, pC, dZ, pD, g2, pE int32
	var pF, cf, pG, g3, pH, pI, g4, g5, pJ, pK, pL, pM, pN, pO, d0, pP int32
	var pQ, pR, g6, pS, bb, pT, g7, g8, aJ, ay, az, aA, pU, pV, pW, d1 int32
	var pX, d2, bc, cg, ch, pY, pZ, p0, ci, p1, p2, p3, g9, d3, d4, d5 int32
	var p4, ha, hb, cj, hc, hd, he, hf, hg, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, p5, hh, p6, p7, hi, p8, cx, p9, d6, hj int32
	var qa, hk, qb, hl, d7, d8, cy, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, qc, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, qd, hm, qe, qf, qg, qh, qi, hn, qj, qk, eA, ho, ql int32
	var qm, qn, qo, qp, qq, qr, hp, qs, qt, cz, qu, eB, eC, qv, hq, qw int32
	var qx, qy, qz, qA, qB, qC, qD, hr, qE, qF, qG, qH, qI, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, qJ, qK, eS, qL int32
	var qM, qN, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, qO, qP, qQ, qR, qS, qT, N, qU, qV, qW int32
	_, _ = lN, p2
	J = 0
	hs = m.G1
	if hs == 2 {
		goto F
	}
	T = l0
	cA = J
	eT = J
	cB = J
	cC = J
	eU = J
	cD = J
	ad = J
	cE = J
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
	aj = eT
	be = eU
K:
	hZ = m.G1
	e0 = 0
	if base.B2i32(hZ == e0)|base.B2i32(g == e0) != 0 {
		goto L
	}
	H = cB
M:
	iC = m.G1
	if iC == 0 {
		goto N
	}
	an = cA
	ae = cC
	e = be
	ac = cD
	d = cE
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
	cQ = aj
S:
	ji = m.G1
	if ji == 0 {
		d7 = aL
		d8 = an
		cy = cQ
		d9 = H
		ea = ae
		eb = ac
		ec = ad
		ed = O
		ee = G
		ef = A
		eg = B
		eh = C
		ei = D
		ej = E
		ek = F
		goto h
	}
	V = aL
	fr = cQ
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
	cT = ae
	cU = ac
X:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	fy = cT
Z:
	aO = bs
	ao = bt
	aC = bu
	ak = fy
	ap = cU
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
	c6 = aC
ad:
	kC = m.G1
	if kC == 0 {
		d7 = aP
		d8 = ao
		cy = c6
		d9 = H
		ea = ak
		eb = ap
		ec = ad
		ed = O
		ee = G
		ef = A
		eg = B
		eh = C
		ei = D
		ej = E
		ek = F
		goto h
	}
	c = aP
	fK = ao
	aS = c6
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
	fZ = bA
ak:
	aE = aT
	f0 = bB
	L = fZ
	P = bC
al:
	lq = m.G1
	if lq == 0 {
		goto am
	}
	bK = f0
an:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(g == 5) != 0 {
		goto ao
	}
	dl = bK
ap:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(g == 6) != 0 {
		goto aq
	}
	bU = dl
ar:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	f = bU
at:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
	gA = aE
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
	gB = 1
az:
	if gB == 0 {
		ck = a6
		cl = H
		cm = L
		cn = U
		co = P
		cp = O
		cq = G
		cr = A
		cs = B
		ct = C
		cu = D
		cv = E
		cw = F
		goto i
	}
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
	gD = a6
aB:
	nz = m.G1
	if nz == 0 {
		goto aC
	}
	a7 = gD
	I = O
aD:
	nA = m.G1
	if nA == 0 {
		goto aE
	}
	bZ = a7
	b0 = H
	at = U
	al = G
aF:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
	ah = b0
aH:
	og = m.G1
	if og == 0 {
		goto aI
	}
	dG = bZ
aJ:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 11) != 0 {
		goto aK
	}
	b4 = dG
aL:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
	dH = b4
aN:
	on = m.G1
	if on == 0 {
		gL = dH
		dI = ah
		dJ = at
		dK = al
		goto aO
	}
	au = dH
	av = ah
	aw = at
	ax = al
b:
	oo = m.G1
	if base.B2i32(oo == 0)|base.B2i32(g == 13) != 0 {
		goto aP
	}
	gK = au
aQ:
	gL = gK
	dI = av
	dJ = aw
	dK = ax
aO:
	or = m.G1
	if or == 0 {
		goto aR
	}
	gN = gL
	gO = dI
	gP = L
	gQ = dJ
	W = B
	X = C
	Y = D
	Z = E
	aa = F
aS:
	dL = gN
	S = gO
	Q = gP
	R = gQ
	dM = P
	ab = dK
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
	gS = dL
aV:
	ov = m.G1
	if ov == 0 {
		goto aW
	}
	b5 = gS
	am = dM
aX:
	ow = m.G1
	if ow == 0 {
		goto aY
	}
	b6 = b5
aZ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(g == 15) != 0 {
		goto a0
	}
	dN = b6
a1:
	oB = m.G1
	if oB == 0 {
		dT = dN
		goto a2
	}
	dO = dN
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
	g0 = dO
a7:
	dT = g0
a2:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(g == 17) != 0 {
		goto a8
	}
	b9 = dT
a9:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	cc = b9
	dW = am
	a9 = ab
	ba = ai
bb:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(g == 18) != 0 {
		goto bc
	}
	bb = dW
bd:
	pT = m.G1
	if pT == 0 {
		goto be
	}
	g8 = cc
bf:
	aJ = g8
	ay = bb
	az = a9
	aA = ba
d:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(g == 19) != 0 {
		goto bg
	}
	d1 = aJ
bh:
	pX = m.G1
	if pX == 0 {
		g9 = d1
		d3 = ay
		d4 = az
		d5 = aA
		goto bi
	}
	d2 = d1
	bc = ay
	cg = az
	ch = aA
bj:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(g == 20) != 0 {
		goto bk
	}
	ci = d2
bl:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 21) != 0 {
		goto bm
	}
bn:
	g9 = ci
	d3 = bc
	d4 = cg
	d5 = ch
bi:
	p4 = m.G1
	if p4 == 0 {
		goto bo
	}
	hd = g9
	he = S
	hf = Q
	hg = R
bp:
	ck = hd
	cl = he
	cm = hf
	cn = hg
	co = d3
	cp = I
	cq = d4
	cr = d5
	cs = W
	ct = X
	cu = Y
	cv = Z
	cw = aa
i:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(g == 22) != 0 {
		goto bq
	}
	hi = c
br:
	p8 = m.G1
	if p8 == 0 {
		goto bs
	}
	hl = hi
bt:
	d7 = hl
	d8 = ck
	cy = f
	d9 = cl
	ea = cm
	eb = cn
	ec = co
	ed = cp
	ee = cq
	ef = cr
	eg = cs
	eh = ct
	ei = cu
	ej = cv
	ek = cw
h:
	qc = m.G1
	if qc == 0 {
		goto bu
	}
	el = d7
	em = d8
	en = cy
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
	ez = ek
bv:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(g == 23) != 0 {
		goto bw
	}
bx:
	qI = m.G1
	if qI == 0 {
		goto by
	}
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
	eQ = ey
	eR = ez
j:
	qJ = m.G1
	if qJ == 0 {
		goto bz
	}
	eS = eD
bA:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(g == 24) != 0 {
		goto bB
	}
bC:
	qN = m.G1
	if qN == 0 {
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
	cA = hN
	eT = hy
	cB = hA
	cC = hB
	eU = hz
	cD = hC
	ad = hD
	cE = hE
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
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = z
	qQ = m.G2
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qS + 4
	qT = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = l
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
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW + 68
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
	eV = hW - 48
	m.G0 = eV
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
	eY = bd
bG:
	eZ = eY
bH:
	aj = eV
	be = eZ
	goto K
k:
	switch T {
	case 0:
		aK = 28510708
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
	eW = 28512220
bL:
	aK = eW
	goto e
bJ:
	aK = 28510704
	goto e
bI:
	aK = 28510700
	goto e
bK:
	eW = 28510636
	goto bL
bE:
	eZ = 0
	goto bH
bF:
	eX = bd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(eX+20)))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if hY&8220 != 0 {
		eX = cF
		goto bM
	}
	eY = cF
	goto bG
L:
	bf = 0
	h0 = m.G1
	if h0 == 2 {
		goto bN
	}
	bh = be
	e1 = bf
	e2 = bf
	e3 = bf
bO:
	h9 = m.G1
	if h9 == 2 {
		goto bP
	}
	cG = bf
bQ:
	ih = m.G1
	if ih == 0 {
		goto bR
	}
	bi = e1
	bj = e2
	cI = e3
bS:
	ij = m.G1
	e4 = 0
	if base.B2i32(ij == e4)|base.B2i32(cG == e4) != 0 {
		goto bT
	}
	bk = bh
bU:
	im = m.G1
	in = m.G1
	if in != 0 {
		goto bV
	}
	e5 = base.B2i32(bk == 2)
bW:
	if e5 != 0 {
		goto bX
	}
	e6 = 1
bY:
	if e6 != 0 {
		goto bZ
	}
	e9 = bi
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
		i = cA
		j = aj
		k = cB
		l = cC
		n = be
		o = cD
		p = ad
		q = cE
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
	H = fc
	goto M
bN:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = h5
	e1 = h7
	e2 = h8
	e3 = h6
	goto bO
m:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = fb
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = fa
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bi
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 16
	fc = 0
	goto l
bP:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	cG = ig
	goto bQ
bR:
	ii = m.G0
	cH = ii - 16
	m.G0 = cH
	bi = 2
	bj = cH + 15
	cI = cH
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn10610(m, bh, bj, 4957)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		fa = bh
		fb = 0
		goto m
	}
	bk = ik
	goto bU
bV:
	e5 = bj
	goto bW
bX:
	e6 = im
	goto bY
bZ:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(cG == 1) != 0 {
		goto b2
	}
	e8 = bi
b3:
	e9 = e8
	goto b0
b2:
	m.StepsLeft = b - 1
	ip = Fn9564(m, bk)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	iq = m.G1
	if iq == e7 {
		fa = bk
		fb = e7
		goto m
	}
	e8 = ip
	goto b3
b1:
	m.G0 = cI + 16
	fc = e9
	goto l
N:
	iD = *(*int32)(unsafe.Add(a, uint32(T+28)))
	fd = 2
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = fd
	fe = T + 16
	iE = *(*int32)(unsafe.Add(a, uint32(fe)))
	an = fe
	ae = fd
	e = aj
	ac = iE
	d = iD
	goto O
P:
	switch ac {
	case 0:
	default:
		c = T
		fK = an
		aS = aj
		bA = ae
		U = ac
		goto ae
	case 2:
		V = T
		fr = aj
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
	cJ = 25331822
	bn = aL
	ff = bm
	cK = bm
	fg = bm
b5:
	iR = m.G1
	if iR == 2 {
		goto b6
	}
	cL = bm
b7:
	iY = m.G1
	if iY == 0 {
		goto b8
	}
	cN = ff
	cO = fg
b9:
	iZ = m.G1
	fi = 0
	if base.B2i32(iZ == fi)|base.B2i32(cL == fi) != 0 {
		goto ca
	}
	aB = cN
cb:
	i2 = m.G1
	if i2 == 0 {
		goto cc
	}
	cP = cK
cd:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(cL == 1) != 0 {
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
	fq = 1
	jh = m.G1
	if jh == fq {
		h = aL
		i = an
		j = aj
		k = H
		l = ae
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
		z = fq
		goto a
	}
	cQ = fp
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
	cJ = iM
	bn = iQ
	ff = iN
	cK = iO
	fg = iP
	goto b5
o:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = fo
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cJ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = fn
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cO
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 20
	fp = 0
	goto n
b6:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cL = iX
	goto b7
b8:
	fh = m.G0
	cM = fh - 16
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bn
	cN = fh
	cO = cM
	goto b9
ca:
	m.StepsLeft = b - 1
	i0 = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		fm = cN
		fn = cK
		fo = 0
		goto o
	}
	aB = i0
	goto cb
cc:
	fj = aB + 16
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if i3&32 != 0 {
		goto ch
	}
	fk = fj
ci:
	cP = fk
	goto cd
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = i4
	goto ci
ce:
	m.StepsLeft = b - 1
	Fn9413(m, aB, cP, cJ, bn)
	a = m.M
	b = m.StepsLeft
	fl = 1
	i6 = m.G1
	if i6 == fl {
		fm = aB
		fn = cP
		fo = fl
		goto o
	}
	goto cf
cg:
	m.G0 = cO + 16
	fp = aB
	goto n
U:
	bo = fr
	goto V
W:
	if bo != 0 {
		aO = V
		ao = an
		aC = bo
		ak = ae
		ap = ac
		goto c
	}
	jl = base.B2i32(d <= 0)
	if d <= 0 {
		aO = V
		ao = an
		aC = jl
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
		aC = br
		ak = ae
		ap = ac
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(V+48)))
	cR = br
	fs = ac
	cS = jq
ck:
	jr = *(*int32)(unsafe.Add(a, uint32(V+12)))
	js = *(*int32)(unsafe.Add(a, uint32(cS)))
	bs = js - cR
	bt = jr
	bu = cR
	cT = cS
	cU = fs
	goto X
cj:
	bp = V + 36
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	jn = base.B2i32(bq == -1)
	if bq == -1 {
		aO = V
		ao = jn
		aC = bq
		ak = ae
		ap = bp
		goto c
	}
	cR = bq
	fs = bp
	cS = bp + d<<2
	goto ck
Y:
	ju = m.G1
	if ju == 2 {
		goto cl
	}
	bv = bt
	cW = bu
	bw = bs
cm:
	jC = m.G1
	if jC == 2 {
		goto cn
	}
	cX = 0
co:
	jJ = m.G1
	ft = 0
	if base.B2i32(jJ == ft)|base.B2i32(cX == ft) != 0 {
		goto cp
	}
	bx = bw
cq:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(cX == 1) != 0 {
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
		k = H
		l = cT
		n = e
		o = cU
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
	fy = fx
	goto Z
cl:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 12
	jy = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(cV)))
	jA = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	bv = jz
	cW = jA
	bw = jB
	goto cm
q:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = fw
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bv
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = fv
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	fx = 0
	goto p
cn:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	cX = jI
	goto co
cp:
	m.StepsLeft = b - 1
	jK = Fn9642(m, bv, cW, bw)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		fv = bw
		fw = 0
		goto q
	}
	bx = jK
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn9622(m, bx, bv)
	a = m.M
	b = m.StepsLeft
	fu = 1
	jN = m.G1
	if jN == fu {
		fv = bx
		fw = fu
		goto q
	}
	goto cs
ct:
	fx = bx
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
	cZ = 25332703
	bz = aP
	fz = by
	c0 = by
	fA = by
cv:
	kb = m.G1
	if kb == 2 {
		goto cw
	}
	c1 = by
cx:
	ki = m.G1
	if ki == 0 {
		goto cy
	}
	c3 = fz
	c4 = fA
cz:
	kj = m.G1
	fC = 0
	if base.B2i32(kj == fC)|base.B2i32(c1 == fC) != 0 {
		goto cA
	}
	aD = c3
cB:
	km = m.G1
	if km == 0 {
		goto cC
	}
	c5 = c0
cD:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(c1 == 1) != 0 {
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
		j = aC
		k = H
		l = ak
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
	c6 = fJ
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
	cZ = j6
	bz = ka
	fz = j7
	c0 = j8
	fA = j9
	goto cv
s:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = fI
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = fG
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = c4
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 20
	fJ = 0
	goto r
cw:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	c1 = kh
	goto cx
cy:
	fB = m.G0
	c2 = fB - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = bz
	c3 = fB
	c4 = c2
	goto cz
cA:
	m.StepsLeft = b - 1
	kk = Fn9562(m, 120)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		fG = c3
		fH = c0
		fI = 0
		goto s
	}
	aD = kk
	goto cB
cC:
	fD = aD + 16
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if kn&32 != 0 {
		goto cH
	}
	fE = fD
cI:
	c5 = fE
	goto cD
cH:
	ko = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = ko
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn9413(m, aD, c5, cZ, bz)
	a = m.M
	b = m.StepsLeft
	fF = 1
	kq = m.G1
	if kq == fF {
		fG = aD
		fH = c5
		fI = fF
		goto s
	}
	goto cF
cG:
	m.G0 = c4 + 16
	fJ = aD
	goto r
af:
	aT = fK
	goto ag
ah:
	if aT == 0 {
		goto cJ
	}
	if 536870912 <= uint32(d) {
		el = c
		em = aT
		en = aS
		eo = H
		ep = bA
		eq = U
		er = ad
		es = O
		et = G
		eu = A
		ev = B
		ew = C
		ex = D
		ey = E
		ez = F
		goto bv
	}
	bB = e + 44
	bC = d << 3
	goto ai
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	fL = d << 3
	fM = (fL + 15) & -16
	fN = aS - fM
	m.G0 = fN
	aE = fM
	f0 = aS
	L = fN
	P = fL
	goto al
aj:
	aU = 0
	kG = m.G1
	if kG == 2 {
		goto cK
	}
	c7 = bB
	aV = bC
	c8 = 1
	fO = aU
	fP = aU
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
	bG = fO
	bH = fP
cP:
	k1 = m.G1
	if k1 == 0 {
		goto cQ
	}
	bI = c7
cR:
	k3 = m.G1
	fR = 0
	if base.B2i32(k3 == fR)|base.B2i32(bF == fR) != 0 {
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
	ar = bJ
cZ:
	la = m.G1
	if la == 0 {
		goto c0
	}
	c9 = bD
	da = bE
c1:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(bF == 2) != 0 {
		goto c2
	}
	db = aW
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
		k = H
		l = bA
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
	fZ = fY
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
	c7 = kL
	aV = kR
	c8 = kM
	fO = kN
	fP = kO
	bD = kP
	bE = kQ
	goto cL
f:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dg
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = df
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 28
	fY = 0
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
	fQ = k0 - 16
	m.G0 = fQ
	bG = base.B2i32(0 <= aV)
	bH = fQ
	goto cP
cQ:
	if bG != 0 {
		aW = c7
		goto cV
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[9]))
	bI = k2
	goto cR
cS:
	fS = 0
	m.StepsLeft = b - 1
	Fn5083(m, bI, 25357308, fS)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		dc = bI
		dd = bG
		de = bD
		df = bE
		dg = fS
		goto f
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	fT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fT
	bJ = fT
	goto cX
cY:
	fU = 0
	m.StepsLeft = b - 1
	k8 = Fn5645(m, bJ, fU, 32794, 1610612736, fU, 16)
	a = m.M
	b = m.StepsLeft
	fV = 1
	k9 = m.G1
	if k9 == fV {
		dc = aW
		dd = bJ
		de = bD
		df = bE
		dg = fV
		goto f
	}
	ar = k8
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn5655(m, ar)
	a = m.M
	b = m.StepsLeft
	fW = ar + 12
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(lb)
	fX = ar + 4
	*(*int64)(unsafe.Add(a, uint32(fX))) = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = ar
	c9 = fW
	da = fX
	goto c1
c2:
	m.StepsLeft = b - 1
	ld = Fn5822(m, aV)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		dc = aW
		dd = ar
		de = c9
		df = da
		dg = 2
		goto f
	}
	db = ld
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(c8)
	m.G0 = bH + 16
	fY = db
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
	f1 = aX
	f2 = aX
	f3 = aX
c8:
	lB = m.G1
	if lB == 2 {
		goto c9
	}
	f4 = aX
da:
	lI = m.G1
	if lI == 0 {
		goto db
	}
	af = f1
	dj = f2
	bM = f3
	f6 = aX
dc:
	lK = m.G1
	if lK == 0 {
		goto dd
	}
	dk = aY
de:
	lM = m.G1
	f7 = 0
	if base.B2i32(lM == f7)|base.B2i32(f4 == f7) != 0 {
		goto df
	}
dg:
	lP = m.G1
	if lP == 0 {
		goto dh
	}
	f8 = bM
di:
	f9 = f8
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
		k = H
		l = L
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
	dl = ga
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
	f1 = ly
	f2 = lA
	f3 = lz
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
	*(*int32)(unsafe.Add(a, uint32(bN))) = dk
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dj
	lY = m.G2
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l1 + 16
	ga = 0
	goto u
c9:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	f4 = lH
	goto da
db:
	lJ = m.G0
	dh = lJ - 32
	m.G0 = dh
	di = 0
	*(*int32)(unsafe.Add(a, uint32(dh)+24)) = di
	f5 = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	af = dh
	dj = f5
	bM = di
	f6 = base.B2i32(f5 == di)
	goto dc
dd:
	if f6 != 0 {
		f9 = bM
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 4302
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aY
	lL = *(*int32)(unsafe.Add(a, uint32(aY+60)))
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = lL
	dk = af + 12
	goto de
df:
	m.StepsLeft = b - 1
	lN = Fn9455(m, dj, 4306, dk)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dl
	}
	goto dg
dh:
	lQ = *(*int32)(unsafe.Add(a, uint32(af)+24))
	f8 = lQ
	goto di
dk:
	m.G0 = af + 32
	ga = f9
	goto u
aq:
	gb = 2
	aZ = 0
	l4 = m.G1
	if l4 == gb {
		goto dm
	}
	bO = gb
	gc = aZ
	gd = aZ
	ge = aZ
	gf = aZ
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
	a1 = gc
	a2 = gd
	a3 = ge
	bQ = gf
dr:
	mp = m.G1
	if mp == 0 {
		goto ds
	}
	bR = bO
dt:
	mq = m.G1
	gk = 0
	if base.B2i32(mq == gk)|base.B2i32(bP == gk) != 0 {
		goto du
	}
	a4 = a1
dv:
	mt = m.G1
	if mt == 0 {
		goto dw
	}
	aF = bR
	gm = a4
dx:
	mu = m.G1
	if mu == 0 {
		goto dy
	}
	bS = gm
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
	dn = a2
dD:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
	do = aF
dF:
	mC = m.G1
	if mC == 0 {
		goto dG
	}
dH:
	gq = aG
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
		j = dl
		k = H
		l = L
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
	bU = gr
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
	gc = md
	gd = ma
	ge = mb
	gf = mc
	goto dn
g:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = ds
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dp
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = bQ
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 20
	gr = 0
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
	gg = mm - 16
	m.G0 = gg
	gh = bO + 17
	gi = 24
	if uint32(gi) < uint32(gh) {
		goto dK
	}
	dm = gi
dL:
	m.StepsLeft = b - 1
	mn = Fn5802(m, dm)
	a = m.M
	b = m.StepsLeft
	mo = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = base.B2i32(mn == 0)
	a2 = dm
	a3 = gg
	bQ = mo
	goto dr
dK:
	dm = gh
	goto dL
ds:
	if a1 != 0 {
		aF = bO
		gm = a1
		goto dx
	}
	m.StepsLeft = b - 1
	gj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = gj
	bR = gj
	goto dt
du:
	m.StepsLeft = b - 1
	mr = Fn5648(m, bR, bQ, 5, a2)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		dp = bR
		dq = a1
		dr = a2
		ds = 0
		goto g
	}
	a4 = mr
	goto dv
dw:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+16))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = gl
	gq = a4
	goto dI
dy:
	m.StepsLeft = b - 1
	gn = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = gn
	bS = gn
	goto dz
dA:
	m.StepsLeft = b - 1
	mw = Fn5648(m, bS, bQ, 8197, 24)
	a = m.M
	b = m.StepsLeft
	gp = 1
	mx = m.G1
	if mx == gp {
		dp = aF
		dq = bS
		dr = a2
		ds = gp
		goto g
	}
	aG = mw
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(aG+20))) = aF
	*(*int64)(unsafe.Add(a, uint32(aG+12))) = 0
	dn = aG + 16
	goto dD
dE:
	bT = 1
	m.StepsLeft = b - 1
	mA = Fn5850(m, bT, aF, bT, bT)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == bT {
		dp = aF
		dq = aG
		dr = dn
		ds = 2
		goto g
	}
	do = mA
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	mD = 0
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(mD)
	goto dH
dJ:
	m.G0 = a3 + 16
	gr = gq
	goto v
as:
	m.StepsLeft = b - 1
	mQ = Fn9569(m, bU, 25333606, 2)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		h = c
		i = aE
		j = bU
		k = H
		l = L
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
	dt = 0
	mT = m.G1
	if mT == 2 {
		goto dM
	}
	dv = f
	ag = H
	gs = dt
dN:
	m1 = m.G1
	if m1 == 2 {
		goto dO
	}
	dw = dt
dP:
	m8 = m.G1
	if m8 == 0 {
		goto dQ
	}
	gt = dt
	bV = gs
dR:
	na = m.G1
	if na == 0 {
		goto dS
	}
dT:
	nc = m.G1
	gu = 0
	if base.B2i32(nc == gu)|base.B2i32(dw == gu) != 0 {
		goto dU
	}
	dy = ag
dV:
	nf = m.G1
	if nf == 0 {
		goto dW
	}
dX:
	bW = dy
dY:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(dw == 1) != 0 {
		goto dZ
	}
	gw = bW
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
		k = H
		l = L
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
	gA = gz
	goto av
dM:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 12
	mX = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(du)))
	mZ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dv = mY
	ag = mZ
	gs = m0
	goto dN
x:
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = gy
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 4
	np = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dv
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = bV
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 12
	gz = 0
	goto w
dO:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	dw = m7
	goto dP
dQ:
	m9 = m.G0
	dx = m9 - 16
	m.G0 = dx
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = ag
	gt = base.B2i32(ag == 0)
	bV = dx
	goto dR
dS:
	if gt != 0 {
		goto y
	}
	if ag&3 != 0 {
		goto y
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if nb&31 == 5 {
		bW = ag
		goto dY
	}
y:
	goto dT
dU:
	m.StepsLeft = b - 1
	nd = Fn7669(m, ag, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		gx = ag
		gy = 0
		goto x
	}
	dy = nd
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dy
	goto dX
dZ:
	m.StepsLeft = b - 1
	nh = Fn9658(m, dv, bW)
	a = m.M
	b = m.StepsLeft
	gv = 1
	ni = m.G1
	if ni == gv {
		gx = bW
		gy = gv
		goto x
	}
	gw = nh
	goto d0
d1:
	m.G0 = bV + 16
	gz = gw
	goto w
aw:
	a6 = gA
	goto ax
ay:
	gB = nu
	goto az
aA:
	gC = 1
	m.StepsLeft = b - 1
	nx = Fn9569(m, f, 25385018, gC)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == gC {
		h = c
		i = a6
		j = f
		k = H
		l = L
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
	gD = nx
	goto aB
aC:
	a7 = base.B2i32(c == 2)
	I = c + 36
	goto aD
aE:
	if a7 != 0 {
		au = a7
		av = H
		aw = U
		ax = G
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if nB == 0 {
		eD = c
		eE = a7
		eF = f
		eG = H
		eH = L
		eI = U
		eJ = P
		eK = I
		eL = G
		eM = A
		eN = B
		eO = C
		eP = D
		eQ = E
		eR = F
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	nC = base.B2i32(aH <= 0)
	if aH <= 0 {
		au = nC
		av = H
		aw = aH
		ax = G
		goto b
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if nD&32 != 0 {
		goto d2
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	nH = base.B2i32(bY == -1)
	if bY == -1 {
		au = nH
		av = bY
		aw = aH
		ax = G
		goto b
	}
	dA = bY
	dB = I + aH<<2
d3:
	nI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	nJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	bZ = nJ - dA
	b0 = dA
	at = dB
	al = nI
	goto aF
d2:
	nE = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bX = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = base.B2i32(bX == -1)
	if bX == -1 {
		au = nF
		av = bX
		aw = aH
		ax = G
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dA = bX
	dB = nG
	goto d3
aG:
	nL = m.G1
	if nL == 2 {
		goto d4
	}
	b1 = al
	dD = b0
	b2 = bZ
d5:
	nT = m.G1
	if nT == 2 {
		goto d6
	}
	dE = 0
d7:
	n0 = m.G1
	gE = 0
	if base.B2i32(n0 == gE)|base.B2i32(dE == gE) != 0 {
		goto d8
	}
	b3 = b2
d9:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dE == 1) != 0 {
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
		i = bZ
		j = f
		k = b0
		l = L
		n = e
		o = at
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
	ah = gI
	goto aH
d4:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 12
	nP = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	nR = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	b1 = nQ
	dD = nR
	b2 = nS
	goto d5
A:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = gH
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = b1
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = gG
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 12
	gI = 0
	goto z
d6:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	dE = nZ
	goto d7
d8:
	m.StepsLeft = b - 1
	n1 = Fn9642(m, b1, dD, b2)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		gG = b2
		gH = 0
		goto A
	}
	b3 = n1
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn9622(m, b3, b1)
	a = m.M
	b = m.StepsLeft
	gF = 1
	n4 = m.G1
	if n4 == gF {
		gG = b3
		gH = gF
		goto A
	}
	goto eb
ec:
	gI = b3
	goto z
aI:
	gJ = base.B2i32(ah == 2)
	if ah == 2 {
		au = gJ
		av = ah
		aw = at
		ax = al
		goto b
	}
	dG = gJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	oi = Fn9692(m, ah)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		h = c
		i = dG
		j = f
		k = ah
		l = L
		n = e
		o = at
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
	b4 = oi
	goto aL
aM:
	m.StepsLeft = b - 1
	ol = Fn9658(m, f, b4)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		h = c
		i = b4
		j = f
		k = ah
		l = L
		n = e
		o = at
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
	dH = ol
	goto aN
aP:
	m.StepsLeft = b - 1
	op = Fn9569(m, f, 25240286, 3)
	a = m.M
	b = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		h = c
		i = au
		j = f
		k = av
		l = L
		n = e
		o = aw
		p = P
		q = d
		r = I
		s = ax
		t = A
		u = B
		v = C
		w = D
		x = E
		y = F
		z = 13
		goto a
	}
	gK = op
	goto aQ
aR:
	gM = base.B2i32(d == 1)
	if d == 1 {
		ck = gM
		cl = dI
		cm = L
		cn = dJ
		co = P
		cp = I
		cq = dK
		cr = A
		cs = B
		ct = C
		cu = D
		cv = E
		cw = F
		goto i
	}
	gN = gM
	gO = L + 12
	gP = 1
	gQ = 40
	W = base.B2i32(c == 2)
	X = c + 16
	Y = c + 28
	Z = c + 44
	aa = c + 48
	goto aS
aU:
	gR = 1
	m.StepsLeft = b - 1
	ot = Fn9569(m, f, 25385018, gR)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gR {
		h = c
		i = dL
		j = f
		k = S
		l = Q
		n = e
		o = R
		p = dM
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
	gS = ot
	goto aV
aW:
	gT = *(*int32)(unsafe.Add(a, uint32(S-4)))
	b5 = base.B2i32(gT == 0)
	am = gT
	goto aX
aY:
	if b5 != 0 {
		dO = b5
		goto a3
	}
	ox = *(*int32)(unsafe.Add(a, uint32(S)))
	b6 = ox
	goto aZ
a0:
	m.StepsLeft = b - 1
	oz = Fn9569(m, f, am, b6)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		h = c
		i = b6
		j = f
		k = S
		l = Q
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
	dN = oz
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	goto a5
a6:
	gU = 0
	oE = m.G1
	if oE == 2 {
		goto ed
	}
	dP = f
	dQ = 25297580
	a8 = e
	gV = gU
ee:
	oN = m.G1
	if oN == 2 {
		goto ef
	}
	gW = gU
eg:
	oU = m.G1
	if oU == 0 {
		goto eh
	}
	dS = gV
ei:
	oW = m.G1
	gX = 0
	if base.B2i32(oW == gX)|base.B2i32(gW == gX) != 0 {
		goto ej
	}
	gY = a8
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
		i = dO
		j = f
		k = S
		l = Q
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
	g0 = gZ
	goto a7
ed:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 16
	oI = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	oK = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	dP = oJ
	dQ = oK
	a8 = oL
	gV = oM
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
	b8 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dP
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dS
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 16
	gZ = 0
	goto B
ef:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	gW = oT
	goto eg
eh:
	oV = m.G0
	dR = oV - 16
	m.G0 = dR
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = a8
	dS = dR
	goto ei
ej:
	m.StepsLeft = b - 1
	oX = Fn9408(m, dP, dQ, a8)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto em
	}
	gY = oX
	goto ek
el:
	m.G0 = dS + 16
	gZ = gY
	goto B
a8:
	g1 = 1
	m.StepsLeft = b - 1
	pb = Fn9569(m, f, 25336553, g1)
	a = m.M
	b = m.StepsLeft
	pc = m.G1
	if pc == g1 {
		h = c
		i = dT
		j = f
		k = S
		l = Q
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
	b9 = pb
	goto a9
ba:
	if W != 0 {
		aJ = b9
		ay = am
		az = ab
		aA = ai
		goto d
	}
	pe = *(*int32)(unsafe.Add(a, uint32(X)))
	if pe == 0 {
		eD = c
		eE = b9
		eF = f
		eG = S
		eH = Q
		eI = R
		eJ = am
		eK = I
		eL = ab
		eM = ai
		eN = W
		eO = X
		eP = Y
		eQ = Z
		eR = aa
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	pf = base.B2i32(aI <= Q)
	if aI <= Q {
		aJ = pf
		ay = aI
		az = ab
		aA = ai
		goto d
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if pg&32 == 0 {
		goto en
	}
	pi = *(*int32)(unsafe.Add(a, uint32(Z)))
	cb = *(*int32)(unsafe.Add(a, uint32(R+pi-36)))
	pj = base.B2i32(cb == -1)
	if cb == -1 {
		aJ = pj
		ay = aI
		az = ab
		aA = cb
		goto d
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aa)))
	dU = cb
	dV = pk
eo:
	pl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	pm = *(*int32)(unsafe.Add(a, uint32(R+dV-36)))
	cc = pm - dU
	dW = dV
	a9 = pl
	ba = dU
	goto bb
en:
	ca = *(*int32)(unsafe.Add(a, uint32(c+R)))
	ph = base.B2i32(ca == -1)
	if ca == -1 {
		aJ = ph
		ay = aI
		az = ab
		aA = ca
		goto d
	}
	dU = ca
	dV = I + aI<<2
	goto eo
bc:
	po = m.G1
	if po == 2 {
		goto ep
	}
	cd = a9
	dY = ba
	ce = cc
eq:
	pw = m.G1
	if pw == 2 {
		goto er
	}
	dZ = 0
es:
	pD = m.G1
	g2 = 0
	if base.B2i32(pD == g2)|base.B2i32(dZ == g2) != 0 {
		goto et
	}
	cf = ce
eu:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(dZ == 1) != 0 {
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
		i = cc
		j = f
		k = S
		l = Q
		n = e
		o = R
		p = dW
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
	bb = g6
	goto bd
ep:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 12
	ps = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(dX)))
	pu = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	cd = pt
	dY = pu
	ce = pv
	goto eq
D:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = g5
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = cd
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = g4
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 12
	g6 = 0
	goto C
er:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	dZ = pC
	goto es
et:
	m.StepsLeft = b - 1
	pE = Fn9642(m, cd, dY, ce)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		g4 = ce
		g5 = 0
		goto D
	}
	cf = pE
	goto eu
ev:
	m.StepsLeft = b - 1
	Fn9622(m, cf, cd)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	pH = m.G1
	if pH == g3 {
		g4 = cf
		g5 = g3
		goto D
	}
	goto ew
ex:
	g6 = cf
	goto C
be:
	g7 = base.B2i32(bb != 2)
	if bb != 2 {
		d2 = g7
		bc = bb
		cg = a9
		ch = ba
		goto bj
	}
	g8 = g7
	goto bf
bg:
	m.StepsLeft = b - 1
	pV = Fn9569(m, f, 25240286, 3)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == 1 {
		h = c
		i = aJ
		j = f
		k = S
		l = Q
		n = e
		o = R
		p = ay
		q = d
		r = I
		s = az
		t = aA
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 19
		goto a
	}
	d1 = pV
	goto bh
bk:
	m.StepsLeft = b - 1
	pZ = Fn9692(m, bc)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		h = c
		i = d2
		j = f
		k = S
		l = Q
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cg
		t = ch
		u = W
		v = X
		w = Y
		x = Z
		y = aa
		z = 20
		goto a
	}
	ci = pZ
	goto bl
bm:
	m.StepsLeft = b - 1
	p2 = Fn9658(m, f, ci)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		h = c
		i = ci
		j = f
		k = S
		l = Q
		n = e
		o = R
		p = bc
		q = d
		r = I
		s = cg
		t = ch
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
	ha = S + 8
	hb = R + 4
	cj = Q + 1
	hc = base.B2i32(d != cj)
	if d != cj {
		dL = hc
		S = ha
		Q = cj
		R = hb
		dM = d3
		ab = d4
		ai = d5
		goto aT
	}
	hd = hc
	he = ha
	hf = cj
	hg = hb
	goto bp
bq:
	hh = 1
	m.StepsLeft = b - 1
	p6 = Fn9569(m, f, 25332739, hh)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == hh {
		h = c
		i = ck
		j = f
		k = cl
		l = cm
		n = e
		o = cn
		p = co
		q = d
		r = cp
		s = cq
		t = cr
		u = cs
		v = ct
		w = cu
		x = cv
		y = cw
		z = 22
		goto a
	}
	hi = p6
	goto br
bs:
	cx = e + 44
	p9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if p9 == 0 {
		goto E
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = hj
	if d6 == hj {
		goto E
	}
	qa = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	hk = d6 + 4
	qb = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, qb, qa)
	a = m.M
	b = m.StepsLeft
E:
	hl = cx
	goto bt
bu:
	m.G0 = e + 48
	m.StepsLeft = b
	return cy
bw:
	hm = 0
	qe = m.G1
	if qe == 2 {
		goto ey
	}
	eA = d
	ho = hm
ez:
	ql = m.G1
	if ql == 2 {
		goto eA
	}
	hp = hm
eB:
	qs = m.G1
	if qs == 0 {
		goto eC
	}
	eB = eA
	eC = ho
eD:
	qv = m.G1
	hq = 0
	if base.B2i32(qv == hq)|base.B2i32(hp == hq) != 0 {
		goto eE
	}
eF:
	qx = m.G1
	if qx == 0 {
		goto eG
	}
eH:
	qH = m.G1
	if qH == 1 {
		h = el
		i = em
		j = en
		k = eo
		l = ep
		n = e
		o = eq
		p = er
		q = d
		r = es
		s = et
		t = eu
		u = ev
		v = ew
		w = ex
		x = ey
		y = ez
		z = 23
		goto a
	}
	goto bx
ey:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 8
	qi = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(hn)))
	qk = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	eA = qj
	ho = qk
	goto ez
eI:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = 0
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 4
	qD = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = eB
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = eC
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 8
	goto eH
eA:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	hp = qr
	goto eB
eC:
	qt = m.G0
	cz = qt - 16
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz))) = eA
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = 8
	qu = *(*int32)(unsafe.Add(a, _consts[9]))
	eB = qu
	eC = cz
	goto eD
eE:
	m.StepsLeft = b - 1
	Fn5083(m, eB, 25350481, eC)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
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
	qK = *(*int32)(unsafe.Add(a, _consts[20]))
	eS = qK
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5083(m, eS, 25300618, 0)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		h = eS
		i = eE
		j = eF
		k = eG
		l = eH
		n = e
		o = eI
		p = eJ
		q = d
		r = eK
		s = eL
		t = eM
		u = eN
		v = eO
		w = eP
		x = eQ
		y = eR
		z = 24
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, fy, fz, fA, fB, fC, c, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var aG, bL, bM, bm, bN, c8, c9, da, db, cx, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, f2, f3, f4, f5, f6, f7, f8 int32
	var ag, f9, ga, dr, ds, dt, du, dv, gb, cy, dw, ah, aH, a3, gc, dx int32
	var gd, ge, dy, w, dz, ai, n, aj, dA, bO, cz, cA, cB, dB, aI, a4 int32
	var a5, cC, V, a6, a7, H, gf, dC, gg, ak, cD, gh, dD, dE, gi, dF int32
	var gj, bP, a8, o, bn, r, gk, dG, dH, gl, gm, aJ, gn, bQ, gp, gq int32
	var bR, gr, cE, gs, gt, dI, gu, dJ, dK, cF, W, gv, dL, dM, cG, gw int32
	var dN, dO, dP, dQ, X, z, I, Y, J, K, A, B, Z, L, C, gx int32
	var gy, gz, gA, bS, g, f, gB, dR, dS, cH, cI, dT, gC, dU, dV, dW int32
	var aa, x, dX, p, h, q, dY, s, i, dZ, gD, gE, cJ, bT, gF, d0 int32
	var bU, d1, gG, d2, gH, gI, bV, bW, gJ, gK, gL, bo, gM, d3, gN, d4 int32
	var gO, d5, d6, d7, d8, d9, bp, ea, gP, eb, bX, ec, bY, ed, cK, cL int32
	var ee, cM, gQ, bZ, a9, N, aK, gR, ef, cN, b0, cO, b1, b2, b3, b4 int32
	var b5, b6, gS, gT, gU, ba, gV, eg, eh, gW, ei, ej, bq, bb, al, aL int32
	var aM, bc, bd, be, bf, gX, b7, gY, ek, cP, b8, gZ, el, g0, g1, em int32
	var g2, cQ, cR, cS, g3, en, eo, t, cT, br, ep, eq, bg, O, b9, ca int32
	var D, cb, cc, g4, bs, cU, er, g5, es, y, et, am, ab, ac, P, Q int32
	var R, ad, S, T, g6, cd, g7, eu, bt, ce, g8, ev, g9, ew, E, ex int32
	var ey, ez, j, k, u, v, F, G, eA, eB, ha, hb, cV, cf, hc, cg int32
	var cW, eC, eD, hd, he, ch, ci, hf, hg, hh, bu, hi, eE, hj, eF, hk int32
	var eG, eH, eI, eJ, eK, bv, eL, hl, eM, cj, eN, ck, eO, cX, cY, cZ int32
	var c0, hm, cl, cm, cn, bw, hn, eP, bh, eQ, bx, by, ho, co, eR, c1 int32
	var c2, bz, an, ao, ap, aq, ar, hp, bA, hq, hr, hs, l, ht, cp, eS int32
	var hu, eT, aN, eU, hv, bB, bi, eV, hw, eW, hx, eX, hy, eY, hz, cq int32
	var cr, eZ, e0, hA, bC, ae, cs, e1, hB, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, bD, U, bj, bk, bE, bF, bG, bH, bl, bI, bJ, bK, hC int32
	var c3, hD, hE, ct, c4, fc, hF, fd, cu, fe, c5, ff, cv, fg, hG, c6 int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, as, at int32
	var au, av, aw, af, ax, ay, az, aA, aB, aC, aD, aE, aF, hH, c7, fv int32
	var hI, fw, hJ, fx, cw, hK, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, hL, hM, hN, hO, hP, hQ, d, hR, hS, hT int32
	e = 0
	fy = m.G1
	if fy == 2 {
		goto m
	}
	aG = l0
	bL = l1
	bM = l2
	bm = l3
	bN = l4
	c8 = e
	c9 = e
	da = e
	db = e
	cx = e
	dc = e
	dd = e
	de = e
	df = e
	dg = e
	dh = e
	di = e
	dj = e
	dk = e
	dl = e
	dm = e
	dn = e
	do = e
	dp = e
	dq = e
n:
	f2 = m.G1
	if f2 == 2 {
		goto o
	}
	ag = e
p:
	f9 = m.G1
	if f9 == 0 {
		goto q
	}
	cy = c8
	dw = de
	ah = dk
	aH = dm
	a3 = do
r:
	gc = m.G1
	if gc == 0 {
		goto s
	}
	dy = cy
	w = di
	dz = dj
	ai = dl
t:
	n = aG
	aj = dy
	dA = c9
	bO = da
	cz = db
	cA = cx
	cB = dc
	dB = dd
	aI = dw
	a4 = df
	a5 = dg
	cC = dh
	V = dz
	a6 = dn
	a7 = dp
	H = dq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto v
	}
	ak = dA
	cD = dB
w:
	gh = m.G1
	if gh == 0 {
		goto x
	}
	bP = cz
	a8 = cA
	o = cB
	bn = cD
	r = cC
y:
	gk = m.G1
	dG = 0
	if base.B2i32(gk == dG)|base.B2i32(ag == dG) != 0 {
		goto z
	}
	aJ = bP
A:
	gn = m.G1
	if gn != 0 {
		goto B
	}
	bQ = base.B2i32(bM == 0)
C:
	gp = m.G1
	if gp == 0 {
		goto D
	}
	bR = bQ
E:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(ag == 1) != 0 {
		goto F
	}
	dI = aJ
G:
	gu = m.G1
	if gu == 0 {
		goto H
	}
	dK = bR
I:
	cF = dK
	W = dI
i:
	gv = m.G1
	if gv == 0 {
		goto J
	}
	dM = cF
	cG = bn
K:
	gw = m.G1
	if gw|cG == 0 {
		goto L
	}
	dP = dM
	dQ = cG
M:
	X = aj
	z = ak
	I = dP
	Y = a8
	J = dQ
	K = aI
	A = a4
	B = a5
	Z = V
	L = a6
	C = a7
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if gx == 0 {
		goto N
	}
	bS = X
	g = Y
	f = Z
O:
	gB = m.G1
	if gB == 0 {
		goto P
	}
	dV = bS
	dW = z
	aa = I
	x = J
	dX = K
	p = B
	h = L
	q = C
Q:
	dY = dV
	s = dW
	i = dX
	dZ = A
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto S
	}
	cJ = dY
	bT = dZ
T:
	gF = m.G1
	if gF == 0 {
		goto U
	}
	bV = cJ
	bW = bT
V:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(ag == 2) != 0 {
		goto W
	}
	bo = bV
X:
	gM = m.G1
	if gM == 0 {
		goto Y
	}
	d8 = bo
	d9 = bW
Z:
	bp = d8
	ea = d9
aa:
	gP = m.G1
	if gP == 0 {
		goto ab
	}
	cK = bp
	cL = s
	ee = i
	cM = ea
ac:
	gQ = m.G1
	if gQ == 0 {
		goto ad
	}
	bZ = cK
	a9 = cL
	N = ee
	aK = cM
j:
	gR = m.G1
	if gR == 0 {
		goto ae
	}
	cN = bZ
	b0 = a9
	cO = aa
	b1 = x
	b2 = N
	b3 = aK
	b4 = p
	b5 = h
	b6 = q
af:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(ag == 3) != 0 {
		goto ag
	}
	ba = cO
ah:
	gV = m.G1
	if gV == 0 {
		goto ai
	}
	eh = cN
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	ei = b1
	ej = b2
al:
	bq = eh
	bb = b0
	al = ba
	aL = ei
	aM = ej
	bc = b3
	bd = b4
	be = b5
	bf = b6
e:
	gX = m.G1
	if gX != 0 {
		goto am
	}
	b7 = base.B2i32(bN == 0)
an:
	gY = m.G1
	if gY == 0 {
		goto ao
	}
	cP = b7
	b8 = g
ap:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ag == 4) != 0 {
		goto aq
	}
	em = n
ar:
	g2 = m.G1
	if g2 == 0 {
		cw = b8
		goto g
	}
	cQ = em
	cR = cP
	cS = b8
k:
	g3 = m.G1
	if g3 == 0 {
		goto as
	}
	en = cR
	eo = bb
at:
	t = cQ
	cT = en
	br = eo
	ep = al
	eq = cS
	bg = aL
	O = aM
	b9 = bc
	ca = bd
	D = f
	cb = be
	cc = bf
au:
	g4 = m.G1
	if g4 == 0 {
		goto av
	}
	es = cT
	y = ep
	et = eq
aw:
	am = es
	ab = br
	ac = W
	P = et
	Q = b9
	R = ca
	ad = cb
	S = cc
	T = H
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = m.G1
	if g6 != 0 {
		goto ax
	}
	cd = base.B2i32(bg == 0)
ay:
	g7 = m.G1
	if g7 == 0 {
		goto az
	}
	E = cd
	ex = ab
	ey = ac
	ez = P
	j = Q
	k = ad
	u = S
	v = T
aA:
	F = ex
	G = ey
	eA = ez
	eB = R
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = m.G1
	if ha == 0 {
		goto aC
	}
	cV = eA
	cf = eB
aD:
	hc = m.G1
	if hc == 0 {
		goto aE
	}
	ch = cV
	ci = cf
aF:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(ag == 5) != 0 {
		goto aG
	}
	bu = ch
aH:
	hi = m.G1
	if hi == 0 {
		goto aI
	}
	eJ = bu
	eK = ci
aJ:
	bv = eJ
	eL = eK
aK:
	hl = m.G1
	if hl == 0 {
		goto aL
	}
	cX = F
	cY = G
	cZ = bv
	c0 = eL
aM:
	hm = m.G1
	if hm == 0 {
		goto aN
	}
	cl = cX
	cm = cY
	cn = cZ
	bw = c0
l:
	hn = m.G1
	if bw != 0 {
		goto aO
	}
	eP = 1
aP:
	if eP == 0 {
		am = E
		ab = cl
		ac = cm
		P = cn
		Q = j
		R = bw
		ad = k
		S = u
		T = v
		goto b
	}
	bh = cl
	eQ = cm
	bx = cn
	by = bw
aQ:
	ho = m.G1
	if ho == 0 {
		goto aR
	}
	eR = E
	c1 = bh
	c2 = eQ
	bz = bx
	an = j
	ao = by
	ap = k
	aq = u
	ar = v
aS:
	hp = m.G1
	if hp != 0 {
		goto aT
	}
	bA = 0
aU:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(ag == 6) != 0 {
		goto aV
	}
	l = c2
aW:
	ht = m.G1
	if ht == 0 {
		goto aX
	}
	eS = c1
aY:
	hu = m.G1
	if hu == 0 {
		goto aZ
	}
	e6 = bA
	e7 = eS
	e8 = y
	e9 = bz
	fa = o
	fb = r
a0:
	bD = e6
	U = e7
	bj = e8
	bk = l
	bE = e9
	bF = fa
	bG = an
	bH = ao
	bl = fb
	bI = ap
	bJ = aq
	bK = ar
f:
	hC = m.G1
	if hC == 0 {
		goto a1
	}
	fp = bD
	fq = U
	fr = bj
	fs = bk
	ft = bF
	fu = bl
a2:
	as = t
	at = fp
	au = fq
	av = fr
	aw = fs
	af = bE
	ax = ft
	ay = O
	az = bG
	aA = bH
	aB = fu
	aC = D
	aD = bI
	aE = bJ
	aF = bK
c:
	hH = m.G1
	if hH == 0 {
		goto a3
	}
a4:
	fw = af
a5:
	hJ = m.G1
	if hJ != 0 {
		goto a6
	}
	fx = 0
a7:
	cw = fx
g:
	hK = m.G1
	if hK == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 100
	fC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = fD
	bL = f1
	bM = fE
	bm = fF
	bN = fG
	c8 = fH
	c9 = fI
	da = fJ
	db = fK
	cx = fL
	dc = fM
	dd = fN
	de = fO
	df = fQ
	dg = fP
	dh = fR
	di = fS
	dj = fT
	dk = fU
	dl = fV
	dm = fW
	dn = fX
	do = fY
	dp = fZ
	dq = f0
	goto n
d:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = a2
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = a1
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 100
	m.StepsLeft = b
	return 0
o:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ag = f8
	goto p
q:
	ga = m.G0
	dr = 16
	ds = ga - dr
	m.G0 = ds
	dt = aG + 4
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = aG + dr
	gb = *(*int32)(unsafe.Add(a, uint32(dv)))
	cy = base.B2i32(uint32(gb) <= uint32(du))
	dw = du
	ah = dv
	aH = ds
	a3 = dt
	goto r
s:
	if cy != 0 {
		fw = cx
		goto a5
	}
	dx = aG + 20
	gd = *(*int32)(unsafe.Add(a, uint32(dx)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dy = base.B2i32(uint32(ge) < 5)
	w = dx
	dz = gd
	ai = aG + 12
	goto t
v:
	dC = V + aI<<3
	gg = *(*int32)(unsafe.Add(a, uint32(dC)))
	ak = dC
	cD = base.B2i32(gg == -1)
	goto w
x:
	if cD != 0 {
		as = n
		at = aj
		au = ak
		av = bO
		aw = cz
		af = cA
		ax = cB
		ay = aI
		az = a4
		aA = a5
		aB = cC
		aC = V
		aD = a6
		aE = a7
		aF = H
		goto c
	}
	dD = ak + 4
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dE
	gi = *(*int32)(unsafe.Add(a, uint32(ak)))
	dF = n + 3
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	bP = dE
	a8 = dD
	o = dF
	bn = gj
	r = gi
	goto y
z:
	dH = 0
	m.StepsLeft = b - 1
	gl = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, bP, bm, dH)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		aO = n
		aP = aj
		aQ = ak
		aR = bO
		aS = bP
		aT = a8
		aU = bn
		aV = aI
		aW = a4
		aX = a5
		aY = V
		aZ = a6
		a0 = a7
		a1 = H
		a2 = dH
		goto d
	}
	aJ = gl
	goto A
B:
	bQ = bO
	goto C
D:
	if bQ != 0 {
		cF = bQ
		W = aJ
		goto i
	}
	gq = base.B2i32(aJ != 4)
	if aJ != 4 {
		cF = gq
		W = aJ
		goto i
	}
	bR = aH + 12
	goto E
F:
	cE = 1
	m.StepsLeft = b - 1
	gs = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bR, bm, cE)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == cE {
		aO = n
		aP = aj
		aQ = ak
		aR = bR
		aS = aJ
		aT = a8
		aU = bn
		aV = aI
		aW = a4
		aX = a5
		aY = V
		aZ = a6
		a0 = a7
		a1 = H
		a2 = cE
		goto d
	}
	dI = gs
	goto G
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dJ
	dK = dJ
	goto I
J:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dM = dL
	cG = base.B2i32(dL != bn&255)
	goto K
L:
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = base.B2i32(V == dN)
	if V == dN {
		t = n
		cT = aj
		br = ak
		ep = dO
		eq = a8
		bg = aj
		O = aI
		b9 = a4
		ca = a5
		D = V
		cb = a6
		cc = a7
		goto au
	}
	dP = dO
	dQ = aj
	goto M
N:
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	gz = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bS = base.B2i32(4 < uint32(gA))
	g = gz
	f = gy
	goto O
P:
	if bS != 0 {
		cN = bS
		b0 = z
		cO = I
		b1 = J
		b2 = K
		b3 = A
		b4 = B
		b5 = L
		b6 = C
		goto af
	}
	dR = -1
	dS = 1
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	dT = base.B2i32(uint32(cH) < uint32(cI))
	if dT != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(ai)))
		dU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		dV = dU
		dW = f + cH<<3
		aa = dR
		x = dS
		dX = cH
		p = dU
		h = cI
		q = gC
		goto Q
	}
	bq = dT
	bb = z
	al = dR
	aL = dS
	aM = -1
	bc = A
	bd = B
	be = cI
	bf = C
	goto e
S:
	gE = *(*int32)(unsafe.Add(a, uint32(s)))
	cJ = 0
	bT = base.B2i32(r != gE)
	goto T
U:
	if bT != 0 {
		bp = cJ
		ea = bT
		goto aa
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bU = base.B2i32(g != d0)
	if bU != 0 {
		gH = *(*int32)(unsafe.Add(a, uint32(n+8)))
		gI = *(*int32)(unsafe.Add(a, uint32(gH)))
		bV = d0
		bW = gI
		goto V
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	gG = base.B2i32(f != d1)
	if f != d1 {
		X = gG
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = bU
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d2 = base.B2i32(i == -2)
	if i == -2 {
		X = d2
		z = s
		I = i
		Y = g
		J = x
		K = i
		A = bU
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	bq = d2
	bb = s
	al = i
	aL = x
	aM = i
	bc = bU
	bd = p
	be = h
	bf = q
	goto e
W:
	m.StepsLeft = b - 1
	gK = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, g, bV)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aO = n
		aP = bV
		aQ = s
		aR = aa
		aS = W
		aT = g
		aU = x
		aV = i
		aW = bW
		aX = p
		aY = f
		aZ = h
		a0 = q
		a1 = H
		a2 = 2
		goto d
	}
	bo = gK
	goto X
Y:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gN = base.B2i32(p != d3)
	if p != d3 {
		X = bo
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = gN
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	gO = base.B2i32(h != d4)
	if h != d4 {
		X = bo
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = gO
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d5 = base.B2i32(bo == 0)
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	d7 = base.B2i32(q != d6)
	if q != d6 {
		X = d5
		z = s
		I = aa
		Y = g
		J = x
		K = i
		A = d7
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	d8 = d5
	d9 = d7
	goto Z
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	bX = base.B2i32(f != eb)
	if f != eb {
		bZ = bp
		a9 = s
		N = i
		aK = bX
		goto j
	}
	if bp != 0 {
		bZ = bp
		a9 = s
		N = i
		aK = bX
		goto j
	}
	ec = s + 8
	bY = i + 1
	ed = base.B2i32(h != bY)
	if h != bY {
		dY = ed
		s = ec
		i = bY
		dZ = bX
		goto R
	}
	cK = ed
	cL = ec
	ee = bY
	cM = bX
	goto ac
ad:
	bq = cK
	bb = cL
	al = aa
	aL = 1
	aM = -1
	bc = cM
	bd = p
	be = h
	bf = q
	goto e
ae:
	if aK != 0 {
		X = bZ
		z = a9
		I = aa
		Y = g
		J = x
		K = N
		A = aK
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	ef = base.B2i32(N == -2)
	if N == -2 {
		X = ef
		z = a9
		I = N
		Y = g
		J = x
		K = N
		A = aK
		B = p
		Z = f
		L = h
		C = q
		goto a
	}
	bq = ef
	bb = a9
	al = N
	aL = x
	aM = N
	bc = aK
	bd = p
	be = h
	bf = q
	goto e
ag:
	m.StepsLeft = b - 1
	gT = Fn9482(m, n, r, g)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aO = n
		aP = cN
		aQ = b0
		aR = cO
		aS = W
		aT = g
		aU = b1
		aV = b2
		aW = b3
		aX = b4
		aY = f
		aZ = b5
		a0 = b6
		a1 = H
		a2 = 3
		goto d
	}
	ba = gT
	goto ah
ai:
	eg = base.B2i32(ba == -2)
	if ba == -2 {
		X = eg
		z = b0
		I = ba
		Y = g
		J = b1
		K = b2
		A = b3
		B = b4
		Z = f
		L = b5
		C = b6
		goto a
	}
	eh = eg
	goto aj
ak:
	ei = 0
	ej = ba - 2
	goto al
am:
	b7 = bq
	goto an
ao:
	if b7 != 0 {
		cQ = n
		cR = b7
		cS = g
		goto k
	}
	ek = base.B2i32(al != -1)
	if al != -1 {
		cQ = n
		cR = ek
		cS = g
		goto k
	}
	cP = ek
	b8 = 1
	goto ap
aq:
	el = 1
	m.StepsLeft = b - 1
	g0 = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, 0, bm, el)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == el {
		aO = n
		aP = cP
		aQ = bb
		aR = al
		aS = W
		aT = b8
		aU = aL
		aV = aM
		aW = bc
		aX = bd
		aY = f
		aZ = be
		a0 = bf
		a1 = H
		a2 = 4
		goto d
	}
	em = g0
	goto ar
as:
	en = aL
	eo = f + aM<<3
	goto at
av:
	bs = 0
	cU = W - 1
	switch cU {
	case 0:
		cw = bs
		goto g
	case 1:
	case 2:
		goto a9
	default:
		as = t
		at = cT
		au = br
		av = cU
		aw = W
		af = bs
		ax = o
		ay = O
		az = b9
		aA = ca
		aB = r
		aC = D
		aD = cb
		aE = cc
		aF = H
		goto c
	}
	er = br + 4
	g5 = *(*int32)(unsafe.Add(a, uint32(er)))
	es = er
	y = g5
	et = bs
	goto aw
a9:
	if bN != 0 {
		as = t
		at = bg
		au = br
		av = cU
		aw = W
		af = bs
		ax = o
		ay = O
		az = b9
		aA = ca
		aB = r
		aC = D
		aD = cb
		aE = cc
		aF = H
		goto c
	}
	cw = bs
	goto g
ax:
	cd = am
	goto ay
az:
	if cd != 0 {
		eR = cd
		c1 = ab
		c2 = ac
		bz = P
		an = Q
		ao = R
		ap = ad
		aq = S
		ar = T
		goto aS
	}
	eu = 1
	bt = *(*int32)(unsafe.Add(a, uint32(a3)))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	g8 = base.B2i32(uint32(ce) <= uint32(bt))
	if uint32(ce) <= uint32(bt) {
		as = t
		at = eu
		au = bt
		av = y
		aw = g8
		af = P
		ax = o
		ay = O
		az = Q
		aA = R
		aB = r
		aC = D
		aD = ce
		aE = S
		aF = T
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	E = eu
	ex = bt
	ey = ew + bt<<3
	ez = ev
	j = ew
	k = ce
	u = ev
	v = g9
	goto aA
aC:
	hb = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = 0
	cf = base.B2i32(r != hb)
	goto aD
aE:
	if cf != 0 {
		bv = cV
		eL = cf
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G+4)))
	cW = base.B2i32(cg != y)
	if cW != 0 {
		hd = *(*int32)(unsafe.Add(a, uint32(t+8)))
		he = *(*int32)(unsafe.Add(a, uint32(hd)))
		ch = cg
		ci = he
		goto aF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	eD = base.B2i32(j != eC)
	if j != eC {
		am = E
		ab = F
		ac = eD
		P = cg
		Q = j
		R = cW
		ad = k
		S = u
		T = v
		goto b
	}
	bh = F
	eQ = eD
	bx = cg
	by = cW
	goto aQ
aG:
	m.StepsLeft = b - 1
	hg = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, y, ch)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aO = t
		aP = E
		aQ = F
		aR = y
		aS = G
		aT = ch
		aU = bg
		aV = O
		aW = j
		aX = ci
		aY = D
		aZ = k
		a0 = u
		a1 = v
		a2 = 5
		goto d
	}
	bu = hg
	goto aH
aI:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	hj = base.B2i32(u != eE)
	if u != eE {
		am = E
		ab = F
		ac = G
		P = bu
		Q = j
		R = hj
		ad = k
		S = u
		T = v
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	hk = base.B2i32(k != eF)
	if k != eF {
		am = E
		ab = F
		ac = G
		P = bu
		Q = j
		R = hk
		ad = k
		S = u
		T = v
		goto b
	}
	eG = base.B2i32(bu == 0)
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	eI = base.B2i32(v != eH)
	if v != eH {
		am = E
		ab = F
		ac = G
		P = eG
		Q = j
		R = eI
		ad = k
		S = u
		T = v
		goto b
	}
	eJ = eG
	eK = eI
	goto aJ
aL:
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = base.B2i32(eM != j)
	if eM != j {
		cl = F
		cm = G
		cn = bv
		bw = cj
		goto l
	}
	if bv != 0 {
		cl = F
		cm = G
		cn = bv
		bw = cj
		goto l
	}
	eN = G + 8
	ck = F + 1
	eO = base.B2i32(k != ck)
	if k != ck {
		F = ck
		G = eN
		eA = eO
		eB = cj
		goto aB
	}
	cX = ck
	cY = eN
	cZ = eO
	c0 = cj
	goto aM
aN:
	as = t
	at = 1
	au = cX
	av = y
	aw = cY
	af = cZ
	ax = o
	ay = O
	az = j
	aA = c0
	aB = r
	aC = D
	aD = k
	aE = u
	aF = v
	goto c
aO:
	eP = hn
	goto aP
aR:
	co = bh + 2
	switch co {
	case 0:
		am = E
		ab = bh
		ac = co
		P = bx
		Q = j
		R = by
		ad = k
		S = u
		T = v
		goto b
	case 1:
		as = t
		at = E
		au = bh
		av = y
		aw = co
		af = bx
		ax = o
		ay = O
		az = j
		aA = by
		aB = r
		aC = D
		aD = k
		aE = u
		aF = v
		goto c
	default:
		bD = E
		U = bh
		bj = y
		bk = co
		bE = bx
		bF = o
		bG = j
		bH = by
		bl = r
		bI = k
		bJ = u
		bK = v
		goto f
	}
aT:
	bA = eR
	goto aU
aV:
	m.StepsLeft = b - 1
	hr = Fn9487(m, t, r, y)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		aO = t
		aP = bA
		aQ = c1
		aR = y
		aS = c2
		aT = bz
		aU = bg
		aV = O
		aW = an
		aX = ao
		aY = D
		aZ = ap
		a0 = aq
		a1 = ar
		a2 = 6
		goto d
	}
	l = hr
	goto aW
aX:
	cp = l + 2
	switch cp {
	case 0:
		am = bA
		ab = cp
		ac = l
		P = bz
		Q = an
		R = ao
		ad = ap
		S = aq
		T = ar
		goto b
	case 1:
		as = t
		at = bA
		au = cp
		av = y
		aw = l
		af = bz
		ax = o
		ay = O
		az = an
		aA = ao
		aB = r
		aC = D
		aD = ap
		aE = aq
		aF = ar
		goto c
	default:
	}
	eS = cp
	goto aY
aZ:
	eT = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	eU = base.B2i32(uint32(aN) < 5)
	if eU == eT {
		goto ba
	}
	bB = eT
bb:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	switch bi {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	eY = bB + l<<2
	hz = *(*int32)(unsafe.Add(a, uint32(eY)))
	cq = eY
	cr = hz
h:
	eZ = 0
	if eU == eZ {
		goto bf
	}
	bC = cq
	ae = eZ
bg:
	cs = cr - 2
	switch bi {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	e5 = ae + l<<2
	*(*int32)(unsafe.Add(a, uint32(e5))) = 1
	e6 = e5
	e7 = cs
	e8 = bC
	e9 = bi
	fa = ae
	fb = aN
	goto a0
ba:
	hv = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = int32(int64(hv) + int64(int32(8)<<(uint(aN)%32)))
	goto bb
be:
	eX = bB + l<<2
	hy = *(*int32)(unsafe.Add(a, uint32(eX)))
	cq = eX
	cr = hy
	goto h
bd:
	eW = bB + l<<1
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	cq = eW
	cr = hx
	goto h
bc:
	eV = bB + l
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	cq = eV
	cr = hw
	goto h
bf:
	e0 = int32(8) << (uint(aN) % 32)
	hA = *(*int32)(unsafe.Add(a, uint32(w)))
	bC = e0
	ae = int32(int64(e0) + int64(hA))
	goto bg
bj:
	e4 = ae + l<<2
	*(*int32)(unsafe.Add(a, uint32(e4))) = 1
	bD = e4
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
bi:
	e2 = 1
	e3 = ae + l<<(uint(e2)%32)
	*(*uint16)(unsafe.Add(a, uint32(e3))) = uint16(e2)
	bD = e3
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
bh:
	e1 = l + ae
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(hB)
	bD = e1
	U = cs
	bj = bC
	bk = l
	bE = bi
	bF = ae
	bG = an
	bH = ao
	bl = aN
	bI = ap
	bJ = aq
	bK = ar
	goto f
a1:
	c3 = U << 3
	*(*int32)(unsafe.Add(a, uint32(D+c3))) = -1
	hD = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hD - 1
	hE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hE == U {
		goto bk
	}
	fk = U
	fl = bj
	fm = bk
	fn = c3
	fo = bl
bl:
	fp = bg
	fq = fk
	fr = fl
	fs = fm
	ft = fn
	fu = fo
	goto a2
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	c4 = U + 1
	if uint32(c4) < uint32(ct) {
		goto bm
	}
	fc = c4
bn:
	hF = *(*int32)(unsafe.Add(a, uint32(w)))
	fd = U
	cu = c3 + hF + 8
	fe = c4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = fd + 1
	ff = base.B2i32(uint32(c5) < uint32(ct))
	if ff == 0 {
		goto bp
	}
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	fg = cu + 8
	hG = base.B2i32(cv == -1)
	if cv == -1 {
		fd = c5
		cu = fg
		fe = cv
		goto bo
	}
	c6 = c5
	fh = hG
	fi = fg
	fj = cv
bq:
	*(*int32)(unsafe.Add(a, uint32(a3))) = c6
	fk = c6
	fl = fh
	fm = ct
	fn = fi
	fo = fj
	goto bl
bm:
	fc = ct
	goto bn
bp:
	c6 = fc
	fh = ff
	fi = cu
	fj = fe
	goto bq
a3:
	c7 = ay + 1
	fv = *(*int32)(unsafe.Add(a, uint32(ah)))
	hI = base.B2i32(uint32(c7) < uint32(fv))
	if uint32(c7) < uint32(fv) {
		n = as
		aj = at
		dA = au
		bO = av
		cz = aw
		cA = af
		cB = ax
		dB = hI
		aI = c7
		a4 = az
		a5 = aA
		cC = aB
		V = aC
		a6 = aD
		a7 = aE
		H = aF
		goto u
	}
	goto a4
a6:
	fx = fw
	goto a7
a8:
	m.G0 = aH + 16
	m.StepsLeft = b
	return cw
}
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, fR, fS, fT, fU, fV, h, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, c, aV, i, dF, aW, aX, I int32
	var dG, cw, aY, dH, J, aZ, Y, a0, K, L, N, ge, gf, gg, gh, gi int32
	var gj, gk, o, gl, dI, bn, cx, cy, j, a1, gm, dJ, gn, gp, bo, gq int32
	var bp, gr, dK, dL, dM, aa, dN, ab, dO, aC, a2, bq, a3, a4, gs, cz int32
	var ag, br, gt, dP, dQ, dR, cA, cB, gu, gv, dS, gw, cC, gx, ac, bs int32
	var gy, gz, gA, ah, gB, gC, gD, gE, dT, a5, gF, aD, aE, aF, aG, gG int32
	var gH, gI, dU, bt, dV, cD, cE, cF, gJ, dW, dX, cG, cH, cI, cJ, cK int32
	var cL, cM, gK, gL, dY, dZ, bu, bv, gM, d0, gN, gO, gP, d1, bw, gQ int32
	var d2, d3, gR, gS, cN, d4, bx, by, bz, bA, Z, bB, f, bC, bD, gT int32
	var a6, gU, gV, gW, gX, gY, a7, gZ, g0, g1, g2, g3, Q, d5, d6, cO int32
	var cP, g4, g5, g6, g7, g8, g9, ha, bE, hb, d7, bF, bG, hc, d8, hd int32
	var d9, he, hf, ad, hg, bH, cQ, bI, bJ, hh, ea, eb, bK, bL, hi, ec int32
	var hj, hk, ed, hl, ee, cR, hm, hn, ef, ho, eg, eh, cS, cT, hp, hq int32
	var hr, hs, ei, ai, ht, ej, cU, cV, cW, cX, cY, hu, hv, hw, hx, hy int32
	var hz, a8, hA, hB, hC, hD, hE, cZ, hF, ek, hG, c0, c1, p, c2, O int32
	var T, hH, bM, hI, hJ, el, hK, hL, em, c3, bN, aH, d, P, hM, hN int32
	var en, hO, hP, eo, ep, U, V, R, g, e, eq, c4, c5, aj, W, hQ int32
	var c6, hR, aI, ak, hS, er, hT, c7, es, et, eu, ev, bO, a9, c8, hU int32
	var hV, hW, X, hX, ba, hY, bP, bQ, hZ, h0, h1, bR, al, k, h2, ew int32
	var ex, h3, ey, h4, h5, h6, h7, h8, ez, h9, ia, bS, eA, ib, ic, id int32
	var ie, ig, ih, ii, eB, ij, ik, bT, il, eC, c9, im, in, aJ, io, eD int32
	var ip, eE, iq, ir, is, it, iu, iv, eF, iw, ix, iy, eG, iz, eH, eI int32
	var q, iA, bU, iB, ae, iC, da, iD, iE, iF, iG, iH, bV, iI, iJ, iK int32
	var iL, db, bW, eJ, eK, iM, iN, iO, iP, iQ, iR, iS, eL, iT, iU, dc int32
	var dd, bX, iV, eM, iW, iX, eN, iY, iZ, eO, i0, i1, i2, i3, i4, i5 int32
	var bY, i6, i7, i8, eP, i9, bZ, ja, jb, eQ, de, jc, df, jd, je, jf int32
	var jg, jh, b0, ji, jj, jk, jl, dg, b1, eR, eS, jm, jn, jo, jp, jq int32
	var jr, js, eT, jt, ju, dh, di, b2, jv, eU, jw, jx, eV, jy, jz, eW int32
	var jA, jB, jC, jD, jE, jF, b3, jG, jH, jI, eX, jJ, b4, jK, eY, eZ int32
	var e0, jL, e1, e2, b5, dj, jM, dk, jN, jO, jP, jQ, jR, b6, jS, jT int32
	var jU, jV, dl, b7, e3, e4, jW, jX, jY, jZ, j0, j1, j2, e5, j3, j4 int32
	var dm, dn, b8, j5, e6, j6, j7, e7, j8, j9, e8, ka, kb, kc, kd, ke int32
	var kf, b9, kg, kh, ki, e9, kj, ca, kk, fa, fb, am, bb, aK, aL, kl int32
	var do, km, fc, cb, cc, cd, ce, kn, cf, ko, kp, cg, kq, kr, ks, fd int32
	var fe, kt, ku, ff, fg, bc, bd, be, bf, bg, bh, kv, kw, fh, aM, aN int32
	var ch, aO, an, aP, aQ, kx, ci, fi, dp, dq, ky, fj, bi, fk, dr, ds int32
	var fl, dt, du, dv, dw, kz, fm, dx, fn, bj, ao, bk, fo, dy, kA, aR int32
	var aS, dz, kB, aT, bl, fp, cj, fq, fr, fs, ft, fu, fv, fw, af, dA int32
	var aU, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, kC, fx, fy, fz, fA int32
	var fB, fC, fD, fE, ap, aq, S, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, kD, fF, cu, dB, kE, kF, kG, fG, fH, cv, fI, fJ, kH, kI int32
	var kJ, fK, dC, kK, fL, fM, kL, kM, dD, dE, kN, kO, kP, fN, kQ, kR int32
	var fO, kS, fP, fQ, bm, kT, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, kU, kV, kW, kX, kY, kZ, l, k0, k1 int32
	var k2 int32
	n = 0
	fR = m.G1
	if fR == 2 {
		goto z
	}
	c = l0
	aV = l1
	i = l2
	dF = n
	aW = n
	aX = n
	I = n
	dG = n
	cw = n
	aY = n
	dH = n
	J = n
	aZ = n
	Y = n
	a0 = n
	K = n
	L = n
	N = n
A:
	ge = m.G1
	if ge == 2 {
		goto B
	}
	o = n
C:
	gl = m.G1
	if gl == 0 {
		goto D
	}
	cy = dF
	j = dG
	a1 = dH
E:
	gm = m.G1
	dJ = 0
	if base.B2i32(gm == dJ)|base.B2i32(o == dJ) != 0 {
		goto F
	}
	bo = cw
G:
	gq = m.G1
	if gq != 0 {
		goto H
	}
	bp = base.B2i32(c == 0)
I:
	gr = m.G1
	if gr == 0 {
		goto J
	}
	dL = bp
	dM = aW
K:
	aa = aV
	dN = dL
	ab = dM
	dO = aX
	aC = bo
	a2 = aY
	bq = a1
	a3 = aZ
	a4 = a0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto M
	}
	ag = dN
	br = dO
N:
	gt = m.G1
	if gt == 0 {
		goto O
	}
	cB = br
P:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	cC = ag
R:
	gx = m.G1
	if gx == 0 {
		goto S
	}
T:
	ac = cC
	bs = cB
U:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 2) != 0 {
		goto V
	}
	ah = bq
W:
	gB = m.G1
	if gB|aC != 0 {
		goto X
	}
	a5 = 0
Y:
	gF = m.G1
	if gF == 0 {
		goto Z
	}
	aD = bs
	aE = a2
	aF = a3
	aG = a4
aa:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(o == 4) != 0 {
		goto ab
	}
ac:
	gI = m.G1
	if gI == 0 {
		goto ad
	}
	cD = aa
	cE = ac
	cF = ab
ae:
	gJ = m.G1
	if gJ == 0 {
		bx = cD
		by = cE
		bz = cF
		bA = aD
		Z = a5
		bB = aE
		f = ah
		bC = aF
		bD = aG
		goto j
	}
	dW = cD
	dX = cE
	cG = cF
	cH = aD
	cI = a5
	cJ = aE
	cK = ah
	cL = aF
	cM = aG
af:
	gK = m.G1
	if gK == 0 {
		goto ag
	}
	bu = dW
	bv = dX
ah:
	gM = m.G1
	if bu != 0 {
		goto ai
	}
	d0 = 1
aj:
	if d0 != 0 {
		goto ak
	}
	bw = bv
al:
	gQ = m.G1
	if gQ == 0 {
		goto am
	}
	d4 = cK
an:
	bx = bu
	by = bw
	bz = cG
	bA = cH
	Z = cI
	bB = cJ
	f = d4
	bC = cL
	bD = cM
j:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
ap:
	hE = m.G1
	if hE == 0 {
		goto aq
	}
	c1 = bx
	p = by
	c2 = bz
	O = bC
	T = bD
ar:
	hH = m.G1
	if hH == 0 {
		goto as
	}
	c3 = c1
	bN = c2
	aH = bA
	d = bB
	P = Y
at:
	hM = m.G1
	if hM == 0 {
		goto au
	}
	eo = c3
	ep = bN
	U = L
	V = N
av:
	R = eo
	g = p
	e = ep
	eq = aH
	c4 = I
	c5 = Z
	aj = J
	W = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if hQ != 0 {
		goto ax
	}
	c6 = base.B2i32(P == 0)
ay:
	hR = m.G1
	if hR == 0 {
		goto az
	}
	bO = c6
	a9 = c4
	c8 = c5
aA:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(o == 7) != 0 {
		goto aB
	}
	X = c8
aC:
	hX = m.G1
	if hX != 0 {
		goto aD
	}
	ba = base.B2i32(e != X)
aE:
	hY = m.G1
	if hY == 0 {
		goto aF
	}
	bP = ba
	bQ = a9
aG:
	hZ = m.G1
	if hZ == 0 {
		goto aH
	}
	bR = bP
	al = bQ
	k = aj
aI:
	h2 = m.G1
	if h2|bR == 0 {
		goto aJ
	}
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(o == 8) != 0 {
		goto aK
	}
	eH = W
aL:
	eI = bR
	q = eH
aM:
	iA = m.G1
	if iA != 0 {
		goto aN
	}
	bU = base.B2i32(al == 0)
aO:
	iB = m.G1
	if iB == 0 {
		goto aP
	}
	ae = bU
aQ:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(o == 9) != 0 {
		goto aR
	}
	bZ = al
aS:
	ja = m.G1
	if ja == 0 {
		goto aT
	}
	de = bZ
aU:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(o == 10) != 0 {
		goto aV
	}
	b4 = de
aW:
	jK = m.G1
	if jK == 0 {
		goto aX
	}
	eZ = ae
	e0 = b4
aY:
	jL = m.G1
	if jL == 0 {
		goto aZ
	}
	b5 = eZ
	dj = e0
a0:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(o == 11) != 0 {
		goto a1
	}
	ca = dj
a2:
	kk = m.G1
	if kk == 0 {
		goto a3
	}
	fb = ca
a4:
	am = b5
	bb = fb
	aK = k
	aL = q
d:
	kl = m.G1
	if kl == 0 {
		goto a5
	}
	fc = bb
a6:
	cb = am
	cc = fc
	cd = aK
	ce = aL
k:
	kn = m.G1
	if kn != 0 {
		goto a7
	}
	cf = base.B2i32(R == g)
a8:
	ko = m.G1
	if ko == 0 {
		goto a9
	}
	cg = cf
ba:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(o == 12) != 0 {
		goto bb
	}
	fd = cg
bc:
	fe = fd
bd:
	kt = m.G1
	if kt == 0 {
		goto be
	}
	ff = g
	fg = fe
bf:
	bc = ff
	bd = fg
	be = cb
	bf = cc
	bg = cd
	bh = ce
e:
	kv = m.G1
	if kv == 0 {
		goto bg
	}
	fh = X
bh:
	aM = bc
	aN = bd
	ch = be
	aO = bf
	an = fh
	aP = bg
	aQ = bh
h:
	kx = m.G1
	if kx == 0 {
		goto bi
	}
	dp = R
	dq = ch
bj:
	ky = m.G1
	if ky == 0 {
		ap = c
		aq = dp
		S = aM
		ar = aN
		as = dq
		at = aO
		au = an
		av = d
		aw = f
		ax = aP
		ay = P
		az = aQ
		aA = U
		aB = V
		goto b
	}
	fj = dp
	bi = aM
	fk = aN
	dr = dq
	ds = aO
	fl = an
	dt = aP
	du = aQ
	dv = U
	dw = V
bk:
	kz = m.G1
	if kz == 0 {
		goto bl
	}
	fq = fj
	fr = bi
	fs = fk
	ft = fl
	fu = d
	fv = f
	fw = P
bm:
	af = fq
	dA = fr
	aU = fs
	ck = dr
	cl = ds
	cm = ft
	cn = fu
	co = fv
	cp = dt
	cq = fw
	cr = du
	cs = dv
	ct = dw
bn:
	kC = m.G1
	if kC == 0 {
		goto bo
	}
	fD = c
	fE = dA
bp:
	ap = fD
	aq = af
	S = fE
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
b:
	kD = m.G1
	if kD == 0 {
		goto bq
	}
	cu = ap
	dB = aq
br:
	kE = m.G1
	kF = m.G1
	if kF != 0 {
		goto bs
	}
	if cu == 0 {
		goto bt
	}
	fG = 127
	fH = int32(uint32(dB)>>22) & fG
	cv = fH
	fI = base.B2i32(fH != fG)
bu:
	if fI != 0 {
		goto bv
	}
	fJ = 1
bw:
	if fJ != 0 {
		goto bx
	}
	dC = cv
by:
	kK = m.G1
	if kK == 0 {
		goto bz
	}
f:
	kO = m.G1
	if kO == 0 {
		goto bA
	}
	fQ = O
bB:
	bm = fQ
g:
	kT = m.G1
	if kT == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 72
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(h)))
	fX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ga = *(*int32)(unsafe.Add(a, uint32(h)+60))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(h)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = fW
	aV = gd
	i = fX
	dF = fY
	aW = fZ
	aX = f0
	I = f2
	dG = f1
	cw = f3
	aY = f4
	dH = f5
	J = f6
	aZ = f7
	Y = f8
	a0 = f9
	K = ga
	L = gb
	N = gc
	goto A
a:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = H
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = G
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 72
	m.StepsLeft = b
	return 0
B:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	o = gk
	goto C
D:
	dI = m.G0
	bn = dI - 288
	m.G0 = bn
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = cx
	cy = dI
	j = bn
	a1 = cx
	goto E
F:
	m.StepsLeft = b - 1
	gn = Fn9615(m, i)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		r = c
		s = aV
		t = cy
		u = aW
		v = aX
		w = I
		x = cw
		y = aY
		z = a1
		A = J
		B = aZ
		C = Y
		D = a0
		E = K
		F = L
		G = N
		H = 0
		goto a
	}
	bo = gn
	goto G
H:
	bp = cy
	goto I
J:
	if bp != 0 {
		dW = aV
		dX = bp
		cG = aW
		cH = aX
		cI = bo
		cJ = aY
		cK = a1
		cL = aZ
		cM = a0
		goto af
	}
	dK = base.B2i32(c <= 0)
	if c <= 0 {
		bx = aV
		by = dK
		bz = aW
		bA = aX
		Z = bo
		bB = aY
		f = a1
		bC = aZ
		bD = a0
		goto j
	}
	dL = dK
	dM = 0
	goto K
M:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cz
	ag = cz
	br = base.B2i32(cz == 0)
	goto N
O:
	if br != 0 {
		cA = br
		goto l
	}
	dP = ag & 3
	if dP != 0 {
		cA = dP
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	dR = base.B2i32(dQ&31 == 5)
	if dQ&31 == 5 {
		ac = ag
		bs = dR
		goto U
	}
	cA = dR
l:
	cB = cA
	goto P
Q:
	m.StepsLeft = b - 1
	gv = Fn7669(m, ag, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	dS = 1
	gw = m.G1
	if gw == dS {
		r = c
		s = aa
		t = ag
		u = ab
		v = cB
		w = I
		x = aC
		y = a2
		z = bq
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = dS
		goto a
	}
	cC = gv
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC
	goto T
V:
	m.StepsLeft = b - 1
	gz = Fn4645(m, i, ac)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = bs
		w = I
		x = aC
		y = a2
		z = bq
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = 2
		goto a
	}
	ah = gz
	goto W
X:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(o == 3) != 0 {
		goto bD
	}
	dT = aC
bE:
	a5 = dT
	goto Y
bD:
	m.StepsLeft = b - 1
	gD = Fn9615(m, ac)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = bs
		w = I
		x = aC
		y = a2
		z = ah
		A = J
		B = a3
		C = Y
		D = a4
		E = K
		F = L
		G = N
		H = 3
		goto a
	}
	dT = gD
	goto bE
Z:
	aD = j + 16
	aE = j + 12
	aF = j + 8
	aG = base.B2i32(ab == 0)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9882(m, ac, aD, aG, aE, aF, ah)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		r = c
		s = aa
		t = ac
		u = ab
		v = aD
		w = I
		x = a5
		y = aE
		z = ah
		A = J
		B = aF
		C = Y
		D = aG
		E = K
		F = L
		G = N
		H = 4
		goto a
	}
	goto ac
ad:
	dU = aa + 4
	bt = ab + 1
	dV = base.B2i32(bt != c)
	if bt != c {
		aa = dU
		dN = dV
		ab = bt
		dO = aD
		aC = a5
		a2 = aE
		bq = ah
		a3 = aF
		a4 = aG
		goto L
	}
	cD = dU
	cE = dV
	cF = bt
	goto ae
ag:
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	dY = 127
	dZ = int32(uint32(gL)>>22) & dY
	bu = base.B2i32(dZ != dY)
	bv = dZ
	goto ah
ai:
	d0 = gM
	goto aj
ak:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(o == 5) != 0 {
		goto bF
	}
	d1 = bv
bG:
	bw = d1
	goto al
bF:
	m.StepsLeft = b - 1
	gO = Fn4608(m, i)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		r = c
		s = bu
		t = bv
		u = cG
		v = cH
		w = I
		x = cI
		y = cJ
		z = cK
		A = J
		B = cL
		C = Y
		D = cM
		E = K
		F = L
		G = N
		H = 5
		goto a
	}
	d1 = gO
	goto bG
am:
	d2 = 0
	if bw < d2 {
		cN = d2
		goto m
	}
	d3 = bw & 16777215
	gR = *(*int32)(unsafe.Add(a, _consts[88]))
	if gR <= d3 {
		cN = 0
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d3<<4)+uint32(_consts[89])))
	cN = gS
m:
	d4 = cN
	goto an
ao:
	a6 = 0
	gU = m.G1
	if gU == 2 {
		goto bH
	}
	Q = i
	d5 = a6
	d6 = a6
	cO = a6
	cP = a6
bI:
	g4 = m.G1
	if g4 == 2 {
		goto bJ
	}
	bE = a6
bK:
	hb = m.G1
	if hb == 0 {
		goto bL
	}
	bF = d5
	bG = d6
bM:
	hc = m.G1
	if bG != 0 {
		goto bN
	}
	d8 = 1
bO:
	if d8 == 0 {
		ai = bF
		goto c
	}
	hd = m.G1
	d9 = 0
	if base.B2i32(hd == d9)|base.B2i32(bE == d9) != 0 {
		goto bP
	}
bQ:
	hf = m.G1
	if hf == 0 {
		goto bR
	}
	bH = bF
	cQ = bG
	bI = cO
	bJ = cP
bS:
	hh = m.G1
	if hh == 0 {
		goto bT
	}
	bK = bH
	bL = cQ
bU:
	hi = m.G1
	if bL != 0 {
		goto bV
	}
	ec = 1
bW:
	if ec != 0 {
		goto bX
	}
	cR = bK
bY:
	hm = m.G1
	if hm == 0 {
		goto bZ
	}
	eg = cR
	eh = bL
b0:
	cS = eg
	cT = eh
b1:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(bE == 2) != 0 {
		goto b2
	}
b3:
	hr = m.G1
	if hr == 0 {
		goto b4
	}
	ei = cS
b5:
	ai = ei
c:
	ht = m.G1
	ej = 3145728
	if base.B2i32(ht == 0)&base.B2i32(ai&ej == ej) != 0 {
		goto b6
	}
n:
	hD = m.G1
	if hD == 1 {
		r = c
		s = bx
		t = by
		u = bz
		v = bA
		w = I
		x = Z
		y = bB
		z = f
		A = J
		B = bC
		C = Y
		D = bD
		E = K
		F = L
		G = N
		H = 6
		goto a
	}
	goto ap
bH:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 20
	gY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = gZ
	d5 = g3
	d6 = g0
	cO = g1
	cP = g2
	goto bI
i:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = cY
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cX
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 20
	goto n
bJ:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	bE = ha
	goto bK
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = d7
	bG = base.B2i32(d7&1074288640 == 0)
	goto bM
bN:
	d8 = hc
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn9530(m, Q)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cU = bF
		cV = bG
		cW = cO
		cX = cP
		cY = 0
		goto i
	}
	goto bQ
bR:
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ad&8192 == 0 {
		ai = ad
		goto c
	}
	if Q == 0 {
		ai = ad
		goto c
	}
	if Q&3 != 0 {
		ai = ad
		goto c
	}
	if ad&1073745920 == 0 {
		ai = ad
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bH = ad
	cQ = 1
	bI = hg
	bJ = base.B2i32(uint32(ad&532676608) < 12582912)
	goto bS
bT:
	if bJ != 0 {
		cS = bH
		cT = cQ
		goto b1
	}
	ea = 127
	eb = int32(uint32(bH)>>22) & ea
	bK = eb
	bL = base.B2i32(eb != ea)
	goto bU
bV:
	ec = hi
	goto bW
bX:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bE == 1) != 0 {
		goto b7
	}
	ee = bK
b8:
	cR = ee
	goto bY
b7:
	m.StepsLeft = b - 1
	hk = Fn4608(m, Q)
	a = m.M
	b = m.StepsLeft
	ed = 1
	hl = m.G1
	if hl == ed {
		cU = bK
		cV = bL
		cW = bI
		cX = bJ
		cY = ed
		goto i
	}
	ee = hk
	goto b8
bZ:
	m.StepsLeft = b - 1
	hn = Fn4615(m, cR)
	a = m.M
	b = m.StepsLeft
	ef = hn + 12
	ho = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = ef
	eh = ho
	goto b0
b2:
	m.StepsLeft = b - 1
	Fn9514(m, Q, bI, 0, cT)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		cU = cS
		cV = cT
		cW = bI
		cX = bJ
		cY = 2
		goto i
	}
	goto b3
b4:
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	ei = hs
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai & -3145729
	goto n
aq:
	cZ = i + 16
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	ek = hF & 8192
	if ek != 0 {
		goto b9
	}
	c0 = cZ
ca:
	c1 = ek
	p = c0
	c2 = base.B2i32(c0 == 0)
	O = 2
	T = cZ
	goto ar
b9:
	hG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = hG
	goto ca
as:
	if c2 != 0 {
		bm = O
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	hI = base.B2i32(bM == 0)
	if bM == 0 {
		bm = O
		goto g
	}
	if c1 != 0 {
		goto cb
	}
	el = T
cc:
	hK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if hK == 1 {
		goto cd
	}
	em = 0
ce:
	c3 = base.B2i32(Z == 0)
	bN = bM
	aH = hI
	d = bM + el
	P = em
	goto at
cb:
	hJ = *(*int32)(unsafe.Add(a, uint32(T)))
	el = hJ
	goto cc
cd:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	em = base.B2i32(hL&1 == 0)
	goto ce
au:
	if c3 == 0 {
		goto cf
	}
	hP = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		ap = c
		aq = hP
		S = p
		ar = bN
		as = aH
		at = I
		au = Z
		av = d
		aw = f
		ax = J
		ay = P
		az = K
		aA = L
		aB = N
		goto b
	}
	eo = p
	ep = -1
	U = base.B2i32(c <= 0)
	V = f + 28
	goto av
cf:
	hN = base.B2i32(uint32(d) <= uint32(p))
	if uint32(d) <= uint32(p) {
		ap = c
		aq = hN
		S = p
		ar = bN
		as = aH
		at = I
		au = Z
		av = d
		aw = f
		ax = J
		ay = P
		az = K
		aA = L
		aB = N
		goto b
	}
	en = -1
	hO = base.B2i32(d != p+1)
	if d != p+1 {
		fj = hO
		bi = p
		fk = en
		dr = aH
		ds = I
		fl = Z
		dt = J
		du = K
		dv = L
		dw = N
		goto bk
	}
	af = p
	dA = p
	aU = en
	ck = aH
	cl = I
	cm = Z
	cn = d
	co = f
	cp = J
	cq = P
	cr = K
	cs = L
	ct = N
	goto bn
ax:
	c6 = eq
	goto ay
az:
	if c6 != 0 {
		eu = c4
		ev = c5
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ak = base.I32_extend8_s(aI)
	hS = base.B2i32(ak < 0)
	if ak < 0 {
		eu = ak
		ev = hS
		goto o
	}
	if e == aI {
		goto cg
	}
	es = aj
ch:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ak)
	et = 1
	aM = g + et
	aN = aI
	ch = aI
	aO = ak
	an = et
	aP = es
	aQ = W
	goto h
o:
	bO = j + 4
	a9 = eu
	c8 = ev
	goto aA
cg:
	er = 1
	hT = base.B2i32(c <= 0)
	if c <= 0 {
		aM = g
		aN = e
		ch = aI
		aO = ak
		an = er
		aP = hT
		aQ = W
		goto h
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+e))))
	if c7 != 0 {
		aM = g
		aN = e
		ch = aI
		aO = ak
		an = er
		aP = c7
		aQ = W
		goto h
	}
	es = c7
	goto ch
aB:
	m.StepsLeft = b - 1
	hV = Fn4654(m, R, d, bO, f)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bO
		w = a9
		x = c8
		y = d
		z = f
		A = aj
		B = O
		C = P
		D = T
		E = W
		F = U
		G = V
		H = 7
		goto a
	}
	X = hV
	goto aC
aD:
	ba = bO
	goto aE
aF:
	if ba != 0 {
		cb = ba
		cc = a9
		cd = aj
		ce = W
		goto k
	}
	if U != 0 {
		bc = g
		bd = e
		be = ba
		bf = a9
		bg = aj
		bh = W
		goto e
	}
	bP = e
	bQ = base.B2i32(uint32(e) < 256)
	goto aG
aH:
	if bQ != 0 {
		am = bP
		bb = bQ
		aK = aj
		aL = W
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = base.B2i32(1073741823 < uint32(bP))
	al = h1
	k = h0
	goto aI
aJ:
	ew = 1
	ex = e << (uint(ew) % 32)
	eI = ex
	q = ex | ew
	goto aM
aK:
	ey = 0
	h4 = m.G1
	if h4 == 2 {
		goto ci
	}
	bS = e
	eA = ey
cj:
	ib = m.G1
	if ib == 2 {
		goto ck
	}
	eB = ey
cl:
	ij = m.G1
	if ij == 0 {
		goto cm
	}
	bT = eA
cn:
	il = m.G1
	eC = 0
	if base.B2i32(il == eC)|base.B2i32(eB == eC) != 0 {
		goto co
	}
	aJ = bT
cp:
	io = m.G1
	if io == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iz = m.G1
	if iz == 1 {
		r = c
		s = R
		t = g
		u = e
		v = bR
		w = al
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = W
		F = U
		G = V
		H = 8
		goto a
	}
	eH = eG
	goto aL
ci:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 8
	h8 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ez)))
	ia = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bS = h9
	eA = ia
	goto cj
cr:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bS
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = bT
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	eG = 0
	goto p
ck:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	eB = ii
	goto cl
cm:
	ik = *(*int32)(unsafe.Add(a, _consts[90]))
	bT = ik
	goto cn
co:
	c9 = 1
	m.StepsLeft = b - 1
	im = Fn4221(m, bT, c9, c9)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == c9 {
		goto cr
	}
	aJ = im
	goto cp
cq:
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eD&16384 != 0 {
		goto cs
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = bS
	eE = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(aJ+12))) = eE
	eG = aJ
	goto p
cs:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD&-16744449 | 32768
	eE = bS
	goto ct
aN:
	bU = eI
	goto aO
aP:
	if bU != 0 {
		eZ = bU
		e0 = al
		goto aY
	}
	ae = 256
	goto aQ
aR:
	da = 0
	iD = m.G1
	if iD == 2 {
		goto cu
	}
	db = al
	bW = q
	eJ = da
	eK = da
cv:
	iM = m.G1
	if iM == 2 {
		goto cw
	}
	eL = da
cx:
	iT = m.G1
	if iT == 0 {
		goto cy
	}
	dd = eJ
	bX = eK
cz:
	iV = m.G1
	eM = 0
	if base.B2i32(iV == eM)|base.B2i32(eL == eM) != 0 {
		goto cA
	}
	eN = bW
cB:
	iY = m.G1
	if iY == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i9 = m.G1
	if i9 == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ae
		w = al
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 9
		goto a
	}
	bZ = eP
	goto aS
cu:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 16
	iH = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	db = iI
	bW = iJ
	eJ = iL
	eK = iK
	goto cv
cD:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = 0
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = db
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dd
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 16
	eP = 0
	goto q
cw:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	eL = iS
	goto cx
cy:
	iU = m.G0
	dc = iU - 16
	m.G0 = dc
	dd = dc + 12
	bX = dc
	goto cz
cA:
	m.StepsLeft = b - 1
	iW = Fn6020(m, db, bW, dd)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cD
	}
	eN = iW
	goto cB
cC:
	iZ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	m.G0 = bX + 16
	if eN != 0 {
		goto cE
	}
	eO = 2
cF:
	eP = eO
	goto q
cE:
	eO = iZ
	goto cF
aT:
	jb = base.B2i32(bZ == 2)
	if bZ == 2 {
		am = ae
		bb = jb
		aK = k
		aL = q
		goto d
	}
	eQ = base.B2i32(k == 0)
	if k == 0 {
		bc = g
		bd = e
		be = ae
		bf = eQ
		bg = k
		bh = q
		goto e
	}
	de = eQ
	goto aU
aV:
	df = 0
	jd = m.G1
	if jd == 2 {
		goto cG
	}
	dg = k
	b1 = q
	eR = df
	eS = df
cH:
	jm = m.G1
	if jm == 2 {
		goto cI
	}
	eT = df
cJ:
	jt = m.G1
	if jt == 0 {
		goto cK
	}
	di = eR
	b2 = eS
cL:
	jv = m.G1
	eU = 0
	if base.B2i32(jv == eU)|base.B2i32(eT == eU) != 0 {
		goto cM
	}
	eV = b1
cN:
	jy = m.G1
	if jy == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jJ = m.G1
	if jJ == 1 {
		r = c
		s = R
		t = g
		u = e
		v = ae
		w = de
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 10
		goto a
	}
	b4 = eX
	goto aW
cG:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 16
	jh = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(b0)))
	jj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	dg = ji
	b1 = jj
	eR = jl
	eS = jk
	goto cH
cP:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = 0
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dg
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = di
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 16
	eX = 0
	goto r
cI:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	eT = js
	goto cJ
cK:
	ju = m.G0
	dh = ju - 16
	m.G0 = dh
	di = dh + 12
	b2 = dh
	goto cL
cM:
	m.StepsLeft = b - 1
	jw = Fn6020(m, dg, b1, di)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto cP
	}
	eV = jw
	goto cN
cO:
	jz = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	m.G0 = b2 + 16
	if eV != 0 {
		goto cQ
	}
	eW = 2
cR:
	eX = eW
	goto r
cQ:
	eW = jz
	goto cR
aX:
	eY = base.B2i32(b4 != 2)
	if b4 != 2 {
		am = ae
		bb = eY
		aK = k
		aL = q
		goto d
	}
	bc = g
	bd = e
	be = ae
	bf = eY
	bg = k
	bh = q
	goto e
aZ:
	e1 = 256
	e2 = base.B2i32(k == 0)
	if k == 0 {
		am = e1
		bb = e2
		aK = k
		aL = q
		goto d
	}
	b5 = e1
	dj = e2
	goto a0
a1:
	dk = 0
	jN = m.G1
	if jN == 2 {
		goto cS
	}
	dl = k
	b7 = q
	e3 = dk
	e4 = dk
cT:
	jW = m.G1
	if jW == 2 {
		goto cU
	}
	e5 = dk
cV:
	j3 = m.G1
	if j3 == 0 {
		goto cW
	}
	dn = e3
	b8 = e4
cX:
	j5 = m.G1
	e6 = 0
	if base.B2i32(j5 == e6)|base.B2i32(e5 == e6) != 0 {
		goto cY
	}
	e7 = b7
cZ:
	j8 = m.G1
	if j8 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kj = m.G1
	if kj == 1 {
		r = c
		s = R
		t = g
		u = e
		v = b5
		w = dj
		x = X
		y = d
		z = f
		A = k
		B = O
		C = P
		D = T
		E = q
		F = U
		G = V
		H = 11
		goto a
	}
	ca = e9
	goto a2
cS:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 16
	jR = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(b6)))
	jT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	dl = jS
	b7 = jT
	e3 = jV
	e4 = jU
	goto cT
c1:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dl
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = dn
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	e9 = 0
	goto s
cU:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	e5 = j2
	goto cV
cW:
	j4 = m.G0
	dm = j4 - 16
	m.G0 = dm
	dn = dm + 12
	b8 = dm
	goto cX
cY:
	m.StepsLeft = b - 1
	j6 = Fn6020(m, dl, b7, dn)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto c1
	}
	e7 = j6
	goto cZ
c0:
	j9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	m.G0 = b8 + 16
	if e7 != 0 {
		goto c2
	}
	e8 = 2
c3:
	e9 = e8
	goto s
c2:
	e8 = j9
	goto c3
a3:
	fa = base.B2i32(ca != 2)
	if ca != 2 {
		cb = b5
		cc = fa
		cd = k
		ce = q
		goto k
	}
	fb = fa
	goto a4
a5:
	do = j + 16
	km = int32(*(*uint8)(unsafe.Add(a, uint32(do+am))))
	if km != 0 {
		bc = g
		bd = e
		be = am
		bf = do
		bg = aK
		bh = aL
		goto e
	}
	fc = do
	goto a6
a7:
	cf = e
	goto a8
a9:
	if cf != 0 {
		fe = cf
		goto bd
	}
	kp = *(*int32)(unsafe.Add(a, uint32(V)))
	cg = kp
	goto ba
bb:
	m.StepsLeft = b - 1
	kr = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, X, g, f)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		r = c
		s = R
		t = g
		u = cg
		v = cb
		w = cc
		x = X
		y = d
		z = f
		A = cd
		B = O
		C = P
		D = T
		E = ce
		F = U
		G = V
		H = 12
		goto a
	}
	fd = kr
	goto bc
be:
	ku = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ff = ku + g
	fg = X
	goto bf
bg:
	kw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fh = kw
	goto bh
bi:
	ci = R + an
	fi = base.B2i32(uint32(ci) < uint32(d))
	if uint32(ci) < uint32(d) {
		R = ci
		g = aM
		e = aN
		eq = fi
		c4 = aO
		c5 = an
		aj = aP
		W = aQ
		goto aw
	}
	dp = ci
	dq = fi
	goto bj
bl:
	fm = d - bi
	dx = fm & 1
	fn = base.B2i32(c <= 0)
	bj = bi
	ao = bi
	bk = -1
	fo = fm & -2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bk != dy {
		goto t
	}
	if c <= 0 {
		goto c5
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(j+16)))))
	if kA == 0 {
		goto t
	}
	aR = bj
	aS = bk
u:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	if dz != aS {
		goto v
	}
	if c <= 0 {
		goto c6
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(j+16+aS))))
	if kB == 0 {
		goto v
	}
	aT = aR
	bl = aS
w:
	fp = 2
	cj = fo - fp
	if cj != 0 {
		bj = aT
		ao = ao + fp
		bk = bl
		fo = cj
		goto c4
	}
	if dx == 0 {
		goto c7
	}
	fq = aT
	fr = ao + 2
	fs = bl
	ft = cj
	fu = fn
	fv = ao
	fw = dx
	goto bm
t:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dy)
	aR = bj + 1
	aS = dy
	goto u
c5:
	aR = bj
	aS = bk
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dz)
	aT = aR + 1
	bl = dz
	goto w
c6:
	aT = aR
	bl = aS
	goto w
c7:
	ap = c
	aq = aT
	S = aT
	ar = bl
	as = dr
	at = ds
	au = cj
	av = fn
	aw = ao
	ax = dt
	ay = dx
	az = du
	aA = dv
	aB = dw
	goto b
bo:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if aU != fx {
		fC = c
		goto x
	}
	fy = 0
	fz = base.B2i32(fy < c)
	if fz == fy {
		goto c8
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aU+(j+16)))))
	fB = base.B2i32(fA == 0)
	if fA == 0 {
		fC = fB
		goto x
	}
	ap = fB
	aq = af
	S = af
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
	goto b
x:
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(fx)
	fD = fC
	fE = af + 1
	goto bp
c8:
	ap = fz
	aq = af
	S = af
	ar = aU
	as = ck
	at = cl
	au = cm
	av = cn
	aw = co
	ax = cp
	ay = cq
	az = cr
	aA = cs
	aB = ct
	goto b
bq:
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = base.B2i32(12582911 < uint32(fF&532676608))
	dB = fF
	goto br
bs:
	cv = dB
	fI = cu
	goto bu
bt:
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kG)
	goto f
bv:
	fJ = kE
	goto bw
bx:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(o == 13) != 0 {
		goto c9
	}
	fK = cv
da:
	dC = fK
	goto by
c9:
	m.StepsLeft = b - 1
	kI = Fn4608(m, i)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		r = cu
		s = cv
		t = S
		u = ar
		v = as
		w = at
		x = au
		y = av
		z = aw
		A = ax
		B = O
		C = ay
		D = T
		E = az
		F = aA
		G = aB
		H = 13
		goto a
	}
	fK = kI
	goto da
bz:
	fL = 0
	if dC < fL {
		dD = fL
		goto y
	}
	fM = dC & 16777215
	kL = *(*int32)(unsafe.Add(a, _consts[88]))
	if kL <= fM {
		dD = 0
		goto y
	}
	kM = *(*int32)(unsafe.Add(a, uint32(fM<<4)+uint32(_consts[89])))
	dD = kM
y:
	dE = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	kN = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(kN)
	if dE < 2 {
		goto f
	}
	if dE == 0 {
		goto f
	}
	base.MemoryFill(m, S, int32(0), dE)
	goto f
bA:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if kP&32 == 0 {
		goto db
	}
	kR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	fO = S - kR
	kS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if fO == kS {
		bm = O
		goto g
	}
	fP = fO
dc:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fP
	fQ = i
	goto bB
db:
	fN = S - T
	kQ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if fN != kQ {
		fP = fN
		goto dc
	}
	bm = O
	goto g
bC:
	m.G0 = j + 288
	m.StepsLeft = b
	return bm
}
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eS, eT, eU, eV, eW, D, eX, eY, eZ, e0, e1, e2, e3, e4, C int32
	var r, c, aR, cT, cU, X, E, e5, e6, e7, e8, e9, fa, fb, e, fc int32
	var fd, bJ, d, au, fe, cV, ff, cW, av, fg, fh, fi, fj, fk, aw, fl int32
	var fm, fn, fo, fp, y, cX, cY, bK, bL, fq, fr, fs, ft, fu, fv, fw int32
	var aS, fx, cZ, aT, aU, fy, c0, fz, c1, fA, fB, F, fC, aV, bM, aW int32
	var aX, fD, c2, c3, aY, aZ, fE, c4, fF, fG, c5, fH, c6, bN, fI, fJ int32
	var c7, fK, c8, c9, bO, bP, fL, fM, fN, fO, da, N, fP, db, bQ, bR int32
	var bS, bT, bU, fQ, fR, fS, fT, fU, fV, ax, fW, fX, fY, fZ, f0, bV int32
	var dc, O, ay, f1, f2, Y, P, f3, bW, f4, f5, f6, f7, f8, a0, f9 int32
	var ga, gb, gc, a1, bX, bY, bZ, gd, ge, gf, gg, gh, gi, gj, gk, dd int32
	var de, df, gl, gm, dg, gn, gp, gq, gr, gs, gt, gu, a2, gv, gw, gx int32
	var dh, di, gy, a3, gz, gA, Z, gB, Q, gC, gD, gE, gF, dj, gG, gH int32
	var b0, gI, dk, gJ, b1, gK, gL, dl, aa, gM, gN, dm, gO, gP, dn, do int32
	var b2, gQ, gR, a4, gS, a5, G, s, gT, gU, a6, gV, gW, gX, gY, gZ int32
	var g0, dp, g1, g2, a7, b3, g3, g4, g5, g6, g7, g8, g9, ha, dq, hb int32
	var hc, dr, hd, he, hf, hg, hh, hi, hj, ds, hk, hl, hm, dt, hn, ab int32
	var ho, hp, a8, du, b4, ac, hq, dv, dw, dx, az, hr, b5, hs, ht, dy int32
	var hu, dz, dA, dB, hv, H, dC, hw, a9, ba, b6, aA, dD, bb, I, p int32
	var b7, f, hx, bc, J, hy, bd, hz, hA, hB, hC, dE, aB, hD, be, dF int32
	var dG, dH, aC, hE, bf, hF, bg, ad, ae, hG, hH, hI, R, hJ, hK, dI int32
	var hL, dJ, hM, dK, dL, hN, b8, b9, af, o, ag, hO, dM, dN, ca, hP int32
	var dO, hQ, hR, bh, hS, dP, dQ, hT, bi, aD, hU, hV, hW, cb, hX, bj int32
	var cc, aE, hY, B, z, hZ, h0, h1, S, h2, h3, h4, ah, h5, h6, h7 int32
	var h8, h9, aF, ia, bk, ai, ib, ic, id, T, ie, ig, dR, ih, dS, ii int32
	var dT, dU, ij, cd, bl, ce, cf, cg, ch, ik, il, im, ci, in, cj, aG int32
	var aj, aH, bm, io, bn, ip, iq, ir, aI, is, dV, dW, it, iu, dX, dY int32
	var dZ, ck, cl, cm, cn, bo, iv, co, cp, bp, cq, cr, ak, iw, d0, ix int32
	var d1, iy, d2, iz, d3, d4, al, bq, br, am, aJ, iA, d5, iB, iC, iD int32
	var d6, an, iE, d7, d8, iF, iG, cs, aK, iH, iI, iJ, bs, iK, iL, iM int32
	var iN, d9, bt, ao, ap, aq, U, ar, iO, ea, ct, iP, aL, iQ, iR, iS int32
	var iT, iU, aM, iV, iW, iX, iY, iZ, A, eb, ec, cu, cv, i0, i1, i2 int32
	var i3, i4, i5, i6, bu, i7, ed, bv, bw, i8, ee, i9, ef, ja, jb, K int32
	var jc, bx, cw, by, bz, jd, eg, eh, bA, bB, je, ei, jf, jg, ej, jh int32
	var ek, cx, ji, jj, el, jk, em, en, cy, cz, jl, jm, jn, jo, eo, V int32
	var jp, ep, cA, cB, cC, cD, cE, jq, jr, js, jt, ju, jv, aN, jw, jx int32
	var jy, jz, jA, jB, bC, jC, jD, bD, jE, jF, jG, cF, jH, aO, jI, eq int32
	var jJ, jK, cG, aP, er, es, et, eu, cH, cI, ev, jL, ew, ex, bE, aQ int32
	var as, cJ, cK, jM, jN, jO, ey, ez, bF, eA, eB, jP, jQ, jR, eC, bG int32
	var jS, eD, eE, jT, jU, cL, at, jV, eF, bH, jW, jX, eG, eH, t, u int32
	var v, w, q, x, jY, cM, eI, eJ, eK, eL, eM, jZ, eN, j0, j1, j2 int32
	var j3, j4, cN, j5, j6, j7, bI, cO, cP, j8, j9, ka, kb, kc, kd, ke int32
	var cQ, kf, eO, kg, kh, cR, ki, eP, kj, kk, eQ, eR, kl, km, kn, ko int32
	var kp, kq, cS, kr, ks, kt, ku, kv, g, h, i, j, k, l, n, kw int32
	var kx, ky, kz, kA, kB, L, kC, kD, kE int32
	W = 0
	eS = m.G1
	if eS == 2 {
		goto y
	}
	C = l0
	r = l1
	c = l2
	aR = W
	cT = W
	cU = W
	X = W
	E = W
z:
	e5 = m.G1
	if e5 == 2 {
		goto A
	}
	e = W
B:
	fc = m.G1
	if fc == 0 {
		goto C
	}
	d = cT
	au = cU
D:
	fe = m.G1
	if au != 0 {
		goto E
	}
	cV = 1
F:
	if cV != 0 {
		goto G
	}
	cM = C
	eI = r
	eJ = aR
	eK = au
	eL = X
	eM = E
H:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 19) != 0 {
		goto I
	}
J:
	kv = m.G1
	if kv == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 32
	eW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	eY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	C = eX
	r = e4
	c = eY
	aR = eZ
	cT = e0
	cU = e1
	X = e2
	E = e3
	goto z
a:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = n
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = l
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 32
	m.StepsLeft = b
	return 0
A:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	e = fb
	goto B
C:
	fd = m.G0
	bJ = fd - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = 1
	d = bJ
	au = base.B2i32(uint32(C-3) <= 4294967293)
	goto D
E:
	cV = fe
	goto F
G:
	ff = m.G1
	cW = 0
	if base.B2i32(ff == cW)|base.B2i32(e == cW) != 0 {
		goto L
	}
M:
	f0 = m.G1
	if f0 == 0 {
		goto N
	}
	O = aR
	ay = au
O:
	f1 = m.G1
	if f1 == 0 {
		goto P
	}
	Y = ay
	P = X
Q:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	a3 = O
S:
	gz = m.G1
	if gz == 0 {
		goto T
	}
	a5 = C
	G = a3
	s = E
U:
	gT = m.G1
	if gT == 0 {
		goto V
	}
	a6 = a5
W:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	ab = Y
Y:
	ho = m.G1
	if ho == 0 {
		goto Z
	}
	b4 = a6
	ac = ab
j:
	hq = m.G1
	if hq == 0 {
		goto aa
	}
	dw = b4
ab:
	dx = dw
	az = ac
ac:
	hr = m.G1
	if hr == 0 {
		goto ad
	}
	bb = dx
	I = G
	p = az
	b7 = P
	f = s
k:
	hx = m.G1
	if hx == 0 {
		goto ae
	}
	bc = bb
	J = b7
af:
	hy = m.G1
	if hy == 0 {
		goto ag
	}
	bd = bc
ah:
	hz = m.G1
	if hz|bd != 0 {
		goto ai
	}
	aB = I >> 1
aj:
	hD = m.G1
	if hD == 0 {
		goto ak
	}
	dH = bd
	aC = aB
al:
	hE = m.G1
	if hE != 0 {
		goto am
	}
	bf = base.B2i32(J == 0)
an:
	hF = m.G1
	if hF == 0 {
		goto ao
	}
	bg = bf
	ad = r
	ae = J
ap:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 4) != 0 {
		goto aq
	}
	R = aC
ar:
	hJ = m.G1
	if hJ == 0 {
		goto as
	}
	b9 = bg
	af = ad
	o = R
	ag = ae
at:
	hO = m.G1
	if hO == 0 {
		goto au
	}
	ca = b9
av:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 5) != 0 {
		goto aw
	}
	bh = ca
ax:
	hS = m.G1
	if hS == 0 {
		goto ay
	}
	bi = bh
	aD = af
az:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 6) != 0 {
		goto aA
	}
	cb = ag
aB:
	hX = m.G1
	if hX == 0 {
		bt = bi
		ao = aD
		ap = o
		aq = p
		U = cb
		ar = f
		goto aC
	}
	bj = bi
	cc = aD
	aE = cb
l:
	hY = m.G1
	if hY == 0 {
		goto aD
	}
	B = cc
	z = p
aE:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
	S = bj
aG:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(e == 8) != 0 {
		goto aH
	}
	ah = aE
aI:
	h5 = m.G1
	if h5 == 0 {
		goto aJ
	}
aK:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 9) != 0 {
		goto aL
	}
	aF = o
aM:
	ia = m.G1
	if ia == 0 {
		goto aN
	}
	bk = S
	ai = ah
aO:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e == 10) != 0 {
		goto aP
	}
	T = aF
aQ:
	ie = m.G1
	if ie == 0 {
		goto aR
	}
	bl = bk
	ce = B
	cf = T
	cg = z
	ch = ai
aS:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 11) != 0 {
		goto aT
	}
	ci = bl
aU:
	in = m.G1
	if in == 0 {
		goto aV
	}
aW:
	cj = ci
	aG = ce
	aj = cf
	aH = cg
	bm = ch
m:
	io = m.G1
	if io != 0 {
		goto aX
	}
	bn = d + 8
aY:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 12) != 0 {
		goto aZ
	}
	aI = bn
a0:
	is = m.G1
	if is != 0 {
		goto a1
	}
	if aI == 0 {
		goto a2
	}
	dV = c + 16
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	it = base.B2i32(dW&32 == 0)
	if dW&32 == 0 {
		goto a3
	}
	iu = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = iu
a4:
	dY = it
	dZ = aI - dX
a5:
	ck = aI
	cl = dY
	cm = aH
	cn = bm
	bo = dZ
n:
	iv = m.G1
	if iv == 0 {
		goto a6
	}
a7:
	co = ck
	cp = cl
	bp = bo
	cq = cm
	cr = cn
	ak = f
o:
	iw = m.G1
	if iw == 0 {
		goto a8
	}
	al = co
	bq = cp
	br = bp
	am = cq
	aJ = cr
a9:
	iA = m.G1
	if bq != 0 {
		goto ba
	}
	d5 = 1
bb:
	if d5 != 0 {
		goto bc
	}
	an = br
bd:
	iE = m.G1
	if iE == 0 {
		goto be
	}
	aK = bq
bf:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	bs = aJ
bh:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 15) != 0 {
		goto bi
	}
bj:
	iM = m.G1
	if iM == 0 {
		goto bk
	}
	d9 = al
bl:
	bt = d9
	ao = aK
	ap = an
	aq = am
	U = bs
	ar = ak
aC:
	iO = m.G1
	if iO == 0 {
		goto bm
	}
	ct = bt
bn:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(e == 16) != 0 {
		goto bo
	}
bp:
	jA = m.G1
	if jA == 0 {
		goto bq
	}
	bC = ct
br:
	jC = m.G1
	if jC == 0 {
		goto bs
	}
	bD = bC
bt:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 17) != 0 {
		goto bu
	}
	cF = bD
bv:
	jH = m.G1
	if jH == 0 {
		t = cF
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	aO = cF
bw:
	jI = m.G1
	if jI == 0 {
		goto bx
	}
	bE = aO
	aQ = ao
	as = ap
	cJ = aq
	cK = ar
by:
	jM = m.G1
	jN = m.G1
	if jN != 0 {
		goto bz
	}
	if aQ == 0 {
		goto bA
	}
	ey = 127
	ez = int32(uint32(bE)>>22) & ey
	bF = ez
	eA = base.B2i32(ez != ey)
bB:
	if eA != 0 {
		goto bC
	}
	eB = 1
bD:
	if eB != 0 {
		goto bE
	}
	bG = bF
bF:
	jS = m.G1
	if jS == 0 {
		goto bG
	}
	eF = bG
bH:
	bH = eF
e:
	jW = m.G1
	if jW == 0 {
		goto bI
	}
	eH = bH
bJ:
	t = eH
	u = aQ
	v = as
	w = cJ
	q = U
	x = cK
b:
	jY = m.G1
	if jY == 0 {
		goto bK
	}
	cM = t
	eI = u
	eJ = v
	eK = w
	eL = q
	eM = x
	goto H
L:
	av = 0
	fg = m.G1
	if fg == 2 {
		goto bL
	}
	y = c
	cX = av
	cY = av
	bK = av
	bL = av
bM:
	fq = m.G1
	if fq == 2 {
		goto bN
	}
	aS = av
bO:
	fx = m.G1
	if fx == 0 {
		goto bP
	}
	aT = cX
	aU = cY
bQ:
	fy = m.G1
	if aU != 0 {
		goto bR
	}
	c0 = 1
bS:
	if c0 == 0 {
		N = aT
		goto c
	}
	fz = m.G1
	c1 = 0
	if base.B2i32(fz == c1)|base.B2i32(aS == c1) != 0 {
		goto bT
	}
bU:
	fB = m.G1
	if fB == 0 {
		goto bV
	}
	aV = aT
	bM = aU
	aW = bK
	aX = bL
bW:
	fD = m.G1
	if fD == 0 {
		goto bX
	}
	aY = aV
	aZ = bM
bY:
	fE = m.G1
	if aZ != 0 {
		goto bZ
	}
	c4 = 1
b0:
	if c4 != 0 {
		goto b1
	}
	bN = aY
b2:
	fI = m.G1
	if fI == 0 {
		goto b3
	}
	c8 = bN
	c9 = aZ
b4:
	bO = c8
	bP = c9
b5:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(aS == 2) != 0 {
		goto b6
	}
b7:
	fN = m.G1
	if fN == 0 {
		goto b8
	}
	da = bO
b9:
	N = da
c:
	fP = m.G1
	db = 3145728
	if base.B2i32(fP == 0)&base.B2i32(N&db == db) != 0 {
		goto ca
	}
p:
	fZ = m.G1
	if fZ == 1 {
		g = C
		h = r
		i = aR
		j = au
		k = X
		l = E
		n = 0
		goto a
	}
	goto M
bL:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	y = fl
	cX = fp
	cY = fm
	bK = fn
	bL = fo
	goto bM
f:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bU
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bT
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	goto p
bN:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aS = fw
	goto bO
bP:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cZ
	aU = base.B2i32(cZ&1074288640 == 0)
	goto bQ
bR:
	c0 = fy
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn9530(m, y)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		bQ = aT
		bR = aU
		bS = bK
		bT = bL
		bU = 0
		goto f
	}
	goto bU
bV:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F&8192 == 0 {
		N = F
		goto c
	}
	if y == 0 {
		N = F
		goto c
	}
	if y&3 != 0 {
		N = F
		goto c
	}
	if F&1073745920 == 0 {
		N = F
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aV = F
	bM = 1
	aW = fC
	aX = base.B2i32(uint32(F&532676608) < 12582912)
	goto bW
bX:
	if aX != 0 {
		bO = aV
		bP = bM
		goto b5
	}
	c2 = 127
	c3 = int32(uint32(aV)>>22) & c2
	aY = c3
	aZ = base.B2i32(c3 != c2)
	goto bY
bZ:
	c4 = fE
	goto b0
b1:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(aS == 1) != 0 {
		goto cb
	}
	c6 = aY
cc:
	bN = c6
	goto b2
cb:
	m.StepsLeft = b - 1
	fG = Fn4608(m, y)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fH = m.G1
	if fH == c5 {
		bQ = aY
		bR = aZ
		bS = aW
		bT = aX
		bU = c5
		goto f
	}
	c6 = fG
	goto cc
b3:
	m.StepsLeft = b - 1
	fJ = Fn4615(m, bN)
	a = m.M
	b = m.StepsLeft
	c7 = fJ + 12
	fK = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = c7
	c9 = fK
	goto b4
b6:
	m.StepsLeft = b - 1
	Fn9514(m, y, aW, 0, bP)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		bQ = bO
		bR = bP
		bS = aW
		bT = aX
		bU = 2
		goto f
	}
	goto b7
b8:
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	da = fO
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(y))) = N & -3145729
	goto p
N:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	dc = 0
	O = bV
	ay = base.B2i32(bV == dc) | base.B2i32(bV&3 != dc)
	goto O
P:
	if ay != 0 {
		bb = C
		I = O
		p = ay
		b7 = X
		f = E
		goto k
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if f2&31 != 6 {
		bb = C
		I = O
		p = ay
		b7 = X
		f = E
		goto k
	}
	Y = 0
	P = 2
	goto Q
R:
	bW = 0
	f4 = m.G1
	if f4 == 2 {
		goto cd
	}
	a1 = O
	bX = c
	bY = bW
	bZ = bW
ce:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto cf
	}
	dd = bW
cg:
	if base.B2i32(gd == 0)|base.B2i32(dd == 0) != 0 {
		goto ch
	}
	dg = a1
ci:
	gn = m.G1
	if gn == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	di = 1
	gy = m.G1
	if gy == di {
		g = C
		h = r
		i = O
		j = Y
		k = P
		l = E
		n = di
		goto a
	}
	a3 = dh
	goto S
cd:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 16
	f8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	ga = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = f9
	bX = ga
	bY = gb
	bZ = gc
	goto ce
ck:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = df
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bZ
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	dh = 0
	goto q
cf:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	dd = gk
	goto cg
ch:
	de = 1
	df = 0
	m.StepsLeft = b - 1
	gl = Fn8792(m, a1, bX, bY, bZ, de, df)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == de {
		goto ck
	}
	dg = gl
	goto ci
cj:
	dh = dg
	goto q
T:
	if a3 < 0 {
		t = C
		u = r
		v = a3
		w = Y
		q = P
		x = E
		goto b
	}
	gA = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(gA-16)+12)) = Z
	gB = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = gB
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gC != 0 {
		goto cm
	}
cn:
	gE = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF&2147418113 == 1717960705 {
		goto co
	}
	dj = Q + 28
	gG = *(*int32)(unsafe.Add(a, uint32(Z)))
	gH = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(dj) < uint32(gG+gH<<2) {
		Q = dj
		goto cl
	}
g:
	dn = Z + 68
cp:
	do = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if b2 == 0 {
		a4 = do
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if gQ&126976 != 8192 {
		a4 = do
		goto r
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	a4 = gR
r:
	gS = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	a5 = base.B2i32(uint32(C) < 2)
	G = gS
	s = a4
	goto U
s:
	dn = aa - 8
	goto cp
h:
	gM = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gM == aa {
		goto g
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	dm = 5
	if gN&dm != dm {
		goto s
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+1)))
	if gP&1 == 0 {
		goto s
	}
	goto g
co:
	gL = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(gL+4)))
	if dl == 0 {
		goto g
	}
	aa = dl
	goto h
cq:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if gI&2 != 0 {
		aa = b0
		goto h
	}
	dk = b0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dk-4)))
	b1 = gJ & -4
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gK&2 == 0 {
		dk = b1
		goto cr
	}
	aa = b1
	goto h
cm:
	gD = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gD != 0 {
		goto cq
	}
	goto cn
V:
	if a5 != 0 {
		b4 = a5
		ac = Y
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = gU
	goto W
X:
	gW = m.G1
	if gW == 2 {
		goto cs
	}
	a7 = s
	b3 = a6
ct:
	g3 = m.G1
	g4 = m.G1
	if g4 == 2 {
		goto cu
	}
	dq = 0
cv:
	if base.B2i32(g3 == 0)|base.B2i32(dq == 0) != 0 {
		goto cw
	}
	dr = a7
cx:
	hd = m.G1
	if hd == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hn = m.G1
	if hn == 1 {
		g = a6
		h = r
		i = G
		j = Y
		k = P
		l = s
		n = 2
		goto a
	}
	ab = dt
	goto Y
cs:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 8
	g0 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	a7 = g1
	b3 = g2
	goto ct
cz:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a7
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = b3
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 8
	dt = 0
	goto t
cu:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dq = ha
	goto cv
cw:
	m.StepsLeft = b - 1
	hb = Fn8773(m, a7, b3)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		goto cz
	}
	dr = hb
	goto cx
cy:
	dt = dr
	goto t
Z:
	hp = base.B2i32(0 <= ab)
	if 0 <= ab {
		b4 = hp
		ac = ab
		goto j
	}
	a8 = G + ab
	du = base.B2i32(0 < a8)
	if 0 < a8 {
		dx = du
		az = a8
		goto ac
	}
	t = du
	u = r
	v = G
	w = a8
	q = P
	x = s
	goto b
aa:
	dv = base.B2i32(G <= ac)
	if G <= ac {
		t = dv
		u = r
		v = G
		w = ac
		q = P
		x = s
		goto b
	}
	dw = dv
	goto ab
ad:
	b5 = 2
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hs&32 != 0 {
		goto cA
	}
	dz = s + 36
	dA = 2
	dB = *(*int32)(unsafe.Add(a, uint32(dz+az<<(uint(dA)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dB
	hv = *(*int32)(unsafe.Add(a, uint32(s+28)))
	H = dB
	dC = hv<<(uint(dA)%32) + dz
cB:
	hw = *(*int32)(unsafe.Add(a, uint32(dC+az<<2)))
	a9 = hw - H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b6 = base.B2i32(ba < H)
	if ba < H {
		t = a9
		u = ba
		v = H
		w = b6
		q = b5
		x = s
		goto b
	}
	aA = ba - H
	dD = base.B2i32(a9 <= aA)
	if a9 <= aA {
		co = dD
		cp = aA
		bp = H
		cq = b6
		cr = b5
		ak = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	co = dD
	cp = aA
	bp = H
	cq = b6
	cr = b5
	ak = s
	goto o
cA:
	ht = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dy = *(*int32)(unsafe.Add(a, uint32(ht+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	hu = *(*int32)(unsafe.Add(a, uint32(s+48)))
	H = dy
	dC = hu
	goto cB
ae:
	bc = base.B2i32(bb != 2)
	J = I & 1
	goto af
ag:
	if bc != 0 {
		dH = bc
		aC = I
		goto al
	}
	bd = base.B2i32(J == 0)
	goto ah
ai:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 3) != 0 {
		goto cC
	}
	dE = I
cD:
	aB = dE
	goto aj
cC:
	m.StepsLeft = b - 1
	hB = Fn7454(m, I)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		g = bd
		h = r
		i = I
		j = p
		k = J
		l = f
		n = 3
		goto a
	}
	dE = hB
	goto cD
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dF = base.B2i32(be&1 == 0)
	if be&1 == 0 {
		bl = be
		ce = dF
		cf = aB
		cg = p
		ch = J
		goto aS
	}
	dG = be >> 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dG
	cj = dG
	aG = dF
	aj = aB
	aH = p
	bm = J
	goto m
am:
	bf = dH
	goto an
ao:
	if bf != 0 {
		b9 = bf
		af = r
		o = aC
		ag = J
		goto at
	}
	bg = d + 8
	ad = aC >> 1
	ae = 2
	goto ap
aq:
	m.StepsLeft = b - 1
	hH = Fn9643(m, c, ad, bg)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		g = bg
		h = ad
		i = aC
		j = p
		k = ae
		l = f
		n = 4
		goto a
	}
	R = hH
	goto ar
as:
	hK = base.B2i32(R == 0)
	if R == 0 {
		t = hK
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hL = base.B2i32(dI == 0)
	if dI == 0 {
		t = hL
		u = ad
		v = R
		w = p
		q = ae
		x = f
		goto b
	}
	dJ = c + 16
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dK = 0
	dL = base.B2i32(hM&32 == dK)
	if dL == dK {
		goto cE
	}
	b8 = dJ
cF:
	ck = b8
	cl = dL
	cm = p
	cn = ae
	bo = R - b8
	goto n
cE:
	hN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	b8 = hN
	goto cF
au:
	if p != 0 {
		bj = b9
		cc = af
		aE = ag
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	dN = base.B2i32(dM&31 != 5)
	if dM&31 != 5 {
		bj = dN
		cc = af
		aE = ag
		goto l
	}
	ca = dN
	goto av
aw:
	dO = 0
	m.StepsLeft = b - 1
	hQ = Fn9688(m, c, o, dO, dO)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = ca
		h = af
		i = o
		j = p
		k = ag
		l = f
		n = 5
		goto a
	}
	bh = hQ
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	dP = base.B2i32(bh != -1)
	if dP != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = dQ
		hT = *(*int32)(unsafe.Add(a, _consts[0]))
		bi = dQ
		aD = hT
		goto az
	}
	t = dP
	u = af
	v = o
	w = p
	q = 2
	x = f
	goto b
aA:
	m.StepsLeft = b - 1
	hV = Fn9561(m, aD, o)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		g = bi
		h = aD
		i = o
		j = p
		k = ag
		l = f
		n = 6
		goto a
	}
	cb = hV
	goto aB
aD:
	B = d + 8
	z = d + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	h0 = Fn9614(m, c, 0)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		g = bj
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 7
		goto a
	}
	S = h0
	goto aG
aH:
	m.StepsLeft = b - 1
	h3 = Fn8607(m, o, z, B, S, 0)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		g = S
		h = B
		i = o
		j = z
		k = aE
		l = f
		n = 8
		goto a
	}
	ah = h3
	goto aI
aJ:
	switch ah {
	case 0:
		goto aK
	default:
	case 2:
		t = S
		u = B
		v = o
		w = z
		q = ah
		x = f
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cj = S
	aG = B
	aj = h6
	aH = z
	bm = ah
	goto m
aL:
	m.StepsLeft = b - 1
	h8 = Fn7454(m, o)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		g = S
		h = B
		i = o
		j = z
		k = ah
		l = f
		n = 9
		goto a
	}
	aF = h8
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	bk = d + 8
	ai = 2
	goto aO
aP:
	m.StepsLeft = b - 1
	ic = Fn9643(m, c, aF, bk)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = bk
		h = B
		i = aF
		j = z
		k = ai
		l = f
		n = 10
		goto a
	}
	T = ic
	goto aQ
aR:
	ig = base.B2i32(T == 0)
	if T == 0 {
		t = ig
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ih = base.B2i32(dR == 0)
	if dR == 0 {
		t = ih
		u = B
		v = T
		w = z
		q = ai
		x = f
		goto b
	}
	dS = c + 16
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dT = 0
	dU = base.B2i32(ii&32 == dT)
	if dU == dT {
		goto cG
	}
	cd = dS
cH:
	ck = cd
	cl = dU
	cm = z
	cn = ai
	bo = T - cd
	goto n
cG:
	ij = *(*int32)(unsafe.Add(a, uint32(dS)))
	cd = ij
	goto cH
aT:
	m.StepsLeft = b - 1
	il = Fn7454(m, bl)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		g = bl
		h = ce
		i = cf
		j = cg
		k = ch
		l = f
		n = 11
		goto a
	}
	ci = il
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ci
	goto aW
aX:
	bn = cj
	goto aY
aZ:
	m.StepsLeft = b - 1
	iq = Fn9643(m, c, aj, bn)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		g = bn
		h = aG
		i = aj
		j = aH
		k = bm
		l = f
		n = 12
		goto a
	}
	aI = iq
	goto a0
a1:
	dY = aG
	dZ = aj
	goto a5
a2:
	t = aI
	u = aG
	v = aj
	w = aH
	q = 2
	x = f
	goto b
a3:
	dX = dV
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	goto a7
a8:
	d0 = c + 16
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d1&8192 != 0 {
		goto cI
	}
	d2 = d0
cJ:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d3 = 127
	d4 = int32(uint32(d1)>>22) & d3
	al = d2 + bp
	bq = base.B2i32(d4 != d3)
	br = d4
	am = iz
	aJ = ix
	goto a9
cI:
	iy = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = iy
	goto cJ
ba:
	d5 = iA
	goto bb
bc:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 13) != 0 {
		goto cK
	}
	d6 = br
cL:
	an = d6
	goto bd
cK:
	m.StepsLeft = b - 1
	iC = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		g = al
		h = bq
		i = br
		j = am
		k = aJ
		l = ak
		n = 13
		goto a
	}
	d6 = iC
	goto cL
be:
	d7 = 0
	if an < d7 {
		cs = d7
		goto u
	}
	d8 = an & 16777215
	iF = *(*int32)(unsafe.Add(a, _consts[88]))
	if iF <= d8 {
		cs = 0
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d8<<4)+uint32(_consts[89])))
	cs = iG
u:
	aK = cs
	goto bf
bg:
	m.StepsLeft = b - 1
	iI = Fn9524(m, aJ, al, am, aK)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = aJ
		l = ak
		n = 14
		goto a
	}
	bs = iI
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn9622(m, bs, c)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		g = al
		h = aK
		i = an
		j = am
		k = bs
		l = ak
		n = 15
		goto a
	}
	goto bj
bk:
	iN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = iN
	goto bl
bm:
	ea = base.B2i32(bt <= 0)
	if bt <= 0 {
		t = ea
		u = ao
		v = ap
		w = aq
		q = U
		x = ar
		goto b
	}
	ct = ea
	goto bn
bo:
	aL = 0
	iQ = m.G1
	if iQ == 2 {
		goto cM
	}
	A = c
	eb = aL
	ec = aL
	cu = aL
	cv = aL
cN:
	i0 = m.G1
	if i0 == 2 {
		goto cO
	}
	bu = aL
cP:
	i7 = m.G1
	if i7 == 0 {
		goto cQ
	}
	bv = eb
	bw = ec
cR:
	i8 = m.G1
	if bw != 0 {
		goto cS
	}
	ee = 1
cT:
	if ee == 0 {
		V = bv
		goto d
	}
	i9 = m.G1
	ef = 0
	if base.B2i32(i9 == ef)|base.B2i32(bu == ef) != 0 {
		goto cU
	}
cV:
	jb = m.G1
	if jb == 0 {
		goto cW
	}
	bx = bv
	cw = bw
	by = cu
	bz = cv
cX:
	jd = m.G1
	if jd == 0 {
		goto cY
	}
	bA = bx
	bB = cw
cZ:
	je = m.G1
	if bB != 0 {
		goto c0
	}
	ei = 1
c1:
	if ei != 0 {
		goto c2
	}
	cx = bA
c3:
	ji = m.G1
	if ji == 0 {
		goto c4
	}
	em = cx
	en = bB
c5:
	cy = em
	cz = en
c6:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(bu == 2) != 0 {
		goto c7
	}
c8:
	jn = m.G1
	if jn == 0 {
		goto c9
	}
	eo = cy
da:
	V = eo
d:
	jp = m.G1
	ep = 3145728
	if base.B2i32(jp == 0)&base.B2i32(V&ep == ep) != 0 {
		goto db
	}
v:
	jz = m.G1
	if jz == 1 {
		g = ct
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 16
		goto a
	}
	goto bp
cM:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 20
	iU = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(aM)))
	iW = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	A = iV
	eb = iZ
	ec = iW
	cu = iX
	cv = iY
	goto cN
i:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = cE
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = A
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = cD
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 20
	goto v
cO:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bu = i6
	goto cP
cQ:
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = ed
	bw = base.B2i32(ed&1074288640 == 0)
	goto cR
cS:
	ee = i8
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn9530(m, A)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		cA = bv
		cB = bw
		cC = cu
		cD = cv
		cE = 0
		goto i
	}
	goto cV
cW:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K&8192 == 0 {
		V = K
		goto d
	}
	if A == 0 {
		V = K
		goto d
	}
	if A&3 != 0 {
		V = K
		goto d
	}
	if K&1073745920 == 0 {
		V = K
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(A+12)))
	bx = K
	cw = 1
	by = jc
	bz = base.B2i32(uint32(K&532676608) < 12582912)
	goto cX
cY:
	if bz != 0 {
		cy = bx
		cz = cw
		goto c6
	}
	eg = 127
	eh = int32(uint32(bx)>>22) & eg
	bA = eh
	bB = base.B2i32(eh != eg)
	goto cZ
c0:
	ei = je
	goto c1
c2:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(bu == 1) != 0 {
		goto dc
	}
	ek = bA
dd:
	cx = ek
	goto c3
dc:
	m.StepsLeft = b - 1
	jg = Fn4608(m, A)
	a = m.M
	b = m.StepsLeft
	ej = 1
	jh = m.G1
	if jh == ej {
		cA = bA
		cB = bB
		cC = by
		cD = bz
		cE = ej
		goto i
	}
	ek = jg
	goto dd
c4:
	m.StepsLeft = b - 1
	jj = Fn4615(m, cx)
	a = m.M
	b = m.StepsLeft
	el = jj + 12
	jk = *(*int32)(unsafe.Add(a, uint32(el)))
	em = el
	en = jk
	goto c5
c7:
	m.StepsLeft = b - 1
	Fn9514(m, A, by, 0, cz)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		cA = cy
		cB = cz
		cC = by
		cD = bz
		cE = 2
		goto i
	}
	goto c8
c9:
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	eo = jo
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(A))) = V & -3145729
	goto v
bq:
	jB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = jB
	goto br
bs:
	if bC != 0 {
		aO = bC
		goto bw
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bD = jD
	goto bt
bu:
	m.StepsLeft = b - 1
	jF = Fn9681(m, c, bD)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = bD
		h = ao
		i = ap
		j = aq
		k = U
		l = ar
		n = 17
		goto a
	}
	cF = jF
	goto bv
bx:
	eq = c + 16
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jJ&32 != 0 {
		goto de
	}
	cG = eq
df:
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	es = er + aO
	if aP < es {
		goto dg
	}
	eu = es
	cH = er
dh:
	cI = aP - eu
	if cI != 0 {
		goto di
	}
dj:
	jL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ew = aP - jL
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = ex
	aQ = base.B2i32(12582911 < uint32(ex&532676608))
	as = cG + ew
	cJ = cI
	cK = cH
	goto by
de:
	jK = *(*int32)(unsafe.Add(a, uint32(eq)))
	cG = jK
	goto df
dg:
	et = aP - aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = et
	eu = aP
	cH = et
	goto dh
di:
	ev = aO + cG
	base.MemoryCopy(m, ev, cH+ev, cI)
	goto dj
bz:
	bF = bE
	eA = aQ
	goto bB
bA:
	jO = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jO)
	bH = bE
	goto e
bC:
	eB = jM
	goto bD
bE:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 18) != 0 {
		goto dk
	}
	eC = bF
dl:
	bG = eC
	goto bF
dk:
	m.StepsLeft = b - 1
	jQ = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		g = bF
		h = aQ
		i = as
		j = cJ
		k = U
		l = cK
		n = 18
		goto a
	}
	eC = jQ
	goto dl
bG:
	eD = 0
	if bG < eD {
		cL = eD
		goto w
	}
	eE = bG & 16777215
	jT = *(*int32)(unsafe.Add(a, _consts[88]))
	if jT <= eE {
		cL = 0
		goto w
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eE<<4)+uint32(_consts[89])))
	cL = jU
w:
	at = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(jV)
	if at < 2 {
		bH = at
		goto e
	}
	if at == 0 {
		bH = at
		goto e
	}
	base.MemoryFill(m, as, int32(0), at)
	eF = at
	goto bH
bI:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = jX & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	eH = eG
	goto bJ
bK:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
I:
	eN = 2
	j0 = m.G1
	if j0 == eN {
		goto dm
	}
	bI = cM
	cO = 1
	cP = eN
dn:
	j8 = m.G1
	if j8 == 2 {
		goto do
	}
	cQ = 0
dp:
	kf = m.G1
	eO = 0
	if base.B2i32(kf == eO)|base.B2i32(cQ == eO) != 0 {
		goto dq
	}
	cR = bI
dr:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(cQ == 1) != 0 {
		goto ds
	}
dt:
	kk = m.G1
	if kk == 0 {
		goto du
	}
dv:
	ku = m.G1
	if ku == 1 {
		g = cM
		h = eI
		i = eJ
		j = eK
		k = eL
		l = eM
		n = 19
		goto a
	}
	goto J
dm:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 12
	j4 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	j6 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bI = j5
	cO = j6
	cP = j7
	goto dn
x:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eR
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = cP
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 12
	goto dv
do:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	cQ = ke
	goto dp
dq:
	m.StepsLeft = b - 1
	kg = Fn10851(m, bI, cO, cP)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		eQ = bI
		eR = 0
		goto x
	}
	cR = kg
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5257(m, cR)
	a = m.M
	b = m.StepsLeft
	eP = 1
	kj = m.G1
	if kj == eP {
		eQ = cR
		eR = eP
		goto x
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10241(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, gb, gc, gd, ge, gf, e, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, d, c6, c7, c8, bj, bk, bl, bm, bn, c9, bo int32
	var bp, bq, br, gv, gw, gx, gy, gz, gA, gB, o, gC, gD, bs, bt, da int32
	var ad, az, c, aA, gE, bu, gF, bv, bw, gG, db, bx, gH, gI, gJ, gK int32
	var gL, dc, gM, gN, dd, de, gO, gP, gQ, gR, gS, gT, gU, by, gV, gW int32
	var bz, aB, t, gX, df, gY, gZ, bA, g0, bB, g1, bC, g2, dg, g3, g4 int32
	var dh, di, g5, g6, g7, g8, g9, ha, dj, hb, hc, hd, he, hf, hg, dk int32
	var dl, dm, dn, f, hh, j, n, p, q, r, bD, bE, bF, bG, bH, bI int32
	var hi, do, bJ, dp, hj, bK, hk, ae, af, s, S, aC, hl, hm, dq, dr int32
	var ds, hn, dt, du, ho, dv, hp, hq, dw, hr, hs, bL, aD, bM, aE, ht int32
	var dx, hu, hv, hw, hx, hy, dy, hz, hA, aF, dz, hB, hC, bN, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, dA, hL, hM, dB, hN, hO, hP, hQ, hR, hS int32
	var hT, dC, hU, hV, hW, dD, dE, hX, dF, hY, hZ, h0, h1, h2, dG, h3 int32
	var dH, h4, aG, bO, bP, h5, h6, h7, h8, h9, dI, ia, dJ, aH, ag, ah int32
	var ai, aI, aj, ib, bQ, ic, id, ie, ig, ih, X, ii, ij, ik, il, im int32
	var in, aJ, aK, aL, aM, Y, dK, io, ip, iq, ir, is, it, iu, bR, iv int32
	var iw, dL, T, dM, ix, dN, bS, iy, dO, dP, iz, iA, bT, iB, bU, iC int32
	var dQ, iD, dR, iE, dS, bV, iF, dT, dU, iG, iH, iI, iJ, iK, iL, Z int32
	var iM, iN, iO, dV, iP, ak, iQ, iR, iS, iT, dW, dX, bW, bX, bY, bZ int32
	var aN, b0, iU, aa, dY, aO, dZ, d0, b1, iV, iW, iX, d1, iY, d2, b2 int32
	var iZ, d3, i0, aP, aQ, i1, i2, d4, d5, d6, d7, d8, d9, ea, b3, b4 int32
	var b5, b6, k, b7, i3, i4, eb, ec, ed, b8, ee, ef, i5, eg, u, b9 int32
	var eh, l, v, i6, ca, i7, cb, ei, i8, i9, cc, ja, ej, ek, el, cd int32
	var ab, jb, em, jc, jd, ce, je, jf, cf, en, jg, jh, ji, al, eo, aR int32
	var cg, jj, aS, jk, jl, jm, jn, jo, aT, jp, jq, jr, js, aU, ep, eq int32
	var ch, jt, ju, jv, jw, jx, jy, jz, ci, jA, jB, er, jC, aV, am, jD int32
	var es, cj, jE, jF, aW, jG, ck, jH, jI, aX, jJ, cl, jK, jL, et, eu int32
	var jM, ev, ew, ex, jN, jO, jP, jQ, jR, jS, aY, jT, jU, jV, ey, jW int32
	var ez, aZ, a0, Q, jX, eA, cm, an, jY, jZ, cn, eB, co, j0, cp, j1 int32
	var j2, j3, j4, j5, eC, j6, j7, eD, eE, j8, j9, ka, kb, kc, kd, ke int32
	var cq, kf, kg, cr, a1, w, kh, eF, ki, kj, cs, kk, ct, kl, cu, km int32
	var eG, kn, ko, eH, eI, kp, kq, kr, ks, kt, ku, eJ, kv, kw, kx, ky int32
	var kz, kA, a2, kB, eK, cv, kC, cw, kD, kE, kF, kG, kH, eL, kI, kJ int32
	var eM, eN, kK, kL, kM, kN, kO, kP, kQ, cx, kR, kS, cy, a3, x, kT int32
	var eO, kU, kV, cz, kW, cA, kX, cB, kY, eP, kZ, k0, eQ, eR, k1, k2 int32
	var k3, k4, k5, k6, eS, k7, k8, k9, la, lb, eT, eU, eV, lc, cC, ld int32
	var eW, eX, ao, eY, a4, le, lf, eZ, e0, e1, cD, e2, e3, lg, e4, e5 int32
	var e6, R, a5, cE, U, lh, li, lj, e7, e8, lk, ll, cF, lm, e9, fa int32
	var fb, cG, cH, ln, fc, lo, lp, cI, lq, lr, ls, lt, lu, cJ, cK, lv int32
	var a6, lw, lx, ly, lz, lA, a7, lB, lC, lD, lE, a8, fd, fe, cL, lF int32
	var lG, lH, lI, lJ, lK, lL, cM, lM, lN, ff, lO, a9, ap, lP, fg, cN int32
	var lQ, lR, cO, lS, cP, lT, lU, cQ, lV, cR, lW, lX, lY, fh, fi, fj int32
	var lZ, l1, l2, l3, l4, l5, ba, l6, l7, l8, l9, ma, mb, mc, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, md, me, mf, mg int32
	var mh, mi, g, mj, mk, ml int32
	var fk, mm, mn, fl, cS, cT, cU, bb, fm, aq, fn, cV, fo, fp, fq, fr int64
	var cW, bc, fs, ar, ft, cX, fu, fv, fw, fx, cY, fy, mo, fz, fA, mp int64
	var fB, cZ, c0, bd, c1, mq, fC, mr, fD, ms, fE, fF, fG, fH, fI, as int64
	var c2, fJ, fK, c3, fL, V, W, fM, fN, fO, fP, fQ, fR, fS, be, bf int64
	var fT, mt, bg, bh, at, N, mu, h, mv, fU, mw, fV, mx, fW, fX, fY int64
	var fZ, f0, c4, bi, f1, au, my, f2, mz, f3, mA, f4, f5, f6, f7, f8 int64
	var ac, f9, ga, c5, av, aw, ax, ay, O, P int64
	_ = lW
	i = 0
	fk = 0
	gb = m.G1
	if gb == 2 {
		goto B
	}
	d = l0
	c6 = i
	c7 = i
	c8 = i
	bj = i
	fl = fk
	cS = fk
	bk = i
	bl = i
	bm = i
	bn = i
	c9 = i
	bo = i
	bp = i
	bq = i
	br = i
C:
	gv = m.G1
	if gv == 2 {
		goto D
	}
	o = i
E:
	gC = m.G1
	if gC == 0 {
		goto F
	}
	ad = c6
	az = c7
	c = c8
	cT = fl
	aA = c9
G:
	gE = m.G1
	if gE == 0 {
		goto H
	}
	bv = ad
	bw = az
	bd = cT
	c1 = cS
I:
	gG = m.G1
	db = 0
	if base.B2i32(gG == db)|base.B2i32(o == db) != 0 {
		goto J
	}
	as = c1
K:
	hf = m.G1
	if hf == 0 {
		goto L
	}
	dk = bv
	fK = bd
	dl = aA
M:
	dm = dk
	dn = bw
	c3 = fK
	fL = as
	f = dl
N:
	hh = m.G1
	if hh == 0 {
		goto O
	}
	j = bm
	n = bo
	p = bp
	q = bq
	r = br
P:
	bD = dm
	bE = dn
	bF = bj
	V = c3
	W = fL
	bG = bk
	bH = bl
	bI = bn
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = m.G1
	if hi == 0 {
		goto Q
	}
	ae = bD
	af = bE
	s = bF
	S = bG
	aC = bH
R:
	hl = m.G1
	if hl == 0 {
		goto f
	}
	aD = ae
	bM = af
	aE = bI
S:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(o == 1) != 0 {
		goto T
	}
	dF = aD
U:
	hY = m.G1
	if hY == 0 {
		goto V
	}
	aG = dF
	bO = bM
	bP = aC
W:
	h5 = m.G1
	if h5 == 0 {
		goto X
	}
	aH = aG
	ag = bO
	ah = s
	be = V
	bf = W
	ai = S
	aI = bP
	aj = aE
Y:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(o == 2) != 0 {
		goto Z
	}
	ak = aH
aa:
	iQ = m.G1
	if iQ == 0 {
		goto ab
	}
	dW = ak
	dX = aI
ac:
	bW = dW
	bX = ag
	bY = ah
	bg = be
	bh = bf
	bZ = ai
	aN = dX
	b0 = aj
g:
	iU = m.G1
	if iU == 0 {
		goto ad
	}
	d6 = bW
	d7 = bX
	d8 = bY
	d9 = bZ
	ea = b0
ae:
	b3 = d6
	b4 = d7
	b5 = d8
	at = bg
	N = bh
	b6 = d9
	k = aN
	b7 = ea
h:
	i3 = m.G1
	if i3 == 0 {
		goto af
	}
	u = b3
	b9 = b4
	eh = b5
	l = b6
	v = b7
ag:
	i6 = m.G1
	if i6 == 0 {
		goto ah
	}
	cd = b9
	ab = eh
ai:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(o == 3) != 0 {
		goto aj
	}
	ce = cd
ak:
	je = m.G1
	if je == 0 {
		goto al
	}
	aR = u
	cg = ce
am:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(o == 4) != 0 {
		goto an
	}
	ez = aR
ao:
	aZ = ez
	a0 = cg
	Q = ab
c:
	jX = m.G1
	if jX == 0 {
		goto ap
	}
	cm = aZ
	an = a0
	h = at
aq:
	jY = m.G1
	if jY == 0 {
		goto ar
	}
	co = cm
as:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(o == 5) != 0 {
		goto at
	}
	c4 = N
au:
	kz = m.G1
	if kz == 0 {
		goto av
	}
	a2 = co
	au = c4
aw:
	kB = m.G1
	if kB == 0 {
		goto ax
	}
	cv = a2
ay:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(o == 6) != 0 {
		goto az
	}
	ac = au
aA:
	lb = m.G1
	if lb != 0 {
		goto aB
	}
	eT = base.B2i32(uint64(h) < uint64(ac))
	if uint64(h) < uint64(ac) {
		a4 = eT
		ax = h
		ay = ac
		goto d
	}
	eU = eT
	f9 = h - ac
aC:
	eV = eU
	ga = ac
	c5 = f9
aD:
	lc = m.G1
	if lc == 0 {
		goto aE
	}
aF:
	cC = eV
	av = c5
	aw = ga
i:
	ld = m.G1
	if ld == 0 {
		goto aG
	}
	a4 = cC
	ax = av
	ay = aw
d:
	le = m.G1
	if le == 0 {
		goto aH
	}
	e6 = d
	R = a4
	a5 = an
	cE = Q
	U = j
aI:
	lh = m.G1
	if lh == 0 {
		goto aJ
	}
	cG = e6
	cH = a5
aK:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(o == 7) != 0 {
		goto aL
	}
	cI = cG
aM:
	lq = m.G1
	if lq == 0 {
		goto aN
	}
	cK = R
aO:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(o == 8) != 0 {
		goto aP
	}
b:
	ma = m.G1
	if ma == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 72
	gf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(e)))
	gh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mm = *(*int64)(unsafe.Add(a, uint32(e)+20))
	mn = *(*int64)(unsafe.Add(a, uint32(e)+28))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	gl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gm = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(e)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gr = *(*int32)(unsafe.Add(a, uint32(e)+60))
	gs = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gt = *(*int32)(unsafe.Add(a, uint32(e)+68))
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = gg
	c6 = gu
	c7 = gh
	c8 = gi
	bj = gj
	fl = mm
	cS = mn
	bk = gk
	bl = gl
	bm = gm
	bn = gn
	c9 = gp
	bo = gq
	bp = gr
	bq = gs
	br = gt
	goto C
a:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = L
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = K
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 72
	m.StepsLeft = b
	return 0
D:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	o = gB
	goto E
F:
	gD = m.G0
	bs = gD - 80
	m.G0 = bs
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = bt
	da = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	ad = da
	az = base.B2i32(da == bt)
	c = bs
	cT = 0
	aA = bt
	goto G
H:
	if az != 0 {
		dm = ad
		dn = az
		c3 = cT
		fL = cS
		f = aA
		goto N
	}
	cU = *(*int64)(unsafe.Add(a, uint32(ad)))
	bb = 0
	fm = 1000000000
	aq = 32
	fn = int64(uint64(cU) >> (uint(aq) % 64))
	cV = 4294967295
	fo = cU & cV
	fp = fm * fo
	fq = int64(uint64(fp)>>(uint(aq)%64)) + fm*fn
	fr = fo*bb + fq&cV
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cU*bb + bb + bb*fn + int64(uint64(fq)>>(uint(aq)%64)) + int64(uint64(fr)>>(uint(aq)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = fp&cV | fr<<(uint(aq)%64)
	bu = c + 16
	cW = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	bc = 0
	fs = 1000
	ar = 32
	ft = int64(uint64(cW) >> (uint(ar) % 64))
	cX = 4294967295
	fu = cW & cX
	fv = fs * fu
	fw = int64(uint64(fv)>>(uint(ar)%64)) + fs*ft
	fx = fu*bc + fw&cX
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = cW*bc + bc + bc*ft + int64(uint64(fw)>>(uint(ar)%64)) + int64(uint64(fx)>>(uint(ar)%64))
	*(*int64)(unsafe.Add(a, uint32(bu))) = fv&cX | fx<<(uint(ar)%64)
	cY = -1
	fy = *(*int64)(unsafe.Add(a, uint32(c)))
	mo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fz = fy + mo
	if uint64(fz) < uint64(fy) {
		goto aR
	}
	fA = fz
aS:
	mp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if mp != 0 {
		goto aT
	}
	fB = fA
aU:
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gF = base.B2i32(cZ != 0)
	if cZ != 0 {
		goto aV
	}
	c0 = fB
aW:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c0
	bv = gF
	bw = bu
	bd = c0
	c1 = cZ
	goto I
aR:
	fA = cY
	goto aS
aT:
	fB = cY
	goto aU
aV:
	c0 = cY
	goto aW
J:
	bx = 0
	gH = m.G1
	if gH == 2 {
		goto aX
	}
	dd = bx
	de = bx
aY:
	gO = m.G1
	if gO == 2 {
		goto aZ
	}
	by = bx
a0:
	gV = m.G1
	if gV == 0 {
		goto a1
	}
	aB = dd
	t = de
a2:
	gX = m.G1
	df = 0
	if base.B2i32(gX == df)|base.B2i32(by == df) != 0 {
		goto a3
	}
	bA = aB
a4:
	g0 = m.G1
	if g0 != 0 {
		goto a5
	}
	bB = base.B2i32(bA == 0)
a6:
	g1 = m.G1
	if g1 == 0 {
		goto a7
	}
	bC = bB
a8:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(by == 1) != 0 {
		goto a9
	}
j:
	g4 = m.G1
	if g4 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	he = m.G1
	if he == 1 {
		y = d
		z = bv
		A = bw
		B = bj
		O = bd
		P = c1
		C = bk
		D = bl
		E = bm
		F = bn
		G = aA
		H = bo
		I = bp
		J = bq
		K = br
		L = 0
		goto a
	}
	as = fI
	goto K
aX:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	gN = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = gN
	de = gM
	goto aY
l:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = di
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = t
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	fI = 0
	goto k
aZ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	by = gU
	goto a0
a1:
	gW = m.G0
	bz = gW - 32
	m.G0 = bz
	aB = bz + 16
	t = bz
	goto a2
a3:
	m.StepsLeft = b - 1
	gY = Fn12480(m, 28450176, aB)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dh = aB
		di = 0
		goto l
	}
	bA = gY
	goto a4
a5:
	bB = bA
	goto a6
a7:
	if bB != 0 {
		goto j
	}
	bC = t + 16
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn10367(m, bC)
	a = m.M
	b = m.StepsLeft
	dg = 1
	g3 = m.G1
	if g3 == dg {
		dh = bC
		di = dg
		goto l
	}
	goto j
ba:
	mq = *(*int64)(unsafe.Add(a, uint32(t)+16))
	fC = 0
	m.StepsLeft = b - 1
	Fn12766(m, t, mq, fC, 1000000000, fC)
	a = m.M
	b = m.StepsLeft
	mr = int64(*(*int32)(unsafe.Add(a, uint32(t)+24)))
	fD = *(*int64)(unsafe.Add(a, uint32(t)))
	ms = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + 32
	fE = mr + fD
	fF = -1
	if uint64(fE) < uint64(fD) {
		goto bb
	}
	fG = fE
bc:
	if ms != 0 {
		goto bd
	}
	fH = fG
be:
	fI = fH
	goto k
bb:
	fG = fF
	goto bc
bd:
	fH = fF
	goto be
L:
	c2 = bd + as
	hg = base.B2i32(uint64(c2) < uint64(as))
	if uint64(c2) < uint64(as) {
		goto bf
	}
	fJ = c2
bg:
	dk = hg
	fK = fJ
	dl = c - -64
	goto M
bf:
	fJ = -1
	goto bg
O:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = c3
	j = d + 4
	n = d + 8
	p = d + 8220
	q = d + 4120
	r = d + 20
	goto P
Q:
	do = -1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = do
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	dp = bJ + 160
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hj & 3
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	hk = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	ae = hk ^ do
	af = bK + 16
	s = bJ
	S = dp
	aC = bK + 84
	goto R
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = *(*int32)(unsafe.Add(a, uint32(af)))
	dq = 0
	dr = base.B2i32(hm&ae == dq)
	if dr == dq {
		goto bh
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if ds == 0 {
		goto bi
	}
	du = ds
bj:
	*(*int32)(unsafe.Add(a, uint32(s+196))) = s
	*(*int32)(unsafe.Add(a, uint32(s+192))) = 0
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	dv = 1
	hp = ho&252 | dv
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(s+168))) = c + 52
	hq = *(*int32)(unsafe.Add(a, uint32(s+12)))
	dw = hq + 172
	hr = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = hr + dv
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = *(*int32)(unsafe.Add(a, uint32(hs+24)))
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[92]))) = 0
	aD = bL + 112
	bM = bL + 98436
	aE = du
	goto S
bh:
	b3 = ae
	b4 = af
	b5 = s
	at = V
	N = W
	b6 = S
	k = 27
	b7 = dr
	goto h
bi:
	hn = *(*int32)(unsafe.Add(a, uint32(af)))
	dt = hn & ae
	if dt != 0 {
		goto f
	}
	du = dt
	goto bj
T:
	dx = 0
	hu = m.G1
	if hu == 2 {
		goto bk
	}
	aF = aD
	dz = dx
bl:
	hB = m.G0
	hC = m.G1
	if hC != 0 {
		goto bm
	}
	bN = hB
bn:
	hD = m.G1
	hE = m.G1
	if hE == 2 {
		goto bo
	}
	dA = dx
bp:
	if base.B2i32(hD == 0)|base.B2i32(dA == 0) != 0 {
		goto bq
	}
	dB = aF
br:
	hN = m.G1
	if hN == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dE = 1
	hX = m.G1
	if hX == dE {
		y = d
		z = aD
		A = bM
		B = s
		O = V
		P = W
		C = S
		D = aC
		E = j
		F = aE
		G = f
		H = n
		I = p
		J = q
		K = r
		L = dE
		goto a
	}
	dF = dD
	goto U
bt:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aF
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = bN
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	dD = 0
	goto m
bk:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 8
	hy = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(dy)))
	hA = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aF = hz
	dz = hA
	goto bl
bm:
	bN = dz
	goto bn
bo:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	dA = hK
	goto bp
bq:
	m.StepsLeft = b - 1
	hL = Fn12409(m, aF)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto bt
	}
	dB = hL
	goto br
bs:
	m.G0 = bN
	dD = dB
	goto m
V:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+24)))
	h1 = m.G0
	*(*int32)(unsafe.Add(a, uint32(h0+104))) = h1 - 4
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = *(*int32)(unsafe.Add(a, uint32(h2+24)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dG+20)))
	dH = h3 ^ -1
	h4 = *(*int32)(unsafe.Add(a, uint32(dG+16)))
	aG = dH & h4 & 10
	bO = dH
	bP = 27
	goto W
X:
	if aG != 0 {
		bW = aG
		bX = bO
		bY = s
		bg = V
		bh = W
		bZ = S
		aN = bP
		b0 = aE
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	h8 = *(*int32)(unsafe.Add(a, uint32(n)))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = 0
	if f != 0 {
		goto bu
	}
	fR = V
	fS = W
	dJ = dI
bv:
	aH = dJ
	ag = h6
	ah = h7
	be = fR
	bf = fS
	ai = h8
	aI = dI
	aj = h9
	goto Y
bu:
	fM = *(*int64)(unsafe.Add(a, uint32(f)))
	fN = 1000000000
	fO = base.I64_div_u_s(fM, fN)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fO
	fP = fO * fN
	ia = base.I32_div_u_s(base.I32_wrap_i64(fM-fP), int32(1000))
	fQ = base.I64_extend_i32_u(ia)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fQ
	fR = fQ
	fS = fP
	dJ = c + 32
	goto bv
Z:
	bQ = 0
	ic = m.G1
	if ic == 2 {
		goto bw
	}
	aJ = aj
	aK = ai
	aL = ah
	aM = ag
	Y = aH
	dK = bQ
bx:
	io = m.G1
	if io == 2 {
		goto by
	}
	bR = bQ
bz:
	iv = m.G1
	if iv == 0 {
		goto bA
	}
	T = dK
	dM = bQ
bB:
	ix = m.G1
	if ix == 0 {
		goto bC
	}
	bS = Y
bD:
	iy = m.G1
	dO = 0
	if base.B2i32(iy == dO)|base.B2i32(bR == dO) != 0 {
		goto bE
	}
	bT = bS
bF:
	iB = m.G1
	if iB == 0 {
		bV = bT
		goto n
	}
	bU = bT
bG:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bR == 1) != 0 {
		goto bH
	}
	dS = bU
bI:
	bV = dS
n:
	iF = m.G1
	if iF == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iP = m.G1
	if iP == 1 {
		y = d
		z = aH
		A = ag
		B = ah
		O = be
		P = bf
		C = ai
		D = aI
		E = j
		F = aj
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 2
		goto a
	}
	ak = dV
	goto aa
bw:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 24
	ih = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(X)))
	ij = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(X)+8))
	il = *(*int32)(unsafe.Add(a, uint32(X)+12))
	im = *(*int32)(unsafe.Add(a, uint32(X)+16))
	in = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aJ = ii
	aK = ij
	aL = ik
	aM = il
	Y = im
	dK = in
	goto bx
p:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dU
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = T
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	dV = 0
	goto o
by:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bR = iu
	goto bz
bA:
	iw = m.G0
	dL = iw - 16
	m.G0 = dL
	T = dL
	dM = base.B2i32(Y == 0)
	goto bB
bC:
	if dM != 0 {
		bU = Y
		goto bG
	}
	fT = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if !(1000000 <= uint64(fT)) {
		*(*int32)(unsafe.Add(a, uint32(T)+12)) = 0
		mt = *(*int64)(unsafe.Add(a, uint32(Y)))
		*(*int64)(unsafe.Add(a, uint32(T))) = mt
		dN = base.I32_wrap_i64(fT) * 1000
		*(*int32)(unsafe.Add(a, uint32(T)+8)) = dN
		bS = dN
		goto bD
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	bV = -1
	goto n
bE:
	dP = 0
	m.StepsLeft = b - 1
	iz = Fn12474(m, aJ, aK, aL, aM, T, dP)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		dT = bS
		dU = dP
		goto p
	}
	bT = iz
	goto bF
bH:
	dQ = 0
	m.StepsLeft = b - 1
	iD = Fn12474(m, aJ, aK, aL, aM, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	dR = 1
	iE = m.G1
	if iE == dR {
		dT = bU
		dU = dR
		goto p
	}
	dS = iD
	goto bI
bJ:
	m.G0 = T + 16
	dV = bV
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak
	iR = base.B2i32(0 <= ak)
	if 0 <= ak {
		bW = iR
		bX = ag
		bY = ah
		bg = be
		bh = bf
		bZ = ai
		aN = aI
		b0 = aj
		goto g
	}
	iS = 28749812
	iT = *(*int32)(unsafe.Add(a, _consts[74]))
	dW = iS
	dX = iT
	goto ac
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aa+192))) = 0
	dY = aa + 24
	aO = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = aa + 12
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	b1 = d0 + 228
	iV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if aO != iV {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b1))) = aO
	iW = *(*int32)(unsafe.Add(a, uint32(d0+244)))
	if iW != 0 {
		goto bM
	}
	b2 = b1
bN:
	*(*int32)(unsafe.Add(a, uint32(aa+168))) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d3 = iZ + 172
	i0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = i0 - 1
	aP = aa + 160
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	i1 = base.B2i32(aQ&3 != 1)
	if aQ&3 != 1 {
		b3 = aP
		b4 = aQ
		b5 = i1
		at = bg
		N = bh
		b6 = b2
		k = aN
		b7 = aO
		goto h
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	d4 = i2 & 3
	d5 = d4 | aQ&252
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(d5)
	d6 = aP
	d7 = d5
	d8 = d4
	d9 = b2
	ea = aO
	goto ae
bK:
	*(*int32)(unsafe.Add(a, uint32(aa+164))) = 0
	goto bL
bM:
	iX = *(*int32)(unsafe.Add(a, uint32(dY)))
	d1 = iX + 16
	iY = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = iY | 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	b2 = d2
	goto bN
af:
	i4 = *(*int32)(unsafe.Add(a, uint32(j)))
	eb = *(*int32)(unsafe.Add(a, uint32(i4+24)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+28)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+180)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = 0
	ef = base.B2i32(b8&8192 == ee)
	if ef == ee {
		goto bO
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	eg = i5
bP:
	u = eb
	b9 = eg
	eh = b8
	l = ec
	v = ef
	goto ag
bO:
	eg = int32(uint32(b8)>>15) & 127
	goto bP
ah:
	if b9 == 0 {
		goto bQ
	}
	ei = l + 160
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	i9 = i8 & 127
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(i9)
	cc = u + 16
	ja = *(*int32)(unsafe.Add(a, uint32(cc)))
	ej = ja | 2
	*(*int32)(unsafe.Add(a, uint32(cc))) = ej
	ek = cc
	el = ej
bR:
	cd = ek
	ab = el
	goto ai
bQ:
	ca = *(*int32)(unsafe.Add(a, uint32(u+16)))
	i7 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cb = ca & (i7 ^ -1)
	if cb != 0 {
		ek = cb
		el = ca
		goto bR
	}
	aZ = u
	a0 = cb
	Q = ca
	goto c
aj:
	em = 1
	m.StepsLeft = b - 1
	jc = Fn10081(m, l, em)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == em {
		y = d
		z = u
		A = cd
		B = ab
		O = at
		P = N
		C = l
		D = k
		E = j
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 3
		goto a
	}
	ce = jc
	goto ak
al:
	if ce == 0 {
		goto bS
	}
bT:
	jh = *(*int32)(unsafe.Add(a, uint32(l+248)))
	if jh == 0 {
		goto bU
	}
	al = 2
bV:
	eo = base.B2i32(al == 2)
	if al == 2 {
		aZ = al
		a0 = eo
		Q = ab
		goto c
	}
	aR = al
	cg = eo
	goto am
bS:
	jf = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cf = jf ^ -1
	en = *(*int32)(unsafe.Add(a, uint32(u+16)))
	jg = base.B2i32(cf&en&10 == 0)
	if cf&en&10 == 0 {
		aZ = jg
		a0 = cf
		Q = ab
		goto c
	}
	goto bT
bU:
	ji = *(*int32)(unsafe.Add(a, uint32(l+244)))
	al = ji
	goto bV
an:
	aS = 0
	jk = m.G1
	if jk == 2 {
		goto bW
	}
	aU = aR
	ep = aS
	eq = aS
	ch = aS
bX:
	jt = m.G1
	if jt == 2 {
		goto bY
	}
	ci = aS
bZ:
	jA = m.G1
	if jA == 0 {
		goto b0
	}
	aV = ep
	am = eq
b1:
	jD = m.G1
	es = 0
	if base.B2i32(jD == es)|base.B2i32(ci == es) != 0 {
		goto b2
	}
	aW = aV
b3:
	jG = m.G1
	if jG != 0 {
		goto b4
	}
	ck = base.B2i32(aW != 10)
b5:
	jH = m.G1
	if jH == 0 {
		goto b6
	}
	aX = aW
b7:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(ci == 1) != 0 {
		goto b8
	}
	et = aX
b9:
	eu = et
ca:
	jM = m.G1
	if jM == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jW = m.G1
	if jW == 1 {
		y = d
		z = aR
		A = cg
		B = ab
		O = at
		P = N
		C = l
		D = k
		E = j
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 4
		goto a
	}
	ez = ey
	goto ao
bW:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 16
	jo = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(aT)))
	jq = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	js = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = jp
	ep = js
	eq = jq
	ch = jr
	goto bX
r:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = ex
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aU
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ew
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 16
	ey = 0
	goto q
bY:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	ci = jz
	goto bZ
b0:
	jB = m.G0
	er = jB - 16
	m.G0 = er
	jC = *(*int32)(unsafe.Add(a, _consts[93]))
	aV = jC
	am = er
	goto b1
b2:
	cj = 0
	m.StepsLeft = b - 1
	jE = Fn11065(m, aU, aV, cj, cj)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		ev = aV
		ew = ch
		ex = cj
		goto r
	}
	aW = jE
	goto b3
b4:
	ck = ch
	goto b5
b6:
	if ck != 0 {
		eu = aW
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	jI = *(*int32)(unsafe.Add(a, _consts[94]))
	aX = jI
	goto b7
b8:
	cl = 1
	m.StepsLeft = b - 1
	jK = Fn10885(m, aU, aX, cl, am)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == cl {
		ev = aX
		ew = ck
		ex = cl
		goto r
	}
	et = jK
	goto b9
cb:
	m.G0 = am + 16
	ey = eu
	goto q
ap:
	mu = *(*int64)(unsafe.Add(a, uint32(c)+56))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cm = eA
	an = base.B2i32(0 <= eA)
	h = mu
	goto aq
ar:
	if an != 0 {
		a2 = cm
		au = N
		goto aw
	}
	jZ = base.B2i32(k != 27)
	if k != 27 {
		a4 = jZ
		ax = h
		ay = N
		goto d
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cn
	eB = base.B2i32(f == cn)
	if f == cn {
		cC = eB
		av = h
		aw = N
		goto i
	}
	co = eB
	goto as
at:
	cp = 0
	j1 = m.G1
	if j1 == 2 {
		goto cc
	}
	eD = cp
	eE = cp
cd:
	j8 = m.G1
	if j8 == 2 {
		goto ce
	}
	cq = cp
cf:
	kf = m.G1
	if kf == 0 {
		goto cg
	}
	a1 = eD
	w = eE
ch:
	kh = m.G1
	eF = 0
	if base.B2i32(kh == eF)|base.B2i32(cq == eF) != 0 {
		goto ci
	}
	cs = a1
cj:
	kk = m.G1
	if kk != 0 {
		goto ck
	}
	ct = base.B2i32(cs == 0)
cl:
	kl = m.G1
	if kl == 0 {
		goto cm
	}
	cu = ct
cn:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(cq == 1) != 0 {
		goto co
	}
s:
	ko = m.G1
	if ko == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ky = m.G1
	if ky == 1 {
		y = d
		z = co
		A = an
		B = Q
		O = h
		P = N
		C = l
		D = k
		E = j
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 5
		goto a
	}
	c4 = f0
	goto au
cc:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 8
	j5 = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eD = j7
	eE = j6
	goto cd
u:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = eI
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = w
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = eH
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 8
	f0 = 0
	goto t
ce:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	cq = ke
	goto cf
cg:
	kg = m.G0
	cr = kg - 32
	m.G0 = cr
	a1 = cr + 16
	w = cr
	goto ch
ci:
	m.StepsLeft = b - 1
	ki = Fn12480(m, 28450176, a1)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		eH = a1
		eI = 0
		goto u
	}
	cs = ki
	goto cj
ck:
	ct = cs
	goto cl
cm:
	if ct != 0 {
		goto s
	}
	cu = w + 16
	goto cn
co:
	m.StepsLeft = b - 1
	Fn10367(m, cu)
	a = m.M
	b = m.StepsLeft
	eG = 1
	kn = m.G1
	if kn == eG {
		eH = cu
		eI = eG
		goto u
	}
	goto s
cp:
	mv = *(*int64)(unsafe.Add(a, uint32(w)+16))
	fU = 0
	m.StepsLeft = b - 1
	Fn12766(m, w, mv, fU, 1000000000, fU)
	a = m.M
	b = m.StepsLeft
	mw = int64(*(*int32)(unsafe.Add(a, uint32(w)+24)))
	fV = *(*int64)(unsafe.Add(a, uint32(w)))
	mx = *(*int64)(unsafe.Add(a, uint32(w)+8))
	m.G0 = w + 32
	fW = mw + fV
	fX = -1
	if uint64(fW) < uint64(fV) {
		goto cq
	}
	fY = fW
cr:
	if mx != 0 {
		goto cs
	}
	fZ = fY
ct:
	f0 = fZ
	goto t
cq:
	fY = fX
	goto cr
cs:
	fZ = fX
	goto ct
av:
	bi = h - c4
	kA = base.B2i32(uint64(h) < uint64(bi))
	if uint64(h) < uint64(bi) {
		goto cu
	}
	f1 = bi
cv:
	eV = kA
	ga = bi
	c5 = f1
	goto aD
cu:
	f1 = 0
	goto cv
ax:
	if a2 != 0 {
		a4 = a2
		ax = h
		ay = au
		goto d
	}
	eK = base.B2i32(f == 0)
	if f == 0 {
		cC = eK
		av = h
		aw = au
		goto i
	}
	cv = eK
	goto ay
az:
	cw = 0
	kD = m.G1
	if kD == 2 {
		goto cw
	}
	eM = cw
	eN = cw
cx:
	kK = m.G1
	if kK == 2 {
		goto cy
	}
	cx = cw
cz:
	kR = m.G1
	if kR == 0 {
		goto cA
	}
	a3 = eM
	x = eN
cB:
	kT = m.G1
	eO = 0
	if base.B2i32(kT == eO)|base.B2i32(cx == eO) != 0 {
		goto cC
	}
	cz = a3
cD:
	kW = m.G1
	if kW != 0 {
		goto cE
	}
	cA = base.B2i32(cz == 0)
cF:
	kX = m.G1
	if kX == 0 {
		goto cG
	}
	cB = cA
cH:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(cx == 1) != 0 {
		goto cI
	}
v:
	k0 = m.G1
	if k0 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	la = m.G1
	if la == 1 {
		y = d
		z = cv
		A = an
		B = Q
		O = h
		P = au
		C = l
		D = k
		E = j
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 6
		goto a
	}
	ac = f8
	goto aA
cw:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 8
	kH = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(eL)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	eM = kJ
	eN = kI
	goto cx
x:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = eR
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = x
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = eQ
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 8
	f8 = 0
	goto w
cy:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	cx = kQ
	goto cz
cA:
	kS = m.G0
	cy = kS - 32
	m.G0 = cy
	a3 = cy + 16
	x = cy
	goto cB
cC:
	m.StepsLeft = b - 1
	kU = Fn12480(m, 28450176, a3)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		eQ = a3
		eR = 0
		goto x
	}
	cz = kU
	goto cD
cE:
	cA = cz
	goto cF
cG:
	if cA != 0 {
		goto v
	}
	cB = x + 16
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn10367(m, cB)
	a = m.M
	b = m.StepsLeft
	eP = 1
	kZ = m.G1
	if kZ == eP {
		eQ = cB
		eR = eP
		goto x
	}
	goto v
cJ:
	my = *(*int64)(unsafe.Add(a, uint32(x)+16))
	f2 = 0
	m.StepsLeft = b - 1
	Fn12766(m, x, my, f2, 1000000000, f2)
	a = m.M
	b = m.StepsLeft
	mz = int64(*(*int32)(unsafe.Add(a, uint32(x)+24)))
	f3 = *(*int64)(unsafe.Add(a, uint32(x)))
	mA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	m.G0 = x + 32
	f4 = mz + f3
	f5 = -1
	if uint64(f4) < uint64(f3) {
		goto cK
	}
	f6 = f4
cL:
	if mA != 0 {
		goto cM
	}
	f7 = f6
cN:
	f8 = f7
	goto w
cK:
	f6 = f5
	goto cL
cM:
	f7 = f5
	goto cN
aB:
	eU = cv
	f9 = h
	goto aC
aE:
	*(*int64)(unsafe.Add(a, uint32(f))) = c5
	goto aF
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if eW != 0 {
		goto cO
	}
cP:
	eX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if eX != 0 {
		goto cQ
	}
cR:
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eY = base.B2i32(ao == 0)
	if ao == 0 {
		bD = ao
		bE = eY
		bF = Q
		V = av
		W = aw
		bG = l
		bH = k
		bI = v
		goto e
	}
	base.MemoryCopy(m, ao, p, int32(4100))
	bD = ao
	bE = eY
	bF = Q
	V = av
	W = aw
	bG = l
	bH = k
	bI = v
	goto e
cO:
	base.MemoryCopy(m, eW, r, int32(4100))
	goto cP
cQ:
	base.MemoryCopy(m, eX, q, int32(4100))
	goto cR
aH:
	lf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(lf+24)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+28)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+180)))
	cD = *(*int32)(unsafe.Add(a, uint32(e1)))
	if cD&8192 != 0 {
		goto cS
	}
	e3 = e1 + 12
	lg = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = e3
	e5 = lg
cT:
	e6 = e4
	R = eZ
	a5 = e5
	cE = cD
	U = e0
	goto aI
cS:
	e2 = int32(uint32(cD) >> 15)
	e4 = e2
	e5 = e2 & 127
	goto cT
aJ:
	if a5 == 0 {
		goto cU
	}
	e8 = U + 160
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	ll = lk & 127
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(ll)
	cF = R + 16
	lm = *(*int32)(unsafe.Add(a, uint32(cF)))
	e9 = lm | 2
	*(*int32)(unsafe.Add(a, uint32(cF))) = e9
	fa = e9
	fb = cF
cV:
	cG = fa
	cH = fb
	goto aK
cU:
	li = *(*int32)(unsafe.Add(a, uint32(R+16)))
	lj = *(*int32)(unsafe.Add(a, uint32(R+20)))
	e7 = li & (lj ^ -1)
	if e7 != 0 {
		fa = e7
		fb = a5
		goto cV
	}
	goto b
aL:
	fc = 1
	m.StepsLeft = b - 1
	lo = Fn10081(m, U, fc)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == fc {
		y = cG
		z = R
		A = cH
		B = cE
		O = ax
		P = ay
		C = l
		D = k
		E = U
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 7
		goto a
	}
	cI = lo
	goto aM
aN:
	if cI == 0 {
		goto cW
	}
cX:
	lt = *(*int32)(unsafe.Add(a, uint32(U+248)))
	if lt == 0 {
		goto cY
	}
	cJ = 2
cZ:
	if cJ == 2 {
		goto b
	}
	cK = cJ
	goto aO
cW:
	lr = *(*int32)(unsafe.Add(a, uint32(R+16)))
	ls = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if lr&(ls^-1)&10 == 0 {
		goto b
	}
	goto cX
cY:
	lu = *(*int32)(unsafe.Add(a, uint32(U+244)))
	cJ = lu
	goto cZ
aP:
	a6 = 0
	lw = m.G1
	if lw == 2 {
		goto c0
	}
	a8 = cK
	fd = a6
	fe = a6
	cL = a6
c1:
	lF = m.G1
	if lF == 2 {
		goto c2
	}
	cM = a6
c3:
	lM = m.G1
	if lM == 0 {
		goto c4
	}
	a9 = fd
	ap = fe
c5:
	lP = m.G1
	fg = 0
	if base.B2i32(lP == fg)|base.B2i32(cM == fg) != 0 {
		goto c6
	}
	cO = a9
c7:
	lS = m.G1
	if lS != 0 {
		goto c8
	}
	cP = base.B2i32(cO != 10)
c9:
	lT = m.G1
	if lT == 0 {
		goto da
	}
	cQ = cO
db:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(cM == 1) != 0 {
		goto dc
	}
y:
	lY = m.G1
	if lY == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l9 = m.G1
	if l9 == 1 {
		y = cI
		z = cK
		A = cH
		B = cE
		O = ax
		P = ay
		C = l
		D = k
		E = U
		F = v
		G = f
		H = n
		I = p
		J = q
		K = r
		L = 8
		goto a
	}
	goto b
c0:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 16
	lA = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(a7)))
	lC = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = lB
	fd = lE
	fe = lC
	cL = lD
	goto c1
A:
	lZ = m.G2
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = fj
	l2 = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 + 4
	l5 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fi
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 16
	goto z
c2:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	cM = lL
	goto c3
c4:
	lN = m.G0
	ff = lN - 16
	m.G0 = ff
	lO = *(*int32)(unsafe.Add(a, _consts[93]))
	a9 = lO
	ap = ff
	goto c5
c6:
	cN = 0
	m.StepsLeft = b - 1
	lQ = Fn11065(m, a8, a9, cN, cN)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		fh = a9
		fi = cL
		fj = cN
		goto A
	}
	cO = lQ
	goto c7
c8:
	cP = cL
	goto c9
da:
	if cP != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	lU = *(*int32)(unsafe.Add(a, _consts[94]))
	cQ = lU
	goto db
dc:
	cR = 1
	m.StepsLeft = b - 1
	lW = Fn10885(m, a8, cQ, cR, ap)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == cR {
		fh = cQ
		fi = cP
		fj = cR
		goto A
	}
	goto y
dd:
	m.G0 = ap + 16
	goto z
aQ:
	mb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if mb < 0 {
		goto de
	}
df:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.G0 = c + 80
	m.StepsLeft = b
	return mc
de:
	*(*int32)(unsafe.Add(a, _consts[74])) = k
	goto df
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fi, fj, fk, fl, fm, B, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, j, d, D, aA, e, a9, g, dg, dh int32
	var di, dj, dk, dl, dm, dn, E, fD, fE, fF, fG, fH, fI, fJ, k, fK int32
	var fL, aB, aC, ai, do, ct, cu, dp, dq, ba, bb, bc, bd, aW, be, bB int32
	var c, aX, N, aD, f, cv, aj, bC, fM, dr, fN, fO, h, fP, fQ, bf int32
	var ds, fR, fS, dt, fT, cw, fU, aY, fV, bD, fW, fX, du, fY, cx, bE int32
	var dv, dw, bg, bh, bF, I, i, fZ, dx, f0, f1, f2, cy, f3, F, f4 int32
	var dy, f5, cz, cA, aE, f6, f7, f8, bi, bG, f9, bH, ga, bj, gb, gc int32
	var gd, ge, gf, bI, gg, gh, gi, gj, bJ, dz, dA, dB, gk, gl, gm, gn int32
	var gp, gq, gr, dC, gs, gt, cB, dD, dE, dF, dG, dH, gu, bK, gv, dI int32
	var bL, dJ, bM, gw, dK, gx, dL, dM, dN, dO, dP, gy, cC, cD, gz, dQ int32
	var cE, gA, gB, gC, gD, gE, gF, gG, gH, bN, gI, gJ, gK, gL, dR, gM int32
	var bO, gN, dS, gO, gP, bP, gQ, gR, bk, gS, dT, gT, gU, aZ, gV, gW int32
	var ak, gX, dU, gY, gZ, cF, g0, dV, g1, bQ, bR, dW, dX, dY, dZ, l int32
	var d0, al, d1, g2, g3, bl, O, J, g4, g5, d2, cG, g6, g7, g8, g9 int32
	var ha, bS, hb, hc, hd, he, bT, a0, d3, d4, hf, hg, hh, hi, hj, hk int32
	var hl, cH, hm, hn, bU, ho, bV, bW, hp, d5, hq, hr, aF, hs, ht, hu int32
	var hv, cI, cJ, hw, hx, d6, hy, d7, cK, hz, d8, d9, ea, eb, hA, hB int32
	var hC, hD, hE, hF, bX, hG, hH, hI, ec, hJ, P, hK, ed, hL, hM, hN int32
	var cL, hO, bm, hP, hQ, aG, hR, ee, hS, hT, hU, cM, hV, cN, hW, ef int32
	var hX, eg, Q, am, K, bY, hY, hZ, an, h0, eh, aH, h1, h2, bn, ei int32
	var bo, bZ, b0, h3, h4, h5, b1, h6, ej, R, S, T, U, V, L, W int32
	var h7, h8, h9, cO, ia, X, G, bp, Y, Z, aa, ab, ib, ek, bq, ic int32
	var id, ie, ig, ih, ii, ij, ik, a1, il, im, in, io, ip, iq, ir, el int32
	var is, it, iu, em, iv, iw, ix, en, eo, iy, iz, iA, iB, iC, iD, iE int32
	var ep, iF, iG, iH, iI, iJ, iK, iL, iM, iN, cP, iO, aI, eq, b2, ao int32
	var aJ, cQ, aK, aL, iP, b3, iQ, ap, iR, b4, b5, iS, b6, cR, a2, b7 int32
	var iT, er, cS, iU, iV, iW, iX, iY, b8, iZ, i0, i1, i2, b9, a3, es int32
	var et, i3, i4, i5, i6, i7, i8, i9, cT, ja, jb, ca, jc, cb, cc, jd int32
	var eu, je, jf, aM, jg, jh, ji, jj, cU, cV, jk, jl, ev, jm, ew, cW int32
	var jn, ex, ey, ez, eA, jo, jp, jq, jr, js, jt, cd, ju, jv, jw, eB int32
	var jx, a4, jy, jz, a5, jA, eC, eD, eE, eF, ac, ad, ae, jB, jC, jD int32
	var cX, jE, af, br, aN, aO, aP, bs, aQ, aR, jF, jG, eG, cY, cZ, eH int32
	var eI, eJ, c0, c1, bt, bu, jH, eK, jI, jJ, jK, ce, cf, cg, jL, c2 int32
	var jM, jN, jO, jP, jQ, aS, jR, jS, jT, jU, jV, jW, jX, bv, bw, a6 int32
	var ag, c3, eL, c4, jY, jZ, j0, j1, j2, j3, j4, bx, j5, j6, j7, ch int32
	var j8, eM, j9, ka, aT, kb, kc, by, kd, ke, eN, kf, ci, kg, kh, eO int32
	var eP, ki, kj, kk, c5, kl, c6, km, kn, ko, kp, kq, eQ, eR, kr, cj int32
	var ck, cl, cm, cn, ks, kt, ku, kv, kw, kx, aU, ky, kz, kA, eS, kB int32
	var eT, kC, kD, kE, eU, eV, a7, bz, c7, co, bA, kF, c8, eW, cp, cq int32
	var c9, da, kG, kH, kI, eX, aq, ah, ar, as, at, au, av, aw, ax, ay int32
	var az, kJ, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, kK, db, kL int32
	var e9, fa, fb, kM, dc, kN, kO, kP, kQ, kR, fc, kS, kT, aV, a8, kU int32
	var kV, kW, kX, kY, kZ, k0, cr, k1, k2, fd, k3, cs, k4, fe, k5, k6 int32
	var dd, k7, ff, k8, k9, fg, la, lb, lc, ld, le, lf, lg, lh, de, df int32
	var li, lj, lk, ll, lm, ln, fh, lo, lp, lq, lr, ls, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, lt, lu, lv, lw, lx, ly int32
	var C, lz, lA, lB int32
	H = 0
	fi = m.G1
	if fi == 2 {
		goto B
	}
	j = l0
	d = l1
	D = l2
	aA = l3
	e = l4
	a9 = l5
	g = l6
	dg = H
	dh = H
	di = H
	dj = H
	dk = H
	dl = H
	dm = H
	dn = H
	E = H
C:
	fD = m.G1
	if fD == 2 {
		goto D
	}
	k = H
E:
	fK = m.G1
	if fK == 0 {
		goto F
	}
	bB = a9
	c = dg
	aX = dh
	N = di
	aD = dj
	f = dk
	cv = dl
	aj = dm
	bC = dn
G:
	fM = m.G1
	dr = 0
	if base.B2i32(fM == dr)|base.B2i32(k == dr) != 0 {
		goto H
	}
	h = cv
I:
	fP = m.G1
	fQ = m.G1
	if fQ != 0 {
		goto J
	}
	bf = base.B2i32(h != 27874592)
K:
	if bf != 0 {
		goto L
	}
	ds = 1
M:
	if ds != 0 {
		goto N
	}
	aY = aA
O:
	fV = m.G1
	if fV != 0 {
		goto P
	}
	bD = base.B2i32(aD == 0)
Q:
	fW = m.G1
	if fW == 0 {
		goto R
	}
	bF = bD
	I = aX
	i = aD
S:
	fZ = m.G1
	if i != 0 {
		goto T
	}
	dx = 1
U:
	if dx != 0 {
		goto V
	}
	F = aY
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
	cz = bF
	cA = N
	aE = aj
Y:
	f6 = m.G1
	if f6 == 0 {
		goto Z
	}
	bi = cz
	bG = cA
aa:
	f9 = m.G1
	if f9 == 0 {
		goto ab
	}
	bH = bG
ac:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(k == 3) != 0 {
		goto ad
	}
ae:
	dR = bH
af:
	gM = m.G1
	if gM != 0 {
		goto ag
	}
	bO = c + 52
ah:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	bP = bi
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bk = bO
al:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(k == 5) != 0 {
		goto am
	}
	aZ = bP
an:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
	dX = I
	dY = bk
	dZ = aE
ap:
	l = aZ
	d0 = dX
	al = dY
	d1 = dZ
aq:
	g2 = m.G1
	if g2 == 0 {
		goto ar
	}
	bl = d0
	O = d1
	J = E
as:
	g4 = m.G1
	if g4 == 0 {
		goto at
	}
au:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(k == 6) != 0 {
		goto av
	}
	P = bl
aw:
	hK = m.G1
	if P != 0 {
		goto ax
	}
	ed = 1
ay:
	if ed != 0 {
		goto az
	}
	bm = F
aA:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	aG = al
aC:
	hR = m.G1
	if aG != 0 {
		goto aD
	}
	ee = 1
aE:
	if ee != 0 {
		goto aF
	}
	cN = bm
aG:
	hW = m.G1
	if hW == 0 {
		goto aH
	}
	eg = O
aI:
	Q = cN
	am = P
	K = aG
	bY = eg
aJ:
	hY = m.G1
	if hY == 0 {
		goto aK
	}
	bo = am
	bZ = bY
	b0 = J
aL:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(k == 9) != 0 {
		goto aM
	}
	b1 = g
aN:
	h6 = m.G1
	if b1 != 0 {
		goto aO
	}
	ej = 1
aP:
	if ej == 0 {
		X = Q
		G = l
		bp = b1
		Y = bo
		Z = K
		aa = bZ
		ab = b0
		goto e
	}
	R = Q
	S = l
	T = b1
	U = bo
	V = K
	L = bZ
	W = b0
c:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(k == 10) != 0 {
		goto aQ
	}
	cO = R
aR:
	ia = m.G1
	if ia == 0 {
		aq = d
		ah = cO
		ar = e
		as = S
		at = T
		au = U
		av = V
		aw = i
		ax = f
		ay = L
		az = W
		goto b
	}
	X = cO
	G = S
	bp = T
	Y = U
	Z = V
	aa = L
	ab = W
e:
	ib = m.G1
	if ib == 0 {
		goto aS
	}
	bq = bp
aT:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(k == 11) != 0 {
		goto aU
	}
aV:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(k == 12) != 0 {
		goto aW
	}
	cP = X
aX:
	iO = m.G1
	if iO == 0 {
		aq = d
		ah = cP
		ar = e
		as = G
		at = bq
		au = Y
		av = Z
		aw = i
		ax = f
		ay = aa
		az = ab
		goto b
	}
	aI = cP
	eq = G
	b2 = bq
	ao = Y
	aJ = Z
	cQ = i
	aK = aa
	aL = ab
aY:
	iP = m.G1
	if iP != 0 {
		goto aZ
	}
	b3 = base.B2i32(h == 0)
a0:
	iQ = m.G1
	if iQ == 0 {
		goto a1
	}
	cR = b3
	a2 = b2
	b7 = cQ
a2:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(k == 13) != 0 {
		goto a3
	}
	a4 = b7
a4:
	jy = m.G1
	if jy == 0 {
		goto a5
	}
	eE = cR
	eF = a4
a6:
	ac = eE
	ad = a2
	ae = eF
d:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(k == 14) != 0 {
		goto a7
	}
	cX = aI
a8:
	jE = m.G1
	if jE == 0 {
		aq = d
		ah = cX
		ar = e
		as = ac
		at = ad
		au = ao
		av = aJ
		aw = ae
		ax = f
		ay = aK
		az = aL
		goto b
	}
	af = cX
	br = ac
	aN = ad
	aO = ao
	aP = aJ
	bs = ae
	aQ = aK
	aR = aL
i:
	jF = m.G1
	if jF == 0 {
		goto a9
	}
	bt = br
	bu = bs
ba:
	jH = m.G1
	if jH == 0 {
		goto bb
	}
	ce = af
	cf = bt
	cg = aN
bc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(k == 15) != 0 {
		goto bd
	}
	eT = e
be:
	kC = m.G1
	if kC == 0 {
		goto bf
	}
	eU = ce
	eV = bu
bg:
	a7 = eU
	bz = eT
	c7 = cf
	co = cg
	bA = eV
m:
	kF = m.G1
	if kF == 0 {
		goto bh
	}
	cq = d
	c9 = c7
	da = f
bi:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(k == 16) != 0 {
		goto bj
	}
	eX = a7
bk:
	aq = cq
	ah = eX
	ar = bz
	as = c9
	at = co
	au = aO
	av = aP
	aw = bA
	ax = da
	ay = aQ
	az = aR
b:
	kJ = m.G1
	if kJ == 0 {
		goto bl
	}
	eY = aq
	eZ = ah
	e0 = ar
	e1 = as
	e2 = at
	e3 = au
	e4 = av
	e5 = aw
	e6 = ax
	e7 = ay
	e8 = az
bm:
	kK = m.G1
	if kK == 0 {
		goto bn
	}
	fa = eY
	fb = c
bo:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(k == 17) != 0 {
		goto bp
	}
bq:
	ls = m.G1
	if ls == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + -64
	fm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	fo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fu = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fv = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+40))
	fx = *(*int32)(unsafe.Add(a, uint32(B)+44))
	fy = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+52))
	fA = *(*int32)(unsafe.Add(a, uint32(B)+56))
	fB = *(*int32)(unsafe.Add(a, uint32(B)+60))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = fn
	d = fC
	D = fo
	aA = fp
	e = fq
	a9 = fr
	g = fs
	dg = ft
	dh = fu
	di = fv
	dj = fw
	dk = fx
	dl = fy
	dm = fz
	dn = fA
	E = fB
	goto C
a:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = A
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = z
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - -64
	m.StepsLeft = b
	return 0
D:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	k = fJ
	goto E
F:
	fL = m.G0
	aB = fL - 96
	m.G0 = aB
	aC = 1
	ai = 0
	do = a9 - aC
	switch do {
	case 0:
		goto bs
	case 1:
		goto bt
	case 2:
		ba = ai
		bb = ai
		bc = aC
		bd = aC
		aW = ai
		be = aC
		goto f
	case 3:
		goto bu
	default:
	}
	dq = 0
	ba = ai
	bb = ai
	bc = aC
	bd = dq
	aW = ai
	be = dq
f:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = 303130
	bB = aB + 4
	c = aB
	aX = ba
	N = bb
	aD = bc
	f = bd
	cv = aW
	aj = do
	bC = be
	goto G
bt:
	cu = 0
	dp = 8
	ba = dp
	bb = a9
	bc = cu
	bd = cu
	aW = dp
	be = cu
	goto f
bs:
	ct = 0
	ba = ai
	bb = a9
	bc = ct
	bd = ct
	aW = 4
	be = ct
	goto f
bu:
	ba = ai
	bb = 1
	bc = 0
	bd = aC
	aW = 4
	be = aC
	goto f
H:
	m.StepsLeft = b - 1
	fN = Fn10884(m, j, d, D, bB)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		n = d
		o = aA
		p = e
		q = bB
		r = g
		s = c
		t = aX
		u = N
		v = aD
		w = f
		x = cv
		y = aj
		z = E
		A = 0
		goto a
	}
	h = fN
	goto I
J:
	bf = bB
	goto K
L:
	ds = fP
	goto M
N:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(k == 1) != 0 {
		goto bv
	}
	cw = aA
bw:
	fU = m.G1
	if fU == 0 {
		aq = d
		ah = cw
		ar = e
		as = bf
		at = g
		au = aX
		av = N
		aw = aD
		ax = f
		ay = aj
		az = E
		goto b
	}
	aY = cw
	goto O
bv:
	m.StepsLeft = b - 1
	fS = Fn11421(m, j, d, D, aA, e, f, N, g)
	a = m.M
	b = m.StepsLeft
	dt = 1
	fT = m.G1
	if fT == dt {
		n = d
		o = aA
		p = e
		q = bf
		r = g
		s = c
		t = aX
		u = N
		v = aD
		w = f
		x = h
		y = aj
		z = E
		A = dt
		goto a
	}
	cw = fS
	goto bw
P:
	bD = bf
	goto Q
R:
	if bD != 0 {
		aI = aY
		eq = bD
		b2 = g
		ao = aX
		aJ = N
		cQ = aD
		aK = aj
		aL = E
		goto aY
	}
	if h != 0 {
		goto bx
	}
	du = 0
by:
	fY = base.B2i32(d == 0)
	if d == 0 {
		bE = fY
		goto n
	}
	cx = d & 3
	if cx != 0 {
		bE = cx
		goto n
	}
	bg = cx
	bh = d + 4
g:
	bF = bg
	I = bh
	i = du
	goto S
bx:
	fX = *(*int32)(unsafe.Add(a, uint32(h+8)))
	du = fX
	goto by
n:
	switch d {
	case 0:
		bg = bE
		bh = 28510708
		goto g
	default:
	case 2:
		goto bz
	case 6:
		goto bA
	}
	dv = d & 1
	if dv != 0 {
		goto bB
	}
	dw = 28512220
bC:
	bg = dv
	bh = dw
	goto g
bA:
	bg = bE
	bh = 28510704
	goto g
bz:
	bg = bE
	bh = 28510700
	goto g
bB:
	dw = 28510636
	goto bC
T:
	dx = fZ
	goto U
V:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(k == 2) != 0 {
		goto bD
	}
	cy = aY
bE:
	f3 = m.G1
	if f3 == 0 {
		aq = d
		ah = cy
		ar = e
		as = bF
		at = g
		au = I
		av = N
		aw = i
		ax = f
		ay = aj
		az = E
		goto b
	}
	F = cy
	goto W
bD:
	m.StepsLeft = b - 1
	f1 = Fn10988(m, j, d, D, aY, e, 0, f)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		n = d
		o = aY
		p = e
		q = bF
		r = g
		s = c
		t = I
		u = N
		v = i
		w = f
		x = h
		y = aj
		z = E
		A = 2
		goto a
	}
	cy = f1
	goto bE
X:
	dy = *(*int32)(unsafe.Add(a, uint32(i+8)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	cz = i
	cA = dy
	aE = base.B2i32(f5&15 != 11)
	goto Y
Z:
	if aE != 0 {
		l = cz
		d0 = I
		al = cA
		d1 = aE
		goto aq
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[58]))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = f8
	bG = f7
	goto aa
ab:
	if bG != 0 {
		dR = bG
		goto af
	}
	bH = c + 24
	goto ac
ad:
	bj = 0
	gb = m.G1
	if gb == 2 {
		goto bF
	}
	bJ = bH
	dz = bj
	dA = bj
	dB = bj
bG:
	gk = m.G1
	if gk == 2 {
		goto bH
	}
	dC = bj
bI:
	gs = m.G1
	if gs == 0 {
		goto bJ
	}
	dI = bj
	bL = dz
	dJ = dA
	bM = dB
bK:
	gw = m.G1
	if gw == 0 {
		goto bL
	}
	cD = dJ
bM:
	gz = m.G1
	dQ = 0
	if base.B2i32(gz == dQ)|base.B2i32(dC == dQ) != 0 {
		goto bN
	}
o:
	gB = m.G1
	if gB == 0 {
		goto bO
	}
p:
	gL = m.G1
	if gL == 1 {
		n = d
		o = F
		p = e
		q = bi
		r = g
		s = c
		t = I
		u = bH
		v = i
		w = f
		x = h
		y = aE
		z = E
		A = 3
		goto a
	}
	goto ae
bF:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(bI)))
	gh = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = gg
	dz = gj
	dA = gh
	dB = gi
	goto bG
bP:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cE
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bL
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	goto p
bH:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	dC = gr
	goto bI
bJ:
	gt = m.G0
	cB = gt - 16
	m.G0 = cB
	dD = *(*int32)(unsafe.Add(a, _consts[57]))
	dE = *(*int32)(unsafe.Add(a, _consts[58]))
	if dE != 0 {
		bK = dE
		goto q
	}
	m.StepsLeft = b - 1
	dF = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = dF
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	if dH == dG {
		bK = dG
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	bK = gu
q:
	gv = *(*int32)(unsafe.Add(a, uint32(dD+44)))
	dI = base.B2i32(bK != gv)
	bL = cB
	dJ = bK
	bM = dD
	goto bK
bL:
	if dI == 0 {
		goto bQ
	}
	dM = *(*int32)(unsafe.Add(a, _consts[58]))
	if dM != 0 {
		cC = dM
		goto r
	}
	m.StepsLeft = b - 1
	dN = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dN
	dO = 0
	dP = *(*int32)(unsafe.Add(a, uint32(dN+28)))
	if dP == dO {
		cC = dO
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dP+12)))
	cC = gy
r:
	cD = cC
	goto bM
bQ:
	dK = bM + 48
	gx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = gx + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL
	goto o
bN:
	cE = 0
	m.StepsLeft = b - 1
	Fn11488(m, cD, bM, cE, cE, bJ)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bP
	}
	goto o
bO:
	m.G0 = bL + 16
	goto p
ag:
	bO = dR
	goto ah
ai:
	dS = 1
	m.StepsLeft = b - 1
	gO = Fn11008(m, bi, D, dS, bO)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == dS {
		n = d
		o = F
		p = e
		q = bi
		r = g
		s = c
		t = I
		u = bO
		v = i
		w = f
		x = h
		y = aE
		z = E
		A = 4
		goto a
	}
	bP = gO
	goto aj
ak:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bk = gR
	goto al
am:
	dT = 1
	m.StepsLeft = b - 1
	gT = Fn11006(m, bk, D, bP, dT)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == dT {
		n = d
		o = F
		p = e
		q = bP
		r = g
		s = c
		t = I
		u = bk
		v = i
		w = f
		x = h
		y = aE
		z = E
		A = 5
		goto a
	}
	aZ = gT
	goto an
ao:
	gW = *(*int32)(unsafe.Add(a, _consts[58]))
	if gW == 0 {
		goto bR
	}
bS:
	bQ = 0
	if aZ == bQ {
		R = F
		S = aZ
		T = g
		U = I
		V = bk
		L = bQ
		W = E
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	dW = base.B2i32(bR == 0)
	if bR == 0 {
		R = F
		S = aZ
		T = g
		U = dW
		V = bR
		L = bQ
		W = E
		goto c
	}
	dX = dW
	dY = bR
	dZ = bQ
	goto ap
bR:
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	gX = *(*int32)(unsafe.Add(a, uint32(ak+184)))
	dU = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	if gX != dU {
		goto s
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak+188)))
	gZ = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if gY != gZ {
		goto s
	}
	m.StepsLeft = b - 1
	Fn10103(m, ak, dU)
	a = m.M
	b = m.StepsLeft
s:
	cF = ak + 48
	g0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	dV = g0 - 1
	*(*int32)(unsafe.Add(a, uint32(cF))) = dV
	*(*int32)(unsafe.Add(a, uint32(c+24))) = dV
	g1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if g1 == 0 {
		goto bT
	}
bU:
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(ak+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, ak+40)
	a = m.M
	b = m.StepsLeft
	goto bU
ar:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bl = l
	O = 0
	J = g3&15 - 7
	goto as
at:
	switch J {
	case 0:
		R = F
		S = l
		T = g
		U = bl
		V = al
		L = O
		W = J
		goto c
	default:
		Q = F
		am = bl
		K = al
		bY = O
		goto aJ
	case 4:
	}
	goto au
av:
	d2 = 2
	cG = 0
	g6 = m.G1
	if g6 == d2 {
		goto bV
	}
	bT = d2
	a0 = l
	d3 = cG
	d4 = cG
bW:
	hf = m.G1
	if hf == 2 {
		goto bX
	}
	cH = cG
bY:
	hm = m.G1
	if hm == 0 {
		goto bZ
	}
	bV = d3
	bW = d4
b0:
	hp = m.G1
	d5 = 0
	if base.B2i32(hp == d5)|base.B2i32(cH == d5) != 0 {
		goto b1
	}
	aF = bT
b2:
	hs = m.G1
	if hs == 0 {
		goto b3
	}
	cI = a0
	cJ = bW
b4:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(cH == 1) != 0 {
		goto b5
	}
	d7 = aF
b6:
	cK = d7
t:
	hz = m.G1
	if hz == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hJ = m.G1
	if hJ == 1 {
		n = d
		o = F
		p = e
		q = l
		r = g
		s = c
		t = bl
		u = al
		v = i
		w = f
		x = h
		y = O
		z = J
		A = 6
		goto a
	}
	P = ec
	goto aw
bV:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 16
	ha = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(bS)))
	hc = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	he = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = hb
	a0 = he
	d3 = hc
	d4 = hd
	goto bW
v:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = eb
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = d8
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ea
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 16
	ec = 0
	goto u
bX:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	cH = hl
	goto bY
bZ:
	hn = m.G0
	bU = hn - 16
	m.G0 = bU
	ho = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ho
	bV = bU
	bW = bU + 12
	goto b0
b1:
	m.StepsLeft = b - 1
	hq = Fn11009(m, bT, a0, bW)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		d8 = bT
		d9 = a0
		ea = bW
		eb = 0
		goto v
	}
	aF = hq
	goto b2
b3:
	if aF == 0 {
		goto b8
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if ht != 0 {
		cK = aF
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	cI = hv
	cJ = hu
	goto b4
b8:
	cK = 0
	goto t
b5:
	m.StepsLeft = b - 1
	hx = Fn10889(m, aF, cI, cJ)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	hy = m.G1
	if hy == d6 {
		d8 = aF
		d9 = cI
		ea = cJ
		eb = d6
		goto v
	}
	d7 = hx
	goto b6
b7:
	m.G0 = bV + 16
	ec = cK
	goto u
ax:
	ed = hK
	goto ay
az:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(k == 7) != 0 {
		goto b9
	}
	cL = F
ca:
	hO = m.G1
	if hO == 0 {
		aq = d
		ah = cL
		ar = e
		as = l
		at = g
		au = P
		av = al
		aw = i
		ax = f
		ay = O
		az = J
		goto b
	}
	bm = cL
	goto aA
b9:
	m.StepsLeft = b - 1
	hM = Fn10988(m, j, d, D, F, e, 0, f)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		n = d
		o = F
		p = e
		q = l
		r = g
		s = c
		t = P
		u = al
		v = i
		w = f
		x = h
		y = O
		z = J
		A = 7
		goto a
	}
	cL = hM
	goto ca
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(P+8)))
	aG = hQ
	goto aC
aD:
	ee = hR
	goto aE
aF:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(k == 8) != 0 {
		goto cb
	}
	cM = bm
cc:
	hV = m.G1
	if hV == 0 {
		aq = d
		ah = cM
		ar = e
		as = l
		at = g
		au = P
		av = aG
		aw = i
		ax = f
		ay = O
		az = J
		goto b
	}
	cN = cM
	goto aG
cb:
	m.StepsLeft = b - 1
	hT = Fn10988(m, j, d, D, bm, e, 0, f)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		n = d
		o = bm
		p = e
		q = l
		r = g
		s = c
		t = P
		u = aG
		v = i
		w = f
		x = h
		y = O
		z = J
		A = 8
		goto a
	}
	cM = hT
	goto cc
aH:
	ef = 0
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if hX&15 == 7 {
		R = cN
		S = l
		T = g
		U = P
		V = aG
		L = ef
		W = J
		goto c
	}
	eg = ef
	goto aI
aK:
	hZ = *(*int32)(unsafe.Add(a, uint32(am)))
	an = int32(uint32(hZ)>>18) & 3
	if an == 1 {
		X = Q
		G = l
		bp = g
		Y = am
		Z = K
		aa = bY
		ab = an
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(K+32)))
	if h0 == 2961 {
		X = Q
		G = l
		bp = g
		Y = am
		Z = K
		aa = bY
		ab = an
		goto e
	}
	eh = 1
	switch an - 2 {
	case 0:
		R = Q
		S = l
		T = g
		U = am
		V = K
		L = eh
		W = an
		goto c
	case 1:
	default:
		X = Q
		G = l
		bp = g
		Y = am
		Z = K
		aa = eh
		ab = an
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if aH == 0 {
		bn = aH
		goto j
	}
	if aH&3 != 0 {
		bn = aH
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if h1&31 != 28 {
		bn = aH
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bn = h2
j:
	ei = 2
	if g == 10 {
		R = Q
		S = l
		T = g
		U = bn
		V = K
		L = ei
		W = an
		goto c
	}
	bo = bn
	bZ = ei
	b0 = an
	goto aL
aM:
	m.StepsLeft = b - 1
	h4 = Fn7645(m, g, bo)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		n = d
		o = Q
		p = e
		q = l
		r = g
		s = c
		t = bo
		u = K
		v = i
		w = f
		x = h
		y = bZ
		z = b0
		A = 9
		goto a
	}
	b1 = h4
	goto aN
aO:
	ej = h6
	goto aP
aQ:
	m.StepsLeft = b - 1
	h8 = Fn10988(m, j, d, D, R, e, L, f)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		n = d
		o = R
		p = e
		q = S
		r = T
		s = c
		t = U
		u = V
		v = i
		w = f
		x = h
		y = L
		z = W
		A = 10
		goto a
	}
	cO = h8
	goto aR
aS:
	ek = base.B2i32(G == i)
	if G == i {
		af = X
		br = G
		aN = ek
		aO = Y
		aP = Z
		bs = i
		aQ = aa
		aR = ab
		goto i
	}
	bq = ek
	goto aT
aU:
	id = m.G1
	if id == 2 {
		goto cd
	}
	a1 = j
ce:
	il = m.G1
	if il == 2 {
		goto cf
	}
	el = 0
cg:
	is = m.G1
	if is == 0 {
		goto ch
	}
ci:
	ix = m.G1
	en = 0
	if base.B2i32(ix == en)|base.B2i32(el == en) != 0 {
		goto cj
	}
ck:
	iz = m.G1
	if iz == 0 {
		goto cl
	}
k:
	iK = m.G1
	if iK == 1 {
		n = d
		o = X
		p = e
		q = G
		r = bq
		s = c
		t = Y
		u = Z
		v = i
		w = f
		x = h
		y = aa
		z = ab
		A = 11
		goto a
	}
	goto aV
cd:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	a1 = ik
	goto ce
cm:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = eo
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	ep = 4
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + ep
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = a1
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + ep
	goto k
cf:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	el = ir
	goto cg
ch:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(a1+84))))
	if it&2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	iu = Fn5708(m, a1)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto k
	}
	em = a1 + 84
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	iw = iv | 2
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(iw)
	goto ci
cj:
	eo = 0
	m.StepsLeft = b - 1
	Fn10842(m, a1, eo)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto cm
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	iM = Fn10909(m, j, d, D, X, e, G, f)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		n = d
		o = X
		p = e
		q = G
		r = bq
		s = c
		t = Y
		u = Z
		v = i
		w = f
		x = h
		y = aa
		z = ab
		A = 12
		goto a
	}
	cP = iM
	goto aX
aZ:
	b3 = eq
	goto a0
a1:
	if b3 != 0 {
		ac = b3
		ad = b2
		ae = cQ
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+8)))
	iR = base.B2i32(ap == 0)
	if ap == 0 {
		ac = iR
		ad = b2
		ae = ap
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	b5 = base.B2i32(b4 == 0)
	if b4 == 0 {
		ac = b4
		ad = b5
		ae = ap
		goto d
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	b6 = iS&15 - 7
	switch b6 {
	case 0:
		ac = b6
		ad = b5
		ae = ap
		goto d
	default:
		af = aI
		br = b6
		aN = b5
		aO = ao
		aP = aJ
		bs = ap
		aQ = aK
		aR = aL
		goto i
	case 4:
	}
	cR = b6
	a2 = b5
	b7 = ap
	goto a2
a3:
	er = 2
	cS = 0
	iU = m.G1
	if iU == er {
		goto cn
	}
	b9 = er
	a3 = b7
	es = cS
	et = cS
co:
	i3 = m.G1
	if i3 == 2 {
		goto cp
	}
	cT = cS
cq:
	ja = m.G1
	if ja == 0 {
		goto cr
	}
	cb = es
	cc = et
cs:
	jd = m.G1
	eu = 0
	if base.B2i32(jd == eu)|base.B2i32(cT == eu) != 0 {
		goto ct
	}
	aM = b9
cu:
	jg = m.G1
	if jg == 0 {
		goto cv
	}
	cU = a3
	cV = cc
cw:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(cT == 1) != 0 {
		goto cx
	}
	ew = aM
cy:
	cW = ew
w:
	jn = m.G1
	if jn == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jx = m.G1
	if jx == 1 {
		n = d
		o = aI
		p = e
		q = cR
		r = a2
		s = c
		t = ao
		u = aJ
		v = b7
		w = f
		x = h
		y = aK
		z = aL
		A = 13
		goto a
	}
	a4 = eB
	goto a4
cn:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 16
	iY = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = iZ
	a3 = i2
	es = i0
	et = i1
	goto co
y:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = eA
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ex
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ez
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 16
	eB = 0
	goto x
cp:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	cT = i9
	goto cq
cr:
	jb = m.G0
	ca = jb - 16
	m.G0 = ca
	jc = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = jc
	cb = ca
	cc = ca + 12
	goto cs
ct:
	m.StepsLeft = b - 1
	je = Fn11009(m, b9, a3, cc)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		ex = b9
		ey = a3
		ez = cc
		eA = 0
		goto y
	}
	aM = je
	goto cu
cv:
	if aM == 0 {
		goto cA
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if jh != 0 {
		cW = aM
		goto w
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	cU = jj
	cV = ji
	goto cw
cA:
	cW = 0
	goto w
cx:
	m.StepsLeft = b - 1
	jl = Fn10889(m, aM, cU, cV)
	a = m.M
	b = m.StepsLeft
	ev = 1
	jm = m.G1
	if jm == ev {
		ex = aM
		ey = cU
		ez = cV
		eA = ev
		goto y
	}
	ew = jl
	goto cy
cz:
	m.G0 = cb + 16
	eB = cW
	goto x
a5:
	jz = base.B2i32(a4 == 0)
	if a4 == 0 {
		ac = jz
		ad = a2
		ae = a4
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	jA = base.B2i32(a5 == 0)
	if a5 == 0 {
		ac = jA
		ad = a2
		ae = a5
		goto d
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	eD = base.B2i32(eC&15 != 7)
	if eC&15 != 7 {
		af = aI
		br = eD
		aN = a2
		aO = ao
		aP = aJ
		bs = a5
		aQ = aK
		aR = aL
		goto i
	}
	eE = eD
	eF = a5
	goto a6
a7:
	m.StepsLeft = b - 1
	jC = Fn10988(m, j, d, D, aI, e, ao, f)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		n = d
		o = aI
		p = e
		q = ac
		r = ad
		s = c
		t = ao
		u = aJ
		v = ae
		w = f
		x = h
		y = aK
		z = aL
		A = 14
		goto a
	}
	cX = jC
	goto a8
a9:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if jG&2 == 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	if bC != 0 {
		goto cD
	}
	c1 = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c1
	bt = base.B2i32(af < 129)
	bu = c1
	goto ba
cB:
	eG = j + 104
	m.StepsLeft = b - 1
	Fn10201(m, eG)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(eG)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+100)))
	if uint32(cY) < uint32(cZ) {
		goto cF
	}
	eH = (cY-cZ)>>2 + 1
cG:
	eI = *(*int32)(unsafe.Add(a, uint32(j+108)))
	eJ = int32(uint32(eI) >> 2)
	if eJ == 0 {
		goto cH
	}
	if uint32(eI) < 8196 {
		goto cI
	}
	c0 = base.B2i32(uint32(eJ-2048) < uint32(eH))
z:
	if c0 != 0 {
		eY = d
		eZ = af
		e0 = e
		e1 = br
		e2 = aN
		e3 = aO
		e4 = aP
		e5 = bs
		e6 = f
		e7 = aQ
		e8 = aR
		goto bm
	}
	goto cC
cF:
	eH = (cZ - cY) >> 2
	goto cG
cH:
	c0 = 0
	goto z
cI:
	c0 = 1
	goto z
cD:
	c1 = 64
	goto cE
bb:
	if bt != 0 {
		a7 = af
		bz = e
		c7 = bt
		co = aN
		bA = bu
		goto m
	}
	eK = 8
	jI = *(*int32)(unsafe.Add(a, uint32(h+eK)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI+eK)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if jK&15 != 0 {
		a7 = af
		bz = e
		c7 = bt
		co = aN
		bA = bu
		goto m
	}
	ce = c + 80
	cf = c + 88
	cg = c + 92
	goto bc
bd:
	c2 = 0
	jM = m.G1
	if jM == 2 {
		goto cJ
	}
	bv = ce
	bw = e
	a6 = cf
	ag = cg
	c3 = f
	eL = c2
	c4 = c2
cK:
	jY = m.G1
	if jY == 2 {
		goto cL
	}
	bx = c2
cM:
	j5 = m.G1
	if j5 == 0 {
		goto cN
	}
	ch = eL
cO:
	j8 = m.G1
	eM = 0
	if base.B2i32(j8 == eM)|base.B2i32(bx == eM) != 0 {
		goto cP
	}
	aT = ch
cQ:
	kb = m.G1
	if kb == 0 {
		goto cR
	}
	by = c4
cS:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(bx == 1) != 0 {
		goto cT
	}
	ci = bw
cU:
	kg = m.G1
	kh = m.G1
	if kh != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = aT
	*(*int32)(unsafe.Add(a, uint32(ag))) = 2
	eO = base.B2i32(c3 == 0)
cW:
	if eO != 0 {
		goto cX
	}
	eP = 1
cY:
	if eP != 0 {
		goto cZ
	}
	c6 = ag
c0:
	km = m.G1
	if km == 0 {
		goto c1
	}
c2:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(bx == 3) != 0 {
		goto c3
	}
	eQ = c6
c4:
	eR = eQ
c5:
	kr = m.G1
	if kr == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kB = m.G1
	if kB == 1 {
		n = d
		o = ce
		p = e
		q = cf
		r = cg
		s = c
		t = aO
		u = aP
		v = bu
		w = f
		x = h
		y = aQ
		z = aR
		A = 15
		goto a
	}
	eT = eS
	goto be
cJ:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 28
	jQ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(aS)))
	jS = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	jW = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	jX = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bv = jR
	bw = jX
	a6 = jS
	ag = jT
	c3 = jU
	eL = jV
	c4 = jW
	goto cK
h:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = cn
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = cm
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 28
	eS = 0
	goto A
cL:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	bx = j4
	goto cM
cN:
	j6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = j6 | 1
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ch = j7
	goto cO
cP:
	m.StepsLeft = b - 1
	j9 = Fn4018(m, ch)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		cj = bw
		ck = ag
		cl = ch
		cm = c4
		cn = 0
		goto h
	}
	aT = j9
	goto cQ
cR:
	kc = *(*int32)(unsafe.Add(a, uint32(ag)))
	by = kc
	goto cS
cT:
	m.StepsLeft = b - 1
	ke = Fn4033(m, aT, bw, by)
	a = m.M
	b = m.StepsLeft
	eN = 1
	kf = m.G1
	if kf == eN {
		cj = bw
		ck = ag
		cl = aT
		cm = by
		cn = eN
		goto h
	}
	ci = ke
	goto cU
cV:
	eO = ci
	goto cW
cX:
	eP = kg
	goto cY
cZ:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(bx == 2) != 0 {
		goto c7
	}
	c5 = ag
c8:
	kl = m.G1
	if kl == 0 {
		eR = c5
		goto c5
	}
	c6 = c5
	goto c0
c7:
	m.StepsLeft = b - 1
	kj = Fn4034(m, aT)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		cj = ci
		ck = ag
		cl = aT
		cm = by
		cn = 2
		goto h
	}
	c5 = kj
	goto c8
c1:
	kn = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = kn | 64
	goto c2
c3:
	m.StepsLeft = b - 1
	kp = Fn6000(m)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		cj = ci
		ck = c6
		cl = aT
		cm = by
		cn = 3
		goto h
	}
	eQ = kp
	goto c4
c6:
	*(*int32)(unsafe.Add(a, uint32(bv+4))) = eR
	eS = bv
	goto A
bf:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	eU = kE
	eV = kD
	goto bg
bh:
	c8 = j + 80
	eW = *(*int32)(unsafe.Add(a, uint32(c8)))
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(c8))) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+73)) = cp
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 44
	cq = c + 52
	c9 = c8
	da = eW
	goto bi
bj:
	m.StepsLeft = b - 1
	kH = Fn10990(m, j, cq, bz)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		n = cq
		o = a7
		p = bz
		q = c9
		r = co
		s = c
		t = aO
		u = aP
		v = bA
		w = da
		x = h
		y = aQ
		z = aR
		A = 16
		goto a
	}
	eX = kH
	goto bk
bl:
	m.G0 = c + 96
	m.StepsLeft = b
	return ah
bn:
	db = j + 84
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	e9 = kL | 2
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(e9)
	fa = e9
	fb = db
	goto bo
bp:
	dc = 0
	kN = m.G1
	if kN == 2 {
		goto c9
	}
	aV = j
	a8 = dc
da:
	kU = m.G1
	if kU == 2 {
		goto db
	}
	cr = dc
dc:
	k1 = m.G1
	if k1 == 0 {
		goto dd
	}
	fd = dc
de:
	k3 = m.G1
	if k3 == 0 {
		goto df
	}
	cs = a8
dg:
	k4 = m.G1
	fe = 0
	if base.B2i32(k4 == fe)|base.B2i32(cr == fe) != 0 {
		goto dh
	}
di:
	k6 = m.G1
	if k6 == 0 {
		goto dj
	}
	dd = cs
dk:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(cr == 1) != 0 {
		goto dl
	}
dm:
	k9 = m.G1
	if k9 == 0 {
		goto dn
	}
	fg = dd
do:
	la = m.G1
	if la == 0 {
		goto dp
	}
dq:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(cr == 2) != 0 {
		goto dr
	}
ds:
	lh = m.G1
	if lh == 0 {
		goto dt
	}
du:
	lr = m.G1
	if lr == 1 {
		n = fa
		o = eZ
		p = e0
		q = e1
		r = e2
		s = fb
		t = e3
		u = e4
		v = e5
		w = e6
		x = h
		y = e7
		z = e8
		A = 17
		goto a
	}
	goto bq
c9:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 8
	kR = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(fc)))
	kT = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	aV = kS
	a8 = kT
	goto da
l:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = df
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = aV
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = de
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 8
	goto du
db:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	cr = k0
	goto dc
dd:
	m.StepsLeft = b - 1
	k2 = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	fd = k2
	goto de
df:
	if fd != 0 {
		dd = a8
		goto dk
	}
	if 2 <= uint32(a8) {
		fg = a8
		goto do
	}
	cs = a8 ^ 1
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn10843(m, aV, cs)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		de = cs
		df = 0
		goto l
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	Fn5113(m, 25329724, 0)
	a = m.M
	b = m.StepsLeft
	ff = 1
	k8 = m.G1
	if k8 == ff {
		de = dd
		df = ff
		goto l
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	lb = 2
	*(*uint8)(unsafe.Add(a, uint32(aV+84))) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(aV+28)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc+16)))
	le = *(*int32)(unsafe.Add(a, uint32(ld+216)))
	*(*int32)(unsafe.Add(a, uint32(aV+76))) = le
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn10844(m, aV, 6)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		de = fg
		df = 2
		goto l
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12105(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d8, d9, ea, eb, ec, f, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var d, cy, cz, bw, bx, by, cA, bz, bA, bB, bC, bD, bE, bF, bG, cB int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, eC, eD, eE, eF, eG, eH, eI int32
	var o, eJ, eK, aP, cC, cD, cE, bQ, b, ag, bR, eL, cF, eM, eN, h int32
	var i, j, k, l, n, p, q, r, s, t, u, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, eO, cP, bS, bT, as, Z, aa, ab, ac, ad, ae, eP int32
	var cQ, T, at, eQ, cR, bU, eR, cS, eS, cT, eT, cU, aQ, aR, aD, eU int32
	var cV, eV, eW, bV, cW, cX, bW, bX, bY, eX, eY, eZ, aS, cY, cZ, c0 int32
	var aT, aE, aF, e0, aG, e1, c1, c2, U, c3, c4, c5, c6, c7, c8, e2 int32
	var e3, c9, da, e4, db, dc, e5, dd, de, e6, df, dg, dh, aU, aV, au int32
	var av, V, W, X, Y, e7, bZ, e8, e9, fa, fb, fc, ah, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, aW, b0, b1, b2, b3, b4, b5, b6, di, fm int32
	var fn, fo, fp, fq, fr, fs, dj, ft, dk, aq, dl, fu, fv, b7, dm, dn int32
	var aX, fw, do, fx, fy, dp, af, fz, fA, fB, fC, fD, fE, fF, fG, ai int32
	var fH, fI, fJ, dq, fK, S, fL, fM, ar, fN, aH, dr, b8, ds, aI, aY int32
	var aZ, fO, fP, fQ, b9, ca, aw, fR, dt, a0, aJ, fS, du, a1, fT, fU int32
	var fV, a2, dv, fW, dw, dx, dy, ax, dz, a3, fX, a4, fY, dA, a5, fZ int32
	var f0, dB, dC, f1, dD, aK, ay, az, aA, aB, f2, f3, f4, dE, dF, dG int32
	var dH, cb, aj, ak, al, am, an, ao, ap, f5, f6, a6, f7, aC, a7, f8 int32
	var cc, f9, ga, aL, gb, gc, gd, dI, a8, ge, a9, gf, aM, gg, gh, gi int32
	var dJ, gj, dK, gk, aN, aO, ba, gl, gm, gn, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, gp, dU, dV, bb, bc, bd, be, bf, bg, bh, bi, bj, gq int32
	var gr, gs, dW, cd, dX, ce, cf, cg, ch, ci, cj, gt, dY, gu, bk, bl int32
	var gv, gw, gx, dZ, d0, ck, cl, cm, bm, bn, bo, bp, bq, br, gy, bs int32
	var bt, bu, gz, gA, gB, cn, gC, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var gD, d1, gE, gF, gG, gH, gI, gJ, gK, d2, gL, gM, gN, gO, gP, gQ int32
	var gR, d3, gS, gT, cx, gU, d4, d5, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var d6, g3, g4, g5, g6, g7, g8, g9, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, ha, hb int32
	var hc, hd, he, hf, g, hg, hh, hi int32
	var hj, d7, hk, bv, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	_ = gV
	e = 0
	d8 = m.G1
	if d8 == 2 {
		goto i
	}
	d = l0
	cy = e
	cz = e
	bw = e
	bx = e
	by = e
	cA = e
	bz = e
	bA = e
	bB = e
	bC = e
	bD = e
	bE = e
	bF = e
	bG = e
	cB = e
	bH = e
	bI = e
	bJ = e
	bK = e
	bL = e
	bM = e
	bN = e
	bO = e
	bP = e
j:
	eC = m.G1
	if eC == 2 {
		goto k
	}
	o = e
l:
	eJ = m.G1
	if eJ == 0 {
		goto m
	}
	bQ = cy
	b = cz
	ag = cA
	bR = cB
n:
	eL = m.G1
	cF = 0
	if base.B2i32(eL == cF)|base.B2i32(o == cF) != 0 {
		goto o
	}
p:
	eN = m.G1
	if eN == 0 {
		goto q
	}
	h = bz
	i = bA
	j = bB
	k = bC
	l = bD
	n = bE
	p = bG
	q = bH
	r = bI
	s = bJ
	t = bK
	u = bL
r:
	cG = bQ
	cH = bw
	cI = bx
	cJ = by
	cK = bF
	cL = bM
	cM = bN
	cN = bO
	cO = bP
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eO = m.G1
	if eO != 0 {
		goto t
	}
	cP = 0
u:
	bS = cG
	bT = cH
	as = cP
	Z = cJ
	aa = cK
	ab = cL
	ac = cM
	ad = cN
	ae = cO
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = m.G1
	if eP == 0 {
		goto v
	}
	T = bS
	at = bT
w:
	eQ = m.G1
	if eQ == 0 {
		goto x
	}
	aQ = T
	aR = at
	aD = as
y:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
A:
	eW = m.G1
	if eW == 0 {
		goto B
	}
	cW = aQ
	cX = aR
	bW = aD
C:
	bX = cW
	bY = cX
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	eZ = m.G1
	if eZ == 0 {
		goto G
	}
	cZ = bX
	c0 = bY
H:
	aT = cZ
	aE = c0
	aF = bW
d:
	e0 = m.G1
	if e0 != 0 {
		goto I
	}
	aG = aT - 154
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
L:
	c1 = aG
	c2 = aE
	U = aF
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	aU = c1
	aV = c2
	au = c3
	av = c4
	V = c5
	W = c6
	X = c7
	Y = c8
O:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(o == 3) != 0 {
		goto P
	}
	S = aU
Q:
	fL = m.G1
	if fL == 0 {
		goto R
	}
	ar = aV
S:
	fN = m.G1
	if fN == 0 {
		goto T
	}
	aI = ar
	aY = au
	aZ = av
U:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(o == 4) != 0 {
		goto V
	}
W:
	fQ = m.G1
	if fQ == 0 {
		aK = S
		ay = aI
		az = U
		aA = aY
		aB = aZ
		goto b
	}
	b9 = aI
	ca = aY
	aw = aZ
X:
	fR = m.G1
	if fR == 0 {
		goto Y
	}
	a0 = b9
	aJ = ca
Z:
	fS = m.G1
	if fS == 0 {
		goto aa
	}
	a1 = a0
ab:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(o == 5) != 0 {
		goto ac
	}
ad:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	dw = a1
	dx = U
	dy = aJ
af:
	ax = dw
	dz = dx
	a3 = dy
ag:
	fX = m.G1
	if fX != 0 {
		goto ah
	}
	a4 = base.B2i32(ax&31 == 0)
ai:
	fY = m.G1
	if fY == 0 {
		goto aj
	}
	a5 = a4
ak:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(o == 6) != 0 {
		goto al
	}
am:
	dB = S
	dC = a5
an:
	f1 = m.G1
	if f1 != 0 {
		goto ao
	}
	dD = 0
ap:
	aK = dB
	ay = ax
	az = dD
	aA = a3
	aB = aw
b:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(o == 7) != 0 {
		goto aq
	}
ar:
	f4 = m.G1
	if f4 == 0 {
		goto as
	}
	dG = aK
at:
	dH = dG
	cb = ay
	aj = az
	ak = aA
	al = aB
	am = V
	an = W
	ao = X
	ap = Y
au:
	f5 = m.G1
	if f5 == 0 {
		goto av
	}
	a6 = dH
aw:
	f7 = m.G1
	if f7 == 0 {
		goto ax
	}
	aC = a6
	a7 = cb
ay:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(o == 8) != 0 {
		goto az
	}
	aL = a7
aA:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(o == 9) != 0 {
		goto aB
	}
aC:
	gd = m.G1
	if gd == 0 {
		goto aD
	}
	dI = aC
	a8 = aL
aE:
	ge = m.G1
	if ge != 0 {
		goto aF
	}
	a9 = base.B2i32(aj == 0)
aG:
	gf = m.G1
	if gf == 0 {
		goto aH
	}
	aM = a9
aI:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(o == 10) != 0 {
		goto aJ
	}
aK:
	gi = m.G1
	if gi == 0 {
		cG = aM
		cH = a8
		cI = aj
		cJ = ak
		cK = al
		cL = am
		cM = an
		cN = ao
		cO = ap
		goto s
	}
	dJ = aM
aL:
	gj = m.G1
	if gj == 0 {
		goto aM
	}
	aN = dJ
	aO = a8
	ba = aj
aN:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(o == 11) != 0 {
		goto aO
	}
aP:
	gn = m.G1
	if gn == 0 {
		goto aQ
	}
	dL = aN
	dM = aO
	dN = ba
	dO = ak
	dP = al
	dQ = am
	dR = an
	dS = ao
	dT = ap
aR:
	gp = m.G1
	if gp == 0 {
		goto aS
	}
	dV = dL
aT:
	bb = dV
	bc = dM
	bd = dN
	be = dO
	bf = dP
	bg = dQ
	bh = dR
	bi = dS
	bj = dT
aU:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(o == 12) != 0 {
		goto aV
	}
aW:
	gs = m.G1
	if gs == 0 {
		ck = bb
		cl = bc
		cm = bd
		bm = be
		bn = bf
		bo = bg
		bp = bh
		bq = bi
		br = bj
		goto e
	}
	dW = bb
	cd = bc
	dX = bd
	ce = be
	cf = bf
	cg = bg
	ch = bh
	ci = bi
	cj = bj
aX:
	gt = m.G1
	if gt == 0 {
		goto aY
	}
	bk = dW
	bl = dX
aZ:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(o == 13) != 0 {
		goto a0
	}
a1:
	gx = m.G1
	if gx == 0 {
		goto a2
	}
	d0 = bl
a3:
	ck = bk
	cl = cd
	cm = d0
	bm = ce
	bn = cf
	bo = cg
	bp = ch
	bq = ci
	br = cj
e:
	gy = m.G1
	if gy == 0 {
		goto a4
	}
	bs = ck
	bt = cl
	bu = cm
a5:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(o == 14) != 0 {
		goto a6
	}
	cn = bs
a7:
	gC = m.G1
	if gC == 0 {
		goto a8
	}
	co = cn
	cp = bt
	cq = bu
	cr = bm
	cs = bn
	ct = bo
	cu = bp
	cv = bq
	cw = br
f:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(o == 15) != 0 {
		goto a9
	}
ba:
	g9 = m.G1
	if g9 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 100
	ec = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+36))
	el = *(*int32)(unsafe.Add(a, uint32(f)+40))
	em = *(*int32)(unsafe.Add(a, uint32(f)+44))
	en = *(*int32)(unsafe.Add(a, uint32(f)+48))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+56))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+60))
	er = *(*int32)(unsafe.Add(a, uint32(f)+64))
	es = *(*int32)(unsafe.Add(a, uint32(f)+68))
	et = *(*int32)(unsafe.Add(a, uint32(f)+72))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+76))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+92))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+96))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ed
	cy = eA
	cz = eB
	bw = ee
	bx = ef
	by = eg
	cA = eh
	bz = ei
	bA = ej
	bB = ek
	bC = el
	bD = em
	bE = en
	bF = ep
	bG = eo
	cB = eq
	bH = er
	bI = es
	bJ = et
	bK = eu
	bL = ev
	bM = ew
	bN = ex
	bO = ey
	bP = ez
	goto j
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = R
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = Q
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 100
	m.StepsLeft = c
	return 0
k:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	o = eI
	goto l
m:
	eK = m.G0
	aP = eK - 128
	m.G0 = aP
	cC = d + 204
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aP)+96)) = cD
	cE = d + 196
	hj = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(aP)+88)) = hj
	bQ = cD
	b = aP
	ag = cE
	bR = cC
	goto n
o:
	m.StepsLeft = c - 1
	Fn11987(m, d)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		v = bQ
		w = bw
		x = bx
		y = by
		z = bz
		A = bA
		B = bB
		C = bC
		D = bD
		E = bE
		F = bF
		G = bG
		H = bH
		I = bI
		J = bJ
		K = bK
		L = bL
		N = bM
		O = bN
		P = bO
		Q = bP
		R = 0
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	h = d + 276
	i = d + 4
	j = d + 156
	k = d + 416
	l = d + 172
	n = d + 28
	p = d + 420
	q = d + 192
	r = d + 184
	s = d + 188
	t = d + 200
	u = d + 477
	goto r
t:
	cP = cI
	goto u
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	T = cQ
	at = cQ - 155
	goto w
x:
	switch at {
	case 0:
		bU = at
		goto bc
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		aT = T
		aE = at
		aF = as
		goto d
	case 12:
		cW = T
		cX = at
		bW = as
		goto C
	default:
	}
	cR = base.B2i32(T != 1)
	if T != 1 {
		aT = T
		aE = cR
		aF = as
		goto d
	}
	bU = cR
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	hk = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hk
	cS = base.B2i32(T == 155)
	if T == 155 {
		bb = T
		bc = bU
		bd = cS
		be = Z
		bf = aa
		bg = ab
		bh = ac
		bi = ad
		bj = ae
		goto aU
	}
	eS = base.B2i32(T != 1)
	if T != 1 {
		dW = eS
		cd = bU
		dX = cS
		ce = Z
		cf = aa
		cg = ab
		ch = ac
		ci = ad
		cj = ae
		goto aX
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eT = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aQ = cU - cT
	aR = cU
	aD = cT - eT
	goto y
z:
	m.StepsLeft = c - 1
	Fn11682(m, i, h, aD, aQ, 183)
	a = m.M
	c = m.StepsLeft
	cV = 1
	eV = m.G1
	if eV == cV {
		v = aQ
		w = aR
		x = aD
		y = Z
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aa
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = ab
		O = ac
		P = ad
		Q = ae
		R = cV
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d+192)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	ck = bV
	cl = aR
	cm = aD
	bm = Z
	bn = aa
	bo = ab
	bp = ac
	bq = ad
	br = ae
	goto e
E:
	m.StepsLeft = c - 1
	Fn11987(m, d)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		v = bX
		w = bY
		x = bW
		y = Z
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aa
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = ab
		O = ac
		P = ad
		Q = ae
		R = 2
		goto a
	}
	goto F
G:
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = base.B2i32(aS == 167)
	if aS == 167 {
		bX = aS
		bY = cY
		goto D
	}
	cZ = aS
	c0 = cY
	goto H
I:
	aG = aT
	goto J
K:
	switch aG {
	case 0:
	case 1:
		dL = aG
		dM = aE
		dN = aF
		dO = Z
		dP = aa
		dQ = ab
		dR = ac
		dS = ad
		dT = ae
		goto aR
	default:
		dH = aG
		cb = aE
		aj = aF
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		goto au
	}
	goto L
N:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	c9 = 1
	da = e3 + c9
	*(*int32)(unsafe.Add(a, uint32(n))) = da
	e4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	dc = e4 - db
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	dd = db - e5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dd
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	hl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	hm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	hn = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hn
	df = 32
	if de == c9 {
		goto bd
	}
	dg = 0
be:
	if de == 255 {
		goto bf
	}
	dh = dg
bg:
	aU = dh
	aV = da
	au = e6
	av = b + 40
	V = b + df
	W = b + 24
	X = b + 16
	Y = b + 8
	goto O
bd:
	dg = 18
	goto be
bf:
	dh = df
	goto bg
P:
	bZ = 0
	e8 = m.G1
	if e8 == 2 {
		goto bh
	}
	aW = au
	b0 = aV
	b1 = aU
	b2 = av
	b3 = V
	b4 = W
	b5 = X
	b6 = Y
	di = bZ
bi:
	fm = m.G1
	if fm == 2 {
		goto bj
	}
	dj = bZ
bk:
	ft = m.G1
	if ft == 0 {
		goto bl
	}
	aq = di
	dl = bZ
bm:
	fu = m.G1
	if fu == 0 {
		goto bn
	}
bo:
	fw = m.G1
	do = 0
	if base.B2i32(fw == do)|base.B2i32(dj == do) != 0 {
		goto bp
	}
	dp = aq
bq:
	af = dp
br:
	fz = m.G1
	if fz == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fK = m.G1
	if fK == 1 {
		v = aU
		w = aV
		x = U
		y = au
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = av
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = V
		O = W
		P = X
		Q = Y
		R = 3
		goto a
	}
	S = dq
	goto Q
bh:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 36
	fc = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	fe = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	fk = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aW = fd
	b0 = fl
	b1 = fe
	b2 = ff
	b3 = fg
	b4 = fh
	b5 = fi
	b6 = fj
	di = fk
	goto bi
bt:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = b5
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = b6
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = aq
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 36
	dq = 0
	goto g
bj:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	dj = fs
	goto bk
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(aW)))
	aq = dk
	dl = base.B2i32(dk == 0)
	goto bm
bn:
	if dl != 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	dm = fv - b7
	dn = aq + b7
	aX = (-12 - dn) & 3
	if uint32(dm) < uint32(aX) {
		goto h
	}
	if !(uint32(dm-aX) < 48) {
		*(*int32)(unsafe.Add(a, uint32(aq+8))) = aX + b7 + 48
		af = aX + (dn + 12)
		goto br
	}
h:
	goto bo
bp:
	m.StepsLeft = c - 1
	fx = Fn11616(m, aW, 48, 4)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bt
	}
	dp = fx
	goto bq
bs:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b0
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(b1)
	fA = 142
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(fA)
	ho = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = hs
	dq = af
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 27892104
	fM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = fM + 1
	goto S
T:
	switch ar {
	case 0:
		co = S
		cp = ar
		cq = U
		cr = au
		cs = av
		ct = V
		cu = W
		cv = X
		cw = Y
		goto f
	case 1:
		b9 = ar
		ca = au
		aw = av
		goto X
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dr = 0
	b8 = base.B2i32(aH&31 == dr)
	if b8 != dr {
		aI = b - -64
		aY = aH
		aZ = b8
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = S
	ds = aH + 4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aK = ds
	ay = ar
	az = U
	aA = aH
	aB = b8
	goto b
V:
	m.StepsLeft = c - 1
	Fn11724(m, j, aI, S)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		v = S
		w = aI
		x = U
		y = aY
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aZ
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = V
		O = W
		P = X
		Q = Y
		R = 4
		goto a
	}
	goto W
Y:
	if U != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
		a0 = dt
		aJ = base.B2i32(dt&31 == 0)
		goto Z
	}
	aK = S
	ay = b9
	az = S
	aA = ca
	aB = aw
	goto b
aa:
	if aJ != 0 {
		a1 = b - -64
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	du = a0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	ax = du
	dz = U
	a3 = 2
	goto ag
ac:
	m.StepsLeft = c - 1
	Fn11724(m, j, a1, U)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		v = S
		w = a1
		x = U
		y = aJ
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aw
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = V
		O = W
		P = X
		Q = Y
		R = 5
		goto a
	}
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dv = base.B2i32(a2 == -1)
	if a2 == -1 {
		co = S
		cp = a2
		cq = dv
		cr = aJ
		cs = aw
		ct = V
		cu = W
		cv = X
		cw = Y
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dw = fW
	dx = dv
	dy = a2 + 1
	goto af
ah:
	a4 = dz
	goto ai
aj:
	if a4 != 0 {
		a5 = b - -64
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	dA = ax + 4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	dB = dA
	dC = a4
	goto an
al:
	m.StepsLeft = c - 1
	Fn11724(m, j, a5, S)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		v = S
		w = ax
		x = a5
		y = a3
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aw
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = V
		O = W
		P = X
		Q = Y
		R = 6
		goto a
	}
	goto am
ao:
	dD = dC
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn11987(m, d)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		v = aK
		w = ay
		x = az
		y = aA
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = aB
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = V
		O = W
		P = X
		Q = Y
		R = 7
		goto a
	}
	goto ar
as:
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	dF = base.B2i32(dE == 154)
	if dE == 154 {
		c1 = dF
		c2 = ay
		U = az
		c3 = aA
		c4 = aB
		c5 = V
		c6 = W
		c7 = X
		c8 = Y
		goto M
	}
	dG = dF
	goto at
av:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = base.B2i32(f6 == 0)
	goto aw
ax:
	if a6 != 0 {
		dI = a6
		a8 = cb
		goto aE
	}
	aC = b + 72
	a7 = b - -64
	goto ay
az:
	cc = 0
	m.StepsLeft = c - 1
	f9 = Fn12162(m, d, cc, a7, cc, cc)
	a = m.M
	c = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		v = aC
		w = a7
		x = aj
		y = ak
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = al
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = am
		O = an
		P = ao
		Q = ap
		R = 8
		goto a
	}
	aL = f9
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn12157(m, d, aC, aL)
	a = m.M
	c = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		v = aC
		w = aL
		x = aj
		y = ak
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = al
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = am
		O = an
		P = ao
		Q = ap
		R = 9
		goto a
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bS = aC
	bT = aL
	as = aj
	Z = ak
	aa = al
	ab = am
	ac = an
	ad = ao
	ae = ap
	goto c
aF:
	a9 = dI
	goto aG
aH:
	if a9 != 0 {
		dJ = a9
		goto aL
	}
	aM = b + 72
	goto aI
aJ:
	m.StepsLeft = c - 1
	Fn12157(m, d, aM, aj)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		v = aM
		w = a8
		x = aj
		y = ak
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = al
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = am
		O = an
		P = ao
		Q = ap
		R = 10
		goto a
	}
	goto aK
aM:
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = dK
	aO = dK - gk
	ba = 0
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn11682(m, i, h, aO, 0, 182)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		v = aN
		w = aO
		x = ba
		y = ak
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = al
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = am
		O = an
		P = ao
		Q = ap
		R = 11
		goto a
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	bS = aN
	bT = aO
	as = ba
	Z = ak
	aa = al
	ab = am
	ac = an
	ad = ao
	ae = ap
	goto c
aS:
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	ht = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ht
	dV = dU
	goto aT
aV:
	m.StepsLeft = c - 1
	Fn11987(m, d)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		v = bb
		w = bc
		x = bd
		y = be
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = bf
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = bg
		O = bh
		P = bi
		Q = bj
		R = 12
		goto a
	}
	goto aW
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(d+192)))
	gu = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bk = dY
	bl = dY - gu
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn11682(m, i, h, bl, 0, 183)
	a = m.M
	c = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		v = bk
		w = cd
		x = bl
		y = ce
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = cf
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = cg
		O = ch
		P = ci
		Q = cj
		R = 13
		goto a
	}
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(d+184))) = 0
	dZ = d + 188
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bk
	d0 = dZ
	goto a3
a4:
	bs = b + 88
	bt = b + 48
	bu = b + 72
	goto a5
a6:
	m.StepsLeft = c - 1
	gA = Fn12158(m, d, bs, bu, bt)
	a = m.M
	c = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		v = bs
		w = bt
		x = bu
		y = bm
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = bn
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = bo
		O = bp
		P = bq
		Q = br
		R = 14
		goto a
	}
	cn = gA
	goto a7
a8:
	m.G0 = b + 128
	m.StepsLeft = c
	return cn
a9:
	d1 = 0
	gE = m.G1
	if gE == 2 {
		goto bu
	}
	d2 = d1
bv:
	gL = m.G1
	if gL == 2 {
		goto bw
	}
	d3 = d1
bx:
	gS = m.G1
	if gS == 0 {
		goto by
	}
	cx = d2
bz:
	gU = m.G1
	d4 = 0
	if base.B2i32(gU == d4)|base.B2i32(d3 == d4) != 0 {
		goto bA
	}
bB:
	gX = m.G1
	if gX == 0 {
		goto bC
	}
bD:
	g8 = m.G1
	if g8 == 1 {
		v = co
		w = cp
		x = cq
		y = cr
		z = h
		A = i
		B = j
		C = k
		D = l
		E = n
		F = cs
		G = p
		H = q
		I = r
		J = s
		K = t
		L = u
		N = ct
		O = cu
		P = cv
		Q = cw
		R = 15
		goto a
	}
	goto ba
bu:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	d2 = gK
	goto bv
bE:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	d6 = 4
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + d6
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cx
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + d6
	goto bD
bw:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	d3 = gR
	goto bx
by:
	gT = *(*int32)(unsafe.Add(a, _consts[95]))
	cx = gT
	goto bz
bA:
	d5 = 1
	m.StepsLeft = c - 1
	gV = Fn12686(m, 25393853, 33, d5, cx)
	a = m.M
	c = m.StepsLeft
	gW = m.G1
	if gW == d5 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cz, cA, cB, cC, cD, J, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, c, I, bL, bM, a6, a7, bN, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, cV, cW, cX, cY, cZ, c0, c1 int32
	var l, c2, c3, aq, bO, bP, bi, d, e, c4, bQ, c5, c6, bR, bS, f int32
	var g, h, i, j, k, n, o, p, q, bj, bk, bl, c7, bT, T, K int32
	var U, c8, bU, P, V, c9, bV, da, bW, db, ar, as, dc, bX, dd, de int32
	var bm, bY, bZ, bn, at, df, dg, dh, bo, di, b0, bp, dj, b1, dk, au int32
	var dl, dm, av, aw, dn, b2, do, dp, S, dq, dr, b3, ds, dt, W, du int32
	var dv, dw, dx, dy, dz, b4, ac, dA, ax, dB, ay, dC, dD, az, dE, aA int32
	var dF, dG, dH, b5, X, Y, dI, aB, aC, dJ, dK, dL, bq, dM, aD, O int32
	var Z, dN, aE, dO, dP, ad, dQ, b6, dR, dS, dT, aF, dU, b7, dV, b8 int32
	var aG, dW, ae, br, b9, aH, bs, dX, dY, aI, af, dZ, d0, d1, Q, d2 int32
	var d3, aJ, d4, ag, d5, ca, d6, d7, d8, aK, d9, cb, ea, cc, eb, ah int32
	var ec, ai, aL, cd, aj, aM, ed, ee, ef, aN, aO, aP, eg, eh, ei, aQ int32
	var ak, R, ej, ek, aR, el, em, aS, al, en, ce, eo, ep, am, eq, cf int32
	var er, bt, es, cg, ch, bu, an, et, ci, cj, bv, aT, ao, eu, aU, ev int32
	var ew, ck, aV, aa, ex, ey, cl, aW, ab, ez, eA, bw, eB, eC, aX, ap int32
	var bx, eD, eE, eF, cm, by, aY, aZ, a0, eG, eH, eI, cn, bz, co, eJ int32
	var cp, eK, a1, a2, eL, eM, eN, cq, cr, bA, bB, a3, eO, a4, a5, eP int32
	var eQ, eR, bC, eS, bD, bE, bF, bG, bH, bI, eT, cs, eU, eV, eW, eX int32
	var eY, eZ, e0, ct, e1, e2, e3, e4, e5, e6, e7, cu, e8, e9, bJ, fa int32
	var cv, cw, fb, fc, fd, fe, ff, fg, fh, fi, cx, fj, fk, fl, fm, fn int32
	var fo, fp, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, fq, fr, fs, ft, fu, fv, L, fw, fx, fy int32
	var fz, bK, cy, fA int64
	_ = fb
	N = 0
	cz = m.G1
	if cz == 2 {
		goto l
	}
	c = l0
	I = l1
	bL = N
	bM = N
	a6 = N
	a7 = N
	bN = N
	a8 = N
	a9 = N
	ba = N
	bb = N
	bc = N
	bd = N
	be = N
	bf = N
	bg = N
	bh = N
m:
	cV = m.G1
	if cV == 2 {
		goto n
	}
	l = N
o:
	c2 = m.G1
	if c2 == 0 {
		goto p
	}
	bi = bL
	d = bM
	e = bN
q:
	c4 = m.G1
	bQ = 0
	if base.B2i32(c4 == bQ)|base.B2i32(l == bQ) != 0 {
		goto r
	}
s:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	bS = bi
	f = a8
	g = a9
	h = ba
	i = bb
	j = bc
	k = bd
	n = be
	o = bf
	p = bg
	q = bh
u:
	bj = bS
	bk = a6
	bl = a7
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 != 0 {
		goto v
	}
	bT = 0
w:
	T = bj
	K = bT
	U = bl
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	P = T
	V = U
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	ar = P
	as = V
A:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	bn = ar
	at = as
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bo = bn
G:
	di = m.G1
	if di == 0 {
		T = bo
		U = at
		goto b
	}
	b0 = bo
	bp = at
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	au = b0
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	av = au
	aw = bp
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	S = av
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	W = aw
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 4) != 0 {
		goto Q
	}
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
T:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	dz = m.G1
	if dz == 0 {
		T = S
		U = W
		goto b
	}
	b4 = S
	ac = W
W:
	dA = m.G1
	if dA != 0 {
		goto X
	}
	ax = base.B2i32(K == 0)
Y:
	dB = m.G1
	if dB == 0 {
		goto Z
	}
	ay = ax
aa:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(l == 6) != 0 {
		goto ab
	}
ac:
	az = ay
ad:
	dE = m.G1
	if dE != 0 {
		goto ae
	}
	aA = 0
af:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(l == 7) != 0 {
		goto ag
	}
ah:
	dH = m.G1
	if dH == 0 {
		T = az
		K = aA
		U = ac
		goto b
	}
	b5 = az
	X = aA
	Y = ac
ai:
	dI = m.G1
	if dI == 0 {
		goto aj
	}
	aC = b5
ak:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	bq = X
am:
	dM = m.G1
	if dM == 0 {
		T = aC
		K = bq
		U = Y
		goto b
	}
	aD = aC
	O = bq
	Z = Y
c:
	dN = m.G1
	if dN != 0 {
		goto an
	}
	aE = base.B2i32(O == 0)
ao:
	dO = m.G1
	if dO == 0 {
		goto ap
	}
	ad = aE
aq:
	dQ = m.G1
	if ad != 0 {
		goto ar
	}
	b6 = 1
as:
	if b6 == 0 {
		aG = ad
		goto f
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(l == 9) != 0 {
		goto at
	}
	aF = ad
au:
	dU = m.G1
	if dU == 0 {
		goto av
	}
	b8 = aF
aw:
	aG = b8
f:
	dW = m.G1
	if dW == 0 {
		goto ax
	}
	aH = aG
	bs = Z
ay:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 10) != 0 {
		goto az
	}
aA:
	aI = aH
	af = bs
g:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 11) != 0 {
		goto aB
	}
	Q = aI
aC:
	d2 = m.G1
	if d2 == 0 {
		goto aD
	}
	aJ = O
aE:
	d4 = m.G1
	if d4 == 0 {
		goto aF
	}
	ag = aJ
aG:
	d5 = m.G1
	if ag != 0 {
		goto aH
	}
	ca = 1
aI:
	if ca != 0 {
		goto aJ
	}
	cc = ag
aK:
	eb = m.G1
	if eb == 0 {
		goto aL
	}
aM:
	ah = cc
d:
	ec = m.G1
	if ec == 0 {
		goto aN
	}
	aj = ah
	aM = af
aO:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(l == 13) != 0 {
		goto aP
	}
aQ:
	ef = m.G1
	if ef == 0 {
		bj = Q
		bk = aj
		bl = aM
		goto e
	}
	aN = Q
	aO = aj
	aP = aM
aR:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(l == 14) != 0 {
		goto aS
	}
aT:
	ei = m.G1
	if ei == 0 {
		T = aN
		K = aO
		U = aP
		goto b
	}
	aQ = aN
	ak = aO
	R = aP
h:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	aR = I
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	aS = aR
	al = aQ
aX:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(l == 15) != 0 {
		goto aY
	}
	am = ak
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
	ch = aS
	bu = al
	an = am
a1:
	et = m.G1
	if et == 0 {
		goto a2
	}
	cj = ch
a3:
	bv = cj
	aT = bu
	ao = an
i:
	eu = m.G1
	if eu != 0 {
		goto a4
	}
	aU = d + 32
a5:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(l == 16) != 0 {
		goto a6
	}
a7:
	ck = aU
	aV = aT
	aa = ao
a8:
	ex = m.G1
	if ex == 0 {
		goto a9
	}
	aW = ck
	ab = e
ba:
	ez = m.G1
	if ez == 0 {
		goto bb
	}
	aX = aW
	ap = aV
	bx = ab
bc:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(l == 17) != 0 {
		goto bd
	}
be:
	eF = m.G1
	if eF == 0 {
		goto bf
	}
	aY = aX
	aZ = ap
	a0 = bx
bg:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 18) != 0 {
		goto bh
	}
bi:
	eI = m.G1
	if eI == 0 {
		bA = aY
		bB = aZ
		a3 = a0
		goto j
	}
	cn = aY
	bz = aZ
	co = a0
bj:
	eJ = m.G1
	if eJ == 0 {
		goto bk
	}
	a1 = cn
	a2 = co
bl:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(l == 19) != 0 {
		goto bm
	}
bn:
	eN = m.G1
	if eN == 0 {
		goto bo
	}
	cr = a1
bp:
	bA = cr
	bB = bz
	a3 = a2
j:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	a4 = bA
	a5 = bB
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(l == 20) != 0 {
		goto bs
	}
	bC = c
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	bD = bC
	bE = a4
	bF = a5
	bG = aa
	bH = R
	bI = a3
k:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(l == 21) != 0 {
		goto bv
	}
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 68
	cD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	cF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+48))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+52))
	cR = *(*int32)(unsafe.Add(a, uint32(J)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+60))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+64))
	cU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = cE
	I = cU
	bL = cF
	bM = cG
	a6 = cH
	a7 = cI
	bN = cJ
	a8 = cK
	a9 = cL
	ba = cM
	bb = cN
	bc = cO
	bd = cP
	be = cQ
	bf = cR
	bg = cS
	bh = cT
	goto m
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = H
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(L))) = r
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = G
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 68
	m.StepsLeft = b
	return 0
n:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	l = c1
	goto o
p:
	c3 = m.G0
	aq = c3 + -64
	m.G0 = aq
	bO = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(aq)+56)) = bO
	bP = c + 196
	fz = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(aq)+48)) = fz
	bi = bO
	d = aq
	e = bP
	goto q
r:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		r = c
		s = I
		t = bi
		u = a6
		v = a7
		w = e
		x = a8
		y = a9
		z = ba
		A = bb
		B = bc
		C = bd
		D = be
		E = bf
		F = bg
		G = bh
		H = 0
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK
	bR = I + 1
	bS = bR
	f = c + 276
	g = c + 4
	h = c + 156
	i = d + 24
	j = c + 486
	k = bR & 65535
	n = c + 172
	o = c + 192
	p = c + 188
	q = c + 456
	goto u
v:
	bT = bk
	goto w
x:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bU
	V = bU - 154
	goto y
z:
	switch V {
	case 0:
		b5 = P
		X = K
		Y = V
		goto ai
	case 1:
		aQ = P
		ak = K
		R = V
		goto h
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto by
	case 13:
		b0 = P
		bp = V
		goto H
	default:
	}
	bV = base.B2i32(uint32(P-52) < 2)
	if uint32(P-52) < 2 {
		aD = P
		O = K
		Z = bV
		goto c
	}
	da = base.B2i32(P == 1)
	if P == 1 {
		aQ = da
		ak = K
		R = bV
		goto h
	}
by:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = bW
	as = bW - db
	goto A
B:
	m.StepsLeft = b - 1
	Fn11682(m, g, f, as, 0, 184)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dd = m.G1
	if dd == bX {
		r = c
		s = I
		t = ar
		u = K
		v = as
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = bX
		goto a
	}
	goto C
D:
	bm = c + 184
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = base.B2i32(bY != 68)
	if bY != 68 {
		aN = bZ
		aO = K
		aP = bm
		goto aR
	}
	bn = bZ
	at = bm
	goto E
F:
	m.StepsLeft = b - 1
	dg = Fn12029(m, c, I, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		r = c
		s = I
		t = bn
		u = K
		v = at
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 2
		goto a
	}
	bo = dg
	goto G
I:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = base.B2i32(dk == b1)
	goto J
K:
	if au != 0 {
		b4 = au
		ac = bp
		goto W
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	av = d + 16
	aw = dm
	goto L
M:
	b2 = 0
	m.StepsLeft = b - 1
	do = Fn12162(m, c, b2, av, b2, aw)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = c
		s = I
		t = av
		u = K
		v = aw
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 3
		goto a
	}
	S = do
	goto N
O:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dr == 1 {
		goto bz
	}
bA:
	W = d + 32
	goto P
bz:
	b3 = S + 2
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	dt = ds & 65489
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(dt)
	goto bA
Q:
	m.StepsLeft = b - 1
	Fn12157(m, c, W, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		r = c
		s = I
		t = S
		u = K
		v = W
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 4
		goto a
	}
	goto R
S:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cy
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cy
	goto T
U:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		r = c
		s = I
		t = S
		u = K
		v = W
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 5
		goto a
	}
	goto V
X:
	ax = b4
	goto Y
Z:
	if ax != 0 {
		az = ax
		goto ad
	}
	ay = d + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn12157(m, c, ay, K)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		r = c
		s = I
		t = ay
		u = K
		v = ac
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 6
		goto a
	}
	goto ac
ae:
	aA = K
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		r = c
		s = I
		t = az
		u = aA
		v = ac
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 7
		goto a
	}
	goto ah
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aB != 0 {
		aD = aB
		O = X
		Z = Y
		goto c
	}
	if X != 0 {
		aD = aB
		O = X
		Z = Y
		goto c
	}
	aC = aB
	goto ak
al:
	m.StepsLeft = b - 1
	dK = Fn12108(m, c, k)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		r = c
		s = I
		t = aC
		u = X
		v = Y
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 8
		goto a
	}
	bq = dK
	goto am
an:
	aE = aD
	goto ao
ap:
	if aE != 0 {
		aI = aE
		af = Z
		goto g
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ad = base.B2i32(dP != 1)
	goto aq
ar:
	b6 = dQ
	goto as
at:
	m.StepsLeft = b - 1
	dS = Fn12161(m, c, O, i)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		r = c
		s = I
		t = ad
		u = O
		v = Z
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 9
		goto a
	}
	aF = dS
	goto au
av:
	b7 = base.B2i32(aF != 2)
	if aF != 2 {
		aG = b7
		goto f
	}
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(dV)
	b8 = b7
	goto aw
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == -1 {
		bD = c
		bE = I
		bF = aG
		bG = O
		bH = ae
		bI = e
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if br&31 == 0 {
		aH = d + 16
		bs = ae
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br + 4
	b9 = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b9
	aI = b9
	af = ae
	goto g
az:
	m.StepsLeft = b - 1
	Fn11724(m, h, aH, O)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		r = c
		s = I
		t = aH
		u = O
		v = bs
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 10
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	d0 = Fn12108(m, c, k)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		r = c
		s = I
		t = aI
		u = O
		v = af
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 11
		goto a
	}
	Q = d0
	goto aC
aD:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aJ = base.B2i32(d3 != 1)
	goto aE
aF:
	if aJ != 0 {
		ah = aJ
		goto d
	}
	ag = base.B2i32(Q == 0)
	goto aG
aH:
	ca = d5
	goto aI
aJ:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(l == 12) != 0 {
		goto bB
	}
	aK = ag
bC:
	d9 = m.G1
	if d9 == 0 {
		goto bD
	}
	cc = aK
	goto aK
bB:
	m.StepsLeft = b - 1
	d7 = Fn12161(m, c, Q, i)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		r = c
		s = I
		t = Q
		u = ag
		v = af
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 12
		goto a
	}
	aK = d7
	goto bC
bD:
	cb = base.B2i32(aK != 2)
	if aK != 2 {
		ah = cb
		goto d
	}
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ea)
	ah = cb
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	goto aM
aN:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ai == -1 {
		bD = c
		bE = I
		bF = Q
		bG = ah
		bH = ai
		bI = e
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aL&31 == 0 {
		aj = d + 16
		aM = ai
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + 4
	cd = ai + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cd
	bj = cd
	bk = aL
	bl = ai
	goto e
aP:
	m.StepsLeft = b - 1
	Fn11724(m, h, aj, Q)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		r = c
		s = I
		t = Q
		u = aj
		v = aM
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 13
		goto a
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		r = c
		s = I
		t = aN
		u = aO
		v = aP
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 14
		goto a
	}
	goto aT
aU:
	ek = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = base.B2i32(ek == 0)
	goto aV
aW:
	if aR != 0 {
		ch = aR
		bu = aQ
		an = ak
		goto a1
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+29)))
	aS = d + 16
	al = em
	goto aX
aY:
	ce = 0
	m.StepsLeft = b - 1
	eo = Fn12162(m, c, ce, aS, ce, al)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		r = c
		s = aS
		t = al
		u = ak
		v = R
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 15
		goto a
	}
	am = eo
	goto aZ
a0:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	er = base.B2i32(cf != 1)
	if cf != 1 {
		bv = er
		aT = al
		ao = am
		goto i
	}
	bt = am + 2
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	cg = es & 65489
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(cg)
	bv = cg
	aT = bt
	ao = am
	goto i
a2:
	ci = base.B2i32(an == 0)
	if an == 0 {
		ck = ci
		aV = bu
		aa = an
		goto a8
	}
	cj = ci
	goto a3
a4:
	aU = bv
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn12157(m, c, aU, ao)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		r = c
		s = aU
		t = aT
		u = ao
		v = R
		w = e
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 16
		goto a
	}
	goto a7
a9:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ey
	fA = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fA
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.B2i32(cl == 155)
	ab = cl
	goto ba
bb:
	if aW != 0 {
		aY = aW
		aZ = aV
		a0 = ab
		goto bg
	}
	eA = base.B2i32(ab != 1)
	if ab != 1 {
		cn = eA
		bz = aV
		co = ab
		goto bj
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(c+172)))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aX = bw - eB
	ap = eC - bw
	bx = bw
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn11682(m, g, f, aX, ap, 185)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		r = c
		s = aX
		t = ap
		u = aa
		v = R
		w = bx
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 17
		goto a
	}
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	cm = c + 192
	by = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	bA = cm
	bB = ap
	a3 = by
	goto j
bh:
	m.StepsLeft = b - 1
	Fn11987(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		r = c
		s = aY
		t = aZ
		u = aa
		v = R
		w = a0
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 18
		goto a
	}
	goto bi
bk:
	cp = *(*int32)(unsafe.Add(a, uint32(c+192)))
	eK = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a1 = cp - eK
	a2 = cp
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn11682(m, g, f, a1, 0, 185)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		r = c
		s = a1
		t = bz
		u = aa
		v = R
		w = a2
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 19
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	cq = c + 188
	*(*int32)(unsafe.Add(a, uint32(cq))) = a2
	cr = cq
	goto bp
bq:
	a4 = d + 48
	a5 = d + 32
	goto br
bs:
	m.StepsLeft = b - 1
	eQ = Fn12158(m, c, a4, a5, d)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		r = c
		s = a4
		t = a5
		u = aa
		v = R
		w = a3
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 20
		goto a
	}
	bC = eQ
	goto bt
bu:
	m.G0 = d - -64
	m.StepsLeft = b
	return bC
bv:
	cs = 0
	eU = m.G1
	if eU == 2 {
		goto bE
	}
	ct = cs
bF:
	e1 = m.G1
	if e1 == 2 {
		goto bG
	}
	cu = cs
bH:
	e8 = m.G1
	if e8 == 0 {
		goto bI
	}
	bJ = ct
bJ:
	fa = m.G1
	cv = 0
	if base.B2i32(fa == cv)|base.B2i32(cu == cv) != 0 {
		goto bK
	}
bL:
	fd = m.G1
	if fd == 0 {
		goto bM
	}
bN:
	fo = m.G1
	if fo == 1 {
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		x = f
		y = g
		z = h
		A = i
		B = j
		C = k
		D = n
		E = o
		F = p
		G = q
		H = 21
		goto a
	}
	goto bw
bE:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ct = e0
	goto bF
bO:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + cx
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bJ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cx
	goto bN
bG:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cu = e7
	goto bH
bI:
	e9 = *(*int32)(unsafe.Add(a, _consts[95]))
	bJ = e9
	goto bJ
bK:
	cw = 1
	m.StepsLeft = b - 1
	fb = Fn12686(m, 25393853, 33, cw, bJ)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == cw {
		goto bO
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g5, g6, g7, g8, g9, B, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, g, cE, eP, cF, cG, cH, eQ, eR, J, C, y, z int32
	var A, hn, ho, hp, hq, hr, hs, ht, i, hu, hv, eS, eT, hw, bt, aT int32
	var e, hx, cI, hy, hz, ah, cJ, cK, cL, cM, bu, cN, eU, cO, cP, hA int32
	var aw, cQ, eV, hB, hC, bv, aU, eW, eX, O, hD, aV, cR, bw, cS, eY int32
	var cT, cU, hE, P, cV, eZ, bx, hF, cW, e0, hG, cX, by, e1, e2, cY int32
	var cZ, hH, hI, hJ, ai, c0, c1, c2, c3, bz, c4, e3, c5, c6, hK, ax int32
	var c7, e4, hL, hM, bA, aW, e5, e6, aj, hN, bB, c8, bC, c9, e7, da int32
	var db, hO, ak, dc, hP, hQ, dd, bD, e8, e9, fa, fb, fc, fd, de, G int32
	var ay, bE, df, al, hR, fe, aX, aY, aZ, a0, hS, ff, hT, hU, dg, dh int32
	var a1, a2, hV, hW, hX, a3, a4, hY, fg, hZ, h0, c, bF, fh, fi, di int32
	var dj, d, h1, fj, dk, bG, h2, dl, h3, h4, am, dm, dn, do, dp, bH int32
	var dq, fk, dr, ds, h5, az, dt, fl, h6, h7, bI, a5, fm, fn, Q, h8 int32
	var a6, du, bJ, dv, fo, dw, dx, h9, R, dy, fp, bK, ia, dz, fq, ib int32
	var dA, bL, fr, fs, dB, dC, ic, id, ie, an, dD, dE, dF, dG, bM, dH int32
	var ft, dI, dJ, ig, aA, dK, fu, ih, ii, bN, a7, fv, fw, ao, ij, bO int32
	var dL, bP, dM, fx, dN, dO, ik, ap, dP, il, im, dQ, bQ, fy, fz, fA int32
	var fB, fC, fD, bR, S, bS, dR, dS, in, fE, a8, a9, ba, bb, io, ip int32
	var iq, fF, dT, bT, bU, ir, is, it, bV, bW, iu, iv, dU, fG, dV, dW int32
	var iw, fH, dX, ix, fI, h, aB, fJ, bc, aC, iy, aD, dY, iz, iA, bX int32
	var fK, iB, iC, fL, iD, bd, bY, bZ, b0, iE, iF, iG, aq, iH, fM, iI int32
	var b1, b2, b3, iJ, iK, iL, K, iM, iN, iO, fN, dZ, fO, iP, iQ, fP int32
	var fQ, fR, fS, aE, aF, aG, f, iR, iS, iT, fT, be, H, b4, iU, iV int32
	var bf, iW, iX, iY, d0, iZ, ar, d1, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var fU, i8, fV, fW, i9, ja, fX, jb, jc, fY, jd, je, fZ, f0, jf, jg int32
	var jh, d2, ji, f1, jj, jk, jl, jm, jn, jo, jp, bg, jq, f2, b5, f3 int32
	var jr, d3, js, f4, f5, d4, f6, f7, d5, T, d6, b6, D, jt, as, at int32
	var L, bh, f8, f9, ju, bi, d7, jv, jw, I, b7, bj, jx, jy, bk, jz int32
	var jA, jB, d8, jC, au, d9, jD, jE, jF, jG, jH, jI, jJ, jK, ga, jL int32
	var gb, gc, jM, jN, gd, jO, jP, ge, jQ, jR, gf, gg, jS, jT, jU, ea int32
	var jV, gh, jW, jX, jY, jZ, j0, j1, j2, bl, j3, gi, b8, gj, j4, j5 int32
	var gk, gl, bm, b9, gm, gn, gp, gq, ca, cb, cc, cd, ce, cf, j6, cg int32
	var ch, ci, cj, ck, cl, j7, gr, gs, cm, eb, aH, aI, aJ, aK, aL, j8 int32
	var j9, ka, gt, bn, kb, kc, ec, ed, kd, gu, ee, ef, eg, eh, ei, cn int32
	var ej, ke, gv, co, ek, bo, cp, cq, cr, cs, kf, kg, kh, aM, gw, gx int32
	var ct, aN, aO, bp, ki, gy, kj, gz, kk, U, aP, V, kl, km, bq, kn int32
	var gA, gB, av, aQ, cu, cv, cw, ko, kp, aR, br, bs, aS, gC, gD, el int32
	var em, en, eo, ep, eq, er, es, kq, kr, ks, gE, gF, gG, gH, gI, gJ int32
	var cx, kt, gK, gL, ku, kv, gM, gN, gO, gP, gQ, cy, cz, et, gR, eu int32
	var ev, ew, kw, gS, gT, ex, kx, cA, ey, ez, cB, ky, kz, kA, cC, cD int32
	var kB, kC, gU, gV, kD, eA, kE, gW, gX, gY, W, X, Y, N, Z, aa int32
	var ab, ac, ad, ae, af, ag, kF, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, kG, gZ, kH, kI, kJ, kK, kL, kM, kN, g0, kO, kP int32
	var kQ, kR, kS, kT, kU, g1, kV, kW, eO, kX, g2, g3, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, g4, k6, k7, k8, k9, la, lb, lc, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, x, ld, le, lf, lg, lh, li int32
	var E, lj, lk, ll int32
	var lm, ln int64
	_, _, _, _, _, _, _, _, _ = hA, hE, hK, hO, h5, h9, ig, ik, kY
	F = 0
	g5 = m.G1
	if g5 == 2 {
		goto A
	}
	g = l0
	cE = l1
	eP = F
	cF = F
	cG = F
	cH = F
	eQ = F
	eR = F
	J = F
	C = F
	y = F
	z = F
	A = F
B:
	hn = m.G1
	if hn == 2 {
		goto C
	}
	i = F
D:
	hu = m.G1
	if hu == 0 {
		goto E
	}
	bt = eP
	aT = eQ
	e = eR
F:
	hx = m.G1
	if hx == 0 {
		goto G
	}
	de = cE
	G = bt
	ay = cF
	bE = cG
	df = cH
	al = aT
H:
	hR = m.G1
	if hR == 0 {
		goto I
	}
	aX = g
	aY = de
	aZ = bE
	a0 = df
J:
	hS = m.G1
	ff = 0
	if base.B2i32(hS == ff)|base.B2i32(i == ff) != 0 {
		goto K
	}
L:
	hU = m.G1
	if hU == 0 {
		W = aX
		X = aY
		Y = G
		N = ay
		Z = aZ
		aa = a0
		ab = al
		ac = J
		ad = C
		ae = y
		af = z
		ag = A
		goto b
	}
	dg = aX
	dh = aY
	a1 = aZ
	a2 = a0
M:
	hV = m.G1
	if hV == 0 {
		goto N
	}
	a3 = dg
	a4 = dh
O:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
Q:
	h0 = m.G1
	if h0 == 0 {
		W = a3
		X = a4
		Y = G
		N = ay
		Z = a1
		aa = a2
		ab = al
		ac = J
		ad = C
		ae = y
		af = z
		ag = A
		goto b
	}
	c = a3
	bF = a4
	fh = G
	fi = ay
	di = a1
	dj = a2
	d = al
R:
	h1 = m.G1
	if h1 == 0 {
		goto S
	}
	dk = fh
	bG = fi
T:
	h2 = m.G1
	if h2 == 0 {
		goto U
	}
	bR = bF
	S = dk
	bS = bG
	dR = di
	dS = dj
V:
	in = m.G1
	if in == 0 {
		goto W
	}
	a8 = bR
	a9 = bS
	ba = dR
	bb = dS
X:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(i == 2) != 0 {
		goto Y
	}
Z:
	iq = m.G1
	if iq == 0 {
		dU = a8
		fG = a9
		dV = ba
		dW = bb
		goto aa
	}
	fF = a8
	dT = a9
	bT = ba
	bU = bb
ab:
	ir = m.G1
	if ir == 0 {
		goto ac
	}
	bV = fF
	bW = dT
ad:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(i == 3) != 0 {
		goto ae
	}
af:
	dU = bV
	fG = bW
	dV = bT
	dW = bU
aa:
	iw = m.G1
	if iw == 0 {
		goto ag
	}
	h = dU
	aB = S
	fJ = fG
	bc = dV
	aC = dW
ah:
	iy = m.G1
	if iy == 0 {
		goto ai
	}
	aD = fJ
	dY = J
aj:
	iz = m.G1
	if iz == 0 {
		goto ak
	}
	bd = aB
	bY = aD
	bZ = bc
	b0 = dY
al:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(i == 4) != 0 {
		goto am
	}
	aq = bY
an:
	iH = m.G1
	if iH == 0 {
		goto ao
	}
	b1 = bd
	b2 = bZ
	b3 = b0
ap:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(i == 5) != 0 {
		goto aq
	}
	K = b1
ar:
	iM = m.G1
	if iM == 0 {
		goto as
	}
	fR = aq
	fS = b3
at:
	aE = K
	aF = fR
	aG = b2
	f = fS
c:
	iR = m.G1
	if iR == 0 {
		goto au
	}
	be = aE
	H = aF
	b4 = aG
av:
	iU = m.G1
	if iU == 0 {
		goto aw
	}
	bf = b4
ax:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(i == 6) != 0 {
		goto ay
	}
	d0 = be
az:
	iZ = m.G1
	if iZ == 0 {
		b5 = d0
		f3 = bf
		goto aA
	}
	ar = d0
	d1 = bf
aB:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(i == 7) != 0 {
		goto aC
	}
	f2 = ar
aD:
	b5 = f2
	f3 = d1
aA:
	jr = m.G1
	if jr == 0 {
		goto aE
	}
	d5 = b5
	T = H
	d6 = f3
	b6 = aC
	D = C
aF:
	jt = m.G1
	if jt == 0 {
		goto aG
	}
	as = y
	at = A
aH:
	L = d5
	bh = d6
	f8 = b6
	f9 = z
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = m.G1
	if ju == 0 {
		goto aJ
	}
	I = bh
	b7 = f8
	bj = f9
aK:
	jx = m.G1
	if jx == 0 {
		goto aL
	}
	bk = b7
aM:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	d8 = L
aO:
	jC = m.G1
	if jC == 0 {
		b8 = d8
		gj = bk
		goto aP
	}
	au = d8
	d9 = bk
aQ:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(i == 9) != 0 {
		goto aR
	}
	gi = au
aS:
	b8 = gi
	gj = d9
aP:
	j4 = m.G1
	if j4 == 0 {
		goto aT
	}
	gn = b8
	gp = I
	gq = gj
aU:
	ca = gn
	cb = gp
	cc = gq
	cd = as
	ce = bj
	cf = at
aV:
	j6 = m.G1
	if j6 == 0 {
		goto aW
	}
	cg = ca
	ch = cb
	ci = cc
	cj = cd
	ck = ce
	cl = cf
i:
	j7 = m.G1
	if j7 == 0 {
		goto aX
	}
	gs = T
aY:
	cm = cg
	eb = gs
	aH = ch
	aI = ci
	aJ = cj
	aK = ck
	aL = cl
aZ:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(i == 10) != 0 {
		goto a0
	}
a1:
	ka = m.G1
	if ka == 0 {
		goto a2
	}
	ee = cm
	ef = eb
	eg = aH
	eh = aI
	ei = aJ
	cn = aK
	ej = aL
a3:
	ke = m.G1
	if cn != 0 {
		goto a4
	}
	gv = 1
a5:
	if gv == 0 {
		aM = ee
		gw = ef
		gx = eg
		ct = eh
		aN = ei
		aO = cn
		bp = ej
		goto a6
	}
	co = ee
	ek = ef
	bo = eg
	cp = eh
	cq = ei
	cr = cn
	cs = ej
a7:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(i == 11) != 0 {
		goto a8
	}
a9:
	kh = m.G1
	if kh == 0 {
		goto ba
	}
	aM = co
	gw = ek
	gx = bo
	ct = cp
	aN = cq
	aO = cr
	bp = cs
a6:
	ki = m.G1
	if ki == 0 {
		goto bb
	}
	U = h
	aP = gw
	V = gx
bc:
	kl = m.G1
	if kl == 0 {
		goto bd
	}
	av = aP
	aQ = V
	cu = ct
	cv = D
	cw = bp
be:
	ko = m.G1
	if ko == 0 {
		goto bf
	}
	ep = cu
	eq = f
	er = aN
	es = aO
bg:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(i == 12) != 0 {
		goto bh
	}
	gE = ep
bi:
	gF = av
	gG = aQ
	gH = eq
	gI = er
	gJ = es
	cx = gE
bj:
	kt = m.G1
	if kt == 0 {
		goto bk
	}
	gO = gF
	gP = gG
bl:
	gQ = gO
	cy = gP
	cz = cx
	et = gH
	gR = cv
	eu = gI
	ev = gJ
	ew = cw
bm:
	kw = m.G1
	if kw == 0 {
		goto bn
	}
	cA = aM
	ey = gQ
	ez = cy
	cB = gR
bo:
	ky = m.G1
	if ky == 0 {
		goto bp
	}
	cC = cA
	cD = ez
bq:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(i == 13) != 0 {
		goto br
	}
bs:
	gU = cC
	gV = cD
bt:
	kD = m.G1
	if kD == 0 {
		goto bu
	}
	gX = c
	gY = gU
bv:
	W = gX
	X = U
	Y = gY
	N = ey
	Z = gV
	aa = cz
	ab = d
	ac = et
	ad = cB
	ae = eu
	af = ev
	ag = ew
b:
	kF = m.G1
	if kF == 0 {
		goto bw
	}
	eB = W
	eC = X
	eD = Y
	eE = N
	eF = Z
	eG = aa
	eH = ab
	eI = e
	eJ = ac
	eK = ad
	eL = ae
	eM = af
	eN = ag
j:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(i == 14) != 0 {
		goto bx
	}
by:
	lc = m.G1
	if lc == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 52
	g9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(B)))
	hb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	he = *(*int32)(unsafe.Add(a, uint32(B)+20))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(B)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+32))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+36))
	hj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	hk = *(*int32)(unsafe.Add(a, uint32(B)+44))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+48))
	hm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = ha
	cE = hm
	eP = hb
	cF = hc
	cG = hd
	cH = he
	eQ = hf
	eR = hg
	J = hh
	C = hi
	y = hj
	z = hk
	A = hl
	goto B
a:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = x
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = w
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 52
	m.StepsLeft = b
	return 0
C:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	i = ht
	goto D
E:
	hv = m.G0
	eS = hv - 32
	m.G0 = eS
	eT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	hw = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bt = base.B2i32(uint32(eT) < uint32(hw))
	aT = eT
	e = eS
	goto F
G:
	if bt != 0 {
		c = g
		bF = cE
		fh = bt
		fi = cF
		di = cG
		dj = cH
		d = aT
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cI == 0 {
		goto bA
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ah = aT - hz
	cJ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if cJ == 0 {
		O = ah
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	if cM == cL {
		bv = cL
		aU = ah
		goto l
	}
	bu = cL
	cN = cM
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	cO = int32(uint32(cN-bu)>>(uint(eU)%32)) + bu
	cP = *(*int32)(unsafe.Add(a, uint32(cK+cO<<3)))
	hA = base.B2i32(uint32(ah) < uint32(cP))
	if uint32(ah) < uint32(cP) {
		goto bC
	}
	aw = cO + eU
bD:
	if uint32(ah) < uint32(cP) {
		goto bE
	}
	cQ = cN
bF:
	if uint32(aw) < uint32(cQ) {
		bu = aw
		cN = cQ
		goto bB
	}
	if aw == 0 {
		goto bG
	}
	eV = cK + aw<<3
	hB = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	hC = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	bv = aw
	aU = ah - hB + hC
l:
	if uint32(cM) <= uint32(bv) {
		O = aU
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cK+bv<<3+4)))
	if uint32(aU) < uint32(eW) {
		goto bH
	}
	eX = eW
bI:
	O = eX
k:
	hD = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cR = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	if cR == 0 {
		goto m
	}
	bw = 0
	cS = cR
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	cT = int32(uint32(cS-bw)>>(uint(eY)%32)) + bw
	cU = *(*int32)(unsafe.Add(a, uint32(aV+cT<<3)))
	hE = base.B2i32(uint32(O) < uint32(cU))
	if uint32(O) < uint32(cU) {
		goto bK
	}
	P = cT + eY
bL:
	if uint32(O) < uint32(cU) {
		goto bM
	}
	cV = cS
bN:
	if uint32(P) < uint32(cV) {
		bw = P
		cS = cV
		goto bJ
	}
	if P == 0 {
		bx = P
		goto bO
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aV+P<<3-8)))
	if eZ != O {
		cW = P
		e0 = eZ
		goto bP
	}
	bx = P - 1
bO:
	if bx == 0 {
		goto m
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aV+bx<<3-8)))
	cW = bx
	e0 = hF
bP:
	hG = *(*int32)(unsafe.Add(a, uint32(aV+cW<<3-4)))
	cX = cW
	by = hG + (O - e0)
bQ:
	if uint32(cR) <= uint32(cX) {
		cY = by
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV+cX<<3+4)))
	if uint32(by) < uint32(e1) {
		goto bR
	}
	e2 = e1
bS:
	cY = e2
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cZ == 0 {
		goto bT
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = aT - hJ
	c0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if c0 == 0 {
		aj = ai
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	if c3 == c2 {
		bA = c2
		aW = ai
		goto p
	}
	bz = c2
	c4 = c3
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	c5 = int32(uint32(c4-bz)>>(uint(e3)%32)) + bz
	c6 = *(*int32)(unsafe.Add(a, uint32(c1+c5<<3)))
	hK = base.B2i32(uint32(ai) < uint32(c6))
	if uint32(ai) < uint32(c6) {
		goto bV
	}
	ax = c5 + e3
bW:
	if uint32(ai) < uint32(c6) {
		goto bX
	}
	c7 = c4
bY:
	if uint32(ax) < uint32(c7) {
		bz = ax
		c4 = c7
		goto bU
	}
	if ax == 0 {
		goto bZ
	}
	e4 = c1 + ax<<3
	hL = *(*int32)(unsafe.Add(a, uint32(e4-8)))
	hM = *(*int32)(unsafe.Add(a, uint32(e4-4)))
	bA = ax
	aW = ai - hL + hM
p:
	if uint32(c3) <= uint32(bA) {
		aj = aW
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c1+bA<<3+4)))
	if uint32(aW) < uint32(e5) {
		goto b0
	}
	e6 = e5
b1:
	aj = e6
o:
	hN = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c8 = *(*int32)(unsafe.Add(a, uint32(cZ+4)))
	if c8 == 0 {
		goto q
	}
	bC = 0
	c9 = c8
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	da = int32(uint32(c9-bC)>>(uint(e7)%32)) + bC
	db = *(*int32)(unsafe.Add(a, uint32(bB+da<<3)))
	hO = base.B2i32(uint32(aj) < uint32(db))
	if uint32(aj) < uint32(db) {
		goto b3
	}
	ak = da + e7
b4:
	if uint32(aj) < uint32(db) {
		goto b5
	}
	dc = c9
b6:
	if uint32(ak) < uint32(dc) {
		bC = ak
		c9 = dc
		goto b2
	}
	if ak == 0 {
		goto q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bB+ak<<3-8)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bB+ak<<3-4)))
	dd = ak
	bD = hQ + (aj - hP)
b7:
	if uint32(c8) <= uint32(dd) {
		fa = bD
		goto b8
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bB+dd<<3+4)))
	if uint32(bD) < uint32(e8) {
		goto b9
	}
	e9 = e8
ca:
	fa = e9
b8:
	fb = fa
cb:
	fc = g + 62
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	de = fd
	G = cY
	ay = 0
	bE = fb
	df = fc
	al = base.B2i32(fd != 8)
	goto H
bA:
	hy = *(*int32)(unsafe.Add(a, uint32(g+32)))
	cY = hy
	goto n
bC:
	aw = bu
	goto bD
bE:
	cQ = cO
	goto bF
bG:
	bv = 0
	aU = ah
	goto l
bH:
	eX = aU
	goto bI
m:
	cX = 0
	by = O + hD
	goto bQ
bK:
	P = bw
	goto bL
bM:
	cV = cT
	goto bN
bR:
	e2 = by
	goto bS
bT:
	hH = *(*int32)(unsafe.Add(a, uint32(g+32)))
	hI = *(*int32)(unsafe.Add(a, uint32(g+36)))
	fb = hI + hH
	goto cb
bV:
	ax = bz
	goto bW
bX:
	c7 = c5
	goto bY
bZ:
	bA = 0
	aW = ai
	goto p
b0:
	e6 = aW
	goto b1
q:
	dd = 0
	bD = aj + hN
	goto b7
b3:
	ak = bC
	goto b4
b5:
	dc = da
	goto b6
b9:
	e9 = bD
	goto ca
I:
	if al != 0 {
		dg = g
		dh = de
		a1 = bE
		a2 = df
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25166243
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	lm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lm
	aX = fe + 276
	aY = fe + 4
	aZ = bE - G
	a0 = e + 16
	goto J
K:
	m.StepsLeft = b - 1
	Fn11688(m, aY, aX, G, aZ, 253, a0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		j = aX
		k = aY
		l = G
		n = ay
		o = aZ
		p = a0
		q = al
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 0
		goto a
	}
	goto L
N:
	hW = dh + 1
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(hW)
	hX = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	a3 = hX
	a4 = a1 - G
	goto O
P:
	m.StepsLeft = b - 1
	Fn12228(m, a3, G, a4, 25166243, 19)
	a = m.M
	b = m.StepsLeft
	fg = 1
	hZ = m.G1
	if hZ == fg {
		j = a3
		k = a4
		l = G
		n = ay
		o = a1
		p = a2
		q = al
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = fg
		goto a
	}
	goto Q
S:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dk = fj
	bG = base.B2i32(fj != bF)
	goto T
U:
	if bG != 0 {
		h = bF
		aB = dk
		fJ = bG
		bc = di
		aC = dj
		goto ah
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if dl == 0 {
		goto cc
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	am = d - h4
	dm = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dm == 0 {
		Q = am
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	if dp == do {
		bI = do
		a5 = am
		goto s
	}
	bH = do
	dq = dp
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = 1
	dr = int32(uint32(dq-bH)>>(uint(fk)%32)) + bH
	ds = *(*int32)(unsafe.Add(a, uint32(dn+dr<<3)))
	h5 = base.B2i32(uint32(am) < uint32(ds))
	if uint32(am) < uint32(ds) {
		goto ce
	}
	az = dr + fk
cf:
	if uint32(am) < uint32(ds) {
		goto cg
	}
	dt = dq
ch:
	if uint32(az) < uint32(dt) {
		bH = az
		dq = dt
		goto cd
	}
	if az == 0 {
		goto ci
	}
	fl = dn + az<<3
	h6 = *(*int32)(unsafe.Add(a, uint32(fl-8)))
	h7 = *(*int32)(unsafe.Add(a, uint32(fl-4)))
	bI = az
	a5 = am - h6 + h7
s:
	if uint32(dp) <= uint32(bI) {
		Q = a5
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(dn+bI<<3+4)))
	if uint32(a5) < uint32(fm) {
		goto cj
	}
	fn = fm
ck:
	Q = fn
r:
	h8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	du = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	if du == 0 {
		goto t
	}
	bJ = 0
	dv = du
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 1
	dw = int32(uint32(dv-bJ)>>(uint(fo)%32)) + bJ
	dx = *(*int32)(unsafe.Add(a, uint32(a6+dw<<3)))
	h9 = base.B2i32(uint32(Q) < uint32(dx))
	if uint32(Q) < uint32(dx) {
		goto cm
	}
	R = dw + fo
cn:
	if uint32(Q) < uint32(dx) {
		goto co
	}
	dy = dv
cp:
	if uint32(R) < uint32(dy) {
		bJ = R
		dv = dy
		goto cl
	}
	if R == 0 {
		bK = R
		goto cq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a6+R<<3-8)))
	if fp != Q {
		dz = R
		fq = fp
		goto cr
	}
	bK = R - 1
cq:
	if bK == 0 {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a6+bK<<3-8)))
	dz = bK
	fq = ia
cr:
	ib = *(*int32)(unsafe.Add(a, uint32(a6+dz<<3-4)))
	dA = dz
	bL = ib + (Q - fq)
cs:
	if uint32(du) <= uint32(dA) {
		dB = bL
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6+dA<<3+4)))
	if uint32(bL) < uint32(fr) {
		goto ct
	}
	fs = fr
cu:
	dB = fs
u:
	dC = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if dC == 0 {
		goto cv
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c+8)))
	an = d - ie
	dD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dD == 0 {
		ao = an
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = 0
	dG = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	if dG == dF {
		bN = dF
		a7 = an
		goto w
	}
	bM = dF
	dH = dG
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = 1
	dI = int32(uint32(dH-bM)>>(uint(ft)%32)) + bM
	dJ = *(*int32)(unsafe.Add(a, uint32(dE+dI<<3)))
	ig = base.B2i32(uint32(an) < uint32(dJ))
	if uint32(an) < uint32(dJ) {
		goto cx
	}
	aA = dI + ft
cy:
	if uint32(an) < uint32(dJ) {
		goto cz
	}
	dK = dH
cA:
	if uint32(aA) < uint32(dK) {
		bM = aA
		dH = dK
		goto cw
	}
	if aA == 0 {
		goto cB
	}
	fu = dE + aA<<3
	ih = *(*int32)(unsafe.Add(a, uint32(fu-8)))
	ii = *(*int32)(unsafe.Add(a, uint32(fu-4)))
	bN = aA
	a7 = an - ih + ii
w:
	if uint32(dG) <= uint32(bN) {
		ao = a7
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(dE+bN<<3+4)))
	if uint32(a7) < uint32(fv) {
		goto cC
	}
	fw = fv
cD:
	ao = fw
v:
	ij = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(dC)))
	dL = *(*int32)(unsafe.Add(a, uint32(dC+4)))
	if dL == 0 {
		goto x
	}
	bP = 0
	dM = dL
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	dN = int32(uint32(dM-bP)>>(uint(fx)%32)) + bP
	dO = *(*int32)(unsafe.Add(a, uint32(bO+dN<<3)))
	ik = base.B2i32(uint32(ao) < uint32(dO))
	if uint32(ao) < uint32(dO) {
		goto cF
	}
	ap = dN + fx
cG:
	if uint32(ao) < uint32(dO) {
		goto cH
	}
	dP = dM
cI:
	if uint32(ap) < uint32(dP) {
		bP = ap
		dM = dP
		goto cE
	}
	if ap == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(bO+ap<<3-8)))
	im = *(*int32)(unsafe.Add(a, uint32(bO+ap<<3-4)))
	dQ = ap
	bQ = im + (ao - il)
cJ:
	if uint32(dL) <= uint32(dQ) {
		fA = bQ
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bO+dQ<<3+4)))
	if uint32(bQ) < uint32(fy) {
		goto cL
	}
	fz = fy
cM:
	fA = fz
cK:
	fB = fA
cN:
	fC = c + 62
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	bR = base.B2i32(fD != 8)
	S = dB
	bS = fB
	dR = fC
	dS = fD
	goto V
cc:
	h3 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	dB = h3
	goto u
ce:
	az = bH
	goto cf
cg:
	dt = dr
	goto ch
ci:
	bI = 0
	a5 = am
	goto s
cj:
	fn = a5
	goto ck
t:
	dA = 0
	bL = Q + h8
	goto cs
cm:
	R = bJ
	goto cn
co:
	dy = dw
	goto cp
ct:
	fs = bL
	goto cu
cv:
	ic = *(*int32)(unsafe.Add(a, uint32(c+32)))
	id = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fB = id + ic
	goto cN
cx:
	aA = bM
	goto cy
cz:
	dK = dI
	goto cA
cB:
	bN = 0
	a7 = an
	goto w
cC:
	fw = a7
	goto cD
x:
	dQ = 0
	bQ = ao + ij
	goto cJ
cF:
	ap = bP
	goto cG
cH:
	dP = dN
	goto cI
cL:
	fz = bQ
	goto cM
W:
	if bR != 0 {
		fF = bR
		dT = bS
		bT = dR
		bU = dS
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25166243
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ln
	a8 = fE + 4
	a9 = bS - S
	ba = fE + 276
	bb = e + 8
	goto X
Y:
	m.StepsLeft = b - 1
	Fn11688(m, a8, ba, S, a9, 253, bb)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		j = c
		k = a8
		l = S
		n = a9
		o = ba
		p = bb
		q = d
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 2
		goto a
	}
	goto Z
ac:
	is = bU + 1
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(is)
	it = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bV = it
	bW = dT - S
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn12228(m, bV, S, bW, 25166243, 19)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		j = c
		k = bV
		l = S
		n = bW
		o = bT
		p = bU
		q = d
		r = e
		s = J
		t = C
		u = y
		v = z
		w = A
		x = 3
		goto a
	}
	goto af
ag:
	fH = 1
	dX = c + 12
	ix = *(*int32)(unsafe.Add(a, uint32(dX)))
	fI = ix + fH
	*(*int32)(unsafe.Add(a, uint32(dX))) = fI
	W = fI
	X = dU
	Y = dX
	N = fH
	Z = dV
	aa = dW
	ab = d
	ac = J
	ad = C
	ae = y
	af = z
	ag = A
	goto b
ai:
	aD = base.B2i32(aB == 45)
	dY = 1
	goto aj
ak:
	if aD != 0 {
		aE = aB
		aF = aD
		aG = bc
		f = dY
		goto c
	}
	iA = base.B2i32(uint32((aB-48)&255) < 10)
	if uint32((aB-48)&255) < 10 {
		aE = iA
		aF = aD
		aG = bc
		f = 1
		goto c
	}
	bX = 0
	fK = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	iB = base.B2i32(bX <= fK)
	if bX <= fK {
		aE = iB
		aF = aD
		aG = bc
		f = bX
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fL = c + 40
	iD = *(*int32)(unsafe.Add(a, uint32(fL)))
	bd = fL
	bY = iD
	bZ = iC - d
	b0 = bX
	goto al
am:
	m.StepsLeft = b - 1
	iF = Fn11698(m, bY, d, bZ)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		j = c
		k = h
		l = bd
		n = bY
		o = bZ
		p = aC
		q = d
		r = e
		s = b0
		t = C
		u = y
		v = z
		w = A
		x = 4
		goto a
	}
	aq = iF
	goto an
ao:
	fM = base.B2i32(aq == 0)
	if aq == 0 {
		aE = bd
		aF = aq
		aG = fM
		f = b0
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bd)))
	b1 = iI
	b2 = fM
	b3 = 0
	goto ap
aq:
	m.StepsLeft = b - 1
	iK = Fn11697(m, b1, d, aq)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = c
		k = h
		l = b1
		n = aq
		o = b2
		p = aC
		q = d
		r = e
		s = b3
		t = C
		u = y
		v = z
		w = A
		x = 5
		goto a
	}
	K = iK
	goto ar
as:
	iN = base.B2i32(K < 0)
	if K < 0 {
		aE = K
		aF = iN
		aG = b2
		f = b3
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	fN = *(*int32)(unsafe.Add(a, uint32(iO+472)))
	if uint32(K) <= 130047 {
		goto cO
	}
	fQ = 0
cP:
	fR = fN
	fS = fQ
	goto at
cO:
	dZ = 3
	fO = 8
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(fO)%32)))+uint32(_consts[96]))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(dZ)%32))&31|iP<<5)+uint32(_consts[97]))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(K&7|iQ<<(uint(dZ)%32))+uint32(_consts[98]))))
	fQ = base.B2i32(uint32(int32(uint32(fP&240)>>4)) <= uint32(fN)) & int32(uint32(fP&fO)>>(uint(dZ)%32))
	goto cP
au:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	iT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	be = fT
	H = iT - fT
	b4 = base.B2i32(iS != 1)
	goto av
aw:
	if b4 != 0 {
		ar = be
		d1 = b4
		goto aB
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bf = iV
	goto ax
ay:
	m.StepsLeft = b - 1
	iX = Fn11698(m, bf, be, H)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = c
		k = h
		l = be
		n = H
		o = bf
		p = aC
		q = d
		r = e
		s = f
		t = C
		u = y
		v = z
		w = A
		x = 6
		goto a
	}
	d0 = iX
	goto az
aC:
	i1 = m.G1
	if i1 == 2 {
		goto cQ
	}
	fU = 0
cR:
	i8 = m.G1
	fV = 0
	if base.B2i32(i8 == fV)&base.B2i32(fV <= H) != 0 {
		goto cS
	}
	ji = m.G1
	f1 = 0
	if base.B2i32(ji == f1)|base.B2i32(fU == f1) != 0 {
		goto cT
	}
cU:
	jk = m.G1
	if jk == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jq = m.G1
	if jq == 1 {
		j = c
		k = h
		l = ar
		n = H
		o = d1
		p = aC
		q = d
		r = e
		s = f
		t = C
		u = y
		v = z
		w = A
		x = 7
		goto a
	}
	f2 = bg
	goto aD
cW:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	bg = 0
	goto d
cQ:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	fU = i7
	goto cR
cS:
	fW = 0
	if H == fW {
		d2 = fW
		goto y
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+uint32(_consts[99]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[100]))))
	if fX == 0 {
		goto cX
	}
	if H == 1 {
		goto f
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+uint32(_consts[99]))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(jc+fX<<4)+uint32(_consts[100]))))
	if fY == 0 {
		goto cY
	}
	if H == 2 {
		goto f
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+uint32(_consts[99]))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(je+fY<<4)+uint32(_consts[100]))))
	if fZ == 0 {
		goto cZ
	}
	if H == 3 {
		goto f
	}
	f0 = 4
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+uint32(_consts[99]))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+fZ<<(uint(f0)%32))+uint32(_consts[100]))))
	if jh == 0 {
		d2 = f0
		goto y
	}
f:
	d2 = 0
y:
	bg = d2
	goto d
cX:
	bg = 1
	goto d
cY:
	bg = 2
	goto d
cZ:
	bg = 3
	goto d
cT:
	m.StepsLeft = b - 1
	Fn12590(m, 25342722, 25299454, 365, 25246447)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto cW
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	d3 = c + 12
	js = *(*int32)(unsafe.Add(a, uint32(d3)))
	f4 = 1
	if uint32(b5) <= uint32(f4) {
		goto c0
	}
	f5 = b5
c1:
	d4 = js + f5
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	f6 = c + 16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	d5 = d4
	T = d3
	d6 = f7
	b6 = base.B2i32(uint32(f7) <= uint32(d4))
	D = f6
	goto aF
c0:
	f5 = f4
	goto c1
aG:
	if b6 != 0 {
		ca = d5
		cb = d6
		cc = b6
		cd = y
		ce = z
		cf = A
		goto aV
	}
	as = c + 40
	at = c + 61
	goto aH
aJ:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	d7 = base.B2i32(bi == h)
	if bi == h {
		cg = L
		ch = bh
		ci = bi
		cj = as
		ck = d7
		cl = at
		goto i
	}
	jv = base.B2i32(bi == 41)
	if bi == 41 {
		cg = L
		ch = bh
		ci = jv
		cj = as
		ck = d7
		cl = at
		goto i
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	I = bh - L
	b7 = base.B2i32(jw != 1)
	bj = d7
	goto aK
aL:
	if b7 != 0 {
		au = L
		d9 = b7
		goto aQ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(as)))
	bk = jy
	goto aM
aN:
	m.StepsLeft = b - 1
	jA = Fn11698(m, bk, L, I)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		j = c
		k = h
		l = L
		n = T
		o = I
		p = bk
		q = d
		r = e
		s = f
		t = D
		u = as
		v = bj
		w = at
		x = 8
		goto a
	}
	d8 = jA
	goto aO
aR:
	jE = m.G1
	if jE == 2 {
		goto c2
	}
	ga = 0
c3:
	jL = m.G1
	gb = 0
	if base.B2i32(jL == gb)&base.B2i32(gb <= I) != 0 {
		goto c4
	}
	jV = m.G1
	gh = 0
	if base.B2i32(jV == gh)|base.B2i32(ga == gh) != 0 {
		goto c5
	}
c6:
	jX = m.G1
	if jX == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j3 = m.G1
	if j3 == 1 {
		j = c
		k = h
		l = au
		n = T
		o = I
		p = d9
		q = d
		r = e
		s = f
		t = D
		u = as
		v = bj
		w = at
		x = 9
		goto a
	}
	gi = bl
	goto aS
c8:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	bl = 0
	goto e
c2:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ga = jK
	goto c3
c4:
	gc = 0
	if I == gc {
		ea = gc
		goto z
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[99]))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[100]))))
	if gd == 0 {
		goto c9
	}
	if I == 1 {
		goto g
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+uint32(_consts[99]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(jP+gd<<4)+uint32(_consts[100]))))
	if ge == 0 {
		goto da
	}
	if I == 2 {
		goto g
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+uint32(_consts[99]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(jR+ge<<4)+uint32(_consts[100]))))
	if gf == 0 {
		goto db
	}
	if I == 3 {
		goto g
	}
	gg = 4
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[99]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(jT+gf<<(uint(gg)%32))+uint32(_consts[100]))))
	if jU == 0 {
		ea = gg
		goto z
	}
g:
	ea = 0
z:
	bl = ea
	goto e
c9:
	bl = 1
	goto e
da:
	bl = 2
	goto e
db:
	bl = 3
	goto e
c5:
	m.StepsLeft = b - 1
	Fn12590(m, 25342722, 25299454, 365, 25246447)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto c8
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	j5 = *(*int32)(unsafe.Add(a, uint32(T)))
	gk = 1
	if uint32(b8) <= uint32(gk) {
		goto dc
	}
	gl = b8
dd:
	bm = j5 + gl
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	gm = base.B2i32(uint32(bm) < uint32(b9))
	if uint32(bm) < uint32(b9) {
		L = bm
		bh = b9
		f8 = gm
		f9 = bj
		goto aI
	}
	gn = bm
	gp = b9
	gq = gm
	goto aU
dc:
	gl = gk
	goto dd
aW:
	if f != 0 {
		cm = ca
		eb = T
		aH = cb
		aI = cc
		aJ = cd
		aK = ce
		aL = cf
		goto aZ
	}
	co = ca
	ek = T
	bo = cb
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	goto a7
aX:
	gr = base.B2i32(f == 0)
	if f == 0 {
		ee = cg
		ef = gr
		eg = ch
		eh = ci
		ei = cj
		cn = ck
		ej = cl
		goto a3
	}
	gs = gr
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn12229(m, c, d, cm, 27892268)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		j = c
		k = h
		l = cm
		n = eb
		o = aH
		p = aI
		q = d
		r = e
		s = f
		t = D
		u = aJ
		v = aK
		w = aL
		x = 10
		goto a
	}
	goto a1
a2:
	gt = 0
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	kb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(kb) <= uint32(bn) {
		W = c
		X = h
		Y = bn
		N = gt
		Z = aH
		aa = aI
		ab = d
		ac = f
		ad = D
		ae = aJ
		af = aK
		ag = aL
		goto b
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if kc != h {
		W = c
		X = h
		Y = bn
		N = gt
		Z = aH
		aa = aI
		ab = d
		ac = f
		ad = D
		ae = aJ
		af = aK
		ag = aL
		goto b
	}
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn + ec
	ed = c - -64
	kd = *(*int32)(unsafe.Add(a, uint32(ed)))
	gu = kd + ec
	*(*int32)(unsafe.Add(a, uint32(ed))) = gu
	W = gu
	X = h
	Y = ed
	N = ec
	Z = aH
	aa = aI
	ab = d
	ac = f
	ad = D
	ae = aJ
	af = aK
	ag = aL
	goto b
a4:
	gv = ke
	goto a5
a8:
	m.StepsLeft = b - 1
	Fn12229(m, c, d, bo, 27892268)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		j = c
		k = h
		l = co
		n = ek
		o = bo
		p = cp
		q = d
		r = e
		s = f
		t = D
		u = cq
		v = cr
		w = cs
		x = 11
		goto a
	}
	goto a9
ba:
	W = c
	X = h
	Y = co
	N = 0
	Z = bo
	aa = cp
	ab = d
	ac = f
	ad = D
	ae = cq
	af = cr
	ag = cs
	goto b
bb:
	gy = c - -64
	kj = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = kj + 1
	gz = *(*int32)(unsafe.Add(a, uint32(c+72)))
	kk = *(*int32)(unsafe.Add(a, uint32(c+76)))
	U = c + 68
	aP = base.B2i32(gz == kk)
	V = gz
	goto bc
bd:
	if aP == 0 {
		goto de
	}
	if V < 0 {
		eB = c
		eC = U
		eD = aM
		eE = aP
		eF = V
		eG = ct
		eH = d
		eI = e
		eJ = f
		eK = D
		eL = aN
		eM = aO
		eN = bp
		goto j
	}
	if V != 0 {
		goto df
	}
	bq = 4
dg:
	if 536870912 <= uint32(bq) {
		eB = c
		eC = U
		eD = aM
		eE = aP
		eF = V
		eG = ct
		eH = d
		eI = e
		eJ = f
		eK = bq
		eL = aN
		eM = aO
		eN = bp
		goto j
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	gA = kn + 16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	av = gB
	aQ = bq << 3
	cu = base.B2i32(gB == 0)
	cv = bq
	cw = gA
	goto be
de:
	km = *(*int32)(unsafe.Add(a, uint32(U)))
	gQ = aP
	cy = V
	cz = km
	et = f
	gR = D
	eu = aN
	ev = aO
	ew = bp
	goto bm
df:
	bq = V << 1
	goto dg
bf:
	if cu != 0 {
		el = cu
		em = f
		en = aN
		eo = aO
		goto h
	}
	kp = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(av+8)))
	br = kp - aR
	bs = av + aR
	aS = (-12 - bs) & 3
	if uint32(br) < uint32(aS) {
		el = aS
		em = bs
		en = br
		eo = aR
		goto h
	}
	if uint32(br-aS) < uint32(aQ) {
		el = aS
		em = bs
		en = br
		eo = aR
		goto h
	}
	gC = aS + (aQ + aR)
	*(*int32)(unsafe.Add(a, uint32(av+8))) = gC
	gD = bs + 12
	gF = gD
	gG = gC
	gH = bs
	gI = br
	gJ = aR
	cx = aS + gD
	goto bj
h:
	ep = el
	eq = em
	er = en
	es = eo
	goto bg
bh:
	m.StepsLeft = b - 1
	kr = Fn11616(m, cw, aQ, 4)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		j = c
		k = U
		l = aM
		n = av
		o = aQ
		p = ep
		q = d
		r = e
		s = eq
		t = cv
		u = er
		v = es
		w = cw
		x = 12
		goto a
	}
	gE = kr
	goto bi
bk:
	gK = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if gK != 0 {
		goto dh
	}
	gM = 0
di:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = cv
	gN = c + 68
	*(*int32)(unsafe.Add(a, uint32(gN))) = cx
	gO = gN
	gP = gM
	goto bl
dh:
	gL = gK << 3
	if gL != 0 {
		goto dj
	}
dk:
	kv = *(*int32)(unsafe.Add(a, uint32(c+72)))
	gM = kv
	goto di
dj:
	ku = *(*int32)(unsafe.Add(a, uint32(c+68)))
	base.MemoryCopy(m, cx, ku, gL)
	goto dk
bn:
	gS = 1
	gT = c + 72
	*(*int32)(unsafe.Add(a, uint32(gT))) = cy + gS
	ex = cz + cy<<3
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = aM - d
	*(*int32)(unsafe.Add(a, uint32(ex))) = d
	kx = *(*int32)(unsafe.Add(a, uint32(c+80)))
	cA = base.B2i32(kx == 0)
	ey = gS
	ez = ex
	cB = gT
	goto bo
bp:
	if cA != 0 {
		gU = cA
		gV = ez
		goto bt
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cB)))
	kA = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = kA + 16
	cD = kz - 1
	goto bq
br:
	m.StepsLeft = b - 1
	Fn12259(m, cC, U, cD)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		j = c
		k = U
		l = cC
		n = ey
		o = cD
		p = cz
		q = d
		r = e
		s = et
		t = cB
		u = eu
		v = ev
		w = ew
		x = 13
		goto a
	}
	goto bs
bu:
	eA = c + 12
	kE = *(*int32)(unsafe.Add(a, uint32(eA)))
	gW = kE + 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = gW
	gX = gW
	gY = eA
	goto bv
bw:
	m.G0 = e + 32
	m.StepsLeft = b
	return N
bx:
	gZ = 0
	kH = m.G1
	if kH == 2 {
		goto dl
	}
	g0 = gZ
dm:
	kO = m.G1
	if kO == 2 {
		goto dn
	}
	g1 = gZ
do:
	kV = m.G1
	if kV == 0 {
		goto dp
	}
	eO = g0
dq:
	kX = m.G1
	g2 = 0
	if base.B2i32(kX == g2)|base.B2i32(g1 == g2) != 0 {
		goto dr
	}
ds:
	k0 = m.G1
	if k0 == 0 {
		goto dt
	}
du:
	lb = m.G1
	if lb == 1 {
		j = eB
		k = eC
		l = eD
		n = eE
		o = eF
		p = eG
		q = eH
		r = eI
		s = eJ
		t = eK
		u = eL
		v = eM
		w = eN
		x = 14
		goto a
	}
	goto by
dl:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	g0 = kN
	goto dm
dv:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	g4 = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + g4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = eO
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + g4
	goto du
dn:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	g1 = kU
	goto do
dp:
	kW = *(*int32)(unsafe.Add(a, _consts[95]))
	eO = kW
	goto dq
dr:
	g3 = 1
	m.StepsLeft = b - 1
	kY = Fn12686(m, 25393853, 33, g3, eO)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == g3 {
		goto dv
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
}
