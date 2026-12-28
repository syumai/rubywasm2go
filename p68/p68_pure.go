package p68

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p58"
	"math"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aE = 17199156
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
	Fn3988(m, bW, aE)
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
	Fn3989(m, ag, dB)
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
	Fn4005(m, L, 16798824)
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
	mH = Fn3269(m, L)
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
	mI = Fn6084(m, L)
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
	Fn4005(m, L, 16798824)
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
	jg = Fn6063(m, L, fT, 16798824, 3505)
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
	bj = 16898402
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
	jO = Fn8697(m)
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
	jS = Fn8798(m, b5)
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
	jX = Fn3969(m, 0, b6, b7, bj, aJ)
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
	j3 = Fn8681(m, dQ, dR, f5, dS)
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
	kk = Fn6044(m, A, b9)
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
	kp = Fn347(m, A, cb)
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
	ku = Fn5870(m, aK)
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
	kB = Fn8594(m, K, cd, gi, bl)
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
	Fn3962(m, cf, 16897310, 0)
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
	Fn8570(m, bm, 0, 4)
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
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16781591
	kO = *(*int32)(unsafe.Add(a, _consts[5]))
	cr = kO
	cs = e + 32
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3962(m, cr, 16968688, cs)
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
	Fn3962(m, ct, 16840648, 0)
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
	k1 = Fn6044(m, Z, cG)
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
	k7 = Fn5870(m, Z)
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
	ld = Fn6044(m, bq, cN)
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
	lk = Fn8594(m, V, 60, gA, cU)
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
	ez = 18701352
dJ:
	mK = *(*float64)(unsafe.Add(a, uint32(ez)))
	cX = ez
	bs = br
	R = mK
	goto i
dI:
	ez = 18701344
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
	Fn344(m, V, float64(-1), cY, ar)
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
	Fn4436(m, d, bt)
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
	lG = Fn345(m, au, aW, av, D, c6, aX, aZ, a1, aY, a0)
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
	Fn4436(m, d, bw)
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
	l3 = Fn8594(m, z, dg, gX, e)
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
	l7 = Fn279(m, d, z)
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
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 16855608
	mb = *(*int32)(unsafe.Add(a, _consts[5]))
	dl = mb
	dm = e + 48
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn3962(m, dl, 16968688, dm)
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
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16831751
	mg = *(*int32)(unsafe.Add(a, _consts[5]))
	dn = mg
	do = e - -64
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3962(m, dn, 16968688, do)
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
	Fn3962(m, dq, 16870676, 0)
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
	Fn3962(m, e9, 16870676, 0)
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
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, dA, dB, dC, dD, dE, l, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, c, b, Q, h, aP, bN, bO, aQ, aR, aS, aT, aU, dR int32
	var dS, dT, dU, dV, dW, dX, J, dY, dZ, bP, d0, d, R, d1, bQ, d2 int32
	var bR, d3, d4, al, d5, d6, bS, bT, d7, p, bU, d8, bV, d9, bW, ea int32
	var eb, ec, bX, ed, bY, ee, bZ, am, A, an, r, S, s, ao, ap, ef int32
	var eg, b0, aV, eh, b1, aW, aX, t, K, ei, ej, b2, ek, aq, el, em int32
	var o, en, eo, b3, ep, eq, b4, er, aY, es, b5, aZ, T, U, ar, V int32
	var et, eu, ev, as, ew, B, b6, b7, b8, b9, ca, ex, ey, ez, cb, cc int32
	var a0, a1, eA, cd, a2, W, C, a3, X, D, eB, eC, eD, a4, eE, E int32
	var eF, ce, eG, eH, cf, a5, eI, cg, a6, at, a7, au, eJ, eK, eL, av int32
	var eM, eN, ch, ci, a8, a9, cj, ba, bb, eO, bc, eP, ck, cl, Y, cm int32
	var i, bd, H, g, eQ, cn, eR, co, cp, aw, cq, be, ax, cr, bf, bg int32
	var bh, ay, cs, az, aA, ct, F, eS, aB, eT, aC, eU, cu, aD, eV, bi int32
	var L, cv, cw, cx, cy, bj, cz, cA, cB, bk, cC, cD, eW, Z, N, eX int32
	var aE, eY, aF, eZ, cE, aG, e0, bl, O, cF, cG, cH, cI, bm, cJ, cK int32
	var cL, bn, cM, cN, e1, aa, aH, cO, bo, cP, cQ, ab, cR, e2, e3, e4 int32
	var cS, cT, cU, e5, cV, cW, cX, bp, bq, br, bs, bt, cY, bu, e6, bv int32
	var aI, bw, bx, by, bz, bA, e7, e8, cZ, c0, c1, c2, f, j, aJ, I int32
	var u, k, ac, e9, aK, c3, fa, c4, fb, bB, c5, fc, fd, fe, bC, bD int32
	var ff, c6, fg, c7, fh, fi, fj, fk, fl, fm, c8, fn, c9, fo, da, fp int32
	var db, fq, dc, dd, fr, de, df, dg, bE, bF, dh, fs, di, ft, fu, fv int32
	var fw, dj, fx, dk, dl, dm, dn, aL, aM, aN, bG, aO, fy, bH, bI, bJ int32
	var bK, bL, fz, do, dp, dq, G, v, w, x, y, fA, bM, fB, dr, z int32
	var fC, ad, ae, af, ag, ah, ai, aj, ak, fD, fE, fF, fG, fH, fI, n int32
	var fJ, fK, fL int32
	var P, fM, fN, ds, fO, fP, fQ, fR, dt, fS, fT, fU, du, fV, fW, dv int64
	var fX, fY, dw, fZ, dx, f0, dy, f1, dz, f2, f3, f4, f5, f6 int64
	q = 0
	dA = m.G1
	if dA == 2 {
		goto q
	}
	c = l0
	b = l1
	Q = l2
	h = l3
	aP = q
	bN = q
	bO = q
	aQ = q
	aR = q
	aS = q
	aT = q
	aU = q
r:
	dR = m.G1
	if dR == 2 {
		goto s
	}
	J = q
t:
	dY = m.G1
	if dY == 0 {
		goto u
	}
	d = bN
	R = bO
v:
	d1 = m.G1
	if R != 0 {
		goto w
	}
	bQ = 1
x:
	if bQ != 0 {
		goto y
	}
	bT = R
z:
	d7 = m.G1
	if d7 == 0 {
		goto A
	}
	A = aP
	an = bT
	r = aQ
	S = aR
	s = aS
	ao = aT
	ap = aU
B:
	ef = m.G1
	if ef == 0 {
		goto C
	}
	aW = A
	aX = an
	t = ao
	K = ap
D:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(J == 1) != 0 {
		goto E
	}
	aq = aX
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	aZ = aW
	T = aq
	U = r
	ar = S
	V = K
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(J == 2) != 0 {
		goto I
	}
	as = aZ
J:
	ew = m.G1
	if ew == 0 {
		goto K
	}
	B = as
	b6 = T
	b7 = U
	b8 = ar
	b9 = t
	ca = V
L:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	a2 = B
	W = b6
	C = b7
	a3 = b8
	X = b9
	D = ca
N:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(J == 3) != 0 {
		goto O
	}
	a4 = a2
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	a6 = a4
	at = W
	a7 = a3
	au = X
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(J == 4) != 0 {
		goto S
	}
	av = a6
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	ch = av
V:
	ci = ch
	a8 = at
	a9 = C
	cj = a7
	ba = au
	bb = D
W:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	ck = ci
	cl = cj
Y:
	Y = ck
	cm = a8
	i = a9
	bd = cl
	H = ba
	g = bb
Z:
	eQ = m.G1
	if eQ != 0 {
		goto aa
	}
	if i == 0 {
		goto ab
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if eR != 0 {
		goto ac
	}
	if i != 0 {
		goto ad
	}
ae:
	if g != 0 {
		bv = Y
		aI = g
		bw = i
		bx = bd
		by = s
		bz = H
		bA = g
		goto j
	}
	cV = 0
	cW = cV
	cX = cV
af:
	bp = Y
	bq = i
	br = cW
	bs = s
	bt = H
	cY = g
	bu = cX
ag:
	e6 = m.G1
	if e6 == 0 {
		goto ah
	}
	bv = bp
	aI = bu
	bw = bq
	bx = br
	by = bs
	bz = bt
	bA = cY
j:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	c0 = bx
	c1 = by
	c2 = bA
aj:
	f = bv
	j = aI
	aJ = bw
	I = c0
	u = c1
	k = bz
	ac = c2
h:
	e9 = m.G1
	if e9 == 0 {
		goto ak
	}
	dl = h
	dm = j
	dn = aJ
al:
	aL = dl
	aM = dm
	aN = dn
	bG = k
	aO = ac
k:
	fy = m.G1
	if fy == 0 {
		goto am
	}
	bH = aL
	bI = aM
	bJ = aN
	bK = bG
	bL = aO
l:
	fz = m.G1
	if fz == 0 {
		goto an
	}
	dp = bI
	dq = bJ
ao:
	G = bH
	v = dp
	w = dq
	x = bK
	y = bL
b:
	fA = m.G1
	if fA == 0 {
		goto ap
	}
aq:
	bM = G
m:
	fB = m.G1
	if fB != 0 {
		goto ar
	}
	dr = 0
as:
	z = dr
a:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 48
	dE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = dF
	b = dQ
	Q = dG
	h = dH
	aP = dI
	bN = dJ
	bO = dK
	aQ = dL
	aR = dM
	aS = dN
	aT = dO
	aU = dP
	goto r
c:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = ak
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 48
	m.StepsLeft = e
	return 0
s:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	J = dX
	goto t
u:
	dZ = m.G0
	bP = dZ + -64
	m.G0 = bP
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	d = bP
	R = d0
	goto v
w:
	bQ = d1
	goto x
y:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(J == bR) != 0 {
		goto au
	}
	al = R
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	bS = al
ax:
	bT = bS
	goto z
au:
	m.StepsLeft = e - 1
	d3 = Fn968(m, c)
	a = m.M
	e = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = aP
		ae = R
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = 0
		goto c
	}
	al = d3
	goto av
aw:
	d6 = base.B2i32(al == 0)
	if al == 0 {
		bM = h
		goto m
	}
	bS = d6
	goto ax
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if p == 0 {
		bM = h
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if bU != 18 {
		bZ = *(*int32)(unsafe.Add(a, uint32(p)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = bZ
		ds = *(*int64)(unsafe.Add(a, uint32(p)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = ds
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ds
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = bZ
		am = 0
		A = p
		an = am
		r = bU - 19
		S = am
		s = 1
		ao = am
		ap = am
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bV = d8 - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bV
	d9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d9
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	ea = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	fM = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(p)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fN
	eb = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bW
	bX = 1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ed + bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bY + 40
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(ee == 2)
	z = bX
	goto a
C:
	switch r {
	case 0:
	case 1:
		B = A
		b6 = an
		b7 = r
		b8 = S
		b9 = ao
		ca = ap
		goto L
	default:
		f = A
		j = an
		aJ = r
		I = S
		u = s
		k = ao
		ac = ap
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fO = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = A + 40
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aV
	eh = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b1 = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = b1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b0
	aW = b1
	aX = b0
	t = eg
	K = aV
	goto D
E:
	m.StepsLeft = e - 1
	ej = Fn968(m, c)
	a = m.M
	e = m.StepsLeft
	b2 = 1
	ek = m.G1
	if ek == b2 {
		ad = aW
		ae = aX
		af = r
		ag = S
		ah = s
		ai = t
		aj = K
		ak = b2
		goto c
	}
	aq = ej
	goto F
G:
	em = base.B2i32(aq == 0)
	if aq == 0 {
		bH = h
		bI = em
		bJ = r
		bK = t
		bL = K
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+144))
	en = base.B2i32(o == 0)
	if o == 0 {
		bH = h
		bI = en
		bJ = r
		bK = t
		bL = K
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if eo == 20 {
		ep = *(*int32)(unsafe.Add(a, uint32(o)+8))
		eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
		b4 = *(*int32)(unsafe.Add(a, uint32(o)+36))
		fP = *(*int64)(unsafe.Add(a, uint32(o)+28))
		er = *(*int32)(unsafe.Add(a, uint32(o)+24))
		fQ = *(*int64)(unsafe.Add(a, uint32(o)+16))
		aY = 0
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = aY
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = o + 40
		*(*int32)(unsafe.Add(a, uint32(c)+156)) = aY
		es = *(*int32)(unsafe.Add(a, uint32(c)+152))
		b5 = es + 1
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = b5
		*(*int64)(unsafe.Add(a, uint32(d))) = fQ
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = er
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = fP
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = b4
		aZ = b5
		T = aY
		U = eq
		ar = b4
		V = ep
		goto H
	}
	b3 = 0
	bp = o
	bq = r
	br = b3
	bs = 1
	bt = t
	cY = K
	bu = b3
	goto ag
I:
	m.StepsLeft = e - 1
	eu = Fn968(m, c)
	a = m.M
	e = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ad = aZ
		ae = T
		af = U
		ag = ar
		ah = s
		ai = t
		aj = V
		ak = 2
		goto c
	}
	as = eu
	goto J
K:
	if as != 0 {
		ci = as
		a8 = T
		a9 = U
		cj = ar
		ba = t
		bb = V
		goto W
	}
	G = h
	v = T
	w = U
	x = t
	y = V
	goto b
M:
	ey = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+36))
	fR = *(*int64)(unsafe.Add(a, uint32(B)+28))
	cc = B + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = B + 40
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a1
	eA = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cd = eA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cd
	*(*int64)(unsafe.Add(a, uint32(d))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb
	a2 = cd
	W = a1
	C = ez
	a3 = cb
	X = a0
	D = ey
	goto N
O:
	m.StepsLeft = e - 1
	eC = Fn968(m, c)
	a = m.M
	e = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ad = a2
		ae = W
		af = C
		ag = a3
		ah = s
		ai = X
		aj = D
		ak = 3
		goto c
	}
	a4 = eC
	goto P
Q:
	if a4 == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eF = base.B2i32(E == 0)
	if E == 0 {
		aL = h
		aM = W
		aN = C
		bG = X
		aO = D
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	eG = base.B2i32(ce != 19)
	if ce != 19 {
		Y = E
		cm = eG
		i = C
		bd = eF
		H = 0
		g = D
		goto Z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fS = *(*int64)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = E + 40
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a5
	eI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cg = eI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf
	a6 = cg
	at = a5
	a7 = cf
	au = eH
	goto R
S:
	m.StepsLeft = e - 1
	eK = Fn968(m, c)
	a = m.M
	e = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		ad = a6
		ae = at
		af = C
		ag = a7
		ah = s
		ai = au
		aj = D
		ak = 4
		goto c
	}
	av = eK
	goto T
U:
	eN = base.B2i32(av == 0)
	if av == 0 {
		G = h
		v = at
		w = C
		x = au
		y = D
		goto b
	}
	ch = eN
	goto V
X:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eP = base.B2i32(bc == 0)
	if bc == 0 {
		G = h
		v = a8
		w = a9
		x = ba
		y = bb
		goto b
	}
	ck = bc
	cl = eP
	goto Y
aa:
	cW = bd
	cX = cm
	goto af
ab:
	cn = 0
	f = Y
	j = cn
	aJ = i
	I = cn
	u = s
	k = H
	ac = g
	goto h
ac:
	co = *(*int32)(unsafe.Add(a, uint32(c)+220))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if co != cp {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 16884823
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	fT = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fT
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16879495
	fU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fU
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e3
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aA:
	if N != 0 {
		goto aB
	}
aC:
	if aH != 0 {
		goto aD
	}
	cT = N
aE:
	cU = ab + cO
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(e5)
	if i != 0 {
		goto aF
	}
aG:
	if g != 0 {
		goto aH
	}
aI:
	bv = Y
	aI = ab
	bw = i
	bx = cU
	by = cT
	bz = H
	bA = g
	goto j
ay:
	aw = co
aJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if ax == 0 {
		az = be
		aA = ax
		goto i
	}
	if be != ax {
		az = be
		aA = ax
		goto i
	}
	cr = 1
	bf = cq + cr
	bg = i + cr
aK:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if ay == 0 {
		az = bh
		aA = ay
		goto i
	}
	cs = 1
	if bh == ay {
		bf = bf + cs
		bg = bg + cs
		goto aK
	}
	az = bh
	aA = ay
i:
	if aA-az == 0 {
		goto aL
	}
	cR = aw + 8
	if cp != cR {
		aw = cR
		goto aJ
	}
	goto az
aL:
	ct = aw + 4
	F = *(*int32)(unsafe.Add(a, uint32(ct)))
	if F&3 == 0 {
		L = F
		goto d
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if eS == 0 {
		goto aM
	}
	aB = F + 1
	if aB&3 == 0 {
		L = aB
		goto d
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eT == 0 {
		Z = aB
		goto e
	}
	aC = F + 2
	if aC&3 == 0 {
		L = aC
		goto d
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eU == 0 {
		Z = aC
		goto e
	}
	cu = 3
	aD = F + cu
	if aD&cu == 0 {
		L = aD
		goto d
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eV == 0 {
		Z = aD
		goto e
	}
	bi = F + 4
	if bi&3 != 0 {
		Z = bi
		goto e
	}
	L = bi
d:
	cv = L - 5
	cw = L - 4
aN:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cx = 4
	cy = cv + cx
	bj = cw + cx
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	cA = -2139062144
	if (16843008-cz|cz)&cA == cA {
		cv = cy
		cw = bj
		goto aN
	}
	cB = cy
	bk = bj
aO:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cC = 1
	cD = cB + cC
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if eW != 0 {
		cB = cD
		bk = bk + cC
		goto aO
	}
	Z = cD
e:
	N = Z - F
aP:
	if g&3 == 0 {
		O = g
		goto f
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eX == 0 {
		goto aQ
	}
	aE = g + 1
	if aE&3 == 0 {
		O = aE
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eY == 0 {
		aa = aE
		goto g
	}
	aF = g + 2
	if aF&3 == 0 {
		O = aF
		goto f
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eZ == 0 {
		aa = aF
		goto g
	}
	cE = 3
	aG = g + cE
	if aG&cE == 0 {
		O = aG
		goto f
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e0 == 0 {
		aa = aG
		goto g
	}
	bl = g + 4
	if bl&3 != 0 {
		aa = bl
		goto g
	}
	O = bl
f:
	cF = O - 5
	cG = O - 4
aR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = 4
	cI = cF + cH
	bm = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = bm
		goto aR
	}
	cL = cI
	bn = bm
aS:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cM = 1
	cN = cL + cM
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if e1 != 0 {
		cL = cN
		bn = bn + cM
		goto aS
	}
	aa = cN
g:
	aH = aa - g
aT:
	cO = N + aH
	bo = 1
	cP = cO + bo
	if uint32(cP) <= uint32(bo) {
		goto aU
	}
	cQ = cP
aV:
	m.StepsLeft = e - 1
	ab = Fn9833(m, cQ)
	a = m.M
	e = m.StepsLeft
	if ab != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = h
	v = 0
	w = i
	x = H
	y = g
	goto b
aM:
	N = 0
	goto aP
aQ:
	aH = 0
	goto aT
aU:
	cQ = bo
	goto aV
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	base.MemoryCopy(m, ab, e4, N)
	goto aC
aD:
	cS = ab + N
	base.MemoryCopy(m, cS, g, aH)
	cT = cS
	goto aE
aF:
	m.StepsLeft = e - 1
	Fn9834(m, i)
	a = m.M
	e = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = e - 1
	Fn9834(m, g)
	a = m.M
	e = m.StepsLeft
	goto aI
ad:
	m.StepsLeft = e - 1
	Fn9834(m, i)
	a = m.M
	e = m.StepsLeft
	goto ae
ah:
	f = bp
	j = bu
	aJ = bq
	I = br
	u = bs
	k = bt
	ac = 0
	goto h
ai:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cZ = 0
	c0 = 1
	c1 = base.B2i32(e8 == cZ)
	c2 = cZ
	goto aj
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aW
	}
	if aK == 14 {
		c3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
		du = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 10
		*(*int32)(unsafe.Add(a, uint32(b))) = 7
		fV = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
		fa = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = du
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
		c4 = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = c3
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = du
		z = c4
		goto a
	}
aW:
	switch aK - 10 {
	case 0:
		goto aX
	default:
	case 2:
		goto aY
	case 11:
		goto aZ
	}
	if Q == 0 {
		goto n
	}
	if aK != 7 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	fq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = db
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dy
	z = dc
	goto a
aY:
	da = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dx = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 19
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f0
	fp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dx
	z = 1
	goto a
aX:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dw = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 14
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fZ
	fo = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dw
	z = 1
	goto a
aZ:
	fb = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fb
	fW = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fW
	bB = 1
	c5 = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if (I^-1)&base.B2i32(fc == bB) != 0 {
		bC = c5
		bD = bB
		goto o
	}
	if I == 0 {
		goto p
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fd != 33 {
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fe == 0 {
		bC = c5
		bD = 1
		goto o
	}
p:
	bC = I ^ 1
	bD = 0
o:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+200))
	c6 = ff - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c6
	fg = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = fg
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c7
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = dv
	fX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fh
	fY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fY
	fi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	fl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fl
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c7
	fm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fm + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = c8 + 40
	fn = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(fn == 2)
	z = bB
	goto a
n:
	if Q == 0 {
		goto a0
	}
	if aK == 8 {
		dd = *(*int32)(unsafe.Add(a, uint32(f)+36))
		dz = *(*int64)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = 11
		*(*int32)(unsafe.Add(a, uint32(b))) = 9
		f2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
		fr = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = dz
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
		de = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = dd
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = dz
		z = de
		goto a
	}
a0:
	df = 0
	dg = base.B2i32(k == df) & (I ^ -1)
	if dg == df {
		goto a1
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if Q != 0 {
		goto a2
	}
	dj = 16884733
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	f6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f6
	fx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789942
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fw
	dk = 0
	dl = dg
	dm = dk
	dn = dk
	goto al
a1:
	bE = 1
	m.StepsLeft = e - 1
	bF = Fn9833(m, bE)
	a = m.M
	e = m.StepsLeft
	if bF != 0 {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(dh)
		fs = *(*int32)(unsafe.Add(a, uint32(c)+200))
		di = fs - 4
		*(*int32)(unsafe.Add(a, uint32(c)+200)) = di
		ft = *(*int32)(unsafe.Add(a, uint32(di)))
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = ft
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		f3 = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f3
		fu = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
		f4 = *(*int64)(unsafe.Add(a, uint32(d)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = f4
		fv = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		z = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	G = bE
	v = j
	w = 0
	x = k
	y = ac
	goto b
a2:
	dj = 16884780
	goto a3
am:
	G = aL
	v = aM
	w = aN
	x = 0
	y = aO
	goto b
an:
	do = 0
	dp = do
	dq = do
	goto ao
ap:
	if x != 0 {
		goto a4
	}
a5:
	if w != 0 {
		goto a6
	}
a7:
	if y != 0 {
		goto a8
	}
a9:
	if v != 0 {
		goto ba
	}
bb:
	goto aq
a4:
	m.StepsLeft = e - 1
	Fn9834(m, x)
	a = m.M
	e = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = e - 1
	Fn9834(m, w)
	a = m.M
	e = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = e - 1
	Fn9834(m, y)
	a = m.M
	e = m.StepsLeft
	goto a9
ba:
	m.StepsLeft = e - 1
	Fn9834(m, v)
	a = m.M
	e = m.StepsLeft
	goto bb
ar:
	dr = bM
	goto as
at:
	m.G0 = d - -64
	m.StepsLeft = e
	return z
}
func Fn759(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, dY, dZ, d0, d1, d2, q, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var b, r, b4, a3, as, Q, R, b5, a4, ec, ed, ee, ef, eg, eh, ei int32
	var at, ej, ek, b6, el, au, c, em, b7, b8, en, b9, ca, eo, ep, av int32
	var S, a5, f, eq, aw, er, es, et, cb, cc, cd, w, a6, ce, eu, x int32
	var T, ev, U, ew, ex, ey, ez, a7, a8, ax, a9, eA, eB, eC, ay, V int32
	var W, B, C, eD, cf, eE, eF, az, eG, eH, cg, aA, aB, ch, ci, cj int32
	var ck, cl, cm, cn, eI, aC, aD, X, n, o, eJ, l, D, eK, eL, co int32
	var ba, eM, cp, eN, bb, cq, eO, cr, eP, eQ, bc, eR, bd, cs, eS, ct int32
	var cu, cv, cw, cx, cy, eT, eU, aE, aF, aG, aH, aI, eV, Y, Z, aa int32
	var ab, H, eW, I, E, J, eX, eY, aJ, cz, cA, cB, be, bf, bg, eZ int32
	var aK, bh, bi, bj, e0, e1, e2, cC, cD, cE, bk, h, bl, i, ac, e3 int32
	var bm, e4, e5, cF, y, bn, e6, cG, e7, cH, cI, e8, e9, fa, aL, bo int32
	var bp, bq, fb, fc, fd, aM, ad, K, ae, L, fe, ff, cJ, fg, aN, fh int32
	var fi, aO, br, bs, cK, cL, cM, aP, aQ, aR, aS, aT, fj, fk, cN, cO int32
	var af, bt, ag, bu, fl, g, N, aU, cP, p, bv, s, bw, bx, ah, cQ int32
	var fm, fn, cR, t, by, bz, cS, cT, bA, cU, cV, bB, cW, ai, aj, cX int32
	var cY, cZ, c0, fo, F, aV, aW, fp, fq, fr, bC, fs, c1, ft, bD, c2 int32
	var fu, fv, fw, aX, fx, c3, c4, c5, c6, fy, c7, c8, fz, G, O, ak int32
	var e, aY, bE, fA, fB, fC, fD, fE, fF, fG, z, fH, c9, fI, bF, fJ int32
	var da, db, fK, fL, dc, dd, bG, de, fM, df, fN, al, am, dg, dh, di int32
	var fO, bH, bI, bJ, dj, bK, bL, dk, an, ao, ap, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, fP, dy, dz, dA, dB, dC, dD, fQ int32
	var fR, bM, dE, dF, dG, dH, fS, fT, dI, dJ, dK, dL, dM, fU, bN, dN int32
	var fV, fW, bO, dO, bP, dP, bQ, dQ, dR, bR, bS, fX, dS, fY, fZ, f0 int32
	var f1, f2, f3, f4, dT, f5, f6, f7, f8, f9, ga, gb, dU, gc, gd, P int32
	var bT, ge, dV, gf, gg, gh, gi, gj, gk, gl, gm, dW, gn, gp, gq, gr int32
	var gs, gt, gu, A, aZ, a0, a1, a2, gv, gw, j, k, gx, dX, aq, ar int32
	var gy, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, gz, gA, gB, gC, gD int32
	var gE, u, gF, gG, gH int32
	_, _ = fx, gf
	v = 0
	dY = m.G1
	if dY == 2 {
		goto v
	}
	b = l0
	r = l1
	b4 = v
	a3 = v
	as = v
	Q = v
	R = v
	b5 = v
	a4 = v
w:
	ec = m.G1
	if ec == 2 {
		goto x
	}
	at = v
y:
	ej = m.G1
	if ej == 0 {
		goto z
	}
	au = b4
	c = b5
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	av = au
	S = a3
	a5 = as
	f = a4
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	aw = av
E:
	er = m.G1
	if er == 0 {
		goto F
	}
	cb = a5
G:
	cc = aw
	cd = S
	w = cb
	a6 = Q
	ce = R
H:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eu = m.G1
	if eu == 0 {
		goto I
	}
	ay = cc
	V = cd
	W = w
	B = a6
	C = ce
J:
	eD = m.G1
	cf = 0
	if base.B2i32(eD == cf)|base.B2i32(at == cf) != 0 {
		goto K
	}
	az = ay
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	cl = az
	cm = V
	cn = W
N:
	eI = m.G1
	if eI == 0 {
		goto O
	}
P:
	aC = cl
	aD = cm
	X = cn
	n = B
	o = C
g:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	cu = aC
	cv = aD
	cw = X
	cx = n
	cy = o
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	aE = cu
	aF = cv
	aG = cw
	aH = cx
	aI = cy
h:
	eV = m.G1
	if eV == 0 {
		goto T
	}
U:
	Y = aE
	Z = aF
	aa = aG
	ab = aH
	H = aI
d:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aK = Y
	bh = Z
	bi = aa
	bj = ab
W:
	e0 = m.G1
	if e0 == 0 {
		goto X
	}
	cC = aK
	cD = bh
	cE = bj
Y:
	bk = cC
	h = cD
	bl = bi
	i = cE
	ac = H
Z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e3 = m.G1
	if e3 != 0 {
		goto aa
	}
	bm = bk & 1
ab:
	e4 = m.G1
	if e4 == 0 {
		goto ac
	}
	y = bm
	bn = bl
ad:
	e6 = m.G1
	if e6 == 0 {
		goto ae
	}
	aM = y
	ad = h
	K = bn
	ae = i
	L = ac
af:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(at == 1) != 0 {
		goto ag
	}
	aN = aM
ah:
	fh = m.G1
	if fh == 0 {
		goto ai
	}
	cK = aN
	cL = ad
	cM = ae
aj:
	aP = cK
	aQ = cL
	aR = K
	aS = cM
	aT = L
i:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	cN = aQ
al:
	cO = aP
	af = cN
	bt = aR
	ag = aS
	bu = aT
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	do = cO
	dp = af
	dq = bt
	dr = ag
	ds = bu
ao:
	dt = do
	du = dp
	dv = dq
	dw = dr
	dx = ds
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	dz = dt
	dA = du
	dB = dv
	dC = dw
	dD = dx
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	bM = dz
	dE = dA
	dF = dB
	dG = dC
	dH = dD
at:
	fS = m.G1
	if fS == 0 {
		goto au
	}
	dI = bM
	dJ = dE
	dK = dF
	dL = dG
	dM = dH
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	bO = b
	dO = r
	bP = dI
	dP = dJ
	bQ = dK
	dQ = dL
	dR = dM
	bR = c
	bS = f
ax:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(at == 2) != 0 {
		goto ay
	}
az:
	gu = m.G1
	if gu == 0 {
		goto aA
	}
	A = bO
	aZ = bP
	a0 = bQ
	a1 = bR
	a2 = bS
j:
	gv = m.G1
	if gv == 0 {
		goto aB
	}
aC:
	j = a1
	k = a2
a:
	gx = m.G1
	if gx != 0 {
		goto aD
	}
	dX = 0
aE:
	aq = j
	ar = dX
e:
	gy = m.G1
	if gy == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 36
	d2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = d3
	r = eb
	b4 = d4
	a3 = d5
	as = d6
	Q = d7
	R = d8
	b5 = d9
	a4 = ea
	goto w
k:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = b3
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = b2
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 36
	m.StepsLeft = d
	return 0
x:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto y
z:
	ek = m.G0
	b6 = ek - 16
	m.G0 = b6
	el = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = base.B2i32(el == 0)
	c = b6
	goto A
B:
	if au != 0 {
		bO = b
		dO = r
		bP = au
		dP = a3
		bQ = as
		dQ = Q
		dR = R
		bR = c
		bS = a4
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b7 == 0 {
		b9 = as
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	en = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b8 != en {
		b9 = b8
		goto o
	}
	aq = c
	ar = 1
	goto e
o:
	ca = 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(r) <= uint32(eo) {
		aq = c
		ar = ca
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	av = b7
	S = ep
	a5 = b9
	f = ca
	goto C
D:
	if S != 0 {
		Y = av
		Z = S
		aa = a5
		ab = Q
		H = R
		goto d
	}
	aw = base.B2i32(av == 0)
	goto E
F:
	if aw != 0 {
		et = *(*int32)(unsafe.Add(a, uint32(b)+100))
		cb = et
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = aw
	aD = S
	X = es
	n = Q
	o = R
	goto g
I:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = w - x
	ev = base.B2i32(2 < T)
	if 2 < T {
		aC = ev
		aD = x
		X = w
		n = a6
		o = T
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if x != U {
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
aH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(w == ew) != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto aH
	}
aG:
	if uint32(w) <= uint32(x) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if uint32(x) <= uint32(U) {
		a7 = x
		a8 = w
		ax = U
		goto p
	}
	if T != 0 {
		goto aI
	}
aJ:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = ex
	a8 = ey
	ax = ez
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	a9 = a8 + (ax - a7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	eA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = a9
	V = eA
	W = eB - a9
	B = c + 8
	C = eC
	goto J
aI:
	base.MemoryCopy(m, U, x, T)
	goto aJ
K:
	m.StepsLeft = d - 1
	eE = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, ay, W, B)
	a = m.M
	d = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bU = b
		bV = r
		bW = ay
		bX = V
		bY = W
		bZ = B
		b0 = C
		b1 = c
		b2 = f
		b3 = 0
		goto k
	}
	az = eE
	goto L
M:
	eH = base.B2i32(az == 0)
	if az == 0 {
		cu = eH
		cv = V
		cw = W
		cx = B
		cy = C
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = cg + aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	ch = 0
	ci = base.B2i32(cg == ch)
	if ci != ch {
		cl = ci
		cm = aA
		cn = aB
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = base.B2i32(cj == 0)
	if cj == 0 {
		cc = ck
		cd = aA
		w = aB
		a6 = B
		ce = C
		goto H
	}
	aC = ck
	aD = aA
	X = aB
	n = B
	o = C
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	goto P
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = X - l
	eK = base.B2i32(D < 2)
	if D < 2 {
		aE = l
		aF = D
		aG = eK
		aH = n
		aI = o
		goto h
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	co = base.B2i32(eL != 65279)
	if co == 0 {
		goto aK
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bb = base.B2i32(eN != 65534)
	if bb == 0 {
		goto aL
	}
	eP = base.B2i32(D == 2)
	if D == 2 {
		aE = l
		aF = eP
		aG = bb
		aH = n
		aI = o
		goto h
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bc = eQ ^ 191
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bd = bc | (eR ^ 48111)
	if bd != 0 {
		aE = l
		aF = bd
		aG = bc
		aH = n
		aI = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cs = 3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cs
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ct = eS + cs
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	Y = ct
	Z = bd
	aa = bc
	ab = n
	H = o
	goto d
aK:
	ba = 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + ba
	eM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = eM + ba
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	Y = cp
	Z = D
	aa = co
	ab = n
	H = o
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cq = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l + cq
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cr = eO + cq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	Y = cr
	Z = D
	aa = bb
	ab = n
	H = o
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16823922
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eU
	j = c
	k = f
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto U
V:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eX = base.B2i32(uint32(E) <= uint32(J))
	if uint32(E) <= uint32(J) {
		be = eX
		goto q
	}
	eY = base.B2i32(uint32(I) <= uint32(E))
	if uint32(I) <= uint32(E) {
		be = eY
		goto q
	}
	aJ = I - E
	cz = 0
	cA = base.B2i32(aJ == cz)
	if cA == cz {
		goto aM
	}
aN:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB + aJ
	bf = aJ
	bg = cA
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = base.B2i32(uint32(r) <= uint32(eZ))
	bh = bf
	bi = J
	bj = bg
	goto W
q:
	if E != I {
		bf = I
		bg = be
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	bf = I
	bg = be
	goto r
aM:
	base.MemoryCopy(m, J, E, aJ)
	goto aN
X:
	if aK != 0 {
		dt = aK
		du = bh
		dv = bi
		dw = bj
		dx = H
		goto ap
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cC = 0
	cD = e2
	cE = e1
	goto Y
aa:
	bm = bk
	goto ab
ac:
	if bm == 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = cF
	bn = base.B2i32(h != cF)
	goto ad
aO:
	e5 = base.B2i32(h != i)
	if h != i {
		cO = e5
		af = h
		bt = bl
		ag = i
		bu = ac
		goto am
	}
	goto aP
ae:
	if bn == 0 {
		goto aQ
	}
aR:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cH != 0 {
		aP = y
		aQ = h
		aR = cH
		aS = i
		aT = ac
		goto i
	}
	if uint32(h) <= uint32(y) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	if uint32(i) <= uint32(h) {
		aL = y
		bo = h
		bp = i
		goto s
	}
	cI = i - h
	if cI != 0 {
		goto aS
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = e9
	bo = fa
	bp = e8
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	bq = bp + (aL - bo)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = bq
	ad = fb
	K = fc - bq
	ae = c + 12
	L = fd
	goto af
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e7 = base.B2i32(i == cG)
	if i == cG {
		aP = y
		aQ = h
		aR = e7
		aS = i
		aT = ac
		goto i
	}
	goto aR
aS:
	base.MemoryCopy(m, y, h, cI)
	goto aT
ag:
	m.StepsLeft = d - 1
	ff = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, aM, K, ae)
	a = m.M
	d = m.StepsLeft
	cJ = 1
	fg = m.G1
	if fg == cJ {
		bU = b
		bV = r
		bW = aM
		bX = ad
		bY = K
		bZ = ae
		b0 = L
		b1 = c
		b2 = f
		b3 = cJ
		goto k
	}
	aN = ff
	goto ah
ai:
	fi = base.B2i32(aN == 0)
	if aN == 0 {
		dz = fi
		dA = ad
		dB = K
		dC = ae
		dD = L
		goto ar
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = aO + br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if aO != 0 {
		aP = aO
		aQ = br
		aR = K
		aS = bs
		aT = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	cK = aO
	cL = br
	cM = bs
	goto aj
ak:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = fk
	goto al
an:
	if af != ag {
		goto aU
	}
	bJ = af
	dj = bt
	bK = ag
	bL = bu
aV:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		dI = dk
		dJ = bJ
		dK = dj
		dL = bK
		dM = bL
		goto av
	}
	an = bJ
	ao = bK
	ap = bL
l:
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dn = base.B2i32(uint32(dm) < uint32(r))
	if uint32(dm) < uint32(r) {
		bk = dl
		h = an
		bl = dn
		i = ao
		ac = ap
		goto Z
	}
	do = dl
	dp = an
	dq = dn
	dr = ao
	ds = ap
	goto ao
aU:
	g = af
	N = ag
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aU = N - g
	cP = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch p - 1 {
	case 0:
		goto aX
	case 1, 2:
		goto aY
	default:
		e = cP
		aY = cP
		bE = p
	}
t:
	fA = base.B2i32(65535 < uint32(e))
	if 65535 < uint32(e) {
		z = bE
		goto b
	}
	fB = base.B2i32(uint32(e-57344) < 8190)
	if uint32(e-57344) < 8190 {
		z = fB
		goto b
	}
	fC = base.B2i32(uint32(e-160) < 55136)
	if uint32(e-160) < 55136 {
		z = fC
		goto b
	}
	fD = base.B2i32(e == 133)
	if e == 133 {
		z = fD
		goto b
	}
	fE = base.B2i32(uint32(e-32) < 95)
	if uint32(e-32) < 95 {
		z = fE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16895762
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	j = c
	k = f
	goto a
aZ:
	bJ = bH
	dj = di
	bK = bI
	bL = am
	goto aV
c:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dh = 1
	di = dg + dh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(al)
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + dh
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != bI {
		g = bH
		N = bI
		goto aW
	}
	goto aZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + aY
	fH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH + aY
	if uint32(e) <= 127 {
		al = e
		am = z
		goto c
	}
	if uint32(e) <= 2047 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF + 1
	if fA == 0 {
		goto a1
	}
	fL = int32(uint32(e)>>18) - 16
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fL)
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc + dd
	bG = 63
	de = 128
	fM = int32(uint32(e)>>12)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(fM)
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + dd
	fN = int32(uint32(e)>>6)&bG | de
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fN)
	al = e&bG | -128
	am = z
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + O
	fG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fG + O
	al = G
	am = ak
	goto c
m:
	if 13 < uint32(G) {
		e = G
		aY = O
		bE = ak
		goto t
	}
	if int32(1)<<(uint(G)%32)&9728 != 0 {
		goto a2
	}
	e = G
	aY = O
	bE = ak
	goto t
aY:
	if uint32(aU) <= 1 {
		goto a3
	}
	bC = 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p == bC)))))
	c1 = fs << 8
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.B2i32(p != bC)))))
	bD = c1 | ft
	c2 = c1 & 64512
	if c2 != 55296 {
		goto a4
	}
	if uint32(aU) <= 3 {
		goto a5
	}
	aX = 2
	fx = base.B2i32(p != aX)
	if p != aX {
		goto a6
	}
	c3 = 3
a7:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+g))))
	c5 = c4 << 8
	if p != aX {
		goto a8
	}
	c6 = 2
a9:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g+c6))))
	c7 = c5 | fy
	if c4&252 != 220 {
		goto ba
	}
	G = bD<<10&1047552 | c7&1023 + 65536
	O = 4
	ak = c5
	goto m
aX:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	s = bv & 255
	bw = base.B2i32(0 <= bv)
	if 0 <= bv {
		F = s
		aV = 1
		aW = bw
		goto f
	}
	if s&224 != 192 {
		goto bb
	}
	if 1 < uint32(aU) {
		goto bc
	}
	cQ = bw
bd:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fm == 0 {
		an = g
		ao = N
		ap = cQ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16888626
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	j = c
	k = f
	goto a
f:
	if base.B2i32(F&8386560 != 55296)&base.B2i32(uint32(F) <= 1114111) != 0 {
		G = F
		O = aV
		ak = aW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16827729
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fp
	j = c
	k = f
	goto a
n:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bz&192 != 128 {
		goto be
	}
	cS = by << 6
	cT = cS | bz&63
	if t == 2 {
		ai = cS
		aj = cT
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bA&192 != 128 {
		goto bf
	}
	cU = cT << 6
	cV = cU | bA&63
	if t == 3 {
		ai = cU
		aj = cV
		goto u
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bB&192 != 128 {
		goto bg
	}
	cW = cV << 6
	ai = cW
	aj = cW | bB&63
u:
	cX = 2
	if base.B2i32(t == cX)&base.B2i32(127 < uint32(ai)) != 0 {
		F = aj
		aV = cX
		aW = t
		goto f
	}
	cY = 3
	if base.B2i32(t == cY)&base.B2i32(2047 < uint32(ai)) != 0 {
		F = aj
		aV = cY
		aW = t
		goto f
	}
	cZ = 4
	c0 = base.B2i32(t != cZ)
	if base.B2i32(c0 == 0)&base.B2i32(65535 < uint32(ai)) != 0 {
		F = aj
		aV = cZ
		aW = c0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16888903
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	j = c
	k = f
	goto a
bh:
	if s&248 == 240 {
		goto bi
	}
	cR = 0
bj:
	t = ah
	by = cR
	goto n
bc:
	t = 2
	by = s & 31
	goto n
bb:
	bx = s & 240
	if bx == 224 {
		goto bk
	}
	if s&248 != 240 {
		bM = s
		dE = g
		dF = bx
		dG = N
		dH = bw
		goto at
	}
	ah = 4
bl:
	if uint32(aU) < uint32(ah) {
		cQ = ah
		goto bd
	}
	if bx != 224 {
		goto bh
	}
	t = ah
	by = s & 15
	goto n
bk:
	ah = 3
	goto bl
bi:
	cR = s & 7
	goto bj
be:
	A = b
	aZ = 1
	a0 = bz
	a1 = c
	a2 = f
	goto j
bf:
	A = b
	aZ = 2
	a0 = bA
	a1 = c
	a2 = f
	goto j
bg:
	A = b
	aZ = 3
	a0 = bB
	a1 = c
	a2 = f
	goto j
a3:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fq == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16827853
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	j = c
	k = f
	goto a
a4:
	if c2 != 56320 {
		G = bD
		O = bC
		ak = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16909907
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	j = c
	k = f
	goto a
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fv == 0 {
		an = g
		ao = N
		ap = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16825526
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	j = c
	k = f
	goto a
a6:
	c3 = aX
	goto a7
a8:
	c6 = 3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16909909
	c8 = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz + c8
	j = c
	k = f
	goto a
a0:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 1
	fI = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fI)
	al = e&63 | -128
	am = z
	goto c
a1:
	fJ = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fJ)
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	db = 63
	fK = int32(uint32(e)>>6)&db | 128
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(fK)
	al = e&db | -128
	am = z
	goto c
aq:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(dy) < 2147483647 {
		aq = c
		ar = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16858344
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j = c
	k = f
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16823922
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	j = c
	k = f
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795269
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	j = c
	k = f
	goto a
aw:
	bN = 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN + bN
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW + bN
	aq = c
	ar = bN
	goto e
ay:
	dS = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	dT = dS
bn:
	f5 = m.G1
	if f5 == 2 {
		goto bo
	}
	dU = dS
bp:
	gc = m.G1
	if gc == 0 {
		goto bq
	}
	bT = dT
br:
	ge = m.G1
	dV = 0
	if base.B2i32(ge == dV)|base.B2i32(dU == dV) != 0 {
		goto bs
	}
bt:
	gh = m.G1
	if gh == 0 {
		goto bu
	}
bv:
	gt = m.G1
	if gt == 1 {
		bU = bO
		bV = dO
		bW = bP
		bX = dP
		bY = bQ
		bZ = dQ
		b0 = dR
		b1 = bR
		b2 = bS
		b3 = 2
		goto k
	}
	goto az
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	dT = f4
	goto bn
bw:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + dW
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bT
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + dW
	goto bv
bo:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	dU = gb
	goto bp
bq:
	gd = m.G0
	P = gd - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 146
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16829551
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16907961
	*(*int32)(unsafe.Add(a, uint32(P))) = 16828433
	bT = P
	goto br
bs:
	m.StepsLeft = d - 1
	gf = Fn9792(m, 18700336, 17010044, bT)
	a = m.M
	d = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16795201
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	gw = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aZ + gw
	goto aC
aD:
	dX = k
	goto aE
aF:
	m.G0 = aq + 16
	m.StepsLeft = d
	return ar
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, ex, ey, ez, eA, eB, D, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, b, T, f, bb, cK, cL, bc, bd int32
	var cM, I, O, J, be, cN, P, bf, bg, eT, eU, eV, eW, eX, eY, eZ int32
	var h, e0, e1, F, cO, cP, bh, e2, bi, bj, Q, R, B, e3, cQ, e4 int32
	var e5, cR, e6, cS, e7, bk, aU, e8, bW, cT, aV, cU, e9, fa, cV, cW int32
	var fb, aW, an, ao, d, g, e, fc, cX, fd, cY, fe, cZ, ff, Y, fg int32
	var bX, aN, fh, c0, fi, fj, fk, fl, bY, fm, fn, c1, c2, c3, c4, bl int32
	var aX, bZ, fo, b0, c5, c6, b1, bm, bn, bo, bp, fp, fq, fr, bq, br int32
	var bs, bt, fs, ft, fu, aY, c7, bu, c8, fv, c9, aZ, fw, da, db, fx int32
	var b2, b3, bv, bw, a0, fy, fz, fA, dc, dd, b4, bx, b5, fB, fC, aC int32
	var de, aO, by, bz, df, dg, dh, b6, b7, fD, b8, di, b9, ca, dj, dk int32
	var dl, dm, dn, do, dp, cb, cc, cd, ce, cf, cg, ch, dq, ci, fE, fF int32
	var dr, a1, Z, aD, aE, aF, aG, ds, aH, fG, fH, dt, a2, du, fI, fJ int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, bA, fK, fL, bB, a3, cj, dE int32
	var fM, ck, cl, dF, bC, bD, a4, dG, dH, dI, bE, dJ, cm, fN, cn, bF int32
	var dK, co, bG, fO, fP, fQ, a5, aP, aQ, ap, aa, aR, ab, A, C, i int32
	var fR, fS, bH, fT, dL, dM, fU, dN, bI, aI, fV, a6, fW, fX, fY, dO int32
	var fZ, dP, dQ, bJ, cp, cq, cr, bK, bL, f0, f1, f2, f3, dR, dS, aS int32
	var K, G, L, N, f4, aT, f5, f6, dT, cs, f7, f8, f9, ct, ga, gb int32
	var gc, gd, ge, dU, gf, gg, gh, dV, cu, cv, cw, gi, dW, gj, gk, gl int32
	var gm, gn, bM, gp, gq, gr, gs, cx, cy, a7, dX, gt, gu, gv, gw, gx int32
	var gy, gz, dY, gA, gB, cz, cA, gC, dZ, gD, gE, d0, gF, gG, gH, gI int32
	var gJ, gK, gL, bN, gM, gN, gO, d1, gP, j, gQ, gR, bO, W, gS, gT int32
	var gU, bP, gV, gW, d2, U, bQ, gX, gY, gZ, d3, g0, d4, g1, a8, g2 int32
	var d5, g3, g4, g5, g6, g7, bR, g8, g9, bS, ha, hb, hc, cB, hd, he int32
	var hf, hg, hh, d6, d7, d8, cC, hi, hj, bT, hk, hl, ac, ad, hm, d9 int32
	var hn, ho, hp, ea, hq, cD, eb, hr, ec, ed, ee, bU, hs, ht, hu, hv int32
	var ef, hw, eg, hx, eh, ei, ej, hy, hz, ek, hA, el, em, en, aJ, ae int32
	var aK, af, ag, ah, ai, aj, ak, al, am, X, hB, cE, eo, hC, aL, cF int32
	var hD, hE, hF, a9, hG, ep, hH, hI, hJ, eq, V, S, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, hK, hL, hM, hN, hO, er, hP, cG int32
	var bV, hQ, hR, hS, es, cH, ba, hT, cI, et, aM, hU, hV, cJ, hW, hX int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, z, hY int32
	var hZ, h0, h1, h2, h3, E, h4, h5, h6 int32
	var eu, ev, ew, h7 int64
	_, _ = he, hg
	H = 0
	ex = m.G1
	if ex == 2 {
		goto o
	}
	b = l0
	T = l1
	f = l2
	bb = l3
	cK = H
	cL = H
	bc = H
	bd = H
	cM = H
	I = H
	O = H
	J = H
	be = H
	cN = H
	P = H
	bf = H
	bg = H
p:
	eT = m.G1
	if eT == 2 {
		goto q
	}
	h = H
r:
	e0 = m.G1
	if e0 == 0 {
		goto s
	}
	bi = bb
	bj = cK
	Q = cL
	R = cM
	B = cN
t:
	e3 = m.G1
	cQ = 0
	if base.B2i32(e3 == cQ)|base.B2i32(h == cQ) != 0 {
		goto u
	}
	cR = bj
v:
	e6 = m.G1
	if e6 == 0 {
		goto w
	}
	bk = bi
	aU = cR
x:
	e8 = m.G1
	if e8 == 0 {
		goto y
	}
	aW = bk
	an = bc
	ao = bd
	d = be
	g = bf
	e = bg
z:
	fc = m.G1
	if e != 0 {
		goto A
	}
	cX = 1
B:
	if cX != 0 {
		goto C
	}
	c4 = aW
	bl = aU
	aX = an
	bZ = ao
D:
	fo = m.G1
	if fo == 0 {
		goto E
	}
	bm = c4
	bn = bl
	bo = aX
	bp = bZ
F:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	fr = m.G1
	if fr == 0 {
		V = f
		S = bm
		aq = bn
		ar = bo
		as = bp
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	bq = bm
	br = bn
	bs = bo
	bt = bp
I:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	fu = m.G1
	if fu == 0 {
		V = f
		S = bq
		aq = br
		ar = bs
		as = bt
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	aY = bq
	c7 = br
	bu = bs
	c8 = bt
L:
	fv = m.G1
	if fv == 0 {
		goto M
	}
	bv = c7
	bw = c8
	a0 = R
N:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	fA = m.G1
	if fA == 0 {
		V = f
		S = aY
		aq = bv
		ar = bu
		as = bw
		at = a0
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	dc = aY
	dd = bv
	b4 = bu
	bx = bw
	b5 = a0
Q:
	fB = m.G1
	if fB == 0 {
		goto R
	}
	dj = dc
	dk = dd
	dl = b4
	dm = I
	dn = O
	do = J
	dp = P
S:
	cb = dj
	cc = dk
	cd = dl
	ce = bx
	cf = b5
	cg = dm
	ch = dn
	dq = do
	ci = dp
T:
	fE = m.G1
	if fE == 0 {
		goto U
	}
	dr = cb
	a1 = cc
	Z = cd
	aD = ce
	aE = cf
	aF = cg
	aG = ch
	ds = dq
	aH = ci
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	co = dr
	bG = ds
X:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	fQ = m.G1
	if fQ == 0 {
		goto aa
	}
	a5 = co
	aP = a1
	aQ = Z
	ap = aD
	aa = aE
	aR = aF
	ab = aG
	A = bG
	C = B
	i = aH
e:
	fR = m.G1
	if fR == 0 {
		goto ab
	}
	bH = a5
ac:
	fT = m.G1
	if fT == 0 {
		goto ad
	}
	bJ = bH
	cp = aP
	cq = aQ
	cr = ap
	bK = aR
	bL = ab
ae:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	dR = cr
ai:
	dS = bJ
	aS = cp
	K = cq
	G = dR
	L = bK
	N = bL
aj:
	f4 = m.G1
	if f4 == 0 {
		goto ak
	}
	aT = dS
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	cs = aT
an:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	f9 = m.G1
	if f9 == 0 {
		goto aq
	}
	ct = cs
h:
	ga = m.G1
	if ga == 0 {
		goto ar
	}
	cv = f
	cw = ct
as:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
	j = cv
au:
	gQ = m.G1
	if gQ == 0 {
		goto av
	}
	bO = cw
	W = aa
aw:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
	bP = bO
ay:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	U = bP
	bQ = aS
aA:
	gX = m.G1
	if gX == 0 {
		goto aB
	}
	a8 = bQ
aC:
	g2 = m.G1
	if a8 != 0 {
		goto aD
	}
	d5 = 1
aE:
	if d5 != 0 {
		goto aF
	}
aG:
	g6 = m.G1
	if g6 == 0 {
		goto aH
	}
	bR = a8
aI:
	g8 = m.G1
	if g8 == 0 {
		goto aJ
	}
	bS = bR
aK:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 12) != 0 {
		goto aL
	}
	cB = W
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	d7 = bS
aO:
	d8 = d7
	cC = cB
aP:
	hi = m.G1
	if hi == 0 {
		goto aQ
	}
	bT = d8
aR:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
aT:
	ac = bT
	ad = cC
f:
	hm = m.G1
	if U != 0 {
		goto aU
	}
	d9 = 1
aV:
	if d9 != 0 {
		goto aW
	}
	eb = j
aX:
	hr = m.G1
	if hr == 0 {
		goto aY
	}
	ee = eb
aZ:
	bU = ee
a0:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 15) != 0 {
		goto a1
	}
a2:
	hu = m.G1
	if hu == 0 {
		goto a3
	}
	ef = bU
a4:
	hw = m.G1
	if hw == 0 {
		goto a5
	}
	ei = ef
a6:
	ej = ei
a7:
	hy = m.G1
	if hy == 0 {
		goto a8
	}
	em = ej
	en = U
a9:
	aJ = em
	ae = en
	aK = ac
	af = K
	ag = G
	ah = ad
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = g
d:
	hB = m.G1
	if hB == 0 {
		goto ba
	}
	aL = aJ
	cF = aK
bb:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 16) != 0 {
		goto bc
	}
	a9 = cF
bd:
	hG = m.G1
	if a9 != 0 {
		goto be
	}
	ep = 1
bf:
	if ep == 0 {
		V = aL
		S = ae
		aq = a9
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = d
		ay = al
		az = am
		aA = X
		aB = e
		goto b
	}
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(h == 17) != 0 {
		goto bg
	}
	eq = aL
bh:
	V = eq
	S = ae
	aq = a9
	ar = af
	as = ag
	at = ah
	au = ai
	av = aj
	aw = ak
	ax = d
	ay = al
	az = am
	aA = X
	aB = e
b:
	hK = m.G1
	if hK == 0 {
		goto bi
	}
	bV = V
bj:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(h == 18) != 0 {
		goto bk
	}
bl:
	hS = m.G1
	if hS == 0 {
		goto bm
	}
	et = bV
bn:
	aM = et
c:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(h == 19) != 0 {
		goto bo
	}
bp:
	cJ = S
i:
	hW = m.G1
	if hW == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 68
	eB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	eD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(D)+36))
	eL = *(*int32)(unsafe.Add(a, uint32(D)+40))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+60))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = eC
	T = eS
	f = eD
	bb = eE
	cK = eF
	cL = eG
	bc = eH
	bd = eI
	cM = eJ
	I = eK
	O = eL
	J = eM
	be = eN
	cN = eO
	P = eP
	bf = eQ
	bg = eR
	goto p
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = z
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = y
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 68
	m.StepsLeft = c
	return 0
q:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	h = eZ
	goto r
s:
	e1 = m.G0
	F = e1 - 80
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = bb
	if bb&3 != 0 {
		goto br
	}
	cO = 1
bs:
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(cO)
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = 16958460
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = 16948631
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = 16880626
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cP
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
	if T == 1 {
		goto bt
	}
	bh = 16825952
bu:
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = bh
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = e2
	bj = F + 20
	Q = F
	R = bh
	B = F + 48
	goto t
br:
	cO = 2
	goto bs
bt:
	bh = 16825933
	goto bu
u:
	m.StepsLeft = c - 1
	e4 = Fn2055(m, bj, Q, B, Q)
	a = m.M
	c = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = f
		l = bi
		n = bj
		o = bc
		p = bd
		q = R
		r = I
		s = O
		t = J
		u = be
		v = B
		w = P
		x = bf
		y = bg
		z = 0
		goto a
	}
	cR = e4
	goto v
w:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cS & (bi | -65)
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	bk = e7
	aU = cS
	goto x
y:
	if bk != 0 {
		V = f
		S = bk
		aq = aU
		ar = bc
		as = bd
		at = R
		au = I
		av = O
		aw = J
		ax = be
		ay = B
		az = P
		aA = bf
		aB = bg
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = bW + T<<4
	aV = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if aV != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
		cW = *(*int32)(unsafe.Add(a, uint32(aV)))
		*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cW
		fb = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
		aW = aV
		an = cV
		ao = cW
		d = cT
		g = bW
		e = fb
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cU)+78)))
	fa = e9 | 1
	*(*uint16)(unsafe.Add(a, uint32(cU)+78)) = uint16(fa)
	cJ = 0
	goto i
A:
	cX = fc
	goto B
C:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 1) != 0 {
		goto bv
	}
	Y = aW
bw:
	fg = m.G1
	if fg == 0 {
		goto bx
	}
	aN = aU
by:
	fh = m.G1
	if aN != 0 {
		goto bz
	}
	c0 = 1
bA:
	if c0 != 0 {
		goto bB
	}
bC:
	fl = m.G1
	if fl != 0 {
		goto bD
	}
	if Y != 0 {
		aY = Y
		c7 = aN
		bu = an
		c8 = ao
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(bY)))
	fn = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	c1 = bY
	c2 = fm
	c3 = fn
bE:
	c4 = c1
	bl = aN
	aX = c3
	bZ = c2
	goto D
bv:
	cY = 0
	m.StepsLeft = c - 1
	fe = Fn1738(m, aW, cY, cY)
	a = m.M
	c = m.StepsLeft
	cZ = 1
	ff = m.G1
	if ff == cZ {
		k = f
		l = aW
		n = aU
		o = an
		p = ao
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = cZ
		goto a
	}
	Y = fe
	goto bw
bx:
	bX = Y - 100
	switch bX {
	case 0:
		bm = Y
		bn = bX
		bo = an
		bp = ao
		goto F
	case 1:
		bq = Y
		br = bX
		bs = an
		bt = ao
		goto I
	default:
	}
	aN = base.B2i32(Y != 516)
	goto by
bz:
	c0 = fh
	goto bA
bB:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 2) != 0 {
		goto bF
	}
bG:
	fk = m.G1
	if fk == 0 {
		V = f
		S = Y
		aq = aN
		ar = an
		as = ao
		at = R
		au = I
		av = O
		aw = J
		ax = d
		ay = B
		az = P
		aA = g
		aB = e
		goto b
	}
	goto bC
bF:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, 16925572)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = f
		l = Y
		n = aN
		o = an
		p = ao
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 2
		goto a
	}
	goto bG
bD:
	c1 = Y
	c2 = ao
	c3 = an
	goto bE
E:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	c6 = base.B2i32(c5&2 == 0)
	if c5&2 == 0 {
		dc = c6
		dd = bl
		b4 = aX
		bx = b0
		b5 = R
		goto Q
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	cb = c6
	cc = bl
	cd = aX
	ce = b0
	cf = R
	cg = I
	ch = b1
	dq = J
	ci = b1
	goto T
G:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, 16880911)
	a = m.M
	c = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = f
		l = bm
		n = bn
		o = bo
		p = bp
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 3
		goto a
	}
	goto H
J:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, 16880933)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = f
		l = bq
		n = br
		o = bs
		p = bt
		q = R
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 4
		goto a
	}
	goto K
M:
	c9 = 16824015
	aZ = aY & 255
	fw = base.B2i32(28 < uint32(aZ))
	if 28 < uint32(aZ) {
		b2 = fw
		b3 = c9
		goto j
	}
	da = int32(1) << (uint(aZ) % 32) & 21037060
	if da != 0 {
		b2 = da
		b3 = c9
		goto j
	}
	db = aZ << 2
	fx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[9])))
	b2 = db
	b3 = fx
j:
	bv = b2
	bw = aZ
	a0 = b3
	goto N
O:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, a0)
	a = m.M
	c = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = f
		l = aY
		n = bv
		o = bu
		p = bw
		q = a0
		r = I
		s = O
		t = J
		u = d
		v = B
		w = P
		x = g
		y = e
		z = 5
		goto a
	}
	goto P
R:
	fC = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	de = *(*int32)(unsafe.Add(a, uint32(aC+48)))
	aO = 16711935
	by = 8
	bz = 24
	df = base.I32_rotr(de&aO, by) | base.I32_rotr(de, bz)&aO
	dg = *(*int32)(unsafe.Add(a, uint32(aC+44)))
	dh = base.I32_rotr(dg&aO, by) | base.I32_rotr(dg, bz)&aO
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+59))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+58))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+57))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+56))))
	di = *(*int32)(unsafe.Add(a, uint32(aC+40)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.I32_rotr(di&aO, by) | base.I32_rotr(di, bz)&aO
	b9 = b7 << (uint(by) % 32)
	ca = b6 | (b9 | (fD<<16 | b8<<(uint(bz)%32)))
	if ca != 0 {
		dr = ca
		a1 = b9
		Z = b6
		aD = bx
		aE = b5
		aF = b7
		aG = df
		ds = b8
		aH = dh
		goto V
	}
	dj = ca
	dk = b9
	dl = b6
	dm = b7
	dn = df
	do = b8
	dp = dh
	goto S
U:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	a5 = cb
	aP = cc
	aQ = cd
	ap = ce
	aa = cf
	aR = cg
	ab = ch
	A = fF
	C = B
	i = ci
	goto e
W:
	if T != 0 {
		goto k
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fH&64 != 0 {
		goto k
	}
	dt = Z & 3
	if dt != 0 {
		goto bH
	}
	a2 = 1
bI:
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(a2)
	du = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if du != 0 {
		goto bJ
	}
	dw = b + 460
	dx = b + 464
bK:
	dy = 18706036
	dz = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dz == 0 {
		bC = Z
		bD = aF
		a4 = dy
		goto g
	}
	dA = dx
	dB = Z
	dC = aF
	dD = dz
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(dA)))
	fK = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if fK != -1458796171 {
		ck = dB
		cl = dC
		goto l
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = 0
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bB+fL))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[10]))))
	if a3 == cj {
		goto bN
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[11]))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[11]))))
	if dE != fM {
		ck = a3
		cl = dE
		goto l
	}
bO:
	bB = bB + 1
	goto bM
k:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	dK = base.B2i32(bF == Z&3)
	if bF == Z&3 {
		a5 = dK
		aP = a1
		aQ = Z
		ap = aD
		aa = aE
		aR = aF
		ab = aG
		A = bF
		C = B
		i = aH
		goto e
	}
	co = dK
	bG = bF
	goto X
bH:
	a2 = dt
	goto bI
bJ:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+456))
	fJ = base.I32_rem_u_s(int32(-1458796171), fI)
	dv = fJ<<3 + du
	dw = dv
	dx = dv + 4
	goto bK
g:
	dG = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	dH = 20
	if dG != 0 {
		goto bP
	}
	dI = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = base.B2i32(bE == 0)
	if bE == 0 {
		a5 = bE
		aP = dJ
		aQ = bC
		ap = aD
		aa = aE
		aR = bD
		ab = aG
		A = a2
		C = a4
		i = aH
		goto e
	}
	cm = bE
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fN = 2
	*(*uint8)(unsafe.Add(a, uint32(cm)+152)) = uint8(fN)
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		cm = cn
		goto bR
	}
	a5 = cn
	aP = dJ
	aQ = bC
	ap = aD
	aa = aE
	aR = bD
	ab = aG
	A = a2
	C = a4
	i = aH
	goto e
bS:
	bC = ck
	bD = cl
	a4 = dy
	goto g
l:
	dF = dD - 1
	if dF != 0 {
		dA = bA
		dB = ck
		dC = cl
		dD = dF
		goto bL
	}
	goto bS
bN:
	if a3 != 0 {
		goto bO
	}
	bC = a3
	bD = cj
	a4 = bA
	goto g
bP:
	dI = dG + a2*dH - dH
	goto bQ
Y:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, 16873010)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		k = f
		l = co
		n = a1
		o = Z
		p = aD
		q = aE
		r = aF
		s = aG
		t = bG
		u = d
		v = B
		w = aH
		x = g
		y = e
		z = 6
		goto a
	}
	goto Z
aa:
	aJ = f
	ae = 1
	aK = a1
	af = Z
	ag = aD
	ah = aE
	ai = aF
	aj = aG
	ak = bG
	al = B
	am = aH
	X = g
	goto d
ab:
	*(*uint8)(unsafe.Add(a, uint32(ap)+77)) = uint8(A)
	fS = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	bH = fS
	goto ac
ad:
	if bH != 0 {
		dS = bH
		aS = aP
		K = aQ
		G = ap
		L = aR
		N = ab
		goto aj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = fU
	if ab == -2147483648 {
		goto bT
	}
	dN = 0 - ab
bU:
	if ab < 0 {
		goto bV
	}
	bI = ab
bW:
	if bI != 0 {
		goto bX
	}
	aI = -2000
bY:
	*(*int32)(unsafe.Add(a, uint32(ap)+80)) = aI
	fV = *(*int32)(unsafe.Add(a, uint32(dM)))
	a6 = *(*int32)(unsafe.Add(a, uint32(fV)+228))
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = aI
	fW = *(*int32)(unsafe.Add(a, _consts[12]))
	fX = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	fY = base.B2i32(0 <= aI)
	if 0 <= aI {
		goto bZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	eu = base.I64_div_s(0-base.I64_extend_i32_s(aI)<<10, base.I64_extend_i32_s(dO+fZ))
	ev = 1000000000
	if eu < ev {
		goto b0
	}
	ew = ev
b1:
	dP = dO
	dQ = base.I32_wrap_i64(ew)
b2:
	bJ = dQ
	cp = dP
	cq = aI
	cr = a6
	bK = fW
	bL = fX
	goto ae
bT:
	dN = 2147483647
	goto bU
bV:
	bI = dN
	goto bW
bX:
	aI = bI
	goto bY
bZ:
	dP = fY
	dQ = bI
	goto b2
b0:
	ew = eu
	goto b1
af:
	m.StepsLeft = c - 1
	m.T0[bK].(func(*base.Module, int32, int32))(m, bL, bJ)
	a = m.M
	c = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		k = f
		l = bJ
		n = cp
		o = cq
		p = cr
		q = aa
		r = bK
		s = bL
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 7
		goto a
	}
	goto ag
ah:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dR = f3
	goto ai
ak:
	*(*uint8)(unsafe.Add(a, uint32(G)+76)) = uint8(i)
	aT = i & 255
	goto al
am:
	if aT == 0 {
		goto b3
	}
	dT = base.B2i32(uint32(aT) < 5)
	if uint32(aT) < 5 {
		ct = dT
		goto h
	}
	cs = dT
	goto an
b3:
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+76)) = uint8(f6)
	ct = aT
	goto h
ao:
	m.StepsLeft = c - 1
	Fn2100(m, f, b, 16798909)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		k = f
		l = cs
		n = aS
		o = K
		p = G
		q = aa
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 8
		goto a
	}
	goto ap
aq:
	aJ = f
	ae = 1
	aK = aS
	af = K
	ag = G
	ah = aa
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = g
	goto d
ar:
	if T != 0 {
		goto m
	}
	if i < 4 {
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h7 & -3
m:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+48))
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dU = ge + T<<4
	gf = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(gg)+24)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aa
	if gh&1 != 0 {
		goto b4
	}
	cu = 17012021
b5:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cu
	cv = cu
	cw = dV
	goto as
b4:
	cu = 16976233
	goto b5
at:
	dW = 0
	gj = m.G1
	if gj == 2 {
		goto b6
	}
	cx = b
	cy = 16894101
	a7 = Q
	dX = dW
b7:
	gt = m.G1
	if gt == 2 {
		goto b8
	}
	dY = dW
b9:
	gA = m.G1
	if gA == 0 {
		goto ca
	}
	cA = dX
cb:
	gC = m.G1
	dZ = 0
	if base.B2i32(gC == dZ)|base.B2i32(dY == dZ) != 0 {
		goto cc
	}
	d0 = a7
cd:
	gF = m.G1
	if gF == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gP = m.G1
	if gP == 1 {
		k = cv
		l = cw
		n = aS
		o = K
		p = G
		q = aa
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 9
		goto a
	}
	j = d1
	goto au
b6:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bM)))
	gq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	cx = gp
	cy = gq
	a7 = gr
	dX = gs
	goto b7
cf:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = cx
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cA
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	d1 = 0
	goto n
b8:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dY = gz
	goto b9
ca:
	gB = m.G0
	cz = gB - 16
	m.G0 = cz
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = a7
	cA = cz
	goto cb
cc:
	m.StepsLeft = c - 1
	gD = Fn1733(m, cx, cy, a7)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto cf
	}
	d0 = gD
	goto cd
ce:
	m.G0 = cA + 16
	d1 = d0
	goto n
av:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	bO = Q + 20
	W = gR
	goto aw
ax:
	m.StepsLeft = c - 1
	gT = Fn1710(m, b, j, 1143, bO, 0)
	a = m.M
	c = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		k = j
		l = bO
		n = aS
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 10
		goto a
	}
	bP = gT
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = W
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if bP != 0 {
		goto cg
	}
	d2 = gW
ch:
	U = d2
	bQ = base.B2i32(j == 0)
	goto aA
cg:
	d2 = bP
	goto ch
aB:
	if bQ != 0 {
		ac = bQ
		ad = W
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(gY) <= uint32(j) {
		goto ci
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(gZ) <= uint32(j) {
		goto cj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(j) < uint32(g0)) {
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(j))) = d4
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = j
		ac = d4
		ad = W
		goto f
	}
ci:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	a8 = base.B2i32(g1 == 0)
	goto aC
cj:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	ac = d3
	ad = W
	goto f
aD:
	d5 = g2
	goto aE
aF:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 11) != 0 {
		goto ck
	}
cl:
	g5 = m.G1
	if g5 == 0 {
		ac = a8
		ad = W
		goto f
	}
	goto aG
ck:
	m.StepsLeft = c - 1
	Fn1656(m, b, j)
	a = m.M
	c = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = j
		l = U
		n = a8
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 11
		goto a
	}
	goto cl
aH:
	g7 = *(*int32)(unsafe.Add(a, _consts[13]))
	bR = base.B2i32(g7 == 0)
	goto aI
aJ:
	if bR != 0 {
		d8 = bR
		cC = W
		goto aP
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[14]))
	bS = g9
	goto aK
aL:
	m.StepsLeft = c - 1
	hb = m.T0[bS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		k = j
		l = U
		n = bS
		o = K
		p = G
		q = W
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 12
		goto a
	}
	cB = hb
	goto aM
aN:
	he = 18705640
	hf = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = hf - cB
	hg = 18705676
	hh = *(*int32)(unsafe.Add(a, _consts[16]))
	d6 = hh - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = d6
	d7 = d6
	goto aO
aQ:
	hj = *(*int32)(unsafe.Add(a, _consts[17]))
	bT = hj
	goto aR
aS:
	m.StepsLeft = c - 1
	m.T0[bT].(func(*base.Module, int32))(m, j)
	a = m.M
	c = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		k = j
		l = U
		n = bT
		o = K
		p = G
		q = cC
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 13
		goto a
	}
	goto aT
aU:
	d9 = hm
	goto aV
aW:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(h == 14) != 0 {
		goto cm
	}
	ea = j
cn:
	hq = m.G1
	if hq == 0 {
		goto co
	}
	eb = ea
	goto aX
cm:
	m.StepsLeft = c - 1
	ho = Fn2054(m, b, T)
	a = m.M
	c = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		k = j
		l = U
		n = ac
		o = K
		p = G
		q = ad
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 14
		goto a
	}
	ea = ho
	goto cn
co:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if cD != 0 {
		bU = cD
		goto a0
	}
	ej = cD
	goto a7
aY:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	ed = base.B2i32(ec == 0)
	if ec == 0 {
		ef = ed
		goto a4
	}
	ee = ed
	goto aZ
a1:
	m.StepsLeft = c - 1
	Fn1744(m, b)
	a = m.M
	c = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		k = bU
		l = U
		n = ac
		o = K
		p = G
		q = ad
		r = L
		s = N
		t = A
		u = d
		v = C
		w = i
		x = g
		y = e
		z = 15
		goto a
	}
	goto a2
a3:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = bU
	ae = 7
	aK = ac
	af = K
	ag = G
	ah = ad
	ai = L
	aj = N
	ak = A
	al = C
	am = i
	X = hv
	goto d
a5:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	hx = base.B2i32(eg&8 == 0)
	if eg&8 == 0 {
		aJ = hx
		ae = U
		aK = ac
		af = K
		ag = G
		ah = ad
		ai = L
		aj = N
		ak = A
		al = C
		am = i
		X = g
		goto d
	}
	eh = base.B2i32(U == 7)
	if U == 7 {
		aJ = eh
		ae = U
		aK = ac
		af = K
		ag = G
		ah = ad
		ai = L
		aj = N
		ak = A
		al = C
		am = i
		X = g
		goto d
	}
	ei = eh
	goto a6
a8:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(hz+T<<4)+12))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ek)+78)))
	el = hA | 1
	*(*uint16)(unsafe.Add(a, uint32(ek)+78)) = uint16(el)
	em = el
	en = 0
	goto a9
ba:
	if e != 0 {
		V = aJ
		S = ae
		aq = aK
		ar = af
		as = ag
		at = ah
		au = ai
		av = aj
		aw = ak
		ax = d
		ay = al
		az = am
		aA = X
		aB = e
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X+T<<4)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = hC
	aL = cE
	cF = eo
	goto bb
bc:
	m.StepsLeft = c - 1
	hE = Fn1752(m, aL, 0)
	a = m.M
	c = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		k = aL
		l = ae
		n = cF
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = d
		v = al
		w = am
		x = X
		y = e
		z = 16
		goto a
	}
	a9 = hE
	goto bd
be:
	ep = hG
	goto bf
bg:
	m.StepsLeft = c - 1
	hI = Fn1751(m, aL, 0)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = aL
		l = ae
		n = a9
		o = af
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = d
		v = al
		w = am
		x = X
		y = e
		z = 17
		goto a
	}
	eq = hI
	goto bh
bi:
	switch S {
	case 0:
		cJ = S
		goto i
	case 1, 2, 3, 4, 5, 6:
		aM = V
		goto c
	case 7:
		goto cp
	default:
	}
	if S != 3082 {
		aM = V
		goto c
	}
cp:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if hL != 0 {
		aM = V
		goto c
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if hM != 0 {
		aM = V
		goto c
	}
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(hN)
	hO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < hO {
		goto cq
	}
cr:
	er = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(er)
	hP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hP + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cG == er {
		aM = cG
		goto c
	}
	bV = cG
	goto bj
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto cr
bk:
	m.StepsLeft = c - 1
	Fn1718(m, bV, 16779097, 0)
	a = m.M
	c = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		k = bV
		l = S
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = aA
		y = aB
		z = 18
		goto a
	}
	goto bl
bm:
	es = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = 7
	cH = *(*int32)(unsafe.Add(a, uint32(es)+164))
	if cH == 0 {
		aM = cH
		goto c
	}
	ba = cH
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 7
	hT = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	*(*int32)(unsafe.Add(a, uint32(ba)+40)) = hT + 1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+164))
	if cI != 0 {
		ba = cI
		goto cs
	}
	et = cI
	goto bn
bo:
	m.StepsLeft = c - 1
	Fn1866(m, b, T, 0)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		k = aM
		l = S
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = ax
		v = ay
		w = az
		x = aA
		y = aB
		z = 19
		goto a
	}
	goto bp
bq:
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(hX)
	m.G0 = Q + 80
	m.StepsLeft = c
	return cJ
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var s, gz, gA, gB, gC, gD, o, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, bh, c, E, bP, bQ, bR, di, dj int32
	var bS, dk, dl, bT, bU, dm, dn, bV, bW, gV, gW, gX, gY, gZ, g0, g1 int32
	var ai, g2, g3, aE, do, dp, g4, w, bX, dq, g5, bY, g6, dr, ds, dt int32
	var du, dv, dw, aj, dx, bZ, b0, dy, dz, b1, dA, dB, b2, dC, g7, b3 int32
	var g8, dD, dE, dF, dG, dH, dI, ak, dJ, b4, b5, g9, dK, b6, dL, dM int32
	var dN, ha, dO, b7, b8, dP, dQ, dR, dS, dT, b9, ca, cb, bi, d, cc int32
	var cd, bj, ce, hb, B, I, x, cf, dU, dV, a2, b, p, y, N, e int32
	var F, hc, dW, a3, a4, hd, J, dX, al, O, dY, dZ, d0, am, n, bk int32
	var he, d1, hf, hg, d2, hh, d3, hi, cg, d4, d5, d6, hj, d7, an, ao int32
	var ap, r, d8, aq, P, ch, d9, bl, g, l, ea, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, eb, hu, ec, hv, hw, hx, hy, ed, ee, ef, hz int32
	var ci, hA, bm, hB, z, eg, cj, eh, hC, ck, hD, ei, ej, ek, el, em int32
	var en, eo, cl, hE, aF, ep, eq, cm, bn, bo, C, A, hF, cn, er, es int32
	var et, eu, bp, co, cp, hG, ev, hH, hI, hJ, ar, aG, ew, hK, ex, as int32
	var bq, hL, hM, ey, hN, ez, eA, br, a5, cq, hO, hP, hQ, hR, hS, bs int32
	var a6, a7, a8, hT, hU, eB, hV, cr, hW, eC, cs, a9, bt, bu, hX, bv int32
	var hY, hZ, h0, ct, h1, cu, eD, eE, eF, eG, h2, bw, eH, bx, cv, cw int32
	var eI, h3, h4, eJ, cx, eK, cy, ba, eL, by, eM, eN, aH, aI, at, h5 int32
	var eO, h6, bb, t, bz, h7, eP, cz, eQ, h8, cA, h9, eR, eS, eT, eU int32
	var eV, eW, eX, cB, ia, au, eY, eZ, bc, bA, bd, G, ib, bB, ic, id int32
	var ie, ig, bC, ih, ii, cC, e0, ij, e1, cD, e2, e3, e4, e5, ik, bD int32
	var il, bE, cE, cF, e6, im, in, e7, cG, e8, cH, e9, fa, bF, aJ, fb int32
	var bG, bH, io, cI, fc, fd, fe, ff, fg, fh, fi, fj, fk, ip, fl, Q int32
	var K, H, R, S, T, U, V, iq, fm, fn, fo, fp, fq, fr, fs, ft int32
	var ir, W, cJ, cK, fu, fv, fw, fx, fy, L, D, aK, av, aw, ax, ay int32
	var az, is, be, it, iu, bf, bI, fz, fA, bg, fB, cL, cM, cN, cO, cP int32
	var cQ, iv, bJ, iw, ix, iy, iz, cR, cS, cT, cU, cV, cW, cX, iA, iB int32
	var iC, fC, fD, cY, cZ, fE, fF, c0, fG, fH, fI, c1, fJ, fK, iD, iE int32
	var iF, iG, iH, h, i, j, k, iI, fL, aA, aL, bK, bL, bM, iJ, iK int32
	var iL, c2, iM, fM, fN, X, Y, iN, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, iO, iP, iQ, iR, iS, iT, q, iU, iV, iW int32
	var fO, iX, iY, c3, c4, u, v, aB, fP, c5, c6, Z, c7, c8, c9, aa float64
	var ab, fQ, fR, aC, aD, fS, fT, a0, a1 float64
	var fU, da, fV, fW, fX, fY, fZ, iZ, ac, f0, db, f1, f2, f3, f4, f5 int64
	var i0, ad, i1, i2, i3, i4, i5, i6, i7, i8, bN, f6, f7, dc, f8, i9 int64
	var ja, jb, jc, jd, ae, f9, ga, gb, gc, gd, ge, gf, af, je, jf, jg int64
	var jh, ji, jj, jk, jl, bO, gg, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, dd, gh, gi, de int64
	var gj, df, gk, gl, gm, gn, gp, jH, ag, gq, dg, gr, gs, gt, gu, gv int64
	var jI, ah, jJ, jK, jL, jM, jN, jO, jP, jQ, dh, gw, gx, gy int64
	s = 0
	fO = float64(0)
	gz = m.G1
	if gz == 2 {
		goto u
	}
	bh = l0
	c = l1
	E = l2
	bP = l3
	bQ = s
	bR = s
	di = s
	dj = s
	bS = s
	dk = s
	dl = s
	bT = s
	bU = s
	dm = s
	dn = s
	bV = s
	bW = s
	c3 = fO
	c4 = fO
v:
	gV = m.G1
	if gV == 2 {
		goto w
	}
	ai = s
x:
	g2 = m.G1
	if g2 == 0 {
		goto y
	}
	ca = bP
	cb = bQ
	bi = di
	d = dj
	cc = dk
	cd = dl
	bj = dm
	ce = dn
z:
	hb = m.G1
	if hb == 0 {
		goto A
	}
	B = bV
B:
	I = bh
	x = ca
	cf = cb
	dU = bR
	dV = bi
	a2 = bS
	b = cc
	p = cd
	y = bT
	N = bU
	e = ce
	F = bW
	u = c3
	v = c4
C:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	hc = m.G1
	if hc == 0 {
		goto D
	}
	a3 = dU
	a4 = dV
E:
	hd = m.G1
	if hd == 0 {
		goto F
	}
	bm = a4
G:
	hB = m.G1
	if hB == 0 {
		goto H
	}
	bn = cf
	bo = a3
	C = bm
	A = a2
I:
	hF = m.G1
	if hF == 0 {
		goto J
	}
	bp = I
	co = bo
	cp = y
K:
	hG = m.G1
	ev = 0
	if base.B2i32(hG == ev)|base.B2i32(ai == ev) != 0 {
		goto L
	}
M:
	hI = m.G1
	if hI == 0 {
		goto N
	}
	ar = bp
	aG = co
	ew = cp
O:
	hK = m.G1
	if hK == 0 {
		goto P
	}
	as = ew
	bq = N
Q:
	hL = m.G1
	if hL == 0 {
		goto R
	}
	br = bn
	a5 = aG
	cq = bq
S:
	hO = m.G1
	if hO == 0 {
		goto T
	}
	bs = br
	a6 = as
	a7 = cq
	a8 = F
U:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ai == 1) != 0 {
		goto V
	}
	cr = a5
W:
	hW = m.G1
	if hW == 0 {
		goto X
	}
	eC = bs
	cs = cr
	a9 = a6
	bt = a7
	bu = a8
Y:
	hX = m.G1
	if hX != 0 {
		goto Z
	}
	bv = d - -64
aa:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ai == 2) != 0 {
		goto ab
	}
	ct = cs
ac:
	h1 = m.G1
	if h1 == 0 {
		goto ad
	}
	cu = bv
	eD = ct
	eE = a9
	eF = bt
	eG = bu
ae:
	h2 = m.G1
	if h2 == 0 {
		goto af
	}
	ba = ar
	eL = cu
	by = eD
	eM = C
	eN = A
	aH = eE
	aI = eF
	at = eG
ag:
	h5 = m.G1
	if h5 == 0 {
		goto ah
	}
	bb = eL
	t = eM
	bz = eN
ai:
	h7 = m.G1
	if h7 == 0 {
		goto aj
	}
	bc = bb
	bA = by
	bd = t
	G = bz
ak:
	ib = m.G1
	if ib == 0 {
		goto al
	}
	bB = ba
am:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ai == 3) != 0 {
		goto an
	}
ao:
	ie = m.G1
	if ie == 0 {
		goto ap
	}
	bC = bB
aq:
	ih = m.G1
	if ih == 0 {
		goto ar
	}
	bF = bC
	aJ = bc
	fb = bA
	bG = bd
	bH = G
as:
	io = m.G1
	if io == 0 {
		goto at
	}
	fc = bF
	fd = aJ
	fe = fb
	ff = bG
	fg = bH
	fh = aH
	fi = aI
	fj = at
	c8 = u
	c9 = v
au:
	if base.F64_lt(c8, c9) != 0 {
		goto av
	}
	fk = 0
aw:
	ip = m.G1
	if ip != 0 {
		goto ax
	}
	fl = fk
ay:
	Q = fc
	K = fd
	H = fl
	R = ff
	S = fg
	T = fh
	U = fi
	V = fj
	aa = c8
	ab = c9
d:
	iq = m.G1
	if iq == 0 {
		goto az
	}
	fm = Q
	fn = K
	fo = H
	fp = R
	fq = S
	fr = T
	fs = U
	ft = V
	fQ = aa
	fR = ab
aA:
	ir = m.G1
	if ir == 0 {
		goto aB
	}
	fw = fn
	fx = fo
	fy = fp
aC:
	L = fm
	D = fw
	aK = fx
	av = fy
	aw = fq
	ax = fr
	ay = fs
	az = ft
	aC = fQ
	aD = fR
k:
	is = m.G1
	if is == 0 {
		goto aD
	}
	cL = x
	cM = aK
	cN = av
	cO = b
	cP = p
	cQ = e
aE:
	iv = m.G1
	if iv == 0 {
		goto aF
	}
	bJ = L
aG:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(ai == 4) != 0 {
		goto aH
	}
aI:
	iy = m.G1
	if iy == 0 {
		goto aJ
	}
	cR = bJ
	cS = cL
	cT = cM
	cU = cN
	cV = cO
	cW = cP
	cX = cQ
m:
	iA = m.G1
	if iA == 0 {
		goto aK
	}
	fC = cR
	fD = cS
	cY = D
	cZ = cT
	fE = cU
	fF = aw
	c0 = cV
	fG = cW
	fH = ax
	fI = ay
	c1 = cX
	fJ = B
	fK = az
	fS = aC
	fT = aD
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
aN:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ai == 5) != 0 {
		goto aO
	}
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	h = cY
	i = cZ
	j = c0
	k = c1
a:
	iI = m.G1
	if iI != 0 {
		goto aR
	}
	fL = base.B2i32(h == 0)
aS:
	aA = i
	aL = d
	bK = j
	bL = k
	bM = fL
l:
	iJ = m.G1
	if iJ == 0 {
		goto aT
	}
	fN = aA
aU:
	X = fN
	Y = aL
c:
	iN = m.G1
	if iN == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 84
	gD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gL = *(*int32)(unsafe.Add(a, uint32(o)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(o)+40))
	iX = *(*float64)(unsafe.Add(a, uint32(o)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(o)+52))
	gP = *(*int32)(unsafe.Add(a, uint32(o)+56))
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+60))
	gR = *(*int32)(unsafe.Add(a, uint32(o)+64))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+68))
	iY = *(*float64)(unsafe.Add(a, uint32(o)+72))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+80))
	gU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = gE
	c = gU
	E = gF
	bP = gG
	bQ = gH
	bR = gI
	di = gJ
	dj = gK
	bS = gL
	dk = gM
	dl = gN
	bT = gO
	bU = gP
	dm = gQ
	dn = gR
	bV = gS
	bW = gT
	c3 = iX
	c4 = iY
	goto v
e:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = aZ
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aT
	*(*float64)(unsafe.Add(a, uint32(q)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = aX
	*(*float64)(unsafe.Add(a, uint32(q)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = aY
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 84
	m.StepsLeft = f
	return 0
w:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	ai = g1
	goto x
y:
	g3 = m.G0
	aE = g3 - 112
	m.G0 = aE
	do = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bP != 0 {
		goto aW
	}
	dA = 0
	dB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if dA <= dB {
		goto aX
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	dC = b2 & 255
	if 0 <= b2 {
		goto aY
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= b3 {
		goto aZ
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f0 = base.I64_extend_i32_u(dD) & 255
	if 0 <= dD {
		ad = f0
		ak = c
		goto f
	}
	db = 255
	dE = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	f1 = base.I64_extend_i32_u(b2)&db<<14 ^ base.I64_extend_i32_u(b3)&db<<7 ^ f0<<21 ^ base.I64_extend_i32_u(dE)&db ^ 270548992
	if 0 <= dE {
		ad = f1
		ak = c + 3
		goto f
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	f2 = base.I64_extend_i32_u(dF)&255 ^ f1<<7 ^ 16384
	if 0 <= dF {
		ad = f2
		ak = c + 4
		goto f
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	f3 = base.I64_extend_i32_u(dG)&255 ^ f2<<7 ^ 16384
	if 0 <= dG {
		ad = f3
		ak = c + 5
		goto f
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	f4 = base.I64_extend_i32_u(dH)&255 ^ f3<<7 ^ 16384
	if 0 <= dH {
		ad = f4
		ak = c + 6
		goto f
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	f5 = base.I64_extend_i32_u(dI)&255 ^ f4<<7 ^ 16384
	if 0 <= dI {
		ad = f5
		ak = c + 7
		goto f
	}
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ad = i0 | f5<<8 ^ 32768
	ak = c + 8
f:
	if 4294967296 <= uint64(ad) {
		goto a0
	}
	dJ = base.I32_wrap_i64(ad)
a1:
	b4 = dJ
	b5 = ak - c + 1
n:
	*(*int32)(unsafe.Add(a, uint32(aE+108))) = b4
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	dK = b5 & 255
	b6 = g9
a2:
	dP = dK
	dQ = bQ
	dR = do
	dS = b6
	dT = dA
	b9 = b6
a3:
	ca = dP
	cb = dQ
	bi = base.B2i32(uint32(bh) < uint32(b9))
	d = aE
	cc = dR
	cd = b9
	bj = dS
	ce = dT
	goto z
o:
	dP = dO
	dQ = b8
	dR = do + 40
	dS = b7
	dT = 1
	b9 = b8 + b7
	goto a3
p:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[18]))))
	dO = dL
	b7 = dN
	b8 = ha
	goto o
aW:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if 0 <= dp {
		goto a4
	}
	w = c + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	dq = bX & 255
	if 0 <= bX {
		goto a5
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	if 0 <= bY {
		goto a6
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	fU = base.I64_extend_i32_u(dr) & 255
	if 0 <= dr {
		ac = fU
		aj = w
		goto g
	}
	da = 255
	ds = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	fV = base.I64_extend_i32_u(bX)&da<<14 ^ base.I64_extend_i32_u(bY)&da<<7 ^ fU<<21 ^ base.I64_extend_i32_u(ds)&da ^ 270548992
	if 0 <= ds {
		ac = fV
		aj = c + 4
		goto g
	}
	dt = int32(*(*int8)(unsafe.Add(a, uint32(w)+4)))
	fW = base.I64_extend_i32_u(dt)&255 ^ fV<<7 ^ 16384
	if 0 <= dt {
		ac = fW
		aj = c + 5
		goto g
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(w)+5)))
	fX = base.I64_extend_i32_u(du)&255 ^ fW<<7 ^ 16384
	if 0 <= du {
		ac = fX
		aj = c + 6
		goto g
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(w)+6)))
	fY = base.I64_extend_i32_u(dv)&255 ^ fX<<7 ^ 16384
	if 0 <= dv {
		ac = fY
		aj = c + 7
		goto g
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(w)+7)))
	fZ = base.I64_extend_i32_u(dw)&255 ^ fY<<7 ^ 16384
	if 0 <= dw {
		ac = fZ
		aj = c + 8
		goto g
	}
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	ac = iZ | fZ<<8 ^ 32768
	aj = c + 9
g:
	if 4294967296 <= uint64(ac) {
		goto a7
	}
	dx = base.I32_wrap_i64(ac)
a8:
	bZ = dx
	b0 = aj - w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(aE - -64))) = bZ
	dy = b0&255 + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if uint32(b1) < 128 {
		dL = dy
		dM = b1
		dN = dz
		goto p
	}
	dO = dy
	b7 = dz
	b8 = int32(uint32(b1-12) >> 1)
	goto o
a4:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dL = 2
	dM = dp
	dN = g4
	goto p
a5:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = g5&127<<7 | dq
	b0 = 2
	goto q
a6:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bZ = bY&255 | (dq<<7&16256 | g6&127<<14)
	b0 = 3
	goto q
a7:
	dx = -1
	goto a8
aX:
	dK = 1
	b6 = dB & 255
	goto a2
aY:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = g7&127<<7 | dC
	b5 = 2
	goto n
aZ:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b4 = b3&255 | (dC<<7&16256 | g8&127<<14)
	b5 = 3
	goto n
a0:
	dJ = -1
	goto a1
A:
	if bi != 0 {
		fC = bh
		fD = ca
		cY = cb
		cZ = bR
		fE = bi
		fF = bS
		c0 = cc
		fG = cd
		fH = bT
		fI = bU
		c1 = ce
		fJ = bV
		fK = bW
		fS = c3
		fT = c4
		goto aL
	}
	B = E + 23
	goto B
D:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a3 = dW
	a4 = base.B2i32(dW&36 == 0)
	goto E
F:
	if a4 == 0 {
		goto a9
	}
	if a3&8 != 0 {
		goto ba
	}
	bm = base.B2i32(a3&2 == 0)
	goto G
a9:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(J) {
		goto bb
	}
	al = -1
	switch J {
	case 0:
		h = J
		i = al
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bc
	}
	n = c + p
	f8 = *(*int64)(unsafe.Add(a, uint32(b)))
	bk = J - 1
	switch bk {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	case 3:
		goto bg
	case 4:
		goto bh
	case 5:
		goto bi
	default:
	}
	an = n
	ao = bk
	ap = y
	af = base.I64_extend_i32_u(J - 8)
h:
	if af < f8 {
		h = J
		i = al
		j = b
		k = e
		goto a
	}
	if af <= f8 {
		L = I
		D = J
		aK = al
		av = an
		aw = ao
		ax = ap
		ay = N
		az = F
		aC = u
		aD = v
		goto k
	}
	h = J
	i = 1
	j = b
	k = e
	goto a
bb:
	if J == 10 {
		goto bj
	}
	dX = 1
bk:
	aA = dX
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bj:
	dX = -1
	goto bk
bc:
	O = c + p
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	i2 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+7)))
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	i6 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	i7 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+5)))
	i8 = int64(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	bN = i2 + (i1<<48 | i3<<56 | i4<<40 | i5<<32 | i6<<24 | i7<<16 | i8<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bN
	dY = 8
	if bN&4503599627370495 != 0 {
		goto bl
	}
	dZ = dY
bm:
	f6 = 9218868437227405312
	if bN&f6 != f6 {
		goto bn
	}
	d0 = dZ
bo:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d0)
	am = 7
	aB = base.F64_reinterpret_i64(bN)
	if base.F64_ne(aB, aB) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_lt(aB, float64(-9.223372036854776e+18)) != 0 {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	if base.F64_ge(aB, float64(9.223372036854776e+18)) != 0 {
		goto bp
	}
	f7 = base.I64_trunc_sat_f64_s(aB)
	dc = *(*int64)(unsafe.Add(a, uint32(b)))
	if dc < f7 {
		goto bq
	}
	if f7 < dc {
		h = am
		i = al
		j = b
		k = e
		goto a
	}
	fP = base.F64_convert_i64_s(dc)
	if base.F64_lt(fP, aB) == 0 {
		fc = I
		fd = am
		fe = al
		ff = a4
		fg = a2
		fh = y
		fi = N
		fj = F
		c8 = aB
		c9 = fP
		goto au
	}
	h = am
	i = 1
	j = b
	k = e
	goto a
bl:
	dZ = 1
	goto bm
bn:
	d0 = dY
	goto bo
bp:
	h = am
	i = 1
	j = b
	k = e
	goto a
bq:
	h = am
	i = 1
	j = b
	k = e
	goto a
bi:
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	f9 = 56
	ga = 65280
	gb = 40
	gc = 16711680
	gd = 24
	ge = 4278190080
	gf = 8
	an = n
	ao = bk
	ap = y
	af = ae<<(uint(f9)%64) | ae&ga<<(uint(gb)%64) | (ae&gc<<(uint(gd)%64) | ae&ge<<(uint(gf)%64)) | (int64(uint64(ae)>>(uint(gb)%64))&ga | int64(uint64(ae)>>(uint(f9)%64)) | (int64(uint64(ae)>>(uint(gf)%64))&ge | int64(uint64(ae)>>(uint(gd)%64))&gc))
	goto h
bh:
	ja = int64(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	jc = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d7 = d6 | hj<<8
	an = n
	ao = d7
	ap = d6
	af = ja | (jb<<16 | jc<<24 | jd<<8) | base.I64_extend_i32_u(d7)<<32
	goto h
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	d4 = 16711935
	d5 = base.I32_rotr(cg&d4, int32(8))
	an = cg
	ao = d5
	ap = y
	af = base.I64_extend_i32_s(d5 | base.I32_rotr(cg, int32(24))&d4)
	goto h
bf:
	hg = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d2 = hg << 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	d3 = d2 | hh<<8
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	an = n
	ao = d3
	ap = d2
	af = base.I64_extend_i32_s(d3 | hi)
	goto h
be:
	he = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d1 = he << 8
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	an = n
	ao = d1
	ap = y
	af = base.I64_extend_i32_s(d1 | hf)
	goto h
bd:
	i9 = int64(*(*int8)(unsafe.Add(a, uint32(n))))
	an = n
	ao = bk
	ap = y
	af = i9
	goto h
ba:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if 10 <= uint32(r) {
		goto br
	}
	aq = -1
	switch r {
	case 0:
		h = r
		i = aq
		j = b
		k = e
		goto a
	default:
	case 7:
		goto bs
	}
	g = c + p
	l = d - -64
	switch r {
	case 0, 11:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8, 9:
		goto bB
	case 10:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32(r-12) >> (uint(ci) % 32))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(r&ci<<(uint(ci)%32))+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hA)
b:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(Z, Z) != 0 {
		goto bD
	}
	if base.F64_lt(Z, float64(-9.223372036854776e+18)) != 0 {
		goto bE
	}
	if base.F64_ge(Z, float64(9.223372036854776e+18)) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	gi = base.I64_trunc_sat_f64_s(Z)
	de = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if de < gi {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	if gi < de {
		goto bF
	}
	c7 = base.F64_convert_i64_s(de)
	if base.F64_lt(c7, Z) != 0 {
		h = r
		i = aq
		j = b
		k = e
		goto a
	}
	Q = I
	K = r
	H = base.F64_lt(Z, c7)
	R = a4
	S = l
	T = y
	U = N
	V = F
	aa = Z
	ab = c7
	goto d
br:
	if r == 10 {
		goto bG
	}
	d8 = 1
bH:
	aA = d8
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
bG:
	d8 = -1
	goto bH
bs:
	P = c + p
	je = int64(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	bO = jf + (je<<48 | jg<<56 | jh<<40 | ji<<32 | jj<<24 | jk<<16 | jl<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bO
	gg = 9218868437227405312
	ch = base.B2i32(bO&4503599627370495 == 0) | base.B2i32(bO&gg != gg)
	if ch != 0 {
		goto bI
	}
	d9 = 1
bJ:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(d9)
	bl = 7
	if ch == 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)))
	c6 = base.F64_reinterpret_i64(bO)
	if base.F64_gt(c5, c6) != 0 {
		h = bl
		i = aq
		j = b
		k = e
		goto a
	}
	if base.F64_lt(c5, c6) == 0 {
		L = I
		D = bl
		aK = aq
		av = ch
		aw = a2
		ax = y
		ay = N
		az = F
		aC = c5
		aD = c6
		goto k
	}
	h = bl
	i = 1
	j = b
	k = e
	goto a
bI:
	d9 = 8
	goto bJ
bB:
	hz = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hz)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(r - 8)
	goto b
bA:
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jF = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dd = jz + (jA<<48 | jB<<56 | jC<<40 | jD<<32 | jE<<24 | jF<<16 | jG<<8)
	*(*int64)(unsafe.Add(a, uint32(l))) = dd
	ed = 8
	if dd&4503599627370495 != 0 {
		goto bK
	}
	ee = ed
bL:
	gh = 9218868437227405312
	if dd&gh != gh {
		goto bM
	}
	ef = ee
bN:
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ef)
	goto b
bz:
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	js = int64(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jw = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	jx = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	hy = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hy)
	*(*int64)(unsafe.Add(a, uint32(l))) = jr + (jx<<48 | jy<<56 | jw<<40 | jv<<32 | ju<<24 | jt<<16 | js<<8)
	goto b
by:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hw = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hx = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hx)
	*(*int64)(unsafe.Add(a, uint32(l))) = jn | (jp<<16 | jq<<24 | jo<<8) | base.I64_extend_i32_u(hv|hw<<8)<<32
	goto b
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	hu = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hu)
	ec = 16711935
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(base.I32_rotr(eb, int32(24))&ec | base.I32_rotr(eb&ec, int32(8)))
	goto b
bw:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	hs = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	ht = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(ht)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hq | (hr<<8 | hs<<16))
	goto b
bv:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ho = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	hp = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_s(hn | ho<<8)
	goto b
bu:
	jm = int64(*(*int8)(unsafe.Add(a, uint32(g))))
	hm = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hm)
	*(*int64)(unsafe.Add(a, uint32(l))) = jm
	goto b
bt:
	hl = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hl)
	goto b
bC:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ea
	hk = 1025
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	goto b
bK:
	ee = 1
	goto bL
bM:
	ef = ed
	goto bN
bD:
	h = r
	i = 1
	j = b
	k = e
	goto a
bE:
	h = r
	i = 1
	j = b
	k = e
	goto a
bF:
	h = r
	i = 1
	j = b
	k = e
	goto a
H:
	if bm != 0 {
		ba = I
		eL = cf
		by = a3
		eM = bm
		eN = a2
		aH = y
		aI = N
		at = F
		goto ag
	}
	z = c + x
	eg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= eg {
		goto bO
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	eh = cj & 255
	if 0 <= cj {
		goto bP
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 0 <= ck {
		goto bQ
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	gj = base.I64_extend_i32_u(ei) & 255
	if 0 <= ei {
		ag = gj
		goto i
	}
	df = 255
	ej = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	gk = base.I64_extend_i32_u(cj)&df<<14 ^ base.I64_extend_i32_u(ck)&df<<7 ^ gj<<21 ^ base.I64_extend_i32_u(ej)&df ^ 270548992
	if 0 <= ej {
		ag = gk
		goto i
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(z)+4)))
	gl = base.I64_extend_i32_u(ek)&255 ^ gk<<7 ^ 16384
	if 0 <= ek {
		ag = gl
		goto i
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(z)+5)))
	gm = base.I64_extend_i32_u(el)&255 ^ gl<<7 ^ 16384
	if 0 <= el {
		ag = gm
		goto i
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(z)+6)))
	gn = base.I64_extend_i32_u(em)&255 ^ gm<<7 ^ 16384
	if 0 <= em {
		ag = gn
		goto i
	}
	en = int32(*(*int8)(unsafe.Add(a, uint32(z)+7)))
	gp = base.I64_extend_i32_u(en)&255 ^ gn<<7 ^ 16384
	if 0 <= en {
		ag = gp
		goto i
	}
	jH = int64(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ag = jH | gp<<8 ^ 32768
i:
	if 4294967296 <= uint64(ag) {
		goto bR
	}
	eo = base.I32_wrap_i64(ag)
bS:
	cl = eo
r:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cl
	hE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aF = hE
bT:
	if uint32(aF) < 12 {
		goto bU
	}
	ep = 1
	eq = 7
	if aF&ep == 0 {
		h = eq
		i = ep
		j = b
		k = e
		goto a
	}
	cm = int32(uint32(aF-12) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = cm
	bn = eq
	bo = base.B2i32(uint32(I) < uint32(cm+p))
	C = aF
	A = cm
	goto I
bO:
	aF = eg & 255
	goto bT
bP:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = hC&127<<7 | eh
	goto r
bQ:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cl = ck&255 | (eh<<7&16256 | hD&127<<14)
	goto r
bR:
	eo = -1
	goto bS
bU:
	h = aF
	i = -1
	j = b
	k = e
	goto a
J:
	if bo == 0 {
		goto bV
	}
	et = bo
	eu = y
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 93862
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 16837834
	bp = d + 48
	co = et
	cp = eu
	goto K
bV:
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+8)))
	es = base.B2i32(uint32(e) < uint32(er))
	if uint32(e) < uint32(er) {
		ar = I
		aG = cn
		ew = es
		goto O
	}
	et = cn
	eu = es
	goto bW
L:
	m.StepsLeft = f - 1
	Fn1651(m, 11, 16912267, bp)
	a = m.M
	f = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aM = bp
		aN = x
		aO = bn
		aP = co
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = cp
		aV = N
		aW = e
		aX = B
		aY = F
		a0 = u
		a1 = v
		aZ = 0
		goto e
	}
	goto M
N:
	hJ = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hJ)
	X = 0
	Y = d
	goto c
P:
	ex = *(*int32)(unsafe.Add(a, uint32(e<<2+aG)+20))
	as = ex
	bq = base.B2i32(ex == 0)
	goto Q
R:
	if bq != 0 {
		cu = bn
		eD = aG
		eE = as
		eF = bq
		eG = F
		goto ae
	}
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(hM)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(ey)
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hN
	ez = c + p
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	br = base.B2i32(eA != ey)
	a5 = ez
	cq = eA
	goto S
T:
	if br != 0 {
		eC = br
		cs = a5
		a9 = as
		bt = cq
		bu = F
		goto Y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = hP
	a6 = hR
	a7 = hQ
	a8 = hS
	goto U
V:
	m.StepsLeft = f - 1
	hU = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bs, A, a5, a7, a8)
	a = m.M
	f = m.StepsLeft
	eB = 1
	hV = m.G1
	if hV == eB {
		aM = ar
		aN = x
		aO = bs
		aP = a5
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = a6
		aV = a7
		aW = e
		aX = B
		aY = a8
		a0 = u
		a1 = v
		aZ = eB
		goto e
	}
	cr = hU
	goto W
X:
	Q = ar
	K = C
	H = cr
	R = C
	S = A
	T = a6
	U = a7
	V = a8
	aa = u
	ab = v
	goto d
Z:
	bv = eC
	goto aa
ab:
	m.StepsLeft = f - 1
	hZ = Fn2098(m, bv, b, a9, B)
	a = m.M
	f = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		aM = ar
		aN = x
		aO = bv
		aP = cs
		aQ = C
		aR = A
		aS = b
		aT = p
		aU = a9
		aV = bt
		aW = e
		aX = B
		aY = bu
		a0 = u
		a1 = v
		aZ = 2
		goto e
	}
	ct = hZ
	goto ac
ad:
	Q = ar
	K = C
	H = ct
	R = C
	S = A
	T = a9
	U = bt
	V = bu
	aa = u
	ab = v
	goto d
af:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A < bw {
		goto bX
	}
	bx = bw
bY:
	if bx != 0 {
		goto bZ
	}
b0:
	cy = 0
b1:
	if cy != 0 {
		h = cu
		i = cy
		j = b
		k = e
		goto a
	}
	Q = ar
	K = C
	H = A - bw
	R = C
	S = A
	T = bw
	U = eH
	V = bx
	aa = u
	ab = v
	goto d
bX:
	bx = A
	goto bY
bZ:
	cv = c + p
	cw = eH
	eI = bx
b2:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	eJ = h3 - h4
	if eJ != 0 {
		cy = eJ
		goto b1
	}
	cx = 1
	eK = eI - cx
	if eK != 0 {
		cv = cv + cx
		cw = cw + cx
		eI = eK
		goto b2
	}
	goto b0
ah:
	eO = c + x
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bb = h6
	t = eO
	bz = base.B2i32(by&16 == 0)
	goto ai
aj:
	if bz != 0 {
		bF = ba
		aJ = bb
		fb = by
		bG = t
		bH = bz
		goto as
	}
	eP = -1
	if base.I32_extend8_s(bb) < 0 {
		goto b3
	}
	au = bb
b4:
	if uint32(au) < 12 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	if au&1 != 0 {
		h = au
		i = eP
		j = b
		k = e
		goto a
	}
	eY = au - 12
	eZ = int32(uint32(eY) >> 1)
	bc = au
	bA = eY
	bd = base.B2i32(uint32(p+eZ) <= uint32(ba))
	G = eZ
	goto ak
b3:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	eQ = cz & 255
	if 0 <= cz {
		goto b5
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if 0 <= cA {
		goto b6
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	gq = base.I64_extend_i32_u(eR) & 255
	if 0 <= eR {
		ah = gq
		goto j
	}
	dg = 255
	eS = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	gr = base.I64_extend_i32_u(cz)&dg<<14 ^ base.I64_extend_i32_u(cA)&dg<<7 ^ gq<<21 ^ base.I64_extend_i32_u(eS)&dg ^ 270548992
	if 0 <= eS {
		ah = gr
		goto j
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(t)+4)))
	gs = base.I64_extend_i32_u(eT)&255 ^ gr<<7 ^ 16384
	if 0 <= eT {
		ah = gs
		goto j
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(t)+5)))
	gt = base.I64_extend_i32_u(eU)&255 ^ gs<<7 ^ 16384
	if 0 <= eU {
		ah = gt
		goto j
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(t)+6)))
	gu = base.I64_extend_i32_u(eV)&255 ^ gt<<7 ^ 16384
	if 0 <= eV {
		ah = gu
		goto j
	}
	eW = int32(*(*int8)(unsafe.Add(a, uint32(t)+7)))
	gv = base.I64_extend_i32_u(eW)&255 ^ gu<<7 ^ 16384
	if 0 <= eW {
		ah = gv
		goto j
	}
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	ah = jI | gv<<8 ^ 32768
j:
	if 4294967296 <= uint64(ah) {
		goto b7
	}
	eX = base.I32_wrap_i64(ah)
b8:
	cB = eX
s:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = cB
	ia = *(*int32)(unsafe.Add(a, uint32(d)+60))
	au = ia
	goto b4
b5:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = h8&127<<7 | eQ
	goto s
b6:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cB = cA&255 | (eQ<<7&16256 | h9&127<<14)
	goto s
b7:
	eX = -1
	goto b8
al:
	if bd != 0 {
		bC = ba
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 93892
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16837834
	bB = d + 32
	goto am
an:
	m.StepsLeft = f - 1
	Fn1651(m, 11, 16912267, bB)
	a = m.M
	f = m.StepsLeft
	id = m.G1
	if id == 1 {
		aM = bB
		aN = x
		aO = bc
		aP = bA
		aQ = bd
		aR = G
		aS = b
		aT = p
		aU = aH
		aV = aI
		aW = e
		aX = B
		aY = at
		a0 = u
		a1 = v
		aZ = 3
		goto e
	}
	goto ao
ap:
	ig = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ig)
	X = 0
	Y = d
	goto c
ar:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ii&4 != 0 {
		goto b9
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G < bD {
		goto ca
	}
	bE = bD
cb:
	if bE != 0 {
		goto cc
	}
cd:
	cH = 0
ce:
	e9 = 0
	fa = base.B2i32(cH == e9)
	if fa == e9 {
		goto cf
	}
	Q = bC
	K = bc
	H = G - bD
	R = bD
	S = G
	T = fa
	U = bE
	V = at
	aa = u
	ab = v
	goto d
b9:
	if bA == 0 {
		e4 = bd
		e5 = aH
		goto t
	}
	cC = c + p
	e0 = G
cg:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ij == 0 {
		goto ch
	}
	aA = 1
	aL = d
	bK = b
	bL = e
	bM = 0
	goto l
t:
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = bC
	K = bc
	H = G - ik
	R = e4
	S = G
	T = e5
	U = aI
	V = at
	aa = u
	ab = v
	goto d
ch:
	e1 = 1
	cD = e0 - e1
	e2 = 0
	e3 = base.B2i32(cD == e2)
	if e3 == e2 {
		cC = cC + e1
		e0 = cD
		goto cg
	}
	e4 = cD
	e5 = e3
	goto t
ca:
	bE = G
	goto cb
cc:
	cE = c + p
	cF = il
	e6 = bE
ci:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	e7 = im - in
	if e7 != 0 {
		cH = e7
		goto ce
	}
	cG = 1
	e8 = e6 - cG
	if e8 != 0 {
		cE = cE + cG
		cF = cF + cG
		e6 = e8
		goto ci
	}
	goto cd
cf:
	h = 7
	i = cH
	j = b
	k = e
	goto a
at:
	cI = 1
	switch aJ {
	case 0, 10:
		L = bF
		D = aJ
		aK = cI
		av = bG
		aw = bH
		ax = aH
		ay = aI
		az = at
		aC = u
		aD = v
		goto k
	default:
		h = aJ
		i = cI
		j = b
		k = e
		goto a
	case 7:
		fm = bF
		fn = aJ
		fo = cI
		fp = bG
		fq = bH
		fr = aH
		fs = aI
		ft = at
		fQ = u
		fR = v
		goto aA
	}
av:
	fk = -1
	goto aw
ax:
	fl = fe
	goto ay
az:
	if H == 0 {
		L = Q
		D = K
		aK = H
		av = R
		aw = S
		ax = T
		ay = U
		az = V
		aC = aa
		aD = ab
		goto k
	}
	h = K
	i = H
	j = b
	k = e
	goto a
aB:
	W = c + p
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(W)+7)))
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(W))))
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	jO = int64(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	dh = jK + (jJ<<48 | jL<<56 | jM<<40 | jN<<32 | jO<<24 | jP<<16 | jQ<<8)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dh
	cJ = 1
	gw = 9218868437227405312
	cK = base.B2i32(dh&4503599627370495 == 0) | base.B2i32(dh&gw != gw)
	if cK != 0 {
		goto cj
	}
	fu = cJ
ck:
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(fu)
	fv = 7
	if cK != 0 {
		h = fv
		i = cJ
		j = b
		k = e
		goto a
	}
	fw = fv
	fx = cJ
	fy = cK
	goto aC
cj:
	fu = 8
	goto ck
aD:
	be = e + 1
	it = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	if be == it {
		cR = L
		cS = x
		cT = aK
		cU = av
		cV = b
		cW = p
		cX = be
		goto m
	}
	if 128 <= uint32(D) {
		goto cl
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[18]))))
	bf = iu
cm:
	bI = p + bf
	if uint32(L) < uint32(bI) {
		cR = L
		cS = x
		cT = bf
		cU = av
		cV = b
		cW = bI
		cX = be
		goto m
	}
	fz = b + 40
	fA = x
	gx = base.I64_extend_i32_u(D)
cn:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bg = fA + 1
	gy = int64(uint64(gx) >> 7)
	if gy != 0 {
		fA = bg
		gx = gy
		goto cn
	}
	fB = base.B2i32(uint32(bg) < uint32(bj))
	if uint32(bg) < uint32(bj) {
		I = L
		x = bg
		cf = D
		dU = bf
		dV = fB
		a2 = aw
		b = fz
		p = bI
		y = ax
		N = ay
		e = be
		F = az
		u = aC
		v = aD
		goto C
	}
	cL = bg
	cM = bf
	cN = fB
	cO = fz
	cP = bI
	cQ = be
	goto aE
cl:
	bf = int32(uint32(D-12) >> 1)
	goto cm
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 93943
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16837834
	bJ = d + 16
	goto aG
aH:
	m.StepsLeft = f - 1
	Fn1651(m, 11, 16912267, bJ)
	a = m.M
	f = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		aM = bJ
		aN = cL
		aO = D
		aP = cM
		aQ = cN
		aR = aw
		aS = cO
		aT = cP
		aU = ax
		aV = ay
		aW = cQ
		aX = B
		aY = az
		a0 = aC
		a1 = aD
		aZ = 4
		goto e
	}
	goto aI
aJ:
	iz = 11
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(iz)
	X = 0
	Y = d
	goto c
aK:
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+26)) = uint8(iB)
	iC = int32(*(*int8)(unsafe.Add(a, uint32(E)+22)))
	X = iC
	Y = d
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 93781
	*(*int32)(unsafe.Add(a, uint32(d))) = 16837834
	goto aN
aO:
	m.StepsLeft = f - 1
	Fn1651(m, 11, 16912267, d)
	a = m.M
	f = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		aM = fC
		aN = fD
		aO = cY
		aP = cZ
		aQ = fE
		aR = fF
		aS = c0
		aT = fG
		aU = fH
		aV = fI
		aW = c1
		aX = fJ
		aY = fK
		a0 = fS
		a1 = fT
		aZ = 5
		goto e
	}
	goto aP
aQ:
	iH = 11
	*(*uint8)(unsafe.Add(a, uint32(E)+23)) = uint8(iH)
	X = 0
	Y = d
	goto c
aR:
	fL = h
	goto aS
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(E)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+16))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+iL))))
	if c2 == 0 {
		X = aA
		Y = aL
		goto c
	}
	if c2&2 != 0 {
		goto co
	}
cp:
	fN = 0 - aA
	goto aU
co:
	if bM != 0 {
		goto cq
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	fM = iM & 1
cr:
	if fM == c2&1 {
		X = aA
		Y = aL
		goto c
	}
	goto cp
cq:
	fM = 1
	goto cr
aV:
	m.G0 = Y + 112
	m.StepsLeft = f
	return X
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, gp, gq, gr, gs, gt, i, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, j, bG, aa, bH, aS, bI, aT, dh, di, aU int32
	var dj, dk, dl, bJ, bK, gJ, gK, gL, gM, gN, gO, gP, n, gQ, gR, dm int32
	var dn, bL, k, P, gS, do, dp, gT, f, aV, bM, gU, gV, aW, gW, dq int32
	var gX, gY, G, gZ, g0, R, bN, g1, g2, bO, dr, g3, g4, ds, dt, at int32
	var S, du, T, dv, ab, bP, bQ, bR, bS, bT, bU, aj, ak, g5, ac, ad int32
	var g6, g7, al, bV, bW, bX, bY, dw, dx, e, d, au, g8, dy, bZ, g9 int32
	var dz, ha, hb, b0, hc, hd, he, dA, aX, dB, hf, dC, hg, hh, hi, hj int32
	var hk, dD, hl, dE, hm, dF, dG, hn, ho, hp, b1, b2, hq, b3, dH, b4 int32
	var hr, dI, dJ, b5, hs, b6, aY, dK, ht, hu, dL, hv, hw, b7, dM, hx int32
	var hy, hz, dN, dO, dP, aZ, b8, hA, hB, hC, b9, ca, hD, hE, dQ, dR int32
	var hF, hG, dS, cb, dT, hH, cc, cd, hI, hJ, ce, hK, hL, a0, a1, av int32
	var dU, dV, dW, hM, dX, cf, aw, cg, ch, dY, ci, cj, dZ, ck, d0, ax int32
	var d1, d2, d3, hN, cl, cm, ay, hO, cn, hP, hQ, ae, hR, co, d4, a2 int32
	var am, cp, cq, d5, cr, d6, a3, az, U, aA, hS, hT, d7, cs, hU, hV int32
	var d8, d9, aB, aC, V, ct, hW, ea, a4, eb, cu, ec, hX, ed, cv, a5 int32
	var ee, hY, hZ, a6, ef, eg, eh, ei, h0, a7, ej, cw, ek, el, em, en int32
	var eo, ep, eq, er, es, et, a8, eu, ev, ew, ex, W, a9, aD, an, o int32
	var p, h, q, r, h1, ey, h2, h3, ez, h4, cx, h5, cy, h6, h7, h8 int32
	var eA, c, h9, ia, aE, ib, eB, ic, id, ie, eC, eD, ig, ih, eE, ba int32
	var ii, aF, bb, bc, eF, cz, ij, eG, eH, eI, ik, eJ, eK, eL, I, X int32
	var H, J, il, bd, eM, eN, eO, cA, im, eP, eQ, be, in, eR, eS, eT int32
	var eU, io, ip, cB, cC, cD, eV, iq, ir, eW, eX, eY, eZ, bf, e0, is int32
	var it, cE, cF, cG, e1, iu, iv, e2, e3, cH, iw, ix, iy, bg, iz, iA int32
	var iB, iC, iD, iE, e4, e5, cI, iF, iG, iH, cJ, iI, iJ, bh, iK, iL int32
	var bi, iM, iN, iO, cK, iP, iQ, iR, iS, iT, e6, e7, e8, cL, iU, iV int32
	var bj, iW, iX, iY, af, cM, iZ, i0, aG, i1, e9, i2, i3, i4, cN, i5 int32
	var Q, i6, i7, i8, i9, ja, jb, jc, fa, bk, jd, je, fb, aH, bl, jf int32
	var bm, fc, aI, bn, jg, bo, jh, ji, jj, jk, jl, jm, fd, fe, cO, jn int32
	var jo, jp, cP, jq, jr, bp, js, jt, bq, ju, jv, jw, cQ, jx, jy, jz int32
	var jA, jB, ff, fg, fh, cR, jC, jD, br, jE, jF, jG, fi, fj, fk, jH int32
	var fl, cS, fm, jI, fn, fo, fp, fq, fr, K, jJ, jK, bs, jL, bt, jM int32
	var fs, bu, jN, cT, ao, ft, fu, fv, fw, cU, fx, fy, fz, cV, fA, fB int32
	var jO, aJ, fC, cW, ap, jP, fD, cX, jQ, bv, bw, bx, fE, fF, jR, fG int32
	var fH, fI, jS, cY, jT, aK, fJ, fK, Y, by, aL, fL, jU, N, jV, fM int32
	var fN, jW, fO, jX, aM, aN, aO, bz, aP, cZ, fP, fQ, c0, jY, fR, jZ int32
	var fS, fT, fU, fV, aQ, j0, j1, j2, c1, j3, fW, j4, j5, j6, j7, t int32
	var u, v, w, x, y, z, A, B, C, D, E, j8, j9, ka, kb, kc int32
	var kd, l, ke, kf, kg int32
	var kh, c2, bA, aR, fX, fY, c3, fZ, bB, f0, f1, c4, bC, f2, c5, f3 int64
	var c6, c7, f4, f5, f6, ag, aq, c8, f7, f8, f9, c9, da, bD, db, ga int64
	var gb, Z, ki, kj, kk, kl, gc, gd, ge, bE, gf, dc, gg, gh, ah, gi int64
	var gj, bF, dd, de, gk, df, ar, dg, ai, gl, gm, as, g, L, gn, O int64
	var km, F int64
	_, _, _, _, _, _ = hR, iQ, iS, jy, jA, jY
	s = 0
	gp = m.G1
	if gp == 2 {
		goto W
	}
	j = l0
	bG = l1
	aa = l2
	bH = s
	aS = s
	bI = s
	aT = s
	dh = s
	di = s
	aU = s
	dj = s
	dk = s
	dl = s
	bJ = s
	bK = s
	c2 = 0
X:
	gJ = m.G1
	if gJ == 2 {
		goto Y
	}
	n = s
Z:
	gQ = m.G1
	if gQ == 0 {
		goto aa
	}
	bL = di
	k = dk
	P = dl
ab:
	gS = m.G1
	if gS == 0 {
		goto ac
	}
	f = dh
	aV = bL
	bM = dj
ad:
	gU = m.G1
	if gU == 0 {
		goto ae
	}
	aW = bG
af:
	gW = m.G1
	dq = 0
	if base.B2i32(gW == dq)|base.B2i32(n == dq) != 0 {
		goto ag
	}
ah:
	gY = m.G1
	if gY == 0 {
		goto d
	}
	G = aW
ai:
	gZ = m.G1
	if gZ == 0 {
		goto aj
	}
	W = bH
	a9 = aS
	aD = bI
	an = aT
	o = aV
	p = aU
	h = bM
	q = bJ
	r = bK
	L = c2
ak:
	h1 = m.G1
	if aD != 0 {
		goto al
	}
	ey = 1
am:
	if ey != 0 {
		goto an
	}
	cy = a9
ao:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(n == 2) != 0 {
		goto ap
	}
	eA = cy
aq:
	c = eA
ar:
	h9 = m.G1
	if h9 == 0 {
		goto as
	}
	aE = aD
at:
	ib = m.G1
	if aE != 0 {
		goto au
	}
	eB = 1
av:
	if eB != 0 {
		goto aw
	}
	eD = aE
ax:
	ig = m.G1
	if ig == 0 {
		goto ay
	}
	I = G
	X = W
	H = eD
	J = an
az:
	il = m.G1
	if il == 0 {
		goto aA
	}
aB:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(n == 4) != 0 {
		goto aC
	}
aD:
	iy = m.G1
	if iy != 0 {
		goto aE
	}
	bg = base.B2i32(f == 0)
aF:
	iz = m.G1
	if iz == 0 {
		goto aG
	}
	cI = bg
aH:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(n == 5) != 0 {
		goto aI
	}
aJ:
	iH = m.G1
	if iH == 0 {
		goto d
	}
	cJ = cI
w:
	iI = m.G1
	if iI == 0 {
		goto aK
	}
	bh = cJ
aL:
	iK = m.G1
	if iK == 0 {
		goto aM
	}
	bi = bh
aN:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(n == 6) != 0 {
		goto aO
	}
	cK = X
aP:
	iP = m.G1
	if iP == 0 {
		goto aQ
	}
	e7 = bi
aR:
	e8 = e7
	cL = cK
aS:
	iU = m.G1
	if iU == 0 {
		goto aT
	}
	bj = e8
aU:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(n == 7) != 0 {
		goto aV
	}
aW:
	iY = m.G1
	if iY == 0 {
		goto d
	}
	af = bj
	cM = cL
x:
	iZ = m.G1
	if iZ == 0 {
		goto aX
	}
	aG = cM
	O = L
aY:
	i1 = m.G1
	if aG != 0 {
		goto aZ
	}
	e9 = 1
a0:
	if e9 != 0 {
		goto a1
	}
	Q = aG
a2:
	i6 = m.G1
	if i6 == 0 {
		goto a3
	}
a4:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(n == 9) != 0 {
		goto a5
	}
	fa = Q
a6:
	bk = fa
a7:
	jd = m.G1
	if jd == 0 {
		goto a8
	}
	fb = H
a9:
	aH = bk
	bl = fb
y:
	jf = m.G1
	if jf == 0 {
		goto ba
	}
	aI = aH
	bn = bl
bb:
	jg = m.G1
	if jg != 0 {
		goto bc
	}
	bo = base.B2i32(f == 0)
bd:
	jh = m.G1
	if jh == 0 {
		goto be
	}
	cO = bo
bf:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(n == 10) != 0 {
		goto bg
	}
bh:
	jp = m.G1
	if jp == 0 {
		goto d
	}
	cP = cO
z:
	jq = m.G1
	if jq == 0 {
		goto bi
	}
	bp = cP
bj:
	js = m.G1
	if js == 0 {
		goto bk
	}
	bq = bp
bl:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(n == 11) != 0 {
		goto bm
	}
	cQ = aI
bn:
	jx = m.G1
	if jx == 0 {
		goto bo
	}
	fg = bq
bp:
	fh = fg
	cR = cQ
bq:
	jC = m.G1
	if jC == 0 {
		goto br
	}
	br = fh
bs:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(n == 12) != 0 {
		goto bt
	}
bu:
	jG = m.G1
	if jG == 0 {
		goto d
	}
	fi = br
	fj = cR
	fk = p
bv:
	jH = m.G1
	if jH == 0 {
		goto bw
	}
	fp = J
bx:
	fq = fi
	fr = fp
	K = fk
by:
	jJ = m.G1
	if jJ == 0 {
		goto bz
	}
d:
	j7 = m.G1
	if j7 == 0 {
		goto bA
	}
bB:
	m.StepsLeft = b
	return
W:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 68
	gt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	gv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gB = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+44))
	kh = *(*int64)(unsafe.Add(a, uint32(i)+48))
	gF = *(*int32)(unsafe.Add(a, uint32(i)+56))
	gG = *(*int32)(unsafe.Add(a, uint32(i)+60))
	gH = *(*int32)(unsafe.Add(a, uint32(i)+64))
	gI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = gu
	bG = gI
	aa = gv
	bH = gw
	aS = gx
	bI = gy
	aT = gz
	dh = gA
	di = gB
	aU = gC
	dj = gD
	dk = gE
	dl = gF
	bJ = gG
	bK = gH
	c2 = kh
	goto X
c:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = E
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = D
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 68
	m.StepsLeft = b
	return
Y:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	n = gP
	goto Z
aa:
	gR = m.G0
	dm = gR - 32
	m.G0 = dm
	dn = *(*int32)(unsafe.Add(a, uint32(j)+268))
	bL = base.B2i32(dn == 0)
	k = dn
	P = dm
	goto ab
ac:
	if bL != 0 {
		goto d
	}
	do = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	gT = *(*int32)(unsafe.Add(a, uint32(dp)+136))
	f = dp
	aV = base.B2i32(do < gT)
	bM = do
	goto ad
ae:
	if aV != 0 {
		G = bG
		goto ai
	}
	gV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = gV
	aW = P + 16
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1718(m, j, 16813421, aW)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		t = j
		u = aW
		v = bH
		w = aS
		x = bI
		y = aT
		z = aV
		A = aU
		B = bM
		C = bJ
		D = bK
		F = c2
		E = 0
		goto c
	}
	goto ah
aj:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	if 1 < uint32(g0) {
		at = aT
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(R) < 2 {
		at = R
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(g1)+uint32(_consts[20]))))
	if 0 <= g2 {
		at = R
		goto j
	}
	if 2 <= uint32(R-1) {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = R - 2
	at = R
j:
	S = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(S) < 16 {
		goto bE
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	T = du + S
	dv = T - 6
	if dv == 0 {
		az = T
		U = S
		goto k
	}
	ab = 0
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if bP == ab {
		goto bF
	}
	if bP&223 != 65 {
		goto bG
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T-5))))
	if bQ == 0 {
		goto bH
	}
	if bQ&223 != 76 {
		goto bI
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T-4))))
	if bR == 0 {
		goto bJ
	}
	if bR&223 != 87 {
		goto bK
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T-3))))
	if bS == 0 {
		goto bL
	}
	if bS&223 != 65 {
		goto bM
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(T-2))))
	if bT == 0 {
		goto bN
	}
	if bT&223 != 89 {
		goto bO
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	if bU == 0 {
		goto bP
	}
	if bU&223 == 83 {
		goto bQ
	}
	aj = bU + 17923632
	ak = 16799713
g:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ac = ak
	ad = g5
e:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+uint32(_consts[11]))))
	if g7 != ad {
		az = T
		U = S
		goto k
	}
bQ:
	al = 0
	bV = al
	bW = al
	bX = al
	bY = al
	dw = al
	dx = al
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = bX + du
	d = P + 28
	bA = 0
	aR = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[21]))))
	switch g8 {
	case 0:
		goto bS
	case 1:
		goto bT
	case 2, 27:
		ah = aR
		goto f
	case 3:
		goto A
	case 4, 5:
		goto bU
	case 6:
		goto bV
	case 7:
		goto bW
	case 8:
		goto bX
	case 9:
		goto bY
	case 10:
		goto bZ
	case 11:
		goto b0
	case 12:
		goto b1
	case 13:
		goto b2
	case 14:
		goto b3
	case 15:
		goto b4
	case 16:
		goto b5
	case 17:
		goto b6
	case 18:
		goto b7
	case 19:
		goto b8
	case 20:
		goto b9
	case 21:
		goto ca
	case 22:
		goto cb
	case 23:
		goto cc
	case 24:
		goto cd
	case 25:
		goto ce
	case 26:
		goto cf
	default:
	case 29:
		goto cg
	case 30:
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
b:
	as = 1
h:
	g = as
a:
	ae = *(*int32)(unsafe.Add(a, uint32(P)+28))
	hR = base.B2i32(ae&-2 == 184)
	if ae&-2 == 184 {
		goto ci
	}
	co = bV
cj:
	if ae&-2 == 184 {
		goto ck
	}
	d4 = bW
cl:
	if ae&-2 == 184 {
		goto cm
	}
	a2 = bY
cn:
	if ae&-2 == 184 {
		goto co
	}
	am = ae
cp:
	cp = base.I32_wrap_i64(g) + bX
	if ae&-2 == 184 {
		goto cq
	}
	cq = cp
cr:
	if uint32(cp) < uint32(S) {
		bV = d4
		bW = cq
		bX = cp
		bY = am
		dw = a2
		dx = co
		goto bR
	}
	if am != 97 {
		az = am
		U = S
		goto k
	}
	if a2 != 96 {
		az = am
		U = S
		goto k
	}
	d5 = cq
	cr = am
	d6 = a2
	a3 = co
cs:
	if uint32(a3) < 3 {
		goto ct
	}
	az = cr
	U = a3
k:
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	hT = int32(*(*int8)(unsafe.Add(a, uint32(hS)+uint32(_consts[20]))))
	if 0 <= hT {
		goto cu
	}
	d7 = 2
	cs = d7
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cs+aA-1))))
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU)+uint32(_consts[20]))))
	if 0 <= hV {
		goto cw
	}
	aB = aA
	aC = U
B:
	V = 0
	ct = az
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[22]))))
	if aC != hW {
		a7 = ct
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[23])))
	if ea == 0 {
		a7 = ct
		goto p
	}
	a4 = ea
	eb = aC + 1
	cu = aB
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if ec == 0 {
		goto cz
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[11]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[11]))))
	if ed != cv {
		a6 = cv
		ef = ed
		goto C
	}
	a5 = 1
	ee = eb - a5
	if uint32(a5) < uint32(ee) {
		a4 = a4 + a5
		eb = ee
		cu = cu + a5
		goto cy
	}
	eg = cv
cA:
	eh = 1
	if V&3 == eh {
		goto cB
	}
	ei = eh
cC:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[24]))))
	eq = V
	er = eg
	es = ei
	et = aB
	a8 = 0
	eu = h0
	ev = V<<4 + 16
cD:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = ex
	a9 = eq
	aD = base.B2i32(f == ew)
	an = er
	o = es
	p = et
	h = a8
	q = ev
	r = eu
	L = base.I64_extend_i32_u(base.B2i32(a8 != ew)) + (base.I64_extend_i32_u(ex) + base.I64_extend_i32_u(a8)) + 1
	goto ak
bC:
	bO = bN + 1
	dr = R - 2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(g3)+uint32(_consts[20]))))
	if g4 < 0 {
		at = R
		goto j
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		bO = bO + ds
		dr = dt
		goto cE
	}
	goto bD
D:
	eq = ek
	er = el
	es = em
	et = en
	a8 = eo
	eu = ep
	ev = 0
	goto cD
ct:
	ek = d5
	el = cr
	em = 1
	en = d6
	eo = a3
	ep = 65
	goto D
bE:
	d5 = aS
	cr = at
	d6 = aU
	a3 = S
	goto cs
bF:
	ac = 16799708
	ad = ab
	goto e
bG:
	aj = bP + 17923632
	ak = 16799708
	goto g
bH:
	ac = 16799709
	ad = ab
	goto e
bI:
	aj = bQ + 17923632
	ak = 16799709
	goto g
bJ:
	ac = 16799710
	ad = ab
	goto e
bK:
	aj = bR + 17923632
	ak = 16799710
	goto g
bL:
	ac = 16799711
	ad = ab
	goto e
bM:
	aj = bS + 17923632
	ak = 16799711
	goto g
bN:
	ac = 16799712
	ad = ab
	goto e
bO:
	aj = bT + 17923632
	ak = 16799712
	goto g
bP:
	ac = 16799713
	ad = ab
	goto e
i:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ay&255)+uint32(_consts[20]))))
	if hO&70 == 0 {
		as = ai
		goto h
	}
	cn = base.I32_wrap_i64(ai) + e + 1
	gl = ai
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	gm = gl + 1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+uint32(_consts[20]))))
	if hQ&70 != 0 {
		cn = cn + 1
		gl = gm
		goto cF
	}
	as = gm
	goto h
q:
	a0 = 0
	a1 = dG
	av = dF
	bF = bA
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((a1-58)&255) <= 245 {
		goto cH
	}
	dW = av
cI:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(a0+(e+1)))))
	a0 = a0 + 1
	a1 = hM
	av = dW
	bF = bF + 1
	goto cG
f:
	ce = e + base.I32_wrap_i64(ah)
	gi = ah - 1
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi + 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[20]))))
	if hL&70 != 0 {
		ce = ce + 1
		gi = gj
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = gj
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = 0
	goto a
ch:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hI != 187 {
		ah = aR
		goto f
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hJ != 191 {
		ah = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	g = 3
	goto a
bS:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hG != 39 {
		ah = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	dS = e + 1
	ge = 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = ge + 1
	cb = dS + 1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[20]))))
	if hH&8 != 0 {
		dS = cb
		ge = bE
		goto cK
	}
	if dT == 39 {
		goto cL
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	cc = cb
	dc = bE
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd == 0 {
		goto F
	}
	if cd == 39 {
		goto F
	}
	cc = cc + 1
	dc = dc + 1
	goto cN
bT:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[21]))))
	if 2 < uint32(hw) {
		ah = aR
		goto f
	}
	b7 = e + 2
	gb = 1
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = gb + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[21]))))
	if uint32(hx) < 3 {
		b7 = b7 + 1
		gb = Z
		goto cO
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[20]))))
	if hy&70 != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(Z)-1))))
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[11]))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	kj = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[11]))))
	kk = base.I64_rem_s(Z^(ki*3^kj<<2), int64(127))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(kk))+uint32(_consts[25]))))
	if dO != 0 {
		goto cQ
	}
G:
	g = Z
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dI == 0 {
		goto cR
	}
	dJ = dI
	ag = 1
	aq = bA
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = dJ & 255
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[20]))))
	if hs&70 != 0 {
		goto cT
	}
	if b5 != 40 {
		goto H
	}
	if aq <= 0 {
		goto H
	}
	b6 = e + base.I32_wrap_i64(ag) + 1
	c8 = ag + 1
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if aY == 0 {
		goto cV
	}
	f7 = c8 + 1
	if aY != 41 {
		goto cW
	}
cX:
	if aY == 41 {
		as = f7
		goto h
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = c8
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	b4 = e + 1
	f5 = bA
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = f5 + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if 246 <= uint32((hr-58)&255) {
		b4 = b4 + 1
		f5 = f6
		goto cY
	}
	as = f6
	goto h
cZ:
	b3 = e + 1
	c7 = 1
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dH == 0 {
		goto c1
	}
	f4 = c7 + 1
	if dH != 93 {
		b3 = b3 + 1
		c7 = f4
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = f4
	goto a
A:
	dF = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG != 48 {
		goto q
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hn|32 != 120 {
		goto q
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[20]))))
	if hp&8 == 0 {
		goto q
	}
	b1 = e + 3
	c6 = 3
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[20]))))
	if hq&8 == 0 {
		goto c3
	}
c4:
	b1 = b1 + 1
	c6 = c6 + 1
	goto c2
cf:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((hm-58)&255) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto b
c5:
	if au == 39 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = bC
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = f3
	goto a
c7:
	dD = dy
	c4 = 1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == dD&255 {
		goto c9
	}
	f2 = c4
da:
	c5 = f2 + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(c5)))))
	if dE != 0 {
		dD = dE
		c4 = c5
		goto c8
	}
	f3 = c5
	goto I
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto b
bZ:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hk != 124 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	g = 2
	goto a
b4:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hj != 61 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	g = 2
	goto a
b2:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hi - 61 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto b
b1:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hh - 60 {
	case 0:
		goto df
	case 1:
		goto dg
	case 2:
		goto dh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto b
b3:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hg == 61 {
		goto di
	}
	f1 = 1
dj:
	g = f1
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto b
b5:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if he != 42 {
		goto E
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dA == 0 {
		goto E
	}
	aX = e + 3
	dB = dA
	bB = 3
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB&255 == 42 {
		goto dl
	}
dm:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dC == 0 {
		f0 = bB
		goto J
	}
	aX = aX + 1
	dB = dC
	bB = bB + 1
	goto dk
ca:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto b
b7:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto b
b6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto b
b0:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch hb - 45 {
	case 0:
		goto dn
	default:
	case 17:
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto b
bW:
	bZ = e + 1
	fX = bA
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = fX + 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	dz = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+uint32(_consts[20]))))
	if ha&dz != 0 {
		bZ = bZ + dz
		fX = fY
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	g = fY
	goto a
bX:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dy != 0 {
		goto c7
	}
	f3 = 1
	goto I
bY:
	if au != 93 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	g = 1
	goto a
do:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if hd == 62 {
		goto dq
	}
	fZ = 2
dr:
	g = fZ
	goto a
dn:
	b0 = e + 2
	c3 = 2
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	switch hc {
	case 0, 10:
		goto dt
	default:
	}
	b0 = b0 + 1
	c3 = c3 + 1
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	g = c3
	goto a
dq:
	fZ = 3
	goto dr
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	g = f0
	goto a
du:
	f0 = bB + 1
	goto J
dl:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if hf == 47 {
		goto du
	}
	goto dm
di:
	f1 = 2
	goto dj
df:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	g = 2
	goto a
dh:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	g = 2
	goto a
dg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	g = 2
	goto a
de:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	g = 2
	goto a
dd:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	g = 2
	goto a
dc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto b
c9:
	bC = c4 + 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bC)))))
	if hl != au {
		goto c5
	}
	f2 = bC
	goto da
c6:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	g = bC
	goto a
c3:
	if b2 != 95 {
		ay = b2
		ai = c6
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto c4
c1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = c7
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	g = ga
	goto a
cR:
	ga = 1
	goto K
dv:
	if db != 0 {
		as = bD
		goto h
	}
	ga = bD
	goto K
r:
	goto dv
L:
	da = f9 + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(da)))))
	if dL != 0 {
		dJ = dL
		ag = da
		aq = c9
		goto cS
	}
	bD = da
	db = c9
	goto r
cT:
	f9 = ag
	c9 = aq + 1
	goto L
H:
	if b5 != 58 {
		bD = ag
		db = aq
		goto r
	}
	f8 = ag + 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(f8)))))
	if hu != 58 {
		bD = ag
		db = aq
		goto r
	}
	f9 = f8
	c9 = aq
	goto L
cW:
	dK = 1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[20]))))
	if ht&dK == 0 {
		b6 = b6 + dK
		c8 = f7
		goto cU
	}
	goto cX
cP:
	ah = Z + 1
	goto f
M:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	goto G
cQ:
	dP = dO
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = dP & 255
	kl = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27]))))
	if Z != kl {
		goto l
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[28]))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[29]))))
	if dN&223 != hA {
		goto l
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+uint32(_consts[30]))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hB != hC&223 {
		goto l
	}
	if Z < 3 {
		goto M
	}
	b9 = e + 2
	ca = b8 + 17924274
	gc = Z - 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if hD != hE&223 {
		goto l
	}
	dQ = 1
	gd = gc - 1
	if gd != 0 {
		b9 = b9 + dQ
		ca = ca + dQ
		gc = gd
		goto dx
	}
	goto M
l:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31]))))
	if dR != 0 {
		dP = dR
		goto dw
	}
	goto G
N:
	g = gh + gg
	goto a
cL:
	gf = 1
	if bE&gf == 0 {
		gg = bE
		gh = gf
		goto N
	}
	goto cM
dy:
	gg = dc
	gh = base.I64_extend_i32_u(base.B2i32(cd != 0))
	goto N
F:
	goto dy
O:
	if (ax|32)&255 != 101 {
		ay = ax
		ai = ar
		goto i
	}
	d2 = e + d0
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if uint32((d3-58)&255) <= 245 {
		goto dz
	}
dA:
	if d1 == 156 {
		goto dB
	}
dC:
	cl = base.I32_wrap_i64(ar) + e + 2
	dg = ar + 2
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if uint32((cm-58)&255) <= 245 {
		goto dE
	}
dF:
	cl = cl + 1
	dg = dg + 1
	goto dD
P:
	aw = dX
	ch = 154
	ci = av
	de = bF
	cf = aw
	cg = ch
	dY = ci
	dd = de
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 0 {
		goto dG
	}
	cj = base.I32_wrap_i64(dd)
	gk = dd
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = cj + 1
	df = gk + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+(e+1)))))
	if 245 < uint32((ck-58)&255) {
		cj = dZ
		gk = df
		goto dH
	}
	if ck&255 != 95 {
		d0 = dZ
		ax = ck
		d1 = dY
		ar = df
		goto O
	}
	aw = 0
	ch = 183
	de = df
	cf = aw
	cg = ch
	dd = de
	goto Q
dI:
	dX = 1
	goto P
cH:
	dU = a1 & 255
	if dU == 95 {
		dV = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = dV
		dW = dV
		goto cI
	}
	if dU != 46 {
		d0 = a0
		ax = a1
		d1 = av
		ar = bF
		goto O
	}
	if av != 156 {
		goto dI
	}
	dX = 0
	goto P
dG:
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	aw = 1
	ci = cg
	cf = aw
	dY = ci
	goto Q
dz:
	switch d3 - 43 {
	case 0, 2:
	default:
		ay = ax
		ai = ar
		goto i
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(d2+2))))
	if uint32((hN-58)&255) < 246 {
		ay = ax
		ai = ar
		goto i
	}
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto dC
dE:
	if cm&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto dF
	}
	ay = cm
	ai = dg
	goto i
ci:
	co = dx
	goto cj
ck:
	d4 = bV
	goto cl
cm:
	a2 = dw
	goto cn
co:
	am = bY
	goto cp
cq:
	cq = bW
	goto cr
cu:
	aB = aA
	aC = U
	goto B
dJ:
	d9 = aA + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	aB = d9
	aC = U - d7
	goto B
cw:
	d8 = cs + 1
	if d8 != U {
		cs = d8
		goto cv
	}
	goto dJ
dK:
	ek = cw
	el = a7
	em = ej
	en = aB
	eo = aC
	ep = 65
	goto D
p:
	ej = 1
	cw = V + ej
	if cw != 6 {
		V = cw
		ct = a7
		goto cx
	}
	goto dK
C:
	if a6 != ef&255 {
		a7 = a6
		goto p
	}
	eg = a6
	goto cA
cz:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+uint32(_consts[11]))))
	a6 = 0
	ef = hZ
	goto C
cB:
	ei = 5
	goto cC
al:
	ey = h1
	goto am
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(n == 1) != 0 {
		goto dL
	}
	cx = a9
dM:
	h5 = m.G1
	if h5 == 0 {
		c = cx
		goto ar
	}
	cy = cx
	goto ao
dL:
	m.StepsLeft = b - 1
	h3 = Fn1677(m, f, L)
	a = m.M
	b = m.StepsLeft
	ez = 1
	h4 = m.G1
	if h4 == ez {
		t = j
		u = G
		v = W
		w = a9
		x = aD
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = ez
		goto c
	}
	cx = h3
	goto dM
ap:
	m.StepsLeft = b - 1
	h7 = Fn1662(m, L)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		t = j
		u = G
		v = W
		w = cy
		x = aD
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 2
		goto c
	}
	eA = h7
	goto aq
as:
	if c == 0 {
		goto d
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j)+242)))
	aE = base.B2i32(uint32(ia) < 2)
	goto at
au:
	eB = ib
	goto av
aw:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(n == 3) != 0 {
		goto dN
	}
	eC = aE
dO:
	eD = eC
	goto ax
dN:
	m.StepsLeft = b - 1
	id = Fn2243(m, j, c, G)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		t = j
		u = G
		v = W
		w = c
		x = aE
		y = an
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 3
		goto c
	}
	eC = id
	goto dO
ay:
	if W != 0 {
		goto dP
	}
dQ:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(W+c))) = uint8(eE)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ii = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[20]))))
	if ii < eE {
		goto dR
	}
	eJ = ba
	eK = an
dS:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	I = base.B2i32(eL == 0)
	X = eJ
	H = eL
	J = eK
	goto az
dP:
	ih = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, c, ih, W)
	goto dQ
dR:
	if ba == 91 {
		goto dT
	}
	aF = ba
dU:
	bb = 1
	bc = c
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if eF == aF {
		goto dW
	}
	eG = bb
	eH = eF
dX:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(eH)
	eI = 1
	bb = eG + eI
	bc = bc + eI
	goto dV
dT:
	aF = 93
	goto dU
dY:
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(ik)
	eJ = cz
	eK = aF
	goto dS
dW:
	cz = bb + 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c+cz))))
	if aF != ij {
		goto dY
	}
	eG = cz
	eH = aF
	goto dX
aA:
	if I != 0 {
		af = j
		cM = X
		goto x
	}
	bd = 0
	if c == bd {
		be = bd
		goto R
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eM == 0 {
		be = bd
		goto R
	}
	eN = eM
	eO = bd
	cA = c + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(eN&255)+uint32(_consts[11]))))
	eP = im + eO
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if eQ != 0 {
		eN = eQ
		eO = eP
		cA = cA + 1
		goto dZ
	}
	be = eP
R:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	eR = be & 255
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k+be&15)+64)))
	eU = eS + eT*12
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+7)))
	if eR != io {
		goto S
	}
	ip = *(*int32)(unsafe.Add(a, uint32(eU)))
	cB = ip
	cC = c
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD == eV {
		goto d1
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[11]))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[11]))))
	if iq != ir {
		goto S
	}
d2:
	eW = 1
	cB = cB + eW
	cC = cC + eW
	goto d0
d3:
	if cH < 0 {
		af = j
		cM = X
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	goto aB
s:
	goto d3
S:
	eX = 1
	eY = base.I32_extend16_s(in)
	if eY <= eX {
		goto d4
	}
	eZ = eY
d5:
	bf = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = eS + bf*12
	is = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+7)))
	if is != eR {
		goto T
	}
	it = *(*int32)(unsafe.Add(a, uint32(e0)))
	cE = it
	cF = c
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG == e1 {
		goto d8
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[11]))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[11]))))
	if iu != iv {
		goto T
	}
d9:
	e2 = 1
	cE = cE + e2
	cF = cF + e2
	goto d7
d1:
	if cD != 0 {
		goto d2
	}
	cH = eT
	goto s
d4:
	eZ = eX
	goto d5
ea:
	cH = -1
	goto s
T:
	e3 = bf + 1
	if e3 != eZ {
		bf = e3
		goto d6
	}
	goto ea
d8:
	if cG != 0 {
		goto d9
	}
	cH = bf
	goto s
aC:
	m.StepsLeft = b - 1
	Fn1718(m, j, 16817173, P)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		t = j
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 4
		goto c
	}
	goto aD
aE:
	bg = j
	goto aF
aG:
	if bg != 0 {
		cJ = bg
		goto w
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(iA) <= uint32(c) {
		goto eb
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(iB) <= uint32(c) {
		goto ec
	}
	iD = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(iD)) {
		iE = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = iE
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto d
	}
eb:
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+552))
	e5 = base.B2i32(e4 == 0)
	if e4 == 0 {
		cJ = e5
		goto w
	}
	cI = e5
	goto aH
ec:
	iC = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto d
aI:
	m.StepsLeft = b - 1
	Fn1656(m, f, c)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		t = cI
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 5
		goto c
	}
	goto aJ
aK:
	iJ = *(*int32)(unsafe.Add(a, _consts[13]))
	bh = base.B2i32(iJ == 0)
	goto aL
aM:
	if bh != 0 {
		e8 = bh
		cL = X
		goto aS
	}
	iL = *(*int32)(unsafe.Add(a, _consts[14]))
	bi = iL
	goto aN
aO:
	m.StepsLeft = b - 1
	iN = m.T0[bi].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		t = bi
		u = I
		v = X
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 6
		goto c
	}
	cK = iN
	goto aP
aQ:
	iQ = 18705640
	iR = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = iR - cK
	iS = 18705676
	iT = *(*int32)(unsafe.Add(a, _consts[16]))
	e6 = iT - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = e6
	e7 = e6
	goto aR
aT:
	iV = *(*int32)(unsafe.Add(a, _consts[17]))
	bj = iV
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		t = bj
		u = I
		v = cL
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = L
		E = 7
		goto c
	}
	goto aW
aX:
	gn = 12
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = i0
	O = base.I64_extend16_s(base.I64_extend_i32_u(H))*gn + gn
	goto aY
aZ:
	e9 = i1
	goto a0
a1:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(n == 8) != 0 {
		goto ed
	}
	cN = aG
ee:
	i5 = m.G1
	if i5 == 0 {
		bk = cN
		goto a7
	}
	Q = cN
	goto a2
ed:
	m.StepsLeft = b - 1
	i3 = Fn1677(m, f, O)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		t = af
		u = I
		v = aG
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 8
		goto c
	}
	cN = i3
	goto ee
a3:
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(i7) <= uint32(Q) {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(i8) <= uint32(Q) {
		goto ef
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(Q) < uint32(i9) {
		goto t
	}
	km = int64(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint64(O) <= uint64(km) {
		aH = Q
		bl = H
		goto y
	}
t:
	goto a4
ef:
	if 129 <= uint64(O) {
		goto t
	}
	aH = Q
	bl = H
	goto y
a5:
	m.StepsLeft = b - 1
	jb = Fn1678(m, f, Q, O)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		t = af
		u = I
		v = Q
		w = c
		x = H
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 9
		goto c
	}
	fa = jb
	goto a6
a8:
	if bk == 0 {
		aI = bk
		bn = H
		goto bb
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(k)+34)))
	fb = je
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aH
	bm = aH + base.I32_extend16_s(bl)*12
	*(*int32)(unsafe.Add(a, uint32(bm))) = c
	*(*int64)(unsafe.Add(a, uint32(bm)+4)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fc != 0 {
		fi = af
		fj = fc
		fk = bm
		goto bv
	}
	fq = af
	fr = 0
	K = bm
	goto by
bc:
	bo = af
	goto bd
be:
	if bo != 0 {
		cP = bo
		goto z
	}
	ji = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(ji) <= uint32(c) {
		goto eg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(jj) <= uint32(c) {
		goto eh
	}
	jl = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(jl)) {
		jm = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = jm
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto d
	}
eg:
	fd = *(*int32)(unsafe.Add(a, uint32(f)+552))
	fe = base.B2i32(fd == 0)
	if fd == 0 {
		cP = fe
		goto z
	}
	cO = fe
	goto bf
eh:
	jk = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = jk
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto d
bg:
	m.StepsLeft = b - 1
	Fn1656(m, f, c)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		t = cO
		u = I
		v = aI
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 10
		goto c
	}
	goto bh
bi:
	jr = *(*int32)(unsafe.Add(a, _consts[13]))
	bp = base.B2i32(jr == 0)
	goto bj
bk:
	if bp != 0 {
		fh = bp
		cR = aI
		goto bq
	}
	jt = *(*int32)(unsafe.Add(a, _consts[14]))
	bq = jt
	goto bl
bm:
	m.StepsLeft = b - 1
	jv = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		t = bq
		u = I
		v = aI
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 11
		goto c
	}
	cQ = jv
	goto bn
bo:
	jy = 18705640
	jz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = jz - cQ
	jA = 18705676
	jB = *(*int32)(unsafe.Add(a, _consts[16]))
	ff = jB - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = ff
	fg = ff
	goto bp
br:
	jD = *(*int32)(unsafe.Add(a, _consts[17]))
	br = jD
	goto bs
bt:
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		t = br
		u = I
		v = cR
		w = c
		x = bn
		y = J
		z = o
		A = p
		B = h
		C = q
		D = r
		F = O
		E = 12
		goto c
	}
	goto bu
bw:
	fl = fj
	cS = c + 1
	fm = 0
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(fl&255)+uint32(_consts[11]))))
	fn = fm + jI
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if fo != 0 {
		fl = fo
		cS = cS + 1
		fm = fn
		goto ei
	}
	fp = fn
	goto bx
bz:
	*(*uint8)(unsafe.Add(a, uint32(K)+7)) = uint8(fr)
	if h == 0 {
		goto ej
	}
	if c&3 == 0 {
		ao = c
		goto m
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if jK == 0 {
		goto ek
	}
	bs = c + 1
	if bs&3 == 0 {
		ao = bs
		goto m
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if jL == 0 {
		aJ = bs
		goto n
	}
	bt = c + 2
	if bt&3 == 0 {
		ao = bt
		goto m
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if jM == 0 {
		aJ = bt
		goto n
	}
	fs = 3
	bu = c + fs
	if bu&fs == 0 {
		ao = bu
		goto m
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if jN == 0 {
		aJ = bu
		goto n
	}
	cT = c + 4
	if cT&3 != 0 {
		aJ = cT
		goto n
	}
	ao = cT
m:
	ft = ao - 5
	fu = ao - 4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 4
	fw = ft + fv
	cU = fu + fv
	fx = *(*int32)(unsafe.Add(a, uint32(cU)))
	fy = -2139062144
	if (16843008-fx|fx)&fy == fy {
		ft = fw
		fu = cU
		goto el
	}
	fz = fw
	cV = cU
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = 1
	fB = fz + fA
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if jO != 0 {
		fz = fB
		cV = cV + fA
		goto em
	}
	aJ = fB
n:
	fC = aJ - c
en:
	cW = c + fC&1073741823
	ap = cW + 1
	if h != 0 {
		goto eo
	}
ep:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+h))) = uint8(fD)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+1)))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(cX)+uint32(_consts[20]))))
	if jQ < fD {
		goto eq
	}
er:
	cY = 0
	jT = m.G0
	aK = jT - 16
	m.G0 = aK
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if fJ == cY {
		goto es
	}
	fK = 0
	Y = cW + 2
	by = 67
	aL = cY
	fL = fJ
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[11]))))
	N = jU | fK<<8
	if N <= 1668050785 {
		goto eu
	}
	if base.B2i32(N != 1668050786)&base.B2i32(N != 1952807028) != 0 {
		goto u
	}
	fO = 66
ev:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = fO
	aN = aL
	aO = jX
v:
	if aO != 0 {
		fK = N
		Y = Y + 1
		by = aM
		aL = aN
		fL = aO
		goto et
	}
	bz = aM
	aP = aN
U:
	if K != 0 {
		goto ew
	}
ex:
	m.G0 = aK + 16
	j0 = base.I32_extend8_s(bz)
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(j0)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+10)))
	j2 = j1 | 4
	*(*uint16)(unsafe.Add(a, uint32(K)+10)) = uint16(j2)
ey:
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if c1 <= 255 {
		goto ez
	}
eA:
	fW = 1
	j4 = c1 + fW
	*(*uint16)(unsafe.Add(a, uint32(k)+34)) = uint16(j4)
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+36)))
	j6 = j5 + fW
	*(*uint16)(unsafe.Add(a, uint32(k)+36)) = uint16(j6)
	*(*int32)(unsafe.Add(a, uint32(fq)+192)) = 0
	goto d
ej:
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(r)
	goto ey
ek:
	fC = 0
	goto en
eo:
	jP = *(*int32)(unsafe.Add(a, uint32(aa)))
	base.MemoryCopy(m, ap, jP, h)
	goto ep
eq:
	if cX == 91 {
		goto eB
	}
	bv = cX
eC:
	bw = 1
	bx = ap
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ap))))
	if fE == bv {
		goto eE
	}
	fG = bw
	fH = fE
eF:
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fH)
	fI = 1
	bw = fG + fI
	bx = bx + fI
	goto eD
eB:
	bv = 93
	goto eC
eG:
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jS)
	goto er
eE:
	fF = bw + 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(ap+fF))))
	if bv != jR {
		goto eG
	}
	fG = fF
	fH = bv
	goto eF
es:
	bz = 67
	aP = cY
	goto U
u:
	if base.B2i32(N != 1919246700)&base.B2i32(N != 1718382433)&base.B2i32(N != 1685026146) != 0 {
		goto V
	}
	if by != 67 {
		goto V
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = 69
	aN = aL
	aO = jW
	goto v
eH:
	switch by - 67 {
	case 0, 2:
		goto eI
	default:
		goto u
	}
eu:
	if N == 1651273570 {
		goto eH
	}
	if N != 1667785074 {
		goto u
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = 66
	aN = Y
	aO = jV
	goto v
eI:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if fM == 40 {
		goto eJ
	}
	fN = aL
eK:
	aM = 65
	aN = fN
	aO = fM
	goto v
eJ:
	fN = Y
	goto eK
V:
	if N&16777215 != 6909556 {
		fO = by
		goto ev
	}
	bz = 68
	aP = aL
	goto U
ew:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
	cZ = 1
	if 66 < uint32(bz) {
		aQ = cZ
		goto o
	}
	if aP == 0 {
		goto eL
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fP == 0 {
		aQ = cZ
		goto o
	}
	fQ = fP
	c0 = aP
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((fQ-58)&255) {
		goto eN
	}
	fU = c0 + 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	if fV != 0 {
		fQ = fV
		c0 = fU
		goto eM
	}
	aQ = cZ
o:
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(aQ)
	goto ex
eL:
	aQ = 5
	goto o
eN:
	m.StepsLeft = b - 1
	jY = Fn1827(m, c0, aK+12)
	a = m.M
	b = m.StepsLeft
	fR = 254
	jZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fS = base.I32_div_s(jZ, int32(4))
	if fR <= fS {
		goto eO
	}
	fT = fS
eP:
	aQ = fT + 1
	goto o
eO:
	fT = fR
	goto eP
ez:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+7)))
	*(*uint8)(unsafe.Add(a, uint32(k+j3&15)+64)) = uint8(c1)
	goto eA
bA:
	m.G0 = P + 32
	goto bB
}
func Fn2365(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, eL, eM, eN, eO, eP, g, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, d, Z, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, fb, fc, fd, fe, ff, fg, fh, s, fi, cx, fj, fk, fl, b, cy int32
	var cz, ag, cA, cB, cC, bJ, cD, r, aI, bK, bL, aJ, bM, aK, cE, a5 int32
	var aL, aM, bN, aN, fm, fn, cF, fo, cG, ad, a6, a7, ah, fp, ai, cH int32
	var cI, fq, cJ, cK, fr, cL, cM, cN, a8, cO, fs, cP, ft, fu, fv, cQ int32
	var cR, cS, fw, aO, a9, j, e, aa, ba, o, fx, cT, fy, cU, bO, fz int32
	var fA, bP, fB, bb, fC, cV, fD, aP, cW, cX, bQ, bR, p, fE, q, fF int32
	var cY, cZ, bc, bd, aj, c0, c1, c2, c3, c4, fG, fH, c5, fI, be, ak int32
	var al, am, aQ, fJ, c6, fK, fL, c7, fM, bS, fN, bf, fO, c8, an, c9 int32
	var da, db, bT, fP, bg, dc, dd, de, df, bU, bh, bV, bi, bj, t, u int32
	var fQ, fR, bk, fS, dg, fT, dh, di, fU, dj, dk, fV, dl, bl, bW, v int32
	var fW, bX, dm, dn, aR, ae, ao, do, dp, dq, fX, fY, dr, fZ, bm, aS int32
	var aT, f0, ds, f1, f2, f3, bY, f4, bn, f5, dt, ap, du, dv, dw, dx int32
	var f6, dy, f7, bo, aU, aq, f8, dz, f9, ga, gb, bZ, gc, bp, gd, dA int32
	var ar, dB, dC, dD, dE, b0, ge, dF, dG, bq, dH, dI, dJ, dK, dL, b1 int32
	var br, bs, bt, bu, gf, gg, aV, gh, dM, dN, dO, dP, bv, bw, bx, ab int32
	var w, x, y, gi, dQ, gj, gk, gl, aW, as, aX, gm, dR, gn, gp, gq int32
	var b2, gr, b3, gs, dS, aY, dT, dU, dV, dW, dX, gt, dY, gu, gv, f int32
	var l, by, gw, dZ, gx, gy, gz, d0, gA, d1, gB, af, gC, d2, gD, gE int32
	var gF, gG, gH, bz, gI, gJ, bA, gK, gL, gM, b4, gN, gO, d3, gP, gQ int32
	var d4, d5, d6, d7, bB, gR, gS, aZ, gT, gU, gV, d8, d9, gW, gX, gY int32
	var b5, ea, eb, gZ, ec, ed, ee, at, au, av, g0, bC, g1, g2, g3, bD int32
	var a0, a1, a2, g4, ef, g5, g6, g7, b6, g8, bE, g9, eg, aw, eh, ei int32
	var ej, ek, ax, ha, ay, hb, el, em, hc, b7, az, hd, aA, he, hf, en int32
	var eo, ep, eq, er, es, aB, aC, aD, aE, P, Q, R, S, T, U, V int32
	var W, X, Y, hg, hh, hi, hj, et, eu, hk, aF, a3, ac, a4, hl, ev int32
	var hm, hn, ho, b8, hp, ew, hq, ex, aG, ey, ez, eA, eB, eC, hr, eD int32
	var hs, ht, n, k, b9, hu, hv, hw, hx, hy, hz, hA, hB, bF, hC, eE int32
	var hD, hE, hF, hG, hH, bG, hI, hJ, bH, hK, hL, hM, ca, hN, hO, hP int32
	var hQ, hR, eF, eG, bI, eH, hS, hT, cb, hU, hV, hW, eI, hX, hY, hZ int32
	var cc, h0, eJ, aH, h1, cd, eK, h2, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, h3, h4, h5, h6, h7, h8, h, h9, ia int32
	var ib int32
	_, _, _, _ = gO, gP, hO, hQ
	i = 0
	eL = m.G1
	if eL == 2 {
		goto h
	}
	d = l0
	Z = l1
	ce = i
	cf = i
	cg = i
	ch = i
	ci = i
	cj = i
	ck = i
	cl = i
	cm = i
	cn = i
	co = i
	cp = i
	cq = i
	cr = i
	cs = i
	ct = i
	cu = i
	cv = i
	cw = i
i:
	fb = m.G1
	if fb == 2 {
		goto j
	}
	s = i
k:
	fi = m.G1
	if fi == 0 {
		goto l
	}
	b = ch
	cy = ci
	cz = cj
	ag = cp
	cA = cq
m:
	cB = ce
	cC = cf
	bJ = cg
	cD = cy
	r = cz
	aI = ck
	bK = cl
	bL = cm
	aJ = cn
	bM = co
	aK = cA
	cE = cr
	a5 = cs
	aL = ct
	aM = cu
	bN = cv
	aN = cw
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fm = m.G1
	if fm == 0 {
		goto o
	}
	ad = cB
	a6 = cC
	a7 = cD
	ah = cE
p:
	fp = m.G1
	if fp == 0 {
		goto q
	}
	aO = a6
	a9 = bJ
	j = a7
	e = bK
	aa = bL
	ba = bM
	o = bN
r:
	fx = m.G1
	if aO != 0 {
		goto s
	}
	cT = 1
t:
	if cT != 0 {
		goto u
	}
	bb = ba
v:
	fC = m.G1
	if fC == 0 {
		goto w
	}
	cW = aO
	cX = a9
x:
	bQ = cW
	bR = cX
	p = bb
y:
	fE = m.G1
	if fE != 0 {
		goto z
	}
	q = base.B2i32(j <= 0)
A:
	fF = m.G1
	if fF == 0 {
		goto B
	}
	cZ = ad
	bc = aL
	bd = aN
C:
	aj = cZ
	c0 = bQ
	c1 = bR
	c2 = aI
	c3 = aJ
	c4 = aM
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fG = m.G1
	if fG == 0 {
		goto E
	}
	be = c0
	ak = c1
	al = c2
	am = c3
	aQ = c4
F:
	fJ = m.G1
	if aQ != 0 {
		goto G
	}
	c6 = 1
H:
	if c6 != 0 {
		goto I
	}
	bf = be
J:
	fO = m.G1
	if fO == 0 {
		goto K
	}
	c9 = bf
	da = aQ
L:
	db = c9
	bT = da
M:
	fP = m.G1
	if fP == 0 {
		goto N
	}
	dd = aj
	de = db
O:
	df = dd
	bU = de
	bh = ak
	bV = al
	bi = am
	bj = bc
	t = bT
	u = bd
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	bk = df
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	bl = bk
	bW = bU
	v = bV
T:
	fW = m.G1
	if fW == 0 {
		goto U
	}
	dm = bl
	dn = bW
	aR = bj
V:
	ae = dm
	ao = dn
	do = bh
	dp = aa
	dq = bi
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fX = m.G1
	if fX == 0 {
		goto X
	}
	bm = do
	aS = dp
	aT = dq
Y:
	f0 = m.G1
	if aS != 0 {
		goto Z
	}
	ds = 1
aa:
	if ds != 0 {
		goto ab
	}
	bn = bm
ac:
	f5 = m.G1
	if f5 == 0 {
		goto ad
	}
	du = bn
	dv = aS
ae:
	dw = du
	dx = dv
af:
	f6 = m.G1
	if f6 == 0 {
		goto ag
	}
	bo = dw
	aU = dx
	aq = aT
ah:
	f8 = m.G1
	if aU != 0 {
		goto ai
	}
	dz = 1
aj:
	if dz != 0 {
		goto ak
	}
	bp = bo
al:
	gd = m.G1
	if gd == 0 {
		goto am
	}
	dC = bp
	dD = aU
an:
	dE = dC
	b0 = dD
ao:
	ge = m.G1
	if ge == 0 {
		goto ap
	}
	dI = ae
	dJ = ao
	dK = dE
aq:
	dL = dI
	b1 = dJ
	br = dK
	bs = b0
	bt = aq
	bu = aR
ar:
	gf = m.G1
	if gf == 0 {
		goto as
	}
	dO = dL
	dP = b1
at:
	bv = dO
	bw = dP
	bx = br
	ab = v
	w = bs
	x = bt
	y = bu
f:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	aW = bv
	as = bw
	aX = bx
av:
	gm = m.G1
	if aX != 0 {
		goto aw
	}
	dR = 1
ax:
	if dR != 0 {
		goto ay
	}
	b3 = aW
az:
	gs = m.G1
	if gs == 0 {
		goto aA
	}
	dT = as
	dU = aX
aB:
	dV = b3
	dW = dT
	dX = dU
aC:
	gt = m.G1
	if gt == 0 {
		goto aD
	}
	f = dV
	l = dW
	by = dX
aE:
	gw = m.G1
	if gw == 0 {
		goto aF
	}
	af = by
aG:
	gC = m.G1
	if af != 0 {
		goto aH
	}
	d2 = 1
aI:
	if d2 != 0 {
		goto aJ
	}
aK:
	gG = m.G1
	if gG == 0 {
		goto aL
	}
	bz = l
aM:
	gI = m.G1
	if gI == 0 {
		goto aN
	}
	bA = bz
aO:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(s == 6) != 0 {
		goto aP
	}
	b4 = bA
aQ:
	gN = m.G1
	if gN == 0 {
		goto aR
	}
	d5 = b4
	d6 = af
aS:
	d7 = d5
	bB = d6
aT:
	gR = m.G1
	if gR == 0 {
		goto aU
	}
	aZ = d7
aV:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(s == 7) != 0 {
		goto aW
	}
aX:
	gV = m.G1
	if gV == 0 {
		at = f
		au = aZ
		av = bB
		goto b
	}
	d8 = aZ
	d9 = bB
aY:
	gW = m.G1
	if gW == 0 {
		goto aZ
	}
	ec = f
	ed = d8
	ee = d9
a0:
	at = ec
	au = ed
	av = ee
b:
	g0 = m.G1
	if g0 == 0 {
		goto a1
	}
	bD = at
	a0 = au
	a1 = av
	a2 = ab
a2:
	g4 = m.G1
	if a2 != 0 {
		goto a3
	}
	ef = 1
a4:
	if ef != 0 {
		goto a5
	}
	bE = bD
a6:
	g9 = m.G1
	if g9 == 0 {
		goto a7
	}
	ei = bE
	ej = a2
a8:
	ek = ei
	ax = ej
a9:
	ha = m.G1
	if ha == 0 {
		goto ba
	}
	eq = ek
	er = a0
	es = a1
bb:
	aB = eq
	aC = er
	aD = es
	aE = j
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
c:
	hg = m.G1
	if hg == 0 {
		goto bc
	}
	aF = aB
	a3 = aC
	ac = aD
	a4 = aE
bd:
	hl = m.G1
	if a4 != 0 {
		goto be
	}
	ev = 1
bf:
	if ev != 0 {
		goto bg
	}
	ew = a4
bh:
	hq = m.G1
	if hq == 0 {
		goto bi
	}
	ez = aF
	eA = ew
bj:
	eB = ez
	eC = eA
bk:
	hr = m.G1
	if hr == 0 {
		goto bl
	}
	n = eB
	k = a3
	b9 = eC
bm:
	hu = m.G1
	if hu == 0 {
		goto bn
	}
	bF = b9
bo:
	hC = m.G1
	if bF != 0 {
		goto bp
	}
	eE = 1
bq:
	if eE != 0 {
		goto br
	}
bs:
	hG = m.G1
	if hG == 0 {
		goto bt
	}
	bG = bF
bu:
	hI = m.G1
	if hI == 0 {
		goto bv
	}
	bH = bG
bw:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(s == 11) != 0 {
		goto bx
	}
	ca = k
by:
	hN = m.G1
	if hN == 0 {
		goto bz
	}
	eG = bH
bA:
	bI = ca
	eH = eG
bB:
	hS = m.G1
	if hS == 0 {
		goto bC
	}
	cb = eH
bD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(s == 12) != 0 {
		goto bE
	}
bF:
	hW = m.G1
	if hW == 0 {
		aH = bI
		goto d
	}
	eI = bI
bG:
	hX = m.G1
	if hX == 0 {
		goto bH
	}
	eJ = eI
bI:
	aH = eJ
d:
	h1 = m.G1
	if h1 == 0 {
		goto bJ
	}
e:
	m.StepsLeft = c
	return
h:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 84
	eP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = eQ
	Z = fa
	ce = eR
	cf = eS
	cg = eT
	ch = eU
	ci = eV
	cj = eW
	ck = eX
	cl = eY
	cm = eZ
	cn = e0
	co = e1
	cp = e2
	cq = e3
	cr = e4
	cs = e5
	ct = e6
	cu = e7
	cv = e8
	cw = e9
	goto i
a:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = O
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = N
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 84
	m.StepsLeft = c
	return
j:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	s = fh
	goto k
l:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	fj = base.B2i32(cx <= 0)
	if cx <= 0 {
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = fl
	cy = fj
	cz = fk
	ag = d + 132
	cA = 0
	goto m
o:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if fn != 0 {
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ad = cG
	a6 = cF
	a7 = base.B2i32(cG < 0)
	ah = fo
	goto p
q:
	if a7 != 0 {
		aB = ad
		aC = a6
		aD = bJ
		aE = a7
		P = aI
		Q = bK
		R = bL
		S = aJ
		T = bM
		U = a5
		V = aL
		W = aM
		X = bN
		Y = aN
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	cH = base.B2i32(ai != 1)
	if cH == 0 {
		goto bK
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ai <= cL {
		goto bL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai + cN
	a8 = cN + 1
g:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if cO != 0 {
		goto bM
	}
	cQ = cO
	cR = 0
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = base.B2i32(cS < fw)
	a9 = cQ
	j = ai
	e = a8
	aa = cR
	ba = cS
	o = cH
	goto r
bK:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cI != 0 {
		cK = cI - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cK)
		fr = *(*int32)(unsafe.Add(a, uint32(ag+cK&255<<2)))
		a8 = fr
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = fq + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	a8 = cJ
	goto g
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cL - ai
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cM + ai
	a8 = cM
	goto g
bM:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	cP = base.B2i32(fs == 0)
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cQ = cP
	cR = cP + fv
	goto bN
s:
	cT = fx
	goto t
u:
	fy = m.G1
	cU = 0
	if base.B2i32(fy == cU)|base.B2i32(s == cU) != 0 {
		goto bO
	}
	bP = ba
bP:
	fB = m.G1
	if fB == 0 {
		bQ = aO
		bR = a9
		p = bP
		goto y
	}
	bb = bP
	goto v
bO:
	bO = 0
	m.StepsLeft = c - 1
	fz = Fn1851(m, b, 35, ad, bO, bO)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		z = ad
		A = aO
		B = a9
		C = j
		D = aI
		E = e
		F = aa
		G = aJ
		H = ba
		I = a5
		J = aL
		K = aM
		L = o
		N = aN
		O = bO
		goto a
	}
	bP = fz
	goto bP
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb + 1
	cV = bb * 20
	fD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aP = cV + fD
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aP))) = 35
	cW = aP
	cX = cV
	goto x
z:
	q = a5
	goto A
B:
	if q != 0 {
		df = ad
		bU = bQ
		bh = bR
		bV = aI
		bi = aJ
		bj = aL
		t = aM
		u = aN
		goto P
	}
	cY = 1
	cZ = j
	bc = aa - cY
	bd = e - cY
	goto C
E:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	be = c5
	ak = aj + bd
	al = aj + bc
	am = fH
	aQ = base.B2i32(c5 < fI)
	goto F
G:
	c6 = fJ
	goto H
I:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(s == 1) != 0 {
		goto bQ
	}
	bS = be
bR:
	fN = m.G1
	if fN == 0 {
		db = bS
		bT = aQ
		goto M
	}
	bf = bS
	goto J
bQ:
	m.StepsLeft = c - 1
	fL = Fn1851(m, b, 95, am, al, ak)
	a = m.M
	c = m.StepsLeft
	c7 = 1
	fM = m.G1
	if fM == c7 {
		z = aj
		A = be
		B = ak
		C = j
		D = al
		E = e
		F = aa
		G = am
		H = p
		I = q
		J = bc
		K = aQ
		L = o
		N = bd
		O = c7
		goto a
	}
	bS = fL
	goto bR
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = c8 + bf*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = 95
	c9 = an
	da = c8
	goto L
N:
	bg = aj - 1
	dc = base.B2i32(0 < bg)
	if 0 < bg {
		aj = bg
		c0 = dc
		c1 = ak
		c2 = al
		c3 = am
		c4 = bT
		goto D
	}
	dd = bg
	de = dc
	goto O
Q:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+22)))
	bk = base.B2i32(fR == 0)
	goto R
S:
	if bk != 0 {
		bv = bk
		bw = bU
		bx = bh
		ab = bV
		w = aa
		x = bi
		y = bj
		goto f
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if dg == 0 {
		goto bS
	}
	di = dg - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(di)
	fU = *(*int32)(unsafe.Add(a, uint32(ag+di&255<<2)))
	dj = fU
bT:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if dk != 0 {
		goto bU
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	dl = base.B2i32(fV == 0)
bV:
	bl = dl
	bW = dk
	v = dj
	goto T
bS:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dh = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	dj = dh
	goto bT
bU:
	dl = 0
	goto bV
U:
	if q != 0 {
		dL = bl
		b1 = bW
		br = bh
		bs = aa
		bt = bi
		bu = bj
		goto ar
	}
	bX = 1
	dm = bl + aa + j<<(uint(bX)%32) - bX
	dn = j
	aR = e - bX
	goto V
X:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bm = dr
	aS = base.B2i32(dr < fZ)
	aT = fY
	goto Y
Z:
	ds = f0
	goto aa
ab:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(s == 2) != 0 {
		goto bW
	}
	bY = bm
bX:
	f4 = m.G1
	if f4 == 0 {
		dw = bY
		dx = aS
		goto af
	}
	bn = bY
	goto ac
bW:
	m.StepsLeft = c - 1
	f2 = Fn1851(m, b, 95, aT, ae, v)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		z = ae
		A = ao
		B = bm
		C = j
		D = v
		E = e
		F = aS
		G = aT
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 2
		goto a
	}
	bY = f2
	goto bX
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = dt + bn*20
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap))) = 95
	du = ap
	dv = dt
	goto ae
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bo = dy
	aU = base.B2i32(dy < f7)
	aq = ao + aR
	goto ah
ai:
	dz = f8
	goto aj
ak:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(s == 3) != 0 {
		goto bY
	}
	bZ = bo
bZ:
	gc = m.G1
	if gc == 0 {
		dE = bZ
		b0 = aU
		goto ao
	}
	bp = bZ
	goto al
bY:
	m.StepsLeft = c - 1
	ga = Fn1851(m, b, 186, v, aq, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		z = ae
		A = ao
		B = bo
		C = j
		D = v
		E = e
		F = aU
		G = aq
		H = p
		I = q
		J = aR
		K = t
		L = o
		N = u
		O = 3
		goto a
	}
	bZ = ga
	goto bZ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = dA + bp*20
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ar))) = 186
	dC = ar
	dD = dA
	goto an
ap:
	dF = 1
	dG = ae - dF
	bq = ao - dF
	dH = base.B2i32(0 < bq)
	if 0 < bq {
		ae = dG
		ao = bq
		do = dH
		dp = b0
		dq = aq
		goto W
	}
	dI = dG
	dJ = bq
	dK = dH
	goto aq
as:
	gg = base.B2i32(v == 0)
	if v == 0 {
		bv = gg
		bw = b1
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	gh = base.B2i32(7 < uint32(aV))
	if 7 < uint32(aV) {
		bv = aV
		bw = gh
		bx = br
		ab = v
		w = bs
		x = bt
		y = bu
		goto f
	}
	dM = aV + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dM)
	dN = ag + aV<<2
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = dN
	dP = dM
	goto at
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	gl = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aW = gk + (aK + gl)
	as = dQ
	aX = base.B2i32(dQ < gj)
	goto av
aw:
	dR = gm
	goto ax
ay:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(s == 4) != 0 {
		goto b0
	}
	b2 = aW
b1:
	gr = m.G1
	if gr == 0 {
		dV = b2
		dW = as
		dX = aX
		goto aC
	}
	b3 = b2
	goto az
b0:
	m.StepsLeft = c - 1
	gp = Fn1851(m, b, 166, 0, e, aW)
	a = m.M
	c = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		z = aW
		A = as
		B = aX
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 4
		goto a
	}
	b2 = gp
	goto b1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = dS + as*20
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(aY))) = 166
	dT = aY
	dU = dS
	goto aB
aD:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+83)))
	gv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = gv
	l = dY
	by = base.B2i32(gu == 0)
	goto aE
aF:
	if by != 0 {
		d8 = l
		d9 = by
		goto aY
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	gx = base.B2i32(dZ&16 == 0)
	if dZ&16 == 0 {
		at = f
		au = l
		av = gx
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l)+380))
	if uint32(gy) <= uint32(f) {
		goto b2
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(gz) <= uint32(f) {
		goto b3
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if !(uint32(f) < uint32(gA)) {
		d1 = *(*int32)(unsafe.Add(a, uint32(l)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = d1
		*(*int32)(unsafe.Add(a, uint32(l)+360)) = f
		at = f
		au = l
		av = d1
		goto b
	}
b2:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+552))
	af = base.B2i32(gB == 0)
	goto aG
b3:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	*(*int32)(unsafe.Add(a, uint32(l)+368)) = f
	at = f
	au = l
	av = d0
	goto b
aH:
	d2 = gC
	goto aI
aJ:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(s == 5) != 0 {
		goto b4
	}
b5:
	gF = m.G1
	if gF == 0 {
		at = f
		au = l
		av = af
		goto b
	}
	goto aK
b4:
	m.StepsLeft = c - 1
	Fn1656(m, l, f)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		z = f
		A = l
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 5
		goto a
	}
	goto b5
aL:
	gH = *(*int32)(unsafe.Add(a, _consts[13]))
	bz = base.B2i32(gH == 0)
	goto aM
aN:
	if bz != 0 {
		d7 = bz
		bB = af
		goto aT
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[14]))
	bA = gJ
	goto aO
aP:
	m.StepsLeft = c - 1
	gL = m.T0[bA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		z = f
		A = bA
		B = af
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 6
		goto a
	}
	b4 = gL
	goto aQ
aR:
	gO = 18705640
	d3 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = d3 - b4
	gP = 18705676
	gQ = *(*int32)(unsafe.Add(a, _consts[16]))
	d4 = gQ - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = d4
	d5 = d4
	d6 = d3
	goto aS
aU:
	gS = *(*int32)(unsafe.Add(a, _consts[17]))
	aZ = gS
	goto aV
aW:
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		z = f
		A = aZ
		B = bB
		C = j
		D = ab
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 7
		goto a
	}
	goto aX
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = gX + gY*20
	ea = b5 - 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = f
	eb = b5 - 19
	gZ = 248
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(gZ)
	ec = eb
	ed = b5
	ee = ea
	goto a0
a1:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bC {
		goto b6
	}
b7:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = bC
	a0 = p + 1
	a1 = g2
	a2 = base.B2i32(bC < g3)
	goto a2
b6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(g1+bC*20-18))) = uint16(j)
	goto b7
a3:
	ef = g4
	goto a4
a5:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(s == 8) != 0 {
		goto b8
	}
	b6 = bD
b9:
	g8 = m.G1
	if g8 == 0 {
		ek = b6
		ax = a2
		goto a9
	}
	bE = b6
	goto a6
b8:
	m.StepsLeft = c - 1
	g6 = Fn1851(m, b, 39, a1, a0, 0)
	a = m.M
	c = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		z = bD
		A = a0
		B = a1
		C = j
		D = a2
		E = e
		F = w
		G = x
		H = p
		I = q
		J = y
		K = t
		L = o
		N = u
		O = 8
		goto a
	}
	b6 = g6
	goto b9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = eg + bE*20
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = eh
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aw))) = 39
	ei = aw
	ej = eg
	goto a8
ba:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+83)))
	if el == 0 {
		goto ca
	}
	b7 = 18706056
	az = el
cb:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = ay
	if o == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = base.B2i32(j <= eo)
	if j <= eo {
		aB = ep
		aC = ay
		aD = az
		aE = j
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	eq = ep
	er = ay
	es = az
	goto bb
ca:
	em = p * 20
	hc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b7 = em + hc
	az = em
	goto cb
cc:
	hd = base.B2i32(e == 0)
	if e == 0 {
		aB = b7
		aC = ay
		aD = az
		aE = hd
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	he = base.B2i32(7 < uint32(aA))
	if 7 < uint32(aA) {
		aB = aA
		aC = ay
		aD = az
		aE = he
		P = ax
		Q = e
		R = w
		S = x
		T = p
		U = q
		V = y
		W = t
		X = o
		Y = u
		goto c
	}
	hf = aA + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hf)
	en = ag + aA<<2
	*(*int32)(unsafe.Add(a, uint32(en))) = e
	aB = aA
	aC = ay
	aD = az
	aE = en
	P = ax
	Q = e
	R = w
	S = x
	T = p
	U = q
	V = y
	W = t
	X = o
	Y = u
	goto c
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if ah != 0 {
		goto cd
	}
	et = 0
ce:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aF = eu
	a3 = aK + hh + hi
	ac = et
	a4 = base.B2i32(eu < hk)
	goto bd
cd:
	hj = *(*int32)(unsafe.Add(a, uint32(ah)))
	et = hj
	goto ce
be:
	ev = hl
	goto bf
bg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(s == 9) != 0 {
		goto cf
	}
	b8 = a4
cg:
	hp = m.G1
	if hp == 0 {
		eB = aF
		eC = b8
		goto bk
	}
	ew = b8
	goto bh
cf:
	m.StepsLeft = c - 1
	hn = Fn1851(m, b, 169, a3, ac, 0)
	a = m.M
	c = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		z = aF
		A = a3
		B = ac
		C = a4
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 9
		goto a
	}
	b8 = hn
	goto cg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = ex + aF*20
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = ey
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aG))) = 169
	ez = aG
	eA = ex
	goto bj
bl:
	eD = *(*int32)(unsafe.Add(a, uint32(b)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+83)))
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = ht
	k = eD
	b9 = base.B2i32(hs == 0)
	goto bm
bn:
	if b9 != 0 {
		eI = k
		goto bG
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hv&16 == 0 {
		aH = k
		goto d
	}
	hw = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(hw) <= uint32(n) {
		goto ch
	}
	hx = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(hx) <= uint32(n) {
		goto ci
	}
	hz = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if !(uint32(n) < uint32(hz)) {
		hA = *(*int32)(unsafe.Add(a, uint32(k)+360))
		*(*int32)(unsafe.Add(a, uint32(n))) = hA
		*(*int32)(unsafe.Add(a, uint32(k)+360)) = n
		aH = k
		goto d
	}
ch:
	hB = *(*int32)(unsafe.Add(a, uint32(k)+552))
	bF = base.B2i32(hB == 0)
	goto bo
ci:
	hy = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = n
	aH = k
	goto d
bp:
	eE = hC
	goto bq
br:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(s == 10) != 0 {
		goto cj
	}
ck:
	hF = m.G1
	if hF == 0 {
		aH = k
		goto d
	}
	goto bs
cj:
	m.StepsLeft = c - 1
	Fn1656(m, k, n)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		z = n
		A = k
		B = ac
		C = bF
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 10
		goto a
	}
	goto ck
bt:
	hH = *(*int32)(unsafe.Add(a, _consts[13]))
	bG = base.B2i32(hH == 0)
	goto bu
bv:
	if bG != 0 {
		bI = k
		eH = bG
		goto bB
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[14]))
	bH = hJ
	goto bw
bx:
	m.StepsLeft = c - 1
	hL = m.T0[bH].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		z = n
		A = k
		B = ac
		C = bH
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 11
		goto a
	}
	ca = hL
	goto by
bz:
	hO = 18705640
	hP = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = hP - ca
	hQ = 18705676
	hR = *(*int32)(unsafe.Add(a, _consts[16]))
	eF = hR - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = eF
	eG = eF
	goto bA
bC:
	hT = *(*int32)(unsafe.Add(a, _consts[17]))
	cb = hT
	goto bD
bE:
	m.StepsLeft = c - 1
	m.T0[cb].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		z = n
		A = bI
		B = ac
		C = cb
		D = P
		E = Q
		F = R
		G = S
		H = T
		I = U
		J = V
		K = W
		L = X
		N = Y
		O = 12
		goto a
	}
	goto bF
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = hY + hZ*20
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = n
	h0 = 248
	*(*uint8)(unsafe.Add(a, uint32(cc-19))) = uint8(h0)
	eJ = cc
	goto bI
bJ:
	cd = aK + 1
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	h2 = base.B2i32(cd < eK)
	if cd < eK {
		cB = n
		cC = aH
		bJ = ac
		cD = h2
		r = r + 24
		aI = P
		bK = Q
		bL = R
		aJ = S
		bM = T
		aK = cd
		cE = ah
		a5 = U
		aL = V
		aM = W
		bN = X
		aN = Y
		goto n
	}
	goto e
	goto e
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, gn, gp, gq, gr, gs, x, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, aj, cs, ct, a0, cu, dX, dY, dZ, d0, C, d1 int32
	var aa, D, E, gH, gI, gJ, gK, gL, gM, gN, e, gO, gP, d2, d3, d4 int32
	var gQ, b, cv, gR, d5, gS, gT, gU, d6, cw, gV, gW, d7, cx, d8, cy int32
	var cz, d9, gX, a1, gY, gZ, ea, eb, V, d, f, a2, ak, ab, y, as int32
	var at, g0, ec, ed, g1, g2, g3, g4, g5, a3, g6, g7, g8, g9, cA, cB int32
	var a4, ee, ha, hb, hc, hd, he, hf, hg, ef, hh, hi, cC, cD, hj, eg int32
	var hk, hl, hm, hn, ho, hp, hq, hr, a5, hs, ht, hu, hv, hw, a6, hx int32
	var cE, hy, hz, hA, eh, hB, a7, ei, ej, hC, au, a8, cF, av, aw, hD int32
	var ax, hE, hF, hG, hH, hI, hJ, a9, hK, hL, hM, ac, cG, ba, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, ek, hW, hX, ay, hY, el, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, bb, h8, h9, ia, em, ib, ic, cH, id, ie int32
	var cI, ig, en, eo, ep, eq, bc, ih, ii, az, bd, ij, er, ik, il, im int32
	var in, io, be, ip, iq, ir, is, cJ, cK, bf, es, it, iu, iv, iw, ix int32
	var iy, iz, et, iA, iB, cL, cM, iC, eu, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, bg, iL, iM, iN, iO, iP, ev, ew, cN, ex, iQ, ey, ez, iR, cO int32
	var aA, u, aB, t, A, iS, aC, iT, eA, iU, iV, iW, iX, iY, bh, iZ int32
	var i0, i1, ad, cP, bi, i2, i3, i4, i5, i6, i7, i8, i9, ja, eB, jb int32
	var jc, aD, jd, eC, je, jf, jg, jh, ji, jj, jk, jl, jm, bj, jn, jo int32
	var jp, jq, jr, cQ, js, eD, eE, jt, eF, eG, eH, cR, ju, bk, jv, jw int32
	var eI, jx, jy, jz, cS, eJ, bl, aE, aF, jA, eK, jB, jC, jD, jE, jF int32
	var bm, jG, jH, jI, jJ, cT, cU, bn, eL, jK, jL, jM, jN, jO, jP, jQ int32
	var eM, jR, jS, cV, cW, jT, eN, jU, jV, jW, jX, jY, jZ, j0, j1, bo int32
	var j2, j3, j4, j5, j6, j7, eO, eP, al, eQ, am, eR, eS, eT, j8, j9 int32
	var eU, ka, kb, kc, cX, eV, eW, kd, bp, cY, aG, an, ke, aH, kf, kg int32
	var kh, ki, kj, kk, bq, kl, km, kn, ae, cZ, br, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, eX, kx, ky, aI, kz, eY, kA, kB, kC, kD, kE, kF int32
	var kG, kH, kI, bs, kJ, kK, kL, kM, kN, c0, kO, kP, c1, kQ, eZ, e0 int32
	var e1, e2, bt, kR, e3, bu, aJ, kS, e4, kT, kU, kV, kW, kX, bv, kY int32
	var kZ, k0, k1, c2, c3, bw, e5, k2, k3, k4, k5, k6, k7, k8, e6, k9 int32
	var la, c4, c5, lb, e7, lc, ld, le, lf, lg, lh, li, lj, bx, lk, ll int32
	var lm, ln, lo, e8, by, e9, fa, fb, fc, c6, c7, c8, W, X, Y, lp int32
	var fd, c9, bz, ao, lq, lr, bA, bB, ls, lt, lu, lv, fe, ff, da, db int32
	var bC, lw, bD, lx, ly, bE, bF, lz, lA, fg, fh, lB, fi, fj, lC, dc int32
	var ap, aq, lD, aK, lE, lF, lG, lH, lI, lJ, bG, lK, lL, lM, af, dd int32
	var bH, lN, lO, lP, lQ, lR, lS, lT, lU, lV, fk, lW, lX, aL, lY, fl int32
	var lZ, l5, l6, l7, l8, l9, ma, mb, mc, bI, md, me, mf, mg, mh, de int32
	var mi, mj, fm, mk, F, fn, bJ, aM, P, Q, R, S, T, ml, bK, mm int32
	var mn, bL, ag, mo, fo, mp, mq, mr, ms, mt, bM, mu, mv, mw, mx, df int32
	var dg, bN, fp, my, mz, mA, mB, mC, mD, mE, fq, mF, mG, dh, di, mH int32
	var fr, mI, mJ, mK, mL, mM, mN, mO, mP, bO, mQ, mR, mS, mT, mU, bP int32
	var bQ, mV, bR, mW, aN, aO, mX, fs, mY, mZ, m0, m1, m2, bS, m3, m4 int32
	var m5, m6, dj, dk, bT, ft, m7, m8, m9, na, nb, nc, nd, fu, ne, nf int32
	var dl, dm, ng, fv, nh, ni, nj, nk, nl, nm, nn, no, bU, np, nq, nr int32
	var ns, nt, dn, fw, nu, fx, fy, fz, fA, do, dp, ar, nv, aP, aQ, nw int32
	var fB, nx, ny, nz, nA, nB, bV, nC, nD, nE, nF, dq, dr, bW, fC, nG int32
	var nH, nI, nJ, nK, nL, nM, fD, nN, nO, ds, dt, nP, fE, nQ, nR, nS int32
	var nT, nU, nV, nW, nX, bX, nY, nZ, n0, n1, n2, aR, bY, aS, bZ, n3 int32
	var n4, fF, fG, n5, du, aT, b0, n6, aU, n7, n8, n9, oa, ob, oc, b1 int32
	var od, oe, of, ah, dv, b2, og, oh, oi, oj, ok, ol, om, on, oo, fH int32
	var op, oq, aV, or, fI, os, ot, ou, ov, ow, ox, oy, oz, oA, b3, oB int32
	var oC, oD, oE, oF, dw, oG, fJ, b4, fK, fL, fM, fN, oH, oI, fO, oJ int32
	var fP, b5, b6, b7, dx, oK, fQ, oL, oM, oN, oO, oP, b8, oQ, oR, oS int32
	var oT, dy, dz, b9, fR, oU, oV, oW, oX, oY, oZ, o0, fS, o1, o2, dA int32
	var dB, o3, fT, o4, o5, o6, o7, o8, o9, pa, pb, ca, pc, pd, pe, pf int32
	var ai, G, H, v, I, J, K, L, N, pg, ph, cb, pi, cc, pj, dC int32
	var pk, pl, pm, pn, po, cd, pp, pq, pr, ps, dD, dE, ce, fU, pt, pu int32
	var pv, pw, px, py, pz, fV, pA, pB, dF, dG, pC, fW, pD, pE, pF, pG int32
	var pH, pI, pJ, pK, cf, pL, pM, pN, pO, fX, pP, fY, w, cg, pQ, U int32
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, ch, p3, p4, ci int32
	var p5, p6, p7, dH, p8, p9, qa, qb, qc, fZ, f0, f1, dI, qd, qe, cj int32
	var qf, qg, aW, aX, aY, qh, qi, f2, ck, dJ, qj, qk, dK, f3, ql, qm int32
	var f4, cl, qn, dL, qo, qp, qq, qr, qs, cm, qt, qu, qv, B, f5, f6 int32
	var qw, qx, qy, qz, qA, qB, qC, cn, qD, f7, aZ, co, qE, f8, qF, f9 int32
	var qG, qH, dM, qI, dN, qJ, qK, ga, qL, gb, Z, qM, qN, qO, gc, qP int32
	var qQ, qR, qS, qT, gd, ge, qU, qV, qW, dO, dP, qX, qY, qZ, q0, q1 int32
	var q2, cp, q3, q4, q5, dQ, q6, dR, q7, cq, q8, q9, gf, gg, ra, rb int32
	var g, h, i, j, k, l, n, o, p, q, r, s, rc, rd, re, rf int32
	var rg, rh, z, ri, rj, rk int32
	var rl, gh, dS, rm, gi, dT, rn, gj, dU, ro, gk, dV, rp, gl, dW, rq int64
	var rr, rs, rt, gm, ru, cr int64
	_, _ = p9, qb
	O = 0
	gn = m.G1
	if gn == 2 {
		goto D
	}
	aj = l0
	cs = l1
	ct = l2
	a0 = l3
	cu = l4
	dX = O
	dY = O
	dZ = O
	d0 = O
	C = O
	d1 = O
	aa = O
	D = O
	E = O
E:
	gH = m.G1
	if gH == 2 {
		goto F
	}
	e = O
G:
	gO = m.G1
	if gO == 0 {
		goto H
	}
	b = dX
	cv = dY
I:
	gR = m.G1
	if gR == 0 {
		goto J
	}
	V = aj
	d = cs
	f = ct
	a2 = a0
	ak = cu
	ab = cv
	y = dZ
	as = d0
	at = d1
K:
	g0 = m.G1
	ec = 0
	if base.B2i32(g0 == ec)|base.B2i32(e == ec) != 0 {
		goto L
	}
M:
	hw = m.G1
	if hw != 0 {
		goto N
	}
	a6 = V & 1280
O:
	hx = m.G1
	if hx == 0 {
		goto P
	}
	au = V
	a8 = a6
	cF = ak
	av = ab
	aw = as
Q:
	hD = m.G1
	if hD == 0 {
		goto R
	}
	ax = cF
S:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
U:
	ic = m.G1
	if ic == 0 {
		eq = ax
		bc = av
		goto V
	}
	cH = ax
W:
	id = m.G1
	if id == 0 {
		goto X
	}
	eo = cH
	ep = av
Y:
	eq = eo
	bc = ep
V:
	ih = m.G1
	if ih == 0 {
		goto Z
	}
	az = a8
	bd = eq
aa:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 2) != 0 {
		goto ab
	}
ac:
	iP = m.G1
	if iP == 0 {
		goto ad
	}
	cO = au
	aA = az
	u = bd
	aB = bc
	t = aw
	A = aa
ae:
	iS = m.G1
	if iS == 0 {
		goto af
	}
	aC = cO
ag:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
ai:
	jr = m.G1
	if jr == 0 {
		eH = aC
		cR = aA
		goto aj
	}
	cQ = aC
ak:
	js = m.G1
	if js == 0 {
		goto al
	}
	eF = cQ
	eG = aA
am:
	eH = eF
	cR = eG
aj:
	ju = m.G1
	if ju != 0 {
		goto an
	}
	bk = base.B2i32(t == 0)
ao:
	jv = m.G1
	if jv == 0 {
		goto ap
	}
	bl = bk
	aE = cR
	aF = aB
aq:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 4) != 0 {
		goto ar
	}
as:
	j6 = m.G1
	if j6 == 0 {
		goto at
	}
	eO = bl
	eP = aF
au:
	al = eO
	eQ = aE
	am = eP
	eR = C
	eS = D
	eT = E
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = m.G1
	if j8 == 0 {
		goto aw
	}
	bp = eQ
	cY = eR
	aG = eS
	an = eT
ax:
	ke = m.G1
	if ke == 0 {
		goto ay
	}
	aH = cY
az:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 5) != 0 {
		goto aA
	}
aB:
	kN = m.G1
	if kN == 0 {
		e2 = aH
		bt = aG
		goto aC
	}
	c0 = aH
aD:
	kO = m.G1
	if kO == 0 {
		goto aE
	}
	e0 = c0
	e1 = aG
aF:
	e2 = e0
	bt = e1
aC:
	kR = m.G1
	if kR == 0 {
		goto aG
	}
	bu = bp
	aJ = e2
aH:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 6) != 0 {
		goto aI
	}
aJ:
	lo = m.G1
	if lo == 0 {
		goto aK
	}
	fa = al
	fb = bu
	fc = am
aL:
	c6 = fa
	c7 = fb
	c8 = fc
	W = aJ
	X = bt
	Y = an
i:
	lp = m.G1
	if lp == 0 {
		goto aM
	}
	c9 = c6
	bz = c7
	ao = c8
aN:
	lq = m.G1
	if lq == 0 {
		goto aO
	}
	bA = c9
	bB = bz
aP:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(e == 7) != 0 {
		goto aQ
	}
aR:
	lu = m.G1
	if lu == 0 {
		goto aS
	}
	fe = bA
	ff = ao
aT:
	da = fe
	db = bB
	bC = ff
aU:
	lw = m.G1
	if lw != 0 {
		goto aV
	}
	bD = base.B2i32(da&16 == 0)
aW:
	lx = m.G1
	if lx == 0 {
		goto aX
	}
	bE = bD
	bF = db
aY:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(e == 8) != 0 {
		goto aZ
	}
a0:
	fg = bE
	fh = bF
a1:
	lB = m.G1
	if lB == 0 {
		goto a2
	}
	dc = fg
	ap = fh
	aq = bC
a3:
	lD = m.G1
	if lD == 0 {
		goto a4
	}
	aK = dc
a5:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(e == 9) != 0 {
		goto a6
	}
a7:
	mh = m.G1
	if mh == 0 {
		ai = aK
		G = ap
		H = u
		v = aq
		I = t
		J = W
		K = A
		L = X
		N = Y
		goto b
	}
	de = aK
a8:
	mi = m.G1
	if mi == 0 {
		goto a9
	}
	F = de
	fn = ap
	bJ = u
	aM = aq
	P = t
	Q = W
	R = A
	S = X
	T = Y
ba:
	ml = m.G1
	if ml != 0 {
		goto bb
	}
	bK = base.B2i32(F&256 == 0)
bc:
	mm = m.G1
	if mm == 0 {
		goto bd
	}
	bL = bK
	ag = bJ
be:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(e == 10) != 0 {
		goto bf
	}
bg:
	mU = m.G1
	if mU == 0 {
		goto bh
	}
	bP = bL
	bQ = aM
bi:
	mV = m.G1
	if mV == 0 {
		goto bj
	}
	bR = bP
bk:
	mW = m.G1
	if mW == 0 {
		goto bl
	}
	aN = F
	aO = bR
bm:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 11) != 0 {
		goto bn
	}
bo:
	nt = m.G1
	if nt == 0 {
		goto bp
	}
	dn = aN
	fw = aO
bq:
	nu = m.G1
	if nu == 0 {
		goto br
	}
	fz = dn
	fA = bQ
bs:
	do = fz
	dp = fw
	ar = fA
j:
	nv = m.G1
	if nv == 0 {
		goto bt
	}
	aP = do
	aQ = dp
bu:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(e == 12) != 0 {
		goto bv
	}
bw:
	n2 = m.G1
	if n2 == 0 {
		ai = aP
		G = aQ
		H = ag
		v = ar
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	aR = aP
	bY = aQ
	aS = ag
	bZ = ar
k:
	n3 = m.G1
	if n3 == 0 {
		goto bx
	}
	du = aR
	aT = bY
	b0 = bZ
by:
	n6 = m.G1
	if n6 == 0 {
		goto bz
	}
	aU = du
bA:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(e == 13) != 0 {
		goto bB
	}
bC:
	oF = m.G1
	if oF == 0 {
		fM = aU
		fN = aT
		goto bD
	}
	dw = aU
bE:
	oG = m.G1
	if oG == 0 {
		goto bF
	}
	fK = dw
	fL = aT
bG:
	fM = fK
	fN = fL
bD:
	oH = m.G1
	if oH == 0 {
		goto bH
	}
	b5 = fM
	b6 = fN
	b7 = aS
	dx = b0
bI:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(e == 14) != 0 {
		goto bJ
	}
bK:
	ai = b5
	G = b6
	H = b7
	v = dx
	I = P
	J = Q
	K = R
	L = S
	N = T
b:
	pg = m.G1
	if pg == 0 {
		goto bL
	}
	cb = ai
bM:
	pi = m.G1
	if pi == 0 {
		goto bN
	}
	cc = cb
bO:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(e == 15) != 0 {
		goto bP
	}
bQ:
	fX = cc
bR:
	pP = m.G1
	if pP == 0 {
		goto bS
	}
	w = fX
	cg = f
bT:
	pQ = m.G1
	if pQ == 0 {
		goto bU
	}
	U = cg
bV:
	pR = m.G1
	if pR == 0 {
		goto bW
	}
bX:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(e == 16) != 0 {
		goto bY
	}
bZ:
	p0 = m.G1
	if p0 == 0 {
		aW = d
		aX = U
		aY = v
		goto c
	}
l:
	p1 = m.G1
	if p1 == 0 {
		goto b0
	}
	ch = d
b1:
	p3 = m.G1
	if p3 == 0 {
		goto b2
	}
	ci = ch
b3:
	p5 = m.G1
	if base.B2i32(p5 == 0)|base.B2i32(e == 17) != 0 {
		goto b4
	}
	dH = v
b5:
	p8 = m.G1
	if p8 == 0 {
		goto b6
	}
	f0 = ci
b7:
	f1 = f0
	dI = dH
b8:
	qd = m.G1
	if qd == 0 {
		goto b9
	}
	cj = f1
ca:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 18) != 0 {
		goto cb
	}
cc:
	aW = cj
	aX = U
	aY = dI
c:
	qh = m.G1
	if qh == 0 {
		goto cd
	}
	ck = w
	dJ = aW
ce:
	qj = m.G1
	if qj == 0 {
		goto cf
	}
	cl = ck
cg:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 19) != 0 {
		goto ch
	}
	dR = cl
ci:
	q7 = m.G1
	if q7 == 0 {
		gg = dR
		goto cj
	}
	cq = dR
d:
	q8 = m.G1
	if q8 == 0 {
		goto ck
	}
	gf = cq
cl:
	gg = gf
cj:
	ra = m.G1
	if ra == 0 {
		goto cm
	}
e:
	rb = m.G1
	if rb == 0 {
		goto cn
	}
co:
	m.StepsLeft = c
	return
D:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 56
	gs = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	gu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(x)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(x)+44))
	gE = *(*int32)(unsafe.Add(a, uint32(x)+48))
	gF = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aj = gt
	cs = gG
	ct = gu
	a0 = gv
	cu = gw
	dX = gx
	dY = gy
	dZ = gz
	d0 = gA
	C = gB
	d1 = gC
	aa = gD
	D = gE
	E = gF
	goto E
a:
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = s
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + 4
	rh = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = r
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 56
	m.StepsLeft = c
	return
F:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	e = gN
	goto G
H:
	gP = m.G0
	d2 = gP - 256
	m.G0 = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	if d3 != 0 {
		goto cp
	}
	d4 = aj
cq:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+241)))
	b = d2
	cv = base.B2i32(gQ != 2)
	goto I
cp:
	d4 = d3
	goto cq
J:
	if cv != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(d5)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+83)))
	if gT == 0 {
		goto cr
	}
	d6 = 18706056
cs:
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if gV != 0 {
		goto e
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+68)))
	d7 = 48
	cx = ct + gW*d7 + 8
	d8 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	d9 = cz & d7
	if d9 != 0 {
		a1 = d8
		goto m
	}
	if cz&1024 == 0 {
		goto ct
	}
cu:
	a1 = base.B2i32(cu&3 != 0)
m:
	gY = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+15)))
	if a1 != 0 {
		goto cv
	}
	ea = 16923857
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if gZ&4 != 0 {
		goto cx
	}
	eb = 17012021
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	V = cz
	d = cw
	f = cx
	a2 = b + 232
	ak = b + 112
	ab = a1
	y = cy
	as = d9
	at = d6
	goto K
cr:
	gU = *(*int32)(unsafe.Add(a, uint32(d5)+104))
	d6 = gU + cs*20
	goto cs
ct:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+24)))
	if gX != 0 {
		a1 = d8
		goto m
	}
	goto cu
cv:
	ea = 16926035
	goto cw
cx:
	eb = 16917017
	goto cy
L:
	ed = 0
	g1 = m.G1
	if g1 == 2 {
		goto cz
	}
	cA = a2
	cB = 16811594
	a4 = ak
	ee = ed
cA:
	ha = m.G1
	if ha == 2 {
		goto cB
	}
	ef = ed
cC:
	hh = m.G1
	if hh == 0 {
		goto cD
	}
	cD = ee
cE:
	hj = m.G1
	eg = 0
	if base.B2i32(hj == eg)|base.B2i32(ef == eg) != 0 {
		goto cF
	}
cG:
	hl = m.G1
	if hl == 0 {
		goto cH
	}
n:
	hv = m.G1
	if hv == 1 {
		g = V
		h = d
		i = f
		j = a2
		k = ak
		l = ab
		n = as
		o = C
		p = aa
		q = D
		r = E
		s = 0
		goto a
	}
	goto M
cz:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 16
	g5 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g7 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cA = g6
	cB = g7
	a4 = g8
	ee = g9
	goto cA
cI:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cA
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cD
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 16
	goto n
cB:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	ef = hg
	goto cC
cD:
	hi = m.G0
	cC = hi - 16
	m.G0 = cC
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = a4
	cD = cC
	goto cE
cF:
	m.StepsLeft = c - 1
	Fn1666(m, cA, cB, a4)
	a = m.M
	c = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cI
	}
	goto cG
cH:
	m.G0 = cD + 16
	goto n
N:
	a6 = a2
	goto O
P:
	if a6 != 0 {
		F = V
		fn = a6
		bJ = ak
		aM = ab
		P = as
		Q = C
		R = aa
		S = D
		T = E
		goto ba
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+28)))
	if hz&128 != 0 {
		goto cJ
	}
cK:
	if V&131072 != 0 {
		a7 = 16913698
		goto f
	}
	if V&16384 != 0 {
		a7 = 16913731
		goto f
	}
	if V&67108928 != 0 {
		goto cL
	}
	eh = 16814756
cM:
	a7 = eh
f:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ej = ei + 7
	hC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	au = a7
	a8 = cE
	cF = ej
	av = ei
	aw = base.B2i32(uint32(ej) < uint32(hC))
	goto Q
cN:
	hB = base.B2i32(ab == 0)
	if ab == 0 {
		ai = hB
		G = cE
		H = ak
		v = ab
		I = as
		J = C
		K = aa
		L = D
		N = E
		goto b
	}
	a7 = 16913249
	goto f
cJ:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+55)))
	if hA&3 == 2 {
		goto cN
	}
	goto cK
cL:
	eh = 16814747
	goto cM
R:
	if aw != 0 {
		cH = cF
		goto W
	}
	ax = b + 232
	goto S
T:
	hF = m.G1
	if hF == 2 {
		goto cO
	}
	ac = ax
	cG = 16986766
	ba = 7
	gh = 0
cP:
	hN = m.G1
	if hN != 0 {
		goto cQ
	}
	dS = base.I64_extend_i32_s(ba)
cR:
	hO = m.G1
	hP = m.G1
	if hP == 2 {
		goto cS
	}
	ek = 0
cT:
	if base.B2i32(hO == 0)|base.B2i32(ek == 0) != 0 {
		goto cU
	}
	ay = ba
cV:
	hY = m.G1
	el = 0
	if base.B2i32(hY == el)&base.B2i32(el < ay) != 0 {
		goto cW
	}
o:
	em = 1
	ib = m.G1
	if ib == em {
		g = au
		h = d
		i = f
		j = a8
		k = ax
		l = av
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = em
		goto a
	}
	goto U
cO:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 20
	hJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	rl = *(*int64)(unsafe.Add(a, uint32(a9)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ac = hK
	cG = hM
	ba = hL
	gh = rl
	goto cP
cX:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(bb)+12)) = dS
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 20
	goto o
cQ:
	dS = gh
	goto cR
cS:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	ek = hV
	goto cT
cU:
	m.StepsLeft = c - 1
	hW = Fn1671(m, ac, dS)
	a = m.M
	c = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cX
	}
	ay = hW
	goto cV
cW:
	if ay != 0 {
		goto cY
	}
cZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ay + h1
	goto o
cY:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	base.MemoryCopy(m, hZ+h0, cG, ay)
	goto cZ
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH
	ie = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cI = av + ie
	ig = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(cI)+3)) = ig
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(cI))) = en
	eo = en
	ep = cI
	goto Y
Z:
	ii = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii
	az = b + 232
	bd = b + 32
	goto aa
ab:
	er = 0
	ik = m.G1
	if ik == 2 {
		goto c0
	}
	cJ = az
	cK = au
	bf = bd
	es = er
c1:
	it = m.G1
	if it == 2 {
		goto c2
	}
	et = er
c3:
	iA = m.G1
	if iA == 0 {
		goto c4
	}
	cM = es
c5:
	iC = m.G1
	eu = 0
	if base.B2i32(iC == eu)|base.B2i32(et == eu) != 0 {
		goto c6
	}
c7:
	iE = m.G1
	if iE == 0 {
		goto c8
	}
p:
	iO = m.G1
	if iO == 1 {
		g = au
		h = d
		i = f
		j = az
		k = bd
		l = bc
		n = aw
		o = C
		p = aa
		q = D
		r = E
		s = 2
		goto a
	}
	goto ac
c0:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 16
	io = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	iq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(be)+8))
	is = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cJ = ip
	cK = iq
	bf = ir
	es = is
	goto c1
c9:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cM
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 16
	goto p
c2:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	et = iz
	goto c3
c4:
	iB = m.G0
	cL = iB - 16
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bf
	cM = cL
	goto c5
c6:
	m.StepsLeft = c - 1
	Fn1666(m, cJ, cK, bf)
	a = m.M
	c = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto c9
	}
	goto c7
c8:
	m.G0 = cM + 16
	goto p
ad:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(y)+46)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	if cN == 0 {
		goto da
	}
db:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ez = ey + 2
	iR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cO = ey
	aA = base.B2i32(uint32(ez) < uint32(iR))
	u = ew
	aB = ez
	t = cN
	A = ev
	goto ae
da:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	iQ = base.B2i32(ex&48 == 0)
	if ex&48 == 0 {
		ai = iQ
		G = az
		H = ew
		v = bc
		I = cN
		J = C
		K = ev
		L = D
		N = E
		goto b
	}
	goto db
af:
	if aA != 0 {
		cQ = cO
		goto ak
	}
	aC = b + 232
	goto ag
ah:
	eA = 2
	iU = m.G1
	if iU == eA {
		goto dc
	}
	ad = aC
	cP = 16975098
	bi = eA
	gi = 0
dd:
	i2 = m.G1
	if i2 != 0 {
		goto de
	}
	dT = base.I64_extend_i32_s(bi)
df:
	i3 = m.G1
	i4 = m.G1
	if i4 == 2 {
		goto dg
	}
	eB = 0
dh:
	if base.B2i32(i3 == 0)|base.B2i32(eB == 0) != 0 {
		goto di
	}
	aD = bi
dj:
	jd = m.G1
	eC = 0
	if base.B2i32(jd == eC)&base.B2i32(eC < aD) != 0 {
		goto dk
	}
q:
	jq = m.G1
	if jq == 1 {
		g = aC
		h = d
		i = f
		j = aA
		k = u
		l = aB
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 3
		goto a
	}
	goto ai
dc:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 20
	iY = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	i0 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bh)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ad = iZ
	cP = i1
	bi = i0
	gi = rm
	goto dd
dl:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = 0
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(bj)+12)) = dT
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 20
	goto q
de:
	dT = gi
	goto df
dg:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	eB = ja
	goto dh
di:
	m.StepsLeft = c - 1
	jb = Fn1671(m, ad, dT)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto dl
	}
	aD = jb
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	jg = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aD + jg
	goto q
dm:
	je = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	base.MemoryCopy(m, je+jf, cP, aD)
	goto dn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aB
	eD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eE = eD + cQ
	jt = 10272
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(jt)
	eF = eE
	eG = eD
	goto am
an:
	bk = eH
	goto ao
ap:
	if bk != 0 {
		c6 = bk
		c7 = cR
		c8 = aB
		W = C
		X = D
		Y = E
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	switch eI - 65534 {
	case 0:
		cS = 16939316
		goto r
	case 1:
		goto do
	default:
	}
	jx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(jy+base.I32_extend16_s(eI)*12)))
	cS = jz
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS
	if A != 0 {
		goto dp
	}
	eJ = 16938854
dq:
	bl = b + 232
	aE = eJ
	aF = b + 16
	goto aq
do:
	cS = 16894174
	goto r
dp:
	eJ = 16960735
	goto dq
ar:
	eK = 0
	jB = m.G1
	if jB == 2 {
		goto dr
	}
	cT = bl
	cU = aE
	bn = aF
	eL = eK
ds:
	jK = m.G1
	if jK == 2 {
		goto dt
	}
	eM = eK
du:
	jR = m.G1
	if jR == 0 {
		goto dv
	}
	cW = eL
dw:
	jT = m.G1
	eN = 0
	if base.B2i32(jT == eN)|base.B2i32(eM == eN) != 0 {
		goto dx
	}
dy:
	jV = m.G1
	if jV == 0 {
		goto dz
	}
s:
	j5 = m.G1
	if j5 == 1 {
		g = bl
		h = d
		i = f
		j = aE
		k = u
		l = aF
		n = t
		o = C
		p = A
		q = D
		r = E
		s = 4
		goto a
	}
	goto as
dr:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 16
	jF = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(bm)))
	jH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cT = jG
	cU = jH
	bn = jI
	eL = jJ
	goto ds
dA:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cW
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 16
	goto s
dt:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eM = jQ
	goto du
dv:
	jS = m.G0
	cV = jS - 16
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = bn
	cW = cV
	goto dw
dx:
	m.StepsLeft = c - 1
	Fn1666(m, cT, cU, bn)
	a = m.M
	c = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto dA
	}
	goto dy
dz:
	m.G0 = cW + 16
	goto s
at:
	j7 = base.B2i32(t == 1)
	if t == 1 {
		c6 = j7
		c7 = aE
		c8 = aF
		W = C
		X = D
		Y = E
		goto i
	}
	eO = 2
	eP = 1
	goto au
aw:
	j9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(j9+al))))
	switch eU - 65534 {
	case 0:
		cX = 16939316
		goto t
	case 1:
		goto dB
	default:
	}
	ka = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+base.I32_extend16_s(eU)*12)))
	cX = kc
t:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eW = eV + 5
	kd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	bp = cX
	cY = eV
	aG = eW
	an = base.B2i32(uint32(eW) < uint32(kd))
	goto ax
dB:
	cX = 16894174
	goto t
ay:
	if an != 0 {
		c0 = cY
		goto aD
	}
	aH = b + 232
	goto az
aA:
	kg = m.G1
	if kg == 2 {
		goto dC
	}
	ae = aH
	cZ = 16986810
	br = 5
	gj = 0
dD:
	ko = m.G1
	if ko != 0 {
		goto dE
	}
	dU = base.I64_extend_i32_s(br)
dF:
	kp = m.G1
	kq = m.G1
	if kq == 2 {
		goto dG
	}
	eX = 0
dH:
	if base.B2i32(kp == 0)|base.B2i32(eX == 0) != 0 {
		goto dI
	}
	aI = br
dJ:
	kz = m.G1
	eY = 0
	if base.B2i32(kz == eY)&base.B2i32(eY < aI) != 0 {
		goto dK
	}
u:
	kM = m.G1
	if kM == 1 {
		g = al
		h = d
		i = f
		j = bp
		k = u
		l = am
		n = t
		o = aH
		p = A
		q = aG
		r = an
		s = 5
		goto a
	}
	goto aB
dC:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(bq)))
	km = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	rn = *(*int64)(unsafe.Add(a, uint32(bq)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = kl
	cZ = kn
	br = km
	gj = rn
	goto dD
dL:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = 0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ae
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(bs)+12)) = dU
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 20
	goto u
dE:
	dU = gj
	goto dF
dG:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eX = kw
	goto dH
dI:
	m.StepsLeft = c - 1
	kx = Fn1671(m, ae, dU)
	a = m.M
	c = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		goto dL
	}
	aI = kx
	goto dJ
dK:
	if aI != 0 {
		goto dM
	}
dN:
	kC = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aI + kC
	goto u
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	base.MemoryCopy(m, kA+kB, cZ, aI)
	goto dN
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aG
	kP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c1 = kP + c0
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(c1)+4)) = uint8(kQ)
	eZ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ
	e0 = c1
	e1 = eZ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if uint32(am) < uint32(A) {
		goto dO
	}
	e3 = 16938854
dP:
	bu = b + 232
	aJ = e3
	goto aH
dO:
	e3 = 16960735
	goto dP
aI:
	e4 = 0
	kT = m.G1
	if kT == 2 {
		goto dQ
	}
	c2 = bu
	c3 = aJ
	bw = b
	e5 = e4
dR:
	k2 = m.G1
	if k2 == 2 {
		goto dS
	}
	e6 = e4
dT:
	k9 = m.G1
	if k9 == 0 {
		goto dU
	}
	c5 = e5
dV:
	lb = m.G1
	e7 = 0
	if base.B2i32(lb == e7)|base.B2i32(e6 == e7) != 0 {
		goto dW
	}
dX:
	ld = m.G1
	if ld == 0 {
		goto dY
	}
v:
	ln = m.G1
	if ln == 1 {
		g = al
		h = d
		i = f
		j = bu
		k = u
		l = am
		n = t
		o = aJ
		p = A
		q = bt
		r = an
		s = 6
		goto a
	}
	goto aJ
dQ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 16
	kX = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(bv)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c2 = kY
	c3 = kZ
	bw = k0
	e5 = k1
	goto dR
dZ:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = c5
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	goto v
dS:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	e6 = k8
	goto dT
dU:
	la = m.G0
	c4 = la - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = bw
	c5 = c4
	goto dV
dW:
	m.StepsLeft = c - 1
	Fn1666(m, c2, c3, bw)
	a = m.M
	c = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dZ
	}
	goto dX
dY:
	m.G0 = c5 + 16
	goto v
aK:
	e8 = al + 2
	by = am + 1
	e9 = base.B2i32(t != by)
	if t != by {
		al = e8
		eQ = e9
		am = by
		eR = aJ
		eS = bt
		eT = an
		goto av
	}
	fa = e8
	fb = e9
	fc = by
	goto aL
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+40))
	c9 = fd
	bz = base.B2i32(fd&32 == 0)
	ao = t
	goto aN
aO:
	if bz != 0 {
		da = c9
		db = bz
		bC = ao
		goto aU
	}
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(y)+26)))
	bA = b + 232
	bB = lr
	goto aP
aQ:
	m.StepsLeft = c - 1
	Fn2577(m, bA, u, bB, ao, ao, 16940310)
	a = m.M
	c = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		g = bA
		h = d
		i = f
		j = bB
		k = u
		l = ao
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 7
		goto a
	}
	goto aR
aS:
	lv = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fe = lv
	ff = 1
	goto aT
aV:
	bD = da
	goto aW
aX:
	if bD != 0 {
		fg = bD
		fh = db
		goto a1
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	bE = b + 232
	bF = ly
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn2577(m, bE, u, bF, t, bC, 16941292)
	a = m.M
	c = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = bE
		h = d
		i = f
		j = bF
		k = u
		l = bC
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 8
		goto a
	}
	goto a0
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fj = fi + 1
	lC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dc = fi
	ap = base.B2i32(uint32(fj) < uint32(lC))
	aq = fj
	goto a3
a4:
	if ap != 0 {
		de = dc
		goto a8
	}
	aK = b + 232
	goto a5
a6:
	lF = m.G1
	if lF == 2 {
		goto d0
	}
	af = aK
	dd = 16975013
	bH = 1
	gk = 0
d1:
	lN = m.G1
	if lN != 0 {
		goto d2
	}
	dV = base.I64_extend_i32_s(bH)
d3:
	lO = m.G1
	lP = m.G1
	if lP == 2 {
		goto d4
	}
	fk = 0
d5:
	if base.B2i32(lO == 0)|base.B2i32(fk == 0) != 0 {
		goto d6
	}
	aL = bH
d7:
	lY = m.G1
	fl = 0
	if base.B2i32(lY == fl)&base.B2i32(fl < aL) != 0 {
		goto d8
	}
w:
	mg = m.G1
	if mg == 1 {
		g = aK
		h = d
		i = f
		j = ap
		k = u
		l = aq
		n = t
		o = W
		p = A
		q = X
		r = Y
		s = 9
		goto a
	}
	goto a7
d0:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 20
	lJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, uint32(bG)))
	lL = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ro = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	af = lK
	dd = lM
	bH = lL
	gk = ro
	goto d1
d9:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = dV
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 20
	goto w
d2:
	dV = gk
	goto d3
d4:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	fk = lV
	goto d5
d6:
	m.StepsLeft = c - 1
	lW = Fn1671(m, af, dV)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		goto d9
	}
	aL = lW
	goto d7
d8:
	if aL != 0 {
		goto ea
	}
eb:
	l6 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = aL + l6
	goto w
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	base.MemoryCopy(m, lZ+l5, dd, aL)
	goto eb
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	mj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fm = mj + de
	mk = 41
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(mk)
	ai = fm
	G = ap
	H = u
	v = aq
	I = t
	J = W
	K = A
	L = X
	N = Y
	goto b
bb:
	bK = fn
	goto bc
bd:
	if bK != 0 {
		aR = F
		bY = bK
		aS = bJ
		bZ = aM
		goto k
	}
	mn = base.B2i32(F&15 == 0)
	if F&15 == 0 {
		aR = F
		bY = mn
		aS = bJ
		bZ = aM
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16894174
	bL = b + 232
	ag = b + 96
	goto be
bf:
	fo = 0
	mp = m.G1
	if mp == 2 {
		goto ec
	}
	df = bL
	dg = 16812116
	bN = ag
	fp = fo
ed:
	my = m.G1
	if my == 2 {
		goto ee
	}
	fq = fo
ef:
	mF = m.G1
	if mF == 0 {
		goto eg
	}
	di = fp
eh:
	mH = m.G1
	fr = 0
	if base.B2i32(mH == fr)|base.B2i32(fq == fr) != 0 {
		goto ei
	}
ej:
	mJ = m.G1
	if mJ == 0 {
		goto ek
	}
x:
	mT = m.G1
	if mT == 1 {
		g = F
		h = d
		i = f
		j = bL
		k = ag
		l = aM
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 10
		goto a
	}
	goto bg
ec:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 16
	mt = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(bM)))
	mv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	df = mu
	dg = mv
	bN = mw
	fp = mx
	goto ed
el:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = 0
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	mP = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = df
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = di
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 16
	goto x
ee:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	fq = mE
	goto ef
eg:
	mG = m.G0
	dh = mG - 16
	m.G0 = dh
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = bN
	di = dh
	goto eh
ei:
	m.StepsLeft = c - 1
	Fn1666(m, df, dg, bN)
	a = m.M
	c = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		goto el
	}
	goto ej
ek:
	m.G0 = di + 16
	goto x
bh:
	bP = F & 5
	bQ = 61
	goto bi
bj:
	if bP != 0 {
		do = F
		dp = bP
		ar = bQ
		goto j
	}
	bR = base.B2i32(P != 48)
	goto bk
bl:
	if bR != 0 {
		dn = F
		fw = bR
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16894174
	aN = b + 232
	aO = b + 80
	goto bm
bn:
	fs = 0
	mY = m.G1
	if mY == 2 {
		goto em
	}
	dj = aN
	dk = 16814870
	bT = aO
	ft = fs
en:
	m7 = m.G1
	if m7 == 2 {
		goto eo
	}
	fu = fs
ep:
	ne = m.G1
	if ne == 0 {
		goto eq
	}
	dm = ft
er:
	ng = m.G1
	fv = 0
	if base.B2i32(ng == fv)|base.B2i32(fu == fv) != 0 {
		goto es
	}
et:
	ni = m.G1
	if ni == 0 {
		goto eu
	}
y:
	ns = m.G1
	if ns == 1 {
		g = aN
		h = d
		i = f
		j = aO
		k = ag
		l = bQ
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 11
		goto a
	}
	goto bo
em:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 16
	m2 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	dj = m3
	dk = m4
	bT = m5
	ft = m6
	goto en
ev:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = 0
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dj
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dm
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	goto y
eo:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fu = nd
	goto ep
eq:
	nf = m.G0
	dl = nf - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = bT
	dm = dl
	goto er
es:
	m.StepsLeft = c - 1
	Fn1666(m, dj, dk, bT)
	a = m.M
	c = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		goto ev
	}
	goto et
eu:
	m.G0 = dm + 16
	goto y
bp:
	do = aN
	dp = aO
	ar = 60
	goto j
br:
	fx = dn & 32
	if fx != 0 {
		goto ew
	}
	fy = 60
ex:
	fz = fx
	fA = fy
	goto bs
ew:
	fy = 62
	goto ex
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aP = b + 232
	aQ = b - -64
	goto bu
bv:
	fB = 0
	nx = m.G1
	if nx == 2 {
		goto ey
	}
	dq = aP
	dr = 16969615
	bW = aQ
	fC = fB
ez:
	nG = m.G1
	if nG == 2 {
		goto eA
	}
	fD = fB
eB:
	nN = m.G1
	if nN == 0 {
		goto eC
	}
	dt = fC
eD:
	nP = m.G1
	fE = 0
	if base.B2i32(nP == fE)|base.B2i32(fD == fE) != 0 {
		goto eE
	}
eF:
	nR = m.G1
	if nR == 0 {
		goto eG
	}
z:
	n1 = m.G1
	if n1 == 1 {
		g = aP
		h = d
		i = f
		j = aQ
		k = ag
		l = ar
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 12
		goto a
	}
	goto bw
ey:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bV)))
	nD = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	dq = nC
	dr = nD
	bW = nE
	fC = nF
	goto ez
eH:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = 0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dq
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dt
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 16
	goto z
eA:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	fD = nM
	goto eB
eC:
	nO = m.G0
	ds = nO - 16
	m.G0 = ds
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = bW
	dt = ds
	goto eD
eE:
	m.StepsLeft = c - 1
	Fn1666(m, dq, dr, bW)
	a = m.M
	c = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		goto eH
	}
	goto eF
eG:
	m.G0 = dt + 16
	goto z
bx:
	n4 = base.B2i32(aR&1024 == 0)
	if aR&1024 == 0 {
		ai = n4
		G = bY
		H = aS
		v = bZ
		I = P
		J = Q
		K = R
		L = S
		N = T
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fG = fF + 21
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	du = fF
	aT = base.B2i32(uint32(fG) < uint32(n5))
	b0 = fG
	goto by
bz:
	if aT != 0 {
		dw = du
		goto bE
	}
	aU = b + 232
	goto bA
bB:
	n8 = m.G1
	if n8 == 2 {
		goto eI
	}
	ah = aU
	dv = 16986395
	b2 = 21
	gl = 0
eJ:
	og = m.G1
	if og != 0 {
		goto eK
	}
	dW = base.I64_extend_i32_s(b2)
eL:
	oh = m.G1
	oi = m.G1
	if oi == 2 {
		goto eM
	}
	fH = 0
eN:
	if base.B2i32(oh == 0)|base.B2i32(fH == 0) != 0 {
		goto eO
	}
	aV = b2
eP:
	or = m.G1
	fI = 0
	if base.B2i32(or == fI)&base.B2i32(fI < aV) != 0 {
		goto eQ
	}
A:
	oE = m.G1
	if oE == 1 {
		g = aU
		h = d
		i = f
		j = aT
		k = aS
		l = b0
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 13
		goto a
	}
	goto bC
eI:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 20
	oc = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(b1)))
	oe = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	rp = *(*int64)(unsafe.Add(a, uint32(b1)+12))
	of = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ah = od
	dv = of
	b2 = oe
	gl = rp
	goto eJ
eR:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = 0
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(b3)+12)) = dW
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 20
	goto A
eK:
	dW = gl
	goto eL
eM:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 4
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	fH = oo
	goto eN
eO:
	m.StepsLeft = c - 1
	op = Fn1671(m, ah, dW)
	a = m.M
	c = m.StepsLeft
	oq = m.G1
	if oq == 1 {
		goto eR
	}
	aV = op
	goto eP
eQ:
	if aV != 0 {
		goto eS
	}
eT:
	ou = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aV + ou
	goto A
eS:
	os = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	base.MemoryCopy(m, os+ot, dv, aV)
	goto eT
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b4 = fJ + dw
	rq = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b4)+13)) = rq
	rr = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = rr
	rs = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b4))) = rs
	fK = b4
	fL = fJ
	goto bG
bH:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+24))
	oJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fO
	if oI&4 != 0 {
		goto eU
	}
	fP = 16811734
eV:
	b5 = fP
	b6 = b + 232
	b7 = b + 48
	dx = fO
	goto bI
eU:
	fP = 16811645
	goto eV
bJ:
	fQ = 0
	oL = m.G1
	if oL == 2 {
		goto eW
	}
	dy = b6
	dz = b5
	b9 = b7
	fR = fQ
eX:
	oU = m.G1
	if oU == 2 {
		goto eY
	}
	fS = fQ
eZ:
	o1 = m.G1
	if o1 == 0 {
		goto e0
	}
	dB = fR
e1:
	o3 = m.G1
	fT = 0
	if base.B2i32(o3 == fT)|base.B2i32(fS == fT) != 0 {
		goto e2
	}
e3:
	o5 = m.G1
	if o5 == 0 {
		goto e4
	}
B:
	pf = m.G1
	if pf == 1 {
		g = b5
		h = d
		i = f
		j = b6
		k = b7
		l = dx
		n = P
		o = Q
		p = R
		q = S
		r = T
		s = 14
		goto a
	}
	goto bK
eW:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 16
	oP = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oP)))
	oQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	oR = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	dy = oQ
	dz = oR
	b9 = oS
	fR = oT
	goto eX
e5:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dy
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = dB
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 16
	goto B
eY:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	fS = o0
	goto eZ
e0:
	o2 = m.G0
	dA = o2 - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = b9
	dB = dA
	goto e1
e2:
	m.StepsLeft = c - 1
	Fn1666(m, dy, dz, b9)
	a = m.M
	c = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		goto e5
	}
	goto e3
e4:
	m.G0 = dB + 16
	goto B
bL:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cb = base.B2i32(ph&8 == 0)
	goto bM
bN:
	if cb != 0 {
		fX = cb
		goto bR
	}
	cc = b + 232
	goto bO
bP:
	dC = 0
	pk = m.G1
	if pk == 2 {
		goto e6
	}
	dD = cc
	dE = 16923219
	ce = dC
	fU = dC
e7:
	pt = m.G1
	if pt == 2 {
		goto e8
	}
	fV = dC
e9:
	pA = m.G1
	if pA == 0 {
		goto fa
	}
	dG = fU
fb:
	pC = m.G1
	fW = 0
	if base.B2i32(pC == fW)|base.B2i32(fV == fW) != 0 {
		goto fc
	}
fd:
	pE = m.G1
	if pE == 0 {
		goto fe
	}
C:
	pO = m.G1
	if pO == 1 {
		g = cc
		h = d
		i = f
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 15
		goto a
	}
	goto bQ
e6:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 16
	po = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = *(*int32)(unsafe.Add(a, uint32(cd)))
	pq = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dD = pp
	dE = pq
	ce = pr
	fU = ps
	goto e7
ff:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = 0
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = dD
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dG
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 16
	goto C
e8:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	fV = pz
	goto e9
fa:
	pB = m.G0
	dF = pB - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ce
	dG = dF
	goto fb
fc:
	m.StepsLeft = c - 1
	Fn1666(m, dD, dE, ce)
	a = m.M
	c = m.StepsLeft
	pD = m.G1
	if pD == 1 {
		goto ff
	}
	goto fd
fe:
	m.G0 = dG + 16
	goto C
bS:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+16))
	w = fY
	cg = base.B2i32(fY == 0)
	goto bT
bU:
	if cg != 0 {
		aW = d
		aX = cg
		aY = v
		goto c
	}
	U = base.B2i32(d == 0)
	goto bV
bW:
	if U != 0 {
		goto l
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(pS) <= uint32(w) {
		goto fg
	}
	pT = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(pT) <= uint32(w) {
		goto fh
	}
	pV = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(w) < uint32(pV)) {
		pW = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(w))) = pW
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = w
		aW = d
		aX = U
		aY = v
		goto c
	}
fg:
	pX = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if pX == 0 {
		goto l
	}
	goto bX
fh:
	pU = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(w))) = pU
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = w
	aW = d
	aX = U
	aY = v
	goto c
bY:
	m.StepsLeft = c - 1
	Fn1656(m, d, w)
	a = m.M
	c = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		g = w
		h = d
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 16
		goto a
	}
	goto bZ
b0:
	p2 = *(*int32)(unsafe.Add(a, _consts[13]))
	ch = base.B2i32(p2 == 0)
	goto b1
b2:
	if ch != 0 {
		f1 = ch
		dI = v
		goto b8
	}
	p4 = *(*int32)(unsafe.Add(a, _consts[14]))
	ci = p4
	goto b3
b4:
	m.StepsLeft = c - 1
	p6 = m.T0[ci].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	c = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		g = w
		h = ci
		i = U
		j = G
		k = H
		l = v
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 17
		goto a
	}
	dH = p6
	goto b5
b6:
	p9 = 18705640
	qa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = qa - dH
	qb = 18705676
	qc = *(*int32)(unsafe.Add(a, _consts[16]))
	fZ = qc - 1
	*(*int32)(unsafe.Add(a, _consts[16])) = fZ
	f0 = fZ
	goto b7
b9:
	qe = *(*int32)(unsafe.Add(a, _consts[17]))
	cj = qe
	goto ca
cb:
	m.StepsLeft = c - 1
	m.T0[cj].(func(*base.Module, int32))(m, w)
	a = m.M
	c = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		g = w
		h = cj
		i = U
		j = G
		k = H
		l = dI
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 18
		goto a
	}
	goto cc
cd:
	qi = 249
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(qi)
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ck = f2
	dJ = base.B2i32(f2 == 0)
	goto ce
cf:
	if dJ != 0 {
		cq = ck
		goto d
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(qk+ck))) = uint8(dK)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ql = base.B2i32(f3 == dK)
	if f3 == dK {
		cq = ql
		goto d
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+253)))
	f4 = qm & 4
	if f4 != 0 {
		cq = f4
		goto d
	}
	cl = b + 232
	goto cg
ch:
	dL = 0
	qo = m.G1
	if qo == 2 {
		goto fi
	}
	B = cl
	f5 = dL
	f6 = dL
	gm = 0
fj:
	qw = m.G1
	if qw == 2 {
		goto fk
	}
	cn = dL
fl:
	qD = m.G1
	if qD == 0 {
		goto fm
	}
	aZ = f5
	co = f6
	cr = gm
fn:
	qE = m.G1
	if co != 0 {
		goto fo
	}
	f8 = 1
fp:
	if f8 != 0 {
		goto fq
	}
	dN = aZ
fr:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(cn == 1) != 0 {
		goto fs
	}
	gb = dN
ft:
	Z = gb
fu:
	qM = m.G1
	qN = m.G1
	if qN != 0 {
		goto fv
	}
	if Z != 0 {
		goto fw
	}
	qS = 7
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gd = base.B2i32(qT == 0)
fx:
	if gd != 0 {
		goto fy
	}
	ge = 1
fz:
	if ge != 0 {
		goto fA
	}
fB:
	qW = m.G1
	if qW == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q6 = m.G1
	if q6 == 1 {
		g = cl
		h = dJ
		i = aX
		j = G
		k = H
		l = aY
		n = I
		o = J
		p = K
		q = L
		r = N
		s = 19
		goto a
	}
	dR = dQ
	goto ci
fi:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 20
	qs = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(cm)))
	qu = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(cm)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	B = qt
	f5 = qv
	f6 = qu
	gm = rt
	goto fj
h:
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = dP
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 4
	q2 = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = B
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(cp)+12)) = cr
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 20
	dQ = 0
	goto g
fk:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	cn = qC
	goto fl
fm:
	f7 = *(*int32)(unsafe.Add(a, uint32(B)))
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	aZ = f7
	co = base.B2i32(f7 == 0)
	cr = ru + 1
	goto fn
fo:
	f8 = qE
	goto fp
fq:
	qF = m.G1
	f9 = 0
	if base.B2i32(qF == f9)|base.B2i32(cn == f9) != 0 {
		goto fD
	}
	dM = aZ
fE:
	qI = m.G1
	if qI == 0 {
		Z = dM
		goto fu
	}
	dN = dM
	goto fr
fD:
	m.StepsLeft = c - 1
	qG = Fn1677(m, aZ, cr)
	a = m.M
	c = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		dO = aZ
		dP = 0
		goto h
	}
	dM = qG
	goto fE
fs:
	m.StepsLeft = c - 1
	qK = Fn1662(m, cr)
	a = m.M
	c = m.StepsLeft
	ga = 1
	qL = m.G1
	if qL == ga {
		dO = dN
		dP = ga
		goto h
	}
	gb = qK
	goto ft
fv:
	gd = co
	goto fx
fw:
	qO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gc = qO + 1
	if gc != 0 {
		goto fF
	}
fG:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+21)))
	qR = qQ | 4
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(qR)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
fF:
	qP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryCopy(m, Z, qP, gc)
	goto fG
fy:
	ge = qM
	goto fz
fA:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(cn == 2) != 0 {
		goto fH
	}
fI:
	goto fB
fH:
	m.StepsLeft = c - 1
	Fn1673(m, B)
	a = m.M
	c = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		dO = Z
		dP = 2
		goto h
	}
	goto fI
fC:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	dQ = Z
	goto g
ck:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gf = q9
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = gg
	goto e
cn:
	m.G0 = b + 256
	goto co
}
func Fn2722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, fo, fp, fq, fr, fs, O, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, aj, D, ae, da, aw, db, dc, ak, T, P, fD, fE, fF, fG, fH int32
	var fI, fJ, h, fK, dd, bR, af, bS, fL, a6, bT, fM, de, fN, df, bU int32
	var bV, fO, dg, fP, fQ, dh, bW, bX, bY, fR, di, dj, fS, fT, dk, dl int32
	var dm, E, fU, a7, fV, dn, al, bZ, b0, fW, do, fX, fY, dp, aM, dq int32
	var fZ, dr, ds, b1, b2, b3, b4, f0, f1, f2, f3, f4, f5, dt, f6, f7 int32
	var a8, a9, f8, f9, ga, gb, gc, gd, ge, gf, du, gg, gh, dv, gi, gj int32
	var gk, gl, gm, gn, gp, gq, dw, gr, gs, gt, b5, dx, gu, dy, aN, aO int32
	var F, gv, am, gw, ba, gx, bb, dz, dA, b6, ax, gy, b7, Q, b8, b9 int32
	var ca, gz, gA, dB, cb, bc, dC, gB, gC, cc, cd, dD, gD, gE, dE, ce int32
	var dF, dG, dH, bd, gF, ah, be, dI, dJ, dK, dL, bf, dM, dN, dO, dP int32
	var dQ, dR, cf, dS, cg, ch, ci, ai, gG, gH, cj, gI, dT, dU, dV, dW int32
	var dX, dY, dZ, U, V, W, X, Y, Z, aa, gJ, d0, d1, d2, gK, d3 int32
	var e, i, g, k, j, J, d4, bg, an, d, gL, gM, aP, d5, gN, gO int32
	var gP, ck, gQ, bh, gR, gS, bi, gT, gU, bj, gV, gW, gX, ay, gY, gZ int32
	var g0, bk, bl, g1, g2, g3, A, g4, d6, g5, bm, cl, g6, g7, g8, cm int32
	var g9, ha, hb, cn, hc, hd, he, co, hf, cp, cq, hg, d7, d8, cr, cs int32
	var hh, hi, bn, hj, hk, hl, d9, ea, B, ao, hm, ct, hn, cu, eb, cv int32
	var bo, ho, hp, hq, cw, hr, ap, cx, c, az, hs, ht, aQ, ec, hu, hv int32
	var hw, bp, hx, hy, hz, cy, bq, hA, aR, hB, hC, hD, hE, hF, aA, hG int32
	var hH, hI, hJ, hK, R, cz, ed, ee, ef, hL, hM, hN, hO, hP, hQ, hR int32
	var eg, hS, hT, cA, cB, hU, eh, hV, hW, hX, cC, hY, hZ, cD, cE, cF int32
	var br, h0, ei, h1, h2, bs, h3, h4, ej, bt, h5, h6, h7, h8, h9, ia int32
	var ib, aB, ic, id, ie, cG, ig, bu, ih, f, cH, ii, ek, el, aC, cI int32
	var ij, ik, il, em, cJ, im, en, in, io, eo, ip, iq, ep, aD, bv, ir int32
	var cK, is, eq, it, iu, aS, er, iv, es, cL, cM, cN, iw, ix, iy, iz int32
	var iA, iB, et, iC, iD, bw, bx, iE, iF, iG, iH, iI, iJ, iK, iL, eu int32
	var iM, iN, ev, iO, iP, iQ, iR, iS, iT, iU, iV, ew, iW, iX, iY, cO int32
	var iZ, ex, by, aE, i0, ey, ez, cP, bz, i1, cQ, eA, eB, bA, aT, i2 int32
	var eC, cR, i3, i4, i5, cS, i6, bB, i7, eD, eE, i8, cT, i9, ja, jb int32
	var ac, jc, eF, cU, aq, jd, eG, je, jf, aU, jg, eH, jh, ji, jj, bC int32
	var jk, jl, bD, jm, jn, jo, jp, aV, jq, cV, eI, jr, eJ, eK, js, eL int32
	var jt, ju, cW, eM, cX, aW, jv, jw, jx, jy, jz, cY, jA, eN, aF, cZ int32
	var aX, aY, jB, eO, eP, jC, bE, jD, jE, jF, jG, bF, jH, eQ, jI, jJ int32
	var eR, jK, bG, bH, bI, bJ, bK, jL, jM, jN, eS, c0, ar, as, ad, bL int32
	var jO, jP, eT, c1, jQ, jR, jS, G, K, H, I, L, jT, jU, jV, jW int32
	var jX, eU, jY, jZ, j0, j1, j2, eV, j3, j4, aG, c2, j5, j6, j7, j8 int32
	var j9, ka, kb, c3, kc, kd, eW, ke, aZ, eX, eY, kf, eZ, kg, kh, ki int32
	var kj, kk, c4, kl, e0, km, ab, c5, kn, ko, kp, kq, e1, kr, e2, c6 int32
	var ks, e3, kt, ku, e4, e5, a0, kv, e6, e7, e8, e9, kw, kx, ky, kz int32
	var kA, kB, fa, kC, kD, kE, kF, c7, kG, fb, aH, kH, l, n, o, p int32
	var q, r, s, t, u, v, w, kI, kJ, kK, kL, kM, kN, S, kO, kP int32
	var kQ int32
	var fc, kR, kS, fd, bM, fe, at, x, aI, c8, ff, aJ, fg, bN, aK, au int64
	var c9, bO, av, fh, a1, C, kT, fi, fj, fk, bP, kU, a2, aL, fl, kV int64
	var fm, fn, a3, a4, a5, bQ, N, y, z int64
	_, _ = ha, hd
	ag = 0
	fc = 0
	fo = m.G1
	if fo == 2 {
		goto w
	}
	aj = l0
	D = l1
	ae = l2
	da = ag
	aw = ag
	db = ag
	dc = ag
	ak = ag
	T = ag
	P = ag
	fd = fc
	bM = fc
x:
	fD = m.G1
	if fD == 2 {
		goto y
	}
	h = ag
z:
	fK = m.G1
	if fK == 0 {
		goto A
	}
	bR = da
	af = db
	bS = dc
	at = fd
B:
	fL = m.G1
	if fL == 0 {
		goto C
	}
	a6 = bR
	bT = bS
D:
	fM = m.G1
	if fM == 0 {
		goto E
	}
	bU = a6
	bV = bT
F:
	fO = m.G1
	if fO == 0 {
		goto G
	}
	bX = bU
	bY = bV
H:
	fR = m.G1
	di = 0
	if base.B2i32(fR == di)|base.B2i32(h == di) != 0 {
		goto I
	}
	dk = aw
J:
	dl = bX
	dm = bY
	E = dk
K:
	fU = m.G1
	if fU == 0 {
		goto L
	}
	al = dl
	bZ = af
	b0 = dm
M:
	fW = m.G1
	if fW == 0 {
		goto N
	}
	b2 = al
	b3 = bZ
	b4 = ak
O:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	dy = b4
Q:
	aN = b2
	aO = b3
	F = dy
f:
	gv = m.G1
	if gv == 0 {
		goto R
	}
	dT = aN
	dU = E
	dV = aO
	dW = b0
	dX = F
	dY = T
	dZ = P
S:
	U = dT
	V = dU
	W = dV
	X = dW
	Y = dX
	Z = dY
	aa = dZ
b:
	gJ = m.G1
	if gJ == 0 {
		goto T
	}
	d3 = ae
	e = W
	i = Y
	g = Z
	k = aa
	x = bM
U:
	j = aj
	J = D
	d4 = d3
	bg = U
	an = V
	d = X
	aI = at
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto W
	}
	aP = base.B2i32(e == 0)
X:
	if aP != 0 {
		goto Y
	}
	d5 = 1
Z:
	if d5 != 0 {
		goto aa
	}
	bh = bg
ab:
	gR = m.G1
	if gR == 0 {
		goto ac
	}
	bi = aP
ad:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	bj = bi
af:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 3) != 0 {
		goto ag
	}
	ay = bh
ah:
	gY = m.G1
	if gY == 0 {
		goto ai
	}
	bk = bj
	bl = an
	aK = aI
aj:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	A = ay
al:
	g4 = m.G1
	if g4 == 0 {
		goto am
	}
	bm = bk
	cl = bl
an:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(h == 5) != 0 {
		goto ao
	}
	cm = bm
ap:
	g9 = m.G1
	if g9 == 0 {
		goto aq
	}
	d8 = cm
	cr = A
	cs = cl
	c9 = aK
ar:
	hh = m.G1
	if hh == 0 {
		goto as
	}
	bn = d8
at:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	d9 = cr
av:
	ea = bn
	B = d9
	ao = cs
	bO = c9
aw:
	hm = m.G1
	if hm == 0 {
		goto ax
	}
	cv = J
	bo = ea
	a1 = bO
ay:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 7) != 0 {
		goto az
	}
	cw = cv
aA:
	hr = m.G1
	if hr == 0 {
		c0 = j
		ar = cw
		as = bo
		ad = B
		bL = ao
		bQ = a1
		goto aB
	}
	ap = cw
	cx = bo
	c = B
	az = ao
	C = a1
n:
	hs = m.G1
	ht = m.G1
	if ht != 0 {
		goto aC
	}
	aQ = base.B2i32(x == 0)
aD:
	if aQ != 0 {
		goto aE
	}
	ec = 1
aF:
	if ec == 0 {
		f = ap
		cH = aQ
		goto o
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(h == 8) != 0 {
		goto aG
	}
	bp = aQ
aH:
	hx = m.G1
	if hx == 0 {
		goto aI
	}
	cy = ap
	bq = bp
aJ:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
	bu = cy
aL:
	ih = m.G1
	if ih == 0 {
		goto aM
	}
	f = bu
	cH = bq
o:
	ii = m.G1
	if ii == 0 {
		goto aN
	}
	aC = cH
	cI = az
aO:
	ij = m.G1
	if ij == 0 {
		goto aP
	}
	cJ = cI
aQ:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	eo = cJ
aS:
	ip = m.G1
	if ip == 0 {
		goto aT
	}
	ep = aC
aU:
	aD = ep
	bv = eo
p:
	ir = m.G1
	if ir == 0 {
		goto aV
	}
	cK = bv
aW:
	is = m.G1
	if is == 0 {
		goto aX
	}
	cM = aD
	cN = cK
aY:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 11) != 0 {
		goto aZ
	}
	ex = cM
a0:
	by = cN
	aE = ex
g:
	i0 = m.G1
	if i0 == 0 {
		goto a1
	}
	cP = aE
	bz = by
a2:
	i1 = m.G1
	if i1 == 0 {
		goto a3
	}
	bA = cP
	aT = bz
a4:
	i2 = m.G1
	if i2 == 0 {
		goto a5
	}
	cR = bA
a6:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(h == 12) != 0 {
		goto a7
	}
	cS = cR
a8:
	i6 = m.G1
	if i6 != 0 {
		goto a9
	}
	bB = base.B2i32(cS == 0)
ba:
	i7 = m.G1
	if i7 == 0 {
		goto bb
	}
	cT = j
bc:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
be:
	jb = m.G1
	if jb == 0 {
		c7 = c
		goto q
	}
	ac = cT
bf:
	jc = m.G1
	if jc == 0 {
		goto bg
	}
	cU = bB
	aq = aT
bh:
	jd = m.G1
	if jd == 0 {
		goto bi
	}
	aU = cU
	a2 = C
bj:
	jg = m.G1
	if aU != 0 {
		goto bk
	}
	eH = 1
bl:
	if eH == 0 {
		bD = aU
		goto r
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
	bC = aU
bn:
	jk = m.G1
	if jk == 0 {
		goto bo
	}
	bD = bC
r:
	jm = m.G1
	if jm != 0 {
		goto bp
	}
	aL = a2 + 9
bq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(h == 15) != 0 {
		goto br
	}
	aV = bD
bs:
	jq = m.G1
	if jq == 0 {
		goto bt
	}
	eL = aV
	fl = aL
bu:
	jt = m.G1
	if jt == 0 {
		goto bv
	}
	eM = eL
	fn = fl
bw:
	cX = eM
	aW = aq
	a3 = fn
bx:
	jv = m.G1
	if jv == 0 {
		goto by
	}
bz:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(h == 16) != 0 {
		goto bA
	}
	cY = cX
bB:
	jA = m.G1
	if jA == 0 {
		goto bC
	}
	aF = ac
	cZ = f
	aX = cY
	aY = aW
	a4 = a3
s:
	jB = m.G1
	if jB == 0 {
		goto bD
	}
	bE = cZ
bE:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 17) != 0 {
		goto bF
	}
bG:
	jF = m.G1
	if jF == 0 {
		goto bH
	}
	bF = aF
bI:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 18) != 0 {
		goto bJ
	}
	eR = bF
bK:
	jK = m.G1
	if jK == 0 {
		c7 = c
		goto q
	}
	bG = eR
	bH = bE
	bI = aX
	bJ = c
	bK = aY
	a5 = a4
t:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(h == 19) != 0 {
		goto bL
	}
	eS = bH
bM:
	c0 = bG
	ar = eS
	as = bI
	ad = bJ
	bL = bK
	bQ = a5
aB:
	jO = m.G1
	if jO == 0 {
		goto bN
	}
	c1 = c0
bO:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(h == 20) != 0 {
		goto bP
	}
bQ:
	jS = m.G1
	if jS == 0 {
		goto bR
	}
	G = c1
	K = ar
	H = as
	I = ad
	L = bL
	N = bQ
c:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 21) != 0 {
		goto bS
	}
bT:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 22) != 0 {
		goto bU
	}
bV:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 23) != 0 {
		goto bW
	}
bX:
	c7 = I
q:
	kG = m.G1
	if kG != 0 {
		goto bY
	}
	fb = 0
bZ:
	aH = fb
e:
	kH = m.G1
	if kH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 56
	fs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	fu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+24))
	kR = *(*int64)(unsafe.Add(a, uint32(O)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(O)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(O)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(O)+44))
	kS = *(*int64)(unsafe.Add(a, uint32(O)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aj = ft
	D = fC
	ae = fu
	da = fv
	aw = fw
	db = fx
	dc = fy
	ak = fz
	T = fA
	P = fB
	fd = kR
	bM = kS
	goto x
a:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = w
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(S)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = z
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 56
	m.StepsLeft = b
	return 0
y:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	h = fJ
	goto z
A:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	fe = int64(1) << (uint(base.I64_extend_i32_u(dd)) % 64)
	bR = 0
	af = dd
	bS = base.B2i32(fe&-6148914691236517206 != 0)
	at = fe
	goto B
C:
	if bS != 0 {
		aH = bR
		goto e
	}
	a6 = base.B2i32(3 < uint32(ae))
	bT = 0
	goto D
E:
	if a6 != 0 {
		U = a6
		V = aw
		W = af
		X = bT
		Y = ak
		Z = T
		aa = P
		goto b
	}
	de = 0
	fN = base.B2i32(at&1125899907104772 == 0)
	if at&1125899907104772 == 0 {
		U = fN
		V = aw
		W = af
		X = de
		Y = ak
		Z = T
		aa = P
		goto b
	}
	df = 514
	bU = base.B2i32(af&df != df)
	bV = de
	goto F
G:
	if bU != 0 {
		goto b1
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	fP = base.B2i32(dg != 1)
	if dg == 1 {
		fQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
		dl = fP
		dm = bV
		E = fQ
		goto K
	}
b1:
	dh = 0
	bW = af & 1
	if bW != 0 {
		U = bW
		V = aw
		W = af
		X = dh
		Y = ak
		Z = T
		aa = P
		goto b
	}
	bX = bW
	bY = dh
	goto H
I:
	dj = 1
	m.StepsLeft = b - 1
	fS = Fn1670(m, D, dj)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == dj {
		l = aj
		n = D
		o = ae
		p = bX
		q = aw
		r = af
		s = bY
		t = ak
		u = T
		v = P
		y = at
		z = bM
		w = 0
		goto a
	}
	dk = fS
	goto J
L:
	a7 = 0
	fV = base.B2i32(E == a7)
	if E == a7 {
		U = fV
		V = E
		W = af
		X = a7
		Y = ak
		Z = T
		aa = P
		goto b
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	al = dn
	bZ = base.B2i32(dn&2 == 0)
	b0 = a7
	goto M
N:
	if bZ != 0 {
		goto b2
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	fX = base.B2i32(do != 1)
	if do == 1 {
		fY = *(*int32)(unsafe.Add(a, uint32(D)+12))
		aN = al
		aO = fX
		F = fY
		goto f
	}
b2:
	dp = 0
	aM = base.B2i32(al&16 == dp)
	if aM == dp {
		goto b3
	}
	ds = 0
	b1 = al & 1
	if b1 != 0 {
		aN = b1
		aO = aM
		F = ds
		goto f
	}
	b2 = b1
	b3 = aM
	b4 = ds
	goto O
b3:
	dq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fZ = base.B2i32(al&1024 == 0)
	if al&1024 == 0 {
		aN = fZ
		aO = aM
		F = dq
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = dr
	aO = aM
	F = dq + dr
	goto f
P:
	f1 = m.G1
	if f1 == 2 {
		goto b4
	}
	a8 = D
	a9 = 1
b5:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto b6
	}
	du = 0
b7:
	if base.B2i32(f8 == 0)|base.B2i32(du == 0) != 0 {
		goto b8
	}
	dv = a9
b9:
	gi = m.G1
	if gi == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dx = 1
	gu = m.G1
	if gu == dx {
		l = aj
		n = D
		o = ae
		p = b2
		q = E
		r = b3
		s = b0
		t = b4
		u = T
		v = P
		y = at
		z = bM
		w = dx
		goto a
	}
	dy = b5
	goto Q
b4:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(dt)))
	f7 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	a8 = f6
	a9 = f7
	goto b5
cb:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a8
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = a9
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	b5 = 0
	goto h
b6:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	du = gf
	goto b7
b8:
	m.StepsLeft = b - 1
	gg = Fn1670(m, a8, a9)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto cb
	}
	dv = gg
	goto b9
ca:
	if dv != 0 {
		gj = *(*int32)(unsafe.Add(a, uint32(a8)+12))
		b5 = gj
		goto h
	}
	b5 = 0
	goto h
R:
	am = 0
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(gw)+232))
	gx = base.B2i32(ba == am)
	if ba == am {
		U = ba
		V = E
		W = gx
		X = am
		Y = F
		Z = T
		aa = P
		goto b
	}
	bb = ba
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dA = base.B2i32(dz == -429938)
	if dz == -429938 {
		goto cd
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if b6 != 0 {
		bb = b6
		goto cc
	}
	U = b6
	V = E
	W = dA
	X = am
	Y = F
	Z = T
	aa = P
	goto b
cd:
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gy = base.B2i32(ax == 0)
	if ax == 0 {
		U = gy
		V = E
		W = dA
		X = am
		Y = F
		Z = T
		aa = P
		goto b
	}
	b7 = 0
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if Q <= b7 {
		ah = b7
		be = P
		goto i
	}
	b8 = ax + 8
	b9 = b7
	ca = b8
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ca)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	if gA == E {
		ah = b9
		be = b8
		goto i
	}
	dB = b9 + 1
	if Q != dB {
		b9 = dB
		ca = ca + 4
		goto ce
	}
	cb = 0
	bc = b8
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	gB = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	if gB == F {
		goto cg
	}
ch:
	dH = bc + 4
	bd = cb + 1
	gF = base.B2i32(Q != bd)
	if Q != bd {
		cb = bd
		bc = dH
		goto cf
	}
	U = bd
	V = E
	W = gF
	X = am
	Y = F
	Z = Q
	aa = dH
	goto b
i:
	dI = base.B2i32(ah < Q)
	if dI == 0 {
		goto ci
	}
	dJ = Q - 1
	if dJ <= ah {
		goto cj
	}
	dK = ax + 8
	dL = 2
	bf = dK + ah<<(uint(dL)%32)
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	dN = (Q + (ah ^ -1)) << (uint(dL) % 32)
	dO = 0
	dP = base.B2i32(dN == dO)
	if dP == dO {
		goto ck
	}
	dR = dP
cl:
	*(*int32)(unsafe.Add(a, uint32(dK+Q<<2-4))) = dM
	cf = bf
	dS = dJ
	cg = dR
	ch = dM
cm:
	ci = 0
	ai = *(*int32)(unsafe.Add(a, uint32(ax+dS<<2+8)))
	gG = base.B2i32(ai == ci)
	if ai == ci {
		U = ai
		V = cf
		W = gG
		X = ci
		Y = cg
		Z = Q
		aa = ch
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = gH + cj
	gI = base.B2i32(ae&cj == 0)
	if ae&cj == 0 {
		aH = ai
		goto e
	}
	dT = ai
	dU = cf
	dV = gI
	dW = ai
	dX = cg
	dY = Q
	dZ = ch
	goto S
cg:
	gC = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if F != 0 {
		goto cn
	}
co:
	dG = 0
cp:
	if dG == 0 {
		ah = cb
		be = bc
		goto i
	}
	goto ch
cn:
	cc = gC
	cd = E
	dD = F
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	dE = gD - gE
	if dE != 0 {
		dG = dE
		goto cp
	}
	ce = 1
	dF = dD - ce
	if dF != 0 {
		cc = cc + ce
		cd = cd + ce
		dD = dF
		goto cq
	}
	goto co
ci:
	U = ah
	V = E
	W = dI
	X = am
	Y = F
	Z = Q
	aa = be
	goto b
cj:
	cf = E
	dS = ah
	cg = F
	ch = be
	goto cm
ck:
	dQ = bf + 4
	base.MemoryCopy(m, bf, dQ, dN)
	dR = dQ
	goto cl
T:
	d0 = ae & 2
	if d0 != 0 {
		goto cr
	}
	d1 = aj
cs:
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	gK = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	d3 = d2
	e = gK
	i = d0
	g = ae & 1
	k = d1
	x = at & 281474976776193
	goto U
cr:
	d1 = 0
	goto cs
W:
	aP = d4
	goto X
Y:
	d5 = gL
	goto Z
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 2) != 0 {
		goto ct
	}
	ck = bg
cu:
	gQ = m.G1
	if gQ == 0 {
		ea = aP
		B = ck
		ao = an
		bO = aI
		goto aw
	}
	bh = ck
	goto ab
ct:
	m.StepsLeft = b - 1
	gO = Fn1677(m, e, 60)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		l = j
		n = J
		o = aP
		p = bg
		q = an
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aI
		z = x
		w = 2
		goto a
	}
	ck = gO
	goto cu
ac:
	gS = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = base.B2i32(gS == 0)
	goto ad
ae:
	if bi != 0 {
		d8 = bi
		cr = bh
		cs = an
		c9 = aI
		goto ar
	}
	gU = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = gU
	goto af
ag:
	m.StepsLeft = b - 1
	gW = m.T0[bj].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		l = j
		n = J
		o = bj
		p = bh
		q = an
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aI
		z = x
		w = 3
		goto a
	}
	ay = gW
	goto ah
ai:
	gZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(gZ) <= 59 {
		goto cv
	}
cw:
	c8 = *(*int64)(unsafe.Add(a, _consts[41]))
	if c8 <= 0 {
		bN = c8
		goto j
	}
	ff = base.I64_extend_i32_s(ay)
	aJ = int64(*(*uint32)(unsafe.Add(a, _consts[15])))
	if c8-ff <= aJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	bN = aJ
j:
	g0 = *(*int32)(unsafe.Add(a, _consts[43]))
	bk = 0
	bl = g0
	aK = bN
	goto aj
cv:
	*(*int32)(unsafe.Add(a, _consts[40])) = 60
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	fg = *(*int64)(unsafe.Add(a, _consts[44]))
	if fg == 0 {
		bN = aJ
		goto j
	}
	if aJ < fg-ff {
		bN = aJ
		goto j
	}
	G = j
	K = J
	H = 0
	I = ay
	L = an
	N = aJ
	goto c
ak:
	m.StepsLeft = b - 1
	g2 = m.T0[bl].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		l = j
		n = J
		o = bk
		p = ay
		q = bl
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aK
		z = x
		w = 4
		goto a
	}
	A = g2
	goto al
am:
	d6 = base.B2i32(A == 0)
	if A == 0 {
		G = j
		K = J
		H = bk
		I = A
		L = d6
		N = aK
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = g5
	cl = d6
	goto an
ao:
	m.StepsLeft = b - 1
	g7 = m.T0[bm].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		l = j
		n = J
		o = bm
		p = A
		q = cl
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aK
		z = x
		w = 5
		goto a
	}
	cm = g7
	goto ap
aq:
	ha = 18705640
	hb = *(*int32)(unsafe.Add(a, _consts[15]))
	cn = hb + cm
	*(*int32)(unsafe.Add(a, _consts[15])) = cn
	hc = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(hc) < uint32(cn) {
		goto cy
	}
cz:
	hd = 18705676
	he = *(*int32)(unsafe.Add(a, _consts[16]))
	co = he + 1
	*(*int32)(unsafe.Add(a, _consts[16])) = co
	hf = *(*int32)(unsafe.Add(a, _consts[46]))
	cp = base.B2i32(uint32(co) <= uint32(hf))
	if cp == 0 {
		goto cA
	}
cB:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = au
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(A))) = au
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 1
	hg = base.B2i32(d == cq)
	if d == cq {
		ap = J
		cx = hg
		c = A
		az = cp
		C = aK
		goto n
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = j
	bH = J
	bI = d7
	bJ = A
	bK = cp
	a5 = base.I64_extend_i32_u(d7)
	goto t
cy:
	*(*int32)(unsafe.Add(a, _consts[45])) = cn
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[46])) = co
	goto cB
as:
	hi = *(*int32)(unsafe.Add(a, _consts[43]))
	bn = hi
	goto at
au:
	m.StepsLeft = b - 1
	hk = m.T0[bn].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		l = j
		n = J
		o = bn
		p = cr
		q = cs
		r = e
		s = d
		t = i
		u = g
		v = k
		y = c9
		z = x
		w = 6
		goto a
	}
	d9 = hk
	goto av
ax:
	if B == 0 {
		goto cC
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = av
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = ct
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(B))) = av
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	hn = base.B2i32(d == ct)
	if d == ct {
		ap = J
		cx = hn
		c = B
		az = ao
		C = bO
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = base.I64_extend_i32_u(cu)
	eb = base.B2i32(e == 0)
	if e == 0 {
		bG = j
		bH = eb
		bI = cu
		bJ = B
		bK = ao
		a5 = fh
		goto t
	}
	cv = eb
	bo = cu
	a1 = fh
	goto ay
cC:
	G = j
	K = J
	H = 0
	I = B
	L = ao
	N = bO
	goto c
az:
	m.StepsLeft = b - 1
	hp = Fn1677(m, e, a1)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		l = j
		n = cv
		o = bo
		p = B
		q = ao
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a1
		z = x
		w = 7
		goto a
	}
	cw = hp
	goto aA
aC:
	aQ = cx
	goto aD
aE:
	ec = hs
	goto aF
aG:
	m.StepsLeft = b - 1
	hv = Fn2175(m, ap, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		l = j
		n = ap
		o = aQ
		p = c
		q = az
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 8
		goto a
	}
	bp = hv
	goto aH
aI:
	hy = base.B2i32(bp == 0)
	if bp == 0 {
		f = ap
		cH = hy
		goto o
	}
	hz = base.B2i32(g == 0)
	if g == 0 {
		aH = c
		goto e
	}
	cy = hz
	bq = c
	goto aJ
aK:
	aR = 0
	hB = m.G1
	if hB == 2 {
		goto cD
	}
	R = c
	cz = aR
	ed = aR
	ee = aR
	ef = aR
	fi = 0
cE:
	hL = m.G1
	if hL == 2 {
		goto cF
	}
	eg = aR
cG:
	hS = m.G1
	if hS == 0 {
		goto cH
	}
	cA = ee
	cB = ef
cI:
	hU = m.G1
	if hU == 0 {
		goto cJ
	}
	cD = cz
	cE = ed
	cF = cA
	br = cB
	bP = fi
cK:
	h0 = m.G1
	ei = 0
	if base.B2i32(h0 == ei)|base.B2i32(eg == ei) != 0 {
		goto cL
	}
	bs = cD
cM:
	h3 = m.G1
	if h3 == 0 {
		goto cN
	}
cO:
	bt = br
k:
	h5 = m.G1
	if h5 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ig = m.G1
	if ig == 1 {
		l = j
		n = cy
		o = bq
		p = c
		q = az
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 9
		goto a
	}
	bu = cG
	goto aL
cD:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 28
	hF = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(aA)))
	hH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	kT = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	R = hG
	cz = hH
	ed = hK
	ee = hI
	ef = hJ
	fi = kT
	goto cE
cQ:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = cE
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 28
	cG = 0
	goto l
cF:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	eg = hR
	goto cG
cH:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+35)))
	cA = hT
	cB = 0
	goto cI
cJ:
	if cA != 0 {
		bt = cB
		goto k
	}
	eh = 1
	hV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if hV != 0 {
		bt = eh
		goto k
	}
	hW = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cC = hX + cz
	fj = 100
	hY = base.B2i32(100 < uint32(cC))
	if 100 < uint32(cC) {
		goto cR
	}
	fk = fj
cS:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cD = hY
	cE = hZ
	cF = hW
	br = eh
	bP = fk
	goto cK
cR:
	fk = base.I64_extend_i32_u(cC) + fj
	goto cS
cL:
	m.StepsLeft = b - 1
	h1 = Fn1677(m, cE, bP)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cQ
	}
	bs = h1
	goto cM
cN:
	if bs == 0 {
		goto cT
	}
	*(*uint32)(unsafe.Add(a, uint32(R)+8)) = uint32(bP)
	*(*int32)(unsafe.Add(a, uint32(R))) = bs
	ej = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ej == 0 {
		bt = br
		goto k
	}
	base.MemoryCopy(m, bs, cF, ej)
	goto cO
cT:
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+35)) = uint8(h4)
	cG = 0
	goto l
cP:
	cG = bt
	goto l
aM:
	if bu == 0 {
		G = j
		K = bu
		H = bq
		I = c
		L = az
		N = C
		goto c
	}
	aH = c
	goto e
aN:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	el = 514
	aC = ek
	cI = base.B2i32(ek&el != el)
	goto aO
aP:
	if cI != 0 {
		goto cU
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ik == 1 {
		il = *(*int32)(unsafe.Add(a, uint32(f)+8))
		aD = aC
		bv = il
		goto p
	}
cU:
	em = 0
	if aC&1 != 0 {
		aD = aC
		bv = em
		goto p
	}
	cJ = em
	goto aQ
aR:
	en = 1
	m.StepsLeft = b - 1
	in = Fn1670(m, f, en)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == en {
		l = j
		n = f
		o = aC
		p = c
		q = cJ
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 10
		goto a
	}
	eo = in
	goto aS
aT:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ep = iq
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	cK = base.B2i32(aD&2 == 0)
	goto aW
aX:
	if cK != 0 {
		goto cV
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	it = base.B2i32(eq != 1)
	if eq == 1 {
		iu = *(*int32)(unsafe.Add(a, uint32(f)+12))
		by = it
		aE = iu
		goto g
	}
cV:
	aS = aD & 65535
	if aD&16 != 0 {
		goto cW
	}
	cL = aS & 1
	if cL != 0 {
		cP = cL
		bz = aS
		goto a2
	}
	cM = cL
	cN = aS
	goto aY
cW:
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iv = base.B2i32(aS&1024 == 0)
	if aS&1024 == 0 {
		by = iv
		aE = er
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	by = es
	aE = es + er
	goto g
aZ:
	ix = m.G1
	if ix == 2 {
		goto cX
	}
	bw = f
	bx = 1
cY:
	iE = m.G1
	iF = m.G1
	if iF == 2 {
		goto cZ
	}
	eu = 0
c0:
	if base.B2i32(iE == 0)|base.B2i32(eu == 0) != 0 {
		goto c1
	}
	ev = bx
c2:
	iO = m.G1
	if iO == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iZ = m.G1
	if iZ == 1 {
		l = j
		n = f
		o = cM
		p = c
		q = cN
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 11
		goto a
	}
	ex = cO
	goto a0
cX:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 8
	iB = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(et)))
	iD = *(*int32)(unsafe.Add(a, uint32(et)+4))
	bw = iC
	bx = iD
	goto cY
c4:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bw
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = bx
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	cO = 0
	goto m
cZ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	eu = iL
	goto c0
c1:
	m.StepsLeft = b - 1
	iM = Fn1670(m, bw, bx)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto c4
	}
	ev = iM
	goto c2
c3:
	if ev != 0 {
		iP = *(*int32)(unsafe.Add(a, uint32(bw)+12))
		cO = iP
		goto m
	}
	cO = 0
	goto m
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	ez = base.B2i32(ey == 0)
	if ey == 0 {
		bA = aE
		aT = ez
		goto a4
	}
	G = j
	K = f
	H = c
	I = c
	L = ez
	N = C
	goto c
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	eB = base.B2i32(eA == cQ)
	if eA == cQ {
		aF = j
		cZ = eB
		aX = cP
		aY = bz
		a4 = C
		goto s
	}
	G = j
	K = eB
	H = c
	I = c
	L = bz
	N = C
	goto c
a5:
	eC = base.B2i32(bA == 0)
	if bA == 0 {
		aF = j
		cZ = f
		aX = eC
		aY = aT
		a4 = C
		goto s
	}
	cR = eC
	goto a6
a7:
	m.StepsLeft = b - 1
	i4 = Fn2189(m, c, k)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		l = j
		n = f
		o = cR
		p = c
		q = aT
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 12
		goto a
	}
	cS = i4
	goto a8
a9:
	bB = cS
	goto ba
bb:
	if bB != 0 {
		ac = j
		goto bf
	}
	eD = 0
	eE = base.B2i32(i == eD)
	if eE != eD {
		cT = eE
		goto bc
	}
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(i8)
	m.StepsLeft = b
	return c
bd:
	m.StepsLeft = b - 1
	Fn2215(m, c)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		l = cT
		n = f
		o = bB
		p = c
		q = aT
		r = e
		s = d
		t = i
		u = g
		v = k
		y = C
		z = x
		w = 13
		goto a
	}
	goto be
bg:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	cU = eF
	aq = base.B2i32(eF&18 == 0)
	goto bh
bi:
	if aq != 0 {
		goto u
	}
	if cU&4096 == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	je = base.B2i32(eG == 1139)
	if eG == 1139 {
		eL = je
		fl = C
		goto bu
	}
u:
	kU = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	jf = *(*int32)(unsafe.Add(a, _consts[47]))
	aU = jf
	a2 = kU
	goto bj
bk:
	eH = jg
	goto bl
bm:
	m.StepsLeft = b - 1
	ji = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		l = ac
		n = f
		o = aU
		p = c
		q = aq
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a2
		z = x
		w = 14
		goto a
	}
	bC = ji
	goto bn
bo:
	jl = base.B2i32(bC == 0)
	if bC == 0 {
		bD = jl
		goto r
	}
	G = ac
	K = f
	H = c
	I = c
	L = aq
	N = a2
	goto c
bp:
	aL = a2
	goto bq
br:
	m.StepsLeft = b - 1
	jo = Fn1662(m, aL)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		l = ac
		n = f
		o = bD
		p = c
		q = aq
		r = e
		s = d
		t = i
		u = g
		v = k
		y = aL
		z = x
		w = 15
		goto a
	}
	aV = jo
	goto bs
bt:
	if aV == 0 {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(aV))) = 1
	cV = aV + 8
	eI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eI != 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cV
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eK = eJ + cV
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(js)
	cX = eK
	aW = eJ
	a3 = aL
	goto bx
c5:
	G = ac
	K = f
	H = c
	I = c
	L = aq
	N = aL
	goto c
c6:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, cV, jr, eI)
	goto c7
bv:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = ju - 8
	kV = *(*int64)(unsafe.Add(a, uint32(cW)))
	fm = kV + 1
	*(*int64)(unsafe.Add(a, uint32(cW))) = fm
	eM = cW
	fn = fm
	goto bw
by:
	jw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(jw)
	goto bz
bA:
	m.StepsLeft = b - 1
	jy = Fn2213(m, ac, c)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		l = ac
		n = f
		o = cX
		p = c
		q = aW
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a3
		z = x
		w = 16
		goto a
	}
	cY = jy
	goto bB
bC:
	eN = base.B2i32(cY != 7)
	if eN == 0 {
		goto c8
	}
	if g != 0 {
		j = ac
		J = f
		d4 = eN
		bg = c
		an = aW
		d = c
		aI = a3
		goto V
	}
	aH = c
	goto e
c8:
	G = ac
	K = f
	H = c
	I = c
	L = aW
	N = a3
	goto c
bD:
	eO = 0
	eP = base.B2i32(i == eO)
	if eP != eO {
		bE = eP
		goto bE
	}
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(jC)
	m.StepsLeft = b
	return c
bF:
	m.StepsLeft = b - 1
	Fn2215(m, c)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		l = aF
		n = bE
		o = aX
		p = c
		q = aY
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a4
		z = x
		w = 17
		goto a
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = 1
	jG = *(*int32)(unsafe.Add(a, uint32(aF)))
	bF = jG
	goto bI
bJ:
	eQ = 1
	m.StepsLeft = b - 1
	jI = Fn1722(m, bF, 16922704, -1, eQ, -1)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == eQ {
		l = bF
		n = bE
		o = aX
		p = c
		q = aY
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a4
		z = x
		w = 18
		goto a
	}
	eR = jI
	goto bK
bL:
	m.StepsLeft = b - 1
	jM = Fn1662(m, a5)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		l = bG
		n = bH
		o = bI
		p = bJ
		q = bK
		r = e
		s = d
		t = i
		u = g
		v = k
		y = a5
		z = x
		w = 19
		goto a
	}
	eS = jM
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ar
	if ar == 0 {
		goto c9
	}
	if as != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = as
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+37)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+37)) = uint8(eT)
	c1 = eT
	goto bO
c9:
	G = c0
	K = ar
	H = ad
	I = ad
	L = bL
	N = bQ
	goto c
da:
	jP = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ar, jP, as)
	goto db
bP:
	m.StepsLeft = b - 1
	Fn2215(m, d)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		l = c1
		n = ar
		o = as
		p = ad
		q = bL
		r = e
		s = d
		t = i
		u = g
		v = k
		y = bQ
		z = x
		w = 20
		goto a
	}
	goto bQ
bR:
	m.StepsLeft = b
	return ad
bS:
	m.StepsLeft = b - 1
	Fn2215(m, d)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 21
		goto a
	}
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2215(m, H)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 22
		goto a
	}
	goto bV
bW:
	eU = 0
	jY = m.G1
	if jY == 2 {
		goto dc
	}
	aG = G
	c2 = eU
dd:
	j5 = m.G1
	if j5 == 2 {
		goto de
	}
	c3 = eU
df:
	kc = m.G1
	kd = m.G1
	if kd != 0 {
		goto dg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aG)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+17)))
	aZ = eW
	eX = base.B2i32(ke&144 == 0)
dh:
	if eX != 0 {
		goto di
	}
	eY = 1
dj:
	if eY != 0 {
		goto dk
	}
dl:
	kj = m.G1
	if kj == 0 {
		goto dm
	}
dn:
	c4 = aZ
do:
	kl = m.G1
	if kl == 0 {
		goto dp
	}
	ab = aG
	c5 = c4
dq:
	kn = m.G1
	if kn == 0 {
		goto dr
	}
	c6 = c5
ds:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c3 == 1) != 0 {
		goto dt
	}
du:
	ku = m.G1
	if ku == 0 {
		goto dv
	}
d:
	kF = m.G1
	if kF == 1 {
		l = G
		n = K
		o = H
		p = I
		q = L
		r = e
		s = d
		t = i
		u = g
		v = k
		y = N
		z = x
		w = 23
		goto a
	}
	goto bX
dc:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	aG = j3
	c2 = j4
	goto dd
v:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = e9
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = e7
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e8
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	goto d
de:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	c3 = kb
	goto df
dg:
	aZ = c2
	eX = c2
	goto dh
di:
	eY = kc
	goto dj
dk:
	kf = m.G1
	eZ = 0
	if base.B2i32(kf == eZ)|base.B2i32(c3 == eZ) != 0 {
		goto dw
	}
dx:
	kh = m.G1
	if kh == 0 {
		goto dy
	}
	goto dl
dw:
	m.StepsLeft = b - 1
	Fn1723(m, aZ)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		e7 = aG
		e8 = aZ
		e9 = 0
		goto v
	}
	goto dx
dy:
	ki = *(*int32)(unsafe.Add(a, uint32(aG)))
	c4 = ki
	goto do
dm:
	kk = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(kk)
	goto dn
dp:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 7
	e0 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+83)))
	ab = e0
	c5 = km
	goto dq
dr:
	if c5 != 0 {
		goto d
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+84)))
	if ko != 0 {
		goto d
	}
	kp = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+83)) = uint8(kp)
	kq = *(*int32)(unsafe.Add(a, uint32(ab)+220))
	if 0 < kq {
		goto dz
	}
dA:
	e1 = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+332)) = uint16(e1)
	kr = *(*int32)(unsafe.Add(a, uint32(ab)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+328)) = kr + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	if e2 == e1 {
		goto d
	}
	c6 = e2
	goto ds
dz:
	*(*int32)(unsafe.Add(a, uint32(ab)+320)) = 1
	goto dA
dt:
	m.StepsLeft = b - 1
	Fn1718(m, c6, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	kt = m.G1
	if kt == e3 {
		e7 = ab
		e8 = c6
		e9 = e3
		goto v
	}
	goto du
dv:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = 7
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+164))
	if e5 == 0 {
		goto d
	}
	a0 = e5
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 7
	kv = *(*int32)(unsafe.Add(a, uint32(a0)+40))
	*(*int32)(unsafe.Add(a, uint32(a0)+40)) = kv + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)+164))
	if e6 != 0 {
		a0 = e6
		goto dB
	}
	goto d
bY:
	fb = c7
	goto bZ
b0:
	m.StepsLeft = b
	return aH
}
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d5, d6, d7, d8, d9, J, ea, eb, ec, ed, d, c, e, i, ee int32
	var ef, eg, eh, ei, ej, ek, bl, el, bm, h, em, bn, K, L, bo, N int32
	var bp, bq, br, bs, bt, bu, ay, bv, az, aA, bw, bx, by, bz, bA, bB int32
	var bC, aB, bD, q, bE, bF, bG, bH, O, g, aC, bI, bJ, aD, t, u int32
	var bK, bL, bM, bN, bO, bP, bQ, P, en, aE, aF, j, bR, eo, Q, bS int32
	var bT, ep, bU, eq, bV, er, bW, R, bX, es, bY, v, aG, w, bZ, b0 int32
	var b1, b2, b3, S, b4, et, aH, aI, k, b5, eu, T, b6, b7, ev, b8 int32
	var ew, b9, ex, ca, cb, cc, U, cd, ce, aJ, cf, V, W, ey, ez, cg int32
	var ch, ci, X, cj, Y, ck, Z, aa, eA, eB, cl, cm, cn, aK, co, ab int32
	var ac, eC, eD, cp, cq, cr, cs, ad, ct, ae, af, eE, eF, cu, cv, cw int32
	var ag, cx, cy, cz, cA, cB, aL, x, y, cC, cD, cE, cF, cG, cH, cI int32
	var ah, eG, aM, aN, l, cJ, eH, ai, cK, cL, eI, cM, eJ, cN, eK, cO int32
	var eL, cP, z, aO, A, cQ, cR, cS, cT, cU, aj, cV, eM, aP, aQ, n int32
	var cW, eN, ak, cX, cY, eO, cZ, eP, c0, eQ, c1, c2, c3, eR, c4, eS int32
	var c5, c6, B, c7, c8, c9, da, db, dc, dd, de, al, df, aR, aS, dg int32
	var aT, dh, am, an, ao, aU, di, dj, aV, dk, dl, dm, dn, aW, aX, o int32
	var aY, do, dp, ap, aq, dq, aZ, dr, C, ar, D, eT, ds, a0, dt, du int32
	var a1, r, a2, E, dv, dw, dx, dy, as, dz, dA, dB, dC, a3, a4, dD int32
	var eU, dE, a5, eV, dF, a6, eW, dG, dH, eX, eY, eZ, e0, e1, dI, e2 int32
	var e3, a7, dJ, e4, e5, e6, e7, e8, e9, fa, dK, fb, fc, at, fd, a8 int32
	var a9, fe, dL, ff, fg, fh, fi, fj, fk, fl, fm, dM, fn, fo, fp, fq int32
	var fr, ba, fs, bb, F, G, dN, dO, dP, dQ, dR, dS, dT, au, ft, bc int32
	var bd, p, dU, fu, av, dV, dW, fv, dX, fw, dY, fx, dZ, d0, f, fy int32
	var fz, fA, fB, fC, fD, fE, aw, fF, fG, fH int32
	var be, d1, fI, bf, bg, d2, bh, bi, H, fJ, ax, bj, d3, bk, d4, I int64
	_, _ = eR, eS
	s = 0
	d5 = m.G1
	if d5 == 2 {
		goto s
	}
	d = l0
	c = l1
	e = l4
	i = l5
t:
	ee = m.G1
	if ee == 2 {
		goto u
	}
	bl = s
v:
	el = m.G1
	if el == 0 {
		goto w
	}
	bm = s
	h = s
x:
	em = m.G1
	if em == 0 {
		goto y
	}
	a6 = i
z:
	eW = m.G1
	dG = 0
	if base.B2i32(eW == dG)|base.B2i32(bl == dG) != 0 {
		goto A
	}
B:
	fr = m.G1
	if fr == 0 {
		goto C
	}
	ba = e
i:
	fs = m.G1
	if fs == 0 {
		goto D
	}
	d0 = ba
E:
	f = d0
a:
	fy = m.G1
	if fy == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d = ea
	c = eb
	e = ec
	i = ed
	goto t
G:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a6
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	m.StepsLeft = b
	return 0
u:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bl = ek
	goto v
w:
	bm = base.B2i32(l3 == 0)
	h = c<<2 + d
	goto x
y:
	if bm != 0 {
		goto e
	}
	if l6&1024 != 0 {
		goto e
	}
	bn = 0
	if base.B2i32(i == bn)&base.B2i32(l3 == 1) == bn {
		goto H
	}
	K = l6 & 112
	if e == 1 {
		L = s
		goto j
	}
	if K == 64 {
		L = s
		goto j
	}
	L = int32(uint32(l6&16) >> 4)
j:
	switch e - 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		O = K
	case 3:
		goto K
	}
f:
	if i != 0 {
		goto g
	}
	if l6&3 != 2 {
		goto g
	}
	if O == 16 {
		goto g
	}
	g = l3 * e
	if g == 0 {
		goto k
	}
	if g == 0 {
		goto k
	}
	base.MemoryCopy(m, d, l2, g)
k:
	aC = c << 2
	if l6&128 != 0 {
		goto L
	}
	cb = aC - g
	if cb != 0 {
		goto M
	}
N:
	if l6&512 != 0 {
		goto O
	}
	cc = 1
P:
	m.StepsLeft = b
	return cc
Q:
	a6 = U
	goto z
e:
	if c == 0 {
		as = e
		goto h
	}
	c3 = 0
	eR = base.B2i32(l6&112 == 16)
	if l6&112 == 16 {
		goto R
	}
	c4 = c3
S:
	eS = base.B2i32(l6&3 == 1)
	if l6&3 == 1 {
		goto T
	}
	c5 = e
U:
	c6 = -1
	B = i & 7
	c7 = 8 - B
	if B != 0 {
		goto V
	}
	c8 = 0
W:
	c9 = 0
	da = e - int32(uint32(i)>>3) - base.B2i32(B != c9)
	db = e * (l3 - 1)
	if l6&3 == 1 {
		goto X
	}
	dc = db
Y:
	if l6&3 == 1 {
		goto Z
	}
	dd = 0
aa:
	if l6&112 == 16 {
		goto ab
	}
	de = 1
ac:
	al = dd + l2
	df = e
	aR = d
	aS = c3
	be = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = al + c4
	if da != 0 {
		goto ae
	}
	dr = dg
	C = df
	ar = aR
	D = aS
	bj = be
af:
	if B == 0 {
		r = ar
		a2 = D
		I = bj
		goto l
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	d3 = base.I64_extend_i32_u(c8&eT)<<(uint(base.I64_extend_i32_u(D))%64) | bj
	ds = D + c7
	if ds < 32 {
		goto ag
	}
	a0 = ar
	dt = D + (40 - B)
	bk = d3
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(a0))) = uint32(bk)
	d4 = int64(uint64(bk) >> 32)
	du = a0 + 4
	a1 = dt - 32
	if 63 < uint32(a1) {
		a0 = du
		dt = a1
		bk = d4
		goto ah
	}
	r = du
	a2 = a1 - 32
	I = d4
l:
	if al != dc+l2 {
		al = al + c5
		df = C
		aR = r
		aS = a2
		be = I
		goto ad
	}
	if I != 0 {
		goto ai
	}
	E = r
aj:
	if uint32(h) <= uint32(E) {
		as = C
		goto h
	}
	dv = E + 4
	dw = c<<2 + d
	if uint32(dv) < uint32(dw) {
		goto ak
	}
	dx = dv
al:
	dy = (E^-1+dx)&-4 + 4
	if dy == 0 {
		as = C
		goto h
	}
	base.MemoryFill(m, E, int32(0), dy)
	as = C
h:
	if l6&128 == 0 {
		goto am
	}
	dA = l6 & 512
	if l7 != 0 {
		goto an
	}
	if dA != 0 {
		goto ao
	}
	a5 = 1
	if c == 0 {
		f = a5
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if 0 <= eV {
		f = a5
		goto a
	}
	ba = a5
	goto i
H:
	O = l6 & 112
	goto f
K:
	if l2&3 != 0 {
		O = K
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = 16711935
	if L != 0 {
		goto ap
	}
	q = aB
aq:
	bE = l6 & 512
	if l6&128 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if bE != 0 {
		goto as
	}
	bG = 1
at:
	m.StepsLeft = b
	return bG
J:
	if l2&1 != 0 {
		O = K
		goto f
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	bv = 8
	if L != 0 {
		goto au
	}
	az = ay
av:
	aA = az & 65535
	bw = l6 & 512
	if l6&128 == 0 {
		goto aw
	}
	bx = 0
	by = base.B2i32(bw == bx) & base.B2i32(bx <= base.I32_extend16_s(az))
	if by != 0 {
		goto ax
	}
	bz = 65536 - aA
ay:
	bA = bz
	bB = by
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bB != 0 {
		goto aA
	}
	bC = -1
aB:
	m.StepsLeft = b
	return bC
I:
	bo = l6 & 512
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l6&128 == 0 {
		goto aC
	}
	bp = 0
	bq = base.B2i32(bo == bp) & base.B2i32(bp <= base.I32_extend8_s(N))
	if bq != 0 {
		goto aD
	}
	br = 256 - N
aE:
	bs = br
	bt = bq
aF:
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bt != 0 {
		goto aG
	}
	bu = -1
aH:
	m.StepsLeft = b
	return bu
aC:
	bs = N
	bt = base.B2i32(bo == 0)
	goto aF
aD:
	br = N
	goto aE
aG:
	bu = 1
	goto aH
au:
	az = ay<<(uint(bv)%32) | int32(uint32(ay)>>(uint(bv)%32))
	goto av
aw:
	bA = aA
	bB = base.B2i32(bw == 0)
	goto az
ax:
	bz = aA
	goto ay
aA:
	bC = 1
	goto aB
ap:
	q = base.I32_rotr(aB&bD, int32(8)) | base.I32_rotr(aB, int32(24))&bD
	goto aq
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0 - q
	m.StepsLeft = b
	return bH
ar:
	if bE != 0 {
		goto aI
	}
	if q < 0 {
		bH = -1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b
	return 1
aI:
	if q != 0 {
		goto aJ
	}
	bF = -2
aK:
	bH = bF
	goto m
aJ:
	bF = -1
	goto aK
as:
	bG = -1
	goto at
g:
	if e&3|i != 0 {
		goto e
	}
	U = int32(uint32(e)>>2) * l3
	if 1073741824 <= uint32(U) {
		goto Q
	}
	cd = 0
	if U == cd {
		goto n
	}
	ce = U << 2
	if ce == 0 {
		goto n
	}
	base.MemoryCopy(m, d, l2, ce)
n:
	aJ = int32(uint32(l6)>>4) & base.B2i32(l6&64 == cd)
	if l6&1 != 0 {
		goto aL
	}
	if aJ == 0 {
		goto b
	}
aM:
	if l3 != 1 {
		goto aN
	}
	ad = d
aO:
	ct = e + ad - 4
	if uint32(ct) <= uint32(ad) {
		goto o
	}
	ae = ad
	af = ct
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	eF = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	cu = 4
	cv = ae + cu
	cw = af - cu
	if uint32(cv) < uint32(cw) {
		ae = cv
		af = cw
		goto aP
	}
o:
	if aJ == 0 {
		goto b
	}
	if uint32(h) <= uint32(d) {
		goto b
	}
aQ:
	ag = d
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	cy = 16711935
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.I32_rotr(cx&cy, int32(8)) | base.I32_rotr(cx, int32(24))&cy
	cz = ag + 4
	if uint32(cz) < uint32(h) {
		ag = cz
		goto aR
	}
b:
	cA = l6 & 512
	if l6&128 != 0 {
		goto aS
	}
	if cA != 0 {
		goto aT
	}
	c2 = 1
aU:
	m.StepsLeft = b
	return c2
L:
	if l6&512 != 0 {
		goto aV
	}
	R = aC - g
	bX = d + g
	es = int32(*(*int8)(unsafe.Add(a, uint32(l2+g-1))))
	if es < 0 {
		goto aW
	}
	if R != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return 1
aV:
	bI = aC - g
	if bI != 0 {
		goto aZ
	}
a0:
	bJ = -2
	if c == 0 {
		f = bJ
		goto a
	}
	aD = c + 3
	t = d
	u = 0
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if bK != 0 {
		goto a2
	}
	bL = u + 1
	if bL != c {
		aD = aD + 3
		t = t + 4
		u = bL
		goto a1
	}
	f = bJ
	goto a
aZ:
	base.MemoryFill(m, d+g, int32(255), bI)
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - bK
	bM = u + 1
	if uint32(c) <= uint32(bM) {
		goto a3
	}
	bN = c - u
	bO = -1
	if (bN-1)&3 != 0 {
		goto a4
	}
	aF = bM
a5:
	if uint32(bN-2) < 3 {
		f = bO
		goto a
	}
	j = aF<<2 + d
	bR = c - aF
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo ^ Q
	bS = 4
	bT = j + bS
	ep = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ep ^ Q
	bU = j + 8
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eq ^ Q
	bV = j + 12
	er = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = er ^ Q
	bW = bR - bS
	if bW != 0 {
		j = j + 16
		bR = bW
		goto a6
	}
	f = bO
	goto a
a3:
	m.StepsLeft = b
	return -1
a4:
	bP = 0
	bQ = bP
	P = t + 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = en ^ -1
	aE = bQ - 1
	if bP-aD&3 != aE {
		bQ = aE
		P = P + 4
		goto a7
	}
	aF = u - aE + 1
	goto a5
aW:
	if R != 0 {
		goto a8
	}
a9:
	bY = 0
	if c == bY {
		goto c
	}
	v = d
	aG = c + 3
	w = bY
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if bZ == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - bZ
	b1 = w + 1
	if uint32(c) <= uint32(b1) {
		goto c
	}
	b2 = c - w
	if (b2-1)&3 != 0 {
		goto bc
	}
	aI = b1
bd:
	if uint32(b2-2) < 3 {
		goto c
	}
	k = d + aI<<2
	b5 = c - aI
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	T = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu ^ T
	b6 = 4
	b7 = k + b6
	ev = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ev ^ T
	b8 = k + 8
	ew = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ew ^ T
	b9 = k + 12
	ex = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ex ^ T
	ca = b5 - b6
	if ca != 0 {
		k = k + 16
		b5 = ca
		goto be
	}
c:
	m.StepsLeft = b
	return -1
a8:
	base.MemoryFill(m, bX, int32(255), R)
	goto a9
bb:
	b0 = w + 1
	if c != b0 {
		v = v + 4
		aG = aG + 3
		w = b0
		goto ba
	}
	goto c
bc:
	b3 = 0
	S = v + 4
	b4 = b3
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = et ^ -1
	aH = b4 - 1
	if b3-aG&3 != aH {
		S = S + 4
		b4 = aH
		goto bf
	}
	aI = w - aH + 1
	goto bd
aX:
	base.MemoryFill(m, bX, int32(0), R)
	goto aY
M:
	base.MemoryFill(m, d+g, int32(0), cb)
	goto N
O:
	cc = -1
	goto P
aL:
	cf = h - 4
	if uint32(d) < uint32(cf) {
		goto bg
	}
bh:
	if aJ == 0 {
		goto aM
	}
	if uint32(d) < uint32(h) {
		goto aQ
	}
	goto b
bg:
	V = cf
	W = d
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(W)))
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ez
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	cg = 4
	ch = V - cg
	ci = W + cg
	if uint32(ci) < uint32(ch) {
		V = ch
		W = ci
		goto bi
	}
	goto bh
aN:
	X = d
	cj = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = e + X
	ck = Y - 4
	if uint32(X) < uint32(ck) {
		goto bk
	}
bl:
	aK = e + Y
	co = aK - 4
	if uint32(Y) < uint32(co) {
		goto bm
	}
bn:
	cs = cj + 2
	if l3&-2 != cs {
		X = aK
		cj = cs
		goto bj
	}
	if l3&1 == 0 {
		goto o
	}
	ad = aK
	goto aO
bk:
	Z = ck
	aa = X
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = eB
	*(*int32)(unsafe.Add(a, uint32(Z))) = eA
	cl = 4
	cm = Z - cl
	cn = aa + cl
	if uint32(cn) < uint32(cm) {
		Z = cm
		aa = cn
		goto bo
	}
	goto bl
bm:
	ab = co
	ac = Y
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	eD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eD
	*(*int32)(unsafe.Add(a, uint32(ab))) = eC
	cp = 4
	cq = ab - cp
	cr = ac + cp
	if uint32(cr) < uint32(cq) {
		ab = cq
		ac = cr
		goto bp
	}
	goto bn
aS:
	if cA != 0 {
		goto bq
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if 0 <= eL {
		goto br
	}
	cP = 0
	if c == cP {
		goto d
	}
	z = d
	aO = c + 3
	A = cP
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if cQ == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - cQ
	cS = A + 1
	if uint32(c) <= uint32(cS) {
		goto d
	}
	cT = c - A
	if (cT-1)&3 != 0 {
		goto bu
	}
	aQ = cS
bv:
	if uint32(cT-2) < 3 {
		goto d
	}
	n = d + aQ<<2
	cW = c - aQ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eN ^ ak
	cX = 4
	cY = n + cX
	eO = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eO ^ ak
	cZ = n + 8
	eP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eP ^ ak
	c0 = n + 12
	eQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = eQ ^ ak
	c1 = cW - cX
	if c1 != 0 {
		n = n + 16
		cW = c1
		goto bw
	}
d:
	m.StepsLeft = b
	return -1
bq:
	cB = -2
	if c == 0 {
		f = cB
		goto a
	}
	aL = c + 3
	x = d
	y = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC != 0 {
		goto by
	}
	cD = y + 1
	if cD != c {
		aL = aL + 3
		x = x + 4
		y = cD
		goto bx
	}
	f = cB
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - cC
	cE = y + 1
	if uint32(c) <= uint32(cE) {
		goto bz
	}
	cF = c - y
	cG = -1
	if (cF-1)&3 != 0 {
		goto bA
	}
	aN = cE
bB:
	if uint32(cF-2) < 3 {
		f = cG
		goto a
	}
	l = aN<<2 + d
	cJ = c - aN
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH ^ ai
	cK = 4
	cL = l + cK
	eI = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eI ^ ai
	cM = l + 8
	eJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eJ ^ ai
	cN = l + 12
	eK = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = eK ^ ai
	cO = cJ - cK
	if cO != 0 {
		l = l + 16
		cJ = cO
		goto bC
	}
	f = cG
	goto a
bz:
	m.StepsLeft = b
	return -1
bA:
	cH = 0
	cI = cH
	ah = x + 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG ^ -1
	aM = cI - 1
	if cH-aL&3 != aM {
		cI = aM
		ah = ah + 4
		goto bD
	}
	aN = y - aM + 1
	goto bB
br:
	m.StepsLeft = b
	return 1
bt:
	cR = A + 1
	if c != cR {
		z = z + 4
		aO = aO + 3
		A = cR
		goto bs
	}
	goto d
bu:
	cU = 0
	aj = z + 4
	cV = cU
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = eM ^ -1
	aP = cV - 1
	if cU-aO&3 != aP {
		aj = aj + 4
		cV = aP
		goto bE
	}
	aQ = A - aP + 1
	goto bv
aT:
	c2 = -1
	goto aU
R:
	c4 = e - 1
	goto S
T:
	c5 = 0 - e
	goto U
V:
	c8 = int32(int64(c6<<(uint(c7)%32)) ^ int64(c6))
	goto W
X:
	dc = c9
	goto Y
Z:
	dd = db
	goto aa
ab:
	de = -1
	goto ac
ae:
	aT = dg
	dh = 0
	am = aR
	an = aS
	d1 = be
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bf = fI<<(uint(base.I64_extend_i32_u(an))%64) | d1
	ao = an + 8
	if ao < 32 {
		goto bG
	}
	aU = an - 24
	di = 224
	if aU&di == di {
		goto bH
	}
	dj = (int32(uint32(aU)>>5) + 1) & 7
	aV = am
	dk = ao
	bg = bf
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(bg)
	dl = dk - 32
	d2 = int64(uint64(bg) >> 32)
	dm = aV + 4
	dn = dj - 1
	if dn != 0 {
		dj = dn
		aV = dm
		dk = dl
		bg = d2
		goto bI
	}
	aW = dm
	aX = dl
	bh = d2
bJ:
	if uint32(aU) < 224 {
		ap = aW
		aq = aX
		ax = bh
		goto p
	}
	o = aW
	aY = aX
	bi = bh
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(bi)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = H
	*(*int64)(unsafe.Add(a, uint32(o+16))) = H
	*(*int64)(unsafe.Add(a, uint32(o+8))) = H
	fJ = int64(uint64(bi) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(o+4))) = uint32(fJ)
	do = aY - 256
	dp = o + 32
	if 287 < aY {
		o = dp
		aY = do
		bi = H
		goto bK
	}
	ap = dp
	aq = do
	ax = H
p:
	dq = aT + de
	aZ = dh + 1
	if da != aZ {
		aT = dq
		dh = aZ
		am = ap
		an = aq
		d1 = ax
		goto bF
	}
	dr = dq
	C = aZ
	ar = ap
	D = aq
	bj = ax
	goto af
bG:
	ap = am
	aq = ao
	ax = bf
	goto p
bH:
	aW = am
	aX = ao
	bh = bf
	goto bJ
ag:
	r = ar
	a2 = ds
	I = d3
	goto l
ai:
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(I)
	E = r + 4
	goto aj
ak:
	dx = dw
	goto al
am:
	if l6&512 != 0 {
		goto bL
	}
	dz = 1
bM:
	m.StepsLeft = b
	return dz
bL:
	dz = -1
	goto bM
q:
	if c != 0 {
		ba = dF
		goto i
	}
	m.StepsLeft = b
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(dB))) = int32(int64(dC) | int64(int32(-1)<<(uint(32-l7)%32)))
	dF = as
	goto q
an:
	dB = h - 4
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dA != 0 {
		goto r
	}
	if int32(uint32(dC)>>(uint(31-l7)%32)) != 0 {
		goto r
	}
	m.StepsLeft = b
	return 1
ao:
	a3 = -2
	if c == 0 {
		f = a3
		goto a
	}
	a4 = c<<2 + d - 4
	dD = c
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eU != 0 {
		dF = a3
		goto q
	}
	dE = dD - 1
	if dE != 0 {
		a4 = a4 - 4
		dD = dE
		goto bN
	}
	f = a3
	goto a
A:
	dH = 0
	eX = m.G1
	if eX == 2 {
		goto bO
	}
	a7 = 4
	dJ = dH
bP:
	e4 = m.G1
	if e4 == 2 {
		goto bQ
	}
	dK = dH
bR:
	fb = m.G1
	if fb == 0 {
		goto bS
	}
	a8 = a7
	a9 = dJ
bT:
	fe = m.G1
	dL = 0
	if base.B2i32(fe == dL)|base.B2i32(dK == dL) != 0 {
		goto bU
	}
bV:
	fg = m.G1
	if fg == 0 {
		goto bW
	}
bX:
	fq = m.G1
	if fq == 1 {
		goto G
	}
	goto B
bO:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	a7 = e2
	dJ = e3
	goto bP
bY:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a8
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = a9
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 8
	goto bX
bQ:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	dK = fa
	goto bR
bS:
	fc = m.G0
	at = fc - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a6
	fd = *(*int32)(unsafe.Add(a, _consts[48]))
	a8 = fd
	a9 = at
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn3962(m, a8, 16957968, a9)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bY
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bb = c + 3
	F = d
	G = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	if dN != 0 {
		goto b0
	}
	dO = G + 1
	if dO != c {
		bb = bb + 3
		F = F + 4
		G = dO
		goto bZ
	}
	m.StepsLeft = b
	return -1
b0:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0 - dN
	dP = G + 1
	if uint32(c) <= uint32(dP) {
		goto b1
	}
	dQ = c - G
	dR = -1
	if (dQ-1)&3 != 0 {
		goto b2
	}
	bd = dP
b3:
	if uint32(dQ-2) < 3 {
		f = dR
		goto a
	}
	p = bd<<2 + d
	dU = c - bd
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	av = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fu ^ av
	dV = 4
	dW = p + dV
	fv = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = fv ^ av
	dX = p + 8
	fw = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = fw ^ av
	dY = p + 12
	fx = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = fx ^ av
	dZ = dU - dV
	if dZ != 0 {
		p = p + 16
		dU = dZ
		goto b4
	}
	d0 = dR
	goto E
b1:
	m.StepsLeft = b
	return -1
b2:
	dS = 0
	dT = dS
	au = F + 4
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ft ^ -1
	bc = dT - 1
	if dS-bb&3 != bc {
		dT = bc
		au = au + 4
		goto b5
	}
	bd = G - bc + 1
	goto b3
F:
	m.StepsLeft = b
	return f
}
func Fn3358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, g8, g9, ha, hb, hc, F, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, g, d, P, S, dJ, dK, bV, dL, aY, x, aZ, a0 int32
	var y, hq, hr, hs, ht, hu, hv, hw, f, hx, dM, dN, bW, at, w, hy int32
	var dO, dP, hz, hA, c, hB, hC, bX, hD, a1, u, hE, bY, dQ, bZ, a2 int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, a3, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, dR, hV, hW, dS, hX, hY, hZ, h0, h1, h2, dT, h3, h4, h5, h6 int32
	var h7, dU, dV, h8, b0, h9, b1, dW, ia, ib, ic, id, ie, dX, a4, J int32
	var z, A, ig, ih, ii, b2, ij, ik, il, im, a5, in, io, ip, dY, iq int32
	var dZ, ir, is, it, d0, iu, b3, a6, iv, d1, au, a7, iw, d2, ix, a8 int32
	var iy, iz, iA, iB, iC, b4, iD, iE, iF, X, b5, b6, iG, iH, iI, iJ int32
	var iK, iL, iM, b7, iN, d3, iO, iP, Y, iQ, b8, iR, b9, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, a9, ec, iS, ca, iT, iU, ed, iV, iW, ee, ef int32
	var eg, eh, iX, iY, iZ, i0, i1, i2, cb, i3, i4, i5, ei, i6, ej, ba int32
	var i7, ek, am, i8, i9, bb, ja, cc, jb, jc, jd, je, jf, cd, jg, jh int32
	var ji, Z, ce, cf, jj, jk, jl, jm, jn, jo, jp, cg, jq, el, jr, js int32
	var aa, jt, ch, ju, ci, em, en, eo, ep, eq, er, es, et, bc, eu, jv int32
	var cj, jw, jx, ev, jy, jz, ew, ex, ey, ez, jA, jB, jC, jD, jE, jF int32
	var ck, jG, jH, jI, eA, jJ, bd, jK, be, jL, jM, eB, eC, jN, jO, jP int32
	var eD, av, aw, jQ, eE, jR, jS, jT, L, jU, jV, N, bf, jW, cl, cm int32
	var jX, jY, cn, jZ, co, j0, eF, cp, j1, cq, eG, cr, eH, j2, bg, j3 int32
	var cs, j4, j5, eI, ax, j6, j7, j8, eJ, eK, eL, eM, j9, eN, eO, ct int32
	var cu, cv, ka, ay, kb, kc, kd, ke, kf, az, kg, kh, ki, kj, kk, cw int32
	var aA, eP, eQ, eR, kl, km, kn, ko, kp, kq, kr, bh, ks, kt, eS, ku int32
	var ab, cx, kv, aB, kw, cy, eT, kx, cz, cA, bi, eU, ky, bj, aC, kz int32
	var eV, kA, kB, cB, kC, bk, eW, kD, bl, kE, kF, eX, kG, eY, eZ, kH int32
	var kI, kJ, kK, kL, kM, cC, cD, cE, kN, kO, kP, kQ, kR, kS, aD, kT int32
	var kU, kV, kW, e0, e1, aE, kX, kY, kZ, cF, T, k0, e2, k1, k2, bm int32
	var k3, cG, k4, k5, k6, k7, k8, cH, k9, la, lb, ac, cI, cJ, lc, ld int32
	var le, lf, lg, lh, li, cK, lj, e3, lk, ll, ad, lm, cL, ln, cM, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, bn, fc, lo, cN, lp, lq, fd, lr, ls int32
	var fe, ff, fg, fh, lt, lu, lv, lw, lx, ly, cO, lz, lA, lB, fi, lC int32
	var bo, lD, bp, lE, lF, cP, fj, lG, fk, fl, fm, fn, an, cQ, lH, fo int32
	var ao, aF, lI, fp, lJ, lK, lL, cR, lM, bq, lN, lO, fq, br, lP, lQ int32
	var lR, lS, lT, bs, lU, lV, lW, lX, U, cS, cT, cU, lY, lZ, l4, l5 int32
	var l6, l7, l8, bt, l9, fr, fs, ma, mb, ae, mc, ft, md, fu, me, fv int32
	var cV, af, mf, mg, fw, mh, fx, mi, cW, mj, cX, fy, fz, fA, fB, fC int32
	var fD, fE, fF, bu, fG, cY, mk, fH, ml, mm, fI, mn, mo, cZ, c0, c1 int32
	var c2, c3, mp, mq, mr, ms, mt, mu, bv, mv, mw, mx, fJ, my, fK, O int32
	var mz, mA, c4, c5, mB, mC, bw, bx, mD, c6, by, aG, mE, c7, c8, mF int32
	var mG, c9, mH, mI, mJ, fL, mK, mL, da, fM, mM, ap, fN, mN, mO, fO int32
	var fP, mP, fQ, fR, fS, C, D, E, fT, fU, B, bz, bA, aH, V, mQ int32
	var fV, e, bB, mR, fW, mS, fX, fY, aI, Q, bC, mT, mU, aJ, ag, mV int32
	var mW, mX, bD, mY, mZ, aK, m0, m1, m2, bE, bF, m3, m4, m5, m6, m7 int32
	var m8, fZ, m9, na, bG, aL, nb, nc, nd, ne, nf, ng, nh, db, f0, ni int32
	var nj, f1, f2, dc, nk, f3, nl, nm, nn, f4, f5, no, f6, np, f7, nq int32
	var nr, ns, nt, nu, nv, f8, nw, nx, ny, nz, aM, aN, aq, nA, f9, nB int32
	var nC, v, nD, nE, dd, nF, de, df, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var bH, nO, nP, nQ, nR, nS, nT, nU, nV, ga, nW, nX, gb, nY, nZ, n0 int32
	var n1, n2, n3, gc, n4, n5, n6, n7, n8, gd, n9, dg, oa, dh, ob, oc int32
	var od, oe, ge, of, bI, ar, G, H, og, oh, oi, di, oj, ok, ol, om int32
	var bJ, on, oo, op, gf, oq, or, os, gg, ot, gh, bK, aO, ou, ov, aP int32
	var ow, gi, ox, bL, oy, oz, oA, oB, oC, dj, oD, oE, oF, ah, dk, dl int32
	var oG, oH, oI, oJ, oK, oL, oM, dm, oN, gj, oO, oP, ai, oQ, dn, oR int32
	var do, gk, gl, gm, gn, gp, gq, gr, gs, bM, gt, oS, dp, oT, oU, gu int32
	var oV, oW, gv, gw, gx, gy, oX, oY, oZ, o0, o1, o2, dq, o3, o4, o5 int32
	var gz, o6, bN, o7, aj, o8, o9, bO, pa, dr, pb, pc, pd, pe, pf, ds int32
	var pg, ph, pi, ak, dt, du, pj, pk, pl, pm, pn, po, pp, dv, pq, gA int32
	var pr, ps, al, pt, dw, pu, dx, gB, gC, gD, gE, gF, gG, gH, gI, bP int32
	var gJ, pv, dy, pw, px, gK, py, pz, gL, gM, gN, gO, pA, pB, pC, pD int32
	var pE, pF, dz, pG, pH, pI, gP, pJ, bQ, pK, aQ, pL, pM, pN, gQ, gR int32
	var pO, gS, gT, dA, dB, pP, pQ, dC, aR, bR, pR, dD, dE, pS, pT, aS int32
	var pU, dF, bS, as, pV, dG, dH, pW, pX, bT, pY, pZ, R, gU, bU, p0 int32
	var W, gV, gW, p1, gX, gY, gZ, g0, aT, aU, aV, aW, aX, p2, dI, g1 int32
	var p3, p4, h, i, j, k, l, n, o, p, q, r, s, t, p5, p6 int32
	var p7, p8, p9, qa, I, qb, qc, qd int32
	var g2, g3, qe, g4, g5, g6, g7 int64
	_, _ = kF, kK
	K = 0
	g8 = m.G1
	if g8 == 2 {
		goto O
	}
	g = l0
	d = l1
	P = l2
	S = l3
	dJ = K
	dK = K
	bV = K
	dL = K
	aY = K
	x = K
	aZ = K
	a0 = K
	y = K
P:
	hq = m.G1
	if hq == 2 {
		goto Q
	}
	f = K
R:
	hx = m.G1
	if hx == 0 {
		goto S
	}
	bW = dJ
	at = dK
	w = dL
T:
	hy = m.G1
	dO = 0
	if base.B2i32(hy == dO)|base.B2i32(f == dO) != 0 {
		goto U
	}
	c = bV
V:
	hB = m.G1
	if hB == 0 {
		goto W
	}
	a1 = bW
	u = at
X:
	hE = m.G1
	if hE == 0 {
		goto Y
	}
	bZ = a1
	a2 = aY
Z:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 1) != 0 {
		goto aa
	}
	b0 = bZ
ab:
	h9 = m.G1
	if h9 == 0 {
		goto ac
	}
ad:
	b1 = b0
	dW = a2
ae:
	ia = m.G1
	if ia == 0 {
		goto af
	}
	a4 = b1
	J = dW
	z = aZ
	A = a0
ag:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	b2 = a4
ai:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 3) != 0 {
		goto aj
	}
ak:
	il = m.G1
	if il == 0 {
		goto al
	}
	a5 = b2
am:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 4) != 0 {
		goto an
	}
	dY = a5
ao:
	iq = m.G1
	if iq == 0 {
		goto ap
	}
	b3 = S
	a6 = dY
aq:
	iv = m.G1
	if iv == 0 {
		goto ar
	}
	au = b3
	a7 = a6
as:
	iw = m.G1
	if au != 0 {
		goto at
	}
	d2 = 1
au:
	if d2 != 0 {
		goto av
	}
	ba = a7
aw:
	i7 = m.G1
	if i7 == 0 {
		goto ax
	}
	ek = au
	am = ba
ay:
	i8 = m.G1
	if i8 == 0 {
		goto az
	}
	bb = ek
aA:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 6) != 0 {
		goto aB
	}
	bd = bb
aC:
	jK = m.G1
	if jK == 0 {
		goto aD
	}
	be = bd
aE:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(f == 7) != 0 {
		goto aF
	}
aG:
	eB = be
	eC = am
aH:
	jN = m.G1
	if jN == 0 {
		goto aI
	}
	av = eB
	aw = eC
aJ:
	jQ = m.G1
	if av != 0 {
		goto aK
	}
	eE = 1
aL:
	if eE != 0 {
		goto aM
	}
	e0 = av
	e1 = aw
	aE = J
aN:
	kX = m.G1
	if kX == 0 {
		goto aO
	}
	cF = e0
	T = e1
aP:
	k0 = m.G1
	if k0|cF == 0 {
		goto aQ
	}
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	bm = cF
aS:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 11) != 0 {
		goto aT
	}
	bo = bm
aU:
	lD = m.G1
	if lD == 0 {
		goto aV
	}
	bp = aE
aW:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(f == 12) != 0 {
		goto aX
	}
aY:
	cP = bo
	fj = bp
aZ:
	lG = m.G1
	if lG != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	fl = fk
	fm = fk & -3
a1:
	fn = fl
	an = fj
	cQ = fm
a2:
	lH = m.G1
	if lH == 0 {
		goto a3
	}
	ao = fn
	aF = cQ
a4:
	lI = m.G1
	if ao != 0 {
		goto a5
	}
	fp = 1
a6:
	if fp != 0 {
		goto a7
	}
	bq = aF
a8:
	lN = m.G1
	if lN|u == 0 {
		goto a9
	}
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
	fK = bq
bb:
	O = fK
bc:
	mz = m.G1
	if mz == 0 {
		goto bd
	}
	c5 = ao
be:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
bg:
	bw = c5
	bx = O
e:
	mD = m.G1
	if mD == 0 {
		goto bh
	}
	by = bw
	aG = bx
bi:
	mE = m.G1
	if mE == 0 {
		goto bj
	}
	c8 = by
bk:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(f == 16) != 0 {
		goto bl
	}
bm:
	c9 = c8
k:
	mH = m.G1
	if mH == 0 {
		goto bn
	}
	da = d
	fM = c9
bo:
	mM = m.G1
	if mM == 0 {
		goto bp
	}
	fQ = g
	fR = da
	fS = fM
	C = an
	D = z
	E = A
bq:
	fT = fQ
	fU = fR
	B = fS
	bz = aG
	bA = u
	aH = x
	V = y
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = m.G1
	if mQ == 0 {
		goto bs
	}
	e = fT
	bB = fU
bt:
	mR = m.G1
	if mR == 0 {
		goto bu
	}
	aI = bB
	Q = bz
	bC = bA
bv:
	mT = m.G1
	if mT == 0 {
		goto bw
	}
	aJ = bC
	ag = aH
bx:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(f == 17) != 0 {
		goto by
	}
	bD = aI
bz:
	mY = m.G1
	if mY == 0 {
		goto bA
	}
	bE = bD
	bF = aJ
bB:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(f == 18) != 0 {
		goto bC
	}
bD:
	aM = bE
	aN = bF
	aq = ag
f:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(f == 19) != 0 {
		goto bE
	}
	v = aM
bF:
	nD = m.G1
	if nD == 0 {
		goto bG
	}
	dd = aN
bH:
	nF = m.G1
	if nF|dd == 0 {
		goto bI
	}
	df = dd
bJ:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(f == 20) != 0 {
		goto bK
	}
	dg = df
bL:
	oa = m.G1
	if oa == 0 {
		goto bM
	}
bN:
	dh = dg
bO:
	ob = m.G1
	if ob == 0 {
		goto bP
	}
	bI = Q
	ar = dh
	G = aq
	H = V
bQ:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(f == 21) != 0 {
		goto bR
	}
	di = bI
bS:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(f == 22) != 0 {
		goto bT
	}
bU:
	ol = m.G1
	if ol == 0 {
		goto bV
	}
	bJ = di
bW:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(f == 23) != 0 {
		goto bX
	}
	gf = bJ
bY:
	oq = m.G1
	if oq == 0 {
		goto bZ
	}
	bK = gf
	aO = ar
b0:
	ou = m.G1
	if ou == 0 {
		goto b1
	}
	aP = bK
b2:
	ow = m.G1
	if aP != 0 {
		goto b3
	}
	gi = 1
b4:
	if gi != 0 {
		goto b5
	}
	aj = aP
b6:
	o8 = m.G1
	if o8 == 0 {
		goto b7
	}
	bO = aO
b8:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(f == 25) != 0 {
		goto b9
	}
	bQ = bO
ca:
	pK = m.G1
	if pK == 0 {
		goto cb
	}
	aQ = bQ
cc:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(f == 26) != 0 {
		goto cd
	}
ce:
	pN = m.G1
	if pN == 0 {
		dA = aj
		dB = aQ
		goto l
	}
	gQ = aj
	gR = aQ
cf:
	pO = m.G1
	if pO == 0 {
		goto cg
	}
	gT = gQ
ch:
	dA = gT
	dB = gR
l:
	pP = m.G1
	if pP == 0 {
		goto ci
	}
	aR = dA
	bR = dB
cj:
	pR = m.G1
	if pR == 0 {
		goto ck
	}
	dE = bR
cl:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(f == 27) != 0 {
		goto cm
	}
cn:
	aS = dE
m:
	pU = m.G1
	if pU == 0 {
		goto co
	}
	bS = v
	as = aR
cp:
	pV = m.G1
	if pV == 0 {
		goto cq
	}
	dH = bS
cr:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(f == 28) != 0 {
		goto cs
	}
ct:
	bT = dH
n:
	pY = m.G1
	if pY == 0 {
		goto cu
	}
	gX = bT
	gY = as
	gZ = aS
	g0 = G
cv:
	aT = gX
	aU = gY
	aV = gZ
	aW = g0
	aX = H
b:
	p2 = m.G1
	if p2 == 0 {
		goto cw
	}
c:
	p4 = m.G1
	if p4 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 52
	hc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(F)))
	he = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(F)+24))
	hj = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(F)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(F)+40))
	hn = *(*int32)(unsafe.Add(a, uint32(F)+44))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = hd
	d = hp
	P = he
	S = hf
	dJ = hg
	dK = hh
	bV = hi
	dL = hj
	aY = hk
	x = hl
	aZ = hm
	a0 = hn
	y = ho
	goto P
a:
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = t
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 4
	qa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = s
	qb = m.G2
	qc = m.G2
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = qd + 52
	m.StepsLeft = b
	return 0
Q:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	f = hw
	goto R
S:
	dM = m.G0
	dN = dM - 16
	m.G0 = dN
	bW = dM
	at = 0
	w = dN
	goto T
U:
	dP = 1
	m.StepsLeft = b - 1
	hz = Fn4444(m, dP, 80)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == dP {
		h = g
		i = d
		j = S
		k = bW
		l = at
		n = bV
		o = aY
		p = x
		q = aZ
		r = a0
		s = y
		t = 0
		goto a
	}
	c = hz
	goto V
W:
	if d == 0 {
		bX = at
		goto o
	}
	if d&3 != 0 {
		bX = at
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(hC&31 == 3)
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a1 = base.B2i32(hD&1 == 0)
	u = bX
	goto X
Y:
	if a1 == 0 {
		goto cy
	}
	dQ = a1
cz:
	bZ = dQ
	a2 = d + 96
	goto Z
cy:
	bY = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bY != 0 {
		b1 = bY
		dW = aY
		goto ae
	}
	dQ = bY
	goto cz
aa:
	hG = m.G1
	if hG == 2 {
		goto cA
	}
	a3 = 1
cB:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cC
	}
	dR = 0
cD:
	if base.B2i32(hN == 0)|base.B2i32(dR == 0) != 0 {
		goto cE
	}
	dS = a3
cF:
	hX = m.G1
	if hX == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dV = 1
	h8 = m.G1
	if h8 == dV {
		h = g
		i = d
		j = S
		k = bZ
		l = u
		n = c
		o = a2
		p = x
		q = aZ
		r = a0
		s = y
		t = dV
		goto a
	}
	b0 = dU
	goto ab
cA:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	a3 = hM
	goto cB
cH:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = 0
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + dT
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = a3
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + dT
	dU = 0
	goto p
cC:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dR = hU
	goto cD
cE:
	m.StepsLeft = b - 1
	hV = Fn7421(m, 18076176, a3)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cH
	}
	dS = hV
	goto cF
cG:
	dU = dS
	goto p
ac:
	*(*int32)(unsafe.Add(a, uint32(a2))) = b0
	goto ad
af:
	ib = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	ic = *(*int32)(unsafe.Add(a, uint32(P)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if id&1 != 0 {
		goto cI
	}
	dX = 0
cJ:
	a4 = dX
	J = ib
	z = ic
	A = w + 8
	goto ag
cI:
	ie = *(*int32)(unsafe.Add(a, uint32(d+96)))
	dX = ie
	goto cJ
ah:
	m.StepsLeft = b - 1
	ih = Fn7446(m, a4, z, 1792, A)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		h = g
		i = d
		j = S
		k = a4
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 2
		goto a
	}
	b2 = ih
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4513(m, d)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		h = g
		i = d
		j = S
		k = b2
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 3
		goto a
	}
	goto ak
al:
	im = *(*int32)(unsafe.Add(a, uint32(P+68)))
	a5 = im
	goto am
an:
	m.StepsLeft = b - 1
	io = Fn7436(m, a5, d, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		h = g
		i = d
		j = S
		k = a5
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 4
		goto a
	}
	dY = io
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(S))) = base.B2i32(J == 0)
	dZ = 4
	ir = *(*int32)(unsafe.Add(a, uint32(g+dZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ir
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	it = is | dZ
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(it)
	d0 = g + 16
	iu = *(*int32)(unsafe.Add(a, uint32(d0)))
	b3 = d0
	a6 = iu
	goto aq
ar:
	if a6 != 0 {
		ek = b3
		am = a6
		goto ay
	}
	d1 = 0
	au = base.B2i32(u == d1)
	a7 = d1
	goto as
at:
	d2 = iw
	goto au
av:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 5) != 0 {
		goto cK
	}
	ej = a7
cL:
	ba = ej
	goto aw
cK:
	a8 = 0
	iy = m.G1
	if iy == 2 {
		goto cM
	}
	X = a8
	b5 = a8
	b6 = a8
cN:
	iG = m.G1
	if iG == 2 {
		goto cO
	}
	b7 = a8
cP:
	iN = m.G1
	d3 = 0
	if base.B2i32(iN == d3)|base.B2i32(b7 == d3) != 0 {
		goto cQ
	}
	Y = b6
cR:
	iQ = m.G1
	if iQ == 0 {
		goto cS
	}
	b8 = b5
cT:
	iR = m.G1
	if iR == 0 {
		goto cU
	}
	a9 = X
	ec = b8
cV:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(b7 == 1) != 0 {
		goto cW
	}
	ed = a9
cX:
	iV = m.G1
	if iV == 0 {
		goto cY
	}
q:
	iW = m.G1
	if iW == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i6 = m.G1
	if i6 == 1 {
		h = g
		i = d
		j = au
		k = a7
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 5
		goto a
	}
	ej = ei
	goto cL
cM:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 12
	iC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	iE = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	X = iD
	b5 = iE
	b6 = iF
	goto cN
s:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = eh
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ee
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = eg
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	ei = 0
	goto r
cO:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	b7 = iM
	goto cP
cQ:
	m.StepsLeft = b - 1
	iO = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		ee = X
		ef = b5
		eg = b6
		eh = 0
		goto s
	}
	Y = iO
	goto cR
cS:
	g2 = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = g2
	*(*int64)(unsafe.Add(a, uint32(Y))) = g2
	b8 = base.B2i32(X <= 0)
	goto cT
cU:
	if b8 != 0 {
		goto q
	}
	b9 = 2
	d4 = 3
	d5 = int32(uint32(X) >> (uint(d4) % 32))
	d6 = d5 | int32(uint32(int32(uint32(X)>>(uint(b9)%32))|X|d5)>>(uint(b9)%32))
	d7 = 4
	d8 = d6 | int32(uint32(d6)>>(uint(d7)%32))
	d9 = d8 | int32(uint32(d8)>>8)
	ea = int32(uint32(d9) >> 16)
	eb = (d9|ea)<<(uint(b9)%32) + d7
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	a9 = eb << (uint(d4) % 32)
	ec = ea
	goto cV
cW:
	ca = 1
	m.StepsLeft = b - 1
	iT = Fn4444(m, ca, a9)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == ca {
		ee = a9
		ef = ec
		eg = Y
		eh = ca
		goto s
	}
	ed = iT
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ed
	goto q
cZ:
	ei = Y
	goto r
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	eB = au
	eC = ba
	goto aH
az:
	i9 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bb = i9
	goto aA
aB:
	cc = 0
	jb = m.G1
	if jb == 2 {
		goto c0
	}
	Z = bb
	ce = cc
	cf = cc
c1:
	jj = m.G1
	if jj == 2 {
		goto c2
	}
	cg = cc
c3:
	jq = m.G1
	el = 0
	if base.B2i32(jq == el)|base.B2i32(cg == el) != 0 {
		goto c4
	}
	aa = cf
c5:
	jt = m.G1
	if jt == 0 {
		goto c6
	}
	ch = ce
c7:
	ju = m.G1
	if ju == 0 {
		goto c8
	}
	bc = Z
	eu = ch
c9:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(cg == 1) != 0 {
		goto da
	}
	ev = bc
db:
	jy = m.G1
	if jy == 0 {
		goto dc
	}
t:
	jz = m.G1
	if jz == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jJ = m.G1
	if jJ == 1 {
		h = g
		i = d
		j = bb
		k = am
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 6
		goto a
	}
	bd = eA
	goto aC
c0:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 12
	jf = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(cd)))
	jh = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	Z = jg
	ce = jh
	cf = ji
	goto c1
v:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ez
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ew
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ey
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 12
	eA = 0
	goto u
c2:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	cg = jp
	goto c3
c4:
	m.StepsLeft = b - 1
	jr = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		ew = Z
		ex = ce
		ey = cf
		ez = 0
		goto v
	}
	aa = jr
	goto c5
c6:
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = g3
	*(*int64)(unsafe.Add(a, uint32(aa))) = g3
	ch = base.B2i32(Z <= 0)
	goto c7
c8:
	if ch != 0 {
		goto t
	}
	ci = 2
	em = 3
	en = int32(uint32(Z) >> (uint(em) % 32))
	eo = en | int32(uint32(int32(uint32(Z)>>(uint(ci)%32))|Z|en)>>(uint(ci)%32))
	ep = 4
	eq = eo | int32(uint32(eo)>>(uint(ep)%32))
	er = eq | int32(uint32(eq)>>8)
	es = int32(uint32(er) >> 16)
	et = (er|es)<<(uint(ci)%32) + ep
	*(*int32)(unsafe.Add(a, uint32(aa))) = et
	bc = et << (uint(em) % 32)
	eu = es
	goto c9
da:
	cj = 1
	m.StepsLeft = b - 1
	jw = Fn4444(m, cj, bc)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == cj {
		ew = bc
		ex = eu
		ey = aa
		ez = cj
		goto v
	}
	ev = jw
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ev
	goto t
dd:
	eA = aa
	goto u
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bd
	be = w + 8
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn7947(m, am, 1793, be)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		h = g
		i = d
		j = be
		k = am
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 7
		goto a
	}
	goto aG
aI:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	jP = jO & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(jP)
	eD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = base.B2i32(eD == 0)
	aw = eD
	goto aJ
aK:
	eE = jQ
	goto aL
aM:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 8) != 0 {
		goto de
	}
	L = aw
df:
	jU = m.G1
	if jU == 0 {
		goto dg
	}
	N = av
	bf = J
dh:
	jW = m.G1
	if jW == 0 {
		goto di
	}
	cm = bf
dj:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(f == 9) != 0 {
		goto dk
	}
dl:
	cn = cm
w:
	jZ = m.G1
	if jZ == 0 {
		goto dm
	}
	cu = L
	cv = cn
dn:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 10) != 0 {
		goto do
	}
dp:
	e0 = N
	e1 = cu
	aE = cv
	goto aN
de:
	m.StepsLeft = b - 1
	jS = Fn4927(m, aw)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		h = g
		i = d
		j = av
		k = aw
		l = u
		n = c
		o = J
		p = x
		q = z
		r = A
		s = y
		t = 8
		goto a
	}
	L = jS
	goto df
dg:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	N = jV
	bf = base.B2i32(L == 0)
	goto dh
di:
	if bf != 0 {
		cn = bf
		goto w
	}
	cl = L & 3
	if cl != 0 {
		cn = cl
		goto w
	}
	cm = cl
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn4436(m, d, L)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		h = g
		i = d
		j = N
		k = L
		l = u
		n = c
		o = cm
		p = x
		q = z
		r = A
		s = y
		t = 9
		goto a
	}
	goto dl
dm:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = co
	j0 = base.B2i32(N == co)
	if N == co {
		ct = L
		goto x
	}
	eF = base.B2i32(N == L)
	if N == L {
		ct = eF
		goto x
	}
	cp = 0
	j1 = m.G0
	cq = j1 - 16
	m.G0 = cq
	eG = *(*int32)(unsafe.Add(a, _consts[49]))
	if eG == cp {
		goto dq
	}
	bg = eG
dr:
	if bg != 0 {
		goto ds
	}
dt:
	cs = bg
y:
	m.StepsLeft = b - 1
	j4 = Fn4417(m, cs)
	a = m.M
	b = m.StepsLeft
	eI = j4
du:
	ax = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if j6 != 0 {
		goto dv
	}
dw:
	qe = *(*int64)(unsafe.Add(a, uint32(ax+8)))
	j8 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	eJ = base.I32_wrap_i64(int64(uint64(qe*base.I64_extend_i32_u(N-j8)) >> 48))
	eK = int32(1) << (uint(eJ) % 32)
	eL = ax + int32(uint32(eJ)>>3)&8188 + 1596
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eK&eM == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM & int32(int64(eK)^int64(int32(-1)))
	j9 = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	eN = j9 + 512
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO - 1
g:
	m.G0 = cq + 16
	ct = eF
x:
	cu = ct
	cv = j0
	goto dn
dx:
	j5 = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	eI = j5
	goto du
dq:
	cr = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	if cr == 0 {
		cs = cp
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	if eH == 0 {
		cs = cp
		goto y
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eH+12)))
	bg = j2
	goto dr
ds:
	j3 = *(*int32)(unsafe.Add(a, _consts[52]))
	if j3 == 0 {
		goto dx
	}
	goto dt
dv:
	j7 = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if j7 != eI {
		goto g
	}
	goto dw
do:
	ay = 0
	kb = m.G1
	if kb == 2 {
		goto dy
	}
	cw = d
	aA = c
	eP = ay
	eQ = ay
	eR = ay
dz:
	kl = m.G1
	if kl == 2 {
		goto dA
	}
	bh = ay
dB:
	ks = m.G1
	if ks == 0 {
		goto dC
	}
	ab = eP
	cx = eQ
dD:
	kv = m.G1
	if kv == 0 {
		goto dE
	}
	cA = cx
	bi = eR
	eU = ay
dF:
	ky = m.G1
	if ky == 0 {
		goto dG
	}
	bj = cA
	aC = bi
dH:
	kz = m.G1
	eV = 0
	if base.B2i32(kz == eV)|base.B2i32(bh == eV) != 0 {
		goto dI
	}
	cB = bj
dJ:
	kC = m.G1
	if kC == 0 {
		eY = cB
		eZ = aC
		goto dK
	}
	bk = cB
	eW = aC
dL:
	kD = m.G1
	if kD != 0 {
		goto dM
	}
	bl = ab + 15
dN:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bh == 1) != 0 {
		goto dO
	}
dP:
	eY = bk
	eZ = bl
dK:
	kH = m.G1
	if kH == 0 {
		goto dQ
	}
dR:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(bh == 2) != 0 {
		goto dS
	}
d:
	kM = m.G1
	if kM == 0 {
		goto dT
	}
z:
	kW = m.G1
	if kW == 1 {
		h = g
		i = d
		j = N
		k = cu
		l = u
		n = c
		o = cv
		p = x
		q = z
		r = A
		s = y
		t = 10
		goto a
	}
	goto dp
dy:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 20
	kf = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = *(*int32)(unsafe.Add(a, uint32(az)))
	kh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(az)+16))
	cw = kg
	aA = kh
	eP = kk
	eQ = ki
	eR = kj
	goto dz
h:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = cE
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cw
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = ab
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 20
	goto z
dA:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bh = kr
	goto dB
dC:
	kt = m.G0
	eS = kt - 16
	m.G0 = eS
	ku = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	ab = eS
	cx = ku
	goto dD
dE:
	if cx != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if aB == 0 {
		goto d
	}
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+15)) = uint8(kw)
	if aB&3 != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cy&31 != 26 {
		goto i
	}
	if cy&127002 == 53274 {
		goto i
	}
	if cy&131072 != 0 {
		goto dU
	}
	eT = 1610612736
dV:
	cz = eT
dW:
	cA = cz
	bi = aB
	eU = base.B2i32(cz&67108864 == 0)
	goto dF
i:
	kx = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	cz = kx
	goto dW
dU:
	eT = 1879048193
	goto dV
dG:
	if eU != 0 {
		bk = cA
		eW = bi
		goto dL
	}
	bj = bi + 12
	aC = ab + 15
	goto dH
dI:
	m.StepsLeft = b - 1
	kA = Fn7449(m, bj, 4643, aC)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		cC = bj
		cD = aC
		cE = 0
		goto h
	}
	cB = kA
	goto dJ
dM:
	bl = eW
	goto dN
dO:
	m.StepsLeft = b - 1
	kF = Fn7381(m, bk, 4644, bl)
	a = m.M
	b = m.StepsLeft
	eX = 1
	kG = m.G1
	if kG == eX {
		cC = bk
		cD = bl
		cE = eX
		goto h
	}
	goto dP
dQ:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+15)))
	if kI != 1 {
		goto d
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kK = Fn8439(m, cw, aA)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cC = eY
		cD = eZ
		cE = 2
		goto h
	}
	goto d
dT:
	m.G0 = ab + 16
	goto z
aO:
	kY = *(*int32)(unsafe.Add(a, uint32(g+20)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+78))))
	cF = base.B2i32(kZ&2 == 0)
	T = kY
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	fn = e2
	an = aE
	cQ = e2 | 2
	goto a2
aR:
	if T != 0 {
		k2 = *(*int32)(unsafe.Add(a, uint32(T+4)))
		bm = k2
		goto aS
	}
	cP = 0
	fj = aE
	goto aZ
aT:
	cG = 0
	k4 = m.G1
	if k4 == 2 {
		goto dX
	}
	ac = bm
	cI = cG
	cJ = cG
dY:
	lc = m.G1
	if lc == 2 {
		goto dZ
	}
	cK = cG
d0:
	lj = m.G1
	e3 = 0
	if base.B2i32(lj == e3)|base.B2i32(cK == e3) != 0 {
		goto d1
	}
	ad = cJ
d2:
	lm = m.G1
	if lm == 0 {
		goto d3
	}
	cL = cI
d4:
	ln = m.G1
	if ln == 0 {
		goto d5
	}
	bn = ac
	fc = cL
d6:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(cK == 1) != 0 {
		goto d7
	}
	fd = bn
d8:
	lr = m.G1
	if lr == 0 {
		goto d9
	}
A:
	ls = m.G1
	if ls == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lC = m.G1
	if lC == 1 {
		h = g
		i = d
		j = bm
		k = T
		l = u
		n = c
		o = aE
		p = x
		q = z
		r = A
		s = y
		t = 11
		goto a
	}
	bo = fi
	goto aU
dX:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 12
	k8 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	la = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	ac = k9
	cI = la
	cJ = lb
	goto dY
C:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = fh
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = fe
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = fg
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 12
	fi = 0
	goto B
dZ:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	cK = li
	goto d0
d1:
	m.StepsLeft = b - 1
	lk = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		fe = ac
		ff = cI
		fg = cJ
		fh = 0
		goto C
	}
	ad = lk
	goto d2
d3:
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = g4
	*(*int64)(unsafe.Add(a, uint32(ad))) = g4
	cL = base.B2i32(ac <= 0)
	goto d4
d5:
	if cL != 0 {
		goto A
	}
	cM = 2
	e4 = 3
	e5 = int32(uint32(ac) >> (uint(e4) % 32))
	e6 = e5 | int32(uint32(int32(uint32(ac)>>(uint(cM)%32))|ac|e5)>>(uint(cM)%32))
	e7 = 4
	e8 = e6 | int32(uint32(e6)>>(uint(e7)%32))
	e9 = e8 | int32(uint32(e8)>>8)
	fa = int32(uint32(e9) >> 16)
	fb = (e9|fa)<<(uint(cM)%32) + e7
	*(*int32)(unsafe.Add(a, uint32(ad))) = fb
	bn = fb << (uint(e4) % 32)
	fc = fa
	goto d6
d7:
	cN = 1
	m.StepsLeft = b - 1
	lp = Fn4444(m, cN, bn)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == cN {
		fe = bn
		ff = fc
		fg = ad
		fh = cN
		goto C
	}
	fd = lp
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = fd
	goto A
ea:
	fi = ad
	goto B
aV:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bo
	bp = w + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn7947(m, T, 1794, bp)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		h = g
		i = d
		j = bo
		k = T
		l = u
		n = c
		o = bp
		p = x
		q = z
		r = A
		s = y
		t = 12
		goto a
	}
	goto aY
a0:
	fl = cP
	fm = T
	goto a1
a3:
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(cQ)
	fo = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ao = base.B2i32(fo == 0)
	aF = fo
	goto a4
a5:
	fp = lI
	goto a6
a7:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 13) != 0 {
		goto eb
	}
	cR = aF
ec:
	lM = m.G1
	if lM == 0 {
		O = cR
		goto bc
	}
	bq = cR
	goto a8
eb:
	m.StepsLeft = b - 1
	lK = Fn7967(m, aF)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		h = g
		i = d
		j = ao
		k = aF
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 13
		goto a
	}
	cR = lK
	goto ec
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bw = ao
	bx = bq
	goto e
ba:
	fq = 2
	br = 0
	lP = m.G1
	if lP == fq {
		goto ed
	}
	U = fq
	cS = br
	cT = br
	cU = br
ee:
	lY = m.G1
	if lY == 2 {
		goto ef
	}
	bt = br
eg:
	l9 = m.G1
	fr = 0
	if base.B2i32(l9 == fr)|base.B2i32(bt == fr) != 0 {
		goto eh
	}
	ae = cU
ei:
	mc = m.G1
	if mc == 0 {
		goto ej
	}
	cV = cS
	af = cT
ek:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(bt == 1) != 0 {
		goto el
	}
	fx = cV
em:
	mi = m.G1
	if mi == 0 {
		goto en
	}
	cW = fx
eo:
	mj = m.G1
	if mj == 0 {
		goto ep
	}
	bu = U
	fG = cW
	cY = af
eq:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(bt == 2) != 0 {
		goto er
	}
	fI = bu
es:
	mn = m.G1
	if mn == 0 {
		goto et
	}
D:
	mo = m.G1
	if mo == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	my = m.G1
	if my == 1 {
		h = g
		i = d
		j = ao
		k = bq
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 14
		goto a
	}
	fK = fJ
	goto bb
ed:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 16
	lT = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(bs)))
	lV = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	U = lU
	cS = lX
	cT = lV
	cU = lW
	goto ee
j:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = c3
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 4
	mu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = c2
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 16
	fJ = 0
	goto E
ef:
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	bt = l8
	goto eg
eh:
	fs = 0
	m.StepsLeft = b - 1
	ma = Fn4442(m, fs, 16, 18077568)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		cZ = U
		c0 = cS
		c1 = cT
		c2 = cU
		c3 = fs
		goto j
	}
	ae = ma
	goto ei
ej:
	ft = ae + 20
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	fu = md & 1
	if fu != 0 {
		goto ev
	}
	me = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = me
ew:
	cV = fu
	af = fv
	goto ek
ev:
	fv = ft
	goto ew
el:
	m.StepsLeft = b - 1
	mg = Fn6600(m, ae)
	a = m.M
	b = m.StepsLeft
	fw = 1
	mh = m.G1
	if mh == fw {
		cZ = U
		c0 = cV
		c1 = af
		c2 = ae
		c3 = fw
		goto j
	}
	fx = mg
	goto em
en:
	g5 = 0
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(af))) = g5
	cW = base.B2i32(U <= 0)
	goto eo
ep:
	if cW != 0 {
		goto D
	}
	cX = 2
	fy = 3
	fz = int32(uint32(U) >> (uint(fy) % 32))
	fA = fz | int32(uint32(int32(uint32(U)>>(uint(cX)%32))|U|fz)>>(uint(cX)%32))
	fB = 4
	fC = fA | int32(uint32(fA)>>(uint(fB)%32))
	fD = fC | int32(uint32(fC)>>8)
	fE = int32(uint32(fD) >> 16)
	fF = (fD|fE)<<(uint(cX)%32) + fB
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	bu = fF << (uint(fy) % 32)
	fG = fE
	cY = af + 12
	goto eq
er:
	fH = 1
	m.StepsLeft = b - 1
	ml = Fn4444(m, fH, bu)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == fH {
		cZ = bu
		c0 = fG
		c1 = cY
		c2 = ae
		c3 = 2
		goto j
	}
	fI = ml
	goto es
et:
	*(*int32)(unsafe.Add(a, uint32(cY))) = fI
	goto D
eu:
	fJ = ae
	goto E
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	mA = base.B2i32(O == 0)
	if O == 0 {
		bw = mA
		bx = O
		goto e
	}
	c4 = O & 3
	if c4 != 0 {
		bw = c4
		bx = O
		goto e
	}
	c5 = c4
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4436(m, d, O)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		h = g
		i = d
		j = c5
		k = O
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 15
		goto a
	}
	goto bg
bh:
	c6 = *(*int32)(unsafe.Add(a, uint32(g+44)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c6
	by = base.B2i32(c6 == 0)
	aG = c6
	goto bi
bj:
	if by != 0 {
		c9 = by
		goto k
	}
	c7 = aG & 3
	if c7 != 0 {
		c9 = c7
		goto k
	}
	c8 = c7
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4436(m, d, aG)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		h = g
		i = d
		j = c8
		k = aG
		l = u
		n = c
		o = an
		p = x
		q = z
		r = A
		s = y
		t = 16
		goto a
	}
	goto bm
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(g+56)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mI
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+78))))
	fL = mJ & 1
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+78)))
	mL = fL | mK&254
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(mL)
	da = base.B2i32(u == 0)
	fM = fL
	goto bo
bp:
	if da != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+40)))
	switch ap {
	case 0, 6:
		goto c
	default:
	}
	fN = ap + 12
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	if mN&4 != 0 {
		goto ex
	}
	fO = fN
ey:
	fP = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	mP = base.B2i32(fP == 0)
	if fP == 0 {
		goto c
	}
	fQ = mP
	fR = ap
	fS = 0
	C = fO
	D = ap + 4
	E = P + 68
	goto bq
ex:
	mO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = mO
	goto ey
bs:
	fV = *(*int32)(unsafe.Add(a, uint32(C+B<<2)))
	e = fV
	bB = base.B2i32(fV == 0)
	goto bt
bu:
	if bB != 0 {
		aT = bB
		aU = bz
		aV = bA
		aW = aH
		aX = V
		goto b
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	mS = base.B2i32(fW&1 == 0)
	if fW&1 == 0 {
		aT = mS
		aU = bz
		aV = bA
		aW = aH
		aX = V
		goto b
	}
	fX = e + 96
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	aI = fY
	Q = fX
	bC = base.B2i32(fY == 0)
	goto bv
bw:
	if bC != 0 {
		aM = aI
		aN = bC
		aq = aH
		goto f
	}
	mU = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = mU
	ag = w + 8
	goto bx
by:
	m.StepsLeft = b - 1
	mW = Fn7433(m, aI, aJ, ag)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		h = e
		i = aI
		j = B
		k = Q
		l = aJ
		n = c
		o = C
		p = ag
		q = D
		r = E
		s = V
		t = 17
		goto a
	}
	bD = mW
	goto bz
bA:
	mZ = base.B2i32(bD == 0)
	if bD == 0 {
		aM = mZ
		aN = aJ
		aq = ag
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m0 = base.B2i32(aK == 0)
	if aK == 0 {
		aM = aK
		aN = m0
		aq = ag
		goto f
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	bE = m2
	bF = m1
	goto bB
bC:
	m4 = m.G1
	if m4 == 2 {
		goto ez
	}
	bG = bE
	aL = bF
eA:
	nb = m.G1
	if nb == 2 {
		goto eB
	}
	db = 0
eC:
	f0 = 1
	ni = m.G1
	nj = m.G1
	if nj != 0 {
		goto eD
	}
	f1 = aL
eE:
	if f1 != 0 {
		goto eF
	}
	f2 = ni
eG:
	dc = 0
	nk = m.G1
	if base.B2i32(nk == dc)|base.B2i32(db == dc) != 0 {
		goto eH
	}
	f3 = dc
eI:
	if f3 != 0 {
		goto eJ
	}
eK:
	nm = m.G1
	nn = m.G1
	if nn != 0 {
		goto eL
	}
	f4 = base.B2i32(bG == 0)
eM:
	if f4 != 0 {
		goto eN
	}
	f5 = 1
eO:
	if f5 != 0 {
		goto eP
	}
F:
	nz = m.G1
	if nz == 1 {
		h = e
		i = bE
		j = B
		k = Q
		l = bF
		n = c
		o = C
		p = ag
		q = D
		r = E
		s = V
		t = 18
		goto a
	}
	goto bD
ez:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 8
	m8 = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	bG = na
	aL = m9
	goto eA
G:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = f7
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = aL
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = bG
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 8
	goto F
eB:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 4
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	db = nh
	goto eC
eD:
	f1 = f0
	goto eE
eF:
	f2 = f0
	goto eG
eH:
	f3 = f2
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn7961(m, aL, 4694)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f7 = 0
		goto G
	}
	goto eK
eL:
	f4 = aL
	goto eM
eN:
	f5 = nm
	goto eO
eP:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(db == 1) != 0 {
		goto eQ
	}
eR:
	goto F
eQ:
	m.StepsLeft = b - 1
	Fn7961(m, bG, 4695)
	a = m.M
	b = m.StepsLeft
	f6 = 1
	np = m.G1
	if np == f6 {
		f7 = f6
		goto G
	}
	goto eR
bE:
	f9 = 1
	m.StepsLeft = b - 1
	nB = Fn4444(m, f9, 80)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == f9 {
		h = e
		i = aM
		j = B
		k = Q
		l = aN
		n = c
		o = C
		p = aq
		q = D
		r = E
		s = V
		t = 19
		goto a
	}
	v = nB
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dd = base.B2i32(nE&1 == 0)
	goto bH
bI:
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if de != 0 {
		dh = de
		goto bO
	}
	df = de
	goto bJ
bK:
	nH = m.G1
	if nH == 2 {
		goto eS
	}
	bH = 1
eT:
	nO = m.G1
	nP = m.G1
	if nP == 2 {
		goto eU
	}
	ga = 0
eV:
	if base.B2i32(nO == 0)|base.B2i32(ga == 0) != 0 {
		goto eW
	}
	gb = bH
eX:
	nY = m.G1
	if nY == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	n9 = m.G1
	if n9 == 1 {
		h = e
		i = v
		j = B
		k = Q
		l = df
		n = c
		o = C
		p = aq
		q = D
		r = E
		s = V
		t = 20
		goto a
	}
	dg = gd
	goto bL
eS:
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK - 4
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	bH = nN
	goto eT
eZ:
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = 0
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	gc = 4
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 + gc
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = bH
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + gc
	gd = 0
	goto H
eU:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	ga = nV
	goto eV
eW:
	m.StepsLeft = b - 1
	nW = Fn7421(m, 18076176, bH)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		goto eZ
	}
	gb = nW
	goto eX
eY:
	gd = gb
	goto H
bM:
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	goto bN
bP:
	oc = *(*int32)(unsafe.Add(a, uint32(dh+12)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	od = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if od&1 != 0 {
		goto e0
	}
	ge = 0
e1:
	of = *(*int32)(unsafe.Add(a, uint32(P)))
	bI = of
	ar = ge
	G = oc
	H = w + 8
	goto bQ
e0:
	oe = *(*int32)(unsafe.Add(a, uint32(Q)))
	ge = oe
	goto e1
bR:
	m.StepsLeft = b - 1
	oh = Fn7446(m, ar, bI, 1792, H)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		h = e
		i = v
		j = B
		k = bI
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 21
		goto a
	}
	di = oh
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4513(m, e)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		h = e
		i = v
		j = B
		k = di
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 22
		goto a
	}
	goto bU
bV:
	om = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = om
	goto bW
bX:
	m.StepsLeft = b - 1
	oo = Fn7436(m, bJ, e, 0)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		h = e
		i = v
		j = B
		k = bJ
		l = ar
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 23
		goto a
	}
	gf = oo
	goto bY
bZ:
	or = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = or
	os = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	gg = os & 12
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(v)+78)))
	gh = gg | ot&243
	*(*uint8)(unsafe.Add(a, uint32(v)+78)) = uint8(gh)
	bK = base.B2i32(gg != 4)
	aO = gh
	goto b0
b1:
	if bK != 0 {
		gQ = bK
		gR = aO
		goto cf
	}
	ov = *(*int32)(unsafe.Add(a, uint32(e+32)))
	aP = ov
	goto b2
b3:
	gi = ow
	goto b4
b5:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(f == 24) != 0 {
		goto e2
	}
	bN = aP
e3:
	o7 = m.G1
	if o7 == 0 {
		goto e4
	}
	aj = bN
	goto b6
e2:
	bL = 0
	oy = m.G1
	if oy == 2 {
		goto e5
	}
	ah = bL
	dk = bL
	dl = bL
e6:
	oG = m.G1
	if oG == 2 {
		goto e7
	}
	dm = bL
e8:
	oN = m.G1
	gj = 0
	if base.B2i32(oN == gj)|base.B2i32(dm == gj) != 0 {
		goto e9
	}
	ai = dl
fa:
	oQ = m.G1
	if oQ == 0 {
		goto fb
	}
	dn = dk
fc:
	oR = m.G1
	if oR == 0 {
		goto fd
	}
	bM = ah
	gt = dn
fe:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(dm == 1) != 0 {
		goto ff
	}
	gu = bM
fg:
	oV = m.G1
	if oV == 0 {
		goto fh
	}
I:
	oW = m.G1
	if oW == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o6 = m.G1
	if o6 == 1 {
		h = e
		i = v
		j = B
		k = aP
		l = aO
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 24
		goto a
	}
	bN = gz
	goto e3
e5:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 12
	oC = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(dj)))
	oE = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	ah = oD
	dk = oE
	dl = oF
	goto e6
K:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = gy
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = gv
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = gx
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 12
	gz = 0
	goto J
e7:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	dm = oM
	goto e8
e9:
	m.StepsLeft = b - 1
	oO = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		gv = ah
		gw = dk
		gx = dl
		gy = 0
		goto K
	}
	ai = oO
	goto fa
fb:
	g6 = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = g6
	*(*int64)(unsafe.Add(a, uint32(ai))) = g6
	dn = base.B2i32(ah <= 0)
	goto fc
fd:
	if dn != 0 {
		goto I
	}
	do = 2
	gk = 3
	gl = int32(uint32(ah) >> (uint(gk) % 32))
	gm = gl | int32(uint32(int32(uint32(ah)>>(uint(do)%32))|ah|gl)>>(uint(do)%32))
	gn = 4
	gp = gm | int32(uint32(gm)>>(uint(gn)%32))
	gq = gp | int32(uint32(gp)>>8)
	gr = int32(uint32(gq) >> 16)
	gs = (gq|gr)<<(uint(do)%32) + gn
	*(*int32)(unsafe.Add(a, uint32(ai))) = gs
	bM = gs << (uint(gk) % 32)
	gt = gr
	goto fe
ff:
	dp = 1
	m.StepsLeft = b - 1
	oT = Fn4444(m, dp, bM)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == dp {
		gv = bM
		gw = gt
		gx = ai
		gy = dp
		goto K
	}
	gu = oT
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = gu
	goto I
fi:
	gz = ai
	goto J
e4:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bN
	dA = bN
	dB = aO
	goto l
b7:
	o9 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	bO = o9
	goto b8
b9:
	dr = 0
	pb = m.G1
	if pb == 2 {
		goto fj
	}
	ak = bO
	dt = dr
	du = dr
fk:
	pj = m.G1
	if pj == 2 {
		goto fl
	}
	dv = dr
fm:
	pq = m.G1
	gA = 0
	if base.B2i32(pq == gA)|base.B2i32(dv == gA) != 0 {
		goto fn
	}
	al = du
fo:
	pt = m.G1
	if pt == 0 {
		goto fp
	}
	dw = dt
fq:
	pu = m.G1
	if pu == 0 {
		goto fr
	}
	bP = ak
	gJ = dw
fs:
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(dv == 1) != 0 {
		goto ft
	}
	gK = bP
fu:
	py = m.G1
	if py == 0 {
		goto fv
	}
L:
	pz = m.G1
	if pz == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	pJ = m.G1
	if pJ == 1 {
		h = e
		i = v
		j = B
		k = aj
		l = bO
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 25
		goto a
	}
	bQ = gP
	goto ca
fj:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 12
	pf = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(ds)))
	ph = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	ak = pg
	dt = ph
	du = pi
	goto fk
N:
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = gO
	pC = m.G2
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = pE + 4
	pF = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gL
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = gN
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 12
	gP = 0
	goto M
fl:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 4
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	dv = pp
	goto fm
fn:
	m.StepsLeft = b - 1
	pr = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		gL = ak
		gM = dt
		gN = du
		gO = 0
		goto N
	}
	al = pr
	goto fo
fp:
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = g7
	*(*int64)(unsafe.Add(a, uint32(al))) = g7
	dw = base.B2i32(ak <= 0)
	goto fq
fr:
	if dw != 0 {
		goto L
	}
	dx = 2
	gB = 3
	gC = int32(uint32(ak) >> (uint(gB) % 32))
	gD = gC | int32(uint32(int32(uint32(ak)>>(uint(dx)%32))|ak|gC)>>(uint(dx)%32))
	gE = 4
	gF = gD | int32(uint32(gD)>>(uint(gE)%32))
	gG = gF | int32(uint32(gF)>>8)
	gH = int32(uint32(gG) >> 16)
	gI = (gG|gH)<<(uint(dx)%32) + gE
	*(*int32)(unsafe.Add(a, uint32(al))) = gI
	bP = gI << (uint(gB) % 32)
	gJ = gH
	goto fs
ft:
	dy = 1
	m.StepsLeft = b - 1
	pw = Fn4444(m, dy, bP)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == dy {
		gL = bP
		gM = gJ
		gN = al
		gO = dy
		goto N
	}
	gK = pw
	goto fu
fv:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = gK
	goto L
fw:
	gP = al
	goto M
cb:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bQ
	aQ = w + 8
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn7947(m, aj, 1793, aQ)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		h = e
		i = v
		j = B
		k = aj
		l = aQ
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 26
		goto a
	}
	goto ce
cg:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = gS
	gT = gS
	goto ch
ci:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = pQ
	dC = *(*int32)(unsafe.Add(a, uint32(e+60)))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = dC
	aR = dC
	bR = base.B2i32(dC == 0)
	goto cj
ck:
	if bR != 0 {
		aS = bR
		goto m
	}
	dD = aR & 3
	if dD != 0 {
		aS = dD
		goto m
	}
	dE = dD
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4436(m, e, aR)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		h = e
		i = v
		j = B
		k = aR
		l = dE
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 27
		goto a
	}
	goto cn
co:
	dF = *(*int32)(unsafe.Add(a, uint32(e+68)))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = dF
	bS = base.B2i32(dF == 0)
	as = dF
	goto cp
cq:
	if bS != 0 {
		bT = bS
		goto n
	}
	dG = as & 3
	if dG != 0 {
		bT = dG
		goto n
	}
	dH = dG
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4436(m, e, as)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		h = e
		i = dH
		j = B
		k = as
		l = aS
		n = c
		o = C
		p = G
		q = D
		r = E
		s = H
		t = 28
		goto a
	}
	goto ct
cu:
	if G != 0 {
		aT = bT
		aU = as
		aV = aS
		aW = G
		aX = H
		goto b
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(e)))
	R = pZ
	gU = G
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = R & -16385
	p0 = base.B2i32(bU == R)
	if bU == R {
		aT = R
		aU = p0
		aV = bU
		aW = gU
		aX = H
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	gV = base.B2i32(W == R)
	if W == R {
		goto fy
	}
	gW = W
fz:
	*(*int32)(unsafe.Add(a, uint32(e))) = gW
	p1 = base.B2i32(R != W)
	if R != W {
		R = W
		gU = gV
		goto fx
	}
	gX = W
	gY = W
	gZ = p1
	g0 = gV
	goto cv
fy:
	gW = bU
	goto fz
cw:
	dI = B + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	p3 = base.B2i32(uint32(dI) < uint32(g1))
	if uint32(dI) < uint32(g1) {
		fT = p3
		fU = aT
		B = dI
		bz = aU
		bA = aV
		aH = aW
		V = aX
		goto br
	}
	goto c
cx:
	m.G0 = w + 16
	m.StepsLeft = b
	return c
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, iD, iE, iF, iG, iH, P, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var iR, iS, B, e, u, aS, aT, aU, fR, aV, fS, aD, as, iT, iU, iV int32
	var iW, iX, iY, iZ, f, i0, i1, fT, bH, c, i2, fU, fV, i3, fW, dV int32
	var K, bI, at, dW, i4, aW, fX, dX, dY, dZ, i5, fY, i6, i7, fZ, f0 int32
	var i8, bJ, d0, i9, f1, bK, ja, d1, aE, A, x, jb, aX, f2, d2, d3 int32
	var d4, jc, f3, jd, je, f4, f5, jf, jg, f6, jh, E, ji, aY, f7, d5 int32
	var d6, d7, jj, jk, jl, f8, L, jm, jn, f9, jo, bL, G, jp, jq, ga int32
	var jr, aZ, gb, d8, js, d9, jt, ju, jv, jw, jx, bM, jy, jz, jA, jB int32
	var aF, au, gc, gd, jC, jD, jE, jF, jG, jH, jI, a0, jJ, jK, ge, Q int32
	var bN, jL, gf, jM, gg, jN, jO, ea, jP, Y, jQ, a1, jR, jS, jT, jU int32
	var gh, jV, eb, jW, a2, jX, bO, bP, jY, jZ, j0, j1, j2, bQ, j3, gi int32
	var j4, j5, gj, ec, j6, bR, bS, bT, bU, j7, j8, j9, ka, kb, kc, bV int32
	var kd, ke, kf, gk, kg, ed, kh, ee, ki, kj, kk, ef, kl, eg, km, kn int32
	var ko, eh, kp, bW, kq, bX, kr, ks, kt, ku, kv, kw, bY, kx, ky, kz int32
	var kA, bZ, ei, ej, ek, kB, kC, kD, kE, kF, kG, kH, kI, gl, gm, kJ int32
	var kK, gn, kL, kM, kN, kO, kP, kQ, kR, b0, kS, kT, kU, gp, kV, gq int32
	var aG, kW, kX, kY, D, kZ, b1, k0, k1, b2, k2, gr, k3, k4, k5, k6 int32
	var k7, el, k8, k9, la, a3, em, gs, lb, lc, ld, le, lf, lg, lh, gt int32
	var li, a4, lj, gu, gv, lk, ll, b3, lm, gw, ln, lo, b4, lp, lq, lr int32
	var ls, lt, lu, en, lv, lw, lx, eo, ly, b5, lz, lA, gx, gy, lB, lC int32
	var gz, gA, lD, lE, b6, lF, gB, lG, lH, lI, lJ, lK, ep, lL, lM, lN int32
	var a5, eq, gC, lO, lP, lQ, lR, lS, lT, lU, gD, lV, a6, lW, gE, gF int32
	var lX, lY, b7, lZ, gG, l3, l4, b8, l5, l6, l7, l8, l9, ma, er, mb int32
	var mc, md, es, me, b9, mf, mg, mh, et, aH, mi, ca, mj, mk, ml, mm int32
	var mn, mo, cb, mp, mq, mr, ms, cc, eu, ev, ew, mt, mu, mv, mw, mx int32
	var my, mz, mA, gH, gI, mB, mC, gJ, mD, mE, mF, mG, mH, mI, mJ, cd int32
	var mK, mL, mM, gK, mN, av, mO, ex, gL, gM, gN, aI, aJ, mP, mQ, ey int32
	var mR, mS, mT, mU, mV, gO, mW, mX, ce, gP, mY, mZ, m0, m1, m2, m3 int32
	var m4, gQ, m5, m6, ez, m7, gR, m8, m9, gS, na, nb, nc, nd, ne, nf int32
	var ng, gT, nh, ni, nj, gU, nk, eA, nl, a7, a8, a9, ba, bb, bc, bd int32
	var nm, nn, no, eB, eC, eD, eE, eF, eG, eH, np, nq, cf, nr, ns, nt int32
	var gV, eI, eJ, cg, eK, eL, eM, eN, nu, nv, ch, nw, nx, ny, v, ci int32
	var F, w, d, J, t, ai, nz, cj, nA, nB, gW, nC, be, gX, eO, nD int32
	var nE, nF, eP, nG, eQ, nH, nI, nJ, eR, nK, eS, nL, nM, nN, eT, nO int32
	var ck, nP, cl, nQ, nR, nS, nT, nU, nV, cm, nW, nX, nY, nZ, cn, eU int32
	var eV, eW, n0, n1, n2, n3, n4, n5, n6, n7, gY, gZ, n8, n9, g0, oa int32
	var ob, oc, od, oe, of, og, co, oh, oi, oj, g1, ok, g2, N, ol, cp int32
	var om, on, g3, oo, bf, g4, cq, op, eX, oq, or, os, ot, ou, cr, ov int32
	var ow, ox, oy, aK, aw, g5, g6, oz, oA, oB, oC, oD, oE, oF, bg, oG int32
	var oH, g7, R, cs, oI, g8, oJ, g9, oK, oL, eY, oM, Z, oN, bh, oO int32
	var oP, oQ, oR, ha, oS, eZ, oT, bi, oU, ct, cu, oV, oW, oX, oY, oZ int32
	var cv, o0, hb, o1, o2, hc, e0, o3, cw, cx, cy, cz, o4, o5, o6, o7 int32
	var o8, o9, cA, pa, pb, pc, hd, pd, e1, pe, cB, cC, pf, pg, ph, e2 int32
	var pi, cD, cE, pj, pk, pl, e3, pm, aL, bj, pn, cF, po, pp, pq, pr int32
	var ps, pt, cG, pu, pv, pw, px, cH, e4, e5, e6, py, pz, pA, pB, pC int32
	var pD, pE, pF, he, hf, pG, pH, hg, pI, pJ, pK, pL, pM, pN, pO, cI int32
	var pP, pQ, pR, hh, pS, hi, bk, C, bl, pT, pU, hj, hk, e7, y, z int32
	var pV, cJ, e8, e9, pW, pX, pY, hl, pZ, p0, fa, p1, bm, H, p2, hm int32
	var p3, p4, p5, cK, p6, p7, cL, p8, p9, hn, qa, bn, ho, bo, qb, fb int32
	var qc, qd, qe, qf, qg, cM, qh, qi, qj, qk, aM, ax, hp, hq, ql, qm int32
	var qn, qo, qp, qq, qr, bp, qs, qt, hr, S, cN, qu, hs, qv, ht, qw int32
	var qx, fc, qy, aa, qz, bq, qA, qB, qC, qD, hu, qE, fd, qF, br, qG int32
	var cO, cP, qH, qI, qJ, qK, qL, cQ, qM, hv, qN, qO, hw, fe, qP, cR int32
	var cS, cT, cU, qQ, qR, qS, qT, qU, qV, cV, qW, qX, qY, hx, qZ, cW int32
	var q0, bs, cX, q1, q2, q3, cY, q4, bt, cZ, q5, q6, q7, c0, q8, c1 int32
	var aN, q9, aO, ra, rb, rc, rd, re, rf, c2, rg, rh, ri, rj, c3, ff int32
	var fg, fh, rk, rl, rm, rn, ro, rp, rq, rr, hy, hz, rs, rt, hA, ru int32
	var rv, rw, rx, ry, rz, rA, c4, rB, rC, rD, hB, rE, c5, rF, fi, bu int32
	var rG, hC, fj, rH, fk, rI, rJ, rK, rL, rM, c6, rN, rO, rP, rQ, aP int32
	var ay, hD, hE, rR, rS, rT, rU, rV, rW, rX, bv, rY, rZ, hF, T, c7 int32
	var r0, hG, r1, hH, r2, r3, fl, r4, ab, r5, bw, r6, r7, r8, r9, hI int32
	var sa, fm, sb, bx, sc, c8, c9, sd, se, sf, sg, sh, da, si, hJ, sj int32
	var sk, hK, fn, sl, db, dc, dd, de, sm, sn, so, sp, sq, sr, df, ss int32
	var st, su, hL, sv, hM, az, I, O, sw, hN, dg, ac, sx, sy, hO, hP int32
	var hQ, fo, fp, sz, sA, sB, hR, dh, aA, sC, sD, sE, fq, sF, fr, di int32
	var ad, sG, sH, sI, sJ, hS, U, sK, hT, dj, sL, hU, sM, sN, sO, sP int32
	var sQ, hV, sR, sS, dk, hW, sT, sU, sV, sW, sX, sY, sZ, hX, s0, s1 int32
	var fs, s2, hY, s3, s4, hZ, s5, s6, s7, s8, s9, ta, tb, h0, tc, td int32
	var te, h1, tf, aj, tg, th, ti, dl, tj, ft, tk, tl, tm, tn, to, dm int32
	var tp, tq, tr, ts, aQ, aB, h2, h3, tt, tu, tv, tw, tx, ty, tz, by int32
	var tA, tB, h4, V, dn, tC, h5, tD, h6, tE, tF, fu, tG, ae, tH, bz int32
	var tI, tJ, tK, tL, h7, tM, fv, tN, bA, tO, do, dp, tP, tQ, tR, tS int32
	var tT, dq, tU, h8, tV, tW, h9, fw, tX, dr, ds, dt, du, tY, tZ, t0 int32
	var t1, t2, t3, dv, t4, t5, t6, ia, t7, fx, t8, t9, dw, ib, dx, bB int32
	var dy, ua, fy, ub, uc, ud, ue, uf, dz, ug, uh, ui, uj, aR, aC, ic int32
	var id, uk, ul, um, un, uo, up, uq, bC, ur, us, ie, W, dA, ut, ig int32
	var uu, ih, uv, uw, fz, ux, af, uy, bD, uz, uA, uB, uC, ii, uD, fA int32
	var uE, bE, uF, dB, dC, uG, uH, uI, uJ, uK, dD, uL, ij, uM, uN, ik int32
	var fB, uO, dE, dF, dG, dH, uP, uQ, uR, uS, uT, uU, dI, uV, uW, uX int32
	var il, uY, bF, uZ, u0, u1, fC, u2, fD, im, in, io, ip, u3, iq, ak int32
	var al, am, ah, an, ao, ap, aq, ar, u4, fE, fF, dJ, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, u5, u6, u7, bG, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, u8, fP, u9, va, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, vb, vc, fQ, vd, ve, vf, g, h, i, j, k, l int32
	var n, o, p, q, r, s, vg, vh, vi, vj, vk, vl, X, vm, vn, vo int32
	ag = 0
	iD = m.G1
	if iD == 2 {
		goto ab
	}
	B = l0
	e = l1
	u = l2
	aS = ag
	aT = ag
	aU = ag
	fR = ag
	aV = ag
	fS = ag
	aD = ag
	as = ag
ac:
	iT = m.G1
	if iT == 2 {
		goto ad
	}
	f = ag
ae:
	i0 = m.G1
	if i0 == 0 {
		goto af
	}
	bH = fR
	c = fS
ag:
	i2 = m.G1
	if i2 == 0 {
		goto ah
	}
	K = aS
	bI = aU
	at = bH
	dW = aV
ai:
	i4 = m.G1
	if i4 == 0 {
		goto aj
	}
	dY = aT
	dZ = dW
ak:
	i5 = m.G1
	fY = 0
	if base.B2i32(i5 == fY)|base.B2i32(f == fY) != 0 {
		goto al
	}
am:
	i7 = m.G1
	if i7 == 0 {
		goto an
	}
	fZ = dY
	f0 = dZ
ao:
	i8 = m.G1
	if i8 == 0 {
		goto ap
	}
	d1 = fZ
	aE = bI
	A = f0
	x = aD
aq:
	jb = m.G1
	if jb == 0 {
		goto ar
	}
	d3 = d1
	d4 = as
as:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 1) != 0 {
		goto at
	}
au:
	je = m.G1
	if je == 0 {
		goto av
	}
	f4 = d3
	f5 = d4
aw:
	jf = m.G1
	if jf == 0 {
		goto ax
	}
	E = f4
ay:
	ji = m.G1
	if ji == 0 {
		goto az
	}
	d6 = at
	d7 = f5
aA:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
aC:
	jl = m.G1
	if jl == 0 {
		goto aD
	}
	f8 = d6
	L = d7
aE:
	jm = m.G1
	if jm == 0 {
		goto aF
	}
	bL = aE
	G = f8
aG:
	jp = m.G1
	if jp == 0 {
		goto aH
	}
	d8 = bL
aI:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(f == 3) != 0 {
		goto aJ
	}
	ed = d8
aK:
	kh = m.G1
	if kh == 0 {
		aG = ed
		goto k
	}
	ee = ed
aL:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 4) != 0 {
		goto aM
	}
	ef = ee
aN:
	kl = m.G1
	if kl == 0 {
		aG = ef
		goto k
	}
	eg = ef
aO:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(f == 5) != 0 {
		goto aP
	}
	eh = eg
aQ:
	kp = m.G1
	if kp == 0 {
		aG = eh
		goto k
	}
	bW = eh
l:
	kq = m.G1
	if kq != 0 {
		goto aR
	}
	bX = c + 12
aS:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 6) != 0 {
		goto aT
	}
	gq = bX
aU:
	aG = gq
k:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(f == 7) != 0 {
		goto aV
	}
	D = aG
aW:
	kZ = m.G1
	if kZ != 0 {
		goto aX
	}
	b1 = base.B2i32(D&1 == 0)
aY:
	k0 = m.G1
	if k0 == 0 {
		goto aZ
	}
	b2 = b1
a0:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(f == 8) != 0 {
		goto a1
	}
	b5 = b2
a2:
	lz = m.G1
	if lz == 0 {
		goto a3
	}
	gy = b5
a4:
	lB = m.G1
	if lB == 0 {
		goto a5
	}
	b6 = gy
a6:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(f == 9) != 0 {
		goto a7
	}
	b9 = b6
a8:
	mf = m.G1
	if mf == 0 {
		goto a9
	}
	aH = b9
c:
	mi = m.G1
	if mi == 0 {
		goto ba
	}
	ca = aH
bb:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
	av = ca
bd:
	mO = m.G1
	if mO == 0 {
		goto be
	}
	gM = av
	gN = L
bf:
	aI = gM
	aJ = gN
D:
	mP = m.G1
	if mP|B == 0 {
		goto bg
	}
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(f == 11) != 0 {
		goto bh
	}
	eA = E
bi:
	nl = m.G1
	if nl == 0 {
		ak = B
		al = u
		am = aI
		ah = eA
		an = D
		ao = G
		ap = A
		aq = x
		ar = aJ
		goto b
	}
	a7 = aI
	a8 = eA
	a9 = D
	ba = G
	bb = A
	bc = x
	bd = aJ
m:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(f == 12) != 0 {
		goto bj
	}
bk:
	no = m.G1
	if no == 0 {
		goto bl
	}
	eB = a7
	eC = a8
	eD = a9
	eE = ba
	eF = bb
	eG = bc
	eH = bd
bm:
	np = m.G1
	if np == 0 {
		goto bn
	}
	cf = B
bo:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(f == 13) != 0 {
		goto bp
	}
bq:
	nt = m.G1
	if nt == 0 {
		goto br
	}
	gV = cf
	eI = eB
	eJ = eC
	cg = eD
	eK = eE
	eL = eF
	eM = eG
	eN = eH
bs:
	nu = m.G1
	if nu == 0 {
		goto bt
	}
	ch = gV
bu:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(f == 14) != 0 {
		goto bv
	}
bw:
	ny = m.G1
	if ny == 0 {
		goto bx
	}
	v = ch
	ci = eI
	F = eJ
	w = cg
	d = eK
	J = eL
	t = eM
	ai = eN
n:
	nz = m.G1
	if nz == 0 {
		goto by
	}
	cj = ci
bz:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	eO = cj
bB:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(f == 15) != 0 {
		goto bC
	}
	eP = eO
bD:
	nG = m.G1
	if nG == 0 {
		N = eP
		goto o
	}
	eQ = eP
bE:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(f == 16) != 0 {
		goto bF
	}
	eR = eQ
bG:
	nK = m.G1
	if nK == 0 {
		N = eR
		goto o
	}
	eS = eR
bH:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(f == 17) != 0 {
		goto bI
	}
	eT = eS
bJ:
	nO = m.G1
	if nO == 0 {
		N = eT
		goto o
	}
	ck = eT
p:
	nP = m.G1
	if nP != 0 {
		goto bK
	}
	cl = c + 12
bL:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 18) != 0 {
		goto bM
	}
	g2 = cl
bN:
	N = g2
o:
	ol = m.G1
	if ol == 0 {
		goto bO
	}
	cp = ai
bP:
	om = m.G1
	if om == 0 {
		goto bQ
	}
	cq = cp
bR:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(f == 19) != 0 {
		goto bS
	}
	e1 = F
bT:
	pe = m.G1
	if pe == 0 {
		bk = N
		C = e1
		bl = cq
		goto q
	}
	cB = e1
	cC = cq
bU:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(f == 20) != 0 {
		goto bV
	}
	e2 = cB
bW:
	pi = m.G1
	if pi == 0 {
		bk = N
		C = e2
		bl = cC
		goto q
	}
	cD = e2
	cE = cC
bX:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(f == 21) != 0 {
		goto bY
	}
	e3 = cD
bZ:
	pm = m.G1
	if pm == 0 {
		bk = N
		C = e3
		bl = cE
		goto q
	}
	aL = e3
	bj = cE
r:
	pn = m.G1
	if pn != 0 {
		goto b0
	}
	cF = c + 12
b1:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(f == 22) != 0 {
		goto b2
	}
	hi = aL
b3:
	bk = cF
	C = hi
	bl = bj
q:
	pT = m.G1
	if pT == 0 {
		goto b4
	}
	e7 = u
	y = bk
	z = bl
b5:
	pV = m.G1
	if pV == 0 {
		goto b6
	}
	e9 = e7
b7:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(f == 23) != 0 {
		goto b8
	}
b9:
	pY = m.G1
	if pY == 0 {
		goto ca
	}
	hl = e9
cb:
	pZ = m.G1
	if pZ == 0 {
		goto cc
	}
	bm = hl
	H = J
cd:
	p2 = m.G1
	if bm != 0 {
		goto ce
	}
	hm = 1
cf:
	if hm == 0 {
		fi = bm
		bu = C
		goto E
	}
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(f == 24) != 0 {
		goto cg
	}
	cK = bm
ch:
	p6 = m.G1
	if p6 == 0 {
		goto ci
	}
	cL = cK
cj:
	p8 = m.G1
	if p8 == 0 {
		goto ck
	}
	bo = cL
cl:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(f == 25) != 0 {
		goto cm
	}
	cW = C
cn:
	q0 = m.G1
	if q0 == 0 {
		goto co
	}
	bs = bo
	cX = cW
cp:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 26) != 0 {
		goto cq
	}
	cY = cX
cr:
	q4 = m.G1
	if q4 == 0 {
		goto cs
	}
	bt = bs
	cZ = cY
ct:
	q5 = m.G1
	if base.B2i32(q5 == 0)|base.B2i32(f == 27) != 0 {
		goto cu
	}
	c0 = cZ
cv:
	q8 = m.G1
	if q8 == 0 {
		goto cw
	}
	c1 = bt
	aN = c0
s:
	q9 = m.G1
	if q9 != 0 {
		goto cx
	}
	aO = c + 12
cy:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(f == 28) != 0 {
		goto cz
	}
	c5 = aN
cA:
	rF = m.G1
	if rF == 0 {
		goto cB
	}
	fi = aO
	bu = c5
E:
	rG = m.G1
	if rG == 0 {
		goto cC
	}
	fj = fi
cD:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(f == 29) != 0 {
		goto cE
	}
	hM = w
cF:
	az = fj
	I = bu
	O = hM
d:
	sw = m.G1
	if sw == 0 {
		goto cG
	}
	dg = v
	ac = az
cH:
	sx = m.G1
	if sx == 0 {
		goto cI
	}
	fp = dg
cJ:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(f == 30) != 0 {
		goto cK
	}
	hR = ac
cL:
	dh = fp
	aA = hR
F:
	sC = m.G1
	if base.B2i32(sC == 0)|base.B2i32(f == 31) != 0 {
		goto cM
	}
	fq = dh
cN:
	sF = m.G1
	if sF == 0 {
		goto cO
	}
	di = fq
	ad = H
cP:
	sG = m.G1
	if sG|di == 0 {
		U = ad >> 1
		goto cQ
	}
	sH = m.G1
	if base.B2i32(sH == 0)|base.B2i32(f == 32) != 0 {
		goto cR
	}
	hS = aA
cS:
	U = hS
cQ:
	sK = m.G1
	if sK == 0 {
		goto cT
	}
	dj = di
cU:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(f == 33) != 0 {
		goto cV
	}
	aj = O
cW:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(f == 34) != 0 {
		goto cX
	}
	dl = dj
cY:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(f == 35) != 0 {
		goto cZ
	}
	fx = ad
c0:
	t8 = m.G1
	t9 = m.G1
	if t9 != 0 {
		goto c1
	}
	dw = base.B2i32(U == 0)
c2:
	if dw != 0 {
		goto c3
	}
	ib = 1
c4:
	if ib != 0 {
		goto c5
	}
	in = dw
	io = U
	ip = fx
c6:
	u3 = m.G1
	if u3 != 0 {
		goto c7
	}
	iq = aj
c8:
	ak = in
	al = io
	am = y
	ah = iq
	an = aj
	ao = d
	ap = ip
	aq = t
	ar = z
b:
	u4 = m.G1
	if u4 == 0 {
		goto c9
	}
	fE = ak
	fF = e
	dJ = al
	fG = am
	fH = ah
	fI = an
	fJ = f
	fK = ao
	fL = ap
	fM = c
	fN = aq
	fO = ar
da:
	u5 = m.G1
	if base.B2i32(u5 == 0)|base.B2i32(fJ == 38) != 0 {
		goto db
	}
dc:
	u7 = m.G1
	if u7 == 0 {
		goto dd
	}
	bG = fE
	dK = fF
	dL = dJ
	dM = fG
	dN = fH
	dO = fI
	dP = fJ
	dQ = fK
	dR = fL
	dS = fM
	dT = fN
	dU = fO
G:
	u8 = m.G1
	if base.B2i32(u8 == 0)|base.B2i32(dP == 39) != 0 {
		goto de
	}
df:
	va = m.G1
	if va == 0 {
		goto dg
	}
	ir = bG
	is = dK
	it = dL
	iu = dM
	iv = dN
	iw = dO
	ix = dP
	iy = dQ
	iz = dR
	iA = dS
	iB = dT
	iC = dU
dh:
	vb = m.G1
	if vb == 0 {
		goto di
	}
	fQ = ir
dj:
	vd = m.G1
	if base.B2i32(vd == 0)|base.B2i32(ix == 40) != 0 {
		goto dk
	}
dl:
	vf = m.G1
	if vf == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 44
	iH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(P)))
	iJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(P)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(P)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(P)+24))
	iO = *(*int32)(unsafe.Add(a, uint32(P)+28))
	iP = *(*int32)(unsafe.Add(a, uint32(P)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(P)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+40))
	iS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	B = iI
	e = iS
	u = iJ
	aS = iK
	aT = iL
	aU = iM
	fR = iN
	aV = iO
	fS = iP
	aD = iQ
	as = iR
	goto ac
a:
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = s
	vi = m.G2
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = vk + 4
	vl = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = r
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo + 44
	m.StepsLeft = b
	return 0
ad:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	f = iZ
	goto ae
af:
	i1 = m.G0
	fT = i1 - 16
	m.G0 = fT
	bH = base.B2i32(u == 0)
	c = fT
	goto ag
ah:
	if bH != 0 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = bH
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fU = u & 3
	if fU != 0 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = fU
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	i3 = base.B2i32(fV&31 != 12)
	if fV&31 != 12 {
		a7 = aS
		a8 = aT
		a9 = aU
		ba = i3
		bb = aV
		bc = aD
		bd = as
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	dV = fW & -2
	K = dV
	bI = fW
	at = dV
	dW = dV
	goto ai
aj:
	aW = dW
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = base.B2i32(aW == 17959472)
	if aW == 17959472 {
		fZ = fX
		f0 = aW
		goto ao
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aW+52)))
	if dX != 0 {
		aW = dX
		goto dn
	}
	dY = fX
	dZ = dX
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3988(m, K, 17959472)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = B
		h = e
		i = u
		j = K
		k = dY
		l = bI
		n = at
		o = dZ
		p = c
		q = aD
		r = as
		s = 0
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bJ = u + 20
	d0 = bI & 1
	if d0 != 0 {
		goto do
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f1 = i9
dp:
	bK = *(*int32)(unsafe.Add(a, uint32(f1+52)))
	ja = base.B2i32(bK == 2)
	if bK == 2 {
		eB = K
		eC = ja
		eD = d0
		eE = at
		eF = bJ
		eG = bK
		eH = as
		goto bm
	}
	d1 = at
	aE = d0
	A = bJ
	x = bK
	goto aq
do:
	f1 = bJ
	goto dp
ar:
	aX = d1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = base.B2i32(aX == 17959472)
	if aX == 17959472 {
		f4 = aX
		f5 = f2
		goto aw
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if d2 != 0 {
		aX = d2
		goto dq
	}
	d3 = d2
	d4 = f2
	goto as
at:
	m.StepsLeft = b - 1
	Fn3988(m, K, 17959472)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	jd = m.G1
	if jd == f3 {
		g = B
		h = e
		i = u
		j = K
		k = d3
		l = aE
		n = at
		o = A
		p = c
		q = x
		r = d4
		s = f3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if aE != 0 {
		goto dr
	}
	jg = *(*int32)(unsafe.Add(a, uint32(A)))
	f6 = jg
ds:
	jh = *(*int32)(unsafe.Add(a, uint32(f6+48)))
	E = jh
	goto ay
dr:
	f6 = A
	goto ds
az:
	aY = at
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = base.B2i32(aY == 17959472)
	if aY == 17959472 {
		f8 = aY
		L = f7
		goto aE
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if d5 != 0 {
		aY = d5
		goto dt
	}
	d6 = d5
	d7 = f7
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3988(m, K, 17959472)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aE
		n = d6
		o = A
		p = c
		q = x
		r = d7
		s = 2
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if aE != 0 {
		goto du
	}
	jn = *(*int32)(unsafe.Add(a, uint32(A)))
	f9 = jn
dv:
	jo = *(*int32)(unsafe.Add(a, uint32(f9+56)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bL = x & 1
	G = jo
	goto aG
du:
	f9 = A
	goto dv
aH:
	if bL != 0 {
		gb = bL
		goto dw
	}
	jq = base.B2i32(x == 0)
	if x == 0 {
		bW = jq
		goto l
	}
	ga = x & 2
	if ga != 0 {
		bW = ga
		goto l
	}
	jr = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = jr&31 - 4
	switch aZ {
	case 0:
		ee = aZ
		goto aL
	default:
		bW = aZ
		goto l
	case 6:
		gb = aZ
	case 11:
		eg = aZ
		goto aO
	}
dw:
	d8 = gb
	goto aI
aJ:
	d9 = 0
	jt = m.G1
	if jt == 2 {
		goto dx
	}
	aF = x
	au = E
	gc = d9
	gd = d9
dy:
	jC = m.G1
	if jC == 2 {
		goto dz
	}
	a0 = d9
dA:
	jJ = m.G1
	if jJ == 0 {
		goto dB
	}
	Q = gc
	bN = gd
dC:
	jL = m.G1
	if bN != 0 {
		goto dD
	}
	gf = 1
dE:
	if gf != 0 {
		goto dF
	}
	Y = aF
dG:
	jQ = m.G1
	if jQ != 0 {
		goto dH
	}
	a1 = base.B2i32(Y == 0)
dI:
	jR = m.G1
	if jR == 0 {
		goto dJ
	}
dK:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a0 == 1) != 0 {
		goto dL
	}
	eb = Y
dM:
	jW = m.G1
	if jW == 0 {
		ec = eb
		goto H
	}
	a2 = eb
t:
	jX = m.G1
	if jX == 0 {
		goto dN
	}
	bO = a2
	bP = au
dO:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(a0 == 2) != 0 {
		goto dP
	}
dQ:
	j0 = m.G1
	if j0 == 0 {
		goto dR
	}
	bQ = bO
dS:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(a0 == 3) != 0 {
		goto dT
	}
	gj = bQ
dU:
	ec = gj
H:
	j6 = m.G1
	if j6 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kg = m.G1
	if kg == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = d8
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 3
		goto a
	}
	ed = gk
	goto aK
dx:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(bM)))
	jz = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aF = jy
	au = jB
	gc = jz
	gd = jA
	goto dy
e:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = bU
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bR
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bT
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 16
	gk = 0
	goto I
dz:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	a0 = jI
	goto dA
dB:
	jK = m.G0
	ge = jK - 16
	m.G0 = ge
	Q = ge
	bN = base.B2i32(aF&1 == 0)
	goto dC
dD:
	gf = jL
	goto dE
dF:
	jM = m.G1
	gg = 0
	if base.B2i32(jM == gg)|base.B2i32(a0 == gg) != 0 {
		goto dW
	}
	ea = aF
dX:
	jP = m.G1
	if jP == 0 {
		ec = ea
		goto H
	}
	Y = ea
	goto dG
dW:
	m.StepsLeft = b - 1
	jN = Fn5888(m, aF, au)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		bR = aF
		bS = au
		bT = bN
		bU = 0
		goto e
	}
	ea = jN
	goto dX
dH:
	a1 = bN
	goto dI
dJ:
	if a1 != 0 {
		a2 = Y
		goto t
	}
	if Y&2 != 0 {
		a2 = Y
		goto t
	}
	jS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if jS&31 != 10 {
		a2 = Y
		goto t
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	jU = Fn3283(m, Y, au)
	a = m.M
	b = m.StepsLeft
	gh = 1
	jV = m.G1
	if jV == gh {
		bR = Y
		bS = au
		bT = a1
		bU = gh
		goto e
	}
	eb = jU
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = au
	bO = Q + 12
	bP = Q + 8
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5852(m, bO, bP)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		bR = bO
		bS = bP
		bT = a1
		bU = 2
		goto e
	}
	goto dQ
dR:
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bQ = j2
	goto dS
dT:
	gi = 1
	m.StepsLeft = b - 1
	j4 = Fn8594(m, bQ, 45, gi, Q)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == gi {
		bR = bQ
		bS = bP
		bT = a1
		bU = 3
		goto e
	}
	gj = j4
	goto dU
dV:
	m.G0 = Q + 16
	gk = ec
	goto I
aM:
	m.StepsLeft = b - 1
	kj = Fn5860(m, x, E)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = ee
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 4
		goto a
	}
	ef = kj
	goto aN
aP:
	m.StepsLeft = b - 1
	kn = Fn6843(m, x, E)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = eg
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 5
		goto a
	}
	eh = kn
	goto aQ
aR:
	bX = bW
	goto aS
aT:
	ks = m.G1
	if ks == 2 {
		goto dY
	}
	bZ = x
	ei = 45
	ej = 1
	ek = bX
dZ:
	kB = m.G1
	kC = m.G1
	if kC == 2 {
		goto d0
	}
	gl = 0
d1:
	if base.B2i32(kB == 0)|base.B2i32(gl == 0) != 0 {
		goto d2
	}
	gn = bZ
d3:
	kL = m.G1
	if kL == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kV = m.G1
	if kV == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = bX
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 6
		goto a
	}
	gq = gp
	goto aU
dY:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 16
	kw = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(bY)))
	ky = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	bZ = kx
	ei = ky
	ej = kz
	ek = kA
	goto dZ
d5:
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = 0
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 4
	kR = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ek
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 16
	gp = 0
	goto J
d0:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	gl = kI
	goto d1
d2:
	gm = 1
	m.StepsLeft = b - 1
	kJ = Fn8618(m, bZ, ei, ej, ek, gm)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == gm {
		goto d5
	}
	gn = kJ
	goto d3
d4:
	gp = gn
	goto J
aV:
	m.StepsLeft = b - 1
	kX = Fn3917(m, aG, G)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = B
		h = e
		i = u
		j = K
		k = E
		l = aG
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 7
		goto a
	}
	D = kX
	goto aW
aX:
	b1 = K
	goto aY
aZ:
	if b1 != 0 {
		gy = b1
		goto a4
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[53]))
	b2 = k1
	goto a0
a1:
	gr = 0
	k3 = m.G1
	if k3 == 2 {
		goto d6
	}
	a3 = b2
	em = 60
	gs = gr
d7:
	lb = m.G1
	if lb == 2 {
		goto d8
	}
	gt = gr
d9:
	li = m.G1
	if li == 0 {
		goto ea
	}
	a4 = gs
eb:
	lj = m.G1
	gu = 0
	if base.B2i32(lj == gu)|base.B2i32(gt == gu) != 0 {
		goto ec
	}
	b3 = a3
ed:
	lm = m.G1
	if lm == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ly = m.G1
	if ly == 1 {
		g = B
		h = e
		i = u
		j = b2
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 8
		goto a
	}
	b5 = eo
	goto a2
d6:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 12
	k7 = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(el)))
	k9 = *(*int32)(unsafe.Add(a, uint32(el)+4))
	la = *(*int32)(unsafe.Add(a, uint32(el)+8))
	a3 = k8
	em = k9
	gs = la
	goto d7
ef:
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = gv
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt + 4
	lu = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(en))) = a3
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = a4
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 12
	eo = 0
	goto u
d8:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 4
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	gt = lh
	goto d9
ea:
	if a3 != 0 {
		a4 = 0
		goto eb
	}
	eo = 1
	goto u
ec:
	gv = 0
	m.StepsLeft = b - 1
	lk = Fn8587(m, a3, em, gv)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto ef
	}
	b3 = lk
	goto ed
ee:
	if b3 == 0 {
		b4 = a4
		goto v
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	if gw == 0 {
		b4 = a4
		goto v
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if ln&15 == 7 {
		b4 = a4
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = int32(uint32(lo)>>20) & 1
v:
	eo = b4
	goto u
a3:
	lA = base.B2i32(b5 == 0)
	if b5 == 0 {
		aH = lA
		goto c
	}
	gx = base.B2i32(D < 0)
	if D < 0 {
		aI = gx
		aJ = L
		goto D
	}
	v = B
	ci = gx
	F = E
	w = D
	d = G
	J = A
	t = x
	ai = L
	goto n
a5:
	lC = base.B2i32(D == 0)
	if D == 0 {
		aH = lC
		goto c
	}
	gz = D & 2
	if gz != 0 {
		aH = gz
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	lD = base.B2i32(gA&31 != 10)
	if gA&31 != 10 {
		aH = lD
		goto c
	}
	lE = *(*int32)(unsafe.Add(a, _consts[53]))
	b6 = lE
	goto a6
a7:
	gB = 0
	lG = m.G1
	if lG == 2 {
		goto eg
	}
	a5 = b6
	eq = 60
	gC = gB
eh:
	lO = m.G1
	if lO == 2 {
		goto ei
	}
	gD = gB
ej:
	lV = m.G1
	if lV == 0 {
		goto ek
	}
	a6 = gC
el:
	lW = m.G1
	gE = 0
	if base.B2i32(lW == gE)|base.B2i32(gD == gE) != 0 {
		goto em
	}
	b7 = a5
en:
	lZ = m.G1
	if lZ == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	me = m.G1
	if me == 1 {
		g = B
		h = e
		i = u
		j = b6
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 9
		goto a
	}
	b9 = es
	goto a8
eg:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 12
	lK = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(ep)))
	lM = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	a5 = lL
	eq = lM
	gC = lN
	goto eh
ep:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = gF
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(er))) = a5
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = a6
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 12
	es = 0
	goto w
ei:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 4
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	gD = lU
	goto ej
ek:
	if a5 != 0 {
		a6 = 0
		goto el
	}
	es = 1
	goto w
em:
	gF = 0
	m.StepsLeft = b - 1
	lX = Fn8587(m, a5, eq, gF)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		goto ep
	}
	b7 = lX
	goto en
eo:
	if b7 == 0 {
		b8 = a6
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	if gG == 0 {
		b8 = a6
		goto x
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if l3&15 == 7 {
		b8 = a6
		goto x
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = int32(uint32(l4)>>20) & 1
x:
	es = b8
	goto w
a9:
	mg = base.B2i32(b9 == 0)
	if b9 == 0 {
		aH = mg
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	et = mh & 32
	if et != 0 {
		v = B
		ci = et
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = L
		goto n
	}
	aI = et
	aJ = L
	goto D
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	ca = c + 12
	goto bb
bc:
	mk = m.G1
	if mk == 2 {
		goto eq
	}
	cc = D
	eu = 60
	ev = 1
	ew = ca
er:
	mt = m.G1
	mu = m.G1
	if mu == 2 {
		goto es
	}
	gH = 0
et:
	if base.B2i32(mt == 0)|base.B2i32(gH == 0) != 0 {
		goto eu
	}
	gJ = cc
ev:
	mD = m.G1
	if mD == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mN = m.G1
	if mN == 1 {
		g = B
		h = e
		i = u
		j = ca
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = L
		s = 10
		goto a
	}
	av = gK
	goto bd
eq:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 16
	mo = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(mo)))
	mp = *(*int32)(unsafe.Add(a, uint32(cb)))
	mq = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = mp
	eu = mq
	ev = mr
	ew = ms
	goto er
ex:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = gI
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ew
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	gK = 0
	goto K
es:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 4
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	gH = mA
	goto et
eu:
	gI = 0
	m.StepsLeft = b - 1
	mB = Fn8606(m, cc, eu, ev, ew, 10, gI)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		goto ex
	}
	gJ = mB
	goto ev
ew:
	gK = gJ
	goto K
be:
	ex = base.B2i32(av == 10)
	if av == 10 {
		gV = B
		eI = av
		eJ = E
		cg = D
		eK = G
		eL = A
		eM = x
		eN = ex
		goto bs
	}
	gL = base.B2i32(av&-3 == 0)
	if av&-3 == 0 {
		v = B
		ci = gL
		F = E
		w = D
		d = G
		J = A
		t = x
		ai = ex
		goto n
	}
	gM = gL
	gN = ex
	goto bf
bg:
	ak = B
	al = u
	am = aI
	ah = 2
	an = D
	ao = G
	ap = A
	aq = x
	ar = aJ
	goto b
bh:
	ey = 0
	mR = m.G1
	if mR == 2 {
		goto ey
	}
	ce = ey
	gP = ey
ez:
	mY = m.G1
	if mY == 2 {
		goto eA
	}
	gQ = ey
eB:
	m5 = m.G1
	if m5 == 0 {
		goto eC
	}
	ez = gP
eD:
	m7 = m.G1
	gR = 0
	if base.B2i32(m7 == gR)|base.B2i32(gQ == gR) != 0 {
		goto eE
	}
	gS = ce
eF:
	na = m.G1
	if na == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nk = m.G1
	if nk == 1 {
		g = B
		h = e
		i = u
		j = aI
		k = E
		l = D
		n = G
		o = A
		p = c
		q = x
		r = aJ
		s = 11
		goto a
	}
	eA = gU
	goto bi
ey:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 8
	mV = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(gO)))
	mX = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	ce = mW
	gP = mX
	goto ez
eH:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = 0
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = ce
	*(*int32)(unsafe.Add(a, uint32(gT)+4)) = ez
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 8
	gU = 0
	goto L
eA:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	gQ = m4
	goto eB
eC:
	m6 = *(*int32)(unsafe.Add(a, _consts[54]))
	ez = m6
	goto eD
eE:
	m.StepsLeft = b - 1
	m8 = Fn3032(m, ez, ce)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		goto eH
	}
	gS = m8
	goto eF
eG:
	gU = gS
	goto L
bj:
	m.StepsLeft = b - 1
	Fn3989(m, u, 16823382)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		g = B
		h = e
		i = u
		j = a7
		k = a8
		l = a9
		n = ba
		o = bb
		p = c
		q = bc
		r = bd
		s = 12
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	nq = *(*int32)(unsafe.Add(a, _consts[55]))
	cf = nq
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3962(m, cf, 16888819, 0)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		g = cf
		h = e
		i = u
		j = eB
		k = eC
		l = eD
		n = eE
		o = eF
		p = c
		q = eG
		r = eH
		s = 13
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	nv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = nv
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3448(m, cg, ch, 16836107)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = ch
		h = e
		i = u
		j = eI
		k = eJ
		l = cg
		n = eK
		o = eL
		p = c
		q = eM
		r = eN
		s = 14
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	cj = d & 1
	goto bz
bA:
	if cj != 0 {
		gX = cj
		goto eI
	}
	nB = base.B2i32(d == 0)
	if d == 0 {
		ck = nB
		goto p
	}
	gW = d & 2
	if gW != 0 {
		ck = gW
		goto p
	}
	nC = *(*int32)(unsafe.Add(a, uint32(d)))
	be = nC&31 - 4
	switch be {
	case 0:
		eQ = be
		goto bE
	default:
		ck = be
		goto p
	case 6:
		gX = be
	case 11:
		eS = be
		goto bH
	}
eI:
	eO = gX
	goto bB
bC:
	m.StepsLeft = b - 1
	nE = Fn5882(m, d, w)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		g = v
		h = e
		i = u
		j = eO
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 15
		goto a
	}
	eP = nE
	goto bD
bF:
	m.StepsLeft = b - 1
	nI = Fn5861(m, d, w)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		g = v
		h = e
		i = u
		j = eQ
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 16
		goto a
	}
	eR = nI
	goto bG
bI:
	m.StepsLeft = b - 1
	nM = Fn6844(m, d, w)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		g = v
		h = e
		i = u
		j = eS
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 17
		goto a
	}
	eT = nM
	goto bJ
bK:
	cl = ck
	goto bL
bM:
	nR = m.G1
	if nR == 2 {
		goto eJ
	}
	cn = d
	eU = 42
	eV = 1
	eW = cl
eK:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto eL
	}
	gY = 0
eM:
	if base.B2i32(n0 == 0)|base.B2i32(gY == 0) != 0 {
		goto eN
	}
	g0 = cn
eO:
	oa = m.G1
	if oa == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ok = m.G1
	if ok == 1 {
		g = v
		h = e
		i = u
		j = cl
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = ai
		s = 18
		goto a
	}
	g2 = g1
	goto bN
eJ:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 16
	nV = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(cm)))
	nX = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = nW
	eU = nX
	eV = nY
	eW = nZ
	goto eK
eQ:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = 0
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cn
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = eW
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 16
	g1 = 0
	goto M
eL:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	gY = n7
	goto eM
eN:
	gZ = 1
	m.StepsLeft = b - 1
	n8 = Fn8618(m, cn, eU, eV, eW, gZ)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == gZ {
		goto eQ
	}
	g0 = n8
	goto eO
eP:
	g1 = g0
	goto M
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	cp = F & 1
	goto bP
bQ:
	if cp != 0 {
		g4 = cp
		goto eR
	}
	on = base.B2i32(F == 0)
	if F == 0 {
		aL = F
		bj = on
		goto r
	}
	g3 = F & 2
	if g3 != 0 {
		aL = F
		bj = g3
		goto r
	}
	oo = *(*int32)(unsafe.Add(a, uint32(F)))
	bf = oo&31 - 4
	switch bf {
	case 0:
		cB = F
		cC = bf
		goto bU
	default:
		aL = F
		bj = bf
		goto r
	case 6:
		g4 = bf
	case 11:
		cD = F
		cE = bf
		goto bX
	}
eR:
	cq = g4
	goto bR
bS:
	eX = 0
	oq = m.G1
	if oq == 2 {
		goto eS
	}
	aK = F
	aw = N
	g5 = eX
	g6 = eX
eT:
	oz = m.G1
	if oz == 2 {
		goto eU
	}
	bg = eX
eV:
	oG = m.G1
	if oG == 0 {
		goto eW
	}
	R = g5
	cs = g6
eX:
	oI = m.G1
	if cs != 0 {
		goto eY
	}
	g8 = 1
eZ:
	if g8 != 0 {
		goto e0
	}
	Z = aK
e1:
	oN = m.G1
	if oN != 0 {
		goto e2
	}
	bh = base.B2i32(Z == 0)
e3:
	oO = m.G1
	if oO == 0 {
		goto e4
	}
e5:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(bg == 1) != 0 {
		goto e6
	}
	eZ = Z
e7:
	oT = m.G1
	if oT == 0 {
		e0 = eZ
		goto N
	}
	bi = eZ
y:
	oU = m.G1
	if oU == 0 {
		goto e8
	}
	ct = bi
	cu = aw
e9:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(bg == 2) != 0 {
		goto fa
	}
fb:
	oX = m.G1
	if oX == 0 {
		goto fc
	}
	cv = ct
fd:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(bg == 3) != 0 {
		goto fe
	}
	hc = cv
ff:
	e0 = hc
N:
	o3 = m.G1
	if o3 == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	pd = m.G1
	if pd == 1 {
		g = v
		h = e
		i = u
		j = N
		k = F
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cq
		s = 19
		goto a
	}
	e1 = hd
	goto bT
eS:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 16
	ou = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(cr)))
	ow = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	oy = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aK = ov
	aw = oy
	g5 = ow
	g6 = ox
	goto eT
f:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = cz
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cw
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cy
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 16
	hd = 0
	goto O
eU:
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC - 4
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	bg = oF
	goto eV
eW:
	oH = m.G0
	g7 = oH - 16
	m.G0 = g7
	R = g7
	cs = base.B2i32(aK&1 == 0)
	goto eX
eY:
	g8 = oI
	goto eZ
e0:
	oJ = m.G1
	g9 = 0
	if base.B2i32(oJ == g9)|base.B2i32(bg == g9) != 0 {
		goto fh
	}
	eY = aK
fi:
	oM = m.G1
	if oM == 0 {
		e0 = eY
		goto N
	}
	Z = eY
	goto e1
fh:
	m.StepsLeft = b - 1
	oK = Fn5887(m, aK, aw)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		cw = aK
		cx = aw
		cy = cs
		cz = 0
		goto f
	}
	eY = oK
	goto fi
e2:
	bh = cs
	goto e3
e4:
	if bh != 0 {
		bi = Z
		goto y
	}
	if Z&2 != 0 {
		bi = Z
		goto y
	}
	oP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if oP&31 != 10 {
		bi = Z
		goto y
	}
	goto e5
e6:
	m.StepsLeft = b - 1
	oR = Fn3278(m, Z, aw)
	a = m.M
	b = m.StepsLeft
	ha = 1
	oS = m.G1
	if oS == ha {
		cw = Z
		cx = aw
		cy = bh
		cz = ha
		goto f
	}
	eZ = oR
	goto e7
e8:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	ct = R + 12
	cu = R + 8
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn5852(m, ct, cu)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		cw = ct
		cx = cu
		cy = bh
		cz = 2
		goto f
	}
	goto fb
fc:
	oY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cv = oZ
	goto fd
fe:
	hb = 1
	m.StepsLeft = b - 1
	o1 = Fn8594(m, cv, 43, hb, R)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == hb {
		cw = cv
		cx = cu
		cy = bh
		cz = 3
		goto f
	}
	hc = o1
	goto ff
fg:
	m.G0 = R + 16
	hd = e0
	goto O
bV:
	m.StepsLeft = b - 1
	pg = Fn5859(m, cB, N)
	a = m.M
	b = m.StepsLeft
	ph = m.G1
	if ph == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cB
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cC
		s = 20
		goto a
	}
	e2 = pg
	goto bW
bY:
	m.StepsLeft = b - 1
	pk = Fn6840(m, cD, N)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		g = v
		h = e
		i = u
		j = N
		k = cD
		l = w
		n = d
		o = J
		p = c
		q = t
		r = cE
		s = 21
		goto a
	}
	e3 = pk
	goto bZ
b0:
	cF = N
	goto b1
b2:
	pp = m.G1
	if pp == 2 {
		goto fj
	}
	cH = aL
	e4 = 43
	e5 = 1
	e6 = cF
fk:
	py = m.G1
	pz = m.G1
	if pz == 2 {
		goto fl
	}
	he = 0
fm:
	if base.B2i32(py == 0)|base.B2i32(he == 0) != 0 {
		goto fn
	}
	hg = cH
fo:
	pI = m.G1
	if pI == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pS = m.G1
	if pS == 1 {
		g = v
		h = e
		i = u
		j = cF
		k = aL
		l = w
		n = d
		o = J
		p = c
		q = t
		r = bj
		s = 22
		goto a
	}
	hi = hh
	goto b3
fj:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 16
	pt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(cG)))
	pv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	px = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = pu
	e4 = pv
	e5 = pw
	e6 = px
	goto fk
fq:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 4
	pO = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = e6
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 16
	hh = 0
	goto P
fl:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	he = pF
	goto fm
fn:
	hf = 1
	m.StepsLeft = b - 1
	pG = Fn8618(m, cH, e4, e5, e6, hf)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == hf {
		goto fq
	}
	hg = pG
	goto fo
fp:
	hh = hg
	goto P
b4:
	pU = *(*int32)(unsafe.Add(a, uint32(u)))
	if pU&31 != 12 {
		fE = v
		fF = e
		dJ = u
		fG = bk
		fH = C
		fI = w
		fJ = f
		fK = d
		fL = J
		fM = c
		fN = t
		fO = bl
		goto da
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u+16)))
	hk = hj & -2
	e7 = hk
	y = hj
	z = hk
	goto b5
b6:
	cJ = e7
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 17959472 {
		hl = cJ
		goto cb
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cJ+52)))
	if e8 != 0 {
		cJ = e8
		goto fr
	}
	e9 = e8
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3988(m, z, 17959472)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		g = v
		h = e
		i = e9
		j = y
		k = C
		l = w
		n = d
		o = J
		p = c
		q = t
		r = z
		s = 23
		goto a
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if y&1 == 0 {
		goto fs
	}
	fa = J
ft:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(fa+60))))
	bm = base.B2i32(p1 == 0)
	H = fa
	goto cd
fs:
	p0 = *(*int32)(unsafe.Add(a, uint32(J)))
	fa = p0
	goto ft
ce:
	hm = p2
	goto cf
cg:
	m.StepsLeft = b - 1
	p4 = Fn3092(m, C, t)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		g = v
		h = e
		i = bm
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 24
		goto a
	}
	cK = p4
	goto ch
ci:
	p7 = base.B2i32(cK == 0)
	if cK == 0 {
		fi = p7
		bu = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cL = C & 1
	goto cj
ck:
	if cL != 0 {
		ho = cL
		goto fu
	}
	p9 = base.B2i32(C == 0)
	if C == 0 {
		c1 = p9
		aN = C
		goto s
	}
	hn = C & 2
	if hn != 0 {
		c1 = hn
		aN = C
		goto s
	}
	qa = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = qa&31 - 4
	switch bn {
	case 0:
		bs = bn
		cX = C
		goto cp
	default:
		c1 = bn
		aN = C
		goto s
	case 6:
		ho = bn
	case 11:
		bt = bn
		cZ = C
		goto ct
	}
fu:
	bo = ho
	goto cl
cm:
	fb = 0
	qc = m.G1
	if qc == 2 {
		goto fv
	}
	aM = C
	ax = d
	hp = fb
	hq = fb
fw:
	ql = m.G1
	if ql == 2 {
		goto fx
	}
	bp = fb
fy:
	qs = m.G1
	if qs == 0 {
		goto fz
	}
	S = hp
	cN = hq
fA:
	qu = m.G1
	if cN != 0 {
		goto fB
	}
	hs = 1
fC:
	if hs != 0 {
		goto fD
	}
	aa = aM
fE:
	qz = m.G1
	if qz != 0 {
		goto fF
	}
	bq = base.B2i32(aa == 0)
fG:
	qA = m.G1
	if qA == 0 {
		goto fH
	}
fI:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(bp == 1) != 0 {
		goto fJ
	}
	fd = aa
fK:
	qF = m.G1
	if qF == 0 {
		fe = fd
		goto Q
	}
	br = fd
z:
	qG = m.G1
	if qG == 0 {
		goto fL
	}
	cO = br
	cP = ax
fM:
	qH = m.G1
	if base.B2i32(qH == 0)|base.B2i32(bp == 2) != 0 {
		goto fN
	}
fO:
	qJ = m.G1
	if qJ == 0 {
		goto fP
	}
	cQ = cO
fQ:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(bp == 3) != 0 {
		goto fR
	}
	hw = cQ
fS:
	fe = hw
Q:
	qP = m.G1
	if qP == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	qZ = m.G1
	if qZ == 1 {
		g = v
		h = e
		i = bo
		j = y
		k = C
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 25
		goto a
	}
	cW = hx
	goto cn
fv:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 16
	qg = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(cM)))
	qi = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aM = qh
	ax = qk
	hp = qi
	hq = qj
	goto fw
g:
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = cU
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 4
	qV = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cR
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cT
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 16
	hx = 0
	goto R
fx:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	bp = qr
	goto fy
fz:
	qt = m.G0
	hr = qt - 16
	m.G0 = hr
	S = hr
	cN = base.B2i32(aM&1 == 0)
	goto fA
fB:
	hs = qu
	goto fC
fD:
	qv = m.G1
	ht = 0
	if base.B2i32(qv == ht)|base.B2i32(bp == ht) != 0 {
		goto fU
	}
	fc = aM
fV:
	qy = m.G1
	if qy == 0 {
		fe = fc
		goto Q
	}
	aa = fc
	goto fE
fU:
	m.StepsLeft = b - 1
	qw = Fn5888(m, aM, ax)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		cR = aM
		cS = ax
		cT = cN
		cU = 0
		goto g
	}
	fc = qw
	goto fV
fF:
	bq = cN
	goto fG
fH:
	if bq != 0 {
		br = aa
		goto z
	}
	if aa&2 != 0 {
		br = aa
		goto z
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if qB&31 != 10 {
		br = aa
		goto z
	}
	goto fI
fJ:
	m.StepsLeft = b - 1
	qD = Fn3283(m, aa, ax)
	a = m.M
	b = m.StepsLeft
	hu = 1
	qE = m.G1
	if qE == hu {
		cR = aa
		cS = ax
		cT = bq
		cU = hu
		goto g
	}
	fd = qD
	goto fK
fL:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	cO = S + 12
	cP = S + 8
	goto fM
fN:
	m.StepsLeft = b - 1
	Fn5852(m, cO, cP)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == 1 {
		cR = cO
		cS = cP
		cT = bq
		cU = 2
		goto g
	}
	goto fO
fP:
	qK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cQ = qL
	goto fQ
fR:
	hv = 1
	m.StepsLeft = b - 1
	qN = Fn8594(m, cQ, 45, hv, S)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == hv {
		cR = cQ
		cS = cP
		cT = bq
		cU = 3
		goto g
	}
	hw = qN
	goto fS
fT:
	m.G0 = S + 16
	hx = fe
	goto R
co:
	if v != 0 {
		az = bo
		I = cW
		O = w
		goto d
	}
	ak = v
	al = bo
	am = y
	ah = cW
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cq:
	m.StepsLeft = b - 1
	q2 = Fn5860(m, cX, d)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		g = v
		h = e
		i = bs
		j = y
		k = cX
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 26
		goto a
	}
	cY = q2
	goto cr
cs:
	if v != 0 {
		az = bs
		I = cY
		O = w
		goto d
	}
	ak = v
	al = bs
	am = y
	ah = cY
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cu:
	m.StepsLeft = b - 1
	q6 = Fn6843(m, cZ, d)
	a = m.M
	b = m.StepsLeft
	q7 = m.G1
	if q7 == 1 {
		g = v
		h = e
		i = bt
		j = y
		k = cZ
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 27
		goto a
	}
	c0 = q6
	goto cv
cw:
	if v != 0 {
		az = bt
		I = c0
		O = w
		goto d
	}
	ak = v
	al = bt
	am = y
	ah = c0
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cx:
	aO = c1
	goto cy
cz:
	rb = m.G1
	if rb == 2 {
		goto fW
	}
	c3 = aN
	ff = 45
	fg = 1
	fh = aO
fX:
	rk = m.G1
	rl = m.G1
	if rl == 2 {
		goto fY
	}
	hy = 0
fZ:
	if base.B2i32(rk == 0)|base.B2i32(hy == 0) != 0 {
		goto f0
	}
	hA = c3
f1:
	ru = m.G1
	if ru == 0 {
		goto f2
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	rE = m.G1
	if rE == 1 {
		g = v
		h = e
		i = aO
		j = y
		k = aN
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 28
		goto a
	}
	c5 = hB
	goto cA
fW:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 16
	rf = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(rf)))
	rg = *(*int32)(unsafe.Add(a, uint32(c2)))
	rh = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = rg
	ff = rh
	fg = ri
	fh = rj
	goto fX
f3:
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = 0
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 4
	rA = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = fh
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 16
	hB = 0
	goto S
fY:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	hy = rr
	goto fZ
f0:
	hz = 1
	m.StepsLeft = b - 1
	rs = Fn8618(m, c3, ff, fg, fh, hz)
	a = m.M
	b = m.StepsLeft
	rt = m.G1
	if rt == hz {
		goto f3
	}
	hA = rs
	goto f1
f2:
	hB = hA
	goto S
cB:
	if v != 0 {
		az = aO
		I = c5
		O = w
		goto d
	}
	ak = v
	al = aO
	am = y
	ah = c5
	an = w
	ao = d
	ap = H
	aq = t
	ar = z
	goto b
cC:
	hC = base.B2i32(v == 0)
	if v == 0 {
		ak = v
		al = hC
		am = y
		ah = bu
		an = w
		ao = d
		ap = H
		aq = t
		ar = z
		goto b
	}
	fj = hC
	goto cD
cE:
	fk = 0
	rI = m.G1
	if rI == 2 {
		goto f4
	}
	aP = w
	ay = 3
	hD = fk
	hE = fk
f5:
	rR = m.G1
	if rR == 2 {
		goto f6
	}
	bv = fk
f7:
	rY = m.G1
	if rY == 0 {
		goto f8
	}
	T = hD
	c7 = hE
f9:
	r0 = m.G1
	if c7 != 0 {
		goto ga
	}
	hG = 1
gb:
	if hG != 0 {
		goto gc
	}
	ab = aP
gd:
	r5 = m.G1
	if r5 != 0 {
		goto ge
	}
	bw = base.B2i32(ab == 0)
gf:
	r6 = m.G1
	if r6 == 0 {
		goto gg
	}
gh:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(bv == 1) != 0 {
		goto gi
	}
	fm = ab
gj:
	sb = m.G1
	if sb == 0 {
		fn = fm
		goto T
	}
	bx = fm
A:
	sc = m.G1
	if sc == 0 {
		goto gk
	}
	c8 = bx
	c9 = ay
gl:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(bv == 2) != 0 {
		goto gm
	}
gn:
	sf = m.G1
	if sf == 0 {
		goto gp
	}
	da = c8
gq:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(bv == 3) != 0 {
		goto gr
	}
	hK = da
gs:
	fn = hK
T:
	sl = m.G1
	if sl == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	sv = m.G1
	if sv == 1 {
		g = v
		h = e
		i = fj
		j = y
		k = bu
		l = w
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 29
		goto a
	}
	hM = hL
	goto cF
f4:
	rJ = m.G2
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = rL - 16
	rM = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(rM)))
	rN = *(*int32)(unsafe.Add(a, uint32(c6)))
	rO = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aP = rN
	ay = rQ
	hD = rO
	hE = rP
	goto f5
h:
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = de
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 4
	sr = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(df))) = db
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dd
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 16
	hL = 0
	goto U
f6:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 4
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	bv = rX
	goto f7
f8:
	rZ = m.G0
	hF = rZ - 16
	m.G0 = hF
	T = hF
	c7 = base.B2i32(aP&1 == 0)
	goto f9
ga:
	hG = r0
	goto gb
gc:
	r1 = m.G1
	hH = 0
	if base.B2i32(r1 == hH)|base.B2i32(bv == hH) != 0 {
		goto gu
	}
	fl = aP
gv:
	r4 = m.G1
	if r4 == 0 {
		fn = fl
		goto T
	}
	ab = fl
	goto gd
gu:
	m.StepsLeft = b - 1
	r2 = Fn5887(m, aP, ay)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == 1 {
		db = aP
		dc = ay
		dd = c7
		de = 0
		goto h
	}
	fl = r2
	goto gv
ge:
	bw = c7
	goto gf
gg:
	if bw != 0 {
		bx = ab
		goto A
	}
	if ab&2 != 0 {
		bx = ab
		goto A
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if r7&31 != 10 {
		bx = ab
		goto A
	}
	goto gh
gi:
	m.StepsLeft = b - 1
	r9 = Fn3278(m, ab, ay)
	a = m.M
	b = m.StepsLeft
	hI = 1
	sa = m.G1
	if sa == hI {
		db = ab
		dc = ay
		dd = bw
		de = hI
		goto h
	}
	fm = r9
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
	c8 = T + 12
	c9 = T + 8
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn5852(m, c8, c9)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		db = c8
		dc = c9
		dd = bw
		de = 2
		goto h
	}
	goto gn
gp:
	sg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	da = sh
	goto gq
gr:
	hJ = 1
	m.StepsLeft = b - 1
	sj = Fn8594(m, da, 43, hJ, T)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == hJ {
		db = da
		dc = c9
		dd = bw
		de = 3
		goto h
	}
	hK = sj
	goto gs
gt:
	m.G0 = T + 16
	hL = fn
	goto U
cG:
	if v <= 0 {
		bG = v
		dK = e
		dL = az
		dM = y
		dN = I
		dO = O
		dP = f
		dQ = d
		dR = H
		dS = c
		dT = t
		dU = z
		goto G
	}
	if v != 1 {
		bG = v
		dK = e
		dL = az
		dM = y
		dN = I
		dO = O
		dP = f
		dQ = d
		dR = H
		dS = c
		dT = t
		dU = z
		goto G
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	dg = hN & 1
	ac = hN
	goto cH
cI:
	if dg != 0 {
		dh = dg
		aA = ac
		goto F
	}
	sy = base.B2i32(ac == 0)
	if ac == 0 {
		fo = sy
		goto V
	}
	hO = ac & 2
	if hO != 0 {
		fo = hO
		goto V
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ac)))
	hQ = base.B2i32(hP&31 == 10)
	if hP&31 == 10 {
		dh = hQ
		aA = ac
		goto F
	}
	fo = hQ
V:
	fp = fo
	goto cJ
cK:
	m.StepsLeft = b - 1
	sA = Fn6067(m, ac)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		g = fp
		h = e
		i = ac
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 30
		goto a
	}
	hR = sA
	goto cL
cM:
	m.StepsLeft = b - 1
	sD = Fn5924(m, aA, O)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		g = dh
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = H
		p = c
		q = t
		r = z
		s = 31
		goto a
	}
	fq = sD
	goto cN
cO:
	if fq&-3 != 0 {
		goto gw
	}
	fr = aA
gx:
	di = base.B2i32(fr&1 == 0)
	ad = fr
	goto cP
gw:
	fr = O
	goto gx
cR:
	m.StepsLeft = b - 1
	sI = Fn5870(m, ad)
	a = m.M
	b = m.StepsLeft
	sJ = m.G1
	if sJ == 1 {
		g = di
		h = e
		i = aA
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 32
		goto a
	}
	hS = sI
	goto cS
cT:
	hT = base.B2i32(U < 0)
	if U < 0 {
		ir = hT
		is = e
		it = U
		iu = y
		iv = I
		iw = O
		ix = f
		iy = d
		iz = ad
		iA = c
		iB = t
		iC = z
		goto dh
	}
	dj = hT
	goto cU
cV:
	hU = 0
	sM = m.G1
	if sM == 2 {
		goto gy
	}
	dk = U
	hW = hU
gz:
	sT = m.G1
	if sT == 2 {
		goto gA
	}
	hX = hU
gB:
	s0 = m.G1
	if s0 == 0 {
		goto gC
	}
	fs = hW
gD:
	s2 = m.G1
	hY = 0
	if base.B2i32(s2 == hY)|base.B2i32(hX == hY) != 0 {
		goto gE
	}
	hZ = dk
gF:
	s5 = m.G1
	if s5 == 0 {
		goto gG
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	tf = m.G1
	if tf == 1 {
		g = dj
		h = e
		i = U
		j = y
		k = I
		l = O
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 33
		goto a
	}
	aj = h1
	goto cW
gy:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 8
	sQ = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = *(*int32)(unsafe.Add(a, uint32(hV)))
	sS = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	dk = sR
	hW = sS
	goto gz
gH:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = 0
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = dk
	*(*int32)(unsafe.Add(a, uint32(h0)+4)) = fs
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 8
	h1 = 0
	goto W
gA:
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW - 4
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	hX = sZ
	goto gB
gC:
	s1 = *(*int32)(unsafe.Add(a, _consts[54]))
	fs = s1
	goto gD
gE:
	m.StepsLeft = b - 1
	s3 = Fn3032(m, fs, dk)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		goto gH
	}
	hZ = s3
	goto gF
gG:
	h1 = hZ
	goto W
cX:
	m.StepsLeft = b - 1
	th = Fn5882(m, d, ad)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		g = dj
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 34
		goto a
	}
	dl = th
	goto cY
cZ:
	ft = 0
	tk = m.G1
	if tk == 2 {
		goto gI
	}
	aQ = I
	aB = dl
	h2 = ft
	h3 = ft
gJ:
	tt = m.G1
	if tt == 2 {
		goto gK
	}
	by = ft
gL:
	tA = m.G1
	if tA == 0 {
		goto gM
	}
	V = h2
	dn = h3
gN:
	tC = m.G1
	if dn != 0 {
		goto gO
	}
	h5 = 1
gP:
	if h5 != 0 {
		goto gQ
	}
	ae = aQ
gR:
	tH = m.G1
	if tH != 0 {
		goto gS
	}
	bz = base.B2i32(ae == 0)
gT:
	tI = m.G1
	if tI == 0 {
		goto gU
	}
gV:
	tK = m.G1
	if base.B2i32(tK == 0)|base.B2i32(by == 1) != 0 {
		goto gW
	}
	fv = ae
gX:
	tN = m.G1
	if tN == 0 {
		fw = fv
		goto X
	}
	bA = fv
B:
	tO = m.G1
	if tO == 0 {
		goto gY
	}
	do = bA
	dp = aB
gZ:
	tP = m.G1
	if base.B2i32(tP == 0)|base.B2i32(by == 2) != 0 {
		goto g0
	}
g1:
	tR = m.G1
	if tR == 0 {
		goto g2
	}
	dq = do
g3:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(by == 3) != 0 {
		goto g4
	}
	h9 = dq
g5:
	fw = h9
X:
	tX = m.G1
	if tX == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	t7 = m.G1
	if t7 == 1 {
		g = dl
		h = e
		i = U
		j = y
		k = I
		l = aj
		n = d
		o = ad
		p = c
		q = t
		r = z
		s = 35
		goto a
	}
	fx = ia
	goto c0
gI:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 16
	to = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(to)))
	tp = *(*int32)(unsafe.Add(a, uint32(dm)))
	tq = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	tr = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	ts = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aQ = tp
	aB = ts
	h2 = tq
	h3 = tr
	goto gJ
i:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = du
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dr
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = dt
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 16
	ia = 0
	goto Y
gK:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	by = tz
	goto gL
gM:
	tB = m.G0
	h4 = tB - 16
	m.G0 = h4
	V = h4
	dn = base.B2i32(aQ&1 == 0)
	goto gN
gO:
	h5 = tC
	goto gP
gQ:
	tD = m.G1
	h6 = 0
	if base.B2i32(tD == h6)|base.B2i32(by == h6) != 0 {
		goto g7
	}
	fu = aQ
g8:
	tG = m.G1
	if tG == 0 {
		fw = fu
		goto X
	}
	ae = fu
	goto gR
g7:
	m.StepsLeft = b - 1
	tE = Fn5888(m, aQ, aB)
	a = m.M
	b = m.StepsLeft
	tF = m.G1
	if tF == 1 {
		dr = aQ
		ds = aB
		dt = dn
		du = 0
		goto i
	}
	fu = tE
	goto g8
gS:
	bz = dn
	goto gT
gU:
	if bz != 0 {
		bA = ae
		goto B
	}
	if ae&2 != 0 {
		bA = ae
		goto B
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if tJ&31 != 10 {
		bA = ae
		goto B
	}
	goto gV
gW:
	m.StepsLeft = b - 1
	tL = Fn3283(m, ae, aB)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	tM = m.G1
	if tM == h7 {
		dr = ae
		ds = aB
		dt = bz
		du = h7
		goto i
	}
	fv = tL
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	do = V + 12
	dp = V + 8
	goto gZ
g0:
	m.StepsLeft = b - 1
	Fn5852(m, do, dp)
	a = m.M
	b = m.StepsLeft
	tQ = m.G1
	if tQ == 1 {
		dr = do
		ds = dp
		dt = bz
		du = 2
		goto i
	}
	goto g1
g2:
	tS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dq = tT
	goto g3
g4:
	h8 = 1
	m.StepsLeft = b - 1
	tV = Fn8594(m, dq, 45, h8, V)
	a = m.M
	b = m.StepsLeft
	tW = m.G1
	if tW == h8 {
		dr = dq
		ds = dp
		dt = bz
		du = 3
		goto i
	}
	h9 = tV
	goto g5
g6:
	m.G0 = V + 16
	ia = fw
	goto Y
c1:
	dw = dl
	goto c2
c3:
	ib = t8
	goto c4
c5:
	dx = dw
	bB = U
	dy = fx
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(f == 36) != 0 {
		goto ha
	}
	bF = dy
hb:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(f == 37) != 0 {
		goto hc
	}
	fC = dx
hd:
	u2 = m.G1
	if u2 == 0 {
		goto he
	}
	im = bB
hf:
	in = fC
	io = im
	ip = bF
	goto c6
ha:
	fy = 0
	ub = m.G1
	if ub == 2 {
		goto hg
	}
	aR = dy
	aC = d
	ic = fy
	id = fy
hh:
	uk = m.G1
	if uk == 2 {
		goto hi
	}
	bC = fy
hj:
	ur = m.G1
	if ur == 0 {
		goto hk
	}
	W = ic
	dA = id
hl:
	ut = m.G1
	if dA != 0 {
		goto hm
	}
	ig = 1
hn:
	if ig != 0 {
		goto ho
	}
	af = aR
hp:
	uy = m.G1
	if uy != 0 {
		goto hq
	}
	bD = base.B2i32(af == 0)
hr:
	uz = m.G1
	if uz == 0 {
		goto hs
	}
ht:
	uB = m.G1
	if base.B2i32(uB == 0)|base.B2i32(bC == 1) != 0 {
		goto hu
	}
	fA = af
hv:
	uE = m.G1
	if uE == 0 {
		fB = fA
		goto Z
	}
	bE = fA
C:
	uF = m.G1
	if uF == 0 {
		goto hw
	}
	dB = bE
	dC = aC
hx:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(bC == 2) != 0 {
		goto hy
	}
hz:
	uI = m.G1
	if uI == 0 {
		goto hA
	}
	dD = dB
hB:
	uL = m.G1
	if base.B2i32(uL == 0)|base.B2i32(bC == 3) != 0 {
		goto hC
	}
	ik = dD
hD:
	fB = ik
Z:
	uO = m.G1
	if uO == 0 {
		goto hE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	uY = m.G1
	if uY == 1 {
		g = dx
		h = e
		i = bB
		j = y
		k = I
		l = aj
		n = d
		o = dy
		p = c
		q = t
		r = z
		s = 36
		goto a
	}
	bF = il
	goto hb
hg:
	uc = m.G2
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue - 16
	uf = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(uf)))
	ug = *(*int32)(unsafe.Add(a, uint32(dz)))
	uh = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aR = ug
	aC = uj
	ic = uh
	id = ui
	goto hh
j:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = dH
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dE
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(dI)+12)) = dG
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 16
	il = 0
	goto aa
hi:
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un - 4
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	bC = uq
	goto hj
hk:
	us = m.G0
	ie = us - 16
	m.G0 = ie
	W = ie
	dA = base.B2i32(aR&1 == 0)
	goto hl
hm:
	ig = ut
	goto hn
ho:
	uu = m.G1
	ih = 0
	if base.B2i32(uu == ih)|base.B2i32(bC == ih) != 0 {
		goto hF
	}
	fz = aR
hG:
	ux = m.G1
	if ux == 0 {
		fB = fz
		goto Z
	}
	af = fz
	goto hp
hF:
	m.StepsLeft = b - 1
	uv = Fn5887(m, aR, aC)
	a = m.M
	b = m.StepsLeft
	uw = m.G1
	if uw == 1 {
		dE = aR
		dF = aC
		dG = dA
		dH = 0
		goto j
	}
	fz = uv
	goto hG
hq:
	bD = dA
	goto hr
hs:
	if bD != 0 {
		bE = af
		goto C
	}
	if af&2 != 0 {
		bE = af
		goto C
	}
	uA = *(*int32)(unsafe.Add(a, uint32(af)))
	if uA&31 != 10 {
		bE = af
		goto C
	}
	goto ht
hu:
	m.StepsLeft = b - 1
	uC = Fn3278(m, af, aC)
	a = m.M
	b = m.StepsLeft
	ii = 1
	uD = m.G1
	if uD == ii {
		dE = af
		dF = aC
		dG = bD
		dH = ii
		goto j
	}
	fA = uC
	goto hv
hw:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aC
	dB = W + 12
	dC = W + 8
	goto hx
hy:
	m.StepsLeft = b - 1
	Fn5852(m, dB, dC)
	a = m.M
	b = m.StepsLeft
	uH = m.G1
	if uH == 1 {
		dE = dB
		dF = dC
		dG = bD
		dH = 2
		goto j
	}
	goto hz
hA:
	uJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dD = uK
	goto hB
hC:
	ij = 1
	m.StepsLeft = b - 1
	uM = Fn8594(m, dD, 43, ij, W)
	a = m.M
	b = m.StepsLeft
	uN = m.G1
	if uN == ij {
		dE = dD
		dF = dC
		dG = bD
		dH = 3
		goto j
	}
	ik = uM
	goto hD
hE:
	m.G0 = W + 16
	il = fB
	goto aa
hc:
	m.StepsLeft = b - 1
	u0 = Fn3046(m, aj, bF)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		g = dx
		h = e
		i = bB
		j = y
		k = I
		l = aj
		n = d
		o = bF
		p = c
		q = t
		r = z
		s = 37
		goto a
	}
	fC = u0
	goto hd
he:
	fD = bB - 1
	if fD != 0 {
		dx = fC
		bB = fD
		dy = bF
		goto g9
	}
	im = fD
	goto hf
c7:
	iq = I
	goto c8
c9:
	m.G0 = c + 16
	m.StepsLeft = b
	return ah
db:
	m.StepsLeft = b - 1
	Fn3989(m, dJ, 16823382)
	a = m.M
	b = m.StepsLeft
	u6 = m.G1
	if u6 == 1 {
		g = fE
		h = fF
		i = dJ
		j = fG
		k = fH
		l = fI
		n = fK
		o = fL
		p = fM
		q = fN
		r = fO
		s = 38
		goto a
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	fP = 1
	m.StepsLeft = b - 1
	Fn8570(m, bG, fP, fP)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == fP {
		g = bG
		h = dK
		i = dL
		j = dM
		k = dN
		l = dO
		n = dQ
		o = dR
		p = dS
		q = dT
		r = dU
		s = 39
		goto a
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	vc = *(*int32)(unsafe.Add(a, _consts[48]))
	fQ = vc
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn3962(m, fQ, 16863942, 0)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		g = fQ
		h = is
		i = it
		j = iu
		k = iv
		l = iw
		n = iy
		o = iz
		p = iA
		q = iB
		r = iC
		s = 40
		goto a
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, hh, hi, hj, hk, hl, N, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var w, x, aC, eY, eZ, e0, F, aL, e, hv, hw, hx, hy, hz, hA, hB int32
	var f, hC, hD, e1, hE, hF, aD, aj, d, hG, hH, e2, hI, hJ, a8, hK int32
	var e3, e4, g, e5, hL, e6, hM, b0, h, hN, e7, hO, hP, hQ, hR, a9 int32
	var hS, ba, e8, ap, b1, hT, hU, hV, hW, hX, hY, hZ, h0, aw, h1, h2 int32
	var h3, h4, h5, h6, h7, e9, h8, fa, h9, b2, ia, fb, fc, ib, ic, id int32
	var ie, ig, ih, ii, fd, ij, ik, il, im, in, b3, io, bb, ip, aM, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, bc, iz, iA, iB, iC, iD, iE, iF int32
	var iG, fe, ff, iH, iI, fg, iJ, iK, iL, iM, iN, iO, fh, iP, iQ, iR int32
	var iS, iT, fi, iU, fj, aq, iV, aN, fk, iW, bd, be, b4, b5, iX, iY int32
	var iZ, b6, b7, b8, b9, ca, i0, fl, ak, K, i, fm, fn, i1, cb, G int32
	var i2, fo, aO, fp, i3, fq, i4, i5, bf, i6, cc, i7, cd, i8, i9, ar int32
	var au, ja, jb, jc, jd, je, jf, jg, jh, ax, ji, jj, jk, jl, jm, jn int32
	var jo, fr, jp, fs, jq, ce, jr, ft, fu, js, jt, ju, jv, jw, jx, jy int32
	var fv, jz, jA, jB, jC, jD, cf, jE, bg, jF, aE, jG, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, bh, jP, jQ, jR, jS, jT, jU, jV, jW, fw, fx, jX int32
	var jY, fy, jZ, j0, j1, j2, j3, j4, fz, j5, j6, j7, j8, j9, fA, ka int32
	var fB, al, kb, bi, fC, fD, fE, C, D, z, A, kc, kd, ke, kf, kg int32
	var kh, am, ki, kj, kk, kl, km, kn, ko, kp, kq, fF, aF, ay, aP, I int32
	var fG, aQ, as, bj, kr, ks, kt, ku, kv, kw, kx, L, ky, kz, fH, bk int32
	var av, kA, fI, cg, kB, fJ, ch, kC, kD, kE, kF, kG, aR, kH, kI, kJ int32
	var kK, kL, ci, cj, bl, fK, fL, kM, kN, kO, kP, kQ, kR, kS, fM, kT int32
	var kU, ck, fN, kV, kW, kX, cl, cm, kY, fO, kZ, k0, fP, k1, k2, k3 int32
	var k4, k5, k6, k7, aS, k8, k9, la, fQ, lb, y, lc, cn, ld, le, bm int32
	var fR, fS, aG, at, aH, lf, lg, fT, lh, an, li, lj, fU, fV, co, aT int32
	var bn, lk, bo, cp, cq, ll, lm, ln, fW, lo, lp, bp, cr, bq, cs, fX int32
	var fY, fZ, f0, f1, br, az, aU, bs, bt, lq, lr, ls, aV, lt, f2, lu int32
	var bu, f3, ct, bv, bw, bx, by, lv, lw, aW, lx, f4, ly, lz, lA, lB int32
	var lC, f5, lD, f6, lE, lF, lG, lH, lI, lJ, lK, f7, lL, f8, f9, cu int32
	var lM, ga, lN, lO, gb, lP, lQ, lR, lS, lT, lU, lV, gc, lW, lX, lY int32
	var cv, lZ, bz, l3, l4, l5, l6, bA, gd, cw, bB, bC, bD, bE, l7, l8 int32
	var aX, l9, ge, ma, mb, mc, md, me, gf, mf, gg, mg, mh, mi, mj, mk int32
	var ml, mm, gh, mn, gi, gj, cx, mo, gk, mp, mq, gl, mr, ms, mt, mu int32
	var mv, mw, mx, gm, my, mz, mA, cy, mB, cz, mC, mD, bF, mE, mF, mG int32
	var aY, aI, aZ, a0, a1, a2, a3, mH, mI, mJ, cA, gn, cB, cC, cD, cE int32
	var cF, mK, mL, bG, mM, mN, mO, gp, gq, gr, gs, gt, gu, gv, mP, mQ int32
	var cG, mR, mS, mT, mU, mV, mW, gw, mX, mY, bH, cH, mZ, m0, m1, m2 int32
	var m3, m4, m5, cI, m6, gx, m7, m8, cJ, m9, gy, na, nb, gz, gA, nc int32
	var nd, ne, nf, ng, nh, gB, ni, nj, nk, nl, nm, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, nn, no, np int32
	var nq, nr, ns, ao, nt, nu, nv, gC, cK, cL, cM, cN, gD, cO, cP, cQ int32
	var cR, gE, nw, cS, gF, gG, gH, gI, gJ, cT, gK, gL, gM, nx, gN, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, ny, nz, bI, nA, nB, nC, bJ, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, nD, gO, nE, nF, gP, dc, dd, de int32
	var df, dg, dh, di, dj, dk, nG, nH, bK, nI, nJ, nK, gQ, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, nL, nM, bL, nN, nO, nP, gR, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, nQ, nR, bM, nS, nT, nU, gS, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, nV, nW, bN, nX, nY, nZ, gT, bO, dM, dN int32
	var dO, dP, a4, dQ, dR, dS, n0, n1, n2, bP, n3, n4, n5, gU, dT, dU int32
	var dV, dW, dX, aJ, dY, dZ, d0, n6, n7, n8, bQ, bR, n9, oa, ob, gV int32
	var d1, d2, a5, d3, d4, aA, d5, d6, d7, oc, od, gW, oe, of, og, bS int32
	var bT, oh, oi, oj, gX, d8, d9, ea, eb, ec, ed, ee, ef, eg, ok, ol int32
	var bU, om, on, oo, gY, eh, ei, ej, ek, el, em, en, eo, ep, op, oq int32
	var bV, or, os, ot, gZ, eq, er, es, et, eu, ev, ew, ex, ey, ou, ov int32
	var bW, ow, ox, oy, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, oz, oA int32
	var ez, oB, oC, oD, j, k, l, n, o, p, q, r, s, t, oE, oF int32
	var oG, oH, oI, oJ, ag, oK, oL, oM int32
	var ha, oN, oO, aK, J, oP, c, bX, oQ, hb, E, B, oR, aB, oS, hc int64
	var oT, a6, oU, a7, ah, ai, eA, eB, hd, he, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, bY, eQ, bZ, eR, eS, eT, eU, eV int64
	var eW, eX, hf, hg, u, v int64
	H = 0
	ha = 0
	hh = m.G1
	if hh == 2 {
		goto q
	}
	w = l0
	x = l1
	aC = l2
	eY = H
	eZ = H
	e0 = H
	F = H
	aL = H
	e = H
	aK = ha
	J = ha
r:
	hv = m.G1
	if hv == 2 {
		goto s
	}
	f = H
t:
	hC = m.G1
	if hC == 0 {
		goto u
	}
	aD = eY
	aj = eZ
	d = e0
v:
	hG = m.G1
	if hG|aj == 0 {
		goto w
	}
	hH = m.G1
	e2 = 0
	if base.B2i32(hH == e2)|base.B2i32(f == e2) != 0 {
		goto x
	}
	a8 = aD
y:
	hK = m.G1
	if hK == 0 {
		goto z
	}
	e4 = a8
A:
	g = aC
	e5 = e4
B:
	hL = m.G1
	if hL == 0 {
		goto C
	}
	b0 = e5
	h = aL
D:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	c = aK
F:
	hP = m.G1
	if hP == 0 {
		goto G
	}
	a9 = b0
H:
	hS = m.G1
	if hS == 0 {
		goto I
	}
	ap = a9
	b1 = aj
J:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	bb = b1
L:
	ip = m.G1
	if ip == 0 {
		goto M
	}
	aM = bb
N:
	iq = m.G1
	if iq|aM != 0 {
		goto O
	}
	aq = ap >> 1
P:
	iV = m.G1
	if iV == 0 {
		goto Q
	}
	bd = w
	be = x
	b4 = aM
	b5 = F
R:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	iZ = m.G1
	if iZ == 0 {
		goto U
	}
	b6 = bd
	b7 = be
	b8 = aq
	b9 = b4
	ca = b5
j:
	i0 = m.G1
	if i0 != 0 {
		goto V
	}
	fl = base.I32_wrap_i64(c)
W:
	ak = b6
	K = b7
	i = fl
	fm = b9
	fn = ca
X:
	i1 = m.G1
	if i1 == 0 {
		goto Y
	}
	cb = fm
	G = fn
	bX = J
Z:
	i2 = m.G1
	if i2 != 0 {
		goto aa
	}
	if cb == 0 {
		goto ab
	}
	fo = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aO = fo
	fp = base.B2i32(fo&1 == 0)
ac:
	i3 = m.G1
	if fp|i3 == 0 {
		goto ad
	}
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	hb = bX
af:
	bf = aO
	E = hb
ag:
	i6 = m.G1
	if i6 == 0 {
		goto ah
	}
	ar = ak
	au = bf
ai:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	bg = K
ak:
	jF = m.G1
	if jF == 0 {
		goto al
	}
	aE = bg
am:
	jG = m.G1
	if jG|aE != 0 {
		goto an
	}
	al = ar >> 1
ao:
	kb = m.G1
	if kb == 0 {
		goto ap
	}
	fD = aE
	fE = G
aq:
	C = al
	D = fD
	z = au
	A = fE
	B = E
k:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	cS = C
	gF = D
	gG = g
	gH = i
	gI = z
	gJ = f
	cT = d
	gK = A
	gL = h
	gM = e
	hd = c
	he = B
as:
	nx = m.G1
	if nx == 0 {
		goto at
	}
	gN = cS
	cU = gF
	cV = gG
	cW = gH
	cX = gI
	cY = gJ
	cZ = cT
	c0 = gK
	c1 = gL
	c2 = gM
	eC = hd
	eD = he
au:
	ny = m.G1
	if ny == 0 {
		goto av
	}
	bI = gN
aw:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(cY == 9) != 0 {
		goto ax
	}
ay:
	nC = m.G1
	if nC == 0 {
		goto az
	}
	bJ = bI
	c3 = cU
	c4 = cV
	c5 = cW
	c6 = cX
	c7 = cY
	c8 = cZ
	c9 = c0
	da = c1
	db = c2
	eE = eC
	eF = eD
aA:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(c7 == 10) != 0 {
		goto aB
	}
aC:
	nF = m.G1
	if nF == 0 {
		goto aD
	}
	gP = bJ
	dc = c3
	dd = c4
	de = c5
	df = c6
	dg = c7
	dh = c8
	di = c9
	dj = da
	dk = db
	eG = eE
	eH = eF
aE:
	nG = m.G1
	if nG == 0 {
		goto aF
	}
	bK = gP
aG:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(dg == 11) != 0 {
		goto aH
	}
aI:
	nK = m.G1
	if nK == 0 {
		goto aJ
	}
	gQ = bK
	dl = dc
	dm = dd
	dn = de
	do = df
	dp = dg
	dq = dh
	dr = di
	ds = dj
	dt = dk
	eI = eG
	eJ = eH
aK:
	nL = m.G1
	if nL == 0 {
		goto aL
	}
	bL = gQ
aM:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(dp == 12) != 0 {
		goto aN
	}
aO:
	nP = m.G1
	if nP == 0 {
		goto aP
	}
	gR = bL
	du = dl
	dv = dm
	dw = dn
	dx = do
	dy = dp
	dz = dq
	dA = dr
	dB = ds
	dC = dt
	eK = eI
	eL = eJ
aQ:
	nQ = m.G1
	if nQ == 0 {
		goto aR
	}
	bM = gR
aS:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(dy == 13) != 0 {
		goto aT
	}
aU:
	nU = m.G1
	if nU == 0 {
		goto aV
	}
	gS = bM
	dD = du
	dE = dv
	dF = dw
	dG = dx
	dH = dy
	dI = dz
	dJ = dA
	dK = dB
	dL = dC
	eM = eK
	eN = eL
aW:
	nV = m.G1
	if nV == 0 {
		goto aX
	}
	bN = gS
aY:
	nX = m.G1
	if base.B2i32(nX == 0)|base.B2i32(dH == 14) != 0 {
		goto aZ
	}
a0:
	nZ = m.G1
	if nZ == 0 {
		goto a1
	}
	gT = bN
	bO = dD
	dM = dE
	dN = dF
	dO = dG
	dP = dH
	a4 = dI
	dQ = dJ
	dR = dK
	dS = dL
	eO = eM
	eP = eN
a2:
	n0 = m.G1
	if n0 == 0 {
		goto a3
	}
	bP = gT
a4:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(dP == 15) != 0 {
		goto a5
	}
a6:
	n5 = m.G1
	if n5 == 0 {
		goto a7
	}
	gU = bP
	dT = bO
	dU = dM
	dV = dN
	dW = dO
	dX = dP
	aJ = a4
	dY = dQ
	dZ = dR
	d0 = dS
	bY = eO
	eQ = eP
a8:
	n6 = m.G1
	if n6 == 0 {
		goto a9
	}
	bQ = gU
	bR = dT
ba:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(dX == 16) != 0 {
		goto bb
	}
bc:
	ob = m.G1
	if ob == 0 {
		goto bd
	}
	gV = bQ
	d1 = bR
	d2 = dU
	a5 = dV
	d3 = dW
	d4 = dX
	aA = aJ
	d5 = dY
	d6 = dZ
	d7 = d0
	bZ = bY
	eR = eQ
be:
	oc = m.G1
	if oc == 0 {
		goto bf
	}
	bS = gV
	bT = d1
bg:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(d4 == 17) != 0 {
		goto bh
	}
bi:
	oj = m.G1
	if oj == 0 {
		goto bj
	}
	gX = bS
	d8 = bT
	d9 = d2
	ea = a5
	eb = d3
	ec = d4
	ed = aA
	ee = d5
	ef = d6
	eg = d7
	eS = bZ
	eT = eR
bk:
	ok = m.G1
	if ok == 0 {
		goto bl
	}
	bU = gX
bm:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(ec == 18) != 0 {
		goto bn
	}
bo:
	oo = m.G1
	if oo == 0 {
		goto bp
	}
	gY = bU
	eh = d8
	ei = d9
	ej = ea
	ek = eb
	el = ec
	em = ed
	en = ee
	eo = ef
	ep = eg
	eU = eS
	eV = eT
bq:
	op = m.G1
	if op == 0 {
		goto br
	}
	bV = gY
bs:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(el == 19) != 0 {
		goto bt
	}
bu:
	ot = m.G1
	if ot == 0 {
		goto bv
	}
	gZ = bV
	eq = eh
	er = ei
	es = ej
	et = ek
	eu = el
	ev = em
	ew = en
	ex = eo
	ey = ep
	eW = eU
	eX = eV
bw:
	ou = m.G1
	if ou == 0 {
		goto bx
	}
	bW = gZ
by:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(eu == 20) != 0 {
		goto bz
	}
bA:
	oy = m.G1
	if oy == 0 {
		goto bB
	}
	g0 = bW
	g1 = eq
	g2 = er
	g3 = es
	g4 = et
	g5 = eu
	g6 = ev
	g7 = ew
	g8 = ex
	g9 = ey
	hf = eW
	hg = eX
bC:
	oz = m.G1
	if oz == 0 {
		goto bD
	}
	ez = g0
bE:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(g5 == 21) != 0 {
		goto bF
	}
bG:
	oD = m.G1
	if oD == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 52
	hl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(N)))
	hn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(N)+20))
	oN = *(*int64)(unsafe.Add(a, uint32(N)+24))
	oO = *(*int64)(unsafe.Add(a, uint32(N)+32))
	hr = *(*int32)(unsafe.Add(a, uint32(N)+40))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+44))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+48))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	w = hm
	x = hu
	aC = hn
	eY = ho
	eZ = hp
	e0 = hq
	F = hr
	aL = hs
	e = ht
	aK = oN
	J = oO
	goto r
a:
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = t
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI + 4
	oJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+48)) = s
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 52
	m.StepsLeft = b
	return 0
s:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	f = hB
	goto t
u:
	hD = m.G0
	e1 = hD + -64
	m.G0 = e1
	hE = *(*int32)(unsafe.Add(a, _consts[56]))
	hF = *(*int32)(unsafe.Add(a, _consts[57]))
	aD = hE
	aj = base.B2i32(hF != aC)
	d = e1
	goto v
w:
	g = aD
	e5 = aD
	goto B
x:
	m.StepsLeft = b - 1
	hI = Fn6052(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		j = w
		k = x
		l = aC
		n = aD
		o = aj
		p = d
		q = F
		r = aL
		s = e
		u = aK
		v = J
		t = 0
		goto a
	}
	a8 = hI
	goto y
z:
	e3 = base.B2i32(a8&-3 == 0)
	if a8&-3 == 0 {
		gN = w
		cU = x
		cV = aC
		cW = e3
		cX = aj
		cY = f
		cZ = d
		c0 = F
		c1 = aL
		c2 = e
		eC = aK
		eD = J
		goto au
	}
	e4 = e3
	goto A
C:
	e6 = base.B2i32(uint32(w-5) <= 4294967291)
	if uint32(w-5) <= 4294967291 {
		bJ = w
		c3 = x
		c4 = g
		c5 = e6
		c6 = aj
		c7 = f
		c8 = d
		c9 = F
		da = aL
		db = e
		eE = aK
		eF = J
		goto aA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = e6
	h = hM
	goto D
E:
	m.StepsLeft = b - 1
	oP = Fn4261(m, h)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	hO = m.G1
	if hO == e7 {
		j = w
		k = x
		l = g
		n = b0
		o = aj
		p = d
		q = F
		r = h
		s = e
		u = aK
		v = J
		t = e7
		goto a
	}
	c = oP
	goto F
G:
	hQ = base.B2i32(c <= 0)
	if c <= 0 {
		gP = w
		dc = x
		dd = g
		de = hQ
		df = aj
		dg = f
		dh = d
		di = F
		dj = h
		dk = e
		eG = c
		eH = J
		goto aE
	}
	hR = base.B2i32(4294967296 <= uint64(c))
	if 4294967296 <= uint64(c) {
		gQ = w
		dl = x
		dm = g
		dn = hR
		do = aj
		dp = f
		dq = d
		dr = F
		ds = h
		dt = e
		eI = c
		eJ = J
		goto aK
	}
	a9 = base.B2i32(uint32(w) < 2)
	goto H
I:
	if a9 != 0 {
		b6 = w
		b7 = x
		b8 = a9
		b9 = aj
		ca = F
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x+4)))
	e8 = base.B2i32(ba == 2)
	if ba == 2 {
		b6 = w
		b7 = x
		b8 = ba
		b9 = e8
		ca = F
		goto j
	}
	ap = ba
	b1 = e8
	goto J
K:
	hU = m.G1
	if hU == 2 {
		goto bI
	}
	aw = ap
bJ:
	h1 = m.G1
	if h1 == 2 {
		goto bK
	}
	e9 = 0
bL:
	h8 = m.G1
	if h8 == 0 {
		goto bM
	}
	b2 = aw
bN:
	ia = m.G1
	fb = 0
	if base.B2i32(ia == fb)|base.B2i32(e9 == fb) != 0 {
		goto bO
	}
bP:
	ic = m.G1
	if ic == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	io = m.G1
	if io == 1 {
		j = w
		k = x
		l = g
		n = ap
		o = b1
		p = d
		q = F
		r = h
		s = e
		u = c
		v = J
		t = 2
		goto a
	}
	bb = b3
	goto L
bI:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	aw = h0
	goto bJ
bR:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = fc
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	fd = 4
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + fd
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = b2
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + fd
	b3 = 0
	goto c
bK:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	e9 = h7
	goto bL
bM:
	if aw&1 != 0 {
		goto bS
	}
	if aw == 0 {
		goto d
	}
	if aw&2 != 0 {
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if fa&31 != 10 {
		goto d
	}
	b3 = base.B2i32(fa&8192 == 0)
	goto c
bS:
	b3 = int32(uint32(aw) >> 31)
	goto c
d:
	h9 = *(*int32)(unsafe.Add(a, _consts[5]))
	b2 = h9
	goto bN
bO:
	fc = 0
	m.StepsLeft = b - 1
	Fn3962(m, b2, 16829442, fc)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto bR
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if bb != 0 {
		gR = w
		du = x
		dv = g
		dw = ap
		dx = bb
		dy = f
		dz = d
		dA = F
		dB = h
		dC = e
		eK = c
		eL = J
		goto aQ
	}
	aM = base.B2i32(ap&1 == 0)
	goto N
O:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(f == 3) != 0 {
		goto bT
	}
	fj = ap
bU:
	aq = fj
	goto P
bT:
	is = m.G1
	if is == 2 {
		goto bV
	}
	bc = ap
bW:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto bX
	}
	fe = 0
bY:
	if base.B2i32(iz == 0)|base.B2i32(fe == 0) != 0 {
		goto bZ
	}
	fg = bc
b0:
	iJ = m.G1
	if iJ == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iU = m.G1
	if iU == 1 {
		j = w
		k = x
		l = g
		n = ap
		o = aM
		p = d
		q = F
		r = h
		s = e
		u = c
		v = J
		t = 3
		goto a
	}
	fj = fi
	goto bU
bV:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	bc = iy
	goto bW
b2:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = ff
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	fh = 4
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + fh
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = bc
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + fh
	fi = 0
	goto l
bX:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	fe = iG
	goto bY
bZ:
	ff = 0
	m.StepsLeft = b - 1
	iH = Fn5895(m, bc, ff)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		goto b2
	}
	fg = iH
	goto b0
b1:
	fi = fg
	goto l
Q:
	if aq == 0 {
		gS = w
		dD = x
		dE = g
		dF = aq
		dG = aM
		dH = f
		dI = d
		dJ = F
		dK = h
		dL = e
		eM = c
		eN = J
		goto aW
	}
	aN = base.I32_wrap_i64(c)
	fk = base.B2i32(uint32(aq) <= uint32(aN))
	if uint32(aq) <= uint32(aN) {
		ak = w
		K = x
		i = aq
		fm = aN
		fn = fk
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aN
	iW = *(*int32)(unsafe.Add(a, _consts[48]))
	bd = iW
	be = d + 48
	b4 = aN
	b5 = fk
	goto R
S:
	m.StepsLeft = b - 1
	Fn3962(m, bd, 16958012, be)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		j = bd
		k = be
		l = g
		n = aq
		o = b4
		p = d
		q = b5
		r = h
		s = e
		u = c
		v = J
		t = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	fl = b8
	goto W
Y:
	cb = base.B2i32(3 <= uint32(ak))
	G = 0
	bX = 0
	goto Z
aa:
	aO = cb
	fp = e
	goto ac
ab:
	C = ak
	D = K
	z = i
	A = G
	B = bX
	goto k
ad:
	fq = aO >> 1
	bf = fq
	E = base.I64_extend_i32_s(fq)
	goto ag
ae:
	m.StepsLeft = b - 1
	oQ = Fn5897(m, aO)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		j = ak
		k = K
		l = g
		n = i
		o = aO
		p = d
		q = G
		r = h
		s = e
		u = c
		v = bX
		t = 5
		goto a
	}
	hb = oQ
	goto af
ah:
	if E < 0 {
		gT = ak
		bO = K
		dM = g
		dN = i
		dO = bf
		dP = f
		a4 = d
		dQ = G
		dR = h
		dS = e
		eO = c
		eP = E
		goto a2
	}
	if uint64(c) <= uint64(E) {
		gU = ak
		dT = K
		dU = g
		dV = i
		dW = bf
		dX = f
		aJ = d
		dY = G
		dZ = h
		d0 = e
		bY = c
		eQ = E
		goto a8
	}
	cc = base.I32_wrap_i64(c - E)
	i7 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if i7 != 2 {
		goto b3
	}
	cd = cc
b4:
	i8 = base.B2i32(ak == 3)
	if ak == 3 {
		C = i8
		D = K
		z = cd
		A = G
		B = E
		goto k
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ar = i9
	au = cd
	goto ai
b3:
	if uint32(cc) < uint32(i) {
		gV = ak
		d1 = K
		d2 = g
		a5 = i
		d3 = cc
		d4 = f
		aA = d
		d5 = G
		d6 = h
		d7 = e
		bZ = c
		eR = E
		goto be
	}
	cd = i
	goto b4
aj:
	jb = m.G1
	if jb == 2 {
		goto b5
	}
	ax = ar
b6:
	ji = m.G1
	if ji == 2 {
		goto b7
	}
	fr = 0
b8:
	jp = m.G1
	if jp == 0 {
		goto b9
	}
	ce = ax
ca:
	jr = m.G1
	ft = 0
	if base.B2i32(jr == ft)|base.B2i32(fr == ft) != 0 {
		goto cb
	}
cc:
	jt = m.G1
	if jt == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jE = m.G1
	if jE == 1 {
		j = ar
		k = K
		l = g
		n = i
		o = au
		p = d
		q = G
		r = h
		s = e
		u = c
		v = E
		t = 6
		goto a
	}
	bg = cf
	goto ak
b5:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ax = jh
	goto b6
ce:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = fu
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	fv = 4
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + fv
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = ce
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + fv
	cf = 0
	goto e
b7:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	fr = jo
	goto b8
b9:
	if ax&1 != 0 {
		goto cf
	}
	if ax == 0 {
		goto f
	}
	if ax&2 != 0 {
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fs&31 != 10 {
		goto f
	}
	cf = base.B2i32(fs&8192 == 0)
	goto e
cf:
	cf = int32(uint32(ax) >> 31)
	goto e
f:
	jq = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = jq
	goto ca
cb:
	fu = 0
	m.StepsLeft = b - 1
	Fn3962(m, ce, 16829442, fu)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto ce
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if bg != 0 {
		gX = ar
		d8 = bg
		d9 = g
		ea = i
		eb = au
		ec = f
		ed = d
		ee = G
		ef = h
		eg = e
		eS = c
		eT = E
		goto bk
	}
	aE = base.B2i32(ar&1 == 0)
	goto am
an:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(f == 7) != 0 {
		goto cg
	}
	fB = ar
ch:
	al = fB
	goto ao
cg:
	jI = m.G1
	if jI == 2 {
		goto ci
	}
	bh = ar
cj:
	jP = m.G1
	jQ = m.G1
	if jQ == 2 {
		goto ck
	}
	fw = 0
cl:
	if base.B2i32(jP == 0)|base.B2i32(fw == 0) != 0 {
		goto cm
	}
	fy = bh
cn:
	jZ = m.G1
	if jZ == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ka = m.G1
	if ka == 1 {
		j = ar
		k = aE
		l = g
		n = i
		o = au
		p = d
		q = G
		r = h
		s = e
		u = c
		v = E
		t = 7
		goto a
	}
	fB = fA
	goto ch
ci:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	bh = jO
	goto cj
cp:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = fx
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	fz = 4
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + fz
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = bh
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + fz
	fA = 0
	goto m
ck:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	fw = jW
	goto cl
cm:
	fx = 0
	m.StepsLeft = b - 1
	jX = Fn5895(m, bh, fx)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		goto cp
	}
	fy = jX
	goto cn
co:
	fA = fy
	goto m
ap:
	if al&2 != 0 {
		gY = al
		eh = aE
		ei = g
		ej = i
		ek = au
		el = f
		em = d
		en = G
		eo = h
		ep = e
		eU = c
		eV = E
		goto bq
	}
	if al&1 != 0 {
		gZ = al
		eq = aE
		er = g
		es = i
		et = au
		eu = f
		ev = d
		ew = G
		ex = h
		ey = e
		eW = c
		eX = E
		goto bw
	}
	bi = 72
	fC = base.B2i32(al&bi == bi)
	if al&bi == bi {
		g0 = al
		g1 = fC
		g2 = g
		g3 = i
		g4 = au
		g5 = f
		g6 = d
		g7 = G
		g8 = h
		g9 = e
		hf = c
		hg = E
		goto bC
	}
	fD = fC
	fE = al & 207
	goto aq
ar:
	kd = m.G1
	if kd == 2 {
		goto cq
	}
	fF = H
	aF = g
	ay = h
	aP = H
	I = A
	fG = H
	aQ = H
	as = H
	bj = z
	aB = B
cr:
	kr = m.G1
	if kr == 2 {
		goto cs
	}
	L = H
ct:
	ky = m.G1
	if ky == 0 {
		goto cu
	}
	bk = fF
	av = fG
cv:
	kA = m.G1
	if kA == 0 {
		goto cw
	}
	cg = bk
cx:
	kB = m.G1
	fJ = 0
	if base.B2i32(kB == fJ)|base.B2i32(L == fJ) != 0 {
		goto cy
	}
	y = aF
cz:
	lc = m.G1
	if lc == 0 {
		goto cA
	}
	aG = cg
	at = aP
	aH = aQ
cB:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(L == 1) != 0 {
		goto cC
	}
	an = ay
cD:
	li = m.G1
	if li == 0 {
		goto cE
	}
	co = aG
	aT = aH
	bn = as
cF:
	lk = m.G1
	if lk == 0 {
		goto cG
	}
	cq = co
cH:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(L == 2) != 0 {
		goto cI
	}
cJ:
	ln = m.G1
	if ln == 0 {
		goto cK
	}
	fW = cq
cL:
	lo = m.G1
	if lo == 0 {
		goto cM
	}
	br = fW
	az = at
	aU = I
	bs = aT
	bt = bn
cN:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(L == 3) != 0 {
		goto cO
	}
	aV = br
cP:
	lt = m.G1
	if lt == 0 {
		goto cQ
	}
	bu = aV
	f3 = y
	ct = an
	bv = az
	bw = aU
	bx = bs
	by = bt
cR:
	lv = m.G1
	if lv == 0 {
		goto cS
	}
	aW = f3
cT:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(L == 4) != 0 {
		goto cU
	}
	bz = ct
cV:
	l3 = m.G1
	if l3 == 0 {
		goto cW
	}
cX:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(L == 5) != 0 {
		goto cY
	}
cZ:
	l6 = m.G1
	if l6 == 0 {
		goto c0
	}
	bA = bu
	gd = aW
	cw = bz
	bB = bv
	bC = bw
	bD = bx
	bE = by
c1:
	l7 = m.G1
	if l7 == 0 {
		goto c2
	}
	aX = gd
c3:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(L == 6) != 0 {
		goto c4
	}
	cz = cw
c5:
	mC = m.G1
	if mC == 0 {
		goto c6
	}
	bF = cz
c7:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(L == 7) != 0 {
		goto c8
	}
c9:
	mG = m.G1
	if mG == 0 {
		goto da
	}
	aY = bA
	aI = aX
	aZ = bF
	a0 = bB
	a1 = bC
	a2 = bD
	a3 = bE
g:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(L == 8) != 0 {
		goto db
	}
dc:
	mJ = m.G1
	if mJ == 0 {
		goto dd
	}
	cA = aY
	gn = aI
	cB = aZ
	cC = a0
	cD = a1
	cE = a2
	cF = a3
de:
	mK = m.G1
	if mK == 0 {
		goto df
	}
	bG = gn
dg:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(L == 9) != 0 {
		goto dh
	}
di:
	mO = m.G1
	if mO == 0 {
		goto dj
	}
	gp = cA
	gq = bG
	gr = cB
	gs = cC
	gt = cD
	gu = cE
	gv = cF
dk:
	mP = m.G1
	if mP == 0 {
		goto dl
	}
	cG = gq
dm:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(L == 10) != 0 {
		goto dn
	}
do:
	nm = m.G1
	if nm == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	nw = m.G1
	if nw == 1 {
		j = gC
		k = cK
		l = cL
		n = cM
		o = cN
		p = cO
		q = cP
		r = cQ
		s = cR
		u = eA
		v = eB
		t = 8
		goto a
	}
	cS = gE
	gF = cK
	gG = cL
	gH = cM
	gI = cN
	gJ = gD
	cT = cO
	gK = cP
	gL = cQ
	gM = cR
	hd = eA
	he = eB
	goto as
cq:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 44
	kh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(am)))
	kj = *(*int32)(unsafe.Add(a, uint32(am)+8))
	oR = *(*int64)(unsafe.Add(a, uint32(am)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(am)+20))
	kl = *(*int32)(unsafe.Add(a, uint32(am)+24))
	km = *(*int32)(unsafe.Add(a, uint32(am)+28))
	kn = *(*int32)(unsafe.Add(a, uint32(am)+32))
	ko = *(*int32)(unsafe.Add(a, uint32(am)+36))
	kp = *(*int32)(unsafe.Add(a, uint32(am)+40))
	kq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fF = kl
	aF = ki
	ay = kq
	aP = km
	I = kk
	fG = kn
	aQ = ko
	as = kp
	bj = kj
	aB = oR
	goto cr
b:
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(no))) = af
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 4
	ns = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = T
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(ao)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = ac
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 44
	gC = O
	cK = P
	cL = Q
	cM = R
	cN = U
	gD = V
	cO = X
	cP = ab
	cQ = ad
	cR = ae
	eA = ah
	eB = ai
	gE = 0
	goto n
cs:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	L = kx
	goto ct
cu:
	kz = m.G0
	fH = kz - 32
	m.G0 = fH
	bk = base.B2i32(aB < 0)
	av = fH
	goto cv
cw:
	if bk != 0 {
		bu = bk
		f3 = aF
		ct = ay
		bv = aP
		bw = I
		bx = aQ
		by = as
		goto cR
	}
	oS = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	hc = base.I64_rem_u_s(aB, oS)
	fI = base.B2i32(hc != 0)
	if hc != 0 {
		bA = fI
		gd = aF
		cw = ay
		bB = aP
		bC = I
		bD = aQ
		bE = as
		goto c1
	}
	cg = fI
	goto cx
cy:
	ch = 0
	kC = m.G1
	if kC == 2 {
		goto dq
	}
	ci = aF
	cj = 20
	bl = 17962992
	fK = ch
	fL = ch
dr:
	kM = m.G1
	if kM == 2 {
		goto ds
	}
	fM = ch
dt:
	kT = m.G1
	if kT == 0 {
		goto du
	}
	cl = fK
	cm = fL
dv:
	kY = m.G1
	fO = 0
	if base.B2i32(kY == fO)|base.B2i32(fM == fO) != 0 {
		goto dw
	}
	fP = bl
dx:
	k1 = m.G1
	if k1 == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lb = m.G1
	if lb == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = cg
		T = aF
		U = z
		V = f
		W = ay
		X = d
		Y = aP
		Z = I
		aa = aQ
		ab = A
		ac = as
		ad = h
		ae = e
		ah = c
		ai = B
		af = 0
		goto b
	}
	y = fQ
	goto cz
dq:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 20
	kG = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(kG)))
	kH = *(*int32)(unsafe.Add(a, uint32(aR)))
	kI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ci = kH
	cj = kI
	bl = kJ
	fK = kL
	fL = kK
	goto dr
dz:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = 0
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ci
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = cl
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 20
	fQ = 0
	goto o
ds:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 4
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fM = kS
	goto dt
du:
	kU = m.G0
	ck = kU - 16
	m.G0 = ck
	fN = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = fN
	kV = *(*int32)(unsafe.Add(a, uint32(fN+28)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV+12)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+328)))
	cl = kX
	cm = ck
	goto dv
dw:
	m.StepsLeft = b - 1
	kZ = Fn4443(m, cl, ci, cj, bl)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		goto dz
	}
	fP = kZ
	goto dx
dy:
	m.G0 = cm + 16
	fQ = fP
	goto o
cA:
	cn = y + 20
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if ld&1 == 0 {
		goto dA
	}
	bm = cn
dB:
	*(*int64)(unsafe.Add(a, uint32(bm))) = 0
	fR = bm + 16
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = bm + 8
	*(*int64)(unsafe.Add(a, uint32(fS))) = 8589934592
	aG = fS
	at = cn
	aH = fR
	goto cB
dA:
	le = *(*int32)(unsafe.Add(a, uint32(cn)))
	bm = le
	goto dB
cC:
	m.StepsLeft = b - 1
	lg = Fn5007(m, ay)
	a = m.M
	b = m.StepsLeft
	fT = 1
	lh = m.G1
	if lh == fT {
		O = C
		P = D
		Q = g
		R = i
		S = aG
		T = y
		U = z
		V = f
		W = ay
		X = d
		Y = at
		Z = I
		aa = aH
		ab = A
		ac = as
		ad = h
		ae = e
		ah = c
		ai = B
		af = fT
		goto b
	}
	an = lg
	goto cD
cE:
	if y == 0 {
		aY = aG
		aI = y
		aZ = an
		a0 = at
		a1 = I
		a2 = aH
		a3 = as
		goto g
	}
	if y&3 != 0 {
		aY = aG
		aI = y
		aZ = an
		a0 = at
		a1 = I
		a2 = aH
		a3 = as
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(y)))
	if lj&31 != 12 {
		aY = aG
		aI = y
		aZ = an
		a0 = at
		a1 = I
		a2 = aH
		a3 = as
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(y+16)))
	fV = fU & -2
	co = fV
	aT = fV
	bn = fU
	goto cF
cG:
	bo = co
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 17962992 {
		fW = bo
		goto cL
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bo+52)))
	if cp != 0 {
		bo = cp
		goto dC
	}
	cq = cp
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn3988(m, aT, 17962992)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = cq
		T = y
		U = z
		V = f
		W = an
		X = d
		Y = at
		Z = I
		aa = aT
		ab = A
		ac = bn
		ad = h
		ae = e
		ah = c
		ai = B
		af = 2
		goto b
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if bn&1 == 0 {
		goto dD
	}
	bp = at
dE:
	cr = bp + 8
	bq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if bq&512 != 0 {
		cA = cr
		gn = y
		cB = an
		cC = bp
		cD = I
		cE = aT
		cF = bq
		goto de
	}
	cs = I & 128
	fX = 64
	fY = I & fX
	if fY != 0 {
		goto dF
	}
	fZ = 9
dG:
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs | fZ | bq
	if cs != 0 {
		goto dH
	}
	f0 = 3
dI:
	if fY != 0 {
		goto dJ
	}
	f1 = 1
dK:
	br = f0
	az = bp
	aU = f1
	bs = cs
	bt = bq
	goto cN
dD:
	lp = *(*int32)(unsafe.Add(a, uint32(at)))
	bp = lp
	goto dE
dF:
	fZ = fX
	goto dG
dH:
	f0 = 1
	goto dI
dJ:
	f1 = 2
	goto dK
cO:
	m.StepsLeft = b - 1
	lr = Fn9634(m, bj, br, aU, an, aB)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = br
		T = y
		U = z
		V = f
		W = an
		X = d
		Y = az
		Z = aU
		aa = bs
		ab = A
		ac = bt
		ad = h
		ae = e
		ah = c
		ai = B
		af = 3
		goto b
	}
	aV = lr
	goto cP
cQ:
	if aV == -1 {
		gp = aV
		gq = y
		gr = an
		gs = az
		gt = aU
		gu = bs
		gv = bt
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV
	*(*int32)(unsafe.Add(a, uint32(az+4))) = bj
	f2 = az + 8
	lu = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = lu | 260
	m.G0 = av + 32
	gC = C
	cK = D
	cL = g
	cM = i
	cN = z
	gD = f
	cO = d
	cP = A
	cQ = h
	cR = e
	eA = c
	eB = B
	gE = y
	goto n
cS:
	lw = *(*int32)(unsafe.Add(a, _consts[48]))
	aW = lw
	goto cT
cU:
	f4 = 0
	ly = m.G1
	if ly == 2 {
		goto dL
	}
	a6 = aB
	f6 = f4
dM:
	lE = m.G1
	if lE == 2 {
		goto dN
	}
	f7 = f4
dO:
	lL = m.G1
	if lL == 0 {
		goto dP
	}
	cu = f6
dQ:
	lM = m.G1
	ga = 0
	if base.B2i32(lM == ga)|base.B2i32(f7 == ga) != 0 {
		goto dR
	}
	gb = cu
dS:
	lP = m.G1
	if lP == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	lZ = m.G1
	if lZ == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = bu
		T = aW
		U = z
		V = f
		W = ct
		X = d
		Y = bv
		Z = bw
		aa = bx
		ab = A
		ac = by
		ad = h
		ae = e
		ah = c
		ai = B
		af = 4
		goto b
	}
	bz = cv
	goto cV
dL:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(lC)))
	oT = *(*int64)(unsafe.Add(a, uint32(f5)))
	lD = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	a6 = oT
	f6 = lD
	goto dM
dU:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = 0
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int64)(unsafe.Add(a, uint32(gc))) = a6
	*(*int32)(unsafe.Add(a, uint32(gc)+8)) = cu
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 12
	cv = 0
	goto h
dN:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	f7 = lK
	goto dO
dP:
	f8 = base.B2i32(2147483647 < uint64(a6+1073741824))
	if f8 != 0 {
		cu = f8
		goto dQ
	}
	f9 = 1
	cv = base.I32_wrap_i64(a6)<<(uint(f9)%32) | f9
	goto h
dR:
	m.StepsLeft = b - 1
	lN = Fn3258(m, a6)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dU
	}
	gb = lN
	goto dS
dT:
	cv = gb
	goto h
cW:
	*(*int32)(unsafe.Add(a, uint32(av))) = bz
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16984156, av)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = bu
		T = aW
		U = z
		V = f
		W = bz
		X = d
		Y = bv
		Z = bw
		aa = bx
		ab = A
		ac = by
		ad = h
		ae = e
		ah = c
		ai = B
		af = 5
		goto b
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	l8 = *(*int32)(unsafe.Add(a, _consts[48]))
	aX = l8
	goto c3
c4:
	ge = 0
	ma = m.G1
	if ma == 2 {
		goto dV
	}
	a7 = aB
	gg = ge
dW:
	mg = m.G1
	if mg == 2 {
		goto dX
	}
	gh = ge
dY:
	mn = m.G1
	if mn == 0 {
		goto dZ
	}
	cx = gg
d0:
	mo = m.G1
	gk = 0
	if base.B2i32(mo == gk)|base.B2i32(gh == gk) != 0 {
		goto d1
	}
	gl = cx
d2:
	mr = m.G1
	if mr == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	mB = m.G1
	if mB == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = bA
		T = aX
		U = z
		V = f
		W = cw
		X = d
		Y = bB
		Z = bC
		aa = bD
		ab = A
		ac = bE
		ad = h
		ae = e
		ah = c
		ai = B
		af = 6
		goto b
	}
	cz = cy
	goto c5
dV:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 12
	me = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(me)))
	oU = *(*int64)(unsafe.Add(a, uint32(gf)))
	mf = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	a7 = oU
	gg = mf
	goto dW
d4:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int64)(unsafe.Add(a, uint32(gm))) = a7
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = cx
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 12
	cy = 0
	goto i
dX:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	gh = mm
	goto dY
dZ:
	gi = base.B2i32(2147483647 < uint64(a7+1073741824))
	if gi != 0 {
		cx = gi
		goto d0
	}
	gj = 1
	cy = base.I32_wrap_i64(a7)<<(uint(gj)%32) | gj
	goto i
d1:
	m.StepsLeft = b - 1
	mp = Fn3258(m, a7)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		goto d4
	}
	gl = mp
	goto d2
d3:
	cy = gl
	goto i
c6:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cz
	mD = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = mD
	bF = av + 16
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn3962(m, aX, 16985059, bF)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = bA
		T = aX
		U = z
		V = f
		W = bF
		X = d
		Y = bB
		Z = bC
		aa = bD
		ab = A
		ac = bE
		ad = h
		ae = e
		ah = c
		ai = B
		af = 7
		goto b
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	m.StepsLeft = b - 1
	Fn3989(m, aI, 16829635)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = aY
		T = aI
		U = z
		V = f
		W = aZ
		X = d
		Y = a0
		Z = a1
		aa = a2
		ab = A
		ac = a3
		ad = h
		ae = e
		ah = c
		ai = B
		af = 8
		goto b
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	mL = *(*int32)(unsafe.Add(a, _consts[59]))
	bG = mL
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn3962(m, bG, 16983512, 0)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = cA
		T = bG
		U = z
		V = f
		W = cB
		X = d
		Y = cC
		Z = cD
		aa = cE
		ab = A
		ac = cF
		ad = h
		ae = e
		ah = c
		ai = B
		af = 9
		goto b
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	mQ = *(*int32)(unsafe.Add(a, _consts[60]))
	cG = mQ
	goto dm
dn:
	mS = m.G1
	if mS == 2 {
		goto d5
	}
	bH = cG
	cH = 16834031
d6:
	mZ = m.G1
	if mZ == 2 {
		goto d7
	}
	cI = 0
d8:
	m6 = m.G1
	gx = 0
	if base.B2i32(m6 == gx)|base.B2i32(cI == gx) != 0 {
		goto d9
	}
	cJ = bH
ea:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(cI == 1) != 0 {
		goto eb
	}
ec:
	nb = m.G1
	if nb == 0 {
		goto ed
	}
ee:
	nl = m.G1
	if nl == 1 {
		O = C
		P = D
		Q = g
		R = i
		S = gp
		T = cG
		U = z
		V = f
		W = gr
		X = d
		Y = gs
		Z = gt
		aa = gu
		ab = A
		ac = gv
		ad = h
		ae = e
		ah = c
		ai = B
		af = 10
		goto b
	}
	goto do
d5:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 8
	mW = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(gw)))
	mY = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	bH = mX
	cH = mY
	goto d6
p:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = gA
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gz
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = cH
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 8
	goto ee
d7:
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 - 4
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	cI = m5
	goto d8
d9:
	m.StepsLeft = b - 1
	m7 = Fn4061(m, bH, cH)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		gz = bH
		gA = 0
		goto p
	}
	cJ = m7
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn4091(m, cJ)
	a = m.M
	b = m.StepsLeft
	gy = 1
	na = m.G1
	if na == gy {
		gz = cJ
		gA = gy
		goto p
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = cT - -64
	m.StepsLeft = b
	return cS
av:
	nz = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = nz
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3962(m, bI, 16984521, 0)
	a = m.M
	b = m.StepsLeft
	nB = m.G1
	if nB == 1 {
		j = bI
		k = cU
		l = cV
		n = cW
		o = cX
		p = cZ
		q = c0
		r = c1
		s = c2
		u = eC
		v = eD
		t = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gO = 1
	m.StepsLeft = b - 1
	Fn8570(m, bJ, gO, 4)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == gO {
		j = bJ
		k = c3
		l = c4
		n = c5
		o = c6
		p = c8
		q = c9
		r = da
		s = db
		u = eE
		v = eF
		t = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	nH = *(*int32)(unsafe.Add(a, _consts[48]))
	bK = nH
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3962(m, bK, 16983903, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		j = bK
		k = dc
		l = dd
		n = de
		o = df
		p = dh
		q = di
		r = dj
		s = dk
		u = eG
		v = eH
		t = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	nM = *(*int32)(unsafe.Add(a, _consts[48]))
	bL = nM
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3962(m, bL, 16984624, 0)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		j = bL
		k = dl
		l = dm
		n = dn
		o = do
		p = dq
		q = dr
		r = ds
		s = dt
		u = eI
		v = eJ
		t = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	nR = *(*int32)(unsafe.Add(a, _consts[48]))
	bM = nR
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3962(m, bM, 16984132, 0)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		j = bM
		k = du
		l = dv
		n = dw
		o = dx
		p = dz
		q = dA
		r = dB
		s = dC
		u = eK
		v = eL
		t = 13
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	nW = *(*int32)(unsafe.Add(a, _consts[48]))
	bN = nW
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3962(m, bN, 16983463, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		j = bN
		k = dD
		l = dE
		n = dF
		o = dG
		p = dI
		q = dJ
		r = dK
		s = dL
		u = eM
		v = eN
		t = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	n1 = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = n1
	n2 = *(*int32)(unsafe.Add(a, _consts[48]))
	bP = n2
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn3962(m, bP, 16984156, a4)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		j = bP
		k = bO
		l = dM
		n = dN
		o = dO
		p = a4
		q = dQ
		r = dR
		s = dS
		u = eO
		v = eP
		t = 15
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	n7 = *(*int32)(unsafe.Add(a, uint32(dT+8)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+32)) = n7
	*(*uint32)(unsafe.Add(a, uint32(aJ)+36)) = uint32(bY)
	n8 = *(*int32)(unsafe.Add(a, _consts[48]))
	bQ = n8
	bR = aJ + 32
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3962(m, bQ, 16958060, bR)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		j = bQ
		k = bR
		l = dU
		n = dV
		o = dW
		p = aJ
		q = dY
		r = dZ
		s = d0
		u = bY
		v = eQ
		t = 16
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	od = *(*int32)(unsafe.Add(a, uint32(d1+8)))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = od
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = a5
	gW = base.I32_wrap_i64(bZ) - a5
	oe = *(*int32)(unsafe.Add(a, _consts[58]))
	of = base.I32_rem_u_s(gW, oe)
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = gW - of
	og = *(*int32)(unsafe.Add(a, _consts[48]))
	bS = og
	bT = aA + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3962(m, bS, 16958111, bT)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		j = bS
		k = bT
		l = d2
		n = a5
		o = d3
		p = aA
		q = d5
		r = d6
		s = d7
		u = bZ
		v = eR
		t = 17
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	ol = *(*int32)(unsafe.Add(a, _consts[48]))
	bU = ol
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn3962(m, bU, 16984056, 0)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		j = bU
		k = d8
		l = d9
		n = ea
		o = eb
		p = ed
		q = ee
		r = ef
		s = eg
		u = eS
		v = eT
		t = 18
		goto a
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	oq = *(*int32)(unsafe.Add(a, _consts[48]))
	bV = oq
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn3962(m, bV, 16983407, 0)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		j = bV
		k = eh
		l = ei
		n = ej
		o = ek
		p = em
		q = en
		r = eo
		s = ep
		u = eU
		v = eV
		t = 19
		goto a
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	ov = *(*int32)(unsafe.Add(a, _consts[48]))
	bW = ov
	goto by
bz:
	m.StepsLeft = b - 1
	Fn3962(m, bW, 16983351, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		j = bW
		k = eq
		l = er
		n = es
		o = et
		p = ev
		q = ew
		r = ex
		s = ey
		u = eW
		v = eX
		t = 20
		goto a
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	oA = *(*int32)(unsafe.Add(a, _consts[48]))
	ez = oA
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn3962(m, ez, 16984849, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		j = ez
		k = g1
		l = g2
		n = g3
		o = g4
		p = g6
		q = g7
		r = g8
		s = g9
		u = hf
		v = hg
		t = 21
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, km, kn, ko, kp, kq, H, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, v, u, s, gv, gw, gx, w, gy, x, t, kB, kC, kD, kE, kF int32
	var kG, kH, d, kI, kJ, gz, gA, A, B, C, c, kK, gB, kL, bV, O int32
	var kM, gC, kN, kO, kP, kQ, kR, kS, kT, bW, kU, kV, kW, kX, kY, kZ int32
	var k0, k1, gD, gE, k2, k3, gF, k4, k5, k6, k7, k8, k9, gG, la, lb int32
	var lc, ld, le, gH, lf, E, lg, lh, bX, li, gI, gJ, gK, aV, aW, aq int32
	var gL, lj, lk, ll, bY, lm, ln, gM, lo, bZ, lp, lq, lr, gN, ls, gO int32
	var b0, gP, gQ, gR, gS, gT, b1, b2, b3, b4, lt, b5, lu, gU, lv, ee int32
	var ef, lw, lx, aX, ly, lz, lA, lB, lC, lD, lE, lF, b6, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, gV, lO, lP, lQ, lR, lS, lT, lU, gW, lV, lW int32
	var lX, lY, lZ, gX, l3, gY, l4, P, ar, gZ, eg, b7, eh, g0, l5, g1 int32
	var l6, b8, F, l7, l8, l9, ma, mb, mc, md, me, b9, mf, mg, mh, mi int32
	var mj, mk, ml, mm, g2, g3, mn, mo, g4, mp, mq, mr, ms, mt, mu, g5 int32
	var mv, mw, mx, my, mz, g6, mA, D, mB, g7, mC, ca, ei, mD, g8, g9 int32
	var ha, as, hb, ae, at, hc, mE, mF, hd, mG, cb, cc, mH, mI, mJ, aY int32
	var mK, mL, cd, mM, mN, mO, ej, mP, ce, mQ, he, ek, mR, mS, mT, mU int32
	var mV, aZ, mW, mX, mY, mZ, m0, I, el, a0, hf, hg, m1, m2, m3, m4 int32
	var m5, m6, m7, em, m8, hh, hi, hj, m9, hk, en, cf, na, hl, nb, nc int32
	var eo, nd, hm, ne, nf, hn, ho, hp, hq, ng, nh, ni, nj, nk, nl, a1 int32
	var nm, nn, no, ep, np, hr, nq, hs, cg, ch, ht, hu, hv, hw, hx, eq int32
	var er, au, af, av, nr, ci, ns, nt, nu, nv, nw, cj, nx, ny, nz, nA int32
	var ck, aw, hy, hz, nB, nC, nD, nE, nF, nG, nH, es, nI, nJ, hA, cl int32
	var cm, nK, hB, nL, nM, V, nN, hC, hD, nO, nP, hE, et, eu, nQ, nR int32
	var hF, nS, nT, nU, nV, hG, hH, hI, hJ, nW, nX, nY, nZ, n0, n1, cn int32
	var n2, n3, n4, hK, n5, G, n6, hL, hM, hN, n7, n8, hO, hP, co, a2 int32
	var ax, n9, oa, ob, cp, oc, hQ, od, ev, ew, oe, of, a3, og, oh, oi int32
	var oj, ok, ol, om, on, cq, oo, op, oq, or, os, ot, ou, ov, hR, ow int32
	var ox, oy, oz, oA, oB, oC, hS, oD, oE, oF, oG, oH, hT, oI, hU, oJ int32
	var ex, cr, ey, ez, eA, eB, eC, eD, eE, oK, oL, oM, eF, oN, hV, cs int32
	var eG, eH, eI, eJ, eK, eL, eM, oO, ct, oP, oQ, oR, eN, oS, W, Q int32
	var X, hW, hX, hY, ay, az, aA, oT, hZ, h0, eO, K, ag, oU, oV, oW int32
	var a4, oX, h1, oY, oZ, o0, o1, o2, o3, o4, o5, cu, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, h2, pe, pf, h3, pg, ph, pi, pj, pk, pl, h4, pm int32
	var pn, po, pp, pq, h5, pr, eP, ps, h6, pt, cv, h7, eQ, eR, pu, pv int32
	var pw, px, py, pz, pA, pB, cw, pC, pD, pE, pF, pG, pH, pI, pJ, h8 int32
	var pK, pL, h9, pM, pN, pO, pP, pQ, pR, ia, pS, pT, pU, pV, pW, ib int32
	var pX, ic, ah, a5, pY, a6, pZ, p0, p1, cx, p2, p3, p4, eS, p5, cy int32
	var cz, cA, eT, eU, eV, eW, eX, eY, p6, p7, p8, eZ, p9, cB, e0, a7 int32
	var cC, cD, cE, cF, cG, cH, qa, a8, qb, qc, qd, cI, qe, e1, qf, qg int32
	var qh, qi, qj, e2, qk, ql, qm, e3, id, e4, qn, qo, qp, qq, qr, qs int32
	var qt, a9, qu, qv, ba, cJ, e5, qw, ie, ig, qx, qy, bb, qz, bc, qA int32
	var e6, e7, qB, ih, qC, qD, ai, qE, qF, qG, qH, qI, bd, qJ, qK, qL int32
	var ii, qM, cK, cL, cM, qN, qO, qP, qQ, qR, qS, e8, qT, qU, qV, ij int32
	var qW, be, qX, qY, cN, bf, cO, ik, e9, fa, fb, fc, cP, fd, fe, qZ int32
	var cQ, q0, ff, q1, q2, q3, q4, q5, aB, q6, q7, q8, q9, ra, rb, cR int32
	var cS, cT, bg, il, im, rc, rd, re, rf, rg, rh, ri, bh, rj, in, aC int32
	var cU, rk, rl, io, ip, rm, bi, rn, ro, iq, cV, rp, ir, rq, rr, cW int32
	var rs, is, it, rt, ru, iu, aj, cX, rv, rw, rx, cY, bj, ry, rz, iv int32
	var rA, bk, rB, rC, rD, rE, rF, rG, iw, rH, cZ, c0, c1, c2, rI, rJ int32
	var rK, rL, rM, rN, aD, rO, rP, rQ, ix, rR, fg, rS, iy, iz, iA, iB int32
	var iC, iD, iE, iF, fh, iG, iH, rT, iI, bl, aE, aF, aG, aH, aI, aJ int32
	var ak, aK, aL, rU, c3, rV, rW, rX, bm, rY, c4, rZ, r0, r1, bn, r2 int32
	var iJ, r3, r4, r5, r6, r7, fi, r8, r9, sa, c5, fj, iK, sb, sc, sd int32
	var se, sf, sg, sh, iL, si, sj, fk, sk, iM, sl, sm, iN, sn, so, sp int32
	var sq, sr, ss, st, fl, su, sv, sw, iO, sx, c6, sy, sz, sA, fm, sB int32
	var c7, bo, c8, iP, fn, fo, fp, fq, c9, fr, fs, sC, da, sD, ft, sE int32
	var sF, sG, sH, sI, aM, sJ, sK, sL, sM, sN, sO, db, dc, dd, bp, iQ int32
	var iR, sP, sQ, sR, sS, sT, sU, sV, bq, sW, iS, aN, de, sX, sY, iT int32
	var iU, sZ, br, s0, s1, iV, df, s2, iW, s3, s4, dg, s5, iX, iY, s6 int32
	var s7, iZ, al, dh, s8, s9, ta, di, bs, tb, tc, i0, td, bt, te, tf int32
	var tg, th, ti, tj, i1, tk, dj, dk, dl, dm, tl, tm, tn, to, tp, tq int32
	var aO, tr, ts, tt, i2, tu, fu, tv, i3, fv, dn, fw, fx, fy, fz, fA int32
	var do, fB, fC, tw, tx, dp, ty, i4, tz, tA, tB, tC, tD, i5, tE, tF int32
	var dq, i6, tG, tH, tI, tJ, tK, tL, tM, i7, tN, tO, i8, bu, tP, tQ int32
	var fD, i9, tR, fE, ja, fF, tS, jb, tT, tU, fG, tV, tW, tX, tY, tZ int32
	var t0, t1, jc, t2, t3, t4, jd, t5, fH, t6, je, fI, L, jf, Y, fJ int32
	var jg, jh, Z, ji, dr, t7, R, jj, N, aa, aP, S, jk, t8, bv, ds int32
	var t9, aQ, bw, ua, dt, am, bx, by, jl, jm, fK, jn, bz, fL, jo, fM int32
	var fN, fO, fP, bA, fQ, fR, ub, fS, jp, jq, uc, jr, du, ud, ue, uf int32
	var dv, dw, ug, uh, dx, dy, dz, fT, ui, uj, uk, ul, um, un, fU, uo int32
	var up, uq, dA, fV, fW, ur, us, ut, uu, uv, uw, ux, uy, js, jt, uz int32
	var uA, ju, uB, uC, uD, uE, uF, uG, uH, fX, uI, uJ, uK, jv, uL, bB int32
	var uM, uN, jw, jx, jy, jz, jA, jB, jC, jD, fY, jE, jF, uO, jG, fZ int32
	var f0, f1, f2, f3, dB, f4, bC, f5, f6, uP, jH, uQ, f7, f8, uR, uS int32
	var uT, jI, bD, dC, f9, dD, dE, dF, dG, bE, dH, dI, uU, jJ, dJ, uV int32
	var dK, uW, uX, uY, uZ, u0, dL, u1, u2, u3, jK, jL, jM, u4, u5, u6 int32
	var u7, u8, u9, va, ga, vb, vc, gb, jN, vd, dM, dN, gc, ve, jO, vf int32
	var vg, ab, vh, gd, vi, vj, vk, jP, vl, vm, jQ, jR, jS, vn, vo, vp int32
	var vq, vr, vs, dO, vt, vu, vv, jT, vw, bF, vx, vy, vz, vA, vB, vC int32
	var vD, vE, dP, vF, vG, vH, vI, vJ, vK, vL, vM, jU, vN, vO, vP, vQ int32
	var vR, vS, vT, jV, vU, vV, vW, vX, vY, jW, vZ, jX, v0, bG, bH, dQ int32
	var ge, dR, jY, jZ, bI, dS, dT, dU, v1, gf, dV, dW, dX, j0, dY, gg int32
	var j1, dZ, T, bJ, d0, d1, d2, d3, an, aR, aS, d4, v2, j2, d5, v3 int32
	var j3, d6, gh, d7, d8, v4, d9, gi, j4, v5, j5, j6, bK, bL, ac, aT int32
	var bM, bN, bO, bP, ao, bQ, bR, v6, j7, j8, v7, gj, v8, v9, wa, wb int32
	var wc, gk, wd, we, wf, bS, j9, ka, wg, wh, wi, wj, wk, wl, wm, kb int32
	var wn, kc, wo, ea, eb, wp, kd, gl, wq, wr, ap, ws, gm, ke, wt, kf int32
	var kg, wu, wv, ww, wx, wy, wz, gn, wA, wB, wC, kh, wD, ki, y, z int32
	var wE, e, f, g, h, i, j, k, l, n, o, p, wF, wG, wH, wI int32
	var wJ, wK, J, wL, wM, wN int32
	var wO, q, gp, kj, aU, gq, gr, ad, gs, kk, gt, kl, wP, bT, wQ, gu float64
	var ec, ed, bU, r float64
	_, _, _, _ = nR, rC, tf, v4
	U = 0
	km = m.G1
	if km == 2 {
		goto M
	}
	v = l0
	u = l1
	s = l2
	gv = U
	gw = U
	gx = U
	w = U
	gy = U
	x = U
	t = U
	q = float64(0)
N:
	kB = m.G1
	if kB == 2 {
		goto O
	}
	d = U
P:
	kI = m.G1
	if kI == 0 {
		goto Q
	}
	A = gv
	B = gw
	C = gx
	c = gy
R:
	kK = m.G1
	if kK == 0 {
		goto S
	}
	bV = A
	O = B
T:
	kM = m.G1
	gC = 0
	if base.B2i32(kM == gC)|base.B2i32(d == gC) != 0 {
		goto U
	}
	E = bV
V:
	lg = m.G1
	if lg == 0 {
		goto W
	}
	bX = C
X:
	li = m.G1
	if li == 0 {
		goto Y
	}
	gJ = u
	gK = bX
	aV = w
Z:
	aW = gJ
	aq = gK
	gL = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = m.G1
	if lj == 0 {
		goto ab
	}
	bY = gL
ac:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 1) != 0 {
		goto ad
	}
	bZ = bY
ae:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 2) != 0 {
		goto af
	}
	gN = bZ
ag:
	ls = m.G1
	if ls == 0 {
		goto ah
	}
	gR = aW
	gS = aq
	gT = gN
ai:
	b1 = gR
	b2 = gS
	b3 = aV
	b4 = gT
aj:
	lt = m.G1
	if lt != 0 {
		goto ak
	}
	b5 = base.B2i32(E == 0)
al:
	lu = m.G1
	if lu == 0 {
		goto am
	}
	ef = b5
an:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(d == 3) != 0 {
		goto ao
	}
ap:
	aX = ef
i:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(d == 4) != 0 {
		goto aq
	}
	gY = aX
ar:
	l4 = m.G1
	if l4 == 0 {
		y = E
		z = c
		goto b
	}
	P = gY
	ar = b1
	gZ = E
	eg = O
	b7 = b2
	eh = b3
	g0 = b4
as:
	l5 = m.G1
	if l5 == 0 {
		goto at
	}
	b8 = gZ
	F = g0
au:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(d == 5) != 0 {
		goto av
	}
	D = eg
aw:
	mB = m.G1
	if mB == 0 {
		goto ax
	}
	ca = b8
	ei = eh
ay:
	mD = m.G1
	if mD == 0 {
		goto az
	}
	g9 = ca
	ha = b7
	as = t
aA:
	hb = ar
	ae = g9
	at = ha
	hc = ei
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = m.G1
	if mE == 0 {
		goto aC
	}
	cb = hb
	cc = hc
aD:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(d == 6) != 0 {
		goto aE
	}
	aY = cc
aF:
	mK = m.G1
	if mK == 0 {
		goto aG
	}
	cd = cb
aH:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 7) != 0 {
		goto aI
	}
	ej = cd
aJ:
	mP = m.G1
	if mP == 0 {
		goto aK
	}
	ce = ej
aL:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(d == 8) != 0 {
		goto aM
	}
	hr = ce
aN:
	nq = m.G1
	if nq == 0 {
		goto aO
	}
	hu = hr
	hv = ae
	hw = at
	hx = aY
aP:
	eq = hu
	er = hv
	au = hw
	af = hx
	av = as
aQ:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 9) != 0 {
		goto aR
	}
	G = er
aS:
	n6 = m.G1
	if n6 == 0 {
		goto aT
	}
	co = P
	a2 = eq
	ax = s
aU:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(d == 10) != 0 {
		goto aV
	}
aW:
	ob = m.G1
	if ob == 0 {
		goto aX
	}
	cp = co
aY:
	oc = m.G1
	if oc == 0 {
		goto aZ
	}
	ew = cp
a0:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(d == 11) != 0 {
		goto a1
	}
a2:
	a3 = ew
j:
	og = m.G1
	if base.B2i32(og == 0)|base.B2i32(d == 12) != 0 {
		goto a3
	}
	hU = a3
a4:
	oJ = m.G1
	if oJ == 0 {
		y = G
		z = c
		goto b
	}
	ex = hU
	cr = a2
	ey = ax
	ez = G
	eA = D
	eB = au
	eC = af
	eD = F
	eE = av
a5:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(d == 13) != 0 {
		goto a6
	}
	eF = ez
a7:
	oN = m.G1
	if oN == 0 {
		y = eF
		z = c
		goto b
	}
	hV = ex
	cs = cr
	eG = ey
	eH = eF
	eI = eA
	eJ = eB
	eK = eC
	eL = eD
	eM = eE
a8:
	oO = m.G1
	if oO != 0 {
		goto a9
	}
	ct = cs + 16
ba:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 14) != 0 {
		goto bb
	}
	eN = eH
bc:
	oS = m.G1
	if oS == 0 {
		y = eN
		z = c
		goto b
	}
	W = ct
	Q = cs
	X = eG
	hW = eN
	hX = eI
	hY = eJ
	ay = eK
	az = eL
	aA = eM
bd:
	oT = m.G1
	if oT == 0 {
		goto be
	}
	eO = hW
	K = hX
	ag = hY
bf:
	oU = m.G1
	if oU == 0 {
		goto bg
	}
	a4 = eO
bh:
	oX = m.G1
	if a4 != 0 {
		goto bi
	}
	h1 = 1
bj:
	if h1 != 0 {
		goto bk
	}
	h6 = a4
bl:
	pt = m.G1
	if pt == 0 {
		goto bm
	}
	eQ = h6
	eR = K
bn:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(d == 16) != 0 {
		goto bo
	}
	ic = eQ
bp:
	ah = ic
	a5 = eR
c:
	pY = m.G1
	if pY != 0 {
		goto bq
	}
	a6 = c + 8
br:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(d == 17) != 0 {
		goto bs
	}
	cx = ah
bt:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(d == 18) != 0 {
		goto bu
	}
	eS = cx
bv:
	p5 = m.G1
	if p5 == 0 {
		y = eS
		z = c
		goto b
	}
	cy = W
	cz = Q
	cA = X
	eT = eS
	eU = a6
	eV = ag
	eW = ay
	eX = az
	eY = aA
bw:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(d == 19) != 0 {
		goto bx
	}
	eZ = eT
by:
	p9 = m.G1
	if p9 == 0 {
		y = eZ
		z = c
		goto b
	}
	cB = cy
	e0 = cz
	a7 = cA
	cC = eZ
	cD = eU
	cE = eV
	cF = eW
	cG = eX
	cH = eY
bz:
	qa = m.G1
	if qa != 0 {
		goto bA
	}
	a8 = e0 + 24
bB:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(d == 20) != 0 {
		goto bC
	}
	cI = cB
bD:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(d == 21) != 0 {
		goto bE
	}
	be = a7
bF:
	qX = m.G1
	if qX == 0 {
		goto bG
	}
	cN = cI
	bf = a8
	cO = be
	ik = cC
	e9 = d
	fa = cD
	fb = cE
	fc = cF
	cP = c
	fd = cG
	fe = cH
	gp = q
bH:
	qZ = m.G1
	if qZ != 0 {
		goto bI
	}
	cQ = bf + 40
bJ:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(e9 == 22) != 0 {
		goto bK
	}
	fg = cQ
bL:
	rS = m.G1
	if rS == 0 {
		y = fg
		z = cP
		goto b
	}
	iy = cN
	iz = bf
	iA = cO
	iB = fg
	iC = e9
	iD = fa
	iE = fb
	iF = fc
	fh = cP
	iG = fd
	iH = fe
	kj = gp
bM:
	rT = m.G1
	if rT == 0 {
		goto bN
	}
	iI = iy
	bl = iz
	aE = iA
	aF = iB
	aG = iC
	aH = iD
	aI = iE
	aJ = iF
	ak = fh
	aK = iG
	aL = iH
	aU = kj
bO:
	rU = m.G1
	if rU != 0 {
		goto bP
	}
	c3 = bl + 16
bQ:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(aG == 23) != 0 {
		goto bR
	}
	bm = c3
bS:
	rY = m.G1
	if rY != 0 {
		goto bT
	}
	c4 = bl + 32
bU:
	rZ = m.G1
	if base.B2i32(rZ == 0)|base.B2i32(aG == 24) != 0 {
		goto bV
	}
	bn = c4
bW:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(aG == 25) != 0 {
		goto bX
	}
	c6 = bm
bY:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(aG == 26) != 0 {
		goto bZ
	}
	fm = aF
b0:
	sB = m.G1
	if sB == 0 {
		y = fm
		z = ak
		goto b
	}
	c7 = c6
	bo = bn
	c8 = aE
	iP = fm
	fn = aG
	fo = aH
	fp = aI
	fq = aJ
	c9 = ak
	fr = aK
	fs = aL
	gq = aU
b1:
	sC = m.G1
	if sC != 0 {
		goto b2
	}
	da = bo + 40
b3:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(fn == 27) != 0 {
		goto b4
	}
	fu = da
b5:
	tv = m.G1
	if tv == 0 {
		y = fu
		z = c9
		goto b
	}
	i3 = c7
	fv = bo
	dn = c8
	fw = fu
	fx = fn
	fy = fo
	fz = fp
	fA = fq
	do = c9
	fB = fr
	fC = fs
	gr = gq
b6:
	tw = m.G1
	if tw == 0 {
		goto b7
	}
	dp = i3
b8:
	ty = m.G1
	if base.B2i32(ty == 0)|base.B2i32(fx == 28) != 0 {
		goto b9
	}
	fH = fw
ca:
	t6 = m.G1
	if t6 == 0 {
		y = fH
		z = do
		goto b
	}
	je = dp
	fI = fv
	L = dn
	jf = fH
	Y = fx
	fJ = fy
	jg = fz
	jh = fA
	Z = do
	ji = fB
	dr = fC
	ad = gr
cb:
	t7 = m.G1
	if t7 == 0 {
		goto cc
	}
	jn = je
	bz = fI
	fL = L
	jo = jf
	fM = Y
	fN = fJ
	fO = jg
	fP = jh
	bA = Z
	fQ = ji
	fR = dr
	gs = ad
cd:
	ub = m.G1
	if ub == 0 {
		goto ce
	}
	dx = jn
	dy = bz
	dz = fL
	fT = jo
cf:
	ui = m.G1
	if base.B2i32(ui == 0)|base.B2i32(fM == 29) != 0 {
		goto cg
	}
	bB = dz
ch:
	uM = m.G1
	if uM == 0 {
		goto ci
	}
	jw = dx
	jx = dy
	jy = bB
	jz = fT
	jA = fM
	jB = fN
	jC = fO
	jD = fP
	fY = bA
	jE = fQ
	jF = fR
	kk = gs
cj:
	uO = m.G1
	if uO == 0 {
		goto ck
	}
	jG = jw
	fZ = jx
	f0 = jy
	f1 = jz
	f2 = jA
	f3 = jB
	dB = jC
	f4 = jD
	bC = fY
	f5 = jE
	f6 = jF
	gt = kk
cl:
	uP = m.G1
	if uP == 0 {
		goto cm
	}
	f8 = jG
cn:
	uR = m.G1
	if base.B2i32(uR == 0)|base.B2i32(f2 == 30) != 0 {
		goto co
	}
cp:
	uT = m.G1
	if uT == 0 {
		goto cq
	}
	jI = f8
	bD = fZ
	dC = f0
	f9 = f1
	dD = f2
	dE = f3
	dF = dB
	dG = f4
	bE = bC
	dH = f5
	dI = f6
	kl = gt
cr:
	uU = m.G1
	if uU == 0 {
		goto cs
	}
	dJ = jI
	bT = kl
ct:
	uV = m.G1
	if base.B2i32(uV == 0)|base.B2i32(dD == 31) != 0 {
		goto cu
	}
	bF = f9
cv:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(dD == 32) != 0 {
		goto cw
	}
	jX = dJ
cx:
	v0 = m.G1
	if v0 == 0 {
		y = bF
		z = bE
		goto b
	}
	bG = jX
	bH = bD
	dQ = dC
	ge = bF
	dR = dD
	jY = dE
	jZ = dF
	bI = dG
	dS = bE
	dT = dH
	dU = dI
	ec = bT
cy:
	v1 = m.G1
	if v1 == 0 {
		goto cz
	}
	dZ = bG
	T = bH
	bJ = dQ
	d0 = ge
	d1 = dR
	d2 = jY
	d3 = jZ
	an = bI
	aR = dS
	aS = dT
	d4 = dU
	ed = ec
k:
	v2 = m.G1
	if v2 == 0 {
		goto cA
	}
	j6 = bJ
cB:
	bK = dZ
	bL = T
	ac = j6
	aT = d0
	bM = d1
	bN = d2
	bO = d3
	bP = an
	ao = aR
	bQ = aS
	bR = d4
	bU = ed
d:
	v6 = m.G1
	j7 = 0
	if base.B2i32(v6 == j7)&base.B2i32(j7 <= ac+1073741824) != 0 {
		goto cC
	}
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(bM == 33) != 0 {
		goto cD
	}
	ki = aT
cE:
	y = ki
	z = ao
b:
	wE = m.G1
	if wE == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 48
	kq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(H)))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(H)+16))
	kv = *(*int32)(unsafe.Add(a, uint32(H)+20))
	kw = *(*int32)(unsafe.Add(a, uint32(H)+24))
	kx = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ky = *(*int32)(unsafe.Add(a, uint32(H)+32))
	kz = *(*int32)(unsafe.Add(a, uint32(H)+36))
	wO = *(*float64)(unsafe.Add(a, uint32(H)+40))
	kA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = kr
	u = kA
	s = ks
	gv = kt
	gw = ku
	gx = kv
	w = kw
	gy = kx
	x = ky
	t = kz
	q = wO
	goto N
a:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = p
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*float64)(unsafe.Add(a, uint32(J)+40)) = r
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 48
	m.StepsLeft = b
	return 0
O:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	d = kH
	goto P
Q:
	kJ = m.G0
	gz = kJ - 16
	m.G0 = gz
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	A = 0
	B = gA - 6
	C = gA
	c = gz
	goto R
S:
	switch B {
	case 0:
	default:
		jG = v
		fZ = u
		f0 = s
		f1 = A
		f2 = d
		f3 = B
		dB = C
		f4 = w
		bC = c
		f5 = x
		f6 = t
		gt = q
		goto cl
	case 46:
		y = A
		z = c
		goto b
	case 49:
		jI = v
		bD = u
		dC = s
		f9 = A
		dD = d
		dE = B
		dF = C
		dG = w
		bE = c
		dH = x
		dI = t
		kl = q
		goto cr
	case 60:
		P = v
		ar = u
		gZ = A
		eg = B
		b7 = C
		eh = w
		g0 = x
		goto as
	case 63:
		ex = v
		cr = u
		ey = s
		ez = A
		eA = B
		eB = C
		eC = w
		eD = x
		eE = t
		goto a5
	case 77:
		hV = v
		cs = u
		eG = s
		eH = A
		eI = B
		eJ = C
		eK = w
		eL = x
		eM = t
		goto a8
	case 79:
		W = v
		Q = u
		X = s
		hW = A
		hX = B
		hY = C
		ay = w
		az = x
		aA = t
		goto bd
	case 80, 136:
		cy = v
		cz = u
		cA = s
		eT = A
		eU = B
		eV = C
		eW = w
		eX = x
		eY = t
		goto bw
	case 81:
		cB = v
		e0 = u
		a7 = s
		cC = A
		cD = B
		cE = C
		cF = w
		cG = x
		cH = t
		goto bz
	case 94:
		cN = v
		bf = u
		cO = s
		ik = A
		e9 = d
		fa = B
		fb = C
		fc = w
		cP = c
		fd = x
		fe = t
		gp = q
		goto bH
	case 102:
		iy = v
		iz = u
		iA = s
		iB = A
		iC = d
		iD = B
		iE = C
		iF = w
		fh = c
		iG = x
		iH = t
		kj = q
		goto bM
	case 118:
		iI = v
		bl = u
		aE = s
		aF = A
		aG = d
		aH = B
		aI = C
		aJ = w
		ak = c
		aK = x
		aL = t
		aU = q
		goto bO
	case 120:
		c7 = v
		bo = u
		c8 = s
		iP = A
		fn = d
		fo = B
		fp = C
		fq = w
		c9 = c
		fr = x
		fs = t
		gq = q
		goto b1
	case 131:
		i3 = v
		fv = u
		dn = s
		fw = A
		fx = d
		fy = B
		fz = C
		fA = w
		do = c
		fB = x
		fC = t
		gr = q
		goto b6
	case 133:
		je = v
		fI = u
		L = s
		jf = A
		Y = d
		fJ = B
		jg = C
		jh = w
		Z = c
		ji = x
		dr = t
		ad = q
		goto cb
	case 138:
		jn = v
		bz = u
		fL = s
		jo = A
		fM = d
		fN = B
		fO = C
		fP = w
		bA = c
		fQ = x
		fR = t
		gs = q
		goto cd
	case 139:
		jw = v
		jx = u
		jy = s
		jz = A
		jA = d
		jB = B
		jC = C
		jD = w
		fY = c
		jE = x
		jF = t
		kk = q
		goto cj
	}
	gB = u + 16
	kL = *(*int32)(unsafe.Add(a, uint32(gB)))
	bV = kL
	O = gB
	goto T
U:
	kN = m.G1
	if kN == 2 {
		goto cG
	}
	bW = bV
cH:
	kU = m.G1
	kV = m.G1
	if kV == 2 {
		goto cI
	}
	gD = 0
cJ:
	if base.B2i32(kU == 0)|base.B2i32(gD == 0) != 0 {
		goto cK
	}
	gF = bW
cL:
	k4 = m.G1
	if k4 == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lf = m.G1
	if lf == 1 {
		e = v
		f = u
		g = s
		h = bV
		i = O
		j = C
		k = w
		l = c
		n = x
		o = t
		r = q
		p = 0
		goto a
	}
	E = gH
	goto V
cG:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	bW = kT
	goto cH
cN:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = gE
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + gG
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bW
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + gG
	gH = 0
	goto p
cI:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	gD = k1
	goto cJ
cK:
	gE = 0
	m.StepsLeft = b - 1
	k2 = Fn3032(m, gE, bW)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		goto cN
	}
	gF = k2
	goto cL
cM:
	gH = gF
	goto p
W:
	lh = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = base.B2i32(lh == 0)
	goto X
Y:
	if bX != 0 {
		b1 = u
		b2 = bX
		b3 = w
		b4 = x
		goto aj
	}
	gI = 0
	gJ = gI
	gK = gI
	aV = u + 20
	goto Z
ab:
	lk = *(*int32)(unsafe.Add(a, uint32(aV)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk+aq)))
	bY = ll
	goto ac
ad:
	m.StepsLeft = b - 1
	ln = Fn5438(m, v, bY, s)
	a = m.M
	b = m.StepsLeft
	gM = 1
	lo = m.G1
	if lo == gM {
		e = v
		f = aW
		g = s
		h = E
		i = O
		j = aq
		k = aV
		l = c
		n = bY
		o = t
		r = q
		p = gM
		goto a
	}
	bZ = ln
	goto ae
af:
	m.StepsLeft = b - 1
	lq = Fn3046(m, E, bZ)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		e = v
		f = aW
		g = s
		h = E
		i = O
		j = aq
		k = aV
		l = c
		n = bZ
		o = t
		r = q
		p = 2
		goto a
	}
	gN = lq
	goto ag
ah:
	gO = aq + 4
	b0 = aW + 1
	gP = *(*int32)(unsafe.Add(a, uint32(O)))
	gQ = base.B2i32(uint32(b0) < uint32(gP))
	if uint32(b0) < uint32(gP) {
		aW = b0
		aq = gO
		gL = gQ
		goto aa
	}
	gR = b0
	gS = gO
	gT = gQ
	goto ai
ak:
	b5 = v
	goto al
am:
	if b5 != 0 {
		aX = b5
		goto i
	}
	gU = E & 3
	if gU != 0 {
		aX = gU
		goto i
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	ee = lv & 8
	if ee != 0 {
		aX = ee
		goto i
	}
	ef = ee
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8400(m, E)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		e = ef
		f = b1
		g = s
		h = E
		i = O
		j = b2
		k = b3
		l = c
		n = b4
		o = t
		r = q
		p = 3
		goto a
	}
	goto ap
aq:
	lz = m.G1
	if lz == 2 {
		goto cO
	}
	b6 = E
cP:
	lG = m.G1
	lH = m.G1
	if lH == 2 {
		goto cQ
	}
	gV = 0
cR:
	if base.B2i32(lG == 0)|base.B2i32(gV == 0) != 0 {
		goto cS
	}
cT:
	lP = m.G1
	if lP == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l3 = m.G1
	if l3 == 1 {
		e = aX
		f = b1
		g = s
		h = E
		i = O
		j = b2
		k = b3
		l = c
		n = b4
		o = t
		r = q
		p = 4
		goto a
	}
	gY = gX
	goto ar
cO:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	b6 = lF
	goto cP
cV:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = 0
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	gW = 4
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + gW
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = b6
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + gW
	gX = 0
	goto q
cQ:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 4
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	gV = lN
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn6599(m, b6)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto cV
	}
	goto cT
cU:
	gX = b6
	goto q
at:
	g1 = ar + 24
	l6 = *(*int32)(unsafe.Add(a, uint32(g1)))
	b8 = l6 << 1
	F = g1
	goto au
av:
	l8 = m.G1
	if l8 == 2 {
		goto cW
	}
	b9 = b8
cX:
	mf = m.G1
	mg = m.G1
	if mg == 2 {
		goto cY
	}
	g2 = 0
cZ:
	if base.B2i32(mf == 0)|base.B2i32(g2 == 0) != 0 {
		goto c0
	}
	g4 = b9
c1:
	mp = m.G1
	if mp == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mA = m.G1
	if mA == 1 {
		e = P
		f = ar
		g = s
		h = b8
		i = eg
		j = b7
		k = eh
		l = c
		n = F
		o = t
		r = q
		p = 5
		goto a
	}
	D = g6
	goto aw
cW:
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb - 4
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	b9 = me
	goto cX
c3:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = g3
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	g5 = 4
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + g5
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = b9
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + g5
	g6 = 0
	goto r
cY:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	g2 = mm
	goto cZ
c0:
	g3 = 0
	m.StepsLeft = b - 1
	mn = Fn3032(m, g3, b9)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		goto c3
	}
	g4 = mn
	goto c1
c2:
	g6 = g4
	goto r
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	g7 = 0
	mC = *(*int32)(unsafe.Add(a, uint32(F)))
	ca = base.B2i32(mC == g7)
	ei = g7
	goto ay
az:
	if ca != 0 {
		eq = ar
		er = ca
		au = b7
		af = ei
		av = t
		goto aQ
	}
	g8 = 0
	g9 = g8
	ha = g8
	as = ar + 28
	goto aA
aC:
	mF = *(*int32)(unsafe.Add(a, uint32(as)))
	hd = *(*int32)(unsafe.Add(a, uint32(ae+mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(hd+16)))
	cb = hd
	cc = mG
	goto aD
aE:
	m.StepsLeft = b - 1
	mI = Fn5438(m, P, cc, s)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		e = P
		f = cb
		g = s
		h = ae
		i = D
		j = at
		k = cc
		l = c
		n = F
		o = as
		r = q
		p = 6
		goto a
	}
	aY = mI
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	mL = *(*int32)(unsafe.Add(a, uint32(cb+20)))
	cd = mL
	goto aH
aI:
	m.StepsLeft = b - 1
	mN = Fn5438(m, P, cd, s)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = P
		f = cd
		g = s
		h = ae
		i = D
		j = at
		k = aY
		l = c
		n = F
		o = as
		r = q
		p = 7
		goto a
	}
	ej = mN
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ej
	ce = c + 8
	goto aL
aM:
	he = 2
	ek = 0
	mR = m.G1
	if mR == he {
		goto c4
	}
	I = D
	el = ce
	a0 = he
	hf = ek
	hg = ek
c5:
	m1 = m.G1
	if m1 == 2 {
		goto c6
	}
	em = ek
c7:
	m8 = m.G1
	if m8 == 0 {
		goto c8
	}
	en = hf
	cf = hg
c9:
	na = m.G1
	hl = 0
	if base.B2i32(na == hl)|base.B2i32(em == hl) != 0 {
		goto da
	}
	eo = en
db:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(em == 1) != 0 {
		goto dc
	}
dd:
	nf = m.G1
	if nf == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	np = m.G1
	if np == 1 {
		e = P
		f = ce
		g = s
		h = ae
		i = D
		j = at
		k = aY
		l = c
		n = F
		o = as
		r = q
		p = 8
		goto a
	}
	hr = ep
	goto aN
c4:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 20
	mV = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	mX = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	I = mW
	el = mX
	a0 = mY
	hf = m0
	hg = mZ
	goto c5
s:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = hq
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = I
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = hp
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 20
	ep = 0
	goto l
c6:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	em = m7
	goto c7
c8:
	hh = *(*int32)(unsafe.Add(a, uint32(I)))
	hi = 0
	hj = base.B2i32(hh&8192 == hi)
	if hj == hi {
		goto df
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	hk = m9
dg:
	en = hj
	cf = hk
	goto c9
df:
	hk = int32(uint32(hh)>>15) & 127
	goto dg
da:
	m.StepsLeft = b - 1
	nb = Fn3047(m, I, a0)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		hp = en
		hq = 0
		goto s
	}
	eo = nb
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3036(m, I, cf, a0, el, eo)
	a = m.M
	b = m.StepsLeft
	hm = 1
	ne = m.G1
	if ne == hm {
		hp = eo
		hq = hm
		goto s
	}
	goto dd
de:
	hn = a0 + cf
	ho = *(*int32)(unsafe.Add(a, uint32(I)))
	if ho&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(I+12))) = hn
		ep = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ho&-4161537 | hn<<15
	ep = I
	goto l
aO:
	hs = ae + 4
	cg = at + 1
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ht = base.B2i32(uint32(cg) < uint32(ch))
	if uint32(cg) < uint32(ch) {
		hb = ht
		ae = hs
		at = cg
		hc = ch
		goto aB
	}
	hu = ht
	hv = hs
	hw = cg
	hx = ch
	goto aP
aR:
	ci = 0
	ns = m.G1
	if ns == 2 {
		goto dh
	}
	ck = ci
	aw = af
	hy = ci
	hz = ci
di:
	nB = m.G1
	if nB == 2 {
		goto dj
	}
	es = ci
dk:
	nI = m.G1
	if nI == 0 {
		goto dl
	}
	cl = hy
	cm = hz
dm:
	nK = m.G1
	hB = 0
	if base.B2i32(nK == hB)|base.B2i32(es == hB) != 0 {
		goto dn
	}
	V = ck
do:
	nN = m.G1
	if nN == 0 {
		goto dp
	}
	hD = cl
dq:
	nO = m.G1
	if nO == 0 {
		goto dr
	}
	et = hD
	eu = cm
ds:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(es == 1) != 0 {
		goto dt
	}
du:
	nT = m.G1
	if nT == 0 {
		goto dv
	}
t:
	nV = m.G1
	if nV == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	n5 = m.G1
	if n5 == 1 {
		e = P
		f = eq
		g = s
		h = er
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 9
		goto a
	}
	G = hK
	goto aS
dh:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(cj)))
	ny = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	nA = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = nx
	aw = nA
	hy = ny
	hz = nz
	goto di
v:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = hJ
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = hG
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = hH
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = hI
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 16
	hK = 0
	goto u
dj:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	es = nH
	goto dk
dl:
	nJ = base.B2i32(uint32(aw) < 5)
	if uint32(aw) < 5 {
		goto dx
	}
	hA = 40
dy:
	cl = hA
	cm = nJ
	goto dm
dx:
	hA = aw<<3 + 20
	goto dy
dn:
	m.StepsLeft = b - 1
	nL = Fn4432(m, ck, 8, cl)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		hG = ck
		hH = cl
		hI = cm
		hJ = 0
		goto v
	}
	V = nL
	goto do
dp:
	hC = V + 12
	*(*int64)(unsafe.Add(a, uint32(hC))) = 2
	hD = hC
	goto dq
dr:
	if cm != 0 {
		goto t
	}
	nP = *(*int32)(unsafe.Add(a, uint32(V)))
	if nP&16777216 != 0 {
		goto dz
	}
	hE = 17962144
dA:
	et = hE
	eu = V + 16
	goto ds
dz:
	hE = 17962032
	goto dA
dt:
	m.StepsLeft = b - 1
	nR = Fn7419(m, eu, et, aw)
	a = m.M
	b = m.StepsLeft
	hF = 1
	nS = m.G1
	if nS == hF {
		hG = V
		hH = et
		hI = eu
		hJ = hF
		goto v
	}
	goto du
dv:
	nU = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = nU | 32768
	goto t
dw:
	hK = V
	goto u
aT:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	hM = 0
	hN = base.B2i32(hL&8192 == hM)
	if hN == hM {
		goto dB
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(D+20)))
	n8 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	hO = n7
	hP = n8
dC:
	co = hP
	a2 = hN
	ax = hO
	goto aU
dB:
	hO = D + 12
	hP = int32(uint32(hL)>>15) & 127
	goto dC
aV:
	m.StepsLeft = b - 1
	Fn4769(m, co, ax, G)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		e = co
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 10
		goto a
	}
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 4
	cp = base.B2i32(G == 0)
	goto aY
aZ:
	if cp != 0 {
		a3 = cp
		goto j
	}
	hQ = G & 3
	if hQ != 0 {
		a3 = hQ
		goto j
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	ev = od & 8
	if ev != 0 {
		a3 = ev
		goto j
	}
	ew = ev
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn8400(m, G)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		e = ew
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 11
		goto a
	}
	goto a2
a3:
	oh = m.G1
	if oh == 2 {
		goto dD
	}
	cq = G
dE:
	oo = m.G1
	op = m.G1
	if op == 2 {
		goto dF
	}
	hR = 0
dG:
	if base.B2i32(oo == 0)|base.B2i32(hR == 0) != 0 {
		goto dH
	}
dI:
	ox = m.G1
	if ox == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	oI = m.G1
	if oI == 1 {
		e = a3
		f = a2
		g = ax
		h = G
		i = D
		j = au
		k = af
		l = c
		n = F
		o = av
		r = q
		p = 12
		goto a
	}
	hU = hT
	goto a4
dD:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	cq = on
	goto dE
dK:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = 0
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hS = 4
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + hS
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = cq
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + hS
	hT = 0
	goto w
dF:
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os - 4
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	hR = ov
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn6599(m, cq)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto dK
	}
	goto dI
dJ:
	hT = cq
	goto w
a6:
	m.StepsLeft = b - 1
	oL = Fn5441(m, cr)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		e = ex
		f = cr
		g = ey
		h = ez
		i = eA
		j = eB
		k = eC
		l = c
		n = eD
		o = eE
		r = q
		p = 13
		goto a
	}
	eF = oL
	goto a7
a9:
	ct = hV
	goto ba
bb:
	m.StepsLeft = b - 1
	oQ = Fn5443(m, ct)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		e = ct
		f = cs
		g = eG
		h = eH
		i = eI
		j = eJ
		k = eK
		l = c
		n = eL
		o = eM
		r = q
		p = 14
		goto a
	}
	eN = oQ
	goto bc
be:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hZ
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+2))))
	eO = base.B2i32(h0&2176 == hZ)
	K = h0
	ag = Q + 24
	goto bf
bg:
	if eO == 0 {
		goto dL
	}
	if K&512 != 0 {
		goto dM
	}
	a4 = base.B2i32(K&64 == 0)
	goto bh
dL:
	oV = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = oV
	a5 = K
	goto c
dM:
	oW = *(*int32)(unsafe.Add(a, _consts[62]))
	ah = oW
	a5 = K
	goto c
bi:
	h1 = oX
	goto bj
bk:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(d == 15) != 0 {
		goto dN
	}
	eP = a4
dO:
	ps = m.G1
	if ps == 0 {
		ah = eP
		a5 = K
		goto c
	}
	h6 = eP
	goto bl
dN:
	oZ = m.G1
	if oZ == 2 {
		goto dP
	}
	cu = 10
dQ:
	o6 = m.G1
	o7 = m.G1
	if o7 == 2 {
		goto dR
	}
	h2 = 0
dS:
	if base.B2i32(o6 == 0)|base.B2i32(h2 == 0) != 0 {
		goto dT
	}
	h3 = cu
dU:
	pg = m.G1
	if pg == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	pr = m.G1
	if pr == 1 {
		e = W
		f = Q
		g = X
		h = a4
		i = K
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 15
		goto a
	}
	eP = h5
	goto dO
dP:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	cu = o5
	goto dQ
dW:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	h4 = 4
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + h4
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = cu
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + h4
	h5 = 0
	goto x
dR:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	h2 = pd
	goto dS
dT:
	m.StepsLeft = b - 1
	pe = Fn3559(m, cu)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == 1 {
		goto dW
	}
	h3 = pe
	goto dU
dV:
	h5 = h3
	goto x
bm:
	cv = 0
	h7 = base.B2i32(K&256 == cv)
	if K&256 == cv {
		ah = cv
		a5 = h7
		goto c
	}
	eQ = cv
	eR = h7
	goto bn
bo:
	pv = m.G1
	if pv == 2 {
		goto dX
	}
	cw = 11
dY:
	pC = m.G1
	pD = m.G1
	if pD == 2 {
		goto dZ
	}
	h8 = 0
d0:
	if base.B2i32(pC == 0)|base.B2i32(h8 == 0) != 0 {
		goto d1
	}
	h9 = cw
d2:
	pM = m.G1
	if pM == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	pX = m.G1
	if pX == 1 {
		e = W
		f = Q
		g = X
		h = eQ
		i = eR
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 16
		goto a
	}
	ic = ib
	goto bp
dX:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	cw = pB
	goto dY
d4:
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = 0
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	ia = 4
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + ia
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = cw
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + ia
	ib = 0
	goto y
dZ:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 4
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	h8 = pJ
	goto d0
d1:
	m.StepsLeft = b - 1
	pK = Fn3559(m, cw)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		goto d4
	}
	h9 = pK
	goto d2
d3:
	ib = h9
	goto y
bq:
	a6 = a5
	goto br
bs:
	m.StepsLeft = b - 1
	p0 = Fn5576(m, W, X, ag, a6, ah)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		e = W
		f = Q
		g = X
		h = ah
		i = a6
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 17
		goto a
	}
	cx = p0
	goto bt
bu:
	m.StepsLeft = b - 1
	p3 = Fn5577(m, W, X, Q, cx)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		e = W
		f = Q
		g = X
		h = cx
		i = a6
		j = ag
		k = ay
		l = c
		n = az
		o = aA
		r = q
		p = 18
		goto a
	}
	eS = p3
	goto bv
bx:
	m.StepsLeft = b - 1
	p7 = Fn5445(m, cy, cz, cA)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		e = cy
		f = cz
		g = cA
		h = eT
		i = eU
		j = eV
		k = eW
		l = c
		n = eX
		o = eY
		r = q
		p = 19
		goto a
	}
	eZ = p7
	goto by
bA:
	a8 = e0
	goto bB
bC:
	m.StepsLeft = b - 1
	qc = Fn5447(m, cB, a8, a7)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == 1 {
		e = cB
		f = a8
		g = a7
		h = cC
		i = cD
		j = cE
		k = cF
		l = c
		n = cG
		o = cH
		r = q
		p = 20
		goto a
	}
	cI = qc
	goto bD
bE:
	e1 = 0
	qf = m.G1
	if qf == 2 {
		goto d5
	}
	e3 = cI
	id = e1
	e4 = e1
d6:
	qn = m.G1
	if qn == 2 {
		goto d7
	}
	a9 = e1
d8:
	qu = m.G1
	if qu == 0 {
		goto d9
	}
	cJ = e3
	e5 = id
ea:
	qw = m.G1
	ie = 0
	if base.B2i32(qw == ie)|base.B2i32(a9 == ie) != 0 {
		goto eb
	}
	bb = cJ
ec:
	qz = m.G1
	if qz != 0 {
		goto ed
	}
	bc = base.B2i32(bb&1 == 0)
ee:
	qA = m.G1
	if qA == 0 {
		goto ef
	}
	e7 = bb
eg:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(a9 == 1) != 0 {
		goto eh
	}
ei:
	qD = m.G1
	if qD == 0 {
		goto ej
	}
	ai = e7
ek:
	qE = m.G1
	if qE == 0 {
		goto el
	}
em:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(a9 == 2) != 0 {
		goto en
	}
eo:
	qI = m.G1
	if qI == 0 {
		goto ep
	}
	bd = ai
z:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(a9 == 3) != 0 {
		goto eq
	}
	ii = bd
er:
	qM = m.G1
	if qM == 0 {
		goto es
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	qW = m.G1
	if qW == 1 {
		e = cI
		f = a8
		g = a7
		h = cC
		i = cD
		j = cE
		k = cF
		l = c
		n = cG
		o = cH
		r = q
		p = 21
		goto a
	}
	be = ij
	goto bF
d5:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 12
	qj = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(e2)))
	ql = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	e3 = qk
	id = qm
	e4 = ql
	goto d6
e:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = cM
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cK
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = cL
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 12
	ij = 0
	goto A
d7:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	a9 = qt
	goto d8
d9:
	qv = m.G0
	ba = qv - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = e3
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	cJ = ba + 8 | 1
	e5 = ba
	goto ea
eb:
	ig = 0
	m.StepsLeft = b - 1
	qx = Fn7482(m, 18697976, cJ, ig)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		cK = cJ
		cL = e4
		cM = ig
		goto e
	}
	bb = qx
	goto ec
ed:
	bc = e4
	goto ee
ef:
	if bc != 0 {
		ai = bb
		goto ek
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb&-2)))
	if e6&255 == 14 {
		bd = e6
		goto z
	}
	e7 = e6
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	ih = 1
	qC = m.G1
	if qC == ih {
		cK = e7
		cL = bc
		cM = ih
		goto e
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
el:
	if ai == 0 {
		goto B
	}
	if ai&2 != 0 {
		goto B
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if qF&31 == 20 {
		bd = ai
		goto z
	}
B:
	goto em
en:
	m.StepsLeft = b - 1
	Fn3982(m, 16846666, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == 1 {
		cK = ai
		cL = bc
		cM = 2
		goto e
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	m.StepsLeft = b - 1
	qK = Fn7901(m, bd)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		cK = bd
		cL = bc
		cM = 3
		goto e
	}
	ii = qK
	goto er
es:
	m.G0 = e5 + 16
	ij = ii
	goto A
bG:
	if be&1 == 0 {
		m.StepsLeft = b - 1
		qY = Fn7914(m, be)
		a = m.M
		b = m.StepsLeft
		y = qY
		z = c
		goto b
	}
	y = be<<8 | 14
	z = c
	goto b
bI:
	cQ = ik
	goto bJ
bK:
	ff = 0
	q1 = m.G1
	if q1 == 2 {
		goto et
	}
	cR = cN
	cS = cO
	cT = bf
	bg = cQ
	il = ff
	im = ff
eu:
	rc = m.G1
	if rc == 2 {
		goto ev
	}
	bh = ff
ew:
	rj = m.G1
	if rj == 0 {
		goto ex
	}
	aC = il
	cU = im
ey:
	rk = m.G1
	if rk == 0 {
		goto ez
	}
	bi = cU
eA:
	rn = m.G1
	if rn == 0 {
		goto eB
	}
	cV = aC
eC:
	rp = m.G1
	ir = 0
	if base.B2i32(rp == ir)|base.B2i32(bh == ir) != 0 {
		goto eD
	}
	cW = cV
eE:
	rs = m.G1
	if cW != 0 {
		goto eF
	}
	is = 1
eG:
	if is == 0 {
		aj = cW
		cX = bi
		goto m
	}
	it = cW
eH:
	rt = m.G1
	if rt == 0 {
		goto eI
	}
	iu = it
eJ:
	aj = iu
	cX = bi
m:
	rv = m.G1
	if rv == 0 {
		goto eK
	}
	cY = bg
	bj = cX
eL:
	ry = m.G1
	if base.B2i32(ry == 0)|base.B2i32(bh == 1) != 0 {
		goto eM
	}
	bk = cY
eN:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(bh == 2) != 0 {
		goto eO
	}
eP:
	rE = m.G1
	if base.B2i32(rE == 0)|base.B2i32(bh == 3) != 0 {
		goto eQ
	}
	iw = cR
eR:
	rH = m.G1
	if rH == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	rR = m.G1
	if rR == 1 {
		e = cN
		f = bf
		g = cO
		h = cQ
		i = fa
		j = fb
		k = fc
		l = cP
		n = fd
		o = fe
		r = gp
		p = 22
		goto a
	}
	fg = ix
	goto bL
et:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 24
	q5 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	q7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	ra = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	rb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cR = q6
	cS = rb
	cT = q7
	bg = q8
	il = q9
	im = ra
	goto eu
f:
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = c2
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 4
	rN = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = c1
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 24
	ix = 0
	goto C
ev:
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf - 4
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	bh = ri
	goto ew
ex:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(cT+2))))
	aC = in
	cU = base.B2i32(in&2176 == 0)
	goto ey
ez:
	if cU == 0 {
		goto eT
	}
	io = 0
	ip = base.B2i32(aC&512 == io)
	if ip == io {
		goto eU
	}
	bi = base.B2i32(aC&64 == 0)
	goto eA
eT:
	rl = *(*int32)(unsafe.Add(a, _consts[61]))
	aj = rl
	cX = cU
	goto m
eU:
	rm = *(*int32)(unsafe.Add(a, _consts[62]))
	aj = rm
	cX = ip
	goto m
eB:
	if bi != 0 {
		goto eV
	}
	iq = 10
eW:
	cV = iq
	goto eC
eV:
	ro = base.B2i32(aC&256 == 0)
	if aC&256 == 0 {
		it = ro
		goto eH
	}
	iq = 11
	goto eW
eD:
	m.StepsLeft = b - 1
	rq = Fn3558(m, cV)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == 1 {
		cZ = bg
		c0 = cV
		c1 = bi
		c2 = 0
		goto f
	}
	cW = rq
	goto eE
eF:
	is = rs
	goto eG
eI:
	ru = *(*int32)(unsafe.Add(a, uint32(cS+68)))
	iu = ru
	goto eJ
eK:
	rw = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	rx = Fn7941(m, bg)
	a = m.M
	b = m.StepsLeft
	cY = rx
	bj = rw
	goto eL
eM:
	m.StepsLeft = b - 1
	rz = Fn7515(m, bj, cY, aj)
	a = m.M
	b = m.StepsLeft
	iv = 1
	rA = m.G1
	if rA == iv {
		cZ = cY
		c0 = aj
		c1 = bj
		c2 = iv
		goto f
	}
	bk = rz
	goto eN
eO:
	m.StepsLeft = b - 1
	rC = Fn6600(m, bk)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		cZ = bk
		c0 = aj
		c1 = bj
		c2 = 2
		goto f
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	rF = Fn5577(m, cR, cS, cT, bk)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		cZ = bk
		c0 = aj
		c1 = bj
		c2 = 3
		goto f
	}
	iw = rF
	goto eR
eS:
	ix = iw
	goto C
bN:
	y = 2
	z = fh
	goto b
bP:
	c3 = iI
	goto bQ
bR:
	m.StepsLeft = b - 1
	rW = Fn5443(m, c3)
	a = m.M
	b = m.StepsLeft
	rX = m.G1
	if rX == 1 {
		e = c3
		f = bl
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 23
		goto a
	}
	bm = rW
	goto bS
bT:
	c4 = bl
	goto bU
bV:
	m.StepsLeft = b - 1
	r0 = Fn5443(m, c4)
	a = m.M
	b = m.StepsLeft
	r1 = m.G1
	if r1 == 1 {
		e = bm
		f = c4
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 24
		goto a
	}
	bn = r0
	goto bW
bX:
	iJ = 0
	r3 = m.G1
	if r3 == 2 {
		goto eX
	}
	c5 = bm
	fj = bn
	iK = iJ
eY:
	sb = m.G1
	if sb == 2 {
		goto eZ
	}
	iL = iJ
e0:
	si = m.G1
	if si == 0 {
		goto e1
	}
	fk = iK
e2:
	sk = m.G1
	iM = 0
	if base.B2i32(sk == iM)|base.B2i32(iL == iM) != 0 {
		goto e3
	}
	iN = c5
e4:
	sn = m.G1
	if sn == 0 {
		goto e5
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sx = m.G1
	if sx == 1 {
		e = bm
		f = bn
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 25
		goto a
	}
	c6 = iO
	goto bY
eX:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 12
	r7 = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	r9 = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	c5 = r8
	fj = r9
	iK = sa
	goto eY
e6:
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = 0
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 4
	st = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = c5
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(fl)+8)) = fk
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw + 12
	iO = 0
	goto D
eZ:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 4
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	iL = sh
	goto e0
e1:
	sj = *(*int32)(unsafe.Add(a, _consts[63]))
	fk = sj
	goto e2
e3:
	m.StepsLeft = b - 1
	sl = Fn6839(m, fk, c5, fj)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		goto e6
	}
	iN = sl
	goto e4
e5:
	iO = iN
	goto D
bZ:
	m.StepsLeft = b - 1
	sz = Fn6627(m, c6)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		e = c6
		f = bn
		g = aE
		h = aF
		i = aH
		j = aI
		k = aJ
		l = ak
		n = aK
		o = aL
		r = aU
		p = 26
		goto a
	}
	fm = sz
	goto b0
b2:
	da = iP
	goto b3
b4:
	ft = 0
	sE = m.G1
	if sE == 2 {
		goto e7
	}
	db = c7
	dc = c8
	dd = bo
	bp = da
	iQ = ft
	iR = ft
e8:
	sP = m.G1
	if sP == 2 {
		goto e9
	}
	bq = ft
fa:
	sW = m.G1
	if sW == 0 {
		goto fb
	}
	aN = iQ
	de = iR
fc:
	sX = m.G1
	if sX == 0 {
		goto fd
	}
	br = de
fe:
	s0 = m.G1
	if s0 == 0 {
		goto ff
	}
	df = aN
fg:
	s2 = m.G1
	iW = 0
	if base.B2i32(s2 == iW)|base.B2i32(bq == iW) != 0 {
		goto fh
	}
	dg = df
fi:
	s5 = m.G1
	if dg != 0 {
		goto fj
	}
	iX = 1
fk:
	if iX == 0 {
		al = dg
		dh = br
		goto n
	}
	iY = dg
fl:
	s6 = m.G1
	if s6 == 0 {
		goto fm
	}
	iZ = iY
fn:
	al = iZ
	dh = br
n:
	s8 = m.G1
	if s8 == 0 {
		goto fo
	}
	di = bp
	bs = dh
fp:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(bq == 1) != 0 {
		goto fq
	}
	bt = di
fr:
	te = m.G1
	if base.B2i32(te == 0)|base.B2i32(bq == 2) != 0 {
		goto fs
	}
ft:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(bq == 3) != 0 {
		goto fu
	}
	i1 = db
fv:
	tk = m.G1
	if tk == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tu = m.G1
	if tu == 1 {
		e = c7
		f = bo
		g = c8
		h = da
		i = fo
		j = fp
		k = fq
		l = c9
		n = fr
		o = fs
		r = gq
		p = 27
		goto a
	}
	fu = i2
	goto b5
e7:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 24
	sI = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(sI)))
	sJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	sK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	sL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	sM = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	sN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	sO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	db = sJ
	dc = sO
	dd = sK
	bp = sL
	iQ = sM
	iR = sN
	goto e8
g:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = dm
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = db
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = dl
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 24
	i2 = 0
	goto E
e9:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	bq = sV
	goto fa
fb:
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(dd+2))))
	aN = iS
	de = base.B2i32(iS&2176 == 0)
	goto fc
fd:
	if de == 0 {
		goto fx
	}
	iT = 0
	iU = base.B2i32(aN&512 == iT)
	if iU == iT {
		goto fy
	}
	br = base.B2i32(aN&64 == 0)
	goto fe
fx:
	sY = *(*int32)(unsafe.Add(a, _consts[61]))
	al = sY
	dh = de
	goto n
fy:
	sZ = *(*int32)(unsafe.Add(a, _consts[62]))
	al = sZ
	dh = iU
	goto n
ff:
	if br != 0 {
		goto fz
	}
	iV = 10
fA:
	df = iV
	goto fg
fz:
	s1 = base.B2i32(aN&256 == 0)
	if aN&256 == 0 {
		iY = s1
		goto fl
	}
	iV = 11
	goto fA
fh:
	m.StepsLeft = b - 1
	s3 = Fn3558(m, df)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		dj = bp
		dk = df
		dl = br
		dm = 0
		goto g
	}
	dg = s3
	goto fi
fj:
	iX = s5
	goto fk
fm:
	s7 = *(*int32)(unsafe.Add(a, uint32(dc+68)))
	iZ = s7
	goto fn
fo:
	s9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.StepsLeft = b - 1
	ta = Fn7941(m, bp)
	a = m.M
	b = m.StepsLeft
	di = ta
	bs = s9
	goto fp
fq:
	m.StepsLeft = b - 1
	tc = Fn7515(m, bs, di, al)
	a = m.M
	b = m.StepsLeft
	i0 = 1
	td = m.G1
	if td == i0 {
		dj = di
		dk = al
		dl = bs
		dm = i0
		goto g
	}
	bt = tc
	goto fr
fs:
	m.StepsLeft = b - 1
	tf = Fn6600(m, bt)
	a = m.M
	b = m.StepsLeft
	tg = m.G1
	if tg == 1 {
		dj = bt
		dk = al
		dl = bs
		dm = 2
		goto g
	}
	goto ft
fu:
	m.StepsLeft = b - 1
	ti = Fn5577(m, db, dc, dd, bt)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		dj = bt
		dk = al
		dl = bs
		dm = 3
		goto g
	}
	i1 = ti
	goto fv
fw:
	i2 = i1
	goto E
b7:
	tx = *(*int32)(unsafe.Add(a, uint32(dn+68)))
	dp = tx
	goto b8
b9:
	i4 = 0
	tz = m.G1
	if tz == 2 {
		goto fB
	}
	dq = dp
	i6 = i4
fC:
	tG = m.G1
	if tG == 2 {
		goto fD
	}
	i7 = i4
fE:
	tN = m.G1
	if tN == 0 {
		goto fF
	}
	bu = i6
fG:
	tP = m.G1
	if tP == 0 {
		goto fH
	}
	fF = dq
fI:
	tS = m.G1
	jb = 0
	if base.B2i32(tS == jb)|base.B2i32(i7 == jb) != 0 {
		goto fJ
	}
fK:
	tU = m.G1
	if tU == 0 {
		goto fL
	}
	fG = fF
F:
	tV = m.G1
	if tV == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	t5 = m.G1
	if t5 == 1 {
		e = dp
		f = fv
		g = dn
		h = fw
		i = fy
		j = fz
		k = fA
		l = do
		n = fB
		o = fC
		r = gr
		p = 28
		goto a
	}
	fH = jd
	goto ca
fB:
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC - 8
	tD = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(tD)))
	tE = *(*int32)(unsafe.Add(a, uint32(i5)))
	tF = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	dq = tE
	i6 = tF
	goto fC
fN:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = fF
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = bu
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 8
	jd = 0
	goto G
fD:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	i7 = tM
	goto fE
fF:
	tO = m.G0
	i8 = tO - 16
	m.G0 = i8
	bu = i8
	goto fG
fH:
	if dq == 0 {
		goto fO
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(dq+68)))
	fD = tQ & 16777215
	i9 = base.B2i32(255 < uint32(fD))
	if i9 == 0 {
		goto fP
	}
	ja = i9
fQ:
	*(*int32)(unsafe.Add(a, uint32(bu))) = fD
	fF = ja
	goto fI
fO:
	fG = 2
	goto F
fP:
	tR = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	fE = Fn3056(m, tR, fD)
	a = m.M
	b = m.StepsLeft
	if fE != 2 {
		fG = fE
		goto F
	}
	ja = fE
	goto fQ
fJ:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, bu)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		goto fN
	}
	goto fK
fL:
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	m.G0 = bu + 16
	jd = fG
	goto G
cc:
	R = *(*int32)(unsafe.Add(a, uint32(L - -64)))
	jj = 8
	N = *(*int32)(unsafe.Add(a, uint32(fI+jj)))
	aa = *(*int32)(unsafe.Add(a, uint32(L+60)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa+jj)))
	S = *(*int32)(unsafe.Add(a, uint32(L+112)))
	jk = aP + S<<2
	t8 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if uint32(N) < uint32(t8) {
		bG = S
		bH = N
		dQ = L
		ge = jk
		dR = Y
		jY = fJ
		jZ = aP
		bI = R
		dS = Z
		dT = aa
		dU = dr
		ec = ad
		goto cy
	}
	bv = S + 1
	ds = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bv) < uint32(ds) {
		goto fR
	}
fS:
	bK = S
	bL = N
	ac = S + R
	aT = bv
	bM = Y
	bN = ds
	bO = aP
	bP = R
	ao = Z
	bQ = aa
	bR = dr
	bU = ad
	goto d
fT:
	aQ = S + 9
	if uint32(aQ) < uint32(ds) {
		goto fU
	}
	bw = ds
fV:
	ua = base.B2i32(uint32(bw) <= uint32(bv))
	if uint32(bw) <= uint32(bv) {
		dZ = S
		T = N
		bJ = L
		d0 = ua
		d1 = Y
		d2 = bw
		d3 = aP
		an = R
		aR = Z
		aS = aa
		d4 = aQ
		ed = ad
		goto k
	}
	dt = bw - 1
	am = S
	bx = aP + S<<2 + 4
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(N) < uint32(by) {
		goto fX
	}
	if N == by {
		goto fY
	}
	jm = bx + 4
	fK = am + 1
	if dt != fK {
		am = fK
		bx = jm
		goto fW
	}
	dZ = fK
	T = N
	bJ = L
	d0 = jm
	d1 = Y
	d2 = dt
	d3 = by
	an = R
	aR = Z
	aS = aa
	d4 = aQ
	ed = ad
	goto k
fR:
	t9 = *(*int32)(unsafe.Add(a, uint32(bv<<2+aP)))
	if uint32(t9) <= uint32(N) {
		goto fT
	}
	goto fS
fU:
	bw = aQ
	goto fV
fX:
	*(*int32)(unsafe.Add(a, uint32(L+112))) = am
	bK = am
	bL = N
	ac = am + R
	aT = bx
	bM = Y
	bN = dt
	bO = by
	bP = R
	ao = Z
	bQ = aa
	bR = aQ
	bU = ad
	goto d
fY:
	jl = am + 1
	*(*int32)(unsafe.Add(a, uint32(L+112))) = jl
	bK = am
	bL = N
	ac = jl + R
	aT = bx
	bM = Y
	bN = dt
	bO = by
	bP = R
	ao = Z
	bQ = aa
	bR = aQ
	bU = ad
	goto d
ce:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(bz+2))))
	jp = 0
	jq = base.B2i32(fS&4 == jp)
	if jq == jp {
		goto fZ
	}
	jr = 0
	du = base.B2i32(fS&8 == jr)
	if du == jr {
		goto f0
	}
	if fS&16 != 0 {
		goto f1
	}
	uf = *(*int32)(unsafe.Add(a, uint32(fL+68)))
	dv = du
	dw = uf
o:
	ug = *(*int32)(unsafe.Add(a, uint32(bz+40)))
	uh = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	dx = uh
	dy = ug
	dz = dw
	fT = dv
	goto cf
fZ:
	uc = *(*int32)(unsafe.Add(a, _consts[62]))
	dv = jq
	dw = uc
	goto o
f0:
	ud = *(*int32)(unsafe.Add(a, _consts[61]))
	dv = du
	dw = ud
	goto o
f1:
	ue = *(*int32)(unsafe.Add(a, _consts[65]))
	dv = du
	dw = ue
	goto o
cg:
	uj = m.G1
	if uj == 2 {
		goto f2
	}
	dA = dy
	fV = dx
	fW = dz
f3:
	ur = m.G1
	us = m.G1
	if us == 2 {
		goto f4
	}
	js = 0
f5:
	if base.B2i32(ur == 0)|base.B2i32(js == 0) != 0 {
		goto f6
	}
	ju = dA
f7:
	uB = m.G1
	if uB == 0 {
		goto f8
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	uL = m.G1
	if uL == 1 {
		e = dx
		f = dy
		g = dz
		h = fT
		i = fN
		j = fO
		k = fP
		l = bA
		n = fQ
		o = fR
		r = gs
		p = 29
		goto a
	}
	bB = jv
	goto ch
f2:
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um - 12
	un = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(un)))
	uo = *(*int32)(unsafe.Add(a, uint32(fU)))
	up = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	dA = uo
	fV = up
	fW = uq
	goto f3
f9:
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = jt
	uE = m.G2
	uF = m.G2
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	*(*int32)(unsafe.Add(a, uint32(uE))) = uG + 4
	uH = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = dA
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = fV
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = fW
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK + 12
	jv = 0
	goto H
f4:
	ut = m.G2
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(ut))) = uv - 4
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	js = uy
	goto f5
f6:
	jt = 0
	m.StepsLeft = b - 1
	uz = Fn7907(m, dA, fV, fW, jt)
	a = m.M
	b = m.StepsLeft
	uA = m.G1
	if uA == 1 {
		goto f9
	}
	ju = uz
	goto f7
f8:
	jv = ju
	goto H
ci:
	if bB&1 == 0 {
		m.StepsLeft = b - 1
		uN = Fn7914(m, bB)
		a = m.M
		b = m.StepsLeft
		y = uN
		z = bA
		goto b
	}
	y = bB<<8 | 14
	z = bA
	goto b
ck:
	y = 6
	z = fY
	goto b
cm:
	jH = (dB - 1) & 65535
	if uint32(jH) <= 151 {
		goto ga
	}
	f7 = 17012021
gb:
	*(*int32)(unsafe.Add(a, uint32(bC))) = f7
	f8 = f7
	goto cn
ga:
	uQ = *(*int32)(unsafe.Add(a, uint32(jH<<2)+uint32(_consts[66])))
	f7 = uQ
	goto gb
co:
	m.StepsLeft = b - 1
	Fn3982(m, 16814160, bC)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		e = f8
		f = fZ
		g = f0
		h = f1
		i = f3
		j = dB
		k = f4
		l = bC
		n = f5
		o = f6
		r = gt
		p = 30
		goto a
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	jJ = bD + 16
	wP = *(*float64)(unsafe.Add(a, uint32(jJ)))
	dJ = jJ
	bT = wP
	goto ct
cu:
	dK = 0
	uW = m.G1
	if uW == 2 {
		goto gc
	}
	gu = bT
	jK = dK
	jL = dK
	jM = dK
gd:
	u4 = m.G1
	if u4 == 2 {
		goto ge
	}
	ga = dK
gf:
	vb = m.G1
	if vb == 0 {
		goto gg
	}
	dM = jK
	dN = jL
	gc = jM
gh:
	ve = m.G1
	jO = 0
	if base.B2i32(ve == jO)|base.B2i32(ga == jO) != 0 {
		goto gi
	}
	ab = dM
gj:
	vh = m.G1
	if vh == 0 {
		goto gk
	}
	gd = dN
gl:
	vi = m.G1
	if vi == 0 {
		goto gm
	}
gn:
	vk = m.G1
	if base.B2i32(vk == 0)|base.B2i32(ga == 1) != 0 {
		goto gp
	}
h:
	vm = m.G1
	if vm == 0 {
		goto gq
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	vw = m.G1
	if vw == 1 {
		e = dJ
		f = bD
		g = dC
		h = f9
		i = dE
		j = dF
		k = dG
		l = bE
		n = dH
		o = dI
		r = bT
		p = 31
		goto a
	}
	bF = jT
	goto cv
gc:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 20
	u0 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(u0)))
	wQ = *(*float64)(unsafe.Add(a, uint32(dL)))
	u1 = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	u2 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	gu = wQ
	jK = u3
	jL = u1
	jM = u2
	goto gd
J:
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = jS
	vp = m.G2
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vp))) = vr + 4
	vs = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*float64)(unsafe.Add(a, uint32(dO))) = gu
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = jQ
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = jR
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = gc
	vt = m.G2
	vu = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = vv + 20
	jT = 0
	goto I
ge:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 4
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	ga = va
	goto gf
gg:
	vc = m.G0
	gb = vc - 16
	m.G0 = gb
	jN = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = jN
	vd = *(*int32)(unsafe.Add(a, _consts[67]))
	dM = jN
	dN = vd
	gc = gb
	goto gh
gi:
	m.StepsLeft = b - 1
	vf = Fn4431(m, dM, dN, 4, 20)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		jQ = dM
		jR = dN
		jS = 0
		goto J
	}
	ab = vf
	goto gj
gk:
	*(*float64)(unsafe.Add(a, uint32(ab+12))) = gu
	gd = base.B2i32(ab == 0)
	goto gl
gm:
	if gd != 0 {
		goto h
	}
	if ab&3 != 0 {
		goto h
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if vj&8 != 0 {
		goto h
	}
	goto gn
gp:
	m.StepsLeft = b - 1
	Fn8400(m, ab)
	a = m.M
	b = m.StepsLeft
	jP = 1
	vl = m.G1
	if vl == jP {
		jQ = ab
		jR = gd
		jS = jP
		goto J
	}
	goto h
gq:
	m.G0 = gc + 16
	jT = ab
	goto I
cw:
	vy = m.G1
	if vy == 2 {
		goto gr
	}
	dP = bF
gs:
	vF = m.G1
	vG = m.G1
	if vG == 2 {
		goto gt
	}
	jU = 0
gu:
	if base.B2i32(vF == 0)|base.B2i32(jU == 0) != 0 {
		goto gv
	}
gw:
	vO = m.G1
	if vO == 0 {
		goto gx
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vZ = m.G1
	if vZ == 1 {
		e = dJ
		f = bD
		g = dC
		h = bF
		i = dE
		j = dF
		k = dG
		l = bE
		n = dH
		o = dI
		r = bT
		p = 32
		goto a
	}
	jX = jW
	goto cx
gr:
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB - 4
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	dP = vE
	goto gs
gy:
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = 0
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	jV = 4
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT + jV
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = dP
	vW = m.G2
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vW))) = vY + jV
	jW = 0
	goto K
gt:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	jU = vM
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn6599(m, dP)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		goto gy
	}
	goto gw
gx:
	jW = dP
	goto K
cz:
	gf = bG - 8
	if uint32(bG) < uint32(gf) {
		goto gz
	}
	dV = gf
gA:
	dW = bG
	dX = ge - 4
	j0 = gf
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dW) <= uint32(dV) {
		dZ = dW
		T = bH
		bJ = dQ
		d0 = dX
		d1 = dR
		d2 = dV
		d3 = j0
		an = bI
		aR = dS
		aS = dT
		d4 = dU
		ed = ec
		goto k
	}
	dY = dW - 1
	gg = *(*int32)(unsafe.Add(a, uint32(dX)))
	j1 = dX - 4
	if uint32(bH) < uint32(gg) {
		dW = dY
		dX = j1
		j0 = gg
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(dQ+112))) = dY
	bK = dY
	bL = bH
	ac = dY + bI
	aT = j1
	bM = dR
	bN = dV
	bO = gg
	bP = bI
	ao = dS
	bQ = dT
	bR = dU
	bU = ec
	goto d
gz:
	dV = 0
	goto gA
cA:
	j2 = 8
	d5 = aR + j2
	v3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	j3 = *(*int32)(unsafe.Add(a, uint32(aS+j2)))
	d6 = 0
	gh = v3 - 1
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(uint32(gh-d6)>>1) + d6
	d8 = *(*int32)(unsafe.Add(a, uint32(j3+d7<<2)))
	if T == d8 {
		goto gD
	}
	v4 = base.B2i32(uint32(d8) < uint32(T))
	if uint32(d8) < uint32(T) {
		goto gE
	}
	d9 = d6
gF:
	if uint32(d8) < uint32(T) {
		goto gG
	}
	gi = d7 - 1
gH:
	if uint32(d9) <= uint32(gi) {
		d6 = d9
		gh = gi
		goto gC
	}
	j4 = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = j4 + an
	v5 = *(*int32)(unsafe.Add(a, uint32(j3+j4<<2)))
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = T - v5
gI:
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ+112))) = j5 - an
	j6 = j5
	goto cB
gD:
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d5))) = an + d7
	goto gI
gE:
	d9 = d7 + 1
	goto gF
gG:
	gi = gh
	goto gH
cC:
	j8 = 1
	y = ac<<(uint(j8)%32) | j8
	z = ao
	goto b
cD:
	gj = 0
	v8 = m.G1
	if v8 == 2 {
		goto gJ
	}
	bS = ac
	j9 = gj
	ka = gj
gK:
	wg = m.G1
	if wg == 2 {
		goto gL
	}
	kb = gj
gM:
	wn = m.G1
	if wn == 0 {
		goto gN
	}
	ea = j9
	eb = ka
gO:
	wp = m.G1
	kd = 0
	if base.B2i32(wp == kd)|base.B2i32(kb == kd) != 0 {
		goto gP
	}
	ap = ea
gQ:
	ws = m.G1
	if ws == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	wD = m.G1
	if wD == 1 {
		e = bK
		f = bL
		g = ac
		h = aT
		i = bN
		j = bO
		k = bP
		l = ao
		n = bQ
		o = bR
		r = bU
		p = 33
		goto a
	}
	ki = kh
	goto cE
gJ:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 12
	wc = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(wc)))
	wd = *(*int32)(unsafe.Add(a, uint32(gk)))
	we = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	wf = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	bS = wd
	j9 = we
	ka = wf
	goto gK
gS:
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = 0
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 4
	wz = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = bS
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = eb
	wA = m.G2
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = wC + 12
	kh = 0
	goto L
gL:
	wh = m.G2
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = wj - 4
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	kb = wm
	goto gM
gN:
	kc = bS >> 31
	wo = *(*int32)(unsafe.Add(a, _consts[53]))
	ea = wo
	eb = kc ^ bS - kc
	goto gO
gP:
	gl = 1
	m.StepsLeft = b - 1
	wq = Fn3221(m, ea, gl, gl)
	a = m.M
	b = m.StepsLeft
	wr = m.G1
	if wr == gl {
		goto gS
	}
	ap = wq
	goto gQ
gR:
	gm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if gm&16384 != 0 {
		goto gT
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = eb
	kf = gm
	kg = 1
gU:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = kg
	if bS < 0 {
		goto gV
	}
gW:
	kh = ap
	goto L
gT:
	ke = gm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ap))) = ke
	kf = ke
	kg = eb
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(ap))) = kf & -8193
	goto gW
cF:
	m.G0 = z + 16
	m.StepsLeft = b
	return y
}
func Fn5473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, k5, k6, k7, k8, k9, N, la, lb, lc, ld, le, lf, lg, lh, li int32
	var lj, lk, ll, lm, aW, bO, g0, bP, g1, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ln, lo, lp, lq, lr, ls, lt, g, lu, g2, g3, dX, c, lv, g4 int32
	var lw, lx, ly, lz, lA, lB, lC, bY, lD, lE, lF, lG, lH, lI, lJ, dY int32
	var lK, g5, lL, lM, dZ, lN, g6, lO, bZ, lP, lQ, g7, d0, lR, lS, g8 int32
	var lT, g9, lU, ha, hb, lV, lW, lX, lY, lZ, hc, l2, l3, l4, l5, l6 int32
	var b0, l7, hd, l8, b1, l9, he, hf, k, O, W, hg, X, ad, Y, d1 int32
	var ae, Z, e, ao, hh, ma, b2, mb, d2, mc, md, me, mf, mg, d3, mh int32
	var mi, mj, d4, aX, hi, mk, ml, mm, mn, mo, mp, mq, hj, mr, ms, d5 int32
	var d6, mt, hk, mu, mv, hl, mw, mx, my, mz, mA, mB, mC, d7, mD, mE int32
	var mF, hm, hn, mG, ho, mH, hp, ap, af, mI, hq, mJ, mK, b3, A, mL int32
	var b4, mM, mN, mO, mP, mQ, aY, mR, mS, mT, mU, mV, d8, b5, hr, d9 int32
	var hs, mW, mX, mY, mZ, m0, m1, m2, ea, m3, ht, eb, ec, ed, m4, hu int32
	var m5, m6, aL, m7, hv, m8, m9, hw, ee, na, hx, nb, nc, hy, hz, hA int32
	var nd, ne, nf, ng, nh, ni, aZ, nj, nk, nl, hB, nm, d, nn, hC, no int32
	var b6, f, np, nq, hD, nr, hE, hF, hG, h, i, E, hH, j, C, B int32
	var ns, D, nt, nu, hI, ef, nv, nw, nx, ny, nz, eg, nA, nB, nC, b7 int32
	var b8, a0, nD, nE, nF, nG, nH, nI, nJ, ag, nK, hJ, eh, nL, nM, b9 int32
	var nN, nO, hK, nP, F, nQ, nR, a1, nS, hL, nT, nU, nV, hM, aM, nW int32
	var nX, ei, nY, hN, hO, ca, nZ, n0, n1, cb, n2, a2, ej, n3, n4, n5 int32
	var a3, n6, n7, ek, n8, n9, oa, el, ob, hP, hQ, hR, oc, od, oe, hS int32
	var cc, of, aq, ar, as, at, og, oh, oi, oj, ok, ol, em, om, on, oo int32
	var hT, op, cd, oq, or, os, en, ot, hU, ou, ov, ah, eo, hV, ce, hW int32
	var hX, ep, hY, eq, cf, ow, ox, oy, er, oz, hZ, h0, oA, oB, h1, S int32
	var cg, oC, h2, h3, oD, au, oE, oF, h4, oG, oH, oI, oJ, oK, h5, oL int32
	var oM, ch, h6, oN, oO, oP, oQ, oR, oS, oT, h7, oU, oV, es, oW, h8 int32
	var oX, oY, h9, oZ, o0, o1, o2, o3, o4, o5, ia, o6, o7, o8, ib, o9 int32
	var et, pa, ci, pb, eu, pc, pd, pe, pf, pg, ev, ph, pi, pj, aN, ic int32
	var id, pk, pl, pm, pn, po, pp, pq, ie, pr, ps, ig, pt, ih, ew, ex int32
	var pu, ii, ij, pv, pw, ik, px, py, pz, pA, pB, pC, pD, ey, pE, pF int32
	var pG, il, pH, im, ai, aa, pI, ez, pJ, pK, pL, pM, pN, eA, pO, pP int32
	var pQ, cj, ck, a4, pR, pS, pT, pU, pV, pW, pX, aj, pY, in, eB, pZ int32
	var p0, cl, p1, p2, io, p3, G, p4, p5, a5, p6, ip, p7, p8, p9, iq int32
	var aO, qa, qb, eC, qc, ir, is, cm, qd, qe, qf, cn, qg, a6, eD, qh int32
	var qi, qj, a7, qk, ql, eE, qm, qn, qo, eF, qp, it, iu, iv, qq, qr int32
	var qs, iw, co, qt, av, aw, ax, ay, qu, qv, qw, qx, qy, qz, eG, qA int32
	var qB, qC, ix, qD, cp, qE, qF, qG, eH, qH, iy, eI, qI, qJ, qK, cq int32
	var qL, qM, qN, P, qO, cr, qP, iz, iA, qQ, az, qR, qS, iB, qT, qU int32
	var qV, qW, qX, iC, qY, qZ, cs, iD, q0, q1, q2, q3, q4, q5, q6, iE int32
	var q7, q8, eJ, q9, iF, ra, rb, iG, rc, rd, re, rf, rg, rh, ri, iH int32
	var rj, rk, rl, iI, rm, eK, rn, ct, ro, eL, rp, rq, rr, rs, rt, eM int32
	var ru, rv, rw, aP, iJ, iK, rx, ry, rz, rA, rB, rC, rD, iL, rE, rF int32
	var iM, rG, iN, eN, eO, rH, iO, iP, rI, rJ, iQ, rK, rL, rM, rN, rO int32
	var rP, rQ, eP, rR, rS, rT, iR, rU, iS, ak, ab, rV, eQ, rW, rX, rY int32
	var rZ, r0, eR, r1, r2, r3, cu, cv, a8, r4, r5, r6, r7, r8, r9, sa int32
	var al, sb, iT, eS, sc, sd, cw, se, sf, iU, sg, H, sh, si, a9, sj int32
	var iV, sk, sl, sm, iW, aQ, sn, so, eT, sp, iX, iY, cx, sq, sr, ss int32
	var cy, st, ba, eU, su, sv, sw, bb, sx, sy, eV, sz, sA, sB, eW, sC int32
	var iZ, i0, i1, sD, sE, sF, i2, cz, sG, aA, aB, aC, aD, sH, sI, sJ int32
	var sK, sL, sM, eX, sN, sO, sP, i3, sQ, cA, sR, sS, sT, eY, sU, i4 int32
	var cB, sV, sW, sX, cC, sY, i5, sZ, s0, s1, s2, s3, cD, s4, s5, s6 int32
	var s7, eZ, e0, bc, i6, s8, s9, ta, tb, tc, td, te, i7, tf, tg, e1 int32
	var e2, th, i8, ti, tj, i9, tk, tl, tm, tn, to, tp, tq, cE, tr, ts int32
	var tt, ja, tu, e3, tv, jb, cF, tw, tx, ty, cG, tz, jc, tA, tB, tC int32
	var tD, tE, cH, tF, tG, tH, tI, e4, e5, bd, jd, tJ, tK, tL, tM, tN int32
	var tO, tP, je, tQ, tR, e6, e7, tS, jf, tT, tU, jg, tV, tW, tX, tY int32
	var tZ, t0, t1, cI, t2, t3, t4, jh, t5, e8, t6, ji, e9, t7, t8, t9 int32
	var T, ua, ub, uc, jj, ud, am, ue, fa, uf, cJ, cK, ug, fb, be, uh int32
	var fc, jk, ui, uj, fd, jl, uk, ul, fe, jm, um, un, jn, cL, uo, ff int32
	var jo, cM, up, fg, uq, ur, us, ut, uu, fh, uv, uw, ux, fi, ac, jp int32
	var uy, uz, uA, uB, uC, uD, uE, fj, uF, uG, fk, jq, cN, uH, uI, uJ int32
	var jr, uK, uL, fl, uM, cO, uN, uO, js, uP, jt, uQ, ju, jv, uR, uS int32
	var uT, uU, uV, uW, fm, uX, uY, uZ, jw, u0, fn, u1, jx, jy, fo, fp int32
	var u2, fq, cP, cQ, u3, u4, u5, fr, u6, jz, cR, cS, u7, u8, u9, cT int32
	var va, jA, vb, vc, vd, ve, vf, cU, vg, vh, vi, vj, fs, ft, bf, jB int32
	var vk, vl, vm, vn, vo, vp, vq, jC, vr, vs, fu, fv, vt, jD, vu, vv int32
	var jE, vw, vx, vy, vz, vA, vB, vC, cV, vD, vE, vF, jF, vG, fw, vH int32
	var fx, cW, cX, vI, vJ, vK, fy, vL, cY, fz, fA, vM, vN, cZ, c0, vO int32
	var vP, vQ, c1, c2, jG, c3, c4, vR, vS, vT, vU, c5, vV, jH, vW, vX int32
	var vY, vZ, v0, c6, v1, v2, v3, v4, fB, fC, bg, jI, v5, v6, v7, v8 int32
	var v9, wa, wb, jJ, wc, wd, fD, fE, we, jK, wf, wg, jL, wh, wi, wj int32
	var wk, wl, wm, wn, c7, wo, wp, wq, jM, wr, fF, ws, fG, fH, c8, fI int32
	var fJ, wt, wu, jN, c9, da, db, dc, fK, wv, dd, ww, jO, wx, wy, wz int32
	var wA, wB, de, wC, wD, wE, wF, fL, fM, bh, jP, wG, wH, wI, wJ, wK int32
	var wL, wM, jQ, wN, wO, fN, fO, wP, jR, wQ, wR, jS, wS, wT, wU, wV int32
	var wW, wX, wY, df, wZ, w0, w1, jT, w2, fP, w3, bi, bj, bk, bl, bm int32
	var w4, fQ, w5, w6, w7, w8, w9, fR, xa, xb, xc, dg, dh, bn, xd, xe int32
	var xf, xg, xh, xi, xj, an, xk, jU, fS, xl, xm, di, xn, xo, jV, xp int32
	var I, xq, xr, bo, xs, jW, xt, xu, xv, jX, aR, xw, xx, fT, xy, jY int32
	var jZ, dj, xz, xA, xB, dk, xC, bp, fU, xD, xE, xF, bq, xG, xH, fV int32
	var xI, xJ, xK, fW, xL, j0, j1, j2, xM, xN, xO, j3, dl, xP, aE, aF int32
	var aG, aH, xQ, xR, xS, xT, xU, xV, fX, xW, xX, xY, j4, xZ, dm, x0 int32
	var x1, x2, j5, J, K, U, V, L, x3, j6, dn, br, x4, j7, x5, x6 int32
	var x7, j8, fY, x8, aI, aS, fZ, aT, aU, do, aV, x9, dp, ya, dq, yb int32
	var yc, yd, ye, yf, f0, yg, yh, yi, bs, j9, ka, yj, yk, yl, ym, yn int32
	var yo, yp, bt, yq, yr, kb, kc, aJ, kd, bu, ys, yt, yu, ke, yv, yw int32
	var f1, yx, dr, yy, bv, yz, yA, kf, yB, ds, yC, kg, yD, dt, yE, yF int32
	var yG, f2, yH, f3, yI, yJ, yK, du, dv, dw, yL, yM, yN, yO, yP, yQ int32
	var f4, yR, yS, yT, kh, yU, bw, yV, yW, dx, yX, ki, yY, yZ, y0, y1 int32
	var y2, f5, y3, y4, y5, f6, bx, kj, y6, y7, y8, y9, za, zb, zc, kk int32
	var zd, ze, f7, f8, zf, kl, zg, zh, km, zi, zj, zk, zl, zm, zn, zo int32
	var f9, zp, zq, zr, kn, zs, ko, zt, zu, kp, kq, ga, gb, gc, gd, ge int32
	var dy, gf, gg, gh, zv, zw, dz, zx, zy, zz, by, dA, kr, dB, dC, dD int32
	var ks, dE, dF, dG, zA, kt, zB, gi, dH, dI, zC, ku, zD, zE, zF, zG int32
	var zH, gj, zI, zJ, zK, gk, bz, kv, zL, zM, zN, zO, zP, zQ, zR, kw int32
	var zS, zT, gl, gm, zU, kx, zV, zW, ky, zX, zY, zZ, z0, z1, z2, z3 int32
	var gn, z4, z5, z6, kz, z7, gp, z8, bA, dJ, kA, dK, dL, dM, dN, dO int32
	var dP, dQ, z9, Aa, dR, Ab, kB, Ac, Ad, Ae, Af, Ag, gq, Ah, Ai, Aj int32
	var gr, bB, kC, Ak, Al, Am, An, Ao, Ap, Aq, kD, Ar, As, gs, gt, At int32
	var kE, Au, Av, kF, Aw, Ax, Ay, Az, AA, AB, AC, gu, AD, AE, AF, kG int32
	var AG, gv, AH, aK, gw, kH, gx, kI, kJ, kK, gy, gz, gA, AI, kL, kM int32
	var AJ, kN, dS, gB, gC, gD, AK, kO, AL, AM, AN, AO, AP, gE, AQ, AR int32
	var AS, gF, bC, kP, AT, AU, AV, AW, AX, AY, AZ, kQ, A0, A1, gG, gH int32
	var A2, kR, A3, A4, kS, A5, A6, A7, A8, A9, Ba, Bb, gI, Bc, Bd, Be int32
	var kT, Bf, kU, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Bg, gJ int32
	var kV, gK, gL, gM, gN, dT, gO, gP, gQ, gR, gS, gT, gU, gV, Bh, Bi int32
	var Bj, Bk, Bl, Bm, Bn, Bo, dU, Bp, Bq, Br, Bs, Bt, Bu, Bv, gW, Bw int32
	var kW, Bx, By, gX, Bz, kX, BA, dV, BB, BC, kY, gY, BD, BE, kZ, BF int32
	var k0, BG, k1, k2, BH, BI, BJ, BK, BL, k3, BM, BN, BO, BP, BQ, dW int32
	var BR, k4, BS, BT, gZ, BU, BV, BW, BX, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, BY, BZ, B0, B1, B2, B3, Q, B4, B5 int32
	var B6 int32
	_ = BV
	R = 0
	k5 = m.G1
	if k5 == 2 {
		goto Z
	}
	aW = l0
	bO = l1
	g0 = R
	bP = R
	g1 = R
	bQ = R
	bR = R
	bS = R
	bT = R
	bU = R
	bV = R
	bW = R
	bX = R
aa:
	ln = m.G1
	if ln == 2 {
		goto ab
	}
	g = R
ac:
	lu = m.G1
	if lu == 0 {
		goto ad
	}
	dX = g0
	c = g1
ae:
	lv = m.G1
	g4 = 0
	if base.B2i32(lv == g4)|base.B2i32(g == g4) != 0 {
		goto af
	}
	hd = dX
ag:
	l8 = m.G1
	if l8 != 0 {
		goto ah
	}
	b1 = base.B2i32(aW == 0)
ai:
	l9 = m.G1
	if l9 == 0 {
		goto aj
	}
	he = b1
	hf = bV
	k = bX
ak:
	O = aW
	W = bO
	hg = he
	X = bP
	ad = bQ
	Y = bR
	d1 = bS
	ae = bT
	Z = bU
	e = hf
	ao = bW
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == W {
		goto am
	}
	hh = 16992375
an:
	ma = m.G1
	if ma != 0 {
		goto ao
	}
	b2 = hh
ap:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(g == 1) != 0 {
		goto aq
	}
	ho = b2
ar:
	mH = m.G1
	if mH == 0 {
		goto as
	}
	ap = ho
	af = d1
at:
	mI = m.G1
	if mI == 0 {
		goto au
	}
	b3 = ap
	A = ao
av:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(g == 2) != 0 {
		goto aw
	}
	d = ad
ax:
	nn = m.G1
	if nn == 0 {
		goto ay
	}
	b6 = b3
	f = ae
az:
	np = m.G1
	if np == 0 {
		goto aA
	}
	hE = b6
	hF = Y
	hG = af
aB:
	h = O
	i = W
	E = hE
	hH = X
	j = hF
	C = hG
	B = Z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = m.G1
	if ns != 0 {
		goto aD
	}
	D = E & 255
aE:
	nt = m.G1
	if nt == 0 {
		goto aF
	}
aG:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(g == 3) != 0 {
		goto aH
	}
	cd = E
aI:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(g == 4) != 0 {
		goto aJ
	}
	en = cd
aK:
	ot = m.G1
	if ot == 0 {
		J = h
		K = i
		U = en
		V = D
		L = B
		goto b
	}
	hU = en
aL:
	ou = m.G1
	if ou == 0 {
		goto aM
	}
	eq = hU
	cf = D
aN:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(g == 5) != 0 {
		goto aO
	}
	er = eq
aP:
	oz = m.G1
	if oz == 0 {
		J = h
		K = i
		U = er
		V = cf
		L = B
		goto b
	}
	hZ = er
	h0 = cf
aQ:
	oA = m.G1
	if oA == 0 {
		goto aR
	}
	S = hZ
	cg = h0
aS:
	oC = m.G1
	if oC == 0 {
		goto aT
	}
	au = cg
aU:
	oE = m.G1
	if oE == 0 {
		goto aV
	}
aW:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(g == 6) != 0 {
		goto aX
	}
	et = S
aY:
	pa = m.G1
	if pa == 0 {
		ai = et
		aa = au
		goto g
	}
	ci = et
aZ:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(g == 7) != 0 {
		goto a0
	}
	im = ci
a1:
	ai = im
	aa = au
g:
	pI = m.G1
	if base.B2i32(pI == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cp = ai
a3:
	qE = m.G1
	if base.B2i32(qE == 0)|base.B2i32(g == 9) != 0 {
		goto a4
	}
	eH = cp
a5:
	qH = m.G1
	if qH == 0 {
		J = h
		K = i
		U = eH
		V = aa
		L = B
		goto b
	}
	iy = eH
	eI = aa
a6:
	qI = m.G1
	if qI == 0 {
		goto a7
	}
	cq = iy
a8:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(g == 10) != 0 {
		goto a9
	}
	P = cq
ba:
	qO = m.G1
	if qO != 0 {
		goto bb
	}
	cr = base.B2i32(P == 0)
bc:
	qP = m.G1
	if qP == 0 {
		goto bd
	}
	az = cr
be:
	qR = m.G1
	if qR == 0 {
		goto bf
	}
bg:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(g == 11) != 0 {
		goto bh
	}
	eK = P
bi:
	rn = m.G1
	if rn == 0 {
		ak = eK
		ab = az
		goto h
	}
	ct = eK
bj:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(g == 12) != 0 {
		goto bk
	}
	iS = ct
bl:
	ak = iS
	ab = az
h:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(g == 13) != 0 {
		goto bm
	}
	cA = ak
bn:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(g == 14) != 0 {
		goto bo
	}
	eY = cA
bp:
	sU = m.G1
	if sU == 0 {
		J = h
		K = i
		U = eY
		V = ab
		L = B
		goto b
	}
	i4 = eY
	cB = ab
bq:
	sV = m.G1
	if sV == 0 {
		goto br
	}
	cC = i4
bs:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(g == 15) != 0 {
		goto bt
	}
	e3 = cC
bu:
	tv = m.G1
	if tv == 0 {
		J = h
		K = i
		U = e3
		V = cB
		L = B
		goto b
	}
	jb = e3
	cF = cB
bv:
	tw = m.G1
	if tw == 0 {
		goto bw
	}
	cG = jb
bx:
	tz = m.G1
	if base.B2i32(tz == 0)|base.B2i32(g == 16) != 0 {
		goto by
	}
	e8 = cG
bz:
	t6 = m.G1
	if t6 == 0 {
		J = h
		K = i
		U = e8
		V = cF
		L = B
		goto b
	}
	ji = e8
	e9 = cF
bA:
	t7 = m.G1
	if t7 == 0 {
		goto bB
	}
	T = ji
bC:
	ua = m.G1
	if base.B2i32(ua == 0)|base.B2i32(g == 17) != 0 {
		goto bD
	}
	jj = e9
bE:
	ud = m.G1
	if ud != 0 {
		goto bF
	}
	am = T & 1
bG:
	ue = m.G1
	if ue == 0 {
		goto bH
	}
	cM = B
bI:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(g == 18) != 0 {
		goto bJ
	}
	fn = cM
bK:
	u1 = m.G1
	if u1 == 0 {
		goto bL
	}
	jy = am
bM:
	fo = jy
	fp = fn
bN:
	u2 = m.G1
	if u2 == 0 {
		c9 = h
		da = i
		db = fo
		dc = fp
		fK = int32(uint32(T)>>1) & 7
		goto bO
	}
	fq = T
	cP = fo
	cQ = fp
bP:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(g == 19) != 0 {
		goto bQ
	}
	fr = fq
bR:
	u6 = m.G1
	if u6 == 0 {
		J = h
		K = i
		U = fr
		V = cP
		L = cQ
		goto b
	}
	jz = fr
	cR = cP
	cS = cQ
bS:
	u7 = m.G1
	if u7 == 0 {
		goto bT
	}
	cT = jz
bU:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(g == 20) != 0 {
		goto bV
	}
	fw = cT
bW:
	vH = m.G1
	if vH == 0 {
		J = h
		K = i
		U = fw
		V = cR
		L = cS
		goto b
	}
	fx = fw
	cW = cR
	cX = cS
bX:
	vI = m.G1
	if base.B2i32(vI == 0)|base.B2i32(g == 21) != 0 {
		goto bY
	}
	fy = fx
bZ:
	vL = m.G1
	if vL == 0 {
		J = h
		K = i
		U = fy
		V = cW
		L = cX
		goto b
	}
	cY = fy
	fz = cW
	fA = cX
b0:
	vM = m.G1
	if vM == 0 {
		goto b1
	}
	cZ = h
	c0 = i
b2:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(g == 22) != 0 {
		goto b3
	}
b4:
	vQ = m.G1
	if vQ == 0 {
		goto b5
	}
	c1 = cZ
	c2 = c0
	jG = cY
	c3 = fz
	c4 = fA
b6:
	vR = m.G1
	if vR == 0 {
		goto b7
	}
	c5 = jG
b8:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(g == 23) != 0 {
		goto b9
	}
	fF = c5
ca:
	ws = m.G1
	if ws == 0 {
		J = c1
		K = c2
		U = fF
		V = c3
		L = c4
		goto b
	}
	fG = c1
	fH = c2
	c8 = fF
	fI = c3
	fJ = c4
r:
	wt = m.G1
	if wt != 0 {
		goto cb
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c8+16)))
	jN = wu
cc:
	c9 = fG
	da = fH
	db = fI
	dc = fJ
	fK = jN
bO:
	wv = m.G1
	if wv == 0 {
		goto cd
	}
	dd = fK
ce:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(g == 24) != 0 {
		goto cf
	}
	fP = dd
cg:
	w3 = m.G1
	if w3 == 0 {
		J = c9
		K = da
		U = fP
		V = db
		L = dc
		goto b
	}
	bi = c9
	bj = da
	bk = fP
	bl = db
	bm = dc
s:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(g == 25) != 0 {
		goto ch
	}
	dm = bk
ci:
	x0 = m.G1
	if base.B2i32(x0 == 0)|base.B2i32(g == 26) != 0 {
		goto cj
	}
	j5 = dm
ck:
	J = bi
	K = bj
	U = j5
	V = bl
	L = bm
b:
	x3 = m.G1
	if x3 == 0 {
		goto cl
	}
	dn = U
	br = V
cm:
	x4 = m.G1
	if br != 0 {
		goto cn
	}
	j7 = 1
co:
	if j7 != 0 {
		goto cp
	}
	fY = br
cq:
	x8 = m.G1
	if x8 == 0 {
		goto cr
	}
	aI = J
	aS = K
	fZ = dn
	aT = fY
	aU = j
	do = C
	aV = L
t:
	x9 = m.G1
	if x9 == 0 {
		goto cs
	}
	dp = fZ
ct:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(g == 28) != 0 {
		goto cu
	}
	bw = do
cv:
	yV = m.G1
	if yV == 0 {
		goto cw
	}
	dx = dp
cx:
	yX = m.G1
	if base.B2i32(yX == 0)|base.B2i32(g == 29) != 0 {
		goto cy
	}
	ko = dx
cz:
	zt = m.G1
	if zt == 0 {
		goto cA
	}
	kq = aI
	ga = aS
	gb = ko
	gc = aT
	gd = d
	ge = aU
	dy = bw
	gf = f
	gg = aV
	gh = A
cB:
	zv = m.G1
	if zv == 0 {
		goto cC
	}
	dz = kq
cD:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(g == 30) != 0 {
		goto cE
	}
cF:
	zz = m.G1
	if zz == 0 {
		goto cG
	}
	by = dz
	dA = ga
	kr = gb
	dB = gc
	dC = gd
	dD = ge
	ks = dy
	dE = gf
	dF = gg
	dG = gh
cH:
	zA = m.G1
	if zA == 0 {
		goto cI
	}
	dH = kr
	dI = ks
cJ:
	zC = m.G1
	if base.B2i32(zC == 0)|base.B2i32(g == 31) != 0 {
		goto cK
	}
	gp = dH
cL:
	z8 = m.G1
	if z8 == 0 {
		bD = by
		bE = dA
		bF = gp
		bG = dB
		bH = dC
		bI = dD
		bJ = dI
		bK = dE
		bL = dF
		bM = e
		bN = dG
		goto l
	}
	bA = by
	dJ = dA
	kA = gp
	dK = dB
	dL = dC
	dM = dD
	dN = dI
	dO = dE
	dP = dF
	dQ = dG
cM:
	z9 = m.G1
	if z9 == 0 {
		goto cN
	}
	dR = kA
cO:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(g == 32) != 0 {
		goto cP
	}
	gv = dR
cQ:
	AH = m.G1
	if AH == 0 {
		bD = bA
		bE = dJ
		bF = gv
		bG = dK
		bH = dL
		bI = dM
		bJ = dN
		bK = dO
		bL = dP
		bM = e
		bN = dQ
		goto l
	}
	aK = bA
	gw = dJ
	kH = gv
	gx = dK
	kI = dL
	kJ = dM
	kK = dN
	gy = dO
	gz = dP
	gA = dQ
cR:
	AI = m.G1
	if AI == 0 {
		goto cS
	}
	dS = kH
	gB = kI
	gC = kJ
	gD = kK
cT:
	AK = m.G1
	if base.B2i32(AK == 0)|base.B2i32(g == 33) != 0 {
		goto cU
	}
	kU = dS
cV:
	bD = aK
	bE = gw
	bF = kU
	bG = gx
	bH = gB
	bI = gC
	bJ = gD
	bK = gy
	bL = gz
	bM = e
	bN = gA
l:
	Bg = m.G1
	if Bg == 0 {
		goto cW
	}
	kV = bD
cX:
	gK = kV
	gL = bE
	gM = bF
	gN = bG
	dT = c
	gO = bH
	gP = bI
	gQ = bJ
	gR = bK
	gS = bL
	gT = bM
	gU = bN
	gV = k
cY:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(g == 34) != 0 {
		goto cZ
	}
	k4 = gK
c0:
	BS = m.G1
	if BS == 0 {
		goto c1
	}
	gZ = k4
c2:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(g == 35) != 0 {
		goto c3
	}
c4:
	BX = m.G1
	if BX == 0 {
		goto c5
	}
c6:
	m.StepsLeft = b
	return
Z:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 52
	k9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(N)))
	lb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(N)+16))
	le = *(*int32)(unsafe.Add(a, uint32(N)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(N)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(N)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(N)+32))
	li = *(*int32)(unsafe.Add(a, uint32(N)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(N)+40))
	lk = *(*int32)(unsafe.Add(a, uint32(N)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+48))
	lm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aW = la
	bO = lm
	g0 = lb
	bP = lc
	g1 = ld
	bQ = le
	bR = lf
	bS = lg
	bT = lh
	bU = li
	bV = lj
	bW = lk
	bX = ll
	goto aa
a:
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = z
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 + 4
	B3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = y
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 52
	m.StepsLeft = b
	return
ab:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	g = lt
	goto ac
ad:
	g2 = m.G0
	g3 = g2 - 208
	m.G0 = g3
	dX = g2
	c = g3
	goto ae
af:
	lw = m.G1
	if lw == 2 {
		goto c7
	}
	bY = 16956897
c8:
	lD = m.G1
	if lD == 2 {
		goto c9
	}
	dY = 0
da:
	lK = m.G1
	g5 = 0
	if base.B2i32(lK == g5)|base.B2i32(dY == g5) != 0 {
		goto db
	}
	dZ = bY
dc:
	lN = m.G1
	if lN == 0 {
		goto dd
	}
	d0 = dZ
de:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(dY == 1) != 0 {
		goto df
	}
	g9 = d0
dg:
	lU = m.G1
	if lU == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l7 = m.G1
	if l7 == 1 {
		l = aW
		n = bO
		o = dX
		p = bP
		q = c
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = bV
		x = bW
		y = bX
		z = 0
		goto a
	}
	hd = b0
	goto ag
c7:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	bY = lC
	goto c8
u:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = hb
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	hc = 4
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + hc
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ha
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + hc
	b0 = 0
	goto i
c9:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	dY = lJ
	goto da
db:
	m.StepsLeft = b - 1
	lL = Fn9795(m, bY, 18700576)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		ha = bY
		hb = 0
		goto u
	}
	dZ = lL
	goto dc
dd:
	if dZ < 0 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[68]))
	lO = base.B2i32(g6 == 10)
	if g6 == 10 {
		g7 = lO
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[69]))
	lP = *(*int32)(unsafe.Add(a, _consts[70]))
	if bZ == lP {
		g7 = bZ
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = bZ + 1
	lQ = 10
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(lQ)
	b0 = 0
	goto i
di:
	b0 = -1
	goto i
v:
	d0 = g7
	goto de
df:
	m.StepsLeft = b - 1
	lS = Fn9793(m, 18700576, 10)
	a = m.M
	b = m.StepsLeft
	g8 = 1
	lT = m.G1
	if lT == g8 {
		ha = d0
		hb = g8
		goto u
	}
	g9 = lS
	goto dg
dh:
	b0 = g9 >> 31
	goto i
ah:
	b1 = hd
	goto ai
aj:
	if b1 != 0 {
		gK = aW
		gL = bO
		gM = b1
		gN = bP
		dT = c
		gO = bQ
		gP = bR
		gQ = bS
		gR = bT
		gS = bU
		gT = bV
		gU = bW
		gV = bX
		goto cY
	}
	he = c + 144
	hf = 0
	k = c + 160
	goto ak
am:
	hh = 16957066
	goto an
ao:
	b2 = hg
	goto ap
aq:
	d2 = 0
	mc = m.G1
	if mc == 2 {
		goto dj
	}
	d4 = b2
	aX = d2
	hi = d2
dk:
	mk = m.G1
	if mk == 2 {
		goto dl
	}
	hj = d2
dm:
	mr = m.G1
	if mr == 0 {
		goto dn
	}
	d6 = hi
do:
	mt = m.G1
	hk = 0
	if base.B2i32(mt == hk)|base.B2i32(hj == hk) != 0 {
		goto dp
	}
	hl = aX
dq:
	mw = m.G1
	if mw == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hn = 1
	mG = m.G1
	if mG == hn {
		l = O
		n = W
		o = b2
		p = X
		q = c
		r = ad
		s = Y
		t = d1
		u = ae
		v = Z
		w = e
		x = ao
		y = k
		z = hn
		goto a
	}
	ho = hm
	goto ar
dj:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(d3)))
	mi = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	d4 = mh
	aX = mi
	hi = mj
	goto dk
ds:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d4
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(d7)+8)) = d6
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 12
	hm = 0
	goto w
dl:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hj = mq
	goto dm
dn:
	ms = m.G0
	d5 = ms - 16
	m.G0 = d5
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = aX
	d6 = d5
	goto do
dp:
	m.StepsLeft = b - 1
	mu = Fn9645(m, 18700576, d4, aX)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		goto ds
	}
	hl = mu
	goto dq
dr:
	m.G0 = d6 + 16
	hm = hl
	goto w
as:
	hp = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = hp - 1
	af = hp
	goto at
au:
	switch ap {
	case 0:
		aK = O
		gw = W
		kH = ap
		gx = X
		kI = ad
		kJ = Y
		kK = af
		gy = ae
		gz = Z
		gA = ao
		goto cR
	case 1:
	case 2:
		by = O
		dA = W
		kr = ap
		dB = X
		dC = ad
		dD = Y
		ks = af
		dE = ae
		dF = Z
		dG = ao
		goto cH
	case 3:
		bA = O
		dJ = W
		kA = ap
		dK = X
		dL = ad
		dM = Y
		dN = af
		dO = ae
		dP = Z
		dQ = ao
		goto cM
	default:
		kq = O
		ga = W
		gb = ap
		gc = X
		gd = ad
		ge = Y
		dy = af
		gf = ae
		gg = Z
		gh = ao
		goto cB
	}
	hq = O + 12
	mJ = *(*int32)(unsafe.Add(a, uint32(hq)))
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[71]))))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = mK + 17963872
	b3 = c + 128
	A = hq
	goto av
aw:
	b4 = 0
	mM = m.G1
	if mM == 2 {
		goto dt
	}
	d8 = 16985625
	b5 = b3
	hr = b4
	d9 = b4
	hs = b4
du:
	mW = m.G1
	if mW == 2 {
		goto dv
	}
	ea = b4
dw:
	m3 = m.G1
	if m3 == 0 {
		goto dx
	}
	ec = hr
	ed = hs
dy:
	m4 = m.G1
	hu = 0
	if base.B2i32(m4 == hu)|base.B2i32(ea == hu) != 0 {
		goto dz
	}
	aL = ec
dA:
	m7 = m.G1
	if m7 == 0 {
		goto dB
	}
	ee = d9
dC:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(ea == 1) != 0 {
		goto dD
	}
dE:
	nc = m.G1
	if nc == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nm = m.G1
	if nm == 1 {
		l = O
		n = W
		o = b3
		p = X
		q = c
		r = ad
		s = Y
		t = af
		u = ae
		v = Z
		w = e
		x = A
		y = k
		z = 2
		goto a
	}
	d = hB
	goto ax
dt:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 20
	mQ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(aY)))
	mS = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d8 = mR
	b5 = mV
	hr = mS
	d9 = mT
	hs = mU
	goto du
y:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = hA
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d8
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = hy
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = hz
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = ed
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 20
	hB = 0
	goto x
dv:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	ea = m2
	goto dw
dx:
	ht = m.G0
	eb = ht - 16
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = b5
	ec = ht
	ed = eb
	goto dy
dz:
	m.StepsLeft = b - 1
	m5 = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		hy = ec
		hz = d9
		hA = 0
		goto y
	}
	aL = m5
	goto dA
dB:
	hv = aL + 16
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if m8&32 != 0 {
		goto dG
	}
	hw = hv
dH:
	ee = hw
	goto dC
dG:
	m9 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = m9
	goto dH
dD:
	m.StepsLeft = b - 1
	Fn7414(m, aL, ee, d8, b5)
	a = m.M
	b = m.StepsLeft
	hx = 1
	nb = m.G1
	if nb == hx {
		hy = aL
		hz = ee
		hA = hx
		goto y
	}
	goto dE
dF:
	m.G0 = ed + 16
	hB = aL
	goto x
ay:
	hC = O + 24
	no = *(*int32)(unsafe.Add(a, uint32(hC)))
	b6 = base.B2i32(no == 0)
	f = hC
	goto az
aA:
	if b6 != 0 {
		aI = O
		aS = W
		fZ = b6
		aT = X
		aU = Y
		do = af
		aV = Z
		goto t
	}
	nq = *(*int32)(unsafe.Add(a, uint32(A)))
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(nq<<1)+uint32(_consts[72]))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[73]))))
	hE = nr
	hF = 0
	hG = hD + 17967969
	goto aB
aD:
	D = hH
	goto aE
aF:
	switch D {
	case 0:
		aI = h
		aS = i
		fZ = E
		aT = D
		aU = j
		do = C
		aV = B
		goto t
	default:
		cY = E
		fz = D
		fA = B
		goto b0
	case 65:
		i4 = E
		cB = D
		goto bq
	case 67:
		ji = E
		e9 = D
		goto bA
	case 70:
		jz = E
		cR = D
		cS = B
		goto bS
	case 72:
		fq = E
		cP = D
		cQ = B
		goto bP
	case 73:
		hZ = E
		h0 = D
		goto aQ
	case 74:
		jb = E
		cF = D
		goto bv
	case 75:
		iy = E
		eI = D
		goto a6
	case 76, 78, 86:
		hU = E
		goto aL
	case 79:
		c1 = h
		c2 = i
		jG = E
		c3 = D
		c4 = B
		goto b6
	case 82:
		fx = E
		cW = D
		cX = B
		goto bX
	case 83:
	}
	goto aG
aH:
	hI = 2
	ef = 0
	nv = m.G1
	if nv == hI {
		goto dI
	}
	b7 = hI
	b8 = ef
	a0 = ef
dJ:
	nD = m.G1
	if nD == 2 {
		goto dK
	}
	ag = ef
dL:
	nK = m.G1
	hJ = 0
	if base.B2i32(nK == hJ)|base.B2i32(ag == hJ) != 0 {
		goto dM
	}
	b9 = b7
dN:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(ag == 1) != 0 {
		goto dO
	}
	F = b9
dP:
	nQ = m.G1
	if nQ == 0 {
		goto dQ
	}
	a1 = b8
dR:
	nS = m.G1
	if a1 != 0 {
		goto dS
	}
	hL = 1
dT:
	if hL != 0 {
		goto dU
	}
	aM = a1
dV:
	nW = m.G1
	if nW == 0 {
		goto dW
	}
	ei = a0
dX:
	nY = m.G1
	if nY|ei == 0 {
		goto dY
	}
	ca = ei
dZ:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(ag == 3) != 0 {
		goto d0
	}
	cb = aM
d1:
	n2 = m.G1
	if n2 == 0 {
		goto d2
	}
	a2 = cb
	ej = ca
d3:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(ag == 4) != 0 {
		goto d4
	}
	a3 = ej
d5:
	n6 = m.G1
	if n6 == 0 {
		goto d6
	}
	ek = a2
d7:
	n8 = m.G1
	if base.B2i32(n8 == 0)|base.B2i32(ag == 5) != 0 {
		goto d8
	}
	el = ek
d9:
	ob = m.G1
	if el != 0 {
		goto ea
	}
	hP = 1
eb:
	if hP == 0 {
		cc = F
		goto m
	}
	hQ = el
	hR = a3
ec:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(ag == 6) != 0 {
		goto ed
	}
	hS = F
ee:
	cc = hS
m:
	of = m.G1
	if of == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	op = m.G1
	if op == 1 {
		l = h
		n = i
		o = E
		p = D
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 3
		goto a
	}
	cd = hT
	goto aI
dI:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 12
	nz = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(eg)))
	nB = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	b7 = nA
	b8 = nC
	a0 = nB
	goto dJ
c:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = at
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aq
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = as
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 12
	hT = 0
	goto z
dK:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	ag = nJ
	goto dL
dM:
	eh = 0
	m.StepsLeft = b - 1
	nL = Fn8681(m, b7, 2865, eh, eh)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		aq = b7
		ar = b8
		as = a0
		at = eh
		goto c
	}
	b9 = nL
	goto dN
dO:
	m.StepsLeft = b - 1
	nO = Fn7555(m, b9)
	a = m.M
	b = m.StepsLeft
	hK = 1
	nP = m.G1
	if nP == hK {
		aq = b9
		ar = b8
		as = a0
		at = hK
		goto c
	}
	F = nO
	goto dP
dQ:
	m.StepsLeft = b - 1
	nR = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	a1 = nR
	goto dR
dS:
	hL = nS
	goto dT
dU:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(ag == 2) != 0 {
		goto eg
	}
	hM = a1
eh:
	aM = hM
	goto dV
eg:
	m.StepsLeft = b - 1
	nU = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		aq = F
		ar = a1
		as = a0
		at = 2
		goto c
	}
	hM = nU
	goto eh
dW:
	nX = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	ei = base.B2i32(nX != 1)
	goto dX
dY:
	m.StepsLeft = b - 1
	hN = Fn3534(m, aM)
	a = m.M
	b = m.StepsLeft
	hO = base.B2i32(hN == 0)
	if hN == 0 {
		a2 = aM
		ej = hO
		goto d3
	}
	ca = hO
	goto dZ
d0:
	m.StepsLeft = b - 1
	n0 = Fn7511(m, F)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		aq = F
		ar = aM
		as = ca
		at = 3
		goto c
	}
	cb = n0
	goto d1
d2:
	if cb == 0 {
		hQ = cb
		hR = ca
		goto ec
	}
	cc = F
	goto m
d4:
	m.StepsLeft = b - 1
	n4 = Fn3539(m, F)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		aq = F
		ar = a2
		as = ej
		at = 4
		goto c
	}
	a3 = n4
	goto d5
d6:
	n7 = base.B2i32(a2 == a3)
	if a2 == a3 {
		cc = F
		goto m
	}
	ek = n7
	goto d7
d8:
	m.StepsLeft = b - 1
	n9 = Fn7511(m, F)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		aq = F
		ar = ek
		as = a3
		at = 5
		goto c
	}
	el = n9
	goto d9
ea:
	hP = ob
	goto eb
ed:
	m.StepsLeft = b - 1
	od = Fn7628(m, F)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		aq = F
		ar = hQ
		as = hR
		at = 6
		goto c
	}
	hS = od
	goto ee
ef:
	hT = cc
	goto z
aJ:
	m.StepsLeft = b - 1
	or = Fn7605(m, d, cd)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		l = h
		n = i
		o = cd
		p = D
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 4
		goto a
	}
	en = or
	goto aK
aM:
	ov = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(j+ov)))
	eo = 0
	if base.B2i32(ah != eo)&base.B2i32(ah&3 == eo) == eo {
		goto ei
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ep != 0 {
		bi = h
		bj = i
		bk = ah
		bl = ep
		bm = B
		goto s
	}
	hY = ep
ej:
	eq = ah
	cf = hY
	goto aN
ei:
	switch ah {
	case 0:
		ce = 18731348
		goto n
	default:
	case 2:
		goto ek
	case 6:
		goto el
	}
	if ah&1 != 0 {
		goto em
	}
	hV = 18732892
en:
	ce = hV
n:
	hW = *(*int32)(unsafe.Add(a, uint32(ce)))
	hX = base.B2i32(hW == 0)
	if hW == 0 {
		hY = hX
		goto ej
	}
	bi = h
	bj = i
	bk = ah
	bl = hX
	bm = B
	goto s
el:
	ce = 18731344
	goto n
ek:
	ce = 18731340
	goto n
em:
	hV = 18731276
	goto en
aO:
	m.StepsLeft = b - 1
	ox = Fn7534(m, d, 16939423, 8)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		l = h
		n = i
		o = eq
		p = cf
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 5
		goto a
	}
	er = ox
	goto aP
aR:
	oB = *(*int32)(unsafe.Add(a, uint32(f)))
	h1 = *(*int32)(unsafe.Add(a, uint32(j+oB)))
	S = h1
	cg = base.B2i32(h1 == 0)
	goto aS
aT:
	if cg != 0 {
		ai = S
		aa = cg
		goto g
	}
	h2 = S & 3
	if h2 != 0 {
		ai = S
		aa = h2
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if h3 != 0 {
		ai = S
		aa = h3
		goto g
	}
	oD = *(*int32)(unsafe.Add(a, uint32(S)))
	au = oD&31 - 5
	goto aU
aV:
	switch au {
	case 0:
	default:
		ai = S
		aa = au
		goto g
	case 2:
		ci = S
		goto aZ
	}
	goto aW
aX:
	h4 = 0
	oG = m.G1
	if oG == 2 {
		goto eo
	}
	ch = S
	h6 = h4
ep:
	oN = m.G1
	if oN == 2 {
		goto eq
	}
	h7 = h4
er:
	oU = m.G1
	if oU == 0 {
		goto es
	}
	es = h6
et:
	oW = m.G1
	h8 = 0
	if base.B2i32(oW == h8)|base.B2i32(h7 == h8) != 0 {
		goto eu
	}
	h9 = ch
ev:
	oZ = m.G1
	if oZ == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	o9 = m.G1
	if o9 == 1 {
		l = h
		n = i
		o = S
		p = au
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 6
		goto a
	}
	et = ib
	goto aY
eo:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(h5)))
	oM = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	ch = oL
	h6 = oM
	goto ep
ex:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = 0
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ch
	*(*int32)(unsafe.Add(a, uint32(ia)+4)) = es
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 8
	ib = 0
	goto A
eq:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	h7 = oT
	goto er
es:
	oV = *(*int32)(unsafe.Add(a, _consts[74]))
	es = oV
	goto et
eu:
	m.StepsLeft = b - 1
	oX = Fn7526(m, es, ch)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto ex
	}
	h9 = oX
	goto ev
ew:
	ib = h9
	goto A
a0:
	eu = 0
	pc = m.G1
	if pc == 2 {
		goto ey
	}
	aN = ci
	ic = eu
	id = eu
ez:
	pk = m.G1
	if pk == 2 {
		goto eA
	}
	ie = eu
eB:
	pr = m.G1
	if pr == 0 {
		goto eC
	}
	ew = ic
	ex = id
eD:
	pu = m.G1
	ii = 0
	if base.B2i32(pu == ii)|base.B2i32(ie == ii) != 0 {
		goto eE
	}
	ik = aN
eF:
	px = m.G1
	if px == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pH = m.G1
	if pH == 1 {
		l = h
		n = i
		o = ci
		p = au
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 7
		goto a
	}
	im = il
	goto a1
ey:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 12
	pg = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = *(*int32)(unsafe.Add(a, uint32(ev)))
	pi = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	aN = ph
	ic = pj
	id = pi
	goto ez
eH:
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = ij
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC + 4
	pD = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aN
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = ew
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 12
	il = 0
	goto B
eA:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	ie = pq
	goto eB
eC:
	ps = *(*int32)(unsafe.Add(a, _consts[54]))
	ig = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ig&8192 != 0 {
		goto eI
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ih = pt
eJ:
	ew = ps
	ex = ih
	goto eD
eI:
	ih = int32(uint32(ig)>>15) & 127
	goto eJ
eE:
	ij = 0
	m.StepsLeft = b - 1
	pv = Fn3058(m, aN, ew, ij, ex)
	a = m.M
	b = m.StepsLeft
	pw = m.G1
	if pw == 1 {
		goto eH
	}
	ik = pv
	goto eF
eG:
	il = ik
	goto B
a2:
	ez = 0
	pJ = m.G1
	if pJ == 2 {
		goto eK
	}
	cj = ai
	ck = ez
	a4 = ez
eL:
	pR = m.G1
	if pR == 2 {
		goto eM
	}
	aj = ez
eN:
	pY = m.G1
	in = 0
	if base.B2i32(pY == in)|base.B2i32(aj == in) != 0 {
		goto eO
	}
	cl = cj
eP:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(aj == 1) != 0 {
		goto eQ
	}
	G = cl
eR:
	p4 = m.G1
	if p4 == 0 {
		goto eS
	}
	a5 = ck
eT:
	p6 = m.G1
	if a5 != 0 {
		goto eU
	}
	ip = 1
eV:
	if ip != 0 {
		goto eW
	}
	aO = a5
eX:
	qa = m.G1
	if qa == 0 {
		goto eY
	}
	eC = a4
eZ:
	qc = m.G1
	if qc|eC == 0 {
		goto e0
	}
	cm = eC
e1:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(aj == 3) != 0 {
		goto e2
	}
	cn = aO
e3:
	qg = m.G1
	if qg == 0 {
		goto e4
	}
	a6 = cn
	eD = cm
e5:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(aj == 4) != 0 {
		goto e6
	}
	a7 = eD
e7:
	qk = m.G1
	if qk == 0 {
		goto e8
	}
	eE = a6
e9:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(aj == 5) != 0 {
		goto fa
	}
	eF = eE
fb:
	qp = m.G1
	if eF != 0 {
		goto fc
	}
	it = 1
fd:
	if it == 0 {
		co = G
		goto o
	}
	iu = eF
	iv = a7
fe:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(aj == 6) != 0 {
		goto ff
	}
	iw = G
fg:
	co = iw
o:
	qt = m.G1
	if qt == 0 {
		goto fh
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	qD = m.G1
	if qD == 1 {
		l = h
		n = i
		o = ai
		p = aa
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 8
		goto a
	}
	cp = ix
	goto a3
eK:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 12
	pN = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(pN)))
	pO = *(*int32)(unsafe.Add(a, uint32(eA)))
	pP = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	cj = pO
	ck = pQ
	a4 = pP
	goto eL
d:
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = ay
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 4
	qz = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = av
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = ax
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 12
	ix = 0
	goto C
eM:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 4
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	aj = pX
	goto eN
eO:
	eB = 0
	m.StepsLeft = b - 1
	pZ = Fn8681(m, cj, 2865, eB, eB)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		av = cj
		aw = ck
		ax = a4
		ay = eB
		goto d
	}
	cl = pZ
	goto eP
eQ:
	m.StepsLeft = b - 1
	p2 = Fn7555(m, cl)
	a = m.M
	b = m.StepsLeft
	io = 1
	p3 = m.G1
	if p3 == io {
		av = cl
		aw = ck
		ax = a4
		ay = io
		goto d
	}
	G = p2
	goto eR
eS:
	m.StepsLeft = b - 1
	p5 = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	a5 = p5
	goto eT
eU:
	ip = p6
	goto eV
eW:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(aj == 2) != 0 {
		goto fi
	}
	iq = a5
fj:
	aO = iq
	goto eX
fi:
	m.StepsLeft = b - 1
	p8 = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		av = G
		aw = a5
		ax = a4
		ay = 2
		goto d
	}
	iq = p8
	goto fj
eY:
	qb = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	eC = base.B2i32(qb != 1)
	goto eZ
e0:
	m.StepsLeft = b - 1
	ir = Fn3534(m, aO)
	a = m.M
	b = m.StepsLeft
	is = base.B2i32(ir == 0)
	if ir == 0 {
		a6 = aO
		eD = is
		goto e5
	}
	cm = is
	goto e1
e2:
	m.StepsLeft = b - 1
	qe = Fn7511(m, G)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		av = G
		aw = aO
		ax = cm
		ay = 3
		goto d
	}
	cn = qe
	goto e3
e4:
	if cn == 0 {
		iu = cn
		iv = cm
		goto fe
	}
	co = G
	goto o
e6:
	m.StepsLeft = b - 1
	qi = Fn3539(m, G)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		av = G
		aw = a6
		ax = eD
		ay = 4
		goto d
	}
	a7 = qi
	goto e7
e8:
	ql = base.B2i32(a6 == a7)
	if a6 == a7 {
		co = G
		goto o
	}
	eE = ql
	goto e9
fa:
	m.StepsLeft = b - 1
	qn = Fn7511(m, G)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		av = G
		aw = eE
		ax = a7
		ay = 5
		goto d
	}
	eF = qn
	goto fb
fc:
	it = qp
	goto fd
ff:
	m.StepsLeft = b - 1
	qr = Fn7628(m, G)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		av = G
		aw = iu
		ax = iv
		ay = 6
		goto d
	}
	iw = qr
	goto fg
fh:
	ix = co
	goto C
a4:
	m.StepsLeft = b - 1
	qF = Fn7605(m, d, cp)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		l = h
		n = i
		o = cp
		p = aa
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 9
		goto a
	}
	eH = qF
	goto a5
a7:
	qJ = *(*int32)(unsafe.Add(a, uint32(f)))
	qK = *(*int32)(unsafe.Add(a, uint32(j+qJ)))
	cq = qK
	goto a8
a9:
	m.StepsLeft = b - 1
	qM = Fn4080(m, cq)
	a = m.M
	b = m.StepsLeft
	qN = m.G1
	if qN == 1 {
		l = h
		n = i
		o = cq
		p = eI
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 10
		goto a
	}
	P = qM
	goto ba
bb:
	cr = eI
	goto bc
bd:
	if cr != 0 {
		ak = P
		ab = cr
		goto h
	}
	iz = P & 3
	if iz != 0 {
		ak = P
		ab = iz
		goto h
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if iA != 0 {
		ak = P
		ab = iA
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(P)))
	az = qQ&31 - 5
	goto be
bf:
	switch az {
	case 0:
	default:
		ak = P
		ab = az
		goto h
	case 2:
		ct = P
		goto bj
	}
	goto bg
bh:
	iB = 0
	qT = m.G1
	if qT == 2 {
		goto fk
	}
	cs = P
	iD = iB
fl:
	q0 = m.G1
	if q0 == 2 {
		goto fm
	}
	iE = iB
fn:
	q7 = m.G1
	if q7 == 0 {
		goto fo
	}
	eJ = iD
fp:
	q9 = m.G1
	iF = 0
	if base.B2i32(q9 == iF)|base.B2i32(iE == iF) != 0 {
		goto fq
	}
	iG = cs
fr:
	rc = m.G1
	if rc == 0 {
		goto fs
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	rm = m.G1
	if rm == 1 {
		l = h
		n = i
		o = P
		p = az
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 11
		goto a
	}
	eK = iI
	goto bi
fk:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 8
	qX = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(iC)))
	qZ = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	cs = qY
	iD = qZ
	goto fl
ft:
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(re))) = 0
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh + 4
	ri = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = cs
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = eJ
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + 8
	iI = 0
	goto D
fm:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	iE = q6
	goto fn
fo:
	q8 = *(*int32)(unsafe.Add(a, _consts[74]))
	eJ = q8
	goto fp
fq:
	m.StepsLeft = b - 1
	ra = Fn7526(m, eJ, cs)
	a = m.M
	b = m.StepsLeft
	rb = m.G1
	if rb == 1 {
		goto ft
	}
	iG = ra
	goto fr
fs:
	iI = iG
	goto D
bk:
	eL = 0
	rp = m.G1
	if rp == 2 {
		goto fu
	}
	aP = ct
	iJ = eL
	iK = eL
fv:
	rx = m.G1
	if rx == 2 {
		goto fw
	}
	iL = eL
fx:
	rE = m.G1
	if rE == 0 {
		goto fy
	}
	eN = iJ
	eO = iK
fz:
	rH = m.G1
	iO = 0
	if base.B2i32(rH == iO)|base.B2i32(iL == iO) != 0 {
		goto fA
	}
	iQ = aP
fB:
	rK = m.G1
	if rK == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	rU = m.G1
	if rU == 1 {
		l = h
		n = i
		o = ct
		p = az
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 12
		goto a
	}
	iS = iR
	goto bl
fu:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 12
	rt = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(rt)))
	ru = *(*int32)(unsafe.Add(a, uint32(eM)))
	rv = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	aP = ru
	iJ = rw
	iK = rv
	goto fv
fD:
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = iP
	rN = m.G2
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rN))) = rP + 4
	rQ = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aP
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = eN
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 12
	iR = 0
	goto E
fw:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	iL = rD
	goto fx
fy:
	rF = *(*int32)(unsafe.Add(a, _consts[54]))
	iM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if iM&8192 != 0 {
		goto fE
	}
	rG = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	iN = rG
fF:
	eN = rF
	eO = iN
	goto fz
fE:
	iN = int32(uint32(iM)>>15) & 127
	goto fF
fA:
	iP = 0
	m.StepsLeft = b - 1
	rI = Fn3058(m, aP, eN, iP, eO)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		goto fD
	}
	iQ = rI
	goto fB
fC:
	iR = iQ
	goto E
bm:
	eQ = 0
	rW = m.G1
	if rW == 2 {
		goto fG
	}
	cu = ak
	cv = eQ
	a8 = eQ
fH:
	r4 = m.G1
	if r4 == 2 {
		goto fI
	}
	al = eQ
fJ:
	sb = m.G1
	iT = 0
	if base.B2i32(sb == iT)|base.B2i32(al == iT) != 0 {
		goto fK
	}
	cw = cu
fL:
	se = m.G1
	if base.B2i32(se == 0)|base.B2i32(al == 1) != 0 {
		goto fM
	}
	H = cw
fN:
	sh = m.G1
	if sh == 0 {
		goto fO
	}
	a9 = cv
fP:
	sj = m.G1
	if a9 != 0 {
		goto fQ
	}
	iV = 1
fR:
	if iV != 0 {
		goto fS
	}
	aQ = a9
fT:
	sn = m.G1
	if sn == 0 {
		goto fU
	}
	eT = a8
fV:
	sp = m.G1
	if sp|eT == 0 {
		goto fW
	}
	cx = eT
fX:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(al == 3) != 0 {
		goto fY
	}
	cy = aQ
fZ:
	st = m.G1
	if st == 0 {
		goto f0
	}
	ba = cy
	eU = cx
f1:
	su = m.G1
	if base.B2i32(su == 0)|base.B2i32(al == 4) != 0 {
		goto f2
	}
	bb = eU
f3:
	sx = m.G1
	if sx == 0 {
		goto f4
	}
	eV = ba
f5:
	sz = m.G1
	if base.B2i32(sz == 0)|base.B2i32(al == 5) != 0 {
		goto f6
	}
	eW = eV
f7:
	sC = m.G1
	if eW != 0 {
		goto f8
	}
	iZ = 1
f9:
	if iZ == 0 {
		cz = H
		goto p
	}
	i0 = eW
	i1 = bb
ga:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(al == 6) != 0 {
		goto gb
	}
	i2 = H
gc:
	cz = i2
p:
	sG = m.G1
	if sG == 0 {
		goto gd
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	sQ = m.G1
	if sQ == 1 {
		l = h
		n = i
		o = ak
		p = ab
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 13
		goto a
	}
	cA = i3
	goto bn
fG:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 12
	r0 = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	r2 = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	cu = r1
	cv = r3
	a8 = r2
	goto fH
e:
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = aD
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + 4
	sM = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = aA
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = aC
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP + 12
	i3 = 0
	goto F
fI:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	al = sa
	goto fJ
fK:
	eS = 0
	m.StepsLeft = b - 1
	sc = Fn8681(m, cu, 2865, eS, eS)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		aA = cu
		aB = cv
		aC = a8
		aD = eS
		goto e
	}
	cw = sc
	goto fL
fM:
	m.StepsLeft = b - 1
	sf = Fn7555(m, cw)
	a = m.M
	b = m.StepsLeft
	iU = 1
	sg = m.G1
	if sg == iU {
		aA = cw
		aB = cv
		aC = a8
		aD = iU
		goto e
	}
	H = sf
	goto fN
fO:
	m.StepsLeft = b - 1
	si = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	a9 = si
	goto fP
fQ:
	iV = sj
	goto fR
fS:
	sk = m.G1
	if base.B2i32(sk == 0)|base.B2i32(al == 2) != 0 {
		goto ge
	}
	iW = a9
gf:
	aQ = iW
	goto fT
ge:
	m.StepsLeft = b - 1
	sl = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	sm = m.G1
	if sm == 1 {
		aA = H
		aB = a9
		aC = a8
		aD = 2
		goto e
	}
	iW = sl
	goto gf
fU:
	so = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	eT = base.B2i32(so != 1)
	goto fV
fW:
	m.StepsLeft = b - 1
	iX = Fn3534(m, aQ)
	a = m.M
	b = m.StepsLeft
	iY = base.B2i32(iX == 0)
	if iX == 0 {
		ba = aQ
		eU = iY
		goto f1
	}
	cx = iY
	goto fX
fY:
	m.StepsLeft = b - 1
	sr = Fn7511(m, H)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == 1 {
		aA = H
		aB = aQ
		aC = cx
		aD = 3
		goto e
	}
	cy = sr
	goto fZ
f0:
	if cy == 0 {
		i0 = cy
		i1 = cx
		goto ga
	}
	cz = H
	goto p
f2:
	m.StepsLeft = b - 1
	sv = Fn3539(m, H)
	a = m.M
	b = m.StepsLeft
	sw = m.G1
	if sw == 1 {
		aA = H
		aB = ba
		aC = eU
		aD = 4
		goto e
	}
	bb = sv
	goto f3
f4:
	sy = base.B2i32(ba == bb)
	if ba == bb {
		cz = H
		goto p
	}
	eV = sy
	goto f5
f6:
	m.StepsLeft = b - 1
	sA = Fn7511(m, H)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		aA = H
		aB = eV
		aC = bb
		aD = 5
		goto e
	}
	eW = sA
	goto f7
f8:
	iZ = sC
	goto f9
gb:
	m.StepsLeft = b - 1
	sE = Fn7628(m, H)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		aA = H
		aB = i0
		aC = i1
		aD = 6
		goto e
	}
	i2 = sE
	goto gc
gd:
	i3 = cz
	goto F
bo:
	m.StepsLeft = b - 1
	sS = Fn7605(m, d, cA)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		l = h
		n = i
		o = cA
		p = ab
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 14
		goto a
	}
	eY = sS
	goto bp
br:
	sW = *(*int32)(unsafe.Add(a, uint32(f)))
	sX = *(*int32)(unsafe.Add(a, uint32(j+sW)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sX >> 1
	cC = c - -64
	goto bs
bt:
	i5 = 0
	sZ = m.G1
	if sZ == 2 {
		goto gg
	}
	eZ = d
	e0 = 16939695
	bc = cC
	i6 = i5
gh:
	s8 = m.G1
	if s8 == 2 {
		goto gi
	}
	i7 = i5
gj:
	tf = m.G1
	if tf == 0 {
		goto gk
	}
	e2 = i6
gl:
	th = m.G1
	i8 = 0
	if base.B2i32(th == i8)|base.B2i32(i7 == i8) != 0 {
		goto gm
	}
	i9 = bc
gn:
	tk = m.G1
	if tk == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tu = m.G1
	if tu == 1 {
		l = h
		n = i
		o = cC
		p = cB
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 15
		goto a
	}
	e3 = ja
	goto bu
gg:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 16
	s3 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(s3)))
	s4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	s5 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	s7 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	eZ = s4
	e0 = s5
	bc = s6
	i6 = s7
	goto gh
gq:
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tm))) = 0
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp + 4
	tq = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = eZ
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = e2
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt + 16
	ja = 0
	goto G
gi:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	i7 = te
	goto gj
gk:
	tg = m.G0
	e1 = tg - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = bc
	e2 = e1
	goto gl
gm:
	m.StepsLeft = b - 1
	ti = Fn7409(m, eZ, e0, bc)
	a = m.M
	b = m.StepsLeft
	tj = m.G1
	if tj == 1 {
		goto gq
	}
	i9 = ti
	goto gn
gp:
	m.G0 = e2 + 16
	ja = i9
	goto G
bw:
	tx = *(*int32)(unsafe.Add(a, uint32(f)))
	ty = *(*int32)(unsafe.Add(a, uint32(j+tx)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ty >> 1
	cG = c + 80
	goto bx
by:
	jc = 0
	tA = m.G1
	if tA == 2 {
		goto gr
	}
	e4 = d
	e5 = 16939704
	bd = cG
	jd = jc
gs:
	tJ = m.G1
	if tJ == 2 {
		goto gt
	}
	je = jc
gu:
	tQ = m.G1
	if tQ == 0 {
		goto gv
	}
	e7 = jd
gw:
	tS = m.G1
	jf = 0
	if base.B2i32(tS == jf)|base.B2i32(je == jf) != 0 {
		goto gx
	}
	jg = bd
gy:
	tV = m.G1
	if tV == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	t5 = m.G1
	if t5 == 1 {
		l = h
		n = i
		o = cG
		p = cF
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 16
		goto a
	}
	e8 = jh
	goto bz
gr:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 16
	tE = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(tE)))
	tF = *(*int32)(unsafe.Add(a, uint32(cH)))
	tG = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	e4 = tF
	e5 = tG
	bd = tH
	jd = tI
	goto gs
gA:
	tW = m.G2
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = 0
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 + 4
	t1 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = e4
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = e7
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 16
	jh = 0
	goto H
gt:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	je = tP
	goto gu
gv:
	tR = m.G0
	e6 = tR - 16
	m.G0 = e6
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = bd
	e7 = e6
	goto gw
gx:
	m.StepsLeft = b - 1
	tT = Fn7409(m, e4, e5, bd)
	a = m.M
	b = m.StepsLeft
	tU = m.G1
	if tU == 1 {
		goto gA
	}
	jg = tT
	goto gy
gz:
	m.G0 = e7 + 16
	jh = jg
	goto H
bB:
	t8 = *(*int32)(unsafe.Add(a, uint32(f)))
	t9 = *(*int32)(unsafe.Add(a, uint32(j+t8)))
	T = t9
	goto bC
bD:
	m.StepsLeft = b - 1
	ub = Fn7534(m, d, 16943705, 10)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		l = h
		n = i
		o = T
		p = e9
		q = c
		r = d
		s = j
		t = C
		u = f
		v = B
		w = e
		x = A
		y = k
		z = 17
		goto a
	}
	jj = ub
	goto bE
bF:
	am = jj
	goto bG
bH:
	if am == 0 {
		goto gB
	}
	uf = base.B2i32(uint32(T) < 131072)
	if uint32(T) < 131072 {
		fo = am
		fp = uf
		goto bN
	}
	cJ = int32(uint32(T) >> 17)
gC:
	cK = 0
	ug = m.G0
	fb = ug - 16
	if 174 < uint32(cJ) {
		goto gD
	}
	be = cJ
gE:
	if be == 0 {
		ff = cK
		goto I
	}
	uh = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(uh) <= uint32(be) {
		ff = cK
		goto I
	}
	fc = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = fc
	jk = fc + 20
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(fc+16))))
	if ui&1 == 0 {
		goto gF
	}
	fd = jk
gG:
	jl = int32(uint32(be) >> 9)
	uk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if uint32(uk) <= uint32(jl) {
		cL = cK
		goto J
	}
	ul = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(ul+jl<<2)))
	if fe == 0 {
		cL = cK
		goto J
	}
	jm = fe + 20
	um = int32(*(*uint8)(unsafe.Add(a, uint32(fe+16))))
	if um&1 != 0 {
		goto gH
	}
	un = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = un
gI:
	cL = jn + be&511<<3 + 8
J:
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = fb + 12
	if cL == 0 {
		goto gJ
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	ff = uo
I:
	jo = ff
gK:
	cM = jo
	goto bI
gB:
	fa = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fa != 0 {
		cJ = fa
		goto gC
	}
	fG = h
	fH = i
	c8 = T
	fI = am
	fJ = fa
	goto r
gD:
	be = int32(uint32(cJ) >> 4)
	goto gE
gF:
	uj = *(*int32)(unsafe.Add(a, uint32(jk)))
	fd = uj
	goto gG
gH:
	jn = jm
	goto gI
gJ:
	jo = 0
	goto gK
bJ:
	fg = 0
	uq = m.G1
	if uq == 2 {
		goto gL
	}
	fi = d
	ac = cM
	jp = fg
gM:
	uy = m.G1
	if uy == 2 {
		goto gN
	}
	fj = fg
gO:
	uF = m.G1
	if uF == 0 {
		goto gP
	}
	jq = fg
	cN = jp
gQ:
	uH = m.G1
	if uH == 0 {
		goto gR
	}
gS:
	uJ = m.G1
	jr = 0
	if base.B2i32(uJ == jr)|base.B2i32(fj == jr) != 0 {
		goto gT
	}
	fl = ac
gU:
	uM = m.G1
	if uM == 0 {
		goto gV
	}
gW:
	cO = fl
gX:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(fj == 1) != 0 {
		goto gY
	}
	jt = cO
gZ:
	uQ = m.G1
	if uQ == 0 {
		goto g0
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	u0 = m.G1
	if u0 == 1 {
		l = h
		n = i
		o = T
		p = am
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cM
		w = e
		x = A
		y = k
		z = 18
		goto a
	}
	fn = jw
	goto bK
gL:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 12
	uu = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(uu)))
	uv = *(*int32)(unsafe.Add(a, uint32(fh)))
	uw = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	fi = uv
	ac = uw
	jp = ux
	goto gM
L:
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uS))) = jv
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV + 4
	uW = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fi
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = ju
	*(*int32)(unsafe.Add(a, uint32(fm)+8)) = cN
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ + 12
	jw = 0
	goto K
gN:
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB - 4
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	fj = uE
	goto gO
gP:
	uG = m.G0
	fk = uG - 16
	m.G0 = fk
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = ac
	jq = base.B2i32(ac == 0)
	cN = fk
	goto gQ
gR:
	if jq != 0 {
		goto M
	}
	if ac&3 != 0 {
		goto M
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uI&31 == 5 {
		cO = ac
		goto gX
	}
M:
	goto gS
gT:
	m.StepsLeft = b - 1
	uK = Fn6063(m, ac, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	uL = m.G1
	if uL == 1 {
		ju = ac
		jv = 0
		goto L
	}
	fl = uK
	goto gU
gV:
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fl
	goto gW
gY:
	m.StepsLeft = b - 1
	uO = Fn7602(m, fi, cO)
	a = m.M
	b = m.StepsLeft
	js = 1
	uP = m.G1
	if uP == js {
		ju = cO
		jv = js
		goto L
	}
	jt = uO
	goto gZ
g0:
	m.G0 = cN + 16
	jw = jt
	goto K
bL:
	jx = base.B2i32(am == 0)
	if am == 0 {
		fG = h
		fH = i
		c8 = T
		fI = jx
		fJ = fn
		goto r
	}
	jy = jx
	goto bM
bQ:
	m.StepsLeft = b - 1
	u4 = Fn7534(m, d, 16939525, 4)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		l = h
		n = i
		o = fq
		p = cP
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cQ
		w = e
		x = A
		y = k
		z = 19
		goto a
	}
	fr = u4
	goto bR
bT:
	u8 = *(*int32)(unsafe.Add(a, uint32(f)))
	u9 = *(*int32)(unsafe.Add(a, uint32(j+u8)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = u9
	cT = c + 112
	goto bU
bV:
	jA = 0
	vb = m.G1
	if vb == 2 {
		goto g1
	}
	fs = d
	ft = 16939363
	bf = cT
	jB = jA
g2:
	vk = m.G1
	if vk == 2 {
		goto g3
	}
	jC = jA
g4:
	vr = m.G1
	if vr == 0 {
		goto g5
	}
	fv = jB
g6:
	vt = m.G1
	jD = 0
	if base.B2i32(vt == jD)|base.B2i32(jC == jD) != 0 {
		goto g7
	}
	jE = bf
g8:
	vw = m.G1
	if vw == 0 {
		goto g9
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	vG = m.G1
	if vG == 1 {
		l = h
		n = i
		o = cT
		p = cR
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cS
		w = e
		x = A
		y = k
		z = 20
		goto a
	}
	fw = jF
	goto bW
g1:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 16
	vf = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(cU)))
	vh = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fs = vg
	ft = vh
	bf = vi
	jB = vj
	goto g2
ha:
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = 0
	vz = m.G2
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = vB + 4
	vC = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fs
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = fv
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 16
	jF = 0
	goto N
g3:
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn - 4
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	jC = vq
	goto g4
g5:
	vs = m.G0
	fu = vs - 16
	m.G0 = fu
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = bf
	fv = fu
	goto g6
g7:
	m.StepsLeft = b - 1
	vu = Fn7409(m, fs, ft, bf)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		goto ha
	}
	jE = vu
	goto g8
g9:
	m.G0 = fv + 16
	jF = jE
	goto N
bY:
	m.StepsLeft = b - 1
	vJ = Fn7534(m, d, 16939845, 12)
	a = m.M
	b = m.StepsLeft
	vK = m.G1
	if vK == 1 {
		l = h
		n = i
		o = fx
		p = cW
		q = c
		r = d
		s = j
		t = C
		u = f
		v = cX
		w = e
		x = A
		y = k
		z = 21
		goto a
	}
	fy = vJ
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_extend8_s(cY)
	vN = *(*int32)(unsafe.Add(a, _consts[77]))
	cZ = vN
	c0 = c + 32
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3962(m, cZ, 16908587, c0)
	a = m.M
	b = m.StepsLeft
	vP = m.G1
	if vP == 1 {
		l = cZ
		n = c0
		o = cY
		p = fz
		q = c
		r = d
		s = j
		t = C
		u = f
		v = fA
		w = e
		x = A
		y = k
		z = 22
		goto a
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	vS = *(*int32)(unsafe.Add(a, uint32(f)))
	vT = *(*int32)(unsafe.Add(a, uint32(j+vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = vU
	c5 = c + 48
	goto b8
b9:
	jH = 0
	vW = m.G1
	if vW == 2 {
		goto hb
	}
	fB = d
	fC = 16939655
	bg = c5
	jI = jH
hc:
	v5 = m.G1
	if v5 == 2 {
		goto hd
	}
	jJ = jH
he:
	wc = m.G1
	if wc == 0 {
		goto hf
	}
	fE = jI
hg:
	we = m.G1
	jK = 0
	if base.B2i32(we == jK)|base.B2i32(jJ == jK) != 0 {
		goto hh
	}
	jL = bg
hi:
	wh = m.G1
	if wh == 0 {
		goto hj
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wr = m.G1
	if wr == 1 {
		l = c1
		n = c2
		o = c5
		p = c3
		q = c
		r = d
		s = j
		t = C
		u = f
		v = c4
		w = e
		x = A
		y = k
		z = 23
		goto a
	}
	fF = jM
	goto ca
hb:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 16
	v0 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	v2 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	v4 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	fB = v1
	fC = v2
	bg = v3
	jI = v4
	goto hc
hk:
	wi = m.G2
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = 0
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm + 4
	wn = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fB
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = fE
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq + 16
	jM = 0
	goto O
hd:
	v6 = m.G2
	v7 = m.G2
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = v8 - 4
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	jJ = wb
	goto he
hf:
	wd = m.G0
	fD = wd - 16
	m.G0 = fD
	*(*int32)(unsafe.Add(a, uint32(fD)+12)) = bg
	fE = fD
	goto hg
hh:
	m.StepsLeft = b - 1
	wf = Fn7409(m, fB, fC, bg)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		goto hk
	}
	jL = wf
	goto hi
hj:
	m.G0 = fE + 16
	jM = jL
	goto O
cb:
	jN = c8
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fK
	dd = c + 96
	goto ce
cf:
	jO = 0
	wx = m.G1
	if wx == 2 {
		goto hl
	}
	fL = d
	fM = 16939813
	bh = dd
	jP = jO
hm:
	wG = m.G1
	if wG == 2 {
		goto hn
	}
	jQ = jO
ho:
	wN = m.G1
	if wN == 0 {
		goto hp
	}
	fO = jP
hq:
	wP = m.G1
	jR = 0
	if base.B2i32(wP == jR)|base.B2i32(jQ == jR) != 0 {
		goto hr
	}
	jS = bh
hs:
	wS = m.G1
	if wS == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	w2 = m.G1
	if w2 == 1 {
		l = c9
		n = da
		o = dd
		p = db
		q = c
		r = d
		s = j
		t = C
		u = f
		v = dc
		w = e
		x = A
		y = k
		z = 24
		goto a
	}
	fP = jT
	goto cg
hl:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 16
	wB = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(de)))
	wD = *(*int32)(unsafe.Add(a, uint32(de)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(de)+8))
	wF = *(*int32)(unsafe.Add(a, uint32(de)+12))
	fL = wC
	fM = wD
	bh = wE
	jP = wF
	goto hm
hu:
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = 0
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 4
	wY = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fL
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = fO
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + 16
	jT = 0
	goto P
hn:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 4
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	jQ = wM
	goto ho
hp:
	wO = m.G0
	fN = wO - 16
	m.G0 = fN
	*(*int32)(unsafe.Add(a, uint32(fN)+12)) = bh
	fO = fN
	goto hq
hr:
	m.StepsLeft = b - 1
	wQ = Fn7409(m, fL, fM, bh)
	a = m.M
	b = m.StepsLeft
	wR = m.G1
	if wR == 1 {
		goto hu
	}
	jS = wQ
	goto hs
ht:
	m.G0 = fO + 16
	jT = jS
	goto P
ch:
	fQ = 0
	w5 = m.G1
	if w5 == 2 {
		goto hv
	}
	dg = bk
	dh = fQ
	bn = fQ
hw:
	xd = m.G1
	if xd == 2 {
		goto hx
	}
	an = fQ
hy:
	xk = m.G1
	jU = 0
	if base.B2i32(xk == jU)|base.B2i32(an == jU) != 0 {
		goto hz
	}
	di = dg
hA:
	xn = m.G1
	if base.B2i32(xn == 0)|base.B2i32(an == 1) != 0 {
		goto hB
	}
	I = di
hC:
	xq = m.G1
	if xq == 0 {
		goto hD
	}
	bo = dh
hE:
	xs = m.G1
	if bo != 0 {
		goto hF
	}
	jW = 1
hG:
	if jW != 0 {
		goto hH
	}
	aR = bo
hI:
	xw = m.G1
	if xw == 0 {
		goto hJ
	}
	fT = bn
hK:
	xy = m.G1
	if xy|fT == 0 {
		goto hL
	}
	dj = fT
hM:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(an == 3) != 0 {
		goto hN
	}
	dk = aR
hO:
	xC = m.G1
	if xC == 0 {
		goto hP
	}
	bp = dk
	fU = dj
hQ:
	xD = m.G1
	if base.B2i32(xD == 0)|base.B2i32(an == 4) != 0 {
		goto hR
	}
	bq = fU
hS:
	xG = m.G1
	if xG == 0 {
		goto hT
	}
	fV = bp
hU:
	xI = m.G1
	if base.B2i32(xI == 0)|base.B2i32(an == 5) != 0 {
		goto hV
	}
	fW = fV
hW:
	xL = m.G1
	if fW != 0 {
		goto hX
	}
	j0 = 1
hY:
	if j0 == 0 {
		dl = I
		goto q
	}
	j1 = fW
	j2 = bq
hZ:
	xM = m.G1
	if base.B2i32(xM == 0)|base.B2i32(an == 6) != 0 {
		goto h0
	}
	j3 = I
h1:
	dl = j3
q:
	xP = m.G1
	if xP == 0 {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xZ = m.G1
	if xZ == 1 {
		l = bi
		n = bj
		o = bk
		p = bl
		q = c
		r = d
		s = j
		t = C
		u = f
		v = bm
		w = e
		x = A
		y = k
		z = 25
		goto a
	}
	dm = j4
	goto ci
hv:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 12
	w9 = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(fR)))
	xb = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	xc = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	dg = xa
	dh = xc
	bn = xb
	goto hw
f:
	xQ = m.G2
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = aH
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 4
	xV = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(xV)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aE
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = aG
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY + 12
	j4 = 0
	goto Q
hx:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	an = xj
	goto hy
hz:
	fS = 0
	m.StepsLeft = b - 1
	xl = Fn8681(m, dg, 2865, fS, fS)
	a = m.M
	b = m.StepsLeft
	xm = m.G1
	if xm == 1 {
		aE = dg
		aF = dh
		aG = bn
		aH = fS
		goto f
	}
	di = xl
	goto hA
hB:
	m.StepsLeft = b - 1
	xo = Fn7555(m, di)
	a = m.M
	b = m.StepsLeft
	jV = 1
	xp = m.G1
	if xp == jV {
		aE = di
		aF = dh
		aG = bn
		aH = jV
		goto f
	}
	I = xo
	goto hC
hD:
	m.StepsLeft = b - 1
	xr = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	bo = xr
	goto hE
hF:
	jW = xs
	goto hG
hH:
	xt = m.G1
	if base.B2i32(xt == 0)|base.B2i32(an == 2) != 0 {
		goto h3
	}
	jX = bo
h4:
	aR = jX
	goto hI
h3:
	m.StepsLeft = b - 1
	xu = Fn3586(m)
	a = m.M
	b = m.StepsLeft
	xv = m.G1
	if xv == 1 {
		aE = I
		aF = bo
		aG = bn
		aH = 2
		goto f
	}
	jX = xu
	goto h4
hJ:
	xx = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	fT = base.B2i32(xx != 1)
	goto hK
hL:
	m.StepsLeft = b - 1
	jY = Fn3534(m, aR)
	a = m.M
	b = m.StepsLeft
	jZ = base.B2i32(jY == 0)
	if jY == 0 {
		bp = aR
		fU = jZ
		goto hQ
	}
	dj = jZ
	goto hM
hN:
	m.StepsLeft = b - 1
	xA = Fn7511(m, I)
	a = m.M
	b = m.StepsLeft
	xB = m.G1
	if xB == 1 {
		aE = I
		aF = aR
		aG = dj
		aH = 3
		goto f
	}
	dk = xA
	goto hO
hP:
	if dk == 0 {
		j1 = dk
		j2 = dj
		goto hZ
	}
	dl = I
	goto q
hR:
	m.StepsLeft = b - 1
	xE = Fn3539(m, I)
	a = m.M
	b = m.StepsLeft
	xF = m.G1
	if xF == 1 {
		aE = I
		aF = bp
		aG = fU
		aH = 4
		goto f
	}
	bq = xE
	goto hS
hT:
	xH = base.B2i32(bp == bq)
	if bp == bq {
		dl = I
		goto q
	}
	fV = xH
	goto hU
hV:
	m.StepsLeft = b - 1
	xJ = Fn7511(m, I)
	a = m.M
	b = m.StepsLeft
	xK = m.G1
	if xK == 1 {
		aE = I
		aF = fV
		aG = bq
		aH = 5
		goto f
	}
	fW = xJ
	goto hW
hX:
	j0 = xL
	goto hY
h0:
	m.StepsLeft = b - 1
	xN = Fn7628(m, I)
	a = m.M
	b = m.StepsLeft
	xO = m.G1
	if xO == 1 {
		aE = I
		aF = j1
		aG = j2
		aH = 6
		goto f
	}
	j3 = xN
	goto h1
h2:
	j4 = dl
	goto Q
cj:
	m.StepsLeft = b - 1
	x1 = Fn7605(m, d, dm)
	a = m.M
	b = m.StepsLeft
	x2 = m.G1
	if x2 == 1 {
		l = bi
		n = bj
		o = dm
		p = bl
		q = c
		r = d
		s = j
		t = C
		u = f
		v = bm
		w = e
		x = A
		y = k
		z = 26
		goto a
	}
	j5 = x1
	goto ck
cl:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dn = j6
	br = base.B2i32(j6 == 0)
	goto cm
cn:
	j7 = x4
	goto co
cp:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(g == 27) != 0 {
		goto h5
	}
	j8 = br
h6:
	fY = j8
	goto cq
h5:
	m.StepsLeft = b - 1
	x6 = Fn7534(m, d, 16992332, 2)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		l = J
		n = K
		o = dn
		p = br
		q = c
		r = d
		s = j
		t = C
		u = f
		v = L
		w = e
		x = A
		y = k
		z = 27
		goto a
	}
	j8 = x6
	goto h6
cr:
	h = J
	i = K
	E = dn
	hH = fY
	j = j + 4
	C = C + 1
	B = L
	goto aC
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = d
	dp = c + 204
	goto ct
cu:
	dq = 0
	yb = m.G1
	if yb == 2 {
		goto h7
	}
	bs = dp
	j9 = dq
	ka = dq
h8:
	yj = m.G1
	if yj == 2 {
		goto h9
	}
	bt = dq
ia:
	yq = m.G1
	if yq == 0 {
		goto ib
	}
	aJ = j9
	kd = dq
	bu = ka
ic:
	ys = m.G1
	if ys == 0 {
		goto id
	}
ie:
	yu = m.G1
	ke = 0
	if base.B2i32(yu == ke)|base.B2i32(bt == ke) != 0 {
		goto ig
	}
	f1 = aJ
ih:
	yx = m.G1
	if yx == 0 {
		goto ii
	}
ij:
	dr = f1
ik:
	yy = m.G1
	if yy != 0 {
		goto il
	}
	bv = bu + 12
im:
	yz = m.G1
	if base.B2i32(yz == 0)|base.B2i32(bt == 1) != 0 {
		goto in
	}
	ds = dr
io:
	yC = m.G1
	if yC == 0 {
		goto ip
	}
	dt = ds
iq:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(bt == 2) != 0 {
		goto ir
	}
is:
	yG = m.G1
	if yG == 0 {
		goto it
	}
	f2 = dt
iu:
	yH = m.G1
	if yH == 0 {
		goto iv
	}
	f3 = f2
iw:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(bt == 3) != 0 {
		goto ix
	}
iy:
	yK = m.G1
	if yK == 0 {
		goto iz
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	yU = m.G1
	if yU == 1 {
		l = aI
		n = aS
		o = dp
		p = aT
		q = c
		r = d
		s = aU
		t = do
		u = f
		v = aV
		w = e
		x = A
		y = k
		z = 28
		goto a
	}
	bw = kh
	goto cv
h7:
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye - 12
	yf = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(yf)))
	yg = *(*int32)(unsafe.Add(a, uint32(f0)))
	yh = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	bs = yg
	j9 = yh
	ka = yi
	goto h8
j:
	yL = m.G2
	yM = *(*int32)(unsafe.Add(a, uint32(yL)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = dw
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 4
	yQ = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = du
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(f4)+8)) = bu
	yR = m.G2
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yR))) = yT + 12
	kh = 0
	goto R
h9:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 4
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	bt = yp
	goto ia
ib:
	yr = m.G0
	kb = yr - 16
	m.G0 = kb
	kc = *(*int32)(unsafe.Add(a, uint32(bs)))
	aJ = kc
	kd = base.B2i32(kc == 0)
	bu = kb
	goto ic
id:
	if kd != 0 {
		goto S
	}
	if aJ&3 != 0 {
		goto S
	}
	yt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if yt&31 == 5 {
		dr = aJ
		goto ik
	}
S:
	goto ie
ig:
	m.StepsLeft = b - 1
	yv = Fn6063(m, aJ, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == 1 {
		du = bs
		dv = aJ
		dw = 0
		goto j
	}
	f1 = yv
	goto ih
ii:
	*(*int32)(unsafe.Add(a, uint32(bs))) = f1
	goto ij
il:
	bv = bs
	goto im
in:
	m.StepsLeft = b - 1
	yA = Fn7583(m, dr, bv)
	a = m.M
	b = m.StepsLeft
	kf = 1
	yB = m.G1
	if yB == kf {
		du = bv
		dv = dr
		dw = kf
		goto j
	}
	ds = yA
	goto io
ip:
	if ds != 0 {
		f2 = ds
		goto iu
	}
	kg = *(*int32)(unsafe.Add(a, _consts[48]))
	yD = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if yD != 0 {
		f3 = kg
		goto iw
	}
	dt = kg
	goto iq
ir:
	m.StepsLeft = b - 1
	Fn3962(m, dt, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	yF = m.G1
	if yF == 1 {
		du = bv
		dv = dt
		dw = 2
		goto j
	}
	goto is
it:
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	m.G0 = bu + 16
	kh = f2
	goto R
ix:
	m.StepsLeft = b - 1
	Fn3962(m, f3, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		du = bv
		dv = f3
		dw = 3
		goto j
	}
	goto iy
iz:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	yW = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	dx = c + 16
	goto cx
cy:
	ki = 0
	yY = m.G1
	if yY == 2 {
		goto iA
	}
	f6 = 17008733
	bx = dx
	kj = ki
iB:
	y6 = m.G1
	if y6 == 2 {
		goto iC
	}
	kk = ki
iD:
	zd = m.G1
	if zd == 0 {
		goto iE
	}
	f8 = kj
iF:
	zf = m.G1
	kl = 0
	if base.B2i32(zf == kl)|base.B2i32(kk == kl) != 0 {
		goto iG
	}
	km = bx
iH:
	zi = m.G1
	if zi == 0 {
		goto iI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	zs = m.G1
	if zs == 1 {
		l = aI
		n = aS
		o = dx
		p = aT
		q = c
		r = d
		s = aU
		t = bw
		u = f
		v = aV
		w = e
		x = A
		y = k
		z = 29
		goto a
	}
	ko = kn
	goto cz
iA:
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 - 12
	y2 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y3 = *(*int32)(unsafe.Add(a, uint32(f5)))
	y4 = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	f6 = y3
	bx = y4
	kj = y5
	goto iB
iJ:
	zj = m.G2
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	*(*int32)(unsafe.Add(a, uint32(zk))) = 0
	zl = m.G2
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = zn + 4
	zo = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f6
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = f8
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + 12
	kn = 0
	goto T
iC:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 4
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	kk = zc
	goto iD
iE:
	ze = m.G0
	f7 = ze - 16
	m.G0 = f7
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = bx
	f8 = f7
	goto iF
iG:
	m.StepsLeft = b - 1
	zg = Fn9645(m, 18700576, f6, bx)
	a = m.M
	b = m.StepsLeft
	zh = m.G1
	if zh == 1 {
		goto iJ
	}
	km = zg
	goto iH
iI:
	m.G0 = f8 + 16
	kn = km
	goto T
cA:
	zu = *(*int32)(unsafe.Add(a, uint32(A)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(zu)+uint32(_consts[78]))))
	bD = aI
	bE = aS
	bF = kp
	bG = aT
	bH = d
	bI = aU
	bJ = bw
	bK = f
	bL = aV
	bM = e + kp
	bN = A
	goto l
cC:
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	zw = *(*int32)(unsafe.Add(a, _consts[77]))
	dz = zw
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3962(m, dz, 17004460, c)
	a = m.M
	b = m.StepsLeft
	zy = m.G1
	if zy == 1 {
		l = dz
		n = ga
		o = gb
		p = gc
		q = c
		r = gd
		s = ge
		t = dy
		u = gf
		v = gg
		w = e
		x = gh
		y = k
		z = 30
		goto a
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	kt = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if kt != 0 {
		goto iK
	}
	gi = -1
iL:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = gi
	dH = c + 192
	dI = gi
	goto cJ
iK:
	zB = *(*int32)(unsafe.Add(a, uint32(kt+12)))
	gi = zB
	goto iL
cK:
	ku = 0
	zD = m.G1
	if zD == 2 {
		goto iM
	}
	gk = 17006259
	bz = dH
	kv = ku
iN:
	zL = m.G1
	if zL == 2 {
		goto iO
	}
	kw = ku
iP:
	zS = m.G1
	if zS == 0 {
		goto iQ
	}
	gm = kv
iR:
	zU = m.G1
	kx = 0
	if base.B2i32(zU == kx)|base.B2i32(kw == kx) != 0 {
		goto iS
	}
	ky = bz
iT:
	zX = m.G1
	if zX == 0 {
		goto iU
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	z7 = m.G1
	if z7 == 1 {
		l = by
		n = dA
		o = dH
		p = dB
		q = c
		r = dC
		s = dD
		t = dI
		u = dE
		v = dF
		w = e
		x = dG
		y = k
		z = 31
		goto a
	}
	gp = kz
	goto cL
iM:
	zE = m.G2
	zF = m.G2
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	*(*int32)(unsafe.Add(a, uint32(zE))) = zG - 12
	zH = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(zH)))
	zI = *(*int32)(unsafe.Add(a, uint32(gj)))
	zJ = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	zK = *(*int32)(unsafe.Add(a, uint32(gj)+8))
	gk = zI
	bz = zJ
	kv = zK
	goto iN
iV:
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = 0
	z0 = m.G2
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z0))) = z2 + 4
	z3 = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(z3)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gk
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = gm
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 + 12
	kz = 0
	goto U
iO:
	zM = m.G2
	zN = m.G2
	zO = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zO - 4
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)))
	kw = zR
	goto iP
iQ:
	zT = m.G0
	gl = zT - 16
	m.G0 = gl
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = bz
	gm = gl
	goto iR
iS:
	m.StepsLeft = b - 1
	zV = Fn9645(m, 18700576, gk, bz)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		goto iV
	}
	ky = zV
	goto iT
iU:
	m.G0 = gm + 16
	kz = ky
	goto U
cN:
	Aa = int32(*(*uint16)(unsafe.Add(a, uint32(bA+12))))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = Aa
	dR = c + 176
	goto cO
cP:
	kB = 0
	Ac = m.G1
	if Ac == 2 {
		goto iW
	}
	gr = 16996758
	bB = dR
	kC = kB
iX:
	Ak = m.G1
	if Ak == 2 {
		goto iY
	}
	kD = kB
iZ:
	Ar = m.G1
	if Ar == 0 {
		goto i0
	}
	gt = kC
i1:
	At = m.G1
	kE = 0
	if base.B2i32(At == kE)|base.B2i32(kD == kE) != 0 {
		goto i2
	}
	kF = bB
i3:
	Aw = m.G1
	if Aw == 0 {
		goto i4
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	AG = m.G1
	if AG == 1 {
		l = bA
		n = dJ
		o = dR
		p = dK
		q = c
		r = dL
		s = dM
		t = dN
		u = dO
		v = dP
		w = e
		x = dQ
		y = k
		z = 32
		goto a
	}
	gv = kG
	goto cQ
iW:
	Ad = m.G2
	Ae = m.G2
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	*(*int32)(unsafe.Add(a, uint32(Ad))) = Af - 12
	Ag = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(Ag)))
	Ah = *(*int32)(unsafe.Add(a, uint32(gq)))
	Ai = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	gr = Ah
	bB = Ai
	kC = Aj
	goto iX
i5:
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = 0
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 4
	AC = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gr
	*(*int32)(unsafe.Add(a, uint32(gu)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(gu)+8)) = gt
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 12
	kG = 0
	goto V
iY:
	Al = m.G2
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(Al))) = An - 4
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	kD = Aq
	goto iZ
i0:
	As = m.G0
	gs = As - 16
	m.G0 = gs
	*(*int32)(unsafe.Add(a, uint32(gs)+12)) = bB
	gt = gs
	goto i1
i2:
	m.StepsLeft = b - 1
	Au = Fn9645(m, 18700576, gr, bB)
	a = m.M
	b = m.StepsLeft
	Av = m.G1
	if Av == 1 {
		goto i5
	}
	kF = Au
	goto i3
i4:
	m.G0 = gt + 16
	kG = kF
	goto V
cS:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+32))))
	kM = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	AJ = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	kN = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 17012021
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kN
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = AJ
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kM
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = int32(uint32(kL)>>3) & 1
	dS = c + 144
	gB = kN
	gC = kM
	gD = kL
	goto cT
cU:
	kO = 0
	AL = m.G1
	if AL == 2 {
		goto i6
	}
	gF = 16998094
	bC = dS
	kP = kO
i7:
	AT = m.G1
	if AT == 2 {
		goto i8
	}
	kQ = kO
i9:
	A0 = m.G1
	if A0 == 0 {
		goto ja
	}
	gH = kP
jb:
	A2 = m.G1
	kR = 0
	if base.B2i32(A2 == kR)|base.B2i32(kQ == kR) != 0 {
		goto jc
	}
	kS = bC
jd:
	A5 = m.G1
	if A5 == 0 {
		goto je
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Bf = m.G1
	if Bf == 1 {
		l = aK
		n = gw
		o = dS
		p = gx
		q = c
		r = gB
		s = gC
		t = gD
		u = gy
		v = gz
		w = e
		x = gA
		y = k
		z = 33
		goto a
	}
	kU = kT
	goto cV
i6:
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO - 12
	AP = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(AP)))
	AQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	AR = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	gF = AQ
	bC = AR
	kP = AS
	goto i7
jf:
	A6 = m.G2
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = 0
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba + 4
	Bb = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gF
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = gH
	Bc = m.G2
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Be + 12
	kT = 0
	goto W
i8:
	AU = m.G2
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	*(*int32)(unsafe.Add(a, uint32(AU))) = AW - 4
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)))
	kQ = AZ
	goto i9
ja:
	A1 = m.G0
	gG = A1 - 16
	m.G0 = gG
	*(*int32)(unsafe.Add(a, uint32(gG)+12)) = bC
	gH = gG
	goto jb
jc:
	m.StepsLeft = b - 1
	A3 = Fn9645(m, 18700576, gF, bC)
	a = m.M
	b = m.StepsLeft
	A4 = m.G1
	if A4 == 1 {
		goto jf
	}
	kS = A3
	goto jd
je:
	m.G0 = gH + 16
	kT = kS
	goto W
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if gJ != 0 {
		O = gJ
		W = bE
		hg = bF
		X = bG
		ad = bH
		Y = bI
		d1 = bJ
		ae = bK
		Z = bL
		e = bM
		ao = bN
		goto al
	}
	kV = gJ
	goto cX
cZ:
	Bi = m.G1
	if Bi == 2 {
		goto jg
	}
	dU = 16956919
jh:
	Bp = m.G1
	if Bp == 2 {
		goto ji
	}
	gW = 0
jj:
	Bw = m.G1
	kW = 0
	if base.B2i32(Bw == kW)|base.B2i32(gW == kW) != 0 {
		goto jk
	}
	gX = dU
jl:
	Bz = m.G1
	if Bz == 0 {
		goto jm
	}
	gY = gX
jn:
	BD = m.G1
	if base.B2i32(BD == 0)|base.B2i32(gW == 1) != 0 {
		goto jo
	}
	k0 = gY
jp:
	BG = m.G1
	if BG == 0 {
		goto jq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	BR = m.G1
	if BR == 1 {
		l = gK
		n = gL
		o = gM
		p = gN
		q = dT
		r = gO
		s = gP
		t = gQ
		u = gR
		v = gS
		w = gT
		x = gU
		y = gV
		z = 34
		goto a
	}
	k4 = dW
	goto c0
jg:
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl - 4
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	dU = Bo
	goto jh
X:
	BH = m.G2
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	*(*int32)(unsafe.Add(a, uint32(BI))) = k2
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	k3 = 4
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL + k3
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	*(*int32)(unsafe.Add(a, uint32(BN))) = k1
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + k3
	dW = 0
	goto k
ji:
	Bq = m.G2
	Br = m.G2
	Bs = *(*int32)(unsafe.Add(a, uint32(Br)))
	*(*int32)(unsafe.Add(a, uint32(Bq))) = Bs - 4
	Bt = m.G2
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	gW = Bv
	goto jj
jk:
	m.StepsLeft = b - 1
	Bx = Fn9795(m, dU, 18700576)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		k1 = dU
		k2 = 0
		goto X
	}
	gX = Bx
	goto jl
jm:
	if gX < 0 {
		goto jr
	}
	kX = *(*int32)(unsafe.Add(a, _consts[68]))
	BA = base.B2i32(kX == 10)
	if kX == 10 {
		kY = BA
		goto Y
	}
	dV = *(*int32)(unsafe.Add(a, _consts[69]))
	BB = *(*int32)(unsafe.Add(a, _consts[70]))
	if dV == BB {
		kY = dV
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = dV + 1
	BC = 10
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(BC)
	dW = 0
	goto k
jr:
	dW = -1
	goto k
Y:
	gY = kY
	goto jn
jo:
	m.StepsLeft = b - 1
	BE = Fn9793(m, 18700576, 10)
	a = m.M
	b = m.StepsLeft
	kZ = 1
	BF = m.G1
	if BF == kZ {
		k1 = gY
		k2 = kZ
		goto X
	}
	k0 = BE
	goto jp
jq:
	dW = k0 >> 31
	goto k
c1:
	BT = *(*int32)(unsafe.Add(a, _consts[79]))
	gZ = BT
	goto c2
c3:
	m.StepsLeft = b - 1
	BV = Fn9788(m, gZ)
	a = m.M
	b = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		l = gZ
		n = gL
		o = gM
		p = gN
		q = dT
		r = gO
		s = gP
		t = gQ
		u = gR
		v = gS
		w = gT
		x = gU
		y = gV
		z = 35
		goto a
	}
	goto c4
c5:
	m.G0 = dT + 208
	goto c6
}
func Fn7143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, a7, g int32
	var a8, c, k, cz, aB, cA, a9, cB, cC, cD, cE, cF, aS, aC, cG, aD int32
	var aE, aT, cH, aF, ba, e1, e2, e3, e4, e5, e6, e7, j, e8, e9, cI int32
	var cJ, cK, aU, bL, bM, h, P, l, I, fa, fb, cL, cM, cN, cO, fc int32
	var bN, d, aG, bb, aV, fd, fe, ff, bc, fg, cP, fh, fi, cQ, fj, fk int32
	var cR, ac, aW, fl, fm, bd, fn, cS, fo, fp, cT, fq, cU, be, fr, fs int32
	var bf, aH, aX, ft, fu, fv, bO, fw, bP, bQ, bR, bg, L, bS, bT, F int32
	var fx, cV, ad, al, am, an, cW, bU, bV, aI, cX, ae, V, fy, fz, bW int32
	var Q, fA, fB, fC, bh, fD, fE, fF, cY, fG, fH, cZ, W, aY, fI, fJ int32
	var bi, fK, c0, fL, fM, fN, c1, bj, fO, bX, aJ, fP, fQ, c2, c3, fR int32
	var c4, c5, bY, bk, aK, fS, c6, fT, bl, fU, fV, fW, bm, fX, c7, c8 int32
	var c9, da, bZ, b0, b1, fY, db, dc, dd, de, df, b2, dg, dh, di, dj int32
	var dk, dl, dm, fZ, G, dn, bn, n, J, bo, ao, aL, af, K, ag, f0 int32
	var b3, f1, bp, do, b4, dp, dq, f2, bq, br, R, S, N, f3, f4, f5 int32
	var bs, f6, f7, f8, dr, f9, ga, ds, dt, aZ, ah, gb, gc, bt, gd, du int32
	var ge, gf, gg, dv, b5, gh, dw, gi, bu, aM, gj, gk, gl, b6, gm, bv int32
	var gn, gp, gq, ap, gr, dx, b7, dy, dz, gs, dA, b8, bw, ai, a0, gt int32
	var gu, gv, bx, gw, gx, gy, dB, gz, gA, dC, a1, aN, gB, gC, by, gD int32
	var dD, gE, gF, gG, dE, b9, gH, dF, gI, dG, dH, dI, dJ, dK, dL, dM int32
	var aq, ar, as, O, H, at, au, av, gJ, aw, X, ax, aO, dN, Y, dO int32
	var bz, bA, aP, Z, gK, dP, gL, ca, dQ, dR, dS, T, dT, dU, cb, cc int32
	var aj, U, gM, gN, cd, gO, gP, gQ, bB, gR, gS, gT, dV, gU, gV, dW int32
	var ak, a2, gW, gX, bC, gY, dX, gZ, g0, g1, dY, aQ, g2, g3, bD, g4 int32
	var g5, g6, ce, g7, dZ, d0, g8, cf, d1, bE, d2, d3, d4, d5, d6, d7 int32
	var d8, ay, cg, g9, d9, ea, eb, ec, ed, ha, ee, ch, ci, a3, bF, cj int32
	var ck, cl, aa, cm, az, hb, ef, cn, hc, hd, eg, bG, he, co, hf, eh int32
	var ei, hg, ej, hh, ek, el, a4, cp, hi, cq, cr, hj, hk, hl, em, hm int32
	var aA, aR, hn, a5, a6, ho, en, eo, hp, ep, bH, bI, hq, hr, hs, cs int32
	var eq, ct, er, es, et, ht, eu, cu, ev, hu, ew, hv, ex, cv, cw, hw int32
	var bJ, bK, hx, ey, cx, cy, hy, ab, hz, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, hI int32
	i = 0
	ez = m.G1
	if ez == 2 {
		goto m
	}
	a7 = l0
	g = l1
	a8 = l2
	c = l3
	k = l4
	cz = i
	aB = i
	cA = i
	a9 = i
	cB = i
	cC = i
	cD = i
	cE = i
	cF = i
	aS = i
	aC = i
	cG = i
	aD = i
	aE = i
	aT = i
	cH = i
	aF = i
	ba = i
n:
	e1 = m.G1
	if e1 == 2 {
		goto o
	}
	j = i
p:
	e8 = m.G1
	if e8 == 0 {
		goto q
	}
	bL = a7
	bM = cz
	h = cC
	P = cE
	l = cF
	I = cG
r:
	fa = m.G1
	if fa == 0 {
		goto s
	}
	bN = bL
	d = cA
	aG = cB
	bb = cD
	aV = cH
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	bc = bN
v:
	fg = m.G1
	cP = 0
	if base.B2i32(fg == cP)|base.B2i32(j == cP) != 0 {
		goto w
	}
	cQ = bc
x:
	fj = m.G1
	if fj == 0 {
		goto y
	}
	cR = bb
z:
	ac = cQ
	aW = cR
A:
	fl = m.G1
	if fl == 0 {
		goto B
	}
	bd = bM
C:
	fn = m.G1
	if bd != 0 {
		goto D
	}
	cS = 1
E:
	if cS != 0 {
		goto F
	}
	be = aW
G:
	fr = m.G1
	if fr == 0 {
		goto H
	}
	bf = bd
	aH = a9
	aX = ba
I:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	bO = bf
K:
	fw = m.G1
	if fw == 0 {
		goto L
	}
	bg = bO
	L = be
	bS = aS
	bT = aT
	F = aX
M:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	cV = bS
	ad = aC
	al = aD
	am = aE
	an = aF
O:
	cW = ac
	bU = bg
	bV = aB
	aI = aH
	cX = aG
	ae = cV
	V = bT
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto Q
	}
	bW = cW
	Q = cX
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	bh = bW
T:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	cY = bh
V:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	cZ = fH
X:
	W = cY
	aY = cZ
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	bi = bU
aa:
	fK = m.G1
	if bi != 0 {
		goto ab
	}
	c0 = 1
ac:
	if c0 != 0 {
		goto ad
	}
	bj = aY
ae:
	fO = m.G1
	if fO == 0 {
		goto af
	}
	bY = bi
	bk = bj
	aK = aI
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
	bl = bY
ai:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	bm = bk
ak:
	fX = m.G1
	if fX != 0 {
		goto al
	}
	if bm != 0 {
		goto am
	}
	c7 = -215
an:
	c8 = c7
	c9 = base.B2i32(bm != 0)
ao:
	da = bl
	bZ = bm
	b0 = c8
	b1 = c9
ap:
	fY = m.G1
	if fY == 0 {
		goto aq
	}
	dc = da
ar:
	dd = W
	de = dc
	df = bZ
	b2 = aK
	dg = Q
	dh = b0
	di = ad
	dj = al
	dk = am
	dl = b1
	dm = an
as:
	fZ = m.G1
	if fZ == 0 {
		goto at
	}
au:
	G = dd
	dn = de
	bn = df
	n = b2
	J = dg
	bo = dh
	ao = di
	aL = dj
	af = dk
	K = dl
	ag = dm
av:
	f0 = m.G1
	if f0 != 0 {
		goto aw
	}
	b3 = base.B2i32(bo == 0)
ax:
	f1 = m.G1
	if f1 == 0 {
		goto ay
	}
	bq = b3
	br = bn
	R = P
	S = bo
	N = aL
az:
	f3 = m.G1
	if f3 == 0 {
		goto aA
	}
	bs = bq
aB:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 6) != 0 {
		goto aC
	}
	dr = ao
aD:
	f9 = m.G1
	if f9 == 0 {
		goto aE
	}
	ds = br
aF:
	dt = bs
	aZ = ds
	ah = dr
aG:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	bt = dt
aI:
	gd = m.G1
	if bt != 0 {
		goto aJ
	}
	du = 1
aK:
	if du != 0 {
		goto aL
	}
	b5 = aZ
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	bu = bt
	aM = b5
aO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto aP
	}
	b6 = bu
aQ:
	gm = m.G1
	if gm == 0 {
		goto aR
	}
	bv = b6
aS:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	ap = aM
aU:
	gr = m.G1
	if gr == 0 {
		goto aV
	}
	b8 = G
	bw = bv
	ai = n
	a0 = ah
aW:
	gt = m.G1
	if gt == 0 {
		goto aX
	}
	bx = b8
aY:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 10) != 0 {
		goto aZ
	}
	dB = ap
a0:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	dC = bx
a2:
	a1 = dC
	aN = dB
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	by = bw
a5:
	gD = m.G1
	if by != 0 {
		goto a6
	}
	dD = 1
a7:
	if dD != 0 {
		goto a8
	}
	b9 = a1
a9:
	gH = m.G1
	if gH == 0 {
		goto ba
	}
	dI = b9
	dJ = by
	dK = ai
	dL = R
	dM = S
bb:
	aq = dI
	ar = dJ
	as = aN
	O = dK
	H = dL
	at = dM
	au = a0
	av = N
c:
	gJ = m.G1
	if gJ == 0 {
		goto bc
	}
	aw = au
	X = av
	ax = af
	aO = ag
bd:
	dN = aq
	Y = ar
	dO = as
	bz = J
	bA = h
	aP = L
	Z = at
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto bf
	}
	dS = dN
	T = dO
	dT = bA
bg:
	dU = dS
	cb = Y
	cc = bz
	aj = dT
	U = aP
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = m.G1
	if gM == 0 {
		goto bi
	}
	cd = dU
bj:
	gO = m.G1
	if gO == 0 {
		goto bk
	}
	bB = cd
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
	dV = bB
bn:
	gU = m.G1
	if gU != 0 {
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aw)))
	dW = gV
bp:
	ak = dV
	a2 = dW
bq:
	gW = m.G1
	if gW == 0 {
		goto br
	}
	bC = cb
bs:
	gY = m.G1
	if bC != 0 {
		goto bt
	}
	dX = 1
bu:
	if dX != 0 {
		goto bv
	}
	aQ = a2
bw:
	g2 = m.G1
	if g2 == 0 {
		goto bx
	}
	bD = bC
by:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 14) != 0 {
		goto bz
	}
	ce = bD
bA:
	g7 = m.G1
	if g7 == 0 {
		goto bB
	}
	d7 = ak
	d8 = ce
	ay = aj
	cg = U
bC:
	g9 = m.G1
	if g9 == 0 {
		goto bD
	}
	eb = d7
	ec = d8
	ed = Z
bE:
	ha = m.G1
	if ha != 0 {
		goto bF
	}
	ee = ay * F
bG:
	ch = c
	ci = ec
	a3 = T
	bF = O
	cj = aQ
	ck = ay
	cl = cg
	aa = H
	cm = ed
	az = ee
g:
	hb = m.G1
	if hb == 0 {
		goto bH
	}
	cn = ch
bI:
	hc = m.G1
	if hc == 0 {
		goto bJ
	}
	a4 = az
	cp = cn
bK:
	hi = m.G1
	if hi == 0 {
		goto bL
	}
	cq = cp
	cr = ci
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 15) != 0 {
		goto bN
	}
	em = a4
bO:
	hm = m.G1
	if hm == 0 {
		goto bP
	}
	a5 = em
	a6 = X
d:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	en = a5
	eo = a6
bR:
	hp = m.G1
	if hp != 0 {
		goto bS
	}
	ep = en + 16
bT:
	bH = eo
	bI = ep
bU:
	hq = m.G1
	if hq == 0 {
		goto bV
	}
	ex = aa
bW:
	cv = g
	cw = ex
h:
	hw = m.G1
	if hw == 0 {
		goto bX
	}
	bJ = cv
	bK = cw
f:
	hx = m.G1
	if hx != 0 {
		goto bY
	}
	ey = -200
bZ:
	cx = bJ
	cy = ey
i:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
b1:
	ab = cy
b:
	hz = m.G1
	if hz == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 92
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eV = *(*int32)(unsafe.Add(a, uint32(e)+72))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = eE
	g = e0
	a8 = eF
	c = eG
	k = eH
	cz = eI
	aB = eK
	cA = eJ
	a9 = eL
	cB = eN
	cC = eM
	cD = eO
	cE = eP
	cF = eQ
	aS = eR
	aC = eS
	cG = eT
	aD = eU
	aE = eV
	aT = eW
	cH = eX
	aF = eY
	ba = eZ
	goto n
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = D
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 92
	m.StepsLeft = b
	return 0
o:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	j = e7
	goto p
q:
	e9 = m.G0
	cI = e9 - 16
	m.G0 = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cK = a7 - 39
	switch cK {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto b5
	case 21:
		aU = 62
		goto e
	default:
	}
	if a7 == 123 {
		goto b6
	}
b5:
	aU = 0
e:
	bL = base.B2i32(uint32(c) <= uint32(cJ))
	bM = cK
	h = aU
	P = -214
	l = cI
	I = cJ
	goto r
b6:
	aU = 125
	goto e
b4:
	aU = 41
	goto e
b3:
	aU = 39
	goto e
s:
	if bL != 0 {
		cx = g
		cy = P
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cL = 1
	cM = 8
	cN = *(*int32)(unsafe.Add(a, uint32(k+cM)))
	cO = cN + cM
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	bN = base.B2i32(fc != cL)
	d = cN
	aG = cO
	bb = cL
	aV = fb
	goto t
u:
	if bN != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bc = ff
		goto v
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ac = fe
	aW = bb
	goto A
w:
	m.StepsLeft = b - 1
	fh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = bc
		p = c
		q = bM
		r = aB
		s = a9
		t = aG
		u = h
		v = bb
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = 0
		goto a
	}
	cQ = fh
	goto x
y:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	cR = fk
	goto z
B:
	fm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bd = base.B2i32(aW == fm)
	goto C
D:
	cS = fn
	goto E
F:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 1) != 0 {
		goto b7
	}
	cU = aW
b8:
	be = cU
	goto G
b7:
	m.StepsLeft = b - 1
	fp = Fn7071(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fq = m.G1
	if fq == cT {
		o = ac
		p = c
		q = bd
		r = aB
		s = a9
		t = aG
		u = h
		v = aW
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = cT
		goto a
	}
	cU = fp
	goto b8
H:
	if ac == h {
		cx = g
		cy = P
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bf = fs
	aH = be + I
	aX = 1
	goto I
J:
	m.StepsLeft = b - 1
	fu = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ac, 4, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = ac
		p = c
		q = bf
		r = aB
		s = aH
		t = aG
		u = h
		v = be
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = aX
		E = 2
		goto a
	}
	bO = fu
	goto K
L:
	if bO != 0 {
		goto b9
	}
	if ac != 45 {
		bP = 0
		bQ = aX
		bR = I
		goto j
	}
	bP = 2
	bQ = -1
	bR = aH
j:
	bg = base.B2i32(uint32(aH) < uint32(c))
	L = bR
	bS = 0
	bT = bP
	F = bQ
	goto M
b9:
	bP = 1
	bQ = aX
	bR = I
	goto j
N:
	if bg != 0 {
		cV = 0
		ad = d + 8
		al = d + 12
		am = d + 48
		an = d + 20
		goto O
	}
	dd = ac
	de = bg
	df = aB
	b2 = aH
	dg = c
	dh = bS
	di = aC
	dj = aD
	dk = aE
	dl = bT
	dm = aF
	goto as
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bW = base.B2i32(fz != 1)
	Q = aI
	goto R
S:
	if bW != 0 {
		fC = *(*int32)(unsafe.Add(a, uint32(an)))
		bh = fC
		goto T
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	W = fB
	aY = 1
	goto Y
U:
	m.StepsLeft = b - 1
	fE = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = bh
		p = c
		q = bU
		r = bV
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 3
		goto a
	}
	cY = fE
	goto V
W:
	cZ = bV
	goto X
Z:
	fJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(aY == fJ)
	goto aa
ab:
	c0 = fK
	goto ac
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 4) != 0 {
		goto ca
	}
	c1 = aY
cb:
	bj = c1
	goto ae
ca:
	m.StepsLeft = b - 1
	fM = Fn7071(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = W
		p = c
		q = bi
		r = aY
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 4
		goto a
	}
	c1 = fM
	goto cb
af:
	bX = bj + Q
	if W == h {
		goto cc
	}
	aJ = W - 41
	fP = base.B2i32(4 < uint32(aJ))
	if 4 < uint32(aJ) {
		c5 = fP
		goto k
	}
	fQ = base.B2i32(int32(1)<<(uint(aJ)%32)&21 == 0)
	if int32(1)<<(uint(aJ)%32)&21 == 0 {
		c5 = fQ
		goto k
	}
	c2 = W
	c3 = aJ
cd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bX
	fR = base.B2i32(V == 2)
	if V == 2 {
		goto ce
	}
	c4 = ae
cf:
	G = c2
	dn = fR
	bn = c3
	n = bX
	J = Q
	bo = c4
	ao = ad
	aL = al
	af = am
	K = V
	ag = an
	goto av
k:
	bY = c5
	bk = aJ
	aK = bX
	goto ag
cc:
	c2 = h
	c3 = bj
	goto cd
ce:
	c4 = -215
	goto cf
ah:
	c6 = 0
	if V == c6 {
		da = bY
		bZ = bk
		b0 = ae
		b1 = c6
		goto ap
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = fT
	goto ai
aj:
	m.StepsLeft = b - 1
	fV = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, W, 4, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		o = W
		p = c
		q = bl
		r = bk
		s = aK
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 5
		goto a
	}
	bm = fV
	goto ak
al:
	c8 = ae
	c9 = V
	goto ao
am:
	c7 = ae
	goto an
aq:
	db = base.B2i32(uint32(aK) < uint32(c))
	if uint32(aK) < uint32(c) {
		cW = W
		bU = db
		bV = bZ
		aI = aK
		cX = Q
		ae = b0
		V = b1
		goto P
	}
	dc = db
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b2
	goto au
aw:
	b3 = dn
	goto ax
ay:
	if b3 == 0 {
		goto cg
	}
	bp = 0
	if G == h {
		goto ch
	}
	do = -215
	b4 = G - 43
	switch b4 {
	case 0, 2:
		goto ci
	default:
		aq = G
		ar = c
		as = b4
		O = n
		H = bp
		at = do
		au = ao
		av = aL
		goto c
	}
cg:
	aq = G
	ar = J
	as = bn
	O = n
	H = 0
	at = bo
	au = ao
	av = aL
	goto c
ch:
	aq = G
	ar = J
	as = bn
	O = n
	H = bp
	at = 0
	au = ao
	av = aL
	goto c
ci:
	if !(uint32(c) <= uint32(n)) {
		dp = 1
		dq = d + 8
		f2 = *(*int32)(unsafe.Add(a, uint32(dq)))
		bq = base.B2i32(f2 != dp)
		br = dp
		R = bp
		S = do
		N = dq
		goto az
	}
	aq = G
	ar = J
	as = b4
	O = n
	H = bp
	at = -216
	au = ao
	av = aL
	goto c
aA:
	if bq != 0 {
		f5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bs = f5
		goto aB
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dt = bq
	aZ = br
	ah = f4
	goto aG
aC:
	m.StepsLeft = b - 1
	f7 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = G
		p = c
		q = bs
		r = br
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ao
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 6
		goto a
	}
	dr = f7
	goto aD
aE:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	ds = ga
	goto aF
aH:
	gc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bt = base.B2i32(aZ == gc)
	goto aI
aJ:
	du = gd
	goto aK
aL:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(j == 7) != 0 {
		goto cj
	}
	dv = aZ
ck:
	b5 = dv
	goto aM
cj:
	m.StepsLeft = b - 1
	gf = Fn7071(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = G
		p = c
		q = bt
		r = aZ
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 7
		goto a
	}
	dv = gf
	goto ck
aN:
	dw = b5 + n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dw
	gi = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bu = gi
	aM = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	gk = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, ah, 4, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		o = G
		p = c
		q = bu
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 8
		goto a
	}
	b6 = gk
	goto aQ
aR:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
		bv = l + 8
		goto aS
	}
	aq = G
	ar = c
	as = aM
	O = aM
	H = R
	at = S
	au = ah
	av = N
	goto c
aT:
	m.StepsLeft = b - 1
	gp = Fn7135(m, bv, c, d)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		o = G
		p = c
		q = bv
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 9
		goto a
	}
	ap = gp
	goto aU
aV:
	if ap < 0 {
		bJ = g
		bK = R
		goto f
	}
	if G == 45 {
		goto cl
	}
	dx = ap
cm:
	*(*int32)(unsafe.Add(a, uint32(g+36))) = dx
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dy = base.B2i32(uint32(b7) < uint32(c))
	if dy == 0 {
		goto cn
	}
	dz = d + 8
	gs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = 1
	b8 = dA
	bw = base.B2i32(gs != dA)
	ai = b7
	a0 = dz
	goto aW
cl:
	dx = 0 - ap
	goto cm
cn:
	aq = dy
	ar = c
	as = ap
	O = b7
	H = 1
	at = S
	au = ah
	av = N
	goto c
aX:
	if bw != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bx = gv
		goto aY
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a1 = b8
	aN = gu
	goto a3
aZ:
	m.StepsLeft = b - 1
	gx = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = bx
		p = c
		q = bw
		r = ap
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 10
		goto a
	}
	dB = gx
	goto a0
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	dC = gA
	goto a2
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	by = base.B2i32(gC == a1)
	goto a5
a6:
	dD = gD
	goto a7
a8:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	dE = a1
cp:
	b9 = dE
	goto a9
co:
	m.StepsLeft = b - 1
	gF = Fn7071(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		o = a1
		p = c
		q = by
		r = aN
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 11
		goto a
	}
	dE = gF
	goto cp
ba:
	dF = b9 + ai
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF
	gI = base.B2i32(aN == h)
	if aN == h {
		goto cq
	}
	dG = -215
cr:
	if aN == h {
		goto cs
	}
	dH = c
ct:
	dI = gI
	dJ = dH
	dK = dF
	dL = 1
	dM = dG
	goto bb
cq:
	dG = 0
	goto cr
cs:
	dH = J
	goto ct
bc:
	aw = d + 8
	X = d + 12
	ax = d + 48
	aO = d + 20
	goto bd
bf:
	if Z != 0 {
		goto cu
	}
	dP = 0
	if K == dP {
		ch = c
		ci = Y
		a3 = Y
		bF = O
		cj = bz
		ck = bA
		cl = aP
		aa = H
		cm = Z
		az = dP
		goto g
	}
	gL = base.B2i32(uint32(aP) < uint32(Y))
	if uint32(aP) < uint32(Y) {
		goto cv
	}
	ca = c
	dQ = -215
cw:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = ca
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	dR = 0
	ch = ca
	ci = Y
	a3 = dR
	bF = I
	cj = bz
	ck = bA
	cl = aP
	aa = dQ
	cm = Z
	az = dR
	goto g
cv:
	dS = gL
	T = Y
	dT = 0
	goto bg
cu:
	ca = Y
	dQ = Z
	goto cw
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cd = base.B2i32(gN != 1)
	goto bj
bk:
	if cd != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bB = gQ
		goto bl
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ak = gP
	a2 = 1
	goto bq
bm:
	m.StepsLeft = b - 1
	gS = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = bB
		p = c
		q = cb
		r = T
		s = O
		t = cc
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 12
		goto a
	}
	dV = gS
	goto bn
bo:
	dW = cc
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = base.B2i32(a2 == gX)
	goto bs
bt:
	dX = gY
	goto bu
bv:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 13) != 0 {
		goto cx
	}
	dY = a2
cy:
	aQ = dY
	goto bw
cx:
	m.StepsLeft = b - 1
	g0 = Fn7071(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		o = ak
		p = c
		q = bC
		r = T
		s = O
		t = a2
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 13
		goto a
	}
	dY = g0
	goto cy
bx:
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = g3
	goto by
bz:
	m.StepsLeft = b - 1
	g5 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, ak, 4, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = ak
		p = c
		q = bD
		r = T
		s = O
		t = aQ
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 14
		goto a
	}
	ce = g5
	goto bA
bB:
	dZ = 0
	d0 = base.B2i32(ce == dZ)
	if d0 == dZ {
		goto cz
	}
	d3 = ak
	d4 = d0
	d5 = aj
	d6 = U
cA:
	d7 = d3
	d8 = d4
	ay = d5
	cg = d6
	goto bC
cz:
	g8 = base.I32_div_u_s(-2147483601-ak, int32(10))
	if uint32(g8) < uint32(aj) {
		bJ = g
		bK = H
		goto f
	}
	cf = aj * 10
	d1 = cf + ak - 48
	bE = aQ + U
	d2 = base.B2i32(uint32(bE) < uint32(T))
	if uint32(bE) < uint32(T) {
		dU = d2
		cb = cf
		cc = aQ
		aj = d1
		U = bE
		goto bh
	}
	d3 = d2
	d4 = cf
	d5 = d1
	d6 = bE
	goto cA
bD:
	if ay < 0 {
		bJ = g
		bK = H
		goto f
	}
	d9 = -215
	ea = base.B2i32(ay == 0)
	if ay == 0 {
		dN = ea
		Y = c
		dO = T
		bz = aQ
		bA = ay
		aP = cg
		Z = d9
		goto be
	}
	eb = ea
	ec = c
	ed = d9
	goto bE
bF:
	ee = eb
	goto bG
bH:
	if aa == 1 {
		goto cB
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = ef
	if aa < ef {
		ab = aa
		goto b
	}
cC:
	cn = base.B2i32(az == 0)
	goto bI
cB:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 1
	goto cC
bJ:
	if cn != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(k+48)))
		ek = *(*int32)(unsafe.Add(a, uint32(hh+68)))
		el = 0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = el
		a4 = ek
		cp = base.B2i32(ek == el)
		goto bK
	}
	if 0 <= az {
		bG = az
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k+60)))
	eg = hd + az + 1
	if 0 < eg {
		bG = eg
		goto l
	}
	ab = -208
	goto b
l:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if he&32 != 0 {
		goto cD
	}
	ej = aa
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	cv = g
	cw = ej
	goto h
cD:
	co = -208
	hf = *(*int32)(unsafe.Add(a, uint32(k+60)))
	if hf < bG {
		ab = co
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if eh != 0 {
		goto cF
	}
	ei = k + 72
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(bG<<2+ei)))
	if hg == 0 {
		ab = co
		goto b
	}
	ej = co
	goto cE
cF:
	ei = eh
	goto cG
bL:
	if cp != 0 {
		a5 = a4
		a6 = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	cq = l + 4
	cr = l + 8
	goto bM
bN:
	m.StepsLeft = b - 1
	hk = Fn7433(m, a4, cr, cq)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = a4
		p = cq
		q = cr
		r = a3
		s = bF
		t = cj
		u = ck
		v = cl
		w = aa
		x = cm
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 15
		goto a
	}
	em = hk
	goto bO
bP:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		a5 = aA
		a6 = X
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	switch aR {
	case 0:
		a5 = aA
		a6 = aR
		goto d
	case 1:
		en = aA
		eo = aR
		goto bR
	default:
	}
	if aR <= 0 {
		a5 = aA
		a6 = aR
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bH = aR
	bI = hn
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = a3
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	ab = -217
	goto b
bS:
	ep = ax
	goto bT
bV:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if hr&32 != 0 {
		goto cH
	}
	cu = aa
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ev
	if bH != ev {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	ew = g + 20
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hv
	cv = ew
	cw = cu
	goto h
cH:
	hs = *(*int32)(unsafe.Add(a, uint32(k+60)))
	cs = bI
	eq = bH
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = -208
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hs < er {
		ab = ct
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if es != 0 {
		goto cM
	}
	et = k + 72
cN:
	ht = *(*int32)(unsafe.Add(a, uint32(er<<2+et)))
	if ht == 0 {
		ab = ct
		goto b
	}
	eu = eq - 1
	if eu != 0 {
		cs = cs + 4
		eq = eu
		goto cL
	}
	cu = ct
	goto cI
cM:
	et = es
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bI
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bH
	ex = cu
	goto bW
cJ:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if hu&8 == 0 {
		goto cO
	}
	goto cK
bX:
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF
	ab = 0
	goto b
bY:
	ey = bK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = 0
	goto b1
b2:
	m.G0 = l + 16
	m.StepsLeft = b
	return ab
}
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g1, g2, g3, g4, g5, H, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, b, F, A, bE, ee, ao, R, ef, ab, ac, J, aM int32
	var ad, hj, hk, hl, hm, hn, ho, hp, h, hq, hr, eg, a0, d, hs, cv int32
	var cw, cx, bF, ht, eh, cy, hu, ei, hv, hw, ej, ek, aN, a1, i, hx int32
	var el, hy, cz, hz, hA, hB, hC, hD, bG, hE, hF, hG, hH, at, a2, em int32
	var en, hI, hJ, hK, hL, hM, hN, hO, bH, hP, hQ, eo, cA, aO, hR, ep int32
	var eq, er, cB, cC, hS, es, hT, bI, hU, et, hV, hW, hX, bJ, bK, hY int32
	var hZ, eu, h0, cD, h1, h2, h3, h4, cE, cF, cG, cH, h5, h6, h7, h8 int32
	var h9, ia, bL, ib, ic, id, ev, ie, ig, ih, ii, e, ij, bM, ik, ew int32
	var aP, ex, ey, cI, ez, il, eA, eB, eC, bN, bO, cJ, S, j, k, im int32
	var in, io, ip, iq, ir, au, is, it, iu, iv, iw, ix, iy, ap, eD, eE int32
	var a3, eF, eG, cK, iz, iA, iB, iC, iD, iE, iF, eH, iG, iH, eI, cL int32
	var eJ, iI, cM, ae, cN, aQ, iJ, iK, eK, cO, cP, cQ, iL, eL, iM, iN int32
	var bP, iO, eM, iP, eN, iQ, eO, iR, eP, eQ, bQ, iS, iT, iU, iV, iW int32
	var iX, iY, av, iZ, i0, i1, eR, i2, g, i3, bR, i4, a4, bS, i5, eS int32
	var i6, eT, i7, i8, i9, ja, jb, a5, jc, jd, je, jf, jg, aw, ax, cR int32
	var cS, eU, jh, ji, jj, jk, jl, jm, jn, cT, jo, eV, jp, cU, eW, jq int32
	var eX, jr, eY, eZ, e0, bT, cV, cW, js, e1, jt, ju, bU, jv, e2, jw int32
	var jx, e3, e4, jy, jz, jA, jB, jC, jD, a6, jE, jF, jG, e5, jH, e6 int32
	var ay, jI, e7, bV, aR, aS, jJ, jK, jL, a7, jM, cX, cY, cZ, c0, jN int32
	var e8, e9, fa, jO, fb, fc, fd, jP, fe, ff, jQ, fg, P, bW, bX, aq int32
	var T, U, jR, c1, fh, bY, fi, c2, fj, jS, fk, fl, bZ, a8, jT, jU int32
	var a9, jV, fm, fn, fo, jW, fp, c3, jX, fq, c4, fr, fs, ft, fu, fv int32
	var b0, ba, fw, fx, jY, fy, aT, b1, jZ, c5, c6, j0, j1, bb, j2, fz int32
	var c7, c8, c9, j3, da, db, dc, dd, j4, j5, b2, K, f, C, D, E int32
	var j6, j7, az, j8, fA, de, b3, j9, ka, kb, fB, kc, kd, bc, ke, kf int32
	var df, kg, kh, ki, kj, kk, fC, kl, km, fD, fE, kn, ko, kp, kq, kr int32
	var ks, kt, fF, ku, kv, fG, kw, b4, b5, kx, ky, fH, b6, kz, fI, kA int32
	var kB, fJ, dg, kC, kD, kE, kF, kG, kH, kI, fK, kJ, kK, kL, fL, kM int32
	var ar, kN, kO, fM, dh, di, dj, kP, kQ, kR, fN, dk, af, kS, fO, kT int32
	var b7, Q, kU, dl, dm, kV, kW, dn, kX, do, kY, fP, dp, kZ, dq, fQ int32
	var dr, fR, k0, b8, k1, ds, k2, k3, fS, bd, k4, k5, k6, fT, fU, fV int32
	var fW, k7, fX, fY, dt, b9, k8, be, k9, la, lb, lc, ld, bf, le, lf int32
	var lg, lh, li, du, bg, fZ, f0, f1, lj, lk, ll, lm, ln, lo, lp, ca int32
	var lq, lr, f2, ls, aA, dv, lt, bh, lu, dw, f3, lv, dx, dy, cb, f4 int32
	var lw, cc, bi, lx, f5, ly, lz, dz, lA, cd, f6, lB, ce, lC, lD, f7 int32
	var lE, f8, f9, lF, lG, lH, lI, lJ, lK, dA, dB, dC, lL, lM, lN, lO int32
	var lP, lQ, bj, lR, lS, lT, lU, lV, cf, aU, V, aB, W, X, Y, lW int32
	var Z, lX, lY, ga, lZ, l3, dD, l4, l5, l6, l7, l8, gb, l9, ma, gc int32
	var gd, mb, mc, md, me, mf, mg, mh, ge, mi, mj, gf, mk, cg, ch, ml int32
	var mm, gg, ci, mn, gh, mo, mp, gi, dE, mq, mr, ms, mt, mu, mv, mw int32
	var gj, mx, my, mz, gk, mA, aC, mB, mC, mD, mE, mF, mG, gl, as, mH int32
	var cj, mI, ck, mJ, bk, mK, mL, mM, mN, mO, bl, mP, mQ, mR, mS, mT int32
	var dF, bm, gm, gn, gp, mU, mV, mW, mX, mY, mZ, m0, cl, m1, m2, gq int32
	var m3, aD, dG, m4, bn, m5, dH, gr, m6, dI, dJ, cm, gs, m7, cn, bo int32
	var m8, gt, m9, na, dK, nb, co, gu, nc, cp, nd, ne, gv, nf, gw, gx int32
	var ng, nh, ni, nj, nk, nl, dL, dM, dN, nm, nn, no, np, nq, nr, bp int32
	var ns, nt, nu, nv, nw, dO, dP, nx, aV, aW, aX, G, L, N, O, ny int32
	var aa, aE, aF, gy, dQ, nz, gz, gA, dR, nA, gB, dS, dT, cq, cr, dU int32
	var dV, dW, nB, nC, aG, bq, aH, aI, aJ, aK, aL, nD, aY, dX, nE, gC int32
	var gD, gE, ag, ah, ai, aj, ak, al, am, an, nF, nG, gF, dY, dZ, cs int32
	var d0, d1, d2, d3, d4, ct, d5, d6, d7, d8, d9, nH, aZ, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, nI, nJ, nK, gG, gH, ea int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, nL, gT, nM, nN, nO int32
	var nP, nQ, gU, nR, nS, eb, gV, nT, nU, nV, nW, nX, nY, nZ, gW, n0 int32
	var n1, cu, n2, ec, ed, n3, gX, n4, n5, n6, n7, n8, n9, oa, ob, gY int32
	var oc, od, oe, of, og, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, oh, oi, oj, ok, ol, om, I, on, oo, op int32
	var gZ, g0, oq int64
	_, _, _, _ = lD, lI, ne, nj
	B = 0
	g1 = m.G1
	if g1 == 2 {
		goto S
	}
	b = l0
	F = l1
	A = l2
	bE = B
	ee = B
	ao = B
	R = B
	ef = B
	ab = B
	ac = B
	J = B
	aM = B
	ad = B
T:
	hj = m.G1
	if hj == 2 {
		goto U
	}
	h = B
V:
	hq = m.G1
	if hq == 0 {
		goto W
	}
	a0 = ee
	d = ef
X:
	hs = m.G1
	if hs == 0 {
		goto Y
	}
	cx = bE
	bF = a0
Z:
	ht = m.G1
	if bF != 0 {
		goto aa
	}
	eh = 1
ab:
	cy = 0
	hu = m.G1
	if base.B2i32(hu == cy)|base.B2i32(h == cy) != 0 {
		goto ac
	}
	ei = cy
ad:
	if ei != 0 {
		goto ae
	}
af:
	hw = m.G1
	if hw == 0 {
		goto ag
	}
	aN = cx
	a1 = bF
	i = aM
ah:
	hx = m.G1
	if a1 != 0 {
		goto ai
	}
	el = 1
aj:
	if el != 0 {
		goto ak
	}
al:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	e = a1
an:
	ij = m.G1
	if ij != 0 {
		goto ao
	}
	bM = base.B2i32(e == 0)
ap:
	ik = m.G1
	if ik == 0 {
		goto aq
	}
	bN = aN
	bO = bM
	cJ = R
	S = ab
	j = ac
	k = ad
ar:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 3) != 0 {
		goto as
	}
	g = cJ
at:
	i3 = m.G1
	if i3 != 0 {
		goto au
	}
	bR = base.B2i32(g&67108864 == 0)
av:
	i4 = m.G1
	if i4 == 0 {
		goto aw
	}
	a4 = bR
	bS = bO
ax:
	i5 = m.G1
	if bS != 0 {
		goto ay
	}
	eS = 1
az:
	if eS != 0 {
		goto aA
	}
	ay = a4
aB:
	jI = m.G1
	if jI == 0 {
		goto aC
	}
	bV = F
	aR = bS
	aS = J
aD:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 5) != 0 {
		goto aE
	}
	a7 = bV
aF:
	jM = m.G1
	if jM == 0 {
		goto aG
	}
	cX = a7
	cY = ay
	cZ = aR
	c0 = aS
aH:
	jN = m.G1
	if jN == 0 {
		goto aI
	}
	P = cX
	bW = A
	bX = cY
	aq = cZ
	T = S
	U = c0
aJ:
	jR = m.G1
	if jR == 0 {
		goto aK
	}
	ft = bW
	fu = bX
	fv = aq
aL:
	b0 = P
	ba = ft
	fw = fu
	fx = fv
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jY = m.G1
	if jY == 0 {
		goto aN
	}
	aT = fw
	b1 = fx
aO:
	jZ = m.G1
	if jZ == 0 {
		goto aP
	}
	c6 = b1
aQ:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(h == 6) != 0 {
		goto aR
	}
aS:
	bb = c6
x:
	j2 = m.G1
	if j2 == 0 {
		goto aT
	}
	c8 = b0
	c9 = ba
aU:
	j3 = m.G1
	if j3 == 0 {
		goto aV
	}
	da = c8
	db = c9
	dc = aT
	dd = bb
aW:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(h == 7) != 0 {
		goto aX
	}
aY:
	b2 = da
	K = db
	f = dc
	C = dd
	D = T
	E = U
h:
	j6 = m.G1
	if j6 == 0 {
		goto aZ
	}
	az = b2
a0:
	j8 = m.G1
	if j8 == 0 {
		goto a1
	}
	b3 = az
a2:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(h == 8) != 0 {
		goto a3
	}
a4:
	kb = m.G1
	if kb == 0 {
		goto a5
	}
	fB = b3
a6:
	kc = m.G1
	if kc == 0 {
		goto a7
	}
	bc = fB
a8:
	ke = m.G1
	if ke|bc == 0 {
		dk = bc
		af = b + 16
		goto y
	}
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(h == 9) != 0 {
		goto a9
	}
	ar = K
ba:
	kN = m.G1
	if kN == 0 {
		goto bb
	}
	dj = bc
bc:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(h == 10) != 0 {
		goto bd
	}
	fN = ar
be:
	dk = dj
	af = fN
y:
	kS = m.G1
	if kS == 0 {
		goto bf
	}
	b7 = dk
	Q = e
bg:
	kU = m.G1
	if kU == 0 {
		goto bh
	}
	dm = b7
bi:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(h == 11) != 0 {
		goto bj
	}
bk:
	dn = dm
z:
	kX = m.G1
	if kX == 0 {
		goto bl
	}
	b9 = dn
bm:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(h == 12) != 0 {
		goto bn
	}
bo:
	lV = m.G1
	if lV == 0 {
		aG = b9
		bq = af
		aH = f
		aI = Q
		aJ = C
		aK = D
		aL = E
		goto d
	}
	cf = b9
	aU = af
	V = f
	aB = Q
	W = C
	X = D
	Y = E
i:
	lW = m.G1
	if lW != 0 {
		goto bp
	}
	Z = base.B2i32(i != 2)
bq:
	lX = m.G1
	if lX != 0 {
		goto br
	}
	if Z != 0 {
		dO = aU
		dP = aB
		goto bs
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ga = base.B2i32(lY&64 == 0)
bt:
	lZ = m.G1
	if ga|lZ == 0 {
		as = b + 16
		goto A
	}
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(h == 13) != 0 {
		goto bu
	}
	aC = aU
bv:
	mB = m.G1
	if mB == 0 {
		goto bw
	}
bx:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(h == 14) != 0 {
		goto by
	}
	gl = aC
bz:
	as = gl
A:
	mH = m.G1
	if mH == 0 {
		goto bA
	}
	ck = aB
bB:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(h == 15) != 0 {
		goto bC
	}
bD:
	nw = m.G1
	if nw == 0 {
		aG = Z
		bq = as
		aH = V
		aI = ck
		aJ = W
		aK = X
		aL = Y
		goto d
	}
	dO = as
	dP = ck
bs:
	nx = m.G1
	if base.B2i32(nx == 0)&base.B2i32(j != 1) != 0 {
		aG = Z
		bq = dO
		aH = V
		aI = dP
		aJ = W
		aK = X
		aL = Y
		goto d
	}
	aV = Z
	aW = dO
	aX = V
	G = dP
	L = W
	N = X
	O = Y
c:
	ny = m.G1
	if ny == 0 {
		goto bE
	}
	dS = aV
	dT = aW
	cq = aX
	cr = G
	dU = L
	dV = N
	dW = O
bF:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(h == 16) != 0 {
		goto bG
	}
bH:
	aG = dS
	bq = dT
	aH = cq
	aI = cr
	aJ = dU
	aK = dV
	aL = dW
d:
	nD = m.G1
	if nD == 0 {
		goto bI
	}
	gD = b
	gE = bq
bJ:
	ag = gD
	ah = aG
	ai = gE
	aj = aH
	ak = aI
	al = aJ
	am = aK
	an = aL
b:
	nF = m.G1
	if nF == 0 {
		goto bK
	}
	gF = ai
bL:
	dY = ag
	dZ = ah
	cs = gF
	d0 = aj
	d1 = ak
	d2 = al
	d3 = h
	d4 = g
	ct = d
	d5 = am
	d6 = j
	d7 = an
	d8 = i
	d9 = k
B:
	nH = m.G1
	if nH == 0 {
		goto bM
	}
	aZ = dY
	br = dZ
	bs = cs
	bt = d0
	bu = d1
	bv = d2
	bw = d3
	bx = d4
	by = ct
	bz = d5
	bA = d6
	bB = d7
	bC = d8
	bD = d9
j:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(bw == 17) != 0 {
		goto bN
	}
bO:
	nK = m.G1
	if nK == 0 {
		goto bP
	}
	gG = aZ
	gH = br
	ea = bs
	gI = bt
	gJ = bu
	gK = bv
	gL = bw
	gM = bx
	gN = by
	gO = bz
	gP = bA
	gQ = bB
	gR = bC
	gS = bD
bQ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(gL == 18) != 0 {
		goto bR
	}
bS:
	og = m.G1
	if og == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 52
	g5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(H)))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(H)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(H)+24))
	hc = *(*int32)(unsafe.Add(a, uint32(H)+28))
	hd = *(*int32)(unsafe.Add(a, uint32(H)+32))
	he = *(*int32)(unsafe.Add(a, uint32(H)+36))
	hf = *(*int32)(unsafe.Add(a, uint32(H)+40))
	hg = *(*int32)(unsafe.Add(a, uint32(H)+44))
	hh = *(*int32)(unsafe.Add(a, uint32(H)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = g6
	F = hi
	A = g7
	bE = g8
	ee = g9
	ao = ha
	R = hb
	ef = hc
	ab = hd
	ac = he
	J = hf
	aM = hg
	ad = hh
	goto T
a:
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = z
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol + 4
	om = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = y
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 52
	m.StepsLeft = c
	return 0
U:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	h = hp
	goto V
W:
	hr = m.G0
	eg = hr - 16
	m.G0 = eg
	a0 = base.B2i32(b == 0)
	d = eg
	goto X
Y:
	if a0 != 0 {
		aZ = b
		br = F
		bs = A
		bt = bE
		bu = a0
		bv = ao
		bw = h
		bx = R
		by = d
		bz = ab
		bA = ac
		bB = J
		bC = aM
		bD = ad
		goto j
	}
	if b&3 != 0 {
		aZ = b
		br = F
		bs = A
		bt = bE
		bu = a0
		bv = ao
		bw = h
		bx = R
		by = d
		bz = ab
		bA = ac
		bB = J
		bC = aM
		bD = ad
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = cv & 2048
	if cw != 0 {
		aZ = b
		br = F
		bs = A
		bt = cw
		bu = cv
		bv = ao
		bw = h
		bx = R
		by = d
		bz = ab
		bA = ac
		bB = J
		bC = aM
		bD = ad
		goto j
	}
	cx = cw
	bF = base.B2i32(cv&16415 != 16389)
	goto Z
aa:
	eh = ht
	goto ab
ac:
	ei = eh
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn7533(m, b)
	a = m.M
	c = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		l = b
		n = F
		o = A
		p = cx
		q = bF
		r = ao
		s = R
		t = d
		u = ab
		v = ac
		w = J
		x = aM
		y = ad
		z = 0
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	ek = ej & 30
	aN = ej
	a1 = base.B2i32(ek != 2)
	i = ek
	goto ah
ai:
	el = hx
	goto aj
ak:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 1) != 0 {
		goto bU
	}
bV:
	goto al
bU:
	cz = 0
	hz = m.G1
	if hz == 2 {
		goto bW
	}
	at = b
	a2 = F
	em = cz
	en = cz
bX:
	hI = m.G1
	if hI == 2 {
		goto bY
	}
	bH = cz
bZ:
	hP = m.G1
	if hP == 0 {
		goto b0
	}
	cA = em
	aO = en
	g0 = 0
b1:
	hR = m.G1
	if hR == 0 {
		goto b2
	}
	cC = cA
b3:
	hS = m.G1
	es = 0
	if base.B2i32(hS == es)|base.B2i32(bH == es) != 0 {
		goto b4
	}
b5:
	bI = cC
k:
	hU = m.G1
	if hU == 0 {
		goto b6
	}
	et = bI
b7:
	hV = m.G1
	if hV == 0 {
		goto b8
	}
	bJ = a2
	bK = et
b9:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(bH == 1) != 0 {
		goto ca
	}
	cD = at
cb:
	h1 = m.G1
	if h1 == 0 {
		goto cc
	}
cd:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bH == 2) != 0 {
		goto ce
	}
cf:
	h4 = m.G1
	if h4 == 0 {
		goto cg
	}
C:
	ev = 1
	ie = m.G1
	if ie == ev {
		l = b
		n = F
		o = A
		p = aN
		q = a1
		r = ao
		s = R
		t = d
		u = ab
		v = ac
		w = J
		x = i
		y = ad
		z = ev
		goto a
	}
	goto bV
bW:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 16
	hD = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bG)))
	hF = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	at = hE
	a2 = hH
	em = hF
	en = hG
	goto bX
l:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = cH
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = cE
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = aO
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 16
	goto C
bY:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	bH = hO
	goto bZ
b0:
	hQ = m.G0
	eo = hQ - 16
	m.G0 = eo
	gZ = *(*int64)(unsafe.Add(a, uint32(at+80)))
	cA = base.B2i32(gZ != 0)
	aO = eo
	g0 = gZ
	goto b1
b2:
	if cA == 0 {
		goto ch
	}
	m.StepsLeft = c - 1
	er = Fn3369(m, g0)
	a = m.M
	c = m.StepsLeft
	if er != 0 {
		bI = er
		goto k
	}
ci:
	m.StepsLeft = c - 1
	cB = Fn7922(m, a2)
	a = m.M
	c = m.StepsLeft
	if cB != 0 {
		et = cB
		goto b7
	}
	cC = cB
	goto b3
ch:
	ep = *(*int32)(unsafe.Add(a, _consts[49]))
	if ep != 0 {
		bI = ep
		goto k
	}
	m.StepsLeft = c - 1
	eq = Fn6607(m)
	a = m.M
	c = m.StepsLeft
	if eq != 0 {
		bI = eq
		goto k
	}
	goto ci
b4:
	m.StepsLeft = c - 1
	Fn3370(m, at)
	a = m.M
	c = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		cE = at
		cF = a2
		cG = cC
		cH = 0
		goto l
	}
	goto b5
b6:
	m.G0 = aO + 16
	goto C
b8:
	hW = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = c - 1
	hX = Fn7899(m, a2)
	a = m.M
	c = m.StepsLeft
	bJ = hX
	bK = hW
	goto b9
ca:
	m.StepsLeft = c - 1
	hZ = Fn8397(m, at)
	a = m.M
	c = m.StepsLeft
	eu = 1
	h0 = m.G1
	if h0 == eu {
		cE = at
		cF = bJ
		cG = bK
		cH = eu
		goto l
	}
	cD = hZ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(aO))) = bJ
	goto cd
ce:
	m.StepsLeft = c - 1
	Fn3962(m, bK, 16974541, aO)
	a = m.M
	c = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		cE = cD
		cF = bJ
		cG = bK
		cH = 2
		goto l
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = c - 1
	ih = Fn8447(m, b)
	a = m.M
	c = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		l = b
		n = F
		o = A
		p = aN
		q = a1
		r = ao
		s = R
		t = d
		u = ab
		v = ac
		w = J
		x = i
		y = ad
		z = 2
		goto a
	}
	e = ih
	goto an
ao:
	bM = ao
	goto ap
aq:
	if bM != 0 {
		dY = b
		dZ = F
		cs = A
		d0 = aN
		d1 = e
		d2 = bM
		d3 = h
		d4 = R
		ct = d
		d5 = ab
		d6 = ac
		d7 = J
		d8 = i
		d9 = ad
		goto B
	}
	ew = e & 3
	if ew != 0 {
		cI = R
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP&31 != 26 {
		cI = aP
		goto m
	}
	if aP&127002 == 53274 {
		cI = aP
		goto m
	}
	ex = aP & 131072
	if ex != 0 {
		goto cj
	}
	ey = 1610612736
ck:
	eA = ex
	eB = aP
	eC = ey
cl:
	bN = d + 8
	bO = eA
	cJ = eB
	S = eC
	j = aN & 31
	k = ew
	goto ar
m:
	ez = e + 8
	il = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = ez
	eB = cI
	eC = il
	goto cl
cj:
	ey = 1879048193
	goto ck
as:
	in = m.G1
	if in == 2 {
		goto cm
	}
	ap = e
	eD = B
	eE = B
	a3 = F
	eF = B
	eG = B
	cK = bN
cn:
	iz = m.G1
	if iz == 2 {
		goto co
	}
	eH = B
cp:
	iG = m.G1
	if iG == 0 {
		goto cq
	}
	ae = eD
	cN = eF
	aQ = eG
cr:
	iJ = m.G1
	if iJ == 0 {
		goto cs
	}
	cO = eE
	cP = a3
	cQ = cN
ct:
	iL = m.G1
	eL = 0
	if base.B2i32(iL == eL)|base.B2i32(eH == eL) != 0 {
		goto cu
	}
	bP = ap
cv:
	iO = m.G1
	if iO == 0 {
		goto cw
	}
	eQ = ae
cx:
	bQ = eQ
n:
	iS = m.G1
	if iS == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i2 = m.G1
	if i2 == 1 {
		l = b
		n = F
		o = A
		p = bN
		q = e
		r = bO
		s = cJ
		t = d
		u = S
		v = j
		w = J
		x = i
		y = k
		z = 3
		goto a
	}
	g = eR
	goto at
cm:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 28
	ir = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(au)))
	it = *(*int32)(unsafe.Add(a, uint32(au)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(au)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(au)+24))
	ap = is
	eD = iv
	eE = iy
	a3 = it
	eF = iw
	eG = ix
	cK = iu
	goto cn
cz:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ap
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = cO
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 28
	eR = 0
	goto D
co:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	eH = iF
	goto cp
cq:
	iH = m.G0
	eI = iH - 16
	m.G0 = eI
	if ap == 0 {
		goto e
	}
	if ap&3 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cL&31 != 26 {
		goto e
	}
	if cL&127002 == 53274 {
		goto e
	}
	if cL&131072 != 0 {
		goto cA
	}
	eJ = 1610612736
cB:
	cM = eJ
cC:
	ae = cM
	cN = cM & 67108864
	aQ = eI
	goto cr
e:
	iI = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	cM = iI
	goto cC
cA:
	eJ = 1879048193
	goto cB
cs:
	if cN != 0 {
		bQ = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 0
	iK = *(*int32)(unsafe.Add(a, _consts[81]))
	if 174 < uint32(a3) {
		goto cD
	}
	eK = a3
cE:
	cO = aQ + 12
	cP = eK
	cQ = iK + ae&524287*20
	goto ct
cD:
	eK = int32(uint32(a3) >> 4)
	goto cE
cu:
	m.StepsLeft = c - 1
	iM = Fn7373(m, ap, cQ, cP, cO)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto cz
	}
	bP = iM
	goto cv
cw:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eM == 0 {
		goto cF
	}
	eN = *(*int32)(unsafe.Add(a, _consts[81]))
	iQ = base.I32_div_s(eM-eN, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cK))) = iQ
	if bP == 0 {
		goto cG
	}
	eO = eN
cH:
	iR = base.I32_div_s(bP-eO, int32(20))
	bQ = iR | ae&2079850496
	goto n
cG:
	if ae&268435456 != 0 {
		goto cI
	}
	eP = 67108864
cJ:
	eQ = ae&1677197312 | eP
	goto cx
cF:
	if bP == 0 {
		bQ = ae
		goto n
	}
	iP = *(*int32)(unsafe.Add(a, _consts[81]))
	eO = iP
	goto cH
cI:
	eP = 335544321
	goto cJ
cy:
	m.G0 = aQ + 16
	eR = bQ
	goto D
au:
	bR = bN
	goto av
aw:
	if bR != 0 {
		cX = F
		cY = bR
		cZ = bO
		c0 = J
		goto aH
	}
	a4 = e
	bS = S & 67108864
	goto ax
ay:
	eS = i5
	goto az
aA:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(h == 4) != 0 {
		goto cK
	}
	e6 = a4
cL:
	ay = e6
	goto aB
cK:
	eT = 0
	i7 = m.G1
	if i7 == 2 {
		goto cM
	}
	aw = b
	ax = a4
	cR = g
	cS = -1
	eU = eT
cN:
	jh = m.G1
	if jh == 2 {
		goto cO
	}
	cT = eT
cP:
	jo = m.G1
	if jo == 0 {
		goto cQ
	}
	cV = cS
	cW = eU
cR:
	js = m.G1
	e1 = 0
	if base.B2i32(js == e1)|base.B2i32(cT == e1) != 0 {
		goto cS
	}
	bU = aw
cT:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(cT == 1) != 0 {
		goto cU
	}
cV:
	jx = m.G1
	if jx == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jH = m.G1
	if jH == 1 {
		l = b
		n = F
		o = A
		p = a4
		q = e
		r = bS
		s = g
		t = d
		u = S
		v = j
		w = J
		x = i
		y = k
		z = 4
		goto a
	}
	e6 = e5
	goto cL
cM:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 20
	jb = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(a5)))
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	je = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aw = jc
	ax = jg
	cR = jd
	cS = je
	eU = jf
	goto cN
F:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = e4
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = e3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = cW
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	e5 = 0
	goto E
cO:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	cT = jn
	goto cP
cQ:
	eV = 0
	if ax != 0 {
		goto cX
	}
	eY = eV
cY:
	eZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eZ&256 == 0 {
		bT = eV
		goto o
	}
	e0 = 1
	if aw == 0 {
		bT = e0
		goto o
	}
	if aw&3 != 0 {
		bT = e0
		goto o
	}
	bT = base.B2i32(eZ&30 != 2)
o:
	cV = cS + eY
	cW = bT
	goto cR
cX:
	jp = *(*int32)(unsafe.Add(a, _consts[81]))
	if ax&3 != 0 {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cU&31 != 26 {
		goto p
	}
	if cU&127002 == 53274 {
		goto p
	}
	if cU&131072 != 0 {
		goto cZ
	}
	eW = 1610612736
c0:
	eX = eW
c1:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jp+eX&524287*20+16))))
	eY = jr
	goto cY
p:
	jq = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	eX = jq
	goto c1
cZ:
	eW = 1879048193
	goto c0
cS:
	m.StepsLeft = c - 1
	jt = Fn4926(m, aw, cR, cV, cW)
	a = m.M
	c = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		e3 = aw
		e4 = 0
		goto F
	}
	bU = jt
	goto cT
cU:
	m.StepsLeft = c - 1
	Fn8462(m, ax, 4645, bU, 0)
	a = m.M
	c = m.StepsLeft
	e2 = 1
	jw = m.G1
	if jw == e2 {
		e3 = bU
		e4 = e2
		goto F
	}
	goto cV
cW:
	e5 = bU
	goto E
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if ay != 0 {
		goto c2
	}
	e7 = 0
c3:
	bV = d + 12
	aR = d + 4
	aS = e7
	goto aD
c2:
	e7 = ay + 12
	goto c3
aE:
	m.StepsLeft = c - 1
	jK = Fn7444(m, aS, aR, bV)
	a = m.M
	c = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		l = b
		n = bV
		o = A
		p = ay
		q = e
		r = aR
		s = g
		t = d
		u = S
		v = j
		w = aS
		x = i
		y = k
		z = 5
		goto a
	}
	a7 = jK
	goto aF
aG:
	if a7 != 0 {
		b2 = a7
		K = A
		f = ay
		C = aR
		D = S
		E = aS
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	b2 = a7
	K = A
	f = ay
	C = aR
	D = S
	E = aS
	goto h
aI:
	if g == S {
		dY = b
		dZ = cX
		cs = A
		d0 = cY
		d1 = e
		d2 = cZ
		d3 = h
		d4 = g
		ct = d
		d5 = S
		d6 = j
		d7 = c0
		d8 = i
		d9 = k
		goto B
	}
	e8 = 0
	e9 = e + 12
	fa = *(*int32)(unsafe.Add(a, _consts[81]))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fb = 524287
	fc = 20
	fd = 16
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(fa+jO&fb*fc+fd))))
	fe = (jP - 1) & 255
	ff = e9 + fe<<2
	jQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jQ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(fa+g&fb*fc+fd))))
	P = fg
	bW = base.B2i32(fg == e8)
	bX = e8
	aq = ff
	T = fe
	U = e9
	goto aJ
aK:
	if bW != 0 {
		da = P
		db = bW
		dc = bX
		dd = aq
		goto aW
	}
	c1 = P - T
	if 1073741824 <= uint32(c1) {
		gG = b
		gH = P
		ea = c1
		gI = bX
		gJ = e
		gK = aq
		gL = h
		gM = g
		gN = d
		gO = T
		gP = j
		gQ = U
		gR = i
		gS = k
		goto bQ
	}
	fh = c1 << 2
	if fh != 0 {
		goto c4
	}
c5:
	if k != 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY&31 != 26 {
		goto q
	}
	if bY&127002 == 53274 {
		goto q
	}
	fi = 0
	c2 = base.B2i32(g&268435456 == fi)
	if c2 == fi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY & -131078
	bZ = c2
	a8 = aq
G:
	jT = base.B2i32(j != 1)
	if j != 1 {
		cf = P
		aU = jT
		V = bZ
		aB = e
		W = a8
		X = T
		Y = U
		goto i
	}
	jU = base.B2i32(b == e)
	if b == e {
		cf = P
		aU = jU
		V = bZ
		aB = e
		W = a8
		X = T
		Y = U
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	jV = base.B2i32(a9&31 != 26)
	if a9&31 != 26 {
		fo = jV
		goto H
	}
	fm = base.B2i32(a9&127002 == 53274)
	if a9&127002 == 53274 {
		fo = fm
		goto H
	}
	if a9&131072 != 0 {
		goto c7
	}
	fn = 1610612736
c8:
	fp = fm
	c3 = fn
c9:
	jX = base.B2i32(int32(uint32(c3)>>19)&127 != P)
	if int32(uint32(c3)>>19)&127 != P {
		aV = P
		aW = jX
		aX = fp
		G = e
		L = a8
		N = T
		O = U
		goto c
	}
	fq = b + 12
	c4 = P << 2
	fr = 0
	fs = base.B2i32(c4 == fr)
	if fs == fr {
		goto da
	}
db:
	ft = fq
	fu = c4
	fv = fs
	goto aL
c4:
	base.MemoryCopy(m, aq, aq+4, fh)
	goto c5
q:
	fj = e + 8
	jS = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = jS & 1677197312
	fl = fk | g&-1744306177
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl
	bZ = fl
	a8 = fk
	goto G
c6:
	*(*int32)(unsafe.Add(a, uint32(e))) = bY | 131072
	bZ = c2
	a8 = aq
	goto G
H:
	jW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fp = fo
	c3 = jW
	goto c9
c7:
	fn = 1879048193
	goto c8
da:
	base.MemoryCopy(m, fq, U, c4)
	goto db
aN:
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	aT = fy
	b1 = base.B2i32(fy == 0)
	goto aO
aP:
	if b1 != 0 {
		bb = b1
		goto x
	}
	c5 = aT & 3
	if c5 != 0 {
		bb = c5
		goto x
	}
	c6 = c5
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn4436(m, b, aT)
	a = m.M
	c = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		l = b
		n = b0
		o = ba
		p = aT
		q = e
		r = c6
		s = g
		t = d
		u = T
		v = j
		w = U
		x = i
		y = k
		z = 6
		goto a
	}
	goto aS
aT:
	fz = ba + 4
	c7 = b0 - 1
	if c7 != 0 {
		b0 = c7
		ba = fz
		fw = aT
		fx = bb
		goto aM
	}
	c8 = c7
	c9 = fz
	goto aU
aV:
	b2 = c8
	K = c9
	f = 0
	C = bb
	D = T
	E = U
	goto h
aX:
	m.StepsLeft = c - 1
	Fn8449(m, b)
	a = m.M
	c = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		l = b
		n = da
		o = db
		p = dc
		q = e
		r = dd
		s = g
		t = d
		u = T
		v = j
		w = U
		x = i
		y = k
		z = 7
		goto a
	}
	goto aY
aZ:
	j7 = base.B2i32(f == e)
	if f == e {
		cf = j7
		aU = K
		V = f
		aB = e
		W = C
		X = D
		Y = E
		goto i
	}
	az = j - 1
	goto a0
a1:
	switch az {
	case 0:
	case 1, 2:
		fB = az
		goto a6
	default:
		dS = az
		dT = K
		cq = f
		cr = e
		dU = C
		dV = D
		dW = E
		goto bF
	}
	if f == 0 {
		goto dc
	}
	if b == f {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	fA = 0
	de = base.B2i32(f&3 == fA)
	if de == fA {
		goto de
	}
	b3 = de
	goto a2
dc:
	aV = az
	aW = K
	aX = f
	G = f
	L = C
	N = D
	O = E
	goto c
dd:
	aV = az
	aW = K
	aX = f
	G = f
	L = C
	N = D
	O = E
	goto c
de:
	aV = de
	aW = K
	aX = f
	G = f
	L = C
	N = D
	O = E
	goto c
a3:
	m.StepsLeft = c - 1
	Fn4436(m, b, f)
	a = m.M
	c = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		l = b
		n = b3
		o = K
		p = f
		q = e
		r = C
		s = g
		t = d
		u = D
		v = j
		w = E
		x = i
		y = k
		z = 8
		goto a
	}
	goto a4
a5:
	aV = b3
	aW = K
	aX = f
	G = f
	L = C
	N = D
	O = E
	goto c
a7:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bc = base.B2i32(kd&64 == 0)
	goto a8
a9:
	df = 0
	kg = m.G1
	if kg == 2 {
		goto df
	}
	fD = df
	fE = df
dg:
	kn = m.G1
	if kn == 2 {
		goto dh
	}
	fF = df
di:
	ku = m.G1
	if ku == 0 {
		goto dj
	}
	b4 = fD
	b5 = fE
dk:
	kx = m.G1
	if kx == 0 {
		goto dl
	}
	b6 = b4
dm:
	kz = m.G1
	fI = 0
	if base.B2i32(kz == fI)|base.B2i32(fF == fI) != 0 {
		goto dn
	}
	fJ = b6
do:
	dg = fJ
I:
	kC = m.G1
	if kC == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kM = m.G1
	if kM == 1 {
		l = b
		n = bc
		o = K
		p = f
		q = e
		r = C
		s = g
		t = d
		u = D
		v = j
		w = E
		x = i
		y = k
		z = 9
		goto a
	}
	ar = fL
	goto ba
df:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 8
	kk = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(fC)))
	km = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = kl
	fE = km
	goto dg
dq:
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = 0
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 4
	kI = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = b6
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = b5
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + 8
	fL = 0
	goto J
dh:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	fF = kt
	goto di
dj:
	kv = m.G0
	fG = kv - 16
	m.G0 = fG
	kw = *(*int32)(unsafe.Add(a, _consts[82]))
	b4 = kw
	b5 = fG
	goto dk
dl:
	if b4 == 0 {
		goto dr
	}
	ky = *(*int32)(unsafe.Add(a, _consts[83]))
	if ky == 0 {
		dg = b4
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = fH
	b6 = fH
	goto dm
dr:
	dg = 18715472
	goto I
dn:
	m.StepsLeft = c - 1
	kA = Fn8833(m, b6)
	a = m.M
	c = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		goto dq
	}
	fJ = kA
	goto do
dp:
	m.G0 = b5 + 16
	fL = dg
	goto J
bb:
	kO = base.B2i32(ar == 0)
	if ar == 0 {
		di = kO
		goto r
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ar+72))))
	if fM != 0 {
		di = fM
		goto r
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ar+73))))
	if dh != 0 {
		di = dh
		goto r
	}
	dk = dh
	af = b + 16
	goto y
r:
	dj = di
	goto bc
bd:
	m.StepsLeft = c - 1
	kQ = Fn3361(m, b, ar)
	a = m.M
	c = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		l = b
		n = dj
		o = ar
		p = f
		q = e
		r = C
		s = g
		t = d
		u = D
		v = j
		w = E
		x = i
		y = k
		z = 10
		goto a
	}
	fN = kQ
	goto be
bf:
	fO = af + 8
	kT = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = f
	b7 = base.B2i32(f == 0)
	Q = kT
	goto bg
bh:
	if b7 != 0 {
		dn = b7
		goto z
	}
	dl = f & 3
	if dl != 0 {
		dn = dl
		goto z
	}
	dm = dl
	goto bi
bj:
	m.StepsLeft = c - 1
	Fn4436(m, b, f)
	a = m.M
	c = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		l = b
		n = dm
		o = af
		p = f
		q = Q
		r = C
		s = g
		t = d
		u = D
		v = j
		w = E
		x = i
		y = k
		z = 11
		goto a
	}
	goto bk
bl:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(af+12))) = do
	kY = base.B2i32(Q == do)
	if Q == do {
		dt = kY
		goto K
	}
	fP = base.B2i32(f == Q)
	if f == Q {
		dt = fP
		goto K
	}
	dp = 0
	kZ = m.G0
	dq = kZ - 16
	m.G0 = dq
	fQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if fQ == dp {
		goto ds
	}
	b8 = fQ
dt:
	if b8 != 0 {
		goto du
	}
dv:
	ds = b8
L:
	m.StepsLeft = c - 1
	k2 = Fn4417(m, ds)
	a = m.M
	c = m.StepsLeft
	fS = k2
dw:
	bd = *(*int32)(unsafe.Add(a, uint32(Q&-65536)))
	k4 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if k4 != 0 {
		goto dx
	}
dy:
	oq = *(*int64)(unsafe.Add(a, uint32(bd+8)))
	k6 = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	fT = base.I32_wrap_i64(int64(uint64(oq*base.I64_extend_i32_u(Q-k6)) >> 48))
	fU = int32(1) << (uint(fT) % 32)
	fV = bd + int32(uint32(fT)>>3)&8188 + 1596
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fU&fW == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW & int32(int64(fU)^int64(int32(-1)))
	k7 = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	fX = k7 + 512
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if fY == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY - 1
s:
	m.G0 = dq + 16
	dt = fP
K:
	b9 = dt
	goto bm
dz:
	k3 = *(*int32)(unsafe.Add(a, uint32(b8+328)))
	fS = k3
	goto dw
ds:
	dr = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = dr
	if dr == 0 {
		ds = dp
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dr+28)))
	if fR == 0 {
		ds = dp
		goto L
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(fR+12)))
	b8 = k0
	goto dt
du:
	k1 = *(*int32)(unsafe.Add(a, _consts[52]))
	if k1 == 0 {
		goto dz
	}
	goto dv
dx:
	k5 = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	if k5 != fS {
		goto s
	}
	goto dy
bn:
	be = 0
	k9 = m.G1
	if k9 == 2 {
		goto dA
	}
	du = b
	bg = af
	fZ = be
	f0 = be
	f1 = be
dB:
	lj = m.G1
	if lj == 2 {
		goto dC
	}
	ca = be
dD:
	lq = m.G1
	if lq == 0 {
		goto dE
	}
	aA = fZ
	dv = f0
dF:
	lt = m.G1
	if lt == 0 {
		goto dG
	}
	dy = dv
	cb = f1
	f4 = be
dH:
	lw = m.G1
	if lw == 0 {
		goto dI
	}
	cc = dy
	bi = cb
dJ:
	lx = m.G1
	f5 = 0
	if base.B2i32(lx == f5)|base.B2i32(ca == f5) != 0 {
		goto dK
	}
	dz = cc
dL:
	lA = m.G1
	if lA == 0 {
		f8 = dz
		f9 = bi
		goto dM
	}
	cd = dz
	f6 = bi
dN:
	lB = m.G1
	if lB != 0 {
		goto dO
	}
	ce = aA + 15
dP:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(ca == 1) != 0 {
		goto dQ
	}
dR:
	f8 = cd
	f9 = ce
dM:
	lF = m.G1
	if lF == 0 {
		goto dS
	}
dT:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(ca == 2) != 0 {
		goto dU
	}
f:
	lK = m.G1
	if lK == 0 {
		goto dV
	}
M:
	lU = m.G1
	if lU == 1 {
		l = b
		n = b9
		o = af
		p = f
		q = Q
		r = C
		s = g
		t = d
		u = D
		v = j
		w = E
		x = i
		y = k
		z = 12
		goto a
	}
	goto bo
dA:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 20
	ld = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(bf)))
	lf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	li = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	du = le
	bg = lf
	fZ = li
	f0 = lg
	f1 = lh
	goto dB
t:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = dC
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = du
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = aA
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 20
	goto M
dC:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	ca = lp
	goto dD
dE:
	lr = m.G0
	f2 = lr - 16
	m.G0 = f2
	ls = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	aA = f2
	dv = ls
	goto dF
dG:
	if dv != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if bh == 0 {
		goto f
	}
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+15)) = uint8(lu)
	if bh&3 != 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dw&31 != 26 {
		goto u
	}
	if dw&127002 == 53274 {
		goto u
	}
	if dw&131072 != 0 {
		goto dW
	}
	f3 = 1610612736
dX:
	dx = f3
dY:
	dy = dx
	cb = bh
	f4 = base.B2i32(dx&67108864 == 0)
	goto dH
u:
	lv = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	dx = lv
	goto dY
dW:
	f3 = 1879048193
	goto dX
dI:
	if f4 != 0 {
		cd = dy
		f6 = cb
		goto dN
	}
	cc = cb + 12
	bi = aA + 15
	goto dJ
dK:
	m.StepsLeft = c - 1
	ly = Fn7449(m, cc, 4643, bi)
	a = m.M
	c = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		dA = cc
		dB = bi
		dC = 0
		goto t
	}
	dz = ly
	goto dL
dO:
	ce = f6
	goto dP
dQ:
	m.StepsLeft = c - 1
	lD = Fn7381(m, cd, 4644, ce)
	a = m.M
	c = m.StepsLeft
	f7 = 1
	lE = m.G1
	if lE == f7 {
		dA = cd
		dB = ce
		dC = f7
		goto t
	}
	goto dR
dS:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+15)))
	if lG != 1 {
		goto f
	}
	goto dT
dU:
	m.StepsLeft = c - 1
	lI = Fn8439(m, du, bg)
	a = m.M
	c = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		dA = f8
		dB = f9
		dC = 2
		goto t
	}
	goto f
dV:
	m.G0 = aA + 16
	goto M
bp:
	Z = cf
	goto bq
br:
	ga = Z
	goto bt
bu:
	dD = 0
	l4 = m.G1
	if l4 == 2 {
		goto dZ
	}
	gc = dD
	gd = dD
d0:
	mb = m.G1
	if mb == 2 {
		goto d1
	}
	ge = dD
d2:
	mi = m.G1
	if mi == 0 {
		goto d3
	}
	cg = gc
	ch = gd
d4:
	ml = m.G1
	if ml == 0 {
		goto d5
	}
	ci = cg
d6:
	mn = m.G1
	gh = 0
	if base.B2i32(mn == gh)|base.B2i32(ge == gh) != 0 {
		goto d7
	}
	gi = ci
d8:
	dE = gi
N:
	mq = m.G1
	if mq == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	mA = m.G1
	if mA == 1 {
		l = b
		n = Z
		o = aU
		p = V
		q = aB
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 13
		goto a
	}
	aC = gk
	goto bv
dZ:
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 - 8
	l8 = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	ma = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = l9
	gd = ma
	goto d0
ea:
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = 0
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 4
	mw = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ci
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = ch
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 8
	gk = 0
	goto O
d1:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 4
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	ge = mh
	goto d2
d3:
	mj = m.G0
	gf = mj - 16
	m.G0 = gf
	mk = *(*int32)(unsafe.Add(a, _consts[82]))
	cg = mk
	ch = gf
	goto d4
d5:
	if cg == 0 {
		goto eb
	}
	mm = *(*int32)(unsafe.Add(a, _consts[83]))
	if mm == 0 {
		dE = cg
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = gg
	ci = gg
	goto d6
eb:
	dE = 18715472
	goto N
d7:
	m.StepsLeft = c - 1
	mo = Fn8833(m, ci)
	a = m.M
	c = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		goto ea
	}
	gi = mo
	goto d8
d9:
	m.G0 = ch + 16
	gk = dE
	goto O
bw:
	if aC == 0 {
		goto P
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aC+72))))
	if mC != 0 {
		goto P
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+73))))
	if mD == 0 {
		as = b + 16
		goto A
	}
P:
	goto bx
by:
	m.StepsLeft = c - 1
	mF = Fn3361(m, b, aC)
	a = m.M
	c = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		l = b
		n = Z
		o = aC
		p = V
		q = aB
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 14
		goto a
	}
	gl = mF
	goto bz
bA:
	cj = as + 12
	mI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if mI == 0 {
		aG = Z
		bq = as
		aH = V
		aI = cj
		aJ = W
		aK = X
		aL = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = cj
	goto bB
bC:
	bk = 0
	mK = m.G1
	if mK == 2 {
		goto ec
	}
	dF = b
	bm = as
	gm = bk
	gn = bk
	gp = bk
ed:
	mU = m.G1
	if mU == 2 {
		goto ee
	}
	cl = bk
ef:
	m1 = m.G1
	if m1 == 0 {
		goto eg
	}
	aD = gm
	dG = gn
eh:
	m4 = m.G1
	if m4 == 0 {
		goto ei
	}
	dJ = dG
	cm = gp
	gs = bk
ej:
	m7 = m.G1
	if m7 == 0 {
		goto ek
	}
	cn = dJ
	bo = cm
el:
	m8 = m.G1
	gt = 0
	if base.B2i32(m8 == gt)|base.B2i32(cl == gt) != 0 {
		goto em
	}
	dK = cn
en:
	nb = m.G1
	if nb == 0 {
		gw = dK
		gx = bo
		goto eo
	}
	co = dK
	gu = bo
ep:
	nc = m.G1
	if nc != 0 {
		goto eq
	}
	cp = aD + 15
er:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(cl == 1) != 0 {
		goto es
	}
et:
	gw = co
	gx = cp
eo:
	ng = m.G1
	if ng == 0 {
		goto eu
	}
ev:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(cl == 2) != 0 {
		goto ew
	}
g:
	nl = m.G1
	if nl == 0 {
		goto ex
	}
Q:
	nv = m.G1
	if nv == 1 {
		l = b
		n = Z
		o = as
		p = V
		q = ck
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 15
		goto a
	}
	goto bD
ec:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 20
	mO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = *(*int32)(unsafe.Add(a, uint32(bl)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	mS = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	dF = mP
	bm = mQ
	gm = mT
	gn = mR
	gp = mS
	goto ed
v:
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = dN
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 4
	nr = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dF
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = aD
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 20
	goto Q
ee:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 4
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	cl = m0
	goto ef
eg:
	m2 = m.G0
	gq = m2 - 16
	m.G0 = gq
	m3 = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	aD = gq
	dG = m3
	goto eh
ei:
	if dG != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if bn == 0 {
		goto g
	}
	m5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+15)) = uint8(m5)
	if bn&3 != 0 {
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dH&31 != 26 {
		goto w
	}
	if dH&127002 == 53274 {
		goto w
	}
	if dH&131072 != 0 {
		goto ey
	}
	gr = 1610612736
ez:
	dI = gr
eA:
	dJ = dI
	cm = bn
	gs = base.B2i32(dI&67108864 == 0)
	goto ej
w:
	m6 = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	dI = m6
	goto eA
ey:
	gr = 1879048193
	goto ez
ek:
	if gs != 0 {
		co = dJ
		gu = cm
		goto ep
	}
	cn = cm + 12
	bo = aD + 15
	goto el
em:
	m.StepsLeft = c - 1
	m9 = Fn7449(m, cn, 4643, bo)
	a = m.M
	c = m.StepsLeft
	na = m.G1
	if na == 1 {
		dL = cn
		dM = bo
		dN = 0
		goto v
	}
	dK = m9
	goto en
eq:
	cp = gu
	goto er
es:
	m.StepsLeft = c - 1
	ne = Fn7381(m, co, 4644, cp)
	a = m.M
	c = m.StepsLeft
	gv = 1
	nf = m.G1
	if nf == gv {
		dL = co
		dM = cp
		dN = gv
		goto v
	}
	goto et
eu:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+15)))
	if nh != 1 {
		goto g
	}
	goto ev
ew:
	m.StepsLeft = c - 1
	nj = Fn8439(m, dF, bm)
	a = m.M
	c = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		dL = gw
		dM = gx
		dN = 2
		goto v
	}
	goto g
ex:
	m.G0 = aD + 16
	goto Q
bE:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = base.B2i32(aa&31 != 26)
	aF = aE | base.B2i32(aa&127002 == 53274)
	gy = 0
	if base.B2i32(G != gy)&base.B2i32(b != G) == gy {
		goto eB
	}
	if aF == 0 {
		goto eC
	}
	gA = g & -1677197313
	dR = b + 8
	nA = *(*int32)(unsafe.Add(a, uint32(dR)))
	gB = gA | nA&66584576 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(dR))) = gB
	ag = dR
	ah = gB
	ai = gA
	aj = aE
	ak = G
	al = L
	am = N
	an = O
	goto b
eB:
	if aF != 0 {
		dQ = b + 8
		nz = *(*int32)(unsafe.Add(a, uint32(dQ)))
		gz = nz & 66584576
		*(*int32)(unsafe.Add(a, uint32(dQ))) = gz | g&-1677197313
		ag = dQ
		ah = aF
		ai = gz
		aj = aE
		ak = G
		al = L
		am = N
		an = O
		goto b
	}
	if g&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = aa & -131078
		ag = b
		ah = aF
		ai = aa
		aj = aE
		ak = G
		al = L
		am = N
		an = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa | 131072
	ag = b
	ah = aF
	ai = aa
	aj = aE
	ak = G
	al = L
	am = N
	an = O
	goto b
eC:
	if g&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = aa & -131078
		ag = b
		ah = aF
		ai = aa
		aj = aE
		ak = G
		al = L
		am = N
		an = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa | 131072
	ag = b
	ah = aF
	ai = aa
	aj = aE
	ak = G
	al = L
	am = N
	an = O
	goto b
bG:
	m.StepsLeft = c - 1
	Fn8452(m, b, cq, cr)
	a = m.M
	c = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		l = b
		n = dS
		o = dT
		p = cq
		q = cr
		r = dU
		s = g
		t = d
		u = dV
		v = j
		w = dW
		x = i
		y = k
		z = 16
		goto a
	}
	goto bH
bI:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY&31 != 26 {
		goto R
	}
	if aY&127002 == 53274 {
		goto R
	}
	if g&268435456 != 0 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aY & -131078
	ag = b
	ah = aG
	ai = aY
	aj = aH
	ak = aI
	al = aJ
	am = aK
	an = aL
	goto b
R:
	dX = b + 8
	nE = *(*int32)(unsafe.Add(a, uint32(dX)))
	gC = nE & 1677197312
	*(*int32)(unsafe.Add(a, uint32(dX))) = gC | g&-1677197313
	gD = dX
	gE = gC
	goto bJ
eD:
	*(*int32)(unsafe.Add(a, uint32(b))) = aY | 131072
	ag = b
	ah = aG
	ai = aY
	aj = aH
	ak = aI
	al = aJ
	am = aK
	an = aL
	goto b
bK:
	nG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gF = nG
	goto bL
bM:
	m.G0 = ct + 16
	m.StepsLeft = c
	return cs
bN:
	m.StepsLeft = c - 1
	Fn4072(m, aZ)
	a = m.M
	c = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		l = aZ
		n = br
		o = bs
		p = bt
		q = bu
		r = bv
		s = bx
		t = by
		u = bz
		v = bA
		w = bB
		x = bC
		y = bD
		z = 17
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	gT = 0
	nM = m.G1
	if nM == 2 {
		goto eE
	}
	eb = 4
	gV = gT
eF:
	nT = m.G1
	if nT == 2 {
		goto eG
	}
	gW = gT
eH:
	n0 = m.G1
	if n0 == 0 {
		goto eI
	}
	ec = eb
	ed = gV
eJ:
	n3 = m.G1
	gX = 0
	if base.B2i32(n3 == gX)|base.B2i32(gW == gX) != 0 {
		goto eK
	}
eL:
	n5 = m.G1
	if n5 == 0 {
		goto eM
	}
eN:
	of = m.G1
	if of == 1 {
		l = gG
		n = gH
		o = ea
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
		z = 18
		goto a
	}
	goto bS
eE:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 8
	nQ = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(gU)))
	nS = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	eb = nR
	gV = nS
	goto eF
eO:
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = 0
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 4
	ob = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = ec
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = ed
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe + 8
	goto eN
eG:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	gW = nZ
	goto eH
eI:
	n1 = m.G0
	cu = n1 - 16
	m.G0 = cu
	*(*int32)(unsafe.Add(a, uint32(cu))) = eb
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ea
	n2 = *(*int32)(unsafe.Add(a, _consts[48]))
	ec = n2
	ed = cu
	goto eJ
eK:
	m.StepsLeft = c - 1
	Fn3962(m, ec, 16957968, ed)
	a = m.M
	c = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		goto eO
	}
	goto eL
eM:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i0, i1, i2, i3, i4, A, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, d, r, eB, bk, aE, eC, z, E, f, g, jf, jg, jh, ji, jj int32
	var jk, jl, e, jm, jn, eD, aF, jo, cO, eE, cP, eF, jp, bl, jq, cQ int32
	var jr, js, bm, bn, jt, ju, jv, jw, jx, bo, jy, jz, eG, jA, ak, cR int32
	var c, jB, jC, bp, jD, bq, jE, eH, aG, jF, jG, jH, jI, jJ, br, jK int32
	var jL, jM, jN, bs, eI, eJ, eK, jO, jP, jQ, jR, jS, jT, jU, eL, jV int32
	var jW, cS, eM, eN, eO, eP, eQ, jX, bt, jY, eR, bu, eS, bv, jZ, eT int32
	var j0, eU, eV, eW, eX, eY, j1, cT, cU, j2, eZ, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, bw, kb, kc, kd, ke, e0, kf, kg, kh, bx, ki, cV, e1 int32
	var kj, e2, u, aH, by, kk, e3, kl, cW, km, kn, ko, kp, kq, e4, kr int32
	var ks, e5, e6, kt, ku, kv, kw, kx, ky, kz, e7, kA, kB, e8, kC, bz int32
	var bA, kD, kE, e9, bB, kF, fa, kG, kH, fb, cX, kI, kJ, kK, kL, kM int32
	var kN, kO, fc, kP, kQ, kR, fd, fe, kS, F, kT, kU, ff, fg, fh, cY int32
	var cZ, c0, c1, kV, kW, kX, fi, c2, bC, aa, kY, bD, c3, kZ, al, k0 int32
	var aI, k1, k2, k3, fj, k4, k5, fk, k6, bE, bF, fl, k7, fm, k8, k9 int32
	var fn, la, c4, fo, fp, lb, fq, lc, ld, bG, c5, le, am, lf, aJ, lg int32
	var lh, li, fr, lj, lk, fs, ll, bH, bI, ft, lm, fu, ln, lo, fv, lp int32
	var c6, fw, fx, lq, fy, lr, ls, lt, bJ, aK, lu, fz, lv, c7, lw, lx int32
	var ly, lz, lA, fA, lB, lC, fB, fC, lD, lE, lF, lG, lH, lI, lJ, fD int32
	var lK, lL, fE, lM, bK, bL, lN, lO, fF, bM, lP, fG, lQ, lR, fH, c8 int32
	var lS, lT, lU, lV, lW, lX, lY, fI, lZ, l2, l3, fJ, l4, G, l5, l6 int32
	var fK, fL, fM, c9, da, db, dc, l7, l8, l9, fN, bN, dd, de, ma, mb int32
	var mc, bO, Q, ab, md, fO, me, df, mf, mg, mh, mi, mj, fP, mk, ml int32
	var fQ, fR, mm, mn, mo, mp, mq, mr, ms, fS, mt, mu, fT, mv, bP, bQ int32
	var mw, mx, fU, bR, my, fV, mz, mA, fW, dg, mB, mC, mD, mE, mF, mG int32
	var mH, fX, mI, mJ, mK, fY, mL, H, mM, mN, fZ, f0, f1, dh, di, dj int32
	var dk, mO, mP, mQ, f2, aL, aM, aN, mR, bS, mS, mT, mU, mV, mW, aO int32
	var mX, mY, mZ, m0, m1, dl, bT, an, f3, f4, m2, m3, m4, m5, m6, m7 int32
	var m8, dm, m9, na, f5, f6, dn, ao, bU, nb, nc, nd, f7, ne, f8, nf int32
	var f9, ng, nh, R, ni, nj, do, nk, ga, nl, nm, gb, gc, nn, no, np int32
	var gd, ge, gf, nq, nr, ns, nt, nu, nv, aP, nw, nx, ny, nz, nA, gg int32
	var nB, dp, nC, bV, nD, nE, nF, nG, nH, aQ, nI, nJ, nK, nL, nM, dq int32
	var bW, ap, gh, gi, nN, nO, nP, nQ, nR, nS, nT, dr, nU, nV, gj, gk int32
	var ds, aq, bX, nW, nX, nY, gl, nZ, gm, n0, gn, n1, n2, S, n3, n4 int32
	var dt, n5, gp, n6, n7, gq, gr, n8, n9, oa, gs, gt, gu, ob, oc, od int32
	var oe, of, og, aR, oh, oi, oj, ok, ol, du, T, y, w, x, om, bY int32
	var on, oo, op, ar, oq, bZ, or, os, b0, ot, gv, ou, ac, aS, ov, ow int32
	var dv, ox, oy, oz, oA, oB, gw, oC, oD, gx, gy, oE, oF, oG, oH, oI int32
	var oJ, oK, gz, oL, oM, gA, oN, b1, b2, oO, oP, gB, b3, oQ, gC, oR int32
	var oS, gD, dw, oT, oU, oV, oW, oX, oY, oZ, gE, o0, o1, o2, gF, o3 int32
	var I, o4, o5, gG, dx, dy, dz, o6, o7, o8, gH, dA, as, b4, o9, aT int32
	var pa, gI, dB, gJ, pb, pc, dC, dD, b5, gK, gL, gM, gN, gO, dE, gP int32
	var gQ, gR, dF, gS, dG, gT, gU, pd, b6, pe, b7, gV, gW, gX, s, gY int32
	var gZ, pf, aU, pg, ph, g0, g1, pi, pj, t, dH, b8, pk, g2, pl, g3 int32
	var pm, dI, b9, pn, g4, dJ, po, dK, pp, pq, pr, ps, pt, g5, pu, pv int32
	var g6, g7, pw, px, py, pz, pA, pB, pC, g8, pD, pE, g9, pF, ca, cb int32
	var pG, pH, ha, cc, pI, hb, pJ, pK, hc, dL, pL, pM, pN, pO, pP, pQ int32
	var pR, hd, pS, pT, pU, he, pV, J, pW, pX, pY, pZ, hf, at, cd, p0 int32
	var ce, p1, p2, cf, aV, aW, p3, p4, p5, cg, p6, hg, p7, hh, hi, au int32
	var ch, ci, cj, p8, hj, hk, hl, hm, dM, dN, dO, ck, p9, hn, qa, ho int32
	var hp, dP, ad, U, B, qb, hq, qc, qd, dQ, qe, cl, qf, qg, qh, qi int32
	var aX, hr, qj, hs, qk, ql, dR, qm, cm, qn, qo, ht, qp, hu, cn, aY int32
	var qq, qr, qs, ae, qt, hv, af, ag, av, V, ah, dS, hw, qu, aZ, qv int32
	var qw, hx, hy, hz, hA, qx, hB, hC, qy, ai, dT, qz, hD, qA, qB, dU int32
	var qC, a0, qD, qE, qF, a1, a2, a3, a4, a5, a6, a7, a8, qG, a9, hE int32
	var dV, dW, co, hF, hG, hH, hI, hJ, dX, hK, hL, dY, hM, hN, dZ, hO int32
	var hP, qH, d0, d1, cp, hQ, hR, d2, hS, hT, d3, d4, d5, hU, hV, hW int32
	var d6, d7, d8, hX, hY, hZ, qI, h0, qJ, h1, qK, h2, qL, cq, d9, ea int32
	var eb, ec, ed, ee, ef, qM, qN, h3, W, eg, h4, eh, ba, bb, bc, bd int32
	var qO, cr, ei, be, qP, qQ, cs, ct, qR, qS, cu, cv, cw, qT, qU, qV int32
	var h5, qW, aw, qX, qY, h6, h7, h8, ax, cx, ay, K, L, N, O, P int32
	var qZ, q0, h9, q1, v, cy, q2, q3, ej, q4, q5, q6, q7, q8, ia, q9 int32
	var ra, ib, ic, rb, rc, rd, re, rf, rg, rh, id, ri, rj, ie, rk, cz int32
	var cA, rl, rm, ig, cB, rn, ih, ro, rp, ii, ek, rq, rr, rs, rt, ru int32
	var rv, rw, ij, rx, ry, rz, ik, rA, X, rB, rC, il, el, em, en, rD int32
	var rE, rF, im, eo, cC, rG, rH, rI, az, cD, rJ, rK, ep, rL, rM, rN int32
	var rO, rP, in, rQ, rR, io, ip, rS, rT, rU, rV, rW, rX, rY, iq, rZ int32
	var r0, ir, r1, cE, cF, r2, r3, is, cG, r4, it, r5, r6, iu, eq, r7 int32
	var r8, r9, sa, sb, sc, sd, iv, se, sf, sg, iw, sh, aj, si, sj, sk int32
	var sl, sm, sn, ix, bf, so, cH, sp, sq, sr, ss, st, bg, su, sv, sw int32
	var sx, sy, er, cI, aA, iy, iz, sz, sA, sB, sC, sD, sE, sF, es, sG int32
	var sH, iA, iB, et, aB, cJ, sI, sJ, sK, iC, sL, iD, sM, iE, sN, sO int32
	var Y, sP, sQ, eu, sR, iF, sS, sT, iG, iH, sU, sV, sW, iI, iJ, iK int32
	var sX, sY, sZ, s0, s1, s2, bh, s3, s4, s5, s6, s7, s8, ev, s9, cK int32
	var ta, tb, tc, td, te, bi, tf, tg, th, ti, tj, ew, cL, aC, iL, iM int32
	var tk, tl, tm, tn, to, tp, tq, ex, tr, ts, iN, iO, ey, aD, cM, tt int32
	var tu, tv, iP, tw, iQ, tx, iR, ty, tz, Z, tA, tB, ez, tC, iS, tD int32
	var tE, iT, iU, tF, tG, tH, iV, iW, iX, tI, tJ, tK, tL, tM, tN, bj int32
	var tO, tP, tQ, tR, tS, iY, tT, tU, cN, tV, tW, eA, tX, iZ, tY, tZ int32
	var h, i, j, k, l, n, o, p, q, t0, t1, t2, t3, t4, t5, C int32
	var t6, t7, t8 int32
	var t9 int64
	_, _, _, _, _, _, _, _ = k5, ld, lk, ls, no, n9, sV, tG
	D = 0
	i0 = m.G1
	if i0 == 2 {
		goto ap
	}
	d = l0
	r = l1
	eB = D
	bk = D
	aE = D
	eC = D
	z = D
	E = D
	f = D
	g = D
aq:
	jf = m.G1
	if jf == 2 {
		goto ar
	}
	e = D
as:
	jm = m.G1
	if jm == 0 {
		goto at
	}
	cR = eB
	c = eC
au:
	jB = m.G1
	if jB == 0 {
		goto av
	}
	bp = cR
aw:
	jD = m.G1
	if jD == 0 {
		goto ax
	}
	bq = bp
ay:
	jE = m.G1
	eH = 0
	if base.B2i32(jE == eH)|base.B2i32(e == eH) != 0 {
		goto az
	}
aA:
	e0 = bq
aB:
	kf = m.G1
	if kf == 0 {
		goto aC
	}
	bx = e0
aD:
	ki = m.G1
	if ki == 0 {
		goto aE
	}
	u = bx
	aH = bk
	by = aE
aF:
	kk = m.G1
	if aH != 0 {
		goto aG
	}
	e3 = 1
aH:
	if e3 == 0 {
		c2 = aH
		bC = by
		aa = E
		goto q
	}
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(e == 1) != 0 {
		goto aI
	}
	F = aH
aJ:
	kT = m.G1
	if kT == 0 {
		goto aK
	}
	c0 = by
	c1 = E
aL:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(e == 2) != 0 {
		goto aM
	}
	fi = c0
aN:
	c2 = F
	bC = fi
	aa = c1
q:
	kY = m.G1
	if kY == 0 {
		goto aO
	}
	bJ = c2
	aK = bC
aP:
	lu = m.G1
	if aK != 0 {
		goto aQ
	}
	fz = 1
aR:
	if fz == 0 {
		bN = bJ
		dd = aK
		de = aa
		goto r
	}
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(e == 3) != 0 {
		goto aS
	}
	G = aK
aT:
	l5 = m.G1
	if l5 == 0 {
		goto aU
	}
	db = bJ
	dc = aa
aV:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(e == 4) != 0 {
		goto aW
	}
	fN = db
aX:
	bN = fN
	dd = G
	de = dc
r:
	ma = m.G1
	if ma == 0 {
		goto aY
	}
	bO = bN
	Q = dd
	ab = de
aZ:
	md = m.G1
	if ab != 0 {
		goto a0
	}
	fO = 1
a1:
	if fO == 0 {
		aL = bO
		aM = z
		aN = ab
		goto s
	}
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(e == 5) != 0 {
		goto a2
	}
	H = z
a3:
	mM = m.G1
	if mM == 0 {
		goto a4
	}
	dj = bO
	dk = ab
a5:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(e == 6) != 0 {
		goto a6
	}
	f2 = dj
a7:
	aL = f2
	aM = H
	aN = dk
s:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(e == 7) != 0 {
		goto a8
	}
a9:
	nA = m.G1
	if nA == 0 {
		goto ba
	}
	dp = aL
bb:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(e == 8) != 0 {
		goto bc
	}
bd:
	ol = m.G1
	if ol == 0 {
		goto b
	}
	du = u
	T = dp
	y = Q
	w = aM
	x = aN
t:
	om = m.G1
	if om != 0 {
		goto be
	}
	bY = c + 16
bf:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(e == 9) != 0 {
		goto bg
	}
	ar = d
bh:
	oq = m.G1
	if oq != 0 {
		goto bi
	}
	bZ = base.B2i32(ar == 0)
bj:
	or = m.G1
	if or == 0 {
		goto bk
	}
	b0 = bZ
bl:
	ot = m.G1
	if ot == 0 {
		goto bm
	}
	ac = ar
	aS = b0
bn:
	ov = m.G1
	if ov|aS == 0 {
		dA = aS
		as = T
		b4 = ac + 16
		goto u
	}
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(e == 10) != 0 {
		goto bo
	}
	I = aS
bp:
	o4 = m.G1
	if o4 == 0 {
		goto bq
	}
	dz = T
br:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(e == 11) != 0 {
		goto bs
	}
	gH = ac
bt:
	dA = I
	as = dz
	b4 = gH
u:
	o9 = m.G1
	if o9 == 0 {
		goto bu
	}
	gW = b4
	gX = dA
bv:
	s = gW
	gY = gX
	gZ = as
bw:
	pf = m.G1
	if pf == 0 {
		goto bx
	}
	t = gY
	dH = gZ
	b8 = y
by:
	pk = m.G1
	if pk == 0 {
		goto bz
	}
	dI = dH
	b9 = b8
bA:
	pn = m.G1
	if pn == 0 {
		goto bB
	}
	dJ = dI
bC:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(e == 12) != 0 {
		goto bD
	}
	J = b9
bE:
	pW = m.G1
	if pW == 0 {
		goto bF
	}
	at = dJ
	cd = x
bG:
	p0 = m.G1
	if p0 == 0 {
		goto bH
	}
	cf = J
	aV = w
	aW = cd
bI:
	p3 = m.G1
	if base.B2i32(p3 == 0)|base.B2i32(e == 13) != 0 {
		goto bJ
	}
	cg = cf
bK:
	p6 = m.G1
	if p6 == 0 {
		goto bL
	}
	hh = at
	hi = cg
bM:
	au = hh
	ch = hi
	ci = aV
	cj = aW
i:
	p8 = m.G1
	if p8 != 0 {
		goto bN
	}
	hj = t + 16
	if au != 0 {
		goto bO
	}
	hk = hj
bP:
	hl = hj
	hm = hk
bQ:
	dM = hl
	dN = ci
	dO = cj
	ck = hm
v:
	p9 = m.G1
	if p9 != 0 {
		goto bR
	}
	hn = ck + 44
	qa = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = hn
	hp = qa
bS:
	dP = ho
	ad = dN
	U = dO
	B = hp
bT:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(e == 14) != 0 {
		goto bU
	}
	dQ = dP
bV:
	qe = m.G1
	if qe == 0 {
		goto bW
	}
	cl = dQ
bX:
	qf = m.G1
	if base.B2i32(qf == 0)|base.B2i32(e == 15) != 0 {
		goto bY
	}
bZ:
	qh = m.G1
	qi = m.G1
	if qi != 0 {
		goto b0
	}
	aX = base.B2i32(t == B)
b1:
	if aX != 0 {
		goto b2
	}
	hr = 1
b3:
	if hr != 0 {
		goto b4
	}
	ht = aX
b5:
	qp = m.G1
	if qp == 0 {
		goto b6
	}
	cn = ht
	aY = B
b7:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(e == 18) != 0 {
		goto b8
	}
b9:
	qs = m.G1
	if qs == 0 {
		goto ca
	}
	hv = t
	af = ad
	ag = U
	av = g
cb:
	V = hv
	ah = cn
	dS = aY
	hw = f
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = m.G1
	if qu == 0 {
		goto cd
	}
	ai = dS
	dT = hw
ce:
	qz = m.G1
	if base.B2i32(qz == 0)|base.B2i32(e == 19) != 0 {
		goto cf
	}
	dU = dT
cg:
	qC = m.G1
	if qC == 0 {
		goto ch
	}
	a0 = dU
ci:
	qD = m.G1
	if base.B2i32(qD == 0)|base.B2i32(e == 20) != 0 {
		goto cj
	}
ck:
	qF = m.G1
	if qF == 0 {
		goto cl
	}
	a1 = s
	a2 = V
	a3 = ah
	a4 = ai
	a5 = af
	a6 = ag
	a7 = a0
	a8 = av
h:
	qG = m.G1
	if qG == 0 {
		goto cm
	}
	cq = a1
	d9 = a2
	ea = a3
	eb = a4
	ec = a5
	ed = a6
	ee = a7
	ef = a8
w:
	qM = m.G1
	if qM == 0 {
		goto cn
	}
	h3 = d9
co:
	W = cq
	eg = h3
	h4 = ea
	eh = eb
	ba = ec
	bb = ed
	bc = ee
	bd = ef
cp:
	qO = m.G1
	if qO == 0 {
		goto cq
	}
	cu = eg
	cv = h4
	cw = eh
cr:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(e == 21) != 0 {
		goto cs
	}
	h5 = cu
ct:
	qW = m.G1
	if qW == 0 {
		goto cu
	}
	h7 = h5
	h8 = cv
cv:
	ax = W
	cx = h7
	ay = h8
	K = cw
	L = ba
	N = bb
	O = bc
	P = bd
j:
	qZ = m.G1
	if qZ == 0 {
		goto cw
	}
	v = ax
	cy = cx
cx:
	q2 = m.G1
	if q2|cy == 0 {
		eo = ay
		cC = v + 16
		goto x
	}
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(e == 22) != 0 {
		goto cy
	}
	X = cy
cz:
	rB = m.G1
	if rB == 0 {
		goto cA
	}
	en = ay
cB:
	rD = m.G1
	if base.B2i32(rD == 0)|base.B2i32(e == 23) != 0 {
		goto cC
	}
	im = X
cD:
	eo = en
	cC = im
x:
	rG = m.G1
	if rG == 0 {
		goto cE
	}
	az = cC
	cD = eo
cF:
	rJ = m.G1
	if rJ|cD == 0 {
		bf = v + 16
		goto y
	}
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(e == 24) != 0 {
		goto cG
	}
	aj = cD
cH:
	si = m.G1
	if si == 0 {
		goto cI
	}
cJ:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(e == 25) != 0 {
		goto cK
	}
	ix = aj
cL:
	bf = ix
y:
	so = m.G1
	if base.B2i32(so == 0)|base.B2i32(e == 26) != 0 {
		goto cM
	}
cN:
	s7 = m.G1
	if s7 == 0 {
		goto cO
	}
	ev = az
cP:
	s9 = m.G1
	if base.B2i32(s9 == 0)|base.B2i32(e == 27) != 0 {
		goto cQ
	}
b:
	tS = m.G1
	if tS == 0 {
		goto cR
	}
k:
	tZ = m.G1
	if tZ == 0 {
		goto cS
	}
cT:
	m.StepsLeft = b
	return
ap:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 40
	i4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(A)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(A)+28))
	jc = *(*int32)(unsafe.Add(a, uint32(A)+32))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+36))
	je = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = i5
	r = je
	eB = i6
	bk = i7
	aE = i8
	eC = i9
	z = ja
	E = jb
	f = jc
	g = jd
	goto aq
a:
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = q
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 + 4
	t5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 + 40
	m.StepsLeft = b
	return
ar:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	e = jl
	goto as
at:
	jn = m.G0
	eD = jn - 48
	m.G0 = eD
	aF = 0
	jo = m.G0
	cO = jo - 16
	m.G0 = cO
	if d == aF {
		ak = aF
		goto g
	}
	if d&3 != 0 {
		ak = aF
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, _consts[49]))
	if eE == 0 {
		goto cU
	}
	bl = eE
cV:
	if bl != 0 {
		goto cW
	}
cX:
	cQ = bl
z:
	m.StepsLeft = b - 1
	jr = Fn4417(m, cQ)
	a = m.M
	b = m.StepsLeft
	bm = jr
cY:
	bn = 0
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if jt == bn {
		goto A
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+36)))
	if jv == bm {
		goto A
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if jw&128 == 0 {
		ak = bn
		goto g
	}
A:
	jx = *(*int32)(unsafe.Add(a, uint32(bm+1340)))
	if jx == 0 {
		ak = bn
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bo+28))))
	if jy&1 == 0 {
		ak = bn
		goto g
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(bo+8)))
	jz = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	eG = base.I32_wrap_i64(int64(uint64(t9*base.I64_extend_i32_u(d-jz)) >> 48))
	jA = *(*int32)(unsafe.Add(a, uint32(bo+int32(uint32(eG)>>3)&8188+316)))
	ak = int32(uint32(jA^-1)>>(uint(eG)%32)) & 1
g:
	m.G0 = cO + 16
	cR = ak
	c = eD
	goto au
cZ:
	js = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	bm = js
	goto cY
cU:
	cP = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	if cP == 0 {
		cQ = aF
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	if eF == 0 {
		cQ = aF
		goto z
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eF+12)))
	bl = jp
	goto cV
cW:
	jq = *(*int32)(unsafe.Add(a, _consts[52]))
	if jq == 0 {
		goto cZ
	}
	goto cX
av:
	if cR != 0 {
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, _consts[49]))
	bp = jC
	goto aw
ax:
	if bp != 0 {
		e0 = bp
		goto aB
	}
	bq = c + 28
	goto ay
az:
	aG = 0
	jF = m.G1
	if jF == 2 {
		goto c0
	}
	bs = bq
	eI = aG
	eJ = aG
	eK = aG
c1:
	jO = m.G1
	if jO == 2 {
		goto c2
	}
	eL = aG
c3:
	jV = m.G1
	if jV == 0 {
		goto c4
	}
	eR = aG
	bu = eI
	eS = eJ
	bv = eK
c5:
	jZ = m.G1
	if jZ == 0 {
		goto c6
	}
	cU = eS
c7:
	j2 = m.G1
	eZ = 0
	if base.B2i32(j2 == eZ)|base.B2i32(eL == eZ) != 0 {
		goto c8
	}
B:
	j4 = m.G1
	if j4 == 0 {
		goto c9
	}
C:
	ke = m.G1
	if ke == 1 {
		h = d
		i = bq
		j = bk
		k = aE
		l = z
		n = E
		o = f
		p = g
		q = 0
		goto a
	}
	goto aA
c0:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 16
	jJ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(br)))
	jL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(br)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = jK
	eI = jN
	eJ = jL
	eK = jM
	goto c1
da:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 16
	goto C
c2:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eL = jU
	goto c3
c4:
	jW = m.G0
	cS = jW - 16
	m.G0 = cS
	eM = *(*int32)(unsafe.Add(a, _consts[84]))
	eN = *(*int32)(unsafe.Add(a, _consts[49]))
	if eN != 0 {
		bt = eN
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = eO
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(eO+28)))
	if eQ == eP {
		bt = eP
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	bt = jX
D:
	jY = *(*int32)(unsafe.Add(a, uint32(eM+44)))
	eR = base.B2i32(bt != jY)
	bu = cS
	eS = bt
	bv = eM
	goto c5
c6:
	if eR == 0 {
		goto db
	}
	eV = *(*int32)(unsafe.Add(a, _consts[49]))
	if eV != 0 {
		cT = eV
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = eW
	eX = 0
	eY = *(*int32)(unsafe.Add(a, uint32(eW+28)))
	if eY == eX {
		cT = eX
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(eY+12)))
	cT = j1
E:
	cU = cT
	goto c7
db:
	eT = bv + 48
	j0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	*(*int32)(unsafe.Add(a, uint32(bs))) = eU
	goto B
c8:
	m.StepsLeft = b - 1
	Fn9054(m, cU, bv, bs)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		goto da
	}
	goto B
c9:
	m.G0 = bu + 16
	goto C
aC:
	kg = *(*int32)(unsafe.Add(a, _consts[49]))
	if kg == 0 {
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d+56)))
	bx = kh
	goto aD
aE:
	if bx != 0 {
		du = bx
		T = bk
		y = aE
		w = z
		x = E
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto l
	}
	if d&3 != 0 {
		goto l
	}
	if cV&31 != 28 {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	kj = base.B2i32(e1 == 2)
	if e1 == 2 {
		du = kj
		T = cV
		y = aE
		w = z
		x = E
		goto t
	}
l:
	e2 = d + 16
	u = e2
	aH = cV & 16384
	by = e2
	goto aF
aG:
	e3 = kk
	goto aH
aI:
	cW = 0
	km = m.G1
	if km == 2 {
		goto dc
	}
	e5 = cW
	e6 = cW
dd:
	kt = m.G1
	if kt == 2 {
		goto de
	}
	e7 = cW
df:
	kA = m.G1
	if kA == 0 {
		goto dg
	}
	bz = e5
	bA = e6
dh:
	kD = m.G1
	if kD == 0 {
		goto di
	}
	bB = bz
dj:
	kF = m.G1
	fa = 0
	if base.B2i32(kF == fa)|base.B2i32(e7 == fa) != 0 {
		goto dk
	}
	fb = bB
dl:
	cX = fb
F:
	kI = m.G1
	if kI == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	fe = 1
	kS = m.G1
	if kS == fe {
		h = d
		i = u
		j = aH
		k = by
		l = z
		n = E
		o = f
		p = g
		q = fe
		goto a
	}
	F = fd
	goto aJ
dc:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 8
	kq = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	kr = *(*int32)(unsafe.Add(a, uint32(e4)))
	ks = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = kr
	e6 = ks
	goto dd
dn:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bB
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bA
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 8
	fd = 0
	goto G
de:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	e7 = kz
	goto df
dg:
	kB = m.G0
	e8 = kB - 16
	m.G0 = e8
	kC = *(*int32)(unsafe.Add(a, _consts[82]))
	bz = kC
	bA = e8
	goto dh
di:
	if bz == 0 {
		goto do
	}
	kE = *(*int32)(unsafe.Add(a, _consts[83]))
	if kE == 0 {
		cX = bz
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = e9
	bB = e9
	goto dj
do:
	cX = 18715472
	goto F
dk:
	m.StepsLeft = b - 1
	kG = Fn8833(m, bB)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		goto dn
	}
	fb = kG
	goto dl
dm:
	m.G0 = bA + 16
	fd = cX
	goto G
aK:
	kU = base.B2i32(F == 0)
	if F == 0 {
		cY = kU
		cZ = E
		goto H
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if ff != 0 {
		cY = ff
		cZ = E
		goto H
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	fh = base.B2i32(fg != 1)
	if fg != 1 {
		c2 = F
		bC = u
		aa = fh
		goto q
	}
	cY = u
	cZ = fh
H:
	c0 = cY
	c1 = cZ
	goto aL
aM:
	m.StepsLeft = b - 1
	kW = Fn3361(m, d, F)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		h = d
		i = u
		j = F
		k = c0
		l = z
		n = c1
		o = f
		p = g
		q = 2
		goto a
	}
	fi = kW
	goto aN
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	c3 = 0
	kZ = m.G0
	al = kZ - 16
	m.G0 = al
	if bD == c3 {
		goto I
	}
	m.StepsLeft = b - 1
	k0 = Fn7956(m, bD, r, al+8)
	a = m.M
	b = m.StepsLeft
	if k0 == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+16)))
	if k2 != 2 {
		goto J
	}
	k3 = *(*int32)(unsafe.Add(a, _consts[84]))
	fj = k3 + 652
	m.StepsLeft = b - 1
	k4 = Fn7943(m, fj, r, al+12)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	k5 = Fn7946(m, fj, r)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = k6 | 8388608
J:
	bE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bE <= 0 {
		goto m
	}
	if bE != 1 {
		goto dp
	}
	fo = c3
dq:
	fp = 12
	lb = *(*int32)(unsafe.Add(a, uint32(aI+fp+fo*fp)))
	fq = lb + 4
	lc = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lc == 10 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = 10
m:
	m.StepsLeft = b - 1
	Fn4584(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ld = Fn7962(m, bD, r)
	a = m.M
	b = m.StepsLeft
I:
	m.G0 = al + 16
	bG = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bD != bG {
		goto dr
	}
ds:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bJ = u
	aK = lt & 64
	goto aP
dp:
	bF = aI + 24
	fl = c3
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bF-12)))
	fm = k7 + 4
	k8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if k8 != 10 {
		goto du
	}
dv:
	k9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	fn = k9 + 4
	la = *(*int32)(unsafe.Add(a, uint32(fn)))
	if la != 10 {
		goto dw
	}
dx:
	c4 = fl + 2
	if bE&2147483646 != c4 {
		bF = bF + 24
		fl = c4
		goto dt
	}
	if bE&1 == 0 {
		goto m
	}
	fo = c4
	goto dq
du:
	*(*int32)(unsafe.Add(a, uint32(fm))) = 10
	goto dv
dw:
	*(*int32)(unsafe.Add(a, uint32(fn))) = 10
	goto dx
dr:
	c5 = 0
	le = m.G0
	am = le - 16
	m.G0 = am
	if bG == c5 {
		goto K
	}
	m.StepsLeft = b - 1
	lf = Fn7956(m, bG, r, am+8)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+16)))
	if lh != 2 {
		goto L
	}
	li = *(*int32)(unsafe.Add(a, _consts[84]))
	fr = li + 652
	m.StepsLeft = b - 1
	lj = Fn7943(m, fr, r, am+12)
	a = m.M
	b = m.StepsLeft
	if lj == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	lk = Fn7946(m, fr, r)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ll | 8388608
L:
	bH = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bH <= 0 {
		goto n
	}
	if bH != 1 {
		goto dy
	}
	fw = c5
dz:
	fx = 12
	lq = *(*int32)(unsafe.Add(a, uint32(aJ+fx+fw*fx)))
	fy = lq + 4
	lr = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lr == 10 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = 10
n:
	m.StepsLeft = b - 1
	Fn4584(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ls = Fn7962(m, bG, r)
	a = m.M
	b = m.StepsLeft
K:
	m.G0 = am + 16
	goto ds
dy:
	bI = aJ + 24
	ft = c5
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bI-12)))
	fu = lm + 4
	ln = *(*int32)(unsafe.Add(a, uint32(fu)))
	if ln != 10 {
		goto dB
	}
dC:
	lo = *(*int32)(unsafe.Add(a, uint32(bI)))
	fv = lo + 4
	lp = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lp != 10 {
		goto dD
	}
dE:
	c6 = ft + 2
	if bH&2147483646 != c6 {
		bI = bI + 24
		ft = c6
		goto dA
	}
	if bH&1 == 0 {
		goto n
	}
	fw = c6
	goto dz
dB:
	*(*int32)(unsafe.Add(a, uint32(fu))) = 10
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(fv))) = 10
	goto dE
aQ:
	fz = lu
	goto aR
aS:
	c7 = 0
	lw = m.G1
	if lw == 2 {
		goto dF
	}
	fB = c7
	fC = c7
dG:
	lD = m.G1
	if lD == 2 {
		goto dH
	}
	fD = c7
dI:
	lK = m.G1
	if lK == 0 {
		goto dJ
	}
	bK = fB
	bL = fC
dK:
	lN = m.G1
	if lN == 0 {
		goto dL
	}
	bM = bK
dM:
	lP = m.G1
	fG = 0
	if base.B2i32(lP == fG)|base.B2i32(fD == fG) != 0 {
		goto dN
	}
	fH = bM
dO:
	c8 = fH
M:
	lS = m.G1
	if lS == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	l4 = m.G1
	if l4 == 1 {
		h = d
		i = u
		j = bJ
		k = aK
		l = z
		n = aa
		o = f
		p = g
		q = 3
		goto a
	}
	G = fJ
	goto aT
dF:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 8
	lA = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(lA)))
	lB = *(*int32)(unsafe.Add(a, uint32(fA)))
	lC = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = lB
	fC = lC
	goto dG
dQ:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = 0
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bM
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = bL
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 + 8
	fJ = 0
	goto N
dH:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	fD = lJ
	goto dI
dJ:
	lL = m.G0
	fE = lL - 16
	m.G0 = fE
	lM = *(*int32)(unsafe.Add(a, _consts[82]))
	bK = lM
	bL = fE
	goto dK
dL:
	if bK == 0 {
		goto dR
	}
	lO = *(*int32)(unsafe.Add(a, _consts[83]))
	if lO == 0 {
		c8 = bK
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = fF
	bM = fF
	goto dM
dR:
	c8 = 18715472
	goto M
dN:
	m.StepsLeft = b - 1
	lQ = Fn8833(m, bM)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		goto dQ
	}
	fH = lQ
	goto dO
dP:
	m.G0 = bL + 16
	fJ = c8
	goto N
aU:
	l6 = base.B2i32(G == 0)
	if G == 0 {
		c9 = l6
		da = aa
		goto O
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if fK != 0 {
		c9 = fK
		da = aa
		goto O
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	fM = base.B2i32(fL != 1)
	if fL != 1 {
		bN = u
		dd = G
		de = fM
		goto r
	}
	c9 = u
	da = fM
O:
	db = c9
	dc = da
	goto aV
aW:
	m.StepsLeft = b - 1
	l8 = Fn3361(m, d, G)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		h = d
		i = u
		j = db
		k = G
		l = z
		n = dc
		o = f
		p = g
		q = 4
		goto a
	}
	fN = l8
	goto aX
aY:
	mb = *(*int32)(unsafe.Add(a, uint32(bN+24)))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bO = u
	Q = mb
	ab = mc & 64
	goto aZ
a0:
	fO = md
	goto a1
a2:
	df = 0
	mf = m.G1
	if mf == 2 {
		goto dS
	}
	fQ = df
	fR = df
dT:
	mm = m.G1
	if mm == 2 {
		goto dU
	}
	fS = df
dV:
	mt = m.G1
	if mt == 0 {
		goto dW
	}
	bP = fQ
	bQ = fR
dX:
	mw = m.G1
	if mw == 0 {
		goto dY
	}
	bR = bP
dZ:
	my = m.G1
	fV = 0
	if base.B2i32(my == fV)|base.B2i32(fS == fV) != 0 {
		goto d0
	}
	fW = bR
d1:
	dg = fW
P:
	mB = m.G1
	if mB == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	mL = m.G1
	if mL == 1 {
		h = d
		i = u
		j = bO
		k = Q
		l = z
		n = ab
		o = f
		p = g
		q = 5
		goto a
	}
	H = fY
	goto a3
dS:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 8
	mj = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(fP)))
	ml = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	fQ = mk
	fR = ml
	goto dT
d3:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bR
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = bQ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 8
	fY = 0
	goto Q
dU:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	fS = ms
	goto dV
dW:
	mu = m.G0
	fT = mu - 16
	m.G0 = fT
	mv = *(*int32)(unsafe.Add(a, _consts[82]))
	bP = mv
	bQ = fT
	goto dX
dY:
	if bP == 0 {
		goto d4
	}
	mx = *(*int32)(unsafe.Add(a, _consts[83]))
	if mx == 0 {
		dg = bP
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = fU
	bR = fU
	goto dZ
d4:
	dg = 18715472
	goto P
d0:
	m.StepsLeft = b - 1
	mz = Fn8833(m, bR)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto d3
	}
	fW = mz
	goto d1
d2:
	m.G0 = bQ + 16
	fY = dg
	goto Q
a4:
	mN = base.B2i32(H == 0)
	if H == 0 {
		dh = mN
		di = ab
		goto R
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(H+72))))
	if fZ != 0 {
		dh = fZ
		di = ab
		goto R
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(H+73))))
	f1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		aL = u
		aM = H
		aN = f1
		goto s
	}
	dh = u
	di = f1
R:
	dj = dh
	dk = di
	goto a5
a6:
	m.StepsLeft = b - 1
	mP = Fn3361(m, d, H)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		h = d
		i = u
		j = dj
		k = Q
		l = H
		n = dk
		o = f
		p = g
		q = 6
		goto a
	}
	f2 = mP
	goto a7
a8:
	bS = 0
	mS = m.G1
	if mS == 2 {
		goto d5
	}
	dl = d
	bT = aL
	an = r
	f3 = bS
	f4 = bS
d6:
	m2 = m.G1
	if m2 == 2 {
		goto d7
	}
	dm = bS
d8:
	m9 = m.G1
	if m9 == 0 {
		goto d9
	}
	dn = bS
	ao = f3
	bU = f4
ea:
	nb = m.G1
	if nb == 0 {
		goto eb
	}
	f7 = dn
ec:
	ne = m.G1
	if f7 != 0 {
		goto ed
	}
	f8 = 1
ee:
	if f8 != 0 {
		goto ef
	}
	gb = an
	gc = ao
eg:
	nn = m.G1
	if nn == 0 {
		goto eh
	}
c:
	np = m.G1
	if np == 0 {
		goto ei
	}
S:
	nz = m.G1
	if nz == 1 {
		h = d
		i = u
		j = aL
		k = Q
		l = aM
		n = aN
		o = f
		p = g
		q = 7
		goto a
	}
	goto a9
d5:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 20
	mW = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(aO)))
	mY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	dl = mX
	bT = mY
	an = mZ
	f3 = m0
	f4 = m1
	goto d6
T:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gf
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dl
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = bU
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 20
	goto S
d7:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	dm = m8
	goto d8
d9:
	na = m.G0
	f5 = na - 16
	m.G0 = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	dn = base.B2i32(f6 == 0)
	ao = f6
	bU = f5
	goto ea
eb:
	if dn != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	nc = Fn7956(m, ao, an, bU+12)
	a = m.M
	b = m.StepsLeft
	if nc == 0 {
		goto c
	}
	nd = *(*int32)(unsafe.Add(a, _consts[49]))
	f7 = nd
	goto ec
ed:
	f8 = ne
	goto ee
ef:
	nf = m.G1
	f9 = 0
	if base.B2i32(nf == f9)|base.B2i32(dm == f9) != 0 {
		goto ej
	}
	R = ao
ek:
	ni = m.G1
	if ni == 0 {
		goto el
	}
	do = an
em:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(dm == 1) != 0 {
		goto en
	}
eo:
	nm = m.G1
	if nm == 0 {
		goto c
	}
	gb = do
	gc = R
	goto eg
ej:
	m.StepsLeft = b - 1
	ng = Fn7967(m, ao)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		gd = an
		ge = ao
		gf = 0
		goto T
	}
	R = ng
	goto ek
el:
	m.StepsLeft = b - 1
	nj = Fn7962(m, R, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT+24))) = R
	if R == 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	do = nj
	goto em
en:
	m.StepsLeft = b - 1
	Fn4436(m, dl, R)
	a = m.M
	b = m.StepsLeft
	ga = 1
	nl = m.G1
	if nl == ga {
		gd = do
		ge = R
		gf = ga
		goto T
	}
	goto eo
eh:
	m.StepsLeft = b - 1
	no = Fn7962(m, gc, gb)
	a = m.M
	b = m.StepsLeft
	goto c
ei:
	m.G0 = bU + 16
	goto S
ba:
	gg = *(*int32)(unsafe.Add(a, uint32(d+40)))
	nB = base.B2i32(Q == gg)
	if Q == gg {
		goto b
	}
	dp = nB
	goto bb
bc:
	bV = 0
	nD = m.G1
	if nD == 2 {
		goto ep
	}
	dq = d
	bW = u
	ap = r
	gh = bV
	gi = bV
eq:
	nN = m.G1
	if nN == 2 {
		goto er
	}
	dr = bV
es:
	nU = m.G1
	if nU == 0 {
		goto et
	}
	ds = bV
	aq = gh
	bX = gi
eu:
	nW = m.G1
	if nW == 0 {
		goto ev
	}
	gl = ds
ew:
	nZ = m.G1
	if gl != 0 {
		goto ex
	}
	gm = 1
ey:
	if gm != 0 {
		goto ez
	}
	gq = ap
	gr = aq
eA:
	n8 = m.G1
	if n8 == 0 {
		goto eB
	}
d:
	oa = m.G1
	if oa == 0 {
		goto eC
	}
U:
	ok = m.G1
	if ok == 1 {
		h = d
		i = u
		j = dp
		k = Q
		l = aM
		n = aN
		o = f
		p = g
		q = 8
		goto a
	}
	goto bd
ep:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 20
	nH = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nH)))
	nI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	dq = nI
	bW = nJ
	ap = nK
	gh = nL
	gi = nM
	goto eq
V:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = gu
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = bX
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 20
	goto U
er:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dr = nT
	goto es
et:
	nV = m.G0
	gj = nV - 16
	m.G0 = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bW+24)))
	ds = base.B2i32(gk == 0)
	aq = gk
	bX = gj
	goto eu
ev:
	if ds != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	nX = Fn7956(m, aq, ap, bX+12)
	a = m.M
	b = m.StepsLeft
	if nX == 0 {
		goto d
	}
	nY = *(*int32)(unsafe.Add(a, _consts[49]))
	gl = nY
	goto ew
ex:
	gm = nZ
	goto ey
ez:
	n0 = m.G1
	gn = 0
	if base.B2i32(n0 == gn)|base.B2i32(dr == gn) != 0 {
		goto eD
	}
	S = aq
eE:
	n3 = m.G1
	if n3 == 0 {
		goto eF
	}
	dt = ap
eG:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(dr == 1) != 0 {
		goto eH
	}
eI:
	n7 = m.G1
	if n7 == 0 {
		goto d
	}
	gq = dt
	gr = S
	goto eA
eD:
	m.StepsLeft = b - 1
	n1 = Fn7967(m, aq)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		gs = ap
		gt = aq
		gu = 0
		goto V
	}
	S = n1
	goto eE
eF:
	m.StepsLeft = b - 1
	n4 = Fn7962(m, S, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW+24))) = S
	if S == 0 {
		goto d
	}
	if S&3 != 0 {
		goto d
	}
	dt = n4
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn4436(m, dq, S)
	a = m.M
	b = m.StepsLeft
	gp = 1
	n6 = m.G1
	if n6 == gp {
		gs = dt
		gt = S
		gu = gp
		goto V
	}
	goto eI
eB:
	m.StepsLeft = b - 1
	n9 = Fn7962(m, gr, gq)
	a = m.M
	b = m.StepsLeft
	goto d
eC:
	m.G0 = bX + 16
	goto U
be:
	bY = du
	goto bf
bg:
	m.StepsLeft = b - 1
	oo = Fn8638(m, d, r, bY, 0)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		h = d
		i = bY
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 9
		goto a
	}
	ar = oo
	goto bh
bi:
	bZ = bY
	goto bj
bk:
	if bZ != 0 {
		a1 = ar
		a2 = bZ
		a3 = T
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	os = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	b0 = os
	goto bl
bm:
	if b0 != 0 {
		s = ar
		gY = b0
		gZ = T
		goto bw
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+1)))
	ac = gv
	aS = base.B2i32(ou&64 == 0)
	goto bn
bo:
	dv = 0
	ox = m.G1
	if ox == 2 {
		goto eJ
	}
	gx = dv
	gy = dv
eK:
	oE = m.G1
	if oE == 2 {
		goto eL
	}
	gz = dv
eM:
	oL = m.G1
	if oL == 0 {
		goto eN
	}
	b1 = gx
	b2 = gy
eO:
	oO = m.G1
	if oO == 0 {
		goto eP
	}
	b3 = b1
eQ:
	oQ = m.G1
	gC = 0
	if base.B2i32(oQ == gC)|base.B2i32(gz == gC) != 0 {
		goto eR
	}
	gD = b3
eS:
	dw = gD
W:
	oT = m.G1
	if oT == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o3 = m.G1
	if o3 == 1 {
		h = ac
		i = aS
		j = T
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 10
		goto a
	}
	I = gF
	goto bp
eJ:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 8
	oB = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(gw)))
	oD = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = oC
	gy = oD
	goto eK
eU:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = b3
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = b2
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 8
	gF = 0
	goto X
eL:
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH - 4
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	gz = oK
	goto eM
eN:
	oM = m.G0
	gA = oM - 16
	m.G0 = gA
	oN = *(*int32)(unsafe.Add(a, _consts[82]))
	b1 = oN
	b2 = gA
	goto eO
eP:
	if b1 == 0 {
		goto eV
	}
	oP = *(*int32)(unsafe.Add(a, _consts[83]))
	if oP == 0 {
		dw = b1
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = gB
	b3 = gB
	goto eQ
eV:
	dw = 18715472
	goto W
eR:
	m.StepsLeft = b - 1
	oR = Fn8833(m, b3)
	a = m.M
	b = m.StepsLeft
	oS = m.G1
	if oS == 1 {
		goto eU
	}
	gD = oR
	goto eS
eT:
	m.G0 = b2 + 16
	gF = dw
	goto X
bq:
	o5 = base.B2i32(I == 0)
	if I == 0 {
		dy = o5
		goto o
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(I+72))))
	if gG != 0 {
		dy = gG
		goto o
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(I+73))))
	if dx != 0 {
		dy = dx
		goto o
	}
	dA = I
	as = dx
	b4 = ac + 16
	goto u
o:
	dz = dy
	goto br
bs:
	m.StepsLeft = b - 1
	o7 = Fn3361(m, ac, I)
	a = m.M
	b = m.StepsLeft
	o8 = m.G1
	if o8 == 1 {
		h = ac
		i = I
		j = dz
		k = y
		l = w
		n = x
		o = f
		p = g
		q = 11
		goto a
	}
	gH = o7
	goto bt
bu:
	aT = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	pa = base.B2i32(aT == 0)
	if aT == 0 {
		a1 = aT
		a2 = pa
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	gI = c + 32
	dB = 0
	gJ = aT + 20
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if pb&1 == dB {
		goto eW
	}
	dC = gJ
eX:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD <= 0 {
		b6 = dB
		goto Y
	}
	if 174 < uint32(r) {
		goto eY
	}
	b5 = r
eZ:
	gK = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	gL = 2
	gM = gK + dD<<(uint(gL)%32)
	gN = 1
	gO = dD - gN
	dE = b5 & gO
	gP = *(*int32)(unsafe.Add(a, uint32(gM+dE<<(uint(gL)%32))))
	if b5 != int32(uint32(gP)>>(uint(gN)%32)) {
		goto e0
	}
	gU = dE
e1:
	pd = *(*int32)(unsafe.Add(a, uint32(gK+gU<<2)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = pd
	b6 = 1
Y:
	pe = base.B2i32(b6 == 0)
	if b6 == 0 {
		a1 = pe
		a2 = gI
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gV = base.B2i32(b7 == 0)
	if b7 == 0 {
		a1 = b7
		a2 = gV
		a3 = as
		a4 = y
		a5 = w
		a6 = x
		a7 = f
		a8 = g
		goto h
	}
	gW = b7
	gX = gV
	goto bv
eW:
	pc = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dC = pc
	goto eX
eY:
	b5 = int32(uint32(r) >> 4)
	goto eZ
e0:
	gQ = dE
	gR = gP
	dF = 1
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gR&1 == 0 {
		b6 = dB
		goto Y
	}
	gS = 1
	dG = (gQ + dF) & gO
	gT = *(*int32)(unsafe.Add(a, uint32(gM+dG<<2)))
	if b5 != int32(uint32(gT)>>(uint(gS)%32)) {
		gQ = dG
		gR = gT
		dF = dF + gS
		goto e2
	}
	gU = dG
	goto e1
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	pg = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if pg == 0 {
		goto e3
	}
e4:
	g0 = aU & 2097152
	if g0 != 0 {
		W = s
		eg = aU
		h4 = g0
		eh = y
		ba = w
		bb = x
		bc = f
		bd = g
		goto cp
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	pj = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = pj
	dH = g1
	b8 = base.B2i32(pi&15 != 11)
	goto by
e3:
	ph = base.B2i32(aU&4194304 == 0)
	if aU&4194304 == 0 {
		ax = s
		cx = aU
		ay = ph
		K = y
		L = w
		N = x
		O = f
		P = g
		goto j
	}
	goto e4
bz:
	if b8 == 0 {
		goto e5
	}
	g3 = b8
e6:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	dI = base.B2i32(pm&1 == 0)
	b9 = g3
	goto bA
e5:
	g2 = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	pl = base.B2i32(g2 == 0)
	if g2 == 0 {
		dP = pl
		ad = w
		U = x
		B = t
		goto bT
	}
	g3 = t
	goto e6
bB:
	if dI == 0 {
		goto e7
	}
e8:
	dM = b9
	dN = w
	dO = x
	ck = t + 16
	goto v
e9:
	dJ = g4
	goto bC
e7:
	g4 = *(*int32)(unsafe.Add(a, uint32(t+96)))
	if g4 != 0 {
		goto e9
	}
	goto e8
bD:
	dK = 0
	pp = m.G1
	if pp == 2 {
		goto fa
	}
	g6 = dK
	g7 = dK
fb:
	pw = m.G1
	if pw == 2 {
		goto fc
	}
	g8 = dK
fd:
	pD = m.G1
	if pD == 0 {
		goto fe
	}
	ca = g6
	cb = g7
ff:
	pG = m.G1
	if pG == 0 {
		goto fg
	}
	cc = ca
fh:
	pI = m.G1
	hb = 0
	if base.B2i32(pI == hb)|base.B2i32(g8 == hb) != 0 {
		goto fi
	}
	hc = cc
fj:
	dL = hc
Z:
	pL = m.G1
	if pL == 0 {
		goto fk
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	pV = m.G1
	if pV == 1 {
		h = s
		i = t
		j = dJ
		k = b9
		l = w
		n = x
		o = f
		p = g
		q = 12
		goto a
	}
	J = he
	goto bE
fa:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 8
	pt = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(g5)))
	pv = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = pu
	g7 = pv
	goto fb
fl:
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = 0
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 4
	pR = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cc
	*(*int32)(unsafe.Add(a, uint32(hd)+4)) = cb
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU + 8
	he = 0
	goto aa
fc:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	g8 = pC
	goto fd
fe:
	pE = m.G0
	g9 = pE - 16
	m.G0 = g9
	pF = *(*int32)(unsafe.Add(a, _consts[82]))
	ca = pF
	cb = g9
	goto ff
fg:
	if ca == 0 {
		goto fm
	}
	pH = *(*int32)(unsafe.Add(a, _consts[83]))
	if pH == 0 {
		dL = ca
		goto Z
	}
	ha = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = ha
	cc = ha
	goto fh
fm:
	dL = 18715472
	goto Z
fi:
	m.StepsLeft = b - 1
	pJ = Fn8833(m, cc)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == 1 {
		goto fl
	}
	hc = pJ
	goto fj
fk:
	m.G0 = cb + 16
	he = dL
	goto aa
bF:
	if J == 0 {
		goto ab
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if pX != 0 {
		goto ab
	}
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if pY == 0 {
		dM = J
		dN = w
		dO = x
		ck = t + 16
		goto v
	}
ab:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	hf = 0
	at = hf
	cd = base.B2i32(pZ&1 == hf)
	goto bG
bH:
	if cd != 0 {
		au = at
		ch = J
		ci = w
		cj = cd
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t+96)))
	p1 = base.B2i32(ce == 0)
	if ce == 0 {
		au = at
		ch = J
		ci = ce
		cj = p1
		goto i
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(J)))
	cf = p2
	aV = ce
	aW = c + 32
	goto bI
bJ:
	m.StepsLeft = b - 1
	p4 = Fn7433(m, aV, cf, aW)
	a = m.M
	b = m.StepsLeft
	p5 = m.G1
	if p5 == 1 {
		h = s
		i = t
		j = at
		k = cf
		l = aV
		n = aW
		o = f
		p = g
		q = 13
		goto a
	}
	cg = p4
	goto bK
bL:
	hg = base.B2i32(cg == 0)
	if cg == 0 {
		au = at
		ch = hg
		ci = aV
		cj = aW
		goto i
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hh = p7
	hi = hg
	goto bM
bN:
	hl = ch
	hm = au
	goto bQ
bO:
	hk = au
	goto bP
bR:
	ho = ck
	hp = dM
	goto bS
bU:
	hq = 1
	m.StepsLeft = b - 1
	qc = Fn8639(m, s, hq)
	a = m.M
	b = m.StepsLeft
	qd = m.G1
	if qd == hq {
		h = s
		i = t
		j = dP
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 14
		goto a
	}
	dQ = qc
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	cl = c + 32
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3362(m, B, 4692, cl)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		h = s
		i = t
		j = cl
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 15
		goto a
	}
	goto bZ
b0:
	aX = cl
	goto b1
b2:
	hr = qh
	goto b3
b4:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(e == 16) != 0 {
		goto fn
	}
	dR = aX
fo:
	qm = m.G1
	if qm == 0 {
		goto fp
	}
	cm = dR
fq:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(e == 17) != 0 {
		goto fr
	}
fs:
	ht = cm
	goto b5
fn:
	hs = 1
	m.StepsLeft = b - 1
	qk = Fn8639(m, s, hs)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == hs {
		h = s
		i = t
		j = aX
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 16
		goto a
	}
	dR = qk
	goto fo
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	cm = c + 32
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3362(m, t, 4692, cm)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		h = s
		i = t
		j = cm
		k = B
		l = ad
		n = U
		o = f
		p = g
		q = 17
		goto a
	}
	goto fs
b6:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	cn = hu
	aY = c + 16
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3362(m, t, 4693, aY)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		h = s
		i = t
		j = cn
		k = aY
		l = ad
		n = U
		o = f
		p = g
		q = 18
		goto a
	}
	goto b9
ca:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	qt = base.B2i32(ae == 0)
	if ae == 0 {
		cq = s
		d9 = qt
		ea = cn
		eb = aY
		ec = ae
		ed = U
		ee = f
		ef = g
		goto w
	}
	hv = 0
	af = ae
	ag = ae + 12
	av = ae + 20
	goto cb
cd:
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ&8192 == 0 {
		goto ft
	}
	hx = base.B2i32(uint32(V) < uint32(int32(uint32(aZ)>>15)&127))
	if uint32(V) < uint32(int32(uint32(aZ)>>15)&127) {
		hB = ag
		hC = hx
		goto ac
	}
	hy = ag
	hz = hx
fu:
	hA = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hA
	qx = *(*int32)(unsafe.Add(a, uint32(hA)))
	cq = s
	d9 = qx
	ea = ah
	eb = hy
	ec = af
	ed = ag
	ee = hz
	ef = av
	goto w
ac:
	qy = *(*int32)(unsafe.Add(a, uint32(ah+hB)))
	ai = qy
	dT = hC
	goto ce
ft:
	qv = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if qv <= V {
		hy = dS
		hz = aZ
		goto fu
	}
	qw = *(*int32)(unsafe.Add(a, uint32(av)))
	hB = qw
	hC = aZ
	goto ac
cf:
	hD = 1
	m.StepsLeft = b - 1
	qA = Fn8639(m, s, hD)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == hD {
		h = s
		i = V
		j = ah
		k = ai
		l = af
		n = ag
		o = dT
		p = av
		q = 19
		goto a
	}
	dU = qA
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	a0 = c + 32
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3362(m, ai, 4692, a0)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		h = s
		i = V
		j = ah
		k = ai
		l = af
		n = ag
		o = a0
		p = av
		q = 20
		goto a
	}
	goto ck
cl:
	V = V + 1
	ah = ah + 4
	dS = ai
	hw = a0
	goto cc
cm:
	a9 = *(*int32)(unsafe.Add(a, _consts[84]))
	hE = a9 + 652
	dV = 0
	dW = *(*int32)(unsafe.Add(a, uint32(hE)))
	if dW <= dV {
		d0 = dV
		goto ad
	}
	if 174 < uint32(r) {
		goto fv
	}
	co = r
fw:
	hF = *(*int32)(unsafe.Add(a, uint32(a9+664)))
	hG = 2
	hH = hF + dW<<(uint(hG)%32)
	hI = 1
	hJ = dW - hI
	dX = co & hJ
	hK = *(*int32)(unsafe.Add(a, uint32(hH+dX<<(uint(hG)%32))))
	if co != int32(uint32(hK)>>(uint(hI)%32)) {
		goto fx
	}
	hP = dX
fy:
	qH = *(*int32)(unsafe.Add(a, uint32(hF+hP<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = qH
	d0 = 1
ad:
	if d0 == 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if d1 <= 0 {
		goto ae
	}
	if 174 < uint32(r) {
		goto fz
	}
	cp = r
fA:
	hQ = *(*int32)(unsafe.Add(a, uint32(a9+664)))
	hR = 2
	d2 = hQ + d1<<(uint(hR)%32)
	hS = 1
	hT = d1 - hS
	d3 = cp & hT
	d4 = *(*int32)(unsafe.Add(a, uint32(d2+d3<<(uint(hR)%32))))
	if cp != int32(uint32(d4)>>(uint(hS)%32)) {
		goto fB
	}
	d8 = d3
	hX = d4
fC:
	hY = d2 + d8<<2
	if hX&1 == 0 {
		goto fD
	}
fE:
	h0 = a9 + 656
	qJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = qJ - h1
	*(*int32)(unsafe.Add(a, uint32(hQ+d8<<2))) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = qK & h1
ae:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qL = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = qL | 8388608
	goto b
fv:
	co = int32(uint32(r) >> 4)
	goto fw
fx:
	hL = dX
	dY = 1
	hM = hK
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hM&1 == 0 {
		d0 = dV
		goto ad
	}
	hN = 1
	dZ = (hL + dY) & hJ
	hO = *(*int32)(unsafe.Add(a, uint32(hH+dZ<<2)))
	if co != int32(uint32(hO)>>(uint(hN)%32)) {
		hL = dZ
		dY = dY + hN
		hM = hO
		goto fF
	}
	hP = dZ
	goto fy
fz:
	cp = int32(uint32(r) >> 4)
	goto fA
fB:
	d5 = 1
	hU = d3
	hV = d4
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hV&1 == 0 {
		goto ae
	}
	hW = 1
	d6 = (d5 + hU) & hT
	d7 = *(*int32)(unsafe.Add(a, uint32(d2+d6<<2)))
	if cp != int32(uint32(d7)>>(uint(hW)%32)) {
		d5 = d5 + hW
		hU = d6
		hV = d7
		goto fG
	}
	d8 = d6
	hX = d7
	goto fC
fD:
	hZ = a9 + 660
	qI = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = qI - 1
	goto fE
cn:
	qN = *(*int32)(unsafe.Add(a, uint32(cq)))
	h3 = qN
	goto co
cq:
	*(*int32)(unsafe.Add(a, uint32(W))) = eg | 8388608
	cr = *(*int32)(unsafe.Add(a, uint32(W+8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if ei&15 != 11 {
		cs = ei
		ct = eh
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(cr+8)))
	if be == 0 {
		cs = ei
		ct = be
		goto af
	}
	qP = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = qP | 8388608
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = qQ
	ct = be
af:
	qR = base.B2i32(cs&16 == 0)
	if cs&16 == 0 {
		ax = W
		cx = qR
		ay = cr
		K = ct
		L = ba
		N = bb
		O = bc
		P = bd
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	qS = *(*int32)(unsafe.Add(a, _consts[84]))
	cu = qS + 668
	cv = c + 32
	cw = ct
	goto cr
cs:
	m.StepsLeft = b - 1
	qU = Fn7446(m, cu, W, 4673, cv)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		h = W
		i = cu
		j = cv
		k = cw
		l = ba
		n = bb
		o = bc
		p = bd
		q = 21
		goto a
	}
	h5 = qU
	goto ct
cu:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qX = base.B2i32(aw == 0)
	if aw == 0 {
		ax = W
		cx = aw
		ay = qX
		K = cw
		L = ba
		N = bb
		O = bc
		P = bd
		goto j
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aw)))
	h6 = qY | 8388608
	*(*int32)(unsafe.Add(a, uint32(aw))) = h6
	h7 = aw
	h8 = h6
	goto cv
cw:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if q0&32 == 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+1)))
	v = h9
	cy = base.B2i32(q1&64 == 0)
	goto cx
cy:
	ej = 0
	q4 = m.G1
	if q4 == 2 {
		goto fH
	}
	ib = ej
	ic = ej
fI:
	rb = m.G1
	if rb == 2 {
		goto fJ
	}
	id = ej
fK:
	ri = m.G1
	if ri == 0 {
		goto fL
	}
	cz = ib
	cA = ic
fM:
	rl = m.G1
	if rl == 0 {
		goto fN
	}
	cB = cz
fO:
	rn = m.G1
	ih = 0
	if base.B2i32(rn == ih)|base.B2i32(id == ih) != 0 {
		goto fP
	}
	ii = cB
fQ:
	ek = ii
ag:
	rq = m.G1
	if rq == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	rA = m.G1
	if rA == 1 {
		h = v
		i = cy
		j = ay
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 22
		goto a
	}
	X = ik
	goto cz
fH:
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 - 8
	q8 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ib = q9
	ic = ra
	goto fI
fS:
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = 0
	rt = m.G2
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(rt))) = rv + 4
	rw = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = cB
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = cA
	rx = m.G2
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = rz + 8
	ik = 0
	goto ah
fJ:
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re - 4
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	id = rh
	goto fK
fL:
	rj = m.G0
	ie = rj - 16
	m.G0 = ie
	rk = *(*int32)(unsafe.Add(a, _consts[82]))
	cz = rk
	cA = ie
	goto fM
fN:
	if cz == 0 {
		goto fT
	}
	rm = *(*int32)(unsafe.Add(a, _consts[83]))
	if rm == 0 {
		ek = cz
		goto ag
	}
	ig = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = ig
	cB = ig
	goto fO
fT:
	ek = 18715472
	goto ag
fP:
	m.StepsLeft = b - 1
	ro = Fn8833(m, cB)
	a = m.M
	b = m.StepsLeft
	rp = m.G1
	if rp == 1 {
		goto fS
	}
	ii = ro
	goto fQ
fR:
	m.G0 = cA + 16
	ik = ek
	goto ah
cA:
	rC = base.B2i32(X == 0)
	if X == 0 {
		em = rC
		goto p
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if il != 0 {
		em = il
		goto p
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	if el != 0 {
		em = el
		goto p
	}
	eo = el
	cC = v + 16
	goto x
p:
	en = em
	goto cB
cC:
	m.StepsLeft = b - 1
	rE = Fn3361(m, v, X)
	a = m.M
	b = m.StepsLeft
	rF = m.G1
	if rF == 1 {
		h = v
		i = X
		j = en
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 23
		goto a
	}
	im = rE
	goto cD
cE:
	rH = *(*int32)(unsafe.Add(a, uint32(cC+24)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	az = rH
	cD = base.B2i32(rI&64 == 0)
	goto cF
cG:
	ep = 0
	rL = m.G1
	if rL == 2 {
		goto fU
	}
	io = ep
	ip = ep
fV:
	rS = m.G1
	if rS == 2 {
		goto fW
	}
	iq = ep
fX:
	rZ = m.G1
	if rZ == 0 {
		goto fY
	}
	cE = io
	cF = ip
fZ:
	r2 = m.G1
	if r2 == 0 {
		goto f0
	}
	cG = cE
f1:
	r4 = m.G1
	it = 0
	if base.B2i32(r4 == it)|base.B2i32(iq == it) != 0 {
		goto f2
	}
	iu = cG
f3:
	eq = iu
ai:
	r7 = m.G1
	if r7 == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	sh = m.G1
	if sh == 1 {
		h = v
		i = az
		j = cD
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 24
		goto a
	}
	aj = iw
	goto cH
fU:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 8
	rP = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(rP)))
	rQ = *(*int32)(unsafe.Add(a, uint32(in)))
	rR = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = rQ
	ip = rR
	goto fV
f5:
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = 0
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 4
	sd = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = cG
	*(*int32)(unsafe.Add(a, uint32(iv)+4)) = cF
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 8
	iw = 0
	goto aj
fW:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	iq = rY
	goto fX
fY:
	r0 = m.G0
	ir = r0 - 16
	m.G0 = ir
	r1 = *(*int32)(unsafe.Add(a, _consts[82]))
	cE = r1
	cF = ir
	goto fZ
f0:
	if cE == 0 {
		goto f6
	}
	r3 = *(*int32)(unsafe.Add(a, _consts[83]))
	if r3 == 0 {
		eq = cE
		goto ai
	}
	is = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = is
	cG = is
	goto f1
f6:
	eq = 18715472
	goto ai
f2:
	m.StepsLeft = b - 1
	r5 = Fn8833(m, cG)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		goto f5
	}
	iu = r5
	goto f3
f4:
	m.G0 = cF + 16
	iw = eq
	goto aj
cI:
	if aj == 0 {
		goto ak
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aj+72))))
	if sj != 0 {
		goto ak
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(aj+73))))
	if sk == 0 {
		bf = v + 16
		goto y
	}
ak:
	goto cJ
cK:
	m.StepsLeft = b - 1
	sm = Fn3361(m, v, aj)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		h = v
		i = az
		j = aj
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 25
		goto a
	}
	ix = sm
	goto cL
cM:
	cH = 0
	sp = m.G1
	if sp == 2 {
		goto f7
	}
	er = v
	cI = bf
	aA = r
	iy = cH
	iz = cH
f8:
	sz = m.G1
	if sz == 2 {
		goto f9
	}
	es = cH
ga:
	sG = m.G1
	if sG == 0 {
		goto gb
	}
	et = cH
	aB = iy
	cJ = iz
gc:
	sI = m.G1
	if sI == 0 {
		goto gd
	}
	iC = et
ge:
	sL = m.G1
	if iC != 0 {
		goto gf
	}
	iD = 1
gg:
	if iD != 0 {
		goto gh
	}
	iG = aA
	iH = aB
gi:
	sU = m.G1
	if sU == 0 {
		goto gj
	}
e:
	sW = m.G1
	if sW == 0 {
		goto gk
	}
al:
	s6 = m.G1
	if s6 == 1 {
		h = v
		i = az
		j = bf
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 26
		goto a
	}
	goto cN
f7:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 20
	st = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(st)))
	su = *(*int32)(unsafe.Add(a, uint32(bg)))
	sv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	sx = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	sy = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	er = su
	cI = sv
	aA = sw
	iy = sx
	iz = sy
	goto f8
am:
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = iK
	sZ = m.G2
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = s1 + 4
	s2 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = er
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = cJ
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 20
	goto al
f9:
	sA = m.G2
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = sC - 4
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	es = sF
	goto ga
gb:
	sH = m.G0
	iA = sH - 16
	m.G0 = iA
	iB = *(*int32)(unsafe.Add(a, uint32(cI+24)))
	et = base.B2i32(iB == 0)
	aB = iB
	cJ = iA
	goto gc
gd:
	if et != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	sJ = Fn7956(m, aB, aA, cJ+12)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		goto e
	}
	sK = *(*int32)(unsafe.Add(a, _consts[49]))
	iC = sK
	goto ge
gf:
	iD = sL
	goto gg
gh:
	sM = m.G1
	iE = 0
	if base.B2i32(sM == iE)|base.B2i32(es == iE) != 0 {
		goto gl
	}
	Y = aB
gm:
	sP = m.G1
	if sP == 0 {
		goto gn
	}
	eu = aA
gp:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(es == 1) != 0 {
		goto gq
	}
gr:
	sT = m.G1
	if sT == 0 {
		goto e
	}
	iG = eu
	iH = Y
	goto gi
gl:
	m.StepsLeft = b - 1
	sN = Fn7967(m, aB)
	a = m.M
	b = m.StepsLeft
	sO = m.G1
	if sO == 1 {
		iI = aA
		iJ = aB
		iK = 0
		goto am
	}
	Y = sN
	goto gm
gn:
	m.StepsLeft = b - 1
	sQ = Fn7962(m, Y, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI+24))) = Y
	if Y == 0 {
		goto e
	}
	if Y&3 != 0 {
		goto e
	}
	eu = sQ
	goto gp
gq:
	m.StepsLeft = b - 1
	Fn4436(m, er, Y)
	a = m.M
	b = m.StepsLeft
	iF = 1
	sS = m.G1
	if sS == iF {
		iI = eu
		iJ = Y
		iK = iF
		goto am
	}
	goto gr
gj:
	m.StepsLeft = b - 1
	sV = Fn7962(m, iH, iG)
	a = m.M
	b = m.StepsLeft
	goto e
gk:
	m.G0 = cJ + 16
	goto al
cO:
	s8 = *(*int32)(unsafe.Add(a, uint32(v+40)))
	if az == s8 {
		goto b
	}
	ev = v + 16
	goto cP
cQ:
	cK = 0
	ta = m.G1
	if ta == 2 {
		goto gs
	}
	ew = v
	cL = ev
	aC = r
	iL = cK
	iM = cK
gt:
	tk = m.G1
	if tk == 2 {
		goto gu
	}
	ex = cK
gv:
	tr = m.G1
	if tr == 0 {
		goto gw
	}
	ey = cK
	aD = iL
	cM = iM
gx:
	tt = m.G1
	if tt == 0 {
		goto gy
	}
	iP = ey
gz:
	tw = m.G1
	if iP != 0 {
		goto gA
	}
	iQ = 1
gB:
	if iQ != 0 {
		goto gC
	}
	iT = aC
	iU = aD
gD:
	tF = m.G1
	if tF == 0 {
		goto gE
	}
f:
	tH = m.G1
	if tH == 0 {
		goto gF
	}
an:
	tR = m.G1
	if tR == 1 {
		h = v
		i = ev
		j = bf
		k = K
		l = L
		n = N
		o = O
		p = P
		q = 27
		goto a
	}
	goto b
gs:
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td - 20
	te = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(te)))
	tf = *(*int32)(unsafe.Add(a, uint32(bi)))
	tg = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	th = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ti = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	tj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	ew = tf
	cL = tg
	aC = th
	iL = ti
	iM = tj
	goto gt
ao:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = iX
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ew
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = iV
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = iW
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = cM
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 20
	goto an
gu:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 4
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	ex = tq
	goto gv
gw:
	ts = m.G0
	iN = ts - 16
	m.G0 = iN
	iO = *(*int32)(unsafe.Add(a, uint32(cL+24)))
	ey = base.B2i32(iO == 0)
	aD = iO
	cM = iN
	goto gx
gy:
	if ey != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tu = Fn7956(m, aD, aC, cM+12)
	a = m.M
	b = m.StepsLeft
	if tu == 0 {
		goto f
	}
	tv = *(*int32)(unsafe.Add(a, _consts[49]))
	iP = tv
	goto gz
gA:
	iQ = tw
	goto gB
gC:
	tx = m.G1
	iR = 0
	if base.B2i32(tx == iR)|base.B2i32(ex == iR) != 0 {
		goto gG
	}
	Z = aD
gH:
	tA = m.G1
	if tA == 0 {
		goto gI
	}
	ez = aC
gJ:
	tC = m.G1
	if base.B2i32(tC == 0)|base.B2i32(ex == 1) != 0 {
		goto gK
	}
gL:
	tE = m.G1
	if tE == 0 {
		goto f
	}
	iT = ez
	iU = Z
	goto gD
gG:
	m.StepsLeft = b - 1
	ty = Fn7967(m, aD)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		iV = aC
		iW = aD
		iX = 0
		goto ao
	}
	Z = ty
	goto gH
gI:
	m.StepsLeft = b - 1
	tB = Fn7962(m, Z, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cL+24))) = Z
	if Z == 0 {
		goto f
	}
	if Z&3 != 0 {
		goto f
	}
	ez = tB
	goto gJ
gK:
	m.StepsLeft = b - 1
	Fn4436(m, ew, Z)
	a = m.M
	b = m.StepsLeft
	iS = 1
	tD = m.G1
	if tD == iS {
		iV = ez
		iW = Z
		iX = iS
		goto ao
	}
	goto gL
gE:
	m.StepsLeft = b - 1
	tG = Fn7962(m, iU, iT)
	a = m.M
	b = m.StepsLeft
	goto f
gF:
	m.G0 = cM + 16
	goto an
cR:
	iY = *(*int32)(unsafe.Add(a, _consts[84]))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+uint32(_consts[86]))))
	if tT == 1 {
		goto gM
	}
gN:
	tU = *(*int32)(unsafe.Add(a, _consts[49]))
	if tU != 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, _consts[84]))
	tV = *(*int32)(unsafe.Add(a, uint32(cN+184)))
	tW = *(*int32)(unsafe.Add(a, uint32(cN+44)))
	if tV == tW {
	}
	eA = cN + 48
	tX = *(*int32)(unsafe.Add(a, uint32(eA)))
	iZ = tX - 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = iZ
	*(*int32)(unsafe.Add(a, uint32(c+28))) = iZ
	tY = *(*int32)(unsafe.Add(a, uint32(eA)))
	if tY == 0 {
		goto gO
	}
gP:
	goto k
gM:
	base.MemoryFill(m, iY+744, int32(0), int32(4093))
	goto gN
gO:
	*(*int32)(unsafe.Add(a, uint32(cN+44))) = 0
	goto gP
cS:
	m.G0 = c + 48
	goto cT
}
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, gH, gI, gJ, gK, gL, D, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, dU, c, d, v, N, ai, aj, dV, B, ak, w, gX, gY, gZ int32
	var g0, g1, g2, g3, g, g4, g5, dW, aL, e, g6, dX, dY, g7, dZ, d0 int32
	var aM, bK, aN, g8, al, d1, bL, bM, bN, g9, d2, ha, hb, d3, d4, hc int32
	var bO, hd, bP, he, hf, U, C, bQ, h, hg, hh, d5, bR, d6, hi, hj int32
	var aO, hk, d7, hl, hm, d8, bS, d9, hn, ho, Y, hp, bT, bU, aP, H int32
	var bV, hq, aQ, hr, hs, ht, hu, hv, aR, hw, hx, hy, hz, O, Z, am int32
	var ea, hA, hB, hC, hD, hE, hF, hG, bW, hH, aa, hI, hJ, eb, ec, ed int32
	var aS, aT, hK, bX, ee, hL, ef, hM, hN, hO, eg, hP, eh, aU, aV, hQ int32
	var hR, bY, hS, ei, hT, hU, ej, ek, el, em, hV, hW, hX, hY, hZ, h0 int32
	var aW, h1, h2, h3, en, eo, h4, ab, h5, bZ, aX, h6, h7, h8, ac, an int32
	var ao, h9, ep, eq, b0, V, W, ia, aY, ib, er, b1, ic, id, ie, b2 int32
	var ig, es, ih, et, ii, eu, ev, aZ, b3, I, ij, ap, ew, b4, b5, b6 int32
	var ik, il, im, ex, ad, in, io, ey, ip, iq, aq, ar, f, ir, ez, is int32
	var it, iu, b7, iv, a0, iw, ix, eA, iy, iz, P, iA, eB, b8, iB, iC int32
	var iD, iE, iF, iG, iH, iI, a1, iJ, iK, iL, iM, iN, iO, iP, iQ, eC int32
	var iR, iS, eD, iT, iU, iV, iW, iX, iY, eE, iZ, i0, i1, i2, i3, eF int32
	var i4, x, i5, eG, eH, eI, a2, i6, b9, a3, i7, as, at, z, i8, i9 int32
	var eJ, ca, cb, ja, jb, jc, jd, je, jf, jg, jh, a4, ji, jj, jk, jl int32
	var jm, jn, jo, jp, eK, eL, jq, jr, eM, js, jt, ju, jv, jw, jx, eN int32
	var jy, jz, jA, jB, jC, eO, jD, eP, a5, y, jE, a6, jF, cc, jG, jH int32
	var jI, jJ, jK, eQ, jL, jM, eR, cd, jN, jO, jP, jQ, jR, jS, jT, ce int32
	var jU, jV, a7, jW, eS, jX, jY, J, jZ, j0, cf, j1, j2, eT, j3, j4 int32
	var j5, eU, eV, eW, j6, j7, j8, j9, ka, kb, eX, kc, kd, ke, eY, kf int32
	var F, kg, a8, kh, cg, ch, ki, kj, ci, kk, kl, a9, ba, km, bb, kn int32
	var au, ko, kp, kq, kr, ks, bc, kt, ku, kv, kw, bd, eZ, e0, e1, kx int32
	var ky, kz, kA, kB, kC, kD, e2, kE, kF, cj, e3, e4, e5, e6, e7, kG int32
	var be, kH, e8, bf, e9, bg, kI, fa, kJ, fb, fc, fd, fe, ff, kK, ck int32
	var cl, kL, fg, kM, kN, kO, kP, kQ, kR, kS, kT, bh, kU, kV, kW, kX int32
	var fh, kY, kZ, k0, k1, cm, fi, fj, av, k2, bi, k3, bj, k4, k5, k6 int32
	var k7, k8, cn, k9, la, lb, Q, aw, fk, lc, ld, le, lf, lg, lh, li int32
	var co, lj, ae, lk, ll, fl, fm, fn, bk, bl, lm, cp, fo, ln, fp, lo int32
	var lp, lq, fq, lr, fr, ls, lt, bm, bn, lu, fs, lv, lw, ft, fu, fv int32
	var lx, ly, lz, lA, lB, lC, cq, lD, lE, lF, fw, lG, A, lH, lI, lJ int32
	var bo, R, lK, lL, lM, cr, lN, bp, lO, lP, lQ, fx, lR, lS, ax, lT int32
	var bq, lU, lV, lW, br, bs, lX, lY, lZ, l5, bt, l6, l7, l8, fy, l9 int32
	var fz, fA, ma, mb, cs, mc, fB, fC, fD, fE, fF, bu, ay, K, S, T int32
	var md, me, bv, mf, mg, mh, mi, mj, mk, ct, ml, mm, mn, bw, fG, cu int32
	var mo, mp, mq, mr, ms, mt, mu, fH, mv, mw, L, fI, fJ, mx, fK, fL int32
	var fM, fN, my, cv, cw, bx, mz, fO, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, cx, mJ, mK, mL, fP, mM, cy, mN, fQ, X, by, mO, mP, bz, mQ int32
	var mR, mS, fR, mT, fS, bA, az, mU, mV, fT, fU, cz, mW, fV, mX, mY int32
	var mZ, m0, m1, m2, m3, m4, fW, fX, m5, m6, m7, m8, m9, na, nb, nc int32
	var nd, fY, cA, aA, ne, nf, fZ, ng, f0, nh, ni, nj, f1, nk, nl, f2 int32
	var f3, f4, f5, cB, cC, nm, nn, bB, no, np, cD, nq, f6, nr, f7, f8 int32
	var f9, cE, cF, cG, cH, cI, cJ, cK, ns, nt, ga, cL, gb, nu, nv, bC int32
	var nw, gc, aB, nx, cM, ny, nz, nA, nB, nC, af, nD, nE, nF, nG, nH int32
	var nI, cN, cO, cP, bD, gd, ge, nJ, nK, nL, nM, nN, nO, nP, gf, nQ int32
	var nR, cQ, gg, cR, cS, nS, gh, nT, nU, gi, nV, nW, nX, nY, nZ, n0 int32
	var n1, ag, n2, n3, n4, gj, n5, cT, n6, gk, gl, gm, n7, gn, gp, cU int32
	var n8, aC, ah, aD, aE, aF, aG, aH, aI, aJ, aK, n9, oa, ob, gq, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, oc, od, bE, oe, of, og, gr, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, oh, oi, bF, oj, ok, ol, dd, bG int32
	var de, df, dg, dh, di, dj, dk, dl, om, on, oo, gs, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, op, oq, bH, or, os, ot, gt, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, ou, ov, bI, ow, ox, oy, gu int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, oz, oA, bJ, oB, oC int32
	var oD, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, oE, oF, dT int32
	var oG, oH, oI, i, j, k, l, n, o, p, q, r, s, t, u, oJ int32
	var oK, oL, oM, oN, oO, E, oP, oQ, oR int32
	_, _, _, _ = j2, lV, nh, nk
	G = 0
	gH = m.G1
	if gH == 2 {
		goto D
	}
	dU = l0
	c = l1
	d = l2
	v = l3
	N = l4
	ai = G
	aj = G
	dV = G
	B = G
	ak = G
	w = G
E:
	gX = m.G1
	if gX == 2 {
		goto F
	}
	g = G
G:
	g4 = m.G1
	if g4 == 0 {
		goto H
	}
	aL = dU
	e = dV
I:
	g6 = m.G1
	if g6 == 0 {
		goto J
	}
	aM = aL
	bK = ai
	aN = ak
K:
	g8 = m.G1
	if g8 == 0 {
		goto L
	}
	bM = bK
	bN = aj
M:
	g9 = m.G1
	d2 = 0
	if base.B2i32(g9 == d2)|base.B2i32(g == d2) != 0 {
		goto N
	}
O:
	hb = m.G1
	if hb == 0 {
		goto P
	}
	d3 = bM
	d4 = bN
Q:
	hc = m.G1
	if hc == 0 {
		goto R
	}
	U = aM
	C = d3
	bQ = d4
	h = aN
S:
	hg = m.G1
	if hg == 0 {
		goto T
	}
	aP = U
	H = N
	bV = bQ
U:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
	ab = bV
W:
	h5 = m.G1
	if h5 == 0 {
		goto X
	}
	aX = aP
Y:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 2) != 0 {
		goto Z
	}
aa:
	h8 = m.G1
	if h8 == 0 {
		b0 = aX
		V = H
		W = ab
		goto h
	}
	ac = aX
	an = H
	ao = ab
b:
	h9 = m.G1
	if h9 == 0 {
		goto ab
	}
	eq = ac
ac:
	b0 = eq
	V = an
	W = ao
h:
	ia = m.G1
	if ia != 0 {
		goto ad
	}
	aY = base.B2i32(d != 2)
ae:
	ib = m.G1
	if ib == 0 {
		goto af
	}
	b1 = aY
ag:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 3) != 0 {
		goto ah
	}
	b2 = b1
ai:
	ig = m.G1
	if ig == 0 {
		f9 = b2
		cE = d
		cF = v
		cG = V
		cH = C
		cI = W
		cJ = B
		cK = w
		goto aj
	}
	es = b2
ak:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	aZ = es
	b3 = V
	I = W
am:
	ij = m.G1
	if ij == 0 {
		goto an
	}
	b5 = b3
	b6 = B
ao:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 4) != 0 {
		goto ap
	}
aq:
	im = m.G1
	if im == 0 {
		goto ar
	}
	ex = b5
	ad = b6
as:
	in = m.G1
	if in == 0 {
		goto at
	}
	aq = aZ
	ar = ex
	f = C
au:
	ir = m.G1
	if ar != 0 {
		goto av
	}
	ez = 1
aw:
	if ez != 0 {
		goto ax
	}
	a0 = ar
ay:
	iw = m.G1
	if iw == 0 {
		goto az
	}
aA:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(g == 6) != 0 {
		goto aB
	}
	P = a0
aC:
	iA = m.G1
	if iA == 0 {
		goto aD
	}
	b8 = aq
aE:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(g == 7) != 0 {
		goto aF
	}
	x = b8
aG:
	i5 = m.G1
	if i5 == 0 {
		goto aH
	}
	as = P
	at = I
	z = ad
aI:
	i8 = m.G1
	if i8 == 0 {
		goto aJ
	}
	cb = as
aK:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 8) != 0 {
		goto aL
	}
	eP = at
aM:
	a5 = cb
	y = eP
i:
	jE = m.G1
	if jE != 0 {
		goto aN
	}
	a6 = f + 12
aO:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 9) != 0 {
		goto aP
	}
	F = a5
aQ:
	kg = m.G1
	if kg == 0 {
		goto aR
	}
	a8 = a6
aS:
	kh = m.G1
	if kh == 0 {
		goto aT
	}
	ch = a8
aU:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(g == 10) != 0 {
		goto aV
	}
aW:
	ci = ch
j:
	kk = m.G1
	if kk == 0 {
		goto aX
	}
	a9 = ci
	ba = F
aY:
	km = m.G1
	if km == 0 {
		goto aZ
	}
	bb = a9
a0:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(g == 11) != 0 {
		goto a1
	}
a2:
	fh = bb
a3:
	kY = m.G1
	if kY == 0 {
		goto a4
	}
	av = fh
a5:
	k2 = m.G1
	if k2 == 0 {
		goto a6
	}
	bi = ba
a7:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(g == 12) != 0 {
		goto a8
	}
	A = av
a9:
	lH = m.G1
	if lH == 0 {
		goto ba
	}
	bo = bi
	R = w
bb:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(g == 13) != 0 {
		goto bc
	}
	cr = bo
bd:
	lN = m.G1
	if lN != 0 {
		goto be
	}
	bp = base.B2i32(cr == 0)
bf:
	lO = m.G1
	if bp|lO == 0 {
		goto bg
	}
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(g == 14) != 0 {
		goto bh
	}
	ax = bp
bi:
	lT = m.G1
	if lT == 0 {
		goto bj
	}
	bq = z
bk:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(g == 15) != 0 {
		goto bl
	}
bm:
	br = ax
	bs = bq
bn:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(g == 16) != 0 {
		goto bo
	}
bp:
	lZ = m.G1
	if lZ == 0 {
		goto bq
	}
	bt = br
br:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(g == 17) != 0 {
		goto bs
	}
	fy = d
bt:
	l9 = m.G1
	if l9 == 0 {
		goto bu
	}
	fD = fy
	fE = A
	fF = bt
bv:
	bu = fD
	ay = fE
	K = fF
	S = bs
	T = R
c:
	md = m.G1
	if md == 0 {
		goto bw
	}
	bv = bu
bx:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(g == 18) != 0 {
		goto by
	}
	cy = bv
bz:
	mN = m.G1
	if mN == 0 {
		goto bA
	}
	X = cy
	by = ay
bB:
	mO = m.G1
	if mO == 0 {
		goto bC
	}
	bz = by
bD:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(g == 19) != 0 {
		goto bE
	}
	fR = bz
bF:
	mT = m.G1
	if mT == 0 {
		goto bG
	}
	bA = fR
	az = K
bH:
	mU = m.G1
	if mU == 0 {
		goto bI
	}
	cz = x
bJ:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(g == 20) != 0 {
		goto bK
	}
bL:
	nc = m.G1
	if nc == 0 {
		goto bM
	}
	fY = az
bN:
	cA = cz
	aA = fY
k:
	ne = m.G1
	if ne == 0 {
		goto bO
	}
	f3 = cA
	f4 = bA
bP:
	f5 = f3
	cB = f4
	cC = aA
bQ:
	nm = m.G1
	if nm == 0 {
		goto bR
	}
	f8 = f5
bS:
	f9 = f8
	cE = X
	cF = cB
	cG = cC
	cH = f
	cI = y
	cJ = S
	cK = T
aj:
	ns = m.G1
	if ns == 0 {
		goto bT
	}
	bC = f9
bU:
	nw = m.G1
	if nw == 0 {
		goto bV
	}
	aB = bC
bW:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(g == 21) != 0 {
		goto bX
	}
	cT = c
bY:
	n6 = m.G1
	if n6 == 0 {
		gp = aB
		cU = cT
		goto bZ
	}
	gk = aB
	gl = cT
b0:
	if h != 0 {
		goto b1
	}
	gm = 0
b2:
	n7 = m.G1
	if n7 != 0 {
		goto b3
	}
	gn = gm
b4:
	gp = gk
	cU = gn
bZ:
	n8 = m.G1
	if n8 == 0 {
		goto b5
	}
	aC = gp
	ah = cU
	aD = cE
	aE = cF
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	aJ = h
	aK = cK
d:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(g == 22) != 0 {
		goto b6
	}
b7:
	ob = m.G1
	if ob == 0 {
		goto b8
	}
	gq = aC
	cV = ah
	cW = aD
	cX = aE
	cY = aF
	cZ = aG
	c0 = aH
	c1 = aI
	c2 = aJ
	c3 = aK
b9:
	oc = m.G1
	if oc == 0 {
		goto ca
	}
	bE = gq
cb:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(g == 23) != 0 {
		goto cc
	}
cd:
	og = m.G1
	if og == 0 {
		goto ce
	}
	gr = bE
	c4 = cV
	c5 = cW
	c6 = cX
	c7 = cY
	c8 = cZ
	c9 = c0
	da = c1
	db = c2
	dc = c3
cf:
	oh = m.G1
	if oh == 0 {
		goto cg
	}
	bF = gr
ch:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(g == 24) != 0 {
		goto ci
	}
cj:
	ol = m.G1
	if ol == 0 {
		goto ck
	}
	dd = bF
	bG = c4
	de = c5
	df = c6
	dg = c7
	dh = c8
	di = c9
	dj = da
	dk = db
	dl = dc
cl:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(g == 25) != 0 {
		goto cm
	}
cn:
	oo = m.G1
	if oo == 0 {
		goto co
	}
	gs = dd
	dm = bG
	dn = de
	do = df
	dp = dg
	dq = g
	dr = dh
	ds = di
	dt = e
	du = dj
	dv = dk
	dw = dl
cp:
	op = m.G1
	if op == 0 {
		goto cq
	}
	bH = gs
cr:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(dq == 26) != 0 {
		goto cs
	}
ct:
	ot = m.G1
	if ot == 0 {
		goto cu
	}
	gt = bH
	dx = dm
	dy = dn
	dz = do
	dA = dp
	dB = dq
	dC = dr
	dD = ds
	dE = dt
	dF = du
	dG = dv
	dH = dw
cv:
	ou = m.G1
	if ou == 0 {
		goto cw
	}
	bI = gt
cx:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(dB == 27) != 0 {
		goto cy
	}
cz:
	oy = m.G1
	if oy == 0 {
		goto cA
	}
	gu = bI
	dI = dx
	dJ = dy
	dK = dz
	dL = dA
	dM = dB
	dN = dC
	dO = dD
	dP = dE
	dQ = dF
	dR = dG
	dS = dH
cB:
	oz = m.G1
	if oz == 0 {
		goto cC
	}
	bJ = gu
cD:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(dM == 28) != 0 {
		goto cE
	}
cF:
	oD = m.G1
	if oD == 0 {
		goto cG
	}
	gv = bJ
	gw = dI
	gx = dJ
	gy = dK
	gz = dL
	gA = dM
	gB = dN
	gC = dO
	gD = dP
	gE = dQ
	gF = dR
	gG = dS
cH:
	oE = m.G1
	if oE == 0 {
		goto cI
	}
	dT = gv
cJ:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(gA == 29) != 0 {
		goto cK
	}
cL:
	oI = m.G1
	if oI == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 44
	gL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(D)))
	gN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gR = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dU = gM
	c = gW
	d = gN
	v = gO
	N = gP
	ai = gQ
	aj = gR
	dV = gS
	B = gT
	ak = gU
	w = gV
	goto E
a:
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = u
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 4
	oO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = t
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 44
	m.StepsLeft = b
	return 0
F:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g = g3
	goto G
H:
	g5 = m.G0
	dW = g5 - 16
	m.G0 = dW
	aL = base.B2i32(c == 0)
	e = dW
	goto I
J:
	if aL != 0 {
		aC = aL
		ah = c
		aD = d
		aE = v
		aF = N
		aG = ai
		aH = aj
		aI = B
		aJ = ak
		aK = w
		goto d
	}
	dX = c & 3
	if dX != 0 {
		aC = dX
		ah = c
		aD = d
		aE = v
		aF = N
		aG = ai
		aH = aj
		aI = B
		aJ = ak
		aK = w
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	g7 = base.B2i32(dY&31 != 12)
	if dY&31 != 12 {
		aC = g7
		ah = c
		aD = d
		aE = v
		aF = N
		aG = ai
		aH = aj
		aI = B
		aJ = ak
		aK = w
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d0 = dZ & -2
	aM = d0
	bK = d0
	aN = dZ
	goto K
L:
	al = bK
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = base.B2i32(al == 18084912)
	if al == 18084912 {
		d3 = al
		d4 = d1
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if bL != 0 {
		al = bL
		goto cN
	}
	bM = bL
	bN = d1
	goto M
N:
	m.StepsLeft = b - 1
	Fn3988(m, aM, 18084912)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		i = aM
		j = c
		k = d
		l = v
		n = N
		o = bM
		p = bN
		q = e
		r = B
		s = aN
		t = w
		u = 0
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bO = c + 20
	if aN&1 == 0 {
		goto cO
	}
	bP = bO
cP:
	he = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	hf = *(*int32)(unsafe.Add(a, _consts[87]))
	U = bP
	C = bO
	bQ = base.B2i32(hf != N)
	h = he
	goto S
cO:
	hd = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = hd
	goto cP
T:
	if bQ == 0 {
		goto cQ
	}
	Y = N
cR:
	hp = base.B2i32(Y&-3 == 0)
	if Y&-3 == 0 {
		ac = U
		an = Y
		ao = hp
		goto b
	}
	bT = U + 8
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 0 {
		gq = bT
		cV = c
		cW = d
		cX = v
		cY = Y
		cZ = C
		c0 = bU
		c1 = B
		c2 = h
		c3 = w
		goto b9
	}
	aP = bT
	H = Y
	bV = bU
	goto U
cQ:
	hh = m.G0
	d5 = 16
	bR = hh - d5
	m.G0 = bR
	d6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = d6
	hi = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	m.StepsLeft = b - 1
	hj = Fn8557(m, hi)
	a = m.M
	b = m.StepsLeft
	m.G0 = bR + d5
	aO = base.B2i32(hj != 0)
	hk = base.B2i32(v != 2)
	if v != 2 {
		ac = U
		an = aO
		ao = hk
		goto b
	}
	d7 = base.B2i32(d != 2)
	if d != 2 {
		ac = U
		an = aO
		ao = d7
		goto b
	}
	hl = base.B2i32(aO == 0)
	if aO == 0 {
		ac = U
		an = hl
		ao = d7
		goto b
	}
	hm = m.G0
	d8 = 16
	bS = hm - d8
	m.G0 = bS
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = d9
	hn = *(*int32)(unsafe.Add(a, uint32(d9+28)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+8)))
	m.G0 = bS + d8
	Y = ho
	goto cR
V:
	aQ = 0
	hr = m.G1
	if hr == 2 {
		goto cS
	}
	O = H
	Z = 18082768
	am = aQ
	ea = aQ
cT:
	hA = m.G1
	if hA == 2 {
		goto cU
	}
	bW = aQ
cV:
	hH = m.G1
	if hH != 0 {
		goto cW
	}
	aa = base.B2i32(O == 0)
cX:
	hI = m.G1
	if hI == 0 {
		goto cY
	}
	ed = aQ
	aS = am
	aT = aa
cZ:
	hK = m.G1
	if hK == 0 {
		goto c0
	}
c1:
	hL = m.G1
	ef = 0
	if base.B2i32(hL == ef)|base.B2i32(bW == ef) != 0 {
		goto c2
	}
c3:
	hN = m.G1
	if hN == 0 {
		goto c4
	}
c5:
	hO = m.G1
	if hO == 0 {
		goto c6
	}
	aU = aS
	aV = aT
e:
	hQ = m.G1
	if hQ == 0 {
		goto c7
	}
	bY = Z
c8:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(bW == 1) != 0 {
		goto c9
	}
da:
	hU = m.G1
	if hU == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eo = 1
	h4 = m.G1
	if h4 == eo {
		i = aP
		j = c
		k = d
		l = v
		n = H
		o = C
		p = bV
		q = e
		r = B
		s = h
		t = w
		u = eo
		goto a
	}
	ab = en
	goto W
cS:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 16
	hv = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)))
	hx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = hw
	Z = hx
	am = hz
	ea = hy
	goto cT
m:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = em
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = ek
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 16
	en = 0
	goto l
cU:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bW = hG
	goto cV
cW:
	aa = ea
	goto cX
cY:
	if aa != 0 {
		aU = am
		aV = aa
		goto e
	}
	if O&3 != 0 {
		aU = am
		aV = aa
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if hJ&31 != 12 {
		aU = am
		aV = aa
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O+16)))
	ec = eb & -2
	ed = ec
	aS = eb
	aT = ec
	goto cZ
c0:
	bX = ed
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bX {
		goto c5
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bX+52)))
	if ee != 0 {
		bX = ee
		goto dc
	}
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn3988(m, aT, Z)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		ej = Z
		ek = aS
		el = aT
		em = 0
		goto m
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	eg = O + 20
	if aS&1 != 0 {
		goto dd
	}
	hP = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = hP
de:
	en = eh
	goto l
dd:
	eh = eg
	goto de
c7:
	hR = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = hR
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3989(m, O, bY)
	a = m.M
	b = m.StepsLeft
	ei = 1
	hT = m.G1
	if hT == ei {
		ej = bY
		ek = aU
		el = aV
		em = ei
		goto m
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ab
	bZ = H & 3
	if bZ != 0 {
		b0 = bZ
		V = H
		W = ab
		goto h
	}
	aX = bZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4436(m, c, H)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		i = aX
		j = c
		k = d
		l = v
		n = H
		o = C
		p = ab
		q = e
		r = B
		s = h
		t = w
		u = 2
		goto a
	}
	goto aa
ab:
	ep = ac + 8
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = ep
	goto ac
ad:
	aY = b0
	goto ae
af:
	if aY != 0 {
		es = aY
		goto ak
	}
	er = base.B2i32(v != 2)
	if v != 2 {
		gr = er
		c4 = c
		c5 = d
		c6 = v
		c7 = V
		c8 = C
		c9 = W
		da = B
		db = h
		dc = w
		goto cf
	}
	b1 = er
	goto ag
ah:
	m.StepsLeft = b - 1
	id = Fn9073(m, c)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		i = b1
		j = c
		k = d
		l = v
		n = V
		o = C
		p = W
		q = e
		r = B
		s = h
		t = w
		u = 3
		goto a
	}
	b2 = id
	goto ai
al:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	ii = base.B2i32(et&31 != 12)
	if et&31 != 12 {
		dd = ii
		bG = c
		de = d
		df = v
		dg = V
		dh = C
		di = W
		dj = B
		dk = h
		dl = w
		goto cl
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ev = eu & -2
	aZ = eu
	b3 = ev
	I = ev
	goto am
an:
	ap = b3
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = base.B2i32(ap == 18084912)
	if ap == 18084912 {
		ex = ap
		ad = ew
		goto as
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if b4 != 0 {
		ap = b4
		goto df
	}
	b5 = b4
	b6 = ew
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3988(m, I, 18084912)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		i = aZ
		j = c
		k = d
		l = v
		n = b5
		o = C
		p = I
		q = e
		r = b6
		s = h
		t = w
		u = 4
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if aZ&1 == 0 {
		goto dg
	}
	ey = C
dh:
	ip = *(*int32)(unsafe.Add(a, _consts[88]))
	iq = *(*int32)(unsafe.Add(a, _consts[89]))
	aq = iq
	ar = ip
	f = ey
	goto au
dg:
	io = *(*int32)(unsafe.Add(a, uint32(C)))
	ey = io
	goto dh
av:
	ez = ir
	goto aw
ax:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(g == 5) != 0 {
		goto di
	}
	b7 = ar
dj:
	iv = m.G1
	if iv == 0 {
		goto dk
	}
dl:
	a0 = b7
	goto ay
di:
	m.StepsLeft = b - 1
	it = Fn7908(m, 16862787, 2)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		i = aq
		j = c
		k = d
		l = v
		n = ar
		o = f
		p = I
		q = e
		r = ad
		s = h
		t = w
		u = 5
		goto a
	}
	b7 = it
	goto dj
dk:
	*(*int32)(unsafe.Add(a, _consts[88])) = b7
	goto dl
az:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto aA
aB:
	eA = 1
	m.StepsLeft = b - 1
	iy = Fn8594(m, aq, a0, eA, e)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == eA {
		i = aq
		j = c
		k = d
		l = v
		n = a0
		o = f
		p = I
		q = e
		r = ad
		s = h
		t = w
		u = 6
		goto a
	}
	P = iy
	goto aC
aD:
	eB = base.B2i32(P == 2)
	if P == 2 {
		gs = eB
		dm = c
		dn = d
		do = v
		dp = P
		dq = g
		dr = f
		ds = I
		dt = e
		du = ad
		dv = h
		dw = w
		goto cp
	}
	b8 = eB
	goto aE
aF:
	iC = m.G1
	if iC == 2 {
		goto dm
	}
	a1 = P
dn:
	iJ = m.G1
	iK = m.G1
	if iK == 2 {
		goto do
	}
	eC = 0
dp:
	if base.B2i32(iJ == 0)|base.B2i32(eC == 0) != 0 {
		goto dq
	}
	eD = a1
dr:
	iT = m.G1
	if iT == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i4 = m.G1
	if i4 == 1 {
		i = b8
		j = c
		k = d
		l = v
		n = P
		o = f
		p = I
		q = e
		r = ad
		s = h
		t = w
		u = 7
		goto a
	}
	x = eF
	goto aG
dm:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	a1 = iI
	goto dn
dt:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + eE
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = a1
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + eE
	eF = 0
	goto n
do:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	eC = iQ
	goto dp
dq:
	m.StepsLeft = b - 1
	iR = Fn5632(m, a1)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto dt
	}
	eD = iR
	goto dr
ds:
	eF = eD
	goto n
aH:
	eG = *(*int32)(unsafe.Add(a, _consts[49]))
	if eG != 0 {
		b9 = P
		a3 = eG
		goto o
	}
	eH = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eH
	eI = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(eH+28)))
	if a2 == eI {
		b9 = a2
		a3 = eI
		goto o
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	b9 = a2
	a3 = i6
o:
	i7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 0 < i7 {
		gt = x
		dx = c
		dy = d
		dz = v
		dA = b9
		dB = g
		dC = f
		dD = I
		dE = e
		dF = a3
		dG = h
		dH = w
		goto cv
	}
	as = base.B2i32(v == 2)
	at = 0
	z = a3
	goto aI
aJ:
	if as != 0 {
		a5 = as
		y = at
		goto i
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i9&1 == 0 {
		gu = x
		dI = c
		dJ = d
		dK = v
		dL = as
		dM = g
		dN = f
		dO = at
		dP = e
		dQ = z
		dR = h
		dS = w
		goto cB
	}
	eJ = 0
	ca = base.B2i32(v&1 == eJ)
	if ca != eJ {
		cb = ca
		goto aK
	}
	a5 = ca
	y = v >> 1
	goto i
aL:
	jb = m.G1
	if jb == 2 {
		goto du
	}
	a4 = v
dv:
	ji = m.G1
	jj = m.G1
	if jj == 2 {
		goto dw
	}
	eK = 0
dx:
	if base.B2i32(ji == 0)|base.B2i32(eK == 0) != 0 {
		goto dy
	}
	eM = a4
dz:
	js = m.G1
	if js == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jD = m.G1
	if jD == 1 {
		i = x
		j = c
		k = d
		l = v
		n = cb
		o = f
		p = at
		q = e
		r = z
		s = h
		t = w
		u = 8
		goto a
	}
	eP = eO
	goto aM
du:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	a4 = jh
	goto dv
dB:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = eL
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	eN = 4
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + eN
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = a4
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + eN
	eO = 0
	goto p
dw:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	eK = jp
	goto dx
dy:
	eL = 0
	m.StepsLeft = b - 1
	jq = Fn5895(m, a4, eL)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		goto dB
	}
	eM = jq
	goto dz
dA:
	eO = eM
	goto p
aN:
	a6 = v
	goto aO
aP:
	cc = 0
	jG = m.G1
	if jG == 2 {
		goto dC
	}
	eR = cc
	cd = cc
dD:
	jN = m.G1
	if jN == 2 {
		goto dE
	}
	ce = cc
dF:
	jU = m.G1
	if jU == 0 {
		goto dG
	}
	a7 = eR
dH:
	jW = m.G1
	eS = 0
	if base.B2i32(jW == eS)|base.B2i32(ce == eS) != 0 {
		goto dI
	}
	J = a7
dJ:
	jZ = m.G1
	if jZ == 0 {
		goto dK
	}
	cf = cd
dL:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(ce == 1) != 0 {
		goto dM
	}
dN:
	j4 = m.G1
	if j4 == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kf = m.G1
	if kf == 1 {
		i = x
		j = c
		k = d
		l = a6
		n = a5
		o = f
		p = y
		q = e
		r = z
		s = h
		t = w
		u = 9
		goto a
	}
	F = eY
	goto aQ
dC:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 8
	jK = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jM = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = jL
	cd = jM
	goto dD
r:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = eW
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eU
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = eV
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 8
	eY = 0
	goto q
dE:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	ce = jT
	goto dF
dG:
	jV = *(*int32)(unsafe.Add(a, _consts[90]))
	a7 = jV
	goto dH
dI:
	m.StepsLeft = b - 1
	jX = Fn4432(m, a7, 8, 40)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		eU = a7
		eV = cd
		eW = 0
		goto r
	}
	J = jX
	goto dJ
dK:
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 2
	j0 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j0 | 16777216
	cf = J + 16
	goto dL
dM:
	m.StepsLeft = b - 1
	j2 = Fn7419(m, cf, 17962032, 0)
	a = m.M
	b = m.StepsLeft
	eT = 1
	j3 = m.G1
	if j3 == eT {
		eU = J
		eV = cf
		eW = eT
		goto r
	}
	goto dN
dO:
	j5 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = j5 | 32768
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	eY = J
	goto q
aR:
	if F == 0 {
		goto s
	}
	if F&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 0
s:
	*(*int32)(unsafe.Add(a, uint32(a6))) = F
	a8 = base.B2i32(F == 0)
	goto aS
aT:
	if a8 != 0 {
		ci = a8
		goto j
	}
	cg = F & 3
	if cg != 0 {
		ci = cg
		goto j
	}
	ch = cg
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4436(m, c, F)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		i = x
		j = c
		k = d
		l = ch
		n = F
		o = f
		p = y
		q = e
		r = z
		s = h
		t = w
		u = 10
		goto a
	}
	goto aW
aX:
	kl = *(*int32)(unsafe.Add(a, _consts[49]))
	a9 = kl
	ba = 0
	goto aY
aZ:
	if a9 != 0 {
		fh = a9
		goto a3
	}
	bb = e + 8
	goto a0
a1:
	au = 0
	ko = m.G1
	if ko == 2 {
		goto dP
	}
	bd = bb
	eZ = au
	e0 = au
	e1 = au
dQ:
	kx = m.G1
	if kx == 2 {
		goto dR
	}
	e2 = au
dS:
	kE = m.G1
	if kE == 0 {
		goto dT
	}
	e8 = au
	bf = eZ
	e9 = e0
	bg = e1
dU:
	kI = m.G1
	if kI == 0 {
		goto dV
	}
	cl = e9
dW:
	kL = m.G1
	fg = 0
	if base.B2i32(kL == fg)|base.B2i32(e2 == fg) != 0 {
		goto dX
	}
t:
	kN = m.G1
	if kN == 0 {
		goto dY
	}
u:
	kX = m.G1
	if kX == 1 {
		i = x
		j = c
		k = d
		l = bb
		n = ba
		o = f
		p = y
		q = e
		r = z
		s = h
		t = w
		u = 11
		goto a
	}
	goto a2
dP:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 16
	ks = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(bc)))
	ku = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = kt
	eZ = kw
	e0 = ku
	e1 = kv
	goto dQ
dZ:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = 0
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 16
	goto u
dR:
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA - 4
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	e2 = kD
	goto dS
dT:
	kF = m.G0
	cj = kF - 16
	m.G0 = cj
	e3 = *(*int32)(unsafe.Add(a, _consts[84]))
	e4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e4 != 0 {
		be = e4
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = e5
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+28)))
	if e7 == e6 {
		be = e6
		goto v
	}
	kG = *(*int32)(unsafe.Add(a, uint32(e7+12)))
	be = kG
v:
	kH = *(*int32)(unsafe.Add(a, uint32(e3+44)))
	e8 = base.B2i32(be != kH)
	bf = cj
	e9 = be
	bg = e3
	goto dU
dV:
	if e8 == 0 {
		goto d0
	}
	fc = *(*int32)(unsafe.Add(a, _consts[49]))
	if fc != 0 {
		ck = fc
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = fd
	fe = 0
	ff = *(*int32)(unsafe.Add(a, uint32(fd+28)))
	if ff == fe {
		ck = fe
		goto w
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ff+12)))
	ck = kK
w:
	cl = ck
	goto dW
d0:
	fa = bg + 48
	kJ = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	goto t
dX:
	m.StepsLeft = b - 1
	Fn9054(m, cl, bg, bd)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		goto dZ
	}
	goto t
dY:
	m.G0 = bf + 16
	goto u
a4:
	kZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if kZ == 0 {
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if k0&31 != 12 {
		goto f
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cm = k1 & -2
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm == 18068064 {
		fj = 6
		goto d2
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cm+52)))
	if fi != 0 {
		cm = fi
		goto d1
	}
f:
	fj = 0
d2:
	av = base.B2i32(fj == 0)
	goto a5
a6:
	if av != 0 {
		bu = d
		ay = av
		K = ba
		S = z
		T = w
		goto c
	}
	bi = 0
	goto a7
a8:
	bj = 0
	k4 = m.G1
	if k4 == 2 {
		goto d3
	}
	Q = d
	aw = bj
	fk = bj
d4:
	lc = m.G1
	if lc == 2 {
		goto d5
	}
	co = bj
d6:
	lj = m.G1
	if lj != 0 {
		goto d7
	}
	ae = base.B2i32(Q == 0)
d8:
	lk = m.G1
	if lk == 0 {
		goto d9
	}
	fn = bj
	bk = aw
	bl = ae
ea:
	lm = m.G1
	if lm == 0 {
		goto eb
	}
ec:
	ln = m.G1
	fp = 0
	if base.B2i32(ln == fp)|base.B2i32(co == fp) != 0 {
		goto ed
	}
ee:
	lp = m.G1
	if lp == 0 {
		goto ef
	}
eg:
	lq = m.G1
	if lq == 0 {
		goto eh
	}
	bm = bk
	bn = bl
g:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(co == 1) != 0 {
		goto ei
	}
ej:
	lw = m.G1
	if lw == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lG = m.G1
	if lG == 1 {
		i = x
		j = c
		k = d
		l = av
		n = bi
		o = f
		p = y
		q = e
		r = z
		s = h
		t = w
		u = 12
		goto a
	}
	A = fw
	goto a9
d3:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 12
	k8 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	la = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	Q = k9
	aw = lb
	fk = la
	goto d4
y:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = fv
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Q
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = ft
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	fw = 0
	goto x
d5:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	co = li
	goto d6
d7:
	ae = fk
	goto d8
d9:
	if ae != 0 {
		bm = aw
		bn = ae
		goto g
	}
	if Q&3 != 0 {
		bm = aw
		bn = ae
		goto g
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ll&31 != 12 {
		bm = aw
		bn = ae
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	fm = fl & -2
	fn = fm
	bk = fl
	bl = fm
	goto ea
eb:
	cp = fn
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp == 18068064 {
		goto eg
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cp+52)))
	if fo != 0 {
		cp = fo
		goto el
	}
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn3988(m, bl, 18068064)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		ft = bk
		fu = bl
		fv = 0
		goto y
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	fq = Q + 20
	if bk&1 != 0 {
		goto em
	}
	lr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = lr
en:
	ls = *(*int32)(unsafe.Add(a, uint32(fr+16)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+8)))
	fw = lt
	goto x
em:
	fr = fq
	goto en
ei:
	m.StepsLeft = b - 1
	Fn3989(m, Q, 16891610)
	a = m.M
	b = m.StepsLeft
	fs = 1
	lv = m.G1
	if lv == fs {
		ft = bm
		fu = bn
		fv = fs
		goto y
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if lI&15 != 4 {
		bu = d
		ay = A
		K = bi
		S = z
		T = w
		goto c
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if lJ&24 != 0 {
		bo = z + 36
		R = e + 12
		goto bb
	}
	bu = d
	ay = A
	K = 0
	S = z
	T = w
	goto c
bc:
	m.StepsLeft = b - 1
	lL = Fn7433(m, bo, A, R)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		i = x
		j = c
		k = d
		l = A
		n = bo
		o = f
		p = y
		q = e
		r = z
		s = h
		t = R
		u = 13
		goto a
	}
	cr = lL
	goto bd
be:
	bp = cr
	goto bf
bg:
	lP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = lP
	bs = z
	goto bn
bh:
	fx = 1
	m.StepsLeft = b - 1
	lR = Fn4444(m, fx, 20)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == fx {
		i = x
		j = c
		k = d
		l = A
		n = bp
		o = f
		p = y
		q = e
		r = z
		s = h
		t = R
		u = 14
		goto a
	}
	ax = lR
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 2
	bq = z + 36
	goto bk
bl:
	m.StepsLeft = b - 1
	lV = Fn7436(m, bq, A, ax)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		i = x
		j = c
		k = d
		l = A
		n = ax
		o = f
		p = y
		q = e
		r = bq
		s = h
		t = R
		u = 15
		goto a
	}
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn9077(m, br, c, 0)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		i = x
		j = c
		k = d
		l = A
		n = br
		o = f
		p = y
		q = e
		r = bs
		s = h
		t = R
		u = 16
		goto a
	}
	goto bp
bq:
	l5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bt = l5
	goto br
bs:
	m.StepsLeft = b - 1
	l7 = Fn4744(m, bt, d, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		i = x
		j = c
		k = d
		l = A
		n = bt
		o = f
		p = y
		q = e
		r = bs
		s = h
		t = R
		u = 17
		goto a
	}
	fy = l7
	goto bt
bu:
	fz = A + 4
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA + 1
	if fA != 0 {
		goto eo
	}
ep:
	cs = A + 24
	mc = *(*int32)(unsafe.Add(a, uint32(cs)))
	fB = 1
	fC = mc + fB
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC
	fD = cs
	fE = fC
	fF = fB
	goto bv
eo:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	mb = ma | 64
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(mb)
	goto ep
bw:
	me = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = me & 20351
	goto bx
by:
	mg = m.G1
	if mg == 2 {
		goto eq
	}
	bw = bv
	fG = G
	cu = x
er:
	mo = m.G1
	if mo == 2 {
		goto es
	}
	fH = G
et:
	mv = m.G1
	if mv == 0 {
		goto eu
	}
	cw = bw
	bx = fG
ev:
	mz = m.G1
	fO = 0
	if base.B2i32(mz == fO)|base.B2i32(fH == fO) != 0 {
		goto ew
	}
ex:
	mB = m.G1
	if mB == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	mM = m.G1
	if mM == 1 {
		i = x
		j = c
		k = bv
		l = ay
		n = K
		o = f
		p = y
		q = e
		r = S
		s = h
		t = T
		u = 18
		goto a
	}
	cy = fP
	goto bz
eq:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 12
	mk = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(ct)))
	mm = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	bw = mm
	fG = mn
	cu = ml
	goto er
ez:
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = 0
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH + 4
	mI = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cu
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bx
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 12
	fP = 0
	goto z
es:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	fH = mu
	goto et
eu:
	mw = m.G0
	L = mw - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = fI
	if K != 0 {
		goto eA
	}
	fJ = fI
eB:
	mx = fJ | bw
	*(*uint16)(unsafe.Add(a, uint32(L)+8)) = uint16(mx)
	fK = *(*int32)(unsafe.Add(a, _consts[49]))
	if fK != 0 {
		cv = fK
		goto A
	}
	fL = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = fL
	fM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(fL+28)))
	if fN == fM {
		cv = fM
		goto A
	}
	my = *(*int32)(unsafe.Add(a, uint32(fN+12)))
	cv = my
A:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = cv
	cw = L + 8
	bx = L
	goto ev
eA:
	fJ = bw << 5 & 768
	goto eB
ew:
	m.StepsLeft = b - 1
	Fn5652(m, cu, cw)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == 1 {
		goto ez
	}
	goto ex
ey:
	mC = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	m.G0 = bx + 32
	fP = mC
	goto z
bA:
	fQ = cy + K
	X = fQ
	by = base.B2i32(fQ <= 0)
	goto bB
bC:
	if by != 0 {
		f5 = x
		cB = by
		cC = K
		goto bQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bz = mP
	goto bD
bE:
	m.StepsLeft = b - 1
	mR = Fn4744(m, bz, x, 6)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		i = x
		j = c
		k = X
		l = bz
		n = K
		o = f
		p = y
		q = e
		r = S
		s = h
		t = T
		u = 19
		goto a
	}
	fR = mR
	goto bF
bG:
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = base.B2i32(fS&24 == 0)
	az = fS
	goto bH
bI:
	if bA != 0 {
		cA = x
		aA = az
		goto k
	}
	mV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(mV+85))))
	fU = base.B2i32(fT&2 == 0)
	if fT&2 == 0 {
		cA = fU
		aA = az
		goto k
	}
	cz = fU
	goto bJ
bK:
	fV = 0
	mX = m.G1
	mY = m.G1
	if mY == 2 {
		goto eC
	}
	fW = fV
eD:
	if base.B2i32(mX == fV)|base.B2i32(fW == 0) != 0 {
		goto eE
	}
B:
	nb = m.G1
	if nb == 1 {
		i = cz
		j = c
		k = X
		l = bA
		n = az
		o = f
		p = y
		q = e
		r = S
		s = h
		t = T
		u = 20
		goto a
	}
	goto bL
eF:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = fX
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	goto B
eC:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 4
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	fW = m4
	goto eD
eE:
	fX = 0
	m.StepsLeft = b - 1
	Fn4526(m, 3146, fX)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto eF
	}
	goto B
bM:
	nd = *(*int32)(unsafe.Add(a, uint32(f)))
	fY = nd
	goto bN
bO:
	nf = *(*int32)(unsafe.Add(a, uint32(f+28)))
	fZ = nf + 60
	ng = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = ng + 1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	if aA&20351 != 0 {
		goto eG
	}
	f1 = aA
eH:
	if f1&96 != 0 {
		goto eI
	}
eJ:
	f2 = f + 4
	*(*int32)(unsafe.Add(a, uint32(f2))) = 1
	f3 = f2
	f4 = f0
	goto bP
eG:
	nh = 18734464
	ni = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = ni + 1
	nj = *(*int32)(unsafe.Add(a, uint32(f)))
	f1 = nj
	goto eH
eI:
	nk = 18734460
	nl = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = nl + 1
	goto eJ
bR:
	nn = *(*int32)(unsafe.Add(a, _consts[49]))
	if nn == 0 {
		goto eK
	}
eL:
	f7 = base.B2i32(X == 0)
	if X == 0 {
		gv = f7
		gw = c
		gx = X
		gy = cB
		gz = cC
		gA = g
		gB = f
		gC = y
		gD = e
		gE = S
		gF = h
		gG = T
		goto cH
	}
	f8 = f7
	goto bS
eK:
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	no = *(*int32)(unsafe.Add(a, uint32(bB+184)))
	np = *(*int32)(unsafe.Add(a, uint32(bB+44)))
	if no == np {
	}
	cD = bB + 48
	nq = *(*int32)(unsafe.Add(a, uint32(cD)))
	f6 = nq - 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = f6
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f6
	nr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if nr == 0 {
		goto eM
	}
eN:
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(bB+44))) = 0
	goto eN
bT:
	nt = m.G0
	ga = 16
	cL = nt - ga
	m.G0 = cL
	gb = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = gb
	nu = *(*int32)(unsafe.Add(a, uint32(gb+8)))
	m.StepsLeft = b - 1
	nv = Fn8557(m, nu)
	a = m.M
	b = m.StepsLeft
	m.G0 = cL + ga
	bC = base.B2i32(base.B2i32(nv != 0) == 0)
	goto bU
bV:
	if bC != 0 {
		gk = bC
		gl = c
		goto b0
	}
	if h != 0 {
		goto eO
	}
	gc = 4913
eP:
	aB = gc
	goto bW
eO:
	gc = 4912
	goto eP
bX:
	cM = 0
	ny = m.G1
	if ny == 2 {
		goto eQ
	}
	cN = 371
	cO = 10
	cP = aB
	bD = c
	gd = cM
	ge = cM
eR:
	nJ = m.G1
	if nJ == 2 {
		goto eS
	}
	gf = cM
eT:
	nQ = m.G1
	if nQ == 0 {
		goto eU
	}
	cR = gd
	cS = ge
eV:
	nS = m.G1
	gh = 0
	if base.B2i32(nS == gh)|base.B2i32(gf == gh) != 0 {
		goto eW
	}
	gi = bD
eX:
	nV = m.G1
	if nV == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	n5 = m.G1
	if n5 == 1 {
		i = aB
		j = c
		k = cE
		l = cF
		n = cG
		o = cH
		p = cI
		q = e
		r = cJ
		s = h
		t = cK
		u = 21
		goto a
	}
	cT = gj
	goto bY
eQ:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 24
	nC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(nC)))
	nD = *(*int32)(unsafe.Add(a, uint32(af)))
	nE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(af)+16))
	nI = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cN = nD
	cO = nE
	cP = nF
	bD = nG
	gd = nI
	ge = nH
	goto eR
eZ:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = 0
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cN
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = cR
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 24
	gj = 0
	goto C
eS:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	gf = nP
	goto eT
eU:
	nR = m.G0
	cQ = nR - 16
	m.G0 = cQ
	gg = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = gg
	cR = gg
	cS = cQ
	goto eV
eW:
	m.StepsLeft = b - 1
	nT = Fn4118(m, cR, cN, cO, cP, bD)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		goto eZ
	}
	gi = nT
	goto eX
eY:
	m.G0 = cS + 16
	gj = gi
	goto C
b1:
	gm = 6
	goto b2
b3:
	gn = gl
	goto b4
b5:
	m.G0 = e + 16
	m.StepsLeft = b
	return cU
b6:
	m.StepsLeft = b - 1
	Fn3989(m, ah, 16789073)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		i = aC
		j = ah
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = e
		r = aI
		s = aJ
		t = aK
		u = 22
		goto a
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	od = *(*int32)(unsafe.Add(a, _consts[48]))
	bE = od
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn3962(m, bE, 16826227, 0)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		i = bE
		j = cV
		k = cW
		l = cX
		n = cY
		o = cZ
		p = c0
		q = e
		r = c1
		s = c2
		t = c3
		u = 23
		goto a
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	oi = *(*int32)(unsafe.Add(a, _consts[48]))
	bF = oi
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn3962(m, bF, 16901270, 0)
	a = m.M
	b = m.StepsLeft
	ok = m.G1
	if ok == 1 {
		i = bF
		j = c4
		k = c5
		l = c6
		n = c7
		o = c8
		p = c9
		q = e
		r = da
		s = db
		t = dc
		u = 24
		goto a
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn3989(m, bG, 16789073)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		i = dd
		j = bG
		k = de
		l = df
		n = dg
		o = dh
		p = di
		q = e
		r = dj
		s = dk
		t = dl
		u = 25
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	oq = *(*int32)(unsafe.Add(a, _consts[48]))
	bH = oq
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn3962(m, bH, 16896135, 0)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		i = bH
		j = dm
		k = dn
		l = do
		n = dp
		o = dr
		p = ds
		q = dt
		r = du
		s = dv
		t = dw
		u = 26
		goto a
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	ov = *(*int32)(unsafe.Add(a, _consts[48]))
	bI = ov
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn3962(m, bI, 16789131, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		i = bI
		j = dx
		k = dy
		l = dz
		n = dA
		o = dC
		p = dD
		q = dE
		r = dF
		s = dG
		t = dH
		u = 27
		goto a
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	oA = *(*int32)(unsafe.Add(a, _consts[48]))
	bJ = oA
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3962(m, bJ, 16901045, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		i = bJ
		j = dI
		k = dJ
		l = dK
		n = dL
		o = dN
		p = dO
		q = dP
		r = dQ
		s = dR
		t = dS
		u = 28
		goto a
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	oF = *(*int32)(unsafe.Add(a, _consts[48]))
	dT = oF
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn3962(m, dT, 16807293, 0)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		i = dT
		j = gw
		k = gx
		l = gy
		n = gz
		o = gB
		p = gC
		q = gD
		r = gE
		s = gF
		t = gG
		u = 29
		goto a
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, an, ao, ap, aq, ar, l, as, at, au, d, g, c, av, aw, ax int32
	var ay, az, aA, aB, P, aC, n, Q, o, p, q, h, R, r, S, T int32
	var s, U, t, u, v, w, i, V, x, W, X, y, Y, z, A, B int32
	var j, Z, C, aa, ab, D, ac, E, F, G, k, ad, H, ae, af, I int32
	var ag, e, ah, J, f, ai, aD, aj, aE, K, ak, aF, al, L, aG, am int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, N, aQ, aR, aS int32
	O = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	g = l1
	c = l2
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	P = O
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	J = g
	f = c
	ai = O
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	K = J
	ak = ai
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	L = K
o:
	aG = m.G1
	am = 0
	if base.B2i32(aG == am)|base.B2i32(P == am) != 0 {
		goto p
	}
b:
	aI = m.G1
	if aI == 0 {
		goto q
	}
c:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = as
	g = at
	c = au
	goto g
s:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	P = aB
	goto i
j:
	n = c - g
	if 6 <= uint32(n) {
		goto t
	}
	if n == 5 {
		goto d
	}
	e = c
a:
	m.StepsLeft = b - 1
	ah = Fn9209(m, g, e)
	a = m.M
	b = m.StepsLeft
	J = base.B2i32(ah == 0)
	f = ah
	ai = e
	goto k
d:
	t = c - 4
	u = t
	v = 16805435
	w = 3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((i-65)&255) < 26 {
		goto v
	}
	V = i
w:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((x-65)&255) < 26 {
		goto x
	}
	W = x
y:
	X = V - W
	if X != 0 {
		Y = X
		goto z
	}
	if i == 0 {
		goto A
	}
	y = 1
	if w != 0 {
		u = u + y
		v = v + y
		w = w - y
		goto u
	}
A:
	Y = 0
z:
	if Y == 0 {
		goto e
	}
	z = t
	A = 16907738
	B = 3
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((j-65)&255) < 26 {
		goto C
	}
	Z = j
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((C-65)&255) < 26 {
		goto E
	}
	aa = C
F:
	ab = Z - aa
	if ab != 0 {
		ac = ab
		goto G
	}
	if j == 0 {
		goto H
	}
	D = 1
	if B != 0 {
		z = z + D
		A = A + D
		B = B - D
		goto B
	}
H:
	ac = 0
G:
	if ac == 0 {
		goto e
	}
	e = c
	goto a
t:
	Q = c - 5
	o = Q
	p = 16782071
	q = 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((h-65)&255) < 26 {
		goto J
	}
	R = h
K:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((r-65)&255) < 26 {
		goto L
	}
	S = r
M:
	T = R - S
	if T != 0 {
		U = T
		goto N
	}
	if h == 0 {
		goto O
	}
	s = 1
	if q != 0 {
		o = o + s
		p = p + s
		q = q - s
		goto I
	}
O:
	U = 0
N:
	if U == 0 {
		e = Q
		goto a
	}
	goto d
J:
	R = h | 32
	goto K
L:
	S = r | 32
	goto M
e:
	if n == 8 {
		goto P
	}
Q:
	e = t
	goto a
v:
	V = i | 32
	goto w
x:
	W = x | 32
	goto y
C:
	Z = j | 32
	goto D
E:
	aa = C | 32
	goto F
P:
	E = g
	F = 16907734
	G = 7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((k-65)&255) < 26 {
		goto S
	}
	ad = k
T:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((H-65)&255) < 26 {
		goto U
	}
	ae = H
V:
	af = ad - ae
	if af != 0 {
		ag = af
		goto W
	}
	if k == 0 {
		goto X
	}
	I = 1
	if G != 0 {
		E = E + I
		F = F + I
		G = G - I
		goto R
	}
X:
	ag = 0
W:
	if ag == 0 {
		e = c
		goto a
	}
	goto Q
S:
	ad = k | 32
	goto T
U:
	ae = H | 32
	goto V
l:
	if J != 0 {
		goto c
	}
	aj = d + 336
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	K = aj
	ak = base.B2i32(aE == f)
	goto m
n:
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	al = *(*int32)(unsafe.Add(a, uint32(d+340)))
	if al == 0 {
		goto b
	}
	L = al
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto s
	}
	goto b
q:
	*(*uint8)(unsafe.Add(a, uint32(d+486))) = uint8(base.B2i32(f != 18091984))
	goto c
r:
	m.StepsLeft = b
	return base.B2i32(f != 0)
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, ge, gf, gg, gh, gi, H, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, b, f, g, e, d, dJ, dK, cO, B, C, dL, z, gw int32
	var gx, gy, gz, gA, gB, gC, h, gD, gE, dM, dN, gF, bI, az, an, gG int32
	var dO, cP, gH, gI, gJ, gK, gL, dP, gM, gN, aA, dQ, gO, gP, gQ, gR int32
	var gS, gT, gU, dR, gV, aZ, dS, gW, dT, gX, cQ, gY, dU, gZ, g0, dV int32
	var g1, dW, g2, g3, dX, cR, g4, g5, g6, g7, g8, g9, ha, dY, hb, hc int32
	var hd, cS, he, cT, hf, hg, A, hh, aB, bJ, hi, dZ, d0, d1, d2, cU int32
	var bK, hj, d3, hk, hl, a0, hm, hn, ho, a1, a2, hp, bL, d4, cV, Y int32
	var hq, cW, hr, hs, ht, hu, hv, d5, hw, hx, aC, d6, hy, hz, hA, hB int32
	var hC, hD, hE, d7, hF, a3, d8, hG, d9, hH, cX, hI, ea, hJ, hK, eb int32
	var hL, ec, hM, hN, ed, cY, hO, hP, hQ, hR, hS, hT, hU, ee, hV, hW int32
	var hX, cZ, hY, c0, hZ, aD, h0, h1, ef, a4, ao, h2, h3, eg, eh, h4 int32
	var a5, aE, N, h5, ap, h6, ei, ej, ek, h7, bM, c1, bN, h8, h9, ia int32
	var ib, el, K, aF, aG, ic, bO, id, em, bP, ie, ig, ih, en, ii, eo int32
	var ep, c2, bQ, ij, eq, er, c3, c4, c5, c6, bR, ik, es, et, bS, aH int32
	var a6, bT, il, c7, bU, c8, im, in, io, ip, eu, bV, c9, iq, ev, ew int32
	var ex, ey, da, a7, a8, ir, bW, bX, is, ez, it, iu, O, iv, iw, ix int32
	var iy, iz, bY, Z, iA, iB, iC, iD, iE, a9, bZ, ba, b0, iF, eA, iG int32
	var iH, iI, iJ, iK, eB, iL, iM, b1, b2, iN, iO, iP, iQ, iR, iS, iT int32
	var eC, iU, iV, eD, eE, iW, eF, iX, iY, iZ, eG, i0, eH, i1, i2, i3 int32
	var i4, i5, i6, eI, i7, i8, i9, ja, jb, b3, b4, b5, b6, jc, jd, je int32
	var eJ, jf, eK, eL, eM, bb, db, dc, dd, jg, jh, eN, eO, eP, eQ, aq int32
	var b7, aI, b8, bc, ji, aa, jj, ar, jk, eR, eS, jl, b9, ca, de, jm int32
	var jn, jo, jp, eT, aJ, aK, aL, jq, eU, df, dg, dh, aM, aN, jr, di int32
	var cb, dj, as, eV, js, eW, eX, eY, eZ, e0, e1, e2, bd, be, at, P int32
	var Q, jt, bf, ju, e3, jv, cc, jw, cd, bg, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, F, R, G, S, T, i, j, jx, jy, fc, jz, I, y, D int32
	var jA, jB, fd, ce, jC, jD, jE, cf, jF, jG, bh, fe, jH, jI, jJ, cg int32
	var jK, jL, jM, U, jN, jO, ff, fg, fh, fi, bi, jP, dk, jQ, jR, fj int32
	var jS, jT, jU, bj, bk, bl, bm, jV, jW, jX, dl, aO, aP, au, aQ, jY int32
	var fk, ch, jZ, j0, j1, ci, av, aR, aS, aT, ab, aw, aU, aV, j2, fl int32
	var dm, j3, j4, j5, dn, cj, bn, ck, cl, cm, cn, co, cp, j6, cq, j7 int32
	var j8, j9, fm, cr, bo, bp, bq, ax, br, bs, bt, bu, ka, fn, fo, fp int32
	var fq, do, dp, ac, dq, bv, bw, bx, kb, fr, kc, by, cs, kd, ke, kf int32
	var kg, bz, bA, bB, bC, kh, ki, kj, L, ct, aW, kk, kl, dr, fs, cu int32
	var km, ds, dt, kn, ko, du, dv, ft, fu, kp, fv, cv, fw, cw, bD, cx int32
	var cy, dw, dx, dy, dz, cz, kq, kr, cA, cB, cC, cD, cE, cF, cG, ks int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, kt, fH, ad, ae, af, ag int32
	var ah, V, ai, aj, ak, al, ku, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, kv, fS, kw, kx, ky, kz, kA, kB, kC, fT, kD, kE, kF, kG, kH int32
	var kI, kJ, fU, kK, kL, dA, kM, fV, fW, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, fX, kV, kW, kX, kY, kZ, k0, k1, l, n, o, p, q, r, s int32
	var t, u, v, w, k2, k3, k4, k5, k6, k7, J, k8, k9, la int32
	var lb, E, lc, cH, dB, fY, dC, ld, fZ, bE, f0, f1, bF, le, f2, cI int64
	var f3, cJ, lf, f4, f5, f6, aX, f7, dD, dE, lg, cK, dF, lh, f8, dG int64
	var f9, dH, li, ga, ay, cL, lj, cM, lk, gb, W, dI, k, aY, cN, bG int64
	var bH, gc, am, gd, x int64
	_ = kN
	X = 0
	ge = m.G1
	if ge == 2 {
		goto y
	}
	b = l0
	f = l1
	g = l2
	e = l3
	d = l4
	dJ = X
	dK = X
	cO = X
	B = X
	C = X
	dL = X
	z = X
	E = 0
z:
	gw = m.G1
	if gw == 2 {
		goto A
	}
	h = X
B:
	gD = m.G1
	if gD == 0 {
		goto C
	}
	bI = dJ
	az = dK
	an = dL
D:
	gG = m.G1
	dO = 0
	if base.B2i32(gG == dO)|base.B2i32(h == dO) != 0 {
		goto E
	}
	cT = bI
F:
	hf = m.G1
	if hf == 0 {
		goto G
	}
	A = cO
H:
	hh = m.G1
	if hh == 0 {
		goto I
	}
	cU = cT
	bK = az
J:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	hl = m.G1
	if hl != 0 {
		goto M
	}
	a0 = base.B2i32(g != 2)
N:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 2) != 0 {
		goto O
	}
P:
	ho = m.G1
	if ho == 0 {
		goto Q
	}
	a1 = a0
	a2 = bK
d:
	hp = m.G1
	if hp == 0 {
		goto R
	}
	cV = a1
	Y = a2
S:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	c0 = cV
U:
	hZ = m.G1
	if hZ == 0 {
		goto V
	}
	a4 = c0
	ao = A
W:
	h2 = m.G1
	if h2 == 0 {
		goto X
	}
	a5 = a4
	aE = Y
	N = ao
	cH = E
Y:
	h5 = m.G1
	if h5 == 0 {
		goto Z
	}
	bM = aE
	c1 = B
	bN = C
	dC = cH
aa:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	ia = m.G1
	if ia == 0 {
		goto ad
	}
	el = bM
	fZ = dC
ae:
	K = el
	aF = c1
	aG = bN
	bE = fZ
g:
	ic = m.G1
	if ic == 0 {
		goto af
	}
	bO = a5
	bF = bE
ag:
	id = m.G1
	if id == 0 {
		goto ah
	}
	bP = bO
ai:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	eo = bP
	ep = K
	f2 = bF
am:
	c2 = eo
	bQ = ep
	cI = f2
m:
	ij = m.G1
	if ij == 0 {
		goto an
	}
	c3 = c2
	c4 = bQ
	c5 = N
	c6 = aF
	bR = aG
	cJ = cI
n:
	ik = m.G1
	if ik == 0 {
		goto ao
	}
	bS = c3
	aH = c4
	a6 = c5
	bT = c6
ap:
	il = m.G1
	if il == 0 {
		goto aq
	}
	bU = a6
	c8 = bT
ar:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	eu = bU
av:
	bV = eu
	c9 = c8
o:
	iq = m.G1
	if iq == 0 {
		goto aw
	}
	ew = bV
	f6 = cJ
ax:
	ex = bS
	ey = aH
	da = ew
	a7 = c9
	a8 = bR
	aX = f6
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	bW = ex
	bX = ey
aA:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	O = da
aC:
	iv = m.G1
	if iv == 0 {
		goto aD
	}
	bY = bW
	Z = bX
aE:
	iA = m.G1
	if iA == 0 {
		goto aF
	}
	a9 = bY
	bZ = a7
	ba = a8
	b0 = z
aG:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(h == 8) != 0 {
		goto aH
	}
aI:
	jb = m.G1
	if jb == 0 {
		goto aJ
	}
	b3 = a9
	b4 = Z
	b5 = bZ
	b6 = b0
	dD = aX
aK:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(h == 9) != 0 {
		goto aL
	}
aM:
	je = m.G1
	if je == 0 {
		goto aN
	}
	eK = b3
	eL = b4
aO:
	eM = eK
	bb = eL
	db = b5
	dc = ba
	dd = b6
	dE = dD
aP:
	jg = m.G1
	if jg == 0 {
		goto aQ
	}
	aq = eM
	b7 = bb
	aI = db
	b8 = dc
	bc = dd
	cK = dE
aR:
	ji = m.G1
	if ji == 0 {
		goto aS
	}
	b9 = b7
	ca = aI
	de = b8
	dH = cK
aT:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 10) != 0 {
		goto aU
	}
aV:
	jo = m.G1
	if jo == 0 {
		goto aW
	}
	eT = b9
	ga = dH
aX:
	aJ = eT
	aK = ca
	aL = de
	ay = ga
e:
	jq = m.G1
	if jq == 0 {
		goto aY
	}
	df = aq
	dg = aJ
	dh = aK
	aM = aL
	aN = bc
	cL = ay
p:
	jr = m.G1
	if jr == 0 {
		goto aZ
	}
	e0 = df
	e1 = dg
	e2 = dh
	gb = cL
a0:
	bd = e0
	be = e1
	at = e2
	P = aM
	Q = aN
	W = gb
f:
	jt = m.G1
	if jt == 0 {
		goto a1
	}
	e7 = e
	e8 = bd
	e9 = be
	fa = O
	fb = at
a2:
	F = e7
	R = e8
	G = e9
	S = fa
	T = fb
	i = P
	j = Q
	k = W
b:
	jx = m.G1
	if jx == 0 {
		goto a3
	}
	I = R
	y = S
	D = T
a4:
	jA = m.G1
	if jA == 0 {
		goto a5
	}
	ce = g
a6:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(h == 11) != 0 {
		goto a7
	}
a8:
	jE = m.G1
	if jE == 0 {
		goto a9
	}
	cf = ce
h:
	jF = m.G1
	jG = m.G1
	if jG != 0 {
		goto ba
	}
	bh = base.B2i32(y != 30)
bb:
	if bh != 0 {
		goto bc
	}
	fe = 1
bd:
	if fe != 0 {
		goto be
	}
	dl = bh
	aO = F
	aP = d
	au = I
	aQ = G
bf:
	jY = m.G1
	if jY == 0 {
		goto bg
	}
	ch = dl
bh:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(h == 15) != 0 {
		goto bi
	}
bj:
	j1 = m.G1
	if j1 == 0 {
		dn = ch
		cj = aO
		bn = aP
		ck = au
		cl = aQ
		cm = y
		cn = D
		co = i
		cp = j
		cN = k
		goto q
	}
	ci = ch
	av = aO
	aR = aP
	aS = au
	aT = aQ
	ab = y
	aw = D
	aU = i
	aV = j
	aY = k
r:
	j2 = m.G1
	if j2 == 0 {
		goto bk
	}
	dm = ci
bl:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(h == 16) != 0 {
		goto bm
	}
bn:
	j5 = m.G1
	if j5 == 0 {
		goto bo
	}
bp:
	dn = dm
	cj = av
	bn = aR
	ck = aS
	cl = aT
	cm = ab
	cn = aw
	co = aU
	cp = aV
	cN = aY
q:
	j6 = m.G1
	if j6 != 0 {
		goto bq
	}
	cq = (bn + 1) & 65535
br:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 17) != 0 {
		goto bs
	}
	fm = cl
bt:
	cr = cq
	bo = cj
	bp = bn
	bq = ck
	ax = fm
	br = cm
	bs = cn
	bt = co
	bu = cp
	bG = cN
i:
	ka = m.G1
	if ka == 0 {
		goto bu
	}
	fo = cr
bv:
	fp = fo
	fq = bo
	do = bp
	dp = bq
	ac = ax
	dq = br
	bv = bs
	bw = bt
	bx = bu
	bH = bG
bw:
	kb = m.G1
	if kb == 0 {
		goto bx
	}
	by = fp
	cs = fq
by:
	kd = m.G1
	if kd == 0 {
		goto bz
	}
	bz = cs
	bA = do
	bB = dp
	bC = dq
bA:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(h == 18) != 0 {
		goto bB
	}
bC:
	kj = m.G1
	if kj == 0 {
		goto bD
	}
	cx = b
	cy = by
	dw = bz
	dx = bA
	dy = bB
	dz = bC
	cz = bv
bE:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(h == 19) != 0 {
		goto bF
	}
bG:
	cA = cx
	cB = cy
	cC = dw
	cD = dx
	cE = dy
	cF = dz
	cG = cz
j:
	ks = m.G1
	if ks == 0 {
		goto bH
	}
bI:
	fx = cA
	fy = cB
	fz = cC
	fA = cD
	fB = cE
	fC = ac
	fD = cF
	fE = cG
	fF = bw
	fG = bx
	gc = bH
bJ:
	kt = m.G1
	if kt != 0 {
		goto bK
	}
	fH = 1
bL:
	ad = fx
	ae = fy
	af = fz
	ag = fA
	ah = fB
	V = fH
	ai = fD
	aj = fE
	ak = fF
	al = fG
	am = gc
c:
	ku = m.G1
	if ku == 0 {
		goto bM
	}
	fI = ad
	fJ = ae
	fK = af
	fL = ag
	fM = ah
	fN = V
	fO = ai
	fP = aj
	fQ = ak
	fR = al
	gd = am
bN:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(h == 20) != 0 {
		goto bO
	}
bP:
	k1 = m.G1
	if k1 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 56
	gi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	gk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+28))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+32))
	lb = *(*int64)(unsafe.Add(a, uint32(H)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(H)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(H)+48))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = gj
	f = gv
	g = gk
	e = gl
	d = gm
	dJ = gn
	dK = gp
	cO = gq
	B = gr
	C = gs
	dL = gt
	z = gu
	E = lb
	goto z
a:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = w
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(J)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = v
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 56
	m.StepsLeft = c
	return 0
A:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	h = gC
	goto B
C:
	gE = m.G0
	dM = gE - 16
	m.G0 = dM
	dN = b + 196
	gF = *(*int32)(unsafe.Add(a, uint32(dN)))
	bI = gF
	az = dN
	an = dM
	goto D
E:
	cP = 0
	gH = m.G1
	if gH == 2 {
		goto bR
	}
	aA = bI
	dQ = cP
bS:
	gO = m.G1
	if gO == 2 {
		goto bT
	}
	dR = cP
bU:
	gV = m.G1
	if gV == 0 {
		goto bV
	}
	aZ = dQ
	dS = cP
bW:
	gW = m.G1
	if gW == 0 {
		goto bX
	}
	cQ = aA
bY:
	gY = m.G1
	dU = 0
	if base.B2i32(gY == dU)|base.B2i32(dR == dU) != 0 {
		goto bZ
	}
b0:
	g0 = m.G1
	if g0 == 0 {
		goto b1
	}
	dV = cQ
b2:
	g1 = m.G1
	if g1 == 0 {
		goto b3
	}
	dW = dV
b4:
	g2 = m.G1
	if g2 == 0 {
		goto b5
	}
	dX = aZ
b6:
	cR = dX
s:
	g4 = m.G1
	if g4 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	he = m.G1
	if he == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bI
		r = az
		s = cO
		t = B
		u = C
		v = z
		x = E
		w = 0
		goto a
	}
	cT = cS
	goto F
bR:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 8
	gL = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dP)))
	gN = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	aA = gM
	dQ = gN
	goto bS
b8:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = cQ
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = aZ
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	cS = 0
	goto k
bT:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dR = gU
	goto bU
bV:
	aZ = 0
	dS = aA - 1
	goto bW
bX:
	switch dS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cR = aZ
		goto s
	default:
		dW = aA
		goto b4
	case 26, 156, 158, 159, 160, 161, 162, 163:
		dV = aA
		goto b2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aA*12)+uint32(_consts[93])))
	gX = base.B2i32(dT == 0)
	if dT == 0 {
		cR = aZ
		goto s
	}
	cQ = gX
	goto bY
bZ:
	m.StepsLeft = c - 1
	Fn9721(m, 16916261, 16908044, 13365, 16834270)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto b8
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cS = 1
	goto k
b5:
	g3 = *(*int32)(unsafe.Add(a, uint32(dW*12)+uint32(_consts[93])))
	dX = base.B2i32(g3 == 0)
	goto b6
b7:
	cS = cR
	goto k
G:
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	A = hg
	goto H
I:
	if cT == 0 {
		goto b9
	}
	d0 = base.B2i32(A != 129)
	if A != 129 {
		a1 = d0
		a2 = az
		goto d
	}
	d1 = d0
	d2 = az
ca:
	cU = d1
	bK = d2
	goto J
b9:
	aB = 0
	bJ = A - 129
	switch bJ {
	case 0:
		d1 = bJ
		d2 = aB
		goto ca
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35:
		ad = b
		ae = g
		af = e
		ag = d
		ah = bJ
		V = aB
		ai = A
		aj = B
		ak = C
		al = z
		am = E
		goto c
	case 29, 36, 37:
		a1 = bJ
		a2 = aB
		goto d
	default:
	}
	hi = base.B2i32(A == 6)
	if A == 6 {
		a1 = hi
		a2 = aB
		goto d
	}
	dZ = base.B2i32(A != 85)
	if A != 85 {
		ad = b
		ae = g
		af = e
		ag = d
		ah = dZ
		V = aB
		ai = A
		aj = B
		ak = C
		al = z
		am = E
		goto c
	}
	a1 = dZ
	a2 = aB
	goto d
K:
	m.StepsLeft = c - 1
	Fn9339(m, b)
	a = m.M
	c = m.StepsLeft
	d3 = 1
	hk = m.G1
	if hk == d3 {
		l = b
		n = g
		o = e
		p = d
		q = cU
		r = bK
		s = A
		t = B
		u = C
		v = z
		x = E
		w = d3
		goto a
	}
	goto L
M:
	a0 = cU
	goto N
O:
	m.StepsLeft = c - 1
	Fn9489(m, b, f, a0, e, d)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a0
		r = bK
		s = A
		t = B
		u = C
		v = z
		x = E
		w = 2
		goto a
	}
	goto P
Q:
	F = e
	R = a0
	G = 1
	S = A
	T = B
	i = C
	j = z
	k = E
	goto b
R:
	bL = 0
	d4 = base.B2i32(e&1 == bL)
	if e&1 == bL {
		F = e
		R = d4
		G = bL
		S = A
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	cV = d4
	Y = bL
	goto S
T:
	cW = 0
	hr = m.G1
	if hr == 2 {
		goto cb
	}
	aC = A
	d6 = cW
cc:
	hy = m.G1
	if hy == 2 {
		goto cd
	}
	d7 = cW
ce:
	hF = m.G1
	if hF == 0 {
		goto cf
	}
	a3 = d6
	d8 = cW
cg:
	hG = m.G1
	if hG == 0 {
		goto ch
	}
	cX = aC
ci:
	hI = m.G1
	ea = 0
	if base.B2i32(hI == ea)|base.B2i32(d7 == ea) != 0 {
		goto cj
	}
ck:
	hK = m.G1
	if hK == 0 {
		goto cl
	}
	eb = cX
cm:
	hL = m.G1
	if hL == 0 {
		goto cn
	}
	ec = eb
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	ed = a3
cq:
	cY = ed
t:
	hO = m.G1
	if hO == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hY = m.G1
	if hY == 1 {
		l = b
		n = g
		o = e
		p = d
		q = cV
		r = Y
		s = A
		t = B
		u = C
		v = z
		x = E
		w = 3
		goto a
	}
	c0 = cZ
	goto U
cb:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 8
	hv = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(d5)))
	hx = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	aC = hw
	d6 = hx
	goto cc
cs:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cX
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = a3
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 8
	cZ = 0
	goto l
cd:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	d7 = hE
	goto ce
cf:
	a3 = 0
	d8 = aC - 1
	goto cg
ch:
	switch d8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 16, 18, 36, 41, 84, 85, 86, 117:
	case 10, 56, 157:
		cY = a3
		goto t
	default:
		ec = aC
		goto co
	case 26, 156, 158, 159, 160, 161, 162, 163:
		eb = aC
		goto cm
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC*12)+uint32(_consts[93])))
	hH = base.B2i32(d9 == 0)
	if d9 == 0 {
		cY = a3
		goto t
	}
	cX = hH
	goto ci
cj:
	m.StepsLeft = c - 1
	Fn9721(m, 16916261, 16908044, 13365, 16834270)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cs
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	cZ = 1
	goto l
cp:
	hN = *(*int32)(unsafe.Add(a, uint32(ec*12)+uint32(_consts[93])))
	ed = base.B2i32(hN == 0)
	goto cq
cr:
	cZ = cY
	goto l
V:
	if c0 == 0 {
		goto ct
	}
cu:
	ef = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a4 = ef - 30
	ao = ef
	goto W
ct:
	aD = A - 158
	h0 = base.B2i32(8 < uint32(aD))
	if 8 < uint32(aD) {
		F = e
		R = h0
		G = Y
		S = aD
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	h1 = base.B2i32(int32(1)<<(uint(aD)%32)&385 == 0)
	if int32(1)<<(uint(aD)%32)&385 == 0 {
		F = e
		R = h1
		G = Y
		S = aD
		T = B
		i = C
		j = z
		k = E
		goto b
	}
	goto cu
X:
	switch a4 {
	case 0:
		F = e
		R = a4
		G = Y
		S = ao
		T = B
		i = C
		j = z
		k = E
		goto b
	case 1, 2:
		c3 = a4
		c4 = Y
		c5 = ao
		c6 = B
		bR = C
		cJ = E
		goto n
	case 3, 4:
		goto cv
	default:
	}
	h3 = base.B2i32(3 <= uint32(ao-129))
	if 3 <= uint32(ao-129) {
		c3 = h3
		c4 = Y
		c5 = ao
		c6 = B
		bR = C
		cJ = E
		goto n
	}
cv:
	eg = b + 88
	lc = *(*int64)(unsafe.Add(a, uint32(eg)))
	eh = b + 96
	h4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	a5 = eh
	aE = h4
	N = eg
	cH = lc
	goto Y
Z:
	if aE == 0 {
		goto cw
	}
	ap = aE - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	dB = int64(uint64(cH) >> 1)
	*(*int64)(unsafe.Add(a, uint32(N))) = dB
	h6 = base.B2i32(ap == 0)
	if ap == 0 {
		K = aE
		aF = ap
		aG = h6
		bE = dB
		goto g
	}
	ei = ap & 63
	if ei != 0 {
		K = aE
		aF = ap
		aG = ei
		bE = dB
		goto g
	}
	ej = b + 88
	ek = int32(uint32(ap) >> 3)
	h7 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	fY = *(*int64)(unsafe.Add(a, uint32(ek+h7-8)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = fY
	bM = b + 16
	c1 = ek
	bN = ej
	dC = fY
	goto aa
cw:
	K = 1
	aF = B
	aG = C
	bE = cH
	goto g
ab:
	m.StepsLeft = c - 1
	Fn9333(m, bM, N)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a5
		r = bM
		s = N
		t = c1
		u = bN
		v = z
		x = dC
		w = 4
		goto a
	}
	goto ac
ad:
	ld = *(*int64)(unsafe.Add(a, uint32(bN)))
	ib = *(*int32)(unsafe.Add(a, uint32(b+96)))
	el = ib + 1
	fZ = ld
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(a5))) = K
	f0 = 1
	f1 = bE<<(uint(f0)%64) | f0
	*(*int64)(unsafe.Add(a, uint32(N))) = f1
	bO = base.B2i32(K == 0)
	bF = f1
	goto ag
ah:
	if bO != 0 {
		c2 = bO
		bQ = K
		cI = bF
		goto m
	}
	em = K & 63
	if em != 0 {
		c2 = em
		bQ = K
		cI = bF
		goto m
	}
	bP = b + 16
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn9333(m, bP, N)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bP
		r = K
		s = N
		t = aF
		u = aG
		v = z
		x = bF
		w = 5
		goto a
	}
	goto ak
al:
	le = *(*int64)(unsafe.Add(a, uint32(b+88)))
	en = b + 96
	ii = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = ii
	f2 = le
	goto am
an:
	eq = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = eq
	er = b + 88
	f3 = cI << 1
	*(*int64)(unsafe.Add(a, uint32(er))) = f3
	ex = er
	ey = eq
	da = N
	a7 = aF
	a8 = aG
	aX = f3
	goto ay
ao:
	es = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bS = es
	aH = b + 88
	a6 = et
	bT = base.B2i32(et == 0)
	goto ap
aq:
	if bT != 0 {
		bV = a6
		c9 = bT
		goto o
	}
	c7 = a6 & 63
	if c7 != 0 {
		bV = a6
		c9 = c7
		goto o
	}
	bU = b + 16
	c8 = c7
	goto ar
as:
	m.StepsLeft = c - 1
	Fn9333(m, bU, aH)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		l = b
		n = g
		o = e
		p = d
		q = bS
		r = aH
		s = bU
		t = c8
		u = bR
		v = z
		x = cJ
		w = 6
		goto a
	}
	goto at
au:
	ip = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eu = ip
	goto av
aw:
	ev = bV + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ev
	lf = *(*int64)(unsafe.Add(a, uint32(aH)))
	f4 = 1
	f5 = lf<<(uint(f4)%64) | f4
	*(*int64)(unsafe.Add(a, uint32(aH))) = f5
	ew = ev
	f6 = f5
	goto ax
az:
	bW = base.B2i32(g != 2)
	bX = (d + 1) & 65535
	goto aA
aB:
	ez = 1
	m.StepsLeft = c - 1
	it = Fn9405(m, b, f, bW, ez, 0, bX)
	a = m.M
	c = m.StepsLeft
	iu = m.G1
	if iu == ez {
		l = b
		n = g
		o = e
		p = d
		q = bW
		r = bX
		s = da
		t = a7
		u = a8
		v = z
		x = aX
		w = 7
		goto a
	}
	O = it
	goto aC
aD:
	iw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if iw == 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 2
u:
	iy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	iz = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bY = base.B2i32(iz != 3)
	Z = iy
	goto aE
cx:
	if g == 2 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if ix == 0 {
		goto u
	}
	goto cy
aF:
	if bY != 0 {
		eM = bY
		bb = Z
		db = a7
		dc = a8
		dd = z
		dE = aX
		goto aP
	}
	iB = base.B2i32(Z == 19)
	if Z == 19 {
		df = iB
		dg = Z
		dh = a7
		aM = a8
		aN = z
		cL = aX
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	iD = *(*int32)(unsafe.Add(a, uint32(b+192)))
	iE = *(*int32)(unsafe.Add(a, uint32(b+188)))
	a9 = iE
	bZ = iC
	ba = iD
	b0 = an + 8
	goto aG
aH:
	eA = 0
	iG = m.G1
	if iG == 2 {
		goto cz
	}
	b1 = b0
	b2 = Z
cA:
	iN = m.G1
	if iN == 2 {
		goto cB
	}
	eC = eA
cC:
	iU = m.G1
	iV = m.G1
	if iV != 0 {
		goto cD
	}
	eD = base.B2i32(4294967125 < uint32(b2-171))
cE:
	if eD != 0 {
		goto cF
	}
	eE = 1
cG:
	if eE != 0 {
		goto cH
	}
cI:
	iZ = m.G1
	if iZ == 0 {
		goto cJ
	}
v:
	ja = m.G1
	if ja == 1 {
		l = b
		n = g
		o = e
		p = d
		q = a9
		r = Z
		s = O
		t = bZ
		u = ba
		v = b0
		x = aX
		w = 8
		goto a
	}
	goto aI
cz:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(eB)))
	iM = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	b1 = iL
	b2 = iM
	goto cA
cK:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = b1
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = b2
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 8
	goto v
cB:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	eC = iT
	goto cC
cD:
	eD = eA
	goto cE
cF:
	eE = iU
	goto cG
cH:
	iW = m.G1
	eF = 0
	if base.B2i32(iW == eF)|base.B2i32(eC == eF) != 0 {
		goto cL
	}
cM:
	iY = m.G1
	if iY == 0 {
		goto cN
	}
	goto cI
cL:
	m.StepsLeft = c - 1
	Fn9721(m, 16981192, 16907828, 723, 16859012)
	a = m.M
	c = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		goto cK
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	eG = b2 << 1
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[94]))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+uint32(_consts[95]))))
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = i0 - eH
	*(*int32)(unsafe.Add(a, uint32(b1))) = eH + 18100912
	goto v
aJ:
	f7 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = f7
	b3 = ba - a9
	b4 = b + 4
	b5 = a9 - bZ
	b6 = b + 276
	dD = f7
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn9199(m, b4, b6, b5, b3, 90, an)
	a = m.M
	c = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		l = b
		n = g
		o = e
		p = d
		q = b3
		r = b4
		s = O
		t = b5
		u = ba
		v = b6
		x = dD
		w = 9
		goto a
	}
	goto aM
aN:
	eJ = b + 196
	jf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = eJ
	eL = jf
	goto aO
aQ:
	jh = base.B2i32(bb&-2 != 30)
	if bb&-2 != 30 {
		df = jh
		dg = bb
		dh = db
		aM = dc
		aN = dd
		cL = dE
		goto p
	}
	eN = b + 88
	lg = *(*int64)(unsafe.Add(a, uint32(eN)))
	eO = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = 0
	aq = eN
	b7 = eQ
	aI = eP
	b8 = base.B2i32(eP == eQ)
	bc = eO
	cK = lg
	goto aR
aS:
	if b8 != 0 {
		aJ = b7
		aK = aI
		aL = b8
		ay = cK
		goto e
	}
	dF = int64(uint64(cK) >> 1)
	*(*int64)(unsafe.Add(a, uint32(aq))) = dF
	aa = aI - 1
	if aa == 0 {
		goto w
	}
	if aa&63 != 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b+104)))
	lh = *(*int64)(unsafe.Add(a, uint32(jj+int32(uint32(aa)>>3)-8)))
	f8 = lh
cO:
	ar = aI - 2
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	dG = int64(uint64(f8) >> 1)
	*(*int64)(unsafe.Add(a, uint32(b+88))) = dG
	jk = base.B2i32(ar == 0)
	if ar == 0 {
		aJ = ar
		aK = jk
		aL = aa
		ay = dG
		goto e
	}
	eR = ar & 63
	if eR != 0 {
		aJ = ar
		aK = eR
		aL = aa
		ay = dG
		goto e
	}
	eS = b + 88
	jl = *(*int32)(unsafe.Add(a, uint32(b+104)))
	f9 = *(*int64)(unsafe.Add(a, uint32(jl+int32(uint32(ar)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = f9
	b9 = b + 16
	ca = eS
	de = aa
	dH = f9
	goto aT
w:
	if aa == 0 {
		aJ = b7
		aK = aI
		aL = aa
		ay = dF
		goto e
	}
	f8 = dF
	goto cO
aU:
	m.StepsLeft = c - 1
	Fn9333(m, b9, aq)
	a = m.M
	c = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		l = b
		n = g
		o = e
		p = d
		q = aq
		r = b9
		s = O
		t = ca
		u = de
		v = bc
		x = dH
		w = 10
		goto a
	}
	goto aV
aW:
	li = *(*int64)(unsafe.Add(a, uint32(ca)))
	jp = *(*int32)(unsafe.Add(a, uint32(b+96)))
	eT = jp
	ga = li
	goto aX
aY:
	eU = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU
	*(*int64)(unsafe.Add(a, uint32(aq))) = ay << 1
	bd = aq
	be = eU
	at = aK
	P = aL
	Q = bc
	W = ay
	goto f
aZ:
	di = b + 96
	cb = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = base.B2i32(cb == 0)
	if cb == 0 {
		bd = di
		be = cb
		at = dj
		P = aM
		Q = aN
		W = cL
		goto f
	}
	as = cb - 1
	*(*int32)(unsafe.Add(a, uint32(di))) = as
	eV = b + 88
	lj = *(*int64)(unsafe.Add(a, uint32(eV)))
	cM = int64(uint64(lj) >> 1)
	*(*int64)(unsafe.Add(a, uint32(eV))) = cM
	js = base.B2i32(as == 0)
	if as == 0 {
		bd = js
		be = as
		at = dj
		P = aM
		Q = aN
		W = cM
		goto f
	}
	eW = as & 63
	if eW != 0 {
		bd = eW
		be = as
		at = dj
		P = aM
		Q = aN
		W = cM
		goto f
	}
	eX = b + 88
	eY = *(*int32)(unsafe.Add(a, uint32(b+104)))
	eZ = eY + int32(uint32(as)>>3) - 8
	lk = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(eX))) = lk
	e0 = eX
	e1 = eZ
	e2 = eY
	gb = cM
	goto a0
a1:
	bf = 1
	ju = base.B2i32(O != 3)
	if O != 3 {
		F = e
		R = ju
		G = bf
		S = O
		T = at
		i = P
		j = Q
		k = W
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	jv = base.B2i32(e3 != 85)
	if e3 != 85 {
		F = e
		R = jv
		G = bf
		S = O
		T = at
		i = P
		j = Q
		k = W
		goto b
	}
	cc = b + 88
	dI = *(*int64)(unsafe.Add(a, uint32(cc)))
	jw = base.B2i32(dI&1 == 0)
	if dI&1 == 0 {
		goto cP
	}
	cd = e
cQ:
	bg = f + 44
	if g != 0 {
		goto x
	}
	if dI&1 == 0 {
		goto x
	}
	e4 = 85
	e5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	e6 = base.B2i32(e5 == 0)
	if e5 == 0 {
		ad = b
		ae = e6
		af = cd
		ag = d
		ah = cc
		V = bf
		ai = e4
		aj = bg
		ak = P
		al = Q
		am = W
		goto c
	}
	ci = e6
	av = cd
	aR = d
	aS = cc
	aT = bf
	ab = e4
	aw = bg
	aU = P
	aV = Q
	aY = W
	goto r
cP:
	cd = 0
	goto cQ
x:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 3
	e7 = cd
	e8 = cc
	e9 = bf
	fa = jw
	fb = bg
	goto a2
a3:
	if g == 2 {
		ad = b
		ae = g
		af = F
		ag = d
		ah = R
		V = G
		ai = S
		aj = T
		ak = i
		al = j
		am = k
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b+196)))
	fc = f + 44
	jz = *(*int32)(unsafe.Add(a, uint32(fc)))
	I = jz
	y = jy
	D = fc
	goto a4
a5:
	if g != 0 {
		cf = g
		goto h
	}
	jB = base.B2i32(I == 0)
	if I == 0 {
		cf = jB
		goto h
	}
	fd = base.B2i32(y != 31)
	if y != 31 {
		cf = fd
		goto h
	}
	ce = fd
	goto a6
a7:
	m.StepsLeft = c - 1
	Fn9339(m, b)
	a = m.M
	c = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		l = b
		n = ce
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 11
		goto a
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(D))) = 3
	dn = ce
	cj = F
	bn = d
	ck = I
	cl = G
	cm = y
	cn = D
	co = i
	cp = j
	cN = k
	goto q
ba:
	bh = cf
	goto bb
bc:
	fe = jF
	goto bd
be:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(h == 12) != 0 {
		goto cR
	}
cS:
	jJ = m.G1
	if jJ != 0 {
		goto cT
	}
	cg = (d + 1) & 65535
cU:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 13) != 0 {
		goto cV
	}
	U = G
cW:
	jN = m.G1
	if jN == 0 {
		goto cX
	}
	bj = cg
	bk = F
	bl = d
	bm = I
cY:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(h == 14) != 0 {
		goto cZ
	}
c0:
	jX = m.G1
	if jX == 0 {
		fp = bj
		fq = bk
		do = bl
		dp = bm
		ac = U
		dq = y
		bv = D
		bw = i
		bx = j
		bH = k
		goto bw
	}
	dl = bj
	aO = bk
	aP = bl
	au = bm
	aQ = U
	goto bf
cR:
	m.StepsLeft = c - 1
	Fn9339(m, b)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		l = b
		n = bh
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 12
		goto a
	}
	goto cS
cT:
	cg = bh
	goto cU
cV:
	m.StepsLeft = c - 1
	jL = Fn9406(m, b, cg)
	a = m.M
	c = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		l = b
		n = cg
		o = F
		p = d
		q = I
		r = G
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 13
		goto a
	}
	U = jL
	goto cW
cX:
	if I != 0 {
		goto c1
	}
	fi = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = fi
	bi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	jP = base.B2i32(bi == 0)
	if bi == 0 {
		cr = bi
		bo = jP
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if dk != 0 {
		cr = bi
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	if bi == 1 {
		goto c3
	}
c4:
	jT = *(*int32)(unsafe.Add(a, uint32(U+8)))
	jU = *(*int32)(unsafe.Add(a, uint32(U+12)))
	bj = b + 4
	bk = b + 276
	bl = jT
	bm = jU
	goto cY
c1:
	jO = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ff = *(*int32)(unsafe.Add(a, uint32(jO*12)+uint32(_consts[93])))
	if 8 < uint32(ff) {
		goto c5
	}
	fg = 0
c6:
	if ff == 50 {
		goto c7
	}
	fh = fg
c8:
	fi = fh
	goto c2
c5:
	fg = 2
	goto c6
c7:
	fh = 5
	goto c8
c3:
	jQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ-4)))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(jR))))
	jS = base.B2i32(fj == 117)
	if fj == 117 {
		cr = jS
		bo = dk
		bp = d
		bq = I
		ax = U
		br = y
		bs = D
		bt = i
		bu = j
		bG = k
		goto i
	}
	goto c4
cZ:
	m.StepsLeft = c - 1
	Fn9195(m, bj, bk, bl, bm, 24)
	a = m.M
	c = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		l = b
		n = bj
		o = bk
		p = bl
		q = bm
		r = U
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 14
		goto a
	}
	goto c0
bg:
	if au != 0 {
		ci = dl
		av = aO
		aR = aP
		aS = au
		aT = aQ
		ab = y
		aw = D
		aU = i
		aV = j
		aY = k
		goto r
	}
	fk = base.B2i32(y != 6)
	if y != 6 {
		ad = b
		ae = fk
		af = aO
		ag = aP
		ah = au
		V = aQ
		ai = y
		aj = D
		ak = i
		al = j
		am = k
		goto c
	}
	ch = fk
	goto bh
bi:
	m.StepsLeft = c - 1
	Fn9339(m, b)
	a = m.M
	c = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		l = b
		n = ch
		o = aO
		p = aP
		q = au
		r = aQ
		s = y
		t = D
		u = i
		v = j
		x = k
		w = 15
		goto a
	}
	goto bj
bk:
	if av&4 == 0 {
		ad = b
		ae = ci
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		ak = aU
		al = aV
		am = aY
		goto c
	}
	fl = base.B2i32(ab != 85)
	if ab != 85 {
		ad = b
		ae = fl
		af = av
		ag = aR
		ah = aS
		V = aT
		ai = ab
		aj = aw
		ak = aU
		al = aV
		am = aY
		goto c
	}
	dm = fl
	goto bl
bm:
	m.StepsLeft = c - 1
	Fn9339(m, b)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		l = b
		n = dm
		o = av
		p = aR
		q = aS
		r = aT
		s = ab
		t = aw
		u = aU
		v = aV
		x = aY
		w = 16
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 4
	goto bp
bq:
	cq = dn
	goto br
bs:
	m.StepsLeft = c - 1
	j8 = Fn9406(m, b, cq)
	a = m.M
	c = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		l = b
		n = cq
		o = cj
		p = bn
		q = ck
		r = cl
		s = cm
		t = cn
		u = co
		v = cp
		x = cN
		w = 17
		goto a
	}
	fm = j8
	goto bt
bu:
	fn = base.B2i32(ax == 0)
	if ax == 0 {
		fx = b
		fy = fn
		fz = bo
		fA = bp
		fB = bq
		fC = ax
		fD = br
		fE = bs
		fF = bt
		fG = bu
		gc = bG
		goto bJ
	}
	fo = fn
	goto bv
bx:
	fr = f + 36
	kc = *(*int32)(unsafe.Add(a, uint32(fr)))
	by = fr
	cs = kc
	goto by
bz:
	if cs == 0 {
		goto c9
	}
da:
	kf = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	kg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bz = b + 4
	bA = b + 276
	bB = kf
	bC = kg
	goto bA
c9:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f+40))))
	if ke != 1 {
		cA = b
		cB = by
		cC = cs
		cD = do
		cE = dp
		cF = dq
		cG = bv
		goto j
	}
	goto da
bB:
	m.StepsLeft = c - 1
	Fn9195(m, bz, bA, bB, bC, 6)
	a = m.M
	c = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		l = b
		n = by
		o = bz
		p = bA
		q = bB
		r = ac
		s = bC
		t = bv
		u = bw
		v = bx
		x = bH
		w = 18
		goto a
	}
	goto bC
bD:
	L = *(*int32)(unsafe.Add(a, uint32(by)))
	if L == 0 {
		cA = b
		cB = L
		cC = bz
		cD = bA
		cE = bB
		cF = bC
		cG = bv
		goto j
	}
	ct = f + 8
	aW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aW != 0 {
		goto db
	}
	dr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dr
	fs = dr
	cu = dr
dc:
	km = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ds = km + fs
	dt = f + 20
	kn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(kn+cu) < uint32(ds) {
		goto dd
	}
de:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ko == 140 {
		goto df
	}
	fv = cu
	cv = dt
	fw = ds
dg:
	if aW == -1 {
		fI = b
		fJ = L
		fK = fv
		fL = cv
		fM = fw
		fN = ac
		fO = aW
		fP = ct
		fQ = bw
		fR = bx
		gd = bH
		goto bN
	}
	cw = f + 12
	bD = *(*int32)(unsafe.Add(a, uint32(cw)))
	if bD&31 != 0 {
		goto dh
	}
	cx = b + 156
	cy = L
	dw = bD
	dx = cv
	dy = cw
	dz = aW
	cz = ct
	goto bE
db:
	kk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	kl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	fs = kk
	cu = kl
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds - cu
	goto de
df:
	du = f + 24
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	ft = 32
	fu = dv&ft + ft
	kp = dv | fu
	*(*uint16)(unsafe.Add(a, uint32(du))) = uint16(kp)
	fv = dv
	cv = du
	fw = fu
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	*(*int32)(unsafe.Add(a, uint32(cw))) = bD + 4
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aW + 1
	cA = b
	cB = L
	cC = bD
	cD = cv
	cE = cw
	cF = aW
	cG = ct
	goto j
bF:
	m.StepsLeft = c - 1
	Fn9224(m, cx, cz, cy)
	a = m.M
	c = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		l = cx
		n = cy
		o = dw
		p = dx
		q = dy
		r = ac
		s = dz
		t = cz
		u = bw
		v = bx
		x = bH
		w = 19
		goto a
	}
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = ac
	goto bI
bK:
	fH = fC
	goto bL
bM:
	m.G0 = an + 16
	m.StepsLeft = c
	return V
bO:
	fS = 0
	kw = m.G1
	if kw == 2 {
		goto di
	}
	fT = fS
dj:
	kD = m.G1
	if kD == 2 {
		goto dk
	}
	fU = fS
dl:
	kK = m.G1
	if kK == 0 {
		goto dm
	}
	dA = fT
dn:
	kM = m.G1
	fV = 0
	if base.B2i32(kM == fV)|base.B2i32(fU == fV) != 0 {
		goto do
	}
dp:
	kP = m.G1
	if kP == 0 {
		goto dq
	}
dr:
	k0 = m.G1
	if k0 == 1 {
		l = fI
		n = fJ
		o = fK
		p = fL
		q = fM
		r = fN
		s = fO
		t = fP
		u = fQ
		v = fR
		x = gd
		w = 20
		goto a
	}
	goto bP
di:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	fT = kC
	goto dj
ds:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	fX = 4
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + fX
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = dA
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + fX
	goto dr
dk:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	fU = kJ
	goto dl
dm:
	kL = *(*int32)(unsafe.Add(a, _consts[96]))
	dA = kL
	goto dn
do:
	fW = 1
	m.StepsLeft = c - 1
	kN = Fn9797(m, 17001210, 33, fW, dA)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == fW {
		goto ds
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, iK, iL, iM, iN, iO, D, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, C, bz, dM, fy, bf, fz, aA int32
	var fA, W, dN, fB, cf, X, Y, cg, ch, Z, aa, i7, i8, i9, ja, jb int32
	var jc, jd, g, je, jf, fC, fD, fE, jg, dO, bg, ab, jh, dP, ji, fF int32
	var dQ, jj, jk, aW, dR, dS, dT, dU, ci, dV, fG, dW, dX, jl, bh, dY int32
	var fH, jm, jn, cj, bA, fI, fJ, aB, jo, bB, dZ, ck, d0, fK, d1, d2 int32
	var jp, aC, d3, fL, cl, jq, d4, fM, jr, d5, cm, fN, fO, d6, d7, js int32
	var jt, ju, aX, d8, d9, ea, eb, cn, ec, fP, ed, ee, jv, bi, ef, fQ int32
	var jw, jx, co, bC, fR, fS, aY, jy, cp, eg, cq, eh, fT, ei, ej, jz int32
	var aZ, ek, jA, jB, el, cr, fU, fV, fW, fX, fY, fZ, aD, cs, bj, em int32
	var bk, bD, jC, f0, ct, cu, cv, jD, f1, jE, jF, en, f2, cw, jG, jH int32
	var jI, cx, cy, jJ, f3, jK, jL, c, e, f, bE, f4, d, bl, jM, cz int32
	var aE, aF, bm, jN, jO, cA, jP, f5, jQ, jR, bn, cB, cC, jS, jT, jU int32
	var a0, jV, jW, jX, bo, bF, jY, jZ, j0, ac, j1, j2, f6, j3, j4, eo int32
	var f7, j5, j6, f8, cD, f9, ga, gb, cE, bG, cF, cG, cH, cI, j7, gc int32
	var cJ, gd, ge, gf, gg, gh, gi, gj, gk, cK, cL, cM, aG, h, i, j8 int32
	var j9, gl, ka, bH, cN, ad, kb, kc, bI, kd, ke, kf, ep, kg, a1, eq int32
	var kh, ki, kj, kk, kl, km, kn, ko, gm, kp, gn, gp, kq, kr, gq, ks int32
	var kt, gr, ku, kv, gs, gt, kw, kx, ky, er, kz, gu, kA, kB, kC, kD int32
	var kE, kF, kG, bJ, kH, gv, cO, gw, kI, gx, es, gy, kJ, et, gz, gA int32
	var cP, bK, bL, eu, kK, gB, cQ, gC, ev, kL, S, gD, T, ak, U, gE int32
	var cR, N, bp, aH, bM, gF, kM, ew, ex, ey, gG, cS, aI, kN, ez, gH int32
	var gI, gJ, gK, kO, kP, kQ, cT, a2, cU, a3, kR, kS, kT, al, kU, kV int32
	var kW, cV, kX, kY, kZ, am, k0, k1, k2, eA, eB, gL, k3, k4, gM, cW int32
	var gN, gO, bN, aJ, bO, a4, a5, k5, k6, gP, k7, bP, cX, ae, k8, k9 int32
	var bQ, la, lb, lc, eC, ld, a6, eD, le, lf, lg, lh, li, lj, lk, ll int32
	var gQ, lm, gR, gS, ln, lo, gT, lp, lq, gU, lr, ls, gV, gW, lt, lu int32
	var lv, eE, lw, gX, lx, ly, lz, lA, lB, lC, lD, bR, lE, gY, cY, gZ int32
	var lF, g0, g1, g2, g3, g4, cZ, eF, eG, bS, bT, c0, lG, lH, an, bU int32
	var lI, c1, g5, eH, g6, g7, g8, g9, lJ, ha, hb, eI, bq, O, c2, bV int32
	var br, aK, bs, bW, bt, bu, lK, lL, bX, c3, lM, lN, bY, lO, lP, lQ int32
	var eJ, lR, aL, eK, lS, lT, lU, lV, lW, lX, lY, lZ, hc, l3, hd, he int32
	var l4, l5, hf, l6, l7, hg, l8, l9, hh, hi, ma, mb, mc, eL, md, hj int32
	var me, mf, mg, mh, mi, mj, mk, bZ, ml, hk, b0, hl, mm, eM, mn, eN int32
	var mo, hm, hn, mp, ho, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var mq, hp, G, c4, E, eZ, aM, I, J, P, Q, K, L, mr, c5, hq int32
	var c6, bv, ms, mt, c7, mu, hr, mv, mw, mx, my, mz, c8, mA, hs, mB int32
	var mC, ht, mD, b1, c9, da, mE, mF, mG, ao, mH, hu, mI, db, b2, mJ int32
	var mK, mL, af, mM, mN, mO, mP, e0, hv, mQ, mR, hw, e1, hx, hy, hz int32
	var hA, e2, e3, mS, e4, dc, e5, hB, hC, hD, hE, hF, ag, ah, ai, ap int32
	var R, hG, hH, V, mT, mU, mV, b3, dd, mW, mX, mY, mZ, de, df, m0 int32
	var m1, m2, aq, m3, m4, m5, dg, m6, m7, m8, aj, m9, na, nb, nc, e6 int32
	var hI, nd, ne, hJ, e7, hK, hL, hM, b4, dh, nf, ng, di, nh, ni, dj int32
	var nj, b5, nk, nl, nm, nn, no, aN, np, nq, nr, ns, nt, nu, nv, nw int32
	var a7, e8, e9, dk, dl, hN, hO, hP, nx, ny, nz, nA, nB, nC, nD, fa int32
	var nE, nF, hQ, nG, nH, hR, hS, bw, dm, fb, hT, aO, fc, nI, hU, dn int32
	var do, dp, nJ, hV, nK, nL, fd, fe, ff, nM, nN, nO, fg, fh, nP, hW int32
	var nQ, nR, hX, hY, hZ, h0, nS, nT, nU, nV, nW, nX, aP, nY, nZ, n0 int32
	var n1, n2, fi, n3, n4, b6, fj, h1, h2, h3, h4, h5, h6, h7, ar, b7 int32
	var b8, aQ, aR, n5, dq, h8, h9, n6, bx, dr, n7, ds, n8, n9, oa, ob int32
	var oc, dt, od, oe, of, og, a8, ia, ib, ic, oh, oi, oj, ok, ol, om int32
	var on, fk, oo, op, oq, id, b9, du, dv, or, os, dw, ot, ie, ou, ov int32
	var fl, ow, dx, ig, ox, oy, ih, oz, ii, fm, oA, ij, oB, ik, il, im int32
	var in, io, oC, oD, oE, oF, oG, oH, dy, oI, oJ, oK, oL, oM, ip, iq int32
	var aS, as, at, au, av, aw, ax, ay, oN, oO, dz, oP, oQ, oR, dA, ca int32
	var cb, a9, ba, bb, bc, bd, oS, oT, dB, ir, oU, oV, oW, oX, is, fn int32
	var cc, cd, oY, dC, oZ, o0, o1, dD, o2, it, o3, ce, o4, o5, o6, o7 int32
	var o8, aT, o9, pa, pb, pc, pd, pe, pf, pg, be, fo, fp, dE, dF, iu int32
	var iv, iw, ph, pi, pj, pk, pl, pm, pn, fq, po, pp, ix, pq, pr, iy int32
	var iz, by, dG, fr, iA, aU, fs, ps, iB, dH, dI, dJ, pt, iC, pu, pv int32
	var ft, fu, fv, pw, px, py, fw, fx, pz, iD, pA, pB, iE, iF, iG, iH int32
	var pC, pD, pE, pF, pG, pH, aV, pI, pJ, pK, pL, pM, pN, iI, pO, dK int32
	var pP, pQ, pR, dL, pS, iJ, az, pT, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, pU, pV, pW, pX, pY, pZ int32
	var F, p0, p1, p2 int32
	var p3, p4, p5 int64
	_, _, _, _ = jl, jp, jv, jz
	H = 0
	iK = m.G1
	if iK == 2 {
		goto K
	}
	C = l0
	bz = l1
	dM = l2
	fy = H
	bf = H
	fz = H
	aA = H
	fA = H
	W = H
	dN = H
	fB = H
	cf = H
	X = H
	Y = H
	cg = H
	ch = H
	Z = H
	aa = H
L:
	i7 = m.G1
	if i7 == 2 {
		goto M
	}
	g = H
N:
	je = m.G1
	if je == 0 {
		goto O
	}
	dO = fz
	bg = fA
	ab = fB
P:
	jh = m.G1
	if jh == 0 {
		goto Q
	}
	aD = bz
	cs = dM
	bj = fy
	em = dO
	bk = bg
	bD = dN
R:
	jC = m.G1
	if jC == 0 {
		goto S
	}
	ct = C
	cu = cs
	cv = em
T:
	jD = m.G1
	f1 = 0
	if base.B2i32(jD == f1)|base.B2i32(g == f1) != 0 {
		goto U
	}
V:
	jF = m.G1
	if jF == 0 {
		az = bj
		goto b
	}
	en = ct
	f2 = cu
	cw = cv
W:
	jG = m.G1
	if jG == 0 {
		goto X
	}
	cx = en
	cy = f2
Y:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
aa:
	jL = m.G1
	if jL == 0 {
		az = bj
		goto b
	}
	c = cx
	e = aD
	f = cy
	bE = bj
	f4 = cw
	d = bk
	bl = bD
ab:
	jM = m.G1
	if jM == 0 {
		goto ac
	}
	cz = f4
	aE = cf
	aF = cg
	bm = ch
ad:
	jN = m.G1
	if jN == 0 {
		goto ae
	}
	cA = cz
af:
	jP = m.G1
	if jP == 0 {
		goto ag
	}
	bn = bE
	cB = bf
	cC = cA
ah:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(g == 2) != 0 {
		goto ai
	}
	a0 = cC
aj:
	jV = m.G1
	if jV == 0 {
		goto ak
	}
	bo = cB
	bF = bm
al:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
	ac = bn
an:
	j1 = m.G1
	if j1 == 0 {
		goto ao
	}
	f9 = a0
	ga = aE
	gb = aF
ap:
	cE = ac
	bG = bo
	cF = f9
	cG = ga
	cH = gb
	cI = bF
i:
	j7 = m.G1
	if j7 == 0 {
		goto aq
	}
	gg = cE
	gh = cF
	gi = cG
	gj = cH
	gk = cI
ar:
	cK = gg
	cL = bG
	cM = gh
	aG = gi
	h = gj
	i = gk
j:
	j8 = m.G1
	if j8 == 0 {
		goto as
	}
	bH = cK
	cN = cL
	ad = cM
at:
	kb = m.G1
	if kb == 0 {
		goto au
	}
	bI = cN
av:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
	ep = bH
ax:
	kg = m.G1
	if kg == 0 {
		cO = ep
		gw = bI
		goto ay
	}
	a1 = ep
	eq = bI
az:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	gv = a1
aB:
	cO = gv
	gw = eq
ay:
	kI = m.G1
	if kI == 0 {
		goto aC
	}
	gA = cO
	cP = gw
	bK = ad
	bL = aA
	eu = bl
aD:
	kK = m.G1
	if kK == 0 {
		goto aE
	}
	cQ = gA
	gC = cP
	ev = eu
aF:
	kL = m.G1
	if kL == 0 {
		goto aG
	}
	S = W
	gD = ev
	T = Y
	ak = Z
	U = aa
aH:
	gE = cQ
	cR = gC
	N = bK
	bp = bL
	aH = gD
	bM = aG
	gF = X
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = m.G1
	if kM == 0 {
		goto aJ
	}
	cS = gE
	aI = gF
aK:
	kN = m.G1
	if kN == 0 {
		goto aL
	}
	cT = cS
	a2 = cR
	cU = bp
	a3 = bM
aM:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(g == 6) != 0 {
		goto aN
	}
	al = cT
aO:
	kU = m.G1
	if kU == 0 {
		goto aP
	}
	cV = cU
aQ:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	am = cV
aS:
	k0 = m.G1
	if k0 == 0 {
		goto aT
	}
	gN = am
	gO = aI
aU:
	bN = al
	aJ = a2
	bO = gN
	a4 = a3
	a5 = gO
g:
	k5 = m.G1
	if k5 == 0 {
		goto aV
	}
	bP = bN
	cX = bO
	ae = aH
aW:
	k8 = m.G1
	if k8 == 0 {
		goto aX
	}
	bQ = cX
aY:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(g == 8) != 0 {
		goto aZ
	}
	eC = bP
a0:
	ld = m.G1
	if ld == 0 {
		cY = eC
		gZ = bQ
		goto a1
	}
	a6 = eC
	eD = bQ
a2:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 9) != 0 {
		goto a3
	}
	gY = a6
a4:
	cY = gY
	gZ = eD
a1:
	lF = m.G1
	if lF == 0 {
		goto a5
	}
	g2 = cY
	g3 = ae
	g4 = a4
a6:
	cZ = g2
	eF = aJ
	eG = gZ
	bS = g3
	bT = g4
	c0 = a5
o:
	lG = m.G1
	if lG == 0 {
		goto a7
	}
	eH = cZ
	g6 = eF
	g7 = N
	g8 = eG
	g9 = c0
a8:
	lJ = m.G1
	if lJ == 0 {
		goto a9
	}
	ha = g6
	hb = g7
ba:
	eI = eH
	bq = ha
	O = hb
	c2 = g8
	bV = S
	br = bS
	aK = bT
	bs = g9
	bW = T
	bt = ak
	bu = U
p:
	lK = m.G1
	if lK == 0 {
		goto bb
	}
	bX = eI
	c3 = c2
bc:
	lM = m.G1
	if lM == 0 {
		goto bd
	}
	bY = c3
be:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 10) != 0 {
		goto bf
	}
	eJ = bX
bg:
	lR = m.G1
	if lR == 0 {
		b0 = eJ
		hl = bY
		goto bh
	}
	aL = eJ
	eK = bY
bi:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(g == 11) != 0 {
		goto bj
	}
	hk = aL
bk:
	b0 = hk
	hl = eK
bh:
	mm = m.G1
	if mm == 0 {
		goto bl
	}
	eO = b0
	eP = bq
	eQ = O
	eR = hl
	eS = bV
	eT = br
	eU = aK
	eV = bs
	eW = bW
	eX = bt
	eY = bu
q:
	mq = m.G1
	if mq != 0 {
		goto bm
	}
	hp = 0
bn:
	G = eO
	c4 = hp
	E = eQ
	eZ = eR
	aM = eS
	I = eT
	J = eU
	P = eV
	Q = eW
	K = eX
	L = eY
bo:
	mr = m.G1
	if mr == 0 {
		goto bp
	}
	c6 = c4
	bv = eZ
bq:
	ms = m.G1
	if ms == 0 {
		goto br
	}
	c7 = c6
bs:
	mu = m.G1
	if c7 != 0 {
		goto bt
	}
	hr = 1
bu:
	if hr != 0 {
		goto bv
	}
bw:
	my = m.G1
	if my == 0 {
		goto bx
	}
	c8 = c7
by:
	mA = m.G1
	if mA == 0 {
		goto bz
	}
	b1 = c8
	c9 = bv
	da = aM
bA:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(g == 13) != 0 {
		goto bB
	}
	ao = da
bC:
	mH = m.G1
	if mH == 0 {
		goto bD
	}
	db = b1
	b2 = c9
bE:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(g == 14) != 0 {
		goto bF
	}
	af = G
bG:
	mM = m.G1
	if mM == 0 {
		goto bH
	}
	hy = db
bI:
	hz = af
	hA = hy
	e2 = b2
	e3 = ao
bJ:
	mS = m.G1
	if mS == 0 {
		goto bK
	}
	hD = hz
	hE = hA
	hF = e3
	ag = P
	ah = Q
	ai = K
bL:
	ap = e
	R = hD
	hG = hE
	hH = e2
	V = hF
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = m.G1
	if mT == 0 {
		goto bN
	}
	b3 = hG
	dd = hH
bO:
	mW = m.G1
	if mW == 0 {
		goto bP
	}
	de = b3
	df = dd
bQ:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(g == 15) != 0 {
		goto bR
	}
	aq = df
bS:
	m3 = m.G1
	if m3 == 0 {
		goto bT
	}
	dg = de
bU:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(g == 16) != 0 {
		goto bV
	}
	aj = dg
bW:
	m9 = m.G1
	if m9 == 0 {
		goto bX
	}
	hL = R
bY:
	hM = hL
	b4 = aj
	dh = aq
bZ:
	nf = m.G1
	if nf == 0 {
		goto b0
	}
	di = hM
b1:
	nh = m.G1
	if nh == 0 {
		goto b2
	}
	dj = ap
b3:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
b5:
	n2 = m.G1
	if n2 == 0 {
		goto b6
	}
	fi = dj
b7:
	n3 = m.G1
	if n3 == 0 {
		goto b8
	}
	h4 = di
	h5 = b4
	h6 = dh
	h7 = V
b9:
	ar = fi
	b7 = h4
	b8 = h5
	aQ = h6
	aR = h7
h:
	n5 = m.G1
	if n5 == 0 {
		goto ca
	}
	bx = b7
	dr = b8
cb:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(g == 18) != 0 {
		goto cc
	}
cd:
	oM = m.G1
	if oM == 0 {
		goto ce
	}
	iq = ar
cf:
	aS = iq
	as = bx
	at = dr
	au = aQ
	av = aR
	aw = ag
	ax = ah
	ay = ai
c:
	oN = m.G1
	if oN == 0 {
		goto cg
	}
	dz = aS
ch:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(g == 19) != 0 {
		goto ci
	}
cj:
	oR = m.G1
	if oR == 0 {
		goto ck
	}
	dA = dz
	ca = as
	cb = at
	a9 = au
	ba = av
	bb = aw
	bc = ax
	bd = ay
k:
	oS = m.G1
	oT = m.G1
	if oT != 0 {
		goto cl
	}
	dB = base.B2i32(I == 0)
cm:
	if dB != 0 {
		goto cn
	}
	ir = 1
co:
	if ir != 0 {
		goto cp
	}
cq:
	oX = m.G1
	if oX == 0 {
		goto cr
	}
	fn = dB
	cc = ca
	cd = cb
cs:
	oY = m.G1
	if oY == 0 {
		goto ct
	}
	dC = fn
cu:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(g == 21) != 0 {
		goto cv
	}
	dD = dC
cw:
	o2 = m.G1
	if dD != 0 {
		goto cx
	}
	it = 1
cy:
	if it != 0 {
		goto cz
	}
cA:
	pN = m.G1
	if pN == 0 {
		goto cB
	}
	dK = dD
cC:
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(g == 23) != 0 {
		goto cD
	}
cE:
	pR = m.G1
	if pR == 0 {
		goto cF
	}
	dL = dK
r:
	pS = m.G1
	if pS == 0 {
		goto cG
	}
cH:
	az = cc
b:
	pT = m.G1
	if pT == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 72
	iO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(D)))
	iQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	iV = *(*int32)(unsafe.Add(a, uint32(D)+28))
	iW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	iY = *(*int32)(unsafe.Add(a, uint32(D)+40))
	iZ = *(*int32)(unsafe.Add(a, uint32(D)+44))
	i0 = *(*int32)(unsafe.Add(a, uint32(D)+48))
	i1 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	i2 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(D)+64))
	i5 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	i6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	C = iP
	bz = i6
	dM = iQ
	fy = iR
	bf = iS
	fz = iT
	aA = iU
	fA = iV
	W = iX
	dN = iW
	fB = iY
	cf = iZ
	X = i0
	Y = i1
	cg = i2
	ch = i3
	Z = i4
	aa = i5
	goto L
a:
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = B
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY + 4
	pZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = A
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 72
	m.StepsLeft = b
	return 0
M:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 4
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	g = jd
	goto N
O:
	jf = m.G0
	fC = 16
	fD = jf - fC
	m.G0 = fD
	fE = *(*int32)(unsafe.Add(a, uint32(C+12)))
	jg = *(*int32)(unsafe.Add(a, uint32(C+fC)))
	dO = base.B2i32(uint32(jg) <= uint32(fE))
	bg = fE
	ab = fD
	goto P
Q:
	if dO == 0 {
		goto cJ
	}
cK:
	fF = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if dQ == fF {
		goto cL
	}
	jk = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aW = bg - jk
	dR = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if dR == 0 {
		aB = aW
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	if dU == dT {
		cj = dT
		bA = aW
		goto t
	}
	ci = dT
	dV = dU
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = 1
	dW = int32(uint32(dV-ci)>>(uint(fG)%32)) + ci
	dX = *(*int32)(unsafe.Add(a, uint32(dS+dW<<3)))
	jl = base.B2i32(uint32(aW) < uint32(dX))
	if uint32(aW) < uint32(dX) {
		goto cN
	}
	bh = dW + fG
cO:
	if uint32(aW) < uint32(dX) {
		goto cP
	}
	dY = dV
cQ:
	if uint32(bh) < uint32(dY) {
		ci = bh
		dV = dY
		goto cM
	}
	if bh == 0 {
		goto cR
	}
	fH = dS + bh<<3
	jm = *(*int32)(unsafe.Add(a, uint32(fH-8)))
	jn = *(*int32)(unsafe.Add(a, uint32(fH-4)))
	cj = bh
	bA = aW - jm + jn
t:
	if uint32(dU) <= uint32(cj) {
		aB = bA
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(dS+cj<<3+4)))
	if uint32(bA) < uint32(fI) {
		goto cS
	}
	fJ = fI
cT:
	aB = fJ
s:
	jo = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	if dZ == 0 {
		goto u
	}
	ck = 0
	d0 = dZ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 1
	d1 = int32(uint32(d0-ck)>>(uint(fK)%32)) + ck
	d2 = *(*int32)(unsafe.Add(a, uint32(bB+d1<<3)))
	jp = base.B2i32(uint32(aB) < uint32(d2))
	if uint32(aB) < uint32(d2) {
		goto cV
	}
	aC = d1 + fK
cW:
	if uint32(aB) < uint32(d2) {
		goto cX
	}
	d3 = d0
cY:
	if uint32(aC) < uint32(d3) {
		ck = aC
		d0 = d3
		goto cU
	}
	if aC == 0 {
		cl = aC
		goto cZ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bB+aC<<3-8)))
	if fL != aB {
		d4 = aC
		fM = fL
		goto c0
	}
	cl = aC - 1
cZ:
	if cl == 0 {
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bB+cl<<3-8)))
	d4 = cl
	fM = jq
c0:
	jr = *(*int32)(unsafe.Add(a, uint32(bB+d4<<3-4)))
	d5 = d4
	cm = jr + (aB - fM)
c1:
	if uint32(dZ) <= uint32(d5) {
		d6 = cm
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bB+d5<<3+4)))
	if uint32(cm) < uint32(fN) {
		goto c2
	}
	fO = fN
c3:
	d6 = fO
v:
	d7 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	if d7 == 0 {
		goto c4
	}
	ju = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aX = bg - ju
	d8 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	if d8 == 0 {
		aY = aX
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(d8+4)))
	if eb == ea {
		co = ea
		bC = aX
		goto x
	}
	cn = ea
	ec = eb
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 1
	ed = int32(uint32(ec-cn)>>(uint(fP)%32)) + cn
	ee = *(*int32)(unsafe.Add(a, uint32(d9+ed<<3)))
	jv = base.B2i32(uint32(aX) < uint32(ee))
	if uint32(aX) < uint32(ee) {
		goto c6
	}
	bi = ed + fP
c7:
	if uint32(aX) < uint32(ee) {
		goto c8
	}
	ef = ec
c9:
	if uint32(bi) < uint32(ef) {
		cn = bi
		ec = ef
		goto c5
	}
	if bi == 0 {
		goto da
	}
	fQ = d9 + bi<<3
	jw = *(*int32)(unsafe.Add(a, uint32(fQ-8)))
	jx = *(*int32)(unsafe.Add(a, uint32(fQ-4)))
	co = bi
	bC = aX - jw + jx
x:
	if uint32(eb) <= uint32(co) {
		aY = bC
		goto w
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d9+co<<3+4)))
	if uint32(bC) < uint32(fR) {
		goto db
	}
	fS = fR
dc:
	aY = fS
w:
	jy = *(*int32)(unsafe.Add(a, uint32(C+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(d7)))
	eg = *(*int32)(unsafe.Add(a, uint32(d7+4)))
	if eg == 0 {
		goto y
	}
	cq = 0
	eh = eg
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 1
	ei = int32(uint32(eh-cq)>>(uint(fT)%32)) + cq
	ej = *(*int32)(unsafe.Add(a, uint32(cp+ei<<3)))
	jz = base.B2i32(uint32(aY) < uint32(ej))
	if uint32(aY) < uint32(ej) {
		goto de
	}
	aZ = ei + fT
df:
	if uint32(aY) < uint32(ej) {
		goto dg
	}
	ek = eh
dh:
	if uint32(aZ) < uint32(ek) {
		cq = aZ
		eh = ek
		goto dd
	}
	if aZ == 0 {
		goto y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cp+aZ<<3-8)))
	jB = *(*int32)(unsafe.Add(a, uint32(cp+aZ<<3-4)))
	el = aZ
	cr = jB + (aY - jA)
di:
	if uint32(eg) <= uint32(el) {
		fW = cr
		goto dj
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cp+el<<3+4)))
	if uint32(cr) < uint32(fU) {
		goto dk
	}
	fV = fU
dl:
	fW = fV
dj:
	fX = fW
dm:
	fY = C + 62
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	aD = d6
	cs = base.B2i32(fZ != 8)
	bj = fF
	em = fY
	bk = fX
	bD = fZ
	goto R
cJ:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ji = base.B2i32(dP != bz)
	if dP != bz {
		c = C
		e = bz
		f = dM
		bE = dP
		f4 = ji
		d = bg
		bl = dN
		goto ab
	}
	goto cK
cL:
	jj = *(*int32)(unsafe.Add(a, uint32(C+32)))
	d6 = jj
	goto v
cN:
	bh = ci
	goto cO
cP:
	dY = dW
	goto cQ
cR:
	cj = 0
	bA = aW
	goto t
cS:
	fJ = bA
	goto cT
u:
	d5 = 0
	cm = aB + jo
	goto c1
cV:
	aC = ck
	goto cW
cX:
	d3 = d1
	goto cY
c2:
	fO = cm
	goto c3
c4:
	js = *(*int32)(unsafe.Add(a, uint32(C+32)))
	jt = *(*int32)(unsafe.Add(a, uint32(C+36)))
	fX = jt + js
	goto dm
c6:
	bi = cn
	goto c7
c8:
	ef = ed
	goto c9
da:
	co = 0
	bC = aX
	goto x
db:
	fS = bC
	goto dc
y:
	el = 0
	cr = aY + jy
	goto di
de:
	aZ = cq
	goto df
dg:
	ek = ei
	goto dh
dk:
	fV = cr
	goto dl
S:
	if cs != 0 {
		en = C
		f2 = cs
		cw = em
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 19
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 16777614
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	p3 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = p3
	ct = f0 + 276
	cu = f0 + 4
	cv = bk - aD
	goto T
U:
	m.StepsLeft = b - 1
	Fn9199(m, cu, ct, aD, cv, 253, ab)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		j = ct
		k = aD
		l = cu
		n = bj
		o = bf
		p = cv
		q = aA
		r = bk
		s = W
		t = bD
		u = cf
		v = X
		w = Y
		x = cg
		y = ch
		z = Z
		A = aa
		B = 0
		goto a
	}
	goto V
X:
	jH = bD + 1
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(en+4)))
	cx = jI
	cy = bk - aD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9516(m, cx, aD, cy, 16777614, 19)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	jK = m.G1
	if jK == f3 {
		j = cx
		k = aD
		l = cy
		n = bj
		o = bf
		p = cw
		q = aA
		r = bk
		s = W
		t = bD
		u = cf
		v = X
		w = Y
		x = cg
		y = ch
		z = Z
		A = aa
		B = f3
		goto a
	}
	goto aa
ac:
	cz = base.B2i32(uint32((bE-48)&255) < 10)
	aE = 1
	aF = d
	bm = 0
	goto ad
ae:
	if cz != 0 {
		cK = bE
		cL = bf
		cM = cz
		aG = aE
		h = aF
		i = bm
		goto j
	}
	jO = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	cA = base.B2i32(0 <= jO)
	goto af
ag:
	if cA != 0 {
		cE = bE
		bG = bf
		cF = cA
		cG = aE
		cH = aF
		cI = bm
		goto i
	}
	f5 = c + 40
	jQ = *(*int32)(unsafe.Add(a, uint32(f5)))
	jR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bn = f5
	cB = jR - d
	cC = jQ
	goto ah
ai:
	m.StepsLeft = b - 1
	jT = Fn9205(m, cC, d, cB)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		j = c
		k = e
		l = f
		n = bn
		o = cB
		p = cC
		q = aA
		r = d
		s = W
		t = bl
		u = aE
		v = X
		w = Y
		x = aF
		y = bm
		z = Z
		A = aa
		B = 2
		goto a
	}
	a0 = jT
	goto aj
ak:
	jW = base.B2i32(a0 == 0)
	if a0 == 0 {
		cE = bn
		bG = jW
		cF = a0
		cG = aE
		cH = aF
		cI = bm
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = jX
	bF = 0
	goto al
am:
	m.StepsLeft = b - 1
	jZ = Fn9204(m, bo, d, a0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		j = c
		k = e
		l = f
		n = bn
		o = bo
		p = a0
		q = aA
		r = d
		s = W
		t = bl
		u = aE
		v = X
		w = Y
		x = aF
		y = bF
		z = Z
		A = aa
		B = 3
		goto a
	}
	ac = jZ
	goto an
ao:
	j2 = base.B2i32(ac < 0)
	if ac < 0 {
		cE = ac
		bG = bo
		cF = j2
		cG = aE
		cH = aF
		cI = bF
		goto i
	}
	f6 = 1
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+472)))
	if uint32(ac) <= 130047 {
		goto dn
	}
	cD = 0
do:
	if cD != 0 {
		cK = ac
		cL = bo
		cM = cD
		aG = f6
		h = d
		i = bF
		goto j
	}
	f9 = cD
	ga = f6
	gb = d
	goto ap
dn:
	eo = 3
	f7 = 8
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(f7)%32)))+uint32(_consts[97]))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(eo)%32))&31|j5<<5)+uint32(_consts[98]))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac&7|j6<<(uint(eo)%32))+uint32(_consts[99]))))
	cD = base.B2i32(uint32(int32(uint32(f8&240)>>4)) <= uint32(j4)) & int32(uint32(f8&f7)>>(uint(eo)%32))
	goto do
aq:
	gc = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	ge = base.B2i32(gd != 45)
	if gd != 45 {
		cK = cJ
		cL = bG
		cM = ge
		aG = gc
		h = d
		i = gc
		goto j
	}
	gf = 1
	gg = cJ
	gh = ge
	gi = 2
	gj = cJ + gf
	gk = gf
	goto ar
as:
	j9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	bH = gl
	cN = base.B2i32(ka != 1)
	ad = j9 - gl
	goto at
au:
	if cN != 0 {
		a1 = bH
		eq = cN
		goto az
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bI = kc
	goto av
aw:
	m.StepsLeft = b - 1
	ke = Fn9205(m, bI, bH, ad)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		j = c
		k = e
		l = f
		n = bH
		o = bI
		p = ad
		q = aA
		r = d
		s = W
		t = bl
		u = aG
		v = X
		w = Y
		x = h
		y = i
		z = Z
		A = aa
		B = 4
		goto a
	}
	ep = ke
	goto ax
aA:
	ki = m.G1
	if ki == 2 {
		goto dp
	}
	gm = 0
dq:
	kp = m.G1
	gn = 0
	if base.B2i32(kp == gn)&base.B2i32(gn <= ad) != 0 {
		goto dr
	}
	kz = m.G1
	gu = 0
	if base.B2i32(kz == gu)|base.B2i32(gm == gu) != 0 {
		goto ds
	}
dt:
	kB = m.G1
	if kB == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	kH = m.G1
	if kH == 1 {
		j = c
		k = e
		l = f
		n = a1
		o = eq
		p = ad
		q = aA
		r = d
		s = W
		t = bl
		u = aG
		v = X
		w = Y
		x = h
		y = i
		z = Z
		A = aa
		B = 5
		goto a
	}
	gv = bJ
	goto aB
dv:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	bJ = 0
	goto d
dp:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	gm = ko
	goto dq
dr:
	gp = 0
	if ad == gp {
		er = gp
		goto z
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[100]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(kr)+uint32(_consts[101]))))
	if gq == 0 {
		goto dw
	}
	if ad == 1 {
		goto l
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(a1+1))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[100]))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(kt+gq<<4)+uint32(_consts[101]))))
	if gr == 0 {
		goto dx
	}
	if ad == 2 {
		goto l
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(a1+2))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[100]))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(kv+gr<<4)+uint32(_consts[101]))))
	if gs == 0 {
		goto dy
	}
	if ad == 3 {
		goto l
	}
	gt = 4
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(a1+3))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[100]))))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx+gs<<(uint(gt)%32))+uint32(_consts[101]))))
	if ky == 0 {
		er = gt
		goto z
	}
l:
	er = 0
z:
	bJ = er
	goto d
dw:
	bJ = 1
	goto d
dx:
	bJ = 2
	goto d
dy:
	bJ = 3
	goto d
ds:
	m.StepsLeft = b - 1
	Fn9721(m, 16950255, 16908125, 365, 16855909)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto dv
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gx = 1
	if uint32(cO) <= uint32(gx) {
		goto dz
	}
	es = cO
dA:
	gy = c + 12
	kJ = *(*int32)(unsafe.Add(a, uint32(gy)))
	et = es + kJ
	*(*int32)(unsafe.Add(a, uint32(gy))) = et
	gz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gA = es
	cP = base.B2i32(uint32(et) < uint32(gz))
	bK = et
	bL = gz
	eu = 0
	goto aD
dz:
	es = gx
	goto dA
aE:
	if cP != 0 {
		gB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
		cQ = base.B2i32(gB != e)
		gC = gB
		ev = 0
		goto aF
	}
	eO = bK
	eP = cP
	eQ = bL
	eR = bL
	eS = W
	eT = eu
	eU = aG
	eV = X
	eW = Y
	eX = Z
	eY = aa
	goto q
aG:
	if cQ != 0 {
		S = c + 12
		gD = 0
		T = c + 16
		ak = c + 61
		U = c + 40
		goto aH
	}
	eI = cQ
	bq = e
	O = bK
	c2 = bL
	bV = W
	br = ev
	aK = aG
	bs = X
	bW = Y
	bt = Z
	bu = aa
	goto p
aJ:
	ew = cR & 255
	ex = ew - 41
	if uint32(ex) <= 4 {
		goto dB
	}
	gG = ex
dC:
	cS = ew
	aI = gG
	goto aK
dB:
	ey = int32(1) << (uint(ex) % 32) & 21
	if ey != 0 {
		eI = ew
		bq = cR
		O = N
		c2 = bp
		bV = S
		br = aH
		aK = bM
		bs = ey
		bW = T
		bt = ak
		bu = U
		goto p
	}
	gG = ey
	goto dC
aL:
	if bM == 0 {
		goto dD
	}
	ez = 1
	gH = 0
	gI = base.B2i32(base.B2i32(uint32((cS-48)&255) < 10) == gH)
	if gI == gH {
		goto dE
	}
	gJ = 18100332
	gK = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	kO = base.B2i32(0 <= gK)
	if 0 <= gK {
		bN = kO
		aJ = gJ
		bO = bp
		a4 = ez
		a5 = aI
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(T)))
	kQ = *(*int32)(unsafe.Add(a, uint32(U)))
	cT = kQ
	a2 = gJ
	cU = kP - N
	a3 = ez
	goto aM
dD:
	bN = cS
	aJ = aH
	bO = bp
	a4 = bM
	a5 = aI
	goto g
dE:
	cZ = 1
	eF = gI
	eG = bp
	bS = aH
	bT = ez
	c0 = aI
	goto o
aN:
	m.StepsLeft = b - 1
	kS = Fn9205(m, cT, N, cU)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		j = c
		k = e
		l = f
		n = cT
		o = a2
		p = N
		q = cU
		r = d
		s = S
		t = aH
		u = a3
		v = aI
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 6
		goto a
	}
	al = kS
	goto aO
aP:
	kV = base.B2i32(al == 0)
	if al == 0 {
		bN = al
		aJ = a2
		bO = kV
		a4 = a3
		a5 = aI
		goto g
	}
	kW = *(*int32)(unsafe.Add(a, uint32(U)))
	cV = kW
	goto aQ
aR:
	m.StepsLeft = b - 1
	kY = Fn9204(m, cV, N, al)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		j = c
		k = e
		l = f
		n = al
		o = a2
		p = N
		q = cV
		r = d
		s = S
		t = aH
		u = a3
		v = aI
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 7
		goto a
	}
	am = kY
	goto aS
aT:
	k1 = base.B2i32(am < 0)
	if am < 0 {
		bN = al
		aJ = a2
		bO = am
		a4 = a3
		a5 = k1
		goto g
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = *(*int32)(unsafe.Add(a, uint32(k2+472)))
	if uint32(am) <= 130047 {
		goto dF
	}
	cW = 0
dG:
	if cW != 0 {
		cZ = al
		eF = a2
		eG = cW
		bS = aH
		bT = a3
		c0 = eA
		goto o
	}
	gN = cW
	gO = eA
	goto aU
dF:
	eB = 3
	gL = 8
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(gL)%32)))+uint32(_consts[97]))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(eB)%32))&31|k3<<5)+uint32(_consts[98]))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(am&7|k4<<(uint(eB)%32))+uint32(_consts[99]))))
	cW = base.B2i32(uint32(int32(uint32(gM&240)>>4)) <= uint32(eA)) & int32(uint32(gM&gL)>>(uint(eB)%32))
	goto dG
aV:
	k6 = *(*int32)(unsafe.Add(a, uint32(T)))
	gP = *(*int32)(unsafe.Add(a, uint32(S)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bP = gP
	cX = base.B2i32(k7 != 1)
	ae = k6 - gP
	goto aW
aX:
	if cX != 0 {
		a6 = bP
		eD = cX
		goto a2
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = k9
	goto aY
aZ:
	m.StepsLeft = b - 1
	lb = Fn9205(m, bQ, bP, ae)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		j = c
		k = e
		l = f
		n = bP
		o = aJ
		p = N
		q = bQ
		r = d
		s = S
		t = ae
		u = a4
		v = a5
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 8
		goto a
	}
	eC = lb
	goto a0
a3:
	lf = m.G1
	if lf == 2 {
		goto dH
	}
	gQ = 0
dI:
	lm = m.G1
	gR = 0
	if base.B2i32(lm == gR)&base.B2i32(gR <= ae) != 0 {
		goto dJ
	}
	lw = m.G1
	gX = 0
	if base.B2i32(lw == gX)|base.B2i32(gQ == gX) != 0 {
		goto dK
	}
dL:
	ly = m.G1
	if ly == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	lE = m.G1
	if lE == 1 {
		j = c
		k = e
		l = f
		n = a6
		o = aJ
		p = N
		q = eD
		r = d
		s = S
		t = ae
		u = a4
		v = a5
		w = T
		x = h
		y = i
		z = ak
		A = U
		B = 9
		goto a
	}
	gY = bR
	goto a4
dN:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	bR = 0
	goto e
dH:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	gQ = ll
	goto dI
dJ:
	gS = 0
	if ae == gS {
		eE = gS
		goto A
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[100]))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[101]))))
	if gT == 0 {
		goto dO
	}
	if ae == 1 {
		goto m
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(a6+1))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(lp)+uint32(_consts[100]))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(lq+gT<<4)+uint32(_consts[101]))))
	if gU == 0 {
		goto dP
	}
	if ae == 2 {
		goto m
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(a6+2))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+uint32(_consts[100]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ls+gU<<4)+uint32(_consts[101]))))
	if gV == 0 {
		goto dQ
	}
	if ae == 3 {
		goto m
	}
	gW = 4
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(a6+3))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+uint32(_consts[100]))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu+gV<<(uint(gW)%32))+uint32(_consts[101]))))
	if lv == 0 {
		eE = gW
		goto A
	}
m:
	eE = 0
A:
	bR = eE
	goto e
dO:
	bR = 1
	goto e
dP:
	bR = 2
	goto e
dQ:
	bR = 3
	goto e
dK:
	m.StepsLeft = b - 1
	Fn9721(m, 16950255, 16908125, 365, 16855909)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dN
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	g0 = 1
	if uint32(cY) <= uint32(g0) {
		goto dR
	}
	g1 = cY
dS:
	g2 = g1
	g3 = aJ
	g4 = 0
	goto a6
dR:
	g1 = g0
	goto dS
a7:
	lH = *(*int32)(unsafe.Add(a, uint32(S)))
	an = cZ + lH
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	lI = base.B2i32(uint32(bU) <= uint32(an))
	if uint32(bU) <= uint32(an) {
		eO = an
		eP = lI
		eQ = N
		eR = bU
		eS = S
		eT = bS
		eU = bT
		eV = c0
		eW = T
		eX = ak
		eY = U
		goto q
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	g5 = base.B2i32(c1 != e)
	if c1 != e {
		gE = an
		cR = c1
		N = an
		bp = bU
		aH = bS
		bM = bT
		gF = g5
		goto aI
	}
	eH = an
	g6 = c1
	g7 = an
	g8 = bU
	g9 = g5
	goto a8
a9:
	ha = e
	hb = eH
	goto ba
bb:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	bX = c2 - O
	c3 = base.B2i32(lL != 1)
	goto bc
bd:
	if c3 != 0 {
		aL = bX
		eK = c3
		goto bi
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bY = lN
	goto be
bf:
	m.StepsLeft = b - 1
	lP = Fn9205(m, bY, O, bX)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		j = c
		k = e
		l = f
		n = bX
		o = bq
		p = O
		q = bY
		r = d
		s = bV
		t = br
		u = aK
		v = bs
		w = bW
		x = h
		y = i
		z = bt
		A = bu
		B = 10
		goto a
	}
	eJ = lP
	goto bg
bj:
	lT = m.G1
	if lT == 2 {
		goto dT
	}
	hc = 0
dU:
	l3 = m.G1
	hd = 0
	if base.B2i32(l3 == hd)&base.B2i32(hd <= aL) != 0 {
		goto dV
	}
	md = m.G1
	hj = 0
	if base.B2i32(md == hj)|base.B2i32(hc == hj) != 0 {
		goto dW
	}
dX:
	mf = m.G1
	if mf == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ml = m.G1
	if ml == 1 {
		j = c
		k = e
		l = f
		n = aL
		o = bq
		p = O
		q = eK
		r = d
		s = bV
		t = br
		u = aK
		v = bs
		w = bW
		x = h
		y = i
		z = bt
		A = bu
		B = 11
		goto a
	}
	hk = bZ
	goto bk
dZ:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	bZ = 0
	goto f
dT:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	hc = lZ
	goto dU
dV:
	he = 0
	if aL == he {
		eL = he
		goto B
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+uint32(_consts[100]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+uint32(_consts[101]))))
	if hf == 0 {
		goto d0
	}
	if aL == 1 {
		goto n
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+uint32(_consts[100]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l7+hf<<4)+uint32(_consts[101]))))
	if hg == 0 {
		goto d1
	}
	if aL == 2 {
		goto n
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+uint32(_consts[100]))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l9+hg<<4)+uint32(_consts[101]))))
	if hh == 0 {
		goto d2
	}
	if aL == 3 {
		goto n
	}
	hi = 4
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(ma)+uint32(_consts[100]))))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb+hh<<(uint(hi)%32))+uint32(_consts[101]))))
	if mc == 0 {
		eL = hi
		goto B
	}
n:
	eL = 0
B:
	bZ = eL
	goto f
d0:
	bZ = 1
	goto f
d1:
	bZ = 2
	goto f
d2:
	bZ = 3
	goto f
dW:
	m.StepsLeft = b - 1
	Fn9721(m, 16950255, 16908125, 365, 16855909)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto dZ
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eM = c + 12
	mn = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 1
	mo = base.B2i32(uint32(eN) < uint32(b0))
	if uint32(eN) < uint32(b0) {
		goto d3
	}
	hm = eN
d4:
	hn = mn + hm
	*(*int32)(unsafe.Add(a, uint32(eM))) = hn
	mp = base.B2i32(aK == 2)
	if aK == 2 {
		goto d5
	}
	ho = br
d6:
	G = hn
	c4 = bq
	E = O
	eZ = mp
	aM = eM
	I = ho
	J = aK
	P = bs
	Q = mo
	K = bt
	L = bu
	goto bo
d3:
	hm = b0
	goto d4
d5:
	ho = 18100332
	goto d6
bm:
	hp = eP
	goto bn
bp:
	if I != 0 {
		dA = e
		ca = G
		cb = c4
		a9 = eZ
		ba = aM
		bb = P
		bc = Q
		bd = K
		goto k
	}
	c5 = c4 & 255
	hq = base.B2i32(c5 == e)
	if c5 == e {
		dA = e
		ca = G
		cb = c5
		a9 = hq
		ba = aM
		bb = P
		bc = Q
		bd = K
		goto k
	}
	c6 = c5 - 43
	bv = hq
	goto bq
br:
	switch c6 {
	case 0, 2:
	default:
		aS = e
		as = G
		at = c6
		au = bv
		av = aM
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c7 = base.B2i32(uint32(G) < uint32(mt))
	goto bs
bt:
	hr = mu
	goto bu
bv:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(g == 12) != 0 {
		goto d7
	}
d8:
	mx = m.G1
	if mx == 0 {
		goto d9
	}
	goto bw
d7:
	m.StepsLeft = b - 1
	Fn9517(m, c, d, E, 18100344)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		j = c
		k = e
		l = f
		n = G
		o = c7
		p = E
		q = bv
		r = d
		s = aM
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 12
		goto a
	}
	goto d8
d9:
	az = 0
	goto b
bx:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	c8 = base.B2i32(uint32((mz-48)&255) < 10)
	goto by
bz:
	if c8 != 0 {
		hz = G
		hA = c8
		e2 = bv
		e3 = aM
		goto bJ
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	mB = base.B2i32(0 <= hs)
	if 0 <= hs {
		aS = e
		as = G
		at = mB
		au = bv
		av = aM
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ht = c + 40
	mD = *(*int32)(unsafe.Add(a, uint32(ht)))
	b1 = ht
	c9 = mD
	da = mC - G
	goto bA
bB:
	m.StepsLeft = b - 1
	mF = Fn9205(m, c9, G, da)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		j = c
		k = e
		l = f
		n = G
		o = b1
		p = E
		q = c9
		r = d
		s = da
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 13
		goto a
	}
	ao = mF
	goto bC
bD:
	hu = base.B2i32(ao == 0)
	if ao == 0 {
		aS = e
		as = G
		at = b1
		au = hu
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b1)))
	db = mI
	b2 = hu
	goto bE
bF:
	m.StepsLeft = b - 1
	mK = Fn9204(m, db, G, ao)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		j = c
		k = e
		l = f
		n = G
		o = db
		p = E
		q = b2
		r = d
		s = ao
		t = I
		u = J
		v = P
		w = Q
		x = h
		y = i
		z = K
		A = L
		B = 14
		goto a
	}
	af = mK
	goto bG
bH:
	mN = base.B2i32(af < 0)
	if af < 0 {
		aS = e
		as = af
		at = mN
		au = b2
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO+472)))
	if uint32(af) <= 130047 {
		goto ea
	}
	e1 = 0
eb:
	hx = base.B2i32(e1 == 0)
	if e1 == 0 {
		aS = e
		as = af
		at = hx
		au = b2
		av = ao
		aw = P
		ax = Q
		ay = K
		goto c
	}
	hy = hx
	goto bI
ea:
	e0 = 3
	hv = 8
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(hv)%32)))+uint32(_consts[97]))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(e0)%32))&31|mQ<<5)+uint32(_consts[98]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(af&7|mR<<(uint(e0)%32))+uint32(_consts[99]))))
	e1 = base.B2i32(uint32(int32(uint32(hw&240)>>4)) <= uint32(mP)) & int32(uint32(hw&hv)>>(uint(e0)%32))
	goto eb
bK:
	e4 = c + 12
	dc = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = c + 16
	hB = *(*int32)(unsafe.Add(a, uint32(e5)))
	hC = base.B2i32(uint32(hB) <= uint32(dc))
	if uint32(hB) <= uint32(dc) {
		aS = e
		as = dc
		at = hC
		au = e2
		av = e3
		aw = e5
		ax = e4
		ay = K
		goto c
	}
	hD = dc
	hE = hC
	hF = 0
	ag = e5
	ah = e4
	ai = c + 40
	goto bL
bN:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	b3 = mV
	dd = base.B2i32(base.B2i32(uint32((mU-48)&255) < 10) == 0)
	goto bO
bP:
	if dd == 0 {
		goto ec
	}
	mX = base.B2i32(0 <= base.I32_extend8_s(b3))
	if 0 <= base.I32_extend8_s(b3) {
		ar = ap
		b7 = R
		b8 = mX
		aQ = dd
		aR = V
		goto h
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ag)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	de = mZ
	df = mY - R
	goto bQ
ec:
	hM = R
	b4 = b3
	dh = 1
	goto bZ
bR:
	m.StepsLeft = b - 1
	m1 = Fn9205(m, de, R, df)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		j = c
		k = ap
		l = f
		n = R
		o = de
		p = E
		q = df
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 15
		goto a
	}
	aq = m1
	goto bS
bT:
	m4 = base.B2i32(aq == 0)
	if aq == 0 {
		ar = ap
		b7 = R
		b8 = m4
		aQ = aq
		aR = V
		goto h
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	dg = m5
	goto bU
bV:
	m.StepsLeft = b - 1
	m7 = Fn9204(m, dg, R, aq)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		j = c
		k = ap
		l = f
		n = R
		o = dg
		p = E
		q = aq
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 16
		goto a
	}
	aj = m7
	goto bW
bX:
	na = base.B2i32(aj < 0)
	if aj < 0 {
		ar = ap
		b7 = na
		b8 = aj
		aQ = aq
		aR = V
		goto h
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb+472)))
	if uint32(aj) <= 130047 {
		goto ed
	}
	e7 = 0
ee:
	hK = base.B2i32(e7 == 0)
	if e7 == 0 {
		ar = ap
		b7 = hK
		b8 = aj
		aQ = aq
		aR = V
		goto h
	}
	hL = hK
	goto bY
ed:
	e6 = 3
	hI = 8
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(hI)%32)))+uint32(_consts[97]))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(e6)%32))&31|nd<<5)+uint32(_consts[98]))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj&7|ne<<(uint(e6)%32))+uint32(_consts[99]))))
	e7 = base.B2i32(uint32(int32(uint32(hJ&240)>>4)) <= uint32(nc)) & int32(uint32(hJ&hI)>>(uint(e6)%32))
	goto ee
b0:
	ng = base.I32_div_u_s(-2147483601-b4, int32(10))
	di = base.B2i32(uint32(V) <= uint32(ng))
	goto b1
b2:
	if di != 0 {
		fi = ap
		goto b7
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dj = ni
	goto b3
b4:
	b5 = 0
	nk = m.G1
	if nk == 2 {
		goto ef
	}
	a7 = c
	e8 = d
	e9 = dj
	dk = 16830457
	dl = 14
	hN = b5
	hO = b5
	hP = b5
eg:
	nx = m.G1
	if nx == 2 {
		goto eh
	}
	fa = b5
ei:
	nE = m.G1
	if nE == 0 {
		goto ej
	}
	bw = e8
	dm = e9
	fb = hN
	hT = b5
	aO = hO
	fc = hP
ek:
	nI = m.G1
	if nI == 0 {
		goto el
	}
	dn = a7
	do = dm
	dp = dk
em:
	nJ = m.G1
	hV = 0
	if base.B2i32(nJ == hV)|base.B2i32(fa == hV) != 0 {
		goto en
	}
eo:
	nL = m.G1
	if nL == 0 {
		goto C
	}
	fd = dn
	fe = do
	ff = dp
ep:
	nM = m.G1
	if nM == 0 {
		goto eq
	}
	fg = fd
	fh = fe
er:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(fa == 1) != 0 {
		goto es
	}
C:
	nR = m.G1
	if nR == 0 {
		goto et
	}
D:
	n1 = m.G1
	if n1 == 1 {
		j = c
		k = dj
		l = f
		n = di
		o = b4
		p = E
		q = dh
		r = d
		s = V
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 17
		goto a
	}
	goto b5
ef:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 32
	no = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(aN)))
	nq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	nu = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	nv = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	nw = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	a7 = np
	e8 = nq
	e9 = nr
	dk = ns
	dl = nt
	hN = nw
	hO = nu
	hP = nv
	goto eg
E:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = h0
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = hZ
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aP)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = fc
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = fb
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 32
	goto D
eh:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	fa = nD
	goto ei
ej:
	nF = m.G0
	hQ = nF - 16
	m.G0 = hQ
	m.StepsLeft = b - 1
	nG = Fn9515(m, a7, e8, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nH = Fn9515(m, a7, e9, 0)
	a = m.M
	b = m.StepsLeft
	hR = a7 + 62
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	bw = nG
	dm = nH
	fb = hS
	hT = base.B2i32(hS != 8)
	aO = hQ
	fc = hR
	goto ek
el:
	if hT != 0 {
		fd = a7
		fe = dm
		ff = dk
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dk
	hU = *(*int32)(unsafe.Add(a, uint32(a7)))
	p4 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(aO))) = p4
	dn = hU + 276
	do = dm - bw
	dp = hU + 4
	goto em
en:
	m.StepsLeft = b - 1
	Fn9199(m, dp, dn, bw, do, 253, aO)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		hX = dn
		hY = do
		hZ = dp
		h0 = 0
		goto E
	}
	goto eo
eq:
	nN = fb + 1
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(fd+4)))
	fg = nO
	fh = fe - bw
	goto er
es:
	m.StepsLeft = b - 1
	Fn9516(m, fg, bw, fh, ff, dl)
	a = m.M
	b = m.StepsLeft
	hW = 1
	nQ = m.G1
	if nQ == hW {
		hX = fg
		hY = fh
		hZ = ff
		h0 = hW
		goto E
	}
	goto C
et:
	m.G0 = aO + 16
	goto D
b6:
	az = 0
	goto b
b8:
	n4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b6 = dh + n4
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6
	fj = V * 10
	h1 = fj + b4 - 48
	h2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	h3 = base.B2i32(uint32(b6) < uint32(h2))
	if uint32(b6) < uint32(h2) {
		ap = fi
		R = b6
		hG = h3
		hH = fj
		V = h1
		goto bM
	}
	h4 = b6
	h5 = h3
	h6 = fj
	h7 = h1
	goto b9
ca:
	dq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h9 = base.B2i32(uint32(h8) <= uint32(dq))
	if uint32(h8) <= uint32(dq) {
		aS = ar
		as = dq
		at = h9
		au = aQ
		av = aR
		aw = ag
		ax = ah
		ay = ai
		goto c
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	bx = n6
	dr = h9
	goto cb
cc:
	ds = 0
	n8 = m.G1
	if n8 == 2 {
		goto eu
	}
	a8 = c
	ia = ds
	ib = ds
	ic = ds
ev:
	oh = m.G1
	if oh == 2 {
		goto ew
	}
	fk = ds
ex:
	oo = m.G1
	if oo == 0 {
		goto ey
	}
	b9 = ia
	du = ib
	dv = ic
ez:
	or = m.G1
	if or == 0 {
		goto eA
	}
	dw = du
eB:
	ot = m.G1
	ie = 0
	if base.B2i32(ot == ie)|base.B2i32(fk == ie) != 0 {
		goto eC
	}
	fl = b9
eD:
	ow = m.G1
	if ow == 0 {
		fm = fl
		goto eE
	}
	dx = fl
	ig = dw
eF:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(fk == 1) != 0 {
		goto eG
	}
	ii = dx
eH:
	fm = ii
eE:
	oA = m.G1
	if oA == 0 {
		goto eI
	}
F:
	oL = m.G1
	if oL == 1 {
		j = c
		k = ar
		l = f
		n = bx
		o = dr
		p = E
		q = aQ
		r = d
		s = aR
		t = I
		u = J
		v = ag
		w = ah
		x = h
		y = i
		z = ai
		A = L
		B = 18
		goto a
	}
	goto cd
eu:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 16
	oc = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(oc)))
	od = *(*int32)(unsafe.Add(a, uint32(dt)))
	oe = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	of = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	og = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	a8 = od
	ia = og
	ib = oe
	ic = of
	goto ev
G:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = io
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a8
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = dv
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 16
	goto F
ew:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	fk = on
	goto ex
ey:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(a8+61))))
	oq = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	id = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	b9 = id
	du = base.B2i32(op != 1)
	dv = oq - id
	goto ez
eA:
	if du != 0 {
		dx = b9
		ig = du
		goto eF
	}
	os = *(*int32)(unsafe.Add(a, uint32(a8+40)))
	dw = os
	goto eB
eC:
	m.StepsLeft = b - 1
	ou = Fn9205(m, dw, b9, dv)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		im = b9
		in = dw
		io = 0
		goto G
	}
	fl = ou
	goto eD
eG:
	m.StepsLeft = b - 1
	oy = Fn9202(m, dx, dv)
	a = m.M
	b = m.StepsLeft
	ih = 1
	oz = m.G1
	if oz == ih {
		im = dx
		in = ig
		io = ih
		goto G
	}
	ii = oy
	goto eH
eI:
	ij = a8 + 12
	oB = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = 1
	if uint32(fm) <= uint32(ik) {
		goto eJ
	}
	il = fm
eK:
	*(*int32)(unsafe.Add(a, uint32(ij))) = oB + il
	goto F
eJ:
	il = ik
	goto eK
ce:
	ip = base.B2i32(ar == bx)
	if ar == bx {
		dA = ip
		ca = bx
		cb = dr
		a9 = aQ
		ba = aR
		bb = ag
		bc = ah
		bd = ai
		goto k
	}
	iq = ip
	goto cf
cg:
	oO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dz = oO
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn9517(m, c, d, dz, 18100332)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		j = c
		k = dz
		l = f
		n = as
		o = at
		p = E
		q = au
		r = d
		s = av
		t = I
		u = J
		v = aw
		w = ax
		x = h
		y = i
		z = ay
		A = L
		B = 19
		goto a
	}
	goto cj
ck:
	az = 0
	goto b
cl:
	dB = dA
	goto cm
cn:
	ir = oS
	goto co
cp:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(g == 20) != 0 {
		goto eL
	}
eM:
	oW = m.G1
	if oW == 0 {
		goto eN
	}
	goto cq
eL:
	m.StepsLeft = b - 1
	Fn9517(m, c, d, E, I)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		j = c
		k = dB
		l = f
		n = ca
		o = cb
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 20
		goto a
	}
	goto eM
eN:
	az = 0
	goto b
cr:
	is = 1
	fn = 0
	cc = is
	cd = base.B2i32(J != is)
	goto cs
ct:
	if cd != 0 {
		dL = fn
		goto r
	}
	dC = ab + 8
	goto cu
cv:
	m.StepsLeft = b - 1
	o0 = Fn9538(m, c, h, E, dC)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		j = c
		k = dC
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 21
		goto a
	}
	dD = o0
	goto cw
cx:
	it = o2
	goto cy
cz:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(g == 22) != 0 {
		goto eO
	}
eP:
	pM = m.G1
	if pM == 0 {
		goto eQ
	}
	goto cA
eO:
	ce = 0
	o4 = m.G1
	if o4 == 2 {
		goto eR
	}
	be = c
	fo = d
	fp = E
	dE = 16830457
	dF = 14
	iu = ce
	iv = ce
	iw = ce
eS:
	ph = m.G1
	if ph == 2 {
		goto eT
	}
	fq = ce
eU:
	po = m.G1
	if po == 0 {
		goto eV
	}
	by = fo
	dG = fp
	fr = iu
	iA = ce
	aU = iv
	fs = iw
eW:
	ps = m.G1
	if ps == 0 {
		goto eX
	}
	dH = be
	dI = dG
	dJ = dE
eY:
	pt = m.G1
	iC = 0
	if base.B2i32(pt == iC)|base.B2i32(fq == iC) != 0 {
		goto eZ
	}
e0:
	pv = m.G1
	if pv == 0 {
		goto H
	}
	ft = dH
	fu = dI
	fv = dJ
e1:
	pw = m.G1
	if pw == 0 {
		goto e2
	}
	fw = ft
	fx = fu
e3:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(fq == 1) != 0 {
		goto e4
	}
H:
	pB = m.G1
	if pB == 0 {
		goto e5
	}
I:
	pL = m.G1
	if pL == 1 {
		j = c
		k = dD
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 22
		goto a
	}
	goto eP
eR:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 32
	o8 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	pa = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	pc = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	pf = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	pg = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	be = o9
	fo = pa
	fp = pb
	dE = pc
	dF = pd
	iu = pg
	iv = pe
	iw = pf
	goto eS
J:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = iH
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = iE
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = dF
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = fs
	*(*int32)(unsafe.Add(a, uint32(aV)+28)) = fr
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 32
	goto I
eT:
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk - 4
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	fq = pn
	goto eU
eV:
	pp = m.G0
	ix = pp - 16
	m.G0 = ix
	m.StepsLeft = b - 1
	pq = Fn9515(m, be, fo, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pr = Fn9515(m, be, fp, 0)
	a = m.M
	b = m.StepsLeft
	iy = be + 62
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	by = pq
	dG = pr
	fr = iz
	iA = base.B2i32(iz != 8)
	aU = ix
	fs = iy
	goto eW
eX:
	if iA != 0 {
		ft = be
		fu = dG
		fv = dE
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dE
	iB = *(*int32)(unsafe.Add(a, uint32(be)))
	p5 = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(aU))) = p5
	dH = iB + 276
	dI = dG - by
	dJ = iB + 4
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn9199(m, dJ, dH, by, dI, 253, aU)
	a = m.M
	b = m.StepsLeft
	pu = m.G1
	if pu == 1 {
		iE = dH
		iF = dI
		iG = dJ
		iH = 0
		goto J
	}
	goto e0
e2:
	px = fr + 1
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(px)
	py = *(*int32)(unsafe.Add(a, uint32(ft+4)))
	fw = py
	fx = fu - by
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn9516(m, fw, by, fx, fv, dF)
	a = m.M
	b = m.StepsLeft
	iD = 1
	pA = m.G1
	if pA == iD {
		iE = fw
		iF = fx
		iG = fv
		iH = iD
		goto J
	}
	goto H
e5:
	m.G0 = aU + 16
	goto I
eQ:
	az = 0
	goto b
cB:
	iI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if iI != 0 {
		dL = iI
		goto r
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dK = pO
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn9517(m, c, d, dK, 18100332)
	a = m.M
	b = m.StepsLeft
	pQ = m.G1
	if pQ == 1 {
		j = c
		k = dK
		l = f
		n = cc
		o = cd
		p = E
		q = a9
		r = d
		s = ba
		t = I
		u = J
		v = bb
		w = bc
		x = h
		y = i
		z = bd
		A = L
		B = 23
		goto a
	}
	goto cE
cF:
	az = 0
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = E
	if i != 0 {
		goto e6
	}
	iJ = dL
e7:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = iJ
	goto cH
e6:
	iJ = 0 - dL
	goto e7
cI:
	m.G0 = ab + 16
	m.StepsLeft = b
	return az
}
