package p60

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p50"
	"math"
	"unsafe"
)

func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, hq, hr, hs, ht, hu, E, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, f, aa, d, fr, bS, fs, aA, dx, a8, aB int32
	var aC, a9, ba, bb, aD, hK, hL, hM, hN, hO, hP, hQ, g, hR, ft, fu int32
	var dy, e, hS, fv, bT, hT, hU, hV, hW, hX, bU, hY, hZ, h0, h1, ag int32
	var aE, bc, fw, h2, h3, h4, h5, h6, h7, h8, dz, h9, aF, ia, ib, fx int32
	var fy, fz, bV, bW, ic, dA, fA, id, fB, ie, ig, ih, fC, ii, fD, bX int32
	var bY, ij, ik, dB, il, fE, im, in, fF, fG, fH, fI, io, ip, iq, ir int32
	var is, it, bZ, iu, iv, iw, fJ, ix, c, iy, iz, b0, iA, b1, iB, dC int32
	var iC, bd, dD, iD, dE, be, iE, dF, aG, fK, iF, fL, b2, dG, iG, b3 int32
	var am, Y, U, S, F, G, H, A, I, B, C, iH, iI, fM, iJ, iK int32
	var iL, iM, iN, dH, iO, iP, L, fN, iQ, iR, iS, iT, iU, iV, iW, aH int32
	var iX, dI, iY, iZ, fO, fP, dJ, i0, fQ, i1, i2, fR, i3, i4, aI, i5 int32
	var i6, fS, i7, i8, i9, ja, jb, jc, jd, je, jf, fT, jg, jh, fU, ji int32
	var bf, bg, jj, jk, jl, jm, jn, jo, dK, jp, jq, jr, fV, js, jt, fW int32
	var fX, fY, fZ, dL, dM, ju, bh, jv, jw, jx, jy, jz, bi, jA, jB, jC int32
	var jD, jE, bj, aJ, f0, f1, dN, jF, jG, jH, jI, jJ, jK, jL, b4, jM int32
	var jN, f2, jO, jP, dO, ah, jQ, b5, jR, f3, jS, jT, b6, jU, jV, b7 int32
	var jW, jX, f4, jY, dP, jZ, j0, j1, dQ, dR, dS, j2, f5, j3, j4, j5 int32
	var dT, dU, dV, dW, dX, j6, j7, j8, j9, ka, kb, bk, kc, kd, ke, kf int32
	var kg, b8, kh, ki, b9, kj, kk, kl, ca, km, kn, cb, ko, kp, kq, aK int32
	var f6, kr, cc, ks, kt, ku, kv, f7, ai, kw, f8, K, dY, kx, ky, f9 int32
	var ga, gb, gc, aL, gd, ge, gf, gg, gh, kz, cd, bl, kA, gi, kB, kC int32
	var ce, kD, gj, aM, aN, kE, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, kF, kG, cf, kH, kI, kJ, bm, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, kK, kL, kM, gk, gl, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, kN, kO, cr, cs, kP, kQ, kR, gm, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, kS, kT, ct, kU, kV, kW, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, kX, gn, ew, an, ao, aO, aP, Z int32
	var aQ, aR, aS, aT, aU, aV, kY, kZ, cG, k0, k1, k2, cH, k3, k4, cI int32
	var k5, k6, k7, k8, gp, gq, k9, gr, gs, ex, gt, gu, gv, bn, cJ, gw int32
	var bo, cK, bp, cL, cM, la, lb, cN, cO, cP, bq, cQ, lc, ld, le, cR int32
	var lf, gx, gy, gz, ab, z, V, br, ap, W, aq, ac, ad, P, Q, lg int32
	var cS, lh, cT, li, cU, lj, gA, lk, ll, ey, lm, ez, gB, ln, cV, cW int32
	var gC, gD, gE, cX, bs, lo, lp, cY, ar, lq, lr, ls, aj, lt, ak, cZ int32
	var lu, lv, gF, gG, c0, eA, as, lw, ae, lx, ly, lz, at, bt, c1, bu int32
	var c2, c3, bv, c4, lA, eB, eC, lB, lC, c5, lD, gH, gI, eD, aW, au int32
	var eE, eF, av, eG, lE, c6, aX, aY, aZ, a0, a1, lF, lG, lH, c7, lI int32
	var lJ, af, lK, lL, lM, aw, bw, c8, lN, eH, eI, lO, lP, eJ, lQ, lR int32
	var lS, lT, gJ, lU, gK, gL, gM, gN, eK, c9, da, db, dc, dd, de, df int32
	var lV, eL, lW, lX, gO, eM, gP, gQ, ax, gR, gS, gT, gU, gV, gW, lY int32
	var dg, dh, lZ, gX, l3, l4, di, l5, gY, bx, by, l6, l7, l8, gZ, dj int32
	var dk, bz, l9, g0, g1, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var ma, mb, dl, dm, mc, md, me, g2, g3, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, mf, mg, dn, do, mh, mi, mj, dp, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, mk, ml, dq, mm, mn, mo, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, mp, mq, e9, mr, ms int32
	var mt, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var mu, mv, mw, mx, my, mz, J, mA, mB, mC int32
	var hh, mD, mE, a2, a3, hi, ay, al, mF, az, mG, mH, fa, fb, mI, fc float64
	var fd, hj, mJ, bM, a4, X, bN, fe, ff, hk, N, T, fg, fh, fi, dr float64
	var ds, fj, fk, fl, fm, bO, dt, hl, a5, a6, du, dv, hm, D, bP, mK float64
	var mL, mM, hn, R, a7, dw, fn, fo, fp, fq, bQ, bR, ho, hp, x, y float64
	_ = j3
	O = 0
	hh = float64(0)
	hq = m.G1
	if hq == 2 {
		goto A
	}
	f = l0
	aa = l1
	d = l2
	fr = O
	bS = O
	fs = O
	aA = O
	dx = O
	a8 = O
	aB = O
	aC = O
	a9 = O
	ba = O
	bb = O
	aD = O
	a2 = hh
	a3 = hh
B:
	hK = m.G1
	if hK == 2 {
		goto C
	}
	g = O
D:
	hR = m.G1
	if hR == 0 {
		goto E
	}
	dy = fr
	e = fs
F:
	hS = m.G1
	fv = 0
	if base.B2i32(hS == fv)|base.B2i32(g == fv) != 0 {
		goto G
	}
	c = dx
H:
	iy = m.G1
	if iy == 0 {
		goto I
	}
	b0 = dy
J:
	iA = m.G1
	if iA == 0 {
		goto K
	}
	am = aa
	Y = b0
	U = bS
	S = aA
	F = a8
	G = aB
	H = aC
	A = a9
	I = ba
	B = bb
	C = aD
	ay = a2
	al = a3
L:
	iH = m.G1
	if iH == 0 {
		goto M
	}
N:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
	X = ay
P:
	jt = m.G1
	if jt == 0 {
		goto Q
	}
	dM = am
	ff = al
R:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	kg = m.G1
	if kg != 0 {
		goto U
	}
	hk = float64(2.299161e+06)
V:
	b8 = dM
	N = hk
	T = ff
f:
	kh = m.G1
	if kh == 0 {
		goto W
	}
	b9 = b8
X:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(g == 3) != 0 {
		goto Y
	}
	ca = b9
Z:
	km = m.G1
	if km == 0 {
		goto aa
	}
	cb = ca
ab:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(g == 4) != 0 {
		goto ac
	}
	aK = Y
ad:
	f6 = 1
	kr = m.G1
	if kr != 0 {
		goto ae
	}
	cc = base.B2i32(aK&f6 == 0)
af:
	ks = m.G1
	if cc|ks == 0 {
		ai = aK >> (uint(f6) % 32)
		goto ag
	}
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
	f7 = cc
ai:
	ai = f7
ag:
	kw = m.G1
	if kw == 0 {
		goto aj
	}
	K = aK
	dY = U
ak:
	kx = m.G1
	if kx == 0 {
		goto al
	}
	cd = dY
	bl = S
am:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	ce = cd
ao:
	kD = m.G1
	if ce != 0 {
		goto ap
	}
	gj = 1
aq:
	if gj == 0 {
		cu = f
		cv = ai
		cw = K
		cx = ce
		cy = bl
		cz = F
		cA = G
		cB = H
		cC = A
		cD = I
		cE = B
		cF = C
		bO = N
		dt = T
		goto g
	}
	aM = ce
	aN = bl
h:
	kE = m.G1
	if kE == 0 {
		goto ar
	}
	d0 = ai
	d1 = K
	d2 = aM
	d3 = aN
	d4 = F
	d5 = G
	d6 = H
	d7 = A
	d8 = I
	d9 = B
	ea = C
	fh = N
	fi = T
as:
	kF = m.G1
	if kF == 0 {
		goto at
	}
	cf = f
au:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(g == 7) != 0 {
		goto av
	}
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
	bm = cf
	cg = d0
	ch = d1
	ci = d2
	cj = d3
	ck = d4
	cl = d5
	cm = d6
	cn = d7
	co = d8
	cp = d9
	cq = ea
	dr = fh
	ds = fi
o:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(g == 8) != 0 {
		goto ay
	}
az:
	kM = m.G1
	if kM == 0 {
		goto aA
	}
	gk = bm
	gl = cg
	eb = ch
	ec = ci
	ed = cj
	ee = ck
	ef = cl
	eg = cm
	eh = cn
	ei = co
	ej = cp
	ek = cq
	fj = dr
	fk = ds
aB:
	kN = m.G1
	if kN == 0 {
		goto aC
	}
	cr = gk
	cs = gl
aD:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 9) != 0 {
		goto aE
	}
aF:
	kR = m.G1
	if kR == 0 {
		goto aG
	}
	gm = cr
	el = cs
	em = eb
	en = ec
	eo = ed
	ep = ee
	eq = ef
	er = eg
	es = eh
	et = ei
	eu = ej
	ev = ek
	fl = fj
	fm = fk
aH:
	kS = m.G1
	if kS == 0 {
		goto aI
	}
	ct = gm
aJ:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 10) != 0 {
		goto aK
	}
aL:
	kW = m.G1
	if kW == 0 {
		goto aM
	}
	cu = ct
	cv = el
	cw = em
	cx = en
	cy = eo
	cz = ep
	cA = eq
	cB = er
	cC = es
	cD = et
	cE = eu
	cF = ev
	bO = fl
	dt = fm
g:
	kX = m.G1
	if kX == 0 {
		goto aN
	}
	gn = cw
	hl = dt
aO:
	ew = cu
	an = cv
	ao = gn
	aO = cx
	aP = cy
	Z = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
	a5 = bO
	a6 = hl
p:
	kY = m.G1
	if kY == 0 {
		goto aP
	}
	cG = ew
aQ:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(g == 11) != 0 {
		goto aR
	}
	cH = cG
aS:
	k3 = m.G1
	if k3 == 0 {
		goto aT
	}
	cI = cH
aU:
	k5 = m.G1
	if k5|cI != 0 {
		goto aV
	}
	gq = Z >> 1
aW:
	k9 = m.G1
	if k9 == 0 {
		goto aX
	}
	gr = cI
	gs = aP
aY:
	ex = gr
	gt = an
	gu = ao
	gv = aO
	bn = gs
	cJ = Z
	gw = aQ
	bo = gq
	cK = aS
	bp = aT
	cL = aU
	cM = aV
	du = a5
	dv = a6
aZ:
	la = m.G1
	if la == 0 {
		goto a0
	}
	cN = ex
	cO = gt
	cP = gu
	bq = gv
	cQ = gw
a1:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(g == 13) != 0 {
		goto a2
	}
	cR = cN
a3:
	lf = m.G1
	if lf == 0 {
		goto a4
	}
	gy = cR
a5:
	gz = gy
	ab = cO
	z = cP
	V = bq
	br = bn
	ap = cJ
	W = cQ
	aq = bo
	ac = cK
	ad = bp
	P = cL
	Q = cM
	hm = du
	D = dv
a6:
	lg = m.G1
	if lg == 0 {
		goto a7
	}
	cS = gz
	bP = hm
a8:
	lh = m.G1
	if lh == 0 {
		goto a9
	}
	cT = cS
ba:
	li = m.G1
	if li == 0 {
		goto bb
	}
	cU = cT
bc:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(g == 14) != 0 {
		goto bd
	}
	ey = cU
be:
	lm = m.G1
	if lm == 0 {
		goto bf
	}
	gB = ey
bg:
	ln = m.G1
	if ln == 0 {
		goto bh
	}
	gD = gB
	gE = br
	hn = bP
bi:
	cX = gD
	bs = gE
	R = hn
i:
	lo = m.G1
	if lo == 0 {
		goto bj
	}
	cY = cX
	ar = bs
bk:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 15) != 0 {
		goto bl
	}
bm:
	ls = m.G1
	if ls == 0 {
		goto bn
	}
	bt = cY
	c1 = ab
	bu = V
	c2 = ar
	c3 = ap
	bv = W
	c4 = aq
bo:
	lA = m.G1
	if lA == 0 {
		goto bp
	}
	eC = c2
bq:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(g == 16) != 0 {
		goto br
	}
bs:
	c5 = eC
q:
	lD = m.G1
	if lD == 0 {
		goto bt
	}
	eD = bt
	aW = c1
	au = bu
	eE = c5
	eF = c3
	av = bv
	eG = c4
	a7 = R
r:
	lE = m.G1
	if lE == 0 {
		goto bu
	}
	c6 = eD
	aX = eE
	aY = eF
	aZ = eG
	a0 = ac
	a1 = ad
bv:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(g == 17) != 0 {
		goto bw
	}
	c7 = c6
bx:
	lI = m.G1
	if lI == 0 {
		goto by
	}
	bw = c7
	c8 = aW
bz:
	lN = m.G1
	if lN == 0 {
		goto bA
	}
	eI = c8
bB:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 18) != 0 {
		goto bC
	}
bD:
	eJ = eI
s:
	lQ = m.G1
	if lQ == 0 {
		goto bE
	}
	gL = bw
	gM = eJ
bF:
	gN = gL
	eK = gM
	c9 = au
	da = aX
	db = aY
	dc = av
	dd = aZ
	de = a0
	df = a1
	dw = a7
bG:
	lV = m.G1
	if lV != 0 {
		goto bH
	}
	eL = base.B2i32(z == 0)
bI:
	lW = m.G1
	if lW == 0 {
		goto bJ
	}
	dg = eL
	dh = eK
bK:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(g == 19) != 0 {
		goto bL
	}
	di = dg
bM:
	l5 = m.G1
	if di != 0 {
		goto bN
	}
	gY = 1
bO:
	if gY == 0 {
		dj = di
		dk = dh
		bz = d
		goto j
	}
	bx = di
	by = dh
k:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 20) != 0 {
		goto bP
	}
	gZ = d
bQ:
	dj = bx
	dk = by
	bz = gZ
j:
	l9 = m.G1
	if l9 == 0 {
		goto bR
	}
	g0 = dj
	g1 = dk
	eN = bz
	eO = z
	eP = c9
	eQ = da
	eR = db
	eS = dc
	eT = dd
	eU = de
	eV = df
	eW = P
	eX = Q
	fn = dw
	fo = D
bS:
	ma = m.G1
	if ma == 0 {
		goto bT
	}
	dl = g0
	dm = g1
bU:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(g == 21) != 0 {
		goto bV
	}
bW:
	me = m.G1
	if me == 0 {
		goto bX
	}
	g2 = dl
	g3 = dm
	eY = eN
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eR
	e3 = eS
	e4 = eT
	e5 = eU
	e6 = eV
	e7 = eW
	e8 = eX
	fp = fn
	fq = fo
bY:
	mf = m.G1
	if mf == 0 {
		goto bZ
	}
	dn = g2
	do = g3
b0:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(g == 22) != 0 {
		goto b1
	}
b2:
	mj = m.G1
	if mj == 0 {
		goto b3
	}
	dp = dn
	bA = do
	bB = eY
	bC = eZ
	bD = e0
	bE = e1
	bF = e2
	bG = e3
	bH = e4
	bI = e5
	bJ = e6
	bK = e7
	bL = e8
	bQ = fp
	bR = fq
l:
	mk = m.G1
	if mk == 0 {
		goto b4
	}
	dq = dp
b5:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(g == 23) != 0 {
		goto b6
	}
b7:
	mo = m.G1
	if mo == 0 {
		goto b8
	}
	g4 = dq
	g5 = bA
	g6 = bB
	g7 = bC
	g8 = bD
	g9 = bE
	ha = bF
	hb = bG
	hc = bH
	hd = bI
	he = bJ
	hf = bK
	hg = bL
	ho = bQ
	hp = bR
b9:
	mp = m.G1
	if mp == 0 {
		goto ca
	}
	e9 = g4
cb:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 24) != 0 {
		goto cc
	}
cd:
	mt = m.G1
	if mt == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 76
	hu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(E)))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(E)+20))
	mD = *(*float64)(unsafe.Add(a, uint32(E)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	hB = *(*int32)(unsafe.Add(a, uint32(E)+36))
	hC = *(*int32)(unsafe.Add(a, uint32(E)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+44))
	mE = *(*float64)(unsafe.Add(a, uint32(E)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hF = *(*int32)(unsafe.Add(a, uint32(E)+60))
	hG = *(*int32)(unsafe.Add(a, uint32(E)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(E)+68))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = hv
	aa = hJ
	d = hw
	fr = hx
	bS = hy
	fs = hz
	aA = hA
	dx = hB
	a8 = hC
	aB = hD
	aC = hE
	a9 = hF
	ba = hG
	bb = hH
	aD = hI
	a2 = mD
	a3 = mE
	goto B
a:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = w
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = e
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = q
	*(*float64)(unsafe.Add(a, uint32(J)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = v
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 76
	m.StepsLeft = b
	return 0
C:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	g = hQ
	goto D
E:
	ft = m.G0
	fu = ft - 112
	m.G0 = fu
	dy = ft
	e = fu
	goto F
G:
	bT = 0
	hT = m.G1
	if hT == 2 {
		goto cf
	}
	ag = d
	aE = 17200020
	bc = bT
	fw = bT
cg:
	h2 = m.G1
	if h2 == 2 {
		goto ch
	}
	dz = bT
ci:
	h9 = m.G1
	if h9 != 0 {
		goto cj
	}
	aF = base.B2i32(ag == 0)
ck:
	ia = m.G1
	if ia == 0 {
		goto cl
	}
	fz = bT
	bV = bc
	bW = aF
cm:
	ic = m.G1
	if ic == 0 {
		goto cn
	}
co:
	id = m.G1
	fB = 0
	if base.B2i32(id == fB)|base.B2i32(dz == fB) != 0 {
		goto cp
	}
cq:
	ig = m.G1
	if ig == 0 {
		goto cr
	}
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	bX = bV
	bY = bW
m:
	ij = m.G1
	if ij == 0 {
		goto cu
	}
	dB = aE
cv:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(dz == 1) != 0 {
		goto cw
	}
cx:
	in = m.G1
	if in == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ix = m.G1
	if ix == 1 {
		h = f
		i = aa
		j = d
		k = dy
		l = bS
		n = aA
		o = dx
		p = a8
		q = aB
		r = aC
		s = a9
		t = ba
		u = bb
		v = aD
		x = a2
		y = a3
		w = 0
		goto a
	}
	c = fJ
	goto H
cf:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ag = hY
	aE = hZ
	bc = h1
	fw = h0
	goto cg
u:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = fI
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ag
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = fG
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 16
	fJ = 0
	goto t
ch:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dz = h8
	goto ci
cj:
	aF = fw
	goto ck
cl:
	if aF != 0 {
		bX = bc
		bY = aF
		goto m
	}
	if ag&3 != 0 {
		bX = bc
		bY = aF
		goto m
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ib&31 != 12 {
		bX = bc
		bY = aF
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	fy = fx & -2
	fz = fy
	bV = fx
	bW = fy
	goto cm
cn:
	dA = fz
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == dA {
		goto cs
	}
	fA = *(*int32)(unsafe.Add(a, uint32(dA+52)))
	if fA != 0 {
		dA = fA
		goto cz
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4018(m, bW, aE)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		fF = aE
		fG = bV
		fH = bW
		fI = 0
		goto u
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	fC = ag + 20
	if bV&1 != 0 {
		goto cA
	}
	ii = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = ii
cB:
	fJ = fD
	goto t
cA:
	fD = fC
	goto cB
cu:
	ik = *(*int32)(unsafe.Add(a, uint32(aE)))
	dB = ik
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn4019(m, ag, dB)
	a = m.M
	b = m.StepsLeft
	fE = 1
	im = m.G1
	if im == fE {
		fF = dB
		fG = bX
		fH = bY
		fI = fE
		goto u
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = iz & 128
	goto J
K:
	if b0 != 0 {
		d0 = aa
		d1 = b0
		d2 = bS
		d3 = aA
		d4 = a8
		d5 = aB
		d6 = aC
		d7 = a9
		d8 = ba
		d9 = bb
		ea = aD
		fh = a2
		fi = a3
		goto as
	}
	b1 = 0
	iB = base.B2i32(f < b1)
	if f < b1 {
		bm = f
		cg = aa
		ch = b1
		ci = iB
		cj = aA
		ck = a8
		cl = aB
		cm = aC
		cn = a9
		co = ba
		cp = bb
		cq = aD
		dr = a2
		ds = a3
		goto o
	}
	dC = 2
	if f != 0 {
		goto cC
	}
	bd = b1
	dD = dC
cD:
	if uint32(f) <= uint32(bd) {
		dE = dC
		be = bd
		goto cE
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bd<<2+aa)))
	dE = iD
	be = bd + 1
cE:
	if uint32(f) <= uint32(be) {
		goto cF
	}
	iE = *(*int32)(unsafe.Add(a, uint32(be<<2+aa)))
	dF = iE
	aG = be + 1
cG:
	if uint32(f) <= uint32(aG) {
		goto cH
	}
	fK = aG << 2
	iF = *(*int32)(unsafe.Add(a, uint32(fK+aa)))
	fL = fK
	b2 = aG + 1
	dG = iF
cI:
	iG = base.B2i32(f != b2)
	if f != b2 {
		bm = f
		cg = iG
		ch = fL
		ci = b2
		cj = aA
		ck = dE
		cl = aB
		cm = aC
		cn = dF
		co = dD
		cp = dG
		cq = aD
		dr = a2
		ds = a3
		goto o
	}
	hi = float64(2.299161e+06)
	b3 = 1
	am = b3
	Y = b3
	U = -9423
	S = f
	F = dE
	G = b3
	H = f
	A = dF
	I = dD
	B = dG
	C = f - b3
	ay = hi
	al = hi
	goto L
cC:
	iC = *(*int32)(unsafe.Add(a, uint32(aa)))
	bd = 1
	dD = iC
	goto cD
cF:
	dF = 2
	aG = be
	goto cG
cH:
	fL = aG
	b2 = aG
	dG = dC
	goto cI
M:
	switch C {
	case 0:
		ex = f
		gt = am
		gu = Y
		gv = U
		bn = S
		cJ = F
		gw = G
		bo = H
		cK = A
		bp = I
		cL = B
		cM = C
		du = ay
		dv = al
		goto aZ
	case 1:
		ew = f
		an = am
		ao = Y
		aO = U
		aP = S
		Z = F
		aQ = G
		aR = H
		aS = A
		aT = I
		aU = B
		aV = C
		a5 = ay
		a6 = al
		goto p
	case 2:
		b8 = am
		N = ay
		T = al
		goto f
	case 3:
	default:
		gz = f
		ab = am
		z = Y
		V = U
		br = S
		ap = F
		W = G
		aq = H
		ac = A
		ad = I
		P = B
		Q = C
		hm = ay
		D = al
		goto a6
	}
	goto N
O:
	fM = 0
	iJ = m.G1
	if iJ == 2 {
		goto cJ
	}
	L = B
	fN = fM
	az = float64(0)
cK:
	iQ = m.G1
	if iQ == 2 {
		goto cL
	}
	aH = fM
cM:
	iX = m.G1
	if iX != 0 {
		goto cN
	}
	dI = base.B2i32(L == 0)
cO:
	iY = m.G1
	if iY == 0 {
		goto cP
	}
	dJ = dI
cQ:
	i0 = m.G1
	fQ = 0
	if base.B2i32(i0 == fQ)|base.B2i32(aH == fQ) != 0 {
		goto cR
	}
cS:
	i2 = m.G1
	if i2 == 0 {
		goto cT
	}
	fR = dJ
cU:
	i3 = m.G1
	if i3 == 0 {
		goto cV
	}
	aI = fR
cW:
	i5 = m.G1
	if i5 == 0 {
		goto cX
	}
cY:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(aH == 1) != 0 {
		goto cZ
	}
	fa = az
c0:
	i8 = m.G1
	if i8 == 0 {
		goto c1
	}
	fb = fa
c2:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(aH == 2) != 0 {
		goto c3
	}
	fc = fb
c4:
	jb = m.G1
	if jb == 0 {
		goto c5
	}
	fd = fc
c6:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(aH == 3) != 0 {
		goto c7
	}
c8:
	je = m.G1
	if je == 0 {
		goto c9
	}
	hj = fd
da:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(aH == 4) != 0 {
		goto db
	}
	fU = L
dc:
	ji = m.G1
	if ji == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fV = 1
	js = m.G1
	if js == fV {
		h = f
		i = am
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = ay
		y = al
		w = fV
		goto a
	}
	X = a4
	goto P
cJ:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 16
	iN = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(dH)))
	iP = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	mF = *(*float64)(unsafe.Add(a, uint32(dH)+8))
	L = iO
	fN = iP
	az = mF
	goto cK
c:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = bg
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = L
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = bf
	*(*float64)(unsafe.Add(a, uint32(dK)+8)) = bM
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	a4 = float64(0)
	goto b
cL:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aH = iW
	goto cM
cN:
	dI = fN
	goto cO
cP:
	if dI == 0 {
		goto de
	}
df:
	fO = 0
	fP = base.B2i32(L&1 == fO)
	if fP == fO {
		goto dg
	}
	dJ = fP
	goto cQ
de:
	iZ = base.B2i32(L&3 == 0)
	if L&3 == 0 {
		fR = iZ
		goto cU
	}
	goto df
dg:
	a4 = base.F64_convert_i32_s(L >> 1)
	goto b
cR:
	m.StepsLeft = b - 1
	Fn4035(m, L, 16798879)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		bf = dJ
		bM = az
		bg = 0
		goto c
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	aI = i4&31 - 4
	goto cW
cX:
	switch aI {
	case 0:
		goto dh
	case 1:
		fd = az
		goto c6
	default:
		hj = az
		goto da
	case 6:
	case 11:
		fb = az
		goto c2
	}
	goto cY
dh:
	mG = *(*float64)(unsafe.Add(a, uint32(L+12)))
	a4 = mG
	goto b
cZ:
	m.StepsLeft = b - 1
	mH = Fn3299(m, L)
	a = m.M
	b = m.StepsLeft
	fS = 1
	i7 = m.G1
	if i7 == fS {
		bf = aI
		bM = az
		bg = fS
		goto c
	}
	fa = mH
	goto c0
c1:
	a4 = fa
	goto b
c3:
	m.StepsLeft = b - 1
	mI = Fn6114(m, L)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		bf = aI
		bM = fb
		bg = 2
		goto c
	}
	fc = mI
	goto c4
c5:
	a4 = fc
	goto b
c7:
	m.StepsLeft = b - 1
	Fn4035(m, L, 16798879)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		bf = aI
		bM = fd
		bg = 3
		goto c
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	fT = 4
	m.StepsLeft = b - 1
	jg = Fn6093(m, L, fT, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		bf = aI
		bM = hj
		bg = fT
		goto c
	}
	fU = jg
	goto dc
dd:
	mJ = *(*float64)(unsafe.Add(a, uint32(fU+12)))
	a4 = mJ
	goto b
Q:
	fW = base.F64_ne(X, X)
	if fW != 0 {
		dL = fW
		fe = al
		goto v
	}
	bN = base.F64_abs(X)
	fX = base.F64_eq(bN, math.Float64frombits(uint64(0x7ff0000000000000)))
	if fX != 0 {
		b8 = fX
		N = X
		T = bN
		goto f
	}
	fY = base.F64_lt(X, float64(2.298874e+06))
	if fY != 0 {
		dL = fY
		fe = bN
		goto v
	}
	fZ = base.B2i32(base.F64_gt(X, float64(2.426355e+06)) == 0)
	if base.F64_gt(X, float64(2.426355e+06)) == 0 {
		b8 = fZ
		N = X
		T = bN
		goto f
	}
	dL = fZ
	fe = bN
v:
	dM = dL
	ff = fe
	goto R
S:
	bh = 0
	jv = m.G1
	if jv == 2 {
		goto di
	}
	bj = 16898920
	aJ = bh
	f0 = bh
	f1 = bh
	dN = bh
dj:
	jF = m.G1
	if jF == 2 {
		goto dk
	}
	b4 = bh
dl:
	jM = m.G1
	if jM == 0 {
		goto dm
	}
	dO = f0
	ah = f1
dn:
	jQ = m.G1
	if jQ == 0 {
		goto do
	}
	b5 = dO
dp:
	jR = m.G1
	f3 = 0
	if base.B2i32(jR == f3)|base.B2i32(b4 == f3) != 0 {
		goto dq
	}
	b6 = b5
dr:
	jU = m.G1
	if jU == 0 {
		goto ds
	}
	b7 = dN
dt:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(b4 == 1) != 0 {
		goto du
	}
	dP = aJ
dv:
	jZ = m.G1
	if jZ == 0 {
		goto dw
	}
	dQ = bj
	dR = dP
	dS = b6
dx:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(b4 == 2) != 0 {
		goto dy
	}
w:
	j5 = m.G1
	if j5 == 0 {
		goto dz
	}
x:
	kf = m.G1
	if kf == 1 {
		h = f
		i = dM
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = X
		y = ff
		w = 2
		goto a
	}
	goto T
di:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 20
	jz = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(bi)))
	jB = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = jA
	aJ = jE
	f0 = jB
	f1 = jC
	dN = jD
	goto dj
n:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dX
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = dW
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 20
	goto x
dk:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	b4 = jL
	goto dl
dm:
	jN = m.G0
	f2 = jN - 16
	m.G0 = f2
	m.StepsLeft = b - 1
	jO = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	dO = base.B2i32(jP&-3 == 0)
	ah = f2
	goto dn
do:
	if dO != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	b5 = ah + 8
	goto dp
dq:
	m.StepsLeft = b - 1
	jS = Fn8829(m, b5)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		dT = bj
		dU = aJ
		dV = b5
		dW = dN
		dX = 0
		goto n
	}
	b6 = jS
	goto dr
ds:
	jV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b7 = jV
	goto dt
du:
	m.StepsLeft = b - 1
	jX = Fn3999(m, 0, b6, b7, bj, aJ)
	a = m.M
	b = m.StepsLeft
	f4 = 1
	jY = m.G1
	if jY == f4 {
		dT = bj
		dU = aJ
		dV = b6
		dW = b7
		dX = f4
		goto n
	}
	dP = jX
	goto dv
dw:
	j0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dP
	j1 = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = j0
	dR = j1
	dS = ah + 12
	goto dx
dy:
	f5 = 1
	m.StepsLeft = b - 1
	j3 = Fn8711(m, dQ, dR, f5, dS)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == f5 {
		dT = dQ
		dU = dR
		dV = dS
		dW = b7
		dX = 2
		goto n
	}
	goto w
dz:
	m.G0 = ah + 16
	goto x
U:
	hk = X
	goto V
W:
	ki = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = ki
	goto X
Y:
	m.StepsLeft = b - 1
	kk = Fn6074(m, A, b9)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		h = f
		i = b9
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 3
		goto a
	}
	ca = kk
	goto Z
aa:
	kn = base.B2i32(ca&-3 == 0)
	if ca&-3 == 0 {
		gk = f
		gl = kn
		eb = Y
		ec = U
		ed = S
		ee = F
		ef = G
		eg = H
		eh = A
		ei = I
		ej = B
		ek = C
		fj = N
		fk = T
		goto aB
	}
	cb = e + 108
	goto ab
ac:
	m.StepsLeft = b - 1
	kp = Fn353(m, A, cb)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		h = f
		i = cb
		j = d
		k = Y
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 4
		goto a
	}
	aK = kp
	goto ad
ae:
	cc = cb
	goto af
ah:
	m.StepsLeft = b - 1
	ku = Fn5900(m, aK)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		h = f
		i = cc
		j = d
		k = aK
		l = U
		n = S
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 5
		goto a
	}
	f7 = ku
	goto ai
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	K = f8
	dY = base.B2i32(f8 == 0)
	goto ak
al:
	if dY != 0 {
		goto y
	}
	if K&3 != 0 {
		goto y
	}
	ky = *(*int32)(unsafe.Add(a, uint32(K)))
	aL = S
	gd = ky & 31
dA:
	ge = gd - 10
	switch ge {
	case 0:
		aM = ge
		aN = aL
		goto h
	default:
	case 5:
		goto dB
	case 11:
		goto dC
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 1
	kz = *(*int32)(unsafe.Add(a, _consts[3]))
	cd = kz
	bl = e + 80
	goto am
dB:
	gg = *(*int32)(unsafe.Add(a, uint32(K+12)))
	gh = base.B2i32(gg != 1)
	if gg != 1 {
		aM = gh
		aN = aL
		goto h
	}
	cu = f
	cv = ai
	cw = K
	cx = gh
	cy = aL
	cz = F
	cA = G
	cB = H
	cC = A
	cD = I
	cE = B
	cF = C
	bO = N
	dt = T
	goto g
dC:
	gf = base.B2i32(uint32(K) < 2)
	if uint32(K) < 2 {
		cu = f
		cv = ai
		cw = K
		cx = gf
		cy = aL
		cz = F
		cA = G
		cB = H
		cC = A
		cD = I
		cE = B
		cF = C
		bO = N
		dt = T
		goto g
	}
	aM = gf
	aN = aL
	goto h
y:
	f9 = base.I32_rotl(K, int32(31))
	ga = base.B2i32(5 < uint32(f9))
	gb = 1
	if gb<<(uint(f9)%32)&43 != 0 {
		goto dE
	}
	gc = gb
dF:
	if gc == 0 {
		goto dD
	}
	aL = ga
	gd = K&1 | 20
	goto dA
dE:
	gc = ga
	goto dF
an:
	gi = 1
	m.StepsLeft = b - 1
	kB = Fn8624(m, K, cd, gi, bl)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == gi {
		h = f
		i = ai
		j = d
		k = K
		l = cd
		n = bl
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = N
		y = T
		w = 6
		goto a
	}
	ce = kB
	goto ao
ap:
	gj = kD
	goto aq
ar:
	fg = *(*float64)(unsafe.Add(a, _consts[4]))
	dZ = base.F64_lt(fg, base.F64_convert_i32_u(f))
	if dZ != 0 {
		gm = dZ
		el = ai
		em = K
		en = aM
		eo = aN
		ep = F
		eq = G
		er = H
		es = A
		et = I
		eu = B
		ev = C
		fl = fg
		fm = N
		goto aH
	}
	ew = dZ
	an = ai
	ao = K
	aO = aM
	aP = aN
	Z = F
	aQ = G
	aR = H
	aS = A
	aT = I
	aU = B
	aV = C
	a5 = fg
	a6 = N
	goto p
at:
	kG = *(*int32)(unsafe.Add(a, _consts[5]))
	cf = kG
	goto au
av:
	m.StepsLeft = b - 1
	Fn3992(m, cf, 16897828, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		h = cf
		i = d0
		j = d
		k = d1
		l = d2
		n = d3
		o = c
		p = d4
		q = d5
		r = d6
		s = d7
		t = d8
		u = d9
		v = ea
		x = fh
		y = fi
		w = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn8600(m, bm, 0, 4)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		h = bm
		i = cg
		j = d
		k = ch
		l = ci
		n = cj
		o = c
		p = ck
		q = cl
		r = cm
		s = cn
		t = co
		u = cp
		v = cq
		x = dr
		y = ds
		w = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16781612
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = kO
	cs = e + 32
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3992(m, cr, 16969377, cs)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		h = cr
		i = cs
		j = d
		k = eb
		l = ec
		n = ed
		o = c
		p = ee
		q = ef
		r = eg
		s = eh
		t = ei
		u = ej
		v = ek
		x = fj
		y = fk
		w = 9
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	kT = *(*int32)(unsafe.Add(a, _consts[6]))
	ct = kT
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3992(m, ct, 16840839, 0)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		h = ct
		i = el
		j = d
		k = em
		l = en
		n = eo
		o = c
		p = ep
		q = eq
		r = er
		s = es
		t = et
		u = eu
		v = ev
		x = fl
		y = fm
		w = 10
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gn = 1
	hl = bO
	goto aO
aP:
	kZ = *(*int32)(unsafe.Add(a, _consts[2]))
	cG = kZ
	goto aQ
aR:
	m.StepsLeft = b - 1
	k1 = Fn6074(m, Z, cG)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		h = cG
		i = an
		j = d
		k = ao
		l = aO
		n = aP
		o = c
		p = Z
		q = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		x = a5
		y = a6
		w = 11
		goto a
	}
	cH = k1
	goto aS
aT:
	k4 = base.B2i32(cH&-3 == 0)
	if cH&-3 == 0 {
		g0 = k4
		g1 = an
		eN = d
		eO = ao
		eP = aO
		eQ = aP
		eR = Z
		eS = aQ
		eT = aR
		eU = aS
		eV = aT
		eW = aU
		eX = aV
		fn = a5
		fo = a6
		goto bS
	}
	cI = base.B2i32(Z&1 == 0)
	goto aU
aV:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(g == 12) != 0 {
		goto dG
	}
	gp = aR
dH:
	gq = gp
	goto aW
dG:
	m.StepsLeft = b - 1
	k7 = Fn5900(m, Z)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		h = cI
		i = an
		j = d
		k = ao
		l = aO
		n = aP
		o = c
		p = Z
		q = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		x = a5
		y = a6
		w = 12
		goto a
	}
	gp = k7
	goto dH
aX:
	gr = ao
	gs = an
	goto aY
a0:
	lb = *(*int32)(unsafe.Add(a, _consts[2]))
	cN = lb
	cO = bo
	cP = ex
	bq = bp
	cQ = bn
	goto a1
a2:
	m.StepsLeft = b - 1
	ld = Fn6074(m, bq, cN)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		h = cN
		i = cO
		j = d
		k = cP
		l = bq
		n = bn
		o = c
		p = cJ
		q = cQ
		r = bo
		s = cK
		t = bp
		u = cL
		v = cM
		x = du
		y = dv
		w = 13
		goto a
	}
	cR = ld
	goto a3
a4:
	gx = base.B2i32(cR&-3 == 0)
	if cR&-3 == 0 {
		g2 = gx
		g3 = cO
		eY = d
		eZ = cP
		e0 = bq
		e1 = bn
		e2 = cJ
		e3 = cQ
		e4 = bo
		e5 = cK
		e6 = bp
		e7 = cL
		e8 = cM
		fp = du
		fq = dv
		goto bY
	}
	gy = gx
	goto a5
a7:
	cS = base.F64_eq(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000)))
	bP = D
	goto a8
a9:
	if cS != 0 {
		cX = cS
		bs = br
		R = bP
		goto i
	}
	cT = V & 1
	goto ba
bb:
	if cT != 0 {
		gB = cT
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	cU = e + 16
	goto bc
bd:
	gA = 1
	m.StepsLeft = b - 1
	lk = Fn8624(m, V, 60, gA, cU)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == gA {
		h = cU
		i = ab
		j = d
		k = z
		l = V
		n = br
		o = c
		p = ap
		q = W
		r = aq
		s = ac
		t = ad
		u = P
		v = Q
		x = bP
		y = D
		w = 14
		goto a
	}
	ey = lk
	goto be
bf:
	if ey != 0 {
		goto dI
	}
	ez = 18693936
dJ:
	mK = *(*float64)(unsafe.Add(a, uint32(ez)))
	cX = ez
	bs = br
	R = mK
	goto i
dI:
	ez = 18693928
	goto dJ
bh:
	cV = V >> 1
	cW = base.B2i32(1581 < cV)
	if cW == 0 {
		goto dK
	}
	gC = base.B2i32(uint32(cV) < 1931)
	if uint32(cV) < 1931 {
		eD = gC
		aW = ab
		au = V
		eE = cW
		eF = ap
		av = W
		eG = aq
		a7 = bP
		goto r
	}
	mM = *(*float64)(unsafe.Add(a, _consts[7]))
	gD = gC
	gE = cW
	hn = mM
	goto bi
dK:
	mL = *(*float64)(unsafe.Add(a, _consts[4]))
	cX = cV
	bs = cW
	R = mL
	goto i
bj:
	lp = base.B2i32(base.F64_lt(R, float64(0)) == 0)
	if base.F64_lt(R, float64(0)) == 0 {
		eD = lp
		aW = ab
		au = V
		eE = bs
		eF = ap
		av = W
		eG = aq
		a7 = R
		goto r
	}
	cY = e + 104
	ar = e + 100
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn350(m, V, float64(-1), cY, ar)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		h = cY
		i = ab
		j = d
		k = z
		l = V
		n = ar
		o = c
		p = ap
		q = W
		r = aq
		s = ac
		t = ad
		u = P
		v = Q
		x = R
		y = D
		w = 15
		goto a
	}
	goto bm
bn:
	if ab < 0 {
		goto dL
	}
	aj = ab
dM:
	lt = base.B2i32(uint32(aj-13) < 4294967284)
	if uint32(aj-13) < 4294967284 {
		dp = lt
		bA = aj
		bB = d
		bC = z
		bD = V
		bE = ar
		bF = ap
		bG = W
		bH = aq
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+100))
	cZ = base.I32_rem_s(ak, int32(100))
	if ak&3 == 0 {
		goto dN
	}
dO:
	if ak < 0 {
		goto dP
	}
	lv = base.I32_rem_u_s(ak, int32(400))
	gF = lv
dQ:
	gG = base.B2i32(gF == 0)
dR:
	c0 = *(*int32)(unsafe.Add(a, uint32(gG*52+aj<<2)+uint32(_consts[8])))
	eA = base.B2i32(W < 0)
	if W < 0 {
		goto dS
	}
	as = W
dT:
	if as <= 0 {
		dp = c0
		bA = aj
		bB = d
		bC = z
		bD = ak
		bE = ar
		bF = cZ
		bG = as
		bH = eA
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	lw = base.B2i32(c0 < as)
	if c0 < as {
		dp = lw
		bA = aj
		bB = d
		bC = z
		bD = ak
		bE = ar
		bF = cZ
		bG = as
		bH = eA
		bI = ac
		bJ = ad
		bK = P
		bL = Q
		bQ = R
		bR = D
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ae == 0 {
		at = ae
		goto d
	}
	if ae&3 != 0 {
		at = ae
		goto d
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if lx&31 != 15 {
		at = ae
		goto d
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	if ly != 3 {
		at = ae
		goto d
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	at = lz
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	bt = at
	c1 = aj
	bu = ak
	c2 = base.B2i32(at == 0)
	c3 = cZ
	bv = as
	c4 = eA
	goto bo
dL:
	aj = ab + 13
	goto dM
dN:
	if cZ != 0 {
		gG = 1
		goto dR
	}
	goto dO
dP:
	lu = base.I32_rem_u_s(ak^-1, int32(400))
	gF = 399 - lu
	goto dQ
dS:
	as = W + c0 + 1
	goto dT
bp:
	if c2 != 0 {
		c5 = c2
		goto q
	}
	eB = bt & 3
	if eB != 0 {
		c5 = eB
		goto q
	}
	eC = eB
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4466(m, d, bt)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		h = bt
		i = c1
		j = d
		k = z
		l = bu
		n = eC
		o = c
		p = c3
		q = bv
		r = c4
		s = ac
		t = ad
		u = P
		v = Q
		x = R
		y = D
		w = 16
		goto a
	}
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	gH = c1 << 22
	gI = gH | bv<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gI
	gN = gI
	eK = gH
	c9 = bu
	da = c5
	db = c3
	dc = bv
	dd = c4
	de = ac
	df = ad
	dw = R
	goto bG
bu:
	c6 = e + 104
	aX = e + 100
	aY = e + 88
	aZ = e + 96
	a0 = e + 84
	a1 = e + 92
	goto bv
bw:
	m.StepsLeft = b - 1
	lG = Fn351(m, au, aW, av, D, c6, aX, aZ, a1, aY, a0)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		h = c6
		i = aW
		j = d
		k = z
		l = au
		n = aX
		o = c
		p = aY
		q = av
		r = aZ
		s = a0
		t = a1
		u = P
		v = Q
		x = a7
		y = D
		w = 17
		goto a
	}
	c7 = lG
	goto bx
by:
	lJ = base.B2i32(c7 == 0)
	if c7 == 0 {
		g4 = lJ
		g5 = aW
		g6 = d
		g7 = z
		g8 = au
		g9 = aX
		ha = aY
		hb = av
		hc = aZ
		hd = a0
		he = a1
		hf = P
		hg = Q
		ho = a7
		hp = D
		goto b9
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if af == 0 {
		aw = af
		goto e
	}
	if af&3 != 0 {
		aw = af
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(af)))
	if lK&31 != 15 {
		aw = af
		goto e
	}
	lL = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if lL != 3 {
		aw = af
		goto e
	}
	lM = *(*int32)(unsafe.Add(a, uint32(af+12)))
	aw = lM
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	bw = aw
	c8 = base.B2i32(aw == 0)
	goto bz
bA:
	if c8 != 0 {
		eJ = c8
		goto s
	}
	eH = bw & 3
	if eH != 0 {
		eJ = eH
		goto s
	}
	eI = eH
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn4466(m, d, bw)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		h = bw
		i = eI
		j = d
		k = z
		l = au
		n = aX
		o = c
		p = aY
		q = av
		r = aZ
		s = a0
		t = a1
		u = P
		v = Q
		x = a7
		y = D
		w = 18
		goto a
	}
	goto bD
bE:
	lR = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lS
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	lT = *(*int32)(unsafe.Add(a, uint32(e)+96))
	gJ = lT << 22
	lU = *(*int32)(unsafe.Add(a, uint32(e)+92))
	gK = gJ | lU<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gK
	gL = gK
	gM = gJ
	goto bF
bH:
	eL = gN
	goto bI
bJ:
	if eL != 0 {
		goto z
	}
	if z&3 != 0 {
		goto z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = eK
	gR = lX & 31
dU:
	gS = gR - 10
	switch gS {
	case 0:
		bx = gS
		by = ax
		goto k
	default:
		gW = ax
	case 5:
		goto dV
	case 11:
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	lY = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = lY
	dh = gW
	goto bK
dV:
	gU = *(*int32)(unsafe.Add(a, uint32(z+12)))
	gV = base.B2i32(gU != 1)
	if gU != 1 {
		bx = gV
		by = ax
		goto k
	}
	dj = gV
	dk = ax
	bz = d
	goto j
dW:
	gT = base.B2i32(2 <= uint32(z))
	if 2 <= uint32(z) {
		bx = gT
		by = ax
		goto k
	}
	dj = gT
	dk = ax
	bz = d
	goto j
z:
	gO = base.I32_rotl(z, int32(31))
	eM = base.B2i32(5 < uint32(gO))
	gP = 1
	if gP<<(uint(gO)%32)&43 != 0 {
		goto dY
	}
	gQ = gP
dZ:
	if gQ == 0 {
		gW = eM
		goto dX
	}
	ax = eM
	gR = z&1 | 20
	goto dU
dY:
	gQ = eM
	goto dZ
bL:
	gX = 1
	m.StepsLeft = b - 1
	l3 = Fn8624(m, z, dg, gX, e)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == gX {
		h = dg
		i = dh
		j = d
		k = z
		l = c9
		n = da
		o = c
		p = db
		q = dc
		r = dd
		s = de
		t = df
		u = P
		v = Q
		x = dw
		y = D
		w = 19
		goto a
	}
	di = l3
	goto bM
bN:
	gY = l5
	goto bO
bP:
	m.StepsLeft = b - 1
	l7 = Fn285(m, d, z)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		h = bx
		i = by
		j = d
		k = z
		l = c9
		n = da
		o = c
		p = db
		q = dc
		r = dd
		s = de
		t = df
		u = P
		v = Q
		x = dw
		y = D
		w = 20
		goto a
	}
	gZ = l7
	goto bQ
bR:
	m.G0 = e + 112
	m.StepsLeft = b
	return bz
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 16855940
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	dl = mb
	dm = e + 48
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3992(m, dl, 16969377, dm)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		h = dl
		i = dm
		j = eN
		k = eO
		l = eP
		n = eQ
		o = c
		p = eR
		q = eS
		r = eT
		s = eU
		t = eV
		u = eW
		v = eX
		x = fn
		y = fo
		w = 21
		goto a
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16831890
	mg = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = mg
	do = e - -64
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3992(m, dn, 16969377, do)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		h = dn
		i = do
		j = eY
		k = eZ
		l = e0
		n = e1
		o = c
		p = e2
		q = e3
		r = e4
		s = e5
		t = e6
		u = e7
		v = e8
		x = fp
		y = fq
		w = 22
		goto a
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	ml = *(*int32)(unsafe.Add(a, _consts[6]))
	dq = ml
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3992(m, dq, 16871044, 0)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		h = dq
		i = bA
		j = bB
		k = bC
		l = bD
		n = bE
		o = c
		p = bF
		q = bG
		r = bH
		s = bI
		t = bJ
		u = bK
		v = bL
		x = bQ
		y = bR
		w = 23
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	mq = *(*int32)(unsafe.Add(a, _consts[6]))
	e9 = mq
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn3992(m, e9, 16871044, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		h = e9
		i = g5
		j = g6
		k = g7
		l = g8
		n = g9
		o = c
		p = ha
		q = hb
		r = hc
		s = hd
		t = he
		u = hf
		v = hg
		x = ho
		y = hp
		w = 24
		goto a
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eU, eV, eW, eX, eY, C, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, z, w, x, y, u, cU, cV, cW, cX, bC, e9, fa, fb, fc, fd int32
	var fe, ff, e, fg, fh, cY, cZ, bD, bE, r, fi, c0, c1, bF, fj, c2 int32
	var c3, c4, c, ay, W, fk, K, bG, c5, fl, c6, c7, bH, fm, fn, c8 int32
	var X, c9, fo, bI, Y, bJ, fp, da, db, fq, fr, fs, ft, fu, bK, fv int32
	var fw, fx, az, bL, dc, fy, fz, fA, fB, fC, fD, fE, dd, fF, fG, bM int32
	var fH, de, fI, fJ, df, fK, fL, fM, fN, fO, fP, fQ, bN, fR, fS, fT int32
	var dg, fU, bO, fV, fW, aA, aB, fX, bP, fY, fZ, dh, f0, di, dj, dk int32
	var aC, d, f, f1, t, f2, f3, aD, f4, f5, f6, bQ, f7, Z, dl, f8 int32
	var aE, f9, ga, aa, gb, dm, gc, gd, ge, gf, gg, bR, gh, gi, gj, aF int32
	var bS, dn, gk, gl, gm, gn, gp, gq, gr, do, gs, gt, bT, gu, dp, gv int32
	var gw, dq, gx, gy, gz, gA, gB, gC, gD, bU, gE, gF, gG, dr, gH, bV int32
	var gI, gJ, aG, aH, gK, ds, gL, gM, dt, gN, aI, du, aJ, gO, gP, ab int32
	var gQ, dv, gR, gS, gT, gU, gV, bW, gW, gX, gY, aK, bX, dw, gZ, g0 int32
	var g1, g2, g3, g4, g5, dx, g6, g7, bY, g8, dy, g9, ha, dz, hb, hc int32
	var hd, he, hf, hg, hh, bZ, hi, hj, hk, dA, hl, b0, hm, hn, aL, ho int32
	var dB, hp, hq, dC, hr, N, dD, aM, hs, dE, ht, aN, aO, hu, dF, b1 int32
	var dG, hv, aP, dH, b2, dI, hw, ac, aQ, b3, aR, hx, dJ, hy, hz, hA int32
	var hB, hC, b4, hD, hE, hF, aS, b5, dK, hG, hH, hI, hJ, hK, hL, hM int32
	var dL, hN, hO, b6, hP, dM, hQ, hR, dN, hS, hT, hU, hV, hW, hX, hY int32
	var b7, hZ, h0, h1, dO, h2, b8, h3, h4, aT, aU, h5, dP, h6, h7, dQ int32
	var b9, ca, cb, cc, h8, h9, D, L, aV, I, ia, dR, ib, aW, ad, ic int32
	var dS, id, dT, dU, aX, dV, dW, dX, ie, ae, cd, aY, ig, dY, ih, ii int32
	var ij, ik, il, ce, im, in, io, aZ, cf, dZ, ip, iq, ir, is, it, iu int32
	var iv, d0, iw, ix, cg, iy, d1, iz, iA, d2, iB, iC, iD, iE, iF, iG int32
	var iH, ch, iI, iJ, iK, d3, iL, ci, iM, iN, a0, a1, iO, d4, iP, iQ int32
	var d5, a2, af, ag, iR, iS, iT, iU, iV, iW, a3, iX, iY, iZ, i0, ah int32
	var d6, cj, ai, i1, i2, i3, i4, i5, i6, i7, d7, i8, i9, a4, ja, d8 int32
	var jb, jc, B, jd, d9, je, jf, jg, jh, ji, jj, jk, jl, a5, jm, jn int32
	var jo, ea, jp, a6, jq, jr, js, jt, ju, jv, aj, jw, jx, jy, jz, jA int32
	var ck, ak, eb, cl, al, jB, jC, jD, jE, jF, jG, jH, ec, jI, jJ, a7 int32
	var jK, ed, jL, jM, A, jN, ee, jO, jP, jQ, jR, jS, jT, jU, jV, am int32
	var jW, jX, jY, ef, jZ, cm, j0, a8, eg, a9, ba, cn, O, j1, co, j2 int32
	var bb, bc, bd, j3, j4, j5, cp, j6, P, eh, be, Q, bf, G, bg, j7 int32
	var j8, bh, j9, cq, ka, kb, cr, kc, kd, bi, ke, cs, kf, kg, ct, kh int32
	var R, ei, bj, S, an, v, bk, ki, kj, bl, kk, kl, km, cu, kn, ko int32
	var bm, kp, kq, kr, cv, ks, kt, ku, kv, ao, ej, ap, T, U, H, V int32
	var kw, bn, kx, ky, aq, kz, ek, kA, kB, kC, kD, kE, cw, kF, kG, kH int32
	var bo, cx, el, kI, kJ, kK, kL, kM, kN, kO, em, kP, kQ, cy, kR, en int32
	var kS, kT, eo, kU, kV, kW, kX, kY, kZ, k0, cz, k1, k2, k3, ep, k4 int32
	var cA, k5, k6, bp, bq, k7, eq, k8, k9, er, la, br, es, cB, lb, lc int32
	var ar, ld, et, le, lf, lg, lh, li, cC, lj, lk, ll, bs, cD, eu, lm int32
	var ln, lo, lp, lq, lr, ls, ev, lt, lu, cE, lv, ew, lw, lx, ex, ly int32
	var lz, lA, lB, lC, lD, lE, cF, lF, lG, lH, ey, lI, cG, lJ, lK, bt int32
	var bu, lL, ez, lM, lN, eA, lO, as, eB, at, au, av, J, aw, lP, bv int32
	var lQ, lR, ax, lS, eC, lT, lU, lV, lW, lX, cH, lY, lZ, l5, bw, cI int32
	var eD, l6, l7, l8, l9, ma, mb, mc, eE, md, me, cJ, mf, eF, mg, mh int32
	var eG, mi, mj, mk, ml, mm, mn, mo, cK, mp, mq, mr, eH, ms, cL, mt int32
	var mu, bx, by, mv, eI, mw, mx, eJ, my, bz, eK, cM, mz, mA, bA, mB int32
	var eL, mC, mD, mE, mF, mG, cN, mH, mI, mJ, bB, cO, eM, mK, mL, mM int32
	var mN, mO, mP, mQ, eN, mR, mS, cP, mT, eO, mU, mV, eP, mW, mX, mY int32
	var mZ, m0, m1, m2, cQ, m3, m4, m5, eQ, m6, cR, m7, m8, cS, cT, m9 int32
	var eR, na, nb, s, nc, g, h, i, j, k, l, n, o, p, q, nd int32
	var ne, nf, ng, nh, ni, E, nj, nk, nl int32
	var eS, nm, nn, eT, no, np int64
	_ = na
	F = 0
	eU = m.G1
	if eU == 2 {
		goto v
	}
	z = l0
	w = l1
	x = l2
	y = l3
	u = l4
	cU = F
	cV = F
	cW = F
	cX = F
	bC = F
w:
	e9 = m.G1
	if e9 == 2 {
		goto x
	}
	e = F
y:
	fg = m.G1
	if fg == 0 {
		goto z
	}
	bD = cU
	bE = cV
	r = cW
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	c = bD
	ay = bE
	W = cX
C:
	fk = m.G1
	if fk == 0 {
		goto D
	}
	bI = ay
	Y = W
	bJ = bC
E:
	fp = m.G1
	da = 0
	if base.B2i32(fp == da)|base.B2i32(e == da) != 0 {
		goto F
	}
	bO = bI
G:
	fV = m.G1
	if fV == 0 {
		goto H
	}
	aA = bO
	aB = bJ
I:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	dh = aA
K:
	f0 = m.G1
	if f0 == 0 {
		goto L
	}
	dj = dh
	dk = Y
M:
	aC = dj
	d = dk
	f = aB
c:
	f1 = m.G1
	if f1 != 0 {
		goto N
	}
	t = d&127 - 1
O:
	f2 = m.G1
	if f2 == 0 {
		goto P
	}
	aD = w
Q:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bQ = z
S:
	f7 = m.G1
	if f7 == 0 {
		goto T
	}
	Z = bQ
	dl = aD
U:
	f8 = m.G1
	if f8 != 0 {
		goto V
	}
	aE = x - 1
W:
	f9 = m.G1
	if f9 == 0 {
		goto X
	}
	aa = aE
Y:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	bV = Z
aa:
	gI = m.G1
	if gI == 0 {
		goto ab
	}
	aG = bV
	aH = x
ac:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	dt = aG
ae:
	gN = m.G1
	if gN == 0 {
		s = c
		goto b
	}
	aI = dt
	du = aa
	aJ = aH
af:
	gO = m.G1
	if gO == 0 {
		goto ag
	}
	ab = du
ah:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	b0 = aI
aj:
	hm = m.G1
	if hm == 0 {
		goto ak
	}
	aL = b0
al:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 6) != 0 {
		goto am
	}
	dC = aL
an:
	hr = m.G1
	if hr == 0 {
		s = c
		goto b
	}
	N = dC
	dD = ab
	aM = aJ
ao:
	hs = m.G1
	if hs == 0 {
		goto ap
	}
	aN = dD
	aO = y
aq:
	hu = m.G1
	if hu == 0 {
		goto ar
	}
	ac = N
	aQ = aN
	b3 = aM
	aR = aO
as:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
	b8 = aQ
au:
	h3 = m.G1
	if h3 == 0 {
		goto av
	}
	aT = b8
	aU = b3
aw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	dQ = ac
ay:
	b9 = dQ
	ca = aT
	cb = aU
	cc = aR
f:
	h8 = m.G1
	if h8 == 0 {
		goto az
	}
	D = b9
	L = ca
	aV = cb
	I = cc
aA:
	ia = m.G1
	if ia == 0 {
		goto aB
	}
	aW = u
	ad = c
aC:
	ic = m.G1
	if ic == 0 {
		goto aD
	}
	ae = aV
	cd = aW
	aY = ad
aE:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 9) != 0 {
		goto aF
	}
	ci = cd
aG:
	iM = m.G1
	if iM == 0 {
		goto aH
	}
	a0 = ci
	a1 = aY
aI:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	d5 = ae
aK:
	a2 = d5
	af = a0
	ag = a1
g:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 11) != 0 {
		goto aL
	}
	a6 = a2
aM:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	cm = ag
aO:
	j0 = m.G1
	if j0 == 0 {
		s = cm
		goto b
	}
	a8 = D
	eg = L
	a9 = a6
	ba = I
	cn = af
	O = cm
aP:
	j1 = m.G1
	if j1 == 0 {
		goto aQ
	}
	bb = eg
	bc = cn
	bd = t
aR:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 13) != 0 {
		goto aS
	}
	cp = a8
aT:
	j6 = m.G1
	if j6 == 0 {
		goto aU
	}
	P = cp
	eh = bb
	be = a9
	Q = ba
	bf = bc
	G = O
	bg = bd
aV:
	j7 = m.G1
	if j7 == 0 {
		goto aW
	}
	bh = eh
aX:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(e == 14) != 0 {
		goto aY
	}
	cr = bh
aZ:
	kc = m.G1
	if kc == 0 {
		goto a0
	}
	bi = cr
a1:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
	ct = P
a3:
	kh = m.G1
	if kh == 0 {
		goto a4
	}
	R = ct
	ei = bi
	bj = be
	S = Q
	an = bf
	v = G
	bk = bg
a5:
	ki = m.G1
	if ki == 0 {
		goto a6
	}
	bl = ei
a7:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
	cu = bl
a9:
	kn = m.G1
	if kn == 0 {
		goto ba
	}
	bm = cu
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
	cv = R
bd:
	ks = m.G1
	if ks == 0 {
		goto be
	}
	ao = cv
	ej = bm
	ap = bj
	T = S
	U = an
	H = v
	V = bk
bf:
	kw = m.G1
	if kw != 0 {
		goto bg
	}
	bn = ap - 1
bh:
	kx = m.G1
	if kx == 0 {
		goto bi
	}
	aq = bn
bj:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(e == 18) != 0 {
		goto bk
	}
	cA = ao
bl:
	k5 = m.G1
	if k5 == 0 {
		goto bm
	}
	bp = cA
	bq = ap
bn:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(e == 19) != 0 {
		goto bo
	}
	er = bp
bp:
	la = m.G1
	if la == 0 {
		s = H
		goto b
	}
	br = er
	es = aq
	cB = bq
bq:
	lb = m.G1
	if lb == 0 {
		goto br
	}
	ar = es
bs:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 20) != 0 {
		goto bt
	}
	cG = br
bu:
	lJ = m.G1
	if lJ == 0 {
		goto bv
	}
	bt = cG
	bu = cB
bw:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 21) != 0 {
		goto bx
	}
	eA = bt
by:
	lO = m.G1
	if lO == 0 {
		s = H
		goto b
	}
	as = eA
	eB = ar
	at = bu
	au = T
	av = U
	J = H
	aw = V
bz:
	lP = m.G1
	if lP != 0 {
		goto bA
	}
	bv = at - 1
bB:
	lQ = m.G1
	if lQ == 0 {
		goto bC
	}
	ax = bv
bD:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(e == 22) != 0 {
		goto bE
	}
	cL = as
bF:
	mt = m.G1
	if mt == 0 {
		goto bG
	}
	bx = cL
	by = at
bH:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 23) != 0 {
		goto bI
	}
	eJ = bx
bJ:
	my = m.G1
	if my == 0 {
		s = J
		goto b
	}
	bz = eJ
	eK = ax
	cM = by
bK:
	mz = m.G1
	if mz == 0 {
		goto bL
	}
	bA = eK
bM:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 24) != 0 {
		goto bN
	}
	cR = bz
bO:
	m7 = m.G1
	if m7 == 0 {
		goto bP
	}
	cS = cR
	cT = cM
bQ:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(e == 25) != 0 {
		goto bR
	}
bS:
	s = J
b:
	nc = m.G1
	if nc == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 40
	eY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	z = eZ
	w = e8
	x = e0
	y = e1
	u = e2
	cU = e3
	cV = e4
	cW = e5
	cX = e6
	bC = e7
	goto w
a:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = q
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = p
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 40
	m.StepsLeft = b
	return 0
x:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	e = ff
	goto y
z:
	fh = m.G0
	cY = fh - 144
	m.G0 = cY
	cZ = 0
	bD = cZ
	bE = base.B2i32(w == cZ)
	r = cY
	goto A
B:
	if bE != 0 {
		s = bD
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c0&32512 == 17920 {
		goto bU
	}
	c2 = w
	c3 = c0
bV:
	c4 = int32(uint32(c3) >> 8)
	c = c2
	ay = base.B2i32(6 < uint32(c4&127-24))
	W = c4
	goto C
bU:
	c1 = 0
	bF = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if bF == c1 {
		s = c1
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bF)))
	c2 = bF
	c3 = fj
	goto bV
D:
	if ay != 0 {
		aC = ay
		d = W
		f = bC
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = base.B2i32(K == 0)
	if K == 0 {
		aC = K
		d = W
		f = bG
		goto c
	}
	if K == 0 {
		X = 1
		goto d
	}
	c5 = 0
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(fl)>>8)&127 - 43 {
	case 0:
		c7 = K
		goto h
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto e
	case 2:
		goto bW
	default:
		X = c5
	}
d:
	c9 = base.B2i32(X == 0)
	if X == 0 {
		aC = c9
		d = W
		f = bG
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)+256))
	bI = c9
	Y = fo
	bJ = bG
	goto E
e:
	X = 1
	goto d
h:
	bH = c7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	m.StepsLeft = b - 1
	fn = Fn944(m, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		X = c5
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if c8 != 0 {
		bH = c8
		goto bX
	}
	goto e
bW:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if c6 == 0 {
		goto e
	}
	c7 = c6
	goto h
F:
	db = 0
	fq = m.G1
	if fq == 2 {
		goto bY
	}
	az = 16941745
	bL = 46
	dc = db
bZ:
	fy = m.G1
	if fy == 2 {
		goto b0
	}
	dd = db
b1:
	fF = m.G1
	if fF == 0 {
		goto b2
	}
	bM = dc
b3:
	fH = m.G1
	de = 0
	if base.B2i32(fH == de)|base.B2i32(dd == de) != 0 {
		goto b4
	}
	df = az
b5:
	fK = m.G1
	if fK == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fU = m.G1
	if fU == 1 {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = bI
		o = Y
		p = bJ
		q = 0
		goto a
	}
	bO = dg
	goto G
bY:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(bK)))
	fw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	az = fv
	bL = fw
	dc = fx
	goto bZ
b7:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	dg = 0
	goto i
b0:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	dd = fE
	goto b1
b2:
	fG = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = fG
	goto b3
b4:
	m.StepsLeft = b - 1
	fI = Fn7551(m, bM, az, bL, 2)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto b7
	}
	df = fI
	goto b5
b6:
	dg = df
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = bO
	fW = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = fW
	aB = r + 128
	goto I
J:
	bP = 1
	m.StepsLeft = b - 1
	fY = Fn8624(m, Y, aA, bP, aB)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == bP {
		g = z
		h = w
		i = x
		j = y
		k = u
		l = c
		n = aA
		o = Y
		p = aB
		q = bP
		goto a
	}
	dh = fY
	goto K
L:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	dj = di
	dk = int32(uint32(di) >> 8)
	goto M
N:
	t = aC
	goto O
P:
	switch t {
	case 0:
		a8 = z
		eg = w
		a9 = x
		ba = y
		cn = u
		O = c
		goto aP
	default:
		s = c
		goto b
	case 17:
	case 21, 22:
		P = z
		eh = w
		be = x
		Q = y
		bf = u
		G = c
		bg = t
		goto aV
	case 58, 59, 60, 61, 108, 110:
		as = z
		eB = w
		at = x
		au = y
		av = u
		J = c
		aw = t
		goto bz
	case 62, 63, 66, 109:
		Z = z
		dl = w
		goto U
	case 67:
		N = z
		dD = w
		aM = x
		goto ao
	case 68:
		D = z
		L = w
		aV = x
		I = y
		goto aA
	case 89, 90:
		R = z
		ei = w
		bj = x
		S = y
		an = u
		v = c
		bk = t
		goto a5
	case 100, 101:
		ao = z
		ej = w
		ap = x
		T = y
		U = u
		H = c
		V = t
		goto bf
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = f3
	goto Q
R:
	m.StepsLeft = b - 1
	f5 = Fn784(m, z, aD, x, y, u)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = z
		h = aD
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 2
		goto a
	}
	bQ = f5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ
	s = c
	goto b
V:
	aE = dl
	goto W
X:
	switch aE {
	case 0:
	case 1:
		aI = Z
		du = aE
		aJ = x
		goto af
	default:
		s = c
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	aa = ga
	goto Y
Z:
	dm = 0
	gc = m.G1
	if gc == 2 {
		goto b8
	}
	aF = 16839935
	bS = 27
	dn = dm
b9:
	gk = m.G1
	if gk == 2 {
		goto ca
	}
	do = dm
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
	bT = dn
cd:
	gu = m.G1
	dp = 0
	if base.B2i32(gu == dp)|base.B2i32(do == dp) != 0 {
		goto ce
	}
	dq = aF
cf:
	gx = m.G1
	if gx == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gH = m.G1
	if gH == 1 {
		g = Z
		h = aa
		i = x
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 3
		goto a
	}
	bV = dr
	goto aa
b8:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	gi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aF = gh
	bS = gi
	dn = gj
	goto b9
ch:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	dr = 0
	goto j
ca:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	do = gr
	goto cb
cc:
	gt = *(*int32)(unsafe.Add(a, _consts[9]))
	bT = gt
	goto cd
ce:
	m.StepsLeft = b - 1
	gv = Fn7551(m, bT, aF, bS, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto ch
	}
	dq = gv
	goto cf
cg:
	dr = dq
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bV
	gJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aG = gJ
	aH = r + 16
	goto ac
ad:
	ds = 1
	m.StepsLeft = b - 1
	gL = Fn8624(m, aa, aG, ds, aH)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == ds {
		g = aG
		h = aa
		i = aH
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 4
		goto a
	}
	dt = gL
	goto ae
ag:
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	ab = gP
	goto ah
ai:
	dv = 0
	gR = m.G1
	if gR == 2 {
		goto ci
	}
	aK = 16833137
	bX = 27
	dw = dv
cj:
	gZ = m.G1
	if gZ == 2 {
		goto ck
	}
	dx = dv
cl:
	g6 = m.G1
	if g6 == 0 {
		goto cm
	}
	bY = dw
cn:
	g8 = m.G1
	dy = 0
	if base.B2i32(g8 == dy)|base.B2i32(dx == dy) != 0 {
		goto co
	}
	dz = aK
cp:
	hb = m.G1
	if hb == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hl = m.G1
	if hl == 1 {
		g = aI
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 5
		goto a
	}
	b0 = dA
	goto aj
ci:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bW)))
	gX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aK = gW
	bX = gX
	dw = gY
	goto cj
cr:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	dA = 0
	goto k
ck:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dx = g5
	goto cl
cm:
	g7 = *(*int32)(unsafe.Add(a, _consts[9]))
	bY = g7
	goto cn
co:
	m.StepsLeft = b - 1
	g9 = Fn7551(m, bY, aK, bX, 2)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto cr
	}
	dz = g9
	goto cp
cq:
	dA = dz
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	hn = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = hn
	goto al
am:
	dB = 1
	m.StepsLeft = b - 1
	hp = Fn8624(m, ab, aL, dB, r)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == dB {
		g = aL
		h = ab
		i = aJ
		j = y
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 6
		goto a
	}
	dC = hp
	goto an
ap:
	dE = *(*int32)(unsafe.Add(a, uint32(N)+148))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	aN = dE
	aO = base.B2i32(ht != 45)
	goto aq
ar:
	if aO != 0 {
		aP = aO
		goto l
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	b1 = base.B2i32(dF != 101)
	if dF != 101 {
		aP = b1
		goto l
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	hv = base.B2i32(dG == 0)
	if dG == 0 {
		b9 = N
		ca = hv
		cb = aM
		cc = b1
		goto f
	}
	aP = b1
l:
	dH = 16839880
	b2 = aM - 1
	switch b2 {
	case 0:
		dI = dH
	case 1:
		goto cs
	default:
		b9 = N
		ca = dH
		cb = b2
		cc = aP
		goto f
	}
ct:
	hw = *(*int32)(unsafe.Add(a, uint32(N)+256))
	ac = hw
	aQ = dI
	b3 = b2
	aR = aP
	goto as
cs:
	dI = 16833053
	goto ct
at:
	dJ = 0
	hy = m.G1
	if hy == 2 {
		goto cu
	}
	aS = aQ
	b5 = 26
	dK = dJ
cv:
	hG = m.G1
	if hG == 2 {
		goto cw
	}
	dL = dJ
cx:
	hN = m.G1
	if hN == 0 {
		goto cy
	}
	b6 = dK
cz:
	hP = m.G1
	dM = 0
	if base.B2i32(hP == dM)|base.B2i32(dL == dM) != 0 {
		goto cA
	}
	dN = aS
cB:
	hS = m.G1
	if hS == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h2 = m.G1
	if h2 == 1 {
		g = ac
		h = aQ
		i = b3
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 7
		goto a
	}
	b8 = dO
	goto au
cu:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 12
	hC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(b4)))
	hE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aS = hD
	b5 = hE
	dK = hF
	goto cv
cD:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	dO = 0
	goto m
cw:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dL = hM
	goto cx
cy:
	hO = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = hO
	goto cz
cA:
	m.StepsLeft = b - 1
	hQ = Fn7551(m, b6, aS, b5, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cD
	}
	dN = hQ
	goto cB
cC:
	dO = dN
	goto m
av:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = b8
	h4 = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = h4
	aU = r + 32
	goto aw
ax:
	dP = 1
	m.StepsLeft = b - 1
	h6 = Fn8624(m, ac, aT, dP, aU)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == dP {
		g = ac
		h = aT
		i = aU
		j = aR
		k = u
		l = c
		n = t
		o = d
		p = f
		q = 8
		goto a
	}
	dQ = h6
	goto ay
az:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h9&-32513 | 14336
	s = c
	goto b
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+148))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	aW = base.B2i32(ib != 45)
	ad = dR
	goto aC
aD:
	if aW != 0 {
		aX = aW
		goto n
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	id = base.B2i32(dS != 101)
	if dS != 101 {
		aX = id
		goto n
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	dU = base.B2i32(dT == 0)
	if dT == 0 {
		a2 = aV
		af = dU
		ag = ad
		goto g
	}
	aX = dU
n:
	dV = 16839880
	dW = aV - 1
	switch dW {
	case 0:
		dX = dV
	case 1:
		goto cE
	default:
		a2 = dW
		af = aX
		ag = dV
		goto g
	}
cF:
	ie = *(*int32)(unsafe.Add(a, uint32(D)+256))
	ae = ie
	cd = aX
	aY = dX
	goto aE
cE:
	dX = 16833053
	goto cF
aF:
	dY = 0
	ih = m.G1
	if ih == 2 {
		goto cG
	}
	aZ = aY
	cf = 26
	dZ = dY
cH:
	ip = m.G1
	if ip == 2 {
		goto cI
	}
	d0 = dY
cJ:
	iw = m.G1
	if iw == 0 {
		goto cK
	}
	cg = dZ
cL:
	iy = m.G1
	d1 = 0
	if base.B2i32(iy == d1)|base.B2i32(d0 == d1) != 0 {
		goto cM
	}
	d2 = aZ
cN:
	iB = m.G1
	if iB == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iL = m.G1
	if iL == 1 {
		g = D
		h = L
		i = ae
		j = I
		k = cd
		l = aY
		n = t
		o = d
		p = f
		q = 9
		goto a
	}
	ci = d3
	goto aG
cG:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(ce)))
	in = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	aZ = im
	cf = in
	dZ = io
	goto cH
cP:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = cg
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	d3 = 0
	goto o
cI:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	d0 = iv
	goto cJ
cK:
	ix = *(*int32)(unsafe.Add(a, _consts[9]))
	cg = ix
	goto cL
cM:
	m.StepsLeft = b - 1
	iz = Fn7551(m, cg, aZ, cf, 2)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto cP
	}
	d2 = iz
	goto cN
cO:
	d3 = d2
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ci
	iN = *(*int32)(unsafe.Add(a, _consts[11]))
	a0 = iN
	a1 = r + 48
	goto aI
aJ:
	d4 = 1
	m.StepsLeft = b - 1
	iP = Fn8624(m, ae, a0, d4, a1)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == d4 {
		g = D
		h = L
		i = ae
		j = I
		k = a0
		l = a1
		n = t
		o = d
		p = f
		q = 10
		goto a
	}
	d5 = iP
	goto aK
aL:
	iS = m.G1
	if iS == 2 {
		goto cQ
	}
	ah = I
	d6 = F
	cj = 4087
	ai = D
cR:
	i1 = m.G1
	if i1 == 2 {
		goto cS
	}
	d7 = F
cT:
	i8 = m.G1
	if i8 == 0 {
		goto cU
	}
	a4 = d6
cV:
	ja = m.G1
	d8 = 0
	if base.B2i32(ja == d8)|base.B2i32(d7 == d8) != 0 {
		goto cW
	}
	B = a4
cX:
	jd = m.G1
	if jd == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jp = m.G1
	if jp == 1 {
		g = D
		h = L
		i = a2
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 11
		goto a
	}
	a6 = ea
	goto aM
cQ:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 16
	iW = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(a3)))
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ah = iZ
	d6 = i0
	cj = iY
	ai = iX
	goto cR
cZ:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ai
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a4
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 16
	ea = 0
	goto p
cS:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	d7 = i7
	goto cT
cU:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+204))
	a4 = i9
	goto cV
cW:
	m.StepsLeft = b - 1
	jb = Fn5867(m, a4, 50, 28)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cZ
	}
	B = jb
	goto cX
cY:
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = eS
	*(*int64)(unsafe.Add(a, uint32(B+12))) = eS
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 12800
	nm = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = nn
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cj
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+208))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(ai)+208)) = d9 + 1
	je = *(*int32)(unsafe.Add(a, uint32(B)))
	jf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(B))) = je&32767 | jf<<15
	ea = B
	goto p
aN:
	jr = m.G1
	if jr == 2 {
		goto c0
	}
	ck = L
	ak = D
	eb = F
	cl = a6
	al = I
c1:
	jB = m.G1
	if jB == 2 {
		goto c2
	}
	ec = 0
c3:
	jI = m.G1
	if jI == 0 {
		goto c4
	}
	a7 = eb
c5:
	jK = m.G1
	ed = 0
	if base.B2i32(jK == ed)|base.B2i32(ec == ed) != 0 {
		goto c6
	}
	A = a7
c7:
	jN = m.G1
	if jN == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jZ = m.G1
	if jZ == 1 {
		g = D
		h = L
		i = a6
		j = I
		k = af
		l = ag
		n = t
		o = d
		p = f
		q = 12
		goto a
	}
	cm = ef
	goto aO
c0:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 20
	jv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ck = jx
	ak = jw
	eb = jA
	cl = jy
	al = jz
	goto c1
c9:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = a7
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 20
	ef = 0
	goto q
c2:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	ec = jH
	goto c3
c4:
	jJ = *(*int32)(unsafe.Add(a, uint32(ak)+204))
	a7 = jJ
	goto c5
c6:
	m.StepsLeft = b - 1
	jL = Fn5867(m, a7, 57, 36)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto c9
	}
	A = jL
	goto c7
c8:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(A+4))) = eT
	*(*int64)(unsafe.Add(a, uint32(A+12))) = eT
	*(*int32)(unsafe.Add(a, uint32(A+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = 14592
	no = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = no
	np = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = np
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ck
	ee = *(*int32)(unsafe.Add(a, uint32(ak)+208))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(ak)+208)) = ee + 1
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	jP = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jO&32767 | jP<<15
	ef = A
	goto q
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(O)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(co)+24))
	bb = co
	bc = base.B2i32(co == O) & cn
	bd = j2
	goto aR
aS:
	m.StepsLeft = b - 1
	j4 = Fn784(m, a8, bd, a9, ba, bc)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		g = a8
		h = bb
		i = a9
		j = ba
		k = bc
		l = O
		n = bd
		o = d
		p = f
		q = 13
		goto a
	}
	cp = j4
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = cp
	s = O
	goto b
aW:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	bh = j8
	goto aX
aY:
	cq = 1
	m.StepsLeft = b - 1
	ka = Fn784(m, P, bh, cq, Q, cq)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == cq {
		g = P
		h = bh
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 14
		goto a
	}
	cr = ka
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = cr
	kd = *(*int32)(unsafe.Add(a, uint32(G)+28))
	bi = kd
	goto a1
a2:
	cs = 1
	m.StepsLeft = b - 1
	kf = Fn784(m, P, bi, cs, Q, cs)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == cs {
		g = P
		h = bi
		i = be
		j = Q
		k = bf
		l = G
		n = bg
		o = d
		p = f
		q = 15
		goto a
	}
	ct = kf
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ct
	s = G
	goto b
a6:
	if an == 0 {
		s = v
		goto b
	}
	kj = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bl = kj
	goto a7
a8:
	m.StepsLeft = b - 1
	kl = Fn945(m, R, bl, S)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = R
		h = bl
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 16
		goto a
	}
	cu = kl
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cu
	ko = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bm = ko
	goto bb
bc:
	m.StepsLeft = b - 1
	kq = Fn945(m, R, bm, S)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		g = R
		h = bm
		i = bj
		j = S
		k = an
		l = v
		n = bk
		o = d
		p = f
		q = 17
		goto a
	}
	cv = kq
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = cv
	kt = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(kt)>>8)&127 - 90 {
	case 0:
		goto da
	case 1:
	default:
		s = v
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = kv&-32513 | 23808
	s = v
	goto b
da:
	ku = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ku&-32513 | 23552
	s = v
	goto b
bg:
	bn = ej
	goto bh
bi:
	switch bn {
	case 0:
	case 1:
		br = ao
		es = bn
		cB = ap
		goto bq
	default:
		s = H
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+256))
	aq = ky
	goto bj
bk:
	ek = 0
	kA = m.G1
	if kA == 2 {
		goto db
	}
	bo = 16839907
	cx = 27
	el = ek
dc:
	kI = m.G1
	if kI == 2 {
		goto dd
	}
	em = ek
de:
	kP = m.G1
	if kP == 0 {
		goto df
	}
	cy = el
dg:
	kR = m.G1
	en = 0
	if base.B2i32(kR == en)|base.B2i32(em == en) != 0 {
		goto dh
	}
	eo = bo
di:
	kU = m.G1
	if kU == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k4 = m.G1
	if k4 == 1 {
		g = ao
		h = aq
		i = ap
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 18
		goto a
	}
	cA = ep
	goto bl
db:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 12
	kE = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(cw)))
	kG = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	bo = kF
	cx = kG
	el = kH
	goto dc
dk:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = 0
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bo
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cy
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	ep = 0
	goto r
dd:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	em = kO
	goto de
df:
	kQ = *(*int32)(unsafe.Add(a, _consts[9]))
	cy = kQ
	goto dg
dh:
	m.StepsLeft = b - 1
	kS = Fn7551(m, cy, bo, cx, 2)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		goto dk
	}
	eo = kS
	goto di
dj:
	ep = eo
	goto r
bm:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cA
	k6 = *(*int32)(unsafe.Add(a, _consts[11]))
	bp = k6
	bq = r + 80
	goto bn
bo:
	eq = 1
	m.StepsLeft = b - 1
	k8 = Fn8624(m, aq, bp, eq, bq)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == eq {
		g = bp
		h = aq
		i = bq
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 19
		goto a
	}
	er = k8
	goto bp
br:
	lc = *(*int32)(unsafe.Add(a, uint32(br)+256))
	ar = lc
	goto bs
bt:
	et = 0
	le = m.G1
	if le == 2 {
		goto dl
	}
	bs = 16833109
	cD = 27
	eu = et
dm:
	lm = m.G1
	if lm == 2 {
		goto dn
	}
	ev = et
do:
	lt = m.G1
	if lt == 0 {
		goto dp
	}
	cE = eu
dq:
	lv = m.G1
	ew = 0
	if base.B2i32(lv == ew)|base.B2i32(ev == ew) != 0 {
		goto dr
	}
	ex = bs
ds:
	ly = m.G1
	if ly == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lI = m.G1
	if lI == 1 {
		g = br
		h = ar
		i = cB
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 20
		goto a
	}
	cG = ey
	goto bu
dl:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 12
	li = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(li)))
	lj = *(*int32)(unsafe.Add(a, uint32(cC)))
	lk = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	bs = lj
	cD = lk
	eu = ll
	goto dm
du:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bs
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cE
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 12
	ey = 0
	goto s
dn:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ev = ls
	goto do
dp:
	lu = *(*int32)(unsafe.Add(a, _consts[9]))
	cE = lu
	goto dq
dr:
	m.StepsLeft = b - 1
	lw = Fn7551(m, cE, bs, cD, 2)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto du
	}
	ex = lw
	goto ds
dt:
	ey = ex
	goto s
bv:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = cG
	lK = *(*int32)(unsafe.Add(a, _consts[11]))
	bt = lK
	bu = r - -64
	goto bw
bx:
	ez = 1
	m.StepsLeft = b - 1
	lM = Fn8624(m, ar, bt, ez, bu)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == ez {
		g = bt
		h = ar
		i = bu
		j = T
		k = U
		l = H
		n = V
		o = d
		p = f
		q = 21
		goto a
	}
	eA = lM
	goto by
bA:
	bv = eB
	goto bB
bC:
	switch bv {
	case 0:
	case 1:
		bz = as
		eK = bv
		cM = at
		goto bK
	default:
		s = J
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(as)+256))
	ax = lR
	goto bD
bE:
	eC = 0
	lT = m.G1
	if lT == 2 {
		goto dv
	}
	bw = 16839942
	cI = 20
	eD = eC
dw:
	l6 = m.G1
	if l6 == 2 {
		goto dx
	}
	eE = eC
dy:
	md = m.G1
	if md == 0 {
		goto dz
	}
	cJ = eD
dA:
	mf = m.G1
	eF = 0
	if base.B2i32(mf == eF)|base.B2i32(eE == eF) != 0 {
		goto dB
	}
	eG = bw
dC:
	mi = m.G1
	if mi == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ms = m.G1
	if ms == 1 {
		g = as
		h = ax
		i = at
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 22
		goto a
	}
	cL = eH
	goto bF
dv:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 12
	lX = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(cH)))
	lZ = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bw = lY
	cI = lZ
	eD = l5
	goto dw
dE:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bw
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cJ
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 12
	eH = 0
	goto t
dx:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	eE = mc
	goto dy
dz:
	me = *(*int32)(unsafe.Add(a, _consts[9]))
	cJ = me
	goto dA
dB:
	m.StepsLeft = b - 1
	mg = Fn7551(m, cJ, bw, cI, 2)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dE
	}
	eG = mg
	goto dC
dD:
	eH = eG
	goto t
bG:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = cL
	mu = *(*int32)(unsafe.Add(a, _consts[11]))
	bx = mu
	by = r + 112
	goto bH
bI:
	eI = 1
	m.StepsLeft = b - 1
	mw = Fn8624(m, ax, bx, eI, by)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == eI {
		g = bx
		h = ax
		i = by
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 23
		goto a
	}
	eJ = mw
	goto bJ
bL:
	mA = *(*int32)(unsafe.Add(a, uint32(bz)+256))
	bA = mA
	goto bM
bN:
	eL = 0
	mC = m.G1
	if mC == 2 {
		goto dF
	}
	bB = 16833144
	cO = 20
	eM = eL
dG:
	mK = m.G1
	if mK == 2 {
		goto dH
	}
	eN = eL
dI:
	mR = m.G1
	if mR == 0 {
		goto dJ
	}
	cP = eM
dK:
	mT = m.G1
	eO = 0
	if base.B2i32(mT == eO)|base.B2i32(eN == eO) != 0 {
		goto dL
	}
	eP = bB
dM:
	mW = m.G1
	if mW == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m6 = m.G1
	if m6 == 1 {
		g = bz
		h = bA
		i = cM
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 24
		goto a
	}
	cR = eQ
	goto bO
dF:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 12
	mG = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(cN)))
	mI = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bB = mH
	cO = mI
	eM = mJ
	goto dG
dO:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = 0
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bB
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cP
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 12
	eQ = 0
	goto u
dH:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eN = mQ
	goto dI
dJ:
	mS = *(*int32)(unsafe.Add(a, _consts[9]))
	cP = mS
	goto dK
dL:
	m.StepsLeft = b - 1
	mU = Fn7551(m, cP, bB, cO, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		goto dO
	}
	eP = mU
	goto dM
dN:
	eQ = eP
	goto u
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = cR
	m8 = *(*int32)(unsafe.Add(a, _consts[11]))
	cS = m8
	cT = r + 96
	goto bQ
bR:
	eR = 1
	m.StepsLeft = b - 1
	na = Fn8624(m, bA, cS, eR, cT)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == eR {
		g = cS
		h = bA
		i = cT
		j = au
		k = av
		l = J
		n = aw
		o = d
		p = f
		q = 25
		goto a
	}
	goto bS
bT:
	m.G0 = r + 144
	m.StepsLeft = b
	return s
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, aG, d, l, g int32
	var R, t, S, aH, aI, aJ, aK, aL, aM, aN, h, aO, T, U, V, p int32
	var aP, aQ, u, aR, W, aS, aT, v, aU, X, aV, w, x, aW, Y, E int32
	var Z, aX, F, aY, q, G, aZ, aa, a0, a1, a2, a3, a4, H, a5, a6 int32
	var a7, y, I, ab, a8, a9, ba, bb, bc, bd, be, ac, bf, bg, J, bh int32
	var ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, K, br, bs, bt, af int32
	var ag, bu, L, bv, bw, z, bx, ah, by, bz, ai, N, aj, bA, bB, r int32
	var bC, ak, bD, bE, bF, O, bG, A, bH, bI, B, bJ, bK, bL, f, bM int32
	var al, bN, bO, bP, C, bQ, bR, bS, c, bT, am, an, bU, bV, bW, D int32
	var bX, ao, bY, bZ, e, b0, ap, b1, b2, P, aq, b3, ar, b4, b5, as int32
	var Q, b6, i, j, k, b7, b8, b9, ca, cb, cc, o, cd, ce, cf int32
	var at, cg, ch, au, ci, cj, av, ck, cl int64
	s = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	d = l0
	l = l1
	g = l2
	R = s
	t = s
	S = s
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	h = s
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	V = R
	p = S
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	u = V
l:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(h == W) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT != 0 {
		goto o
	}
	v = base.B2i32(u&32512 != 15104)
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	w = v
	x = t
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	q = w
	G = x
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	L = G
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	z = L
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	ai = q
z:
	N = ai
	aj = z
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	r = aj
C:
	bC = m.G1
	if r != 0 {
		goto D
	}
	ak = 1
E:
	if ak != 0 {
		goto F
	}
	A = r
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	B = N
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	f = B
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	C = A
M:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	c = C
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	D = f
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	e = D
S:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	P = e
	aq = c
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
	as = P
W:
	Q = as
b:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aB
	l = aG
	g = aC
	R = aD
	t = aE
	S = aF
	goto f
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	h = aN
	goto h
i:
	T = m.G0
	U = T - 16
	m.G0 = U
	V = T
	p = U
	goto j
k:
	if l != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l)))
		u = aQ
		goto l
	}
	Q = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn803(m, d, l)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		i = u
		j = t
		k = 0
		goto a
	}
	goto n
o:
	v = u
	goto p
q:
	if v != 0 {
		P = v
		aq = t
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+148))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	w = X
	x = base.B2i32(aV != 45)
	goto r
s:
	if x != 0 {
		F = x
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	E = base.B2i32(Y != 101)
	if Y != 101 {
		F = E
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aX = base.B2i32(Z == 0)
	if Z == 0 {
		N = aX
		aj = E
		goto A
	}
	F = E
c:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+256))
	q = aY
	G = F
	goto t
u:
	aa = 0
	a0 = m.G1
	if a0 == 2 {
		goto Y
	}
	y = 16833080
	I = 28
	ab = aa
Z:
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	ac = aa
ab:
	bf = m.G1
	if bf == 0 {
		goto ac
	}
	J = ab
ad:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto ae
	}
	ae = y
af:
	bk = m.G1
	if bk == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bu = m.G1
	if bu == ag {
		i = q
		j = G
		k = ag
		goto a
	}
	L = af
	goto v
Y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	y = a5
	I = a6
	ab = a7
	goto Z
ah:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = y
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	af = 0
	goto d
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ac = be
	goto ab
ac:
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	J = bg
	goto ad
ae:
	m.StepsLeft = b - 1
	bi = Fn7551(m, J, y, I, 2)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ah
	}
	ae = bi
	goto af
ag:
	af = ae
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bw
	goto x
y:
	ah = 1
	m.StepsLeft = b - 1
	by = Fn8624(m, q, z, ah, p)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == ah {
		i = q
		j = z
		k = 2
		goto a
	}
	ai = by
	goto z
B:
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	r = bB
	goto C
D:
	ak = bC
	goto E
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 3) != 0 {
		goto ai
	}
	O = r
aj:
	bG = m.G1
	if bG == 0 {
		goto ak
	}
al:
	A = O
	goto G
ai:
	m.StepsLeft = b - 1
	bE = Fn7938(m, 16957482, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = r
		k = 3
		goto a
	}
	O = bE
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[12])) = O
	goto al
H:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+204))
	B = bI
	goto I
J:
	m.StepsLeft = b - 1
	bK = Fn5867(m, B, 50, 28)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = B
		j = A
		k = 4
		goto a
	}
	f = bK
	goto K
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(f+12))) = at
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 12800
	cg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	al = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = al + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN&32767 | bO<<15
	bP = *(*int32)(unsafe.Add(a, uint32(d)+204))
	C = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn5867(m, C, 43, 36)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		i = f
		j = C
		k = 5
		goto a
	}
	c = bR
	goto O
P:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = au
	*(*int64)(unsafe.Add(a, uint32(c+12))) = au
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	ci = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cj
	am = *(*int32)(unsafe.Add(a, uint32(d)+208))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = am + an
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bV&32767 | bU<<15
	bW = *(*int32)(unsafe.Add(a, uint32(d)+204))
	D = bW
	goto Q
R:
	ao = 36
	m.StepsLeft = b - 1
	bY = Fn5867(m, D, ao, ao)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = c
		k = 6
		goto a
	}
	e = bY
	goto S
T:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = av
	*(*int64)(unsafe.Add(a, uint32(e+12))) = av
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 9216
	ck = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 140
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	ap = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ap + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b1&32767 | b2<<15
	Q = e
	goto b
V:
	ar = 1
	m.StepsLeft = b - 1
	b4 = Fn784(m, d, l, 2, g, ar)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ar {
		i = P
		j = aq
		k = 7
		goto a
	}
	as = b4
	goto W
X:
	m.G0 = p + 16
	m.StepsLeft = b
	return Q
}
func Fn985(m *base.Module, l0 int32, l1 int32) {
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
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, f9, ga, gb, gc, gd, C, ge, gf, gg, gh, gi, gj, gk, e, z int32
	var aa, cZ, ab, ac, c0, gl, gm, gn, gp, gq, gr, gs, f, gt, gu, c1 int32
	var R, ad, gv, gw, c2, c3, b3, ae, D, gx, af, c4, b4, b5, b6, gy int32
	var c5, gz, gA, c6, S, gB, c7, b7, c8, b, a1, gC, c9, q, a2, gD int32
	var a3, gE, da, gF, ag, a4, gG, db, gH, b8, gI, gJ, b9, gK, gL, dc int32
	var gM, dd, de, df, gN, gO, dg, a5, ah, J, gP, ai, gQ, dh, gR, di int32
	var gS, gT, ca, gU, gV, dj, dk, dl, gW, gX, dm, cb, gY, dn, gZ, aj int32
	var do, g0, dp, g1, g2, g3, dq, a6, g4, dr, g5, cc, ds, cd, K, g6 int32
	var a7, g7, dt, g8, ak, a8, g9, du, ha, ce, hb, hc, hd, dv, al, he int32
	var dw, cf, hf, a9, hg, hh, dx, am, ba, hi, dy, hj, dz, hk, hl, hm int32
	var dA, bb, hn, dB, ho, cg, dC, bc, hp, bd, hq, dD, hr, an, be, hs int32
	var dE, ht, dF, hu, hv, ch, hw, hx, dG, hy, hz, dH, dI, dJ, hA, dK int32
	var hB, ao, bf, hC, dL, hD, dM, hE, hF, ci, hG, hH, dN, hI, dO, x int32
	var ap, T, y, hJ, hK, bg, hL, dP, hM, hN, hO, hP, hQ, cj, hR, hS int32
	var hT, bh, U, dQ, hU, hV, hW, hX, hY, hZ, h0, dR, h1, h2, dS, V int32
	var h3, dT, h4, h5, E, h6, dU, dV, h7, h8, ck, dW, bi, cl, aq, cm int32
	var dX, dY, h9, cn, ia, dZ, co, ib, ic, id, ie, ig, ih, cp, ii, ij int32
	var ik, d0, il, F, im, in, bj, io, bk, ip, d1, d2, cq, iq, ir, is int32
	var bl, it, d3, ar, iu, iv, iw, ix, iy, iz, d4, iA, as, iB, iC, iD int32
	var iE, iF, iG, iH, cr, iI, d5, iJ, iK, iL, iM, cs, iN, d6, iO, iP int32
	var d7, d8, iQ, iR, iS, iT, iU, iV, d9, iW, iX, iY, iZ, i0, bm, i1 int32
	var i2, i3, W, G, H, bn, i4, at, i5, ea, i6, ct, i7, i8, i9, eb int32
	var au, ja, av, ec, jb, ed, jc, aw, ee, jd, ef, je, jf, jg, eg, bo int32
	var jh, eh, ji, cu, ei, cv, X, cw, jj, bp, jk, ej, jl, bq, ax, br int32
	var jm, ek, jn, el, jo, jp, cx, jq, jr, em, en, eo, js, jt, ep, eq int32
	var cy, cz, ju, bs, jv, er, jw, ay, az, bt, jx, es, jy, et, jz, jA int32
	var cA, jB, jC, eu, jD, ev, ew, ex, bu, jE, jF, ey, bv, aA, jG, ez int32
	var jH, eA, jI, jJ, jK, eB, bw, jL, jM, jN, jO, eC, L, eD, A, B int32
	var jP, jQ, bx, jR, eE, eF, cB, jS, jT, jU, by, jV, eG, N, jW, jX int32
	var jY, jZ, j0, j1, eH, j2, aB, j3, j4, j5, j6, j7, j8, j9, cC, ka int32
	var eI, kb, kc, kd, ke, cD, kf, eJ, kg, kh, eK, eL, ki, kj, kk, kl int32
	var km, kn, eM, ko, kp, kq, kr, ks, bz, kt, bA, ku, bB, kv, kw, eN int32
	var bC, aC, kx, eO, ky, eP, kz, kA, kB, eQ, bD, kC, kD, kE, kF, eR int32
	var eS, eT, kG, eU, kH, aD, aE, bE, kI, eV, kJ, eW, kK, kL, cE, kM int32
	var kN, eX, kO, eY, eZ, e0, bF, kP, kQ, e1, cF, bG, O, kR, bH, aF int32
	var kS, e2, kT, e3, kU, kV, cG, kW, kX, e4, e5, e6, kY, kZ, e7, bI int32
	var e8, k0, aG, aH, k1, e9, k2, fa, k3, k4, k5, fb, bJ, k6, fc, k7 int32
	var cH, fd, cI, cJ, Y, k8, bK, k9, fe, la, bL, aI, aJ, lb, ff, lc int32
	var cK, ld, le, lf, fg, aK, lg, fh, cL, cM, lh, bM, li, lj, fi, aL int32
	var bN, P, lk, aM, aN, ll, fj, lm, fk, ln, lo, lp, fl, bO, lq, fm int32
	var lr, cN, fn, fo, bP, ls, bQ, aO, lt, fp, lu, fq, lv, lw, cO, lx int32
	var ly, fr, fs, ft, lz, lA, fu, fv, cP, bR, aP, lB, bS, lC, lD, lE int32
	var aQ, aR, lF, fw, lG, fx, lH, lI, cQ, lJ, lK, fy, lL, fz, fA, bT int32
	var lM, lN, lO, fB, bU, fC, fD, lP, fE, lQ, lR, lS, fF, bV, lT, lU int32
	var lV, lW, fG, fH, s, t, u, v, lX, aS, aT, aU, aV, aW, lY, lZ int32
	var l2, cR, cS, cT, cU, cV, l3, l4, bW, l5, l6, l7, bX, aX, bY, bZ int32
	var b0, b1, l8, l9, ma, g, h, i, j, k, l, n, mb, mc, md, me int32
	var mf, mg, I, mh, mi, mj int32
	var mk, p, ml, cW, mm, aY, fI, fJ, fK, r, fL, fM, fN, fO, fP, fQ int64
	var fR, aZ, mn, cX, mo, Z, fS, fT, fU, d, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, w, a0, cY, b2, o int64
	Q = 0
	f9 = m.G1
	if f9 == 2 {
		goto n
	}
	e = l0
	z = l1
	aa = Q
	cZ = Q
	ab = Q
	ac = Q
	c0 = Q
	p = 0
o:
	gl = m.G1
	if gl == 2 {
		goto p
	}
	f = Q
q:
	gt = m.G1
	if gt == 0 {
		goto r
	}
	R = cZ
	ad = c0
s:
	gv = m.G1
	if gv == 0 {
		goto t
	}
	b3 = aa
	ae = R
	D = ab
u:
	gx = m.G1
	if gx == 0 {
		goto v
	}
	b5 = b3
	b6 = ac
w:
	gy = m.G1
	c5 = 0
	if base.B2i32(gy == c5)|base.B2i32(f == c5) != 0 {
		goto x
	}
y:
	gA = m.G1
	if gA == 0 {
		goto z
	}
	c6 = b5
	S = b6
A:
	gB = m.G1
	if gB == 0 {
		goto B
	}
	b = c6
	a1 = ae
C:
	gC = m.G1
	if gC == 0 {
		goto D
	}
	q = z
	a2 = a1
E:
	gD = m.G1
	if gD == 0 {
		goto F
	}
	a3 = a2
G:
	gE = m.G1
	if gE == 0 {
		goto H
	}
	ag = a3
	a4 = S
I:
	gG = m.G1
	if ag != 0 {
		goto J
	}
	db = 1
K:
	if db != 0 {
		goto L
	}
M:
	gJ = m.G1
	if gJ == 0 {
		goto N
	}
	de = ag
	df = a4
O:
	gN = m.G1
	if gN == 0 {
		goto P
	}
	a5 = de
	ah = D
	J = df
Q:
	gP = m.G1
	if gP == 0 {
		goto R
	}
	ai = a5
S:
	gQ = m.G1
	if ai != 0 {
		goto T
	}
	dh = 1
U:
	if dh != 0 {
		goto V
	}
W:
	gT = m.G1
	if gT == 0 {
		goto X
	}
	cb = ai
Y:
	gY = m.G1
	dn = 1
	gZ = m.G1
	if gZ != 0 {
		goto Z
	}
	aj = base.B2i32(uint32(dn) < uint32(cb))
aa:
	if aj != 0 {
		goto ab
	}
	do = dn
ac:
	if do != 0 {
		goto ad
	}
	a6 = ah
ae:
	g4 = m.G1
	if g4 == 0 {
		goto af
	}
	ds = aj
	cd = a6
	K = J
ag:
	g6 = m.G1
	if g6 != 0 {
		goto ah
	}
	a7 = base.B2i32(127 < q)
ai:
	g7 = m.G1
	if g7 == 0 {
		goto aj
	}
	ak = a7
	a8 = cd
ak:
	g9 = m.G1
	if ak != 0 {
		goto al
	}
	du = 1
am:
	if du != 0 {
		goto an
	}
	al = a8
ao:
	he = m.G1
	if he == 0 {
		goto ap
	}
	dw = ak
	cf = al
aq:
	hf = m.G1
	if hf != 0 {
		goto ar
	}
	a9 = base.B2i32(255 < uint32(q))
as:
	hg = m.G1
	if hg == 0 {
		goto at
	}
	am = a9
	ba = cf
au:
	hi = m.G1
	if am != 0 {
		goto av
	}
	dy = 1
aw:
	if dy != 0 {
		goto ax
	}
	bb = ba
ay:
	hn = m.G1
	if hn == 0 {
		goto az
	}
	dC = am
	bc = bb
aA:
	hp = m.G1
	if hp != 0 {
		goto aB
	}
	bd = base.B2i32(65535 < uint32(q))
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
	an = bd
	be = K
aE:
	hs = m.G1
	if an != 0 {
		goto aF
	}
	dE = 1
aG:
	if dE != 0 {
		goto aH
	}
aI:
	hv = m.G1
	if hv == 0 {
		goto aJ
	}
	dI = an
	dJ = be
aK:
	hA = m.G1
	if hA == 0 {
		goto aL
	}
	ao = dI
	bf = dJ
aM:
	hC = m.G1
	if ao != 0 {
		goto aN
	}
	dL = 1
aO:
	if dL != 0 {
		goto aP
	}
aQ:
	hF = m.G1
	if hF == 0 {
		goto aR
	}
	x = q
	ap = ao
	T = bc
	y = bf
aS:
	hJ = m.G1
	if hJ == 0 {
		goto aT
	}
	bg = ap
aU:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
	F = T
aW:
	im = m.G1
	if im == 0 {
		goto aX
	}
	bj = bg
aY:
	io = m.G1
	if io == 0 {
		goto aZ
	}
	bk = bj
a0:
	ip = m.G1
	if ip == 0 {
		goto a1
	}
	cq = bk
a2:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(f == 9) != 0 {
		goto a3
	}
	bl = cq
a4:
	it = m.G1
	if bl != 0 {
		goto a5
	}
	d3 = 1
a6:
	if d3 == 0 {
		s = x
		t = bl
		u = F
		v = y
		w = p
		goto b
	}
	ar = bl
e:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(f == 10) != 0 {
		goto a7
	}
	r = p
a8:
	i0 = m.G1
	if i0 != 0 {
		goto a9
	}
	bm = base.B2i32(255 < uint64(r))
ba:
	i1 = m.G1
	if i1 == 0 {
		goto bb
	}
	W = bm
	G = ar
	H = F
	bn = y
bc:
	i4 = m.G1
	if i4 == 0 {
		goto bd
	}
	at = bn
be:
	i5 = m.G1
	if at != 0 {
		goto bf
	}
	ea = 1
bg:
	if ea != 0 {
		goto bh
	}
	au = W
bi:
	ja = m.G1
	if ja == 0 {
		goto bj
	}
	av = au
	ec = at
bk:
	jb = m.G1
	ed = 1
	jc = m.G1
	if jc != 0 {
		goto bl
	}
	aw = base.B2i32(uint32(ed) < uint32(H-av))
bm:
	if aw != 0 {
		goto bn
	}
	ee = ed
bo:
	if ee != 0 {
		goto bp
	}
	bo = av
bq:
	jh = m.G1
	if jh == 0 {
		goto br
	}
	ei = bo
	cv = G
	X = H
	cw = aw
bs:
	jj = m.G1
	if jj != 0 {
		goto bt
	}
	bp = base.B2i32(65535 < uint64(r))
bu:
	jk = m.G1
	if jk == 0 {
		goto bv
	}
	bq = bp
	ax = cv
	br = cw
bw:
	jm = m.G1
	if ax != 0 {
		goto bx
	}
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
bA:
	jp = m.G1
	if jp == 0 {
		goto bB
	}
	eq = bq
	cy = ax
	cz = br
bC:
	ju = m.G1
	if ju != 0 {
		goto bD
	}
	bs = base.B2i32(4294967295 < uint64(r))
bE:
	jv = m.G1
	if jv == 0 {
		goto bF
	}
	ay = bs
	az = cy
	bt = cz
bG:
	jx = m.G1
	if az != 0 {
		goto bH
	}
	es = 1
bI:
	if es != 0 {
		goto bJ
	}
bK:
	jA = m.G1
	if jA == 0 {
		goto bL
	}
	ew = ay
	ex = az
	bu = bt
bM:
	jE = m.G1
	if jE == 0 {
		goto bN
	}
	bv = ew
	aA = ex
bO:
	jG = m.G1
	if aA != 0 {
		goto bP
	}
	ez = 1
bQ:
	if ez != 0 {
		goto bR
	}
	bw = bv
bS:
	jL = m.G1
	if jL == 0 {
		goto bT
	}
	L = bw
	eD = aA
	A = X
	B = bu
	aZ = r
bU:
	jP = m.G1
	if jP == 0 {
		goto bV
	}
	bx = eD
bW:
	jR = m.G1
	if jR == 0 {
		goto bX
	}
	cB = bx
bY:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(f == 16) != 0 {
		goto bZ
	}
	by = cB
b0:
	jV = m.G1
	if by != 0 {
		goto b1
	}
	eG = 1
b2:
	if eG == 0 {
		s = L
		t = by
		u = A
		v = B
		w = aZ
		goto b
	}
	N = by
f:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(f == 17) != 0 {
		goto b3
	}
	d = aZ
b4:
	ks = m.G1
	if ks != 0 {
		goto b5
	}
	bz = base.B2i32(-33 < d)
b6:
	kt = m.G1
	if kt == 0 {
		goto b7
	}
	bA = bz
b8:
	ku = m.G1
	if ku == 0 {
		goto b9
	}
	bB = bA
ca:
	kv = m.G1
	if kv == 0 {
		goto cb
	}
	bC = bB
	aC = N
cc:
	kx = m.G1
	if aC != 0 {
		goto cd
	}
	eO = 1
ce:
	if eO != 0 {
		goto cf
	}
	bD = bC
cg:
	kC = m.G1
	if kC == 0 {
		goto ch
	}
	eS = bD
	eT = aC
ci:
	kG = m.G1
	if kG == 0 {
		goto cj
	}
	aD = eS
	aE = eT
	bE = B
ck:
	kI = m.G1
	if aE != 0 {
		goto cl
	}
	eV = 1
cm:
	if eV != 0 {
		goto cn
	}
co:
	kL = m.G1
	if kL == 0 {
		goto cp
	}
	eZ = aD
	e0 = aE
	bF = bE
cq:
	kP = m.G1
	if kP == 0 {
		goto cr
	}
	cF = eZ
	bG = e0
	O = A
cs:
	kR = m.G1
	if kR == 0 {
		goto ct
	}
	bH = cF
	aF = bG
cu:
	kS = m.G1
	if aF != 0 {
		goto cv
	}
	e2 = 1
cw:
	if e2 != 0 {
		goto cx
	}
cy:
	kV = m.G1
	if kV == 0 {
		goto cz
	}
	bI = bH
	e8 = aF
cA:
	k0 = m.G1
	if k0 == 0 {
		goto cB
	}
	aG = e8
	aH = bF
cC:
	k1 = m.G1
	if aH != 0 {
		goto cD
	}
	e9 = 1
cE:
	if e9 != 0 {
		goto cF
	}
	bJ = bI
cG:
	k6 = m.G1
	if k6 == 0 {
		goto cH
	}
	fd = bJ
	cI = aG
	cJ = O
	Y = aH
cI:
	k8 = m.G1
	if k8 != 0 {
		goto cJ
	}
	bK = base.B2i32(127 < d)
cK:
	k9 = m.G1
	if k9 == 0 {
		goto cL
	}
	bL = bK
	aI = cI
	aJ = cJ
cM:
	lb = m.G1
	if aI != 0 {
		goto cN
	}
	ff = 1
cO:
	if ff != 0 {
		goto cP
	}
	aK = bL
cQ:
	lg = m.G1
	if lg == 0 {
		goto cR
	}
	fh = aK
	cL = aI
	cM = aJ
cS:
	lh = m.G1
	if lh != 0 {
		goto cT
	}
	bM = base.B2i32(65535 < uint64(d))
cU:
	li = m.G1
	if li == 0 {
		goto cV
	}
	aL = bM
	bN = cL
	P = cM
cW:
	lk = m.G1
	if lk == 0 {
		goto cX
	}
	aM = bN
	aN = Y
cY:
	ll = m.G1
	if aN != 0 {
		goto cZ
	}
	fj = 1
c0:
	if fj != 0 {
		goto c1
	}
	bO = aL
c2:
	lq = m.G1
	if lq == 0 {
		goto c3
	}
	fn = bO
	fo = aM
	bP = aN
c4:
	ls = m.G1
	if ls == 0 {
		goto c5
	}
	bQ = fn
	aO = fo
c6:
	lt = m.G1
	if aO != 0 {
		goto c7
	}
	fp = 1
c8:
	if fp != 0 {
		goto c9
	}
da:
	lw = m.G1
	if lw == 0 {
		goto db
	}
	fv = bQ
	cP = aO
	bR = P
	aP = bP
dc:
	lB = m.G1
	if lB != 0 {
		goto dd
	}
	bS = base.B2i32(4294967295 < uint64(d))
de:
	lC = m.G1
	if lC == 0 {
		goto df
	}
	aQ = bS
	aR = cP
dg:
	lF = m.G1
	if aR != 0 {
		goto dh
	}
	fw = 1
di:
	if fw != 0 {
		goto dj
	}
dk:
	lI = m.G1
	if lI == 0 {
		goto dl
	}
	fA = aQ
	bT = aR
dm:
	lM = m.G1
	lN = m.G1
	if lN != 0 {
		goto dn
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = fB
	fC = base.B2i32(8 < uint32(lO-fB))
do:
	if fC != 0 {
		goto dp
	}
	fD = 1
dq:
	if fD != 0 {
		goto dr
	}
	bV = bU
ds:
	lT = m.G1
	if lT == 0 {
		goto dt
	}
	fH = bV
du:
	s = fH
	t = bT
	u = bR
	v = aP
	w = d
b:
	lX = m.G1
	if lX == 0 {
		goto dv
	}
	aS = s
	aT = b
	aU = t
	aV = u
	aW = v
	a0 = w
c:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(f == 27) != 0 {
		goto dw
	}
dx:
	l2 = m.G1
	if l2 == 0 {
		goto dy
	}
	cR = aS
	cS = aT
	cT = aU
	cU = aV
	cV = aW
	cY = a0
dz:
	l3 = m.G1
	if l3 == 0 {
		goto dA
	}
	bW = e
dB:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(f == 28) != 0 {
		goto dC
	}
dD:
	l7 = m.G1
	if l7 == 0 {
		goto dE
	}
	bX = bW
	aX = cR
	bY = cS
	bZ = cT
	b0 = cU
	b1 = cV
	b2 = cY
d:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(f == 29) != 0 {
		goto dF
	}
dG:
	ma = m.G1
	if ma == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 36
	gd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(C)))
	gf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	mk = *(*int64)(unsafe.Add(a, uint32(C)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(C)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = ge
	z = gk
	aa = gf
	cZ = gg
	ab = gh
	ac = gi
	c0 = gj
	p = mk
	goto o
a:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = n
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = ad
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 36
	m.StepsLeft = c
	return 0
p:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	f = gs
	goto q
r:
	gu = m.G0
	c1 = gu - 16
	m.G0 = c1
	R = base.B2i32(e == 0)
	ad = c1
	goto s
t:
	if R != 0 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	if e&3 != 0 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)))
	if gw&31 != 12 {
		aS = z
		aT = aa
		aU = R
		aV = ab
		aW = ac
		a0 = p
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = c2 & -2
	b3 = c3
	ae = c3
	D = c2
	goto u
v:
	af = b3
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c4 = base.B2i32(af == 17923796)
	if af == 17923796 {
		c6 = af
		S = c4
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if b4 != 0 {
		af = b4
		goto dI
	}
	b5 = b4
	b6 = c4
	goto w
x:
	m.StepsLeft = c - 1
	Fn4018(m, ae, 17923796)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = e
		h = z
		i = b5
		j = ae
		k = D
		l = b6
		o = p
		n = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c7 = e + 20
	if D&1 == 0 {
		goto dJ
	}
	c8 = c7
dK:
	b = c8
	a1 = base.B2i32(z&1 == 0)
	goto C
dJ:
	b7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if b7 == 0 {
		cR = z
		cS = b7
		cT = ae
		cU = D
		cV = S
		cY = p
		goto dz
	}
	c8 = b7
	goto dK
D:
	if a1 != 0 {
		x = z
		ap = a1
		T = D
		y = S
		goto aS
	}
	c9 = z >> 1
	q = c9
	a2 = base.B2i32(-33 < c9)
	goto E
F:
	if a2 != 0 {
		ds = a2
		cd = D
		K = S
		goto ag
	}
	a3 = base.B2i32(4294934527 < uint32(q))
	goto G
H:
	if a3 != 0 {
		de = a3
		df = S
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = base.B2i32(4 < uint32(da-gF))
	a4 = da
	goto I
J:
	db = gG
	goto K
L:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 1) != 0 {
		goto dL
	}
dM:
	goto M
dL:
	b8 = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, b8)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == b8 {
		g = e
		h = q
		i = b
		j = ag
		k = D
		l = a4
		o = p
		n = b8
		goto a
	}
	goto dM
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9 + 1
	gK = 210
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(gK)
	gL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = 16711935
	*(*int32)(unsafe.Add(a, uint32(gL))) = base.I32_rotr(q, int32(24))&dc | base.I32_rotr(q&dc, int32(8))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = gM + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	s = dd
	t = ag
	u = b9
	v = a4
	w = p
	goto b
P:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = gO - dg
	ah = dg
	J = base.B2i32(4294967167 < uint32(q))
	goto Q
R:
	if J != 0 {
		cb = a5
		goto Y
	}
	ai = base.B2i32(2 < uint32(a5))
	goto S
T:
	dh = gQ
	goto U
V:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 2) != 0 {
		goto dN
	}
dO:
	goto W
dN:
	di = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, di)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == di {
		g = e
		h = q
		i = b
		j = ai
		k = ah
		l = J
		o = p
		n = 2
		goto a
	}
	goto dO
X:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca + 1
	gU = 209
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dj = 65535
	dk = q & dj
	dl = 8
	gW = (dk<<(uint(dl)%32) | int32(uint32(dk)>>(uint(dl)%32))) & dj
	*(*uint16)(unsafe.Add(a, uint32(gV))) = uint16(gW)
	gX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dm = gX + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dm
	s = dm
	t = ai
	u = ca
	v = J
	w = p
	goto b
Z:
	aj = cb
	goto aa
ab:
	do = gY
	goto ac
ad:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 3) != 0 {
		goto dP
	}
dQ:
	g2 = m.G1
	if g2 != 0 {
		goto dR
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dq = g3
dS:
	a6 = dq
	goto ae
dP:
	dp = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 2, dp)
	a = m.M
	c = m.StepsLeft
	g1 = m.G1
	if g1 == dp {
		g = e
		h = q
		i = b
		j = aj
		k = ah
		l = J
		o = p
		n = 3
		goto a
	}
	goto dQ
dR:
	dq = ah
	goto dS
af:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + dr
	g5 = 208
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(g5)
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc + dr
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(q)
	s = q
	t = aj
	u = cc
	v = J
	w = p
	goto b
ah:
	a7 = ds
	goto ai
aj:
	if a7 != 0 {
		dw = a7
		cf = cd
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = base.B2i32(dt != g8)
	a8 = dt
	goto ak
al:
	du = g9
	goto am
an:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 4) != 0 {
		goto dT
	}
dU:
	hc = m.G1
	if hc != 0 {
		goto dV
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = hd
dW:
	al = dv
	goto ao
dT:
	ce = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, ce, ce)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == ce {
		g = e
		h = q
		i = b
		j = ak
		k = a8
		l = K
		o = p
		n = 4
		goto a
	}
	goto dU
dV:
	dv = a8
	goto dW
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(q)
	s = q
	t = ak
	u = al
	v = K
	w = p
	goto b
ar:
	a9 = dw
	goto as
at:
	if a9 != 0 {
		dC = a9
		bc = cf
		goto aA
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = base.B2i32(1 < uint32(hh-dx))
	ba = dx
	goto au
av:
	dy = hi
	goto aw
ax:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 5) != 0 {
		goto dX
	}
dY:
	hl = m.G1
	if hl != 0 {
		goto dZ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = hm
d0:
	bb = dA
	goto ay
dX:
	dz = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 2, dz)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == dz {
		g = e
		h = q
		i = b
		j = am
		k = ba
		l = K
		o = p
		n = 5
		goto a
	}
	goto dY
dZ:
	dA = ba
	goto d0
az:
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb + dB
	ho = 204
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ho)
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg + dB
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(q)
	s = q
	t = am
	u = cg
	v = K
	w = p
	goto b
aB:
	bd = dC
	goto aC
aD:
	if bd != 0 {
		dI = bd
		dJ = K
		goto aK
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = base.B2i32(2 < uint32(dD-hr))
	be = dD
	goto aE
aF:
	dE = hs
	goto aG
aH:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 6) != 0 {
		goto d1
	}
d2:
	goto aI
d1:
	dF = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, dF)
	a = m.M
	c = m.StepsLeft
	hu = m.G1
	if hu == dF {
		g = e
		h = q
		i = b
		j = an
		k = bc
		l = be
		o = p
		n = 6
		goto a
	}
	goto d2
aJ:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch + 1
	hw = 205
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = 8
	hy = (q<<(uint(dG)%32) | int32(uint32(q)>>(uint(dG)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(hx))) = uint16(hy)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dH = hz + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dH
	s = dH
	t = an
	u = ch
	v = be
	w = p
	goto b
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = base.B2i32(4 < uint32(dK-hB))
	bf = dK
	goto aM
aN:
	dL = hC
	goto aO
aP:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 7) != 0 {
		goto d3
	}
d4:
	goto aQ
d3:
	dM = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, dM)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == dM {
		g = e
		h = q
		i = b
		j = ao
		k = bc
		l = bf
		o = p
		n = 7
		goto a
	}
	goto d4
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ci + 1
	hG = 206
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(hG)
	hH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = 16711935
	*(*int32)(unsafe.Add(a, uint32(hH))) = base.I32_rotr(q, int32(24))&dN | base.I32_rotr(q&dN, int32(8))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dO = hI + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	s = dO
	t = ao
	u = ci
	v = bf
	w = p
	goto b
aT:
	if x == 0 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	if x&2 != 0 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	hK = *(*int32)(unsafe.Add(a, uint32(x)))
	if hK&31 != 10 {
		bX = e
		aX = x
		bY = b
		bZ = ap
		b0 = T
		b1 = y
		b2 = p
		goto d
	}
	bg = ad + 12
	goto aU
aV:
	dP = 0
	hM = m.G1
	if hM == 2 {
		goto d5
	}
	bh = x
	U = bg
	dQ = dP
d6:
	hU = m.G1
	if hU == 2 {
		goto d7
	}
	dR = dP
d8:
	h1 = m.G1
	if h1 == 0 {
		goto d9
	}
	V = dQ
ea:
	h3 = m.G1
	dT = 0
	if base.B2i32(h3 == dT)|base.B2i32(dR == dT) != 0 {
		goto eb
	}
	E = bh
ec:
	h6 = m.G1
	if h6 == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	il = m.G1
	if il == 1 {
		g = e
		h = x
		i = b
		j = bg
		k = T
		l = y
		o = p
		n = 8
		goto a
	}
	F = d0
	goto aW
d5:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(cj)))
	hS = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	bh = hR
	U = hT
	dQ = hS
	goto d6
ee:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = bh
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = V
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	d0 = 0
	goto g
d7:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dR = h0
	goto d8
d9:
	h2 = m.G0
	dS = h2 - 16
	m.G0 = dS
	V = dS
	goto ea
eb:
	m.StepsLeft = c - 1
	h4 = Fn6097(m, bh)
	a = m.M
	c = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto ee
	}
	E = h4
	goto ec
ed:
	if E&1 != 0 {
		goto ef
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if dV&16384 == 0 {
		goto eg
	}
	ck = E + 12
	dW = int32(uint32(dV)>>15) & 511
eh:
	bi = ck
	cl = dW<<2 + ck
ei:
	aq = cl
	cm = bi - cl
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aq) <= uint32(bi) {
		goto ek
	}
	dX = 4
	dY = aq - dX
	h9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if h9 == 0 {
		aq = dY
		cm = cm + dX
		goto ej
	}
ek:
	if aq == bi {
		goto el
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aq-4)))
	dZ = base.I32_clz(ia)
	if U != 0 {
		goto em
	}
en:
	co = 0 - (cm + int32(uint32(dZ)>>3))
h:
	m.G0 = V + 16
	d0 = co
	goto g
ef:
	dU = E >> 31
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E>>1 ^ dU - dU
	bi = V + 12
	cl = V + 16
	goto ei
eg:
	h7 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	h8 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ck = h7
	dW = h8
	goto eh
el:
	cn = 0
	if U == cn {
		co = cn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	co = cn
	goto h
em:
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ & 7
	goto en
aX:
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = base.B2i32(int32(uint32(in)>>13)&1 == 0)
	goto aY
aZ:
	if bj != 0 {
		L = x
		eD = bj
		A = F
		B = y
		aZ = p
		goto bU
	}
	bk = base.B2i32(uint32(F) < 9)
	goto a0
a1:
	if bk != 0 {
		ar = bk
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	d2 = base.B2i32(d1 != 1)
	if d1 != 1 {
		ar = d2
		goto e
	}
	cq = d2
	goto a2
a3:
	m.StepsLeft = c - 1
	ir = Fn1459(m, b, x)
	a = m.M
	c = m.StepsLeft
	is = m.G1
	if is == 1 {
		g = e
		h = x
		i = b
		j = cq
		k = F
		l = y
		o = p
		n = 9
		goto a
	}
	bl = ir
	goto a4
a5:
	d3 = it
	goto a6
a7:
	iv = m.G1
	if iv == 2 {
		goto eo
	}
	as = x
	cW = 0
ep:
	iB = m.G1
	if iB == 2 {
		goto eq
	}
	cr = 0
er:
	iI = m.G1
	d5 = 0
	if base.B2i32(iI == d5)|base.B2i32(cr == d5) != 0 {
		goto es
	}
	aY = cW
et:
	iK = m.G1
	if iK == 0 {
		goto eu
	}
	cs = as
ev:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(cr == 1) != 0 {
		goto ew
	}
ex:
	iP = m.G1
	if iP == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iZ = m.G1
	if iZ == 1 {
		g = e
		h = x
		i = b
		j = ar
		k = F
		l = y
		o = p
		n = 10
		goto a
	}
	r = fK
	goto a8
eo:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(d4)))
	ml = *(*int64)(unsafe.Add(a, uint32(d4)+4))
	as = iA
	cW = ml
	goto ep
j:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = d8
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = d7
	*(*int64)(unsafe.Add(a, uint32(d9)+4)) = fJ
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	fK = 0
	goto i
eq:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	cr = iH
	goto er
es:
	m.StepsLeft = c - 1
	mm = Fn3295(m, as, 16858820)
	a = m.M
	c = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d7 = as
		fJ = cW
		d8 = 0
		goto j
	}
	aY = mm
	goto et
eu:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if iL&32 != 0 {
		goto ez
	}
	if 9223372036854775808 < uint64(aY) {
		goto eA
	}
	fI = 0 - aY
eB:
	fK = fI
	goto i
eA:
	iM = *(*int32)(unsafe.Add(a, _consts[13]))
	cs = iM
	goto ev
ez:
	fI = aY
	goto eB
ew:
	m.StepsLeft = c - 1
	Fn3992(m, cs, 16858797, 0)
	a = m.M
	c = m.StepsLeft
	d6 = 1
	iO = m.G1
	if iO == d6 {
		d7 = cs
		fJ = aY
		d8 = d6
		goto j
	}
	goto ex
ey:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bm = x
	goto ba
bb:
	if bm != 0 {
		ei = bm
		cv = ar
		X = F
		cw = y
		goto bs
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = i3
	G = base.I32_wrap_i64(r)
	H = i2
	bn = base.B2i32(127 < uint64(r))
	goto bc
bd:
	if bn != 0 {
		av = W
		ec = bn
		goto bk
	}
	at = base.B2i32(W != H)
	goto be
bf:
	ea = i5
	goto bg
bh:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(f == 11) != 0 {
		goto eC
	}
eD:
	i8 = m.G1
	if i8 != 0 {
		goto eE
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = i9
eF:
	au = eb
	goto bi
eC:
	ct = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, ct, ct)
	a = m.M
	c = m.StepsLeft
	i7 = m.G1
	if i7 == ct {
		g = e
		h = W
		i = b
		j = G
		k = H
		l = at
		o = r
		n = 11
		goto a
	}
	goto eD
eE:
	eb = W
	goto eF
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 1
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(G)
	s = au
	t = G
	u = H
	v = at
	w = r
	goto b
bl:
	aw = ec
	goto bm
bn:
	ee = jb
	goto bo
bp:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(f == 12) != 0 {
		goto eG
	}
eH:
	jf = m.G1
	if jf != 0 {
		goto eI
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = jg
eJ:
	bo = eg
	goto bq
eG:
	ef = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 2, ef)
	a = m.M
	c = m.StepsLeft
	je = m.G1
	if je == ef {
		g = e
		h = av
		i = b
		j = G
		k = H
		l = aw
		o = r
		n = 12
		goto a
	}
	goto eH
eI:
	eg = av
	goto eJ
br:
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo + eh
	ji = 204
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(ji)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu + eh
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(G)
	s = cu
	t = G
	u = H
	v = aw
	w = r
	goto b
bt:
	bp = ei
	goto bu
bv:
	if bp != 0 {
		eq = bp
		cy = cv
		cz = cw
		goto bC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = base.I32_wrap_i64(r)
	ax = base.B2i32(2 < uint32(ej-jl))
	br = ej
	goto bw
bx:
	ek = jm
	goto by
bz:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(f == 13) != 0 {
		goto eK
	}
eL:
	goto bA
eK:
	el = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, el)
	a = m.M
	c = m.StepsLeft
	jo = m.G1
	if jo == el {
		g = e
		h = bq
		i = b
		j = ax
		k = X
		l = br
		o = r
		n = 13
		goto a
	}
	goto eL
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx + 1
	jq = 205
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(jq)
	jr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	em = 65535
	en = bq & em
	eo = 8
	js = (en<<(uint(eo)%32) | int32(uint32(en)>>(uint(eo)%32))) & em
	*(*uint16)(unsafe.Add(a, uint32(jr))) = uint16(js)
	jt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ep = jt + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	s = ep
	t = ax
	u = cx
	v = br
	w = r
	goto b
bD:
	bs = eq
	goto bE
bF:
	if bs != 0 {
		ew = bs
		ex = cy
		bu = cz
		goto bM
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = base.I32_wrap_i64(r)
	az = base.B2i32(4 < uint32(er-jw))
	bt = er
	goto bG
bH:
	es = jx
	goto bI
bJ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 14) != 0 {
		goto eM
	}
eN:
	goto bK
eM:
	et = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, et)
	a = m.M
	c = m.StepsLeft
	jz = m.G1
	if jz == et {
		g = e
		h = ay
		i = b
		j = az
		k = X
		l = bt
		o = r
		n = 14
		goto a
	}
	goto eN
bL:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA + 1
	jB = 206
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jB)
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eu = 16711935
	*(*int32)(unsafe.Add(a, uint32(jC))) = base.I32_rotr(ay, int32(24))&eu | base.I32_rotr(ay&eu, int32(8))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = jD + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	s = ev
	t = az
	u = cA
	v = bt
	w = r
	goto b
bN:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bv = ey
	aA = base.B2i32(8 < uint32(jF-ey))
	goto bO
bP:
	ez = jG
	goto bQ
bR:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 15) != 0 {
		goto eO
	}
eP:
	jJ = m.G1
	if jJ != 0 {
		goto eQ
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eB = jK
eR:
	bw = eB
	goto bS
eO:
	eA = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 9, eA)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == eA {
		g = e
		h = bv
		i = b
		j = aA
		k = X
		l = bu
		o = r
		n = 15
		goto a
	}
	goto eP
eQ:
	eB = bv
	goto eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw + 1
	jM = 207
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(jM)
	jN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fL = 40
	fM = 65280
	fN = 56
	fO = 24
	fP = 16711680
	fQ = 8
	fR = 4278190080
	*(*int64)(unsafe.Add(a, uint32(jN))) = int64(uint64(r)>>(uint(fL)%64))&fM | int64(uint64(r)>>(uint(fN)%64)) | (int64(uint64(r)>>(uint(fO)%64))&fP | int64(uint64(r)>>(uint(fQ)%64))&fR) | (r&fR<<(uint(fQ)%64) | r&fP<<(uint(fO)%64) | (r&fM<<(uint(fL)%64) | r<<(uint(fN)%64)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eC = jO + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eC
	s = eC
	t = aA
	u = X
	v = bu
	w = r
	goto b
bV:
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bx = base.B2i32(uint32(A+base.B2i32(jQ == 0)) < 9)
	goto bW
bX:
	if bx != 0 {
		N = bx
		goto f
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+93)))
	eF = base.B2i32(eE != 1)
	if eE != 1 {
		N = eF
		goto f
	}
	cB = eF
	goto bY
bZ:
	m.StepsLeft = c - 1
	jT = Fn1459(m, b, L)
	a = m.M
	c = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		g = e
		h = L
		i = b
		j = cB
		k = A
		l = B
		o = aZ
		n = 16
		goto a
	}
	by = jT
	goto b0
b1:
	eG = jV
	goto b2
b3:
	jX = m.G1
	if jX == 2 {
		goto eS
	}
	aB = L
	cX = 0
eT:
	j3 = m.G1
	if j3 == 2 {
		goto eU
	}
	cC = 0
eV:
	ka = m.G1
	eI = 0
	if base.B2i32(ka == eI)|base.B2i32(cC == eI) != 0 {
		goto eW
	}
	Z = cX
eX:
	kc = m.G1
	if kc == 0 {
		goto eY
	}
	cD = aB
eZ:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cC == 1) != 0 {
		goto e0
	}
e1:
	kh = m.G1
	if kh == 0 {
		goto e2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kr = m.G1
	if kr == 1 {
		g = e
		h = L
		i = b
		j = N
		k = A
		l = B
		o = aZ
		n = 17
		goto a
	}
	d = fU
	goto b4
eS:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 12
	j1 = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	mn = *(*int64)(unsafe.Add(a, uint32(eH)+4))
	aB = j2
	cX = mn
	goto eT
l:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eL
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eK
	*(*int64)(unsafe.Add(a, uint32(eM)+4)) = fT
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 12
	fU = 0
	goto k
eU:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	cC = j9
	goto eV
eW:
	m.StepsLeft = c - 1
	mo = Fn3295(m, aB, 16858829)
	a = m.M
	c = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		eK = aB
		fT = cX
		eL = 0
		goto l
	}
	Z = mo
	goto eX
eY:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if kd&32 != 0 {
		goto e3
	}
	if 9223372036854775808 < uint64(Z) {
		goto m
	}
	fS = 0 - Z
e4:
	fU = fS
	goto k
m:
	ke = *(*int32)(unsafe.Add(a, _consts[13]))
	cD = ke
	goto eZ
e3:
	if 0 <= Z {
		fS = Z
		goto e4
	}
	goto m
e0:
	m.StepsLeft = c - 1
	Fn3992(m, cD, 16977557, 0)
	a = m.M
	c = m.StepsLeft
	eJ = 1
	kg = m.G1
	if kg == eJ {
		eK = cD
		fT = Z
		eL = eJ
		goto l
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	bz = L
	goto b6
b7:
	if bz != 0 {
		fd = bz
		cI = N
		cJ = A
		Y = B
		goto cI
	}
	bA = base.B2i32(18446744073709518847 < uint64(d))
	goto b8
b9:
	if bA != 0 {
		eZ = bA
		e0 = N
		bF = B
		goto cq
	}
	bB = base.B2i32(18446744071562067967 < uint64(d))
	goto ca
cb:
	if bB != 0 {
		eS = bB
		eT = N
		goto ci
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = eN
	aC = base.B2i32(8 < uint32(kw-eN))
	goto cc
cd:
	eO = kx
	goto ce
cf:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(f == 18) != 0 {
		goto e5
	}
e6:
	kA = m.G1
	if kA != 0 {
		goto e7
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eQ = kB
e8:
	bD = eQ
	goto cg
e5:
	eP = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 9, eP)
	a = m.M
	c = m.StepsLeft
	kz = m.G1
	if kz == eP {
		g = e
		h = bC
		i = b
		j = aC
		k = A
		l = B
		o = d
		n = 18
		goto a
	}
	goto e6
e7:
	eQ = bC
	goto e8
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD + 1
	kD = 211
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fV = 40
	fW = 65280
	fX = 56
	fY = 24
	fZ = 16711680
	f0 = 8
	f1 = 4278190080
	*(*int64)(unsafe.Add(a, uint32(kE))) = int64(uint64(d)>>(uint(fV)%64))&fW | int64(uint64(d)>>(uint(fX)%64)) | (int64(uint64(d)>>(uint(fY)%64))&fZ | int64(uint64(d)>>(uint(f0)%64))&f1) | (d&f1<<(uint(f0)%64) | d&fZ<<(uint(fY)%64) | (d&fW<<(uint(fV)%64) | d<<(uint(fX)%64)))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eR = kF + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR
	s = eR
	t = aC
	u = A
	v = B
	w = d
	goto b
cj:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = base.I32_wrap_i64(d)
	aE = base.B2i32(4 < uint32(eU-kH))
	bE = eU
	goto ck
cl:
	eV = kI
	goto cm
cn:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 19) != 0 {
		goto e9
	}
fa:
	goto co
e9:
	eW = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, eW)
	a = m.M
	c = m.StepsLeft
	kK = m.G1
	if kK == eW {
		g = e
		h = aD
		i = b
		j = aE
		k = A
		l = bE
		o = d
		n = 19
		goto a
	}
	goto fa
cp:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE + 1
	kM = 210
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eX = 16711935
	*(*int32)(unsafe.Add(a, uint32(kN))) = base.I32_rotr(aD, int32(24))&eX | base.I32_rotr(aD&eX, int32(8))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eY = kO + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	s = eY
	t = aE
	u = cE
	v = bE
	w = d
	goto b
cr:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cF = e1
	bG = base.B2i32(18446744073709551487 < uint64(d))
	O = kQ - e1
	goto cs
ct:
	if bG != 0 {
		bI = cF
		e8 = bG
		goto cA
	}
	bH = base.I32_wrap_i64(d)
	aF = base.B2i32(2 < uint32(O))
	goto cu
cv:
	e2 = kS
	goto cw
cx:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(f == 20) != 0 {
		goto fb
	}
fc:
	goto cy
fb:
	e3 = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, e3)
	a = m.M
	c = m.StepsLeft
	kU = m.G1
	if kU == e3 {
		g = e
		h = bH
		i = b
		j = aF
		k = O
		l = bF
		o = d
		n = 20
		goto a
	}
	goto fc
cz:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 1
	kW = 209
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(kW)
	kX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = 65535
	e5 = bH & e4
	e6 = 8
	kY = (e5<<(uint(e6)%32) | int32(uint32(e5)>>(uint(e6)%32))) & e4
	*(*uint16)(unsafe.Add(a, uint32(kX))) = uint16(kY)
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e7 = kZ + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	s = e7
	t = aF
	u = cG
	v = bF
	w = d
	goto b
cB:
	aG = base.I32_wrap_i64(d)
	aH = base.B2i32(1 < uint32(O))
	goto cC
cD:
	e9 = k1
	goto cE
cF:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 21) != 0 {
		goto fd
	}
fe:
	k4 = m.G1
	if k4 != 0 {
		goto ff
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fb = k5
fg:
	bJ = fb
	goto cG
fd:
	fa = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 2, fa)
	a = m.M
	c = m.StepsLeft
	k3 = m.G1
	if k3 == fa {
		g = e
		h = bI
		i = b
		j = aG
		k = O
		l = aH
		o = d
		n = 21
		goto a
	}
	goto fe
ff:
	fb = bI
	goto fg
cH:
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + fc
	k7 = 208
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(k7)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH + fc
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(aG)
	s = cH
	t = aG
	u = O
	v = aH
	w = d
	goto b
cJ:
	bK = fd
	goto cK
cL:
	if bK != 0 {
		fh = bK
		cL = cI
		cM = cJ
		goto cS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	la = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = fe
	aI = base.B2i32(fe != la)
	aJ = base.I32_wrap_i64(d)
	goto cM
cN:
	ff = lb
	goto cO
cP:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(f == 22) != 0 {
		goto fh
	}
fi:
	le = m.G1
	if le != 0 {
		goto fj
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fg = lf
fk:
	aK = fg
	goto cQ
fh:
	cK = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, cK, cK)
	a = m.M
	c = m.StepsLeft
	ld = m.G1
	if ld == cK {
		g = e
		h = bL
		i = b
		j = aI
		k = aJ
		l = Y
		o = d
		n = 22
		goto a
	}
	goto fi
fj:
	fg = bL
	goto fk
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aJ)
	s = aK
	t = aI
	u = aJ
	v = Y
	w = d
	goto b
cT:
	bM = fh
	goto cU
cV:
	if bM != 0 {
		fv = bM
		cP = cL
		bR = cM
		aP = Y
		goto dc
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = fi
	bN = base.B2i32(255 < uint64(d))
	P = lj - fi
	goto cW
cX:
	if bN != 0 {
		fn = aL
		fo = bN
		bP = Y
		goto c4
	}
	aM = base.I32_wrap_i64(d)
	aN = base.B2i32(1 < uint32(P))
	goto cY
cZ:
	fj = ll
	goto c0
c1:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(f == 23) != 0 {
		goto fl
	}
fm:
	lo = m.G1
	if lo != 0 {
		goto fn
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = lp
fo:
	bO = fl
	goto c2
fl:
	fk = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 2, fk)
	a = m.M
	c = m.StepsLeft
	ln = m.G1
	if ln == fk {
		g = e
		h = aL
		i = b
		j = aM
		k = P
		l = aN
		o = d
		n = 23
		goto a
	}
	goto fm
fn:
	fl = aL
	goto fo
c3:
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO + fm
	lr = 204
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(lr)
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN + fm
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(aM)
	s = cN
	t = aM
	u = P
	v = aN
	w = d
	goto b
c5:
	bQ = base.I32_wrap_i64(d)
	aO = base.B2i32(2 < uint32(P))
	goto c6
c7:
	fp = lt
	goto c8
c9:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(f == 24) != 0 {
		goto fp
	}
fq:
	goto da
fp:
	fq = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 3, fq)
	a = m.M
	c = m.StepsLeft
	lv = m.G1
	if lv == fq {
		g = e
		h = bQ
		i = b
		j = aO
		k = P
		l = bP
		o = d
		n = 24
		goto a
	}
	goto fq
db:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO + 1
	lx = 205
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(lx)
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fr = 65535
	fs = bQ & fr
	ft = 8
	lz = (fs<<(uint(ft)%32) | int32(uint32(fs)>>(uint(ft)%32))) & fr
	*(*uint16)(unsafe.Add(a, uint32(ly))) = uint16(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fu = lA + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fu
	s = fu
	t = aO
	u = cO
	v = bP
	w = d
	goto b
dd:
	bS = fv
	goto de
df:
	if bS != 0 {
		fA = bS
		bT = cP
		goto dm
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = base.I32_wrap_i64(d)
	aR = base.B2i32(4 < uint32(lD-lE))
	goto dg
dh:
	fw = lF
	goto di
dj:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(f == 25) != 0 {
		goto fr
	}
fs:
	goto dk
fr:
	fx = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 5, fx)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == fx {
		g = e
		h = aQ
		i = b
		j = aR
		k = bR
		l = aP
		o = d
		n = 25
		goto a
	}
	goto fs
dl:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cQ + 1
	lJ = 206
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = 16711935
	*(*int32)(unsafe.Add(a, uint32(lK))) = base.I32_rotr(aQ, int32(24))&fy | base.I32_rotr(aQ&fy, int32(8))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fz = lL + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fz
	s = fz
	t = aR
	u = cQ
	v = aP
	w = d
	goto b
dn:
	bU = fA
	fC = bT
	goto do
dp:
	fD = lM
	goto dq
dr:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(f == 26) != 0 {
		goto ft
	}
fu:
	lR = m.G1
	if lR != 0 {
		goto fv
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fF = lS
fw:
	bV = fF
	goto ds
ft:
	fE = 1
	m.StepsLeft = c - 1
	Fn1427(m, b, 0, 9, fE)
	a = m.M
	c = m.StepsLeft
	lQ = m.G1
	if lQ == fE {
		g = e
		h = bU
		i = b
		j = bT
		k = bR
		l = aP
		o = d
		n = 26
		goto a
	}
	goto fu
fv:
	fF = bU
	goto fw
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV + 1
	lU = 207
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(lU)
	lV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f2 = 40
	f3 = 65280
	f4 = 56
	f5 = 24
	f6 = 16711680
	f7 = 8
	f8 = 4278190080
	*(*int64)(unsafe.Add(a, uint32(lV))) = int64(uint64(d)>>(uint(f2)%64))&f3 | int64(uint64(d)>>(uint(f4)%64)) | (int64(uint64(d)>>(uint(f5)%64))&f6 | int64(uint64(d)>>(uint(f7)%64))&f8) | (d&f8<<(uint(f7)%64) | d&f6<<(uint(f5)%64) | (d&f3<<(uint(f2)%64) | d<<(uint(f4)%64)))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fG = lW + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	fH = fG
	goto du
dv:
	m.G0 = ad + 16
	m.StepsLeft = c
	return e
dw:
	m.StepsLeft = c - 1
	Fn4019(m, e, 16828697)
	a = m.M
	c = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		g = e
		h = aS
		i = aT
		j = aU
		k = aV
		l = aW
		o = a0
		n = 27
		goto a
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	l4 = *(*int32)(unsafe.Add(a, _consts[14]))
	bW = l4
	goto dB
dC:
	m.StepsLeft = c - 1
	Fn3992(m, bW, 16797831, 0)
	a = m.M
	c = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		g = bW
		h = cR
		i = cS
		j = cT
		k = cU
		l = cV
		o = cY
		n = 28
		goto a
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = c - 1
	Fn3995(m, aX, 10)
	a = m.M
	c = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		g = bX
		h = aX
		i = bY
		j = bZ
		k = b0
		l = b1
		o = b2
		n = 29
		goto a
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gw, gx, gy, gz, gA, G, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, ar, ak, H, h, f, dR, cC, dS, cD, aN, dT, dU int32
	var dV, gO, gP, gQ, gR, gS, gT, gU, l, gV, gW, cE, gX, dW, gY, dX int32
	var bc, bd, B, i, j, gZ, be, g0, dY, cF, dZ, d0, g1, bf, cG, cH int32
	var g2, d1, d2, g3, g4, g5, g6, g7, bg, g8, g9, ha, hb, cI, cJ, aO int32
	var d3, hc, hd, he, hf, hg, hh, hi, d4, hj, hk, cK, cL, hl, d5, hm int32
	var hn, d6, ho, hp, hq, hr, hs, ht, hu, bh, hv, hw, hx, d7, hy, cM int32
	var hz, g, J, cN, cO, hA, d8, S, hB, bi, hC, bj, hD, d9, bk, hE int32
	var cP, aA, ea, eb, ec, ed, cQ, ee, ef, eg, cR, eh, ei, hF, aP, ej int32
	var ek, T, aQ, aB, as, hG, el, hH, hI, em, hJ, cS, hK, cT, hL, hM int32
	var hN, en, d, hO, eo, ep, hP, aC, bl, hQ, hR, bm, hS, hT, hU, U int32
	var hV, hW, hX, hY, bn, hZ, h0, h1, ae, h2, eq, h3, bo, cU, h4, h5 int32
	var h6, cV, h7, h8, h9, cW, ia, ib, ic, aD, er, es, bp, cX, et, bq int32
	var id, ie, aR, ig, ih, ii, br, ij, eu, P, at, au, av, ik, il, bs int32
	var im, ev, in, io, cY, ip, bt, ew, bu, cZ, iq, ir, is, ex, bv, it int32
	var aS, iu, ey, c0, ez, eA, aT, al, iv, iw, ix, iy, iz, iA, iB, aE int32
	var iC, eB, iD, iE, iF, iG, iH, bw, iI, iJ, bx, iK, iL, iM, c1, iN int32
	var iO, iP, iQ, iR, eC, eD, eE, c2, iS, iT, by, iU, iV, iW, c, E int32
	var O, bz, e, bA, bB, iX, eF, iY, eG, eH, c3, eI, eJ, iZ, eK, i0 int32
	var i1, i2, i3, i4, bC, bD, K, i5, i6, i7, F, i8, i9, eL, ja, jb int32
	var bE, c4, jc, jd, C, je, jf, jg, eM, eN, jh, ji, c5, jj, bF, eO int32
	var bG, c6, jk, jl, jm, eP, bH, jn, aU, jo, eQ, c7, eR, eS, aF, af int32
	var jp, jq, aV, jr, js, eT, jt, ju, jv, jw, jx, bI, jy, jz, jA, jB int32
	var c8, c9, aW, eU, jC, jD, jE, jF, jG, jH, jI, eV, jJ, jK, da, db int32
	var jL, eW, jM, jN, eX, jO, jP, jQ, jR, jS, jT, jU, bJ, jV, jW, jX int32
	var eY, jY, bK, jZ, dc, j0, bL, j1, eZ, j2, j3, j4, j5, j6, bM, j7 int32
	var j8, j9, ka, dd, de, aX, e0, kb, kc, kd, ke, kf, kg, kh, e1, ki int32
	var kj, df, dg, kk, e2, kl, km, e3, kn, ko, kp, kq, kr, ks, kt, bN int32
	var ku, kv, kw, e4, kx, dh, ky, bO, kz, kA, aG, bP, kB, kC, bQ, kD int32
	var kE, kF, di, kG, kH, kI, kJ, kK, e5, e6, e7, dj, kL, kM, bR, kN int32
	var kO, dk, ag, V, kP, kQ, kR, e8, kS, e9, kT, aY, kU, fa, kV, kW int32
	var kX, kY, kZ, bS, k0, k1, bT, k2, k3, k4, dl, k5, k6, fb, k7, k8 int32
	var fc, fd, fe, ff, bU, k9, la, aZ, lb, lc, ld, bV, aH, dm, le, a0 int32
	var fg, fh, lf, lg, lh, li, am, a1, aw, lj, bW, lk, fi, ll, lm, ln int32
	var lo, lp, bX, lq, lr, ls, lt, dn, do, a2, fj, lu, lv, lw, lx, ly int32
	var lz, lA, fk, lB, lC, dp, dq, lD, fl, lE, lF, fm, lG, lH, lI, lJ int32
	var lK, lL, lM, bY, lN, lO, lP, fn, lQ, a3, lR, lS, lT, lU, L, lV int32
	var lW, dr, lX, bZ, ds, b0, b1, a4, dt, fo, fp, du, dv, fq, dw, lY int32
	var ah, lZ, b2, l5, b3, l6, fr, b4, l7, dx, aI, fs, ft, fu, fv, dy int32
	var fw, fx, fy, dz, fz, fA, l8, a5, fB, l9, fC, fD, k, ma, b5, mb int32
	var b6, mc, fE, b7, md, dA, aJ, fF, fG, fH, fI, dB, fJ, fK, fL, dC int32
	var fM, fN, me, a6, fO, ai, mf, mg, dD, mh, mi, mj, mk, an, aK, ml int32
	var mm, fP, fQ, fR, fS, fT, fU, fV, fW, b8, b9, a7, aj, mn, mo, dE int32
	var mp, mq, mr, fX, ms, ao, aL, mt, mu, dF, mv, fY, fZ, dG, f0, f1 int32
	var dH, ca, cb, cc, cd, ce, cf, mw, f2, f3, aM, f4, cg, a8, ch, f5 int32
	var mx, f6, dI, f7, my, mz, mA, f8, f9, ga, mB, gb, mC, ci, cj, ck int32
	var cl, cm, cn, a9, gc, gd, co, cp, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, ap, W, X, Y, N, Z, aa, ab, ac, ad, mD, mE, mF int32
	var mG, mH, mI, gq, gr, dJ, mJ, mK, mL, ba, cq, cr, cs, bb, ct, cu int32
	var cv, cw, cx, mM, mN, cy, mO, mP, cz, mQ, mR, mS, dK, mT, mU, mV int32
	var mW, mX, gs, gt, gu, gv, mY, mZ, dL, m0, m1, Q, m2, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, m3, m4, m5, m6, m7, m8 int32
	var I, m9, na, nb int32
	var nc, dM, aq, dN, dO, ax, dP, cA, ay, cB, az, D, dQ, A int64
	_, _, _, _, _, _, _, _, _, _ = h8, ib, iO, iQ, kH, kJ, k6, k7, mU, mW
	R = 0
	gw = m.G1
	if gw == 2 {
		goto C
	}
	ar = l0
	ak = l1
	H = l2
	h = l3
	f = l4
	dR = R
	cC = R
	dS = R
	cD = R
	aN = R
	dT = R
	dU = R
	dV = R
	dM = 0
D:
	gO = m.G1
	if gO == 2 {
		goto E
	}
	l = R
F:
	gV = m.G1
	if gV == 0 {
		goto G
	}
	bc = dR
	bd = dS
	B = dT
	i = dU
	j = dV
H:
	gZ = m.G1
	if gZ == 0 {
		goto I
	}
	bf = ak
	cG = bc
	cH = bd
J:
	g2 = m.G1
	d1 = 0
	if base.B2i32(g2 == d1)|base.B2i32(l == d1) != 0 {
		goto K
	}
	cM = ar
L:
	hz = m.G1
	if hz == 0 {
		goto M
	}
	g = cM
	J = bf
	cN = cG
	cO = cH
q:
	hA = m.G1
	if hA == 0 {
		goto N
	}
	T = cN
	aQ = cC
	aB = cO
	as = cD
	aq = dM
O:
	hG = m.G1
	if aQ != 0 {
		goto P
	}
	el = 1
Q:
	if el != 0 {
		goto R
	}
	cT = aN
S:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
	en = cT
U:
	d = en
V:
	hO = m.G1
	if hO == 0 {
		goto W
	}
	aC = aQ
	bl = aB
X:
	hQ = m.G1
	if hQ == 0 {
		goto Y
	}
	bm = bl
Z:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(l == 3) != 0 {
		goto aa
	}
	U = as
ab:
	hV = m.G1
	if hV == 0 {
		goto ac
	}
	bn = bm
	ay = aq
ad:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	ae = aC
af:
	h2 = m.G1
	if h2 == 0 {
		goto ag
	}
	bo = T
	cU = bn
ah:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(l == 5) != 0 {
		goto ai
	}
	cV = bo
aj:
	h7 = m.G1
	if h7 == 0 {
		goto ak
	}
	bp = cV
	cX = ae
	et = cU
	bq = U
	cB = ay
al:
	id = m.G1
	if id == 0 {
		goto am
	}
	aR = et
an:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
	br = cX
ap:
	ij = m.G1
	if br != 0 {
		goto aq
	}
	eu = 1
ar:
	if eu == 0 {
		c = g
		E = J
		O = H
		bz = bp
		e = br
		bA = aR
		bB = bq
		D = cB
		goto n
	}
	P = bp
	at = br
	au = aR
	av = bq
	az = cB
r:
	ik = m.G1
	if ik == 0 {
		goto as
	}
	bs = J
at:
	im = m.G1
	if im == 0 {
		goto au
	}
	bu = bs
	cZ = H
av:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(l == 7) != 0 {
		goto aw
	}
ax:
	is = m.G1
	if is == 0 {
		goto ay
	}
	ez = bu
	eA = cZ
az:
	aT = ez
	al = eA
g:
	iv = m.G1
	if iv == 0 {
		goto aA
	}
	aE = aT
aB:
	iC = m.G1
	if aE != 0 {
		goto aC
	}
	eB = 1
aD:
	if eB != 0 {
		goto aE
	}
aF:
	iG = m.G1
	if iG == 0 {
		goto aG
	}
	bw = g
aH:
	iI = m.G1
	if iI == 0 {
		goto aI
	}
	bx = bw
aJ:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(l == 9) != 0 {
		goto aK
	}
	c1 = aE
aL:
	iN = m.G1
	if iN == 0 {
		goto aM
	}
	eD = bx
aN:
	eE = eD
	c2 = c1
aO:
	iS = m.G1
	if iS == 0 {
		goto aP
	}
	by = eE
aQ:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(l == 10) != 0 {
		goto aR
	}
aS:
	iW = m.G1
	if iW == 0 {
		Q = P
		goto b
	}
	c = by
	E = c2
	O = al
	bz = P
	e = at
	bA = au
	bB = av
	D = az
n:
	iX = m.G1
	if iX == 0 {
		goto aT
	}
	bC = bz
	bD = bA
	K = bB
aU:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(l == 11) != 0 {
		goto aV
	}
	F = bC
aW:
	i8 = m.G1
	if i8 != 0 {
		goto aX
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	eL = i9
aY:
	ja = m.G1
	if eL|ja == 0 {
		goto aZ
	}
	c4 = bD
a0:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(l == 12) != 0 {
		goto a1
	}
a2:
	C = c4
a3:
	je = m.G1
	if je == 0 {
		goto a4
	}
a5:
	jg = m.G1
	if jg == 0 {
		goto a6
	}
	bG = E
	c6 = O
a7:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(l == 13) != 0 {
		goto a8
	}
a9:
	jm = m.G1
	if jm == 0 {
		goto ba
	}
	eR = bG
	eS = c6
bb:
	aF = eR
	af = eS
d:
	jp = m.G1
	if jp == 0 {
		goto bc
	}
	aV = aF
bd:
	jr = m.G1
	if jr == 0 {
		goto be
	}
bf:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(l == 14) != 0 {
		goto bg
	}
	bK = aV
bh:
	jZ = m.G1
	if jZ == 0 {
		goto bi
	}
	dc = bK
bj:
	j0 = m.G1
	if j0 == 0 {
		goto bk
	}
	bL = dc
bl:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(l == 15) != 0 {
		goto bm
	}
	dh = bL
bn:
	ky = m.G1
	if ky == 0 {
		goto bo
	}
	aG = dh
	bP = af
bp:
	kB = m.G1
	if kB == 0 {
		goto bq
	}
	bQ = bP
br:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(l == 16) != 0 {
		goto bs
	}
	di = K
bt:
	kG = m.G1
	if kG == 0 {
		goto bu
	}
	e6 = bQ
bv:
	e7 = e6
	dj = di
bw:
	kL = m.G1
	if kL == 0 {
		goto bx
	}
	bR = e7
by:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(l == 17) != 0 {
		goto bz
	}
bA:
	dk = aG
	ag = bR
	V = dj
s:
	kP = m.G1
	if kP == 0 {
		goto bB
	}
	aY = dk
bC:
	kU = m.G1
	if aY != 0 {
		goto bD
	}
	fa = 1
bE:
	if fa != 0 {
		goto bF
	}
bG:
	kY = m.G1
	if kY == 0 {
		goto bH
	}
	bS = aY
bI:
	k0 = m.G1
	if k0 == 0 {
		goto bJ
	}
	bT = bS
bK:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(l == 19) != 0 {
		goto bL
	}
	dl = bT
bM:
	k5 = m.G1
	if k5 == 0 {
		goto bN
	}
	fd = dl
	fe = ag
bO:
	ff = fd
	bU = fe
bP:
	k9 = m.G1
	if k9 == 0 {
		goto bQ
	}
	aZ = ff
bR:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(l == 20) != 0 {
		goto bS
	}
bT:
	ld = m.G1
	if ld == 0 {
		ap = aZ
		W = bU
		X = h
		Y = f
		N = F
		Z = e
		aa = C
		ab = V
		ac = i
		ad = j
		goto c
	}
	bV = aZ
	aH = bU
	dm = V
bU:
	le = m.G1
	if le == 0 {
		goto bV
	}
	am = aH
	a1 = F
	aw = dm
bW:
	lj = m.G1
	if lj == 0 {
		goto bX
	}
	bW = bV
bY:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(l == 21) != 0 {
		goto bZ
	}
	a3 = bW
b0:
	lR = m.G1
	if lR == 0 {
		goto b1
	}
b2:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(l == 22) != 0 {
		goto b3
	}
b4:
	lU = m.G1
	if lU == 0 {
		goto b5
	}
	L = a3
b6:
	lV = m.G1
	if lV == 0 {
		goto b7
	}
	gf = L
	gg = am
	gh = h
	gi = f
	gj = a1
	gk = e
	gl = C
	gm = aw
	gn = i
	gp = j
b8:
	ap = gf
	W = gg
	X = gh
	Y = gi
	N = gj
	Z = gk
	aa = gl
	ab = gm
	ac = gn
	ad = gp
c:
	mD = m.G1
	if mD == 0 {
		goto b9
	}
	dJ = ap
ca:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(l == 23) != 0 {
		goto cb
	}
cc:
	mL = m.G1
	if mL == 0 {
		Q = N
		goto b
	}
	ba = dJ
	cq = W
	cr = X
	cs = Y
	bb = N
	ct = Z
	cu = aa
	cv = ab
	cw = ac
	cx = ad
t:
	mM = m.G1
	if mM == 0 {
		goto cd
	}
	cy = c
ce:
	mO = m.G1
	if mO == 0 {
		goto cf
	}
	cz = cy
cg:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(l == 24) != 0 {
		goto ch
	}
	dK = ba
ci:
	mT = m.G1
	if mT == 0 {
		goto cj
	}
	gt = cz
ck:
	gu = gt
	gv = dK
cl:
	mY = m.G1
	if mY == 0 {
		goto cm
	}
	dL = gu
cn:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(l == 25) != 0 {
		goto co
	}
cp:
	Q = bb
b:
	m2 = m.G1
	if m2 == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 60
	gA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(G)))
	gC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gH = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gI = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gJ = *(*int32)(unsafe.Add(a, uint32(G)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(G)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(G)+44))
	nc = *(*int64)(unsafe.Add(a, uint32(G)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(G)+56))
	gN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = gB
	ak = gN
	H = gC
	h = gD
	f = gE
	dR = gF
	cC = gG
	dS = gH
	cD = gI
	aN = gJ
	dT = gK
	dU = gL
	dV = gM
	dM = nc
	goto D
a:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = z
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(I)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = y
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 60
	m.StepsLeft = b
	return 0
E:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	l = gU
	goto F
G:
	gW = m.G0
	cE = gW - 80
	m.G0 = cE
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(cE)+60)) = dW
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+428))
	bc = dX
	bd = base.B2i32(dX == dW)
	B = cE
	i = gX
	j = gY
	goto H
I:
	if bd != 0 {
		g = ar
		J = ak
		cN = bc
		cO = bd
		goto q
	}
	be = bc
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dY = base.B2i32(g0 == ak)
	if dY != 0 {
		g1 = *(*int32)(unsafe.Add(a, uint32(ak)))
		*(*int32)(unsafe.Add(a, uint32(B)+48)) = g1
		bf = B + 48
		cG = be
		cH = dY
		goto J
	}
	cF = *(*int32)(unsafe.Add(a, uint32(be)+8))
	dZ = 0
	d0 = base.B2i32(cF == dZ)
	if d0 == dZ {
		be = cF
		goto cr
	}
	g = ar
	J = ak
	cN = cF
	cO = d0
	goto q
K:
	d2 = 0
	g3 = m.G1
	if g3 == 2 {
		goto cs
	}
	cI = ar
	cJ = 16815055
	aO = bf
	d3 = d2
ct:
	hc = m.G1
	if hc == 2 {
		goto cu
	}
	d4 = d2
cv:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	cL = d3
cx:
	hl = m.G1
	d5 = 0
	if base.B2i32(hl == d5)|base.B2i32(d4 == d5) != 0 {
		goto cy
	}
	d6 = aO
cz:
	ho = m.G1
	if ho == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hy = m.G1
	if hy == 1 {
		n = ar
		o = bf
		p = H
		q = h
		r = f
		s = cG
		t = cC
		u = cH
		v = cD
		w = aN
		x = i
		y = j
		A = dM
		z = 0
		goto a
	}
	cM = d7
	goto L
cs:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cI = g8
	cJ = g9
	aO = ha
	d3 = hb
	goto ct
cB:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cI
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cL
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	d7 = 0
	goto u
cu:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	d4 = hi
	goto cv
cw:
	hk = m.G0
	cK = hk - 16
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = aO
	cL = cK
	goto cx
cy:
	m.StepsLeft = b - 1
	hm = Fn1739(m, cI, cJ, aO)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto cB
	}
	d6 = hm
	goto cz
cA:
	m.G0 = cL + 16
	d7 = d6
	goto u
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	Q = 6
	goto b
N:
	d8 = 7
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	if S == 0 {
		Q = d8
		goto b
	}
	if S&3 == 0 {
		aA = S
		goto h
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if hB == 0 {
		goto cC
	}
	bi = S + 1
	if bi&3 == 0 {
		aA = bi
		goto h
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if hC == 0 {
		aP = bi
		goto i
	}
	bj = S + 2
	if bj&3 == 0 {
		aA = bj
		goto h
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hD == 0 {
		aP = bj
		goto i
	}
	d9 = 3
	bk = S + d9
	if bk&d9 == 0 {
		aA = bk
		goto h
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if hE == 0 {
		aP = bk
		goto i
	}
	cP = S + 4
	if cP&3 != 0 {
		aP = cP
		goto i
	}
	aA = cP
h:
	ea = aA - 5
	eb = aA - 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = 4
	ed = ea + ec
	cQ = eb + ec
	ee = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ef = -2139062144
	if (16843008-ee|ee)&ef == ef {
		ea = ed
		eb = cQ
		goto cD
	}
	eg = ed
	cR = cQ
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 1
	ei = eg + eh
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if hF != 0 {
		eg = ei
		cR = cR + eh
		goto cE
	}
	aP = ei
i:
	ej = aP - S
cF:
	ek = ej + 1
	T = d8
	aQ = base.B2i32(g == 0)
	aB = ek
	as = S
	aq = base.I64_extend_i32_u(ek)
	goto O
cC:
	ej = 0
	goto cF
P:
	el = hG
	goto Q
R:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(l == 1) != 0 {
		goto cG
	}
	cS = aN
cH:
	hK = m.G1
	if hK == 0 {
		d = cS
		goto V
	}
	cT = cS
	goto S
cG:
	m.StepsLeft = b - 1
	hI = Fn1683(m, g, aq)
	a = m.M
	b = m.StepsLeft
	em = 1
	hJ = m.G1
	if hJ == em {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = T
		t = aQ
		u = aB
		v = as
		w = aN
		x = i
		y = j
		A = aq
		z = em
		goto a
	}
	cS = hI
	goto cH
T:
	m.StepsLeft = b - 1
	hM = Fn1668(m, aq)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = T
		t = aQ
		u = aB
		v = as
		w = cT
		x = i
		y = j
		A = aq
		z = 2
		goto a
	}
	en = hM
	goto U
W:
	if d == 0 {
		Q = T
		goto b
	}
	eo = 0
	ep = base.B2i32(aB == eo)
	if ep == eo {
		goto cI
	}
cJ:
	hP = *(*int32)(unsafe.Add(a, _consts[15]))
	aC = ep
	bl = base.B2i32(hP == 0)
	goto X
cI:
	base.MemoryCopy(m, d, as, aB)
	goto cJ
Y:
	if bl != 0 {
		bp = T
		cX = aC
		et = bl
		bq = as
		cB = aq
		goto al
	}
	hR = *(*int32)(unsafe.Add(a, _consts[16]))
	bm = hR
	goto Z
aa:
	m.StepsLeft = b - 1
	hT = m.T0[bm].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = T
		t = aC
		u = bm
		v = as
		w = d
		x = i
		y = j
		A = aq
		z = 3
		goto a
	}
	U = hT
	goto ab
ac:
	hW = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(hW) <= 27 {
		goto cK
	}
cL:
	dN = *(*int64)(unsafe.Add(a, _consts[18]))
	if dN <= 0 {
		cA = dN
		goto o
	}
	dO = base.I64_extend_i32_s(U)
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[19])))
	if dN-dO <= ax {
		goto cM
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
	cA = ax
o:
	hY = *(*int32)(unsafe.Add(a, _consts[21]))
	bn = hY
	ay = cA
	goto ad
cK:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	dP = *(*int64)(unsafe.Add(a, _consts[22]))
	if dP == 0 {
		cA = ax
		goto o
	}
	hX = base.B2i32(ax < dP-dO)
	if ax < dP-dO {
		cA = ax
		goto o
	}
	P = T
	at = aC
	au = hX
	av = U
	az = ax
	goto r
ae:
	m.StepsLeft = b - 1
	h0 = m.T0[bn].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = T
		t = aC
		u = bn
		v = U
		w = d
		x = i
		y = j
		A = ay
		z = 4
		goto a
	}
	ae = h0
	goto af
ag:
	eq = base.B2i32(ae == 0)
	if ae == 0 {
		P = T
		at = ae
		au = eq
		av = U
		az = ay
		goto r
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[23]))
	bo = h3
	cU = eq
	goto ah
ai:
	m.StepsLeft = b - 1
	h5 = m.T0[bo].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = bo
		t = ae
		u = cU
		v = U
		w = d
		x = i
		y = j
		A = ay
		z = 5
		goto a
	}
	cV = h5
	goto aj
ak:
	h8 = 18698216
	h9 = *(*int32)(unsafe.Add(a, _consts[19]))
	cW = h9 + cV
	*(*int32)(unsafe.Add(a, _consts[19])) = cW
	ia = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ia) < uint32(cW) {
		goto cN
	}
cO:
	ib = 18698252
	ic = *(*int32)(unsafe.Add(a, _consts[25]))
	aD = ic + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aD
	er = *(*int32)(unsafe.Add(a, _consts[26]))
	es = base.B2i32(uint32(aD) <= uint32(er))
	if uint32(aD) <= uint32(er) {
		c = g
		E = J
		O = H
		bz = aD
		e = ae
		bA = es
		bB = U
		D = ay
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aD
	c = g
	E = J
	O = H
	bz = aD
	e = ae
	bA = es
	bB = U
	D = ay
	goto n
cN:
	*(*int32)(unsafe.Add(a, _consts[24])) = cW
	goto cO
am:
	ie = *(*int32)(unsafe.Add(a, _consts[21]))
	aR = ie
	goto an
ao:
	m.StepsLeft = b - 1
	ih = m.T0[aR].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		n = g
		o = J
		p = H
		q = h
		r = f
		s = bp
		t = cX
		u = aR
		v = bq
		w = d
		x = i
		y = j
		A = cB
		z = 6
		goto a
	}
	br = ih
	goto ap
aq:
	eu = ij
	goto ar
as:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	bs = il
	goto at
au:
	if bs != 0 {
		aT = bs
		al = H
		goto g
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if ev != 0 {
		aT = ev
		al = H
		goto g
	}
	in = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(in)
	io = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < io {
		goto cP
	}
cQ:
	cY = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(cY)
	ip = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = ip + 1
	bt = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ew = base.B2i32(bt == cY)
	if bt == cY {
		aT = bt
		al = ew
		goto g
	}
	bu = bt
	cZ = ew
	goto av
cP:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto cQ
aw:
	m.StepsLeft = b - 1
	Fn1724(m, bu, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		n = g
		o = bu
		p = cZ
		q = h
		r = f
		s = P
		t = at
		u = au
		v = av
		w = d
		x = i
		y = j
		A = az
		z = 7
		goto a
	}
	goto ax
ay:
	ex = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(ex)+164))
	it = base.B2i32(bv == 0)
	if bv == 0 {
		aT = bv
		al = it
		goto g
	}
	aS = bv
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 7
	iu = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	ey = iu + 1
	*(*int32)(unsafe.Add(a, uint32(aS)+40)) = ey
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)+164))
	if c0 != 0 {
		aS = c0
		goto cR
	}
	ez = c0
	eA = ey
	goto az
aA:
	iw = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(iw) <= uint32(d) {
		goto cS
	}
	ix = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(ix) <= uint32(d) {
		goto cT
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(d) < uint32(iz)) {
		iA = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = iA
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = d
		Q = P
		goto b
	}
cS:
	iB = *(*int32)(unsafe.Add(a, uint32(g)+552))
	aE = base.B2i32(iB == 0)
	goto aB
cT:
	iy = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = iy
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = d
	Q = P
	goto b
aC:
	eB = iC
	goto aD
aE:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(l == 8) != 0 {
		goto cU
	}
cV:
	iF = m.G1
	if iF == 0 {
		Q = P
		goto b
	}
	goto aF
cU:
	m.StepsLeft = b - 1
	Fn1662(m, g, d)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		n = g
		o = aE
		p = al
		q = h
		r = f
		s = P
		t = at
		u = au
		v = av
		w = d
		x = i
		y = j
		A = az
		z = 8
		goto a
	}
	goto cV
aG:
	iH = *(*int32)(unsafe.Add(a, _consts[15]))
	bw = base.B2i32(iH == 0)
	goto aH
aI:
	if bw != 0 {
		eE = bw
		c2 = aE
		goto aO
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[23]))
	bx = iJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	iL = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		n = bx
		o = aE
		p = al
		q = h
		r = f
		s = P
		t = at
		u = au
		v = av
		w = d
		x = i
		y = j
		A = az
		z = 9
		goto a
	}
	c1 = iL
	goto aL
aM:
	iO = 18698216
	iP = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = iP - c1
	iQ = 18698252
	iR = *(*int32)(unsafe.Add(a, _consts[25]))
	eC = iR - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = eC
	eD = eC
	goto aN
aP:
	iT = *(*int32)(unsafe.Add(a, _consts[27]))
	by = iT
	goto aQ
aR:
	m.StepsLeft = b - 1
	m.T0[by].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		n = by
		o = c2
		p = al
		q = h
		r = f
		s = P
		t = at
		u = au
		v = av
		w = d
		x = i
		y = j
		A = az
		z = 10
		goto a
	}
	goto aS
aT:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dQ
	*(*int64)(unsafe.Add(a, uint32(e))) = dQ
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = eF
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dQ
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(iY)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	eG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if eH == eF {
		goto cW
	}
	c3 = eG + 12
	eI = -1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = eI + 1
	iZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if eH != iZ {
		c3 = c3 + 16
		eI = eJ
		goto cX
	}
	eK = eJ
cY:
	i0 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i0 + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	i2 = *(*int32)(unsafe.Add(a, uint32(eG+eK<<4)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+428))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = B - -64
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = i3
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = e
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bC = i4
	bD = B + 60
	K = e + 8
	goto aU
cW:
	eK = -32768
	goto cY
aV:
	m.StepsLeft = b - 1
	i6 = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, bC, i, j, K, bD)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		n = c
		o = E
		p = O
		q = h
		r = f
		s = bC
		t = e
		u = bD
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 11
		goto a
	}
	F = i6
	goto aW
aX:
	eL = h
	goto aY
aZ:
	jb = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bE = jb - 1
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bE
	if bE != 0 {
		C = bE
		goto a3
	}
	c4 = bE
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1659(m, c, E)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		n = c
		o = E
		p = O
		q = h
		r = f
		s = F
		t = e
		u = c4
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 12
		goto a
	}
	goto a2
a4:
	jf = *(*int32)(unsafe.Add(a, uint32(B)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = jf
	goto a5
a6:
	switch F {
	case 0:
		bV = E
		aH = O
		dm = K
		goto bU
	default:
		aF = E
		af = O
		goto d
	case 7:
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if eM != 0 {
		aF = eM
		af = O
		goto d
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if eN != 0 {
		aF = eN
		af = O
		goto d
	}
	jh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ji {
		goto cZ
	}
c0:
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(c5)
	jj = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = jj + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+288))
	eO = base.B2i32(bF == c5)
	if bF == c5 {
		aF = bF
		af = eO
		goto d
	}
	bG = bF
	c6 = eO
	goto a7
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto c0
a8:
	m.StepsLeft = b - 1
	Fn1724(m, bG, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		n = c
		o = bG
		p = c6
		q = h
		r = f
		s = F
		t = e
		u = C
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 13
		goto a
	}
	goto a9
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = 7
	bH = *(*int32)(unsafe.Add(a, uint32(eP)+164))
	jn = base.B2i32(bH == 0)
	if bH == 0 {
		aF = bH
		af = jn
		goto d
	}
	aU = bH
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 7
	jo = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	eQ = jo + 1
	*(*int32)(unsafe.Add(a, uint32(aU)+40)) = eQ
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+164))
	if c7 != 0 {
		aU = c7
		goto c1
	}
	eR = c7
	eS = eQ
	goto bb
bc:
	jq = *(*int32)(unsafe.Add(a, uint32(B)+60))
	aV = jq
	goto bd
be:
	if aV != 0 {
		dc = aV
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	goto bf
bg:
	eT = 0
	jt = m.G1
	if jt == 2 {
		goto c2
	}
	c8 = c
	c9 = 16818474
	aW = B
	eU = eT
c3:
	jC = m.G1
	if jC == 2 {
		goto c4
	}
	eV = eT
c5:
	jJ = m.G1
	if jJ == 0 {
		goto c6
	}
	db = eU
c7:
	jL = m.G1
	eW = 0
	if base.B2i32(jL == eW)|base.B2i32(eV == eW) != 0 {
		goto c8
	}
	eX = aW
c9:
	jO = m.G1
	if jO == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jY = m.G1
	if jY == 1 {
		n = c
		o = aV
		p = af
		q = h
		r = f
		s = F
		t = e
		u = C
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 14
		goto a
	}
	bK = eY
	goto bh
c2:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(bI)))
	jz = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	c8 = jy
	c9 = jz
	aW = jA
	eU = jB
	goto c3
db:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = 0
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c8
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = db
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 16
	eY = 0
	goto v
c4:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	eV = jI
	goto c5
c6:
	jK = m.G0
	da = jK - 16
	m.G0 = da
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = aW
	db = da
	goto c7
c8:
	m.StepsLeft = b - 1
	jM = Fn1739(m, c8, c9, aW)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		goto db
	}
	eX = jM
	goto c9
da:
	m.G0 = db + 16
	eY = eX
	goto v
bi:
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	dk = bK
	ag = af
	V = K
	goto s
bk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dc
	bL = B + 16
	goto bl
bm:
	eZ = 0
	j2 = m.G1
	if j2 == 2 {
		goto dc
	}
	dd = c
	de = 16819573
	aX = bL
	e0 = eZ
dd:
	kb = m.G1
	if kb == 2 {
		goto de
	}
	e1 = eZ
df:
	ki = m.G1
	if ki == 0 {
		goto dg
	}
	dg = e0
dh:
	kk = m.G1
	e2 = 0
	if base.B2i32(kk == e2)|base.B2i32(e1 == e2) != 0 {
		goto di
	}
	e3 = aX
dj:
	kn = m.G1
	if kn == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kx = m.G1
	if kx == 1 {
		n = c
		o = bL
		p = af
		q = h
		r = f
		s = F
		t = e
		u = C
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 15
		goto a
	}
	dh = e4
	goto bn
dc:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 16
	j6 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	dd = j7
	de = j8
	aX = j9
	e0 = ka
	goto dd
dl:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dd
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dg
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 16
	e4 = 0
	goto w
de:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	e1 = kh
	goto df
dg:
	kj = m.G0
	df = kj - 16
	m.G0 = df
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = aX
	dg = df
	goto dh
di:
	m.StepsLeft = b - 1
	kl = Fn1739(m, dd, de, aX)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		goto dl
	}
	e3 = kl
	goto dj
dk:
	m.G0 = dg + 16
	e4 = e3
	goto w
bo:
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	bO = *(*int32)(unsafe.Add(a, uint32(B)+60))
	kz = base.B2i32(bO == 0)
	if bO == 0 {
		dk = bO
		ag = kz
		V = K
		goto s
	}
	kA = *(*int32)(unsafe.Add(a, _consts[15]))
	aG = bO
	bP = base.B2i32(kA == 0)
	goto bp
bq:
	if bP != 0 {
		e7 = bP
		dj = K
		goto bw
	}
	kC = *(*int32)(unsafe.Add(a, _consts[23]))
	bQ = kC
	goto br
bs:
	m.StepsLeft = b - 1
	kE = m.T0[bQ].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		n = c
		o = aG
		p = bQ
		q = h
		r = f
		s = F
		t = e
		u = C
		v = K
		w = d
		x = i
		y = j
		A = D
		z = 16
		goto a
	}
	di = kE
	goto bt
bu:
	kH = 18698216
	kI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = kI - di
	kJ = 18698252
	kK = *(*int32)(unsafe.Add(a, _consts[25]))
	e5 = kK - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = e5
	e6 = e5
	goto bv
bx:
	kM = *(*int32)(unsafe.Add(a, _consts[27]))
	bR = kM
	goto by
bz:
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		n = c
		o = aG
		p = bR
		q = h
		r = f
		s = F
		t = e
		u = C
		v = dj
		w = d
		x = i
		y = j
		A = D
		z = 17
		goto a
	}
	goto bA
bB:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(kQ) <= uint32(e) {
		goto dm
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(kR) <= uint32(e) {
		goto dn
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(kS)) {
		e9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = e9
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		ap = e9
		W = ag
		X = h
		Y = f
		N = F
		Z = e
		aa = C
		ab = V
		ac = i
		ad = j
		goto c
	}
dm:
	kT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	aY = base.B2i32(kT == 0)
	goto bC
dn:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	ap = e8
	W = ag
	X = h
	Y = f
	N = F
	Z = e
	aa = C
	ab = V
	ac = i
	ad = j
	goto c
bD:
	fa = kU
	goto bE
bF:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(l == 18) != 0 {
		goto do
	}
dp:
	kX = m.G1
	if kX == 0 {
		ap = aY
		W = ag
		X = h
		Y = f
		N = F
		Z = e
		aa = C
		ab = V
		ac = i
		ad = j
		goto c
	}
	goto bG
do:
	m.StepsLeft = b - 1
	Fn1662(m, c, e)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = c
		o = aY
		p = ag
		q = h
		r = f
		s = F
		t = e
		u = C
		v = V
		w = d
		x = i
		y = j
		A = D
		z = 18
		goto a
	}
	goto dp
bH:
	kZ = *(*int32)(unsafe.Add(a, _consts[15]))
	bS = base.B2i32(kZ == 0)
	goto bI
bJ:
	if bS != 0 {
		ff = bS
		bU = ag
		goto bP
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[23]))
	bT = k1
	goto bK
bL:
	m.StepsLeft = b - 1
	k3 = m.T0[bT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		n = c
		o = bT
		p = ag
		q = h
		r = f
		s = F
		t = e
		u = C
		v = V
		w = d
		x = i
		y = j
		A = D
		z = 19
		goto a
	}
	dl = k3
	goto bM
bN:
	k6 = 18698216
	fb = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = fb - dl
	k7 = 18698252
	k8 = *(*int32)(unsafe.Add(a, _consts[25]))
	fc = k8 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = fc
	fd = fc
	fe = fb
	goto bO
bQ:
	la = *(*int32)(unsafe.Add(a, _consts[27]))
	aZ = la
	goto bR
bS:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		n = c
		o = aZ
		p = bU
		q = h
		r = f
		s = F
		t = e
		u = C
		v = V
		w = d
		x = i
		y = j
		A = D
		z = 20
		goto a
	}
	goto bT
bV:
	a0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if a0 != 0 {
		fg = 0
		*(*int32)(unsafe.Add(a, uint32(a0)+8)) = fg
		*(*int64)(unsafe.Add(a, uint32(a0))) = 0
		fh = 1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = fh
		lf = *(*int32)(unsafe.Add(a, uint32(e)+8))
		lg = *(*int32)(unsafe.Add(a, uint32(aH)))
		*(*int32)(unsafe.Add(a, uint32(lf))) = lg
		lh = *(*int32)(unsafe.Add(a, uint32(aH)+8))
		*(*int32)(unsafe.Add(a, uint32(aH)+8)) = lh + fh
		li = *(*int32)(unsafe.Add(a, uint32(B)+76))
		am = li
		a1 = fg
		aw = a0
		goto bW
	}
	ap = bV
	W = aH
	X = h
	Y = f
	N = 0
	Z = e
	aa = C
	ab = a0
	ac = i
	ad = j
	goto c
bX:
	if am != 0 {
		L = bV
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = d
	bW = B + 32
	goto bY
bZ:
	fi = 0
	ll = m.G1
	if ll == 2 {
		goto dq
	}
	dn = c
	do = 16818806
	a2 = bW
	fj = fi
dr:
	lu = m.G1
	if lu == 2 {
		goto ds
	}
	fk = fi
dt:
	lB = m.G1
	if lB == 0 {
		goto du
	}
	dq = fj
dv:
	lD = m.G1
	fl = 0
	if base.B2i32(lD == fl)|base.B2i32(fk == fl) != 0 {
		goto dw
	}
	fm = a2
dx:
	lG = m.G1
	if lG == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lQ = m.G1
	if lQ == 1 {
		n = c
		o = bW
		p = am
		q = h
		r = f
		s = a1
		t = e
		u = C
		v = aw
		w = d
		x = i
		y = j
		A = D
		z = 21
		goto a
	}
	a3 = fn
	goto b0
dq:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 16
	lp = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(bX)))
	lr = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	dn = lq
	do = lr
	a2 = ls
	fj = lt
	goto dr
dz:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dn
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dq
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 16
	fn = 0
	goto x
ds:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	fk = lA
	goto dt
du:
	lC = m.G0
	dp = lC - 16
	m.G0 = dp
	*(*int32)(unsafe.Add(a, uint32(dp)+12)) = a2
	dq = dp
	goto dv
dw:
	m.StepsLeft = b - 1
	lE = Fn1739(m, dn, do, a2)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto dz
	}
	fm = lE
	goto dx
dy:
	m.G0 = dq + 16
	fn = fm
	goto x
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1760(m, e)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		n = c
		o = a3
		p = am
		q = h
		r = f
		s = a1
		t = e
		u = C
		v = aw
		w = d
		x = i
		y = j
		A = D
		z = 22
		goto a
	}
	goto b4
b5:
	ap = a3
	W = am
	X = h
	Y = f
	N = 1
	Z = e
	aa = C
	ab = aw
	ac = i
	ad = j
	goto c
b7:
	lW = *(*int32)(unsafe.Add(a, uint32(L)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = lW
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = e
	dr = int32(*(*int16)(unsafe.Add(a, uint32(L)+34)))
	if dr <= 0 {
		ap = L
		W = am
		X = h
		Y = f
		N = a1
		Z = e
		aa = C
		ab = aw
		ac = i
		ad = dr
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = am
	ds = 0
	b0 = f
	b1 = e
	a4 = C
	dt = aw
	fo = i
	fp = dr
	du = lX
	dv = R
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = ds * 12
	dw = fq + du
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+10)))
	if lY&4 != 0 {
		goto dB
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	fC = int32(uint32(l9) >> 4)
	if fC == 0 {
		goto dC
	}
	fD = *(*int32)(unsafe.Add(a, uint32(fC<<2)+uint32(_consts[28])))
	if fD == 0 {
		ca = bZ
		cb = b0
		cc = b1
		cd = a4
		ce = dt
		cf = fo
		goto p
	}
	k = fD
y:
	if k&3 == 0 {
		aJ = k
		goto j
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ma == 0 {
		goto dD
	}
	b5 = k + 1
	if b5&3 == 0 {
		aJ = b5
		goto j
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if mb == 0 {
		a6 = b5
		goto k
	}
	b6 = k + 2
	if b6&3 == 0 {
		aJ = b6
		goto j
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if mc == 0 {
		a6 = b6
		goto k
	}
	fE = 3
	b7 = k + fE
	if b7&fE == 0 {
		aJ = b7
		goto j
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if md == 0 {
		a6 = b7
		goto k
	}
	dA = k + 4
	if dA&3 != 0 {
		a6 = dA
		goto k
	}
	aJ = dA
j:
	fF = aJ - 5
	fG = aJ - 4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = 4
	fI = fF + fH
	dB = fG + fH
	fJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	fK = -2139062144
	if (16843008-fJ|fJ)&fK == fK {
		fF = fI
		fG = dB
		goto dE
	}
	fL = fI
	dC = dB
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 1
	fN = fL + fM
	me = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if me != 0 {
		fL = fN
		dC = dC + fM
		goto dF
	}
	a6 = fN
k:
	fO = a6 - k
dG:
	ai = fO & 1073741823
	if ai == 0 {
		ca = bZ
		cb = b0
		cc = b1
		cd = a4
		ce = dt
		cf = ai
		goto p
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if mf&223 != 72 {
		goto dH
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if mg&223 != 73 {
		goto dI
	}
	dD = 100
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if mh&223 != 68 {
		an = dD
		aK = k + 2
		goto e
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if mi&223 != 68 {
		an = dD
		aK = k + 3
		goto e
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if mj&223 != 69 {
		goto dJ
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if mk&223 == 78 {
		fP = dD
		goto dK
	}
	an = 110
	aK = k + 5
e:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+uint32(_consts[29]))))
	if mm != an {
		fT = b1
		fU = an
		goto dL
	}
	fP = an
dK:
	fQ = 0
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	fS = 32
	if fR|fS == fS {
		f3 = fR
		aM = fQ
		f4 = a4
		cg = k
		goto z
	}
	fT = fQ
	fU = fP
dL:
	if ai == 1 {
		ca = bZ
		cb = b0
		cc = fT
		cd = a4
		ce = fU
		cf = ai
		goto p
	}
	fV = 1
	fW = ai - fV
	b8 = fV
	b9 = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = k + b8
	aj = k + b9
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if mn&223 != 72 {
		goto dN
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	if mo&223 != 73 {
		goto dO
	}
	dE = 100
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	if mp&223 != 68 {
		goto dP
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+4))))
	if mq&223 != 68 {
		goto dQ
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	if mr&223 != 69 {
		goto dR
	}
	fX = aj + 6
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if ms&223 == 78 {
		dF = dE
		goto dS
	}
	ao = 110
	aL = fX
f:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(mt)+uint32(_consts[29]))))
	if mu != ao {
		dG = ao
		goto A
	}
	dF = ao
dS:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if mv != 32 {
		dG = dF
		goto A
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aj+7))))
	fZ = 32
	if fY|fZ == fZ {
		goto dT
	}
	dG = dF
A:
	f0 = 1
	f1 = b8 + f0
	dH = b9 + f0
	if dH != fW {
		b8 = f1
		b9 = dH
		goto dM
	}
	ca = fW
	cb = dG
	cc = aj
	cd = f1
	ce = dH
	cf = ai
p:
	mw = *(*int32)(unsafe.Add(a, uint32(L)+28))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = dv | mw
	ci = ca
	cj = cb
	ck = cc
	cl = cd
	cm = ce
	cn = cf
	a9 = fp
	gc = du
	gd = dv
dU:
	co = ds + 1
	if co < base.I32_extend16_s(a9) {
		bZ = ci
		ds = co
		b0 = cj
		b1 = ck
		a4 = cl
		dt = cm
		fo = cn
		fp = a9
		du = gc
		dv = gd
		goto dA
	}
	cp = 0
	ge = base.B2i32(c == cp)
	if c == cp {
		ba = ge
		cq = ci
		cr = co
		cs = cj
		bb = cp
		ct = ck
		cu = cl
		cv = cm
		cw = cn
		cx = a9
		goto t
	}
	gf = ge
	gg = ci
	gh = co
	gi = cj
	gj = cp
	gk = ck
	gl = cl
	gm = cm
	gn = cn
	gp = a9
	goto b8
z:
	if f3 != 0 {
		goto dV
	}
	a8 = 6
dW:
	if uint32(a8+aM) <= uint32(ai) {
		goto dX
	}
	f7 = f4
dY:
	if aM == 0 {
		goto B
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if my != 0 {
		goto B
	}
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(cg-1))) = uint8(mz)
B:
	mA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	f8 = 2
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = mA | f8
	f9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ga = fq + f9
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(ga)+10)))
	gb = mB | f8
	*(*uint16)(unsafe.Add(a, uint32(ga)+10)) = uint16(gb)
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(L)+34)))
	ci = gb
	cj = cg
	ck = aM
	cl = f7
	cm = a8
	cn = ai
	a9 = mC
	gc = f9
	gd = 1024
	goto dU
dT:
	f2 = b9 + 1
	f3 = fY
	aM = f2
	f4 = b8
	cg = f2 + k
	goto z
dB:
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ah&3 == 0 {
		aI = ah
		goto l
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if lZ == 0 {
		goto dZ
	}
	b2 = ah + 1
	if b2&3 == 0 {
		aI = b2
		goto l
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if l5 == 0 {
		a5 = b2
		goto m
	}
	b3 = ah + 2
	if b3&3 == 0 {
		aI = b3
		goto l
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if l6 == 0 {
		a5 = b3
		goto m
	}
	fr = 3
	b4 = ah + fr
	if b4&fr == 0 {
		aI = b4
		goto l
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if l7 == 0 {
		a5 = b4
		goto m
	}
	dx = ah + 4
	if dx&3 != 0 {
		a5 = dx
		goto m
	}
	aI = dx
l:
	fs = aI - 5
	ft = aI - 4
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = 4
	fv = fs + fu
	dy = ft + fu
	fw = *(*int32)(unsafe.Add(a, uint32(dy)))
	fx = -2139062144
	if (16843008-fw|fw)&fx == fx {
		fs = fv
		ft = dy
		goto d0
	}
	fy = fv
	dz = dy
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = 1
	fA = fy + fz
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if l8 != 0 {
		fy = fA
		dz = dz + fz
		goto d1
	}
	a5 = fA
m:
	fB = a5 - ah
d2:
	k = fB + ah + 1
	goto y
dZ:
	fB = 0
	goto d2
dC:
	k = 17012825
	goto y
dD:
	fO = 0
	goto dG
dH:
	an = 104
	aK = k
	goto e
dI:
	an = 105
	aK = k + 1
	goto e
dJ:
	an = 101
	aK = k + 4
	goto e
dN:
	ao = 104
	aL = a7
	goto f
dO:
	ao = 105
	aL = a7 + 1
	goto f
dP:
	ao = dE
	aL = a7 + 2
	goto f
dQ:
	ao = dE
	aL = a7 + 3
	goto f
dR:
	ao = 101
	aL = a7 + 4
	goto f
dV:
	a8 = 7
	goto dW
dX:
	ch = k + aM
	f5 = ai - aM + 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ch+a8))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(mx)
	f6 = 1
	dI = f5 - f6
	if a8 != dI {
		ch = ch + f6
		f5 = dI
		goto d3
	}
	f7 = dI
	goto dY
b9:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(mE) <= uint32(d) {
		goto d4
	}
	mF = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(mF) <= uint32(d) {
		goto d5
	}
	mH = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(mH)) {
		mI = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = mI
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		Q = N
		goto b
	}
d4:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+552))
	gr = base.B2i32(gq == 0)
	if gq == 0 {
		ba = gr
		cq = W
		cr = X
		cs = Y
		bb = N
		ct = Z
		cu = aa
		cv = ab
		cw = ac
		cx = ad
		goto t
	}
	dJ = gr
	goto ca
d5:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = mG
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	Q = N
	goto b
cb:
	m.StepsLeft = b - 1
	Fn1662(m, c, d)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		n = c
		o = dJ
		p = W
		q = X
		r = Y
		s = N
		t = Z
		u = aa
		v = ab
		w = d
		x = ac
		y = ad
		A = D
		z = 23
		goto a
	}
	goto cc
cd:
	mN = *(*int32)(unsafe.Add(a, _consts[15]))
	cy = base.B2i32(mN == 0)
	goto ce
cf:
	if cy != 0 {
		gu = cy
		gv = ba
		goto cl
	}
	mP = *(*int32)(unsafe.Add(a, _consts[23]))
	cz = mP
	goto cg
ch:
	m.StepsLeft = b - 1
	mR = m.T0[cz].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		n = cz
		o = ba
		p = cq
		q = cr
		r = cs
		s = bb
		t = ct
		u = cu
		v = cv
		w = d
		x = cw
		y = cx
		A = D
		z = 24
		goto a
	}
	dK = mR
	goto ci
cj:
	mU = 18698216
	mV = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = mV - dK
	mW = 18698252
	mX = *(*int32)(unsafe.Add(a, _consts[25]))
	gs = mX - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = gs
	gt = gs
	goto ck
cm:
	mZ = *(*int32)(unsafe.Add(a, _consts[27]))
	dL = mZ
	goto cn
co:
	m.StepsLeft = b - 1
	m.T0[dL].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		n = dL
		o = gv
		p = cq
		q = cr
		r = cs
		s = bb
		t = ct
		u = cu
		v = cv
		w = d
		x = cw
		y = cx
		A = D
		z = 25
		goto a
	}
	goto cp
cq:
	m.G0 = B + 80
	m.StepsLeft = b
	return Q
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, lI, lJ, lK, lL, lM, D, lN, lO, lP, lQ, lR, lS, lT, lU, lV int32
	var lW, lX, lY, lZ, l7, l8, l9, c, N, V, E, bu, bv, eM, bw, cg int32
	var ha, hb, W, ch, O, hc, X, ma, mb, mc, md, me, mf, mg, g, mh int32
	var mi, hd, he, mj, d, ci, aa, mk, hf, hg, eN, ml, cj, ck, bx, mm int32
	var hh, mn, mo, by, mp, cl, hi, cm, hj, hk, a4, mq, hl, hm, hn, bz int32
	var eO, mr, ms, ho, mt, a5, mu, hp, cn, eP, mv, mw, mx, eQ, eR, eS int32
	var hq, eT, my, eU, hr, hs, eV, ht, hu, hv, hw, mz, mA, hx, hy, co int32
	var cp, bA, cq, cr, eW, mB, eX, eY, eZ, e0, e1, e2, mC, mD, mE, hz int32
	var bB, aE, a6, bC, hA, mF, bD, mG, hB, hC, e3, e4, mH, mI, mJ, cs int32
	var I, ct, bE, aF, ab, mK, hD, cu, a7, mL, cv, mM, hE, aG, a8, mN int32
	var mO, mP, Q, mQ, hF, e5, e6, mR, hG, aH, bF, cw, hH, hI, hJ, mS int32
	var hK, hL, hM, mT, hN, hO, hP, hQ, hR, hS, hT, hU, hV, cx, R, bG int32
	var a9, ao, ap, mU, mV, bH, mW, hW, mX, mY, mZ, hX, hY, m0, hZ, m1 int32
	var cy, C, m2, m3, h0, m4, m5, m6, bI, af, aq, m7, h1, m8, h2, m9 int32
	var na, cz, nb, h3, e7, nc, h4, bJ, cA, nd, h5, h6, h7, ba, bb, h8 int32
	var ne, nf, ng, nh, cB, ni, cC, nj, nk, nl, cD, nm, h9, ia, nn, ib int32
	var cE, ic, id, ie, ig, ih, e8, e9, no, np, ii, nq, nr, ij, ik, fa int32
	var fb, fc, fd, fe, ns, nt, il, im, G, w, cF, in, io, e, x, y int32
	var nu, ip, iq, nv, nw, bK, cG, bL, nx, ny, nz, cH, nA, ff, ir, nB int32
	var is, nC, nD, it, nE, cI, bc, ag, B, A, nF, iu, iv, cJ, nG, nH int32
	var nI, cK, nJ, iw, cL, nK, fg, ix, fh, iy, nL, cM, cN, nM, nN, nO int32
	var cO, nP, iz, cP, bM, nQ, nR, cQ, nS, nT, iA, iB, cR, ah, ai, nU int32
	var nV, iC, bN, nW, nX, nY, bO, nZ, iD, iE, n0, bP, iF, iG, cS, n1 int32
	var fi, fj, fk, iH, n2, n3, iI, cT, fl, iJ, n4, n5, iK, iL, fm, iM int32
	var iN, iO, fn, iP, n6, n7, iQ, iR, iS, iT, iU, iV, iW, cU, n8, n9 int32
	var fo, fp, fq, iX, oa, ob, iY, iZ, fr, i0, i1, fs, i2, cV, oc, od int32
	var oe, cW, bQ, ac, of, og, oh, J, oi, oj, i3, ok, ol, i4, om, on int32
	var bR, ar, oo, i5, op, i6, oq, or, os, ot, ou, i7, ov, ow, aI, i8 int32
	var ox, oy, oz, oA, oB, oC, oD, i9, oE, oF, cX, oG, ja, oH, jb, jc int32
	var ft, oI, jd, oJ, oK, je, jf, oL, oM, oN, oO, oP, oQ, oR, jg, oS int32
	var oT, oU, jh, oV, f, oW, ji, cY, oX, cZ, oY, oZ, o0, o1, o2, fu int32
	var o3, o4, o5, c0, fv, jj, o6, o7, o8, o9, pa, pb, pc, jk, pd, jl int32
	var fw, jm, jn, as, c1, jo, jp, pe, pf, jq, pg, ph, pi, pj, pk, pl int32
	var pm, pn, po, pp, pq, pr, fx, ps, pt, pu, pv, pw, px, bS, jr, py int32
	var js, pz, pA, pB, pC, pD, fy, pE, pF, pG, aJ, c2, fz, pH, pI, pJ int32
	var pK, pL, pM, pN, jt, pO, pP, ju, pQ, bT, jv, jw, pR, jx, c3, pS int32
	var pT, fA, pU, fB, pV, pW, c4, pX, pY, pZ, p0, p1, p2, fC, p3, p4 int32
	var p5, fD, p6, jy, jz, p7, fE, jA, jB, jC, H, aj, K, p8, jD, jE int32
	var p9, qa, qb, qc, qd, bd, qe, qf, qg, qh, qi, qj, aK, c5, c6, c7 int32
	var c8, fF, qk, ql, qm, qn, qo, qp, qq, jF, qr, qs, jG, qt, bU, jH int32
	var jI, qu, jJ, qv, qw, fG, qx, fH, qy, qz, aL, fI, qA, qB, qC, qD int32
	var qE, qF, be, qG, qH, qI, fJ, qJ, jK, qK, fK, fL, qL, qM, qN, qO int32
	var qP, jL, qQ, qR, jM, fM, fN, bV, qS, jN, qT, qU, qV, qW, qX, c9 int32
	var qY, qZ, q0, q1, aM, da, db, fO, q2, q3, q4, q5, q6, q7, q8, jO int32
	var q9, ra, jP, rb, bW, jQ, jR, rc, jS, fP, rd, re, fQ, rf, fR, rg int32
	var rh, bf, fS, ri, rj, rk, rl, rm, rn, dc, ro, rp, rq, fT, rr, S int32
	var rs, jT, dd, rt, jU, jV, ru, rv, rw, rx, ry, bg, rz, rA, rB, rC int32
	var rD, rE, aN, de, df, dg, dh, fU, rF, rG, rH, rI, rJ, rK, rL, jW int32
	var rM, rN, jX, rO, bX, jY, jZ, rP, j0, rQ, rR, fV, rS, fW, rT, rU int32
	var aO, fX, rV, rW, rX, rY, rZ, r0, bh, r1, r2, r3, fY, r4, j1, r5 int32
	var r6, di, r7, j2, r8, r9, sa, sb, sc, bi, sd, se, sf, sg, sh, si int32
	var aP, dj, dk, dl, dm, fZ, sj, sk, sl, sm, sn, so, sp, j3, sq, sr int32
	var j4, ss, bY, j5, j6, st, j7, su, sv, f0, sw, f1, sx, sy, aQ, f2 int32
	var sz, sA, sB, sC, sD, sE, bj, sF, sG, sH, f3, sI, ad, sJ, sK, j8 int32
	var sL, sM, sN, f4, ak, al, j9, ka, sO, f5, sP, sQ, sR, sS, sT, bZ int32
	var sU, sV, sW, sX, sY, aR, dn, do, dp, f6, sZ, s0, s1, s2, s3, s4 int32
	var s5, kb, s6, s7, kc, s8, b0, kd, ke, s9, kf, kg, ta, tb, f7, tc int32
	var f8, td, te, aS, dq, tf, tg, th, ti, tj, tk, b1, tl, tm, tn, f9 int32
	var to, ga, tp, dr, tq, kh, tr, ts, tt, tu, tv, bk, tw, tx, ty, tz int32
	var tA, tB, aT, ds, dt, du, dv, gb, tC, tD, tE, tF, tG, tH, tI, ki int32
	var tJ, tK, kj, tL, b2, kk, kl, tM, km, tN, tO, gc, tP, gd, tQ, tR int32
	var aU, ge, tS, tT, tU, tV, tW, tX, bl, tY, tZ, t0, gf, t1, gg, t2 int32
	var aV, t3, t4, t5, t6, t7, t8, b3, t9, ua, ub, uc, ud, kn, Y, at int32
	var gh, dw, ue, uf, ug, uh, ui, uj, uk, dx, ul, um, dy, un, ko, uo int32
	var kp, kq, gi, up, kr, uq, ur, ks, au, us, dz, ut, gj, uu, uv, uw int32
	var kt, ku, gk, gl, ux, dA, uy, gm, dB, uz, uA, kv, uB, dC, kw, kx int32
	var uC, dD, uD, uE, uF, uG, uH, aW, uI, uJ, uK, uL, uM, uN, uO, am int32
	var dE, dF, dG, dH, gn, ky, uP, uQ, uR, uS, uT, uU, uV, kz, uW, uX int32
	var kA, uY, dI, kB, kC, uZ, kD, u0, u1, gp, u2, dJ, u3, u4, aX, gq int32
	var gr, u5, u6, u7, u8, kE, u9, va, vb, vc, vd, ve, vf, aY, vg, vh int32
	var vi, kF, vj, kG, vk, kH, vl, kI, vm, dK, vn, vo, gs, gt, gu, gv int32
	var vp, vq, vr, vs, vt, vu, b4, vv, vw, vx, vy, vz, gw, vA, vB, vC int32
	var vD, vE, b5, vF, vG, vH, vI, vJ, aZ, dL, dM, dN, gx, vK, vL, vM int32
	var vN, vO, vP, vQ, kJ, vR, vS, kK, vT, b6, kL, kM, vU, kN, kO, vV int32
	var vW, gy, vX, gz, vY, vZ, a0, dO, v0, v1, v2, v3, v4, v5, b7, v6 int32
	var v7, v8, gA, v9, gB, wa, wb, wc, gC, wd, gD, we, wf, wg, wh, wi int32
	var bm, wj, wk, wl, wm, wn, wo, a1, dP, dQ, dR, dS, gE, wp, wq, wr int32
	var ws, wt, wu, wv, kP, ww, wx, kQ, wy, b8, kR, kS, wz, kT, wA, wB int32
	var gF, wC, gG, wD, wE, a2, gH, wF, wG, wH, wI, wJ, wK, bn, wL, wM int32
	var wN, gI, wO, kU, wP, gJ, kV, kW, kX, kY, wQ, kZ, k0, gK, gL, wR int32
	var k1, wS, wT, wU, wV, wW, gM, wX, wY, wZ, a3, dT, gN, w0, w1, w2 int32
	var w3, w4, w5, w6, k2, w7, w8, k3, w9, b9, k4, k5, xa, k6, dU, xb int32
	var xc, gO, xd, gP, xe, xf, dV, xg, xh, xi, xj, xk, xl, gQ, xm, xn int32
	var xo, gR, xp, k7, xq, gS, bo, gT, gU, gV, gW, ca, gX, gY, xr, xs int32
	var k8, xt, bp, dW, dX, dY, dZ, d0, d1, d2, d3, xu, xv, xw, xx, xy int32
	var xz, xA, xB, d4, xC, xD, xE, xF, xG, xH, xI, k9, xJ, la, d5, lb int32
	var lc, gZ, xK, ld, xL, xM, xN, xO, xP, xQ, xR, le, xS, xT, xU, xV int32
	var xW, xX, xY, d6, xZ, x0, x1, x2, x3, d7, x4, x5, x6, x7, Z, lf int32
	var lg, g0, x8, x9, ya, yb, yc, yd, ye, g1, yf, yg, lh, yh, d8, d9 int32
	var yi, li, yj, lj, lk, g2, yk, ll, yl, ym, ea, yn, yo, lm, ln, T int32
	var yp, yq, lo, yr, eb, lp, lq, ys, yt, lr, yu, ls, yv, g3, yw, yx int32
	var ec, yy, yz, yA, yB, yC, yD, yE, lt, lu, lv, yF, yG, yH, yI, yJ int32
	var yK, ed, yL, yM, yN, yO, ae, av, aw, ax, ay, az, aA, aB, aC, yP int32
	var yQ, yR, aD, ee, ef, eg, cb, eh, bq, ei, ej, ek, cc, el, yS, yT int32
	var yU, yV, lw, lx, ly, em, en, eo, U, ep, P, eq, er, es, et, eu int32
	var yW, yX, yY, yZ, y0, y1, lz, lA, g4, y2, y3, y4, g5, ev, ew, ex int32
	var br, ey, ez, eA, eB, eC, eD, eE, y5, y6, eF, y7, y8, eG, y9, za int32
	var zb, g6, zc, zd, ze, zf, zg, lB, lC, lD, zh, zi, g7, zj, zk, zl int32
	var h, i, j, k, l, n, o, p, q, r, s, t, u, zm, zn, zo int32
	var zp, zq, zr, F, zs, zt, zu int32
	var zv, eH, lE, cd, zw, zx, bs, g8, lF, eI, g9, ce, bt, cf, an, zy int64
	var z, lG, zz, lH, eJ, eK, eL, v int64
	_, _, _, _ = pg, xL, zd, zf
	L = 0
	lI = m.G1
	if lI == 2 {
		goto N
	}
	c = l0
	N = l1
	V = l2
	E = l3
	bu = l4
	bv = l5
	eM = l6
	bw = L
	cg = L
	ha = L
	hb = L
	W = L
	ch = L
	O = L
	hc = L
	X = L
	eH = 0
O:
	ma = m.G1
	if ma == 2 {
		goto P
	}
	g = L
Q:
	mh = m.G1
	if mh == 0 {
		goto R
	}
	d = ha
	ci = hb
	aa = hc
S:
	mk = m.G1
	if mk == 0 {
		goto T
	}
	cj = cg
	ck = ci
	bx = ch
	cd = eH
U:
	mm = m.G1
	hh = 0
	if base.B2i32(mm == hh)|base.B2i32(g == hh) != 0 {
		goto V
	}
	by = bw
W:
	mp = m.G1
	if mp == 0 {
		goto X
	}
	cm = by
	hj = cj
	hk = ck
	a4 = bx
	bs = cd
Y:
	mq = m.G1
	if mq == 0 {
		goto Z
	}
	bz = hj
	eO = hk
aa:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
	a5 = cm
ac:
	mu = m.G1
	if mu == 0 {
		goto ad
	}
	cn = N
	eP = eO
ae:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	mx = m.G1
	if mx == 0 {
		goto b
	}
	eQ = cn
	eR = a5
	eS = bz
	hq = eP
	eT = a4
	g8 = bs
ah:
	my = m.G1
	if my != 0 {
		goto ai
	}
	eU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if eU != 0 {
		eX = eQ
		eY = V
		eZ = eR
		e0 = eS
		e1 = eU
		e2 = eT
		g9 = g8
		goto aj
	}
	hr = eU
	hs = V + 4
ak:
	eV = eQ
	ht = eR
	hu = hr
	hv = eT
	lF = g8
	hw = hs
al:
	mz = m.G1
	if mz == 0 {
		goto am
	}
	hx = V
	hy = ht
an:
	co = eV
	cp = hx
	bA = hy
	cq = hw
	cr = hu
	eW = hv
	eI = lF
ao:
	mB = m.G1
	if mB == 0 {
		goto ap
	}
	eX = co
	eY = cp
	eZ = bA
	e0 = cq
	e1 = cr
	e2 = eW
	g9 = eI
aj:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 3) != 0 {
		goto aq
	}
ar:
	mE = m.G1
	if mE == 0 {
		goto b
	}
	hz = eX
	bB = eY
	aE = eZ
	a6 = e0
	bC = e1
	hA = e2
	ce = g9
as:
	mF = m.G1
	if mF == 0 {
		goto at
	}
	e3 = hz
	e4 = hA
au:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(g == 4) != 0 {
		goto av
	}
aw:
	mJ = m.G1
	if mJ == 0 {
		goto b
	}
	cs = e3
	I = bB
	ct = aE
	bE = a6
	aF = bC
	ab = e4
	bt = ce
f:
	mK = m.G1
	if mK == 0 {
		goto ax
	}
	cu = cs
	a7 = ct
ay:
	mL = m.G1
	if mL == 0 {
		goto az
	}
	aG = cu
	a8 = bE
	cf = bt
aA:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(g == 5) != 0 {
		goto aB
	}
	Q = aF
aC:
	mQ = m.G1
	if mQ == 0 {
		goto aD
	}
	hR = aG
	hS = a7
	hT = a8
	hU = W
	hV = O
aE:
	cx = hR
	R = hS
	bG = hT
	a9 = Q
	ao = hU
	ap = hV
	an = cf
g:
	mU = m.G1
	if mU == 0 {
		goto aF
	}
	bH = cx
aG:
	mW = m.G1
	if bH != 0 {
		goto aH
	}
	hW = 1
aI:
	if hW != 0 {
		goto aJ
	}
	hY = bH
aK:
	m0 = m.G1
	if m0 == 0 {
		goto aL
	}
	cy = hY
	C = bG
aM:
	m2 = m.G1
	if m2 == 0 {
		goto aN
	}
	bI = cy
	af = a9
	aq = X
aO:
	m7 = m.G1
	if bI != 0 {
		goto aP
	}
	h1 = 1
aQ:
	if h1 != 0 {
		goto aR
	}
	e7 = ap
aS:
	nc = m.G1
	if nc == 0 {
		goto aT
	}
	bJ = bI
	cA = ao
aU:
	nd = m.G1
	if nd == 0 {
		goto aV
	}
	h6 = bJ
	h7 = cA
aW:
	ba = h6
	bb = h7
	h8 = e7
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = m.G1
	if ne == 0 {
		goto aY
	}
	cB = h8
aZ:
	ni = m.G1
	if ni == 0 {
		goto a0
	}
	cC = cB
a1:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cD = cC
a3:
	nm = m.G1
	if cD != 0 {
		goto a4
	}
	h9 = 1
a5:
	if h9 == 0 {
		aD = c
		ee = ba
		ef = I
		eg = E
		cb = R
		eh = C
		bq = d
		ei = af
		ej = bb
		ek = ab
		cc = cD
		el = aq
		eJ = an
		goto x
	}
	ia = cD
a6:
	nn = m.G1
	if nn == 0 {
		goto a7
	}
	id = ba
	ie = bb
	ig = ia
a8:
	ih = id
	e8 = ie
	e9 = ig
a9:
	no = m.G1
	if no == 0 {
		goto ba
	}
	ik = ih
bb:
	fa = ik
	fb = af
	fc = e8
	fd = e9
	fe = aq
y:
	ns = m.G1
	if ns == 0 {
		goto bc
	}
	il = fa
bd:
	im = il
	G = I
	w = R
	cF = C
	in = fb
	io = fc
	e = ab
	x = fd
	y = fe
	z = an
be:
	nu = m.G1
	if nu == 0 {
		goto bf
	}
	bK = im
	cG = in
	bL = io
bg:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(g == 9) != 0 {
		goto bh
	}
	cH = cG
bi:
	nA = m.G1
	if nA == 0 {
		goto bj
	}
	cI = bK
	bc = E
	ag = cF
	B = cH
	A = bL
bk:
	nF = m.G1
	if nF == 0 {
		goto bl
	}
	cJ = cI
bm:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(g == 10) != 0 {
		goto bn
	}
	cK = cJ
bo:
	nJ = m.G1
	if cK != 0 {
		goto bp
	}
	iw = 1
bq:
	if iw == 0 {
		ae = c
		av = cK
		aw = G
		ax = bc
		ay = w
		az = ag
		aA = d
		aB = B
		aC = A
		goto c
	}
	cL = cK
z:
	nK = m.G1
	if nK == 0 {
		goto br
	}
	cM = cL
	cN = bc
bs:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(g == 11) != 0 {
		goto bt
	}
	cO = cM
bu:
	nP = m.G1
	if cO != 0 {
		goto bv
	}
	iz = 1
bw:
	if iz == 0 {
		ae = c
		av = cO
		aw = G
		ax = cN
		ay = w
		az = ag
		aA = d
		aB = B
		aC = A
		goto c
	}
	cP = cO
	bM = cN
h:
	nQ = m.G1
	if nQ == 0 {
		goto bx
	}
	cQ = cP
by:
	nS = m.G1
	if nS == 0 {
		goto bz
	}
	cR = cQ
	ah = bM
	ai = ag
bA:
	nU = m.G1
	if nU == 0 {
		goto bB
	}
	bN = cR
bC:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(g == 12) != 0 {
		goto bD
	}
bE:
	nY = m.G1
	if nY == 0 {
		ae = c
		av = bN
		aw = G
		ax = ah
		ay = w
		az = ai
		aA = d
		aB = B
		aC = A
		goto c
	}
	bO = bN
bF:
	nZ = m.G1
	if nZ == 0 {
		goto bG
	}
	cV = bO
bH:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 13) != 0 {
		goto bI
	}
bJ:
	oe = m.G1
	if oe == 0 {
		ae = c
		av = cV
		aw = G
		ax = ah
		ay = w
		az = ai
		aA = d
		aB = B
		aC = A
		goto c
	}
	cW = cV
	bQ = ah
	ac = ai
A:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(g == 14) != 0 {
		goto bK
	}
	J = cW
bL:
	oi = m.G1
	if oi == 0 {
		goto bM
	}
	bR = G
	ar = bQ
bN:
	oo = m.G1
	if bR != 0 {
		goto bO
	}
	i5 = 1
bP:
	if i5 == 0 {
		gS = c
		bo = J
		gT = bR
		gU = ar
		gV = w
		gW = ac
		ca = d
		gX = B
		gY = A
		goto B
	}
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(g == 15) != 0 {
		goto bQ
	}
	f = w
bR:
	oW = m.G1
	if oW == 0 {
		goto bS
	}
	cY = bR
bT:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 16) != 0 {
		goto bU
	}
bV:
	pw = m.G1
	px = m.G1
	if px != 0 {
		goto bW
	}
	bS = base.B2i32(bv == 0)
bX:
	if bS != 0 {
		goto bY
	}
	jr = 1
bZ:
	if jr != 0 {
		goto b0
	}
	jz = bS
b1:
	p7 = m.G1
	if p7 == 0 {
		goto b2
	}
	H = jz
	aj = cY
	K = ac
b3:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(g == 18) != 0 {
		goto b4
	}
	jK = ar
b5:
	qK = m.G1
	if qK == 0 {
		goto b6
	}
	fN = jK
	bV = A
b7:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(g == 19) != 0 {
		goto b8
	}
	S = B
b9:
	rs = m.G1
	if rs == 0 {
		goto ca
	}
	dd = fN
cb:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(g == 20) != 0 {
		goto cc
	}
	j1 = dd
cd:
	r5 = m.G1
	if r5 == 0 {
		goto ce
	}
	di = j1
cf:
	r7 = m.G1
	if base.B2i32(r7 == 0)|base.B2i32(g == 21) != 0 {
		goto cg
	}
	ad = di
ch:
	sJ = m.G1
	sK = m.G1
	if sK != 0 {
		goto ci
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	sL = *(*int32)(unsafe.Add(a, uint32(f)))
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(sL)+83)))
	if sM == 0 {
		goto cj
	}
	f4 = 18698632
ck:
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = j8
	ak = f4
	al = j8
	j9 = base.B2i32(bu|bv == 0)
cl:
	if j9 != 0 {
		goto cm
	}
	ka = 1
cn:
	if ka != 0 {
		goto co
	}
	dr = aj
cp:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(g == 23) != 0 {
		goto cq
	}
	gg = dr
cr:
	t2 = m.G1
	if t2 == 0 {
		goto cs
	}
ct:
	aV = gg
cu:
	t3 = m.G1
	if base.B2i32(t3 == 0)|base.B2i32(g == 24) != 0 {
		goto cv
	}
cw:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(g == 25) != 0 {
		goto cx
	}
	gB = c
cy:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(g == 26) != 0 {
		goto cz
	}
	gC = gB
cA:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(g == 27) != 0 {
		goto cB
	}
	kU = gC
cC:
	wP = m.G1
	if wP == 0 {
		goto cD
	}
	gK = kU
	gL = H
cE:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(g == 28) != 0 {
		goto cF
	}
	k7 = gK
cG:
	xq = m.G1
	if xq == 0 {
		goto b
	}
	gS = k7
	bo = gL
	gT = aV
	gU = ad
	gV = f
	gW = K
	ca = ak
	gX = S
	gY = al
B:
	xr = m.G1
	if xr == 0 {
		goto cH
	}
	bp = gS
	dW = bo
	dX = gT
	dY = gU
	dZ = gV
	d0 = gW
	d1 = ca
	d2 = gX
	d3 = gY
cI:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(g == 29) != 0 {
		goto cJ
	}
cK:
	xY = m.G1
	if base.B2i32(xY == 0)|base.B2i32(g == 30) != 0 {
		goto cL
	}
cM:
	ae = bp
	av = dW
	aw = dX
	ax = dY
	ay = dZ
	az = d0
	aA = d1
	aB = d2
	aC = d3
c:
	yP = m.G1
	if yP == 0 {
		goto cN
	}
	aD = ae
	ee = av
	ef = aw
	eg = ax
	cb = ay
	eh = az
	bq = aA
	ei = aB
	ej = aC
	ek = e
	cc = x
	el = y
	eJ = z
x:
	yS = m.G1
	if yS == 0 {
		goto cO
	}
	lx = aD
cP:
	ly = lx
	em = ee
	en = ef
	eo = eg
	U = cb
	ep = eh
	P = bq
	eq = ei
	er = ej
	es = ek
	et = cc
	eu = el
	eK = eJ
cQ:
	yW = m.G1
	if yW == 0 {
		goto cR
	}
	g4 = ly
cS:
	y2 = m.G1
	if base.B2i32(y2 == 0)|base.B2i32(g == 31) != 0 {
		goto cT
	}
cU:
	y4 = m.G1
	if y4 == 0 {
		goto b
	}
	g5 = g4
	ev = em
	ew = en
	ex = eo
	br = U
	ey = ep
	ez = P
	eA = eq
	eB = er
	eC = es
	eD = et
	eE = eu
	eL = eK
C:
	y5 = m.G1
	if y5 == 0 {
		goto cV
	}
	eF = g5
cW:
	y7 = m.G1
	if y7 == 0 {
		goto cX
	}
	eG = eF
cY:
	y9 = m.G1
	if base.B2i32(y9 == 0)|base.B2i32(g == 32) != 0 {
		goto cZ
	}
	g6 = eG
c0:
	zc = m.G1
	if zc == 0 {
		goto c1
	}
	lC = g6
c2:
	lD = lC
c3:
	zh = m.G1
	if zh == 0 {
		goto c4
	}
	g7 = lD
c5:
	zj = m.G1
	if base.B2i32(zj == 0)|base.B2i32(g == 33) != 0 {
		goto c6
	}
b:
	zl = m.G1
	if zl == 0 {
		goto c7
	}
c8:
	m.StepsLeft = b
	return
N:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 72
	lM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(D)))
	lO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	lT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	lU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	lV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	lX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	lY = *(*int32)(unsafe.Add(a, uint32(D)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(D)+52))
	l7 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	zv = *(*int64)(unsafe.Add(a, uint32(D)+60))
	l8 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = lN
	N = l9
	V = lO
	E = lP
	bu = lQ
	bv = lR
	eM = lS
	bw = lT
	cg = lU
	ha = lV
	hb = lW
	W = lX
	ch = lY
	O = lZ
	hc = l7
	X = l8
	eH = zv
	goto O
a:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = u
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = eM
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(F)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = t
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 72
	m.StepsLeft = b
	return
P:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	g = mg
	goto Q
R:
	mi = m.G0
	hd = mi - 48
	m.G0 = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(he)+201)))
	d = he
	ci = base.B2i32(mj == 0)
	aa = hd
	goto S
T:
	if ci != 0 {
		cm = bw
		hj = cg
		hk = ci
		a4 = ch
		bs = eH
		goto Y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+196))
	hg = base.B2i32(hf != 1)
	if hf != 1 {
		eQ = N
		eR = bw
		eS = cg
		hq = hg
		eT = ch
		g8 = eH
		goto ah
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	ml = base.B2i32(eN == 1)
	if eN == 1 {
		goto c9
	}
	lE = 14
da:
	cj = ml
	ck = hg
	bx = eN
	cd = lE
	goto U
c9:
	lE = 19
	goto da
V:
	m.StepsLeft = b - 1
	mn = Fn1683(m, d, cd)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = c
		i = N
		j = V
		k = E
		l = bw
		n = cj
		o = d
		p = ck
		q = W
		r = bx
		s = O
		t = X
		v = cd
		u = 0
		goto a
	}
	by = mn
	goto W
X:
	if by == 0 {
		goto db
	}
	if cj != 0 {
		goto dc
	}
	cl = 14
dd:
	if cl != 0 {
		goto de
	}
df:
	zx = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zx
	im = N
	G = N
	w = by
	cF = cl
	in = ck
	io = W
	e = bx
	x = O
	y = X
	z = cd
	goto be
db:
	zw = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zw
	goto b
dc:
	cl = 19
	goto dd
de:
	if bx == 1 {
		goto dg
	}
	hi = 16826091
dh:
	base.MemoryCopy(m, by, hi, cl)
	goto df
dg:
	hi = 16826072
	goto dh
Z:
	hl = V + 4
	hm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hn = base.B2i32(hm == 0)
	if hm == 0 {
		eV = N
		ht = cm
		hu = hn
		hv = a4
		lF = bs
		hw = hl
		goto al
	}
	bz = hl
	eO = hn
	goto aa
ab:
	m.StepsLeft = b - 1
	ms = Fn2292(m, d, N)
	a = m.M
	b = m.StepsLeft
	ho = 1
	mt = m.G1
	if mt == ho {
		h = c
		i = N
		j = V
		k = E
		l = cm
		n = bz
		o = d
		p = eO
		q = W
		r = a4
		s = O
		t = X
		v = bs
		u = ho
		goto a
	}
	a5 = ms
	goto ac
ad:
	hp = base.B2i32(0 <= a5)
	if 0 <= a5 {
		co = N
		cp = V
		bA = a5
		cq = bz
		cr = hp
		eW = a4
		eI = bs
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = N
	cn = aa + 32
	eP = hp
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1724(m, c, 16917274, cn)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		h = c
		i = cn
		j = V
		k = E
		l = a5
		n = bz
		o = d
		p = eP
		q = W
		r = a4
		s = O
		t = X
		v = bs
		u = 2
		goto a
	}
	goto ag
ai:
	hr = hq
	hs = eS
	goto ak
am:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	hx = eV
	hy = mA
	goto an
ap:
	if E != 0 {
		hz = co
		bB = cp
		aE = bA
		a6 = cq
		bC = cr
		hA = eW
		ce = eI
		goto as
	}
	cs = co
	I = cp
	ct = bA
	bE = cq
	aF = cr
	ab = bA
	bt = eI
	goto f
aq:
	m.StepsLeft = b - 1
	Fn1724(m, c, 16873373, 0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		h = c
		i = eX
		j = eY
		k = E
		l = eZ
		n = e0
		o = d
		p = e1
		q = W
		r = e2
		s = O
		t = X
		v = g9
		u = 3
		goto a
	}
	goto ar
at:
	bD = 1
	mG = base.B2i32(aE == bD)
	if aE == bD {
		cs = mG
		I = bB
		ct = aE
		bE = a6
		aF = bC
		ab = bD
		bt = ce
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	hC = base.B2i32(hB == 0)
	if hB == 0 {
		cs = hC
		I = bB
		ct = aE
		bE = a6
		aF = bC
		ab = bD
		bt = ce
		goto f
	}
	e3 = hC
	e4 = bD
	goto au
av:
	m.StepsLeft = b - 1
	Fn1724(m, c, 16901453, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		h = c
		i = e3
		j = bB
		k = E
		l = aE
		n = a6
		o = d
		p = bC
		q = W
		r = e4
		s = O
		t = X
		v = ce
		u = 4
		goto a
	}
	goto aw
ax:
	hD = 0
	cu = base.B2i32(I == hD)
	a7 = hD
	goto ay
az:
	if cu != 0 {
		cx = cu
		R = a7
		bG = bE
		a9 = aF
		ao = W
		ap = O
		an = bt
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	mM = base.B2i32(cv == 0)
	if cv == 0 {
		cx = mM
		R = a7
		bG = cv
		a9 = aF
		ao = W
		ap = O
		an = bt
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aG = hE
	a8 = cv
	cf = base.I64_extend_i32_u(hE) + 1
	goto aA
aB:
	m.StepsLeft = b - 1
	mO = Fn1683(m, d, cf)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		h = c
		i = aG
		j = I
		k = E
		l = a7
		n = a8
		o = d
		p = aF
		q = W
		r = ab
		s = O
		t = X
		v = cf
		u = 5
		goto a
	}
	Q = mO
	goto aC
aD:
	hF = base.B2i32(Q == 0)
	if Q == 0 {
		cx = aG
		R = a7
		bG = a8
		a9 = Q
		ao = hF
		ap = O
		an = cf
		goto g
	}
	if aG != 0 {
		goto di
	}
dj:
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+Q))) = uint8(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	mR = int32(*(*int8)(unsafe.Add(a, uint32(e6)+uint32(_consts[30]))))
	hG = base.B2i32(e5 <= mR)
	if hG == e5 {
		goto dk
	}
	hN = hG
	hO = a8
	hP = hF
	hQ = O
dl:
	hR = hN
	hS = Q
	hT = hO
	hU = hP
	hV = hQ
	goto aE
di:
	base.MemoryCopy(m, Q, a8, aG)
	goto dj
dk:
	if e6 == 91 {
		goto dm
	}
	aH = e6
dn:
	bF = Q
	cw = 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(cw+Q))))
	if hH == aH {
		goto dp
	}
	hK = cw
	hL = hH
dq:
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(hL)
	hM = 1
	bF = bF + hM
	cw = hK + hM
	goto do
dm:
	aH = 93
	goto dn
dr:
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(mT)
	hN = bF
	hO = aH
	hP = aH
	hQ = mS
	goto dl
dp:
	hI = cw + 1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+hI))))
	mS = base.B2i32(aH != hJ)
	if aH != hJ {
		goto dr
	}
	hK = hI
	hL = aH
	goto dq
aF:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	bH = base.B2i32(uint32(mV) < 2)
	goto aG
aH:
	hW = mW
	goto aI
aJ:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(g == 6) != 0 {
		goto ds
	}
	hX = bH
dt:
	hY = hX
	goto aK
ds:
	m.StepsLeft = b - 1
	mY = Fn2249(m, c, R, I)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		h = c
		i = bH
		j = I
		k = E
		l = R
		n = bG
		o = d
		p = a9
		q = ao
		r = ab
		s = ap
		t = X
		v = an
		u = 6
		goto a
	}
	hX = mY
	goto dt
aL:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+201)))
	cy = m1
	C = hZ
	goto aM
aN:
	if cy != 0 {
		fa = cy
		fb = a9
		fc = ao
		fd = ap
		fe = X
		goto y
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+77)))
	*(*uint8)(unsafe.Add(a, uint32(C)+80)) = uint8(m4)
	m5 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+78)))
	bI = m6 & 1
	af = c + 4
	aq = m5
	goto aO
aP:
	h1 = m7
	goto aQ
aR:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 7) != 0 {
		goto du
	}
	cz = ap
dv:
	nb = m.G1
	if cz != 0 {
		goto dw
	}
	h3 = 1
dx:
	if h3 == 0 {
		aD = c
		ee = bI
		ef = I
		eg = E
		cb = R
		eh = C
		bq = d
		ei = af
		ej = ao
		ek = ab
		cc = cz
		el = aq
		eJ = an
		goto x
	}
	e7 = cz
	goto aS
du:
	h2 = 0
	m.StepsLeft = b - 1
	m9 = Fn1850(m, C, h2, af, h2)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		h = c
		i = bI
		j = I
		k = E
		l = R
		n = C
		o = d
		p = af
		q = ao
		r = ab
		s = ap
		t = aq
		v = an
		u = 7
		goto a
	}
	cz = m9
	goto dv
dw:
	h3 = nb
	goto dx
aT:
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bJ = h4
	cA = base.B2i32(h4 < 2)
	goto aU
aV:
	if cA != 0 {
		ih = bJ
		e8 = cA
		e9 = e7
		goto a9
	}
	h5 = 4
	h6 = bJ<<(uint(h5)%32) - h5
	h7 = bJ + 1
	goto aW
aY:
	nf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(nf+ba)))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+78)))
	cB = nh & 1
	goto aZ
a0:
	if cB != 0 {
		ia = cB
		goto a6
	}
	cC = bb - 2
	goto a1
a2:
	m.StepsLeft = b - 1
	nk = Fn1850(m, C, cC, af, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		h = c
		i = ba
		j = I
		k = E
		l = R
		n = C
		o = d
		p = af
		q = bb
		r = ab
		s = cC
		t = aq
		v = an
		u = 8
		goto a
	}
	cD = nk
	goto a3
a4:
	h9 = nm
	goto a5
a7:
	ib = ba - 16
	cE = bb - 1
	ic = base.B2i32(2 < uint32(cE))
	if 2 < uint32(cE) {
		ba = ib
		bb = cE
		h8 = ic
		goto aX
	}
	id = ib
	ie = cE
	ig = ic
	goto a8
ba:
	if aq&1 == 0 {
		goto dy
	}
dz:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(C)+91)))
	nq = base.B2i32(ii == 0)
	if ii == 0 {
		fa = nq
		fb = af
		fc = e8
		fd = e9
		fe = aq
		goto y
	}
	nr = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ij = nr | 16
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ij
	ik = ij
	goto bb
dy:
	np = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = np & -2
	goto dz
bc:
	zy = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = zy
	nt = base.B2i32(R == 0)
	if R == 0 {
		goto b
	}
	il = nt
	goto bd
bf:
	if bu != 0 {
		goto dA
	}
	ip = 16881026
dB:
	iq = e << 4
	nv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(iq+nv)))
	bK = iq
	cG = nw
	bL = ip
	goto bg
dA:
	ip = 16783891
	goto dB
bh:
	m.StepsLeft = b - 1
	ny = Fn2293(m, c, w, bL, w, cG)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		h = c
		i = bK
		j = G
		k = E
		l = w
		n = cF
		o = d
		p = cG
		q = bL
		r = e
		s = x
		t = y
		v = z
		u = 9
		goto a
	}
	cH = ny
	goto bi
bj:
	if cH != 0 {
		ae = c
		av = bK
		aw = G
		ax = E
		ay = w
		az = cF
		aA = d
		aB = cH
		aC = bL
		goto c
	}
	ff = 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	nB = base.B2i32(ir == ff)
	if ir == ff {
		goto dC
	}
	is = E
dD:
	nC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+bK)))
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	nE = *(*int32)(unsafe.Add(a, uint32(it)+388))
	cI = it
	bc = base.B2i32(nE == 0)
	ag = is
	B = nB
	A = nD
	goto bk
dC:
	is = ff
	goto dD
bl:
	if bc != 0 {
		cL = cI
		goto z
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+201)))
	if iu != 0 {
		cL = iu
		goto z
	}
	if ag == 1 {
		goto dE
	}
	iv = 16826091
dF:
	cJ = iv
	goto bm
dE:
	iv = 16826072
	goto dF
bn:
	m.StepsLeft = b - 1
	nH = Fn2291(m, c, 18, cJ, 0, A)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		h = c
		i = cJ
		j = G
		k = bc
		l = w
		n = ag
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 10
		goto a
	}
	cK = nH
	goto bo
bp:
	iw = nJ
	goto bq
br:
	if bv != 0 {
		cP = cL
		bM = bc
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(fg)+388))
	fh = base.B2i32(ix == 0)
	if ix == 0 {
		cP = fg
		bM = fh
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+201)))
	if iy != 0 {
		cP = iy
		bM = fh
		goto h
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(ag+bu<<1)+uint32(_consts[31]))))
	cM = nL
	cN = fh
	goto bs
bt:
	m.StepsLeft = b - 1
	nN = Fn2291(m, c, cM, w, 0, A)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		h = c
		i = cM
		j = G
		k = cN
		l = w
		n = ag
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 11
		goto a
	}
	cO = nN
	goto bu
bv:
	iz = nP
	goto bw
bx:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	cQ = nR
	goto by
bz:
	if cQ != 0 {
		cW = cQ
		bQ = bM
		ac = ag
		goto A
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(nT+e<<4)))
	m.StepsLeft = b - 1
	iB = Fn1851(m, d, w, iA)
	a = m.M
	b = m.StepsLeft
	cR = iA
	ah = base.B2i32(iB == 0)
	ai = iB
	goto bA
bB:
	if ah != 0 {
		bO = cR
		goto bF
	}
	if eM != 0 {
		bp = c
		dW = cR
		dX = G
		dY = ah
		dZ = w
		d0 = ai
		d1 = d
		d2 = B
		d3 = A
		goto cI
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+43)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = G
	if nV == 2 {
		goto dG
	}
	iC = 16881026
dH:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = iC
	bN = aa + 16
	goto bC
dG:
	iC = 16783891
	goto dH
bD:
	m.StepsLeft = b - 1
	Fn1724(m, c, 16800059, bN)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		h = c
		i = bN
		j = G
		k = ah
		l = w
		n = ai
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 12
		goto a
	}
	goto bE
bG:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if iD < iE {
		goto dI
	}
dJ:
	fs = 0
dK:
	i2 = base.B2i32(fs == 0)
	if fs == 0 {
		cW = i2
		bQ = ah
		ac = ai
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	cV = i2
	goto bH
dI:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = iD
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = base.B2i32(uint32(bP) < 2)
	iG = n0 + (bP^iF)<<4
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	if bO == 0 {
		goto i
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	fi = n1
	fj = bO
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if fk == iH {
		goto dN
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[29]))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+uint32(_consts[29]))))
	if n2 != n3 {
		goto dO
	}
dP:
	iI = 1
	fi = fi + iI
	fj = fj + iI
	goto dM
j:
	i1 = bP + 1
	if i1 != iE {
		bP = i1
		goto dL
	}
	goto dJ
i:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if iK == 0 {
		goto dQ
	}
	iL = iK
	fm = w + 1
	iM = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = (iM + iL&223) * -1640531535
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if iO != 0 {
		iL = iO
		fm = fm + 1
		iM = iN
		goto dR
	}
	fn = iN
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+36))
	if iP != 0 {
		goto dT
	}
	iR = cS + 28
	iS = cS + 32
dU:
	iT = 18698612
	iU = *(*int32)(unsafe.Add(a, uint32(iR)))
	if iU == 0 {
		fr = iT
		goto k
	}
	iV = iS
	iW = iU
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(iV)))
	n8 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	if fn != n8 {
		goto D
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fo = n9
	fp = w
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if fq == iX {
		goto dX
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[29]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[29]))))
	if oa != ob {
		goto D
	}
dY:
	iY = 1
	fo = fo + iY
	fp = fp + iY
	goto dW
dO:
	if iF != bP {
		goto j
	}
	cT = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[32]))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cT+bO))))
	if fl == iJ {
		goto d0
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[29]))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[29]))))
	if n4 != n5 {
		goto j
	}
d1:
	cT = cT + 1
	goto dZ
dN:
	if fk != 0 {
		goto dP
	}
	goto i
d0:
	if fl != 0 {
		goto d1
	}
	goto i
dQ:
	fn = 0
	goto dS
dT:
	n6 = *(*int32)(unsafe.Add(a, uint32(cS)+24))
	n7 = base.I32_rem_u_s(fn, n6)
	iQ = iP + n7<<3
	iR = iQ
	iS = iQ + 4
	goto dU
k:
	i0 = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	if i0 != 0 {
		fs = i0
		goto dK
	}
	goto j
d2:
	fr = iT
	goto k
D:
	iZ = iW - 1
	if iZ != 0 {
		iV = cU
		iW = iZ
		goto dV
	}
	goto d2
dX:
	if fq != 0 {
		goto dY
	}
	fr = cU
	goto k
bI:
	m.StepsLeft = b - 1
	Fn1724(m, c, 16814759, aa)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		h = c
		i = cV
		j = G
		k = ah
		l = w
		n = ai
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 13
		goto a
	}
	goto bJ
bK:
	m.StepsLeft = b - 1
	og = Fn1683(m, d, 80)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		h = c
		i = cW
		j = G
		k = bQ
		l = w
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 14
		goto a
	}
	J = og
	goto bL
bM:
	if J != 0 {
		i3 = 4
		base.MemoryFill(m, J+i3, int32(0), int32(76))
		ok = 65535
		*(*uint16)(unsafe.Add(a, uint32(J)+32)) = uint16(ok)
		*(*int32)(unsafe.Add(a, uint32(J))) = w
		ol = 200
		*(*uint16)(unsafe.Add(a, uint32(J)+38)) = uint16(ol)
		*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+268)) = J
		i4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		om = *(*int32)(unsafe.Add(a, uint32(i4+e<<(uint(i3)%32))+12))
		*(*int32)(unsafe.Add(a, uint32(J)+60)) = om
		on = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
		bR = on
		ar = i4
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	oj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = oj + 1
	ae = c
	av = J
	aw = G
	ax = bQ
	ay = w
	az = ac
	aA = d
	aB = B
	aC = A
	goto c
bO:
	i5 = oo
	goto bP
bQ:
	i6 = 0
	oq = m.G1
	if oq == 2 {
		goto d3
	}
	aI = c
	i8 = i6
d4:
	ox = m.G1
	if ox == 2 {
		goto d5
	}
	i9 = i6
d6:
	oE = m.G1
	if oE == 0 {
		goto d7
	}
	cX = i8
d8:
	oG = m.G1
	if oG == 0 {
		goto d9
	}
	ft = cX
ea:
	oI = m.G1
	jd = 0
	if base.B2i32(oI == jd)|base.B2i32(i9 == jd) != 0 {
		goto eb
	}
	je = ft
ec:
	jf = je
ed:
	oL = m.G1
	if oL == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	oV = m.G1
	if oV == 1 {
		h = c
		i = J
		j = bR
		k = ar
		l = w
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 15
		goto a
	}
	f = jh
	goto bR
d3:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 8
	ou = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(i7)))
	ow = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	aI = ov
	i8 = ow
	goto d4
ef:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = 0
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = aI
	*(*int32)(unsafe.Add(a, uint32(jg)+4)) = ft
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 8
	jh = 0
	goto E
d5:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	i9 = oD
	goto d6
d7:
	oF = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cX = oF
	goto d8
d9:
	if cX != 0 {
		jf = cX
		goto ed
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if ja == 0 {
		goto eg
	}
	jc = ja
eh:
	ft = jc
	goto ea
eg:
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+27)))
	jb = oH | 128
	*(*uint16)(unsafe.Add(a, uint32(aI)+27)) = uint16(jb)
	jc = jb
	goto eh
eb:
	m.StepsLeft = b - 1
	oJ = Fn1844(m, aI)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		goto ef
	}
	je = oJ
	goto ec
ee:
	jh = jf
	goto E
bS:
	ji = base.B2i32(f == 0)
	if f == 0 {
		gS = c
		bo = J
		gT = ji
		gU = ar
		gV = f
		gW = ac
		ca = d
		gX = B
		gY = A
		goto B
	}
	cY = ji
	goto bT
bU:
	cZ = 0
	oY = m.G1
	if oY == 2 {
		goto ei
	}
	c0 = c
	fv = 1
	jj = cZ
ej:
	o6 = m.G1
	if o6 == 2 {
		goto ek
	}
	jk = cZ
el:
	pd = m.G1
	if pd == 0 {
		goto em
	}
	as = c0
	c1 = jj
	jo = cZ
	jp = cZ
en:
	pe = m.G1
	if pe == 0 {
		goto eo
	}
ep:
	pf = m.G1
	jq = 0
	if base.B2i32(pf == jq)|base.B2i32(jk == jq) != 0 {
		goto eq
	}
l:
	pi = m.G1
	if pi == 0 {
		goto er
	}
F:
	pv = m.G1
	if pv == 1 {
		h = c
		i = J
		j = cY
		k = ar
		l = f
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 16
		goto a
	}
	goto bV
ei:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 12
	o2 = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(o2)))
	o3 = *(*int32)(unsafe.Add(a, uint32(fu)))
	o4 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	c0 = o3
	fv = o4
	jj = o5
	goto ej
es:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = as
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = c1
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 12
	goto F
ek:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	jk = pc
	goto el
em:
	jl = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	if jl != 0 {
		goto et
	}
	fw = c0
eu:
	jm = *(*int32)(unsafe.Add(a, uint32(fw)+92))
	jn = int32(1) << (uint(e) % 32)
	as = fw
	c1 = jn
	jo = jm
	jp = jm & jn
	goto en
et:
	fw = jl
	goto eu
eo:
	if jp != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(as)+92)) = c1 | jo
	if e != 1 {
		goto l
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	pg = Fn1741(m, as)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		goto es
	}
	goto l
er:
	pj = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = c1 | pj
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+20)))
	pl = pk | fv
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(pl)
	goto F
bW:
	bS = J
	goto bX
bY:
	jr = pw
	goto bZ
b0:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(g == 17) != 0 {
		goto ev
	}
	jy = bS
ew:
	jz = jy
	goto b1
ev:
	js = 0
	pz = m.G1
	if pz == 2 {
		goto ex
	}
	aJ = f
	c2 = 174
	fz = js
ey:
	pH = m.G1
	if pH == 2 {
		goto ez
	}
	jt = js
eA:
	pO = m.G1
	pP = m.G1
	if pP != 0 {
		goto eB
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	pQ = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	bT = ju
	jv = base.B2i32(ju < pQ)
eC:
	if jv != 0 {
		goto eD
	}
	jw = 1
eE:
	if jw != 0 {
		goto eF
	}
	fB = aJ
eG:
	pV = m.G1
	if pV == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p6 = m.G1
	if p6 == 1 {
		h = c
		i = bS
		j = cY
		k = ar
		l = f
		n = ac
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 17
		goto a
	}
	jy = fD
	goto ew
ex:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 12
	pD = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(fy)))
	pF = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	aJ = pE
	c2 = pF
	fz = pG
	goto ey
eI:
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = c3
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 4
	p2 = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = aJ
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = bT
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 12
	fD = 0
	goto m
ez:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	jt = pN
	goto eA
eB:
	bT = fz
	jv = fz
	goto eC
eD:
	jw = pO
	goto eE
eF:
	pR = m.G1
	jx = 0
	if base.B2i32(pR == jx)|base.B2i32(jt == jx) != 0 {
		goto eJ
	}
	fA = aJ
eK:
	pU = m.G1
	if pU == 0 {
		goto eL
	}
	fB = fA
	goto eG
eJ:
	c3 = 0
	m.StepsLeft = b - 1
	pS = Fn1857(m, aJ, c2, c3, c3, c3)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		goto eI
	}
	fA = pS
	goto eK
eL:
	fD = fA
	goto m
eH:
	*(*int32)(unsafe.Add(a, uint32(fB)+108)) = bT + 1
	pW = *(*int32)(unsafe.Add(a, uint32(fB)+104))
	c4 = pW + bT*20
	lG = 0
	*(*int64)(unsafe.Add(a, uint32(c4)+1)) = lG
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c2)
	*(*int64)(unsafe.Add(a, uint32(c4)+9)) = lG
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = 0
	fD = bT
	goto m
b2:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jA = fE + 2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jA
	jB = fE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = jB
	jC = fE + 3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	H = jC
	aj = jA
	K = jB
	goto b3
b4:
	jD = 2
	jE = 0
	p9 = m.G1
	if p9 == jD {
		goto eM
	}
	aK = f
	c5 = 100
	c6 = e
	c7 = H
	c8 = jD
	fF = jE
eN:
	qk = m.G1
	if qk == 2 {
		goto eO
	}
	jF = jE
eP:
	qr = m.G1
	qs = m.G1
	if qs != 0 {
		goto eQ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+108))
	qt = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	bU = jG
	jH = base.B2i32(jG < qt)
eR:
	if jH != 0 {
		goto eS
	}
	jI = 1
eT:
	if jI != 0 {
		goto eU
	}
	fH = aK
eV:
	qy = m.G1
	if qy == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	qJ = m.G1
	if qJ == 1 {
		h = c
		i = H
		j = aj
		k = ar
		l = f
		n = K
		o = d
		p = B
		q = A
		r = e
		s = x
		t = y
		v = z
		u = 18
		goto a
	}
	jK = fJ
	goto b5
eM:
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc - 24
	qd = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(bd)))
	qf = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	qh = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	qi = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	qj = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	aK = qe
	c5 = qf
	c6 = qg
	c7 = qh
	c8 = qi
	fF = qj
	goto eN
eX:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = 0
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aK
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = bU
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 24
	fJ = 0
	goto n
eO:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	jF = qq
	goto eP
eQ:
	bU = fF
	jH = fF
	goto eR
eS:
	jI = qr
	goto eT
eU:
	qu = m.G1
	jJ = 0
	if base.B2i32(qu == jJ)|base.B2i32(jF == jJ) != 0 {
		goto eY
	}
	fG = aK
eZ:
	qx = m.G1
	if qx == 0 {
		goto e0
	}
	fH = fG
	goto eV
eY:
	m.StepsLeft = b - 1
	qv = Fn1857(m, aK, c5, c6, c7, c8)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		goto eX
	}
	fG = qv
	goto eZ
e0:
	fJ = fG
	goto n
eW:
	*(*int32)(unsafe.Add(a, uint32(fH)+108)) = bU + 1
	qz = *(*int32)(unsafe.Add(a, uint32(fH)+104))
	aL = qz + bU*20
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = fI
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c6
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(fI)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(aL)+1)) = uint8(fI)
	fJ = bU
	goto n
b6:
	fK = 1
	fL = fK << (uint(e) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(fL) | int64(qL))
	qM = base.B2i32(e == fK)
	if e == fK {
		fM = qM
		goto G
	}
	qN = *(*int32)(unsafe.Add(a, uint32(f)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+16))
	qP = *(*int32)(unsafe.Add(a, uint32(qO+e<<4)+4))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(qP)+9)))
	qQ = base.B2i32(jL == 0)
	if jL == 0 {
		fM = qQ
		goto G
	}
	qR = *(*int32)(unsafe.Add(a, uint32(f)+160))
	jM = int32(int64(fL) | int64(qR))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = jM
	fM = jM
G:
	fN = fM
	bV = fL
	goto b7
b8:
	jN = 0
	qT = m.G1
	if qT == 2 {
		goto e1
	}
	aM = f
	da = 16
	db = H
	fO = jN
e2:
	q2 = m.G1
	if q2 == 2 {
		goto e3
	}
	jO = jN
e4:
	q9 = m.G1
	ra = m.G1
	if ra != 0 {
		goto e5
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aM)+108))
	rb = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	bW = jP
	jQ = base.B2i32(jP < rb)
e6:
	if jQ != 0 {
		goto e7
	}
	jR = 1
e8:
	if jR != 0 {
		goto e9
	}
	fR = aM
fa:
	rg = m.G1
	if rg == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	rr = m.G1
	if rr == 1 {
		h = c
		i = H
		j = aj
		k = fN
		l = f
		n = K
		o = d
		p = B
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 19
		goto a
	}
	S = fT
	goto b9
e1:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 16
	qX = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(c9)))
	qZ = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	aM = qY
	da = qZ
	db = q0
	fO = q1
	goto e2
fc:
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = fP
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 4
	rn = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aM
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = bW
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 16
	fT = 0
	goto o
e3:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 4
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	jO = q8
	goto e4
e5:
	bW = fO
	jQ = fO
	goto e6
e7:
	jR = q9
	goto e8
e9:
	rc = m.G1
	jS = 0
	if base.B2i32(rc == jS)|base.B2i32(jO == jS) != 0 {
		goto fd
	}
	fQ = aM
fe:
	rf = m.G1
	if rf == 0 {
		goto ff
	}
	fR = fQ
	goto fa
fd:
	fP = 0
	m.StepsLeft = b - 1
	rd = Fn1857(m, aM, da, db, fP, fP)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		goto fc
	}
	fQ = rd
	goto fe
ff:
	fT = fQ
	goto o
fb:
	*(*int32)(unsafe.Add(a, uint32(fR)+108)) = bW + 1
	rh = *(*int32)(unsafe.Add(a, uint32(fR)+104))
	bf = rh + bW*20
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = fS
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(bf)+2)) = uint16(fS)
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(bf)+1)) = uint8(fS)
	fT = bW
	goto o
ca:
	zz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if zz&2 == 0 {
		goto fg
	}
	jT = 1
fh:
	dd = jT
	goto cb
fg:
	jT = 4
	goto fh
cc:
	jU = 2
	jV = 0
	ru = m.G1
	if ru == jU {
		goto fi
	}
	aN = f
	de = 101
	df = e
	dg = jU
	dh = dd
	fU = jV
fj:
	rF = m.G1
	if rF == 2 {
		goto fk
	}
	jW = jV
fl:
	rM = m.G1
	rN = m.G1
	if rN != 0 {
		goto fm
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	rO = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	bX = jX
	jY = base.B2i32(jX < rO)
fn:
	if jY != 0 {
		goto fo
	}
	jZ = 1
fp:
	if jZ != 0 {
		goto fq
	}
	fW = aN
fr:
	rT = m.G1
	if rT == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	r4 = m.G1
	if r4 == 1 {
		h = c
		i = H
		j = aj
		k = dd
		l = f
		n = K
		o = d
		p = S
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 20
		goto a
	}
	j1 = fY
	goto cd
fi:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 24
	ry = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(bg)))
	rA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	rD = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	rE = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	aN = rz
	de = rA
	df = rB
	dg = rC
	dh = rD
	fU = rE
	goto fj
ft:
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rW))) = 0
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 4
	r0 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aN
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = bX
	r1 = m.G2
	r2 = m.G2
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = r3 + 24
	fY = 0
	goto p
fk:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	jW = rL
	goto fl
fm:
	bX = fU
	jY = fU
	goto fn
fo:
	jZ = rM
	goto fp
fq:
	rP = m.G1
	j0 = 0
	if base.B2i32(rP == j0)|base.B2i32(jW == j0) != 0 {
		goto fu
	}
	fV = aN
fv:
	rS = m.G1
	if rS == 0 {
		goto fw
	}
	fW = fV
	goto fr
fu:
	m.StepsLeft = b - 1
	rQ = Fn1857(m, aN, de, df, dg, dh)
	a = m.M
	b = m.StepsLeft
	rR = m.G1
	if rR == 1 {
		goto ft
	}
	fV = rQ
	goto fv
fw:
	fY = fV
	goto p
fs:
	*(*int32)(unsafe.Add(a, uint32(fW)+108)) = bX + 1
	rU = *(*int32)(unsafe.Add(a, uint32(fW)+104))
	aO = rU + bX*20
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = fX
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = df
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(fX)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(fX)
	fY = bX
	goto p
ce:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	di = r6
	goto cf
cg:
	j2 = 0
	r8 = m.G1
	if r8 == 2 {
		goto fx
	}
	aP = f
	dj = 101
	dk = e
	dl = 5
	dm = di
	fZ = j2
fy:
	sj = m.G1
	if sj == 2 {
		goto fz
	}
	j3 = j2
fA:
	sq = m.G1
	sr = m.G1
	if sr != 0 {
		goto fB
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	ss = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	bY = j4
	j5 = base.B2i32(j4 < ss)
fC:
	if j5 != 0 {
		goto fD
	}
	j6 = 1
fE:
	if j6 != 0 {
		goto fF
	}
	f1 = aP
fG:
	sx = m.G1
	if sx == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	sI = m.G1
	if sI == 1 {
		h = c
		i = H
		j = aj
		k = di
		l = f
		n = K
		o = d
		p = S
		q = bV
		r = e
		s = x
		t = y
		v = z
		u = 21
		goto a
	}
	ad = f3
	goto ch
fx:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 24
	sc = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(sc)))
	sd = *(*int32)(unsafe.Add(a, uint32(bi)))
	se = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	sg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	sh = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	si = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	aP = sd
	dj = se
	dk = sf
	dl = sg
	dm = sh
	fZ = si
	goto fy
fI:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = 0
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aP
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(bj)+20)) = bY
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 24
	f3 = 0
	goto q
fz:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	j3 = sp
	goto fA
fB:
	bY = fZ
	j5 = fZ
	goto fC
fD:
	j6 = sq
	goto fE
fF:
	st = m.G1
	j7 = 0
	if base.B2i32(st == j7)|base.B2i32(j3 == j7) != 0 {
		goto fJ
	}
	f0 = aP
fK:
	sw = m.G1
	if sw == 0 {
		goto fL
	}
	f1 = f0
	goto fG
fJ:
	m.StepsLeft = b - 1
	su = Fn1857(m, aP, dj, dk, dl, dm)
	a = m.M
	b = m.StepsLeft
	sv = m.G1
	if sv == 1 {
		goto fI
	}
	f0 = su
	goto fK
fL:
	f3 = f0
	goto q
fH:
	*(*int32)(unsafe.Add(a, uint32(f1)+108)) = bY + 1
	sy = *(*int32)(unsafe.Add(a, uint32(f1)+104))
	aQ = sy + bY*20
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dk
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(f2)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+1)) = uint8(f2)
	f3 = bY
	goto q
ci:
	ak = d
	al = bV
	j9 = ad
	goto cl
cj:
	sN = *(*int32)(unsafe.Add(a, uint32(f)+104))
	f4 = sN + S*20
	goto ck
cm:
	ka = sJ
	goto cn
co:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(g == 22) != 0 {
		goto fM
	}
	ga = aj
fN:
	tp = m.G1
	if tp == 0 {
		aV = ga
		goto cu
	}
	dr = ga
	goto cp
fM:
	f5 = 0
	sP = m.G1
	if sP == 2 {
		goto fO
	}
	aR = f
	dn = 72
	do = f5
	dp = aj
	f6 = f5
fP:
	sZ = m.G1
	if sZ == 2 {
		goto fQ
	}
	kb = f5
fR:
	s6 = m.G1
	s7 = m.G1
	if s7 != 0 {
		goto fS
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aR)+108))
	s8 = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	b0 = kc
	kd = base.B2i32(kc < s8)
fT:
	if kd != 0 {
		goto fU
	}
	ke = 1
fV:
	if ke != 0 {
		goto fW
	}
	f8 = aR
fX:
	td = m.G1
	if td == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	to = m.G1
	if to == 1 {
		h = c
		i = H
		j = aj
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 22
		goto a
	}
	ga = f9
	goto fN
fO:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 20
	sT = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(sT)))
	sU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	sV = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	sX = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	sY = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	aR = sU
	dn = sV
	do = sW
	dp = sX
	f6 = sY
	goto fP
fZ:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = kg
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	tk = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aR
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = b0
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 20
	f9 = 0
	goto r
fQ:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	kb = s5
	goto fR
fS:
	b0 = f6
	kd = f6
	goto fT
fU:
	ke = s6
	goto fV
fW:
	s9 = m.G1
	kf = 0
	if base.B2i32(s9 == kf)|base.B2i32(kb == kf) != 0 {
		goto f0
	}
	f7 = aR
f1:
	tc = m.G1
	if tc == 0 {
		goto f2
	}
	f8 = f7
	goto fX
f0:
	kg = 0
	m.StepsLeft = b - 1
	ta = Fn1857(m, aR, dn, do, dp, kg)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		goto fZ
	}
	f7 = ta
	goto f1
f2:
	f9 = f7
	goto r
fY:
	*(*int32)(unsafe.Add(a, uint32(f8)+108)) = b0 + 1
	te = *(*int32)(unsafe.Add(a, uint32(f8)+104))
	aS = te + b0*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = do
	*(*uint16)(unsafe.Add(a, uint32(aS)+2)) = uint16(dq)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(dq)
	f9 = b0
	goto r
cq:
	kh = 0
	tr = m.G1
	if tr == 2 {
		goto f3
	}
	aT = f
	ds = 151
	dt = e
	du = dr
	dv = 1
	gb = kh
f4:
	tC = m.G1
	if tC == 2 {
		goto f5
	}
	ki = kh
f6:
	tJ = m.G1
	tK = m.G1
	if tK != 0 {
		goto f7
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+108))
	tL = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	b2 = kj
	kk = base.B2i32(kj < tL)
f8:
	if kk != 0 {
		goto f9
	}
	kl = 1
ga:
	if kl != 0 {
		goto gb
	}
	gd = aT
gc:
	tQ = m.G1
	if tQ == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t1 = m.G1
	if t1 == 1 {
		h = c
		i = H
		j = dr
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 23
		goto a
	}
	gg = gf
	goto cr
f3:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 24
	tv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(tv)))
	tw = *(*int32)(unsafe.Add(a, uint32(bk)))
	tx = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	tA = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	aT = tw
	ds = tx
	dt = ty
	du = tz
	dv = tA
	gb = tB
	goto f4
ge:
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = 0
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 4
	tX = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aT
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = b2
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 24
	gf = 0
	goto s
f5:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 4
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	ki = tI
	goto f6
f7:
	b2 = gb
	kk = gb
	goto f8
f9:
	kl = tJ
	goto ga
gb:
	tM = m.G1
	km = 0
	if base.B2i32(tM == km)|base.B2i32(ki == km) != 0 {
		goto gf
	}
	gc = aT
gg:
	tP = m.G1
	if tP == 0 {
		goto gh
	}
	gd = gc
	goto gc
gf:
	m.StepsLeft = b - 1
	tN = Fn1857(m, aT, ds, dt, du, dv)
	a = m.M
	b = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		goto ge
	}
	gc = tN
	goto gg
gh:
	gf = gc
	goto s
gd:
	*(*int32)(unsafe.Add(a, uint32(gd)+108)) = b2 + 1
	tR = *(*int32)(unsafe.Add(a, uint32(gd)+104))
	aU = tR + b2*20
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = ge
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dt
	*(*uint16)(unsafe.Add(a, uint32(aU)+2)) = uint16(ge)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(ge)
	gf = b2
	goto s
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gg
	goto ct
cv:
	t4 = m.G1
	if t4 == 2 {
		goto gi
	}
	kn = L
	Y = c
	at = e
	gh = L
	dw = L
gj:
	ue = m.G1
	if ue == 2 {
		goto gk
	}
	dx = L
gl:
	ul = m.G1
	if ul == 0 {
		goto gm
	}
	dy = kn
gn:
	un = m.G1
	if un == 0 {
		goto gp
	}
	gi = dy
gq:
	up = m.G1
	kr = 0
	if base.B2i32(up == kr)|base.B2i32(dx == kr) != 0 {
		goto gr
	}
	ks = gi
gs:
	au = ks
gt:
	us = m.G1
	if us != 0 {
		goto gu
	}
	dz = base.B2i32(at == 1)
gv:
	ut = m.G1
	if ut == 0 {
		goto gw
	}
	gk = dz
	gl = dw
gx:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(dx == 1) != 0 {
		goto gy
	}
gz:
	gm = gk
	dB = gl
H:
	uz = m.G1
	uA = m.G1
	if uA != 0 {
		goto gA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(au)+108))
	uB = *(*int32)(unsafe.Add(a, uint32(au)+112))
	dC = kv
	kw = base.B2i32(kv < uB)
gB:
	if kw != 0 {
		goto gC
	}
	kx = 1
gD:
	if kx != 0 {
		goto gE
	}
	kH = at
gF:
	vl = m.G1
	if vl == 0 {
		goto gG
	}
I:
	vn = m.G1
	if vn == 0 {
		goto gH
	}
J:
	vy = m.G1
	if vy == 1 {
		h = c
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 24
		goto a
	}
	goto cw
gi:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 20
	t8 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(t8)))
	t9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ua = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	uc = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	kn = ua
	Y = t9
	at = ud
	gh = ub
	dw = uc
	goto gj
t:
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = gv
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 4
	vu = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = Y
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = gu
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx + 20
	goto J
gk:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 4
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	dx = uk
	goto gl
gm:
	um = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dy = um
	goto gn
gp:
	if dy != 0 {
		au = dy
		goto gt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	if ko == 0 {
		goto gI
	}
	kq = ko
gJ:
	gi = kq
	goto gq
gI:
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+27)))
	kp = uo | 128
	*(*uint16)(unsafe.Add(a, uint32(Y)+27)) = uint16(kp)
	kq = kp
	goto gJ
gr:
	m.StepsLeft = b - 1
	uq = Fn1844(m, Y)
	a = m.M
	b = m.StepsLeft
	ur = m.G1
	if ur == 1 {
		gs = gi
		gt = gh
		gu = dw
		gv = 0
		goto t
	}
	ks = uq
	goto gs
gu:
	dz = gh
	goto gv
gw:
	if dz != 0 {
		gm = dz
		dB = dw
		goto H
	}
	gj = at << 4
	uu = *(*int32)(unsafe.Add(a, uint32(Y)))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+16))
	uw = *(*int32)(unsafe.Add(a, uint32(gj+uv)+4))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(uw)+9)))
	ku = base.B2i32(kt == 0)
	if kt == 0 {
		gm = ku
		dB = gj
		goto H
	}
	gk = ku
	gl = gj
	goto gx
gy:
	dA = 1
	m.StepsLeft = b - 1
	Fn2457(m, Y, at, dA, dA, 16826091)
	a = m.M
	b = m.StepsLeft
	uy = m.G1
	if uy == dA {
		gs = au
		gt = gk
		gu = gl
		gv = dA
		goto t
	}
	goto gz
gA:
	dC = gm
	kw = dB
	goto gB
gC:
	kx = uz
	goto gD
gE:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(dx == 2) != 0 {
		goto gK
	}
	kG = at
gL:
	vk = m.G1
	if vk == 0 {
		goto I
	}
	kH = kG
	goto gF
gK:
	dD = 0
	uD = m.G1
	if uD == 2 {
		goto gM
	}
	am = au
	dE = 114
	dF = dD
	dG = 1
	dH = at
	gn = 5
	ky = dD
gN:
	uP = m.G1
	if uP == 2 {
		goto gO
	}
	kz = dD
gP:
	uW = m.G1
	uX = m.G1
	if uX != 0 {
		goto gQ
	}
	kA = *(*int32)(unsafe.Add(a, uint32(am)+108))
	uY = *(*int32)(unsafe.Add(a, uint32(am)+112))
	dI = kA
	kB = base.B2i32(kA < uY)
gR:
	if kB != 0 {
		goto gS
	}
	kC = 1
gT:
	if kC != 0 {
		goto gU
	}
	dJ = dI
gV:
	u3 = m.G1
	if u3 == 0 {
		goto gW
	}
gX:
	gr = dJ
gY:
	u5 = m.G1
	if u5 == 0 {
		goto gZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vj = m.G1
	if vj == 1 {
		gs = au
		gt = dC
		gu = dB
		gv = 2
		goto t
	}
	kG = kF
	goto gL
gM:
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG - 28
	uH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(uH)))
	uI = *(*int32)(unsafe.Add(a, uint32(aW)))
	uJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	uM = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	uN = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	uO = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	am = uI
	dE = uJ
	dF = uK
	dG = uL
	dH = uM
	gn = uN
	ky = uO
	goto gN
g0:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = am
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = gn
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = dI
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 28
	kF = 0
	goto K
gO:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	kz = uV
	goto gP
gQ:
	dI = ky
	kB = dD
	goto gR
gS:
	kC = uW
	goto gT
gU:
	uZ = m.G1
	kD = 0
	if base.B2i32(uZ == kD)|base.B2i32(kz == kD) != 0 {
		goto g1
	}
	gp = dI
g2:
	u2 = m.G1
	if u2 == 0 {
		gr = gp
		goto gY
	}
	dJ = gp
	goto gV
g1:
	m.StepsLeft = b - 1
	u0 = Fn1857(m, am, dE, dF, dG, dH)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		goto g0
	}
	gp = u0
	goto g2
gW:
	*(*int32)(unsafe.Add(a, uint32(am)+108)) = dJ + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(am)+104))
	aX = u4 + dJ*20
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dF
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(gq)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(aX)+1)) = uint8(gq)
	goto gX
gZ:
	u6 = *(*int32)(unsafe.Add(a, uint32(am)))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(u6)+83)))
	if u7 == 0 {
		goto g3
	}
g4:
	kF = gr
	goto K
g3:
	u8 = *(*int32)(unsafe.Add(a, uint32(am)+104))
	kE = u8 + gr*20
	*(*int32)(unsafe.Add(a, uint32(kE)+16)) = gn
	u9 = 253
	*(*uint8)(unsafe.Add(a, uint32(kE)+1)) = uint8(u9)
	goto g4
gG:
	kI = 1
	*(*int32)(unsafe.Add(a, uint32(au)+108)) = dC + kI
	vm = *(*int32)(unsafe.Add(a, uint32(au)+104))
	dK = vm + dC*20
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = kH
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = kI
	*(*int64)(unsafe.Add(a, uint32(dK))) = 64882
	goto I
gH:
	vo = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	if vo == 0 {
		goto g5
	}
g6:
	goto J
g5:
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = 1
	goto g6
cx:
	gw = 0
	vA = m.G1
	if vA == 2 {
		goto g7
	}
	aZ = f
	dL = 128
	dM = gw
	dN = K
	gx = gw
g8:
	vK = m.G1
	if vK == 2 {
		goto g9
	}
	kJ = gw
ha:
	vR = m.G1
	vS = m.G1
	if vS != 0 {
		goto hb
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aZ)+108))
	vT = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	b6 = kK
	kL = base.B2i32(kK < vT)
hc:
	if kL != 0 {
		goto hd
	}
	kM = 1
he:
	if kM != 0 {
		goto hf
	}
	gz = aZ
hg:
	vY = m.G1
	if vY == 0 {
		goto hh
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v9 = m.G1
	if v9 == 1 {
		h = c
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 25
		goto a
	}
	gB = gA
	goto cy
g7:
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD - 20
	vE = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(vE)))
	vF = *(*int32)(unsafe.Add(a, uint32(b5)))
	vG = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	vI = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	vJ = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	aZ = vF
	dL = vG
	dM = vH
	dN = vI
	gx = vJ
	goto g8
hi:
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = kO
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 4
	v5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = b6
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 + 20
	gA = 0
	goto u
g9:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 4
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	kJ = vQ
	goto ha
hb:
	b6 = gx
	kL = gx
	goto hc
hd:
	kM = vR
	goto he
hf:
	vU = m.G1
	kN = 0
	if base.B2i32(vU == kN)|base.B2i32(kJ == kN) != 0 {
		goto hj
	}
	gy = aZ
hk:
	vX = m.G1
	if vX == 0 {
		goto hl
	}
	gz = gy
	goto hg
hj:
	kO = 0
	m.StepsLeft = b - 1
	vV = Fn1857(m, aZ, dL, dM, dN, kO)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		goto hi
	}
	gy = vV
	goto hk
hl:
	gA = gy
	goto u
hh:
	*(*int32)(unsafe.Add(a, uint32(gz)+108)) = b6 + 1
	vZ = *(*int32)(unsafe.Add(a, uint32(gz)+104))
	a0 = vZ + b6*20
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = dO
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dM
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(dO)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(a0)+1)) = uint8(dO)
	gA = b6
	goto u
cz:
	m.StepsLeft = b - 1
	wb = Fn2288(m, f, 78, 6, H, 0, 17946520, -1)
	a = m.M
	b = m.StepsLeft
	wc = m.G1
	if wc == 1 {
		h = gB
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 26
		goto a
	}
	gC = wb
	goto cA
cB:
	gD = 0
	we = m.G1
	if we == 2 {
		goto hm
	}
	a1 = f
	dP = 129
	dQ = gD
	dR = H
	dS = K
	gE = gD
hn:
	wp = m.G1
	if wp == 2 {
		goto ho
	}
	kP = gD
hp:
	ww = m.G1
	wx = m.G1
	if wx != 0 {
		goto hq
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	wy = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	b8 = kQ
	kR = base.B2i32(kQ < wy)
hr:
	if kR != 0 {
		goto hs
	}
	kS = 1
ht:
	if kS != 0 {
		goto hu
	}
	gG = a1
hv:
	wD = m.G1
	if wD == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	wO = m.G1
	if wO == 1 {
		h = gC
		i = H
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 27
		goto a
	}
	kU = gI
	goto cC
hm:
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh - 24
	wi = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(wi)))
	wj = *(*int32)(unsafe.Add(a, uint32(bm)))
	wk = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	wn = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	a1 = wj
	dP = wk
	dQ = wl
	dR = wm
	dS = wn
	gE = wo
	goto hn
hx:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = 0
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = a1
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = b8
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 24
	gI = 0
	goto v
ho:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 4
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	kP = wv
	goto hp
hq:
	b8 = gE
	kR = gE
	goto hr
hs:
	kS = ww
	goto ht
hu:
	wz = m.G1
	kT = 0
	if base.B2i32(wz == kT)|base.B2i32(kP == kT) != 0 {
		goto hy
	}
	gF = a1
hz:
	wC = m.G1
	if wC == 0 {
		goto hA
	}
	gG = gF
	goto hv
hy:
	m.StepsLeft = b - 1
	wA = Fn1857(m, a1, dP, dQ, dR, dS)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		goto hx
	}
	gF = wA
	goto hz
hA:
	gI = gF
	goto v
hw:
	*(*int32)(unsafe.Add(a, uint32(gG)+108)) = b8 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(gG)+104))
	a2 = wE + b8*20
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = gH
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dQ
	*(*uint16)(unsafe.Add(a, uint32(a2)+2)) = uint16(gH)
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dP)
	*(*uint8)(unsafe.Add(a, uint32(a2)+1)) = uint8(gH)
	gI = b8
	goto v
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+108))
	kV = 0
	kW = base.B2i32(gJ <= kV)
	if kW == kV {
		goto hB
	}
	kZ = gJ
	k0 = kW
hC:
	gK = kZ
	gL = k0
	goto cE
hB:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+104))
	kY = kX + gJ*20 - 18
	wQ = 8
	*(*uint16)(unsafe.Add(a, uint32(kY))) = uint16(wQ)
	kZ = kY
	k0 = kX
	goto hC
cF:
	k1 = 0
	wS = m.G1
	if wS == 2 {
		goto hD
	}
	a3 = f
	dT = 123
	gN = k1
hE:
	w0 = m.G1
	if w0 == 2 {
		goto hF
	}
	k2 = k1
hG:
	w7 = m.G1
	w8 = m.G1
	if w8 != 0 {
		goto hH
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+108))
	w9 = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	b9 = k3
	k4 = base.B2i32(k3 < w9)
hI:
	if k4 != 0 {
		goto hJ
	}
	k5 = 1
hK:
	if k5 != 0 {
		goto hL
	}
	gP = a3
hM:
	xe = m.G1
	if xe == 0 {
		goto hN
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	xp = m.G1
	if xp == 1 {
		h = gK
		i = gL
		j = aV
		k = ad
		l = f
		n = K
		o = ak
		p = S
		q = al
		r = e
		s = x
		t = y
		v = z
		u = 28
		goto a
	}
	k7 = gR
	goto cG
hD:
	wT = m.G2
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wT))) = wV - 12
	wW = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(wW)))
	wX = *(*int32)(unsafe.Add(a, uint32(gM)))
	wY = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	a3 = wX
	dT = wY
	gN = wZ
	goto hE
hO:
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = dU
	xi = m.G2
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = xk + 4
	xl = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = a3
	*(*int32)(unsafe.Add(a, uint32(gQ)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(gQ)+8)) = b9
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 12
	gR = 0
	goto w
hF:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 4
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	k2 = w6
	goto hG
hH:
	b9 = gN
	k4 = gN
	goto hI
hJ:
	k5 = w7
	goto hK
hL:
	xa = m.G1
	k6 = 0
	if base.B2i32(xa == k6)|base.B2i32(k2 == k6) != 0 {
		goto hP
	}
	gO = a3
hQ:
	xd = m.G1
	if xd == 0 {
		goto hR
	}
	gP = gO
	goto hM
hP:
	dU = 0
	m.StepsLeft = b - 1
	xb = Fn1857(m, a3, dT, dU, dU, dU)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == 1 {
		goto hO
	}
	gO = xb
	goto hQ
hR:
	gR = gO
	goto w
hN:
	*(*int32)(unsafe.Add(a, uint32(gP)+108)) = b9 + 1
	xf = *(*int32)(unsafe.Add(a, uint32(gP)+104))
	dV = xf + b9*20
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(dV)+1)) = lH
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(dT)
	*(*int64)(unsafe.Add(a, uint32(dV)+9)) = lH
	*(*int32)(unsafe.Add(a, uint32(dV)+16)) = 0
	gR = b9
	goto w
cH:
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+202)))
	if xs&6 == 0 {
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = k8 | 131072
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+202)))
	if xt&4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+28)) = k8 | 131073
	goto b
cJ:
	xv = m.G1
	if xv == 2 {
		goto hS
	}
	d4 = bp
hT:
	xC = m.G1
	if xC == 2 {
		goto hU
	}
	k9 = 0
hV:
	xJ = m.G1
	if xJ == 0 {
		goto hW
	}
	gZ = d4
hX:
	xK = m.G1
	ld = 0
	if base.B2i32(xK == ld)|base.B2i32(k9 == ld) != 0 {
		goto hY
	}
d:
	xX = m.G1
	if xX == 1 {
		h = bp
		i = dW
		j = dX
		k = dY
		l = dZ
		n = d0
		o = d1
		p = d2
		q = d3
		r = e
		s = x
		t = y
		v = z
		u = 29
		goto a
	}
	goto cK
hS:
	xw = m.G2
	xx = m.G2
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = xy - 4
	xz = m.G2
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	d4 = xB
	goto hT
hZ:
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = 0
	xP = m.G2
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	le = 4
	*(*int32)(unsafe.Add(a, uint32(xP))) = xR + le
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = gZ
	xU = m.G2
	xV = m.G2
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = xW + le
	goto d
hU:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 4
	xG = m.G2
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	k9 = xI
	goto hV
hW:
	la = *(*int32)(unsafe.Add(a, uint32(d4)+112))
	if la != 0 {
		goto h0
	}
	d5 = d4
h1:
	lb = *(*int32)(unsafe.Add(a, uint32(d5)+92))
	lc = int32(1) << (uint(e) % 32)
	if lb&lc != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d5)+92)) = int32(int64(lb) | int64(lc))
	if e != 1 {
		goto d
	}
	gZ = d5
	goto hX
h0:
	d5 = la
	goto h1
hY:
	m.StepsLeft = b - 1
	xL = Fn1741(m, gZ)
	a = m.M
	b = m.StepsLeft
	xM = m.G1
	if xM == 1 {
		goto hZ
	}
	goto d
cL:
	d6 = 0
	xZ = m.G1
	if xZ == 2 {
		goto h2
	}
	Z = bp
	lf = d6
	lg = d6
	g0 = d6
h3:
	x8 = m.G1
	if x8 == 2 {
		goto h4
	}
	g1 = d6
h5:
	yf = m.G1
	if yf == 0 {
		goto h6
	}
	d8 = lf
	d9 = lg
h7:
	yi = m.G1
	if yi == 0 {
		goto h8
	}
	g2 = d8
h9:
	yk = m.G1
	ll = 0
	if base.B2i32(yk == ll)|base.B2i32(g1 == ll) != 0 {
		goto ia
	}
	ea = g2
ib:
	yn = m.G1
	if yn == 0 {
		goto ic
	}
	lm = Z
id:
	ln = lm
	T = ea
ie:
	yp = m.G1
	yq = m.G1
	if yq != 0 {
		goto ig
	}
	lo = *(*int32)(unsafe.Add(a, uint32(T)+108))
	yr = *(*int32)(unsafe.Add(a, uint32(T)+112))
	eb = lo
	lp = base.B2i32(lo < yr)
ih:
	if lp != 0 {
		goto ii
	}
	lq = 1
ij:
	if lq != 0 {
		goto ik
	}
	g3 = eb
il:
	yw = m.G1
	if yw == 0 {
		goto im
	}
L:
	yy = m.G1
	if yy == 0 {
		goto in
	}
e:
	yO = m.G1
	if yO == 1 {
		h = bp
		i = dW
		j = dX
		k = dY
		l = dZ
		n = d0
		o = d1
		p = d2
		q = d3
		r = e
		s = x
		t = y
		v = z
		u = 30
		goto a
	}
	goto cM
h2:
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 - 16
	x3 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x4 = *(*int32)(unsafe.Add(a, uint32(d7)))
	x5 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	x6 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	x7 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Z = x4
	lf = x7
	lg = x5
	g0 = x6
	goto h3
M:
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yG))) = lv
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 4
	yK = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = lt
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = lu
	*(*int32)(unsafe.Add(a, uint32(ed)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ed)+12)) = g0
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 16
	goto e
h4:
	x9 = m.G2
	ya = m.G2
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = yb - 4
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	g1 = ye
	goto h5
h6:
	yg = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	lh = yg + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+48)) = lh
	yh = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d8 = yh
	d9 = lh
	goto h7
h8:
	if d8 != 0 {
		ln = Z
		T = d8
		goto ie
	}
	li = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	if li == 0 {
		goto io
	}
	lk = li
ip:
	g2 = lk
	goto h9
io:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+27)))
	lj = yj | 128
	*(*uint16)(unsafe.Add(a, uint32(Z)+27)) = uint16(lj)
	lk = lj
	goto ip
ia:
	m.StepsLeft = b - 1
	yl = Fn1844(m, Z)
	a = m.M
	b = m.StepsLeft
	ym = m.G1
	if ym == 1 {
		lt = Z
		lu = g2
		lv = 0
		goto M
	}
	ea = yl
	goto ib
ic:
	yo = base.B2i32(ea == 0)
	if ea == 0 {
		goto e
	}
	lm = yo
	goto id
ig:
	eb = ln
	lp = g0
	goto ih
ii:
	lq = yp
	goto ij
ik:
	ys = m.G1
	if base.B2i32(ys == 0)|base.B2i32(g1 == 1) != 0 {
		goto iq
	}
	ls = eb
ir:
	yv = m.G1
	if yv == 0 {
		goto L
	}
	g3 = ls
	goto il
iq:
	m.StepsLeft = b - 1
	yt = Fn1857(m, T, 4, 0, d9, -1)
	a = m.M
	b = m.StepsLeft
	lr = 1
	yu = m.G1
	if yu == lr {
		lt = eb
		lu = T
		lv = lr
		goto M
	}
	ls = yt
	goto ir
im:
	*(*int32)(unsafe.Add(a, uint32(T)+108)) = g3 + 1
	yx = *(*int32)(unsafe.Add(a, uint32(T)+104))
	ec = yx + g3*20
	*(*int32)(unsafe.Add(a, uint32(ec)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(ec))) = 4
	goto L
in:
	yz = *(*int32)(unsafe.Add(a, uint32(T)+156))
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = yz | 1
	yA = *(*int32)(unsafe.Add(a, uint32(T)))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+16))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+4))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(yC)+9)))
	if yD == 0 {
		goto e
	}
	yE = *(*int32)(unsafe.Add(a, uint32(T)+160))
	*(*int32)(unsafe.Add(a, uint32(T)+160)) = yE | 1
	goto e
cN:
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+27)))
	yR = yQ | 256
	*(*uint16)(unsafe.Add(a, uint32(ae)+27)) = uint16(yR)
	ly = ae
	em = av
	en = aw
	eo = ax
	U = ay
	ep = az
	P = aA
	eq = aB
	er = aC
	es = e
	et = x
	eu = y
	eK = z
	goto cQ
cO:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cc
	yT = *(*int32)(unsafe.Add(a, uint32(aD)+40))
	*(*int32)(unsafe.Add(a, uint32(aD)+40)) = yT + 1
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+27)))
	yV = yU | 256
	*(*uint16)(unsafe.Add(a, uint32(aD)+27)) = uint16(yV)
	if cb == 0 {
		goto b
	}
	lw = base.B2i32(bq == 0)
	if bq == 0 {
		g5 = lw
		ev = ee
		ew = ef
		ex = eg
		br = cb
		ey = eh
		ez = bq
		eA = ei
		eB = ej
		eC = ek
		eD = cc
		eE = el
		eL = eJ
		goto C
	}
	lx = lw
	goto cP
cR:
	yX = *(*int32)(unsafe.Add(a, uint32(P)+380))
	if uint32(yX) <= uint32(U) {
		goto is
	}
	yY = *(*int32)(unsafe.Add(a, uint32(P)+372))
	if uint32(yY) <= uint32(U) {
		goto it
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(P)+376))
	if !(uint32(U) < uint32(y0)) {
		y1 = *(*int32)(unsafe.Add(a, uint32(P)+360))
		*(*int32)(unsafe.Add(a, uint32(U))) = y1
		*(*int32)(unsafe.Add(a, uint32(P)+360)) = U
		goto b
	}
is:
	lz = *(*int32)(unsafe.Add(a, uint32(P)+552))
	lA = base.B2i32(lz == 0)
	if lz == 0 {
		g5 = lA
		ev = em
		ew = en
		ex = eo
		br = U
		ey = ep
		ez = P
		eA = eq
		eB = er
		eC = es
		eD = et
		eE = eu
		eL = eK
		goto C
	}
	g4 = lA
	goto cS
it:
	yZ = *(*int32)(unsafe.Add(a, uint32(P)+368))
	*(*int32)(unsafe.Add(a, uint32(U))) = yZ
	*(*int32)(unsafe.Add(a, uint32(P)+368)) = U
	goto b
cT:
	m.StepsLeft = b - 1
	Fn1662(m, P, U)
	a = m.M
	b = m.StepsLeft
	y3 = m.G1
	if y3 == 1 {
		h = g4
		i = em
		j = en
		k = eo
		l = U
		n = ep
		o = P
		p = eq
		q = er
		r = es
		s = et
		t = eu
		v = eK
		u = 31
		goto a
	}
	goto cU
cV:
	y6 = *(*int32)(unsafe.Add(a, _consts[15]))
	eF = base.B2i32(y6 == 0)
	goto cW
cX:
	if eF != 0 {
		lD = eF
		goto c3
	}
	y8 = *(*int32)(unsafe.Add(a, _consts[23]))
	eG = y8
	goto cY
cZ:
	m.StepsLeft = b - 1
	za = m.T0[eG].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	b = m.StepsLeft
	zb = m.G1
	if zb == 1 {
		h = eG
		i = ev
		j = ew
		k = ex
		l = br
		n = ey
		o = ez
		p = eA
		q = eB
		r = eC
		s = eD
		t = eE
		v = eL
		u = 32
		goto a
	}
	g6 = za
	goto c0
c1:
	zd = 18698216
	ze = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ze - g6
	zf = 18698252
	zg = *(*int32)(unsafe.Add(a, _consts[25]))
	lB = zg - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = lB
	lC = lB
	goto c2
c4:
	zi = *(*int32)(unsafe.Add(a, _consts[27]))
	g7 = zi
	goto c5
c6:
	m.StepsLeft = b - 1
	m.T0[g7].(func(*base.Module, int32))(m, br)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		h = g7
		i = ev
		j = ew
		k = ex
		l = br
		n = ey
		o = ez
		p = eA
		q = eB
		r = eC
		s = eD
		t = eE
		v = eL
		u = 33
		goto a
	}
	goto b
c7:
	m.G0 = aa + 48
	goto c8
}
func Fn2528(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, jw, jx, jy, jz, jA, u, jB, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, aT, fM, fN int32
	var fO, fP, bz, fQ, fR, bA, bB, fS, fT, fU, aU, aV, fV, aW, aX, aY int32
	var aZ, a0, a1, jX, jY, jZ, j0, j1, j2, j3, eJ, j4, j5, C, j6, fW int32
	var j7, fX, j8, eK, fY, bW, j9, eL, ka, kb, eM, dz, kc, fZ, f0, f1 int32
	var kd, ke, kf, kg, kh, bX, ki, a2, a3, D, cI, dA, cJ, bC, bY, bD int32
	var a4, kj, kk, f2, kl, km, f3, kn, f4, ko, f5, eN, bZ, f6, f7, f8 int32
	var eO, f9, ga, gb, kp, gc, as, dB, kq, gd, ge, gf, gg, gh, gi, cK int32
	var b0, b1, cL, cM, cN, cO, cP, cQ, cR, gj, F, gk, gl, kr, gm, eP int32
	var cS, dC, ks, N, gn, kt, ku, gp, gq, gr, kv, eQ, gs, kw, eR, gt int32
	var kx, cT, gu, dD, gv, gw, eS, gx, b2, gy, ky, cU, kz, eT, kA, kB int32
	var kC, gz, gA, eU, J, kD, gB, kE, kF, kG, gC, kH, eV, eW, kI, gD int32
	var kJ, kK, cV, eX, eY, kL, gE, kM, kN, gF, b3, cW, kO, dE, gG, gH int32
	var gI, O, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, kP int32
	var kQ, kR, gJ, gK, gL, gM, gN, k, gO, eZ, d, c, bi, gP, e, bE int32
	var cX, f, h, g, cY, v, bj, i, j, l, b4, bk, bl, bm, kS, gQ int32
	var cZ, dF, kT, kU, kV, b5, c0, kW, kX, gR, kY, dG, kZ, e0, bF, b6 int32
	var k0, k1, dH, k2, gS, k3, dI, dJ, A, k4, k5, bG, k6, gT, dK, gU int32
	var k7, gV, gW, gX, gY, bH, bn, bI, gZ, c1, g0, e1, at, b7, bo, au int32
	var k8, g1, dL, dM, k9, P, e2, g2, la, e3, g3, g4, e4, e5, lb, g5 int32
	var dN, lc, b8, c2, ld, dO, le, lf, dP, dQ, e6, g6, lg, g7, e7, g8 int32
	var g9, b9, lh, dR, ha, hb, hc, c3, hd, he, c4, e8, hf, hg, bJ, e9 int32
	var li, hh, lj, lk, fa, dS, ll, fb, dT, lm, hi, hj, fc, c5, ln, fd int32
	var fe, ff, dU, dV, c6, dW, lo, lp, lq, dX, lr, ls, lt, hk, c7, fg int32
	var hl, fh, lu, dY, hm, hn, ho, lv, lw, hp, bK, bp, bq, br, av, bL int32
	var bs, lx, fi, dZ, hq, hr, hs, ht, bM, bN, G, bO, z, n, x, o int32
	var p, q, r, ly, hu, hv, fj, c8, s, lz, lA, fk, fl, lB, lC, lD int32
	var hw, hx, fm, lE, lF, fn, lG, fo, hy, lH, fp, fq, lI, fr, lJ, hz int32
	var hA, d0, d1, d2, lK, lL, fs, lM, d3, ft, lN, hB, lO, lP, lQ, hC int32
	var hD, c9, bP, lR, d4, lS, d5, lT, d6, hE, lU, hF, d7, hG, da, d8 int32
	var db, lV, lW, lX, dc, lY, ca, hH, hI, lZ, fu, hJ, d9, l2, hK, hL int32
	var hM, cb, fv, dd, l3, l4, ea, l5, eb, l6, l7, l8, l9, ma, fw, mb int32
	var mc, md, hN, hO, hP, me, mf, mg, mh, mi, mj, mk, hQ, ml, mm, hR int32
	var hS, hT, hU, B, fx, cc, mn, mo, hV, mp, fy, hW, mq, hX, mr, ms int32
	var hY, mt, mu, mv, mw, hZ, mx, h0, h1, ec, my, mz, mA, mB, mC, mD int32
	var mE, fz, mF, mG, mH, h2, mI, cd, mJ, mK, h3, h4, h5, ce, de, df int32
	var mL, dg, dh, Q, mM, aw, mN, mO, mP, mQ, mR, h6, bQ, h7, mS, mT int32
	var h8, h9, mU, mV, mW, mX, ia, di, dj, mY, mZ, m0, ib, ed, ee, ef int32
	var m1, m2, eg, fA, m3, m4, ic, id, eh, cf, ie, ig, dk, dl, ih, m5 int32
	var m6, ii, ij, dm, cg, ei, m7, dn, m8, m9, na, ik, nb, fB, il, im int32
	var in, nc, io, fC, ip, nd, iq, ir, is, ej, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, ne, nf, iF, ch, iG, iH, aQ, iI, iJ, iK int32
	var ng, H, aR, iL, nh, fD, iM, ni, bR, ci, cj, iN, iO, iP, iQ, iR int32
	var fE, do, dp, dq, dr, ds, dt, nj, nk, nl, nm, iS, nn, iT, iU, iV int32
	var iW, iX, iY, fF, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, no, np, bS, ck, cl, bt, cm, cn, bT int32
	var bU, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var nq, nr, ns, ek, nt, I, aS, ax, ay, R, az, bu, aA, aB, aC, S int32
	var K, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, nu, nv, nw, nx int32
	var ny, fG, nz, nA, nB, el, bv, em, en, eo, ep, bV, eq, er, du, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, nC, nD, ji, jj, cD int32
	var cE, nE, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, nF, nG, nH, nI, nJ, nK, w int32
	var nL, nM, nN int32
	var nO, nP, eE, bw, jk, fH, jl, eF, fI, jm, jn, jo, nQ, nR, jp, eG int64
	var nS, nT, jq, fJ, dv, bx, t, L, nU, nV, jr, dw, nW, js, E, fK int64
	var dx, dy, by, jt, cF, fL, ju, jv, cG, cH, aO, aP, eH, eI, aq, ar int64
	_ = mt
	y = 0
	jw = m.G1
	if jw == 2 {
		goto D
	}
	aT = l0
	eE = l1
	fM = y
	fN = y
	fO = y
	fP = y
	bz = y
	fQ = y
	fR = y
	bA = y
	bB = y
	fS = y
	fT = y
	fU = y
	aU = y
	aV = y
	fV = y
	aW = y
	aX = y
	aY = y
	aZ = y
	a0 = y
	a1 = y
	bw = 0
E:
	jX = m.G1
	if jX == 2 {
		goto F
	}
	eJ = y
G:
	j4 = m.G1
	if j4 == 0 {
		goto H
	}
	a2 = fM
	a3 = fN
	D = fO
	cI = fP
	dA = fQ
	cJ = fR
	bC = fS
	bY = fT
	bD = fU
	a4 = fV
I:
	kj = m.G1
	if kj == 0 {
		goto J
	}
	gg = a2
	gh = a3
	gi = bz
	cK = dA
	b0 = bA
	b1 = bB
	cL = aU
	cM = aV
	cN = aW
	cO = aY
	cP = aZ
	cQ = a0
	cR = a1
K:
	gj = gg
	F = gh
	gk = gi
	gl = aX
	jo = bw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = m.G1
	if kr == 0 {
		goto M
	}
	eP = gj
	cS = gk
	dC = gl
	eG = jo
N:
	ks = m.G1
	if ks == 0 {
		goto O
	}
	eX = eP
	eY = dC
	fJ = eG
P:
	kL = m.G1
	gE = 0
	if base.B2i32(kL == gE)|base.B2i32(eJ == gE) != 0 {
		goto Q
	}
	gF = eX
R:
	b3 = gF
	cW = eY
	dv = fJ
t:
	kO = m.G1
	if kO == 0 {
		goto S
	}
	gH = F
	gI = cS
T:
	O = b3
	a5 = gH
	a6 = gI
	a7 = cK
	a8 = b0
	a9 = b1
	ba = cL
	bb = cM
	bc = cN
	bd = cW
	be = cO
	bf = cP
	bg = cQ
	bh = cR
	bx = dv
c:
	kP = m.G1
	if kP == 0 {
		goto U
	}
	gK = O
	gL = a7
	gM = bc
	gN = bd
V:
	k = aT
	t = eE
	gO = gK
	eZ = a5
	d = D
	c = cI
	bi = a6
	gP = gL
	e = cJ
	bE = a8
	cX = a9
	f = bC
	h = bY
	g = bD
	cY = ba
	v = eJ
	bj = bb
	i = a4
	j = gM
	l = gN
	b4 = be
	bk = bf
	bl = bg
	bm = bh
	L = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = m.G1
	if kS == 0 {
		goto X
	}
	cZ = gO
	dF = gP
Y:
	kT = m.G1
	if kT == 0 {
		goto Z
	}
	b5 = eZ
	c0 = dF
aa:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(v == 1) != 0 {
		goto ab
	}
	dG = cZ
ac:
	kZ = m.G1
	if kZ == 0 {
		goto ad
	}
	e0 = dG
	bF = b5
	b6 = c0
u:
	k0 = m.G1
	if k0 == 0 {
		goto ae
	}
	dI = e0
	dJ = cX
	A = cY
af:
	k4 = m.G1
	if k4 == 0 {
		goto ag
	}
	gV = dI
	gW = bE
	gX = dJ
	gY = bj
	bH = b4
	bn = bk
	bI = bm
ah:
	gZ = gV
	c1 = bF
	g0 = bi
	e1 = b6
	at = gW
	b7 = gX
	bo = gY
	au = bl
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = m.G1
	if k8 == 0 {
		goto aj
	}
	dL = gZ
	dM = g0
ak:
	k9 = m.G1
	if k9 == 0 {
		goto al
	}
	hb = dL
	hc = c1
	c3 = dM
	hd = e1
	he = at
	c4 = au
am:
	e8 = hb
	hf = hc
	hg = hd
	bJ = he
	e9 = b7
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = m.G1
	if li == 0 {
		goto ao
	}
	fa = hf
	dS = hg
ap:
	ll = m.G1
	if ll == 0 {
		goto aq
	}
	dU = e8
	dV = fa
	c6 = dS
	dW = e9
ar:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(v == 2) != 0 {
		goto as
	}
	dX = dU
at:
	lr = m.G1
	if lr == 0 {
		goto au
	}
	hk = dX
av:
	c7 = hk
	fg = dV
	hl = c6
	fh = dW
aw:
	lu = m.G1
	if lu == 0 {
		goto ax
	}
	hn = hl
	ho = bJ
ay:
	lv = m.G1
	if lv == 0 {
		goto az
	}
	hp = ho
aA:
	bK = c7
	bp = fg
	bq = c3
	br = hn
	av = hp
	bL = fh
	bs = c4
e:
	lx = m.G1
	if lx == 0 {
		goto aB
	}
	hr = bK
	hs = bL
	ht = bo
aC:
	bM = hr
	bN = bp
	G = bq
	bO = br
	z = av
	n = hs
	x = ht
	o = bH
	p = bn
	q = bs
	r = bI
f:
	ly = m.G1
	if ly == 0 {
		goto aD
	}
	fj = bM
	c8 = bN
	s = bO
aE:
	lz = m.G1
	if lz == 0 {
		goto aF
	}
	fl = fj
aG:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(v == 3) != 0 {
		goto aH
	}
aI:
	lD = m.G1
	if lD == 0 {
		goto aJ
	}
	fq = fl
aK:
	lI = m.G1
	if lI != 0 {
		goto aL
	}
	fr = base.B2i32(fq&32 == 0)
aM:
	lJ = m.G1
	if lJ == 0 {
		goto aN
	}
	d0 = fr
	d1 = c8
	d2 = G
	dw = L
aO:
	lK = m.G1
	if lK == 0 {
		goto aP
	}
	d3 = d0
	ft = d2
aQ:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(v == 4) != 0 {
		goto aR
	}
aS:
	lP = m.G1
	if lP == 0 {
		goto aT
	}
	hD = d3
	js = dw
aU:
	c9 = hD
	bP = ft
	E = js
v:
	lR = m.G1
	if lR == 0 {
		goto aV
	}
	d4 = d1
aW:
	lS = m.G1
	if lS == 0 {
		goto aX
	}
	d5 = d4
aY:
	lT = m.G1
	if lT == 0 {
		goto aZ
	}
	da = c9
	d8 = d5
	db = bP
a0:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(v == 5) != 0 {
		goto a1
	}
	dc = d8
a2:
	lY = m.G1
	if lY == 0 {
		goto a3
	}
	ca = da
	hH = dc
	hI = db
a4:
	lZ = m.G1
	if lZ == 0 {
		goto a5
	}
	hL = hH
	hM = hI
a6:
	cb = ca
	fv = hL
	dd = hM
w:
	l3 = m.G1
	if l3 == 0 {
		goto a7
	}
	ea = fv
a8:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(v == 6) != 0 {
		goto a9
	}
	cd = cb
ba:
	mJ = m.G1
	if mJ == 0 {
		goto bb
	}
	h4 = cd
	h5 = ea
bc:
	ce = h4
	de = h5
	df = dd
	dx = E
k:
	mL = m.G1
	if mL == 0 {
		goto bd
	}
be:
	dg = ce
	dh = de
	Q = df
	dy = dx
l:
	mM = m.G1
	if mM == 0 {
		goto bf
	}
	ed = dg
	ee = dh
	ef = Q
	cF = dy
bg:
	m1 = m.G1
	if m1 == 0 {
		goto bh
	}
	eg = ee
	fA = z
bi:
	m3 = m.G1
	if m3 == 0 {
		goto bj
	}
	ic = ed
	id = n
	eh = x
bk:
	cf = ic
	ie = eg
	ig = ef
	dk = fA
	dl = id
	ih = A
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = m.G1
	if m5 == 0 {
		goto bm
	}
	dm = ie
	cg = ig
	ei = ih
bn:
	m7 = m.G1
	if m7 == 0 {
		goto bo
	}
	dn = ei
bp:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(v == 7) != 0 {
		goto bq
	}
	ik = dm
br:
	nb = m.G1
	if nb == 0 {
		goto bs
	}
	il = ik
bt:
	im = il
	in = dn
bu:
	nc = m.G1
	if nc == 0 {
		goto bv
	}
	iv = cf
	iw = im
	ix = dk
	iy = dl
	iz = in
bw:
	iA = iv
	iB = iw
	iC = ix
	iD = iy
	iE = iz
bx:
	ne = m.G1
	if ne == 0 {
		goto by
	}
	iF = iA
bz:
	ch = iF
	iG = iB
	iH = cg
	aQ = iC
	iI = iD
	iJ = iE
	iK = eh
bA:
	ng = m.G1
	if ng == 0 {
		goto bB
	}
	iN = ch
	iO = iG
	iP = iH
	iQ = aQ
	iR = iK
bC:
	fE = iN
	do = iO
	dp = iP
	dq = iQ
	dr = iI
	ds = iJ
	dt = iR
bD:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(v == 8) != 0 {
		goto bE
	}
bF:
	nl = m.G1
	if nl == 0 {
		goto bG
	}
	iV = fE
bH:
	iW = k
	ju = t
	iX = iV
	iY = do
	fF = d
	iZ = c
	i0 = dp
	i1 = s
	i2 = e
	i3 = dq
	i4 = dr
	i5 = f
	i6 = h
	i7 = g
	i8 = ds
	i9 = v
	ja = dt
	jb = i
	jc = j
	jd = l
	je = o
	jf = p
	jg = q
	jh = r
	jv = cF
bI:
	no = m.G1
	if no == 0 {
		goto bJ
	}
bK:
	bS = iW
	cG = ju
	ck = iX
	cl = iY
	bt = fF
	cm = iZ
	cn = i0
	bT = i1
	bU = i2
	co = i3
	cp = i4
	cq = i5
	cr = i6
	cs = i7
	ct = i8
	cu = i9
	cv = ja
	cw = jb
	cx = jc
	cy = jd
	cz = je
	cA = jf
	cB = jg
	cC = jh
	cH = jv
m:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(cu == 9) != 0 {
		goto bL
	}
	ek = ck
bM:
	nt = m.G1
	if nt == 0 {
		goto bN
	}
bO:
	I = bS
	aO = cG
	aS = ek
	ax = cl
	ay = bt
	R = cm
	az = cn
	bu = bT
	aA = bU
	aB = co
	aC = cp
	S = cq
	K = cr
	aD = cs
	aE = ct
	aF = cu
	aG = cv
	aH = cw
	aI = cx
	aJ = cy
	aK = cz
	aL = cA
	aM = cB
	aN = cC
	aP = cH
d:
	nu = m.G1
	if nu == 0 {
		goto bP
	}
bQ:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(aF == 10) != 0 {
		goto bR
	}
	fG = aS
bS:
	nz = m.G1
	if nz == 0 {
		goto bT
	}
bU:
	el = I
	eH = aO
	bv = fG
	em = ax
	en = ay
	eo = R
	ep = az
	bV = aA
	eq = aB
	er = aC
	du = S
	es = K
	et = aD
	eu = aE
	ev = aF
	ew = aG
	ex = aH
	ey = aI
	ez = aJ
	eA = aK
	eB = aL
	eC = aM
	eD = aN
	eI = aP
o:
	nC = m.G1
	if nC == 0 {
		goto bV
	}
bW:
	cD = bv
	cE = bV
g:
	nE = m.G1
	if nE == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 104
	jA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(u)))
	jC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	jF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	jG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(u)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(u)+36))
	jJ = *(*int32)(unsafe.Add(a, uint32(u)+40))
	jK = *(*int32)(unsafe.Add(a, uint32(u)+44))
	jL = *(*int32)(unsafe.Add(a, uint32(u)+48))
	jM = *(*int32)(unsafe.Add(a, uint32(u)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(u)+56))
	jO = *(*int32)(unsafe.Add(a, uint32(u)+60))
	jP = *(*int32)(unsafe.Add(a, uint32(u)+64))
	jQ = *(*int32)(unsafe.Add(a, uint32(u)+68))
	jR = *(*int32)(unsafe.Add(a, uint32(u)+72))
	nO = *(*int64)(unsafe.Add(a, uint32(u)+76))
	jS = *(*int32)(unsafe.Add(a, uint32(u)+84))
	jT = *(*int32)(unsafe.Add(a, uint32(u)+88))
	jU = *(*int32)(unsafe.Add(a, uint32(u)+92))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+96))
	jW = *(*int32)(unsafe.Add(a, uint32(u)+100))
	nP = *(*int64)(unsafe.Add(a, uint32(u)+4))
	aT = jB
	eE = nP
	fM = jC
	fN = jD
	fO = jE
	fP = jG
	bz = jH
	fQ = jF
	fR = jI
	bA = jJ
	bB = jK
	fS = jL
	fT = jM
	fU = jN
	aU = jO
	aV = jP
	fV = jQ
	aW = jR
	aX = jS
	aY = jT
	aZ = jU
	a0 = jV
	a1 = jW
	bw = nO
	goto E
a:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = ap
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = aj
	*(*int64)(unsafe.Add(a, uint32(w)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+100)) = ao
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 104
	m.StepsLeft = b
	return 0
F:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	eJ = j3
	goto G
H:
	j5 = m.G0
	C = j5 - 128
	m.G0 = C
	j6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(C)+10)) = uint16(j6)
	fW = *(*int32)(unsafe.Add(a, uint32(aT)))
	j7 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+16)))
	eK = j7 + j8*48
	fY = eK + 8
	bW = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(eK)+21)))
	if eL&2 != 0 {
		goto bY
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+28)))
	if kb&128 != 0 {
		goto bZ
	}
	f0 = C + 16
	f1 = 0
	base.MemoryFill(m, f0, f1, int32(72))
	kd = 3
	*(*uint16)(unsafe.Add(a, uint32(C)+71)) = uint16(kd)
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = 65539
	ke = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+68)) = uint16(ke)
	kf = 5
	*(*uint8)(unsafe.Add(a, uint32(C)+70)) = uint8(kf)
	*(*uint16)(unsafe.Add(a, uint32(C)+14)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bW
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+38)))
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(kg)
	kh = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = kh
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = C + 12
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = C + 10
	bX = f0
h:
	ki = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	a2 = 0
	a3 = eL
	D = fX
	cI = bX
	dA = ki
	cJ = C
	bC = fY
	bY = bW
	bD = fW
	a4 = j9
	goto I
bY:
	ka = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	bX = ka
	goto h
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if eL&1 == 0 {
		bX = eM
		goto h
	}
	if eM == 0 {
		goto b0
	}
	dz = eM
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+55)))
	if kc&3 == 2 {
		bX = dz
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	if fZ != 0 {
		dz = fZ
		goto b1
	}
	bX = 0
	goto h
b0:
	bX = 0
	goto h
J:
	if dA != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = dA
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+40)))
	f2 = kk & 4128
	if f2 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f2
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bD)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(km)+33)))
	kn = base.B2i32(f3&128 == 0)
	if f3&128 == 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = kn
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	f4 = a3 & 147
	if f4 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f4
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+12)))
	f5 = ko & 16
	if f5 != 0 {
		O = a2
		a5 = a3
		a6 = bz
		a7 = f5
		a8 = bA
		a9 = bB
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	bZ = int32(*(*int16)(unsafe.Add(a, uint32(bY)+38)))
	if 11 <= bZ {
		goto b2
	}
	gc = 0
b3:
	as = base.I32_extend16_s(gc)
	dB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	kq = base.B2i32(dB <= 0)
	if dB <= 0 {
		O = a2
		a5 = eN
		a6 = bZ
		a7 = kq
		a8 = dB
		a9 = as
		ba = aU
		bb = aV
		bc = aW
		bd = aX
		be = aY
		bf = aZ
		bg = a0
		bh = a1
		bx = bw
		goto c
	}
	if as < -6 {
		goto b4
	}
	gd = 44
b5:
	ge = bZ + as
	gf = 43 - as
	gg = gf
	gh = eN
	gi = bZ
	cK = as + base.B2i32(uint32(as) < 93)
	b0 = eN + dB*48
	b1 = as
	cL = ge + 28
	cM = gd
	cN = ge - 25
	cO = gf + 17946768
	cP = base.B2i32(as < 12)
	cQ = as + 17946725
	cR = base.B2i32(74 < uint32(as))
	goto K
b2:
	jk = base.I64_extend_i32_s(bZ)
	f6 = 40
	if 256 <= uint32(bZ) {
		goto b6
	}
	eO = f6
	eF = jk
b7:
	if 16 <= uint64(eF) {
		goto b8
	}
	gb = eO
	jn = eF
b9:
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(jn)&7<<1)+uint32(_consts[33]))))
	gc = gb + kp - 43
	goto b3
b6:
	f7 = f6
	fH = jk
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int64(uint64(fH) >> 4)
	f8 = f7 + 40
	if 4095 < uint64(fH) {
		f7 = f8
		fH = jl
		goto ca
	}
	eO = f8
	eF = jl
	goto b7
b8:
	f9 = eO
	fI = eF
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = int64(uint64(fI) >> 1)
	ga = f9 + 10
	if 31 < uint64(fI) {
		f9 = ga
		fI = jm
		goto cb
	}
	gb = ga
	jn = jm
	goto b9
b4:
	gd = 43
	goto b5
M:
	nQ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	gm = F + 32
	nR = *(*int64)(unsafe.Add(a, uint32(gm)))
	jp = nQ & nR
	eP = 0
	cS = gm
	dC = base.B2i32(jp != 0)
	eG = jp
	goto N
O:
	if dC != 0 {
		b3 = eP
		cW = dC
		dv = eG
		goto t
	}
	N = 0
	gn = *(*int32)(unsafe.Add(a, uint32(F)+20))
	kt = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if gn != kt {
		J = N
		goto b
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if ku&130 == 0 {
		J = N
		goto b
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+12)))
	if gp&88 == 0 {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gr&3 == 0 {
		J = N
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(gq)+36))
	if kv != gn {
		J = N
		goto b
	}
	if gp&24 == 0 {
		goto x
	}
	if gr&2 != 0 {
		J = N
		goto b
	}
x:
	nS = *(*int64)(unsafe.Add(a, uint32(F)+32))
	if nS&0 != 0 {
		J = N
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if eQ < 0 {
		J = N
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(kw+eQ*12)+5)))
	gt = *(*int32)(unsafe.Add(a, uint32(F)))
	kx = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	m.StepsLeft = b - 1
	cT = Fn2391(m, kx)
	a = m.M
	b = m.StepsLeft
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+16))
	if gu != 0 {
		goto cc
	}
	if cT == 0 {
		goto i
	}
	eS = cT
cd:
	if eS < 66 {
		goto i
	}
	if eS != 66 {
		goto ce
	}
	if eR != 66 {
		J = N
		goto b
	}
i:
	gx = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	if gx != 0 {
		goto cf
	}
cg:
	eU = 1
y:
	J = eU
b:
	kD = base.B2i32(J == 0)
	if J == 0 {
		b3 = N
		cW = kD
		dv = eG
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 0
	gB = 1
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = gB
	*(*uint16)(unsafe.Add(a, uint32(D)+24)) = uint16(gB)
	kE = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(kE))) = F
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+43)))
	if kF != 2 {
		goto ch
	}
ci:
	gC = cN
cj:
	kH = 43
	*(*uint16)(unsafe.Add(a, uint32(D)+22)) = uint16(kH)
	eV = base.I32_extend16_s(gC)
	eW = 0
	kI = base.B2i32(eW < eV)
	if eW < eV {
		goto ck
	}
	gD = eW
cl:
	*(*uint16)(unsafe.Add(a, uint32(D)+18)) = uint16(gD)
	if 43 <= b1 {
		goto cm
	}
	if cP != 0 {
		cV = cM
		goto p
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cV = kK + 43
p:
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 16384
	*(*uint16)(unsafe.Add(a, uint32(D)+20)) = uint16(cV)
	nT = *(*int64)(unsafe.Add(a, uint32(cS)))
	jq = nT | eE
	*(*int64)(unsafe.Add(a, uint32(D))) = jq
	eX = cV
	eY = kI
	fJ = jq
	goto P
cc:
	m.StepsLeft = b - 1
	dD = Fn2391(m, gu)
	a = m.M
	b = m.StepsLeft
	if cT < 65 {
		goto z
	}
	if dD < 65 {
		goto z
	}
	gv = 67
	if base.B2i32(uint32(cT) < uint32(gv))&base.B2i32(uint32(dD) < uint32(gv)) != 0 {
		goto i
	}
	if 66 < eR {
		goto i
	}
	J = N
	goto b
z:
	if dD < 65 {
		goto cn
	}
	gw = dD
co:
	eS = gw | 64
	goto cd
cn:
	gw = cT
	goto co
ce:
	if 66 < eR {
		goto i
	}
	J = N
	goto b
cf:
	b2 = gx
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(b2)+50)))
	if gy == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	cU = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*int16)(unsafe.Add(a, uint32(cU+ky))))
	if kz == eQ {
		goto cr
	}
	gz = cU + 2
	if gy<<1 != gz {
		cU = gz
		goto cq
	}
q:
	gA = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if gA != 0 {
		b2 = gA
		goto cp
	}
	goto cg
cr:
	eT = 0
	if cU == eT {
		eU = eT
		goto y
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+55)))
	if kA&128 == 0 {
		goto q
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kC = int32(*(*int16)(unsafe.Add(a, uint32(kB+cU+2))))
	if kC <= 20 {
		goto q
	}
	eU = eT
	goto y
ch:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+29)))
	if kG&64 == 0 {
		gC = cL
		goto cj
	}
	goto ci
ck:
	gD = eV
	goto cl
cm:
	if cR != 0 {
		cV = cK
		goto p
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cV = b1 + kJ
	goto p
Q:
	m.StepsLeft = b - 1
	kM = Fn2574(m, aT, D)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		T = aT
		aq = eE
		U = eX
		V = F
		W = D
		X = cI
		Y = cS
		Z = cK
		aa = cJ
		ab = b0
		ac = b1
		ad = bC
		ae = bY
		af = bD
		ag = cL
		ah = cM
		ai = a4
		aj = cN
		ak = eY
		al = cO
		am = cP
		an = cQ
		ao = cR
		ar = fJ
		ap = 0
		goto a
	}
	gF = kM
	goto R
S:
	if b3 != 0 {
		O = b3
		a5 = F
		a6 = cS
		a7 = cK
		a8 = b0
		a9 = b1
		ba = cL
		bb = cM
		bc = cN
		bd = cW
		be = cO
		bf = cP
		bg = cQ
		bh = cR
		bx = dv
		goto c
	}
	dE = F + 48
	gG = base.B2i32(uint32(dE) < uint32(b0))
	if uint32(dE) < uint32(b0) {
		gj = b3
		F = dE
		gk = gG
		gl = cW
		jo = dv
		goto L
	}
	gH = dE
	gI = gG
	goto T
U:
	if O != 0 {
		cD = O
		cE = cJ
		goto g
	}
	kQ = base.B2i32(cI == 0)
	if cI == 0 {
		cD = O
		cE = cJ
		goto g
	}
	kR = base.B2i32(a4 == bD+80)
	if a4 == bD+80 {
		goto cs
	}
	gJ = 0
ct:
	gK = kR
	gL = kQ
	gM = 1
	gN = gJ
	goto V
cs:
	gJ = a4
	goto ct
X:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cZ = gQ
	dF = base.B2i32(gQ == 0)
	goto Y
Z:
	if dF != 0 {
		e0 = cZ
		bF = eZ
		b6 = dF
		goto u
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	b5 = kV
	c0 = kU
	goto aa
ab:
	m.StepsLeft = b - 1
	kX = Fn2575(m, c0, b5, i, cZ)
	a = m.M
	b = m.StepsLeft
	gR = 1
	kY = m.G1
	if kY == gR {
		T = k
		aq = t
		U = cZ
		V = b5
		W = d
		X = c
		Y = bi
		Z = c0
		aa = e
		ab = bE
		ac = cX
		ad = f
		ae = h
		af = g
		ag = cY
		ah = bj
		ai = i
		aj = j
		ak = l
		al = b4
		am = bk
		an = bl
		ao = bm
		ar = L
		ap = gR
		goto a
	}
	dG = kX
	goto ac
ad:
	if dG != 0 {
		e0 = dG
		bF = b5
		b6 = c0
		goto u
	}
	el = k
	eH = t
	bv = 0
	em = b5
	en = d
	eo = c
	ep = bi
	bV = e
	eq = bE
	er = cX
	du = f
	es = h
	et = g
	eu = cY
	ev = v
	ew = bj
	ex = i
	ey = j
	ez = l
	eA = b4
	eB = bk
	eC = bl
	eD = bm
	eI = L
	goto o
ae:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if k1&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = t
		dH = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(dH)
		k2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		gS = int32(*(*uint16)(unsafe.Add(a, uint32(k2))))
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = dH
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
		*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(gS)
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = dH
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(dH)
		k3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
		dI = k3 & 4
		dJ = 1
		A = gS
		goto af
	}
	el = k
	eH = t
	bv = 0
	em = bF
	en = d
	eo = c
	ep = bi
	bV = e
	eq = bE
	er = cX
	du = f
	es = h
	et = g
	eu = cY
	ev = v
	ew = bj
	ex = i
	ey = j
	ez = l
	eA = b4
	eB = bk
	eC = bl
	eD = bm
	eI = L
	goto o
ag:
	if dI != 0 {
		bM = dI
		bN = bF
		G = bi
		bO = b6
		z = bE
		n = dJ
		x = bj
		o = b4
		p = bk
		q = bl
		r = bm
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	k6 = base.B2i32(bG == 0)
	if bG == 0 {
		bM = k6
		bN = bF
		G = bi
		bO = b6
		z = bE
		n = dJ
		x = bj
		o = bG
		p = bk
		q = bl
		r = bm
		goto f
	}
	gT = 1
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	gU = base.B2i32(dK <= 0)
	if dK <= 0 {
		bM = gU
		bN = bF
		G = bi
		bO = b6
		z = dK
		n = gT
		x = bj
		o = bG
		p = bk
		q = bl
		r = bm
		goto f
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gV = gU
	gW = dK
	gX = gT
	gY = 0
	bH = bG
	bn = k7
	bI = bG + 8
	goto ah
aj:
	g1 = *(*int32)(unsafe.Add(a, uint32(bI+bo<<4)))
	dL = base.B2i32(g1 == 0)
	dM = g1
	goto ak
al:
	if dL != 0 {
		bK = dL
		bp = c1
		bq = dM
		br = e1
		av = at
		bL = b7
		bs = au
		goto e
	}
	P = dM
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g2 = base.B2i32(e2&532480 == 0)
	if e2&532480 == 0 {
		goto cv
	}
	if e2&524288 != 0 {
		goto cw
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	g3 = base.B2i32(e3 != 114)
	if e3 != 114 {
		g5 = e3
		dN = g3
		goto A
	}
	g4 = g3
	e4 = P + 12
cx:
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if e5 != 0 {
		P = e5
		goto cu
	}
	bK = e4
	bp = c1
	bq = e5
	br = g4
	av = at
	bL = b7
	bs = au
	goto e
A:
	switch g5&255 - 168 {
	case 0, 2:
		goto cy
	default:
	}
cz:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lh = base.B2i32(b9 == 0)
	if b9 == 0 {
		bK = lh
		bp = b9
		bq = P
		br = dN
		av = at
		bL = b7
		bs = au
		goto e
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	ha = base.B2i32(dR == 0)
	if dR == 0 {
		bK = dR
		bp = b9
		bq = P
		br = ha
		av = at
		bL = b7
		bs = au
		goto e
	}
	hb = dR
	hc = b9
	c3 = P
	hd = ha
	he = 0
	c4 = b9 + 8
	goto am
cv:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	g5 = lb
	dN = g2
	goto A
cw:
	la = *(*int32)(unsafe.Add(a, uint32(P)+20))
	g4 = g2
	e4 = la + 8
	goto cx
cy:
	lc = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if bn != lc {
		goto cz
	}
	b8 = 0
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(P)+32)))
	ld = base.B2i32(c2 < b8)
	if c2 < b8 {
		bM = ld
		bN = c1
		G = c2
		bO = dN
		z = at
		n = b8
		x = bo
		o = bH
		p = bn
		q = au
		r = bI
		goto f
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	le = base.B2i32(dO == 0)
	if dO == 0 {
		bK = le
		bp = dO
		bq = c2
		br = dN
		av = at
		bL = b8
		bs = au
		goto e
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = c2 & 65535
	dQ = lf
	e6 = dO
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	lg = base.B2i32(dP == g6)
	if dP == g6 {
		bM = dQ
		bN = e6
		G = dP
		bO = lg
		z = at
		n = b8
		x = bo
		o = bH
		p = bn
		q = au
		r = bI
		goto f
	}
	g7 = dQ + 2
	e7 = e6 - 1
	g8 = 0
	g9 = base.B2i32(e7 == g8)
	if g9 == g8 {
		dQ = g7
		e6 = e7
		goto cA
	}
	bK = g7
	bp = e7
	bq = dP
	br = g9
	av = at
	bL = b8
	bs = au
	goto e
ao:
	hh = bJ << 1
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(hh+lj))))
	fa = hh
	dS = base.B2i32(lk != 65534)
	goto ap
aq:
	if dS != 0 {
		c7 = e8
		fg = fa
		hl = dS
		fh = e9
		goto aw
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c4+bJ<<4)))
	dT = c3
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+5)))
	if lm&32 == 0 {
		hj = dT
		goto cC
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	if hi != 0 {
		dT = hi
		goto cB
	}
	hj = 0
cC:
	fc = 0
	if fb == fc {
		fe = fb
		ff = fc
		goto B
	}
	c5 = fb
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+5)))
	if ln&32 == 0 {
		fe = c5
		ff = c5
		goto B
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if fd != 0 {
		c5 = fd
		goto cD
	}
	fe = fd
	ff = 0
B:
	dU = hj
	dV = fe
	c6 = ff
	dW = fc
	goto ar
as:
	m.StepsLeft = b - 1
	lp = Fn2471(m, 0, dU, c6, bn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		T = k
		aq = t
		U = dU
		V = dV
		W = d
		X = c
		Y = c3
		Z = c6
		aa = e
		ab = bJ
		ac = dW
		ad = f
		ae = h
		af = g
		ag = A
		ah = bo
		ai = i
		aj = j
		ak = l
		al = bH
		am = bn
		an = c4
		ao = bI
		ar = L
		ap = 2
		goto a
	}
	dX = lp
	goto at
au:
	ls = base.B2i32(dX == 0)
	if dX == 0 {
		bM = ls
		bN = dV
		G = c3
		bO = c6
		z = bJ
		n = dW
		x = bo
		o = bH
		p = bn
		q = c4
		r = bI
		goto f
	}
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	hk = lt
	goto av
ax:
	dY = bJ + 1
	hm = base.B2i32(uint32(dY) < uint32(c7&65535))
	if uint32(dY) < uint32(c7&65535) {
		e8 = c7
		hf = fg
		hg = hm
		bJ = dY
		e9 = fh
		goto an
	}
	hn = hm
	ho = dY
	goto ay
az:
	lw = *(*int32)(unsafe.Add(a, uint32(bH)))
	hp = lw
	goto aA
aB:
	fi = 1
	dZ = bo + fi
	hq = base.B2i32(dZ < av)
	if dZ < av {
		gZ = hq
		c1 = bp
		g0 = bq
		e1 = br
		at = av
		b7 = fi
		bo = dZ
		au = bs
		goto ai
	}
	hr = hq
	hs = fi
	ht = dZ
	goto aC
aD:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hv = 3
	fj = hu
	c8 = base.B2i32(hu&hv != hv)
	s = base.I32_extend16_s(A)
	goto aE
aF:
	if c8 != 0 {
		fq = fj
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 256
	lA = s + 16
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(lA)
	if n != 0 {
		goto cE
	}
	fk = j
cF:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(fk)
	fl = fk
	goto aG
cE:
	fk = 0
	goto cF
aH:
	m.StepsLeft = b - 1
	Fn2576(m, i, d, s)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		T = k
		aq = t
		U = fl
		V = c8
		W = d
		X = c
		Y = G
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = L
		ap = 3
		goto a
	}
	goto aI
aJ:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+13)))
	hx = 0
	fm = base.B2i32(hw&4 == hx)
	if fm == hx {
		goto cG
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	fp = lH & 4
	if fp != 0 {
		iW = k
		ju = t
		iX = fp
		iY = fm
		fF = d
		iZ = c
		i0 = G
		i1 = s
		i2 = e
		i3 = z
		i4 = n
		i5 = f
		i6 = h
		i7 = g
		i8 = A
		i9 = v
		ja = x
		jb = i
		jc = j
		jd = l
		je = o
		jf = p
		jg = q
		jh = r
		jv = L
		goto bI
	}
	bS = k
	cG = t
	ck = fp
	cl = fm
	bt = d
	cm = c
	cn = G
	bT = s
	bU = e
	co = z
	cp = n
	cq = f
	cr = h
	cs = g
	ct = A
	cu = v
	cv = x
	cw = i
	cx = j
	cy = l
	cz = o
	cA = p
	cB = q
	cC = r
	cH = L
	goto m
cG:
	if hw&64 != 0 {
		goto cH
	}
cI:
	lF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+5)))
	fo = lG & 32
	if fo != 0 {
		bS = k
		cG = t
		ck = fn
		cl = fo
		bt = d
		cm = c
		cn = G
		bT = s
		bU = e
		co = z
		cp = n
		cq = f
		cr = h
		cs = g
		ct = A
		cu = v
		cv = x
		cw = i
		cx = j
		cy = l
		cz = o
		cA = p
		cB = q
		cC = r
		cH = L
		goto m
	}
	hy = *(*int32)(unsafe.Add(a, uint32(fn)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hy
	bS = k
	cG = t
	ck = hy
	cl = fo
	bt = d
	cm = c
	cn = G
	bT = s
	bU = e
	co = z
	cp = n
	cq = f
	cr = h
	cs = g
	ct = A
	cu = v
	cv = x
	cw = i
	cx = j
	cy = l
	cz = o
	cA = p
	cB = q
	cC = r
	cH = L
	goto m
cH:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = lE | 33554432
	goto cI
aL:
	fr = fq
	goto aM
aN:
	if fr != 0 {
		nU = *(*int64)(unsafe.Add(a, uint32(c)+64))
		nV = *(*int64)(unsafe.Add(a, uint32(f)+24))
		jr = nU & nV
		*(*int64)(unsafe.Add(a, uint32(e))) = jr
		hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
		hA = 0
		d0 = hA
		d1 = hz
		d2 = base.B2i32(hz == hA)
		dw = jr
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	ce = 576
	de = c8
	df = G
	dx = L
	goto k
aP:
	if d2 != 0 {
		c9 = d0
		bP = d2
		E = dw
		goto v
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	fs = lL & 32
	if fs != 0 {
		c9 = d0
		bP = fs
		E = dw
		goto v
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = lM
	ft = fs
	goto aQ
aR:
	hB = 0
	m.StepsLeft = b - 1
	Fn2532(m, d3, c, d1, e, hB, hB)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		T = k
		aq = t
		U = d3
		V = d1
		W = d
		X = c
		Y = ft
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = dw
		ap = 4
		goto a
	}
	goto aS
aT:
	nW = *(*int64)(unsafe.Add(a, uint32(e)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if lQ&88 != 0 {
		goto cJ
	}
	hC = l
cK:
	hD = hC
	js = nW
	goto aU
cJ:
	hC = 0
	goto cK
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 512
	d4 = base.B2i32(E == int64(-9223372036854775807-1))
	goto aW
aX:
	if d4 != 0 {
		cb = c9
		fv = d4
		dd = bP
		goto w
	}
	d5 = base.B2i32(E != 0)
	goto aY
aZ:
	if d5 != 0 {
		ca = c9
		hH = d5
		hI = bP
		goto a4
	}
	d6 = 576
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	lU = base.B2i32(hE&128 == 0)
	if hE&128 == 0 {
		ce = d6
		de = lU
		df = bP
		dx = E
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if hF != 0 {
		ce = d6
		de = hF
		df = bP
		dx = E
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[34]))
	hG = base.B2i32(d7 == 0)
	if d7 == 0 {
		dg = d6
		dh = d7
		Q = hG
		dy = E
		goto l
	}
	da = d6
	d8 = d7
	db = hG
	goto a0
a1:
	m.StepsLeft = b - 1
	lW = m.T0[d8].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		T = k
		aq = t
		U = da
		V = d8
		W = d
		X = c
		Y = db
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = E
		ap = 5
		goto a
	}
	dc = lW
	goto a2
a3:
	if dc != 0 {
		ce = da
		de = dc
		df = db
		dx = E
		goto k
	}
	dg = da
	dh = dc
	Q = db
	dy = E
	goto l
a5:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	hJ = 0
	d9 = base.B2i32(fu&2048 == hJ)
	if d9 == hJ {
		goto cL
	}
cM:
	hK = base.B2i32(ca == 0)
	if ca == 0 {
		dg = ca
		dh = hK
		Q = d9
		dy = E
		goto l
	}
	hL = hK
	hM = d9
	goto a6
cL:
	l2 = base.B2i32(fu&1024 == 0)
	if fu&1024 == 0 {
		cb = ca
		fv = l2
		dd = d9
		goto w
	}
	goto cM
a7:
	l4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ea = l4
	goto a8
a9:
	eb = 0
	l6 = m.G1
	if l6 == 2 {
		goto cN
	}
	hN = eb
	hO = eb
	hP = eb
cO:
	me = m.G1
	if me == 2 {
		goto cP
	}
	hQ = eb
cQ:
	ml = m.G1
	if ml == 0 {
		goto cR
	}
	hU = g
	B = hN
	fx = hO
	cc = hP
cS:
	mn = m.G1
	if mn == 0 {
		goto cT
	}
cU:
	ms = m.G1
	hY = 0
	if base.B2i32(ms == hY)|base.B2i32(hQ == hY) != 0 {
		goto cV
	}
cW:
	mv = m.G1
	if mv == 0 {
		goto cX
	}
	h1 = cc
cY:
	ec = h1
r:
	my = m.G1
	if my == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	mI = m.G1
	if mI == 1 {
		T = k
		aq = t
		U = cb
		V = ea
		W = d
		X = c
		Y = dd
		Z = s
		aa = e
		ab = z
		ac = n
		ad = f
		ae = h
		af = g
		ag = A
		ah = x
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = E
		ap = 6
		goto a
	}
	cd = h2
	goto ba
cN:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 12
	ma = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(fw)))
	mc = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	md = *(*int32)(unsafe.Add(a, uint32(fw)+8))
	hN = mb
	hO = md
	hP = mc
	goto cO
c0:
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = 0
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 4
	mE = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = B
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = fx
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 12
	h2 = 0
	goto C
cP:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	hQ = mk
	goto cQ
cR:
	mm = m.G0
	hR = mm - 48
	m.G0 = hR
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hU = base.B2i32(hT == hS)
	B = hR
	fx = hT
	cc = hS
	goto cS
cT:
	if hU != 0 {
		ec = cc
		goto r
	}
	if cb != 0 {
		goto s
	}
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if mo&2048 != 0 {
		goto s
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if hV == 0 {
		ec = cc
		goto r
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = mp
	hW = hV
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = int32(*(*int16)(unsafe.Add(a, uint32(fy))))
	if 63 <= mq {
		goto s
	}
	hX = hW - 1
	if hX != 0 {
		fy = fy + 2
		hW = hX
		goto c1
	}
	ec = cc
	goto r
s:
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = fK
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = ea
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = fK
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1242
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1193
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = B + 32
	mr = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+44)) = uint16(mr)
	goto cU
cV:
	m.StepsLeft = b - 1
	mt = Fn2159(m, B, fx)
	a = m.M
	b = m.StepsLeft
	mu = m.G1
	if mu == 1 {
		goto c0
	}
	goto cW
cX:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+44)))
	if mw != 0 {
		goto c2
	}
	hZ = 64
c3:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+45)))
	if mx != 0 {
		goto c4
	}
	h0 = hZ
c5:
	h1 = h0
	goto cY
c2:
	hZ = 67108864
	goto c3
c4:
	h0 = 0
	goto c5
cZ:
	m.G0 = B + 48
	h2 = ec
	goto C
bb:
	mK = base.B2i32(cd == 0)
	if cd == 0 {
		dg = cd
		dh = mK
		Q = dd
		dy = E
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h4 = h3 | cd
	h5 = h3
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ce
	goto be
bf:
	if n == 0 {
		di = j
		dj = Q
		goto n
	}
	aw = 0
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if mN&128 != 0 {
		di = aw
		dj = Q
		goto n
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if mO != 0 {
		di = aw
		dj = Q
		goto n
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if mP&2 != 0 {
		di = aw
		dj = Q
		goto n
	}
	by = *(*int64)(unsafe.Add(a, uint32(e)))
	mQ = base.B2i32(by != 0)
	if by != 0 {
		I = k
		aO = t
		aS = aw
		ax = mQ
		ay = d
		R = c
		az = Q
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	h6 = mR & 4
	if h6 != 0 {
		I = k
		aO = t
		aS = aw
		ax = h6
		ay = d
		R = c
		az = Q
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(h)+40)))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	mS = base.B2i32(bQ <= h7)
	if bQ <= h7 {
		I = k
		aO = t
		aS = aw
		ax = mS
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	h8 = mT & 4
	if h8 != 0 {
		I = k
		aO = t
		aS = aw
		ax = h8
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	mU = base.B2i32(h9 == 0)
	if h9 == 0 {
		I = k
		aO = t
		aS = aw
		ax = mU
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	mV = *(*int32)(unsafe.Add(a, uint32(g)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+120)))
	ia = mX & 32
	if ia != 0 {
		I = k
		aO = t
		aS = aw
		ax = ia
		ay = d
		R = c
		az = bQ
		bu = s
		aA = e
		aB = z
		aC = n
		S = f
		K = h
		aD = g
		aE = A
		aF = v
		aG = x
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = by
		goto d
	}
	di = aw
	dj = bQ
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(di)
	mY = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	mZ = int32(*(*int16)(unsafe.Add(a, uint32(h)+40)))
	m0 = base.I32_div_s(mY*15, mZ)
	ib = A + m0 + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(ib)
	jt = *(*int64)(unsafe.Add(a, uint32(e)))
	ed = ib
	ee = base.B2i32(jt == 0)
	ef = dj
	cF = jt
	goto bg
bh:
	if ee != 0 {
		fE = ed
		do = ee
		dp = ef
		dq = z
		dr = n
		ds = A
		dt = x
		goto bD
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	eg = base.B2i32(m2 <= 0)
	fA = s + 16
	goto bi
bj:
	if eg != 0 {
		ch = ed
		iG = eg
		iH = ef
		aQ = fA
		iI = n
		iJ = A
		iK = x
		goto bA
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ic = 12
	id = 0
	eh = m4
	goto bk
bm:
	m6 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ii = m6 + cf
	ij = *(*int32)(unsafe.Add(a, uint32(ii-12)))
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = fL
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = fL
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = fL
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 1239
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = eh
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = e + 88
	dm = ij
	cg = ii
	ei = base.B2i32(ij == 0)
	goto bn
bo:
	if ei != 0 {
		im = dm
		in = ei
		goto bu
	}
	dn = e + 96
	goto bp
bq:
	m.StepsLeft = b - 1
	m9 = Fn1843(m, dn, dm)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		T = k
		aq = t
		U = cf
		V = dm
		W = d
		X = c
		Y = cg
		Z = s
		aa = e
		ab = dk
		ac = dl
		ad = f
		ae = h
		af = g
		ag = dn
		ah = eh
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = cF
		ap = 7
		goto a
	}
	ik = m9
	goto br
bs:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if fB != 0 {
		iA = cf
		iB = fB
		iC = dk
		iD = dl
		iE = dn
		goto bx
	}
	il = fB
	goto bt
bv:
	io = cf + 48
	fC = int32(*(*int16)(unsafe.Add(a, uint32(cg-4))))
	ip = base.B2i32(fC <= 0)
	if fC <= 0 {
		goto c6
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if nd&130 != 0 {
		goto c7
	}
	iq = -1
c8:
	ir = iq
c9:
	is = ir + dk
	ej = dl + 1
	it = *(*int32)(unsafe.Add(a, uint32(g)+92))
	iu = base.B2i32(ej < it)
	if ej < it {
		cf = io
		ie = iu
		ig = cg
		dk = is
		dl = ej
		ih = ip
		goto bl
	}
	iv = io
	iw = iu
	ix = is
	iy = ej
	iz = ip
	goto bw
c6:
	ir = fC
	goto c9
c7:
	iq = -20
	goto c8
by:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	iF = nf
	goto bz
bB:
	H = base.I32_extend16_s(ch)
	aR = base.I32_extend16_s(aQ)
	iL = base.B2i32(H < aR)
	if iL == 0 {
		goto da
	}
	if H+49 < aR {
		goto db
	}
	if H+31 < aR {
		goto dc
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aR-H)+uint32(_consts[36]))))
	bR = aQ + ni
	ci = H
	cj = aQ
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(bR)
	iN = bR
	iO = ci
	iP = aR
	iQ = cj
	iR = iL
	goto bC
da:
	nh = base.B2i32(aR+49 < H)
	if aR+49 < H {
		bR = ch
		ci = H
		cj = nh
		goto j
	}
	fD = base.B2i32(H <= aR+31)
	if fD != 0 {
		iM = int32(*(*uint8)(unsafe.Add(a, uint32(H-aR)+uint32(_consts[36]))))
		bR = iM + ch
		ci = iM
		cj = fD
		goto j
	}
	bR = ch + 1
	ci = H
	cj = fD
	goto j
db:
	bR = aQ
	ci = H
	cj = aQ
	goto j
dc:
	bR = aQ + 1
	ci = H
	cj = aQ
	goto j
bE:
	m.StepsLeft = b - 1
	Fn2576(m, i, d, s)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		T = k
		aq = t
		U = fE
		V = do
		W = d
		X = c
		Y = dp
		Z = s
		aa = e
		ab = dq
		ac = dr
		ad = f
		ae = h
		af = g
		ag = ds
		ah = dt
		ai = i
		aj = j
		ak = l
		al = o
		am = p
		an = q
		ao = r
		ar = cF
		ap = 8
		goto a
	}
	goto bF
bG:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if nm&16 == 0 {
		goto dd
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	nn = base.B2i32(iS == 0)
	if iS != 0 {
		*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(s)
		I = k
		aO = t
		aS = nn
		ax = do
		ay = d
		R = c
		az = dp
		bu = s
		aA = e
		aB = dq
		aC = dr
		S = f
		K = h
		aD = g
		aE = ds
		aF = v
		aG = dt
		aH = i
		aI = j
		aJ = l
		aK = o
		aL = p
		aM = q
		aN = r
		aP = cF
		goto d
	}
dd:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	iU = base.B2i32(iT&4 == 0)
	if iT&4 == 0 {
		bS = k
		cG = t
		ck = iU
		cl = do
		bt = d
		cm = c
		cn = dp
		bT = s
		bU = e
		co = dq
		cp = dr
		cq = f
		cr = h
		cs = g
		ct = ds
		cu = v
		cv = dt
		cw = i
		cx = j
		cy = l
		cz = o
		cA = p
		cB = q
		cC = r
		cH = cF
		goto m
	}
	iV = iU
	goto bH
bJ:
	np = 0
	*(*uint16)(unsafe.Add(a, uint32(fF)+22)) = uint16(np)
	goto bK
bL:
	m.StepsLeft = b - 1
	nr = Fn2574(m, bS, bt)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		T = bS
		aq = cG
		U = ck
		V = cl
		W = bt
		X = cm
		Y = cn
		Z = bT
		aa = bU
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = ct
		ah = cv
		ai = cw
		aj = cx
		ak = cy
		al = cz
		am = cA
		an = cB
		ao = cC
		ar = cH
		ap = 9
		goto a
	}
	ek = nr
	goto bM
bN:
	*(*uint16)(unsafe.Add(a, uint32(bt)+22)) = uint16(bT)
	if ek != 0 {
		cD = ek
		cE = bU
		goto g
	}
	goto bO
bP:
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(nv)
	goto bQ
bR:
	m.StepsLeft = b - 1
	nx = Fn2577(m, I, S, R, 0)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		T = I
		aq = aO
		U = aS
		V = ax
		W = ay
		X = R
		Y = az
		Z = bu
		aa = aA
		ab = aB
		ac = aC
		ad = S
		ae = K
		af = aD
		ag = aE
		ah = aG
		ai = aH
		aj = aI
		ak = aJ
		al = aK
		am = aL
		an = aM
		ao = aN
		ar = aP
		ap = 10
		goto a
	}
	fG = nx
	goto bS
bT:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if nA != 1 {
		el = I
		eH = aO
		bv = fG
		em = ax
		en = ay
		eo = R
		ep = az
		bV = aA
		eq = aB
		er = aC
		du = S
		es = K
		et = aD
		eu = aE
		ev = aF
		ew = aG
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		eC = aM
		eD = aN
		eI = aP
		goto o
	}
	nB = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = nB | 256
	goto bU
bV:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(du)+13)))
	ji = nD & 3
	if ji != 0 {
		cD = bv
		cE = bV
		goto g
	}
	if bv != 0 {
		cD = bv
		cE = bV
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	if jj != 0 {
		k = el
		t = eH
		gO = bv
		eZ = em
		d = en
		c = jj
		bi = ep
		gP = ji
		e = bV
		bE = eq
		cX = er
		f = du
		h = es
		g = et
		cY = eu
		v = ev
		bj = ew
		i = ex
		j = ey + 1
		l = ez
		b4 = eA
		bk = eB
		bl = eC
		bm = eD
		L = eI
		goto W
	}
	goto bW
bX:
	m.G0 = cE + 128
	m.StepsLeft = b
	return cD
}
func Fn3090(m *base.Module, l0 int32, l1 int32) int32 {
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
	kA = *(*int32)(unsafe.Add(a, _consts[37]))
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
	ll = *(*int32)(unsafe.Add(a, _consts[38]))
	cF = ll
	aI = 0
	goto cv
cw:
	m.StepsLeft = b - 1
	ln = Fn6074(m, u, cF)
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
	lt = base.B2i32(bZ == 17964976)
	if bZ == 17964976 {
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
	Fn4018(m, N, 17964976)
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
	if cG == 17964976 {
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
	Fn4018(m, N, 17964976)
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
	if cH == 17964976 {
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
	Fn4018(m, N, 17964976)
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
	lO = base.B2i32(b0 == 17964976)
	if b0 == 17964976 {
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
	Fn4018(m, N, 17964976)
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
	lX = Fn6816(m, cI, aa, b1, b2)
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
	Fn4019(m, b3, 16823512)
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
	mn = Fn5900(m, aT)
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
	mx = Fn5900(m, T)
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
	mS = *(*int32)(unsafe.Add(a, _consts[39]))
	cW = mS
	cX = g5 ^ b7 - g5
	goto dH
dI:
	eV = 1
	m.StepsLeft = b - 1
	mU = Fn3251(m, cW, eV, eV)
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
	nf = Fn6817(m, bu, b9, b8, H, S, F, hf)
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
	nl = *(*int32)(unsafe.Add(a, _consts[13]))
	e1 = ni
	c0 = nl
	e2 = e0
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn3992(m, c0, 16884143, e)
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
	nt = Fn6817(m, ca, c4, e3, cb, S, F, cc)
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
	of = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	hA = *(*int32)(unsafe.Add(a, _consts[41]))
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
	oa = Fn4459(m, ci, by, db, hD, dc, ff)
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
	Fn4460(m, ay)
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
	hW = *(*int32)(unsafe.Add(a, _consts[41]))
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
	oZ = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	oU = Fn4459(m, dk, dh, di, h1, dj, fo)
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
	Fn4460(m, az)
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
	pf = Fn4536(m, 0, 4)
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
	pl = Fn3088(m, K, P, V, cl)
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
	pV = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	iq = *(*int32)(unsafe.Add(a, _consts[41]))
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
	pQ = Fn4459(m, co, bG, dr, it, ds, fs)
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
	Fn4460(m, aA)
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
	iL = *(*int32)(unsafe.Add(a, _consts[41]))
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
	qF = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	qA = Fn4459(m, dA, dx, dy, iQ, dz, fB)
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
	Fn4460(m, aB)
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
	qV = Fn4536(m, i7, 4)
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
	Fn4466(m, aC, cq)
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
	q9 = Fn3062(m, dM, k)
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
	Fn4466(m, g, bN)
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
	Fn4466(m, g, bO)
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
	rA = Fn5900(m, d9)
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
	rK = *(*int32)(unsafe.Add(a, _consts[14]))
	f3 = rK
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3992(m, f3, 16836381, 0)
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
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	jN = Fn4591(m, 24)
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
	jU = Fn4591(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42]))) = 0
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
	kf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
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
	Fn9752(m, 16981889, 16908617, 108, 16851544)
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
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 24584
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 8
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = j
	m.StepsLeft = b - 1
	Fn9861(m, j)
	a = m.M
	b = m.StepsLeft
	cL = -1
	goto l
aS:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	cL = kg
	goto l
aR:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = 2
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = fp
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
	Fn9091(m, cP, cQ)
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
	k8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if k8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn9848(m, D)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = cS + 16
	bG = fJ
	goto aq
a9:
	fK = *(*int32)(unsafe.Add(a, _consts[48]))
	if fK == 0 {
		goto ba
	}
	a7 = fK
bb:
	if a7 == 0 {
		bF = a7
		goto d
	}
	la = *(*int32)(unsafe.Add(a, _consts[49]))
	if la != 0 {
		bF = a7
		goto d
	}
	lb = *(*int32)(unsafe.Add(a, uint32(a7+328)))
	m.StepsLeft = b - 1
	Fn4537(m, lb, D)
	a = m.M
	b = m.StepsLeft
	goto m
d:
	m.StepsLeft = b - 1
	lc = Fn4447(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, lc, D)
	a = m.M
	b = m.StepsLeft
	goto m
ba:
	cT = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn6627(m, c0)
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
	Fn4614(m, am)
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
	Fn9660(m, c3)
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
	nk = Fn4591(m, 48)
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
	nn = Fn4591(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 18081680
	*(*int64)(unsafe.Add(a, uint32(aO))) = 770
	gk = aO
	goto D
ci:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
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
	nF = Fn4591(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[42]))) = 0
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
	n0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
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
	Fn9752(m, 16981889, 16908617, 108, 16851544)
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
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = l
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 24584
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 8
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = l
	m.StepsLeft = b - 1
	Fn9861(m, l)
	a = m.M
	b = m.StepsLeft
	dp = -1
	goto o
dL:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	dp = n1
	goto o
dK:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))) = 2
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = gu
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
	Fn6683(m, k, bK)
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
	ok = *(*int32)(unsafe.Add(a, _consts[47]))
	if ok != 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	Fn9848(m, bL)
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
	Fn4614(m, op)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, bN)
	a = m.M
	b = m.StepsLeft
	dt = bN
	goto cv
dM:
	gz = *(*int32)(unsafe.Add(a, _consts[48]))
	if gz == 0 {
		goto dN
	}
	bc = gz
dO:
	if bc == 0 {
		bM = bc
		goto g
	}
	om = *(*int32)(unsafe.Add(a, _consts[49]))
	if om != 0 {
		bM = bc
		goto g
	}
	on = *(*int32)(unsafe.Add(a, uint32(bc+328)))
	m.StepsLeft = b - 1
	Fn4537(m, on, bL)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	m.StepsLeft = b - 1
	oo = Fn4447(m, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, oo, bL)
	a = m.M
	b = m.StepsLeft
	goto p
dN:
	dr = *(*int32)(unsafe.Add(a, _consts[41]))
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
	os = Fn4474(m, gB, 36)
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
	oy = Fn4536(m, ao, 56)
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
	oC = Fn4536(m, ao, 4)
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
	oI = Fn4536(m, W, 4)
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
	o1 = Fn4591(m, 48)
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
	o4 = Fn4591(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 18081680
	*(*int64)(unsafe.Add(a, uint32(aS))) = 770
	gL = aS
	goto G
cM:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dC
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	bf = *(*int32)(unsafe.Add(a, _consts[41]))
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
	pl = Fn4591(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42]))) = 0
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
	pG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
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
	Fn9752(m, 16981889, 16908617, 108, 16851544)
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
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = n
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 24584
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 8
	*(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = n
	m.StepsLeft = b - 1
	Fn9861(m, n)
	a = m.M
	b = m.StepsLeft
	dI = -1
	goto q
eo:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	dI = pH
	goto q
en:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = 2
	gW = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = gW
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
	Fn9091(m, dL, dM)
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
	qB = Fn6676(m, bX, bW)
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
	qI = *(*int32)(unsafe.Add(a, _consts[47]))
	if qI != 0 {
		goto eF
	}
	m.StepsLeft = b - 1
	Fn9848(m, ar)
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
	Fn4614(m, qN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, dW)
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
	hl = *(*int32)(unsafe.Add(a, _consts[48]))
	if hl == 0 {
		goto eG
	}
	bi = hl
eH:
	if bi == 0 {
		b0 = bi
		goto h
	}
	qK = *(*int32)(unsafe.Add(a, _consts[49]))
	if qK != 0 {
		b0 = bi
		goto h
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bi+328)))
	m.StepsLeft = b - 1
	Fn4537(m, qL, ar)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	m.StepsLeft = b - 1
	qM = Fn4447(m, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, qM, ar)
	a = m.M
	b = m.StepsLeft
	goto r
eG:
	dU = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9091(m, d0, d1)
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
	rt = *(*int32)(unsafe.Add(a, _consts[47]))
	if rt != 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	Fn9848(m, ag)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = d3 + 16
	ry = *(*int32)(unsafe.Add(a, uint32(as+20)))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if !(5 <= uint32(rz)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, ry)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, as)
	a = m.M
	b = m.StepsLeft
	goto dg
eY:
	hD = *(*int32)(unsafe.Add(a, _consts[48]))
	if hD == 0 {
		goto eZ
	}
	bm = hD
e0:
	if bm == 0 {
		b8 = bm
		goto i
	}
	rv = *(*int32)(unsafe.Add(a, _consts[49]))
	if rv != 0 {
		b8 = bm
		goto i
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	m.StepsLeft = b - 1
	Fn4537(m, rw, ag)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	m.StepsLeft = b - 1
	rx = Fn4447(m, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, rx, ag)
	a = m.M
	b = m.StepsLeft
	goto s
eZ:
	d4 = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9660(m, d7)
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
	Fn9660(m, eb)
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
	sR = Fn6659(m, z, 3715, hV, hV)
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
	tx = Fn4591(m, 48)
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
	tA = Fn4591(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 18081680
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
	tQ = Fn6675(m, A, cc)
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
	Fn4614(m, tT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, cd)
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
	tX = Fn4474(m, ic, 36)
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
	t3 = Fn4536(m, au, 56)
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
	t7 = Fn4536(m, au, ig)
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
	ud = Fn4536(m, Z, 4)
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
	uw = Fn4591(m, 48)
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
	uz = Fn4591(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 18081680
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
	bs = *(*int32)(unsafe.Add(a, _consts[41]))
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
	uS = Fn4591(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42]))) = 0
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
	vd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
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
	Fn9752(m, 16981889, 16908617, 108, 16851544)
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
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = y
	*(*int32)(unsafe.Add(a, uint32(y+4))) = y + 24584
	*(*int32)(unsafe.Add(a, uint32(y))) = y + 8
	*(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = y
	m.StepsLeft = b - 1
	Fn9861(m, y)
	a = m.M
	b = m.StepsLeft
	eC = -1
	goto t
g8:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	ve = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	eC = ve
	goto t
g7:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = 2
	iw = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = iw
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
	Fn9091(m, eF, eG)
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
	v8 = Fn6676(m, co, cn)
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
	wf = *(*int32)(unsafe.Add(a, _consts[47]))
	if wf != 0 {
		goto hp
	}
	m.StepsLeft = b - 1
	Fn9848(m, aw)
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
	Fn4614(m, wk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, eQ)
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
	iV = *(*int32)(unsafe.Add(a, _consts[48]))
	if iV == 0 {
		goto hq
	}
	bv = iV
hr:
	if bv == 0 {
		cr = bv
		goto j
	}
	wh = *(*int32)(unsafe.Add(a, _consts[49]))
	if wh != 0 {
		cr = bv
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	m.StepsLeft = b - 1
	Fn4537(m, wi, aw)
	a = m.M
	b = m.StepsLeft
	goto u
j:
	m.StepsLeft = b - 1
	wj = Fn4447(m, cr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, wj, aw)
	a = m.M
	b = m.StepsLeft
	goto u
hq:
	eO = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9660(m, eV)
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
	xa = *(*int32)(unsafe.Add(a, _consts[50]))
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
		jk = 18723972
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
	jj = 18725468
hH:
	jk = jj
hD:
	xe = *(*int32)(unsafe.Add(a, uint32(jk)))
	cu = xe
	goto v
hF:
	xd = *(*int32)(unsafe.Add(a, _consts[51]))
	cu = xd
	goto v
hE:
	xc = *(*int32)(unsafe.Add(a, _consts[52]))
	cu = xc
	goto v
hG:
	jj = 18723900
	goto hH
b7:
	m.StepsLeft = b - 1
	Fn3992(m, eZ, 16952843, a9)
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
	xv = *(*int32)(unsafe.Add(a, _consts[47]))
	if xv != 0 {
		goto hI
	}
	m.StepsLeft = b - 1
	Fn9848(m, cA)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = e0 + 16
	m.G0 = aK + 32
	m.StepsLeft = b
	return h
hI:
	jl = *(*int32)(unsafe.Add(a, _consts[48]))
	if jl == 0 {
		goto hJ
	}
	bw = jl
hK:
	if bw == 0 {
		cB = bw
		goto k
	}
	xx = *(*int32)(unsafe.Add(a, _consts[49]))
	if xx != 0 {
		cB = bw
		goto k
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bw+328)))
	m.StepsLeft = b - 1
	Fn4537(m, xy, cA)
	a = m.M
	b = m.StepsLeft
	goto w
k:
	m.StepsLeft = b - 1
	xz = Fn4447(m, cB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, xz, cA)
	a = m.M
	b = m.StepsLeft
	goto w
hJ:
	e1 = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, jR, jS, jT, jU, jV, S, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var i, aa, ak, J, cK, a2, e0, e1, cL, j5, j6, j7, j8, j9, ka, kb int32
	var j, kc, e2, e3, e, cM, kd, e4, cN, ke, kf, kg, kh, ki, cO, kj int32
	var kk, kl, al, cP, cQ, km, kn, ko, kp, kq, kr, ks, a3, kt, e5, ku int32
	var kv, aw, kw, kx, e6, ky, a4, kz, kA, e7, e8, kB, kC, kD, cR, cS int32
	var cT, kE, kF, kG, kH, kI, kJ, cU, kK, kL, kM, e9, kN, g, kO, kP int32
	var a5, am, kQ, kR, fa, kS, cV, kT, kU, ax, fb, kV, cW, kW, kX, kY int32
	var kZ, k0, ay, k1, k2, k3, k4, k5, cX, cY, a6, fc, fd, k6, k7, k8 int32
	var k9, la, lb, lc, fe, ld, le, cZ, ff, lf, lg, lh, c0, c1, li, fg int32
	var lj, lk, fh, ll, lm, ln, lo, lp, lq, lr, az, ls, lt, lu, fi, lv int32
	var W, lw, c2, lx, ly, fj, aA, a7, lz, lA, lB, ab, a8, a9, c3, c4 int32
	var c, u, lC, lD, lE, T, lF, lG, lH, c5, lI, lJ, lK, lL, lM, fk int32
	var lN, lO, c6, c7, lP, lQ, lR, lS, lT, lU, lV, c8, lW, fl, lX, lY int32
	var c9, lZ, l6, fm, l7, an, l8, fn, fo, l9, ma, mb, mc, md, me, fp int32
	var mf, mg, mh, fq, mi, da, mj, fr, ba, mk, fs, ml, mm, mn, mo, mp int32
	var ft, mq, mr, bb, db, ms, mt, mu, mv, mw, mx, my, mz, fu, mA, mB int32
	var fv, mC, mD, mE, mF, mG, mH, mI, fw, mJ, mK, mL, fx, mM, fy, mN int32
	var dc, dd, fz, de, ac, mO, bc, mP, bd, mQ, mR, mS, mT, mU, df, mV int32
	var mW, mX, aB, fA, fB, mY, mZ, m0, m1, m2, m3, m4, aC, m5, m6, fC int32
	var fD, ad, fE, aD, m7, m8, m9, fF, na, nb, dg, nc, be, nd, aE, ne int32
	var nf, fG, ng, bf, nh, fH, ni, bg, nj, nk, nl, dh, nm, di, nn, no int32
	var np, bh, bi, bj, nq, nr, ns, nt, nu, nv, dj, nw, nx, ny, fI, nz int32
	var fJ, nA, nB, bk, nC, fK, nD, nE, nF, nG, nH, fL, nI, nJ, bl, fM int32
	var nK, dk, nL, nM, nN, nO, nP, nQ, nR, nS, fN, nT, nU, dl, nV, fO int32
	var nW, nX, dm, nY, nZ, n0, n1, n2, n3, fP, n4, n5, n6, fQ, n7, ao int32
	var n8, n9, oa, dn, ob, bm, bn, oc, fR, od, oe, of, og, oh, fS, oi int32
	var oj, ae, fT, ok, ol, om, on, oo, op, oq, fU, or, os, do, ot, ou int32
	var dp, ov, fV, fW, ow, ox, fX, fY, oy, oz, oA, oB, oC, oD, oE, fZ int32
	var oF, oG, oH, f0, oI, aF, oJ, oK, oL, aG, f1, oM, af, oN, oO, oP int32
	var oQ, oR, f2, bo, oS, oT, dq, oU, oV, f3, bp, oW, aH, oX, oY, oZ int32
	var o0, o1, bq, o2, o3, o4, o5, br, f4, f5, f6, o6, o7, o8, o9, pa int32
	var pb, pc, f7, pd, pe, dr, f8, f9, ga, gb, gc, pf, bs, pg, gd, bt int32
	var ge, bu, ph, gf, pi, gg, gh, gi, gj, gk, pj, ds, dt, pk, gl, pl int32
	var pm, pn, po, pp, pq, pr, ps, bv, pt, pu, pv, pw, px, py, gm, gn int32
	var bw, pz, pA, du, pB, gp, pC, gq, dv, pD, gr, gs, pE, pF, aI, dw int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, gt, pO, pP, pQ, pR, pS, pT, pU int32
	var gu, pV, pW, pX, pY, gv, gw, bx, gx, X, pZ, gy, dx, by, p0, bz int32
	var p1, gz, p2, p3, p4, p5, p6, p7, p8, gA, p9, qa, qb, qc, qd, gB int32
	var qe, aJ, qf, qg, qh, qi, qj, qk, ql, K, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, dy, gC, gD, dz, gE, f, dA, dB, gF, gG int32
	var dC, dD, qy, qz, qA, qB, qC, qD, qE, v, qF, gH, Q, gI, gJ, gK int32
	var gL, qG, dE, gM, qH, qI, bA, d, dF, I, L, aK, P, qJ, bB, qK int32
	var gN, aL, qL, qM, qN, qO, qP, bC, qQ, qR, qS, qT, bD, gO, gP, gQ int32
	var qU, qV, qW, qX, qY, qZ, q0, gR, q1, q2, dG, gS, gT, gU, gV, gW int32
	var q3, bE, q4, gX, bF, gY, bG, q5, gZ, q6, g0, g1, g2, g3, g4, q7 int32
	var dH, dI, q8, g5, q9, ra, rb, rc, rd, re, rf, rg, bH, rh, ri, rj int32
	var rk, g6, rl, g7, g8, g9, rm, ha, dJ, hb, hc, hd, dK, rn, he, hf int32
	var ro, dL, dM, bI, ap, ag, bJ, w, rp, rq, hg, rr, Y, rs, rt, ru int32
	var rv, rw, rx, ry, hh, rz, rA, s, hi, rB, rC, dN, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, hj, rL, hk, rM, dO, rN, hl, rO, rP, rQ, rR, rS int32
	var rT, rU, hm, rV, rW, rX, hn, rY, x, rZ, bK, r0, r1, bL, r2, aM int32
	var r3, r4, r5, r6, r7, bM, r8, r9, sa, sb, bN, ho, hp, hq, sc, sd int32
	var se, sf, sg, sh, si, hr, sj, sk, hs, ht, hu, hv, sl, hw, hx, hy int32
	var sm, sn, so, dP, hz, dQ, dR, dS, hA, hB, dT, sp, hC, sq, sr, ss int32
	var st, su, sv, sw, sx, bO, sy, sz, sA, hD, sB, dU, sC, sD, hE, hF int32
	var sE, hG, sF, bP, dV, dW, sG, sH, sI, sJ, sK, sL, aN, sM, sN, sO int32
	var sP, sQ, aO, hH, dX, hI, bQ, sR, sS, sT, sU, sV, sW, sX, aP, sY int32
	var hJ, hK, bR, bS, sZ, hL, s0, s1, s2, s3, s4, bT, s5, s6, s7, s8 int32
	var bU, dY, dZ, d0, s9, ta, tb, tc, td, te, tf, tg, hM, th, ti, hN int32
	var tj, tk, tl, tm, tn, to, tp, bV, tq, tr, ts, hO, tt, ah, tu, bW int32
	var tv, tw, tx, ty, tz, bX, tA, tB, tC, tD, Z, aq, aQ, hP, tE, tF int32
	var tG, tH, tI, tJ, tK, d1, tL, ar, tM, tN, hQ, hR, hS, bY, bZ, tO int32
	var d2, hT, tP, hU, tQ, tR, tS, hV, tT, hW, b0, b1, tU, tV, d3, tW int32
	var hX, tX, tY, hY, hZ, h0, h1, tZ, t0, t1, t2, t3, t4, b2, t5, t6 int32
	var t7, h2, h3, t8, ai, t9, h4, h5, h6, h7, ua, d4, h8, b3, ub, uc int32
	var ud, h9, ue, uf, ug, uh, ui, d5, uj, uk, ul, d6, b4, ia, um, un int32
	var uo, up, uq, ur, us, d7, ut, uu, ib, uv, uw, b5, d8, ux, ic, uy int32
	var uz, aR, uA, id, uB, uC, ie, ig, uD, uE, uF, uG, uH, uI, d9, uJ int32
	var uK, uL, uM, uN, b6, b7, b8, b9, uO, uP, uQ, uR, uS, uT, aS, uU int32
	var uV, uW, ih, uX, ea, uY, uZ, u0, ii, ij, ik, as, eb, aT, aU, u1 int32
	var il, u2, ec, u3, im, ed, ee, in, u4, aV, u5, u6, ca, u7, io, u8 int32
	var u9, cb, ef, va, eg, cc, ip, cd, eh, ce, vb, vc, vd, ei, cf, cg int32
	var ve, iq, ir, ch, vf, vg, ej, vh, is, vi, it, ek, vj, vk, el, iu int32
	var iv, iw, em, vl, ix, iy, vm, en, eo, ci, at, R, aj, U, vn, vo int32
	var vp, N, vq, vr, vs, vt, vu, vv, vw, iz, vx, vy, t, iA, vz, vA int32
	var ep, vB, vC, vD, vE, vF, vG, vH, vI, iB, vJ, iC, vK, eq, vL, iD int32
	var vM, vN, vO, vP, vQ, vR, vS, iE, vT, vU, vV, iF, vW, cj, vX, vY int32
	var ck, vZ, aW, v0, v1, v2, v3, v4, cl, v5, v6, v7, v8, cm, iG, iH int32
	var iI, v9, wa, wb, wc, wd, we, wf, iJ, wg, wh, iK, iL, iM, iN, wi int32
	var iO, iP, iQ, wj, wk, wl, er, iR, es, et, eu, iS, iT, ev, wm, iU int32
	var wn, wo, wp, wq, wr, ws, wt, wu, cn, wv, ww, wx, iV, wy, au, wz int32
	var wA, iW, wB, ew, wC, iX, ex, ey, iY, wD, aX, wE, wF, co, wG, wH int32
	var cp, av, wI, cq, wJ, aY, wK, wL, wM, wN, wO, cr, wP, wQ, wR, wS int32
	var cs, iZ, i0, i1, wT, wU, wV, wW, wX, wY, wZ, i2, w0, w1, ez, i3 int32
	var i4, i5, i6, i7, w2, ct, w3, i8, cu, i9, cv, w4, ja, w5, jb, jc int32
	var jd, je, jf, w6, eA, eB, w7, jg, w8, w9, xa, xb, xc, xd, xe, xf int32
	var cw, xg, xh, xi, xj, jh, xk, xl, eC, eD, xm, aZ, cx, ji, jj, xn int32
	var xo, xp, jk, jl, jm, xq, jn, jo, cy, xr, xs, eE, xt, jp, xu, jq int32
	var eF, xv, xw, xx, xy, xz, xA, xB, xC, eG, xD, xE, xF, xG, xH, xI int32
	var xJ, jr, xK, js, xL, eH, xM, jt, xN, xO, xP, xQ, xR, xS, xT, ju int32
	var xU, xV, xW, xX, xY, xZ, x0, eI, eJ, eK, eL, cz, eM, eN, x1, x2 int32
	var x3, x4, x5, x6, x7, x8, eO, x9, ya, yb, yc, yd, ye, yf, jv, yg int32
	var jw, yh, eP, yi, jx, yj, yk, yl, ym, yn, yo, yp, jy, yq, yr, ys int32
	var yt, yu, yv, yw, jz, jA, jB, jC, jD, eQ, jE, yx, eR, yy, yz, yA int32
	var y, z, A, B, C, D, E, F, G, H, yB, yC, yD, yE, yF, yG int32
	var O, yH, yI, yJ, yK, jF, yL, yM, jG, jH, cA, cB, cC, yN, yO, a0 int32
	var cD, yP, yQ, yR, cE, yS, jI, yT, yU, yV, yW, yX, eS, yY, yZ, y0 int32
	var cF, cG, jJ, y1, y2, y3, y4, y5, y6, y7, eT, y8, cH, y9, za, cI int32
	var zb, jK, zc, zd, jL, ze, jM, zf, zg, jN, jO, zh, zi, zj, zk, zl int32
	var zm, eU, zn, zo, zp, zq, zr, eV, cJ, eW, eX, eY, zs, zt, zu, eZ int32
	var zv, zw, zx, k, l, n, o, p, q, r, zy, zz, zA, zB, zC, zD int32
	var V, zE, zF, zG int32
	var zH, zI, zJ, jP, zK, jQ, zL, a1 int64
	_, _, _ = oV, py, zc
	h = 0
	jR = m.G1
	if jR == 2 {
		goto ac
	}
	i = l0
	aa = l1
	ak = l2
	J = l3
	cK = l4
	a2 = l5
	e0 = h
	e1 = h
	cL = h
ad:
	j5 = m.G1
	if j5 == 2 {
		goto ae
	}
	j = h
af:
	kc = m.G1
	if kc == 0 {
		goto ag
	}
	e = e0
	cM = e1
ah:
	kd = m.G1
	e4 = 0
	if base.B2i32(kd == e4)|base.B2i32(j == e4) != 0 {
		goto ai
	}
	g = cL
aj:
	kO = m.G1
	if kO == 0 {
		goto ak
	}
	a5 = a2
	am = cM
al:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(j == 1) != 0 {
		goto am
	}
	cV = a5
an:
	kT = m.G1
	kU = m.G1
	if kU != 0 {
		goto ao
	}
	ax = base.B2i32(cV == 0)
ap:
	if ax != 0 {
		goto aq
	}
	fb = 1
ar:
	if fb != 0 {
		goto as
	}
	jG = i
	jH = aa
	cA = J
	cB = ax
	cC = am
at:
	yN = m.G1
	if yN == 0 {
		goto au
	}
	a0 = jG
	cD = jH
av:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(j == 15) != 0 {
		goto aw
	}
	cE = cD
ax:
	yS = m.G1
	if base.B2i32(yS == 0)|base.B2i32(j == 16) != 0 {
		goto ay
	}
az:
	zr = m.G1
	if zr == 0 {
		goto aA
	}
	eV = a0
	cJ = cE
	eW = cA
	eX = cB
	eY = cC
o:
	zs = m.G1
	if zs == 0 {
		goto aB
	}
	eZ = eV
aC:
	zv = m.G1
	if base.B2i32(zv == 0)|base.B2i32(j == 17) != 0 {
		goto aD
	}
aE:
	zx = m.G1
	if zx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 36
	jV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(S)))
	jX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	j1 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	j2 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = jW
	aa = j4
	ak = jX
	J = jY
	cK = jZ
	a2 = j0
	e0 = j1
	e1 = j2
	cL = j3
	goto ad
a:
	zy = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	*(*int32)(unsafe.Add(a, uint32(zz))) = r
	zA = m.G2
	zB = m.G2
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = zC + 4
	zD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(zD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = q
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG + 36
	m.StepsLeft = b
	return 0
ae:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	j = kb
	goto af
ag:
	e2 = m.G0
	e3 = e2 - 32
	m.G0 = e3
	e = e3
	cM = e2
	goto ah
ai:
	cN = 0
	ke = m.G1
	if ke == 2 {
		goto aG
	}
	al = a2
	cP = cN
	cQ = cN
aH:
	km = m.G1
	if km == 2 {
		goto aI
	}
	a3 = cN
aJ:
	kt = m.G1
	e5 = 0
	if base.B2i32(kt == e5)|base.B2i32(a3 == e5) != 0 {
		goto aK
	}
	aw = cP
aL:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(a3 == 1) != 0 {
		goto aM
	}
	a4 = al
aN:
	kz = m.G1
	kA = m.G1
	if kA != 0 {
		goto aO
	}
	e7 = base.B2i32(a4 == 2)
aP:
	if e7 != 0 {
		goto aQ
	}
	e8 = 1
aR:
	if e8 != 0 {
		goto aS
	}
aT:
	kD = m.G1
	if kD == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kN = m.G1
	if kN == 1 {
		k = i
		l = aa
		n = J
		o = a2
		p = cM
		q = cL
		r = 0
		goto a
	}
	g = e9
	goto aj
aG:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(cO)))
	kk = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	al = kj
	cP = kl
	cQ = kk
	goto aH
h:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = cT
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cQ
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 12
	e9 = 0
	goto p
aI:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	a3 = ks
	goto aJ
aK:
	m.StepsLeft = b - 1
	ku = Fn8833(m, al)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		cR = al
		cS = cP
		cT = 0
		goto h
	}
	aw = ku
	goto aL
aM:
	m.StepsLeft = b - 1
	kx = Fn6399(m, al)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	ky = m.G1
	if ky == e6 {
		cR = al
		cS = aw
		cT = e6
		goto h
	}
	a4 = kx
	goto aN
aO:
	e7 = cQ
	goto aP
aQ:
	e8 = kz
	goto aR
aS:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(a3 == 2) != 0 {
		goto aV
	}
aW:
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn6400(m, aw, a4)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		cR = a4
		cS = aw
		cT = 2
		goto h
	}
	goto aW
aU:
	e9 = aw
	goto p
ak:
	kP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kP
	zH = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = zH
	zI = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = zI
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	a5 = e + 8
	am = e + 4
	goto al
am:
	m.StepsLeft = b - 1
	kR = Fn8835(m, g, 2, a5, am)
	a = m.M
	b = m.StepsLeft
	fa = 1
	kS = m.G1
	if kS == fa {
		k = i
		l = aa
		n = J
		o = a5
		p = am
		q = g
		r = fa
		goto a
	}
	cV = kR
	goto an
ao:
	ax = cV
	goto ap
aq:
	fb = kT
	goto ar
as:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(j == 2) != 0 {
		goto aX
	}
	W = ax
aY:
	lw = m.G1
	if lw == 0 {
		goto aZ
	}
	aA = aa
	a7 = am
a0:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(j == 3) != 0 {
		goto a1
	}
a2:
	lB = m.G1
	if lB == 0 {
		goto a3
	}
	c4 = aA
	c = W
	u = a7
a4:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(j == 4) != 0 {
		goto a5
	}
	T = c4
a6:
	lF = m.G1
	if lF == 0 {
		goto a7
	}
a8:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(j == 5) != 0 {
		goto a9
	}
	da = T
ba:
	mj = m.G1
	if mj == 0 {
		goto bb
	}
	ba = da
bc:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(j == 6) != 0 {
		goto bd
	}
	fy = ba
be:
	mN = m.G1
	if mN == 0 {
		goto bf
	}
	de = fy
	ac = J
bg:
	mO = m.G1
	if mO == 0 {
		goto bh
	}
	bc = de
bi:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(j == 7) != 0 {
		goto bj
	}
	fJ = bc
bk:
	nA = m.G1
	if nA == 0 {
		goto bl
	}
	bk = fJ
bm:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(j == 8) != 0 {
		goto bn
	}
	ao = bk
bo:
	n8 = m.G1
	if n8 == 0 {
		goto bp
	}
	bm = ao
	bn = ac
bq:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(j == 9) != 0 {
		goto br
	}
	aF = bm
bs:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(j == 10) != 0 {
		goto bt
	}
bu:
	oL = m.G1
	if oL == 0 {
		goto bv
	}
bw:
	aG = aF
	f1 = bn
bx:
	oM = m.G1
	if oM != 0 {
		goto by
	}
	af = base.B2i32(ak == 0)
bz:
	oN = m.G1
	if oN == 0 {
		goto bA
	}
bB:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(j == 11) != 0 {
		goto bC
	}
bD:
	oQ = m.G1
	if oQ == 0 {
		goto bE
	}
	f2 = aG
bF:
	bo = f2
q:
	oS = m.G1
	if oS == 0 {
		goto bG
	}
	dq = bo
bH:
	oU = m.G1
	if oU == 0 {
		goto bI
	}
	bp = dq
bJ:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(j == 12) != 0 {
		goto bK
	}
bL:
	px = m.G1
	if px == 0 {
		goto bM
	}
	gq = bp
bN:
	dv = gq
r:
	pD = m.G1
	if pD == 0 {
		goto bO
	}
	aI = i
	dw = dv
bP:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(j == 13) != 0 {
		goto bQ
	}
	aJ = dw
bR:
	qf = m.G1
	if qf == 0 {
		goto bS
	}
bT:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(j == 14) != 0 {
		goto bU
	}
	jF = aI
bV:
	yL = m.G1
	if yL == 0 {
		goto bW
	}
	jG = jF
	jH = aJ
	cA = af
	cB = c
	cC = u
	goto at
aX:
	cW = 0
	kW = m.G1
	if kW == 2 {
		goto bX
	}
	cX = aa
	cY = 336
	a6 = 18074168
	fc = cW
	fd = cW
bY:
	k6 = m.G1
	if k6 == 2 {
		goto bZ
	}
	fe = cW
b0:
	ld = m.G1
	if ld == 0 {
		goto b1
	}
	c0 = fc
	c1 = fd
b2:
	li = m.G1
	fg = 0
	if base.B2i32(li == fg)|base.B2i32(fe == fg) != 0 {
		goto b3
	}
	fh = a6
b4:
	ll = m.G1
	if ll == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lv = m.G1
	if lv == 1 {
		k = i
		l = aa
		n = J
		o = ax
		p = am
		q = g
		r = 2
		goto a
	}
	W = fi
	goto aY
bX:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 20
	k0 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	k2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	cX = k1
	cY = k2
	a6 = k3
	fc = k5
	fd = k4
	goto bY
b6:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 20
	fi = 0
	goto s
bZ:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	fe = lc
	goto b0
b1:
	le = m.G0
	cZ = le - 16
	m.G0 = cZ
	ff = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = ff
	lf = *(*int32)(unsafe.Add(a, uint32(ff+28)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf+12)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+328)))
	c0 = lh
	c1 = cZ
	goto b2
b3:
	m.StepsLeft = b - 1
	lj = Fn4473(m, c0, cX, cY, a6)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto b6
	}
	fh = lj
	goto b4
b5:
	m.G0 = c1 + 16
	fi = fh
	goto s
aZ:
	c2 = W + 20
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if lx&1 != 0 {
		goto b7
	}
	ly = *(*int32)(unsafe.Add(a, uint32(c2)))
	fj = ly
b8:
	aA = fj
	a7 = c2
	goto a0
b7:
	fj = c2
	goto b8
a1:
	m.StepsLeft = b - 1
	Fn6629(m, W)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		k = i
		l = aA
		n = J
		o = W
		p = a7
		q = g
		r = 3
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	*(*int64)(unsafe.Add(a, uint32(aA+280))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	a8 = ab + 108
	*(*int32)(unsafe.Add(a, uint32(ab+112))) = a8
	a9 = ab + 100
	*(*int32)(unsafe.Add(a, uint32(ab+104))) = a9
	c3 = ab + 72
	*(*int32)(unsafe.Add(a, uint32(ab+76))) = c3
	*(*int32)(unsafe.Add(a, uint32(a9))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = a8
	*(*int32)(unsafe.Add(a, uint32(c3))) = c3
	c4 = a8
	c = ab
	u = a9
	goto a4
a5:
	m.StepsLeft = b - 1
	lD = Fn4591(m, 12)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		k = i
		l = c4
		n = J
		o = c
		p = u
		q = g
		r = 4
		goto a
	}
	T = lD
	goto a6
a7:
	lG = 256
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = T
	goto a8
a9:
	c5 = 0
	lI = m.G1
	if lI == 2 {
		goto b9
	}
	c6 = c5
	c7 = c5
ca:
	lP = m.G1
	if lP == 2 {
		goto cb
	}
	c8 = c5
cc:
	lW = m.G1
	fl = 0
	if base.B2i32(lW == fl)|base.B2i32(c8 == fl) != 0 {
		goto cd
	}
	c9 = c7
ce:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(c8 == 1) != 0 {
		goto cf
	}
	an = c6
cg:
	l8 = m.G1
	if l8 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mi = m.G1
	if mi == 1 {
		k = i
		l = T
		n = J
		o = c
		p = u
		q = g
		r = 5
		goto a
	}
	da = fq
	goto ba
b9:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 8
	lM = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(fk)))
	lO = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	c6 = lN
	c7 = lO
	goto ca
u:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = fo
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = c6
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = fn
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 8
	fq = 0
	goto t
cb:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	c8 = lV
	goto cc
cd:
	m.StepsLeft = b - 1
	lX = Fn4591(m, 48)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		fn = c7
		fo = 0
		goto u
	}
	c9 = lX
	goto ce
cf:
	m.StepsLeft = b - 1
	l6 = Fn4591(m, 24)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l7 = m.G1
	if l7 == fm {
		fn = c9
		fo = fm
		goto u
	}
	an = l6
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = c9
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 18081680
	*(*int64)(unsafe.Add(a, uint32(an))) = 770
	fq = an
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 10
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(c+92))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+80))) = fr
	*(*int32)(unsafe.Add(a, uint32(c+84))) = da
	ba = c + 36
	goto bc
bd:
	fs = 0
	ml = m.G1
	if ml == 2 {
		goto ci
	}
	bb = ba
	db = fs
cj:
	ms = m.G1
	mt = m.G1
	if mt == 2 {
		goto ck
	}
	fu = fs
cl:
	if base.B2i32(ms == 0)|base.B2i32(fu == 0) != 0 {
		goto cm
	}
	fv = bb
cn:
	mC = m.G1
	if mC == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mM = m.G1
	if mM == 1 {
		k = i
		l = ba
		n = J
		o = c
		p = u
		q = g
		r = 6
		goto a
	}
	fy = fx
	goto be
ci:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 8
	mp = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	mr = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	bb = mq
	db = mr
	goto cj
cp:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bb
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = db
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 8
	fx = 0
	goto v
ck:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fu = mz
	goto cl
cm:
	m.StepsLeft = b - 1
	mA = Fn7449(m, bb, 18081680, db)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		goto cp
	}
	fv = mA
	goto cn
co:
	fx = fv
	goto v
bf:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = dc
	*(*uint8)(unsafe.Add(a, uint32(c+240))) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(c+168))) = 0
	dd = c + 160
	*(*int32)(unsafe.Add(a, uint32(c+164))) = dd
	*(*int32)(unsafe.Add(a, uint32(c+236))) = dc
	*(*int32)(unsafe.Add(a, uint32(dd))) = dd
	fz = 2
	de = fz
	ac = base.B2i32(J == fz)
	goto bg
bh:
	if ac != 0 {
		aG = de
		f1 = ac
		goto bx
	}
	bc = e + 8
	goto bi
bj:
	bd = 0
	mQ = m.G1
	if mQ == 2 {
		goto cq
	}
	aB = bc
	fA = bd
	fB = bd
cr:
	mY = m.G1
	if mY == 2 {
		goto cs
	}
	aC = bd
ct:
	m5 = m.G1
	if m5 == 0 {
		goto cu
	}
	ad = fA
	fE = bd
	aD = fB
cv:
	m7 = m.G1
	if m7 == 0 {
		goto cw
	}
cx:
	m9 = m.G1
	fF = 0
	if base.B2i32(m9 == fF)|base.B2i32(aC == fF) != 0 {
		goto cy
	}
	dg = ad
cz:
	nc = m.G1
	if nc == 0 {
		goto cA
	}
cB:
	be = dg
cC:
	nd = m.G1
	if nd != 0 {
		goto cD
	}
	aE = aD + 12
cE:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(aC == 1) != 0 {
		goto cF
	}
	bf = be
cG:
	nh = m.G1
	if nh == 0 {
		goto cH
	}
	bg = bf
cI:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(aC == 2) != 0 {
		goto cJ
	}
cK:
	nl = m.G1
	if nl == 0 {
		goto cL
	}
	dh = bg
cM:
	nm = m.G1
	if nm == 0 {
		goto cN
	}
	di = dh
cO:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(aC == 3) != 0 {
		goto cP
	}
cQ:
	np = m.G1
	if np == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	nz = m.G1
	if nz == 1 {
		k = i
		l = bc
		n = ac
		o = c
		p = u
		q = g
		r = 7
		goto a
	}
	fJ = fI
	goto bk
cq:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 12
	mU = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(df)))
	mW = *(*int32)(unsafe.Add(a, uint32(df)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(df)+8))
	aB = mV
	fA = mW
	fB = mX
	goto cr
d:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = bj
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bh
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = aD
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 12
	fI = 0
	goto w
cs:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	aC = m4
	goto ct
cu:
	m6 = m.G0
	fC = m6 - 16
	m.G0 = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	ad = fD
	fE = base.B2i32(fD == 0)
	aD = fC
	goto cv
cw:
	if fE != 0 {
		goto x
	}
	if ad&3 != 0 {
		goto x
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if m8&31 == 5 {
		be = ad
		goto cC
	}
x:
	goto cx
cy:
	m.StepsLeft = b - 1
	na = Fn6093(m, ad, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		bh = aB
		bi = ad
		bj = 0
		goto d
	}
	dg = na
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg
	goto cB
cD:
	aE = aB
	goto cE
cF:
	m.StepsLeft = b - 1
	nf = Fn7613(m, be, aE)
	a = m.M
	b = m.StepsLeft
	fG = 1
	ng = m.G1
	if ng == fG {
		bh = aE
		bi = be
		bj = fG
		goto d
	}
	bf = nf
	goto cG
cH:
	if bf != 0 {
		dh = bf
		goto cM
	}
	fH = *(*int32)(unsafe.Add(a, _consts[14]))
	ni = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ni != 0 {
		di = fH
		goto cO
	}
	bg = fH
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3992(m, bg, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		bh = aE
		bi = bg
		bj = 2
		goto d
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = aD + 16
	fI = dh
	goto w
cP:
	m.StepsLeft = b - 1
	Fn3992(m, di, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	no = m.G1
	if no == 1 {
		bh = aE
		bi = di
		bj = 3
		goto d
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	nB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = nB
	goto bm
bn:
	fK = 0
	nD = m.G1
	if nD == 2 {
		goto cS
	}
	bl = bk
	fM = fK
cT:
	nK = m.G1
	if nK != 0 {
		goto cU
	}
	dk = 0
cV:
	nL = m.G1
	nM = m.G1
	if nM == 2 {
		goto cW
	}
	fN = fK
cX:
	if base.B2i32(nL == 0)|base.B2i32(fN == 0) != 0 {
		goto cY
	}
	dl = bl
cZ:
	nV = m.G1
	if nV == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n7 = m.G1
	if n7 == 1 {
		k = i
		l = bk
		n = ac
		o = c
		p = u
		q = g
		r = 8
		goto a
	}
	ao = fQ
	goto bo
c1:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = 0
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bl
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dk
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 8
	fQ = 0
	goto y
cS:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 8
	nH = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(fL)))
	nJ = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	bl = nI
	fM = nJ
	goto cT
cU:
	dk = fM
	goto cV
cW:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 4
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	fN = nS
	goto cX
cY:
	m.StepsLeft = b - 1
	nT = Fn3567(m, bl)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		goto c1
	}
	dl = nT
	goto cZ
c0:
	if dl < 0 {
		dm = dk
		goto z
	}
	fO = dl & 16777215
	nW = *(*int32)(unsafe.Add(a, _consts[56]))
	if nW <= fO {
		dm = 0
		goto z
	}
	nX = *(*int32)(unsafe.Add(a, uint32(fO<<4)+uint32(_consts[57])))
	dm = nX
z:
	fQ = dm
	goto y
bp:
	n9 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if n9 != 1 {
		eV = i
		cJ = ao
		eW = ac
		eX = c
		eY = u
		goto o
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	dn = oa & 1
	if dn != 0 {
		eV = i
		cJ = ao
		eW = dn
		eX = c
		eY = u
		goto o
	}
	ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = ob
	bn = dn
	goto bq
br:
	fR = 0
	od = m.G1
	if od == 2 {
		goto c2
	}
	ae = bm
	fT = fR
c3:
	ok = m.G1
	if ok == 2 {
		goto c4
	}
	fU = fR
c5:
	or = m.G1
	if or == 0 {
		goto c6
	}
	do = fT
c7:
	ot = m.G1
	if ot == 0 {
		goto c8
	}
	dp = do
c9:
	ov = m.G1
	fV = 0
	if base.B2i32(ov == fV)|base.B2i32(fU == fV) != 0 {
		goto da
	}
	fX = ae
db:
	fY = fX
dc:
	oy = m.G1
	if oy == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oI = m.G1
	if oI == 1 {
		k = i
		l = bm
		n = bn
		o = c
		p = u
		q = g
		r = 9
		goto a
	}
	aF = f0
	goto bs
c2:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 8
	oh = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(fS)))
	oj = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	ae = oi
	fT = oj
	goto c3
de:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ae
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = dp
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	f0 = 0
	goto A
c4:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	fU = oq
	goto c5
c6:
	os = *(*int32)(unsafe.Add(a, uint32(ae)))
	do = base.B2i32(os&18432 == 2048)
	goto c7
c8:
	if do != 0 {
		fY = ae
		goto dc
	}
	m.StepsLeft = b - 1
	ou = Fn6056(m, ae)
	a = m.M
	b = m.StepsLeft
	dp = ou
	goto c9
da:
	fW = 1
	m.StepsLeft = b - 1
	ow = Fn7531(m, dp, ae, fW)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == fW {
		goto de
	}
	fX = ow
	goto db
dd:
	f0 = fY
	goto A
bt:
	m.StepsLeft = b - 1
	Fn6629(m, aF)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		k = i
		l = aF
		n = bn
		o = c
		p = u
		q = g
		r = 10
		goto a
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	goto bw
by:
	af = f1
	goto bz
bA:
	if af != 0 {
		bo = aG
		goto q
	}
	if ak&3 != 0 {
		bo = aG
		goto q
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn6629(m, ak)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		k = i
		l = aG
		n = af
		o = c
		p = u
		q = g
		r = 11
		goto a
	}
	goto bD
bE:
	oR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f2 = oR
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(c+256))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+260))) = ak
	oT = *(*int32)(unsafe.Add(a, _consts[48]))
	dq = base.B2i32(oT == 0)
	goto bH
bI:
	if dq != 0 {
		bp = e + 8
		goto bJ
	}
	oV = 18690600
	zJ = *(*int64)(unsafe.Add(a, _consts[58]))
	jP = zJ + 1
	*(*int64)(unsafe.Add(a, _consts[58])) = jP
	f3 = c + 8
	*(*int64)(unsafe.Add(a, uint32(f3))) = jP
	dv = f3
	goto r
bK:
	aH = 0
	oX = m.G1
	if oX == 2 {
		goto df
	}
	br = bp
	f4 = aH
	f5 = aH
	f6 = aH
dg:
	o6 = m.G1
	if o6 == 2 {
		goto dh
	}
	f7 = aH
di:
	pd = m.G1
	if pd == 0 {
		goto dj
	}
	gd = aH
	bt = f4
	ge = f5
	bu = f6
dk:
	ph = m.G1
	if ph == 0 {
		goto dl
	}
	dt = ge
dm:
	pk = m.G1
	gl = 0
	if base.B2i32(pk == gl)|base.B2i32(f7 == gl) != 0 {
		goto dn
	}
B:
	pm = m.G1
	if pm == 0 {
		goto do
	}
C:
	pw = m.G1
	if pw == 1 {
		k = i
		l = bp
		n = af
		o = c
		p = u
		q = g
		r = 12
		goto a
	}
	goto bL
df:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 16
	o1 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = o2
	f4 = o5
	f5 = o3
	f6 = o4
	goto dg
dp:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bt
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 16
	goto C
dh:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	f7 = pc
	goto di
dj:
	pe = m.G0
	dr = pe - 16
	m.G0 = dr
	f8 = *(*int32)(unsafe.Add(a, _consts[47]))
	f9 = *(*int32)(unsafe.Add(a, _consts[48]))
	if f9 != 0 {
		bs = f9
		goto D
	}
	ga = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = ga
	gb = 0
	gc = *(*int32)(unsafe.Add(a, uint32(ga+28)))
	if gc == gb {
		bs = gb
		goto D
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gc+12)))
	bs = pf
D:
	pg = *(*int32)(unsafe.Add(a, uint32(f8+44)))
	gd = base.B2i32(bs != pg)
	bt = dr
	ge = bs
	bu = f8
	goto dk
dl:
	if gd == 0 {
		goto dq
	}
	gh = *(*int32)(unsafe.Add(a, _consts[48]))
	if gh != 0 {
		ds = gh
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = gi
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(gi+28)))
	if gk == gj {
		ds = gj
		goto E
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gk+12)))
	ds = pj
E:
	dt = ds
	goto dm
dq:
	gf = bu + 48
	pi = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = pi + 1
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	goto B
dn:
	m.StepsLeft = b - 1
	Fn9085(m, dt, bu, br)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		goto dp
	}
	goto B
do:
	m.G0 = bt + 16
	goto C
bM:
	py = 18690600
	zK = *(*int64)(unsafe.Add(a, _consts[58]))
	jQ = zK + 1
	*(*int64)(unsafe.Add(a, _consts[58])) = jQ
	*(*int64)(unsafe.Add(a, uint32(c+8))) = jQ
	gm = *(*int32)(unsafe.Add(a, _consts[48]))
	if gm != 0 {
		dv = gm
		goto r
	}
	gn = e + 8
	bw = *(*int32)(unsafe.Add(a, _consts[47]))
	pz = *(*int32)(unsafe.Add(a, uint32(bw+184)))
	pA = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	if pz == pA {
	}
	du = bw + 48
	pB = *(*int32)(unsafe.Add(a, uint32(du)))
	gp = pB - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = gp
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	pC = *(*int32)(unsafe.Add(a, uint32(du)))
	if pC == 0 {
		goto dr
	}
ds:
	gq = gn
	goto bN
dr:
	*(*int32)(unsafe.Add(a, uint32(bw+44))) = 0
	goto ds
bO:
	gr = 312
	gs = c + gr
	pE = *(*int32)(unsafe.Add(a, uint32(i+28)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+12)))
	zL = *(*int64)(unsafe.Add(a, uint32(pF+gr)))
	*(*int64)(unsafe.Add(a, uint32(gs))) = zL
	aI = c + 328
	dw = gs
	goto bP
bQ:
	pH = m.G1
	if pH == 2 {
		goto dt
	}
	gt = 0
du:
	pO = m.G1
	if pO == 2 {
		goto dv
	}
	gu = h
dw:
	pV = m.G1
	if pV == 0 {
		goto dx
	}
	bz = gt
dy:
	p1 = m.G1
	gz = 0
	if base.B2i32(p1 == gz)|base.B2i32(gu == gz) != 0 {
		goto dz
	}
dA:
	p3 = m.G1
	if p3 == 0 {
		gB = bz
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	qe = m.G1
	if qe == 1 {
		k = aI
		l = dw
		n = af
		o = c
		p = u
		q = g
		r = 13
		goto a
	}
	aJ = gB
	goto bR
dt:
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK - 4
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	gt = pN
	goto du
dB:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	gA = 4
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + gA
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = bz
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + gA
	gB = 0
	goto F
dv:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	gu = pU
	goto dw
dx:
	pW = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if pW == 0 {
		goto dC
	}
dD:
	pY = *(*int32)(unsafe.Add(a, _consts[60]))
	if pY == 0 {
		goto dE
	}
dF:
	dx = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(1408)))
	m.StepsLeft = b - 1
	by = Fn9847(m, dx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto i
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(by-4))))
	if p0&3 == 0 {
		goto i
	}
	if dx == 0 {
		goto i
	}
	base.MemoryFill(m, by, int32(0), dx)
i:
	bz = by
	goto dy
dC:
	pX = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(pX)
	goto dD
dE:
	a1 = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = a1
	gv = 18719400
	*(*int32)(unsafe.Add(a, _consts[62])) = gv
	*(*int32)(unsafe.Add(a, _consts[63])) = gv
	*(*int64)(unsafe.Add(a, _consts[64])) = a1
	*(*int64)(unsafe.Add(a, _consts[65])) = a1
	*(*int64)(unsafe.Add(a, _consts[66])) = a1
	*(*int32)(unsafe.Add(a, _consts[67])) = -1
	*(*int64)(unsafe.Add(a, _consts[68])) = a1
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = gw
	bx = int32(*(*int16)(unsafe.Add(a, _consts[70])))
	if bx != 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 28
	X = -1
c:
	if 0 < X {
		goto dH
	}
	gy = gw
dI:
	*(*int32)(unsafe.Add(a, _consts[60])) = 18719392
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(gy)
	goto dF
dG:
	if -2 < bx {
		goto dJ
	}
	switch bx&255 - 1 {
	case 0:
		gx = 200809
		goto dK
	case 1:
		goto dL
	default:
	case 3:
		goto dM
	case 5, 6:
		goto dN
	case 9:
		goto dO
	case 10:
		goto dP
	}
dJ:
	gx = bx
dK:
	X = gx
	goto c
dO:
	X = 0
	goto c
dN:
	X = 1
	goto c
dP:
	X = 2147483647
	goto c
dM:
	X = 65536
	goto c
dL:
	X = 131072
	goto c
dH:
	pZ = base.I32_rem_u_s(int32(65536), X)
	gy = base.B2i32(pZ == 0)
	goto dI
dz:
	m.StepsLeft = b - 1
	Fn4453(m, bz)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		goto dB
	}
	goto dA
bS:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ+1404))) = c
	goto bT
bU:
	qh = m.G1
	if qh == 2 {
		goto dQ
	}
	dy = cK
	gC = h
	gD = h
	dz = g
	gE = h
	f = c
	dA = h
	dB = h
	gF = h
	gG = h
	dC = h
	dD = h
dR:
	qy = m.G1
	if qy == 2 {
		goto dS
	}
	v = h
dT:
	qF = m.G1
	if qF == 0 {
		goto dU
	}
	bA = dy
	d = gC
	dF = gD
	I = dz
	L = gE
	aK = gF
	P = gG
dV:
	qJ = m.G1
	if qJ == 0 {
		goto dW
	}
	bB = bA
dX:
	qK = m.G1
	gN = 0
	if base.B2i32(qK == gN)|base.B2i32(v == gN) != 0 {
		goto dY
	}
dZ:
	g6 = bB
d0:
	rl = m.G1
	if rl == 0 {
		goto d1
	}
	dM = g6
	bI = dF
	ap = dA
	ag = dB
	bJ = dC
	w = dD
d2:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(v == 1) != 0 {
		goto d3
	}
	Y = dM
d4:
	rs = m.G1
	if rs == 0 {
		goto d5
	}
d6:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(v == 2) != 0 {
		goto d7
	}
	x = bJ
d8:
	rZ = m.G1
	if rZ != 0 {
		goto d9
	}
	bK = base.B2i32(x == 0)
ea:
	r0 = m.G1
	if r0 == 0 {
		goto eb
	}
	bL = bK
ec:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(v == 3) != 0 {
		goto ed
	}
	dU = ap
ee:
	sC = m.G1
	if sC == 0 {
		goto ef
	}
	hE = bL
	hF = dU
eg:
	sE = m.G1
	if sE == 0 {
		goto eh
	}
	bP = Y
	dV = hE
	dW = hF
ei:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(v == 4) != 0 {
		goto ej
	}
	ea = bP
ek:
	uY = m.G1
	if uY == 0 {
		goto el
	}
	ii = ea
	ij = dV
	ik = ag
em:
	as = ii
	eb = ij
	aT = dW
	aU = ik
en:
	u1 = m.G1
	if u1 == 0 {
		goto eo
	}
	cb = as
	ef = eb
ep:
	va = m.G1
	if va == 0 {
		goto eq
	}
	cd = cb
	eh = ef
	ce = L
er:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(v == 5) != 0 {
		goto es
	}
et:
	vd = m.G1
	if vd == 0 {
		goto eu
	}
ev:
	ei = cd
	cf = eh
	cg = ce
G:
	ve = m.G1
	if ve == 0 {
		goto ew
	}
	ek = ei
ex:
	vj = m.G1
	if vj == 0 {
		goto ey
	}
	eo = ek
	ci = cf
	at = cg
	R = aT
	aj = aU
	U = P
ez:
	vn = m.G1
	if base.B2i32(vn == 0)|base.B2i32(v == 6) != 0 {
		goto eA
	}
	N = eo
eB:
	vq = m.G1
	if vq == 0 {
		goto eC
	}
eD:
	vr = m.G1
	if base.B2i32(vr == 0)|base.B2i32(v == 7) != 0 {
		goto eE
	}
	cj = ci
eF:
	vX = m.G1
	if vX == 0 {
		goto eG
	}
	ck = cj
eH:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(v == 8) != 0 {
		goto eI
	}
	au = at
eJ:
	wz = m.G1
	if wz == 0 {
		goto eK
	}
	cp = N
	av = ck
eL:
	wI = m.G1
	if wI == 0 {
		goto eM
	}
	cq = cp
eN:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(v == 9) != 0 {
		goto eO
	}
eP:
	jh = cq
eQ:
	xk = m.G1
	xl = m.G1
	if xl != 0 {
		goto eR
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f+328)))
	eD = aK + 332
	xm = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eC == xm {
		goto eS
	}
eT:
	aZ = eC
	cx = eD
	ji = base.B2i32(eC == 0)
eU:
	if ji != 0 {
		goto eV
	}
	jj = 1
eW:
	if jj != 0 {
		goto eX
	}
	jm = f
eY:
	xq = m.G1
	if xq == 0 {
		goto eZ
	}
	eF = jm
e0:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(v == 11) != 0 {
		goto e1
	}
e2:
	x0 = m.G1
	if x0 == 0 {
		goto e3
	}
	eI = aZ
	eJ = av
	eK = au
	eL = eF
	cz = R
	eM = cx
	eN = U
e4:
	x1 = m.G1
	if base.B2i32(x1 == 0)|base.B2i32(v == 12) != 0 {
		goto e5
	}
e6:
	yw = m.G1
	if yw == 0 {
		goto e7
	}
	jz = eI
	jA = eJ
	jB = eK
	jC = eL
	jD = cz
	eQ = eM
	jE = eN
e8:
	yx = m.G1
	if yx == 0 {
		goto e9
	}
	eR = jC
fa:
	yy = m.G1
	if base.B2i32(yy == 0)|base.B2i32(v == 13) != 0 {
		goto fb
	}
fc:
	yA = m.G1
	if yA == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	qi = m.G2
	qj = m.G2
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qi))) = qk - 48
	ql = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ql)))
	qm = *(*int32)(unsafe.Add(a, uint32(K)))
	qn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	qo = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(K)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(K)+24))
	qs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	qt = *(*int32)(unsafe.Add(a, uint32(K)+32))
	qu = *(*int32)(unsafe.Add(a, uint32(K)+36))
	qv = *(*int32)(unsafe.Add(a, uint32(K)+40))
	qw = *(*int32)(unsafe.Add(a, uint32(K)+44))
	qx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dy = qx
	gC = qo
	gD = qp
	dz = qn
	gE = qq
	f = qm
	dA = qr
	dB = qs
	gF = qt
	gG = qu
	dC = qv
	dD = qw
	goto dR
b:
	yB = m.G2
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	*(*int32)(unsafe.Add(a, uint32(yC))) = H
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF + 4
	yG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = G
	yH = m.G2
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	*(*int32)(unsafe.Add(a, uint32(yH))) = yJ + 48
	yK = m.G1
	if yK == 1 {
		k = aI
		l = aJ
		n = af
		o = c
		p = u
		q = g
		r = 14
		goto a
	}
	jF = 0
	goto bV
dS:
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB - 4
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	v = qE
	goto dT
dU:
	gH = m.G0
	Q = gH + -64
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dz
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 0
	gI = *(*int32)(unsafe.Add(a, _consts[48]))
	if gI != 0 {
		dE = gI
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gJ
	gK = 0
	gL = *(*int32)(unsafe.Add(a, uint32(gJ+28)))
	if gL == gK {
		dE = gK
		goto H
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gL+12)))
	dE = qG
H:
	gM = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = gM
	qH = *(*int32)(unsafe.Add(a, uint32(f+328)))
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = 10
	qI = *(*int32)(unsafe.Add(a, _consts[48]))
	bA = qI
	d = Q
	dF = gH
	I = gM
	L = qH
	aK = dE
	P = 1
	goto dV
dW:
	if bA != 0 {
		g6 = bA
		goto d0
	}
	bB = d + 56
	goto dX
dY:
	aL = 0
	qL = m.G1
	if qL == 2 {
		goto fe
	}
	bD = bB
	gO = aL
	gP = aL
	gQ = aL
ff:
	qU = m.G1
	if qU == 2 {
		goto fg
	}
	gR = aL
fh:
	q1 = m.G1
	if q1 == 0 {
		goto fi
	}
	gX = aL
	bF = gO
	gY = gP
	bG = gQ
fj:
	q5 = m.G1
	if q5 == 0 {
		goto fk
	}
	dI = gY
fl:
	q8 = m.G1
	g5 = 0
	if base.B2i32(q8 == g5)|base.B2i32(gR == g5) != 0 {
		goto fm
	}
I:
	ra = m.G1
	if ra == 0 {
		goto fn
	}
J:
	rk = m.G1
	if rk == 1 {
		y = bB
		z = dF
		A = L
		B = f
		C = dA
		D = dB
		E = P
		F = dC
		G = dD
		H = 0
		goto b
	}
	goto dZ
fe:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	qR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = qQ
	gO = qT
	gP = qR
	gQ = qS
	goto ff
fo:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = 0
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bF
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 16
	goto J
fg:
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX - 4
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	gR = q0
	goto fh
fi:
	q2 = m.G0
	dG = q2 - 16
	m.G0 = dG
	gS = *(*int32)(unsafe.Add(a, _consts[47]))
	gT = *(*int32)(unsafe.Add(a, _consts[48]))
	if gT != 0 {
		bE = gT
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = gU
	gV = 0
	gW = *(*int32)(unsafe.Add(a, uint32(gU+28)))
	if gW == gV {
		bE = gV
		goto K
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(gW+12)))
	bE = q3
K:
	q4 = *(*int32)(unsafe.Add(a, uint32(gS+44)))
	gX = base.B2i32(bE != q4)
	bF = dG
	gY = bE
	bG = gS
	goto fj
fk:
	if gX == 0 {
		goto fp
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if g1 != 0 {
		dH = g1
		goto L
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = g2
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g2+28)))
	if g4 == g3 {
		dH = g3
		goto L
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	dH = q7
L:
	dI = dH
	goto fl
fp:
	gZ = bG + 48
	q6 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = q6 + 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	goto I
fm:
	m.StepsLeft = b - 1
	Fn9085(m, dI, bG, bD)
	a = m.M
	b = m.StepsLeft
	q9 = m.G1
	if q9 == 1 {
		goto fo
	}
	goto I
fn:
	m.G0 = bF + 16
	goto J
d1:
	if P != 0 {
		goto fq
	}
fr:
	g7 = 16
	g8 = L + g7
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	rm = g9 | 8
	*(*uint16)(unsafe.Add(a, uint32(g8))) = uint16(rm)
	ha = 28
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dJ
	hb = 12
	hc = *(*int32)(unsafe.Add(a, uint32(I+hb)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(I+ha)))
	dK = *(*int32)(unsafe.Add(a, uint32(hd+g7)))
	rn = *(*int32)(unsafe.Add(a, uint32(dK+44)))
	he = *(*int32)(unsafe.Add(a, uint32(hd+hb)))
	hf = base.B2i32(rn != he)
	if hf == dJ {
		goto fs
	}
	dL = dJ
ft:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dL
	dM = dL
	bI = hf
	ap = he
	ag = hc
	bJ = dK
	w = g9 << (uint(ha) % 32) >> 31 & 6
	goto d2
fq:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = L
	goto fr
fs:
	ro = *(*int32)(unsafe.Add(a, uint32(dK+48)))
	dL = ro
	goto ft
d3:
	m.StepsLeft = b - 1
	rq = Fn4591(m, 24600)
	a = m.M
	b = m.StepsLeft
	hg = 1
	rr = m.G1
	if rr == hg {
		y = dM
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = hg
		goto b
	}
	Y = rq
	goto d4
d5:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Y
	goto d6
d7:
	ru = m.G1
	if ru == 2 {
		goto fu
	}
	s = Y
	hi = 0
fv:
	rB = m.G0
	rC = m.G1
	if rC != 0 {
		goto fw
	}
	dN = rB
fx:
	rD = m.G1
	rE = m.G1
	if rE == 2 {
		goto fy
	}
	hj = 0
fz:
	if base.B2i32(rD == 0)|base.B2i32(hj == 0) != 0 {
		goto fA
	}
	hl = s
fB:
	rO = m.G1
	if rO == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rY = m.G1
	if rY == 1 {
		y = Y
		z = bI
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = bJ
		G = w
		H = 2
		goto b
	}
	x = hn
	goto d8
fD:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = 0
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = s
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = dN
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 8
	hn = 0
	goto M
fu:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 8
	ry = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(hh)))
	rA = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	s = rz
	hi = rA
	goto fv
fw:
	dN = hi
	goto fx
fy:
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH - 4
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	hj = rK
	goto fz
fA:
	rL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	switch rL {
	case 0:
		goto fE
	case 1:
		goto fF
	default:
	case 3:
		goto fG
	}
	m.StepsLeft = b - 1
	Fn9752(m, 16981889, 16908617, 108, 16851544)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	rN = m.G1
	if rN == 1 {
		goto fD
	}
	hl = dO
	goto fB
fE:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = s
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 24584
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 8
	*(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = s
	m.StepsLeft = b - 1
	Fn9861(m, s)
	a = m.M
	b = m.StepsLeft
	dO = -1
	goto j
fG:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	dO = rM
	goto j
fF:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42]))) = 2
	hk = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = hk
	dO = hk
	goto j
fC:
	m.G0 = dN
	hn = hl
	goto M
d9:
	bK = bI
	goto ea
eb:
	if bK != 0 {
		hE = bK
		hF = ap
		goto eg
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bL = r1
	goto ec
ed:
	aM = 0
	r3 = m.G1
	if r3 == 2 {
		goto fH
	}
	bN = bL
	ho = aM
	hp = aM
	hq = aM
fI:
	sc = m.G1
	if sc == 2 {
		goto fJ
	}
	hr = aM
fK:
	sj = m.G1
	sk = m.G1
	if sk != 0 {
		goto fL
	}
	hs = 12
	ht = *(*int32)(unsafe.Add(a, uint32(bN+hs)))
	hu = 16
	hv = ht + hu
	sl = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+hu)))
	sm = *(*int32)(unsafe.Add(a, uint32(hy+44)))
	sn = *(*int32)(unsafe.Add(a, uint32(hx+hs)))
	if sm == sn {
		goto fM
	}
	dP = hw
fN:
	hz = *(*int32)(unsafe.Add(a, uint32(ht+20)))
	dQ = sl
	dR = hz
	dS = dP
	hA = base.B2i32(dP == hz)
fO:
	if hA != 0 {
		goto fP
	}
	hB = 1
fQ:
	dT = 0
	sp = m.G1
	if base.B2i32(sp == dT)|base.B2i32(hr == dT) != 0 {
		goto fR
	}
	hC = dT
fS:
	if hC != 0 {
		goto fT
	}
fU:
	sr = m.G1
	if sr == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	sB = m.G1
	if sB == 1 {
		y = Y
		z = bL
		A = L
		B = f
		C = ap
		D = ag
		E = P
		F = x
		G = w
		H = 3
		goto b
	}
	dU = hD
	goto ee
fH:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 16
	r7 = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	r9 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = r8
	ho = sb
	hp = r9
	hq = sa
	goto fI
fW:
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(st))) = 0
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 4
	sx = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dQ
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA + 16
	hD = 0
	goto N
fJ:
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf - 4
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	hr = si
	goto fK
fL:
	dQ = ho
	dR = hp
	dS = hq
	hA = aM
	goto fO
fM:
	so = *(*int32)(unsafe.Add(a, uint32(hy+48)))
	dP = so
	goto fN
fP:
	hB = sj
	goto fQ
fR:
	hC = hB
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn9091(m, dR, dS)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		goto fW
	}
	goto fU
fV:
	hD = dQ
	goto N
ef:
	sD = *(*int32)(unsafe.Add(a, uint32(d)+52))
	as = Y
	eb = sD
	aT = dU
	aU = ag
	goto en
eh:
	hG = d + 28
	*(*int32)(unsafe.Add(a, uint32(I+12))) = hG
	sF = *(*int32)(unsafe.Add(a, _consts[73]))
	bP = sF
	dV = hG
	dW = 0
	goto ei
ej:
	sH = m.G1
	if sH == 2 {
		goto fX
	}
	aO = bP
	hH = h
	dX = h
	hI = h
	bQ = L
fY:
	sR = m.G1
	if sR == 2 {
		goto fZ
	}
	aP = h
f0:
	sY = m.G1
	if sY == 0 {
		goto f1
	}
	bR = hH
	bS = hI
f2:
	sZ = m.G1
	hL = 0
	if base.B2i32(sZ == hL)|base.B2i32(aP == hL) != 0 {
		goto f3
	}
	ah = dX
f4:
	tu = m.G1
	if base.B2i32(tu == 0)|base.B2i32(aP == 1) != 0 {
		goto f5
	}
	ai = aO
f6:
	t9 = m.G1
	if t9 == 0 {
		goto f7
	}
	b3 = bR
f8:
	ub = m.G1
	if base.B2i32(ub == 0)|base.B2i32(aP == 2) != 0 {
		goto f9
	}
ga:
	ud = m.G1
	if base.B2i32(ud == 0)|base.B2i32(aP == 3) != 0 {
		goto gb
	}
gc:
	uN = m.G1
	if uN == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	uX = m.G1
	if uX == 1 {
		y = bP
		z = dV
		A = L
		B = f
		C = dW
		D = ag
		E = P
		F = x
		G = w
		H = 4
		goto b
	}
	ea = ih
	goto ek
fX:
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK - 20
	sL = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(sL)))
	sM = *(*int32)(unsafe.Add(a, uint32(aN)))
	sN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	sO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	sP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aO = sM
	hH = sN
	dX = sQ
	hI = sO
	bQ = sP
	goto fY
e:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = b9
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = b8
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 20
	ih = 0
	goto O
fZ:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	aP = sX
	goto f0
f1:
	hJ = m.G0
	hK = hJ - 16
	m.G0 = hK
	bR = hJ
	bS = hK
	goto f2
f3:
	s0 = m.G1
	if s0 == 2 {
		goto ge
	}
	bU = bQ
	dY = aO
	dZ = 18088272
	d0 = 264
gf:
	s9 = m.G1
	ta = m.G1
	if ta == 2 {
		goto gg
	}
	hM = 0
gh:
	if base.B2i32(s9 == 0)|base.B2i32(hM == 0) != 0 {
		goto gi
	}
	hN = bU
gj:
	tj = m.G1
	if tj == 0 {
		goto gk
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tt = m.G1
	if tt == 1 {
		b6 = aO
		b7 = bR
		b8 = dX
		b9 = 0
		goto e
	}
	ah = hO
	goto f4
ge:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 16
	s4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(s4)))
	s5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	s6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	s7 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = s5
	dY = s6
	dZ = s8
	d0 = s7
	goto gf
gl:
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = 0
	tm = m.G2
	tn = m.G2
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = to + 4
	tp = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dY
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dZ
	tq = m.G2
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(tq))) = ts + 16
	hO = 0
	goto P
gg:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hM = tg
	goto gh
gi:
	m.StepsLeft = b - 1
	th = Fn4473(m, bU, dY, d0, dZ)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		goto gl
	}
	hN = th
	goto gj
gk:
	hO = hN
	goto P
f5:
	bW = 0
	tv = m.G1
	if tv == 2 {
		goto gm
	}
	Z = ah
	aq = 18088272
	aQ = bW
	hP = bW
gn:
	tE = m.G1
	if tE == 2 {
		goto gp
	}
	d1 = bW
gq:
	tL = m.G1
	if tL != 0 {
		goto gr
	}
	ar = base.B2i32(Z == 0)
gs:
	tM = m.G1
	if tM == 0 {
		goto gt
	}
	hS = bW
	bY = aQ
	bZ = ar
gu:
	tO = m.G1
	if tO == 0 {
		goto gv
	}
gw:
	tP = m.G1
	hU = 0
	if base.B2i32(tP == hU)|base.B2i32(d1 == hU) != 0 {
		goto gx
	}
gy:
	tR = m.G1
	if tR == 0 {
		goto gz
	}
gA:
	tS = m.G1
	if tS == 0 {
		goto gB
	}
	b0 = bY
	b1 = bZ
k:
	tU = m.G1
	if tU == 0 {
		goto gC
	}
	d3 = aq
gD:
	tW = m.G1
	if base.B2i32(tW == 0)|base.B2i32(d1 == 1) != 0 {
		goto gE
	}
gF:
	tY = m.G1
	if tY == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	h3 = 1
	t8 = m.G1
	if t8 == h3 {
		b6 = aO
		b7 = bR
		b8 = ah
		b9 = h3
		goto e
	}
	ai = h2
	goto f6
gm:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 16
	tz = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(bX)))
	tB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	Z = tA
	aq = tB
	aQ = tD
	hP = tC
	goto gn
R:
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = h1
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + 4
	t4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = hZ
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 + 16
	h2 = 0
	goto Q
gp:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	d1 = tK
	goto gq
gr:
	ar = hP
	goto gs
gt:
	if ar != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	if Z&3 != 0 {
		b0 = aQ
		b1 = ar
		goto k
	}
	tN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if tN&31 != 12 {
		b0 = aQ
		b1 = ar
		goto k
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	hR = hQ & -2
	hS = hR
	bY = hQ
	bZ = hR
	goto gu
gv:
	d2 = hS
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == d2 {
		goto gA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d2+52)))
	if hT != 0 {
		d2 = hT
		goto gH
	}
	goto gw
gx:
	m.StepsLeft = b - 1
	Fn4018(m, bZ, aq)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		hY = aq
		hZ = bY
		h0 = bZ
		h1 = 0
		goto R
	}
	goto gy
gz:
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	hV = Z + 20
	if bY&1 != 0 {
		goto gI
	}
	tT = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = tT
gJ:
	h2 = hW
	goto Q
gI:
	hW = hV
	goto gJ
gC:
	tV = *(*int32)(unsafe.Add(a, uint32(aq)))
	d3 = tV
	goto gD
gE:
	m.StepsLeft = b - 1
	Fn4019(m, Z, d3)
	a = m.M
	b = m.StepsLeft
	hX = 1
	tX = m.G1
	if tX == hX {
		hY = d3
		hZ = b0
		h0 = b1
		h1 = hX
		goto R
	}
	goto gF
gG:
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	h4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if h4 != 0 {
		d4 = h4
		goto S
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = h5
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(h5+28)))
	if h7 == h6 {
		d4 = h6
		goto S
	}
	ua = *(*int32)(unsafe.Add(a, uint32(h7+12)))
	d4 = ua
S:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = d4
	h8 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ai+16))) = h8
	b3 = h8
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn8880(m, ai, ah, b3)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 2
		goto e
	}
	goto ga
gb:
	h9 = 0
	ue = m.G1
	if ue == 2 {
		goto gK
	}
	d6 = ai
	b4 = bQ
	ia = h9
gL:
	um = m.G1
	if um == 2 {
		goto gM
	}
	d7 = h9
gN:
	ut = m.G1
	if ut == 0 {
		goto gO
	}
	b5 = d6
	d8 = ia
gP:
	ux = m.G1
	ic = 0
	if base.B2i32(ux == ic)|base.B2i32(d7 == ic) != 0 {
		goto gQ
	}
	aR = b4
gR:
	uA = m.G1
	if base.B2i32(uA == 0)|base.B2i32(d7 == 1) != 0 {
		goto gS
	}
gT:
	uC = m.G1
	if uC == 0 {
		goto gU
	}
T:
	uM = m.G1
	if uM == 1 {
		b6 = ai
		b7 = b3
		b8 = ah
		b9 = 3
		goto e
	}
	goto gc
gK:
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh - 12
	ui = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(ui)))
	uj = *(*int32)(unsafe.Add(a, uint32(d5)))
	uk = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = uj
	b4 = ul
	ia = uk
	goto gL
U:
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = ig
	uF = m.G2
	uG = m.G2
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(uF))) = uH + 4
	uI = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = b5
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = d8
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL + 12
	goto T
gM:
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up - 4
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	d7 = us
	goto gN
gO:
	uu = *(*int32)(unsafe.Add(a, _consts[74]))
	ib = 24
	uv = *(*int32)(unsafe.Add(a, uint32(d6+ib)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+ib)))
	b5 = uw
	d8 = uu
	goto gP
gQ:
	m.StepsLeft = b - 1
	uy = Fn4471(m, b4, d8)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		ie = b4
		ig = 0
		goto U
	}
	aR = uy
	goto gR
gS:
	m.StepsLeft = b - 1
	Fn4476(m, aR)
	a = m.M
	b = m.StepsLeft
	id = 1
	uB = m.G1
	if uB == id {
		ie = aR
		ig = id
		goto U
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(b5+12))) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+20))) = b5
	goto T
gd:
	m.G0 = bS + 16
	ih = ah
	goto O
el:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ea
	uZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ii = u0
	ij = I
	ik = uZ
	goto em
eo:
	il = eb + 12
	*(*int32)(unsafe.Add(a, uint32(il))) = aU
	u2 = m.G0
	ec = u2 - 16
	m.G0 = ec
	if as == 0 {
		goto l
	}
	u3 = *(*int32)(unsafe.Add(a, _consts[47]))
	if u3 != 0 {
		goto gV
	}
	m.StepsLeft = b - 1
	Fn9848(m, as)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = ec + 16
	if w == 0 {
		goto gW
	}
gX:
	cb = base.B2i32(x == 0)
	ef = il
	goto ep
gV:
	im = *(*int32)(unsafe.Add(a, _consts[48]))
	if im == 0 {
		goto gY
	}
	aV = im
gZ:
	if aV == 0 {
		ca = aV
		goto f
	}
	u5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if u5 != 0 {
		ca = aV
		goto f
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	m.StepsLeft = b - 1
	Fn4537(m, u6, as)
	a = m.M
	b = m.StepsLeft
	goto l
f:
	m.StepsLeft = b - 1
	u7 = Fn4447(m, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, u7, as)
	a = m.M
	b = m.StepsLeft
	goto l
gY:
	ed = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = ed
	ee = 0
	if ed == ee {
		ca = ee
		goto f
	}
	in = *(*int32)(unsafe.Add(a, uint32(ed+28)))
	if in == 0 {
		ca = ee
		goto f
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(in+12)))
	aV = u4
	goto gZ
gW:
	io = L + 16
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	u9 = u8 & 65527
	*(*uint16)(unsafe.Add(a, uint32(io))) = uint16(u9)
	goto gX
eq:
	if cb != 0 {
		ei = cb
		cf = ef
		cg = L
		goto G
	}
	if P != 0 {
		goto g0
	}
g1:
	eg = f + 328
	cc = *(*int32)(unsafe.Add(a, uint32(eg)))
	ip = base.B2i32(cc == 0)
	if cc == 0 {
		ei = eg
		cf = ip
		cg = cc
		goto G
	}
	cd = eg
	eh = ip
	ce = cc
	goto er
g0:
	*(*int32)(unsafe.Add(a, uint32(aK+332))) = 0
	goto g1
es:
	m.StepsLeft = b - 1
	Fn4560(m, ce)
	a = m.M
	b = m.StepsLeft
	vc = m.G1
	if vc == 1 {
		y = cd
		z = eh
		A = ce
		B = f
		C = aT
		D = aU
		E = P
		F = x
		G = w
		H = 5
		goto b
	}
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	goto ev
ew:
	iq = *(*int32)(unsafe.Add(a, _consts[48]))
	if iq == 0 {
		goto g2
	}
	it = iq
g3:
	ek = it
	goto ex
g2:
	ir = d + 56
	ch = *(*int32)(unsafe.Add(a, _consts[47]))
	vf = *(*int32)(unsafe.Add(a, uint32(ch+184)))
	vg = *(*int32)(unsafe.Add(a, uint32(ch+44)))
	if vf == vg {
	}
	ej = ch + 48
	vh = *(*int32)(unsafe.Add(a, uint32(ej)))
	is = vh - 1
	*(*int32)(unsafe.Add(a, uint32(ej))) = is
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	vi = *(*int32)(unsafe.Add(a, uint32(ej)))
	if vi == 0 {
		goto g4
	}
g5:
	it = ir
	goto g3
g4:
	*(*int32)(unsafe.Add(a, uint32(ch+44))) = 0
	goto g5
ey:
	if aT != 0 {
		eI = ek
		eJ = cf
		eK = cg
		eL = f
		cz = aT
		eM = aU
		eN = P
		goto e4
	}
	vk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 10
	el = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = el
	iu = 12
	iv = *(*int32)(unsafe.Add(a, uint32(I+iu)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(I+28)))
	em = *(*int32)(unsafe.Add(a, uint32(iw+16)))
	vl = *(*int32)(unsafe.Add(a, uint32(em+44)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+iu)))
	iy = base.B2i32(vl != ix)
	if iy == el {
		goto g6
	}
	en = el
g7:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = en
	eo = en
	ci = iy
	at = ix
	R = iv
	aj = vk
	U = em
	goto ez
g6:
	vm = *(*int32)(unsafe.Add(a, uint32(em+48)))
	en = vm
	goto g7
eA:
	m.StepsLeft = b - 1
	vo = Fn4591(m, 24600)
	a = m.M
	b = m.StepsLeft
	vp = m.G1
	if vp == 1 {
		y = eo
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 6
		goto b
	}
	N = vo
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	goto eD
eE:
	vs = m.G1
	if vs == 2 {
		goto g8
	}
	t = N
	iA = 0
g9:
	vz = m.G0
	vA = m.G1
	if vA != 0 {
		goto ha
	}
	ep = vz
hb:
	vB = m.G1
	vC = m.G1
	if vC == 2 {
		goto hc
	}
	iB = 0
hd:
	if base.B2i32(vB == 0)|base.B2i32(iB == 0) != 0 {
		goto he
	}
	iD = t
hf:
	vM = m.G1
	if vM == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	vW = m.G1
	if vW == 1 {
		y = N
		z = ci
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 7
		goto b
	}
	cj = iF
	goto eF
hh:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = 0
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 4
	vS = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = t
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = ep
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + 8
	iF = 0
	goto V
g8:
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv - 8
	vw = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(vw)))
	vx = *(*int32)(unsafe.Add(a, uint32(iz)))
	vy = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	t = vx
	iA = vy
	goto g9
ha:
	ep = iA
	goto hb
hc:
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF - 4
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	iB = vI
	goto hd
he:
	vJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	switch vJ {
	case 0:
		goto hi
	case 1:
		goto hj
	default:
	case 3:
		goto hk
	}
	m.StepsLeft = b - 1
	Fn9752(m, 16981889, 16908617, 108, 16851544)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	vL = m.G1
	if vL == 1 {
		goto hh
	}
	iD = eq
	goto hf
hi:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = t
	*(*int32)(unsafe.Add(a, uint32(t+4))) = t + 24584
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 8
	*(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[46])) = t
	m.StepsLeft = b - 1
	Fn9861(m, t)
	a = m.M
	b = m.StepsLeft
	eq = -1
	goto m
hk:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))) = 2
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	vK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	eq = vK
	goto m
hj:
	m.StepsLeft = b - 1
	Fn9862(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))) = 2
	iC = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = iC
	eq = iC
	goto m
hg:
	m.G0 = ep
	iF = iD
	goto V
eG:
	if cj == 0 {
		jz = N
		jA = cj
		jB = at
		jC = f
		jD = R
		eQ = aj
		jE = U
		goto e8
	}
	vY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ck = vY
	goto eH
eI:
	aW = 0
	v0 = m.G1
	if v0 == 2 {
		goto hl
	}
	cm = ck
	iG = aW
	iH = aW
	iI = aW
hm:
	v9 = m.G1
	if v9 == 2 {
		goto hn
	}
	iJ = aW
ho:
	wg = m.G1
	wh = m.G1
	if wh != 0 {
		goto hp
	}
	iK = 12
	iL = *(*int32)(unsafe.Add(a, uint32(cm+iK)))
	iM = 16
	iN = iL + iM
	wi = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+iM)))
	wj = *(*int32)(unsafe.Add(a, uint32(iQ+44)))
	wk = *(*int32)(unsafe.Add(a, uint32(iP+iK)))
	if wj == wk {
		goto hq
	}
	er = iO
hr:
	iR = *(*int32)(unsafe.Add(a, uint32(iL+20)))
	es = wi
	et = iR
	eu = er
	iS = base.B2i32(er == iR)
hs:
	if iS != 0 {
		goto ht
	}
	iT = 1
hu:
	ev = 0
	wm = m.G1
	if base.B2i32(wm == ev)|base.B2i32(iJ == ev) != 0 {
		goto hv
	}
	iU = ev
hw:
	if iU != 0 {
		goto hx
	}
hy:
	wo = m.G1
	if wo == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	wy = m.G1
	if wy == 1 {
		y = N
		z = ck
		A = at
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 8
		goto b
	}
	au = iV
	goto eJ
hl:
	v1 = m.G2
	v2 = m.G2
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v1))) = v3 - 16
	v4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(v4)))
	v5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	v6 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	cm = v5
	iG = v8
	iH = v6
	iI = v7
	goto hm
hA:
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = 0
	wr = m.G2
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = wt + 4
	wu = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = es
	wv = m.G2
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = wx + 16
	iV = 0
	goto W
hn:
	wa = m.G2
	wb = m.G2
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = wc - 4
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	iJ = wf
	goto ho
hp:
	es = iG
	et = iH
	eu = iI
	iS = aW
	goto hs
hq:
	wl = *(*int32)(unsafe.Add(a, uint32(iQ+48)))
	er = wl
	goto hr
ht:
	iT = wg
	goto hu
hv:
	iU = iT
	goto hw
hx:
	m.StepsLeft = b - 1
	Fn9091(m, et, eu)
	a = m.M
	b = m.StepsLeft
	wn = m.G1
	if wn == 1 {
		goto hA
	}
	goto hy
hz:
	iV = es
	goto W
eK:
	wA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iW = wA + 12
	*(*int32)(unsafe.Add(a, uint32(iW))) = R
	wB = m.G0
	ew = wB - 16
	m.G0 = ew
	if N == 0 {
		goto n
	}
	wC = *(*int32)(unsafe.Add(a, _consts[47]))
	if wC != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	Fn9848(m, N)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ew + 16
	wH = *(*int32)(unsafe.Add(a, _consts[48]))
	cp = wH
	av = iW
	goto eL
hB:
	iX = *(*int32)(unsafe.Add(a, _consts[48]))
	if iX == 0 {
		goto hC
	}
	aX = iX
hD:
	if aX == 0 {
		co = aX
		goto g
	}
	wE = *(*int32)(unsafe.Add(a, _consts[49]))
	if wE != 0 {
		co = aX
		goto g
	}
	wF = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	m.StepsLeft = b - 1
	Fn4537(m, wF, N)
	a = m.M
	b = m.StepsLeft
	goto n
g:
	m.StepsLeft = b - 1
	wG = Fn4447(m, co)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4537(m, wG, N)
	a = m.M
	b = m.StepsLeft
	goto n
hC:
	ex = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ex
	ey = 0
	if ex == ey {
		co = ey
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ex+28)))
	if iY == 0 {
		co = ey
		goto g
	}
	wD = *(*int32)(unsafe.Add(a, uint32(iY+12)))
	aX = wD
	goto hD
eM:
	if cp != 0 {
		jh = cp
		goto eQ
	}
	cq = d + 28
	goto eN
eO:
	aY = 0
	wK = m.G1
	if wK == 2 {
		goto hE
	}
	cs = cq
	iZ = aY
	i0 = aY
	i1 = aY
hF:
	wT = m.G1
	if wT == 2 {
		goto hG
	}
	i2 = aY
hH:
	w0 = m.G1
	if w0 == 0 {
		goto hI
	}
	i8 = aY
	cu = iZ
	i9 = i0
	cv = i1
hJ:
	w4 = m.G1
	if w4 == 0 {
		goto hK
	}
	eB = i9
hL:
	w7 = m.G1
	jg = 0
	if base.B2i32(w7 == jg)|base.B2i32(i2 == jg) != 0 {
		goto hM
	}
X:
	w9 = m.G1
	if w9 == 0 {
		goto hN
	}
Y:
	xj = m.G1
	if xj == 1 {
		y = cq
		z = av
		A = au
		B = f
		C = R
		D = aj
		E = U
		F = x
		G = w
		H = 9
		goto b
	}
	goto eP
hE:
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN - 16
	wO = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(wO)))
	wP = *(*int32)(unsafe.Add(a, uint32(cr)))
	wQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	wR = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	wS = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = wP
	iZ = wS
	i0 = wQ
	i1 = wR
	goto hF
hO:
	xa = m.G2
	xb = *(*int32)(unsafe.Add(a, uint32(xa)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = 0
	xc = m.G2
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(xc))) = xe + 4
	xf = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cs
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = cu
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi + 16
	goto Y
hG:
	wU = m.G2
	wV = m.G2
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = wW - 4
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)))
	i2 = wZ
	goto hH
hI:
	w1 = m.G0
	ez = w1 - 16
	m.G0 = ez
	i3 = *(*int32)(unsafe.Add(a, _consts[47]))
	i4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if i4 != 0 {
		ct = i4
		goto Z
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ez)+8)) = i5
	i6 = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(i5+28)))
	if i7 == i6 {
		ct = i6
		goto Z
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(i7+12)))
	ct = w2
Z:
	w3 = *(*int32)(unsafe.Add(a, uint32(i3+44)))
	i8 = base.B2i32(ct != w3)
	cu = ez
	i9 = ct
	cv = i3
	goto hJ
hK:
	if i8 == 0 {
		goto hP
	}
	jc = *(*int32)(unsafe.Add(a, _consts[48]))
	if jc != 0 {
		eA = jc
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = jd
	je = 0
	jf = *(*int32)(unsafe.Add(a, uint32(jd+28)))
	if jf == je {
		eA = je
		goto aa
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(jf+12)))
	eA = w6
aa:
	eB = eA
	goto hL
hP:
	ja = cv + 48
	w5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = w5 + 1
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb
	goto X
hM:
	m.StepsLeft = b - 1
	Fn9085(m, eB, cv, cs)
	a = m.M
	b = m.StepsLeft
	w8 = m.G1
	if w8 == 1 {
		goto hO
	}
	goto X
hN:
	m.G0 = cu + 16
	goto Y
eR:
	aZ = jh
	cx = aj
	ji = av
	goto eU
eS:
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	goto eT
eV:
	jj = xk
	goto eW
eX:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(v == 10) != 0 {
		goto hQ
	}
hR:
	xp = m.G1
	if xp == 0 {
		goto hS
	}
	jl = f
hT:
	jm = jl
	goto eY
hQ:
	m.StepsLeft = b - 1
	Fn4560(m, aZ)
	a = m.M
	b = m.StepsLeft
	xo = m.G1
	if xo == 1 {
		y = aZ
		z = av
		A = au
		B = f
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 10
		goto b
	}
	goto hR
hS:
	jk = f + 328
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = jk
	goto hT
eZ:
	jn = *(*int32)(unsafe.Add(a, _consts[48]))
	if jn == 0 {
		goto hU
	}
	jq = jn
hV:
	eF = jq
	goto e0
hU:
	jo = d + 28
	cy = *(*int32)(unsafe.Add(a, _consts[47]))
	xr = *(*int32)(unsafe.Add(a, uint32(cy+184)))
	xs = *(*int32)(unsafe.Add(a, uint32(cy+44)))
	if xr == xs {
	}
	eE = cy + 48
	xt = *(*int32)(unsafe.Add(a, uint32(eE)))
	jp = xt - 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jp
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	xu = *(*int32)(unsafe.Add(a, uint32(eE)))
	if xu == 0 {
		goto hW
	}
hX:
	jq = jo
	goto hV
hW:
	*(*int32)(unsafe.Add(a, uint32(cy+44))) = 0
	goto hX
e1:
	xw = m.G1
	if xw == 2 {
		goto hY
	}
	eG = I
hZ:
	xD = m.G1
	if xD == 2 {
		goto h0
	}
	jr = 0
h1:
	xK = m.G1
	if xK == 0 {
		goto h2
	}
	eH = eG
h3:
	xM = m.G1
	jt = 0
	if base.B2i32(xM == jt)|base.B2i32(jr == jt) != 0 {
		goto h4
	}
h5:
	xO = m.G1
	if xO == 0 {
		goto h6
	}
h7:
	xZ = m.G1
	if xZ == 1 {
		y = aZ
		z = av
		A = au
		B = eF
		C = R
		D = cx
		E = U
		F = x
		G = w
		H = 11
		goto b
	}
	goto e2
hY:
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz - 4
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	eG = xC
	goto hZ
h8:
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = 0
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	ju = 4
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT + ju
	xU = m.G2
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	*(*int32)(unsafe.Add(a, uint32(xV))) = eH
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + ju
	goto h7
h0:
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG - 4
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	jr = xJ
	goto h1
h2:
	js = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	*(*int32)(unsafe.Add(a, uint32(js+16))) = au
	xL = *(*int32)(unsafe.Add(a, uint32(js+8)))
	eH = xL
	goto h3
h4:
	m.StepsLeft = b - 1
	Fn9660(m, eH)
	a = m.M
	b = m.StepsLeft
	xN = m.G1
	if xN == 1 {
		goto h8
	}
	goto h5
h6:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	x2 = m.G1
	if x2 == 2 {
		goto h9
	}
	eO = I
ia:
	x9 = m.G1
	if x9 == 2 {
		goto ib
	}
	jv = 0
ic:
	yg = m.G1
	if yg == 0 {
		goto id
	}
	eP = eO
ie:
	yi = m.G1
	jx = 0
	if base.B2i32(yi == jx)|base.B2i32(jv == jx) != 0 {
		goto ig
	}
ih:
	yk = m.G1
	if yk == 0 {
		goto ii
	}
ij:
	yv = m.G1
	if yv == 1 {
		y = eI
		z = eJ
		A = eK
		B = eL
		C = cz
		D = eM
		E = eN
		F = x
		G = w
		H = 12
		goto b
	}
	goto e6
h9:
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 - 4
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	eO = x8
	goto ia
ik:
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(ym))) = 0
	yn = m.G2
	yo = m.G2
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	jy = 4
	*(*int32)(unsafe.Add(a, uint32(yn))) = yp + jy
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = eP
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + jy
	goto ij
ib:
	ya = m.G2
	yb = m.G2
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(ya))) = yc - 4
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	jv = yf
	goto ic
id:
	jw = *(*int32)(unsafe.Add(a, uint32(eO+12)))
	*(*int32)(unsafe.Add(a, uint32(jw+16))) = cz
	yh = *(*int32)(unsafe.Add(a, uint32(jw+8)))
	eP = yh
	goto ie
ig:
	m.StepsLeft = b - 1
	Fn9660(m, eP)
	a = m.M
	b = m.StepsLeft
	yj = m.G1
	if yj == 1 {
		goto ik
	}
	goto ih
ii:
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = d + 28
	eR = d + 8
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn8082(m, eQ, eR)
	a = m.M
	b = m.StepsLeft
	yz = m.G1
	if yz == 1 {
		y = jz
		z = jA
		A = jB
		B = eR
		C = jD
		D = eQ
		E = jE
		F = x
		G = w
		H = 13
		goto b
	}
	goto fc
fd:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 4
	yM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.G0 = e + 32
	m.StepsLeft = b
	return yM
au:
	yO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = yO
	cD = e + 8
	goto av
aw:
	m.StepsLeft = b - 1
	yQ = Fn6660(m, cD)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		k = a0
		l = cD
		n = cA
		o = cB
		p = cC
		q = g
		r = 15
		goto a
	}
	cE = yQ
	goto ax
ay:
	jI = 0
	yT = m.G1
	if yT == 2 {
		goto il
	}
	cF = a0
	cG = cE
	jJ = jI
im:
	y1 = m.G1
	if y1 == 2 {
		goto in
	}
	eT = jI
io:
	y8 = m.G1
	if y8 != 0 {
		goto ip
	}
	cH = base.B2i32(cG == 2)
iq:
	y9 = m.G1
	if y9 == 0 {
		goto ir
	}
	cI = cH
is:
	zb = m.G1
	jK = 0
	if base.B2i32(zb == jK)|base.B2i32(eT == jK) != 0 {
		goto it
	}
iu:
	jL = cI
iv:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(eT == 1) != 0 {
		goto iw
	}
ix:
	zg = m.G1
	if zg == 0 {
		goto iy
	}
iz:
	zq = m.G1
	if zq == 1 {
		k = a0
		l = cE
		n = cA
		o = cB
		p = cC
		q = g
		r = 16
		goto a
	}
	goto az
il:
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW - 12
	yX = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(yX)))
	yY = *(*int32)(unsafe.Add(a, uint32(eS)))
	yZ = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	cF = yY
	cG = yZ
	jJ = y0
	goto im
ab:
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zi))) = jO
	zj = m.G2
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = zl + 4
	zm = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cF
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(eU)+8)) = jN
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 12
	goto iz
in:
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 - 4
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	eT = y7
	goto io
ip:
	cH = jJ
	goto iq
ir:
	if cH != 0 {
		jL = cH
		goto iv
	}
	za = *(*int32)(unsafe.Add(a, _consts[75]))
	cI = za
	goto is
it:
	m.StepsLeft = b - 1
	zc = Fn8499(m, cF, cI, cG)
	a = m.M
	b = m.StepsLeft
	zd = m.G1
	if zd == 1 {
		jN = cI
		jO = 0
		goto ab
	}
	goto iu
iw:
	m.StepsLeft = b - 1
	Fn4121(m, cF)
	a = m.M
	b = m.StepsLeft
	jM = 1
	zf = m.G1
	if zf == jM {
		jN = jL
		jO = jM
		goto ab
	}
	goto ix
iy:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	zt = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = zt
	zu = *(*int32)(unsafe.Add(a, _consts[14]))
	eZ = zu
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3992(m, eZ, 16961645, e)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		k = eZ
		l = cJ
		n = eW
		o = eX
		p = eY
		q = g
		r = 17
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, gV, gW, gX, gY, gZ, W, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, f, eb, ec, cN, cO, cP, cQ, cR, ed, cS, cT, cU, cV int32
	var cW, cX, ee, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, hs int32
	var ht, hu, hv, hw, hx, hy, n, hz, hA, bp, hB, hC, ef, da, aj, aL int32
	var hD, hE, eg, eh, bq, db, hF, ei, dc, hG, ej, hH, hI, br, hJ, dd int32
	var ek, el, hK, hL, aE, bs, em, hM, en, hN, de, eo, ep, eq, c, j int32
	var k, er, es, g, h, i, et, eu, o, p, q, ev, ew, ex, ey, ez int32
	var eA, Y, eB, r, Z, eC, eD, eE, eF, s, eG, hO, eH, eI, l, df int32
	var eJ, eK, eL, eM, af, aM, aN, au, ag, ay, hP, az, bt, dg, a8, aO int32
	var hQ, hR, eN, hS, d, hT, hU, hV, aF, eO, eP, hW, eQ, eR, bu, bv int32
	var dh, ap, hX, hY, hZ, e, h0, eS, di, h1, h2, bw, U, a9, h3, h4 int32
	var h5, aP, h6, h7, ba, h8, eT, h9, ia, ac, ib, ic, bb, bx, id, eU int32
	var ie, ig, by, ih, eV, eW, dj, bc, ad, ii, eX, eY, eZ, e0, dk, aa int32
	var ij, ik, il, dl, im, bz, in, io, bA, ip, iq, ir, bB, is, it, bC int32
	var iu, iv, iw, dm, ix, e1, dn, bd, iy, iz, iA, do, iB, bD, iC, iD int32
	var bE, iE, iF, iG, bF, iH, iI, bG, iJ, iK, iL, dp, iM, e2, dq, e3 int32
	var iN, e4, e5, e6, e7, ab, e8, e9, fa, as, ah, iO, iP, bH, aQ, iQ int32
	var fb, iR, iS, iT, bI, iU, iV, iW, bJ, iX, iY, iZ, a2, i0, i1, i2 int32
	var aR, bK, i3, i4, i5, bL, i6, i7, i8, aS, i9, ja, jb, dr, jc, jd int32
	var je, bM, jf, fc, fd, fe, aq, aG, aH, jg, bN, bO, jh, ff, fg, fh int32
	var ds, aT, dt, ji, jj, jk, av, jl, jm, bP, fi, fj, jn, du, bQ, bR int32
	var jo, fk, aA, fl, jp, bS, jq, jr, js, dv, jt, fm, dw, fn, fo, fp int32
	var fq, dx, dy, a3, ju, bT, fr, dz, bU, aU, jv, jw, bV, jx, jy, jz int32
	var bW, jA, jB, a4, jC, jD, jE, bX, jF, fs, aV, aw, ax, jG, jH, be int32
	var jI, ft, jJ, jK, jL, fu, dA, jM, dB, bY, bZ, b0, b1, b2, b3, jN int32
	var b4, aW, aX, at, aY, ak, al, am, an, ao, jO, bf, jP, jQ, jR, jS int32
	var jT, b5, jU, b6, jV, aI, dC, ai, dD, b7, aJ, aZ, jW, jX, jY, ae int32
	var jZ, b8, j0, fv, fw, b9, aK, j1, j2, j3, dE, j4, j5, ca, j6, j7 int32
	var j8, dF, j9, ka, bg, fx, kb, kc, kd, fy, fz, ke, kf, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, cb, cc, cd, ce, kg, kh, ki, cf, kj, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, kk, fR, fS, fT, fU, fV, bh, fW, cg int32
	var ch, ar, aB, kl, dG, ci, km, fX, fY, cj, ck, kn, fZ, ko, kp, kq int32
	var f0, cl, kr, f1, f2, ks, kt, dH, ku, kv, f3, f4, aC, a0, kw, cm int32
	var kx, f5, dI, dJ, f6, ky, dK, f7, kz, kA, dL, dM, cn, f8, a5, dN int32
	var co, dO, bi, kB, cp, kC, kD, kE, kF, kG, cq, kH, kI, kJ, kK, a1 int32
	var f9, ga, gb, kL, kM, kN, kO, kP, kQ, kR, cr, kS, kT, gc, kU, dP int32
	var aD, kV, gd, cs, kW, ge, dQ, kX, gf, kY, kZ, ct, k0, k1, gg, k2 int32
	var dR, k3, gh, gi, k4, k5, k6, dS, dT, dU, k7, k8, k9, la, lb, lc int32
	var cu, ld, le, lf, gj, lg, bj, lh, cv, li, dV, gk, gl, lj, dW, gm int32
	var gn, lk, ll, gp, dX, lm, gq, bk, gr, gs, gt, gu, ln, gv, lo, gw int32
	var lp, bl, a6, bm, cw, bn, bo, a7, lq, lr, gx, gy, cx, gz, gA, ls int32
	var lt, lu, gB, cy, lv, gC, gD, lw, lx, dY, gE, ly, gF, gG, gH, cz int32
	var lz, cA, cB, lA, lB, lC, dZ, lD, d0, d1, cC, d2, cD, cE, cF, cG int32
	var cH, lE, lF, lG, d3, d4, d5, gI, gJ, cI, gK, lH, gL, gM, gN, cJ int32
	var cK, d6, d7, lI, gO, lJ, lK, lL, gP, cL, lM, gQ, gR, lN, lO, d8 int32
	var lP, lQ, gS, lR, cM, d9, ea, lS, lT, lU, gT, lV, lW, lX, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, lY, lZ, l1, l2, l3, l4, X, l5 int32
	var l6, l7 int32
	var gU int64
	V = 0
	gV = m.G1
	if gV == 2 {
		goto w
	}
	f = l0
	eb = V
	ec = V
	cN = V
	cO = V
	cP = V
	cQ = V
	cR = V
	ed = V
	cS = V
	cT = V
	cU = V
	cV = V
	cW = V
	cX = V
	ee = V
	cY = V
	cZ = V
	c0 = V
	c1 = V
	c2 = V
	c3 = V
	c4 = V
	c5 = V
	c6 = V
	c7 = V
	c8 = V
	c9 = V
x:
	hs = m.G1
	if hs == 2 {
		goto y
	}
	n = V
z:
	hz = m.G1
	if hz == 0 {
		goto A
	}
	da = eb
	aj = ed
	aL = ee
B:
	hD = m.G1
	if hD == 0 {
		goto C
	}
	bq = da
	db = ec
D:
	hF = m.G1
	if bq != 0 {
		goto E
	}
	ei = 1
F:
	dc = 0
	hG = m.G1
	if base.B2i32(hG == dc)|base.B2i32(n == dc) != 0 {
		goto G
	}
	ej = dc
H:
	if ej != 0 {
		goto I
	}
	br = db
J:
	hJ = m.G1
	if hJ == 0 {
		goto K
	}
	ep = bq
	eq = br
	c = cP
	j = cS
	k = cT
	er = cU
	es = cW
	g = cX
	h = cY
	i = cZ
	et = c0
	eu = c5
	o = c6
	p = c7
	q = c8
L:
	ev = ep
	ew = eq
	ex = cN
	ey = cO
	ez = cQ
	eA = cR
	Y = er
	eB = cV
	r = es
	Z = et
	eC = c1
	eD = c2
	eE = c3
	eF = c4
	s = eu
	eG = c9
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = m.G1
	if hO == 0 {
		goto N
	}
	eI = ev
	l = eG
O:
	df = eI
	eJ = ew
	eK = ex
	eL = ey
	eM = ez
	af = eA
	aM = eB
	aN = eC
	au = eD
	ag = eE
	ay = eF
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	if hP != 0 {
		goto Q
	}
	az = df & 1
R:
	bt = eJ
	dg = eK
	a8 = eL
	aO = eM
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(n == 1) != 0 {
		goto T
	}
	d = bt
U:
	hT = m.G1
	if hT == 0 {
		goto V
	}
	dh = dg
	ap = a8
W:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(n == 2) != 0 {
		goto X
	}
	e = aO
Y:
	h0 = m.G1
	if h0 == 0 {
		goto Z
	}
	di = dh
aa:
	h1 = m.G1
	if h1 == 0 {
		goto ab
	}
	bw = az
	U = aM
	a9 = aN
ac:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(n == 3) != 0 {
		goto ad
	}
	aP = bw
ae:
	h6 = m.G1
	if h6 == 0 {
		goto af
	}
	ba = di
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	ac = ay
ai:
	ib = m.G1
	if ib == 0 {
		goto aj
	}
	bb = ba
	bx = a9
ak:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
	by = aP
am:
	ih = m.G1
	if ih == 0 {
		goto an
	}
	eW = by
ao:
	dj = eW
	bc = bb
	ad = bx
ap:
	ii = m.G1
	if ii == 0 {
		goto aq
	}
	dk = dj
	aa = au
ar:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(n == 6) != 0 {
		goto as
	}
	dl = dk
at:
	im = m.G1
	if im != 0 {
		goto au
	}
	bz = base.B2i32(dl != 1)
av:
	in = m.G1
	if in == 0 {
		goto aw
	}
	bA = bz
ax:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(n == 7) != 0 {
		goto ay
	}
	bB = bA
az:
	is = m.G1
	if is == 0 {
		goto aA
	}
	bC = bc
aB:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(n == 8) != 0 {
		goto aC
	}
	dm = bB
aD:
	ix = m.G1
	if dm != 0 {
		goto aE
	}
	e1 = 1
aF:
	if e1 == 0 {
		goto c
	}
	dn = dm
	bd = bC
aG:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(n == 9) != 0 {
		goto aH
	}
	do = dn
aI:
	iB = m.G1
	if iB != 0 {
		goto aJ
	}
	bD = base.B2i32(do != 1)
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	bE = bD
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(n == 10) != 0 {
		goto aN
	}
	bF = bE
aO:
	iH = m.G1
	if iH == 0 {
		goto aP
	}
	bG = bd
aQ:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 11) != 0 {
		goto aR
	}
	dp = bF
aS:
	iM = m.G1
	if dp != 0 {
		goto aT
	}
	e2 = 1
aU:
	if e2 == 0 {
		goto c
	}
	dq = dp
	e3 = bG
aV:
	iN = m.G1
	if iN == 0 {
		goto aW
	}
	e7 = dq
	ab = e3
	e8 = ag
aX:
	e9 = e7
	fa = ap
	as = af
	ah = e8
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = m.G1
	if iO == 0 {
		goto aZ
	}
	bH = e9
	aQ = fa
a0:
	iQ = m.G1
	if aQ != 0 {
		goto a1
	}
	fb = 1
a2:
	if fb != 0 {
		goto a3
	}
	fd = bH
	fe = aQ
a4:
	aq = fd
	aG = fe
	aH = as
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = m.G1
	if jg == 0 {
		goto a5
	}
	ds = aq
	aT = aG
	dt = aH
a6:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(n == 17) != 0 {
		goto a7
	}
	av = dt
a8:
	jl = m.G1
	if jl == 0 {
		goto a9
	}
	du = ds
	bQ = aT
	bR = av
ba:
	jo = m.G1
	if bQ != 0 {
		goto bb
	}
	fk = 1
bc:
	if fk == 0 {
		dx = du
		dy = bQ
		a3 = bR
		goto j
	}
	aA = du
	fl = bQ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp != 0 {
		goto be
	}
	bS = aA + d
bf:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(n == 18) != 0 {
		goto bg
	}
	dv = bS
bh:
	jt = m.G1
	if jt == 0 {
		goto bi
	}
	fp = aA
	fq = dv
bj:
	dx = fp
	dy = fq
	a3 = bR
j:
	ju = m.G1
	if ju == 0 {
		goto bk
	}
	dz = dx
	bU = dy
	aU = a3
k:
	jv = m.G1
	if jv == 0 {
		goto bl
	}
	bV = dz
bm:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(n == 19) != 0 {
		goto bn
	}
	bW = bV
bo:
	jA = m.G1
	if jA == 0 {
		goto bp
	}
	a4 = bU
bq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(n == 20) != 0 {
		goto br
	}
	bX = bW
bs:
	jF = m.G1
	if jF == 0 {
		goto bt
	}
	aV = bX
	aw = a4
	ax = aU
d:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	be = aV
bv:
	jI = m.G1
	if be != 0 {
		goto bw
	}
	ft = 1
bx:
	if ft != 0 {
		goto by
	}
	dA = be
bz:
	jM = m.G1
	if jM == 0 {
		goto bA
	}
	dB = dA
	bY = ab
	bZ = aw
	b0 = ax
	b1 = ad
	b2 = aa
	b3 = ah
l:
	jN = m.G1
	if jN == 0 {
		goto bB
	}
	b4 = dB
	aW = bY
	aX = bZ
	at = e
	aY = b0
	ak = U
	al = b1
	am = b2
	an = b3
	ao = ac
e:
	jO = m.G1
	if jO != 0 {
		goto bC
	}
	bf = s
bD:
	jP = m.G1
	if bf|jP == 0 {
		goto bE
	}
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(n == 22) != 0 {
		goto bF
	}
	b5 = d
bG:
	jU = m.G1
	if jU != 0 {
		goto bH
	}
	b6 = base.B2i32(b5 == 0)
bI:
	jV = m.G1
	if jV == 0 {
		goto bJ
	}
	aI = aY
bK:
	dC = b6
	ai = b5
	dD = aW
	b7 = aX
	aJ = Y
	aZ = Z
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(n == 23) != 0 {
		goto bM
	}
	ae = dC
bN:
	jZ = m.G1
	if jZ != 0 {
		goto bO
	}
	b8 = base.B2i32(ae <= 0)
bP:
	j0 = m.G1
	if j0 == 0 {
		goto bQ
	}
	b9 = b8
	aK = b7
bR:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(n == 24) != 0 {
		goto bS
	}
	dE = b9
bT:
	j4 = m.G1
	if j4 == 0 {
		goto bU
	}
	ca = dE
bV:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(n == 25) != 0 {
		goto bW
	}
	dF = ca
bX:
	j9 = m.G1
	ka = m.G1
	if ka != 0 {
		goto bY
	}
	bg = base.B2i32(ae == dF)
bZ:
	if bg != 0 {
		goto b0
	}
	fx = 1
b1:
	if fx != 0 {
		goto b2
	}
	fz = bg
b3:
	ke = m.G1
	if ke == 0 {
		goto b4
	}
	fG = fz
	fH = aJ
	fI = aZ
b5:
	cb = fG
	cc = aK
	cd = fH
	ce = fI
b6:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(n == 27) != 0 {
		goto b7
	}
	cf = ai
b8:
	kj = m.G1
	if cf != 0 {
		goto b9
	}
	fJ = 1
ca:
	if fJ == 0 {
		dC = ae
		ai = cf
		dD = cb
		b7 = cc
		aJ = cd
		aZ = ce
		goto bL
	}
	fK = ae
	fL = cf
	fM = cb
	fN = cc
	fO = aI
	fP = cd
	fQ = ce
cb:
	kk = m.G1
	if kk == 0 {
		goto cc
	}
	fT = fK
	fU = fL
cd:
	fV = fT
	bh = fU
	fW = fM
	cg = fN
	ch = fO
	ar = fP
	aB = fQ
ce:
	kl = m.G1
	if kl == 0 {
		goto cf
	}
	dG = fV
	ci = fW
cg:
	km = m.G1
	if km == 0 {
		goto ch
	}
	cj = dG
	ck = bh
ci:
	kn = m.G1
	if cj != 0 {
		goto cj
	}
	fZ = 1
ck:
	if fZ != 0 {
		goto cl
	}
	cl = ck
cm:
	kr = m.G1
	if kr == 0 {
		goto cn
	}
	f3 = cj
	f4 = cl
co:
	aC = f3
	a0 = f4
cp:
	kw = m.G1
	if kw != 0 {
		goto cq
	}
	cm = a0 & 8192
cr:
	kx = m.G1
	if kx == 0 {
		goto cs
	}
	a5 = a0
	dN = cm
	co = cg
	dO = at
	bi = ch
ct:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(n == 29) != 0 {
		goto cu
	}
	bj = dO
cv:
	lh = m.G1
	if lh == 0 {
		goto cw
	}
	bk = a5
	gr = dN
	gs = co
	gt = bj
	gu = bi
cx:
	ln = m.G1
	if ln == 0 {
		goto cy
	}
	bl = gr
	a6 = gs
	bm = gt
	cw = gu
	bn = j
	bo = k
	a7 = r
cz:
	lq = m.G1
	lr = m.G1
	if lr != 0 {
		goto cA
	}
	if a7 != 0 {
		gH = bk
		cz = cw
		goto cB
	}
	gx = 127
	gy = int32(uint32(bk)>>22) & gx
	cx = gy
	gz = base.B2i32(gy != gx)
cC:
	if gz != 0 {
		goto cD
	}
	gA = 1
cE:
	if gA != 0 {
		goto cF
	}
	cy = cx
cG:
	lv = m.G1
	if lv == 0 {
		goto cH
	}
	gF = cy
	gG = cw
cI:
	gH = gF
	cz = gG
cB:
	lz = m.G1
	if lz == 0 {
		goto cJ
	}
	cA = aC
	cB = gH
cK:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(n == 31) != 0 {
		goto cL
	}
	dZ = cB
cM:
	lD = m.G1
	if lD == 0 {
		goto cN
	}
cO:
	d0 = cA
	d1 = dZ
	cC = bl
	d2 = a6
	cD = bm
	cE = cz
	cF = bn
	cG = bo
	cH = a7
m:
	lE = m.G1
	if lE == 0 {
		goto cP
	}
	cJ = d0
	cK = d1
	d6 = d2
	d7 = c
cQ:
	lI = m.G1
	if cJ != 0 {
		goto cR
	}
	gO = 1
cS:
	if gO != 0 {
		goto cT
	}
	cL = cK
cU:
	lM = m.G1
	if lM == 0 {
		goto cV
	}
	cM = cJ
	d9 = cL
	ea = g
cW:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(n == 33) != 0 {
		goto cX
	}
	gT = cM
cY:
	lV = m.G1
	if lV == 0 {
		goto cZ
	}
c:
	lX = m.G1
	if lX == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 112
	gZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(W)))
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	g6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	g9 = *(*int32)(unsafe.Add(a, uint32(W)+40))
	ha = *(*int32)(unsafe.Add(a, uint32(W)+44))
	hb = *(*int32)(unsafe.Add(a, uint32(W)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(W)+52))
	hd = *(*int32)(unsafe.Add(a, uint32(W)+56))
	he = *(*int32)(unsafe.Add(a, uint32(W)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(W)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(W)+68))
	hh = *(*int32)(unsafe.Add(a, uint32(W)+72))
	hi = *(*int32)(unsafe.Add(a, uint32(W)+76))
	hj = *(*int32)(unsafe.Add(a, uint32(W)+80))
	hk = *(*int32)(unsafe.Add(a, uint32(W)+84))
	hl = *(*int32)(unsafe.Add(a, uint32(W)+88))
	hm = *(*int32)(unsafe.Add(a, uint32(W)+92))
	hn = *(*int32)(unsafe.Add(a, uint32(W)+96))
	ho = *(*int32)(unsafe.Add(a, uint32(W)+100))
	hp = *(*int32)(unsafe.Add(a, uint32(W)+104))
	hq = *(*int32)(unsafe.Add(a, uint32(W)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = g0
	eb = hr
	ec = g1
	cN = g2
	cO = g3
	cP = g4
	cQ = g5
	cR = g6
	ed = g7
	cS = g8
	cT = g9
	cU = ha
	cV = hb
	cW = hc
	cX = hd
	ee = he
	cY = hf
	cZ = hg
	c0 = hh
	c1 = hi
	c2 = hj
	c3 = hk
	c4 = hm
	c5 = hl
	c6 = hn
	c7 = ho
	c8 = hp
	c9 = hq
	goto x
a:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = T
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 + 4
	l4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(X)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(X)+108)) = S
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 112
	m.StepsLeft = b
	return 0
y:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	n = hy
	goto z
A:
	hA = m.G0
	bp = hA - 16
	m.G0 = bp
	hB = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(bp)+3)) = hB
	hC = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hC
	ef = *(*int32)(unsafe.Add(a, uint32(f+12)))
	da = base.B2i32(ef == 0)
	aj = bp
	aL = ef
	goto B
C:
	if da != 0 {
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = 127
	eh = int32(uint32(hE)>>22) & eg
	bq = base.B2i32(eh != eg)
	db = eh
	goto D
E:
	ei = hF
	goto F
G:
	ej = ei
	goto H
I:
	m.StepsLeft = b - 1
	hH = Fn3567(m, f)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		t = bq
		u = db
		v = cN
		w = cO
		x = cP
		y = cQ
		z = cR
		A = cS
		B = cT
		C = cU
		D = cV
		E = cW
		F = cX
		G = cY
		H = cZ
		I = c0
		J = c1
		K = c2
		L = c3
		N = c4
		O = c5
		P = c6
		Q = c7
		R = c8
		S = c9
		T = 0
		goto a
	}
	br = hH
	goto J
K:
	dd = f + 16
	ek = 0
	if br < ek {
		aE = ek
		goto n
	}
	el = br & 16777215
	hK = *(*int32)(unsafe.Add(a, _consts[56]))
	if hK <= el {
		aE = 0
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(el<<4)+uint32(_consts[57])))
	aE = hL
n:
	bs = 0
	em = 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	en = base.B2i32(hM&32 == bs)
	if en == bs {
		goto c1
	}
	de = dd
c2:
	eo = de + aL
	ep = en
	eq = eo
	c = aE
	j = de
	k = eo
	er = em
	es = bs
	g = dd
	h = aE + 48
	i = aE + 20
	et = bs
	eu = em
	o = aE + 12
	p = aE + 24
	q = aE + 28
	goto L
c1:
	hN = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = hN
	goto c2
N:
	eH = 0
	eI = eH
	l = base.B2i32(r != eH)
	goto O
Q:
	az = df
	goto R
T:
	m.StepsLeft = b - 1
	hR = Fn7104(m, c, j, bt, k)
	a = m.M
	b = m.StepsLeft
	eN = 1
	hS = m.G1
	if hS == eN {
		t = az
		u = bt
		v = dg
		w = a8
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eN
		goto a
	}
	d = hR
	goto U
V:
	hU = base.B2i32(d == 0)
	if d == 0 {
		b4 = az
		aW = hU
		aX = a8
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	hV = base.B2i32(az == 0)
	if az == 0 {
		bu = hV
		bv = a8
		goto f
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if 4294967270 <= uint32(aF&-33-91) {
		goto c3
	}
	hW = base.B2i32(uint32(aF-58) < 4294967286)
	if uint32(aF-58) < 4294967286 {
		bu = hW
		bv = aF
		goto f
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eR = base.B2i32(4294967269 < uint32(eQ&-33-91))
	if 4294967269 < uint32(eQ&-33-91) {
		b4 = az
		aW = eR
		aX = aF
		at = aO
		aY = af
		ak = aM
		al = aN
		am = au
		an = ag
		ao = ay
		goto e
	}
	bu = eR
	bv = aF
f:
	dh = bu
	ap = bv
	goto W
c3:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	eP = base.B2i32(uint32(eO-58) < 4294967286)
	if uint32(eO-58) < 4294967286 {
		bu = eP
		bv = aF
		goto f
	}
	b4 = az
	aW = eP
	aX = aF
	at = aO
	aY = af
	ak = aM
	al = aN
	am = au
	an = ag
	ao = ay
	goto e
X:
	m.StepsLeft = b - 1
	hY = Fn3608(m, d, k, c)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		t = az
		u = d
		v = dh
		w = ap
		x = c
		y = aO
		z = af
		A = j
		B = k
		C = Y
		D = aM
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = aN
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 2
		goto a
	}
	e = hY
	goto Y
Z:
	eS = base.B2i32(e <= 0)
	if e <= 0 {
		bt = d
		dg = eS
		a8 = ap
		aO = e
		goto S
	}
	di = eS
	goto aa
ab:
	h2 = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = h2
	U = d + e
	a9 = 4
	goto ac
ad:
	m.StepsLeft = b - 1
	h4 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		t = bw
		u = d
		v = di
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 3
		goto a
	}
	aP = h4
	goto ae
af:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = h7
	goto ag
ah:
	eT = 4
	m.StepsLeft = b - 1
	h9 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, aP, eT, c)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		t = aP
		u = d
		v = ba
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = a9
		K = au
		L = ag
		N = ay
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = eT
		goto a
	}
	ac = h9
	goto ai
aj:
	if ac != 0 {
		dj = aP
		bc = ba
		ad = a9
		goto ap
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = ic
	bx = 1
	goto ak
al:
	eU = 1
	m.StepsLeft = b - 1
	ie = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, aP, eU, c)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == eU {
		t = aP
		u = d
		v = bb
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = bx
		K = au
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 5
		goto a
	}
	by = ie
	goto am
an:
	eV = base.B2i32(by == 0)
	if by == 0 {
		dB = eV
		bY = bb
		bZ = ap
		b0 = af
		b1 = bx
		b2 = au
		b3 = ag
		goto l
	}
	eW = eV
	goto ao
aq:
	eX = 0
	eY = base.B2i32(e == eX)
	if eY == eX {
		goto c4
	}
	e0 = dj
c5:
	dk = e0
	aa = eY
	goto ar
c4:
	eZ = aj + 9
	base.MemoryCopy(m, eZ, d, e)
	e0 = eZ
	goto c5
as:
	m.StepsLeft = b - 1
	ik = Fn7646(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		t = dk
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 6
		goto a
	}
	dl = ik
	goto at
au:
	bz = dl
	goto av
aw:
	if bz != 0 {
		dn = bz
		bd = bc
		goto aG
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = io
	goto ax
ay:
	m.StepsLeft = b - 1
	iq = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		t = bA
		u = d
		v = bc
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 7
		goto a
	}
	bB = iq
	goto az
aA:
	it = *(*int32)(unsafe.Add(a, uint32(h)))
	bC = it
	goto aB
aC:
	m.StepsLeft = b - 1
	iv = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bB, ad, c)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		t = bB
		u = d
		v = bC
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 8
		goto a
	}
	dm = iv
	goto aD
aE:
	e1 = ix
	goto aF
aH:
	m.StepsLeft = b - 1
	iz = Fn7646(m, d, e, c)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		t = dn
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 9
		goto a
	}
	do = iz
	goto aI
aJ:
	bD = do
	goto aK
aL:
	if bD != 0 {
		dq = bD
		e3 = bd
		goto aV
	}
	iD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	iF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		t = bE
		u = d
		v = bd
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 10
		goto a
	}
	bF = iF
	goto aO
aP:
	iI = *(*int32)(unsafe.Add(a, uint32(h)))
	bG = iI
	goto aQ
aR:
	m.StepsLeft = b - 1
	iK = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bF, ad, c)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		t = bF
		u = d
		v = bG
		w = ap
		x = c
		y = e
		z = af
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ag
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 11
		goto a
	}
	dp = iK
	goto aS
aT:
	e2 = iM
	goto aU
aW:
	if aa == 0 {
		goto c6
	}
	e5 = dq
c7:
	e6 = 1
	e7 = e5
	ab = e - e6
	e8 = e6
	goto aX
c6:
	e4 = aj + 9
	base.MemoryCopy(m, d, e4, e)
	e5 = e4
	goto c7
aZ:
	if aa == 0 {
		goto c8
	}
c9:
	iP = *(*int32)(unsafe.Add(a, uint32(o)))
	bH = ab
	aQ = base.B2i32(iP <= 1)
	goto a0
c8:
	base.MemoryCopy(m, aj+9, d, e)
	goto c9
a1:
	fb = iQ
	goto a2
a3:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 12) != 0 {
		goto da
	}
	bI = bH
db:
	iU = m.G1
	if iU == 0 {
		goto dc
	}
	bJ = bI
dd:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(n == 13) != 0 {
		goto de
	}
	a2 = bJ
df:
	i0 = m.G1
	if i0 == 0 {
		goto dg
	}
	aR = a2
	bK = aQ
dh:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(n == 14) != 0 {
		goto di
	}
	bL = bK
dj:
	i6 = m.G1
	if i6 == 0 {
		goto dk
	}
	aS = bL
dl:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(n == 15) != 0 {
		goto dm
	}
	dr = aR
dn:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(n == 16) != 0 {
		goto do
	}
	bM = dr
dp:
	jf = m.G1
	if jf == 0 {
		goto dq
	}
	fd = bM
	fe = aS
	goto a4
da:
	m.StepsLeft = b - 1
	iS = Fn3608(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		t = bH
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 12
		goto a
	}
	bI = iS
	goto db
dc:
	iV = base.B2i32(bI <= 0)
	if bI <= 0 {
		aV = iV
		aw = aQ
		ax = as
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = iW
	goto dd
de:
	m.StepsLeft = b - 1
	iY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		t = bJ
		u = d
		v = ab
		w = aQ
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 13
		goto a
	}
	a2 = iY
	goto df
dg:
	i1 = base.B2i32(a2 == 0)
	if a2 == 0 {
		aV = a2
		aw = i1
		ax = as
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = a2 - 1
	bK = i2
	goto dh
di:
	m.StepsLeft = b - 1
	i4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, aR, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		t = aR
		u = d
		v = ab
		w = bK
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 14
		goto a
	}
	bL = i4
	goto dj
dk:
	i7 = base.B2i32(bL != e)
	if bL != e {
		aV = aR
		aw = i7
		ax = as
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = i8
	goto dl
dm:
	m.StepsLeft = b - 1
	ja = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aR, d, c)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		t = aR
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 15
		goto a
	}
	dr = ja
	goto dn
do:
	m.StepsLeft = b - 1
	jd = Fn3608(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		t = dr
		u = d
		v = ab
		w = aS
		x = c
		y = e
		z = as
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 16
		goto a
	}
	bM = jd
	goto dp
dq:
	fc = base.B2i32(bM <= 0)
	if bM <= 0 {
		aV = fc
		aw = aS
		ax = as
		goto d
	}
	dz = fc
	bU = aS
	aU = as
	goto k
a5:
	bN = aq + d
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if bO != 0 {
		fh = bO - 1
		*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(fh)
		ds = bN
		aT = aq
		dt = fh
		goto a6
	}
	jh = 255
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(jh)
	ff = aq - 1
	fg = base.B2i32(0 < aq)
	if 0 < aq {
		aq = ff
		aG = fg
		aH = bO
		goto b
	}
	aV = ff
	aw = fg
	ax = bO
	goto d
a7:
	m.StepsLeft = b - 1
	jj = Fn3608(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		t = ds
		u = d
		v = ab
		w = aT
		x = c
		y = e
		z = dt
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 17
		goto a
	}
	av = jj
	goto a8
a9:
	if 0 < av {
		goto dr
	}
	fj = base.B2i32(av != -1)
	if av != -1 {
		aq = ab
		aG = aT
		aH = fj
		goto b
	}
	jn = base.B2i32(ab <= aT)
	if ab <= aT {
		aq = ab
		aG = jn
		aH = fj
		goto b
	}
	du = ab
	bQ = base.B2i32(e == 1)
	bR = 0
	goto ba
dr:
	jm = base.B2i32(e == av)
	if e == av {
		dz = jm
		bU = aT
		aU = av
		goto k
	}
	bP = e - av
	if bP == 0 {
		aq = ab
		aG = bP
		aH = av
		goto b
	}
	fi = d + av
	base.MemoryFill(m, fi, int32(0), bP)
	aq = ab
	aG = bP
	aH = fi
	goto b
bb:
	fk = jo
	goto bc
be:
	bS = fl
	goto bf
bg:
	m.StepsLeft = b - 1
	jr = Fn3608(m, d, bS, c)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		t = aA
		u = d
		v = ab
		w = bS
		x = c
		y = e
		z = bR
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 18
		goto a
	}
	dv = jr
	goto bh
bi:
	fm = base.B2i32(dv == -1)
	if fm == 0 {
		goto ds
	}
	dw = 1
	fn = base.B2i32(dw < aA)
	fo = aA - dw
	if dw < aA {
		aA = fo
		fl = fn
		goto bd
	}
	fp = fo
	fq = fn
	goto bj
ds:
	dx = aA
	dy = fm
	a3 = aA
	goto j
bk:
	bT = e + (a3 ^ -1)
	if bT == 0 {
		aq = ab
		aG = bT
		aH = a3
		goto b
	}
	fr = d + a3 + 1
	base.MemoryFill(m, fr, int32(0), bT)
	aq = ab
	aG = bT
	aH = fr
	goto b
bl:
	jw = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = jw
	goto bm
bn:
	m.StepsLeft = b - 1
	jy = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		t = bV
		u = d
		v = ab
		w = bU
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 19
		goto a
	}
	bW = jy
	goto bo
bp:
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = jB
	goto bq
br:
	m.StepsLeft = b - 1
	jD = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, bW, ad, c)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		t = bW
		u = d
		v = ab
		w = a4
		x = c
		y = e
		z = aU
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 20
		goto a
	}
	bX = jD
	goto bs
bt:
	fs = base.B2i32(bX == 0)
	if bX == 0 {
		aV = fs
		aw = a4
		ax = aU
		goto d
	}
	e9 = fs
	fa = a4
	as = aU
	ah = ah + 1
	goto aY
bu:
	if aa == 0 {
		goto dt
	}
du:
	jH = base.B2i32(ah == 1)
	if ah == 1 {
		dB = jH
		bY = ab
		bZ = aw
		b0 = ax
		b1 = ad
		b2 = aa
		b3 = ah
		goto l
	}
	if aa == 0 {
		goto dv
	}
dw:
	be = base.B2i32(ac == 0)
	goto bv
dt:
	base.MemoryCopy(m, d, aj+9, e)
	goto du
dv:
	base.MemoryCopy(m, aj, aj+9, e)
	goto dw
bw:
	ft = jI
	goto bx
by:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(n == 21) != 0 {
		goto dx
	}
	fu = be
dy:
	dA = fu
	goto bz
dx:
	m.StepsLeft = b - 1
	jK = Fn7646(m, aj, e, c)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		t = be
		u = d
		v = ab
		w = aw
		x = c
		y = e
		z = ax
		A = j
		B = k
		C = Y
		D = U
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = ad
		K = aa
		L = ah
		N = ac
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 21
		goto a
	}
	fu = jK
	goto dy
bA:
	ev = dA
	ew = d
	ex = ab
	ey = aw
	ez = e
	eA = ax
	Y = e
	eB = U
	r = d
	Z = d - j
	eC = ad
	eD = aa
	eE = ah
	eF = ac
	s = 0
	eG = l
	goto M
bB:
	df = l
	eJ = d
	eK = bY
	eL = bZ
	eM = e
	af = b0
	aM = U
	aN = b1
	au = b2
	ag = b3
	ay = ac
	goto P
bC:
	bf = b4
	goto bD
bE:
	jQ = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = bf
	bh = jQ
	fW = aW
	cg = aX
	ch = aY
	ar = Y
	aB = Z
	goto ce
bF:
	m.StepsLeft = b - 1
	jS = Fn7104(m, c, j, k, k)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		t = bf
		u = d
		v = aW
		w = aX
		x = c
		y = at
		z = aY
		A = j
		B = k
		C = Y
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = Z
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 22
		goto a
	}
	b5 = jS
	goto bG
bH:
	b6 = bf
	goto bI
bJ:
	if b6 != 0 {
		fK = b6
		fL = b5
		fM = aW
		fN = aX
		fO = aY
		fP = Y
		fQ = Z
		goto cb
	}
	aI = c + 12
	goto bK
bM:
	m.StepsLeft = b - 1
	jX = Fn3608(m, ai, k, c)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		t = dC
		u = ai
		v = dD
		w = b7
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 23
		goto a
	}
	ae = jX
	goto bN
bO:
	b8 = dD
	goto bP
bQ:
	if b8 != 0 {
		cb = b8
		cc = b7
		cd = aJ
		ce = aZ
		goto b6
	}
	fv = 0
	fw = base.B2i32(ae == fv)
	if fw == fv {
		goto dz
	}
dA:
	b9 = aj + 9
	aK = fw
	goto bR
dz:
	base.MemoryCopy(m, aj+9, ai, ae)
	goto dA
bS:
	m.StepsLeft = b - 1
	j2 = Fn7646(m, b9, ae, c)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		t = ae
		u = ai
		v = b9
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 24
		goto a
	}
	dE = j2
	goto bT
bU:
	switch dE - 1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
o:
	ca = ae + ai
	goto bV
dC:
	if aK != 0 {
		goto o
	}
	base.MemoryCopy(m, ai, aj+9, ae)
	goto o
dB:
	if aK == 0 {
		goto dD
	}
dE:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j5 & -3145729
	goto c
dD:
	base.MemoryCopy(m, ai, aj+9, ae)
	goto dE
bW:
	m.StepsLeft = b - 1
	j7 = Fn3608(m, ai, ca, c)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		t = ae
		u = ai
		v = ca
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 25
		goto a
	}
	dF = j7
	goto bX
bY:
	bg = dF
	goto bZ
b0:
	fx = j9
	goto b1
b2:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(n == 26) != 0 {
		goto dF
	}
	fy = bg
dG:
	fz = fy
	goto b3
dF:
	m.StepsLeft = b - 1
	kc = Fn7646(m, ai, ae, c)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		t = ae
		u = ai
		v = bg
		w = aK
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = aJ
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aZ
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 26
		goto a
	}
	fy = kc
	goto dG
b4:
	kf = *(*int32)(unsafe.Add(a, uint32(aI)))
	fA = base.B2i32(kf != 1)
	if fA == 0 {
		goto dH
	}
	fD = fA
dI:
	if aK == 0 {
		goto dJ
	}
dK:
	fE = fD
	fF = ae
dL:
	fG = fE
	fH = fF
	fI = ai - j
	goto b5
dH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	fC = base.B2i32(fB&1 == 0)
	if fB&1 == 0 {
		fE = fC
		fF = aJ
		goto dL
	}
	fD = fC
	goto dI
dJ:
	base.MemoryCopy(m, aj, ai, ae)
	goto dK
b7:
	m.StepsLeft = b - 1
	kh = Fn7104(m, c, j, ai, k)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		t = ae
		u = ai
		v = cb
		w = cc
		x = c
		y = at
		z = aI
		A = j
		B = k
		C = cd
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = ce
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 27
		goto a
	}
	cf = kh
	goto b8
b9:
	fJ = kj
	goto ca
cc:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = fR & -3145729
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	fT = fR
	fU = fS
	goto cd
cf:
	dG = 1
	ci = base.B2i32(uint32(bh&532676608) < 12582912)
	goto cg
ch:
	if ci != 0 {
		aC = dG
		a0 = bh
		goto cp
	}
	fX = 127
	fY = int32(uint32(bh)>>22) & fX
	cj = base.B2i32(fY != fX)
	ck = fY
	goto ci
cj:
	fZ = kn
	goto ck
cl:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(n == 28) != 0 {
		goto dM
	}
	f0 = ck
dN:
	cl = f0
	goto cm
dM:
	m.StepsLeft = b - 1
	kp = Fn3567(m, f)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		t = cj
		u = ck
		v = ci
		w = cg
		x = c
		y = at
		z = ch
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 28
		goto a
	}
	f0 = kp
	goto dN
cn:
	f1 = 0
	if cl < f1 {
		dH = f1
		goto p
	}
	f2 = cl & 16777215
	ks = *(*int32)(unsafe.Add(a, _consts[56]))
	if ks <= f2 {
		dH = 0
		goto p
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f2<<4)+uint32(_consts[57])))
	dH = kt
p:
	ku = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	kv = *(*int32)(unsafe.Add(a, uint32(f)))
	f3 = ku
	f4 = kv
	goto co
cq:
	cm = ci
	goto cr
cs:
	if cm != 0 {
		bk = a0
		gr = cm
		gs = cg
		gt = at
		gu = ch
		goto cx
	}
	f5 = 0
	dI = f & 3
	dJ = base.B2i32(f == f5) | base.B2i32(dI != f5)
	if dJ != 0 {
		goto g
	}
	if a0&31 != 26 {
		goto g
	}
	if a0&118810 == 53274 {
		goto g
	}
	if a0&131072 != 0 {
		goto dO
	}
	f6 = 1610612736
dP:
	dK = f6
dQ:
	f7 = 66584576
	if dK&f7 != f7 {
		goto dR
	}
	kz = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(kz+16))))
	dL = kA
dS:
	dM = ar + aL
	cn = dM + aC
	f8 = base.B2i32(cn <= dL-16)
	if cn <= dL-16 {
		d0 = aC
		d1 = dM
		cC = f8
		d2 = dJ
		cD = cn
		cE = dI
		cF = j
		cG = k
		cH = r
		goto m
	}
	a5 = dM
	dN = f8
	co = dJ
	dO = cn
	bi = dI
	goto ct
g:
	ky = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dK = ky
	goto dQ
dO:
	f6 = 1879048193
	goto dP
dR:
	dL = int32(uint32(dK)>>17)&508 + 12
	goto dS
cu:
	cp = 0
	kC = m.G1
	if kC == 2 {
		goto dT
	}
	a1 = a5
	f9 = cp
	ga = cp
	gb = cp
dU:
	kL = m.G1
	if kL == 2 {
		goto dV
	}
	cr = cp
dW:
	kS = m.G1
	if kS == 0 {
		goto dX
	}
	dP = f9
	aD = ga
	gU = 0
dY:
	kV = m.G1
	if kV == 0 {
		goto dZ
	}
	dQ = gb
d0:
	kX = m.G1
	gf = 0
	if base.B2i32(kX == gf)|base.B2i32(cr == gf) != 0 {
		goto d1
	}
d2:
	kZ = m.G1
	if kZ == 0 {
		goto d3
	}
	ct = dQ
d4:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(cr == 1) != 0 {
		goto d5
	}
	dR = a1
d6:
	k3 = m.G1
	if k3 == 0 {
		goto d7
	}
	gh = dR
	gi = ct
d8:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(cr == 2) != 0 {
		goto d9
	}
ea:
	k6 = m.G1
	if k6 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lg = m.G1
	if lg == 1 {
		t = aC
		u = a5
		v = dN
		w = co
		x = c
		y = dO
		z = bi
		A = j
		B = k
		C = ar
		D = ak
		E = r
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 29
		goto a
	}
	bj = gj
	goto cv
dT:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 16
	kG = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(cq)))
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a1 = kH
	f9 = kK
	ga = kI
	gb = kJ
	goto dU
h:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dU
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = dS
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = dP
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 16
	gj = 0
	goto q
dV:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	cr = kR
	goto dW
dX:
	kT = m.G0
	gc = kT - 32
	m.G0 = gc
	kU = *(*int32)(unsafe.Add(a, _consts[14]))
	dP = kU
	aD = gc
	gU = base.I64_extend_i32_u(a1)
	goto dY
dZ:
	gd = base.I32_wrap_i64(gU)
	cs = aC + gd
	if uint32(gd) <= uint32(cs) {
		ct = cs
		goto d4
	}
	m.StepsLeft = b - 1
	kW = Fn4449(m)
	a = m.M
	b = m.StepsLeft
	if kW != 0 {
		gh = a1
		gi = cs
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aD+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aC
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ge
	dQ = cs
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn4450(m, dP, 16890970, aD)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		dS = a1
		dT = dQ
		dU = 0
		goto h
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	m.StepsLeft = b - 1
	k1 = Fn4591(m, ct)
	a = m.M
	b = m.StepsLeft
	gg = 1
	k2 = m.G1
	if k2 == gg {
		dS = a1
		dT = ct
		dU = gg
		goto h
	}
	dR = k1
	goto d6
d7:
	m.G0 = aD + 32
	gj = dR
	goto q
d9:
	m.StepsLeft = b - 1
	Fn4451(m)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		dS = gh
		dT = gi
		dU = 2
		goto h
	}
	goto ea
eb:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv&8192 != 0 {
		goto ec
	}
	dV = g
ed:
	gk = f + 12
	if co != 0 {
		goto i
	}
	if cv&31 != 26 {
		goto i
	}
	if cv&127002 == 53274 {
		goto i
	}
	if cv&131072 != 0 {
		goto ee
	}
	gl = 1610612736
ef:
	dW = gl
eg:
	gm = *(*int32)(unsafe.Add(a, uint32(gk)))
	gn = 66584576
	if dW&gn != gn {
		goto eh
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(lk+16))))
	gp = ll
ei:
	dX = gp - 16
	if dX == 0 {
		goto r
	}
	if dX == 0 {
		goto r
	}
	base.MemoryCopy(m, bj, dV, dX)
r:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = gm
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bj
	if f == 0 {
		goto s
	}
	if bi != 0 {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lm&-405505 | 8192
s:
	gq = f + 20
	*(*int32)(unsafe.Add(a, uint32(gq))) = a5
	d0 = gq
	d1 = a5
	cC = dV
	d2 = gm
	cD = bj
	cE = bi
	cF = j
	cG = gk
	cH = r
	goto m
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = li
	goto ed
i:
	lj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dW = lj
	goto eg
ee:
	gl = 1879048193
	goto ef
eh:
	gp = int32(uint32(dW)>>17)&508 + 12
	goto ei
cy:
	gv = f + 20
	lo = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = f + 16
	lp = *(*int32)(unsafe.Add(a, uint32(gw)))
	bl = gw
	a6 = ar + aL
	bm = gv
	cw = 1
	bn = lp
	bo = lo
	a7 = base.B2i32(uint32(bk&532676608) < 12582912)
	goto cz
cA:
	cx = bk
	gz = a7
	goto cC
cD:
	gA = lq
	goto cE
cF:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(n == 30) != 0 {
		goto ej
	}
	gB = cx
ek:
	cy = gB
	goto cG
ej:
	m.StepsLeft = b - 1
	lt = Fn3567(m, f)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		t = aC
		u = cx
		v = bl
		w = a6
		x = c
		y = bm
		z = cw
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 30
		goto a
	}
	gB = lt
	goto ek
cH:
	gC = 0
	if cy < gC {
		dY = gC
		goto t
	}
	gD = cy & 16777215
	lw = *(*int32)(unsafe.Add(a, _consts[56]))
	if lw <= gD {
		dY = 0
		goto t
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gD<<4)+uint32(_consts[57])))
	dY = lx
t:
	gE = dY + 12
	ly = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = gE
	gG = ly
	goto cI
cJ:
	cA = aC + a6
	cB = cz + bo
	goto cK
cL:
	m.StepsLeft = b - 1
	lB = Fn4609(m, bn, cA, cB)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		t = cA
		u = cB
		v = bl
		w = a6
		x = c
		y = bm
		z = cz
		A = bn
		B = bo
		C = ar
		D = ak
		E = a7
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 31
		goto a
	}
	dZ = lB
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = a6
	*(*int32)(unsafe.Add(a, uint32(bl))) = dZ
	goto cO
cP:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lF&32 != 0 {
		goto el
	}
	d3 = g
em:
	d4 = d3 + aB
	d5 = aL - aB
	if d5 != 0 {
		goto en
	}
eo:
	if ar != 0 {
		goto ep
	}
eq:
	gI = 12
	gJ = ar + aL
	*(*int32)(unsafe.Add(a, uint32(f+gI))) = gJ
	cI = *(*int32)(unsafe.Add(a, uint32(c+gI)))
	gK = gJ + d3
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(gK))) = uint8(lH)
	if cI < 2 {
		goto u
	}
	if cI == 0 {
		goto u
	}
	base.MemoryFill(m, gK, int32(0), cI)
u:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if gL&3145728 != 0 {
		goto c
	}
	gM = 127
	gN = int32(uint32(gL)>>22) & gM
	cJ = base.B2i32(gN != gM)
	cK = gN
	d6 = d5
	d7 = cI
	goto cQ
el:
	lG = *(*int32)(unsafe.Add(a, uint32(g)))
	d3 = lG
	goto em
en:
	base.MemoryCopy(m, d4+ar, d4, d5)
	goto eo
ep:
	base.MemoryCopy(m, d4, aj, ar)
	goto eq
cR:
	gO = lI
	goto cS
cT:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(n == 32) != 0 {
		goto er
	}
	gP = cK
es:
	cL = gP
	goto cU
er:
	m.StepsLeft = b - 1
	lK = Fn3567(m, f)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		t = cJ
		u = cK
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = g
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 32
		goto a
	}
	gP = lK
	goto es
cV:
	gQ = 0
	if cL < gQ {
		d8 = gQ
		goto v
	}
	gR = cL & 16777215
	lN = *(*int32)(unsafe.Add(a, _consts[56]))
	if lN <= gR {
		d8 = 0
		goto v
	}
	lO = *(*int32)(unsafe.Add(a, uint32(gR<<4)+uint32(_consts[57])))
	d8 = lO
v:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if lP&32 != 0 {
		goto et
	}
	gS = g
eu:
	lR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cM = lR
	d9 = d8
	ea = gS
	goto cW
et:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	gS = lQ
	goto eu
cX:
	m.StepsLeft = b - 1
	lT = Fn7539(m, ea, cM, d9)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		t = cM
		u = d9
		v = cC
		w = d6
		x = d7
		y = cD
		z = cE
		A = cF
		B = cG
		C = ar
		D = ak
		E = cH
		F = ea
		G = h
		H = i
		I = aB
		J = al
		K = am
		L = an
		N = ao
		O = s
		P = o
		Q = p
		R = q
		S = l
		T = 33
		goto a
	}
	gT = lT
	goto cY
cZ:
	lW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lW&-3145729 | gT
	goto c
c0:
	m.G0 = aj + 16
	m.StepsLeft = b
	return f
}
func Fn7731(m *base.Module, l0 int32) int32 {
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
	iZ = Fn3567(m, bF)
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
	i2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if i2 <= fY {
		c4 = 0
		goto k
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(fY<<4)+uint32(_consts[57])))
	c4 = i3
k:
	f0 = c4
	goto j
H:
	jf = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = jf
	goto I
J:
	m.StepsLeft = b - 1
	jh = Fn7526(m, bd, x, 0, D)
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
	jk = Fn3567(m, t)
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
	jp = *(*int32)(unsafe.Add(a, _consts[56]))
	if jp <= f3 {
		a0 = 0
		goto l
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f3<<4)+uint32(_consts[57])))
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
	jw = Fn3567(m, t)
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
	jz = *(*int32)(unsafe.Add(a, _consts[56]))
	if jz <= ga {
		c5 = 0
		goto m
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ga<<4)+uint32(_consts[57])))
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
	jF = Fn7539(m, bM, bO, bN)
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
	jM = Fn7613(m, t, bQ)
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
	kr = Fn3568(m, a3)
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
	kG = Fn3596(m, e, aO)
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
	kO = Fn7562(m, e, y, g2, 0)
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
	k0 = Fn7562(m, e, bY, g5, 0)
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
	g8 = *(*int32)(unsafe.Add(a, _consts[78]))
	if g8 == 0 {
		goto ed
	}
	dq = g8
ee:
	bo = dq
	a4 = base.B2i32(dq == u)
	goto bf
ed:
	g9 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[78])) = g9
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
	lo = Fn3596(m, bp, he)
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
	lu = Fn3596(m, b1, dt)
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
	dx = int32(*(*int8)(unsafe.Add(a, uint32(lO)+uint32(_consts[80]))))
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
	l2 = Fn7562(m, e, b8, ao, 0)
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
	l7 = *(*int32)(unsafe.Add(a, _consts[81]))
	b9 = l7
	goto eS
eT:
	m.StepsLeft = b - 1
	Fn3992(m, b9, 16875669, 0)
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
	mc = *(*int32)(unsafe.Add(a, _consts[81]))
	ca = mc
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn3992(m, ca, 16966925, 0)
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
	mh = *(*int32)(unsafe.Add(a, _consts[81]))
	cb = mh
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn3992(m, cb, 16789081, 0)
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
	mm = *(*int32)(unsafe.Add(a, _consts[14]))
	cc = mm
	goto fa
fb:
	m.StepsLeft = b - 1
	Fn3992(m, cc, 16965545, 0)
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
	ms = *(*int32)(unsafe.Add(a, _consts[81]))
	cf = ms
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3992(m, cf, 16875692, 0)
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
	mx = *(*int32)(unsafe.Add(a, _consts[81]))
	cg = mx
	goto bx
by:
	m.StepsLeft = b - 1
	Fn3992(m, cg, 16875669, 0)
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
	mC = *(*int32)(unsafe.Add(a, _consts[81]))
	ch = mC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3992(m, ch, 16895813, 0)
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
	mH = *(*int32)(unsafe.Add(a, _consts[81]))
	ci = mH
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3992(m, ci, 16875720, 0)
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
	mM = *(*int32)(unsafe.Add(a, _consts[81]))
	cj = mM
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn3992(m, cj, 16877656, 0)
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
	mR = *(*int32)(unsafe.Add(a, _consts[81]))
	ck = mR
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3992(m, ck, 16861428, 0)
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
	mW = Fn7562(m, e, cl, hP, 0)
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
	m0 = Fn7562(m, bx, bw, 2, 0)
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
	ek = int32(*(*int8)(unsafe.Add(a, uint32(m5)+uint32(_consts[80]))))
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
	m8 = Fn7562(m, az, cz, hW, 0)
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
	nd = *(*int32)(unsafe.Add(a, _consts[81]))
	cA = nd
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3992(m, cA, 16875470, 0)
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
	ni = *(*int32)(unsafe.Add(a, _consts[81]))
	cB = ni
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn3992(m, cB, 16875470, 0)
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
	nn = *(*int32)(unsafe.Add(a, _consts[81]))
	cC = nn
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3992(m, cC, 16895813, 0)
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
	ex = int32(*(*int8)(unsafe.Add(a, uint32(ns)+uint32(_consts[80]))))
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
	nB = Fn7562(m, aB, cH, aC, 0)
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
	nH = *(*int32)(unsafe.Add(a, _consts[81]))
	cI = nH
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn3992(m, cI, 16860388, 0)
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
	nM = *(*int32)(unsafe.Add(a, _consts[81]))
	cJ = nM
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn3992(m, cJ, 16875669, 0)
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
	nR = *(*int32)(unsafe.Add(a, _consts[81]))
	cK = nR
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn3992(m, cK, 16789081, 0)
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
	nW = *(*int32)(unsafe.Add(a, _consts[14]))
	cL = nW
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn3992(m, cL, 16965545, 0)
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
	n1 = *(*int32)(unsafe.Add(a, _consts[81]))
	cM = n1
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3992(m, cM, 16867886, 0)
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
	n6 = *(*int32)(unsafe.Add(a, _consts[81]))
	cN = n6
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3992(m, cN, 16897423, 0)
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
	oc = *(*int32)(unsafe.Add(a, _consts[82]))
	cW = oc
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn3992(m, cW, 16816847, bb)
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
	oh = *(*int32)(unsafe.Add(a, _consts[5]))
	cX = oh
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3992(m, cX, 16798089, 0)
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
	om = *(*int32)(unsafe.Add(a, _consts[81]))
	fK = om
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn3992(m, fK, 16847209, 0)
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
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, kU, kV, kW, kX, kY, ac, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, iw, H, cs, f, as, ix, N int32
	var aG, ak, a9, O, ee, aH, F, am, T, af, ap, lh, li, lj, lk, ll int32
	var lm, ln, g, lo, lp, iy, bU, c, lq, iz, iA, lr, ls, lt, lu, lv int32
	var lw, lx, aA, ly, lz, lA, lB, lC, lD, lE, iB, lF, iC, lG, lH, lI int32
	var iD, lJ, lK, iE, iF, lL, lM, lN, lO, lP, lQ, iG, lR, lS, lT, lU int32
	var lV, iH, lW, e, lX, lY, ct, iI, lZ, iJ, l5, l6, l7, l8, l9, iK int32
	var ma, mb, cu, iL, mc, ef, md, me, mf, mg, mh, mi, mj, mk, iM, ml int32
	var mm, eg, mn, iN, mo, mp, eh, mq, mr, ms, mt, mu, mv, iO, mw, mx int32
	var my, iP, iQ, mz, bV, mA, mB, ba, mC, mD, iR, cv, cw, mE, iS, ei int32
	var ej, mF, mG, mH, mI, mJ, mK, mL, mM, cx, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, iT, iU, mV, mW, iV, mX, mY, mZ, m0, m1, m2, iW, m3, m4 int32
	var m5, m6, m7, iX, m8, iY, ek, h, m9, iZ, bb, na, nb, av, aI, bW int32
	var i0, nc, bX, i1, nd, cy, i, bY, d, j, ne, i2, nf, ng, k, nh int32
	var ni, el, cz, aJ, bZ, em, en, nj, cA, aK, K, an, nk, nl, nm, G int32
	var nn, no, b0, np, cB, b1, nq, nr, ns, J, nt, nu, aL, bc, nv, aM int32
	var i3, i4, i5, eo, i6, i7, cC, cD, Q, b2, nw, nx, ny, U, nz, nA int32
	var i8, bd, cE, nB, aN, ep, nC, i9, ja, nD, cF, cG, eq, er, nE, nF int32
	var nG, es, b3, jb, et, nH, cH, b4, nI, nJ, nK, ag, nL, nM, jc, be int32
	var cI, nN, aO, eu, nO, jd, je, nP, cJ, cK, ev, ew, nQ, nR, nS, ex int32
	var aq, jf, ey, nT, cL, aP, nU, nV, nW, ao, nX, nY, b5, nZ, ez, aQ int32
	var n0, b6, n1, aR, n2, bf, n3, eA, cM, cN, cO, cP, bg, n4, n5, n6 int32
	var aS, n7, bh, n8, n9, jg, cQ, eB, jh, ji, jj, jk, eC, eD, eE, eF int32
	var eG, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, oa int32
	var ob, c5, oc, od, oe, b7, b8, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, of, og, c6, c7, oh, oi, oj, jl, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ok, ol, c8, om, on, oo int32
	var c9, jm, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, op int32
	var oq, or, da, db, os, ot, ou, jn, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, ov, ow, dc, ox, oy, oz, jo, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, oA, oB, dd, oC, oD int32
	var oE, jp, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, oF, oG, de, oH, oI, oJ, fS, jq, fT, fU, fV, bv int32
	var fW, b9, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, oK, oL, df int32
	var dg, oM, oN, oO, jr, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, oP, oQ, dh, oR, oS, oT, gr, js, gs int32
	var gt, gu, bw, gv, ca, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var oU, oV, di, dj, oW, oX, oY, jt, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, oZ, o0, dk, o1, o2, o3 int32
	var cb, bx, aT, aU, aB, at, aV, ax, aC, aW, aX, aY, aD, aZ, a0, a1 int32
	var a2, a3, a4, o4, ju, o5, o6, o7, o8, o9, jv, pa, pb, dl, jw, pc int32
	var gZ, pd, pe, pf, pg, ph, pi, pj, pk, jx, pl, pm, g0, pn, jy, po int32
	var pp, g1, pq, pr, ps, pt, pu, pv, jz, pw, px, py, jA, pz, dm, pA int32
	var pB, pC, dn, pD, pE, jB, jC, pF, do, dp, pG, pH, pI, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, cc, bJ, bK, cd, bL, bM, bN, bO int32
	var pJ, jD, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, g2, dB, dC int32
	var g3, dD, g4, dE, dF, pK, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, pL, dG, jE, jF, jG, jH int32
	var ar, ah, a5, aw, aE, L, X, a6, I, P, a7, Y, V, W, Z, R int32
	var aa, ab, S, pM, ce, jI, dH, jJ, hp, jK, aF, hq, hr, jL, a8, jM int32
	var cf, jN, hs, jO, cg, dI, dJ, dK, dL, ht, ai, ad, pN, dM, hu, dN int32
	var jP, jQ, hv, jR, jS, dO, hw, au, pO, ch, ci, pP, pQ, pR, pS, pT int32
	var pU, hx, pV, pW, pX, dP, hy, dQ, pY, pZ, p0, p1, p2, p3, p4, hz int32
	var p5, jT, p6, p7, dR, p8, jU, p9, qa, jV, jW, qb, qc, qd, qe, qf int32
	var qg, hA, qh, qi, qj, jX, qk, hB, ql, jY, hC, hD, qm, jZ, j0, j1 int32
	var hE, ay, qn, qo, j2, dS, az, qp, dT, qq, qr, qs, qt, qu, qv, j3 int32
	var qw, qx, dU, hF, qy, qz, qA, qB, qC, qD, qE, qF, j4, qG, qH, j5 int32
	var qI, qJ, qK, qL, qM, qN, qO, j6, qP, qQ, qR, j7, qS, dV, qT, qU int32
	var qV, hG, qW, cj, qX, dW, qY, qZ, q0, q1, q2, q3, j8, q4, q5, dX int32
	var hH, q6, q7, q8, q9, ra, rb, rc, rd, j9, re, rf, ka, rg, rh, ri int32
	var rj, rk, rl, rm, kb, rn, ro, rp, kc, rq, dY, rr, kd, rs, rt, ru int32
	var rv, rw, hI, rx, ry, rz, dZ, hJ, ke, rA, rB, rC, rD, rE, rF, rG int32
	var kf, rH, rI, hK, rJ, kg, rK, rL, kh, rM, rN, rO, rP, rQ, rR, rS int32
	var hL, rT, rU, rV, ki, rW, kj, ck, rX, kk, hM, bP, bQ, bR, rY, rZ int32
	var r0, r1, r2, r3, r4, r5, hN, r6, r7, r8, r9, sa, sb, sc, sd, kl int32
	var km, se, sf, sg, sh, si, hO, sj, sk, sl, d0, hP, kn, sm, sn, so int32
	var sp, sq, sr, ss, ko, st, su, hQ, sv, kp, kq, sw, sx, kr, sy, sz int32
	var sA, sB, sC, sD, sE, hR, sF, sG, sH, ks, sI, kt, sJ, sK, sL, sM int32
	var sN, sO, ku, sP, sQ, sR, sS, sT, kv, sU, bS, sV, kw, d1, bT, sW int32
	var sX, sY, kx, sZ, s0, cl, s1, ky, s2, s3, s4, s5, s6, hS, s7, s8 int32
	var s9, hT, hU, kz, ta, tb, tc, td, te, tf, tg, hV, th, ti, cm, tj int32
	var d2, d3, tk, kA, tl, tm, kB, tn, d4, to, hW, tp, tq, kC, tr, kD int32
	var kE, ts, tt, tu, tv, tw, tx, hX, ty, tz, tA, kF, tB, d5, tC, tD int32
	var tE, tF, tG, tH, tI, tJ, hY, tK, tL, tM, tN, tO, tP, tQ, tR, kG int32
	var tS, tT, tU, tV, tW, tX, tY, kH, tZ, t0, t1, t2, t3, t4, t5, kI int32
	var hZ, h0, h1, h2, h3, t6, t7, d6, t8, t9, ua, h4, h5, h6, h7, h8 int32
	var d7, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, d8, ub, kJ int32
	var im, d9, in, ea, io, aj, ip, iq, ir, eb, is, cn, it, iu, co, cp int32
	var cq, cr, iv, uc, ec, ud, kK, ue, kL, kM, kN, kO, kP, kQ, ed, uf int32
	var ug, uh, kR, kS, kT, ui, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, uj, uk, ul, um, un, uo, ae int32
	var up, uq, ur int32
	var us, ut, uu int64
	al = 0
	kU = m.G1
	if kU == 2 {
		goto G
	}
	iw = l0
	H = l1
	cs = l2
	f = l3
	as = l4
	ix = al
	N = al
	aG = al
	ak = al
	a9 = al
	O = al
	ee = al
	aH = al
	F = al
	am = al
	T = al
	af = al
	ap = al
H:
	lh = m.G1
	if lh == 2 {
		goto I
	}
	g = al
J:
	lo = m.G1
	if lo == 0 {
		goto K
	}
	bU = iw
	c = ix
L:
	lq = m.G1
	iz = 0
	if base.B2i32(lq == iz)|base.B2i32(g == iz) != 0 {
		goto M
	}
	e = ee
N:
	lX = m.G1
	lY = m.G1
	if lY != 0 {
		goto O
	}
	ct = base.B2i32(e == 2)
P:
	if ct != 0 {
		goto Q
	}
	iI = 1
R:
	if iI != 0 {
		goto S
	}
	kS = bU
	kT = c
T:
	ui = m.G1
	if ui == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 72
	kY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(kY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	k4 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	k5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	k7 = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	k9 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	la = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	lb = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	lc = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	ld = *(*int32)(unsafe.Add(a, uint32(ac)+60))
	le = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	lf = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	lg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iw = kZ
	H = lg
	cs = k0
	f = k1
	as = k2
	ix = k3
	N = k4
	aG = k5
	ak = k6
	a9 = k7
	O = k8
	ee = k9
	aH = la
	F = lb
	am = lc
	T = ld
	af = le
	ap = lf
	goto H
a:
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = E
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 4
	uo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(uo)))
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
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 72
	m.StepsLeft = b
	return 0
I:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	g = ln
	goto J
K:
	lp = m.G0
	iy = lp - 176
	m.G0 = iy
	bU = 2
	c = iy
	goto L
M:
	iA = 0
	lr = m.G1
	if lr == 2 {
		goto V
	}
	aA = cs
W:
	ly = m.G1
	if ly == 2 {
		goto X
	}
	iB = iA
Y:
	lF = m.G1
	if lF != 0 {
		goto Z
	}
	iC = base.B2i32(aA == 0)
aa:
	lG = m.G1
	if lG == 0 {
		goto ab
	}
ac:
	lI = m.G1
	iD = 0
	if base.B2i32(lI == iD)|base.B2i32(iB == iD) != 0 {
		goto ad
	}
	iE = aA
ae:
	iF = iE
af:
	lL = m.G1
	if lL == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	lW = m.G1
	if lW == 1 {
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
		x = ee
		y = aH
		z = F
		A = am
		B = T
		C = af
		D = ap
		E = 0
		goto a
	}
	e = iH
	goto N
V:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	aA = lx
	goto W
ah:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	iG = 4
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + iG
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = aA
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + iG
	iH = 0
	goto g
X:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	iB = lE
	goto Y
Z:
	iC = iA
	goto aa
ab:
	if iC != 0 {
		goto h
	}
	if aA&3 != 0 {
		goto h
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if lH&31 == 5 {
		iF = aA
		goto af
	}
h:
	goto ac
ad:
	m.StepsLeft = b - 1
	lJ = Fn6095(m, aA, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		goto ah
	}
	iE = lJ
	goto ae
ag:
	iH = iF
	goto g
O:
	ct = cs
	goto P
Q:
	iI = lX
	goto R
S:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(g == 1) != 0 {
		goto ai
	}
	bV = bU
aj:
	mA = m.G1
	if mA == 0 {
		goto ak
	}
	ba = ct
al:
	mC = m.G1
	if mC == 0 {
		goto am
	}
	cv = bV
	cw = a9
an:
	mE = m.G1
	if mE == 0 {
		goto ao
	}
	ej = cv
ap:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	iY = cw
ar:
	ek = ej
	h = iY
i:
	m9 = m.G1
	if m9 == 0 {
		goto as
	}
	cy = ek
	i = ba
	bY = as
	d = aG
	j = aH
at:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(g == 3) != 0 {
		goto au
	}
	k = ap
av:
	nh = m.G1
	if nh == 0 {
		goto aw
	}
	cA = cy
	aK = bY
	K = ak
	an = am
ax:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(g == 4) != 0 {
		goto ay
	}
	G = af
az:
	nn = m.G1
	if nn == 0 {
		goto aA
	}
	cB = cA
	b1 = aK
aB:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(g == 5) != 0 {
		goto aC
	}
	J = T
aD:
	nt = m.G1
	if nt == 0 {
		goto aE
	}
	cC = cB
	cD = b1
	Q = N
	b2 = O
aF:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	U = an
aH:
	nz = m.G1
	if nz == 0 {
		goto aI
	}
	bd = cC
	cE = cD
aJ:
	nB = m.G1
	if nB == 0 {
		goto aK
	}
	cF = bd
	cG = H
	eq = cE
	er = b2
aL:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	nG = m.G1
	if nG == 0 {
		goto aO
	}
	es = cF
	b3 = cG
	jb = eq
	et = er
aP:
	nH = m.G1
	if nH == 0 {
		goto aQ
	}
	cH = es
	b4 = jb
aR:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 8) != 0 {
		goto aS
	}
	ag = et
aT:
	nL = m.G1
	if nL == 0 {
		goto aU
	}
	be = cH
	cI = b4
aV:
	nN = m.G1
	if nN == 0 {
		goto aW
	}
	cJ = be
	cK = b3
	ev = cI
	ew = F
aX:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(g == 9) != 0 {
		goto aY
	}
aZ:
	nS = m.G1
	if nS == 0 {
		goto a0
	}
	ex = cJ
	aq = cK
	jf = ev
	ey = ew
a1:
	nT = m.G1
	if nT == 0 {
		goto a2
	}
	cL = ex
	aP = jf
a3:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(g == 10) != 0 {
		goto a4
	}
	ao = ey
a5:
	nX = m.G1
	if nX == 0 {
		goto a6
	}
	cM = cL
	cN = aP
	cO = Q
	cP = K
	bg = h
a7:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	aS = cN
a9:
	n7 = m.G1
	if n7 == 0 {
		goto ba
	}
	eG = cM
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
	oa = m.G1
	if oa == 0 {
		goto bb
	}
	c5 = eG
bc:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 12) != 0 {
		goto bd
	}
be:
	oe = m.G1
	if oe == 0 {
		goto bf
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
	of = m.G1
	if of == 0 {
		goto bg
	}
	c6 = b7
	c7 = b8
bh:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 13) != 0 {
		goto bi
	}
bj:
	oj = m.G1
	if oj == 0 {
		goto bk
	}
	jl = c6
	eH = c7
	eI = bi
	eJ = bj
	eK = bk
	eL = bl
	eM = bm
	eN = bn
	eO = bo
	eP = bp
	eQ = bq
	eR = br
	eS = bs
	eT = bt
	eU = bu
bl:
	ok = m.G1
	if ok == 0 {
		goto bm
	}
	c8 = jl
bn:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
bp:
	oo = m.G1
	if oo == 0 {
		goto bq
	}
	c9 = c8
	jm = eH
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
	e7 = eU
br:
	op = m.G1
	if op == 0 {
		goto bs
	}
	da = c9
	db = jm
bt:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 15) != 0 {
		goto bu
	}
bv:
	ou = m.G1
	if ou == 0 {
		goto bw
	}
	jn = da
	e8 = db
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
	fl = e7
bx:
	ov = m.G1
	if ov == 0 {
		goto by
	}
	dc = jn
bz:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(g == 16) != 0 {
		goto bA
	}
bB:
	oz = m.G1
	if oz == 0 {
		goto bC
	}
	jo = dc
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
	fz = fl
bD:
	oA = m.G1
	if oA == 0 {
		goto bE
	}
	dd = jo
bF:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(g == 17) != 0 {
		goto bG
	}
bH:
	oE = m.G1
	if oE == 0 {
		goto bI
	}
	jp = dd
	fA = fm
	fB = fn
	fC = f
	fD = fo
	fE = c
	fF = g
	fG = fp
	fH = fq
	fI = fr
	fJ = fs
	fK = ft
	fL = e
	fM = fu
	fN = fv
	fO = fw
	fP = fx
	fQ = fy
	fR = fz
bJ:
	oF = m.G1
	if oF == 0 {
		goto bK
	}
	de = jp
bL:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(fF == 18) != 0 {
		goto bM
	}
bN:
	oJ = m.G1
	if oJ == 0 {
		goto bO
	}
	fS = de
	jq = fA
	fT = fB
	fU = fC
	fV = fD
	bv = fE
	fW = fF
	b9 = fG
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
	f7 = fR
bP:
	oK = m.G1
	if oK == 0 {
		goto bQ
	}
	df = fS
	dg = jq
bR:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(fW == 19) != 0 {
		goto bS
	}
bT:
	oO = m.G1
	if oO == 0 {
		goto bU
	}
	jr = df
	f8 = dg
	f9 = fT
	ga = fU
	gb = fV
	gc = bv
	gd = fW
	ge = b9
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
	gq = f7
bV:
	oP = m.G1
	if oP == 0 {
		goto bW
	}
	dh = jr
bX:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(gd == 20) != 0 {
		goto bY
	}
bZ:
	oT = m.G1
	if oT == 0 {
		goto b0
	}
	gr = dh
	js = f8
	gs = f9
	gt = ga
	gu = gb
	bw = gc
	gv = gd
	ca = ge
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
b1:
	oU = m.G1
	if oU == 0 {
		goto b2
	}
	di = gr
	dj = js
b3:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(gv == 21) != 0 {
		goto b4
	}
b5:
	oY = m.G1
	if oY == 0 {
		goto b6
	}
	jt = di
	gH = dj
	gI = gs
	gJ = gt
	gK = gu
	gL = bw
	gM = gv
	gN = ca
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
	gY = gG
b7:
	oZ = m.G1
	if oZ == 0 {
		goto b8
	}
	dk = jt
b9:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(gM == 22) != 0 {
		goto ca
	}
cb:
	o3 = m.G1
	if o3 == 0 {
		goto cc
	}
	cb = dk
	bx = gH
	aT = gI
	aU = gJ
	aB = gK
	at = gL
	aV = gM
	ax = gN
	aC = gO
	aW = gP
	aX = gQ
	aY = gR
	aD = gS
	aZ = gT
	a0 = gU
	a1 = gV
	a2 = gW
	a3 = gX
	a4 = gY
e:
	o4 = m.G1
	if base.B2i32(o4 == 0)|base.B2i32(aV == 23) != 0 {
		goto cd
	}
	dm = cb
ce:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(aV == 24) != 0 {
		goto cf
	}
	dn = dm
cg:
	pD = m.G1
	if pD == 0 {
		goto ch
	}
	do = dn
	dp = bx
ci:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(aV == 25) != 0 {
		goto cj
	}
ck:
	pI = m.G1
	if pI == 0 {
		goto cl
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
	pJ = m.G1
	if pJ == 0 {
		goto cm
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
	g2 = cc
	dB = bJ
	dC = bK
	g3 = cd
	dD = bL
	g4 = bM
	dE = bN
	dF = bO
k:
	pK = m.G1
	if pK == 0 {
		goto cn
	}
	g6 = dq
	g7 = dr
	g8 = ds
	g9 = dt
	ha = du
	hb = dv
	hc = dw
	hd = dx
	he = dy
	hf = dz
	hg = dA
	hh = g2
	hi = dB
	hj = dC
	hk = g3
	hl = dD
	hm = g4
	hn = dE
	ho = dF
l:
	pL = m.G1
	if pL == 0 {
		goto co
	}
	jE = hh
	jF = hk
	jG = hm
	jH = hn
cp:
	ar = g6
	ah = g7
	a5 = g8
	aw = g9
	aE = ha
	L = hb
	X = hc
	a6 = hd
	I = he
	P = hf
	a7 = hg
	Y = jE
	V = hi
	W = hj
	Z = jF
	R = hl
	aa = jG
	ab = jH
	S = ho
b:
	pM = m.G1
	if pM == 0 {
		goto cq
	}
	dK = ar
	dL = a5
	ht = aE
	ai = a6
	ad = a7
cr:
	pN = m.G1
	if pN == 0 {
		goto cs
	}
	dO = dK
	hw = dL
	au = ht
ct:
	pO = m.G1
	if pO == 0 {
		goto cu
	}
	ch = dO
	ci = hw
cv:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(X == 26) != 0 {
		goto cw
	}
	hB = aw
cx:
	ql = m.G1
	if ql == 0 {
		j1 = ch
		hE = ci
		ay = hB
		goto cy
	}
	jY = ch
	hC = ci
	hD = hB
cz:
	qm = m.G1
	if qm == 0 {
		goto cA
	}
	j0 = jY
cB:
	j1 = j0
	hE = hC
	ay = hD
cy:
	qn = m.G1
	if qn == 0 {
		goto cC
	}
	dS = j1
	az = hE
cD:
	qp = m.G1
	if qp == 0 {
		goto cE
	}
	dT = dS
cF:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(X == 27) != 0 {
		goto cG
	}
	dV = dT
cH:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(X == 28) != 0 {
		goto cI
	}
	hG = dV
cJ:
	qW = m.G1
	if qW == 0 {
		ck = hG
		goto cK
	}
	cj = hG
cL:
	qX = m.G1
	if qX == 0 {
		goto cM
	}
	dW = cj
cN:
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(X == 29) != 0 {
		goto cO
	}
	dY = dW
cP:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(X == 30) != 0 {
		goto cQ
	}
	kj = dY
cR:
	ck = kj
cK:
	rX = m.G1
	if rX == 0 {
		goto cS
	}
	hM = ck
	bP = az
	bQ = ay
	bR = au
cT:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(X == 31) != 0 {
		goto cU
	}
	bS = hM
cV:
	sV = m.G1
	if sV == 0 {
		goto cW
	}
	d1 = ah
	bT = L
cX:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(X == 32) != 0 {
		goto cY
	}
	kx = d1
cZ:
	sZ = m.G1
	if sZ == 0 {
		goto c0
	}
	cl = kx
c1:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(X == 33) != 0 {
		goto c2
	}
	d5 = bS
c3:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(X == 34) != 0 {
		goto c4
	}
c5:
	t5 = m.G1
	if t5 == 0 {
		goto c6
	}
	kI = d5
	hZ = cl
	h0 = bP
	h1 = bQ
	h2 = bR
	h3 = bT
c7:
	t6 = m.G1
	if t6 == 0 {
		goto c8
	}
	d6 = kI
c9:
	t8 = m.G1
	if base.B2i32(t8 == 0)|base.B2i32(X == 35) != 0 {
		goto da
	}
db:
	ua = m.G1
	if ua == 0 {
		goto dc
	}
	h4 = d6
	h5 = hZ
	h6 = h0
	h7 = h1
	h8 = h2
	d7 = h3
	h9 = X
	ia = ai
	ib = I
	ic = P
	id = ad
	ie = Y
	ig = V
	ih = W
	ii = Z
	ij = R
	ik = aa
	il = ab
	d8 = S
m:
	ub = m.G1
	if ub == 0 {
		goto dd
	}
	kJ = ic
de:
	im = h4
	d9 = h5
	in = h6
	ea = h7
	io = h8
	aj = d7
	ip = h9
	iq = ia
	ir = ib
	eb = kJ
	is = id
	cn = ie
	it = ig
	iu = ih
	co = ii
	cp = ij
	cq = ik
	cr = il
	iv = d8
n:
	uc = m.G1
	if uc == 0 {
		goto df
	}
	ed = im
dg:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(ip == 36) != 0 {
		goto dh
	}
	kR = ed
di:
	kS = kR
	kT = aj
	goto T
ai:
	iJ = 0
	l5 = m.G1
	if l5 == 2 {
		goto dj
	}
	cu = e
	iL = iJ
dk:
	mc = m.G1
	if mc != 0 {
		goto dl
	}
	ef = 0
dm:
	md = m.G1
	me = m.G1
	if me == 2 {
		goto dn
	}
	iM = iJ
do:
	if base.B2i32(md == 0)|base.B2i32(iM == 0) != 0 {
		goto dp
	}
	eg = cu
dq:
	mn = m.G1
	if mn == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iQ = 1
	mz = m.G1
	if mz == iQ {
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
		E = iQ
		goto a
	}
	bV = iP
	goto aj
ds:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = 0
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = cu
	*(*int32)(unsafe.Add(a, uint32(iO)+4)) = ef
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	iP = 0
	goto o
dj:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 8
	l9 = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(iK)))
	mb = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	cu = ma
	iL = mb
	goto dk
dl:
	ef = iL
	goto dm
dn:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	iM = mk
	goto do
dp:
	m.StepsLeft = b - 1
	ml = Fn3567(m, cu)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		goto ds
	}
	eg = ml
	goto dq
dr:
	if eg < 0 {
		eh = ef
		goto p
	}
	iN = eg & 16777215
	mo = *(*int32)(unsafe.Add(a, _consts[56]))
	if mo <= iN {
		eh = 0
		goto p
	}
	mp = *(*int32)(unsafe.Add(a, uint32(iN<<4)+uint32(_consts[57])))
	eh = mp
p:
	iP = eh
	goto o
ak:
	mB = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	ba = base.B2i32(mB != 1)
	goto al
am:
	if ba != 0 {
		eG = bV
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
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bV+71))))
	iR = mD & 1
	if iR != 0 {
		eG = iR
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
	goto an
ao:
	if cv != 0 {
		ek = cv
		h = cw
		goto i
	}
	iS = 0
	ei = base.B2i32(as&1 == iS)
	if ei != iS {
		ej = ei
		goto ap
	}
	ek = ei
	h = as >> 1
	goto i
aq:
	mG = m.G1
	if mG == 2 {
		goto dt
	}
	cx = as
du:
	mN = m.G1
	mO = m.G1
	if mO == 2 {
		goto dv
	}
	iT = 0
dw:
	if base.B2i32(mN == 0)|base.B2i32(iT == 0) != 0 {
		goto dx
	}
	iV = cx
dy:
	mX = m.G1
	if mX == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m8 = m.G1
	if m8 == 1 {
		l = ej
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
	iY = iX
	goto ar
dt:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cx = mM
	goto du
dA:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = iU
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	iW = 4
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + iW
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = cx
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + iW
	iX = 0
	goto q
dv:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	iT = mU
	goto dw
dx:
	iU = 0
	m.StepsLeft = b - 1
	mV = Fn5925(m, cx, iU)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto dA
	}
	iV = mV
	goto dy
dz:
	iX = iV
	goto q
as:
	iZ = e + 16
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if na&32 != 0 {
		goto dB
	}
	av = iZ
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = av
	aI = bb + av
	if uint32(av) < uint32(aI) {
		goto dD
	}
dE:
	cy = c + 172
	i = bb
	bY = c + 168
	d = aI
	j = av
	goto at
dB:
	nb = *(*int32)(unsafe.Add(a, uint32(iZ)))
	av = nb
	goto dC
dD:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	i0 = base.B2i32(bW == 32)
	if bW == 32 {
		b7 = bW
		b8 = H
		bi = bb
		bj = i0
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
	nc = base.B2i32(4294967290 < uint32(bW-14))
	if 4294967290 < uint32(bW-14) {
		b7 = nc
		b8 = H
		bi = bb
		bj = i0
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
	i1 = base.B2i32(bX == 32)
	if bX == 32 {
		b7 = bX
		b8 = H
		bi = bb
		bj = i1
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
	nd = base.B2i32(4294967291 <= uint32(bX-14))
	if 4294967291 <= uint32(bX-14) {
		b7 = nd
		b8 = H
		bi = bb
		bj = i1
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
	goto dE
au:
	i2 = 1
	m.StepsLeft = b - 1
	nf = Fn3280(m, j, i, cy, bY, 10, i2)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == i2 {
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
	k = nf
	goto av
aw:
	ni = base.B2i32(k == 2)
	if k == 2 {
		jl = ni
		eH = H
		eI = i
		eJ = bY
		eK = N
		eL = d
		eM = ak
		eN = h
		eO = O
		eP = j
		eQ = F
		eR = am
		eS = T
		eT = af
		eU = k
		goto bl
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+168))
	cz = base.B2i32(uint32(el) <= 3)
	if uint32(el) <= 3 {
		c9 = el
		jm = H
		eV = i
		eW = cz
		eX = N
		eY = d
		eZ = ak
		e0 = h
		e1 = O
		e2 = j
		e3 = F
		e4 = am
		e5 = T
		e6 = af
		e7 = k
		goto br
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aJ == d {
		goto dF
	}
	em = 2
	en = -1
	if d-aJ <= 0 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if nj != 45 {
		g6 = aJ
		g7 = H
		g8 = i
		g9 = f
		ha = cz
		hb = c
		hc = g
		hd = N
		he = d
		hf = em
		hg = h
		hh = O
		hi = e
		hj = j
		hk = F
		hl = en
		hm = T
		hn = af
		ho = k
		goto l
	}
	cA = aJ + 1
	aK = c + 172
	K = em
	an = en
	goto ax
dF:
	bZ = -1
	h4 = aJ
	h5 = H
	h6 = i
	h7 = f
	h8 = cz
	d7 = c
	h9 = g
	ia = N
	ib = d
	ic = ak
	id = h
	ie = bZ
	ig = e
	ih = j
	ii = bZ
	ij = bZ
	ik = bZ
	il = bZ
	d8 = k
	goto m
ay:
	m.StepsLeft = b - 1
	nl = Fn8308(m, cA, d, aK, 16837903)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == 1 {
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
	G = nl
	goto az
aA:
	no = base.B2i32(16 <= uint32(G))
	if 16 <= uint32(G) {
		jn = no
		e8 = H
		e9 = i
		fa = aK
		fb = N
		fc = d
		fd = K
		fe = h
		ff = O
		fg = j
		fh = F
		fi = an
		fj = T
		fk = G
		fl = k
		goto bx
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
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if np != 45 {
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
		g2 = O
		dB = e
		dC = j
		g3 = F
		dD = an
		g4 = T
		dE = G
		dF = k
		goto k
	}
	cB = b0 + 1
	b1 = c + 172
	goto aB
aC:
	m.StepsLeft = b - 1
	nr = Fn8308(m, cB, d, b1, 16781491)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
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
	J = nr
	goto aD
aE:
	nu = base.B2i32(32 <= uint32(J))
	if 32 <= uint32(J) {
		jo = nu
		fm = H
		fn = i
		fo = b1
		fp = N
		fq = d
		fr = K
		fs = h
		ft = O
		fu = j
		fv = F
		fw = an
		fx = J
		fy = G
		fz = k
		goto bD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bc = d - aL
	nv = base.B2i32(bc <= 0)
	if bc <= 0 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = nv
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
	i3 = base.B2i32(aM == 84)
	if i3 == 0 {
		goto dG
	}
	i5 = i3
dH:
	if bc == 1 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i5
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
	eo = aL + 1
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = base.B2i32(uint32((i6-58)&255) < 246)
	if uint32((i6-58)&255) < 246 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = i7
		bD = c
		bE = g
		bF = eo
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
	cD = i7
	Q = eo
	b2 = aM
	goto aF
dG:
	i4 = base.B2i32(aM != 32)
	if aM != 32 {
		by = aL
		bz = H
		bA = i
		bB = f
		bC = bc
		bD = c
		bE = g
		bF = i4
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
	i5 = i4
	goto dH
aG:
	m.StepsLeft = b - 1
	nx = Fn8308(m, Q, d, cC, 16820206)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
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
	U = nx
	goto aH
aI:
	nA = base.B2i32(32 <= uint32(U))
	if 32 <= uint32(U) {
		jp = nA
		fA = H
		fB = i
		fC = f
		fD = cD
		fE = c
		fF = g
		fG = Q
		fH = d
		fI = K
		fJ = h
		fK = b2
		fL = e
		fM = j
		fN = F
		fO = U
		fP = J
		fQ = G
		fR = k
		goto bJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bd = i8
	cE = base.B2i32(d-i8 <= 0)
	goto aJ
aK:
	if cE == 0 {
		goto dI
	}
	i9 = cE
	ja = b2
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bd - Q + 1
	nD = *(*int32)(unsafe.Add(a, _consts[14]))
	cF = nD
	cG = c + 48
	eq = i9
	er = ja
	goto aL
dI:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ep = base.B2i32(aN == 58)
	if aN == 58 {
		es = bd
		b3 = H
		jb = aN
		et = ep
		goto aP
	}
	nC = base.B2i32(aN == 46)
	if aN == 46 {
		fS = bd
		jq = nC
		fT = i
		fU = f
		fV = aN
		bv = c
		fW = g
		b9 = Q
		fX = d
		fY = K
		fZ = h
		f0 = ep
		f1 = e
		f2 = j
		f3 = F
		f4 = U
		f5 = J
		f6 = G
		f7 = k
		goto bP
	}
	i9 = aN
	ja = ep
	goto dJ
aM:
	m.StepsLeft = b - 1
	Fn3992(m, cF, 16811328, cG)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		l = cF
		n = cG
		o = i
		p = f
		q = eq
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = er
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
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cH = es + 1
	b4 = c + 172
	goto aR
aS:
	m.StepsLeft = b - 1
	nJ = Fn8308(m, cH, d, b4, 16844494)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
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
		w = et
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
	ag = nJ
	goto aT
aU:
	nM = base.B2i32(64 <= uint32(ag))
	if 64 <= uint32(ag) {
		jr = nM
		f8 = b3
		f9 = i
		ga = f
		gb = b4
		gc = c
		gd = g
		ge = Q
		gf = d
		gg = K
		gh = h
		gi = ag
		gj = e
		gk = j
		gl = F
		gm = U
		gn = J
		gp = G
		gq = k
		goto bV
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	be = jc
	cI = base.B2i32(d-jc <= 0)
	goto aV
aW:
	if cI == 0 {
		goto dK
	}
	jd = cI
	je = F
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = be - Q + 1
	nP = *(*int32)(unsafe.Add(a, _consts[14]))
	cJ = nP
	cK = c + 80
	ev = jd
	ew = je
	goto aX
dK:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eu = base.B2i32(aO == 58)
	if aO == 58 {
		ex = be
		aq = b3
		jf = aO
		ey = eu
		goto a1
	}
	nO = base.B2i32(aO == 46)
	if aO == 46 {
		gr = be
		js = nO
		gs = i
		gt = f
		gu = aO
		bw = c
		gv = g
		ca = Q
		gw = d
		gx = K
		gy = h
		gz = ag
		gA = e
		gB = j
		gC = eu
		gD = U
		gE = J
		gF = G
		gG = k
		goto b1
	}
	jd = aO
	je = eu
	goto dL
aY:
	m.StepsLeft = b - 1
	Fn3992(m, cJ, 16811351, cK)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		l = cJ
		n = cK
		o = i
		p = f
		q = ev
		r = c
		s = Q
		t = d
		u = K
		v = h
		w = ag
		x = e
		y = j
		z = ew
		A = U
		B = J
		C = G
		D = k
		E = 9
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	cL = ex + 1
	aP = c + 172
	goto a3
a4:
	m.StepsLeft = b - 1
	nV = Fn8308(m, cL, d, aP, 16908227)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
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
		z = ey
		A = U
		B = J
		C = G
		D = k
		E = 10
		goto a
	}
	ao = nV
	goto a5
a6:
	nY = base.B2i32(64 <= uint32(ao))
	if 64 <= uint32(ao) {
		jt = nY
		gH = aq
		gI = i
		gJ = f
		gK = aP
		gL = c
		gM = g
		gN = Q
		gO = d
		gP = K
		gQ = h
		gR = ag
		gS = e
		gT = j
		gU = ao
		gV = U
		gW = J
		gX = G
		gY = k
		goto b7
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
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if nZ != 46 {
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
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ez
	aQ = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aQ
	n0 = base.B2i32(h == ez)
	if h == ez {
		cb = n0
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
	n1 = base.B2i32(b6 <= 0)
	if b6 <= 0 {
		cb = n1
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
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aQ))))
	if uint32((n2-58)&255) < 246 {
		goto dN
	}
	bf = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bf
	if uint32(h) <= uint32(bf) {
		eA = bf
		goto r
	}
	if bf < b6 {
		aR = bf
		goto dM
	}
	eA = bf
r:
	cM = eA
	cN = aQ
	cO = c + 172
	cP = 2
	bg = c + 168
	goto a7
dN:
	n3 = base.B2i32(aR == 0)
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
		aX = n3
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
	eA = aR
	goto r
a8:
	m.StepsLeft = b - 1
	n5 = Fn3280(m, cN, cM, cO, bg, 10, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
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
	aS = n5
	goto a9
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+172))
	n8 = base.B2i32(aS == 2)
	if aS == 2 {
		ar = bh
		ah = aq
		a5 = i
		aw = f
		aE = aS
		L = c
		X = g
		a6 = n8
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
	n9 = base.B2i32(uint32(d) <= uint32(bh))
	if uint32(d) <= uint32(bh) {
		eD = bh
		eE = i
		eF = n9
		goto s
	}
	jg = i + j
	cQ = bh
	eB = jg - bh
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	ji = base.B2i32(uint32(jh-58) < 4294967286)
	if uint32(jh-58) < 4294967286 {
		eD = cQ
		eE = eB
		eF = ji
		goto s
	}
	jj = 1
	jk = cQ + jj
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jk
	eC = eB - jj
	if eC != 0 {
		cQ = jk
		eB = eC
		goto dO
	}
	eD = jg
	eE = eC
	eF = ji
s:
	ar = eD
	ah = aq
	a5 = eE
	aw = f
	aE = aS
	L = c
	X = g
	a6 = eF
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
bb:
	ob = *(*int32)(unsafe.Add(a, _consts[14]))
	c5 = ob
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3992(m, c5, 16861923, 0)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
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
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = e
	og = *(*int32)(unsafe.Add(a, _consts[14]))
	c6 = og
	c7 = c + 128
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3992(m, c6, 16993553, c7)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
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
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ol = *(*int32)(unsafe.Add(a, _consts[14]))
	c8 = ol
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3992(m, c8, 16993553, c)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		l = c8
		n = eH
		o = eI
		p = f
		q = eJ
		r = c
		s = eK
		t = eL
		u = eM
		v = eN
		w = eO
		x = e
		y = eP
		z = eQ
		A = eR
		B = eS
		C = eT
		D = eU
		E = 14
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oq - c9
	or = *(*int32)(unsafe.Add(a, _consts[14]))
	da = or
	db = c + 16
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3992(m, da, 16811409, db)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		l = da
		n = db
		o = eV
		p = f
		q = eW
		r = c
		s = eX
		t = eY
		u = eZ
		v = e0
		w = e1
		x = e
		y = e2
		z = e3
		A = e4
		B = e5
		C = e6
		D = e7
		E = 15
		goto a
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ow = *(*int32)(unsafe.Add(a, _consts[14]))
	dc = ow
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3992(m, dc, 16884026, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		l = dc
		n = e8
		o = e9
		p = f
		q = fa
		r = c
		s = fb
		t = fc
		u = fd
		v = fe
		w = ff
		x = e
		y = fg
		z = fh
		A = fi
		B = fj
		C = fk
		D = fl
		E = 16
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	oB = *(*int32)(unsafe.Add(a, _consts[14]))
	dd = oB
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3992(m, dd, 16883793, 0)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		l = dd
		n = fm
		o = fn
		p = f
		q = fo
		r = c
		s = fp
		t = fq
		u = fr
		v = fs
		w = ft
		x = e
		y = fu
		z = fv
		A = fw
		B = fx
		C = fy
		D = fz
		E = 17
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	oG = *(*int32)(unsafe.Add(a, _consts[14]))
	de = oG
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3992(m, de, 16884008, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		l = de
		n = fA
		o = fB
		p = fC
		q = fD
		r = fE
		s = fG
		t = fH
		u = fI
		v = fJ
		w = fK
		x = fL
		y = fM
		z = fN
		A = fO
		B = fP
		C = fQ
		D = fR
		E = 18
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(bv)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(bv)+64)) = fS - b9 + 1
	oL = *(*int32)(unsafe.Add(a, _consts[14]))
	df = oL
	dg = bv - -64
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3992(m, df, 16811509, dg)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		l = df
		n = dg
		o = fT
		p = fU
		q = fV
		r = bv
		s = b9
		t = fX
		u = fY
		v = fZ
		w = f0
		x = f1
		y = f2
		z = f3
		A = f4
		B = f5
		C = f6
		D = f7
		E = 19
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	oQ = *(*int32)(unsafe.Add(a, _consts[14]))
	dh = oQ
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3992(m, dh, 16884043, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		l = dh
		n = f8
		o = f9
		p = ga
		q = gb
		r = gc
		s = ge
		t = gf
		u = gg
		v = gh
		w = gi
		x = gj
		y = gk
		z = gl
		A = gm
		B = gn
		C = gp
		D = gq
		E = 20
		goto a
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(bw)+100)) = ca
	*(*int32)(unsafe.Add(a, uint32(bw)+96)) = gr - ca + 1
	oV = *(*int32)(unsafe.Add(a, _consts[14]))
	di = oV
	dj = bw + 96
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn3992(m, di, 16811546, dj)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		l = di
		n = dj
		o = gs
		p = gt
		q = gu
		r = bw
		s = ca
		t = gw
		u = gx
		v = gy
		w = gz
		x = gA
		y = gB
		z = gC
		A = gD
		B = gE
		C = gF
		D = gG
		E = 21
		goto a
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	o0 = *(*int32)(unsafe.Add(a, _consts[14]))
	dk = o0
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3992(m, dk, 16884106, 0)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		l = dk
		n = gH
		o = gI
		p = gJ
		q = gK
		r = gL
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = gS
		y = gT
		z = gU
		A = gV
		B = gW
		C = gX
		D = gY
		E = 22
		goto a
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	ju = 0
	o5 = m.G1
	if o5 == 2 {
		goto dP
	}
	dl = aD
	jw = ju
dQ:
	pc = m.G1
	if pc != 0 {
		goto dR
	}
	gZ = 0
dS:
	pd = m.G1
	pe = m.G1
	if pe == 2 {
		goto dT
	}
	jx = ju
dU:
	if base.B2i32(pd == 0)|base.B2i32(jx == 0) != 0 {
		goto dV
	}
	g0 = dl
dW:
	pn = m.G1
	if pn == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pz = m.G1
	if pz == 1 {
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
	dm = jA
	goto ce
dY:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = dl
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = gZ
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 8
	jA = 0
	goto t
dP:
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 - 8
	o9 = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(o9)))
	pa = *(*int32)(unsafe.Add(a, uint32(jv)))
	pb = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	dl = pa
	jw = pb
	goto dQ
dR:
	gZ = jw
	goto dS
dT:
	pf = m.G2
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = ph - 4
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	jx = pk
	goto dU
dV:
	m.StepsLeft = b - 1
	pl = Fn3567(m, dl)
	a = m.M
	b = m.StepsLeft
	pm = m.G1
	if pm == 1 {
		goto dY
	}
	g0 = pl
	goto dW
dX:
	if g0 < 0 {
		g1 = gZ
		goto u
	}
	jy = g0 & 16777215
	po = *(*int32)(unsafe.Add(a, _consts[56]))
	if po <= jy {
		g1 = 0
		goto u
	}
	pp = *(*int32)(unsafe.Add(a, uint32(jy<<4)+uint32(_consts[57])))
	g1 = pp
u:
	jA = g1
	goto t
cf:
	m.StepsLeft = b - 1
	pB = Fn3608(m, aB, aC, dm)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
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
	dn = pB
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(at)+116)) = ax
	pE = *(*int32)(unsafe.Add(a, uint32(at)+172))
	jB = 0
	if jB < dn {
		goto dZ
	}
	jC = jB
d0:
	*(*int32)(unsafe.Add(a, uint32(at)+112)) = pE + (jC - ax)
	pF = *(*int32)(unsafe.Add(a, _consts[14]))
	do = pF
	dp = at + 112
	goto ci
dZ:
	jC = dn
	goto d0
cj:
	m.StepsLeft = b - 1
	Fn3992(m, do, 16811374, dp)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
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
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	jD = -1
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
	Y = jD
	V = bJ
	W = bK
	Z = jD
	R = bL
	aa = bM
	ab = bN
	S = bO
	goto b
cn:
	g5 = -1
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
	Y = g5
	V = dB
	W = dC
	Z = g5
	R = dD
	aa = g5
	ab = dE
	S = dF
	goto b
co:
	dG = -1
	jE = dG
	jF = dG
	jG = dG
	jH = dG
	goto cp
cq:
	if uint32(I) <= uint32(ar) {
		aF = ar
		hq = aE
		hr = ar
		goto v
	}
	ce = ar
	jI = I - ar
d1:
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
	hq = dH
	hr = ce
v:
	if uint32(I) <= uint32(aF) {
		goto d2
	}
	jL = I - aF
	a8 = aF
	jM = jL
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if cf == 32 {
		goto d4
	}
	if 4294967290 < uint32(cf-14) {
		goto d5
	}
	jN = 1
	hs = a8 + jN
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hs
	jO = jM - jN
	if jO != 0 {
		a8 = hs
		jM = jO
		goto d3
	}
	cg = hs
	dI = cf
	dJ = jL + aF
f:
	dK = cg
	dL = base.B2i32(uint32(I) <= uint32(cg))
	ht = dI
	ai = dJ
	ad = hr
	goto cr
d6:
	aF = hp
	hq = dH
	hr = I
	goto v
w:
	jJ = 1
	hp = ce + jJ
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = hp
	jK = jI - jJ
	if jK != 0 {
		ce = hp
		jI = jK
		goto d1
	}
	goto d6
d2:
	cg = aF
	dI = hq
	dJ = aF
	goto f
d4:
	cg = a8
	dI = cf
	dJ = a8
	goto f
d5:
	cg = a8
	dI = cf
	dJ = a8
	goto f
cs:
	if dL == 0 {
		goto d7
	}
	jR = dL
	jS = ht
d8:
	dO = base.B2i32(uint32(ai) <= uint32(ad))
	hw = jR
	au = jS
	goto ct
d7:
	dM = dK
	hu = I - dK
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	if base.B2i32(dN != 32)&base.B2i32(uint32(dN-14) < 4294967291) != 0 {
		hM = dM
		bP = hu
		bQ = aw
		bR = dN
		goto cT
	}
	jP = 1
	jQ = dM + jP
	*(*int32)(unsafe.Add(a, uint32(L)+172)) = jQ
	hv = hu - jP
	if hv != 0 {
		dM = jQ
		hu = hv
		goto d9
	}
	jR = hv
	jS = dN
	goto d8
cu:
	if dO != 0 {
		jY = dO
		hC = hw
		hD = aw
		goto cz
	}
	ch = ad - W
	ci = ai - ad
	goto cv
cw:
	pQ = m.G1
	if pQ == 2 {
		goto ea
	}
	dP = V
	hy = ch
	dQ = ci
eb:
	pY = m.G1
	if pY == 2 {
		goto ec
	}
	hz = 0
ed:
	p5 = m.G1
	jT = 0
	if base.B2i32(p5 == jT)|base.B2i32(hz == jT) != 0 {
		goto ee
	}
	dR = dQ
ef:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(hz == 1) != 0 {
		goto eg
	}
eh:
	qa = m.G1
	if qa == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	qk = m.G1
	if qk == 1 {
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
	hB = jX
	goto cx
ea:
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT - 12
	pU = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(pU)))
	pV = *(*int32)(unsafe.Add(a, uint32(hx)))
	pW = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	dP = pV
	hy = pW
	dQ = pX
	goto eb
y:
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = jW
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 4
	qg = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dP
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(hA)+8)) = jV
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj + 12
	jX = 0
	goto x
ec:
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 - 4
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	hz = p4
	goto ed
ee:
	m.StepsLeft = b - 1
	p6 = Fn7621(m, dP, hy, dQ)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		jV = dQ
		jW = 0
		goto y
	}
	dR = p6
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn7607(m, dR, dP)
	a = m.M
	b = m.StepsLeft
	jU = 1
	p9 = m.G1
	if p9 == jU {
		jV = dR
		jW = jU
		goto y
	}
	goto eh
ei:
	jX = dR
	goto x
cA:
	jZ = base.B2i32(R == -1)
	if R == -1 {
		kI = jZ
		hZ = ah
		h0 = hC
		h1 = hD
		h2 = au
		h3 = L
		goto c7
	}
	j0 = jZ
	goto cB
cC:
	qo = base.B2i32(P == 2)
	if P == 2 {
		h4 = qo
		h5 = ah
		h6 = hE
		h7 = ay
		h8 = au
		d7 = L
		h9 = X
		ia = ai
		ib = I
		ic = P
		id = ad
		ie = Y
		ig = V
		ih = W
		ii = Z
		ij = R
		ik = aa
		il = ab
		d8 = S
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(L)+168))
	dS = j2
	az = base.B2i32(8 < uint32(j2))
	goto cD
cE:
	if az != 0 {
		cj = dS
		goto cL
	}
	dT = 9 - dS
	goto cF
cG:
	qr = m.G1
	if qr == 2 {
		goto ej
	}
	dU = 10
	hF = dT
ek:
	qy = m.G1
	qz = m.G1
	if qz == 2 {
		goto el
	}
	j4 = 0
em:
	if base.B2i32(qy == 0)|base.B2i32(j4 == 0) != 0 {
		goto en
	}
	j5 = dU
eo:
	qI = m.G1
	if qI == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	qS = m.G1
	if qS == 1 {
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
	dV = j7
	goto cH
ej:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 8
	qv = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(qv)))
	qw = *(*int32)(unsafe.Add(a, uint32(j3)))
	qx = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	dU = qw
	hF = qx
	goto ek
eq:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = 0
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dU
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = hF
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 8
	j7 = 0
	goto z
el:
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC - 4
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	j4 = qF
	goto em
en:
	m.StepsLeft = b - 1
	qG = Fn5908(m, dU, hF)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		goto eq
	}
	j5 = qG
	goto eo
ep:
	j7 = j5
	goto z
cI:
	m.StepsLeft = b - 1
	qU = Fn5912(m, P, dV)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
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
	hG = qU
	goto cJ
cM:
	if cj != 9 {
		dW = cj - 9
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	im = cj
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = P
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
cO:
	qZ = m.G1
	if qZ == 2 {
		goto er
	}
	dX = 10
	hH = dW
es:
	q6 = m.G1
	q7 = m.G1
	if q7 == 2 {
		goto et
	}
	j9 = 0
eu:
	if base.B2i32(q6 == 0)|base.B2i32(j9 == 0) != 0 {
		goto ev
	}
	ka = dX
ew:
	rg = m.G1
	if rg == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rq = m.G1
	if rq == 1 {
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
	dY = kc
	goto cP
er:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 8
	q3 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(j8)))
	q5 = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	dX = q4
	hH = q5
	goto es
ey:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 4
	rm = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = dX
	*(*int32)(unsafe.Add(a, uint32(kb)+4)) = hH
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 8
	kc = 0
	goto A
et:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	j9 = rd
	goto eu
ev:
	m.StepsLeft = b - 1
	re = Fn5908(m, dX, hH)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto ey
	}
	ka = re
	goto ew
ex:
	kc = ka
	goto A
cQ:
	kd = 0
	rs = m.G1
	if rs == 2 {
		goto ez
	}
	dZ = P
	hJ = dY
	ke = kd
eA:
	rA = m.G1
	if rA == 2 {
		goto eB
	}
	kf = kd
eC:
	rH = m.G1
	if rH == 0 {
		goto eD
	}
	hK = ke
eE:
	rJ = m.G1
	kg = 0
	if base.B2i32(rJ == kg)|base.B2i32(kf == kg) != 0 {
		goto eF
	}
	kh = dZ
eG:
	rM = m.G1
	if rM == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	rW = m.G1
	if rW == 1 {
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
	kj = ki
	goto cR
ez:
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv - 12
	rw = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(rw)))
	rx = *(*int32)(unsafe.Add(a, uint32(hI)))
	ry = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	dZ = rx
	hJ = ry
	ke = rz
	goto eA
eI:
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = 0
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR + 4
	rS = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = dZ
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hL)+8)) = hK
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 12
	ki = 0
	goto B
eB:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	kf = rG
	goto eC
eD:
	rI = *(*int32)(unsafe.Add(a, _consts[83]))
	hK = rI
	goto eE
eF:
	m.StepsLeft = b - 1
	rK = Fn6869(m, hK, dZ, hJ)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		goto eI
	}
	kh = rK
	goto eG
eH:
	ki = kh
	goto B
cS:
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = S
	if ck == 2 {
		goto eJ
	}
	kk = ck
eK:
	im = ck
	d9 = ah
	in = az
	ea = ay
	io = au
	aj = L
	ip = X
	iq = ai
	ir = I
	eb = kk
	is = ad
	cn = Y
	it = V
	iu = W
	co = Z
	cp = R
	cq = aa
	cr = ab
	iv = S
	goto n
eJ:
	kk = 1
	goto eK
cU:
	rZ = m.G1
	if rZ == 2 {
		goto eL
	}
	hN = 0
eM:
	r6 = m.G1
	r7 = m.G1
	if r7 == 2 {
		goto eN
	}
	kl = 0
eO:
	if base.B2i32(r6 == 0)|base.B2i32(kl == 0) != 0 {
		goto eP
	}
	kt = hN
eQ:
	sJ = m.G1
	if sJ == 0 {
		kv = kt
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sU = m.G1
	if sU == 1 {
		l = hM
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
	bS = kv
	goto cV
eL:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	hN = r5
	goto eM
eR:
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = 0
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	ku = 4
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + ku
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = hN
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + ku
	kv = 0
	goto C
eN:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	kl = sd
	goto eO
eP:
	km = 0
	se = m.G1
	if se == 2 {
		goto eS
	}
	d0 = 16987763
	hP = 16
	kn = km
eT:
	sm = m.G1
	if sm == 2 {
		goto eU
	}
	ko = km
eV:
	st = m.G1
	if st == 0 {
		goto eW
	}
	hQ = kn
eX:
	sv = m.G1
	kp = 0
	if base.B2i32(sv == kp)|base.B2i32(ko == kp) != 0 {
		goto eY
	}
	kr = d0
eZ:
	sy = m.G1
	if sy == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sI = m.G1
	if sI == 1 {
		goto eR
	}
	kt = ks
	goto eQ
eS:
	sf = m.G2
	sg = m.G2
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = sh - 12
	si = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = *(*int32)(unsafe.Add(a, uint32(hO)))
	sk = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	d0 = sj
	hP = sk
	kn = sl
	goto eT
e1:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = kq
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = d0
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(hR)+8)) = hQ
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 12
	ks = 0
	goto D
eU:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 4
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	ko = ss
	goto eV
eW:
	su = *(*int32)(unsafe.Add(a, _consts[9]))
	hQ = su
	goto eX
eY:
	kq = 0
	m.StepsLeft = b - 1
	sw = Fn7551(m, hQ, d0, hP, kq)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		goto e1
	}
	kr = sw
	goto eZ
e0:
	ks = kr
	goto D
cW:
	kw = *(*int32)(unsafe.Add(a, uint32(L)+172))
	d1 = I - kw
	bT = kw
	goto cX
cY:
	m.StepsLeft = b - 1
	sX = Fn7564(m, bS, bT, d1)
	a = m.M
	b = m.StepsLeft
	sY = m.G1
	if sY == 1 {
		l = bS
		n = d1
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
	kx = sX
	goto cZ
c0:
	s0 = *(*int32)(unsafe.Add(a, _consts[14]))
	cl = s0
	goto c1
c2:
	ky = 0
	s2 = m.G1
	if s2 == 2 {
		goto e2
	}
	hT = cl
	hU = bS
	kz = ky
e3:
	ta = m.G1
	if ta == 2 {
		goto e4
	}
	hV = ky
e5:
	th = m.G1
	if th == 0 {
		goto e6
	}
	d2 = hU
	d3 = kz
e7:
	tk = m.G1
	kA = 0
	if base.B2i32(tk == kA)|base.B2i32(hV == kA) != 0 {
		goto e8
	}
	kB = d2
e9:
	tn = m.G1
	if tn != 0 {
		goto fa
	}
	d4 = d3 + 8
fb:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(hV == 1) != 0 {
		goto fc
	}
	kC = d4
fd:
	tr = m.G1
	if tr == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tB = m.G1
	if tB == 1 {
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
	d5 = kF
	goto c3
e2:
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 - 12
	s6 = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(s6)))
	s7 = *(*int32)(unsafe.Add(a, uint32(hS)))
	s8 = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	hT = s7
	hU = s9
	kz = s8
	goto e3
F:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = kE
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hT
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = kD
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = d3
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 12
	kF = 0
	goto E
e4:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 4
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	hV = tg
	goto e5
e6:
	ti = m.G0
	cm = ti - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = hU
	tj = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = tj
	d2 = cm + 8
	d3 = cm
	goto e7
e8:
	m.StepsLeft = b - 1
	tl = Fn7605(m, d2)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		kD = d2
		kE = 0
		goto F
	}
	kB = tl
	goto e9
fa:
	d4 = kB
	goto fb
fc:
	hW = 1
	m.StepsLeft = b - 1
	tp = Fn6086(m, hW, d4, hT)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == hW {
		kD = d4
		kE = hW
		goto F
	}
	kC = tp
	goto fd
fe:
	m.G0 = d3 + 16
	kF = kC
	goto E
c4:
	tD = m.G1
	if tD == 2 {
		goto ff
	}
	hY = d5
fg:
	tK = m.G1
	tL = m.G1
	if tL == 2 {
		goto fh
	}
	kG = 0
fi:
	if base.B2i32(tK == 0)|base.B2i32(kG == 0) != 0 {
		goto fj
	}
fk:
	tT = m.G1
	if tT == 0 {
		goto fl
	}
fm:
	t4 = m.G1
	if t4 == 1 {
		l = d5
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
	goto c5
ff:
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG - 4
	tH = m.G2
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	hY = tJ
	goto fg
fn:
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = 0
	tW = m.G2
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	kH = 4
	*(*int32)(unsafe.Add(a, uint32(tW))) = tY + kH
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = hY
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 + kH
	goto fm
fh:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	kG = tR
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn4133(m, hY, 6, 10)
	a = m.M
	b = m.StepsLeft
	tS = m.G1
	if tS == 1 {
		goto fn
	}
	goto fk
fl:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	t7 = *(*int32)(unsafe.Add(a, _consts[14]))
	d6 = t7
	goto c9
da:
	m.StepsLeft = b - 1
	Fn3992(m, d6, 16842015, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		l = d6
		n = hZ
		o = h0
		p = h1
		q = h2
		r = h3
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
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(d7)+144)) = d8
	kJ = 1
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(aj)+148)) = eb
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+152)) = ec
	ud = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = ud
	*(*uint16)(unsafe.Add(a, uint32(aj)+166)) = uint16(ec)
	if ec < co {
		goto fo
	}
	kK = ec
fp:
	ue = kK&63 | 448
	*(*uint16)(unsafe.Add(a, uint32(aj)+164)) = uint16(ue)
	kL = 0
	if kL < cp {
		goto fq
	}
	kM = kL
fr:
	kN = 0
	if kN < cn {
		goto fs
	}
	kO = kN
ft:
	if cq < 0 {
		goto fu
	}
	kP = cq << 13 & 253952
fv:
	if cr < 0 {
		goto fw
	}
	kQ = cr << 9 & 7680
fx:
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = kM<<18&8126464 | (kO<<23&528482304 | (kP | kQ))
	us = *(*int64)(unsafe.Add(a, uint32(aj)+144))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(aj)+152))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(aj)+160))
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = uu
	ed = aj + 24
	goto dg
fo:
	kK = co
	goto fp
fq:
	kM = cp
	goto fr
fs:
	kO = cn
	goto ft
fu:
	kP = 8192
	goto fv
fw:
	kQ = 512
	goto fx
dh:
	m.StepsLeft = b - 1
	ug = Fn8309(m, d9, ed, ea)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		l = ed
		n = d9
		o = in
		p = ea
		q = io
		r = aj
		s = iq
		t = ir
		u = eb
		v = is
		w = cn
		x = it
		y = iu
		z = co
		A = cp
		B = cq
		C = cr
		D = iv
		E = 36
		goto a
	}
	kR = ug
	goto di
U:
	m.G0 = kT + 176
	m.StepsLeft = b
	return kS
}
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn9347(m, a3, bY, bX, n, c, d)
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
	Fn9347(m, g, l, f, n, f, d)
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
	Fn9347(m, u, br, ah, v, ag, d)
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
	Fn9347(m, B, as, a6, aq, ar, d)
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
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 16852426
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 16908636
	*(*int32)(unsafe.Add(a, uint32(bs))) = 16950444
	e9 = bs
	goto b3
b4:
	m.StepsLeft = b - 1
	ph = Fn9808(m, 18692992, 17010848, e9)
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
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(bt))) = 16788918
	fv = bt
	goto ce
cf:
	m.StepsLeft = b - 1
	pO = Fn9808(m, 18692992, 17010848, fv)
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
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(bu))) = 16788918
	fW = bu
	goto cp
cq:
	m.StepsLeft = b - 1
	ql = Fn9808(m, 18692992, 17010848, fW)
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
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(bv))) = 16788918
	gn = bv
	goto cA
cB:
	m.StepsLeft = b - 1
	qS = Fn9808(m, 18692992, 17010848, gn)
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
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(bw))) = 16788918
	gP = bw
	goto cL
cM:
	m.StepsLeft = b - 1
	rp = Fn9808(m, 18692992, 17010848, gP)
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
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 16798582
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 16908636
	*(*int32)(unsafe.Add(a, uint32(bx))) = 16856019
	hg = bx
	goto cW
cX:
	m.StepsLeft = b - 1
	rW = Fn9808(m, 18692992, 17010848, hg)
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
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = 16798582
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 16908636
	*(*int32)(unsafe.Add(a, uint32(bM))) = 16856019
	h6 = bM
	goto dv
dw:
	m.StepsLeft = b - 1
	sD = Fn9808(m, 18692992, 17010848, h6)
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
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn9370(m, d)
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
	Fn9370(m, d)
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
	Fn9226(m, bs, bP, cT, 0, 240)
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
	kU = Fn9220(m, cW, d9, ea, eb, gV)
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
	Fn9363(m, d, au, cZ, cY, 0)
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
	Fn9752(m, 16864136, 16908665, 310, 16793404)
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
	lY = Fn9216(m, ap, aA, au)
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
	Fn9226(m, bs, bP, a1, a0, 221)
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
	ma = Fn9471(m, d, c2, au, by)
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
	mH = Fn9181(m, c4, 32, 4)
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
	Fn9370(m, d)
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
	m3 = Fn9258(m, bA, 5007, d)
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
	na = Fn9528(m, d, aA, 4, Q, o)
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
	nh = Fn9528(m, d, aA, 4, 230, o)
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
	nn = Fn9258(m, bh, 5007, d)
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
	nU = Fn9181(m, dw, 32, 4)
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
	Fn9370(m, d)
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
	oh = Fn9472(m, d, aA, 0, 228, o)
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
	Fn9370(m, d)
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
	Fn9370(m, d)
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
	Fn9226(m, bs, bP, dD, dE, 245)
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
	o3 = Fn9181(m, dK, 36, 4)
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
	pl = Fn9258(m, a8, 5007, d)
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
	pS = Fn9181(m, dO, 32, 4)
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
	Fn9226(m, bs, bP, dR, dQ, Q)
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
	qD = Fn9181(m, dU, 20, 4)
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
	qV = Fn9258(m, ba, 5007, d)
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
	rt = Fn9181(m, d1, 32, 4)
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
func Fn9767(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = bn + x*-24
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[86])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 18666616
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+18666608+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
