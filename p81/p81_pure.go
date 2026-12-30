package p81

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p71"
	"math"
	"unsafe"
)

func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d3, d4, d5, d6, d7, z, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, c, Y, g, cE, cF, cG, bq, aI, br, bs, aJ, ej, ek, el int32
	var em, en, eo, ep, h, eq, er, cH, cI, aK, aL, e, es, bt, et, Z int32
	var bu, eu, bv, aa, ev, bw, bx, ew, by, ab, K, H, x, I, d, f int32
	var E, cJ, ex, ey, cK, cL, ez, eA, eB, eC, eD, bz, eE, eF, w, cM int32
	var eG, eH, eI, eJ, eK, eL, eM, ac, eN, bA, eO, eP, cN, cO, bB, eQ int32
	var cP, eR, eS, cQ, eT, eU, ad, eV, eW, cR, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, cS, e6, e7, cT, e8, ap, aq, e9, fa, fb, fc, fd, fe int32
	var bC, ff, fg, fh, fi, fj, cU, cV, cW, cX, bD, bE, fk, ar, fl, fm int32
	var fn, fo, fp, as, fq, fr, fs, ft, fu, at, ae, cY, cZ, bF, fv, fw int32
	var fx, fy, fz, fA, fB, aM, fC, fD, c0, fE, fF, bG, P, fG, aN, fH int32
	var c1, fI, fJ, aO, fK, fL, aP, fM, fN, c2, fO, bH, fP, fQ, fR, bI int32
	var bJ, bK, fS, c3, fT, fU, fV, bL, bM, bN, bO, bP, fW, fX, fY, fZ int32
	var f0, f1, au, f2, f3, f4, c4, f5, f6, aQ, f7, f8, aR, f9, ga, gb int32
	var aS, gc, gd, aT, ge, gf, gg, af, c5, gh, aU, gi, gj, gk, gl, c6 int32
	var S, gm, c7, bQ, A, gn, gp, c8, c9, T, da, db, dc, dd, gq, aV int32
	var ag, gr, de, gs, gt, aW, gu, df, ah, ai, gv, bR, dg, av, aw, Q int32
	var ax, R, gw, gx, aX, ay, aY, aZ, gy, gz, gA, a0, gB, dh, di, dj int32
	var az, dk, i, dl, L, gC, a1, aj, ak, N, gD, gE, gF, a2, gG, gH int32
	var gI, gJ, B, al, gK, bS, gL, gM, gN, gO, gP, aA, gQ, gR, gS, gT int32
	var gU, bT, bU, a3, dm, dn, gV, gW, gX, gY, gZ, g0, g1, do, g2, g3 int32
	var bV, dp, g4, g5, g6, bW, bX, g7, dq, g8, g9, dr, ha, hb, hc, hd int32
	var he, hf, hg, aB, hh, hi, hj, ds, hk, C, hl, dt, hm, hn, bY, ho int32
	var hp, hq, U, aC, am, O, hr, hs, ht, hu, bZ, hv, hw, du, b0, dv int32
	var dw, V, dx, dy, dz, dA, dB, dC, hx, a4, a5, hy, dD, hz, hA, a6 int32
	var hB, dE, aD, aE, hC, hD, hE, dF, a7, a8, aF, hF, aG, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, hG, dG, hH, hI, hJ, hK, hL, b1, hM, hN int32
	var hO, bi, b2, b3, hP, hQ, hR, hS, hT, hU, hV, b4, hW, dH, hX, hY int32
	var b5, hZ, dI, h0, h1, dJ, dK, h2, h3, h4, h5, h6, h7, b6, h8, h9 int32
	var ia, ib, ic, dL, dM, b7, b8, b9, ca, cb, cc, cd, ce, id, ie, bj int32
	var bk, ig, ih, ii, dN, cf, cg, ch, ci, cj, ck, cl, cm, cn, ij, ik int32
	var bl, il, im, in, dO, dP, co, cp, cq, cr, cs, ct, cu, cv, io, ip int32
	var bm, bn, iq, ir, is, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, it int32
	var iu, cw, iv, iw, ix, j, k, l, n, o, p, q, r, s, t, u int32
	var iy, iz, iA, iB, iC, iD, D, iE, iF, iG int32
	var iH, bo, an, iI, W, iJ, iK, cx, cy, iL, cz, cA, d0, iM, aH, ao float64
	var F, d1, y, iN, X, J, bp, cB, cC, cD, d2, v float64
	_ = fT
	G = 0
	d3 = m.G1
	if d3 == 2 {
		goto t
	}
	c = l0
	Y = l1
	g = l2
	cE = G
	cF = G
	cG = G
	bq = G
	bo = float64(0)
	aI = G
	br = G
	bs = G
	aJ = G
u:
	ej = m.G1
	if ej == 2 {
		goto v
	}
	h = G
w:
	eq = m.G1
	if eq == 0 {
		goto x
	}
	aK = cE
	aL = cF
	e = cG
y:
	es = m.G1
	if es == 0 {
		goto z
	}
	ab = Y
	K = aK
	H = aL
	x = bq
	an = bo
	I = aI
	d = br
	f = bs
	E = aJ
	cJ = G
A:
	ex = m.G1
	if ex == 0 {
		goto B
	}
C:
	ey = m.G1
	cK = 0
	if base.B2i32(ey == cK)|base.B2i32(h == cK) != 0 {
		goto D
	}
	F = an
E:
	fj = m.G1
	if fj == 0 {
		goto F
	}
	bE = ab
G:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	f6 = m.G1
	if f6 != 0 {
		goto J
	}
	d1 = float64(2.299161e+06)
K:
	aQ = bE
	y = d1
g:
	f7 = m.G1
	if f7 == 0 {
		goto L
	}
	aR = aQ
M:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	aS = aR
O:
	gc = m.G1
	if gc == 0 {
		goto P
	}
	aT = aS
Q:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	af = K
S:
	c5 = 1
	gh = m.G1
	if gh != 0 {
		goto T
	}
	aU = base.B2i32(af&c5 == 0)
U:
	gi = m.G1
	if aU|gi == 0 {
		S = af >> (uint(c5) % 32)
		goto V
	}
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
	c6 = I
X:
	S = c6
V:
	gm = m.G1
	if gm == 0 {
		goto Y
	}
	bQ = aU
	A = af
Z:
	gn = m.G1
	if gn == 0 {
		goto aa
	}
	aV = bQ
	ag = H
ab:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	aW = aV
ad:
	gu = m.G1
	if gu == 0 {
		goto ae
	}
	ah = aW
	ai = ag
d:
	gv = m.G1
	if gv == 0 {
		goto af
	}
	dg = c
ag:
	av = dg
	aw = ah
	Q = A
	ax = ai
	X = y
	R = S
e:
	gw = m.G1
	if gw == 0 {
		goto ah
	}
	aX = av
	ay = aw
	aY = ax
	aZ = E
ai:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 6) != 0 {
		goto aj
	}
	a0 = aX
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	di = a0
am:
	dj = di
	az = ay
	dk = Q
	i = aY
	J = X
	dl = R
	L = aZ
an:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
	a1 = dj
	aj = dk
	ak = x
	N = dl
ap:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
	a2 = a1
ar:
	gG = m.G1
	if gG == 0 {
		goto as
	}
	B = a2
	al = az
at:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
	C = ak
av:
	hl = m.G1
	if hl == 0 {
		goto aw
	}
	aC = B
	am = g
	O = aj
ax:
	hr = m.G1
	if hr == 0 {
		goto ay
	}
az:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(h == 9) != 0 {
		goto aA
	}
h:
	hu = m.G1
	if hu == 0 {
		goto aB
	}
	bZ = aC
aC:
	hv = m.G1
	if hv == 0 {
		goto aD
	}
	a4 = bZ
	a5 = al
aE:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 10) != 0 {
		goto aF
	}
	a6 = a4
aG:
	hB = m.G1
	if a6 != 0 {
		goto aH
	}
	dE = 1
aI:
	if dE == 0 {
		a7 = a6
		a8 = a5
		aF = C
		goto i
	}
	aD = a6
	aE = a5
j:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
	dF = C
aK:
	a7 = aD
	a8 = aE
	aF = dF
i:
	hF = m.G1
	if hF == 0 {
		goto aL
	}
	aG = a7
	a9 = a8
	ba = am
	bb = O
	bc = i
	bd = aF
	bp = J
	be = N
	bf = d
	bg = f
	bh = L
l:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
aN:
	ic = m.G1
	if ic == 0 {
		goto aO
	}
	dL = aG
	dM = a9
	b7 = ba
	b8 = bb
	b9 = bc
	ca = bd
	cB = bp
	cb = be
	cc = bf
	cd = bg
	ce = bh
aP:
	id = m.G1
	if id == 0 {
		goto aQ
	}
	bj = dL
	bk = dM
aR:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
aT:
	ii = m.G1
	if ii == 0 {
		goto aU
	}
	dN = bj
	cf = bk
	cg = b7
	ch = b8
	ci = b9
	cj = ca
	cC = cB
	ck = cb
	cl = cc
	cm = cd
	cn = ce
aV:
	ij = m.G1
	if ij == 0 {
		goto aW
	}
	bl = dN
aX:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(h == 14) != 0 {
		goto aY
	}
aZ:
	in = m.G1
	if in == 0 {
		goto a0
	}
	dO = bl
	dP = cf
	co = cg
	cp = ch
	cq = ci
	cr = cj
	cD = cC
	cs = ck
	ct = cl
	cu = cm
	cv = cn
a1:
	io = m.G1
	if io == 0 {
		goto a2
	}
	bm = dO
	bn = dP
a3:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 15) != 0 {
		goto a4
	}
a5:
	is = m.G1
	if is == 0 {
		goto a6
	}
	dQ = bm
	dR = bn
	dS = co
	dT = cp
	dU = cq
	dV = cr
	d2 = cD
	dW = cs
	dX = ct
	dY = cu
	dZ = cv
a7:
	it = m.G1
	if it == 0 {
		goto a8
	}
	cw = dQ
a9:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(h == 16) != 0 {
		goto ba
	}
bb:
	ix = m.G1
	if ix == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 52
	d7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(z)+24))
	iH = *(*float64)(unsafe.Add(a, uint32(z)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+36))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+40))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+48))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = d8
	Y = ei
	g = d9
	cE = ea
	cF = eb
	cG = ec
	bq = ed
	bo = iH
	aI = ee
	br = ef
	bs = eg
	aJ = eh
	goto u
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = u
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = p
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 52
	m.StepsLeft = b
	return 0
v:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	h = ep
	goto w
x:
	er = m.G0
	cH = er - 80
	m.G0 = cH
	cI = 0
	aK = cI
	aL = base.B2i32(c < cI)
	e = cH
	goto y
z:
	if aL != 0 {
		aG = c
		a9 = Y
		ba = g
		bb = aK
		bc = aL
		bd = bq
		bp = bo
		be = aI
		bf = br
		bg = bs
		bh = aJ
		goto l
	}
	bt = 2
	if c != 0 {
		goto bd
	}
	Z = aK
	bu = bt
be:
	if uint32(c) <= uint32(Z) {
		bv = bt
		aa = Z
		goto bf
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Z<<2+Y)))
	bv = eu
	aa = Z + 1
bf:
	if uint32(c) <= uint32(aa) {
		goto bg
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aa<<2+Y)))
	bw = ev
	bx = aa + 1
bh:
	ew = base.B2i32(bx != c)
	if bx != c {
		aG = c
		a9 = ew
		ba = g
		bb = Z
		bc = aa
		bd = bu
		bp = bo
		be = aI
		bf = bv
		bg = bw
		bh = aJ
		goto l
	}
	by = 1
	ab = -9423
	K = c
	H = by
	x = bu
	an = float64(2.299161e+06)
	I = c
	d = bv
	f = bw
	E = by
	cJ = c - by
	goto A
bd:
	et = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 1
	bu = et
	goto be
bg:
	bw = bt
	bx = aa
	goto bh
B:
	switch cJ {
	case 0:
		av = c
		aw = ab
		Q = K
		ax = H
		X = an
		R = I
		goto e
	case 1:
		aQ = ab
		y = an
		goto g
	case 2:
	default:
		dj = c
		az = ab
		dk = K
		i = H
		J = an
		dl = I
		L = E
		goto an
	}
	goto C
D:
	cL = 0
	ez = m.G1
	if ez == 2 {
		goto bi
	}
	w = f
	cM = cL
	W = float64(0)
bj:
	eG = m.G1
	if eG == 2 {
		goto bk
	}
	ac = cL
bl:
	eN = m.G1
	if eN != 0 {
		goto bm
	}
	bA = base.B2i32(w == 0)
bn:
	eO = m.G1
	if eO == 0 {
		goto bo
	}
	bB = bA
bp:
	eQ = m.G1
	cP = 0
	if base.B2i32(eQ == cP)|base.B2i32(ac == cP) != 0 {
		goto bq
	}
br:
	eS = m.G1
	if eS == 0 {
		goto bs
	}
	cQ = bB
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	ad = cQ
bv:
	eV = m.G1
	if eV == 0 {
		goto bw
	}
bx:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(ac == 1) != 0 {
		goto by
	}
	cx = W
bz:
	eY = m.G1
	if eY == 0 {
		goto bA
	}
	cy = cx
bB:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(ac == 2) != 0 {
		goto bC
	}
	cz = cy
bD:
	e1 = m.G1
	if e1 == 0 {
		goto bE
	}
	cA = cz
bF:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ac == 3) != 0 {
		goto bG
	}
bH:
	e4 = m.G1
	if e4 == 0 {
		goto bI
	}
	d0 = cA
bJ:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ac == 4) != 0 {
		goto bK
	}
	cT = w
bL:
	e8 = m.G1
	if e8 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fi = m.G1
	if fi == 1 {
		j = c
		k = ab
		l = g
		n = K
		o = H
		p = x
		v = an
		q = I
		r = d
		s = f
		t = E
		u = 0
		goto a
	}
	F = ao
	goto E
bi:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bz)))
	iI = *(*float64)(unsafe.Add(a, uint32(bz)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	w = eE
	cM = eF
	W = iI
	goto bj
c:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = aq
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = w
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ap
	*(*float64)(unsafe.Add(a, uint32(bC)+8)) = aH
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	ao = float64(0)
	goto b
bk:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ac = eM
	goto bl
bm:
	bA = cM
	goto bn
bo:
	if bA == 0 {
		goto bN
	}
bO:
	cN = 0
	cO = base.B2i32(w&1 == cN)
	if cO == cN {
		goto bP
	}
	bB = cO
	goto bp
bN:
	eP = base.B2i32(w&3 == 0)
	if w&3 == 0 {
		cQ = eP
		goto bt
	}
	goto bO
bP:
	ao = base.F64_convert_i32_s(w >> 1)
	goto b
bq:
	m.StepsLeft = b - 1
	Fn5041(m, w, 16799056)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ap = bB
		aH = W
		aq = 0
		goto c
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = eU&31 - 4
	goto bv
bw:
	switch ad {
	case 0:
		goto bQ
	case 1:
		cA = W
		goto bF
	default:
		d0 = W
		goto bJ
	case 6:
	case 11:
		cy = W
		goto bB
	}
	goto bx
bQ:
	iJ = *(*float64)(unsafe.Add(a, uint32(w+12)))
	ao = iJ
	goto b
by:
	m.StepsLeft = b - 1
	iK = Fn4176(m, w)
	a = m.M
	b = m.StepsLeft
	cR = 1
	eX = m.G1
	if eX == cR {
		ap = ad
		aH = W
		aq = cR
		goto c
	}
	cx = iK
	goto bz
bA:
	ao = cx
	goto b
bC:
	m.StepsLeft = b - 1
	iL = Fn7584(m, w)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		ap = ad
		aH = cy
		aq = 2
		goto c
	}
	cz = iL
	goto bD
bE:
	ao = cz
	goto b
bG:
	m.StepsLeft = b - 1
	Fn5041(m, w, 16799056)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		ap = ad
		aH = cA
		aq = 3
		goto c
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cS = 4
	m.StepsLeft = b - 1
	e6 = Fn7561(m, w, cS, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		ap = ad
		aH = d0
		aq = cS
		goto c
	}
	cT = e6
	goto bL
bM:
	iM = *(*float64)(unsafe.Add(a, uint32(cT+12)))
	ao = iM
	goto b
F:
	cU = base.F64_ne(F, F)
	if cU != 0 {
		bD = cU
		goto m
	}
	cV = base.F64_eq(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		aQ = cV
		y = F
		goto g
	}
	cW = base.F64_lt(F, float64(2.298874e+06))
	if cW != 0 {
		bD = cW
		goto m
	}
	cX = base.B2i32(base.F64_gt(F, float64(2.426355e+06)) == 0)
	if base.F64_gt(F, float64(2.426355e+06)) == 0 {
		aQ = cX
		y = F
		goto g
	}
	bD = cX
m:
	bE = bD
	goto G
H:
	ar = 0
	fl = m.G1
	if fl == 2 {
		goto bR
	}
	at = 16900131
	ae = ar
	cY = ar
	cZ = ar
	bF = ar
bS:
	fv = m.G1
	if fv == 2 {
		goto bT
	}
	aM = ar
bU:
	fC = m.G1
	if fC == 0 {
		goto bV
	}
	bG = cY
	P = cZ
bW:
	fG = m.G1
	if fG == 0 {
		goto bX
	}
	aN = bG
bY:
	fH = m.G1
	c1 = 0
	if base.B2i32(fH == c1)|base.B2i32(aM == c1) != 0 {
		goto bZ
	}
	aO = aN
b0:
	fK = m.G1
	if fK == 0 {
		goto b1
	}
	aP = bF
b2:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aM == 1) != 0 {
		goto b3
	}
	bH = ae
b4:
	fP = m.G1
	if fP == 0 {
		goto b5
	}
	bI = at
	bJ = bH
	bK = aO
b6:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aM == 2) != 0 {
		goto b7
	}
n:
	fV = m.G1
	if fV == 0 {
		goto b8
	}
o:
	c4 = 1
	f5 = m.G1
	if f5 == c4 {
		j = c
		k = bE
		l = g
		n = K
		o = H
		p = x
		v = F
		q = I
		r = d
		s = f
		t = E
		u = c4
		goto a
	}
	goto I
bR:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 20
	fp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	fr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(as)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = fq
	ae = fu
	cY = fr
	cZ = fs
	bF = ft
	goto bS
k:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bP
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bO
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	goto o
bT:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aM = fB
	goto bU
bV:
	fD = m.G0
	c0 = fD - 16
	m.G0 = c0
	m.StepsLeft = b - 1
	fE = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bG = base.B2i32(fF&-3 == 0)
	P = c0
	goto bW
bX:
	if bG != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
	aN = P + 8
	goto bY
bZ:
	m.StepsLeft = b - 1
	fI = Fn11036(m, aN)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bL = at
		bM = ae
		bN = aN
		bO = bF
		bP = 0
		goto k
	}
	aO = fI
	goto b0
b1:
	fL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aP = fL
	goto b2
b3:
	m.StepsLeft = b - 1
	fN = Fn4987(m, 0, aO, aP, at, ae)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	fO = m.G1
	if fO == c2 {
		bL = at
		bM = ae
		bN = aO
		bO = aP
		bP = c2
		goto k
	}
	bH = fN
	goto b4
b5:
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bH
	fR = *(*int32)(unsafe.Add(a, _consts[2]))
	bI = fQ
	bJ = fR
	bK = P + 12
	goto b6
b7:
	c3 = 1
	m.StepsLeft = b - 1
	fT = Fn10891(m, bI, bJ, c3, bK)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == c3 {
		bL = bI
		bM = bJ
		bN = bK
		bO = aP
		bP = 2
		goto k
	}
	goto n
b8:
	m.G0 = P + 16
	goto o
J:
	d1 = F
	goto K
L:
	f8 = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = f8
	goto M
N:
	m.StepsLeft = b - 1
	ga = Fn7537(m, d, aR)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = c
		k = aR
		l = g
		n = K
		o = H
		p = x
		v = y
		q = I
		r = d
		s = f
		t = E
		u = 2
		goto a
	}
	aS = ga
	goto O
P:
	gd = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		dL = c
		dM = gd
		b7 = g
		b8 = K
		b9 = H
		ca = x
		cB = y
		cb = I
		cc = d
		cd = f
		ce = E
		goto aP
	}
	aT = e + 76
	goto Q
R:
	m.StepsLeft = b - 1
	gf = Fn456(m, d, aT)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		j = c
		k = aT
		l = g
		n = K
		o = H
		p = x
		v = y
		q = I
		r = d
		s = f
		t = E
		u = 3
		goto a
	}
	af = gf
	goto S
T:
	aU = aT
	goto U
W:
	m.StepsLeft = b - 1
	gk = Fn7346(m, af)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		j = c
		k = aU
		l = g
		n = af
		o = H
		p = x
		v = y
		q = I
		r = d
		s = f
		t = E
		u = 4
		goto a
	}
	c6 = gk
	goto X
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	bQ = base.B2i32(c7 == 0)
	A = c7
	goto Z
aa:
	if bQ != 0 {
		goto p
	}
	if A&3 != 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	T = gp & 31
b9:
	da = T - 10
	switch da {
	case 0:
		ah = da
		ai = T
		goto d
	default:
	case 5:
		goto ca
	case 11:
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	gq = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = gq
	ag = e + 48
	goto ab
ca:
	dc = *(*int32)(unsafe.Add(a, uint32(A+12)))
	dd = base.B2i32(dc != 1)
	if dc != 1 {
		ah = dd
		ai = T
		goto d
	}
	av = c
	aw = dd
	Q = 1
	ax = T
	X = y
	R = S
	goto e
cb:
	db = base.B2i32(2 <= uint32(A))
	if 2 <= uint32(A) {
		ah = db
		ai = T
		goto d
	}
	av = c
	aw = db
	Q = 1
	ax = T
	X = y
	R = S
	goto e
p:
	c8 = base.I32_rotl(A, int32(31))
	if int32(1)<<(uint(c8)%32)&43 != 0 {
		goto cd
	}
	c9 = 0
ce:
	if c9 != 0 {
		goto cc
	}
	T = A&1 | 20
	goto b9
cd:
	c9 = base.B2i32(uint32(c8) <= 5)
	goto ce
ac:
	de = 1
	m.StepsLeft = b - 1
	gs = Fn10772(m, A, aV, de, ag)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == de {
		j = c
		k = aV
		l = g
		n = A
		o = ag
		p = x
		v = y
		q = S
		r = d
		s = f
		t = E
		u = 5
		goto a
	}
	aW = gs
	goto ad
ae:
	df = base.B2i32(aW == 0)
	if aW == 0 {
		ah = df
		ai = ag
		goto d
	}
	av = c
	aw = df
	Q = 1
	ax = ag
	X = y
	R = S
	goto e
af:
	iN = *(*float64)(unsafe.Add(a, _consts[5]))
	bR = base.F64_lt(iN, base.F64_convert_i32_u(c))
	if bR != 0 {
		dN = bR
		cf = ah
		cg = g
		ch = A
		ci = ai
		cj = x
		cC = y
		ck = S
		cl = d
		cm = f
		cn = E
		goto aV
	}
	dg = bR
	goto ag
ah:
	gx = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = gx
	ay = x
	aY = Q
	aZ = R
	goto ai
aj:
	m.StepsLeft = b - 1
	gz = Fn7537(m, ay, aX)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		j = aX
		k = ay
		l = g
		n = Q
		o = aY
		p = x
		v = X
		q = R
		r = d
		s = f
		t = aZ
		u = 6
		goto a
	}
	a0 = gz
	goto ak
al:
	dh = base.B2i32(a0&-3 == 0)
	if a0&-3 == 0 {
		dO = dh
		dP = ay
		co = g
		cp = Q
		cq = aY
		cr = x
		cD = X
		cs = R
		ct = d
		cu = f
		cv = aZ
		goto a1
	}
	di = dh
	goto am
ao:
	a1 = e + 72
	aj = e + 68
	ak = e + 60
	N = e - -64
	goto ap
aq:
	m.StepsLeft = b - 1
	gE = Fn452(m, az, L, J, a1, aj, N, ak)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		j = a1
		k = az
		l = g
		n = aj
		o = i
		p = ak
		v = J
		q = N
		r = d
		s = f
		t = L
		u = 7
		goto a
	}
	a2 = gE
	goto ar
as:
	gH = base.B2i32(a2 == 0)
	if a2 == 0 {
		dQ = gH
		dR = az
		dS = g
		dT = aj
		dU = i
		dV = ak
		d2 = J
		dW = N
		dX = d
		dY = f
		dZ = L
		goto a7
	}
	gI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	B = gJ
	al = gI
	goto at
au:
	bS = 0
	gL = m.G1
	if gL == 2 {
		goto cf
	}
	bT = g
	bU = 36
	a3 = 17211364
	dm = bS
	dn = bS
cg:
	gV = m.G1
	if gV == 2 {
		goto ch
	}
	do = bS
ci:
	g2 = m.G1
	if g2 == 0 {
		goto cj
	}
	bW = dm
	bX = dn
ck:
	g7 = m.G1
	dq = 0
	if base.B2i32(g7 == dq)|base.B2i32(do == dq) != 0 {
		goto cl
	}
	dr = a3
cm:
	ha = m.G1
	if ha == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hk = m.G1
	if hk == 1 {
		j = B
		k = al
		l = g
		n = aj
		o = i
		p = ak
		v = J
		q = N
		r = d
		s = f
		t = L
		u = 8
		goto a
	}
	C = ds
	goto av
cf:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 20
	gP = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	gR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bT = gQ
	bU = gR
	a3 = gS
	dm = gU
	dn = gT
	goto cg
co:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = bW
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	ds = 0
	goto q
ch:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	do = g1
	goto ci
cj:
	g3 = m.G0
	bV = g3 - 16
	m.G0 = bV
	m.StepsLeft = b - 1
	dp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = dp
	g4 = *(*int32)(unsafe.Add(a, uint32(dp+28)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+12)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+328)))
	bW = g6
	bX = bV
	goto ck
cl:
	m.StepsLeft = b - 1
	g8 = Fn5553(m, bW, bT, bU, a3)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto co
	}
	dr = g8
	goto cm
cn:
	m.G0 = bX + 16
	ds = dr
	goto q
aw:
	dt = C + 20
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if hm&1 == 0 {
		goto cp
	}
	bY = dt
cq:
	if B == 0 {
		U = B
		goto f
	}
	if B&3 != 0 {
		U = B
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(B)))
	if ho&31 != 15 {
		U = B
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if hp != 3 {
		U = B
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = hq
f:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = U
	aC = U
	am = base.B2i32(U == 0)
	O = bY
	goto ax
cp:
	hn = *(*int32)(unsafe.Add(a, uint32(dt)))
	bY = hn
	goto cq
ay:
	if am != 0 {
		goto h
	}
	if aC&3 != 0 {
		goto h
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5546(m, C, aC)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = aC
		k = al
		l = am
		n = O
		o = i
		p = C
		v = J
		q = N
		r = d
		s = f
		t = L
		u = 9
		goto a
	}
	goto h
aB:
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*float32)(unsafe.Add(a, uint32(O)+12)) = base.F32_demote_f64(J)
	bZ = base.B2i32(i == 0)
	goto aC
aD:
	if bZ != 0 {
		goto r
	}
	if i&3 != 0 {
		goto r
	}
	hw = *(*int32)(unsafe.Add(a, uint32(i)))
	V = al
	dx = hw & 31
cr:
	dy = dx - 10
	switch dy {
	case 0:
		aD = dy
		aE = V
		goto j
	default:
		dC = V
	case 5:
		goto cs
	case 11:
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	hx = *(*int32)(unsafe.Add(a, _consts[4]))
	a4 = hx
	a5 = dC
	goto aE
cs:
	dA = *(*int32)(unsafe.Add(a, uint32(i+12)))
	dB = base.B2i32(dA != 1)
	if dA != 1 {
		aD = dB
		aE = V
		goto j
	}
	a7 = dB
	a8 = V
	aF = C
	goto i
ct:
	dz = base.B2i32(2 <= uint32(i))
	if 2 <= uint32(i) {
		aD = dz
		aE = V
		goto j
	}
	a7 = dz
	a8 = V
	aF = C
	goto i
r:
	du = base.I32_rotl(i, int32(31))
	b0 = base.B2i32(5 < uint32(du))
	dv = 1
	if dv<<(uint(du)%32)&43 != 0 {
		goto cv
	}
	dw = dv
cw:
	if dw == 0 {
		dC = b0
		goto cu
	}
	V = b0
	dx = i&1 | 20
	goto cr
cv:
	dw = b0
	goto cw
aF:
	dD = 1
	m.StepsLeft = b - 1
	hz = Fn10772(m, i, a4, dD, e)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == dD {
		j = a4
		k = a5
		l = am
		n = O
		o = i
		p = C
		v = J
		q = N
		r = d
		s = f
		t = L
		u = 10
		goto a
	}
	a6 = hz
	goto aG
aH:
	dE = hB
	goto aI
aJ:
	m.StepsLeft = b - 1
	hD = Fn384(m, C, i)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		j = aD
		k = aE
		l = am
		n = O
		o = i
		p = C
		v = J
		q = N
		r = d
		s = f
		t = L
		u = 11
		goto a
	}
	dF = hD
	goto aK
aL:
	m.G0 = e + 80
	m.StepsLeft = b
	return aF
aM:
	dG = 0
	hH = m.G1
	if hH == 2 {
		goto cx
	}
	bi = aG
	b2 = dG
	b3 = 3
cy:
	hP = m.G1
	if hP == 2 {
		goto cz
	}
	b4 = dG
cA:
	hW = m.G1
	dH = 0
	if base.B2i32(hW == dH)|base.B2i32(b4 == dH) != 0 {
		goto cB
	}
	b5 = bi
cC:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(b4 == 1) != 0 {
		goto cD
	}
cE:
	h1 = m.G1
	if h1 == 0 {
		goto cF
	}
cG:
	ib = m.G1
	if ib == 1 {
		j = aG
		k = a9
		l = ba
		n = bb
		o = bc
		p = bd
		v = bp
		q = be
		r = bf
		s = bg
		t = bh
		u = 12
		goto a
	}
	goto aN
cx:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(b1)))
	hN = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	bi = hM
	b2 = hN
	b3 = hO
	goto cy
s:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = dK
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 12
	goto cG
cz:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	b4 = hV
	goto cA
cB:
	m.StepsLeft = b - 1
	hX = Fn10738(m, bi, b2, b3)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		dJ = bi
		dK = 0
		goto s
	}
	b5 = hX
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn5150(m, b5)
	a = m.M
	b = m.StepsLeft
	dI = 1
	h0 = m.G1
	if h0 == dI {
		dJ = b5
		dK = dI
		goto s
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16781467
	ie = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = ie
	bk = e + 16
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4979(m, bj, 16971523, bk)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		j = bj
		k = bk
		l = b7
		n = b8
		o = b9
		p = ca
		v = cB
		q = cb
		r = cc
		s = cd
		t = ce
		u = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	ik = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = ik
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4979(m, bl, 16841906, 0)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		j = bl
		k = cf
		l = cg
		n = ch
		o = ci
		p = cj
		v = cC
		q = ck
		r = cl
		s = cm
		t = cn
		u = 14
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16832227
	ip = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = ip
	bn = e + 32
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4979(m, bm, 16971523, bn)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		j = bm
		k = bn
		l = co
		n = cp
		o = cq
		p = cr
		v = cD
		q = cs
		r = ct
		s = cu
		t = cv
		u = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	iu = *(*int32)(unsafe.Add(a, _consts[6]))
	cw = iu
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4979(m, cw, 16872196, 0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		j = cw
		k = dR
		l = dS
		n = dT
		o = dU
		p = dV
		v = d2
		q = dW
		r = dX
		s = dY
		t = dZ
		u = 16
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn468(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, hz, hA, hB, hC, hD, y, hE, hF, hG, hH, hI, hJ, hK, b, bm int32
	var cU, bn, N, w, u, hL, hM, hN, hO, hP, hQ, hR, e, hS, hT, cV int32
	var d, hU, cW, hV, hW, I, hX, hY, aq, hZ, cX, h0, cY, h1, h2, h3 int32
	var h4, h5, h6, aE, h7, cZ, h8, h9, ia, bo, ib, ic, c0, c1, bp, c2 int32
	var ar, aF, as, id, bq, ie, O, br, ig, ih, ii, c3, c4, bs, c5, bt int32
	var c6, c7, c8, c9, da, db, dc, bu, ij, ik, dd, de, df, il, dg, im int32
	var in, dh, io, di, ip, dj, bv, bw, iq, aG, ir, is, it, iu, iv, aH int32
	var iw, ix, iy, o, dk, dl, iz, iA, iB, iC, iD, iE, iF, dm, iG, iH int32
	var dn, do, aI, dp, z, iI, iJ, iK, bx, dq, dr, at, ds, dt, by, du int32
	var dv, iL, dw, dx, bz, iM, dy, iN, iO, dz, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, aJ, i1, i2, i3, i4, i5, i6, dA, P, bA int32
	var bB, X, i7, i8, v, aK, i9, bC, ja, Q, bD, jb, jc, jd, dB, dC int32
	var bE, dD, bF, dE, dF, dG, dH, dI, dJ, dK, bG, je, jf, dL, dM, dN int32
	var jg, dO, jh, ji, dP, jj, dQ, jk, dR, bH, bI, jl, aL, jm, jn, jo int32
	var jp, jq, aM, jr, js, jt, p, dS, dT, ju, jv, jw, jx, jy, jz, jA int32
	var dU, jB, jC, dV, dW, aN, dX, A, jD, jE, jF, bJ, dY, dZ, au, d0 int32
	var d1, bK, d2, d3, jG, d4, d5, bL, jH, d6, jI, jJ, d7, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, aO, jW, jX, jY, jZ, j0, j1 int32
	var d8, Y, bM, bN, bO, j2, d9, av, aw, Z, j3, ea, j4, R, j5, j6 int32
	var j7, eb, bP, ec, ed, bQ, ee, ef, eg, eh, ei, ej, ek, bR, j8, j9 int32
	var el, em, en, ka, eo, kb, kc, kd, ep, ke, eq, bS, kf, aP, kg, kh int32
	var ki, kj, kk, aQ, kl, km, kn, q, er, es, ko, kp, kq, kr, ks, kt int32
	var ku, et, kv, kw, eu, ev, aR, ew, B, kx, ky, kz, bT, ex, ey, ax int32
	var ez, eA, bU, eB, eC, kA, eD, eE, bV, kB, eF, kC, kD, eG, kE, kF int32
	var kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, aS, kQ, kR, kS, kT, kU int32
	var kV, eH, bW, aT, bX, kW, kX, kY, kZ, eI, eJ, k0, bY, aU, aa, ab int32
	var J, k1, k2, aV, eK, k3, k4, k5, k6, bZ, k7, eL, ay, aW, k8, b0 int32
	var k9, S, b1, la, lb, lc, eM, eN, b2, eO, b3, eP, eQ, eR, eS, eT int32
	var eU, eV, b4, ld, le, eW, eX, eY, lf, eZ, lg, lh, e0, li, e1, lj int32
	var e2, b5, b6, lk, aX, ll, lm, ln, lo, lp, aY, lq, lr, ls, r, e3 int32
	var e4, lt, lu, lv, lw, lx, ly, lz, e5, lA, lB, e6, e7, aZ, e8, C int32
	var lC, lD, lE, b7, e9, fa, az, fb, fc, b8, fd, fe, lF, ff, fg, b9 int32
	var lG, fh, lH, lI, fi, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, a0, lV, lW, lX, lY, lZ, l1, fj, T, ca, cb, ac, l2, l3, a1 int32
	var ad, l4, cc, l5, U, cd, l6, l7, l8, fk, fl, ce, fm, cf, fn, fo int32
	var fp, fq, fr, fs, ft, cg, l9, ma, fu, fv, fw, mb, fx, mc, md, fy int32
	var me, fz, mf, fA, ch, ci, mg, a2, mh, mi, mj, mk, ml, a3, mm, mn int32
	var mo, s, fB, fC, mp, mq, mr, ms, mt, mu, mv, fD, mw, mx, fE, fF int32
	var a4, fG, D, my, mz, mA, cj, fH, fI, aA, fJ, fK, ck, fL, fM, mB int32
	var fN, fO, cl, mC, fP, mD, mE, fQ, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, a5, mR, mS, mT, mU, mV, mW, fR, ae, cm, cn, co int32
	var mX, fS, aB, a6, a7, mY, mZ, V, m0, m1, m2, fT, fU, fV, fW, cp int32
	var fX, fY, fZ, f0, f1, f2, f3, cq, m3, m4, f4, f5, f6, m5, f7, m6 int32
	var m7, m8, m9, f8, f9, na, a8, nb, nc, nd, ne, nf, a9, ng, nh, ni int32
	var t, ga, gb, nj, nk, nl, nm, nn, no, np, gc, nq, nr, gd, ge, ba int32
	var gf, E, ns, nt, nu, cr, gg, gh, aC, gi, gj, cs, gk, gl, nv, gm int32
	var gn, ct, nw, gp, nx, ny, gq, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, bb, nL, nM, nN, nO, nP, nQ, gr, bc, nR, nS, cu, nT int32
	var gs, nU, F, cv, bd, nV, nW, be, nX, nY, cw, gt, gu, gv, gw, nZ int32
	var gx, cx, n0, f, g, h, i, j, k, n1, n2, n3, n4, n5, n6, G int32
	var n7, n8, n9 int32
	var oa, af, gy, x, ob, gz, K, l float32
	var oc, aD, od, cy, cz, oe, gA, H, of, ag, bf, gB, gC, gD, gE, gF float64
	var gG, cA, gH, gI, cB, og, cC, oh, gJ, ah, oi, ai, bg, gK, gL, gM float64
	var gN, gO, gP, cD, gQ, gR, cE, oj, cF, ok, gS, aj, ol, ak, bh, gT float64
	var gU, gV, gW, gX, gY, cG, gZ, g0, cH, om, cI, on, g1, cJ, W, oo float64
	var al, bi, g2, g3, g4, g5, g6, g7, cK, g8, g9, cL, op, cM, oq, ha float64
	var am, or, an, bj, hb, hc, hd, he, hf, hg, cN, hh, hi, cO, os, cP float64
	var ot, hj, ao, ou, ap, bk, hk, hl, hm, hn, ho, hp, cQ, hq, hr, cR float64
	var ov, cS, ow, hs, cT, bl, n float64
	var ht, hu, hv, hw, hx, hy int64
	L = 0
	hz = m.G1
	if hz == 2 {
		goto A
	}
	b = l0
	bm = L
	cU = L
	bn = L
	aD = float64(0)
	N = L
	w = L
	u = L
	af = float32(0)
B:
	hL = m.G1
	if hL == 2 {
		goto C
	}
	e = L
D:
	hS = m.G1
	if hS == 0 {
		goto E
	}
	d = cU
F:
	hU = m.G1
	cW = 0
	if base.B2i32(hU == cW)|base.B2i32(e == cW) != 0 {
		goto G
	}
	I = bn
H:
	hX = m.G1
	if hX == 0 {
		goto I
	}
	aq = bm
J:
	hZ = m.G1
	if aq != 0 {
		goto K
	}
	cX = 1
L:
	if cX != 0 {
		goto M
	}
	cz = aD
N:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	gA = cz
P:
	H = gA
Q:
	h5 = m.G1
	if h5 == 0 {
		goto R
	}
	aE = aq
S:
	h7 = m.G1
	if aE != 0 {
		goto T
	}
	cZ = 1
U:
	if cZ != 0 {
		goto V
	}
W:
	ia = m.G1
	if ia == 0 {
		goto X
	}
	bo = aE
	x = af
Y:
	ib = m.G1
	if ib == 0 {
		goto Z
	}
	ar = bo
	aF = I
	as = N
aa:
	id = m.G1
	if id == 0 {
		goto ab
	}
	O = ar
	br = aF
ac:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
	ag = H
ae:
	ii = m.G1
	if ii == 0 {
		goto af
	}
	bv = O
	bw = br
	cB = ag
ag:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
ai:
	i5 = m.G1
	if i5 == 0 {
		goto aj
	}
	dA = bv
ak:
	P = dA
	bA = bw
	ah = cB
	bB = as
	X = w
b:
	i7 = m.G1
	if i7 == 0 {
		goto al
	}
	v = bA
	aK = bB
am:
	i9 = m.G1
	if i9 == 0 {
		goto an
	}
	Q = P
	bD = aK
ao:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	ai = ah
aq:
	jd = m.G1
	if jd == 0 {
		goto ar
	}
	bH = Q
	cE = ai
	bI = bD
as:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(e == 7) != 0 {
		goto at
	}
au:
	j0 = m.G1
	if j0 == 0 {
		goto av
	}
	d8 = bH
aw:
	Y = d8
	aj = cE
	bM = bI
	bN = X
	bO = u
c:
	j2 = m.G1
	if j2 == 0 {
		goto ax
	}
	av = bM
	aw = bN
	Z = bO
ay:
	j3 = m.G1
	if j3 == 0 {
		goto az
	}
	R = Y
aA:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
	ak = aj
aC:
	j7 = m.G1
	if j7 == 0 {
		goto aD
	}
	bS = R
	cH = ak
aE:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 9) != 0 {
		goto aF
	}
aG:
	kU = m.G1
	if kU == 0 {
		goto aH
	}
	eH = av
aI:
	bW = bS
	cJ = cH
	aT = eH
	bX = Z
d:
	kW = m.G1
	if kW == 0 {
		goto aJ
	}
	bY = bW
	aU = v
	W = cJ
	aa = aT
	ab = aw
	J = bX
aK:
	k1 = m.G1
	k2 = m.G1
	if k2 != 0 {
		goto aL
	}
	aV = base.B2i32(bY&128 == 0)
aM:
	if aV != 0 {
		goto aN
	}
	eK = 1
aO:
	if eK != 0 {
		goto aP
	}
	K = x
aQ:
	k6 = m.G1
	if k6 != 0 {
		goto aR
	}
	bZ = base.F32_ne(K, math.Float32frombits(uint32(0x7f800000)))
aS:
	k7 = m.G1
	if k7 == 0 {
		goto aT
	}
	ay = bZ
	aW = aU
aU:
	k8 = m.G1
	if k8 == 0 {
		goto aV
	}
	S = ay
	b1 = aW
aW:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(e == 11) != 0 {
		goto aX
	}
	al = W
aY:
	lc = m.G1
	if lc == 0 {
		goto aZ
	}
	b5 = S
	b6 = b1
	cL = al
a0:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	lZ = m.G1
	if lZ == 0 {
		goto a3
	}
	fj = b5
a4:
	T = fj
	ca = b6
	am = cL
	cb = aa
	ac = ab
e:
	l2 = m.G1
	if l2 == 0 {
		goto a5
	}
	a1 = ca
	ad = cb
a6:
	l4 = m.G1
	if l4 == 0 {
		goto a7
	}
	U = T
	cd = a1
a8:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	an = am
ba:
	l8 = m.G1
	if l8 == 0 {
		goto bb
	}
	ch = U
	ci = cd
	cO = an
bc:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(e == 14) != 0 {
		goto bd
	}
be:
	mV = m.G1
	if mV == 0 {
		goto bf
	}
	fR = ch
bg:
	ae = fR
	cm = ci
	ao = cO
	cn = ac
	co = J
f:
	mX = m.G1
	if mX == 0 {
		goto bh
	}
	aB = cm
	a6 = cn
	a7 = co
bi:
	mY = m.G1
	if mY == 0 {
		goto bj
	}
	V = ae
bk:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(e == 15) != 0 {
		goto bl
	}
	ap = ao
bm:
	m2 = m.G1
	if m2 == 0 {
		goto bn
	}
	f9 = V
	cR = ap
bo:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
bq:
	nP = m.G1
	if nP == 0 {
		goto br
	}
	gr = aB
bs:
	bc = gr
	cT = cR
g:
	nR = m.G1
	if nR == 0 {
		goto bt
	}
	cu = bc
	bl = cT
bu:
	nT = m.G1
	if nT != 0 {
		goto bv
	}
	gs = d + 12
	nU = m.G0
	F = nU - 32
	m.G0 = F
	m.StepsLeft = c - 1
	Fn470(m, cu, bl, gs, F+20, F+16)
	a = m.M
	c = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(gs)))
	if base.F64_ne(bl, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bw
	}
	be = cv - 1
	if be < 0 {
		goto bx
	}
	nY = base.I32_div_u_s(be, int32(100))
	cw = nY
by:
	gt = be * 1461
	gu = 2
	if be < 0 {
		goto bz
	}
	gv = int32(uint32(gt) >> (uint(gu) % 32))
bA:
	gw = gv - cw + cw>>2 + 1721426
bB:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cu - gw + 1
	m.G0 = F + 32
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gx = nZ
bC:
	cx = gx
h:
	n0 = m.G1
	if n0 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 40
	hD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	hF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(y)+24))
	hI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	oa = *(*float32)(unsafe.Add(a, uint32(y)+36))
	oc = *(*float64)(unsafe.Add(a, uint32(y)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = hE
	bm = hK
	cU = hF
	bn = hG
	aD = oc
	N = hH
	w = hI
	u = hJ
	af = oa
	goto B
a:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = k
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = j
	*(*float32)(unsafe.Add(a, uint32(G)+36)) = l
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 40
	m.StepsLeft = c
	return 0
C:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	e = hR
	goto D
E:
	hT = m.G0
	cV = hT - 16
	m.G0 = cV
	d = cV
	goto F
G:
	m.StepsLeft = c - 1
	hV = Fn465(m, b)
	a = m.M
	c = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = bm
		g = bn
		n = aD
		h = N
		i = w
		j = u
		l = af
		k = 0
		goto a
	}
	I = hV
	goto H
I:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = hY & 128
	goto J
K:
	cX = hZ
	goto L
M:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 1) != 0 {
		goto bE
	}
	cy = aD
bF:
	h2 = m.G1
	if h2 == 0 {
		H = cy
		goto Q
	}
	cz = cy
	goto N
bE:
	m.StepsLeft = c - 1
	od = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	cY = 1
	h1 = m.G1
	if h1 == cY {
		f = aq
		g = I
		n = aD
		h = N
		i = w
		j = u
		l = af
		k = cY
		goto a
	}
	cy = od
	goto bF
O:
	m.StepsLeft = c - 1
	oe = Fn472(m, b)
	a = m.M
	c = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		f = aq
		g = I
		n = cz
		h = N
		i = w
		j = u
		l = af
		k = 2
		goto a
	}
	gA = oe
	goto P
R:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aE = base.B2i32(h6&128 == 0)
	goto S
T:
	cZ = h7
	goto U
V:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 3) != 0 {
		goto bG
	}
bH:
	goto W
bG:
	m.StepsLeft = c - 1
	Fn475(m, b)
	a = m.M
	c = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = aE
		g = I
		n = H
		h = N
		i = w
		j = u
		l = af
		k = 3
		goto a
	}
	goto bH
X:
	gy = *(*float32)(unsafe.Add(a, uint32(b)+12))
	bo = base.F32_ne(gy, math.Float32frombits(uint32(0xff800000)))
	x = gy
	goto Y
Z:
	if bo == 0 {
		goto bI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = base.B2i32(base.F64_gt(base.F64_sub(base.F64_convert_i32_s(I), H), float64(366)) == 0)
	if base.F64_gt(base.F64_sub(base.F64_convert_i32_s(I), H), float64(366)) == 0 {
		bY = c0
		aU = I
		W = H
		aa = c1
		ab = w
		J = u
		goto aK
	}
	bp = c0
	c2 = c1
bJ:
	ar = bp
	aF = bp & 128
	as = c2
	goto aa
bI:
	ic = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = ic
	c2 = N
	goto bJ
ab:
	if aF != 0 {
		bv = ar
		bw = aF
		cB = H
		goto ag
	}
	bq = ar & 4
	if bq != 0 {
		P = ar
		bA = bq
		ah = H
		bB = as
		X = w
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = ie
	br = bq
	goto ac
ad:
	m.StepsLeft = c - 1
	of = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = O
		g = br
		n = H
		h = as
		i = w
		j = u
		l = x
		k = 4
		goto a
	}
	ag = of
	goto ae
af:
	c3 = d + 12
	c4 = d + 8
	bs = d + 4
	bf = base.F64_convert_i32_s(O)
	if uint32(O-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(ag, bf) == 0)&base.F64_ne(ag, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	c5 = O << 2
	bt = c5 - 6884477
	if bt < 0 {
		goto bK
	}
	c9 = 146097
	da = base.I32_div_u_s(bt, c9)
	db = bt - da*c9
	dc = da
bL:
	ht = base.I64_extend_i32_u(db|3) * 2939745
	bu = base.I32_wrap_i64(ht)
	ij = base.B2i32(3598247879 < uint32(bu))
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_wrap_i64(int64(uint64(ht)>>32)) + dc*100 + ij
	ik = base.I32_div_u_s(bu, int32(11758980))
	dd = ik*2141 + 197913
	de = int32(uint32(dd) >> 16)
	if 3598247879 < uint32(bu) {
		goto bM
	}
	df = de
bN:
	*(*int32)(unsafe.Add(a, uint32(c4))) = df
	il = base.I32_div_u_s(dd&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bs))) = il + 1
bO:
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = im
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = in | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = io << 22
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = di | ip<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	P = dh
	bA = dj
	ah = ag
	bB = di
	X = bs
	goto b
i:
	if base.F64_gt(ag, bf) == 0 {
		goto bP
	}
	gC = bf
bQ:
	gD = base.F64_add(gC, float64(1524))
	gE = float64(365.25)
	gF = base.F64_floor(base.F64_div(base.F64_add(gD, float64(-122.1)), gE))
	gG = base.F64_sub(gD, base.F64_floor(base.F64_mul(gF, gE)))
	cA = base.F64_floor(base.F64_div(gG, float64(30.6001)))
	dg = base.F64_le(cA, float64(13))
	if dg != 0 {
		goto bR
	}
	gH = float64(-4715)
bS:
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_trunc_sat_f64_s(base.F64_add(gF, gH))
	if dg != 0 {
		goto bT
	}
	gI = float64(-13)
bU:
	*(*int32)(unsafe.Add(a, uint32(c4))) = base.I32_trunc_sat_f64_s(base.F64_add(cA, gI))
	*(*int32)(unsafe.Add(a, uint32(bs))) = base.I32_trunc_sat_f64_s(base.F64_sub(gG, base.F64_floor(base.F64_mul(cA, float64(30.6001)))))
	goto bO
bK:
	c6 = 6884476 - c5
	c7 = 146097
	c8 = base.I32_div_u_s(c6, c7)
	db = c8*c7 - c6 + 146096
	dc = c8 ^ -1
	goto bL
bM:
	df = de - 12
	goto bN
bP:
	gB = base.F64_floor(base.F64_div(base.F64_add(bf, float64(-1.86721625e+06)), float64(36524.25)))
	gC = base.F64_sub(base.F64_add(gB, base.F64_convert_i32_s(O+1)), base.F64_floor(base.F64_mul(gB, float64(0.25))))
	goto bQ
bR:
	gH = float64(-4716)
	goto bS
bT:
	gI = float64(-1)
	goto bU
ah:
	aG = 0
	ir = m.G1
	if ir == 2 {
		goto bV
	}
	o = b
	dk = aG
	dl = aG
	cC = float64(0)
bW:
	iz = m.G1
	if iz == 2 {
		goto bX
	}
	dm = aG
bY:
	iG = m.G1
	if iG == 0 {
		goto bZ
	}
	aI = dk
	dp = aG
	z = dl
b0:
	iI = m.G1
	if iI == 0 {
		goto b1
	}
	bz = aI
b2:
	iM = m.G1
	dy = 0
	if base.B2i32(iM == dy)|base.B2i32(dm == dy) != 0 {
		goto b3
	}
	gJ = cC
b4:
	iO = m.G1
	if iO == 0 {
		goto b5
	}
j:
	iU = m.G1
	if iU == 0 {
		goto b6
	}
k:
	i4 = m.G1
	if i4 == 1 {
		f = bv
		g = bw
		n = cB
		h = as
		i = w
		j = u
		l = x
		k = 5
		goto a
	}
	goto ai
bV:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 20
	iv = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(aH)))
	ix = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	og = *(*float64)(unsafe.Add(a, uint32(aH)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	o = iw
	dk = iy
	dl = ix
	cC = og
	goto bW
b7:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(aJ)+12)) = cC
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	goto k
bX:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	dm = iF
	goto bY
bZ:
	iH = m.G0
	dn = iH - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = do
	dp = do & 4
	z = dn
	goto b0
b1:
	if dp != 0 {
		goto j
	}
	if aI&2 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aI | 2
	bx = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dq = 63
	dr = *(*int32)(unsafe.Add(a, uint32(o)+28))
	at = bx&dq - dr + int32(uint32(bx)>>12)&31*3600 + int32(uint32(bx)>>6)&dq*60
	ds = 86400
	if 86399 < uint32(at) {
		goto b9
	}
	dt = at
ca:
	if at < 0 {
		goto cb
	}
	by = dt
cc:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = by
	du = by
	dv = dr
cd:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dw = du + dv
	if dw < 0 {
		goto ce
	}
	dx = base.B2i32(86399 < uint32(dw))
cf:
	bz = iL + dx
	goto b2
b8:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	du = iK
	dv = iJ
	goto cd
b9:
	dt = at - ds
	goto ca
cb:
	by = at + ds
	goto cc
ce:
	dx = -1
	goto cf
b3:
	m.StepsLeft = c - 1
	oh = Fn472(m, o)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto b7
	}
	gJ = oh
	goto b4
b5:
	dz = 4
	m.StepsLeft = c - 1
	Fn470(m, bz, gJ, z+12, z+8, z+dz)
	a = m.M
	c = m.StepsLeft
	iP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = iQ | dz
	iR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = iR&131071 | iS<<22 | iT<<17
	goto j
b6:
	m.G0 = z + 16
	goto k
aj:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)))
	dA = i6
	goto ak
al:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = i8
	aK = P & 128
	goto am
an:
	if aK != 0 {
		bH = P
		cE = ah
		bI = aK
		goto as
	}
	bC = P & 4
	if bC != 0 {
		Y = P
		aj = ah
		bM = bC
		bN = X
		bO = u
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = ja
	bD = bC
	goto ao
ap:
	m.StepsLeft = c - 1
	oi = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		f = Q
		g = v
		n = ah
		h = bD
		i = X
		j = u
		l = x
		k = 6
		goto a
	}
	ai = oi
	goto aq
ar:
	dB = d + 12
	dC = d + 8
	bE = d + 4
	bg = base.F64_convert_i32_s(Q)
	if uint32(Q-538000001) < 3392967295 {
		goto l
	}
	if base.B2i32(base.F64_le(ai, bg) == 0)&base.F64_ne(ai, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l
	}
	dD = Q << 2
	bF = dD - 6884477
	if bF < 0 {
		goto cg
	}
	dH = 146097
	dI = base.I32_div_u_s(bF, dH)
	dJ = bF - dI*dH
	dK = dI
ch:
	hu = base.I64_extend_i32_u(dJ|3) * 2939745
	bG = base.I32_wrap_i64(hu)
	je = base.B2i32(3598247879 < uint32(bG))
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.I32_wrap_i64(int64(uint64(hu)>>32)) + dK*100 + je
	jf = base.I32_div_u_s(bG, int32(11758980))
	dL = jf*2141 + 197913
	dM = int32(uint32(dL) >> 16)
	if 3598247879 < uint32(bG) {
		goto ci
	}
	dN = dM
cj:
	*(*int32)(unsafe.Add(a, uint32(dC))) = dN
	jg = base.I32_div_u_s(dL&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jg + 1
ck:
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = ji | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dQ = jj << 22
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = dQ | jk<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	Y = dP
	aj = ai
	bM = dR
	bN = dQ
	bO = bE
	goto c
l:
	if base.F64_gt(ai, bg) == 0 {
		goto cl
	}
	gL = bg
cm:
	gM = base.F64_add(gL, float64(1524))
	gN = float64(365.25)
	gO = base.F64_floor(base.F64_div(base.F64_add(gM, float64(-122.1)), gN))
	gP = base.F64_sub(gM, base.F64_floor(base.F64_mul(gO, gN)))
	cD = base.F64_floor(base.F64_div(gP, float64(30.6001)))
	dO = base.F64_le(cD, float64(13))
	if dO != 0 {
		goto cn
	}
	gQ = float64(-4715)
co:
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.I32_trunc_sat_f64_s(base.F64_add(gO, gQ))
	if dO != 0 {
		goto cp
	}
	gR = float64(-13)
cq:
	*(*int32)(unsafe.Add(a, uint32(dC))) = base.I32_trunc_sat_f64_s(base.F64_add(cD, gR))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_sub(gP, base.F64_floor(base.F64_mul(cD, float64(30.6001)))))
	goto ck
cg:
	dE = 6884476 - dD
	dF = 146097
	dG = base.I32_div_u_s(dE, dF)
	dJ = dG*dF - dE + 146096
	dK = dG ^ -1
	goto ch
ci:
	dN = dM - 12
	goto cj
cl:
	gK = base.F64_floor(base.F64_div(base.F64_add(bg, float64(-1.86721625e+06)), float64(36524.25)))
	gL = base.F64_sub(base.F64_add(gK, base.F64_convert_i32_s(Q+1)), base.F64_floor(base.F64_mul(gK, float64(0.25))))
	goto cm
cn:
	gQ = float64(-4716)
	goto co
cp:
	gR = float64(-1)
	goto cq
at:
	aL = 0
	jm = m.G1
	if jm == 2 {
		goto cr
	}
	p = b
	dS = aL
	dT = aL
	cF = float64(0)
cs:
	ju = m.G1
	if ju == 2 {
		goto ct
	}
	dU = aL
cu:
	jB = m.G1
	if jB == 0 {
		goto cv
	}
	aN = dS
	dX = aL
	A = dT
cw:
	jD = m.G1
	if jD == 0 {
		goto cx
	}
	bL = aN
cy:
	jH = m.G1
	d6 = 0
	if base.B2i32(jH == d6)|base.B2i32(dU == d6) != 0 {
		goto cz
	}
	gS = cF
cA:
	jJ = m.G1
	if jJ == 0 {
		goto cB
	}
m:
	jP = m.G1
	if jP == 0 {
		goto cC
	}
n:
	jZ = m.G1
	if jZ == 1 {
		f = bH
		g = v
		n = cE
		h = bI
		i = X
		j = u
		l = x
		k = 7
		goto a
	}
	goto au
cr:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 20
	jq = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(aM)))
	js = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	oj = *(*float64)(unsafe.Add(a, uint32(aM)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	p = jr
	dS = jt
	dT = js
	cF = oj
	goto cs
cD:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = p
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aO)+12)) = cF
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 20
	goto n
ct:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dU = jA
	goto cu
cv:
	jC = m.G0
	dV = jC - 16
	m.G0 = dV
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = dW
	dX = dW & 4
	A = dV
	goto cw
cx:
	if dX != 0 {
		goto m
	}
	if aN&2 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aN | 2
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dY = 63
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	au = bJ&dY - dZ + int32(uint32(bJ)>>12)&31*3600 + int32(uint32(bJ)>>6)&dY*60
	d0 = 86400
	if 86399 < uint32(au) {
		goto cF
	}
	d1 = au
cG:
	if au < 0 {
		goto cH
	}
	bK = d1
cI:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bK
	d2 = bK
	d3 = dZ
cJ:
	jG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d4 = d2 + d3
	if d4 < 0 {
		goto cK
	}
	d5 = base.B2i32(86399 < uint32(d4))
cL:
	bL = jG + d5
	goto cy
cE:
	jE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(p)+24))
	d2 = jF
	d3 = jE
	goto cJ
cF:
	d1 = au - d0
	goto cG
cH:
	bK = au + d0
	goto cI
cK:
	d5 = -1
	goto cL
cz:
	m.StepsLeft = c - 1
	ok = Fn472(m, p)
	a = m.M
	c = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto cD
	}
	gS = ok
	goto cA
cB:
	d7 = 4
	m.StepsLeft = c - 1
	Fn470(m, bL, gS, A+12, A+8, A+d7)
	a = m.M
	c = m.StepsLeft
	jK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = jL | d7
	jM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = jM&131071 | jN<<22 | jO<<17
	goto m
cC:
	m.G0 = A + 16
	goto n
av:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)))
	d8 = j1
	goto aw
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = d9
	aw = int32(uint32(d9) >> 22)
	Z = Y & 128
	goto ay
az:
	if Z != 0 {
		bS = Y
		cH = aj
		goto aE
	}
	ea = Y & 4
	if ea != 0 {
		bW = ea
		cJ = aj
		aT = av
		bX = Z
		goto d
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = j4
	goto aA
aB:
	m.StepsLeft = c - 1
	ol = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		f = R
		g = v
		n = aj
		h = av
		i = aw
		j = Z
		l = x
		k = 8
		goto a
	}
	ak = ol
	goto aC
aD:
	eb = d + 12
	bP = d + 8
	ec = d + 4
	bh = base.F64_convert_i32_s(R)
	if uint32(R-538000001) < 3392967295 {
		goto o
	}
	if base.B2i32(base.F64_le(ak, bh) == 0)&base.F64_ne(ak, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto o
	}
	ed = R << 2
	bQ = ed - 6884477
	if bQ < 0 {
		goto cM
	}
	eh = 146097
	ei = base.I32_div_u_s(bQ, eh)
	ej = bQ - ei*eh
	ek = ei
cN:
	hv = base.I64_extend_i32_u(ej|3) * 2939745
	bR = base.I32_wrap_i64(hv)
	j8 = base.B2i32(3598247879 < uint32(bR))
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.I32_wrap_i64(int64(uint64(hv)>>32)) + ek*100 + j8
	j9 = base.I32_div_u_s(bR, int32(11758980))
	el = j9*2141 + 197913
	em = int32(uint32(el) >> 16)
	if 3598247879 < uint32(bR) {
		goto cO
	}
	en = em
cP:
	*(*int32)(unsafe.Add(a, uint32(bP))) = en
	ka = base.I32_div_u_s(el&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ka + 1
cQ:
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kc | 4
	kd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = kd << 17
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = ep | ke<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	bW = ep
	cJ = ak
	aT = eq
	bX = bP
	goto d
o:
	if base.F64_gt(ak, bh) == 0 {
		goto cR
	}
	gU = bh
cS:
	gV = base.F64_add(gU, float64(1524))
	gW = float64(365.25)
	gX = base.F64_floor(base.F64_div(base.F64_add(gV, float64(-122.1)), gW))
	gY = base.F64_sub(gV, base.F64_floor(base.F64_mul(gX, gW)))
	cG = base.F64_floor(base.F64_div(gY, float64(30.6001)))
	eo = base.F64_le(cG, float64(13))
	if eo != 0 {
		goto cT
	}
	gZ = float64(-4715)
cU:
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.I32_trunc_sat_f64_s(base.F64_add(gX, gZ))
	if eo != 0 {
		goto cV
	}
	g0 = float64(-13)
cW:
	*(*int32)(unsafe.Add(a, uint32(bP))) = base.I32_trunc_sat_f64_s(base.F64_add(cG, g0))
	*(*int32)(unsafe.Add(a, uint32(ec))) = base.I32_trunc_sat_f64_s(base.F64_sub(gY, base.F64_floor(base.F64_mul(cG, float64(30.6001)))))
	goto cQ
cM:
	ee = 6884476 - ed
	ef = 146097
	eg = base.I32_div_u_s(ee, ef)
	ej = eg*ef - ee + 146096
	ek = eg ^ -1
	goto cN
cO:
	en = em - 12
	goto cP
cR:
	gT = base.F64_floor(base.F64_div(base.F64_add(bh, float64(-1.86721625e+06)), float64(36524.25)))
	gU = base.F64_sub(base.F64_add(gT, base.F64_convert_i32_s(R+1)), base.F64_floor(base.F64_mul(gT, float64(0.25))))
	goto cS
cT:
	gZ = float64(-4716)
	goto cU
cV:
	g0 = float64(-1)
	goto cW
aF:
	aP = 0
	kg = m.G1
	if kg == 2 {
		goto cX
	}
	q = b
	er = aP
	es = aP
	cI = float64(0)
cY:
	ko = m.G1
	if ko == 2 {
		goto cZ
	}
	et = aP
c0:
	kv = m.G1
	if kv == 0 {
		goto c1
	}
	aR = er
	ew = aP
	B = es
c2:
	kx = m.G1
	if kx == 0 {
		goto c3
	}
	bV = aR
c4:
	kB = m.G1
	eF = 0
	if base.B2i32(kB == eF)|base.B2i32(et == eF) != 0 {
		goto c5
	}
	g1 = cI
c6:
	kD = m.G1
	if kD == 0 {
		goto c7
	}
p:
	kJ = m.G1
	if kJ == 0 {
		goto c8
	}
q:
	kT = m.G1
	if kT == 1 {
		f = bS
		g = v
		n = cH
		h = av
		i = aw
		j = Z
		l = x
		k = 9
		goto a
	}
	goto aG
cX:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 20
	kk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	km = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	om = *(*float64)(unsafe.Add(a, uint32(aQ)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	q = kl
	er = kn
	es = km
	cI = om
	goto cY
c9:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = 0
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = q
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aS)+12)) = cI
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 20
	goto q
cZ:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 4
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	et = ku
	goto c0
c1:
	kw = m.G0
	eu = kw - 16
	m.G0 = eu
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	aR = ev
	ew = ev & 4
	B = eu
	goto c2
c3:
	if ew != 0 {
		goto p
	}
	if aR&2 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR | 2
	bT = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ex = 63
	ey = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ax = bT&ex - ey + int32(uint32(bT)>>12)&31*3600 + int32(uint32(bT)>>6)&ex*60
	ez = 86400
	if 86399 < uint32(ax) {
		goto db
	}
	eA = ax
dc:
	if ax < 0 {
		goto dd
	}
	bU = eA
de:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bU
	eB = bU
	eC = ey
df:
	kA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eD = eB + eC
	if eD < 0 {
		goto dg
	}
	eE = base.B2i32(86399 < uint32(eD))
dh:
	bV = kA + eE
	goto c4
da:
	ky = *(*int32)(unsafe.Add(a, uint32(q)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eB = kz
	eC = ky
	goto df
db:
	eA = ax - ez
	goto dc
dd:
	bU = ax + ez
	goto de
dg:
	eE = -1
	goto dh
c5:
	m.StepsLeft = c - 1
	on = Fn472(m, q)
	a = m.M
	c = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto c9
	}
	g1 = on
	goto c6
c7:
	eG = 4
	m.StepsLeft = c - 1
	Fn470(m, bV, g1, B+12, B+8, B+eG)
	a = m.M
	c = m.StepsLeft
	kE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = kF | eG
	kG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = kG&131071 | kH<<22 | kI<<17
	goto p
c8:
	m.G0 = B + 16
	goto q
aH:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eH = kV
	goto aI
aJ:
	kX = base.I32_rem_s(v, int32(100))
	if v&3 == 0 {
		goto di
	}
dj:
	if v < 0 {
		goto dk
	}
	kZ = base.I32_rem_u_s(v, int32(400))
	eI = kZ
dl:
	eJ = base.B2i32(eI == 0)
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(eJ*52+aw&15<<2)+uint32(_consts[7])))
	cx = int32(uint32(aT)>>17)&31 + k0
	goto h
di:
	if kX != 0 {
		eJ = 1
		goto dm
	}
	goto dj
dk:
	kY = base.I32_rem_u_s(v^-1, int32(400))
	eI = 399 - kY
	goto dl
aL:
	aV = bY
	goto aM
aN:
	eK = k1
	goto aO
aP:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 10) != 0 {
		goto dn
	}
do:
	k5 = m.G1
	if k5 != 0 {
		goto dp
	}
	ob = *(*float32)(unsafe.Add(a, uint32(b)+12))
	gz = ob
dq:
	K = gz
	goto aQ
dn:
	m.StepsLeft = c - 1
	Fn475(m, b)
	a = m.M
	c = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		f = aV
		g = aU
		n = W
		h = aa
		i = ab
		j = J
		l = x
		k = 10
		goto a
	}
	goto do
dp:
	gz = x
	goto dq
aR:
	bZ = aV
	goto aS
aT:
	if bZ != 0 {
		cu = aU
		bl = W
		goto bu
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = eL
	aW = eL & 128
	goto aU
aV:
	if aW != 0 {
		b5 = ay
		b6 = aW
		cL = W
		goto a0
	}
	b0 = ay & 4
	if b0 != 0 {
		T = ay
		ca = b0
		am = W
		cb = aa
		ac = ab
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = k9
	b1 = b0
	goto aW
aX:
	m.StepsLeft = c - 1
	oo = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		f = S
		g = b1
		n = W
		h = aa
		i = ab
		j = J
		l = K
		k = 11
		goto a
	}
	al = oo
	goto aY
aZ:
	eM = d + 12
	eN = d + 8
	b2 = d + 4
	bi = base.F64_convert_i32_s(S)
	if uint32(S-538000001) < 3392967295 {
		goto r
	}
	if base.B2i32(base.F64_le(al, bi) == 0)&base.F64_ne(al, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto r
	}
	eO = S << 2
	b3 = eO - 6884477
	if b3 < 0 {
		goto dr
	}
	eS = 146097
	eT = base.I32_div_u_s(b3, eS)
	eU = b3 - eT*eS
	eV = eT
ds:
	hw = base.I64_extend_i32_u(eU|3) * 2939745
	b4 = base.I32_wrap_i64(hw)
	ld = base.B2i32(3598247879 < uint32(b4))
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.I32_wrap_i64(int64(uint64(hw)>>32)) + eV*100 + ld
	le = base.I32_div_u_s(b4, int32(11758980))
	eW = le*2141 + 197913
	eX = int32(uint32(eW) >> 16)
	if 3598247879 < uint32(b4) {
		goto dt
	}
	eY = eX
du:
	*(*int32)(unsafe.Add(a, uint32(eN))) = eY
	lf = base.I32_div_u_s(eW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b2))) = lf + 1
dv:
	lg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)))
	e0 = lh | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	li = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = li << 22
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = e1 | lj<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2
	T = e0
	ca = e2
	am = al
	cb = e1
	ac = b2
	goto e
r:
	if base.F64_gt(al, bi) == 0 {
		goto dw
	}
	g3 = bi
dx:
	g4 = base.F64_add(g3, float64(1524))
	g5 = float64(365.25)
	g6 = base.F64_floor(base.F64_div(base.F64_add(g4, float64(-122.1)), g5))
	g7 = base.F64_sub(g4, base.F64_floor(base.F64_mul(g6, g5)))
	cK = base.F64_floor(base.F64_div(g7, float64(30.6001)))
	eZ = base.F64_le(cK, float64(13))
	if eZ != 0 {
		goto dy
	}
	g8 = float64(-4715)
dz:
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.I32_trunc_sat_f64_s(base.F64_add(g6, g8))
	if eZ != 0 {
		goto dA
	}
	g9 = float64(-13)
dB:
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.I32_trunc_sat_f64_s(base.F64_add(cK, g9))
	*(*int32)(unsafe.Add(a, uint32(b2))) = base.I32_trunc_sat_f64_s(base.F64_sub(g7, base.F64_floor(base.F64_mul(cK, float64(30.6001)))))
	goto dv
dr:
	eP = 6884476 - eO
	eQ = 146097
	eR = base.I32_div_u_s(eP, eQ)
	eU = eR*eQ - eP + 146096
	eV = eR ^ -1
	goto ds
dt:
	eY = eX - 12
	goto du
dw:
	g2 = base.F64_floor(base.F64_div(base.F64_add(bi, float64(-1.86721625e+06)), float64(36524.25)))
	g3 = base.F64_sub(base.F64_add(g2, base.F64_convert_i32_s(S+1)), base.F64_floor(base.F64_mul(g2, float64(0.25))))
	goto dx
dy:
	g8 = float64(-4716)
	goto dz
dA:
	g9 = float64(-1)
	goto dB
a1:
	aX = 0
	ll = m.G1
	if ll == 2 {
		goto dC
	}
	r = b
	e3 = aX
	e4 = aX
	cM = float64(0)
dD:
	lt = m.G1
	if lt == 2 {
		goto dE
	}
	e5 = aX
dF:
	lA = m.G1
	if lA == 0 {
		goto dG
	}
	aZ = e3
	e8 = aX
	C = e4
dH:
	lC = m.G1
	if lC == 0 {
		goto dI
	}
	b9 = aZ
dJ:
	lG = m.G1
	fh = 0
	if base.B2i32(lG == fh)|base.B2i32(e5 == fh) != 0 {
		goto dK
	}
	ha = cM
dL:
	lI = m.G1
	if lI == 0 {
		goto dM
	}
s:
	lO = m.G1
	if lO == 0 {
		goto dN
	}
t:
	lY = m.G1
	if lY == 1 {
		f = b5
		g = b6
		n = cL
		h = aa
		i = ab
		j = J
		l = K
		k = 12
		goto a
	}
	goto a2
dC:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 20
	lp = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(aY)))
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	op = *(*float64)(unsafe.Add(a, uint32(aY)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	r = lq
	e3 = ls
	e4 = lr
	cM = op
	goto dD
dO:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(a0)+12)) = cM
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 20
	goto t
dE:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	e5 = lz
	goto dF
dG:
	lB = m.G0
	e6 = lB - 16
	m.G0 = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = e7
	e8 = e7 & 4
	C = e6
	goto dH
dI:
	if e8 != 0 {
		goto s
	}
	if aZ&2 != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ | 2
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	e9 = 63
	fa = *(*int32)(unsafe.Add(a, uint32(r)+28))
	az = b7&e9 - fa + int32(uint32(b7)>>12)&31*3600 + int32(uint32(b7)>>6)&e9*60
	fb = 86400
	if 86399 < uint32(az) {
		goto dQ
	}
	fc = az
dR:
	if az < 0 {
		goto dS
	}
	b8 = fc
dT:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = b8
	fd = b8
	fe = fa
dU:
	lF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ff = fd + fe
	if ff < 0 {
		goto dV
	}
	fg = base.B2i32(86399 < uint32(ff))
dW:
	b9 = lF + fg
	goto dJ
dP:
	lD = *(*int32)(unsafe.Add(a, uint32(r)+28))
	lE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fd = lE
	fe = lD
	goto dU
dQ:
	fc = az - fb
	goto dR
dS:
	b8 = az + fb
	goto dT
dV:
	fg = -1
	goto dW
dK:
	m.StepsLeft = c - 1
	oq = Fn472(m, r)
	a = m.M
	c = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dO
	}
	ha = oq
	goto dL
dM:
	fi = 4
	m.StepsLeft = c - 1
	Fn470(m, b9, ha, C+12, C+8, C+fi)
	a = m.M
	c = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = lK | fi
	lL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = lL&131071 | lM<<22 | lN<<17
	goto s
dN:
	m.G0 = C + 16
	goto t
a3:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)))
	fj = l1
	goto a4
a5:
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a1 = T & 128
	ad = l3
	goto a6
a7:
	if a1 != 0 {
		ch = T
		ci = a1
		cO = am
		goto bc
	}
	cc = T & 4
	if cc != 0 {
		ae = T
		cm = cc
		ao = am
		cn = ac
		co = J
		goto f
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = l5
	cd = cc
	goto a8
a9:
	m.StepsLeft = c - 1
	or = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		f = U
		g = cd
		n = am
		h = ad
		i = ac
		j = J
		l = K
		k = 13
		goto a
	}
	an = or
	goto ba
bb:
	fk = d + 12
	fl = d + 8
	ce = d + 4
	bj = base.F64_convert_i32_s(U)
	if uint32(U-538000001) < 3392967295 {
		goto u
	}
	if base.B2i32(base.F64_le(an, bj) == 0)&base.F64_ne(an, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto u
	}
	fm = U << 2
	cf = fm - 6884477
	if cf < 0 {
		goto dX
	}
	fq = 146097
	fr = base.I32_div_u_s(cf, fq)
	fs = cf - fr*fq
	ft = fr
dY:
	hx = base.I64_extend_i32_u(fs|3) * 2939745
	cg = base.I32_wrap_i64(hx)
	l9 = base.B2i32(3598247879 < uint32(cg))
	*(*int32)(unsafe.Add(a, uint32(fk))) = base.I32_wrap_i64(int64(uint64(hx)>>32)) + ft*100 + l9
	ma = base.I32_div_u_s(cg, int32(11758980))
	fu = ma*2141 + 197913
	fv = int32(uint32(fu) >> 16)
	if 3598247879 < uint32(cg) {
		goto dZ
	}
	fw = fv
d0:
	*(*int32)(unsafe.Add(a, uint32(fl))) = fw
	mb = base.I32_div_u_s(fu&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ce))) = mb + 1
d1:
	mc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(b)))
	fy = md | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = fy
	me = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fz = me << 22
	mf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = fz | mf<<17
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fA
	ae = fy
	cm = fA
	ao = an
	cn = fz
	co = ce
	goto f
u:
	if base.F64_gt(an, bj) == 0 {
		goto d2
	}
	hc = bj
d3:
	hd = base.F64_add(hc, float64(1524))
	he = float64(365.25)
	hf = base.F64_floor(base.F64_div(base.F64_add(hd, float64(-122.1)), he))
	hg = base.F64_sub(hd, base.F64_floor(base.F64_mul(hf, he)))
	cN = base.F64_floor(base.F64_div(hg, float64(30.6001)))
	fx = base.F64_le(cN, float64(13))
	if fx != 0 {
		goto d4
	}
	hh = float64(-4715)
d5:
	*(*int32)(unsafe.Add(a, uint32(fk))) = base.I32_trunc_sat_f64_s(base.F64_add(hf, hh))
	if fx != 0 {
		goto d6
	}
	hi = float64(-13)
d7:
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.I32_trunc_sat_f64_s(base.F64_add(cN, hi))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_sub(hg, base.F64_floor(base.F64_mul(cN, float64(30.6001)))))
	goto d1
dX:
	fn = 6884476 - fm
	fo = 146097
	fp = base.I32_div_u_s(fn, fo)
	fs = fp*fo - fn + 146096
	ft = fp ^ -1
	goto dY
dZ:
	fw = fv - 12
	goto d0
d2:
	hb = base.F64_floor(base.F64_div(base.F64_add(bj, float64(-1.86721625e+06)), float64(36524.25)))
	hc = base.F64_sub(base.F64_add(hb, base.F64_convert_i32_s(U+1)), base.F64_floor(base.F64_mul(hb, float64(0.25))))
	goto d3
d4:
	hh = float64(-4716)
	goto d5
d6:
	hi = float64(-1)
	goto d7
bd:
	a2 = 0
	mh = m.G1
	if mh == 2 {
		goto d8
	}
	s = b
	fB = a2
	fC = a2
	cP = float64(0)
d9:
	mp = m.G1
	if mp == 2 {
		goto ea
	}
	fD = a2
eb:
	mw = m.G1
	if mw == 0 {
		goto ec
	}
	a4 = fB
	fG = a2
	D = fC
ed:
	my = m.G1
	if my == 0 {
		goto ee
	}
	cl = a4
ef:
	mC = m.G1
	fP = 0
	if base.B2i32(mC == fP)|base.B2i32(fD == fP) != 0 {
		goto eg
	}
	hj = cP
eh:
	mE = m.G1
	if mE == 0 {
		goto ei
	}
v:
	mK = m.G1
	if mK == 0 {
		goto ej
	}
w:
	mU = m.G1
	if mU == 1 {
		f = ch
		g = ci
		n = cO
		h = ad
		i = ac
		j = J
		l = K
		k = 14
		goto a
	}
	goto be
d8:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 20
	ml = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(a3)))
	mn = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	os = *(*float64)(unsafe.Add(a, uint32(a3)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	s = mm
	fB = mo
	fC = mn
	cP = os
	goto d9
ek:
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = 0
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 4
	mQ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(a5)+12)) = cP
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 20
	goto w
ea:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	fD = mv
	goto eb
ec:
	mx = m.G0
	fE = mx - 16
	m.G0 = fE
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = fF
	fG = fF & 4
	D = fE
	goto ed
ee:
	if fG != 0 {
		goto v
	}
	if a4&2 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 | 2
	cj = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fH = 63
	fI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aA = cj&fH - fI + int32(uint32(cj)>>12)&31*3600 + int32(uint32(cj)>>6)&fH*60
	fJ = 86400
	if 86399 < uint32(aA) {
		goto em
	}
	fK = aA
en:
	if aA < 0 {
		goto eo
	}
	ck = fK
ep:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ck
	fL = ck
	fM = fI
eq:
	mB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fN = fL + fM
	if fN < 0 {
		goto er
	}
	fO = base.B2i32(86399 < uint32(fN))
es:
	cl = mB + fO
	goto ef
el:
	mz = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fL = mA
	fM = mz
	goto eq
em:
	fK = aA - fJ
	goto en
eo:
	ck = aA + fJ
	goto ep
er:
	fO = -1
	goto es
eg:
	m.StepsLeft = c - 1
	ot = Fn472(m, s)
	a = m.M
	c = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		goto ek
	}
	hj = ot
	goto eh
ei:
	fQ = 4
	m.StepsLeft = c - 1
	Fn470(m, cl, hj, D+12, D+8, D+fQ)
	a = m.M
	c = m.StepsLeft
	mF = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = mG | fQ
	mH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = mH&131071 | mI<<22 | mJ<<17
	goto v
ej:
	m.G0 = D + 16
	goto w
bf:
	mW = *(*int32)(unsafe.Add(a, uint32(b)))
	fR = mW
	goto bg
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = fS
	a6 = int32(uint32(fS)>>22) & 15
	a7 = ae & 128
	goto bi
bj:
	if a7 != 0 {
		f9 = ae
		cR = ao
		goto bo
	}
	if ae&4 != 0 {
		bc = aB
		cT = ao
		goto g
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = mZ
	goto bk
bl:
	m.StepsLeft = c - 1
	ou = Fn469(m, b)
	a = m.M
	c = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		f = V
		g = aB
		n = ao
		h = ad
		i = a6
		j = a7
		l = K
		k = 15
		goto a
	}
	ap = ou
	goto bm
bn:
	fT = d + 12
	fU = d + 8
	fV = d + 4
	bk = base.F64_convert_i32_s(V)
	if uint32(V-538000001) < 3392967295 {
		goto x
	}
	if base.B2i32(base.F64_le(ap, bk) == 0)&base.F64_ne(ap, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto x
	}
	fW = V << 2
	cp = fW - 6884477
	if cp < 0 {
		goto et
	}
	f0 = 146097
	f1 = base.I32_div_u_s(cp, f0)
	f2 = cp - f1*f0
	f3 = f1
eu:
	hy = base.I64_extend_i32_u(f2|3) * 2939745
	cq = base.I32_wrap_i64(hy)
	m3 = base.B2i32(3598247879 < uint32(cq))
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_wrap_i64(int64(uint64(hy)>>32)) + f3*100 + m3
	m4 = base.I32_div_u_s(cq, int32(11758980))
	f4 = m4*2141 + 197913
	f5 = int32(uint32(f4) >> 16)
	if 3598247879 < uint32(cq) {
		goto ev
	}
	f6 = f5
ew:
	*(*int32)(unsafe.Add(a, uint32(fU))) = f6
	m5 = base.I32_div_u_s(f4&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(fV))) = m5 + 1
ex:
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = m7 | 4
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f8 = m8<<17 | m9<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f8
	bc = f8
	cT = ap
	goto g
x:
	if base.F64_gt(ap, bk) == 0 {
		goto ey
	}
	hl = bk
ez:
	hm = base.F64_add(hl, float64(1524))
	hn = float64(365.25)
	ho = base.F64_floor(base.F64_div(base.F64_add(hm, float64(-122.1)), hn))
	hp = base.F64_sub(hm, base.F64_floor(base.F64_mul(ho, hn)))
	cQ = base.F64_floor(base.F64_div(hp, float64(30.6001)))
	f7 = base.F64_le(cQ, float64(13))
	if f7 != 0 {
		goto eA
	}
	hq = float64(-4715)
eB:
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.I32_trunc_sat_f64_s(base.F64_add(ho, hq))
	if f7 != 0 {
		goto eC
	}
	hr = float64(-13)
eD:
	*(*int32)(unsafe.Add(a, uint32(fU))) = base.I32_trunc_sat_f64_s(base.F64_add(cQ, hr))
	*(*int32)(unsafe.Add(a, uint32(fV))) = base.I32_trunc_sat_f64_s(base.F64_sub(hp, base.F64_floor(base.F64_mul(cQ, float64(30.6001)))))
	goto ex
et:
	fX = 6884476 - fW
	fY = 146097
	fZ = base.I32_div_u_s(fX, fY)
	f2 = fZ*fY - fX + 146096
	f3 = fZ ^ -1
	goto eu
ev:
	f6 = f5 - 12
	goto ew
ey:
	hk = base.F64_floor(base.F64_div(base.F64_add(bk, float64(-1.86721625e+06)), float64(36524.25)))
	hl = base.F64_sub(base.F64_add(hk, base.F64_convert_i32_s(V+1)), base.F64_floor(base.F64_mul(hk, float64(0.25))))
	goto ez
eA:
	hq = float64(-4716)
	goto eB
eC:
	hr = float64(-1)
	goto eD
bp:
	a8 = 0
	nb = m.G1
	if nb == 2 {
		goto eE
	}
	t = b
	ga = a8
	gb = a8
	cS = float64(0)
eF:
	nj = m.G1
	if nj == 2 {
		goto eG
	}
	gc = a8
eH:
	nq = m.G1
	if nq == 0 {
		goto eI
	}
	ba = ga
	gf = a8
	E = gb
eJ:
	ns = m.G1
	if ns == 0 {
		goto eK
	}
	ct = ba
eL:
	nw = m.G1
	gp = 0
	if base.B2i32(nw == gp)|base.B2i32(gc == gp) != 0 {
		goto eM
	}
	hs = cS
eN:
	ny = m.G1
	if ny == 0 {
		goto eO
	}
y:
	nE = m.G1
	if nE == 0 {
		goto eP
	}
z:
	nO = m.G1
	if nO == 1 {
		f = f9
		g = aB
		n = cR
		h = ad
		i = a6
		j = a7
		l = K
		k = 16
		goto a
	}
	goto bq
eE:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 20
	nf = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(a9)))
	nh = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ov = *(*float64)(unsafe.Add(a, uint32(a9)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	t = ng
	ga = ni
	gb = nh
	cS = ov
	goto eF
eQ:
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = 0
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 4
	nK = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = t
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = E
	*(*float64)(unsafe.Add(a, uint32(bb)+12)) = cS
	nL = m.G2
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = nN + 20
	goto z
eG:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	gc = np
	goto eH
eI:
	nr = m.G0
	gd = nr - 16
	m.G0 = gd
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = ge
	gf = ge & 4
	E = gd
	goto eJ
eK:
	if gf != 0 {
		goto y
	}
	if ba&2 != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ba | 2
	cr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gg = 63
	gh = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aC = cr&gg - gh + int32(uint32(cr)>>12)&31*3600 + int32(uint32(cr)>>6)&gg*60
	gi = 86400
	if 86399 < uint32(aC) {
		goto eS
	}
	gj = aC
eT:
	if aC < 0 {
		goto eU
	}
	cs = gj
eV:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cs
	gk = cs
	gl = gh
eW:
	nv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gm = gk + gl
	if gm < 0 {
		goto eX
	}
	gn = base.B2i32(86399 < uint32(gm))
eY:
	ct = nv + gn
	goto eL
eR:
	nt = *(*int32)(unsafe.Add(a, uint32(t)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	gk = nu
	gl = nt
	goto eW
eS:
	gj = aC - gi
	goto eT
eU:
	cs = aC + gi
	goto eV
eX:
	gn = -1
	goto eY
eM:
	m.StepsLeft = c - 1
	ow = Fn472(m, t)
	a = m.M
	c = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		goto eQ
	}
	hs = ow
	goto eN
eO:
	gq = 4
	m.StepsLeft = c - 1
	Fn470(m, ct, hs, E+12, E+8, E+gq)
	a = m.M
	c = m.StepsLeft
	nz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = nA | gq
	nB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = nB&131071 | nC<<22 | nD<<17
	goto y
eP:
	m.G0 = E + 16
	goto z
br:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gr = nQ
	goto bs
bt:
	nS = *(*int32)(unsafe.Add(a, uint32(base.B2i32(ad&3 == 0)*52+a6<<2)+uint32(_consts[7])))
	cx = nS + int32(uint32(bc)>>17)&31
	goto h
bv:
	gx = b
	goto bC
bw:
	bd = 1
eZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	nV = Fn494(m, cv, 1, bd, bl, F+28, F+24, F+12, F+8)
	a = m.M
	c = m.StepsLeft
	if nV == 0 {
		goto e0
	}
e1:
	nW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gw = nW
	goto bB
e0:
	if bd != 30 {
		bd = bd + 1
		goto eZ
	}
	goto e1
bx:
	nX = base.I32_div_u_s(0-cv, int32(100))
	cw = nX ^ -1
	goto by
bz:
	gv = gt >> (uint(gu) % 32)
	goto bA
bD:
	m.G0 = d + 16
	m.StepsLeft = c
	return cx
}
func Fn922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, ap, aq, ar, as, at, au, aY, c, F, av, aw, d, ax, ay int32
	var e, az, f, aA, aB, g, h, aC, i, j, aD, k, l, aE, n, o int32
	var aF, G, H, aG, aH, p, b, aZ, q, a0, I, aI, r, aJ, s, aK int32
	var t, aL, u, v, w, x, y, z, A, B, C, D, E, aM, aN, a1 int32
	var aO, J, aP, K, aQ, L, aR, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aS, aa, aT, ab, aU, ac, aV, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, aW, aX int32
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 7
	d = base.I32_rotl(aq+(aY+(c&(F^av)^av))-680876936, aw) + c
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 12
	e = base.I32_rotl(at+av+((c^F)&d^F)-389564586, ay) + d
	az = 17
	f = base.I32_rotl(F+ax+(e&(d^c)^c)+606105819, az) + e
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 22
	g = base.I32_rotl(c+aA+((d^e)&f^d)-1044525330, aB) + f
	h = base.I32_rotl(an+d+((f^e)&g^e)-176418897, aw) + g
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = base.I32_rotl(e+au+((g^f)&h^f)+1200080426, ay) + h
	j = base.I32_rotl(aC+f+(i&(g^h)^g)-1473231341, az) + i
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rotl(aD+g+((i^h)&j^h)-45705983, aB) + j
	l = base.I32_rotl(ao+h+((j^i)&k^i)+1770035416, aw) + k
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	n = base.I32_rotl(i+ar+((k^j)&l^j)-1958414417, ay) + l
	o = base.I32_rotl(aE+j+(n&(k^l)^k)-42063, az) + n
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	G = base.I32_rotl(aF+k+((n^l)&o^l)-1990404162, aB) + o
	H = base.I32_rotl(ap+l+((o^n)&G^n)+1804603682, aw) + G
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = base.I32_rotl(n+as+((G^o)&H^o)-40341101, ay) + H
	b = -1
	aZ = p ^ b
	q = base.I32_rotl(aH+o+(p&H|G&aZ)-1502002290, az) + p
	a0 = q ^ b
	I = base.I32_rotl(aG+G+(q&p|H&a0)+1236535329, aB) + q
	aI = 5
	r = base.I32_rotl(at+H+(I&p|q&aZ)-165796510, aI) + I
	aJ = 9
	s = base.I32_rotl(p+aC+(q&r|I&a0)-1069501632, aJ) + r
	aK = 14
	t = base.I32_rotl(q+aF+((s^r)&I^r)+643717713, aK) + s
	aL = 20
	u = base.I32_rotl(I+aq+((t^s)&r^s)-373897302, aL) + t
	v = base.I32_rotl(au+r+((u^t)&s^t)-701558691, aI) + u
	w = base.I32_rotl(s+aE+((u^v)&t^u)+38016083, aJ) + v
	x = base.I32_rotl(t+aG+((w^v)&u^v)-660478335, aK) + w
	y = base.I32_rotl(u+an+((x^w)&v^w)-405537848, aL) + x
	z = base.I32_rotl(ar+v+((y^x)&w^x)+568446438, aI) + y
	A = base.I32_rotl(w+aH+((y^z)&x^y)-1019803690, aJ) + z
	B = base.I32_rotl(x+aA+((A^z)&y^z)-187363961, aK) + A
	C = base.I32_rotl(y+ao+((B^A)&z^A)+1163531501, aL) + B
	D = base.I32_rotl(as+z+((C^B)&A^B)-1444681467, aI) + C
	E = base.I32_rotl(A+ax+((C^D)&B^C)-51403784, aJ) + D
	aM = base.I32_rotl(B+aD+((E^D)&C^D)+1735328473, aK) + E
	aN = base.I32_rotl(C+ap+((aM^E)&D^E)-1926607734, aL) + aM
	a1 = aN ^ aM
	aO = 4
	J = base.I32_rotl(au+D+(a1^E)-378558, aO) + aN
	aP = 11
	K = base.I32_rotl(E+ao+(J^a1)-2022574463, aP) + J
	aQ = 16
	L = base.I32_rotl(aM+aF+(K^(J^aN))+1839030562, aQ) + K
	aR = 23
	N = base.I32_rotl(aN+aH+(K^J^L)-35309556, aR) + L
	O = base.I32_rotl(at+J+(L^K^N)-1530992060, aO) + N
	P = base.I32_rotl(K+an+(N^L^O)+1272893353, aP) + O
	Q = base.I32_rotl(L+aD+(P^(N^O))-155497632, aQ) + P
	R = base.I32_rotl(N+aE+(P^O^Q)-1094730640, aR) + Q
	S = base.I32_rotl(as+O+(Q^P^R)+681279174, aO) + R
	T = base.I32_rotl(P+aq+(R^Q^S)-358537222, aP) + S
	U = base.I32_rotl(Q+aA+(T^(R^S))-722521979, aQ) + T
	V = base.I32_rotl(R+aC+(T^S^U)+76029189, aR) + U
	W = base.I32_rotl(ar+S+(U^T^V)-640364487, aO) + V
	X = base.I32_rotl(T+ap+(V^U^W)-421815835, aP) + W
	Y = base.I32_rotl(U+aG+(V^W^X)+530742520, aQ) + X
	Z = base.I32_rotl(V+ax+(X^W^Y)-995338651, aR) + Y
	aS = 6
	aa = base.I32_rotl(aq+W+(Z|(X^b)^Y)-198630844, aS) + Z
	aT = 10
	ab = base.I32_rotl(X+aD+(aa|(Y^b)^Z)+1126891415, aT) + aa
	aU = 15
	ac = base.I32_rotl(Y+aH+(ab|(Z^b)^aa)-1416354905, aU) + ab
	aV = 21
	ad = base.I32_rotl(Z+au+(ac|(aa^b)^ab)-57434055, aV) + ac
	ae = base.I32_rotl(ap+aa+(ad|(ab^b)^ac)+1700485571, aS) + ad
	af = base.I32_rotl(ab+aA+(ae|(ac^b)^ad)-1894986606, aT) + ae
	ag = base.I32_rotl(ac+aE+(af|(ad^b)^ae)-1051523, aU) + af
	ah = base.I32_rotl(ad+at+(ag|(ae^b)^af)-2054922799, aV) + ag
	ai = base.I32_rotl(ao+ae+(ah|(af^b)^ag)+1873313359, aS) + ah
	aj = base.I32_rotl(af+aG+(ai|(ag^b)^ah)-30611744, aT) + ai
	ak = base.I32_rotl(ag+aC+(aj|(ah^b)^ai)-1560198380, aU) + aj
	al = base.I32_rotl(ah+as+(ak|(ai^b)^aj)+1309151649, aV) + ak
	am = base.I32_rotl(an+ai+(al|(aj^b)^ak)-145523070, aS) + al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + aY
	aW = base.I32_rotl(aj+aF+(am|(ak^b)^al)-1120210379, aT) + am
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + aW
	aX = base.I32_rotl(ak+ax+(aW|(al^b)^am)+718787259, aU) + aW
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F + aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + c + base.I32_rotl(al+ar+(aX|(am^b)^aW)-343485551, aV)
	return
}
func Fn1336(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ds, dt, du, dv, dw, al, dx, dy, dz, d, a9, ba, dA, dB, dC int32
	var dD, dE, dF, dG, am, dH, dI, bb, dJ, bc, z, bd, o, dK, f, dL int32
	var A, dM, B, dN, be, C, dO, an, j, bf, bg, bh, bi, ao, bj, bk int32
	var bl, ap, bm, bn, dP, p, q, bo, bp, aq, D, E, dQ, dR, dS, dT int32
	var ar, as, bq, br, bs, at, bt, dU, bu, bv, bw, e, au, i, dV, F int32
	var dW, G, dX, bx, H, dY, av, k, by, bz, bA, bB, aw, bC, bD, bE int32
	var ax, bF, bG, dZ, r, s, bH, bI, ay, I, J, d0, d1, d2, d3, az int32
	var aA, bJ, bK, bL, aB, bM, d4, bN, bO, bP, g, d5, K, d6, L, d7 int32
	var bQ, N, d8, aC, l, bR, bS, bT, bU, aD, bV, bW, bX, aE, bY, bZ int32
	var d9, t, u, b0, b1, aF, O, P, ea, eb, ec, ed, aG, aH, b2, b3 int32
	var b4, aI, b5, ee, b6, b7, b8, h, ef, Q, eg, R, eh, b9, S, ei int32
	var aJ, n, ca, cb, cc, cd, aK, ce, cf, cg, aL, ch, ci, ej, v, w int32
	var cj, ck, aM, T, U, ek, el, em, en, aN, aO, cl, cm, cn, aP, co int32
	var eo, cp, cq, cr, cs, V, ct, cu, cv, aQ, W, X, ep, eq, er, es int32
	var aR, aS, cw, cx, cy, aT, cz, et, cA, cB, cC, cD, Y, cE, cF, cG int32
	var aU, Z, aa, eu, ev, ew, ex, aV, aW, cH, cI, cJ, aX, cK, ey, cL int32
	var cM, cN, cO, ab, cP, cQ, cR, aY, ac, ad, ez, eA, eB, eC, aZ, a0 int32
	var cS, cT, cU, a1, cV, eD, cW, cX, cY, eE, cZ, ae, c0, c1, c2, a2 int32
	var af, ag, eF, eG, eH, eI, a3, a4, c3, c4, c5, a5, c6, eJ, c7, c8 int32
	var c9, eK, eL, da, a6, eM, eN, eO, eP, eQ, db, eR, eS, dc, dd, eT int32
	var eU, eV, eW, eX, eY, eZ, de, e0, e1, df, e2, ah, x, e3, e4, dg int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, dh, fe, ff, fg, di, fh, ai int32
	var fi, fj, fk, fl, fm, fn, fo, dj, fp, fq, a7, aj, fr, fs, ft, fu int32
	var fv, fw, fx, dk, fy, fz, dl, fA, dm, fB, fC, fD, fE, fF, fG, fH int32
	var fI, dn, fJ, fK, fL, do, fM, fN, ak, fO, dp, c, fP, dq, dr, fQ int32
	var fR, fS, fT, fU, fV, a8, fW, fX, fY int32
	y = 0
	ds = m.G1
	if ds == 2 {
		goto m
	}
	d = l0
	a9 = y
	ba = y
n:
	dA = m.G1
	if dA == 2 {
		goto o
	}
	am = y
p:
	dH = m.G1
	if dH == 0 {
		goto q
	}
	z = a9
	bd = y
	o = ba
r:
	dK = m.G1
	if dK == 0 {
		goto s
	}
t:
	eL = m.G1
	da = 0
	if base.B2i32(eL == da)|base.B2i32(am == da) != 0 {
		goto u
	}
	ai = d
v:
	fi = m.G1
	if fi == 0 {
		goto w
	}
x:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(am == 1) != 0 {
		goto y
	}
z:
	fN = m.G1
	if fN == 0 {
		goto A
	}
	ak = ai
j:
	fO = m.G1
	if fO != 0 {
		goto B
	}
	dp = 177621
C:
	c = dp
a:
	fP = m.G1
	if fP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	dy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = dx
	a9 = dz
	ba = dy
	goto n
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = dr
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dq
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = o
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	m.StepsLeft = b
	return 0
o:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	am = dG
	goto p
q:
	dI = m.G0
	bb = dI - 16
	m.G0 = bb
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = int32(uint32(dJ)>>8) & 127
	z = bc
	bd = bc - 59
	o = bb
	goto r
s:
	switch bd {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	case 9:
		goto J
	case 42:
		goto K
	case 50:
		goto L
	case 51:
		goto M
	case 52:
		goto N
	}
	goto t
N:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = eK
	goto a
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if ae == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c1 = ae & 3
	if uint32(ae) < 4 {
		goto P
	}
	c2 = 5381
	a2 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 33
	ag = a2 + c0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	a3 = eG + (eH+((c2*af+eF)*af+eI)*af)*af
	a4 = a2 + 4
	if ae&-4 != a4 {
		c2 = a3
		a2 = a4
		goto Q
	}
	if c1 == 0 {
		c = a3
		goto a
	}
	c3 = a3
	c4 = a4
R:
	c5 = c3
	a5 = c4 + c0
	c6 = c1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	c7 = eJ + c5*33
	c8 = 1
	c9 = c6 - c8
	if c9 != 0 {
		c5 = c7
		a5 = a5 + c8
		c6 = c9
		goto S
	}
	c = c7
	goto a
L:
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = eE
	goto a
J:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if ab == 0 {
		goto T
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = ab & 3
	if uint32(ab) < 4 {
		goto U
	}
	cR = 5381
	aY = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 33
	ad = aY + cP
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	aZ = eA + (eB+((cR*ac+ez)*ac+eC)*ac)*ac
	a0 = aY + 4
	if ab&-4 != a0 {
		cR = aZ
		aY = a0
		goto V
	}
	if cQ == 0 {
		c = aZ
		goto a
	}
	cS = aZ
	cT = a0
W:
	cU = cS
	a1 = cT + cP
	cV = cQ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cW = eD + cU*33
	cX = 1
	cY = cV - cX
	if cY != 0 {
		cU = cW
		a1 = a1 + cX
		cV = cY
		goto X
	}
	c = cW
	goto a
K:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if Y == 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = Y & 3
	if uint32(Y) < 4 {
		goto Z
	}
	cG = 5381
	aU = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 33
	aa = aU + cE
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	aV = ev + (ew+((cG*Z+eu)*Z+ex)*Z)*Z
	aW = aU + 4
	if Y&-4 != aW {
		cG = aV
		aU = aW
		goto aa
	}
	if cF == 0 {
		c = aV
		goto a
	}
	cH = aV
	cI = aW
ab:
	cJ = cH
	aX = cI + cE
	cK = cF
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cL = ey + cJ*33
	cM = 1
	cN = cK - cM
	if cN != 0 {
		cJ = cL
		aX = aX + cM
		cK = cN
		goto ac
	}
	c = cL
	goto a
I:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if V == 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = V & 3
	if uint32(V) < 4 {
		goto ae
	}
	cv = 5381
	aQ = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 33
	X = aQ + ct
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	aR = eq + (er+((cv*W+ep)*W+es)*W)*W
	aS = aQ + 4
	if V&-4 != aS {
		cv = aR
		aQ = aS
		goto af
	}
	if cu == 0 {
		c = aR
		goto a
	}
	cw = aR
	cx = aS
ag:
	cy = cw
	aT = cx + ct
	cz = cu
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cA = et + cy*33
	cB = 1
	cC = cz - cB
	if cC != 0 {
		cy = cA
		aT = aT + cB
		cz = cC
		goto ah
	}
	c = cA
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h&3 == 0 {
		n = h
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ef == 0 {
		goto ai
	}
	Q = h + 1
	if Q&3 == 0 {
		n = Q
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eg == 0 {
		v = Q
		goto c
	}
	R = h + 2
	if R&3 == 0 {
		n = R
		goto b
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eh == 0 {
		v = R
		goto c
	}
	b9 = 3
	S = h + b9
	if S&b9 == 0 {
		n = S
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ei == 0 {
		v = S
		goto c
	}
	aJ = h + 4
	if aJ&3 != 0 {
		v = aJ
		goto c
	}
	n = aJ
b:
	ca = n - 5
	cb = n - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	aK = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = aK
		goto aj
	}
	cg = cd
	aL = aK
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if ej != 0 {
		cg = ci
		aL = aL + ch
		goto ak
	}
	v = ci
c:
	w = v - h
al:
	if w == 0 {
		goto am
	}
	cj = w & 3
	if uint32(w) < 4 {
		goto an
	}
	ck = 5381
	aM = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 33
	U = aM + h
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	aN = el + (em+((ck*T+ek)*T+en)*T)*T
	aO = aM + 4
	if w&-4 != aO {
		ck = aN
		aM = aO
		goto ao
	}
	if cj == 0 {
		c = aN
		goto a
	}
	cl = aN
	cm = aO
ap:
	cn = cl
	aP = cm + h
	co = cj
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cp = eo + cn*33
	cq = 1
	cr = co - cq
	if cr != 0 {
		cn = cp
		aP = aP + cq
		co = cr
		goto aq
	}
	c = cp
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g&3 == 0 {
		l = g
		goto d
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d5 == 0 {
		goto ar
	}
	K = g + 1
	if K&3 == 0 {
		l = K
		goto d
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if d6 == 0 {
		t = K
		goto e
	}
	L = g + 2
	if L&3 == 0 {
		l = L
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d7 == 0 {
		t = L
		goto e
	}
	bQ = 3
	N = g + bQ
	if N&bQ == 0 {
		l = N
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if d8 == 0 {
		t = N
		goto e
	}
	aC = g + 4
	if aC&3 != 0 {
		t = aC
		goto e
	}
	l = aC
d:
	bR = l - 5
	bS = l - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 4
	bU = bR + bT
	aD = bS + bT
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = -2139062144
	if (16843008-bV|bV)&bW == bW {
		bR = bU
		bS = aD
		goto as
	}
	bX = bU
	aE = aD
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 1
	bZ = bX + bY
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if d9 != 0 {
		bX = bZ
		aE = aE + bY
		goto at
	}
	t = bZ
e:
	u = t - g
au:
	if u == 0 {
		goto av
	}
	b0 = u & 3
	if uint32(u) < 4 {
		goto aw
	}
	b1 = 5381
	aF = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 33
	P = aF + g
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	aG = eb + (ec+((b1*O+ea)*O+ed)*O)*O
	aH = aF + 4
	if u&-4 != aH {
		b1 = aG
		aF = aH
		goto ax
	}
	if b0 == 0 {
		c = aG
		goto a
	}
	b2 = aG
	b3 = aH
ay:
	b4 = b2
	aI = b3 + g
	b5 = b0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = ee + b4*33
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		b4 = b6
		aI = aI + b7
		b5 = b8
		goto az
	}
	c = b6
	goto a
F:
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	au = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if i == 0 {
		ak = i
		goto j
	}
	if i == 69 {
		ak = i
		goto j
	}
	if i == 101 {
		ak = i
		goto j
	}
	if 8 < uint32((i-49)&255) {
		au = au + 1
		goto aA
	}
	if e&3 == 0 {
		k = e
		goto f
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dV == 0 {
		goto aB
	}
	F = e + 1
	if F&3 == 0 {
		k = F
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dW == 0 {
		r = F
		goto g
	}
	G = e + 2
	if G&3 == 0 {
		k = G
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dX == 0 {
		r = G
		goto g
	}
	bx = 3
	H = e + bx
	if H&bx == 0 {
		k = H
		goto f
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		r = H
		goto g
	}
	av = e + 4
	if av&3 != 0 {
		r = av
		goto g
	}
	k = av
f:
	by = k - 5
	bz = k - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 4
	bB = by + bA
	aw = bz + bA
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = aw
		goto aC
	}
	bE = bB
	ax = aw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	bG = bE + bF
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dZ != 0 {
		bE = bG
		ax = ax + bF
		goto aD
	}
	r = bG
g:
	s = r - e
aE:
	if s == 0 {
		goto aF
	}
	bH = s & 3
	if uint32(s) < 4 {
		goto aG
	}
	bI = 5381
	ay = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 33
	J = ay + e
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	az = d1 + (d2+((bI*I+d0)*I+d3)*I)*I
	aA = ay + 4
	if s&-4 != aA {
		bI = az
		ay = aA
		goto aH
	}
	if bH == 0 {
		c = az
		goto a
	}
	bJ = az
	bK = aA
aI:
	bL = bJ
	aB = bK + e
	bM = bH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bN = d4 + bL*33
	bO = 1
	bP = bM - bO
	if bP != 0 {
		bL = bN
		aB = aB + bO
		bM = bP
		goto aJ
	}
	c = bN
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if f&3 == 0 {
		j = f
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dL == 0 {
		goto aK
	}
	A = f + 1
	if A&3 == 0 {
		j = A
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dM == 0 {
		p = A
		goto i
	}
	B = f + 2
	if B&3 == 0 {
		j = B
		goto h
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dN == 0 {
		p = B
		goto i
	}
	be = 3
	C = f + be
	if C&be == 0 {
		j = C
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dO == 0 {
		p = C
		goto i
	}
	an = f + 4
	if an&3 != 0 {
		p = an
		goto i
	}
	j = an
h:
	bf = j - 5
	bg = j - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 4
	bi = bf + bh
	ao = bg + bh
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = ao
		goto aL
	}
	bl = bi
	ap = ao
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 1
	bn = bl + bm
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dP != 0 {
		bl = bn
		ap = ap + bm
		goto aM
	}
	p = bn
i:
	q = p - f
aN:
	if q == 0 {
		goto aO
	}
	bo = q & 3
	if uint32(q) < 4 {
		goto aP
	}
	bp = 5381
	aq = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 33
	E = aq + f
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	ar = dR + (dS+((bp*D+dQ)*D+dT)*D)*D
	as = aq + 4
	if q&-4 != as {
		bp = ar
		aq = as
		goto aQ
	}
	if bo == 0 {
		c = ar
		goto a
	}
	bq = ar
	br = as
aR:
	bs = bq
	at = br + f
	bt = bo
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = dU + bs*33
	bv = 1
	bw = bt - bv
	if bw != 0 {
		bs = bu
		at = at + bv
		bt = bw
		goto aS
	}
	c = bu
	goto a
aK:
	q = 0
	goto aN
aO:
	c = 5381
	goto a
aP:
	bq = 5381
	br = 0
	goto aR
aB:
	s = 0
	goto aE
aF:
	c = 5381
	goto a
aG:
	bJ = 5381
	bK = 0
	goto aI
ar:
	u = 0
	goto au
av:
	c = 5381
	goto a
aw:
	b2 = 5381
	b3 = 0
	goto ay
ai:
	w = 0
	goto al
am:
	c = 5381
	goto a
an:
	cl = 5381
	cm = 0
	goto ap
ad:
	c = 5381
	goto a
ae:
	cw = 5381
	cx = 0
	goto ag
Y:
	c = 5381
	goto a
Z:
	cH = 5381
	cI = 0
	goto ab
T:
	c = 5381
	goto a
U:
	cS = 5381
	cT = 0
	goto W
O:
	c = 5381
	goto a
P:
	c3 = 5381
	c4 = 0
	goto R
u:
	a6 = 0
	eM = m.G1
	if eM == 2 {
		goto aT
	}
	dc = a6
	dd = a6
aU:
	eT = m.G1
	if eT == 2 {
		goto aV
	}
	de = a6
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	ah = dc
	x = dd
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
a0:
	e4 = m.G1
	dg = 0
	if base.B2i32(e4 == dg)|base.B2i32(de == dg) != 0 {
		goto a1
	}
a2:
	e6 = m.G1
	if e6 == 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		dq = d
		dr = 0
		goto k
	}
	ai = di
	goto v
aT:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(db)))
	eS = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = eS
	dd = eR
	goto aU
a6:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = x
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = ah
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	di = 0
	goto l
aV:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	de = eZ
	goto aW
aX:
	e1 = m.G0
	df = e1 - 16
	m.G0 = df
	m.StepsLeft = b - 1
	e2 = Fn7303(m, z)
	a = m.M
	b = m.StepsLeft
	ah = e2
	x = df
	goto aY
aZ:
	if ah != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5009(m, 16908138, x)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto a6
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = x + 16
	di = ah
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	goto x
y:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	a7 = 16818485
	aj = o
a8:
	fr = m.G1
	if fr == 2 {
		goto a9
	}
	dk = 0
ba:
	fy = m.G1
	if fy == 0 {
		goto bb
	}
bc:
	fA = m.G1
	dm = 0
	if base.B2i32(fA == dm)|base.B2i32(dk == dm) != 0 {
		goto bd
	}
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
bg:
	do = 1
	fM = m.G1
	if fM == do {
		dq = ai
		dr = do
		goto k
	}
	goto z
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(dj)))
	fq = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a7 = fp
	aj = fq
	goto a8
bh:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a7
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto bg
a9:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	dk = fx
	goto ba
bb:
	fz = m.G0
	dl = fz - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aj
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5007(m, a7, aj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = ak
	goto C
D:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, em, en, eo, ep, eq, B, er, es, et, eu, ev, ew, ex, ey, c int32
	var Y, bm, bn, aH, cv, Z, aa, ez, eA, eB, eC, eD, eE, eF, f, eG int32
	var eH, P, eI, cw, ab, aI, eJ, cx, cy, cz, eK, eL, cA, ac, eM, eN int32
	var eO, eP, eQ, ad, eR, eS, eT, eU, eV, g, cB, cC, cD, cE, eW, eX int32
	var eY, eZ, e0, e1, e2, bo, e3, aJ, aK, J, bp, cF, e4, cG, bq, e5 int32
	var ae, aL, af, Q, e6, br, bs, ag, e7, cH, e8, e9, ah, fa, cI, cJ int32
	var cK, aM, fb, cL, bt, fc, fd, cM, fe, bu, ff, cN, cO, cP, cQ, fg int32
	var fh, fi, fj, fk, fl, ai, fm, fn, fo, bv, fp, cR, cS, cT, bw, fq int32
	var bx, by, aN, fr, fs, cU, ft, aO, fu, fv, aP, cV, aQ, cW, aj, aR int32
	var ak, al, aS, fw, aT, fx, fy, aU, fz, aV, aW, fA, cX, fB, fC, aX int32
	var fD, R, cY, cZ, fE, C, fF, aY, fG, fH, c0, bz, fI, bA, fJ, fK int32
	var fL, fM, bB, bC, bD, bE, bF, bG, fN, c1, fO, fP, fQ, fR, fS, c2 int32
	var fT, fU, bH, aZ, fV, fW, fX, fY, fZ, f0, f1, c3, f2, f3, c4, f4 int32
	var c5, f5, f6, f7, f8, f9, ga, gb, gc, c6, gd, ge, gf, gg, gh, c7 int32
	var c8, c9, da, db, dc, y, bI, dd, de, s, df, t, gi, dg, dh, di int32
	var gj, e, h, am, K, gk, dj, dk, gl, gm, i, a0, gn, gp, dl, dm int32
	var gq, gr, S, gs, bJ, gt, gu, gv, gw, gx, bK, gy, gz, gA, bL, dn int32
	var bM, gB, gC, gD, gE, gF, gG, gH, a1, gI, gJ, an, a2, bN, gK, do int32
	var dp, gL, gM, ao, gN, a3, gO, bO, bP, gP, dq, gQ, gR, L, gS, gT int32
	var gU, gV, gW, bQ, gX, bR, bS, bT, gY, gZ, g0, g1, g2, g3, bU, g4 int32
	var g5, g6, dr, g7, a4, g8, g9, ap, ha, hb, hc, bV, hd, N, aq, ar int32
	var he, hf, hg, as, at, hh, hi, hj, bW, hk, au, bX, bY, hl, bZ, hm int32
	var ds, hn, ho, a5, hp, T, dt, du, hq, D, hr, a6, hs, ht, dv, b0 int32
	var hu, b1, hv, hw, hx, hy, b2, b3, b4, b5, b6, hz, dw, hA, hB, hC int32
	var hD, hE, dx, hF, hG, b7, a7, hH, hI, hJ, hK, hL, hM, hN, dy, hO int32
	var hP, dz, hQ, dA, hR, hS, hT, hU, hV, hW, hX, hY, dB, hZ, h0, h1 int32
	var h2, h3, b8, a8, dC, dD, b9, ca, cb, h4, h5, h6, a9, ba, h7, h8 int32
	var h9, dE, u, E, av, aw, v, w, z, ia, bb, ib, cc, ic, id, ax int32
	var ay, U, ie, dF, ig, ih, ii, dG, cd, ij, ik, dH, O, il, dI, az int32
	var dJ, im, dK, in, io, bc, ip, V, dL, dM, iq, F, ir, bd, is, it int32
	var dN, ce, iu, cf, iv, iw, ix, iy, cg, ch, ci, cj, ck, cl, iz, dO int32
	var iA, iB, iC, iD, iE, dP, iF, iG, cm, be, iH, iI, iJ, iK, iL, iM int32
	var iN, dQ, iO, iP, dR, iQ, dS, iR, iS, iT, iU, iV, iW, iX, iY, dT int32
	var iZ, i0, i1, i2, i3, W, X, cn, bf, bg, bh, i4, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, i5, aA, bi, bj, aB, aC, aD, aE, i6, i7, i8, aF int32
	var i9, d2, d3, co, d4, x, cp, cq, d5, d6, ja, bk, jb, d7, jc, jd int32
	var cr, je, d8, aG, d9, A, jf, cs, jg, ea, jh, ct, ji, jj, jk, jl int32
	var eb, ec, ed, ee, ef, jm, eg, jn, jo, jp, jq, jr, eh, js, jt, cu int32
	var bl, ju, jv, jw, jx, jy, jz, jA, ei, jB, jC, ej, jD, ek, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, el, jM, jN, jO, jP, jQ, d, jR, G, jS int32
	var j, k, l, n, o, p, q, r, jT, jU, jV, jW, jX, jY, H, jZ int32
	var j0, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int64
	_, _, _, _, _, _, _, _ = fB, fI, hn, hu, in, iu, jc, jh
	I = 0
	em = m.G1
	if em == 2 {
		goto n
	}
	c = l0
	Y = l1
	bm = I
	bn = I
	aH = I
	cv = I
	Z = I
	aa = I
o:
	ez = m.G1
	if ez == 2 {
		goto p
	}
	f = I
q:
	eG = m.G1
	if eG == 0 {
		goto r
	}
	P = cv
s:
	eI = m.G1
	if eI == 0 {
		goto t
	}
	ab = bm
	aI = bn
u:
	eJ = m.G1
	if eJ|aI == 0 {
		goto v
	}
	eL = m.G1
	cA = 0
	if base.B2i32(eL == cA)|base.B2i32(f == cA) != 0 {
		goto w
	}
	cR = ab
x:
	cS = aI
	cT = aH
	bw = cR
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
A:
	bx = bw
	by = cS
	aN = cT
B:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	aO = by
D:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto E
	}
	aP = base.B2i32(aO < 0)
F:
	if aP != 0 {
		goto G
	}
	cV = 1
H:
	if cV != 0 {
		goto I
	}
	co = Y
	d4 = aP
	x = aO
	cp = aN
	cq = P
	d5 = Z
	d6 = aa
J:
	ja = m.G1
	if ja == 0 {
		goto K
	}
	eb = co
	ec = d4
	ed = cp
	ee = cq
	ef = d5
L:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(f == 11) != 0 {
		goto M
	}
N:
	jQ = m.G1
	if jQ == 0 {
		goto O
	}
	d = x
a:
	jR = m.G1
	if jR == 0 {
		goto P
	}
	G = d
c:
	jS = m.G1
	if jS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	es = *(*int32)(unsafe.Add(a, uint32(B)+8))
	et = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(B)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = er
	Y = ey
	bm = es
	bn = et
	aH = eu
	cv = ev
	Z = ew
	aa = ex
	goto o
b:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = r
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = q
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 32
	m.StepsLeft = b
	return 0
p:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	f = eF
	goto q
r:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	P = eH
	goto s
t:
	if P != 0 {
		bx = bm
		by = bn
		aN = aH
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 128
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = cw
	aI = base.B2i32(cw == 0)
	goto u
v:
	cx = base.I32_ctz(ab)
	cy = base.I32_rotl(int32(-2), cx)
	*(*int32)(unsafe.Add(a, _consts[8])) = cy & ab
	cz = cx << 12
	eK = *(*int32)(unsafe.Add(a, _consts[9]))
	cS = cz
	cT = cy
	bw = cz + eK
	goto y
w:
	ac = 0
	eM = m.G1
	if eM == 2 {
		goto R
	}
	g = 20090820
	cB = ac
	cC = ac
	cD = ac
	cE = ac
S:
	eW = m.G1
	if eW == 2 {
		goto T
	}
	bo = ac
U:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	ae = cB
	aL = cC
	af = cD
	Q = cE
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	bs = ae
	ag = aL
Y:
	e7 = m.G1
	cH = 0
	if base.B2i32(e7 == cH)|base.B2i32(bo == cH) != 0 {
		goto Z
	}
	ah = bs
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	cI = af
ac:
	cJ = ah
	cK = ag
	aM = cI
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
	bt = cJ
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bo == 1) != 0 {
		goto ag
	}
	bu = bt
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fp = m.G1
	if fp == 1 {
		j = Y
		k = ab
		l = aI
		n = aH
		o = P
		p = Z
		q = aa
		r = 0
		goto b
	}
	cR = bv
	goto x
R:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = eR
	cB = eV
	cC = eS
	cD = eT
	cE = eU
	goto S
h:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = Q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	bv = 0
	goto f
T:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bo = e2
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aJ != aK {
		goto aj
	}
	bq = aJ
ak:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = bq
	aL = base.B2i32(e5 != bq)
	af = aK
	Q = aJ
	goto W
aj:
	J = aJ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bp != 0 {
		goto am
	}
	cG = J + 8
	if aK != cG {
		J = cG
		goto al
	}
	bq = aK
	goto ak
am:
	cF = base.I32_ctz(bp)
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_rotl(int32(-2), cF) & bp
	e4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	j2 = *(*int64)(unsafe.Add(a, uint32(g)))
	j3 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g))) = j3
	*(*int64)(unsafe.Add(a, uint32(J))) = j2
	bv = e4 + cF<<12
	goto f
X:
	if aL != 0 {
		cJ = ae
		cK = aL
		aM = af
		goto ad
	}
	if ae == Q {
		goto an
	}
	br = int32(uint32(ae-Q) >> 2)
ao:
	bs = br
	ag = br << 3
	goto Y
an:
	br = 8
	goto ao
Z:
	m.StepsLeft = b - 1
	e8 = Fn5737(m, Q, ag)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cN = bs
		cO = ag
		cP = af
		cQ = 0
		goto h
	}
	ah = e8
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah + ag
	cI = af - Q + ah
	goto ac
ae:
	cL = aM + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cL
	j4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = j4
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967294
	bt = cL
	goto af
ag:
	m.StepsLeft = b - 1
	fd = Fn5715(m, 131072)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fe = m.G1
	if fe == cM {
		cN = bt
		cO = cK
		cP = aM
		cQ = cM
		goto h
	}
	bu = fd
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bu
	bv = bu
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bw
	goto A
C:
	m.StepsLeft = b - 1
	fs = Fn2025(m, c)
	a = m.M
	b = m.StepsLeft
	cU = 1
	ft = m.G1
	if ft == cU {
		j = Y
		k = bx
		l = by
		n = aN
		o = P
		p = Z
		q = aa
		r = cU
		goto b
	}
	aO = fs
	goto D
E:
	aP = bx
	goto F
G:
	cV = fu
	goto H
I:
	aQ = Y
	cW = aP
	aj = aO
	aR = aN
	ak = P
	al = Z
	aS = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = m.G1
	if fw != 0 {
		goto aq
	}
	aT = base.B2i32(aj == 1)
ar:
	fx = m.G1
	if fx == 0 {
		goto as
	}
	aU = aT
at:
	fz = m.G1
	if fz == 0 {
		goto au
	}
	bB = aQ
	bC = aU
	bD = aj
	bE = aR
	bF = ak
	bG = al
av:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
ax:
	gh = m.G1
	if gh == 0 {
		goto ay
	}
	c7 = bB
	c8 = bC
	c9 = bD
	da = bE
	db = bF
	dc = bG
az:
	y = c7
	bI = c8
	dd = c9
	de = da
	s = db
	df = dc
	t = aS
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi == 0 {
		goto aB
	}
	e = bI
	h = dd
	am = de
	K = df
aC:
	gk = m.G1
	if gk == 0 {
		goto aD
	}
	i = am
	a0 = K
aE:
	gn = m.G1
	if gn == 0 {
		goto aF
	}
	S = a0
aG:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 3) != 0 {
		goto aH
	}
	a4 = i
aI:
	g8 = m.G1
	if g8 == 0 {
		goto aJ
	}
	ap = t
aK:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	bV = a4
aM:
	hd = m.G1
	if hd == 0 {
		goto aN
	}
	N = bV
	aq = S
	ar = ap
d:
	he = m.G1
	if he == 0 {
		goto aO
	}
	as = aq
	at = ar
aP:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	bW = N
aR:
	hk = m.G1
	if hk == 0 {
		goto aS
	}
	au = bW
	bX = as
	bY = at
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	b2 = y
	b3 = e
	b4 = h
	b5 = s
	b6 = bX
aV:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 6) != 0 {
		goto aW
	}
aX:
	h3 = m.G1
	if h3 == 0 {
		goto aY
	}
	b8 = b2
	a8 = b3
	dC = b4
	dD = au
	b9 = b5
	ca = b6
	cb = bY
aZ:
	h4 = m.G1
	if h4 == 0 {
		goto a0
	}
	a9 = dC
	ba = dD
a1:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 7) != 0 {
		goto a2
	}
	dE = a9
a3:
	u = b8
	E = a8
	av = dE
	aw = ba
	v = b9
	w = ca
	z = cb
e:
	ia = m.G1
	if ia == 0 {
		goto a4
	}
	ax = E
	ay = av
	U = aw
a5:
	ie = m.G1
	if ay != 0 {
		goto a6
	}
	dF = 1
a7:
	if dF != 0 {
		goto a8
	}
	cd = ay
a9:
	ij = m.G1
	if ij == 0 {
		goto ba
	}
	O = ax
bb:
	il = m.G1
	if il == 0 {
		goto bc
	}
	cg = u
	ch = O
	ci = cd
	cj = U
	ck = v
	cl = w
bd:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 9) != 0 {
		goto be
	}
bf:
	i3 = m.G1
	if i3 == 0 {
		goto bg
	}
	W = cg
	X = ch
	cn = ci
	bf = cj
	bg = ck
	bh = cl
i:
	i4 = m.G1
	if i4 == 0 {
		goto bh
	}
	dV = cn
bi:
	dW = W
	dX = X
	dY = dV
	dZ = bf
	d0 = bg
	d1 = bh
bj:
	i5 = m.G1
	if i5 == 0 {
		goto bk
	}
	aA = dW
	bi = dX
	bj = dY
	aB = dZ
	aC = d0
	aD = d1
	aE = z
j:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(f == 10) != 0 {
		goto bl
	}
	aF = bj
bm:
	i9 = m.G1
	if i9 == 0 {
		goto bn
	}
	d3 = bi
bo:
	co = aA
	d4 = d3
	x = aF
	cp = aB
	cq = aC
	d5 = aD
	d6 = aE
	goto J
aq:
	aT = cW
	goto ar
as:
	if aT != 0 {
		aA = aQ
		bi = aT
		bj = aj
		aB = aR
		aC = ak
		aD = al
		aE = aS
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aU = fy
	goto at
au:
	if aU != 0 {
		c7 = aQ
		c8 = aU
		c9 = aj
		da = aR
		db = ak
		dc = al
		goto az
	}
	aV = 0
	if ak != 0 {
		G = aV
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aW == 0 {
		G = aV
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, _consts[9]))
	cX = aW - fA
	if uint32(cX) <= 131071 {
		goto bp
	}
	aX = *(*int32)(unsafe.Add(a, _consts[10]))
	fD = *(*int32)(unsafe.Add(a, _consts[11]))
	R = fD
	cY = aV
	cZ = al
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = base.B2i32(R == aX)
	if R == aX {
		goto br
	}
	C = R - 8
	fF = *(*int32)(unsafe.Add(a, uint32(R-4)))
	aY = aW - fF
	fG = base.B2i32(131071 < uint32(aY))
	if 131071 < uint32(aY) {
		R = C
		cY = aY
		cZ = fG
		goto bq
	}
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	c0 = int32(int64(fH) | int64(int32(1)<<(uint(int32(uint32(aY)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	bz = 0
	if aX == C {
		d = bz
		goto a
	}
	if c0 != -1 {
		d = bz
		goto a
	}
	fI = 20090820
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	fJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fJ == -1 {
		goto bs
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(bA)))
	j7 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = j7
	*(*int64)(unsafe.Add(a, uint32(C))) = j6
bt:
	d = bz
	goto a
bp:
	fB = 20090820
	fC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(int64(fC) | int64(int32(1)<<(uint(int32(uint32(cX)>>12))%32)))
	d = aV
	goto a
br:
	bB = aW
	bC = R
	bD = cY
	bE = aX
	bF = fE
	bG = cZ
	goto av
bs:
	fK = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = fK - 8
	fL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	Fn5643(m, fL)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, _consts[11]))
	j5 = *(*int64)(unsafe.Add(a, uint32(fM)))
	*(*int64)(unsafe.Add(a, uint32(C))) = j5
	goto bt
aw:
	c1 = 0
	fO = m.G1
	if fO == 2 {
		goto bu
	}
	bH = 16940460
	aZ = c1
bv:
	fV = m.G1
	if fV == 2 {
		goto bw
	}
	c3 = c1
bx:
	f2 = m.G1
	if f2 == 0 {
		goto by
	}
bz:
	f4 = m.G1
	c5 = 0
	if base.B2i32(f4 == c5)|base.B2i32(c3 == c5) != 0 {
		goto bA
	}
bB:
	f6 = m.G1
	if f6 == 0 {
		goto bC
	}
bD:
	gg = m.G1
	if gg == 1 {
		j = bB
		k = bC
		l = bD
		n = bE
		o = bF
		p = bG
		q = aS
		r = 2
		goto b
	}
	goto ax
bu:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(c2)))
	fU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bH = fT
	aZ = fU
	goto bv
bE:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bH
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aZ
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto bD
bw:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	c3 = f1
	goto bx
by:
	f3 = m.G0
	c4 = f3 - 16
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = aZ
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5007(m, bH, aZ)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = dg + bI<<4
	di = dh - 12
	gj = *(*int32)(unsafe.Add(a, uint32(di)))
	e = dh
	h = di
	am = dg
	K = gj
	goto aC
aD:
	switch K {
	case 0:
		b8 = y
		a8 = e
		dC = h
		dD = am
		b9 = s
		ca = K
		cb = t
		goto aZ
	case 1:
		goto bF
	case 2:
	case 3:
		au = am
		bX = K
		bY = t
		goto aT
	default:
		u = y
		E = e
		av = h
		aw = am
		v = s
		w = K
		z = t
		goto e
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	gm = *(*int32)(unsafe.Add(a, uint32(e-4)))
	i = gm
	a0 = base.B2i32(gl&2 == 0)
	goto aE
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	dj = e - 4
	dk = *(*int32)(unsafe.Add(a, uint32(c)+356))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	u = y
	E = e
	av = dj
	aw = dk
	v = s
	w = K
	z = t
	goto e
aF:
	if a0 != 0 {
		N = i
		aq = a0
		ar = t
		goto d
	}
	gp = base.B2i32(i == 0)
	if i == 0 {
		N = i
		aq = gp
		ar = t
		goto d
	}
	dl = i & 3
	if dl != 0 {
		N = i
		aq = dl
		ar = t
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	gq = base.B2i32(dm&31 != 5)
	if dm&31 != 5 {
		N = i
		aq = gq
		ar = t
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(e-8)))
	S = gr
	goto aG
aH:
	bJ = 0
	gt = m.G1
	if gt == 2 {
		goto bG
	}
	bL = i
	dn = bJ
	bM = bJ
bH:
	gB = m.G1
	if gB == 2 {
		goto bI
	}
	a1 = bJ
bJ:
	gI = m.G1
	if gI == 0 {
		goto bK
	}
	a2 = bL
	bN = dn
bL:
	gK = m.G1
	do = 0
	if base.B2i32(gK == do)|base.B2i32(a1 == do) != 0 {
		goto bM
	}
	ao = a2
bN:
	gN = m.G1
	if gN != 0 {
		goto bO
	}
	a3 = base.B2i32(ao&1 == 0)
bP:
	gO = m.G1
	if gO == 0 {
		goto bQ
	}
	bP = ao
bR:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(a1 == 1) != 0 {
		goto bS
	}
bT:
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	L = bP
bV:
	gS = m.G1
	if gS == 0 {
		goto bW
	}
bX:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(a1 == 2) != 0 {
		goto bY
	}
bZ:
	gW = m.G1
	if gW == 0 {
		goto b0
	}
	bQ = L
k:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g7 = m.G1
	if g7 == 1 {
		j = y
		k = e
		l = h
		n = i
		o = s
		p = S
		q = t
		r = 3
		goto b
	}
	a4 = dr
	goto aI
bG:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bK)))
	gz = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = gy
	dn = gA
	bM = gz
	goto bH
g:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bT
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bR
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	dr = 0
	goto l
bI:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	a1 = gH
	goto bJ
bK:
	gJ = m.G0
	an = gJ - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	a2 = an + 8 | 1
	bN = an
	goto bL
bM:
	dp = 1
	m.StepsLeft = b - 1
	gL = Fn9390(m, 20083416, a2, dp)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == dp {
		bR = a2
		bS = bM
		bT = 0
		goto g
	}
	ao = gL
	goto bN
bO:
	a3 = bM
	goto bP
bQ:
	if a3 != 0 {
		L = ao
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao&-2)))
	if bO&255 == 14 {
		bQ = bO
		goto k
	}
	bP = bO
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gQ = m.G1
	if gQ == dq {
		bR = bP
		bS = a3
		bT = dq
		goto g
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if L == 0 {
		goto m
	}
	if L&2 != 0 {
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(L)))
	if gT&31 == 20 {
		bQ = L
		goto k
	}
m:
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		bR = L
		bS = a3
		bT = 2
		goto g
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.G0 = bN + 16
	dr = bQ
	goto l
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ap = g9
	goto aK
aL:
	m.StepsLeft = b - 1
	hb = Fn5930(m, S, a4, ap)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = y
		k = e
		l = h
		n = a4
		o = s
		p = S
		q = ap
		r = 4
		goto b
	}
	bV = hb
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = y
	E = e
	av = h
	aw = bV
	v = s
	w = S
	z = ap
	goto e
aO:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+356))
	hg = *(*int32)(unsafe.Add(a, uint32(e-8)))
	as = hg
	at = hf
	goto aP
aQ:
	m.StepsLeft = b - 1
	hi = Fn5930(m, as, N, at)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		j = y
		k = e
		l = h
		n = N
		o = s
		p = as
		q = at
		r = 5
		goto b
	}
	bW = hi
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = y
	E = e
	av = h
	aw = bW
	v = s
	w = as
	z = at
	goto e
aU:
	bZ = 0
	if s != 0 {
		G = bZ
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, _consts[9]))
	ds = au - hm
	if uint32(ds) <= 131071 {
		goto b2
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	hp = *(*int32)(unsafe.Add(a, _consts[11]))
	T = hp
	dt = bZ
	du = bX
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = base.B2i32(T == a5)
	if T == a5 {
		goto b4
	}
	D = T - 8
	hr = *(*int32)(unsafe.Add(a, uint32(T-4)))
	a6 = au - hr
	hs = base.B2i32(131071 < uint32(a6))
	if 131071 < uint32(a6) {
		T = D
		dt = a6
		du = hs
		goto b3
	}
	ht = *(*int32)(unsafe.Add(a, uint32(D)))
	dv = int32(int64(ht) | int64(int32(1)<<(uint(int32(uint32(a6)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	b0 = 0
	if D == a5 {
		d = b0
		goto a
	}
	if dv != -1 {
		d = b0
		goto a
	}
	hu = 20090820
	b1 = *(*int32)(unsafe.Add(a, _consts[10]))
	hv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hv == -1 {
		goto b5
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b1)))
	ka = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = ka
	*(*int64)(unsafe.Add(a, uint32(D))) = j9
b6:
	d = b0
	goto a
b2:
	hn = 20090820
	ho = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(int64(ho) | int64(int32(1)<<(uint(int32(uint32(ds)>>12))%32)))
	d = bZ
	goto a
b4:
	b2 = hq
	b3 = T
	b4 = dt
	b5 = a5
	b6 = du
	goto aV
b5:
	hw = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = hw - 8
	hx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	Fn5643(m, hx)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, _consts[11]))
	j8 = *(*int64)(unsafe.Add(a, uint32(hy)))
	*(*int64)(unsafe.Add(a, uint32(D))) = j8
	goto b6
aW:
	dw = 0
	hA = m.G1
	if hA == 2 {
		goto b7
	}
	b7 = 16940460
	a7 = dw
b8:
	hH = m.G1
	if hH == 2 {
		goto b9
	}
	dy = dw
ca:
	hO = m.G1
	if hO == 0 {
		goto cb
	}
cc:
	hQ = m.G1
	dA = 0
	if base.B2i32(hQ == dA)|base.B2i32(dy == dA) != 0 {
		goto cd
	}
ce:
	hS = m.G1
	if hS == 0 {
		goto cf
	}
cg:
	h2 = m.G1
	if h2 == 1 {
		j = b2
		k = b3
		l = b4
		n = au
		o = b5
		p = b6
		q = bY
		r = 6
		goto b
	}
	goto aX
b7:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(dx)))
	hG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	b7 = hF
	a7 = hG
	goto b8
ch:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = b7
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = a7
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto cg
b9:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dy = hN
	goto ca
cb:
	hP = m.G0
	dz = hP - 16
	m.G0 = dz
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = a7
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5007(m, b7, a7)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto ch
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	h6 = *(*int32)(unsafe.Add(a, uint32(a8-8)))
	a9 = h6
	ba = h5
	goto a1
a2:
	m.StepsLeft = b - 1
	h8 = Fn3927(m, a9, ba)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		j = b8
		k = a8
		l = a9
		n = ba
		o = b9
		p = ca
		q = cb
		r = 7
		goto b
	}
	dE = h8
	goto a3
a4:
	bb = E - 16
	ib = *(*int32)(unsafe.Add(a, uint32(bb)))
	cc = ib - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc
	if cc != 0 {
		aA = u
		bi = E
		bj = cc
		aB = bb
		aC = v
		aD = w
		aE = z
		goto j
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	id = *(*int32)(unsafe.Add(a, uint32(E-8)))
	ax = id
	ay = base.B2i32(ic&4 == 0)
	U = bb
	goto a5
a6:
	dF = ie
	goto a7
a8:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 8) != 0 {
		goto ci
	}
	dG = ay
cj:
	cd = dG
	goto a9
ci:
	m.StepsLeft = b - 1
	ih = Fn7541(m, ax)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		j = u
		k = ax
		l = ay
		n = U
		o = v
		p = w
		q = z
		r = 8
		goto b
	}
	dG = ih
	goto cj
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ax
	ik = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dH = ik - 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dH
	O = dH
	goto bb
bc:
	if v != 0 {
		W = u
		X = O
		cn = cd
		bf = U
		bg = v
		bh = w
		goto i
	}
	dI = base.B2i32(uint32(u) < uint32(O))
	if uint32(u) < uint32(O) {
		W = u
		X = O
		cn = dI
		bf = U
		bg = v
		bh = w
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if az == 0 {
		dW = az
		dX = O
		dY = dI
		dZ = U
		d0 = v
		d1 = w
		goto bj
	}
	dJ = 0
	im = *(*int32)(unsafe.Add(a, _consts[9]))
	dK = az - im
	if uint32(dK) <= 131071 {
		goto ck
	}
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	ip = *(*int32)(unsafe.Add(a, _consts[11]))
	V = ip
	dL = dJ
	dM = w
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = base.B2i32(V == bc)
	if V == bc {
		goto cm
	}
	F = V - 8
	ir = *(*int32)(unsafe.Add(a, uint32(V-4)))
	bd = az - ir
	is = base.B2i32(131071 < uint32(bd))
	if 131071 < uint32(bd) {
		V = F
		dL = bd
		dM = is
		goto cl
	}
	it = *(*int32)(unsafe.Add(a, uint32(F)))
	dN = int32(int64(it) | int64(int32(1)<<(uint(int32(uint32(bd)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dN
	ce = 0
	if bc == F {
		d = ce
		goto a
	}
	if dN != -1 {
		d = ce
		goto a
	}
	iu = 20090820
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	iv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if iv == -1 {
		goto cn
	}
	kc = *(*int64)(unsafe.Add(a, uint32(cf)))
	kd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = kd
	*(*int64)(unsafe.Add(a, uint32(F))) = kc
co:
	d = ce
	goto a
ck:
	in = 20090820
	io = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(int64(io) | int64(int32(1)<<(uint(int32(uint32(dK)>>12))%32)))
	d = dJ
	goto a
cm:
	cg = az
	ch = V
	ci = dL
	cj = bc
	ck = iq
	cl = dM
	goto bd
cn:
	iw = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = iw - 8
	ix = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn5643(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = *(*int32)(unsafe.Add(a, _consts[11]))
	kb = *(*int64)(unsafe.Add(a, uint32(iy)))
	*(*int64)(unsafe.Add(a, uint32(F))) = kb
	goto co
be:
	dO = 0
	iA = m.G1
	if iA == 2 {
		goto cp
	}
	cm = 16940460
	be = dO
cq:
	iH = m.G1
	if iH == 2 {
		goto cr
	}
	dQ = dO
cs:
	iO = m.G1
	if iO == 0 {
		goto ct
	}
cu:
	iQ = m.G1
	dS = 0
	if base.B2i32(iQ == dS)|base.B2i32(dQ == dS) != 0 {
		goto cv
	}
cw:
	iS = m.G1
	if iS == 0 {
		goto cx
	}
cy:
	i2 = m.G1
	if i2 == 1 {
		j = cg
		k = ch
		l = ci
		n = cj
		o = ck
		p = cl
		q = z
		r = 9
		goto b
	}
	goto bf
cp:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(dP)))
	iG = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	cm = iF
	be = iG
	goto cq
cz:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = cm
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = be
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 8
	goto cy
cr:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dQ = iN
	goto cs
ct:
	iP = m.G0
	dR = iP - 16
	m.G0 = dR
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = be
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5007(m, cm, be)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto cz
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dU = base.B2i32(uint32(W) < uint32(X))
	if uint32(W) < uint32(X) {
		y = W
		bI = X
		dd = dU
		de = bf
		s = bg
		df = bh
		t = z
		goto aA
	}
	dV = dU
	goto bi
bk:
	G = 0
	goto c
bl:
	m.StepsLeft = b - 1
	i7 = Fn2025(m, c)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = aA
		k = bi
		l = bj
		n = aB
		o = aC
		p = aD
		q = aE
		r = 10
		goto b
	}
	aF = i7
	goto bm
bn:
	d2 = base.B2i32(0 <= aF)
	if 0 <= aF {
		aQ = aA
		cW = d2
		aj = aF
		aR = aB
		ak = aC
		al = aD
		aS = aE
		goto ap
	}
	d3 = d2
	goto bo
K:
	if cq != 0 {
		G = x
		goto c
	}
	if x == -1 {
		G = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bk == 0 {
		G = x
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, _consts[9]))
	d7 = bk - jb
	if uint32(d7) <= 131071 {
		goto cA
	}
	cr = *(*int32)(unsafe.Add(a, _consts[10]))
	je = *(*int32)(unsafe.Add(a, _consts[11]))
	d8 = co
	aG = je
	d9 = cp
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == cr {
		goto cC
	}
	A = aG - 8
	jf = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	cs = bk - jf
	if 131071 < uint32(cs) {
		d8 = cs
		aG = A
		d9 = A
		goto cB
	}
	jg = *(*int32)(unsafe.Add(a, uint32(A)))
	ea = int32(int64(jg) | int64(int32(1)<<(uint(int32(uint32(cs)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if A == cr {
		d = x
		goto a
	}
	if ea != -1 {
		d = x
		goto a
	}
	jh = 20090820
	ct = *(*int32)(unsafe.Add(a, _consts[10]))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ji == -1 {
		goto cD
	}
	kf = *(*int64)(unsafe.Add(a, uint32(ct)))
	kg = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = kg
	*(*int64)(unsafe.Add(a, uint32(A))) = kf
cE:
	d = x
	goto a
cA:
	jc = 20090820
	jd = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(int64(jd) | int64(int32(1)<<(uint(int32(uint32(d7)>>12))%32)))
	d = x
	goto a
cC:
	eb = d8
	ec = aG
	ed = d9
	ee = bk
	ef = cr
	goto L
cD:
	jj = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = jj - 8
	jk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn5643(m, jk)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, _consts[11]))
	ke = *(*int64)(unsafe.Add(a, uint32(jl)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ke
	goto cE
M:
	eg = 0
	jn = m.G1
	if jn == 2 {
		goto cF
	}
	cu = 16940460
	bl = eg
cG:
	ju = m.G1
	if ju == 2 {
		goto cH
	}
	ei = eg
cI:
	jB = m.G1
	if jB == 0 {
		goto cJ
	}
cK:
	jD = m.G1
	ek = 0
	if base.B2i32(jD == ek)|base.B2i32(ei == ek) != 0 {
		goto cL
	}
cM:
	jF = m.G1
	if jF == 0 {
		goto cN
	}
cO:
	jP = m.G1
	if jP == 1 {
		j = eb
		k = ec
		l = x
		n = ed
		o = ee
		p = ef
		q = d6
		r = 11
		goto b
	}
	goto N
cF:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 8
	jr = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(eh)))
	jt = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	cu = js
	bl = jt
	goto cG
cP:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = 0
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(el))) = cu
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = bl
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 8
	goto cO
cH:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	ei = jA
	goto cI
cJ:
	jC = m.G0
	ej = jC - 16
	m.G0 = ej
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = bl
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5007(m, cu, bl)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		goto cP
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	m.StepsLeft = b
	return d
Q:
	m.StepsLeft = b
	return G
}
func Fn2176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, gZ, g0, g1, g2, g3, C, g4, g5, g6, g7, g8, g9, ha, w, e int32
	var aQ, dp, aC, ch, dq, hb, hc, hd, he, hf, hg, hh, f, hi, hj, dr int32
	var ci, aD, hk, ds, hl, hm, aR, aS, cj, dt, aT, D, c, aE, d, hn int32
	var du, ho, dv, aU, hp, hq, hr, hs, ht, aV, hu, hv, hw, hx, aF, aW int32
	var ck, dw, hy, hz, hA, hB, hC, hD, hE, dx, hF, hG, dy, N, dz, hH int32
	var aX, hI, dA, O, cl, hJ, dB, hK, hL, hM, hN, cm, dC, hO, dD, dE int32
	var dF, cn, hP, hQ, hR, hS, hT, hU, hV, aY, hW, hX, hY, dG, hZ, P int32
	var dH, h0, E, h1, h2, dI, h3, h4, h5, h6, h7, dJ, h8, h9, aZ, dK int32
	var ia, ib, ic, id, ie, ig, ih, dL, ii, ij, a0, ik, dM, co, il, im int32
	var Q, in, dN, io, dO, ip, iq, ir, is, it, iu, dP, iv, iw, ix, dQ int32
	var dR, iy, dS, a1, iz, iA, iB, dT, iC, dU, cp, R, cq, iD, dV, a2 int32
	var iE, iF, iG, iH, iI, a3, iJ, iK, iL, iM, aG, a4, cr, dW, iN, iO int32
	var iP, iQ, iR, iS, iT, dX, iU, iV, dY, S, dZ, iW, a5, iX, d0, T int32
	var cs, iY, d1, iZ, i0, i1, i2, ct, d2, i3, d3, d4, d5, cu, i4, i5 int32
	var i6, i7, i8, i9, ja, a6, jb, jc, jd, d6, je, U, d7, jf, F, jg int32
	var jh, d8, ji, jj, jk, jl, jm, d9, jn, jo, a7, ea, jp, jq, jr, js int32
	var jt, ju, jv, eb, jw, jx, a8, jy, ec, cv, jz, jA, V, jB, ed, jC int32
	var ee, jD, jE, jF, jG, jH, jI, ef, jJ, jK, jL, eg, jM, eh, a9, jN int32
	var jO, jP, ei, jQ, ej, cw, W, cx, jR, ba, jS, jT, jU, jV, jW, bb int32
	var jX, jY, jZ, j0, aH, bc, cy, ek, j1, j2, j3, j4, j5, j6, j7, el int32
	var j8, j9, em, X, en, ka, bd, kb, eo, Y, cz, kc, ep, kd, ke, kf int32
	var kg, cA, eq, kh, er, es, et, cB, ki, kj, kk, kl, km, kn, ko, be int32
	var kp, kq, kr, eu, ks, Z, ev, kt, G, ku, kv, ew, kw, kx, ky, kz int32
	var kA, ex, kB, kC, bf, ey, kD, kE, kF, kG, kH, kI, kJ, ez, kK, kL int32
	var bg, kM, eA, cC, kN, kO, aa, kP, eB, kQ, eC, kR, kS, kT, kU, kV int32
	var kW, eD, kX, kY, kZ, eE, k0, eF, bh, k1, k2, k3, eG, k4, eH, cD int32
	var ab, cE, k5, bi, k6, k7, k8, k9, la, bj, lb, lc, ld, le, aI, bk int32
	var cF, eI, lf, lg, lh, li, lj, lk, ll, eJ, lm, ln, eK, ac, eL, lo int32
	var bl, lp, eM, ad, cG, lq, eN, lr, ls, lt, lu, cH, eO, lv, eP, eQ int32
	var eR, cI, lw, lx, ly, lz, lA, lB, lC, bm, lD, lE, lF, eS, lG, ae int32
	var eT, lH, H, lI, lJ, eU, lK, lL, lM, lN, lO, eV, lP, lQ, bn, eW int32
	var lR, lS, lT, lU, lV, lW, lX, eX, lY, lZ, bo, l2, eY, cJ, l3, l4 int32
	var af, l5, eZ, l6, e0, l7, l8, l9, ma, mb, mc, e1, md, me, mf, e2 int32
	var mg, e3, bp, mh, mi, mj, e4, mk, e5, cK, ag, cL, ml, bq, mm, mn int32
	var mo, mp, mq, br, mr, ms, mt, mu, aJ, bs, cM, e6, mv, mw, mx, my int32
	var mz, mA, mB, e7, mC, mD, e8, ah, e9, mE, bt, mF, fa, ai, cN, mG int32
	var fb, mH, mI, mJ, mK, cO, fc, mL, fd, fe, ff, cP, mM, mN, mO, mP int32
	var mQ, mR, mS, bu, mT, mU, mV, fg, mW, aj, fh, mX, I, mY, mZ, fi int32
	var m0, m1, m2, m3, m4, fj, m5, m6, bv, fk, m7, m8, m9, na, nb, nc int32
	var nd, fl, ne, nf, bw, ng, fm, cQ, nh, ni, ak, nj, fn, nk, fo, nl int32
	var nm, nn, no, np, nq, fp, nr, ns, nt, fq, nu, fr, bx, nv, nw, nx int32
	var fs, ny, ft, cR, al, cS, nz, by, nA, nB, nC, nD, nE, bz, nF, nG int32
	var nH, nI, aK, bA, cT, fu, nJ, nK, nL, nM, nN, nO, nP, fv, nQ, nR int32
	var fw, am, fx, nS, bB, nT, fy, an, cU, nU, fz, nV, nW, nX, nY, cV int32
	var fA, nZ, fB, fC, fD, cW, n0, n1, n2, n3, n4, n5, n6, bC, n7, n8 int32
	var n9, fE, oa, ao, fF, ob, v, oc, od, fG, oe, of, og, oh, oi, fH int32
	var oj, ok, bD, fI, ol, om, on, oo, op, oq, or, fJ, os, ot, bE, ou int32
	var fK, cX, ov, ow, ap, ox, fL, oy, fM, oz, oA, oB, oC, oD, oE, fN int32
	var oF, oG, oH, fO, oI, fP, bF, oJ, oK, oL, fQ, oM, fR, cY, aq, cZ int32
	var oN, bG, oO, oP, oQ, oR, oS, bH, oT, oU, oV, oW, aL, bI, c0, fS int32
	var oX, oY, oZ, o0, o1, o2, o3, fT, o4, o5, fU, ar, fV, o6, bJ, o7 int32
	var fW, as, c1, o8, fX, o9, pa, pb, pc, c2, fY, pd, fZ, f0, f1, c3 int32
	var pe, pf, pg, ph, pi, pj, pk, bK, pl, pm, pn, f2, po, at, pp, pq int32
	var f3, pr, f4, ps, pt, pu, pv, pw, f5, px, py, bL, f6, pz, pA, pB int32
	var pC, pD, pE, pF, f7, pG, pH, bM, pI, f8, c4, pJ, pK, au, pL, f9 int32
	var pM, ga, pN, pO, pP, pQ, pR, pS, gb, pT, pU, pV, gc, pW, gd, ge int32
	var bN, pX, pY, pZ, gf, p0, gg, c5, av, J, p1, bO, p2, p3, p4, p5 int32
	var p6, bP, p7, p8, p9, qa, aM, bQ, c6, gh, qb, qc, qd, qe, qf, qg int32
	var qh, gi, qi, qj, gj, aw, gk, qk, bR, ql, gl, ax, c7, qm, gm, qn int32
	var qo, qp, qq, c8, gn, qr, gp, gq, gr, c9, qs, qt, qu, qv, qw, qx int32
	var qy, bS, qz, qA, qB, gs, qC, ay, qD, qE, gt, qF, gu, qG, qH, qI int32
	var qJ, qK, gv, qL, qM, bT, gw, qN, qO, qP, qQ, qR, qS, qT, gx, qU int32
	var qV, bU, qW, gy, da, qX, qY, az, qZ, gz, q0, gA, q1, q2, q3, q4 int32
	var q5, q6, gB, q7, q8, q9, gC, ra, gD, gE, aN, rb, rc, rd, db, re int32
	var bV, bW, bX, bY, rf, rg, dc, bZ, b0, b1, b2, b3, rh, ri, b4, rj int32
	var rk, rl, gF, y, z, q, A, B, rm, rn, ro, rp, rq, rr, gG, rs int32
	var dd, de, b5, x, b6, b7, rt, ru, aO, rv, df, rw, rx, gH, b8, ry int32
	var dg, gI, rz, rA, dh, gJ, rB, rC, di, gK, rD, rE, gL, b9, rF, dj int32
	var ca, cb, dk, rG, rH, rI, o, p, r, s, t, u, rJ, cc, rK, rL int32
	var rM, rN, rO, cd, rP, rQ, rR, rS, aP, ce, dl, gM, rT, rU, rV, rW int32
	var rX, rY, rZ, gN, r0, r1, gO, aA, gP, r2, cf, r3, gQ, aB, dm, r4 int32
	var gR, r5, r6, r7, r8, dn, gS, r9, gT, gU, gV, do, sa, sb, sc, sd int32
	var se, sf, sg, cg, sh, si, sj, gW, sk, gX, gY, sl, g, h, i, j int32
	var k, l, n, sm, sn, so, sp, sq, sr, K, ss, st, su int32
	L = 0
	gZ = m.G1
	if gZ == 2 {
		goto K
	}
	w = l0
	e = l1
	aQ = L
	dp = L
	aC = L
	ch = L
	dq = L
L:
	hb = m.G1
	if hb == 2 {
		goto M
	}
	f = L
N:
	hi = m.G1
	if hi == 0 {
		goto O
	}
	ci = dp
	aD = dq
P:
	hk = m.G1
	if hk == 0 {
		goto Q
	}
	aT = w
	D = aQ
	c = ci
	aE = aC
	d = ch
R:
	hn = m.G1
	if aE != 0 {
		goto S
	}
	du = 1
T:
	if du != 0 {
		goto U
	}
	bV = aT
	bW = e
	bX = D
	bY = aE
V:
	rf = m.G1
	if rf == 0 {
		goto W
	}
	dc = bV
	bZ = bW
	b0 = bX
	b1 = c
	b2 = bY
	b3 = d
d:
	rh = m.G1
	if rh == 0 {
		goto X
	}
	b4 = dc
Y:
	rj = m.G1
	if base.B2i32(rj == 0)|base.B2i32(f == 24) != 0 {
		goto Z
	}
aa:
	rl = m.G1
	if rl == 0 {
		goto ab
	}
	gF = b4
	y = bZ
	z = b0
	q = b1
	A = b2
	B = b3
ac:
	rm = m.G1
	if rm == 0 {
		goto ad
	}
	dd = gF
	de = y
	b5 = z
	x = q
	b6 = A
	b7 = B
e:
	rt = m.G1
	if rt == 0 {
		goto ae
	}
	cb = dd
	dk = de
af:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(f == 25) != 0 {
		goto ag
	}
ah:
	rI = m.G1
	if rI == 0 {
		goto ai
	}
	o = cb
	p = dk
	r = b5
	s = x
	t = b6
	u = b7
b:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(f == 26) != 0 {
		goto aj
	}
	gX = o
ak:
	gY = gX
al:
	sl = m.G1
	if sl == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 28
	g3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(C)+4))
	w = g4
	e = ha
	aQ = g5
	dp = g6
	aC = g7
	ch = g8
	dq = g9
	goto L
a:
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = n
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq + 4
	sr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = aD
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 28
	m.StepsLeft = b
	return 0
M:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	f = hh
	goto N
O:
	hj = m.G0
	dr = hj - 16
	m.G0 = dr
	ci = base.B2i32(w == 0)
	aD = dr
	goto P
Q:
	if ci != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	ds = 2
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	switch hl&31 - 8 {
	case 0:
		aR = ds
		aS = w
	default:
		dc = w
		bZ = e
		b0 = aQ
		b1 = ds
		b2 = aC
		b3 = w
		goto d
	case 12:
		goto g
	}
an:
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	if cj == aR {
		goto ao
	}
	dt = 2
	aT = dt
	D = cj
	c = aR
	aE = base.B2i32(aS == dt)
	d = aS
	goto R
g:
	aR = w
	aS = 2
	goto an
f:
	hm = base.B2i32(w&255 != 14)
	if w&255 != 14 {
		dc = w
		bZ = e
		b0 = aQ
		b1 = hm
		b2 = aC
		b3 = ch
		goto d
	}
	goto g
ao:
	o = 1
	p = e
	r = cj
	s = aR
	t = aC
	u = aS
	goto b
S:
	du = hn
	goto T
U:
	ho = m.G1
	dv = 0
	if base.B2i32(ho == dv)|base.B2i32(f == dv) != 0 {
		goto ap
	}
	P = aT
aq:
	dH = 1
	h0 = m.G1
	if h0 != 0 {
		goto ar
	}
	E = base.B2i32(1073741823 < uint32(P))
as:
	h1 = m.G1
	if E|h1 == 0 {
		a1 = P<<(uint(dH)%32) | dH
		goto at
	}
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	dS = P
av:
	a1 = dS
at:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	dT = a1
ax:
	iC = m.G1
	if iC == 0 {
		goto ay
	}
	R = dT
	cq = D
az:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
	U = cq
aB:
	d7 = 1
	jf = m.G1
	if jf != 0 {
		goto aC
	}
	F = base.B2i32(1073741823 < uint32(U))
aD:
	jg = m.G1
	if F|jg == 0 {
		a9 = U<<(uint(d7)%32) | d7
		goto aE
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(f == 4) != 0 {
		goto aF
	}
	eh = U
aG:
	a9 = eh
aE:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 5) != 0 {
		goto aH
	}
	ei = R
aI:
	jQ = m.G1
	if jQ == 0 {
		goto aJ
	}
	W = ei
	cx = a9
aK:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 6) != 0 {
		goto aL
	}
	Z = cx
aM:
	ev = 1
	kt = m.G1
	if kt != 0 {
		goto aN
	}
	G = base.B2i32(1073741823 < uint32(Z))
aO:
	ku = m.G1
	if G|ku == 0 {
		bh = Z<<(uint(ev)%32) | ev
		goto aP
	}
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	eF = Z
aR:
	bh = eF
aP:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(f == 8) != 0 {
		goto aS
	}
	eG = W
aT:
	k4 = m.G1
	if k4 == 0 {
		goto aU
	}
	ab = eG
	cE = bh
aV:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(f == 9) != 0 {
		goto aW
	}
	ae = cE
aX:
	eT = 1
	lH = m.G1
	if lH != 0 {
		goto aY
	}
	H = base.B2i32(1073741823 < uint32(ae))
aZ:
	lI = m.G1
	if H|lI == 0 {
		bp = ae<<(uint(eT)%32) | eT
		goto a0
	}
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(f == 10) != 0 {
		goto a1
	}
	e3 = ae
a2:
	bp = e3
a0:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(f == 11) != 0 {
		goto a3
	}
	e4 = ab
a4:
	mk = m.G1
	if mk == 0 {
		goto a5
	}
	ag = e4
	cL = bp
a6:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(f == 12) != 0 {
		goto a7
	}
	aj = cL
a8:
	fh = 1
	mX = m.G1
	if mX != 0 {
		goto a9
	}
	I = base.B2i32(1073741823 < uint32(aj))
ba:
	mY = m.G1
	if I|mY == 0 {
		bx = aj<<(uint(fh)%32) | fh
		goto bb
	}
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(f == 13) != 0 {
		goto bc
	}
	fr = aj
bd:
	bx = fr
bb:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(f == 14) != 0 {
		goto be
	}
	fs = ag
bf:
	ny = m.G1
	if ny == 0 {
		goto bg
	}
	al = fs
	cS = bx
bh:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(f == 15) != 0 {
		goto bi
	}
	ao = cS
bj:
	fF = 1
	ob = m.G1
	if ob != 0 {
		goto bk
	}
	v = base.B2i32(1073741823 < uint32(ao))
bl:
	oc = m.G1
	if v|oc == 0 {
		bF = ao<<(uint(fF)%32) | fF
		goto bm
	}
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(f == 16) != 0 {
		goto bn
	}
	fP = ao
bo:
	bF = fP
bm:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(f == 17) != 0 {
		goto bp
	}
	fQ = al
bq:
	oM = m.G1
	if oM == 0 {
		goto br
	}
	aq = fQ
	cZ = bF
bs:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(f == 18) != 0 {
		goto bt
	}
	at = cZ
bu:
	pp = m.G1
	pq = m.G1
	if pq != 0 {
		goto bv
	}
	f3 = base.B2i32(1073741823 < uint32(at))
bw:
	if pp|f3 != 0 {
		goto bx
	}
	ge = 1
	bN = at<<(uint(ge)%32) | ge
by:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(f == 20) != 0 {
		goto bz
	}
	gf = aq
bA:
	p0 = m.G1
	if p0 == 0 {
		goto bB
	}
	av = gf
	J = bN
bC:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(f == 21) != 0 {
		goto bD
	}
	ay = e
bE:
	qD = m.G1
	qE = m.G1
	if qE != 0 {
		goto bF
	}
	gt = base.B2i32(1073741823 < uint32(ay))
bG:
	if qD|gt != 0 {
		goto bH
	}
	gE = 1
	aN = ay<<(uint(gE)%32) | gE
bI:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(f == 23) != 0 {
		goto bJ
	}
	db = av
bK:
	re = m.G1
	if re == 0 {
		dd = db
		de = aN
		b5 = J
		x = c
		b6 = v
		b7 = d
		goto e
	}
	bV = db
	bW = aN
	bX = J
	bY = v
	goto V
ap:
	aU = 0
	hp = m.G1
	if hp == 2 {
		goto bL
	}
	aF = e
	aW = 1
	ck = aU
	dw = aU
bM:
	hy = m.G1
	if hy == 2 {
		goto bN
	}
	dx = aU
bO:
	hF = m.G1
	if hF == 0 {
		goto bP
	}
	N = dw
	dz = aU
bQ:
	hH = m.G1
	if hH == 0 {
		goto bR
	}
	O = aW
	cl = ck
bS:
	hJ = m.G1
	dB = 0
	if base.B2i32(hJ == dB)|base.B2i32(dx == dB) != 0 {
		goto bT
	}
bU:
	hL = m.G1
	if hL == 0 {
		goto bV
	}
	cm = O
	dC = cl
bW:
	hO = m.G1
	if hO == 0 {
		goto bX
	}
	dF = cm
bY:
	cn = dF
h:
	hP = m.G1
	if hP == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hZ = m.G1
	if hZ == 1 {
		g = aT
		h = e
		i = D
		j = c
		k = aE
		l = d
		n = 0
		goto a
	}
	P = dG
	goto aq
bL:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aV)))
	hv = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aF = hu
	aW = hv
	ck = hw
	dw = hx
	goto bM
b0:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = 0
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aF
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = N
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 16
	dG = 0
	goto i
bN:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dx = hE
	goto bO
bP:
	hG = m.G0
	dy = hG - 16
	m.G0 = dy
	N = dy
	dz = base.B2i32(aW != 99)
	goto bQ
bR:
	if dz != 0 {
		cm = aW
		dC = ck
		goto bW
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aF)))
	hI = *(*int32)(unsafe.Add(a, uint32(aX)+376))
	*(*int32)(unsafe.Add(a, uint32(aX)+380)) = hI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	dA = N + 12
	*(*int32)(unsafe.Add(a, uint32(aX)+552)) = dA
	O = aX
	cl = dA
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2183(m, aF)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto b0
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(O)+552)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(O)+384))
	*(*int32)(unsafe.Add(a, uint32(O)+380)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cn = hN
	goto h
bX:
	dD = cm<<2 + aF + 164
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dC == 0 {
		cn = dE
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dF = dE
	goto bY
bZ:
	m.G0 = N + 16
	dG = cn
	goto i
ar:
	E = aE
	goto as
au:
	dI = 0
	h3 = m.G1
	if h3 == 2 {
		goto b1
	}
	aZ = P
	dK = dI
b2:
	ia = m.G1
	if ia == 2 {
		goto b3
	}
	dL = dI
b4:
	ii = m.G1
	if ii == 0 {
		goto b5
	}
	a0 = dK
b6:
	ik = m.G1
	dM = 0
	if base.B2i32(ik == dM)|base.B2i32(dL == dM) != 0 {
		goto b7
	}
	Q = a0
b8:
	in = m.G1
	if in == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dR = 1
	iy = m.G1
	if iy == dR {
		g = P
		h = e
		i = D
		j = c
		k = E
		l = d
		n = dR
		goto a
	}
	dS = dQ
	goto av
b1:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 8
	h7 = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	h9 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aZ = h8
	dK = h9
	goto b2
ca:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = 0
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = a0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 8
	dQ = 0
	goto j
b3:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	dL = ih
	goto b4
b5:
	ij = *(*int32)(unsafe.Add(a, _consts[14]))
	a0 = ij
	goto b6
b7:
	co = 1
	m.StepsLeft = b - 1
	il = Fn4117(m, a0, co, co)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == co {
		goto ca
	}
	Q = il
	goto b8
b9:
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dN&16384 != 0 {
		goto cb
	}
	io = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aZ
	dO = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = dO
	dQ = Q
	goto j
cb:
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN&-16744449 | 32768
	dO = aZ
	goto cc
aw:
	m.StepsLeft = b - 1
	iA = Fn5930(m, d, D, a1)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = a1
		h = e
		i = D
		j = c
		k = E
		l = d
		n = 2
		goto a
	}
	dT = iA
	goto ax
ay:
	dU = *(*int32)(unsafe.Add(a, _consts[15]))
	cp = base.B2i32(c != dU)
	if cp != 0 {
		R = dU
		cq = cp
		goto az
	}
	o = 2
	p = e
	r = cp
	s = c
	t = E
	u = d
	goto b
aA:
	dV = 2
	a2 = 0
	iE = m.G1
	if iE == dV {
		goto cd
	}
	aG = e
	a4 = dV
	cr = a2
	dW = a2
ce:
	iN = m.G1
	if iN == 2 {
		goto cf
	}
	dX = a2
cg:
	iU = m.G1
	if iU == 0 {
		goto ch
	}
	S = dW
	dZ = a2
ci:
	iW = m.G1
	if iW == 0 {
		goto cj
	}
	T = a4
	cs = cr
ck:
	iY = m.G1
	d1 = 0
	if base.B2i32(iY == d1)|base.B2i32(dX == d1) != 0 {
		goto cl
	}
cm:
	i0 = m.G1
	if i0 == 0 {
		goto cn
	}
	ct = T
	d2 = cs
co:
	i3 = m.G1
	if i3 == 0 {
		goto cp
	}
	d5 = ct
cq:
	cu = d5
k:
	i4 = m.G1
	if i4 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	je = m.G1
	if je == 1 {
		g = R
		h = e
		i = cq
		j = c
		k = E
		l = d
		n = 3
		goto a
	}
	U = d6
	goto aB
cd:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 16
	iI = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	iK = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	aG = iJ
	a4 = iK
	cr = iL
	dW = iM
	goto ce
cs:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aG
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = S
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 16
	d6 = 0
	goto l
cf:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	dX = iT
	goto cg
ch:
	iV = m.G0
	dY = iV - 16
	m.G0 = dY
	S = dY
	dZ = base.B2i32(a4 != 99)
	goto ci
cj:
	if dZ != 0 {
		ct = a4
		d2 = cr
		goto co
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	iX = *(*int32)(unsafe.Add(a, uint32(a5)+376))
	*(*int32)(unsafe.Add(a, uint32(a5)+380)) = iX
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	d0 = S + 12
	*(*int32)(unsafe.Add(a, uint32(a5)+552)) = d0
	T = a5
	cs = d0
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn2183(m, aG)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto cs
	}
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(T)+552)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(T)+384))
	*(*int32)(unsafe.Add(a, uint32(T)+380)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cu = i2
	goto k
cp:
	d3 = ct<<2 + aG + 164
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d2 == 0 {
		cu = d4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d5 = d4
	goto cq
cr:
	m.G0 = S + 16
	d6 = cu
	goto l
aC:
	F = E
	goto aD
aF:
	d8 = 0
	ji = m.G1
	if ji == 2 {
		goto ct
	}
	a7 = U
	ea = d8
cu:
	jp = m.G1
	if jp == 2 {
		goto cv
	}
	eb = d8
cw:
	jw = m.G1
	if jw == 0 {
		goto cx
	}
	a8 = ea
cy:
	jy = m.G1
	ec = 0
	if base.B2i32(jy == ec)|base.B2i32(eb == ec) != 0 {
		goto cz
	}
	V = a8
cA:
	jB = m.G1
	if jB == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jM = m.G1
	if jM == 1 {
		g = R
		h = e
		i = U
		j = c
		k = F
		l = d
		n = 4
		goto a
	}
	eh = eg
	goto aG
ct:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 8
	jm = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(d9)))
	jo = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	a7 = jn
	ea = jo
	goto cu
cC:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = 0
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a7
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = a8
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 8
	eg = 0
	goto m
cv:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	eb = jv
	goto cw
cx:
	jx = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = jx
	goto cy
cz:
	cv = 1
	m.StepsLeft = b - 1
	jz = Fn4117(m, a8, cv, cv)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == cv {
		goto cC
	}
	V = jz
	goto cA
cB:
	ed = *(*int32)(unsafe.Add(a, uint32(V)))
	if ed&16384 != 0 {
		goto cD
	}
	jC = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = a7
	ee = 1
cE:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = ee
	eg = V
	goto m
cD:
	*(*int32)(unsafe.Add(a, uint32(V))) = ed&-16744449 | 32768
	ee = a7
	goto cE
aH:
	m.StepsLeft = b - 1
	jO = Fn5930(m, d, R, a9)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = R
		h = e
		i = a9
		j = c
		k = F
		l = d
		n = 5
		goto a
	}
	ei = jO
	goto aI
aJ:
	ej = *(*int32)(unsafe.Add(a, _consts[12]))
	cw = base.B2i32(c != ej)
	if cw != 0 {
		W = ej
		cx = cw
		goto aK
	}
	o = 3
	p = e
	r = cw
	s = c
	t = F
	u = d
	goto b
aL:
	ba = 0
	jS = m.G1
	if jS == 2 {
		goto cF
	}
	aH = e
	bc = 3
	cy = ba
	ek = ba
cG:
	j1 = m.G1
	if j1 == 2 {
		goto cH
	}
	el = ba
cI:
	j8 = m.G1
	if j8 == 0 {
		goto cJ
	}
	X = ek
	en = ba
cK:
	ka = m.G1
	if ka == 0 {
		goto cL
	}
	Y = bc
	cz = cy
cM:
	kc = m.G1
	ep = 0
	if base.B2i32(kc == ep)|base.B2i32(el == ep) != 0 {
		goto cN
	}
cO:
	ke = m.G1
	if ke == 0 {
		goto cP
	}
	cA = Y
	eq = cz
cQ:
	kh = m.G1
	if kh == 0 {
		goto cR
	}
	et = cA
cS:
	cB = et
n:
	ki = m.G1
	if ki == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ks = m.G1
	if ks == 1 {
		g = W
		h = e
		i = cx
		j = c
		k = F
		l = d
		n = 6
		goto a
	}
	Z = eu
	goto aM
cF:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 16
	jW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(bb)))
	jY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aH = jX
	bc = jY
	cy = jZ
	ek = j0
	goto cG
cU:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aH
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = X
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 16
	eu = 0
	goto o
cH:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	el = j7
	goto cI
cJ:
	j9 = m.G0
	em = j9 - 16
	m.G0 = em
	X = em
	en = base.B2i32(bc != 99)
	goto cK
cL:
	if en != 0 {
		cA = bc
		eq = cy
		goto cQ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aH)))
	kb = *(*int32)(unsafe.Add(a, uint32(bd)+376))
	*(*int32)(unsafe.Add(a, uint32(bd)+380)) = kb
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	eo = X + 12
	*(*int32)(unsafe.Add(a, uint32(bd)+552)) = eo
	Y = bd
	cz = eo
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn2183(m, aH)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		goto cU
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(Y)+552)) = 0
	kf = *(*int32)(unsafe.Add(a, uint32(Y)+384))
	*(*int32)(unsafe.Add(a, uint32(Y)+380)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cB = kg
	goto n
cR:
	er = cA<<2 + aH + 164
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if eq == 0 {
		cB = es
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	et = es
	goto cS
cT:
	m.G0 = X + 16
	eu = cB
	goto o
aN:
	G = F
	goto aO
aQ:
	ew = 0
	kw = m.G1
	if kw == 2 {
		goto cV
	}
	bf = Z
	ey = ew
cW:
	kD = m.G1
	if kD == 2 {
		goto cX
	}
	ez = ew
cY:
	kK = m.G1
	if kK == 0 {
		goto cZ
	}
	bg = ey
c0:
	kM = m.G1
	eA = 0
	if base.B2i32(kM == eA)|base.B2i32(ez == eA) != 0 {
		goto c1
	}
	aa = bg
c2:
	kP = m.G1
	if kP == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k0 = m.G1
	if k0 == 1 {
		g = W
		h = e
		i = Z
		j = c
		k = G
		l = d
		n = 7
		goto a
	}
	eF = eE
	goto aR
cV:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 8
	kA = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(ex)))
	kC = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	bf = kB
	ey = kC
	goto cW
c4:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = 0
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bf
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = bg
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 8
	eE = 0
	goto p
cX:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	ez = kJ
	goto cY
cZ:
	kL = *(*int32)(unsafe.Add(a, _consts[14]))
	bg = kL
	goto c0
c1:
	cC = 1
	m.StepsLeft = b - 1
	kN = Fn4117(m, bg, cC, cC)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == cC {
		goto c4
	}
	aa = kN
	goto c2
c3:
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eB&16384 != 0 {
		goto c5
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = bf
	eC = 1
c6:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = eC
	eE = aa
	goto p
c5:
	*(*int32)(unsafe.Add(a, uint32(aa))) = eB&-16744449 | 32768
	eC = bf
	goto c6
aS:
	m.StepsLeft = b - 1
	k2 = Fn5930(m, d, W, bh)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		g = W
		h = e
		i = bh
		j = c
		k = G
		l = d
		n = 8
		goto a
	}
	eG = k2
	goto aT
aU:
	eH = *(*int32)(unsafe.Add(a, _consts[16]))
	cD = base.B2i32(c != eH)
	if cD != 0 {
		ab = eH
		cE = cD
		goto aV
	}
	o = 4
	p = e
	r = cD
	s = c
	t = G
	u = d
	goto b
aW:
	bi = 0
	k6 = m.G1
	if k6 == 2 {
		goto c7
	}
	aI = e
	bk = 4
	cF = bi
	eI = bi
c8:
	lf = m.G1
	if lf == 2 {
		goto c9
	}
	eJ = bi
da:
	lm = m.G1
	if lm == 0 {
		goto db
	}
	ac = eI
	eL = bi
dc:
	lo = m.G1
	if lo == 0 {
		goto dd
	}
	ad = bk
	cG = cF
de:
	lq = m.G1
	eN = 0
	if base.B2i32(lq == eN)|base.B2i32(eJ == eN) != 0 {
		goto df
	}
dg:
	ls = m.G1
	if ls == 0 {
		goto dh
	}
	cH = ad
	eO = cG
di:
	lv = m.G1
	if lv == 0 {
		goto dj
	}
	eR = cH
dk:
	cI = eR
q:
	lw = m.G1
	if lw == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lG = m.G1
	if lG == 1 {
		g = ab
		h = e
		i = cE
		j = c
		k = G
		l = d
		n = 9
		goto a
	}
	ae = eS
	goto aX
c7:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 16
	la = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = *(*int32)(unsafe.Add(a, uint32(bj)))
	lc = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	le = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aI = lb
	bk = lc
	cF = ld
	eI = le
	goto c8
dm:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = 0
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ac
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 16
	eS = 0
	goto r
c9:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	eJ = ll
	goto da
db:
	ln = m.G0
	eK = ln - 16
	m.G0 = eK
	ac = eK
	eL = base.B2i32(bk != 99)
	goto dc
dd:
	if eL != 0 {
		cH = bk
		eO = cF
		goto di
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+376))
	*(*int32)(unsafe.Add(a, uint32(bl)+380)) = lp
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	eM = ac + 12
	*(*int32)(unsafe.Add(a, uint32(bl)+552)) = eM
	ad = bl
	cG = eM
	goto de
df:
	m.StepsLeft = b - 1
	Fn2183(m, aI)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		goto dm
	}
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(ad)+552)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(ad)+384))
	*(*int32)(unsafe.Add(a, uint32(ad)+380)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cI = lu
	goto q
dj:
	eP = cH<<2 + aI + 164
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if eO == 0 {
		cI = eQ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eR = eQ
	goto dk
dl:
	m.G0 = ac + 16
	eS = cI
	goto r
aY:
	H = G
	goto aZ
a1:
	eU = 0
	lK = m.G1
	if lK == 2 {
		goto dn
	}
	bn = ae
	eW = eU
do:
	lR = m.G1
	if lR == 2 {
		goto dp
	}
	eX = eU
dq:
	lY = m.G1
	if lY == 0 {
		goto dr
	}
	bo = eW
ds:
	l2 = m.G1
	eY = 0
	if base.B2i32(l2 == eY)|base.B2i32(eX == eY) != 0 {
		goto dt
	}
	af = bo
du:
	l5 = m.G1
	if l5 == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mg = m.G1
	if mg == 1 {
		g = ab
		h = e
		i = ae
		j = c
		k = H
		l = d
		n = 10
		goto a
	}
	e3 = e2
	goto a2
dn:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 8
	lO = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(eV)))
	lQ = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	bn = lP
	eW = lQ
	goto do
dw:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bn
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = bo
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 8
	e2 = 0
	goto s
dp:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 4
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	eX = lX
	goto dq
dr:
	lZ = *(*int32)(unsafe.Add(a, _consts[14]))
	bo = lZ
	goto ds
dt:
	cJ = 1
	m.StepsLeft = b - 1
	l3 = Fn4117(m, bo, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == cJ {
		goto dw
	}
	af = l3
	goto du
dv:
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if eZ&16384 != 0 {
		goto dx
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(af+16)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bn
	e0 = 1
dy:
	*(*int32)(unsafe.Add(a, uint32(af+12))) = e0
	e2 = af
	goto s
dx:
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ&-16744449 | 32768
	e0 = bn
	goto dy
a3:
	m.StepsLeft = b - 1
	mi = Fn5930(m, d, ab, bp)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		g = ab
		h = e
		i = bp
		j = c
		k = H
		l = d
		n = 11
		goto a
	}
	e4 = mi
	goto a4
a5:
	e5 = *(*int32)(unsafe.Add(a, _consts[17]))
	cK = base.B2i32(c != e5)
	if cK != 0 {
		ag = e5
		cL = cK
		goto a6
	}
	o = 5
	p = e
	r = cK
	s = c
	t = H
	u = d
	goto b
a7:
	bq = 0
	mm = m.G1
	if mm == 2 {
		goto dz
	}
	aJ = e
	bs = 5
	cM = bq
	e6 = bq
dA:
	mv = m.G1
	if mv == 2 {
		goto dB
	}
	e7 = bq
dC:
	mC = m.G1
	if mC == 0 {
		goto dD
	}
	ah = e6
	e9 = bq
dE:
	mE = m.G1
	if mE == 0 {
		goto dF
	}
	ai = bs
	cN = cM
dG:
	mG = m.G1
	fb = 0
	if base.B2i32(mG == fb)|base.B2i32(e7 == fb) != 0 {
		goto dH
	}
dI:
	mI = m.G1
	if mI == 0 {
		goto dJ
	}
	cO = ai
	fc = cN
dK:
	mL = m.G1
	if mL == 0 {
		goto dL
	}
	ff = cO
dM:
	cP = ff
t:
	mM = m.G1
	if mM == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mW = m.G1
	if mW == 1 {
		g = ag
		h = e
		i = cL
		j = c
		k = H
		l = d
		n = 12
		goto a
	}
	aj = fg
	goto a8
dz:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 16
	mq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(mq)))
	mr = *(*int32)(unsafe.Add(a, uint32(br)))
	ms = *(*int32)(unsafe.Add(a, uint32(br)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(br)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(br)+12))
	aJ = mr
	bs = ms
	cM = mt
	e6 = mu
	goto dA
dO:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = 0
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ah
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 16
	fg = 0
	goto u
dB:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	e7 = mB
	goto dC
dD:
	mD = m.G0
	e8 = mD - 16
	m.G0 = e8
	ah = e8
	e9 = base.B2i32(bs != 99)
	goto dE
dF:
	if e9 != 0 {
		cO = bs
		fc = cM
		goto dK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mF = *(*int32)(unsafe.Add(a, uint32(bt)+376))
	*(*int32)(unsafe.Add(a, uint32(bt)+380)) = mF
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	fa = ah + 12
	*(*int32)(unsafe.Add(a, uint32(bt)+552)) = fa
	ai = bt
	cN = fa
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn2183(m, aJ)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		goto dO
	}
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+552)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(ai)+384))
	*(*int32)(unsafe.Add(a, uint32(ai)+380)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cP = mK
	goto t
dL:
	fd = cO<<2 + aJ + 164
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if fc == 0 {
		cP = fe
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	ff = fe
	goto dM
dN:
	m.G0 = ah + 16
	fg = cP
	goto u
a9:
	I = H
	goto ba
bc:
	fi = 0
	m0 = m.G1
	if m0 == 2 {
		goto dP
	}
	bv = aj
	fk = fi
dQ:
	m7 = m.G1
	if m7 == 2 {
		goto dR
	}
	fl = fi
dS:
	ne = m.G1
	if ne == 0 {
		goto dT
	}
	bw = fk
dU:
	ng = m.G1
	fm = 0
	if base.B2i32(ng == fm)|base.B2i32(fl == fm) != 0 {
		goto dV
	}
	ak = bw
dW:
	nj = m.G1
	if nj == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nu = m.G1
	if nu == 1 {
		g = ag
		h = e
		i = aj
		j = c
		k = I
		l = d
		n = 13
		goto a
	}
	fr = fq
	goto bd
dP:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 8
	m4 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	m6 = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	bv = m5
	fk = m6
	goto dQ
dY:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = 0
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	nq = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bv
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = bw
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 8
	fq = 0
	goto v
dR:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	fl = nd
	goto dS
dT:
	nf = *(*int32)(unsafe.Add(a, _consts[14]))
	bw = nf
	goto dU
dV:
	cQ = 1
	m.StepsLeft = b - 1
	nh = Fn4117(m, bw, cQ, cQ)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == cQ {
		goto dY
	}
	ak = nh
	goto dW
dX:
	fn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fn&16384 != 0 {
		goto dZ
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = bv
	fo = 1
d0:
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = fo
	fq = ak
	goto v
dZ:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn&-16744449 | 32768
	fo = bv
	goto d0
be:
	m.StepsLeft = b - 1
	nw = Fn5930(m, d, ag, bx)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		g = ag
		h = e
		i = bx
		j = c
		k = I
		l = d
		n = 14
		goto a
	}
	fs = nw
	goto bf
bg:
	ft = *(*int32)(unsafe.Add(a, _consts[18]))
	cR = base.B2i32(c != ft)
	if cR != 0 {
		al = ft
		cS = cR
		goto bh
	}
	o = 6
	p = e
	r = cR
	s = c
	t = I
	u = d
	goto b
bi:
	by = 0
	nA = m.G1
	if nA == 2 {
		goto d1
	}
	aK = e
	bA = 6
	cT = by
	fu = by
d2:
	nJ = m.G1
	if nJ == 2 {
		goto d3
	}
	fv = by
d4:
	nQ = m.G1
	if nQ == 0 {
		goto d5
	}
	am = fu
	fx = by
d6:
	nS = m.G1
	if nS == 0 {
		goto d7
	}
	an = bA
	cU = cT
d8:
	nU = m.G1
	fz = 0
	if base.B2i32(nU == fz)|base.B2i32(fv == fz) != 0 {
		goto d9
	}
ea:
	nW = m.G1
	if nW == 0 {
		goto eb
	}
	cV = an
	fA = cU
ec:
	nZ = m.G1
	if nZ == 0 {
		goto ed
	}
	fD = cV
ee:
	cW = fD
w:
	n0 = m.G1
	if n0 == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oa = m.G1
	if oa == 1 {
		g = al
		h = e
		i = cS
		j = c
		k = I
		l = d
		n = 15
		goto a
	}
	ao = fE
	goto bj
d1:
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD - 16
	nE = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = *(*int32)(unsafe.Add(a, uint32(bz)))
	nG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	nI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aK = nF
	bA = nG
	cT = nH
	fu = nI
	goto d2
eg:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = 0
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aK
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = am
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	fE = 0
	goto x
d3:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	fv = nP
	goto d4
d5:
	nR = m.G0
	fw = nR - 16
	m.G0 = fw
	am = fw
	fx = base.B2i32(bA != 99)
	goto d6
d7:
	if fx != 0 {
		cV = bA
		fA = cT
		goto ec
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aK)))
	nT = *(*int32)(unsafe.Add(a, uint32(bB)+376))
	*(*int32)(unsafe.Add(a, uint32(bB)+380)) = nT
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	fy = am + 12
	*(*int32)(unsafe.Add(a, uint32(bB)+552)) = fy
	an = bB
	cU = fy
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn2183(m, aK)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		goto eg
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(an)+552)) = 0
	nX = *(*int32)(unsafe.Add(a, uint32(an)+384))
	*(*int32)(unsafe.Add(a, uint32(an)+380)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cW = nY
	goto w
ed:
	fB = cV<<2 + aK + 164
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fA == 0 {
		cW = fC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fD = fC
	goto ee
ef:
	m.G0 = am + 16
	fE = cW
	goto x
bk:
	v = I
	goto bl
bn:
	fG = 0
	oe = m.G1
	if oe == 2 {
		goto eh
	}
	bD = ao
	fI = fG
ei:
	ol = m.G1
	if ol == 2 {
		goto ej
	}
	fJ = fG
ek:
	os = m.G1
	if os == 0 {
		goto el
	}
	bE = fI
em:
	ou = m.G1
	fK = 0
	if base.B2i32(ou == fK)|base.B2i32(fJ == fK) != 0 {
		goto en
	}
	ap = bE
eo:
	ox = m.G1
	if ox == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oI = m.G1
	if oI == 1 {
		g = al
		h = e
		i = ao
		j = c
		k = v
		l = d
		n = 16
		goto a
	}
	fP = fO
	goto bo
eh:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 8
	oi = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(fH)))
	ok = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	bD = oj
	fI = ok
	goto ei
eq:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = bD
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = bE
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 8
	fO = 0
	goto y
ej:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 4
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	fJ = or
	goto ek
el:
	ot = *(*int32)(unsafe.Add(a, _consts[14]))
	bE = ot
	goto em
en:
	cX = 1
	m.StepsLeft = b - 1
	ov = Fn4117(m, bE, cX, cX)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == cX {
		goto eq
	}
	ap = ov
	goto eo
ep:
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fL&16384 != 0 {
		goto er
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = bD
	fM = 1
es:
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = fM
	fO = ap
	goto y
er:
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL&-16744449 | 32768
	fM = bD
	goto es
bp:
	m.StepsLeft = b - 1
	oK = Fn5930(m, d, al, bF)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		g = al
		h = e
		i = bF
		j = c
		k = v
		l = d
		n = 17
		goto a
	}
	fQ = oK
	goto bq
br:
	fR = *(*int32)(unsafe.Add(a, _consts[19]))
	cY = base.B2i32(c != fR)
	if cY != 0 {
		aq = fR
		cZ = cY
		goto bs
	}
	o = 7
	p = e
	r = cY
	s = c
	t = v
	u = d
	goto b
bt:
	bG = 0
	oO = m.G1
	if oO == 2 {
		goto et
	}
	aL = e
	bI = 7
	c0 = bG
	fS = bG
eu:
	oX = m.G1
	if oX == 2 {
		goto ev
	}
	fT = bG
ew:
	o4 = m.G1
	if o4 == 0 {
		goto ex
	}
	ar = fS
	fV = bG
ey:
	o6 = m.G1
	if o6 == 0 {
		goto ez
	}
	as = bI
	c1 = c0
eA:
	o8 = m.G1
	fX = 0
	if base.B2i32(o8 == fX)|base.B2i32(fT == fX) != 0 {
		goto eB
	}
eC:
	pa = m.G1
	if pa == 0 {
		goto eD
	}
	c2 = as
	fY = c1
eE:
	pd = m.G1
	if pd == 0 {
		goto eF
	}
	f1 = c2
eG:
	c3 = f1
z:
	pe = m.G1
	if pe == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	po = m.G1
	if po == 1 {
		g = aq
		h = e
		i = cZ
		j = c
		k = v
		l = d
		n = 18
		goto a
	}
	at = f2
	goto bu
et:
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR - 16
	oS = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(bH)))
	oU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aL = oT
	bI = oU
	c0 = oV
	fS = oW
	goto eu
eI:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aL
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ar
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 16
	f2 = 0
	goto A
ev:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 4
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	fT = o3
	goto ew
ex:
	o5 = m.G0
	fU = o5 - 16
	m.G0 = fU
	ar = fU
	fV = base.B2i32(bI != 99)
	goto ey
ez:
	if fV != 0 {
		c2 = bI
		fY = c0
		goto eE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	o7 = *(*int32)(unsafe.Add(a, uint32(bJ)+376))
	*(*int32)(unsafe.Add(a, uint32(bJ)+380)) = o7
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	fW = ar + 12
	*(*int32)(unsafe.Add(a, uint32(bJ)+552)) = fW
	as = bJ
	c1 = fW
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn2183(m, aL)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == 1 {
		goto eI
	}
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(as)+552)) = 0
	pb = *(*int32)(unsafe.Add(a, uint32(as)+384))
	*(*int32)(unsafe.Add(a, uint32(as)+380)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	c3 = pc
	goto z
eF:
	fZ = c2<<2 + aL + 164
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if fY == 0 {
		c3 = f0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f1 = f0
	goto eG
eH:
	m.G0 = ar + 16
	f2 = c3
	goto A
bv:
	f3 = v
	goto bw
bx:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 19) != 0 {
		goto eJ
	}
	gd = at
eK:
	bN = gd
	goto by
eJ:
	f4 = 0
	ps = m.G1
	if ps == 2 {
		goto eL
	}
	bL = at
	f6 = f4
eM:
	pz = m.G1
	if pz == 2 {
		goto eN
	}
	f7 = f4
eO:
	pG = m.G1
	if pG == 0 {
		goto eP
	}
	bM = f6
eQ:
	pI = m.G1
	f8 = 0
	if base.B2i32(pI == f8)|base.B2i32(f7 == f8) != 0 {
		goto eR
	}
	au = bM
eS:
	pL = m.G1
	if pL == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	pW = m.G1
	if pW == 1 {
		g = aq
		h = e
		i = at
		j = c
		k = v
		l = d
		n = 19
		goto a
	}
	gd = gc
	goto eK
eL:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 8
	pw = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(f5)))
	py = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	bL = px
	f6 = py
	goto eM
eU:
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = 0
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 4
	pS = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = bL
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = bM
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 8
	gc = 0
	goto B
eN:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 4
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	f7 = pF
	goto eO
eP:
	pH = *(*int32)(unsafe.Add(a, _consts[14]))
	bM = pH
	goto eQ
eR:
	c4 = 1
	m.StepsLeft = b - 1
	pJ = Fn4117(m, bM, c4, c4)
	a = m.M
	b = m.StepsLeft
	pK = m.G1
	if pK == c4 {
		goto eU
	}
	au = pJ
	goto eS
eT:
	f9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f9&16384 != 0 {
		goto eV
	}
	pM = *(*int32)(unsafe.Add(a, uint32(au+16)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = bL
	ga = 1
eW:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = ga
	gc = au
	goto B
eV:
	*(*int32)(unsafe.Add(a, uint32(au))) = f9&-16744449 | 32768
	ga = bL
	goto eW
bz:
	m.StepsLeft = b - 1
	pY = Fn5930(m, d, aq, bN)
	a = m.M
	b = m.StepsLeft
	pZ = m.G1
	if pZ == 1 {
		g = aq
		h = e
		i = bN
		j = c
		k = v
		l = d
		n = 20
		goto a
	}
	gf = pY
	goto bA
bB:
	gg = *(*int32)(unsafe.Add(a, _consts[20]))
	c5 = base.B2i32(c != gg)
	if c5 != 0 {
		av = gg
		J = c5
		goto bC
	}
	o = 8
	p = e
	r = c5
	s = c
	t = v
	u = d
	goto b
bD:
	bO = 0
	p2 = m.G1
	if p2 == 2 {
		goto eX
	}
	aM = e
	bQ = 8
	c6 = bO
	gh = bO
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	gi = bO
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	aw = gh
	gk = bO
e2:
	qk = m.G1
	if qk == 0 {
		goto e3
	}
	ax = bQ
	c7 = c6
e4:
	qm = m.G1
	gm = 0
	if base.B2i32(qm == gm)|base.B2i32(gi == gm) != 0 {
		goto e5
	}
e6:
	qo = m.G1
	if qo == 0 {
		goto e7
	}
	c8 = ax
	gn = c7
e8:
	qr = m.G1
	if qr == 0 {
		goto e9
	}
	gr = c8
fa:
	c9 = gr
C:
	qs = m.G1
	if qs == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	qC = m.G1
	if qC == 1 {
		g = av
		h = e
		i = J
		j = c
		k = v
		l = d
		n = 21
		goto a
	}
	ay = gs
	goto bE
eX:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 16
	p6 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aM = p7
	bQ = p8
	c6 = p9
	gh = qa
	goto eY
fc:
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = 0
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 4
	qy = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aM
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = aw
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 16
	gs = 0
	goto D
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	gi = qh
	goto e0
e1:
	qj = m.G0
	gj = qj - 16
	m.G0 = gj
	aw = gj
	gk = base.B2i32(bQ != 99)
	goto e2
e3:
	if gk != 0 {
		c8 = bQ
		gn = c6
		goto e8
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	ql = *(*int32)(unsafe.Add(a, uint32(bR)+376))
	*(*int32)(unsafe.Add(a, uint32(bR)+380)) = ql
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	gl = aw + 12
	*(*int32)(unsafe.Add(a, uint32(bR)+552)) = gl
	ax = bR
	c7 = gl
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn2183(m, aM)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		goto fc
	}
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(ax)+552)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(ax)+384))
	*(*int32)(unsafe.Add(a, uint32(ax)+380)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	c9 = qq
	goto C
e9:
	gp = c8<<2 + aM + 164
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if gn == 0 {
		c9 = gq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gr = gq
	goto fa
fb:
	m.G0 = aw + 16
	gs = c9
	goto D
bF:
	gt = J
	goto bG
bH:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(f == 22) != 0 {
		goto fd
	}
	gD = ay
fe:
	aN = gD
	goto bI
fd:
	gu = 0
	qG = m.G1
	if qG == 2 {
		goto ff
	}
	bT = ay
	gw = gu
fg:
	qN = m.G1
	if qN == 2 {
		goto fh
	}
	gx = gu
fi:
	qU = m.G1
	if qU == 0 {
		goto fj
	}
	bU = gw
fk:
	qW = m.G1
	gy = 0
	if base.B2i32(qW == gy)|base.B2i32(gx == gy) != 0 {
		goto fl
	}
	az = bU
fm:
	qZ = m.G1
	if qZ == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ra = m.G1
	if ra == 1 {
		g = av
		h = ay
		i = J
		j = c
		k = v
		l = d
		n = 22
		goto a
	}
	gD = gC
	goto fe
ff:
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ - 8
	qK = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(qK)))
	qL = *(*int32)(unsafe.Add(a, uint32(gv)))
	qM = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	bT = qL
	gw = qM
	goto fg
fo:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 4
	q6 = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bT
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = bU
	q7 = m.G2
	q8 = m.G2
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = q9 + 8
	gC = 0
	goto E
fh:
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ - 4
	qR = m.G2
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	gx = qT
	goto fi
fj:
	qV = *(*int32)(unsafe.Add(a, _consts[14]))
	bU = qV
	goto fk
fl:
	da = 1
	m.StepsLeft = b - 1
	qX = Fn4117(m, bU, da, da)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == da {
		goto fo
	}
	az = qX
	goto fm
fn:
	gz = *(*int32)(unsafe.Add(a, uint32(az)))
	if gz&16384 != 0 {
		goto fp
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(az+16)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = bT
	gA = 1
fq:
	*(*int32)(unsafe.Add(a, uint32(az+12))) = gA
	gC = az
	goto E
fp:
	*(*int32)(unsafe.Add(a, uint32(az))) = gz&-16744449 | 32768
	gA = bT
	goto fq
bJ:
	m.StepsLeft = b - 1
	rc = Fn5930(m, d, av, aN)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		g = av
		h = aN
		i = J
		j = c
		k = v
		l = d
		n = 23
		goto a
	}
	db = rc
	goto bK
W:
	rg = *(*int32)(unsafe.Add(a, _consts[15]))
	if rg != c {
		gF = bV
		y = bW
		z = bX
		q = c
		A = bY
		B = d
		goto ac
	}
	o = bV
	p = bW
	r = bX
	s = c
	t = bY
	u = d
	goto b
X:
	ri = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = ri
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, b4, 16790650, 0)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		g = b4
		h = bZ
		i = b0
		j = b1
		k = b2
		l = b3
		n = 24
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	rn = *(*int32)(unsafe.Add(a, _consts[12]))
	if rn == q {
		goto fr
	}
	ro = *(*int32)(unsafe.Add(a, _consts[16]))
	if ro == q {
		goto fs
	}
	rp = *(*int32)(unsafe.Add(a, _consts[17]))
	if rp == q {
		goto ft
	}
	rq = *(*int32)(unsafe.Add(a, _consts[18]))
	if rq == q {
		goto fu
	}
	rr = *(*int32)(unsafe.Add(a, _consts[19]))
	if rr == q {
		goto fv
	}
	gG = *(*int32)(unsafe.Add(a, _consts[20]))
	rs = base.B2i32(q != gG)
	if q != gG {
		dd = rs
		de = y
		b5 = z
		x = q
		b6 = A
		b7 = B
		goto e
	}
	o = 8
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fr:
	o = 3
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fs:
	o = 4
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
ft:
	o = 5
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fu:
	o = 6
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
fv:
	o = 7
	p = y
	r = z
	s = q
	t = A
	u = B
	goto b
ae:
	if x == 2 {
		gY = 0
		goto al
	}
	ru = *(*int32)(unsafe.Add(a, _consts[21]))
	aO = 0
	rv = m.G0
	df = rv - 16
	if x == aO {
		goto c
	}
	if x&3 != 0 {
		goto c
	}
	rw = *(*int32)(unsafe.Add(a, uint32(x)))
	if rw&31 != 20 {
		goto c
	}
	rx = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ca = rx
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = ca
	cb = ru
	dk = ca
	goto af
c:
	if 44799 < uint32(x) {
		goto fw
	}
	gH = 8
fx:
	b8 = int32(uint32(x) >> (uint(gH) % 32))
	if b8 == 0 {
		dj = aO
		goto G
	}
	ry = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(ry) <= uint32(b8) {
		dj = aO
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dg
	gI = dg + 20
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(dg+16))))
	if rz&1 == 0 {
		goto fy
	}
	dh = gI
fz:
	gJ = int32(uint32(b8) >> 9)
	rB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(rB) <= uint32(gJ) {
		b9 = aO
		goto H
	}
	rC = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	di = *(*int32)(unsafe.Add(a, uint32(rC+gJ<<2)))
	if di == 0 {
		b9 = aO
		goto H
	}
	gK = di + 20
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(di+16))))
	if rD&1 == 0 {
		goto fA
	}
	gL = gK
fB:
	b9 = gL + b8&511<<3 + 8
H:
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = df + 12
	if b9 == 0 {
		goto fC
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	dj = rF
G:
	ca = dj
	goto F
fw:
	gH = 12
	goto fx
fy:
	rA = *(*int32)(unsafe.Add(a, uint32(gI)))
	dh = rA
	goto fz
fA:
	rE = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = rE
	goto fB
fC:
	ca = 0
	goto F
ag:
	m.StepsLeft = b - 1
	Fn4979(m, cb, 16997493, aD)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		g = cb
		h = dk
		i = b5
		j = x
		k = b6
		l = b7
		n = 25
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cc = 0
	rK = m.G1
	if rK == 2 {
		goto fD
	}
	aP = p
	ce = o
	dl = cc
	gM = cc
fE:
	rT = m.G1
	if rT == 2 {
		goto fF
	}
	gN = cc
fG:
	r0 = m.G1
	if r0 == 0 {
		goto fH
	}
	aA = gM
	gP = cc
fI:
	r2 = m.G1
	if r2 == 0 {
		goto fJ
	}
	aB = ce
	dm = dl
fK:
	r4 = m.G1
	gR = 0
	if base.B2i32(r4 == gR)|base.B2i32(gN == gR) != 0 {
		goto fL
	}
fM:
	r6 = m.G1
	if r6 == 0 {
		goto fN
	}
	dn = aB
	gS = dm
fO:
	r9 = m.G1
	if r9 == 0 {
		goto fP
	}
	gV = dn
fQ:
	do = gV
I:
	sa = m.G1
	if sa == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	sk = m.G1
	if sk == 1 {
		g = o
		h = p
		i = r
		j = s
		k = t
		l = u
		n = 26
		goto a
	}
	gX = gW
	goto ak
fD:
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN - 16
	rO = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(rO)))
	rP = *(*int32)(unsafe.Add(a, uint32(cd)))
	rQ = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	rR = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = rP
	ce = rQ
	dl = rR
	gM = rS
	goto fE
fS:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = 0
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aP
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aA
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 16
	gW = 0
	goto J
fF:
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW - 4
	rX = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	gN = rZ
	goto fG
fH:
	r1 = m.G0
	gO = r1 - 16
	m.G0 = gO
	aA = gO
	gP = base.B2i32(ce != 99)
	goto fI
fJ:
	if gP != 0 {
		dn = ce
		gS = dl
		goto fO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cf)+376))
	*(*int32)(unsafe.Add(a, uint32(cf)+380)) = r3
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	gQ = aA + 12
	*(*int32)(unsafe.Add(a, uint32(cf)+552)) = gQ
	aB = cf
	dm = gQ
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn2183(m, aP)
	a = m.M
	b = m.StepsLeft
	r5 = m.G1
	if r5 == 1 {
		goto fS
	}
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(aB)+552)) = 0
	r7 = *(*int32)(unsafe.Add(a, uint32(aB)+384))
	*(*int32)(unsafe.Add(a, uint32(aB)+380)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	do = r8
	goto I
fP:
	gT = dn<<2 + aP + 164
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if gS == 0 {
		do = gU
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gV = gU
	goto fQ
fR:
	m.G0 = aA + 16
	gW = do
	goto J
am:
	m.G0 = aD + 16
	m.StepsLeft = b
	return gY
}
func Fn2659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b3, b4, b5, b6, b7, q, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var o, a4, a5, Q, a6, a7, R, cg, ch, ci, cj, ck, cl, cm, d, cn int32
	var co, a8, cp, a9, S, T, n, y, cq, ba, aG, cr, bb, cs, ct, bc int32
	var aH, U, cu, bd, u, be, bf, V, cv, cw, cx, r, W, cy, cz, X int32
	var cA, cB, bg, cC, aI, cD, cE, bh, cF, cG, bi, bj, bk, bl, Y, cH int32
	var cI, F, cJ, cK, cL, bm, bn, bo, z, aJ, cM, aK, aL, Z, cN, cO int32
	var aM, cP, aa, ab, cQ, bp, cR, aN, ac, cS, cT, ad, ae, G, cU, cV int32
	var cW, A, cX, cY, bq, aO, aP, br, bs, bt, H, I, J, cZ, bu, B int32
	var af, ag, c0, c1, c2, c3, v, k, l, c4, c5, c6, bv, c7, c8, aQ int32
	var aR, aS, bw, c9, ah, K, da, db, dc, dd, L, de, bx, df, dg, dh int32
	var di, by, bz, ai, C, w, dj, dk, aj, dl, dm, N, dn, do, dp, ak int32
	var dq, bA, dr, bB, bC, bD, al, aT, ds, dt, am, an, du, dv, dw, bE int32
	var bF, D, aU, dx, bG, dy, aV, bH, ao, ap, aq, dz, dA, bI, bJ, aW int32
	var dB, bK, ar, as, dC, bL, dD, dE, dF, bM, bN, at, O, au, dG, dH int32
	var av, dI, dJ, dK, bO, dL, bP, dM, bQ, bR, aw, x, p, dN, dO, ax int32
	var dP, dQ, dR, bS, dS, bT, dT, ay, dU, dV, dW, dX, dY, dZ, d0, bU int32
	var d1, d2, aX, d3, bV, d4, az, d5, d6, d7, P, d8, d9, ea, eb, aA int32
	var ec, ed, aB, ee, ef, eg, aY, eh, ei, ej, ek, el, bW, bX, bY, aZ int32
	var em, en, aC, eo, ep, a0, a1, eq, er, es, et, aD, E, eu, ev, ew int32
	var ex, aE, ey, ez, aF, eA, eB, eC, a2, eD, eE, eF, eG, eH, bZ, b0 int32
	var b1, b2, eI, eJ, a3, eK, eL, eM, e, f, g, h, i, j, eN, eO int32
	var eP, eQ, eR, eS, s, eT, eU, eV int32
	_, _, _, _, _, _, _, _, _, _ = cE, cF, dX, dZ, d1, d9, ei, ek, eE, eG
	t = 0
	b3 = m.G1
	if b3 == 2 {
		goto f
	}
	c = l0
	o = l1
	a4 = t
	a5 = t
	Q = t
	a6 = t
	a7 = t
	R = t
g:
	cg = m.G1
	if cg == 2 {
		goto h
	}
	d = t
i:
	cn = m.G1
	if cn == 0 {
		goto j
	}
	S = a4
	T = a5
	n = a6
	y = a7
k:
	cq = m.G1
	if T != 0 {
		goto l
	}
	ba = 1
m:
	aG = 0
	cr = m.G1
	if base.B2i32(cr == aG)|base.B2i32(d == aG) != 0 {
		goto n
	}
	bb = aG
o:
	if bb != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aH = S
	U = T
s:
	cu = m.G1
	if U != 0 {
		goto t
	}
	bd = 1
u:
	if bd != 0 {
		goto v
	}
	bn = aH
	bo = U
	z = Q
	aJ = R
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	aL = bn
	Z = bo
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	aa = aL
	ab = Z
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	ad = aa
	ae = ab
	G = z
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	A = ae
E:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	br = ad
	bs = A
	bt = G
G:
	H = br
	I = bs
	J = bt
b:
	cZ = m.G1
	if cZ != 0 {
		goto H
	}
	bu = n
I:
	B = bu
	af = I
	ag = J
c:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	v = af
	k = ag
	l = aJ
K:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	bv = o
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
	ah = bv
	K = B
O:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	dc = m.G1
	if dc == 0 {
		goto R
	}
	L = ah
S:
	de = m.G1
	if L != 0 {
		goto T
	}
	bx = 1
U:
	if bx != 0 {
		goto V
	}
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	ai = L
	C = K
	w = v
Y:
	dj = m.G1
	if dj == 0 {
		goto Z
	}
	aj = ai
aa:
	dl = m.G1
	if dl == 0 {
		goto ab
	}
	N = aj
ac:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
	ak = C
ae:
	dq = m.G1
	if dq == 0 {
		goto af
	}
	bB = ak
	bC = w
ag:
	bD = N
	al = bB
	aT = bC
ah:
	ds = m.G1
	if ds == 0 {
		goto ai
	}
	am = bD
	an = aT
aj:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	bE = al
al:
	bF = am
	D = bE
	aU = an
am:
	dx = m.G1
	if dx == 0 {
		goto an
	}
	bH = bF
ao:
	ao = bH
	ap = D
	aq = aU
d:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	bI = ao
	bJ = ap
	aW = aq
ar:
	dB = m.G1
	if dB == 0 {
		goto as
	}
	ar = bI
	as = bJ
at:
	dC = m.G1
	if ar != 0 {
		goto au
	}
	bL = 1
av:
	if bL != 0 {
		goto aw
	}
ax:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	at = ar
	O = as
	au = aW
az:
	dG = m.G1
	if dG == 0 {
		goto aA
	}
	av = at
aB:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
	bO = av
aD:
	dL = m.G1
	if dL == 0 {
		goto aE
	}
aF:
	bP = bO
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	aw = bP
	x = O
	p = au
aI:
	dN = m.G1
	if dN == 0 {
		goto aJ
	}
	ax = aw
aK:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
	bS = ax
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
aO:
	bT = bS
aP:
	dT = m.G1
	if dT != 0 {
		goto aQ
	}
	ay = base.B2i32(n == 0)
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	az = ay
aT:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 13) != 0 {
		goto aU
	}
	P = x
aV:
	d8 = m.G1
	if d8 == 0 {
		goto aW
	}
	aA = az
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	aB = aA
aZ:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 14) != 0 {
		goto a0
	}
	aY = P
a1:
	eh = m.G1
	if eh == 0 {
		goto a2
	}
	bX = aB
a3:
	bY = bX
	aZ = aY
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	aC = bY
a6:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 15) != 0 {
		goto a7
	}
a8:
	a0 = aC
	a1 = aZ
e:
	eq = m.G1
	if eq == 0 {
		goto a9
	}
	aD = a0
	E = a1
ba:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 16) != 0 {
		goto bb
	}
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	aE = aD
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	aF = aE
bg:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 17) != 0 {
		goto bh
	}
	a2 = E
bi:
	eD = m.G1
	if eD == 0 {
		goto bj
	}
	b0 = aF
bk:
	b1 = b0
	b2 = a2
bl:
	eI = m.G1
	if eI == 0 {
		goto bm
	}
	a3 = b1
bn:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 18) != 0 {
		goto bo
	}
bp:
	eM = m.G1
	if eM == 0 {
		goto bq
	}
br:
	m.StepsLeft = b
	return
f:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 32
	b7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = b8
	o = cf
	a4 = b9
	a5 = ca
	Q = cb
	a6 = cc
	a7 = cd
	R = ce
	goto g
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = i
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 32
	m.StepsLeft = b
	return
h:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	d = cm
	goto i
j:
	co = m.G0
	a8 = co - 16
	m.G0 = a8
	cp = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	S = a9
	T = base.B2i32(a9 == 0)
	n = cp
	y = a8
	goto k
l:
	ba = cq
	goto m
n:
	bb = ba
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		e = o
		f = S
		g = T
		h = Q
		i = R
		j = 0
		goto a
	}
	goto q
r:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aH = bc
	U = base.B2i32(bc == 0)
	goto s
t:
	bd = cu
	goto u
v:
	u = aH
	be = U
	bf = Q
	V = R
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto bt
	}
	r = be
	W = bf
bu:
	cy = m.G1
	if cy == 0 {
		goto bv
	}
	X = W
bw:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto bx
	}
	aI = X
by:
	cD = m.G1
	if cD == 0 {
		goto bz
	}
	bj = aI
	bk = V
bA:
	bl = bj
	Y = bk
bB:
	cH = m.G1
	if cH == 0 {
		goto bC
	}
	F = bl
bD:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 2) != 0 {
		goto bE
	}
bF:
	cL = m.G1
	if cL == 0 {
		goto bG
	}
	bm = u
bH:
	bn = bm
	bo = r
	z = F
	aJ = Y
	goto w
bt:
	cw = *(*int32)(unsafe.Add(a, _consts[25]))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	r = cx
	W = base.B2i32(cw == 0)
	goto bu
bv:
	if W != 0 {
		bl = W
		Y = V
		goto bB
	}
	cz = *(*int32)(unsafe.Add(a, _consts[26]))
	X = cz
	goto bw
bx:
	m.StepsLeft = b - 1
	cB = m.T0[X].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cC = m.G1
	if cC == bg {
		e = o
		f = u
		g = r
		h = X
		i = V
		j = bg
		goto a
	}
	aI = cB
	goto by
bz:
	cE = 20091080
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bh - aI
	cF = 20091116
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	bi = cG - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bi
	bj = bi
	bk = bh
	goto bA
bC:
	cI = *(*int32)(unsafe.Add(a, _consts[29]))
	F = cI
	goto bD
bE:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		e = o
		f = u
		g = r
		h = F
		i = Y
		j = 2
		goto a
	}
	goto bF
bG:
	if r != 0 {
		u = r
		be = r
		bf = F
		V = Y
		goto bs
	}
	bm = r
	goto bH
x:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aK)
	aL = aK
	Z = base.B2i32(o == aK)
	goto y
z:
	if Z != 0 {
		B = aL
		af = Z
		ag = z
		goto c
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+33)))
	aM = cO & 8
	if aM != 0 {
		B = 0
		af = aM
		ag = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aa = cP
	ab = aM
	goto A
B:
	if aa != 0 {
		H = aa
		I = ab
		J = z
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cR = base.B2i32(bp == 0)
	if bp == 0 {
		H = cR
		I = ab
		J = z
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)))
	cS = base.B2i32(ac == 0)
	if ac == 0 {
		H = aN
		I = ac
		J = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	ad = aN
	ae = cT
	G = y + 12
	goto C
D:
	m.StepsLeft = b - 1
	cV = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ad, 20, G)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		e = o
		f = ad
		g = ae
		h = G
		i = aJ
		j = 3
		goto a
	}
	A = cV
	goto E
F:
	cY = base.B2i32(A == 12)
	if A == 12 {
		H = cY
		I = A
		J = G
		goto b
	}
	bq = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aP = aO | A
	if aP != 0 {
		B = bq
		af = aP
		ag = aO
		goto c
	}
	br = bq
	bs = aP
	bt = aO
	goto G
H:
	bu = H
	goto I
J:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+232))
	v = c3
	k = c1
	l = c2
	goto K
L:
	m.StepsLeft = b - 1
	c5 = Fn2660(m, v, o, k, l, B)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		e = o
		f = B
		g = v
		h = k
		i = l
		j = 4
		goto a
	}
	bv = c5
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c8 + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aQ != 0 {
		goto bI
	}
	bw = aQ
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ah = c9
	K = bw
	goto O
bI:
	aR = aQ
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if aS != 0 {
		aR = aS
		goto bK
	}
	bw = aS
	goto bJ
P:
	m.StepsLeft = b - 1
	Fn2515(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		e = ah
		f = K
		g = v
		h = k
		i = l
		j = 5
		goto a
	}
	goto Q
R:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	L = base.B2i32(dd == 0)
	goto S
T:
	bx = de
	goto U
V:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 6) != 0 {
		goto bL
	}
bM:
	dh = m.G1
	if dh == 0 {
		bI = L
		bJ = K
		aW = v
		goto ar
	}
	goto W
bL:
	m.StepsLeft = b - 1
	Fn2582(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		e = L
		f = K
		g = v
		h = k
		i = l
		j = 6
		goto a
	}
	goto bM
X:
	by = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ai = base.B2i32(bz == 0)
	C = by
	w = bz
	goto Y
Z:
	if ai != 0 {
		ao = ai
		ap = C
		aq = w
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	aj = dk
	goto aa
ab:
	if aj != 0 {
		bD = aj
		al = C
		aT = w
		goto ah
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = dm
	goto ac
ad:
	m.StepsLeft = b - 1
	do = m.T0[N].(func(*base.Module, int32, int32) int32)(m, C, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		e = N
		f = C
		g = w
		h = k
		i = l
		j = 7
		goto a
	}
	ak = do
	goto ae
af:
	if ak != 0 {
		bF = N
		D = ak
		aU = w
		goto am
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = bA
	bC = dr
	goto ag
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	am = c + 88
	an = dt
	goto aj
ak:
	m.StepsLeft = b - 1
	dv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, al, am)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = am
		f = al
		g = an
		h = k
		i = l
		j = 8
		goto a
	}
	bE = dv
	goto al
an:
	bG = D&255 - 10
	switch bG {
	case 0, 3:
	default:
		ao = bG
		ap = D
		aq = aU
		goto d
	}
	dy = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	if D != 0 {
		goto bN
	}
	aV = 1382
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = aV
	bH = aV
	goto ao
bN:
	aV = 1381
	goto bO
ap:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		e = ao
		f = ap
		g = aq
		h = k
		i = l
		j = 9
		goto a
	}
	goto aq
as:
	bK = *(*int32)(unsafe.Add(a, _consts[30]))
	ar = base.B2i32(bK == 0)
	as = bK
	goto at
au:
	bL = dC
	goto av
aw:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 10) != 0 {
		goto bP
	}
bQ:
	goto ax
bP:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		e = ar
		f = as
		g = aW
		h = k
		i = l
		j = 10
		goto a
	}
	goto bQ
ay:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	at = base.B2i32(bN == 0)
	O = bM
	au = bN
	goto az
aA:
	if at != 0 {
		bP = at
		goto aG
	}
	dH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = dH
	goto aB
aC:
	m.StepsLeft = b - 1
	dJ = m.T0[av].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		e = av
		f = O
		g = au
		h = k
		i = l
		j = 11
		goto a
	}
	bO = dJ
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	goto aF
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aw = base.B2i32(bR == 0)
	x = bQ
	p = bR
	goto aI
aJ:
	if aw != 0 {
		bT = aw
		goto aP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = dO
	goto aK
aL:
	m.StepsLeft = b - 1
	dQ = m.T0[ax].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		e = ax
		f = x
		g = p
		h = k
		i = l
		j = 12
		goto a
	}
	bS = dQ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto aO
aQ:
	ay = bT
	goto aR
aS:
	if ay != 0 {
		a0 = ay
		a1 = x
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(n) < uint32(dV) {
		goto bR
	}
	dW = *(*int32)(unsafe.Add(a, _consts[32]))
	if !(uint32(dW) <= uint32(n)) {
		dX = 20091448
		dY = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, uint32(n))) = dY
		*(*int32)(unsafe.Add(a, _consts[33])) = n
		dZ = 20091084
		d0 = *(*int32)(unsafe.Add(a, _consts[34]))
		bU = 1
		*(*int32)(unsafe.Add(a, _consts[34])) = d0 - bU
		d1 = 20091452
		d2 = *(*int32)(unsafe.Add(a, _consts[35]))
		aX = d2 + bU
		*(*int32)(unsafe.Add(a, _consts[35])) = aX
		d3 = *(*int32)(unsafe.Add(a, _consts[36]))
		bV = base.B2i32(aX < d3)
		*(*int32)(unsafe.Add(a, _consts[37])) = bV
		a0 = bV
		a1 = aX
		goto e
	}
bR:
	d4 = *(*int32)(unsafe.Add(a, _consts[26]))
	az = d4
	goto aT
aU:
	m.StepsLeft = b - 1
	d6 = m.T0[az].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		e = az
		f = x
		g = p
		h = k
		i = l
		j = 13
		goto a
	}
	P = d6
	goto aV
aW:
	d9 = 20091088
	ea = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = ea - P
	eb = *(*int32)(unsafe.Add(a, _consts[25]))
	aA = base.B2i32(eb == 0)
	goto aX
aY:
	if aA != 0 {
		bY = aA
		aZ = P
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, _consts[26]))
	aB = ed
	goto aZ
a0:
	m.StepsLeft = b - 1
	ef = m.T0[aB].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		e = aB
		f = P
		g = p
		h = k
		i = l
		j = 14
		goto a
	}
	aY = ef
	goto a1
a2:
	ei = 20091080
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ej - aY
	ek = 20091116
	el = *(*int32)(unsafe.Add(a, _consts[28]))
	bW = el - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bW
	bX = bW
	goto a3
a5:
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	aC = en
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		e = aC
		f = aZ
		g = p
		h = k
		i = l
		j = 15
		goto a
	}
	goto a8
a9:
	er = *(*int32)(unsafe.Add(a, _consts[39]))
	es = *(*int32)(unsafe.Add(a, uint32(c)+228))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	aD = et
	E = er
	goto ba
bb:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		e = aD
		f = E
		g = p
		h = k
		i = l
		j = 16
		goto a
	}
	goto bc
bd:
	ex = *(*int32)(unsafe.Add(a, _consts[25]))
	aE = base.B2i32(ex == 0)
	goto be
bf:
	if aE != 0 {
		b1 = aE
		b2 = E
		goto bl
	}
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = ez
	goto bg
bh:
	m.StepsLeft = b - 1
	eB = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		e = aF
		f = E
		g = p
		h = k
		i = l
		j = 17
		goto a
	}
	a2 = eB
	goto bi
bj:
	eE = 20091080
	eF = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = eF - a2
	eG = 20091116
	eH = *(*int32)(unsafe.Add(a, _consts[28]))
	bZ = eH - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = bZ
	b0 = bZ
	goto bk
bm:
	eJ = *(*int32)(unsafe.Add(a, _consts[29]))
	a3 = eJ
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		e = a3
		f = b2
		g = p
		h = k
		i = l
		j = 18
		goto a
	}
	goto bp
bq:
	m.G0 = y + 16
	goto br
}
func Fn2830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, dI, dJ, dK, dL, dM, w, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var d, b0, b1, y, z, bi, K, b2, D, dW, dX, dY, dZ, d0, d1, d2 int32
	var e, d3, d4, b3, d5, d6, am, c, E, d7, b4, d8, d9, b5, ea, b6 int32
	var b7, L, an, eb, ec, ao, ed, ee, ap, ef, eg, b8, eh, bj, ei, ej int32
	var b9, ek, el, ca, cb, cc, cd, bk, em, en, aq, eo, ep, ce, aa, eq int32
	var cf, cg, N, ar, er, es, as, et, eu, at, ev, ew, ex, bl, ey, ez int32
	var ch, eA, eB, ci, cj, ck, cl, bm, eC, eD, au, eE, eF, cm, bn, eG int32
	var cn, av, eH, eI, eJ, eK, co, cp, cq, cr, ab, O, P, cs, bo, eL int32
	var ct, A, aw, eM, cu, cv, ax, ay, eN, cw, cx, eO, bp, bq, br, bs int32
	var eP, cy, eQ, eR, cz, cA, ac, Q, eS, cB, az, aA, eT, eU, eV, ad int32
	var eW, R, S, T, eX, cC, cD, cE, bt, cF, cG, cH, eY, eZ, cI, cJ int32
	var cK, cL, aB, bu, U, r, u, e0, bv, e1, e2, aC, e3, e4, e5, e6 int32
	var e7, e8, aD, e9, fa, fb, H, bw, aE, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, cM, fl, fm, ae, fn, cN, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, aF, fx, fy, fz, fA, fB, cO, aG, aH, fC, aI, aJ, fD, cP, fE int32
	var fF, fG, fH, fI, aK, fJ, fK, fL, fM, bx, by, aL, cQ, fN, fO, fP int32
	var fQ, fR, fS, fT, cR, fU, fV, bz, bA, fW, cS, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, aM, f5, f6, f7, f8, cT, cU, f9, ga, cV, bB, p, gb int32
	var V, gc, aN, gd, aO, ge, cW, aP, gf, bC, W, cX, cY, cZ, c0, bD int32
	var c1, c2, c3, bE, c4, c5, gg, af, c6, B, bF, gh, gi, gj, c7, c8 int32
	var c9, da, gk, db, dc, aQ, aR, bG, gl, gm, gn, gp, gq, gr, aS, gs int32
	var gt, gu, I, bH, aT, gv, gw, gx, gy, gz, gA, gB, gC, gD, dd, gE int32
	var gF, ag, gG, de, gH, gI, gJ, gK, gL, gM, gN, gO, gP, aU, gQ, gR int32
	var gS, gT, ah, X, s, gU, df, aV, aW, gV, aX, aY, gW, dg, gX, gY int32
	var gZ, g0, g1, aZ, g2, g3, g4, g5, bI, bJ, a0, dh, g6, g7, g8, g9 int32
	var ha, hb, hc, di, hd, he, bK, bL, hf, dj, hg, hh, hi, hj, hk, hl int32
	var hm, hn, a1, ho, hp, hq, hr, dk, bM, hs, dl, a2, J, ht, hu, bN int32
	var dm, hv, hw, dn, ai, hx, bO, hy, hz, hA, hB, hC, a3, hD, hE, hF int32
	var q, do, dp, hG, hH, hI, hJ, hK, hL, hM, a4, hN, dq, aj, a5, hO int32
	var dr, hP, ds, hQ, hR, bP, hS, bQ, hT, hU, dt, hV, du, F, hW, hX int32
	var hY, dv, hZ, h0, h1, h2, h3, dw, dx, h4, h5, h6, bR, bS, h7, h8 int32
	var h9, ia, ib, ic, a6, id, ie, ig, bT, ih, bU, ii, a7, a8, ij, ik int32
	var dy, dz, v, il, im, a9, ba, in, dA, io, ip, C, iq, ir, bb, is int32
	var it, bc, iu, iv, iw, bV, ix, iy, iz, iA, iB, dB, dC, dD, ak, iC int32
	var iD, bd, iE, iF, iG, al, iH, iI, be, iJ, iK, iL, bf, iM, iN, iO int32
	var iP, bW, iQ, bX, iR, iS, iT, dE, bg, iU, f, g, h, i, j, k int32
	var l, n, iV, iW, iX, iY, iZ, i0, x, i1, i2, i3 int32
	var i4, G, i5, Y, t, i6, dF, bY, i7, dG, bZ, i8, dH, i9, bh, o int64
	_, _, _, _, _, _ = ej, ek, ez, eA, iy, iA
	Z = 0
	dI = m.G1
	if dI == 2 {
		goto o
	}
	d = l0
	b0 = l1
	b1 = l2
	y = l3
	z = l4
	bi = Z
	K = Z
	b2 = Z
	D = Z
	G = 0
p:
	dW = m.G1
	if dW == 2 {
		goto q
	}
	e = Z
r:
	d3 = m.G1
	if d3 == 0 {
		goto s
	}
	am = b0
	c = b1
	E = b2
t:
	d7 = m.G1
	b4 = 0
	if base.B2i32(d7 == b4)|base.B2i32(e == b4) != 0 {
		goto u
	}
	b5 = am
v:
	ea = m.G1
	if ea == 0 {
		goto w
	}
	L = b5
	an = bi
x:
	eb = m.G1
	if eb == 0 {
		goto y
	}
	ao = an
z:
	ed = m.G1
	if ed == 0 {
		goto A
	}
	ap = ao
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	bj = ap
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	cb = bj
	cc = K
F:
	cd = cb
	bk = cc
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	aq = cd
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	ce = aq
	aa = bk
L:
	eq = m.G1
	if eq == 0 {
		goto M
	}
	N = L
	ar = ce
N:
	er = m.G1
	if er == 0 {
		goto O
	}
	as = ar
P:
	et = m.G1
	if et == 0 {
		goto Q
	}
	at = as
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bl = at
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
	cj = bl
	ck = aa
V:
	cl = cj
	bm = ck
W:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	au = cl
Y:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
aa:
	cm = au
	bn = bm
ab:
	eG = m.G1
	if eG == 0 {
		goto ac
	}
	av = N
ad:
	eH = m.G1
	if eH == 0 {
		goto ae
	}
	cp = av
	cq = cm
	Y = G
af:
	cr = cp
	ab = y
	O = z
	P = cq
	cs = bn
	bo = D
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	A = cr
	aw = cs
ai:
	eM = m.G1
	if eM == 0 {
		goto aj
	}
	ax = aw
	ay = bo
ak:
	eN = m.G1
	if eN == 0 {
		goto al
	}
	br = ax
	bs = ay
am:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 5) != 0 {
		goto an
	}
	cz = A
ao:
	cA = br
	ac = bs
	Q = cz
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	az = Q
	aA = cA
ar:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	ad = az
at:
	eW = m.G1
	if eW == 0 {
		goto au
	}
	R = ad
	S = aA
	T = ac
b:
	eX = m.G1
	if eX == 0 {
		goto av
	}
	cF = ab
	cG = O
	cH = P
aw:
	eY = m.G1
	if eY != 0 {
		goto ax
	}
	eZ = base.B2i32(Y == 0)
	if Y == 0 {
		goto ay
	}
	cI = 16812108
az:
	cJ = eZ
	cK = cI
aA:
	cL = cJ
	aB = cF
	bu = cG
	U = S
	r = T
	t = Y
	u = cK
aB:
	e0 = m.G1
	if e0 == 0 {
		goto aC
	}
	aC = cL
aD:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
aF:
	fB = m.G1
	if fB == 0 {
		goto aG
	}
	aG = aC
	aH = bu
aH:
	fC = m.G1
	if fC == 0 {
		goto aI
	}
	aI = aG
	aJ = aB
aJ:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 8) != 0 {
		goto aK
	}
aL:
	cT = aI
	cU = aJ
aM:
	f9 = m.G1
	if f9 == 0 {
		goto aN
	}
	bB = cT
	p = aH
aO:
	gb = m.G1
	if gb == 0 {
		goto aP
	}
	aQ = bB
	aR = cU
	bG = U
aQ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
aS:
	ah = aQ
	X = aR
	s = bG
c:
	gU = m.G1
	if gU == 0 {
		goto aT
	}
	aV = ah
	aW = p
aU:
	gV = m.G1
	if gV == 0 {
		goto aV
	}
	aX = aV
	aY = X
aW:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(e == 10) != 0 {
		goto aX
	}
aY:
	dk = aX
	bM = aY
aZ:
	hs = m.G1
	if hs == 0 {
		goto a0
	}
	a2 = dk
	J = aW
a1:
	ht = m.G1
	if ht == 0 {
		goto a2
	}
	ai = a2
a3:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 11) != 0 {
		goto a4
	}
	bU = J
a5:
	ii = m.G1
	if ii == 0 {
		dz = ai
		v = bU
		goto a6
	}
	a7 = ai
	a8 = bU
f:
	ij = m.G1
	if ij == 0 {
		goto a7
	}
	dy = a8
a8:
	dz = a7
	v = dy
a6:
	il = m.G1
	if il == 0 {
		goto a9
	}
	a9 = dz
	ba = bM
ba:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 12) != 0 {
		goto bb
	}
	C = a9
bc:
	iq = m.G1
	if iq == 0 {
		goto bd
	}
	bb = ba
be:
	is = m.G1
	if is == 0 {
		goto bf
	}
	bc = bb
bg:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 13) != 0 {
		goto bh
	}
	bV = u
bi:
	ix = m.G1
	if ix == 0 {
		goto bj
	}
	dC = bc
bk:
	dD = dC
	ak = bV
bl:
	iC = m.G1
	if iC == 0 {
		goto bm
	}
	bd = dD
bn:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 14) != 0 {
		goto bo
	}
bp:
	iG = m.G1
	if iG != 0 {
		goto bq
	}
	al = base.B2i32(C == 0)
br:
	iH = m.G1
	if iH == 0 {
		goto bs
	}
	be = d
bt:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(e == 15) != 0 {
		goto bu
	}
	bf = be
bv:
	iM = m.G1
	if iM == 0 {
		goto bw
	}
bx:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 16) != 0 {
		goto by
	}
	bW = bf
bz:
	iQ = m.G1
	if iQ == 0 {
		goto bA
	}
	bX = bW
bB:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 17) != 0 {
		goto bC
	}
	dE = C
bD:
	bg = dE
g:
	iU = m.G1
	if iU == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+32))
	i4 = *(*int64)(unsafe.Add(a, uint32(w)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = dN
	b0 = dV
	b1 = dO
	y = dP
	z = dQ
	bi = dR
	K = dS
	b2 = dT
	D = dU
	G = i4
	goto p
a:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = n
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = o
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 44
	m.StepsLeft = b
	return 0
q:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	e = d2
	goto r
s:
	d4 = m.G0
	b3 = d4 - 80
	m.G0 = b3
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = d6
	c = b3
	E = d5
	goto t
u:
	m.StepsLeft = b - 1
	d8 = Fn2248(m, am)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = d
		g = am
		h = y
		i = z
		j = bi
		k = K
		l = D
		o = G
		n = 0
		goto a
	}
	b5 = d8
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = b7
	an = base.B2i32(b7 == b6)
	goto x
y:
	if an != 0 {
		ce = an
		aa = K
		goto L
	}
	ec = *(*int32)(unsafe.Add(a, _consts[25]))
	ao = base.B2i32(ec == 0)
	goto z
A:
	if ao != 0 {
		cd = ao
		bk = K
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = ee
	goto B
C:
	m.StepsLeft = b - 1
	eg = m.T0[ap].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eh = m.G1
	if eh == b8 {
		f = d
		g = L
		h = y
		i = z
		j = ap
		k = K
		l = D
		o = G
		n = b8
		goto a
	}
	bj = eg
	goto D
E:
	ej = 20091080
	b9 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b9 - bj
	ek = 20091116
	el = *(*int32)(unsafe.Add(a, _consts[28]))
	ca = el - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ca
	cb = ca
	cc = b9
	goto F
H:
	en = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = en
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = d
		g = L
		h = y
		i = z
		j = aq
		k = bk
		l = D
		o = G
		n = 2
		goto a
	}
	goto K
M:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	N = cg
	ar = base.B2i32(cg == cf)
	goto N
O:
	if ar != 0 {
		cm = ar
		bn = aa
		goto ab
	}
	es = *(*int32)(unsafe.Add(a, _consts[25]))
	as = base.B2i32(es == 0)
	goto P
Q:
	if as != 0 {
		cl = as
		bm = aa
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, _consts[26]))
	at = eu
	goto R
S:
	m.StepsLeft = b - 1
	ew = m.T0[at].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		f = d
		g = N
		h = y
		i = z
		j = at
		k = aa
		l = D
		o = G
		n = 3
		goto a
	}
	bl = ew
	goto T
U:
	ez = 20091080
	ch = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ch - bl
	eA = 20091116
	eB = *(*int32)(unsafe.Add(a, _consts[28]))
	ci = eB - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ci
	cj = ci
	ck = ch
	goto V
X:
	eD = *(*int32)(unsafe.Add(a, _consts[29]))
	au = eD
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = d
		g = N
		h = y
		i = z
		j = au
		k = bm
		l = D
		o = G
		n = 4
		goto a
	}
	goto aa
ac:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cn
	av = base.B2i32(cn < y)
	goto ad
ae:
	if av == 0 {
		cL = av
		aB = y
		bu = z
		U = bn
		r = D
		t = G
		u = 16923275
		goto aB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)))
	i5 = int64(*(*uint16)(unsafe.Add(a, uint32(eI)+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+5)))
	co = base.B2i32(eK&32 == 0)<<2 + d
	cp = co
	cq = co + 16
	Y = int64(1) << (uint(i5) % 64) & 6147507316352636240
	goto af
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	A = ct
	aw = base.B2i32(ct == 0)
	goto ai
aj:
	if aw != 0 {
		R = A
		S = aw
		T = bo
		goto b
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	cv = 514
	ax = cu
	ay = base.B2i32(cu&cv != cv)
	goto ak
al:
	if ay != 0 {
		bp = ay
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	cx = base.B2i32(cw != 1)
	if cw != 1 {
		bp = cx
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cA = ax
	ac = cx
	Q = eO
	goto ap
j:
	bq = ax & 1
	if bq != 0 {
		R = A
		S = bq
		T = bp
		goto b
	}
	br = bq
	bs = bp
	goto am
an:
	cy = 1
	m.StepsLeft = b - 1
	eQ = Fn2203(m, A, cy)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == cy {
		f = d
		g = A
		h = ab
		i = O
		j = P
		k = br
		l = bs
		o = Y
		n = 5
		goto a
	}
	cz = eQ
	goto ao
aq:
	cB = base.B2i32(Q == 0)
	if Q == 0 {
		R = Q
		S = cB
		T = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	az = c + 48
	aA = cB
	goto ar
as:
	m.StepsLeft = b - 1
	eU = Fn2215(m, 16819910, az)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = d
		g = az
		h = ab
		i = O
		j = P
		k = aA
		l = ac
		o = Y
		n = 6
		goto a
	}
	ad = eU
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(P))) = ad
	if ad != 0 {
		R = ad
		S = aA
		T = ac
		goto b
	}
	bg = 7
	goto g
av:
	cC = 4
	cD = P + cC
	cE = O + cC
	bt = ab - 1
	if bt != 0 {
		cr = R
		ab = bt
		O = cE
		P = cD
		cs = S
		bo = T
		goto ag
	}
	cF = bt
	cG = cE
	cH = cD
	goto aw
ax:
	cJ = R
	cK = cH
	goto aA
ay:
	cI = 16923275
	goto az
aC:
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bv
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e2
	aC = c + 56
	goto aD
aE:
	e4 = m.G1
	if e4 == 2 {
		goto bF
	}
	H = aC
	bw = 16989778
	aE = 7
	dF = 0
bG:
	fc = m.G1
	if fc != 0 {
		goto bH
	}
	bY = base.I64_extend_i32_s(aE)
bI:
	fd = m.G1
	fe = m.G1
	if fe == 2 {
		goto bJ
	}
	cM = 0
bK:
	if base.B2i32(fd == 0)|base.B2i32(cM == 0) != 0 {
		goto bL
	}
	ae = aE
bM:
	fn = m.G1
	cN = 0
	if base.B2i32(fn == cN)&base.B2i32(cN < ae) != 0 {
		goto bN
	}
k:
	fA = m.G1
	if fA == 1 {
		f = d
		g = aC
		h = aB
		i = bu
		j = u
		k = U
		l = r
		o = t
		n = 7
		goto a
	}
	goto aF
bF:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 20
	e8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	fa = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	i6 = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	H = e9
	bw = fb
	aE = fa
	dF = i6
	goto bG
bO:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = bY
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	goto k
bH:
	bY = dF
	goto bI
bJ:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cM = fk
	goto bK
bL:
	m.StepsLeft = b - 1
	fl = Fn2204(m, H, bY)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bO
	}
	ae = fl
	goto bM
bN:
	if ae != 0 {
		goto bP
	}
bQ:
	fq = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ae + fq
	goto k
bP:
	fo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, fo+fp, bw, ae)
	goto bQ
aG:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = base.B2i32(cO == 0)
	aH = cO
	goto aH
aI:
	if aG != 0 {
		cT = aG
		cU = aB
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	aI = c + 56
	aJ = c + 32
	goto aJ
aK:
	cP = 0
	fE = m.G1
	if fE == 2 {
		goto bR
	}
	bx = aI
	by = 16958719
	aL = aJ
	cQ = cP
bS:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	cR = cP
bU:
	fU = m.G1
	if fU == 0 {
		goto bV
	}
	bA = cQ
bW:
	fW = m.G1
	cS = 0
	if base.B2i32(fW == cS)|base.B2i32(cR == cS) != 0 {
		goto bX
	}
bY:
	fY = m.G1
	if fY == 0 {
		goto bZ
	}
l:
	f8 = m.G1
	if f8 == 1 {
		f = d
		g = aI
		h = aJ
		i = aH
		j = u
		k = U
		l = r
		o = t
		n = 8
		goto a
	}
	goto aL
bR:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	fK = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	bx = fJ
	by = fK
	aL = fL
	cQ = fM
	goto bS
b0:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bA
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 16
	goto l
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cR = fT
	goto bU
bV:
	fV = m.G0
	bz = fV - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aL
	bA = bz
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn2199(m, bx, by, aL)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto b0
	}
	goto bY
bZ:
	m.G0 = bA + 16
	goto l
aN:
	ga = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(ga)))
	bB = base.B2i32(cV == 0)
	p = cV
	goto aO
aP:
	if bB == 0 {
		goto b1
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	da = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gk = base.B2i32(uint32(c9) < uint32(da))
	if uint32(c9) < uint32(da) {
		ah = c8
		X = gk
		s = U
		goto c
	}
	db = c8
	dc = U
b2:
	aQ = db
	aR = c + 56
	bG = dc
	goto aQ
b1:
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p&3 == 0 {
		W = p
		goto d
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if gc == 0 {
		goto b3
	}
	aN = p + 1
	if aN&3 == 0 {
		W = aN
		goto d
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gd == 0 {
		af = aN
		goto e
	}
	aO = p + 2
	if aO&3 == 0 {
		W = aO
		goto d
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ge == 0 {
		af = aO
		goto e
	}
	cW = 3
	aP = p + cW
	if aP&cW == 0 {
		W = aP
		goto d
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gf == 0 {
		af = aP
		goto e
	}
	bC = p + 4
	if bC&3 != 0 {
		af = bC
		goto e
	}
	W = bC
d:
	cX = W - 5
	cY = W - 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 4
	c0 = cX + cZ
	bD = cY + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	c2 = -2139062144
	if (16843008-c1|c1)&c2 == c2 {
		cX = c0
		cY = bD
		goto b4
	}
	c3 = c0
	bE = bD
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = 1
	c5 = c3 + c4
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if gg != 0 {
		c3 = c5
		bE = bE + c4
		goto b5
	}
	af = c5
e:
	c6 = af - p
b6:
	B = c6 & 1073741823
	bF = V + B
	gh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if uint32(gh) <= uint32(bF) {
		db = B
		dc = V
		goto b2
	}
	if B == 0 {
		ah = B
		X = bF
		s = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bF
	gi = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		X = gi
		s = V
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c7 = V + gj
	base.MemoryCopy(m, c7, p, B)
	ah = B
	X = c7
	s = V
	goto c
b3:
	c6 = 0
	goto b6
aR:
	gm = m.G1
	if gm == 2 {
		goto b7
	}
	I = aR
	bH = p
	aT = aQ
	dG = 0
b8:
	gv = m.G1
	if gv != 0 {
		goto b9
	}
	bZ = base.I64_extend_i32_s(aT)
ca:
	gw = m.G1
	gx = m.G1
	if gx == 2 {
		goto cb
	}
	dd = 0
cc:
	if base.B2i32(gw == 0)|base.B2i32(dd == 0) != 0 {
		goto cd
	}
	ag = aT
ce:
	gG = m.G1
	de = 0
	if base.B2i32(gG == de)&base.B2i32(de < ag) != 0 {
		goto cf
	}
m:
	gT = m.G1
	if gT == 1 {
		f = d
		g = aQ
		h = aR
		i = p
		j = u
		k = bG
		l = r
		o = t
		n = 9
		goto a
	}
	goto aS
b7:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 20
	gr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	gt = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	i7 = *(*int64)(unsafe.Add(a, uint32(aS)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	I = gs
	bH = gu
	aT = gt
	dG = i7
	goto b8
cg:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = I
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(aU)+12)) = bZ
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	goto m
b9:
	bZ = dG
	goto ca
cb:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	dd = gD
	goto cc
cd:
	m.StepsLeft = b - 1
	gE = Fn2204(m, I, bZ)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto cg
	}
	ag = gE
	goto ce
cf:
	if ag != 0 {
		goto ch
	}
ci:
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ag + gJ
	goto m
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, gH+gI, bH, ag)
	goto ci
aT:
	df = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = base.B2i32(df == 0)
	aW = df
	goto aU
aV:
	if aV != 0 {
		dk = aV
		bM = X
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	aX = c + 56
	aY = c + 16
	goto aW
aX:
	dg = 0
	gX = m.G1
	if gX == 2 {
		goto cj
	}
	bI = aX
	bJ = u
	a0 = aY
	dh = dg
ck:
	g6 = m.G1
	if g6 == 2 {
		goto cl
	}
	di = dg
cm:
	hd = m.G1
	if hd == 0 {
		goto cn
	}
	bL = dh
co:
	hf = m.G1
	dj = 0
	if base.B2i32(hf == dj)|base.B2i32(di == dj) != 0 {
		goto cp
	}
cq:
	hh = m.G1
	if hh == 0 {
		goto cr
	}
n:
	hr = m.G1
	if hr == 1 {
		f = d
		g = aX
		h = aY
		i = aW
		j = u
		k = s
		l = r
		o = t
		n = 10
		goto a
	}
	goto aY
cj:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 16
	g1 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	bI = g2
	bJ = g3
	a0 = g4
	dh = g5
	goto ck
cs:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bL
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	goto n
cl:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	di = hc
	goto cm
cn:
	he = m.G0
	bK = he - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = a0
	bL = bK
	goto co
cp:
	m.StepsLeft = b - 1
	Fn2199(m, bI, bJ, a0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto cs
	}
	goto cq
cr:
	m.G0 = bL + 16
	goto n
a0:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = base.B2i32(dl == 0)
	J = dl
	goto a1
a2:
	if a2 != 0 {
		a7 = a2
		a8 = J
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(J+hu))) = uint8(bN)
	dm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hv = base.B2i32(dm == bN)
	if dm == bN {
		a7 = hv
		a8 = J
		goto f
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+77)))
	dn = hw & 4
	if dn != 0 {
		a7 = dn
		a8 = J
		goto f
	}
	ai = c + 56
	goto a3
a4:
	bO = 0
	hy = m.G1
	if hy == 2 {
		goto ct
	}
	q = ai
	do = bO
	dp = bO
	dH = 0
cu:
	hG = m.G1
	if hG == 2 {
		goto cv
	}
	a4 = bO
cw:
	hN = m.G1
	if hN == 0 {
		goto cx
	}
	aj = do
	a5 = dp
	bh = dH
cy:
	hO = m.G1
	if a5 != 0 {
		goto cz
	}
	dr = 1
cA:
	if dr != 0 {
		goto cB
	}
	bQ = aj
cC:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(a4 == 1) != 0 {
		goto cD
	}
	du = bQ
cE:
	F = du
cF:
	hW = m.G1
	hX = m.G1
	if hX != 0 {
		goto cG
	}
	if F != 0 {
		goto cH
	}
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(h2)
	h3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = base.B2i32(h3 == 0)
cI:
	if dw != 0 {
		goto cJ
	}
	dx = 1
cK:
	if dx != 0 {
		goto cL
	}
cM:
	h6 = m.G1
	if h6 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ih = m.G1
	if ih == 1 {
		f = d
		g = ai
		h = bM
		i = J
		j = u
		k = s
		l = r
		o = t
		n = 11
		goto a
	}
	bU = bT
	goto a5
ct:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 20
	hC = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(a3)))
	hE = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	i8 = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	q = hD
	do = hF
	dp = hE
	dH = i8
	goto cu
i:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bS
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(a6)+12)) = bh
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	bT = 0
	goto h
cv:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	a4 = hM
	goto cw
cx:
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = dq
	a5 = base.B2i32(dq == 0)
	bh = i9 + 1
	goto cy
cz:
	dr = hO
	goto cA
cB:
	hP = m.G1
	ds = 0
	if base.B2i32(hP == ds)|base.B2i32(a4 == ds) != 0 {
		goto cO
	}
	bP = aj
cP:
	hS = m.G1
	if hS == 0 {
		F = bP
		goto cF
	}
	bQ = bP
	goto cC
cO:
	m.StepsLeft = b - 1
	hQ = Fn2210(m, aj, bh)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bR = aj
		bS = 0
		goto i
	}
	bP = hQ
	goto cP
cD:
	m.StepsLeft = b - 1
	hU = Fn2194(m, bh)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hV = m.G1
	if hV == dt {
		bR = bQ
		bS = dt
		goto i
	}
	du = hU
	goto cE
cG:
	dw = a5
	goto cI
cH:
	hY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dv = hY + 1
	if dv != 0 {
		goto cQ
	}
cR:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+21)))
	h1 = h0 | 4
	*(*uint8)(unsafe.Add(a, uint32(q)+21)) = uint8(h1)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	bT = F
	goto h
cQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	base.MemoryCopy(m, F, hZ, dv)
	goto cR
cJ:
	dx = hW
	goto cK
cL:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(a4 == 2) != 0 {
		goto cS
	}
cT:
	goto cM
cS:
	m.StepsLeft = b - 1
	Fn2206(m, q)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		bR = F
		bS = 2
		goto i
	}
	goto cT
cN:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	bT = F
	goto h
a7:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dy = ik
	goto a8
a9:
	if v != 0 {
		im = *(*int32)(unsafe.Add(a, uint32(E)+12))
		a9 = im
		ba = d + 4
		goto ba
	}
	bg = 7
	goto g
bb:
	dA = 0
	m.StepsLeft = b - 1
	io = Fn2241(m, a9, v, -1, 128, dA, ba, dA)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		f = d
		g = a9
		h = ba
		i = v
		j = u
		k = s
		l = r
		o = t
		n = 12
		goto a
	}
	C = io
	goto bc
bd:
	ir = *(*int32)(unsafe.Add(a, _consts[25]))
	bb = base.B2i32(ir == 0)
	goto be
bf:
	if bb != 0 {
		dD = bb
		ak = u
		goto bl
	}
	it = *(*int32)(unsafe.Add(a, _consts[26]))
	bc = it
	goto bg
bh:
	m.StepsLeft = b - 1
	iv = m.T0[bc].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		f = d
		g = C
		h = bc
		i = v
		j = u
		k = s
		l = r
		o = t
		n = 13
		goto a
	}
	bV = iv
	goto bi
bj:
	iy = 20091080
	iz = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = iz - bV
	iA = 20091116
	iB = *(*int32)(unsafe.Add(a, _consts[28]))
	dB = iB - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = dB
	dC = dB
	goto bk
bm:
	iD = *(*int32)(unsafe.Add(a, _consts[29]))
	bd = iD
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = d
		g = C
		h = bd
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 14
		goto a
	}
	goto bp
bq:
	al = bd
	goto br
bs:
	if al != 0 {
		bX = d
		goto bB
	}
	iI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	be = iI
	goto bt
bu:
	m.StepsLeft = b - 1
	iK = Fn2265(m, be)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = be
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 15
		goto a
	}
	bf = iK
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	goto bx
by:
	m.StepsLeft = b - 1
	iO = Fn2215(m, 16819910, c)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		f = bf
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 16
		goto a
	}
	bW = iO
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bW
	bg = C
	goto g
bC:
	m.StepsLeft = b - 1
	iS = Fn2831(m, bX)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		f = bX
		g = C
		h = al
		i = v
		j = ak
		k = s
		l = r
		o = t
		n = 17
		goto a
	}
	dE = iS
	goto bD
bE:
	m.G0 = c + 80
	m.StepsLeft = b
	return bg
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, ct, cu, cv, cw, cx, u, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, e, r, x, d, bn, bo, y, z, v, A, cI, cJ, cK, cL, cM int32
	var cN, cO, f, cP, cQ, bp, cR, b, s, cS, cT, bq, br, cU, H, an int32
	var B, F, cV, bs, cW, cX, ao, cY, bt, bu, I, bv, L, bw, cZ, bx int32
	var c0, ap, N, c1, by, c2, c3, bz, c4, aV, c5, aq, c6, bA, J, bB int32
	var bC, bD, bE, ar, c7, c8, O, c9, da, db, bF, aW, bG, bH, bI, bJ int32
	var aX, aY, dc, dd, de, df, dg, bK, bL, dh, bM, di, dj, bN, aZ, dk int32
	var dl, as, P, Q, dm, bO, dn, do, dp, dq, dr, ds, at, a0, a1, a2 int32
	var a3, a4, a5, dt, du, au, dv, dw, dx, a6, dy, av, a7, a8, aw, a9 int32
	var ba, bb, bc, dz, dA, ax, dB, dC, dD, bd, dE, bP, ay, be, C, az int32
	var aA, aB, aC, dF, dG, dH, aD, aE, dI, dJ, dK, R, dL, bQ, dM, S int32
	var T, dN, bR, dO, dP, dQ, bS, dR, bT, dS, dT, U, bU, aF, aG, bV int32
	var D, aH, aI, aJ, aK, dU, dV, dW, aL, aM, dX, dY, dZ, V, d0, bW int32
	var d1, W, X, d2, bX, d3, d4, d5, bY, d6, bZ, d7, d8, Y, b0, b1 int32
	var Z, b2, t, aa, ab, ac, ad, d9, b3, ea, aN, ae, eb, ec, ed, aO int32
	var aP, ee, b4, ef, eg, af, eh, b5, ei, ag, ah, ej, b6, ek, el, em int32
	var b7, en, b8, eo, ep, ai, b9, ca, cb, bf, eq, cc, er, aj, ak, es int32
	var cd, et, ce, eu, ev, cf, ew, cg, ex, ey, aQ, ch, ci, bg, cj, G int32
	var bh, bi, bj, bk, ez, eA, ck, eB, cl, cm, eC, aR, aS, al, eD, cn int32
	var eE, co, eF, eG, bl, eH, aT, eI, eJ, am, cp, cq, aU, cr, eK, eL int32
	var eM, eN, eO, cs, bm, eP, eQ, q, eR, g, h, i, j, k, l, n int32
	var o, p, eS, eT, eU, eV, eW, eX, w, eY, eZ, e0 int32
	var K int64
	E = 0
	ct = m.G1
	if ct == 2 {
		goto d
	}
	e = l0
	r = l1
	x = l2
	d = l3
	bn = E
	bo = E
	y = E
	z = E
	v = E
	A = E
e:
	cI = m.G1
	if cI == 2 {
		goto f
	}
	f = E
g:
	cP = m.G1
	if cP == 0 {
		goto h
	}
	b = bn
	s = bo
i:
	cS = m.G1
	if cS == 0 {
		goto j
	}
	H = x
	an = y
	B = z
	F = A
k:
	cV = m.G1
	bs = 0
	if base.B2i32(cV == bs)|base.B2i32(f == bs) != 0 {
		goto l
	}
m:
	cX = m.G1
	if cX != 0 {
		goto n
	}
	ao = base.B2i32(H < 2)
o:
	cY = m.G1
	if cY == 0 {
		goto p
	}
	bt = r
	bu = ao
q:
	I = bt
	bv = H
	L = bu
	bw = v
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = m.G1
	if cZ == 0 {
		goto s
	}
	ap = bv
	N = bw
t:
	c1 = m.G1
	if N != 0 {
		goto u
	}
	by = 1
v:
	if by != 0 {
		goto w
	}
	aq = ap
x:
	c6 = m.G1
	if c6 == 0 {
		goto y
	}
	bC = aq
	bD = N
z:
	bE = bC
	ar = bD
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	O = bE
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	db = m.G1
	if db == 0 {
		goto F
	}
	bG = I
	bH = L
G:
	bI = bG
	bJ = O
	aX = bH
	aY = ar
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	as = e
	P = bI
	Q = bJ
J:
	dm = m.G1
	if as != 0 {
		goto K
	}
	bO = 1
L:
	if bO != 0 {
		goto M
	}
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	at = as
	a0 = P
	a1 = Q
	a2 = aX
	a3 = B
	a4 = aY
	a5 = F
P:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	au = a0
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	a6 = d
T:
	dy = m.G1
	if dy == 0 {
		q = a6
		goto b
	}
	av = at
	a7 = au
	a8 = a1
	aw = a6
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
U:
	dz = m.G1
	if dz == 0 {
		goto V
	}
	ax = a7
W:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	bd = aw
Y:
	dE = m.G1
	if dE == 0 {
		q = bd
		goto b
	}
	bP = av
	ay = ax
	be = a8
	C = bd
	az = a9
	aA = ba
	aB = bb
	aC = bc
Z:
	dF = m.G1
	if dF == 0 {
		goto aa
	}
	aD = bP
	aE = ay
ab:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	R = aE
ad:
	dL = m.G1
	if dL == 0 {
		goto ae
	}
	S = aD
	T = be
af:
	dN = m.G1
	if S != 0 {
		goto ag
	}
	bR = 1
ah:
	if bR != 0 {
		goto ai
	}
	bT = S
aj:
	dS = m.G1
	if dS == 0 {
		goto ak
	}
	aF = bT
	aG = R
	bV = T
	D = C
	aH = az
	aI = aA
	aJ = aB
	aK = aC
al:
	dU = m.G1
	if dU == 0 {
		goto am
	}
	aL = aG
	aM = bV
an:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	V = aL
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	W = aF
	X = aM
ar:
	d2 = m.G1
	if W != 0 {
		goto as
	}
	bX = 1
at:
	if bX != 0 {
		goto au
	}
	bZ = W
av:
	d7 = m.G1
	if d7 == 0 {
		goto aw
	}
	b1 = bZ
	Z = V
	b2 = X
	t = D
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
ax:
	d9 = m.G1
	if d9 == 0 {
		goto ay
	}
	aN = b1
	ae = b2
az:
	eb = m.G1
	if eb == 0 {
		goto aA
	}
	aO = aN
	aP = Z
aB:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
	af = aP
aD:
	eh = m.G1
	if eh == 0 {
		goto aE
	}
	ag = aO
	ah = ae
aF:
	ej = m.G1
	if ag != 0 {
		goto aG
	}
	b6 = 1
aH:
	if b6 != 0 {
		goto aI
	}
	b8 = ag
aJ:
	eo = m.G1
	if eo == 0 {
		goto aK
	}
	ca = b8
	cb = af
	bf = ah
aL:
	eq = m.G1
	if eq == 0 {
		goto aM
	}
	aj = ca
	ak = cb
aN:
	es = m.G1
	if aj != 0 {
		goto aO
	}
	cd = 1
aP:
	if cd != 0 {
		goto aQ
	}
	cg = aj
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	ci = cg
	bg = ak
	cj = bf
	G = t
	bh = aa
	bi = ab
	bj = ac
	bk = ad
aT:
	ez = m.G1
	if ez == 0 {
		goto aU
	}
	aR = ci
	aS = bg
	al = cj
aV:
	eD = m.G1
	if al != 0 {
		goto aW
	}
	cn = 1
aX:
	if cn != 0 {
		goto aY
	}
	aT = aS
aZ:
	eI = m.G1
	if eI == 0 {
		goto a0
	}
	cq = al
a1:
	aU = aT
	cr = cq
a2:
	eK = m.G1
	if eK == 0 {
		goto a3
	}
	bm = aU
a4:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 14) != 0 {
		goto a5
	}
a6:
	q = G
b:
	eR = m.G1
	if eR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = cy
	r = cH
	x = cz
	d = cA
	bn = cB
	bo = cC
	y = cD
	z = cE
	v = cF
	A = cG
	goto e
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = p
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 40
	m.StepsLeft = c
	return 0
f:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	f = cO
	goto g
h:
	cQ = m.G0
	bp = cQ + -64
	m.G0 = bp
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = cR
	s = bp
	goto i
j:
	switch x {
	case 0:
	case 1:
		b1 = e
		Z = r
		b2 = x
		t = d
		aa = y
		ab = z
		ac = v
		ad = A
		goto ax
	case 2:
		aF = e
		aG = r
		bV = x
		D = d
		aH = y
		aI = z
		aJ = v
		aK = A
		goto al
	case 3:
		bP = e
		ay = r
		be = x
		C = d
		az = y
		aA = z
		aB = v
		aC = A
		goto Z
	case 4:
		ci = e
		bg = r
		cj = x
		G = d
		bh = y
		bi = z
		bj = v
		bk = A
		goto aT
	case 5:
		at = e
		a0 = r
		a1 = x
		a2 = y
		a3 = z
		a4 = v
		a5 = A
		goto P
	default:
		av = e
		a7 = r
		a8 = x
		aw = d
		a9 = y
		ba = z
		bb = v
		bc = A
		goto U
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+64))
	br = bq - 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = br
	cU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	H = cT
	an = cU
	B = br
	F = bq
	goto k
l:
	m.StepsLeft = c - 1
	Fn2990(m, e, an, d)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = e
		h = r
		i = H
		j = d
		k = an
		l = B
		n = v
		o = F
		p = 0
		goto a
	}
	goto m
n:
	ao = an
	goto o
p:
	if ao != 0 {
		bI = r
		bJ = H
		aX = ao
		aY = v
		goto H
	}
	bt = r + 24
	bu = H - 1
	goto q
s:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ap = bx
	N = base.B2i32(bx < c0)
	goto t
u:
	by = c1
	goto v
w:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 1) != 0 {
		goto a8
	}
	aV = ap
a9:
	c5 = m.G1
	if c5 == 0 {
		bE = aV
		ar = N
		goto A
	}
	aq = aV
	goto x
a8:
	m.StepsLeft = c - 1
	c3 = Fn2425(m, b, 52, d, B, 0)
	a = m.M
	c = m.StepsLeft
	bz = 1
	c4 = m.G1
	if c4 == bz {
		g = e
		h = I
		i = ap
		j = d
		k = L
		l = B
		n = N
		o = F
		p = bz
		goto a
	}
	aV = c3
	goto a9
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = bA + aq*20
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(J))) = 52
	bC = J
	bD = bA
	goto z
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(I)))
	O = c8
	goto C
D:
	m.StepsLeft = c - 1
	Fn2990(m, e, O, d)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = e
		h = I
		i = O
		j = d
		k = L
		l = B
		n = ar
		o = F
		p = 2
		goto a
	}
	goto E
F:
	bF = I + 16
	aW = L - 1
	if aW != 0 {
		I = bF
		bv = O
		L = aW
		bw = ar
		goto r
	}
	bG = bF
	bH = aW
	goto G
I:
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+83)))
	if de != 0 {
		goto ba
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bK = 20
	bL = df + dg*bK - bK
bb:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dh != 81 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM <= 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(di+bM*20-18))) = uint16(dj)
c:
	bN = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	dl = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	as = base.B2i32(bN <= dk+dl)
	P = aZ
	Q = bN - F
	goto J
ba:
	bL = 20091496
	goto bb
K:
	bO = dm
	goto L
M:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 3) != 0 {
		goto bc
	}
bd:
	dp = m.G1
	if dp == 0 {
		q = d
		goto b
	}
	goto N
bc:
	m.StepsLeft = c - 1
	Fn3178(m, P, b, Q)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = as
		h = P
		i = Q
		j = d
		k = aX
		l = B
		n = aY
		o = F
		p = 3
		goto a
	}
	goto bd
O:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+72))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(dr+Q<<2))) = ds
	q = d
	goto b
Q:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = a0
	du = 158
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(du)
	au = s + 8
	goto R
S:
	m.StepsLeft = c - 1
	dw = Fn3159(m, at, au, d)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = at
		h = au
		i = a1
		j = d
		k = a2
		l = a3
		n = a4
		o = a5
		p = 4
		goto a
	}
	a6 = dw
	goto T
V:
	dA = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ax = dA
	goto W
X:
	m.StepsLeft = c - 1
	dC = Fn3159(m, av, ax, aw)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = av
		h = ax
		i = a8
		j = aw
		k = a9
		l = ba
		n = bb
		o = bc
		p = 5
		goto a
	}
	bd = dC
	goto Y
aa:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	aD = dG
	aE = dH
	goto ab
ac:
	m.StepsLeft = c - 1
	dJ = Fn3226(m, 0, aD, aE, -1)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = aD
		h = aE
		i = be
		j = C
		k = az
		l = aA
		n = aB
		o = aC
		p = 6
		goto a
	}
	R = dJ
	goto ad
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = base.B2i32(bQ < dM)
	T = bQ
	goto af
ag:
	bR = dN
	goto ah
ai:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto be
	}
	bS = S
bf:
	dR = m.G1
	if dR == 0 {
		q = C
		goto b
	}
	bT = bS
	goto aj
be:
	m.StepsLeft = c - 1
	dP = Fn2425(m, b, 72, R, C, 0)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = S
		h = R
		i = T
		j = C
		k = az
		l = aA
		n = aB
		o = aC
		p = 7
		goto a
	}
	bS = dP
	goto bf
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T + 1
	dT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = dT + T*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U))) = 72
	q = C
	goto b
am:
	dV = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	aL = dW
	aM = dV
	goto an
ao:
	m.StepsLeft = c - 1
	dY = Fn3229(m, aF, aM, aL, -1)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = aF
		h = aL
		i = aM
		j = D
		k = aH
		l = aI
		n = aJ
		o = aK
		p = 8
		goto a
	}
	V = dY
	goto ap
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	W = base.B2i32(bW < d1)
	X = bW
	goto ar
as:
	bX = d2
	goto at
au:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 9) != 0 {
		goto bg
	}
	bY = W
bh:
	d6 = m.G1
	if d6 == 0 {
		q = D
		goto b
	}
	bZ = bY
	goto av
bg:
	m.StepsLeft = c - 1
	d4 = Fn2425(m, b, 72, V, D, 0)
	a = m.M
	c = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = W
		h = V
		i = X
		j = D
		k = aH
		l = aI
		n = aJ
		o = aK
		p = 9
		goto a
	}
	bY = d4
	goto bh
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = d8 + X*20
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y))) = 72
	q = D
	goto b
ay:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	aN = base.B2i32(ea != 168)
	ae = b3
	goto az
aA:
	if aN != 0 {
		ca = aN
		cb = Z
		bf = ae
		goto aL
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aO = ec
	aP = ed
	goto aB
aC:
	b4 = 1
	m.StepsLeft = c - 1
	ef = Fn3058(m, aO, aP, b4)
	a = m.M
	c = m.StepsLeft
	eg = m.G1
	if eg == b4 {
		g = aO
		h = aP
		i = ae
		j = t
		k = aa
		l = ab
		n = ac
		o = ad
		p = 10
		goto a
	}
	af = ef
	goto aD
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ag = base.B2i32(b5 < ei)
	ah = b5
	goto aF
aG:
	b6 = ej
	goto aH
aI:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 11) != 0 {
		goto bi
	}
	b7 = ag
bj:
	en = m.G1
	if en == 0 {
		q = t
		goto b
	}
	b8 = b7
	goto aJ
bi:
	m.StepsLeft = c - 1
	el = Fn2425(m, b, 72, af, t, 0)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = ag
		h = af
		i = ah
		j = t
		k = aa
		l = ab
		n = ac
		o = ad
		p = 11
		goto a
	}
	b7 = el
	goto bj
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = ep + ah*20
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai))) = 72
	q = t
	goto b
aM:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aj = base.B2i32(cc < er)
	ak = cc
	goto aN
aO:
	cd = es
	goto aP
aQ:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 12) != 0 {
		goto bk
	}
	cf = aj
bl:
	ew = m.G1
	if ew == 0 {
		q = t
		goto b
	}
	cg = cf
	goto aR
bk:
	ce = 0
	m.StepsLeft = c - 1
	eu = Fn2425(m, b, 76, ce, t, ce)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = aj
		h = ak
		i = bf
		j = t
		k = aa
		l = ab
		n = ac
		o = ad
		p = 12
		goto a
	}
	cf = eu
	goto bl
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	ey = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aQ = ey + ak*20
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 76
	q = t
	goto b
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	m.StepsLeft = c - 1
	ck = Fn3122(m, eA)
	a = m.M
	c = m.StepsLeft
	if 65 <= ck {
		goto bm
	}
	cl = 16877215
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aR = cl
	aS = cm
	al = base.B2i32(cm < eC)
	goto aV
bm:
	eB = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[40])))
	cl = eB
	goto bn
aW:
	cn = eD
	goto aX
aY:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 13) != 0 {
		goto bo
	}
	bl = aS
bp:
	eH = m.G1
	if eH == 0 {
		aU = bl
		cr = al
		goto a2
	}
	aT = bl
	goto aZ
bo:
	co = 0
	m.StepsLeft = c - 1
	eF = Fn2425(m, b, 118, co, G, co)
	a = m.M
	c = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aR
		h = aS
		i = al
		j = G
		k = bh
		l = bi
		n = bj
		o = bk
		p = 13
		goto a
	}
	bl = eF
	goto bp
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = eJ + aT*20
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(am))) = 118
	cq = am
	goto a1
a3:
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+83)))
	if eM != 0 {
		q = G
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU < 0 {
		goto bq
	}
	cs = aU
br:
	bm = eN + cs*20
	goto a4
bq:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = eO - 1
	goto br
a5:
	m.StepsLeft = c - 1
	Fn2413(m, b, bm, aR, 0)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		g = aR
		h = bm
		i = cr
		j = G
		k = bh
		l = bi
		n = bj
		o = bk
		p = 14
		goto a
	}
	goto a6
a7:
	m.G0 = s - -64
	m.StepsLeft = c
	return q
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, fP, fQ, fR, fS, fT, t, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, b, g, h, x, ca, T, cb, U, cc, ai, f4, f5, f6, f7, f8 int32
	var f9, ga, f, gb, aS, gc, db, dc, gd, aj, ak, al, ge, dd, gf, de int32
	var gg, gh, gi, gj, gk, aT, gl, gm, gn, B, cd, aU, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, df, gy, gz, am, gA, dg, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aV, gK, gL, gM, gN, gO, gP, gQ, ce, gR, dh, di int32
	var dj, cf, aW, aX, gS, aY, gT, cg, aZ, dk, dl, a0, a1, a2, gU, gV int32
	var gW, gX, gY, gZ, a3, g0, g1, g2, C, ch, a4, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, dm, hc, hd, an, he, dn, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, a5, ho, hp, hq, do, hr, hs, a6, a7, a8, ht, ci, cj int32
	var dp, hu, dq, dr, hv, ds, dt, ck, cl, cm, hw, hx, du, cn, co, cp int32
	var hy, hz, hA, dv, d, V, hB, a9, hC, ba, hD, dw, bb, hE, cq, W int32
	var dx, dy, dz, dA, cr, dB, dC, dD, cs, dE, dF, hF, ao, dG, u, ap int32
	var dH, hG, ct, hH, hI, dI, bc, bd, dJ, dK, dL, dM, dN, dO, dP, be int32
	var bf, cu, cv, cw, hJ, hK, hL, hM, hN, hO, bg, hP, hQ, hR, D, cx int32
	var bh, hS, hT, hU, hV, hW, hX, hY, hZ, h0, dQ, h1, h2, aq, h3, dR int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, bi, id, ie, ig, ih, ar, X int32
	var as, Y, Z, ii, dS, dT, dU, dV, dW, v, dX, aa, dY, dZ, at, d0 int32
	var ij, d1, d2, ik, au, av, bj, il, d3, im, in, io, ip, iq, ir, bk int32
	var is, it, iu, E, cy, bl, iv, iw, ix, iy, iz, iA, iB, iC, iD, d4 int32
	var iE, iF, aw, iG, d5, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bm, iQ int32
	var iR, iS, iT, iU, iV, d6, d7, iW, d8, d9, ea, eb, iX, iY, ec, cz int32
	var cA, cB, iZ, i0, i1, ed, e, ee, i2, bn, i3, bo, i4, ef, bp, i5 int32
	var cC, ab, eg, eh, ei, ej, cD, ek, el, em, cE, en, eo, i6, ax, ep int32
	var y, bq, i7, i8, i9, eq, br, er, es, et, eu, ev, ew, bs, bt, cF int32
	var ja, jb, jc, jd, je, jf, bu, jg, jh, ji, F, cG, bv, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, ex, js, jt, ay, ju, ey, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, bw, jE, jF, jG, jH, G, r, s, jI, ez, cH int32
	var cI, A, jJ, jK, eA, eB, jL, az, bx, by, jM, eC, jN, jO, jP, jQ int32
	var jR, jS, bz, jT, jU, jV, H, cJ, bA, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, eD, j5, j6, aA, j7, eE, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, bB, kh, ki, kj, kk, kl, km, kn, eF, ko, eG, eH, kp, eI, eJ int32
	var kq, aB, aC, bC, kr, eK, ks, kt, ku, kv, kw, kx, bD, ky, kz, kA int32
	var I, cK, bE, kB, kC, kD, kE, kF, kG, kH, kI, kJ, eL, kK, kL, aD int32
	var kM, eM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, bF, kW, kX, kY, kZ int32
	var k0, k1, k2, eN, eO, eP, eQ, eR, eS, k3, eT, eU, k4, aE, ac, ad int32
	var k5, eV, k6, k7, k8, k9, la, lb, bG, lc, ld, le, J, cL, bH, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, eW, lo, lp, aF, lq, eX, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, bI, lA, lB, lC, lD, lE, lF, lG, eY int32
	var lH, bJ, bK, bL, ae, z, af, ag, lI, bM, cM, lJ, eZ, lK, e0, lL int32
	var cN, cO, cP, lM, lN, lO, lP, lQ, lR, bN, lS, lT, lU, K, cQ, bO int32
	var lV, lW, lX, lY, lZ, l6, l7, l8, l9, e1, ma, mb, aG, mc, e2, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, bP, mm, mn, mo, mp, mq, bQ, bR int32
	var bS, aH, L, N, O, mr, e3, e4, ms, aI, bT, bU, mt, e5, mu, mv int32
	var mw, mx, my, mz, bV, mA, mB, mC, P, cR, bW, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, e6, mM, mN, aJ, mO, e7, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, bX, mY, mZ, m0, m1, m2, m3, m4, e8, m5, e9, fa, m6 int32
	var m7, fb, fc, fd, fe, aK, ff, m8, fg, fh, m9, aL, bY, bZ, na, fi int32
	var nb, nc, nd, ne, nf, ng, b0, nh, ni, nj, Q, cS, b1, nk, nl, nm int32
	var nn, no, np, nq, nr, ns, fj, nt, nu, aM, nv, fk, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, b2, nF, nG, nH, nI, nJ, nK, nL, fl, nM, fm int32
	var fn, nN, fo, fp, nO, aN, aO, aP, nP, fq, nQ, nR, nS, nT, nU, nV int32
	var b3, nW, nX, nY, R, cT, b4, nZ, n0, n1, n2, n3, n4, n5, n6, n7 int32
	var fr, n8, n9, aQ, oa, fs, ob, oc, od, oe, of, og, oh, oi, oj, b5 int32
	var ok, ol, om, on, oo, op, oq, ft, or, fu, b6, os, cU, fv, ot, ou int32
	var fw, fx, ov, cV, cW, fy, fz, ow, ox, oy, oz, oA, oB, b7, oC, oD int32
	var oE, S, cX, b8, oF, oG, oH, oI, oJ, oK, oL, oM, oN, fA, oO, oP int32
	var aR, oQ, fB, oR, oS, oT, oU, oV, oW, oX, oY, oZ, b9, o0, o1, o2 int32
	var o3, o4, o5, o6, o7, i, j, k, l, n, o, p, q, o8, o9, pa int32
	var pb, pc, pd, w, pe, pf, pg int32
	var ph, fC, cY, pi, fD, cZ, pj, fE, c0, pk, fF, c1, pl, fG, c2, pm int64
	var fH, c3, pn, fI, c4, po, fJ, c5, pp, fK, c6, pq, fL, c7, pr, fM int64
	var c8, ps, fN, c9, pt, fO, da int64
	ah = 0
	fP = m.G1
	if fP == 2 {
		goto D
	}
	b = l0
	g = l1
	h = l2
	x = l3
	ca = l4
	T = l5
	cb = ah
	U = ah
	cc = ah
	ai = ah
E:
	f4 = m.G1
	if f4 == 2 {
		goto F
	}
	f = ah
G:
	gb = m.G1
	if gb != 0 {
		goto H
	}
	aS = base.B2i32(ca == 0)
I:
	gc = m.G1
	if gc == 0 {
		goto J
	}
	aj = aS
	ak = cb
	al = cc
K:
	ge = m.G1
	if al != 0 {
		goto L
	}
	dd = 1
M:
	if dd != 0 {
		goto N
	}
O:
	gP = m.G1
	if gP == 0 {
		goto P
	}
	di = aj
	dj = ak
Q:
	cf = di
	aW = dj
	aX = al
k:
	gS = m.G1
	if gS != 0 {
		goto R
	}
	aY = base.B2i32(uint32(h) < 2)
S:
	gT = m.G1
	if gT == 0 {
		goto T
	}
	a0 = aY
	a1 = aW
	a2 = aX
U:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 1) != 0 {
		goto V
	}
W:
	hs = m.G1
	if hs == 0 {
		ck = a0
		cl = a1
		cm = a2
		goto l
	}
	a6 = a0
	a7 = a1
	a8 = a2
X:
	ht = m.G1
	if ht == 0 {
		goto Y
	}
	ci = a6
	cj = a7
	dp = a8
Z:
	hu = m.G1
	if hu == 0 {
		goto aa
	}
	ds = ci
	dt = cj
ab:
	ck = ds
	cl = dt
	cm = dp
l:
	hw = m.G1
	if hw == 0 {
		goto ac
	}
	cn = ck
	co = cl
	cp = cm
ad:
	hy = m.G1
	if hy == 0 {
		goto ae
	}
	be = cn
	bf = co
	cu = U
	cv = cp
	cw = ai
af:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
ah:
	ar = be
	X = bf
	as = cu
	Y = cv
	Z = cw
c:
	ii = m.G1
	if ii == 0 {
		goto ai
	}
	dV = x
	dW = ar
	v = as
	dX = Y
aj:
	aa = dV
	dY = dW
	dZ = X
	at = dX
	d0 = Z
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ij = m.G1
	if ij == 0 {
		goto al
	}
	au = dY
	av = dZ
	bj = d0
am:
	il = m.G1
	if bj != 0 {
		goto an
	}
	d3 = 1
ao:
	if d3 != 0 {
		goto ap
	}
aq:
	iV = m.G1
	if iV == 0 {
		goto ar
	}
	d8 = au
	d9 = av
as:
	ea = d8
	eb = d9
at:
	iX = m.G1
	if iX == 0 {
		goto au
	}
	cz = ea
	cA = eb
	cB = bj
av:
	iZ = m.G1
	if iZ == 0 {
		goto aw
	}
	bs = cz
	bt = cA
	cF = cB
ax:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(f == 4) != 0 {
		goto ay
	}
az:
	G = bs
	r = bt
	s = cF
d:
	jI = m.G1
	if jI == 0 {
		goto aA
	}
	cI = aa
	A = at
aB:
	jJ = m.G1
	if jJ == 0 {
		goto aC
	}
	az = g
	bx = cI
	by = G
aD:
	jM = m.G1
	if az != 0 {
		goto aE
	}
	eC = 1
aF:
	if eC != 0 {
		goto aG
	}
aH:
	km = m.G1
	if km == 0 {
		goto aI
	}
	eG = az
aJ:
	eH = eG
aK:
	kp = m.G1
	if kp == 0 {
		goto aL
	}
	aB = eH
	aC = bx
	bC = by
aM:
	kr = m.G1
	if aB != 0 {
		goto aN
	}
	eK = 1
aO:
	if eK != 0 {
		goto aP
	}
aQ:
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	eP = aB
	eQ = aC
aS:
	eR = eP
	eS = eQ
aT:
	k3 = m.G1
	if k3 == 0 {
		goto aU
	}
	aE = eR
	ac = eS
	ad = bC
aV:
	k5 = m.G1
	if aE != 0 {
		goto aW
	}
	eV = 1
aX:
	if eV != 0 {
		goto aY
	}
aZ:
	lF = m.G1
	if lF == 0 {
		goto a0
	}
	bJ = aE
	bK = ac
	bL = ad
	ae = r
	z = v
	af = A
	ag = s
i:
	lI = m.G1
	if lI == 0 {
		goto a1
	}
	cN = bJ
	cO = bK
	cP = bL
a2:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(f == 8) != 0 {
		goto a3
	}
a4:
	mq = m.G1
	if z&base.B2i32(mq == 0) != 0 {
		goto b
	}
	bQ = cN
	bR = cO
	bS = cP
	aH = ae
	L = z
	N = af
	O = ag
j:
	mr = m.G1
	if mr == 0 {
		goto a5
	}
	aI = bQ
	bT = bR
	bU = bS
a6:
	mt = m.G1
	if aI != 0 {
		goto a7
	}
	e5 = 1
a8:
	if e5 != 0 {
		goto a9
	}
ba:
	m3 = m.G1
	if m3 == 0 {
		goto bb
	}
	e9 = aI
bc:
	fa = e9
bd:
	m6 = m.G1
	if m6 == 0 {
		goto be
	}
	fb = fa
	fc = bU
bf:
	fd = fb
	fe = bT
	aK = fc
	ff = aH
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m8 = m.G1
	if m8 == 0 {
		goto bh
	}
	aL = fd
	bY = fe
	bZ = ff
bi:
	na = m.G1
	if aL != 0 {
		goto bj
	}
	fi = 1
bk:
	if fi != 0 {
		goto bl
	}
bm:
	nK = m.G1
	if nK == 0 {
		goto bn
	}
	fm = aL
bo:
	fn = fm
bp:
	nN = m.G1
	if nN == 0 {
		goto bq
	}
	aN = fn
	aO = bY
	aP = bZ
br:
	nP = m.G1
	if aN != 0 {
		goto bs
	}
	fq = 1
bt:
	if fq != 0 {
		goto bu
	}
bv:
	op = m.G1
	if op == 0 {
		goto bw
	}
	fu = aN
bx:
	b6 = fu
by:
	os = m.G1
	if os == 0 {
		goto bz
	}
	fv = aK
bA:
	ot = m.G1
	ou = m.G1
	if ou != 0 {
		goto bB
	}
	if uint32(h) < 2 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fx = fw + 1
	ov = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = fx
	cW = fw
	fy = base.B2i32(uint32(fx) < uint32(ov))
bC:
	if fy != 0 {
		goto bD
	}
	fz = 1
bE:
	if fz != 0 {
		goto bF
	}
bG:
	o5 = m.G1
	if o5 == 0 {
		goto bH
	}
b:
	m.StepsLeft = c
	return
D:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 40
	fT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	fV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b = fU
	g = fV
	h = fW
	x = fX
	ca = fY
	T = fZ
	cb = f0
	U = f3
	cc = f1
	ai = f2
	goto E
a:
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = q
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 4
	pd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = n
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg + 40
	m.StepsLeft = c
	return
F:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	f = ga
	goto G
H:
	aS = ca
	goto I
J:
	if aS != 0 {
		cf = aS
		aW = cb
		aX = cc
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dc = db + 5
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = db
	ak = dc
	al = base.B2i32(uint32(dc) < uint32(gd))
	goto K
L:
	dd = ge
	goto M
N:
	gf = m.G1
	de = 0
	if base.B2i32(gf == de)|base.B2i32(f == de) != 0 {
		goto bI
	}
bJ:
	gO = m.G1
	if gO == 0 {
		cf = aj
		aW = ak
		aX = al
		goto k
	}
	goto O
bI:
	gg = m.G1
	if gg == 2 {
		goto bK
	}
	B = b
	cd = 16989760
	aU = 5
	fC = 0
bL:
	gp = m.G1
	if gp != 0 {
		goto bM
	}
	cY = base.I64_extend_i32_s(aU)
bN:
	gq = m.G1
	gr = m.G1
	if gr == 2 {
		goto bO
	}
	df = 0
bP:
	if base.B2i32(gq == 0)|base.B2i32(df == 0) != 0 {
		goto bQ
	}
	am = aU
bR:
	gA = m.G1
	dg = 0
	if base.B2i32(gA == dg)&base.B2i32(dg < am) != 0 {
		goto bS
	}
m:
	gN = m.G1
	if gN == 1 {
		i = g
		j = x
		k = aj
		l = ak
		n = U
		o = al
		p = ai
		q = 0
		goto a
	}
	goto bJ
bK:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 20
	gk = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	gm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ph = *(*int64)(unsafe.Add(a, uint32(aT)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	B = gl
	cd = gn
	aU = gm
	fC = ph
	goto bL
bT:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = cY
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 20
	goto m
bM:
	cY = fC
	goto bN
bO:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	df = gx
	goto bP
bQ:
	m.StepsLeft = c - 1
	gy = Fn2204(m, B, cY)
	a = m.M
	c = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		goto bT
	}
	am = gy
	goto bR
bS:
	if am != 0 {
		goto bU
	}
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = am + gD
	goto m
bU:
	gB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, gB+gC, cd, am)
	goto bV
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = gQ + aj
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(gR)
	dh = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(ce))) = dh
	di = ce
	dj = dh
	goto Q
R:
	aY = cf
	goto S
T:
	if aY != 0 {
		a6 = aY
		a7 = aW
		a8 = aX
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = cg + 1
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dl = base.B2i32(uint32(aZ) < uint32(dk))
	if uint32(aZ) < uint32(dk) {
		ci = cg
		cj = aZ
		dp = dl
		goto Z
	}
	a0 = cg
	a1 = aZ
	a2 = dl
	goto U
V:
	gV = m.G1
	if gV == 2 {
		goto bW
	}
	C = b
	ch = 16978006
	a4 = 1
	fD = 0
bX:
	g3 = m.G1
	if g3 != 0 {
		goto bY
	}
	cZ = base.I64_extend_i32_s(a4)
bZ:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto b0
	}
	dm = 0
b1:
	if base.B2i32(g4 == 0)|base.B2i32(dm == 0) != 0 {
		goto b2
	}
	an = a4
b3:
	he = m.G1
	dn = 0
	if base.B2i32(he == dn)&base.B2i32(dn < an) != 0 {
		goto b4
	}
n:
	do = 1
	hr = m.G1
	if hr == do {
		i = g
		j = x
		k = a0
		l = a1
		n = U
		o = a2
		p = ai
		q = do
		goto a
	}
	goto W
bW:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pi = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	C = g0
	ch = g2
	a4 = g1
	fD = pi
	goto bX
b5:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(a5)+12)) = cZ
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 20
	goto n
bY:
	cZ = fD
	goto bZ
b0:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dm = hb
	goto b1
b2:
	m.StepsLeft = c - 1
	hc = Fn2204(m, C, cZ)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto b5
	}
	an = hc
	goto b3
b4:
	if an != 0 {
		goto b6
	}
b7:
	hh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = an + hh
	goto n
b6:
	hf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, hf+hg, ch, an)
	goto b7
Y:
	if h != 0 {
		ck = a6
		cl = a7
		cm = a8
		goto l
	}
	bJ = g
	bK = x
	bL = a6
	ae = a7
	z = 1
	af = a8
	ag = ai
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = dq + ci
	hv = 40
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(hv)
	ds = dr
	dt = dq
	goto ab
ac:
	hx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(hx+x<<1))))
	cn = 16942110
	co = du
	cp = du - 65534
	goto ad
ae:
	switch cp {
	case 0:
		d = cn
		goto o
	case 1:
		goto b8
	default:
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hA+base.I32_extend16_s(co)*12)))
	if dv == 0 {
		goto b9
	}
	d = dv
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d&3 == 0 {
		W = d
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hB == 0 {
		goto ca
	}
	a9 = d + 1
	if a9&3 == 0 {
		W = a9
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hC == 0 {
		ao = a9
		goto f
	}
	ba = d + 2
	if ba&3 == 0 {
		W = ba
		goto e
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if hD == 0 {
		ao = ba
		goto f
	}
	dw = 3
	bb = d + dw
	if bb&dw == 0 {
		W = bb
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hE == 0 {
		ao = bb
		goto f
	}
	cq = d + 4
	if cq&3 != 0 {
		ao = cq
		goto f
	}
	W = cq
e:
	dx = W - 5
	dy = W - 4
cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = 4
	dA = dx + dz
	cr = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(cr)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = cr
		goto cb
	}
	dD = dA
	cs = cr
cc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = 1
	dF = dD + dE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if hF != 0 {
		dD = dF
		cs = cs + dE
		goto cc
	}
	ao = dF
f:
	dG = ao - d
cd:
	u = dG & 1073741823
	ap = V + u
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hG = base.B2i32(uint32(dH) <= uint32(ap))
	if uint32(dH) <= uint32(ap) {
		dL = d
		dM = u
		dN = hG
		dO = ap
		dP = V
		goto p
	}
	ct = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = ap
		Z = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	hH = base.B2i32(u == 0)
	if u == 0 {
		ar = d
		X = u
		as = ct
		Y = hH
		Z = V
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dI = V + hI
	base.MemoryCopy(m, dI, d, u)
	ar = d
	X = u
	as = ct
	Y = dI
	Z = V
	goto c
p:
	be = dL
	bf = dM
	cu = dN
	cv = dO
	cw = dP
	goto af
b9:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = base.B2i32(uint32(dJ) < uint32(bd))
	if uint32(dJ) < uint32(bd) {
		ar = bc
		X = bc
		as = U
		Y = dK
		Z = bd
		goto c
	}
	dL = bc
	dM = bc
	dN = U
	dO = dK
	dP = bd
	goto p
b8:
	d = 16895903
	goto o
ca:
	dG = 0
	goto cd
ag:
	hK = m.G1
	if hK == 2 {
		goto ce
	}
	D = b
	cx = be
	bh = bf
	fE = 0
cf:
	hS = m.G1
	if hS != 0 {
		goto cg
	}
	c0 = base.I64_extend_i32_s(bh)
ch:
	hT = m.G1
	hU = m.G1
	if hU == 2 {
		goto ci
	}
	dQ = 0
cj:
	if base.B2i32(hT == 0)|base.B2i32(dQ == 0) != 0 {
		goto ck
	}
	aq = bh
cl:
	h3 = m.G1
	dR = 0
	if base.B2i32(h3 == dR)&base.B2i32(dR < aq) != 0 {
		goto cm
	}
q:
	ih = m.G1
	if ih == 1 {
		i = g
		j = x
		k = be
		l = bf
		n = cu
		o = cv
		p = cw
		q = 2
		goto a
	}
	goto ah
ce:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 20
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	pj = *(*int64)(unsafe.Add(a, uint32(bg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = hP
	cx = hR
	bh = hQ
	fE = pj
	goto cf
cn:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = 0
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = D
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(bi)+12)) = c0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 20
	goto q
cg:
	c0 = fE
	goto ch
ci:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	dQ = h0
	goto cj
ck:
	m.StepsLeft = c - 1
	h1 = Fn2204(m, D, c0)
	a = m.M
	c = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cn
	}
	aq = h1
	goto cl
cm:
	if aq != 0 {
		goto co
	}
cp:
	h6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aq + h6
	goto q
co:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, h4+h5, cx, aq)
	goto cp
ai:
	dS = 0
	dT = base.B2i32(h == 1)
	if h == 1 {
		bJ = g
		bK = x
		bL = dT
		ae = X
		z = dS
		af = Y
		ag = Z
		goto i
	}
	dU = 1
	dV = x<<(uint(dU)%32) + 2
	dW = dT
	v = dS
	dX = h - dU
	goto aj
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d2 = d1 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = d1
	av = d2
	bj = base.B2i32(uint32(d2) < uint32(ik))
	goto am
an:
	d3 = il
	goto ao
ap:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(f == 3) != 0 {
		goto cq
	}
cr:
	iU = m.G1
	if iU == 0 {
		ea = au
		eb = av
		goto at
	}
	goto aq
cq:
	in = m.G1
	if in == 2 {
		goto cs
	}
	E = b
	cy = 16959805
	bl = 1
	fF = 0
ct:
	iv = m.G1
	if iv != 0 {
		goto cu
	}
	c1 = base.I64_extend_i32_s(bl)
cv:
	iw = m.G1
	ix = m.G1
	if ix == 2 {
		goto cw
	}
	d4 = 0
cx:
	if base.B2i32(iw == 0)|base.B2i32(d4 == 0) != 0 {
		goto cy
	}
	aw = bl
cz:
	iG = m.G1
	d5 = 0
	if base.B2i32(iG == d5)&base.B2i32(d5 < aw) != 0 {
		goto cA
	}
r:
	iT = m.G1
	if iT == 1 {
		i = g
		j = aa
		k = au
		l = av
		n = v
		o = at
		p = bj
		q = 3
		goto a
	}
	goto cr
cs:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 20
	ir = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(bk)))
	it = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	pk = *(*int64)(unsafe.Add(a, uint32(bk)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	E = is
	cy = iu
	bl = it
	fF = pk
	goto ct
cB:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = E
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = c1
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	goto r
cu:
	c1 = fF
	goto cv
cw:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d4 = iD
	goto cx
cy:
	m.StepsLeft = c - 1
	iE = Fn2204(m, E, c1)
	a = m.M
	c = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cB
	}
	aw = iE
	goto cz
cA:
	if aw != 0 {
		goto cC
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aw + iJ
	goto r
cC:
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, iH+iI, cy, aw)
	goto cD
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = d6 + au
	iW = 44
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(iW)
	d8 = d7
	d9 = d6
	goto as
au:
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(iY+aa))))
	cz = 16942110
	cA = ec
	cB = ec - 65534
	goto av
aw:
	switch cB {
	case 0:
		e = cz
		goto s
	case 1:
		goto cE
	default:
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i1+base.I32_extend16_s(cA)*12)))
	if ed == 0 {
		goto cF
	}
	e = ed
s:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&3 == 0 {
		ab = e
		goto g
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i2 == 0 {
		goto cG
	}
	bn = e + 1
	if bn&3 == 0 {
		ab = bn
		goto g
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if i3 == 0 {
		ax = bn
		goto h
	}
	bo = e + 2
	if bo&3 == 0 {
		ab = bo
		goto g
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if i4 == 0 {
		ax = bo
		goto h
	}
	ef = 3
	bp = e + ef
	if bp&ef == 0 {
		ab = bp
		goto g
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if i5 == 0 {
		ax = bp
		goto h
	}
	cC = e + 4
	if cC&3 != 0 {
		ax = cC
		goto h
	}
	ab = cC
g:
	eg = ab - 5
	eh = ab - 4
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = 4
	ej = eg + ei
	cD = eh + ei
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	el = -2139062144
	if (16843008-ek|ek)&el == el {
		eg = ej
		eh = cD
		goto cH
	}
	em = ej
	cE = cD
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	en = 1
	eo = em + en
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if i6 != 0 {
		em = eo
		cE = cE + en
		goto cI
	}
	ax = eo
h:
	ep = ax - e
cJ:
	y = ep & 1073741823
	bq = ee + y
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i7) <= uint32(bq) {
		eu = e
		ev = y
		ew = bq
		goto t
	}
	if y == 0 {
		G = e
		r = y
		s = bq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	i8 = base.B2i32(y == 0)
	if y == 0 {
		G = e
		r = y
		s = i8
		goto d
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = ee + i9
	base.MemoryCopy(m, eq, e, y)
	G = e
	r = y
	s = eq
	goto d
t:
	bs = eu
	bt = ev
	cF = ew
	goto ax
cF:
	br = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	es = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = base.B2i32(uint32(er) < uint32(es))
	if uint32(er) < uint32(es) {
		G = br
		r = br
		s = et
		goto d
	}
	eu = br
	ev = br
	ew = et
	goto t
cE:
	e = 16895903
	goto s
cG:
	ep = 0
	goto cJ
ay:
	jb = m.G1
	if jb == 2 {
		goto cK
	}
	F = b
	cG = bs
	bv = bt
	fG = 0
cL:
	jj = m.G1
	if jj != 0 {
		goto cM
	}
	c2 = base.I64_extend_i32_s(bv)
cN:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cO
	}
	ex = 0
cP:
	if base.B2i32(jk == 0)|base.B2i32(ex == 0) != 0 {
		goto cQ
	}
	ay = bv
cR:
	ju = m.G1
	ey = 0
	if base.B2i32(ju == ey)&base.B2i32(ey < ay) != 0 {
		goto cS
	}
u:
	jH = m.G1
	if jH == 1 {
		i = g
		j = aa
		k = bs
		l = bt
		n = v
		o = at
		p = cF
		q = 4
		goto a
	}
	goto az
cK:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 20
	jf = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bu)))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	pl = *(*int64)(unsafe.Add(a, uint32(bu)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	F = jg
	cG = ji
	bv = jh
	fG = pl
	goto cL
cT:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = 0
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = F
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(bw)+12)) = c2
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	goto u
cM:
	c2 = fG
	goto cN
cO:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	ex = jr
	goto cP
cQ:
	m.StepsLeft = c - 1
	js = Fn2204(m, F, c2)
	a = m.M
	c = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cT
	}
	ay = js
	goto cR
cS:
	if ay != 0 {
		goto cU
	}
cV:
	jx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ay + jx
	goto u
cU:
	jv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	base.MemoryCopy(m, jv+jw, cG, ay)
	goto cV
aA:
	ez = aa + 2
	cH = at - 1
	if cH != 0 {
		aa = ez
		dY = G
		dZ = r
		at = cH
		d0 = s
		goto ak
	}
	cI = ez
	A = cH
	goto aB
aC:
	jK = base.B2i32(uint32(h) < 2)
	if uint32(h) < 2 {
		bJ = jK
		bK = cI
		bL = G
		ae = r
		z = v
		af = A
		ag = s
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = eA + 1
	jL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = base.B2i32(uint32(eB) < uint32(jL))
	bx = eB
	by = eA
	goto aD
aE:
	eC = jM
	goto aF
aG:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 5) != 0 {
		goto cW
	}
cX:
	kl = m.G1
	if kl == 0 {
		eH = az
		goto aK
	}
	goto aH
cW:
	jO = m.G1
	if jO == 2 {
		goto cY
	}
	H = b
	cJ = 16977920
	bA = 1
	fH = 0
cZ:
	jW = m.G1
	if jW != 0 {
		goto c0
	}
	c3 = base.I64_extend_i32_s(bA)
c1:
	jX = m.G1
	jY = m.G1
	if jY == 2 {
		goto c2
	}
	eD = 0
c3:
	if base.B2i32(jX == 0)|base.B2i32(eD == 0) != 0 {
		goto c4
	}
	aA = bA
c5:
	j7 = m.G1
	eE = 0
	if base.B2i32(j7 == eE)&base.B2i32(eE < aA) != 0 {
		goto c6
	}
v:
	kk = m.G1
	if kk == 1 {
		i = az
		j = bx
		k = by
		l = r
		n = v
		o = A
		p = s
		q = 5
		goto a
	}
	goto cX
cY:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 20
	jS = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(bz)))
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	pm = *(*int64)(unsafe.Add(a, uint32(bz)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	H = jT
	cJ = jV
	bA = jU
	fH = pm
	goto cZ
c7:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = H
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(bB)+12)) = c3
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 20
	goto v
c0:
	c3 = fH
	goto c1
c2:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	eD = j4
	goto c3
c4:
	m.StepsLeft = c - 1
	j5 = Fn2204(m, H, c3)
	a = m.M
	c = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto c7
	}
	aA = j5
	goto c5
c6:
	if aA != 0 {
		goto c8
	}
c9:
	ka = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aA + ka
	goto v
c8:
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, j8+j9, cJ, aA)
	goto c9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = by + kn
	ko = 41
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(ko)
	eG = eF
	goto aJ
aL:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = eI + 1
	kq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = base.B2i32(uint32(eJ) < uint32(kq))
	aC = eJ
	bC = eI
	goto aM
aN:
	eK = kr
	goto aO
aP:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(f == 6) != 0 {
		goto da
	}
db:
	k0 = m.G1
	if k0 == 0 {
		eR = aB
		eS = aC
		goto aT
	}
	goto aQ
da:
	kt = m.G1
	if kt == 2 {
		goto dc
	}
	I = b
	cK = T
	bE = 1
	fI = 0
dd:
	kB = m.G1
	if kB != 0 {
		goto de
	}
	c4 = base.I64_extend_i32_s(bE)
df:
	kC = m.G1
	kD = m.G1
	if kD == 2 {
		goto dg
	}
	eL = 0
dh:
	if base.B2i32(kC == 0)|base.B2i32(eL == 0) != 0 {
		goto di
	}
	aD = bE
dj:
	kM = m.G1
	eM = 0
	if base.B2i32(kM == eM)&base.B2i32(eM < aD) != 0 {
		goto dk
	}
w:
	kZ = m.G1
	if kZ == 1 {
		i = aB
		j = aC
		k = bC
		l = r
		n = v
		o = A
		p = s
		q = 6
		goto a
	}
	goto db
dc:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 20
	kx = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bD)))
	kz = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	pn = *(*int64)(unsafe.Add(a, uint32(bD)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	I = ky
	cK = kA
	bE = kz
	fI = pn
	goto dd
dl:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = I
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(bF)+12)) = c4
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 20
	goto w
de:
	c4 = fI
	goto df
dg:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	eL = kJ
	goto dh
di:
	m.StepsLeft = c - 1
	kK = Fn2204(m, I, c4)
	a = m.M
	c = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dl
	}
	aD = kK
	goto dj
dk:
	if aD != 0 {
		goto dm
	}
dn:
	kP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aD + kP
	goto w
dm:
	kN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	base.MemoryCopy(m, kN+kO, cK, aD)
	goto dn
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eN = bC + k2
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(eO)
	eP = eN
	eQ = eO
	goto aS
aU:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eU = eT + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = base.B2i32(uint32(eU) < uint32(k4))
	ac = eU
	ad = eT
	goto aV
aW:
	eV = k5
	goto aX
aY:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(f == 7) != 0 {
		goto do
	}
dp:
	lE = m.G1
	if lE == 0 {
		bQ = aE
		bR = ac
		bS = ad
		aH = r
		L = v
		N = A
		O = s
		goto j
	}
	goto aZ
do:
	k7 = m.G1
	if k7 == 2 {
		goto dq
	}
	J = b
	cL = 16978006
	bH = 1
	fJ = 0
dr:
	lf = m.G1
	if lf != 0 {
		goto ds
	}
	c5 = base.I64_extend_i32_s(bH)
dt:
	lg = m.G1
	lh = m.G1
	if lh == 2 {
		goto du
	}
	eW = 0
dv:
	if base.B2i32(lg == 0)|base.B2i32(eW == 0) != 0 {
		goto dw
	}
	aF = bH
dx:
	lq = m.G1
	eX = 0
	if base.B2i32(lq == eX)&base.B2i32(eX < aF) != 0 {
		goto dy
	}
x:
	lD = m.G1
	if lD == 1 {
		i = aE
		j = ac
		k = ad
		l = r
		n = v
		o = A
		p = s
		q = 7
		goto a
	}
	goto dp
dq:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 20
	lb = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bG)))
	ld = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	po = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	le = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	J = lc
	cL = le
	bH = ld
	fJ = po
	goto dr
dz:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = J
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = c5
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 20
	goto x
ds:
	c5 = fJ
	goto dt
du:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	eW = ln
	goto dv
dw:
	m.StepsLeft = c - 1
	lo = Fn2204(m, J, c5)
	a = m.M
	c = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto dz
	}
	aF = lo
	goto dx
dy:
	if aF != 0 {
		goto dA
	}
dB:
	lt = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aF + lt
	goto x
dA:
	lr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(J)+16))
	base.MemoryCopy(m, lr+ls, cL, aF)
	goto dB
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	lG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = ad + lG
	lH = 40
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(lH)
	bQ = eY
	bR = ac
	bS = ad
	aH = r
	L = v
	N = A
	O = s
	goto j
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = bM + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = base.B2i32(uint32(lJ) <= uint32(cM))
	if eZ != 0 {
		cN = eZ
		cO = cM
		cP = bM
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(bM+lK))) = uint8(e0)
	lL = base.B2i32(z == 0)
	if z == 0 {
		bQ = lL
		bR = e0
		bS = bM
		aH = ae
		L = z
		N = af
		O = ag
		goto j
	}
	goto b
a3:
	lN = m.G1
	if lN == 2 {
		goto dC
	}
	K = b
	cQ = T
	bO = 1
	fK = 0
dD:
	lV = m.G1
	if lV != 0 {
		goto dE
	}
	c6 = base.I64_extend_i32_s(bO)
dF:
	lW = m.G1
	lX = m.G1
	if lX == 2 {
		goto dG
	}
	e1 = 0
dH:
	if base.B2i32(lW == 0)|base.B2i32(e1 == 0) != 0 {
		goto dI
	}
	aG = bO
dJ:
	mc = m.G1
	e2 = 0
	if base.B2i32(mc == e2)&base.B2i32(e2 < aG) != 0 {
		goto dK
	}
y:
	mp = m.G1
	if mp == 1 {
		i = cN
		j = cO
		k = cP
		l = ae
		n = z
		o = af
		p = ag
		q = 8
		goto a
	}
	goto a4
dC:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 20
	lR = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(bN)))
	lT = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	pp = *(*int64)(unsafe.Add(a, uint32(bN)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	K = lS
	cQ = lU
	bO = lT
	fK = pp
	goto dD
dL:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = K
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(bP)+12)) = c6
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 20
	goto y
dE:
	c6 = fK
	goto dF
dG:
	lY = m.G2
	lZ = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	e1 = l9
	goto dH
dI:
	m.StepsLeft = c - 1
	ma = Fn2204(m, K, c6)
	a = m.M
	c = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dL
	}
	aG = ma
	goto dJ
dK:
	if aG != 0 {
		goto dM
	}
dN:
	mf = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aG + mf
	goto y
dM:
	md = *(*int32)(unsafe.Add(a, uint32(K)+4))
	me = *(*int32)(unsafe.Add(a, uint32(K)+16))
	base.MemoryCopy(m, md+me, cQ, aG)
	goto dN
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = e3 + 1
	ms = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = base.B2i32(uint32(e4) < uint32(ms))
	bT = e4
	bU = e3
	goto a6
a7:
	e5 = mt
	goto a8
a9:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(f == 9) != 0 {
		goto dO
	}
dP:
	m2 = m.G1
	if m2 == 0 {
		fa = aI
		goto bd
	}
	goto ba
dO:
	mv = m.G1
	if mv == 2 {
		goto dQ
	}
	P = b
	cR = 16941936
	bW = 1
	fL = 0
dR:
	mD = m.G1
	if mD != 0 {
		goto dS
	}
	c7 = base.I64_extend_i32_s(bW)
dT:
	mE = m.G1
	mF = m.G1
	if mF == 2 {
		goto dU
	}
	e6 = 0
dV:
	if base.B2i32(mE == 0)|base.B2i32(e6 == 0) != 0 {
		goto dW
	}
	aJ = bW
dX:
	mO = m.G1
	e7 = 0
	if base.B2i32(mO == e7)&base.B2i32(e7 < aJ) != 0 {
		goto dY
	}
z:
	m1 = m.G1
	if m1 == 1 {
		i = aI
		j = bT
		k = bU
		l = aH
		n = L
		o = N
		p = O
		q = 9
		goto a
	}
	goto dP
dQ:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 20
	mz = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(bV)))
	mB = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	pq = *(*int64)(unsafe.Add(a, uint32(bV)+12))
	mC = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	P = mA
	cR = mC
	bW = mB
	fL = pq
	goto dR
dZ:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = P
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(bX)+12)) = c7
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 20
	goto z
dS:
	c7 = fL
	goto dT
dU:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	e6 = mL
	goto dV
dW:
	m.StepsLeft = c - 1
	mM = Fn2204(m, P, c7)
	a = m.M
	c = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto dZ
	}
	aJ = mM
	goto dX
dY:
	if aJ != 0 {
		goto d0
	}
d1:
	mR = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aJ + mR
	goto z
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	base.MemoryCopy(m, mP+mQ, cR, aJ)
	goto d1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e8 = bU + m4
	m5 = 63
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(m5)
	e9 = e8
	goto bc
be:
	m7 = base.B2i32(h == 1)
	if h == 1 {
		goto b
	}
	fb = m7
	fc = h - 1
	goto bf
bh:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = fg + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = base.B2i32(uint32(fh) < uint32(m9))
	bY = fg
	bZ = fh
	goto bi
bj:
	fi = na
	goto bk
bl:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(f == 10) != 0 {
		goto d2
	}
d3:
	nJ = m.G1
	if nJ == 0 {
		fn = aL
		goto bp
	}
	goto bm
d2:
	nc = m.G1
	if nc == 2 {
		goto d4
	}
	Q = b
	cS = 16959805
	b1 = 1
	fM = 0
d5:
	nk = m.G1
	if nk != 0 {
		goto d6
	}
	c8 = base.I64_extend_i32_s(b1)
d7:
	nl = m.G1
	nm = m.G1
	if nm == 2 {
		goto d8
	}
	fj = 0
d9:
	if base.B2i32(nl == 0)|base.B2i32(fj == 0) != 0 {
		goto ea
	}
	aM = b1
eb:
	nv = m.G1
	fk = 0
	if base.B2i32(nv == fk)&base.B2i32(fk < aM) != 0 {
		goto ec
	}
A:
	nI = m.G1
	if nI == 1 {
		i = aL
		j = bY
		k = aK
		l = bZ
		n = L
		o = N
		p = O
		q = 10
		goto a
	}
	goto d3
d4:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 20
	ng = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(b0)))
	ni = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	pr = *(*int64)(unsafe.Add(a, uint32(b0)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Q = nh
	cS = nj
	b1 = ni
	fM = pr
	goto d5
ed:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = 0
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Q
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(b2)+12)) = c8
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 20
	goto A
d6:
	c8 = fM
	goto d7
d8:
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np - 4
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	fj = ns
	goto d9
ea:
	m.StepsLeft = c - 1
	nt = Fn2204(m, Q, c8)
	a = m.M
	c = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto ed
	}
	aM = nt
	goto eb
ec:
	if aM != 0 {
		goto ee
	}
ef:
	ny = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aM + ny
	goto A
ee:
	nw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	base.MemoryCopy(m, nw+nx, cS, aM)
	goto ef
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bZ
	nL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fl = bY + nL
	nM = 44
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(nM)
	fm = fl
	goto bo
bq:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fp = fo + 1
	nO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = base.B2i32(uint32(fp) < uint32(nO))
	aO = fo
	aP = fp
	goto br
bs:
	fq = nP
	goto bt
bu:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(f == 11) != 0 {
		goto eg
	}
eh:
	oo = m.G1
	if oo == 0 {
		b6 = aN
		goto by
	}
	goto bv
eg:
	nR = m.G1
	if nR == 2 {
		goto ei
	}
	R = b
	cT = 16941936
	b4 = 1
	fN = 0
ej:
	nZ = m.G1
	if nZ != 0 {
		goto ek
	}
	c9 = base.I64_extend_i32_s(b4)
el:
	n0 = m.G1
	n1 = m.G1
	if n1 == 2 {
		goto em
	}
	fr = 0
en:
	if base.B2i32(n0 == 0)|base.B2i32(fr == 0) != 0 {
		goto eo
	}
	aQ = b4
ep:
	oa = m.G1
	fs = 0
	if base.B2i32(oa == fs)&base.B2i32(fs < aQ) != 0 {
		goto eq
	}
B:
	on = m.G1
	if on == 1 {
		i = aN
		j = aO
		k = aK
		l = aP
		n = L
		o = N
		p = O
		q = 11
		goto a
	}
	goto eh
ei:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 20
	nV = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(nV)))
	nW = *(*int32)(unsafe.Add(a, uint32(b3)))
	nX = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ps = *(*int64)(unsafe.Add(a, uint32(b3)+12))
	nY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	R = nW
	cT = nY
	b4 = nX
	fN = ps
	goto ej
er:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = R
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(b5)+12)) = c9
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 20
	goto B
ek:
	c9 = fN
	goto el
em:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fr = n7
	goto en
eo:
	m.StepsLeft = c - 1
	n8 = Fn2204(m, R, c9)
	a = m.M
	c = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		goto er
	}
	aQ = n8
	goto ep
eq:
	if aQ != 0 {
		goto es
	}
et:
	od = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aQ + od
	goto B
es:
	ob = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(R)+16))
	base.MemoryCopy(m, ob+oc, cT, aQ)
	goto et
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ft = aO + oq
	or = 63
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(or)
	fu = ft
	goto bx
bz:
	cU = aK - 1
	if cU != 0 {
		fd = b6
		fe = aO
		aK = cU
		ff = aP
		goto bg
	}
	fv = cU
	goto bA
bB:
	cV = aO
	cW = fv
	fy = b6
	goto bC
bD:
	fz = ot
	goto bE
bF:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(f == 12) != 0 {
		goto eu
	}
ev:
	o4 = m.G1
	if o4 == 0 {
		goto ew
	}
	goto bG
eu:
	ox = m.G1
	if ox == 2 {
		goto ex
	}
	S = b
	cX = 16977920
	b8 = 1
	fO = 0
ey:
	oF = m.G1
	if oF != 0 {
		goto ez
	}
	da = base.I64_extend_i32_s(b8)
eA:
	oG = m.G1
	oH = m.G1
	if oH == 2 {
		goto eB
	}
	fA = 0
eC:
	if base.B2i32(oG == 0)|base.B2i32(fA == 0) != 0 {
		goto eD
	}
	aR = b8
eE:
	oQ = m.G1
	fB = 0
	if base.B2i32(oQ == fB)&base.B2i32(fB < aR) != 0 {
		goto eF
	}
C:
	o3 = m.G1
	if o3 == 1 {
		i = b6
		j = cV
		k = cW
		l = aP
		n = L
		o = N
		p = O
		q = 12
		goto a
	}
	goto ev
ex:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 20
	oB = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(b7)))
	oD = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	pt = *(*int64)(unsafe.Add(a, uint32(b7)+12))
	oE = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	S = oC
	cX = oE
	b8 = oD
	fO = pt
	goto ey
eG:
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = 0
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = S
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(b9)+12)) = da
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 20
	goto C
ez:
	da = fO
	goto eA
eB:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 4
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	fA = oN
	goto eC
eD:
	m.StepsLeft = c - 1
	oO = Fn2204(m, S, da)
	a = m.M
	c = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		goto eG
	}
	aR = oO
	goto eE
eF:
	if aR != 0 {
		goto eH
	}
eI:
	oT = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aR + oT
	goto C
eH:
	oR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	base.MemoryCopy(m, oR+oS, cX, aR)
	goto eI
ew:
	m.StepsLeft = c
	return
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o7 = 41
	*(*uint8)(unsafe.Add(a, uint32(cW+o6))) = uint8(o7)
	goto b
}
func Fn3449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, eC, eD, eE, eF, eG, f, eH, eI, eJ, eK, eL, eM, eN, eO, l int32
	var q, d, cD, cE, cF, cG, cH, eP, eQ, eR, eS, eT, eU, eV, u, eW int32
	var eX, eY, cI, B, v, cJ, cK, cL, C, eZ, cM, cN, e0, cO, ai, e1 int32
	var e2, e3, e4, D, E, e5, bp, e, bq, aj, ak, e6, cP, F, br, e7 int32
	var cQ, e8, e9, cR, al, cS, cT, cU, bs, bt, bu, fa, cV, fb, fc, fd int32
	var fe, ff, cW, fg, fh, aP, aQ, fi, fj, fk, fl, fm, fn, fo, fp, cX int32
	var fq, fr, cY, fs, ft, fu, fv, fw, fx, fy, fz, cZ, fA, fB, fC, bv int32
	var fD, c0, G, aR, H, r, fE, fF, fG, aS, fH, am, fI, fJ, fK, fL int32
	var fM, an, fN, fO, fP, fQ, fR, c, c1, c2, bw, aT, fS, fT, fU, fV int32
	var fW, fX, fY, bx, fZ, c3, w, aU, f0, f1, X, aV, f2, by, f3, c4 int32
	var c5, c6, aW, aX, f4, c7, c8, f5, f6, bz, f7, c9, f8, f9, ga, gb int32
	var da, gc, db, dc, aY, aZ, bA, bB, gd, ge, gf, a0, dd, de, bC, gg int32
	var df, gh, gi, gj, bD, gk, gl, dg, dh, gm, di, dj, dk, dl, dm, gn int32
	var gp, gq, gr, gs, gt, ao, gu, gv, gw, Y, dn, gx, a1, gy, do, x int32
	var dp, bE, gz, dq, dr, a2, a3, gA, ds, dt, gB, du, dv, bF, bG, gC int32
	var dw, gD, gE, dx, dy, bH, y, gF, bI, gG, a4, gH, bJ, dz, dA, dB int32
	var gI, dC, bK, dD, bL, a5, dE, bM, bN, bO, bP, gJ, dF, dG, ap, g int32
	var Z, n, gK, h, aq, gL, gM, dH, ar, gN, gO, gP, gQ, gR, gS, bQ int32
	var as, a6, aa, gT, gU, dI, gV, bR, gW, dJ, a7, dK, gX, dL, dM, dN int32
	var gY, a8, bS, bT, gZ, dO, g0, g1, dP, g2, bU, bV, bW, g3, at, dQ int32
	var bX, g4, a9, g5, dR, dS, bY, o, i, g6, dT, g7, g8, dU, g9, dV int32
	var dW, bZ, b0, b1, ha, hb, hc, hd, he, hf, dX, hg, hh, ba, bb, hi int32
	var hj, hk, hl, hm, hn, ho, hp, dY, hq, hr, dZ, hs, ht, hu, hv, hw int32
	var hx, hy, hz, d0, hA, hB, hC, b2, hD, d1, au, ab, hE, ac, av, hF int32
	var hG, d2, d3, d4, hH, bc, aw, ax, ay, az, hI, d5, d6, d7, b3, d8 int32
	var b4, b5, hJ, aA, bd, d9, ea, hK, eb, b6, ec, hL, ed, b7, hM, ee int32
	var ef, eg, ad, be, aB, bf, s, aC, hN, aD, b8, eh, b9, hO, ca, hP int32
	var bg, cb, ei, cc, cd, ce, hQ, ej, hR, hS, cf, ek, el, cg, ch, em int32
	var hT, en, ci, cj, hU, hV, I, J, K, L, N, O, P, Q, hW, hX int32
	var hY, hZ, h0, h1, j, h2, h3, h4 int32
	var ck, h5, h6, h7, eo, ep, t, h8, eq, h9, R, er, k, aE, ia, ib int64
	var bh, es, et, aF, aG, p, aH, ic, eu, ev, aI, cl, cm, z, A, bi int64
	var cn, co, cp, cq, ae, cr, bj, bk, ew, aJ, cs, ct, cu, cv, ex, bl int64
	var af, aK, aL, ag, ey, bm, S, cw, aM, cx, ez, eA, aN, ah, aO, bn int64
	var cy, bo, cz, cA, eB, T, U, V int64
	var cB, cC float64
	_, _ = e4, gQ
	W = 0
	ck = 0
	eC = m.G1
	if eC == 2 {
		goto u
	}
	l = l0
	q = l1
	d = l2
	cD = W
	cE = W
	eo = ck
	cF = W
	ep = ck
	cG = W
	t = ck
	cH = W
v:
	eP = m.G1
	if eP == 2 {
		goto w
	}
	u = W
x:
	eW = m.G1
	if eW == 0 {
		goto y
	}
	bp = cD
	e = cE
	k = eo
	bq = cF
	aE = ep
	aj = cG
	ak = cH
z:
	e6 = m.G1
	if e6 == 0 {
		goto A
	}
	F = bp
	br = bq
B:
	e7 = m.G1
	if e7 == 0 {
		goto C
	}
	bt = F
	bu = br
D:
	fa = m.G1
	cV = 0
	if base.B2i32(fa == cV)|base.B2i32(u == cV) != 0 {
		goto E
	}
	c0 = aj
F:
	G = bt
	aR = e
	H = bu
	r = c0
h:
	fE = m.G1
	if fE == 0 {
		goto G
	}
	aS = aR
H:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	a1 = aS
J:
	gy = m.G1
	if gy == 0 {
		goto K
	}
	do = G
	x = a1
	dp = H
	bE = r
L:
	gz = m.G1
	if gz == 0 {
		goto M
	}
	a2 = do
	a3 = dp
N:
	gA = m.G1
	if gA == 0 {
		goto O
	}
	bF = a2
	bG = a3
P:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(u == 2) != 0 {
		goto Q
	}
	dx = x
R:
	dy = bF
	bH = bG
	y = dx
S:
	gF = m.G1
	if gF == 0 {
		goto T
	}
	bM = dy
	bN = y
	bO = bH
	bP = bE
n:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	dF = bN
	dG = bP
V:
	ap = bM
	g = dF
	Z = bO
	n = dG
e:
	gK = m.G1
	if gK == 0 {
		goto W
	}
	a6 = ap
	aa = Z
	p = aE
	aH = t
X:
	gT = m.G1
	if gT == 0 {
		goto Y
	}
	a8 = l
	bS = q
	bT = a6
	cs = k
	ct = p
	cu = aH
Z:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(u == 3) != 0 {
		goto aa
	}
	dP = a8
ab:
	g2 = m.G1
	if g2 == 0 {
		goto ac
	}
	bU = dP
	bV = bS
	bW = bT
	cv = cs
	ex = ct
	bl = cu
ad:
	g3 = m.G1
	if g3 == 0 {
		goto ae
	}
	at = bU
	dQ = bV
	bX = bW
	af = cv
	aK = ex
	aL = bl
af:
	g4 = m.G1
	if g4 != 0 {
		goto ag
	}
	a9 = base.B2i32(af < 8)
ah:
	g5 = m.G1
	if g5 == 0 {
		goto ai
	}
	bY = a9
	o = d
	i = aa
aj:
	g6 = m.G1
	if g6 == 0 {
		goto ak
	}
	b0 = bY
	b1 = bX
al:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(u == 4) != 0 {
		goto am
	}
	d1 = b1
an:
	au = b0
	ab = d1
f:
	hE = m.G1
	if hE == 0 {
		goto ao
	}
	bc = au
	aw = o
	ax = ab
	ay = g
	S = af
	az = i
i:
	hI = m.G1
	if hI == 0 {
		goto ap
	}
	d6 = bc
aq:
	d7 = d6
	b3 = aw
	d8 = ax
	b4 = ay
	cw = S
	b5 = az
ar:
	hJ = m.G1
	if hJ == 0 {
		goto as
	}
	ee = d7
	ef = d8
	eg = b4
	eA = cw
at:
	ad = at
	be = ee
	aB = b3
	bf = ef
	s = eg
	aN = eA
	aC = b5
	ah = aK
	aO = aL
j:
	hN = m.G1
	if hN == 0 {
		goto au
	}
	cc = be
	cd = bf
	ce = aC
	bo = ah
av:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(u == 5) != 0 {
		goto aw
	}
ax:
	hS = m.G1
	if hS == 0 {
		goto ay
	}
	cf = ad
	ek = cc
	el = aB
	cg = cd
	ch = s
	cz = aN
	em = ce
	cA = bo
	eB = aO
az:
	hT = m.G1
	if hT == 0 {
		goto aA
	}
	ci = ek
	cj = el
aB:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(u == 6) != 0 {
		goto aC
	}
a:
	m.StepsLeft = b
	return
u:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 56
	eG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h5 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h7 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = eH
	q = eO
	d = eI
	cD = eJ
	cE = eK
	eo = h5
	cF = eL
	ep = h6
	cG = eM
	t = h7
	cH = eN
	goto v
b:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = Q
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ak
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 56
	m.StepsLeft = b
	return
w:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	u = eV
	goto x
y:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX)+16)))
	cI = eY & 63
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	cJ = 0
	cK = base.B2i32(v&36 == cJ)
	if cK == cJ {
		goto aD
	}
	cL = 0
	C = base.B2i32(v&8 == cL)
	if C == cL {
		goto aE
	}
	eq = 0
	eZ = base.B2i32(v&18 == 0)
	if v&18 == 0 {
		R = eq
		D = eZ
		E = C
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = base.B2i32(cM == 0)
	if cM == 0 {
		R = eq
		D = cN
		E = C
		goto c
	}
	e0 = m.G0
	cO = 16
	ai = e0 - cO
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	m.StepsLeft = b - 1
	e4 = Fn2403(m, e1, ai+8, e2, e3)
	a = m.M
	b = m.StepsLeft
	h9 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + cO
	R = h9
	D = cN
	E = C
c:
	er = int64(1) << (uint(base.I64_extend_i32_u(cI)) % 64) & 281474976776193
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = cI
	e = e5
	k = R
	bq = D
	aE = er
	aj = E
	ak = base.B2i32(er == 0)
	goto z
aD:
	h8 = *(*int64)(unsafe.Add(a, uint32(B)))
	R = h8
	D = v
	E = cK
	goto c
aE:
	cB = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(cB, float64(-9.223372036854775e+18)) != 0 {
		goto aF
	}
	if base.F64_gt(cB, float64(9.223372036854775e+18)) != 0 {
		goto aG
	}
	R = base.I64_trunc_sat_f64_s(cB)
	D = v
	E = C
	goto c
aF:
	R = int64(-9223372036854775807 - 1)
	D = v
	E = C
	goto c
aG:
	R = 9223372036854775807
	D = v
	E = C
	goto c
A:
	if ak != 0 {
		do = bp
		x = e
		dp = bq
		bE = aj
		goto L
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	F = cP
	br = base.B2i32(cP&2 == 0)
	goto B
C:
	if br != 0 {
		goto aH
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	e8 = base.B2i32(cQ != 1)
	if cQ == 1 {
		e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		G = F
		aR = e
		H = e8
		r = e9
		goto h
	}
aH:
	cR = 0
	al = base.B2i32(F&16 == cR)
	if al == cR {
		goto aI
	}
	bs = F & 1
	if bs != 0 {
		bM = bs
		bN = e
		bO = al
		bP = aj
		goto n
	}
	bt = bs
	bu = al
	goto D
aI:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = base.B2i32(F&1024 == 0)
	if F&1024 == 0 {
		G = cT
		aR = e
		H = al
		r = cS
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	G = cT
	aR = cU
	H = al
	r = cS + cU
	goto h
E:
	fb = m.G1
	if fb == 2 {
		goto aJ
	}
	aP = e
	aQ = 1
aK:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto aL
	}
	cX = 0
aM:
	if base.B2i32(fi == 0)|base.B2i32(cX == 0) != 0 {
		goto aN
	}
	cY = aQ
aO:
	fs = m.G1
	if fs == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fD = m.G1
	if fD == 1 {
		I = l
		J = q
		K = d
		L = bt
		N = e
		T = k
		O = bu
		U = aE
		P = aj
		V = t
		Q = 0
		goto b
	}
	c0 = bv
	goto F
aJ:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cW)))
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aP = fg
	aQ = fh
	goto aK
aQ:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aP
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aQ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	bv = 0
	goto k
aL:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	cX = fp
	goto aM
aN:
	m.StepsLeft = b - 1
	fq = Fn2203(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto aQ
	}
	cY = fq
	goto aO
aP:
	if cY != 0 {
		ft = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		bv = ft
		goto k
	}
	bv = 0
	goto k
G:
	fF = base.B2i32(r == 0)
	if r == 0 {
		bM = G
		bN = fF
		bO = H
		bP = r
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = fG
	goto H
I:
	am = 0
	fI = m.G1
	if fI == 2 {
		goto aR
	}
	c = aS
	c1 = am
	c2 = am
	bw = am
	aT = am
aS:
	fS = m.G1
	if fS == 2 {
		goto aT
	}
	bx = am
aU:
	fZ = m.G1
	if fZ == 0 {
		goto aV
	}
	w = c1
	aU = c2
aW:
	f0 = m.G1
	if f0 == 0 {
		goto aX
	}
	X = aU
	aV = bw
aY:
	f2 = m.G1
	if f2 == 0 {
		goto aZ
	}
	aW = aV
	aX = aT
a0:
	f4 = m.G1
	c7 = 0
	if base.B2i32(f4 == c7)|base.B2i32(bx == c7) != 0 {
		goto a1
	}
	bz = w
a2:
	f7 = m.G1
	if f7 == 0 {
		goto a3
	}
	db = bz
	dc = X
a4:
	aY = db
	aZ = dc
	bA = aW
	bB = aX
o:
	gd = m.G1
	if gd == 0 {
		goto a5
	}
	a0 = aY
	dd = aZ
	de = bA
	bC = bB
a6:
	gg = m.G1
	if gg == 0 {
		goto a7
	}
a8:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bx == 1) != 0 {
		goto a9
	}
	dg = bC
ba:
	dh = dg
bb:
	gm = m.G1
	if gm == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dn = 1
	gx = m.G1
	if gx == dn {
		I = l
		J = q
		K = d
		L = G
		N = aS
		T = k
		O = H
		U = aE
		P = r
		V = t
		Q = dn
		goto b
	}
	a1 = Y
	goto J
aR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 20
	fM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	fO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c = fN
	c1 = fR
	c2 = fO
	bw = fP
	aT = fQ
	goto aS
p:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = dm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = dl
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	Y = 0
	goto d
aT:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bx = fY
	goto aU
aV:
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	w = c3
	aU = base.B2i32(c3&18 == 0)
	goto aW
aX:
	if aU != 0 {
		a0 = w
		dd = aU
		de = bw
		bC = aT
		goto a6
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = f1
	aV = base.B2i32(w&1024 == 0)
	goto aY
aZ:
	if aV != 0 {
		aY = w
		aZ = X
		bA = aV
		bB = aT
		goto o
	}
	by = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	c4 = f3 + X
	if c4 <= by {
		goto bd
	}
	c6 = c4
be:
	aW = c6
	aX = by
	goto a0
bd:
	c5 = 1
	if w&16 == 0 {
		aY = w
		aZ = X
		bA = c5
		bB = by
		goto o
	}
	c6 = c5
	goto be
a1:
	c8 = 1
	m.StepsLeft = b - 1
	f5 = Fn2255(m, c, aW, c8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == c8 {
		di = w
		dj = X
		dk = aW
		dl = aX
		dm = 0
		goto p
	}
	bz = f5
	goto a2
a3:
	if bz != 0 {
		dh = aX
		goto bb
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9 != 0 {
		goto bf
	}
bg:
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = ga + gb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = da
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	db = gc & -1537
	dc = da
	goto a4
bf:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, f8+f9, int32(0), c9)
	goto bg
a5:
	ge = aY | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ge)
	if aZ != 0 {
		gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Y = gf
		goto d
	}
	Y = 0
	goto d
a7:
	df = 514
	if a0&df != df {
		goto bh
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if gh == 1 {
		gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		Y = gi
		goto d
	}
bh:
	if a0&1 == 0 {
		goto a8
	}
	Y = 0
	goto d
a9:
	bD = 1
	m.StepsLeft = b - 1
	gk = Fn2203(m, c, bD)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == bD {
		di = a0
		dj = dd
		dk = de
		dl = bC
		dm = bD
		goto p
	}
	dg = gk
	goto ba
bc:
	Y = dh
	goto d
K:
	if a1 != 0 {
		ap = G
		g = a1
		Z = H
		n = r
		goto e
	}
	goto a
M:
	if x == 0 {
		goto a
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	dr = 514
	a2 = dq
	a3 = base.B2i32(dq&dr != dr)
	goto N
O:
	if a3 != 0 {
		du = a3
		goto q
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	dt = base.B2i32(ds != 1)
	if ds != 1 {
		du = dt
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dy = a2
	bH = dt
	y = gB
	goto S
q:
	dv = a2 & 1
	if dv != 0 {
		goto a
	}
	bF = dv
	bG = du
	goto P
Q:
	dw = 1
	m.StepsLeft = b - 1
	gD = Fn2203(m, x, dw)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == dw {
		I = l
		J = q
		K = d
		L = bF
		N = x
		T = k
		O = bG
		U = aE
		P = bE
		V = t
		Q = 2
		goto b
	}
	dx = gD
	goto R
T:
	if y == 0 {
		goto a
	}
	bI = 0
	gG = base.B2i32(0 <= k)
	if 0 <= k {
		ap = gG
		g = y
		Z = bH
		n = bI
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	gH = base.B2i32(a4 == 0)
	if a4 == 0 {
		ap = gH
		g = y
		Z = a4
		n = bI
		goto e
	}
	bJ = y
	dz = a4
	dA = bI
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dz&255) < 192 {
		goto bj
	}
	dC = bJ
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = dC + 1
	dD = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if dD < -64 {
		dC = bK
		goto bk
	}
	bL = bK
	a5 = dD
bl:
	dE = dA + 1
	if a5&255 != 0 {
		bJ = bL
		dz = a5
		dA = dE
		goto bi
	}
	ap = bL
	g = y
	Z = a5
	n = dE
	goto e
bj:
	dB = bJ + 1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	bL = dB
	a5 = gI
	goto bl
U:
	dF = 17014971
	dG = 0
	goto V
W:
	if q != 3 {
		as = Z
		aF = 9223372036854775807
		aG = t
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if aq&36 != 0 {
		goto bm
	}
	if aq&8 != 0 {
		goto bn
	}
	if aq&18 == 0 {
		bQ = aq
		goto r
	}
	gL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gL == 0 {
		bQ = aq
		goto r
	}
	gM = m.G0
	dH = 16
	ar = gM - dH
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	gQ = Fn2403(m, gN, ar+8, gO, gP)
	a = m.M
	b = m.StepsLeft
	ib = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	m.G0 = ar + dH
	bh = ib
s:
	if bh != 0 {
		as = h
		aF = bh
		aG = t
		goto g
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gR)+16)))
	bQ = gS
r:
	es = 0
	et = int64(1) << (uint(base.I64_extend_i32_u(bQ)) % 64) & -6148914691236517206
	if et != es {
		goto a
	}
	as = h
	aF = es
	aG = et
g:
	a6 = base.B2i32(k != 0)
	aa = as
	p = aF
	aH = aG
	goto X
bm:
	ia = *(*int64)(unsafe.Add(a, uint32(h)))
	bh = ia
	goto s
bn:
	cC = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(cC, float64(-9.223372036854775e+18)) != 0 {
		as = h
		aF = int64(-9223372036854775807 - 1)
		aG = t
		goto g
	}
	if base.F64_gt(cC, float64(9.223372036854775e+18)) != 0 {
		as = h
		aF = 9223372036854775807
		aG = t
		goto g
	}
	bh = base.I64_trunc_sat_f64_s(cC)
	goto s
Y:
	if a6 == 0 {
		goto bo
	}
	dI = base.B2i32(0 <= k)
	if dI == 0 {
		goto bp
	}
	a7 = dI
	z = k - 1
	A = p
	bi = aH
l:
	dK = base.B2i32(0 <= A)
	if dK == 0 {
		goto bq
	}
	dL = dK
	cp = z
	cq = A
br:
	if ak != 0 {
		at = l
		dQ = dL
		bX = a7
		af = cp
		aK = cq
		aL = bi
		goto af
	}
	ae = cp
	cr = cq
	bj = base.I64_extend_i32_s(n)
bs:
	bk = bj - ae
	if cr < bk {
		goto bt
	}
	ew = bk
bu:
	dM = base.B2i32(ae < bj)
	if ae < bj {
		goto bv
	}
	aJ = 0
bw:
	dN = base.B2i32(uint64(aJ) < 2147483648)
	if uint64(aJ) < 2147483648 {
		cf = l
		ek = dN
		el = d
		cg = dM
		ch = g
		cz = ae
		em = aa
		cA = aJ
		eB = bk
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 18
	gY = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = gY
	bS = dN
	bT = dM
	cs = ae
	ct = aJ
	cu = bk
	goto Z
bo:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = int64(*(*uint16)(unsafe.Add(a, uint32(gU)+16)))
	if int64(1)<<(uint(ic)%64)&-6148914691236517206 != 0 {
		goto a
	}
	eu = 0
	a7 = a6
	z = eu
	A = p - base.I64_extend_i32_u(base.B2i32(eu < p))
	bi = aH
	goto l
bp:
	ev = base.I64_extend_i32_s(n)
	aI = ev + k
	gV = base.B2i32(0 <= aI)
	if 0 <= aI {
		a7 = gV
		z = aI
		A = p
		bi = aH
		goto l
	}
	cl = 0
	bR = base.B2i32(p < cl)
	if bR == 0 {
		goto bx
	}
	dJ = q
	cm = cl
by:
	if ak != 0 {
		bU = l
		bV = dJ
		bW = bR
		cv = aI
		ex = p
		bl = cm
		goto ad
	}
	ae = 0
	cr = cm
	bj = ev
	goto bs
bz:
	a7 = bR
	z = 0
	A = aI + p
	bi = cl
	goto l
bx:
	gW = base.B2i32(q == 3)
	if q == 3 {
		goto bz
	}
	dJ = gW
	cm = p
	goto by
bq:
	cn = 0
	gX = base.B2i32(A < cn-z)
	if A < cn-z {
		goto bA
	}
	co = cn - A
bB:
	dL = gX
	cp = z - co
	cq = co
	goto br
bA:
	co = z
	goto bB
bt:
	ew = cr
	goto bu
bv:
	aJ = ew
	goto bw
aa:
	dO = 1
	m.StepsLeft = b - 1
	g0 = Fn2258(m, a8, 16863745, -1, dO, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == dO {
		I = a8
		J = bS
		K = d
		L = bT
		N = g
		T = cs
		O = aa
		U = ct
		P = n
		V = cu
		Q = 3
		goto b
	}
	dP = g0
	goto ab
ac:
	m.StepsLeft = b
	return
ae:
	ad = bU
	be = bV
	aB = d
	bf = bW
	s = g
	aN = cv
	aC = aa
	ah = bl
	aO = bl
	goto j
ag:
	a9 = dQ
	goto ah
ai:
	if a9 != 0 {
		bc = a9
		aw = d
		ax = bX
		ay = g
		S = af
		az = aa
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+16)))
	bY = base.B2i32(dS&2 == 0)
	o = dS
	i = dR
	goto aj
ak:
	if bY != 0 {
		goto bC
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	g7 = base.B2i32(dT != 1)
	if dT == 1 {
		g8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		au = g7
		ab = g8
		goto f
	}
bC:
	if o&16 != 0 {
		goto bD
	}
	dW = 0
	bZ = o & 1
	if bZ != 0 {
		au = bZ
		ab = dW
		goto f
	}
	b0 = bZ
	b1 = dW
	goto al
bD:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g9 = base.B2i32(o&1024 == 0)
	if o&1024 == 0 {
		au = g9
		ab = dU
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	au = dV
	ab = dU + dV
	goto f
am:
	hb = m.G1
	if hb == 2 {
		goto bE
	}
	ba = i
	bb = 1
bF:
	hi = m.G1
	hj = m.G1
	if hj == 2 {
		goto bG
	}
	dY = 0
bH:
	if base.B2i32(hi == 0)|base.B2i32(dY == 0) != 0 {
		goto bI
	}
	dZ = bb
bJ:
	hs = m.G1
	if hs == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hD = m.G1
	if hD == 1 {
		I = at
		J = b0
		K = o
		L = b1
		N = g
		T = af
		O = i
		U = aK
		P = n
		V = aL
		Q = 4
		goto b
	}
	d1 = b2
	goto an
bE:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dX)))
	hh = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ba = hg
	bb = hh
	goto bF
bL:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ba
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bb
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	b2 = 0
	goto m
bG:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	dY = hp
	goto bH
bI:
	m.StepsLeft = b - 1
	hq = Fn2203(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		goto bL
	}
	dZ = hq
	goto bJ
bK:
	if dZ != 0 {
		ht = *(*int32)(unsafe.Add(a, uint32(ba)+12))
		b2 = ht
		goto m
	}
	b2 = 0
	goto m
ao:
	ac = ab
	av = g
	ag = af
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = base.B2i32(uint64(ag) < 8)
	if uint64(ag) < 8 {
		bc = hF
		aw = o
		ax = ac
		ay = av
		S = ag
		az = i
		goto i
	}
	hG = base.B2i32(ac < 8)
	if ac < 8 {
		bc = hG
		aw = o
		ax = ac
		ay = av
		S = ag
		az = i
		goto i
	}
	d2 = 8
	d3 = ac - d2
	ey = ag - 8
	bm = *(*int64)(unsafe.Add(a, uint32(av)))
	d4 = av + d2
	hH = base.B2i32((bm|(bm-72340172838076673))&-9187201950435737472 == 0)
	if (bm|(bm-72340172838076673))&-9187201950435737472 == 0 {
		ac = d3
		av = d4
		ag = ey
		goto bM
	}
	d7 = hH
	b3 = o
	d8 = d3
	b4 = d4 - 8
	cw = ey + 8
	b5 = i
	goto ar
ap:
	d5 = base.B2i32(S <= 0)
	if S <= 0 {
		ad = at
		be = d5
		aB = aw
		bf = ax
		s = ay
		aN = S
		aC = az
		ah = aK
		aO = aL
		goto j
	}
	d6 = d5
	goto aq
as:
	aA = b4
	aM = cw
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	d9 = 0
	ea = base.B2i32(bd <= d9)
	if ea == d9 {
		goto bO
	}
	hK = base.B2i32(bd == 0)
	if bd == 0 {
		ad = at
		be = hK
		aB = b3
		bf = bd
		s = aA
		aN = aM
		aC = b5
		ah = aK
		aO = aL
		goto j
	}
	eb = aA
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = eb + 1
	ec = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	hL = base.B2i32(ec < -64)
	if ec < -64 {
		eb = b6
		goto bP
	}
	ed = hL
	b7 = b6
bQ:
	cx = 1
	hM = base.B2i32(cx < aM)
	ez = aM - cx
	if cx < aM {
		aA = b7
		aM = ez
		goto bN
	}
	ee = ed
	ef = hM
	eg = b7
	eA = ez
	goto at
bO:
	ed = ea
	b7 = aA + 1
	goto bQ
au:
	if ah <= 0 {
		bg = s
		cb = aC
		goto t
	}
	aD = s
	bn = ah
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if 0 < b8 {
		goto bS
	}
	if b8 == 0 {
		bg = aD
		cb = b8
		goto t
	}
	eh = aD
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = eh + 1
	hO = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if hO < -64 {
		eh = b9
		goto bT
	}
	ca = b9
bU:
	cy = 1
	hP = base.B2i32(cy < bn)
	if cy < bn {
		aD = ca
		bn = bn - cy
		goto bR
	}
	bg = ca
	cb = hP
t:
	ei = bg - s
	cc = ei
	cd = bg
	ce = cb
	bo = base.I64_extend_i32_s(ei)
	goto av
bS:
	ca = aD + 1
	goto bU
aw:
	ej = 1
	m.StepsLeft = b - 1
	Fn2352(m, ad, s, bo, -1, ej)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == ej {
		I = ad
		J = cc
		K = aB
		L = cd
		N = s
		T = aN
		O = ce
		U = bo
		P = n
		V = aO
		Q = 5
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b
	return
aA:
	if cg != 0 {
		goto bV
	}
	en = 0
bW:
	ci = ch + en
	cj = base.I32_wrap_i64(cA)
	goto aB
bV:
	en = base.I32_wrap_i64(cz)
	goto bW
aC:
	m.StepsLeft = b - 1
	Fn2343(m, cf, ci, cj, 0, -1)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		I = cf
		J = ci
		K = cj
		L = cg
		N = ch
		T = cz
		O = em
		U = cA
		P = n
		V = eB
		Q = 6
		goto b
	}
	goto a
	goto a
}
func Fn3797(m *base.Module, l0 int32) int64 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5655(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a7, a8, a9, ba, bb, p, bc, bd, be, bf, bg, bh, g, at, c int32
	var d, e, au, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, R, br, bs int32
	var bt, G, S, bu, bv, v, bw, av, bx, aw, by, bz, T, bA, U, bB int32
	var bC, w, bD, ax, bE, bF, ay, bG, V, bH, W, bI, bJ, x, bK, az int32
	var bL, bM, bN, X, bO, Y, bP, bQ, y, bR, aA, bS, bT, bU, Z, bV int32
	var aa, bW, bX, z, bY, aB, bZ, b0, b1, ab, b2, ac, b3, b4, A, b5 int32
	var aC, b6, b7, b8, ad, b9, ae, ca, cb, B, cc, aD, cd, aE, ce, cf int32
	var af, cg, ag, ch, ci, C, cj, aF, ck, cl, cm, ah, cn, ai, co, cp int32
	var D, cq, aG, cr, cs, ct, aj, cu, ak, cv, cw, E, cx, aH, cy, aI int32
	var cz, cA, al, cB, am, cC, aJ, cD, n, cE, H, aK, aL, q, I, cF int32
	var cG, J, aM, cH, aN, aO, aP, cI, F, cJ, aQ, r, aR, cK, K, aS int32
	var cL, aT, cM, L, cN, aU, cO, N, aV, cP, aW, cQ, O, cR, aX, cS int32
	var P, cT, aY, cU, aZ, a0, a1, cV, a2, an, s, ao, ap, a3, cW, aq int32
	var cX, ar, as, cY, cZ, c0, a4, c1, a5, t, c2, c3, a6, c4, Q, h int32
	var i, j, k, l, c5, c6, c7, c8, c9, da, u, db, dc, dd int32
	var de int64
	o = 0
	a7 = m.G1
	if a7 == 2 {
		goto d
	}
	g = l0
	at = o
	c = o
	d = o
	e = o
	au = o
e:
	bi = m.G1
	if bi == 2 {
		goto f
	}
	f = o
g:
	bp = m.G1
	if bp == 0 {
		goto h
	}
	G = at
	S = au
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	v = G
k:
	bw = m.G1
	if v != 0 {
		goto l
	}
	av = 1
m:
	if av != 0 {
		goto n
	}
	U = v
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	w = U
q:
	bD = m.G1
	if w != 0 {
		goto r
	}
	ax = 1
s:
	if ax != 0 {
		goto t
	}
	W = w
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	x = W
w:
	bK = m.G1
	if x != 0 {
		goto x
	}
	az = 1
y:
	if az != 0 {
		goto z
	}
	Y = x
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	y = Y
C:
	bR = m.G1
	if y != 0 {
		goto D
	}
	aA = 1
E:
	if aA != 0 {
		goto F
	}
	aa = y
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	z = aa
I:
	bY = m.G1
	if z != 0 {
		goto J
	}
	aB = 1
K:
	if aB != 0 {
		goto L
	}
	ac = z
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	A = ac
O:
	b5 = m.G1
	if A != 0 {
		goto P
	}
	aC = 1
Q:
	if aC != 0 {
		goto R
	}
	ae = A
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	B = ae
U:
	cc = m.G1
	if B != 0 {
		goto V
	}
	aD = 1
W:
	if aD != 0 {
		goto X
	}
	ag = B
Y:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	C = ag
aa:
	cj = m.G1
	if C != 0 {
		goto ab
	}
	aF = 1
ac:
	if aF != 0 {
		goto ad
	}
	ai = C
ae:
	co = m.G1
	if co == 0 {
		goto af
	}
	D = ai
ag:
	cq = m.G1
	if D != 0 {
		goto ah
	}
	aG = 1
ai:
	if aG != 0 {
		goto aj
	}
	ak = D
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	E = ak
am:
	cx = m.G1
	if E != 0 {
		goto an
	}
	aH = 1
ao:
	if aH != 0 {
		goto ap
	}
	am = E
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
as:
	aJ = am
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	s = aJ
	ao = c
	ap = d
	a3 = e
av:
	cW = m.G1
	if cW == 0 {
		goto aw
	}
	ar = ao
	as = a3
ax:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	a4 = as
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	a5 = s
aB:
	t = a5
aC:
	c2 = m.G1
	if c2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = bc
	at = bh
	c = bd
	d = be
	e = bf
	au = bg
	goto e
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = l
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = S
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	m.StepsLeft = b
	return 0
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto g
h:
	bq = m.G0
	R = bq - 16
	m.G0 = R
	br = *(*int32)(unsafe.Add(a, _consts[43]))
	if br == 0 {
		goto aE
	}
aF:
	bt = *(*int32)(unsafe.Add(a, _consts[45]))
	G = bt
	S = R
	goto i
aE:
	bs = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bs
	goto aF
j:
	if G != 0 {
		aJ = G
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, _consts[55]))
	v = bv
	goto k
l:
	av = bw
	goto m
n:
	bx = m.G1
	aw = 0
	if base.B2i32(bx == aw)|base.B2i32(f == aw) != 0 {
		goto aG
	}
	T = v
aH:
	bA = m.G1
	if bA == 0 {
		goto aI
	}
aJ:
	U = T
	goto o
aG:
	m.StepsLeft = b - 1
	by = Fn9884(m, 16898532, 12)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		h = v
		i = c
		j = d
		k = e
		l = 0
		goto a
	}
	T = by
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[55])) = T
	goto aJ
p:
	*(*int32)(unsafe.Add(a, _consts[47])) = U
	bC = *(*int32)(unsafe.Add(a, _consts[56]))
	w = bC
	goto q
r:
	ax = bD
	goto s
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto aK
	}
	V = w
aL:
	bH = m.G1
	if bH == 0 {
		goto aM
	}
aN:
	W = V
	goto u
aK:
	m.StepsLeft = b - 1
	bF = Fn9884(m, 16885926, 3)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bG = m.G1
	if bG == ay {
		h = w
		i = c
		j = d
		k = e
		l = ay
		goto a
	}
	V = bF
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[56])) = V
	goto aN
v:
	*(*int32)(unsafe.Add(a, _consts[49])) = W
	bJ = *(*int32)(unsafe.Add(a, _consts[57]))
	x = bJ
	goto w
x:
	az = bK
	goto y
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
	X = x
aP:
	bO = m.G1
	if bO == 0 {
		goto aQ
	}
aR:
	Y = X
	goto A
aO:
	m.StepsLeft = b - 1
	bM = Fn9884(m, 16894592, 3)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		h = x
		i = c
		j = d
		k = e
		l = 2
		goto a
	}
	X = bM
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[57])) = X
	goto aR
B:
	*(*int32)(unsafe.Add(a, _consts[50])) = Y
	bQ = *(*int32)(unsafe.Add(a, _consts[58]))
	y = bQ
	goto C
D:
	aA = bR
	goto E
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto aS
	}
	Z = y
aT:
	bV = m.G1
	if bV == 0 {
		goto aU
	}
aV:
	aa = Z
	goto G
aS:
	m.StepsLeft = b - 1
	bT = Fn9884(m, 16881127, 13)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = y
		i = c
		j = d
		k = e
		l = 3
		goto a
	}
	Z = bT
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[58])) = Z
	goto aV
H:
	*(*int32)(unsafe.Add(a, _consts[51])) = aa
	bX = *(*int32)(unsafe.Add(a, _consts[59]))
	z = bX
	goto I
J:
	aB = bY
	goto K
L:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	ab = z
aX:
	b2 = m.G1
	if b2 == 0 {
		goto aY
	}
aZ:
	ac = ab
	goto M
aW:
	m.StepsLeft = b - 1
	b0 = Fn9884(m, 16862099, 7)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = z
		i = c
		j = d
		k = e
		l = 4
		goto a
	}
	ab = b0
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[59])) = ab
	goto aZ
N:
	*(*int32)(unsafe.Add(a, _consts[52])) = ac
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	A = b4
	goto O
P:
	aC = b5
	goto Q
R:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 5) != 0 {
		goto a0
	}
	ad = A
a1:
	b9 = m.G1
	if b9 == 0 {
		goto a2
	}
a3:
	ae = ad
	goto S
a0:
	m.StepsLeft = b - 1
	b7 = Fn9884(m, 16902443, 6)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = A
		i = c
		j = d
		k = e
		l = 5
		goto a
	}
	ad = b7
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[60])) = ad
	goto a3
T:
	*(*int32)(unsafe.Add(a, _consts[45])) = ae
	cb = *(*int32)(unsafe.Add(a, _consts[61]))
	B = cb
	goto U
V:
	aD = cc
	goto W
X:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
	af = B
a5:
	cg = m.G1
	if cg == 0 {
		goto a6
	}
a7:
	ag = af
	goto Y
a4:
	aE = 6
	m.StepsLeft = b - 1
	ce = Fn9884(m, 16901551, aE)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = B
		i = c
		j = d
		k = e
		l = aE
		goto a
	}
	af = ce
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[61])) = af
	goto a7
Z:
	*(*int32)(unsafe.Add(a, _consts[53])) = ag
	ci = *(*int32)(unsafe.Add(a, _consts[62]))
	C = ci
	goto aa
ab:
	aF = cj
	goto ac
ad:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	ah = C
a9:
	cn = m.G1
	if cn == 0 {
		goto ba
	}
bb:
	ai = ah
	goto ae
a8:
	m.StepsLeft = b - 1
	cl = Fn9884(m, 16901216, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = C
		i = c
		j = d
		k = e
		l = 7
		goto a
	}
	ah = cl
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[62])) = ah
	goto bb
af:
	*(*int32)(unsafe.Add(a, _consts[54])) = ai
	cp = *(*int32)(unsafe.Add(a, _consts[63]))
	D = cp
	goto ag
ah:
	aG = cq
	goto ai
aj:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 8) != 0 {
		goto bc
	}
	aj = D
bd:
	cu = m.G1
	if cu == 0 {
		goto be
	}
bf:
	ak = aj
	goto ak
bc:
	m.StepsLeft = b - 1
	cs = Fn9884(m, 16896440, 9)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = D
		i = c
		j = d
		k = e
		l = 8
		goto a
	}
	aj = cs
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[63])) = aj
	goto bf
al:
	*(*int32)(unsafe.Add(a, _consts[64])) = ak
	cw = *(*int32)(unsafe.Add(a, _consts[65]))
	E = cw
	goto am
an:
	aH = cx
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 9) != 0 {
		goto bg
	}
	al = E
bh:
	cB = m.G1
	if cB == 0 {
		goto bi
	}
bj:
	am = al
	goto aq
bg:
	aI = 9
	m.StepsLeft = b - 1
	cz = Fn9884(m, 16883897, aI)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = E
		i = c
		j = d
		k = e
		l = aI
		goto a
	}
	al = cz
	goto bh
bi:
	*(*int32)(unsafe.Add(a, _consts[65])) = al
	goto bj
ar:
	*(*int32)(unsafe.Add(a, _consts[66])) = am
	goto as
au:
	n = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	de = *(*int64)(unsafe.Add(a, uint32(n+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = base.I32_wrap_i64(int64(uint64(de*base.I64_extend_i32_u(g-cE)) >> 48))
	aK = H & 31
	aL = 0
	q = int32(1) << (uint(H) % 32)
	I = int32(uint32(H) >> 5)
	cF = *(*int32)(unsafe.Add(a, uint32(n+I<<2+60)))
	if q&cF == aL {
		goto bk
	}
	J = aL
bl:
	aM = J << 3
	cH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48]))) = cH
	aN = n + 2108
	aO = 2
	aP = int32(uint32(H) >> (uint(aO) % 32))
	cI = *(*int32)(unsafe.Add(a, uint32(aN+(aP|4)&16380)))
	F = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(aN+aP&16376)))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46]))) = (int32(uint32(cI)>>(uint(aK)%32))<<(uint(F)%32)&aO|int32(uint32(cJ)>>(uint(aK)%32))&F)<<(uint(F)%32) | F
	aQ = J + F
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r&32 != 0 {
		goto bm
	}
	K = aQ
bn:
	aS = n + I<<2
	cL = *(*int32)(unsafe.Add(a, uint32(aS+572)))
	if q&cL != 0 {
		goto bo
	}
	L = K
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(aS+828)))
	if q&cN != 0 {
		goto bq
	}
	N = L
br:
	aV = n + I<<2
	cP = *(*int32)(unsafe.Add(a, uint32(aV+316)))
	if q&cP != 0 {
		goto bs
	}
	O = N
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(aV+1852)))
	if q&cR != 0 {
		goto bu
	}
	P = O
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(n+I<<2+1084)))
	if q&cT != 0 {
		goto bw
	}
	aZ = P
bx:
	a0 = g & 3
	if g == 0 {
		goto b
	}
	if a0 != 0 {
		goto b
	}
	if r&127007 == 53274 {
		an = r & 131072
		goto by
	}
	if r&31 != 26 {
		goto b
	}
	if r&127002 == 53274 {
		goto b
	}
	if r&131072 != 0 {
		goto bz
	}
	a1 = 1610612736
bA:
	a2 = a1
bB:
	an = a2 & 268435456
by:
	s = aZ
	ao = base.B2i32(an == 0)
	ap = a0
	a3 = an
	goto av
bk:
	*(*int32)(unsafe.Add(a, _consts[46])) = 6
	cG = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cG
	J = 1
	goto bl
bm:
	aR = aQ << 3
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))) = 6
	cK = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[48]))) = cK
	K = J | 2
	goto bn
bo:
	aT = K << 3
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46]))) = 6
	cM = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[48]))) = cM
	L = K + 1
	goto bp
bq:
	aU = L << 3
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[46]))) = 6
	cO = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48]))) = cO
	N = L + 1
	goto br
bs:
	aW = N << 3
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[46]))) = 6
	cQ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[48]))) = cQ
	O = N + 1
	goto bt
bu:
	aX = O << 3
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46]))) = 6
	cS = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48]))) = cS
	P = O + 1
	goto bv
bw:
	aY = P << 3
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[46]))) = 6
	cU = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[48]))) = cU
	aZ = P + 1
	goto bx
b:
	cV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	a2 = cV
	goto bB
bz:
	a1 = 1879048193
	goto bA
aw:
	if ao != 0 {
		t = s
		goto aC
	}
	aq = s << 3
	cX = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48]))) = cX
	ar = aq + 20112612
	as = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	cZ = Fn5566(m, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		h = s
		i = ar
		j = ap
		k = as
		l = 10
		goto a
	}
	a4 = cZ
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	a5 = s + 1
	goto aB
aD:
	if g == 0 {
		Q = t
		goto c
	}
	if ap != 0 {
		Q = t
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3&1 == 0 {
		Q = t
		goto c
	}
	a6 = t << 3
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[46]))) = 6
	c4 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[48]))) = c4
	Q = t + 1
c:
	*(*int64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[48]))) = 0
	m.G0 = S + 16
	m.StepsLeft = b
	return 20112608
}
func Fn6232(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ff, fg, fh, fi, fj, z, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, c, c9, aV, aE, aF, da, aG, aH, bJ, aI, aJ int32
	var aK, aL, aM, fy, fz, fA, fB, fC, fD, fE, e, fF, fG, db, fH, bK int32
	var w, fI, dc, fJ, dd, fK, bL, aW, fL, de, bM, fM, df, bN, fN, fO int32
	var fP, fQ, fR, dg, fS, fT, dh, di, fU, fV, fW, fX, fY, fZ, f0, dj int32
	var f1, f2, aX, f3, bO, dk, f4, f5, bP, bQ, aY, f6, dl, f7, f8, bR int32
	var f9, dm, ga, gb, dn, aZ, gc, gd, ge, gf, gg, gh, gi, do, gj, gk int32
	var gl, bS, gm, B, gn, dp, gp, bT, a0, gq, dq, gr, gs, C, D, E int32
	var G, H, dr, ds, bU, bV, bW, bX, gt, dt, bY, a1, gu, gv, du, I int32
	var dv, dw, a2, aa, T, gw, dx, X, a3, gx, gy, dy, dz, a4, bZ, dA int32
	var dB, dC, dD, dE, a5, dF, dG, dH, dI, J, gz, gA, gB, a6, gC, dJ int32
	var dK, b0, dL, gD, gE, a7, dM, aN, b1, gF, gG, gH, a8, gI, dN, dO int32
	var b2, dP, gJ, dQ, gK, gL, dR, dS, dT, b3, dU, dV, b4, a9, gM, aO int32
	var aw, ax, b5, ba, gN, gO, b6, dW, gP, dX, dY, bb, b7, b8, dZ, d0 int32
	var d1, d2, d3, d4, b9, ca, ay, az, aA, aB, gQ, gR, gS, U, gT, d5 int32
	var d6, cb, gU, gV, gW, gX, gY, gZ, g0, g1, cc, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, d7, ha, hb, hc, hd, he, hf, hg, d8, hh, hi, hj, hk int32
	var hl, hm, hn, d9, ea, bc, bd, be, bf, bg, bh, bi, bj, f, g, ho int32
	var eb, hp, cd, aP, hq, ec, hr, ce, hs, ht, hu, hv, hw, ed, hx, hy int32
	var ee, ef, hz, hA, hB, hC, hD, hE, hF, eg, hG, hH, bk, hI, cf, eh int32
	var hJ, hK, cg, ch, bl, hL, ei, hM, hN, ci, hO, ej, hP, hQ, ek, bm int32
	var hR, hS, hT, hU, hV, hW, hX, el, hY, hZ, h0, cj, h1, em, bn, h2 int32
	var h3, bo, h4, V, K, L, W, aQ, en, eo, ck, cl, cm, cn, h5, h6 int32
	var co, h7, F, cp, cq, ep, eq, er, aR, h8, aS, h9, es, et, Y, eu int32
	var ev, ia, ew, ex, ey, aT, ez, cr, eA, eB, ib, ic, bp, bq, cs, ct int32
	var cu, cv, cw, id, ie, ig, ih, ii, ij, cx, ik, il, im, br, cy, cz int32
	var in, io, ip, iq, ir, is, it, cA, iu, eC, iv, iw, cB, ix, eD, iy int32
	var iz, eE, eF, iA, iB, iC, iD, iE, iF, cC, iG, iH, iI, iJ, iK, ab int32
	var eG, ac, ad, ae, af, ag, iL, iM, aU, iN, eH, iO, iP, iQ, bs, iR int32
	var eI, bt, iS, cD, iT, iU, iV, iW, iX, eJ, iY, iZ, eK, eL, i0, i1 int32
	var i2, i3, i4, i5, i6, eM, i7, i8, cE, eN, cF, cG, i9, eO, ja, jb int32
	var jc, jd, je, jf, jg, jh, eP, ji, jj, jk, jl, jm, jn, bu, jo, jp int32
	var jq, d, eQ, ah, eR, N, Z, O, P, Q, R, S, bv, cH, jr, js int32
	var jt, x, ju, bw, jv, jw, jx, bx, jy, eS, eT, jz, eU, jA, aC, aD int32
	var jB, jC, eV, cI, cJ, eW, by, jD, eX, jE, eY, eZ, jF, bz, bA, bB int32
	var jG, jH, jI, jJ, jK, jL, cK, jM, jN, jO, bC, cL, cM, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, e0, e1, jX, jY, e2, jZ, j0, j1, j2, j3, j4 int32
	var j5, cN, j6, j7, j8, e3, j9, cO, ka, cP, cQ, bD, kb, cR, kc, kd int32
	var ke, kf, kg, bE, kh, ki, kj, kk, bF, cS, e4, e5, kl, km, kn, ko int32
	var kp, kq, kr, e6, ks, kt, ku, cT, cU, kv, e7, kw, kx, e8, ky, kz int32
	var kA, kB, kC, kD, kE, bG, kF, kG, kH, e9, kI, ai, kJ, fa, kK, kL int32
	var fb, kM, bH, bI, kN, kO, kP, fc, kQ, fd, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, kR, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, kS, kT, c8, kU, kV, kW, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, kX, kY, kZ, k0, k1, k2, A int32
	var k3, k4, k5 int32
	var fe, k6 int64
	y = 0
	ff = m.G1
	if ff == 2 {
		goto l
	}
	c = l0
	c9 = y
	aV = y
	aE = y
	aF = y
	da = y
	aG = y
	aH = y
	bJ = y
	aI = y
	aJ = y
	aK = y
	aL = y
	aM = y
m:
	fy = m.G1
	if fy == 2 {
		goto n
	}
	e = y
o:
	fF = m.G1
	if fF == 0 {
		goto p
	}
	bK = c9
	w = da
q:
	fI = m.G1
	if fI == 0 {
		goto r
	}
	bL = bK
	aW = bJ
s:
	fL = m.G1
	if aW != 0 {
		goto t
	}
	de = 1
u:
	bM = 0
	fM = m.G1
	if base.B2i32(fM == bM)|base.B2i32(e == bM) != 0 {
		goto v
	}
	df = bM
w:
	if df != 0 {
		goto x
	}
	B = aW
y:
	gn = m.G1
	if gn == 0 {
		goto z
	}
	bT = bL
	a0 = aV
A:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	gs = m.G1
	if gs == 0 {
		goto D
	}
	C = aI
	D = aJ
	E = aK
	G = aL
	H = aM
E:
	dr = bT
	ds = a0
	bU = aE
	bV = aF
	bW = aG
	bX = aH
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto G
	}
	bY = dr
	a1 = ds
H:
	gu = m.G1
	if gu == 0 {
		goto I
	}
	du = bX
J:
	I = bY
	dv = a1
	dw = bU
	a2 = bV
	aa = bW
	T = du
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto L
	}
	X = dv
	a3 = dw
M:
	gx = m.G1
	if gx == 0 {
		goto N
	}
	J = a3
O:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	a6 = a2
Q:
	gC = m.G1
	if gC == 0 {
		goto R
	}
	dK = a6
S:
	b0 = X
	dL = dK
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	if gD == 0 {
		goto U
	}
	aN = b0
	b1 = dL
V:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
	a8 = b1
X:
	gI = m.G1
	if gI == 0 {
		goto Y
	}
	dO = a8
Z:
	b2 = aN
	dP = dO
aa:
	gJ = m.G1
	if gJ != 0 {
		goto ab
	}
	dQ = J - b2
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	gK = *(*int32)(unsafe.Add(a, uint32(D)))
	gL = *(*int32)(unsafe.Add(a, uint32(C)))
	dR = dQ
	dS = gK
	dT = gL
ac:
	b3 = dR
	dU = dP
	dV = aa
	b4 = dS
	a9 = dT
ad:
	gM = m.G1
	if gM == 0 {
		goto ae
	}
	dZ = I
	d0 = a9
	d1 = b3
	d2 = dU
	d3 = dV
	d4 = b4
af:
	b9 = dZ
	ca = d0
	ay = d1
	az = d2
	aA = d3
	aB = d4
ag:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	U = ca
ai:
	gT = m.G1
	if gT == 0 {
		goto aj
	}
	cb = b9
ak:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	d9 = cb
	ea = U
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = B
	bh = C
	bi = D
	bj = E
	f = G
	g = H
ao:
	ho = m.G1
	if ho == 0 {
		goto ap
	}
	cd = d9
	aP = ea
aq:
	hq = m.G1
	if aP != 0 {
		goto ar
	}
	ec = 1
as:
	if ec != 0 {
		goto at
	}
	bn = aP
au:
	h2 = m.G1
	if h2 == 0 {
		goto av
	}
	bo = cd
aw:
	h4 = m.G1
	if h4 == 0 {
		goto ax
	}
	V = bd
	K = bf
	L = bh
	W = bj
ay:
	aQ = c
	en = bo
	eo = bn
	ck = bc
	cl = be
	cm = bg
	cn = bi
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto aA
	}
	co = en
aB:
	h7 = m.G1
	if h7 == 0 {
		goto aC
	}
	bp = aQ
	bq = co
	cs = eo
	ct = ck
	cu = cl
	cv = cm
	cw = cn
aD:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
aF:
	iK = m.G1
	if iK == 0 {
		goto aG
	}
	ab = bp
	eG = bq
	ac = cs
	ad = ct
	ae = cu
	af = cv
	ag = cw
aH:
	iL = m.G1
	if iL == 0 {
		goto aI
	}
	aU = eG
aJ:
	iN = m.G1
	if aU != 0 {
		goto aK
	}
	eH = 1
aL:
	if eH != 0 {
		goto aM
	}
	bt = aU
aN:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(e == 9) != 0 {
		goto aO
	}
aP:
	jm = m.G1
	if jm == 0 {
		goto aQ
	}
	bu = ab
aR:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 10) != 0 {
		goto aS
	}
aT:
	jq = m.G1
	if jq == 0 {
		goto aU
	}
	d = bu
	eQ = bt
	ah = ac
	eR = ad
	N = V
	Z = ae
	O = K
	P = af
	Q = L
	R = ag
	S = W
aV:
	bv = eQ
	cH = eR
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(e == 11) != 0 {
		goto aX
	}
	x = cH
aY:
	ju = m.G1
	if ju == 0 {
		goto aZ
	}
	bw = bv
a0:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
	bx = bw
a2:
	jy = m.G1
	if jy == 0 {
		goto a3
	}
	eT = bx
a4:
	jz = m.G1
	if jz == 0 {
		goto a5
	}
	aC = eT
	aD = ah
a6:
	jB = m.G1
	if jB == 0 {
		goto a7
	}
	bz = aC
	bA = aD
	bB = Z
a8:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	cO = bz
ba:
	ka = m.G1
	if ka == 0 {
		goto bb
	}
bc:
	cP = cO
	cQ = bA
	bD = bB
bd:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 14) != 0 {
		goto be
	}
	ai = cQ
bf:
	kJ = m.G1
	if kJ == 0 {
		goto bg
	}
	bH = cP
	bI = x
bh:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 15) != 0 {
		goto bi
	}
bj:
	kP = m.G1
	if kP == 0 {
		goto bk
	}
	fd = d
bl:
	aj = fd
	ak = bH
	al = ai
	am = bI
	an = N
	ao = bD
	ap = O
	aq = P
	ar = Q
	as = R
	at = S
	au = f
	av = g
b:
	kR = m.G1
	if kR == 0 {
		goto bm
	}
	cV = aj
	cW = ak
	cX = al
	cY = am
	cZ = an
	c0 = ao
	c1 = ap
	c2 = aq
	c3 = ar
	c4 = as
	c5 = at
	c6 = au
	c7 = av
g:
	kS = m.G1
	if kS == 0 {
		goto bn
	}
	c8 = cV
bo:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
bq:
	kW = m.G1
	if kW == 0 {
		goto br
	}
	m.StepsLeft = b
	return
l:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 56
	fj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	fl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(z)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(z)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(z)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(z)+52))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = fk
	c9 = fw
	aV = fx
	aE = fl
	aF = fn
	da = fm
	aG = fo
	aH = fp
	bJ = fq
	aI = fr
	aJ = fs
	aK = ft
	aL = fu
	aM = fv
	goto m
a:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = v
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = u
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 56
	m.StepsLeft = b
	return
n:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	e = fE
	goto o
p:
	fG = m.G0
	db = fG - 16
	m.G0 = db
	fH = *(*int32)(unsafe.Add(a, uint32(c+72)))
	bK = fH
	w = db
	goto q
r:
	if bK == 0 {
		goto bs
	}
bt:
	dd = c + 68
	fK = *(*int32)(unsafe.Add(a, uint32(dd)))
	bL = dd
	aW = fK
	goto s
bs:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	fJ = base.B2i32(dc&16 == 0)
	if dc&16 == 0 {
		d9 = fJ
		ea = aV
		bc = aE
		bd = aF
		be = aG
		bf = aH
		bg = bJ
		bh = aI
		bi = aJ
		bj = aK
		f = aL
		g = aM
		goto ao
	}
	goto bt
t:
	de = fL
	goto u
v:
	df = de
	goto w
x:
	bN = 0
	fN = m.G1
	if fN == 2 {
		goto bu
	}
	dh = bN
	di = bN
bv:
	fU = m.G1
	if fU == 2 {
		goto bw
	}
	dj = bN
bx:
	f1 = m.G1
	if f1 == 0 {
		goto by
	}
	aX = di
bz:
	f3 = m.G1
	if f3 == 0 {
		goto bA
	}
	bQ = dh
	aY = aX
bB:
	f6 = m.G1
	dl = 0
	if base.B2i32(f6 == dl)|base.B2i32(dj == dl) != 0 {
		goto bC
	}
	bR = bQ
bD:
	f9 = m.G1
	if f9 == 0 {
		goto bE
	}
	dn = aY
bF:
	aZ = dn
c:
	gc = m.G1
	if gc == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gm = m.G1
	if gm == 1 {
		h = c
		i = bL
		j = aV
		k = aE
		l = aF
		n = aG
		o = aH
		p = aW
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = 0
		goto a
	}
	B = bS
	goto y
bu:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(dg)))
	fT = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = fT
	di = fS
	goto bv
bH:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aY
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 8
	bS = 0
	goto d
bw:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	dj = f0
	goto bx
by:
	f2 = *(*int32)(unsafe.Add(a, _consts[67]))
	aX = f2
	goto bz
bA:
	if aX != 0 {
		aZ = aX
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, _consts[68]))
	if !(0 <= bO) {
		bQ = bO
		aY = 0
		goto bB
	}
	dk = bO & 16777215
	f4 = *(*int32)(unsafe.Add(a, _consts[69]))
	if dk < f4 {
		goto bI
	}
	bP = 0
bJ:
	*(*int32)(unsafe.Add(a, _consts[67])) = bP
	bS = bP
	goto d
bI:
	f5 = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[70])))
	bP = f5
	goto bJ
bC:
	m.StepsLeft = b - 1
	f7 = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bH
	}
	bR = f7
	goto bD
bE:
	if bR < 0 {
		aZ = aY
		goto c
	}
	dm = bR & 16777215
	ga = *(*int32)(unsafe.Add(a, _consts[69]))
	if ga <= dm {
		aZ = 0
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dm<<4)+uint32(_consts[70])))
	dn = gb
	goto bF
bG:
	bS = aZ
	goto d
z:
	dp = B + 12
	gp = *(*int32)(unsafe.Add(a, uint32(dp)))
	bT = dp
	a0 = gp
	goto A
B:
	m.StepsLeft = b - 1
	Fn6233(m, c, 0)
	a = m.M
	b = m.StepsLeft
	dq = 1
	gr = m.G1
	if gr == dq {
		h = c
		i = bT
		j = a0
		k = aE
		l = aF
		n = aG
		o = aH
		p = B
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = dq
		goto a
	}
	goto C
D:
	C = c + 96
	D = c + 92
	E = c + 88
	G = base.B2i32(a0 != 1)
	H = c + 100
	goto E
G:
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = dt
	a1 = base.B2i32(dt == 0)
	goto H
I:
	if a1 != 0 {
		b9 = bY
		ca = a1
		ay = bU
		az = bV
		aA = bW
		aB = bX
		goto ag
	}
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	du = gv
	goto J
L:
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	X = T + dx
	a3 = dx
	goto M
N:
	if G != 0 {
		J = I + X
		goto O
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gy != 10 {
		aj = c
		ak = I
		al = X
		am = a3
		an = a2
		ao = aa
		ap = T
		aq = B
		ar = C
		as = D
		at = E
		au = G
		av = H
		goto b
	}
	dy = 1
	dz = a3 + T
	a4 = I - dy
	bZ = dz + dy
	dA = dz
	dB = aa
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	dC = 0
	if a4 == dC {
		dG = dA
		dH = dB
		dI = dC
		goto bL
	}
	dD = 1
	dE = a4 - dD
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	dF = base.B2i32(a5 == 10)
	if a5 == 10 {
		a4 = dE
		bZ = bZ + dD
		dA = dF
		dB = a5
		goto bK
	}
	dG = dF
	dH = a5
	dI = dE + 1
bL:
	b3 = dI
	dU = dG
	dV = dH
	b4 = T
	a9 = I
	goto ad
P:
	m.StepsLeft = b - 1
	gA = Fn4549(m, X, J, w, B)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = c
		i = I
		j = X
		k = J
		l = a2
		n = aa
		o = T
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 2
		goto a
	}
	a6 = gA
	goto Q
R:
	dJ = base.B2i32(a6 != 10)
	if a6 != 10 {
		aj = c
		ak = I
		al = X
		am = J
		an = dJ
		ao = aa
		ap = T
		aq = B
		ar = C
		as = D
		at = E
		au = G
		av = H
		goto b
	}
	dK = dJ
	goto S
U:
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = gE + b0
	dM = base.B2i32(uint32(J) <= uint32(a7))
	if uint32(J) <= uint32(a7) {
		b2 = a7
		dP = dM
		goto aa
	}
	aN = a7
	b1 = dM
	goto V
W:
	m.StepsLeft = b - 1
	gG = Fn4549(m, aN, J, w, B)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = c
		i = I
		j = aN
		k = J
		l = b1
		n = aa
		o = T
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 3
		goto a
	}
	a8 = gG
	goto X
Y:
	dN = base.B2i32(a8 == 10)
	if a8 == 10 {
		b0 = aN
		dL = dN
		goto T
	}
	dO = dN
	goto Z
ab:
	dR = J
	dS = T
	dT = b2
	goto ac
ae:
	aO = I - b3
	aw = a9 - aO
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	ax = aO + b4
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	b5 = 0
	ba = base.B2i32(a9 == aO)
	if ba == b5 {
		goto bM
	}
	dX = b5
	dY = ba
bN:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bb = dX
	b7 = dY
	b8 = b5
bO:
	if bb != 0 {
		I = bb
		dv = b7
		dw = aO
		a2 = aw
		aa = ax
		T = b8
		goto K
	}
	dZ = bb
	d0 = b7
	d1 = aO
	d2 = aw
	d3 = ax
	d4 = b8
	goto af
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(H)))
	gO = base.I32_div_s(gN, int32(2))
	if ax <= gO {
		goto bP
	}
	if aw != 0 {
		goto bQ
	}
	dW = ba
bR:
	gP = *(*int32)(unsafe.Add(a, uint32(C)))
	dX = gP
	dY = dW
	goto bN
bP:
	bb = aw
	b7 = ba
	b8 = ax
	goto bO
bQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, b6, ax+b6, aw)
	dW = b6
	goto bR
ah:
	m.StepsLeft = b - 1
	gR = Fn6221(m, c, 262144)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		h = c
		i = b9
		j = ca
		k = ay
		l = az
		n = aA
		o = aB
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 4
		goto a
	}
	U = gR
	goto ai
aj:
	d5 = base.B2i32(U&-5 != 2)
	if d5 != 0 {
		cb = d5
		goto ak
	}
	d6 = base.B2i32(U != 2)
	if U != 2 {
		dr = d6
		ds = U
		bU = ay
		bV = az
		bW = aA
		bX = aB
		goto F
	}
	aj = c
	ak = d6
	al = U
	am = ay
	an = az
	ao = aA
	ap = aB
	aq = B
	ar = C
	as = D
	at = E
	au = G
	av = H
	goto b
al:
	gV = m.G1
	if gV == 2 {
		goto bS
	}
	cc = U
bT:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto bU
	}
	d7 = 0
bV:
	if base.B2i32(g2 == 0)|base.B2i32(d7 == 0) != 0 {
		goto bW
	}
bX:
	hb = m.G1
	if hb == 0 {
		goto bY
	}
bZ:
	hm = m.G1
	if hm == 1 {
		h = c
		i = cb
		j = U
		k = ay
		l = az
		n = aA
		o = aB
		p = B
		q = C
		r = D
		s = E
		t = G
		u = H
		v = 5
		goto a
	}
	goto am
bS:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cc = g1
	goto bT
b0:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = 0
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	d8 = 4
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + d8
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cc
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + d8
	goto bZ
bU:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	d7 = g9
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5174(m, cc, 6, 10)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	eb = c + 68
	hp = *(*int32)(unsafe.Add(a, uint32(eb)))
	cd = eb
	aP = hp
	goto aq
ar:
	ec = hq
	goto as
at:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 6) != 0 {
		goto b1
	}
	em = aP
b2:
	bn = em
	goto au
b1:
	ce = 0
	hs = m.G1
	if hs == 2 {
		goto b3
	}
	ee = ce
	ef = ce
b4:
	hz = m.G1
	if hz == 2 {
		goto b5
	}
	eg = ce
b6:
	hG = m.G1
	if hG == 0 {
		goto b7
	}
	bk = ef
b8:
	hI = m.G1
	if hI == 0 {
		goto b9
	}
	ch = ee
	bl = bk
ca:
	hL = m.G1
	ei = 0
	if base.B2i32(hL == ei)|base.B2i32(eg == ei) != 0 {
		goto cb
	}
	ci = ch
cc:
	hO = m.G1
	if hO == 0 {
		goto cd
	}
	ek = bl
ce:
	bm = ek
e:
	hR = m.G1
	if hR == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = cd
		j = aP
		k = bc
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = bj
		t = f
		u = g
		v = 6
		goto a
	}
	em = cj
	goto b2
b3:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(ed)))
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = hy
	ef = hx
	goto b4
cg:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bl
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ch
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	cj = 0
	goto f
b5:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eg = hF
	goto b6
b7:
	hH = *(*int32)(unsafe.Add(a, _consts[67]))
	bk = hH
	goto b8
b9:
	if bk != 0 {
		bm = bk
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, _consts[68]))
	if !(0 <= cf) {
		ch = cf
		bl = 0
		goto ca
	}
	eh = cf & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[69]))
	if eh < hJ {
		goto ch
	}
	cg = 0
ci:
	*(*int32)(unsafe.Add(a, _consts[67])) = cg
	cj = cg
	goto f
ch:
	hK = *(*int32)(unsafe.Add(a, uint32(eh<<4)+uint32(_consts[70])))
	cg = hK
	goto ci
cb:
	m.StepsLeft = b - 1
	hM = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto cg
	}
	ci = hM
	goto cc
cd:
	if ci < 0 {
		bm = bl
		goto e
	}
	ej = ci & 16777215
	hP = *(*int32)(unsafe.Add(a, _consts[69]))
	if hP <= ej {
		bm = 0
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[70])))
	ek = hQ
	goto ce
cf:
	cj = bm
	goto f
av:
	h3 = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = base.B2i32(h3 != 1)
	goto aw
ax:
	if bo != 0 {
		d = c
		eQ = bo
		ah = bn
		eR = bc
		N = bd
		Z = be
		O = bf
		P = bg
		Q = bh
		R = bi
		S = bj
		goto aV
	}
	V = c + 48
	K = c + 52
	L = c + 56
	W = c + 8
	goto ay
aA:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	co = h6
	goto aB
aC:
	F = co
	cp = ck
	cq = cl
	ep = cm
	eq = cn
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = base.B2i32(F == 0)
	if F == 0 {
		ab = aQ
		eG = F
		ac = er
		ad = cp
		ae = cq
		af = ep
		ag = eq
		goto aH
	}
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	h8 = *(*int32)(unsafe.Add(a, uint32(V)))
	aS = aR + h8
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if h9 != 10 {
		aj = aQ
		ak = F
		al = er
		am = cp
		an = V
		ao = cq
		ap = K
		aq = aS
		ar = L
		as = aR
		at = W
		au = f
		av = g
		goto b
	}
	es = 1024
	if uint32(es) <= uint32(F) {
		goto ck
	}
	et = F
cl:
	Y = 1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = base.B2i32(et == Y)
	if eu == 0 {
		goto cn
	}
	ew = eu
co:
	ex = 0
	ey = base.B2i32(F <= ex)
	if ey == ex {
		goto cp
	}
	eA = ew
	eB = ey
cq:
	ib = *(*int32)(unsafe.Add(a, _consts[71]))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ+24)))
	bp = ic
	bq = ib
	cs = Y
	ct = eA
	cu = eB
	cv = aS
	cw = aR
	goto aD
ck:
	et = es
	goto cl
cn:
	ev = Y + 1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aS))))
	if ia == 10 {
		Y = ev
		goto cm
	}
	ew = ev
	goto co
cp:
	if F < Y {
		goto cr
	}
	aT = Y
cs:
	ez = F - aT
	*(*int32)(unsafe.Add(a, uint32(L))) = ez
	cr = aT + aR
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if Y != 0 {
		F = ez
		cp = aT
		cq = cr
		ep = aS
		eq = aR
		goto cj
	}
	eA = aT
	eB = cr
	goto cq
cr:
	aT = F
	goto cs
aE:
	ie = m.G1
	if ie == 2 {
		goto ct
	}
	br = 16783297
	cy = bq
	cz = bp
cu:
	in = m.G1
	if in == 2 {
		goto cv
	}
	cA = 0
cw:
	iu = m.G1
	eC = 0
	if base.B2i32(iu == eC)|base.B2i32(cA == eC) != 0 {
		goto cx
	}
	cB = br
cy:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(cA == 1) != 0 {
		goto cz
	}
cA:
	iz = m.G1
	if iz == 0 {
		goto cB
	}
cC:
	iJ = m.G1
	if iJ == 1 {
		h = bp
		i = bq
		j = cs
		k = ct
		l = V
		n = cu
		o = K
		p = cv
		q = L
		r = cw
		s = W
		t = f
		u = g
		v = 7
		goto a
	}
	goto aF
ct:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(cx)))
	il = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	im = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	br = ik
	cy = il
	cz = im
	goto cu
h:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = eF
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = eE
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cz
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	goto cC
cv:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	cA = it
	goto cw
cx:
	m.StepsLeft = b - 1
	iv = Fn5113(m, br, cy, cz)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		eE = br
		eF = 0
		goto h
	}
	cB = iv
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5150(m, cB)
	a = m.M
	b = m.StepsLeft
	eD = 1
	iy = m.G1
	if iy == eD {
		eE = cB
		eF = eD
		goto h
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iM = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = base.B2i32(iM < 0)
	goto aJ
aK:
	eH = iN
	goto aL
aM:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 8) != 0 {
		goto cD
	}
	bs = aU
cE:
	iR = m.G1
	if iR == 0 {
		goto cF
	}
	bt = bs
	goto aN
cD:
	m.StepsLeft = b - 1
	iP = Fn6220(m, ab)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		h = ab
		i = aU
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 8
		goto a
	}
	bs = iP
	goto cE
cF:
	eI = base.B2i32(bs == 0)
	if bs == 0 {
		aQ = ab
		en = eI
		eo = ac
		ck = ad
		cl = ae
		cm = af
		cn = ag
		goto az
	}
	aj = ab
	ak = eI
	al = ac
	am = ad
	an = V
	ao = ae
	ap = K
	aq = af
	ar = L
	as = ag
	at = W
	au = f
	av = g
	goto b
aO:
	cD = 0
	iT = m.G1
	if iT == 2 {
		goto cG
	}
	eK = cD
	eL = cD
cH:
	i0 = m.G1
	if i0 == 2 {
		goto cI
	}
	eM = cD
cJ:
	i7 = m.G1
	if i7 == 0 {
		goto cK
	}
	cF = eK
	cG = eL
cL:
	i9 = m.G1
	eO = 0
	if base.B2i32(i9 == eO)|base.B2i32(eM == eO) != 0 {
		goto cM
	}
cN:
	jb = m.G1
	if jb == 0 {
		goto cO
	}
i:
	jl = m.G1
	if jl == 1 {
		h = ab
		i = bt
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 9
		goto a
	}
	goto aP
cG:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 8
	iX = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(eJ)))
	iZ = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = iZ
	eL = iY
	goto cH
cP:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = 0
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = cG
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = cF
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 8
	goto i
cI:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	eM = i6
	goto cJ
cK:
	i8 = m.G0
	cE = i8 - 16
	m.G0 = cE
	m.StepsLeft = b - 1
	eN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = eN
	cF = eN
	cG = cE
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn10083(m, cF)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		goto cP
	}
	goto cN
cO:
	m.G0 = cG + 16
	goto i
aQ:
	jn = *(*int32)(unsafe.Add(a, _consts[72]))
	bu = jn
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4979(m, bu, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		h = bu
		i = bt
		j = ac
		k = ad
		l = V
		n = ae
		o = K
		p = af
		q = L
		r = ag
		s = W
		t = f
		u = g
		v = 10
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	js = Fn6234(m, d, ah, w)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		h = d
		i = bv
		j = ah
		k = cH
		l = N
		n = Z
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 11
		goto a
	}
	x = js
	goto aY
aZ:
	if x <= 0 {
		aj = d
		ak = bv
		al = ah
		am = x
		an = N
		ao = Z
		ap = O
		aq = P
		ar = Q
		as = R
		at = S
		au = f
		av = g
		goto b
	}
	bw = x + w
	goto a0
a1:
	m.StepsLeft = b - 1
	jw = Fn4549(m, w, bw, 0, ah)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		h = d
		i = bw
		j = ah
		k = x
		l = N
		n = Z
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 12
		goto a
	}
	bx = jw
	goto a2
a3:
	eS = base.B2i32(bx == 10)
	if bx == 10 {
		bv = eS
		cH = x
		goto aW
	}
	eT = eS
	goto a4
a5:
	eU = *(*int32)(unsafe.Add(a, uint32(d+60)))
	jA = *(*int32)(unsafe.Add(a, uint32(d+56)))
	aC = base.B2i32(x <= eU-jA)
	aD = eU
	goto a6
a7:
	if aC != 0 {
		cP = aC
		cQ = aD
		bD = Z
		goto bd
	}
	if x^2147483647 < aD {
		cV = d
		cW = aC
		cX = aD
		cY = x
		cZ = N
		c0 = Z
		c1 = O
		c2 = P
		c3 = Q
		c4 = R
		c5 = S
		c6 = f
		c7 = g
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, _consts[73]))
	fe = *(*int64)(unsafe.Add(a, uint32(jC+192)))
	eV = d + 152
	k6 = *(*int64)(unsafe.Add(a, uint32(eV)))
	if fe != k6 {
		goto cQ
	}
cR:
	cJ = d + 132
	eW = cJ
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(eW)))
	if cJ != by {
		goto cT
	}
cU:
	if by != cJ {
		cV = d
		cW = aC
		cX = aD
		cY = x
		cZ = N
		c0 = Z
		c1 = O
		c2 = P
		c3 = Q
		c4 = R
		c5 = S
		c6 = f
		c7 = g
		goto g
	}
	eX = d + 60
	jE = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = x + jE
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	eZ = d + 48
	jF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bz = jF
	bA = eZ
	bB = eY
	goto a8
cQ:
	*(*int64)(unsafe.Add(a, uint32(eV))) = fe
	cI = d + 132
	*(*int32)(unsafe.Add(a, uint32(d+136))) = cI
	*(*int32)(unsafe.Add(a, uint32(cI))) = cI
	goto cR
cT:
	jD = *(*int32)(unsafe.Add(a, uint32(by+16)))
	if jD == 2 {
		eW = by
		goto cS
	}
	goto cU
a9:
	jH = m.G1
	if jH == 2 {
		goto cV
	}
	bC = bz
	cL = bB
	cM = 1
cW:
	jP = m.G1
	jQ = m.G1
	if jQ == 2 {
		goto cX
	}
	e0 = 0
cY:
	if base.B2i32(jP == 0)|base.B2i32(e0 == 0) != 0 {
		goto cZ
	}
	e2 = bC
c0:
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j9 = m.G1
	if j9 == 1 {
		h = d
		i = bz
		j = bA
		k = x
		l = N
		n = bB
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 13
		goto a
	}
	cO = e3
	goto ba
cV:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 12
	jL = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(cK)))
	jN = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	bC = jM
	cL = jN
	cM = jO
	goto cW
c2:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = e1
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bC
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cM
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 12
	e3 = 0
	goto j
cX:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	e0 = jW
	goto cY
cZ:
	e1 = 0
	m.StepsLeft = b - 1
	jX = Fn5738(m, bC, cL, cM, e1)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		goto c2
	}
	e2 = jX
	goto c0
c1:
	e3 = e2
	goto j
bb:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cO
	goto bc
be:
	cR = 0
	kc = m.G1
	if kc == 2 {
		goto c3
	}
	bF = w
	cS = x
	e4 = cR
	e5 = cR
c4:
	kl = m.G1
	if kl == 2 {
		goto c5
	}
	e6 = cR
c6:
	ks = m.G1
	if ks == 0 {
		goto c7
	}
	cT = e4
	cU = e5
c8:
	kv = m.G1
	e7 = 0
	if base.B2i32(kv == e7)|base.B2i32(e6 == e7) != 0 {
		goto c9
	}
	e8 = bF
da:
	ky = m.G1
	if ky == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kI = m.G1
	if kI == 1 {
		h = d
		i = cP
		j = cQ
		k = x
		l = N
		n = bD
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 14
		goto a
	}
	ai = e9
	goto bf
c3:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(bE)))
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = kh
	cS = ki
	e4 = kk
	e5 = kj
	goto c4
dc:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = cT
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	e9 = 0
	goto k
c5:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	e6 = kr
	goto c6
c7:
	kt = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	ku = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	cT = kt
	cU = ku
	goto c8
c9:
	m.StepsLeft = b - 1
	kw = Fn9412(m, cT, bF, cS, cU)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto dc
	}
	e8 = kw
	goto da
db:
	e9 = e8
	goto k
bg:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	fa = ai + 16
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if kK&32 != 0 {
		goto dd
	}
	fb = fa
de:
	kM = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	bH = kM
	bI = fb
	goto bh
dd:
	kL = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kL
	goto de
bi:
	m.StepsLeft = b - 1
	Fn6239(m, bI, bH, d)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		h = d
		i = bH
		j = ai
		k = bI
		l = N
		n = bD
		o = O
		p = P
		q = Q
		r = R
		s = S
		t = f
		u = g
		v = 15
		goto a
	}
	goto bj
bk:
	fc = w + 12
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fc
	kQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = kQ
	goto bl
bm:
	m.G0 = w + 16
	m.StepsLeft = b
	return
bn:
	kT = *(*int32)(unsafe.Add(a, _consts[72]))
	c8 = kT
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4979(m, c8, 16902226, 0)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		h = c8
		i = cW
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
		v = 16
		goto a
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, hd, he, hf, hg, hh, g, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, c, X, d, em, en, eo, a3, Y int32
	var a4, Z, ep, a5, aa, ab, ac, ad, ae, hz, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, b9, eq, aw, ca, e, E, hI, er, cb, hJ, a6, a7, hK int32
	var es, aE, hL, hM, hN, hO, hP, af, hQ, hR, hS, hT, hU, hV, hW, cc int32
	var aF, cd, et, eu, a8, a9, hX, hY, hZ, h0, h1, h2, h3, ba, h4, h5 int32
	var ev, bb, bc, h6, h7, bd, h8, ew, ex, h9, ia, aG, ib, ey, be, ic int32
	var ez, id, eA, ie, ag, ig, eB, ih, eC, ce, cf, ii, ij, ik, cg, il int32
	var ch, ci, cj, ck, cl, im, in, io, ip, iq, ir, ah, is, it, iu, eD int32
	var iv, eE, bf, eF, bg, A, iw, eG, bh, ai, ix, eH, eI, iy, bi, bj int32
	var iz, aH, iA, iB, iC, iD, iE, aj, iF, iG, iH, iI, iJ, iK, iL, cm int32
	var aI, cn, eJ, eK, bk, bl, iM, iN, iO, iP, iQ, iR, iS, bm, iT, iU int32
	var eL, bn, bo, iV, iW, bp, iX, eM, eN, iY, iZ, aJ, i0, eO, bq, i1 int32
	var eP, i2, eQ, i3, ak, i4, eR, i5, eS, co, cp, i6, i7, i8, cq, i9 int32
	var cr, cs, ct, cu, cv, ja, jb, jc, jd, je, jf, al, jg, jh, ji, eT int32
	var eU, jj, eV, eW, cw, B, jk, br, jl, eX, eY, eZ, e0, am, U, e1 int32
	var Q, R, cx, S, aK, aL, an, aM, jm, jn, bs, jo, cy, jp, jq, jr int32
	var js, jt, cz, ju, jv, jw, T, e2, cA, jx, jy, jz, jA, jB, jC, jD int32
	var cB, jE, jF, e3, e4, jG, cC, cD, jH, e5, cE, jI, jJ, ao, jK, cF int32
	var jL, jM, jN, jO, e6, jP, e7, e8, jQ, e9, fa, fb, jR, jS, jT, jU int32
	var jV, jW, cG, jX, jY, jZ, cH, j0, bt, j1, bu, j2, j3, j4, F, j5 int32
	var j6, bv, j7, j8, fc, j9, cI, cJ, ka, kb, aN, kc, ax, bw, bx, by int32
	var kd, ke, kf, aO, kg, kh, bz, cK, cL, fd, fe, ff, bA, fg, cM, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bB, aP, bC, bD, ap, ay, aq, ar, as int32
	var at, au, ki, cN, kj, kk, kl, km, kn, fp, ko, kp, fq, fr, kq, kr int32
	var ks, kt, ku, kv, kw, fs, kx, ky, cO, ft, cP, cQ, kz, fu, kA, kB int32
	var kC, kD, kE, kF, kG, kH, fv, kI, kJ, kK, kL, kM, cR, kN, fw, fx int32
	var fy, fz, az, fA, fB, kO, kP, kQ, kR, fC, fD, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, kS, fE, kT, kU, kV, kW, kX int32
	var fF, kY, kZ, c6, fG, k0, k1, k2, k3, k4, k5, k6, fH, k7, k8, bE int32
	var k9, c7, c8, la, fI, lb, lc, ld, le, lf, lg, lh, li, fJ, lj, lk int32
	var ll, lm, ln, c9, da, db, bF, dc, dd, de, df, dg, dh, di, dj, dk int32
	var lo, fK, lp, lq, lr, ls, lt, fL, lu, lv, dl, fM, lw, lx, ly, lz int32
	var lA, lB, lC, fN, lD, lE, bG, lF, dm, dn, lG, fO, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, fP, lP, lQ, lR, lS, lT, fQ, do, aQ, dp, dq, dr int32
	var bH, ds, dt, du, dv, dw, dx, lU, fR, fS, fT, fU, dy, dz, fV, fW int32
	var fX, dA, fY, fZ, f0, f1, f2, dB, lV, dC, f3, f4, f5, f6, f7, dD int32
	var f8, f9, ga, gb, dE, aA, bI, C, G, H, I, D, J, K, L, N int32
	var O, lW, lX, bJ, lY, lZ, gc, bK, l3, gd, l4, l5, dF, l6, dG, dH int32
	var l7, ge, gf, aB, bL, P, l8, gg, l9, dI, ma, mb, mc, md, me, gh int32
	var mf, mg, gi, dJ, mh, mi, mj, mk, ml, mm, mn, gj, mo, mp, dK, mq int32
	var gk, mr, ms, bM, mt, gl, mu, mv, dL, dM, mw, mx, my, mz, mA, mB int32
	var gm, mC, mD, mE, gn, mF, aR, mG, mH, mI, mJ, mK, mL, mM, gp, mN int32
	var mO, aS, dN, mP, mQ, mR, mS, mT, mU, mV, mW, gq, mX, mY, mZ, m0 int32
	var gr, m1, m2, m3, m4, m5, m6, gs, m7, m8, m9, na, nb, nc, gt, aT int32
	var nd, ne, bN, nf, ng, nh, ni, nj, dO, nk, nl, nm, V, aU, gu, nn int32
	var no, np, nq, nr, ns, nt, dP, nu, aC, nv, nw, gv, gw, gx, bO, bP int32
	var nx, dQ, gy, ny, gz, nz, nA, nB, gA, nC, gB, gC, bQ, bR, nD, gD int32
	var nE, nF, gE, gF, gG, nG, nH, nI, nJ, nK, nL, dR, nM, nN, nO, gH int32
	var nP, dS, nQ, bS, nR, gI, nS, bT, av, nT, aV, nU, nV, nW, nX, nY int32
	var aW, nZ, n0, n1, n2, W, aX, gJ, gK, n3, n4, n5, n6, n7, n8, n9 int32
	var dT, oa, ob, dU, gL, dV, aD, dW, oc, od, gM, gN, gO, bU, bV, oe int32
	var dX, gP, of, gQ, og, oh, oi, gR, oj, gS, gT, bW, bX, ok, gU, ol int32
	var om, gV, gW, gX, on, oo, op, oq, or, os, aY, ot, ou, ov, gY, ow int32
	var bY, ox, oy, aZ, a0, oz, oA, oB, dY, oC, dZ, bZ, b0, b1, oD, b2 int32
	var oE, oF, oG, gZ, d0, d1, d2, b3, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, oH, oI, ed, oJ, ee, g0, oK, g1, oL, ef, oM, eg, eh, g2 int32
	var g3, a1, oN, g4, b4, b5, oO, oP, b6, oQ, oR, oS, oT, oU, oV, g5 int32
	var oW, oX, ei, ej, oY, oZ, o0, o1, o2, o3, o4, o5, g6, o6, o7, o8 int32
	var o9, pa, pb, pc, g7, pd, pe, pf, pg, g8, ph, g9, pi, pj, ek, pk int32
	var el, ha, pl, hb, pm, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, pn, po, pp, pq, pr, ps, y, pt, pu, pv int32
	var pw, px, a2, py, b7, pz, b8, hc int64
	_ = mX
	z = 0
	hd = m.G1
	if hd == 2 {
		goto C
	}
	c = l0
	X = l1
	d = l2
	em = z
	en = z
	eo = z
	a3 = z
	Y = z
	a4 = z
	Z = z
	ep = z
	a5 = z
	aa = z
	ab = z
	ac = z
	ad = z
	ae = z
D:
	hz = m.G1
	if hz == 2 {
		goto E
	}
	f = z
F:
	hG = m.G1
	if hG == 0 {
		goto G
	}
	aw = em
	ca = en
	e = eo
	E = ep
H:
	hI = m.G1
	if hI == 0 {
		goto I
	}
	a6 = ca
	a7 = a4
J:
	hK = m.G1
	es = 0
	if base.B2i32(hK == es)|base.B2i32(f == es) != 0 {
		goto K
	}
	eE = a5
L:
	bf = aw
	eF = a6
	bg = a7
	A = eE
M:
	iw = m.G1
	if iw == 0 {
		goto N
	}
	bh = eF
	ai = a3
O:
	ix = m.G1
	if ix == 0 {
		goto P
	}
	bi = bf
	bj = bh
Q:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	eV = bg
S:
	eW = bi
	cw = bj
	B = eV
T:
	jk = m.G1
	if jk != 0 {
		goto U
	}
	br = base.B2i32(c <= 0)
V:
	jl = m.G1
	if jl == 0 {
		goto W
	}
	eX = cw
	eY = ai
	eZ = Z
	e0 = ac
	am = ae
X:
	U = X
	e1 = br
	Q = eX
	R = eY
	cx = Y
	S = eZ
	aK = aa
	aL = ab
	an = e0
	aM = ad
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = m.G1
	if jm == 0 {
		goto Z
	}
	bs = e1
aa:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	bt = bs
ac:
	j1 = m.G1
	if j1 == 0 {
		goto ad
	}
	bu = cx
ae:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	F = bt
ag:
	j5 = m.G1
	if j5 == 0 {
		goto ah
	}
	bv = bu
ai:
	j7 = m.G1
	if j7 == 0 {
		goto aj
	}
	cJ = bv
ak:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	aN = cJ
b:
	kc = m.G1
	if kc == 0 {
		goto an
	}
	ax = aN
	bw = aK
	bx = aL
	by = aM
ao:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 5) != 0 {
		goto ap
	}
	aO = bw
aq:
	kg = m.G1
	if kg == 0 {
		goto ar
	}
	fh = U
	fi = F
	fj = Q
	fk = R
	fl = S
	fm = bx
	fn = an
	fo = by
as:
	bB = fh
	aP = fi
	bC = fj
	bD = fk
	ap = ax
	ay = fl
	aq = aO
	ar = fm
	as = fn
	at = fo
	au = am
at:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 6) != 0 {
		goto au
	}
av:
	kM = m.G1
	if kM == 0 {
		goto aw
	}
	cT = bB
	cU = aP
	cV = bC
	cW = bD
	cX = ap
	cY = B
	cZ = ay
	c0 = A
	c1 = aq
	c2 = ar
	c3 = as
	c4 = at
	c5 = au
ax:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
az:
	ln = m.G1
	if ln == 0 {
		goto aA
	}
	c9 = cT
	da = cU
	db = cV
	bF = cW
	dc = cX
	dd = cY
	de = cZ
	df = c0
	dg = c1
	dh = c2
	di = c3
	dj = c4
	dk = c5
aB:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(f == 8) != 0 {
		goto aC
	}
aD:
	lT = m.G1
	if lT == 0 {
		goto aE
	}
	fQ = c9
	do = da
	aQ = db
	dp = bF
	dq = dc
	dr = dd
	bH = de
	ds = df
	dt = dg
	du = dh
	dv = di
	dw = dj
	dx = dk
aF:
	lU = m.G1
	if lU != 0 {
		goto aG
	}
	fR = base.B2i32(aQ == 0)
	if aQ == 0 {
		dE = fR
		aA = do
		bI = aQ
		C = dp
		G = dq
		H = dr
		I = bH
		D = ds
		J = dt
		K = du
		L = dv
		N = dw
		O = dx
		goto i
	}
	fS = fR
	fT = bH + 1
aH:
	fU = fS
	dy = aQ
	dz = dp
	fV = dq
	fW = dr
	fX = bH
	dA = ds
	fY = dt
	fZ = du
	f0 = dv
	f1 = dw
	f2 = dx
	dB = fT
aI:
	lV = m.G1
	if lV == 0 {
		goto aJ
	}
	f8 = fU
	f9 = dB
	ga = dy
	gb = dz
aK:
	dE = f8
	aA = f9
	bI = ga
	C = gb
	G = fV
	H = fW
	I = fX
	D = dA
	J = fY
	K = fZ
	L = f0
	N = f1
	O = f2
i:
	lW = m.G1
	if lW == 0 {
		goto aL
	}
	bJ = dE
aM:
	lY = m.G1
	if lY == 0 {
		goto aN
	}
	bK = bJ
aO:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
	dF = aA
aQ:
	l6 = m.G1
	if l6 == 0 {
		goto aR
	}
aS:
	dG = bK
	dH = dF
j:
	l7 = m.G1
	if l7 == 0 {
		goto aT
	}
	aB = dG
	bL = dH
	P = bI
aU:
	l8 = m.G1
	if aB != 0 {
		goto aV
	}
	gg = 1
aW:
	if gg != 0 {
		goto aX
	}
	aT = bL
aY:
	nd = m.G1
	if nd == 0 {
		goto aZ
	}
a0:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(f == 12) != 0 {
		goto a1
	}
	dS = aB
a2:
	nQ = m.G1
	if nQ != 0 {
		goto a3
	}
	bS = base.B2i32(dS == 0)
a4:
	nR = m.G1
	if nR == 0 {
		goto a5
	}
	bT = bS
	av = aT
a6:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(f == 13) != 0 {
		goto a7
	}
	bY = bT
a8:
	ox = m.G1
	if ox == 0 {
		goto a9
	}
	aZ = bY
	a0 = d
ba:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
	dY = P
bc:
	oC = m.G1
	if oC == 0 {
		d0 = aZ
		d1 = a0
		d2 = av
		b3 = dY
		d3 = C
		d4 = G
		d5 = H
		d6 = I
		d7 = D
		d8 = J
		d9 = K
		ea = L
		eb = N
		ec = O
		goto k
	}
	dZ = aZ
	bZ = a0
	b0 = av
	b1 = dY
l:
	oD = m.G1
	if oD != 0 {
		goto bd
	}
	b2 = e + 288
be:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
	gZ = b1
bg:
	d0 = b2
	d1 = bZ
	d2 = b0
	b3 = gZ
	d3 = C
	d4 = G
	d5 = H
	d6 = I
	d7 = D
	d8 = J
	d9 = K
	ea = L
	eb = N
	ec = O
k:
	oH = m.G1
	if oH == 0 {
		goto bh
	}
	ef = d0
bi:
	oM = m.G1
	if oM == 0 {
		goto bj
	}
	eg = d3
bk:
	eh = c
	g2 = ef
	g3 = d2
	a1 = d5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = m.G1
	if oN == 0 {
		goto bm
	}
	b4 = g2
	b5 = g3
bn:
	oO = m.G1
	if oO == 0 {
		goto bo
	}
	b6 = b4
bp:
	oQ = m.G1
	if base.B2i32(oQ == 0)|base.B2i32(f == 16) != 0 {
		goto bq
	}
br:
	g8 = b6
bs:
	ph = m.G1
	if ph == 0 {
		goto bt
	}
m:
	pi = m.G1
	if pi == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 68
	hh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(g)+28))
	hp = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(g)+36))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+40))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+48))
	hu = *(*int32)(unsafe.Add(a, uint32(g)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(g)+56))
	hw = *(*int32)(unsafe.Add(a, uint32(g)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(g)+64))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = hi
	X = hy
	d = hj
	em = hk
	en = hl
	eo = hm
	a3 = hn
	Y = ho
	a4 = hp
	Z = hq
	ep = hr
	a5 = hs
	aa = ht
	ab = hu
	ac = hv
	ad = hw
	ae = hx
	goto D
a:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = x
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = w
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 68
	m.StepsLeft = b
	return 0
E:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	f = hF
	goto F
G:
	hH = m.G0
	b9 = hH - 304
	m.G0 = b9
	eq = c + 1
	aw = b9
	ca = base.B2i32(127 < uint32(eq))
	e = b9
	E = eq
	goto H
I:
	if ca == 0 {
		goto bv
	}
	hJ = base.B2i32(536870912 <= uint32(E))
	if 536870912 <= uint32(E) {
		cT = X
		cU = aw
		cV = hJ
		cW = a3
		cX = Y
		cY = a4
		cZ = Z
		c0 = a5
		c1 = aa
		c2 = ab
		c3 = ac
		c4 = ad
		c5 = ae
		goto ax
	}
	a6 = e + 276
	a7 = E << 3
	goto J
bv:
	*(*int32)(unsafe.Add(a, uint32(aw)+276)) = 0
	er = (E<<3 + 15) & -16
	cb = aw - er
	m.G0 = cb
	bf = cb
	eF = er
	bg = a4
	A = cb
	goto M
K:
	aE = 0
	hL = m.G1
	if hL == 2 {
		goto bw
	}
	cc = a6
	aF = a7
	cd = 1
	et = aE
	eu = aE
	a8 = aE
	a9 = aE
bx:
	hX = m.G1
	if hX == 2 {
		goto by
	}
	ba = aE
bz:
	h4 = m.G1
	if h4 == 0 {
		goto bA
	}
	bb = et
	bc = eu
bB:
	h6 = m.G1
	if h6 == 0 {
		goto bC
	}
	bd = cc
bD:
	h8 = m.G1
	ew = 0
	if base.B2i32(h8 == ew)|base.B2i32(ba == ew) != 0 {
		goto bE
	}
bF:
	ia = m.G1
	if ia == 0 {
		goto bG
	}
	aG = bd
bH:
	ib = m.G1
	if ib == 0 {
		goto bI
	}
	be = bb
bJ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ba == 1) != 0 {
		goto bK
	}
	ag = be
bL:
	ig = m.G1
	if ig == 0 {
		goto bM
	}
	ce = a8
	cf = a9
bN:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(ba == 2) != 0 {
		goto bO
	}
	cg = aG
bP:
	il = m.G1
	if il == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iv = m.G1
	if iv == 1 {
		h = c
		i = X
		j = d
		k = aw
		l = a6
		n = a3
		o = Y
		p = a7
		q = Z
		r = a5
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = 0
		goto a
	}
	eE = eD
	goto L
bw:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 28
	hP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(af)))
	hR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(af)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(af)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cc = hQ
	aF = hW
	cd = hR
	et = hS
	eu = hT
	a8 = hU
	a9 = hV
	goto bx
c:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = cl
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = ck
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 28
	eD = 0
	goto n
by:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	ba = h3
	goto bz
bA:
	h5 = m.G0
	ev = h5 - 16
	m.G0 = ev
	bb = base.B2i32(0 <= aF)
	bc = ev
	goto bB
bC:
	if bb != 0 {
		aG = cc
		goto bH
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[21]))
	bd = h7
	goto bD
bE:
	ex = 0
	m.StepsLeft = b - 1
	Fn4979(m, bd, 16967615, ex)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		ch = bd
		ci = bb
		cj = a8
		ck = a9
		cl = ex
		goto c
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	ey = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ey
	be = ey
	goto bJ
bK:
	ez = 0
	m.StepsLeft = b - 1
	id = Fn5538(m, be, ez, 32794, 1610612736, ez, 16)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ie = m.G1
	if ie == eA {
		ch = aG
		ci = be
		cj = a8
		ck = a9
		cl = eA
		goto c
	}
	ag = id
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5548(m, ag)
	a = m.M
	b = m.StepsLeft
	eB = ag + 12
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(ih)
	eC = ag + 4
	*(*int64)(unsafe.Add(a, uint32(eC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG))) = ag
	ce = eB
	cf = eC
	goto bN
bO:
	m.StepsLeft = b - 1
	ij = Fn5715(m, aF)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		ch = aG
		ci = ag
		cj = ce
		ck = cf
		cl = 2
		goto c
	}
	cg = ij
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cd)
	m.G0 = bc + 16
	eD = cg
	goto n
N:
	eG = c << 1
	bh = base.B2i32(255 < uint32(eG))
	ai = eG
	goto O
P:
	if bh == 0 {
		goto bR
	}
	iy = base.B2i32(1073741824 <= uint32(ai))
	if 1073741824 <= uint32(ai) {
		c9 = X
		da = iy
		db = bh
		bF = ai
		dc = Y
		dd = bg
		de = Z
		df = A
		dg = aa
		dh = ab
		di = ac
		dj = ad
		dk = ae
		goto aB
	}
	bi = e + 272
	bj = c << 3
	goto Q
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = 0
	eH = (c<<3 + 15) & -16
	eI = bf - eH
	m.G0 = eI
	eW = bf
	cw = eH
	B = eI
	goto T
R:
	aH = 0
	iA = m.G1
	if iA == 2 {
		goto bS
	}
	cm = bi
	aI = bj
	cn = 1
	eJ = aH
	eK = aH
	bk = aH
	bl = aH
bT:
	iM = m.G1
	if iM == 2 {
		goto bU
	}
	bm = aH
bV:
	iT = m.G1
	if iT == 0 {
		goto bW
	}
	bn = eJ
	bo = eK
bX:
	iV = m.G1
	if iV == 0 {
		goto bY
	}
	bp = cm
bZ:
	iX = m.G1
	eM = 0
	if base.B2i32(iX == eM)|base.B2i32(bm == eM) != 0 {
		goto b0
	}
b1:
	iZ = m.G1
	if iZ == 0 {
		goto b2
	}
	aJ = bp
b3:
	i0 = m.G1
	if i0 == 0 {
		goto b4
	}
	bq = bn
b5:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(bm == 1) != 0 {
		goto b6
	}
	ak = bq
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
	co = bk
	cp = bl
b9:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bm == 2) != 0 {
		goto ca
	}
	cq = aJ
cb:
	i9 = m.G1
	if i9 == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eU = 1
	jj = m.G1
	if jj == eU {
		h = c
		i = X
		j = d
		k = bi
		l = bj
		n = ai
		o = Y
		p = bg
		q = Z
		r = A
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		x = eU
		goto a
	}
	eV = eT
	goto S
bS:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 28
	iE = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	iG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cm = iF
	aI = iL
	cn = iG
	eJ = iH
	eK = iI
	bk = iJ
	bl = iK
	goto bT
d:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = cv
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = cu
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 28
	eT = 0
	goto o
bU:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	bm = iS
	goto bV
bW:
	iU = m.G0
	eL = iU - 16
	m.G0 = eL
	bn = base.B2i32(0 <= aI)
	bo = eL
	goto bX
bY:
	if bn != 0 {
		aJ = cm
		goto b3
	}
	iW = *(*int32)(unsafe.Add(a, _consts[21]))
	bp = iW
	goto bZ
b0:
	eN = 0
	m.StepsLeft = b - 1
	Fn4979(m, bp, 16967615, eN)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		cr = bp
		cs = bn
		ct = bk
		cu = bl
		cv = eN
		goto d
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	eO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = eO
	bq = eO
	goto b5
b6:
	eP = 0
	m.StepsLeft = b - 1
	i2 = Fn5538(m, bq, eP, 32794, 1610612736, eP, 16)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	i3 = m.G1
	if i3 == eQ {
		cr = aJ
		cs = bq
		ct = bk
		cu = bl
		cv = eQ
		goto d
	}
	ak = i2
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5548(m, ak)
	a = m.M
	b = m.StepsLeft
	eR = ak + 12
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(i5)
	eS = ak + 4
	*(*int64)(unsafe.Add(a, uint32(eS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	co = eR
	cp = eS
	goto b9
ca:
	m.StepsLeft = b - 1
	i7 = Fn5715(m, aI)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cr = aJ
		cs = ak
		ct = co
		cu = cp
		cv = 2
		goto d
	}
	cq = i7
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(cn)
	m.G0 = bo + 16
	eT = cq
	goto o
U:
	br = eW
	goto V
W:
	if br != 0 {
		bB = X
		aP = br
		bC = cw
		bD = ai
		ap = Y
		ay = Z
		aq = aa
		ar = ab
		as = ac
		at = ad
		au = ae
		goto at
	}
	eX = B
	eY = A + 12
	eZ = 0
	e0 = c
	am = c << 2
	goto X
Z:
	jn = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = jn
	goto aa
ab:
	cy = 0
	jp = m.G1
	if jp == 2 {
		goto cd
	}
	T = bs
	e2 = cy
	cA = cy
ce:
	jx = m.G1
	if jx == 2 {
		goto cf
	}
	cB = cy
cg:
	jE = m.G1
	if jE == 0 {
		goto ch
	}
	cD = e2
ci:
	jH = m.G1
	e5 = 0
	if base.B2i32(jH == e5)|base.B2i32(cB == e5) != 0 {
		goto cj
	}
	ao = cD
ck:
	jK = m.G1
	if jK != 0 {
		goto cl
	}
	cF = base.B2i32(ao == 0)
cm:
	jL = m.G1
	if jL == 0 {
		goto cn
	}
co:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(cB == 1) != 0 {
		goto cp
	}
	e7 = ao
cq:
	e8 = e7
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j0 = m.G1
	if j0 == 1 {
		h = c
		i = U
		j = d
		k = bs
		l = Q
		n = R
		o = cx
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 2
		goto a
	}
	bt = cH
	goto ac
cd:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 12
	jt = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(cz)))
	jv = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	T = ju
	e2 = jw
	cA = jv
	goto ce
p:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = fb
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = fa
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 12
	cH = 0
	goto e
cf:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	cB = jD
	goto cg
ch:
	jF = base.B2i32(T == 0)
	if T == 0 {
		cC = jF
		goto f
	}
	e3 = T & 3
	if e3 != 0 {
		cC = e3
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	jG = base.B2i32(e4&31 != 5)
	if e4&31 != 5 {
		cC = jG
		goto f
	}
	cH = T
	goto e
f:
	cD = cC
	goto ci
cj:
	cE = 0
	m.StepsLeft = b - 1
	jI = Fn10772(m, T, 3473, cE, cE)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		e9 = cD
		fa = cA
		fb = cE
		goto p
	}
	ao = jI
	goto ck
cl:
	cF = cA
	goto cm
cn:
	if cF != 0 {
		goto q
	}
	if ao&3 != 0 {
		goto q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if jM&31 == 5 {
		e8 = ao
		goto cr
	}
q:
	goto co
cp:
	m.StepsLeft = b - 1
	jO = Fn7534(m, T)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jP = m.G1
	if jP == e6 {
		e9 = ao
		fa = cF
		fb = e6
		goto p
	}
	e7 = jO
	goto cq
cs:
	cH = e8
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = 0
	bu = e + 284
	goto ae
af:
	m.StepsLeft = b - 1
	j3 = Fn6500(m, bt, d, bu)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		h = c
		i = U
		j = d
		k = bt
		l = Q
		n = R
		o = bu
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 3
		goto a
	}
	F = j3
	goto ag
ah:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+284))
	bv = base.B2i32(j6 == 0)
	goto ai
aj:
	if bv != 0 {
		aN = bv
		goto b
	}
	j8 = base.B2i32(F == 0)
	if F == 0 {
		aN = j8
		goto b
	}
	fc = F & 3
	if fc != 0 {
		aN = fc
		goto b
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	cI = j9 & 8
	if cI != 0 {
		aN = cI
		goto b
	}
	cJ = cI
	goto ak
al:
	m.StepsLeft = b - 1
	Fn10498(m, F)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		h = c
		i = U
		j = d
		k = F
		l = Q
		n = R
		o = cJ
		p = B
		q = S
		r = A
		s = aK
		t = aL
		u = an
		v = aM
		w = am
		x = 4
		goto a
	}
	goto am
an:
	ax = e + S
	bw = 256 - S
	bx = e + 280
	by = e + 268
	goto ao
ap:
	m.StepsLeft = b - 1
	ke = Fn9472(m, F, ax, bw, bx, by)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = c
		i = U
		j = d
		k = F
		l = Q
		n = R
		o = ax
		p = B
		q = S
		r = A
		s = bw
		t = bx
		u = an
		v = by
		w = am
		x = 5
		goto a
	}
	aO = ke
	goto aq
ar:
	kh = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(Q))) = kh
	bz = *(*int32)(unsafe.Add(a, uint32(e)+280))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(R-cK))) = aO
	cL = Q + am
	*(*int32)(unsafe.Add(a, uint32(cL))) = F
	*(*int32)(unsafe.Add(a, uint32(R))) = bz
	fd = U + cK
	fe = Q + cK
	ff = R + 8
	if ax == aO {
		goto ct
	}
	bA = 0
cu:
	fg = S + bA
	cM = an - 1
	if cM != 0 {
		U = fd
		e1 = bA
		Q = fe
		R = ff
		cx = ax
		S = fg
		aK = aO
		aL = bz
		an = cM
		aM = cL
		goto Y
	}
	fh = fd
	fi = bA
	fj = fe
	fk = ff
	fl = fg
	fm = bz
	fn = cM
	fo = cL
	goto as
ct:
	bA = bz
	goto cu
au:
	cN = 0
	kj = m.G1
	if kj == 2 {
		goto cv
	}
	fq = cN
	fr = cN
cw:
	kq = m.G1
	if kq == 2 {
		goto cx
	}
	fs = cN
cy:
	kx = m.G1
	if kx == 0 {
		goto cz
	}
	cP = fq
	cQ = fr
cA:
	kz = m.G1
	fu = 0
	if base.B2i32(kz == fu)|base.B2i32(fs == fu) != 0 {
		goto cB
	}
cC:
	kB = m.G1
	if kB == 0 {
		goto cD
	}
r:
	kL = m.G1
	if kL == 1 {
		h = c
		i = bB
		j = d
		k = aP
		l = bC
		n = bD
		o = ap
		p = B
		q = ay
		r = A
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = 6
		goto a
	}
	goto av
cv:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 8
	kn = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(kn)))
	ko = *(*int32)(unsafe.Add(a, uint32(fp)))
	kp = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	fq = kp
	fr = ko
	goto cw
cE:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cQ
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = cP
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	goto r
cx:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	fs = kw
	goto cy
cz:
	ky = m.G0
	cO = ky - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	ft = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = ft
	cP = ft
	cQ = cO
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn10083(m, cP)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto cE
	}
	goto cC
cD:
	m.G0 = cQ + 16
	goto r
aw:
	if E == 0 {
		goto cF
	}
	cR = 0
	kN = base.B2i32(E < 2)
	if E < 2 {
		dE = kN
		aA = aP
		bI = bC
		C = cR
		G = ap
		H = B
		I = ay
		D = A
		J = aq
		K = ar
		L = as
		N = at
		O = au
		goto i
	}
	fw = 3
	fx = c & fw
	fy = base.B2i32(uint32(fw) <= uint32(c-1))
	if fy == 0 {
		goto cG
	}
	fz = c & 2147483644
	az = A + 36
	fA = cR
	fB = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = *(*int32)(unsafe.Add(a, uint32(az)))
	kP = *(*int32)(unsafe.Add(a, uint32(az-8)))
	kQ = *(*int32)(unsafe.Add(a, uint32(az-16)))
	kR = *(*int32)(unsafe.Add(a, uint32(az-24)))
	fC = kO + (kP + (kQ + (kR + fA)))
	fD = az + 32
	cS = fB + 4
	if cS != fz {
		az = fD
		fA = fC
		fB = cS
		goto cH
	}
	fQ = fz
	do = fD
	aQ = fx
	dp = fC
	dq = ap
	dr = B
	bH = cS
	ds = A
	dt = aq
	du = ar
	dv = as
	dw = at
	dx = au
	goto aF
cF:
	d0 = bB
	d1 = d
	d2 = aP
	b3 = 0
	d3 = bD
	d4 = ap
	d5 = B
	d6 = ay
	d7 = A
	d8 = aq
	d9 = ar
	ea = as
	eb = at
	ec = au
	goto k
cG:
	fU = fy
	dy = fx
	dz = cR
	fV = ap
	fW = B
	fX = ay
	dA = A
	fY = aq
	fZ = ar
	f0 = as
	f1 = at
	f2 = au
	dB = 1
	goto aI
ay:
	fE = 0
	kT = m.G1
	if kT == 2 {
		goto cI
	}
	c6 = E
	fG = fE
cJ:
	k0 = m.G1
	if k0 == 2 {
		goto cK
	}
	fH = fE
cL:
	k7 = m.G1
	if k7 == 0 {
		goto cM
	}
	c7 = c6
	c8 = fG
cN:
	la = m.G1
	fI = 0
	if base.B2i32(la == fI)|base.B2i32(fH == fI) != 0 {
		goto cO
	}
cP:
	lc = m.G1
	if lc == 0 {
		goto cQ
	}
cR:
	lm = m.G1
	if lm == 1 {
		h = c
		i = cT
		j = d
		k = cU
		l = cV
		n = cW
		o = cX
		p = cY
		q = cZ
		r = c0
		s = c1
		t = c2
		u = c3
		v = c4
		w = c5
		x = 7
		goto a
	}
	goto az
cI:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 8
	kX = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(fF)))
	kZ = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	c6 = kY
	fG = kZ
	goto cJ
cS:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = c7
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = c8
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	goto cR
cK:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	fH = k6
	goto cL
cM:
	k8 = m.G0
	bE = k8 - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = c6
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 8
	k9 = *(*int32)(unsafe.Add(a, _consts[21]))
	c7 = k9
	c8 = bE
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn4979(m, c7, 16960803, c8)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto cS
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fK = 0
	lp = m.G1
	if lp == 2 {
		goto cT
	}
	dl = bF
	fM = fK
cU:
	lw = m.G1
	if lw == 2 {
		goto cV
	}
	fN = fK
cW:
	lD = m.G1
	if lD == 0 {
		goto cX
	}
	dm = dl
	dn = fM
cY:
	lG = m.G1
	fO = 0
	if base.B2i32(lG == fO)|base.B2i32(fN == fO) != 0 {
		goto cZ
	}
c0:
	lI = m.G1
	if lI == 0 {
		goto c1
	}
c2:
	lS = m.G1
	if lS == 1 {
		h = c
		i = c9
		j = d
		k = da
		l = db
		n = bF
		o = dc
		p = dd
		q = de
		r = df
		s = dg
		t = dh
		u = di
		v = dj
		w = dk
		x = 8
		goto a
	}
	goto aD
cT:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 8
	lt = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(fL)))
	lv = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	dl = lu
	fM = lv
	goto cU
c3:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = 0
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 4
	lO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = dm
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = dn
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 8
	goto c2
cV:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fN = lC
	goto cW
cX:
	lE = m.G0
	bG = lE - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG))) = dl
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 4
	lF = *(*int32)(unsafe.Add(a, _consts[21]))
	dm = lF
	dn = bG
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn4979(m, dm, 16960803, dn)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto c3
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	fS = fQ
	fT = do
	goto aH
aJ:
	dC = dA + dB<<3 + 4
	f3 = dy
	f4 = dz
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	f6 = f4 + f5
	f7 = dC + 8
	dD = f3 - 1
	if dD != 0 {
		dC = f7
		f3 = dD
		f4 = f6
		goto c4
	}
	f8 = f5
	f9 = f7
	ga = dD
	gb = f6
	goto aK
aL:
	lX = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bJ = lX
	goto aM
aN:
	if bJ != 0 {
		dG = bJ
		dH = aA
		goto j
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	gc = lZ & 8
	if gc != 0 {
		dG = gc
		dH = aA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(d+36))) = 0
	bK = d + 32
	goto aO
aP:
	gd = 1
	m.StepsLeft = b - 1
	l4 = Fn5639(m, 8192, gd)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == gd {
		h = c
		i = bK
		j = d
		k = aA
		l = bI
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 9
		goto a
	}
	dF = l4
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dF
	goto aS
aT:
	ge = d + 124
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	aB = base.B2i32(gf != 2)
	bL = gf
	P = ge
	goto aU
aV:
	gg = l8
	goto aW
aX:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(f == 10) != 0 {
		goto c5
	}
	aR = bL
c6:
	mG = m.G1
	if mG == 0 {
		goto c7
	}
c8:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(f == 11) != 0 {
		goto c9
	}
da:
	nb = m.G1
	if nb != 0 {
		goto db
	}
	nc = *(*int32)(unsafe.Add(a, uint32(P)))
	gt = nc
dc:
	aT = gt
	goto aY
c5:
	dI = 0
	ma = m.G1
	if ma == 2 {
		goto dd
	}
	gi = dI
	dJ = dI
de:
	mh = m.G1
	if mh == 2 {
		goto df
	}
	gj = dI
dg:
	mo = m.G1
	if mo == 0 {
		goto dh
	}
	dK = gi
di:
	mq = m.G1
	gk = 0
	if base.B2i32(mq == gk)|base.B2i32(gj == gk) != 0 {
		goto dj
	}
	bM = dJ
dk:
	mt = m.G1
	if mt == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mF = m.G1
	if mF == 1 {
		h = c
		i = aB
		j = d
		k = bL
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 10
		goto a
	}
	aR = gn
	goto c6
dd:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 8
	me = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(gh)))
	mg = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = mf
	dJ = mg
	goto de
dm:
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = 0
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 4
	mB = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dK
	*(*int32)(unsafe.Add(a, uint32(gm)+4)) = dJ
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 8
	gn = 0
	goto s
df:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	gj = mn
	goto dg
dh:
	mp = *(*int32)(unsafe.Add(a, _consts[75]))
	dK = mp
	goto di
dj:
	m.StepsLeft = b - 1
	mr = Fn5552(m, dK, 24, 19476224)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto dm
	}
	bM = mr
	goto dk
dl:
	gl = bM + 20
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if mu&1 == 0 {
		goto dn
	}
	dL = gl
do:
	dM = dL + 16
	*(*int32)(unsafe.Add(a, uint32(dL+20))) = dM
	*(*int32)(unsafe.Add(a, uint32(dM))) = dM
	gn = bM
	goto s
dn:
	mv = *(*int32)(unsafe.Add(a, uint32(gl)))
	dL = mv
	goto do
c7:
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	goto c8
c9:
	mI = m.G1
	if mI == 2 {
		goto dp
	}
	aS = aR
	dN = 1
dq:
	mP = m.G1
	mQ = m.G1
	if mQ == 2 {
		goto dr
	}
	gq = 0
ds:
	if base.B2i32(mP == 0)|base.B2i32(gq == 0) != 0 {
		goto dt
	}
du:
	mZ = m.G1
	if mZ == 0 {
		goto dv
	}
t:
	na = m.G1
	if na == 1 {
		h = c
		i = aB
		j = d
		k = aR
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 11
		goto a
	}
	goto da
dp:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 8
	mM = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(gp)))
	mO = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	aS = mN
	dN = mO
	goto dq
dw:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aS
	*(*int32)(unsafe.Add(a, uint32(gs)+4)) = dN
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 8
	goto t
dr:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gq = mW
	goto ds
dt:
	m.StepsLeft = b - 1
	mX = Fn5024(m, aS, 19476224)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		goto dw
	}
	goto du
dv:
	m0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dN != 0 {
		goto dx
	}
	gr = 0
dy:
	*(*int32)(unsafe.Add(a, uint32(aS))) = m0&-8193 | gr
	goto t
dx:
	gr = 8192
	goto dy
db:
	gt = aR
	goto dc
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = d
	goto a0
a1:
	bN = 0
	nf = m.G1
	if nf == 2 {
		goto dz
	}
	V = aT
	aU = bN
	gu = bN
dA:
	nn = m.G1
	if nn == 2 {
		goto dB
	}
	dP = bN
dC:
	nu = m.G1
	if nu != 0 {
		goto dD
	}
	aC = base.B2i32(V == 0)
dE:
	nv = m.G1
	if nv == 0 {
		goto dF
	}
	gx = bN
	bO = aU
	bP = aC
dG:
	nx = m.G1
	if nx == 0 {
		goto dH
	}
dI:
	ny = m.G1
	gz = 0
	if base.B2i32(ny == gz)|base.B2i32(dP == gz) != 0 {
		goto dJ
	}
dK:
	nA = m.G1
	if nA == 0 {
		goto dL
	}
dM:
	nB = m.G1
	if nB == 0 {
		goto dN
	}
	bQ = bO
	bR = bP
g:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(dP == 1) != 0 {
		goto dO
	}
dP:
	nF = m.G1
	if nF == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nP = m.G1
	if nP == 1 {
		h = c
		i = aB
		j = d
		k = aT
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 12
		goto a
	}
	dS = gH
	goto a2
dz:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 12
	nj = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = *(*int32)(unsafe.Add(a, uint32(dO)))
	nl = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	V = nk
	aU = nm
	gu = nl
	goto dA
v:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = gG
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = V
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = gE
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 12
	gH = 0
	goto u
dB:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 4
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	dP = nt
	goto dC
dD:
	aC = gu
	goto dE
dF:
	if aC != 0 {
		bQ = aU
		bR = aC
		goto g
	}
	if V&3 != 0 {
		bQ = aU
		bR = aC
		goto g
	}
	nw = *(*int32)(unsafe.Add(a, uint32(V)))
	if nw&31 != 12 {
		bQ = aU
		bR = aC
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(V+16)))
	gw = gv & -2
	gx = gw
	bO = gv
	bP = gw
	goto dG
dH:
	dQ = gx
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ == 19476224 {
		goto dM
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dQ+52)))
	if gy != 0 {
		dQ = gy
		goto dR
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn5019(m, bP, 19476224)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		gE = bO
		gF = bP
		gG = 0
		goto v
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	gA = V + 20
	if bO&1 != 0 {
		goto dS
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = nC
dT:
	pw = *(*int64)(unsafe.Add(a, uint32(gB)))
	if pw == 0 {
		goto dU
	}
	gC = 6
dV:
	gH = gC
	goto u
dS:
	gB = gA
	goto dT
dU:
	gC = 0
	goto dV
dO:
	m.StepsLeft = b - 1
	Fn5020(m, V, 16782579)
	a = m.M
	b = m.StepsLeft
	gD = 1
	nE = m.G1
	if nE == gD {
		gE = bQ
		gF = bR
		gG = gD
		goto v
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bS = dS
	goto a4
a5:
	if bS != 0 {
		dZ = bS
		bZ = d
		b0 = aT
		b1 = P
		goto l
	}
	gI = d + 124
	nS = *(*int32)(unsafe.Add(a, uint32(gI)))
	bT = nS
	av = gI
	goto a6
a7:
	aV = 0
	nU = m.G1
	if nU == 2 {
		goto dW
	}
	W = bT
	aX = aV
	gJ = aV
	gK = aV
	a2 = 0
dX:
	n3 = m.G1
	if n3 == 2 {
		goto dY
	}
	dT = aV
dZ:
	oa = m.G1
	if oa == 0 {
		goto d0
	}
	dV = aV
	aD = gJ
	dW = gK
d1:
	oc = m.G1
	if oc == 0 {
		goto d2
	}
	gO = dV
	bU = aX
	bV = aD
	b7 = a2
d3:
	oe = m.G1
	if oe == 0 {
		goto d4
	}
d5:
	of = m.G1
	gQ = 0
	if base.B2i32(of == gQ)|base.B2i32(dT == gQ) != 0 {
		goto d6
	}
d7:
	oh = m.G1
	if oh == 0 {
		goto d8
	}
d9:
	oi = m.G1
	if oi == 0 {
		goto ea
	}
	bW = bU
	bX = bV
	b8 = b7
h:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(dT == 1) != 0 {
		goto eb
	}
ec:
	om = m.G1
	if om == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ow = m.G1
	if ow == 1 {
		h = c
		i = bT
		j = d
		k = av
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 13
		goto a
	}
	bY = gY
	goto a8
dW:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 24
	nY = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	n0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	px = *(*int64)(unsafe.Add(a, uint32(aW)+12))
	n2 = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	W = nZ
	aX = n2
	gJ = n0
	gK = n1
	a2 = px
	goto dX
x:
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = gX
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 4
	os = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = W
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = hc
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = gV
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 24
	gY = 0
	goto w
dY:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 4
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	dT = n9
	goto dZ
d0:
	ob = m.G0
	dU = ob - 16
	m.G0 = dU
	m.StepsLeft = b - 1
	gL = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dU)+12)) = gL
	dV = gL
	aD = base.B2i32(W == 0)
	dW = dU
	goto d1
d2:
	if aD != 0 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	if W&3 != 0 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	od = *(*int32)(unsafe.Add(a, uint32(W)))
	if od&31 != 12 {
		bW = aX
		bX = aD
		b8 = a2
		goto h
	}
	py = *(*int64)(unsafe.Add(a, uint32(dV+32)))
	gM = *(*int32)(unsafe.Add(a, uint32(W+16)))
	gN = gM & -2
	gO = gN
	bU = gM
	bV = gN
	b7 = py
	goto d3
d4:
	dX = gO
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dX == 19476224 {
		goto d9
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dX+52)))
	if gP != 0 {
		dX = gP
		goto ee
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn5019(m, bV, 19476224)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == 1 {
		gV = bU
		gW = bV
		hc = b7
		gX = 0
		goto x
	}
	goto d7
d8:
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	gR = W + 20
	if bU&1 != 0 {
		goto ef
	}
	oj = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = oj
eg:
	pz = *(*int64)(unsafe.Add(a, uint32(gS)))
	m.G0 = dW + 16
	if b7 == pz {
		goto eh
	}
	gT = 0
ei:
	gY = gT
	goto w
ef:
	gS = gR
	goto eg
eh:
	gT = 6
	goto ei
eb:
	m.StepsLeft = b - 1
	Fn5020(m, W, 16782579)
	a = m.M
	b = m.StepsLeft
	gU = 1
	ol = m.G1
	if ol == gU {
		gV = bW
		gW = bX
		hc = b8
		gX = gU
		goto x
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if bY != 0 {
		dZ = bY
		bZ = d
		b0 = av
		b1 = P
		goto l
	}
	oy = *(*int32)(unsafe.Add(a, uint32(av)))
	aZ = oy
	a0 = e + 288
	goto ba
bb:
	m.StepsLeft = b - 1
	oA = Fn10017(m, aZ, 3249, a0)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		h = c
		i = aZ
		j = a0
		k = av
		l = P
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 14
		goto a
	}
	dY = oA
	goto bc
bd:
	b2 = dZ
	goto be
bf:
	m.StepsLeft = b - 1
	oF = Fn6501(m, b2)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		h = c
		i = b2
		j = bZ
		k = b0
		l = b1
		n = C
		o = G
		p = H
		q = I
		r = D
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 15
		goto a
	}
	gZ = oF
	goto bg
bh:
	oI = *(*int32)(unsafe.Add(a, uint32(e)+276))
	if oI != 0 {
		goto ej
	}
ek:
	ef = base.B2i32(c <= 0)
	goto bi
ej:
	ed = e + 276
	oJ = *(*int32)(unsafe.Add(a, uint32(ed)))
	if oJ == 0 {
		goto y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(ed))) = g0
	if ee == g0 {
		goto y
	}
	oK = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	g1 = ee + 4
	oL = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int64)(unsafe.Add(a, uint32(g1))) = 0
	m.StepsLeft = b - 1
	Fn5740(m, oL, oK)
	a = m.M
	b = m.StepsLeft
y:
	goto ek
bj:
	if ef != 0 {
		goto m
	}
	eg = c << 2
	goto bk
bm:
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b4 = base.B2i32(g4 == 0)
	b5 = g4
	goto bn
bo:
	if b4 != 0 {
		g8 = b4
		goto bs
	}
	oP = *(*int32)(unsafe.Add(a, uint32(eg+a1)))
	b6 = oP
	goto bp
bq:
	oR = m.G1
	if oR == 2 {
		goto el
	}
	ei = b6
	ej = b5
em:
	oY = m.G1
	oZ = m.G1
	if oZ == 2 {
		goto en
	}
	g6 = 0
eo:
	if base.B2i32(oY == 0)|base.B2i32(g6 == 0) != 0 {
		goto ep
	}
z:
	pg = m.G1
	if pg == 1 {
		h = eh
		i = b6
		j = d1
		k = b5
		l = b3
		n = eg
		o = d4
		p = a1
		q = d6
		r = d7
		s = d8
		t = d9
		u = ea
		v = eb
		w = ec
		x = 16
		goto a
	}
	goto br
el:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 8
	oV = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(oV)))
	oW = *(*int32)(unsafe.Add(a, uint32(g5)))
	oX = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	ei = oW
	ej = oX
	goto em
eq:
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = 0
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 4
	pc = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(pc)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = ei
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = ej
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf + 8
	goto z
en:
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 - 4
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	g6 = o5
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn9471(m, ei, ej)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		goto eq
	}
	goto z
bt:
	g9 = eh - 1
	if g9 != 0 {
		eh = g9
		g2 = g8
		g3 = b5
		a1 = a1 + 4
		goto bl
	}
	goto m
bu:
	pj = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if pj != 0 {
		goto er
	}
A:
	m.G0 = e + 304
	m.StepsLeft = b
	return b3
er:
	ek = e + 272
	pk = *(*int32)(unsafe.Add(a, uint32(ek)))
	if pk == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = ha
	if el == ha {
		goto B
	}
	pl = *(*int32)(unsafe.Add(a, uint32(el+8)))
	hb = el + 4
	pm = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int64)(unsafe.Add(a, uint32(hb))) = 0
	m.StepsLeft = b - 1
	Fn5740(m, pm, pl)
	a = m.M
	b = m.StepsLeft
B:
	goto A
	goto A
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, t, y, B, d, v, e, Y, Z, aW, ar, aX int32
	var aY, as, at, ck, cl, cm, cn, co, cp, cq, g, cr, cs, aZ, ct, cu int32
	var au, aa, av, c, cv, a0, cw, cx, f, cy, cz, a1, a2, a3, a4, cA int32
	var cB, a5, a6, aw, cC, cD, a7, ab, ac, ax, h, cE, ay, cF, cG, cH int32
	var cI, cJ, az, cK, cL, cM, aA, aB, a8, cN, cO, cP, cQ, cR, cS, cT int32
	var a9, cU, ba, cV, cW, N, aC, cX, bb, cY, bc, cZ, c0, C, c1, c2 int32
	var bd, ad, be, bf, ae, c3, bg, c4, c5, c6, c7, c8, c9, aD, da, db int32
	var dc, bh, bi, dd, aE, de, bj, bk, af, i, df, bl, dg, dh, O, di int32
	var aF, bm, P, ag, dj, bn, dk, dl, Q, dm, bo, bp, dn, bq, F, G int32
	var do, br, dp, dq, dr, ds, bs, dt, du, R, dv, bt, bu, bv, bw, bx int32
	var aG, dw, ah, dx, by, dy, dz, S, dA, aH, bz, bA, dB, bB, ai, w int32
	var aI, dC, bC, bD, dD, dE, T, dF, bE, bF, aj, aJ, dG, bG, dH, dI int32
	var H, dJ, bH, U, dK, ak, dL, bI, dM, dN, al, dO, bJ, aK, dP, bK int32
	var D, E, dQ, bL, I, J, dR, bM, dS, dT, dU, dV, bN, dW, dX, V int32
	var dY, aL, aM, bO, bP, bQ, bR, bS, am, aN, aO, dZ, an, d0, bT, d1 int32
	var d2, W, d3, aP, aQ, aR, d4, ao, aS, K, z, d5, bU, d6, d7, L int32
	var d8, aT, ap, aU, d9, bV, ea, eb, X, ec, aV, bW, ed, bX, ee, ef int32
	var aq, eg, bY, eh, j, k, l, n, o, p, q, r, s, ei, ej, ek int32
	var el, em, en, x, eo, ep, eq int32
	var bZ, b0 int64
	A = 0
	b1 = m.G1
	if b1 == 2 {
		goto d
	}
	t = l0
	y = l1
	B = l2
	d = l3
	v = l4
	e = l5
	Y = l6
	Z = l7
	aW = A
	ar = A
	aX = A
	aY = A
	as = A
	at = A
e:
	ck = m.G1
	if ck == 2 {
		goto f
	}
	g = A
g:
	cr = m.G1
	if cr == 0 {
		goto h
	}
	aa = aW
	av = aX
	c = aY
i:
	cv = m.G1
	a0 = 0
	if base.B2i32(cv == a0)|base.B2i32(g == a0) != 0 {
		goto j
	}
	f = av
k:
	cy = m.G1
	if cy == 0 {
		goto l
	}
	ab = aa
	ac = ar
	ax = as
	h = at
m:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	aE = ab
o:
	de = m.G1
	if de == 0 {
		goto p
	}
	af = aE
	i = ax
q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	O = ac
s:
	di = m.G1
	if di == 0 {
		goto t
	}
	P = af
	ag = O
u:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	Q = ag
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	F = P
	G = Q
y:
	do = m.G1
	if G != 0 {
		goto z
	}
	br = 1
A:
	if br != 0 {
		goto B
	}
C:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 5) != 0 {
		goto D
	}
	R = F
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	bw = G
G:
	bx = R
	aG = bw
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	ah = bx
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 6) != 0 {
		goto K
	}
	S = aG
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	ai = y
	w = ah
	aI = S
N:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 7) != 0 {
		goto O
	}
	T = ai
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	aj = T
	aJ = aI
R:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 8) != 0 {
		goto S
	}
	H = aj
T:
	dJ = m.G1
	if dJ == 0 {
		goto U
	}
	U = aJ
V:
	dK = m.G1
	if dK == 0 {
		goto W
	}
	ak = H
X:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 9) != 0 {
		goto Y
	}
	al = ak
Z:
	dO = m.G1
	if dO == 0 {
		goto aa
	}
	bK = U
ab:
	D = al
	E = bK
ac:
	dQ = m.G1
	if dQ == 0 {
		goto ad
	}
	I = t
	J = f
ae:
	dR = m.G1
	if I != 0 {
		goto af
	}
	bM = 1
ag:
	if bM != 0 {
		goto ah
	}
ai:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 11) != 0 {
		goto aj
	}
	V = J
ak:
	dY = m.G1
	if dY == 0 {
		goto al
	}
	bP = I
	bQ = D
	bR = w
am:
	bS = bP
	am = bQ
	aN = bR
	aO = V
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	an = bS
ap:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
	W = aN
ar:
	d3 = m.G1
	if d3 == 0 {
		goto as
	}
	ao = an
	aS = e
	K = W
	z = aO
at:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 13) != 0 {
		goto au
	}
	L = aS
av:
	d8 = m.G1
	if d8 == 0 {
		goto aw
	}
	ap = ao
	aU = am
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 14) != 0 {
		goto ay
	}
	X = L
az:
	ec = m.G1
	if ec == 0 {
		goto aA
	}
	bW = aU
aB:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 15) != 0 {
		goto aC
	}
	aq = d
aD:
	eg = m.G1
	if eg == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b
	return
d:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 56
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+48))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	t = b6
	y = cj
	B = b7
	d = b8
	v = b9
	e = ca
	Y = cb
	Z = cc
	aW = cd
	ar = ce
	aX = cf
	aY = cg
	as = ch
	at = ci
	goto e
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = s
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = r
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 56
	m.StepsLeft = b
	return
f:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	g = cq
	goto g
h:
	cs = m.G0
	aZ = cs - 160
	m.G0 = aZ
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ct&16 != 0 {
		goto aG
	}
	au = 0
aH:
	aa = au + 44
	av = au
	c = aZ
	goto i
aG:
	cu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = cu
	goto aH
j:
	m.StepsLeft = b - 1
	cw = Fn6676(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = t
		k = y
		l = e
		n = aa
		o = ar
		p = av
		q = as
		r = at
		s = 0
		goto a
	}
	f = cw
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	a1 = cz + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 + 1
	a3 = 32
	a4 = f + a3
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cB = cA & 192
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(cB)
	bZ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = bZ
	*(*int64)(unsafe.Add(a, uint32(f+16))) = bZ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = a2
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	a6 = 4
	aw = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aw+86))))
	if cC&a3 != 0 {
		goto aI
	}
	a7 = d
aJ:
	ab = a7
	ac = aw
	ax = a5
	h = a5 & a6
	goto m
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(aw+108)))
	a7 = cD
	goto aJ
n:
	ay = 0
	cF = m.G1
	if cF == 2 {
		goto aK
	}
	aA = ab
	aB = ay
	a8 = ay
aL:
	cN = m.G1
	if cN == 2 {
		goto aM
	}
	a9 = ay
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	N = aA
	aC = a8
aP:
	cX = m.G1
	if N != 0 {
		goto aQ
	}
	bb = 1
aR:
	if bb == 0 {
		ae = N
		goto b
	}
	cY = m.G1
	bc = 0
	if base.B2i32(cY == bc)|base.B2i32(a9 == bc) != 0 {
		goto aS
	}
	C = aB
aT:
	c1 = m.G1
	if c1 == 0 {
		goto aU
	}
	bf = N
aV:
	ae = bf
b:
	c3 = m.G1
	if c3 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = 1
	dd = m.G1
	if dd == bi {
		j = t
		k = y
		l = e
		n = ab
		o = ac
		p = f
		q = ax
		r = h
		s = bi
		goto a
	}
	aE = bh
	goto o
aK:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(az)))
	cL = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = cK
	aB = cL
	a8 = cM
	goto aL
aX:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	bh = 0
	goto c
aM:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a9 = cT
	goto aN
aO:
	ba = aA + 4
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+80)))
	N = cW
	aC = ba
	goto aP
aQ:
	bb = cX
	goto aR
aS:
	m.StepsLeft = b - 1
	cZ = Fn5715(m, 24)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aX
	}
	C = cZ
	goto aT
aU:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(C))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = b0
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bd = c2 + 80
	ad = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ad != 0 {
		goto aY
	}
	be = C
aZ:
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if ad == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn5740(m, C, 24)
	a = m.M
	b = m.StepsLeft
	bf = ad
	goto aV
aY:
	be = ad
	goto aZ
a0:
	ae = C
	goto b
aW:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
	bh = bg
	goto c
p:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bj
	bk = aE<<(uint(bj)%32) + 5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bk
	af = c + 144
	i = bk
	goto q
r:
	bl = 2
	m.StepsLeft = b - 1
	dg = Fn6675(m, d, v, -1, 33, bl, af)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = t
		k = y
		l = e
		n = af
		o = ac
		p = f
		q = i
		r = h
		s = bl
		goto a
	}
	O = dg
	goto s
t:
	aF = e + 12
	bm = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = bm
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	*(*int32)(unsafe.Add(a, uint32(bm+4))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
	P = aF
	ag = c + 128
	goto u
v:
	bn = 1
	m.StepsLeft = b - 1
	dk = Fn6675(m, d, v, -1, 21, bn, ag)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bn {
		j = t
		k = y
		l = e
		n = P
		o = ag
		p = f
		q = i
		r = h
		s = 3
		goto a
	}
	Q = dk
	goto w
x:
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = Q
	bp = f + 28
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dn + 1
	bq = *(*int32)(unsafe.Add(a, uint32(t+16)))
	F = bq
	G = base.B2i32(bq == 0)
	goto y
z:
	br = do
	goto A
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 4) != 0 {
		goto a1
	}
a2:
	dr = m.G1
	if dr == 0 {
		bx = F
		aG = G
		goto H
	}
	goto C
a1:
	m.StepsLeft = b - 1
	Fn6965(m, d, F, e, Y, Z)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = t
		k = y
		l = e
		n = F
		o = G
		p = f
		q = i
		r = h
		s = 4
		goto a
	}
	goto a2
D:
	bs = 0
	m.StepsLeft = b - 1
	dt = Fn6672(m, d, v, -1, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		j = t
		k = y
		l = e
		n = F
		o = G
		p = f
		q = i
		r = h
		s = 5
		goto a
	}
	R = dt
	goto E
F:
	bt = e + 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = R
	bv = bu + 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	bw = bv
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y
	ah = c + 112
	goto J
K:
	by = 1
	m.StepsLeft = b - 1
	dy = Fn6675(m, d, v, -1, 15, by, ah)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == by {
		j = t
		k = y
		l = e
		n = ah
		o = aG
		p = f
		q = i
		r = h
		s = 6
		goto a
	}
	S = dy
	goto L
M:
	aH = e + 12
	bz = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = bz
	*(*int32)(unsafe.Add(a, uint32(aH))) = S
	*(*int32)(unsafe.Add(a, uint32(bz+4))) = S
	bA = y + 28
	dB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dB + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 6
	ai = c + 96
	w = aH
	aI = bB
	goto N
O:
	bC = 7
	bD = 1
	m.StepsLeft = b - 1
	dD = Fn6675(m, d, v, -1, bC, bD, ai)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bD {
		j = t
		k = ai
		l = e
		n = w
		o = aI
		p = f
		q = i
		r = h
		s = bC
		goto a
	}
	T = dD
	goto P
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bE
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	bF = bE + 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	aj = c + 80
	aJ = bF
	goto R
S:
	bG = 1
	m.StepsLeft = b - 1
	dH = Fn6675(m, d, v, -1, 34, bG, aj)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bG {
		j = t
		k = aj
		l = e
		n = w
		o = aJ
		p = f
		q = i
		r = h
		s = 8
		goto a
	}
	H = dH
	goto T
U:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = H
	U = base.B2i32(h == 0)
	goto V
W:
	if U != 0 {
		D = H
		E = U
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	ak = c - -64
	goto X
Y:
	bI = 1
	m.StepsLeft = b - 1
	dM = Fn6675(m, d, v, -1, 23, bI, ak)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bI {
		j = t
		k = ak
		l = e
		n = w
		o = U
		p = f
		q = i
		r = h
		s = 9
		goto a
	}
	al = dM
	goto Z
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = al
	aK = B + 28
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = dP + 1
	bK = aK
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = f
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	bL = *(*int32)(unsafe.Add(a, uint32(t+20)))
	I = base.B2i32(bL == 0)
	J = bL
	goto ae
af:
	bM = dR
	goto ag
ah:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 10) != 0 {
		goto a3
	}
a4:
	dU = m.G1
	if dU == 0 {
		bS = I
		am = D
		aN = w
		aO = J
		goto an
	}
	goto ai
a3:
	m.StepsLeft = b - 1
	Fn6965(m, d, J, e, Y, Z)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = I
		k = D
		l = e
		n = w
		o = E
		p = J
		q = i
		r = h
		s = 10
		goto a
	}
	goto a4
aj:
	bN = 0
	m.StepsLeft = b - 1
	dW = Fn6672(m, d, v, -1, 14, bN, bN)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = I
		k = D
		l = e
		n = w
		o = E
		p = J
		q = i
		r = h
		s = 11
		goto a
	}
	V = dW
	goto ak
al:
	aL = e + 12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = V
	bO = aM + 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = V
	bP = bO
	bQ = aM
	bR = aL
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	an = c + 48
	goto ap
aq:
	bT = 1
	m.StepsLeft = b - 1
	d1 = Fn6675(m, d, v, -1, 15, bT, an)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bT {
		j = an
		k = am
		l = e
		n = aN
		o = E
		p = aO
		q = i
		r = h
		s = 12
		goto a
	}
	W = d1
	goto ar
as:
	aP = e + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aP))) = W
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = W
	aR = B + 28
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	ao = c + 32
	aS = aQ
	K = aR
	z = aP
	goto at
au:
	bU = 1
	m.StepsLeft = b - 1
	d6 = Fn6675(m, d, v, -1, 7, bU, ao)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bU {
		j = ao
		k = am
		l = aS
		n = K
		o = E
		p = z
		q = i
		r = h
		s = 13
		goto a
	}
	L = d6
	goto av
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ap = c + 16
	aU = aT
	goto ax
ay:
	bV = 1
	m.StepsLeft = b - 1
	ea = Fn6675(m, d, v, -1, 34, bV, ap)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bV {
		j = ap
		k = aU
		l = L
		n = K
		o = E
		p = z
		q = i
		r = h
		s = 14
		goto a
	}
	X = ea
	goto az
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	bW = aV
	goto aB
aC:
	bX = 1
	m.StepsLeft = b - 1
	ee = Fn6675(m, d, v, -1, 23, bX, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bX {
		j = ap
		k = bW
		l = X
		n = K
		o = E
		p = z
		q = i
		r = h
		s = 15
		goto a
	}
	aq = ee
	goto aD
aE:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bY
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = aq
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = eh + 1
	m.G0 = c + 160
	goto aF
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bN, bO, bP, bQ, bR, n, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, f, k, d, j, U, H, at, aT, au, aU int32
	var av, aV, I, aW, F, b7, b8, b9, ca, cb, cc, cd, l, ce, cf, aX int32
	var aY, cg, ch, aw, V, W, ax, D, ci, aZ, cj, ck, g, cl, ay, cm int32
	var a0, a1, a2, az, a3, cn, a4, a5, co, cp, a6, aA, X, aB, aC, J int32
	var cq, cr, a7, cs, h, ct, cu, a8, a9, ba, aD, bb, cv, cw, aE, bc int32
	var cx, cy, bd, aF, Y, aG, cz, cA, cB, e, cC, cD, be, bf, bg, bh int32
	var cE, cF, cG, bi, cH, Z, aa, aH, i, cI, bj, cJ, cK, K, cL, bk int32
	var aI, bl, cM, cN, ab, c, ac, aJ, cO, bm, cP, cQ, L, cR, bn, cS int32
	var cT, ad, ae, B, cU, bo, cV, cW, N, cX, bp, cY, cZ, af, ag, c0 int32
	var bq, c1, c2, O, c3, br, c4, c5, ah, ai, c6, bs, c7, c8, P, c9 int32
	var bt, bu, da, aj, aK, db, dc, dd, de, df, ak, al, dg, bv, dh, di int32
	var Q, dj, aL, dk, am, G, dl, aM, dm, dn, aN, R, do, dp, dq, bw int32
	var dr, ds, an, ao, ap, dt, bx, du, dv, E, dw, aO, by, aP, aq, dx int32
	var dy, dz, ar, as, dA, bz, dB, dC, S, dD, aQ, bA, bB, bC, bD, bE int32
	var dE, dF, dG, aR, aS, dH, bF, dI, dJ, T, dK, bG, bH, bI, bJ, dL int32
	var o, p, q, r, s, t, u, v, w, x, y, z, dM, dN, dO, dP int32
	var dQ, dR, A, dS, dT, dU int32
	var bK, bL, bM int64
	C = 0
	bN = m.G1
	if bN == 2 {
		goto b
	}
	f = l0
	k = l1
	d = l2
	j = l3
	U = l4
	H = l5
	at = C
	aT = C
	au = C
	aU = C
	av = C
	aV = C
	I = C
	aW = C
	F = C
c:
	b7 = m.G1
	if b7 == 2 {
		goto d
	}
	l = C
e:
	ce = m.G1
	if ce == 0 {
		goto f
	}
	V = aT
	W = aU
	ax = aV
	D = aW
g:
	ci = m.G1
	aZ = 0
	if base.B2i32(ci == aZ)|base.B2i32(l == aZ) != 0 {
		goto h
	}
	g = av
i:
	cl = m.G1
	if cl == 0 {
		goto j
	}
	aA = at
	X = V
	aB = au
	aC = W
	J = ax
k:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	h = aC
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	aF = aA
	Y = X
	aG = aB
o:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	e = J
q:
	cC = m.G1
	if cC == 0 {
		goto r
	}
	Z = aF
	aa = Y
	aH = aG
	i = I
s:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	K = Z
u:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	ab = K
	c = aa
	ac = aH
	aJ = F
w:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	L = ab
y:
	cR = m.G1
	if cR == 0 {
		goto z
	}
	ad = L
	ae = ac
	B = aJ
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	N = ad
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	af = N
	ag = ae
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 6) != 0 {
		goto F
	}
	O = af
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	ah = O
	ai = ag
I:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 7) != 0 {
		goto J
	}
	P = ah
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	aj = P
	aK = ai
M:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(l == 8) != 0 {
		goto N
	}
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	ak = aj
	al = aK
Q:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 9) != 0 {
		goto R
	}
	Q = ak
S:
	dj = m.G1
	if dj == 0 {
		goto T
	}
	am = Q
	G = al
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 10) != 0 {
		goto V
	}
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	R = am
Y:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(l == 11) != 0 {
		goto Z
	}
aa:
	dq = m.G1
	if dq == 0 {
		goto ab
	}
	an = k
	ao = h
	ap = g
ac:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(l == 12) != 0 {
		goto ad
	}
	E = ap
ae:
	dw = m.G1
	if dw == 0 {
		goto af
	}
	aP = an
	aq = ao
ag:
	dx = m.G1
	if dx == 0 {
		goto ah
	}
	ar = aP
	as = j
ai:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 13) != 0 {
		goto aj
	}
	S = E
ak:
	dD = m.G1
	if dD == 0 {
		goto al
	}
	bA = aq
am:
	bB = ar
	bC = as
	bD = bA
	bE = S
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	aR = d
	aS = bE
ap:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 14) != 0 {
		goto aq
	}
	T = f
ar:
	dK = m.G1
	if dK == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
b:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 60
	bR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bS
	k = b6
	d = bT
	j = bU
	U = bV
	H = bW
	at = bX
	aT = bY
	au = bZ
	aU = b0
	av = b1
	aV = b2
	I = b3
	aW = b4
	F = b5
	goto c
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = z
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = y
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 60
	m.StepsLeft = b
	return
d:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	l = cd
	goto e
f:
	cf = m.G0
	aX = cf - 48
	m.G0 = aX
	aY = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cg&16 != 0 {
		goto au
	}
	aw = aY
av:
	V = aY
	W = aw + 44
	ax = aw
	D = aX
	goto g
au:
	ch = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aw = ch
	goto av
h:
	m.StepsLeft = b - 1
	cj = Fn6676(m, W, 36)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		o = k
		p = d
		q = j
		r = at
		s = V
		t = au
		u = W
		v = av
		w = ax
		x = I
		y = F
		z = 0
		goto a
	}
	g = cj
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ay = f + 8
	cm = *(*int32)(unsafe.Add(a, uint32(ay)))
	a0 = cm + 68
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2
	bK = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+24))) = bK
	az = 16
	*(*int64)(unsafe.Add(a, uint32(g+az))) = bK
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a1
	a3 = g + 32
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = cn & 192
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	co = base.B2i32(a5&az == 0)
	if a5&az == 0 {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = cp
ax:
	aA = a4
	X = a6 + 44
	aB = a2
	aC = co
	J = ay
	goto k
aw:
	a6 = V
	goto ax
l:
	m.StepsLeft = b - 1
	cr = Fn6676(m, X, 36)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cs = m.G1
	if cs == a7 {
		o = k
		p = d
		q = j
		r = aA
		s = X
		t = aB
		u = aC
		v = g
		w = J
		x = I
		y = F
		z = a7
		goto a
	}
	h = cr
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = cu + 68
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	bL = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h+24))) = bL
	aD = 16
	*(*int64)(unsafe.Add(a, uint32(h+aD))) = bL
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a9
	bb = h + 32
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cw = cv & 192
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cw)
	aE = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cx = base.B2i32(bc&aD == aE)
	if bc&aD == aE {
		goto ay
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bd = cy
az:
	aF = cx
	Y = bd + 44
	aG = ba
	goto o
ay:
	bd = aE
	goto az
p:
	m.StepsLeft = b - 1
	cA = Fn6676(m, Y, 36)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		o = k
		p = d
		q = j
		r = aF
		s = Y
		t = aG
		u = h
		v = g
		w = J
		x = I
		y = F
		z = 2
		goto a
	}
	e = cA
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	be = cD + 68
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	bh = e + 32
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cF = cE & 192
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cF)
	bM = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bf
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = d + 4
	cH = *(*int32)(unsafe.Add(a, uint32(bi)))
	Z = cH
	aa = cG
	aH = bg
	i = bi
	goto s
t:
	bj = 0
	m.StepsLeft = b - 1
	cJ = Fn6672(m, f, aa, Z, 14, bj, bj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		o = k
		p = d
		q = j
		r = Z
		s = aa
		t = aH
		u = h
		v = g
		w = e
		x = i
		y = F
		z = 3
		goto a
	}
	K = cJ
	goto u
v:
	bk = K + 8
	aI = j + 12
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	*(*int32)(unsafe.Add(a, uint32(aI))) = K
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = K
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cN
	c = aI
	ac = cM
	aJ = bk
	goto w
x:
	bm = 0
	m.StepsLeft = b - 1
	cP = Fn6672(m, f, ab, ac, 14, bm, bm)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = k
		p = d
		q = j
		r = ab
		s = c
		t = ac
		u = h
		v = g
		w = e
		x = i
		y = aJ
		z = 4
		goto a
	}
	L = cP
	goto y
z:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = L
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 0
	ad = cS
	ae = cT
	B = D + 32
	goto A
B:
	bo = 1
	m.StepsLeft = b - 1
	cV = Fn6675(m, f, ae, ad, 7, bo, B)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bo {
		o = k
		p = d
		q = j
		r = ad
		s = c
		t = ae
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 5
		goto a
	}
	N = cV
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = N
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	af = cZ
	ag = cY
	goto E
F:
	bq = 0
	m.StepsLeft = b - 1
	c1 = Fn6672(m, f, af, ag, 14, bq, bq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		o = k
		p = d
		q = j
		r = af
		s = c
		t = ag
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 6
		goto a
	}
	O = c1
	goto G
H:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(br+4))) = O
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = c5
	ai = c4
	goto I
J:
	bs = 0
	m.StepsLeft = b - 1
	c7 = Fn6672(m, f, ah, ai, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		o = k
		p = d
		q = j
		r = ah
		s = c
		t = ai
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 7
		goto a
	}
	P = c7
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	bu = bt + 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = P
	da = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aj = da
	aK = bu
	goto M
N:
	m.StepsLeft = b - 1
	Fn6720(m, f, aj, j, 0, H)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		o = k
		p = d
		q = j
		r = aj
		s = c
		t = aK
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 8
		goto a
	}
	goto O
P:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = df
	al = de
	goto Q
R:
	bv = 0
	m.StepsLeft = b - 1
	dh = Fn6672(m, f, ak, al, 18, bv, bv)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = k
		p = d
		q = j
		r = ak
		s = c
		t = al
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 9
		goto a
	}
	Q = dh
	goto S
T:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL+4))) = Q
	dk = *(*int32)(unsafe.Add(a, uint32(k+20)))
	am = dk
	G = aL
	goto U
V:
	aM = 1
	m.StepsLeft = b - 1
	Fn6769(m, f, H, am, j, g, h, aM, aM, 2)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == aM {
		o = k
		p = d
		q = j
		r = am
		s = c
		t = G
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 10
		goto a
	}
	goto W
X:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = h
	R = aN
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6961(m, f, H, k, j, e, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = k
		p = d
		q = j
		r = R
		s = c
		t = G
		u = h
		v = g
		w = e
		x = i
		y = B
		z = 11
		goto a
	}
	goto aa
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = g
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 13
	an = D + 16
	ao = ds
	ap = dr
	goto ac
ad:
	bx = 1
	m.StepsLeft = b - 1
	du = Fn6675(m, f, ao, ap, 61, bx, an)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bx {
		o = an
		p = d
		q = j
		r = R
		s = c
		t = G
		u = ao
		v = ap
		w = e
		x = i
		y = B
		z = 12
		goto a
	}
	E = du
	goto ae
af:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	by = aO + 4
	*(*int32)(unsafe.Add(a, uint32(by))) = E
	aP = by
	aq = aO
	goto ag
ah:
	if U != 0 {
		bB = aP
		bC = j
		bD = aq
		bE = E
		goto an
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = dz
	as = dy
	goto ai
aj:
	bz = 0
	m.StepsLeft = b - 1
	dB = Fn6672(m, f, ar, as, 14, bz, bz)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		o = ar
		p = d
		q = as
		r = R
		s = c
		t = G
		u = aq
		v = E
		w = e
		x = i
		y = B
		z = 13
		goto a
	}
	S = dB
	goto ak
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = S
	bA = aQ
	goto am
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	aR = dG
	aS = dF
	goto ap
aq:
	bF = 1
	m.StepsLeft = b - 1
	dI = Fn6675(m, f, aR, aS, 23, bF, D)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bF {
		o = bB
		p = aR
		q = bC
		r = R
		s = c
		t = G
		u = bD
		v = aS
		w = e
		x = i
		y = B
		z = 14
		goto a
	}
	T = dI
	goto ar
as:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(T+bG))) = bH
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(bH+bI))) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bG))) = T
	bJ = e + 28
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
	*(*int32)(unsafe.Add(a, uint32(T+bI))) = e
	m.G0 = D + 48
	goto at
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cR, cS, cT, cU, cV, i, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c, aN, d, e, ag, x, bA, bB, bC, S, bD, bE, c8 int32
	var c9, da, db, dc, dd, de, h, df, dg, bF, bG, aO, bH, ah, dh, bI int32
	var bJ, bK, aP, aQ, aR, aS, aT, aU, di, ai, aj, ak, aV, bL, bM, dj int32
	var al, aW, y, B, aX, A, T, dk, am, dl, bN, aY, dm, bO, U, dn int32
	var do, dp, dq, dr, V, ds, dt, du, dv, dw, W, L, bP, bQ, aZ, dx int32
	var dy, dz, dA, dB, dC, dD, an, dE, dF, bR, dG, dH, a0, E, dI, ao int32
	var dJ, bS, dK, dL, ap, dM, dN, aq, dO, dP, bT, dQ, a1, dR, dS, dT int32
	var a2, a3, a4, dU, bU, dV, dW, dX, a5, a6, a7, a8, a9, dY, dZ, d0 int32
	var d1, d2, d3, X, d4, d5, d6, d7, d8, ar, ba, bV, d9, as, bW, bX int32
	var bY, bZ, b0, b1, b2, ea, F, b3, eb, J, bb, ec, bc, ed, bd, b4 int32
	var b5, b6, b7, be, at, bf, bg, bh, ee, ef, b8, eg, z, eh, b9, ca int32
	var cb, ei, cc, cd, ce, ej, ek, cf, cg, bi, ch, el, em, en, ci, au int32
	var Y, bj, av, eo, ep, eq, G, er, bk, cj, ck, cl, f, N, H, j int32
	var g, es, et, Z, cm, eu, ev, ew, ex, ey, ez, aw, ax, eA, cn, eB int32
	var eC, aa, eD, co, bl, cp, cq, cr, cs, ay, az, eE, eF, O, ct, eG int32
	var cu, eH, eI, cv, eJ, eK, bm, aA, bn, K, eL, eM, eN, C, eO, cw int32
	var cx, bo, cy, cz, eP, eQ, aB, aC, P, eR, cA, eS, eT, Q, eU, bp int32
	var eV, eW, cB, ab, aD, eX, eY, eZ, D, e0, cC, e1, cD, e2, cE, cF int32
	var bq, br, e3, e4, ac, aE, aF, bs, bt, e5, cG, e6, e7, ad, e8, cH int32
	var ae, cI, R, aG, bu, cJ, cK, bv, bw, e9, cL, fa, fb, aH, aI, aJ int32
	var fc, cM, fd, fe, af, ff, bx, by, fg, fh, aK, bz, aL, cN, fi, cO int32
	var fj, fk, aM, fl, cP, fm, k, l, n, o, p, q, r, s, t, u int32
	var v, fn, fo, fp, fq, fr, fs, w, ft, fu, fv int32
	var cQ int64
	_ = dV
	I = 0
	cR = m.G1
	if cR == 2 {
		goto i
	}
	c = l0
	aN = l1
	d = l2
	e = l3
	ag = l4
	x = l5
	bA = I
	bB = I
	bC = I
	S = I
	bD = I
	bE = I
j:
	c8 = m.G1
	if c8 == 2 {
		goto k
	}
	h = I
l:
	df = m.G1
	if df == 0 {
		goto m
	}
	al = aN
	aW = bA
	y = bB
	B = bC
	aX = S
	A = bD
	T = bE
n:
	dk = m.G1
	if dk == 0 {
		goto o
	}
	am = al
p:
	dl = m.G1
	if am != 0 {
		goto q
	}
	bN = 1
r:
	aY = 0
	dm = m.G1
	if base.B2i32(dm == aY)|base.B2i32(h == aY) != 0 {
		goto s
	}
	bO = aY
t:
	if bO != 0 {
		goto u
	}
v:
	d8 = m.G1
	if d8 == 0 {
		goto w
	}
	bV = am
x:
	d9 = m.G1
	if d9 == 0 {
		goto y
	}
	bX = bV
	bY = aW
	bZ = aX
z:
	b0 = bX
	b1 = bY
	b2 = bZ
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	at = b0
	bf = b1
	bg = B
	bh = b2
C:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	z = at
E:
	eh = m.G1
	if eh == 0 {
		goto F
	}
	au = bf
	Y = bg
	bj = bh
	av = A
G:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	G = au
I:
	er = m.G1
	if er == 0 {
		goto J
	}
	ck = Y
	cl = av
K:
	f = z
	N = G
	H = ck
	j = bj
	g = cl
b:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto L
	}
	Z = base.B2i32(y == 0)
M:
	if Z != 0 {
		goto N
	}
	cm = 1
O:
	if cm != 0 {
		goto P
	}
Q:
	ex = m.G1
	if ex == 0 {
		goto R
	}
	aw = Z
	ax = H
S:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	aa = y
U:
	eD = m.G1
	if eD == 0 {
		goto V
	}
	cq = aw
	cr = ax
W:
	cs = cq
	ay = aa
	az = cr
X:
	eE = m.G1
	eF = m.G1
	if eF != 0 {
		goto Y
	}
	O = base.B2i32(j == 0)
Z:
	if O != 0 {
		goto aa
	}
	ct = 1
ab:
	if ct != 0 {
		goto ac
	}
	ae = c
	cI = f
	R = d
	aG = e
	bu = x
	cJ = O
	cK = ay
	bv = az
	bw = j
ad:
	e9 = m.G1
	if e9 == 0 {
		goto ae
	}
	aH = cI
	aI = cJ
	aJ = cK
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 10) != 0 {
		goto ag
	}
	af = aH
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	aK = af
	bz = R
	aL = aJ
	cN = bw
aj:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 11) != 0 {
		goto ak
	}
	aM = aK
al:
	fl = m.G1
	if fl == 0 {
		goto am
	}
c:
	fm = m.G1
	if fm == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
i:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 48
	cV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cW
	aN = c7
	d = cX
	e = cY
	ag = cZ
	x = c0
	bA = c1
	bB = c2
	bC = c3
	S = c4
	bD = c5
	bE = c6
	goto j
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = v
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = T
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 48
	m.StepsLeft = b
	return
k:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	h = de
	goto l
m:
	dg = m.G0
	bF = dg - 16
	m.G0 = bF
	bG = 4
	aO = *(*int32)(unsafe.Add(a, uint32(c+bG)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+84))))
	ah = bH & 31
	if bH&30 == bG {
		goto ap
	}
	aV = ah
	bL = S
	bM = 1
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(aN+24)))
	al = aV & 255
	aW = aV
	y = dj
	B = ah
	aX = bL
	A = bM
	T = bF
	goto n
ap:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aO+86))))
	if dh&32 == 0 {
		goto ar
	}
	bI = aO
	bJ = ah
	bK = S
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bI+104)))
	if aP == 0 {
		goto at
	}
	aQ = 4
	aR = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+84))))
	aT = aS & 31
	aU = base.B2i32(aS&30 != aQ)
	if aS&30 != aQ {
		ai = aT
		aj = aP
		ak = aU
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aR+86))))
	if di&32 != 0 {
		bI = aR
		bJ = aT
		bK = aU
		goto as
	}
	ai = aT
	aj = 0
	ak = aU
d:
	aV = ai
	bL = ak
	bM = base.B2i32(c == aj)
	goto aq
ar:
	ai = ah
	aj = 0
	ak = S
	goto d
at:
	ai = bJ
	aj = 0
	ak = bK
	goto d
o:
	switch al {
	case 0, 7:
	default:
		bV = al
		goto x
	}
	am = base.B2i32(y == 0)
	goto p
q:
	bN = dl
	goto r
s:
	bO = bN
	goto t
u:
	U = 0
	dn = m.G1
	if dn == 2 {
		goto au
	}
	W = 16900212
	L = U
	bP = U
	bQ = U
	aZ = U
av:
	dx = m.G1
	if dx == 2 {
		goto aw
	}
	an = U
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	a0 = bP
	E = bQ
az:
	dI = m.G1
	if dI == 0 {
		goto aA
	}
	ao = a0
aB:
	dJ = m.G1
	bS = 0
	if base.B2i32(dJ == bS)|base.B2i32(an == bS) != 0 {
		goto aC
	}
	ap = ao
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	aq = aZ
aF:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(an == 1) != 0 {
		goto aG
	}
	a1 = L
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
	a2 = W
	a3 = a1
	a4 = ap
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(an == 2) != 0 {
		goto aK
	}
g:
	dX = m.G1
	if dX == 0 {
		goto aL
	}
h:
	d7 = m.G1
	if d7 == 1 {
		k = c
		l = am
		n = d
		o = e
		p = x
		q = aW
		r = y
		s = B
		t = aX
		u = A
		v = 0
		goto a
	}
	goto v
au:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	du = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = ds
	L = dw
	bP = dt
	bQ = du
	aZ = dv
	goto av
e:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = a9
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a5
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = a8
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	goto h
aw:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	an = dD
	goto ax
ay:
	dF = m.G0
	bR = dF - 16
	m.G0 = bR
	m.StepsLeft = b - 1
	dG = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a0 = base.B2i32(dH == 2)
	E = bR
	goto az
aA:
	if a0 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = L
	ao = E + 8
	goto aB
aC:
	m.StepsLeft = b - 1
	dK = Fn11036(m, ao)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		a5 = W
		a6 = L
		a7 = ao
		a8 = aZ
		a9 = 0
		goto e
	}
	ap = dK
	goto aD
aE:
	dN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aq = dN
	goto aF
aG:
	m.StepsLeft = b - 1
	dP = Fn4987(m, 0, ap, aq, W, L)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dQ = m.G1
	if dQ == bT {
		a5 = W
		a6 = L
		a7 = ap
		a8 = aq
		a9 = bT
		goto e
	}
	a1 = dP
	goto aH
aI:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a1
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = dS
	a3 = dT
	a4 = E + 12
	goto aJ
aK:
	bU = 1
	m.StepsLeft = b - 1
	dV = Fn10891(m, a2, a3, bU, a4)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bU {
		a5 = a2
		a6 = a3
		a7 = a4
		a8 = aq
		a9 = 2
		goto e
	}
	goto g
aL:
	m.G0 = E + 16
	goto h
w:
	ar = 0
	ba = A | base.B2i32(B == 1)
	if ba != 0 {
		b0 = ar
		b1 = ba
		b2 = ar
		goto A
	}
	f = ar
	N = ba
	H = B
	j = ar
	g = A
	goto b
y:
	as = 0
	bW = base.B2i32(B != 1)
	if B != 1 {
		f = as
		N = bW
		H = B
		j = as
		g = A
		goto b
	}
	bX = as
	bY = bW
	bZ = as
	goto z
B:
	F = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eb = base.B2i32(b3&16 == F)
	if b3&16 == F {
		f = F
		N = eb
		H = B
		j = F
		g = A
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J+56))))
	if bb != 0 {
		f = F
		N = J
		H = bb
		j = F
		g = A
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(J+24)))
	if ec == 0 {
		be = bb
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J+36)))
	ed = base.B2i32(bc == 0)
	if bc == 0 {
		be = ed
		goto f
	}
	bd = bc
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if b4 == 0 {
		goto aN
	}
	f = 0
	N = J
	H = b4
	j = F
	g = A
	goto b
f:
	at = J + 44
	bf = J
	bg = be
	bh = F
	goto C
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	b6 = 0
	b7 = base.B2i32(b5 == b6)
	if b7 == b6 {
		bd = b5
		goto aM
	}
	be = b7
	goto f
D:
	m.StepsLeft = b - 1
	ef = Fn6676(m, at, 36)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eg = m.G1
	if eg == b8 {
		k = c
		l = at
		n = d
		o = e
		p = x
		q = bf
		r = y
		s = bg
		t = bh
		u = A
		v = b8
		goto a
	}
	z = ef
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	b9 = 1
	ca = 8
	cb = c + ca
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = ei + 68
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd + b9
	ce = z + 32
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ek = ej & 192
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(ek)
	cQ = 4294967295
	*(*int64)(unsafe.Add(a, uint32(z+24))) = cQ
	cf = 16
	*(*int64)(unsafe.Add(a, uint32(z+cf))) = cQ
	cg = 12
	*(*int32)(unsafe.Add(a, uint32(z+cg))) = cd
	bi = e + cg
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = z
	*(*int32)(unsafe.Add(a, uint32(z+ca))) = ch
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = z
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if em&cf != 0 {
		goto aO
	}
	ci = 0
aP:
	au = ci + 44
	Y = bi
	bj = b9
	av = el
	goto G
aO:
	en = *(*int32)(unsafe.Add(a, uint32(cb)))
	ci = en
	goto aP
H:
	m.StepsLeft = b - 1
	ep = Fn6676(m, au, 20)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = c
		l = z
		n = d
		o = e
		p = x
		q = au
		r = y
		s = Y
		t = bj
		u = av
		v = 2
		goto a
	}
	G = ep
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(G))) = 3
	*(*int32)(unsafe.Add(a, uint32(G+16))) = av
	*(*int32)(unsafe.Add(a, uint32(G+12))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = G
	*(*int32)(unsafe.Add(a, uint32(G+8))) = bk
	cj = bk + 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = G
	ck = cj
	cl = bk
	goto K
L:
	Z = N
	goto M
N:
	cm = es
	goto O
P:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto aQ
	}
aR:
	ew = m.G1
	if ew == 0 {
		cs = Z
		ay = y
		az = H
		goto X
	}
	goto Q
aQ:
	m.StepsLeft = b - 1
	Fn6720(m, c, y, e, 0, x)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = c
		l = f
		n = d
		o = e
		p = x
		q = Z
		r = y
		s = H
		t = j
		u = g
		v = 3
		goto a
	}
	goto aR
R:
	ey = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = ez
	ax = ey
	goto S
T:
	cn = 0
	m.StepsLeft = b - 1
	eB = Fn6672(m, c, aw, ax, 14, cn, cn)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		k = c
		l = f
		n = d
		o = e
		p = x
		q = aw
		r = y
		s = ax
		t = j
		u = g
		v = 4
		goto a
	}
	aa = eB
	goto U
V:
	co = e + 12
	bl = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(co))) = aa
	cp = bl + 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = aa
	cq = cp
	cr = bl
	goto W
Y:
	O = cs
	goto Z
aa:
	ct = eE
	goto ab
ac:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 5) != 0 {
		goto aS
	}
aT:
	eI = m.G1
	if eI == 0 {
		goto aU
	}
	aA = x
	bn = ay
	K = az
aV:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto aW
	}
	C = bn
aX:
	eO = m.G1
	if eO == 0 {
		goto aY
	}
	aB = aA
	aC = O
	P = j
aZ:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 7) != 0 {
		goto a0
	}
	Q = C
a1:
	eU = m.G1
	if eU == 0 {
		goto a2
	}
	ab = aB
	aD = aC
a3:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 8) != 0 {
		goto a4
	}
	D = Q
a5:
	e0 = m.G1
	if e0 == 0 {
		goto a6
	}
	ac = f
	aE = d
	aF = e
	bs = ab
	bt = P
a7:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 9) != 0 {
		goto a8
	}
	ad = c
a9:
	e8 = m.G1
	if e8 == 0 {
		goto ba
	}
	ae = ad
	cI = ac
	R = aE
	aG = aF
	bu = bs
	cJ = aD
	cK = D
	bv = K
	bw = bt
	goto ad
aS:
	cu = 1
	m.StepsLeft = b - 1
	Fn6956(m, e, c, cu, x)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == cu {
		k = c
		l = f
		n = d
		o = e
		p = x
		q = O
		r = ay
		s = az
		t = j
		u = g
		v = 5
		goto a
	}
	goto aT
aU:
	cv = 0
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eJ&16 != 0 {
		goto bb
	}
	bm = cv
bc:
	aA = bm + 44
	bn = bm
	K = cv
	goto aV
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bm = eK
	goto bc
aW:
	m.StepsLeft = b - 1
	eM = Fn6676(m, aA, 20)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		k = c
		l = f
		n = d
		o = e
		p = aA
		q = O
		r = bn
		s = K
		t = j
		u = g
		v = 6
		goto a
	}
	C = eM
	goto aX
aY:
	*(*int64)(unsafe.Add(a, uint32(C))) = 4
	cw = 16
	*(*int32)(unsafe.Add(a, uint32(C+cw))) = 0
	cx = 12
	*(*uint16)(unsafe.Add(a, uint32(C+cx))) = uint16(cw)
	bo = e + cx
	cy = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = C
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cy
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(cy+cz))) = C
	eP = *(*int32)(unsafe.Add(a, uint32(d+cz)))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = eQ
	aC = eP
	P = bo
	goto aZ
a0:
	cA = 0
	m.StepsLeft = b - 1
	eS = Fn6672(m, c, aB, aC, 10, cA, cA)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		k = c
		l = f
		n = d
		o = e
		p = aB
		q = aC
		r = C
		s = K
		t = P
		u = g
		v = 7
		goto a
	}
	Q = eS
	goto a1
a2:
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(bp+4))) = Q
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eV&16 != 0 {
		goto bd
	}
	cB = K
be:
	ab = cB + 44
	aD = bp
	goto a3
bd:
	eW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cB = eW
	goto be
a4:
	m.StepsLeft = b - 1
	eY = Fn6676(m, ab, 20)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		k = c
		l = f
		n = d
		o = e
		p = ab
		q = aD
		r = Q
		s = K
		t = P
		u = g
		v = 8
		goto a
	}
	D = eY
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(D))) = 3
	*(*int32)(unsafe.Add(a, uint32(D+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+12))) = f
	if f != 0 {
		goto bf
	}
	cF = ab
bg:
	bq = e + 12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = br
	*(*int32)(unsafe.Add(a, uint32(bq))) = D
	*(*int32)(unsafe.Add(a, uint32(br+4))) = D
	if ag != 0 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	e4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = bq
	aE = e4
	aF = e3
	bs = cF
	bt = br
	goto a7
bf:
	cC = f + 28
	e1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = e1 + 1
	cD = f + 32
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	cE = e2 | 8
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(cE)
	cF = cE
	goto bg
a8:
	cG = 0
	m.StepsLeft = b - 1
	e6 = Fn6672(m, c, aF, aE, 14, cG, cG)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		k = c
		l = ac
		n = aE
		o = aF
		p = bs
		q = aD
		r = D
		s = K
		t = bt
		u = g
		v = 9
		goto a
	}
	ad = e6
	goto a9
ba:
	cH = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = cH
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	*(*int32)(unsafe.Add(a, uint32(cH+4))) = ad
	goto c
ae:
	cL = R + 4
	fa = *(*int32)(unsafe.Add(a, uint32(cL)))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 3
	aH = fa
	aI = cL
	aJ = fb
	goto af
ag:
	cM = 1
	m.StepsLeft = b - 1
	fd = Fn6675(m, ae, aJ, aH, 81, cM, T)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cM {
		k = ae
		l = aH
		n = R
		o = aG
		p = bu
		q = aI
		r = aJ
		s = bv
		t = bw
		u = g
		v = 10
		goto a
	}
	af = fd
	goto ah
ai:
	bx = aG + 12
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = by
	*(*int32)(unsafe.Add(a, uint32(bx))) = af
	*(*int32)(unsafe.Add(a, uint32(by+4))) = af
	if ag == 0 {
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(R)))
	fh = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = fg
	bz = fh
	aL = bx
	cN = by
	goto aj
ak:
	cO = 0
	m.StepsLeft = b - 1
	fj = Fn6672(m, ae, aK, bz, 9, cO, cO)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = ae
		l = aK
		n = bz
		o = aG
		p = bu
		q = aI
		r = aL
		s = bv
		t = cN
		u = g
		v = 11
		goto a
	}
	aM = fj
	goto al
am:
	cP = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = cP
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(cP+4))) = aM
	goto c
an:
	m.G0 = T + 16
	goto ao
}
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c4, c5, c6, c7, c8, k, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, d, af, e, h, bJ, bK, ay, bL, bM int32
	var a8, bN, ag, a9, az, bO, ah, dp, dq, dr, ds, dt, du, dv, o, dw int32
	var dx, R, dy, bP, dz, bQ, aA, ba, f, S, ai, aB, dA, bR, dB, dC int32
	var j, dD, aC, bb, dE, dF, bS, aD, bc, bd, dG, dH, bT, dI, c, dJ int32
	var bU, dK, bV, bW, bX, bY, dL, bZ, aE, be, bf, l, dM, b0, G, b1 int32
	var bg, aF, g, E, aG, aH, dN, b2, dO, bh, b3, dP, dQ, b4, aI, bi int32
	var dR, dS, dT, i, dU, dV, b5, b6, b7, b8, dW, dX, b9, ca, cb, bj int32
	var dY, aJ, T, J, F, dZ, d0, d1, d2, aj, d3, d4, cc, d5, d6, cd int32
	var aK, d7, ce, d8, d9, U, ea, cf, cg, ch, aL, eb, ak, ec, ed, ee int32
	var aM, ef, ci, cj, bk, bl, bm, eg, eh, ei, aN, aO, aP, ej, ck, ek int32
	var el, al, em, cl, bn, en, cm, eo, O, bo, am, ep, eq, aQ, aR, er int32
	var P, es, et, eu, ev, ew, H, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var an, aS, bp, ao, cn, co, cp, cq, cr, eG, eH, eI, eJ, eK, eL, eM int32
	var aT, eN, eO, bq, cs, eP, br, eQ, ct, bs, bt, aU, bu, bv, eR, cu int32
	var cv, eS, eT, K, eU, eV, aV, eW, eX, cw, eY, eZ, e0, e1, e2, e3 int32
	var e4, bw, bx, by, e5, e6, e7, e8, e9, fa, I, fb, fc, fd, fe, ff int32
	var ap, cx, fg, aq, fh, cy, fi, fj, bz, fk, cz, bA, bB, cA, cB, cC int32
	var L, cD, V, W, ar, X, Y, Z, fl, fm, as, fn, fo, fp, fq, cE int32
	var cF, fr, cG, fs, cH, cI, aW, aX, ft, cJ, fu, fv, aa, fw, bC, bD int32
	var Q, at, cK, cL, au, N, ab, av, aw, fx, fy, ac, ad, fz, fA, fB int32
	var fC, fD, aY, fE, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, fF, ax int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, fG, cW, fH, bE, bF, bG, bH, fI int32
	var cX, fJ, fK, ae, fL, cY, cZ, c0, fM, c1, fN, fO, bI, a7, fP, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, fQ, fR, fS int32
	var fT, fU, fV, n, fW, fX, fY int32
	var c2, c3 int64
	D = 0
	c4 = m.G1
	if c4 == 2 {
		goto i
	}
	d = l0
	af = l1
	e = l2
	h = l3
	bJ = D
	bK = D
	ay = D
	bL = D
	bM = D
	a8 = D
	bN = D
	ag = D
	a9 = D
	az = D
	bO = D
	ah = D
j:
	dp = m.G1
	if dp == 2 {
		goto k
	}
	o = D
l:
	dw = m.G1
	if dw == 0 {
		goto m
	}
	aA = bJ
	ba = bK
	f = bL
	S = bM
	ai = bN
	aB = bO
n:
	dA = m.G1
	bR = 0
	if base.B2i32(dA == bR)|base.B2i32(o == bR) != 0 {
		goto o
	}
	j = a9
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	aD = aA
	bc = ba
	bd = a8
r:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	c = bd
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	aE = aD
	be = bc
	bf = ay
	l = az
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	b0 = ai
x:
	G = af
	b1 = aE
	bg = be
	aF = bf
	g = S
	E = b0
	aG = ag
	aH = ah
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto z
	}
	aI = b1
	bi = bg
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	i = aI
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	aJ = bi
	T = aF
	J = aG
	F = aH
E:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	d1 = m.G1
	if d1 == 0 {
		goto H
	}
	aj = aJ
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	aK = aj
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
	U = aK
M:
	ea = m.G1
	if ea == 0 {
		goto N
	}
	aL = U
O:
	eb = m.G1
	if eb != 0 {
		goto P
	}
	ak = f + 32
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
	aM = aL
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	cj = aM
U:
	bk = cj
	bl = ak
	bm = J
g:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aN = bk
	aO = bl
	aP = bm
W:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 6) != 0 {
		goto X
	}
	al = aN
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	O = al
	bo = aO
	am = aP
aa:
	ep = m.G1
	if ep == 0 {
		goto ab
	}
	aQ = G
	aR = bo
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 7) != 0 {
		goto ad
	}
ae:
	ff = m.G1
	if ff == 0 {
		a7 = aR
		goto b
	}
	ap = aQ
	cx = aR
af:
	fg = m.G1
	if fg != 0 {
		goto ag
	}
	aq = 0
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(o == 8) != 0 {
		goto ai
	}
	bz = i
aj:
	fk = m.G1
	if fk == 0 {
		goto ak
	}
	cA = bz
	cB = g
	cC = E
al:
	L = ap
	cD = cA
	V = O
	W = aq
	ar = cB
	X = cC
	Y = am
	Z = F
am:
	fl = m.G1
	if fl == 0 {
		goto an
	}
	as = cD
ao:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(o == 9) != 0 {
		goto ap
	}
aq:
	fp = m.G1
	if fp == 0 {
		goto ar
	}
	aW = h
	aX = as
as:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 10) != 0 {
		goto at
	}
	aa = aX
au:
	fw = m.G1
	if fw == 0 {
		goto av
	}
	Q = L
	at = aW
	cK = aa
	cL = V
	au = W
	N = ar
	ab = X
	av = Y
	aw = Z
aw:
	fx = m.G1
	if fx == 0 {
		goto ax
	}
	ac = cK
	ad = cL
ay:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(o == 11) != 0 {
		goto az
	}
aA:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 12) != 0 {
		goto aB
	}
	aY = at
aC:
	fE = m.G1
	if aY != 0 {
		goto aD
	}
	cM = 1
aE:
	if cM == 0 {
		ax = Q
		aZ = aY
		a0 = ac
		a1 = ad
		a2 = au
		a3 = N
		a4 = ab
		a5 = av
		a6 = aw
		goto c
	}
	cN = Q
	cO = aY
	cP = ac
	cQ = ad
	cR = au
	cS = N
	cT = ab
	cU = av
	cV = aw
aF:
	fF = m.G1
	if fF == 0 {
		goto aG
	}
	ax = cN
	aZ = cO
	a0 = cP
	a1 = cQ
	a2 = cR
	a3 = cS
	a4 = cT
	a5 = cU
	a6 = cV
c:
	fG = m.G1
	if fG == 0 {
		goto aH
	}
	bE = e
	bF = a0
	bG = a2
	bH = a3
aI:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(o == 13) != 0 {
		goto aJ
	}
	ae = bF
aK:
	fL = m.G1
	if fL == 0 {
		goto aL
	}
aM:
	a7 = bG
b:
	fP = m.G1
	if fP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + -64
	c8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	da = *(*int32)(unsafe.Add(a, uint32(k)+8))
	db = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	de = *(*int32)(unsafe.Add(a, uint32(k)+24))
	df = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+36))
	di = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+60))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = c9
	af = do
	e = da
	h = db
	bJ = dc
	bK = dd
	ay = de
	bL = df
	bM = dg
	a8 = dh
	bN = di
	ag = dj
	a9 = dk
	az = dl
	bO = dm
	ah = dn
	goto j
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = C
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = B
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - -64
	m.StepsLeft = b
	return 0
k:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	o = dv
	goto l
m:
	dx = m.G0
	R = dx - 48
	m.G0 = R
	dy = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bQ = R + 32
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = bQ
	aA = dz
	ba = bQ
	f = R
	S = dy
	ai = bP
	aB = e + 4
	goto n
o:
	m.StepsLeft = b - 1
	dB = Fn6872(m, d, aA, aB, 16874506)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		p = af
		q = e
		r = h
		s = aA
		t = ba
		u = ay
		v = S
		w = a8
		x = ai
		y = ag
		z = a9
		A = az
		B = ah
		C = 0
		goto a
	}
	j = dB
	goto p
q:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aC
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = f + 32
	dE = base.B2i32(bb&16 == aC)
	if bb&16 == aC {
		goto aO
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bS = dF
aP:
	aD = bS + 44
	bc = dE
	bd = bb
	goto r
aO:
	bS = aC
	goto aP
s:
	m.StepsLeft = b - 1
	dH = Fn6676(m, aD, 36)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dI = m.G1
	if dI == bT {
		p = af
		q = e
		r = h
		s = aD
		t = bc
		u = ay
		v = S
		w = bd
		x = ai
		y = ag
		z = j
		A = az
		B = ah
		C = bT
		goto a
	}
	c = dH
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	bU = d + 8
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = dK + 68
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX
	c2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = c2
	*(*int64)(unsafe.Add(a, uint32(c+16))) = c2
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bW
	bY = c + 32
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dL & 192
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(bZ)
	aE = base.B2i32(S == 0)
	be = bZ
	bf = bX
	l = bU
	goto v
w:
	if aE != 0 {
		L = af
		cD = aE
		V = be
		W = bf
		ar = S
		X = ai
		Y = ag
		Z = ah
		goto am
	}
	b0 = 0
	goto x
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	dO = base.B2i32(b2&32512 != 1792)
	if b2&32512 != 1792 {
		Q = G
		at = h
		cK = dO
		cL = bg
		au = aF
		N = g
		ab = E
		av = aG
		aw = aH
		goto aw
	}
	bh = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dP = base.B2i32(b3&16 == bh)
	if b3&16 == bh {
		goto aQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	b4 = dQ
aR:
	aI = b4 + 44
	bi = dP
	goto A
aQ:
	b4 = bh
	goto aR
B:
	m.StepsLeft = b - 1
	dS = Fn6676(m, aI, 36)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		p = G
		q = e
		r = h
		s = aI
		t = bi
		u = aF
		v = g
		w = c
		x = E
		y = aG
		z = j
		A = l
		B = aH
		C = 2
		goto a
	}
	i = dS
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = 1
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = dV + 68
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	b7 = 32
	b8 = i + b7
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dX = dW & 192
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(dX)
	c3 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(i+24))) = c3
	*(*int64)(unsafe.Add(a, uint32(i+16))) = c3
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b6
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b9
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = i
	ca = g + 28
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb != 0 {
		goto aS
	}
	bj = g
aT:
	dY = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	aJ = ca
	T = dY
	J = f + b7
	F = bj + 4
	goto E
aS:
	bj = cb
	goto aT
F:
	m.StepsLeft = b - 1
	Fn6873(m, d, J, F, T, E, 16847810, j)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aJ
		u = T
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 3
		goto a
	}
	goto G
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aj = d2
	goto I
J:
	if aj != 0 {
		aL = aj
		goto O
	}
	if h != 0 {
		bk = aj
		bl = T
		bm = J
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(d4 - -64)))
	if cc != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+36)))
	cd = d6
aV:
	aK = cd
	goto K
aU:
	cd = cc
	goto aV
L:
	ce = 0
	m.StepsLeft = b - 1
	d8 = Fn6672(m, d, aK, -1, 14, ce, ce)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aK
		u = T
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 4
		goto a
	}
	U = d8
	goto M
N:
	cf = U + 8
	cg = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = cg + 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = U
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	bk = U
	bl = ch
	bm = cf
	goto g
P:
	ak = T
	goto Q
R:
	m.StepsLeft = b - 1
	ed = Fn6682(m, d, ak, aL, h)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = G
		q = e
		r = h
		s = i
		t = aL
		u = ak
		v = g
		w = c
		x = E
		y = J
		z = j
		A = l
		B = F
		C = 5
		goto a
	}
	aM = ed
	goto S
T:
	ci = base.B2i32(aM == 0)
	if aM == 0 {
		cN = G
		cO = h
		cP = i
		cQ = ci
		cR = ak
		cS = g
		cT = E
		cU = J
		cV = F
		goto aF
	}
	cj = ci
	goto U
V:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	aN = eh >> 15
	aO = ei
	aP = f + 16
	goto W
X:
	ck = 1
	m.StepsLeft = b - 1
	ek = Fn6675(m, d, aN, aO, 23, ck, aP)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == ck {
		p = G
		q = e
		r = h
		s = i
		t = aN
		u = aO
		v = g
		w = c
		x = E
		y = aP
		z = j
		A = l
		B = F
		C = 6
		goto a
	}
	al = ek
	goto Y
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = cl
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = al
	bn = c + 28
	en = *(*int32)(unsafe.Add(a, uint32(bn)))
	cm = en + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cm
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = al
	eo = *(*int32)(unsafe.Add(a, uint32(g+24)))
	O = eo
	bo = bn
	am = cm
	goto aa
ab:
	if O != 0 {
		ap = G
		cx = bo
		goto af
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = eq >> 15
	aR = 0
	goto ac
ad:
	P = 0
	es = m.G1
	if es == 2 {
		goto aW
	}
	an = d
	aS = aQ
	bp = 16952788
	ao = P
	cn = P
	co = P
	cp = P
	cq = P
	cr = P
aX:
	eG = m.G1
	if eG == 2 {
		goto aY
	}
	aT = P
aZ:
	eN = m.G1
	if eN == 0 {
		goto a0
	}
	bs = cn
	bt = co
	aU = cp
	bu = cq
	bv = cr
a1:
	eR = m.G1
	cu = 0
	if base.B2i32(eR == cu)|base.B2i32(aT == cu) != 0 {
		goto a2
	}
	K = ao
a3:
	eU = m.G1
	if eU == 0 {
		goto a4
	}
	aV = aS
a5:
	eW = m.G1
	if eW == 0 {
		goto a6
	}
a7:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aT == 1) != 0 {
		goto a8
	}
d:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aT == 2) != 0 {
		goto a9
	}
ba:
	e1 = m.G1
	if e1 == 0 {
		goto e
	}
bb:
	e2 = m.G1
	if e2 == 0 {
		goto bc
	}
e:
	e4 = m.G1
	if e4 == 0 {
		goto bd
	}
h:
	fe = m.G1
	if fe == 1 {
		p = aQ
		q = e
		r = h
		s = i
		t = O
		u = aR
		v = g
		w = c
		x = E
		y = am
		z = j
		A = l
		B = F
		C = 7
		goto a
	}
	goto ae
aW:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(H)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = ex
	aS = eF
	bp = ey
	ao = ez
	cn = eA
	co = eB
	cp = eC
	cq = eD
	cr = eE
	goto aX
f:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = by
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = bu
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = bv
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 36
	goto h
aY:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aT = eM
	goto aZ
a0:
	eO = m.G0
	bq = eO - 16
	m.G0 = bq
	cs = an + 8
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	br = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.StepsLeft = b - 1
	eQ = Fn7048(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ao
	if br != 6 {
		goto be
	}
	ct = 0
bf:
	bs = br
	bt = bq
	aU = cs
	bu = ct
	bv = eQ
	goto a1
be:
	ct = br
	goto bf
a2:
	cv = 0
	m.StepsLeft = b - 1
	eS = Fn4978(m, bu, bv, aS, -1, cv, bp, ao)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bw = aS
		bx = ao
		by = cv
		goto f
	}
	K = eS
	goto a3
a4:
	switch bs {
	case 0:
		goto bb
	default:
		goto e
	case 2:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = K
	aV = base.B2i32(K == 0)
	goto a5
a6:
	if aV != 0 {
		goto d
	}
	if K&3 != 0 {
		goto d
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5546(m, an, K)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eY = m.G1
	if eY == cw {
		bw = aV
		bx = K
		by = cw
		goto f
	}
	goto d
a9:
	m.StepsLeft = b - 1
	Fn5208(m, K)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bw = aV
		bx = K
		by = 2
		goto f
	}
	goto ba
bc:
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 6
	goto e
bd:
	m.G0 = bt + 16
	goto h
ag:
	aq = cx
	goto ah
ai:
	cy = 1
	m.StepsLeft = b - 1
	fi = Fn6874(m, d, ap, O, i, cy, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cy {
		p = ap
		q = e
		r = h
		s = i
		t = O
		u = aq
		v = g
		w = c
		x = E
		y = am
		z = j
		A = l
		B = F
		C = 8
		goto a
	}
	bz = fi
	goto aj
ak:
	if bz == 0 {
		a7 = aq
		goto b
	}
	cz = E + 1
	bA = g + 32
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB != 0 {
		G = ap
		b1 = bA
		bg = O
		aF = aq
		g = bB
		E = cz
		aG = am
		aH = F
		goto y
	}
	cA = bA
	cB = bB
	cC = cz
	goto al
an:
	fm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	as = fm
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6873(m, d, L, aB, as, X, 16873712, j)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		p = L
		q = e
		r = h
		s = as
		t = V
		u = W
		v = ar
		w = c
		x = X
		y = Y
		z = j
		A = l
		B = Z
		C = 9
		goto a
	}
	goto aq
ar:
	if h != 0 {
		ax = L
		aZ = h
		a0 = as
		a1 = V
		a2 = W
		a3 = ar
		a4 = X
		a5 = Y
		a6 = Z
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cE = fq - -64
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cF != 0 {
		goto bg
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cG = fr + 36
	fs = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = cG
	cI = fs
bh:
	aW = cH
	aX = cI
	goto as
bg:
	cH = cE
	cI = cF
	goto bh
at:
	cJ = 0
	m.StepsLeft = b - 1
	fu = Fn6672(m, d, aX, -1, 14, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		p = L
		q = e
		r = aW
		s = aX
		t = V
		u = W
		v = ar
		w = c
		x = X
		y = Y
		z = j
		A = l
		B = Z
		C = 10
		goto a
	}
	aa = fu
	goto au
av:
	bC = L + 12
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bD
	*(*int32)(unsafe.Add(a, uint32(bC))) = aa
	*(*int32)(unsafe.Add(a, uint32(bD+4))) = aa
	ax = L
	aZ = aW
	a0 = aa
	a1 = V
	a2 = W
	a3 = bC
	a4 = bD
	a5 = Y
	a6 = Z
	goto c
ax:
	fy = *(*int32)(unsafe.Add(a, uint32(N+20)))
	ac = N + 4
	ad = fy
	goto ay
az:
	m.StepsLeft = b - 1
	Fn6873(m, d, Q, ac, ad, ab, 16873712, j)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		p = Q
		q = e
		r = at
		s = ac
		t = ad
		u = au
		v = N
		w = c
		x = ab
		y = av
		z = j
		A = l
		B = aw
		C = 11
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	fC = Fn6682(m, d, Q, N, at)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		p = Q
		q = e
		r = at
		s = ac
		t = ad
		u = au
		v = N
		w = c
		x = ab
		y = av
		z = j
		A = l
		B = aw
		C = 12
		goto a
	}
	aY = fC
	goto aC
aD:
	cM = fE
	goto aE
aG:
	a7 = 0
	goto b
aH:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	fH = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bE = cW >> 15
	bF = cW
	bG = 1
	bH = fH
	goto aI
aJ:
	cX = 1
	m.StepsLeft = b - 1
	fJ = Fn6675(m, d, bE, bH, 23, cX, f)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == cX {
		p = ax
		q = bE
		r = aZ
		s = bF
		t = a1
		u = bG
		v = bH
		w = c
		x = a4
		y = a5
		z = j
		A = l
		B = a6
		C = 13
		goto a
	}
	ae = fJ
	goto aK
aL:
	cY = ax + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = cZ
	c0 = c + 28
	fM = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fM + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c1 != 0 {
		goto bi
	}
	bI = ae
bj:
	*(*int32)(unsafe.Add(a, uint32(bI+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bI
	*(*int32)(unsafe.Add(a, uint32(cY))) = c
	goto aM
bi:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = c1
	fN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(fN+8))) = ae
	fO = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bI = fO
	goto bj
aN:
	m.G0 = f + 48
	m.StepsLeft = b
	return a7
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cq, cr, cs, ct, cu, t, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, c, f, d, K, h, a8, a9, aw, ax, w, ba, cG, cH, cI int32
	var cJ, cK, cL, cM, g, cN, cO, bb, cP, cQ, ay, P, az, u, cR, bc int32
	var cS, cT, e, cU, cV, bd, be, bf, aA, cW, cX, Q, aB, R, cY, aC int32
	var bg, cZ, bh, L, S, A, c0, bi, bj, c1, c2, c3, T, c4, bk, c5 int32
	var c6, bl, U, aD, c7, c8, c9, y, da, db, bm, bn, bo, aE, dc, bp int32
	var bq, br, bs, bt, B, bu, bv, dd, de, df, V, W, X, dg, bw, dh int32
	var di, N, dj, bx, aF, aG, dk, by, aH, aI, Y, Z, dl, dm, dn, aJ int32
	var aa, aK, do, dp, dq, z, dr, ds, bz, bA, bB, aL, dt, bC, bD, bE int32
	var bF, bG, i, bH, ab, du, bI, dv, aM, C, dw, dx, bJ, dy, dz, bK int32
	var ac, dA, bL, dB, dC, D, dD, bM, aN, bN, bO, dE, ad, dF, dG, dH int32
	var ae, dI, dJ, bP, aO, aP, af, dK, dL, dM, ag, ah, dN, bQ, dO, dP int32
	var O, dQ, bR, aQ, bS, bT, bU, bV, bW, bX, dR, dS, bY, dT, bZ, b0 int32
	var ai, aj, ak, E, dU, b1, dV, dW, F, dX, aR, b2, aS, dY, aT, al int32
	var dZ, d0, d1, am, an, d2, b3, b4, d3, d4, G, d5, b5, ao, ap, b6 int32
	var aU, aV, d6, b7, b8, d7, b9, d8, ca, cb, aW, aX, H, aq, ar, aY int32
	var d9, cc, ea, eb, I, ec, cd, ce, aZ, as, at, J, cf, ed, a0, cg int32
	var ch, ci, a1, a2, au, a3, a4, cj, ee, ef, eg, ck, eh, ei, cl, a5 int32
	var a6, av, ej, cm, a7, ek, j, k, l, n, o, p, q, r, s, el int32
	var em, en, eo, ep, eq, v, er, es, et int32
	var cn, co, cp int64
	x = 0
	cq = m.G1
	if cq == 2 {
		goto e
	}
	c = l0
	f = l1
	d = l2
	K = l3
	h = l4
	a8 = x
	a9 = x
	aw = x
	ax = x
	w = x
	ba = x
f:
	cG = m.G1
	if cG == 2 {
		goto g
	}
	g = x
h:
	cN = m.G1
	if cN == 0 {
		goto i
	}
	P = a8
	az = a9
	u = ba
j:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(g == bc) != 0 {
		goto k
	}
	e = ax
l:
	cU = m.G1
	if cU == 0 {
		goto m
	}
	Q = P
	aB = az
	R = aw
n:
	cY = m.G1
	if cY == 0 {
		goto o
	}
	L = Q
	S = aB
	A = R
p:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	c2 = m.G1
	if c2 == 0 {
		goto s
	}
	T = S
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	U = L
	aD = T
v:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	y = aD
x:
	da = m.G1
	if da == 0 {
		goto y
	}
	bq = U
	br = A
	bs = w
z:
	bt = bq
	B = y
	bu = br
	bv = bs
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	V = bt
	W = bu
	X = bv
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	N = V
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	aH = N
	aI = B
	Y = W
	Z = X
b:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	aa = aH
	aK = aI
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	z = aK
J:
	dr = m.G1
	if dr == 0 {
		goto K
	}
	bD = aa
	bE = Y
	bF = Z
L:
	bG = bD
	i = z
	bH = bE
	ab = bF
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	aM = bG
	C = bH
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	ac = aM
Q:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	D = ac
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	bO = D
U:
	dE = m.G1
	if dE != 0 {
		goto V
	}
	ad = 0
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
	ae = C
Y:
	dI = m.G1
	if dI == 0 {
		goto Z
	}
	bP = ae
aa:
	aO = ad
	aP = bP
	af = ab
ab:
	dK = m.G1
	if dK == 0 {
		goto ac
	}
	ag = aO
	ah = aP
ad:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
	O = ag
af:
	dQ = m.G1
	if dQ == 0 {
		goto ag
	}
	bT = ah
	bU = af
ah:
	bV = O
	bW = bT
	bX = bU
ai:
	dR = m.G1
	if dR == 0 {
		goto aj
	}
	ai = h
	aj = bV
	ak = bW
	E = bX
ak:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
	F = aj
am:
	dX = m.G1
	if dX == 0 {
		goto an
	}
	aT = ai
	al = ak
ao:
	dZ = m.G1
	if dZ == 0 {
		goto ap
	}
	am = aT
	an = F
aq:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	G = an
as:
	d5 = m.G1
	if d5 == 0 {
		goto at
	}
	aW = f
	aX = d
	H = am
	aq = G
	ar = i
	aY = al
au:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	I = ar
aw:
	ec = m.G1
	if ec == 0 {
		goto ax
	}
	ce = aW
	aZ = aX
	as = H
	at = aq
	J = I
	cf = aY
ay:
	ed = m.G1
	if ed == 0 {
		goto az
	}
	ch = aZ
	ci = at
aA:
	a1 = ce
	a2 = ch
	au = as
	a3 = ci
	a4 = J
	cj = cf
aB:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 11) != 0 {
		goto aC
	}
	ck = c
aD:
	eh = m.G1
	if eh == 0 {
		goto aE
	}
	cl = a4
aF:
	a5 = au
	a6 = a3
	av = cl
c:
	ej = m.G1
	if ej == 0 {
		goto aG
	}
	cm = a6
aH:
	a7 = cm
d:
	ek = m.G1
	if ek == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 44
	cu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cv
	f = cF
	d = cw
	K = cx
	h = cy
	a8 = cz
	a9 = cA
	aw = cB
	ax = cC
	w = cD
	ba = cE
	goto f
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = u
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 44
	m.StepsLeft = b
	return 0
g:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	g = cM
	goto h
i:
	cO = m.G0
	bb = cO - 32
	m.G0 = bb
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cP&16 != 0 {
		goto aJ
	}
	ay = 0
aK:
	P = ay + 44
	az = ay
	u = bb
	goto j
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ay = cQ
	goto aK
k:
	m.StepsLeft = b - 1
	cS = Fn6676(m, P, 36)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = f
		k = d
		l = h
		n = P
		o = az
		p = aw
		q = ax
		r = w
		s = 0
		goto a
	}
	e = cS
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bd = cV + 68
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	cn = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = cn
	*(*int64)(unsafe.Add(a, uint32(e+16))) = cn
	*(*int32)(unsafe.Add(a, uint32(e+12))) = be
	aA = e + 32
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cX = cW & 192
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cX)
	Q = base.B2i32(h != 34)
	aB = aA
	R = bf
	goto n
o:
	if Q != 0 {
		aH = Q
		aI = aB
		Y = R
		Z = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	cZ = base.B2i32(bg&32512 == 13056)
	if bg&32512 == 13056 {
		aH = cZ
		aI = aC
		Y = R
		Z = w
		goto b
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = e
	L = bh
	S = aC
	A = u + 24
	goto p
q:
	bi = 0
	m.StepsLeft = b - 1
	Fn6883(m, c, f, S, A, bi, bi)
	a = m.M
	b = m.StepsLeft
	bj = 1
	c1 = m.G1
	if c1 == bj {
		j = f
		k = d
		l = h
		n = L
		o = S
		p = A
		q = e
		r = w
		s = bj
		goto a
	}
	goto r
s:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	T = c3
	goto t
u:
	if T != 0 {
		bt = L
		B = T
		bu = A
		bv = w
		goto A
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c5 = base.B2i32(bk&16 == 0)
	if bk&16 == 0 {
		goto aL
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bl = c6
aM:
	U = bl + 44
	aD = c5
	goto v
aL:
	bl = L
	goto aM
w:
	m.StepsLeft = b - 1
	c8 = Fn6676(m, U, 36)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = f
		k = d
		l = h
		n = U
		o = aD
		p = A
		q = e
		r = w
		s = 2
		goto a
	}
	y = c8
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(y))) = 1
	db = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bm = db + 68
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	co = 4294967295
	*(*int64)(unsafe.Add(a, uint32(y+24))) = co
	*(*int64)(unsafe.Add(a, uint32(y+16))) = co
	*(*int32)(unsafe.Add(a, uint32(y+12))) = bn
	aE = y + 32
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bp = dc & 192
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bp)
	bq = aE
	br = bp
	bs = bo
	goto z
B:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	df = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = B
	V = de >> 15
	W = df
	X = u + 16
	goto C
D:
	bw = 1
	m.StepsLeft = b - 1
	dh = Fn6675(m, c, V, W, 15, bw, X)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == bw {
		j = f
		k = d
		l = h
		n = V
		o = B
		p = W
		q = e
		r = X
		s = 3
		goto a
	}
	N = dh
	goto E
F:
	bx = f + 12
	aF = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(bx))) = N
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = N
	aG = B + 28
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	by = dk + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = by
	bG = aG
	i = B
	bH = by
	ab = aF
	goto M
G:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dm&16 != 0 {
		goto aN
	}
	aJ = 0
aO:
	aa = aJ + 44
	aK = aJ
	goto H
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aJ = dn
	goto aO
I:
	m.StepsLeft = b - 1
	dp = Fn6676(m, aa, 36)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = f
		k = d
		l = h
		n = aa
		o = aK
		p = Y
		q = e
		r = Z
		s = 4
		goto a
	}
	z = dp
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bz = ds + 68
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB
	cp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(z+24))) = cp
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(z+12))) = bA
	aL = z + 32
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	bC = dt & 192
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bC)
	bD = aL
	bE = bC
	bF = bB
	goto L
N:
	bI = d + 24
	dv = *(*int32)(unsafe.Add(a, uint32(bI)))
	aM = bI
	C = dv
	goto O
P:
	if C != 0 {
		bO = aM
		goto U
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dx - -64)))
	if bJ != 0 {
		goto aP
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+36)))
	bK = dz
aQ:
	ac = bK
	goto Q
aP:
	bK = bJ
	goto aQ
R:
	bL = 0
	m.StepsLeft = b - 1
	dB = Fn6672(m, c, ac, -1, 14, bL, bL)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = f
		k = d
		l = h
		n = ac
		o = i
		p = C
		q = e
		r = ab
		s = 5
		goto a
	}
	D = dB
	goto S
T:
	bM = f + 12
	aN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(bM))) = D
	bN = aN + 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = D
	aO = D
	aP = bN
	af = aN
	goto ab
V:
	ad = bO
	goto W
X:
	m.StepsLeft = b - 1
	dG = Fn6682(m, c, f, C, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		j = f
		k = d
		l = h
		n = ad
		o = i
		p = C
		q = e
		r = ab
		s = 6
		goto a
	}
	ae = dG
	goto Y
Z:
	dJ = base.B2i32(ae == 0)
	if ae == 0 {
		a7 = ad
		goto d
	}
	bP = dJ
	goto aa
ac:
	if K != 0 {
		bV = aO
		bW = aP
		bX = af
		goto ai
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = dM >> 15
	ah = dL
	goto ad
ae:
	bQ = 0
	m.StepsLeft = b - 1
	dO = Fn6672(m, c, ag, ah, 18, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = f
		k = d
		l = h
		n = ag
		o = i
		p = ah
		q = e
		r = af
		s = 7
		goto a
	}
	O = dO
	goto af
ag:
	bR = f + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bR))) = O
	bS = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = O
	bT = bS
	bU = aQ
	goto ah
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = d + 20
	dT = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	bZ = 15
	if h == 33 {
		goto aR
	}
	b0 = 21
aS:
	ai = b0
	aj = dS >> (uint(bZ) % 32)
	ak = dT
	E = bY
	goto ak
aR:
	b0 = bZ
	goto aS
al:
	b1 = 1
	m.StepsLeft = b - 1
	dV = Fn6675(m, c, aj, ak, ai, b1, u)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == b1 {
		j = f
		k = d
		l = ai
		n = aj
		o = i
		p = ak
		q = e
		r = E
		s = 8
		goto a
	}
	F = dV
	goto am
an:
	aR = f + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = F
	aS = e + 28
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY + 1
	aT = aR
	al = aS
	goto ao
ap:
	if K != 0 {
		ce = f
		aZ = d
		as = aT
		at = F
		J = i
		cf = al
		goto ay
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	am = d1 >> 15
	an = d0
	goto aq
ar:
	b3 = 9
	b4 = 0
	m.StepsLeft = b - 1
	d3 = Fn6672(m, c, am, an, b3, b4, b4)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = f
		k = d
		l = am
		n = an
		o = i
		p = al
		q = e
		r = E
		s = b3
		goto a
	}
	G = d3
	goto as
at:
	b5 = 8
	ao = f + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(G+b5))) = ap
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(ap+b6))) = G
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(i+b5))) = G
	aU = G + b6
	*(*int32)(unsafe.Add(a, uint32(aU))) = i
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aV != 0 {
		a1 = f
		a2 = aV
		au = ao
		a3 = aU
		a4 = i
		cj = ap
		goto aB
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b7 = d6 - -64
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != 0 {
		goto aT
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b9 = d7 + 36
	d8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = b9
	cb = d8
aU:
	aW = ca
	aX = aV
	H = ao
	aq = aU
	ar = cb
	aY = ap
	goto au
aT:
	ca = b7
	cb = b8
	goto aU
av:
	cc = 0
	m.StepsLeft = b - 1
	ea = Fn6672(m, c, ar, -1, 14, cc, cc)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aW
		k = aX
		l = H
		n = aq
		o = ar
		p = aY
		q = e
		r = E
		s = 10
		goto a
	}
	I = ea
	goto aw
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(cd+4))) = I
	a5 = H
	a6 = aq
	av = I
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(at+4))) = J
	*(*int32)(unsafe.Add(a, uint32(J+8))) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cg = base.B2i32(a0 == 0)
	if a0 == 0 {
		a5 = as
		a6 = cg
		av = J
		goto c
	}
	ch = a0
	ci = cg
	goto aA
aC:
	m.StepsLeft = b - 1
	ef = Fn6682(m, c, a1, a2, K)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = a1
		k = a2
		l = au
		n = a3
		o = a4
		p = cj
		q = e
		r = E
		s = 11
		goto a
	}
	ck = ef
	goto aD
aE:
	if ck != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(au)))
		cl = ei
		goto aF
	}
	a7 = 0
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(a5))) = e
	*(*int32)(unsafe.Add(a, uint32(av+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = av
	cm = 1
	goto aH
aI:
	m.G0 = u + 32
	m.StepsLeft = b
	return a7
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bE, bF, bG, bH, bI, x, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, g, H, d, B, y, w, aR, aS, aT, aC, aD, U, bV int32
	var bW, bX, bY, bZ, b0, b1, i, b2, b3, aU, aE, aV, b4, b5, aW, aF int32
	var V, h, b6, aX, b7, b8, f, b9, ca, aY, aZ, a0, cb, cc, cd, a1 int32
	var a2, ce, W, X, e, cf, a3, cg, a4, ch, I, ci, aG, a5, cj, ck int32
	var Y, Z, b, aa, cl, a6, cm, cn, J, co, a7, a8, cp, cq, cr, ab int32
	var ac, v, cs, a9, ct, cu, K, cv, ba, cw, cx, ad, ae, af, cy, bb int32
	var cz, cA, L, cB, bc, cC, cD, ag, ah, ai, cE, bd, cF, cG, C, cH int32
	var be, cI, cJ, aj, ak, cK, bf, cL, cM, D, cN, bg, cO, cP, al, am int32
	var cQ, aH, bh, cR, cS, N, cT, bi, cU, cV, an, ao, ap, cW, bj, cX int32
	var cY, E, cZ, aI, c0, c1, aq, ar, aJ, c2, bk, bl, bm, c3, c4, O int32
	var c5, bn, c6, bo, bp, as, at, aK, F, au, c7, bq, c8, c9, P, da int32
	var br, db, bs, av, Q, aL, aw, dc, bt, dd, de, R, df, bu, dg, bv int32
	var ax, ay, az, dh, bw, di, dj, G, dk, aM, dl, dm, aA, aB, aN, dn int32
	var bx, do, dp, S, dq, aO, dr, ds, aP, aQ, by, dt, bz, du, dv, T int32
	var dw, bA, bB, bC, j, k, l, n, o, p, q, r, s, t, u, dx int32
	var dy, dz, dA, dB, dC, z, dD, dE, dF int32
	var bD int64
	A = 0
	bE = m.G1
	if bE == 2 {
		goto b
	}
	g = l0
	H = l1
	d = l2
	B = l3
	y = l4
	w = l5
	aR = A
	aS = A
	aT = A
	aC = A
	aD = A
	U = A
c:
	bV = m.G1
	if bV == 2 {
		goto d
	}
	i = A
e:
	b2 = m.G1
	if b2 == 0 {
		goto f
	}
	aF = aR
	V = aS
	h = aT
g:
	b6 = m.G1
	aX = 0
	if base.B2i32(b6 == aX)|base.B2i32(i == aX) != 0 {
		goto h
	}
	f = aD
i:
	b9 = m.G1
	if b9 == 0 {
		goto j
	}
	W = aF
	X = V
	e = aC
k:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	I = W
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	Y = H
	Z = I
	b = X
	aa = U
o:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
	J = Z
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	ab = Y
	ac = J
	v = aa
s:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	K = ac
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	ad = ab
	ae = B
	af = K
w:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	L = af
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	ag = ad
	ah = ae
	ai = L
A:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 5) != 0 {
		goto B
	}
	C = ai
C:
	cH = m.G1
	if cH == 0 {
		goto D
	}
	aj = ag
	ak = ah
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 6) != 0 {
		goto F
	}
	D = C
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	al = aj
	am = ak
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 7) != 0 {
		goto J
	}
	N = D
K:
	cT = m.G1
	if cT == 0 {
		goto L
	}
	an = al
	ao = am
	ap = N
M:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 8) != 0 {
		goto N
	}
	E = ap
O:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	aq = an
	ar = ao
	aJ = y
Q:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 9) != 0 {
		goto R
	}
	O = E
S:
	c5 = m.G1
	if c5 == 0 {
		goto T
	}
	as = aq
	at = ar
	aK = aJ
	F = w
	au = O
U:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 10) != 0 {
		goto V
	}
	P = au
W:
	da = m.G1
	if da == 0 {
		goto X
	}
	av = as
	Q = at
	aL = aK
	aw = P
Y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(i == 11) != 0 {
		goto Z
	}
	R = aw
aa:
	df = m.G1
	if df == 0 {
		goto ab
	}
	ax = av
	ay = aL
	az = R
ac:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 12) != 0 {
		goto ad
	}
	G = az
ae:
	dk = m.G1
	if dk == 0 {
		goto af
	}
	aA = ax
	aB = Q
	aN = F
ag:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 13) != 0 {
		goto ah
	}
	S = G
ai:
	dq = m.G1
	if dq == 0 {
		goto aj
	}
	aP = aA
	aQ = d
	by = aN
ak:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 14) != 0 {
		goto al
	}
	T = g
am:
	dw = m.G1
	if dw == 0 {
		goto an
	}
ao:
	m.StepsLeft = c
	return
b:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 48
	bI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g = bJ
	H = bU
	d = bK
	B = bL
	y = bM
	w = bN
	aR = bO
	aS = bP
	aT = bQ
	aC = bR
	aD = bS
	U = bT
	goto c
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = u
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = t
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 48
	m.StepsLeft = c
	return
d:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	i = b1
	goto e
f:
	b3 = m.G0
	aU = b3 - 128
	m.G0 = aU
	aE = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b4 = base.B2i32(aV&16 == aE)
	if aV&16 == aE {
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aW = b5
aq:
	aF = b4
	V = aW + 44
	h = aU
	goto g
ap:
	aW = aE
	goto aq
h:
	m.StepsLeft = c - 1
	b7 = Fn6676(m, V, 36)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = H
		k = d
		l = B
		n = y
		o = w
		p = aF
		q = V
		r = aC
		s = aD
		t = U
		u = 0
		goto a
	}
	f = b7
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	ca = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aY = ca + 68
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	bD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = bD
	*(*int64)(unsafe.Add(a, uint32(f+16))) = bD
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aZ
	a0 = f + 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cc = cb & 192
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cc)
	if d != 0 {
		goto ar
	}
	a1 = -1
as:
	a2 = d + 20
	ce = *(*int32)(unsafe.Add(a, uint32(a2)))
	W = ce
	X = a1
	e = a2
	goto k
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = cd >> 15
	goto as
l:
	a3 = 0
	m.StepsLeft = c - 1
	cg = Fn6672(m, g, X, W, 18, a3, a3)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	ch = m.G1
	if ch == a4 {
		j = H
		k = d
		l = B
		n = y
		o = w
		p = W
		q = X
		r = e
		s = f
		t = U
		u = a4
		goto a
	}
	I = cg
	goto m
n:
	aG = H + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = I
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = f
	Y = ck >> 15
	Z = cj
	b = aG
	aa = h + 112
	goto o
p:
	a6 = 1
	m.StepsLeft = c - 1
	cm = Fn6675(m, g, Y, Z, 21, a6, aa)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == a6 {
		j = Y
		k = d
		l = B
		n = y
		o = w
		p = Z
		q = b
		r = e
		s = f
		t = aa
		u = 2
		goto a
	}
	J = cm
	goto q
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = J
	a8 = f + 28
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp + 1
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = 3
	ab = cr >> 15
	ac = cq
	v = h + 96
	goto s
t:
	a9 = 1
	m.StepsLeft = c - 1
	ct = Fn6675(m, g, ab, ac, 16, a9, v)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == a9 {
		j = ab
		k = d
		l = B
		n = y
		o = w
		p = ac
		q = b
		r = e
		s = f
		t = v
		u = 3
		goto a
	}
	K = ct
	goto u
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = K
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = B
	ad = cx >> 15
	ae = h + 80
	af = cw
	goto w
x:
	bb = 1
	m.StepsLeft = c - 1
	cz = Fn6675(m, g, ad, af, 7, bb, ae)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == bb {
		j = ad
		k = d
		l = ae
		n = y
		o = w
		p = af
		q = b
		r = e
		s = f
		t = v
		u = 4
		goto a
	}
	L = cz
	goto y
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(bc+4))) = L
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	ag = cD >> 15
	ah = h - -64
	ai = cC
	goto A
B:
	bd = 1
	m.StepsLeft = c - 1
	cF = Fn6675(m, g, ag, ai, 59, bd, ah)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == bd {
		j = ag
		k = d
		l = ah
		n = y
		o = w
		p = ai
		q = b
		r = e
		s = f
		t = v
		u = 5
		goto a
	}
	C = cF
	goto C
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = be
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(be+4))) = C
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = cJ >> 15
	ak = cI
	goto E
F:
	bf = 0
	m.StepsLeft = c - 1
	cL = Fn6672(m, g, aj, ak, 18, bf, bf)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = aj
		k = d
		l = ak
		n = y
		o = w
		p = C
		q = b
		r = e
		s = f
		t = v
		u = 6
		goto a
	}
	D = cL
	goto G
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = D
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	al = cP >> 15
	am = cO
	goto I
J:
	aH = 1
	bh = 0
	m.StepsLeft = c - 1
	cR = Fn6739(m, g, al, am, 3089, aH, bh, aH, bh)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == aH {
		j = al
		k = d
		l = am
		n = y
		o = w
		p = D
		q = b
		r = e
		s = f
		t = v
		u = 7
		goto a
	}
	N = cR
	goto K
L:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = bi
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = N
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = y
	an = cV >> 15
	ao = h + 48
	ap = cU
	goto M
N:
	bj = 1
	m.StepsLeft = c - 1
	cX = Fn6675(m, g, an, ap, 7, bj, ao)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == bj {
		j = an
		k = d
		l = ao
		n = y
		o = w
		p = ap
		q = b
		r = e
		s = f
		t = v
		u = 8
		goto a
	}
	E = cX
	goto O
P:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = E
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = c1 >> 15
	ar = c0
	aJ = aI
	goto Q
R:
	bk = 9
	bl = 0
	bm = 1
	m.StepsLeft = c - 1
	c3 = Fn6739(m, g, aq, ar, 173, bk, bl, bm, bl)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == bm {
		j = aq
		k = d
		l = ar
		n = aJ
		o = w
		p = E
		q = b
		r = e
		s = f
		t = v
		u = bk
		goto a
	}
	O = c3
	goto S
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = O
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = w << 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bp + 5
	as = bo >> 15
	at = h + 32
	aK = bo
	F = bp
	au = c6
	goto U
V:
	bq = 1
	m.StepsLeft = c - 1
	c8 = Fn6675(m, g, as, au, 60, bq, at)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == bq {
		j = as
		k = d
		l = at
		n = aK
		o = F
		p = au
		q = b
		r = e
		s = f
		t = v
		u = 10
		goto a
	}
	P = c8
	goto W
X:
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = br
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(br+4))) = P
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	av = bs >> 15
	Q = h + 16
	aL = bs
	aw = db
	goto Y
Z:
	bt = 1
	m.StepsLeft = c - 1
	dd = Fn6675(m, g, av, aw, 7, bt, Q)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == bt {
		j = av
		k = d
		l = Q
		n = aL
		o = F
		p = aw
		q = b
		r = e
		s = f
		t = v
		u = 11
		goto a
	}
	R = dd
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = R
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 9
	ax = bv >> 15
	ay = bv
	az = dg
	goto ac
ad:
	bw = 1
	m.StepsLeft = c - 1
	di = Fn6675(m, g, ax, az, 60, bw, h)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == bw {
		j = ax
		k = d
		l = Q
		n = ay
		o = F
		p = az
		q = b
		r = e
		s = f
		t = v
		u = 12
		goto a
	}
	G = di
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = G
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dm >> 15
	aB = dl
	aN = aM
	goto ag
ah:
	bx = 0
	m.StepsLeft = c - 1
	do = Fn6672(m, g, aA, aB, 9, bx, bx)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = aA
		k = d
		l = aB
		n = ay
		o = aN
		p = G
		q = b
		r = e
		s = f
		t = v
		u = 13
		goto a
	}
	S = do
	goto ai
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = S
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = dr >> 15
	aQ = ds
	by = aO
	goto ak
al:
	bz = 0
	m.StepsLeft = c - 1
	du = Fn6672(m, g, aP, aQ, 9, bz, bz)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		j = aP
		k = aQ
		l = aB
		n = ay
		o = by
		p = S
		q = b
		r = e
		s = f
		t = v
		u = 14
		goto a
	}
	T = du
	goto am
an:
	bA = 8
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(T+bA))) = bB
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(bB+bC))) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(f+bA))) = T
	*(*int32)(unsafe.Add(a, uint32(T+bC))) = f
	m.G0 = h + 128
	goto ao
}
func Fn7967(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ds, dt, du, dv, dw, al, dx, dy, dz, d, a9, ba, dA, dB, dC int32
	var dD, dE, dF, dG, am, dH, dI, bb, dJ, bc, z, bd, o, dK, f, dL int32
	var A, dM, B, dN, be, C, dO, an, j, bf, bg, bh, bi, ao, bj, bk int32
	var bl, ap, bm, bn, dP, p, q, bo, bp, aq, D, E, dQ, dR, dS, dT int32
	var ar, as, bq, br, bs, at, bt, dU, bu, bv, bw, e, au, i, dV, F int32
	var dW, G, dX, bx, H, dY, av, k, by, bz, bA, bB, aw, bC, bD, bE int32
	var ax, bF, bG, dZ, r, s, bH, bI, ay, I, J, d0, d1, d2, d3, az int32
	var aA, bJ, bK, bL, aB, bM, d4, bN, bO, bP, g, d5, K, d6, L, d7 int32
	var bQ, N, d8, aC, l, bR, bS, bT, bU, aD, bV, bW, bX, aE, bY, bZ int32
	var d9, t, u, b0, b1, aF, O, P, ea, eb, ec, ed, aG, aH, b2, b3 int32
	var b4, aI, b5, ee, b6, b7, b8, h, ef, Q, eg, R, eh, b9, S, ei int32
	var aJ, n, ca, cb, cc, cd, aK, ce, cf, cg, aL, ch, ci, ej, v, w int32
	var cj, ck, aM, T, U, ek, el, em, en, aN, aO, cl, cm, cn, aP, co int32
	var eo, cp, cq, cr, cs, V, ct, cu, cv, aQ, W, X, ep, eq, er, es int32
	var aR, aS, cw, cx, cy, aT, cz, et, cA, cB, cC, cD, Y, cE, cF, cG int32
	var aU, Z, aa, eu, ev, ew, ex, aV, aW, cH, cI, cJ, aX, cK, ey, cL int32
	var cM, cN, cO, ab, cP, cQ, cR, aY, ac, ad, ez, eA, eB, eC, aZ, a0 int32
	var cS, cT, cU, a1, cV, eD, cW, cX, cY, eE, cZ, ae, c0, c1, c2, a2 int32
	var af, ag, eF, eG, eH, eI, a3, a4, c3, c4, c5, a5, c6, eJ, c7, c8 int32
	var c9, eK, eL, da, a6, eM, eN, eO, eP, eQ, db, eR, eS, dc, dd, eT int32
	var eU, eV, eW, eX, eY, eZ, de, e0, e1, df, e2, ah, x, e3, e4, dg int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, dh, fe, ff, fg, di, fh, ai int32
	var fi, fj, fk, fl, fm, fn, fo, dj, fp, fq, a7, aj, fr, fs, ft, fu int32
	var fv, fw, fx, dk, fy, fz, dl, fA, dm, fB, fC, fD, fE, fF, fG, fH int32
	var fI, dn, fJ, fK, fL, do, fM, fN, ak, fO, dp, c, fP, dq, dr, fQ int32
	var fR, fS, fT, fU, fV, a8, fW, fX, fY int32
	y = 0
	ds = m.G1
	if ds == 2 {
		goto m
	}
	d = l0
	a9 = y
	ba = y
n:
	dA = m.G1
	if dA == 2 {
		goto o
	}
	am = y
p:
	dH = m.G1
	if dH == 0 {
		goto q
	}
	z = a9
	bd = y
	o = ba
r:
	dK = m.G1
	if dK == 0 {
		goto s
	}
t:
	eL = m.G1
	da = 0
	if base.B2i32(eL == da)|base.B2i32(am == da) != 0 {
		goto u
	}
	ai = d
v:
	fi = m.G1
	if fi == 0 {
		goto w
	}
x:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(am == 1) != 0 {
		goto y
	}
z:
	fN = m.G1
	if fN == 0 {
		goto A
	}
	ak = ai
j:
	fO = m.G1
	if fO != 0 {
		goto B
	}
	dp = 177621
C:
	c = dp
a:
	fP = m.G1
	if fP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	dy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = dx
	a9 = dz
	ba = dy
	goto n
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = dr
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dq
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = o
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	m.StepsLeft = b
	return 0
o:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	am = dG
	goto p
q:
	dI = m.G0
	bb = dI - 16
	m.G0 = bb
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = int32(uint32(dJ)>>8) & 127
	z = bc
	bd = bc - 59
	o = bb
	goto r
s:
	switch bd {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	default:
	case 9:
		goto J
	case 42:
		goto K
	case 50:
		goto L
	case 51:
		goto M
	case 52:
		goto N
	}
	goto t
N:
	eK = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = eK
	goto a
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(cZ+8)))
	if ae == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	c1 = ae & 3
	if uint32(ae) < 4 {
		goto P
	}
	c2 = 5381
	a2 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 33
	ag = a2 + c0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+3))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	a3 = eG + (eH+((c2*af+eF)*af+eI)*af)*af
	a4 = a2 + 4
	if ae&-4 != a4 {
		c2 = a3
		a2 = a4
		goto Q
	}
	if c1 == 0 {
		c = a3
		goto a
	}
	c3 = a3
	c4 = a4
R:
	c5 = c3
	a5 = c4 + c0
	c6 = c1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	c7 = eJ + c5*33
	c8 = 1
	c9 = c6 - c8
	if c9 != 0 {
		c5 = c7
		a5 = a5 + c8
		c6 = c9
		goto S
	}
	c = c7
	goto a
L:
	eE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c = eE
	goto a
J:
	cO = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	if ab == 0 {
		goto T
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	cQ = ab & 3
	if uint32(ab) < 4 {
		goto U
	}
	cR = 5381
	aY = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 33
	ad = aY + cP
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+3))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	aZ = eA + (eB+((cR*ac+ez)*ac+eC)*ac)*ac
	a0 = aY + 4
	if ab&-4 != a0 {
		cR = aZ
		aY = a0
		goto V
	}
	if cQ == 0 {
		c = aZ
		goto a
	}
	cS = aZ
	cT = a0
W:
	cU = cS
	a1 = cT + cP
	cV = cQ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cW = eD + cU*33
	cX = 1
	cY = cV - cX
	if cY != 0 {
		cU = cW
		a1 = a1 + cX
		cV = cY
		goto X
	}
	c = cW
	goto a
K:
	cD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if Y == 0 {
		goto Y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	cF = Y & 3
	if uint32(Y) < 4 {
		goto Z
	}
	cG = 5381
	aU = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 33
	aa = aU + cE
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	aV = ev + (ew+((cG*Z+eu)*Z+ex)*Z)*Z
	aW = aU + 4
	if Y&-4 != aW {
		cG = aV
		aU = aW
		goto aa
	}
	if cF == 0 {
		c = aV
		goto a
	}
	cH = aV
	cI = aW
ab:
	cJ = cH
	aX = cI + cE
	cK = cF
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cL = ey + cJ*33
	cM = 1
	cN = cK - cM
	if cN != 0 {
		cJ = cL
		aX = aX + cM
		cK = cN
		goto ac
	}
	c = cL
	goto a
I:
	cs = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	if V == 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	cu = V & 3
	if uint32(V) < 4 {
		goto ae
	}
	cv = 5381
	aQ = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 33
	X = aQ + ct
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	aR = eq + (er+((cv*W+ep)*W+es)*W)*W
	aS = aQ + 4
	if V&-4 != aS {
		cv = aR
		aQ = aS
		goto af
	}
	if cu == 0 {
		c = aR
		goto a
	}
	cw = aR
	cx = aS
ag:
	cy = cw
	aT = cx + ct
	cz = cu
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cA = et + cy*33
	cB = 1
	cC = cz - cB
	if cC != 0 {
		cy = cA
		aT = aT + cB
		cz = cC
		goto ah
	}
	c = cA
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if h&3 == 0 {
		n = h
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ef == 0 {
		goto ai
	}
	Q = h + 1
	if Q&3 == 0 {
		n = Q
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if eg == 0 {
		v = Q
		goto c
	}
	R = h + 2
	if R&3 == 0 {
		n = R
		goto b
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eh == 0 {
		v = R
		goto c
	}
	b9 = 3
	S = h + b9
	if S&b9 == 0 {
		n = S
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ei == 0 {
		v = S
		goto c
	}
	aJ = h + 4
	if aJ&3 != 0 {
		v = aJ
		goto c
	}
	n = aJ
b:
	ca = n - 5
	cb = n - 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 4
	cd = ca + cc
	aK = cb + cc
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	cf = -2139062144
	if (16843008-ce|ce)&cf == cf {
		ca = cd
		cb = aK
		goto aj
	}
	cg = cd
	aL = aK
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 1
	ci = cg + ch
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if ej != 0 {
		cg = ci
		aL = aL + ch
		goto ak
	}
	v = ci
c:
	w = v - h
al:
	if w == 0 {
		goto am
	}
	cj = w & 3
	if uint32(w) < 4 {
		goto an
	}
	ck = 5381
	aM = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 33
	U = aM + h
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	aN = el + (em+((ck*T+ek)*T+en)*T)*T
	aO = aM + 4
	if w&-4 != aO {
		ck = aN
		aM = aO
		goto ao
	}
	if cj == 0 {
		c = aN
		goto a
	}
	cl = aN
	cm = aO
ap:
	cn = cl
	aP = cm + h
	co = cj
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cp = eo + cn*33
	cq = 1
	cr = co - cq
	if cr != 0 {
		cn = cp
		aP = aP + cq
		co = cr
		goto aq
	}
	c = cp
	goto a
G:
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g&3 == 0 {
		l = g
		goto d
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d5 == 0 {
		goto ar
	}
	K = g + 1
	if K&3 == 0 {
		l = K
		goto d
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if d6 == 0 {
		t = K
		goto e
	}
	L = g + 2
	if L&3 == 0 {
		l = L
		goto d
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d7 == 0 {
		t = L
		goto e
	}
	bQ = 3
	N = g + bQ
	if N&bQ == 0 {
		l = N
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if d8 == 0 {
		t = N
		goto e
	}
	aC = g + 4
	if aC&3 != 0 {
		t = aC
		goto e
	}
	l = aC
d:
	bR = l - 5
	bS = l - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 4
	bU = bR + bT
	aD = bS + bT
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = -2139062144
	if (16843008-bV|bV)&bW == bW {
		bR = bU
		bS = aD
		goto as
	}
	bX = bU
	aE = aD
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 1
	bZ = bX + bY
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if d9 != 0 {
		bX = bZ
		aE = aE + bY
		goto at
	}
	t = bZ
e:
	u = t - g
au:
	if u == 0 {
		goto av
	}
	b0 = u & 3
	if uint32(u) < 4 {
		goto aw
	}
	b1 = 5381
	aF = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 33
	P = aF + g
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(P+2))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	aG = eb + (ec+((b1*O+ea)*O+ed)*O)*O
	aH = aF + 4
	if u&-4 != aH {
		b1 = aG
		aF = aH
		goto ax
	}
	if b0 == 0 {
		c = aG
		goto a
	}
	b2 = aG
	b3 = aH
ay:
	b4 = b2
	aI = b3 + g
	b5 = b0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b6 = ee + b4*33
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		b4 = b6
		aI = aI + b7
		b5 = b8
		goto az
	}
	c = b6
	goto a
F:
	e = *(*int32)(unsafe.Add(a, uint32(d+24)))
	au = e
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if i == 0 {
		ak = i
		goto j
	}
	if i == 69 {
		ak = i
		goto j
	}
	if i == 101 {
		ak = i
		goto j
	}
	if 8 < uint32((i-49)&255) {
		au = au + 1
		goto aA
	}
	if e&3 == 0 {
		k = e
		goto f
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dV == 0 {
		goto aB
	}
	F = e + 1
	if F&3 == 0 {
		k = F
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if dW == 0 {
		r = F
		goto g
	}
	G = e + 2
	if G&3 == 0 {
		k = G
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dX == 0 {
		r = G
		goto g
	}
	bx = 3
	H = e + bx
	if H&bx == 0 {
		k = H
		goto f
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dY == 0 {
		r = H
		goto g
	}
	av = e + 4
	if av&3 != 0 {
		r = av
		goto g
	}
	k = av
f:
	by = k - 5
	bz = k - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 4
	bB = by + bA
	aw = bz + bA
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = aw
		goto aC
	}
	bE = bB
	ax = aw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	bG = bE + bF
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dZ != 0 {
		bE = bG
		ax = ax + bF
		goto aD
	}
	r = bG
g:
	s = r - e
aE:
	if s == 0 {
		goto aF
	}
	bH = s & 3
	if uint32(s) < 4 {
		goto aG
	}
	bI = 5381
	ay = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 33
	J = ay + e
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	az = d1 + (d2+((bI*I+d0)*I+d3)*I)*I
	aA = ay + 4
	if s&-4 != aA {
		bI = az
		ay = aA
		goto aH
	}
	if bH == 0 {
		c = az
		goto a
	}
	bJ = az
	bK = aA
aI:
	bL = bJ
	aB = bK + e
	bM = bH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bN = d4 + bL*33
	bO = 1
	bP = bM - bO
	if bP != 0 {
		bL = bN
		aB = aB + bO
		bM = bP
		goto aJ
	}
	c = bN
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if f&3 == 0 {
		j = f
		goto h
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dL == 0 {
		goto aK
	}
	A = f + 1
	if A&3 == 0 {
		j = A
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dM == 0 {
		p = A
		goto i
	}
	B = f + 2
	if B&3 == 0 {
		j = B
		goto h
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dN == 0 {
		p = B
		goto i
	}
	be = 3
	C = f + be
	if C&be == 0 {
		j = C
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dO == 0 {
		p = C
		goto i
	}
	an = f + 4
	if an&3 != 0 {
		p = an
		goto i
	}
	j = an
h:
	bf = j - 5
	bg = j - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 4
	bi = bf + bh
	ao = bg + bh
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = -2139062144
	if (16843008-bj|bj)&bk == bk {
		bf = bi
		bg = ao
		goto aL
	}
	bl = bi
	ap = ao
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 1
	bn = bl + bm
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dP != 0 {
		bl = bn
		ap = ap + bm
		goto aM
	}
	p = bn
i:
	q = p - f
aN:
	if q == 0 {
		goto aO
	}
	bo = q & 3
	if uint32(q) < 4 {
		goto aP
	}
	bp = 5381
	aq = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 33
	E = aq + f
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	ar = dR + (dS+((bp*D+dQ)*D+dT)*D)*D
	as = aq + 4
	if q&-4 != as {
		bp = ar
		aq = as
		goto aQ
	}
	if bo == 0 {
		c = ar
		goto a
	}
	bq = ar
	br = as
aR:
	bs = bq
	at = br + f
	bt = bo
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = dU + bs*33
	bv = 1
	bw = bt - bv
	if bw != 0 {
		bs = bu
		at = at + bv
		bt = bw
		goto aS
	}
	c = bu
	goto a
aK:
	q = 0
	goto aN
aO:
	c = 5381
	goto a
aP:
	bq = 5381
	br = 0
	goto aR
aB:
	s = 0
	goto aE
aF:
	c = 5381
	goto a
aG:
	bJ = 5381
	bK = 0
	goto aI
ar:
	u = 0
	goto au
av:
	c = 5381
	goto a
aw:
	b2 = 5381
	b3 = 0
	goto ay
ai:
	w = 0
	goto al
am:
	c = 5381
	goto a
an:
	cl = 5381
	cm = 0
	goto ap
ad:
	c = 5381
	goto a
ae:
	cw = 5381
	cx = 0
	goto ag
Y:
	c = 5381
	goto a
Z:
	cH = 5381
	cI = 0
	goto ab
T:
	c = 5381
	goto a
U:
	cS = 5381
	cT = 0
	goto W
O:
	c = 5381
	goto a
P:
	c3 = 5381
	c4 = 0
	goto R
u:
	a6 = 0
	eM = m.G1
	if eM == 2 {
		goto aT
	}
	dc = a6
	dd = a6
aU:
	eT = m.G1
	if eT == 2 {
		goto aV
	}
	de = a6
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	ah = dc
	x = dd
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
a0:
	e4 = m.G1
	dg = 0
	if base.B2i32(e4 == dg)|base.B2i32(de == dg) != 0 {
		goto a1
	}
a2:
	e6 = m.G1
	if e6 == 0 {
		goto a3
	}
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		dq = d
		dr = 0
		goto k
	}
	ai = di
	goto v
aT:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(db)))
	eS = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = eS
	dd = eR
	goto aU
a6:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = x
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = ah
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	di = 0
	goto l
aV:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	de = eZ
	goto aW
aX:
	e1 = m.G0
	df = e1 - 16
	m.G0 = df
	m.StepsLeft = b - 1
	e2 = Fn7303(m, z)
	a = m.M
	b = m.StepsLeft
	ah = e2
	x = df
	goto aY
aZ:
	if ah != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5009(m, 16908138, x)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto a6
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = x + 16
	di = ah
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	goto x
y:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	a7 = 16818485
	aj = o
a8:
	fr = m.G1
	if fr == 2 {
		goto a9
	}
	dk = 0
ba:
	fy = m.G1
	if fy == 0 {
		goto bb
	}
bc:
	fA = m.G1
	dm = 0
	if base.B2i32(fA == dm)|base.B2i32(dk == dm) != 0 {
		goto bd
	}
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
bg:
	do = 1
	fM = m.G1
	if fM == do {
		dq = ai
		dr = do
		goto k
	}
	goto z
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(dj)))
	fq = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	a7 = fp
	aj = fq
	goto a8
bh:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a7
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aj
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto bg
a9:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	dk = fx
	goto ba
bb:
	fz = m.G0
	dl = fz - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aj
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5007(m, a7, aj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = ak
	goto C
D:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cZ, c0, c1, c2, c3, j, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var a2, ak, H, bC, bD, bE, bF, a3, a4, dd, de, df, dg, dh, di, dj int32
	var k, dk, dl, a5, dm, g, S, h, T, l, U, bG, a6, C, V, bH int32
	var dn, do, bI, dp, dq, bJ, dr, ds, bK, D, al, E, a7, am, p, W int32
	var dt, du, dv, dw, an, ao, dx, dy, X, Y, bL, I, bM, f, bN, ap int32
	var dz, dA, bO, aq, Z, dB, dC, ar, dD, dE, bP, dF, as, aa, dG, bQ int32
	var dH, dI, at, dJ, dK, bR, bS, dL, bT, dM, au, ab, dN, dO, bU, dP int32
	var av, dQ, dR, ac, J, dS, a8, aw, bV, bW, bX, a9, dT, ba, bb, bc int32
	var ax, bY, bZ, bd, dU, ay, b0, az, aA, aB, n, b1, be, bf, dV, dW int32
	var bg, dX, dY, b2, dZ, aC, ad, d0, d1, d2, aD, d3, b3, b4, b5, d4 int32
	var d5, b6, aE, d6, bh, d7, aF, ae, d8, bi, aG, b7, b8, b9, bj, d9 int32
	var K, ca, cb, af, cc, cd, ce, cf, ea, cg, ch, ci, aH, cj, ck, eb int32
	var ec, bk, ed, cl, ee, cm, ef, cn, eg, d, co, aI, L, cp, aJ, q int32
	var N, eh, cq, cr, F, r, ei, ej, cs, ek, el, aK, i, O, em, en int32
	var aL, eo, ep, eq, aM, er, ct, es, cu, cv, aN, cw, et, eu, ev, aO int32
	var ag, ew, ex, ey, aP, ez, eA, aQ, eB, eC, eD, bl, eE, cx, ah, bm int32
	var cy, cz, bn, eF, cA, bo, eG, eH, aR, aS, G, aT, eI, eJ, eK, e int32
	var eL, cB, eM, aU, P, eN, eO, aV, eP, eQ, eR, Q, eS, eT, cC, cD int32
	var bp, bq, eU, cE, br, cF, cG, bs, aW, bt, bu, cH, cI, cJ, bv, eV int32
	var ai, aX, eW, R, bw, eX, cK, cL, cM, eY, eZ, cN, cO, cP, aY, aZ int32
	var a0, a1, e0, e1, cQ, bx, cR, cS, aj, e2, e3, e4, by, cT, cU, cV int32
	var cW, cX, bz, bA, e5, e6, bB, cY, c, e7, s, t, u, v, w, x int32
	var y, z, A, e8, e9, fa, fb, fc, fd, o, fe, ff, fg int32
	_ = eV
	B = 0
	cZ = m.G1
	if cZ == 2 {
		goto i
	}
	a2 = l0
	ak = l1
	H = l2
	bC = B
	bD = B
	bE = B
	bF = B
	a3 = B
	a4 = B
j:
	dd = m.G1
	if dd == 2 {
		goto k
	}
	k = B
l:
	dk = m.G1
	if dk == 0 {
		goto m
	}
	a5 = bD
n:
	dm = m.G1
	if dm == 0 {
		goto o
	}
	D = a2
	al = ak
	E = bC
	a7 = a5
	am = bE
	p = bF
	W = a3
p:
	dt = m.G1
	if dt == 0 {
		goto q
	}
	an = al
	ao = a7
r:
	dx = m.G1
	if dx == 0 {
		goto s
	}
	X = D
	Y = an
	bL = E
	I = ao
t:
	bM = H
	f = bL
	bN = am
	ap = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if dz == 0 {
		goto v
	}
	aq = bM
	Z = bN
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	ar = aq
y:
	dD = m.G1
	if dD == 0 {
		goto z
	}
	as = ar
	aa = Z
A:
	dG = m.G1
	bQ = 0
	if base.B2i32(dG == bQ)|base.B2i32(k == bQ) != 0 {
		goto B
	}
	at = as
C:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	bR = at
	bS = aa
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	au = bR
	ab = bS
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	av = au
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	ac = av
	J = ab
c:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	bW = ac
	bX = f
	a9 = ap
L:
	dT = m.G1
	if dT == 0 {
		c = a9
		goto a
	}
	ba = X
	bb = Y
	bc = bW
	ax = bX
	bY = I
	bZ = J
	bd = a9
M:
	dU = m.G1
	if dU == 0 {
		goto N
	}
	ay = ba
	b0 = bb
	az = bc
	aA = bY
	aB = bZ
O:
	n = b0
	b1 = ax
	be = bd
	bf = W
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = m.G1
	if dV == 0 {
		goto Q
	}
	bg = b1
R:
	dX = m.G1
	if dX == 0 {
		goto S
	}
	aC = bg
	ad = bf
T:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
	aD = aC
V:
	d3 = m.G1
	if aD != 0 {
		goto W
	}
	b3 = 1
X:
	if b3 == 0 {
		aF = aD
		ae = ad
		goto d
	}
	b4 = aD
	b5 = ad
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	aF = b4
	ae = b5
d:
	d8 = m.G1
	if d8 == 0 {
		goto aa
	}
	b8 = n
	b9 = aF
	bj = be
ab:
	d9 = m.G1
	if d9 == 0 {
		c = bj
		goto a
	}
	K = ay
	ca = b8
	cb = az
	af = b9
	cc = aA
	cd = aB
	ce = bj
	cf = ae
ac:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	d = K
	co = ca
	aI = cb
	L = af
	cp = cc
	aJ = cd
	q = ce
	N = cf
ae:
	eh = m.G1
	if eh == 0 {
		goto af
	}
	F = co
	r = cp
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	aK = aI
	i = L
	O = aJ
ai:
	em = m.G1
	if em == 0 {
		goto aj
	}
	aL = aK
ak:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(k == 3) != 0 {
		goto al
	}
	aM = F
am:
	er = m.G1
	if er == 0 {
		goto an
	}
	aN = aM
	cw = aL
ao:
	et = m.G1
	if et == 0 {
		goto ap
	}
	aO = cw
	ag = q
aq:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(k == 4) != 0 {
		goto ar
	}
	aP = aN
as:
	ez = m.G1
	if ez == 0 {
		goto at
	}
	aQ = aO
au:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(k == 5) != 0 {
		goto av
	}
	bl = i
aw:
	eE = m.G1
	if eE == 0 {
		goto ax
	}
	ah = aP
	bm = aQ
	cy = bl
	cz = O
	bn = ag
ay:
	eF = m.G1
	if eF == 0 {
		goto az
	}
	aR = bm
	aS = cy
	G = r
	aT = cz
aA:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(k == 6) != 0 {
		goto aB
	}
	e = bn
aC:
	eL = m.G1
	if eL == 0 {
		goto aD
	}
	aU = ah
	P = aS
aE:
	eN = m.G1
	if eN == 0 {
		goto aF
	}
	aV = aU
aG:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 7) != 0 {
		goto aH
	}
	Q = P
aI:
	eS = m.G1
	if eS == 0 {
		goto aJ
	}
	cD = aV
aK:
	bp = cD
	bq = Q
f:
	eU = m.G1
	if eU == 0 {
		goto aL
	}
	cL = bp
	cM = bq
aM:
	eY = m.G1
	if eY == 0 {
		goto aN
	}
	cO = cL
	cP = a4
aO:
	aY = cO
	aZ = cM
	a0 = G
	a1 = cP
e:
	e0 = m.G1
	if e0 == 0 {
		goto aP
	}
	bx = aY
	cR = aZ
	cS = a0
	aj = e
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
aS:
	c = aj
a:
	e7 = m.G1
	if e7 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	da = *(*int32)(unsafe.Add(a, uint32(j)+28))
	db = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = c4
	ak = dc
	H = c5
	bC = c6
	bD = c7
	bE = c8
	bF = c9
	a3 = da
	a4 = db
	goto j
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = A
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a4
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
k:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	k = dj
	goto l
m:
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	a5 = dl
	goto n
o:
	S = a2
	T = ak
	U = a5
	a6 = a3
	g = S
	h = T
	l = U
	bG = a6
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	switch V {
	case 0:
		d = h
		co = h
		aI = H
		L = g
		cp = V
		aJ = l
		q = C
		N = bG
		goto ae
	case 1:
		goto aU
	case 2:
		goto aV
	default:
		c = C
		goto a
	}
aW:
	D = h
	al = l - 1
	E = g
	a7 = V
	am = l
	p = C
	W = bK
	goto p
aU:
	bK = base.B2i32(l == 0)
	if l == 0 {
		S = h
		T = g
		U = V
		a6 = bK
		g = S
		h = T
		l = U
		bG = a6
		goto g
	}
	goto aW
aV:
	if uint32(l) < 2 {
		S = h
		T = g
		U = V
		g = S
		h = T
		l = U
		goto g
	}
	if l != 2 {
		c = C
		goto a
	}
	bH = 4
	dn = *(*int32)(unsafe.Add(a, uint32(h+bH)))
	do = *(*int32)(unsafe.Add(a, uint32(g+bH)))
	if dn != do {
		c = C
		goto a
	}
	bI = 8
	dp = *(*int32)(unsafe.Add(a, uint32(h+bI)))
	dq = *(*int32)(unsafe.Add(a, uint32(g+bI)))
	if dp == dq {
		c = C
		goto a
	}
	bJ = 12
	dr = *(*int32)(unsafe.Add(a, uint32(h+bJ)))
	ds = *(*int32)(unsafe.Add(a, uint32(g+bJ)))
	if dr != ds {
		c = C
		goto a
	}
	m.StepsLeft = b
	return 1
q:
	switch al {
	case 0:
		K = D
		ca = al
		cb = H
		af = E
		cc = a7
		cd = am
		ce = p
		cf = W
		goto ac
	case 1:
	default:
		c = p
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if du != 12 {
		c = p
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(E+40)))
	an = dw
	ao = dv
	goto r
s:
	if ao != 0 {
		ba = D
		bb = an
		bc = H
		ax = E
		bY = ao
		bZ = am
		bd = p
		goto M
	}
	if an != 0 {
		c = p
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(E+4))))
	if dy&1 != 0 {
		c = p
		goto a
	}
	X = D + 12
	Y = E + 8
	bL = 0
	I = H + 60
	goto t
v:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>3)+Y))))
	bO = f & 7
	aq = base.B2i32(int32(uint32(dA)>>(uint(bO)%32))&1 == 0)
	Z = bO
	goto w
x:
	if aq != 0 {
		ac = aq
		J = Z
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	ar = base.B2i32(dC == 0)
	goto y
z:
	if ar != 0 {
		bR = ar
		bS = Z
		goto E
	}
	dE = base.B2i32(127 < uint32(f))
	if 127 < uint32(f) {
		ac = dE
		J = Z
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	dF = *(*int32)(unsafe.Add(a, uint32(bP+48)))
	as = dF
	aa = bP
	goto A
B:
	m.StepsLeft = b - 1
	dH = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, f, 12, aa)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		s = X
		t = Y
		u = as
		v = f
		w = I
		x = aa
		y = ap
		z = W
		A = 0
		goto b
	}
	at = dH
	goto C
D:
	dK = base.B2i32(at == 0)
	if at == 0 {
		ac = dK
		J = aa
		goto c
	}
	m.StepsLeft = b
	return 0
F:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT+48)))
	au = dM
	ab = bT
	goto G
H:
	m.StepsLeft = b - 1
	dO = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, f, 12, ab)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dP = m.G1
	if dP == bU {
		s = X
		t = Y
		u = au
		v = f
		w = I
		x = ab
		y = ap
		z = W
		A = bU
		goto b
	}
	av = dO
	goto I
J:
	dR = base.B2i32(av == 0)
	if av == 0 {
		ac = dR
		J = ab
		goto c
	}
	m.StepsLeft = b
	return 0
K:
	a8 = 1
	aw = f + a8
	bV = base.B2i32(aw != 256)
	if aw != 256 {
		bM = bV
		f = aw
		bN = J
		ap = a8
		goto u
	}
	bW = bV
	bX = aw
	a9 = a8
	goto L
N:
	if bb != 0 {
		c = bd
		goto a
	}
	ay = ba + 12
	b0 = 0
	az = bc + 60
	aA = ax + 8
	aB = ax + 4
	goto O
Q:
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	bg = base.B2i32(dW == 0)
	goto R
S:
	if bg == 0 {
		goto aX
	}
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(az)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b2+48)))
	aC = b2
	ad = dZ
	goto T
aX:
	dY = base.B2i32(127 < uint32(n))
	if 127 < uint32(n) {
		b4 = dY
		b5 = bf
		goto Y
	}
	goto aY
U:
	m.StepsLeft = b - 1
	d1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, n, 12, aC)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		s = ay
		t = n
		u = az
		v = aC
		w = aA
		x = aB
		y = be
		z = ad
		A = 2
		goto b
	}
	aD = d1
	goto V
W:
	b3 = d3
	goto X
Z:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3)+aA))))
	b6 = 1
	aE = d5 & (b6 << (uint(n&7) % 32))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bh = d6 & b6
	if bh == 0 {
		goto aZ
	}
	if aE != 0 {
		aF = aE
		ae = bh
		goto d
	}
	m.StepsLeft = b
	return 0
aZ:
	d7 = base.B2i32(aE == 0)
	if aE == 0 {
		aF = d7
		ae = bh
		goto d
	}
	m.StepsLeft = b
	return 0
aa:
	bi = 1
	aG = n + bi
	b7 = base.B2i32(aG != 256)
	if aG != 256 {
		n = aG
		b1 = b7
		be = bi
		bf = ae
		goto P
	}
	b8 = aG
	b9 = b7
	bj = bi
	goto ab
ad:
	cg = 8
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aH = ch
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(1) << (uint(aH&7) % 32)
	ck = int32(uint32(aH) >> 3)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(af+cg+ck))))
	if base.B2i32(cj&eb == 0) == base.B2i32(ci&1 == ch) {
		goto h
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ck+(K+cg)))))
	bk = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if base.B2i32(ec&cj == bk)^base.B2i32(ed&1 == bk) == bk {
		goto h
	}
	m.StepsLeft = b
	return 0
a1:
	ee = *(*int32)(unsafe.Add(a, uint32(af+40)))
	if ee == 0 {
		goto a2
	}
a3:
	ef = *(*int32)(unsafe.Add(a, uint32(K+40)))
	if ef == 0 {
		goto a4
	}
a5:
	m.StepsLeft = b
	return 0
h:
	cl = aH + 1
	if cl != 256 {
		aH = cl
		goto a0
	}
	goto a1
a2:
	cm = 1
	if ci&cm == 0 {
		c = cm
		goto a
	}
	goto a3
a4:
	cn = 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if eg&cn == 0 {
		c = cn
		goto a
	}
	goto a5
af:
	cq = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if cq == cr {
		c = q
		goto a
	}
	F = cq
	r = cr
	goto ag
ah:
	switch aJ {
	case 0:
		bx = F
		cR = L
		cS = r
		aj = q
		goto aQ
	case 1:
		ah = F
		bm = aI
		cy = L
		cz = aJ
		bn = q
		goto ay
	case 2:
	default:
		c = q
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ej != 12 {
		c = q
		goto a
	}
	cs = aI + 60
	ek = *(*int32)(unsafe.Add(a, uint32(cs)))
	el = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aK = base.B2i32(el == 0)
	i = ek
	O = cs
	goto ai
aj:
	if aK != 0 {
		aN = F
		cw = aK
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aL = en
	goto ak
al:
	m.StepsLeft = b - 1
	ep = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, F, r, i)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = d
		t = F
		u = aL
		v = i
		w = r
		x = O
		y = q
		z = N
		A = 3
		goto b
	}
	aM = ep
	goto am
an:
	if uint32(aM) <= 127 {
		goto a6
	}
	cu = 0
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cu != 0 {
		c = cv
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(cv == 0)
a6:
	ct = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(ct)%32))+uint32(_consts[76]))))
	cu = int32(uint32(es)>>12) & ct
	goto a7
ap:
	eu = *(*int32)(unsafe.Add(a, uint32(i+48)))
	ev = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aO = ev
	ag = eu
	goto aq
ar:
	m.StepsLeft = b - 1
	ex = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, r, i)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		s = d
		t = aN
		u = aO
		v = i
		w = r
		x = O
		y = ag
		z = N
		A = 4
		goto b
	}
	aP = ex
	goto as
at:
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = eA
	goto au
av:
	m.StepsLeft = b - 1
	eC = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, aP, 12, aQ)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		s = d
		t = aP
		u = aQ
		v = i
		w = r
		x = O
		y = ag
		z = N
		A = 5
		goto b
	}
	bl = eC
	goto aw
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bl != 0 {
		c = cx
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(cx == 0)
az:
	cA = bm + 60
	bo = *(*int32)(unsafe.Add(a, uint32(cA)))
	eG = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	aR = eG + ah
	aS = bo
	G = cA
	aT = eH
	goto aA
aB:
	m.StepsLeft = b - 1
	eJ = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, ah, aR, aS)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		s = d
		t = ah
		u = aR
		v = aS
		w = G
		x = aT
		y = bn
		z = N
		A = 6
		goto b
	}
	e = eJ
	goto aC
aD:
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	eM = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	aU = base.B2i32(1 < eM)
	P = cB
	goto aE
aF:
	if aU != 0 {
		bp = aU
		bq = P
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P+24)))
	aV = eO
	goto aG
aH:
	m.StepsLeft = b - 1
	eQ = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		s = d
		t = aV
		u = aR
		v = P
		w = G
		x = aT
		y = e
		z = N
		A = 7
		goto b
	}
	Q = eQ
	goto aI
aJ:
	eT = base.B2i32(255 < uint32(e))
	if 255 < uint32(e) {
		bp = eT
		bq = Q
		goto f
	}
	cC = base.B2i32(Q < 2)
	if Q < 2 {
		cL = cC
		cM = Q
		goto aM
	}
	cD = cC
	goto aK
aL:
	cE = d + 40
	br = *(*int32)(unsafe.Add(a, uint32(cE)))
	if br == 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(br)))
	cG = cF + 4
	bs = 0
	aW = *(*int32)(unsafe.Add(a, uint32(cF)))
	if aW != 0 {
		goto a9
	}
	R = bs
	bw = G
ba:
	eX = base.B2i32(uint32(aW) <= uint32(R))
	if uint32(aW) <= uint32(R) {
		aY = eX
		aZ = R
		a0 = bw
		a1 = bs
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cG+R<<3)))
	aY = cK
	aZ = R
	a0 = bw
	a1 = base.B2i32(uint32(cK) <= uint32(e))
	goto e
a8:
	aY = cE
	aZ = br
	a0 = G
	a1 = 0
	goto e
a9:
	bt = aW
	bu = bs
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = bt + bu
	cI = 1
	cJ = int32(uint32(cH) >> (uint(cI) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(cH<<2|4+cG)))
	eV = base.B2i32(uint32(bv) < uint32(e))
	if uint32(bv) < uint32(e) {
		goto bc
	}
	ai = bu
bd:
	if uint32(bv) < uint32(e) {
		goto be
	}
	aX = cJ
bf:
	eW = base.B2i32(uint32(ai) < uint32(aX))
	if uint32(ai) < uint32(aX) {
		bt = aX
		bu = ai
		goto bb
	}
	R = ai
	bw = eW
	goto ba
bc:
	ai = cJ + cI
	goto bd
be:
	aX = bt
	goto bf
aN:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>3)+d+8))))
	cN = int32(uint32(eZ) >> (uint(e&7) % 32))
	cO = cN
	cP = cN & 1
	goto aO
aP:
	e1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cQ = 1
	m.StepsLeft = b
	return a1 ^ e1&cQ ^ cQ
aR:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+12))))
	if e3&2 != 0 {
		c = aj
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if e4&2 != 0 {
		c = aj
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if by == cT {
		c = aj
		goto a
	}
	cU = cS - bx
	cV = cT - by
	if uint32(cU) < uint32(cV) {
		goto bg
	}
	cW = cV
bh:
	cX = cW
	bz = bx
	bA = by
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if e5 != e6 {
		goto bj
	}
	bB = 1
	cY = cX - bB
	if cY != 0 {
		cX = cY
		bz = bz + bB
		bA = bA + bB
		goto bi
	}
	goto aS
bg:
	cW = cU
	goto bh
bj:
	m.StepsLeft = b
	return 1
aT:
	m.StepsLeft = b
	return c
}
func Fn8946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dk, dl, dm, dn, do, e, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, aA, ap, d, i, aq, g, L int32
	var b2, b3, b4, b5, b6, T, b7, aa, U, V, W, dH, dI, dJ, dK, dL int32
	var dM, dN, k, dO, b8, b9, ar, bt, ca, h, l, I, dP, cb, cc, cd int32
	var dQ, ce, bu, aB, aC, c, dR, dS, dT, aD, dU, cf, dV, dW, cg, dX int32
	var dY, ch, as, J, dZ, d0, aE, d1, ci, d2, d3, cj, d4, ck, bv, d5 int32
	var d6, X, aF, d7, d8, d9, bw, ea, aG, eb, ec, cl, cm, ed, bx, by int32
	var bz, bA, bB, N, o, ee, Y, O, P, Q, aH, cn, co, R, bC, ef int32
	var eg, p, aI, eh, ei, ej, aJ, ek, el, em, cp, en, eo, cq, q, at int32
	var ep, eq, aK, er, cr, es, et, eu, cs, bD, ev, bE, ct, cu, bF, cv int32
	var ab, aL, ew, cw, ex, aM, ey, ez, eA, aN, eB, eC, cx, bG, eD, cy int32
	var cz, ac, j, aO, au, aP, bH, aQ, aR, aS, eE, cA, cB, aT, bI, ad int32
	var eF, cC, cD, ae, cE, ah, ai, aj, cF, bJ, af, S, bK, eG, eH, bL int32
	var eI, eJ, eK, aU, eL, eM, eN, cG, eO, eP, cH, ag, av, eQ, eR, aV int32
	var eS, cI, eT, eU, eV, cJ, aw, eW, eX, aW, eY, eZ, e0, bM, e1, cK int32
	var e2, bN, cL, aX, cM, cN, ak, cO, cP, e3, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, e4, aY, aZ, a0, ax, a1, a2, a3, a4, bO, a5 int32
	var a6, a7, e5, e6, a8, e7, e8, e9, a9, c1, fa, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, fb, c2, bP, r, c3, c4, c5 int32
	var c6, bo, c7, bQ, bR, bS, bT, bU, al, fc, c8, c9, bp, bq, ay, K int32
	var da, bV, bW, fd, fe, br, ff, fg, fh, bs, fi, fj, fk, db, fl, fm int32
	var dc, bX, am, az, fn, fo, fp, dd, de, fq, fr, fs, df, bY, ft, Z int32
	var fu, dg, dh, fv, bZ, b0, di, fw, dj, an, ao, fx, fy, b1, fz, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	n = 0
	dk = m.G1
	if dk == 2 {
		goto i
	}
	aA = l0
	ap = l1
	d = l2
	i = l3
	aq = l4
	g = l5
	L = l6
	b2 = n
	b3 = n
	b4 = n
	b5 = n
	b6 = n
	T = n
	b7 = n
	aa = n
	U = n
	V = n
	W = n
j:
	dH = m.G1
	if dH == 2 {
		goto k
	}
	k = n
l:
	dO = m.G1
	if dO == 0 {
		goto m
	}
	bt = aA
	ca = b2
	h = b5
	l = b6
	I = b7
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	bu = bt
	aB = ca
	aC = b3
	c = b4
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	aD = bu
r:
	dU = m.G1
	cf = 0
	if base.B2i32(dU == cf)|base.B2i32(k == cf) != 0 {
		goto s
	}
	cg = aB
t:
	dX = m.G1
	if dX == 0 {
		goto u
	}
	ch = aD
v:
	as = ch
	J = cg
w:
	dZ = m.G1
	if dZ == 0 {
		goto x
	}
	aE = aC
y:
	d1 = m.G1
	if aE != 0 {
		goto z
	}
	ci = 1
A:
	if ci != 0 {
		goto B
	}
	bv = as
C:
	d5 = m.G1
	if d5 == 0 {
		goto D
	}
	X = bv
	aF = aE
E:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	bw = aF
G:
	ea = m.G1
	if ea != 0 {
		goto H
	}
	aG = base.B2i32(bw == 0)
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	bA = L
	bB = aG
	N = l
	o = aa
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	Y = I
	O = U
	P = V
	Q = W
M:
	aH = X
	cn = bA
	co = J
	R = bB
	bC = T
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto O
	}
	p = cn
	aI = co
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	aJ = aH
R:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	cp = aI
T:
	en = m.G1
	if en != 0 {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Y)))
	cq = eo
V:
	q = cp
	at = cq
W:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	aK = bC
Y:
	er = m.G1
	if aK != 0 {
		goto Z
	}
	cr = 1
aa:
	if cr != 0 {
		goto ab
	}
	bD = at
ac:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
	ab = bD
	aL = aK
ae:
	ew = m.G1
	if ew == 0 {
		goto af
	}
	aM = R
ag:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 5) != 0 {
		goto ah
	}
	aN = aM
ai:
	eB = m.G1
	if eB != 0 {
		goto aj
	}
	eC = base.B2i32(aN == 0)
	if aN == 0 {
		aY = ab
		aZ = d
		a0 = p
		ax = q
		a1 = eC
		a2 = h
		a3 = N
		a4 = aL
		bO = Y
		a5 = O
		a6 = P
		a7 = Q
		goto ak
	}
	cx = 1
al:
	bG = cx
am:
	eD = m.G1
	if eD == 0 {
		goto an
	}
	cz = aL
ao:
	ac = ab
	j = p
	aO = q
	au = bG
	aP = cz
	bH = Y
	aQ = O
	aR = P
	aS = Q
e:
	eE = m.G1
	if eE == 0 {
		goto ap
	}
	aT = d
	bI = aO
	ad = bH
aq:
	eF = m.G1
	if eF == 0 {
		goto ar
	}
	cD = aT
	ae = au
	cE = h
	ah = aQ
	ai = aR
	aj = aS
as:
	cF = cD
	bJ = bI
	af = cE
	S = N
	bK = aP
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto au
	}
	bL = cF
av:
	eI = m.G1
	if eI == 0 {
		goto aw
	}
	aU = bL
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(k == 6) != 0 {
		goto ay
	}
	cG = aU
az:
	eO = m.G1
	if eO != 0 {
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	cH = eP
aB:
	ag = cG
	av = cH
aC:
	eQ = m.G1
	if eQ == 0 {
		goto aD
	}
	aV = bK
aE:
	eS = m.G1
	if aV != 0 {
		goto aF
	}
	cI = 1
aG:
	if cI != 0 {
		goto aH
	}
	aw = av
aI:
	eW = m.G1
	if eW == 0 {
		goto aJ
	}
	aW = aV
aK:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(k == 8) != 0 {
		goto aL
	}
	bM = aW
aM:
	e1 = m.G1
	if bM != 0 {
		goto aN
	}
	cK = 1
aO:
	if cK == 0 {
		goto aP
	}
	cN = ag
	ak = af
	cO = S
	cP = bM
aQ:
	e3 = m.G1
	if e3 == 0 {
		goto aR
	}
	cR = cN
aS:
	cS = cR
	cT = aw
	cU = ae
	cV = ak
	cW = cO
	cX = cP
	cY = ah
	cZ = ai
	c0 = aj
aT:
	e4 = m.G1
	if e4 == 0 {
		goto aU
	}
	aY = ac
	aZ = cS
	a0 = j
	ax = cT
	a1 = cU
	a2 = cV
	a3 = cW
	a4 = cX
	bO = ad
	a5 = cY
	a6 = cZ
	a7 = c0
ak:
	e5 = m.G1
	if e5 == 0 {
		goto aV
	}
	a8 = i
aW:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 9) != 0 {
		goto aX
	}
	a9 = a8
aY:
	if a9 != 0 {
		goto aZ
	}
	c1 = -216
a0:
	fa = m.G1
	if fa == 0 {
		bP = aY
		r = aZ
		c3 = a9
		c4 = a0
		c5 = ax
		c6 = a1
		bo = a2
		c7 = a3
		bQ = a4
		bR = o
		bS = a5
		bT = a6
		bU = a7
		al = c1
		goto a1
	}
	ba = aY
	bb = aZ
	bc = a9
	bd = a0
	be = ax
	bf = a1
	bg = a2
	bh = a3
	bi = a4
	bj = bO
	bk = o
	bl = a5
	bm = a6
	bn = a7
d:
	fb = m.G1
	if fb != 0 {
		goto a2
	}
	c2 = -215
a3:
	bP = ba
	r = bb
	c3 = bc
	c4 = bd
	c5 = be
	c6 = bf
	bo = bg
	c7 = bh
	bQ = bi
	bR = bk
	bS = bl
	bT = bm
	bU = bn
	al = c2
a1:
	fc = m.G1
	if fc == 0 {
		goto a4
	}
	c9 = c3
	bp = g
	bq = c6
	ay = c7
a5:
	K = bP
	da = c9
	bV = c4
	bW = c5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = m.G1
	if fd == 0 {
		goto a7
	}
	br = da
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	bs = br
ba:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(k == 10) != 0 {
		goto bb
	}
	db = bV
bc:
	fl = m.G1
	if fl != 0 {
		goto bd
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	dc = fm
be:
	bX = bs
	am = db
	az = dc
bf:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto bg
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bq)))
	dd = base.B2i32(az == fp)
bh:
	if dd != 0 {
		goto bi
	}
	de = 1
bj:
	if de != 0 {
		goto bk
	}
	bY = az
bl:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	dg = K
	dh = bY
bn:
	fv = m.G1
	if fv == 0 {
		goto bo
	}
	bZ = dg
	b0 = dh
f:
	if uint32(b0) < uint32(r) {
		goto bp
	}
	di = r
bq:
	fw = m.G1
	if fw != 0 {
		goto br
	}
	dj = di
bs:
	an = dj
	ao = al
b:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
bu:
	b1 = ao
g:
	fz = m.G1
	if fz == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 72
	do = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	du = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = dp
	ap = dG
	d = dq
	i = dr
	aq = ds
	g = dt
	L = du
	b2 = dv
	b3 = dw
	b4 = dx
	b5 = dy
	b6 = dz
	T = dA
	b7 = dB
	aa = dC
	U = dD
	V = dE
	W = dF
	goto j
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = H
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = G
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 72
	m.StepsLeft = b
	return 0
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	k = dN
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b9 = aA - 39
	switch b9 {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto by
	case 21:
		ar = 62
		goto c
	default:
	}
	if aA == 123 {
		goto bz
	}
by:
	ar = 0
c:
	bt = base.B2i32(uint32(d) <= uint32(b8))
	ca = b9
	h = ar
	l = b8
	I = -214
	goto n
bz:
	ar = 125
	goto c
bx:
	ar = 41
	goto c
bw:
	ar = 39
	goto c
o:
	if bt != 0 {
		b1 = I
		goto g
	}
	cb = 8
	cc = *(*int32)(unsafe.Add(a, uint32(aq+cb)))
	cd = cc + cb
	dQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 1
	bu = ce
	aB = base.B2i32(dQ != ce)
	aC = cd
	c = cc
	goto p
q:
	if aB != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aD = dT
		goto r
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	as = bu
	J = dS
	goto w
s:
	m.StepsLeft = b - 1
	dV = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = aD
		t = d
		u = i
		v = g
		w = L
		x = aB
		y = aC
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 0
		goto a
	}
	cg = dV
	goto t
u:
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = dY
	goto v
x:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(d0 == as)
	goto y
z:
	ci = d1
	goto A
B:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(k == 1) != 0 {
		goto bA
	}
	ck = as
bB:
	bv = ck
	goto C
bA:
	m.StepsLeft = b - 1
	d3 = Fn8846(m, l, d, c)
	a = m.M
	b = m.StepsLeft
	cj = 1
	d4 = m.G1
	if d4 == cj {
		s = as
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aE
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = cj
		goto a
	}
	ck = d3
	goto bB
D:
	if J == h {
		b1 = I
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	X = bv + l
	aF = d6
	goto E
F:
	m.StepsLeft = b - 1
	d8 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, J, 4, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		s = X
		t = d
		u = i
		v = g
		w = L
		x = J
		y = aF
		z = h
		A = l
		B = T
		C = I
		D = aa
		E = U
		F = V
		G = W
		H = 2
		goto a
	}
	bw = d8
	goto G
H:
	aG = bw
	goto I
J:
	if aG == 0 {
		goto bC
	}
	cm = base.B2i32(J == 45)
	if cm == 0 {
		goto bD
	}
	ed = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ed
		be = J
		bf = cm
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	bx = X
	by = -1
	bz = 2
h:
	bA = base.B2i32(uint32(X) < uint32(d))
	bB = bz
	N = bx
	o = by
	goto K
bC:
	ec = base.B2i32(L == 0)
	if L == 0 {
		ba = X
		bb = d
		bc = i
		bd = ec
		be = J
		bf = aG
		bg = h
		bh = l
		bi = T
		bj = I
		bk = aa
		bl = U
		bm = V
		bn = W
		goto d
	}
	cl = 1
	bx = l
	by = cl
	bz = cl
	goto h
bD:
	bx = l
	by = 1
	bz = 0
	goto h
L:
	if bA != 0 {
		Y = c + 8
		O = c + 12
		P = c + 48
		Q = c + 20
		goto M
	}
	ac = X
	j = d
	aO = J
	au = bB
	aP = T
	bH = I
	aQ = U
	aR = V
	aS = W
	goto e
O:
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = aH
	aI = base.B2i32(eg != 1)
	goto P
Q:
	if aI != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(Q)))
		aJ = ej
		goto R
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	q = ei
	at = 1
	goto W
S:
	m.StepsLeft = b - 1
	el = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		s = aJ
		t = d
		u = i
		v = g
		w = p
		x = aI
		y = R
		z = h
		A = N
		B = bC
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 3
		goto a
	}
	cp = el
	goto T
U:
	cq = aJ
	goto V
X:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = base.B2i32(eq == at)
	goto Y
Z:
	cr = er
	goto aa
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 4) != 0 {
		goto bE
	}
	cs = at
bF:
	bD = cs
	goto ac
bE:
	m.StepsLeft = b - 1
	et = Fn8846(m, p, d, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		s = at
		t = d
		u = i
		v = g
		w = p
		x = q
		y = R
		z = h
		A = N
		B = aK
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 4
		goto a
	}
	cs = et
	goto bF
ad:
	bE = bD + p
	ct = base.B2i32(q == h)
	if ct == 0 {
		goto bG
	}
	bF = ct
bH:
	cv = base.B2i32(R != 2)
	if R != 2 {
		ac = bE
		j = p
		aO = q
		au = R
		aP = bF
		bH = cv
		aQ = O
		aR = P
		aS = Q
		goto e
	}
	ba = bE
	bb = d
	bc = i
	bd = p
	be = q
	bf = R
	bg = h
	bh = N
	bi = bF
	bj = cv
	bk = o
	bl = O
	bm = P
	bn = Q
	goto d
bI:
	ab = bE
	aL = cu
	goto ae
bG:
	cu = base.B2i32(q != 41)
	if q != 41 {
		goto bI
	}
	bF = cu
	goto bH
af:
	cw = 0
	if R == cw {
		bG = cw
		goto am
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	aM = ex
	goto ag
ah:
	m.StepsLeft = b - 1
	ez = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, q, 4, c)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = ab
		t = d
		u = i
		v = g
		w = p
		x = q
		y = aM
		z = h
		A = N
		B = aL
		C = Y
		D = o
		E = O
		F = P
		G = Q
		H = 5
		goto a
	}
	aN = ez
	goto ai
aj:
	cx = aN
	goto al
an:
	cy = base.B2i32(uint32(ab) < uint32(d))
	if uint32(ab) < uint32(d) {
		aH = ab
		cn = p
		co = q
		R = bG
		bC = cy
		goto N
	}
	cz = cy
	goto ao
ap:
	cA = -215
	cB = base.B2i32(aO == h)
	if cB != 0 {
		aT = base.B2i32(au == 0)
		bI = cB
		ad = cA
		goto aq
	}
	an = d
	ao = cA
	goto b
ar:
	if aT != 0 {
		cS = aT
		cT = bI
		cU = au
		cV = h
		cW = N
		cX = aP
		cY = aQ
		cZ = aR
		c0 = aS
		goto aT
	}
	cC = base.B2i32(uint32(N) < uint32(j))
	if cC != 0 {
		cD = cC
		ae = c + 8
		cE = 0
		ah = c + 12
		ai = c + 48
		aj = c + 20
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	an = j
	ao = ad
	goto b
au:
	eH = *(*int32)(unsafe.Add(a, uint32(ae)))
	bL = base.B2i32(eH != 1)
	goto av
aw:
	if bL != 0 {
		eK = *(*int32)(unsafe.Add(a, uint32(aj)))
		aU = eK
		goto ax
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ag = eJ
	av = 1
	goto aC
ay:
	m.StepsLeft = b - 1
	eM = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = ac
		t = aU
		u = i
		v = g
		w = j
		x = bJ
		y = ae
		z = af
		A = S
		B = bK
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 6
		goto a
	}
	cG = eM
	goto az
aA:
	cH = bJ
	goto aB
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	aV = base.B2i32(eR == av)
	goto aE
aF:
	cI = eS
	goto aG
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(k == 7) != 0 {
		goto bJ
	}
	cJ = av
bK:
	aw = cJ
	goto aI
bJ:
	m.StepsLeft = b - 1
	eU = Fn8846(m, S, j, c)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = av
		y = ae
		z = af
		A = S
		B = aV
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 7
		goto a
	}
	cJ = eU
	goto bK
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aW = eX
	goto aK
aL:
	m.StepsLeft = b - 1
	eZ = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ag, 4, c)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		s = ac
		t = ag
		u = i
		v = g
		w = j
		x = aw
		y = ae
		z = af
		A = S
		B = aW
		C = ad
		D = o
		E = ah
		F = ai
		G = aj
		H = 8
		goto a
	}
	bM = eZ
	goto aM
aN:
	cK = e1
	goto aO
aP:
	e2 = base.I32_div_u_s(-2147483601-ag, int32(10))
	bN = base.B2i32(uint32(af) <= uint32(e2))
	if bN == 0 {
		goto bL
	}
	cL = af*10 + ag - 48
	aX = aw + S
	cM = base.B2i32(uint32(aX) < uint32(j))
	if uint32(aX) < uint32(j) {
		cF = cM
		bJ = aw
		af = cL
		S = aX
		bK = bN
		goto at
	}
	cN = cM
	ak = cL
	cO = aX
	cP = bN
	goto aQ
bL:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	m.StepsLeft = b
	return -200
aR:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak < 0 {
		goto bM
	}
	if ak == 0 {
		an = j
		ao = ad
		goto b
	}
	cQ = ak * o
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	cR = cQ
	goto aS
bM:
	m.StepsLeft = b
	return -200
aU:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(ap))) = ac
	m.StepsLeft = b
	return 0
aV:
	e6 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	a8 = e6
	goto aW
aX:
	m.StepsLeft = b - 1
	e8 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, ax, 12, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		s = aY
		t = aZ
		u = a8
		v = g
		w = a0
		x = ax
		y = a1
		z = a2
		A = a3
		B = a4
		C = bO
		D = o
		E = a5
		F = a6
		G = a7
		H = 9
		goto a
	}
	a9 = e8
	goto aY
aZ:
	c1 = -215
	goto a0
a2:
	c2 = bj
	goto a3
a4:
	c8 = base.B2i32(uint32(bP) < uint32(r))
	if c8 != 0 {
		c9 = c8
		bp = c + 20
		bq = c + 12
		ay = c + 8
		goto a5
	}
	an = r
	ao = al
	goto b
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(ay)))
	br = base.B2i32(fe != 1)
	goto a8
a9:
	if br != 0 {
		fh = *(*int32)(unsafe.Add(a, uint32(bp)))
		bs = fh
		goto ba
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bX = br
	am = fg
	az = 1
	goto bf
bb:
	m.StepsLeft = b - 1
	fj = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = K
		t = r
		u = bs
		v = bp
		w = bV
		x = bW
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 10
		goto a
	}
	db = fj
	goto bc
bd:
	dc = bW
	goto be
bg:
	dd = bX
	goto bh
bi:
	de = fn
	goto bj
bk:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(k == 11) != 0 {
		goto bN
	}
	df = az
bO:
	bY = df
	goto bl
bN:
	m.StepsLeft = b - 1
	fr = Fn8846(m, K, r, c)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		s = K
		t = r
		u = bX
		v = bp
		w = am
		x = az
		y = bq
		z = bo
		A = ay
		B = bQ
		C = al
		D = bR
		E = bS
		F = bT
		G = bU
		H = 11
		goto a
	}
	df = fr
	goto bO
bm:
	Z = K + bY
	if am == bo {
		bZ = K
		b0 = Z
		goto f
	}
	if am == 41 {
		bZ = K
		b0 = Z
		goto f
	}
	fu = base.B2i32(uint32(Z) < uint32(r))
	if uint32(Z) < uint32(r) {
		K = Z
		da = fu
		bV = am
		bW = Z
		goto a6
	}
	dg = Z
	dh = Z
	goto bn
bo:
	an = r
	ao = al
	goto b
bp:
	di = bZ
	goto bq
br:
	dj = am
	goto bs
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = an
	*(*int32)(unsafe.Add(a, uint32(aq+40))) = fy
	goto bu
bv:
	m.StepsLeft = b
	return b1
}
func Fn8947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cy, cz, cA, cB, cC, s, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, am, d, z, aR, bg, bh, bi, bj, aS, bk, F, cO, cP, cQ int32
	var cR, cS, cT, cU, g, cV, cW, bl, bm, aT, G, e, cX, bn, bo, bp int32
	var cY, aU, an, c, cZ, c0, c1, ao, c2, bq, c3, c4, br, c5, c6, bs int32
	var H, W, c7, c8, ap, c9, bt, da, db, bu, dc, bv, aV, dd, bw, de int32
	var J, h, K, df, dg, bx, by, dh, bz, aW, X, aq, A, di, dj, dk int32
	var ar, dl, dm, dn, bA, do, dp, bB, Y, as, dq, dr, ds, bC, bD, dt int32
	var du, dv, bE, aX, dw, bF, bG, dx, bH, aY, at, B, au, dy, dz, dA int32
	var av, dB, dC, dD, bI, dE, dF, bJ, Z, P, dG, dH, aa, dI, bK, dJ int32
	var dK, dL, bL, aZ, dM, dN, dO, aw, dP, ax, ay, dQ, dR, dS, ab, dT int32
	var dU, dV, bM, bN, bO, bP, az, dW, C, a0, aA, v, a1, Q, dX, dY int32
	var bQ, bR, dZ, a2, aB, aC, d0, d1, d2, aD, d3, d4, d5, bS, d6, d7 int32
	var bT, aE, ac, d8, d9, ad, ea, bU, eb, ec, ed, bV, aF, ee, bW, aG int32
	var ae, af, aH, a3, aI, ef, bX, bY, bZ, w, b0, b1, x, b2, ag, eg int32
	var b3, eh, b4, a4, aJ, L, ei, ej, ek, aK, el, em, en, b5, eo, ep int32
	var b6, ah, I, eq, er, es, b7, b8, et, eu, ev, b9, a5, ew, ex, ey int32
	var aL, ez, aM, aN, eA, eB, eC, ai, eD, eE, eF, ca, cb, cc, cd, aO int32
	var eG, R, t, f, S, T, U, eH, eI, aP, eJ, ce, eK, eL, cf, eM int32
	var eN, cg, ch, ci, cj, eO, a6, ck, cl, a7, eP, aj, eQ, eR, eS, eT int32
	var eU, N, eV, eW, eX, eY, eZ, e0, e1, D, aQ, ak, cm, cn, co, cp int32
	var e2, e3, e4, e5, e6, e7, e8, a8, e9, fa, a9, fb, fc, fd, ba, al int32
	var bb, bc, fe, cq, ff, fg, fh, fi, fj, bd, be, bf, fk, cr, fl, fm int32
	var cs, ct, cu, cv, fn, fo, fp, fq, fr, fs, O, ft, fu, fv, fw, V int32
	var fx, cw, q, r, fy, fz, cx, y, fA, i, j, k, l, n, o, p int32
	var fB, fC, fD, fE, fF, fG, u, fH, fI, fJ int32
	E = 0
	cy = m.G1
	if cy == 2 {
		goto i
	}
	am = l0
	d = l1
	z = l2
	aR = l3
	bg = E
	bh = E
	bi = E
	bj = E
	aS = E
	bk = E
	F = E
j:
	cO = m.G1
	if cO == 2 {
		goto k
	}
	g = E
l:
	cV = m.G1
	if cV == 0 {
		goto m
	}
	aT = bg
	G = bh
	e = bk
n:
	cX = m.G1
	if cX == 0 {
		goto o
	}
	aU = aT
	an = bi
	c = bj
p:
	cZ = m.G1
	if cZ == 0 {
		goto q
	}
	ao = aU
r:
	c2 = m.G1
	bq = 0
	if base.B2i32(c2 == bq)|base.B2i32(g == bq) != 0 {
		goto s
	}
	br = ao
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	bs = an
v:
	H = br
	W = bs
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	ap = aS
y:
	c9 = m.G1
	if ap != 0 {
		goto z
	}
	bt = 1
A:
	if bt != 0 {
		goto B
	}
	aV = W
C:
	dd = m.G1
	if dd == 0 {
		goto D
	}
	J = G
	h = aV
	K = ap
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	aW = H
	X = J
	aq = K
	A = F
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	ar = aW
I:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	bA = aq
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	bB = ar
M:
	Y = bB
	as = bA
N:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bC = base.B2i32(ds == Y)
P:
	if bC != 0 {
		goto Q
	}
	bD = 1
R:
	if bD != 0 {
		goto S
	}
	aX = Y
T:
	dw = m.G1
	if dw == 0 {
		goto U
	}
	aY = aX
	at = X
	B = h
	au = as
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	av = aY
X:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	bI = at
Z:
	dE = m.G1
	if dE == 0 {
		goto aa
	}
	bJ = av
ab:
	Z = bJ
	P = bI
ac:
	dG = m.G1
	if dG == 0 {
		goto ad
	}
	aa = au
ae:
	dI = m.G1
	if aa != 0 {
		goto af
	}
	bK = 1
ag:
	if bK != 0 {
		goto ah
	}
	aZ = Z
ai:
	dM = m.G1
	if dM == 0 {
		goto aj
	}
	aw = aZ
ak:
	dP = m.G1
	if dP == 0 {
		goto al
	}
	ax = aw
	ay = P
am:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	ab = ay
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	bM = d
	bN = ab
aq:
	bO = bM
	bP = ax
	az = bN
ar:
	dW = m.G1
	if dW == 0 {
		goto as
	}
	C = bO
	a0 = bP
	aA = az
	v = B
	a1 = aa
	Q = A
at:
	dX = m.G1
	if dX == 0 {
		goto au
	}
	a2 = a0
	aB = aA
	aC = a1
av:
	d0 = m.G1
	if d0 == 0 {
		goto aw
	}
	aD = a2
ax:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 7) != 0 {
		goto ay
	}
	bS = aD
az:
	d6 = m.G1
	if d6 == 0 {
		goto aA
	}
	bT = aB
aB:
	aE = bS
	ac = bT
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	ad = aC
aE:
	ea = m.G1
	if ad != 0 {
		goto aF
	}
	bU = 1
aG:
	if bU != 0 {
		goto aH
	}
	aF = ac
aI:
	ee = m.G1
	if ee == 0 {
		goto aJ
	}
	aG = C
	ae = aE
	af = aF
	aH = v
	a3 = ad
	aI = Q
aK:
	ef = m.G1
	if ef == 0 {
		goto aL
	}
	bZ = a3
aM:
	w = aG
	b0 = ae
	b1 = af
	x = aH
	b2 = bZ
	ag = aI
aN:
	eg = m.G1
	if eg == 0 {
		goto aO
	}
	a4 = b0
	aJ = b1
	L = b2
aP:
	ei = m.G1
	if ei == 0 {
		goto aQ
	}
	aK = a4
aR:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 9) != 0 {
		goto aS
	}
	b5 = aJ
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
	b6 = aK
aV:
	ah = b6
	I = b5
aW:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	es = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b7 = base.B2i32(es == ah)
aY:
	if b7 != 0 {
		goto aZ
	}
	b8 = 1
a0:
	if b8 != 0 {
		goto a1
	}
	a5 = ah
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	aL = a5
a4:
	ez = m.G1
	if ez == 0 {
		goto a5
	}
	aM = aL
	aN = I
a6:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 11) != 0 {
		goto a7
	}
	ai = aN
a8:
	eD = m.G1
	if eD == 0 {
		goto a9
	}
	ca = w
	cb = ai
ba:
	cc = ca
	cd = aM
	aO = cb
bb:
	eG = m.G1
	if eG == 0 {
		goto bc
	}
	R = cc
	t = cd
	f = aO
	S = x
	T = L
	U = ag
d:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	aP = R
be:
	eJ = m.G1
	if eJ == 0 {
		goto bf
	}
	a7 = aP
bg:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(g == 12) != 0 {
		goto bh
	}
bi:
	V = a7
e:
	fx = m.G1
	if fx != 0 {
		goto bj
	}
	cw = t
bk:
	q = cw
	r = f
b:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	cx = r
bm:
	y = cx
c:
	fA = m.G1
	if fA == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 44
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = cD
	d = cN
	z = cE
	aR = cF
	bg = cG
	bh = cH
	bi = cI
	bj = cJ
	aS = cK
	bk = cL
	F = cM
	goto j
a:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = p
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 44
	m.StepsLeft = b
	return 0
k:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	g = cU
	goto l
m:
	cW = m.G0
	bl = cW - 16
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = base.B2i32(uint32(bm) < uint32(d))
	G = bm
	e = bl
	goto n
o:
	if aT != 0 {
		bn = 1
		bo = 8
		bp = *(*int32)(unsafe.Add(a, uint32(z+bo)))
		cY = *(*int32)(unsafe.Add(a, uint32(bp+bo)))
		aU = base.B2i32(cY != bn)
		an = bn
		c = bp
		goto p
	}
	y = -104
	goto c
q:
	if aU != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ao = c1
		goto r
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = c0
	W = an
	goto w
s:
	m.StepsLeft = b - 1
	c3 = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, G, d, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = ao
		k = G
		l = an
		n = aS
		o = F
		p = 0
		goto a
	}
	br = c3
	goto t
u:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bs = c6
	goto v
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = base.B2i32(W == c8)
	goto y
z:
	bt = c9
	goto A
B:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 1) != 0 {
		goto bo
	}
	bv = W
bp:
	aV = bv
	goto C
bo:
	m.StepsLeft = b - 1
	db = Fn8846(m, G, d, c)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dc = m.G1
	if dc == bu {
		i = d
		j = H
		k = G
		l = W
		n = ap
		o = F
		p = bu
		goto a
	}
	bv = db
	goto bp
D:
	bw = G + aV
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw
	de = *(*int32)(unsafe.Add(a, uint32(z+12)))
	J = de
	h = bw
	K = H - 67
	goto E
F:
	switch K {
	case 0:
		C = d
		a0 = H
		aA = J
		v = h
		a1 = K
		Q = F
		goto at
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		R = d
		t = H
		f = J
		S = h
		T = K
		U = F
		goto d
	case 10:
	default:
		aG = d
		ae = H
		af = J
		aH = h
		a3 = K
		aI = F
		goto aK
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	if dg&16 == 0 {
		R = d
		t = H
		f = J
		S = h
		T = K
		U = F
		goto d
	}
	bx = -105
	if uint32(d) <= uint32(h) {
		y = bx
		goto c
	}
	by = c + 8
	dh = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = 1
	aW = bz
	X = bx
	aq = base.B2i32(dh != bz)
	A = by
	goto G
H:
	if aq != 0 {
		dk = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ar = dk
		goto I
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Y = aW
	as = dj
	goto N
J:
	m.StepsLeft = b - 1
	dm = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = d
		j = ar
		k = X
		l = h
		n = aq
		o = A
		p = 2
		goto a
	}
	bA = dm
	goto K
L:
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	bB = dp
	goto M
O:
	bC = A
	goto P
Q:
	bD = dq
	goto R
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto bq
	}
	bE = Y
br:
	aX = bE
	goto T
bq:
	m.StepsLeft = b - 1
	du = Fn8846(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = d
		j = Y
		k = X
		l = h
		n = as
		o = A
		p = 3
		goto a
	}
	bE = du
	goto br
U:
	if as != 45 {
		goto bs
	}
	bF = aX + h
	if uint32(d) <= uint32(bF) {
		y = X
		goto c
	}
	bG = c + 8
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 1
	aY = bH
	at = base.B2i32(dx != bH)
	B = bF
	au = bG
	goto V
bs:
	y = -108
	goto c
W:
	if at != 0 {
		dA = *(*int32)(unsafe.Add(a, uint32(c+20)))
		av = dA
		goto X
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Z = aY
	P = dz
	goto ac
Y:
	m.StepsLeft = b - 1
	dC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, B, d, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		i = d
		j = av
		k = at
		l = B
		n = au
		o = A
		p = 4
		goto a
	}
	bI = dC
	goto Z
aa:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	bJ = dF
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	dH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = base.B2i32(dH == Z)
	goto ae
af:
	bK = dI
	goto ag
ah:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto bt
	}
	bL = Z
bu:
	aZ = bL
	goto ai
bt:
	m.StepsLeft = b - 1
	dK = Fn8846(m, B, d, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = d
		j = Z
		k = P
		l = B
		n = aa
		o = A
		p = 5
		goto a
	}
	bL = dK
	goto bu
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aZ + B
	dN = *(*int32)(unsafe.Add(a, uint32(z+12)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+16)))
	aw = base.B2i32(P != dO)
	goto ak
al:
	if aw != 0 {
		bO = d
		bP = aw
		az = P
		goto ar
	}
	ax = e + 8
	ay = e + 12
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn8947(m, ax, d, z, ay)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = d
		j = ax
		k = ay
		l = B
		n = aa
		o = A
		p = 6
		goto a
	}
	ab = dR
	goto ao
ap:
	dU = base.B2i32(ab < 0)
	if ab < 0 {
		y = ab
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = dU
	bN = dV
	goto aq
as:
	q = az&127 | 128
	r = az
	goto b
au:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aA+5))))
	if dY&8 == 0 {
		R = C
		t = a0
		f = aA
		S = v
		T = a1
		U = Q
		goto d
	}
	if !(uint32(C) <= uint32(v)) {
		bQ = 1
		bR = c + 8
		dZ = *(*int32)(unsafe.Add(a, uint32(bR)))
		a2 = base.B2i32(dZ != bQ)
		aB = bQ
		aC = bR
		goto av
	}
	y = -106
	goto c
aw:
	if a2 != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aD = d2
		goto ax
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = d1
	ac = aB
	goto aC
ay:
	m.StepsLeft = b - 1
	d4 = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, v, C, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		i = C
		j = aD
		k = aB
		l = v
		n = aC
		o = Q
		p = 7
		goto a
	}
	bS = d4
	goto az
aA:
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bT = d7
	goto aB
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = base.B2i32(ac == d9)
	goto aE
aF:
	bU = ea
	goto aG
aH:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 8) != 0 {
		goto bv
	}
	bV = ac
bw:
	aF = bV
	goto aI
bv:
	m.StepsLeft = b - 1
	ec = Fn8846(m, v, C, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = C
		j = aE
		k = ac
		l = v
		n = ad
		o = Q
		p = 8
		goto a
	}
	bV = ec
	goto bw
aJ:
	bW = base.B2i32(aE != 45)
	if bW != 0 {
		y = -109
		goto c
	}
	w = C
	b0 = bW
	b1 = aF
	x = aF + v
	b2 = ad
	ag = Q
	goto aN
aL:
	if ae != 99 {
		R = aG
		t = ae
		f = af
		S = aH
		T = a3
		U = aI
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bY = base.B2i32(bX&8 == 0)
	if bX&8 == 0 {
		R = aG
		t = ae
		f = af
		S = aH
		T = bY
		U = aI
		goto d
	}
	bZ = bY
	goto aM
aO:
	if !(uint32(w) <= uint32(x)) {
		b3 = c + 8
		eh = *(*int32)(unsafe.Add(a, uint32(b3)))
		b4 = 1
		a4 = b4
		aJ = base.B2i32(eh != b4)
		L = b3
		goto aP
	}
	y = -106
	goto c
aQ:
	if aJ != 0 {
		ek = *(*int32)(unsafe.Add(a, uint32(c+20)))
		aK = ek
		goto aR
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = a4
	I = ej
	goto aW
aS:
	m.StepsLeft = b - 1
	em = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, x, w, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = w
		j = aK
		k = aJ
		l = x
		n = L
		o = ag
		p = 9
		goto a
	}
	b5 = em
	goto aT
aU:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	b6 = ep
	goto aV
aX:
	b7 = L
	goto aY
aZ:
	b8 = eq
	goto a0
a1:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 10) != 0 {
		goto bx
	}
	b9 = ah
by:
	a5 = b9
	goto a2
bx:
	m.StepsLeft = b - 1
	eu = Fn8846(m, x, w, c)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = w
		j = ah
		k = I
		l = x
		n = L
		o = ag
		p = 10
		goto a
	}
	b9 = eu
	goto by
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5 + x
	if I != 63 {
		ex = *(*int32)(unsafe.Add(a, uint32(z+12)))
		ey = *(*int32)(unsafe.Add(a, uint32(ex+16)))
		aL = base.B2i32(I != ey)
		goto a4
	}
	q = 127
	r = I
	goto b
a5:
	if aL != 0 {
		cc = w
		cd = aL
		aO = I
		goto bb
	}
	aM = e + 8
	aN = e + 12
	goto a6
a7:
	m.StepsLeft = b - 1
	eB = Fn8947(m, aM, w, z, aN)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = w
		j = aM
		k = aN
		l = x
		n = L
		o = ag
		p = 11
		goto a
	}
	ai = eB
	goto a8
a9:
	eE = base.B2i32(ai < 0)
	if ai < 0 {
		y = ai
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ca = eE
	cb = eF
	goto ba
bc:
	q = aO & 159
	r = aO
	goto b
bd:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	aP = base.B2i32(eI&4 == 0)
	goto be
bf:
	if aP != 0 {
		V = aP
		goto e
	}
	switch t - 97 {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	case 4:
		goto bB
	case 5:
		goto bC
	case 13:
		q = 10
		r = f
		goto b
	case 17:
		goto bD
	case 19:
		goto bE
	case 21:
		goto bF
	}
	eL = base.B2i32(uint32(t&-33-91) < 4294967270)
	if uint32(t&-33-91) < 4294967270 {
		V = eL
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, _consts[77]))
	eM = base.B2i32(cf == 4226)
	if cf == 4226 {
		V = eM
		goto e
	}
	eN = m.G0
	cg = *(*int32)(unsafe.Add(a, _consts[43]))
	if cg != 0 {
		a6 = cg
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(eN-16)+12)) = ch
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(ch+28)))
	if cj == ci {
		a6 = ci
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	a6 = eO
f:
	ck = *(*int32)(unsafe.Add(a, uint32(a6+312)))
	cl = base.B2i32(ck&-3 == 0)
	if ck&-3 == 0 {
		V = cl
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	a7 = cl
	goto bg
bF:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	eK = base.B2i32(ce&32 == 0)
	if ce&32 == 0 {
		V = eK
		goto e
	}
	q = 11
	r = f
	goto b
bB:
	q = 27
	r = f
	goto b
bA:
	q = 8
	r = f
	goto b
bz:
	q = 7
	r = f
	goto b
bC:
	q = 12
	r = f
	goto b
bD:
	q = 13
	r = f
	goto b
bE:
	q = 9
	r = f
	goto b
bh:
	aj = 0
	eQ = m.G1
	if eQ == 2 {
		goto bG
	}
	D = z
	aQ = 16900400
	ak = e
	cm = aj
	cn = aj
	co = aj
	cp = aj
bH:
	e2 = m.G1
	if e2 == 2 {
		goto bI
	}
	a8 = aj
bJ:
	e9 = m.G1
	if e9 == 0 {
		goto bK
	}
	ba = cm
	al = cn
	bb = co
	bc = cp
bL:
	fe = m.G1
	cq = 0
	if base.B2i32(fe == cq)|base.B2i32(a8 == cq) != 0 {
		goto bM
	}
bN:
	fg = m.G1
	if fg == 0 {
		goto bO
	}
	bd = D
	be = aQ
	bf = ak
bP:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(a8 == 1) != 0 {
		goto bQ
	}
bR:
	fm = m.G1
	if fm == 0 {
		goto bS
	}
g:
	fw = m.G1
	if fw == 1 {
		i = a7
		j = t
		k = f
		l = S
		n = T
		o = U
		p = 12
		goto a
	}
	goto bi
bG:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 28
	eU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	eW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	D = eV
	aQ = eW
	ak = eX
	cm = e1
	cn = eY
	co = eZ
	cp = e0
	goto bH
h:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = cv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = ba
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 28
	goto g
bI:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a8 = e8
	goto bJ
bK:
	fa = m.G0
	a9 = fa - 272
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+268)) = ak
	fb = *(*int32)(unsafe.Add(a, uint32(D+32)))
	fc = *(*int32)(unsafe.Add(a, uint32(D+8)))
	fd = *(*int32)(unsafe.Add(a, uint32(D+36)))
	ba = fd
	al = a9
	bb = fc
	bc = fb
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn8886(m, al, 256, bb, bc, ba, aQ, ak)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		cs = D
		ct = aQ
		cu = ak
		cv = 0
		goto h
	}
	goto bN
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(D+128)))
	fi = *(*int32)(unsafe.Add(a, uint32(D+120)))
	fj = *(*int32)(unsafe.Add(a, uint32(D+124)))
	bd = fj
	be = fh
	bf = fi
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn8651(m, be, bf, bd, al)
	a = m.M
	b = m.StepsLeft
	cr = 1
	fl = m.G1
	if fl == cr {
		cs = bd
		ct = be
		cu = bf
		cv = cr
		goto h
	}
	goto bR
bS:
	m.G0 = al + 272
	goto g
bj:
	cw = V
	goto bk
bl:
	fz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = fz
	*(*int32)(unsafe.Add(a, uint32(aR))) = q
	cx = 0
	goto bm
bn:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dJ, dK, dL, dM, dN, e, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, c, j, y, z, b3, b4 int32
	var bg, bh, bi, bj, bk, b5, bl, bm, bn, b6, bo, bp, bq, d7, d8, d9 int32
	var ea, eb, ec, ed, A, ee, ef, aR, b7, b8, eg, eh, br, aS, l, s int32
	var ei, b9, ej, ek, X, el, em, ca, cb, t, K, u, v, Y, bs, bt int32
	var aT, Z, aU, aa, ab, ac, en, eo, ep, aV, h, eq, cc, cd, aW, aX int32
	var w, er, ce, cf, es, cg, ch, ci, n, o, p, q, cj, k, ck, et int32
	var eu, bu, aY, ev, cl, bv, cm, cn, ew, ex, aZ, a0, ey, ez, co, eA int32
	var N, eB, bw, eC, eD, eE, cp, ad, cq, eF, ae, cr, a1, cs, ct, cu int32
	var cv, cw, cx, bx, cy, by, bz, bA, bB, eG, cz, bC, bD, O, P, a2 int32
	var a3, a4, eH, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, eI, cK, Q int32
	var i, R, B, C, D, E, eJ, bE, eK, cL, a5, eL, af, bF, bG, ag int32
	var ah, ai, aj, ak, eM, eN, eO, F, eP, a6, cM, eQ, cN, cO, cP, cQ int32
	var al, cR, eR, eS, eT, eU, eV, a7, cS, cT, cU, cV, cW, cX, cY, bH int32
	var cZ, am, bI, bJ, bK, bL, bM, bN, eW, c0, c1, bO, bP, bQ, c2, bR int32
	var bS, bT, bU, bV, bW, eX, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, eY, dn, do, d, S, T int32
	var U, V, a8, I, L, x, a9, G, r, an, ao, ap, aq, ar, as, at int32
	var au, eZ, ba, bb, e0, e1, e2, bX, e3, e4, W, e5, e6, bc, e7, e8 int32
	var e9, dp, bY, dq, dr, ds, fa, dt, bZ, du, J, dv, fb, dw, dx, dy int32
	var H, fc, fd, fe, ff, bd, dz, be, bf, fg, fh, av, dA, fi, dB, fj int32
	var aw, fk, fl, dC, dD, fm, fn, dE, b0, dF, fo, dG, dH, b1, b2, fp int32
	var dI, fq, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fr, fs, ft, fu, fv, fw, f, fx, fy, fz int32
	g = 0
	dJ = m.G1
	if dJ == 2 {
		goto j
	}
	c = l0
	j = l1
	y = l2
	z = l3
	b3 = g
	b4 = g
	bg = g
	bh = g
	bi = g
	bj = g
	bk = g
	b5 = g
	bl = g
	bm = g
	bn = g
	b6 = g
	bo = g
	bp = g
	bq = g
k:
	d7 = m.G1
	if d7 == 2 {
		goto l
	}
	A = g
m:
	ee = m.G1
	if ee == 0 {
		goto n
	}
	br = b3
	aS = b4
	l = b5
	s = b6
o:
	ei = m.G1
	b9 = 0
	if base.B2i32(ei == b9)|base.B2i32(A == b9) != 0 {
		goto p
	}
	X = bg
q:
	el = m.G1
	if el == 0 {
		goto r
	}
	cb = aS
	t = X
	K = bk
	u = bl
	v = bm
s:
	Y = br
	bs = cb
	bt = bh
	aT = bi
	Z = bj
	aU = bn
	aa = bo
	ab = bp
	ac = bq
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto t
	}
	aV = bs
	h = bt
u:
	eq = m.G1
	if eq == 0 {
		goto v
	}
	aW = aV
	aX = aT
	w = aU
w:
	er = m.G1
	if er == 0 {
		goto x
	}
	ch = Y
	ci = aW
	n = aa
	o = ab
	p = ac
y:
	q = ch
	cj = ci
	k = aX
	ck = Z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto A
	}
	bu = cj
	aY = ck
B:
	ev = m.G1
	if ev == 0 {
		goto C
	}
	aZ = bu
	a0 = aY
D:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	N = a0
F:
	eB = m.G1
	if eB == 0 {
		goto G
	}
	cp = aZ
H:
	ad = cp
	cq = N
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	ct = q
	cu = ad
	cv = k
	cw = cq
K:
	cx = ct
	bx = cu
	cy = cv
	by = cw
	bz = n
	bA = o
	bB = p
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	bC = cx
	bD = bx
	O = cy
	P = by
	a2 = bz
	a3 = bA
	a4 = bB
i:
	eH = m.G1
	if eH == 0 {
		goto N
	}
	cB = bC
	cC = bD
O:
	cD = cB
	cE = cC
	cF = O
	cG = P
	cH = a2
	cI = a3
	cJ = a4
P:
	eI = m.G1
	if eI != 0 {
		goto Q
	}
	cK = -2
R:
	Q = cD
	i = cK
	R = cF
	B = cG
	C = cH
	D = cI
	E = cJ
b:
	eJ = m.G1
	if eJ == 0 {
		goto S
	}
	af = Q
	bF = i
	bG = R
	ag = B
	ah = w
	ai = C
	aj = D
	ak = E
T:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(A == 2) != 0 {
		goto U
	}
	F = bG
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	cM = bF
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	cU = j
	cV = af
	cW = cM
	cX = h
Z:
	cY = cU
	bH = cV
	cZ = cW
	am = cX
	bI = F
	bJ = ag
	bK = ah
	bL = ai
	bM = aj
	bN = ak
aa:
	eW = m.G1
	if eW == 0 {
		goto ab
	}
	bO = cY
	bP = bH
	bQ = cZ
	c2 = am
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
	bW = bN
ac:
	eX = m.G1
	if eX == 0 {
		goto ad
	}
	c4 = c
	c5 = bO
	c6 = y
	c7 = z
	c8 = bP
	c9 = bQ
	da = t
	db = c2
	dc = bR
	dd = bS
	de = l
	df = A
	dg = u
	dh = v
	di = bT
	dj = s
	dk = bU
	dl = bV
	dm = bW
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	dn = c8
	do = K
ag:
	d = c4
	S = c5
	T = c6
	U = c7
	V = dn
	a8 = c9
	I = da
	L = db
	x = dc
	a9 = dd
	G = do
	r = de
	an = df
	ao = dg
	ap = dh
	aq = di
	ar = dj
	as = dk
	at = dl
	au = dm
e:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	ba = a8
	bb = a9
ai:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(an == 3) != 0 {
		goto aj
	}
	bX = T
ak:
	e3 = m.G1
	if e3 == 0 {
		goto al
	}
	W = V
am:
	e5 = m.G1
	if e5 == 0 {
		goto an
	}
	bc = L
ao:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(an == 4) != 0 {
		goto ap
	}
aq:
	e9 = m.G1
	if e9 == 0 {
		goto ar
	}
	bf = bc
as:
	fg = m.G1
	if fg == 0 {
		goto at
	}
	av = W
	dA = bf
au:
	fi = m.G1
	if fi == 0 {
		goto av
	}
a:
	fq = m.G1
	if fq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 76
	dN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dO
	j = d6
	y = dP
	z = dQ
	b3 = dR
	b4 = dS
	bg = dT
	bh = dU
	bi = dV
	bj = dX
	bk = dW
	b5 = dY
	bl = dZ
	bm = d0
	bn = d1
	b6 = d2
	bo = d3
	bp = d4
	bq = d5
	goto k
c:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aQ
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aP
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 76
	m.StepsLeft = b
	return 0
l:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	A = ed
	goto m
n:
	ef = m.G0
	aR = ef - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = j
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = b7
	b8 = c + 8
	eg = *(*int32)(unsafe.Add(a, uint32(b8)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+4)))
	br = b7
	aS = eh
	l = aR
	s = b8
	goto o
p:
	m.StepsLeft = b - 1
	ej = m.T0[aS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ax = c
		ay = j
		az = y
		aA = z
		aB = br
		aC = aS
		aD = bg
		aE = bh
		aF = bi
		aG = bj
		aH = bk
		aI = l
		aJ = bl
		aK = bm
		aL = bn
		aM = s
		aN = bo
		aO = bp
		aP = bq
		aQ = 0
		goto c
	}
	X = ej
	goto q
r:
	em = base.B2i32(X == -1)
	if X == -1 {
		goto ax
	}
	ca = X
ay:
	cb = em
	t = ca
	K = c + 20
	u = c + 16
	v = c + 3
	goto s
ax:
	ca = 0
	goto ay
t:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aV = base.B2i32(4 < uint32(ep))
	h = eo
	goto u
v:
	if aV != 0 {
		af = Y
		bF = aV
		bG = aT
		ag = Z
		ah = aU
		ai = aa
		aj = ab
		ak = ac
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = base.B2i32(uint32(cd) <= uint32(cc))
	aX = cc
	w = cd
	goto w
x:
	if aW != 0 {
		cx = Y
		bx = aW
		cy = aX
		by = Z
		bz = aa
		bA = ab
		bB = ac
		goto L
	}
	ce = 12
	cf = c + ce
	es = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ch = h + aX*ce
	ci = cg
	n = cf
	o = es
	p = cg
	goto y
A:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = 0
	aY = base.B2i32(eu != t)
	goto B
C:
	if aY != 0 {
		ad = bu
		cq = aY
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bv = base.B2i32(cl != j)
	if bv != 0 {
		ew = *(*int32)(unsafe.Add(a, uint32(s)))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)))
		aZ = cl
		a0 = ex
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	cn = base.B2i32(h != cm)
	if h != cm {
		cD = cn
		cE = k
		cF = k
		cG = bv
		cH = n
		cI = o
		cJ = p
		goto P
	}
	Q = cn
	i = k
	R = k
	B = bv
	C = n
	D = o
	E = p
	goto b
E:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	b = m.StepsLeft
	co = 1
	eA = m.G1
	if eA == co {
		ax = c
		ay = j
		az = y
		aA = z
		aB = q
		aC = aZ
		aD = t
		aE = h
		aF = k
		aG = a0
		aH = K
		aI = l
		aJ = u
		aK = v
		aL = w
		aM = s
		aN = n
		aO = o
		aP = p
		aQ = co
		goto c
	}
	N = ez
	goto F
G:
	bw = -2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if p != eC {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if w != eD {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != eE {
		Q = q
		i = bw
		R = k
		B = N
		C = n
		D = o
		E = p
		goto b
	}
	cp = base.B2i32(N == 0)
	goto H
J:
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if ae != h {
		bC = q
		bD = ad
		O = k
		P = ae
		a2 = n
		a3 = o
		a4 = p
		goto i
	}
	if ad != 0 {
		bC = q
		bD = ad
		O = k
		P = ae
		a2 = n
		a3 = o
		a4 = p
		goto i
	}
	cr = q + 12
	a1 = k + 1
	cs = base.B2i32(w != a1)
	if w != a1 {
		q = cr
		cj = cs
		k = a1
		ck = ae
		goto z
	}
	ct = cr
	cu = cs
	cv = a1
	cw = ae
	goto K
M:
	cz = -1
	d = c
	S = j
	T = y
	U = z
	V = cz
	a8 = bx
	I = t
	L = h - 12
	x = cz
	a9 = by
	G = 0
	r = l
	an = A
	ao = u
	ap = v
	aq = w
	ar = s
	as = bz
	at = bA
	au = bB
	goto e
N:
	cA = base.B2i32(h == P)
	if h == P {
		Q = cA
		i = O
		R = O
		B = P
		C = a2
		D = a3
		E = a4
		goto b
	}
	cB = cA
	cC = O
	goto O
Q:
	cK = cE
	goto R
S:
	bE = -2
	eK = base.B2i32(i == bE)
	if i == bE {
		Y = bE
		bs = i
		bt = h
		aT = eK
		Z = B
		aU = w
		aa = C
		ab = D
		ac = E
		goto h
	}
	cL = h + i*12
	a5 = -1
	eL = base.B2i32(i == a5)
	if i == a5 {
		c4 = c
		c5 = j
		c6 = y
		c7 = z
		c8 = eL
		c9 = i
		da = t
		db = cL
		dc = a5
		dd = B
		de = l
		df = A
		dg = u
		dh = v
		di = w
		dj = s
		dk = C
		dl = D
		dm = E
		goto ae
	}
	cY = j
	bH = i
	cZ = i
	am = cL
	bI = a5
	bJ = B
	bK = w
	bL = C
	bM = D
	bN = E
	goto aa
U:
	m.StepsLeft = b - 1
	eN = Fn9337(m, c, t, j)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ax = c
		ay = j
		az = y
		aA = z
		aB = af
		aC = bF
		aD = t
		aE = h
		aF = bG
		aG = ag
		aH = K
		aI = l
		aJ = u
		aK = v
		aL = ah
		aM = s
		aN = ai
		aO = aj
		aP = ak
		aQ = 2
		goto c
	}
	F = eN
	goto V
W:
	a6 = F + 2
	switch a6 {
	case 0:
		Y = af
		bs = a6
		bt = h
		aT = F
		Z = ag
		aU = ah
		aa = ai
		ab = aj
		ac = ak
		goto h
	case 1:
		bO = j
		bP = af
		bQ = a6
		c2 = h
		bR = F
		bS = ag
		bT = ah
		bU = ai
		bV = aj
		bW = ak
		goto ac
	default:
	}
	cM = a6
	goto X
Y:
	cN = 0
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cP = base.B2i32(uint32(cO) < 5)
	if cP == cN {
		goto az
	}
	al = cN
	cR = cP
aA:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch eR {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	eV = *(*int32)(unsafe.Add(a, uint32(al+F<<2)))
	a7 = eV
f:
	cS = a7 - 2
	cT = cS * 12
	cU = cT
	cV = cS
	cW = cR
	cX = h + cT
	goto Z
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	al = int32(int64(cQ) + int64(int32(12)<<(uint(cO)%32)))
	cR = cQ
	goto aA
aD:
	eU = *(*int32)(unsafe.Add(a, uint32(al+F<<2)))
	a7 = eU
	goto f
aC:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(al+F<<1))))
	a7 = eT
	goto f
aB:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(al+F))))
	a7 = eS
	goto f
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c1
	d = c
	S = c0
	T = y
	U = z
	V = bH
	a8 = c1
	I = t
	L = am
	x = bI
	a9 = bJ
	G = 1
	r = l
	an = A
	ao = u
	ap = v
	aq = bK
	ar = s
	as = bL
	at = bM
	au = bN
	goto e
ad:
	c3 = 0
	d = c
	S = bO
	T = y
	U = z
	V = bP
	a8 = bQ
	I = t
	L = c3
	x = bR
	a9 = bS
	G = c3
	r = l
	an = A
	ao = u
	ap = v
	aq = bT
	ar = s
	as = bU
	at = bV
	au = bW
	goto e
af:
	dn = -1
	do = 0
	goto ag
ah:
	ba = r + 12
	bb = r + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	e1 = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, ba, bb, U, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		ax = d
		ay = S
		az = T
		aA = U
		aB = V
		aC = ba
		aD = I
		aE = L
		aF = x
		aG = bb
		aH = G
		aI = r
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
		aP = au
		aQ = 3
		goto c
	}
	bX = e1
	goto ak
al:
	switch bX {
	case 0:
	default:
		goto a
	case 2:
		av = V
		dA = L
		goto au
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	W = e4
	goto am
an:
	if G != 0 {
		bf = L
		goto as
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bc = e6
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn9326(m, d)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		ax = d
		ay = S
		az = bX
		aA = U
		aB = W
		aC = ba
		aD = I
		aE = bc
		aF = x
		aG = bb
		aH = G
		aI = r
		aJ = ao
		aK = ap
		aL = aq
		aM = ar
		aN = as
		aO = at
		aP = au
		aQ = 4
		goto c
	}
	goto aq
ar:
	dp = d + 16
	bY = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bY + dq
	dr = 12
	ds = d + dr
	fa = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = fa + dq
	dt = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bZ = dt + bY*dr
	*(*int32)(unsafe.Add(a, uint32(bZ))) = I
	*(*int32)(unsafe.Add(a, uint32(bZ+8))) = bc
	*(*int32)(unsafe.Add(a, uint32(bZ+4))) = W
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(du) < 5 {
		goto a
	}
	J = int32(int64(dt) + int64(int32(12)<<(uint(du)%32)))
	dv = -1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	dx = I
	dy = I
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = dx & int32(int64(dv<<(uint(fb)%32))^int64(dv))
	switch dw {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H<<2+J)))
	bd = ff
g:
	if 2 <= uint32(bd) {
		goto aI
	}
	be = bY + 2
	switch dw {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+H<<2))) = be
	goto a
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(H<<2+J)))
	bd = fe
	goto g
aG:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1+J))))
	bd = fd
	goto g
aF:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H+J))))
	bd = fc
	goto g
aI:
	dz = int32(uint32(dy) >> 11)
	dx = dz + H*5 + 1
	dy = dz
	goto aE
aL:
	*(*int32)(unsafe.Add(a, uint32(J+H<<2))) = be
	goto a
aK:
	*(*uint16)(unsafe.Add(a, uint32(J+H<<1))) = uint16(be)
	goto a
aJ:
	*(*uint8)(unsafe.Add(a, uint32(H+J))) = uint8(be)
	goto a
at:
	if S != W {
		goto aM
	}
aN:
	fh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = fh
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = W
	goto aN
av:
	if G == 0 {
		goto a
	}
	if x == -1 {
		goto d
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 5 <= uint32(dB) {
		goto aO
	}
	aw = 0
aP:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	switch fk {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aw+x<<2))) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(dA))) = -1
	dD = d + 12
	fm = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = fm - 1
	fn = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if av != fn {
		goto a
	}
	dE = av + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if uint32(dE) < uint32(b0) {
		goto aT
	}
	dF = dE
aU:
	fo = *(*int32)(unsafe.Add(a, uint32(d+20)))
	dG = 12
	dH = av
	b1 = fo + av*dG + dG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = dH + 1
	if uint32(b0) <= uint32(b2) {
		goto aW
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fp == -1 {
		dH = b2
		b1 = b1 + 12
		goto aV
	}
	dI = b2
aX:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = dI
	goto a
aO:
	fj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aw = int32(int64(fj) + int64(int32(12)<<(uint(dB)%32)))
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(aw+x<<2))) = 1
	goto d
aR:
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(aw+x<<(uint(dC)%32)))) = uint16(dC)
	goto d
aQ:
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+x))) = uint8(fl)
	goto d
aT:
	dF = b0
	goto aU
aW:
	dI = dF
	goto aX
aw:
	m.G0 = r + 16
	m.StepsLeft = b
	return G
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eJ, eK, eL, eM, eN, C, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, ab, K, G, cX, bK, cY, bL, aA, ac, aV, ad, eZ, e0, e1 int32
	var e2, e3, e4, e5, k, e6, e7, cZ, aW, g, e8, c0, e9, fa, c1, bM int32
	var c2, fb, fc, aB, aC, aD, fd, fe, c3, bN, ff, fg, fh, fi, fj, c4 int32
	var fk, fl, ar, c5, fm, fn, fo, fp, fq, fr, fs, bO, ft, c6, aX, c7 int32
	var fu, aY, fv, c8, fw, fx, bP, fy, aE, c9, fz, fA, bQ, fB, fC, da int32
	var fD, db, fE, dc, dd, de, fF, fG, fH, fI, fJ, fK, df, fL, fM, fN int32
	var bR, fO, aZ, fP, dg, E, c, fQ, dh, fR, as, bS, fS, bT, a0, fT int32
	var fU, ai, aF, bU, d, e, fV, di, fW, fX, dj, fY, bV, fZ, dk, f0 int32
	var ae, a1, f1, dl, f2, f3, dm, f4, dn, aG, a2, h, f5, do, f6, bW int32
	var f7, f8, f9, ga, gb, a3, gc, gd, ge, gf, at, a4, dp, dq, gg, gh int32
	var gi, gj, gk, gl, gm, bX, gn, gp, dr, aH, aj, gq, gr, ds, gs, gt int32
	var dt, a5, gu, du, gv, gw, bY, bZ, gx, dv, gy, gz, dw, dx, dy, dz int32
	var gA, gB, gC, gD, gE, gF, a6, gG, gH, gI, dA, gJ, b0, gK, dB, b1 int32
	var B, gL, gM, gN, O, gO, P, gP, dC, dD, dE, a7, b2, b3, gQ, gR int32
	var gS, dF, dG, dH, gT, dI, af, dJ, i, l, gU, a8, gV, gW, a9, gX int32
	var gY, gZ, b4, g0, aI, g1, g2, ba, bb, ag, g3, g4, g5, dK, g6, dL int32
	var bc, bd, g7, be, g8, g9, ha, dM, hb, dN, ak, bf, hc, bg, hd, he int32
	var hf, hg, dO, hh, dP, dQ, dR, bh, hi, dS, hj, aJ, dT, bi, aK, hk int32
	var aL, hl, dU, hm, hn, dV, dW, dX, b5, bj, bk, ho, dY, b6, bl, aM int32
	var aN, hp, hq, hr, dZ, d0, d1, d2, d3, hs, b7, b8, aO, aP, ht, d4 int32
	var d5, hu, hv, al, b9, ah, au, d6, ca, am, av, I, d7, d8, d9, ea int32
	var aw, ax, cb, eb, ec, ed, hw, cc, ee, cd, ef, eg, hx, eh, ei, ej int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, hy, hz, hA, ek, Q, R, S int32
	var T, U, V, W, X, L, hB, bm, cn, co, cp, cq, cr, cs, ct, cu int32
	var hC, hD, hE, el, cv, cw, cx, cy, cz, cA, cB, cC, hF, hG, bn, hH int32
	var hI, hJ, aQ, bo, bp, bq, br, bs, bt, bu, bv, bw, hK, hL, hM, hN int32
	var hO, hP, cD, hQ, hR, hS, bx, cE, cF, hT, hU, hV, hW, hX, hY, hZ int32
	var cG, h0, em, h1, h2, cH, h3, en, h4, h5, eo, ep, h6, h7, h8, h9 int32
	var ia, ib, cI, ic, id, ie, ig, ih, n, o, p, q, r, s, t, u int32
	var v, w, x, ii, ij, ik, il, im, in, D, io, ip, iq int32
	var cJ, ir, is, it, f, H, j, an, by, iu, eq, J, bz, er, bA, es int64
	var et, eu, ev, bB, ew, aR, ex, bC, cK, bD, ey, ez, eA, ay, eB, eC int64
	var cL, aS, cM, ao, cN, iv, bE, eD, aT, cO, cP, eE, eF, bF, F, az int64
	var eG, aU, eH, ap, eI, iw, aq, bG, cQ, Y, Z, aa, cR, cS, cT, cU int64
	var cV, cW, bH, bI, bJ, y, z, A int64
	N = 0
	cJ = 0
	eJ = m.G1
	if eJ == 2 {
		goto m
	}
	ab = l0
	K = l1
	G = l2
	f = cJ
	cX = N
	bK = N
	cY = N
	H = cJ
	j = cJ
	bL = N
	aA = N
	ac = N
	aV = N
	ad = N
n:
	eZ = m.G1
	if eZ == 2 {
		goto o
	}
	k = N
p:
	e6 = m.G1
	if e6 == 0 {
		goto q
	}
	aW = cX
	g = cY
r:
	e8 = m.G1
	if e8 == 0 {
		goto s
	}
	aB = aW
	aC = bK
	aD = bL
t:
	fd = m.G1
	if fd|aC == 0 {
		goto u
	}
	fe = m.G1
	c3 = 0
	if base.B2i32(fe == c3)|base.B2i32(k == c3) != 0 {
		goto v
	}
	aZ = aV
w:
	fP = m.G1
	if fP == 0 {
		goto x
	}
	E = ab
	c = aZ
e:
	fQ = m.G1
	if fQ == 0 {
		goto y
	}
	ai = K
	aF = aB
	bU = aC
	d = aD
	e = aA
z:
	fV = m.G1
	if aF != 0 {
		goto A
	}
	di = 1
B:
	if di != 0 {
		goto C
	}
	dk = aF
D:
	f0 = m.G1
	if f0 == 0 {
		goto E
	}
	ae = dk
	a1 = bU
F:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	dm = a1
H:
	f4 = m.G1
	if f4 == 0 {
		goto I
	}
	aG = dm
	a2 = ac
	h = ad
J:
	f5 = m.G1
	if h != 0 {
		goto K
	}
	do = 1
L:
	if do != 0 {
		goto M
	}
	b1 = aG
	B = a2
N:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	O = ai
P:
	gO = m.G1
	if gO != 0 {
		goto Q
	}
	P = O - 1
R:
	gP = m.G1
	if gP == 0 {
		goto S
	}
	a7 = E
	b2 = O
	b3 = G
T:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	dF = a7
	dG = b2
	dH = b3
X:
	gT = m.G1
	if gT != 0 {
		goto Y
	}
	dI = 0
Z:
	af = dF
	dJ = dG
	i = dH
	l = dI
aa:
	gU = m.G1
	if gU == 0 {
		goto ab
	}
	a8 = dJ
	an = H
ac:
	gV = m.G1
	if gV == 0 {
		goto ad
	}
	a9 = a8
ae:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
	b4 = a9
ag:
	g0 = m.G1
	if g0 != 0 {
		goto ah
	}
	aI = base.B2i32(b4 == 0)
ai:
	g1 = m.G1
	if g1 == 0 {
		goto aj
	}
	ba = af
	bb = aI
	ag = P
ak:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
	dK = ba
am:
	g6 = m.G1
	if g6 == 0 {
		goto an
	}
	bc = dK
	bd = bb
	by = an
ao:
	g7 = m.G1
	if g7 == 0 {
		goto ap
	}
	be = bd
aq:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(k == 8) != 0 {
		goto ar
	}
as:
	ha = m.G1
	if ha == 0 {
		goto at
	}
	eq = by
au:
	dM = be
	J = eq
av:
	hb = m.G1
	if hb == 0 {
		goto aw
	}
	ak = bc
	bf = dM
	bz = j
ax:
	hc = m.G1
	if hc == 0 {
		goto ay
	}
	bg = bf
az:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(k == 9) != 0 {
		goto aA
	}
aB:
	hf = m.G1
	if hf == 0 {
		goto aC
	}
	dP = bg
	et = f
	eu = bz
	dQ = d
aD:
	dR = dP
	ev = et
	bB = eu
	bh = dQ
aE:
	hi = m.G1
	if hi == 0 {
		goto aF
	}
	aJ = ak
	dT = dR
	bC = ev
	bi = ag
	cK = J
	bD = bB
	aK = bh
aG:
	hk = m.G1
	if hk != 0 {
		goto aH
	}
	aL = g + 16
aI:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(k == 10) != 0 {
		goto aJ
	}
aK:
	hn = m.G1
	if hn == 0 {
		goto aL
	}
	dW = aJ
	ez = cK
aM:
	dX = dW
	b5 = aL
	eA = bC
	bj = bi
	ay = ez
	eB = bD
	bk = aK
aN:
	ho = m.G1
	if ho == 0 {
		goto aO
	}
	b6 = dX
	bl = b5
	cM = eA
	aM = bj
	ao = ay
	cN = eB
	aN = bk
aP:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(k == 11) != 0 {
		goto aQ
	}
	bE = cN
aR:
	hr = m.G1
	if hr == 0 {
		goto aS
	}
	d0 = b6
	d1 = bl
	cO = cM
	d2 = aM
	cP = ao
	eE = bE
	d3 = aN
aT:
	hs = m.G1
	if hs != 0 {
		goto aU
	}
	eF = cO - cP
aV:
	b7 = d0
	b8 = d1
	bF = cO
	aO = d2
	F = cP
	az = eF
	aP = d3
f:
	ht = m.G1
	if ht == 0 {
		goto aW
	}
	ce = b7
	cf = b8
	cg = i
	bG = bF
	ch = l
	ci = aO
	cQ = az
	cj = aP
	ck = e
	cl = c
	cm = h
aX:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(k == 12) != 0 {
		goto aY
	}
	ek = cf
aZ:
	Q = ce
	R = cg
	Y = bG
	S = ch
	T = ci
	Z = F
	aa = cQ
	U = cj
	V = ck
	W = cl
	X = cm
	L = ek
b:
	hB = m.G1
	if hB == 0 {
		goto a0
	}
	bm = Q
	cn = L
	co = R
	cR = Y
	cp = S
	cq = T
	cS = Z
	cT = aa
	cr = U
	cs = V
	ct = W
	cu = X
a1:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(k == 13) != 0 {
		goto a2
	}
a3:
	hE = m.G1
	if hE == 0 {
		goto a4
	}
	el = bm
	cv = cn
	cw = co
	cU = cR
	cx = cp
	cy = cq
	cV = cS
	cW = cT
	cz = cr
	cA = cs
	cB = ct
	cC = cu
a5:
	hF = m.G1
	if hF == 0 {
		goto a6
	}
	bn = el
a7:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(k == 14) != 0 {
		goto a8
	}
a9:
	hJ = m.G1
	if hJ == 0 {
		goto ba
	}
	aQ = bn
	bo = cv
	bp = cw
	bH = cU
	bq = cx
	br = cy
	bI = cV
	bJ = cW
	bs = cz
	bt = cA
	bu = B
	bv = cB
	bw = cC
c:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(k == 15) != 0 {
		goto bb
	}
bc:
	ih = m.G1
	if ih == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 68
	eN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(C)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+28))
	is = *(*int64)(unsafe.Add(a, uint32(C)+32))
	it = *(*int64)(unsafe.Add(a, uint32(C)+40))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+52))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+56))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+64))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ab = eO
	K = eY
	G = eP
	f = ir
	cX = eQ
	bK = eR
	cY = eS
	H = is
	j = it
	bL = eT
	aA = eU
	ac = eV
	aV = eW
	ad = eX
	goto n
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = x
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = w
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 68
	m.StepsLeft = b
	return 0
o:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	k = e5
	goto p
q:
	e7 = m.G0
	cZ = e7 - 48
	m.G0 = cZ
	aW = base.B2i32(ab <= 0)
	g = cZ
	goto r
s:
	if aW != 0 {
		aQ = ab
		bo = K
		bp = G
		bH = f
		bq = aW
		br = bK
		bI = H
		bJ = j
		bs = bL
		bt = aA
		bu = ac
		bv = aV
		bw = ad
		goto c
	}
	c0 = 2
	e9 = *(*int32)(unsafe.Add(a, uint32(ab<<(uint(c0)%32)+K-4)))
	fa = m.G0
	c1 = 16
	bM = fa - c1
	m.G0 = bM
	m.StepsLeft = b - 1
	c2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c2
	fb = *(*int32)(unsafe.Add(a, uint32(c2+8)))
	m.StepsLeft = b - 1
	fc = Fn10718(m, fb)
	a = m.M
	b = m.StepsLeft
	m.G0 = bM + c1
	aB = e9
	aC = fc
	aD = c0
	goto t
u:
	E = ab
	c = 2
	goto e
v:
	bN = 0
	ff = m.G1
	if ff == 2 {
		goto be
	}
	ar = aB
	c5 = bN
bf:
	fm = m.G1
	if fm == 2 {
		goto bg
	}
	bO = bN
bh:
	ft = m.G1
	if ft == 0 {
		goto bi
	}
	aX = c5
	c7 = bN
bj:
	fu = m.G1
	if fu == 0 {
		goto bk
	}
	aY = aX
bl:
	fv = m.G1
	c8 = 0
	if base.B2i32(fv == c8)|base.B2i32(bO == c8) != 0 {
		goto bm
	}
	bP = ar
bn:
	fy = m.G1
	if fy == 0 {
		goto bo
	}
	aE = bP
	c9 = aY
bp:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	bQ = c9
br:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(bO == 1) != 0 {
		goto bs
	}
	db = aE
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = m.G1
	if fO == 1 {
		n = ab
		o = K
		p = G
		y = f
		q = aB
		r = aC
		z = H
		A = j
		s = aD
		t = aA
		u = ac
		v = aV
		w = ad
		x = 0
		goto a
	}
	aZ = bR
	goto w
be:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(c4)))
	fl = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ar = fk
	c5 = fl
	goto bf
g:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = de
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	bR = 0
	goto d
bg:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bO = fs
	goto bh
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	aX = c6
	c7 = c6 & 32768
	goto bj
bk:
	if c7 != 0 {
		aE = ar
		c9 = aX
		goto bp
	}
	aY = int32(uint32(aX)>>16) & 15
	goto bl
bm:
	m.StepsLeft = b - 1
	fw = Fn5896(m, ar, aY)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		dc = ar
		dd = aY
		de = 0
		goto g
	}
	bP = fw
	goto bn
bo:
	bR = bP
	goto d
bq:
	fA = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bQ = fA
	goto br
bs:
	m.StepsLeft = b - 1
	fC = Fn5896(m, aE, bQ)
	a = m.M
	b = m.StepsLeft
	da = 1
	fD = m.G1
	if fD == da {
		dc = aE
		dd = bQ
		de = da
		goto g
	}
	db = fC
	goto bt
bu:
	bR = db
	goto d
x:
	dg = ab - 1
	if dg != 0 {
		E = dg
		c = aZ
		goto e
	}
	aQ = 0
	bo = K
	bp = G
	bH = f
	bq = aB
	br = aC
	bI = H
	bJ = j
	bs = aD
	bt = aA
	bu = ac
	bv = aZ
	bw = ad
	goto c
y:
	dh = 2
	if uint32(dh) <= uint32(E) {
		goto bv
	}
	as = 1
	bS = aD
bw:
	if uint32(E) <= uint32(as) {
		bT = dh
		a0 = as
		goto bx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(as<<2+K)))
	bT = fS
	a0 = as + 1
bx:
	if a0 != E {
		aQ = E
		bo = K
		bp = G
		bH = f
		bq = as
		br = a0
		bI = H
		bJ = j
		bs = bS
		bt = bT
		bu = ac
		bv = c
		bw = ad
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, _consts[78]))
	fU = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = fU
	aF = fT
	bU = a0
	d = bS
	e = bT
	goto z
bv:
	fR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	as = 2
	bS = fR
	goto bw
A:
	di = fV
	goto B
C:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(k == 1) != 0 {
		goto by
	}
	bV = aF
bz:
	fZ = m.G1
	if fZ == 0 {
		goto bA
	}
bB:
	dk = bV
	goto D
by:
	m.StepsLeft = b - 1
	fX = Fn9884(m, 16786137, 9)
	a = m.M
	b = m.StepsLeft
	dj = 1
	fY = m.G1
	if fY == dj {
		n = E
		o = ai
		p = G
		y = f
		q = aF
		r = bU
		z = H
		A = j
		s = d
		t = e
		u = ac
		v = c
		w = ad
		x = dj
		goto a
	}
	bV = fX
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[78])) = bV
	goto bB
E:
	ae = 1
	a1 = g + 16
	goto F
G:
	dl = 1
	m.StepsLeft = b - 1
	f2 = Fn4395(m, c, 20118372, 0, dl, a1)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == dl {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = a1
		z = H
		A = j
		s = d
		t = e
		u = ac
		v = c
		w = ad
		x = 2
		goto a
	}
	dm = f2
	goto H
I:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = dn
	a2 = 1
	h = base.B2i32(dn == 10)
	goto J
K:
	do = f5
	goto L
M:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(k == 3) != 0 {
		goto bC
	}
	b0 = aG
bD:
	gK = m.G1
	if gK != 0 {
		goto bE
	}
	dB = base.B2i32(b0 != 0)
bF:
	b1 = b0
	B = dB
	goto N
bC:
	bW = 0
	f7 = m.G1
	if f7 == 2 {
		goto bG
	}
	at = aG
	a4 = 16786137
	dp = bW
	dq = bW
bH:
	gg = m.G1
	if gg == 2 {
		goto bI
	}
	bX = bW
bJ:
	gn = m.G1
	if gn == 0 {
		goto bK
	}
	aH = dp
	aj = dq
bL:
	gq = m.G1
	if gq == 0 {
		goto bM
	}
	gr = m.G1
	ds = 0
	if base.B2i32(gr == ds)|base.B2i32(bX == ds) != 0 {
		goto bN
	}
bO:
	gt = m.G1
	if gt != 0 {
		goto bP
	}
	dt = base.B2i32(at != 2)
bQ:
	a5 = dt
h:
	gu = m.G1
	if gu == 0 {
		goto bR
	}
	du = a5
bS:
	gv = m.G1
	if gv == 0 {
		goto bT
	}
	bY = at
	bZ = a4
bU:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bX == 1) != 0 {
		goto bV
	}
bW:
	gz = m.G1
	if gz == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gJ = m.G1
	if gJ == 1 {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = aG
		z = H
		A = j
		s = d
		t = e
		u = a2
		v = c
		w = h
		x = 3
		goto a
	}
	b0 = dA
	goto bD
bG:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 16
	gb = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	gd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	at = gc
	a4 = gd
	dp = gf
	dq = ge
	goto bH
j:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dz
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dw
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dy
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 16
	dA = 0
	goto i
bI:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	bX = gm
	goto bJ
bK:
	gp = m.G0
	dr = gp - 32
	m.G0 = dr
	aH = 1
	aj = dr
	goto bL
bM:
	switch at {
	case 0:
		goto bY
	default:
	case 6:
		a5 = aH
		goto h
	}
	du = aH
	goto bS
bY:
	a5 = 0
	goto h
bN:
	m.StepsLeft = b - 1
	Fn4997(m, 19369152, aj)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		dw = at
		dx = a4
		dy = aH
		dz = 0
		goto j
	}
	goto bO
bP:
	dt = aH
	goto bQ
bR:
	m.G0 = aj + 32
	dA = a5
	goto i
bT:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = at
	gw = *(*int32)(unsafe.Add(a, _consts[21]))
	bY = gw
	bZ = aj + 16
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4979(m, bY, 19369152, bZ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	gy = m.G1
	if gy == dv {
		dw = bY
		dx = bZ
		dy = du
		dz = dv
		goto j
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	dB = a2
	goto bF
O:
	m.StepsLeft = b - 1
	gM = Fn7566(m, ai)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		n = E
		o = ai
		p = G
		y = f
		q = ae
		r = b1
		z = H
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 4
		goto a
	}
	O = gM
	goto P
Q:
	P = b1
	goto R
S:
	switch P {
	case 0:
		af = E
		dJ = O
		i = G
		l = ae
		goto aa
	default:
	case 2:
		dF = E
		dG = O
		dH = G
		goto X
	}
	dC = *(*int32)(unsafe.Add(a, _consts[21]))
	dD = base.B2i32(O&1 == 0)
	if O&1 == 0 {
		bm = dC
		cn = O
		co = dD
		cR = f
		cp = ae
		cq = P
		cS = H
		cT = j
		cr = d
		cs = e
		ct = c
		cu = h
		goto a1
	}
	dE = O >> 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	a7 = dC
	b2 = dE
	b3 = dD
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, a7, 16895617, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		n = a7
		o = b2
		p = b3
		y = f
		q = ae
		r = P
		z = H
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dI = ae
	goto Z
ab:
	a8 = base.B2i32(uint32(af) < 2)
	an = 0
	goto ac
ad:
	if a8 != 0 {
		dX = af
		b5 = a8
		eA = f
		bj = P
		ay = an
		eB = j
		bk = d
		goto aN
	}
	gW = *(*int32)(unsafe.Add(a, _consts[79]))
	a9 = gW
	goto ae
af:
	m.StepsLeft = b - 1
	gY = Fn7537(m, d, a9)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		n = af
		o = a9
		p = i
		y = f
		q = l
		r = P
		z = an
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 6
		goto a
	}
	b4 = gY
	goto ag
ah:
	aI = b4
	goto ai
aj:
	if aI != 0 {
		aJ = af
		dT = aI
		bC = f
		bi = P
		cK = an
		bD = j
		aK = d
		goto aG
	}
	g2 = base.B2i32(af == 3)
	if af == 3 {
		el = g2
		cv = aI
		cw = i
		cU = f
		cx = l
		cy = P
		cV = an
		cW = j
		cz = d
		cA = e
		cB = c
		cC = h
		goto a5
	}
	ba = g + 36
	bb = g + 40
	ag = g + 44
	goto ak
al:
	m.StepsLeft = b - 1
	g4 = Fn8493(m, d, ag, bb, ba)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		n = ba
		o = bb
		p = i
		y = f
		q = l
		r = ag
		z = an
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 7
		goto a
	}
	dK = g4
	goto am
an:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bc = dL
	bd = base.B2i32(dL == 2)
	by = 0
	goto ao
ap:
	if bd != 0 {
		dM = bd
		J = by
		goto av
	}
	be = g + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9748(m, be, bc, d)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		n = bc
		o = be
		p = i
		y = f
		q = l
		r = ag
		z = by
		A = j
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 8
		goto a
	}
	goto as
at:
	iu = *(*int64)(unsafe.Add(a, uint32(g)+16))
	eq = iu
	goto au
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ak = dN
	bf = base.B2i32(dN == 2)
	bz = J
	goto ax
ay:
	if bf != 0 {
		dR = bf
		ev = f
		bB = bz
		bh = d
		goto aE
	}
	bg = g + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9748(m, bg, ak, d)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		n = ak
		o = bg
		p = i
		y = f
		q = l
		r = ag
		z = J
		A = bz
		s = d
		t = e
		u = B
		v = c
		w = h
		x = 9
		goto a
	}
	goto aB
aC:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dO = base.B2i32(hg == 0)
	er = *(*int64)(unsafe.Add(a, uint32(g)+16))
	bA = er + base.I64_extend_i32_u(dO&base.B2i32(er != -1))
	hh = base.B2i32(uint64(J) < uint64(bA))
	if uint64(J) < uint64(bA) {
		goto bZ
	}
	es = J
b0:
	dP = hh
	et = bA
	eu = es
	dQ = dO
	goto aD
bZ:
	es = bA
	goto b0
aF:
	dS = 2
	ew = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	if ew < 0 {
		goto b1
	}
	aR = ew << 3
b2:
	if uint64(aR) < uint64(J) {
		Q = ak
		R = i
		Y = aR
		S = l
		T = ag
		Z = J
		aa = bB
		U = bh
		V = e
		W = c
		X = h
		L = dS
		goto b
	}
	hj = base.B2i32(ak == 2)
	if ak == 2 {
		goto b3
	}
	ex = bB
b4:
	b7 = hj
	b8 = dS
	bF = aR
	aO = ag
	F = J
	az = ex - J
	aP = bh
	goto f
b1:
	aR = -1
	goto b2
b3:
	ex = aR
	goto b4
aH:
	aL = dT
	goto aI
aJ:
	dU = 10
	m.StepsLeft = b - 1
	Fn9748(m, aL, aK, dU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		n = aJ
		o = aL
		p = i
		y = bC
		q = l
		r = bi
		z = cK
		A = bD
		s = aK
		t = e
		u = B
		v = c
		w = h
		x = dU
		goto a
	}
	goto aK
aL:
	ey = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dV = base.B2i32(aJ == 3)
	if aJ == 3 {
		b6 = dV
		bl = aL
		cM = bC
		aM = bi
		ao = ey
		cN = bD
		aN = aK
		goto aP
	}
	dW = dV
	ez = ey
	goto aM
aO:
	eC = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	cL = eC << 3
	if eC < 0 {
		goto b5
	}
	aS = cL
b6:
	dY = base.B2i32(uint64(ay) < uint64(aS))
	if uint64(ay) < uint64(aS) {
		d0 = dY
		d1 = b5
		cO = aS
		d2 = bj
		cP = ay
		eE = cL
		d3 = bk
		goto aT
	}
	Q = dY
	R = i
	Y = aS
	S = l
	T = bj
	Z = ay
	aa = cL
	U = bk
	V = e
	W = c
	X = h
	L = 2
	goto b
b5:
	aS = -1
	goto b6
aQ:
	m.StepsLeft = b - 1
	iv = Fn9749(m, e)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		n = b6
		o = bl
		p = i
		y = cM
		q = l
		r = aM
		z = ao
		A = cN
		s = aN
		t = e
		u = B
		v = c
		w = h
		x = 11
		goto a
	}
	bE = iv
	goto aR
aS:
	eD = int64(*(*int32)(unsafe.Add(a, uint32(i+12))))
	if eD < 0 {
		goto b7
	}
	aT = eD << 3
b8:
	dZ = base.B2i32(uint64(ao) < uint64(aT))
	if uint64(ao) < uint64(aT) {
		b7 = dZ
		b8 = bl
		bF = aT
		aO = aM
		F = ao
		az = bE
		aP = aN
		goto f
	}
	Q = dZ
	R = i
	Y = aT
	S = l
	T = aM
	Z = ao
	aa = bE
	U = aN
	V = e
	W = c
	X = h
	L = 2
	goto b
b7:
	aT = -1
	goto b8
aU:
	eF = eE
	goto aV
aW:
	eG = bF - F
	if uint64(az) < uint64(eG) {
		goto b9
	}
	aU = eG
ca:
	d4 = base.B2i32(aU != 0)
	if d4 == 0 {
		Q = d4
		R = i
		Y = aU
		S = l
		T = aO
		Z = F
		aa = az
		U = aP
		V = e
		W = c
		X = h
		L = 2
		goto b
	}
	d5 = i + 16
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if hu&32 != 0 {
		goto cb
	}
	al = d5
cc:
	eH = 3
	b9 = base.I32_wrap_i64(int64(uint64(F) >> (uint(eH) % 64)))
	ap = aU + F - 1
	ah = base.I32_wrap_i64(int64(uint64(ap) >> (uint(eH) % 64)))
	if ah < b9 {
		Q = b9
		R = i
		Y = aU
		S = l
		T = aO
		Z = F
		aa = ap
		U = aP
		V = al
		W = ah
		X = h
		L = 2
		goto b
	}
	eI = 0 - base.I64_extend_i32_u(l)
	if l != 0 {
		goto cd
	}
	au = 0
ce:
	d6 = 7
	ca = b9
	am = base.I32_wrap_i64(F) & d6
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = ca + al
	I = 0 - ca
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = ah + I
	if am != 0 {
		aw = av
		ax = I
		goto k
	}
	if d7 < 8 {
		aw = av
		ax = I
		goto k
	}
	d8 = 8
	d9 = av + d8
	ea = I - d8
	iw = *(*int64)(unsafe.Add(a, uint32(av)))
	if iw == eI {
		av = d9
		I = ea
		goto cg
	}
	aw = d9
	ax = ea
k:
	if d7 != 0 {
		goto ch
	}
	cb = base.I32_wrap_i64(ap) & d6
ci:
	if B != 0 {
		goto cj
	}
	ec = 255
	ed = ec << (uint(cb^7) % 32) & int32(uint32(ec)>>(uint(am)%32))
ck:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cc = ed & (au ^ hw)
	if cc != 0 {
		goto cl
	}
	ee = 0
	cd = 1 - I
	if cd <= ah {
		ca = cd
		am = ee
		goto cf
	}
	Q = cd
	R = I
	Y = eI
	S = aw
	T = ee
	Z = F
	aa = ap
	U = ax
	V = al
	W = ah
	X = au
	L = 2
	goto b
b9:
	aU = az
	goto ca
cb:
	hv = *(*int32)(unsafe.Add(a, uint32(d5)))
	al = hv
	goto cc
cd:
	au = 255
	goto ce
cl:
	ef = 2
	if B != 0 {
		goto cm
	}
	eg = 7 - (base.I32_clz(cc) ^ 31)
cn:
	aq = base.I64_extend_i32_u(eg) + base.I64_extend_i32_s(0-I)<<3
	hx = base.B2i32(aq == -1)
	if aq == -1 {
		Q = hx
		R = I
		Y = aq
		S = aw
		T = am
		Z = F
		aa = ap
		U = ax
		V = al
		W = ah
		X = au
		L = ef
		goto b
	}
	eh = base.B2i32(1073741823 < uint64(aq))
	if eh == 0 {
		goto co
	}
	ce = eh
	cf = ef
	cg = I
	bG = aq
	ch = aw
	ci = am
	cQ = ap
	cj = ax
	ck = al
	cl = ah
	cm = au
	goto aX
ch:
	cb = 7
	goto ci
cj:
	eb = 255
	ed = eb << (uint(am) % 32) & int32(uint32(eb)>>(uint(cb^7)%32))
	goto ck
cm:
	eg = base.I32_ctz(cc)
	goto cn
co:
	ei = 1
	ej = base.I32_wrap_i64(aq) << (uint(ei) % 32)
	Q = ej
	R = I
	Y = aq
	S = aw
	T = am
	Z = F
	aa = ap
	U = ax
	V = al
	W = ah
	X = au
	L = ej | ei
	goto b
aY:
	m.StepsLeft = b - 1
	hz = Fn4160(m, bG)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		n = ce
		o = cf
		p = cg
		y = bG
		q = ch
		r = ci
		z = F
		A = cQ
		s = cj
		t = ck
		u = B
		v = cl
		w = cm
		x = 12
		goto a
	}
	ek = hz
	goto aZ
a0:
	m.G0 = g + 48
	m.StepsLeft = b
	return L
a2:
	m.StepsLeft = b - 1
	Fn4979(m, bm, 16794833, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		n = bm
		o = cn
		p = co
		y = cR
		q = cp
		r = cq
		z = cS
		A = cT
		s = cr
		t = cs
		u = B
		v = ct
		w = cu
		x = 13
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hG = *(*int32)(unsafe.Add(a, _consts[21]))
	bn = hG
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4979(m, bn, 16885595, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		n = bn
		o = cv
		p = cw
		y = cU
		q = cx
		r = cy
		z = cV
		A = cW
		s = cz
		t = cA
		u = B
		v = cB
		w = cC
		x = 14
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	bx = aQ
	cE = 1
	cF = 3
cq:
	hT = m.G1
	if hT == 2 {
		goto cr
	}
	cG = 0
cs:
	h0 = m.G1
	em = 0
	if base.B2i32(h0 == em)|base.B2i32(cG == em) != 0 {
		goto ct
	}
	cH = bx
cu:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(cG == 1) != 0 {
		goto cv
	}
cw:
	h5 = m.G1
	if h5 == 0 {
		goto cx
	}
cy:
	ig = m.G1
	if ig == 1 {
		n = aQ
		o = bo
		p = bp
		y = bH
		q = bq
		r = br
		z = bI
		A = bJ
		s = bs
		t = bt
		u = bu
		v = bv
		w = bw
		x = 15
		goto a
	}
	goto bc
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 12
	hP = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	hR = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	bx = hQ
	cE = hR
	cF = hS
	goto cq
l:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ep
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = eo
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	goto cy
cr:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cG = hZ
	goto cs
ct:
	m.StepsLeft = b - 1
	h1 = Fn10738(m, bx, cE, cF)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		eo = bx
		ep = 0
		goto l
	}
	cH = h1
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5150(m, cH)
	a = m.M
	b = m.StepsLeft
	en = 1
	h4 = m.G1
	if h4 == en {
		eo = cH
		ep = en
		goto l
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10267(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, c5, c6, c7, c8, c9, C, da, db, dc, dd, de, df, O, n, bx int32
	var by, bz, e, dg, dh, di, dj, dk, dl, dm, d, dn, do, H, b, ao int32
	var v, dp, bA, dq, dr, aW, ds, aa, dt, ap, du, bB, dv, dw, ab, dx int32
	var dy, dz, dA, aq, dB, ar, dC, dD, dE, p, dF, ac, dG, dH, bC, dI int32
	var dJ, dK, dL, dM, aX, dN, bD, dO, dP, dQ, dR, dS, dT, dU, bE, dV int32
	var bF, dW, as, dX, bG, bH, dY, dZ, w, d0, bI, bJ, bK, d1, bL, d2 int32
	var d3, d4, d5, d6, d7, d8, aY, d9, ea, eb, aZ, ec, r, ed, a0, ee int32
	var ef, bM, eg, eh, o, bN, bO, ei, bP, bQ, bR, q, a1, ej, a2, ek int32
	var el, em, en, eo, a3, ep, eq, er, at, P, bS, es, et, eu, ev, ew int32
	var ex, ey, bT, ez, eA, bU, Q, eB, bV, eC, eD, D, eE, bW, bX, eF int32
	var eG, a4, bY, au, a5, ad, a6, bZ, b0, eH, a7, eI, b1, a8, eJ, eK int32
	var eL, eM, eN, eO, a9, eP, eQ, eR, b2, eS, av, eT, eU, aw, eV, b3 int32
	var eW, eX, R, eY, I, b4, eZ, b5, u, x, y, e0, S, T, U, e1 int32
	var ax, ay, V, e2, e3, e4, az, ae, e5, e6, e7, ba, e8, aA, e9, aB int32
	var aC, aD, fa, fb, fc, af, ag, ah, fd, fe, ff, aE, fg, fh, fi, bb int32
	var b6, b7, b8, fj, aF, ai, W, X, fk, fl, fm, aG, fn, b9, ca, bc int32
	var fo, cb, fp, fq, fr, fs, ft, bd, fu, cc, fv, fw, fx, fy, fz, fA int32
	var fB, cd, fC, ce, fD, aH, fE, cf, cg, fF, fG, z, fH, ch, ci, cj int32
	var fI, ck, fJ, fK, fL, fM, fN, fO, fP, be, fQ, fR, fS, bf, fT, bg int32
	var fU, cl, fV, cm, aj, fW, aI, fX, aJ, fY, fZ, cn, f0, f1, co, aK int32
	var aL, cp, f2, f3, bh, f4, f5, f6, f7, f8, bi, f9, ga, gb, ak, cq int32
	var cr, gc, gd, ge, gf, gg, gh, gi, cs, gj, ct, gk, aM, aN, gl, cu int32
	var bj, gm, gn, J, gp, bk, cv, gq, cw, cx, gr, gs, gt, gu, gv, gw int32
	var bl, gx, gy, gz, cy, gA, cz, cA, gB, cB, gC, cC, gD, cD, gE, gF int32
	var gG, gH, gI, gJ, cE, gK, gL, gM, gN, al, gO, f, g, h, i, j int32
	var gP, gQ, gR, gS, gT, gU, E, gV, gW, gX int32
	var cF, gY, gZ, cG, Y, cH, cI, aO, cJ, bm, aP, cK, bn, cL, cM, cN int64
	var s, t, cO, g0, g1, K, cP, cQ, F, am, aQ, cR, aR, cS, A, cT int64
	var B, cU, g2, cV, aS, cW, g3, cX, bo, bp, g4, cY, bq, br, bs, cZ int64
	var bt, c0, bu, g5, c1, L, aT, aU, an, g6, g7, N, c2, c3, G, bv int64
	var aV, g8, c4, bw, k, l int64
	Z = 0
	cF = 0
	c5 = m.G1
	if c5 == 2 {
		goto l
	}
	O = l0
	n = l1
	bx = Z
	by = Z
	bz = Z
	cG = cF
	e = Z
	Y = cF
m:
	dg = m.G1
	if dg == 2 {
		goto n
	}
	d = Z
o:
	dn = m.G1
	if dn == 0 {
		goto p
	}
	b = bx
	ao = by
	v = bz
	aO = cG
q:
	dp = m.G1
	bA = 0
	if base.B2i32(dp == bA)|base.B2i32(d == bA) != 0 {
		goto r
	}
	aW = ao
s:
	ds = m.G1
	if ds != 0 {
		goto t
	}
	aa = base.B2i32(0 <= aW)
u:
	dt = m.G1
	if dt == 0 {
		goto v
	}
	ap = O
	bm = aO
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	dw = m.G1
	if dw == 0 {
		al = n
		goto d
	}
	ab = ap
	aP = bm
z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	aq = aa
D:
	dB = m.G1
	if dB == 0 {
		goto E
	}
	ar = ab
	bn = aP
F:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	dE = m.G1
	if dE == 0 {
		al = n
		goto d
	}
	p = ar
	cL = bn
I:
	dF = m.G1
	if dF == 0 {
		goto J
	}
	ac = aq
	s = cL
	t = Y
K:
	dG = m.G1
	if dG|ac == 0 {
		goto L
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	r = ac
N:
	ed = m.G1
	if ed != 0 {
		goto O
	}
	a0 = base.B2i32(r == 0)
P:
	ee = m.G1
	if ee == 0 {
		goto Q
	}
	q = r
	a1 = a0
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	av = a1
T:
	eT = m.G1
	if eT == 0 {
		goto U
	}
	aw = av
	am = s
V:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	R = aw
X:
	eY = m.G1
	if eY == 0 {
		goto Y
	}
	u = q
	x = R
	A = am
	y = e
b:
	e0 = m.G1
	if e0 != 0 {
		goto Z
	}
	cT = base.I64_extend_i32_u(u)
aa:
	S = u
	T = x
	B = cT
	U = y
c:
	e1 = m.G1
	if e1 == 0 {
		goto ab
	}
	ax = S
	ay = T
	V = U
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 7) != 0 {
		goto ad
	}
ae:
	e4 = m.G1
	if e4 == 0 {
		goto af
	}
	az = ax
	ae = ay
	aS = B
ag:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
	ba = az
ai:
	e8 = m.G1
	if e8 != 0 {
		goto aj
	}
	aA = base.B2i32(0 <= ba)
ak:
	e9 = m.G1
	if e9 == 0 {
		goto al
	}
	aB = aA
	aC = ae
	bp = aS
	aD = V
am:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	af = aB
	ag = aC
	bq = bp
	ah = aD
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
as:
	ff = m.G1
	if ff == 0 {
		goto at
	}
	aE = p
	bs = bq
au:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
aw:
	fi = m.G1
	if fi == 0 {
		al = n
		goto d
	}
	bb = aE
	b6 = af
	b7 = ag
	cZ = bs
	b8 = ah
ax:
	fj = m.G1
	if fj == 0 {
		goto ay
	}
	aF = bb
	ai = b6
	W = b7
	bu = cZ
	X = b8
az:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
aB:
	fm = m.G1
	if fm == 0 {
		goto aC
	}
	aG = aF
	L = bu
	aT = t
aD:
	fn = m.G1
	if fn == 0 {
		goto aE
	}
	bc = aG
	an = aT
aF:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 13) != 0 {
		goto aG
	}
	bg = bc
aH:
	fU = m.G1
	if fU == 0 {
		aj = bg
		aV = an
		goto h
	}
	cl = bg
	bv = an
aI:
	fV = m.G1
	if fV != 0 {
		goto aJ
	}
	cm = base.I32_wrap_i64(bv)
aK:
	aj = cm
	aV = bv
h:
	fW = m.G1
	if fW != 0 {
		goto aL
	}
	aI = base.B2i32(L&1 == 0)
aM:
	fX = m.G1
	if fX == 0 {
		goto aN
	}
	aJ = aI
aO:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
	c4 = L
aQ:
	cn = aJ
	bw = c4
aR:
	f0 = m.G1
	if f0 == 0 {
		goto aS
	}
	aK = cn
	aL = W
aT:
	cp = 1
	f2 = m.G1
	if f2|aK == 0 {
		cA = aL<<(uint(cp)%32) | cp
		goto aU
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
	cz = aK
aW:
	cA = cz
aU:
	gB = m.G1
	if gB == 0 {
		goto aX
	}
aY:
	al = n
d:
	gO = m.G1
	if gO == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 40
	c9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	db = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gY = *(*int64)(unsafe.Add(a, uint32(C)+20))
	de = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gZ = *(*int64)(unsafe.Add(a, uint32(C)+32))
	df = *(*int32)(unsafe.Add(a, uint32(C)+4))
	O = da
	n = df
	bx = db
	by = dc
	bz = dd
	cG = gY
	e = de
	Y = gZ
	goto m
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = j
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = l
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 40
	m.StepsLeft = c
	return 0
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto o
p:
	do = m.G0
	H = do - 224
	m.G0 = H
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(H)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(H)+120)) = cI
	*(*int64)(unsafe.Add(a, uint32(H)+112)) = cH
	b = H
	ao = H + 120
	v = H + 112
	aO = cI
	goto q
r:
	m.StepsLeft = c - 1
	dq = Fn10339(m, ao, v)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = O
		g = ao
		h = v
		k = aO
		i = e
		l = Y
		j = 0
		goto a
	}
	aW = dq
	goto s
t:
	aa = aW
	goto u
v:
	if aa != 0 {
		ab = O
		aP = aO
		goto z
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cJ
	ap = b + 8
	bm = cJ
	goto w
x:
	m.StepsLeft = c - 1
	Fn10366(m, ap, n)
	a = m.M
	c = m.StepsLeft
	bB = 1
	dv = m.G1
	if dv == bB {
		f = ap
		g = aa
		h = v
		k = bm
		i = e
		l = Y
		j = bB
		goto a
	}
	goto y
A:
	m.StepsLeft = c - 1
	Fn10367(m)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = ab
		g = aa
		h = v
		k = aP
		i = e
		l = Y
		j = 2
		goto a
	}
	goto B
C:
	dA = *(*int32)(unsafe.Add(a, _consts[80]))
	aq = dA
	goto D
E:
	if aq != 0 {
		p = ab
		cL = aP
		goto I
	}
	cK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	ar = b + 16
	bn = cK
	goto F
G:
	m.StepsLeft = c - 1
	Fn10366(m, ar, n)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = ar
		g = aq
		h = v
		k = bn
		i = e
		l = Y
		j = 3
		goto a
	}
	goto H
J:
	cM = *(*int64)(unsafe.Add(a, _consts[81]))
	cN = cM - -4611686018427387904
	ac = base.B2i32(cN < 0)
	s = cM
	t = cN
	goto K
L:
	cO = 1
	S = ac
	T = v
	B = s<<(uint(cO)%64) | cO
	U = e
	goto c
M:
	bC = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	K = s
	bD = bC
	cP = 0
a1:
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	bE = bC
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	as = bD
	F = cP
a5:
	dX = m.G1
	bG = 0
	if base.B2i32(dX == bG)|base.B2i32(bE == bG) != 0 {
		goto a6
	}
	w = as
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ec = m.G1
	if ec == 1 {
		f = p
		g = ac
		h = v
		k = s
		i = e
		l = t
		j = 4
		goto a
	}
	r = aZ
	goto N
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dM)))
	g0 = *(*int64)(unsafe.Add(a, uint32(aX)))
	g1 = *(*int64)(unsafe.Add(a, uint32(aX)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	K = g0
	bD = dN
	cP = g1
	goto a1
a9:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = K
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = F
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	aZ = 0
	goto e
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bE = dU
	goto a3
a4:
	if !(uint64(K+1073741824) <= 2147483647) {
		cQ = K >> 63
		dW = *(*int32)(unsafe.Add(a, _consts[14]))
		as = dW
		F = cQ ^ K - cQ
		goto a5
	}
	bF = 1
	aZ = base.I32_wrap_i64(K)<<(uint(bF)%32) | bF
	goto e
a6:
	bH = 1
	m.StepsLeft = c - 1
	dY = Fn4117(m, as, 2, bH)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == bH {
		goto a9
	}
	w = dY
	goto a7
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if bI&16384 != 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int64)(unsafe.Add(a, uint32(d1))) = F
	if 4294967296 <= uint64(F) {
		goto bb
	}
	bL = base.B2i32(base.I32_wrap_i64(F) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = bL
bd:
	if K < 0 {
		goto be
	}
bf:
	aZ = w
	goto e
ba:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = F
	if base.I32_wrap_i64(F) != 0 {
		goto bg
	}
	bJ = 0
bh:
	if 4294967296 <= uint64(F) {
		goto bi
	}
	bK = bJ
bj:
	*(*int32)(unsafe.Add(a, uint32(w))) = bI&-16744449 | bK
	goto bd
bg:
	bJ = 32768
	goto bh
bi:
	bK = 65536
	goto bj
bb:
	bL = 2
	goto bc
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d2 & -8193
	goto bf
O:
	a0 = v
	goto P
Q:
	if a0 != 0 {
		o = r
		goto f
	}
	if r&3 != 0 {
		o = r
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if ef&31 != 15 {
		o = r
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+16)))
	eg = base.B2i32(bM != 3)
	if bM != 3 {
		u = r
		x = eg
		A = s
		y = e
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r+12)))
	o = eh
f:
	bN = 0
	bO = base.B2i32(o&1 == bN)
	if bO == bN {
		goto bk
	}
	ei = base.B2i32(o == 0)
	if o == 0 {
		u = o
		x = ei
		A = s
		y = e
		goto b
	}
	bP = o & 2
	if bP != 0 {
		u = o
		x = bP
		A = s
		y = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	bR = base.B2i32(bQ&31 != 10)
	if bQ&31 != 10 {
		u = o
		x = bR
		A = s
		y = e
		goto b
	}
	q = o
	a1 = bR
	goto R
bk:
	S = o
	T = bO
	B = base.I64_extend_i32_s(o)
	U = e
	goto c
S:
	a2 = 0
	ek = m.G1
	if ek == 2 {
		goto bl
	}
	at = q
	P = a2
	bS = a2
bm:
	es = m.G1
	if es == 2 {
		goto bn
	}
	bT = a2
bo:
	ez = m.G1
	if ez == 0 {
		goto bp
	}
	Q = bS
bq:
	eB = m.G1
	bV = 0
	if base.B2i32(eB == bV)|base.B2i32(bT == bV) != 0 {
		goto br
	}
	D = at
bs:
	eE = m.G1
	if eE == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		f = p
		g = q
		h = a1
		k = s
		i = e
		l = t
		j = 5
		goto a
	}
	av = b2
	goto T
bl:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	eq = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	er = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	at = ep
	P = er
	bS = eq
	goto bm
bu:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = at
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = Q
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	b2 = 0
	goto i
bn:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bT = ey
	goto bo
bp:
	eA = m.G0
	bU = eA - 16
	m.G0 = bU
	Q = bU
	goto bq
br:
	m.StepsLeft = c - 1
	eC = Fn7566(m, at)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bu
	}
	D = eC
	goto bs
bt:
	if D&1 != 0 {
		goto bv
	}
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if bX&16384 == 0 {
		goto bw
	}
	a4 = D + 12
	bY = int32(uint32(bX)>>15) & 511
bx:
	au = a4
	a5 = bY<<2 + a4
by:
	ad = a5
	a6 = au - a5
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ad) <= uint32(au) {
		goto bA
	}
	bZ = 4
	b0 = ad - bZ
	eH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if eH == 0 {
		ad = b0
		a6 = a6 + bZ
		goto bz
	}
bA:
	if ad == au {
		goto bB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	b1 = base.I32_clz(eI)
	if P != 0 {
		goto bC
	}
bD:
	a8 = 0 - (a6 + int32(uint32(b1)>>3))
j:
	m.G0 = Q + 16
	b2 = a8
	goto i
bv:
	bW = D >> 31
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D>>1 ^ bW - bW
	au = Q + 12
	a5 = Q + 16
	goto by
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	eG = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a4 = eF
	bY = eG
	goto bx
bB:
	a7 = 0
	if P == a7 {
		a8 = a7
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	a8 = a7
	goto j
bC:
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 & 7
	goto bD
U:
	eU = base.B2i32(8 < uint32(av))
	if 8 < uint32(av) {
		u = q
		x = eU
		A = s
		y = e
		goto b
	}
	aw = b + 152
	am = 1
	goto V
W:
	b3 = 1
	m.StepsLeft = c - 1
	eW = Fn4142(m, q, aw, b3, 8, 0, 64)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == b3 {
		f = p
		g = q
		h = aw
		k = am
		i = e
		l = t
		j = 6
		goto a
	}
	R = eW
	goto X
Y:
	I = R + 1
	switch I {
	case 0:
		goto bE
	case 1:
		S = q
		T = R
		B = am
		U = I
		goto c
	default:
	}
	eZ = base.B2i32(R != 1)
	if R != 1 {
		u = q
		x = eZ
		A = am
		y = I
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	b5 = base.B2i32(4611686018427387903 < uint64(aR))
	if 4611686018427387903 < uint64(aR) {
		u = q
		x = b5
		A = aR
		y = I
		goto b
	}
	cS = 1
	S = q
	T = b5
	B = aR<<(uint(cS)%64) | cS
	U = I
	goto c
bE:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	b4 = base.B2i32(4611686018427387904 < uint64(aQ))
	if 4611686018427387904 < uint64(aQ) {
		u = q
		x = b4
		A = aQ
		y = I
		goto b
	}
	cR = 1
	S = q
	T = b4
	B = cR - aQ<<(uint(cR)%64)
	U = I
	goto c
Z:
	cT = A
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	cU = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	ax = b + 136
	ay = b + 104
	V = b + 96
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn10256(m, ax, ay, V)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = p
		g = ax
		h = ay
		k = B
		i = V
		l = t
		j = 7
		goto a
	}
	goto ae
af:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g2
	cV = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	az = b + 88
	ae = b + 80
	aS = cV
	goto ag
ah:
	m.StepsLeft = c - 1
	e6 = Fn10339(m, az, ae)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		f = p
		g = az
		h = ae
		k = aS
		i = V
		l = t
		j = 8
		goto a
	}
	ba = e6
	goto ai
aj:
	aA = ba
	goto ak
al:
	if aA != 0 {
		bb = p
		b6 = aA
		b7 = ae
		cZ = aS
		b8 = V
		goto ax
	}
	cW = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	g3 = int64(*(*int32)(unsafe.Add(a, _consts[80])))
	cX = 1
	bo = g3<<(uint(cX)%64) | cX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	aB = b + 128
	aC = b + 56
	bp = bo
	aD = b + 48
	goto am
an:
	m.StepsLeft = c - 1
	Fn10256(m, aB, aC, aD)
	a = m.M
	c = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = p
		g = aB
		h = aC
		k = bp
		i = aD
		l = t
		j = 9
		goto a
	}
	goto ao
ap:
	g4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	af = b + 152
	ag = b + 40
	bq = cY
	ah = b + 32
	goto aq
ar:
	m.StepsLeft = c - 1
	Fn10281(m, af, ag, ah)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = p
		g = af
		h = ag
		k = bq
		i = ah
		l = t
		j = 10
		goto a
	}
	goto as
at:
	br = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(p))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = br
	aE = b + 24
	bs = br
	goto au
av:
	m.StepsLeft = c - 1
	Fn10366(m, aE, n)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = aE
		g = af
		h = ag
		k = bs
		i = ah
		l = t
		j = 11
		goto a
	}
	goto aw
ay:
	bt = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	c0 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	aF = b + 72
	ai = b - -64
	W = b + 152
	bu = bt
	X = b + 216
	goto az
aA:
	m.StepsLeft = c - 1
	Fn10268(m, aF, ai, W, X)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = aF
		g = ai
		h = W
		k = bu
		i = X
		l = t
		j = 12
		goto a
	}
	goto aB
aC:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aG = base.B2i32(c1&1 == 0)
	L = g5
	aT = c1
	goto aD
aE:
	if aG != 0 {
		cl = aG
		bv = aT
		goto aI
	}
	aU = aT >> 1
	b9 = base.B2i32(2147483647 < uint64(aU+1073741824))
	if b9 != 0 {
		bc = b9
		an = aU
		goto aF
	}
	ca = 1
	aj = base.I32_wrap_i64(aU)<<(uint(ca)%32) | ca
	aV = aU
	goto h
aG:
	cb = 0
	fp = m.G1
	if fp == 2 {
		goto bF
	}
	N = an
	cc = cb
	c2 = 0
bG:
	fv = m.G1
	if fv == 2 {
		goto bH
	}
	cd = cb
bI:
	fC = m.G1
	if fC == 0 {
		goto bJ
	}
	aH = cc
	G = c2
bK:
	fE = m.G1
	cf = 0
	if base.B2i32(fE == cf)|base.B2i32(cd == cf) != 0 {
		goto bL
	}
	z = aH
bM:
	fH = m.G1
	if fH == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fT = m.G1
	if fT == 1 {
		f = bc
		g = ai
		h = W
		k = L
		i = X
		l = an
		j = 13
		goto a
	}
	bg = bf
	goto aH
bF:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 20
	ft = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ft)))
	g6 = *(*int64)(unsafe.Add(a, uint32(bd)))
	g7 = *(*int64)(unsafe.Add(a, uint32(bd)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	N = g6
	cc = fu
	c2 = g7
	goto bG
bO:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(be))) = N
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(be)+12)) = G
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	bf = 0
	goto g
bH:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cd = fB
	goto bI
bJ:
	if !(uint64(N+1073741824) <= 2147483647) {
		c3 = N >> 63
		fD = *(*int32)(unsafe.Add(a, _consts[14]))
		aH = fD
		G = c3 ^ N - c3
		goto bK
	}
	ce = 1
	bf = base.I32_wrap_i64(N)<<(uint(ce)%32) | ce
	goto g
bL:
	cg = 1
	m.StepsLeft = c - 1
	fF = Fn4117(m, aH, 2, cg)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == cg {
		goto bO
	}
	z = fF
	goto bM
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if ch&16384 != 0 {
		goto bP
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = G
	if 4294967296 <= uint64(G) {
		goto bQ
	}
	ck = base.B2i32(base.I32_wrap_i64(G) != 0)
bR:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = ck
bS:
	if N < 0 {
		goto bT
	}
bU:
	bf = z
	goto g
bP:
	*(*int64)(unsafe.Add(a, uint32(z+12))) = G
	if base.I32_wrap_i64(G) != 0 {
		goto bV
	}
	ci = 0
bW:
	if 4294967296 <= uint64(G) {
		goto bX
	}
	cj = ci
bY:
	*(*int32)(unsafe.Add(a, uint32(z))) = ch&-16744449 | cj
	goto bS
bV:
	ci = 32768
	goto bW
bX:
	cj = 65536
	goto bY
bQ:
	ck = 2
	goto bR
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ & -8193
	goto bU
aJ:
	cm = cl
	goto aK
aL:
	aI = ai
	goto aM
aN:
	if aI == 0 {
		cn = aI
		bw = L >> 1
		goto aR
	}
	aJ = base.I32_wrap_i64(L)
	goto aO
aP:
	m.StepsLeft = c - 1
	g8 = Fn7374(m, aJ)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		f = aj
		g = aJ
		h = W
		k = L
		i = X
		l = aV
		j = 14
		goto a
	}
	c4 = g8
	goto aQ
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	m.StepsLeft = c - 1
	f1 = Fn10368(m, b+216, b+152)
	a = m.M
	c = m.StepsLeft
	if f1 != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(b)+172))
		aK = base.B2i32(co+1073743724 < 0)
		aL = co + 1900
		goto aT
	}
	al = 0
	goto d
aV:
	bh = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	ak = aL
	cq = bh
	cr = bh
b0:
	gc = m.G1
	if gc == 2 {
		goto b1
	}
	cs = bh
b2:
	gj = m.G1
	if gj == 0 {
		goto b3
	}
	aM = cq
	aN = cr
b4:
	gl = m.G1
	cu = 0
	if base.B2i32(gl == cu)|base.B2i32(cs == cu) != 0 {
		goto b5
	}
	J = aM
b6:
	gp = m.G1
	if gp == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gA = m.G1
	if gA == 1 {
		f = aj
		g = aK
		h = aL
		k = bw
		i = X
		l = aV
		j = 15
		goto a
	}
	cz = cy
	goto aW
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ak = f9
	cq = ga
	cr = gb
	goto b0
b8:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aN
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	cy = 0
	goto k
b1:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cs = gi
	goto b2
b3:
	ct = ak >> 31
	gk = *(*int32)(unsafe.Add(a, _consts[14]))
	aM = gk
	aN = ct ^ ak - ct
	goto b4
b5:
	bj = 1
	m.StepsLeft = c - 1
	gm = Fn4117(m, aM, bj, bj)
	a = m.M
	c = m.StepsLeft
	gn = m.G1
	if gn == bj {
		goto b8
	}
	J = gm
	goto b6
b7:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk&16384 != 0 {
		goto b9
	}
	gq = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = aN
	cw = bk
	cx = 1
ca:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cx
	if ak < 0 {
		goto cb
	}
cc:
	cy = J
	goto k
b9:
	cv = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	cw = cv
	cx = aN
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(J))) = cw & -8193
	goto cc
aX:
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aj
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+184)))
	cC = 9
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+176)))
	cD = n + 20
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	gG = gC<<(uint(cC)%32)&1536 | (gD<<6&448 | (gE&63488 | gF&63))
	*(*uint16)(unsafe.Add(a, uint32(cD))) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cE = n + 16
	gK = *(*int32)(unsafe.Add(a, uint32(cE)))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(cE))) = (gL+cB)&511 | (gM<<23&528482304 | (gH<<18&8126464 | (gI<<13&253952 | ((gJ<<(uint(cC)%32)+512)&7680 | gK&-536870912))))
	gN = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = gN
	goto aY
aZ:
	m.G0 = b + 224
	m.StepsLeft = c
	return al
}
func Fn10633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, gF, gG, gH, gI, gJ, F, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, u, R, at, dK, dL, dM, a5, dN, dO, aI, au, gV, gW, gX int32
	var gY, gZ, g0, g1, d, g2, g3, dP, cv, g4, dQ, g5, g6, s, cw, p int32
	var q, S, g7, dR, cx, g8, dS, cy, g9, ha, hb, hc, hd, dT, he, hf int32
	var dU, dV, hg, hh, hi, hj, hk, hl, hm, dW, hn, ho, dX, hp, a6, a7 int32
	var hq, hr, dY, a8, hs, dZ, ht, hu, d0, cz, hv, hw, hx, hy, hz, hA int32
	var hB, d1, hC, hD, hE, d2, hF, T, hG, hH, hI, hJ, d3, av, a9, hK int32
	var ba, hL, hM, bb, aJ, aK, hN, hO, d4, hP, bc, hQ, d5, hR, d6, d7 int32
	var aw, bd, be, bf, hS, d8, d9, ea, eb, cA, cB, bg, bh, hT, hU, ec int32
	var ed, cC, cD, bi, ee, ef, eg, eh, ei, cE, ej, ek, cF, el, em, cG int32
	var en, eo, hV, cH, bj, r, cI, hW, ep, eq, hX, c, cJ, v, hY, hZ int32
	var h0, bk, aL, t, h1, er, h2, h3, h4, h5, h6, bl, h7, h8, h9, ia int32
	var bm, bn, aM, bo, ib, ic, id, ie, ig, ih, ii, aN, ij, es, ik, il int32
	var an, im, cK, in, io, bp, ip, cL, U, iq, ir, et, is, ao, it, iu int32
	var bq, iv, iw, ix, ap, iy, iz, eu, ev, br, iA, iB, iC, ew, iD, ex int32
	var aq, iE, ey, ez, iF, bs, bt, bu, bv, iG, iH, iI, iJ, iK, iL, bw int32
	var iM, iN, iO, eA, iP, x, iQ, iR, eB, bx, aO, iS, cM, cN, iT, iU int32
	var cO, iV, aP, ai, iW, ax, iX, iY, iZ, i0, i1, by, i2, i3, i4, i5 int32
	var ay, eC, eD, eE, i6, i7, i8, i9, ja, jb, jc, eF, jd, je, cP, bz int32
	var jf, jg, eG, eH, eI, eJ, bA, cQ, cR, eK, jh, bB, ji, jj, eL, aQ int32
	var bC, jk, eM, jl, eN, jm, jn, cS, jo, eO, jp, jq, jr, eP, cT, js int32
	var jt, ju, jv, jw, jx, jy, bD, jz, jA, jB, eQ, jC, N, jD, cU, bE int32
	var jE, jF, jG, bF, y, z, jH, jI, bG, jJ, bH, jK, jL, jM, jN, jO int32
	var bI, jP, jQ, jR, jS, aj, az, aR, eR, jT, jU, jV, jW, jX, jY, jZ int32
	var cV, j0, aA, j1, j2, eS, eT, eU, bJ, bK, j3, cW, eV, j4, eW, j5 int32
	var j6, j7, eX, j8, eY, bL, bM, j9, ka, cX, kb, eZ, kc, kd, e0, e1 int32
	var e2, e3, ke, kf, kg, kh, ki, kj, bN, kk, kl, km, e4, kn, V, ko int32
	var kp, bO, kq, bP, kr, ks, kt, ku, kv, bQ, kw, kx, ky, kz, ak, aB int32
	var aS, e5, kA, kB, kC, kD, kE, kF, kG, cY, kH, aC, kI, kJ, e6, e7 int32
	var e8, bR, bS, kK, cZ, e9, kL, fa, kM, kN, kO, fb, kP, fc, bT, bU int32
	var kQ, kR, c0, kS, fd, kT, kU, fe, ff, fg, fh, kV, kW, kX, kY, kZ int32
	var k0, bV, k1, k2, k3, fi, k4, G, k5, k6, fj, fk, c1, fl, fm, fn int32
	var bW, c2, aT, k7, k8, k9, bX, bY, la, c3, lb, lc, ld, le, lf, bZ int32
	var lg, lh, li, lj, c4, c5, fo, fp, lk, ll, lm, ln, lo, lp, lq, fq int32
	var lr, ls, aU, b0, b1, c6, lt, fr, lu, lv, fs, lw, lx, c7, ft, ly int32
	var lz, lA, lB, lC, lD, b2, lE, lF, lG, fu, lH, fv, fw, b3, lI, b4 int32
	var lJ, c8, c9, lK, lL, da, lM, b5, lN, db, dc, lO, lP, dd, lQ, fx int32
	var fy, A, B, W, X, al, lR, fz, fA, fB, lS, fC, lT, aV, b6, Y int32
	var lU, de, df, lV, lW, aW, lX, aD, lY, lZ, l3, l4, l5, b7, l6, l7 int32
	var l8, l9, aE, fD, fE, fF, ma, mb, mc, md, me, mf, mg, fG, mh, mi int32
	var dg, b8, mj, mk, fH, fI, fJ, fK, b9, dh, di, fL, ml, ca, mm, mn int32
	var fM, aX, cb, mo, fN, mp, fO, mq, mr, dj, ms, fP, mt, mu, mv, fQ int32
	var dk, mw, mx, my, mz, mA, mB, mC, cc, mD, mE, mF, fR, mG, O, mH int32
	var dl, cd, mI, mJ, mK, fS, ce, H, C, I, D, E, J, K, mL, mM int32
	var cf, mN, mO, dm, mP, mQ, mR, mS, mT, fT, mU, mV, fU, fV, mW, mX int32
	var mY, mZ, m0, m1, m2, fW, m3, m4, fX, m5, cg, ch, m6, m7, fY, ci int32
	var m8, fZ, m9, na, f0, dn, nb, nc, nd, ne, nf, ng, nh, f1, ni, nj int32
	var nk, f2, nl, am, nm, nn, f3, do, dp, dq, no, np, nq, f4, dr, cj int32
	var nr, f5, ns, ds, aY, nt, f6, f7, nu, nv, w, nw, nx, ny, nz, nA int32
	var nB, dt, nC, nD, nE, du, aZ, dv, nF, nG, nH, nI, nJ, nK, nL, f8 int32
	var nM, f9, dw, nN, ga, nO, nP, nQ, nR, nS, nT, nU, nV, dx, nW, nX int32
	var nY, gb, nZ, gc, n0, ck, n1, dy, dz, n2, n3, dA, n4, ar, n5, aF int32
	var n6, n7, n8, n9, oa, cl, ob, oc, od, oe, aG, gd, ge, gf, of, og int32
	var oh, oi, oj, ok, ol, gg, om, on, dB, cm, oo, op, gh, gi, gj, gk int32
	var cn, dC, dD, gl, oq, co, or, os, gm, a0, cp, ot, gn, ou, gp, ov int32
	var ow, dE, ox, gq, oy, oz, oA, gr, dF, oB, oC, oD, oE, oF, oG, oH int32
	var cq, oI, oJ, oK, gs, oL, Z, oM, oN, oO, aa, ab, ac, ad, ae, af int32
	var P, ag, ah, oP, cr, oQ, oR, oS, oT, oU, a1, oV, oW, oX, oY, oZ int32
	var aH, gt, gu, gv, dG, o0, o1, o2, o3, o4, o5, o6, dH, o7, o8, gw int32
	var o9, pa, cs, a2, as, pb, ct, pc, gx, pd, gy, pe, gz, pf, gA, pg int32
	var dI, cu, ph, dJ, pi, pj, a3, pk, pl, gB, pm, pn, po, pp, pq, pr int32
	var ps, gC, gD, gE, pt, pu, pv, pw, px, py, a4, pz, pA, pB, pC, pD int32
	var e, f, g, h, i, j, k, l, n, o, pE, pF, pG, pH, pI, pJ int32
	var L, pK, pL, pM int32
	var pN, pO, pP, pQ, pR, pS, pT int64
	_, _, _, _, _ = pi, pj, pl, po, pq
	Q = 0
	gF = m.G1
	if gF == 2 {
		goto O
	}
	u = l0
	R = l1
	at = l2
	dK = Q
	dL = Q
	dM = Q
	a5 = Q
	dN = Q
	dO = Q
	aI = Q
	au = Q
P:
	gV = m.G1
	if gV == 2 {
		goto Q
	}
	d = Q
R:
	g2 = m.G1
	if g2 == 0 {
		goto S
	}
	s = dK
	cw = dL
	p = dM
	q = dN
	S = dO
T:
	g7 = m.G1
	if g7 == 0 {
		goto U
	}
	cx = cw
V:
	g8 = m.G1
	dS = 0
	if base.B2i32(g8 == dS)|base.B2i32(d == dS) != 0 {
		goto W
	}
	T = a5
X:
	hG = m.G1
	if hG == 0 {
		goto Y
	}
	av = cx
	a9 = aI
Z:
	hK = m.G1
	if hK == 0 {
		goto aa
	}
	bb = T
	aJ = a9
	aK = au
ab:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 1) != 0 {
		goto ac
	}
	bc = bb
ad:
	hQ = m.G1
	if hQ == 0 {
		goto ae
	}
	d6 = av
	d7 = bc
af:
	aw = d6
	bd = d7
	be = aJ
	bf = aK
f:
	hS = m.G1
	if hS != 0 {
		goto ag
	}
	d8 = p + 16
	if aw != 0 {
		goto ah
	}
	d9 = d8
ai:
	ea = d8
	eb = d9
aj:
	cA = ea
	cB = be
	bg = bf
	bh = eb
j:
	hT = m.G1
	if hT == 0 {
		goto ak
	}
	bj = bh
	r = cA
	cI = cB
al:
	hW = m.G1
	if hW == 0 {
		goto am
	}
	c = bj
	cJ = cI
	v = bg
an:
	hY = m.G1
	if hY == 0 {
		goto ao
	}
	bk = u
	aL = at
	t = cJ
ap:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	x = bk
ar:
	iQ = m.G1
	if iQ == 0 {
		goto as
	}
	bx = R
	aO = aL
at:
	iS = m.G1
	if iS == 0 {
		goto au
	}
	cN = bx
av:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 3) != 0 {
		goto aw
	}
ax:
	cO = cN
k:
	iV = m.G1
	if iV == 0 {
		goto ay
	}
	aP = cO
	ai = aO
az:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 4) != 0 {
		goto aA
	}
	N = s
aB:
	jD = m.G1
	if jD == 0 {
		goto aC
	}
	bE = aP
aD:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 5) != 0 {
		goto aE
	}
aF:
	jG = m.G1
	if jG == 0 {
		aa = x
		ab = bE
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	bF = bE
	y = ai
	z = N
l:
	jH = m.G1
	if jH == 0 {
		goto aG
	}
	bG = x
aH:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(d == 6) != 0 {
		goto aI
	}
	V = bG
aJ:
	ko = m.G1
	if ko == 0 {
		goto aK
	}
	bO = bF
aL:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 7) != 0 {
		goto aM
	}
	G = q
aN:
	k5 = m.G1
	if k5 == 0 {
		goto aO
	}
	bW = V
	c2 = bO
	aT = v
aP:
	k7 = m.G1
	if k7 == 0 {
		goto aQ
	}
	bX = bW
	bY = c2
aR:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 8) != 0 {
		goto aS
	}
	fv = bX
aT:
	fw = fv
	b3 = bY
aU:
	lI = m.G1
	if lI == 0 {
		goto aV
	}
	b4 = fw
aW:
	lJ = m.G1
	if lJ == 0 {
		goto aX
	}
	c9 = b4
aY:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(d == 9) != 0 {
		goto aZ
	}
a0:
	da = c9
m:
	lM = m.G1
	if lM == 0 {
		goto a1
	}
	b5 = da
a2:
	lN = m.G1
	if lN == 0 {
		goto a3
	}
	dc = b5
a4:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 10) != 0 {
		goto a5
	}
a6:
	dd = dc
n:
	lQ = m.G1
	if lQ == 0 {
		goto a7
	}
	fx = dd
	fy = b3
	A = y
	B = z
	W = G
	X = t
	al = aT
a8:
	lR = m.G1
	if lR == 0 {
		goto a9
	}
	aV = fx
	b6 = fy
	Y = r
ba:
	lU = m.G1
	if lU == 0 {
		goto bb
	}
	df = b6
bc:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 11) != 0 {
		goto bd
	}
be:
	aW = df
o:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(d == 12) != 0 {
		goto bf
	}
	O = aV
bg:
	mH = m.G1
	if mH == 0 {
		goto bh
	}
	cd = aW
bi:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(d == 13) != 0 {
		goto bj
	}
bk:
	mK = m.G1
	if mK == 0 {
		aa = O
		ab = cd
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	fS = O
	ce = cd
	H = A
	C = B
	I = c
	D = Y
	E = W
	J = X
	K = al
bl:
	mL = m.G1
	if mL == 0 {
		goto bm
	}
	cf = fS
bn:
	mN = m.G1
	if mN|cf == 0 {
		dr = ce
		cj = p + 16
		goto p
	}
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 14) != 0 {
		goto bo
	}
	am = cf
bp:
	nm = m.G1
	if nm == 0 {
		goto bq
	}
	dq = ce
br:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(d == 15) != 0 {
		goto bs
	}
	f4 = am
bt:
	dr = dq
	cj = f4
p:
	nr = m.G1
	if nr == 0 {
		goto bu
	}
	ds = cj
	aY = dr
bv:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(d == 16) != 0 {
		goto bw
	}
	w = ds
bx:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(d == 17) != 0 {
		goto by
	}
	gc = aY
bz:
	n0 = m.G1
	if n0 == 0 {
		goto bA
	}
	ck = gc
bB:
	n1 = m.G1
	if n1 == 0 {
		goto bC
	}
	dz = ck
bD:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(d == 18) != 0 {
		goto bE
	}
bF:
	dA = dz
q:
	n4 = m.G1
	if n4 != 0 {
		goto bG
	}
	ar = w + 4
bH:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 19) != 0 {
		goto bI
	}
	Z = C
bJ:
	oM = m.G1
	if oM == 0 {
		goto bK
	}
bL:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(d == 20) != 0 {
		goto bM
	}
bN:
	aa = w
	ab = ar
	ac = H
	ad = Z
	ae = I
	af = D
	P = E
	ag = J
	ah = K
b:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(d == 21) != 0 {
		goto bO
	}
r:
	pD = m.G1
	if pD == 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b
	return
O:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 44
	gJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(F)))
	gL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u = gK
	R = gU
	at = gL
	dK = gM
	dL = gN
	dM = gO
	a5 = gP
	dN = gQ
	dO = gR
	aI = gS
	au = gT
	goto P
a:
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = o
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI + 4
	pJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = n
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 44
	m.StepsLeft = b
	return
Q:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	d = g1
	goto R
S:
	g3 = m.G0
	dP = 16
	cv = g3 - dP
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = u
	g4 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	dQ = *(*int32)(unsafe.Add(a, uint32(u+dP)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	s = g6
	cw = base.B2i32(g5&1 == 0)
	p = dQ
	q = g4
	S = cv
	goto T
U:
	if cw == 0 {
		goto bR
	}
bS:
	cA = a5
	cB = aI
	bg = au
	bh = p + 16
	goto j
bT:
	cx = dR
	goto V
bR:
	dR = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if dR != 0 {
		goto bT
	}
	goto bS
W:
	cy = 0
	g9 = m.G1
	if g9 == 2 {
		goto bU
	}
	dU = cy
	dV = cy
bV:
	hg = m.G1
	if hg == 2 {
		goto bW
	}
	dW = cy
bX:
	hn = m.G1
	if hn == 0 {
		goto bY
	}
	a6 = dU
	a7 = dV
bZ:
	hq = m.G1
	if hq == 0 {
		goto b0
	}
	a8 = a6
b1:
	hs = m.G1
	dZ = 0
	if base.B2i32(hs == dZ)|base.B2i32(dW == dZ) != 0 {
		goto b2
	}
	d0 = a8
b3:
	cz = d0
s:
	hv = m.G1
	if hv == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hF = m.G1
	if hF == 1 {
		e = u
		f = R
		g = at
		h = s
		i = cx
		j = a5
		k = q
		l = aI
		n = au
		o = 0
		goto a
	}
	T = d2
	goto X
bU:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(dT)))
	hf = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	dU = he
	dV = hf
	goto bV
b5:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = a8
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = a7
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	d2 = 0
	goto t
bW:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dW = hm
	goto bX
bY:
	ho = m.G0
	dX = ho - 16
	m.G0 = dX
	hp = *(*int32)(unsafe.Add(a, _consts[83]))
	a6 = hp
	a7 = dX
	goto bZ
b0:
	if a6 == 0 {
		goto b6
	}
	hr = *(*int32)(unsafe.Add(a, _consts[84]))
	if hr == 0 {
		cz = a6
		goto s
	}
	m.StepsLeft = b - 1
	dY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dY
	a8 = dY
	goto b1
b6:
	cz = 20100960
	goto s
b2:
	m.StepsLeft = b - 1
	ht = Fn11085(m, a8)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto b5
	}
	d0 = ht
	goto b3
b4:
	m.G0 = a7 + 16
	d2 = cz
	goto t
Y:
	if T == 0 {
		goto u
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if hH != 0 {
		goto u
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if hI == 0 {
		cA = T
		cB = aI
		bg = au
		bh = p + 16
		goto j
	}
u:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	d3 = 0
	av = d3
	a9 = base.B2i32(hJ&1 == d3)
	goto Z
aa:
	if a9 != 0 {
		aw = av
		bd = T
		be = a9
		bf = au
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p+96)))
	hL = base.B2i32(ba == 0)
	if ba == 0 {
		aw = av
		bd = T
		be = ba
		bf = hL
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = hM
	aJ = ba
	aK = S + 12
	goto ab
ac:
	m.StepsLeft = b - 1
	hO = Fn9322(m, aJ, bb, aK)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	hP = m.G1
	if hP == d4 {
		e = u
		f = R
		g = at
		h = s
		i = av
		j = bb
		k = q
		l = aJ
		n = aK
		o = d4
		goto a
	}
	bc = hO
	goto ad
ae:
	d5 = base.B2i32(bc == 0)
	if bc == 0 {
		aw = av
		bd = d5
		be = aJ
		bf = aK
		goto f
	}
	hR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d6 = hR
	d7 = d5
	goto af
ag:
	ea = bd
	eb = aw
	goto aj
ah:
	d9 = aw
	goto ai
ak:
	hU = *(*int32)(unsafe.Add(a, uint32(u+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	ed = S + 4
	cC = 0
	cD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if cD <= cC {
		cH = cC
		goto v
	}
	if 174 < uint32(q) {
		goto b7
	}
	bi = q
b8:
	ee = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	ef = 2
	eg = ee + cD<<(uint(ef)%32)
	eh = 1
	ei = cD - eh
	cE = bi & ei
	ej = *(*int32)(unsafe.Add(a, uint32(eg+cE<<(uint(ef)%32))))
	if bi != int32(uint32(ej)>>(uint(eh)%32)) {
		goto b9
	}
	eo = cE
ca:
	hV = *(*int32)(unsafe.Add(a, uint32(ee+eo<<2)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = hV
	cH = 1
v:
	bj = base.B2i32(cH == 0)
	r = hU
	cI = ed
	goto al
b7:
	bi = int32(uint32(q) >> 4)
	goto b8
b9:
	ek = cE
	cF = 1
	el = ej
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el&1 == 0 {
		cH = cC
		goto v
	}
	em = 1
	cG = (ek + cF) & ei
	en = *(*int32)(unsafe.Add(a, uint32(eg+cG<<2)))
	if bi != int32(uint32(en)>>(uint(em)%32)) {
		ek = cG
		cF = cF + em
		el = en
		goto cb
	}
	eo = cG
	goto ca
am:
	if bj != 0 {
		fS = u
		ce = R
		H = at
		C = s
		I = bj
		D = r
		E = q
		J = cI
		K = bg
		goto bl
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eq = ep + 8
	hX = *(*int32)(unsafe.Add(a, uint32(eq)))
	c = ep
	cJ = eq
	v = base.B2i32(hX != 10)
	goto an
ao:
	if v != 0 {
		fx = u
		fy = R
		A = at
		B = s
		W = q
		X = cJ
		al = v
		goto a8
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u+40)))
	h0 = *(*int32)(unsafe.Add(a, uint32(u+36)))
	bk = S + 8
	aL = h0
	t = hZ
	goto ap
aq:
	er = 0
	h2 = m.G1
	if h2 == 2 {
		goto cc
	}
	bm = p
	bn = q
	aM = bk
	bo = er
cd:
	ib = m.G1
	if ib == 2 {
		goto ce
	}
	aN = er
cf:
	ij = m.G1
	es = 0
	if base.B2i32(ij == es)|base.B2i32(aN == es) != 0 {
		goto cg
	}
	an = bn
ch:
	im = m.G1
	if im != 0 {
		goto ci
	}
	cK = base.B2i32(an == 0)
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	cL = cK
	U = an
cl:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aN == 1) != 0 {
		goto cm
	}
	ao = bo
cn:
	it = m.G1
	if it == 0 {
		goto co
	}
	bq = cL
cp:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(aN == 2) != 0 {
		goto cq
	}
	ap = bq
cr:
	iy = m.G1
	if iy == 0 {
		goto cs
	}
	br = ap
ct:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(aN == 3) != 0 {
		goto cu
	}
	ew = br
cv:
	iD = m.G1
	if ew != 0 {
		goto cw
	}
	ex = 1
cx:
	if ex == 0 {
		ez = U
		goto cy
	}
	aq = U
c:
	iE = m.G1
	if iE != 0 {
		goto cz
	}
	ey = 0
cA:
	ez = ey
cy:
	iF = m.G1
	if iF == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iP = m.G1
	if iP == 1 {
		e = bk
		f = R
		g = aL
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 2
		goto a
	}
	x = eA
	goto ar
cc:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = h7
	bn = ia
	aM = h8
	bo = h9
	goto cd
d:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = bv
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bs
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bu
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 16
	eA = 0
	goto w
ce:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	aN = ii
	goto cf
cg:
	m.StepsLeft = b - 1
	ik = Fn10631(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		bs = bm
		bt = bn
		bu = bo
		bv = 0
		goto d
	}
	an = ik
	goto ch
ci:
	cK = bm
	goto cj
ck:
	if cK != 0 {
		aq = an
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if io != 10 {
		aq = an
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ip = base.B2i32(bp == 0)
	if bp == 0 {
		aq = bp
		goto c
	}
	cL = ip
	U = bp
	goto cl
cm:
	m.StepsLeft = b - 1
	ir = Fn5024(m, U, 19480360)
	a = m.M
	b = m.StepsLeft
	et = 1
	is = m.G1
	if is == et {
		bs = cL
		bt = U
		bu = bo
		bv = et
		goto d
	}
	ao = ir
	goto cn
co:
	iu = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	bq = iu
	goto cp
cq:
	m.StepsLeft = b - 1
	iw = Fn5024(m, bq, 19480424)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		bs = bq
		bt = U
		bu = ao
		bv = 2
		goto d
	}
	ap = iw
	goto cr
cs:
	if ap != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	aq = U
	goto c
cD:
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	ev = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if ev == 2 {
		aq = U
		goto c
	}
	br = ev
	goto ct
cC:
	pN = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	iz = *(*int32)(unsafe.Add(a, _consts[73]))
	pO = *(*int64)(unsafe.Add(a, uint32(iz+192)))
	if pN == pO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ao
	eu = ap + 8
	*(*int64)(unsafe.Add(a, uint32(eu))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 2
	aq = eu
	goto c
cu:
	m.StepsLeft = b - 1
	iB = Fn10009(m, br)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		bs = br
		bt = U
		bu = ao
		bv = 3
		goto d
	}
	ew = iB
	goto cv
cw:
	ex = iD
	goto cx
cz:
	ey = aq
	goto cA
cB:
	eA = ez
	goto w
as:
	if R != 0 {
		bF = R
		y = aL
		z = s
		goto l
	}
	iR = base.B2i32(x == 0)
	if x == 0 {
		bF = iR
		y = aL
		z = s
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(eB+28))) = s
	bx = base.B2i32(s == 0)
	aO = eB
	goto at
au:
	if bx != 0 {
		cO = bx
		goto k
	}
	cM = s & 3
	if cM != 0 {
		cO = cM
		goto k
	}
	cN = cM
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5546(m, x, s)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		e = x
		f = cN
		g = aO
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 3
		goto a
	}
	goto ax
ay:
	aP = aO + 36
	ai = aO + 40
	goto az
aA:
	ax = 0
	iX = m.G1
	if iX == 2 {
		goto cE
	}
	ay = ai
	eC = ax
	eD = ax
	eE = ax
cF:
	i6 = m.G1
	if i6 == 2 {
		goto cG
	}
	eF = ax
cH:
	jd = m.G1
	if jd == 0 {
		goto cI
	}
	eJ = ax
	bA = eC
	cQ = eD
	cR = eE
	eK = ax
cJ:
	jh = m.G1
	if jh == 0 {
		goto cK
	}
	aQ = bA
	bC = cR
cL:
	jk = m.G1
	if aQ != 0 {
		goto cM
	}
	eM = 1
cN:
	if eM != 0 {
		goto cO
	}
	eO = aQ
cP:
	jp = m.G1
	if jp == 0 {
		goto cQ
	}
	eP = eO
cR:
	cT = eP
x:
	js = m.G1
	if js == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jC = m.G1
	if jC == 1 {
		e = x
		f = aP
		g = ai
		h = s
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 4
		goto a
	}
	N = eQ
	goto aB
cE:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 16
	i1 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(by)))
	i3 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ay = i2
	eC = i4
	eD = i5
	eE = i3
	goto cF
cT:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = 0
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ay
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = cQ
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 16
	eQ = 0
	goto y
cG:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	eF = jc
	goto cH
cI:
	je = m.G0
	cP = je - 16
	m.G0 = cP
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = bz
	jf = *(*int32)(unsafe.Add(a, uint32(bz)))
	jg = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eG = 2
	eH = jf + jg<<(uint(eG)%32)
	eI = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	eJ = eH
	bA = eG
	cQ = cP
	cR = eI
	eK = base.B2i32(uint32(eH) <= uint32(eI))
	goto cJ
cK:
	if eK == 0 {
		goto cU
	}
cV:
	if ay == 0 {
		cT = bA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	cT = bA
	goto x
cW:
	aQ = base.B2i32(ay == 0)
	bC = bB
	goto cL
cU:
	bB = cR
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bB+16)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	if jj&128 == 0 {
		goto cW
	}
	eL = bB + 28
	if uint32(eL) < uint32(eJ) {
		bB = eL
		goto cX
	}
	goto cV
cM:
	eM = jk
	goto cN
cO:
	jl = m.G1
	eN = 0
	if base.B2i32(jl == eN)|base.B2i32(eF == eN) != 0 {
		goto cY
	}
	cS = aQ
cZ:
	jo = m.G1
	if jo == 0 {
		goto c0
	}
c1:
	eO = cS
	goto cP
cY:
	m.StepsLeft = b - 1
	jm = Fn11314(m, bC)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cT
	}
	cS = jm
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	goto c1
cQ:
	jq = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	jr = Fn7048(m, jq)
	a = m.M
	b = m.StepsLeft
	eP = jr
	goto cR
cS:
	m.G0 = cQ + 16
	eQ = cT
	goto y
aC:
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	if N == 0 {
		aa = x
		ab = aP
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	cU = N & 3
	if cU != 0 {
		aa = x
		ab = cU
		ac = ai
		ad = N
		ae = c
		af = r
		P = q
		ag = t
		ah = v
		goto b
	}
	bE = cU
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5546(m, x, N)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e = x
		f = bE
		g = ai
		h = N
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 5
		goto a
	}
	goto aF
aG:
	jI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bG = jI
	goto aH
aI:
	bH = 0
	jK = m.G1
	if jK == 2 {
		goto c2
	}
	aj = bG
	az = 19480360
	aR = bH
	eR = bH
c3:
	jT = m.G1
	if jT == 2 {
		goto c4
	}
	cV = bH
c5:
	j0 = m.G1
	if j0 != 0 {
		goto c6
	}
	aA = base.B2i32(aj == 0)
c7:
	j1 = m.G1
	if j1 == 0 {
		goto c8
	}
	eU = bH
	bJ = aR
	bK = aA
c9:
	j3 = m.G1
	if j3 == 0 {
		goto da
	}
db:
	j4 = m.G1
	eW = 0
	if base.B2i32(j4 == eW)|base.B2i32(cV == eW) != 0 {
		goto dc
	}
dd:
	j6 = m.G1
	if j6 == 0 {
		goto de
	}
df:
	j7 = m.G1
	if j7 == 0 {
		goto dg
	}
	bL = bJ
	bM = bK
g:
	j9 = m.G1
	if j9 == 0 {
		goto dh
	}
	cX = az
di:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(cV == 1) != 0 {
		goto dj
	}
dk:
	kd = m.G1
	if kd == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kn = m.G1
	if kn == 1 {
		e = bG
		f = bF
		g = y
		h = z
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 6
		goto a
	}
	V = e4
	goto aJ
c2:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 16
	jO = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bI)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = jP
	az = jQ
	aR = jS
	eR = jR
	goto c3
A:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = e3
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	kj = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = e1
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 16
	e4 = 0
	goto z
c4:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	cV = jZ
	goto c5
c6:
	aA = eR
	goto c7
c8:
	if aA != 0 {
		bL = aR
		bM = aA
		goto g
	}
	if aj&3 != 0 {
		bL = aR
		bM = aA
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if j2&31 != 12 {
		bL = aR
		bM = aA
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	eT = eS & -2
	eU = eT
	bJ = eS
	bK = eT
	goto c9
da:
	cW = eU
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == cW {
		goto df
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cW+52)))
	if eV != 0 {
		cW = eV
		goto dm
	}
	goto db
dc:
	m.StepsLeft = b - 1
	Fn5019(m, bK, az)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		e0 = az
		e1 = bJ
		e2 = bK
		e3 = 0
		goto A
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	eX = aj + 20
	if bJ&1 != 0 {
		goto dn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = j8
do:
	e4 = eY
	goto z
dn:
	eY = eX
	goto do
dh:
	ka = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = ka
	goto di
dj:
	m.StepsLeft = b - 1
	Fn5020(m, aj, cX)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	kc = m.G1
	if kc == eZ {
		e0 = cX
		e1 = bL
		e2 = bM
		e3 = eZ
		goto A
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	bO = kp
	goto aL
aM:
	bP = 0
	kr = m.G1
	if kr == 2 {
		goto dp
	}
	ak = bO
	aB = 19480424
	aS = bP
	e5 = bP
dq:
	kA = m.G1
	if kA == 2 {
		goto dr
	}
	cY = bP
ds:
	kH = m.G1
	if kH != 0 {
		goto dt
	}
	aC = base.B2i32(ak == 0)
du:
	kI = m.G1
	if kI == 0 {
		goto dv
	}
	e8 = bP
	bR = aS
	bS = aC
dw:
	kK = m.G1
	if kK == 0 {
		goto dx
	}
dy:
	kL = m.G1
	fa = 0
	if base.B2i32(kL == fa)|base.B2i32(cY == fa) != 0 {
		goto dz
	}
dA:
	kN = m.G1
	if kN == 0 {
		goto dB
	}
dC:
	kO = m.G1
	if kO == 0 {
		goto dD
	}
	bT = bR
	bU = bS
h:
	kQ = m.G1
	if kQ == 0 {
		goto dE
	}
	c0 = aB
dF:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(cY == 1) != 0 {
		goto dG
	}
dH:
	kU = m.G1
	if kU == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	k4 = m.G1
	if k4 == 1 {
		e = V
		f = bO
		g = y
		h = z
		i = c
		j = r
		k = q
		l = t
		n = v
		o = 7
		goto a
	}
	G = fi
	goto aN
dp:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 16
	kv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ak = kw
	aB = kx
	aS = kz
	e5 = ky
	goto dq
C:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = fh
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ak
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ff
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 16
	fi = 0
	goto B
dr:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	cY = kG
	goto ds
dt:
	aC = e5
	goto du
dv:
	if aC != 0 {
		bT = aS
		bU = aC
		goto h
	}
	if ak&3 != 0 {
		bT = aS
		bU = aC
		goto h
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if kJ&31 != 12 {
		bT = aS
		bU = aC
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	e7 = e6 & -2
	e8 = e7
	bR = e6
	bS = e7
	goto dw
dx:
	cZ = e8
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == cZ {
		goto dC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cZ+52)))
	if e9 != 0 {
		cZ = e9
		goto dJ
	}
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn5019(m, bS, aB)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		fe = aB
		ff = bR
		fg = bS
		fh = 0
		goto C
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	fb = ak + 20
	if bR&1 != 0 {
		goto dK
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = kP
dL:
	fi = fc
	goto B
dK:
	fc = fb
	goto dL
dE:
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	c0 = kR
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn5020(m, ak, c0)
	a = m.M
	b = m.StepsLeft
	fd = 1
	kT = m.G1
	if kT == fd {
		fe = c0
		ff = bT
		fg = bU
		fh = fd
		goto C
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if G == 0 {
		goto D
	}
	pP = *(*int64)(unsafe.Add(a, uint32(G+8)))
	k6 = *(*int32)(unsafe.Add(a, _consts[73]))
	pQ = *(*int64)(unsafe.Add(a, uint32(k6+192)))
	if pP == pQ {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(G+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 2
D:
	fj = *(*int32)(unsafe.Add(a, uint32(V)))
	fk = 4
	c1 = V + fk
	fl = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fj+fk))) = fl
	*(*int32)(unsafe.Add(a, uint32(fl))) = fj
	*(*int32)(unsafe.Add(a, uint32(c1))) = V
	*(*int32)(unsafe.Add(a, uint32(V))) = V
	fm = G + 16
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bW = base.B2i32(fm != fn)
	c2 = fn
	aT = c1
	goto aP
aQ:
	if bW != 0 {
		fw = bW
		b3 = c2
		goto aU
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(G)))
	k9 = *(*int32)(unsafe.Add(a, _consts[85]))
	bX = k9
	bY = k8
	goto aR
aS:
	c3 = 0
	lb = m.G1
	if lb == 2 {
		goto dM
	}
	c4 = bX
	c5 = bY
	fo = c3
	fp = c3
dN:
	lk = m.G1
	if lk == 2 {
		goto dO
	}
	fq = c3
dP:
	lr = m.G1
	if lr == 0 {
		goto dQ
	}
	b0 = c5
	b1 = fo
	c6 = fp
dR:
	lt = m.G1
	fr = 0
	if base.B2i32(lt == fr)|base.B2i32(fq == fr) != 0 {
		goto dS
	}
	fs = b0
dT:
	lw = m.G1
	if lw == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lH = m.G1
	if lH == 1 {
		e = bX
		f = bY
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 8
		goto a
	}
	fv = fu
	goto aT
dM:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 16
	lf = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	lh = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	li = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	c4 = lg
	c5 = lh
	fo = li
	fp = lj
	goto dN
dV:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = 0
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = c6
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	fu = 0
	goto E
dO:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	fq = lq
	goto dP
dQ:
	ls = m.G0
	aU = ls - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = c5
	b0 = aU + 12
	b1 = aU
	c6 = aU + 8
	goto dR
dS:
	m.StepsLeft = b - 1
	lu = Fn5921(m, c4, b0, c6)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		goto dV
	}
	fs = lu
	goto dT
dU:
	lx = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	m.G0 = b1 + 16
	if fs != 0 {
		goto dW
	}
	c7 = 10
dX:
	if c7 == 10 {
		goto dY
	}
	ft = c7
dZ:
	fu = ft
	goto E
dW:
	c7 = lx
	goto dX
dY:
	ft = 2
	goto dZ
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = z
	b4 = base.B2i32(z == 0)
	goto aW
aX:
	if b4 != 0 {
		da = b4
		goto m
	}
	c8 = z & 3
	if c8 != 0 {
		da = c8
		goto m
	}
	c9 = c8
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5546(m, p, z)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		e = c9
		f = b3
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 9
		goto a
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = y
	b5 = base.B2i32(y == 0)
	goto a2
a3:
	if b5 != 0 {
		dd = b5
		goto n
	}
	db = y & 3
	if db != 0 {
		dd = db
		goto n
	}
	dc = db
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5546(m, p, y)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		e = dc
		f = b3
		g = y
		h = z
		i = c
		j = r
		k = G
		l = t
		n = aT
		o = 10
		goto a
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = t
	goto r
a9:
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	fz = 4
	*(*int32)(unsafe.Add(a, uint32(A+fz))) = p
	fA = 12
	fB = c + fA
	lS = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = lS
	fC = c + fz
	lT = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(A+fA))) = lT
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	aV = fC
	b6 = base.B2i32(B == 0)
	Y = fB
	goto ba
bb:
	if b6 != 0 {
		aW = b6
		goto o
	}
	de = B & 3
	if de != 0 {
		aW = de
		goto o
	}
	df = de
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5546(m, p, B)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		e = aV
		f = df
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 11
		goto a
	}
	goto be
bf:
	aD = 0
	lY = m.G1
	if lY == 2 {
		goto d0
	}
	aE = aV
	fD = aD
	fE = aD
	fF = aD
d1:
	ma = m.G1
	if ma == 2 {
		goto d2
	}
	fG = aD
d3:
	mh = m.G1
	if mh == 0 {
		goto d4
	}
	fK = aD
	b9 = fD
	dh = fE
	di = fF
	fL = aD
d5:
	ml = m.G1
	if ml == 0 {
		goto d6
	}
	aX = b9
	cb = di
d7:
	mo = m.G1
	if aX != 0 {
		goto d8
	}
	fN = 1
d9:
	if fN != 0 {
		goto ea
	}
	fP = aX
eb:
	mt = m.G1
	if mt == 0 {
		goto ec
	}
	fQ = fP
ed:
	dk = fQ
F:
	mw = m.G1
	if mw == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	mG = m.G1
	if mG == 1 {
		e = aV
		f = aW
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 12
		goto a
	}
	O = fR
	goto bg
d0:
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 - 16
	l5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aE = l6
	fD = l8
	fE = l9
	fF = l7
	goto d1
ef:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = 0
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aE
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dh
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 16
	fR = 0
	goto G
d2:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	fG = mg
	goto d3
d4:
	mi = m.G0
	dg = mi - 16
	m.G0 = dg
	b8 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = b8
	mj = *(*int32)(unsafe.Add(a, uint32(b8)))
	mk = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	fH = 2
	fI = mj + mk<<(uint(fH)%32)
	fJ = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	fK = fI
	b9 = fH
	dh = dg
	di = fJ
	fL = base.B2i32(uint32(fI) <= uint32(fJ))
	goto d5
d6:
	if fL == 0 {
		goto eg
	}
eh:
	if aE == 0 {
		dk = b9
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	dk = b9
	goto F
ei:
	aX = base.B2i32(aE == 0)
	cb = ca
	goto d7
eg:
	ca = di
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm))))
	if mn&128 == 0 {
		goto ei
	}
	fM = ca + 28
	if uint32(fM) < uint32(fK) {
		ca = fM
		goto ej
	}
	goto eh
d8:
	fN = mo
	goto d9
ea:
	mp = m.G1
	fO = 0
	if base.B2i32(mp == fO)|base.B2i32(fG == fO) != 0 {
		goto ek
	}
	dj = aX
el:
	ms = m.G1
	if ms == 0 {
		goto em
	}
en:
	fP = dj
	goto eb
ek:
	m.StepsLeft = b - 1
	mq = Fn11314(m, cb)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		goto ef
	}
	dj = mq
	goto el
em:
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	goto en
ec:
	mu = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	mv = Fn7048(m, mu)
	a = m.M
	b = m.StepsLeft
	fQ = mv
	goto ed
ee:
	m.G0 = dh + 16
	fR = dk
	goto G
bh:
	*(*int32)(unsafe.Add(a, uint32(Y))) = O
	if O == 0 {
		aa = O
		ab = aW
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	dl = O & 3
	if dl != 0 {
		aa = O
		ab = dl
		ac = A
		ad = B
		ae = c
		af = Y
		P = W
		ag = X
		ah = al
		goto b
	}
	cd = dl
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5546(m, p, O)
	a = m.M
	b = m.StepsLeft
	mJ = m.G1
	if mJ == 1 {
		e = O
		f = cd
		g = A
		h = B
		i = c
		j = Y
		k = W
		l = X
		n = al
		o = 13
		goto a
	}
	goto bk
bm:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	cf = base.B2i32(mM&64 == 0)
	goto bn
bo:
	dm = 0
	mP = m.G1
	if mP == 2 {
		goto eo
	}
	fU = dm
	fV = dm
ep:
	mW = m.G1
	if mW == 2 {
		goto eq
	}
	fW = dm
er:
	m3 = m.G1
	if m3 == 0 {
		goto es
	}
	cg = fU
	ch = fV
et:
	m6 = m.G1
	if m6 == 0 {
		goto eu
	}
	ci = cg
ev:
	m8 = m.G1
	fZ = 0
	if base.B2i32(m8 == fZ)|base.B2i32(fW == fZ) != 0 {
		goto ew
	}
	f0 = ci
ex:
	dn = f0
H:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	nl = m.G1
	if nl == 1 {
		e = cf
		f = ce
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 14
		goto a
	}
	am = f2
	goto bp
eo:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 8
	mT = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(fT)))
	mV = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = mU
	fV = mV
	goto ep
ez:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = 0
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = ci
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = ch
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 8
	f2 = 0
	goto I
eq:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	fW = m2
	goto er
es:
	m4 = m.G0
	fX = m4 - 16
	m.G0 = fX
	m5 = *(*int32)(unsafe.Add(a, _consts[83]))
	cg = m5
	ch = fX
	goto et
eu:
	if cg == 0 {
		goto eA
	}
	m7 = *(*int32)(unsafe.Add(a, _consts[84]))
	if m7 == 0 {
		dn = cg
		goto H
	}
	m.StepsLeft = b - 1
	fY = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fY
	ci = fY
	goto ev
eA:
	dn = 20100960
	goto H
ew:
	m.StepsLeft = b - 1
	m9 = Fn11085(m, ci)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		goto ez
	}
	f0 = m9
	goto ex
ey:
	m.G0 = ch + 16
	f2 = dn
	goto I
bq:
	nn = base.B2i32(am == 0)
	if am == 0 {
		dp = nn
		goto i
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if f3 != 0 {
		dp = f3
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if do != 0 {
		dp = do
		goto i
	}
	dr = do
	cj = p + 16
	goto p
i:
	dq = dp
	goto br
bs:
	m.StepsLeft = b - 1
	np = Fn10564(m, p, am)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		e = am
		f = dq
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 15
		goto a
	}
	f4 = np
	goto bt
bu:
	f5 = cj + 20
	ns = *(*int32)(unsafe.Add(a, uint32(f5)))
	ds = f5
	aY = ns
	goto bv
bw:
	f6 = 1
	f7 = 16
	m.StepsLeft = b - 1
	nu = Fn5554(m, f6, f7)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == f6 {
		e = ds
		f = aY
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = f7
		goto a
	}
	w = nu
	goto bx
by:
	nx = m.G1
	if nx == 2 {
		goto eB
	}
	du = aY
	aZ = E
	dv = w
eC:
	nF = m.G1
	if nF == 2 {
		goto eD
	}
	f8 = 0
eE:
	nM = m.G1
	if nM == 0 {
		goto eF
	}
	dw = aZ
eG:
	nN = m.G1
	ga = 0
	if base.B2i32(nN == ga)|base.B2i32(f8 == ga) != 0 {
		goto eH
	}
eI:
	nP = m.G1
	if nP == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	nZ = m.G1
	if nZ == 1 {
		e = w
		f = aY
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 17
		goto a
	}
	gc = gb
	goto bz
eB:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 12
	nB = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(dt)))
	nD = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = nC
	aZ = nD
	dv = nE
	goto eC
eK:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = 0
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = du
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = dv
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 12
	gb = 0
	goto J
eD:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 4
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	f8 = nL
	goto eE
eF:
	if 174 < uint32(aZ) {
		goto eL
	}
	f9 = aZ
eM:
	dw = f9
	goto eG
eL:
	f9 = int32(uint32(aZ) >> 4)
	goto eM
eH:
	m.StepsLeft = b - 1
	Fn9928(m, du, dw, dv)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		goto eK
	}
	goto eI
eJ:
	gb = 1
	goto J
bA:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	ck = base.B2i32(C == 0)
	goto bB
bC:
	if ck != 0 {
		dA = ck
		goto q
	}
	dy = C & 3
	if dy != 0 {
		dA = dy
		goto q
	}
	dz = dy
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5546(m, p, C)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		e = w
		f = dz
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 18
		goto a
	}
	goto bF
bG:
	ar = dA
	goto bH
bI:
	aF = 0
	n6 = m.G1
	if n6 == 2 {
		goto eN
	}
	aG = ar
	gd = aF
	ge = aF
	gf = aF
eO:
	of = m.G1
	if of == 2 {
		goto eP
	}
	gg = aF
eQ:
	om = m.G1
	if om == 0 {
		goto eR
	}
	gk = aF
	cn = gd
	dC = ge
	dD = gf
	gl = aF
eS:
	oq = m.G1
	if oq == 0 {
		goto eT
	}
	a0 = cn
	cp = dD
eU:
	ot = m.G1
	if a0 != 0 {
		goto eV
	}
	gn = 1
eW:
	if gn != 0 {
		goto eX
	}
	gq = a0
eY:
	oy = m.G1
	if oy == 0 {
		goto eZ
	}
	gr = gq
e0:
	dF = gr
K:
	oB = m.G1
	if oB == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	oL = m.G1
	if oL == 1 {
		e = w
		f = ar
		g = H
		h = C
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 19
		goto a
	}
	Z = gs
	goto bJ
eN:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 16
	oa = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(oa)))
	ob = *(*int32)(unsafe.Add(a, uint32(cl)))
	oc = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	od = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aG = ob
	gd = od
	ge = oe
	gf = oc
	goto eO
e2:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = dC
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 16
	gs = 0
	goto L
eP:
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi - 4
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	gg = ol
	goto eQ
eR:
	on = m.G0
	dB = on - 16
	m.G0 = dB
	cm = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = cm
	oo = *(*int32)(unsafe.Add(a, uint32(cm)))
	op = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	gh = 2
	gi = oo + op<<(uint(gh)%32)
	gj = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	gk = gi
	cn = gh
	dC = dB
	dD = gj
	gl = base.B2i32(uint32(gi) <= uint32(gj))
	goto eS
eT:
	if gl == 0 {
		goto e3
	}
e4:
	if aG == 0 {
		dF = cn
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	dF = cn
	goto K
e5:
	a0 = base.B2i32(aG == 0)
	cp = co
	goto eU
e3:
	co = dD
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(co+16)))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	if os&128 == 0 {
		goto e5
	}
	gm = co + 28
	if uint32(gm) < uint32(gk) {
		co = gm
		goto e6
	}
	goto e4
eV:
	gn = ot
	goto eW
eX:
	ou = m.G1
	gp = 0
	if base.B2i32(ou == gp)|base.B2i32(gg == gp) != 0 {
		goto e7
	}
	dE = a0
e8:
	ox = m.G1
	if ox == 0 {
		goto e9
	}
fa:
	gq = dE
	goto eY
e7:
	m.StepsLeft = b - 1
	ov = Fn11314(m, cp)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		goto e2
	}
	dE = ov
	goto e8
e9:
	*(*int32)(unsafe.Add(a, uint32(aG))) = dE
	goto fa
eZ:
	oz = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	oA = Fn7048(m, oz)
	a = m.M
	b = m.StepsLeft
	gr = oA
	goto e0
e1:
	m.G0 = dC + 16
	gs = dF
	goto L
bK:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Z
	if Z == 0 {
		aa = w
		ab = ar
		ac = H
		ad = Z
		ae = I
		af = D
		P = E
		ag = J
		ah = K
		goto b
	}
	if Z&3 != 0 {
		aa = w
		ab = ar
		ac = H
		ad = Z
		ae = I
		af = D
		P = E
		ag = J
		ah = K
		goto b
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5546(m, p, Z)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		e = w
		f = ar
		g = H
		h = Z
		i = I
		j = D
		k = E
		l = J
		n = K
		o = 20
		goto a
	}
	goto bN
bO:
	cr = 0
	oQ = m.G1
	if oQ == 2 {
		goto fb
	}
	aH = P
	gt = p
	gu = cr
	gv = cr
	dG = cr
fc:
	o0 = m.G1
	if o0 == 2 {
		goto fd
	}
	dH = cr
fe:
	o7 = m.G1
	if o7 == 0 {
		goto ff
	}
	cs = gt
	a2 = gu
	as = gv
fg:
	pb = m.G1
	if pb == 0 {
		goto fh
	}
	ct = cs
fi:
	pc = m.G1
	gx = 0
	if base.B2i32(pc == gx)|base.B2i32(dH == gx) != 0 {
		goto fj
	}
fk:
	gy = ct
fl:
	pe = m.G1
	if pe == 0 {
		goto fm
	}
	dI = gy
	cu = dG
fn:
	ph = m.G1
	if ph == 0 {
		goto fo
	}
	a3 = dI
fp:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(dH == 1) != 0 {
		goto fq
	}
fr:
	pn = m.G1
	if pn == 0 {
		goto fs
	}
e:
	pr = m.G1
	if pr == 0 {
		goto ft
	}
M:
	pC = m.G1
	if pC == 1 {
		e = aa
		f = ab
		g = ac
		h = ad
		i = ae
		j = af
		k = P
		l = ag
		n = ah
		o = 21
		goto a
	}
	goto r
fb:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 20
	oU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(oU)))
	oV = *(*int32)(unsafe.Add(a, uint32(a1)))
	oW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aH = oV
	gt = oW
	gu = oZ
	gv = oX
	dG = oY
	goto fc
N:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = gE
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = aH
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = gD
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = a2
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 20
	goto M
fd:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	dH = o6
	goto fe
ff:
	o8 = m.G0
	gw = o8 - 16
	m.G0 = gw
	o9 = *(*int32)(unsafe.Add(a, _consts[73]))
	pa = *(*int32)(unsafe.Add(a, _consts[43]))
	cs = pa
	a2 = o9
	as = gw
	goto fg
fh:
	if cs != 0 {
		gy = cs
		goto fl
	}
	ct = as + 8
	goto fi
fj:
	m.StepsLeft = b - 1
	Fn11374(m, ct)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		gC = ct
		gD = dG
		gE = 0
		goto N
	}
	goto fk
fm:
	gz = a2 + 740
	pf = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = pf + 1
	gA = a2 + 720
	m.StepsLeft = b - 1
	pg = Fn9926(m, gA, aH, as+12)
	a = m.M
	b = m.StepsLeft
	dI = base.B2i32(pg == 0)
	cu = gA
	goto fn
fo:
	if dI != 0 {
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if dJ&1 == 0 {
		a3 = dJ
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dJ&-2))) = 0
	pi = 20119888
	pR = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, _consts[86])) = pR + 1
	m.StepsLeft = b - 1
	pj = Fn9929(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	goto e
fq:
	m.StepsLeft = b - 1
	pl = Fn9378(m, a3, 4943, 0)
	a = m.M
	b = m.StepsLeft
	gB = 1
	pm = m.G1
	if pm == gB {
		gC = a3
		gD = cu
		gE = gB
		goto N
	}
	goto fr
fs:
	po = 20119888
	pS = *(*int64)(unsafe.Add(a, _consts[86]))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(a3+12))))
	*(*int64)(unsafe.Add(a, _consts[86])) = pS + pT
	pp = *(*int32)(unsafe.Add(a, uint32(a2+736)))
	if pp == aH {
		goto e
	}
	m.StepsLeft = b - 1
	pq = Fn9929(m, cu, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9367(m, a3)
	a = m.M
	b = m.StepsLeft
	goto e
ft:
	ps = *(*int32)(unsafe.Add(a, _consts[43]))
	if ps == 0 {
		goto fu
	}
fv:
	m.G0 = as + 16
	goto M
fu:
	m.StepsLeft = b - 1
	Fn11378(m, as+8)
	a = m.M
	b = m.StepsLeft
	goto fv
bP:
	m.G0 = S + 16
	goto bQ
}
func Fn10874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ei, ej, ek, el, em, i, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, d, e, X, cj, ck, cl, cm, cn, co, cp, cq, cr, ez int32
	var eA, eB, eC, eD, eE, eF, h, eG, eH, br, aF, aG, cs, L, bs, bt int32
	var ct, eI, bu, cu, cv, bv, eJ, Y, aH, bw, bx, cw, eK, eL, by, eM int32
	var cx, ai, aj, eN, eO, bz, aI, cy, eP, cz, Z, aa, bA, aJ, c, ab int32
	var B, ac, bB, N, ak, eQ, eR, cA, eS, aK, x, f, eT, bC, cB, bD int32
	var eU, cC, bE, eV, eW, eX, eY, eZ, cD, e0, e1, cE, cF, e2, e3, e4 int32
	var e5, e6, e7, e8, cG, e9, fa, cH, fb, aL, aM, fc, fd, cI, aN, fe int32
	var cJ, ff, fg, cK, bF, fh, fi, fj, fk, fl, fm, fn, cL, fo, fp, fq int32
	var cM, fr, C, fs, ft, cN, cO, fu, aO, ad, fv, aP, fw, fx, aQ, al int32
	var am, fy, fz, cP, fA, aR, fB, cQ, fC, cR, cS, aS, ae, aT, aU, cT int32
	var fD, cU, bG, aV, an, O, aW, fE, cV, fF, aX, j, fG, bH, cW, bI int32
	var fH, bJ, fI, fJ, fK, fL, fM, cX, fN, fO, cY, cZ, fP, fQ, fR, fS int32
	var fT, fU, fV, c0, fW, fX, c1, fY, aY, aZ, fZ, f0, c2, a0, f1, c3 int32
	var f2, f3, c4, bK, f4, f5, f6, f7, f8, f9, ga, c5, gb, gc, gd, c6 int32
	var ge, D, gf, gg, c7, c8, gh, a1, af, gi, a2, gj, gk, a3, ao, ap int32
	var gl, gm, gn, a4, gp, c9, gq, da, db, a5, ag, a6, a7, gr, dc, dd int32
	var de, df, bL, bM, y, z, P, gs, gt, gu, dg, aq, I, ar, gv, dh int32
	var gw, gx, gy, A, gz, gA, Q, gB, gC, a8, R, S, T, gD, gE, gF int32
	var bN, gG, di, J, dj, E, gH, dk, a9, F, gI, dl, dm, dn, bO, gJ int32
	var do, gK, gL, gM, gN, gO, dp, gP, gQ, ba, dq, gR, gS, gT, gU, gV int32
	var gW, gX, bP, gY, gZ, as, g0, dr, g1, ds, g2, g3, bQ, g4, bR, g5 int32
	var g6, dt, g7, du, g8, dv, dw, g9, ha, hb, hc, hd, he, dx, hf, hg int32
	var hh, dy, hi, dz, bb, g, hj, hk, dA, dB, dC, bS, hl, hm, hn, bc int32
	var ho, dD, dE, at, K, au, G, hp, bT, av, aw, hq, hr, hs, bd, be int32
	var bf, ht, bU, hu, hv, hw, hx, hy, U, hz, hA, hB, hC, hD, hE, hF int32
	var ax, ay, ah, H, bV, dF, bW, hG, hH, hI, hJ, hK, hL, hM, az, hN int32
	var hO, hP, bg, hQ, dG, hR, hS, V, hT, hU, aA, hV, hW, dH, hX, bh int32
	var hY, hZ, dI, dJ, h0, h1, h2, bX, h3, bY, h4, h5, h6, h7, h8, dK int32
	var dL, h9, bi, bj, bk, bl, bm, ia, ib, ic, id, ie, ig, W, ih, ii int32
	var ij, dM, ik, dN, il, im, in, dO, dP, aB, aC, bn, aD, bZ, io, dQ int32
	var b0, dR, aE, bo, b1, b2, ip, iq, ir, dS, dT, dU, dV, b3, dW, dX int32
	var dY, is, b4, b5, b6, b7, b8, b9, ca, cb, cc, it, dZ, iu, iv, iw int32
	var ix, iy, d0, iz, iA, cd, bp, iB, iC, iD, iE, iF, iG, iH, d1, iI int32
	var iJ, d2, iK, d3, iL, iM, iN, iO, iP, iQ, iR, iS, d4, iT, iU, iV int32
	var iW, iX, d5, d6, d7, d8, ce, d9, ea, cf, eb, iY, cg, iZ, i0, i1 int32
	var i2, i3, ec, i4, i5, ed, ee, i6, i7, i8, i9, ja, jb, jc, ef, jd int32
	var je, bq, jf, jg, ch, ci, jh, eg, ji, jj, jk, jl, jm, jn, jo, jp int32
	var eh, jq, jr, js, jt, ju, k, l, n, o, p, q, r, s, t, u int32
	var jv, jw, jx, jy, jz, jA, v, jB, jC, jD int32
	w = 0
	ei = m.G1
	if ei == 2 {
		goto v
	}
	d = l0
	e = l1
	X = l2
	cj = w
	ck = w
	cl = w
	cm = w
	cn = w
	co = w
	cp = w
	cq = w
	cr = w
w:
	ez = m.G1
	if ez == 2 {
		goto x
	}
	h = w
y:
	eG = m.G1
	if eG == 0 {
		goto z
	}
	bA = cj
	aJ = ck
	c = cl
	ab = cm
	B = cn
	ac = co
	bB = cp
	N = cq
	ak = cr
A:
	eQ = m.G1
	if eQ == 0 {
		goto B
	}
	aK = bA
	x = aJ
	f = bB
C:
	eT = m.G1
	if eT == 0 {
		goto D
	}
	bD = aK
E:
	eU = m.G1
	cC = 0
	if base.B2i32(eU == cC)|base.B2i32(h == cC) != 0 {
		goto F
	}
	C = ac
G:
	fs = m.G1
	if fs == 0 {
		goto H
	}
	aO = bD
	ad = ab
I:
	fv = m.G1
	if fv == 0 {
		goto J
	}
	aQ = aO
	al = C
	am = N
K:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	aR = aQ
M:
	fB = m.G1
	if fB == 0 {
		goto N
	}
	cR = aR
	cS = ad
O:
	aS = cR
	ae = cS
	aT = al
	aU = am
g:
	if ae != 0 {
		goto P
	}
	cT = x + 16
Q:
	fD = m.G1
	if fD != 0 {
		goto R
	}
	cU = cT
S:
	bG = aS
	aV = ae
	an = aT
	O = aU
	aW = cU
j:
	fE = m.G1
	if fE == 0 {
		goto T
	}
	aX = bG
	j = aW
U:
	fG = m.G1
	if fG == 0 {
		goto V
	}
	bI = aX
W:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	D = an
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	a1 = bI
	af = aV
aa:
	gi = m.G1
	if gi == 0 {
		goto ab
	}
	a3 = a1
	ao = D
	ap = O
ac:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
	a4 = a3
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	da = a4
	db = af
ag:
	a5 = da
	ag = db
	a6 = ao
	a7 = ap
h:
	gr = m.G1
	if gr != 0 {
		goto ah
	}
	dc = j + 16
	if ag != 0 {
		goto ai
	}
	dd = dc
aj:
	de = dc
	df = dd
ak:
	bL = a5
	bM = de
	y = a6
	z = a7
	P = df
k:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aq = bL
	I = bM
	ar = B
am:
	gv = m.G1
	if aq != 0 {
		goto an
	}
	dh = 1
ao:
	if dh == 0 {
		R = aq
		S = P
		T = ar
		goto c
	}
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
	A = ar
aq:
	gz = m.G1
	if gz == 0 {
		goto ar
	}
	R = aq
	S = P
	T = A
c:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	bN = I
at:
	gG = m.G1
	if gG == 0 {
		dT = d
		dU = e
		dV = R
		b3 = bN
		dW = S
		dX = T
		dY = y
		goto au
	}
	di = R
	J = bN
	dj = S
	E = T
av:
	gH = m.G1
	if gH == 0 {
		goto aw
	}
	a9 = di
	F = dj
ax:
	gI = m.G1
	if gI == 0 {
		goto ay
	}
	bO = a9
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 6) != 0 {
		goto aA
	}
	dz = F
aB:
	bb = bO
	g = dz
i:
	hj = m.G1
	if hj == 0 {
		goto aC
	}
	bS = bb
aD:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 7) != 0 {
		goto aE
	}
	bc = bS
aF:
	ho = m.G1
	if ho == 0 {
		goto aG
	}
	dE = bc
aH:
	at = dE
	K = J
	au = g
	G = E
d:
	hp = m.G1
	if hp == 0 {
		goto aI
	}
	av = at
	aw = au
aJ:
	hq = m.G1
	if hq == 0 {
		goto aK
	}
	bd = d
	be = av
	bf = G
aL:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 8) != 0 {
		goto aM
	}
	dN = e
aN:
	il = m.G1
	if il == 0 {
		goto aO
	}
	dO = bd
	dP = aw
aP:
	aB = dO
	aC = dN
	bn = be
	aD = dP
	bZ = bf
l:
	io = m.G1
	if io == 0 {
		goto aQ
	}
	bo = aB
	b1 = bZ
	b2 = y
aR:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(h == 9) != 0 {
		goto aS
	}
	dS = K
aT:
	dT = bo
	dU = aC
	dV = bn
	b3 = dS
	dW = aD
	dX = b1
	dY = b2
au:
	is = m.G1
	if is == 0 {
		goto aU
	}
	b4 = dT
	b5 = dU
	b6 = dV
	b7 = b3
	b8 = dW
	b9 = dX
	ca = dY
	cb = f
	cc = z
aV:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(h == 10) != 0 {
		goto aW
	}
aX:
	iX = m.G1
	if iX == 0 {
		goto aY
	}
	d5 = b4
	d6 = b5
	d7 = b6
	d8 = b7
	ce = b8
	d9 = b9
	ea = ca
	cf = cb
	eb = cc
aZ:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(h == 11) != 0 {
		goto a0
	}
a1:
	ju = m.G1
	if ju == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 48
	em = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	eo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	er = *(*int32)(unsafe.Add(a, uint32(i)+20))
	es = *(*int32)(unsafe.Add(a, uint32(i)+24))
	et = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ex = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = en
	e = ey
	X = eo
	cj = ep
	ck = eq
	cl = er
	cm = es
	cn = et
	co = eu
	cp = ev
	cq = ew
	cr = ex
	goto w
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = u
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = ak
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 48
	m.StepsLeft = b
	return 0
x:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	h = eF
	goto y
z:
	eH = m.G0
	br = eH - 112
	m.G0 = br
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = aG
	cs = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	L = *(*int32)(unsafe.Add(a, uint32(cs+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = bs & 2147418113
	if bt == 858980353 {
		Y = aF
		goto e
	}
	if bt == 1145307137 {
		Y = aF
		goto e
	}
	if bs&2 == 0 {
		goto a3
	}
	cv = L
	bv = bt
a4:
	if bv == 858980353 {
		Y = aF
		goto e
	}
	if bv == 1145307137 {
		Y = aF
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(cv-4)))
	Y = eJ
e:
	*(*int32)(unsafe.Add(a, uint32(aG+80))) = Y
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aH | 2048
	if aH&2 == 0 {
		goto a5
	}
	cx = L
a6:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(cx-8)))
	eN = base.B2i32(aj == ai)
	if aj == ai {
		Z = eN
		aa = ai
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	bz = int32(uint32(eO)>>12)&31 - 2
	switch bz {
	case 0:
		goto a7
	default:
		Z = bz
		aa = ai
	case 4:
		goto a8
	}
b:
	bA = Z
	aJ = base.B2i32(aH&128 == 0)
	c = br
	ab = Y
	B = aa
	ac = cs
	bB = aH
	N = bs
	ak = aG
	goto A
a3:
	ct = L
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	bu = eI & -4
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cu&2 == 0 {
		ct = bu
		goto a9
	}
	cv = bu
	bv = cu & 2147418113
	goto a4
a5:
	bw = L
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw-8)))
	if bx != 0 {
		goto bb
	}
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(bw-4)))
	by = eL & -4
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if eM&2 == 0 {
		bw = by
		goto ba
	}
	cx = by
	goto a6
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(bx)))
	eK = base.B2i32(cw&126976 == 24576)
	if cw&126976 == 24576 {
		Z = eK
		aa = bx
		goto b
	}
	goto bc
a7:
	aI = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	cy = base.B2i32(aI == 0)
	if aI == 0 {
		Z = cy
		aa = ai
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eP&126976 == 24576 {
		goto bd
	}
	cz = 0
be:
	Z = cy
	aa = cz
	goto b
a8:
	Z = bz
	aa = aj
	goto b
bd:
	cz = aI
	goto be
B:
	if aJ != 0 {
		b4 = d
		b5 = e
		b6 = bA
		b7 = aJ
		b8 = ab
		b9 = B
		ca = ac
		cb = bB
		cc = N
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	aK = base.B2i32(eS&1 == 0)
	x = cA
	f = eR
	goto C
D:
	if aK == 0 {
		goto bf
	}
	cB = aK
bg:
	bG = cB
	aV = ab
	an = ac
	O = N
	aW = x + 16
	goto j
bh:
	bD = bC
	goto E
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(x+96)))
	if bC != 0 {
		goto bh
	}
	cB = bC
	goto bg
F:
	bE = 0
	eV = m.G1
	if eV == 2 {
		goto bi
	}
	cE = bE
	cF = bE
bj:
	e2 = m.G1
	if e2 == 2 {
		goto bk
	}
	cG = bE
bl:
	e9 = m.G1
	if e9 == 0 {
		goto bm
	}
	aL = cE
	aM = cF
bn:
	fc = m.G1
	if fc == 0 {
		goto bo
	}
	aN = aL
bp:
	fe = m.G1
	cJ = 0
	if base.B2i32(fe == cJ)|base.B2i32(cG == cJ) != 0 {
		goto bq
	}
	cK = aN
br:
	bF = cK
m:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fr = m.G1
	if fr == 1 {
		k = d
		l = e
		n = bD
		o = x
		p = ab
		q = B
		r = ac
		s = f
		t = N
		u = 0
		goto a
	}
	C = cM
	goto G
bi:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 8
	eZ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	e1 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	cE = e0
	cF = e1
	goto bj
bt:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = aM
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	cM = 0
	goto n
bk:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	cG = e8
	goto bl
bm:
	fa = m.G0
	cH = fa - 16
	m.G0 = cH
	fb = *(*int32)(unsafe.Add(a, _consts[83]))
	aL = fb
	aM = cH
	goto bn
bo:
	if aL == 0 {
		goto bu
	}
	fd = *(*int32)(unsafe.Add(a, _consts[84]))
	if fd == 0 {
		bF = aL
		goto m
	}
	m.StepsLeft = b - 1
	cI = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cI
	aN = cI
	goto bp
bu:
	bF = 20100960
	goto m
bq:
	m.StepsLeft = b - 1
	ff = Fn11085(m, aN)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bt
	}
	cK = ff
	goto br
bs:
	m.G0 = aM + 16
	cM = bF
	goto n
H:
	if C == 0 {
		goto o
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C+72))))
	if ft != 0 {
		goto o
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(C+73))))
	if cN == 0 {
		bG = cN
		aV = ab
		an = C
		O = N
		aW = x + 16
		goto j
	}
o:
	cO = 0
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	aO = base.B2i32(fu&1 == cO)
	ad = cO
	goto I
J:
	if aO != 0 {
		aS = aO
		ae = ad
		aT = C
		aU = N
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x+96)))
	fw = base.B2i32(aP == 0)
	if aP == 0 {
		aS = fw
		ae = ad
		aT = C
		aU = aP
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = c + 40
	al = fx
	am = aP
	goto K
L:
	m.StepsLeft = b - 1
	fz = Fn9322(m, am, al, aQ)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fA = m.G1
	if fA == cP {
		k = d
		l = e
		n = aQ
		o = x
		p = ad
		q = B
		r = al
		s = f
		t = am
		u = cP
		goto a
	}
	aR = fz
	goto M
N:
	cQ = base.B2i32(aR == 0)
	if aR == 0 {
		aS = cQ
		ae = ad
		aT = al
		aU = am
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cR = cQ
	cS = fC
	goto O
P:
	cT = ae
	goto Q
R:
	cU = x
	goto S
T:
	cV = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+2)))
	aX = base.B2i32(fF&1 == 0)
	j = cV
	goto U
V:
	if aX == 0 {
		goto bv
	}
	cW = aX
bw:
	bL = cW
	bM = j
	y = an
	z = O
	P = j + 16
	goto k
bx:
	bI = bH
	goto W
bv:
	bH = *(*int32)(unsafe.Add(a, uint32(j+96)))
	if bH != 0 {
		goto bx
	}
	cW = bH
	goto bw
X:
	bJ = 0
	fI = m.G1
	if fI == 2 {
		goto by
	}
	cY = bJ
	cZ = bJ
bz:
	fP = m.G1
	if fP == 2 {
		goto bA
	}
	c0 = bJ
bB:
	fW = m.G1
	if fW == 0 {
		goto bC
	}
	aY = cY
	aZ = cZ
bD:
	fZ = m.G1
	if fZ == 0 {
		goto bE
	}
	a0 = aY
bF:
	f1 = m.G1
	c3 = 0
	if base.B2i32(f1 == c3)|base.B2i32(c0 == c3) != 0 {
		goto bG
	}
	c4 = a0
bH:
	bK = c4
p:
	f4 = m.G1
	if f4 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ge = m.G1
	if ge == 1 {
		k = d
		l = e
		n = bI
		o = j
		p = aV
		q = B
		r = an
		s = f
		t = O
		u = 2
		goto a
	}
	D = c6
	goto Y
by:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 8
	fM = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(cX)))
	fO = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = fN
	cZ = fO
	goto bz
bJ:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a0
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aZ
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	c6 = 0
	goto q
bA:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	c0 = fV
	goto bB
bC:
	fX = m.G0
	c1 = fX - 16
	m.G0 = c1
	fY = *(*int32)(unsafe.Add(a, _consts[83]))
	aY = fY
	aZ = c1
	goto bD
bE:
	if aY == 0 {
		goto bK
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[84]))
	if f0 == 0 {
		bK = aY
		goto p
	}
	m.StepsLeft = b - 1
	c2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = c2
	a0 = c2
	goto bF
bK:
	bK = 20100960
	goto p
bG:
	m.StepsLeft = b - 1
	f2 = Fn11085(m, a0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto bJ
	}
	c4 = f2
	goto bH
bI:
	m.G0 = aZ + 16
	c6 = bK
	goto q
Z:
	if D == 0 {
		goto r
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(D+72))))
	if gg != 0 {
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+73))))
	if c7 == 0 {
		bL = c7
		bM = j
		y = D
		z = O
		P = j + 16
		goto k
	}
r:
	c8 = 0
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	a1 = base.B2i32(gh&1 == c8)
	af = c8
	goto aa
ab:
	if a1 != 0 {
		a5 = a1
		ag = af
		a6 = D
		a7 = O
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+96)))
	gj = base.B2i32(a2 == 0)
	if a2 == 0 {
		a5 = gj
		ag = af
		a6 = D
		a7 = a2
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(D)))
	a3 = c + 40
	ao = gk
	ap = a2
	goto ac
ad:
	m.StepsLeft = b - 1
	gm = Fn9322(m, ap, ao, a3)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		k = d
		l = e
		n = a3
		o = j
		p = af
		q = B
		r = ao
		s = f
		t = ap
		u = 3
		goto a
	}
	a4 = gm
	goto ae
af:
	c9 = base.B2i32(a4 == 0)
	if a4 == 0 {
		a5 = c9
		ag = af
		a6 = ao
		a7 = ap
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	da = c9
	db = gq
	goto ag
ah:
	de = j
	df = ag
	goto ak
ai:
	dd = ag
	goto aj
al:
	gt = *(*int32)(unsafe.Add(a, uint32(B+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+32)))
	dg = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aq = base.B2i32(dg == 0)
	I = gu
	ar = dg
	goto am
an:
	dh = gv
	goto ao
ap:
	m.StepsLeft = b - 1
	gx = Fn10763(m, ar, I, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		k = d
		l = e
		n = aq
		o = I
		p = P
		q = ar
		r = y
		s = f
		t = z
		u = 4
		goto a
	}
	A = gx
	goto aq
ar:
	gA = base.B2i32(A == 0)
	if A == 0 {
		R = gA
		S = P
		T = A
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A+8)))
	gB = base.B2i32(Q == 0)
	if Q == 0 {
		R = gB
		S = Q
		T = A
		goto c
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a8 = gC&15 - 7
	switch a8 {
	case 0:
		R = a8
		S = Q
		T = A
		goto c
	default:
		di = a8
		J = I
		dj = Q
		E = A
		goto av
	case 4:
		at = a8
		K = I
		au = Q
		G = A
		goto d
	}
as:
	m.StepsLeft = b - 1
	gE = Fn10875(m, ak, f, I, d, e, 16, X)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		k = d
		l = e
		n = R
		o = I
		p = S
		q = T
		r = y
		s = f
		t = z
		u = 5
		goto a
	}
	bN = gE
	goto at
aw:
	dk = *(*int32)(unsafe.Add(a, uint32(E+16)))
	a9 = base.B2i32(dk == 0)
	F = dk
	goto ax
ay:
	if a9 != 0 {
		bb = a9
		g = F
		goto i
	}
	dl = F & 3
	if dl != 0 {
		bb = dl
		g = F
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	dn = base.B2i32(dm&8223 != 8195)
	if dm&8223 != 8195 {
		bb = dn
		g = F
		goto i
	}
	bO = dn
	goto az
aA:
	do = 0
	gK = m.G1
	if gK == 2 {
		goto bL
	}
	ba = F
	dq = do
bM:
	gR = m.G1
	if gR == 2 {
		goto bN
	}
	bP = do
bO:
	gY = m.G1
	if gY == 0 {
		goto bP
	}
	as = dq
bQ:
	g0 = m.G1
	if as != 0 {
		goto bR
	}
	dr = 1
bS:
	if dr != 0 {
		goto bT
	}
	bR = as
bU:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(bP == 1) != 0 {
		goto bV
	}
	du = ba
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hi = m.G1
	if hi == 1 {
		k = d
		l = e
		n = bO
		o = J
		p = F
		q = E
		r = y
		s = f
		t = z
		u = 6
		goto a
	}
	dz = dy
	goto aB
bL:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	ba = gP
	dq = gQ
	goto bM
t:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = dw
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ba
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	dy = 0
	goto s
bN:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bP = gX
	goto bO
bP:
	gZ = *(*int32)(unsafe.Add(a, _consts[87]))
	as = gZ
	goto bQ
bR:
	dr = g0
	goto bS
bT:
	g1 = m.G1
	ds = 0
	if base.B2i32(g1 == ds)|base.B2i32(bP == ds) != 0 {
		goto bY
	}
	bQ = as
bZ:
	g4 = m.G1
	if g4 == 0 {
		goto b0
	}
b1:
	bR = bQ
	goto bU
bY:
	m.StepsLeft = b - 1
	g2 = Fn9884(m, 16913610, 17)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		dv = as
		dw = 0
		goto t
	}
	bQ = g2
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[87])) = bQ
	goto b1
bV:
	m.StepsLeft = b - 1
	g6 = Fn10584(m, ba, bR)
	a = m.M
	b = m.StepsLeft
	dt = 1
	g7 = m.G1
	if g7 == dt {
		dv = bR
		dw = dt
		goto t
	}
	du = g6
	goto bW
bX:
	dy = du
	goto s
aC:
	hk = base.B2i32(g == 0)
	if g == 0 {
		at = hk
		K = J
		au = g
		G = E
		goto d
	}
	dA = g & 3
	if dA != 0 {
		at = dA
		K = J
		au = g
		G = E
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = base.B2i32(dB&31 != 2)
	if dB&31 != 2 {
		at = dC
		K = J
		au = g
		G = E
		goto d
	}
	bS = dC
	goto aD
aE:
	m.StepsLeft = b - 1
	hm = Fn7537(m, f, g)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		k = d
		l = e
		n = bS
		o = J
		p = g
		q = E
		r = y
		s = f
		t = z
		u = 7
		goto a
	}
	bc = hm
	goto aF
aG:
	dD = base.B2i32(bc == 0)
	if bc == 0 {
		d5 = d
		d6 = e
		d7 = dD
		d8 = J
		ce = g
		d9 = E
		ea = y
		cf = f
		eb = z
		goto aZ
	}
	dE = dD
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 4926
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 42962300954
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = G
	if X != 0 {
		goto b2
	}
	bT = 256
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bT
	av = base.B2i32(d < 129)
	aw = bT
	goto aJ
b2:
	bT = 320
	goto b3
aK:
	if av != 0 {
		aB = d
		aC = e
		bn = av
		aD = aw
		bZ = G
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(G+8)))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if hs&15 != 0 {
		aB = d
		aC = e
		bn = av
		aD = aw
		bZ = G
		goto l
	}
	bd = c + 108
	be = c + 68
	bf = c + 76
	goto aL
aM:
	bU = 0
	hu = m.G1
	if hu == 2 {
		goto b4
	}
	ax = be
	ay = e
	ah = bf
	H = bd
	bV = X
	dF = bU
	bW = bU
b5:
	hG = m.G1
	if hG == 2 {
		goto b6
	}
	az = bU
b7:
	hN = m.G1
	if hN == 0 {
		goto b8
	}
	bg = dF
b9:
	hQ = m.G1
	dG = 0
	if base.B2i32(hQ == dG)|base.B2i32(az == dG) != 0 {
		goto ca
	}
	V = bg
cb:
	hT = m.G1
	if hT == 0 {
		goto cc
	}
	aA = bW
cd:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(az == 1) != 0 {
		goto ce
	}
	bh = ay
cf:
	hY = m.G1
	hZ = m.G1
	if hZ != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	dI = base.B2i32(bV == 0)
ch:
	if dI != 0 {
		goto ci
	}
	dJ = 1
cj:
	if dJ != 0 {
		goto ck
	}
	bY = H
cl:
	h4 = m.G1
	if h4 == 0 {
		goto cm
	}
cn:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(az == 3) != 0 {
		goto co
	}
	dK = bY
cp:
	dL = dK
cq:
	h9 = m.G1
	if h9 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ik = m.G1
	if ik == 1 {
		k = bd
		l = e
		n = be
		o = K
		p = aw
		q = bf
		r = y
		s = f
		t = z
		u = 8
		goto a
	}
	dN = dM
	goto aN
b4:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 28
	hy = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(U)))
	hA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(U)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ax = hz
	ay = hF
	ah = hA
	H = hB
	bV = hC
	dF = hD
	bW = hE
	goto b5
f:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bm
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = bl
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 28
	dM = 0
	goto u
b6:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	az = hM
	goto b7
b8:
	hO = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hO | 1
	hP = *(*int32)(unsafe.Add(a, uint32(H)))
	bg = hP
	goto b9
ca:
	m.StepsLeft = b - 1
	hR = Fn3914(m, bg)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		bi = ay
		bj = H
		bk = bg
		bl = bW
		bm = 0
		goto f
	}
	V = hR
	goto cb
cc:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	aA = hU
	goto cd
ce:
	m.StepsLeft = b - 1
	hW = Fn3929(m, V, ay, aA)
	a = m.M
	b = m.StepsLeft
	dH = 1
	hX = m.G1
	if hX == dH {
		bi = ay
		bj = H
		bk = V
		bl = aA
		bm = dH
		goto f
	}
	bh = hW
	goto cf
cg:
	dI = bh
	goto ch
ci:
	dJ = hY
	goto cj
ck:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(az == 2) != 0 {
		goto cs
	}
	bX = H
ct:
	h3 = m.G1
	if h3 == 0 {
		dL = bX
		goto cq
	}
	bY = bX
	goto cl
cs:
	m.StepsLeft = b - 1
	h1 = Fn3930(m, V)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		bi = bh
		bj = H
		bk = V
		bl = aA
		bm = 2
		goto f
	}
	bX = h1
	goto ct
cm:
	h5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h5 | 64
	goto cn
co:
	m.StepsLeft = b - 1
	h7 = Fn5893(m)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		bi = bh
		bj = bY
		bk = V
		bl = aA
		bm = 3
		goto f
	}
	dK = h7
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = dL
	dM = ax
	goto u
aO:
	im = *(*int32)(unsafe.Add(a, uint32(c)+76))
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dO = in
	dP = im
	goto aP
aQ:
	dQ = 80
	b0 = ak + dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b0))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 303130
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(base.B2i32(X != aE))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+61)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + dQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 32
	bo = c + 40
	b1 = b0
	b2 = dR
	goto aR
aS:
	m.StepsLeft = b - 1
	iq = Fn10877(m, ak, bo, aC)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		k = bo
		l = aC
		n = bn
		o = K
		p = aD
		q = b1
		r = b2
		s = f
		t = z
		u = 9
		goto a
	}
	dS = iq
	goto aT
aU:
	m.G0 = c + 112
	m.StepsLeft = b
	return b3
aW:
	dZ = 0
	iu = m.G1
	if iu == 2 {
		goto cu
	}
	cd = 16903708
	bp = dZ
cv:
	iB = m.G1
	if iB == 2 {
		goto cw
	}
	d1 = dZ
cx:
	iI = m.G1
	if iI == 0 {
		goto cy
	}
cz:
	iK = m.G1
	d3 = 0
	if base.B2i32(iK == d3)|base.B2i32(d1 == d3) != 0 {
		goto cA
	}
cB:
	iM = m.G1
	if iM == 0 {
		goto cC
	}
cD:
	iW = m.G1
	if iW == 1 {
		k = b4
		l = b5
		n = b6
		o = b7
		p = b8
		q = b9
		r = ca
		s = cb
		t = cc
		u = 10
		goto a
	}
	goto aX
cu:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 8
	iy = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(d0)))
	iA = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	cd = iz
	bp = iA
	goto cv
cE:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = cd
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = bp
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 8
	goto cD
cw:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	d1 = iH
	goto cx
cy:
	iJ = m.G0
	d2 = iJ - 16
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = bp
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5007(m, cd, bp)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto cE
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cg = 0
	iZ = m.G1
	if iZ == 2 {
		goto cF
	}
	ed = cg
	ee = cg
cG:
	i6 = m.G1
	if i6 == 2 {
		goto cH
	}
	ef = cg
cI:
	jd = m.G1
	if jd == 0 {
		goto cJ
	}
	ch = ed
	ci = ee
cK:
	jh = m.G1
	eg = 0
	if base.B2i32(jh == eg)|base.B2i32(ef == eg) != 0 {
		goto cL
	}
cM:
	jj = m.G1
	if jj == 0 {
		goto cN
	}
cO:
	jt = m.G1
	if jt == 1 {
		k = d5
		l = d6
		n = d7
		o = d8
		p = ce
		q = d9
		r = ea
		s = cf
		t = eb
		u = 11
		goto a
	}
	goto a1
cF:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 8
	i3 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = i5
	ee = i4
	goto cG
cP:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ci
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ch
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 8
	goto cO
cH:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ef = jc
	goto cI
cJ:
	je = m.G0
	bq = je - 16
	m.G0 = bq
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	jg = Fn7518(m, cf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(bq))) = jg
	ch = jf
	ci = bq
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn4979(m, ch, 16977815, ci)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c9, da, db, dc, dd, k, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, l, an, e, bP, bQ, ao, bR, bS, ap, J, E, F, dq int32
	var dr, ds, dt, du, dv, dw, h, dx, dy, bT, dz, dA, dB, bc, i, d int32
	var j, dC, bU, dD, aq, dE, bV, dF, dG, ar, dH, bW, bX, dI, dJ, dK int32
	var S, K, Z, as, dL, bY, dM, dN, at, dO, bd, bZ, dP, dQ, dR, b0 int32
	var au, aa, b1, be, b2, dS, b3, av, b4, aw, ax, bf, ay, dT, dU, az int32
	var aA, aB, aC, dV, b5, dW, b6, dX, aD, aE, aF, dY, ab, dZ, d0, d1 int32
	var d2, d3, T, d4, d5, d6, d7, d8, d9, aG, bg, bh, bi, bj, b7, ea int32
	var eb, ec, ed, ee, ef, eg, b8, eh, b9, L, ca, ei, ej, bk, cb, cc int32
	var aH, ek, cd, el, em, ce, N, en, eo, ep, eq, er, es, et, eu, U int32
	var ev, ew, ex, cf, ey, bl, ez, c, C, f, cg, ac, ch, ci, bm, eA int32
	var eB, cj, eC, ck, O, aI, B, eD, bn, bo, eE, eF, eG, aJ, ad, ae int32
	var af, ag, eH, eI, eJ, eK, eL, eM, aK, eN, eO, eP, eQ, aL, bp, bq int32
	var br, eR, eS, eT, eU, eV, eW, eX, eY, cl, cm, eZ, e0, cn, e1, e2 int32
	var e3, e4, e5, e6, e7, aM, e8, e9, fa, co, fb, aN, fc, cp, aO, bs int32
	var bt, bu, bv, fd, aP, fe, ff, fg, fh, fi, ah, fj, fk, fl, fm, fn int32
	var aQ, aR, D, cq, cr, fo, fp, fq, fr, fs, ft, fu, bw, fv, cs, fw int32
	var aS, bx, fx, ct, cu, aT, V, cv, fy, fz, cw, by, fA, cx, cy, fB int32
	var fC, cz, ai, fD, cA, fE, fF, cB, fG, cC, cD, fH, cE, cF, fI, fJ int32
	var fK, fL, fM, fN, aj, fO, fP, fQ, cG, fR, cH, g, bz, bA, G, H int32
	var I, fS, fT, fU, fV, bB, cI, fW, bC, bD, bE, fX, fY, cJ, fZ, bF int32
	var f0, f1, f2, aU, aV, bG, f3, f4, cK, bH, P, f5, aW, f6, cL, f7 int32
	var f8, f9, ga, gb, cM, gc, gd, aX, ak, ge, gf, gg, gh, gi, gj, gk int32
	var cN, gl, gm, cO, gn, gp, cP, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, cQ, gA, gB, gC, cR, gD, al, gE, gF, W, gG, gH, gI, am, gJ int32
	var gK, gL, aY, gM, gN, gO, aZ, a0, a1, a2, gP, gQ, a3, a4, a5, a6 int32
	var gR, gS, gT, a7, gU, cS, gV, cT, gW, cU, a8, bI, bJ, gX, a9, gY int32
	var gZ, g0, g1, g2, X, g3, g4, g5, g6, g7, g8, ba, bK, bL, bM, bN int32
	var cV, g9, ha, hb, hc, hd, he, hf, cW, hg, cX, Q, cY, hh, hi, bO int32
	var cZ, c0, bb, hj, c1, hk, hl, c2, R, hm, hn, ho, hp, hq, hr, hs int32
	var ht, Y, hu, hv, hw, c3, hx, c4, c5, hy, n, o, p, q, r, s int32
	var t, u, v, w, x, y, hz, hA, hB, hC, hD, hE, z, hF, hG, hH int32
	var hI, c6, c7, hJ, c8, hK, hL, hM int64
	A = 0
	c9 = m.G1
	if c9 == 2 {
		goto m
	}
	l = l0
	an = l1
	e = l2
	bP = A
	bQ = A
	ao = A
	bR = A
	bS = A
	ap = A
	J = A
	E = A
	F = A
n:
	dq = m.G1
	if dq == 2 {
		goto o
	}
	h = A
p:
	dx = m.G1
	if dx == 0 {
		goto q
	}
	bc = bP
	i = bQ
	d = bR
	j = bS
r:
	dC = m.G1
	if dC == 0 {
		goto s
	}
	aq = bc
t:
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(h == bV) != 0 {
		goto u
	}
	ar = aq
v:
	dH = m.G1
	if ar != 0 {
		goto w
	}
	bW = 1
x:
	if bW == 0 {
		c = l
		C = an
		f = e
		cg = ar
		ac = i
		ch = ao
		ci = ap
		bm = J
		goto y
	}
	bX = ar
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	S = an
	K = bX
	Z = ao
	as = ap
B:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	dN = m.G1
	if dN != 0 {
		goto E
	}
	at = base.B2i32(d == 0)
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	aw = i
	ax = Z
	bf = at
	ay = J
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	az = aw
	aA = ax
	aB = bf
	aC = ay
b:
	dV = m.G1
	if dV == 0 {
		goto K
	}
	aD = l
	aE = S
	aF = e
L:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	bl = aD
N:
	ez = m.G1
	if ez == 0 {
		c5 = bl
		goto O
	}
	c = bl
	C = aE
	f = aF
	cg = K
	ac = az
	ch = aA
	ci = aB
	bm = aC
y:
	eA = m.G1
	if eA == 0 {
		goto P
	}
	O = cg
	aI = ch
	B = ci
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	aJ = ac
	ad = aI
	ae = bm
	af = E
	ag = F
S:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	aN = aJ
U:
	fc = m.G1
	if fc == 0 {
		goto V
	}
	aO = aN
	bs = ad
	bt = ae
	bu = af
	bv = ag
W:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	cH = aO
Y:
	g = cH
	bz = bs
	bA = d
	G = bt
	H = bu
	I = bv
c:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	bC = O
	bD = bz
	bE = bA
aa:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	aU = bC
	aV = bD
	bG = bE
ac:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
ae:
	cK = aU
	bH = aV
	P = bG
af:
	f5 = m.G1
	if f5 != 0 {
		goto ag
	}
	aW = c + 364
ah:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
	al = aW
aj:
	gE = m.G1
	if gE == 0 {
		goto ak
	}
	W = bH
al:
	gG = m.G1
	if gG == 0 {
		goto am
	}
	am = al
an:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
	aY = C
ap:
	gM = m.G1
	if gM == 0 {
		goto aq
	}
	aZ = aY
	a0 = f
	a1 = am
	a2 = W
ar:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(h == 9) != 0 {
		goto as
	}
at:
	a3 = aZ
	a4 = a0
	a5 = a1
	a6 = a2
d:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 10) != 0 {
		goto au
	}
	a7 = a4
av:
	gU = m.G1
	if gU == 0 {
		goto aw
	}
	a8 = c
	bI = a3
	bJ = g
ax:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 11) != 0 {
		goto ay
	}
	c4 = a8
az:
	c5 = c4
O:
	hy = m.G1
	if hy == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 48
	dd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	df = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	di = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+40))
	do = *(*int32)(unsafe.Add(a, uint32(k)+44))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = de
	an = dp
	e = df
	bP = dg
	bQ = dh
	ao = di
	bR = dj
	bS = dk
	ap = dl
	J = dm
	E = dn
	F = do
	goto n
a:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = y
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = x
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 48
	m.StepsLeft = b
	return 0
o:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	h = dw
	goto p
q:
	dy = m.G0
	bT = dy - 48
	m.G0 = bT
	dz = *(*int32)(unsafe.Add(a, uint32(e+40)))
	dA = *(*int32)(unsafe.Add(a, uint32(e+44)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bc = base.B2i32(dB&4 == 0)
	i = dz
	d = dA
	j = bT
	goto r
s:
	if bc == 0 {
		goto aB
	}
aC:
	aq = i + d
	goto t
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(l+336)))
	dD = base.B2i32(bU != 19490256)
	if bU != 19490256 {
		bX = dD
		goto z
	}
	goto aC
u:
	m.StepsLeft = b - 1
	dF = Fn12025(m, l, i, aq)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		n = l
		o = an
		p = e
		q = aq
		r = i
		s = ao
		t = d
		u = ap
		v = J
		w = E
		x = F
		y = 0
		goto a
	}
	ar = dF
	goto v
w:
	bW = dH
	goto x
A:
	dJ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	S = l + 4
	K = l + 276
	Z = dK
	as = dJ
	goto B
C:
	m.StepsLeft = b - 1
	Fn11569(m, S, K, as, Z, 239)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dM = m.G1
	if dM == bY {
		n = l
		o = S
		p = e
		q = K
		r = i
		s = Z
		t = d
		u = as
		v = J
		w = E
		x = F
		y = bY
		goto a
	}
	goto D
E:
	at = as
	goto F
G:
	if at != 0 {
		az = i
		aA = Z
		aB = at
		aC = J
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	bZ = base.B2i32(bd == 63)
	if bZ == 0 {
		goto aD
	}
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(e+24)))
	b0 = 0
	au = i
	aa = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) < 8 {
		goto aG
	}
	b1 = 8
	hI = *(*int64)(unsafe.Add(a, uint32(au)))
	c6 = hI ^ base.I64_extend_i32_u(b0)*72340172838076673
	c7 = -9187201950435737472
	if (72340172838076672-c6|c6)&c7 == c7 {
		au = au + b1
		aa = aa - b1
		goto aF
	}
aH:
	be = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = be + au
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dS == b0 {
		av = b2
		goto aJ
	}
	b3 = be + 1
	if aa != b3 {
		be = b3
		goto aI
	}
aK:
	av = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = i
	if av != 0 {
		goto aL
	}
	b4 = d
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = b4
	hJ = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hJ
	aw = j + 24
	ax = dQ
	bf = av
	ay = dR
	goto H
aD:
	dP = base.B2i32(bd != 33)
	if bd != 33 {
		az = i
		aA = bZ
		aB = dP
		aC = J
		goto b
	}
	goto aE
aG:
	if aa == 0 {
		goto aK
	}
	goto aH
aL:
	b4 = av - i
	goto aM
I:
	m.StepsLeft = b - 1
	Fn11575(m, S, K, ay, ax, 152, aw)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		n = l
		o = S
		p = e
		q = K
		r = aw
		s = ax
		t = d
		u = bf
		v = ay
		w = E
		x = F
		y = 2
		goto a
	}
	goto J
K:
	c8 = *(*int64)(unsafe.Add(a, uint32(e+24)))
	b5 = l + 28
	dW = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = dW + 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = c8
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c8
	aD = dX
	aE = j + 16
	aF = b6
	goto L
M:
	ab = 0
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	aG = aD
	bg = aF
	bh = ab
	bi = aE
	bj = ab
	b7 = ab
aO:
	ea = m.G1
	if ea == 2 {
		goto aP
	}
	b8 = ab
aQ:
	eh = m.G1
	if eh == 0 {
		goto aR
	}
	L = b7
	ca = ab
aS:
	ei = m.G1
	if ei == 0 {
		goto aT
	}
aU:
	ek = m.G1
	cd = 0
	if base.B2i32(ek == cd)|base.B2i32(b8 == cd) != 0 {
		goto aV
	}
	ce = L
aW:
	N = ce
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		n = aD
		o = aE
		p = aF
		q = K
		r = az
		s = aA
		t = d
		u = aB
		v = aC
		w = E
		x = F
		y = 3
		goto a
	}
	bl = cf
	goto N
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 24
	d3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)))
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aG = d4
	bg = d9
	bh = d5
	bi = d6
	bj = d7
	b7 = d8
	goto aO
aZ:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = L
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	cf = 0
	goto e
aP:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b8 = eg
	goto aQ
aR:
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = b9
	ca = base.B2i32(b9 == 0)
	goto aS
aT:
	if ca != 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cb = ej - bk
	cc = L + bk
	aH = (-12 - cc) & 3
	if uint32(cb) < uint32(aH) {
		goto f
	}
	if !(uint32(cb-aH) < 20) {
		*(*int32)(unsafe.Add(a, uint32(L+8))) = aH + bk + 20
		N = aH + (cc + 12)
		goto aX
	}
f:
	goto aU
aV:
	m.StepsLeft = b - 1
	el = Fn11503(m, aG, 20, 4)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto aZ
	}
	ce = el
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bg
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(bh)
	eo = 51
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(eo)
	hK = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = hK
	cf = N
	goto e
P:
	eB = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cj = f + 24
	eC = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = eB + eC
	O = ck
	aI = base.B2i32(ac != ck)
	B = cj
	goto Q
R:
	if aI != 0 {
		aO = ac
		bs = aI
		bt = bm
		bu = E
		bv = F
		goto W
	}
	bn = O + d
	bo = c + 32
	eE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if eE != ac {
		goto a0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bn == eF {
		eG = *(*int32)(unsafe.Add(a, uint32(c+40)))
		g = eG
		bz = bn
		bA = d
		G = bo
		H = E
		I = F
		goto c
	}
a0:
	aJ = c + 4
	ad = bn
	ae = bo
	af = c + 40
	ag = c + 364
	goto S
T:
	eI = m.G1
	if eI == 2 {
		goto a1
	}
	aL = aJ
	bp = ag
	bq = O
	br = d
a2:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	cl = 0
a4:
	if base.B2i32(eR == 0)|base.B2i32(cl == 0) != 0 {
		goto a5
	}
	cn = aL
a6:
	e1 = m.G1
	if e1 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fb = m.G1
	if fb == 1 {
		n = c
		o = C
		p = f
		q = O
		r = aJ
		s = ad
		t = d
		u = B
		v = ae
		w = af
		x = ag
		y = 4
		goto a
	}
	aN = co
	goto U
a1:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aK)))
	eO = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = eN
	bp = eO
	bq = eP
	br = eQ
	goto a2
a8:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = cm
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = br
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	co = 0
	goto g
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cl = eY
	goto a4
a5:
	cm = 0
	m.StepsLeft = b - 1
	eZ = Fn11557(m, aL, bp, bq, br, cm)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a8
	}
	cn = eZ
	goto a6
a7:
	co = cn
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	cp = c + 36
	*(*int32)(unsafe.Add(a, uint32(cp))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = O
	g = aN
	bz = ad
	bA = cp
	G = ae
	H = af
	I = ag
	goto c
X:
	aP = 0
	fe = m.G1
	if fe == 2 {
		goto a9
	}
	aQ = c
	aR = aO
	D = d
	cq = aP
	cr = aP
ba:
	fo = m.G1
	if fo == 2 {
		goto bb
	}
	bw = aP
bc:
	fv = m.G1
	if fv == 0 {
		goto bd
	}
	aS = cq
	bx = cr
be:
	fx = m.G1
	if fx == 0 {
		goto bf
	}
	aT = aQ
	V = aS
	cv = aP
bg:
	fy = m.G1
	if fy == 0 {
		goto bh
	}
bi:
	fA = m.G1
	cx = 0
	if base.B2i32(fA == cx)|base.B2i32(bw == cx) != 0 {
		goto bj
	}
	cz = V
bk:
	ai = cz
bl:
	fD = m.G1
	if D != 0 {
		goto bm
	}
	cA = 1
bn:
	if cA == 0 {
		goto bo
	}
bp:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(bw == 1) != 0 {
		goto bq
	}
	cC = ai
br:
	cD = cC
bs:
	fH = m.G1
	if fH == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fR = m.G1
	if fR == 1 {
		n = c
		o = C
		p = f
		q = O
		r = aO
		s = bs
		t = d
		u = B
		v = bt
		w = bu
		x = bv
		y = 5
		goto a
	}
	cH = cG
	goto Y
a9:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ah)))
	fk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aQ = fj
	aR = fn
	D = fk
	cq = fl
	cr = fm
	goto ba
i:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cF
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bx
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cG = 0
	goto h
bb:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bw = fu
	goto bc
bd:
	cs = aQ + 364
	m.StepsLeft = b - 1
	fw = Fn11555(m, cs, aR, D)
	a = m.M
	b = m.StepsLeft
	aS = fw
	bx = cs
	goto be
bf:
	if aS != 0 {
		cD = aS
		goto bs
	}
	ct = aQ + 4
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aT = ct
	V = cu
	cv = base.B2i32(cu == 0)
	goto bg
bh:
	if cv != 0 {
		goto bu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cw = V + 8
	by = *(*int32)(unsafe.Add(a, uint32(cw)))
	if !(uint32(fz-by) < uint32(D)) {
		*(*int32)(unsafe.Add(a, uint32(cw))) = D + by
		ai = V + by + 12
		goto bl
	}
bu:
	goto bi
bj:
	cy = 1
	m.StepsLeft = b - 1
	fB = Fn11503(m, aT, D, cy)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cy {
		cE = V
		cF = 0
		goto i
	}
	cz = fB
	goto bk
bm:
	cA = fD
	goto bn
bo:
	base.MemoryCopy(m, ai, aR, D)
	goto bp
bq:
	m.StepsLeft = b - 1
	fF = Fn11559(m, aT, bx, ai, D)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fG = m.G1
	if fG == cB {
		cE = ai
		cF = cB
		goto i
	}
	cC = fF
	goto br
bt:
	cG = cD
	goto h
Z:
	fT = *(*int32)(unsafe.Add(a, uint32(c+308)))
	if uint32(g) < uint32(fT) {
		goto bv
	}
	bB = 0
bw:
	cI = *(*int32)(unsafe.Add(a, uint32(c+288)))
	fW = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	bC = cI
	bD = base.B2i32(uint32(bB) < uint32(fW))
	bE = bB
	goto aa
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(c+304)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+g<<2)))
	bB = fV
	goto bw
ab:
	if bD == 0 {
		goto bx
	}
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aU = f2
	aV = f1
	bG = 0
	goto ac
bx:
	fY = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c+292)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ+bE*24+16)))
	bF = fY - fZ
	f0 = base.B2i32(bF != -1)
	if bF != -1 {
		cK = f0
		bH = cJ
		P = bF
		goto af
	}
	goto by
ad:
	m.StepsLeft = b - 1
	Fn11866(m, c, g, aU, aV, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		n = c
		o = C
		p = f
		q = aU
		r = g
		s = aV
		t = bG
		u = B
		v = G
		w = H
		x = I
		y = 6
		goto a
	}
	goto ae
ag:
	aW = cK
	goto ah
ai:
	cL = 0
	f7 = m.G1
	if f7 == 2 {
		goto bz
	}
	aX = aW
	ak = g
bA:
	ge = m.G1
	if ge == 2 {
		goto bB
	}
	cN = cL
bC:
	gl = m.G1
	gm = m.G1
	if gm != 0 {
		goto bD
	}
	cO = base.B2i32(ak == 0)
bE:
	if gl|cO == 0 {
		goto bF
	}
bG:
	gp = m.G1
	cP = 0
	if base.B2i32(gp == cP)|base.B2i32(cN == cP) != 0 {
		goto bH
	}
bI:
	gr = m.G1
	if gr == 0 {
		goto bJ
	}
bK:
	gs = m.G1
	if gs == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gD = m.G1
	if gD == 1 {
		n = c
		o = C
		p = f
		q = aW
		r = g
		s = bH
		t = P
		u = B
		v = G
		w = H
		x = I
		y = 7
		goto a
	}
	al = cR
	goto aj
bz:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 8
	gb = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cM)))
	gd = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aX = gc
	ak = gd
	goto bA
bM:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aX
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = ak
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 8
	cR = 0
	goto j
bB:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cN = gk
	goto bC
bD:
	cO = cL
	goto bE
bF:
	gn = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if uint32(ak) <= uint32(gn) {
		goto bK
	}
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn12479(m, 16865288, 16909912, 310, 16793520)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bM
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	gt = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	cR = gt + ak<<3 - 8
	goto j
ak:
	gF = *(*int32)(unsafe.Add(a, uint32(al+4)))
	W = base.B2i32(gF == 0)
	goto al
am:
	if W == 0 {
		goto bN
	}
bO:
	am = c + 16
	goto an
bN:
	gH = *(*int32)(unsafe.Add(a, uint32(al)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if gI == 95 {
		a3 = C
		a4 = f
		a5 = al
		a6 = W
		goto d
	}
	goto bO
ao:
	m.StepsLeft = b - 1
	gK = Fn11551(m, am, C, g)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		n = c
		o = C
		p = f
		q = am
		r = g
		s = W
		t = P
		u = B
		v = G
		w = H
		x = I
		y = 8
		goto a
	}
	aY = gK
	goto ap
aq:
	if aY != 0 {
		a3 = aY
		a4 = f
		a5 = am
		a6 = W
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f+24)))
	gO = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aZ = c + 4
	a0 = gO
	a1 = c + 276
	a2 = gN
	goto ar
as:
	m.StepsLeft = b - 1
	Fn11569(m, aZ, a1, a2, a0, 221)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		n = c
		o = aZ
		p = a0
		q = a1
		r = g
		s = a2
		t = P
		u = B
		v = G
		w = H
		x = I
		y = 9
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	gS = Fn12026(m, c, B, g, P)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		n = c
		o = a3
		p = a4
		q = a5
		r = g
		s = a6
		t = P
		u = B
		v = G
		w = H
		x = I
		y = 10
		goto a
	}
	a7 = gS
	goto av
aw:
	cS = c + 28
	gV = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gV + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = 8
	hL = *(*int64)(unsafe.Add(a, uint32(a7+cU)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hL
	a8 = gW
	bI = j + cU
	bJ = cT
	goto ax
ay:
	a9 = 0
	gY = m.G1
	if gY == 2 {
		goto bP
	}
	ba = a8
	bK = bJ
	bL = a9
	bM = bI
	bN = a7
	cV = a9
bQ:
	g9 = m.G1
	if g9 == 2 {
		goto bR
	}
	cW = a9
bS:
	hg = m.G1
	if hg == 0 {
		goto bT
	}
	Q = cV
	cY = a9
bU:
	hh = m.G1
	if hh == 0 {
		goto bV
	}
bW:
	hj = m.G1
	c1 = 0
	if base.B2i32(hj == c1)|base.B2i32(cW == c1) != 0 {
		goto bX
	}
	c2 = Q
bY:
	R = c2
bZ:
	hm = m.G1
	if hm == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hx = m.G1
	if hx == 1 {
		n = a8
		o = bI
		p = a7
		q = a5
		r = bJ
		s = a6
		t = P
		u = B
		v = G
		w = H
		x = I
		y = 11
		goto a
	}
	c4 = c3
	goto az
bP:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 24
	g2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(X)))
	g4 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ba = g3
	bK = g8
	bL = g4
	bM = g5
	bN = g6
	cV = g7
	goto bQ
b1:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = Q
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 24
	c3 = 0
	goto k
bR:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cW = hf
	goto bS
bT:
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	Q = cX
	cY = base.B2i32(cX == 0)
	goto bU
bV:
	if cY != 0 {
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cZ = hi - bO
	c0 = Q + bO
	bb = (-12 - c0) & 3
	if uint32(cZ) < uint32(bb) {
		goto l
	}
	if !(uint32(cZ-bb) < 20) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = bb + bO + 20
		R = bb + (c0 + 12)
		goto bZ
	}
l:
	goto bW
bX:
	m.StepsLeft = b - 1
	hk = Fn11503(m, ba, 20, 4)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto b1
	}
	c2 = hk
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bK
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(bL)
	hn = 70
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(hn)
	hM = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = hM
	c3 = R
	goto k
aA:
	m.G0 = j + 48
	m.StepsLeft = b
	return c5
}
func Fn12141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cV, cW, cX, cY, cZ, g, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, c, d, bl, bm, bn, bo, u, v, w, bp, da, db, dc, dd, de int32
	var df, dg, C, dh, di, bq, br, bs, dj, aJ, bt, f, h, aK, D, dk int32
	var bu, S, s, dl, bv, aL, bw, dm, T, dn, do, bx, by, bz, bA, U int32
	var V, i, r, aM, bB, bC, dp, aN, dq, W, X, bD, aO, bE, dr, ds int32
	var Y, aP, dt, Z, aQ, aa, aR, du, bF, dv, dw, ab, dx, bG, bH, dy int32
	var bI, bJ, t, E, F, G, dz, ac, bK, bL, bM, dA, bN, bO, bP, bQ int32
	var bR, dB, bS, dC, e, n, bT, bU, ad, ae, af, dD, aS, bV, ag, dE int32
	var x, j, dF, bW, dG, dH, bX, dI, aT, dJ, dK, dL, aU, dM, bY, bZ int32
	var aV, ah, b0, b1, b2, b3, aW, H, aX, I, b4, b5, ai, b6, b7, dN int32
	var aj, dO, ak, b8, aY, al, b9, aZ, J, K, am, ca, a0, cb, o, p int32
	var a1, dP, a2, dQ, a3, dR, a4, dS, cc, a5, dT, a6, dU, cd, a7, dV int32
	var a8, dW, a9, dX, an, dY, L, dZ, d0, d1, d2, d3, N, d4, d5, d6 int32
	var d7, d8, y, ce, cf, cg, ch, d9, ea, eb, ec, ed, ee, ef, ci, eg int32
	var cj, eh, ba, ao, z, ei, ej, ek, ap, bb, el, ck, em, en, bc, cl int32
	var cm, eo, cn, O, ep, co, bd, cp, aq, cq, cr, cs, ct, cu, be, cv int32
	var cw, eq, cx, cy, cz, cA, cB, er, es, et, eu, ev, ew, ex, P, ey int32
	var ez, eA, cC, eB, bf, eC, A, B, q, Q, ar, as, at, au, av, eD int32
	var cD, eE, bg, aw, eF, eG, ax, bh, eH, eI, eJ, bi, cE, cF, eK, cG int32
	var R, eL, cH, bj, cI, ay, cJ, cK, cL, cM, cN, bk, cO, cP, eM, cQ int32
	var cR, cS, cT, cU, eN, eO, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var eP, eQ, eR, eS, eT, eU, k, eV, eW, eX int32
	l = 0
	cV = m.G1
	if cV == 2 {
		goto h
	}
	c = l0
	d = l1
	bl = l
	bm = l
	bn = l
	bo = l
	u = l
	v = l
	w = l
	bp = l
i:
	da = m.G1
	if da == 2 {
		goto j
	}
	C = l
k:
	dh = m.G1
	if dh == 0 {
		goto l
	}
	f = bl
	h = bm
	aK = bn
	D = bp
m:
	dk = m.G1
	if dk == 0 {
		goto n
	}
	S = aK
	s = bo
o:
	dl = m.G1
	if dl == 0 {
		goto p
	}
	by = f
	bz = S
	bA = s
	U = v
	V = w
q:
	i = by
	r = h
	aM = bz
	bB = bA
	bC = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp != 0 {
		goto s
	}
	aN = aM & 1
t:
	dq = m.G1
	if dq == 0 {
		goto u
	}
	Z = r
	aQ = aN
	aa = bB
	aR = bC
v:
	du = m.G1
	bF = 0
	if base.B2i32(du == bF)|base.B2i32(C == bF) != 0 {
		goto w
	}
	ab = Z
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	bI = ab
	bJ = aa
z:
	t = bI
	E = aQ
	F = bJ
	G = aR
d:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	bL = i
	bM = F
B:
	dA = m.G1
	if dA == 0 {
		goto a
	}
	bN = bL
	bO = t
	bP = E
	bQ = bM
	bR = G
C:
	dB = m.G1
	if dB == 0 {
		goto D
	}
	e = bN
	n = bO
	bT = bP
	bU = bQ
	ad = bR
	ae = U
	af = V
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	x = bT
	j = bU
G:
	dF = m.G1
	if dF == 0 {
		goto H
	}
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
	aT = e
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
	aU = aT
M:
	dM = m.G1
	if dM == 0 {
		goto N
	}
	aj = aU
O:
	dO = m.G1
	if dO == 0 {
		goto P
	}
	a1 = aj
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	a2 = a1
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	a3 = a2
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	a4 = a3
W:
	dS = m.G1
	if dS == 0 {
		goto X
	}
	a5 = a4
Y:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	a6 = a5
aa:
	dU = m.G1
	if dU == 0 {
		goto ab
	}
	a7 = a6
ac:
	dV = m.G1
	if dV == 0 {
		goto ad
	}
	a8 = a7
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	a9 = a8
ag:
	dX = m.G1
	if dX != 0 {
		goto ah
	}
	an = d + 8
ai:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
	bf = c
ak:
	eC = m.G1
	if eC == 0 {
		goto al
	}
	A = bf
	B = an
	q = a9
	Q = n
	ar = x
	as = j
	at = ad
	au = ae
	av = af
e:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	bg = ar
	aw = at
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	ax = Q
	bh = bg
ap:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(C == 3) != 0 {
		goto aq
	}
	bi = ax
ar:
	cE = 1
	if uint32(bi) <= uint32(cE) {
		goto as
	}
	cF = bi
at:
	eK = m.G1
	if eK != 0 {
		goto au
	}
	cG = cF
av:
	R = cG
aw:
	eL = m.G1
	if eL == 0 {
		goto ax
	}
a:
	eO = m.G1
	if eO == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
h:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 40
	cZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = c0
	d = c9
	bl = c1
	bm = c2
	bn = c3
	bo = c4
	u = c5
	v = c6
	w = c7
	bp = c8
	goto i
c:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aI
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = D
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 40
	m.StepsLeft = b
	return
j:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	C = dg
	goto k
l:
	di = m.G0
	bq = 16
	br = di - bq
	m.G0 = br
	bs = 12
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bs))) = uint8(dj)
	aJ = *(*int32)(unsafe.Add(a, uint32(c+bs)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aJ
	bt = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	f = aJ
	h = bt
	aK = base.B2i32(uint32(aJ) < uint32(bt))
	D = br
	goto m
n:
	if aK != 0 {
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		S = bu
		s = bu - 91
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
p:
	switch s {
	case 0:
		goto aA
	case 1:
		e = f
		n = h
		bT = S
		bU = s
		ad = u
		ae = v
		af = w
		goto E
	case 2:
		goto aB
	default:
	}
	bv = S - 38
	switch bv {
	case 0:
		goto aC
	default:
		A = c
		B = d
		q = f
		Q = h
		ar = bv
		as = s
		at = u
		au = v
		av = w
		goto e
	case 7:
		goto aD
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	T = f + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	dn = base.B2i32(uint32(h) <= uint32(T))
	if uint32(h) <= uint32(T) {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if do != 58 {
		goto a
	}
	bx = f + 2
	if uint32(h) <= uint32(bx) {
		goto a
	}
	by = bx
	bz = 0
	bA = dn
	U = c + 40
	V = c + 16
	goto q
aC:
	aL = f + 1
	if uint32(h) <= uint32(aL) {
		A = c
		B = d
		q = f
		Q = h
		ar = aL
		as = s
		at = u
		au = v
		av = w
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dm = base.B2i32(bw != 38)
	if bw != 38 {
		A = c
		B = d
		q = f
		Q = h
		ar = dm
		as = s
		at = u
		au = v
		av = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f + 2
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f + 1
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f + 1
	goto a
s:
	aN = aM
	goto t
u:
	if aN == 0 {
		goto aE
	}
aF:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Y = ds
aG:
	aP = 0
	if aP <= base.I32_extend8_s(Y) {
		goto aH
	}
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	Z = r - i
	aQ = aP
	aa = dt
	aR = Y
	goto v
aE:
	W = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch X - 92 {
	case 0:
		t = r
		E = W
		F = W
		G = X
		goto d
	case 1:
		goto a
	default:
	}
	if X != 58 {
		Y = X
		goto aG
	}
	bD = i + 1
	aO = base.B2i32(uint32(bD) < uint32(r))
	if aO == 0 {
		goto aI
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dr = base.B2i32(bE == 93)
	if bE == 93 {
		bN = i
		bO = r
		bP = dr
		bQ = W
		bR = aO
		goto C
	}
	goto aF
aI:
	t = r
	E = 0
	F = W
	G = aO
	goto d
aH:
	t = r
	E = aP
	F = 1
	G = Y
	goto d
w:
	m.StepsLeft = b - 1
	dv = Fn11585(m, aa, i, Z)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		az = c
		aA = d
		aB = i
		aC = Z
		aD = aQ
		aE = aa
		aF = aR
		aG = U
		aH = V
		aI = 0
		goto c
	}
	ab = dv
	goto x
y:
	bG = 1
	if uint32(ab) <= uint32(bG) {
		goto aJ
	}
	bH = ab
aK:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	bI = dy
	bJ = bH
	goto z
aJ:
	bH = bG
	goto aK
A:
	ac = i + F
	bK = base.B2i32(uint32(ac) < uint32(t))
	if uint32(ac) < uint32(t) {
		i = ac
		r = t
		aM = E
		bB = bK
		bC = G
		goto r
	}
	bL = ac
	bM = bK
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	bS = c + 12
	dC = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dC + 1
	goto a
F:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bV = 12
	*(*uint8)(unsafe.Add(a, uint32(d+bV))) = uint8(aS)
	ag = e + aS
	*(*int32)(unsafe.Add(a, uint32(c+bV))) = ag
	if !(uint32(n) <= uint32(ag)) {
		dE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		x = ag
		j = dE - 48
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 92
	goto a
H:
	switch j {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		aj = e
		goto O
	default:
		a9 = e
		goto ag
	case 20, 24, 35, 39, 52, 56, 67, 71:
		goto aL
	case 32, 64:
	case 49:
		a5 = e
		goto Y
	case 50:
		a6 = e
		goto aa
	case 53:
		a7 = e
		goto ac
	case 54:
		a4 = e
		goto W
	case 62:
		a1 = e
		goto Q
	case 66:
		a3 = e
		goto U
	case 68:
		a2 = e
		goto S
	case 70:
		a8 = e
		goto ae
	case 72:
		aU = e
		goto M
	}
	goto I
aL:
	bW = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e + bW
	goto a
J:
	m.StepsLeft = b - 1
	dH = Fn12128(m, c)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dI = m.G1
	if dI == bX {
		az = c
		aA = d
		aB = e
		aC = n
		aD = x
		aE = j
		aF = ad
		aG = ae
		aH = af
		aI = bX
		goto c
	}
	aT = dH
	goto K
L:
	if aT == 0 {
		dK = *(*int32)(unsafe.Add(a, uint32(c+12)))
		dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK-1))))
		*(*int32)(unsafe.Add(a, uint32(d+8))) = dL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto a
N:
	bY = 12
	bZ = c + bY
	aV = 2
	ah = aU + aV
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ah
	b0 = 16
	b1 = D + bY
	b2 = 0
	b3 = n - ah
	if uint32(b3) <= uint32(n) {
		goto aM
	}
	aW = b2
aN:
	H = 0
	aX = b2
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aV {
		b7 = aV
		goto aP
	}
	if H == aW {
		goto aQ
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ah+H))))
	b4 = I - 48
	if uint32(b4&255) <= 9 {
		ai = b4
		goto f
	}
	if uint32((I-97)&255) <= 5 {
		goto aR
	}
	if 6 <= uint32((I-65)&255) {
		goto aS
	}
	b5 = I - 55
aT:
	ai = b5
f:
	b6 = H + 1
	if uint32(ai) < uint32(b0) {
		H = b6
		aX = ai + b0*aX
		goto aO
	}
	b7 = b6 - 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b7
aU:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aX
	dN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ah + dN
	goto a
aM:
	aW = b3
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(b1))) = aW
	goto aU
aR:
	ai = I - 87
	goto f
aS:
	b5 = -1
	goto aT
P:
	ak = 1
	b8 = n - x
	if uint32(n) < uint32(b8) {
		goto aV
	}
	aY = b8
aW:
	if aY == 1 {
		o = j
		p = ak
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	b9 = al - 48
	if 10 <= uint32(b9&255) {
		goto aX
	}
	aZ = b9
aY:
	if 7 < uint32(aZ) {
		o = j
		p = ak
		goto b
	}
	J = aZ + j<<3
	K = 2
	if aY == K {
		o = J
		p = K
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	ca = am - 48
	if 10 <= uint32(ca&255) {
		goto aZ
	}
	a0 = ca
a0:
	if 7 < uint32(a0) {
		o = J
		p = K
		goto b
	}
	cb = 3
	o = J<<(uint(cb)%32) | a0
	p = cb
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x + p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	goto a
aV:
	aY = 0
	goto aW
aX:
	if uint32((al-97)&255) < 6 {
		o = j
		p = ak
		goto b
	}
	if 6 <= uint32((al-65)&255) {
		o = j
		p = ak
		goto b
	}
	aZ = al - 55
	goto aY
aZ:
	if uint32((am-97)&255) < 6 {
		o = J
		p = K
		goto b
	}
	if 6 <= uint32((am-65)&255) {
		o = J
		p = K
		goto b
	}
	a0 = am - 55
	goto a0
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a1 + 2
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a2 + 2
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a3 + 2
	goto a
X:
	cc = 12
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cc
	*(*int32)(unsafe.Add(a, uint32(c+cc))) = a4 + 2
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 7
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a5 + 2
	goto a
ab:
	cd = 8
	*(*int32)(unsafe.Add(a, uint32(d+cd))) = cd
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a6 + 2
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 27
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a7 + 2
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a8 + 2
	goto a
ah:
	an = d
	goto ai
aj:
	L = 0
	dZ = m.G1
	if dZ == 2 {
		goto a1
	}
	y = c
	ce = L
	cf = L
	cg = L
	ch = L
a2:
	d9 = m.G1
	if d9 == 2 {
		goto a3
	}
	ci = L
a4:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
	ba = ce
	ao = cg
	z = ch
a6:
	ei = m.G1
	if ei == 0 {
		goto a7
	}
	ap = ba
	bb = cf
a8:
	el = m.G1
	ck = 0
	if base.B2i32(el == ck)|base.B2i32(ci == ck) != 0 {
		goto a9
	}
	bc = ap
ba:
	cl = 1
	if uint32(bc) <= uint32(cl) {
		goto bb
	}
	cm = bc
bc:
	eo = m.G1
	if eo != 0 {
		goto bd
	}
	cn = cm
be:
	O = cn
bf:
	ep = m.G1
	if ep == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eB = m.G1
	if eB == 1 {
		az = c
		aA = an
		aB = a9
		aC = n
		aD = x
		aE = j
		aF = ad
		aG = ae
		aH = af
		aI = 2
		goto c
	}
	bf = cC
	goto ak
a1:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 20
	d3 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	y = d4
	ce = d8
	cf = d5
	cg = d6
	ch = d7
	goto a2
bh:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(P))) = y
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = z
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	cC = 0
	goto g
a3:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	ci = ef
	goto a4
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(y+12)))
	eh = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	ba = base.B2i32(0 <= eh)
	ao = 1
	z = cj
	goto a6
a7:
	if ba != 0 {
		O = ao
		goto bf
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ek = *(*int32)(unsafe.Add(a, uint32(y+40)))
	ap = ek
	bb = ej - z
	goto a8
a9:
	m.StepsLeft = b - 1
	em = Fn11585(m, ap, z, bb)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bh
	}
	bc = em
	goto ba
bb:
	cm = cl
	goto bc
bd:
	cn = ao
	goto be
bg:
	co = O & 3
	bd = 0
	if 4 <= uint32(O) {
		goto bi
	}
	ct = bd
	cu = bd
bj:
	be = ct + z
	cv = cu
	cw = co
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cx = eq | cv<<8
	cy = 1
	cz = cw - cy
	if cz != 0 {
		be = be + cy
		cv = cx
		cw = cz
		goto bk
	}
	cA = cx
bl:
	cB = y + 12
	er = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = O + er
	cC = cA
	goto g
bi:
	cp = bd
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = cp + 4
	if aq != O&-4 {
		cp = aq
		goto bm
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aq+z-4)))
	cr = 16711935
	cs = base.I32_rotr(cq&cr, int32(8)) | base.I32_rotr(cq, int32(24))&cr
	if co == 0 {
		cA = cs
		goto bl
	}
	ct = aq
	cu = cs
	goto bj
al:
	*(*int32)(unsafe.Add(a, uint32(an))) = bf
	goto a
am:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	eE = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	bg = base.B2i32(0 <= eE)
	aw = cD
	goto an
ao:
	if bg != 0 {
		R = aw
		goto aw
	}
	eG = *(*int32)(unsafe.Add(a, uint32(A+40)))
	ax = Q - q
	bh = eG
	goto ap
aq:
	m.StepsLeft = b - 1
	eI = Fn11585(m, bh, q, ax)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		az = A
		aA = B
		aB = q
		aC = ax
		aD = bh
		aE = as
		aF = aw
		aG = au
		aH = av
		aI = 3
		goto c
	}
	bi = eI
	goto ar
as:
	cF = cE
	goto at
au:
	cG = aw
	goto av
ax:
	cH = R & 3
	bj = 0
	if 4 <= uint32(R) {
		goto bn
	}
	cM = bj
	cN = bj
bo:
	bk = q + cN
	cO = cM
	cP = cH
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	cQ = eM | cO<<8
	cR = 1
	cS = cP - cR
	if cS != 0 {
		bk = bk + cR
		cO = cQ
		cP = cS
		goto bp
	}
	cT = cQ
bq:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cT
	cU = A + 12
	eN = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = R + eN
	goto a
bn:
	cI = bj
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = cI + 4
	if ay != R&-4 {
		cI = ay
		goto br
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q+ay-4)))
	cK = 16711935
	cL = base.I32_rotr(cJ&cK, int32(8)) | base.I32_rotr(cJ, int32(24))&cK
	if cH == 0 {
		cT = cL
		goto bq
	}
	cM = cL
	cN = ay
	goto bo
ay:
	m.G0 = D + 16
	goto az
}
func Fn12237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fu, fv, fw, fx, fy, F, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, S, I, bi, de, X, Y, Z, df, aa, ab, ac, at int32
	var ad, fM, fN, fO, fP, fQ, fR, fS, ae, fT, fU, dg, am, af, fV, au int32
	var dh, di, fW, dj, dk, av, cm, ai, fX, dl, cn, fY, fZ, f0, f1, f2 int32
	var bj, f3, f4, f5, f6, bk, an, co, dm, f7, f8, f9, ga, gb, gc, gd int32
	var dn, ge, cp, gf, cq, gg, do, gh, gi, dp, gj, gk, gl, gm, gn, gp int32
	var gq, gr, bl, gs, gt, gu, dq, gv, bm, gw, bn, gx, dr, d, g, aw int32
	var ds, dt, z, J, h, c, A, B, f, i, D, gy, du, j, cr, gz int32
	var dv, gA, gB, bo, gC, gD, dw, gE, bp, gF, dx, gG, ax, bq, gH, dy int32
	var gI, gJ, gK, cs, gL, br, gM, gN, gO, gP, gQ, gR, dz, gS, gT, bs int32
	var ct, gU, gV, gW, gX, gY, gZ, g0, g1, dA, g2, g3, dB, g4, g5, g6 int32
	var g7, g8, g9, ha, dC, hb, hc, hd, dD, he, e, hf, hg, dE, dF, hh int32
	var hi, ay, hj, dG, hk, hl, hm, cu, hn, ao, ho, hp, hq, hr, hs, ht int32
	var dH, hu, hv, bt, cv, hw, hx, hy, hz, hA, hB, hC, hD, dI, hE, hF int32
	var dJ, hG, hH, hI, hJ, hK, hL, hM, dK, hN, hO, hP, dL, hQ, C, hR int32
	var hS, dM, az, hT, hU, cw, bu, T, cx, hV, dN, dO, U, dP, ap, ag int32
	var hW, V, dQ, hX, dR, dS, dT, dU, aA, cy, hY, hZ, h0, L, h1, h2 int32
	var dV, h3, dW, h4, dX, bv, dY, aB, aC, bw, dZ, bx, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, h5, eb, ec, N, ed, by, bz, bA, ee int32
	var aj, h6, cz, h7, ef, h8, cA, K, W, h9, eg, ia, ib, ic, id, ie int32
	var cB, ig, ih, ii, aD, aE, eh, ij, ik, il, im, in, io, ip, cC, iq int32
	var ir, bB, ei, is, ej, it, iu, iv, iw, ek, ix, el, iy, iz, em, iA int32
	var iB, iC, iD, iE, iF, cD, iG, iH, iI, iJ, iK, iL, en, bC, aF, eo int32
	var ep, bD, iM, eq, E, bE, iN, iO, er, es, et, cE, iP, eu, aG, bF int32
	var iQ, ev, cF, iR, ew, ex, bG, bH, cG, iS, iT, iU, aq, ar, cH, iV int32
	var iW, ak, iX, iY, iZ, aH, i0, bI, i1, cI, aI, i2, cJ, ey, i3, i4 int32
	var cK, ez, i5, i6, cL, eA, i7, i8, eB, bJ, i9, cM, bK, eC, ja, jb int32
	var bL, jc, bM, eD, cN, cO, cP, jd, bN, bO, aJ, O, aK, aL, aM, aN int32
	var aO, je, jf, eE, aP, bP, jg, eF, cQ, jh, eG, eH, bQ, bR, ji, jj int32
	var jk, bS, bT, aQ, aR, aS, P, aT, aU, aV, jl, jm, eI, aW, bU, jn int32
	var eJ, cR, jo, eK, eL, bV, bW, jp, jq, jr, bX, Q, aX, aY, bY, aZ int32
	var a0, a1, a2, js, jt, eM, a3, bZ, ju, eN, cS, jv, eO, eP, b0, b1 int32
	var jw, jx, jy, eQ, b2, cT, cU, cV, cW, cX, cY, cZ, jz, jA, b3, b4 int32
	var jB, jC, jD, eR, c0, eS, ah, c1, c2, c3, c4, c5, c6, jE, jF, eT int32
	var a4, b5, jG, eU, c7, jH, eV, eW, b6, b7, jI, jJ, jK, b8, b9, ca int32
	var c8, cb, cc, cd, ce, cf, cg, a5, as, a6, jL, jM, ch, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, c9, e8, e9, fa, fb, fc, jN, ci int32
	var R, cj, a7, a8, a9, ba, bb, al, bc, bd, be, bf, bg, jO, jP, fd int32
	var bh, ck, jQ, fe, da, jR, ff, db, dc, cl, jS, jT, jU, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, jV, jW, dd, jX, jY int32
	var jZ, k, l, n, o, p, q, r, s, t, u, v, w, x, y, j0 int32
	var j1, j2, j3, j4, j5, G, j6, j7, j8 int32
	H = 0
	fu = m.G1
	if fu == 2 {
		goto E
	}
	S = l0
	I = l1
	bi = H
	de = H
	X = H
	Y = H
	Z = H
	df = H
	aa = H
	ab = H
	ac = H
	at = H
	ad = H
F:
	fM = m.G1
	if fM == 2 {
		goto G
	}
	ae = H
H:
	fT = m.G1
	if fT == 0 {
		goto I
	}
	am = de
	af = df
J:
	fV = m.G1
	if fV == 0 {
		goto K
	}
	av = bi
	cm = am
	ai = at
L:
	fX = m.G1
	dl = 0
	if base.B2i32(fX == dl)|base.B2i32(ae == dl) != 0 {
		goto M
	}
	bm = cm
N:
	gw = m.G1
	if gw == 0 {
		goto O
	}
	bn = bm
P:
	gx = m.G1
	if gx == 0 {
		goto Q
	}
	dr = ac
R:
	d = S
	g = I
	aw = av
	ds = bn
	dt = X
	z = Y
	J = Z
	h = ae
	c = af
	A = aa
	B = ab
	f = dr
	i = ai
	D = ad
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if gy == 0 {
		goto T
	}
	j = ds
	cr = dt
U:
	gz = m.G1
	if gz == 0 {
		goto V
	}
	bo = cr
W:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 1) != 0 {
		goto X
	}
	bp = bo
Y:
	gF = m.G1
	if gF == 0 {
		goto Z
	}
	ax = aw
	bq = bp
aa:
	gH = m.G1
	if ax != 0 {
		goto ab
	}
	dy = 1
ac:
	if dy != 0 {
		goto ad
	}
	br = ax
ae:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 3) != 0 {
		goto af
	}
	e = bq
ag:
	hf = m.G1
	if hf == 0 {
		goto ah
	}
	ay = br
ai:
	hj = m.G1
	if ay != 0 {
		goto aj
	}
	dG = 1
ak:
	if dG != 0 {
		goto al
	}
	ao = ay
am:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(h == 5) != 0 {
		goto an
	}
	C = J
ao:
	hR = m.G1
	if hR == 0 {
		goto ap
	}
	bu = ao
	T = j
	cx = D
aq:
	hV = m.G1
	if hV == 0 {
		goto ar
	}
	dN = z
as:
	dO = bu
	U = dN
	dP = A
	ap = B
	ag = cx
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = m.G1
	if hW == 0 {
		goto au
	}
	aA = dO
	cy = dP
av:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	L = cy
ax:
	h1 = m.G1
	if h1 == 0 {
		goto ay
	}
	d1 = aA
	d2 = U
	d3 = L
	d4 = ap
	d5 = ag
az:
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = d4
	ea = d5
aA:
	h5 = m.G1
	if h5 != 0 {
		goto aB
	}
	eb = e
aC:
	ec = d6
	N = eb
	ed = e
	by = d7
	bz = C
	bA = d8
	ee = d9
	aj = ea
aD:
	h6 = m.G1
	if h6 == 0 {
		goto aE
	}
	cA = ec
	K = ed
	W = ee
aF:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 7) != 0 {
		goto aG
	}
aH:
	iK = m.G1
	if iK == 0 {
		goto aI
	}
	en = cA
aJ:
	bC = d
	aF = en
	eo = by
	ep = bz
	bD = bA
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = m.G1
	if iM == 0 {
		goto aL
	}
	E = eo
	bE = ep
aM:
	iN = m.G1
	if iN == 0 {
		goto aN
	}
	bG = bC
	bH = aF
	cG = bE
aO:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
aQ:
	iU = m.G1
	if iU == 0 {
		goto aR
	}
	aq = bG
	ar = bH
	cH = cG
m:
	iV = m.G1
	if iV == 0 {
		goto aS
	}
	ak = cH
aT:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 9) != 0 {
		goto aU
	}
	aH = E
aV:
	i0 = m.G1
	if i0 == 0 {
		goto aW
	}
	cN = ar
	cO = aH
	cP = bD
aX:
	jd = m.G1
	if jd == 0 {
		b8 = aq
		b9 = g
		ca = cN
		c8 = N
		cb = K
		cc = cO
		cd = ak
		ce = h
		cf = c
		cg = cP
		a5 = W
		as = i
		a6 = aj
		goto n
	}
	bN = aq
	bO = cN
	aJ = N
	O = K
	aK = cO
	aL = ak
	aM = cP
	aN = W
	aO = aj
h:
	je = m.G1
	if je == 0 {
		goto aY
	}
	bQ = bN
	bR = bO
aZ:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(h == 10) != 0 {
		goto a0
	}
a1:
	jk = m.G1
	if jk == 0 {
		goto a2
	}
	bS = bQ
	bT = bR
	aQ = aJ
	aR = O
	aS = aK
	P = aL
	aT = aM
	aU = aN
	aV = aO
i:
	jl = m.G1
	if jl == 0 {
		goto a3
	}
	bV = bS
	bW = bT
a4:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(h == 11) != 0 {
		goto a5
	}
a6:
	jr = m.G1
	if jr == 0 {
		goto a7
	}
	bX = bV
	Q = bW
	aX = aQ
	aY = aR
	bY = aS
	aZ = P
	a0 = aT
	a1 = aU
	a2 = aV
j:
	js = m.G1
	if js == 0 {
		goto a8
	}
	b0 = bX
	b1 = bY
a9:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(h == 12) != 0 {
		goto ba
	}
bb:
	jy = m.G1
	if jy == 0 {
		goto bc
	}
	eQ = b0
	b2 = Q
	cT = aX
	cU = aY
	cV = b1
	cW = aZ
	cX = a0
	cY = a1
	cZ = a2
bd:
	jz = m.G1
	if jz == 0 {
		goto be
	}
	b3 = eQ
	b4 = g
bf:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 13) != 0 {
		goto bg
	}
bh:
	jD = m.G1
	if jD == 0 {
		goto bi
	}
	eR = b3
	c0 = b4
	eS = b2
	ah = cT
	c1 = cU
	c2 = cV
	c3 = cW
	c4 = cX
	c5 = cY
	c6 = cZ
bj:
	jE = m.G1
	if jE == 0 {
		goto bk
	}
	b6 = eR
	b7 = eS
bl:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
bn:
	jK = m.G1
	if jK == 0 {
		goto bo
	}
	b8 = b6
	b9 = c0
	ca = b7
	c8 = ah
	cb = c1
	cc = c2
	cd = c3
	ce = h
	cf = c
	cg = c4
	a5 = c5
	as = i
	a6 = c6
n:
	jL = m.G1
	if jL == 0 {
		goto bp
	}
	eY = c8
	eZ = f
bq:
	e0 = b8
	e1 = b9
	e2 = ca
	e3 = eY
	e4 = cb
	e5 = cc
	e6 = cd
	e7 = ce
	c9 = cf
	e8 = cg
	e9 = a5
	fa = eZ
	fb = as
	fc = a6
br:
	jN = m.G1
	if jN == 0 {
		goto bs
	}
	ci = e0
	R = e1
	cj = e2
	a7 = e3
	a8 = e4
	a9 = e5
	ba = e6
	bb = e7
	al = c9
	bc = e8
	bd = e9
	be = fa
	bf = fb
	bg = fc
k:
	jO = m.G1
	if jO == 0 {
		goto bt
	}
	dc = ci
	cl = cj
bu:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(bb == 15) != 0 {
		goto bv
	}
bw:
	jU = m.G1
	if jU == 0 {
		goto bx
	}
	fg = dc
	fh = R
	fi = cl
	fj = a7
	fk = a8
	fl = a9
	fm = ba
	fn = bb
	fo = al
	fp = bc
	fq = bd
	fr = be
	fs = bf
	ft = bg
by:
	jV = m.G1
	if jV == 0 {
		goto bz
	}
	dd = fg
bA:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(fn == 16) != 0 {
		goto bB
	}
bC:
	jZ = m.G1
	if jZ == 0 {
		goto bD
	}
	m.StepsLeft = b
	return
E:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 52
	fy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(F)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fI = *(*int32)(unsafe.Add(a, uint32(F)+40))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+44))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	S = fz
	I = fL
	bi = fA
	de = fB
	X = fC
	Y = fD
	Z = fF
	df = fE
	aa = fG
	ab = fH
	ac = fI
	at = fJ
	ad = fK
	goto F
a:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = y
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = x
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 52
	m.StepsLeft = b
	return
G:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ae = fS
	goto H
I:
	fU = m.G0
	dg = fU - 112
	m.G0 = dg
	am = base.B2i32(I == 0)
	af = dg
	goto J
K:
	if am != 0 {
		ci = S
		R = I
		cj = bi
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	if I&3 != 0 {
		ci = S
		R = I
		cj = bi
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if au&31 != 7 {
		ci = S
		R = I
		cj = au
		a7 = am
		a8 = X
		a9 = Y
		ba = Z
		bb = ae
		al = af
		bc = aa
		bd = ab
		be = ac
		bf = at
		bg = ad
		goto k
	}
	if au&8192 != 0 {
		goto bE
	}
	di = I + 12
	fW = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = di
	dk = fW
bF:
	av = au
	cm = dj
	ai = dk
	goto L
bE:
	dh = int32(uint32(au) >> 15)
	dj = dh
	dk = dh & 127
	goto bF
M:
	cn = 0
	fY = m.G1
	if fY == 2 {
		goto bG
	}
	bk = S
	an = ai
	co = cn
	dm = cn
bH:
	f7 = m.G1
	if f7 == 2 {
		goto bI
	}
	dn = cn
bJ:
	ge = m.G1
	if ge != 0 {
		goto bK
	}
	cp = base.B2i32(357913941 < uint32(an))
bL:
	gf = m.G1
	if gf == 0 {
		goto bM
	}
	cq = cp
bN:
	gg = m.G1
	do = 0
	if base.B2i32(gg == do)|base.B2i32(dn == do) != 0 {
		goto bO
	}
	dp = co
bP:
	gj = m.G1
	if gj == 0 {
		goto bQ
	}
o:
	gk = m.G1
	if gk == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		k = S
		l = I
		n = av
		o = cm
		p = X
		q = Y
		r = Z
		s = af
		t = aa
		u = ab
		v = ac
		w = ai
		x = ad
		y = 0
		goto a
	}
	bm = dq
	goto N
bG:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 16
	f2 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = f3
	an = f4
	co = f6
	dm = f5
	goto bH
bS:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = co
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	dq = 0
	goto p
bI:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	dn = gd
	goto bJ
bK:
	cp = dm
	goto bL
bM:
	if cp != 0 {
		goto o
	}
	cq = bk + 36
	goto bN
bO:
	m.StepsLeft = b - 1
	gh = Fn5554(m, an, 12)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bS
	}
	dp = gh
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(cq))) = dp
	*(*int32)(unsafe.Add(a, uint32(bk+32))) = an
	goto o
bR:
	dq = base.B2i32(uint32(an) < 357913942)
	goto p
O:
	if bm == 0 {
		fg = S
		fh = I
		fi = av
		fj = bm
		fk = X
		fl = Y
		fm = Z
		fn = ae
		fo = af
		fp = aa
		fq = ab
		fr = ac
		fs = ai
		ft = ad
		goto by
	}
	bn = base.B2i32(ai == 0)
	goto P
Q:
	if bn != 0 {
		e0 = S
		e1 = I
		e2 = av
		e3 = bn
		e4 = X
		e5 = Y
		e6 = Z
		e7 = ae
		c9 = af
		e8 = aa
		e9 = ab
		fa = ac
		fb = ai
		fc = ad
		goto br
	}
	dr = 0
	goto R
T:
	m.StepsLeft = b - 1
	du = Fn3937(m, g, f)
	a = m.M
	b = m.StepsLeft
	j = du
	cr = base.B2i32(du == 0)
	goto U
V:
	if cr != 0 {
		goto q
	}
	if j&3 != 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	gA = base.B2i32(dv&31 != 7)
	if dv&31 == 7 {
		ec = aw
		N = j
		ed = gA
		by = z
		bz = J
		bA = A
		ee = B
		aj = 0
		goto aD
	}
q:
	gB = *(*int32)(unsafe.Add(a, _consts[88]))
	bo = gB
	goto W
X:
	m.StepsLeft = b - 1
	gD = Fn7537(m, j, bo)
	a = m.M
	b = m.StepsLeft
	dw = 1
	gE = m.G1
	if gE == dw {
		k = d
		l = g
		n = aw
		o = j
		p = bo
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = dw
		goto a
	}
	bp = gD
	goto Y
Z:
	dx = base.B2i32(bp == 0)
	if bp == 0 {
		eR = d
		c0 = g
		eS = aw
		ah = j
		c1 = dx
		c2 = z
		c3 = J
		c4 = A
		c5 = B
		c6 = D
		goto bj
	}
	gG = *(*int32)(unsafe.Add(a, _consts[89]))
	ax = gG
	bq = dx
	goto aa
ab:
	dy = gH
	goto ac
ad:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 2) != 0 {
		goto bT
	}
	cs = ax
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
bW:
	br = cs
	goto ae
bT:
	m.StepsLeft = b - 1
	gJ = Fn9884(m, 16807695, 7)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		k = d
		l = g
		n = ax
		o = j
		p = bq
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 2
		goto a
	}
	cs = gJ
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[89])) = cs
	goto bW
af:
	gN = m.G1
	if gN == 2 {
		goto bX
	}
	bs = j
	ct = br
bY:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto bZ
	}
	dA = 0
b0:
	if base.B2i32(gU == 0)|base.B2i32(dA == 0) != 0 {
		goto b1
	}
	dB = bs
b2:
	g4 = m.G1
	if g4 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	he = m.G1
	if he == 1 {
		k = d
		l = g
		n = br
		o = j
		p = bq
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 3
		goto a
	}
	e = dD
	goto ag
bX:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 8
	gR = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(dz)))
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bs = gS
	ct = gT
	goto bY
b4:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bs
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ct
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	dD = 0
	goto r
bZ:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dA = g1
	goto b0
b1:
	m.StepsLeft = b - 1
	g2 = Fn10580(m, bs, ct, 2)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto b4
	}
	dB = g2
	goto b2
b3:
	dD = dB
	goto r
ah:
	hg = base.B2i32(e == 0)
	if e == 0 {
		bN = d
		bO = hg
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	dE = e & 3
	if dE != 0 {
		bN = d
		bO = dE
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	hh = base.B2i32(dF&31 != 7)
	if dF&31 != 7 {
		bN = d
		bO = hh
		aJ = j
		O = e
		aK = z
		aL = J
		aM = A
		aN = B
		aO = D
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, _consts[90]))
	ay = hi
	goto ai
aj:
	dG = hj
	goto ak
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 4) != 0 {
		goto b5
	}
	cu = ay
b6:
	hn = m.G1
	if hn == 0 {
		goto b7
	}
b8:
	ao = cu
	goto am
b5:
	m.StepsLeft = b - 1
	hl = Fn9884(m, 16862193, 11)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		k = d
		l = g
		n = ay
		o = j
		p = e
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 4
		goto a
	}
	cu = hl
	goto b6
b7:
	*(*int32)(unsafe.Add(a, _consts[90])) = cu
	goto b8
an:
	hp = m.G1
	if hp == 2 {
		goto b9
	}
	bt = j
	cv = ao
ca:
	hw = m.G1
	hx = m.G1
	if hx == 2 {
		goto cb
	}
	dI = 0
cc:
	if base.B2i32(hw == 0)|base.B2i32(dI == 0) != 0 {
		goto cd
	}
	dJ = bt
ce:
	hG = m.G1
	if hG == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hQ = m.G1
	if hQ == 1 {
		k = d
		l = g
		n = ao
		o = j
		p = e
		q = z
		r = J
		s = c
		t = A
		u = B
		v = f
		w = i
		x = D
		y = 5
		goto a
	}
	C = dL
	goto ao
b9:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(dH)))
	hv = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	bt = hu
	cv = hv
	goto ca
cg:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bt
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = cv
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 8
	dL = 0
	goto s
cb:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dI = hD
	goto cc
cd:
	m.StepsLeft = b - 1
	hE = Fn10580(m, bt, cv, 2)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cg
	}
	dJ = hE
	goto ce
cf:
	dL = dJ
	goto s
ap:
	hS = base.B2i32(C == 0)
	if C == 0 {
		bS = d
		bT = ao
		aQ = hS
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	dM = C & 3
	if dM != 0 {
		bS = d
		bT = ao
		aQ = dM
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	hT = base.B2i32(az&31 != 7)
	if az&31 != 7 {
		bS = d
		bT = az
		aQ = hT
		aR = e
		aS = z
		P = C
		aT = A
		aU = B
		aV = D
		goto i
	}
	if az&8192 != 0 {
		goto ch
	}
	hU = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cw = hU
ci:
	bu = base.B2i32(cw == 0)
	T = cw
	cx = 0
	goto aq
ch:
	cw = int32(uint32(az)>>15) & 127
	goto ci
ar:
	if bu != 0 {
		d6 = bu
		d7 = z
		d8 = A
		d9 = B
		ea = cx
		goto aA
	}
	dN = 0
	goto as
au:
	m.StepsLeft = b - 1
	V = Fn3937(m, C, U)
	a = m.M
	b = m.StepsLeft
	dQ = base.B2i32(V&255 == 14)
	if dQ == 0 {
		goto cj
	}
	dU = dQ
ck:
	aA = V
	cy = dU
	goto av
cj:
	hX = base.B2i32(V == 0)
	if V == 0 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = hX
		a1 = ap
		a2 = ag
		goto j
	}
	dR = V & 3
	if dR != 0 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = dR
		a1 = ap
		a2 = ag
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	dT = base.B2i32(dS&31 != 20)
	if dS&31 != 20 {
		bX = d
		Q = V
		aX = T
		aY = e
		bY = U
		aZ = C
		a0 = dT
		a1 = ap
		a2 = ag
		goto j
	}
	dU = dT
	goto ck
aw:
	m.StepsLeft = b - 1
	hZ = Fn9874(m, aA)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		k = d
		l = g
		n = aA
		o = T
		p = e
		q = U
		r = C
		s = c
		t = cy
		u = ap
		v = f
		w = i
		x = ag
		y = 6
		goto a
	}
	L = hZ
	goto ax
ay:
	h2 = *(*int32)(unsafe.Add(a, _consts[91]))
	dV = base.B2i32(h2 != L)
	if dV == 0 {
		aB = L
		aC = dV
		bw = 1
		goto l
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[92]))
	dW = base.B2i32(h3 != L)
	if dW == 0 {
		aB = L
		aC = dW
		bw = 2
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[93]))
	dX = base.B2i32(h4 != L)
	if dX == 0 {
		aB = L
		aC = dX
		bw = 4
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[94]))
	dY = base.B2i32(bv != L)
	if bv != L {
		eQ = d
		b2 = aA
		cT = T
		cU = e
		cV = U
		cW = C
		cX = dY
		cY = bv
		cZ = ag
		goto bd
	}
	aB = dY
	aC = bv
	bw = 8
l:
	dZ = bw | ag
	bx = U + 1
	d0 = base.B2i32(bx != T)
	if bx != T {
		dO = d0
		U = bx
		dP = aB
		ap = aC
		ag = dZ
		goto at
	}
	d1 = d0
	d2 = bx
	d3 = aB
	d4 = aC
	d5 = dZ
	goto az
aB:
	eb = T
	goto aC
aE:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if cz&8192 != 0 {
		goto cl
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	ef = h7
cm:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	cA = cz
	K = ef
	W = h8 + f*12
	goto aF
cl:
	ef = int32(uint32(cz)>>15) & 127
	goto cm
aG:
	eg = 0
	ia = m.G1
	if ia == 2 {
		goto cn
	}
	aD = W
	aE = K
	eh = eg
co:
	ij = m.G1
	if ij == 2 {
		goto cp
	}
	cC = eg
cq:
	iq = m.G1
	ir = m.G1
	if ir != 0 {
		goto cr
	}
	bB = base.B2i32(uint32(aE) < 536870912)
cs:
	if bB != 0 {
		goto ct
	}
	ei = 1
cu:
	if ei != 0 {
		goto cv
	}
cw:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cC == 1) != 0 {
		goto cx
	}
	el = bB
cy:
	iy = m.G1
	if iy == 0 {
		goto cz
	}
t:
	iJ = m.G1
	if iJ == 1 {
		k = d
		l = g
		n = cA
		o = N
		p = K
		q = by
		r = bz
		s = c
		t = bA
		u = W
		v = f
		w = i
		x = aj
		y = 7
		goto a
	}
	goto aH
cn:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 12
	ie = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(cB)))
	ih = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	aD = ig
	aE = ih
	eh = ii
	goto co
u:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = em
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aD
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bB
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	goto t
cp:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cC = ip
	goto cq
cr:
	bB = eh
	goto cs
ct:
	ei = iq
	goto cu
cv:
	is = m.G1
	ej = 0
	if base.B2i32(is == ej)|base.B2i32(cC == ej) != 0 {
		goto cA
	}
cB:
	iu = m.G1
	if iu == 0 {
		goto cC
	}
	goto cw
cA:
	m.StepsLeft = b - 1
	Fn11788(m)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		em = 0
		goto u
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = b - 1
	iw = Fn5554(m, aE, 8)
	a = m.M
	b = m.StepsLeft
	ek = 1
	ix = m.G1
	if ix == ek {
		em = ek
		goto u
	}
	el = iw
	goto cy
cz:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+8))) = uint8(iz)
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = el
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	goto t
aI:
	iL = base.B2i32(K == 0)
	if K == 0 {
		b8 = d
		b9 = g
		ca = iL
		c8 = N
		cb = K
		cc = by
		cd = bz
		ce = h
		cf = c
		cg = bA
		a5 = W
		as = i
		a6 = aj
		goto n
	}
	en = 0
	goto aJ
aL:
	m.StepsLeft = b - 1
	eq = Fn3937(m, N, aF)
	a = m.M
	b = m.StepsLeft
	E = eq
	bE = base.B2i32(eq&255 == 14)
	goto aM
aN:
	if bE != 0 {
		aq = bC
		ar = aF
		cH = bE
		goto m
	}
	iO = base.B2i32(E == 0)
	if E == 0 {
		cE = iO
		goto v
	}
	er = E & 3
	if er != 0 {
		cE = er
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	et = base.B2i32(es&31 == 20)
	if es&31 == 20 {
		aq = bC
		ar = aF
		cH = et
		goto m
	}
	cE = et
v:
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	if E == 0 {
		goto w
	}
	if E&3 != 0 {
		goto w
	}
	aG = E + 4
b:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bF == 0 {
		goto cD
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if iQ&8220 != 0 {
		goto cE
	}
	ew = bF
cF:
	ex = ew
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ex
	bG = c - -64
	bH = iP
	cG = cE
	goto aO
w:
	switch E {
	case 0:
		aG = 20116836
		goto b
	default:
	case 2:
		goto cH
	case 6:
		goto cI
	}
	if E&1 != 0 {
		goto cJ
	}
	eu = 20118364
cK:
	aG = eu
	goto b
cI:
	aG = 20116832
	goto b
cH:
	aG = 20116828
	goto b
cJ:
	eu = 20116764
	goto cK
cD:
	ex = 0
	goto cG
cE:
	ev = bF
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ev+20)))
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if iR&8220 != 0 {
		ev = cF
		goto cL
	}
	ew = cF
	goto cF
aP:
	m.StepsLeft = b - 1
	Fn4979(m, bH, 16966372, bG)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = bG
		l = g
		n = bH
		o = N
		p = K
		q = E
		r = cG
		s = c
		t = bD
		u = W
		v = f
		w = i
		x = aj
		y = 8
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	iW = *(*int32)(unsafe.Add(a, uint32(W+4)))
	ak = iW + ar<<3
	goto aT
aU:
	m.StepsLeft = b - 1
	iY = Fn9874(m, E)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		k = aq
		l = g
		n = ar
		o = N
		p = K
		q = E
		r = ak
		s = c
		t = bD
		u = W
		v = f
		w = i
		x = aj
		y = 9
		goto a
	}
	aH = iY
	goto aV
aW:
	bI = 0
	i1 = m.G0
	cI = i1 - 16
	if 174 < uint32(aH) {
		goto cM
	}
	aI = aH
cN:
	if aI == 0 {
		cM = bI
		goto x
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(i2) <= uint32(aI) {
		cM = bI
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cJ
	ey = cJ + 20
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+16))))
	if i3&1 == 0 {
		goto cO
	}
	cK = ey
cP:
	ez = int32(uint32(aI) >> 9)
	i5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(i5) <= uint32(ez) {
		bJ = bI
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(i6+ez<<2)))
	if cL == 0 {
		bJ = bI
		goto y
	}
	eA = cL + 20
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+16))))
	if i7&1 == 0 {
		goto cQ
	}
	eB = eA
cR:
	bJ = eB + aI&511<<3 + 8
y:
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cI + 12
	if bJ == 0 {
		goto cS
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	cM = i9
x:
	bK = cM
cT:
	eC = bK + 16
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if ja&32 != 0 {
		goto cU
	}
	bL = eC
cV:
	jc = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	bM = ar + 1
	eD = base.B2i32(K != bM)
	if K != bM {
		bC = aq
		aF = bM
		eo = eD
		ep = ak
		bD = bL
		goto aK
	}
	cN = bM
	cO = eD
	cP = bL
	goto aX
cM:
	aI = int32(uint32(aH) >> 4)
	goto cN
cO:
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	cK = i4
	goto cP
cQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = i8
	goto cR
cS:
	bK = 0
	goto cT
cU:
	jb = *(*int32)(unsafe.Add(a, uint32(eC)))
	bL = jb
	goto cV
aY:
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	if O == 0 {
		goto z
	}
	if O&3 != 0 {
		goto z
	}
	aP = O + 4
c:
	bP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bP == 0 {
		goto cW
	}
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if jg&8220 != 0 {
		goto cX
	}
	eG = bP
cY:
	eH = eG
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	bQ = c + 32
	bR = jf
	goto aZ
z:
	switch O {
	case 0:
		aP = 20116836
		goto c
	default:
	case 2:
		goto c0
	case 6:
		goto c1
	}
	if O&1 != 0 {
		goto c2
	}
	eE = 20118364
c3:
	aP = eE
	goto c
c1:
	aP = 20116832
	goto c
c0:
	aP = 20116828
	goto c
c2:
	eE = 20116764
	goto c3
cW:
	eH = 0
	goto cZ
cX:
	eF = bP
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(eF+20)))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if jh&8220 != 0 {
		eF = cQ
		goto c4
	}
	eG = cQ
	goto cY
a0:
	m.StepsLeft = b - 1
	Fn4979(m, bR, 16960396, bQ)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		k = bQ
		l = g
		n = bR
		o = aJ
		p = O
		q = aK
		r = aL
		s = c
		t = aM
		u = aN
		v = f
		w = i
		x = aO
		y = 10
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	if P == 0 {
		goto A
	}
	if P&3 != 0 {
		goto A
	}
	aW = P + 4
d:
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bU == 0 {
		goto c5
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if jn&8220 != 0 {
		goto c6
	}
	eK = bU
c7:
	eL = eK
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eL
	bV = c + 48
	bW = jm
	goto a4
A:
	switch P {
	case 0:
		aW = 20116836
		goto d
	default:
	case 2:
		goto c9
	case 6:
		goto da
	}
	if P&1 != 0 {
		goto db
	}
	eI = 20118364
dc:
	aW = eI
	goto d
da:
	aW = 20116832
	goto d
c9:
	aW = 20116828
	goto d
db:
	eI = 20116764
	goto dc
c5:
	eL = 0
	goto c8
c6:
	eJ = bU
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(eJ+20)))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	if jo&8220 != 0 {
		eJ = cR
		goto dd
	}
	eK = cR
	goto c7
a5:
	m.StepsLeft = b - 1
	Fn4979(m, bW, 16960396, bV)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = bV
		l = g
		n = bW
		o = aQ
		p = aR
		q = aS
		r = P
		s = c
		t = aT
		u = aU
		v = f
		w = i
		x = aV
		y = 11
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	jt = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		goto B
	}
	if Q&3 != 0 {
		goto B
	}
	a3 = Q + 4
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if bZ == 0 {
		goto de
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if ju&8220 != 0 {
		goto df
	}
	eO = bZ
dg:
	eP = eO
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eP
	b0 = c + 96
	b1 = jt
	goto a9
B:
	switch Q {
	case 0:
		a3 = 20116836
		goto e
	default:
	case 2:
		goto di
	case 6:
		goto dj
	}
	if Q&1 != 0 {
		goto dk
	}
	eM = 20118364
dl:
	a3 = eM
	goto e
dj:
	a3 = 20116832
	goto e
di:
	a3 = 20116828
	goto e
dk:
	eM = 20116764
	goto dl
de:
	eP = 0
	goto dh
df:
	eN = bZ
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(eN+20)))
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if jv&8220 != 0 {
		eN = cS
		goto dm
	}
	eO = cS
	goto dg
ba:
	m.StepsLeft = b - 1
	Fn4979(m, b1, 16966372, b0)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		k = b0
		l = g
		n = Q
		o = aX
		p = aY
		q = b1
		r = aZ
		s = c
		t = a0
		u = a1
		v = f
		w = i
		x = a2
		y = 12
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b2
	jA = *(*int32)(unsafe.Add(a, _consts[21]))
	b3 = jA
	b4 = c + 80
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4979(m, b3, 16998237, b4)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		k = b3
		l = b4
		n = b2
		o = cT
		p = cU
		q = cV
		r = cW
		s = c
		t = cX
		u = cY
		v = f
		w = i
		x = cZ
		y = 13
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	if ah == 0 {
		goto C
	}
	if ah&3 != 0 {
		goto C
	}
	a4 = ah + 4
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b5 == 0 {
		goto dn
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if jG&8220 != 0 {
		goto do
	}
	eV = b5
dp:
	eW = eV
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eW
	b6 = c + 16
	b7 = jF
	goto bl
C:
	switch ah {
	case 0:
		a4 = 20116836
		goto f
	default:
	case 2:
		goto dr
	case 6:
		goto ds
	}
	if ah&1 != 0 {
		goto dt
	}
	eT = 20118364
du:
	a4 = eT
	goto f
ds:
	a4 = 20116832
	goto f
dr:
	a4 = 20116828
	goto f
dt:
	eT = 20116764
	goto du
dn:
	eW = 0
	goto dq
do:
	eU = b5
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(eU+20)))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if jH&8220 != 0 {
		eU = c7
		goto dv
	}
	eV = c7
	goto dp
bm:
	m.StepsLeft = b - 1
	Fn4979(m, b7, 16968246, b6)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		k = b6
		l = c0
		n = b7
		o = ah
		p = c1
		q = c2
		r = c3
		s = c
		t = c4
		u = c5
		v = f
		w = i
		x = c6
		y = 14
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	jM = a6 & 255
	*(*uint8)(unsafe.Add(a, uint32(a5+8))) = uint8(jM)
	ch = f + 1
	eX = base.B2i32(as != ch)
	if as != ch {
		d = b8
		g = b9
		aw = ca
		ds = eX
		dt = cb
		z = cc
		J = cd
		h = ce
		c = cf
		A = cg
		B = a5
		f = ch
		i = as
		D = a6
		goto S
	}
	eY = eX
	eZ = ch
	goto bq
bs:
	m.G0 = c9 + 112
	m.StepsLeft = b
	return
bt:
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	if R == 0 {
		goto D
	}
	if R&3 != 0 {
		goto D
	}
	bh = R + 4
g:
	ck = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ck == 0 {
		goto dw
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if jQ&8220 != 0 {
		goto dx
	}
	ff = ck
dy:
	db = ff
dz:
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	dc = db
	cl = jP
	goto bu
D:
	switch R {
	case 0:
		bh = 20116836
		goto g
	default:
	case 2:
		goto dA
	case 6:
		goto dB
	}
	if R&1 != 0 {
		goto dC
	}
	fd = 20118364
dD:
	bh = fd
	goto g
dB:
	bh = 20116832
	goto g
dA:
	bh = 20116828
	goto g
dC:
	fd = 20116764
	goto dD
dw:
	db = 0
	goto dz
dx:
	fe = ck
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(fe+20)))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if jR&8220 != 0 {
		fe = da
		goto dE
	}
	ff = da
	goto dy
bv:
	m.StepsLeft = b - 1
	Fn4979(m, cl, 16960396, al)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		k = dc
		l = R
		n = cl
		o = a7
		p = a8
		q = a9
		r = ba
		s = al
		t = bc
		u = bd
		v = be
		w = bf
		x = bg
		y = 15
		goto a
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	jW = *(*int32)(unsafe.Add(a, _consts[95]))
	dd = jW
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4979(m, dd, 16779170, 0)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		k = dd
		l = fh
		n = fi
		o = fj
		p = fk
		q = fl
		r = fm
		s = fo
		t = fp
		u = fq
		v = fr
		w = fs
		x = ft
		y = 16
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
