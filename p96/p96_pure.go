package p96

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p86"
	"math"
	"unsafe"
)

func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, dF, dG, dH, dI, dJ, E, dK, dL, dM, dN, dO, dP, dQ, z, S int32
	var e, A, bV, q, bW, dR, dS, dT, dU, dV, dW, dX, g, dY, dZ, ar int32
	var c, as, d0, r, d1, d2, bX, at, au, d3, bY, a5, d4, d5, d6, d7 int32
	var d8, bZ, d9, ea, av, b0, eb, ec, ed, ee, ef, eg, eh, b1, ei, b2 int32
	var F, b3, ej, ek, el, b4, em, en, a6, eo, b5, ep, eq, er, es, et int32
	var eu, ev, b6, ew, ex, ey, b7, ez, b8, eA, eB, aw, eC, b9, eD, eE int32
	var eF, eG, eH, ca, eI, eJ, ax, cb, eK, a7, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, cc, eT, eU, a8, eV, cd, eW, eX, a9, eY, eZ, e0, e1, e2 int32
	var e3, ce, e4, e5, e6, cf, cg, e7, ay, e8, ch, e9, fa, ci, fb, fc int32
	var az, ba, fd, fe, ff, bb, bc, fg, aA, fh, fi, fj, fk, fl, aB, fm int32
	var fn, fo, fp, bd, cj, ck, be, fq, fr, fs, ft, fu, fv, fw, bf, fx int32
	var cl, fy, bg, aC, fz, fA, aD, fB, cm, cn, fC, fD, T, fE, fF, fG int32
	var bh, bi, fH, fI, co, fJ, cp, fK, cq, cr, cs, ct, fL, fM, fN, fO int32
	var fP, fQ, aE, fR, fS, fT, cu, fU, bj, fV, cv, C, fW, cw, fX, fY int32
	var cx, d, J, fZ, f0, cy, cz, f1, f, bk, K, s, f2, aF, bl, bm int32
	var f3, f4, f5, cA, f6, cB, cC, f7, cD, cE, f8, cF, U, cG, cH, V int32
	var f9, cI, W, cJ, cK, X, ga, bn, Y, cL, cM, Z, gb, cN, cO, t int32
	var u, D, gc, aG, bo, gd, cP, cQ, cR, cS, bp, bq, aH, L, N, aI int32
	var cT, ge, cU, cV, cW, aa, ab, gf, cX, gg, aJ, gh, gi, gj, gk, gl int32
	var br, gm, gn, gp, aK, bs, cY, gq, gr, gs, gt, gu, gv, gw, cZ, gx int32
	var gy, bt, gz, c0, c1, gA, gB, c2, gC, gD, gE, gF, gG, gH, gI, bu int32
	var gJ, gK, gL, c3, gM, B, gN, gO, v, h, c4, c5, gP, aL, aM, gQ int32
	var gR, gS, aN, gT, gU, x, gV, gW, gX, c6, gY, gZ, aO, g0, aP, g1 int32
	var c7, aQ, g2, bv, O, c8, c9, da, db, bw, dc, dd, de, bx, df, dg int32
	var g3, ac, dh, di, g4, by, g5, dj, bz, bA, dk, g6, ad, g7, g8, aR int32
	var g9, bB, w, ha, aS, hb, dl, P, hc, bC, aT, hd, he, hf, dm, G int32
	var bD, ae, hg, dn, bE, hh, aU, do, dp, af, aV, hi, Q, aW, hj, hk int32
	var hl, ag, hm, hn, y, ho, bF, hp, hq, hr, hs, ht, aX, hu, hv, hw int32
	var hx, aY, bG, dq, dr, hy, hz, hA, hB, hC, hD, hE, ds, hF, hG, hH int32
	var bH, bI, hI, dt, hJ, hK, du, hL, hM, hN, hO, hP, hQ, hR, aZ, hS int32
	var hT, hU, dv, hV, bJ, hW, hX, bK, hY, dw, bL, bM, dx, hZ, ah, h0 int32
	var h1, a0, h2, a1, ai, aj, ak, H, h3, h4, a2, h5, h6, h7, h8, h9 int32
	var ia, dy, ib, ic, bN, a3, id, ie, ig, ih, ii, ij, ik, bO, il, dz int32
	var im, in, bP, io, ip, dA, iq, dB, dC, ir, is, it, iu, iv, iw, dD int32
	var ix, iy, iz, iA, iB, al, am, R, an, ao, ap, iC, iD, iE, a4, bQ int32
	var bR, bS, bT, bU, iF, dE, iG, iH, i, j, k, l, n, o, p, iI int32
	var iJ, iK, iL, iM, iN, I, iO, iP, iQ int32
	_ = ip
	aq = 0
	dF = m.G1
	if dF == 2 {
		goto A
	}
	z = l0
	S = l1
	e = l2
	A = l3
	bV = aq
	q = aq
	bW = aq
B:
	dR = m.G1
	if dR == 2 {
		goto C
	}
	g = aq
D:
	dY = m.G1
	if dY == 0 {
		goto E
	}
	c = bV
	as = bW
F:
	d0 = m.G1
	if d0 == 0 {
		goto G
	}
	r = as
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	at = z
	au = S
J:
	d3 = m.G1
	bY = 0
	if base.B2i32(d3 == bY)|base.B2i32(g == bY) != 0 {
		goto K
	}
	b8 = at
L:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	aw = b8
N:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
	ay = aw
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	az = ay
	ba = au
R:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	ff = m.G1
	if ff == 0 {
		goto U
	}
	bb = az
	bc = ba
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	bj = bc
X:
	fV = m.G1
	if fV == 0 {
		goto Y
	}
Z:
	cv = bb
	C = bj
aa:
	fW = m.G1
	if fW == 0 {
		goto ab
	}
	d = cv
	J = A
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	f = C
	bk = J
	K = q
	s = r
ae:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
	bm = bk
ag:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 4) != 0 {
		goto ah
	}
ai:
	f5 = m.G1
	if f5 == 0 {
		goto aj
	}
	cA = bm
ak:
	f6 = m.G1
	if f6 == 0 {
		goto al
	}
	aa = e
	ab = cA
am:
	gf = m.G1
	if aa != 0 {
		goto an
	}
	cX = 1
ao:
	if cX != 0 {
		goto ap
	}
	aU = d
	do = f
	dp = aa
	af = ab
	aV = K
aq:
	hi = m.G1
	if hi == 0 {
		goto ar
	}
	Q = do
	aW = dp
as:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
	ag = aW
au:
	hm = m.G1
	if hm == 0 {
		goto av
	}
	y = aU
aw:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(g == 10) != 0 {
		goto ax
	}
	bJ = aV
ay:
	hW = m.G1
	if hW == 0 {
		goto az
	}
aA:
	a1 = y
	ai = Q
	aj = ag
	ak = af
	H = bJ
h:
	h3 = m.G1
	if h3 == 0 {
		goto aB
	}
	a2 = a1
aC:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 11) != 0 {
		goto aD
	}
aE:
	iB = m.G1
	if iB == 0 {
		goto aF
	}
	al = a2
	am = ai
	R = aj
	an = ak
	ao = H
	ap = s
i:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(g == 12) != 0 {
		goto aG
	}
aH:
	iE = m.G1
	if iE == 0 {
		goto aI
	}
	a4 = al
	bQ = am
	bR = R
	bS = an
	bT = ao
	bU = ap
l:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(g == 13) != 0 {
		goto aJ
	}
aK:
	iH = m.G1
	if iH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 28
	dJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	dL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	z = dK
	S = dQ
	e = dL
	A = dM
	bV = dN
	q = dP
	bW = dO
	goto B
a:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = p
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 28
	m.StepsLeft = b
	return 0
C:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	g = dX
	goto D
E:
	dZ = m.G0
	ar = dZ - 128
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ar + 16
	c = ar
	as = base.B2i32(z < 0)
	goto F
G:
	if as != 0 {
		a4 = z
		bQ = S
		bR = e
		bS = A
		bT = q
		bU = as
		goto l
	}
	r = base.B2i32(z == 0)
	goto H
I:
	if r != 0 {
		bb = z
		bc = S
		goto V
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d2
	bX = base.B2i32(z != 1)
	if z != 1 {
		a4 = z
		bQ = bX
		bR = e
		bS = A
		bT = q
		bU = r
		goto l
	}
	at = c + 124
	au = bX
	goto J
K:
	a5 = 0
	d4 = m.G1
	if d4 == 2 {
		goto aM
	}
	av = at
	b0 = a5
aN:
	eb = m.G1
	if eb == 2 {
		goto aO
	}
	b1 = a5
aP:
	ei = m.G1
	if ei == 0 {
		goto aQ
	}
	F = b0
	b3 = a5
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
aT:
	el = m.G1
	b4 = 0
	if base.B2i32(el == b4)|base.B2i32(b1 == b4) != 0 {
		goto aU
	}
	a6 = F
aV:
	eo = m.G1
	if eo == 0 {
		goto aW
	}
aX:
	b5 = a6
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ez = m.G1
	if ez == 1 {
		i = at
		j = au
		k = e
		l = A
		n = q
		o = r
		p = 0
		goto a
	}
	b8 = b7
	goto L
aM:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ea = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	av = d9
	b0 = ea
	goto aN
a0:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = av
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = F
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 8
	b7 = 0
	goto m
aO:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	b1 = eh
	goto aP
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	F = b2
	b3 = base.B2i32(b2 == 0)
	goto aR
aS:
	if b3 != 0 {
		goto n
	}
	if F&3 != 0 {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if ek&31 == 5 {
		b5 = F
		goto aY
	}
n:
	goto aT
aU:
	m.StepsLeft = b - 1
	em = Fn6063(m, F, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a0
	}
	a6 = em
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(av))) = a6
	goto aX
aZ:
	b7 = b5
	goto m
M:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aw = eB
	goto N
O:
	b9 = 0
	eD = m.G1
	if eD == 2 {
		goto a1
	}
	ax = aw
	cb = b9
a2:
	eK = m.G1
	if eK != 0 {
		goto a3
	}
	a7 = 0
a4:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto a5
	}
	cc = b9
a6:
	if base.B2i32(eL == 0)|base.B2i32(cc == 0) != 0 {
		goto a7
	}
	a8 = ax
a8:
	eV = m.G1
	if eV == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cg = 1
	e7 = m.G1
	if e7 == cg {
		i = aw
		j = au
		k = e
		l = A
		n = q
		o = r
		p = cg
		goto a
	}
	ay = cf
	goto P
ba:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ax
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a7
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	cf = 0
	goto o
a1:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 8
	eH = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ca)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ax = eI
	cb = eJ
	goto a2
a3:
	a7 = cb
	goto a4
a5:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cc = eS
	goto a6
a7:
	m.StepsLeft = b - 1
	eT = Fn3537(m, ax)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto ba
	}
	a8 = eT
	goto a8
a9:
	if a8 < 0 {
		a9 = a7
		goto p
	}
	cd = a8 & 16777215
	eW = *(*int32)(unsafe.Add(a, _consts[0]))
	if eW <= cd {
		a9 = 0
		goto p
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[1])))
	a9 = eX
p:
	cf = a9
	goto o
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e9 = base.B2i32(ch != 1)
	if ch != 1 {
		goto bb
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ay+71))))
	ci = fa & 1
	if ci == 0 {
		fb = *(*int32)(unsafe.Add(a, uint32(c)+124))
		cv = ci
		C = fb
		goto aa
	}
bb:
	fc = *(*int32)(unsafe.Add(a, _consts[2]))
	az = fc
	ba = e9
	goto R
S:
	m.StepsLeft = b - 1
	Fn3962(m, az, 16861545, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		i = az
		j = ba
		k = e
		l = A
		n = q
		o = r
		p = 2
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aA = 0
	fh = m.G1
	if fh == 2 {
		goto bc
	}
	bd = A
	cj = aA
	ck = aA
	be = aA
bd:
	fq = m.G1
	if fq == 2 {
		goto be
	}
	bf = aA
bf:
	fx = m.G1
	if fx == 0 {
		goto bg
	}
	bg = cj
	aC = ck
bh:
	fz = m.G1
	if fz == 0 {
		goto bi
	}
	aD = bd
bj:
	fB = m.G1
	cm = 0
	if base.B2i32(fB == cm)|base.B2i32(bf == cm) != 0 {
		goto bk
	}
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	T = aD
bn:
	fE = m.G1
	if fE == 0 {
		goto bo
	}
	bh = aC
	bi = be
bp:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(bf == 1) != 0 {
		goto bq
	}
	cp = T
br:
	fK = m.G1
	if fK == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fU = m.G1
	if fU == 1 {
		i = bb
		j = bc
		k = e
		l = A
		n = q
		o = r
		p = 3
		goto a
	}
	bj = cu
	goto X
bc:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aB)))
	fn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bd = fm
	cj = fp
	ck = fn
	be = fo
	goto bd
r:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = ct
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bg
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	cu = 0
	goto q
be:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bf = fw
	goto bf
bg:
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	fy = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	bg = cl
	aC = base.B2i32(fy == 1)
	goto bh
bi:
	if aC != 0 {
		T = bd
		goto bn
	}
	fA = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = fA
	goto bj
bk:
	cn = 0
	m.StepsLeft = b - 1
	Fn3962(m, aD, 16845251, cn)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		cq = aD
		cr = aC
		cs = be
		ct = cn
		goto r
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	fF = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	fG = Fn9825(m, T)
	a = m.M
	b = m.StepsLeft
	bh = fF
	bi = fG
	goto bp
bq:
	m.StepsLeft = b - 1
	fI = Fn7496(m, bh, T, bi, bg)
	a = m.M
	b = m.StepsLeft
	co = 1
	fJ = m.G1
	if fJ == co {
		cq = T
		cr = bh
		cs = bi
		ct = co
		goto r
	}
	cp = fI
	goto br
bs:
	cu = cp
	goto q
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bj
	goto Z
ab:
	cw = C + 16
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if fX&32 != 0 {
		goto bt
	}
	cx = cw
bu:
	d = cx
	J = base.B2i32(e == 0)
	goto ac
bt:
	fY = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = fY
	goto bu
ad:
	if J != 0 {
		al = d
		am = C
		R = e
		an = J
		ao = q
		ap = r
		goto i
	}
	if e&3 != 0 {
		al = d
		am = C
		R = e
		an = J
		ao = q
		ap = r
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f0&31 != 12 {
		al = d
		am = C
		R = e
		an = J
		ao = q
		ap = r
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = cy & -2
	f1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f = f1
	bk = cz
	K = cy
	s = cz
	goto ae
af:
	aF = bk
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 17199156 {
		cA = aF
		goto ak
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aF)+52))
	if bl != 0 {
		aF = bl
		goto bv
	}
	bm = bl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3988(m, s, 17199156)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		i = d
		j = f
		k = e
		l = bm
		n = K
		o = s
		p = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cB = e + 20
	cC = K & 1
	if cC == 0 {
		goto bw
	}
	cD = cB
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 17199448
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cD
	cE = 0
	if d&3 == cE {
		goto s
	}
	if f == 0 {
		goto s
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f8 == 0 {
		goto by
	}
	cF = 1
	U = f - cF
	cG = 0
	cH = base.B2i32(U != cG)
	V = d + cF
	if V&3 == cG {
		t = V
		u = U
		D = cH
		goto b
	}
	if U == 0 {
		t = V
		u = U
		D = cH
		goto b
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if f9 == 0 {
		L = V
		N = U
		goto c
	}
	cI = 2
	W = f - cI
	cJ = 0
	cK = base.B2i32(W != cJ)
	X = d + cI
	if X&3 == cJ {
		t = X
		u = W
		D = cK
		goto b
	}
	if W == 0 {
		t = X
		u = W
		D = cK
		goto b
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ga == 0 {
		L = X
		N = W
		goto c
	}
	bn = 3
	Y = f - bn
	cL = 0
	cM = base.B2i32(Y != cL)
	Z = d + bn
	if Z&bn == cL {
		t = Z
		u = Y
		D = cM
		goto b
	}
	if Y == 0 {
		t = Z
		u = Y
		D = cM
		goto b
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if gb == 0 {
		L = Z
		N = Y
		goto c
	}
	cN = 4
	cO = f - cN
	t = d + cN
	u = cO
	D = base.B2i32(cO != 0)
b:
	if D == 0 {
		goto t
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if gc == 0 {
		bq = t
		aH = u
		goto u
	}
	if uint32(u) < 4 {
		bq = t
		aH = u
		goto u
	}
	aG = t
	bo = u
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	cP = gd ^ 0
	cQ = -2139062144
	if (16843008-cP|cP)&cQ != cQ {
		L = aG
		N = bo
		goto c
	}
	cR = 4
	cS = aG + cR
	bp = bo - cR
	if 3 < uint32(bp) {
		aG = cS
		bo = bp
		goto bz
	}
	bq = cS
	aH = bp
u:
	if aH == 0 {
		goto t
	}
	L = bq
	N = aH
c:
	aI = L
	cT = N
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if 0 == ge {
		goto bB
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		aI = aI + cU
		cT = cV
		goto bA
	}
t:
	cW = 0
bC:
	aa = base.B2i32(cW == 0)
	ab = cC
	goto am
bw:
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = f7
	goto bx
s:
	t = d
	u = f
	D = base.B2i32(f != cE)
	goto b
by:
	L = d
	N = f
	goto c
bB:
	cW = aI
	goto bC
an:
	cX = gf
	goto ao
ap:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 5) != 0 {
		goto bD
	}
	B = K
bE:
	gN = m.G1
	if gN == 0 {
		goto bF
	}
	v = aa
bG:
	h = d
	c4 = f
	c5 = ab
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = m.G1
	if gP == 0 {
		goto bI
	}
	aL = c4
	aM = c5
bJ:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 6) != 0 {
		goto bK
	}
	aN = aL
bL:
	gT = m.G1
	if gT == 0 {
		goto bM
	}
	x = aM
bN:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 7) != 0 {
		goto bO
	}
	c6 = aN
bP:
	gY = m.G1
	if gY == 0 {
		goto bQ
	}
	bB = h
	w = c6
bR:
	ha = m.G1
	if ha == 0 {
		goto bS
	}
	bC = bB
	aT = x
bT:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 8) != 0 {
		goto bU
	}
	dm = w
bV:
	G = bC
	bD = dm
	ae = aT
v:
	hg = m.G1
	if hg == 0 {
		goto bW
	}
	bE = bD
bX:
	hh = m.G1
	if hh == 0 {
		a1 = G
		ai = bE
		aj = v
		ak = ae
		H = B
		goto h
	}
	aU = G
	do = bE
	dp = v
	af = ae
	aV = B
	goto aq
bD:
	aJ = 0
	gh = m.G1
	if gh == 2 {
		goto bY
	}
	aK = aJ
	bs = aJ
	cY = aJ
bZ:
	gq = m.G1
	if gq == 2 {
		goto b0
	}
	cZ = aJ
b1:
	gx = m.G1
	if gx == 0 {
		goto b2
	}
	bt = cY
b3:
	gz = m.G1
	c0 = 0
	if base.B2i32(gz == c0)|base.B2i32(cZ == c0) != 0 {
		goto b4
	}
	c2 = aK
b5:
	gC = m.G1
	if gC == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gM = m.G1
	if gM == 1 {
		i = d
		j = f
		k = aa
		l = ab
		n = K
		o = s
		p = 5
		goto a
	}
	B = c3
	goto bE
bY:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(br)))
	gn = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(br)+8))
	aK = gm
	bs = gn
	cY = gp
	goto bZ
b7:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = c1
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aK
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 12
	c3 = 0
	goto w
b0:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cZ = gw
	goto b1
b2:
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = gy
	goto b3
b4:
	c1 = 0
	m.StepsLeft = b - 1
	gA = Fn7521(m, bt, aK, bs, c1)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		goto b7
	}
	c2 = gA
	goto b5
b6:
	c3 = c2
	goto w
bF:
	gO = base.B2i32(f <= 0)
	if f <= 0 {
		a1 = d
		ai = f
		aj = gO
		ak = ab
		H = B
		goto h
	}
	v = d + f
	goto bG
bI:
	aL = c + 12
	aM = c + 4
	goto bJ
bK:
	m.StepsLeft = b - 1
	gR = Fn399(m, aL, h, aM)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		i = h
		j = aL
		k = v
		l = aM
		n = B
		o = s
		p = 6
		goto a
	}
	aN = gR
	goto bL
bM:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = gU
	goto bN
bO:
	m.StepsLeft = b - 1
	gW = Fn7534(m, B, x, aN)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		i = h
		j = aN
		k = v
		l = x
		n = B
		o = s
		p = 7
		goto a
	}
	c6 = gW
	goto bP
bQ:
	if h&3 == 0 {
		O = h
		goto d
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gZ == 0 {
		goto b8
	}
	aO = h + 1
	if aO&3 == 0 {
		O = aO
		goto d
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if g0 == 0 {
		ac = aO
		goto e
	}
	aP = h + 2
	if aP&3 == 0 {
		O = aP
		goto d
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if g1 == 0 {
		ac = aP
		goto e
	}
	c7 = 3
	aQ = h + c7
	if aQ&c7 == 0 {
		O = aQ
		goto d
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if g2 == 0 {
		ac = aQ
		goto e
	}
	bv = h + 4
	if bv&3 != 0 {
		ac = bv
		goto e
	}
	O = bv
d:
	c8 = O - 5
	c9 = O - 4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 4
	db = c8 + da
	bw = c9 + da
	dc = *(*int32)(unsafe.Add(a, uint32(bw)))
	dd = -2139062144
	if (16843008-dc|dc)&dd == dd {
		c8 = db
		c9 = bw
		goto b9
	}
	de = db
	bx = bw
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 1
	dg = de + df
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if g3 != 0 {
		de = dg
		bx = bx + df
		goto ca
	}
	ac = dg
e:
	dh = ac - h
cb:
	di = dh + h
	if c+16 != x {
		goto cc
	}
cd:
	bB = base.B2i32(uint32(di) < uint32(v))
	w = di
	goto bR
b8:
	dh = 0
	goto cb
cc:
	g4 = m.G0
	by = g4 - 16
	m.G0 = by
	if x == 0 {
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if g5 != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn9834(m, x)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = by + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	goto cd
ce:
	dj = *(*int32)(unsafe.Add(a, _consts[6]))
	if dj == 0 {
		goto cf
	}
	ad = dj
cg:
	if ad == 0 {
		aR = ad
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if g7 != 0 {
		aR = ad
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn4507(m, g8, x)
	a = m.M
	b = m.StepsLeft
	goto j
f:
	m.StepsLeft = b - 1
	g9 = Fn4417(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, g9, x)
	a = m.M
	b = m.StepsLeft
	goto j
cf:
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bz
	bA = 0
	if bz == bA {
		aR = bA
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	if dk == 0 {
		aR = bA
		goto f
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dk+12)))
	ad = g6
	goto cg
bS:
	if bB == 0 {
		goto ch
	}
	aS = w
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hb != 0 {
		P = aS
		goto cj
	}
	dl = aS + 1
	if uint32(dl) < uint32(v) {
		aS = dl
		goto ci
	}
	P = v
cj:
	hc = base.B2i32(uint32(P) <= uint32(w))
	if uint32(P) <= uint32(w) {
		G = P
		bD = w
		ae = hc
		goto v
	}
	bC = P
	aT = P - w
	goto bT
ch:
	G = w
	bD = w
	ae = x
	goto v
bU:
	m.StepsLeft = b - 1
	he = Fn7534(m, B, w, aT)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		i = bC
		j = w
		k = v
		l = aT
		n = B
		o = s
		p = 8
		goto a
	}
	dm = he
	goto bV
bW:
	dn = base.B2i32(uint32(G) < uint32(v))
	if uint32(G) < uint32(v) {
		h = G
		c4 = dn
		c5 = ae
		goto bH
	}
	bE = dn
	goto bX
ar:
	Q = c + 12
	aW = c + 4
	goto as
at:
	m.StepsLeft = b - 1
	hk = Fn399(m, Q, aU, aW)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		i = aU
		j = Q
		k = aW
		l = af
		n = aV
		o = s
		p = 9
		goto a
	}
	ag = hk
	goto au
av:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = hn
	goto aw
ax:
	bF = 0
	hp = m.G1
	if hp == 2 {
		goto ck
	}
	aY = y
	bG = ag
	dq = bF
	dr = bF
cl:
	hy = m.G1
	if hy == 2 {
		goto cm
	}
	ds = bF
cn:
	hF = m.G1
	if hF == 0 {
		goto co
	}
	bH = dq
	bI = dr
cp:
	hI = m.G1
	dt = 0
	if base.B2i32(hI == dt)|base.B2i32(ds == dt) != 0 {
		goto cq
	}
	du = aY
cr:
	hL = m.G1
	if hL == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hV = m.G1
	if hV == 1 {
		i = y
		j = Q
		k = ag
		l = af
		n = aV
		o = s
		p = 10
		goto a
	}
	bJ = dv
	goto ay
ck:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aX)))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = hu
	bG = hv
	dq = hx
	dr = hw
	goto cl
ct:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bH
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	dv = 0
	goto x
cm:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	ds = hE
	goto cn
co:
	hG = *(*int32)(unsafe.Add(a, _consts[9]))
	hH = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = hH
	bI = hG
	goto cp
cq:
	m.StepsLeft = b - 1
	hJ = Fn7496(m, bH, aY, bG, bI)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto ct
	}
	du = hJ
	goto cr
cs:
	dv = du
	goto x
az:
	if c+16 == y {
		a1 = y
		ai = Q
		aj = ag
		ak = af
		H = bJ
		goto h
	}
	hX = m.G0
	bK = hX - 16
	m.G0 = bK
	if y == 0 {
		goto k
	}
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	if hY != 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn9834(m, y)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = bK + 16
	goto aA
cu:
	dw = *(*int32)(unsafe.Add(a, _consts[6]))
	if dw == 0 {
		goto cv
	}
	ah = dw
cw:
	if ah == 0 {
		a0 = ah
		goto g
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if h0 != 0 {
		a0 = ah
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ah+328)))
	m.StepsLeft = b - 1
	Fn4507(m, h1, y)
	a = m.M
	b = m.StepsLeft
	goto k
g:
	m.StepsLeft = b - 1
	h2 = Fn4417(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, h2, y)
	a = m.M
	b = m.StepsLeft
	goto k
cv:
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bL
	bM = 0
	if bL == bM {
		a0 = bM
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	if dx == 0 {
		a0 = bM
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	ah = hZ
	goto cw
aB:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	a2 = h4
	goto aC
aD:
	h6 = m.G1
	if h6 == 2 {
		goto cx
	}
	bN = H
	a3 = a2
cy:
	id = m.G1
	if id == 2 {
		goto cz
	}
	bO = 0
cA:
	il = m.G1
	dz = 0
	if base.B2i32(il == dz)|base.B2i32(bO == dz) != 0 {
		goto cB
	}
	bP = a3
cC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(bO == 1) != 0 {
		goto cD
	}
y:
	iA = m.G1
	if iA == 1 {
		i = a2
		j = ai
		k = aj
		l = ak
		n = H
		o = s
		p = 11
		goto a
	}
	goto aE
cx:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 8
	ia = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(dy)))
	ic = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	bN = ib
	a3 = ic
	goto cy
z:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = dC
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bN
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dB
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 8
	goto y
cz:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	bO = ik
	goto cA
cB:
	m.StepsLeft = b - 1
	im = Fn3537(m, a3)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		dB = a3
		dC = 0
		goto z
	}
	bP = im
	goto cC
cD:
	m.StepsLeft = b - 1
	ip = Fn3566(m, bN, bP)
	a = m.M
	b = m.StepsLeft
	dA = 1
	iq = m.G1
	if iq == dA {
		dB = bP
		dC = dA
		goto z
	}
	goto y
aF:
	m.G0 = c + 128
	m.StepsLeft = b
	return H
aG:
	m.StepsLeft = b - 1
	Fn3989(m, R, 16870980)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		i = al
		j = am
		k = R
		l = an
		n = ao
		o = ap
		p = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dE = 1
	m.StepsLeft = b - 1
	Fn8570(m, a4, 0, dE)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == dE {
		i = a4
		j = bQ
		k = bR
		l = bS
		n = bT
		o = bU
		p = 13
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, i, bg, bh, bi, bj, bk, bl, b, c, K int32
	var av, u, aw, bm, bn, bo, bp, bq, br, bs, o, bt, bu, ax, bv, j int32
	var p, f, bw, ay, bx, az, by, aA, bz, bA, q, bB, L, bC, bD, aB int32
	var aC, v, bE, aD, bF, w, N, O, aE, bG, P, aF, Q, aG, R, bH int32
	var bI, r, bJ, bK, aH, bL, bM, S, bN, x, aI, bO, aJ, aK, bP, aL int32
	var T, y, bQ, aM, U, z, A, bR, bS, aN, bT, B, bU, V, W, X int32
	var bV, Y, Z, bW, h, C, aa, bX, aO, ab, bY, aP, ac, g, ad, bZ int32
	var b0, b1, ae, b2, af, b3, b4, D, aQ, b5, aR, b6, ag, ah, b7, E int32
	var F, ai, aS, b8, aj, aT, ak, aU, al, b9, ca, s, cb, cc, aV, cd int32
	var ce, am, cf, an, aW, ao, cg, aX, ch, ci, ap, cj, aY, aq, ck, aZ int32
	var ar, cl, as, a0, a1, k, a2, cm, cn, a3, co, cp, a4, cq, cr, a5 int32
	var a6, cs, ct, at, a7, cu, cv, au, cw, a8, e, cx, G, H, I, J int32
	var cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, a9, ba, n, cJ, cK, cL, cM int64
	t = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	b = l0
	c = l1
	K = l2
	av = t
	u = t
	aw = t
h:
	bm = m.G1
	if bm == 2 {
		goto i
	}
	o = t
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	j = K
	p = av
	f = aw
l:
	bw = m.G1
	if j != 0 {
		goto m
	}
	ay = 1
n:
	if ay != 0 {
		goto o
	}
	T = j
	y = p
p:
	bQ = m.G1
	if y != 0 {
		goto q
	}
	aM = 1
r:
	if aM == 0 {
		V = T
		W = y
		X = u
		goto c
	}
	U = T
	z = y
	A = u
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = U
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	V = B
	W = z
	X = A
c:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	h = V
	C = W
	aa = X
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	ac = h
	g = C
	ad = aa
z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ae = ac
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	D = ae
	aQ = ad
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	ag = D
	ah = aQ
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	ao = ag
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	ap = g
J:
	cj = m.G1
	if cj == 0 {
		e = ap
		goto a
	}
	aY = ao
	aq = ap
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	aZ = aY
	ar = aq
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	k = aZ
	a2 = ar
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	at = k
	a7 = a2
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	e = a7
a:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bg
	c = bl
	K = bh
	av = bi
	u = bj
	aw = bk
	goto h
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = J
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = d
	return 0
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	o = bs
	goto j
k:
	bu = m.G0
	ax = bu - 48
	m.G0 = ax
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = base.B2i32(K == 0)
	p = bv
	f = ax
	goto l
m:
	ay = bw
	goto n
o:
	bx = m.G1
	if p != 0 {
		goto U
	}
	az = 1
V:
	if az == 0 {
		L = j
		goto d
	}
	by = m.G1
	aA = 0
	if base.B2i32(by == aA)|base.B2i32(o == aA) != 0 {
		goto W
	}
	q = j
X:
	bB = m.G1
	if bB == 0 {
		goto Y
	}
	L = q
d:
	bC = m.G1
	if bC != 0 {
		goto Z
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aB = bD
aa:
	aC = L
	v = aB
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	T = aC
	y = v
	goto p
U:
	az = bx
	goto V
W:
	m.StepsLeft = d - 1
	bz = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		G = j
		H = p
		I = u
		J = 0
		goto b
	}
	q = bz
	goto X
Y:
	if q != 0 {
		L = q
		goto d
	}
	aC = q
	v = 0
	goto ab
Z:
	aB = p
	goto aa
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aD == bF {
		goto ad
	}
	x = aD
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	aI = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aI
	cH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = aJ + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = base.B2i32(bP == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	U = aL
	z = aK
	A = aI
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ad:
	w = b + 208
	N = b + 216
	O = b + 212
	aE = 0
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = bG - P
	if 1073741822 < aF {
		S = aE
		goto e
	}
	Q = 1
	aG = aF << (uint(Q) % 32)
	if uint32(aG) <= uint32(Q) {
		goto ag
	}
	R = aG
ah:
	if P != 0 {
		goto ai
	}
	m.StepsLeft = d - 1
	bI = Fn9833(m, R)
	a = m.M
	d = m.StepsLeft
	r = bI
aj:
	if r == 0 {
		S = aE
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r + (bJ - bK)
	aH = 1
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(O))) = r + (bL-bM)<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	S = aH
e:
	if S == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	x = bN
	goto ae
ag:
	R = Q
	goto ah
ai:
	m.StepsLeft = d - 1
	bH = Fn9836(m, P, R)
	a = m.M
	d = m.StepsLeft
	r = bH
	goto aj
q:
	aM = bQ
	goto r
t:
	m.StepsLeft = d - 1
	bS = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	aN = 1
	bT = m.G1
	if bT == aN {
		G = U
		H = z
		I = A
		J = aN
		goto b
	}
	B = bS
	goto u
v:
	if B != 0 {
		V = B
		W = z
		X = A
		goto c
	}
	e = 0
	goto a
w:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == Y {
		e = Y
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = Z
	C = Y
	aa = bW - 9
	goto x
y:
	switch aa {
	case 0:
		k = h
		a2 = C
		goto O
	default:
		at = h
		a7 = C
		goto Q
	case 5:
	}
	cI = *(*int64)(unsafe.Add(a, uint32(h)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = bY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	ac = aP
	g = ab
	ad = aO
	goto z
A:
	m.StepsLeft = d - 1
	b0 = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto b
	}
	ae = b0
	goto B
C:
	if ae == 0 {
		e = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b3 = base.B2i32(af == 0)
	if af == 0 {
		e = g
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	D = b4 - 9
	aQ = b3
	goto D
E:
	switch D {
	case 0, 5:
		aZ = D
		ar = g
		goto M
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = aR
	ah = base.B2i32(aR != b6)
	goto F
G:
	if ah == 0 {
		goto ak
	}
	an = ag
al:
	*(*int32)(unsafe.Add(a, uint32(an))) = 9
	aW = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aW
	ao = aW
	goto H
ak:
	E = b + 192
	F = b + 200
	ai = b + 196
	aS = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = b8 - aj
	if 1073741822 < aT {
		am = aS
		goto f
	}
	ak = 1
	aU = aT << (uint(ak) % 32)
	if uint32(aU) <= uint32(ak) {
		goto am
	}
	al = aU
an:
	if aj != 0 {
		goto ao
	}
	m.StepsLeft = d - 1
	ca = Fn9833(m, al)
	a = m.M
	d = m.StepsLeft
	s = ca
ap:
	if s == 0 {
		am = aS
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s + (cb - cc)
	aV = 1
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s + (cd-ce)<<(uint(aV)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	am = aV
f:
	if am == 0 {
		aY = F
		aq = g
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	an = cf
	goto al
am:
	al = ak
	goto an
ao:
	m.StepsLeft = d - 1
	b9 = Fn9836(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ap
I:
	aX = 1
	m.StepsLeft = d - 1
	ch = Fn707(m, b, c, aX, 0)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == aX {
		G = ao
		H = g
		I = ah
		J = 3
		goto b
	}
	ap = ch
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = aq
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 9
	m.StepsLeft = d - 1
	as = Fn9833(m, 1)
	a = m.M
	d = m.StepsLeft
	if as != 0 {
		a0 = 0
		*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(a0)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a9
		a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a1
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = a9
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
		ba = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = ar
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a3 = cn - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a3
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co - 12
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cJ
	cr = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5 + 40
	a6 = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs + a6
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(ct == 2)
	e = a6
	goto a
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	au = cv - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = au
	cw = *(*int32)(unsafe.Add(a, uint32(au)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	cL = *(*int64)(unsafe.Add(a, uint32(at)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16840237
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16823644
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = a8
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm, bn, b, c, J int32
	var aw, u, ax, bo, bp, bq, br, bs, bt, bu, o, bv, bw, ay, bx, j int32
	var p, f, by, az, bz, aA, bA, aB, bB, bC, q, bD, K, bE, bF, aC int32
	var aD, v, bG, aE, bH, w, L, N, aF, bI, O, aG, P, aH, Q, bJ int32
	var bK, r, bL, bM, aI, bN, bO, R, bP, x, aJ, bQ, aK, aL, bR, aM int32
	var S, y, bS, aN, T, z, A, bT, bU, aO, bV, B, bW, U, V, W int32
	var bX, X, Y, bY, h, C, Z, bZ, aP, aa, b0, aQ, ab, g, ac, b1 int32
	var b2, b3, ad, b4, aR, aS, ae, af, b5, aT, aU, b6, ag, ah, b7, D int32
	var E, ai, aV, b8, aj, aW, ak, aX, al, b9, ca, s, cb, cc, aY, cd int32
	var ce, am, cf, an, aZ, ao, cg, ap, ch, ci, aq, cj, a0, ar, ck, a1 int32
	var as, cl, at, a2, a3, k, a4, cm, cn, a5, co, cp, a6, cq, cr, a7 int32
	var a8, cs, ct, au, a9, cu, cv, av, cw, ba, e, cx, F, G, H, I int32
	var cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, bb, bc, n, cJ, cK, cL, cM int64
	t = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	b = l0
	c = l1
	J = l2
	aw = t
	u = t
	ax = t
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	o = t
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	j = J
	p = aw
	f = ax
l:
	by = m.G1
	if j != 0 {
		goto m
	}
	az = 1
n:
	if az != 0 {
		goto o
	}
	S = j
	y = p
p:
	bS = m.G1
	if y != 0 {
		goto q
	}
	aN = 1
r:
	if aN == 0 {
		U = S
		V = y
		W = u
		goto c
	}
	T = S
	z = y
	A = u
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = T
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	U = B
	V = z
	W = A
c:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	h = U
	C = V
	Z = W
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	ab = h
	g = C
	ac = Z
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ad = ab
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	ae = ad
	af = ac
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	ag = ae
	ah = af
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	ao = ag
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aq = g
J:
	cj = m.G1
	if cj == 0 {
		e = aq
		goto a
	}
	a0 = ao
	ar = aq
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	a1 = a0
	as = ar
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	k = a1
	a4 = as
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	au = k
	a9 = a4
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	e = a9
a:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bi
	c = bn
	J = bj
	aw = bk
	u = bl
	ax = bm
	goto h
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = d
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto j
k:
	bw = m.G0
	ay = bw - 48
	m.G0 = ay
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = base.B2i32(J == 0)
	p = bx
	f = ay
	goto l
m:
	az = by
	goto n
o:
	bz = m.G1
	if p != 0 {
		goto U
	}
	aA = 1
V:
	if aA == 0 {
		K = j
		goto d
	}
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(o == aB) != 0 {
		goto W
	}
	q = j
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	K = q
d:
	bE = m.G1
	if bE != 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = bF
aa:
	aD = K
	v = aC
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	S = aD
	y = v
	goto p
U:
	aA = bz
	goto V
W:
	m.StepsLeft = d - 1
	bB = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		F = j
		G = p
		H = u
		I = 0
		goto b
	}
	q = bB
	goto X
Y:
	if q != 0 {
		K = q
		goto d
	}
	aD = q
	v = 0
	goto ab
Z:
	aC = p
	goto aa
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aE == bH {
		goto ad
	}
	x = aE
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aJ
	cH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = aK + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = base.B2i32(bR == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	T = aM
	z = aL
	A = aJ
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ad:
	w = b + 208
	L = b + 216
	N = b + 212
	aF = 0
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = bI - O
	if 1073741822 < aG {
		R = aF
		goto e
	}
	P = 1
	aH = aG << (uint(P) % 32)
	if uint32(aH) <= uint32(P) {
		goto ag
	}
	Q = aH
ah:
	if O != 0 {
		goto ai
	}
	m.StepsLeft = d - 1
	bK = Fn9833(m, Q)
	a = m.M
	d = m.StepsLeft
	r = bK
aj:
	if r == 0 {
		R = aF
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(L))) = r + (bL - bM)
	aI = 1
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r + (bN-bO)<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	R = aI
e:
	if R == 0 {
		goto af
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	x = bP
	goto ae
ag:
	Q = P
	goto ah
ai:
	m.StepsLeft = d - 1
	bJ = Fn9836(m, O, Q)
	a = m.M
	d = m.StepsLeft
	r = bJ
	goto aj
q:
	aN = bS
	goto r
t:
	m.StepsLeft = d - 1
	bU = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		F = T
		G = z
		H = A
		I = aO
		goto b
	}
	B = bU
	goto u
v:
	if B != 0 {
		U = B
		V = z
		W = A
		goto c
	}
	e = 0
	goto a
w:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Y == X {
		e = X
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Y
	C = X
	Z = bY - 9
	goto x
y:
	switch Z {
	case 0:
		k = h
		a4 = C
		goto O
	default:
		au = h
		a9 = C
		goto Q
	case 7:
	}
	cI = *(*int64)(unsafe.Add(a, uint32(h)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	ab = aQ
	g = aa
	ac = aP
	goto z
A:
	m.StepsLeft = d - 1
	b2 = Fn968(m, b)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		F = ab
		G = g
		H = ac
		I = 2
		goto b
	}
	ad = b2
	goto B
C:
	if ad == 0 {
		e = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR == 0 {
		e = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = aS
	af = base.B2i32(17 < uint32(aS))
	goto D
E:
	if af == 0 {
		goto ak
	}
al:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = aU
	ah = base.B2i32(aU != b6)
	goto F
ak:
	aT = int32(1) << (uint(ae) % 32) & 197120
	if aT != 0 {
		a1 = aT
		as = g
		goto M
	}
	goto al
G:
	if ah == 0 {
		goto am
	}
	an = ag
an:
	*(*int32)(unsafe.Add(a, uint32(an))) = 13
	aZ = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	ao = aZ
	goto H
am:
	D = b + 192
	E = b + 200
	ai = b + 196
	aV = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = b8 - aj
	if 1073741822 < aW {
		am = aV
		goto f
	}
	ak = 1
	aX = aW << (uint(ak) % 32)
	if uint32(aX) <= uint32(ak) {
		goto ao
	}
	al = aX
ap:
	if aj != 0 {
		goto aq
	}
	m.StepsLeft = d - 1
	ca = Fn9833(m, al)
	a = m.M
	d = m.StepsLeft
	s = ca
ar:
	if s == 0 {
		am = aV
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s + (cb - cc)
	aY = 1
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s + (cd-ce)<<(uint(aY)%32)
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	am = aY
f:
	if am == 0 {
		a0 = E
		ar = g
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	an = cf
	goto an
ao:
	al = ak
	goto ap
aq:
	m.StepsLeft = d - 1
	b9 = Fn9836(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ar
I:
	ap = 1
	m.StepsLeft = d - 1
	ch = Fn707(m, b, c, ap, ap)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == ap {
		F = ao
		G = g
		H = ah
		I = 3
		goto b
	}
	aq = ch
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = ar
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 13
	m.StepsLeft = d - 1
	at = Fn9833(m, 1)
	a = m.M
	d = m.StepsLeft
	if at != 0 {
		a2 = 0
		*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(a2)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		bb = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bb
		a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = bb
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
		bc = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = as
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a5 = cn - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co - 12
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cJ
	cr = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7 + 40
	a8 = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs + a8
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(ct == 2)
	e = a8
	goto a
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	av = cv - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = av
	cw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+24))
	cL = *(*int64)(unsafe.Add(a, uint32(au)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16860412
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16780590
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn1353(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dU, dV, dW, dX, dY, I, dZ, d0, d1, d2, d3, c, bR, bS, v int32
	var bT, d4, d5, d6, d7, d8, d9, ea, d, eb, ec, bU, bV, al, am, w int32
	var ed, bW, ee, bX, J, ef, eg, eh, ei, ej, K, ek, el, em, en, eo int32
	var an, bY, bZ, b0, b1, ep, eq, er, es, et, eu, ev, ao, ew, ex, b2 int32
	var b3, b4, aV, ey, ez, L, N, O, ap, eA, b5, aq, eB, b6, eC, eD int32
	var P, eE, b7, x, b8, eF, b9, ar, eG, eH, ca, eI, y, eJ, aW, eK int32
	var cb, eL, eM, aX, eN, eO, cc, eP, aY, aZ, a0, a1, eQ, eR, eS, eT int32
	var eU, eV, Q, eW, eX, eY, cd, eZ, o, e0, ce, e1, e2, cf, a2, e3 int32
	var e4, as, e5, e6, cg, a3, ch, e7, ci, a4, e8, at, p, e9, fa, fb int32
	var a5, cj, fc, au, l, fd, fe, av, ff, ck, fg, fh, fi, fj, fk, cl int32
	var fl, fm, r, z, fn, fo, fp, fq, fr, fs, ft, cm, fu, cn, fv, fw int32
	var co, fx, fy, fz, fA, fB, fC, fD, fE, cp, fF, fG, fH, cq, cr, fI int32
	var cs, fJ, fK, ct, cu, aw, fL, s, fM, fN, fO, cv, fP, fQ, ax, fR int32
	var fS, ay, fT, fU, fV, fW, az, fX, fY, fZ, aA, cw, cx, cy, a6, a7 int32
	var f0, R, f1, f2, f3, f4, f5, S, f6, f7, f8, f9, ga, aB, cz, cA int32
	var cB, cC, gb, gc, gd, ge, gf, gg, gh, aC, gi, gj, cD, cE, cF, a8 int32
	var gk, gl, T, U, V, aD, gm, cG, aE, gn, cH, gp, gq, W, gr, cI int32
	var A, cJ, gs, cK, aF, gt, gu, cL, gv, B, gw, a9, gx, cM, gy, gz int32
	var ba, gA, gB, cN, gC, bb, bc, bd, be, gD, gE, gF, gG, gH, gI, X int32
	var gJ, gK, gL, cO, gM, k, gN, cP, gO, cQ, cR, gP, bf, cS, Y, gQ int32
	var cT, cU, bg, gR, gS, gT, bh, cV, gU, cW, cX, gV, bi, gW, cY, cZ int32
	var c0, c1, bj, aG, bk, aH, gX, bl, gY, aI, bm, gZ, bn, g0, g1, g2 int32
	var g3, g4, c2, g5, g6, Z, c3, g7, g8, g9, ha, hb, hc, hd, bo, he int32
	var hf, c4, aa, c5, hg, hh, c6, hi, hj, hk, hl, bp, hm, c7, hn, ho int32
	var c8, c9, hp, hq, hr, hs, ht, hu, da, hv, hw, hx, hy, hz, C, bq int32
	var br, bs, hA, ab, hB, hC, hD, hE, hF, ac, hG, hH, hI, hJ, hK, aJ int32
	var db, dc, dd, de, hL, hM, hN, hO, hP, hQ, hR, aK, hS, hT, df, dg int32
	var dh, bt, hU, hV, ad, ae, af, aL, hW, di, aM, hX, dj, hY, hZ, ag int32
	var h0, dk, D, dl, h1, dm, aN, h2, h3, dn, h4, E, h5, bu, h6, do int32
	var h7, h8, bv, h9, ia, dp, ib, bw, bx, by, bz, ic, id, ie, ig, ih int32
	var ii, ah, ij, ik, il, dq, im, q, in, dr, io, ip, ds, t, bA, aO int32
	var dt, iq, bB, du, ir, ai, bC, is, it, iu, bD, dv, iv, iw, dw, ix int32
	var u, aP, n, aQ, iy, aR, iz, iA, iB, iC, iD, bE, iE, iF, iG, j int32
	var dx, dy, iH, iI, iJ, iK, iL, iM, iN, dz, iO, dA, aS, bF, dB, iP int32
	var dC, dD, bG, aT, iQ, dE, bH, iR, dF, iS, iT, bI, iU, iV, iW, iX int32
	var dG, dH, F, bJ, iY, dI, iZ, bK, dJ, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, bL, i9, ja, jb, aj, jc, bM, jd, dK, bN, bO, je, bP, bQ int32
	var jf, dL, G, dM, jg, jh, ji, jj, dN, dO, dP, dQ, aU, dR, jk, dS int32
	var jl, jm, dT, jn, jo, e, f, g, h, i, jp, jq, jr, js, jt, ju int32
	var ak, jv, jw, jx int32
	H = 0
	dU = m.G1
	if dU == 2 {
		goto s
	}
	c = l0
	bR = H
	bS = H
	v = H
	bT = H
t:
	d4 = m.G1
	if d4 == 2 {
		goto u
	}
	d = H
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	al = bR
	am = bS
	w = bT
x:
	ed = m.G1
	if al != 0 {
		goto y
	}
	bW = 1
z:
	if bW != 0 {
		goto A
	}
	a2 = am
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	as = al
D:
	e5 = m.G1
	if e5 == 0 {
		goto E
	}
	at = as
	p = a2
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	au = at
	l = v
H:
	fd = m.G1
	if fd == 0 {
		goto I
	}
	av = au
J:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	cs = p
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	ct = cs
N:
	cu = av
	aw = ct
O:
	fL = m.G1
	if fL != 0 {
		goto P
	}
	s = w + 12
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	cv = aw
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ax = cv
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	ay = ax
W:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	az = ay
aa:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	cx = s
	cy = az
ae:
	a6 = cx
	a7 = cy
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	k = a7
ah:
	gN = m.G1
	if gN == 0 {
		goto ai
	}
	cS = a6
	Y = k
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bg = cS
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	cZ = bg
	c0 = Y
	c1 = l
ap:
	bj = c
	aG = cZ
	bk = c0
	aH = c1
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	aI = bj
	bm = bk
ar:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
at:
	hz = m.G1
	if hz == 0 {
		goto au
	}
	C = aI
	bq = aG
	br = bm
	bs = aH
av:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	q = br
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	t = C
	bA = bq
	aO = q
	dt = bs
az:
	iq = m.G1
	if iq == 0 {
		goto aA
	}
	ai = bA
	bC = dt
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	u = t
	aP = ai
	n = aO
	aQ = bC
j:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	bM = aQ
aG:
	jd = m.G1
	if jd == 0 {
		goto aH
	}
	bN = aP
	bO = bM
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	G = bN
	dM = bO
aK:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = 16384
	if dN <= G {
		goto aO
	}
	dO = G
aP:
	dP = jj
	dQ = dO
aQ:
	aU = dP
	dR = dQ
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
b:
	jo = m.G1
	if jo == 0 {
		goto aT
	}
aU:
	m.StepsLeft = b
	return
s:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = dZ
	bR = d0
	bS = d3
	v = d1
	bT = d2
	goto t
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = i
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = w
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	m.StepsLeft = b
	return
u:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	d = ea
	goto v
w:
	ec = m.G0
	bU = ec - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = base.B2i32(bV != 2)
	am = bV
	w = bU
	goto x
y:
	bW = ed
	goto z
A:
	ee = m.G1
	bX = 0
	if base.B2i32(ee == bX)|base.B2i32(d == bX) != 0 {
		goto aV
	}
	o = am
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	a2 = o
	goto B
aV:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	an = 1024
	bY = J
	bZ = J
	b0 = J
	b1 = J
aZ:
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	ao = J
a1:
	ew = m.G1
	if ew == 0 {
		goto a2
	}
	L = bY
	N = bZ
	O = b0
	ap = b1
a3:
	eA = m.G1
	if eA == 0 {
		goto a4
	}
	aq = an
a5:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(ao == b6) != 0 {
		goto a6
	}
	P = L
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	x = aq
	b8 = P
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	ar = b8
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ao == 1) != 0 {
		goto bc
	}
	y = ar
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	aW = N
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto bg
	}
	aX = x
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
bj:
	cc = y
bk:
	eP = m.G1
	if eP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = al
		g = am
		h = v
		i = 0
		goto a
	}
	o = cd
	goto aW
aY:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	en = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = ek
	bY = eo
	bZ = el
	b0 = em
	b1 = en
	goto aZ
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a1
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ap
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	cd = 0
	goto k
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ao = ev
	goto a1
a2:
	ex = m.G0
	b2 = ex - 16
	m.G0 = b2
	b3 = an + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto bm
	}
	aV = b4
bn:
	m.StepsLeft = b - 1
	ey = Fn4548(m, aV)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[4]))
	L = base.B2i32(ey == 0)
	N = aV
	O = b2
	ap = ez
	goto a3
bm:
	aV = b3
	goto bn
a4:
	if L != 0 {
		x = an
		b8 = L
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b5
	aq = b5
	goto a5
a6:
	m.StepsLeft = b - 1
	eC = Fn4431(m, aq, ap, 5, N)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = aq
		aZ = L
		a0 = N
		a1 = 0
		goto f
	}
	P = eC
	goto a7
a8:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(P+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = b7
	cc = P
	goto bk
ba:
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b9
	ar = b9
	goto bb
bc:
	m.StepsLeft = b - 1
	eH = Fn4431(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eI = m.G1
	if eI == ca {
		aY = x
		aZ = ar
		a0 = N
		a1 = ca
		goto f
	}
	y = eH
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aW = y + 16
	goto bf
bg:
	cb = 1
	m.StepsLeft = b - 1
	eL = Fn4586(m, x, cb)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == cb {
		aY = x
		aZ = y
		a0 = aW
		a1 = 2
		goto f
	}
	aX = eL
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(eO)
	goto bj
bl:
	m.G0 = O + 16
	cd = cc
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	ce = o + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if e1&32 != 0 {
		goto bo
	}
	cf = ce
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
l:
	goto b
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = e2
	goto bp
C:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = e4 & 16
	goto D
E:
	if as != 0 {
		u = c
		aP = as
		n = a2
		aQ = v
		goto j
	}
	e6 = m.G0
	cg = 16
	a3 = e6 - cg
	m.G0 = a3
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ch
	e7 = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	ci = Fn8557(m, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + cg
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = base.B2i32(base.B2i32(ci != 0) == 0)
	if base.B2i32(ci != 0) == 0 {
		u = c
		aP = e8
		n = a4
		aQ = v
		goto j
	}
	at = base.B2i32(a4 == 2)
	p = a4
	goto F
G:
	if at != 0 {
		C = c
		bq = at
		br = p
		bs = v
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = fa - fb
	cj = base.B2i32(a5 < 16384)
	if a5 < 16384 {
		t = c
		bA = a5
		aO = p
		dt = cj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = fc & 32
	l = cj
	goto H
I:
	if au != 0 {
		cu = au
		aw = p
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, _consts[4]))
	av = fe
	goto J
K:
	ck = 0
	fg = m.G1
	if fg == 2 {
		goto bq
	}
	r = p
	z = av
br:
	fn = m.G1
	if fn == 2 {
		goto bs
	}
	cm = ck
bt:
	fu = m.G1
	if fu != 0 {
		goto bu
	}
	cn = base.B2i32(r == 0)
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
bx:
	fw = m.G1
	co = 0
	if base.B2i32(fw == co)|base.B2i32(cm == co) != 0 {
		goto by
	}
c:
	fy = m.G1
	if fy == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cr = 1
	fI = m.G1
	if fI == cr {
		e = c
		f = av
		g = p
		h = l
		i = cr
		goto a
	}
	cs = cq
	goto L
bq:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(cl)))
	fm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	r = fl
	z = fm
	goto br
bA:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = r
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = z
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cq = 0
	goto m
bs:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cm = ft
	goto bt
bu:
	cn = ck
	goto bv
bw:
	if cn != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = z
	if z == 0 {
		goto c
	}
	if z&3 != 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4436(m, r, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bA
	}
	goto c
bz:
	cq = r
	goto m
M:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = fK
	goto N
P:
	s = cu
	goto Q
R:
	m.StepsLeft = b - 1
	fN = Fn4117(m, 371, aw, s)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = s
		g = aw
		h = l
		i = 2
		goto a
	}
	cv = fN
	goto S
T:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = fQ & 32
	goto U
V:
	if ax != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ay = fS
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	a6 = s
	a7 = ax
	goto af
X:
	m.StepsLeft = b - 1
	Fn7533(m, ay)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = s
		g = ay
		h = l
		i = 3
		goto a
	}
	goto Y
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = fW
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7530(m, az, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = az
		h = l
		i = 4
		goto a
	}
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = base.B2i32(aA != 2)
	if aA != 2 {
		cS = cw
		Y = aA
		goto aj
	}
	cx = cw
	cy = aA
	goto ae
ag:
	R = 0
	f1 = m.G1
	if f1 == 2 {
		goto bB
	}
	aB = 16384
	cz = R
	cA = R
	cB = R
	cC = R
bC:
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aC = R
bE:
	gi = m.G1
	if gi == 0 {
		goto bF
	}
	T = cz
	U = cA
	V = cB
	aD = cC
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	aE = aB
bI:
	gn = m.G1
	cH = 0
	if base.B2i32(gn == cH)|base.B2i32(aC == cH) != 0 {
		goto bJ
	}
	W = T
bK:
	gr = m.G1
	if gr == 0 {
		goto bL
	}
	A = aE
	cJ = W
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aF = cJ
bO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aC == 1) != 0 {
		goto bP
	}
	B = aF
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	a9 = U
bS:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aC == 2) != 0 {
		goto bT
	}
	ba = A
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cN = B
bX:
	gC = m.G1
	if gC == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		e = c
		f = a6
		g = a7
		h = l
		i = 5
		goto a
	}
	k = cO
	goto ah
bB:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 20
	f5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aB = f6
	cz = ga
	cA = f7
	cB = f8
	cC = f9
	goto bC
g:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = be
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aD
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cO = 0
	goto n
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aC = gh
	goto bE
bF:
	gj = m.G0
	cD = gj - 16
	m.G0 = cD
	cE = aB + 17
	cF = 24
	if uint32(cF) < uint32(cE) {
		goto bZ
	}
	a8 = cF
b0:
	m.StepsLeft = b - 1
	gk = Fn4548(m, a8)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[4]))
	T = base.B2i32(gk == 0)
	U = a8
	V = cD
	aD = gl
	goto bG
bZ:
	a8 = cE
	goto b0
bH:
	if T != 0 {
		A = aB
		cJ = T
		goto bM
	}
	cG = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cG
	aE = cG
	goto bI
bJ:
	m.StepsLeft = b - 1
	gp = Fn4431(m, aE, aD, 5, U)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bb = aE
		bc = T
		bd = U
		be = 0
		goto g
	}
	W = gp
	goto bK
bL:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cI
	cN = W
	goto bX
bN:
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cK
	aF = cK
	goto bO
bP:
	m.StepsLeft = b - 1
	gu = Fn4431(m, aF, aD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gv = m.G1
	if gv == cL {
		bb = A
		bc = aF
		bd = U
		be = cL
		goto g
	}
	B = gu
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	a9 = B + 16
	goto bS
bT:
	cM = 1
	m.StepsLeft = b - 1
	gy = Fn4586(m, A, cM)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cM {
		bb = A
		bc = B
		bd = a9
		be = 2
		goto g
	}
	ba = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gB)
	goto bW
bY:
	m.G0 = V + 16
	cO = cN
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cP = k + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cQ = 0
	cR = base.B2i32(gO&32 == cQ)
	if cR == cQ {
		goto b1
	}
	bf = cP
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	if k == 0 {
		goto o
	}
	if k&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
o:
	bj = k
	aG = bf
	bk = k
	aH = cR
	goto i
b1:
	gP = *(*int32)(unsafe.Add(a, uint32(cP)))
	bf = gP
	goto b2
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cU = base.B2i32(cT == 16384)
	if cT == 16384 {
		bj = c
		aG = cU
		bk = Y
		aH = l
		goto i
	}
	bg = cU
	goto al
am:
	m.StepsLeft = b - 1
	Fn7578(m, Y, 16384)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = c
		f = bg
		g = Y
		h = l
		i = 6
		goto a
	}
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = bh + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	cW = 0
	cX = base.B2i32(gU&32 == cW)
	if cX == cW {
		goto b3
	}
	bi = cV
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	gW = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	cY = bi + gW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = bi
	c0 = cY
	c1 = cX
	goto ap
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(cV)))
	bi = gV
	goto b4
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gY = base.B2i32(bl == 0)
	if bl == 0 {
		goto b
	}
	aI = bl
	bm = gY
	goto ar
as:
	bn = 0
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	Z = aI
	c3 = bn
b6:
	g7 = m.G1
	if g7 == 2 {
		goto b7
	}
	bo = bn
b8:
	he = m.G1
	if he == 0 {
		goto b9
	}
	aa = c3
	c5 = bn
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
cc:
	hh = m.G1
	c6 = 0
	if base.B2i32(hh == c6)|base.B2i32(bo == c6) != 0 {
		goto cd
	}
ce:
	hj = m.G1
	if hj == 0 {
		goto cf
	}
cg:
	hk = m.G1
	if hk == 0 {
		goto ch
	}
	bp = aa
ci:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bo == 1) != 0 {
		goto cj
	}
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 1 {
		e = aI
		f = aG
		g = bm
		h = aH
		i = 7
		goto a
	}
	goto at
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	Z = g5
	c3 = g6
	goto b6
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = c9
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(da))) = Z
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	goto cm
b7:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bo = hd
	goto b8
b9:
	hf = m.G0
	c4 = hf - 16
	m.G0 = c4
	aa = c4
	c5 = base.B2i32(4294967287 < uint32(Z-9))
	goto ca
cb:
	if c5 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, aa)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c8 = aa
		c9 = 0
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hl = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	bp = hl
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4111(m, bp, Z)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hn = m.G1
	if hn == c7 {
		c8 = bp
		c9 = c7
		goto p
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ab = 0
	hB = m.G1
	if hB == 2 {
		goto cn
	}
	aJ = 16384
	db = ab
	dc = ab
	dd = ab
	de = ab
co:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	aK = ab
cq:
	hS = m.G1
	if hS == 0 {
		goto cr
	}
	ad = db
	ae = dc
	af = dd
	aL = de
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
	aM = aJ
cu:
	hX = m.G1
	dj = 0
	if base.B2i32(hX == dj)|base.B2i32(aK == dj) != 0 {
		goto cv
	}
	ag = ad
cw:
	h0 = m.G1
	if h0 == 0 {
		goto cx
	}
	D = aM
	dl = ag
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
	aN = dl
cA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aK == 1) != 0 {
		goto cB
	}
	E = aN
cC:
	h5 = m.G1
	if h5 == 0 {
		goto cD
	}
	bu = ae
cE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aK == 2) != 0 {
		goto cF
	}
	bv = D
cG:
	h9 = m.G1
	if h9 == 0 {
		goto cH
	}
cI:
	dp = E
cJ:
	ib = m.G1
	if ib == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	im = m.G1
	if im == 1 {
		e = C
		f = bq
		g = br
		h = bs
		i = 8
		goto a
	}
	q = dq
	goto ax
cn:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 20
	hF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aJ = hG
	db = hK
	dc = hH
	dd = hI
	de = hJ
	goto co
h:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bz
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aL
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	dq = 0
	goto q
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aK = hR
	goto cq
cr:
	hT = m.G0
	df = hT - 16
	m.G0 = df
	dg = aJ + 17
	dh = 24
	if uint32(dh) < uint32(dg) {
		goto cL
	}
	bt = dh
cM:
	m.StepsLeft = b - 1
	hU = Fn4548(m, bt)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = base.B2i32(hU == 0)
	ae = bt
	af = df
	aL = hV
	goto cs
cL:
	bt = dg
	goto cM
ct:
	if ad != 0 {
		D = aJ
		dl = ad
		goto cy
	}
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = di
	aM = di
	goto cu
cv:
	m.StepsLeft = b - 1
	hY = Fn4431(m, aM, aL, 5, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bw = aM
		bx = ad
		by = ae
		bz = 0
		goto h
	}
	ag = hY
	goto cw
cx:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = dk
	dp = ag
	goto cJ
cz:
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dm
	aN = dm
	goto cA
cB:
	m.StepsLeft = b - 1
	h3 = Fn4431(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dn = 1
	h4 = m.G1
	if h4 == dn {
		bw = D
		bx = aN
		by = ae
		bz = dn
		goto h
	}
	E = h3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = D
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 0
	bu = E + 16
	goto cE
cF:
	do = 1
	m.StepsLeft = b - 1
	h7 = Fn4586(m, D, do)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == do {
		bw = D
		bx = E
		by = bu
		bz = 2
		goto h
	}
	bv = h7
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ia)
	goto cI
cK:
	m.G0 = af + 16
	dq = dp
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	dr = q + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if io&32 != 0 {
		goto cN
	}
	ds = dr
cO:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ds
	if q == 0 {
		goto r
	}
	if q&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
r:
	goto b
cN:
	ip = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = ip
	goto cO
aA:
	bB = 16384 - bA
	du = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ir = base.B2i32(bB == du)
	if bB == du {
		goto b
	}
	ai = bB
	bC = ir
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7578(m, aO, ai)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = t
		f = ai
		g = aO
		h = bC
		i = 9
		goto a
	}
	goto aD
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = bD + 16
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if iv&32 != 0 {
		goto cP
	}
	dw = dv
cQ:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ai
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dw + ix
	goto b
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iw
	goto cQ
aF:
	aR = 0
	iz = m.G1
	if iz == 2 {
		goto cR
	}
	j = n
	dx = aR
	dy = aR
cS:
	iH = m.G1
	if iH == 2 {
		goto cT
	}
	dz = aR
cU:
	iO = m.G1
	if iO == 0 {
		goto cV
	}
	aS = dx
	bF = dy
	dB = aR
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	bG = aS
	aT = bF
cY:
	iQ = m.G1
	if aT != 0 {
		goto cZ
	}
	dE = 1
c0:
	bH = 0
	iR = m.G1
	if base.B2i32(iR == bH)|base.B2i32(dz == bH) != 0 {
		goto c1
	}
	dF = bH
c2:
	if dF != 0 {
		goto c3
	}
	bI = bG
c4:
	iU = m.G1
	if iU == 0 {
		goto c5
	}
	dG = bI
	dH = aT
c6:
	F = dG
	bJ = dH
c7:
	iY = m.G1
	if iY == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jc = m.G1
	if jc == 1 {
		e = u
		f = aP
		g = n
		h = aQ
		i = 10
		goto a
	}
	bM = aj
	goto aG
cR:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	j = iE
	dx = iF
	dy = iG
	goto cS
c9:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aT
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	aj = 0
	goto d
cT:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dz = iN
	goto cU
cV:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = dA
	bF = -17
	dB = base.B2i32(uint32(dA&532676608) < 12582912)
	goto cW
cX:
	if dB != 0 {
		F = aS
		bJ = bF
		goto c7
	}
	dC = 127
	dD = int32(uint32(aS)>>22) & dC
	bG = dD
	aT = base.B2i32(dD != dC)
	goto cY
cZ:
	dE = iQ
	goto c0
c1:
	dF = dE
	goto c2
c3:
	m.StepsLeft = b - 1
	iS = Fn3537(m, j)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto c9
	}
	bI = iS
	goto c4
c5:
	m.StepsLeft = b - 1
	iV = Fn3544(m, bI)
	a = m.M
	b = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = iX
	dH = -16 - iW
	goto c6
c8:
	if F&8192 == 0 {
		goto da
	}
	if F&1073745920 != 0 {
		goto db
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = i2
	goto d
da:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	if F&31 != 26 {
		goto e
	}
	if F&118810 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto dc
	}
	dI = 1610612736
dd:
	bK = dI
de:
	dJ = 66584576
	if bK&dJ != dJ {
		goto df
	}
	m.StepsLeft = b - 1
	i0 = Fn4427(m, j)
	a = m.M
	b = m.StepsLeft
	aj = i0 + bJ
	goto d
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bK = iZ
	goto de
dc:
	dI = 1879048193
	goto dd
df:
	aj = bJ + (int32(uint32(bK)>>17)&508 + 12)
	goto d
db:
	i1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = i1
	goto d
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = dK
	bO = base.B2i32(uint32(bM-dK) <= 16383)
	goto aI
aJ:
	if bO == 0 {
		aU = n
		dR = 16384
		goto aR
	}
	bP = base.I32_div_s(bN, int32(2))
	bQ = 2048
	jf = base.B2i32(bQ < bP)
	if bQ < bP {
		goto dg
	}
	dL = bQ
dh:
	G = dL
	dM = jf
	goto aK
dg:
	dL = bP
	goto dh
aL:
	m.StepsLeft = b - 1
	Fn7578(m, n, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = u
		f = G
		g = n
		h = dM
		i = 11
		goto a
	}
	goto aM
aN:
	dP = n
	dQ = G
	goto aQ
aO:
	dO = dN
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = dR
	dS = aU + 16
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if jl&32 != 0 {
		goto di
	}
	dT = dS
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = dT + jn
	goto b
di:
	jm = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = jm
	goto dj
aT:
	m.G0 = w + 16
	goto aU
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, ch, ci, cj, ck, cl, b, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, C, D, E, g, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, cN, cO, cP int32
	var cQ, cR, cS, cT, F, cU, cV, a7, G, cW, ab, cX, cY, a8, a9, H int32
	var I, ba, cZ, bb, c0, bc, bd, ac, be, bf, bg, bh, bi, bj, bk, f int32
	var bl, h, bm, bn, bo, J, ad, ae, q, af, ag, K, bp, L, bq, br int32
	var bs, N, bt, bu, bv, ah, bw, bx, by, bz, bA, bB, c1, ai, aj, bC int32
	var c2, O, bD, bE, bF, bG, bH, l, i, P, bI, bJ, y, bK, bL, r int32
	var z, A, B, Q, R, c3, c4, ak, c5, bM, n, s, j, S, c6, al int32
	var bN, T, am, an, c7, bO, c8, c9, o, t, ao, da, ap, bP, U, V int32
	var aq, ar, db, bQ, dc, dd, bR, as, bS, bT, de, bU, bV, bW, W, X int32
	var at, au, df, av, aw, bX, dg, bY, k, u, v, Y, dh, Z, aa, di int32
	var dj, dk, ax, ay, dl, bZ, az, w, dm, b0, b1, b2, b3, b4, b5, b6 int32
	var aA, b7, aB, b8, b9, aC, ca, dn, cb, cc, cd, ce, do, p, dp, dq int32
	var dr, ds, dt, cf, cg, x, du, aD, aE, aF, aG, aH, aI, aJ, dv, dw int32
	var dx, dy, dz, dA, c, dB, dC, dD int32
	d = 0
	ch = m.G1
	if ch == 2 {
		goto e
	}
	C = l0
	D = l1
	E = l2
	g = l3
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	aQ = d
	aR = d
	aS = d
	aT = d
	aU = d
	aV = d
	aW = d
	aX = d
	aY = d
	aZ = d
	a0 = d
	a1 = d
	a2 = d
	a3 = d
	a4 = d
	a5 = d
	a6 = d
f:
	cN = m.G1
	if cN == 2 {
		goto g
	}
	F = d
h:
	cU = m.G1
	if cU == 0 {
		goto i
	}
	bj = aL
	bk = aM
	f = aN
	bl = aO
	h = aP
	bm = aQ
	bn = aR
	bo = aT
	J = aU
	ad = a0
	ae = a1
	q = a2
	af = a4
	ag = a5
	K = a6
j:
	bp = C
	L = D
	bq = aK
	br = bj
	bs = bk
	N = bl
	bt = bm
	bu = bn
	bv = aS
	ah = bo
	bw = aV
	bx = aW
	by = aX
	bz = aY
	bA = aZ
	bB = a3
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c1 = m.G1
	if c1 == 0 {
		goto l
	}
	O = bq
	bD = br
	bE = bs
	bF = bw
	bG = bx
	bH = by
	l = bB
m:
	i = bp
	P = L
	bI = bD
	bJ = bE
	y = bt
	bK = bu
	bL = bv
	r = ah
	z = bF
	A = bG
	B = bH
	Q = bz
	R = bA
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c3 = m.G1
	if c3 == 0 {
		goto o
	}
	n = bI
	s = bJ
	j = bK
	S = bL
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	T = n
	am = s
	an = S
r:
	c7 = m.G1
	bO = 0
	if base.B2i32(c7 == bO)|base.B2i32(F == bO) != 0 {
		goto s
	}
t:
	c9 = m.G1
	if c9 == 0 {
		x = T
		goto a
	}
	o = T
	t = am
	ao = an
c:
	da = m.G1
	if da == 0 {
		goto u
	}
	U = i
	V = o
	aq = t
	ar = ao
v:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(F == 1) != 0 {
		goto w
	}
x:
	dd = m.G1
	if dd == 0 {
		x = V
		goto a
	}
	bR = U
	as = V
	bS = aq
	bT = ar
y:
	de = m.G1
	if de == 0 {
		goto z
	}
	bV = as
	bW = bS
A:
	W = bR
	X = bV
	at = bW
	au = bT
d:
	df = m.G1
	if df == 0 {
		goto B
	}
	k = at
	u = au
	v = Q
	Y = R
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	Z = W
	aa = X
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(F == 2) != 0 {
		goto F
	}
G:
	dk = m.G1
	if dk == 0 {
		x = aa
		goto a
	}
	ax = Z
	ay = aa
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	b6 = P
	aA = ay
	b7 = y
	aB = r
	b8 = z
	b9 = A
	aC = B
	ca = Y
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	cb = aA
	cc = b7
	cd = aB
	ce = aC
L:
	do = m.G1
	if do == 0 {
		goto M
	}
	cg = cb
N:
	x = cg
a:
	du = m.G1
	if du == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 108
	cl = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cm
	D = cn
	E = co
	g = cp
	aK = cM
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = cu
	aQ = cv
	aR = cw
	aS = cx
	aT = cy
	aU = cz
	aV = cA
	aW = cB
	aX = cC
	aY = cD
	aZ = cE
	a0 = cF
	a1 = cG
	a2 = cH
	a3 = cI
	a4 = cJ
	a5 = cK
	a6 = cL
	goto f
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = O
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 108
	m.StepsLeft = e
	return 0
g:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = cT
	goto h
i:
	cV = m.G0
	a7 = cV - 48
	m.G0 = a7
	G = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	ab = G + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	a8 = cX<<8 | cY
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	H = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	if uint32(a8) <= uint32(H) {
		goto P
	}
	I = 0
Q:
	ba = G + I
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+224))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	bc = H - I
	if bc != 0 {
		goto R
	}
S:
	bd = C + 40
	ac = bd
	be = -1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bf = be + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = ac + 4
	if bg <= D {
		ac = bh
		be = bf
		goto T
	}
	bi = H + G
	bj = bh
	bk = H
	f = a7
	bl = bf
	h = ab
	bm = bi
	bn = bg
	bo = c0
	J = G
	ad = ba
	ae = bb
	q = bi
	af = bd
	ag = C + 16
	K = D + E
	goto j
P:
	I = a8
	goto Q
R:
	base.MemoryCopy(m, I+bb, ba, bc)
	goto S
l:
	ai = 2
	aj = N << (uint(ai) % 32)
	bC = aj + ag
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	O = af + aj
	bD = aj
	bE = bC
	bF = L << (uint(ai) % 32)
	bG = L << 1
	bH = ah + ai
	l = c2
	goto m
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(z+c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(A+c5))))
	n = ak
	s = ak + bM
	j = bM
	S = base.B2i32(uint32(ak) < uint32(ad))
	goto p
q:
	if S != 0 {
		o = n
		t = s
		ao = S
		goto c
	}
	al = base.B2i32(uint32(q) <= uint32(n))
	if uint32(q) <= uint32(n) {
		o = n
		t = s
		ao = al
		goto c
	}
	bN = base.B2i32(uint32(s) <= uint32(q))
	if uint32(s) <= uint32(q) {
		bR = i
		as = n
		bS = bN
		bT = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81852
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837834
	T = 11
	am = bN
	an = al
	goto r
s:
	m.StepsLeft = e - 1
	Fn1651(m, 11, 16912267, f)
	a = m.M
	e = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aD = i
		aE = T
		aF = am
		aG = an
		aH = Q
		aI = R
		aJ = 0
		goto b
	}
	goto t
u:
	ap = base.B2i32(uint32(l) <= uint32(o))
	if uint32(l) <= uint32(o) {
		W = i
		X = o
		at = t
		au = ap
		goto d
	}
	bP = base.B2i32(uint32(t) <= uint32(l))
	if uint32(t) <= uint32(l) {
		W = i
		X = o
		at = bP
		au = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 81857
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 16837834
	U = f + 32
	V = 11
	aq = bP
	ar = ap
	goto v
w:
	m.StepsLeft = e - 1
	Fn1651(m, 11, 16912267, U)
	a = m.M
	e = m.StepsLeft
	bQ = 1
	dc = m.G1
	if dc == bQ {
		aD = U
		aE = V
		aF = aq
		aG = ar
		aH = Q
		aI = R
		aJ = bQ
		goto b
	}
	goto x
z:
	bU = as - J
	bV = ae + bU
	bW = bU
	goto A
B:
	av = y - j
	aw = av - J
	bX = 8
	dg = aw<<(uint(bX)%32) | int32(uint32(aw&65280)>>(uint(bX)%32))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dg)
	bY = r + 2
	k = av
	u = bY
	v = aw
	Y = base.B2i32(uint32(bY) <= uint32(av))
	goto C
D:
	if Y != 0 {
		ax = W
		ay = X
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 81863
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16837834
	Z = f + 16
	aa = 11
	goto E
F:
	m.StepsLeft = e - 1
	Fn1651(m, 11, 16912267, Z)
	a = m.M
	e = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aD = Z
		aE = aa
		aF = k
		aG = u
		aH = v
		aI = Y
		aJ = 2
		goto b
	}
	goto G
I:
	bZ = 0
	az = base.B2i32(j == bZ)
	if az == bZ {
		goto U
	}
V:
	w = P + 1
	dm = base.B2i32(K <= w)
	if K <= w {
		cb = dm
		cc = y
		cd = r
		ce = B
		goto L
	}
	b0 = z + 4
	b1 = 2
	b2 = A + b1
	b3 = B + b1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	b5 = base.B2i32(w < b4)
	if w < b4 {
		i = ax
		P = w
		bI = b5
		bJ = k
		y = k
		bK = j
		bL = u
		r = u
		z = b0
		A = b2
		B = b3
		Q = v
		R = az
		goto n
	}
	b6 = w
	aA = b5
	b7 = k
	aB = u
	b8 = b0
	b9 = b2
	aC = b3
	ca = az
	goto J
U:
	base.MemoryCopy(m, k, ay, j)
	goto V
K:
	bp = ax
	L = b6
	bq = O
	br = aA
	bs = k
	N = N + 1
	bt = k
	bu = j
	bv = u
	ah = aB
	bw = b8
	bx = b9
	by = aC
	bz = v
	bA = ca
	bB = l
	goto k
M:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(p)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(v)
	dr = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dq)
	ds = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+24)))
	if dt&12 == p {
		x = p
		goto a
	}
	cf = cc - j - ce
	if cf == 0 {
		x = p
		goto a
	}
	base.MemoryFill(m, cd+2, int32(0), cf)
	cg = p
	goto N
O:
	m.G0 = f + 48
	m.StepsLeft = e
	return x
}
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bn, bo, bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var O, W, H, P, aK, w, e, B, x, bB, bC, bD, bE, bF, bG, bH int32
	var i, bI, bJ, c, bK, Q, bL, aL, bM, aM, bN, bO, av, bP, X, bQ int32
	var bR, Y, bS, bT, Z, bU, bV, aN, bW, R, bX, bY, bZ, aa, ab, b0 int32
	var b1, b2, k, b3, b4, b5, ac, aw, b6, b7, b8, ad, b9, ca, cb, ax int32
	var cc, cd, ce, ae, cf, aO, ay, az, cg, ch, af, ci, cj, ck, aP, aA int32
	var ag, aB, cl, d, aQ, C, cm, ah, y, aR, cn, co, cp, aS, cq, aT int32
	var cr, ai, aC, S, aj, cs, ct, cu, I, cv, aU, cw, cx, cy, cz, aV int32
	var aD, aW, aX, aY, cA, aZ, T, f, J, D, l, cB, U, cC, aE, a0 int32
	var E, K, cD, cE, cF, g, cG, a1, ak, cH, L, al, am, a2, aF, cI int32
	var a3, a4, a5, an, ao, ap, cJ, a6, aG, a7, a8, a9, cK, cL, ba, bb int32
	var bc, aq, bd, cM, be, cN, cO, cP, cQ, ar, cR, n, o, p, q, r int32
	var s, t, u, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var c1, z, bf, bg, bh, bi, aH, bj, as, V, aI, aJ, at, N, bk, F int64
	var G, au, bl, bm, v int64
	_, _, _ = ca, cd, cP
	A = 0
	bn = m.G1
	if bn == 2 {
		goto g
	}
	O = l0
	W = l1
	H = l2
	P = A
	aK = A
	w = A
	e = A
	B = A
	x = A
	z = 0
h:
	bB = m.G1
	if bB == 2 {
		goto i
	}
	i = A
j:
	bI = m.G1
	if bI == 0 {
		goto k
	}
	c = aK
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	Q = W
n:
	bL = m.G1
	if Q != 0 {
		goto o
	}
	aL = 1
p:
	if aL != 0 {
		goto q
	}
	X = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	Y = Q
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	Z = Y
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	R = Z
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	aa = X
	ab = B
	V = z
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	k = R
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = aa
	aw = ab
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	ad = aw
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	aO = k
	ay = ac
	az = ad
	aI = V
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	af = aO
J:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aP = ay
L:
	aA = af
	ag = aP
	aB = az
	aJ = aI
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	d = aA
	aQ = ag
	C = aB
	at = aJ
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	aC = aQ
	S = w
	aj = x
	N = at
Q:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	I = aC
S:
	cv = m.G1
	if I != 0 {
		goto T
	}
	aU = 1
U:
	if aU == 0 {
		goto V
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 6) != 0 {
		goto W
	}
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	aV = d
	aD = I
	aW = S
	aX = C
	aY = aj
	bk = N
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	aZ = aY
ab:
	T = aV
	f = aD
	J = aW
	D = aX
	l = aZ
	F = bk
b:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
	U = T
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	E = U
	K = J
	G = F
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
	g = e
ah:
	cG = m.G1
	if cG == 0 {
		goto ai
	}
	an = E
	ao = K
	ap = g
	au = G
d:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	a6 = an
	aG = c
	a7 = ao
	a8 = ap
	a9 = D
	bl = au
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
am:
	ba = a6
	bb = aG
	bc = a7
	aq = a8
	bd = a9
	bm = bl
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
ap:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
ar:
	ar = f
e:
	cR = m.G1
	if cR == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	by = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = bs
	W = bA
	H = bt
	P = bu
	aK = bv
	w = bw
	e = bx
	B = by
	x = bz
	z = c1
	goto h
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 44
	m.StepsLeft = b
	return 0
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto j
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	c = bJ
	goto l
m:
	if W != 0 {
		d = W
		aQ = P
		C = B
		at = z
		goto O
	}
	Q = base.B2i32(c == 0)
	goto n
o:
	aL = bL
	goto p
q:
	bM = m.G1
	aM = 0
	if base.B2i32(bM == aM)|base.B2i32(i == aM) != 0 {
		goto at
	}
	av = P
au:
	bP = m.G1
	if bP == 0 {
		aA = Q
		ag = av
		aB = B
		aJ = z
		goto M
	}
	X = av
	goto r
at:
	m.StepsLeft = b - 1
	bN = Fn1677(m, c, 8)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = Q
		o = P
		p = c
		q = w
		r = e
		s = B
		t = x
		v = z
		u = 0
		goto a
	}
	av = bN
	goto au
s:
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = base.B2i32(bR == 0)
	goto t
u:
	if Y != 0 {
		aO = Y
		ay = X
		az = B
		aI = z
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = bT
	goto v
w:
	m.StepsLeft = b - 1
	bV = m.T0[Z].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bW = m.G1
	if bW == aN {
		n = Z
		o = X
		p = c
		q = w
		r = e
		s = B
		t = x
		v = z
		u = aN
		goto a
	}
	R = bV
	goto x
y:
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bY) <= 7 {
		goto av
	}
aw:
	bf = *(*int64)(unsafe.Add(a, _consts[13]))
	if bf <= 0 {
		as = z
		goto f
	}
	bg = base.I64_extend_i32_s(R)
	bh = bf - bg
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if bh <= bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	as = bh
f:
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = 0
	ab = bZ
	V = as
	goto z
av:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	aH = *(*int64)(unsafe.Add(a, _consts[17]))
	if aH == 0 {
		as = aH
		goto f
	}
	bj = aH - bg
	if bi < bj {
		as = bj
		goto f
	}
	ar = 0
	goto e
A:
	m.StepsLeft = b - 1
	b1 = m.T0[ab].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		n = R
		o = aa
		p = c
		q = w
		r = e
		s = ab
		t = x
		v = V
		u = 2
		goto a
	}
	k = b1
	goto B
C:
	b4 = base.B2i32(k == 0)
	if k == 0 {
		ar = aa
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[18]))
	ac = b5
	aw = b4
	goto D
E:
	m.StepsLeft = b - 1
	b7 = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		n = k
		o = ac
		p = c
		q = w
		r = e
		s = aw
		t = x
		v = V
		u = 3
		goto a
	}
	ad = b7
	goto F
G:
	ca = 18705640
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = ad + cb
	*(*int32)(unsafe.Add(a, _consts[14])) = ax
	cc = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(cc) < uint32(ax) {
		goto ay
	}
az:
	cd = 18705676
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	ae = ce + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ae
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(cf) < uint32(ae) {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	T = k
	f = k
	J = ae
	D = ad
	l = 0
	F = V
	goto b
ay:
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	goto az
aA:
	*(*int32)(unsafe.Add(a, _consts[21])) = ae
	goto aB
I:
	ch = *(*int32)(unsafe.Add(a, _consts[16]))
	af = ch
	goto J
K:
	m.StepsLeft = b - 1
	cj = m.T0[af].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		n = af
		o = ay
		p = c
		q = w
		r = e
		s = az
		t = x
		v = aI
		u = 4
		goto a
	}
	aP = cj
	goto L
N:
	if ag != 0 {
		aV = aA
		aD = ag
		aW = w
		aX = aB
		aY = x
		bk = aJ
		goto Z
	}
	m.StepsLeft = b
	return 0
P:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ah<<2 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	cn = base.B2i32(uint32(aR) <= uint32(d))
	if uint32(aR) <= uint32(d) {
		ai = cn
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(co) <= uint32(d) {
		goto aC
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cq = base.B2i32(uint32(d) < uint32(aS))
	if uint32(d) < uint32(aS) {
		ai = cq
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	cr = base.B2i32(uint32(aT) < uint32(y))
	if uint32(aT) < uint32(y) {
		ai = cr
		goto c
	}
	T = d
	f = d
	J = y
	D = C
	l = ah
	F = at
	goto b
c:
	aC = ai
	S = y
	aj = ah
	N = base.I64_extend_i32_u(y)
	goto Q
aC:
	cp = base.B2i32(129 <= uint32(y))
	if 129 <= uint32(y) {
		ai = cp
		goto c
	}
	T = d
	f = d
	J = y
	D = C
	l = ah
	F = at
	goto b
R:
	m.StepsLeft = b - 1
	ct = Fn1678(m, c, d, N)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		n = d
		o = aC
		p = c
		q = S
		r = e
		s = C
		t = aj
		v = N
		u = 5
		goto a
	}
	I = ct
	goto S
T:
	aU = cv
	goto U
V:
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	T = d
	f = I
	J = S
	D = C
	l = cw
	F = N
	goto b
W:
	m.StepsLeft = b - 1
	Fn1658(m, c, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = d
		o = I
		p = c
		q = S
		r = e
		s = C
		t = aj
		v = N
		u = 6
		goto a
	}
	goto X
Y:
	m.StepsLeft = b
	return 0
aa:
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	aZ = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	U = base.B2i32(H == 0)
	goto ad
ae:
	if U != 0 {
		an = U
		ao = J
		ap = e
		au = F
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if aE == 0 {
		an = U
		ao = aE
		ap = e
		au = F
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	E = a0
	K = aE
	G = base.I64_extend_i32_u(a0) + 1
	goto af
ag:
	m.StepsLeft = b - 1
	cE = Fn1677(m, c, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = E
		o = f
		p = c
		q = K
		r = e
		s = D
		t = l
		v = G
		u = 7
		goto a
	}
	g = cE
	goto ah
ai:
	if g == 0 {
		an = E
		ao = K
		ap = g
		au = G
		goto d
	}
	if E != 0 {
		goto aD
	}
aE:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g))) = uint8(a1)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[22]))))
	if a1 <= cH {
		ba = ak
		bb = c
		bc = K
		aq = g
		bd = D
		bm = G
		goto an
	}
	if ak == 91 {
		goto aF
	}
	L = ak
aG:
	al = 1
	am = g
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(al+g))))
	if L == a2 {
		goto aI
	}
	a3 = al
	a4 = a2
aJ:
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a4)
	a5 = 1
	al = a3 + a5
	am = am + a5
	goto aH
aD:
	base.MemoryCopy(m, g, K, E)
	goto aE
aF:
	L = 93
	goto aG
aI:
	aF = al + 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g+aF))))
	if L != cI {
		a6 = aF
		aG = am
		a7 = L
		a8 = g
		a9 = L
		bl = G
		goto ak
	}
	a3 = aF
	a4 = L
	goto aJ
aj:
	*(*int32)(unsafe.Add(a, uint32(f+l<<2+4))) = 0
	m.StepsLeft = b
	return f
al:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cL)
	goto am
ao:
	be = 2
	*(*int32)(unsafe.Add(a, uint32(f+l<<(uint(be)%32)+4))) = aq
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+242)))
	if uint32(cN) < uint32(be) {
		ar = f
		goto e
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cP = Fn2243(m, O, aq, H)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = ba
		o = f
		p = bb
		q = bc
		r = aq
		s = bd
		t = l
		v = bm
		u = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return ar
}
func Fn2370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bQ, bR, bS, bT, bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, e, i, a6, a7, Y, K, ay, a8, L, N, O, a9, b7 int32
	var b8, b9, ca, cb, cc, cd, l, ce, cf, az, j, cg, ch, ci, cj, q int32
	var Z, f, ck, ba, P, Q, cl, bb, cm, cn, aA, co, aB, aC, aD, cp int32
	var cq, bc, cr, bd, be, c, aE, cs, aa, ct, bf, bg, bh, R, r, s int32
	var bi, bj, aF, bk, cu, cv, bl, aG, ab, t, cw, aH, cx, cy, ac, n int32
	var o, cz, cA, cB, p, cC, cD, cE, cF, cG, bm, G, ad, S, cH, cI int32
	var cJ, cK, bn, ae, bo, bp, bq, br, bs, af, aI, aJ, aK, aL, T, cL int32
	var cM, bt, H, U, bu, bv, aM, bw, bx, by, bz, aN, V, bA, cN, cO int32
	var bB, bC, aO, bD, aP, bE, bF, bG, aQ, bH, I, cP, cQ, aR, W, X int32
	var ag, cR, cS, bI, aS, aT, aU, aV, aW, ah, ai, aj, ak, al, cT, cU int32
	var aX, aY, aZ, a0, a1, a2, a3, cV, bJ, k, cW, cX, cY, cZ, c0, c1 int32
	var am, J, an, ao, ap, aq, ar, as, at, c2, bK, c3, c4, c5, c6, bL int32
	var c7, au, av, c8, c9, aw, da, db, dc, a4, dd, de, df, dg, dh, bM int32
	var bN, bO, bP, di, dj, a5, dk, dl, ax, dm, u, v, w, x, y, z int32
	var A, B, C, D, E, F, dn, do, dp, dq, dr, ds, g, dt, du, dv int32
	_, _ = de, dg
	h = 0
	bQ = m.G1
	if bQ == 2 {
		goto h
	}
	e = l0
	i = l1
	a6 = h
	a7 = h
	Y = h
	K = h
	ay = h
	a8 = h
	L = h
	N = h
	O = h
	a9 = h
i:
	b7 = m.G1
	if b7 == 2 {
		goto j
	}
	l = h
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	az = a7
	j = a9
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	q = a6
	Z = az
	f = a8
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	P = Z
	Q = ay
q:
	cl = m.G1
	bb = 0
	if base.B2i32(cl == bb)|base.B2i32(l == bb) != 0 {
		goto r
	}
	aA = Y
s:
	co = m.G1
	if co == 0 {
		be = P
		c = aA
		aE = Q
		goto t
	}
	aB = P
	aC = aA
	aD = Q
u:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	bd = aC
w:
	be = aB
	c = bd
	aE = aD
t:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aa = be
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	bg = q
	bh = aa
	R = N
A:
	r = bg
	s = bh
	bi = K
	bj = aE
	aF = L
	bk = O
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto C
	}
	aG = bi
	ab = bj
	t = bk
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	ac = aG
	n = ab
	o = aF
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	p = ac
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	bm = p
L:
	G = bm
	ad = n
	S = o
b:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	bp = r
	bq = s
	br = ad
N:
	bs = bp
	af = bq
	aI = G
	aJ = br
	aK = S
	aL = R
	T = t
O:
	cL = m.G1
	if cL == 0 {
		goto P
	}
	am = e
	J = bs
	an = af
	ao = aI
	ap = aJ
	aq = f
	ar = aK
	as = aL
	at = T
Q:
	c2 = m.G1
	if am != 0 {
		goto R
	}
	bK = 1
S:
	if bK != 0 {
		goto T
	}
U:
	c6 = m.G1
	if c6 == 0 {
		goto V
	}
	au = am
	av = j
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aw = au
Y:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	a4 = J
aa:
	dd = m.G1
	if dd == 0 {
		goto ab
	}
	bN = aw
ac:
	bO = bN
	bP = a4
ad:
	di = m.G1
	if di == 0 {
		goto ae
	}
	a5 = bO
af:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 6) != 0 {
		goto ag
	}
ah:
	ax = av
c:
	dm = m.G1
	if dm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 48
	bU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = bV
	i = b6
	a6 = bW
	a7 = bX
	Y = bY
	K = bZ
	ay = b0
	a8 = b1
	L = b2
	N = b3
	O = b4
	a9 = b5
	goto i
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = F
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = E
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 48
	m.StepsLeft = b
	return 0
j:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	l = cd
	goto k
l:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	az = cf
	j = 0
	goto m
n:
	if az != 0 {
		ax = j
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i)+55)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+52)))
	q = ci
	Z = base.B2i32(ch&8 == 0)
	f = cj
	goto o
p:
	if Z != 0 {
		aB = Z
		aC = Y
		aD = ay
		goto u
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	P = ba
	Q = f - ba
	goto q
r:
	m.StepsLeft = b - 1
	cm = Fn2381(m, q, P, Q)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		u = e
		v = q
		w = P
		x = Y
		y = K
		z = Q
		A = f
		B = L
		C = N
		D = O
		E = j
		F = 0
		goto a
	}
	aA = cm
	goto s
v:
	m.StepsLeft = b - 1
	cq = Fn2381(m, q, f, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cr = m.G1
	if cr == bc {
		u = e
		v = q
		w = aB
		x = aC
		y = K
		z = aD
		A = f
		B = L
		C = N
		D = O
		E = j
		F = bc
		goto a
	}
	bd = cq
	goto w
x:
	if c == 0 {
		ax = j
		goto c
	}
	aa = base.B2i32(f == 0)
	goto y
z:
	if aa != 0 {
		bs = q
		af = aa
		aI = K
		aJ = aE
		aK = L
		aL = N
		T = O
		goto O
	}
	bf = 0
	bg = bf
	bh = bf
	R = c + 20
	goto A
C:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(cv+r)))
	aG = 0
	ab = base.B2i32(bl == 17927117)
	t = bl
	goto D
E:
	if ab != 0 {
		G = aG
		ad = ab
		S = aF
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+80)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+201)))
	ac = aH
	n = cx
	o = cy
	goto F
G:
	m.StepsLeft = b - 1
	cA = Fn1903(m, ac, n, t, o)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		u = e
		v = r
		w = s
		x = c
		y = ac
		z = n
		A = f
		B = o
		C = R
		D = t
		E = j
		F = 2
		goto a
	}
	p = cA
	goto H
I:
	if o != 0 {
		G = p
		ad = n
		S = o
		goto b
	}
	if p != 0 {
		goto aj
	}
ak:
	goto J
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cD != 0 {
		G = p
		ad = n
		S = o
		goto b
	}
	goto ak
K:
	m.StepsLeft = b - 1
	cF = Fn2217(m, e, n, p, t)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		u = e
		v = r
		w = s
		x = c
		y = p
		z = n
		A = f
		B = o
		C = R
		D = t
		E = j
		F = 3
		goto a
	}
	bm = cF
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(r+R))) = G
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+s))))
	*(*uint8)(unsafe.Add(a, uint32(cI+s))) = uint8(cK)
	bn = r + 4
	ae = s + 1
	bo = base.B2i32(f != ae)
	if f != ae {
		r = bn
		s = ae
		bi = G
		bj = bo
		aF = S
		bk = t
		goto B
	}
	bp = bn
	bq = ae
	br = bo
	goto N
P:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cM == 0 {
		goto al
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(i)+55)))
	if bt&256 != 0 {
		aX = af
		aY = aI
		aZ = aJ
		a0 = f
		a1 = aK
		a2 = aL
		a3 = T
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+24))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bu == 0 {
		goto am
	}
	bv = bu
	aM = U + 1
	bw = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = (bw + bv&223) * -1640531535
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bz = aM + 1
	if by != 0 {
		bv = by
		aM = bz
		bw = bx
		goto an
	}
	aN = bz
	V = bx
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if bA != 0 {
		goto ap
	}
	bC = H + 28
	aO = H + 32
aq:
	bD = 18706036
	aP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if aP == 0 {
		aW = bD
		ah = aN
		ai = H
		aj = aO
		ak = aP
		al = T
		goto e
	}
	bE = aN
	bF = H
	bG = aO
	aQ = aP
	bH = T
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bG)))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if V != cP {
		aS = bE
		aT = bF
		aU = bH
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aR = cQ
	W = U
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == ag {
		goto at
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[23]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[23]))))
	if cR != cS {
		aS = W
		aT = X
		aU = ag
		goto f
	}
au:
	bI = 1
	aR = aR + bI
	W = W + bI
	goto as
al:
	m.StepsLeft = b
	return c
d:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = cV - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		ax = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+380))
	if uint32(cW) <= uint32(c) {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(cX) <= uint32(c) {
		goto av
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+376))
	if uint32(c) < uint32(cZ) {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	*(*int32)(unsafe.Add(a, uint32(k)+360)) = c
	m.StepsLeft = b
	return 0
am:
	aN = af
	V = 0
	goto ao
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(H)+24))
	cO = base.I32_rem_u_s(V, cN)
	bB = bA + cO<<3
	bC = bB
	aO = bB + 4
	goto aq
e:
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if cT == 0 {
		aX = ah
		aY = ai
		aZ = U
		a0 = aj
		a1 = V
		a2 = ak
		a3 = al
		goto d
	}
	cU = bt | 256
	*(*uint16)(unsafe.Add(a, uint32(i)+55)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 513
	aX = ah
	aY = ai
	aZ = U
	a0 = aj
	a1 = V
	a2 = ak
	a3 = al
	goto d
aw:
	aW = bD
	ah = aS
	ai = aT
	aj = I
	ak = aV
	al = aU
	goto e
f:
	aV = aQ - 1
	if aV != 0 {
		bE = aS
		bF = aT
		bG = I
		aQ = aV
		bH = aU
		goto ar
	}
	goto aw
at:
	if X != 0 {
		goto au
	}
	aW = I
	ah = W
	ai = X
	aj = I
	ak = aQ
	al = ag
	goto e
g:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+552))
	am = base.B2i32(c1 == 0)
	J = k
	an = aX
	ao = aY
	ap = aZ
	aq = a0
	ar = a1
	as = a2
	at = a3
	goto Q
av:
	cY = *(*int32)(unsafe.Add(a, uint32(k)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	*(*int32)(unsafe.Add(a, uint32(k)+368)) = c
	m.StepsLeft = b
	return 0
R:
	bK = c2
	goto S
T:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(l == 4) != 0 {
		goto ax
	}
ay:
	c5 = m.G1
	if c5 == 0 {
		goto az
	}
	goto U
ax:
	m.StepsLeft = b - 1
	Fn1656(m, J, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		u = am
		v = J
		w = an
		x = c
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = j
		F = 4
		goto a
	}
	goto ay
az:
	m.StepsLeft = b
	return 0
V:
	bL = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
	au = base.B2i32(c7 == bL)
	av = bL
	goto W
X:
	if au != 0 {
		bO = au
		bP = J
		goto ad
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[18]))
	aw = c9
	goto Y
Z:
	m.StepsLeft = b - 1
	db = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		u = aw
		v = J
		w = an
		x = c
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		F = 5
		goto a
	}
	a4 = db
	goto aa
ab:
	de = 18705640
	df = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = df - a4
	dg = 18705676
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	bM = dh - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bM
	bN = bM
	goto ac
ae:
	dj = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = dj
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		u = a5
		v = bP
		w = an
		x = c
		y = ao
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		F = 6
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b
	return ax
}
func Fn2476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, v, aE, aF, aG, aH, d, f, X, Y, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, Z, aa, H, k, c, aQ, aR, aS int32
	var ab, aT, aU, aV, aW, ac, aX, aY, g, w, aZ, ad, a0, a1, ae, a2 int32
	var a3, I, a4, J, a5, a6, af, a7, ag, a8, x, y, K, a9, L, ba int32
	var bb, N, bc, z, O, P, bd, be, bf, ah, bg, l, n, ai, aj, bh int32
	var ak, o, p, bi, al, bj, bk, bl, am, an, bm, ao, bn, bo, A, Q int32
	var bp, bq, br, bs, bt, bu, R, bv, bw, bx, h, B, C, by, bz, bA int32
	var bB, bC, bD, bE, S, bF, bG, bH, ap, bI, bJ, bK, bL, aq, bM, bN int32
	var ar, bO, as, bP, bQ, bR, bS, bT, bU, T, bV, bW, bX, bY, bZ, U int32
	var D, b0, at, au, b1, av, V, b2, E, b3, aw, W, b4, ax, F, b5 int32
	var ay, e, b6, q, r, s, t, u, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, cf int32
	_, _ = bI, bN
	j = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	d = l0
	f = l1
	X = j
	Y = j
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	i = j
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	H = j
	k = X
	c = Y
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	ab = H
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	g = f
	w = k
p:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(i == ad) != 0 {
		goto q
	}
	ae = w
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	J = ae
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	ag = d
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	x = ag
	y = g
	K = J
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	z = y
	O = K
	P = c
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	ah = x
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	l = ah
	n = z
	ai = O
	aj = P
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	o = ai
	p = aj
F:
	bi = m.G1
	if o != 0 {
		goto G
	}
	al = 1
H:
	if al != 0 {
		goto I
	}
	an = o
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	A = n
	Q = an
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	U = A
	D = p
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	ax = D
R:
	F = ax
d:
	b5 = m.G1
	if b5 != 0 {
		goto S
	}
	ay = 0
T:
	e = ay
a:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = aE
	f = aF
	X = aG
	Y = aH
	goto h
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = u
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = t
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto j
k:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = aa & Z
	k = aa
	c = Z
	goto l
m:
	if H != 0 {
		e = c
		goto a
	}
	if k&2 != 0 {
		goto V
	}
W:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = aS - 43
	goto n
V:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if aR != 0 {
		e = c
		goto a
	}
	goto W
o:
	switch ab {
	case 0, 1:
	case 2, 3, 8, 9, 115, 129, 132, 134:
		e = c
		goto a
	default:
		F = c
		goto d
	case 6:
		l = d
		n = f
		ai = k
		aj = c
		goto D
	case 7:
		x = d
		y = f
		K = k
		goto x
	case 10, 11, 12, 13, 14, 15:
		U = f
		D = c
		goto P
	case 125:
		goto X
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ac == 0 {
		e = c
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if aX != 0 {
		e = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aY
	w = ac
	goto p
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU != aV {
		e = c
		goto a
	}
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aW)
	m.StepsLeft = b
	return 2
q:
	m.StepsLeft = b - 1
	a0 = Fn1837(m, d, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		q = d
		r = g
		s = w
		t = c
		u = 0
		goto c
	}
	ae = a0
	goto r
s:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if a3 == 0 {
		e = c
		goto a
	}
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(I)
	a4 = base.B2i32(g == I)
	if g == I {
		e = c
		goto a
	}
	J = a4
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn1837(m, d, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		q = d
		r = g
		s = J
		t = c
		u = af
		goto c
	}
	ag = a6
	goto v
w:
	m.StepsLeft = b
	return 1
y:
	if K&4096 != 0 {
		e = c
		goto a
	}
	L = 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb <= 0 {
		e = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bc = base.B2i32(N == 0)
	if N == 0 {
		e = L
		goto a
	}
	z = N
	O = bc
	P = L
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn1837(m, x, z)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		q = x
		r = z
		s = O
		t = P
		u = 2
		goto c
	}
	ah = be
	goto B
C:
	m.StepsLeft = b
	return 1
E:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = base.B2i32(ak == 0)
	p = ak
	goto F
G:
	al = bi
	goto H
I:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	am = o
Z:
	an = am
	goto J
Y:
	m.StepsLeft = b - 1
	bk = Fn1837(m, l, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		q = l
		r = n
		s = o
		t = p
		u = 3
		goto c
	}
	am = bk
	goto Z
K:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	A = bo
	Q = bn
	goto L
M:
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	h = l
	B = A
	C = Q
ab:
	by = m.G1
	if by == 2 {
		goto ac
	}
	S = j
ad:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
af:
	bH = m.G1
	ap = 0
	if base.B2i32(bH == ap)|base.B2i32(S == ap) != 0 {
		goto ag
	}
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
aj:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(S == 1) != 0 {
		goto ak
	}
b:
	bY = m.G1
	if bY == 1 {
		q = l
		r = A
		s = Q
		t = p
		u = 4
		goto c
	}
	goto N
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h = bv
	B = bx
	C = bw
	goto ab
e:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = B
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	goto b
ac:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	S = bE
	goto ad
ae:
	if C == 0 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bG != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bI = Fn1837(m, h, C)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		as = 0
		goto e
	}
	goto ah
ai:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bL == 0 {
		goto b
	}
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(aq)
	if B == aq {
		goto b
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	bN = Fn1837(m, h, B)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bO = m.G1
	if bO == ar {
		as = ar
		goto e
	}
	goto b
O:
	m.StepsLeft = b
	return 1
Q:
	at = *(*int32)(unsafe.Add(a, uint32(U)+16))
	au = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b1 != 168 {
		E = D
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	if av == 0 {
		E = D
		goto f
	}
	V = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+43)))
	if b2 == V {
		e = V
		goto a
	}
	E = V
f:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if b3 != 168 {
		F = E
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if aw == 0 {
		F = E
		goto d
	}
	W = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+43)))
	if b4 == W {
		e = W
		goto a
	}
	ax = W
	goto R
S:
	ay = F
	goto T
U:
	m.StepsLeft = b
	return e
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, k, B, C, D, ab, J, bc, bd, be, Q, aE, R, cB int32
	var cC, cD, cE, cF, cG, cH, l, cI, cJ, bf, bg, ac, aF, e, cK, cL int32
	var ad, cM, bh, cN, cO, bi, cP, bj, bk, E, aG, cQ, aH, cR, bl, cS int32
	var bm, bn, cT, ae, h, i, cU, af, cV, cW, bo, cX, bp, cY, bq, cZ int32
	var br, aI, c0, aJ, c1, c2, c3, c4, c5, ag, c6, c7, c8, c9, S, F int32
	var bs, aK, da, db, dc, dd, de, df, dg, ah, dh, di, ai, dj, T, dk int32
	var aj, bt, bu, dl, aL, bv, aM, U, ak, dm, bw, dn, do, V, dp, W int32
	var bx, by, dq, X, dr, al, bz, bA, ds, aN, bB, aO, am, aP, dt, du int32
	var bC, dv, an, dw, bD, G, K, H, dx, dy, dz, bE, aQ, dA, aR, aS int32
	var aT, aU, dB, dC, dD, dE, dF, dG, ao, dH, dI, dJ, bF, dK, ap, dL int32
	var dM, aV, bG, dN, bH, aW, bI, I, aq, Y, ar, n, dO, dP, g, dQ int32
	var dR, dS, dT, dU, dV, bJ, dW, L, dX, dY, dZ, d0, d1, d2, d3, aX int32
	var bK, d4, d5, bL, bM, d6, bN, d7, d8, aY, d9, aZ, ea, eb, bO, ec int32
	var bP, ed, bQ, bR, ee, ef, eg, eh, ei, ej, bS, ek, el, em, a0, en int32
	var c, eo, ep, as, eq, er, bT, es, et, bU, N, eu, ev, at, Z, ew int32
	var ex, bV, ey, ez, bW, eA, bX, j, eB, au, eC, av, eD, bY, aw, eE int32
	var a1, O, bZ, b0, b1, b2, a2, b3, b4, b5, a3, b6, b7, eF, aa, b8 int32
	var ax, eG, b9, eH, eI, P, eJ, eK, ca, eL, eM, eN, eO, eP, ay, eQ int32
	var eR, eS, eT, az, aA, r, o, eU, eV, eW, eX, eY, eZ, e0, a4, e1 int32
	var aB, e2, cb, a5, e3, cc, e4, e5, e6, a6, e7, cd, e8, e9, p, fa int32
	var fb, fc, fd, a7, fe, ff, ce, cf, cg, fg, fh, fi, fj, fk, fl, aC int32
	var fm, fn, fo, fp, fq, ch, fr, ci, fs, ft, fu, a8, a9, cj, fv, fw int32
	var fx, fy, ba, bb, fz, fA, s, t, u, v, w, x, y, z, A, fB int32
	var fC, fD, fE, fF, fG, f, fH, fI, fJ int32
	var fK, aD, fL int64
	_ = fw
	q = 0
	ck = m.G1
	if ck == 2 {
		goto m
	}
	k = l0
	B = l1
	C = l2
	D = l3
	ab = l4
	J = l5
	bc = q
	bd = q
	be = q
	Q = q
	aE = q
	R = q
n:
	cB = m.G1
	if cB == 2 {
		goto o
	}
	l = q
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	ac = bc
	aF = bd
	e = be
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	ad = aF
t:
	cM = m.G1
	bh = 0
	if base.B2i32(cM == bh)|base.B2i32(l == bh) != 0 {
		goto u
	}
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	bj = C
	bk = ad
x:
	E = bj
	aG = bk
y:
	cQ = m.G1
	if cQ != 0 {
		goto z
	}
	aH = aG&255 - 45
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	ae = ac
	h = aH
	i = aE
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	af = ae
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	bp = af
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	br = bp
I:
	aI = br
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	ap = E
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	I = B
	aq = ap
	Y = aI
	ar = Q
	n = R
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	g = D
P:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	c = aq
R:
	eo = m.G1
	if eo == 0 {
		goto S
	}
	as = ar
T:
	eq = m.G1
	if eq|h != 0 {
		goto U
	}
	N = 0
V:
	eu = m.G1
	if eu == 0 {
		goto W
	}
	at = Y
	Z = as
X:
	ew = m.G1
	if ew == 0 {
		goto Y
	}
	ax = at
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
	P = ax
ab:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(l == 6) != 0 {
		goto ae
	}
af:
	fq = m.G1
	if fq == 0 {
		ci = P
		goto ag
	}
	ch = P
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
aj:
	ci = ch
ag:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	a9 = I
	cj = N
al:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 7) != 0 {
		goto am
	}
an:
	fy = m.G1
	if fy == 0 {
		goto a
	}
	ba = c
	bb = g
ao:
	fz = m.G1
	if fz == 0 {
		goto ap
	}
a:
	fA = m.G1
	if fA == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
m:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = cp
	B = cA
	C = cq
	D = cr
	ab = cs
	J = ct
	bc = cu
	bd = cv
	be = cw
	Q = cx
	aE = cy
	R = cz
	goto n
b:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = A
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 48
	m.StepsLeft = b
	return
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	l = cH
	goto p
q:
	cJ = m.G0
	bf = cJ - 32
	m.G0 = bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = base.B2i32(bg != 44)
	aF = bg
	e = bf
	goto r
s:
	if ac != 0 {
		E = C
		aG = aF
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ad = cL
	goto t
u:
	m.StepsLeft = b - 1
	Fn2526(m, k, B, ad, D, ab, J)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		s = B
		t = C
		u = D
		v = ac
		w = ad
		x = Q
		y = aE
		z = R
		A = 0
		goto b
	}
	goto v
w:
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = bi
	bk = cP
	goto x
z:
	aH = aG
	goto A
B:
	switch aH {
	case 0, 9:
	default:
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cS != 168 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1153
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(cT)
	ae = base.B2i32(bm == bn)
	h = bm
	i = bl
	goto C
D:
	if ae != 0 {
		aI = ae
		goto J
	}
	af = e + 4
	goto E
F:
	m.StepsLeft = b - 1
	cW = Fn1837(m, af, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cX = m.G1
	if cX == bo {
		s = B
		t = E
		u = D
		v = af
		w = h
		x = Q
		y = i
		z = R
		A = bo
		goto b
	}
	bp = cW
	goto G
H:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	cZ = base.B2i32(bq == 0)
	if bq == 0 {
		goto a
	}
	br = cZ
	goto I
K:
	aJ = 0
	c1 = m.G1
	if c1 == 2 {
		goto as
	}
	S = k
	F = E
	bs = aJ
	aK = aJ
at:
	da = m.G1
	if da == 2 {
		goto au
	}
	ah = aJ
av:
	dh = m.G1
	if dh == 0 {
		goto aw
	}
	ai = bs
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	aM = F
	U = ai
	ak = aK
az:
	dm = m.G1
	bw = 0
	if base.B2i32(dm == bw)|base.B2i32(ah == bw) != 0 {
		goto aA
	}
	V = aM
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	W = V
	bx = U
	by = ak
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	aO = W
	am = bx
	aP = by
aF:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ah == 1) != 0 {
		goto aG
	}
	an = aO
aH:
	dw = m.G1
	if an != 0 {
		goto aI
	}
	bD = 1
aJ:
	if bD == 0 {
		aQ = an
		goto i
	}
	G = an
	K = am
	H = aP
d:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ah == 2) != 0 {
		goto aK
	}
	bE = G
aL:
	aQ = bE
i:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		s = B
		t = E
		u = D
		v = aI
		w = h
		x = Q
		y = i
		z = R
		A = 2
		goto b
	}
	ap = bF
	goto L
as:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	S = c6
	F = c9
	bs = c7
	aK = c8
	goto at
g:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = S
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aT
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bF = 0
	goto j
au:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ah = dg
	goto av
aw:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	ai = base.B2i32(di&4 == 0)
	goto ax
ay:
	if ai != 0 {
		W = F
		bx = ai
		by = aK
		goto aD
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if dk&2 != 0 {
		goto aN
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bt = 0
	bu = base.B2i32(aj == bt)
	if bu == bt {
		goto aO
	}
	bv = bu
aP:
	aM = bv
	U = T
	ak = aj
	goto az
aN:
	G = F
	K = T
	H = T
	goto d
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	aL = dl & 2
	if aL != 0 {
		G = aL
		K = T
		H = aj
		goto d
	}
	bv = aL
	goto aP
aA:
	m.StepsLeft = b - 1
	dn = Fn1875(m, S, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		aR = aM
		aS = U
		aT = ak
		aU = 0
		goto g
	}
	V = dn
	goto aB
aC:
	if V == 0 {
		G = V
		K = U
		H = ak
		goto d
	}
	aQ = V
	goto i
aE:
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if dr&2 != 0 {
		goto aQ
	}
	al = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bz = 0
	bA = base.B2i32(al == bz)
	if bA == bz {
		goto aR
	}
	bB = bA
aS:
	aO = bB
	am = X
	aP = al
	goto aF
aQ:
	G = W
	K = X
	H = X
	goto d
aR:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	aN = ds & 2
	if aN != 0 {
		G = aN
		K = X
		H = al
		goto d
	}
	bB = aN
	goto aS
aG:
	m.StepsLeft = b - 1
	du = Fn1875(m, S, am)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dv = m.G1
	if dv == bC {
		aR = aO
		aS = am
		aT = aP
		aU = bC
		goto g
	}
	an = du
	goto aH
aI:
	bD = dw
	goto aJ
aK:
	m.StepsLeft = b - 1
	dy = Fn1875(m, S, H)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		aR = G
		aS = K
		aT = H
		aU = 2
		goto g
	}
	bE = dy
	goto aL
aM:
	bF = aQ
	goto j
M:
	if ap != 0 {
		goto aT
	}
aU:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	if aV < 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = dN + aV&65535*12
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	if uint32(aW) < 66 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn2385(m, h)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bI != 0)&base.B2i32(bI&255 != aW) != 0 {
		goto a
	}
	I = aW
	aq = aV
	Y = bG
	ar = base.B2i32(J == 0)
	n = bH
	goto N
aT:
	dM = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dM != 1155 {
		goto a
	}
	goto aU
O:
	if ar != 0 {
		ba = aq
		bb = D
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	g = dP
	goto P
Q:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	L = g
	aD = 24
aW:
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	aX = q
aY:
	bK = 1
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto aZ
	}
	bL = L
a0:
	if bL != 0 {
		goto a1
	}
	bM = d4
a2:
	if bM != 0 {
		goto a3
	}
	aZ = L
a4:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aX == 1) != 0 {
		goto a5
	}
	bP = aZ
a6:
	ed = m.G1
	if ed == 0 {
		a0 = bP
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = m.G1
	if en == 1 {
		s = I
		t = aq
		u = g
		v = Y
		w = h
		x = ar
		y = i
		z = n
		A = 3
		goto b
	}
	c = a0
	goto R
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fK = *(*int64)(unsafe.Add(a, uint32(bJ)+4))
	L = dW
	aD = fK
	goto aW
k:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bR
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bQ
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = aD
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	a0 = 0
	goto h
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aX = d3
	goto aY
aZ:
	bL = bK
	goto a0
a1:
	bM = bK
	goto a2
a3:
	d6 = m.G1
	bN = 0
	if base.B2i32(d6 == bN)|base.B2i32(aX == bN) != 0 {
		goto a7
	}
	aY = L
a8:
	d9 = m.G1
	if d9 == 0 {
		a0 = aY
		goto h
	}
	aZ = aY
	goto a4
a7:
	m.StepsLeft = b - 1
	d7 = Fn1677(m, L, aD)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bQ = L
		bR = 0
		goto k
	}
	aY = d7
	goto a8
a5:
	m.StepsLeft = b - 1
	eb = Fn1662(m, aD)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ec = m.G1
	if ec == bO {
		bQ = aZ
		bR = bO
		goto k
	}
	bP = eb
	goto a6
S:
	if c == 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	as = ep
	goto T
U:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(l == 4) != 0 {
		goto a9
	}
	bU = h
ba:
	N = bU
	goto V
a9:
	bT = 0
	m.StepsLeft = b - 1
	es = Fn2304(m, g, h, bT, bT)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		s = I
		t = c
		u = g
		v = Y
		w = h
		x = as
		y = i
		z = n
		A = 4
		goto b
	}
	bU = es
	goto ba
W:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+30)))
	at = base.B2i32(ev&1 == 0)
	Z = as & 72
	goto X
Y:
	if at != 0 {
		ch = at
		goto ah
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if ex&4 != 0 {
		goto bb
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	bW = int32(uint32(ez) >> 4)
	if bW != 0 {
		goto bc
	}
	bX = 0
bd:
	j = bX
be:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if j&3 == 0 {
		O = j
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eB == 0 {
		goto bf
	}
	au = j + 1
	if au&3 == 0 {
		O = au
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eC == 0 {
		aa = au
		goto f
	}
	av = j + 2
	if av&3 == 0 {
		O = av
		goto e
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eD == 0 {
		aa = av
		goto f
	}
	bY = 3
	aw = j + bY
	if aw&bY == 0 {
		O = aw
		goto e
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eE == 0 {
		aa = aw
		goto f
	}
	a1 = j + 4
	if a1&3 != 0 {
		aa = a1
		goto f
	}
	O = a1
e:
	bZ = O - 5
	b0 = O - 4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 4
	b2 = bZ + b1
	a2 = b0 + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b4 = -2139062144
	if (16843008-b3|b3)&b4 == b4 {
		bZ = b2
		b0 = a2
		goto bg
	}
	b5 = b2
	a3 = a2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = 1
	b7 = b5 + b6
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eF != 0 {
		b5 = b7
		a3 = a3 + b6
		goto bh
	}
	aa = b7
f:
	b8 = aa - j
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b8
	ax = e + 4
	goto Z
bb:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	ey = Fn9825(m, bV)
	a = m.M
	b = m.StepsLeft
	j = ey + bV + 1
	goto be
bc:
	eA = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[25])))
	bX = eA
	goto bd
bf:
	b8 = 0
	goto bi
aa:
	b9 = 1
	m.StepsLeft = b - 1
	eH = Fn2255(m, g, 36, ax, b9)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == b9 {
		s = I
		t = c
		u = g
		v = ax
		w = N
		x = Z
		y = i
		z = n
		A = 5
		goto b
	}
	P = eH
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto ad
ae:
	ca = 0
	eL = m.G1
	if eL == 2 {
		goto bj
	}
	az = g
	aA = P
	r = N
	o = ca
bk:
	eU = m.G1
	if eU == 2 {
		goto bl
	}
	a4 = ca
bm:
	e1 = m.G1
	if e1 == 0 {
		goto bn
	}
	aB = aA
bo:
	e2 = m.G1
	if aB != 0 {
		goto bp
	}
	cb = 1
bq:
	a5 = 0
	e3 = m.G1
	if base.B2i32(e3 == a5)|base.B2i32(a4 == a5) != 0 {
		goto br
	}
	cc = a5
bs:
	if cc != 0 {
		goto bt
	}
bu:
	e5 = m.G1
	if e5 == 0 {
		goto bv
	}
	a6 = aB
bw:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(a4 == 1) != 0 {
		goto bx
	}
by:
	e9 = m.G1
	if e9 == 0 {
		goto c
	}
	p = a6
bz:
	fa = m.G1
	if fa == 0 {
		goto bA
	}
c:
	fp = m.G1
	if fp == 1 {
		s = I
		t = c
		u = g
		v = P
		w = N
		x = Z
		y = i
		z = n
		A = 6
		goto b
	}
	goto af
bj:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = eQ
	aA = eR
	r = eS
	o = eT
	goto bk
l:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cg
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = o
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto c
bl:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	a4 = e0
	goto bm
bn:
	if aA != 0 {
		p = aA
		goto bz
	}
	aB = base.B2i32(r == 0)
	goto bo
bp:
	cb = e2
	goto bq
br:
	cc = cb
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1657(m, az, r)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cf = aB
		cg = 0
		goto l
	}
	goto bu
bv:
	e6 = base.B2i32(o == 0)
	if o == 0 {
		goto c
	}
	a6 = e6
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1657(m, az, o)
	a = m.M
	b = m.StepsLeft
	cd = 1
	e8 = m.G1
	if e8 == cd {
		cf = a6
		cg = cd
		goto l
	}
	goto by
bA:
	if o != 0 {
		goto bB
	}
	a7 = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a7
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fe | ff&4194824
	ce = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ce < a7 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ce + 1
	goto c
bB:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fb | fc&4194824
	fd = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a7 = fd + 1
	goto bC
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(I)
	ft = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ft
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(Z != 0))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fu
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	if a8 != 0 {
		goto a
	}
	a9 = k + 84
	cj = a8
	goto al
am:
	m.StepsLeft = b - 1
	fw = Fn2326(m, k, 1232, a9)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		s = a9
		t = c
		u = g
		v = ci
		w = cj
		x = Z
		y = i
		z = n
		A = 7
		goto b
	}
	goto an
ap:
	if 62 < uint32(ba) {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = fL & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
	goto a
aq:
	m.G0 = e + 32
	goto ar
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, dk, dl, dm, dn, do, l, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var h, e, aR, i, af, bI, aS, bJ, ag, dy, dz, dA, dB, dC, dD, dE int32
	var j, dF, ah, ai, g, dG, aj, dH, bK, bL, bM, bN, aT, ak, dI, bO int32
	var dJ, b, aU, aV, dK, aW, dL, al, aX, dM, dN, dO, S, T, dP, aY int32
	var dQ, aZ, dR, a0, dS, dT, dU, dV, dW, bP, dX, dY, f, am, dZ, d0 int32
	var d1, d2, d3, d4, d5, bQ, d6, d7, an, bR, d8, d9, bS, ao, ea, bT int32
	var eb, a1, a2, a3, ec, bU, ed, ee, bV, ef, eg, eh, ei, ej, ek, el int32
	var em, bW, en, eo, ep, a4, bX, eq, bY, a5, er, bZ, A, w, es, et int32
	var ap, eu, b0, b1, a6, ev, U, ew, ex, ey, ez, eA, G, eB, eC, eD int32
	var eE, eF, eG, a7, k, b2, b3, a8, a9, eH, eI, eJ, eK, eL, eM, eN int32
	var ba, eO, aq, H, eP, b4, eQ, b5, eR, eS, ar, eT, b6, bb, V, eU int32
	var eV, eW, b7, eX, b8, bc, eY, bd, eZ, e0, b9, as, e1, ca, cb, at int32
	var e2, cc, cd, ce, cf, e3, e4, e5, e6, e7, e8, I, e9, fa, fb, cg int32
	var fc, au, fd, ch, be, fe, W, ff, fg, fh, fi, fj, X, fk, fl, fm int32
	var fn, fo, d, ci, cj, bf, av, fp, fq, fr, fs, ft, fu, fv, bg, fw int32
	var ck, x, aw, fx, fy, J, ax, fz, bh, fA, cl, cm, cn, ay, az, fB int32
	var co, cp, fC, fD, bi, fE, cq, fF, fG, fH, fI, cr, fJ, cs, ct, aA int32
	var aB, bj, bk, fK, fL, fM, aC, cu, cv, bl, fN, cw, fO, fP, fQ, bm int32
	var fR, fS, cx, cy, fT, cz, cA, cB, cC, cD, fU, fV, fW, fX, fY, fZ int32
	var Y, f0, f1, f2, K, f3, y, f4, cE, B, bn, f5, cF, f6, f7, cG int32
	var Z, cH, f8, cI, cJ, bo, bp, bq, br, f9, ga, gb, gc, gd, ge, cK int32
	var gf, gg, aD, aE, gh, gi, gj, gk, gl, gm, gn, gp, cL, gq, gr, cM int32
	var gs, gt, gu, gv, gw, gx, gy, gz, cN, gA, gB, gC, bs, gD, cO, aa int32
	var L, z, gE, gF, aF, cP, cQ, bt, gG, aG, cR, C, aH, aI, D, gH int32
	var cS, cT, bu, N, gI, gJ, gK, cU, bv, gL, cV, gM, gN, cW, gO, gP int32
	var cX, ab, O, gQ, bw, gR, cY, gS, gT, E, cZ, c0, c1, c2, bx, by int32
	var bz, bA, gU, gV, gW, gX, gY, gZ, c3, g0, g1, aJ, aK, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, c4, ha, hb, c5, hc, hd, he, hf, hg, hh, hi int32
	var hj, c6, hk, hl, hm, bB, hn, c7, ac, ad, P, F, ho, hp, bC, aL int32
	var c8, c9, da, db, dc, bD, dd, de, df, dg, hq, dh, Q, aM, di, bE int32
	var bF, ae, hr, hs, aN, ht, hu, hv, bG, hw, hx, bH, hy, hz, hA, dj int32
	var aO, aP, aQ, hB, n, o, p, q, r, s, t, u, hC, hD, hE, hF int32
	var hG, hH, v, hI, hJ, hK int32
	var hL, hM, hN, hO, hP int64
	R = 0
	dk = m.G1
	if dk == 2 {
		goto t
	}
	h = l0
	e = l1
	aR = l2
	i = l3
	af = l4
	bI = R
	aS = R
	bJ = R
	ag = R
u:
	dy = m.G1
	if dy == 2 {
		goto v
	}
	j = R
w:
	dF = m.G1
	if dF == 0 {
		goto x
	}
	ah = aR
	ai = bI
	g = bJ
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	aT = ai
	ak = aS
A:
	dI = m.G1
	bO = 0
	if base.B2i32(dI == bO)|base.B2i32(j == bO) != 0 {
		goto B
	}
C:
	b = ah
	aU = aT
	aV = ak
l:
	dK = m.G1
	if dK == 0 {
		goto D
	}
	al = aU
	aX = aV
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	S = aX
	T = ag
G:
	dP = m.G1
	if dP|T == 0 {
		goto H
	}
	aZ = al
I:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
	bY = aZ
K:
	a5 = bY
L:
	er = m.G1
	if er == 0 {
		goto M
	}
N:
	bZ = a5
	A = S
	w = T
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	ap = bZ
Q:
	eu = m.G1
	if eu == 0 {
		goto R
	}
	a6 = ap
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	au = a6
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	be = au
W:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
	y = A
Y:
	f4 = m.G1
	if f4 == 0 {
		goto Z
	}
	B = e
	bn = be
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ab
	}
	bp = B
	bq = bn
	br = g
ac:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 4) != 0 {
		goto ad
	}
	cO = br
ae:
	aa = bp
	L = bq
	z = cO
c:
	gE = m.G1
	if gE == 0 {
		goto af
	}
	C = aa
	aH = L
	aI = y
	D = z
e:
	gH = m.G1
	if gH == 0 {
		goto ag
	}
	bu = aH
	N = aI
ah:
	gI = m.G1
	if gI == 0 {
		goto ai
	}
	bv = bu
aj:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(j == 5) != 0 {
		goto ak
	}
	cW = bv
al:
	gO = m.G1
	if gO == 0 {
		goto am
	}
	cX = N
an:
	ab = cW
	O = cX
m:
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	bw = i
ap:
	gR = m.G1
	if gR == 0 {
		goto aq
	}
	by = bw
	bz = ab
	bA = O
ar:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(j == 6) != 0 {
		goto as
	}
	c7 = bA
at:
	ac = b
	ad = by
	P = bz
	F = c7
d:
	ho = m.G1
	if ho == 0 {
		goto au
	}
	da = ac
	db = ad
av:
	dc = C
	bD = da
	dd = db
	de = P
	df = F
	dg = D
aw:
	hq = m.G1
	if hq == 0 {
		goto ax
	}
	Q = dc
	aM = bD
	di = dd
	bE = de
	bF = df
	ae = dg
ay:
	hr = m.G1
	if hr == 0 {
		goto az
	}
	aN = di
aA:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(j == 7) != 0 {
		goto aB
	}
	bG = bE
aC:
	hw = m.G1
	if hw == 0 {
		goto aD
	}
	bH = aN
aE:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(j == 8) != 0 {
		goto aF
	}
	dj = Q
aG:
	aO = dj
	aP = aM
	aQ = bG
f:
	hB = m.G1
	if hB == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 36
	do = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	du = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(l)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = dp
	e = dx
	aR = dq
	i = dr
	af = ds
	bI = dt
	aS = du
	bJ = dv
	ag = dw
	goto u
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = u
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 36
	m.StepsLeft = c
	return 0
v:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	j = dE
	goto w
x:
	ah = 17928280
	ai = base.B2i32(e == 0)
	g = aR + 1
	goto y
z:
	if ai != 0 {
		b = ah
		aU = ai
		aV = aS
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+120))
	dH = base.B2i32(aj == 0)
	if aj == 0 {
		bM = dH
		goto n
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	bL = base.B2i32(uint32(bK) <= uint32(g))
	if uint32(bK) <= uint32(g) {
		bM = bL
		goto n
	}
	b = aj + g*40
	aU = bL
	aV = aj
	goto l
n:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(bN)+64)) = 25
	aT = bM
	ak = bN
	goto A
B:
	m.StepsLeft = c - 1
	Fn1725(m, ak, 25)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		n = e
		o = ah
		p = i
		q = aT
		r = ak
		s = g
		t = ag
		u = 0
		goto a
	}
	goto C
D:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aW&8192 != 0 {
		goto aI
	}
aJ:
	al = base.B2i32(e == 0)
	aX = aW
	goto E
aI:
	dL = aW&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dL)
	goto aJ
F:
	if al != 0 {
		bZ = al
		A = aX
		w = ag
		goto O
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	S = dO
	T = dN
	goto G
H:
	aY = 0
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+83)))
	if dQ == aY {
		a5 = aY
		goto L
	}
	aZ = aY
	goto I
J:
	a0 = 0
	dS = m.G1
	if dS == 2 {
		goto aK
	}
	f = S
	am = T
aL:
	dZ = m.G1
	if dZ == 2 {
		goto aM
	}
	bQ = a0
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
	an = a0
	bR = a0
aP:
	d8 = m.G1
	if d8 == 0 {
		goto aQ
	}
	a3 = am
aR:
	ec = m.G1
	bU = 0
	if base.B2i32(ec == bU)|base.B2i32(bQ == bU) != 0 {
		goto aS
	}
aT:
	ee = m.G1
	if ee == 0 {
		goto aU
	}
	bV = a3
aV:
	ef = m.G1
	if ef == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bX = 1
	eq = m.G1
	if eq == bX {
		n = e
		o = b
		p = i
		q = aZ
		r = S
		s = g
		t = T
		u = bX
		goto a
	}
	bY = a4
	goto K
aK:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bP)))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	f = dX
	am = dY
	goto aL
aX:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = f
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = a3
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	a4 = 0
	goto g
aM:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bQ = d5
	goto aN
aO:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	an = d7
	bR = base.B2i32(am == 3082)
	goto aP
aQ:
	if bR|an&255 == 0 {
		bV = am
		goto aV
	}
	d9 = base.B2i32(an&255 == 0)
	if an&255 == 0 {
		a2 = d9
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bS != 0 {
		a2 = bS
		goto o
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = ao
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ao)
	ea = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bT = ea - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bT
	if bT == ao {
		goto aY
	}
	a1 = ao
aZ:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(a1)
	a2 = a1
o:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a3 = a2
	goto aR
aY:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	a1 = eb
	goto aZ
aS:
	m.StepsLeft = c - 1
	Fn1725(m, f, 7)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aX
	}
	goto aT
aU:
	a4 = 7
	goto g
aW:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a4 = bV & eg
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a5
	goto N
P:
	et = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ap = base.B2i32(et == 0)
	goto Q
R:
	if ap != 0 {
		C = e
		aH = ap
		aI = A
		D = g
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b1 = base.B2i32(b0 != 2)
	if b0 != 2 {
		C = e
		aH = b1
		aI = A
		D = g
		goto e
	}
	a6 = b1
	goto S
T:
	U = 0
	ew = m.G1
	if ew == 2 {
		goto a0
	}
	a7 = h
	k = b
	b2 = U
	b3 = U
	a8 = U
	a9 = U
a1:
	eH = m.G1
	if eH == 2 {
		goto a2
	}
	ba = U
a3:
	eO = m.G1
	if eO == 0 {
		goto a4
	}
	aq = b2
	H = b3
a5:
	eP = m.G1
	if aq != 0 {
		goto a6
	}
	b4 = 1
a7:
	if b4 == 0 {
		at = H
		goto h
	}
	eQ = m.G1
	b5 = 0
	if base.B2i32(eQ == b5)|base.B2i32(ba == b5) != 0 {
		goto a8
	}
	ar = a9
a9:
	eT = m.G1
	if eT == 0 {
		goto ba
	}
	bb = aq
	V = a8
bb:
	eU = m.G1
	if eU == 0 {
		goto bc
	}
	bc = bb
bd:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ba == 1) != 0 {
		goto be
	}
	b9 = bc
bf:
	as = b9
i:
	e1 = m.G1
	if e1 == 0 {
		goto bg
	}
	cb = H
bh:
	at = cb
h:
	e2 = m.G1
	if e2 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fc = m.G1
	if fc == 1 {
		n = e
		o = b
		p = i
		q = a6
		r = A
		s = g
		t = w
		u = 2
		goto a
	}
	au = cg
	goto U
a0:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 24
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a7 = eB
	k = eG
	b2 = eC
	b3 = eD
	a8 = eE
	a9 = eF
	goto a1
q:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cf
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ce
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 24
	cg = 0
	goto p
a2:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	ba = eN
	goto a3
a4:
	hL = int64(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	aq = base.B2i32(int64(1)<<(uint(hL)%64)&281474976776193 == 0)
	H = 0
	goto a5
a6:
	b4 = eP
	goto a7
a8:
	m.StepsLeft = c - 1
	eR = Fn1783(m, k)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		cc = aq
		cd = a8
		ce = a9
		cf = 0
		goto q
	}
	ar = eR
	goto a9
ba:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	bb = base.B2i32(b6&2 == 0)
	V = b6
	goto bb
bc:
	if bb != 0 {
		goto bj
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if eV == 1 {
		eW = *(*int32)(unsafe.Add(a, uint32(k)+12))
		as = eW
		goto i
	}
bj:
	if V&16 != 0 {
		goto bk
	}
	b8 = V & 1
	if b8 != 0 {
		at = H
		goto h
	}
	bc = b8
	goto bd
bk:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V&1024 == 0 {
		as = b7
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	as = b7 + eX
	goto i
be:
	bd = 1
	m.StepsLeft = c - 1
	eZ = Fn1787(m, k, bd)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == bd {
		cc = bc
		cd = V
		ce = ar
		cf = bd
		goto q
	}
	b9 = eZ
	goto bf
bg:
	if as < 17 {
		at = H
		goto h
	}
	hM = *(*int64)(unsafe.Add(a, uint32(ar)))
	ca = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hN = *(*int64)(unsafe.Add(a, uint32(ca)+56))
	hO = *(*int64)(unsafe.Add(a, uint32(ar+8)))
	hP = *(*int64)(unsafe.Add(a, uint32(ca - -64)))
	cb = base.B2i32(hM^hN|(hO^hP) == 0)
	goto bh
bi:
	cg = at
	goto p
V:
	ch = base.B2i32(au == 0)
	if au == 0 {
		C = e
		aH = ch
		aI = A
		D = g
		goto e
	}
	be = ch
	goto W
X:
	W = 0
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	d = b
	ci = W
	cj = W
	bf = W
	av = W
bm:
	fp = m.G1
	if fp == 2 {
		goto bn
	}
	bg = W
bo:
	fw = m.G1
	if fw == 0 {
		goto bp
	}
	x = ci
	aw = cj
bq:
	fx = m.G1
	if fx == 0 {
		goto br
	}
	J = aw
	ax = bf
bs:
	fz = m.G1
	if fz == 0 {
		goto bt
	}
	ay = ax
	az = av
bu:
	fB = m.G1
	co = 0
	if base.B2i32(fB == co)|base.B2i32(bg == co) != 0 {
		goto bv
	}
	bi = x
bw:
	fE = m.G1
	if fE == 0 {
		goto bx
	}
	cs = bi
	ct = J
by:
	aA = cs
	aB = ct
	bj = ay
	bk = az
r:
	fK = m.G1
	if fK == 0 {
		goto bz
	}
	aC = aA
	cu = aB
	cv = bj
	bl = bk
bA:
	fN = m.G1
	if fN == 0 {
		goto bB
	}
bC:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(bg == 1) != 0 {
		goto bD
	}
	cx = bl
bE:
	cy = cx
bF:
	fT = m.G1
	if fT == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f3 = m.G1
	if f3 == 1 {
		n = e
		o = b
		p = i
		q = be
		r = A
		s = g
		t = w
		u = 3
		goto a
	}
	y = K
	goto Y
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	fl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = fk
	ci = fo
	cj = fl
	bf = fm
	av = fn
	goto bm
s:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cD
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cC
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 20
	K = 0
	goto b
bn:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	bg = fv
	goto bo
bp:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	x = ck
	aw = base.B2i32(ck&18 == 0)
	goto bq
br:
	if aw != 0 {
		aC = x
		cu = aw
		cv = bf
		bl = av
		goto bA
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = fy
	ax = base.B2i32(x&1024 == 0)
	goto bs
bt:
	if ax != 0 {
		aA = x
		aB = J
		bj = ax
		bk = av
		goto r
	}
	bh = 0
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = fA + J
	if cl <= bh {
		goto bH
	}
	cn = cl
bI:
	ay = cn
	az = bh
	goto bu
bH:
	cm = 1
	if x&16 == 0 {
		aA = x
		aB = J
		bj = cm
		bk = bh
		goto r
	}
	cn = cm
	goto bI
bv:
	cp = 1
	m.StepsLeft = c - 1
	fC = Fn1719(m, d, ay, cp)
	a = m.M
	c = m.StepsLeft
	fD = m.G1
	if fD == cp {
		cz = x
		cA = J
		cB = ay
		cC = az
		cD = 0
		goto s
	}
	bi = fC
	goto bw
bx:
	if bi != 0 {
		cy = az
		goto bF
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq != 0 {
		goto bJ
	}
bK:
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = fH + fI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cr
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	cs = fJ & -1537
	ct = cr
	goto by
bJ:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, fF+fG, int32(0), cq)
	goto bK
bz:
	fL = aA | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fL)
	if aB != 0 {
		fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
		K = fM
		goto b
	}
	K = 0
	goto b
bB:
	cw = 514
	if aC&cw != cw {
		goto bL
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if fO == 1 {
		fP = *(*int32)(unsafe.Add(a, uint32(d)+8))
		K = fP
		goto b
	}
bL:
	if aC&1 == 0 {
		goto bC
	}
	K = 0
	goto b
bD:
	bm = 1
	m.StepsLeft = c - 1
	fR = Fn1670(m, d, bm)
	a = m.M
	c = m.StepsLeft
	fS = m.G1
	if fS == bm {
		cz = aC
		cA = cu
		cB = cv
		cC = bl
		cD = bm
		goto s
	}
	cx = fR
	goto bE
bG:
	K = cy
	goto b
Z:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	B = cE
	bn = base.B2i32(cE&2 == 0)
	goto aa
ab:
	if bn != 0 {
		goto bM
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	f6 = base.B2i32(cF != 1)
	if cF == 1 {
		f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aa = B
		L = f6
		z = f7
		goto c
	}
bM:
	cG = 0
	Z = base.B2i32(B&16 == cG)
	if Z == cG {
		goto bN
	}
	cJ = 0
	bo = B & 1
	if bo != 0 {
		aa = bo
		L = Z
		z = cJ
		goto c
	}
	bp = bo
	bq = Z
	br = cJ
	goto ac
bN:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f8 = base.B2i32(B&1024 == 0)
	if B&1024 == 0 {
		aa = f8
		L = Z
		z = cH
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = cI
	L = Z
	z = cH + cI
	goto c
ad:
	ga = m.G1
	if ga == 2 {
		goto bO
	}
	aD = b
	aE = 1
bP:
	gh = m.G1
	gi = m.G1
	if gi == 2 {
		goto bQ
	}
	cL = 0
bR:
	if base.B2i32(gh == 0)|base.B2i32(cL == 0) != 0 {
		goto bS
	}
	cM = aE
bT:
	gs = m.G1
	if gs == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gD = m.G1
	if gD == 1 {
		n = bp
		o = b
		p = i
		q = bq
		r = y
		s = br
		t = w
		u = 4
		goto a
	}
	cO = bs
	goto ae
bO:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(cK)))
	gg = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aD = gf
	aE = gg
	goto bP
bV:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aD
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = aE
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 8
	bs = 0
	goto j
bQ:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cL = gp
	goto bR
bS:
	m.StepsLeft = c - 1
	gq = Fn1670(m, aD, aE)
	a = m.M
	c = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bV
	}
	cM = gq
	goto bT
bU:
	if cM != 0 {
		gt = *(*int32)(unsafe.Add(a, uint32(aD)+12))
		bs = gt
		goto j
	}
	bs = 0
	goto j
af:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if gF != 0 {
		goto bW
	}
	aG = 16
bX:
	cR = 16
	*(*int32)(unsafe.Add(a, uint32(af))) = z + (aG ^ -1)
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + y + 1
	aO = aG - cR
	aP = 0
	aQ = y + cR
	goto f
bW:
	aF = 17
	cP = L
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cQ = base.B2i32(aF != z)
	if cQ == 0 {
		goto bZ
	}
	bt = aF + 1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+y))))
	if gG != 0 {
		aF = bt
		cP = bt
		goto bY
	}
	aG = bt - 1
	goto bX
bZ:
	dc = cQ
	bD = 20
	dd = i
	de = cP
	df = y
	dg = z
	goto aw
ag:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	cT = 514
	bu = base.B2i32(cS&cT != cT)
	N = cS
	goto ah
ai:
	if bu != 0 {
		goto b0
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if gJ == 1 {
		gK = *(*int32)(unsafe.Add(a, uint32(b)+8))
		ab = gK
		O = N
		goto m
	}
b0:
	cU = 0
	if N&1 != 0 {
		ab = cU
		O = N
		goto m
	}
	bv = cU
	goto aj
ak:
	cV = 1
	m.StepsLeft = c - 1
	gM = Fn1670(m, b, cV)
	a = m.M
	c = m.StepsLeft
	gN = m.G1
	if gN == cV {
		n = C
		o = b
		p = i
		q = bv
		r = N
		s = D
		t = w
		u = 5
		goto a
	}
	cW = gM
	goto al
am:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	cX = gP
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	bw = base.B2i32(O&2 == 0)
	goto ap
aq:
	if bw != 0 {
		goto b1
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	gS = base.B2i32(cY != 1)
	if cY == 1 {
		gT = *(*int32)(unsafe.Add(a, uint32(b)+12))
		ac = b
		ad = gS
		P = ab
		F = gT
		goto d
	}
b1:
	E = O & 65535
	if O&16 != 0 {
		goto b2
	}
	c2 = 0
	bx = E & 1
	if bx != 0 {
		ac = b
		ad = bx
		P = E
		F = c2
		goto d
	}
	by = bx
	bz = E
	bA = c2
	goto ar
b2:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c0 = base.B2i32(E&1024 == 0)
	if E&1024 == 0 {
		ac = b
		ad = c0
		P = E
		F = cZ
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = c1
	ad = c0
	P = E
	F = cZ + c1
	goto d
as:
	gV = m.G1
	if gV == 2 {
		goto b3
	}
	aJ = b
	aK = 1
b4:
	g2 = m.G1
	g3 = m.G1
	if g3 == 2 {
		goto b5
	}
	c4 = 0
b6:
	if base.B2i32(g2 == 0)|base.B2i32(c4 == 0) != 0 {
		goto b7
	}
	c5 = aK
b8:
	hc = m.G1
	if hc == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hn = m.G1
	if hn == 1 {
		n = C
		o = b
		p = by
		q = bz
		r = bA
		s = D
		t = w
		u = 6
		goto a
	}
	c7 = bB
	goto at
b3:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aJ = g0
	aK = g1
	goto b4
ca:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = 0
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aK
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 8
	bB = 0
	goto k
b5:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	c4 = g9
	goto b6
b7:
	m.StepsLeft = c - 1
	ha = Fn1670(m, aJ, aK)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto ca
	}
	c5 = ha
	goto b8
b9:
	if c5 != 0 {
		hd = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
		bB = hd
		goto k
	}
	bB = 0
	goto k
au:
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	hp = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if hp == 0 {
		goto cb
	}
	aL = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c9 = base.B2i32(c8 == aL)
	if c8 == aL {
		Q = C
		aM = aL
		di = c9
		bE = P
		bF = F
		ae = D
		goto ay
	}
	da = aL
	db = c9
	goto av
cb:
	bC = 0
	aO = bC
	aP = bC
	aQ = bC
	goto f
ax:
	dh = 0
	aO = dh
	aP = bD
	aQ = dh
	goto f
az:
	hs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = ae + hs
	goto aA
aB:
	m.StepsLeft = c - 1
	hu = Fn1727(m, Q, aN)
	a = m.M
	c = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		n = Q
		o = aM
		p = aN
		q = bE
		r = bF
		s = ae
		t = w
		u = 7
		goto a
	}
	bG = hu
	goto aC
aD:
	hx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = ae + hx
	goto aE
aF:
	m.StepsLeft = c - 1
	hz = Fn1816(m, Q, bH)
	a = m.M
	c = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		n = Q
		o = aM
		p = bH
		q = bG
		r = bF
		s = ae
		t = w
		u = 8
		goto a
	}
	dj = hz
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = aQ
	m.StepsLeft = c
	return aP
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aJ, aK, aL, aM, aN, s, aO, aP, aQ, aR, aS, aT, ag, R, x int32
	var d, ah, ai, aU, aV, aW, aX, aY, aZ, a0, f, a1, aj, S, j, e int32
	var a2, a3, y, a4, ak, a5, al, a6, a7, B, a8, a9, T, ba, bb, C int32
	var bc, bd, D, be, bf, am, bg, z, bh, bi, bj, E, bk, bl, bm, k int32
	var bn, bo, F, bp, bq, br, U, bs, bt, bu, V, bv, bw, bx, t, an int32
	var ao, ap, W, by, bz, A, bA, bB, bC, G, bD, H, c, I, bE, u int32
	var X, g, h, aq, Y, J, K, Z, ar, bF, bG, L, aa, as, bH, bI int32
	var at, bJ, ab, au, bK, av, ac, ad, aw, i, l, n, ax, bL, N, O int32
	var bM, bN, P, bO, bP, bQ, ae, bR, bS, bT, bU, bV, ay, az, aA, bW int32
	var bX, Q, bY, bZ, b0, aB, aC, aD, aE, b1, af, b2, o, p, q, r int32
	var b3, b4, b5, b6, b7, b8, v, b9, ca, cb int32
	var aF, aG, aH, aI int64
	_, _, _, _ = bt, bw, bS, bU
	w = 0
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	ag = l0
	R = l1
	x = l2
	d = l3
	ah = w
	ai = w
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	f = w
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	S = ag
	j = ah
	e = ai
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	y = S
q:
	a4 = m.G1
	if y != 0 {
		goto r
	}
	ak = 1
s:
	if ak == 0 {
		T = y
		goto e
	}
	a5 = m.G1
	al = 0
	if base.B2i32(a5 == al)|base.B2i32(f == al) != 0 {
		goto t
	}
	B = y
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	T = B
e:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	C = T
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	D = C
z:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	z = D
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	E = j
D:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	k = E
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	F = z
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	U = F
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	ap = U
	W = k
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	A = ap
N:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	G = W
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	H = A
	c = G
	I = e
c:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	N = H
	O = I
S:
	bM = m.G1
	if bM == 0 {
		goto T
	}
	P = N
U:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	ae = P
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	az = ae
Y:
	aA = az
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	Q = aA
ab:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	b0 = m.G1
	if b0 != 0 {
		goto ae
	}
	aB = 1
af:
	aC = aB
	aD = c
	aE = O
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	af = aD
f:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = aO
	R = aT
	x = aP
	d = aQ
	ah = aR
	ai = aS
	goto k
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = r
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f = a0
	goto m
n:
	aj = 1
	S = aj
	j = x & aj
	e = 0
	goto o
p:
	if j != 0 {
		aC = S
		aD = j
		aE = e
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	y = a3
	goto q
r:
	ak = a4
	goto s
t:
	m.StepsLeft = b - 1
	a6 = Fn1661(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = y
		p = j
		q = e
		r = 0
		goto a
	}
	B = a6
	goto u
v:
	a9 = base.B2i32(B == 0)
	if B == 0 {
		T = a9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
w:
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.B2i32(bb == 0)
	goto x
y:
	if C != 0 {
		ap = C
		W = j
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, _consts[11]))
	D = bd
	goto z
A:
	m.StepsLeft = b - 1
	bf = m.T0[D].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	am = 1
	bg = m.G1
	if bg == am {
		o = D
		p = j
		q = e
		r = am
		goto a
	}
	z = bf
	goto B
C:
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(bi) <= 7 {
		goto aj
	}
ak:
	aF = *(*int64)(unsafe.Add(a, _consts[13]))
	if aF <= 0 {
		goto d
	}
	aG = base.I64_extend_i32_s(z)
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if aF-aG <= aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
d:
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	E = bj
	goto D
aj:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	aI = *(*int64)(unsafe.Add(a, _consts[17]))
	if aI == 0 {
		goto d
	}
	if aH < aI-aG {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
E:
	m.StepsLeft = b - 1
	bl = m.T0[E].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = z
		p = E
		q = e
		r = 2
		goto a
	}
	k = bl
	goto F
G:
	if k != 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[18]))
		F = bo
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
I:
	m.StepsLeft = b - 1
	bq = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = F
		p = k
		q = e
		r = 3
		goto a
	}
	U = bq
	goto J
K:
	bt = 18705640
	bu = *(*int32)(unsafe.Add(a, _consts[14]))
	V = bu + U
	*(*int32)(unsafe.Add(a, _consts[14])) = V
	bv = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(bv) < uint32(V) {
		goto am
	}
an:
	bw = 18705676
	bx = *(*int32)(unsafe.Add(a, _consts[20]))
	t = bx + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = t
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = base.B2i32(uint32(t) <= uint32(an))
	if uint32(t) <= uint32(an) {
		H = t
		c = k
		I = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	H = t
	c = k
	I = ao
	goto c
am:
	*(*int32)(unsafe.Add(a, _consts[19])) = V
	goto an
M:
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	A = bz
	goto N
O:
	m.StepsLeft = b - 1
	bB = m.T0[A].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = A
		p = W
		q = e
		r = 4
		goto a
	}
	G = bB
	goto P
Q:
	if G != 0 {
		H = A
		c = G
		I = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
R:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	if x <= 0 {
		af = c
		goto f
	}
	u = 0
	X = w
	g = 1
	h = w
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = R + X<<2
	Y = *(*int32)(unsafe.Add(a, uint32(aq)))
	if Y == 0 {
		i = u
		l = g
		n = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	K = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(K+Y))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))))
	if Z == ar {
		goto aq
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[23]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[23]))))
	if bF == bG {
		goto g
	}
	L = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(L+Y))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[28]))))
	if aa == as {
		goto as
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[23]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))))
	if bH == bI {
		goto h
	}
	i = u
	l = g
	n = h
b:
	if n != 0 {
		goto at
	}
	if i != 0 {
		af = c
		goto f
	}
au:
	ax = 0
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
	N = base.B2i32(bL == ax)
	O = ax
	goto S
g:
	K = K + 1
	goto ap
i:
	aw = X + 2
	if aw < x {
		X = aw
		g = ac
		h = ad
		goto ao
	}
	i = 1
	l = ac
	n = ad
	goto b
av:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if au&254 != 48 {
		goto aw
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if bK != 0 {
		goto ax
	}
	av = base.B2i32(au == 48)
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	ac = av
	ad = h
	goto i
aq:
	if Z == 0 {
		goto av
	}
	goto g
h:
	L = L + 1
	goto ar
ay:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if 2 < uint32((at-48)&255) {
		goto az
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if bJ != 0 {
		goto aA
	}
	if at&255 != 48 {
		goto aB
	}
	ab = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	ac = g
	ad = ab
	goto i
as:
	if aa == 0 {
		goto ay
	}
	goto h
az:
	i = u
	l = g
	n = h
	goto b
aA:
	i = u
	l = g
	n = h
	goto b
aB:
	ab = 2
	goto aC
aw:
	i = u
	l = g
	n = h
	goto b
ax:
	i = u
	l = g
	n = h
	goto b
at:
	if i&l == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b
	return 0
T:
	if N != 0 {
		aA = N
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	P = bN
	goto U
V:
	m.StepsLeft = b - 1
	bP = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = P
		p = c
		q = O
		r = 5
		goto a
	}
	ae = bP
	goto W
X:
	bS = 18705640
	bT = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bT - ae
	bU = 18705676
	bV = *(*int32)(unsafe.Add(a, _consts[20]))
	ay = bV - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = ay
	az = ay
	goto Y
aa:
	bX = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = bX
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		o = Q
		p = c
		q = O
		r = 6
		goto a
	}
	goto ad
ae:
	aB = Q
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	m.StepsLeft = b
	return aC
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	m.StepsLeft = b
	return 0
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, cN, cO, cP, cQ, cR, g, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var C, s, D, bf, bg, bh, bi, bj, bk, c1, c2, c3, c4, c5, c6, c7 int32
	var y, c8, c9, ab, av, bl, d, bm, aw, bn, bo, bp, bq, k, ax, br int32
	var bs, bt, ay, bu, E, bv, ac, bw, az, bx, by, aA, ad, bz, bA, bB int32
	var bC, bD, bE, da, bF, l, db, F, ae, af, G, aB, e, aC, t, dc int32
	var dd, bG, bH, aD, bI, de, bJ, bK, bL, ag, aE, aF, aG, aH, df, bM int32
	var dg, dh, j, b, H, bN, u, di, bO, bP, ah, x, z, dj, dk, bQ int32
	var dl, dm, A, I, dn, bR, do, dp, bS, dq, ai, dr, bT, aj, ds, dt int32
	var du, B, dv, dw, dx, bU, aI, aJ, ak, dy, dz, bV, aK, aL, aM, dA int32
	var bW, aN, bX, dB, dC, aO, aP, aQ, f, aR, aS, bY, J, bZ, n, aT int32
	var b0, b1, b2, aU, b3, K, b4, al, b5, aV, b6, b7, aW, am, b8, b9 int32
	var ca, cb, cc, cd, dD, ce, o, dE, L, N, an, dF, cf, cg, ch, ci int32
	var ao, aX, aY, aZ, a0, a1, dG, cj, a2, dH, dI, dJ, O, dK, ck, dL int32
	var a3, dM, dN, p, q, a4, cl, cm, cn, a5, co, P, cp, ap, cq, a6 int32
	var cr, cs, a7, aq, ct, cu, cv, cw, cx, cy, dO, cz, r, cA, dP, dQ int32
	var cB, dR, dS, cC, dT, a8, a9, cD, dU, dV, dW, Q, R, S, T, U int32
	var V, W, X, Y, dX, dY, dZ, d0, d1, d2, h, d3, d4, d5 int32
	var ba, d6, d7, d8, cE, cF, cG, cH, ar, cI, cJ, cK, i, as, bb, at int64
	var v, bc, bd, be, d9, cL, au, cM, Z, aa int64
	w = 0
	ba = 0
	cN = m.G1
	if cN == 2 {
		goto j
	}
	C = l0
	s = l1
	D = l2
	bf = w
	bg = w
	bh = w
	bi = w
	bj = w
	bk = w
	cE = ba
	cF = ba
	cG = ba
k:
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	y = w
m:
	c8 = m.G1
	if c8 == 0 {
		goto n
	}
	af = bf
	G = bg
	aB = bh
	e = bi
	aC = bj
	t = bk
	i = cE
	as = cF
	bb = cG
o:
	dc = m.G1
	if dc == 0 {
		goto p
	}
	ag = C
	aE = s
	aF = D
	aG = af
	aH = G
q:
	df = m.G1
	bM = 0
	if base.B2i32(df == bM)|base.B2i32(y == bM) != 0 {
		goto r
	}
s:
	dh = m.G1
	if dh == 0 {
		goto e
	}
	j = ag
	b = aE
	H = aF
	bN = aG
	u = aH
t:
	di = m.G1
	if di == 0 {
		goto u
	}
	ah = bN
	x = aB
	z = aC
v:
	dj = m.G1
	if dj == 0 {
		goto w
	}
	A = H
	I = ah
	v = as
x:
	dn = m.G1
	if I != 0 {
		goto y
	}
	bR = 1
z:
	if bR != 0 {
		goto A
	}
	aj = I
B:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(y == 2) != 0 {
		goto C
	}
	B = x
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	bU = A
F:
	aI = bU
	aJ = aj
	ak = B
	bc = v
G:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	aK = aI
	aL = aJ
	aM = ak
	bd = bc
h:
	dA = m.G1
	if dA == 0 {
		goto I
	}
J:
	bW = aK
	aN = aL
	bX = aM
	be = bd
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
	ao = bW
	aX = aN
	aY = u
	aZ = bX
	a0 = z
	a1 = t
M:
	dG = m.G1
	if ao != 0 {
		goto N
	}
	cj = 1
O:
	if cj != 0 {
		goto P
	}
	a3 = aY
	au = i
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	cA = a3
	cM = au
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	a8 = j
	a9 = b
	cD = cA
U:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(y == 4) != 0 {
		goto V
	}
e:
	dW = m.G1
	if dW == 0 {
		goto W
	}
X:
	m.StepsLeft = c
	return
j:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 60
	cR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d6 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d7 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	d8 = *(*int64)(unsafe.Add(a, uint32(g)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = cS
	s = c0
	D = cT
	bf = cU
	bg = cV
	bh = cW
	bi = cX
	bj = cY
	bk = cZ
	cE = d6
	cF = d7
	cG = d8
	goto k
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = Y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = bb
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 60
	m.StepsLeft = c
	return
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	y = c7
	goto m
n:
	c9 = m.G0
	ab = c9 - 48
	m.G0 = ab
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	cH = *(*int64)(unsafe.Add(a, uint32(s)+24))
	d = bl + base.I32_wrap_i64(cH)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aw = bm & 255
	if 0 <= bm {
		F = aw
		ae = d
		ar = 1
		goto f
	}
	bn = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bo = bn & 255
	if 0 <= bn {
		goto Y
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= bp {
		goto Z
	}
	k = ab + 40
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ax {
		goto aa
	}
	br = 255
	bs = ax & br
	bt = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ay = bt & br
	if 0 <= bt {
		goto ab
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	E = (bu&127 | bs<<14) & 2080895
	if 0 <= bu {
		goto ac
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	ac = (ay<<14 | bv&127) & 2080895
	if 0 <= bv {
		goto ad
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	az = bw | E<<14
	bx = base.I32_extend8_s(bw)
	if 0 <= bx {
		goto ae
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	aA = by&255 | ac<<14
	ad = ac | E<<7
	if 0 <= by {
		goto af
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	bA = bz&255 | az<<14
	if 0 <= bz {
		goto ag
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	bD = bC&255 | aA<<14
	bE = bA & 2080895
	if 0 <= bC {
		goto ah
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bF = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD<<8&532709120|(da|bE<<(uint(bF)%32))) | base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|ad<<4)<<32
	l = 9
a:
	db = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	F = db & 2147483647
	ae = d
	ar = base.I64_extend_i32_u(l)
f:
	cI = ar + cH
	cJ = cI + base.I64_extend_i32_u(F)
	cK = int64(*(*int32)(unsafe.Add(a, uint32(av)+8)))
	af = base.B2i32(cK < cJ)
	G = F
	aB = av
	e = ab
	aC = ae
	t = bl
	i = cJ
	as = cK
	bb = cI
	goto o
Y:
	F = bo | aw<<7&16256
	ae = d
	ar = 2
	goto f
Z:
	bq = bo << 7 & 16256
	F = bq | aw<<14&2080768 | bp
	ae = bq
	ar = 3
	goto f
aa:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ax) & 255
	l = 1
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bs<<7&16256 | ay)
	l = 2
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(E | ay<<7&16256)
	l = 3
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(ac | E<<7)
	l = 4
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(az|ac<<7) | base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
	l = 5
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aA|az<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
	l = 6
	goto a
ag:
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bA&-266354561|aA<<(uint(bB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ad)>>11))<<32
	l = bB
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bD&-266354561|bE<<7) | base.I64_extend_i32_u(int32(uint32(ad)>>4))<<32
	l = 8
	goto a
p:
	if af != 0 {
		aD = af
		goto i
	}
	dd = base.B2i32(G == 0)
	if G == 0 {
		aD = dd
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+76))
	bH = base.B2i32(D <= bG)
	if D <= bG {
		j = C
		b = s
		H = D
		bN = bH
		u = G
		goto t
	}
	aD = bH
i:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = 267
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(de)))
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	ag = bK
	aE = bJ
	aF = bL
	aG = aD
	aH = bI
	goto q
r:
	m.StepsLeft = c - 1
	Fn2841(m, ag, 16980395, e)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		Q = ag
		R = aE
		S = aF
		T = aG
		U = aH
		V = aB
		W = aC
		X = t
		Z = i
		aa = as
		Y = 0
		goto d
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bO = H + u
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = bO
	x = bP
	z = base.B2i32(uint32(bP) < uint32(bO))
	goto v
w:
	if z == 0 {
		goto ai
	}
	if x != 0 {
		goto aj
	}
	bQ = 64
ak:
	at = base.I64_extend_i32_s(bQ)
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(at) < uint64(base.I64_extend_i32_u(ah)) {
		at = at << 1
		goto al
	}
	dl = *(*int32)(unsafe.Add(a, _consts[26]))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = dm
	I = dl
	v = at
	goto x
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aI = H
	aJ = ah
	ak = dk
	bc = as
	goto G
aj:
	bQ = x
	goto ak
y:
	bR = dn
	goto z
A:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(y == 1) != 0 {
		goto am
	}
	ai = I
an:
	dr = m.G1
	if ai != 0 {
		goto ao
	}
	bT = 1
ap:
	if bT == 0 {
		aK = A
		aL = ai
		aM = x
		bd = v
		goto h
	}
	aj = ai
	goto B
am:
	m.StepsLeft = c - 1
	dp = Fn1661(m)
	a = m.M
	c = m.StepsLeft
	bS = 1
	dq = m.G1
	if dq == bS {
		Q = j
		R = b
		S = A
		T = I
		U = u
		V = x
		W = z
		X = t
		Z = i
		aa = v
		Y = bS
		goto d
	}
	ai = dp
	goto an
ao:
	bT = dr
	goto ap
C:
	m.StepsLeft = c - 1
	dt = Fn1665(m, A, v)
	a = m.M
	c = m.StepsLeft
	du = m.G1
	if du == 1 {
		Q = j
		R = b
		S = A
		T = aj
		U = u
		V = x
		W = z
		X = t
		Z = i
		aa = v
		Y = 2
		goto d
	}
	B = dt
	goto D
E:
	dw = base.B2i32(B == 0)
	if B == 0 {
		aK = dw
		aL = aj
		aM = B
		bd = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(v)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bU = dx
	goto F
H:
	if u != 0 {
		goto aq
	}
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = u + dz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = bV
	aN = aJ
	bX = ak
	be = bc
	goto K
aq:
	base.MemoryCopy(m, aI+ak, t+base.I32_wrap_i64(bb), u)
	goto ar
I:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 7
	goto J
L:
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(i)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ <= aO {
		goto as
	}
	f = aO + t
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aS = aR & 255
	if 0 <= aR {
		L = 1
		N = aS
		an = aR
		goto g
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	J = bY & 255
	if 0 <= bY {
		goto at
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= bZ {
		goto au
	}
	n = e + 40
	aT = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aT {
		goto av
	}
	b0 = 255
	b1 = aT & b0
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aU = b2 & b0
	if 0 <= b2 {
		goto aw
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	K = (b3&127 | b1<<14) & 2080895
	if 0 <= b3 {
		goto ax
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	al = (aU<<14 | b4&127) & 2080895
	if 0 <= b4 {
		goto ay
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aV = b5 | K<<14
	b6 = base.I32_extend8_s(b5)
	if 0 <= b6 {
		goto az
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aW = b7&255 | al<<14
	am = al | K<<7
	if 0 <= b7 {
		goto aA
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	b9 = b8&255 | aV<<14
	if 0 <= b8 {
		goto aB
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	cc = cb&255 | aW<<14
	cd = b9 & 2080895
	if 0 <= cb {
		goto aC
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ce = 15
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc<<8&532709120|(dD|cd<<(uint(ce)%32))) | base.I64_extend_i32_u(int32(uint32(b6)>>3)&ce|am<<4)<<32
	o = 9
b:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	L = o
	N = dE & 2147483647
	an = J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + L
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + dF
	cf = L
	cg = N
	ch = an
	ci = f
aD:
	d9 = int64(*(*int32)(unsafe.Add(a, uint32(aP)+8)))
	ao = base.B2i32(i < d9)
	aX = cf
	aY = aP
	aZ = cg
	a0 = ch
	a1 = ci
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 1
	cf = aN
	cg = aQ
	ch = z
	ci = t
	goto aD
at:
	L = 2
	N = J | aS<<7&16256
	an = J
	goto g
au:
	L = 3
	N = aS<<14&2080768 | J<<7&16256 | bZ
	an = J
	goto g
av:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aT) & 255
	o = 1
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b1<<7&16256 | aU)
	o = 2
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(K | aU<<7&16256)
	o = 3
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(al | K<<7)
	o = 4
	goto b
az:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aV|al<<7) | base.I64_extend_i32_u(int32(uint32(K)>>18))<<32
	o = 5
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(aW|aV<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	o = 6
	goto b
aB:
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(b9&-266354561|aW<<(uint(ca)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	o = ca
	goto b
aC:
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(cc&-266354561|cd<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	o = 8
	goto b
N:
	cj = dG
	goto O
P:
	a2 = aY
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(y == 3) != 0 {
		goto aF
	}
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
	ck = a2
aI:
	dL = m.G1
	if dL != 0 {
		goto aJ
	}
	cL = 4
aK:
	a3 = ck
	au = cL
	goto Q
aF:
	m.StepsLeft = c - 1
	Fn2894(m, j, b)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		Q = j
		R = b
		S = ao
		T = aX
		U = a2
		V = aZ
		W = a0
		X = a1
		Z = i
		aa = be
		Y = 3
		goto d
	}
	goto aG
aH:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		cA = O
		cM = i
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dK <= 4 {
		a2 = O
		goto aE
	}
	ck = O
	goto aI
aJ:
	cL = i
	goto aK
R:
	dN = *(*int32)(unsafe.Add(a, uint32(a3)))
	p = dN + base.I32_wrap_i64(au)
	q = b + 88
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= a4 {
		goto aL
	}
	cl = 255
	cm = a4 & cl
	cn = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	a5 = cn & cl
	if 0 <= cn {
		goto aM
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	P = (co&127 | cm<<14) & 2080895
	if 0 <= co {
		goto aN
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(p)+3)))
	ap = (a5<<14 | cp&127) & 2080895
	if 0 <= cp {
		goto aO
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	a6 = cq | P<<14
	cr = base.I32_extend8_s(cq)
	if 0 <= cr {
		goto aP
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(p)+5)))
	a7 = cs&255 | ap<<14
	aq = ap | P<<7
	if 0 <= cs {
		goto aQ
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(p)+6)))
	cu = ct&255 | a6<<14
	if 0 <= ct {
		goto aR
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(p)+7)))
	cx = cw&255 | a7<<14
	cy = cu & 2080895
	if 0 <= cw {
		goto aS
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	cz = 15
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx<<8&532709120|(dO|cy<<(uint(cz)%32))) | base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|aq<<4)<<32
	r = 9
c:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au + base.I64_extend_i32_u(r)
	goto e
aL:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a4) & 255
	r = 1
	goto c
aM:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cm<<7&16256 | a5)
	r = 2
	goto c
aN:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(P | a5<<7&16256)
	r = 3
	goto c
aO:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(ap | P<<7)
	r = 4
	goto c
aP:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a6|ap<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	r = 5
	goto c
aQ:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(a7|a6<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>18))<<32
	r = 6
	goto c
aR:
	cv = 7
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cu&-266354561|a7<<(uint(cv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aq)>>11))<<32
	r = cv
	goto c
aS:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(cx&-266354561|cy<<7) | base.I64_extend_i32_u(int32(uint32(aq)>>4))<<32
	r = 8
	goto c
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if dQ != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 267
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dT
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	a8 = cC
	a9 = e + 16
	cD = cB
	goto U
V:
	m.StepsLeft = c - 1
	Fn2841(m, a8, 16980395, a9)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		Q = a8
		R = a9
		S = ao
		T = aX
		U = cD
		V = aZ
		W = a0
		X = a1
		Z = cM
		aa = be
		Y = 4
		goto d
	}
	goto e
W:
	m.G0 = e + 48
	goto X
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, df, dg, dh, di, dj, n, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, c, E, as, p, q, bk, bl, bm, bn, bo, bp, bq, dw int32
	var dx, dy, dz, dA, dB, dC, e, dD, br, bs, bt, k, bu, S, at, F int32
	var bv, bw, l, T, dE, au, dF, bx, U, G, dG, V, dH, by, av, dI int32
	var bz, dJ, dK, bA, dL, dM, bB, aw, W, dN, dO, bC, bD, X, d, dP int32
	var bE, dQ, H, dR, dS, dT, bF, dU, bG, dV, bH, bI, Y, dW, dX, dY int32
	var dZ, d0, d1, bJ, d2, d3, ax, Z, d4, d5, d6, d7, d8, d9, ea, ay int32
	var eb, bK, ec, ed, az, ee, ef, bL, eg, bM, bN, eh, ei, ej, ek, el int32
	var em, bO, en, eo, ep, eq, er, bP, es, bQ, aA, et, bR, eu, ev, ew int32
	var ex, ey, aa, ez, eA, eB, eC, ab, aB, aC, bS, eD, eE, eF, eG, eH int32
	var eI, eJ, bT, eK, eL, aD, eM, bU, aE, eN, eO, bV, eP, eQ, eR, eS int32
	var eT, eU, eV, ac, eW, eX, eY, bW, eZ, aF, e0, ad, e1, bX, e2, e3 int32
	var e4, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, fe, ff, bY, fg, bZ int32
	var fh, fi, fj, b0, fk, fl, b1, b2, fm, fn, fo, fp, fq, fr, b3, fs int32
	var ft, fu, fv, fw, b4, fx, I, fy, b5, aG, fz, b6, fA, fB, fC, fD int32
	var fE, fF, fG, w, fH, fI, fJ, fK, fL, fM, fN, b7, fO, b8, fP, fQ int32
	var fR, b9, fS, fT, ca, cb, fU, fV, fW, fX, fY, fZ, cc, f0, f1, f2 int32
	var f3, f4, cd, f5, P, f6, ce, cf, x, J, f7, f8, f9, cg, ga, ch int32
	var ci, ae, gb, gc, gd, ge, gf, gg, cj, gh, gi, aH, af, gj, gk, gl int32
	var gm, gn, gp, gq, aI, gr, ck, gs, gt, aJ, gu, gv, cl, gw, cm, cn int32
	var gx, gy, gz, gA, gB, gC, co, gD, gE, gF, gG, gH, cp, K, cq, gI int32
	var cr, cs, ct, cu, aK, ag, aL, gJ, aM, gK, gL, gM, gN, gO, L, gP int32
	var gQ, gR, gS, gT, gU, ah, ai, aN, aj, aO, cv, gV, Q, gW, gX, gY int32
	var gZ, g0, g1, g2, aP, g3, cw, aQ, g4, g5, r, g6, g7, cx, R, g8 int32
	var aR, aS, cy, g9, aT, cz, ha, cA, hb, hc, cB, cC, cD, cE, hd, he int32
	var hf, hg, hh, hi, N, hj, hk, hl, cF, hm, cG, s, y, cH, hn, ak int32
	var ho, cI, al, hp, cJ, hq, hr, hs, ht, hu, am, hv, hw, hx, hy, an int32
	var aU, aV, cK, hz, hA, hB, hC, hD, hE, hF, cL, hG, hH, aW, hI, cM int32
	var aX, hJ, hK, cN, hL, hM, hN, hO, hP, hQ, hR, ao, hS, hT, hU, cO int32
	var hV, aY, hW, ap, O, hX, aZ, hY, hZ, h0, h1, h2, a0, h3, h4, h5 int32
	var t, cP, a1, h6, h7, h8, h9, ia, ib, ic, a2, id, ie, cQ, cR, ig int32
	var a3, a4, ih, cS, a5, ii, ij, z, ik, a6, il, im, in, io, cT, ip int32
	var cU, cV, iq, cW, cX, cY, ir, is, it, iu, iv, iw, a7, ix, iy, iz int32
	var a8, iA, A, iB, iC, iD, cZ, iE, c0, c1, a9, iF, iG, iH, iI, iJ int32
	var iK, c2, iL, iM, ba, aq, iN, iO, iP, iQ, iR, iS, iT, bb, iU, c3 int32
	var iV, iW, bc, iX, iY, c4, iZ, c5, c6, i0, i1, i2, i3, i4, i5, c7 int32
	var i6, i7, i8, i9, bd, be, bf, ja, B, C, D, jb, c8, c9, da, jc int32
	var bg, bh, bi, jd, je, ar, jf, jg, jh, db, dc, dd, de, ji, jj, bj int32
	var jk, jl, jm, f, g, h, i, j, jn, jo, jp, jq, jr, js, o, jt int32
	var ju, jv int32
	_, _, _ = ef, gv, iY
	u = 0
	df = m.G1
	if df == 2 {
		goto z
	}
	c = l0
	E = l1
	as = l2
	p = l3
	q = l4
	bk = u
	bl = u
	bm = u
	bn = u
	bo = u
	bp = u
	bq = u
A:
	dw = m.G1
	if dw == 2 {
		goto B
	}
	e = u
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	bt = bk
	k = bm
	bu = bo
	S = bp
	at = bq
E:
	F = as
	bv = bt
	bw = bl
	l = bn
	T = bu
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto G
	}
	U = bv
	G = bw
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	V = U
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	av = V
L:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(e == bz) != 0 {
		goto M
	}
	bA = av
N:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	bB = G
P:
	aw = bA
	W = bB
e:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	X = aw
	d = W
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	H = X
T:
	dR = m.G1
	if dR == 0 {
		goto U
	}
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	bG = H
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	Y = bG
Z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
ab:
	er = m.G1
	if er == 0 {
		bd = Y
		be = d
		bf = l
		goto f
	}
	bP = Y
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	aA = bP
ae:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	aF = aA
ag:
	e0 = m.G1
	if e0 == 0 {
		B = aF
		C = d
		D = l
		goto b
	}
	ad = aF
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	I = ad
ai:
	fy = m.G1
	if fy == 0 {
		goto aj
	}
	aG = I
ak:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	P = aG
am:
	f6 = m.G1
	if f6 == 0 {
		goto an
	}
	cf = l
ao:
	x = P
	J = cf
ap:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	cg = d
ar:
	ga = m.G1
	if ga == 0 {
		goto as
	}
	ae = cg
at:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
av:
	gH = m.G1
	if gH == 0 {
		bd = x
		be = ae
		bf = J
		goto f
	}
	cp = x
	K = ae
	cq = J
aw:
	gI = m.G1
	if gI == 0 {
		goto ax
	}
	ct = cp
	cu = cq
ay:
	aK = ct
	ag = K
	aL = cu
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto aA
	}
	cG = aK
aB:
	s = cG
	y = ag
	cH = aL
aC:
	hn = m.G1
	if hn != 0 {
		goto aD
	}
	ak = base.B2i32(s == 2)
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	al = ak
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	aY = s
aI:
	hW = m.G1
	if hW == 0 {
		B = aY
		C = y
		D = al
		goto b
	}
	ap = aY
	O = al
aJ:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	A = y
aL:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	cZ = ap
aN:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	a9 = cZ
aP:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	bd = a9
	be = A
	bf = O
f:
	ja = m.G1
	if ja == 0 {
		goto aS
	}
aT:
	B = bd
	C = be
	D = bf
b:
	jb = m.G1
	if jb == 0 {
		goto aU
	}
	c8 = B
	c9 = C
	da = D
aV:
	jc = m.G1
	if jc == 0 {
		goto aW
	}
	bg = c8
	bh = c9
	bi = da
aX:
	jd = m.G1
	if jd == 0 {
		goto aY
	}
	ar = c
aZ:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
a1:
	jh = m.G1
	if jh == 0 {
		goto a2
	}
	db = ar
	dc = bg
	dd = bh
	de = bi
a3:
	ji = m.G1
	if ji == 0 {
		goto a4
	}
	bj = db
a5:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 14) != 0 {
		goto a6
	}
a7:
	jm = m.G1
	if jm == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 48
	dj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	do = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+40))
	du = *(*int32)(unsafe.Add(a, uint32(n)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dk
	E = dv
	as = dl
	p = dm
	q = dn
	bk = do
	bl = dp
	bm = dq
	bn = dr
	bo = ds
	bp = dt
	bq = du
	goto A
a:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = j
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = at
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 48
	m.StepsLeft = b
	return
B:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	e = dC
	goto C
D:
	br = m.G0
	bs = br - 16
	m.G0 = bs
	bt = br
	k = bs
	bu = as << 2
	S = c + 12
	at = c + 20
	goto E
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 != 0 {
		goto a9
	}
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = dF
ba:
	U = base.B2i32(bx <= F)
	G = au
	goto H
a9:
	bx = int32(uint32(au)>>15) & 127
	goto ba
I:
	if U != 0 {
		c8 = U
		c9 = G
		da = l
		goto aV
	}
	V = base.B2i32(E == 2)
	goto J
K:
	if V != 0 {
		aw = V
		W = G
		goto e
	}
	by = base.B2i32(F <= 0)
	if F <= 0 {
		aw = by
		W = G
		goto e
	}
	av = by
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn7602(m, p, E)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = c
		g = av
		h = G
		i = l
		j = 0
		goto a
	}
	bA = dJ
	goto N
O:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = dM
	goto P
Q:
	if W&8192 != 0 {
		goto bb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	bC = dO
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+T)))
	X = base.B2i32(bD == 0)
	d = bD
	goto R
bb:
	bC = S
	goto bc
S:
	if X != 0 {
		ad = X
		goto g
	}
	bE = d & 3
	if bE != 0 {
		ad = bE
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = dQ&31 - 5
	goto T
U:
	switch H {
	case 0:
	default:
		aG = H
		goto ak
	case 2:
		bP = H
		goto ac
	}
	goto V
W:
	m.StepsLeft = b - 1
	dT = Fn7602(m, p, d)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dU = m.G1
	if dU == bF {
		f = c
		g = H
		h = d
		i = l
		j = bF
		goto a
	}
	bG = dT
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		B = bI
		C = d
		D = l
		goto b
	}
	Y = bI
	goto Z
aa:
	dX = m.G1
	if dX == 2 {
		goto bd
	}
	ax = p
	Z = d
be:
	d4 = m.G1
	if d4 == 2 {
		goto bf
	}
	ay = 0
bg:
	eb = m.G1
	bK = 0
	if base.B2i32(eb == bK)|base.B2i32(ay == bK) != 0 {
		goto bh
	}
	az = Z
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ay == 1) != 0 {
		goto bj
	}
h:
	eq = m.G1
	if eq == 1 {
		f = c
		g = Y
		h = d
		i = l
		j = 2
		goto a
	}
	goto ab
bd:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ax = d2
	Z = d3
	goto be
i:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto h
bf:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto bg
bh:
	m.StepsLeft = b - 1
	ec = Fn3537(m, Z)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bM = Z
		bN = 0
		goto i
	}
	az = ec
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn3566(m, ax, az)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eg = m.G1
	if eg == bL {
		bM = az
		bN = bL
		goto i
	}
	goto h
ad:
	bQ = base.B2i32(c == d)
	if c == d {
		bg = bQ
		bh = d
		bi = l
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aA = bQ
	goto ae
af:
	bR = 0
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	ab = 1615
	aB = d
	aC = k
	bS = bR
bl:
	eD = m.G1
	if eD == 2 {
		goto bm
	}
	bT = bR
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	aD = bS
bp:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bq
	}
	bV = ab
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = aA
		h = d
		i = l
		j = 3
		goto a
	}
	aF = bW
	goto ag
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ez
	aB = eA
	aC = eB
	bS = eC
	goto bl
bt:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aE
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bW = 0
	goto j
bm:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bn
bo:
	m.StepsLeft = b - 1
	eL = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	aD = eL
	goto bp
bq:
	aE = 0
	m.StepsLeft = b - 1
	eN = Fn8096(m, ab, aB, aE, aC, aE, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bt
	}
	bV = eN
	goto br
bs:
	bW = bV
	goto j
ah:
	bX = 0
	e2 = m.G1
	if e2 == 2 {
		goto bu
	}
	v = d
bv:
	e9 = m.G1
	if e9 == 2 {
		goto bw
	}
	bY = bX
bx:
	fg = m.G1
	if fg != 0 {
		goto by
	}
	bZ = base.B2i32(v == 0)
bz:
	fh = m.G1
	if fh == 0 {
		goto bA
	}
bB:
	fj = m.G1
	b0 = 0
	if base.B2i32(fj == b0)|base.B2i32(bY == b0) != 0 {
		goto bC
	}
	b1 = v
bD:
	b2 = b1
bE:
	fm = m.G1
	if fm == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		f = c
		g = ad
		h = d
		i = l
		j = 4
		goto a
	}
	I = b4
	goto ai
bu:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	v = e8
	goto bv
bG:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + b3
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = v
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + b3
	b4 = 0
	goto k
bw:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bx
by:
	bZ = bX
	goto bz
bA:
	if bZ != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if fi&31 == 5 {
		b2 = v
		goto bE
	}
l:
	goto bB
bC:
	m.StepsLeft = b - 1
	fk = Fn6065(m, v, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bG
	}
	b1 = fk
	goto bD
bF:
	b4 = b2
	goto k
aj:
	b5 = base.B2i32(I != 2)
	if I != 2 {
		x = I
		J = b5
		goto ap
	}
	aK = I
	ag = d
	aL = b5
	goto az
al:
	b6 = 0
	fA = m.G1
	if fA == 2 {
		goto bH
	}
	w = d
bI:
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	b7 = b6
bK:
	fO = m.G1
	if fO != 0 {
		goto bL
	}
	b8 = base.B2i32(w == 0)
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
bO:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(b7 == b9) != 0 {
		goto bP
	}
	ca = w
bQ:
	cb = ca
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		f = c
		g = aG
		h = d
		i = l
		j = 5
		goto a
	}
	P = cd
	goto am
bH:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	w = fG
	goto bI
bT:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + cc
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = w
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + cc
	cd = 0
	goto m
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b7 = fN
	goto bK
bL:
	b8 = b6
	goto bM
bN:
	if b8 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if fQ&31 == 5 {
		cb = w
		goto bR
	}
n:
	goto bO
bP:
	m.StepsLeft = b - 1
	fS = Fn6065(m, w, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bT
	}
	ca = fS
	goto bQ
bS:
	cd = cb
	goto m
an:
	ce = base.B2i32(P == 2)
	if P == 2 {
		cp = P
		K = d
		cq = ce
		goto aw
	}
	cf = ce
	goto ao
aq:
	m.StepsLeft = b - 1
	f8 = Fn7602(m, p, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = x
		h = d
		i = J
		j = 6
		goto a
	}
	cg = f8
	goto ar
as:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		B = x
		C = ci
		D = J
		goto b
	}
	ae = ci
	goto at
au:
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	aH = p
	af = x
bV:
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aI = 0
bX:
	gr = m.G1
	ck = 0
	if base.B2i32(gr == ck)|base.B2i32(aI == ck) != 0 {
		goto bY
	}
	aJ = af
bZ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aI == 1) != 0 {
		goto b0
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = x
		h = ae
		i = J
		j = 7
		goto a
	}
	goto av
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aH = gh
	af = gi
	goto bV
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cn
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	goto o
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aI = gq
	goto bX
bY:
	m.StepsLeft = b - 1
	gs = Fn3537(m, af)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		cm = af
		cn = 0
		goto p
	}
	aJ = gs
	goto bZ
b0:
	m.StepsLeft = b - 1
	gv = Fn3566(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gw = m.G1
	if gw == cl {
		cm = aJ
		cn = cl
		goto p
	}
	goto o
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = base.B2i32(cr&31 == 7)
	if cr&31 == 7 {
		s = K
		y = K
		cH = cs
		goto aC
	}
	ct = K
	cu = cs
	goto ay
aA:
	aM = 0
	gK = m.G1
	if gK == 2 {
		goto b1
	}
	ah = ag
	ai = 7
	aN = 16781379
	aj = 3361
	aO = aM
	cv = aM
b2:
	gV = m.G1
	if gV != 0 {
		goto b3
	}
	Q = 2
b4:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aP = aM
b6:
	g3 = m.G1
	cw = 0
	if base.B2i32(g3 == cw)|base.B2i32(aP == cw) != 0 {
		goto b7
	}
	r = aO
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aT = ai
	cz = Q
ca:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aP == 1) != 0 {
		goto cb
	}
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		f = c
		g = aK
		h = ag
		i = aL
		j = 8
		goto a
	}
	cG = cF
	goto aB
r:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cE
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cC
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	cF = 0
	goto q
b1:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	gQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ah = gP
	ai = gQ
	aN = gR
	aj = gS
	aO = gT
	cv = gU
	goto b2
b3:
	Q = cv
	goto b4
b5:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aP = g2
	goto b6
b7:
	aQ = 0
	m.StepsLeft = b - 1
	g4 = Fn8731(m, ah, aj, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cB = ai
		cC = Q
		cD = aO
		cE = aQ
		goto r
	}
	r = g4
	goto b8
b9:
	switch r - 2 {
	case 0, 8:
		cy = Q
		goto ce
	default:
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = Q
	aS = g7 & 31
t:
	if aS != ai {
		goto cf
	}
	cy = r
ce:
	cF = cy
	goto q
cf:
	m.StepsLeft = b - 1
	g9 = Fn7916(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = g9
	cz = aR
	goto ca
s:
	cx = 1
	R = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(R) <= 5)&(int32(base.Ui32(int32(43))>>(uint(R)%32))&cx) == 0 {
		aR = R
		aS = r&cx | 20
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[29])))
	aR = R
	aS = g8
	goto t
cb:
	m.StepsLeft = b - 1
	Fn4009(m, ah, aN, aT, r)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hb = m.G1
	if hb == cA {
		cB = aT
		cC = cz
		cD = r
		cE = cA
		goto r
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ak = cH
	goto aE
aF:
	if ak != 0 {
		ap = s
		O = ak
		goto aJ
	}
	cI = base.B2i32(c == s)
	if c == s {
		db = c
		dc = s
		dd = y
		de = cI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	al = cI
	goto aG
aH:
	cJ = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	an = 1615
	aU = y
	aV = k
	cK = cJ
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	cL = cJ
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	aW = cK
cl:
	hI = m.G1
	cM = 0
	if base.B2i32(hI == cM)|base.B2i32(cL == cM) != 0 {
		goto cm
	}
	cN = an
cn:
	hL = m.G1
	if hL == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		f = c
		g = s
		h = y
		i = al
		j = 9
		goto a
	}
	aY = cO
	goto aI
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(am)))
	hw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = hv
	aU = hw
	aV = hx
	cK = hy
	goto ch
cp:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aX
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aW
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cO = 0
	goto u
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cL = hF
	goto cj
ck:
	m.StepsLeft = b - 1
	hH = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	aW = hH
	goto cl
cm:
	aX = 0
	m.StepsLeft = b - 1
	hJ = Fn8096(m, an, aU, aX, aV, aX, aW)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cp
	}
	cN = hJ
	goto cn
co:
	cO = cN
	goto u
aK:
	aZ = 0
	hY = m.G1
	if hY == 2 {
		goto cq
	}
	t = y
	cP = aZ
	a1 = aZ
cr:
	h6 = m.G1
	if h6 == 2 {
		goto cs
	}
	a2 = aZ
ct:
	id = m.G1
	if id == 0 {
		goto cu
	}
	a4 = cP
cv:
	ih = m.G1
	cS = 0
	if base.B2i32(ih == cS)|base.B2i32(a2 == cS) != 0 {
		goto cw
	}
	z = a4
cx:
	ik = m.G1
	if ik != 0 {
		goto cy
	}
	a6 = base.B2i32(z == 0)
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	cU = z
cD:
	cV = cU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iA = m.G1
	if iA == 1 {
		f = c
		g = ap
		h = y
		i = O
		j = 10
		goto a
	}
	A = a8
	goto aL
cq:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t = h3
	cP = h5
	a1 = h4
	goto cr
v:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = cY
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = t
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	a8 = 0
	goto c
cs:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a2 = ic
	goto ct
cu:
	ie = base.B2i32(t == 0)
	if t == 0 {
		a3 = ie
		goto d
	}
	cQ = t & 3
	if cQ != 0 {
		a3 = cQ
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	ig = base.B2i32(cR&31 != 5)
	if cR&31 != 5 {
		a3 = ig
		goto d
	}
	a8 = t
	goto c
d:
	a4 = a3
	goto cv
cw:
	a5 = 0
	m.StepsLeft = b - 1
	ii = Fn8594(m, t, 3473, a5, a5)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cW = a4
		cX = a1
		cY = a5
		goto v
	}
	z = ii
	goto cx
cy:
	a6 = a1
	goto cz
cA:
	if a6 != 0 {
		goto w
	}
	if z&3 != 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if im&31 == 5 {
		cV = z
		goto cE
	}
w:
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn6041(m, t)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ip = m.G1
	if ip == cT {
		cW = z
		cX = a6
		cY = cT
		goto v
	}
	cU = io
	goto cD
cF:
	a8 = cV
	goto c
aM:
	m.StepsLeft = b - 1
	iC = Fn7602(m, p, A)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = c
		g = ap
		h = A
		i = O
		j = 11
		goto a
	}
	cZ = iC
	goto aN
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		B = c1
		C = A
		D = O
		goto b
	}
	a9 = c1
	goto aP
aQ:
	iG = m.G1
	if iG == 2 {
		goto cG
	}
	ba = p
	aq = A
cH:
	iN = m.G1
	if iN == 2 {
		goto cI
	}
	bb = 0
cJ:
	iU = m.G1
	c3 = 0
	if base.B2i32(iU == c3)|base.B2i32(bb == c3) != 0 {
		goto cK
	}
	bc = aq
cL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(bb == 1) != 0 {
		goto cM
	}
x:
	i9 = m.G1
	if i9 == 1 {
		f = c
		g = a9
		h = A
		i = O
		j = 12
		goto a
	}
	goto aR
cG:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(c2)))
	iM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ba = iL
	aq = iM
	goto cH
y:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = c6
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ba
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	goto x
cI:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bb = iT
	goto cJ
cK:
	m.StepsLeft = b - 1
	iV = Fn3537(m, aq)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		c5 = aq
		c6 = 0
		goto y
	}
	bc = iV
	goto cL
cM:
	m.StepsLeft = b - 1
	iY = Fn3566(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iZ = m.G1
	if iZ == c4 {
		c5 = bc
		c6 = c4
		goto y
	}
	goto x
aS:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aT
aU:
	F = F + 1
	bv = B
	bw = C
	l = D
	T = T + 4
	goto F
aW:
	m.G0 = k + 16
	m.StepsLeft = b
	return
aY:
	je = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = je
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3962(m, ar, 16844239, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		f = ar
		g = bg
		h = bh
		i = bi
		j = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	jj = *(*int32)(unsafe.Add(a, _consts[2]))
	bj = jj
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3962(m, bj, 16844239, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = bj
		g = dc
		h = dd
		i = de
		j = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, eU, eV, eW, eX, eY, c, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, d, w, f, cI, cJ, bW, bX, bY, bZ, cK, x, y, fb int32
	var fc, fd, fe, ff, fg, fh, g, fi, fj, cL, cM, fk, cN, aM, b0, aN int32
	var fl, cO, cP, N, aO, b1, cQ, aP, b2, fm, fn, aQ, fo, cR, fp, fq int32
	var ak, fr, cS, cT, cU, b3, cV, cW, fs, b4, aR, cX, b5, cY, cZ, c0 int32
	var c1, c2, c3, c4, aS, O, I, J, C, ft, aT, fu, fv, al, am, fw int32
	var c5, fx, aU, fy, fz, fA, fB, fC, P, fD, fE, fF, fG, fH, fI, Q int32
	var aV, aW, c6, c7, c8, fJ, fK, fL, fM, fN, fO, fP, b6, fQ, fR, aX int32
	var c9, da, fS, fT, fU, aY, an, b7, fV, db, dc, fW, fX, D, fY, fZ int32
	var dd, R, b8, aZ, b9, f0, de, df, dg, dh, f1, di, dj, dk, dl, dm int32
	var f2, dn, f3, f4, do, dp, dq, dr, ds, f5, f6, f7, f8, f9, ga, S int32
	var gb, gc, gd, dt, du, ge, ca, gf, a0, gg, dv, a1, gh, cb, gi, gj int32
	var gk, gl, gm, T, gn, gp, gq, gr, gs, gt, cc, a2, a3, a4, dw, dx int32
	var gu, gv, gw, gx, gy, gz, gA, cd, gB, gC, ce, dy, gD, gE, gF, a5 int32
	var a6, cf, gG, dz, dA, gH, gI, E, gJ, gK, dB, a7, a8, cg, gL, dC int32
	var dD, dE, gM, dF, dG, dH, dI, gN, dJ, gO, gP, dK, dL, dM, dN, gQ int32
	var gR, gS, gT, gU, gV, U, gW, gX, gY, dO, gZ, ao, g0, dP, dQ, a9 int32
	var ba, g1, g2, g3, ch, g4, F, bb, bc, bd, g5, g6, g7, g8, dR, be int32
	var ap, dS, g9, ha, aq, hb, hc, hd, dT, ci, dU, dV, he, G, V, ar int32
	var cj, bf, dW, ck, hf, cl, cm, hg, cn, hh, hi, hj, hk, hl, co, hm int32
	var hn, ho, cp, dX, cq, hp, hq, hr, hs, ht, hu, hv, cr, hw, hx, bg int32
	var hy, dY, hz, hA, as, hB, dZ, hC, hD, d0, cs, hE, hF, d1, hG, hH int32
	var d2, d3, d4, hI, hJ, hK, hL, hM, hN, ct, hO, hP, hQ, d5, hR, W int32
	var hS, d6, K, d7, at, z, d8, au, H, d9, av, X, hT, ea, cu, Y int32
	var hU, eb, hV, hW, ec, ed, ee, bh, cv, cw, hX, ef, eg, eh, ei, ej int32
	var ek, el, aw, em, hY, cx, en, Z, eo, ep, aa, ab, i, eq, L, er int32
	var hZ, ax, es, h0, h1, et, cy, cz, bi, eu, ev, ew, h2, bj, bk, h3 int32
	var bl, h4, h5, h6, h7, h8, ay, h9, ia, ib, ic, id, A, ac, az, ex int32
	var aA, ie, ig, ih, ii, ij, ik, il, aB, im, ad, in, io, ey, ez, cA int32
	var ae, af, ip, bm, cB, cC, iq, eA, ir, is, eB, it, eC, iu, eD, bn int32
	var iv, iw, eE, ix, aC, iy, iz, iA, iB, bo, bp, bq, iC, iD, iE, br int32
	var bs, bt, bu, iF, iG, iH, iI, iJ, iK, aD, iL, iM, iN, eF, iO, cD int32
	var iP, bv, bw, bx, by, bz, bA, bB, bC, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, bD, iY, iZ, i0, i1, i2, i3, i4, i5, eG, i6, i7, eH, i8, i9 int32
	var ja, jb, jc, jd, eI, je, jf, jg, jh, ji, eJ, jj, cE, jk, bE, aE int32
	var bF, aF, bG, bH, bI, bJ, jl, jm, bK, jn, bL, jo, jp, jq, jr, js int32
	var aG, jt, ju, jv, jw, jx, B, ag, aH, eK, aI, jy, jz, jA, jB, jC int32
	var jD, jE, aJ, jF, ah, jG, jH, eL, eM, cF, ai, aj, jI, bM, cG, cH int32
	var jJ, eN, jK, jL, eO, jM, eP, jN, eQ, bN, jO, jP, eR, jQ, aK, jR int32
	var jS, jT, jU, bO, bP, bQ, jV, jW, jX, bR, bS, bT, bU, jY, jZ, j0 int32
	var j1, j2, j3, aL, j4, j5, j6, eS, j7, eT, j8, bV, j9, j, k, l int32
	var n, o, p, q, r, s, t, u, v, ka, kb, kc, kd, ke, kf, e int32
	var kg, kh, ki int32
	_ = hF
	h = 0
	eU = m.G1
	if eU == 2 {
		goto x
	}
	d = l0
	w = l1
	f = l2
	cI = h
	cJ = h
	bW = h
	bX = h
	bY = h
	bZ = h
	cK = h
	x = h
	y = h
y:
	fb = m.G1
	if fb == 2 {
		goto z
	}
	g = h
A:
	fi = m.G1
	if fi == 0 {
		goto B
	}
	aM = cI
	b0 = cJ
	aN = cK
C:
	fl = m.G1
	if fl == 0 {
		goto D
	}
	cO = aM
	cP = bY
E:
	N = cO
	aO = b0
	b1 = bW
	cQ = bX
	aP = cP
	b2 = bZ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = m.G1
	if fm == 0 {
		goto G
	}
	aQ = cQ
H:
	fo = m.G1
	cR = 0
	if base.B2i32(fo == cR)|base.B2i32(g == cR) != 0 {
		goto I
	}
	ak = b1
J:
	fr = m.G1
	if fr == 0 {
		goto K
	}
	cY = N
	cZ = aO
	c0 = ak
	c1 = aQ
	c2 = aP
	c3 = b2
L:
	c4 = cY
	aS = cZ
	O = c0
	I = c1
	J = c2
	C = c3
M:
	ft = m.G1
	if ft != 0 {
		goto N
	}
	aT = base.B2i32(17 <= aS)
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	al = aT
	am = aS
Q:
	fw = m.G1
	if am != 0 {
		goto R
	}
	c5 = 1
S:
	if c5 != 0 {
		goto T
	}
	a0 = al
U:
	gg = m.G1
	if gg == 0 {
		goto V
	}
	a1 = am
W:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 2) != 0 {
		goto X
	}
	ao = a0
Y:
	g0 = m.G1
	if g0 == 0 {
		goto Z
	}
	a9 = a1
	ba = O
aa:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 3) != 0 {
		goto ab
	}
	ch = J
ac:
	g4 = m.G1
	if g4 == 0 {
		goto ad
	}
ae:
	F = ao
	bb = a9
	bc = ba
	bd = ch
af:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(g == 4) != 0 {
		goto ag
	}
ah:
	g7 = m.G1
	if g7 == 0 {
		goto ai
	}
	dR = f
aj:
	be = d
	ap = w
	dS = dR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = m.G1
	if g9 == 0 {
		goto al
	}
	aq = dS
am:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
ao:
	hd = m.G1
	if hd == 0 {
		goto ap
	}
	dU = be
	dV = ap
aq:
	he = m.G1
	if he == 0 {
		bV = F
		goto f
	}
	G = dU
	V = dV
	ar = aq
	cj = F
	bf = bb
	dW = bc
	ck = bd
ar:
	hf = m.G1
	if hf == 0 {
		goto as
	}
	cl = dW
	cm = I
at:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(g == 6) != 0 {
		goto au
	}
	W = bf
av:
	hS = m.G1
	if hS == 0 {
		goto aw
	}
	d6 = cj
	K = x
	d7 = y
ax:
	at = ar
	z = d6
	d8 = W
	au = cl
	H = cm
	d9 = ck
	av = C
	X = d7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = m.G1
	if hT == 0 {
		goto az
	}
	cu = d8
	Y = d9
aA:
	hU = m.G1
	if hU == 0 {
		goto aB
	}
	bh = at
	cv = cu
	cw = Y
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	ef = av
aE:
	eg = bh
	eh = z
	ei = cv
	ej = au
	ek = H
	el = cw
	aw = ef
	em = X
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto aG
	}
	Z = eg
	eo = eh
	ep = ej
	aa = ek
	ab = em
aH:
	i = eo
	eq = ei
	L = ep
	er = el
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = m.G1
	if hZ == 0 {
		goto aJ
	}
	bj = eq
	bk = er
aK:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(g == 7) != 0 {
		goto aL
	}
	cD = bj
aM:
	iP = m.G1
	if iP == 0 {
		goto aN
	}
	bv = Z
	bw = i
	bx = cD
	by = L
	bz = aa
	bA = bk
	bB = aw
	bC = ab
k:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(g == 8) != 0 {
		goto aO
	}
	cE = bw
aP:
	jk = m.G1
	if jk == 0 {
		bV = cE
		goto f
	}
	bE = bv
	aE = cE
	bF = bx
	aF = by
	bG = bz
	bH = bA
	bI = bB
	bJ = bC
l:
	jl = m.G1
	if jl == 0 {
		goto aQ
	}
	bK = bF
aR:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(g == 9) != 0 {
		goto aS
	}
	eT = bK
aT:
	j8 = m.G1
	if j8 == 0 {
		goto aU
	}
	bV = aE
f:
	j9 = m.G1
	if j9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 48
	eY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = eZ
	w = fa
	f = e0
	cI = e1
	cJ = e2
	bW = e3
	bX = e4
	bY = e5
	bZ = e6
	cK = e7
	x = e8
	y = e9
	goto y
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = v
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 48
	m.StepsLeft = b
	return 0
z:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	g = fh
	goto A
B:
	fj = m.G0
	cL = fj - 16
	m.G0 = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if cM&8192 != 0 {
		goto aW
	}
	fk = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cN = fk
aX:
	aM = base.B2i32(d <= 0)
	b0 = cN
	aN = cL
	goto C
aW:
	cN = int32(uint32(cM)>>15) & 127
	goto aX
D:
	if aM != 0 {
		c4 = aM
		aS = b0
		O = bW
		I = bX
		J = bY
		C = bZ
		goto M
	}
	cO = w
	cP = d
	goto E
G:
	fn = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = fn
	goto H
I:
	m.StepsLeft = b - 1
	fp = Fn6063(m, aQ, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		j = d
		k = w
		l = f
		n = N
		o = aO
		p = b1
		q = aQ
		r = aP
		s = b2
		t = x
		u = y
		v = 0
		goto a
	}
	ak = fp
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = ak
	cS = N + 4
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	cU = 0
	b3 = base.B2i32(cT&8192 == cU)
	if b3 == cU {
		goto aY
	}
	cW = ak + 12
	fs = *(*int32)(unsafe.Add(a, uint32(cW)))
	b4 = cW
	aR = fs
aZ:
	cX = aR + aO
	b5 = aP - 1
	if b5 != 0 {
		N = cS
		aO = cX
		b1 = aR
		cQ = b4
		aP = b5
		b2 = b3
		goto F
	}
	cY = cS
	cZ = cX
	c0 = aR
	c1 = b4
	c2 = b5
	c3 = b3
	goto L
aY:
	cV = int32(uint32(cT) >> 15)
	b4 = cV
	aR = cV & 127
	goto aZ
N:
	aT = c4
	goto O
P:
	if aT != 0 {
		G = d
		V = w
		ar = f
		cj = aT
		bf = aS
		dW = O
		ck = J
		goto ar
	}
	fv = *(*int32)(unsafe.Add(a, _consts[30]))
	al = fv
	am = 0
	goto Q
R:
	c5 = fw
	goto S
T:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 1) != 0 {
		goto a0
	}
	ca = al
a1:
	gf = m.G1
	if gf == 0 {
		F = ca
		bb = am
		bc = O
		bd = J
		goto af
	}
	a0 = ca
	goto U
a0:
	aU = 0
	fy = m.G1
	if fy == 2 {
		goto a2
	}
	Q = al
	aV = 8199
	aW = 24
	c6 = aU
	c7 = aU
	c8 = aU
a3:
	fJ = m.G1
	if fJ == 2 {
		goto a4
	}
	b6 = aU
a5:
	fQ = m.G1
	if fQ == 0 {
		goto a6
	}
	aY = c6
	an = c7
	b7 = c8
a7:
	fV = m.G1
	db = 0
	if base.B2i32(fV == db)|base.B2i32(b6 == db) != 0 {
		goto a8
	}
	D = aW
a9:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto ba
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if D&3 != 0 {
		b8 = Q
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if R&31 != 26 {
		b8 = R
		goto g
	}
	if R&127002 == 53274 {
		b8 = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R & -131078
	df = R
	dg = dd
	dh = an
bb:
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	di = df
	dj = dg
	dk = dh
	dl = base.B2i32(f1&64 == 0)
bc:
	if dl != 0 {
		goto bd
	}
	dm = 1
be:
	if dm != 0 {
		goto bf
	}
bg:
	f4 = m.G1
	if f4 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	du = 1
	ge = m.G1
	if ge == du {
		j = d
		k = w
		l = f
		n = al
		o = am
		p = O
		q = I
		r = J
		s = C
		t = x
		u = y
		v = du
		goto a
	}
	ca = dt
	goto a1
a2:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 24
	fC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = fD
	aV = fI
	aW = fE
	c6 = fF
	c7 = fG
	c8 = fH
	goto a3
n:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = ds
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = b7
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	dt = 0
	goto m
a4:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b6 = fP
	goto a5
a6:
	fR = m.G0
	aX = fR - 16
	m.G0 = aX
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c9
	da = 12
	fS = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS+da)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+328)))
	aY = aX
	an = fU
	b7 = aX + da
	goto a7
a8:
	dc = 1
	m.StepsLeft = b - 1
	fW = Fn4429(m, an, Q, aV, dc, aW, b7)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == dc {
		do = Q
		dp = aV
		dq = aW
		dr = an
		ds = 0
		goto n
	}
	D = fW
	goto a9
ba:
	di = Q
	dj = aV
	dk = an
	dl = Q
	goto bc
g:
	aZ = int32(uint32(dd-12) >> 2)
	b9 = 127
	f0 = base.B2i32(uint32(aZ) < uint32(b9))
	if uint32(aZ) < uint32(b9) {
		goto bi
	}
	de = b9
bj:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = de<<19 | 1610612736
	df = b8
	dg = aZ
	dh = f0
	goto bb
bi:
	de = aZ
	goto bj
bd:
	dm = fY
	goto be
bf:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(b6 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn4430(m, D)
	a = m.M
	b = m.StepsLeft
	dn = 1
	f3 = m.G1
	if f3 == dn {
		do = di
		dp = dj
		dq = D
		dr = dk
		ds = dn
		goto n
	}
	goto bl
bh:
	m.G0 = aY + 16
	dt = D
	goto m
V:
	dv = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dv
	a1 = dv
	goto W
X:
	cb = 0
	gi = m.G1
	if gi == 2 {
		goto bm
	}
	cc = a1
	a2 = a0
	a3 = 7
	a4 = 24
	dw = cb
	dx = cb
bn:
	gu = m.G1
	if gu == 2 {
		goto bo
	}
	cd = cb
bp:
	gB = m.G1
	if gB == 0 {
		goto bq
	}
	a5 = cc
	a6 = dw
	cf = dx
br:
	gG = m.G1
	dz = 0
	if base.B2i32(gG == dz)|base.B2i32(cd == dz) != 0 {
		goto bs
	}
	E = a5
bt:
	gJ = m.G1
	gK = m.G1
	if gK != 0 {
		goto bu
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if E&3 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a7&31 != 26 {
		goto h
	}
	if a7&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 & -131078
	dD = a7
	dE = dB
bv:
	gM = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	dF = dD
	dG = dE
	dH = base.B2i32(gM&64 == 0)
bw:
	if dH != 0 {
		goto bx
	}
	dI = 1
by:
	if dI != 0 {
		goto bz
	}
bA:
	gP = m.G1
	if gP == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gZ = m.G1
	if gZ == 1 {
		j = d
		k = w
		l = f
		n = a0
		o = a1
		p = O
		q = I
		r = J
		s = C
		t = x
		u = y
		v = 2
		goto a
	}
	ao = dO
	goto Y
bm:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 24
	gm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(T)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cc = gn
	a2 = gt
	a3 = gp
	a4 = gq
	dw = gr
	dx = gs
	goto bn
p:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = dN
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cf
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 24
	dO = 0
	goto o
bo:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cd = gA
	goto bp
bq:
	gC = m.G0
	ce = gC - 16
	m.G0 = ce
	dy = 12
	gD = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD+dy)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+328)))
	a5 = gF
	a6 = ce
	cf = ce + dy
	goto br
bs:
	dA = 1
	m.StepsLeft = b - 1
	gH = Fn4429(m, a5, a2, a3, dA, a4, cf)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == dA {
		dK = a5
		dL = a3
		dM = a4
		dN = 0
		goto p
	}
	E = gH
	goto bt
bu:
	dF = a3
	dG = a4
	dH = a2
	goto bw
h:
	a8 = int32(uint32(dB-12) >> 2)
	cg = 127
	gL = base.B2i32(uint32(a8) < uint32(cg))
	if uint32(a8) < uint32(cg) {
		goto bC
	}
	dC = cg
bD:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = dC<<19 | 1610612736
	dD = gL
	dE = a8
	goto bv
bC:
	dC = a8
	goto bD
bx:
	dI = gJ
	goto by
bz:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(cd == 1) != 0 {
		goto bE
	}
bF:
	goto bA
bE:
	m.StepsLeft = b - 1
	Fn4430(m, E)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	gO = m.G1
	if gO == dJ {
		dK = E
		dL = dF
		dM = dG
		dN = dJ
		goto p
	}
	goto bF
bB:
	m.G0 = a6 + 16
	dO = E
	goto o
Z:
	dP = ao + 20
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = ao + 12
	*(*int64)(unsafe.Add(a, uint32(dQ))) = 0
	a9 = dQ
	ba = dP
	goto aa
ab:
	m.StepsLeft = b - 1
	g2 = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		j = d
		k = w
		l = f
		n = ao
		o = a9
		p = ba
		q = I
		r = J
		s = C
		t = x
		u = y
		v = 3
		goto a
	}
	ch = g2
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ch
	goto ae
ag:
	m.StepsLeft = b - 1
	Fn3190(m, F, f)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		j = d
		k = w
		l = f
		n = F
		o = bb
		p = bc
		q = I
		r = bd
		s = C
		t = x
		u = y
		v = 4
		goto a
	}
	goto ah
ai:
	g8 = base.B2i32(d <= 0)
	if d <= 0 {
		bV = F
		goto f
	}
	dR = g8
	goto aj
al:
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ha
	goto am
an:
	m.StepsLeft = b - 1
	Fn3190(m, F, aq)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = be
		k = ap
		l = aq
		n = F
		o = bb
		p = bc
		q = I
		r = bd
		s = C
		t = x
		u = y
		v = 5
		goto a
	}
	goto ao
ap:
	dT = ap + 4
	ci = be - 1
	if ci != 0 {
		be = ci
		ap = dT
		dS = aq
		goto ak
	}
	dU = ci
	dV = dT
	goto aq
as:
	cl = 0
	cm = ar + 12
	goto at
au:
	cn = 0
	hh = m.G1
	if hh == 2 {
		goto bG
	}
	cp = bf
	dX = cn
	cq = cn
bH:
	hp = m.G1
	if hp == 2 {
		goto bI
	}
	cr = cn
bJ:
	hw = m.G1
	if hw == 0 {
		goto bK
	}
	bg = dX
bL:
	hy = m.G1
	dY = 0
	if base.B2i32(hy == dY)|base.B2i32(cr == dY) != 0 {
		goto bM
	}
	as = bg
bN:
	hB = m.G1
	if hB == 0 {
		goto bO
	}
	cs = cq
bP:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(cr == 1) != 0 {
		goto bQ
	}
bR:
	hH = m.G1
	if hH == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hR = m.G1
	if hR == 1 {
		j = G
		k = V
		l = ar
		n = cj
		o = bf
		p = cl
		q = cm
		r = ck
		s = C
		t = x
		u = y
		v = 6
		goto a
	}
	W = d5
	goto av
bG:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(co)))
	hn = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = hm
	dX = ho
	cq = hn
	goto bH
r:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = d4
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cp
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = d3
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	d5 = 0
	goto q
bI:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cr = hv
	goto bJ
bK:
	hx = *(*int32)(unsafe.Add(a, _consts[32]))
	bg = hx
	goto bL
bM:
	m.StepsLeft = b - 1
	hz = Fn4442(m, bg, 24, 18074620)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		d2 = bg
		d3 = cq
		d4 = 0
		goto r
	}
	as = hz
	goto bN
bO:
	dZ = as + 20
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if hC&1 != 0 {
		goto bT
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = hD
bU:
	cs = d0
	goto bP
bT:
	d0 = dZ
	goto bU
bQ:
	m.StepsLeft = b - 1
	hF = Fn7461(m, cs, 18074692, cp)
	a = m.M
	b = m.StepsLeft
	d1 = 1
	hG = m.G1
	if hG == d1 {
		d2 = as
		d3 = cs
		d4 = d1
		goto r
	}
	goto bR
bS:
	d5 = as
	goto q
aw:
	if W == 0 {
		goto s
	}
	if W&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
s:
	d6 = 0
	K = W
	d7 = ar + 20
	goto ax
az:
	ea = *(*int32)(unsafe.Add(a, uint32(at)))
	cu = ea & 8192
	Y = ea
	goto aA
aB:
	if cu == 0 {
		goto bV
	}
	ec = base.B2i32(uint32(z) < uint32(int32(uint32(Y)>>15)&127))
	if uint32(z) < uint32(int32(uint32(Y)>>15)&127) {
		bE = at
		aE = z
		bF = H
		aF = au
		bG = H
		bH = ec
		bI = av
		bJ = X
		goto l
	}
	ed = H
	ee = ec
bW:
	bh = base.B2i32(G <= 0)
	cv = ed
	cw = ee
	goto aC
bV:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	hV = base.B2i32(eb <= z)
	if eb <= z {
		ed = hV
		ee = Y
		goto bW
	}
	hW = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = at
	aE = z
	bF = hW
	aF = au
	bG = H
	bH = Y
	bI = av
	bJ = X
	goto l
aD:
	if bh != 0 {
		bv = bh
		bw = z
		bx = cv
		by = au
		bz = H
		bA = cw
		bB = av
		bC = X
		goto k
	}
	ef = 0
	goto aE
aG:
	cx = *(*int32)(unsafe.Add(a, uint32(aw<<2+V)))
	en = 0
	Z = cx + 12
	eo = en
	ep = en
	aa = cx
	ab = cx + 20
	goto aH
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax&8192 == 0 {
		goto bX
	}
	et = base.B2i32(uint32(i) < uint32(int32(uint32(ax)>>15)&127))
	if uint32(i) < uint32(int32(uint32(ax)>>15)&127) {
		ev = Z
		ew = et
		goto t
	}
	cy = Z
	cz = et
bY:
	bi = aw + 1
	eu = base.B2i32(bi != G)
	if bi != G {
		eg = eu
		eh = i
		ei = cy
		ej = L
		ek = aa
		el = cz
		aw = bi
		em = ab
		goto aF
	}
	bv = eu
	bw = i
	bx = cy
	by = L
	bz = aa
	bA = cz
	bB = bi
	bC = ab
	goto k
t:
	h2 = *(*int32)(unsafe.Add(a, uint32(ev+L)))
	bj = h2
	bk = ew
	goto aK
bX:
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	h0 = base.B2i32(es <= i)
	if es <= i {
		cy = h0
		cz = ax
		goto bY
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ev = h1
	ew = ax
	goto t
aL:
	bl = 0
	h4 = m.G1
	if h4 == 2 {
		goto bZ
	}
	A = K
	ac = bj
	az = bl
	ex = bl
	aA = bl
b0:
	ie = m.G1
	if ie == 2 {
		goto b1
	}
	aB = bl
b2:
	im = m.G1
	if im != 0 {
		goto b3
	}
	ad = base.B2i32(A == 0)
b4:
	in = m.G1
	if in == 0 {
		goto b5
	}
	cA = az
	ae = ad
	af = aA
b6:
	ip = m.G1
	if ip == 0 {
		goto b7
	}
	cC = cA
b8:
	iq = m.G1
	eA = 0
	if base.B2i32(iq == eA)|base.B2i32(aB == eA) != 0 {
		goto b9
	}
ca:
	is = m.G1
	if is == 0 {
		goto cb
	}
	eB = cC
cc:
	it = m.G1
	if it == 0 {
		goto cd
	}
	bn = eB
ce:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(aB == 1) != 0 {
		goto cf
	}
	aC = bn
cg:
	iy = m.G1
	if iy == 0 {
		goto ch
	}
ci:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(aB == 2) != 0 {
		goto cj
	}
b:
	iB = m.G1
	if iB == 0 {
		goto ck
	}
	bo = aC
	bp = ae
	bq = af
i:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(aB == 3) != 0 {
		goto cl
	}
cm:
	iE = m.G1
	if iE == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iO = m.G1
	if iO == 1 {
		j = G
		k = V
		l = Z
		n = i
		o = bj
		p = L
		q = aa
		r = bk
		s = aw
		t = K
		u = ab
		v = 7
		goto a
	}
	cD = eF
	goto aM
bZ:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 20
	h8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	ia = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	id = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = h9
	ac = id
	az = ia
	ex = ib
	aA = ic
	goto b0
c:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bu
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = bt
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 20
	eF = 0
	goto u
b1:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	aB = il
	goto b2
b3:
	ad = ex
	goto b4
b5:
	if ad != 0 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	if A&3 != 0 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(A)))
	if io&31 != 12 {
		bo = az
		bp = ad
		bq = aA
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ez = ey & -2
	cA = ez
	ae = ez
	af = ey
	goto b6
b7:
	bm = cA
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 18074620 {
		eB = bm
		goto cc
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cB != 0 {
		bm = cB
		goto co
	}
	cC = cB
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn3988(m, ae, 18074620)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		br = cC
		bs = ae
		bt = af
		bu = 0
		goto c
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	eC = A + 20
	if af&1 != 0 {
		goto cp
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = iu
cq:
	bn = eD
	goto ce
cp:
	eD = eC
	goto cq
cf:
	m.StepsLeft = b - 1
	iw = Fn7469(m, bn, ac)
	a = m.M
	b = m.StepsLeft
	eE = 1
	ix = m.G1
	if ix == eE {
		br = bn
		bs = ae
		bt = af
		bu = eE
		goto c
	}
	aC = iw
	goto cg
ch:
	if aC != 0 {
		goto b
	}
	if ac == 0 {
		goto b
	}
	if ac&3 != 0 {
		goto b
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn4436(m, A, ac)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		br = aC
		bs = ae
		bt = af
		bu = 2
		goto c
	}
	goto b
ck:
	eF = base.B2i32(aC == 0)
	goto u
cl:
	m.StepsLeft = b - 1
	Fn3989(m, A, 16796333)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		br = bo
		bs = bp
		bt = bq
		bu = 3
		goto c
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i = i + 1
	eq = cD
	L = L + 4
	er = bk
	goto aI
aO:
	iR = m.G1
	if iR == 2 {
		goto cr
	}
	bD = K
cs:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto ct
	}
	eG = 0
cu:
	if base.B2i32(iY == 0)|base.B2i32(eG == 0) != 0 {
		goto cv
	}
	eH = bD
cw:
	i8 = m.G1
	if i8 == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jj = m.G1
	if jj == 1 {
		j = G
		k = V
		l = bv
		n = bw
		o = bx
		p = by
		q = bz
		r = bA
		s = bB
		t = K
		u = bC
		v = 8
		goto a
	}
	cE = eJ
	goto aP
cr:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	bD = iX
	goto cs
cy:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	eI = 4
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + eI
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bD
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + eI
	eJ = 0
	goto v
ct:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	eG = i5
	goto cu
cv:
	m.StepsLeft = b - 1
	i6 = Fn7272(m, bD)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cy
	}
	eH = i6
	goto cw
cx:
	eJ = eH
	goto v
aQ:
	jm = *(*int32)(unsafe.Add(a, uint32(bF+aF)))
	bK = jm
	goto aR
aS:
	bL = 0
	jo = m.G1
	if jo == 2 {
		goto cz
	}
	B = K
	ag = bK
	aH = bL
	eK = bL
	aI = bL
cA:
	jy = m.G1
	if jy == 2 {
		goto cB
	}
	aJ = bL
cC:
	jF = m.G1
	if jF != 0 {
		goto cD
	}
	ah = base.B2i32(B == 0)
cE:
	jG = m.G1
	if jG == 0 {
		goto cF
	}
	cF = aH
	ai = ah
	aj = aI
cG:
	jI = m.G1
	if jI == 0 {
		goto cH
	}
	cH = cF
cI:
	jJ = m.G1
	eN = 0
	if base.B2i32(jJ == eN)|base.B2i32(aJ == eN) != 0 {
		goto cJ
	}
cK:
	jL = m.G1
	if jL == 0 {
		goto cL
	}
	eO = cH
cM:
	jM = m.G1
	if jM == 0 {
		goto cN
	}
	bN = eO
cO:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(aJ == 1) != 0 {
		goto cP
	}
	aK = bN
cQ:
	jR = m.G1
	if jR == 0 {
		goto cR
	}
cS:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(aJ == 2) != 0 {
		goto cT
	}
d:
	jU = m.G1
	if jU == 0 {
		goto cU
	}
	bO = aK
	bP = ai
	bQ = aj
j:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(aJ == 3) != 0 {
		goto cV
	}
cW:
	jX = m.G1
	if jX == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j7 = m.G1
	if j7 == 1 {
		j = G
		k = V
		l = bE
		n = aE
		o = bK
		p = aF
		q = bG
		r = bH
		s = bI
		t = K
		u = bJ
		v = 9
		goto a
	}
	eT = eS
	goto aT
cz:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aG)))
	ju = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	B = jt
	ag = jx
	aH = ju
	eK = jv
	aI = jw
	goto cA
e:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bU
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bT
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	eS = 0
	goto w
cB:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	aJ = jE
	goto cC
cD:
	ah = eK
	goto cE
cF:
	if ah != 0 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	if B&3 != 0 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	jH = *(*int32)(unsafe.Add(a, uint32(B)))
	if jH&31 != 12 {
		bO = aH
		bP = ah
		bQ = aI
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B+16)))
	eM = eL & -2
	cF = eM
	ai = eM
	aj = eL
	goto cG
cH:
	bM = cF
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == 18074620 {
		eO = bM
		goto cM
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bM+52)))
	if cG != 0 {
		bM = cG
		goto cY
	}
	cH = cG
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3988(m, ai, 18074620)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		bR = cH
		bS = ai
		bT = aj
		bU = 0
		goto e
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	eP = B + 20
	if aj&1 != 0 {
		goto cZ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = jN
c0:
	bN = eQ
	goto cO
cZ:
	eQ = eP
	goto c0
cP:
	m.StepsLeft = b - 1
	jP = Fn7469(m, bN, ag)
	a = m.M
	b = m.StepsLeft
	eR = 1
	jQ = m.G1
	if jQ == eR {
		bR = bN
		bS = ai
		bT = aj
		bU = eR
		goto e
	}
	aK = jP
	goto cQ
cR:
	if aK != 0 {
		goto d
	}
	if ag == 0 {
		goto d
	}
	if ag&3 != 0 {
		goto d
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn4436(m, B, ag)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		bR = aK
		bS = ai
		bT = aj
		bU = 2
		goto e
	}
	goto d
cU:
	eS = base.B2i32(aK == 0)
	goto w
cV:
	m.StepsLeft = b - 1
	Fn3989(m, B, 16796333)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		bR = bO
		bS = bP
		bT = bQ
		bU = 3
		goto e
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	at = bE
	z = aE + 1
	d8 = eT
	au = aF + 4
	H = bG
	d9 = bH
	av = bI
	X = bJ
	goto ay
aV:
	m.G0 = aN + 16
	m.StepsLeft = b
	return bV
}
func Fn3154(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, h, a4, a5, T, ae, af, ag, ah, ai, a6 int32
	var a7, aj, ak, al, am, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, a8 int32
	var a9, aD, U, O, ck, V, cl, ba, aE, bb, cm, an, ao, cn, bc, bd int32
	var co, cp, l, cq, cr, be, cs, bf, bg, aF, ap, ct, bh, bi, cu, cv int32
	var bj, W, aG, aH, i, cw, bk, bl, bm, bn, p, t, j, bo, bp, X int32
	var Y, bq, aI, g, br, q, r, cx, bs, aJ, cy, aq, cz, cA, bt, bu int32
	var cB, bv, bw, ar, aK, aL, s, cC, cD, cE, f, cF, bx, as, P, n int32
	var cG, cH, by, cI, at, k, cJ, cK, cL, J, cM, bz, Q, bA, cN, cO int32
	var au, cP, cQ, cR, av, cS, cT, cU, aw, bB, aM, aN, cV, aO, bC, Z int32
	var K, cW, cX, aa, ax, cY, ay, aP, aQ, cZ, c0, c1, az, aR, aS, L int32
	var R, c2, bD, bE, bF, bG, ab, ac, N, bH, S, bI, c3, bJ, c4, c5 int32
	var bK, c6, aT, bL, c7, c8, bM, c9, aU, aA, ad, da, db, dc, bN, aV int32
	var bO, bP, bQ, aW, aX, aB, aY, aZ, a0, a1, a2, dd, a3, de, aC, df int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	c = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	h = l0
	a4 = c
	a5 = c
	T = c
	ae = c
	af = c
	ag = c
	ah = c
	ai = c
	a6 = c
	a7 = c
	aj = c
	ak = c
	al = c
	am = c
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	o = c
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	aD = a4
	U = a5
	O = a6
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	an = aD
	ao = a7
q:
	cn = m.G1
	bc = 0
	if base.B2i32(cn == bc)|base.B2i32(o == bc) != 0 {
		goto r
	}
	l = T
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	aF = h
	ap = an
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	W = aF
	aG = ap
	aH = l
	i = ao
c:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	bl = aH
	bm = ae
	bn = ah
	p = aj
	t = am
z:
	j = W
	bo = aG
	bp = U
	X = bl
	Y = bm
	bq = af
	aI = ag
	g = bn
	br = ai
	q = ak
	r = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto B
	}
	ar = bo
	aK = bp
	aL = bq
	s = br
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	f = aI
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	as = ar
	P = aK
	n = aL
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	at = as
	k = Y
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	J = X
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	bz = at
M:
	Q = bz
	bA = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto O
	}
	au = bA
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
	av = au
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	aM = Q
	aN = av
V:
	cV = m.G1
	if cV == 0 {
		az = j
		aR = aM
		aS = aN
		L = J
		R = k
		goto d
	}
	aO = aM
	bC = aN
	Z = J
	K = k
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	ay = j
	aP = aO
	aQ = bC
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	az = ay
	aR = aP
	aS = aQ
	L = Z
	R = K
d:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	bF = aR
	bG = n
	ab = q
	ac = r
ad:
	N = bF
	bH = aS
	S = bG
	bI = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	aA = bH
	ad = bI
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 7) != 0 {
		goto ah
	}
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bP = aA
	bQ = S
ak:
	aW = az
	aX = bP
	aB = L
	aY = R
	aZ = bQ
	a0 = ad
	a1 = ab
	a2 = ac
e:
	dd = m.G1
	if dd == 0 {
		goto al
	}
am:
	aC = aB
b:
	df = m.G1
	if df == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 60
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = bW
	a4 = bX
	a5 = bY
	T = ca
	ae = bZ
	af = b0
	ag = b1
	ah = b2
	ai = b3
	a6 = b4
	a7 = b5
	aj = b6
	ak = b7
	al = b8
	am = b9
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = I
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 60
	m.StepsLeft = b
	return 0
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto m
n:
	cj = m.G0
	a8 = cj - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = a9
	U = a9 & 8192
	O = a8
	goto o
p:
	if U == 0 {
		goto ao
	}
	ba = int32(uint32(aD) >> 15)
	aE = ba & 127
	if aE != 0 {
		W = h
		aG = ba
		aH = T
		i = aE
		goto c
	}
	bb = aE
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[30]))
	an = cm
	ao = bb
	goto q
ao:
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		bb = V
		goto ap
	}
	cl = base.B2i32(0 < V)
	if 0 < V {
		W = h
		aG = cl
		aH = T
		i = V
		goto c
	}
	aC = 0
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	co = Fn3032(m, an, bd)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = h
		v = an
		w = U
		x = T
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bd
		goto a
	}
	l = co
	goto s
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cr&32 != 0 {
		goto aq
	}
	be = h + 20
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = cs
ar:
	aF = bf
	ap = bg
	goto u
aq:
	bf = h
	bg = h + 12
	goto ar
v:
	bh = 0
	m.StepsLeft = b - 1
	Fn3036(m, l, bh, bh, ap, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cu = m.G1
	if cu == bi {
		u = aF
		v = ap
		w = U
		x = l
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bi
		goto a
	}
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		aC = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj & -4161537
	aC = l
	goto b
y:
	bk = 0
	bl = bk
	bm = -1
	bn = bk
	p = W + 12
	t = W + 20
	goto z
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bs & 8192
	if aJ != 0 {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = cy
at:
	cz = base.B2i32(aq <= g)
	if aq <= g {
		goto au
	}
	if aJ != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = cA
aw:
	bu = g << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	bv = bu
	bw = cB
ax:
	ar = bw
	aK = bv
	aL = aq
	s = aJ
	goto C
as:
	aq = int32(uint32(bs)>>15) & 127
	goto at
au:
	bv = cz
	bw = 2
	goto ax
av:
	bt = p
	goto aw
D:
	m.StepsLeft = b - 1
	cD = Fn6063(m, ar, 7, 16781379, 3361)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = j
		v = ar
		w = aK
		x = X
		y = Y
		z = aL
		A = aI
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 2
		goto a
	}
	f = cD
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bx & 8192
	P = base.B2i32(0 <= Y)
	n = bx
	goto G
H:
	if P != 0 {
		aO = as
		bC = P
		Z = X
		K = Y
		goto W
	}
	if as != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	by = cH
az:
	cI = *(*int32)(unsafe.Add(a, _consts[30]))
	at = cI
	k = by
	goto I
ay:
	by = int32(uint32(n)>>15) & 127
	goto az
J:
	m.StepsLeft = b - 1
	cK = Fn3032(m, at, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = j
		v = at
		w = P
		x = X
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 3
		goto a
	}
	J = cK
	goto K
L:
	if k <= 0 {
		aW = j
		aX = P
		aB = J
		aY = k
		aZ = n
		a0 = s
		a1 = q
		a2 = r
		goto e
	}
	bz = 0
	goto M
O:
	cO = *(*int32)(unsafe.Add(a, _consts[30]))
	au = cO
	goto P
Q:
	m.StepsLeft = b - 1
	cQ = Fn3032(m, au, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		u = j
		v = Q
		w = au
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 4
		goto a
	}
	av = cQ
	goto R
S:
	m.StepsLeft = b - 1
	Fn3044(m, J, Q, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = j
		v = Q
		w = av
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 5
		goto a
	}
	goto T
U:
	aw = Q + 1
	bB = base.B2i32(k != aw)
	if k != aw {
		Q = aw
		bA = bB
		goto N
	}
	aM = aw
	aN = bB
	goto V
X:
	if aO != 0 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aa = cX
aB:
	ax = base.B2i32(K != aa)
	if ax == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	cY = *(*int32)(unsafe.Add(a, _consts[33]))
	ay = cY
	aP = aa
	aQ = ax
	goto Y
aA:
	aa = int32(uint32(n)>>15) & 127
	goto aB
aC:
	if K != 0 {
		az = j
		aR = aa
		aS = ax
		L = Z
		R = K
		goto d
	}
	aW = j
	aX = ax
	aB = Z
	aY = 0
	aZ = n
	a0 = s
	a1 = q
	a2 = r
	goto e
Z:
	m.StepsLeft = b - 1
	Fn3962(m, ay, 16967060, O)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = ay
		v = aP
		w = aQ
		x = Z
		y = K
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = 12
	bE = 0
	bF = bE
	bG = bE
	ab = f + bD
	ac = L + bD
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ&8192 == 0 {
		goto aD
	}
	if uint32(N) < uint32(int32(uint32(bJ)>>15)&127) {
		bK = ac
		goto f
	}
	aT = 2
g:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&8192 == 0 {
		goto aE
	}
	if uint32(N) < uint32(int32(uint32(bL)>>15)&127) {
		bM = ab
		goto h
	}
	aU = 2
i:
	aA = aU
	ad = aT
	goto ag
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK+S)))
	aT = c6
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	bK = c5
	goto f
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N < c4 {
		goto aF
	}
	aT = 2
	goto g
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	aU = c9
	goto i
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bM = c8
	goto h
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if N < c7 {
		goto aG
	}
	aU = 2
	goto i
ah:
	m.StepsLeft = b - 1
	Fn3044(m, ad, g, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = az
		v = N
		w = aA
		x = L
		y = R
		z = S
		A = f
		B = g
		C = ad
		D = i
		E = p
		F = ab
		G = ac
		H = t
		I = 7
		goto a
	}
	goto ai
aj:
	bN = S + 4
	aV = N + 1
	bO = base.B2i32(R != aV)
	if R != aV {
		N = aV
		bH = bO
		S = bN
		bI = ad
		goto ae
	}
	bP = bO
	bQ = bN
	goto ak
al:
	a3 = g + 1
	de = base.B2i32(a3 != i)
	if a3 != i {
		j = aW
		bo = de
		bp = aX
		X = aB
		Y = aY
		bq = aZ
		aI = f
		g = a3
		br = a0
		q = a1
		r = a2
		goto A
	}
	goto am
an:
	m.G0 = O + 16
	m.StepsLeft = b
	return aC
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var C, c, D, aJ, aK, U, V, W, aL, bN, bO, bP, bQ, bR, bS, bT int32
	var E, bU, bV, aM, b, F, v, bW, aN, bX, aO, bY, bZ, g, b0, aP int32
	var aQ, b1, b2, X, aR, n, Y, o, Z, b3, aS, aT, aU, b4, aV, aa int32
	var ab, aW, aX, ac, b5, aY, b6, aZ, a0, a1, G, a2, a3, a4, a5, ad int32
	var a6, H, I, p, j, b7, h, a7, a8, a9, ae, ba, k, q, w, r int32
	var af, bb, ag, bc, bd, ah, ai, be, bf, bg, J, bh, bi, aj, bj, ak int32
	var bk, al, x, s, t, y, bl, b8, bm, b9, bn, ca, K, L, N, O int32
	var P, am, an, ao, cb, z, cc, cd, bo, ce, bp, bq, br, ap, aq, ar int32
	var as, Q, cf, R, at, cg, au, ch, ci, av, cj, ck, bs, bt, aw, cl int32
	var bu, bv, S, cm, ax, ay, az, aA, aB, aC, aD, cn, co, cp, cq, cr int32
	var cs, f, ct, cu, cv int32
	var cw, aE, bw, A, l, B, cx, cy, cz, aF, bx, by, u, T, aG, aH int64
	var aI int64
	i = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	C = l0
	c = l1
	D = l2
	aJ = i
	aK = i
	U = i
	V = i
	W = i
	aL = i
	aE = 0
h:
	bN = m.G1
	if bN == 2 {
		goto i
	}
	E = i
j:
	bU = m.G1
	if bU == 0 {
		goto k
	}
	b = aJ
	F = aK
	v = aL
l:
	bW = m.G1
	if F != 0 {
		goto m
	}
	aN = 1
n:
	if aN == 0 {
		S = v
		goto a
	}
	bX = m.G1
	aO = 0
	if base.B2i32(bX == aO)|base.B2i32(E == aO) != 0 {
		goto o
	}
	g = C
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	aa = g
	ab = F
	aW = U
	aX = V
	ac = W
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	H = aa
	I = ab
	p = aW
	j = aX
	A = aE
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	O = H
	P = I
	am = p
	an = j
	ao = ac
	aG = A
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	bo = O
x:
	ce = m.G1
	if ce != 0 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = bp
	br = c - bp
z:
	ap = bq
	aq = P
	ar = an
	as = ao
	aH = aG
	Q = br
e:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	R = ap
	at = c
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(E == 2) != 0 {
		goto C
	}
	av = R
D:
	cj = m.G1
	if cj != 0 {
		goto E
	}
	if av == 2 {
		S = v
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = ck
F:
	bt = Q
	aw = bs
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	bv = v
I:
	S = bv
a:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 44
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = bE
	c = bM
	D = bF
	aJ = bG
	aK = bH
	U = bI
	V = bJ
	W = bK
	aL = bL
	aE = cw
	goto h
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 44
	m.StepsLeft = d
	return 0
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	E = bT
	goto j
k:
	bV = m.G0
	aM = bV - 48
	m.G0 = aM
	b = aM
	F = base.B2i32(c == 0)
	v = -1
	goto l
m:
	aN = bW
	goto n
o:
	m.StepsLeft = d - 1
	bY = Fn6067(m, C)
	a = m.M
	d = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ax = C
		ay = c
		az = F
		aA = U
		aB = V
		aC = W
		aI = aE
		aD = 0
		goto b
	}
	g = bY
	goto p
q:
	if g&1 != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ&16384 == 0 {
		goto L
	}
	X = g + 12
	aR = int32(uint32(aQ)>>15) & 511
M:
	n = X
	Y = aR<<2 + X
N:
	o = Y
	Z = n - Y
O:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b3 = base.B2i32(uint32(o) <= uint32(n))
	if uint32(o) <= uint32(n) {
		aV = b3
		goto P
	}
	aS = 4
	aT = Z + aS
	aU = o - aS
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b4 == 0 {
		o = aU
		Z = aT
		goto O
	}
	aV = aT
P:
	aa = base.B2i32(o != n)
	ab = o
	aW = aV
	aX = n
	ac = Z
	goto r
K:
	aP = g >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g>>1 ^ aP - aP
	n = b + 24
	Y = b + 28
	goto N
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	X = b1
	aR = b2
	goto M
s:
	if aa == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	aZ = base.I32_clz(b6)
	a0 = aZ & 7
	a1 = 0
	G = a1 - (ac + int32(uint32(aZ)>>3))
	if 536870911 < uint32(G) {
		goto R
	}
	a2 = a0
	a3 = G
S:
	a4 = a3<<3 - a2
	a5 = base.I32_div_u_s(a4, c)
	ad = a4 - a5*c
	if ad != 0 {
		goto T
	}
	a6 = 0
U:
	bt = a6
	aw = a5 + base.B2i32(ad != 0)
	goto G
R:
	bw = base.I64_extend_i32_u(G) << 3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	H = a0
	I = G
	p = a1
	j = b + 32
	A = bw
	goto t
Q:
	aY = 0
	a2 = aY
	a3 = aY
	goto S
T:
	a6 = c - ad
	goto U
u:
	if H == 0 {
		goto V
	}
	l = A&4294967288 - base.I64_extend_i32_u(H)
	h = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if uint64(l) < 4294967296 {
		k = p
		q = j
		w = h
		B = l
		r = 2
		goto c
	}
	a7 = int32(uint32(I)>>29) - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	a8 = 0
	a9 = base.B2i32(a7 == a8)
	if a9 == a8 {
		k = p
		q = j
		w = h
		B = l
		r = 2
		goto c
	}
	if h == 0 {
		goto W
	}
	if uint32(h) < uint32(c) {
		goto X
	}
	ba = 1
	k = ba
	q = b + 28
	w = h
	B = l
	r = ba
c:
	af = r << 2
	if af != 0 {
		goto Y
	}
Z:
	bb = af ^ 12
	if bb != 0 {
		goto aa
	}
ab:
	if (c-1)&c == 0 {
		goto ac
	}
	J = r << 2
	bh = J - 4
	bi = *(*int32)(unsafe.Add(a, uint32(b+40+bh)))
	aj = base.I32_div_u_s(bi, c)
	*(*int32)(unsafe.Add(a, uint32(bh+(b+24)))) = aj
	bj = bi - c*aj
	if k != 0 {
		al = aj
		x = k
		s = q
		t = J
		u = B
		y = bj
		goto f
	}
	ak = J - 8
	bk = b + 24
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(ak+(b+40)))))
	aF = cz | base.I64_extend_i32_u(bj)<<32
	bx = base.I64_extend_i32_u(c)
	by = base.I64_div_u_s(aF, bx)
	*(*uint32)(unsafe.Add(a, uint32(ak+bk))) = uint32(by)
	al = ak
	x = bk
	s = q
	t = J
	u = aF
	y = base.I32_wrap_i64(aF - bx*by)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	bl = 0
	if y == bl {
		ap = y
		aq = al
		ar = s
		as = t
		aH = u
		Q = bl
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	if bm != 0 {
		K = x
		L = s
		N = t
		T = u
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if bn != 0 {
		K = x
		L = s
		N = t
		T = u
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca + 1
	K = x
	L = s
	N = t
	T = u
d:
	O = b + 20
	P = b + 16
	am = K
	an = L
	ao = N
	aG = T
	goto v
X:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = p
	L = j
	N = h
	T = l
	goto d
V:
	k = p
	q = j
	w = base.I32_wrap_i64(A)
	B = A
	r = 2
	goto c
W:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	ap = a9
	aq = I
	ar = j
	as = h
	aH = l
	Q = ae
	goto e
Y:
	base.MemoryCopy(m, b+24, b+40, af)
	goto Z
aa:
	base.MemoryFill(m, q, int32(0), bb)
	goto ab
ac:
	ag = r << 2
	bc = ag - 4
	bd = *(*int32)(unsafe.Add(a, uint32(b+40+bc)))
	ah = base.I32_clz(c) ^ 31
	*(*int32)(unsafe.Add(a, uint32(bc+(b+24)))) = int32(uint32(bd) >> (uint(ah) % 32))
	if k == 0 {
		goto ad
	}
	bf = ag
	bg = k
ae:
	al = bf
	x = bg
	s = ah
	t = w
	u = B
	y = w & (c - 1)
	goto f
ad:
	ai = ag - 8
	be = ai + (b + 24)
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(ai+(b+40)))))
	cy = int64(uint64(cx|base.I64_extend_i32_u(bd)<<32) >> (uint(base.I64_extend_i32_u(ah)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(be))) = uint32(cy)
	bf = ai
	bg = be
	goto ae
w:
	z = 1
	m.StepsLeft = d - 1
	cc = Fn3241(m, z, O, z, P, z, 4, 0, 64)
	a = m.M
	d = m.StepsLeft
	cd = m.G1
	if cd == z {
		ax = O
		ay = c
		az = P
		aA = am
		aB = an
		aC = ao
		aI = aG
		aD = z
		goto b
	}
	bo = cc
	goto x
y:
	bq = bo
	br = am
	goto z
A:
	R = b + 24
	at = b + 12
	goto B
C:
	au = 1
	m.StepsLeft = d - 1
	ch = Fn3241(m, au, R, 3, at, au, 4, 0, 64)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == au {
		ax = R
		ay = at
		az = aq
		aA = Q
		aB = ar
		aC = as
		aI = aH
		aD = 2
		goto b
	}
	av = ch
	goto D
E:
	bs = av
	goto F
H:
	bu = -1
	if aw == bu {
		S = bu
		goto a
	}
	if D != 0 {
		goto af
	}
ag:
	bv = aw
	goto I
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	goto ag
J:
	m.G0 = b + 48
	m.StepsLeft = d
	return S
}
func Fn3545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cy, cz, cA, cB, cC, q, cD, cE, cF, cG, cH, cI, cJ, c, e int32
	var a8, U, a9, r, n, cK, cL, cM, cN, cO, cP, cQ, o, cR, cS, ba int32
	var cT, V, d, cU, W, cV, bb, E, cW, cX, cY, cZ, c0, X, c1, c2 int32
	var c3, c4, Y, bc, bd, be, c5, c6, c7, c8, c9, da, db, bf, dc, dd int32
	var az, bg, bh, bi, bj, bk, de, Z, df, bl, aa, bm, ab, dg, bn, dh int32
	var bo, bp, bq, br, bs, di, aA, aB, dj, bt, dk, dl, dm, dn, do, dp int32
	var dq, dr, ac, ds, dt, du, dv, bu, dw, bv, ad, dx, bw, F, ae, dy int32
	var G, dz, dA, bx, dB, af, dC, dD, ag, H, dE, by, bz, dF, aC, dG int32
	var aD, aE, I, J, bA, bB, bC, bD, aF, aG, bE, bF, aH, K, aI, k int32
	var dH, dI, ah, dJ, ai, dK, bG, aj, dL, aJ, B, bH, bI, bJ, bK, aK int32
	var bL, bM, bN, aL, bO, bP, dM, L, bQ, bR, bS, C, bT, aM, ak, al int32
	var dN, dO, dP, aN, dQ, N, am, an, dR, dS, dT, dU, bU, ao, bV, dV int32
	var bW, p, dW, h, dX, dY, bX, dZ, bY, ap, O, P, Q, d0, d1, aq int32
	var d2, ar, d3, bZ, as, d4, aO, D, b0, b1, b2, b3, aP, b4, b5, b6 int32
	var aQ, b7, b8, d5, R, aR, b9, ca, cb, aS, cc, aT, d6, cd, ce, cf int32
	var cg, d7, aU, aV, aW, ch, S, aX, at, aY, aZ, d8, d9, ea, ci, l int32
	var f, i, g, j, eb, ec, au, ed, ee, a0, ef, cj, eg, T, eh, av int32
	var ei, a1, ej, a2, ek, ck, el, a3, a4, a5, aw, em, en, cl, cm, eo int32
	var cn, a6, ep, eq, ax, ay, er, es, et, co, cp, cq, eu, ev, a7, ew int32
	var ex, ey, s, t, u, v, w, x, y, ez, eA, eB, eC, eD, eE, z int32
	var eF, eG, eH int32
	var cr, cs, ct, cu, cv, cw, cx int64
	A = 0
	cy = m.G1
	if cy == 2 {
		goto m
	}
	c = l0
	e = l1
	a8 = A
	U = A
	a9 = A
	r = A
	n = A
n:
	cK = m.G1
	if cK == 2 {
		goto o
	}
	o = A
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	V = a8
	d = a9
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	W = V
t:
	cV = m.G1
	bb = 0
	if base.B2i32(cV == bb)|base.B2i32(o == bb) != 0 {
		goto u
	}
v:
	bu = W
w:
	dw = m.G1
	if dw == 0 {
		goto x
	}
	ad = bu
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	F = ad
	ae = U
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	G = ae
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	af = F
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	aH = af
	K = G
	aI = r
	k = n
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	aM = aH
	ak = K
	al = aI
I:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
	aN = aM
K:
	dQ = m.G1
	if dQ == 0 {
		l = e
		f = aN
		i = ak
		g = al
		j = k
		goto a
	}
	N = aN
	am = ak
	an = al
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	ap = N
	O = am
	P = an
	Q = k
g:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	ca = ap
O:
	cb = ca
	aS = O
	cc = P
	aT = Q
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	cd = cb
	ce = aS
	cf = cc
	cg = aT
R:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	aX = cd
	at = ce
	aY = cf
	aZ = cg
T:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(o == 3) != 0 {
		goto U
	}
	ci = aX
V:
	l = e
	f = ci
	i = at
	g = aY
	j = aZ
a:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	T = l
X:
	eh = m.G1
	if eh == 0 {
		goto Y
	}
	av = T
Z:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	a5 = av
	aw = g
ab:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
ad:
	cl = a5
	cm = aw
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	cn = cl
	a6 = cm
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	ax = c
	ay = cn
ai:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(o == 5) != 0 {
		goto aj
	}
ak:
	et = m.G1
	if et == 0 {
		goto al
	}
	co = ax
	cp = ay
	cq = a6
am:
	eu = m.G1
	if eu == 0 {
		goto an
	}
	a7 = co
ao:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(o == 6) != 0 {
		goto ap
	}
aq:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = cD
	e = cJ
	a8 = cE
	U = cF
	a9 = cG
	r = cH
	n = cI
	goto n
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = y
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = x
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return
o:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	o = cQ
	goto p
q:
	cS = m.G0
	ba = cS - 96
	m.G0 = ba
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
	V = cT
	d = ba
	goto r
s:
	if V != 0 {
		bu = V
		goto w
	}
	W = d + 28
	goto t
u:
	E = 0
	cW = m.G1
	if cW == 2 {
		goto as
	}
	Y = W
	bc = E
	bd = E
	be = E
at:
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	bf = E
av:
	dc = m.G1
	if dc == 0 {
		goto aw
	}
	bl = E
	aa = bc
	bm = bd
	ab = be
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	aB = bm
az:
	dj = m.G1
	bt = 0
	if base.B2i32(dj == bt)|base.B2i32(bf == bt) != 0 {
		goto aA
	}
h:
	dl = m.G1
	if dl == 0 {
		goto aB
	}
i:
	dv = m.G1
	if dv == 1 {
		s = c
		t = e
		u = W
		v = U
		w = r
		x = n
		y = 0
		goto b
	}
	goto v
as:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = c1
	bc = c4
	bd = c2
	be = c3
	goto at
aC:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	goto i
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bf = db
	goto av
aw:
	dd = m.G0
	az = dd - 16
	m.G0 = az
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	if bh != 0 {
		Z = bh
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		Z = bj
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	Z = de
j:
	df = *(*int32)(unsafe.Add(a, uint32(bg+44)))
	bl = base.B2i32(Z != df)
	aa = az
	bm = Z
	ab = bg
	goto ax
ay:
	if bl == 0 {
		goto aD
	}
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	if bp != 0 {
		aA = bp
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bq
	br = 0
	bs = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	if bs == br {
		aA = br
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	aA = di
k:
	aB = aA
	goto az
aD:
	bn = ab + 48
	dh = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = dh + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	goto h
aA:
	m.StepsLeft = b - 1
	Fn9054(m, aB, ab, Y)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aC
	}
	goto h
aB:
	m.G0 = aa + 16
	goto i
x:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	ad = base.B2i32(c == bv)
	goto y
z:
	if ad != 0 {
		cb = ad
		aS = U
		cc = r
		aT = n
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, _consts[34]))
	F = bw
	ae = base.B2i32(bw == 0)
	goto A
B:
	if ae != 0 {
		ap = F
		O = ae
		P = r
		Q = n
		goto g
	}
	G = d + 32
	goto C
D:
	m.StepsLeft = b - 1
	dA = Fn7433(m, F, c, G)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dB = m.G1
	if dB == bx {
		s = c
		t = e
		u = F
		v = G
		w = r
		x = n
		y = bx
		goto b
	}
	af = dA
	goto E
F:
	dD = base.B2i32(af == 0)
	if af == 0 {
		ap = dD
		O = G
		P = r
		Q = n
		goto g
	}
	ag = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = base.B2i32(H < ag)
	if H < ag {
		ap = H
		O = dE
		P = ag
		Q = n
		goto g
	}
	by = H & 16777215
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	if by < bz {
		goto aE
	}
	aC = ag
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = c
	aE = dG
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if J != 0 {
		goto aH
	}
	bA = 0
aI:
	if bA == 0 {
		goto aJ
	}
	bD = 1
	if uint32((I-65)&255) < 26 {
		goto aK
	}
	aF = I
aL:
	if uint32((J-65)&255) < 26 {
		goto aM
	}
	aG = J
aN:
	if aF == aG&255 {
		aD = aD + bD
		aE = aE + bD
		goto aG
	}
	if base.I32_extend8_s(aG) < base.I32_extend8_s(aF) {
		goto aO
	}
	bE = -1
aP:
	bF = bE
aQ:
	aH = H
	K = base.B2i32(bF == 0)
	aI = aC
	k = bz
	goto G
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(by<<4)+uint32(_consts[1])))
	aC = dF
	goto aF
aH:
	bA = I
	goto aI
aJ:
	if J&255 != 0 {
		goto aR
	}
	bB = 0
aS:
	if I != 0 {
		goto aT
	}
	bC = bB
aU:
	bF = bC
	goto aQ
aR:
	bB = -1
	goto aS
aT:
	bC = 1
	goto aU
aK:
	aF = I | 32
	goto aL
aM:
	aG = J | 32
	goto aN
aO:
	bE = 1
	goto aP
H:
	if K != 0 {
		N = aH
		am = K
		an = aI
		goto L
	}
	if c&3 == 0 {
		B = c
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dI == 0 {
		goto aV
	}
	ah = c + 1
	if ah&3 == 0 {
		B = ah
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dJ == 0 {
		L = ah
		goto d
	}
	ai = c + 2
	if ai&3 == 0 {
		B = ai
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dK == 0 {
		L = ai
		goto d
	}
	bG = 3
	aj = c + bG
	if aj&bG == 0 {
		B = aj
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dL == 0 {
		L = aj
		goto d
	}
	aJ = c + 4
	if aJ&3 != 0 {
		L = aJ
		goto d
	}
	B = aJ
c:
	bH = B - 5
	bI = B - 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aK = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aK
		goto aW
	}
	bN = bK
	aL = aK
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dM != 0 {
		bN = bP
		aL = aL + bO
		goto aX
	}
	L = bP
d:
	bQ = L - c
aY:
	if 63 < uint32(bQ) {
		goto aZ
	}
	bR = 0
	bS = k + 1
	if 256 < bS {
		goto a0
	}
	C = bS
a1:
	bT = base.B2i32(C < 0)
	if C < 0 {
		l = e
		f = C
		i = bT
		g = bR
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = C
	aM = C
	ak = bT
	al = bR
	goto I
aV:
	bQ = 0
	goto aY
aZ:
	l = e
	f = -1
	i = K
	g = 0
	j = k
	goto a
a0:
	C = -2
	goto a1
J:
	m.StepsLeft = b - 1
	dO = Fn3546(m, 18719756, k, c, e)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		s = c
		t = e
		u = aM
		v = ak
		w = al
		x = k
		y = 2
		goto b
	}
	aN = dO
	goto K
M:
	dS = *(*int32)(unsafe.Add(a, uint32(an+68)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS&16777215<<4)+uint32(_consts[35])))
	if dT == 0 {
		goto a2
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(an+71))))
	if dU&1 != 0 {
		l = e
		f = -3
		i = am
		g = 0
		j = k
		goto a
	}
a2:
	bU = 0
	ao = N << 4
	bV = ao + 18719756
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	if dV != 0 {
		l = e
		f = N
		i = am
		g = bU
		j = bV
		goto a
	}
	bW = 8
	p = e + bW
	dW = *(*int32)(unsafe.Add(a, uint32(p)+56))
	cr = *(*int64)(unsafe.Add(a, uint32(p)))
	cs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(p)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(p)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(p)+32))
	cw = *(*int64)(unsafe.Add(a, uint32(p)+40))
	cx = *(*int64)(unsafe.Add(a, uint32(p)+48))
	h = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(h+56))) = cx
	*(*int64)(unsafe.Add(a, uint32(h+48))) = cw
	*(*int64)(unsafe.Add(a, uint32(h+40))) = cv
	*(*int64)(unsafe.Add(a, uint32(h+32))) = cu
	*(*int64)(unsafe.Add(a, uint32(h+24))) = ct
	*(*int64)(unsafe.Add(a, uint32(h+16))) = cs
	bX = h + bW
	*(*int64)(unsafe.Add(a, uint32(bX))) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cs
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ct
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cv
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = dW
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = dZ
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35]))) = bY
	l = bY
	f = N
	i = h
	g = bU
	j = bV
	goto a
N:
	if c&3 == 0 {
		D = c
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d1 == 0 {
		goto a3
	}
	aq = c + 1
	if aq&3 == 0 {
		D = aq
		goto e
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if d2 == 0 {
		R = aq
		goto f
	}
	ar = c + 2
	if ar&3 == 0 {
		D = ar
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if d3 == 0 {
		R = ar
		goto f
	}
	bZ = 3
	as = c + bZ
	if as&bZ == 0 {
		D = as
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if d4 == 0 {
		R = as
		goto f
	}
	aO = c + 4
	if aO&3 != 0 {
		R = aO
		goto f
	}
	D = aO
e:
	b0 = D - 5
	b1 = D - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 4
	b3 = b0 + b2
	aP = b1 + b2
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b5 = -2139062144
	if (16843008-b4|b4)&b5 == b5 {
		b0 = b3
		b1 = aP
		goto a4
	}
	b6 = b3
	aQ = aP
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 1
	b8 = b6 + b7
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if d5 != 0 {
		b6 = b8
		aQ = aQ + b7
		goto a5
	}
	R = b8
f:
	aR = R - c
a6:
	b9 = base.B2i32(uint32(aR) <= 63)
	if uint32(aR) <= 63 {
		cd = b9
		ce = O
		cf = P
		cg = Q
		goto R
	}
	ca = b9
	goto O
a3:
	aR = 0
	goto a6
Q:
	l = e
	f = -1
	i = aS
	g = 1
	j = aT
	goto a
S:
	aU = 1
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = aV + aU
	ch = base.B2i32(256 < aW)
	if 256 < aW {
		goto a7
	}
	S = aW
a8:
	if S < 0 {
		l = e
		f = S
		i = aV
		g = aU
		j = ch
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = S
	aX = S
	at = aV
	aY = aU
	aZ = ch
	goto T
a7:
	S = -2
	goto a8
U:
	m.StepsLeft = b - 1
	d9 = Fn3546(m, 18719756, at, c, e)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		s = c
		t = e
		u = aX
		v = at
		w = aY
		x = aZ
		y = 3
		goto b
	}
	ci = d9
	goto V
W:
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	if ec == 0 {
		goto a9
	}
ba:
	T = f + 3
	goto X
a9:
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	ed = *(*int32)(unsafe.Add(a, uint32(au+184)))
	ee = *(*int32)(unsafe.Add(a, uint32(au+44)))
	if ed == ee {
	}
	a0 = au + 48
	ef = *(*int32)(unsafe.Add(a, uint32(a0)))
	cj = ef - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cj
	*(*int32)(unsafe.Add(a, uint32(d+28))) = cj
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eg == 0 {
		goto bb
	}
bc:
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(au+44))) = 0
	goto bc
Y:
	switch T {
	case 0:
		cn = T
		a6 = g
		goto ag
	case 1:
		co = c
		cp = T
		cq = g
		goto am
	default:
	}
	av = base.B2i32(g == 0)
	goto Z
aa:
	if av != 0 {
		cl = av
		cm = g
		goto ae
	}
	a1 = 0
	ej = base.B2i32(f < a1)
	if f < a1 {
		a3 = ej
		a4 = a1
		goto l
	}
	a2 = f & 16777215
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	if ek <= a2 {
		a3 = a2
		a4 = 0
		goto l
	}
	ck = a2 << 4
	el = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	a3 = ck + 18719764
	a4 = el
l:
	a5 = a3
	aw = a4
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3547(m, c, aw)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		s = c
		t = a5
		u = f
		v = i
		w = aw
		x = j
		y = 4
		goto b
	}
	goto ad
af:
	m.G0 = d + 96
	m.StepsLeft = b
	return
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	eq = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = eq
	ay = d + 16
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, ax, 16898980, ay)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		s = ax
		t = ay
		u = f
		v = i
		w = a6
		x = j
		y = 5
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	ev = *(*int32)(unsafe.Add(a, _consts[36]))
	a7 = ev
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, a7, 16968407, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = a7
		t = cp
		u = f
		v = i
		w = cq
		x = j
		y = 6
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, b6, b7, b8, b9, ca, w, cb, cc, cd, ce, cf, cg, ap, aq, ar int32
	var as, G, aW, ch, ci, cj, ck, cl, cm, cn, aX, co, cp, at, au, cq int32
	var aY, cr, cs, ct, cu, cv, x, cw, cx, cy, cz, cA, cB, aZ, j, av int32
	var aw, k, ax, cC, cD, cE, cF, cG, cH, cI, h, cJ, cK, e, l, cL int32
	var ay, cM, a0, a1, a2, a3, cN, cO, cP, az, c, u, aA, f, cQ, a4 int32
	var cR, cS, y, cT, cU, cV, cW, cX, cY, cZ, a5, c0, c1, d, a6, c2 int32
	var c3, aB, c4, c5, c6, c7, c8, c9, da, db, a7, dc, a8, dd, aC, de int32
	var a9, df, dg, dh, di, dj, dk, dl, ba, dm, dn, do, bb, bc, dp, T int32
	var dq, bd, dr, g, ds, H, dt, du, dv, dw, dx, U, dy, dz, dA, dB int32
	var V, be, bf, bg, dC, dD, dE, dF, dG, dH, dI, bh, dJ, dK, bi, bj int32
	var bk, bl, dL, bm, bn, bo, dM, dN, dO, aD, bp, aE, aF, aG, bq, br int32
	var aH, dP, bs, dQ, dR, dS, dT, dU, dV, dW, dX, W, dY, dZ, d0, bt int32
	var d1, i, d2, d3, d4, d5, d6, X, n, d7, I, d8, d9, ea, eb, ec int32
	var z, ed, ee, ef, eg, eh, ei, A, J, bu, bv, bw, bx, ej, ek, el int32
	var em, en, eo, ep, aI, eq, by, bz, aJ, bA, Y, bB, K, er, es, et int32
	var Z, eu, ev, ew, aa, ex, ey, ab, ez, bC, bD, eA, eB, bE, eC, bF int32
	var bG, eD, bH, eE, eF, eG, bI, ac, eH, eI, bJ, bK, eJ, eK, eL, eM int32
	var eN, eO, B, eP, eQ, eR, eS, eT, eU, bL, bM, bN, bO, eV, bP, ad int32
	var eW, eX, eY, ae, C, eZ, e0, e1, af, e2, bQ, bR, e3, e4, ag, e5 int32
	var e6, e7, e8, e9, ah, ai, aj, fa, fb, fc, aK, fd, bS, bT, aL, fe int32
	var ff, bU, fg, aM, bV, aN, fh, L, ak, al, N, am, fi, fj, fk, aO int32
	var fl, fm, bW, bX, O, v, P, Q, D, fn, fo, an, fp, aP, fq, bY int32
	var aQ, aR, bZ, fr, R, fs, ft, ao, fu, aS, fv, fw, aT, fx, fy, fz int32
	var fA, fB, fC, fD, fE, aU, fF, fG, fH, fI, fJ, fK, fL, b0, fM, b1 int32
	var fN, aV, fO, b2, fP, fQ, fR, fS, fT, fU, fV, b3, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, o, p, q, r, s, t, f5, f6, f7, f8, f9 int32
	var ga, E, gb, gc, gd, b4, ge, b5, gf, gg, gh, gi, gj, gk, gl, F int32
	var gm, gn, gp int32
	_ = eA
	S = 0
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	ap = l0
	aq = l1
	ar = l2
	as = l3
	G = l4
	aW = S
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	aX = S
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	au = aW
q:
	cq = m.G1
	aY = 0
	if base.B2i32(cq == aY)|base.B2i32(aX == aY) != 0 {
		goto r
	}
	b5 = G
s:
	gf = m.G1
	if gf == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ap = cb
	aq = cc
	ar = cd
	as = ce
	G = cf
	aW = cg
	goto m
u:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = au
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 24
	m.StepsLeft = b
	return 0
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aX = cn
	goto o
p:
	cp = m.G0
	at = cp - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = G
	au = at
	goto q
r:
	cr = m.G1
	if cr == 2 {
		goto v
	}
	aZ = S
	j = ap
	av = G
	aw = ar
	k = aq
	ax = as
w:
	cC = m.G1
	if cC == 2 {
		goto x
	}
	h = S
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	c = aZ
	u = av
	aA = aw
	f = ax
A:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(h == a4) != 0 {
		goto B
	}
	y = aA
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	T = y
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
	g = T
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	i = u
K:
	d2 = m.G1
	if d2 == 0 {
		goto L
	}
	X = j
	n = k
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bM = X
Q:
	bN = bM
	bO = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto S
	}
	ae = bN
	C = bO
T:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	af = ae
V:
	e2 = m.G1
	if e2 == 0 {
		goto W
	}
	bR = af
X:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	ag = bR
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	ah = ag
	ai = C
	aj = n
ab:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	aK = ah
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
af:
	bS = aK
	bT = ai
	aL = aj
ag:
	fe = m.G1
	if fe == 0 {
		goto ah
	}
	aM = bS
	bV = bT
	aN = aL
ai:
	fh = m.G1
	if fh == 0 {
		goto aj
	}
	L = aM
	ak = bV
	al = g
	N = aN
	am = f
g:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	aO = L
al:
	fl = m.G1
	if fl == 0 {
		goto am
	}
	bW = ak
	bX = am
an:
	O = aO
	v = bW
	P = al
	Q = N
	D = bX
b:
	fn = m.G1
	if fn == 0 {
		goto ao
	}
	aS = O
ap:
	fv = m.G1
	if fv == 0 {
		goto aq
	}
	aT = aS
ar:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
at:
	f2 = m.G1
	if f2 == 0 {
		goto au
	}
av:
	f3 = m.G1
	if f3 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ge = m.G1
	if ge == 1 {
		goto u
	}
	b5 = b4
	goto s
v:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aZ = cz
	j = cw
	av = cy
	aw = cB
	k = cA
	ax = cx
	goto w
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = t
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	b4 = 0
	goto h
x:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	h = cI
	goto y
z:
	cK = m.G0
	e = cK + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = av
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l
	cL = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ay
	cM = *(*int32)(unsafe.Add(a, uint32(l+76)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(l+a0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	cN = *(*int32)(unsafe.Add(a, uint32(a3+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(a2+a0)))
	if cN == cO {
		goto ax
	}
	az = ay
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	c = e
	u = l
	aA = az
	f = a1
	goto A
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(a3+48)))
	az = cP
	goto ay
B:
	m.StepsLeft = b - 1
	cR = Fn4561(m, 24600)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		o = j
		p = u
		q = aA
		r = k
		s = f
		t = 0
		goto a
	}
	y = cR
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	goto E
F:
	cV = m.G1
	if cV == 2 {
		goto az
	}
	d = y
	a6 = 0
aA:
	c2 = m.G0
	c3 = m.G1
	if c3 != 0 {
		goto aB
	}
	aB = c2
aC:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	a7 = 0
aE:
	if base.B2i32(c4 == 0)|base.B2i32(a7 == 0) != 0 {
		goto aF
	}
	a9 = d
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = 1
	dp = m.G1
	if dp == bc {
		o = j
		p = u
		q = y
		r = k
		s = f
		t = bc
		goto a
	}
	T = bb
	goto G
aI:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = d
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aB
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bb = 0
	goto i
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	d = c0
	a6 = c1
	goto aA
aB:
	aB = a6
	goto aC
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a7 = db
	goto aE
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	switch dc {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	case 3:
		goto aL
	}
	m.StepsLeft = b - 1
	Fn9721(m, 16981085, 16908010, 108, 16851228)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	de = m.G1
	if de == 1 {
		goto aI
	}
	a9 = aC
	goto aG
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	m.StepsLeft = b - 1
	Fn9847(m, d)
	a = m.M
	b = m.StepsLeft
	aC = -1
	goto d
aL:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = 2
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	aC = dd
	goto d
aK:
	m.StepsLeft = b - 1
	Fn9848(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = 2
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = a8
	aC = a8
	goto d
aH:
	m.G0 = aB
	bb = a9
	goto i
H:
	if T != 0 {
		dr = *(*int32)(unsafe.Add(a, uint32(c)+32))
		g = dr
		goto I
	}
	bd = c + 8
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bd
	L = j
	ak = u
	al = T
	N = k
	am = bd
	goto g
J:
	H = 0
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	V = g
	be = H
	bf = H
	bg = H
aN:
	dC = m.G1
	if dC == 2 {
		goto aO
	}
	bh = H
aP:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto aQ
	}
	bi = 12
	bj = *(*int32)(unsafe.Add(a, uint32(V+bi)))
	bk = 16
	bl = bj + bk
	dL = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+bk)))
	dM = *(*int32)(unsafe.Add(a, uint32(bo+44)))
	dN = *(*int32)(unsafe.Add(a, uint32(bn+bi)))
	if dM == dN {
		goto aR
	}
	aD = bm
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(bj+20)))
	aE = dL
	aF = bp
	aG = aD
	bq = base.B2i32(aD == bp)
aT:
	if bq != 0 {
		goto aU
	}
	br = 1
aV:
	aH = 0
	dP = m.G1
	if base.B2i32(dP == aH)|base.B2i32(bh == aH) != 0 {
		goto aW
	}
	bs = aH
aX:
	if bs != 0 {
		goto aY
	}
aZ:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		o = j
		p = u
		q = g
		r = k
		s = f
		t = 2
		goto a
	}
	i = bt
	goto K
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dy
	be = dB
	bf = dz
	bg = dA
	goto aN
a1:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bt = 0
	goto j
aO:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bh = dI
	goto aP
aQ:
	aE = be
	aF = bf
	aG = bg
	bq = H
	goto aT
aR:
	dO = *(*int32)(unsafe.Add(a, uint32(bo+48)))
	aD = dO
	goto aS
aU:
	br = dJ
	goto aV
aW:
	bs = br
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn9060(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a1
	}
	goto aZ
a0:
	bt = aE
	goto j
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d3 == 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
		d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
		X = d6
		n = d5
		goto M
	}
	if i != 4 {
		O = j
		v = i
		P = g
		Q = k
		D = f
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d4+76))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	L = j
	ak = i
	al = g
	N = k
	am = f
	goto g
N:
	I = 0
	d8 = m.G1
	if d8 == 2 {
		goto a2
	}
	A = X
	J = n
	bu = I
	bv = I
	bw = I
	bx = I
a3:
	ej = m.G1
	if ej == 2 {
		goto a4
	}
	aI = I
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
	aJ = bu
	bA = bw
	Y = bx
a7:
	bB = bv
	K = bA
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = m.G1
	if er == 0 {
		goto a9
	}
	Z = bB
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	aa = Z
bc:
	ex = m.G1
	if ex == 0 {
		goto bd
	}
	ab = aa
be:
	ez = m.G1
	bC = 0
	if base.B2i32(ez == bC)|base.B2i32(aI == bC) != 0 {
		goto bf
	}
bg:
	bE = ab
bh:
	eC = m.G1
	if eC == 0 {
		goto bi
	}
	bG = bE
bj:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aI == 1) != 0 {
		goto bk
	}
bl:
	eF = m.G1
	if eF == 0 {
		goto bm
	}
	bI = K
bn:
	ac = bI
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
e:
	eS = m.G1
	if eS == 1 {
		o = X
		p = i
		q = g
		r = n
		s = f
		t = 3
		goto a
	}
	goto O
a2:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+20))
	A = ed
	J = ee
	bu = ei
	bv = ef
	bw = eg
	bx = eh
	goto a3
k:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bK
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aJ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	goto e
a4:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aI = ep
	goto a5
a6:
	by = A + 8
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz == J {
		goto e
	}
	aJ = A + 20
	bA = bz
	Y = by
	goto a7
a9:
	es = *(*int32)(unsafe.Add(a, uint32(K+16)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	Z = base.B2i32(et&2147418113 == 1431633921)
	goto ba
bb:
	if Z != 0 {
		bG = Z
		goto bj
	}
	ev = *(*int32)(unsafe.Add(a, uint32(A+16)))
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aa = base.B2i32(ev&(ew^-1) == 0)
	goto bc
bd:
	if aa != 0 {
		bE = aa
		goto bh
	}
	ey = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ab = ey
	goto be
bf:
	bD = 0
	m.StepsLeft = b - 1
	eA = Fn7982(m, ab, bD)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bJ = ab
		bK = bD
		goto k
	}
	goto bg
bi:
	bF = K + 28
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	ac = bF
	goto bo
bk:
	m.StepsLeft = b - 1
	Fn8756(m)
	a = m.M
	b = m.StepsLeft
	bH = 1
	eE = m.G1
	if eE == bH {
		bJ = bG
		bK = bH
		goto k
	}
	goto bl
bm:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	bI = eG
	goto bn
bp:
	eI = base.B2i32(J != ac)
	if J != ac {
		bB = eI
		K = ac
		goto a8
	}
	goto e
P:
	eU = base.B2i32(i != 6)
	if i != 6 {
		O = eU
		v = i
		P = g
		Q = n
		D = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	bM = bL
	goto Q
S:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP + 4
	ad = *(*int32)(unsafe.Add(a, uint32(bP)))
	eW = base.B2i32(ad == 0)
	if ad == 0 {
		aM = eW
		bV = ad
		aN = n
		goto ai
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+76)))
	ae = eY
	C = ad
	goto T
U:
	m.StepsLeft = b - 1
	e0 = Fn6044(m, ae, C)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		o = ae
		p = C
		q = g
		r = n
		s = f
		t = 4
		goto a
	}
	af = e0
	goto V
W:
	bQ = base.B2i32(af == 0)
	if af == 0 {
		bN = bQ
		bO = C
		goto R
	}
	bR = bQ
	goto X
Y:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(e4 == 0)
	goto Z
aa:
	if ag != 0 {
		bS = ag
		bT = C
		aL = n
		goto ag
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+76)))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = e9
	ai = e6
	aj = e8
	goto ab
ac:
	m.StepsLeft = b - 1
	fb = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, ah, aj)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		o = ah
		p = ai
		q = g
		r = aj
		s = f
		t = 5
		goto a
	}
	aK = fb
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	goto af
ah:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bU = ff + 76
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fg
	O = bU
	v = 0
	P = g
	Q = aL
	D = f
	goto b
aj:
	O = aM
	v = 6
	P = g
	Q = aN
	D = f
	goto b
ak:
	m.StepsLeft = b - 1
	fj = m.T0[L].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		o = L
		p = ak
		q = al
		r = N
		s = am
		t = 6
		goto a
	}
	aO = fj
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aO
	fm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = 0
	bX = fm
	goto an
ao:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(fo+12))) = D
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fp = m.G0
	aP = fp - 16
	m.G0 = aP
	if an == 0 {
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
	if fq != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn9834(m, an)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = aP + 16
	aS = base.B2i32(v == 0)
	goto ap
bq:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	if bY == 0 {
		goto br
	}
	R = bY
bs:
	if R == 0 {
		ao = R
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, _consts[7]))
	if fs != 0 {
		ao = R
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(R+328)))
	m.StepsLeft = b - 1
	Fn4507(m, ft, an)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	fu = Fn4417(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, fu, an)
	a = m.M
	b = m.StepsLeft
	goto f
br:
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	aR = 0
	if aQ == aR {
		ao = aR
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bZ == 0 {
		ao = aR
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	R = fr
	goto bs
aq:
	if aS != 0 {
		goto av
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aT = fw
	goto ar
as:
	fy = m.G1
	if fy == 2 {
		goto bt
	}
	aU = aT
bu:
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	b0 = 0
bw:
	fM = m.G1
	if fM == 0 {
		goto bx
	}
	aV = aU
by:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b0 == b2) != 0 {
		goto bz
	}
bA:
	fQ = m.G1
	if fQ == 0 {
		goto bB
	}
bC:
	f1 = m.G1
	if f1 == 1 {
		o = aT
		p = v
		q = P
		r = Q
		s = D
		t = 7
		goto a
	}
	goto at
bt:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aU = fE
	goto bu
bD:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + b3
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = aV
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + b3
	goto bC
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b0 = fL
	goto bw
bx:
	b1 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	*(*int32)(unsafe.Add(a, uint32(b1+16))) = v
	fN = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	aV = fN
	goto by
bz:
	m.StepsLeft = b - 1
	Fn9629(m, aV)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bD
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = c - -64
	b4 = f4
	goto h
t:
	m.G0 = au + 16
	m.StepsLeft = b
	return b5
}
func Fn4526(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, cY, cZ, c0, c1, c2, e, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, q, r, bu, aC, bv, aD, s, Y, aE, aF, S, j int32
	var k, dg, dh, di, dj, dk, dl, dm, l, dn, do, bw, dp, b, Z, dq int32
	var bx, aG, dr, by, T, ds, dt, du, dv, dw, aa, dx, dy, dz, dA, ab int32
	var bz, bA, bB, dB, dC, dD, dE, dF, dG, dH, bC, dI, dJ, aH, bD, bE int32
	var bF, bG, bH, dK, ac, dL, bI, ad, bJ, ae, dM, bK, dN, bL, bM, bN int32
	var bO, bP, dO, aI, aJ, dP, bQ, dQ, dR, dS, dT, dU, dV, dW, dX, af int32
	var dY, dZ, d0, d1, d2, d3, aK, bR, aL, aM, bS, d4, U, d5, d6, V int32
	var d7, d8, bT, d9, ea, eb, ec, bU, ed, bV, ag, bW, ee, ah, W, c int32
	var h, i, ef, bX, eg, eh, ei, bY, bZ, b0, ai, aj, aN, ej, aO, ek int32
	var el, em, en, eo, t, ep, eq, er, es, et, eu, aP, aQ, aR, ak, b1 int32
	var b2, ev, ew, ex, ey, ez, eA, eB, b3, eC, eD, aS, b4, aT, aU, eE int32
	var b5, eF, eG, b6, eH, eI, eJ, eK, eL, eM, eN, u, eO, eP, eQ, b7 int32
	var eR, b8, eS, b9, aV, ca, al, aW, v, w, eT, cb, cc, n, cd, eU int32
	var ce, o, am, eV, eW, eX, cf, an, ao, eY, aX, eZ, e0, e1, e2, e3 int32
	var x, e4, e5, e6, e7, e8, e9, aY, aZ, a0, ap, cg, ch, fa, fb, fc int32
	var fd, fe, ff, fg, ci, fh, fi, a1, cj, a2, a3, fj, ck, fk, fl, cl int32
	var fm, fn, fo, fp, fq, fr, fs, y, ft, fu, fv, cm, fw, cn, a4, a5 int32
	var fx, co, p, aq, fy, fz, fA, cp, ar, as, fB, a6, fC, fD, fE, fF int32
	var fG, z, fH, fI, fJ, fK, fL, fM, a7, a8, a9, at, cq, cr, fN, fO int32
	var fP, fQ, fR, fS, fT, cs, fU, fV, ba, ct, bb, bc, fW, cu, fX, fY int32
	var cv, fZ, f0, f1, f2, f3, f4, f5, A, f6, f7, f8, cw, f9, cx, bd int32
	var au, ga, av, cy, cz, cA, cB, cC, cD, gb, cE, cF, be, bf, cG, gc int32
	var cH, cI, cJ, bg, bh, aw, bi, cK, cL, gd, ge, cM, bj, ax, gf, gg int32
	var cN, ay, bk, gh, bl, gi, gj, gk, gl, gm, B, gn, gp, gq, gr, gs int32
	var gt, bm, bn, bo, az, cO, cP, gu, gv, gw, gx, gy, gz, gA, cQ, gB int32
	var gC, bp, cR, bq, br, gD, cS, gE, gF, cT, gG, gH, gI, gJ, gK, gL int32
	var gM, C, gN, gO, gP, cU, gQ, cV, gR, gS, cW, aA, gT, bs, gU, gV int32
	var gW, aB, gX, gY, bt, gZ, cX, g0, D, E, F, G, H, I, J, K int32
	var L, N, O, g1, g2, g3, g4, g5, g6, f, g7, g8, g9 int32
	var X, P, Q, R int64
	g = 0
	cY = m.G1
	if cY == 2 {
		goto n
	}
	q = l0
	r = l1
	bu = g
	aC = g
	bv = g
	aD = g
	s = g
	Y = g
	aE = g
	aF = g
	S = g
	j = g
	k = g
o:
	dg = m.G1
	if dg == 2 {
		goto p
	}
	l = g
q:
	dn = m.G1
	if dn == 0 {
		goto r
	}
	b = bu
	Z = bv
s:
	dq = m.G1
	if Z != 0 {
		goto t
	}
	bx = 1
u:
	aG = 0
	dr = m.G1
	if base.B2i32(dr == aG)|base.B2i32(l == aG) != 0 {
		goto v
	}
	by = aG
w:
	if by != 0 {
		goto x
	}
y:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	ah = aC
	W = Z
	c = aD
	h = aE
	i = aF
A:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	ai = ah
	aj = W
	aN = Y
E:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	b8 = aj
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	al = ai
	aW = b8
	v = aN
	w = S
I:
	eT = m.G1
	if al != 0 {
		goto J
	}
	cb = 1
K:
	if cb != 0 {
		goto L
	}
	cB = al
	cC = aW
	cD = s
M:
	gb = m.G1
	if gb == 0 {
		goto N
	}
	be = cC
	bf = cD
	cG = v
O:
	gc = m.G1
	if gc == 0 {
		goto P
	}
	cI = cB
	cJ = be
	bg = k
Q:
	bh = cI
	aw = cJ
	bi = cG
	cK = w
	cL = j
R:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gd = m.G1
	if gd == 0 {
		goto S
	}
	bj = cK
	ax = cL
T:
	gf = m.G1
	if gf == 0 {
		goto U
	}
	ay = bi
	bk = bj
V:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
	cV = ay
X:
	gR = m.G1
	if gR == 0 {
		goto Y
	}
	cW = cV
Z:
	aA = cW
aa:
	gT = m.G1
	if gT == 0 {
		goto ab
	}
c:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
ad:
	m.StepsLeft = d
	return
n:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 52
	c2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	da = *(*int32)(unsafe.Add(a, uint32(e)+32))
	db = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+44))
	de = *(*int32)(unsafe.Add(a, uint32(e)+48))
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = c3
	r = df
	bu = c4
	aC = c6
	bv = c5
	aD = c7
	s = c8
	Y = c9
	aE = da
	aF = db
	S = dc
	j = dd
	k = de
	goto o
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = O
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = N
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 52
	m.StepsLeft = d
	return
p:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	l = dm
	goto q
r:
	do = m.G0
	bw = do + -64
	m.G0 = bw
	dp = *(*int32)(unsafe.Add(a, _consts[6]))
	b = bw
	Z = dp
	goto s
t:
	bx = dq
	goto u
v:
	by = bx
	goto w
x:
	T = 0
	ds = m.G1
	if ds == 2 {
		goto ae
	}
	ab = b
	bz = T
	bA = T
	bB = T
af:
	dB = m.G1
	if dB == 2 {
		goto ag
	}
	bC = T
ah:
	dI = m.G1
	if dI == 0 {
		goto ai
	}
	bI = T
	ad = bz
	bJ = bA
	ae = bB
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	aJ = bJ
al:
	dP = m.G1
	bQ = 0
	if base.B2i32(dP == bQ)|base.B2i32(bC == bQ) != 0 {
		goto am
	}
d:
	dR = m.G1
	if dR == 0 {
		goto an
	}
e:
	d1 = m.G1
	if d1 == 1 {
		D = aC
		E = Z
		F = aD
		G = s
		H = Y
		I = aE
		J = aF
		K = S
		L = j
		N = k
		O = 0
		goto a
	}
	goto y
ae:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = dx
	bz = dA
	bA = dy
	bB = dz
	goto af
ao:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	goto e
ag:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bC = dH
	goto ah
ai:
	dJ = m.G0
	aH = dJ - 16
	m.G0 = aH
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bE != 0 {
		ac = bE
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		ac = bG
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ac = dK
f:
	dL = *(*int32)(unsafe.Add(a, uint32(bD+44)))
	bI = base.B2i32(ac != dL)
	ad = aH
	bJ = ac
	ae = bD
	goto aj
ak:
	if bI == 0 {
		goto ap
	}
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	if bM != 0 {
		aI = bM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bN
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	if bP == bO {
		aI = bO
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aI = dO
g:
	aJ = aI
	goto al
ap:
	bK = ae + 48
	dN = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dN + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	*(*int32)(unsafe.Add(a, uint32(ab))) = bL
	goto d
am:
	m.StepsLeft = d - 1
	Fn9054(m, aJ, ae, ab)
	a = m.M
	d = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto ao
	}
	goto d
an:
	m.G0 = ad + 16
	goto e
z:
	d3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d3 == 0 {
	}
	aK = b + 8
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	if bR == 0 {
		goto aq
	}
	U = bR
ar:
	if U == 0 {
		V = U
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if d5 != 0 {
		V = U
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U+328)))
	ag = d6
as:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	bW = ag + 16
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	ah = ee
	W = bW
	c = b + 24
	h = ag
	i = aK
	goto A
b:
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d7 == 1 {
		goto at
	}
au:
	if V == 0 {
		goto av
	}
	bU = V + 328
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ed
ax:
	ag = bV
	goto as
aq:
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = 0
	if aL == aM {
		V = aM
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bS == 0 {
		V = aM
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	U = d4
	goto ar
at:
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = d8 + 616
	d9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if d9 != 0 {
		bU = bT
		goto aw
	}
	goto au
av:
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+328)))
	bV = ec
	goto ax
B:
	m.StepsLeft = d - 1
	Fn4466(m, h)
	a = m.M
	d = m.StepsLeft
	bX = 1
	eg = m.G1
	if eg == bX {
		D = ah
		E = W
		F = c
		G = s
		H = Y
		I = h
		J = i
		K = S
		L = j
		N = k
		O = bX
		goto a
	}
	goto C
D:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bY = 32
	bZ = ei | bY
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bZ)
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(ah&bY == 0))
	b0 = b + 4
	ai = b0
	aj = b0
	aN = bZ
	goto E
F:
	aO = 0
	ek = m.G1
	if ek == 2 {
		goto ay
	}
	aP = 2507
	aQ = aj
	aR = 2508
	ak = ai
	b1 = aO
	b2 = aO
az:
	ev = m.G1
	if ev == 2 {
		goto aA
	}
	b3 = aO
aB:
	eC = m.G1
	if eC == 0 {
		goto aC
	}
	aT = b1
	aU = b2
aD:
	eE = m.G1
	b5 = 0
	if base.B2i32(eE == b5)|base.B2i32(b3 == b5) != 0 {
		goto aE
	}
	b6 = ak
aF:
	eH = m.G1
	if eH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eR = m.G1
	if eR == 1 {
		D = ai
		E = aj
		F = c
		G = s
		H = aN
		I = h
		J = i
		K = S
		L = j
		N = k
		O = 2
		goto a
	}
	b8 = b7
	goto G
ay:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	er = *(*int32)(unsafe.Add(a, uint32(t)+8))
	es = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aP = ep
	aQ = eq
	aR = er
	ak = es
	b1 = eu
	b2 = et
	goto az
aH:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aT
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	b7 = 0
	goto h
aA:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b3 = eB
	goto aB
aC:
	eD = m.G0
	aS = eD - 16
	m.G0 = aS
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = b4
	aT = b4
	aU = aS
	goto aD
aE:
	m.StepsLeft = d - 1
	eF = Fn4118(m, aT, aP, aQ, aR, ak)
	a = m.M
	d = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aH
	}
	b6 = eF
	goto aF
aG:
	m.G0 = aU + 16
	b7 = b6
	goto h
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = b9 + 8
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	al = base.B2i32(ca == aV)
	aW = ca
	v = aV
	w = b9
	goto I
J:
	cb = eT
	goto K
L:
	cc = al
	n = aW
	cd = s
aI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eU = m.G1
	if eU == 0 {
		goto aJ
	}
	o = cc
	am = cd
aK:
	eV = m.G1
	if eV == 0 {
		goto aL
	}
	an = o
	ao = am
aM:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(l == 3) != 0 {
		goto aN
	}
	cn = an
aO:
	a4 = cn
	a5 = ao
i:
	fx = m.G1
	if fx == 0 {
		goto aP
	}
	p = a4
	aq = a5
aQ:
	fy = m.G1
	if fy == 0 {
		goto aR
	}
	ar = p
	as = aq
aS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(l == 4) != 0 {
		goto aT
	}
	cx = ar
aU:
	bd = cx
	au = as
j:
	ga = m.G1
	if ga == 0 {
		goto aV
	}
	cz = bd
	cA = n
aW:
	cB = cz
	cC = cA
	cD = au
	goto M
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(n+60)))
	o = ce
	am = base.B2i32(ce == 0)
	goto aK
aL:
	if am != 0 {
		a4 = o
		a5 = am
		goto i
	}
	eW = base.B2i32(o == h)
	if o == h {
		a4 = o
		a5 = eW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = P
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(eX)
	cf = b + 4
	an = cf
	ao = cf
	goto aM
aN:
	aX = 0
	eZ = m.G1
	if eZ == 2 {
		goto aX
	}
	aY = 2507
	aZ = an
	a0 = 2508
	ap = ao
	cg = aX
	ch = aX
aY:
	fa = m.G1
	if fa == 2 {
		goto aZ
	}
	ci = aX
a0:
	fh = m.G1
	if fh == 0 {
		goto a1
	}
	a2 = cg
	a3 = ch
a2:
	fj = m.G1
	ck = 0
	if base.B2i32(fj == ck)|base.B2i32(ci == ck) != 0 {
		goto a3
	}
	cl = ap
a4:
	fm = m.G1
	if fm == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fw = m.G1
	if fw == 1 {
		D = an
		E = n
		F = c
		G = ao
		H = v
		I = h
		J = i
		K = w
		L = j
		N = k
		O = 3
		goto a
	}
	cn = cm
	goto aO
aX:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aY = e4
	aZ = e5
	a0 = e6
	ap = e7
	cg = e9
	ch = e8
	goto aY
a6:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = a2
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 24
	cm = 0
	goto k
aZ:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ci = fg
	goto a0
a1:
	fi = m.G0
	a1 = fi - 16
	m.G0 = a1
	cj = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cj
	a2 = cj
	a3 = a1
	goto a2
a3:
	m.StepsLeft = d - 1
	fk = Fn4118(m, a2, aY, aZ, a0, ap)
	a = m.M
	d = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto a6
	}
	cl = fk
	goto a4
a5:
	m.G0 = a3 + 16
	cm = cl
	goto k
aP:
	co = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	p = co
	aq = base.B2i32(co == 0)
	goto aQ
aR:
	if aq != 0 {
		bd = p
		au = aq
		goto j
	}
	fz = base.B2i32(p == h)
	if p == h {
		bd = p
		au = fz
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(fA)
	cp = b + 4
	ar = cp
	as = cp
	goto aS
aT:
	a6 = 0
	fC = m.G1
	if fC == 2 {
		goto a7
	}
	a7 = 2507
	a8 = ar
	a9 = 2508
	at = as
	cq = a6
	cr = a6
a8:
	fN = m.G1
	if fN == 2 {
		goto a9
	}
	cs = a6
ba:
	fU = m.G1
	if fU == 0 {
		goto bb
	}
	bb = cq
	bc = cr
bc:
	fW = m.G1
	cu = 0
	if base.B2i32(fW == cu)|base.B2i32(cs == cu) != 0 {
		goto bd
	}
	cv = at
be:
	fZ = m.G1
	if fZ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f9 = m.G1
	if f9 == 1 {
		D = ar
		E = n
		F = c
		G = as
		H = v
		I = h
		J = i
		K = w
		L = j
		N = k
		O = 4
		goto a
	}
	cx = cw
	goto aU
a7:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 24
	fG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	fI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	a7 = fH
	a8 = fI
	a9 = fJ
	at = fK
	cq = fM
	cr = fL
	goto a8
bg:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bb
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 24
	cw = 0
	goto l
a9:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cs = fT
	goto ba
bb:
	fV = m.G0
	ba = fV - 16
	m.G0 = ba
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ct
	bb = ct
	bc = ba
	goto bc
bd:
	m.StepsLeft = d - 1
	fX = Fn4118(m, bb, a7, a8, a9, at)
	a = m.M
	d = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bg
	}
	cv = fX
	goto be
bf:
	m.G0 = bc + 16
	cw = cv
	goto l
aV:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = base.B2i32(v != av)
	if v != av {
		cc = cy
		n = av
		cd = au
		goto aI
	}
	cz = cy
	cA = av
	goto aW
N:
	cE = w + 584
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	be = base.B2i32(cF == 0)
	bf = cE
	cG = cF
	goto O
P:
	if be != 0 {
		goto c
	}
	cH = 0
	cI = cH
	cJ = cH
	bg = w + 580
	goto Q
S:
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	cM = *(*int32)(unsafe.Add(a, uint32(ge+aw)))
	bj = cM
	ax = base.B2i32(cM == h)
	goto T
U:
	if ax != 0 {
		aA = bi
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(gg)
	cN = b + 4
	ay = cN
	bk = cN
	goto V
W:
	bl = 0
	gi = m.G1
	if gi == 2 {
		goto bh
	}
	bm = 2507
	bn = ay
	bo = 2508
	az = bk
	cO = bl
	cP = bl
bi:
	gu = m.G1
	if gu == 2 {
		goto bj
	}
	cQ = bl
bk:
	gB = m.G1
	if gB == 0 {
		goto bl
	}
	bq = cO
	br = cP
bm:
	gD = m.G1
	cS = 0
	if base.B2i32(gD == cS)|base.B2i32(cQ == cS) != 0 {
		goto bn
	}
	cT = az
bo:
	gG = m.G1
	if gG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gQ = m.G1
	if gQ == 1 {
		D = bh
		E = aw
		F = c
		G = bf
		H = ay
		I = h
		J = i
		K = bk
		L = ax
		N = bg
		O = 5
		goto a
	}
	cV = cU
	goto X
bh:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 24
	gm = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	gp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bm = gn
	bn = gp
	bo = gq
	az = gr
	cO = gt
	cP = gs
	goto bi
bq:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bq
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 24
	cU = 0
	goto m
bj:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	cQ = gA
	goto bk
bl:
	gC = m.G0
	bp = gC - 16
	m.G0 = bp
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cR
	bq = cR
	br = bp
	goto bm
bn:
	m.StepsLeft = d - 1
	gE = Fn4118(m, bq, bm, bn, bo, az)
	a = m.M
	d = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bq
	}
	cT = gE
	goto bo
bp:
	m.G0 = br + 16
	cU = cT
	goto m
Y:
	gS = *(*int32)(unsafe.Add(a, uint32(bf)))
	cW = gS
	goto Z
ab:
	bs = bh + 1
	gU = base.B2i32(uint32(bs) < uint32(aA))
	if uint32(bs) < uint32(aA) {
		bh = bs
		aw = aw + 12
		bi = aA
		cK = gU
		cL = ax
		goto R
	}
	goto c
ac:
	gW = *(*int32)(unsafe.Add(a, _consts[6]))
	if gW == 0 {
		goto br
	}
bs:
	m.G0 = b - -64
	goto ad
br:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	gX = *(*int32)(unsafe.Add(a, uint32(aB+184)))
	gY = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	if gX == gY {
	}
	bt = aB + 48
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	cX = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	g0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if g0 == 0 {
		goto bt
	}
bu:
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(aB+44))) = 0
	goto bu
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var P, dx, dy, dz, dA, dB, w, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var Q, K, g, b8, at, b9, L, N, Y, dL, dM, dN, dO, dP, dQ, dR int32
	var v, dS, dT, ca, a4, h, dU, dV, dW, a5, cb, dX, cc, cd, dY, ce int32
	var b, au, dZ, cf, a6, d0, d1, d2, d3, d4, Z, d5, d6, d7, d8, d9 int32
	var ea, R, av, a7, aw, cg, ch, eb, ec, ed, ee, ef, eg, eh, ci, ei int32
	var ej, cj, ax, j, ek, ck, cl, el, cm, a8, a9, ba, em, cn, en, eo int32
	var bb, ep, eq, er, bc, es, et, eu, ev, ew, ex, ey, aa, ez, eA, eB int32
	var co, eC, i, eD, ay, eE, az, aA, aB, eF, bd, eG, eH, eI, eJ, eK int32
	var ab, eL, eM, eN, eO, eP, eQ, S, aC, be, aD, cp, cq, eR, eS, eT int32
	var eU, eV, eW, eX, cr, eY, eZ, cs, aE, k, e0, ct, cu, e1, cv, bf int32
	var bg, bh, e2, cw, e3, e4, bi, e5, e6, e7, bj, e8, e9, fa, fb, fc int32
	var fd, fe, ac, ff, fg, fh, cx, cy, fi, bk, fj, aF, ao, ad, fk, fl int32
	var aG, fm, fn, fo, ap, fp, aH, fq, bl, aq, fr, bm, cz, fs, ft, bn int32
	var cA, fu, fv, bo, cB, fw, fx, cC, aI, bp, bq, cD, fy, fz, ae, aJ int32
	var aK, fA, br, fB, fC, fD, fE, fF, af, fG, fH, fI, fJ, fK, fL, T int32
	var aL, bs, aM, cE, cF, fM, fN, fO, fP, fQ, fR, fS, cG, fT, fU, cH int32
	var aN, l, fV, cI, cJ, fW, cK, bt, bu, bv, fX, cL, fY, fZ, bw, f0 int32
	var f1, f2, bx, f3, f4, f5, f6, f7, f8, f9, ag, ga, gb, gc, cM, gd int32
	var by, ge, x, r, d, cN, cO, gf, bz, cP, bA, cQ, gg, aO, gh, aP int32
	var gi, gj, cR, gk, gl, gm, gn, cS, gp, cT, gq, bB, gr, ah, aQ, U int32
	var gs, gt, aR, gu, cU, bC, s, ai, V, gv, cV, gw, gx, ar, gy, y int32
	var O, z, gz, gA, gB, cW, cX, gC, bD, cY, gD, cZ, c0, gE, c1, c int32
	var aS, bE, bF, gF, bG, gG, gH, gI, gJ, gK, aj, gL, gM, gN, gO, gP int32
	var gQ, W, aT, bH, aU, c2, c3, gR, gS, gT, gU, gV, gW, gX, c4, gY int32
	var gZ, c5, aV, n, g0, c6, c7, g1, c8, bI, bJ, bK, g2, c9, g3, g4 int32
	var bL, g5, g6, g7, bM, g8, g9, ha, hb, hc, hd, he, ak, hf, hg, hh int32
	var da, hi, as, hj, hk, db, t, e, p, q, hl, hm, hn, aW, ho, bN int32
	var bO, aX, hp, bP, hq, hr, hs, ht, hu, bQ, hv, hw, hx, aY, dc, dd int32
	var hy, hz, hA, hB, hC, hD, hE, de, hF, hG, bR, bS, bT, hH, df, hI int32
	var hJ, dg, hK, hL, hM, hN, hO, hP, hQ, bU, hR, hS, hT, dh, hU, al int32
	var hV, bV, bW, hW, bX, bY, hX, hY, di, aZ, bZ, b0, dj, dk, dl, hZ int32
	var b1, h0, h1, h2, h3, h4, am, h5, h6, h7, h8, h9, ia, X, a0, b2 int32
	var a1, dm, dn, ib, ic, id, ie, ig, ih, ii, do, ij, ik, dp, a2, o int32
	var il, dq, dr, im, ds, b3, b4, b5, in, dt, io, ip, b6, iq, ir, is int32
	var b7, it, iu, iv, iw, ix, iy, iz, an, iA, iB, iC, du, iD, dv, iE int32
	var dw, u, iF, A, B, C, D, E, F, G, H, I, iG, iH, iI, iJ int32
	var iK, iL, J, iM, iN, iO int32
	var a3, iP, iQ, iR int64
	P = 0
	dx = m.G1
	if dx == 2 {
		goto x
	}
	Q = l0
	K = l1
	g = l2
	b8 = P
	at = P
	b9 = P
	L = P
	N = P
	Y = P
y:
	dL = m.G1
	if dL == 2 {
		goto z
	}
	v = P
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	a4 = b8
	h = b9
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	au = a4
E:
	dZ = m.G1
	cf = 0
	if base.B2i32(dZ == cf)|base.B2i32(v == cf) != 0 {
		goto F
	}
	i = at
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	ay = au
I:
	eE = m.G1
	if eE == 0 {
		goto J
	}
	az = Q
	aA = K
	aB = g
K:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(v == 1) != 0 {
		goto L
	}
	bk = az
M:
	fj = m.G1
	if fj == 0 {
		goto N
	}
	aF = bk
	ao = aA
	ad = aB
O:
	fk = m.G1
	if fk == 0 {
		goto P
	}
	aG = ay
Q:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(v == 2) != 0 {
		goto R
	}
	ap = ad
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
	aJ = aF
	aK = ap
U:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(v == 3) != 0 {
		goto V
	}
	by = aJ
W:
	ge = m.G1
	if ge == 0 {
		goto X
	}
	x = by
	r = ao
	d = aK
	cN = aG
	cO = i
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	ah = cN
	aQ = cO
	U = Y
aa:
	gs = m.G1
	if gs == 0 {
		goto ab
	}
	bC = ah
	s = aQ
	ai = L
	V = N
ac:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(v == 4) != 0 {
		goto ad
	}
	ar = bC
ae:
	gy = m.G1
	if gy == 0 {
		goto af
	}
	aS = ar
	bE = ai
	bF = V
ag:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(v == 5) != 0 {
		goto ah
	}
	as = s
ai:
	hj = m.G1
	if hj == 0 {
		goto aj
	}
	db = aS
ak:
	t = db
	e = as
	p = bE
	q = bF
d:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(v == 6) != 0 {
		goto al
	}
	aW = t
am:
	ho = m.G1
	if ho == 0 {
		goto an
	}
	aX = d
ao:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(v == 7) != 0 {
		goto ap
	}
	al = aX
aq:
	hV = m.G1
	if hV == 0 {
		goto ar
	}
	aZ = x
	bZ = r
	b0 = al
	dj = aW
	dk = p
	dl = U
as:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(v == 8) != 0 {
		goto at
	}
	dv = aZ
au:
	iE = m.G1
	if iE != 0 {
		goto av
	}
	dw = dv + e
aw:
	u = dw
c:
	iF = m.G1
	if iF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 36
	dB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Q = dC
	K = dK
	g = dD
	b8 = dE
	at = dF
	b9 = dG
	L = dH
	N = dI
	Y = dJ
	goto y
e:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = I
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(J))) = A
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = H
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 36
	m.StepsLeft = f
	return 0
z:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	v = dR
	goto A
B:
	dT = m.G0
	ca = dT - 80
	m.G0 = ca
	a4 = base.B2i32(g == 0)
	h = ca
	goto C
D:
	if a4 == 0 {
		goto ay
	}
az:
	if g == 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = dW & 31
aA:
	switch cb {
	case 0:
		ce = 16928396
		goto h
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8:
		goto aI
	case 9:
		goto aJ
	case 10:
		goto aK
	case 11:
		goto aL
	case 12:
		goto aM
	case 13:
		goto aN
	case 14:
		goto aO
	case 15:
		goto aP
	default:
	case 17:
		goto aQ
	case 18:
		goto aR
	case 19:
		goto aS
	case 20:
		goto aT
	case 21:
		goto aU
	case 22:
		goto aV
	case 26:
		goto aW
	case 28:
		goto aX
	case 29:
		goto aY
	case 30:
		goto aZ
	}
	b = 16836811
a:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
	au = h + 32
	goto E
ay:
	dV = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		x = Q
		r = K
		d = g
		cN = dV
		cO = at
		goto Y
	}
	goto az
h:
	b = ce
	goto a
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[43])))
	ce = dY
	goto h
g:
	a5 = base.I32_rotl(g, int32(31))
	if base.B2i32(uint32(a5) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a5)%32))&1) != 0 {
		goto a0
	}
	cb = g&1 | 20
	goto aA
aM:
	if g == 0 {
		goto a1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cc = *(*int32)(unsafe.Add(a, uint32(dX&-2)))
	if cc != 0 {
		goto a2
	}
	cd = 16936236
a3:
	b = cd
	goto a
aY:
	b = 16929242
	goto a
aZ:
	b = 16934859
	goto a
aX:
	b = 16917376
	goto a
aW:
	b = 16921745
	goto a
aV:
	b = 16927110
	goto a
aU:
	b = 16923937
	goto a
aT:
	b = 16924130
	goto a
aS:
	b = 16928000
	goto a
aR:
	b = 16927631
	goto a
aQ:
	b = 16924494
	goto a
aP:
	b = 16925202
	goto a
aO:
	b = 16913688
	goto a
aN:
	b = 16925962
	goto a
aL:
	b = 16928950
	goto a
aK:
	b = 16923946
	goto a
aJ:
	b = 16916356
	goto a
aI:
	b = 16925930
	goto a
aH:
	b = 16913402
	goto a
aG:
	b = 16921428
	goto a
aF:
	b = 16926342
	goto a
aE:
	b = 16916496
	goto a
aD:
	b = 16928873
	goto a
aC:
	b = 16917320
	goto a
aB:
	b = 16916480
	goto a
a1:
	b = 16936236
	goto a
a2:
	cd = cc
	goto a3
F:
	a6 = 0
	d0 = m.G1
	if d0 == 2 {
		goto a4
	}
	R = Q
	av = K
	a7 = 16819443
	aw = au
	cg = a6
	ch = a6
a5:
	eb = m.G1
	if eb == 2 {
		goto a6
	}
	ci = a6
a7:
	ei = m.G1
	if ei == 0 {
		goto a8
	}
	ax = cg
	j = ch
a9:
	ek = m.G1
	if ek == 0 {
		goto ba
	}
	a9 = av
	ba = ax
bb:
	em = m.G1
	cn = 0
	if base.B2i32(em == cn)|base.B2i32(ci == cn) != 0 {
		goto bc
	}
	bb = ba
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
bf:
	bc = bb
i:
	es = m.G1
	if es == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		A = Q
		B = K
		C = g
		D = au
		E = at
		F = L
		G = N
		H = Y
		I = 0
		goto e
	}
	i = co
	goto G
a4:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 24
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	R = d5
	av = d6
	a7 = d7
	aw = d8
	cg = ea
	ch = d9
	goto a5
bh:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = R
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ba
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	co = 0
	goto j
a6:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ci = eh
	goto a7
a8:
	ej = m.G0
	cj = ej - 32
	m.G0 = cj
	ax = base.B2i32(R == 0)
	j = cj
	goto a9
ba:
	if ax == 0 {
		goto bi
	}
	cl = ax
bj:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	el = 520
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 4132
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cm
	if R != 0 {
		goto bk
	}
	a8 = cm
bl:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a8
	a9 = j + 4
	ba = cl
	goto bb
bi:
	ck = -1
	if av <= 0 {
		bc = ck
		goto i
	}
	cl = ck
	goto bj
bk:
	a8 = av - 1
	goto bl
bc:
	m.StepsLeft = f - 1
	en = Fn7412(m, a9, a7, aw)
	a = m.M
	f = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bh
	}
	bb = en
	goto bd
be:
	if R == 0 {
		bc = bb
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(er)
	goto bf
bg:
	m.G0 = j + 32
	co = bc
	goto j
H:
	if uint32(K) <= uint32(i) {
		u = i
		goto c
	}
	ay = base.B2i32(g&1 == 0)
	goto I
J:
	if ay != 0 {
		aF = Q
		ao = K
		ad = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g >> 1
	az = h + 16
	aA = K - i
	aB = Q + i
	goto K
L:
	bd = 0
	eG = m.G1
	if eG == 2 {
		goto bm
	}
	S = aB
	aC = aA
	be = 16894049
	aD = az
	cp = bd
	cq = bd
bn:
	eR = m.G1
	if eR == 2 {
		goto bo
	}
	cr = bd
bp:
	eY = m.G1
	if eY == 0 {
		goto bq
	}
	aE = cp
	k = cq
br:
	e0 = m.G1
	if e0 == 0 {
		goto bs
	}
	bg = aC
	bh = aE
bt:
	e2 = m.G1
	cw = 0
	if base.B2i32(e2 == cw)|base.B2i32(cr == cw) != 0 {
		goto bu
	}
	bi = bh
bv:
	e5 = m.G1
	if e5 == 0 {
		goto bw
	}
bx:
	bj = bi
k:
	e8 = m.G1
	if e8 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cy = 1
	fi = m.G1
	if fi == cy {
		A = az
		B = aA
		C = aB
		D = ay
		E = i
		F = L
		G = N
		H = Y
		I = cy
		goto e
	}
	bk = cx
	goto M
bm:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	eM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	S = eL
	aC = eM
	be = eN
	aD = eO
	cp = eQ
	cq = eP
	goto bn
bz:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bh
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	cx = 0
	goto l
bo:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cr = eX
	goto bp
bq:
	eZ = m.G0
	cs = eZ - 32
	m.G0 = cs
	aE = base.B2i32(S == 0)
	k = cs
	goto br
bs:
	if aE == 0 {
		goto bA
	}
	cu = aE
bB:
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	e1 = 520
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 4132
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cv
	if S != 0 {
		goto bC
	}
	bf = cv
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bf
	bg = k + 4
	bh = cu
	goto bt
bA:
	ct = -1
	if aC <= 0 {
		bj = ct
		goto k
	}
	cu = ct
	goto bB
bC:
	bf = aC - 1
	goto bD
bu:
	m.StepsLeft = f - 1
	e3 = Fn7412(m, bg, be, aD)
	a = m.M
	f = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bz
	}
	bi = e3
	goto bv
bw:
	if S == 0 {
		bj = bi
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e7)
	goto bx
by:
	m.G0 = k + 32
	cx = bj
	goto l
N:
	u = bk + i
	goto c
P:
	fl = base.B2i32(ad&254 != 14)
	if ad&254 != 14 {
		u = i
		goto c
	}
	aG = fl
	goto Q
R:
	m.StepsLeft = f - 1
	fn = Fn7901(m, ad)
	a = m.M
	f = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		A = aF
		B = ao
		C = ad
		D = aG
		E = i
		F = L
		G = N
		H = Y
		I = 2
		goto e
	}
	ap = fn
	goto S
T:
	aH = 0
	fq = m.G0
	bl = fq - 16
	if 174 < uint32(ap) {
		goto bE
	}
	aq = ap
bF:
	if aq == 0 {
		ae = aH
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(fr) <= uint32(aq) {
		ae = aH
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	cz = bm + 20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if fs&1 == 0 {
		goto bG
	}
	bn = cz
bH:
	cA = int32(uint32(aq) >> 9)
	fu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(fu) <= uint32(cA) {
		aI = aH
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(fv+cA<<2)))
	if bo == 0 {
		aI = aH
		goto m
	}
	cB = bo + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bo+16))))
	if fw&1 != 0 {
		goto bI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = fx
bJ:
	aI = cC + aq&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bl + 12
	bp = 0
	if aI == bp {
		ae = bp
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bq == 0 {
		ae = bp
		goto f
	}
	cD = bq + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+1)))
	if fy&32 == 0 {
		ae = cD
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cD)))
	ae = fz
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	aJ = ao - i
	aK = aF + i
	goto U
bE:
	aq = int32(uint32(ap) >> 4)
	goto bF
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	bn = ft
	goto bH
bI:
	cC = cB
	goto bJ
V:
	br = 0
	fB = m.G1
	if fB == 2 {
		goto bK
	}
	T = aK
	aL = aJ
	bs = 16819397
	aM = h
	cE = br
	cF = br
bL:
	fM = m.G1
	if fM == 2 {
		goto bM
	}
	cG = br
bN:
	fT = m.G1
	if fT == 0 {
		goto bO
	}
	aN = cE
	l = cF
bP:
	fV = m.G1
	if fV == 0 {
		goto bQ
	}
	bu = aL
	bv = aN
bR:
	fX = m.G1
	cL = 0
	if base.B2i32(fX == cL)|base.B2i32(cG == cL) != 0 {
		goto bS
	}
	bw = bv
bT:
	f0 = m.G1
	if f0 == 0 {
		goto bU
	}
bV:
	bx = bw
n:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		A = aJ
		B = ao
		C = aK
		D = aG
		E = i
		F = L
		G = N
		H = Y
		I = 3
		goto e
	}
	by = cM
	goto W
bK:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 24
	fF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	fH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(af)+20))
	T = fG
	aL = fH
	bs = fI
	aM = fJ
	cE = fL
	cF = fK
	goto bL
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = T
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 24
	cM = 0
	goto o
bM:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cG = fS
	goto bN
bO:
	fU = m.G0
	cH = fU - 32
	m.G0 = cH
	aN = base.B2i32(T == 0)
	l = cH
	goto bP
bQ:
	if aN == 0 {
		goto bY
	}
	cJ = aN
bZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	fW = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4132
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cK
	if T != 0 {
		goto b0
	}
	bt = cK
b1:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bt
	bu = l + 4
	bv = cJ
	goto bR
bY:
	cI = -1
	if aL <= 0 {
		bx = cI
		goto n
	}
	cJ = cI
	goto bZ
b0:
	bt = aL - 1
	goto b1
bS:
	m.StepsLeft = f - 1
	fY = Fn7412(m, bu, bs, aM)
	a = m.M
	f = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bX
	}
	bw = fY
	goto bT
bU:
	if T == 0 {
		bx = bw
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(f2)
	goto bV
bW:
	m.G0 = l + 32
	cM = bx
	goto o
X:
	u = by + i
	goto c
Z:
	bz = 0
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	if cP == bz {
		goto b2
	}
	aO = cP
b3:
	if aO != 0 {
		goto b4
	}
b5:
	aP = aO
p:
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if gi == 1 {
		goto b6
	}
b7:
	if aP == 0 {
		goto b8
	}
	cS = aP + 328
b9:
	gp = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gp
ca:
	bB = cT
cb:
	gr = *(*int32)(unsafe.Add(a, uint32(bB+536)))
	ah = bB
	aQ = 0
	U = base.B2i32(uint32(d) < uint32(gr))
	goto aa
cc:
	gq = *(*int32)(unsafe.Add(a, uint32(aO+328)))
	bB = gq
	goto cb
b2:
	bA = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = bA
	if bA == 0 {
		aP = bz
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if cQ == 0 {
		aP = bz
		goto p
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	aO = gg
	goto b3
b4:
	gh = *(*int32)(unsafe.Add(a, _consts[7]))
	if gh == 0 {
		goto cc
	}
	goto b5
b6:
	gj = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = gj + 616
	gk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if gk != 0 {
		cS = cR
		goto b9
	}
	goto b7
b8:
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+32)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+328)))
	cT = gn
	goto ca
ab:
	if U != 0 {
		t = ah
		e = aQ
		p = L
		q = N
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ah+540)))
	if uint32(gt) < uint32(d) {
		t = ah
		e = aQ
		p = L
		q = N
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah+524)))
	if aR != 0 {
		goto cd
	}
	cU = 0
ce:
	bC = aR
	s = 0
	ai = cU
	V = aR + 8
	goto ac
cd:
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	cU = gu
	goto ce
ad:
	cV = 4
	m.StepsLeft = f - 1
	gw = Fn9806(m, d, V, ai, cV, 2505)
	a = m.M
	f = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		A = x
		B = r
		C = d
		D = bC
		E = s
		F = ai
		G = V
		H = U
		I = cV
		goto e
	}
	ar = gw
	goto ae
af:
	if ar == 0 {
		t = ar
		e = s
		p = ai
		q = V
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	if y == 0 {
		t = y
		e = s
		p = ai
		q = V
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y+18))))
	if O == 0 {
		t = y
		e = s
		p = O
		q = V
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(d) < uint32(z) {
		t = y
		e = s
		p = O
		q = z
		goto d
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(y+16))))
	if uint32(z+O*gz) <= uint32(d) {
		t = y
		e = s
		p = O
		q = z
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(y+8)))
	gA = base.B2i32(uint64(a3) <= uint64(a3*base.I64_extend_i32_u(d-z)&281474976710655))
	if uint64(a3) <= uint64(a3*base.I64_extend_i32_u(d-z)&281474976710655) {
		t = gA
		e = s
		p = O
		q = z
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = gB & 31
	if uint32(cW) <= 30 {
		goto cf
	}
cg:
	if d == 0 {
		goto q
	}
	if d&3 != 0 {
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = gC & 31
ch:
	switch cY {
	case 0:
		c1 = 16928396
		goto r
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	case 4:
		goto cl
	case 5:
		goto cm
	case 6:
		goto cn
	case 7:
		goto co
	case 8:
		goto cp
	case 9:
		goto cq
	case 10:
		goto cr
	case 11:
		goto cs
	case 12:
		goto ct
	case 13:
		goto cu
	case 14:
		goto cv
	case 15:
		goto cw
	default:
	case 17:
		goto cx
	case 18:
		goto cy
	case 19:
		goto cz
	case 20:
		goto cA
	case 21:
		goto cB
	case 22:
		goto cC
	case 26:
		goto cD
	case 28:
		goto cE
	case 29:
		goto cF
	case 30:
		goto cG
	}
	c = 16836811
b:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = d
	aS = h - -64
	bE = O
	bF = z
	goto ag
cf:
	cX = int32(1) << (uint(cW) % 32) & 1610612737
	if cX != 0 {
		t = cX
		e = s
		p = O
		q = z
		goto d
	}
	goto cg
r:
	c = c1
	goto b
cH:
	gE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[43])))
	c1 = gE
	goto r
q:
	bD = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(bD) <= 5)&(int32(base.Ui32(int32(43))>>(uint(bD)%32))&1) != 0 {
		goto cH
	}
	cY = d&1 | 20
	goto ch
ct:
	if d == 0 {
		goto cI
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(gD&-2)))
	if cZ != 0 {
		goto cJ
	}
	c0 = 16936236
cK:
	c = c0
	goto b
cF:
	c = 16929242
	goto b
cG:
	c = 16934859
	goto b
cE:
	c = 16917376
	goto b
cD:
	c = 16921745
	goto b
cC:
	c = 16927110
	goto b
cB:
	c = 16923937
	goto b
cA:
	c = 16924130
	goto b
cz:
	c = 16928000
	goto b
cy:
	c = 16927631
	goto b
cx:
	c = 16924494
	goto b
cw:
	c = 16925202
	goto b
cv:
	c = 16913688
	goto b
cu:
	c = 16925962
	goto b
cs:
	c = 16928950
	goto b
cr:
	c = 16923946
	goto b
cq:
	c = 16916356
	goto b
cp:
	c = 16925930
	goto b
co:
	c = 16913402
	goto b
cn:
	c = 16921428
	goto b
cm:
	c = 16926342
	goto b
cl:
	c = 16916496
	goto b
ck:
	c = 16928873
	goto b
cj:
	c = 16917320
	goto b
ci:
	c = 16916480
	goto b
cI:
	c = 16936236
	goto b
cJ:
	c0 = cZ
	goto cK
ah:
	bG = 0
	gG = m.G1
	if gG == 2 {
		goto cL
	}
	W = x
	aT = r
	bH = 16950955
	aU = aS
	c2 = bG
	c3 = bG
cM:
	gR = m.G1
	if gR == 2 {
		goto cN
	}
	c4 = bG
cO:
	gY = m.G1
	if gY == 0 {
		goto cP
	}
	aV = c2
	n = c3
cQ:
	g0 = m.G1
	if g0 == 0 {
		goto cR
	}
	bJ = aT
	bK = aV
cS:
	g2 = m.G1
	c9 = 0
	if base.B2i32(g2 == c9)|base.B2i32(c4 == c9) != 0 {
		goto cT
	}
	bL = bK
cU:
	g5 = m.G1
	if g5 == 0 {
		goto cV
	}
cW:
	bM = bL
s:
	g8 = m.G1
	if g8 == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hi = m.G1
	if hi == 1 {
		A = x
		B = r
		C = d
		D = aS
		E = s
		F = bE
		G = bF
		H = U
		I = 5
		goto e
	}
	as = da
	goto ai
cL:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 24
	gK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	W = gL
	aT = gM
	bH = gN
	aU = gO
	c2 = gQ
	c3 = gP
	goto cM
cY:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = W
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = bK
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 24
	da = 0
	goto t
cN:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c4 = gX
	goto cO
cP:
	gZ = m.G0
	c5 = gZ - 32
	m.G0 = c5
	aV = base.B2i32(W == 0)
	n = c5
	goto cQ
cR:
	if aV == 0 {
		goto cZ
	}
	c7 = aV
c0:
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	g1 = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4132
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = c8
	if W != 0 {
		goto c1
	}
	bI = c8
c2:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bI
	bJ = n + 4
	bK = c7
	goto cS
cZ:
	c6 = -1
	if aT <= 0 {
		bM = c6
		goto s
	}
	c7 = c6
	goto c0
c1:
	bI = aT - 1
	goto c2
cT:
	m.StepsLeft = f - 1
	g3 = Fn7412(m, bJ, bH, aU)
	a = m.M
	f = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto cY
	}
	bL = g3
	goto cU
cV:
	if W == 0 {
		bM = bL
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(g7)
	goto cW
cX:
	m.G0 = n + 32
	da = bM
	goto t
aj:
	hk = base.B2i32(uint32(r) <= uint32(as))
	if uint32(r) <= uint32(as) {
		u = as
		goto c
	}
	db = hk
	goto ak
al:
	m.StepsLeft = f - 1
	hm = Fn4449(m, d)
	a = m.M
	f = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		A = x
		B = r
		C = d
		D = t
		E = e
		F = p
		G = q
		H = U
		I = 6
		goto e
	}
	aW = hm
	goto am
an:
	if aW != 0 {
		u = e
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bN == 0 {
		goto c3
	}
	if bN&-3 == 0 {
		u = e
		goto c
	}
	aX = bN
	goto ao
c3:
	if uint32(r) <= uint32(e+20) {
		u = e
		goto c
	}
	bO = x + e
	iP = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(bO)+13)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(bO))) = iR
	u = e
	goto c
ap:
	bP = 0
	hq = m.G1
	if hq == 2 {
		goto c4
	}
	aY = aX
	dc = bP
	dd = bP
c5:
	hy = m.G1
	if hy == 2 {
		goto c6
	}
	de = bP
c7:
	hF = m.G1
	if hF == 0 {
		goto c8
	}
	bS = dc
	bT = dd
c9:
	hH = m.G1
	df = 0
	if base.B2i32(hH == df)|base.B2i32(de == df) != 0 {
		goto da
	}
	dg = aY
db:
	hK = m.G1
	if hK == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hU = m.G1
	if hU == 1 {
		A = x
		B = r
		C = aX
		D = aW
		E = e
		F = p
		G = q
		H = U
		I = 7
		goto e
	}
	al = dh
	goto aq
c4:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	aY = hv
	dc = hx
	dd = hw
	goto c5
dd:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aY
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	dh = 0
	goto u
c6:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	de = hE
	goto c7
c8:
	hG = m.G0
	bR = hG - 16
	m.G0 = bR
	bS = bR + 15
	bT = bR
	goto c9
da:
	m.StepsLeft = f - 1
	hI = Fn8393(m, aY, bS)
	a = m.M
	f = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto dd
	}
	dg = hI
	goto db
dc:
	m.G0 = bT + 16
	dh = dg
	goto u
ar:
	if al == 2 {
		u = e
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al+12)))
	bW = 0
	hW = base.B2i32(bW < bV)
	if bW < bV {
		goto de
	}
	bX = bW
df:
	bY = al + 16
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hX&32 != 0 {
		goto dg
	}
	di = bY
dh:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = di
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bX
	aZ = x + e
	bZ = r - e
	b0 = h + 48
	dj = bY
	dk = bX
	dl = hW
	goto as
de:
	bX = bV
	goto df
dg:
	hY = *(*int32)(unsafe.Add(a, uint32(bY)))
	di = hY
	goto dh
at:
	b1 = 0
	h0 = m.G1
	if h0 == 2 {
		goto di
	}
	X = aZ
	a0 = bZ
	b2 = 16985632
	a1 = b0
	dm = b1
	dn = b1
dj:
	ib = m.G1
	if ib == 2 {
		goto dk
	}
	do = b1
dl:
	ij = m.G1
	if ij == 0 {
		goto dm
	}
	a2 = dm
	o = dn
dn:
	il = m.G1
	if il == 0 {
		goto do
	}
	b4 = a0
	b5 = a2
dp:
	in = m.G1
	dt = 0
	if base.B2i32(in == dt)|base.B2i32(do == dt) != 0 {
		goto dq
	}
	b6 = b5
dr:
	iq = m.G1
	if iq == 0 {
		goto ds
	}
dt:
	b7 = b6
v:
	it = m.G1
	if it == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iD = m.G1
	if iD == 1 {
		A = aZ
		B = bZ
		C = b0
		D = dj
		E = e
		F = dk
		G = q
		H = dl
		I = 8
		goto e
	}
	dv = du
	goto au
di:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 24
	h4 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(am)))
	h6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(am)+20))
	X = h5
	a0 = h6
	b2 = h7
	a1 = h8
	dm = ia
	dn = h9
	goto dj
dv:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(an))) = X
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = b5
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 24
	du = 0
	goto w
dk:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	do = ii
	goto dl
dm:
	ik = m.G0
	dp = ik - 32
	m.G0 = dp
	a2 = base.B2i32(X == 0)
	o = dp
	goto dn
do:
	if a2 == 0 {
		goto dw
	}
	dr = a2
dx:
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = X
	im = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4132
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ds
	if X != 0 {
		goto dy
	}
	b3 = ds
dz:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b3
	b4 = o + 4
	b5 = dr
	goto dp
dw:
	dq = -1
	if a0 <= 0 {
		b7 = dq
		goto v
	}
	dr = dq
	goto dx
dy:
	b3 = a0 - 1
	goto dz
dq:
	m.StepsLeft = f - 1
	io = Fn7412(m, b4, b2, a1)
	a = m.M
	f = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto dv
	}
	b6 = io
	goto dr
ds:
	if X == 0 {
		b7 = b6
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+4))
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(is)
	goto dt
du:
	m.G0 = o + 32
	du = b7
	goto w
av:
	dw = e
	goto aw
ax:
	m.G0 = h + 80
	m.StepsLeft = f
	return u
}
func Fn4722(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, cN, cO, cP, cQ, cR, w, cS, cT, cU, cV, cW, cX, b, bg, bh int32
	var X, p, q, cY, cZ, c0, c1, c2, c3, c4, f, c5, bi, x, r, c6 int32
	var aw, Y, u, c7, bj, c8, bk, c9, da, db, bl, K, dc, Z, dd, L int32
	var de, df, bm, bn, bo, bp, ax, aa, dg, N, dh, di, dj, dk, dl, y int32
	var dm, dn, do, dp, dq, dr, z, ab, ac, bq, br, bs, ds, dt, du, dv int32
	var dw, dx, dy, ay, dz, dA, ad, bt, bu, dB, dC, dD, ae, O, az, dE int32
	var bv, bw, dF, dG, s, dH, dI, bx, A, aA, af, aB, dJ, by, bz, bA int32
	var bB, dK, bC, bD, bE, bF, bG, dL, bH, dM, dN, bI, bJ, bK, bL, bM int32
	var dO, dP, dQ, dR, dS, dT, B, dU, dV, dW, bN, bO, dX, d, dY, dZ int32
	var bP, bQ, d0, bR, bS, aC, d1, d2, d3, P, bT, bU, bV, d4, d5, aD int32
	var bW, bX, bY, Q, R, bZ, aE, b0, b1, ag, aF, aG, S, ah, aH, aI int32
	var d6, d7, T, b2, d8, d9, aJ, aK, aL, aM, b3, ea, b4, eb, ec, b5 int32
	var b6, aN, ed, ee, ai, b7, aO, aP, ef, b8, b9, eg, ca, cb, aQ, aR int32
	var aS, aT, aU, eh, ei, ej, aV, aW, aX, aY, aZ, ek, U, el, em, en int32
	var eo, ep, C, eq, er, es, et, eu, ev, D, aj, ak, cc, cd, ce, ew int32
	var ex, ey, ez, eA, eB, eC, a0, eD, eE, al, cf, cg, eF, eG, eH, am int32
	var V, a1, eI, ch, ci, eJ, eK, t, eL, eM, cj, E, a2, an, a3, eN int32
	var ck, cl, cm, cn, eO, co, cp, cq, cr, cs, eP, ct, eQ, eR, cu, cv int32
	var cw, cx, cy, eS, eT, eU, eV, eW, eX, F, eY, eZ, e0, cz, e1, e int32
	var e2, cA, cB, e3, cC, cD, e4, cE, g, G, H, I, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ao, ff, fg, fh, a4, a5, a6, a7, a8, fi int32
	var fj, ap, fk, fl, fm, W, aq, ar, as, at, au, fn, fo, fp, cF, a9 int32
	var ba, bb, bc, bd, fq, fr, av, fs, ft, fu, cG, cH, cI, cJ, cK, cL int32
	var fv, fw, be, fx, fy, fz, h, i, j, k, l, n, o, fA, fB, fC int32
	var fD, fE, fF, J, fG, fH, fI, cM int32
	var fJ, fK, fL, fM, fN, fO, bf int64
	_ = e6
	v = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	b = l0
	bg = v
	bh = v
	X = v
	p = v
	q = v
o:
	cY = m.G1
	if cY == 2 {
		goto p
	}
	f = v
q:
	c5 = m.G1
	if c5 == 0 {
		goto r
	}
	x = bg
	r = bh
s:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	Y = x
	u = X
u:
	c7 = m.G1
	if Y != 0 {
		goto v
	}
	bj = 1
w:
	if bj != 0 {
		goto x
	}
	K = r
y:
	dc = m.G1
	if dc != 0 {
		goto z
	}
	Z = K & 32768
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	ax = Z
	aa = K
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	d = aa
E:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	aC = ax
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	aQ = aC
	aR = d
	aS = u
	aT = p
	aU = q
K:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	ej = m.G1
	if ej == 0 {
		goto N
	}
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
O:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	e = aV
Q:
	e2 = m.G1
	if e2 == 0 {
		goto R
	}
	g = aW
	G = aX
	H = aY
	I = aZ
S:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	a4 = e
	a5 = g
	a6 = G
	a7 = H
	a8 = I
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	ap = b
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	W = ap
	aq = a4
	ar = a5
	as = a6
	at = a7
	au = a8
e:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	cF = W
	a9 = aq
	ba = ar
	bb = as
	bc = at
	bd = au
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	av = cF
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	fu = m.G1
	if fu == 0 {
		goto ao
	}
	cG = av
	cH = a9
	cI = ba
	cJ = bb
	cK = bc
	cL = bd
ap:
	fv = m.G1
	if fv == 0 {
		goto aq
	}
	be = cG
ar:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto as
	}
at:
	fz = m.G1
	if fz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = cS
	bg = cX
	bh = cT
	X = cU
	p = cV
	q = cW
	goto o
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = o
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 24
	m.StepsLeft = c
	return 0
p:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto q
r:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	x = base.B2i32(33554432 <= uint32(bi))
	r = bi
	goto s
t:
	if x != 0 {
		a4 = x
		a5 = r
		a6 = X
		a7 = p
		a8 = q
		goto aa
	}
	if b == 0 {
		W = b
		aq = x
		ar = r
		as = X
		at = p
		au = q
		goto e
	}
	aw = b & 3
	if aw|r&2048 != 0 {
		W = b
		aq = x
		ar = r
		as = aw
		at = p
		au = q
		goto e
	}
	Y = base.B2i32(r&16415 != 16389)
	u = aw
	goto u
v:
	bj = c7
	goto w
x:
	c8 = m.G1
	bk = 0
	if base.B2i32(c8 == bk)|base.B2i32(f == bk) != 0 {
		goto av
	}
aw:
	da = m.G1
	if da != 0 {
		goto ax
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = db
ay:
	K = bl
	goto y
av:
	m.StepsLeft = c - 1
	Fn7533(m, b)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = b
		i = Y
		j = r
		k = u
		l = p
		n = q
		o = 0
		goto a
	}
	goto aw
ax:
	bl = r
	goto ay
z:
	Z = Y
	goto A
B:
	if Z != 0 {
		aV = Z
		aW = K
		aX = u
		aY = p
		aZ = q
		goto O
	}
	L = int32(uint32(K)>>16) & 15
	de = base.B2i32(4 < uint32(L))
	if 4 < uint32(L) {
		bn = de
		goto f
	}
	df = base.B2i32(uint32(L) <= 2)
	if uint32(L) <= 2 {
		bn = df
		goto f
	}
	bm = L << 3
	bo = bm
	bp = bm + 20
az:
	ax = bo
	aa = bp
	goto C
f:
	bo = bn
	bp = 40
	goto az
D:
	N = 0
	dh = m.G1
	if dh == 2 {
		goto aA
	}
	z = N
	ab = 8
	ac = aa
	bq = N
	br = N
	bs = N
aB:
	ds = m.G1
	if ds == 2 {
		goto aC
	}
	ay = N
aD:
	dz = m.G1
	if dz == 0 {
		goto aE
	}
	ae = bq
	O = br
	az = bs
aF:
	dE = m.G1
	bv = 0
	if base.B2i32(dE == bv)|base.B2i32(ay == bv) != 0 {
		goto aG
	}
	s = ac
aH:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto aI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if s&3 != 0 {
		aA = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A&31 != 26 {
		aA = A
		goto b
	}
	if A&127002 == 53274 {
		aA = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A & -131078
	bz = A
	bA = bx
	bB = O
aJ:
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	bC = bz
	bD = bA
	bE = bB
	bF = base.B2i32(dK&64 == 0)
aK:
	if bF != 0 {
		goto aL
	}
	bG = 1
aM:
	if bG != 0 {
		goto aN
	}
aO:
	dN = m.G1
	if dN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bO = 1
	dX = m.G1
	if dX == bO {
		h = b
		i = ax
		j = aa
		k = u
		l = p
		n = q
		o = bO
		goto a
	}
	d = bN
	goto E
aA:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	do = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = dm
	ab = dr
	ac = dn
	bq = do
	br = dp
	bs = dq
	goto aB
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bM
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = az
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 24
	bN = 0
	goto g
aC:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ay = dy
	goto aD
aE:
	dA = m.G0
	ad = dA - 16
	m.G0 = ad
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bt
	bu = 12
	dB = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+bu)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+328)))
	ae = ad
	O = dD
	az = ad + bu
	goto aF
aG:
	bw = 1
	m.StepsLeft = c - 1
	dF = Fn4429(m, O, z, ab, bw, ac, az)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bw {
		bI = z
		bJ = ab
		bK = ac
		bL = O
		bM = 0
		goto h
	}
	s = dF
	goto aH
aI:
	bC = z
	bD = ab
	bE = O
	bF = z
	goto aK
b:
	af = int32(uint32(bx-12) >> 2)
	aB = 127
	dJ = base.B2i32(uint32(af) < uint32(aB))
	if uint32(af) < uint32(aB) {
		goto aQ
	}
	by = aB
aR:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = by<<19 | 1610612736
	bz = aA
	bA = af
	bB = dJ
	goto aJ
aQ:
	by = af
	goto aR
aL:
	bG = dH
	goto aM
aN:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto aS
	}
aT:
	goto aO
aS:
	m.StepsLeft = c - 1
	Fn4430(m, s)
	a = m.M
	c = m.StepsLeft
	bH = 1
	dM = m.G1
	if dM == bH {
		bI = bC
		bJ = bD
		bK = s
		bL = bE
		bM = bH
		goto h
	}
	goto aT
aP:
	m.G0 = ae + 16
	bN = s
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bP = 0
	bQ = base.B2i32(dZ&1 == bP)
	if bQ == bP {
		goto aU
	}
	bS = bQ
aV:
	aC = bS
	goto G
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = d0 | 16777216
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	bS = bR
	goto aV
H:
	m.StepsLeft = c - 1
	Fn4703(m, b, 2598, d)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = b
		i = aC
		j = d
		k = u
		l = p
		n = q
		o = 2
		goto a
	}
	goto I
J:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(P) {
		cF = b
		a9 = P
		ba = d
		bb = u
		bc = p
		bd = q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P & 16842751
	bT = b + 16
	if P&31 != 26 {
		goto i
	}
	if P&61466 == 53274 {
		goto i
	}
	aD = 12
j:
	bW = aD - 16
	if bW != 0 {
		goto aW
	}
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = 15
	Q = int32(uint32(bX)>>20) & bY
	if Q != int32(uint32(bX)>>16)&bY {
		goto aY
	}
	aN = d + 16
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ed
	ee = base.B2i32(Q == 0)
	if Q == 0 {
		aO = aN
		aP = ee
		goto k
	}
	ai = Q << 3
	if ai == 0 {
		aO = aN
		aP = ai
		goto k
	}
	cM = 20
	b7 = d + cM
	base.MemoryCopy(m, b+cM, b7, ai)
	aO = b7
	aP = ai
k:
	ef = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = ef & -15728641
	b9 = b8 | Q<<20
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = eg & 983040
	cb = ca | b9&-983041
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	aQ = cb
	aR = ca
	aS = b8
	aT = aO
	aU = aP
	goto K
i:
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bV = 66584576
	if bU&bV == bV {
		d4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
		d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+16))))
		aD = d5
		goto j
	}
	aD = int32(uint32(bU)>>17)&508 + 12
	goto j
aW:
	base.MemoryFill(m, bT, int32(0), bW)
	goto aX
aY:
	R = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(uint32(bZ) >> 20)
	b0 = aE & 15
	if b0 == R {
		goto c
	}
	b1 = 16
	ag = d + b1
	aF = b + 20
	aG = b + b1
	if b0 != 1 {
		goto aZ
	}
	aL = R
	aM = R
a0:
	b3 = aM + ag
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if ea == 0 {
		goto c
	}
	b4 = 3
	fL = *(*int64)(unsafe.Add(a, uint32(d+20+aM<<(uint(b4)%32))))
	*(*int64)(unsafe.Add(a, uint32(aF+aL<<(uint(b4)%32)))) = fL
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(aL+aG))) = uint8(eb)
c:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = 16
	b6 = int32(uint32(bZ)>>(uint(b5)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b))) = ec&-16711681 | b6<<20 | b6<<(uint(b5)%32)
	m.StepsLeft = c
	return b
aZ:
	S = R
	ah = 0
	aH = R
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = aH + ag
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if d6 != 0 {
		goto a2
	}
	T = S
a3:
	b2 = aI + 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if d8 != 0 {
		goto a4
	}
	aJ = T
a5:
	aK = aH + 2
	if aE&14 != aK {
		S = aJ
		ah = ah + 16
		aH = aK
		goto a1
	}
	if aE&1 == 0 {
		goto c
	}
	aL = aJ
	aM = aK
	goto a0
a2:
	fJ = *(*int64)(unsafe.Add(a, uint32(ah+ag+4)))
	*(*int64)(unsafe.Add(a, uint32(aF+S<<3))) = fJ
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(S+aG))) = uint8(d7)
	T = S + 1
	goto a3
a4:
	fK = *(*int64)(unsafe.Add(a, uint32(ah+ag+12)))
	*(*int64)(unsafe.Add(a, uint32(aF+T<<3))) = fK
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(T+aG))) = uint8(d9)
	aJ = T + 1
	goto a5
L:
	m.StepsLeft = c - 1
	Fn4513(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		h = b
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = c
	return b
P:
	U = 0
	el = m.G1
	if el == 2 {
		goto a6
	}
	D = U
	aj = 8
	ak = 40
	cc = U
	cd = U
	ce = U
a7:
	ew = m.G1
	if ew == 2 {
		goto a8
	}
	a0 = U
a9:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	am = cc
	V = cd
	a1 = ce
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(a0 == ch) != 0 {
		goto bc
	}
	t = ak
bd:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if t&3 != 0 {
		a2 = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if E&31 != 26 {
		a2 = E
		goto d
	}
	if E&127002 == 53274 {
		a2 = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E & -131078
	cl = E
	cm = cj
	cn = V
bf:
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	co = cl
	cp = cm
	cq = cn
	cr = base.B2i32(eO&64 == 0)
bg:
	if cr != 0 {
		goto bh
	}
	cs = 1
bi:
	if cs != 0 {
		goto bj
	}
bk:
	eR = m.G1
	if eR == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e1 = m.G1
	if e1 == 1 {
		h = b
		i = aV
		j = aW
		k = aX
		l = aY
		n = aZ
		o = 4
		goto a
	}
	e = cz
	goto Q
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 24
	ep = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(C)))
	er = *(*int32)(unsafe.Add(a, uint32(C)+8))
	es = *(*int32)(unsafe.Add(a, uint32(C)+12))
	et = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eq
	aj = ev
	ak = er
	cc = es
	cd = et
	ce = eu
	goto a7
m:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cy
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = a1
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	cz = 0
	goto l
a8:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	a0 = eC
	goto a9
ba:
	eE = m.G0
	al = eE - 16
	m.G0 = al
	cf = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cf
	cg = 12
	eF = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+cg)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+328)))
	am = al
	V = eH
	a1 = al + cg
	goto bb
bc:
	ci = 1
	m.StepsLeft = c - 1
	eJ = Fn4429(m, V, D, aj, ci, ak, a1)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == ci {
		cu = D
		cv = aj
		cw = ak
		cx = V
		cy = 0
		goto m
	}
	t = eJ
	goto bd
be:
	co = D
	cp = aj
	cq = V
	cr = D
	goto bg
d:
	an = int32(uint32(cj-12) >> 2)
	a3 = 127
	eN = base.B2i32(uint32(an) < uint32(a3))
	if uint32(an) < uint32(a3) {
		goto bm
	}
	ck = a3
bn:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ck<<19 | 1610612736
	cl = a2
	cm = an
	cn = eN
	goto bf
bm:
	ck = an
	goto bn
bh:
	cs = eL
	goto bi
bj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(a0 == 1) != 0 {
		goto bo
	}
bp:
	goto bk
bo:
	m.StepsLeft = c - 1
	Fn4430(m, t)
	a = m.M
	c = m.StepsLeft
	ct = 1
	eQ = m.G1
	if eQ == ct {
		cu = co
		cv = cp
		cw = t
		cx = cq
		cy = ct
		goto m
	}
	goto bp
bl:
	m.G0 = am + 16
	cz = t
	goto l
R:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = b + 24
	e3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if e3 == 17962032 {
		goto bq
	}
	cD = cA
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if cD&16777216 != 0 {
		goto bs
	}
	cE = 17962144
bt:
	g = e + 16
	G = cE
	H = cB
	I = e4
	goto S
bq:
	cC = cA | 16777216
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	cD = cC
	goto br
bs:
	cE = 17962032
	goto bt
T:
	m.StepsLeft = c - 1
	e6 = Fn7419(m, g, G, I)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = b
		i = e
		j = g
		k = G
		l = H
		n = I
		o = 5
		goto a
	}
	goto U
V:
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fa | 32768
	goto W
X:
	m.StepsLeft = c - 1
	Fn4703(m, b, 2598, e)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = b
		i = e
		j = g
		k = G
		l = H
		n = I
		o = 6
		goto a
	}
	goto Y
Z:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(fe) {
		cG = b
		cH = e
		cI = g
		cJ = G
		cK = H
		cL = I
		goto ap
	}
	ao = b + 16
	ff = *(*int32)(unsafe.Add(a, uint32(b+36)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if !(5 <= uint32(fg)) {
	}
	m.StepsLeft = c - 1
	Fn4584(m, ff)
	a = m.M
	c = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh | 32768
	fM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = fO
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bf
	m.StepsLeft = c
	return b
ab:
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	ap = fj
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn3962(m, ap, 16841312, 0)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = ap
		i = a4
		j = a5
		k = a6
		l = a7
		n = a8
		o = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = c - 1
	Fn4072(m, W)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = W
		i = aq
		j = ar
		k = as
		l = at
		n = au
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fr = *(*int32)(unsafe.Add(a, _consts[49]))
	av = fr
	goto al
am:
	m.StepsLeft = c - 1
	Fn3962(m, av, 16841312, 0)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = av
		i = a9
		j = ba
		k = bb
		l = bc
		n = bd
		o = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fw = *(*int32)(unsafe.Add(a, _consts[49]))
	be = fw
	goto ar
as:
	m.StepsLeft = c - 1
	Fn3962(m, be, 16841312, 0)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		h = be
		i = cH
		j = cI
		k = cJ
		l = cK
		n = cL
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4776(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, dx, dy, dz, dA, dB, v, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, bw, L, X, aO, N, u, q, bx, aP, r, dM, dN, dO, dP, dQ int32
	var dR, dS, e, dT, by, bz, aQ, O, dU, bA, aR, dV, dW, dX, dY, dZ int32
	var bB, d0, d1, aS, bC, d2, aT, d3, d4, d5, d6, d7, d8, d9, ea, bD int32
	var eb, ec, aU, ed, bE, ee, ef, aV, eg, eh, ei, ej, ek, el, bF, em int32
	var en, eo, bG, ep, d, eq, er, Y, Z, es, aa, et, P, eu, ev, ew int32
	var ex, ey, ab, ez, eA, eB, eC, ac, bH, bI, bJ, eD, eE, eF, eG, eH int32
	var eI, eJ, bK, eK, eL, aW, bL, bM, bN, bO, bP, eM, ad, eN, bQ, ae int32
	var bR, af, eO, bS, eP, bT, bU, bV, bW, bX, eQ, aX, aY, eR, bY, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, ag, e0, e1, e2, bZ, e3, b0, e4, aZ int32
	var e5, b1, b2, a0, b3, b4, b5, b6, b7, b8, b9, F, a1, a2, Q, a3 int32
	var e6, ca, e7, e8, e9, fa, fb, cb, fc, fd, ah, cc, fe, ff, fg, fh int32
	var fi, fj, fk, cd, fl, fm, a4, fn, ce, fo, fp, cf, fq, fr, fs, ft int32
	var fu, fv, fw, cg, fx, fy, fz, ch, fA, c, fB, ci, a5, ai, fC, cj int32
	var ck, x, cl, z, fD, cm, cn, fE, a6, C, aj, fF, ak, fG, a7, fH int32
	var fI, fJ, fK, fL, al, fM, fN, fO, fP, am, a8, co, cp, fQ, fR, fS int32
	var fT, fU, fV, fW, cq, fX, fY, fZ, a9, ba, f0, cr, f1, f2, cs, f3 int32
	var f4, f5, f6, f7, f8, f9, an, ga, gb, gc, ct, gd, ao, ge, gf, gg int32
	var ap, gh, aq, gi, ar, gj, gk, gl, gm, gn, as, gp, gq, gr, gs, at int32
	var bb, bc, bd, gt, gu, gv, gw, gx, gy, gz, be, gA, gB, au, gC, cu int32
	var cv, gD, gE, R, gF, gG, gH, gI, bf, bg, bh, gJ, gK, cw, gL, cx int32
	var gM, cy, cz, cA, cB, cC, gN, gO, gP, gQ, gR, gS, av, gT, gU, gV int32
	var cD, gW, aw, gX, gY, gZ, cE, bi, bj, g0, bk, cF, cG, cH, cI, cJ int32
	var S, bl, g1, g2, ax, g3, g4, bm, g5, cK, g6, cL, ay, bn, g7, T int32
	var cM, g8, g9, az, bo, bp, ha, hb, hc, cN, bq, cO, hd, cP, cQ, cR int32
	var cS, y, cT, he, hf, cU, aA, U, hg, aB, hh, hi, hj, hk, hl, G int32
	var hm, hn, ho, hp, hq, hr, H, aC, aD, cV, cW, cX, hs, ht, hu, hv int32
	var hw, hx, hy, br, hz, hA, aE, cY, cZ, hB, hC, hD, aF, V, bs, hE int32
	var c0, c1, hF, hG, A, hH, hI, c2, I, bt, aG, bu, hJ, c3, c4, c5 int32
	var c6, hK, c7, c8, c9, da, db, hL, dc, hM, hN, dd, de, df, dg, dh int32
	var hO, hP, hQ, hR, hS, hT, J, hU, hV, hW, di, hX, s, hY, aH, hZ int32
	var h0, dj, aI, aJ, h1, h2, h3, dk, h4, h5, dl, dm, dn, do, h6, dp int32
	var D, dq, K, dr, E, B, ds, h7, aK, h8, h9, ia, dt, du, ib, aL int32
	var bv, ic, id, ie, W, ig, ih, ii, dv, ij, aM, ik, il, im, aN, in int32
	var io, ip, dw, iq, f, g, h, i, j, k, l, n, o, p, ir, is int32
	var it, iu, iv, iw, w, ix, iy, iz int32
	t = 0
	dx = m.G1
	if dx == 2 {
		goto q
	}
	bw = t
	L = t
	X = t
	aO = t
	N = t
	u = t
	q = t
	bx = t
	aP = t
	r = t
r:
	dM = m.G1
	if dM == 2 {
		goto s
	}
	e = t
t:
	dT = m.G1
	if dT == 0 {
		goto u
	}
	aQ = bw
	O = bx
v:
	dU = m.G1
	bA = 0
	if base.B2i32(dU == bA)|base.B2i32(e == bA) != 0 {
		goto w
	}
	d = aP
x:
	eq = m.G1
	if eq == 0 {
		goto y
	}
	Y = aQ
	Z = aO
z:
	es = m.G1
	if es == 0 {
		goto A
	}
	aa = Y
B:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
D:
	b0 = aa
E:
	e4 = m.G1
	if e4 == 0 {
		goto F
	}
	F = b0
	a1 = L
	a2 = X
	Q = Z
	a3 = N
G:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	c = a3
I:
	fB = m.G1
	if fB == 0 {
		goto J
	}
	a5 = a1
	ai = a2
K:
	fC = m.G1
	if fC == 0 {
		goto L
	}
	cj = Q
M:
	ck = F
	x = a5
	cl = ai
	z = cj
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = m.G1
	if fD == 0 {
		goto O
	}
	C = ck
	aj = cl
P:
	fF = m.G1
	if fF == 0 {
		goto Q
	}
	ak = aj
R:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	ao = ak
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	ap = ao
V:
	gh = m.G1
	if gh != 0 {
		goto W
	}
	aq = C + 1
X:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	aw = aq
Z:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	cE = aw
ab:
	bi = cE
	bj = ap
ac:
	g0 = m.G1
	if g0 == 0 {
		goto ad
	}
	cG = x
	cH = z
ae:
	cI = bi
	cJ = cG
	S = bj
	bl = cH
af:
	g1 = m.G1
	if g1 == 0 {
		goto ag
	}
	ay = cI
	bn = cJ
ah:
	g7 = m.G1
	if g7 == 0 {
		goto ai
	}
	az = ay
	bo = bn
	bp = bl
aj:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	hc = m.G1
	if hc == 0 {
		goto am
	}
	cN = az
	bq = bo
	cO = bp
an:
	hd = m.G1
	if hd == 0 {
		goto ao
	}
	cQ = cN
	cR = bq
ap:
	cS = cQ
	y = cR
	cT = cO
aq:
	he = m.G1
	if he == 0 {
		goto ar
	}
	aA = cS
	U = cT
as:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
	s = u
au:
	hY = m.G1
	if hY == 0 {
		goto av
	}
	aH = aA
aw:
	hZ = m.G1
	if hZ == 0 {
		goto ax
	}
	aI = aH
	aJ = S
ay:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	dk = aI
aA:
	h4 = m.G1
	if h4 == 0 {
		goto aB
	}
	dm = dk
aC:
	dn = dm
	do = aJ
aD:
	h6 = m.G1
	if h6 == 0 {
		goto aE
	}
	dp = y
	D = do
	dq = U
	K = r
aF:
	dr = dn
	E = dp
	B = dq
	ds = q
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = m.G1
	if h7 == 0 {
		goto aH
	}
	aL = dr
	bv = ds
aI:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 10) != 0 {
		goto aJ
	}
	W = bv
aK:
	ig = m.G1
	if ig == 0 {
		goto aL
	}
	aM = aL
aM:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	aN = aM
aO:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 12) != 0 {
		goto aP
	}
	dw = aN
aQ:
	iq = m.G1
	if iq == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 40
	dB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(v)))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = dC
	L = dD
	X = dL
	aO = dE
	N = dF
	u = dG
	q = dH
	bx = dI
	aP = dJ
	r = dK
	goto r
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = p
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 40
	m.StepsLeft = b
	return 0
s:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	e = dS
	goto t
u:
	by = m.G0
	bz = by - 16
	m.G0 = bz
	aQ = by
	O = bz
	goto v
w:
	aR = 0
	dV = m.G1
	if dV == 2 {
		goto aS
	}
	aS = aR
	bC = aR
aT:
	d2 = m.G1
	if d2 != 0 {
		goto aU
	}
	aT = 0
aV:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aW
	}
	bD = aR
aX:
	if base.B2i32(d3 == 0)|base.B2i32(bD == 0) != 0 {
		goto aY
	}
	aU = aS
aZ:
	ed = m.G1
	if ed == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ep = m.G1
	if ep == 1 {
		f = aQ
		g = L
		h = X
		i = aO
		j = N
		k = u
		l = q
		n = aP
		o = r
		p = 0
		goto a
	}
	d = bG
	goto x
aS:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aS = d1
	bC = d0
	goto aT
a1:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aT
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aS
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bG = 0
	goto c
aU:
	aT = bC
	goto aV
aW:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bD = ea
	goto aX
aY:
	m.StepsLeft = b - 1
	eb = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a1
	}
	aU = eb
	goto aZ
a0:
	if aU < 0 {
		aV = aT
		goto d
	}
	bE = aU & 16777215
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	if ee <= bE {
		aV = 0
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[1])))
	aV = ef
d:
	bG = aV
	goto c
y:
	er = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = er
	Z = 0
	goto z
A:
	if Y != 0 {
		b0 = Y
		goto E
	}
	aa = O + 12
	goto B
C:
	P = 0
	eu = m.G1
	if eu == 2 {
		goto a2
	}
	ac = aa
	bH = P
	bI = P
	bJ = P
a3:
	eD = m.G1
	if eD == 2 {
		goto a4
	}
	bK = P
a5:
	eK = m.G1
	if eK == 0 {
		goto a6
	}
	bQ = P
	ae = bH
	bR = bI
	af = bJ
a7:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
	aY = bR
a9:
	eR = m.G1
	bY = 0
	if base.B2i32(eR == bY)|base.B2i32(bK == bY) != 0 {
		goto ba
	}
e:
	eT = m.G1
	if eT == 0 {
		goto bb
	}
f:
	bZ = 1
	e3 = m.G1
	if e3 == bZ {
		f = aa
		g = L
		h = X
		i = Z
		j = N
		k = u
		l = q
		n = d
		o = r
		p = bZ
		goto a
	}
	goto D
a2:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = ez
	bH = eC
	bI = eA
	bJ = eB
	goto a3
bc:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	goto f
a4:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bK = eJ
	goto a5
a6:
	eL = m.G0
	aW = eL - 16
	m.G0 = aW
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	if bM != 0 {
		ad = bM
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bN
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	if bP == bO {
		ad = bO
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	ad = eM
g:
	eN = *(*int32)(unsafe.Add(a, uint32(bL+44)))
	bQ = base.B2i32(ad != eN)
	ae = aW
	bR = ad
	af = bL
	goto a7
a8:
	if bQ == 0 {
		goto bd
	}
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	if bU != 0 {
		aX = bU
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bV
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	if bX == bW {
		aX = bW
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	aX = eQ
h:
	aY = aX
	goto a9
bd:
	bS = af + 48
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eP + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	goto e
ba:
	m.StepsLeft = b - 1
	Fn9054(m, aY, af, ac)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bc
	}
	goto e
bb:
	m.G0 = ae + 16
	goto f
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b1 = 0
	b2 = base.B2i32(e5 == b1)
	if b2 == b1 {
		goto be
	}
	b7 = L
	b8 = Z
	b9 = N
bf:
	F = aZ
	a1 = b7
	a2 = b2
	Q = b8
	a3 = b9
	goto G
be:
	a0 = aZ + 4
	b3 = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = b3 + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b6 = a0 + 4
	if b5 != 0 {
		a0 = b6
		b3 = b4
		goto bg
	}
	b7 = b6
	b8 = b4
	b9 = b5
	goto bf
H:
	ca = 0
	e7 = m.G1
	if e7 == 2 {
		goto bh
	}
	ah = Q
	cc = ca
bi:
	fe = m.G1
	if fe == 2 {
		goto bj
	}
	cd = ca
bk:
	fl = m.G1
	if fl == 0 {
		goto bl
	}
	a4 = cc
bm:
	fn = m.G1
	ce = 0
	if base.B2i32(fn == ce)|base.B2i32(cd == ce) != 0 {
		goto bn
	}
	cf = ah
bo:
	fq = m.G1
	if fq == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fA = m.G1
	if fA == 1 {
		f = F
		g = a1
		h = a2
		i = Q
		j = a3
		k = u
		l = q
		n = d
		o = r
		p = 2
		goto a
	}
	c = ch
	goto I
bh:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(cb)))
	fd = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ah = fc
	cc = fd
	goto bi
bq:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ah
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	ch = 0
	goto i
bj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cd = fk
	goto bk
bl:
	fm = *(*int32)(unsafe.Add(a, _consts[30]))
	a4 = fm
	goto bm
bn:
	m.StepsLeft = b - 1
	fo = Fn3032(m, a4, ah)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bq
	}
	cf = fo
	goto bo
bp:
	ch = cf
	goto i
J:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	a5 = ci
	ai = base.B2i32(ci == 0)
	goto K
L:
	if ai != 0 {
		cI = F
		cJ = a5
		S = ai
		bl = Q
		goto af
	}
	cj = F + 4
	goto M
O:
	cm = 61
	m.StepsLeft = b - 1
	cn = Fn9819(m, x, cm)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if fE == cm {
		goto br
	}
	a6 = 0
bs:
	C = a6
	aj = base.B2i32(a6 == 0)
	goto P
br:
	a6 = cn
	goto bs
Q:
	if aj != 0 {
		bi = C
		bj = aj
		goto ac
	}
	ak = C - x
	goto R
S:
	a7 = 0
	fH = m.G1
	if fH == 2 {
		goto bt
	}
	am = x
	a8 = ak
	co = a7
	cp = a7
bu:
	fQ = m.G1
	if fQ == 2 {
		goto bv
	}
	cq = a7
bw:
	fX = m.G1
	if fX == 0 {
		goto bx
	}
	a9 = co
	ba = cp
by:
	f0 = m.G1
	cr = 0
	if base.B2i32(f0 == cr)|base.B2i32(cq == cr) != 0 {
		goto bz
	}
	cs = am
bA:
	f3 = m.G1
	if f3 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gd = m.G1
	if gd == 1 {
		f = C
		g = x
		h = ak
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 3
		goto a
	}
	ao = ct
	goto T
bt:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(al)))
	fN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = fM
	a8 = fN
	co = fP
	cp = fO
	goto bu
bC:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a9
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	ct = 0
	goto j
bv:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cq = fW
	goto bw
bx:
	fY = *(*int32)(unsafe.Add(a, _consts[9]))
	fZ = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = fZ
	ba = fY
	goto by
bz:
	m.StepsLeft = b - 1
	f1 = Fn7496(m, a9, am, a8, ba)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bC
	}
	cs = f1
	goto bA
bB:
	ct = cs
	goto j
U:
	m.StepsLeft = b - 1
	gf = Fn3046(m, c, ao)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = C
		g = x
		h = ao
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 4
		goto a
	}
	ap = gf
	goto V
W:
	aq = C
	goto X
Y:
	ar = 0
	gj = m.G1
	if gj == 2 {
		goto bD
	}
	at = aq
	bb = ar
	bc = ar
	bd = ar
bE:
	gt = m.G1
	if gt == 2 {
		goto bF
	}
	be = ar
bG:
	gA = m.G1
	if gA == 0 {
		goto bH
	}
	au = at
bI:
	gC = m.G1
	cu = 0
	if base.B2i32(gC == cu)|base.B2i32(be == cu) != 0 {
		goto bJ
	}
bK:
	gE = m.G1
	if gE == 0 {
		goto bL
	}
	R = au
bM:
	gF = m.G1
	if gF == 0 {
		goto bN
	}
	bf = bb
	bg = bc
	bh = bd
bO:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(be == 1) != 0 {
		goto bP
	}
	cx = R
bQ:
	gM = m.G1
	if gM == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gW = m.G1
	if gW == 1 {
		f = aq
		g = x
		h = ap
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 5
		goto a
	}
	aw = cD
	goto Z
bD:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(as)))
	gq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = gp
	bb = gs
	bc = gq
	bd = gr
	goto bE
l:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cC
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cy
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cz
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cD = 0
	goto k
bF:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	be = gz
	goto bG
bH:
	if at != 0 {
		R = at
		goto bM
	}
	gB = *(*int32)(unsafe.Add(a, _consts[2]))
	au = gB
	goto bI
bJ:
	cv = 0
	m.StepsLeft = b - 1
	Fn3962(m, au, 16845058, cv)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cy = au
		cz = bb
		cA = bc
		cB = bd
		cC = cv
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	gG = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	gH = Fn9825(m, R)
	a = m.M
	b = m.StepsLeft
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = gH
	bg = gI
	bh = gG
	goto bO
bP:
	m.StepsLeft = b - 1
	gK = Fn7496(m, bh, R, bf, bg)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gL = m.G1
	if gL == cw {
		cy = R
		cz = bf
		cA = bg
		cB = bh
		cC = cw
		goto l
	}
	cx = gK
	goto bQ
bR:
	cD = cx
	goto k
aa:
	m.StepsLeft = b - 1
	gY = Fn3046(m, c, aw)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		f = aw
		g = x
		h = ap
		i = z
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 6
		goto a
	}
	cE = gY
	goto ab
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	cF = z + 4
	if bk != 0 {
		ck = bi
		x = bk
		cl = bj
		z = cF
		goto N
	}
	cG = bk
	cH = cF
	goto ae
ag:
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if g2 == 0 {
		goto bS
	}
bT:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = cL & 8192
	bn = cL
	goto ah
bS:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	g3 = *(*int32)(unsafe.Add(a, uint32(ax+184)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ax+44)))
	if g3 == g4 {
	}
	bm = ax + 48
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cK
	*(*int32)(unsafe.Add(a, uint32(O+12))) = cK
	g6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if g6 == 0 {
		goto bU
	}
bV:
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(ax+44))) = 0
	goto bV
ai:
	if ay != 0 {
		cN = ay
		bq = bn
		cO = bl
		goto an
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cM = base.I32_div_s(T, int32(2))
	g8 = base.B2i32(-2 < T)
	if -2 < T {
		cS = g8
		y = cM
		cT = T
		goto aq
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[2]))
	az = g9
	bo = cM
	bp = T
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, az, 16964819, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = az
		g = bo
		h = S
		i = bp
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cP = int32(uint32(bq) >> 16)
	cQ = cP
	cR = cP & 63
	goto ap
ar:
	hf = *(*int32)(unsafe.Add(a, _consts[51]))
	if 4 < uint32(y) {
		goto m
	}
	if uint32(y) <= 2 {
		goto m
	}
	cU = y<<3 + 20
bW:
	aA = cU
	U = hf
	goto as
m:
	cU = 40
	goto bW
at:
	aB = 0
	hh = m.G1
	if hh == 2 {
		goto bX
	}
	H = U
	aC = 8
	aD = aA
	cV = aB
	cW = aB
	cX = aB
bY:
	hs = m.G1
	if hs == 2 {
		goto bZ
	}
	br = aB
b0:
	hz = m.G1
	if hz == 0 {
		goto b1
	}
	aF = cV
	V = cW
	bs = cX
b2:
	hE = m.G1
	c0 = 0
	if base.B2i32(hE == c0)|base.B2i32(br == c0) != 0 {
		goto b3
	}
	A = aD
b4:
	hH = m.G1
	hI = m.G1
	if hI != 0 {
		goto b5
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if A&3 != 0 {
		bt = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if I&31 != 26 {
		bt = I
		goto b
	}
	if I&127002 == 53274 {
		bt = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I & -131078
	c4 = I
	c5 = c2
	c6 = V
b6:
	hK = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	c7 = c4
	c8 = c5
	c9 = c6
	da = base.B2i32(hK&64 == 0)
b7:
	if da != 0 {
		goto b8
	}
	db = 1
b9:
	if db != 0 {
		goto ca
	}
cb:
	hN = m.G1
	if hN == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hX = m.G1
	if hX == 1 {
		f = aA
		g = y
		h = S
		i = U
		j = c
		k = u
		l = q
		n = d
		o = r
		p = 8
		goto a
	}
	s = di
	goto au
bX:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 24
	hl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	hn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = hm
	aC = hr
	aD = hn
	cV = ho
	cW = hp
	cX = hq
	goto bY
o:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = dh
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dd
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dg
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bs
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 24
	di = 0
	goto n
bZ:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	br = hy
	goto b0
b1:
	hA = m.G0
	aE = hA - 16
	m.G0 = aE
	cY = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cY
	cZ = 12
	hB = *(*int32)(unsafe.Add(a, uint32(cY+28)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+cZ)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+328)))
	aF = aE
	V = hD
	bs = aE + cZ
	goto b2
b3:
	c1 = 1
	m.StepsLeft = b - 1
	hF = Fn4429(m, V, H, aC, c1, aD, bs)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == c1 {
		dd = H
		de = aC
		df = aD
		dg = V
		dh = 0
		goto o
	}
	A = hF
	goto b4
b5:
	c7 = H
	c8 = aC
	c9 = V
	da = H
	goto b7
b:
	aG = int32(uint32(c2-12) >> 2)
	bu = 127
	hJ = base.B2i32(uint32(aG) < uint32(bu))
	if uint32(aG) < uint32(bu) {
		goto cd
	}
	c3 = bu
ce:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = c3<<19 | 1610612736
	c4 = bt
	c5 = aG
	c6 = hJ
	goto b6
cd:
	c3 = aG
	goto ce
b8:
	db = hH
	goto b9
ca:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(br == 1) != 0 {
		goto cf
	}
cg:
	goto cb
cf:
	m.StepsLeft = b - 1
	Fn4430(m, A)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hM = m.G1
	if hM == dc {
		dd = c7
		de = c8
		df = A
		dg = c9
		dh = dc
		goto o
	}
	goto cg
cc:
	m.G0 = aF + 16
	di = A
	goto n
av:
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 2
	aH = base.B2i32(uint32(y) < 5)
	goto aw
ax:
	if aH != 0 {
		dn = aH
		do = S
		goto aD
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if h0&16777216 != 0 {
		goto ch
	}
	dj = 17962144
ci:
	aI = s + 16
	aJ = dj
	goto ay
ch:
	dj = 17962032
	goto ci
az:
	m.StepsLeft = b - 1
	h2 = Fn7419(m, aI, aJ, y)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		f = aI
		g = y
		h = aJ
		i = U
		j = c
		k = s
		l = q
		n = d
		o = r
		p = 9
		goto a
	}
	dk = h2
	goto aA
aB:
	h5 = *(*int32)(unsafe.Add(a, uint32(s)))
	dl = h5 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	dm = dl
	goto aC
aE:
	dp = 4
	D = c + 12
	dq = 0
	K = c + 20
	goto aF
aH:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&8192 == 0 {
		goto cj
	}
	ia = base.B2i32(B < int32(uint32(aK)>>15)&127)
	if B < int32(uint32(aK)>>15)&127 {
		dt = D
		du = ia
		goto p
	}
ck:
	m.G0 = O + 16
	m.StepsLeft = b
	return s
p:
	ib = *(*int32)(unsafe.Add(a, uint32(dt+E-4)))
	aL = ib
	bv = du
	goto aI
cj:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if h8 <= B {
		goto ck
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(K)))
	dt = h9
	du = aK
	goto p
aJ:
	m.StepsLeft = b - 1
	id = Fn4775(m, aL, d)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		f = aL
		g = E
		h = D
		i = B
		j = c
		k = s
		l = bv
		n = d
		o = K
		p = 10
		goto a
	}
	W = id
	goto aK
aL:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ih&32 != 0 {
		goto cl
	}
	ii = *(*int32)(unsafe.Add(a, uint32(K)))
	dv = ii
cm:
	ij = *(*int32)(unsafe.Add(a, uint32(dv+E)))
	aM = ij
	goto aM
cl:
	dv = D
	goto cm
aN:
	m.StepsLeft = b - 1
	il = Fn4775(m, aM, d)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = aM
		g = E
		h = D
		i = B
		j = c
		k = s
		l = W
		n = d
		o = K
		p = 11
		goto a
	}
	aN = il
	goto aO
aP:
	m.StepsLeft = b - 1
	io = Fn4744(m, s, W, aN)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		f = aN
		g = E
		h = D
		i = B
		j = c
		k = s
		l = W
		n = d
		o = K
		p = 12
		goto a
	}
	dw = io
	goto aQ
aR:
	dr = dw
	E = E + 8
	B = B + 2
	ds = W
	goto aG
}
func Fn5021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, b3, b4, b5, b6, b7, C, b8, b9, ca, cb, l, i, aM, aN, cc int32
	var cd, ce, cf, cg, ch, ci, d, cj, ck, ae, u, k, cl, af, v, cm int32
	var aO, ag, cn, aP, co, cp, w, aQ, aR, c, ah, cq, aS, cr, cs, D int32
	var ct, cu, x, p, cv, aT, cw, ai, cx, cy, cz, cA, cB, aU, cC, cD int32
	var aV, aW, cE, cF, cG, cH, cI, cJ, cK, aX, cL, cM, E, cN, aj, aY int32
	var cO, cP, ak, al, F, cQ, aZ, cR, cS, am, cT, a0, cU, cV, a1, G int32
	var cW, cX, cY, cZ, c0, c1, c2, a2, c3, c4, c5, an, c6, a3, H, c7 int32
	var c8, c9, I, da, n, a4, db, J, dc, a5, a6, a7, ao, dd, de, df int32
	var dg, dh, di, dj, dk, K, dl, dm, dn, do, dp, dq, dr, ds, a8, a9 int32
	var dt, du, ba, dv, dw, dx, dy, dz, dA, bb, dB, dC, dD, dE, dF, bc int32
	var dG, q, dH, dI, y, dJ, bd, dK, ap, dL, dM, dN, dO, dP, be, dQ int32
	var dR, bf, bg, dS, dT, dU, dV, dW, dX, dY, bh, dZ, d0, L, d1, aq int32
	var bi, d2, d3, ar, as, N, d4, bj, d5, d6, at, d7, bk, d8, d9, bl int32
	var O, ea, eb, ec, ed, ee, ef, eg, bm, eh, ei, ej, au, ek, bn, P int32
	var el, em, en, Q, eo, R, z, ep, S, eq, av, er, es, et, eu, ev int32
	var bo, ew, ex, T, bp, ey, ez, eA, eB, eC, eD, eE, bq, eF, br, o int32
	var bs, eG, eH, eI, bt, eJ, eK, aw, eL, bu, eM, eN, eO, eP, eQ, eR int32
	var eS, bv, eT, eU, eV, bw, eW, bx, ax, U, eX, eY, ay, eZ, e0, by int32
	var bz, bA, bB, bC, e1, j, az, e2, e3, e4, bD, r, bE, aA, bF, e5 int32
	var bG, bH, bI, bJ, bK, bL, e6, e7, V, e8, bM, s, bN, e9, bO, fa int32
	var fb, bP, fc, W, X, fd, fe, ff, bQ, fg, bR, aB, aC, aD, fh, t int32
	var A, B, fi, fj, fk, bS, aE, aF, fl, fm, Y, fn, fo, fp, aG, Z int32
	var aa, fq, aH, fr, fs, ft, fu, fv, bT, fw, fx, bU, bV, fy, fz, fA int32
	var fB, fC, fD, fE, bW, fF, fG, aI, bX, aJ, aK, fH, bY, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, bZ, fQ, fR, fS, fT, fU, fV, ab, fW, fX, fY int32
	var b0, b1, b2, fZ, f0, aL, f1, f2, f3, e, f, g, h, f4, f5, f6 int32
	var f7, f8, f9, ac, ga, gb, gc int32
	ad = 0
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	l = l0
	i = l1
	aM = ad
	aN = ad
o:
	cc = m.G1
	if cc == 2 {
		goto p
	}
	d = ad
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	u = aM
	k = aN
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	v = u
u:
	cm = m.G1
	if v != 0 {
		goto v
	}
	aO = 1
w:
	ag = 0
	cn = m.G1
	if base.B2i32(cn == ag)|base.B2i32(d == ag) != 0 {
		goto x
	}
	aP = ag
y:
	if aP != 0 {
		goto z
	}
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	c = l
	ah = v
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	cs = m.G1
	if cs != 0 {
		goto F
	}
	D = base.B2i32(i&1 == 0)
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	x = i
	p = D
I:
	cv = m.G1
	if x != 0 {
		goto J
	}
	aT = 1
K:
	if aT != 0 {
		goto L
	}
	H = x
M:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	I = H
O:
	da = m.G1
	if da == 0 {
		goto P
	}
	n = I
	a4 = p
Q:
	db = m.G1
	if db != 0 {
		goto R
	}
	J = base.B2i32(n == 0)
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	ao = J
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	q = ao
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	y = n
Y:
	dJ = m.G1
	if y != 0 {
		goto Z
	}
	bd = 1
aa:
	if bd != 0 {
		goto ab
	}
	P = y
ac:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	Q = P
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	R = Q
	z = q
b:
	ep = m.G1
	if ep != 0 {
		goto ag
	}
	S = k + 4
ah:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	bx = S
aj:
	ax = bx
	U = z
h:
	eX = m.G1
	if eX == 0 {
		goto ak
	}
	ay = ax
al:
	eZ = m.G1
	if eZ == 0 {
		goto am
	}
	j = ay
	az = U
an:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	e4 = m.G1
	if e4 == 0 {
		goto aq
	}
	s = j
	bN = az
ar:
	e9 = m.G1
	if e9 == 0 {
		goto as
	}
	W = s
	X = bN
at:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
av:
	ff = m.G1
	if ff == 0 {
		goto aw
	}
	bR = c
ax:
	aB = bR
	aC = W
	aD = X
i:
	fh = m.G1
	if fh == 0 {
		goto ay
	}
	t = aB
	A = aC
	B = aD
c:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto az
	}
aA:
	fk = m.G1
	if fk == 0 {
		goto aB
	}
	bS = t
	aE = A
	aF = B
aC:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	Y = bS
aE:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
aG:
	fp = m.G1
	if fp == 0 {
		goto aH
	}
	aG = Y
	Z = aE
	aa = aF
aI:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 12) != 0 {
		goto aJ
	}
aK:
	fU = m.G1
	if fU == 0 {
		goto aL
	}
	ab = aG
aM:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
aO:
	fY = m.G1
	if fY == 0 {
		goto aP
	}
	b0 = ab
	b1 = Z
	b2 = aa
aQ:
	fZ = m.G1
	if fZ == 0 {
		goto aR
	}
	aL = b0
aS:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 14) != 0 {
		goto aT
	}
aU:
	f3 = m.G1
	if f3 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = b8
	i = cb
	aM = b9
	aN = ca
	goto o
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = h
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = k
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	m.StepsLeft = b
	return 0
p:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	d = ci
	goto q
r:
	ck = m.G0
	ae = ck - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = i
	u = base.B2i32(l == 0)
	k = ae
	goto s
t:
	if u != 0 {
		t = l
		A = i
		B = u
		goto c
	}
	if l&3 != 0 {
		t = l
		A = i
		B = u
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if af&2048 != 0 {
		t = l
		A = i
		B = af
		goto c
	}
	v = base.B2i32(af&16415 != 16389)
	goto u
v:
	aO = cm
	goto w
x:
	aP = aO
	goto y
z:
	m.StepsLeft = b - 1
	Fn7533(m, l)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = l
		f = i
		g = v
		h = 0
		goto a
	}
	goto A
B:
	w = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if w == 0 {
		bS = w
		aE = i
		aF = v
		goto aC
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aR = base.B2i32(aQ < 0)
	if aQ < 0 {
		aG = w
		Z = i
		aa = aR
		goto aI
	}
	c = w
	ah = aR
	goto C
D:
	m.StepsLeft = b - 1
	Fn4985(m, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cr = m.G1
	if cr == aS {
		e = c
		f = i
		g = ah
		h = aS
		goto a
	}
	goto E
F:
	D = ah
	goto G
H:
	if D != 0 {
		n = i
		a4 = D
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+68)))
	x = cu
	p = i >> 1
	goto I
J:
	aT = cv
	goto K
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto aW
	}
	a3 = x
aX:
	H = a3
	goto M
aW:
	ai = 0
	cx = m.G1
	if cx == 2 {
		goto aY
	}
	aV = ai
	aW = ai
aZ:
	cE = m.G1
	if cE == 2 {
		goto a0
	}
	aX = ai
a1:
	cL = m.G1
	if cL == 0 {
		goto a2
	}
	E = aW
a3:
	cN = m.G1
	if cN == 0 {
		goto a4
	}
	al = aV
	F = E
a5:
	cQ = m.G1
	aZ = 0
	if base.B2i32(cQ == aZ)|base.B2i32(aX == aZ) != 0 {
		goto a6
	}
	am = al
a7:
	cT = m.G1
	if cT == 0 {
		goto a8
	}
	a1 = F
a9:
	G = a1
d:
	cW = m.G1
	if cW == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		e = c
		f = x
		g = p
		h = 2
		goto a
	}
	a3 = an
	goto aX
aY:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aU)))
	cD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = cD
	aW = cC
	goto aZ
bb:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = F
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 8
	an = 0
	goto e
a0:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aX = cK
	goto a1
a2:
	cM = *(*int32)(unsafe.Add(a, _consts[53]))
	E = cM
	goto a3
a4:
	if E != 0 {
		G = E
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, _consts[54]))
	if !(0 <= aj) {
		al = aj
		F = 0
		goto a5
	}
	aY = aj & 16777215
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	if aY < cO {
		goto bc
	}
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, _consts[53])) = ak
	an = ak
	goto e
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[1])))
	ak = cP
	goto bd
a6:
	m.StepsLeft = b - 1
	cR = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto bb
	}
	am = cR
	goto a7
a8:
	if am < 0 {
		G = F
		goto d
	}
	a0 = am & 16777215
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	if cU <= a0 {
		G = 0
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[1])))
	a1 = cV
	goto a9
ba:
	an = G
	goto e
N:
	m.StepsLeft = b - 1
	c8 = Fn5905(m, p, H)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		e = c
		f = H
		g = p
		h = 3
		goto a
	}
	I = c8
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	ax = I
	U = p
	goto h
R:
	J = a4
	goto S
T:
	if J != 0 {
		R = n
		z = J
		goto b
	}
	a5 = n & 2
	if a5 != 0 {
		R = n
		z = a5
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = base.B2i32(a6&31 != 10)
	if a6&31 != 10 {
		R = n
		z = a7
		goto b
	}
	ao = a7
	goto U
V:
	de = m.G1
	if de == 2 {
		goto be
	}
	K = n
bf:
	dl = m.G1
	dm = m.G1
	if dm == 2 {
		goto bg
	}
	a8 = 0
bh:
	if base.B2i32(dl == 0)|base.B2i32(a8 == 0) != 0 {
		goto bi
	}
	ba = K
bj:
	dv = m.G1
	if dv == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dG = m.G1
	if dG == 1 {
		e = c
		f = n
		g = ao
		h = 4
		goto a
	}
	q = bc
	goto W
be:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	K = dk
	goto bf
bl:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a9
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bb
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = K
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bb
	bc = 0
	goto j
bg:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a8 = ds
	goto bh
bi:
	a9 = 0
	m.StepsLeft = b - 1
	dt = Fn5895(m, K, a9)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto bl
	}
	ba = dt
	goto bj
bk:
	bc = ba
	goto j
X:
	dI = *(*int32)(unsafe.Add(a, uint32(c+68)))
	y = dI
	goto Y
Z:
	bd = dJ
	goto aa
ab:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(d == 5) != 0 {
		goto bm
	}
	bn = y
bn:
	P = bn
	goto ac
bm:
	ap = 0
	dL = m.G1
	if dL == 2 {
		goto bo
	}
	bf = ap
	bg = ap
bp:
	dS = m.G1
	if dS == 2 {
		goto bq
	}
	bh = ap
br:
	dZ = m.G1
	if dZ == 0 {
		goto bs
	}
	L = bg
bt:
	d1 = m.G1
	if d1 == 0 {
		goto bu
	}
	as = bf
	N = L
bv:
	d4 = m.G1
	bj = 0
	if base.B2i32(d4 == bj)|base.B2i32(bh == bj) != 0 {
		goto bw
	}
	at = as
bx:
	d7 = m.G1
	if d7 == 0 {
		goto by
	}
	bl = N
bz:
	O = bl
f:
	ea = m.G1
	if ea == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ek = m.G1
	if ek == 1 {
		e = c
		f = y
		g = q
		h = 5
		goto a
	}
	bn = au
	goto bn
bo:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(be)))
	dR = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = dR
	bg = dQ
	goto bp
bB:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = N
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = as
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	au = 0
	goto g
bq:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bh = dY
	goto br
bs:
	d0 = *(*int32)(unsafe.Add(a, _consts[53]))
	L = d0
	goto bt
bu:
	if L != 0 {
		O = L
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[54]))
	if !(0 <= aq) {
		as = aq
		N = 0
		goto bv
	}
	bi = aq & 16777215
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if bi < d2 {
		goto bC
	}
	ar = 0
bD:
	*(*int32)(unsafe.Add(a, _consts[53])) = ar
	au = ar
	goto g
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[1])))
	ar = d3
	goto bD
bw:
	m.StepsLeft = b - 1
	d5 = Fn3583(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bB
	}
	at = d5
	goto bx
by:
	if at < 0 {
		O = N
		goto f
	}
	bk = at & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if d8 <= bk {
		O = 0
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[1])))
	bl = d9
	goto bz
bA:
	au = O
	goto g
ad:
	m.StepsLeft = b - 1
	em = Fn5905(m, q, P)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		e = c
		f = P
		g = q
		h = 6
		goto a
	}
	Q = em
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	ax = Q
	U = q
	goto h
ag:
	S = R
	goto ah
ai:
	av = 0
	er = m.G1
	if er == 2 {
		goto bE
	}
	T = S
	bp = av
bF:
	ey = m.G1
	if ey == 2 {
		goto bG
	}
	bq = av
bH:
	eF = m.G1
	if eF == 0 {
		goto bI
	}
	o = bp
	bs = av
bJ:
	eG = m.G1
	if eG == 0 {
		goto bK
	}
bL:
	eI = m.G1
	bt = 0
	if base.B2i32(eI == bt)|base.B2i32(bq == bt) != 0 {
		goto bM
	}
	aw = o
bN:
	eL = m.G1
	if eL == 0 {
		goto bO
	}
bP:
	bu = aw
bQ:
	eM = m.G1
	if eM == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		e = c
		f = S
		g = z
		h = 7
		goto a
	}
	bx = bw
	goto aj
bE:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	ex = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	T = ew
	bp = ex
	goto bF
bS:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = o
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	bw = 0
	goto k
bG:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bq = eE
	goto bH
bI:
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	o = br
	bs = base.B2i32(br == 0)
	goto bJ
bK:
	if bs != 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if eH&31 == 5 {
		bu = o
		goto bQ
	}
l:
	goto bL
bM:
	m.StepsLeft = b - 1
	eJ = Fn6063(m, o, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bS
	}
	aw = eJ
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(T))) = aw
	goto bP
bR:
	bw = bu
	goto k
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(c+72)))
	ay = base.B2i32(eY == 0)
	goto al
am:
	if ay == 0 {
		goto bT
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bA = base.B2i32(bz&16 == 0)
	if bz&16 == 0 {
		s = by
		bN = bA
		goto ar
	}
	bB = by
	bC = bA
bU:
	e1 = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	j = e1
	az = bC
	goto an
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = e0
	bC = U
	goto bU
ao:
	m.StepsLeft = b - 1
	Fn5015(m, c, j)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = c
		f = j
		g = az
		h = 8
		goto a
	}
	goto ap
aq:
	bD = *(*int32)(unsafe.Add(a, uint32(c+100)))
	r = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bD-r < j {
		b0 = c
		b1 = j
		b2 = r
		goto aQ
	}
	bE = c + 92
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aA < j {
		goto bV
	}
	bH = r
	bI = aA
bW:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = j + bH
	bJ = bI - j
	*(*int32)(unsafe.Add(a, uint32(bE))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = bK + 16
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if e6&32 != 0 {
		goto bX
	}
	V = bL
bY:
	if j == 0 {
		aB = c
		aC = j
		aD = V
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c+88)))
	bM = bJ + e8
	base.MemoryCopy(m, bM, V, j)
	aB = bM
	aC = j
	aD = V
	goto i
bV:
	if r != 0 {
		goto bZ
	}
b0:
	e5 = *(*int32)(unsafe.Add(a, uint32(c+100)))
	bG = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bH = bG
	bI = e5 - bG
	goto bW
bZ:
	bF = *(*int32)(unsafe.Add(a, uint32(c+88)))
	base.MemoryCopy(m, bD+bF-r, bF+aA, r)
	goto b0
bX:
	e7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	V = e7
	goto bY
as:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	bO = s + 16
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fa&32 != 0 {
		goto b1
	}
	bP = bO
b2:
	fc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	W = fc
	X = bP
	goto at
b1:
	fb = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = fb
	goto b2
au:
	m.StepsLeft = b - 1
	Fn5020(m, X, W, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		e = c
		f = W
		g = X
		h = 9
		goto a
	}
	goto av
aw:
	bQ = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bQ
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = fg
	goto ax
ay:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
az:
	m.StepsLeft = b - 1
	Fn4072(m, t)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = t
		f = A
		g = B
		h = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fm = *(*int32)(unsafe.Add(a, _consts[52]))
	Y = fm
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3962(m, Y, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = Y
		f = aE
		g = aF
		h = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aH = 0
	fr = m.G1
	if fr == 2 {
		goto b3
	}
	bU = aH
	bV = aH
b4:
	fy = m.G1
	if fy == 2 {
		goto b5
	}
	bW = aH
b6:
	fF = m.G1
	if fF == 0 {
		goto b7
	}
	aJ = bU
	aK = bV
b8:
	fH = m.G1
	bY = 0
	if base.B2i32(fH == bY)|base.B2i32(bW == bY) != 0 {
		goto b9
	}
ca:
	fJ = m.G1
	if fJ == 0 {
		goto cb
	}
m:
	fT = m.G1
	if fT == 1 {
		e = aG
		f = Z
		g = aa
		h = 12
		goto a
	}
	goto aK
b3:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bT)))
	fx = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = fx
	bV = fw
	goto b4
cc:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aJ
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	goto m
b5:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bW = fE
	goto b6
b7:
	fG = m.G0
	aI = fG - 16
	m.G0 = aI
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bX
	aJ = bX
	aK = aI
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn8056(m, aJ)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto cc
	}
	goto ca
cb:
	m.G0 = aK + 16
	goto m
aL:
	fV = *(*int32)(unsafe.Add(a, _consts[52]))
	ab = fV
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = ab
		f = Z
		g = aa
		h = 13
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	f0 = *(*int32)(unsafe.Add(a, _consts[52]))
	aL = f0
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3962(m, aL, 16900476, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = aL
		f = b1
		g = b2
		h = 14
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dc, dd, de, df, dg, z, dh, di, dj, dk, dl, dm, dn, A, F int32
	var c, bT, bU, aR, bV, do, dp, dq, dr, ds, dt, du, f, dv, dw, bW int32
	var ag, ah, t, dx, dy, aS, L, bX, bY, N, ai, d, aT, O, dz, dA int32
	var bZ, dB, dC, b0, g, dD, aU, dE, aV, aj, b1, aW, P, aX, dF, b2 int32
	var dG, dH, dI, dJ, dK, dL, dM, w, dN, dO, dP, dQ, dR, dS, dT, b3 int32
	var dU, b4, dV, dW, dX, b5, dY, dZ, b6, b7, d0, d1, d2, d3, d4, d5 int32
	var b8, d6, d7, d8, d9, ea, b9, ca, eb, h, ec, ed, Q, cb, ee, ef int32
	var eg, aY, eh, cc, ei, ak, ej, ek, cd, x, aZ, a0, el, em, en, ce int32
	var y, a1, eo, R, ep, eq, er, es, cf, et, eu, cg, al, ch, ci, cj int32
	var am, an, S, ev, ao, ew, ex, ey, ez, eA, ap, eB, eC, eD, eE, B int32
	var ck, cl, cm, eF, eG, eH, eI, eJ, eK, eL, aq, eM, a2, ar, T, a3 int32
	var eN, cn, co, a4, as, eO, cp, a5, eP, cq, eQ, eR, a6, eS, eT, cr int32
	var eU, cs, ct, cu, at, eV, eW, U, eX, eY, cv, eZ, a7, e0, a8, e1 int32
	var e2, a9, ba, bb, bc, e3, e4, e5, e6, e7, e8, au, e9, fa, fb, fc int32
	var fd, cw, fe, ff, bd, cx, fg, cy, cz, e, C, i, s, fh, be, V int32
	var fi, cA, fj, fk, fl, G, av, bf, D, aw, fm, cB, fn, W, fo, fp int32
	var fq, bg, fr, cC, bh, fs, ax, ft, bi, fu, fv, fw, fx, fy, ay, fz int32
	var fA, fB, fC, j, bj, bk, cD, fD, fE, fF, fG, fH, fI, fJ, X, fK int32
	var Y, fL, fM, az, aA, cE, cF, fN, cG, fO, fP, fQ, cH, H, fR, fS int32
	var fT, cI, fU, bl, fV, I, Z, fW, fX, fY, cJ, cK, fZ, f0, bm, f1 int32
	var f2, f3, aB, aC, aD, f4, f5, f6, f7, f8, f9, aE, ga, gb, gc, cL int32
	var gd, cM, bn, aF, ge, gf, gg, gh, gi, gj, bo, gk, gl, gm, u, v int32
	var bp, gn, gp, gq, gr, gs, gt, gu, aG, cN, gv, cO, gw, gx, cP, bq int32
	var cQ, gy, cR, gz, br, cS, cT, gA, aH, cU, cV, bs, bt, gB, cW, gC int32
	var gD, bu, gE, cX, cY, aI, gF, gG, gH, aJ, aK, gI, cZ, gJ, gK, c0 int32
	var c1, c2, gL, gM, bv, gN, gO, gP, bw, bx, by, bz, gQ, gR, gS, gT int32
	var gU, gV, bA, gW, gX, gY, bB, gZ, bC, g0, aa, aL, aM, aN, aO, aP int32
	var g1, c3, g2, g3, ab, ac, J, ad, ae, af, g4, g5, g6, c4, bD, bE int32
	var bF, bG, bH, g7, g8, aQ, g9, ha, hb, bI, bJ, bK, bL, bM, bN, hc int32
	var bO, hd, he, hf, hg, hh, c5, hi, hj, c6, c7, hk, hl, hm, hn, ho int32
	var hp, hq, c8, hr, hs, bP, c9, bQ, bR, ht, da, hu, hv, hw, hx, hy int32
	var hz, hA, hB, db, hC, hD, hE, hF, hG, hH, bS, hI, hJ, hK, k, l int32
	var n, o, p, q, r, hL, hM, hN, hO, hP, hQ, E, hR, hS, hT int32
	_ = eq
	K = 0
	dc = m.G1
	if dc == 2 {
		goto r
	}
	A = l0
	F = l1
	c = l2
	bT = K
	bU = K
	aR = K
	bV = K
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	f = K
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	ag = bT
	ah = bU
	t = bV
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	N = A
	ai = F
	d = ag
	aT = ah
	O = aR
y:
	dz = m.G1
	if dz|ai == 0 {
		g = N >> 1
		goto z
	}
	dA = m.G1
	bZ = 0
	if base.B2i32(dA == bZ)|base.B2i32(f == bZ) != 0 {
		goto A
	}
	b0 = ai
B:
	g = b0
z:
	dD = m.G1
	if dD != 0 {
		goto C
	}
	aU = d & -3
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aW = aU
	P = aT
	aX = O
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	h = aW
H:
	ec = m.G1
	ed = m.G1
	if ed != 0 {
		goto I
	}
	Q = base.B2i32(h != 2)
J:
	if Q != 0 {
		goto K
	}
	cb = 1
L:
	if cb != 0 {
		goto M
	}
	cc = P
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	x = d
	aZ = cc
	a0 = Q
P:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	y = aZ
	a1 = a0
T:
	eo = m.G1
	if eo == 0 {
		goto U
	}
	R = a1
V:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	es = m.G1
	if es == 0 {
		goto Y
	}
	ci = x
	cj = y
Z:
	am = ci
	an = cj
	S = R
k:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	cy = am
	cz = an
ad:
	e = h
	C = cy
	i = cz
	s = S
b:
	fh = m.G1
	if fh == 0 {
		goto ae
	}
	V = C
af:
	fi = m.G1
	if V != 0 {
		goto ag
	}
	cA = 1
ah:
	if cA != 0 {
		goto ai
	}
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	bf = g
	D = c
	aw = V
al:
	fm = m.G1
	if fm == 0 {
		goto am
	}
	W = bf
an:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	bg = aw
ap:
	fr = m.G1
	if fr == 0 {
		bn = W
		aF = bg
		goto aq
	}
	cC = W
	bh = bg
ar:
	fs = m.G1
	if fs != 0 {
		goto as
	}
	ax = t + 20
at:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
	cM = bh
av:
	bn = ax
	aF = cM
aq:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	bC = e
ax:
	g0 = m.G1
	if g0 == 0 {
		goto ay
	}
	aa = bC
	aL = bn
	aM = D
	aN = aF
	aO = i
	aP = s
l:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	g3 = m.G1
	if g3 == 0 {
		goto aB
	}
	ab = aa
	ac = aL
	J = aM
	ad = aN
	ae = aO
	af = aP
d:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	g6 = m.G1
	if g6 == 0 {
		goto aE
	}
	c4 = ab
	bD = ac
	bE = J
	bF = ad
	bG = ae
	bH = af
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aG
	}
	aQ = c4
aH:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	hb = m.G1
	if hb == 0 {
		goto aK
	}
	bI = aQ
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
aN:
	hG = m.G1
	if hG == 0 {
		goto aO
	}
	bS = bI
aP:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 14) != 0 {
		goto aQ
	}
aR:
	hK = m.G1
	if hK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 28
	dg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	di = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = dh
	F = dn
	c = di
	bT = dj
	bU = dk
	aR = dl
	bV = dm
	goto s
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = r
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto u
v:
	dw = m.G0
	bW = dw - 32
	m.G0 = bW
	ag = base.B2i32(A <= 0)
	ah = 1
	t = bW
	goto w
x:
	if ag != 0 {
		aa = A
		aL = F
		aM = c
		aN = ag
		aO = ah
		aP = aR
		goto l
	}
	if A != 1 {
		goto aT
	}
	aS = 2
	L = ah
aU:
	bX = base.B2i32(L == 0)
	if L == 0 {
		aa = A
		aL = F
		aM = c
		aN = aS
		aO = L
		aP = bX
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	N = bY
	ai = base.B2i32(bY&1 == 0)
	d = aS
	aT = L
	O = bX
	goto y
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aS = dy
	L = base.B2i32(A == 2)
	goto aU
A:
	m.StepsLeft = b - 1
	dB = Fn5870(m, N)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = N
		l = ai
		n = c
		o = d
		p = aT
		q = O
		r = 0
		goto a
	}
	b0 = dB
	goto B
C:
	aU = N
	goto D
E:
	if aU == 0 {
		goto aV
	}
	aV = 1
	if d&aV != 0 {
		goto aW
	}
	aj = 6
	b1 = base.B2i32(d == aj)
	if d == aj {
		e = aj
		C = d
		i = aV
		s = b1
		goto b
	}
	aW = aj
	P = aV
	aX = b1
	goto F
aV:
	e = d
	C = d
	i = 0
	s = O
	goto b
aW:
	e = d
	C = d
	i = d >> 1
	s = O
	goto b
G:
	b2 = 0
	dG = m.G1
	if dG == 2 {
		goto aX
	}
	w = d
aY:
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	b3 = b2
a0:
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	b4 = base.B2i32(w == 0)
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
a4:
	dX = m.G1
	b5 = 0
	if base.B2i32(dX == b5)|base.B2i32(b3 == b5) != 0 {
		goto a5
	}
	b6 = w
a6:
	b7 = b6
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ca = 1
	eb = m.G1
	if eb == ca {
		k = aW
		l = g
		n = c
		o = d
		p = P
		q = aX
		r = ca
		goto a
	}
	h = b9
	goto H
aX:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	w = dM
	goto aY
a9:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + b8
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + b8
	b9 = 0
	goto m
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = dT
	goto a0
a1:
	b4 = b2
	goto a2
a3:
	if b4 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if dW&31 == 5 {
		b7 = w
		goto a7
	}
n:
	goto a4
a5:
	m.StepsLeft = b - 1
	dY = Fn6065(m, w, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a9
	}
	b6 = dY
	goto a6
a8:
	b9 = b7
	goto m
I:
	Q = aX
	goto J
K:
	cb = ec
	goto L
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 2) != 0 {
		goto ba
	}
	aY = P
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
	cc = aY
	goto N
ba:
	m.StepsLeft = b - 1
	ef = Fn5870(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = h
		l = g
		n = c
		o = d
		p = P
		q = Q
		r = 2
		goto a
	}
	aY = ef
	goto bb
bc:
	e = d
	C = d
	i = aY
	s = Q
	goto b
O:
	ak = g - 1
	ej = base.B2i32(3 < uint32(ak))
	if 3 < uint32(ak) {
		goto bd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[55])))
	cd = ek
be:
	x = cd
	aZ = ak
	a0 = ej
	goto P
bd:
	cd = 256
	goto be
Q:
	m.StepsLeft = b - 1
	Fn7533(m, h)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = h
		l = g
		n = c
		o = x
		p = aZ
		q = a0
		r = 3
		goto a
	}
	goto R
S:
	ce = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = ce
	a1 = base.B2i32(ce <= x)
	goto T
U:
	if a1 != 0 {
		R = x + 1
		goto V
	}
	am = x
	an = y
	S = y
	goto k
W:
	m.StepsLeft = b - 1
	eq = Fn7497(m, h, R)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = h
		l = g
		n = c
		o = x
		p = y
		q = R
		r = 4
		goto a
	}
	goto X
Y:
	cf = h + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if et&32 != 0 {
		goto bf
	}
	cg = cf
bg:
	al = x - y
	if al == 0 {
		am = al
		an = y
		S = R
		goto k
	}
	ch = cg + y
	base.MemoryFill(m, ch, int32(0), al)
	ci = al
	cj = ch
	goto Z
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eu
	goto bg
aa:
	ao = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	B = h
	ck = ao
	cl = ao
	cm = ao
bi:
	eF = m.G1
	if eF == 2 {
		goto bj
	}
	aq = ao
bk:
	eM = m.G1
	if eM == 0 {
		goto bl
	}
	ar = ck
	T = cl
	a3 = cm
bm:
	eN = m.G1
	if eN == 0 {
		goto bn
	}
	a4 = ar
	as = a3
bo:
	eO = m.G1
	if as != 0 {
		goto bp
	}
	cp = 1
bq:
	a5 = 0
	eP = m.G1
	if base.B2i32(eP == a5)|base.B2i32(aq == a5) != 0 {
		goto br
	}
	cq = a5
bs:
	if cq != 0 {
		goto bt
	}
	a6 = a4
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	cs = a6
	ct = as
bw:
	cu = cs
	at = ct
bx:
	eV = m.G1
	if eV == 0 {
		goto by
	}
	U = cu
bz:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aq == 1) != 0 {
		goto bA
	}
	a7 = T
bB:
	e0 = m.G1
	if e0 != 0 {
		goto bC
	}
	a8 = a7 - U
bD:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aq == 2) != 0 {
		goto bE
	}
e:
	fc = m.G1
	if fc == 1 {
		k = h
		l = g
		n = c
		o = am
		p = an
		q = S
		r = 5
		goto a
	}
	goto ab
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = eB
	ck = eE
	cl = eC
	cm = eD
	goto bi
f:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bc
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	goto e
bj:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aq = eL
	goto bk
bl:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2&8192 != 0 {
		goto e
	}
	ar = a2
	T = base.B2i32(uint32(a2&532676608) < 12582912)
	a3 = 1
	goto bm
bn:
	if T != 0 {
		cu = ar
		at = a3
		goto bx
	}
	cn = 127
	co = int32(uint32(ar)>>22) & cn
	a4 = co
	as = base.B2i32(co != cn)
	goto bo
bp:
	cp = eO
	goto bq
br:
	cq = cp
	goto bs
bt:
	m.StepsLeft = b - 1
	eQ = Fn3537(m, B)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a9 = a4
		ba = T
		bb = as
		bc = 0
		goto f
	}
	a6 = eQ
	goto bu
bv:
	m.StepsLeft = b - 1
	eT = Fn3544(m, a6)
	a = m.M
	b = m.StepsLeft
	cr = eT + 12
	eU = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = eU
	goto bw
by:
	eW = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = eW
	goto bz
bA:
	m.StepsLeft = b - 1
	eY = Fn7492(m, B)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eZ = m.G1
	if eZ == cv {
		a9 = U
		ba = T
		bb = at
		bc = cv
		goto f
	}
	a7 = eY
	goto bB
bC:
	a8 = a7
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn7490(m, B, U, a8, at)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		a9 = U
		ba = a8
		bb = at
		bc = 2
		goto f
	}
	goto e
ac:
	cw = h + 16
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fe&32 != 0 {
		goto bF
	}
	bd = cw
bG:
	cx = bd + S - 1
	fg = 17
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(fg)
	cy = cx
	cz = bd
	goto ad
bF:
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	bd = ff
	goto bG
ae:
	if c == 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	if c&3 != 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&2048 != 0 {
		ab = e
		ac = g
		J = c
		ad = be
		ae = i
		af = s
		goto d
	}
	V = base.B2i32(be&16415 != 16389)
	goto af
ag:
	cA = fi
	goto ah
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto bH
	}
bI:
	goto aj
bH:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = e
		l = g
		n = c
		o = V
		p = i
		q = s
		r = 6
		goto a
	}
	goto bI
ak:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		c4 = e
		bD = g
		bE = G
		bF = V
		bG = i
		bH = s
		goto aF
	}
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 0 {
		bI = e
		bJ = g
		bK = G
		bL = av
		bM = i
		bN = s
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 2987
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 8
	bf = base.B2i32(e == 0)
	D = G
	aw = av
	goto al
am:
	if bf != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	fn = base.B2i32(cB&31 == 5)
	if cB&31 == 5 {
		cC = fn
		bh = aw
		goto ar
	}
o:
	W = t + 8
	goto an
ao:
	m.StepsLeft = b - 1
	fp = Fn8071(m, D, 2987, W, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = e
		l = W
		n = D
		o = aw
		p = i
		q = s
		r = 7
		goto a
	}
	bg = fp
	goto ap
as:
	ax = cC
	goto at
au:
	bi = 0
	fu = m.G1
	if fu == 2 {
		goto bJ
	}
	j = e
	bj = 2986
	bk = ax
	cD = bi
bK:
	fD = m.G1
	if fD == 2 {
		goto bL
	}
	X = bi
bM:
	fK = m.G1
	if fK != 0 {
		goto bN
	}
	Y = base.B2i32(j == 0)
bO:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bP
	}
	if Y != 0 {
		I = j
		Z = Y
		goto g
	}
	if j&3 != 0 {
		I = j
		Z = Y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az&2048 != 0 {
		I = j
		Z = az
		goto g
	}
	aA = az
	cE = base.B2i32(az&16415 != 16389)
bQ:
	if cE != 0 {
		goto bR
	}
	cF = 1
bS:
	if cF != 0 {
		goto bT
	}
	H = aA
bU:
	fR = m.G1
	if fR == 0 {
		goto bV
	}
bW:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(X == 1) != 0 {
		goto bX
	}
	bl = j
bY:
	fV = m.G1
	if fV == 0 {
		goto bZ
	}
	I = bl
	Z = H
g:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(X == 2) != 0 {
		goto b0
	}
b1:
	fY = m.G1
	if fY == 0 {
		goto b2
	}
	cJ = I
	cK = Z
b3:
	fZ = m.G1
	if fZ == 0 {
		goto b4
	}
	bm = cJ
b5:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(X == 3) != 0 {
		goto b6
	}
b7:
	f3 = m.G1
	if f3 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gd = m.G1
	if gd == 1 {
		k = e
		l = ax
		n = D
		o = bh
		p = i
		q = s
		r = 8
		goto a
	}
	cM = cL
	goto av
bJ:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	j = fz
	bj = fA
	bk = fB
	cD = fC
	goto bK
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = aD
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cL = 0
	goto p
bL:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	X = fJ
	goto bM
bN:
	Y = cD
	goto bO
bP:
	aA = Y
	cE = bi
	goto bQ
bR:
	cF = fL
	goto bS
bT:
	fN = m.G1
	cG = 0
	if base.B2i32(fN == cG)|base.B2i32(X == cG) != 0 {
		goto b9
	}
ca:
	fP = m.G1
	if fP != 0 {
		goto cb
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = fQ
cc:
	H = cH
	goto bU
b9:
	m.StepsLeft = b - 1
	Fn7533(m, j)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aB = j
		aC = aA
		aD = 0
		goto c
	}
	goto ca
cb:
	cH = aA
	goto cc
bV:
	if H&524288 != 0 {
		cJ = j
		cK = H
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H | 524288
	goto bW
bX:
	m.StepsLeft = b - 1
	fT = Fn4119(m, bj, bk, 2980, j)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fU = m.G1
	if fU == cI {
		aB = j
		aC = H
		aD = cI
		goto c
	}
	bl = fT
	goto bY
bZ:
	cL = bl
	goto p
b0:
	m.StepsLeft = b - 1
	Fn4072(m, I)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aB = I
		aC = Z
		aD = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	f0 = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = f0
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn3962(m, bm, 16860180, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		aB = bm
		aC = cK
		aD = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gf = m.G1
	if gf == 2 {
		goto cd
	}
	u = aF
	v = e
	bp = D
ce:
	gn = m.G1
	if gn == 2 {
		goto cf
	}
	aG = 0
cg:
	cN = 0
	gv = m.G1
	if gv != 0 {
		goto ch
	}
	cO = base.B2i32(u < cN)
ci:
	gw = m.G1
	if gw == 0 {
		goto cj
	}
	bs = v
	bt = bp
ck:
	gB = m.G1
	cW = 0
	if base.B2i32(gB == cW)|base.B2i32(aG == cW) != 0 {
		goto cl
	}
	bu = u
cm:
	gE = m.G1
	if gE == 0 {
		goto cn
	}
	cX = bu
	cY = bs
	aI = bt
co:
	gF = m.G1
	if gF == 0 {
		goto cp
	}
	aJ = cX
	aK = cY
cq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aG == 1) != 0 {
		goto cr
	}
cs:
	gK = m.G1
	if gK == 0 {
		goto ct
	}
	c0 = aJ
	c1 = aK
	c2 = aI
cu:
	gL = m.G1
	if gL == 0 {
		goto cv
	}
	bv = c0
cw:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(aG == 2) != 0 {
		goto cx
	}
cy:
	gP = m.G1
	if gP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		k = e
		l = bn
		n = D
		o = aF
		p = i
		q = s
		r = 9
		goto a
	}
	bC = bB
	goto ax
cd:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)))
	gl = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	u = gk
	v = gl
	bp = gm
	goto ce
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	bB = 0
	goto h
cf:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	aG = gu
	goto cg
ch:
	cO = cN
	goto ci
cj:
	if cO != 0 {
		cX = u
		cY = v
		aI = bp
		goto co
	}
	gx = base.B2i32(v == 0)
	if v == 0 {
		aH = gx
		goto j
	}
	cP = v & 3
	if cP != 0 {
		aH = cP
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq&31 != 5 {
		aH = bq
		goto j
	}
	cQ = v + 16
	if bq&8192 != 0 {
		goto cA
	}
	cR = cQ
cB:
	gz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	br = cR + gz - 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	cT = base.B2i32(cS != 17)
	if cS != 17 {
		c0 = u
		c1 = br
		c2 = cT
		goto cu
	}
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(gA)
	aH = cT
j:
	cU = base.B2i32(1073741823 < uint32(u))
	if cU == 0 {
		goto cC
	}
	bs = cU
	bt = aH
	goto ck
cA:
	gy = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = gy
	goto cB
cC:
	cV = 1
	bB = u<<(uint(cV)%32) | cV
	goto h
cl:
	m.StepsLeft = b - 1
	gC = Fn3238(m, u)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		bw = u
		bx = bs
		by = bt
		bz = 0
		goto i
	}
	bu = gC
	goto cm
cn:
	bB = bu
	goto h
cp:
	gG = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	gH = *(*int32)(unsafe.Add(a, _consts[56]))
	aJ = gH
	aK = gG
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4067(m, 16857934, aJ, aK)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gJ = m.G1
	if gJ == cZ {
		bw = aJ
		bx = aK
		by = aI
		bz = cZ
		goto i
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	gM = *(*int32)(unsafe.Add(a, _consts[2]))
	bv = gM
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn3962(m, bv, 16859892, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bw = bv
		bx = c1
		by = c2
		bz = 2
		goto i
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.G0 = t + 32
	m.StepsLeft = b
	return bC
az:
	c3 = 1
	m.StepsLeft = b - 1
	Fn8570(m, aa, c3, 2)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == c3 {
		k = aa
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn4072(m, J)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = ab
		l = ac
		n = J
		o = ad
		p = ae
		q = af
		r = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	g8 = *(*int32)(unsafe.Add(a, _consts[52]))
	aQ = g8
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3962(m, aQ, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		k = aQ
		l = bD
		n = bE
		o = bF
		p = bG
		q = bH
		r = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bO = 0
	hd = m.G1
	if hd == 2 {
		goto cD
	}
	c6 = bO
	c7 = bO
cE:
	hk = m.G1
	if hk == 2 {
		goto cF
	}
	c8 = bO
cG:
	hr = m.G1
	if hr == 0 {
		goto cH
	}
	bQ = c6
	bR = c7
cI:
	ht = m.G1
	da = 0
	if base.B2i32(ht == da)|base.B2i32(c8 == da) != 0 {
		goto cJ
	}
cK:
	hv = m.G1
	if hv == 0 {
		goto cL
	}
q:
	hF = m.G1
	if hF == 1 {
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 13
		goto a
	}
	goto aN
cD:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(c5)))
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = hj
	c7 = hi
	goto cE
cM:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bR
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bQ
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	goto q
cF:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	c8 = hq
	goto cG
cH:
	hs = m.G0
	bP = hs - 16
	m.G0 = bP
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = c9
	bQ = c9
	bR = bP
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn8056(m, bQ)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto cM
	}
	goto cK
cL:
	m.G0 = bR + 16
	goto q
aO:
	hH = *(*int32)(unsafe.Add(a, _consts[52]))
	bS = hH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3962(m, bS, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = bS
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 14
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dQ, dR, dS, dT, dU, z, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, f, i, j, ba, cd, bb, ce, bc, bd, Y, d5, d6, d7, d8, d9 int32
	var ea, eb, g, ec, ed, cf, be, d, ee, cg, ef, eg, ch, bf, ci, eh int32
	var ei, aq, ar, Z, aa, ej, bg, ek, cj, bh, el, em, en, eo, ep, ck int32
	var eq, er, L, cl, es, et, eu, ev, ew, ex, ey, bi, ez, cm, as, cn int32
	var eA, at, eB, co, eC, eD, bj, eE, ab, cp, eF, eG, bk, eH, eI, cq int32
	var eJ, cr, eK, cs, ct, cu, eL, eM, eN, eO, eP, eQ, cv, eR, eS, eT int32
	var bl, eU, cw, H, E, eV, cx, bm, eW, bn, bo, eX, ac, c, h, N int32
	var eY, cy, eZ, cz, e0, e1, e2, e3, e4, e5, e6, cA, e7, e8, e9, fa int32
	var fb, fc, fd, cB, fe, ff, au, fg, cC, fh, fi, bp, fj, fk, fl, fm int32
	var fn, fo, cD, fp, fq, fr, fs, ft, cE, cF, fu, bq, fv, br, fw, bs int32
	var fx, fy, fz, fA, fB, cG, fC, fD, O, cH, fE, fF, fG, fH, fI, fJ int32
	var fK, bt, fL, cI, av, cJ, fM, aw, fN, cK, fO, fP, bu, fQ, ad, cL int32
	var fR, fS, bv, fT, fU, cM, fV, cN, fW, cO, cP, cQ, fX, fY, fZ, f0 int32
	var f1, f2, cR, f3, f4, f5, bw, f6, cS, C, f7, f8, ax, f9, ga, gb int32
	var bx, gc, ay, gd, cT, ge, az, aA, gf, gg, gh, cU, cV, A, gi, y int32
	var gj, gk, gl, gm, v, ae, gn, cW, gp, cX, gq, gr, gs, gt, gu, cY int32
	var gv, gw, w, cZ, gx, gy, gz, gA, gB, gC, gD, I, gE, af, gF, by int32
	var aB, gG, c0, bz, gH, c1, gI, gJ, ag, gK, aC, gL, c2, gM, gN, ah int32
	var gO, gP, gQ, bA, gR, gS, aD, gT, gU, gV, bB, bC, gW, gX, gY, gZ int32
	var bD, g0, g1, g2, P, Q, R, g3, g4, g5, g6, g7, g8, c3, g9, ha int32
	var hb, c4, hc, D, hd, bE, J, he, c5, aE, bF, hf, c6, hg, hh, hi int32
	var hj, hk, c7, hl, hm, x, c8, hn, ho, hp, hq, hr, hs, ht, K, hu int32
	var ai, hv, bG, aF, hw, c9, bH, hx, da, hy, hz, aj, hA, aG, hB, db int32
	var hC, hD, ak, hE, hF, hG, bI, hH, hI, aH, hJ, hK, hL, bJ, bK, hM int32
	var hN, hO, hP, bL, hQ, hR, hS, S, T, U, hT, hU, hV, hW, hX, hY int32
	var dc, hZ, h0, h1, dd, h2, de, aI, aJ, F, h3, df, bM, V, h4, aK int32
	var h5, dg, aL, h6, dh, h7, h8, di, h9, aM, al, ia, ib, ic, dj, id int32
	var bN, dk, dl, bO, ie, aN, ig, bP, ih, ii, ij, ik, il, W, im, in int32
	var io, ip, iq, ir, bQ, bR, bS, aO, dm, dn, is, it, iu, iv, iw, ix int32
	var iy, do, iz, iA, bT, dp, bU, bV, iB, dq, iC, iD, dr, iE, iF, iG int32
	var iH, iI, iJ, iK, X, iL, iM, iN, ds, iO, dt, bW, du, iP, bX, bY int32
	var bZ, iQ, iR, aP, iS, iT, iU, aQ, aR, aS, aT, iV, aU, iW, iX, iY int32
	var iZ, i0, aV, i1, i2, i3, i4, aW, b0, dv, b1, i5, i6, i7, i8, i9 int32
	var ja, jb, b2, jc, jd, dw, aX, je, dx, jf, jg, aY, jh, b3, ji, b4 int32
	var jj, jk, b5, b6, b7, jl, jm, dy, jn, jo, jp, dz, dA, dB, dC, jq int32
	var jr, js, jt, ju, jv, aZ, jw, jx, jy, dD, jz, dE, jA, jB, a0, jC int32
	var b8, jD, jE, jF, jG, jH, dF, jI, jJ, am, dG, jK, jL, jM, jN, jO int32
	var jP, jQ, b9, jR, jS, dH, an, dI, jT, jU, dJ, jV, jW, jX, jY, ca int32
	var jZ, dK, j0, j1, dL, dM, j2, j3, j4, j5, j6, j7, dN, j8, j9, ka int32
	var kb, kc, a1, a2, a3, ao, a4, a5, a6, a7, kd, ke, kf, k, l, n int32
	var o, p, q, r, s, t, kg, kh, ki, kj, kk, kl, B, km, kn, ko int32
	var kp, e, kq, dO, ap, cb, dP, cc, a8, a9, u int64
	_ = jm
	G = 0
	dQ = m.G1
	if dQ == 2 {
		goto t
	}
	f = l0
	i = l1
	j = l2
	ba = l3
	cd = G
	bb = G
	ce = G
	bc = G
	bd = G
	Y = G
	e = 0
u:
	d5 = m.G1
	if d5 == 2 {
		goto v
	}
	g = G
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	be = cd
	d = ce
y:
	ee = m.G1
	if ee == 0 {
		goto z
	}
	aq = be
	ar = bb
	Z = bc
	aa = bd
A:
	ej = m.G1
	if ej == 0 {
		goto B
	}
	bg = aq
C:
	ek = m.G1
	cj = 0
	if base.B2i32(ek == cj)|base.B2i32(g == cj) != 0 {
		goto D
	}
	cw = ar
E:
	H = bg
	E = cw
F:
	eV = m.G1
	if eV == 0 {
		goto G
	}
	ac = H
	c = Z
	h = aa
	N = Y
H:
	eY = m.G1
	if ac != 0 {
		goto I
	}
	cy = 1
J:
	if cy != 0 {
		goto K
	}
	br = ac
L:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	cS = br
N:
	C = cS
O:
	f7 = m.G1
	if f7 == 0 {
		goto P
	}
	ax = E
Q:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	bx = ax
S:
	gc = m.G1
	if gc != 0 {
		goto T
	}
	ay = base.B2i32(bx != 2)
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	az = ay
	aA = N
W:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	cU = az
Y:
	cV = cU
	A = aA
Z:
	gi = m.G1
	if gi != 0 {
		goto aa
	}
	y = d + 36
ab:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	gl = m.G1
	if gl == 0 {
		goto ae
	}
	v = f
	ae = i
af:
	gn = m.G1
	if ae != 0 {
		goto ag
	}
	cW = 1
ah:
	if cW == 0 {
		aI = ae
		aJ = j
		F = C
		goto d
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	D = C
aj:
	hd = m.G1
	if hd == 0 {
		goto ak
	}
	aE = ae
	bF = j
al:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	de = aE
an:
	aI = de
	aJ = bF
	F = D
d:
	h3 = m.G1
	if h3 == 0 {
		goto ao
	}
	bM = aI
	V = aJ
ap:
	h4 = m.G1
	if h4 == 0 {
		goto aq
	}
	aK = bM
ar:
	h5 = m.G1
	if h5 == 0 {
		goto as
	}
	aL = aK
at:
	h6 = m.G1
	if h6|aL == 0 {
		goto au
	}
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	dO = e
aw:
	di = aL
	ap = dO
ax:
	h9 = m.G1
	if h9 == 0 {
		goto ay
	}
	aM = di
	al = V
az:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
	dj = aM
aB:
	id = m.G1
	if id == 0 {
		goto aC
	}
	dk = dj
aD:
	dl = dk
	bO = al
	cb = ap
aE:
	ie = m.G1
	if ie == 0 {
		goto aF
	}
	aN = dl
aG:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 10) != 0 {
		goto aH
	}
	dt = aN
aI:
	bW = dt
	du = bO
	dP = cb
aJ:
	iP = m.G1
	if iP == 0 {
		goto aK
	}
	bX = bW
	bY = du
	bZ = F
	cc = dP
aL:
	iQ = m.G1
	if iQ == 0 {
		goto aM
	}
	aP = v
aN:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 11) != 0 {
		goto aO
	}
aP:
	iU = m.G1
	if iU == 0 {
		goto aQ
	}
	aQ = aP
	aR = bX
	aS = bY
	aT = bZ
	a8 = cc
aR:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 12) != 0 {
		goto aS
	}
	dE = aQ
aT:
	jA = m.G1
	if jA == 0 {
		goto aU
	}
	a0 = dE
aV:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 13) != 0 {
		goto aW
	}
aX:
	kc = m.G1
	if kc == 0 {
		goto aY
	}
	a1 = a0
	a2 = aR
	a3 = aS
	ao = aT
	a4 = y
	a5 = c
	a6 = h
	a7 = A
	a9 = a8
e:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(g == 14) != 0 {
		goto aZ
	}
a0:
	kf = m.G1
	if kf == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 48
	dU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	kp = *(*int64)(unsafe.Add(a, uint32(z)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = dV
	i = d4
	j = dW
	ba = dX
	cd = dY
	bb = dZ
	ce = d0
	bc = d1
	bd = d2
	Y = d3
	e = kp
	goto u
a:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = t
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = u
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 48
	m.StepsLeft = b
	return 0
v:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	g = eb
	goto w
x:
	ed = m.G0
	cf = ed - 48
	m.G0 = cf
	be = base.B2i32(0 < f)
	d = cf
	goto y
z:
	if be != 0 {
		cg = 2
		ef = *(*int32)(unsafe.Add(a, uint32(f<<(uint(cg)%32)+i-4)))
		eg = m.G0
		ch = 16
		bf = eg - ch
		m.G0 = bf
		ci = *(*int32)(unsafe.Add(a, _consts[8]))
		*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ci
		eh = *(*int32)(unsafe.Add(a, uint32(ci+8)))
		m.StepsLeft = b - 1
		ei = Fn8556(m, eh)
		a = m.M
		b = m.StepsLeft
		m.G0 = bf + ch
		aq = f
		ar = cg
		Z = ef
		aa = base.B2i32(ei == 0)
		goto A
	}
	a1 = f
	a2 = i
	a3 = j
	ao = f
	a4 = bb
	a5 = bc
	a6 = bd
	a7 = Y
	a9 = e
	goto e
B:
	if aa != 0 {
		H = aq
		E = ar
		goto F
	}
	bg = aq - 1
	goto C
D:
	bh = 0
	el = m.G1
	if el == 2 {
		goto a2
	}
	L = Z
	cl = bh
a3:
	es = m.G1
	if es == 2 {
		goto a4
	}
	bi = bh
a5:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	as = cl
	cn = bh
a7:
	eA = m.G1
	if eA == 0 {
		goto a8
	}
	at = as
a9:
	eB = m.G1
	co = 0
	if base.B2i32(eB == co)|base.B2i32(bi == co) != 0 {
		goto ba
	}
	bj = L
bb:
	eE = m.G1
	if eE == 0 {
		goto bc
	}
	ab = bj
	cp = at
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
	bk = cp
bf:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(bi == 1) != 0 {
		goto bg
	}
	cr = ab
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eU = m.G1
	if eU == 1 {
		k = f
		l = i
		n = j
		o = bg
		p = ar
		q = Z
		r = aa
		s = Y
		u = e
		t = 0
		goto a
	}
	cw = bl
	goto E
a2:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ck)))
	er = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	L = eq
	cl = er
	goto a3
k:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = cu
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ct
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	bl = 0
	goto f
a4:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bi = ey
	goto a5
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	as = cm
	cn = cm & 32768
	goto a7
a8:
	if cn != 0 {
		ab = L
		cp = as
		goto bd
	}
	at = int32(uint32(as)>>16) & 15
	goto a9
ba:
	m.StepsLeft = b - 1
	eC = Fn4714(m, L, at)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cs = L
		ct = at
		cu = 0
		goto k
	}
	bj = eC
	goto bb
bc:
	bl = bj
	goto f
be:
	eG = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bk = eG
	goto bf
bg:
	m.StepsLeft = b - 1
	eI = Fn4714(m, ab, bk)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eJ = m.G1
	if eJ == cq {
		cs = ab
		ct = bk
		cu = cq
		goto k
	}
	cr = eI
	goto bh
bi:
	bl = cr
	goto f
G:
	if uint32(H) < 2 {
		a1 = f
		a2 = i
		a3 = j
		ao = H
		a4 = E
		a5 = Z
		a6 = aa
		a7 = Y
		a9 = e
		goto e
	}
	cx = 2
	bm = base.B2i32(H == cx)
	if bm == 0 {
		goto bj
	}
	bn = cx
	bo = 1
bk:
	if bo == 0 {
		a1 = f
		a2 = i
		a3 = j
		ao = H
		a4 = E
		a5 = bn
		a6 = bo
		a7 = bm
		a9 = e
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ac = base.B2i32(E != 2)
	c = bn
	h = eX
	N = bm
	goto H
bj:
	eW = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bn = eW
	bo = base.B2i32(H == 3)
	goto bk
I:
	cy = eY
	goto J
K:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 1) != 0 {
		goto bl
	}
	bq = ac
bm:
	fv = m.G1
	if fv == 0 {
		C = bq
		goto O
	}
	br = bq
	goto L
bl:
	cz = 0
	e0 = m.G1
	if e0 == 2 {
		goto bn
	}
	cA = cz
bo:
	e7 = m.G1
	if e7 == 2 {
		goto bp
	}
	cB = cz
bq:
	fe = m.G1
	if fe == 0 {
		goto br
	}
	au = cA
bs:
	fg = m.G1
	cC = 0
	if base.B2i32(fg == cC)|base.B2i32(cB == cC) != 0 {
		goto bt
	}
	bp = au
bu:
	fj = m.G1
	if fj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cF = 1
	fu = m.G1
	if fu == cF {
		k = f
		l = i
		n = j
		o = ac
		p = E
		q = c
		r = h
		s = N
		u = e
		t = cF
		goto a
	}
	bq = cE
	goto bm
bn:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	cA = e6
	goto bo
bw:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + cD
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = au
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + cD
	cE = 0
	goto l
bp:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cB = fd
	goto bq
br:
	ff = *(*int32)(unsafe.Add(a, _consts[51]))
	au = ff
	goto bs
bt:
	m.StepsLeft = b - 1
	fh = Fn4432(m, au, 8, 40)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bw
	}
	bp = fh
	goto bu
bv:
	*(*int64)(unsafe.Add(a, uint32(bp+12))) = 2
	cE = bp
	goto l
M:
	bs = 0
	fx = m.G1
	if fx == 2 {
		goto bx
	}
	O = E
	cH = bs
by:
	fE = m.G1
	if fE == 2 {
		goto bz
	}
	bt = bs
bA:
	fL = m.G1
	if fL == 0 {
		goto bB
	}
	av = cH
	cJ = bs
bC:
	fM = m.G1
	if fM == 0 {
		goto bD
	}
	aw = av
bE:
	fN = m.G1
	cK = 0
	if base.B2i32(fN == cK)|base.B2i32(bt == cK) != 0 {
		goto bF
	}
	bu = O
bG:
	fQ = m.G1
	if fQ == 0 {
		goto bH
	}
	ad = bu
	cL = aw
bI:
	fR = m.G1
	if fR == 0 {
		goto bJ
	}
	bv = cL
bK:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(bt == 1) != 0 {
		goto bL
	}
	cN = ad
bM:
	fW = m.G1
	if fW == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f6 = m.G1
	if f6 == 1 {
		k = f
		l = i
		n = j
		o = br
		p = E
		q = c
		r = h
		s = N
		u = e
		t = 2
		goto a
	}
	cS = bw
	goto N
bx:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cG)))
	fD = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	O = fC
	cH = fD
	goto by
m:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cQ
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cO
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cP
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	bw = 0
	goto g
bz:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bt = fK
	goto bA
bB:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	av = cI
	cJ = cI & 32768
	goto bC
bD:
	if cJ != 0 {
		ad = O
		cL = av
		goto bI
	}
	aw = int32(uint32(av)>>16) & 15
	goto bE
bF:
	m.StepsLeft = b - 1
	fO = Fn4714(m, O, aw)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cO = O
		cP = aw
		cQ = 0
		goto m
	}
	bu = fO
	goto bG
bH:
	bw = bu
	goto g
bJ:
	fS = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	bv = fS
	goto bK
bL:
	m.StepsLeft = b - 1
	fU = Fn4714(m, ad, bv)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fV = m.G1
	if fV == cM {
		cO = ad
		cP = bv
		cQ = cM
		goto m
	}
	cN = fU
	goto bM
bN:
	bw = cN
	goto g
P:
	f8 = *(*int32)(unsafe.Add(a, _consts[57]))
	ax = f8
	goto Q
R:
	m.StepsLeft = b - 1
	ga = Fn4729(m, C, ax)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		k = f
		l = i
		n = j
		o = C
		p = ax
		q = c
		r = h
		s = N
		u = e
		t = 3
		goto a
	}
	bx = ga
	goto S
T:
	ay = bx
	goto U
V:
	if ay != 0 {
		cV = ay
		A = N
		goto Z
	}
	if c == 2 {
		goto bO
	}
	cT = 536879105
bP:
	ge = *(*int32)(unsafe.Add(a, _consts[57]))
	az = ge
	aA = cT
	goto W
bO:
	cT = 536944641
	goto bP
X:
	m.StepsLeft = b - 1
	gg = Fn4744(m, C, az, aA)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = f
		l = i
		n = j
		o = C
		p = az
		q = c
		r = h
		s = aA
		u = e
		t = 4
		goto a
	}
	cU = gg
	goto Y
aa:
	y = cV
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5211(m, j, f, i, C, y)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		k = f
		l = i
		n = j
		o = C
		p = y
		q = c
		r = h
		s = A
		u = e
		t = 5
		goto a
	}
	goto ad
ae:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	v = gm
	ae = base.B2i32(ba == 0)
	goto af
ag:
	cW = gn
	goto ah
ai:
	cX = 0
	gq = m.G1
	if gq == 2 {
		goto bQ
	}
	w = v
	cZ = cX
bR:
	gx = m.G1
	if gx == 2 {
		goto bS
	}
	I = cX
bT:
	gE = m.G1
	if gE != 0 {
		goto bU
	}
	af = base.B2i32(w == 0)
bV:
	gF = m.G1
	if gF == 0 {
		goto bW
	}
	aB = af
bX:
	gG = m.G1
	if aB != 0 {
		goto bY
	}
	c0 = 1
bZ:
	bz = 0
	gH = m.G1
	if base.B2i32(gH == bz)|base.B2i32(I == bz) != 0 {
		goto b0
	}
	c1 = bz
b1:
	if c1 != 0 {
		goto b2
	}
b3:
	gJ = m.G1
	if gJ == 0 {
		goto b4
	}
	aC = aB
b5:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(I == 1) != 0 {
		goto b6
	}
b7:
	gN = m.G1
	if gN == 0 {
		goto b8
	}
	ah = aC
h:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(I == 2) != 0 {
		goto b9
	}
ca:
	gQ = m.G1
	if gQ == 0 {
		goto cb
	}
	bA = ah
cc:
	gR = m.G1
	if gR == 0 {
		goto cd
	}
	aD = w
ce:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(I == 3) != 0 {
		goto cf
	}
cg:
	gV = m.G1
	if gV == 0 {
		goto ch
	}
	bB = aD
	bC = bA
ci:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(I == 4) != 0 {
		goto cj
	}
ck:
	gY = m.G1
	if gY == 0 {
		goto cl
	}
	bD = bB
cm:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(I == 5) != 0 {
		goto cn
	}
co:
	g2 = m.G1
	if g2 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hc = m.G1
	if hc == 1 {
		k = v
		l = ae
		n = j
		o = C
		p = y
		q = c
		r = h
		s = A
		u = e
		t = 6
		goto a
	}
	D = c4
	goto aj
bQ:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 8
	gu = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cY)))
	gw = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	w = gv
	cZ = gw
	goto bR
b:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = R
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = P
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = Q
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 8
	c4 = 0
	goto n
bS:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	I = gD
	goto bT
bU:
	af = cZ
	goto bV
bW:
	if af != 0 {
		ah = af
		goto h
	}
	if w&3 != 0 {
		ah = af
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if by&2048 != 0 {
		ah = by
		goto h
	}
	aB = base.B2i32(by&16415 != 16389)
	goto bX
bY:
	c0 = gG
	goto bZ
b0:
	c1 = c0
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn7533(m, w)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		P = w
		Q = aB
		R = 0
		goto b
	}
	goto b3
b4:
	ag = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ag == 0 {
		bA = ag
		goto cc
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if gK < 0 {
		bB = w
		bC = ag
		goto ci
	}
	aC = ag
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5031(m, aC)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gM = m.G1
	if gM == c2 {
		P = w
		Q = aC
		R = c2
		goto b
	}
	goto b7
b8:
	c4 = w
	goto n
b9:
	m.StepsLeft = b - 1
	Fn4072(m, w)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		P = w
		Q = ah
		R = 2
		goto b
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	gS = *(*int32)(unsafe.Add(a, _consts[52]))
	aD = gS
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3962(m, aD, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		P = aD
		Q = bA
		R = 3
		goto b
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		P = bB
		Q = bC
		R = 4
		goto b
	}
	goto ck
cl:
	gZ = *(*int32)(unsafe.Add(a, _consts[52]))
	bD = gZ
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3962(m, bD, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		P = bD
		Q = bC
		R = 5
		goto b
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if bE == 0 {
		bX = bE
		bY = j
		bZ = D
		cc = e
		goto aL
	}
	J = *(*int32)(unsafe.Add(a, uint32(bE - -64)))
	he = base.B2i32(J == 0)
	if J == 0 {
		aI = J
		aJ = he
		F = D
		goto d
	}
	c5 = base.B2i32(J == D)
	if J == D {
		aI = J
		aJ = c5
		F = D
		goto d
	}
	aE = J
	bF = c5
	goto al
am:
	c6 = 0
	hg = m.G1
	if hg == 2 {
		goto cq
	}
	x = aE
	c8 = c6
cr:
	hn = m.G1
	if hn == 2 {
		goto cs
	}
	K = c6
ct:
	hu = m.G1
	if hu != 0 {
		goto cu
	}
	ai = base.B2i32(x == 0)
cv:
	hv = m.G1
	if hv == 0 {
		goto cw
	}
	aF = ai
cx:
	hw = m.G1
	if aF != 0 {
		goto cy
	}
	c9 = 1
cz:
	bH = 0
	hx = m.G1
	if base.B2i32(hx == bH)|base.B2i32(K == bH) != 0 {
		goto cA
	}
	da = bH
cB:
	if da != 0 {
		goto cC
	}
cD:
	hz = m.G1
	if hz == 0 {
		goto cE
	}
	aG = aF
cF:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(K == 1) != 0 {
		goto cG
	}
cH:
	hD = m.G1
	if hD == 0 {
		goto cI
	}
	ak = aG
i:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(K == 2) != 0 {
		goto cJ
	}
cK:
	hG = m.G1
	if hG == 0 {
		goto cL
	}
	bI = ak
cM:
	hH = m.G1
	if hH == 0 {
		goto cN
	}
	aH = x
cO:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(K == 3) != 0 {
		goto cP
	}
cQ:
	hL = m.G1
	if hL == 0 {
		goto cR
	}
	bJ = aH
	bK = bI
cS:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(K == 4) != 0 {
		goto cT
	}
cU:
	hO = m.G1
	if hO == 0 {
		goto cV
	}
	bL = bJ
cW:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(K == 5) != 0 {
		goto cX
	}
cY:
	hS = m.G1
	if hS == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h2 = m.G1
	if h2 == 1 {
		k = v
		l = aE
		n = bF
		o = D
		p = y
		q = c
		r = h
		s = A
		u = e
		t = 7
		goto a
	}
	de = dd
	goto an
cq:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 8
	hk = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(c7)))
	hm = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	x = hl
	c8 = hm
	goto cr
c:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = U
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = S
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = T
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	dd = 0
	goto o
cs:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	K = ht
	goto ct
cu:
	ai = c8
	goto cv
cw:
	if ai != 0 {
		ak = ai
		goto i
	}
	if x&3 != 0 {
		ak = ai
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if bG&2048 != 0 {
		ak = bG
		goto i
	}
	aF = base.B2i32(bG&16415 != 16389)
	goto cx
cy:
	c9 = hw
	goto cz
cA:
	da = c9
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn7533(m, x)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		S = x
		T = aF
		U = 0
		goto c
	}
	goto cD
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if aj == 0 {
		bI = aj
		goto cM
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if hA < 0 {
		bJ = x
		bK = aj
		goto cS
	}
	aG = aj
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5031(m, aG)
	a = m.M
	b = m.StepsLeft
	db = 1
	hC = m.G1
	if hC == db {
		S = x
		T = aG
		U = db
		goto c
	}
	goto cH
cI:
	dd = x
	goto o
cJ:
	m.StepsLeft = b - 1
	Fn4072(m, x)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		S = x
		T = ak
		U = 2
		goto c
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	hI = *(*int32)(unsafe.Add(a, _consts[52]))
	aH = hI
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn3962(m, aH, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		S = aH
		T = bI
		U = 3
		goto c
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		S = bJ
		T = bK
		U = 4
		goto c
	}
	goto cU
cV:
	hP = *(*int32)(unsafe.Add(a, _consts[52]))
	bL = hP
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn3962(m, bL, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		S = bL
		T = bK
		U = 5
		goto c
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	df = 2
	bM = df
	V = base.B2i32(v == df)
	goto ap
aq:
	if V != 0 {
		bW = bM
		du = V
		dP = e
		goto aJ
	}
	aK = base.B2i32(c == 2)
	goto ar
as:
	if aK != 0 {
		dl = aK
		bO = V
		cb = e
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dg
	aL = base.B2i32(c&1 == dg)
	goto at
au:
	dh = c >> 1
	di = dh
	ap = base.I64_extend_i32_s(dh)
	goto ax
av:
	m.StepsLeft = b - 1
	kq = Fn5897(m, c)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = v
		l = aL
		n = V
		o = F
		p = y
		q = c
		r = h
		s = A
		u = e
		t = 8
		goto a
	}
	dO = kq
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	aM = d + 8
	al = d + 4
	goto az
aA:
	m.StepsLeft = b - 1
	ib = Fn4117(m, 2971, aM, al)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		k = v
		l = aM
		n = al
		o = F
		p = y
		q = c
		r = h
		s = A
		u = ap
		t = 9
		goto a
	}
	dj = ib
	goto aB
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bN != 0 {
		aQ = v
		aR = bN
		aS = al
		aT = F
		a8 = ap
		goto aR
	}
	dk = bN
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	aN = d + 8
	goto aG
aH:
	bP = 0
	ih = m.G1
	if ih == 2 {
		goto c0
	}
	bQ = 2990
	bR = aN
	bS = 2969
	aO = v
	dm = bP
	dn = bP
c1:
	is = m.G1
	if is == 2 {
		goto c2
	}
	do = bP
c3:
	iz = m.G1
	if iz == 0 {
		goto c4
	}
	bU = dm
	bV = dn
c5:
	iB = m.G1
	dq = 0
	if base.B2i32(iB == dq)|base.B2i32(do == dq) != 0 {
		goto c6
	}
	dr = aO
c7:
	iE = m.G1
	if iE == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iO = m.G1
	if iO == 1 {
		k = v
		l = aN
		n = bO
		o = F
		p = y
		q = c
		r = h
		s = A
		u = cb
		t = 10
		goto a
	}
	dt = ds
	goto aI
c0:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 24
	il = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(W)))
	in = *(*int32)(unsafe.Add(a, uint32(W)+4))
	io = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bQ = im
	bR = in
	bS = io
	aO = ip
	dm = ir
	dn = iq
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
	X = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bU
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 24
	ds = 0
	goto p
c2:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	do = iy
	goto c3
c4:
	iA = m.G0
	bT = iA - 16
	m.G0 = bT
	dp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = dp
	bU = dp
	bV = bT
	goto c5
c6:
	m.StepsLeft = b - 1
	iC = Fn4118(m, bU, bQ, bR, bS, aO)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto c9
	}
	dr = iC
	goto c7
c8:
	m.G0 = bV + 16
	ds = dr
	goto p
aK:
	m.G0 = d + 48
	m.StepsLeft = b
	return bW
aM:
	iR = *(*int32)(unsafe.Add(a, _consts[52]))
	aP = iR
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3962(m, aP, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = aP
		l = bX
		n = bY
		o = bZ
		p = y
		q = c
		r = h
		s = A
		u = cc
		t = 11
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aU = 0
	iW = m.G1
	if iW == 2 {
		goto da
	}
	aW = aQ
	b0 = aU
	dv = aU
	b1 = aU
db:
	i5 = m.G1
	if i5 == 2 {
		goto dc
	}
	b2 = aU
dd:
	jc = m.G1
	if jc == 0 {
		goto de
	}
	aX = dv
df:
	je = m.G1
	dx = 0
	if base.B2i32(je == dx)|base.B2i32(b2 == dx) != 0 {
		goto dg
	}
	aY = aW
dh:
	jh = m.G1
	if jh != 0 {
		goto di
	}
	b3 = base.B2i32(aY == 0)
dj:
	ji = m.G1
	if ji == 0 {
		goto dk
	}
	b5 = aY
	b6 = b3
	b7 = b1
dl:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(b2 == 1) != 0 {
		goto dm
	}
dn:
	jo = m.G1
	if jo == 0 {
		goto do
	}
j:
	jp = m.G1
	if jp == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jz = m.G1
	if jz == 1 {
		k = aQ
		l = aR
		n = aS
		o = aT
		p = y
		q = c
		r = h
		s = A
		u = a8
		t = 12
		goto a
	}
	dE = dD
	goto aT
da:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 16
	i0 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = i1
	b0 = i4
	dv = i2
	b1 = i3
	goto db
r:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = dC
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dz
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dB
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 16
	dD = 0
	goto q
dc:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	b2 = jb
	goto dd
de:
	jd = m.G0
	dw = jd - 16
	m.G0 = dw
	aX = dw
	goto df
dg:
	m.StepsLeft = b - 1
	jf = Fn5026(m, aW)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		dz = aW
		dA = b0
		dB = b1
		dC = 0
		goto r
	}
	aY = jf
	goto dh
di:
	b3 = b0
	goto dj
dk:
	if b3 != 0 {
		goto j
	}
	b4 = aY + 16
	jj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jj == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6502(m)
	a = m.M
	b = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = b4
	b6 = jk
	b7 = aX + 12
	goto dl
dm:
	m.StepsLeft = b - 1
	jm = Fn6505(m, b6, b7)
	a = m.M
	b = m.StepsLeft
	dy = 1
	jn = m.G1
	if jn == dy {
		dz = b5
		dA = b6
		dB = b7
		dC = dy
		goto r
	}
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	goto j
dp:
	m.G0 = aX + 16
	dD = 2
	goto q
aU:
	jB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = jB
	goto aV
aW:
	b8 = 0
	jD = m.G1
	if jD == 2 {
		goto dq
	}
	am = a0
	dG = b8
dr:
	jK = m.G1
	if jK == 2 {
		goto ds
	}
	b9 = b8
dt:
	jR = m.G1
	if jR == 0 {
		goto du
	}
	an = dG
	dI = b8
dv:
	jT = m.G1
	if jT == 0 {
		goto dw
	}
dx:
	jU = m.G1
	dJ = 0
	if base.B2i32(jU == dJ)|base.B2i32(b9 == dJ) != 0 {
		goto dy
	}
dz:
	jW = m.G1
	if jW == 0 {
		goto dA
	}
dB:
	jX = m.G1
	if jX == 0 {
		goto dC
	}
	ca = an
dD:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(b9 == 1) != 0 {
		goto dE
	}
dF:
	j1 = m.G1
	if j1 == 0 {
		goto dG
	}
dH:
	kb = m.G1
	if kb == 1 {
		k = a0
		l = aR
		n = aS
		o = aT
		p = y
		q = c
		r = h
		s = A
		u = a8
		t = 13
		goto a
	}
	goto aX
dq:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 8
	jH = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(dF)))
	jJ = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	am = jI
	dG = jJ
	goto dr
s:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = dM
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = am
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dL
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 8
	goto dH
ds:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	b9 = jQ
	goto dt
du:
	jS = m.G0
	dH = jS - 16
	m.G0 = dH
	an = dH
	dI = base.B2i32(4294967287 < uint32(am-9))
	goto dv
dw:
	if dI != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn3982(m, 16904625, an)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		dL = an
		dM = 0
		goto s
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	m.StepsLeft = b - 1
	jY = Fn4096(m)
	a = m.M
	b = m.StepsLeft
	ca = jY
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn4111(m, ca, am)
	a = m.M
	b = m.StepsLeft
	dK = 1
	j0 = m.G1
	if j0 == dK {
		dL = ca
		dM = dK
		goto s
	}
	goto dF
dG:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn8570(m, ao, 2, 3)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		k = a1
		l = a2
		n = a3
		o = ao
		p = a4
		q = a5
		r = a6
		s = a7
		u = a9
		t = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ds, dt, du, dv, dw, u, dx, dy, dz, dA, dB, dC, dD, dE, bV int32
	var z, q, ae, bW, af, l, n, dF, dG, dH, dI, dJ, dK, dL, c, dM int32
	var dN, aR, ag, v, dO, bX, bY, bZ, aS, aT, dP, b0, aU, dQ, dR, dS int32
	var dT, dU, aV, dV, dW, dX, r, b1, aW, dY, dZ, d0, d1, d2, d3, d4 int32
	var aX, d5, d6, b2, b3, d7, aY, aZ, d8, b4, a0, d9, ea, A, eb, a1 int32
	var ec, ed, ee, ef, b5, eg, b6, b7, eh, b8, b9, ca, ei, ej, ek, el int32
	var em, en, a2, eo, ep, eq, a3, er, a4, es, a5, d, et, a6, eu, ev int32
	var ew, ex, ey, ah, ez, eA, eB, eC, G, ai, cb, cc, eD, eE, eF, eG int32
	var eH, eI, eJ, a7, eK, eL, cd, P, B, eM, eN, ce, eO, eP, cf, aj int32
	var eQ, cg, eR, eS, a8, a9, eT, ch, eU, eV, ci, cj, ck, cl, eW, eX int32
	var eY, eZ, e0, e1, ak, e2, e3, e4, cm, cn, e5, co, e6, cp, al, H int32
	var e7, cq, s, e8, cr, ba, bb, am, Q, w, e9, cs, fa, fb, fc, I int32
	var fd, ct, cu, an, o, fe, cv, ff, fg, fh, fi, fj, fk, fl, p, fm int32
	var fn, fo, fp, fq, fr, fs, J, ft, bc, fu, fv, fw, fx, fy, cw, cx int32
	var bd, fz, cy, cz, fA, fB, fC, fD, ao, fE, cA, fF, fG, be, fH, fI int32
	var fJ, fK, ap, fL, fM, fN, cB, fO, fP, bf, fQ, fR, fS, R, S, fT int32
	var fU, fV, fW, fX, cC, fY, fZ, f0, f1, f2, f3, f4, f5, f6, aq, f7 int32
	var cD, f8, C, T, f9, ga, gb, t, gc, x, gd, ge, gf, gg, cE, cF int32
	var gh, cG, gi, gj, gk, cH, gl, ar, as, D, gm, cI, gn, gp, gq, gr int32
	var gs, at, gt, gu, gv, gw, bg, bh, bi, cJ, gx, gy, gz, gA, gB, gC int32
	var gD, cK, gE, gF, K, bj, au, av, gG, cL, cM, gH, gI, aw, gJ, cN int32
	var gK, cO, gL, gM, gN, gO, gP, gQ, ax, gR, gS, gT, cP, gU, ay, gV int32
	var az, gW, cQ, U, V, gX, gY, gZ, cR, g0, g1, g2, g3, aA, g4, g5 int32
	var g6, g7, g8, g9, bk, ha, hb, hc, aB, bl, bm, hd, he, hf, hg, hh int32
	var hi, hj, bn, hk, cS, hl, hm, bo, hn, cT, ho, hp, cU, cV, hq, hr int32
	var hs, ht, hu, hv, bp, hw, hx, hy, hz, hA, cW, L, hB, cX, cY, cZ int32
	var bq, hC, br, hD, hE, hF, hG, hH, bs, hI, hJ, hK, W, c0, c1, hL int32
	var hM, hN, hO, hP, hQ, hR, c2, hS, c3, hT, aC, aD, hU, c4, bt, hV int32
	var hW, E, hX, bu, c5, hY, c6, c7, hZ, h0, h1, h2, h3, h4, bv, h5 int32
	var h6, h7, c8, h8, c9, bw, aE, h9, da, bx, by, bz, bA, bB, ia, ib int32
	var aF, ic, id, ie, X, N, Y, Z, aa, ab, ig, ih, ii, db, bC, bD int32
	var bE, bF, bG, ij, ik, aG, il, im, in, bH, aH, aI, aJ, aK, aL, io int32
	var bI, ip, iq, ir, is, it, dc, iu, iv, dd, de, iw, ix, iy, iz, iA int32
	var iB, iC, df, iD, iE, bJ, dg, bK, bL, iF, dh, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, di, iO, iP, iQ, iR, iS, iT, aM, iU, iV, iW, dj, bM int32
	var dk, dl, dm, dn, iX, bN, iY, iZ, i0, i1, i2, bO, i3, i4, i5, F int32
	var do, dp, i6, i7, i8, i9, ja, jb, jc, aN, jd, je, jf, aO, ac, jg int32
	var dq, jh, ji, ad, jj, aP, jk, jl, jm, aQ, jn, jo, dr, jp, bP, jq int32
	var jr, js, bQ, bR, bS, bT, jt, ju, jv, jw, jx, jy, bU, jz, jA, jB int32
	var jC, jD, e, f, g, h, i, j, k, jE, jF, jG, jH, jI, jJ, y int32
	var jK, jL, jM int32
	_ = jo
	O = 0
	ds = m.G1
	if ds == 2 {
		goto t
	}
	bV = l0
	z = l1
	q = l2
	ae = l3
	bW = O
	af = O
	l = O
	n = O
u:
	dF = m.G1
	if dF == 2 {
		goto v
	}
	c = O
w:
	dM = m.G1
	if dM == 0 {
		goto x
	}
	ag = bV
	v = bW
y:
	dO = m.G1
	if dO == 0 {
		goto z
	}
	aT = ag
A:
	dP = m.G1
	b0 = 0
	if base.B2i32(dP == b0)|base.B2i32(c == b0) != 0 {
		goto B
	}
	a4 = q
C:
	es = m.G1
	if es == 0 {
		goto D
	}
E:
	a5 = aT
	d = a4
F:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 1) != 0 {
		goto G
	}
	co = a5
H:
	e6 = m.G1
	if e6 == 0 {
		goto I
	}
	al = co
	H = af
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	am = al
	Q = z
	w = H
L:
	e9 = m.G1
	if am != 0 {
		goto M
	}
	cs = 1
N:
	if cs != 0 {
		goto O
	}
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	an = am
	o = Q
R:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 3) != 0 {
		goto S
	}
T:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
	aq = an
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	C = aq
	T = w
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 5) != 0 {
		goto Y
	}
	t = l
Z:
	gc = m.G1
	if gc != 0 {
		goto aa
	}
	x = t & 4
ab:
	gd = m.G1
	if gd == 0 {
		goto ac
	}
ad:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
	cE = C
af:
	cF = cE
ag:
	gh = m.G1
	if gh == 0 {
		goto ah
	}
	ar = cF
	as = d
	D = T
ai:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	ay = as
ak:
	gV = m.G1
	if gV == 0 {
		goto al
	}
	az = ar
am:
	gW = m.G1
	if gW == 0 {
		goto an
	}
	U = az
	V = ay
ao:
	gX = m.G1
	if gX == 0 {
		goto ap
	}
aq:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 8) != 0 {
		goto ar
	}
as:
	g1 = m.G1
	if g1 == 0 {
		goto at
	}
au:
	g2 = m.G1
	if g2 == 0 {
		goto av
	}
	aA = U
aw:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(c == 9) != 0 {
		goto ax
	}
ay:
	hA = m.G1
	if hA == 0 {
		goto az
	}
	cW = aA
	L = V
aA:
	hB = m.G1
	if hB == 0 {
		goto aB
	}
	bq = cW
aC:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(c == 10) != 0 {
		goto aD
	}
	c9 = L
aE:
	bw = bq
	aE = c9
g:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	da = bw
	bx = o
	by = aE
	bz = D
	bA = t
	bB = x
aG:
	ia = m.G1
	if ia == 0 {
		goto aH
	}
	aF = da
aI:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 11) != 0 {
		goto aJ
	}
aK:
	ie = m.G1
	if ie == 0 {
		goto aL
	}
	X = aF
	N = bx
	Y = by
	Z = bz
	aa = bA
	ab = bB
c:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(c == 12) != 0 {
		goto aM
	}
aN:
	ii = m.G1
	if ii == 0 {
		goto aO
	}
	db = X
	bC = N
	bD = Y
	bE = Z
	bF = aa
	bG = ab
aP:
	ij = m.G1
	if ij == 0 {
		goto aQ
	}
	aG = db
aR:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 13) != 0 {
		goto aS
	}
aT:
	in = m.G1
	if in == 0 {
		goto aU
	}
	bH = aG
	aH = bC
	aI = bD
	aJ = bE
	aK = bF
	aL = bG
aV:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(c == 14) != 0 {
		goto aW
	}
aX:
	iS = m.G1
	if iS == 0 {
		goto aY
	}
	aM = bH
aZ:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(c == 15) != 0 {
		goto a0
	}
a1:
	iW = m.G1
	if iW == 0 {
		goto a2
	}
	dj = aM
	bM = aH
	dk = aI
	dl = aJ
	dm = aK
	dn = aL
a3:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(c == 16) != 0 {
		goto a4
	}
a5:
	jD = m.G1
	if jD == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 32
	dw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = dx
	z = dE
	q = dy
	ae = dz
	bW = dA
	af = dB
	l = dC
	n = dD
	goto u
a:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = k
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 32
	m.StepsLeft = b
	return 0
v:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	c = dL
	goto w
x:
	dN = m.G0
	aR = dN - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = q
	ag = base.B2i32(q == 0)
	v = aR
	goto y
z:
	if ag != 0 {
		aS = ag
		goto h
	}
	bX = q & 3
	if bX != 0 {
		aS = bX
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = base.B2i32(bY&31 == 5)
	if bY&31 == 5 {
		a5 = bZ
		d = q
		goto F
	}
	aS = bZ
h:
	aT = aS
	goto A
B:
	aU = 0
	dQ = m.G1
	if dQ == 2 {
		goto a7
	}
	r = q
	b1 = aU
	aW = aU
a8:
	dY = m.G1
	if dY == 2 {
		goto a9
	}
	aX = aU
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
	aZ = b1
bc:
	d8 = m.G1
	b4 = 0
	if base.B2i32(d8 == b4)|base.B2i32(aX == b4) != 0 {
		goto bd
	}
	A = aZ
be:
	eb = m.G1
	if eb != 0 {
		goto bf
	}
	a1 = base.B2i32(A == 0)
bg:
	ec = m.G1
	if ec == 0 {
		goto bh
	}
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aX == 1) != 0 {
		goto bj
	}
	b6 = A
bk:
	b7 = b6
bl:
	eh = m.G1
	if eh == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	er = m.G1
	if er == 1 {
		e = aT
		f = z
		g = q
		h = af
		i = l
		j = n
		k = 0
		goto a
	}
	a4 = a3
	goto C
a7:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	r = dV
	b1 = dX
	aW = dW
	goto a8
i:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ca
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = r
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b9
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	a3 = 0
	goto d
a9:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aX = d4
	goto ba
bb:
	d6 = base.B2i32(r == 0)
	if r == 0 {
		aY = d6
		goto e
	}
	b2 = r & 3
	if b2 != 0 {
		aY = b2
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	d7 = base.B2i32(b3&31 != 5)
	if b3&31 != 5 {
		aY = d7
		goto e
	}
	a3 = r
	goto d
e:
	aZ = aY
	goto bc
bd:
	a0 = 0
	m.StepsLeft = b - 1
	d9 = Fn8594(m, r, 3473, a0, a0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		b8 = aZ
		b9 = aW
		ca = a0
		goto i
	}
	A = d9
	goto be
bf:
	a1 = aW
	goto bg
bh:
	if a1 != 0 {
		goto j
	}
	if A&3 != 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if ed&31 == 5 {
		b7 = A
		goto bl
	}
j:
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn6041(m, r)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eg = m.G1
	if eg == b5 {
		b8 = A
		b9 = a1
		ca = b5
		goto i
	}
	b6 = ef
	goto bk
bm:
	a3 = b7
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a4
	goto E
G:
	a6 = 0
	eu = m.G1
	if eu == 2 {
		goto bn
	}
	G = ae
	ai = 16838220
	cb = a6
	cc = a6
bo:
	eD = m.G1
	if eD == 2 {
		goto bp
	}
	a7 = a6
bq:
	eK = m.G1
	if eK == 0 {
		goto br
	}
	P = cb
	B = cc
bs:
	eM = m.G1
	if eM == 0 {
		goto bt
	}
	eN = m.G1
	ce = 0
	if base.B2i32(eN == ce)|base.B2i32(a7 == ce) != 0 {
		goto bu
	}
bv:
	eP = m.G1
	if eP != 0 {
		goto bw
	}
	cf = base.B2i32(G != 2)
bx:
	aj = cf
k:
	eQ = m.G1
	if eQ == 0 {
		goto by
	}
	cg = aj
bz:
	eR = m.G1
	if eR == 0 {
		goto bA
	}
	a8 = G
	a9 = ai
bB:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(a7 == 1) != 0 {
		goto bC
	}
bD:
	eV = m.G1
	if eV == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = 1
	e5 = m.G1
	if e5 == cn {
		e = a5
		f = z
		g = d
		h = af
		i = l
		j = n
		k = cn
		goto a
	}
	co = cm
	goto H
bn:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ah)))
	eA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	G = ez
	ai = eA
	cb = eC
	cc = eB
	goto bo
m:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cl
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ci
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ck
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	cm = 0
	goto l
bp:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	a7 = eJ
	goto bq
br:
	eL = m.G0
	cd = eL - 32
	m.G0 = cd
	P = 1
	B = cd
	goto bs
bt:
	switch G {
	case 0:
		goto bF
	default:
	case 6:
		aj = P
		goto k
	}
	cg = P
	goto bz
bF:
	aj = 0
	goto k
bu:
	m.StepsLeft = b - 1
	Fn3975(m, 17970880, B)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ci = G
		cj = ai
		ck = P
		cl = 0
		goto m
	}
	goto bv
bw:
	cf = P
	goto bx
by:
	m.G0 = B + 32
	cm = aj
	goto l
bA:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = G
	eS = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = eS
	a9 = B + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn3962(m, a8, 17970880, a9)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eU = m.G1
	if eU == ch {
		ci = a8
		cj = a9
		ck = cg
		cl = ch
		goto m
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cp = *(*int32)(unsafe.Add(a, uint32(z+12)))
	al = cp
	H = base.B2i32(cp == 0)
	goto J
K:
	if H != 0 {
		da = al
		bx = z
		by = d
		bz = H
		bA = l
		bB = n
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(al - -64)))
	if cq != 0 {
		goto bG
	}
	s = z
bH:
	e8 = base.B2i32(s == 0)
	if s == 0 {
		X = e8
		N = s
		Y = d
		Z = H
		aa = l
		ab = n
		goto c
	}
	cr = s & 3
	if cr != 0 {
		X = cr
		N = s
		Y = d
		Z = H
		aa = l
		ab = n
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = ba & 2048
	if bb != 0 {
		X = ba
		N = s
		Y = d
		Z = bb
		aa = l
		ab = n
		goto c
	}
	am = base.B2i32(ba&16415 != 16389)
	Q = s
	w = bb
	goto L
bG:
	s = cq
	goto bH
M:
	cs = e9
	goto N
O:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 2) != 0 {
		goto bI
	}
bJ:
	goto P
bI:
	m.StepsLeft = b - 1
	Fn7533(m, Q)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = am
		f = Q
		g = d
		h = w
		i = l
		j = n
		k = 2
		goto a
	}
	goto bJ
Q:
	I = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	fd = base.B2i32(I == 0)
	if I == 0 {
		db = fd
		bC = I
		bD = d
		bE = w
		bF = l
		bG = n
		goto aP
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cu = base.B2i32(ct < 0)
	if ct < 0 {
		bH = cu
		aH = I
		aI = d
		aJ = w
		aK = l
		aL = n
		goto aV
	}
	an = cu
	o = I
	goto R
S:
	cv = 0
	ff = m.G1
	if ff == 2 {
		goto bK
	}
	p = o
bL:
	fm = m.G1
	if fm == 2 {
		goto bM
	}
	J = cv
bN:
	ft = m.G1
	if ft != 0 {
		goto bO
	}
	bc = base.B2i32(p == 0)
bP:
	fu = m.G1
	fv = m.G1
	if fv != 0 {
		goto bQ
	}
	if bc != 0 {
		goto bR
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if fw < 0 {
		be = p
		goto bS
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	if fx&2 == 0 {
		cB = p
		goto bT
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p+56)))
	cw = base.B2i32(fy == 0)
bU:
	if cw != 0 {
		goto bV
	}
	cx = 1
bW:
	bd = 0
	fz = m.G1
	if base.B2i32(fz == bd)|base.B2i32(J == bd) != 0 {
		goto bX
	}
	cy = bd
bY:
	if cy != 0 {
		goto bZ
	}
b0:
	fB = m.G1
	if fB == 0 {
		goto n
	}
bR:
	fC = m.G1
	if fC == 0 {
		goto b1
	}
	ao = p
b2:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(J == 1) != 0 {
		goto b3
	}
b4:
	fG = m.G1
	if fG == 0 {
		goto b5
	}
	be = ao
bS:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(J == 2) != 0 {
		goto b6
	}
b7:
	fJ = m.G1
	if fJ == 0 {
		goto b8
	}
	ap = be
b9:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(J == 3) != 0 {
		goto ca
	}
cb:
	fN = m.G1
	if fN == 0 {
		goto cc
	}
	cB = ap
bT:
	fO = m.G1
	if fO == 0 {
		goto cd
	}
	bf = cB
ce:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(J == 4) != 0 {
		goto cf
	}
cg:
	fS = m.G1
	if fS == 0 {
		goto ch
	}
n:
	f3 = m.G1
	if f3 == 1 {
		e = an
		f = o
		g = d
		h = w
		i = l
		j = n
		k = 3
		goto a
	}
	goto T
bK:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	p = fl
	goto bL
b:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = S
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + cC
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = R
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cC
	goto n
bM:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	J = fs
	goto bN
bO:
	bc = cv
	goto bP
bQ:
	cw = bc
	goto bU
bV:
	cx = fu
	goto bW
bX:
	cy = cx
	goto bY
bZ:
	cz = 1
	m.StepsLeft = b - 1
	Fn4991(m, p, cz)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cz {
		R = p
		S = 0
		goto b
	}
	goto b0
b1:
	fD = *(*int32)(unsafe.Add(a, _consts[52]))
	ao = fD
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fF = m.G1
	if fF == cA {
		R = ao
		S = cA
		goto b
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		R = be
		S = 2
		goto b
	}
	goto b7
b8:
	fK = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = fK
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3962(m, ap, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		R = ap
		S = 3
		goto b
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	fP = *(*int32)(unsafe.Add(a, _consts[52]))
	bf = fP
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3962(m, bf, 16858716, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		R = bf
		S = 4
		goto b
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	f5 = Fn4986(m, o)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = an
		f = o
		g = d
		h = w
		i = l
		j = n
		k = 4
		goto a
	}
	aq = f5
	goto V
W:
	if aq < 0 {
		dj = aq
		bM = o
		dk = d
		dl = w
		dm = l
		dn = n
		goto a3
	}
	cD = o + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	C = f8
	T = cD
	goto X
Y:
	m.StepsLeft = b - 1
	ga = Fn9655(m, C, 3, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = C
		f = o
		g = d
		h = T
		i = l
		j = n
		k = 5
		goto a
	}
	t = ga
	goto Z
aa:
	x = n
	goto ab
ac:
	if x != 0 {
		cF = C
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = t | 4
	goto ad
ae:
	m.StepsLeft = b - 1
	gf = Fn9655(m, C, 4, v)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		e = C
		f = o
		g = d
		h = T
		i = t
		j = x
		k = 6
		goto a
	}
	cE = gf
	goto af
ah:
	cG = d + 16
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gj&32 != 0 {
		goto ci
	}
	cH = cG
cj:
	gl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ar = cH
	as = gl
	D = gi
	goto ai
ci:
	gk = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gk
	goto cj
aj:
	cI = 0
	gn = m.G1
	if gn == 2 {
		goto ck
	}
	bg = D
	bh = ar
	bi = as
	cJ = cI
cl:
	gx = m.G1
	if gx == 2 {
		goto cm
	}
	cK = cI
cn:
	gE = m.G1
	if gE == 0 {
		goto co
	}
	bj = bh
	au = bi
	av = cJ
cp:
	gG = m.G1
	cL = 0
	if base.B2i32(gG == cL)|base.B2i32(cK == cL) != 0 {
		goto cq
	}
	aw = au
cr:
	gJ = m.G1
	if gJ == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gU = m.G1
	if gU == 1 {
		e = ar
		f = o
		g = as
		h = D
		i = t
		j = x
		k = 7
		goto a
	}
	ay = cP
	goto ak
ck:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 16
	gs = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(at)))
	gu = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bg = gt
	bh = gu
	bi = gv
	cJ = gw
	goto cl
ct:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bg
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	cP = 0
	goto o
cm:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cK = gD
	goto cn
co:
	gF = m.G0
	K = gF - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bh
	bj = K + 8
	au = K + 4
	av = K
	goto cp
cq:
	cM = 1
	m.StepsLeft = b - 1
	gH = Fn9683(m, bg, bj, cM, au)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == cM {
		goto ct
	}
	aw = gH
	goto cr
cs:
	if aw != 0 {
		goto cu
	}
	gK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cO = gK
cv:
	m.G0 = av + 16
	cP = cO
	goto o
cu:
	if aw == 76 {
		goto cw
	}
	cN = aw
cx:
	*(*int32)(unsafe.Add(a, _consts[56])) = cN
	cO = -1
	goto cv
cw:
	cN = 8
	goto cx
al:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	az = base.B2i32(0 <= ay)
	goto am
an:
	if az != 0 {
		cW = az
		L = ay
		goto aA
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[56]))
	U = base.B2i32(cQ != 6)
	V = cQ
	goto ao
ap:
	if U != 0 {
		goto au
	}
	if ae != 0 {
		goto aq
	}
	gY = *(*int32)(unsafe.Add(a, _consts[58]))
	bw = U
	aE = gY
	goto g
ar:
	cR = 1
	m.StepsLeft = b - 1
	Fn5070(m, cR, 16853555)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == cR {
		e = U
		f = o
		g = V
		h = D
		i = t
		j = x
		k = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	g3 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	aA = g3
	goto aw
ax:
	g5 = m.G1
	if g5 == 2 {
		goto cy
	}
	aB = 16852573
	bl = V
	bm = aA
cz:
	hd = m.G1
	if hd == 2 {
		goto cA
	}
	bn = 0
cB:
	hk = m.G1
	cS = 0
	if base.B2i32(hk == cS)|base.B2i32(bn == cS) != 0 {
		goto cC
	}
	bo = aB
cD:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bn == 1) != 0 {
		goto cE
	}
cF:
	hp = m.G1
	if hp == 0 {
		goto cG
	}
cH:
	hz = m.G1
	if hz == 1 {
		e = aA
		f = o
		g = V
		h = D
		i = t
		j = x
		k = 9
		goto a
	}
	goto ay
cy:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(bk)))
	hb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aB = ha
	bl = hb
	bm = hc
	goto cz
p:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cV
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bm
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto cH
cA:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	bn = hj
	goto cB
cC:
	m.StepsLeft = b - 1
	hl = Fn4068(m, aB, bl, bm)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		cU = aB
		cV = 0
		goto p
	}
	bo = hl
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn4091(m, bo)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ho = m.G1
	if ho == cT {
		cU = bo
		cV = cT
		goto p
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cX = base.B2i32(1073741823 < uint32(L))
	if cX != 0 {
		bq = cX
		goto aC
	}
	cY = 1
	cZ = L << (uint(cY) % 32)
	bw = cZ
	aE = cZ | cY
	goto g
aD:
	br = 0
	hD = m.G1
	if hD == 2 {
		goto cI
	}
	W = L
	c0 = br
	c1 = br
cJ:
	hL = m.G1
	if hL == 2 {
		goto cK
	}
	c2 = br
cL:
	hS = m.G1
	if hS == 0 {
		goto cM
	}
	aC = c0
	aD = c1
cN:
	hU = m.G1
	c4 = 0
	if base.B2i32(hU == c4)|base.B2i32(c2 == c4) != 0 {
		goto cO
	}
	E = aC
cP:
	hX = m.G1
	if hX == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h8 = m.G1
	if h8 == 1 {
		e = bq
		f = o
		g = L
		h = D
		i = t
		j = x
		k = 10
		goto a
	}
	c9 = c8
	goto aE
cI:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 12
	hH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(bs)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	W = hI
	c0 = hJ
	c1 = hK
	goto cJ
cR:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = W
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aD
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 12
	c8 = 0
	goto q
cK:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	c2 = hR
	goto cL
cM:
	c3 = W >> 31
	hT = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = hT
	aD = c3 ^ W - c3
	goto cN
cO:
	bt = 1
	m.StepsLeft = b - 1
	hV = Fn3221(m, aC, bt, bt)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == bt {
		goto cR
	}
	E = hV
	goto cP
cQ:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu&16384 != 0 {
		goto cS
	}
	hY = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = aD
	c6 = bu
	c7 = 1
cT:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = c7
	if W < 0 {
		goto cU
	}
cV:
	c8 = E
	goto q
cS:
	c5 = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	c6 = c5
	c7 = aD
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(E))) = c6 & -8193
	goto cV
aF:
	m.G0 = v + 16
	m.StepsLeft = b
	return aE
aH:
	ib = *(*int32)(unsafe.Add(a, _consts[52]))
	aF = ib
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		e = aF
		f = bx
		g = by
		h = bz
		i = bA
		j = bB
		k = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn4072(m, N)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = X
		f = N
		g = Y
		h = Z
		i = aa
		j = ab
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ik = *(*int32)(unsafe.Add(a, _consts[52]))
	aG = ik
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3962(m, aG, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		e = aG
		f = bC
		g = bD
		h = bE
		i = bF
		j = bG
		k = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bI = 0
	ip = m.G1
	if ip == 2 {
		goto cW
	}
	dd = bI
	de = bI
cX:
	iw = m.G1
	if iw == 2 {
		goto cY
	}
	df = bI
cZ:
	iD = m.G1
	if iD == 0 {
		goto c0
	}
	bK = dd
	bL = de
c1:
	iF = m.G1
	dh = 0
	if base.B2i32(iF == dh)|base.B2i32(df == dh) != 0 {
		goto c2
	}
c3:
	iH = m.G1
	if iH == 0 {
		goto c4
	}
r:
	iR = m.G1
	if iR == 1 {
		e = bH
		f = aH
		g = aI
		h = aJ
		i = aK
		j = aL
		k = 14
		goto a
	}
	goto aX
cW:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 8
	it = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(dc)))
	iv = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = iv
	de = iu
	goto cX
c5:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bL
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = bK
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	goto r
cY:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	df = iC
	goto cZ
c0:
	iE = m.G0
	bJ = iE - 16
	m.G0 = bJ
	dg = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dg
	bK = dg
	bL = bJ
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn8056(m, bK)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bL + 16
	goto r
aY:
	iT = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = iT
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3962(m, aM, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = aM
		f = aH
		g = aI
		h = aJ
		i = aK
		j = aL
		k = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bN = 0
	iY = m.G1
	if iY == 2 {
		goto c6
	}
	F = bM
	do = bN
	dp = bN
c7:
	i6 = m.G1
	if i6 == 2 {
		goto c8
	}
	aN = bN
c9:
	jd = m.G1
	if jd == 0 {
		goto da
	}
	aO = do
	ac = dp
db:
	jg = m.G1
	dq = 0
	if base.B2i32(jg == dq)|base.B2i32(aN == dq) != 0 {
		goto dc
	}
	ad = aO
dd:
	jj = m.G1
	if jj != 0 {
		goto de
	}
	aP = base.B2i32(ac != 64)
df:
	jk = m.G1
	if jk == 0 {
		goto dg
	}
	aQ = F
dh:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(aN == 1) != 0 {
		goto di
	}
dj:
	bP = aQ
s:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aN == 2) != 0 {
		goto dk
	}
dl:
	js = m.G1
	if js == 0 {
		goto dm
	}
dn:
	jC = m.G1
	if jC == 1 {
		e = dj
		f = bM
		g = dk
		h = dl
		i = dm
		j = dn
		k = 16
		goto a
	}
	goto a5
c6:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 12
	i2 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	F = i3
	do = i5
	dp = i4
	goto c7
f:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = bT
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bR
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 12
	goto dn
c8:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	aN = jc
	goto c9
da:
	je = *(*int32)(unsafe.Add(a, _consts[56]))
	jf = *(*int32)(unsafe.Add(a, uint32(F+24)))
	aO = jf
	ac = je
	goto db
dc:
	m.StepsLeft = b - 1
	jh = Fn4068(m, 16867785, ac, aO)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		bQ = F
		bR = aO
		bS = ac
		bT = 0
		goto f
	}
	ad = jh
	goto dd
de:
	aP = ac
	goto df
dg:
	if aP != 0 {
		bP = F
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if jl&131072 == 0 {
		bP = F
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, _consts[60]))
	aQ = jm
	goto dh
di:
	m.StepsLeft = b - 1
	jo = Fn8469(m, ad, aQ, 27)
	a = m.M
	b = m.StepsLeft
	dr = 1
	jp = m.G1
	if jp == dr {
		bQ = aQ
		bR = ad
		bS = aP
		bT = dr
		goto f
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn4091(m, ad)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		bQ = bP
		bR = ad
		bS = aP
		bT = 2
		goto f
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cB, cC, cD, cE, cF, w, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var t, e, c, bl, bm, bn, aE, bo, aF, cP, cQ, cR, cS, cT, cU, cV int32
	var f, cW, cX, bp, bq, cY, aG, g, x, G, cZ, br, bs, c0, y, s int32
	var c1, bt, c2, c3, c4, c5, c6, c7, c8, H, c9, da, db, dc, dd, de int32
	var df, bu, dg, bv, dh, aH, di, bw, bx, dj, dk, dl, dm, dn, do, dp int32
	var by, dq, dr, ds, dt, du, aI, dv, Z, dw, aa, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, ab, dG, dH, dI, dJ, dK, dL, dM, dN, bz, bA, dO int32
	var dP, bB, dQ, dR, dS, dT, dU, dV, bC, dW, dX, dY, dZ, d0, bD, bE int32
	var d1, bF, r, d2, ac, d3, d4, z, d5, d6, d7, d8, d9, ea, eb, ec int32
	var I, ed, ee, ef, eg, eh, ei, ej, bG, ek, bH, el, aJ, em, bI, bJ int32
	var en, eo, ep, eq, er, es, et, bK, eu, ev, ew, ex, ey, aK, ez, ad int32
	var eA, ae, eB, eC, eD, eE, eF, eG, eH, eI, eJ, af, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, bL, bM, eS, eT, bN, eU, eV, eW, eX, eY, eZ, bO int32
	var e0, e1, e2, e3, e4, bP, e5, bQ, L, e6, bR, e7, ag, aL, e8, e9 int32
	var fa, aM, bS, ah, fb, bT, bU, bV, bW, D, E, bX, fc, ai, bY, u int32
	var J, fd, fe, ff, fg, fh, fi, fj, fk, K, fl, fm, fn, fo, fp, fq int32
	var fr, bZ, fs, b0, ft, aN, fu, b1, b2, fv, fw, fx, fy, fz, fA, fB int32
	var b3, fC, fD, fE, fF, fG, aO, fH, aj, fI, b4, b5, aP, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, ak, fR, fS, fT, fU, fV, fW, fX, fY, b6, b7 int32
	var fZ, f0, b8, f1, f2, f3, f4, f5, f6, b9, f7, f8, f9, ga, gb, ca int32
	var gc, aQ, gd, cb, aR, aS, aT, aU, aV, ge, gf, al, gg, gh, gi, cc int32
	var aW, aX, aY, aZ, a0, gj, gk, am, gl, gm, gn, cd, a1, a2, a3, a4 int32
	var a5, gp, gq, an, gr, gs, gt, ao, R, S, ap, aq, ar, gu, ce, A int32
	var v, d, a6, B, a7, gv, cf, N, O, gw, as, gx, P, gy, gz, T int32
	var U, cg, ch, at, V, au, av, gA, gB, gC, ci, gD, cj, ck, aw, W int32
	var X, Y, gE, cl, cm, a8, a9, ba, bb, gF, cn, gG, gH, gI, gJ, gK int32
	var co, gL, gM, ax, cp, gN, gO, gP, gQ, gR, gS, gT, cq, gU, gV, ay int32
	var gW, cr, bc, gX, gY, Q, gZ, cs, g0, ct, g1, g2, g3, g4, g5, g6 int32
	var cu, g7, g8, g9, cv, ha, cw, cx, cy, cz, cA, bd, hb, be, az, aA int32
	var aB, aC, hc, hd, aD, he, hf, hg, bf, bg, bh, bi, bj, hh, hi, bk int32
	var hj, hk, hl, h, i, j, k, l, n, o, p, q, hm, hn, ho, hp int32
	var hq, hr, C, hs, ht, hu int32
	F = 0
	cB = m.G1
	if cB == 2 {
		goto q
	}
	t = l0
	e = l1
	c = l2
	bl = F
	bm = F
	bn = F
	aE = F
	bo = F
	aF = F
r:
	cP = m.G1
	if cP == 2 {
		goto s
	}
	f = F
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	aG = bl
	g = bm
	x = bn
	G = bo
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	y = aG
	s = aF
x:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(f == bt) != 0 {
		goto y
	}
	Z = aE
z:
	dw = m.G1
	if dw == 0 {
		goto A
	}
	aa = Z
B:
	dx = m.G1
	if dx|aa != 0 {
		goto C
	}
	r = y >> 1
D:
	d2 = m.G1
	if d2 != 0 {
		goto E
	}
	ac = base.B2i32(uint32(x) < 3)
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	z = ac
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ad = x
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	ae = ad
L:
	eB = m.G1
	if eB|ae != 0 {
		goto M
	}
	L = z >> 1
N:
	e6 = m.G1
	if e6 == 0 {
		goto O
	}
	ag = t
	aL = ae
P:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	aM = ag
	bS = L
	ah = aL
T:
	fb = m.G1
	if fb == 0 {
		goto U
	}
	bV = bS
	bW = ah
V:
	D = aM
	E = bV
	bX = bW
W:
	fc = m.G1
	if fc == 0 {
		goto X
	}
	u = bX
	J = s
Y:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	aj = g
aa:
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	aP = aj
ac:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	aQ = aP
ae:
	gd = m.G1
	if gd == 0 {
		A = D
		v = E
		d = aQ
		a6 = u
		B = r
		a7 = J
		goto j
	}
	cb = D
	aR = E
	aS = aQ
	aT = u
	aU = r
	aV = J
af:
	ge = m.G1
	if ge == 0 {
		goto ag
	}
	al = cb
ah:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gi = m.G1
	if gi == 0 {
		goto ak
	}
	cc = al
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
	a0 = aV
al:
	gj = m.G1
	if gj == 0 {
		goto am
	}
	am = cc
an:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	gn = m.G1
	if gn == 0 {
		goto aq
	}
	cd = am
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
ar:
	gp = m.G1
	if gp == 0 {
		goto as
	}
	an = cd
at:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	gt = m.G1
	if gt == 0 {
		goto aw
	}
	ao = an
	R = a1
	S = a2
	ap = a3
	aq = a4
	ar = a5
b:
	gu = m.G1
	if gu != 0 {
		goto ax
	}
	ce = S - R
ay:
	A = ao
	v = R
	d = ce
	a6 = ap
	B = aq
	a7 = ar
j:
	gv = m.G1
	if gv == 0 {
		goto az
	}
	N = a6
	O = a7
aA:
	gw = m.G1
	if gw == 0 {
		goto aB
	}
	P = e
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	at = A
	V = P
	au = c
	av = v
aE:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
	ci = at
aG:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	ck = ci
aI:
	aw = ck
	W = V
	X = au
	Y = av
c:
	gE = m.G1
	if gE == 0 {
		goto aJ
	}
	a8 = aw
	a9 = W
	ba = X
	bb = Y
aK:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 11) != 0 {
		goto aL
	}
	cw = d
aM:
	cx = a8
	cy = a9
	cz = ba
	cA = bb
	bd = cw
aN:
	hb = m.G1
	if hb == 0 {
		goto aO
	}
	be = cx
	az = cy
	aA = cz
	aB = cA
	aC = bd
k:
	hc = m.G1
	if hc == 0 {
		goto aP
	}
	aD = be
aQ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 12) != 0 {
		goto aR
	}
aS:
	hg = m.G1
	if hg == 0 {
		goto aT
	}
	bf = aD
	bg = az
	bh = aA
	bi = aB
	bj = aC
l:
	hh = m.G1
	if hh == 0 {
		goto aU
	}
	bk = bf
aV:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aW
	}
aX:
	hl = m.G1
	if hl == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 36
	cF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	t = cG
	e = cO
	c = cH
	bl = cI
	bm = cJ
	bn = cK
	aE = cL
	bo = cM
	aF = cN
	goto r
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = q
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
s:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	f = cV
	goto t
u:
	cX = m.G0
	bp = cX - 16
	m.G0 = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = base.B2i32(0 < bq)
	g = cY
	x = bq
	G = bp
	goto v
w:
	if aG != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(c+16)))
		c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
		y = c0
		s = bs
		goto x
	}
	br = 0
	ao = t
	R = br
	S = g
	ap = x
	aq = br
	ar = aF
	goto b
y:
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	H = y
a0:
	c9 = m.G1
	if c9 == 2 {
		goto a1
	}
	bu = 0
a2:
	dg = m.G1
	if dg == 0 {
		goto a3
	}
	aH = H
a4:
	di = m.G1
	bw = 0
	if base.B2i32(di == bw)|base.B2i32(bu == bw) != 0 {
		goto a5
	}
a6:
	dk = m.G1
	if dk == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dv = m.G1
	if dv == 1 {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aE
		p = s
		q = 0
		goto a
	}
	Z = aI
	goto z
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	H = c8
	goto a0
a8:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bx
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + by
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aH
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + by
	aI = 0
	goto d
a1:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bu = df
	goto a2
a3:
	if H&1 != 0 {
		goto a9
	}
	if H == 0 {
		goto e
	}
	if H&2 != 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if bv&31 != 10 {
		goto e
	}
	aI = base.B2i32(bv&8192 == 0)
	goto d
a9:
	aI = int32(uint32(H) >> 31)
	goto d
e:
	dh = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = dh
	goto a4
a5:
	bx = 0
	m.StepsLeft = b - 1
	Fn3962(m, aH, 16829442, bx)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto a8
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if Z != 0 {
		cb = t
		aR = y
		aS = g
		aT = x
		aU = Z
		aV = s
		goto af
	}
	aa = base.B2i32(y&1 == 0)
	goto B
C:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 1) != 0 {
		goto ba
	}
	bF = aa
bb:
	r = bF
	goto D
ba:
	dz = m.G1
	if dz == 2 {
		goto bc
	}
	ab = y
bd:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto be
	}
	bz = 0
bf:
	if base.B2i32(dG == 0)|base.B2i32(bz == 0) != 0 {
		goto bg
	}
	bB = ab
bh:
	dQ = m.G1
	if dQ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = 1
	d1 = m.G1
	if d1 == bE {
		h = t
		i = e
		j = c
		k = y
		l = g
		n = x
		o = aa
		p = s
		q = bE
		goto a
	}
	bF = bD
	goto bb
bc:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ab = dF
	goto bd
bj:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bA
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + bC
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ab
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bC
	bD = 0
	goto m
be:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bz = dN
	goto bf
bg:
	bA = 0
	m.StepsLeft = b - 1
	dO = Fn5895(m, ab, bA)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto bj
	}
	bB = dO
	goto bh
bi:
	bD = bB
	goto m
E:
	ac = y
	goto F
G:
	if ac != 0 {
		aM = t
		bS = ac
		ah = x
		goto T
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	z = d4
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto bk
	}
	I = z
bl:
	ed = m.G1
	if ed == 2 {
		goto bm
	}
	bG = 0
bn:
	ek = m.G1
	if ek == 0 {
		goto bo
	}
	aJ = I
bp:
	em = m.G1
	bI = 0
	if base.B2i32(em == bI)|base.B2i32(bG == bI) != 0 {
		goto bq
	}
br:
	eo = m.G1
	if eo == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ez = m.G1
	if ez == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = x
		o = r
		p = s
		q = 2
		goto a
	}
	ad = aK
	goto J
bk:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	I = ec
	goto bl
bt:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bJ
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bK = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bK
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aJ
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bK
	aK = 0
	goto f
bm:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bG = ej
	goto bn
bo:
	if I&1 != 0 {
		goto bu
	}
	if I == 0 {
		goto g
	}
	if I&2 != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if bH&31 != 10 {
		goto g
	}
	aK = base.B2i32(bH&8192 == 0)
	goto f
bu:
	aK = int32(uint32(I) >> 31)
	goto f
g:
	el = *(*int32)(unsafe.Add(a, _consts[61]))
	aJ = el
	goto bp
bq:
	bJ = 0
	m.StepsLeft = b - 1
	Fn3962(m, aJ, 16829442, bJ)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bt
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ad != 0 {
		cc = t
		aW = z
		aX = g
		aY = ad
		aZ = r
		a0 = s
		goto al
	}
	ae = base.B2i32(z&1 == 0)
	goto L
M:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto bv
	}
	bQ = z
bw:
	L = bQ
	goto N
bv:
	eD = m.G1
	if eD == 2 {
		goto bx
	}
	af = z
by:
	eK = m.G1
	eL = m.G1
	if eL == 2 {
		goto bz
	}
	bL = 0
bA:
	if base.B2i32(eK == 0)|base.B2i32(bL == 0) != 0 {
		goto bB
	}
	bN = af
bC:
	eU = m.G1
	if eU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e5 = m.G1
	if e5 == 1 {
		h = t
		i = e
		j = c
		k = z
		l = g
		n = ae
		o = r
		p = s
		q = 3
		goto a
	}
	bQ = bP
	goto bw
bx:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	af = eJ
	goto by
bE:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bM
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bO
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = af
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + bO
	bP = 0
	goto n
bz:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bL = eR
	goto bA
bB:
	bM = 0
	m.StepsLeft = b - 1
	eS = Fn5895(m, af, bM)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto bE
	}
	bN = eS
	goto bC
bD:
	bP = bN
	goto n
O:
	bR = base.B2i32(uint32(L) <= uint32(g))
	if uint32(L) <= uint32(g) {
		D = t
		E = L
		bX = bR
		goto W
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = e7
	aL = bR
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3962(m, ag, 16983649, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		h = ag
		i = e
		j = c
		k = L
		l = g
		n = aL
		o = r
		p = s
		q = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bT = 0
	bU = base.B2i32(ah == 1)
	if ah == 1 {
		ao = aM
		R = bT
		S = g
		ap = bU
		aq = r
		ar = s
		goto b
	}
	bV = bT
	bW = bU
	goto V
X:
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bY = base.B2i32(ai == 2)
	if ai == 2 {
		ao = D
		R = E
		S = g
		ap = ai
		aq = r
		ar = bY
		goto b
	}
	u = ai
	J = bY
	goto Y
Z:
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	K = u
bG:
	fl = m.G1
	if fl == 2 {
		goto bH
	}
	bZ = 0
bI:
	fs = m.G1
	if fs == 0 {
		goto bJ
	}
	aN = K
bK:
	fu = m.G1
	b1 = 0
	if base.B2i32(fu == b1)|base.B2i32(bZ == b1) != 0 {
		goto bL
	}
bM:
	fw = m.G1
	if fw == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		h = D
		i = e
		j = c
		k = E
		l = g
		n = u
		o = r
		p = J
		q = 5
		goto a
	}
	aj = aO
	goto aa
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	K = fk
	goto bG
bO:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + b3
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aN
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + b3
	aO = 0
	goto h
bH:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bZ = fr
	goto bI
bJ:
	if K&1 != 0 {
		goto bP
	}
	if K == 0 {
		goto i
	}
	if K&2 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b0&31 != 10 {
		goto i
	}
	aO = base.B2i32(b0&8192 == 0)
	goto h
bP:
	aO = int32(uint32(K) >> 31)
	goto h
i:
	ft = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = ft
	goto bK
bL:
	b2 = 0
	m.StepsLeft = b - 1
	Fn3962(m, aN, 16829442, b2)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bO
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if aj != 0 {
		cd = D
		a1 = E
		a2 = aj
		a3 = u
		a4 = r
		a5 = J
		goto ar
	}
	b4 = 0
	b5 = base.B2i32(u&1 == b4)
	if b5 != b4 {
		aP = b5
		goto ac
	}
	A = D
	v = E
	d = u >> 1
	a6 = u
	B = r
	a7 = J
	goto j
ad:
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	ak = u
bR:
	fR = m.G1
	fS = m.G1
	if fS == 2 {
		goto bS
	}
	b6 = 0
bT:
	if base.B2i32(fR == 0)|base.B2i32(b6 == 0) != 0 {
		goto bU
	}
	b8 = ak
bV:
	f1 = m.G1
	if f1 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		h = D
		i = e
		j = c
		k = E
		l = aP
		n = u
		o = r
		p = J
		q = 6
		goto a
	}
	aQ = ca
	goto ae
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	ak = fQ
	goto bR
bX:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = b7
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + b9
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ak
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + b9
	ca = 0
	goto o
bS:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	b6 = fY
	goto bT
bU:
	b7 = 0
	m.StepsLeft = b - 1
	fZ = Fn5895(m, ak, b7)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bX
	}
	b8 = fZ
	goto bV
bW:
	ca = b8
	goto o
ag:
	gf = *(*int32)(unsafe.Add(a, _consts[2]))
	al = gf
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3962(m, al, 16984030, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		h = al
		i = e
		j = c
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	am = gk
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16984030, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = am
		i = e
		j = c
		k = aW
		l = aX
		n = aY
		o = aZ
		p = a0
		q = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gq = *(*int32)(unsafe.Add(a, _consts[2]))
	an = gq
	goto at
au:
	m.StepsLeft = b - 1
	Fn3962(m, an, 16984081, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = an
		i = e
		j = c
		k = a1
		l = a2
		n = a3
		o = a4
		p = a5
		q = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ce = S
	goto ay
az:
	cf = d + B
	N = cf
	O = base.B2i32(uint32(cf) < uint32(B))
	goto aA
aB:
	if O != 0 {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	if uint32(e) < uint32(N) {
		be = A
		az = e
		aA = c
		aB = v
		aC = d
		goto k
	}
	as = v + d
	if uint32(as) < uint32(v) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(gx) < uint32(as) {
		bf = A
		bg = as
		bh = c
		bi = v
		bj = d
		goto l
	}
	P = base.B2i32(d == 0)
	goto aC
aD:
	if P != 0 {
		aw = A
		W = P
		X = c
		Y = v
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = v + gz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = T
	U = A + B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = d
	if !(uint32(d) <= 1048575) {
		ch = G + 4
		at = ch
		V = ch
		au = T
		av = U
		goto aE
	}
	cg = base.B2i32(d == 0)
	if d == 0 {
		aw = cg
		W = P
		X = T
		Y = U
		goto c
	}
	base.MemoryCopy(m, U, T, d)
	aw = cg
	W = P
	X = T
	Y = U
	goto c
aF:
	m.StepsLeft = b - 1
	gB = Fn8061(m, 3084, at, 3085, V, 4)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = at
		i = V
		j = au
		k = av
		l = d
		n = N
		o = B
		p = O
		q = 10
		goto a
	}
	ci = gB
	goto aG
aH:
	cj = base.B2i32(1073741823 < uint32(d))
	if 1073741823 < uint32(d) {
		a8 = cj
		a9 = V
		ba = au
		bb = av
		goto aK
	}
	ck = cj
	goto aI
aJ:
	cl = 1
	cm = d << (uint(cl) % 32)
	cx = cm
	cy = W
	cz = X
	cA = Y
	bd = cm | cl
	goto aN
aL:
	cn = 0
	gG = m.G1
	if gG == 2 {
		goto bY
	}
	ax = d
	cp = cn
bZ:
	gN = m.G1
	if gN == 2 {
		goto b0
	}
	cq = cn
b1:
	gU = m.G1
	if gU == 0 {
		goto b2
	}
	ay = cp
b3:
	gW = m.G1
	cr = 0
	if base.B2i32(gW == cr)|base.B2i32(cq == cr) != 0 {
		goto b4
	}
	Q = ay
b5:
	gZ = m.G1
	if gZ == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		h = a8
		i = a9
		j = ba
		k = bb
		l = d
		n = N
		o = B
		p = O
		q = 11
		goto a
	}
	cw = cv
	goto aM
bY:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(co)))
	gM = *(*int32)(unsafe.Add(a, uint32(co)+4))
	ax = gL
	cp = gM
	goto bZ
b7:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ay
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cv = 0
	goto p
b0:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	cq = gT
	goto b1
b2:
	gV = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = gV
	goto b3
b4:
	bc = 1
	m.StepsLeft = b - 1
	gX = Fn3221(m, ay, bc, bc)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == bc {
		goto b7
	}
	Q = gX
	goto b5
b6:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cs&16384 != 0 {
		goto b8
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ax
	ct = 1
b9:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = ct
	cv = Q
	goto p
b8:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs&-16744449 | 32768
	ct = ax
	goto b9
aO:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
aP:
	hd = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = hd
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3962(m, aD, 16983847, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		h = aD
		i = az
		j = aA
		k = aB
		l = aC
		n = N
		o = B
		p = O
		q = 12
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	hi = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = hi
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3962(m, bk, 16983145, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		h = bk
		i = bg
		j = bh
		k = bi
		l = bj
		n = N
		o = B
		p = O
		q = 13
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bn, bo, bp, bq, br, e, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var d, n, h, i, c, al, am, an, ao, bB, bC, bD, bE, bF, bG, bH int32
	var o, bI, bJ, ap, aq, bK, bL, ar, U, as, at, au, av, bM, bN, aw int32
	var bO, bP, V, ax, z, ay, bQ, A, j, W, f, bR, X, bS, Y, az int32
	var aA, bT, Z, aB, bU, aC, B, C, bV, bW, aD, bX, aa, p, D, q int32
	var E, bY, aE, bZ, b0, ab, b1, k, F, G, r, b2, b3, aF, b4, ac int32
	var aG, ad, H, I, b5, b6, aH, b7, aI, aJ, s, aK, aL, b8, aM, aN int32
	var aO, aP, aQ, b9, ca, aR, cb, cc, J, aS, aT, cd, ce, ae, aU, aV int32
	var aW, cf, aX, aY, aZ, a0, a1, a2, t, u, v, w, x, cg, ch, ci int32
	var cj, ck, a3, af, cl, a4, a5, a6, ag, cm, ah, cn, ai, a7, a8, a9 int32
	var co, cp, K, cq, cr, L, N, ba, bb, bc, bd, cs, ct, be, bf, bg int32
	var bh, aj, cu, cv, cw, ak, bi, bj, bk, bl, cx, cy, cz, O, P, Q int32
	var R, S, T, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	var y, bm int64
	l = 0
	bn = m.G1
	if bn == 2 {
		goto g
	}
	d = l0
	n = l1
	h = l2
	i = l3
	c = l4
	al = l
	am = l
	an = l
	ao = l
h:
	bB = m.G1
	if bB == 2 {
		goto i
	}
	o = l
j:
	bI = m.G1
	if bI == 0 {
		goto k
	}
	A = al
	j = am
	W = an
	f = ao
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	p = h
	D = A
	q = j
	E = W
n:
	bY = m.G1
	aE = 0
	if base.B2i32(bY == aE)|base.B2i32(o == aE) != 0 {
		goto o
	}
	ab = D
p:
	b1 = m.G1
	if b1 == 0 {
		aJ = p
		s = ab
		aK = q
		aL = E
		goto q
	}
	k = p
	F = ab
	G = q
	r = E
b:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	ad = k
	H = F
	I = G
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	aI = H
u:
	aJ = ad
	s = aI
	aK = I
	aL = r
q:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	t = n
	u = aJ
	v = s
	w = aK
	x = aL
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
C:
	ck = m.G1
	if ck != 0 {
		goto D
	}
	a3 = 2
E:
	af = a3
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	a5 = t
H:
	a6 = a5
	ag = af
I:
	cm = m.G1
	if cm != 0 {
		goto J
	}
	ah = base.B2i32(c <= 0)
K:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	ak = ah
	bi = u
	bj = v
	bk = w
	bl = ag
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
c:
	cz = m.G1
	if cz == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 36
	br = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bs
	n = bA
	h = bt
	i = bu
	c = bv
	al = bw
	am = bx
	an = by
	ao = bz
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = T
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = f
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 36
	m.StepsLeft = b
	return
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	o = bH
	goto j
k:
	bJ = m.G0
	ap = bJ - 32
	m.G0 = ap
	if c == 0 {
		z = d
		goto d
	}
	if c&1 != 0 {
		goto Q
	}
	U = d
	as = c
R:
	if c == 1 {
		z = U
		goto d
	}
	at = U
	au = as
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	bM = *(*int32)(unsafe.Add(a, uint32(at+av)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+104)))
	aw = *(*int32)(unsafe.Add(a, uint32(bN+av)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aw+86))))
	if bO&32 != 0 {
		goto T
	}
	V = 0
U:
	ax = au - 2
	if ax != 0 {
		at = V
		au = ax
		goto S
	}
	z = V
d:
	ay = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay+86))))
	A = z
	j = ay
	W = base.B2i32(bQ&32 == 0)
	f = ap
	goto l
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq+86))))
	if bK&32 != 0 {
		goto V
	}
	ar = 0
W:
	U = ar
	as = c - 1
	goto R
V:
	bL = *(*int32)(unsafe.Add(a, uint32(aq+104)))
	ar = bL
	goto W
T:
	bP = *(*int32)(unsafe.Add(a, uint32(aw+104)))
	V = bP
	goto U
m:
	if W == 0 {
		goto X
	}
Y:
	y = *(*int64)(unsafe.Add(a, uint32(j+16)))
	Y = base.I32_wrap_i64(y)
	bm = y & 1
	if bm == 0 {
		goto Z
	}
	az = j + 17
aa:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bT = base.B2i32(aA&64 == 0)
	if aA&64 == 0 {
		k = h
		F = Y
		G = j
		r = bT
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aB = base.I32_wrap_i64(bm)
	if aB == 0 {
		goto ab
	}
	aC = base.B2i32(y&16384 == 0)
	if y&16384 == 0 {
		B = aC
		C = 0
		goto e
	}
	B = aC
	C = base.I32_wrap_i64(int64(uint64(y)>>40))&255 - 1
e:
	bV = base.B2i32(Z-C != i)
	if Z-C != i {
		k = h
		F = bV
		G = Z
		r = B
		goto b
	}
	if h != 0 {
		goto ac
	}
	aD = -1
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c<<(uint(aa)%32) | aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i<<(uint(aa)%32) + 5
	p = f + 16
	D = aD
	q = bX
	E = B
	goto n
X:
	X = *(*int32)(unsafe.Add(a, uint32(j+108)))
	bS = base.B2i32(X != A)
	if X != A {
		k = h
		F = bS
		G = j
		r = X
		goto b
	}
	goto Y
Z:
	az = Y
	goto aa
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	B = aB
	C = bU
	goto e
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = bW >> 15
	goto ad
o:
	m.StepsLeft = b - 1
	bZ = Fn5386(m, d, D, q, 31, 2, p)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		O = n
		P = p
		Q = D
		R = q
		S = E
		T = 0
		goto a
	}
	ab = bZ
	goto p
r:
	if k != 0 {
		goto ae
	}
	aF = -1
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c<<(uint(ac)%32) | ac
	aG = i<<(uint(ac)%32) + 5
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	ad = aG
	H = aF
	I = b4
	goto s
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = b3 >> 15
	goto af
t:
	m.StepsLeft = b - 1
	b6 = Fn5386(m, d, H, I, 29, 2, f)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b7 = m.G1
	if b7 == aH {
		O = n
		P = ad
		Q = H
		R = I
		S = r
		T = aH
		goto a
	}
	aI = b6
	goto u
v:
	aM = n + 12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM))) = s
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = s
	if c <= 0 {
		ae = d
		goto f
	}
	if c != 1 {
		goto ag
	}
	aT = d
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+104)))
	ae = ce
f:
	aU = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aV = aU - -64
	aW = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if 20 <= uint32(aW+3) {
		goto ai
	}
	aX = aV
aj:
	aY = 1
	aZ = aW - i
	a0 = aX + int32(uint32(aZ)>>2)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a2 = aZ << (uint(aY) % 32) & 6
	t = a1
	u = a0
	v = a2
	w = int32(uint32(a1)>>(uint(a2)%32)) & 3
	x = aY
	goto w
ag:
	aO = d
	aP = c & 2147483646
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+104)))
	aR = *(*int32)(unsafe.Add(a, uint32(ca+aQ)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aR+86))))
	if cb&32 != 0 {
		goto al
	}
	J = 0
am:
	aS = aP - 2
	if aS != 0 {
		aO = J
		aP = aS
		goto ak
	}
	if c&1 == 0 {
		ae = J
		goto f
	}
	aT = J
	goto ah
al:
	cc = *(*int32)(unsafe.Add(a, uint32(aR+104)))
	J = cc
	goto am
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = cf
	goto aj
x:
	switch w - 1 {
	case 0:
		goto C
	case 1:
		a6 = t
		ag = x
		goto I
	case 2:
	default:
		af = x
		goto F
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn3982(m, 16882142, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a3 = x
	goto E
G:
	a4 = int32(int64(int32(int64(int32(3)<<(uint(v)%32))^int64(int32(-1)))&t) | int64(af<<(uint(v)%32)))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a4)
	a5 = a4
	goto H
J:
	ah = a6
	goto K
L:
	if ah != 0 {
		goto c
	}
	if c != 1 {
		goto an
	}
	ba = u
	bb = d
	bc = w
	bd = ag
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+104)))
	be = ba
	bf = ct
	bg = bc
	bh = bd
ap:
	aj = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	cv = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(cu+(cv-i)<<2)))
	ak = cw
	bi = be
	bj = aj
	bk = bg
	bl = bh
	goto M
an:
	ai = c & 1
	a7 = d
	a8 = c & 2147483646
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	co = *(*int32)(unsafe.Add(a, uint32(a7+a9)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+104)))
	K = *(*int32)(unsafe.Add(a, uint32(cp+a9)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K+86))))
	if cq&32 != 0 {
		goto ar
	}
	L = 0
as:
	N = a8 - 2
	if N != 0 {
		a7 = L
		a8 = N
		goto aq
	}
	if ai == 0 {
		be = ai
		bf = L
		bg = N
		bh = K
		goto ap
	}
	ba = ai
	bb = L
	bc = N
	bd = K
	goto ao
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(K+104)))
	L = cr
	goto as
N:
	m.StepsLeft = b - 1
	Fn5396(m, d, c, ak)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		O = ak
		P = bi
		Q = bj
		R = bk
		S = bl
		T = 3
		goto a
	}
	goto c
O:
	m.G0 = f + 32
	goto P
}
func Fn5877(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dZ, d0, d1, d2, d3, P, d4, d5, d6, d7, c, s, bd, ce, d8 int32
	var d9, ea, eb, ec, ed, ee, d, ef, k, eg, eh, cf, be, bf, Q, bg int32
	var ei, cg, ej, ek, bh, el, ap, ch, em, ci, R, bi, en, eo, cj, ep int32
	var bj, eq, bk, bl, er, es, et, bm, eu, aq, ck, ev, cl, ar, bn, ew int32
	var ex, ey, bo, ez, cm, cn, co, S, eA, as, eB, cp, cq, T, cr, eC int32
	var bp, eD, cs, ct, at, cu, cv, cw, au, bq, br, bs, eE, bt, eF, eG int32
	var eH, eI, eJ, bu, eK, eL, eM, U, cx, cy, eN, eO, eP, eQ, eR, eS int32
	var eT, cz, eU, cA, eV, av, aw, eW, cB, bv, eX, eY, w, eZ, bw, cC int32
	var e0, cD, cE, e1, e2, e3, e4, e5, e6, bx, e7, e8, e9, cF, fa, by int32
	var fb, D, cG, E, cH, fc, bz, bA, cI, cJ, bB, cK, cL, bC, V, ax int32
	var fd, bD, fe, ff, fg, fh, fi, bE, fj, fk, fl, W, cM, cN, fm, fn int32
	var fo, fp, fq, fr, fs, cO, ft, cP, fu, ay, az, fv, cQ, bF, fw, fx int32
	var x, fy, bG, cR, fz, cS, cT, fA, fB, fC, fD, fE, fF, bH, fG, fH int32
	var fI, cU, fJ, bI, fK, aA, X, Y, Z, fL, fM, aB, fN, fO, fP, F int32
	var bJ, G, aC, fQ, aD, fR, aE, cV, cW, cX, fS, aF, bK, bL, fT, fU int32
	var fV, aa, cY, bM, fW, cZ, bN, bO, bP, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, aG, f5, f6, f7, f8, f9, ga, gb, bQ, gc, c0, gd, ge, H, gf int32
	var gg, gh, gi, c1, gj, c2, gk, c3, c4, gl, gm, gn, gp, gq, c5, gr int32
	var gs, gt, gu, gv, c6, gw, c7, ab, bR, I, ac, gx, aH, gy, bS, gz int32
	var gA, gB, gC, gD, aI, gE, gF, gG, gH, J, y, c8, c9, gI, gJ, gK int32
	var gL, gM, gN, gO, ad, gP, gQ, da, n, aJ, gR, db, gS, dc, gT, gU int32
	var bT, gV, p, gW, ae, gX, gY, gZ, g0, dd, g1, bU, g2, af, g3, aK int32
	var aL, g4, g5, g6, g7, g8, aM, g9, de, ha, hb, df, bV, hc, aN, aO int32
	var aP, aQ, hd, he, hf, hg, hh, hi, aR, hj, hk, hl, dg, hm, aS, hn int32
	var bW, ho, hp, hq, hr, hs, aT, ht, hu, hv, hw, K, z, dh, di, hx int32
	var hy, hz, hA, hB, hC, hD, ag, hE, hF, dj, o, aU, hG, dk, hH, dl int32
	var hI, hJ, bX, hK, q, hL, ah, hM, hN, hO, hP, dm, hQ, bY, hR, ai int32
	var hS, aV, aW, hT, hU, hV, hW, hX, aX, hY, dn, hZ, h0, do, bZ, h1 int32
	var aY, aZ, a0, a1, h2, h3, h4, h5, h6, h7, a2, h8, h9, ia, dp, ib int32
	var dq, l, t, r, b0, ic, dr, id, aj, ds, ie, ig, ih, b1, ii, dt int32
	var ij, a3, ik, b2, il, im, in, io, ip, iq, du, ir, is, a4, b3, it int32
	var iu, iv, iw, ix, iy, iz, iA, dv, iB, iC, dw, iD, iE, iF, iG, iH int32
	var iI, iJ, dx, iK, iL, iM, dy, iN, dz, u, iO, iP, iQ, L, iR, a5 int32
	var iS, dA, dB, dC, dD, dE, b4, a6, iT, b5, iU, iV, iW, iX, iY, b6 int32
	var iZ, i0, i1, ak, dF, dG, i2, i3, i4, i5, i6, i7, i8, dH, i9, dI int32
	var ja, a7, a8, jb, dJ, b7, jc, jd, A, je, b8, dK, jf, dL, dM, jg int32
	var jh, ji, jj, jk, jl, b9, jm, jn, jo, dN, jp, ca, jq, dO, a9, jr int32
	var js, jt, ju, jv, jw, jx, jy, ba, jz, jA, jB, jC, jD, jE, jF, cb int32
	var jG, dP, jH, jI, N, jJ, jK, jL, jM, dQ, jN, dR, jO, dS, dT, jP int32
	var jQ, jR, jS, jT, dU, jU, jV, jW, jX, jY, dV, jZ, dW, cc, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, al, j7, j8, j9 int32
	var ka, v, dX, bb, cd, dY, am, B, an, O, ao, C, j float64
	_ = eC
	bc = 0
	dZ = m.G1
	if dZ == 2 {
		goto x
	}
	c = l0
	s = l1
	bd = bc
	ce = bc
	v = float64(0)
y:
	d8 = m.G1
	if d8 == 2 {
		goto z
	}
	d = bc
A:
	ef = m.G1
	if ef != 0 {
		goto B
	}
	k = c & 1
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	Q = s
	bg = bd
E:
	ei = m.G1
	cg = 0
	if base.B2i32(ei == cg)|base.B2i32(d == cg) != 0 {
		goto F
	}
	bh = bg
G:
	el = m.G1
	if el == 0 {
		F = c
		bJ = Q
		G = bh
		aC = k
		O = v
		goto h
	}
	ap = Q
	ch = bh
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	R = ap
	bi = ch
	bb = v
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bj = bi
L:
	eq = m.G1
	if eq == 0 {
		co = R
		S = bj
		B = bb
		goto M
	}
	bk = R
	bl = bj
	cd = bb
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bm = bl
P:
	eu = m.G1
	if eu != 0 {
		goto Q
	}
	dY = base.F64_convert_i32_s(bm)
R:
	aq = bk
	ck = bm
	am = dY
S:
	ev = m.G1
	if ev == 0 {
		goto T
	}
	ar = aq
	bn = ck
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	bo = bn
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	cn = ar
Y:
	co = cn
	S = bo
	B = am
M:
	eA = m.G1
	if eA != 0 {
		goto Z
	}
	as = base.B2i32(S&1 == 0)
aa:
	eB = m.G1
	if eB == 0 {
		goto ab
	}
	au = c
	bq = as
	br = S
	bs = k
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	by = au
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	D = by
	cG = bq
	E = br
	cH = bs
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
	bC = D
	V = cG
	ax = cH
ai:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bI = bC
ak:
	fK = m.G1
	if fK == 0 {
		ab = bI
		bR = V
		I = E
		ac = ax
		ao = B
		goto i
	}
	aA = bI
	X = V
	Y = E
	Z = ax
	an = B
e:
	fL = m.G1
	if fL == 0 {
		goto al
	}
	aB = aA
am:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fP = m.G1
	if fP == 0 {
		goto ap
	}
	F = aB
	bJ = X
	G = Y
	aC = Z
	O = an
h:
	fQ = m.G1
	if fQ != 0 {
		goto aq
	}
	aD = F & 2
ar:
	fR = m.G1
	if fR == 0 {
		goto as
	}
	aF = F
	bK = aD
	bL = aC
at:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fV = m.G1
	if fV == 0 {
		goto aw
	}
	aa = aF
	cY = bK
	bM = bL
ax:
	fW = m.G1
	if fW == 0 {
		goto ay
	}
	bO = cY
	bP = bM
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	c7 = aa
aB:
	ab = c7
	bR = bO
	I = G
	ac = bP
	ao = O
i:
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aH = 1
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aS = ab
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dq = aS
aH:
	l = dq
	t = aH
	r = I
	b0 = ac
	C = ao
j:
	ic = m.G1
	dr = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	aj = base.B2i32(l&dr == 0)
aJ:
	if aj != 0 {
		goto aK
	}
	ds = dr
aL:
	if ds != 0 {
		goto aM
	}
	dt = aj
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b2 = dt
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dz = b2
aR:
	u = dz
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	L = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	a5 = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b4 = a5
	a6 = L
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ca = b4
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dO = ca
	a9 = a6
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dW = a9
a3:
	cc = dW
k:
	j0 = m.G1
	if j0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 24
	d3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(P)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = d4
	s = d7
	bd = d5
	ce = d6
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
	m.StepsLeft = b
	return 0
z:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	d = ee
	goto A
B:
	k = ce
	goto C
D:
	if k != 0 {
		ap = s
		ch = bd
		goto H
	}
	eh = base.B2i32(c == 0)
	if c == 0 {
		aA = c
		X = s
		Y = eh
		Z = k
		an = v
		goto e
	}
	cf = c & 2
	if cf != 0 {
		aA = c
		X = s
		Y = cf
		Z = k
		an = v
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&31 != 10 {
		aA = c
		X = s
		Y = be
		Z = k
		an = v
		goto e
	}
	bf = be & 8192
	if bf != 0 {
		bk = s
		bl = bf
		cd = v
		goto N
	}
	Q = 0 - s
	bg = bf
	goto E
F:
	m.StepsLeft = b - 1
	ej = Fn5878(m, 10, Q)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = c
		f = Q
		g = bg
		h = k
		j = v
		i = 0
		goto a
	}
	bh = ej
	goto G
I:
	dX = float64(4)
	ci = base.B2i32(0 <= c)
	if 0 <= c {
		aq = ap
		ck = ci
		am = dX
		goto S
	}
	R = 0 - ap
	bi = ci
	bb = dX
	goto J
K:
	m.StepsLeft = b - 1
	eo = Fn5878(m, 10, R)
	a = m.M
	b = m.StepsLeft
	cj = 1
	ep = m.G1
	if ep == cj {
		e = c
		f = R
		g = bi
		h = k
		j = bb
		i = cj
		goto a
	}
	bj = eo
	goto L
O:
	m.StepsLeft = b - 1
	es = Fn3310(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = c
		f = bk
		g = bl
		h = k
		j = cd
		i = 2
		goto a
	}
	bm = es
	goto P
Q:
	dY = cd
	goto R
T:
	cl = 1
	if base.F64_lt(am, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cc = cl
		goto k
	}
	ar = 0 - aq
	bn = cl
	goto U
V:
	m.StepsLeft = b - 1
	ex = Fn5878(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		e = c
		f = ar
		g = bn
		h = k
		j = am
		i = 3
		goto a
	}
	bo = ex
	goto W
X:
	cm = base.B2i32(k == 0)
	if k == 0 {
		F = c
		bJ = cm
		G = bo
		aC = k
		O = am
		goto h
	}
	cn = cm
	goto Y
Z:
	as = co
	goto aa
ab:
	if as != 0 {
		D = c
		cG = as
		E = S
		cH = k
		goto ag
	}
	cp = 1
	cq = S >> (uint(cp) % 32)
	T = c >> (uint(cp) % 32)
	cr = cq + (T ^ -1)
	eC = base.B2i32(T < 0)
	if T < 0 {
		goto a5
	}
	bp = T
a6:
	eD = base.I32_rem_s(bp, cq)
	cs = bp - eD
	ct = 0 - cs
	if T < 0 {
		goto a7
	}
	at = cs
a8:
	cu = 0
	cv = base.B2i32(at+1073741824 < cu)
	if cv == cu {
		goto a9
	}
	au = at
	bq = cv
	br = ct
	bs = cr
	goto ac
a5:
	bp = cr
	goto a6
a7:
	at = ct
	goto a8
a9:
	cw = 1
	m.StepsLeft = b
	return at<<(uint(cw)%32) | cw
ad:
	bt = 0
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	U = au
	cx = bt
	cy = bt
bb:
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	cz = bt
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	av = cx
	aw = cy
bf:
	eW = m.G1
	cB = 0
	if base.B2i32(eW == cB)|base.B2i32(cz == cB) != 0 {
		goto bg
	}
	w = av
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		e = au
		f = bq
		g = br
		h = bs
		j = B
		i = 4
		goto a
	}
	by = cF
	goto ae
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bu)))
	eL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	U = eK
	cx = eL
	cy = eM
	goto bb
bj:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = U
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aw
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cF = 0
	goto l
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cz = eT
	goto bd
be:
	cA = U >> 31
	eV = *(*int32)(unsafe.Add(a, _consts[59]))
	av = eV
	aw = cA ^ U - cA
	goto bf
bg:
	bv = 1
	m.StepsLeft = b - 1
	eX = Fn3221(m, av, bv, bv)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bv {
		goto bj
	}
	w = eX
	goto bh
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw&16384 != 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aw
	cD = bw
	cE = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = cE
	if U < 0 {
		goto bm
	}
bn:
	cF = w
	goto l
bk:
	cC = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	cD = cC
	cE = aw
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(w))) = cD & -8193
	goto bn
af:
	m.StepsLeft = b
	return by
ah:
	bz = 0
	bA = base.B2i32(bz <= D)
	if bz <= D {
		l = D
		t = bz
		r = E
		b0 = bA
		C = B
		goto j
	}
	cI = 0
	cJ = D >> 1
	bB = cI - cJ
	cK = base.B2i32(cJ == -1073741824)
	if cK != cI {
		bC = cK
		V = bB
		ax = bA
		goto ai
	}
	cL = 1
	ab = bB<<(uint(cL)%32) | cL
	bR = bB
	I = E
	ac = bA
	ao = B
	goto i
aj:
	bD = 0
	fe = m.G1
	if fe == 2 {
		goto bo
	}
	W = V
	cM = bD
	cN = bD
bp:
	fm = m.G1
	if fm == 2 {
		goto bq
	}
	cO = bD
br:
	ft = m.G1
	if ft == 0 {
		goto bs
	}
	ay = cM
	az = cN
bt:
	fv = m.G1
	cQ = 0
	if base.B2i32(fv == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bu
	}
	x = ay
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fJ = m.G1
	if fJ == 1 {
		e = bC
		f = V
		g = E
		h = ax
		j = B
		i = 5
		goto a
	}
	bI = cU
	goto ak
bo:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bE)))
	fk = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	W = fj
	cM = fk
	cN = fl
	goto bp
bx:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = az
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	cU = 0
	goto m
bq:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cO = fs
	goto br
bs:
	cP = W >> 31
	fu = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = fu
	az = cP ^ W - cP
	goto bt
bu:
	bF = 1
	m.StepsLeft = b - 1
	fw = Fn3221(m, ay, bF, bF)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bF {
		goto bx
	}
	x = fw
	goto bv
bw:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if bG&16384 != 0 {
		goto by
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = az
	cS = bG
	cT = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cT
	if W < 0 {
		goto bA
	}
bB:
	cU = x
	goto m
by:
	cR = bG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	cS = cR
	cT = az
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(x))) = cS & -8193
	goto bB
al:
	fM = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = fM
	goto am
an:
	m.StepsLeft = b - 1
	Fn3962(m, aB, 16829442, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = aB
		f = X
		g = Y
		h = Z
		j = an
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aD = bJ
	goto ar
as:
	if aD == 0 {
		goto bC
	}
	cW = aD
	cX = aC
bD:
	fS = *(*int32)(unsafe.Add(a, _consts[61]))
	aF = fS
	bK = cW
	bL = cX
	goto at
bC:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	cV = base.B2i32(aE&31 == 10)
	if aE&31 == 10 {
		aa = F
		cY = cV
		bM = aE
		goto ax
	}
	cW = cV
	cX = aE
	goto bD
au:
	m.StepsLeft = b - 1
	Fn3962(m, aF, 16829442, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = aF
		f = bK
		g = G
		h = bL
		j = O
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cZ = 0
	bN = bM & 8192
	if bN != 0 {
		l = aa
		t = cZ
		r = G
		b0 = bN
		C = O
		goto j
	}
	bO = cZ
	bP = bN
	goto az
aA:
	fY = m.G1
	if fY == 2 {
		goto bE
	}
	aG = aa
bF:
	f5 = m.G1
	if f5 == 2 {
		goto bG
	}
	bQ = 0
bH:
	gc = m.G1
	c0 = 0
	if base.B2i32(gc == c0)|base.B2i32(bQ == c0) != 0 {
		goto bI
	}
	H = aG
bJ:
	gf = m.G1
	if gf == 0 {
		goto bK
	}
bL:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bQ == 1) != 0 {
		goto bM
	}
	c2 = H
bN:
	gk = m.G1
	if gk == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
		e = aa
		f = bO
		g = G
		h = bP
		j = O
		i = 8
		goto a
	}
	c7 = c6
	goto aB
bE:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	aG = f4
	goto bF
o:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = c4
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + c5
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = c3
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + c5
	c6 = 0
	goto n
bG:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bQ = gb
	goto bH
bI:
	m.StepsLeft = b - 1
	gd = Fn3233(m, aG)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		c3 = aG
		c4 = 0
		goto o
	}
	H = gd
	goto bJ
bK:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gg ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gi = Fn3236(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gj = m.G1
	if gj == c1 {
		c3 = H
		c4 = c1
		goto o
	}
	c2 = gi
	goto bN
bO:
	c6 = c2
	goto n
aC:
	aH = bR
	goto aD
aE:
	bS = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	J = ab
	y = I
	c8 = bS
	c9 = bS
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ad = bS
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c8
	aJ = c9
bU:
	gR = m.G1
	if aJ != 0 {
		goto bV
	}
	db = 1
bW:
	if db != 0 {
		goto bX
	}
	p = J
bY:
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ae = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ad == 1) != 0 {
		goto b3
	}
	bU = p
b4:
	g2 = m.G1
	if g2 == 0 {
		bV = bU
		goto p
	}
	af = bU
f:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aK = af
	aL = y
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ad == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aM = aK
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ad == 3) != 0 {
		goto cb
	}
	df = aM
cc:
	bV = df
p:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		e = ab
		f = aH
		g = I
		h = ac
		j = ao
		i = 9
		goto a
	}
	aS = dg
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	gF = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = gE
	y = gH
	c8 = gF
	c9 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aQ
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	dg = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ad = gO
	goto bS
bT:
	gQ = m.G0
	da = gQ - 16
	m.G0 = da
	n = da
	aJ = base.B2i32(J&1 == 0)
	goto bU
bV:
	db = gR
	goto bW
bX:
	gS = m.G1
	dc = 0
	if base.B2i32(gS == dc)|base.B2i32(ad == dc) != 0 {
		goto ce
	}
	bT = J
cf:
	gV = m.G1
	if gV == 0 {
		bV = bT
		goto p
	}
	p = bT
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn5887(m, J, y)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aN = J
		aO = y
		aP = aJ
		aQ = 0
		goto c
	}
	bT = gT
	goto cf
bZ:
	ae = aJ
	goto b0
b1:
	if ae != 0 {
		af = p
		goto f
	}
	if p&2 != 0 {
		af = p
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		af = p
		goto f
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn3278(m, p, y)
	a = m.M
	b = m.StepsLeft
	dd = 1
	g1 = m.G1
	if g1 == dd {
		aN = p
		aO = y
		aP = ae
		aQ = dd
		goto c
	}
	bU = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	aK = n + 12
	aL = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5852(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aN = aK
		aO = aL
		aP = ae
		aQ = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = g8
	goto ca
cb:
	de = 1
	m.StepsLeft = b - 1
	ha = Fn8594(m, aM, 43, de, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == de {
		aN = aM
		aO = aL
		aP = ae
		aQ = 3
		goto c
	}
	df = ha
	goto cc
cd:
	m.G0 = n + 16
	dg = bV
	goto q
aG:
	bW = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	K = aS
	z = 3
	dh = bW
	di = bW
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	ag = bW
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = dh
	aU = di
cl:
	hG = m.G1
	if aU != 0 {
		goto cm
	}
	dk = 1
cn:
	if dk != 0 {
		goto co
	}
	q = K
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ah = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(ag == 1) != 0 {
		goto cu
	}
	bY = q
cv:
	hR = m.G1
	if hR == 0 {
		bZ = bY
		goto r
	}
	ai = bY
g:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aV = ai
	aW = z
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ag == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	aX = aV
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ag == 3) != 0 {
		goto cC
	}
	do = aX
cD:
	bZ = do
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = aS
		f = aH
		g = I
		h = ac
		j = ao
		i = 10
		goto a
	}
	dq = dp
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	hu = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = ht
	z = hw
	dh = hu
	di = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a1
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dp = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ag = hD
	goto cj
ck:
	hF = m.G0
	dj = hF - 16
	m.G0 = dj
	o = dj
	aU = base.B2i32(K&1 == 0)
	goto cl
cm:
	dk = hG
	goto cn
co:
	hH = m.G1
	dl = 0
	if base.B2i32(hH == dl)|base.B2i32(ag == dl) != 0 {
		goto cF
	}
	bX = K
cG:
	hK = m.G1
	if hK == 0 {
		bZ = bX
		goto r
	}
	q = bX
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn5888(m, K, z)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aY = K
		aZ = z
		a0 = aU
		a1 = 0
		goto d
	}
	bX = hI
	goto cG
cq:
	ah = aU
	goto cr
cs:
	if ah != 0 {
		ai = q
		goto g
	}
	if q&2 != 0 {
		ai = q
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ai = q
		goto g
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn3283(m, q, z)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hQ = m.G1
	if hQ == dm {
		aY = q
		aZ = z
		a0 = ah
		a1 = dm
		goto d
	}
	bY = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	aV = o + 12
	aW = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn5852(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		aY = aV
		aZ = aW
		a0 = ah
		a1 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = hX
	goto cB
cC:
	dn = 1
	m.StepsLeft = b - 1
	hZ = Fn8594(m, aX, 45, dn, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dn {
		aY = aX
		aZ = aW
		a0 = ah
		a1 = 3
		goto d
	}
	do = hZ
	goto cD
cE:
	m.G0 = o + 16
	dp = bZ
	goto s
aI:
	aj = b0
	goto aJ
aK:
	ds = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b1 = aj
cI:
	ii = m.G1
	if ii == 0 {
		u = b1
		goto b
	}
	dt = b1
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn5881(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = t
		g = r
		h = aj
		j = C
		i = 11
		goto a
	}
	b1 = ig
	goto cI
aO:
	a3 = 2
	if l == 0 {
		u = a3
		goto b
	}
	if l&2 != 0 {
		u = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a3
		goto b
	}
	b2 = a3
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a4 = l
	b3 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dv = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dv == 0) != 0 {
		goto cN
	}
	dw = a4
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = t
		g = r
		h = b2
		j = C
		i = 12
		goto a
	}
	dz = dy
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(du)))
	is = *(*int32)(unsafe.Add(a, uint32(du)+4))
	a4 = ir
	b3 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a4
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = b3
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dy = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dv = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn3288(m, a4, b3, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	dw = iB
	goto cO
cP:
	dy = dw
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn5882(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = t
		g = r
		h = u
		j = C
		i = 13
		goto a
	}
	L = iP
	goto aT
aU:
	if t == 0 {
		cc = L
		goto k
	}
	a5 = base.B2i32(L&1 == 0)
	goto aV
aW:
	if a5 != 0 {
		dO = a5
		a9 = L
		goto a1
	}
	dA = 0
	dB = L >> 1
	dC = dA - dB
	dD = base.B2i32(dB == -1073741824)
	if dD != dA {
		b4 = dD
		a6 = dC
		goto aX
	}
	dE = 1
	m.StepsLeft = b
	return dC<<(uint(dE)%32) | dE
aY:
	b5 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	ak = a6
	dF = b5
	dG = b5
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dH = b5
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	a7 = dF
	a8 = dG
cW:
	jb = m.G1
	dJ = 0
	if base.B2i32(jb == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cX
	}
	A = a7
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b4
		f = t
		g = a6
		h = u
		j = C
		i = 14
		goto a
	}
	ca = dN
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ak = iZ
	dF = i0
	dG = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a8
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dN = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dH = i8
	goto cU
cV:
	dI = ak >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[59]))
	a7 = ja
	a8 = dI ^ ak - dI
	goto cW
cX:
	b7 = 1
	m.StepsLeft = b - 1
	jc = Fn3221(m, a7, b7, b7)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == b7 {
		goto c0
	}
	A = jc
	goto cY
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b8&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = a8
	dL = b8
	dM = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dM
	if ak < 0 {
		goto c3
	}
c4:
	dN = A
	goto u
c1:
	dK = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	dL = dK
	dM = a8
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(A))) = dL & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ca
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	ba = a9
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cb = 0
c8:
	jG = m.G1
	dP = 0
	if base.B2i32(jG == dP)|base.B2i32(cb == dP) != 0 {
		goto c9
	}
	N = ba
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cb == 1) != 0 {
		goto dd
	}
	dR = N
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dO
		f = t
		g = a9
		h = u
		j = C
		i = 15
		goto a
	}
	dW = dV
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ba = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dT
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dU
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dS
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dU
	dV = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cb = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn3233(m, ba)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dS = ba
		dT = 0
		goto w
	}
	N = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn3236(m, N)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	jN = m.G1
	if jN == dQ {
		dS = N
		dT = dQ
		goto w
	}
	dR = jM
	goto de
df:
	dV = dR
	goto v
a4:
	m.StepsLeft = b
	return cc
}
func Fn5883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dP, dQ, dR, dS, dT, D, dU, dV, dW, dX, dY, an, ao, bT, bU int32
	var S, dZ, d0, d1, d2, d3, d4, d5, g, d6, d7, bV, T, k, d8, bW int32
	var d9, ap, aq, ea, bX, a9, eb, ec, ed, ee, ef, E, eg, eh, ei, ej int32
	var ek, el, ba, ar, as, at, bY, bZ, em, en, eo, ep, eq, er, es, bb int32
	var et, eu, bc, b0, ev, ew, ex, au, av, bd, ey, b1, b2, ez, eA, l int32
	var eB, eC, b3, aw, ax, be, eD, b4, b5, b6, eE, b7, b8, b9, ca, eF int32
	var cb, eG, eH, cc, cd, ce, cf, eI, eJ, eK, eL, eM, eN, F, eO, eP int32
	var eQ, cg, eR, e, eS, eT, ch, bf, eU, ci, eV, eW, G, h, eX, ay int32
	var eY, U, cj, bg, eZ, az, e0, ck, H, y, e1, e2, bh, cl, cm, e3 int32
	var aA, aB, aC, e4, bi, e5, e6, e7, e8, e9, I, fa, fb, fc, fd, fe int32
	var ff, bj, aD, aE, aF, cn, co, fg, fh, fi, fj, fk, fl, fm, bk, fn int32
	var fo, bl, cp, fp, fq, fr, aG, aH, bm, fs, cq, cr, ft, fu, n, fv int32
	var fw, cs, aI, aJ, bn, fx, ct, cu, cv, fy, cw, cx, cy, cz, fz, cA int32
	var fA, fB, cB, cC, cD, cE, fC, fD, fE, fF, fG, fH, J, fI, fJ, fK int32
	var cF, fL, f, fM, cG, fN, K, o, bo, fO, fP, aK, cH, fQ, fR, fS int32
	var fT, fU, fV, bp, fW, fX, fY, aL, z, bq, fZ, f0, f1, f2, f3, f4 int32
	var f5, V, f6, cI, f7, f8, W, f9, ga, cJ, gb, br, gc, gd, ge, gf int32
	var gg, bs, gh, gi, gj, X, cK, cL, gk, gl, gm, gn, gp, gq, gr, cM int32
	var gs, cN, gt, aM, aN, gu, cO, bt, gv, gw, A, gx, bu, cP, gy, cQ int32
	var cR, gz, gA, gB, gC, gD, gE, bv, gF, gG, gH, cS, cT, gI, cU, cV int32
	var aO, gJ, gK, gL, aP, gM, bw, gN, gO, gP, gQ, gR, Y, gS, gT, gU int32
	var p, cW, cX, gV, gW, gX, gY, gZ, g0, g1, L, g2, cY, bx, q, g3 int32
	var g4, cZ, c0, g5, i, g6, N, Z, g7, c1, g8, g9, ha, aa, hb, c2 int32
	var hc, hd, he, hf, hg, by, hh, ab, ac, hi, hj, hk, hl, hm, c3, hn int32
	var ad, ae, af, ho, hp, hq, hr, hs, ht, ag, hu, hv, hw, bz, hx, c4 int32
	var hy, aQ, aR, aS, hz, hA, hB, hC, hD, hE, bA, hF, hG, hH, c5, hI int32
	var bB, hJ, c6, hK, c7, hL, aT, aU, hM, bC, hN, hO, hP, hQ, hR, O int32
	var hS, hT, hU, hV, hW, hX, bD, aV, aW, aX, c8, c9, hY, hZ, h0, h1 int32
	var h2, h3, h4, bE, h5, h6, bF, da, h7, h8, h9, aY, aZ, bG, ia, db int32
	var dc, ib, ic, r, id, ie, dd, a0, a1, bH, ig, de, df, dg, ih, dh int32
	var di, dj, dk, ii, dl, ij, ik, dm, dn, do, dp, il, im, in, io, ip int32
	var iq, P, ir, is, it, dq, iu, j, iv, iw, dr, ds, ah, bI, bJ, ix int32
	var iy, iz, dt, ai, bK, bL, iA, a2, iB, iC, du, dv, bM, iD, dw, iE int32
	var iF, iG, iH, iI, dx, iJ, bN, iK, iL, iM, iN, iO, iP, iQ, bO, iR int32
	var dy, iS, iT, a3, iU, iV, dz, iW, dA, iX, dB, dC, iY, iZ, i0, i1 int32
	var i2, i3, dD, i4, i5, i6, dE, i7, dF, aj, i8, dG, i9, ja, jb, dH int32
	var c, jc, s, t, u, v, w, jd, je, jf, jg, jh, ji, Q, jj, jk int32
	var jl int32
	var jm, dI, dJ, d, jn, dK, jo, jp, ak, R, jq, a4, jr, a5, a6, a7 float64
	var a8, js, bP, al, am, dL, dM, dN, bQ, bR, dO, B, jt, bS, x float64
	_ = jn
	C = 0
	dP = m.G1
	if dP == 2 {
		goto x
	}
	an = l0
	ao = l1
	bT = C
	bU = C
	S = C
	dI = float64(0)
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	g = C
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	T = bT
	k = bU
	d = dI
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	ap = an
	aq = ao
E:
	ea = m.G1
	bX = 0
	if base.B2i32(ea == bX)|base.B2i32(g == bX) != 0 {
		goto F
	}
	e = ap
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	bf = aq
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	eW = m.G1
	if eW == 0 {
		c = e
		goto a
	}
	G = e
	h = bf
L:
	eX = m.G1
	if eX != 0 {
		goto M
	}
	ay = base.B2i32(h <= 0)
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	H = ay
	y = S
P:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	aA = G
	aB = h
	aC = H
R:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	f = aA
T:
	fM = m.G1
	if fM == 0 {
		goto U
	}
	K = f
	o = aB
	bo = aC
k:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto V
	}
	aK = base.B2i32(uint32(o) < 15)
W:
	if aK != 0 {
		goto X
	}
	cH = 1
Y:
	if cH != 0 {
		goto Z
	}
	c6 = K
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	aT = c6
	aU = aK
ac:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	j = aT
ae:
	iv = m.G1
	if iv == 0 {
		goto af
	}
	ds = o
	dN = d
ag:
	ah = j
	bI = ds
	bJ = aU
	bQ = dN
ah:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	iz = m.G1
	if iz == 0 {
		c = ah
		goto a
	}
	dt = ah
	ai = bI
	bK = bJ
	bL = y
	bR = bQ
ak:
	iA = m.G1
	if iA == 0 {
		goto al
	}
	a2 = dt
	B = bR
am:
	iB = m.G1
	if iB == 0 {
		goto an
	}
	bM = a2
ao:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	dF = bM
aq:
	aj = dF
ar:
	i8 = m.G1
	dG = 0
	if base.B2i32(i8 == dG)&base.B2i32(dG <= ai) != 0 {
		c = aj
		goto a
	}
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	dH = aj
at:
	c = dH
a:
	jc = m.G1
	if jc == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 28
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jm = *(*float64)(unsafe.Add(a, uint32(D)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	an = dU
	ao = dY
	bT = dV
	bU = dW
	S = dX
	dI = jm
	goto y
b:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = w
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(Q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = v
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 28
	m.StepsLeft = b
	return 0
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	g = d5
	goto A
B:
	d7 = m.G0
	bV = d7 - 16
	m.G0 = bV
	dJ = *(*float64)(unsafe.Add(a, uint32(an+12)))
	T = base.F64_ne(dJ, float64(0))
	k = bV
	d = dJ
	goto C
D:
	if T != 0 {
		G = an
		h = ao
		goto L
	}
	if ao <= 0 {
		c = 1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bW
	d9 = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = bW
	aq = d9
	goto E
F:
	a9 = 0
	eb = m.G1
	if eb == 2 {
		goto av
	}
	ba = ap
	ar = aq
	as = 4
	at = 20
	bY = a9
	bZ = a9
aw:
	em = m.G1
	if em == 2 {
		goto ax
	}
	bb = a9
ay:
	et = m.G1
	if et == 0 {
		goto az
	}
	au = ba
	av = bY
	bd = bZ
aA:
	ey = m.G1
	b1 = 0
	if base.B2i32(ey == b1)|base.B2i32(bb == b1) != 0 {
		goto aB
	}
	l = au
aC:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if l&3 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw&31 != 26 {
		goto f
	}
	if aw&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw & -131078
	b5 = aw
	b6 = b3
aE:
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(eE&64 == 0)
aF:
	if b9 != 0 {
		goto aG
	}
	ca = 1
aH:
	if ca != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		s = ap
		t = aq
		u = T
		v = S
		x = d
		w = 0
		goto b
	}
	e = cg
	goto G
av:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 24
	ef = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+20))
	el = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = eg
	ar = el
	as = eh
	at = ei
	bY = ej
	bZ = ek
	goto aw
m:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cf
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cc
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bd
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	cg = 0
	goto l
ax:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bb = es
	goto ay
az:
	eu = m.G0
	bc = eu - 16
	m.G0 = bc
	b0 = 12
	ev = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+b0)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	au = ex
	av = bc
	bd = bc + b0
	goto aA
aB:
	b2 = 1
	m.StepsLeft = b - 1
	ez = Fn4429(m, au, ar, as, b2, at, bd)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b2 {
		cc = au
		cd = as
		ce = at
		cf = 0
		goto m
	}
	l = ez
	goto aC
aD:
	b7 = as
	b8 = at
	b9 = ar
	goto aF
f:
	ax = int32(uint32(b3-12) >> 2)
	be = 127
	eD = base.B2i32(uint32(ax) < uint32(be))
	if uint32(ax) < uint32(be) {
		goto aL
	}
	b4 = be
aM:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b4<<19 | 1610612736
	b5 = eD
	b6 = ax
	goto aE
aL:
	b4 = ax
	goto aM
aG:
	ca = eB
	goto aH
aI:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bb == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn4430(m, l)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		cc = l
		cd = b7
		ce = b8
		cf = cb
		goto m
	}
	goto aO
aK:
	m.G0 = av + 16
	cg = l
	goto l
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = d
	if e == 0 {
		c = e
		goto a
	}
	if e&3 != 0 {
		c = e
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ch = eT & 8
	if ch != 0 {
		c = e
		goto a
	}
	bf = ch
	goto I
J:
	m.StepsLeft = b - 1
	Fn8400(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eV = m.G1
	if eV == ci {
		s = e
		t = bf
		u = T
		v = S
		x = d
		w = ci
		goto b
	}
	goto K
M:
	ay = T
	goto N
O:
	if ay != 0 {
		dt = G
		ai = h
		bK = ay
		bL = S
		bR = d
		goto ak
	}
	U = k + 8
	cj = 2047
	bg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & cj
	if bg != cj {
		goto aP
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < az {
		goto aQ
	}
	e0 = base.I32_div_u_s(0-az, int32(3))
	ck = e0 ^ -1
aR:
	if 17-ck <= h {
		c = G
		goto a
	}
	H = az
	y = base.B2i32(base.F64_lt(d, float64(0)) == 0)
	goto P
aP:
	if bg != 0 {
		*(*int32)(unsafe.Add(a, uint32(U))) = bg - 1022
		goto g
	}
	if base.F64_eq(d, float64(0)) == 0 {
		m.StepsLeft = b - 1
		jn = Fn9763(m, base.F64_mul(d, float64(1.8446744073709552e+19)), U)
		a = m.M
		b = m.StepsLeft
		eZ = *(*int32)(unsafe.Add(a, uint32(U)))
		*(*int32)(unsafe.Add(a, uint32(U))) = eZ + -64
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto g
aQ:
	ck = int32(uint32(az) >> 2)
	goto aR
Q:
	if y != 0 {
		K = G
		o = h
		bo = H
		goto k
	}
	if 0 < H {
		goto aS
	}
	bh = int32(uint32(0-H) >> 2)
aT:
	cl = base.B2i32(bh <= h)
	if bh <= h {
		K = G
		o = h
		bo = cl
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cm
	e3 = *(*int32)(unsafe.Add(a, _consts[62]))
	aA = cm
	aB = e3
	aC = cl
	goto R
aS:
	e2 = base.I32_div_u_s(H, int32(3))
	bh = e2 ^ -1
	goto aT
S:
	bi = 0
	e5 = m.G1
	if e5 == 2 {
		goto aU
	}
	bj = aA
	aD = aB
	aE = 4
	aF = 20
	cn = bi
	co = bi
aV:
	fg = m.G1
	if fg == 2 {
		goto aW
	}
	bk = bi
aX:
	fn = m.G1
	if fn == 0 {
		goto aY
	}
	aG = bj
	aH = cn
	bm = co
aZ:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(bk == cq) != 0 {
		goto a0
	}
	n = aG
a1:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto a2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if n&3 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&31 != 26 {
		goto h
	}
	if aI&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI & -131078
	cu = aI
	cv = cs
a3:
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	cw = cu
	cx = cv
	cy = base.B2i32(fy&64 == 0)
a4:
	if cy != 0 {
		goto a5
	}
	cz = 1
a6:
	if cz != 0 {
		goto a7
	}
a8:
	fB = m.G1
	if fB == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		s = aA
		t = aB
		u = aC
		v = y
		x = d
		w = 2
		goto b
	}
	f = cF
	goto T
aU:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 24
	e9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	fb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bj = fa
	aD = ff
	aE = fb
	aF = fc
	cn = fd
	co = fe
	goto aV
o:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cE
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bm
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	cF = 0
	goto n
aW:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bk = fm
	goto aX
aY:
	fo = m.G0
	bl = fo - 16
	m.G0 = bl
	cp = 12
	fp = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+cp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+328)))
	aG = fr
	aH = bl
	bm = bl + cp
	goto aZ
a0:
	cr = 1
	m.StepsLeft = b - 1
	ft = Fn4429(m, aG, aD, aE, cr, aF, bm)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cr {
		cB = aG
		cC = aE
		cD = aF
		cE = 0
		goto o
	}
	n = ft
	goto a1
a2:
	cw = aE
	cx = aF
	cy = aD
	goto a4
h:
	aJ = int32(uint32(cs-12) >> 2)
	bn = 127
	fx = base.B2i32(uint32(aJ) < uint32(bn))
	if uint32(aJ) < uint32(bn) {
		goto ba
	}
	ct = bn
bb:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ct<<19 | 1610612736
	cu = fx
	cv = aJ
	goto a3
ba:
	ct = aJ
	goto bb
a5:
	cz = fv
	goto a6
a7:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(bk == 1) != 0 {
		goto bc
	}
bd:
	goto a8
bc:
	m.StepsLeft = b - 1
	Fn4430(m, n)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fA = m.G1
	if fA == cA {
		cB = n
		cC = cw
		cD = cx
		cE = cA
		goto o
	}
	goto bd
a9:
	m.G0 = aH + 16
	cF = n
	goto n
U:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		c = f
		goto a
	}
	if f&3 != 0 {
		c = f
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fN = base.B2i32(cG&8 == 0)
	if cG&8 == 0 {
		ah = f
		bI = fN
		bJ = aC
		bQ = d
		goto ah
	}
	c = f
	goto a
V:
	aK = bo
	goto W
X:
	cH = fO
	goto Y
Z:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bB = K
bf:
	hJ = m.G1
	if hJ == 0 {
		c = bB
		goto a
	}
	c6 = bB
	goto aa
be:
	fR = m.G1
	if fR == 2 {
		goto bg
	}
	aL = K
	z = o
	bq = C
bh:
	fZ = m.G1
	if fZ == 2 {
		goto bi
	}
	V = C
bj:
	f6 = m.G1
	cI = 0
	if base.B2i32(f6 == cI)|base.B2i32(V == cI) != 0 {
		goto bk
	}
	W = aL
bl:
	f9 = m.G1
	ga = m.G1
	if ga != 0 {
		goto bm
	}
	cJ = base.B2i32(z+1073741824 < 0)
bn:
	if f9|cJ != 0 {
		goto bo
	}
	cV = 1
	aO = z<<(uint(cV)%32) | cV
bp:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(V == 2) != 0 {
		goto bq
	}
	aP = W
br:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(V == 3) != 0 {
		goto bs
	}
	c4 = aP
bt:
	hy = m.G1
	if hy == 0 {
		c5 = c4
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hI = m.G1
	if hI == 1 {
		s = K
		t = o
		u = aK
		v = y
		x = d
		w = 3
		goto b
	}
	bB = c5
	goto bf
bg:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bp)))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aL = fW
	z = fY
	bq = fX
	goto bh
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = aS
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bq
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c5 = 0
	goto p
bi:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	V = f5
	goto bj
bk:
	m.StepsLeft = b - 1
	f7 = Fn6857(m, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		aQ = aL
		aR = z
		aS = 0
		goto e
	}
	W = f7
	goto bl
bm:
	cJ = bq
	goto bn
bo:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(V == 1) != 0 {
		goto bu
	}
	cU = z
bv:
	aO = cU
	goto bp
bu:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bw
	}
	X = z
	cK = br
	cL = br
bx:
	gk = m.G1
	if gk == 2 {
		goto by
	}
	cM = br
bz:
	gs = m.G1
	if gs == 0 {
		goto bA
	}
	aM = cK
	aN = cL
bB:
	gu = m.G1
	cO = 0
	if base.B2i32(gu == cO)|base.B2i32(cM == cO) != 0 {
		goto bC
	}
	A = aM
bD:
	gx = m.G1
	if gx == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cT = 1
	gI = m.G1
	if gI == cT {
		aQ = W
		aR = z
		aS = cT
		goto e
	}
	cU = cS
	goto bv
bw:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bs)))
	gi = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	X = gh
	cK = gi
	cL = gj
	goto bx
bF:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = X
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aN
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 12
	cS = 0
	goto q
by:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cM = gr
	goto bz
bA:
	cN = X >> 31
	gt = *(*int32)(unsafe.Add(a, _consts[59]))
	aM = gt
	aN = cN ^ X - cN
	goto bB
bC:
	bt = 1
	m.StepsLeft = b - 1
	gv = Fn3221(m, aM, bt, bt)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == bt {
		goto bF
	}
	A = gv
	goto bD
bE:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if bu&16384 != 0 {
		goto bG
	}
	gy = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aN
	cQ = bu
	cR = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cR
	if X < 0 {
		goto bI
	}
bJ:
	cS = A
	goto q
bG:
	cP = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	cQ = cP
	cR = aN
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ & -8193
	goto bJ
bq:
	m.StepsLeft = b - 1
	gK = Fn6856(m, W, aO, 3848)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aQ = W
		aR = aO
		aS = 2
		goto e
	}
	aP = gK
	goto br
bs:
	bw = 0
	dK = float64(0)
	gN = m.G1
	if gN == 2 {
		goto bK
	}
	p = aP
	cW = bw
	cX = bw
	ak = dK
	R = dK
bL:
	gV = m.G1
	if gV == 2 {
		goto bM
	}
	L = bw
bN:
	g2 = m.G1
	if g2 == 0 {
		goto bO
	}
	bx = cW
	q = cX
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	Z = bx
bR:
	g7 = m.G1
	c1 = 0
	if base.B2i32(g7 == c1)|base.B2i32(L == c1) != 0 {
		goto bS
	}
	a4 = ak
bT:
	g9 = m.G1
	if g9 == 0 {
		goto bU
	}
	aa = p
bV:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(L == 1) != 0 {
		goto bW
	}
	a5 = R
bX:
	hd = m.G1
	if hd != 0 {
		goto bY
	}
	a6 = base.F64_div(a4, a5)
bZ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(L == 2) != 0 {
		goto b0
	}
	by = aa
b1:
	hh = m.G1
	if hh == 0 {
		goto b2
	}
	ab = by
	ac = Z
	a7 = a6
	a8 = a5
r:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(L == 3) != 0 {
		goto b3
	}
	bP = a7
b4:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(L == 4) != 0 {
		goto b5
	}
	c3 = ab
b6:
	hn = m.G1
	if hn == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		aQ = aP
		aR = aO
		aS = 3
		goto e
	}
	c4 = bz
	goto bt
bK:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 28
	gR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(Y)))
	gT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	jo = *(*float64)(unsafe.Add(a, uint32(Y)+20))
	jp = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	p = gS
	cW = gT
	cX = gU
	ak = jp
	R = jo
	goto bL
c:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = af
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(ag)+20)) = am
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 28
	bz = 0
	goto i
bM:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	L = g1
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bx = cY & 1
	q = cY
	goto bP
bQ:
	if bx == 0 {
		goto b8
	}
b9:
	i = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if i&1 != 0 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	if i == 0 {
		N = i
		goto d
	}
	if i&2 != 0 {
		N = i
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if g6&31 == 10 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	N = i
d:
	Z = N
	goto bR
b8:
	g4 = base.B2i32(q == 0)
	if q == 0 {
		N = g4
		goto d
	}
	cZ = q & 2
	if cZ != 0 {
		N = cZ
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	g5 = base.B2i32(c0&31 != 10)
	if c0&31 != 10 {
		N = g5
		goto d
	}
	goto b9
bS:
	m.StepsLeft = b - 1
	jq = Fn6087(m, q)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		ad = p
		ae = Z
		al = ak
		am = R
		af = 0
		goto c
	}
	a4 = jq
	goto bT
bU:
	ha = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aa = ha
	goto bV
bW:
	m.StepsLeft = b - 1
	jr = Fn6087(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hc = m.G1
	if hc == c2 {
		ad = aa
		ae = Z
		al = a4
		am = R
		af = c2
		goto c
	}
	a5 = jr
	goto bX
bY:
	a6 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	hf = Fn5857(m, a6)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		ad = aa
		ae = Z
		al = a6
		am = a5
		af = 2
		goto c
	}
	by = hf
	goto b1
b2:
	bz = by
	goto i
b3:
	m.StepsLeft = b - 1
	js = Fn5911(m, q, ac)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		ad = ab
		ae = ac
		al = a7
		am = a8
		af = 3
		goto c
	}
	bP = js
	goto b4
b5:
	m.StepsLeft = b - 1
	hl = Fn5857(m, bP)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ad = ab
		ae = ac
		al = bP
		am = a8
		af = 4
		goto c
	}
	c3 = hl
	goto b6
b7:
	bz = c3
	goto i
ab:
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c7
	hL = *(*int32)(unsafe.Add(a, _consts[62]))
	aT = c7
	aU = hL
	goto ac
ad:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto ca
	}
	bD = aT
	aV = aU
	aW = 4
	aX = 20
	c8 = bC
	c9 = bC
cb:
	hY = m.G1
	if hY == 2 {
		goto cc
	}
	bE = bC
cd:
	h5 = m.G1
	if h5 == 0 {
		goto ce
	}
	aY = bD
	aZ = c8
	bG = c9
cf:
	ia = m.G1
	db = 0
	if base.B2i32(ia == db)|base.B2i32(bE == db) != 0 {
		goto cg
	}
	r = aY
ch:
	id = m.G1
	ie = m.G1
	if ie != 0 {
		goto ci
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if r&3 != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0&31 != 26 {
		goto j
	}
	if a0&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 & -131078
	df = a0
	dg = dd
cj:
	ih = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	dh = df
	di = dg
	dj = base.B2i32(ih&64 == 0)
ck:
	if dj != 0 {
		goto cl
	}
	dk = 1
cm:
	if dk != 0 {
		goto cn
	}
co:
	ik = m.G1
	if ik == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iu = m.G1
	if iu == 1 {
		s = aT
		t = o
		u = aU
		v = y
		x = d
		w = 4
		goto b
	}
	j = dq
	goto ae
ca:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 24
	hR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	hT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bD = hS
	aV = hX
	aW = hT
	aX = hU
	c8 = hV
	c9 = hW
	goto cb
t:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = dp
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dm
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bG
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 24
	dq = 0
	goto s
cc:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bE = h4
	goto cd
ce:
	h6 = m.G0
	bF = h6 - 16
	m.G0 = bF
	da = 12
	h7 = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+da)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+328)))
	aY = h9
	aZ = bF
	bG = bF + da
	goto cf
cg:
	dc = 1
	m.StepsLeft = b - 1
	ib = Fn4429(m, aY, aV, aW, dc, aX, bG)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == dc {
		dm = aY
		dn = aW
		do = aX
		dp = 0
		goto t
	}
	r = ib
	goto ch
ci:
	dh = aW
	di = aX
	dj = aV
	goto ck
j:
	a1 = int32(uint32(dd-12) >> 2)
	bH = 127
	ig = base.B2i32(uint32(a1) < uint32(bH))
	if uint32(a1) < uint32(bH) {
		goto cq
	}
	de = bH
cr:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = de<<19 | 1610612736
	df = ig
	dg = a1
	goto cj
cq:
	de = a1
	goto cr
cl:
	dk = id
	goto cm
cn:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(bE == 1) != 0 {
		goto cs
	}
ct:
	goto co
cs:
	m.StepsLeft = b - 1
	Fn4430(m, r)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ij = m.G1
	if ij == dl {
		dm = r
		dn = dh
		do = di
		dp = dl
		goto t
	}
	goto ct
cp:
	m.G0 = aZ + 16
	dq = r
	goto s
af:
	m.StepsLeft = b - 1
	dL = Fn9773(m, float64(10), base.F64_convert_i32_u(o))
	a = m.M
	b = m.StepsLeft
	dM = base.F64_div(base.F64_ceil(base.F64_mul(dL, d)), dL)
	*(*float64)(unsafe.Add(a, uint32(j+12))) = dM
	if j == 0 {
		c = j
		goto a
	}
	if j&3 != 0 {
		c = j
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dr = iw & 8
	if dr != 0 {
		c = j
		goto a
	}
	ds = dr
	dN = dM
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn8400(m, ah)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		s = ah
		t = bI
		u = bJ
		v = y
		x = bQ
		w = 5
		goto b
	}
	goto aj
al:
	dO = base.F64_ceil(bR)
	a2 = base.B2i32(base.F64_lt(dO, float64(1.073741824e+09)) == 0)
	B = dO
	goto am
an:
	if a2 != 0 {
		dv = a2
		goto u
	}
	iC = base.B2i32(base.F64_ge(B, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(B, float64(-1.073741824e+09)) == 0 {
		dv = iC
		goto u
	}
	du = 1
	aj = base.I32_trunc_sat_f64_s(B)<<(uint(du)%32) | du
	goto ar
u:
	bM = dv
	goto ao
ap:
	dw = 0
	iE = m.G1
	if iE == 2 {
		goto cu
	}
	bS = B
	bN = dw
cv:
	iK = m.G1
	if iK == 2 {
		goto cw
	}
	bO = dw
cx:
	iR = m.G1
	dy = 0
	if base.B2i32(iR == dy)|base.B2i32(bO == dy) != 0 {
		goto cy
	}
	a3 = bN
cz:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(bO == 1) != 0 {
		goto cA
	}
	dA = a3
cB:
	iX = m.G1
	if iX == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i7 = m.G1
	if i7 == 1 {
		s = bM
		t = ai
		u = bK
		v = bL
		x = B
		w = 6
		goto b
	}
	dF = dE
	goto aq
cu:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iI)))
	jt = *(*float64)(unsafe.Add(a, uint32(dx)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	bS = jt
	bN = iJ
	goto cv
w:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dC
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*float64)(unsafe.Add(a, uint32(dD))) = bS
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dB
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	dE = 0
	goto v
cw:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	bO = iQ
	goto cx
cy:
	m.StepsLeft = b - 1
	iS = Fn3268(m, bS)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		dB = bN
		dC = 0
		goto w
	}
	a3 = iS
	goto cz
cA:
	m.StepsLeft = b - 1
	iV = Fn3236(m, a3)
	a = m.M
	b = m.StepsLeft
	dz = 1
	iW = m.G1
	if iW == dz {
		dB = a3
		dC = dz
		goto w
	}
	dA = iV
	goto cB
cC:
	dE = dA
	goto v
as:
	m.StepsLeft = b - 1
	ja = Fn5884(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		s = aj
		t = ai
		u = bK
		v = bL
		x = B
		w = 7
		goto b
	}
	dH = ja
	goto at
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn5884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, dX, dY, dZ, d0, d1, Q, d2, d3, d4, d5, c, t, bi, ci, d6 int32
	var d7, d8, d9, ea, eb, ec, d, ed, k, ee, ef, cj, ao, ck, R, bj int32
	var eg, cl, eh, ei, bk, ej, ap, cm, ek, cn, S, bl, el, em, co, en int32
	var bm, eo, bn, bo, ep, eq, er, bp, es, aq, cp, et, cq, ar, bq, eu int32
	var ev, ew, br, ex, cr, cs, ct, T, ey, as, ez, at, bs, U, cu, cv int32
	var eA, bt, eB, bu, au, cw, cx, cy, av, bv, bw, bx, eC, by, eD, eE int32
	var eF, eG, eH, bz, eI, eJ, eK, V, cz, cA, eL, eM, eN, eO, eP, eQ int32
	var eR, cB, eS, cC, eT, aw, ax, eU, cD, bA, eV, eW, x, eX, bB, cE int32
	var eY, cF, cG, eZ, e0, e1, e2, e3, e4, bC, e5, e6, e7, cH, e8, bD int32
	var e9, F, cI, G, bE, fa, fb, bF, cJ, cK, bG, cL, cM, bH, W, ay int32
	var fc, bI, fd, fe, ff, fg, fh, bJ, fi, fj, fk, X, cN, cO, fl, fm int32
	var fn, fo, fp, fq, fr, cP, fs, cQ, ft, az, aA, fu, cR, bK, fv, fw int32
	var y, fx, bL, cS, fy, cT, cU, fz, fA, fB, fC, fD, fE, bM, fF, fG int32
	var fH, cV, fI, bN, fJ, aB, Y, Z, aa, fK, fL, aC, fM, fN, fO, H int32
	var bO, z, aD, fP, aE, fQ, aF, cW, cX, cY, fR, aG, bP, bQ, fS, fT int32
	var fU, ab, bR, bS, fV, bT, aH, aI, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var aJ, f4, f5, f6, f7, f8, f9, ga, bU, gb, cZ, gc, gd, I, ge, gf int32
	var gg, gh, c0, gi, c1, gj, c2, c3, gk, gl, gm, gn, gp, c4, gq, gr int32
	var gs, gt, gu, c5, gv, bV, gw, J, aK, K, bW, gx, aL, gy, bX, gz int32
	var gA, gB, gC, gD, aM, gE, gF, gG, gH, L, A, c6, c7, gI, gJ, gK int32
	var gL, gM, gN, gO, ac, gP, gQ, c8, n, aN, gR, c9, gS, da, gT, gU int32
	var bY, gV, p, gW, ad, gX, gY, gZ, g0, db, g1, bZ, g2, ae, g3, aO int32
	var aP, g4, g5, g6, g7, g8, aQ, g9, dc, ha, hb, dd, b0, hc, aR, aS int32
	var aT, aU, hd, he, hf, hg, hh, hi, aV, hj, hk, hl, de, hm, aW, hn int32
	var b1, ho, hp, hq, hr, hs, aX, ht, hu, hv, hw, N, B, df, dg, hx int32
	var hy, hz, hA, hB, hC, hD, af, hE, hF, dh, o, aY, hG, di, hH, dj int32
	var hI, hJ, b2, hK, q, hL, ag, hM, hN, hO, hP, dk, hQ, b3, hR, ah int32
	var hS, aZ, a0, hT, hU, hV, hW, hX, a1, hY, dl, hZ, h0, dm, b4, h1 int32
	var a2, a3, a4, a5, h2, h3, h4, h5, h6, h7, a6, h8, h9, ia, dn, ib int32
	var do, l, a7, r, s, ic, dp, id, ai, dq, ie, ig, ih, b5, ii, dr int32
	var ij, a8, ik, b6, il, im, in, io, ip, iq, ds, ir, is, a9, b7, it int32
	var iu, iv, iw, ix, iy, iz, iA, dt, iB, iC, du, iD, iE, iF, iG, iH int32
	var iI, iJ, dv, iK, iL, iM, dw, iN, dx, u, iO, iP, iQ, O, iR, ba int32
	var iS, dy, dz, dA, dB, dC, b8, bb, iT, b9, iU, iV, iW, iX, iY, ca int32
	var iZ, i0, i1, aj, dD, dE, i2, i3, i4, i5, i6, i7, i8, dF, i9, dG int32
	var ja, bc, bd, jb, dH, cb, jc, jd, C, je, cc, dI, jf, dJ, dK, jg int32
	var jh, ji, jj, jk, jl, cd, jm, jn, jo, dL, jp, ce, jq, dM, be, jr int32
	var js, jt, ju, jv, jw, jx, jy, bf, jz, jA, jB, jC, jD, jE, jF, cf int32
	var jG, dN, jH, jI, P, jJ, jK, jL, jM, dO, jN, dP, jO, dQ, dR, jP int32
	var jQ, jR, jS, jT, dS, jU, jV, jW, jX, jY, dT, jZ, dU, cg, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, ak, j7, j8, j9 int32
	var ka, v, dV, bg, ch, dW, al, D, am, E, an, w, j float64
	_ = eA
	bh = 0
	dX = m.G1
	if dX == 2 {
		goto x
	}
	c = l0
	t = l1
	bi = bh
	ci = bh
	v = float64(0)
y:
	d6 = m.G1
	if d6 == 2 {
		goto z
	}
	d = bh
A:
	ed = m.G1
	if ed != 0 {
		goto B
	}
	k = c & 1
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	R = t
	bj = bi
E:
	eg = m.G1
	cl = 0
	if base.B2i32(eg == cl)|base.B2i32(d == cl) != 0 {
		goto F
	}
	bk = bj
G:
	ej = m.G1
	if ej == 0 {
		H = c
		bO = R
		z = bk
		aD = k
		E = v
		goto i
	}
	ap = R
	cm = bk
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	S = ap
	bl = cm
	bg = v
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bm = bl
L:
	eo = m.G1
	if eo == 0 {
		ct = S
		T = bm
		D = bg
		goto M
	}
	bn = S
	bo = bm
	ch = bg
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bp = bo
P:
	es = m.G1
	if es != 0 {
		goto Q
	}
	dW = base.F64_convert_i32_s(bp)
R:
	aq = bn
	cp = bp
	al = dW
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	ar = aq
	bq = cp
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	br = bq
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	cs = ar
Y:
	ct = cs
	T = br
	D = al
M:
	ey = m.G1
	if ey != 0 {
		goto Z
	}
	as = base.B2i32(T&1 == 0)
aa:
	ez = m.G1
	if ez == 0 {
		goto ab
	}
	av = c
	bv = as
	bw = T
	bx = k
ac:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	bD = av
ae:
	e9 = m.G1
	if e9 == 0 {
		goto af
	}
	F = bD
	cI = bv
	G = bw
	bE = bx
ag:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	bH = F
	W = cI
	ay = bE
ai:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bN = bH
ak:
	fJ = m.G1
	if fJ == 0 {
		l = bN
		a7 = W
		r = G
		s = ay
		w = D
		goto e
	}
	aB = bN
	Y = W
	Z = G
	aa = ay
	am = D
f:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	aC = aB
am:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	H = aC
	bO = Y
	z = Z
	aD = aa
	E = am
i:
	fP = m.G1
	if fP != 0 {
		goto aq
	}
	aE = H & 2
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	aG = H
	bP = aE
	bQ = aD
at:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	ab = aG
	bR = bP
	bS = bQ
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	aH = bR
	aI = bS
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bV = ab
aB:
	gw = m.G1
	if gw == 0 {
		l = bV
		a7 = aH
		r = z
		s = aI
		w = E
		goto e
	}
	J = bV
	aK = aH
	K = z
	bW = aI
	an = E
j:
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aL = 0
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aW = aK
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	do = J
aH:
	l = do
	a7 = aW
	r = K
	s = aL
	w = an
e:
	ic = m.G1
	dp = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	ai = base.B2i32(l&dp == 0)
aJ:
	if ai != 0 {
		goto aK
	}
	dq = dp
aL:
	if dq != 0 {
		goto aM
	}
	dr = ai
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b6 = dr
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dx = b6
aR:
	u = dx
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	O = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	ba = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b8 = ba
	bb = O
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ce = b8
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dM = ce
	be = bb
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dU = be
a3:
	cg = dU
k:
	j0 = m.G1
	if j0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = d2
	t = d5
	bi = d3
	ci = d4
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
	m.StepsLeft = b
	return 0
z:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	d = ec
	goto A
B:
	k = ci
	goto C
D:
	if k != 0 {
		ap = t
		cm = bi
		goto H
	}
	ef = base.B2i32(c == 0)
	if c == 0 {
		aB = c
		Y = t
		Z = ef
		aa = k
		am = v
		goto f
	}
	cj = c & 2
	if cj != 0 {
		aB = c
		Y = t
		Z = cj
		aa = k
		am = v
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 10 {
		aB = c
		Y = t
		Z = ao
		aa = k
		am = v
		goto f
	}
	ck = base.B2i32(ao&8192 == 0)
	if ao&8192 == 0 {
		bn = t
		bo = ck
		ch = v
		goto N
	}
	R = 0 - t
	bj = ck
	goto E
F:
	m.StepsLeft = b - 1
	eh = Fn5878(m, 10, R)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = R
		g = bj
		h = k
		j = v
		i = 0
		goto a
	}
	bk = eh
	goto G
I:
	dV = float64(4)
	cn = base.B2i32(c < 2)
	if c < 2 {
		aq = ap
		cp = cn
		al = dV
		goto S
	}
	S = 0 - ap
	bl = cn
	bg = dV
	goto J
K:
	m.StepsLeft = b - 1
	em = Fn5878(m, 10, S)
	a = m.M
	b = m.StepsLeft
	co = 1
	en = m.G1
	if en == co {
		e = c
		f = S
		g = bl
		h = k
		j = bg
		i = co
		goto a
	}
	bm = em
	goto L
O:
	m.StepsLeft = b - 1
	eq = Fn3310(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = c
		f = bn
		g = bo
		h = k
		j = ch
		i = 2
		goto a
	}
	bp = eq
	goto P
Q:
	dW = ch
	goto R
T:
	cq = 1
	if base.F64_lt(al, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cg = cq
		goto k
	}
	ar = 0 - aq
	bq = cq
	goto U
V:
	m.StepsLeft = b - 1
	ev = Fn5878(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = c
		f = ar
		g = bq
		h = k
		j = al
		i = 3
		goto a
	}
	br = ev
	goto W
X:
	cr = base.B2i32(k == 0)
	if k == 0 {
		H = c
		bO = cr
		z = br
		aD = k
		E = al
		goto i
	}
	cs = cr
	goto Y
Z:
	as = ct
	goto aa
ab:
	if as != 0 {
		F = c
		cI = as
		G = T
		bE = k
		goto ag
	}
	at = 0
	bs = 1
	U = c >> (uint(bs) % 32)
	cu = T >> (uint(bs) % 32)
	cv = cu + U - bs
	eA = base.B2i32(U < at)
	if U < at {
		goto a5
	}
	bt = cv
a6:
	eB = base.I32_rem_s(bt, cu)
	bu = bt - eB
	if U < at {
		goto a7
	}
	au = bu
a8:
	cw = 0
	cx = base.B2i32(au+1073741824 < cw)
	if cx == cw {
		goto a9
	}
	av = au
	bv = cx
	bw = bu
	bx = cv
	goto ac
a5:
	bt = at - U
	goto a6
a7:
	au = 0 - bu
	goto a8
a9:
	cy = 1
	m.StepsLeft = b
	return au<<(uint(cy)%32) | cy
ad:
	by = 0
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	V = av
	cz = by
	cA = by
bb:
	eL = m.G1
	if eL == 2 {
		goto bc
	}
	cB = by
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	aw = cz
	ax = cA
bf:
	eU = m.G1
	cD = 0
	if base.B2i32(eU == cD)|base.B2i32(cB == cD) != 0 {
		goto bg
	}
	x = aw
bh:
	eX = m.G1
	if eX == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
		e = av
		f = bv
		g = bw
		h = bx
		j = D
		i = 4
		goto a
	}
	bD = cH
	goto ae
ba:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bz)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	V = eI
	cz = eJ
	cA = eK
	goto bb
bj:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ax
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	cH = 0
	goto l
bc:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cB = eR
	goto bd
be:
	cC = V >> 31
	eT = *(*int32)(unsafe.Add(a, _consts[59]))
	aw = eT
	ax = cC ^ V - cC
	goto bf
bg:
	bA = 1
	m.StepsLeft = b - 1
	eV = Fn3221(m, aw, bA, bA)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bA {
		goto bj
	}
	x = eV
	goto bh
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&16384 != 0 {
		goto bk
	}
	eY = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ax
	cF = bB
	cG = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cG
	if V < 0 {
		goto bm
	}
bn:
	cH = x
	goto l
bk:
	cE = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	cF = cE
	cG = ax
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(x))) = cF & -8193
	goto bn
af:
	m.StepsLeft = b
	return bD
ah:
	fb = base.B2i32(0 <= F)
	if 0 <= F {
		J = F
		aK = fb
		K = G
		bW = bE
		an = D
		goto j
	}
	bF = 1
	cJ = 0
	cK = F >> (uint(bF) % 32)
	bG = cJ - cK
	cL = base.B2i32(cK == -1073741824)
	if cL != cJ {
		bH = cL
		W = bG
		ay = bF
		goto ai
	}
	cM = 1
	l = bG<<(uint(cM)%32) | cM
	a7 = bG
	r = G
	s = bF
	w = D
	goto e
aj:
	bI = 0
	fd = m.G1
	if fd == 2 {
		goto bo
	}
	X = W
	cN = bI
	cO = bI
bp:
	fl = m.G1
	if fl == 2 {
		goto bq
	}
	cP = bI
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	az = cN
	aA = cO
bt:
	fu = m.G1
	cR = 0
	if base.B2i32(fu == cR)|base.B2i32(cP == cR) != 0 {
		goto bu
	}
	y = az
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
		e = bH
		f = W
		g = G
		h = ay
		j = D
		i = 5
		goto a
	}
	bN = cV
	goto ak
bo:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	X = fi
	cN = fj
	cO = fk
	goto bp
bx:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	cV = 0
	goto m
bq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cP = fr
	goto br
bs:
	cQ = X >> 31
	ft = *(*int32)(unsafe.Add(a, _consts[59]))
	az = ft
	aA = cQ ^ X - cQ
	goto bt
bu:
	bK = 1
	m.StepsLeft = b - 1
	fv = Fn3221(m, az, bK, bK)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bK {
		goto bx
	}
	y = fv
	goto bv
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&16384 != 0 {
		goto by
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aA
	cT = bL
	cU = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cU
	if X < 0 {
		goto bA
	}
bB:
	cV = y
	goto m
by:
	cS = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	cT = cS
	cU = aA
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = cT & -8193
	goto bB
al:
	fL = *(*int32)(unsafe.Add(a, _consts[61]))
	aC = fL
	goto am
an:
	m.StepsLeft = b - 1
	Fn3962(m, aC, 16829442, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = aC
		f = Y
		g = Z
		h = aa
		j = am
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aE = bO
	goto ar
as:
	if aE == 0 {
		goto bC
	}
	cX = aE
	cY = aD
bD:
	fR = *(*int32)(unsafe.Add(a, _consts[61]))
	aG = fR
	bP = cX
	bQ = cY
	goto at
bC:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	cW = base.B2i32(aF&31 == 10)
	if aF&31 == 10 {
		ab = H
		bR = aF
		bS = cW
		goto ax
	}
	cX = aF
	cY = cW
	goto bD
au:
	m.StepsLeft = b - 1
	Fn3962(m, aG, 16829442, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		e = aG
		f = bP
		g = z
		h = bQ
		j = E
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bT = bR & 8192
	if bT != 0 {
		J = ab
		aK = bT
		K = z
		bW = bS
		an = E
		goto j
	}
	aH = bT
	aI = 1
	goto az
aA:
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	aJ = ab
bF:
	f4 = m.G1
	if f4 == 2 {
		goto bG
	}
	bU = 0
bH:
	gb = m.G1
	cZ = 0
	if base.B2i32(gb == cZ)|base.B2i32(bU == cZ) != 0 {
		goto bI
	}
	I = aJ
bJ:
	ge = m.G1
	if ge == 0 {
		goto bK
	}
bL:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bU == 1) != 0 {
		goto bM
	}
	c1 = I
bN:
	gj = m.G1
	if gj == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gv = m.G1
	if gv == 1 {
		e = ab
		f = aH
		g = z
		h = aI
		j = E
		i = 8
		goto a
	}
	bV = c5
	goto aB
bE:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aJ = f3
	goto bF
o:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = c3
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c2
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + c4
	c5 = 0
	goto n
bG:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bU = ga
	goto bH
bI:
	m.StepsLeft = b - 1
	gc = Fn3233(m, aJ)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		c2 = aJ
		c3 = 0
		goto o
	}
	I = gc
	goto bJ
bK:
	gf = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gf ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gh = Fn3236(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gi = m.G1
	if gi == c0 {
		c2 = I
		c3 = c0
		goto o
	}
	c1 = gh
	goto bN
bO:
	c5 = c1
	goto n
aC:
	aL = bW
	goto aD
aE:
	bX = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	L = K
	A = 3
	c6 = bX
	c7 = bX
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ac = bX
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c6
	aN = c7
bU:
	gR = m.G1
	if aN != 0 {
		goto bV
	}
	c9 = 1
bW:
	if c9 != 0 {
		goto bX
	}
	p = L
bY:
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ad = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ac == 1) != 0 {
		goto b3
	}
	bZ = p
b4:
	g2 = m.G1
	if g2 == 0 {
		b0 = bZ
		goto p
	}
	ae = bZ
g:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aO = ae
	aP = A
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ac == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aQ = aO
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ac == 3) != 0 {
		goto cb
	}
	dd = aQ
cc:
	b0 = dd
p:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		e = J
		f = aK
		g = K
		h = aL
		j = an
		i = 9
		goto a
	}
	aW = de
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	gF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = gE
	A = gH
	c6 = gF
	c7 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aU
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	de = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ac = gO
	goto bS
bT:
	gQ = m.G0
	c8 = gQ - 16
	m.G0 = c8
	n = c8
	aN = base.B2i32(L&1 == 0)
	goto bU
bV:
	c9 = gR
	goto bW
bX:
	gS = m.G1
	da = 0
	if base.B2i32(gS == da)|base.B2i32(ac == da) != 0 {
		goto ce
	}
	bY = L
cf:
	gV = m.G1
	if gV == 0 {
		b0 = bY
		goto p
	}
	p = bY
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn5888(m, L, A)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aR = L
		aS = A
		aT = aN
		aU = 0
		goto c
	}
	bY = gT
	goto cf
bZ:
	ad = aN
	goto b0
b1:
	if ad != 0 {
		ae = p
		goto g
	}
	if p&2 != 0 {
		ae = p
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		ae = p
		goto g
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn3283(m, p, A)
	a = m.M
	b = m.StepsLeft
	db = 1
	g1 = m.G1
	if g1 == db {
		aR = p
		aS = A
		aT = ad
		aU = db
		goto c
	}
	bZ = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aO = n + 12
	aP = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5852(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aR = aO
		aS = aP
		aT = ad
		aU = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = g8
	goto ca
cb:
	dc = 1
	m.StepsLeft = b - 1
	ha = Fn8594(m, aQ, 45, dc, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dc {
		aR = aQ
		aS = aP
		aT = ad
		aU = 3
		goto c
	}
	dd = ha
	goto cc
cd:
	m.G0 = n + 16
	de = b0
	goto q
aG:
	b1 = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	N = J
	B = aW
	df = b1
	dg = b1
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	af = b1
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = df
	aY = dg
cl:
	hG = m.G1
	if aY != 0 {
		goto cm
	}
	di = 1
cn:
	if di != 0 {
		goto co
	}
	q = N
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ag = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(af == 1) != 0 {
		goto cu
	}
	b3 = q
cv:
	hR = m.G1
	if hR == 0 {
		b4 = b3
		goto r
	}
	ah = b3
h:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aZ = ah
	a0 = B
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(af == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	a1 = aZ
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	dm = a1
cD:
	b4 = dm
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = J
		f = aW
		g = K
		h = aL
		j = an
		i = 10
		goto a
	}
	do = dn
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	hu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	N = ht
	B = hw
	df = hu
	dg = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a5
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dn = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	af = hD
	goto cj
ck:
	hF = m.G0
	dh = hF - 16
	m.G0 = dh
	o = dh
	aY = base.B2i32(N&1 == 0)
	goto cl
cm:
	di = hG
	goto cn
co:
	hH = m.G1
	dj = 0
	if base.B2i32(hH == dj)|base.B2i32(af == dj) != 0 {
		goto cF
	}
	b2 = N
cG:
	hK = m.G1
	if hK == 0 {
		b4 = b2
		goto r
	}
	q = b2
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn5887(m, N, B)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		a2 = N
		a3 = B
		a4 = aY
		a5 = 0
		goto d
	}
	b2 = hI
	goto cG
cq:
	ag = aY
	goto cr
cs:
	if ag != 0 {
		ah = q
		goto h
	}
	if q&2 != 0 {
		ah = q
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ah = q
		goto h
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn3278(m, q, B)
	a = m.M
	b = m.StepsLeft
	dk = 1
	hQ = m.G1
	if hQ == dk {
		a2 = q
		a3 = B
		a4 = ag
		a5 = dk
		goto d
	}
	b3 = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	aZ = o + 12
	a0 = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn5852(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		a2 = aZ
		a3 = a0
		a4 = ag
		a5 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = hX
	goto cB
cC:
	dl = 1
	m.StepsLeft = b - 1
	hZ = Fn8594(m, a1, 43, dl, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dl {
		a2 = a1
		a3 = a0
		a4 = ag
		a5 = 3
		goto d
	}
	dm = hZ
	goto cD
cE:
	m.G0 = o + 16
	dn = b4
	goto s
aI:
	ai = a7
	goto aJ
aK:
	dq = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b5 = ai
cI:
	ii = m.G1
	if ii == 0 {
		u = b5
		goto b
	}
	dr = b5
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn5881(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = ai
		g = r
		h = s
		j = w
		i = 11
		goto a
	}
	b5 = ig
	goto cI
aO:
	a8 = 2
	if l == 0 {
		u = a8
		goto b
	}
	if l&2 != 0 {
		u = a8
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a8
		goto b
	}
	b6 = a8
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a9 = l
	b7 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dt = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dt == 0) != 0 {
		goto cN
	}
	du = a9
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = b6
		g = r
		h = s
		j = w
		i = 12
		goto a
	}
	dx = dw
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(ds)))
	is = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	a9 = ir
	b7 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = a9
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = b7
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dw = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dt = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn3288(m, a9, b7, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	du = iB
	goto cO
cP:
	dw = du
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn5882(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = u
		g = r
		h = s
		j = w
		i = 13
		goto a
	}
	O = iP
	goto aT
aU:
	if s == 0 {
		cg = O
		goto k
	}
	ba = base.B2i32(O&1 == 0)
	goto aV
aW:
	if ba != 0 {
		dM = ba
		be = O
		goto a1
	}
	dy = 0
	dz = O >> 1
	dA = dy - dz
	dB = base.B2i32(dz == -1073741824)
	if dB != dy {
		b8 = dB
		bb = dA
		goto aX
	}
	dC = 1
	m.StepsLeft = b
	return dA<<(uint(dC)%32) | dC
aY:
	b9 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	aj = bb
	dD = b9
	dE = b9
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dF = b9
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	bc = dD
	bd = dE
cW:
	jb = m.G1
	dH = 0
	if base.B2i32(jb == dH)|base.B2i32(dF == dH) != 0 {
		goto cX
	}
	C = bc
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b8
		f = u
		g = bb
		h = s
		j = w
		i = 14
		goto a
	}
	ce = dL
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	i0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aj = iZ
	dD = i0
	dE = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bd
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dL = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dF = i8
	goto cU
cV:
	dG = aj >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[59]))
	bc = ja
	bd = dG ^ aj - dG
	goto cW
cX:
	cb = 1
	m.StepsLeft = b - 1
	jc = Fn3221(m, bc, cb, cb)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == cb {
		goto c0
	}
	C = jc
	goto cY
cZ:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cc&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bd
	dJ = cc
	dK = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dK
	if aj < 0 {
		goto c3
	}
c4:
	dL = C
	goto u
c1:
	dI = cc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	dJ = dI
	dK = bd
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ce
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	bf = be
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cf = 0
c8:
	jG = m.G1
	dN = 0
	if base.B2i32(jG == dN)|base.B2i32(cf == dN) != 0 {
		goto c9
	}
	P = bf
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cf == 1) != 0 {
		goto dd
	}
	dP = P
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dM
		f = u
		g = be
		h = s
		j = w
		i = 15
		goto a
	}
	dU = dT
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bf = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dR
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dS
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dQ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dS
	dT = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cf = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn3233(m, bf)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dQ = bf
		dR = 0
		goto w
	}
	P = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn3236(m, P)
	a = m.M
	b = m.StepsLeft
	dO = 1
	jN = m.G1
	if jN == dO {
		dQ = P
		dR = dO
		goto w
	}
	dP = jM
	goto de
df:
	dT = dP
	goto v
a4:
	m.StepsLeft = b
	return cg
}
func Fn5917(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, d9, ea, eb, ec, ed, L, ee, ef, eg, eh, C, z, b0, b1, ei int32
	var ej, ek, el, em, en, eo, f, ep, eq, b2, am, d, er, V, es, b3 int32
	var b4, W, p, an, et, b5, ao, eu, b6, a7, ev, ew, ex, ey, ez, a8 int32
	var eA, eB, eC, X, b7, b8, eD, eE, eF, eG, eH, eI, eJ, b9, eK, ca int32
	var eL, ap, aq, eM, cb, a9, eN, eO, D, eP, ba, cc, eQ, cd, ce, eR int32
	var eS, eT, eU, eV, eW, bb, eX, eY, eZ, cf, e0, Y, e1, cg, e2, e3 int32
	var e4, e5, e6, ch, e7, e8, ar, ci, e9, fa, fb, fc, fd, fe, ff, cj int32
	var fg, fh, as, at, fi, ck, fj, fk, cl, fl, fm, fn, fo, fp, fq, fr int32
	var cm, fs, ft, fu, cn, co, fv, bc, fw, Z, bd, fx, au, aa, be, av int32
	var aw, ab, ac, bf, fy, cp, fz, fA, fB, fC, fD, cq, fE, fF, ax, cr int32
	var fG, fH, fI, fJ, fK, fL, fM, cs, fN, fO, ay, az, fP, ct, fQ, fR int32
	var cu, fS, fT, fU, fV, fW, fX, fY, cv, fZ, f0, f1, cw, f2, bg, f3 int32
	var E, h, cx, f4, aA, f5, cy, f6, F, f7, aB, f8, bh, f9, ga, gb int32
	var gc, gd, bi, ge, gf, gg, ad, cz, cA, gh, gi, gj, gk, gl, gm, gn int32
	var cB, gp, cC, gq, aC, aD, gr, cD, bj, gs, gt, G, gu, bk, cE, gv int32
	var cF, cG, gw, gx, gy, gz, gA, gB, bl, gC, gD, gE, cH, gF, ae, gG int32
	var gH, gI, bm, gJ, aE, H, gK, bn, cI, cJ, bo, cK, cL, cM, cN, bp int32
	var aF, cO, cP, cQ, bq, aG, cR, cS, br, cT, cU, aH, cV, cW, cX, cY int32
	var aI, bs, gL, gM, cZ, c0, bt, gN, c1, gO, gP, gQ, gR, gS, c2, gT int32
	var bu, gU, gV, gW, gX, gY, gZ, g0, bv, g1, c3, g2, g3, aJ, g4, g5 int32
	var c4, g6, c5, g7, c6, c7, g8, g9, ha, hb, hc, hd, c8, he, hf, hg int32
	var c9, hh, da, bw, hi, db, hj, aK, aL, hk, bx, hl, hm, hn, ho, hp int32
	var N, hq, hr, hs, ht, hu, hv, by, aM, aN, aO, dc, dd, hw, hx, hy int32
	var hz, hA, hB, hC, bz, hD, hE, bA, de, hF, hG, hH, aP, aQ, bB, hI int32
	var df, dg, hJ, hK, A, hL, hM, dh, aR, aS, bC, hN, di, dj, dk, hO int32
	var dl, dm, dn, do, hP, dp, hQ, hR, dq, dr, ds, dt, hS, hT, hU, hV int32
	var hW, hX, O, hY, hZ, h0, du, h1, r, h2, aT, h3, dv, h4, bD, bE int32
	var h5, h6, aU, h7, h8, af, ag, h9, dw, ia, ib, ic, id, ie, dx, ig int32
	var ih, aV, dy, ii, ij, ik, il, im, in, io, dz, ip, iq, aW, aX, ir int32
	var dA, is, it, dB, iu, iv, iw, ix, iy, iz, iA, dC, iB, iC, iD, dD int32
	var iE, bF, iF, ah, ai, P, iG, aY, Q, iH, iI, iJ, iK, iL, aj, iM int32
	var dE, iN, iO, bG, iP, s, I, dF, iQ, aZ, iR, bH, iS, iT, iU, dG int32
	var u, v, t, iV, bI, bJ, bK, iW, dH, iX, iY, iZ, i0, i1, i2, i3 int32
	var dI, i4, i5, i6, i7, i8, i9, ja, dJ, jb, jc, bL, jd, dK, dL, je int32
	var jf, jg, jh, ji, jj, jk, dM, jl, jm, jn, jo, jp, jq, jr, i, j int32
	var k, l, js, jt, ju, jv, jw, jx, R, jy, jz, jA int32
	var dN, jB, jC, c, e, g, w, dO, dP, ak, dQ, a0, a1, a2, a3, dR float64
	var a4, dS, dT, bM, dU, dV, bN, dW, q, B, jD, bO, J, K, S, T float64
	var x, y, bP, bQ, n, o float64
	var al, bR, U, dX, dY, dZ, d0, bS, d1, d2, d3, bT, bU, bV, d4, d5 int64
	var bW, bX, a5, bY, d6, bZ, d7, d8 int64
	a6 = 0
	dN = float64(0)
	d9 = m.G1
	if d9 == 2 {
		goto x
	}
	C = l0
	z = l1
	b0 = a6
	b1 = a6
	c = dN
	e = dN
y:
	ei = m.G1
	if ei == 2 {
		goto z
	}
	f = a6
A:
	ep = m.G1
	if ep == 0 {
		goto B
	}
	am = b0
	d = b1
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	V = am
E:
	es = m.G1
	if es == 0 {
		goto F
	}
	W = C
	p = z
	an = V
G:
	et = m.G1
	if et == 0 {
		goto H
	}
	ao = an
I:
	eu = m.G1
	b6 = 0
	if base.B2i32(eu == b6)|base.B2i32(f == b6) != 0 {
		goto J
	}
	Y = W
K:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bc = ao
M:
	fw = m.G1
	if fw == 0 {
		u = Y
		v = p
		t = bc
		x = c
		y = e
		goto b
	}
	Z = Y
	bd = bc
g:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	ab = Z
	ac = p
	bf = bd
O:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	bg = bf
Q:
	f3 = m.G1
	if f3 == 0 {
		u = ab
		v = ac
		t = bg
		x = c
		y = e
		goto b
	}
	E = ab
	h = ac
	cx = bg
R:
	f4 = m.G1
	if f4 != 0 {
		goto S
	}
	aA = base.B2i32(h == 0)
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	F = aA
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	aB = E
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	ae = aB
Z:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	bm = F
ab:
	gJ = m.G1
	if gJ == 0 {
		u = ae
		v = h
		t = bm
		x = c
		y = e
		goto b
	}
	aE = ae
	H = bm
ac:
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aI = aE
	bs = h
	q = c
	B = e
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	bt = aI
ag:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	da = bt
ai:
	bw = da
aj:
	hi = m.G1
	if hi == 0 {
		goto ak
	}
	aK = bw
	aL = bs
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
	r = aK
an:
	h2 = m.G1
	if h2 == 0 {
		goto ao
	}
	aT = aL
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bE = aT
ar:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aU = bE
d:
	h7 = m.G1
	if h7 == 0 {
		goto au
	}
	af = r
	ag = aU
av:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	bF = H
ax:
	iF = m.G1
	if iF == 0 {
		u = af
		v = ag
		t = bF
		x = q
		y = B
		goto b
	}
	ah = af
	ai = ag
	P = bF
	J = q
	K = B
e:
	iG = m.G1
	if iG == 0 {
		goto ay
	}
	aY = ah
	Q = ai
az:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	iJ = m.G1
	if iJ == 0 {
		goto aC
	}
	aj = aY
aD:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	bG = P
aF:
	iP = m.G1
	if iP == 0 {
		u = aj
		v = Q
		t = bG
		x = J
		y = K
		goto b
	}
	s = aj
	I = Q
	dF = bG
	S = J
	T = K
aG:
	iQ = m.G1
	if iQ == 0 {
		goto aH
	}
	bH = dF
aI:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
	dG = bH
aK:
	u = s
	v = I
	t = dG
	x = S
	y = T
b:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	bI = u
	bJ = v
	bK = t
	bP = x
	bQ = y
h:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	jr = m.G1
	if jr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 32
	ed = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jB = *(*float64)(unsafe.Add(a, uint32(L)+16))
	jC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = ee
	z = eh
	b0 = ef
	b1 = eg
	c = jB
	e = jC
	goto y
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = l
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = o
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 32
	m.StepsLeft = b
	return 0
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	f = eo
	goto A
B:
	eq = m.G0
	b2 = eq - 16
	m.G0 = b2
	am = base.B2i32(C&1 == 0)
	d = b2
	goto C
D:
	if am != 0 {
		s = C
		I = z
		dF = am
		S = c
		T = e
		goto aG
	}
	V = base.B2i32(z&1 == 0)
	goto E
F:
	if V != 0 {
		E = C
		h = z
		cx = V
		goto R
	}
	if z == 1 {
		bI = C
		bJ = z
		bK = V
		bP = c
		bQ = e
		goto h
	}
	b3 = 1
	b4 = C >> (uint(b3) % 32)
	W = b4
	p = z >> (uint(b3) % 32)
	an = base.B2i32(b4 != -1073741824)
	goto G
H:
	if an != 0 {
		Z = W
		bd = an
		goto g
	}
	b5 = base.B2i32(p != -1)
	if p != -1 {
		Z = W
		bd = b5
		goto g
	}
	ao = b5
	goto I
J:
	a7 = 0
	ev = m.G1
	if ev == 2 {
		goto aP
	}
	X = 1073741824
	b7 = a7
	b8 = a7
aQ:
	eD = m.G1
	if eD == 2 {
		goto aR
	}
	b9 = a7
aS:
	eK = m.G1
	if eK == 0 {
		goto aT
	}
	ap = b7
	aq = b8
aU:
	eM = m.G1
	cb = 0
	if base.B2i32(eM == cb)|base.B2i32(b9 == cb) != 0 {
		goto aV
	}
	D = ap
aW:
	eP = m.G1
	if eP == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = W
		j = p
		k = ao
		n = c
		o = e
		l = 0
		goto a
	}
	Y = cf
	goto K
aP:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(a8)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = eA
	b7 = eB
	b8 = eC
	goto aQ
aY:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	cf = 0
	goto i
aR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b9 = eJ
	goto aS
aT:
	ca = X >> 31
	eL = *(*int32)(unsafe.Add(a, _consts[59]))
	ap = eL
	aq = ca ^ X - ca
	goto aU
aV:
	a9 = 1
	m.StepsLeft = b - 1
	eN = Fn3221(m, ap, a9, a9)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == a9 {
		goto aY
	}
	D = eN
	goto aW
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if ba&16384 != 0 {
		goto aZ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aq
	cd = ba
	ce = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ce
	if X < 0 {
		goto a1
	}
a2:
	cf = D
	goto i
aZ:
	cc = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	cd = cc
	ce = aq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(D))) = cd & -8193
	goto a2
L:
	cg = 0
	e2 = m.G1
	if e2 == 2 {
		goto a3
	}
	ar = 1
	ci = cg
a4:
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	cj = cg
a6:
	fg = m.G1
	if fg == 0 {
		goto a7
	}
	at = ci
a8:
	fi = m.G1
	ck = 0
	if base.B2i32(fi == ck)|base.B2i32(cj == ck) != 0 {
		goto a9
	}
	cl = ar
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	co = 1
	fv = m.G1
	if fv == co {
		i = Y
		j = p
		k = ao
		n = c
		o = e
		l = co
		goto a
	}
	bc = cn
	goto M
a3:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 8
	e6 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = e7
	ci = e8
	goto a4
bc:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = at
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cn = 0
	goto j
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cj = ff
	goto a6
a7:
	fh = m.G0
	as = fh - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	at = as
	goto a8
a9:
	m.StepsLeft = b - 1
	fj = Fn3034(m, 2, at)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bc
	}
	cl = fj
	goto ba
bb:
	m.G0 = at + 16
	cn = cl
	goto j
N:
	au = base.I32_div_s(Z, p)
	aa = Z - au*p
	if 0 < p {
		goto bd
	}
	if aa <= 0 {
		be = aa
		av = au
		goto k
	}
be:
	be = aa + p
	av = au - 1
k:
	aw = 1
	ab = be<<(uint(aw)%32) | aw
	ac = av<<(uint(aw)%32) | aw
	bf = av
	goto O
bd:
	if aa < 0 {
		goto be
	}
	be = aa
	av = au
	goto k
P:
	cp = 0
	fz = m.G1
	if fz == 2 {
		goto bf
	}
	ax = ab
	cr = cp
bg:
	fG = m.G1
	if fG == 2 {
		goto bh
	}
	cs = cp
bi:
	fN = m.G1
	if fN == 0 {
		goto bj
	}
	az = cr
bk:
	fP = m.G1
	ct = 0
	if base.B2i32(fP == ct)|base.B2i32(cs == ct) != 0 {
		goto bl
	}
	cu = ax
bm:
	fS = m.G1
	if fS == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f2 = m.G1
	if f2 == 1 {
		i = ab
		j = ac
		k = bf
		n = c
		o = e
		l = 2
		goto a
	}
	bg = cw
	goto Q
bf:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cq)))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ax = fE
	cr = fF
	goto bg
bo:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ax
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cw = 0
	goto l
bh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cs = fM
	goto bi
bj:
	fO = m.G0
	ay = fO - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	az = ay
	goto bk
bl:
	m.StepsLeft = b - 1
	fQ = Fn3034(m, 2, az)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bo
	}
	cu = fQ
	goto bm
bn:
	m.G0 = az + 16
	cw = cu
	goto l
S:
	aA = cx
	goto T
U:
	if aA != 0 {
		ah = E
		ai = h
		P = aA
		J = c
		K = e
		goto e
	}
	cy = h & 2
	if cy != 0 {
		ah = E
		ai = h
		P = cy
		J = c
		K = e
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = f6&31 - 4
	goto V
W:
	switch F {
	case 0:
		aE = E
		H = F
		goto ac
	default:
		ah = E
		ai = h
		P = F
		J = c
		K = e
		goto e
	case 6:
	}
	aB = E >> 1
	goto X
Y:
	bh = 0
	f9 = m.G1
	if f9 == 2 {
		goto bp
	}
	ad = aB
	cz = bh
	cA = bh
bq:
	gh = m.G1
	if gh == 2 {
		goto br
	}
	cB = bh
bs:
	gp = m.G1
	if gp == 0 {
		goto bt
	}
	aC = cz
	aD = cA
bu:
	gr = m.G1
	cD = 0
	if base.B2i32(gr == cD)|base.B2i32(cB == cD) != 0 {
		goto bv
	}
	G = aC
bw:
	gu = m.G1
	if gu == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gF = m.G1
	if gF == 1 {
		i = aB
		j = h
		k = F
		n = c
		o = e
		l = 3
		goto a
	}
	ae = cH
	goto Z
bp:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	gf = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ad = ge
	cz = gf
	cA = gg
	goto bq
by:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	cH = 0
	goto m
br:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cB = gn
	goto bs
bt:
	cC = ad >> 31
	gq = *(*int32)(unsafe.Add(a, _consts[59]))
	aC = gq
	aD = cC ^ ad - cC
	goto bu
bv:
	bj = 1
	m.StepsLeft = b - 1
	gs = Fn3221(m, aC, bj, bj)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == bj {
		goto by
	}
	G = gs
	goto bw
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if bk&16384 != 0 {
		goto bz
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = aD
	cF = bk
	cG = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cG
	if ad < 0 {
		goto bB
	}
bC:
	cH = G
	goto m
bz:
	cE = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	cF = cE
	cG = aD
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(G))) = cF & -8193
	goto bC
aa:
	m.StepsLeft = b - 1
	gH = Fn3293(m, ae, h)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = ae
		j = h
		k = F
		n = c
		o = e
		l = 4
		goto a
	}
	bm = gH
	goto ab
ad:
	g = *(*float64)(unsafe.Add(a, uint32(h+12)))
	bn = base.F64_eq(g, g)
	if bn == 0 {
		goto bD
	}
	if base.F64_eq(g, float64(0)) != 0 {
		bI = aE
		bJ = bn
		bK = H
		bP = c
		bQ = g
		goto h
	}
	cI = aE >> 1
	w = base.F64_convert_i32_s(cI)
	al = base.I64_reinterpret_f64(g)
	bR = al << 1
	if bR == 0 {
		goto n
	}
	if base.F64_ne(g, g) != 0 {
		goto n
	}
	U = base.I64_reinterpret_f64(w)
	cJ = 2047
	bo = base.I32_wrap_i64(int64(uint64(U)>>52)) & cJ
	if bo != cJ {
		goto bE
	}
n:
	dO = base.F64_mul(w, g)
	ak = base.F64_div(dO, dO)
c:
	cV = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		goto bF
	}
	dQ = w
bG:
	if cI != 0 {
		goto bH
	}
	a0 = w
bI:
	a1 = base.F64_div(base.F64_sub(w, a0), g)
	d8 = base.I64_reinterpret_f64(a1)
	cW = base.I32_wrap_i64(int64(uint64(d8)>>52)) & 2047
	if uint32(cW) <= 1074 {
		goto bJ
	}
	dT = a1
bK:
	bM = dT
bL:
	cX = base.F64_lt(base.F64_mul(g, a0), float64(0))
	if cX != 0 {
		goto bM
	}
	dU = bM
bN:
	if cX != 0 {
		goto bO
	}
	dV = math.Float64frombits(uint64(0x8000000000000000))
bP:
	cY = cV
	bN = dU
	dW = base.F64_add(a0, dV)
bQ:
	aI = base.B2i32(base.F64_lt(bN, float64(1.073741824e+09)) == 0)
	bs = cY
	q = bN
	B = dW
	goto ae
bD:
	cY = bn
	bN = g
	dW = g
	goto bQ
bE:
	dX = U << 1
	if uint64(dX) <= uint64(bR) {
		goto bR
	}
	cK = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if bo == 0 {
		goto bS
	}
	aF = bo
	bS = U&4503599627370495 | 4503599627370496
bT:
	if cK == 0 {
		goto bU
	}
	aG = cK
	bT = al&4503599627370495 | 4503599627370496
bV:
	if aG < aF {
		goto bW
	}
	bW = bS
	br = aF
bX:
	bX = bW - bT
	if bX < 0 {
		a5 = bW
		goto o
	}
	if bX != 0 {
		a5 = bX
		goto o
	}
	ak = base.F64_mul(w, float64(0))
	goto c
bR:
	if bR == dX {
		goto bY
	}
	dP = w
bZ:
	ak = dP
	goto c
bY:
	dP = base.F64_mul(w, float64(0))
	goto bZ
bS:
	cL = 0
	dY = U << 12
	if 0 <= dY {
		goto b0
	}
	bp = cL
b1:
	aF = bp
	bS = U << (uint(base.I64_extend_i32_u(1-bp)) % 64)
	goto bT
b0:
	dZ = dY
	cM = cL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM - 1
	d0 = dZ << 1
	if 0 <= d0 {
		dZ = d0
		cM = cN
		goto b2
	}
	bp = cN
	goto b1
bU:
	cO = 0
	d1 = al << 12
	if 0 <= d1 {
		goto b3
	}
	bq = cO
b4:
	aG = bq
	bT = al << (uint(base.I64_extend_i32_u(1-bq)) % 64)
	goto bV
b3:
	d2 = d1
	cP = cO
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	d3 = d2 << 1
	if 0 <= d3 {
		d2 = d3
		cP = cQ
		goto b5
	}
	bq = cQ
	goto b4
bW:
	bU = bS
	cR = aF
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - bT
	if bV < 0 {
		d4 = bU
		goto p
	}
	if bV != 0 {
		d4 = bV
		goto p
	}
	ak = base.F64_mul(w, float64(0))
	goto c
b7:
	bW = d5
	br = aG
	goto bX
p:
	d5 = d4 << 1
	cS = cR - 1
	if aG < cS {
		bU = d5
		cR = cS
		goto b6
	}
	goto b7
o:
	if uint64(a5) <= 4503599627370495 {
		goto b8
	}
	bZ = a5
	aH = br
b9:
	if 0 < aH {
		goto ca
	}
	d7 = int64(uint64(bZ) >> (uint(base.I64_extend_i32_u(1-aH)) % 64))
cb:
	ak = base.F64_reinterpret_i64(d7 | U&int64(-9223372036854775807-1))
	goto c
b8:
	bY = a5
	cT = br
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT - 1
	d6 = bY << 1
	if uint64(bY) < 2251799813685248 {
		bY = d6
		cT = cU
		goto cc
	}
	bZ = d6
	aH = cU
	goto b9
ca:
	d7 = bZ - 4503599627370496 | base.I64_extend_i32_u(aH)<<52
	goto cb
bF:
	dQ = ak
	goto bG
bH:
	a0 = dQ
	goto bI
bJ:
	if uint32(cW) <= 1021 {
		goto cd
	}
	a2 = base.F64_abs(a1)
	a3 = base.F64_sub(base.F64_add(base.F64_add(a2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a2)
	if base.F64_gt(a3, float64(0.5)) != 0 {
		goto ce
	}
	dR = base.F64_add(a2, a3)
	if base.F64_le(a3, float64(-0.5)) == 0 {
		a4 = dR
		goto q
	}
	a4 = base.F64_add(dR, float64(1))
q:
	if d8 < 0 {
		goto cf
	}
	dS = a4
cg:
	dT = dS
	goto bK
cd:
	bM = base.F64_mul(a1, float64(0))
	goto bL
ce:
	a4 = base.F64_add(base.F64_add(a2, a3), float64(-1))
	goto q
cf:
	dS = base.F64_neg(a4)
	goto cg
bM:
	dU = base.F64_add(bM, float64(-1))
	goto bN
bO:
	dV = g
	goto bP
af:
	if aI != 0 {
		c0 = aI
		goto r
	}
	gM = base.B2i32(base.F64_ge(q, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(q, float64(-1.073741824e+09)) == 0 {
		c0 = gM
		goto r
	}
	cZ = 1
	bw = base.I32_trunc_sat_f64_s(q)<<(uint(cZ)%32) | cZ
	goto aj
r:
	bt = c0
	goto ag
ah:
	c1 = 0
	gO = m.G1
	if gO == 2 {
		goto ch
	}
	bO = q
	bu = c1
ci:
	gU = m.G1
	if gU == 2 {
		goto cj
	}
	bv = c1
ck:
	g1 = m.G1
	c3 = 0
	if base.B2i32(g1 == c3)|base.B2i32(bv == c3) != 0 {
		goto cl
	}
	aJ = bu
cm:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bv == 1) != 0 {
		goto cn
	}
	c5 = aJ
co:
	g7 = m.G1
	if g7 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hh = m.G1
	if hh == 1 {
		i = bt
		j = bs
		k = H
		n = q
		o = B
		l = 5
		goto a
	}
	da = c9
	goto ai
ch:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gS)))
	jD = *(*float64)(unsafe.Add(a, uint32(c2)))
	gT = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bO = jD
	bu = gT
	goto ci
t:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = c7
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*float64)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 12
	c9 = 0
	goto s
cj:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bv = g0
	goto ck
cl:
	m.StepsLeft = b - 1
	g2 = Fn3268(m, bO)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		c6 = bu
		c7 = 0
		goto t
	}
	aJ = g2
	goto cm
cn:
	m.StepsLeft = b - 1
	g5 = Fn3236(m, aJ)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	g6 = m.G1
	if g6 == c4 {
		c6 = aJ
		c7 = c4
		goto t
	}
	c5 = g5
	goto co
cp:
	c9 = c5
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	db = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	hj = *(*int32)(unsafe.Add(a, _consts[62]))
	aK = db
	aL = hj
	goto al
am:
	bx = 0
	hl = m.G1
	if hl == 2 {
		goto cq
	}
	by = aK
	aM = aL
	aN = 4
	aO = 20
	dc = bx
	dd = bx
cr:
	hw = m.G1
	if hw == 2 {
		goto cs
	}
	bz = bx
ct:
	hD = m.G1
	if hD == 0 {
		goto cu
	}
	aP = by
	aQ = dc
	bB = dd
cv:
	hI = m.G1
	df = 0
	if base.B2i32(hI == df)|base.B2i32(bz == df) != 0 {
		goto cw
	}
	A = aP
cx:
	hL = m.G1
	hM = m.G1
	if hM != 0 {
		goto cy
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if A&3 != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR&31 != 26 {
		goto f
	}
	if aR&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR & -131078
	dj = aR
	dk = dh
cz:
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	dl = dj
	dm = dk
	dn = base.B2i32(hO&64 == 0)
cA:
	if dn != 0 {
		goto cB
	}
	do = 1
cC:
	if do != 0 {
		goto cD
	}
cE:
	hR = m.G1
	if hR == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h1 = m.G1
	if h1 == 1 {
		i = aK
		j = aL
		k = H
		n = q
		o = B
		l = 6
		goto a
	}
	r = du
	goto an
cq:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(N)))
	hr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = hq
	aM = hv
	aN = hr
	aO = hs
	dc = ht
	dd = hu
	goto cr
v:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = dt
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bB
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	du = 0
	goto u
cs:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	bz = hC
	goto ct
cu:
	hE = m.G0
	bA = hE - 16
	m.G0 = bA
	de = 12
	hF = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+de)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+328)))
	aP = hH
	aQ = bA
	bB = bA + de
	goto cv
cw:
	dg = 1
	m.StepsLeft = b - 1
	hJ = Fn4429(m, aP, aM, aN, dg, aO, bB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dg {
		dq = aP
		dr = aN
		ds = aO
		dt = 0
		goto v
	}
	A = hJ
	goto cx
cy:
	dl = aN
	dm = aO
	dn = aM
	goto cA
f:
	aS = int32(uint32(dh-12) >> 2)
	bC = 127
	hN = base.B2i32(uint32(aS) < uint32(bC))
	if uint32(aS) < uint32(bC) {
		goto cG
	}
	di = bC
cH:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = di<<19 | 1610612736
	dj = hN
	dk = aS
	goto cz
cG:
	di = aS
	goto cH
cB:
	do = hL
	goto cC
cD:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bz == 1) != 0 {
		goto cI
	}
cJ:
	goto cE
cI:
	m.StepsLeft = b - 1
	Fn4430(m, A)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hQ = m.G1
	if hQ == dp {
		dq = A
		dr = dl
		ds = dm
		dt = dp
		goto v
	}
	goto cJ
cF:
	m.G0 = aQ + 16
	du = A
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = B
	aT = base.B2i32(r == 0)
	goto ap
aq:
	if aT != 0 {
		aU = aT
		goto d
	}
	dv = r & 3
	if dv != 0 {
		aU = dv
		goto d
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bD = h4 & 8
	if bD != 0 {
		aU = bD
		goto d
	}
	bE = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn8400(m, r)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		i = r
		j = bE
		k = H
		n = q
		o = B
		l = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = h8
	ag = r
	goto av
aw:
	dw = 0
	ia = m.G1
	if ia == 2 {
		goto cK
	}
	aV = ag
	dy = dw
cL:
	ii = m.G1
	if ii == 2 {
		goto cM
	}
	dz = dw
cN:
	ip = m.G1
	if ip == 0 {
		goto cO
	}
	aX = dy
cP:
	ir = m.G1
	dA = 0
	if base.B2i32(ir == dA)|base.B2i32(dz == dA) != 0 {
		goto cQ
	}
	dB = aV
cR:
	iu = m.G1
	if iu == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iE = m.G1
	if iE == 1 {
		i = af
		j = ag
		k = H
		n = q
		o = B
		l = 8
		goto a
	}
	bF = dD
	goto ax
cK:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dx)))
	ih = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aV = ig
	dy = ih
	goto cL
cT:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aV
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aX
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	dD = 0
	goto w
cM:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dz = io
	goto cN
cO:
	iq = m.G0
	aW = iq - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	aX = aW
	goto cP
cQ:
	m.StepsLeft = b - 1
	is = Fn3034(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cT
	}
	dB = is
	goto cR
cS:
	m.G0 = aX + 16
	dD = dB
	goto w
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	aY = d + 12
	Q = d + 8
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5852(m, aY, Q)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		i = aY
		j = Q
		k = P
		n = J
		o = K
		l = 9
		goto a
	}
	goto aB
aC:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = iL
	goto aD
aE:
	dE = 1
	m.StepsLeft = b - 1
	iN = Fn8594(m, aj, 3713, dE, d)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == dE {
		i = aj
		j = Q
		k = P
		n = J
		o = K
		l = 10
		goto a
	}
	bG = iN
	goto aF
aH:
	aZ = 2
	if s == 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	if s&2 != 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(s)))
	if iR&31 != 10 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	bH = aZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	iT = Fn3293(m, s, I)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		i = s
		j = I
		k = bH
		n = S
		o = T
		l = 11
		goto a
	}
	dG = iT
	goto aK
aL:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
aM:
	dH = 0
	iX = m.G1
	if iX == 2 {
		goto cU
	}
	dI = dH
cV:
	i4 = m.G1
	if i4 == 2 {
		goto cW
	}
	dJ = dH
cX:
	jb = m.G1
	if jb == 0 {
		goto cY
	}
	bL = dI
cZ:
	jd = m.G1
	dK = 0
	if base.B2i32(jd == dK)|base.B2i32(dJ == dK) != 0 {
		goto c0
	}
c1:
	jf = m.G1
	if jf == 0 {
		goto c2
	}
c3:
	jq = m.G1
	if jq == 1 {
		i = bI
		j = bJ
		k = bK
		n = bP
		o = bQ
		l = 12
		goto a
	}
	goto aN
cU:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dI = i3
	goto cV
c4:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = dL
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + dM
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + dM
	goto c3
cW:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dJ = ja
	goto cX
cY:
	jc = *(*int32)(unsafe.Add(a, _consts[63]))
	bL = jc
	goto cZ
c0:
	dL = 0
	m.StepsLeft = b - 1
	Fn3962(m, bL, 16949946, dL)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bD, bE, bF, bG, bH, az, bI, bJ, aA, f, bK, bL, bM, bN, bO int32
	var bP, bQ, aB, bR, k, aC, bS, bT, bU, aD, bV, bW, bX, bY, bZ, l int32
	var b0, b1, b2, b3, b4, b5, v, S, T, U, V, W, b6, b7, b8, b9 int32
	var ca, cb, cc, w, cd, aE, x, ce, cf, cg, ch, ci, y, cj, ck, cl int32
	var cm, d, aF, aG, aH, cn, co, cp, cq, cr, cs, ct, X, cu, Y, cv int32
	var aI, aJ, r, cw, z, A, i, cx, aK, cy, cz, n, cA, cB, cC, Z int32
	var cD, cE, aa, aL, aM, aN, cF, aO, cG, cH, aP, aQ, aR, aS, cI, cJ int32
	var cK, cL, cM, cN, B, cO, cP, cQ, aT, cR, c, cS, C, aU, cT, cU int32
	var aV, ab, D, E, F, o, p, cV, aW, cW, s, ac, cX, ad, aX, ae int32
	var cY, aY, G, af, ag, cZ, aZ, c0, c1, ah, c2, c3, ai, a0, a1, a2 int32
	var a3, a4, a5, aj, ak, al, H, c4, a6, j, e, a7, am, c5, a8, a9 int32
	var g, ba, t, I, c6, J, an, bb, c7, bc, c8, bd, c9, ao, be, K int32
	var bf, da, bg, L, bh, db, bi, bj, bk, bl, u, N, dc, O, ap, bm int32
	var dd, bn, de, bo, df, aq, bp, bq, P, br, dg, bs, bt, bu, bv, bw int32
	var bx, by, Q, dh, di, dj, dk, bz, bA, dl, ar, as, at, au, av, aw int32
	var ax, dm, dn, do, dp, dq, dr, q, ds, dt, du, ay, dv, bB, R, dw int32
	var dx, dy, dz, dA, dB, dC, bC, dD, dE, dF int32
	h = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	aA = l0
	f = l1
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	aB = h
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	k = aA
	aC = h
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
q:
	bU = m.G1
	aD = 0
	if base.B2i32(bU == aD)|base.B2i32(aB == aD) != 0 {
		goto r
	}
	bB = k
s:
	R = bB
b:
	dw = m.G1
	if dw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bI
	f = bJ
	goto k
u:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = k
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = f
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	m.StepsLeft = b
	return 0
l:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aB = bQ
	goto m
n:
	if f&1 == 0 {
		k = 2
		aC = base.B2i32(f == 0)
		goto o
	}
	m.StepsLeft = b
	return 0 - f
p:
	if aC != 0 {
		R = k
		goto b
	}
	if f&2 != 0 {
		R = k
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT&31 != 10 {
		R = k
		goto b
	}
	goto q
r:
	bV = m.G1
	if bV == 2 {
		goto v
	}
	v = f
	S = 0
	T = h
	U = h
	V = h
	W = h
w:
	b6 = m.G1
	if b6 == 2 {
		goto x
	}
	w = h
y:
	cd = m.G1
	aE = 0
	if base.B2i32(cd == aE)|base.B2i32(w == aE) != 0 {
		goto z
	}
	c = U
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	D = v
	E = S
	F = T
	o = V
	p = W
C:
	cV = m.G1
	if D != 0 {
		goto D
	}
	aW = 1
E:
	if aW != 0 {
		goto F
	}
	a6 = D
	j = E
	e = F
	a7 = o
	am = p
G:
	c5 = m.G1
	if c5 != 0 {
		goto H
	}
	a8 = e & 3
	a9 = e << 2
	g = j + a9
	ba = 0
	if 4 <= uint32(e) {
		goto I
	}
	be = ba
J:
	K = j + (a9 - be<<2) - 4
	bf = a8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = da ^ -1
	bg = bf - 1
	if bg != 0 {
		K = K - 4
		bf = bg
		goto K
	}
L:
	L = j
	bh = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	bi = db + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto N
	}
	bj = bh - 1
	if bj != 0 {
		L = L + 4
		bh = bj
		goto M
	}
	bA = -1
O:
	dl = m.G1
	if dl == 0 {
		ay = bA
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dv = m.G1
	if dv == 1 {
		goto u
	}
	bB = ay
	goto s
v:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = b0
	S = b5
	T = b1
	U = b2
	V = b3
	W = b4
	goto w
d:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ax
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aw
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	ay = 0
	goto c
x:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	w = cc
	goto y
z:
	x = 0
	ce = m.G1
	if ce == 2 {
		goto P
	}
	d = v
	aF = x
	aG = x
	aH = x
Q:
	cn = m.G1
	if cn == 2 {
		goto R
	}
	X = x
S:
	cu = m.G1
	if cu == 0 {
		goto T
	}
	z = aF
	A = aG
	i = aH
U:
	cx = m.G1
	aK = 0
	if base.B2i32(cx == aK)|base.B2i32(X == aK) != 0 {
		goto V
	}
	n = z
W:
	cA = m.G1
	if cA == 0 {
		goto X
	}
	aM = d
	aN = A
Y:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(X == 1) != 0 {
		goto Z
	}
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		ar = v
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = 0
		goto d
	}
	c = aT
	goto A
P:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = cj
	aF = cm
	aG = ck
	aH = cl
	goto Q
f:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aT = 0
	goto e
R:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	X = ct
	goto S
T:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y&16384 == 0 {
		goto ac
	}
	aI = int32(uint32(Y)>>15) & 511
ad:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	r = d + 4
a:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	z = int32(uint32(Y)>>13) & 1
	A = cw
	i = aI
	goto U
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aI = cv
	goto ad
g:
	switch d {
	case 0:
		r = 18731348
		goto a
	default:
	case 2:
		goto ae
	case 6:
		goto af
	}
	if d&1 != 0 {
		goto ag
	}
	aJ = 18732892
ah:
	r = aJ
	goto a
af:
	r = 18731344
	goto a
ae:
	r = 18731340
	goto a
ag:
	aJ = 18731276
	goto ah
V:
	m.StepsLeft = b - 1
	cy = Fn3221(m, A, i, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aP = d
		aQ = z
		aR = A
		aS = 0
		goto f
	}
	n = cy
	goto W
X:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cB&64 != 0 {
		goto ai
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n+16)))
	Z = cC
aj:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cD&64 != 0 {
		goto ak
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = cE
al:
	if uint32(i) < 1073741824 {
		goto am
	}
	aM = aa
	aN = Z
	goto Y
ai:
	Z = n + 12
	goto aj
ak:
	aa = d + 12
	goto al
am:
	if i == 0 {
		goto h
	}
	aL = i << 2
	if aL == 0 {
		goto h
	}
	base.MemoryCopy(m, Z, aa, aL)
h:
	aT = n
	goto e
Z:
	m.StepsLeft = b - 1
	Fn4515(m, 4, i)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cG = m.G1
	if cG == aO {
		aP = aM
		aQ = n
		aR = aN
		aS = aO
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dh = m.G1
	if dh == 0 {
		goto an
	}
ao:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(w == 2) != 0 {
		goto ap
	}
	bz = Q
aq:
	bA = bz
	goto O
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = C & 16384
	if aU == 0 {
		goto ar
	}
	aV = c + 12
	ab = int32(uint32(C)>>15) & 511
as:
	if ab == 0 {
		ay = -1
		goto c
	}
	D = base.B2i32(C&8192 == 0)
	E = aV
	F = ab
	o = aU
	p = C
	goto C
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = cT
	ab = cU
	goto as
D:
	aW = cV
	goto E
F:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	G = D
	af = E
	ag = F
au:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(w == 1) != 0 {
		goto av
	}
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	a2 = G
	a3 = o
	a4 = p
ay:
	a5 = a2
	aj = af
	ak = ag
	al = a3
	H = a4
az:
	c4 = m.G1
	if c4 == 0 {
		bv = aj
		bw = ak
		bx = al
		by = H
		Q = H & -8193
		goto i
	}
	a6 = a5
	j = aj
	e = ak
	a7 = al
	am = H
	goto G
at:
	s = E
	ac = F
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = cX + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		a5 = ad
		aj = s
		ak = ac
		al = o
		H = p
		goto az
	}
	aX = s + 4
	ae = ac - 1
	if ae != 0 {
		s = aX
		ac = ae
		goto aA
	}
	if o == 0 {
		goto aB
	}
	aY = int32(uint32(p)>>15) & 511
aC:
	G = aY + 1
	af = aX
	ag = ae
	goto au
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aY = cY
	goto aC
av:
	m.StepsLeft = b - 1
	Fn3229(m, c, G)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	c0 = m.G1
	if c0 == aZ {
		ar = G
		as = af
		at = ag
		au = c
		av = o
		aw = p
		ax = aZ
		goto d
	}
	goto aw
ax:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&16384 == 0 {
		goto aD
	}
	ai = c + 12
	a0 = int32(uint32(ah)>>15) & 511
aE:
	a1 = a0<<2 + ai - 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	a2 = a1
	a3 = ai
	a4 = ah
	goto ay
aD:
	c2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ai = c2
	a0 = c3
	goto aE
H:
	bt = a7
	bu = a6
aF:
	bv = j
	bw = e
	bx = bt
	by = am
	Q = bu
	goto i
I:
	t = ba
	I = g - 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6 ^ J
	an = 2
	bb = g + (t^1073741822)<<(uint(an)%32)
	c7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = c7 ^ J
	bc = g + (t^1073741821)<<(uint(an)%32)
	c8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c8 ^ J
	bd = g + (t^1073741820)<<(uint(an)%32)
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c9 ^ J
	ao = t + 4
	if e&-4 != ao {
		t = ao
		I = I - 16
		goto aG
	}
	if a8 == 0 {
		goto L
	}
	be = ao
	goto J
N:
	bk = e & 3
	bl = 0
	if 4 <= uint32(e) {
		goto aH
	}
	bp = bl
aI:
	bq = 2
	P = j + (e<<(uint(bq)%32) - bp<<(uint(bq)%32)) - 4
	br = bk
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dg ^ -1
	bs = br - 1
	if bs != 0 {
		P = P - 4
		br = bs
		goto aJ
	}
aK:
	bt = g
	bu = am | 8192
	goto aF
aH:
	u = bl
	N = j + e<<2 - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	O = -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc ^ O
	ap = 2
	bm = g + (u^1073741822)<<(uint(ap)%32)
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd ^ O
	bn = g + (u^1073741821)<<(uint(ap)%32)
	de = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = de ^ O
	bo = g + (u^1073741820)<<(uint(ap)%32)
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = df ^ O
	aq = u + 4
	if e&-4 != aq {
		u = aq
		N = N - 16
		goto aL
	}
	if bk == 0 {
		goto aK
	}
	bp = aq
	goto aI
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	goto ao
ap:
	m.StepsLeft = b - 1
	dj = Fn3236(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ar = Q
		as = bv
		at = bw
		au = c
		av = bx
		aw = by
		ax = 2
		goto d
	}
	bz = dj
	goto aq
t:
	m.StepsLeft = b
	return R
}
func Fn6885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, em, en, eo, ep, eq, S, er, es, et, eu, e, c, cz, ar, ev int32
	var ew, ex, ey, ez, eA, eB, l, eC, br, eD, eE, cA, cB, eF, cC, d int32
	var a6, eG, bs, eH, y, eI, bt, bu, cD, eJ, bv, cE, cF, eK, cG, cH int32
	var cI, bw, bx, cJ, eL, cK, as, a7, by, bz, cL, eM, bA, cM, cN, eN int32
	var cO, cP, cQ, bB, bC, cR, eO, cS, at, a8, T, cT, eP, eQ, w, eR int32
	var U, au, eS, cU, cV, eT, eU, eV, eW, eX, bD, eY, eZ, f, cW, e0 int32
	var e1, e2, e3, e4, e5, e6, V, e7, bE, e8, e9, cX, cY, bF, fa, cZ int32
	var fb, fc, c0, fd, fe, W, ff, fg, c1, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, c2, fq, fr, c3, fs, av, aw, ft, fu, fv, fw, fx, fy, bG int32
	var fz, fA, fB, fC, fD, fE, ax, fF, c4, fG, fH, fI, fJ, fK, bH, fL int32
	var fM, g, c5, fN, fO, fP, fQ, fR, fS, fT, X, fU, bI, fV, fW, c6 int32
	var c7, bJ, fX, c8, fY, fZ, c9, f0, f1, Y, f2, f3, da, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, db, gd, ge, dc, gf, ay, az, gg, gh, gi int32
	var gj, gk, gl, bK, gm, gn, gp, dd, gq, gr, a9, aA, gs, gt, bL, bM int32
	var gu, de, gv, gw, gx, gy, gz, bN, gA, gB, h, df, gC, gD, gE, gF int32
	var gG, gH, gI, Z, gJ, bO, gK, gL, dg, dh, bP, gM, di, gN, gO, dj int32
	var gP, gQ, aa, gR, gS, dk, gT, gU, gV, gW, gX, gY, gZ, g0, g1, dl int32
	var g2, g3, dm, g4, aB, aC, g5, g6, g7, g8, g9, ha, bQ, hb, hc, hd int32
	var he, hf, dn, ba, do, x, dp, bb, hg, hh, aD, hi, dq, o, bR, hj int32
	var hk, dr, ds, hl, z, hm, ab, aE, hn, dt, ho, hp, hq, hr, hs, bS int32
	var ht, hu, i, du, hv, hw, hx, hy, hz, hA, hB, ac, hC, bT, hD, hE int32
	var dv, dw, bU, hF, dx, hG, hH, dy, hI, hJ, ad, hK, hL, dz, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, dA, hV, hW, dB, hX, aF, aG, hY, hZ int32
	var h0, h1, h2, h3, bV, h4, h5, h6, h7, h8, h9, aH, ia, dC, ib, ic int32
	var id, ie, ig, bW, ih, ii, j, dD, ij, ik, il, im, in, io, ip, ae int32
	var iq, bX, ir, is, dE, dF, bY, it, dG, iu, iv, dH, iw, ix, af, iy int32
	var iz, dI, iA, iB, iC, iD, iE, iF, iG, iH, iI, dJ, iJ, iK, dK, iL int32
	var aI, aJ, iM, iN, iO, iP, iQ, iR, bZ, iS, iT, iU, iV, iW, bc, aK int32
	var iX, iY, dL, dM, iZ, dN, bd, dO, D, dP, dQ, i0, E, dR, b0, i1 int32
	var b1, b2, dS, i2, b3, dT, dU, i3, dV, dW, dX, b4, b5, dY, i4, dZ int32
	var aL, aM, i5, F, d0, b6, i6, b7, b8, d1, i7, b9, d2, d3, i8, d4 int32
	var d5, d6, ca, cb, d7, i9, d8, aN, aO, ja, ag, aP, aQ, jb, jc, jd int32
	var cc, je, A, aR, aS, jf, d9, jg, jh, be, aT, ji, jj, jk, bf, jl int32
	var ea, jm, jn, bg, bh, jo, jp, jq, cd, jr, eb, G, ah, aU, aV, js int32
	var jt, ju, bi, jv, jw, jx, ec, jy, p, q, r, s, t, jz, jA, jB int32
	var jC, jD, jE, ai, jF, jG, jH int32
	var ed, jI, jJ, n, k, jK, H, jL, jM, ce, cf, jN, cg, ch, ee, jO float64
	var aW, aj, bj, jP, I, jQ, jR, ci, cj, jS, ck, cl, ef, jT, aX, ak float64
	var bk, bl, bm, jU, eg, cm, B, jV, J, jW, jX, cn, co, jY, cp, cq float64
	var eh, jZ, aY, al, K, L, C, j0, N, j1, j2, cr, cs, j3, ct, cu float64
	var ei, j4, aZ, am, bn, j5, O, j6, j7, cv, cw, j8, cx, cy, ej, j9 float64
	var a0, an, bo, bp, bq, ka, ek, el, P, a1, ao, ap, a2, a3, Q, R float64
	var a4, a5, u, v float64
	aq = 0
	ed = float64(0)
	em = m.G1
	if em == 2 {
		goto N
	}
	e = l0
	c = l1
	cz = aq
	ar = aq
	n = ed
	k = ed
O:
	ev = m.G1
	if ev == 2 {
		goto P
	}
	l = aq
Q:
	eC = m.G1
	if eC != 0 {
		goto R
	}
	br = c & 1
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	d = cz
	a6 = aq
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	au = ar
W:
	eS = m.G1
	cU = 0
	if base.B2i32(eS == cU)|base.B2i32(l == cU) != 0 {
		goto X
	}
	bj = n
Y:
	fD = m.G1
	if fD == 0 {
		goto Z
	}
	ax = e
aa:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(l == 1) != 0 {
		goto ab
	}
	bk = k
ac:
	gr = m.G1
	if gr == 0 {
		bL = ax
		bM = au
		cm = bk
		B = base.F64_div(bj, bk)
		goto ad
	}
	a9 = ax
	aA = au
	bl = bj
	bm = bk
C:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(l == 2) != 0 {
		goto ae
	}
	eg = bl
af:
	bL = a9
	bM = aA
	cm = bm
	B = eg
ad:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(l == 3) != 0 {
		goto ag
	}
	K = cm
ah:
	hf = m.G1
	if hf == 0 {
		goto ai
	}
	x = bL
	dp = d
	bb = bM
	L = B
	C = K
aj:
	hg = m.G1
	if hg == 0 {
		goto ak
	}
	aD = dp
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	o = aD
	bR = bb
an:
	hj = m.G1
	if hj == 0 {
		goto ao
	}
	aE = bR
ap:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(l == 4) != 0 {
		goto aq
	}
	bn = L
ar:
	h8 = m.G1
	if h8 == 0 {
		goto as
	}
	aH = x
at:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(l == 5) != 0 {
		goto au
	}
	bo = C
av:
	iW = m.G1
	if iW == 0 {
		dL = aH
		dM = aE
		el = bo
		P = base.F64_div(bn, bo)
		goto aw
	}
	bc = aH
	aK = aE
	bp = bn
	bq = bo
D:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(l == 6) != 0 {
		goto ax
	}
	ek = bp
ay:
	dL = bc
	dM = aK
	el = bq
	P = ek
aw:
	iZ = m.G1
	if iZ == 0 {
		goto az
	}
	D = dL
	dP = o
	dQ = dM
	ao = P
	ap = el
aA:
	i0 = m.G1
	if i0 == 0 {
		goto aB
	}
	ag = D
	aP = dP
	aQ = dQ
	a2 = ao
	a3 = ap
u:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(l == 7) != 0 {
		goto aC
	}
	cc = ag
aD:
	je = m.G1
	if je == 0 {
		goto aE
	}
	A = cc
	aR = aP
	aS = aQ
	Q = a2
	R = a3
r:
	jf = m.G1
	if jf == 0 {
		goto aF
	}
	be = aR
	aT = aS
aG:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(l == 8) != 0 {
		goto aH
	}
	bf = be
aI:
	jl = m.G1
	if jl == 0 {
		goto aJ
	}
	bg = A
	bh = c
aK:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(l == 9) != 0 {
		goto aL
	}
	cd = bg
aM:
	jr = m.G1
	if jr == 0 {
		goto aN
	}
	G = cd
	ah = bh
	aU = bf
	aV = aT
	a4 = Q
	a5 = R
s:
	js = m.G1
	if js == 0 {
		goto aO
	}
	bi = G
aP:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(l == 10) != 0 {
		goto aQ
	}
	ec = bi
aR:
	jy = m.G1
	if jy == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 32
	eq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	es = *(*int32)(unsafe.Add(a, uint32(S)+8))
	et = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jI = *(*float64)(unsafe.Add(a, uint32(S)+16))
	jJ = *(*float64)(unsafe.Add(a, uint32(S)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = er
	c = eu
	cz = es
	ar = et
	n = jI
	k = jJ
	goto O
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = t
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = s
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = v
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 32
	m.StepsLeft = b
	return 0
P:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	l = eB
	goto Q
R:
	br = aq
	goto S
T:
	if br == 0 {
		goto aT
	}
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = cC
	a6 = cC & 1
	goto U
aT:
	eE = base.B2i32(c == 0)
	if c == 0 {
		ag = e
		aP = eE
		aQ = ar
		a2 = n
		a3 = k
		goto u
	}
	cA = c & 2
	if cA != 0 {
		ag = e
		aP = cA
		aQ = ar
		a2 = n
		a3 = k
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	eF = base.B2i32(cB&31 != 10)
	if cB&31 != 10 {
		x = e
		dp = eF
		bb = ar
		L = n
		C = k
		goto aj
	}
	goto aU
V:
	if a6 == 0 {
		goto aV
	}
aW:
	y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y&1 == 0 {
		goto aX
	}
aY:
	if a6 != 0 {
		goto aZ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&16384 == 0 {
		goto a0
	}
	bv = 1
	cE = bt & 16744448
	if cE == 0 {
		as = bv
		goto h
	}
	cF = d + 12
	eK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if eK == 0 {
		goto a1
	}
	a7 = 0
v:
	if a7 == 0 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
a2:
	if br != 0 {
		goto a3
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&16384 == 0 {
		goto a4
	}
	bA = 1
	cM = by & 16744448
	if cM == 0 {
		at = bA
		goto i
	}
	cN = c + 12
	eN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if eN == 0 {
		goto a5
	}
	a8 = 0
w:
	if a8 == 0 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
	m.StepsLeft = b
	return 6
b:
	au = U
	goto W
E:
	if w&1 != 0 {
		a9 = e
		aA = w
		bl = n
		bm = k
		goto C
	}
	if w == 0 {
		U = w
		goto b
	}
	if w&2 != 0 {
		U = w
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if eR&31 == 10 {
		a9 = e
		aA = w
		bl = n
		bm = k
		goto C
	}
	U = w
	goto b
t:
	if d == 0 {
		U = T
		goto b
	}
	if T != 0 {
		U = T
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	eP = base.B2i32(cT&31 != 10)
	if cT&31 != 10 {
		U = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = eQ
	goto E
aV:
	bs = d & 2
	if d == 0 {
		T = bs
		goto t
	}
	if bs != 0 {
		T = bs
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if eH&31 != 10 {
		T = 0
		goto t
	}
	goto aW
x:
	if a6 != 0 {
		w = y
		goto E
	}
	T = d & 2
	goto t
aX:
	if y == 0 {
		goto x
	}
	if y&2 != 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(y)))
	if eI&31 != 10 {
		goto x
	}
	goto aY
aZ:
	if d == 1 {
		goto a2
	}
	G = e
	ah = c
	aU = d
	aV = y
	a4 = n
	a5 = k
	goto s
h:
	a7 = as
	goto v
F:
	as = 1
	goto h
G:
	bx = bw<<2 + cI - 4
	cJ = bw
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eL != 0 {
		goto a7
	}
	cK = cJ - 1
	if cK != 0 {
		bx = bx - 4
		cJ = cK
		goto a6
	}
	goto F
a1:
	if cE == 32768 {
		as = bv
		goto h
	}
	cH = int32(uint32(bt)>>15) & 511
	if cH == 0 {
		as = bv
		goto h
	}
	cI = cF
	bw = cH
	goto G
a8:
	cG = 1
	if bu != cG {
		cI = cD
		bw = bu
		goto G
	}
	as = cG
	goto h
a0:
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eJ == 0 {
		goto a8
	}
	a7 = 0
	goto v
a7:
	a7 = 0
	goto v
a3:
	if c != 1 {
		G = e
		ah = c
		aU = d
		aV = y
		a4 = n
		a5 = k
		goto s
	}
	m.StepsLeft = b
	return 6
i:
	a8 = at
	goto w
H:
	at = 1
	goto i
I:
	bC = bB<<2 + cQ - 4
	cR = bB
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eO != 0 {
		goto ba
	}
	cS = cR - 1
	if cS != 0 {
		bC = bC - 4
		cR = cS
		goto a9
	}
	goto H
a5:
	if cM == 32768 {
		at = bA
		goto i
	}
	cP = int32(uint32(by)>>15) & 511
	if cP == 0 {
		at = bA
		goto i
	}
	cQ = cN
	bB = cP
	goto I
bb:
	cO = 1
	if bz != cO {
		cQ = cL
		bB = bz
		goto I
	}
	at = cO
	goto i
a4:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bz == 0 {
		goto H
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eM == 0 {
		goto bb
	}
	a8 = 0
	goto w
ba:
	a8 = 0
	goto w
X:
	cV = 0
	eT = m.G1
	if eT == 2 {
		goto bc
	}
	f = d
	cW = cV
	H = float64(0)
bd:
	e0 = m.G1
	if e0 == 2 {
		goto be
	}
	V = cV
bf:
	e7 = m.G1
	if e7 != 0 {
		goto bg
	}
	bE = base.B2i32(f == 0)
bh:
	e8 = m.G1
	if e8 == 0 {
		goto bi
	}
	bF = bE
bj:
	fa = m.G1
	cZ = 0
	if base.B2i32(fa == cZ)|base.B2i32(V == cZ) != 0 {
		goto bk
	}
bl:
	fc = m.G1
	if fc == 0 {
		goto bm
	}
	c0 = bF
bn:
	fd = m.G1
	if fd == 0 {
		goto bo
	}
	W = c0
bp:
	ff = m.G1
	if ff == 0 {
		goto bq
	}
br:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(V == 1) != 0 {
		goto bs
	}
	ce = H
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
	cf = ce
bv:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(V == 2) != 0 {
		goto bw
	}
	cg = cf
bx:
	fl = m.G1
	if fl == 0 {
		goto by
	}
	ch = cg
bz:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(V == 3) != 0 {
		goto bA
	}
bB:
	fo = m.G1
	if fo == 0 {
		goto bC
	}
	ee = ch
bD:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(V == 4) != 0 {
		goto bE
	}
	c3 = f
bF:
	fs = m.G1
	if fs == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fC = m.G1
	if fC == 1 {
		p = e
		q = c
		r = d
		s = au
		u = n
		v = k
		t = 0
		goto a
	}
	bj = aj
	goto Y
bc:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 16
	eX = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bD)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	jK = *(*float64)(unsafe.Add(a, uint32(bD)+8))
	f = eY
	cW = eZ
	H = jK
	goto bd
j:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aw
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = f
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = av
	*(*float64)(unsafe.Add(a, uint32(bG)+8)) = aW
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	aj = float64(0)
	goto c
be:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	V = e6
	goto bf
bg:
	bE = cW
	goto bh
bi:
	if bE == 0 {
		goto bH
	}
bI:
	cX = 0
	cY = base.B2i32(f&1 == cX)
	if cY == cX {
		goto bJ
	}
	bF = cY
	goto bj
bH:
	e9 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		c0 = e9
		goto bn
	}
	goto bI
bJ:
	aj = base.F64_convert_i32_s(f >> 1)
	goto c
bk:
	m.StepsLeft = b - 1
	Fn4005(m, f, 16798824)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		av = bF
		aW = H
		aw = 0
		goto j
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	W = fe&31 - 4
	goto bp
bq:
	switch W {
	case 0:
		goto bK
	case 1:
		ch = H
		goto bz
	default:
		ee = H
		goto bD
	case 6:
	case 11:
		cf = H
		goto bv
	}
	goto br
bK:
	jL = *(*float64)(unsafe.Add(a, uint32(f+12)))
	aj = jL
	goto c
bs:
	m.StepsLeft = b - 1
	jM = Fn3269(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fh = m.G1
	if fh == c1 {
		av = W
		aW = H
		aw = c1
		goto j
	}
	ce = jM
	goto bt
bu:
	aj = ce
	goto c
bw:
	m.StepsLeft = b - 1
	jN = Fn6084(m, f)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		av = W
		aW = cf
		aw = 2
		goto j
	}
	cg = jN
	goto bx
by:
	aj = cg
	goto c
bA:
	m.StepsLeft = b - 1
	Fn4005(m, f, 16798824)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		av = W
		aW = ch
		aw = 3
		goto j
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	c2 = 4
	m.StepsLeft = b - 1
	fq = Fn6063(m, f, c2, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		av = W
		aW = ee
		aw = c2
		goto j
	}
	c3 = fq
	goto bF
bG:
	jO = *(*float64)(unsafe.Add(a, uint32(c3+12)))
	aj = jO
	goto c
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ax = fE
	goto aa
ab:
	c4 = 0
	fG = m.G1
	if fG == 2 {
		goto bL
	}
	g = ax
	c5 = c4
	I = float64(0)
bM:
	fN = m.G1
	if fN == 2 {
		goto bN
	}
	X = c4
bO:
	fU = m.G1
	if fU != 0 {
		goto bP
	}
	bI = base.B2i32(g == 0)
bQ:
	fV = m.G1
	if fV == 0 {
		goto bR
	}
	bJ = bI
bS:
	fX = m.G1
	c8 = 0
	if base.B2i32(fX == c8)|base.B2i32(X == c8) != 0 {
		goto bT
	}
bU:
	fZ = m.G1
	if fZ == 0 {
		goto bV
	}
	c9 = bJ
bW:
	f0 = m.G1
	if f0 == 0 {
		goto bX
	}
	Y = c9
bY:
	f2 = m.G1
	if f2 == 0 {
		goto bZ
	}
b0:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(X == 1) != 0 {
		goto b1
	}
	ci = I
b2:
	f5 = m.G1
	if f5 == 0 {
		goto b3
	}
	cj = ci
b4:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(X == 2) != 0 {
		goto b5
	}
	ck = cj
b6:
	f8 = m.G1
	if f8 == 0 {
		goto b7
	}
	cl = ck
b8:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(X == 3) != 0 {
		goto b9
	}
ca:
	gb = m.G1
	if gb == 0 {
		goto cb
	}
	ef = cl
cc:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(X == 4) != 0 {
		goto cd
	}
	dc = g
ce:
	gf = m.G1
	if gf == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dd = 1
	gq = m.G1
	if gq == dd {
		p = ax
		q = c
		r = d
		s = au
		u = bj
		v = k
		t = dd
		goto a
	}
	bk = ak
	goto ac
bL:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 16
	fK = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bH)))
	fM = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	jP = *(*float64)(unsafe.Add(a, uint32(bH)+8))
	g = fL
	c5 = fM
	I = jP
	goto bM
k:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = az
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = g
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ay
	*(*float64)(unsafe.Add(a, uint32(bK)+8)) = aX
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	ak = float64(0)
	goto d
bN:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	X = fT
	goto bO
bP:
	bI = c5
	goto bQ
bR:
	if bI == 0 {
		goto cg
	}
ch:
	c6 = 0
	c7 = base.B2i32(g&1 == c6)
	if c7 == c6 {
		goto ci
	}
	bJ = c7
	goto bS
cg:
	fW = base.B2i32(g&3 == 0)
	if g&3 == 0 {
		c9 = fW
		goto bW
	}
	goto ch
ci:
	ak = base.F64_convert_i32_s(g >> 1)
	goto d
bT:
	m.StepsLeft = b - 1
	Fn4005(m, g, 16798824)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		ay = bJ
		aX = I
		az = 0
		goto k
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = f1&31 - 4
	goto bY
bZ:
	switch Y {
	case 0:
		goto cj
	case 1:
		cl = I
		goto b8
	default:
		ef = I
		goto cc
	case 6:
	case 11:
		cj = I
		goto b4
	}
	goto b0
cj:
	jQ = *(*float64)(unsafe.Add(a, uint32(g+12)))
	ak = jQ
	goto d
b1:
	m.StepsLeft = b - 1
	jR = Fn3269(m, g)
	a = m.M
	b = m.StepsLeft
	da = 1
	f4 = m.G1
	if f4 == da {
		ay = Y
		aX = I
		az = da
		goto k
	}
	ci = jR
	goto b2
b3:
	ak = ci
	goto d
b5:
	m.StepsLeft = b - 1
	jS = Fn6084(m, g)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		ay = Y
		aX = cj
		az = 2
		goto k
	}
	ck = jS
	goto b6
b7:
	ak = ck
	goto d
b9:
	m.StepsLeft = b - 1
	Fn4005(m, g, 16798824)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		ay = Y
		aX = cl
		az = 3
		goto k
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	db = 4
	m.StepsLeft = b - 1
	gd = Fn6063(m, g, db, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		ay = Y
		aX = ef
		az = db
		goto k
	}
	dc = gd
	goto ce
cf:
	jT = *(*float64)(unsafe.Add(a, uint32(dc+12)))
	ak = jT
	goto d
ae:
	m.StepsLeft = b - 1
	jU = Fn5911(m, d, aA)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		p = a9
		q = c
		r = d
		s = aA
		u = bl
		v = bm
		t = 2
		goto a
	}
	eg = jU
	goto af
ag:
	de = 0
	gv = m.G1
	if gv == 2 {
		goto ck
	}
	h = c
	df = de
	J = float64(0)
cl:
	gC = m.G1
	if gC == 2 {
		goto cm
	}
	Z = de
cn:
	gJ = m.G1
	if gJ != 0 {
		goto co
	}
	bO = base.B2i32(h == 0)
cp:
	gK = m.G1
	if gK == 0 {
		goto cq
	}
	bP = bO
cr:
	gM = m.G1
	di = 0
	if base.B2i32(gM == di)|base.B2i32(Z == di) != 0 {
		goto cs
	}
ct:
	gO = m.G1
	if gO == 0 {
		goto cu
	}
	dj = bP
cv:
	gP = m.G1
	if gP == 0 {
		goto cw
	}
	aa = dj
cx:
	gR = m.G1
	if gR == 0 {
		goto cy
	}
cz:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(Z == 1) != 0 {
		goto cA
	}
	cn = J
cB:
	gU = m.G1
	if gU == 0 {
		goto cC
	}
	co = cn
cD:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(Z == 2) != 0 {
		goto cE
	}
	cp = co
cF:
	gX = m.G1
	if gX == 0 {
		goto cG
	}
	cq = cp
cH:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(Z == 3) != 0 {
		goto cI
	}
cJ:
	g0 = m.G1
	if g0 == 0 {
		goto cK
	}
	eh = cq
cL:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(Z == 4) != 0 {
		goto cM
	}
	dm = h
cN:
	g4 = m.G1
	if g4 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	he = m.G1
	if he == 1 {
		p = bL
		q = c
		r = d
		s = bM
		u = B
		v = cm
		t = 3
		goto a
	}
	K = al
	goto ah
ck:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bN)))
	gB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	jV = *(*float64)(unsafe.Add(a, uint32(bN)+8))
	h = gA
	df = gB
	J = jV
	goto cl
l:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aC
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aB
	*(*float64)(unsafe.Add(a, uint32(bQ)+8)) = aY
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	al = float64(0)
	goto e
cm:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	Z = gI
	goto cn
co:
	bO = df
	goto cp
cq:
	if bO == 0 {
		goto cP
	}
cQ:
	dg = 0
	dh = base.B2i32(h&1 == dg)
	if dh == dg {
		goto cR
	}
	bP = dh
	goto cr
cP:
	gL = base.B2i32(h&3 == 0)
	if h&3 == 0 {
		dj = gL
		goto cv
	}
	goto cQ
cR:
	al = base.F64_convert_i32_s(h >> 1)
	goto e
cs:
	m.StepsLeft = b - 1
	Fn4005(m, h, 16798824)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		aB = bP
		aY = J
		aC = 0
		goto l
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = gQ&31 - 4
	goto cx
cy:
	switch aa {
	case 0:
		goto cS
	case 1:
		cq = J
		goto cH
	default:
		eh = J
		goto cL
	case 6:
	case 11:
		co = J
		goto cD
	}
	goto cz
cS:
	jW = *(*float64)(unsafe.Add(a, uint32(h+12)))
	al = jW
	goto e
cA:
	m.StepsLeft = b - 1
	jX = Fn3269(m, h)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gT = m.G1
	if gT == dk {
		aB = aa
		aY = J
		aC = dk
		goto l
	}
	cn = jX
	goto cB
cC:
	al = cn
	goto e
cE:
	m.StepsLeft = b - 1
	jY = Fn6084(m, h)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aB = aa
		aY = co
		aC = 2
		goto l
	}
	cp = jY
	goto cF
cG:
	al = cp
	goto e
cI:
	m.StepsLeft = b - 1
	Fn4005(m, h, 16798824)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		aB = aa
		aY = cq
		aC = 3
		goto l
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	dl = 4
	m.StepsLeft = b - 1
	g2 = Fn6063(m, h, dl, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aB = aa
		aY = eh
		aC = dl
		goto l
	}
	dm = g2
	goto cN
cO:
	jZ = *(*float64)(unsafe.Add(a, uint32(dm+12)))
	al = jZ
	goto e
ai:
	if base.F64_ne(B, B)|base.F64_ne(K, K) != 0 {
		goto cT
	}
	if base.F64_eq(B, K) != 0 {
		goto cU
	}
	if base.F64_gt(B, K) != 0 {
		goto cV
	}
	if base.F64_lt(B, K) != 0 {
		goto cW
	}
	dn = 2
cX:
	ba = dn
y:
	if ba == 1 {
		goto cY
	}
	do = 0
cZ:
	m.StepsLeft = b
	return do
cT:
	ba = 2
	goto y
cU:
	ba = 1
	goto y
cV:
	ba = 3
	goto y
cW:
	dn = -1
	goto cX
cY:
	do = 6
	goto cZ
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = hh&31 - 4
	goto al
am:
	switch aD {
	case 0:
	default:
		ag = x
		aP = aD
		aQ = bb
		a2 = L
		a3 = C
		goto u
	case 11:
		D = x
		dP = aD
		dQ = bb
		ao = L
		ap = C
		goto aA
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	o = dq
	bR = dq & 1
	goto an
ao:
	if bR == 0 {
		goto c0
	}
c1:
	z = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if z&1 != 0 {
		bc = x
		aK = z
		bp = L
		bq = C
		goto D
	}
	if z == 0 {
		ab = z
		goto m
	}
	if z&2 != 0 {
		ab = z
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)))
	if hm&31 == 10 {
		bc = x
		aK = z
		bp = L
		bq = C
		goto D
	}
	ab = z
m:
	aE = ab
	goto ap
c0:
	hk = base.B2i32(o == 0)
	if o == 0 {
		ab = hk
		goto m
	}
	dr = o & 2
	if dr != 0 {
		ab = dr
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	hl = base.B2i32(ds&31 != 10)
	if ds&31 != 10 {
		ab = hl
		goto m
	}
	goto c1
aq:
	dt = 0
	ho = m.G1
	if ho == 2 {
		goto c2
	}
	i = o
	du = dt
	N = float64(0)
c3:
	hv = m.G1
	if hv == 2 {
		goto c4
	}
	ac = dt
c5:
	hC = m.G1
	if hC != 0 {
		goto c6
	}
	bT = base.B2i32(i == 0)
c7:
	hD = m.G1
	if hD == 0 {
		goto c8
	}
	bU = bT
c9:
	hF = m.G1
	dx = 0
	if base.B2i32(hF == dx)|base.B2i32(ac == dx) != 0 {
		goto da
	}
db:
	hH = m.G1
	if hH == 0 {
		goto dc
	}
	dy = bU
dd:
	hI = m.G1
	if hI == 0 {
		goto de
	}
	ad = dy
df:
	hK = m.G1
	if hK == 0 {
		goto dg
	}
dh:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ac == 1) != 0 {
		goto di
	}
	cr = N
dj:
	hN = m.G1
	if hN == 0 {
		goto dk
	}
	cs = cr
dl:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(ac == 2) != 0 {
		goto dm
	}
	ct = cs
dn:
	hQ = m.G1
	if hQ == 0 {
		goto do
	}
	cu = ct
dp:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(ac == 3) != 0 {
		goto dq
	}
dr:
	hT = m.G1
	if hT == 0 {
		goto ds
	}
	ei = cu
dt:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ac == 4) != 0 {
		goto du
	}
	dB = i
dv:
	hX = m.G1
	if hX == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h7 = m.G1
	if h7 == 1 {
		p = x
		q = c
		r = o
		s = aE
		u = L
		v = C
		t = 4
		goto a
	}
	bn = am
	goto ar
c2:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bS)))
	hu = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j0 = *(*float64)(unsafe.Add(a, uint32(bS)+8))
	i = ht
	du = hu
	N = j0
	goto c3
n:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aG
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = i
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aF
	*(*float64)(unsafe.Add(a, uint32(bV)+8)) = aZ
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	am = float64(0)
	goto f
c4:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ac = hB
	goto c5
c6:
	bT = du
	goto c7
c8:
	if bT == 0 {
		goto dx
	}
dy:
	dv = 0
	dw = base.B2i32(i&1 == dv)
	if dw == dv {
		goto dz
	}
	bU = dw
	goto c9
dx:
	hE = base.B2i32(i&3 == 0)
	if i&3 == 0 {
		dy = hE
		goto dd
	}
	goto dy
dz:
	am = base.F64_convert_i32_s(i >> 1)
	goto f
da:
	m.StepsLeft = b - 1
	Fn4005(m, i, 16798824)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aF = bU
		aZ = N
		aG = 0
		goto n
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	hJ = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = hJ&31 - 4
	goto df
dg:
	switch ad {
	case 0:
		goto dA
	case 1:
		cu = N
		goto dp
	default:
		ei = N
		goto dt
	case 6:
	case 11:
		cs = N
		goto dl
	}
	goto dh
dA:
	j1 = *(*float64)(unsafe.Add(a, uint32(i+12)))
	am = j1
	goto f
di:
	m.StepsLeft = b - 1
	j2 = Fn3269(m, i)
	a = m.M
	b = m.StepsLeft
	dz = 1
	hM = m.G1
	if hM == dz {
		aF = ad
		aZ = N
		aG = dz
		goto n
	}
	cr = j2
	goto dj
dk:
	am = cr
	goto f
dm:
	m.StepsLeft = b - 1
	j3 = Fn6084(m, i)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aF = ad
		aZ = cs
		aG = 2
		goto n
	}
	ct = j3
	goto dn
do:
	am = ct
	goto f
dq:
	m.StepsLeft = b - 1
	Fn4005(m, i, 16798824)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		aF = ad
		aZ = cu
		aG = 3
		goto n
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	dA = 4
	m.StepsLeft = b - 1
	hV = Fn6063(m, i, dA, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		aF = ad
		aZ = ei
		aG = dA
		goto n
	}
	dB = hV
	goto dv
dw:
	j4 = *(*float64)(unsafe.Add(a, uint32(dB+12)))
	am = j4
	goto f
as:
	h9 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aH = h9
	goto at
au:
	dC = 0
	ib = m.G1
	if ib == 2 {
		goto dB
	}
	j = aH
	dD = dC
	O = float64(0)
dC:
	ij = m.G1
	if ij == 2 {
		goto dD
	}
	ae = dC
dE:
	iq = m.G1
	if iq != 0 {
		goto dF
	}
	bX = base.B2i32(j == 0)
dG:
	ir = m.G1
	if ir == 0 {
		goto dH
	}
	bY = bX
dI:
	it = m.G1
	dG = 0
	if base.B2i32(it == dG)|base.B2i32(ae == dG) != 0 {
		goto dJ
	}
dK:
	iv = m.G1
	if iv == 0 {
		goto dL
	}
	dH = bY
dM:
	iw = m.G1
	if iw == 0 {
		goto dN
	}
	af = dH
dO:
	iy = m.G1
	if iy == 0 {
		goto dP
	}
dQ:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(ae == 1) != 0 {
		goto dR
	}
	cv = O
dS:
	iB = m.G1
	if iB == 0 {
		goto dT
	}
	cw = cv
dU:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(ae == 2) != 0 {
		goto dV
	}
	cx = cw
dW:
	iE = m.G1
	if iE == 0 {
		goto dX
	}
	cy = cx
dY:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ae == 3) != 0 {
		goto dZ
	}
d0:
	iH = m.G1
	if iH == 0 {
		goto d1
	}
	ej = cy
d2:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(ae == 4) != 0 {
		goto d3
	}
	dK = j
d4:
	iL = m.G1
	if iL == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iV = m.G1
	if iV == 1 {
		p = aH
		q = c
		r = o
		s = aE
		u = bn
		v = C
		t = 5
		goto a
	}
	bo = an
	goto av
dB:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 16
	ig = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bW)))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	j5 = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	j = ih
	dD = ii
	O = j5
	goto dC
o:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = aJ
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aI
	*(*float64)(unsafe.Add(a, uint32(bZ)+8)) = a0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	an = float64(0)
	goto g
dD:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	ae = ip
	goto dE
dF:
	bX = dD
	goto dG
dH:
	if bX == 0 {
		goto d6
	}
d7:
	dE = 0
	dF = base.B2i32(j&1 == dE)
	if dF == dE {
		goto d8
	}
	bY = dF
	goto dI
d6:
	is = base.B2i32(j&3 == 0)
	if j&3 == 0 {
		dH = is
		goto dM
	}
	goto d7
d8:
	an = base.F64_convert_i32_s(j >> 1)
	goto g
dJ:
	m.StepsLeft = b - 1
	Fn4005(m, j, 16798824)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		aI = bY
		a0 = O
		aJ = 0
		goto o
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	ix = *(*int32)(unsafe.Add(a, uint32(j)))
	af = ix&31 - 4
	goto dO
dP:
	switch af {
	case 0:
		goto d9
	case 1:
		cy = O
		goto dY
	default:
		ej = O
		goto d2
	case 6:
	case 11:
		cw = O
		goto dU
	}
	goto dQ
d9:
	j6 = *(*float64)(unsafe.Add(a, uint32(j+12)))
	an = j6
	goto g
dR:
	m.StepsLeft = b - 1
	j7 = Fn3269(m, j)
	a = m.M
	b = m.StepsLeft
	dI = 1
	iA = m.G1
	if iA == dI {
		aI = af
		a0 = O
		aJ = dI
		goto o
	}
	cv = j7
	goto dS
dT:
	an = cv
	goto g
dV:
	m.StepsLeft = b - 1
	j8 = Fn6084(m, j)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		aI = af
		a0 = cw
		aJ = 2
		goto o
	}
	cx = j8
	goto dW
dX:
	an = cx
	goto g
dZ:
	m.StepsLeft = b - 1
	Fn4005(m, j, 16798824)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aI = af
		a0 = cy
		aJ = 3
		goto o
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	dJ = 4
	m.StepsLeft = b - 1
	iJ = Fn6063(m, j, dJ, 16798824, 3505)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		aI = af
		a0 = ej
		aJ = dJ
		goto o
	}
	dK = iJ
	goto d4
d5:
	j9 = *(*float64)(unsafe.Add(a, uint32(dK+12)))
	an = j9
	goto g
ax:
	m.StepsLeft = b - 1
	ka = Fn5911(m, o, aK)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		p = bc
		q = c
		r = o
		s = aK
		u = bp
		v = bq
		t = 6
		goto a
	}
	ek = ka
	goto ay
az:
	a1 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(P, P)|base.F64_ne(a1, a1) != 0 {
		goto ea
	}
	if base.F64_eq(P, a1) != 0 {
		goto eb
	}
	if base.F64_gt(P, a1) != 0 {
		goto ec
	}
	if base.F64_lt(P, a1) != 0 {
		goto ed
	}
	dN = 2
ee:
	bd = dN
z:
	if bd == 1 {
		goto ef
	}
	dO = 0
eg:
	m.StepsLeft = b
	return dO
ea:
	bd = 2
	goto z
eb:
	bd = 1
	goto z
ec:
	bd = 3
	goto z
ed:
	dN = -1
	goto ee
ef:
	dO = 6
	goto eg
aB:
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	dR = 0
	b0 = base.B2i32(E&1 == dR)
	if b0 == dR {
		goto eh
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b1&16384 == 0 {
		goto ei
	}
	b3 = 1
	dT = b1 & 16744448
	if dT == 0 {
		aL = b3
		goto p
	}
	dU = E + 12
	i3 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if i3 == 0 {
		goto ej
	}
	aM = 0
A:
	i5 = base.B2i32(aM == 0)
	if aM == 0 {
		A = D
		aR = i5
		aS = b0
		Q = ao
		R = ap
		goto r
	}
ek:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d0 = 0
	b6 = base.B2i32(F&1 == d0)
	if b6 == d0 {
		goto el
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b7&16384 == 0 {
		goto em
	}
	b9 = 1
	d2 = b7 & 16744448
	if d2 == 0 {
		aN = b9
		goto q
	}
	d3 = F + 12
	i8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if i8 == 0 {
		goto en
	}
	aO = 0
B:
	ja = base.B2i32(aO == 0)
	if aO == 0 {
		A = D
		aR = ja
		aS = b6
		Q = ao
		R = ap
		goto r
	}
	m.StepsLeft = b
	return 6
eh:
	i1 = base.B2i32(E == 1)
	if E == 1 {
		goto ek
	}
	A = D
	aR = i1
	aS = b0
	Q = ao
	R = ap
	goto r
p:
	aM = aL
	goto A
J:
	aL = 1
	goto p
K:
	b5 = b4<<2 + dX - 4
	dY = b4
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if i4 != 0 {
		goto ep
	}
	dZ = dY - 1
	if dZ != 0 {
		b5 = b5 - 4
		dY = dZ
		goto eo
	}
	goto J
ej:
	if dT == 32768 {
		aL = b3
		goto p
	}
	dW = int32(uint32(b1)>>15) & 511
	if dW == 0 {
		aL = b3
		goto p
	}
	dX = dU
	b4 = dW
	goto K
eq:
	dV = 1
	if b2 != dV {
		dX = dS
		b4 = b2
		goto K
	}
	aL = dV
	goto p
ei:
	b2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if b2 == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E+16)))
	i2 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if i2 == 0 {
		goto eq
	}
	aM = 0
	goto A
ep:
	aM = 0
	goto A
el:
	i6 = base.B2i32(F != 1)
	if F != 1 {
		A = D
		aR = i6
		aS = b6
		Q = ao
		R = ap
		goto r
	}
	m.StepsLeft = b
	return 6
q:
	aO = aN
	goto B
L:
	aN = 1
	goto q
M:
	cb = ca<<2 + d6 - 4
	d7 = ca
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if i9 != 0 {
		goto es
	}
	d8 = d7 - 1
	if d8 != 0 {
		cb = cb - 4
		d7 = d8
		goto er
	}
	goto L
en:
	if d2 == 32768 {
		aN = b9
		goto q
	}
	d5 = int32(uint32(b7)>>15) & 511
	if d5 == 0 {
		aN = b9
		goto q
	}
	d6 = d3
	ca = d5
	goto M
et:
	d4 = 1
	if b8 != d4 {
		d6 = d1
		ca = b8
		goto M
	}
	aN = d4
	goto q
em:
	b8 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if b8 == 0 {
		goto L
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	i7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if i7 == 0 {
		goto et
	}
	aO = 0
	goto B
es:
	aO = 0
	goto B
aC:
	m.StepsLeft = b - 1
	jc = Fn3092(m, c, ag)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		p = ag
		q = c
		r = aP
		s = aQ
		u = a2
		v = a3
		t = 7
		goto a
	}
	cc = jc
	goto aD
aE:
	m.StepsLeft = b
	return cc
aF:
	d9 = 12
	jg = *(*int32)(unsafe.Add(a, uint32(c+d9)))
	jh = *(*int32)(unsafe.Add(a, uint32(A+d9)))
	be = jh
	aT = jg
	goto aG
aH:
	m.StepsLeft = b - 1
	jj = Fn5922(m, be, aT)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		p = A
		q = c
		r = be
		s = aT
		u = Q
		v = R
		t = 8
		goto a
	}
	bf = jj
	goto aI
aJ:
	if bf != 0 {
		ea = 16
		jm = *(*int32)(unsafe.Add(a, uint32(c+ea)))
		jn = *(*int32)(unsafe.Add(a, uint32(A+ea)))
		bg = jn
		bh = jm
		goto aK
	}
	m.StepsLeft = b
	return 0
aL:
	m.StepsLeft = b - 1
	jp = Fn5922(m, bg, bh)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		p = bg
		q = bh
		r = bf
		s = aT
		u = Q
		v = R
		t = 9
		goto a
	}
	cd = jp
	goto aM
aN:
	if cd != 0 {
		goto eu
	}
	eb = 0
ev:
	m.StepsLeft = b
	return eb
eu:
	eb = 6
	goto ev
aO:
	jt = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if jt == 3 {
		ju = *(*int32)(unsafe.Add(a, uint32(G+12)))
		bi = ju
		goto aP
	}
	m.StepsLeft = b
	return 0
aQ:
	m.StepsLeft = b - 1
	jw = Fn5922(m, bi, ah)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		p = bi
		q = ah
		r = aU
		s = aV
		u = a4
		v = a5
		t = 10
		goto a
	}
	ec = jw
	goto aR
aS:
	m.StepsLeft = b
	return ec
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dm, dn, do, dp, dq, t, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var x, y, J, bX, bc, bd, bY, ab, ac, dA, dB, dC, dD, dE, dF, dG int32
	var g, dH, dI, bZ, aI, D, dJ, b0, dK, dL, b1, be, b2, dM, dN, ad int32
	var aJ, ae, dO, dP, b3, bf, dQ, dR, dS, dT, dU, b4, dV, dW, K, b5 int32
	var dX, dY, dZ, d0, d1, d2, d3, bg, d4, b6, aK, b7, d5, aL, d6, b8 int32
	var d7, d8, bh, d9, af, b9, ea, eb, bi, ec, ed, ca, ee, cb, ef, cc int32
	var cd, ce, eg, eh, ei, ej, ek, el, cf, em, en, eo, bj, ep, aM, eq int32
	var cg, E, d, er, bk, bl, es, bm, ag, et, ch, ci, L, aN, e, c int32
	var h, i, eu, ev, ah, ew, cj, ex, ey, ck, ez, bn, eA, bo, eB, cl int32
	var eC, eD, cm, cn, aO, eE, eF, co, aP, eG, aQ, ai, eH, cp, eI, aj int32
	var eJ, eK, eL, eM, eN, ak, eO, eP, eQ, eR, eS, al, N, cq, cr, bp int32
	var eT, eU, eV, eW, eX, eY, eZ, aR, e0, e1, cs, e2, e3, bq, z, e4 int32
	var aS, e5, ct, e6, e7, aT, e8, e9, aU, fa, fb, cu, fc, br, fd, fe int32
	var ff, bs, bt, bu, fg, cv, fh, fi, fj, bv, bw, bx, by, bz, fk, fl int32
	var fm, fn, fo, fp, am, fq, fr, fs, ft, fu, fv, cw, O, fw, bA, P int32
	var an, ao, ap, aq, ar, as, fx, cx, fy, fz, Q, F, cy, at, R, au int32
	var av, fA, aw, fB, fC, fD, aV, aW, f, G, aX, A, u, fE, cz, S int32
	var aY, T, fF, cA, bB, bC, fG, cB, fH, fI, fJ, fK, fL, fM, fN, B int32
	var fO, fP, fQ, fR, fS, fT, fU, cC, fV, cD, fW, fX, fY, cE, fZ, f0 int32
	var cF, cG, f1, f2, f3, f4, f5, f6, cH, f7, f8, f9, ga, gb, cI, gc int32
	var j, gd, aZ, ge, cJ, gf, gg, bD, a0, cK, cL, cM, cN, cO, ax, ay int32
	var cP, a1, cQ, gh, gi, a2, U, gj, gk, a3, gl, gm, gn, cR, gp, cS int32
	var a4, V, gq, cT, cU, cV, bE, bF, bG, bH, gr, bI, bJ, a5, bK, bL int32
	var gs, bM, gt, gu, gv, gw, gx, a6, gy, gz, gA, gB, H, az, cW, cX int32
	var gC, gD, gE, gF, gG, gH, gI, bN, gJ, gK, cY, a7, v, gL, gM, cZ int32
	var gN, gO, c0, a8, gP, gQ, gR, bO, bP, gS, c1, gT, gU, c2, c3, c4 int32
	var c5, gV, gW, gX, gY, gZ, g0, a9, g1, g2, g3, c6, g4, bQ, g5, c7 int32
	var W, aA, X, Y, Z, aa, g6, ba, g7, bR, g8, g9, ha, hb, hc, c8 int32
	var hd, he, bb, c9, hf, hg, hh, hi, hj, hk, hl, da, hm, db, I, dc int32
	var hn, ho, hp, dd, hq, hr, bS, hs, de, ht, hu, hv, hw, hx, hy, hz int32
	var df, hA, hB, hC, dg, hD, dh, bT, bU, di, dj, bV, dk, dl, hE, aB int32
	var aC, aD, aE, aF, aG, aH, hF, hG, bW, hH, hI, hJ, k, l, n, o int32
	var p, q, r, s, hK, hL, hM, hN, hO, hP, w, hQ, hR, hS int32
	_ = fh
	C = 0
	dm = m.G1
	if dm == 2 {
		goto t
	}
	x = l0
	y = l1
	J = l2
	bX = C
	bc = C
	bd = C
	bY = C
	ab = C
	ac = C
u:
	dA = m.G1
	if dA == 2 {
		goto v
	}
	g = C
w:
	dH = m.G1
	if dH == 0 {
		goto x
	}
	aI = bX
	D = bY
y:
	dJ = m.G1
	if dJ == 0 {
		goto z
	}
	ad = aI
	aJ = bc
	ae = bd
A:
	dO = m.G1
	if dO|aJ == 0 {
		goto B
	}
	dP = m.G1
	b3 = 0
	if base.B2i32(dP == b3)|base.B2i32(g == b3) != 0 {
		goto C
	}
	aM = aJ
D:
	eq = m.G1
	if eq == 0 {
		goto E
	}
	E = x
	d = aM
h:
	er = m.G1
	if er == 0 {
		goto F
	}
	L = E
	aN = y
	e = ad
	c = ae
	h = ab
	i = ac
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	ah = aN
I:
	ew = m.G1
	if ah != 0 {
		goto J
	}
	cj = 1
K:
	if cj != 0 {
		goto L
	}
	bo = ah
M:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	cm = L
O:
	cn = cm
	aO = bo
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	aQ = cn
	ai = aO
R:
	eH = m.G1
	if ai != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	O = aQ
V:
	fw = m.G1
	if fw == 0 {
		goto W
	}
	P = O
	an = ai
	ao = e
	ap = d
	aq = c
	ar = h
	as = i
d:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	Q = P
	F = an
	cy = ao
	at = ap
	R = aq
	au = ar
	av = as
aa:
	fA = m.G1
	if fA == 0 {
		goto ab
	}
	aV = Q
	aW = F
	f = cy
	G = at
	aX = R
	A = au
	u = av
e:
	fE = m.G1
	if fE == 0 {
		goto ac
	}
	S = aV
	aY = aW
	T = aX
ad:
	fF = m.G1
	if fF == 0 {
		goto ae
	}
	bC = aY
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	j = G
ah:
	gd = m.G1
	if gd != 0 {
		goto ai
	}
	aZ = base.B2i32(j == 2)
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	cL = S
	cM = aZ
	cN = f
	cO = A
al:
	ax = cL
	ay = cM
	cP = cN
	a1 = cO
	cQ = u
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto an
	}
	a2 = cP
	U = cQ
ao:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	a3 = ax
aq:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
as:
	gn = m.G1
	if gn == 0 {
		goto at
	}
	cR = a3
au:
	gp = m.G1
	if gp != 0 {
		goto av
	}
	cS = 2
aw:
	a4 = cR
	V = cS
i:
	gq = m.G1
	if gq == 0 {
		goto ax
	}
	bF = a4
	bG = ay
	bH = a1
ay:
	gr = m.G1
	if gr == 0 {
		W = bF
		aA = bG
		X = V
		Y = j
		Z = bH
		aa = U
		goto b
	}
	bI = bF
	bJ = bG
	a5 = V
	bK = bH
	bL = U
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 7) != 0 {
		goto aA
	}
	bQ = bI
aB:
	g5 = m.G1
	if g5 != 0 {
		goto aC
	}
	c7 = base.B2i32(bQ != 0)
aD:
	W = c7
	aA = bJ
	X = a5
	Y = j
	Z = bK
	aa = bL
b:
	g6 = m.G1
	if g6 != 0 {
		goto aE
	}
	ba = D + 12
aF:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 8) != 0 {
		goto aG
	}
	dh = ba
aH:
	bT = W
	bU = dh
	di = X
	dj = Y
	bV = T
	dk = Z
	dl = aa
aI:
	hE = m.G1
	if hE == 0 {
		goto aJ
	}
	aB = bT
	aC = bU
	aD = di
	aE = dj
	aF = bV
	aG = dk
	aH = dl
c:
	hF = m.G1
	if hF == 0 {
		goto aK
	}
	bW = aB
aL:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 9) != 0 {
		goto aM
	}
aN:
	hJ = m.G1
	if hJ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 36
	dq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	ds = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = dr
	y = dz
	J = ds
	bX = dt
	bc = du
	bd = dv
	bY = dw
	ab = dx
	ac = dy
	goto u
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = s
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 36
	m.StepsLeft = b
	return 0
v:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	g = dG
	goto w
x:
	dI = m.G0
	bZ = dI - 16
	m.G0 = bZ
	aI = base.B2i32(x <= 0)
	D = bZ
	goto y
z:
	if aI != 0 {
		P = x
		an = y
		ao = aI
		ap = bc
		aq = bd
		ar = ab
		as = ac
		goto d
	}
	b0 = 2
	dK = *(*int32)(unsafe.Add(a, uint32(x<<(uint(b0)%32)+y-4)))
	dL = m.G0
	b1 = 16
	be = dL - b1
	m.G0 = be
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = b2
	dM = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	m.StepsLeft = b - 1
	dN = Fn8556(m, dM)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + b1
	ad = b0
	aJ = dN
	ae = dK
	goto A
B:
	E = x
	d = 2
	goto h
C:
	bf = 0
	dQ = m.G1
	if dQ == 2 {
		goto aP
	}
	K = ae
	b5 = bf
aQ:
	dX = m.G1
	if dX == 2 {
		goto aR
	}
	bg = bf
aS:
	d4 = m.G1
	if d4 == 0 {
		goto aT
	}
	aK = b5
	b7 = bf
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	aL = aK
aW:
	d6 = m.G1
	b8 = 0
	if base.B2i32(d6 == b8)|base.B2i32(bg == b8) != 0 {
		goto aX
	}
	bh = K
aY:
	d9 = m.G1
	if d9 == 0 {
		goto aZ
	}
	af = bh
	b9 = aL
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
	bi = b9
a2:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(bg == 1) != 0 {
		goto a3
	}
	cb = af
a4:
	ef = m.G1
	if ef == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ep = m.G1
	if ep == 1 {
		k = x
		l = y
		n = ad
		o = aJ
		p = ae
		q = ab
		r = ac
		s = 0
		goto a
	}
	aM = bj
	goto D
aP:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	dW = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	K = dV
	b5 = dW
	goto aQ
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ce
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bj = 0
	goto f
aR:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bg = d3
	goto aS
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = b6
	b7 = b6 & 32768
	goto aU
aV:
	if b7 != 0 {
		af = K
		b9 = aK
		goto a0
	}
	aL = int32(uint32(aK)>>16) & 15
	goto aW
aX:
	m.StepsLeft = b - 1
	d7 = Fn4714(m, K, aL)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		cc = K
		cd = aL
		ce = 0
		goto j
	}
	bh = d7
	goto aY
aZ:
	bj = bh
	goto f
a1:
	eb = *(*int32)(unsafe.Add(a, uint32(af+28)))
	bi = eb
	goto a2
a3:
	m.StepsLeft = b - 1
	ed = Fn4714(m, af, bi)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ee = m.G1
	if ee == ca {
		cc = af
		cd = bi
		ce = ca
		goto j
	}
	cb = ed
	goto a4
a5:
	bj = cb
	goto f
E:
	cg = x - 1
	if cg != 0 {
		E = cg
		d = aM
		goto h
	}
	P = 0
	an = y
	ao = ad
	ap = aM
	aq = ae
	ar = ab
	as = ac
	goto d
F:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bk
	bl = base.B2i32(uint32(E) < 2)
	if bl == 0 {
		goto a6
	}
	bm = ad
	ag = 1
a7:
	et = base.B2i32(E != ag)
	if E != ag {
		P = E
		an = et
		ao = bm
		ap = d
		aq = bk
		ar = ag
		as = bl
		goto d
	}
	ch = J + 4
	ci = 2
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	L = ch
	aN = base.B2i32(d == ci)
	e = bm
	c = bk
	h = ag
	i = bl
	goto G
a6:
	es = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bm = es
	ag = 2
	goto a7
H:
	if aN != 0 {
		cn = L
		aO = aN
		goto P
	}
	ev = *(*int32)(unsafe.Add(a, _consts[64]))
	ah = ev
	goto I
J:
	cj = ew
	goto K
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 1) != 0 {
		goto a8
	}
	bn = ah
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
bb:
	bo = bn
	goto M
a8:
	m.StepsLeft = b - 1
	ey = Fn7908(m, 16785975, 7)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ez = m.G1
	if ez == ck {
		k = L
		l = ah
		n = e
		o = d
		p = c
		q = h
		r = i
		s = ck
		goto a
	}
	bn = ey
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[64])) = bn
	goto bb
N:
	cl = 1
	m.StepsLeft = b - 1
	eC = Fn3446(m, d, 18732132, cl, L)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == cl {
		k = L
		l = bo
		n = e
		o = d
		p = c
		q = h
		r = i
		s = 2
		goto a
	}
	cm = eC
	goto O
Q:
	eF = base.B2i32(c == 0)
	if c == 0 {
		aV = eF
		aW = aO
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	co = c & 3
	if co != 0 {
		aV = co
		aW = aO
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = base.B2i32(aP&31 != 6)
	if aP&31 != 6 {
		aV = aP
		aW = eG
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	aQ = aP
	ai = base.B2i32(e == 2)
	goto R
S:
	cp = eH
	goto T
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 3) != 0 {
		goto bc
	}
bd:
	fu = m.G1
	if fu != 0 {
		goto be
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = fv
bf:
	O = cw
	goto V
bc:
	aj = 0
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	al = 16898701
	N = aj
	cq = aj
	cr = aj
	bp = aj
bh:
	eT = m.G1
	if eT == 2 {
		goto bi
	}
	aR = aj
bj:
	e0 = m.G1
	if e0 == 0 {
		goto bk
	}
	bq = cq
	z = cr
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	aS = bq
bn:
	e5 = m.G1
	ct = 0
	if base.B2i32(e5 == ct)|base.B2i32(aR == ct) != 0 {
		goto bo
	}
	aT = aS
bp:
	e8 = m.G1
	if e8 == 0 {
		goto bq
	}
	aU = bp
br:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aR == 1) != 0 {
		goto bs
	}
	br = N
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	bs = al
	bt = br
	bu = aT
bv:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aR == 2) != 0 {
		goto bw
	}
k:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
l:
	ft = m.G1
	if ft == 1 {
		k = aQ
		l = ai
		n = e
		o = d
		p = c
		q = h
		r = i
		s = 3
		goto a
	}
	goto bd
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	eP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = eO
	N = eS
	cq = eP
	cr = eQ
	bp = eR
	goto bh
g:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bz
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bv
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = by
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	goto l
bi:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aR = eZ
	goto bj
bk:
	e1 = m.G0
	cs = e1 - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	e2 = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bq = base.B2i32(e3 == 2)
	z = cs
	goto bl
bm:
	if bq != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	aS = z + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	e6 = Fn8798(m, aS)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bv = al
		bw = N
		bx = aS
		by = bp
		bz = 0
		goto g
	}
	aT = e6
	goto bp
bq:
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aU = e9
	goto br
bs:
	m.StepsLeft = b - 1
	fb = Fn3969(m, 0, aT, aU, al, N)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fc = m.G1
	if fc == cu {
		bv = al
		bw = N
		bx = aT
		by = aU
		bz = cu
		goto g
	}
	br = fb
	goto bt
bu:
	fe = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = br
	ff = *(*int32)(unsafe.Add(a, _consts[66]))
	bs = fe
	bt = ff
	bu = z + 12
	goto bv
bw:
	cv = 1
	m.StepsLeft = b - 1
	fh = Fn8681(m, bs, bt, cv, bu)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cv {
		bv = bs
		bw = bt
		bx = bu
		by = aU
		bz = 2
		goto g
	}
	goto k
bx:
	m.G0 = z + 16
	goto l
be:
	cw = aQ
	goto bf
W:
	if O&131072 == 0 {
		aB = O
		aC = ai
		aD = e
		aE = d
		aF = c
		aG = h
		aH = i
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bA != 0 {
		Q = O
		F = bA
		cy = e
		at = d
		R = c
		au = h
		av = i
		goto aa
	}
	aB = O
	aC = bA
	aD = e
	aE = d
	aF = c
	aG = h
	aH = i
	goto c
X:
	cx = 1
	m.StepsLeft = b - 1
	Fn8570(m, P, cx, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cx {
		k = P
		l = an
		n = ao
		o = ap
		p = aq
		q = ar
		r = as
		s = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aw = F + 16
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if fB&32 == 0 {
		goto by
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if fC == 0 {
		aB = Q
		aC = F
		aD = aw
		aE = at
		aF = R
		aG = au
		aH = av
		goto c
	}
bz:
	fD = *(*int32)(unsafe.Add(a, uint32(R+72)))
	bT = fD&7 | (int32(uint32(Q)>>12)&16 | int32(uint32(Q)>>13)&32)
	bU = F
	di = aw
	dj = at
	bV = R
	dk = au
	dl = av
	goto aI
by:
	if aw == 0 {
		aB = Q
		aC = F
		aD = aw
		aE = at
		aF = R
		aG = au
		aH = av
		goto c
	}
	goto bz
ac:
	cz = 2
	S = 0
	aY = base.B2i32(f == cz)
	T = cz
	goto ad
ae:
	if aY != 0 {
		W = S
		aA = aY
		X = f
		Y = G
		Z = A
		aa = u
		goto b
	}
	cA = 0
	bB = base.B2i32(f&1 == cA)
	if bB != cA {
		bC = bB
		goto af
	}
	W = f >> 1
	aA = bB
	X = f
	Y = G
	Z = A
	aa = u
	goto b
ag:
	cB = 0
	fH = m.G1
	if fH == 2 {
		goto bA
	}
	B = f
bB:
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	cC = cB
bD:
	fV = m.G1
	if fV != 0 {
		goto bE
	}
	cD = base.B2i32(B == 0)
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
bH:
	fY = m.G1
	cE = 0
	if base.B2i32(fY == cE)|base.B2i32(cC == cE) != 0 {
		goto bI
	}
	cF = B
bJ:
	cG = cF
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gc = m.G1
	if gc == 1 {
		k = S
		l = bC
		n = f
		o = G
		p = T
		q = A
		r = u
		s = 5
		goto a
	}
	j = cI
	goto ah
bA:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	B = fN
	goto bB
bM:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cH
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = B
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cH
	cI = 0
	goto m
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cC = fU
	goto bD
bE:
	cD = cB
	goto bF
bG:
	if cD != 0 {
		goto n
	}
	if B&3 != 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B)))
	if fX&31 == 5 {
		cG = B
		goto bK
	}
n:
	goto bH
bI:
	m.StepsLeft = b - 1
	fZ = Fn6065(m, B, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bM
	}
	cF = fZ
	goto bJ
bL:
	cI = cG
	goto m
ai:
	aZ = bC
	goto aj
ak:
	if aZ != 0 {
		bI = S
		bJ = aZ
		a5 = f
		bK = A
		bL = u
		goto az
	}
	cJ = j + 16
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gf&32 != 0 {
		goto bN
	}
	bD = cJ
bO:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cK = base.B2i32(a0 <= 0)
	if a0 <= 0 {
		W = S
		aA = bD
		X = cK
		Y = j
		Z = a0
		aa = u
		goto b
	}
	cL = 0
	cM = bD
	cN = cK
	cO = a0
	goto al
bN:
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bD = gg
	goto bO
an:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a2 = 1
	U = gi - 105
	goto ao
ap:
	switch U {
	case 0:
		a4 = ax
		V = a2
		goto i
	default:
	case 4:
		goto bP
	case 15:
		cR = ax
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	gk = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = gk
	goto aq
bP:
	a4 = ax
	V = 4
	goto i
ar:
	m.StepsLeft = b - 1
	Fn3962(m, a3, 16994869, D)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		k = a3
		l = ay
		n = a2
		o = j
		p = T
		q = a1
		r = U
		s = 6
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cS = a2
	goto aw
ax:
	cT = 1
	cU = ay + cT
	cV = a4 | V
	bE = a1 - cT
	if bE != 0 {
		ax = cV
		ay = cU
		cP = V
		a1 = bE
		cQ = U
		goto am
	}
	bF = cV
	bG = cU
	bH = bE
	goto ay
aA:
	bM = 0
	gt = m.G1
	if gt == 2 {
		goto bQ
	}
	H = a5
	az = 16872877
	cW = bM
	cX = bM
bR:
	gC = m.G1
	if gC == 2 {
		goto bS
	}
	bN = bM
bT:
	gJ = m.G1
	if gJ == 0 {
		goto bU
	}
	a7 = cW
	v = cX
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
bX:
	gM = m.G1
	cZ = 0
	if base.B2i32(gM == cZ)|base.B2i32(bN == cZ) != 0 {
		goto bY
	}
bZ:
	gO = m.G1
	if gO != 0 {
		goto b0
	}
	c0 = base.B2i32(H != 2)
b1:
	a8 = c0
o:
	gP = m.G1
	if gP == 0 {
		goto b2
	}
	gQ = m.G1
	if gQ == 0 {
		goto b3
	}
	bO = H
	bP = az
b4:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bN == 1) != 0 {
		goto b5
	}
b6:
	gU = m.G1
	if gU == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g4 = m.G1
	if g4 == 1 {
		k = bI
		l = bJ
		n = a5
		o = j
		p = T
		q = bK
		r = bL
		s = 7
		goto a
	}
	bQ = c6
	goto aB
bQ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	H = gy
	az = gz
	cW = gB
	cX = gA
	goto bR
q:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = c5
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = c4
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	c6 = 0
	goto p
bS:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bN = gI
	goto bT
bU:
	gK = m.G0
	cY = gK - 32
	m.G0 = cY
	a7 = 1
	v = cY
	goto bV
bW:
	switch H {
	case 0:
		goto b8
	default:
	case 6:
		a8 = a7
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	goto bX
b8:
	a8 = 0
	goto o
bY:
	m.StepsLeft = b - 1
	Fn3975(m, 17970880, v)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		c2 = H
		c3 = az
		c4 = a7
		c5 = 0
		goto q
	}
	goto bZ
b0:
	c0 = a7
	goto b1
b2:
	m.G0 = v + 32
	c6 = a8
	goto p
b3:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = H
	gR = *(*int32)(unsafe.Add(a, _consts[2]))
	bO = gR
	bP = v + 16
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3962(m, bO, 17970880, bP)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gT = m.G1
	if gT == c1 {
		c2 = bO
		c3 = bP
		c4 = a8
		c5 = c1
		goto q
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c7 = bQ
	goto aD
aE:
	ba = aA
	goto aF
aG:
	bR = 0
	g8 = m.G1
	if g8 == 2 {
		goto b9
	}
	bb = ba
	c9 = bR
ca:
	hf = m.G1
	if hf == 2 {
		goto cb
	}
	da = bR
cc:
	hm = m.G1
	if hm == 0 {
		goto cd
	}
	I = c9
	dc = bR
ce:
	hn = m.G1
	if hn == 0 {
		goto cf
	}
cg:
	hp = m.G1
	dd = 0
	if base.B2i32(hp == dd)|base.B2i32(da == dd) != 0 {
		goto ch
	}
	bS = I
ci:
	hs = m.G1
	if hs == 0 {
		goto cj
	}
ck:
	de = bS
cl:
	ht = m.G1
	if ht == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hD = m.G1
	if hD == 1 {
		k = W
		l = ba
		n = X
		o = Y
		p = T
		q = Z
		r = aa
		s = 8
		goto a
	}
	dh = dg
	goto aH
b9:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(c8)))
	he = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bb = hd
	c9 = he
	goto ca
cn:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bb
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = I
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	dg = 0
	goto r
cb:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	da = hl
	goto cc
cd:
	db = *(*int32)(unsafe.Add(a, uint32(bb)))
	I = db
	dc = base.B2i32(db == 0)
	goto ce
cf:
	if dc != 0 {
		goto s
	}
	if I&3 != 0 {
		goto s
	}
	ho = *(*int32)(unsafe.Add(a, uint32(I)))
	if ho&31 == 5 {
		de = I
		goto cl
	}
s:
	goto cg
ch:
	m.StepsLeft = b - 1
	hq = Fn6063(m, I, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		goto cn
	}
	bS = hq
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS
	goto ck
cm:
	dg = de
	goto r
aJ:
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bT
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 0
	m.G0 = D + 16
	m.StepsLeft = b
	return bV
aK:
	hG = *(*int32)(unsafe.Add(a, _consts[61]))
	bW = hG
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3962(m, bW, 16832283, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		k = bW
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = 9
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	fD = *(*int32)(unsafe.Add(a, _consts[6]))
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
	fN = Fn7371(m, c, f, an)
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
	gb = Fn4442(m, c5, 16, 18077504)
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
	gh = Fn6600(m, D)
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
	gm = Fn4444(m, dk, as)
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
	gW = *(*int32)(unsafe.Add(a, _consts[44]))
	bo = base.B2i32(uint32(gW) <= uint32(t))
	goto bC
bD:
	if bo != 0 {
		Z = t
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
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
	g5 = Fn7901(m, bs)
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
	Fn7945(m, bA, bz, bx)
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
	hU = Fn7953(m, d)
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
	ij = *(*int32)(unsafe.Add(a, _consts[44]))
	bJ = base.B2i32(uint32(ij) <= uint32(u))
	goto ca
cb:
	if bJ != 0 {
		ad = u
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, _consts[45]))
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
	is = Fn7901(m, bN)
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
	Fn7945(m, bV, bU, bS)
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
	jk = *(*int32)(unsafe.Add(a, _consts[67]))
	aF = jk
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4436(m, aF, ag)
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
	ju = *(*int32)(unsafe.Add(a, _consts[68]))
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
	jw = Fn7371(m, c, v, an)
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
	jS = Fn4442(m, eD, 16, 18077504)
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
	jY = Fn6600(m, J)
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
	j3 = Fn4444(m, eS, aJ)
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
	Fn7945(m, cr, co, cp)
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
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn4436(m, aP, h)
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
	Fn7945(m, cA, cx, cy)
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
func Fn7499(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b, d, aP, aQ, aR, as, at, au, g, h, b0, b1, b2, b3, b4 int32
	var b5, b6, r, b7, aS, av, ad, ae, b8, aT, aU, af, aw, b9, aV, ax int32
	var ca, aW, cb, cc, ag, cd, aX, aY, ce, cf, ay, cg, aZ, n, a0, ch int32
	var a1, a2, az, a3, ci, aA, a4, a5, a6, cj, ck, a7, V, o, q, j int32
	var f, cl, cm, a8, cn, co, W, a9, X, cp, ba, bb, aB, w, cq, cr int32
	var cs, ah, ct, bc, Y, ai, cu, bd, aC, cv, be, bf, aj, cw, aD, cx int32
	var cy, bg, ak, aE, cz, cA, cB, Z, cC, bh, bi, cD, cE, bj, bk, bl int32
	var bm, e, s, aF, bn, cF, cG, bo, p, t, aa, cH, aG, cI, al, aH int32
	var am, an, cJ, bp, bq, ao, ap, cK, br, cL, cM, cN, bs, aq, cO, bt int32
	var bu, cP, cQ, aI, bv, cR, bw, bx, by, aJ, cS, bz, aK, x, y, z int32
	var A, cT, aL, aM, aN, ar, ab, B, cU, cV, cW, cX, cY, cZ, aO, c0 int32
	var c1, ac, bA, u, c2, bB, C, D, E, v, F, G, H, I, J, c3 int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, c4, c5, c6, K, L, N, O int32
	var P, Q, R, S, T, U, c7, c8, c9, da, db, dc, k, dd, de, df int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	b = l0
	d = l1
	aP = l
	aQ = l
	aR = l
	as = l
	at = l
	au = l
	g = l
	h = l
n:
	b0 = m.G1
	if b0 == 2 {
		goto o
	}
	r = l
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	av = aP
	ad = aQ
	ae = aR
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	af = av
	aw = ae
t:
	b9 = m.G1
	if af != 0 {
		goto u
	}
	aV = 1
v:
	ax = 0
	ca = m.G1
	if base.B2i32(ca == ax)|base.B2i32(r == ax) != 0 {
		goto w
	}
	aW = ax
x:
	if aW != 0 {
		goto y
	}
	ag = aw
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	aZ = af
B:
	n = aZ
	a0 = ag
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	V = ad
	o = a0
	q = as
	j = at
	f = au
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	aB = n
	w = o
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	ah = aB
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	aj = ah
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(r == 1) != 0 {
		goto L
	}
	bg = d
M:
	ak = bg
	aE = aj
N:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
	Z = ak
P:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	bk = aE
	bl = V
	bm = w
R:
	e = Z
	s = bk
	aF = bl
	bn = bm
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	p = aF
	t = bn
	aa = q
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	al = aa
	aH = j
	am = g
	an = h
W:
	cJ = m.G1
	if cJ == 0 {
		goto X
	}
	ao = p
	ap = aH
Y:
	cK = m.G1
	if ap != 0 {
		goto Z
	}
	br = 1
aa:
	if br != 0 {
		goto ab
	}
	aq = ao
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
	bw = aq
	bx = ap
ae:
	by = bw
	aJ = bx
af:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
	bz = by
ah:
	aK = bz
	x = al
	y = aJ
	z = am
	A = an
g:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	ar = s
	ab = aK
	B = f
aj:
	cU = m.G1
	if cU == 0 {
		goto ak
	}
al:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 4) != 0 {
		goto am
	}
e:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	bB = ar
ao:
	C = e
	D = bB
	E = ab
	v = t
	F = x
	G = y
	H = B
	I = z
	J = A
b:
	c3 = m.G1
	if c3 == 0 {
		goto ap
	}
	bC = C
	bD = D
	bE = E
	bF = v
	bG = F
	bH = G
	bI = H
	bJ = I
	bK = J
aq:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 5) != 0 {
		goto ar
	}
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 40
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bQ
	d = bZ
	aP = bR
	aQ = bS
	aR = bT
	as = bU
	at = bV
	au = bW
	g = bX
	h = bY
	goto n
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = U
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 40
	m.StepsLeft = c
	return 0
o:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	r = b6
	goto p
q:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	av = 1
	ad = base.B2i32(uint32(aS&532676608) < 12582912)
	ae = aS
	goto r
s:
	if ad != 0 {
		n = av
		a0 = ae
		goto C
	}
	aT = 127
	aU = int32(uint32(ae)>>22) & aT
	af = base.B2i32(aU != aT)
	aw = aU
	goto t
u:
	aV = b9
	goto v
w:
	aW = aV
	goto x
y:
	m.StepsLeft = c - 1
	cb = Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		K = d
		L = af
		N = ad
		O = aw
		P = as
		Q = at
		R = au
		S = g
		T = h
		U = 0
		goto a
	}
	ag = cb
	goto z
A:
	aX = 0
	if ag < aX {
		ay = aX
		goto h
	}
	aY = ag & 16777215
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	if ce <= aY {
		ay = 0
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY<<4)+uint32(_consts[1])))
	ay = cf
h:
	cg = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	aZ = cg
	goto B
D:
	a1 = b & 3
	a2 = d + 12
	if b == 0 {
		goto c
	}
	if a1 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az&31 != 26 {
		goto c
	}
	if az&127002 == 53274 {
		goto c
	}
	if az&131072 != 0 {
		goto au
	}
	a3 = 1610612736
av:
	aA = a3
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a5 = a4 + n
	a6 = 66584576
	if aA&a6 != a6 {
		goto ax
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+16))))
	a7 = ck
ay:
	V = a2
	o = a4
	q = base.B2i32(a7-16 < a5)
	j = a5
	f = a1
	goto E
c:
	ci = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aA = ci
	goto aw
au:
	a3 = 1879048193
	goto av
ax:
	a7 = int32(uint32(aA)>>17)&508 + 12
	goto ay
F:
	if q != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(d)))
		bb = 12288
		aB = base.B2i32(ba&bb != bb)
		w = ba
		goto G
	}
	if b == 0 {
		goto i
	}
	if f != 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm & -1073754113
i:
	a8 = d + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cn&32 != 0 {
		goto az
	}
	W = a8
aA:
	a9 = b + 16
	if o == 0 {
		goto j
	}
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, a9, W, o)
j:
	X = a9 + o
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cp)
	if n < 2 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	if n == 0 {
		C = X
		D = n
		E = W
		v = o
		F = q
		G = j
		H = f
		I = g
		J = h
		goto b
	}
	base.MemoryFill(m, X, int32(0), n)
	C = X
	D = n
	E = W
	v = o
	F = q
	G = j
	H = f
	I = g
	J = h
	goto b
az:
	co = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = co
	goto aA
H:
	if aB != 0 {
		ah = base.B2i32(w&18432 == 2048)
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = cs
	s = cr
	aF = V
	bn = w
	goto S
J:
	if ah != 0 {
		ak = d
		aE = ah
		goto N
	}
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	Y = d + 4
d:
	ai = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ai == 0 {
		goto aB
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if cu&8220 != 0 {
		goto aC
	}
	be = ai
aD:
	bf = be
aE:
	aj = bf
	goto K
k:
	switch d {
	case 0:
		Y = 18731348
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	bc = 18732892
aI:
	Y = bc
	goto d
aG:
	Y = 18731344
	goto d
aF:
	Y = 18731340
	goto d
aH:
	bc = 18731276
	goto aI
aB:
	bf = 0
	goto aE
aC:
	bd = ai
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if cv&8220 != 0 {
		bd = aC
		goto aJ
	}
	be = aC
	goto aD
L:
	aD = 1
	m.StepsLeft = c - 1
	cx = Fn7501(m, aj, d, aD)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == aD {
		K = d
		L = aj
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = aD
		goto a
	}
	bg = cx
	goto M
O:
	m.StepsLeft = c - 1
	cA = Fn7502(m, ak)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		K = ak
		L = aE
		N = V
		O = w
		P = q
		Q = j
		R = f
		S = g
		T = h
		U = 2
		goto a
	}
	Z = cA
	goto P
Q:
	bh = Z + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	cD = base.B2i32(bi&32 == 0)
	if bi&32 == 0 {
		goto aK
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = cE
aL:
	bk = bj
	bl = Z + 12
	bm = cD
	goto R
aK:
	bj = bh
	goto aL
T:
	cG = *(*int32)(unsafe.Add(a, uint32(aF)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	p = bo
	t = cG
	aa = base.B2i32(bo&1073754112 != 8192)
	goto U
V:
	if aa != 0 {
		aK = p
		x = aa
		y = j
		z = g
		A = h
		goto g
	}
	if p&131072 != 0 {
		bC = e
		bD = s
		bE = p
		bF = t
		bG = aa
		bH = j
		bI = f
		bJ = g
		bK = h
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG == s {
		aK = p
		x = aG
		y = j
		z = g
		A = h
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	al = aG
	aH = 1
	am = cI
	an = base.B2i32(uint32(p&532676608) < 12582912)
	goto W
X:
	if an != 0 {
		by = p
		aJ = aH
		goto af
	}
	bp = 127
	bq = int32(uint32(p)>>22) & bp
	ao = bq
	ap = base.B2i32(bq != bp)
	goto Y
Z:
	br = cK
	goto aa
ab:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(r == 3) != 0 {
		goto aM
	}
	bs = ao
aN:
	aq = bs
	goto ac
aM:
	m.StepsLeft = c - 1
	cM = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		K = e
		L = s
		N = ao
		O = t
		P = al
		Q = ap
		R = f
		S = am
		T = an
		U = 3
		goto a
	}
	bs = cM
	goto aN
ad:
	bt = 0
	if aq < bt {
		aI = bt
		goto l
	}
	bu = aq & 16777215
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	if cP <= bu {
		aI = 0
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bu<<4)+uint32(_consts[1])))
	aI = cQ
l:
	bv = aI + 12
	cR = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = cR
	goto ae
ag:
	m.StepsLeft = c - 1
	Fn4584(m, al)
	a = m.M
	c = m.StepsLeft
	bz = aJ + am
	goto ah
ai:
	aL = 0
	aM = base.B2i32(f == aL) & base.B2i32(b != aL)
	if aM == aL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN | 8192
	if aN < 0 {
		C = e
		D = aN
		E = aM
		v = t
		F = x
		G = y
		H = f
		I = z
		J = A
		goto b
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	ar = base.B2i32(e == 0)
	ab = aM
	B = e & 3
	goto aj
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	goto aP
ak:
	if ar != 0 {
		goto e
	}
	if B != 0 {
		goto e
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn4436(m, b, e)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		K = e
		L = ar
		N = ab
		O = t
		P = x
		Q = y
		R = B
		S = z
		T = A
		U = 4
		goto a
	}
	goto e
an:
	if ab != 0 {
		goto aQ
	}
aR:
	cZ = m.G0
	aO = cZ - 16
	m.G0 = aO
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c0 == 0 {
		goto aS
	}
aT:
	m.G0 = aO + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&131072 != 0 {
		u = ac
		goto f
	}
	if e == 0 {
		u = ac
		goto f
	}
	if B != 0 {
		u = ac
		goto f
	}
	bA = ac | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	u = bA
f:
	c2 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c2|u&262144 != 0 {
		C = e
		D = u
		E = ab
		v = t
		F = x
		G = y
		H = B
		I = z
		J = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 262144
	bB = u
	goto ao
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY | 4096
	goto aR
aS:
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = c1
	goto aT
ap:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	m.StepsLeft = c
	return b
ar:
	m.StepsLeft = c - 1
	Fn4060(m, 16788460, 0)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		K = bC
		L = bD
		N = bE
		O = bF
		P = bG
		Q = bH
		R = bI
		S = bJ
		T = bK
		U = 5
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bo, bp, bq, br, bs, E, bt, bu, bv, bw, bx, by, R, j, n int32
	var aI, ak, H, bz, bA, bB, bC, bD, bE, bF, o, bG, bH, aJ, p, bI int32
	var bJ, S, bK, aK, aL, bL, bM, al, bN, h, bO, T, bP, bQ, i, aM int32
	var bR, am, B, bS, bT, bU, U, aN, V, bV, aO, an, ao, ap, aq, aP int32
	var aQ, bW, aR, bX, aS, aT, r, s, bY, bZ, W, X, ar, as, b0, b1 int32
	var aU, b2, at, b3, z, d, F, I, J, b4, au, aV, aW, b5, b6, av int32
	var Y, q, C, b7, b8, Z, b9, ca, cb, aw, cc, c, ax, cd, aa, ce int32
	var aX, cf, cg, aY, g, aZ, ch, ay, D, ci, cj, ck, ab, a0, K, cl int32
	var az, a1, aA, aB, a2, a3, cm, a4, cn, a5, a6, ac, ad, co, L, aC int32
	var ae, cp, cq, cr, aD, cs, e, l, f, ct, cu, af, cv, a7, cw, cx int32
	var k, cy, cz, cA, A, cB, cC, cD, cE, cF, cG, cH, a8, cI, cJ, N int32
	var O, cK, cL, cM, cN, cO, cP, cQ, aE, cR, a9, cS, ba, bb, cT, cU int32
	var bc, cV, aF, cW, cX, aG, cY, cZ, bd, c0, c1, be, bf, bg, c2, c3 int32
	var c4, c5, c6, c7, bh, c8, c9, da, db, dc, dd, de, df, bi, dg, ag int32
	var ah, P, ai, aj, dh, bj, bk, bl, bm, bn, di, dj, aH, dk, dl, dm int32
	var t, u, v, w, x, y, dn, do, dp, dq, dr, ds, G, dt, du, dv int32
	_ = cZ
	Q = 0
	bo = m.G1
	if bo == 2 {
		goto p
	}
	R = l0
	j = l1
	n = l2
	aI = Q
	ak = Q
	H = Q
q:
	bz = m.G1
	if bz == 2 {
		goto r
	}
	o = Q
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	p = aI
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	S = R
w:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(o == aK) != 0 {
		goto x
	}
	al = S
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	h = al
A:
	bO = m.G1
	if bO != 0 {
		goto B
	}
	T = base.B2i32(p == 0)
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	W = n
	X = p
	ar = T
	as = H
E:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	at = h
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	z = at
	d = W
	F = X
	I = ar
	J = as
d:
	b4 = m.G1
	if b4 == 0 {
		goto I
	}
	q = I
	C = J
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	Z = F
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 2) != 0 {
		goto M
	}
	aw = z
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	c = aw
	ax = Z
P:
	cd = m.G1
	if cd != 0 {
		goto Q
	}
	aa = base.B2i32(ax == 2)
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	L = d
	aC = aa
	ae = C
T:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(o == 3) != 0 {
		goto U
	}
	aD = aC
V:
	cs = m.G1
	if cs == 0 {
		ag = c
		ah = L
		P = aD
		ai = q
		aj = ae
		goto e
	}
	e = L
	l = aD
	f = ae
a:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	af = l
X:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(o == 4) != 0 {
		goto Y
	}
	k = af
Z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(o == 5) != 0 {
		goto aa
	}
	A = q
ab:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
ad:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 6) != 0 {
		goto ae
	}
af:
	dc = m.G1
	if dc == 0 {
		goto ag
	}
ah:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 7) != 0 {
		goto ai
	}
	bi = c
aj:
	dg = m.G1
	if dg == 0 {
		goto ak
	}
	ag = bi
	ah = e
	P = k
	ai = A
	aj = f
e:
	dh = m.G1
	if dh == 0 {
		goto al
	}
	bj = ag
	bk = ah
	bl = P
	bm = ai
	bn = aj
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	aH = bj
ao:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(o == 8) != 0 {
		goto ap
	}
aq:
	dm = m.G1
	if dm == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+20))
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	R = bt
	j = by
	n = bu
	aI = bv
	ak = bw
	H = bx
	goto q
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = y
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
	m.StepsLeft = b
	return 0
r:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	o = bF
	goto s
t:
	if n == 0 {
		goto as
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+68)))
	aJ = bH & 16777215
at:
	p = aJ
	goto u
as:
	aJ = 0
	goto at
v:
	if R != 0 {
		h = R
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	S = bJ
	goto w
x:
	aL = 0
	m.StepsLeft = b - 1
	bL = Fn7496(m, S, aL, j, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		t = S
		u = n
		v = p
		w = ak
		x = H
		y = aL
		goto b
	}
	al = bL
	goto y
z:
	m.StepsLeft = b
	return al
B:
	T = ak
	goto C
D:
	if T != 0 {
		r = T
		s = H
		goto c
	}
	bQ = base.B2i32(p != 2)
	if p != 2 {
		z = h
		d = n
		F = p
		I = bQ
		J = H
		goto d
	}
	i = h + j
	if uint32(h) < uint32(i) {
		goto au
	}
av:
	if j < 4 {
		aq = h
		goto h
	}
	am = h & 3
	if am != 0 {
		goto aw
	}
	U = h
ax:
	aN = i - 3
	if uint32(aN) <= uint32(U) {
		aq = U
		goto h
	}
	V = U
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	aO = bV & -2139062144
	if aO != 0 {
		goto az
	}
	ap = V + 4
	if uint32(ap) < uint32(aN) {
		V = ap
		goto ay
	}
	aq = ap
h:
	aP = i - aq
	switch aP - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto aA
	default:
		z = h
		d = n
		F = p
		I = aP
		J = i
		goto d
	}
c:
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	W = bZ
	X = bY
	ar = r
	as = s
	goto E
au:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bR = base.B2i32(aM < 0)
	if aM < 0 {
		r = bR
		s = i
		goto c
	}
	goto av
aw:
	B = h - am + 4
	switch am - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(B-3))))
	if bS < 0 {
		r = B
		s = i
		goto c
	}
aB:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(B-2))))
	if bT < 0 {
		r = B
		s = i
		goto c
	}
aC:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(B-1))))
	if bU < 0 {
		r = B
		s = i
		goto c
	}
	U = B
	goto ax
az:
	an = int32(uint32(base.I32_ctz(aO)) >> 3)
	ao = an + V
	if ao != 0 {
		r = ao
		s = an
		goto c
	}
	z = h
	d = n
	F = p
	I = ao
	J = an
	goto d
i:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(i-1))))
	aT = base.B2i32(0 <= aS)
	if 0 <= aS {
		z = h
		d = n
		F = p
		I = aT
		J = i
		goto d
	}
	r = aT
	s = i
	goto c
j:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(i-2))))
	bX = base.B2i32(aR < 0)
	if aR < 0 {
		r = bX
		s = i
		goto c
	}
	goto i
aA:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(i-3))))
	bW = base.B2i32(aQ < 0)
	if aQ < 0 {
		r = bW
		s = i
		goto c
	}
	goto j
F:
	m.StepsLeft = b - 1
	b1 = Fn7496(m, W, h, j, X)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b2 = m.G1
	if b2 == aU {
		t = h
		u = W
		v = X
		w = ar
		x = as
		y = aU
		goto b
	}
	at = b1
	goto G
H:
	m.StepsLeft = b
	return at
I:
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if au != 0 {
		Y = au
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, _consts[70]))
	if aV < 0 {
		Y = au
		goto k
	}
	aW = aV & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if aW < b5 {
		goto aD
	}
	av = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[69])) = av
	Y = av
k:
	q = Y
	C = base.B2i32(Y == 0)
	goto J
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(aW<<4)+uint32(_consts[1])))
	av = b6
	goto aE
K:
	if base.B2i32(C == 0)&base.B2i32(d != q) != 0 {
		c = z
		ax = F
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = b8
	goto L
M:
	m.StepsLeft = b - 1
	ca = Fn7496(m, Z, z, j, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		t = z
		u = d
		v = Z
		w = q
		x = C
		y = 2
		goto b
	}
	aw = ca
	goto N
O:
	m.StepsLeft = b
	return aw
Q:
	aa = ax
	goto R
S:
	if aa != 0 {
		ac = aa
		ad = C
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cf = base.B2i32(aX != 1)
	if aX != 1 {
		e = d
		l = cf
		f = C
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	aY = cg & 1
	if aY != 0 {
		e = d
		l = aY
		f = C
		goto a
	}
	g = c + j
	if uint32(c) < uint32(g) {
		goto aF
	}
aG:
	if j < 4 {
		aB = c
		goto l
	}
	ay = c & 3
	if ay != 0 {
		goto aH
	}
	ab = c
aI:
	a0 = g - 3
	if uint32(a0) <= uint32(ab) {
		aB = ab
		goto l
	}
	K = ab
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	az = cl & -2139062144
	if az != 0 {
		goto aK
	}
	aA = K + 4
	if uint32(aA) < uint32(a0) {
		K = aA
		goto aJ
	}
	aB = aA
l:
	a2 = g - aB
	switch a2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto aL
	default:
		ac = a2
		ad = g
	}
f:
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	L = co
	aC = ac
	ae = ad
	goto T
aF:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ch = base.B2i32(aZ < 0)
	if aZ < 0 {
		e = d
		l = ch
		f = g
		goto a
	}
	goto aG
aH:
	D = c - ay + 4
	switch ay - 2 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(D-3))))
	if ci < 0 {
		e = d
		l = D
		f = g
		goto a
	}
aM:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(D-2))))
	if cj < 0 {
		e = d
		l = D
		f = g
		goto a
	}
aN:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(D-1))))
	if ck < 0 {
		e = d
		l = D
		f = g
		goto a
	}
	ab = D
	goto aI
aK:
	a1 = base.B2i32(int32(uint32(base.I32_ctz(az))>>3)+K == 0)
	if int32(uint32(base.I32_ctz(az))>>3)+K == 0 {
		ac = a1
		ad = g
		goto f
	}
	e = d
	l = a1
	f = g
	goto a
m:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(g-1))))
	a6 = base.B2i32(a5 < 0)
	if a5 < 0 {
		e = d
		l = a6
		f = g
		goto a
	}
	ac = a6
	ad = g
	goto f
n:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(g-2))))
	cn = base.B2i32(a4 < 0)
	if a4 < 0 {
		e = d
		l = cn
		f = g
		goto a
	}
	goto m
aL:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(g-3))))
	cm = base.B2i32(a3 < 0)
	if a3 < 0 {
		e = d
		l = cm
		f = g
		goto a
	}
	goto n
U:
	m.StepsLeft = b - 1
	cq = Fn7496(m, L, c, j, q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		t = c
		u = L
		v = aC
		w = q
		x = ae
		y = 3
		goto b
	}
	aD = cq
	goto V
W:
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	af = cu
	goto X
Y:
	a7 = 0
	m.StepsLeft = b - 1
	cw = Fn7496(m, af, a7, a7, q)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		t = c
		u = e
		v = af
		w = q
		x = f
		y = 4
		goto b
	}
	k = cw
	goto Z
aa:
	m.StepsLeft = b - 1
	cz = Fn7531(m, k, 0, c, j, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		t = c
		u = e
		v = k
		w = q
		x = f
		y = 5
		goto b
	}
	A = cz
	goto ab
ac:
	if A != 2 {
		ag = c
		ah = e
		P = k
		ai = A
		aj = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	goto ad
ae:
	cD = m.G1
	if cD == 2 {
		goto aO
	}
	N = k
	O = e
aP:
	cK = m.G1
	if cK == 2 {
		goto aQ
	}
	aE = 0
aR:
	cR = m.G1
	if O != 0 {
		goto aS
	}
	a9 = 1
aT:
	if a9 != 0 {
		goto aU
	}
	aF = N
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	aG = O
aX:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(aE == 1) != 0 {
		goto aY
	}
aZ:
	c1 = m.G1
	if c1 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		t = c
		u = e
		v = k
		w = A
		x = f
		y = 6
		goto b
	}
	goto af
aO:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	N = cI
	O = cJ
	goto aP
o:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bg
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto g
aQ:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aE = cQ
	goto aR
aS:
	a9 = cR
	goto aT
aU:
	cS = m.G1
	ba = 0
	if base.B2i32(cS == ba)|base.B2i32(aE == ba) != 0 {
		goto a0
	}
	bc = N
a1:
	cV = m.G1
	if cV == 0 {
		goto g
	}
	aF = bc
	goto aV
a0:
	bb = 0
	m.StepsLeft = b - 1
	cT = Fn3566(m, N, bb)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		be = N
		bf = O
		bg = bb
		goto o
	}
	bc = cT
	goto a1
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(O+68)))
	aG = cX & 16777215
	goto aX
aY:
	m.StepsLeft = b - 1
	cZ = Fn3566(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c0 = m.G1
	if c0 == bd {
		be = aF
		bf = aG
		bg = bd
		goto o
	}
	goto aZ
ag:
	if j == 0 {
		ag = c
		ah = e
		P = k
		ai = A
		aj = f
		goto e
	}
	if j < 0 {
		bj = c
		bk = e
		bl = k
		bm = A
		bn = f
		goto am
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	de = Fn7532(m, k, c, j, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		t = c
		u = e
		v = k
		w = A
		x = f
		y = 7
		goto b
	}
	bi = de
	goto aj
ak:
	m.StepsLeft = b
	return k
al:
	m.StepsLeft = b
	return P
an:
	dj = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = dj
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3962(m, aH, 16964856, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		t = aH
		u = bk
		v = bl
		w = bm
		x = bn
		y = 8
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cv, cw, cx, cy, cz, n, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, c, g, e, d, Q, bl, ax, R, bm, bn, S, cL, cM, cN int32
	var cO, cP, cQ, cR, j, cS, cT, bo, cU, bp, bq, ay, aO, X, cV, br int32
	var aP, cW, bs, cX, cY, k, cZ, az, c0, c1, c2, bt, f, ai, c3, bu int32
	var bv, bw, c4, c5, aQ, aA, aB, c6, c7, bx, c8, aR, c9, C, by, da int32
	var bz, bA, db, dc, aC, bB, bC, dd, de, aS, df, o, i, h, dg, dh int32
	var di, dj, aT, aj, dk, dl, dm, bD, dn, bE, do, dp, ak, al, dq, dr int32
	var ds, F, G, H, dt, bF, du, dv, dw, bG, T, dx, aU, Y, dy, bH int32
	var aV, bI, aD, aE, aW, dz, bJ, dA, dB, dC, bK, aF, dD, bL, bM, bN int32
	var dE, dF, aX, dG, dH, dI, bO, aG, aH, aI, dJ, dK, dL, aY, dM, dN int32
	var bP, bQ, I, J, D, E, K, L, l, N, dO, bR, bS, dP, dQ, aZ int32
	var bT, bU, dR, dS, a0, bV, bW, bX, a1, a2, a3, am, an, a4, a5, dT int32
	var dU, dV, dW, a6, dX, dY, a7, aJ, a8, a9, dZ, d0, d1, Z, aa, W int32
	var ao, O, p, ab, ac, P, ad, d2, bY, bZ, b0, b1, b2, b3, ae, af int32
	var ag, ap, aq, ar, as, at, au, av, d3, d4, d5, ah, ba, bb, aK, aL int32
	var bc, bd, be, bf, bg, d6, b4, d7, d8, d9, ea, eb, b5, ec, ed, U int32
	var aM, ee, ef, eg, eh, ei, ej, ek, aw, el, bh, em, en, b6, b7, b8 int32
	var bi, eo, b9, ep, eq, er, ca, es, et, eu, ev, ew, ex, ey, aN, ez int32
	var eA, eB, eC, eD, eE, cb, eF, eG, eH, eI, eJ, eK, bj, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, eL, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, eM, eN, bk, eO, eP, eQ, q, r, s, t, u, v, w, x, y int32
	var z, A, eR, eS, eT, eU, eV, eW, B, eX, eY, eZ int32
	_, _ = d4, er
	V = 0
	cv = m.G1
	if cv == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	d = l3
	Q = l4
	bl = V
	ax = V
	R = V
	bm = V
	bn = V
	S = V
q:
	cL = m.G1
	if cL == 2 {
		goto r
	}
	j = V
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	ay = bl
	aO = bm
	X = bn
u:
	cV = m.G1
	if ay != 0 {
		goto v
	}
	br = 1
w:
	aP = 0
	cW = m.G1
	if base.B2i32(cW == aP)|base.B2i32(j == aP) != 0 {
		goto x
	}
	bs = aP
y:
	if bs != 0 {
		goto z
	}
	k = aO
A:
	cZ = m.G1
	if cZ != 0 {
		goto B
	}
	az = base.B2i32(e < 0)
C:
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	f = az
	ai = ax
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	aA = Q
	aB = ai
G:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	aR = aA
I:
	c9 = m.G1
	if c9 == 0 {
		I = g
		J = e
		D = aR
		E = f
		K = aB
		L = R
		l = k
		N = S
		goto b
	}
	C = aR
	by = aB
J:
	da = m.G1
	if da == 0 {
		goto K
	}
	o = by
	i = R
	h = S
L:
	dg = m.G1
	if dg == 0 {
		goto M
	}
	aj = k
N:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	bD = g
P:
	dn = m.G1
	if dn == 0 {
		goto Q
	}
	ak = bD
	al = e
R:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		ah = c
		ba = ak
		bb = al
		aK = d
		aL = C
		bc = f
		bd = o
		be = i
		bf = aj
		bg = h
		goto U
	}
	F = ak
	G = al
	H = aj
V:
	dt = m.G1
	if C != 0 {
		goto W
	}
	bF = 1
X:
	if bF != 0 {
		goto Y
	}
	T = C
Z:
	dx = m.G1
	if dx == 0 {
		goto aa
	}
	aD = f
	aE = o
	aW = i
ab:
	dz = m.G1
	if aD != 0 {
		goto ac
	}
	bJ = 1
ad:
	if bJ != 0 {
		goto ae
	}
	aF = aE
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	aG = aD
	aH = aF
	aI = aW
ah:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 6) != 0 {
		goto ai
	}
	aY = aG
aj:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	bQ = aH
al:
	I = F
	J = G
	D = T
	E = aY
	K = bQ
	L = aI
	l = H
	N = h
b:
	dO = m.G1
	if dO == 0 {
		goto am
	}
	bV = K
	bW = L
an:
	bX = I
	a1 = J
	a2 = D
	a3 = E
	am = bV
	an = bW
	a4 = l
	a5 = N
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aJ = c
	a8 = bX
	a9 = d
aq:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 7) != 0 {
		goto ar
	}
as:
	d1 = m.G1
	if d1 == 0 {
		goto at
	}
	Z = aJ
	aa = a8
	W = a1
	ao = a9
	O = a2
	p = a3
	ab = am
	ac = an
	P = a4
	ad = a5
d:
	d2 = m.G1
	if d2 != 0 {
		goto au
	}
	if p == 0 {
		goto av
	}
	if p != 2097152 {
		goto aw
	}
	if (O^int32(uint32(O)>>1))&1048576 != 0 {
		goto ax
	}
	bZ = O
ay:
	b1 = bZ
az:
	b2 = b1
	b3 = P
aA:
	ae = Z
	af = aa
	ag = W
	ap = b2
	aq = p
	ar = ab
	as = ac
	at = P
	au = ad
	av = b3
e:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 8) != 0 {
		goto aB
	}
aC:
	ah = ae
	ba = af
	bb = ag
	aK = av
	aL = ap
	bc = aq
	bd = ar
	be = as
	bf = at
	bg = au
U:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(j == 9) != 0 {
		goto aD
	}
aE:
	eJ = m.G1
	if eJ == 0 {
		goto aF
	}
aG:
	bj = ah
	cc = ba
	cd = bb
	ce = aK
	cf = aL
	cg = bc
	ch = bd
	ci = be
	cj = bf
	ck = bg
aH:
	eL = m.G1
	if eL == 0 {
		goto aI
	}
	cl = bj
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
aJ:
	eM = m.G1
	if eM == 0 {
		goto aK
	}
	bk = cl
aL:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(j == 10) != 0 {
		goto aM
	}
aN:
	eQ = m.G1
	if eQ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 44
	cz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = cA
	g = cK
	e = cB
	d = cC
	Q = cD
	bl = cE
	ax = cF
	R = cG
	bm = cH
	bn = cI
	S = cJ
	goto q
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = A
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = z
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 44
	m.StepsLeft = b
	return 0
r:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	j = cR
	goto s
t:
	cT = m.G0
	bo = cT - 16
	m.G0 = bo
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = 127
	bq = int32(uint32(cU)>>22) & bp
	ay = base.B2i32(bq != bp)
	aO = bq
	X = bo
	goto u
v:
	br = cV
	goto w
x:
	bs = br
	goto y
z:
	m.StepsLeft = b - 1
	cX = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		q = c
		r = g
		s = e
		t = d
		u = Q
		v = ay
		w = ax
		x = R
		y = aO
		z = S
		A = 0
		goto a
	}
	k = cX
	goto A
B:
	az = ay
	goto C
D:
	if az != 0 {
		cl = c
		cm = g
		cn = e
		co = d
		cp = Q
		cq = az
		cr = ax
		cs = R
		ct = k
		cu = S
		goto aJ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if c1 != 0 {
		goto aP
	}
	bt = 1048576
aQ:
	f = bt
	ai = base.B2i32(d != k)
	goto E
aP:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = c2 & 3145728
	goto aQ
F:
	if ai != 0 {
		C = Q
		by = ai
		goto J
	}
	if Q != 0 {
		I = g
		J = e
		D = Q
		E = f
		K = ai
		L = R
		l = k
		N = S
		goto b
	}
	bu = base.B2i32(f == 0)
	if f == 0 {
		I = g
		J = e
		D = Q
		E = f
		K = bu
		L = R
		l = k
		N = S
		goto b
	}
	bv = 0
	if d < bv {
		aQ = bv
		goto h
	}
	bw = d & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if c4 <= bw {
		aQ = 0
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bw<<4)+uint32(_consts[1])))
	aQ = c5
h:
	aA = aQ
	aB = bu
	goto G
H:
	m.StepsLeft = b - 1
	c7 = Fn7509(m, g, e, aA)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c8 = m.G1
	if c8 == bx {
		q = c
		r = g
		s = e
		t = d
		u = aA
		v = f
		w = aB
		x = R
		y = k
		z = S
		A = bx
		goto a
	}
	aR = c7
	goto I
K:
	bz = 0
	if k < bz {
		aC = bz
		goto i
	}
	bA = k & 16777215
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	if db <= bA {
		aC = 0
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bA<<4)+uint32(_consts[1])))
	aC = dc
i:
	bB = 0
	if d < bB {
		aS = bB
		goto j
	}
	bC = d & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	if dd <= bC {
		aS = 0
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[1])))
	aS = de
j:
	df = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	o = aC
	i = aS
	h = base.B2i32(df != 1)
	goto L
M:
	if h != 0 {
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	if dh&1 != 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if di != 1 {
		goto f
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	if dj&1 == 0 {
		F = g
		G = e
		H = k
		goto V
	}
f:
	if e == 0 {
		bj = c
		cc = g
		cd = e
		ce = d
		cf = C
		cg = f
		ch = o
		ci = i
		cj = k
		ck = h
		goto aH
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aT != 0 {
		bX = g
		a1 = e
		a2 = C
		a3 = f
		am = o
		an = i
		a4 = aT
		a5 = h
		goto ao
	}
	aj = aT
	goto N
O:
	m.StepsLeft = b - 1
	dl = Fn7534(m, c, g, e)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		q = c
		r = g
		s = e
		t = d
		u = C
		v = f
		w = o
		x = i
		y = aj
		z = h
		A = 2
		goto a
	}
	bD = dl
	goto P
Q:
	bE = 12
	do = *(*int32)(unsafe.Add(a, uint32(i+bE)))
	dp = *(*int32)(unsafe.Add(a, uint32(o+bE)))
	ak = dp
	al = do
	goto R
S:
	m.StepsLeft = b - 1
	Fn7581(m, c, ak, al)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		q = c
		r = ak
		s = al
		t = d
		u = C
		v = f
		w = o
		x = i
		y = aj
		z = h
		A = 3
		goto a
	}
	goto T
W:
	bF = dt
	goto X
Y:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 4) != 0 {
		goto aR
	}
	bG = C
aS:
	T = bG
	goto Z
aR:
	m.StepsLeft = b - 1
	dv = Fn7509(m, F, G, i)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		q = c
		r = F
		s = G
		t = d
		u = C
		v = f
		w = o
		x = i
		y = H
		z = h
		A = 4
		goto a
	}
	bG = dv
	goto aS
aa:
	if f != 0 {
		I = F
		J = G
		D = T
		E = f
		K = o
		L = i
		l = H
		N = h
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(uint32(aU)>>22) & 127
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		aV = dy
		goto k
	}
	bH = base.B2i32(T != 1048576)
	if T != 1048576 {
		aV = bH
		goto k
	}
	ae = c
	af = F
	ag = G
	ap = 0
	aq = aU
	ar = Y
	as = bH
	at = H
	au = h
	av = H
	goto e
k:
	bI = aU & 3145728
	if bI != 0 {
		I = F
		J = G
		D = T
		E = bI
		K = Y
		L = aV
		l = H
		N = h
		goto b
	}
	aD = base.B2i32(Y != 127)
	aE = Y
	aW = aV
	goto ab
ac:
	bJ = dz
	goto ad
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 5) != 0 {
		goto aT
	}
	bK = aE
aU:
	aF = bK
	goto af
aT:
	m.StepsLeft = b - 1
	dB = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		q = c
		r = F
		s = G
		t = d
		u = T
		v = aD
		w = aE
		x = aW
		y = H
		z = h
		A = 5
		goto a
	}
	bK = dB
	goto aU
ag:
	bL = c + 16
	bM = 0
	if aF < bM {
		aX = bM
		goto l
	}
	bN = aF & 16777215
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	if dE <= bN {
		aX = 0
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[1])))
	aX = dF
l:
	dG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dH&32 != 0 {
		goto aV
	}
	bO = bL
aW:
	aG = bO
	aH = aX
	aI = dG
	goto ah
aV:
	dI = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = dI
	goto aW
ai:
	m.StepsLeft = b - 1
	dK = Fn7509(m, aG, aI, aH)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		q = c
		r = F
		s = G
		t = d
		u = T
		v = aG
		w = aH
		x = aI
		y = H
		z = h
		A = 6
		goto a
	}
	aY = dK
	goto aj
ak:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = dN&-3145729 | aY
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	bQ = bP
	goto al
am:
	if d == l {
		Z = c
		aa = I
		W = J
		ao = d
		O = D
		p = E
		ab = K
		ac = L
		P = l
		ad = N
		goto d
	}
	if E == 1048576 {
		Z = c
		aa = I
		W = J
		ao = d
		O = D
		p = E
		ab = K
		ac = L
		P = l
		ad = N
		goto d
	}
	if D == 1048576 {
		Z = c
		aa = I
		W = J
		ao = d
		O = D
		p = E
		ab = K
		ac = L
		P = l
		ad = N
		goto d
	}
	bR = 0
	if l < bR {
		aZ = bR
		goto m
	}
	bS = l & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	if dP <= bS {
		aZ = 0
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bS<<4)+uint32(_consts[1])))
	aZ = dQ
m:
	bT = 0
	if d < bT {
		a0 = bT
		goto n
	}
	bU = d & 16777215
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	if dR <= bU {
		a0 = 0
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bU<<4)+uint32(_consts[1])))
	a0 = dS
n:
	bV = aZ
	bW = a0
	goto an
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[71]))
	dV = *(*int32)(unsafe.Add(a, _consts[9]))
	if dV == am {
		goto aX
	}
	dW = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a6 = dW
aY:
	dX = *(*int32)(unsafe.Add(a, _consts[9]))
	if dX == an {
		goto aZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a7 = dY
a0:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	aJ = dU
	a8 = a7
	a9 = a6
	goto aq
aX:
	a6 = 16968782
	goto aY
aZ:
	a7 = 16968782
	goto a0
ar:
	m.StepsLeft = b - 1
	Fn3962(m, aJ, 16814461, X)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		q = aJ
		r = a8
		s = a1
		t = a9
		u = a2
		v = a3
		w = am
		x = an
		y = a4
		z = a5
		A = 7
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b2 = O
	b3 = ao
	goto aA
av:
	ae = Z
	af = aa
	ag = W
	ap = p
	aq = p
	ar = ab
	as = ac
	at = P
	au = ad
	av = P
	goto e
a1:
	if W != 0 {
		goto a2
	}
	b0 = p
a3:
	b1 = b0
	goto az
aw:
	if p != 1048576 {
		goto a1
	}
	if O == 1048576 {
		goto a4
	}
	bY = ao
a5:
	ae = Z
	af = aa
	ag = W
	ap = O
	aq = p
	ar = ab
	as = ac
	at = P
	au = ad
	av = bY
	goto e
a4:
	bY = P
	goto a5
ax:
	bZ = 2097152
	goto ay
a2:
	b0 = 0
	goto a3
aB:
	m.StepsLeft = b - 1
	d4 = Fn7532(m, ae, af, ag, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		q = ae
		r = af
		s = ag
		t = av
		u = ap
		v = aq
		w = ar
		x = as
		y = at
		z = au
		A = 8
		goto a
	}
	goto aC
aD:
	b4 = 0
	d7 = m.G1
	if d7 == 2 {
		goto a6
	}
	U = ah
	aM = aK
a7:
	ee = m.G1
	if ee == 2 {
		goto a8
	}
	aw = b4
a9:
	el = m.G1
	if el != 0 {
		goto ba
	}
	bh = base.B2i32(U == 0)
bb:
	em = m.G1
	en = m.G1
	if en != 0 {
		goto bc
	}
	if bh != 0 {
		goto g
	}
	if U&3 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b6&2048 != 0 {
		goto g
	}
	b7 = base.B2i32(b6&16415 != 16389)
bd:
	if b7 != 0 {
		goto be
	}
	b8 = 1
bf:
	bi = 0
	eo = m.G1
	if base.B2i32(eo == bi)|base.B2i32(aw == bi) != 0 {
		goto bg
	}
	b9 = bi
bh:
	if b9 != 0 {
		goto bi
	}
bj:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aw == 1) != 0 {
		goto bk
	}
bl:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aw == 2) != 0 {
		goto bm
	}
bn:
	ev = m.G1
	if ev == 0 {
		goto o
	}
g:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aw == 3) != 0 {
		goto bo
	}
bp:
	ey = m.G1
	if ey == 0 {
		goto bq
	}
o:
	eI = m.G1
	if eI == 1 {
		q = ah
		r = ba
		s = bb
		t = aK
		u = aL
		v = bc
		w = bd
		x = be
		y = bf
		z = bg
		A = 9
		goto a
	}
	goto aE
a6:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(b5)))
	ed = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	U = ec
	aM = ed
	goto a7
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aN
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aM
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	goto o
a8:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aw = ek
	goto a9
ba:
	bh = b4
	goto bb
bc:
	b7 = bh
	goto bd
be:
	b8 = em
	goto bf
bg:
	b9 = b8
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn7533(m, U)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aN = 0
		goto c
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	er = Fn3559(m, aM)
	a = m.M
	b = m.StepsLeft
	ca = 1
	es = m.G1
	if es == ca {
		aN = ca
		goto c
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn3565(m, U, aM)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aN = 2
		goto c
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4072(m, U)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aN = 3
		goto c
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eK = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL | eK&-3145729
	goto aG
aI:
	m.G0 = X + 16
	m.StepsLeft = b
	return bj
aK:
	eN = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = eN
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3962(m, bk, 16964856, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		q = bk
		r = cm
		s = cn
		t = co
		u = cp
		v = cq
		w = cr
		x = cs
		y = ct
		z = cu
		A = 10
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, br, bs, bt, bu, bv, z, bw, bx, by, bz, bA, bB, O, P, c int32
	var aA, Q, aB, bC, bD, bE, bF, bG, bH, bI, h, bJ, aC, aD, al, q int32
	var bK, aE, bL, bM, e, bN, bO, aF, aG, R, G, bP, aH, bQ, bR, aI int32
	var bS, aJ, S, bT, aK, aL, bU, bV, T, bW, U, f, bX, bY, V, bZ int32
	var W, b0, b1, aM, am, A, b2, b3, b4, aN, b5, aO, b6, b7, b8, aP int32
	var b9, ca, cb, X, Y, Z, B, cc, cd, ce, d, cf, cg, aQ, aR, H int32
	var C, ch, aS, ci, cj, ck, I, cl, aT, cm, cn, co, cp, cq, aU, cr int32
	var cs, r, aa, ct, cu, cv, cw, cx, cy, cz, J, cA, an, cB, cC, aV int32
	var aW, aX, ao, cD, aY, cE, cF, cG, aZ, cH, cI, cJ, cK, cL, cM, cN int32
	var ab, cO, cP, cQ, cR, cS, cT, a0, cU, cV, cW, cX, cY, a1, cZ, a2 int32
	var c0, a3, a4, a5, a6, ap, c1, a7, c2, c3, t, c4, D, aq, c5, a8 int32
	var g, c6, a9, ar, ba, ac, bb, c7, bc, bd, as, be, at, c8, au, u int32
	var bf, c9, bg, bh, da, bi, bj, db, av, bk, dc, ad, dd, ae, af, ag int32
	var i, de, ah, df, dg, dh, di, ai, E, aj, dj, dk, dl, K, dm, L int32
	var dn, do, dp, bl, aw, ax, dq, ak, dr, ds, dt, bm, v, w, x, s int32
	var y, du, bn, bo, bp, bq, ay, dv, dw, dx, az, dy, dz, dA, j, k int32
	var l, n, o, p, dB, dC, dD, dE, dF, dG, F, dH, dI, dJ int32
	_ = cG
	N = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	O = l0
	P = l1
	c = l2
	aA = N
	Q = N
	aB = N
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	h = N
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	al = aA
	q = aB
n:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto o
	}
	e = O
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	R = P
	G = al
r:
	bP = m.G1
	if G != 0 {
		goto s
	}
	aH = 1
t:
	if aH != 0 {
		goto u
	}
	S = R
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	U = S
	f = Q
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	V = U
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	am = V
	A = G
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	X = e
	Y = am
	Z = A
	B = f
D:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	d = Z
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	H = X
	C = Y
H:
	ch = m.G1
	if H != 0 {
		goto I
	}
	aS = 1
J:
	if aS != 0 {
		goto K
	}
	a1 = H
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	a4 = a1
	a5 = C
N:
	a6 = a4
	ap = a5
O:
	c1 = m.G1
	if c1 == 0 {
		goto P
	}
	ae = a6
	af = ap
	ag = d
	i = B
f:
	de = m.G1
	if de != 0 {
		goto Q
	}
	ah = base.B2i32(uint32(ae) < 4194304)
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	ai = ah
	E = af
	aj = ag
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	K = aj
V:
	dm = m.G1
	if dm != 0 {
		goto W
	}
	L = q + 12
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	dp = m.G1
	if dp == 0 {
		v = L
		w = E
		x = c
		s = K
		y = i
		goto b
	}
	bl = L
	aw = E
	ax = K
aa:
	dq = m.G1
	if dq != 0 {
		goto ab
	}
	ak = q + 12
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	bm = ax
ae:
	v = ak
	w = aw
	x = c
	s = bm
	y = i
b:
	du = m.G1
	if du == 0 {
		goto af
	}
	bn = v
	bo = w
	bp = x
	bq = s
	ay = y
ag:
	dv = m.G1
	if dv == 0 {
		goto ah
	}
	az = bn
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
ak:
	dA = m.G1
	if dA == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	by = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	O = bw
	P = bB
	c = bx
	aA = bz
	Q = by
	aB = bA
	goto j
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = p
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = q
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto l
m:
	aC = m.G0
	aD = aC - 16
	m.G0 = aD
	al = aC
	q = aD
	goto n
o:
	m.StepsLeft = b - 1
	bL = Fn7799(m, O, P, 40960)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		j = O
		k = P
		l = c
		n = al
		o = Q
		p = 0
		goto a
	}
	e = bL
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = 127
	aG = int32(uint32(bO)>>22) & aF
	R = aG
	G = base.B2i32(aG != aF)
	goto r
s:
	aH = bP
	goto t
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto am
	}
	aJ = R
an:
	S = aJ
	goto v
am:
	m.StepsLeft = b - 1
	bR = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bS = m.G1
	if bS == aI {
		j = e
		k = R
		l = c
		n = G
		o = Q
		p = aI
		goto a
	}
	aJ = bR
	goto an
w:
	aK = 0
	if S < aK {
		T = aK
		goto g
	}
	aL = S & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	if bU <= aL {
		T = 0
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[1])))
	T = bV
g:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T+71))))
	U = bW & 1
	f = T
	goto x
y:
	if U != 0 {
		bn = e
		bo = U
		bp = c
		bq = G
		ay = f
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	V = bY
	goto z
A:
	if V == 0 {
		goto ao
	}
	W = c + 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0&32 != 0 {
		goto ap
	}
	aM = W
aq:
	if aM == 0 {
		goto ar
	}
	am = base.B2i32(uint32(e) < 4194304)
	A = W
	goto B
ao:
	v = e
	w = V
	x = c
	s = c
	y = f
	goto b
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = b1
	goto aq
ar:
	v = e
	w = W
	x = c
	s = c
	y = f
	goto b
C:
	if am == 0 {
		goto as
	}
at:
	aN = e & 1048576
	if aN != 0 {
		ae = e
		af = aN
		ag = A
		i = f
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&3145728 == 1048576 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	b6 = base.B2i32(f != aO)
	if f != aO {
		ae = e
		af = b6
		ag = A
		i = f
		goto f
	}
d:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7&32 != 0 {
		goto au
	}
	aP = A
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	X = cb
	Y = b9
	Z = aP
	B = ca
	goto D
as:
	b3 = *(*int32)(unsafe.Add(a, _consts[72]))
	if f == b3 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b4 == 1 {
		goto d
	}
	goto at
au:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = b8
	goto av
E:
	m.StepsLeft = b - 1
	cd = Fn7496(m, X, Z, Y, B)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		j = X
		k = Y
		l = c
		n = Z
		o = B
		p = 2
		goto a
	}
	d = cd
	goto F
G:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = 127
	aR = int32(uint32(cg)>>22) & aQ
	H = base.B2i32(aR != aQ)
	C = aR
	goto H
I:
	aS = ch
	goto J
K:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 3) != 0 {
		goto aw
	}
	I = H
ax:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 4) != 0 {
		goto ay
	}
az:
	cY = m.G1
	if cY == 0 {
		a6 = I
		ap = C
		goto O
	}
	a1 = I
	goto L
aw:
	m.StepsLeft = b - 1
	cj = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = H
		k = C
		l = c
		n = d
		o = B
		p = 3
		goto a
	}
	I = cj
	goto ax
ay:
	aT = 0
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	r = d
	aa = I
aB:
	ct = m.G1
	if ct == 2 {
		goto aC
	}
	J = aT
aD:
	cA = m.G1
	if cA != 0 {
		goto aE
	}
	an = base.B2i32(r == 0)
aF:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto aG
	}
	if an != 0 {
		goto e
	}
	if r&3 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if aV&2048 != 0 {
		goto e
	}
	aW = base.B2i32(aV&16415 != 16389)
aH:
	if aW != 0 {
		goto aI
	}
	aX = 1
aJ:
	ao = 0
	cD = m.G1
	if base.B2i32(cD == ao)|base.B2i32(J == ao) != 0 {
		goto aK
	}
	aY = ao
aL:
	if aY != 0 {
		goto aM
	}
aN:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(J == 1) != 0 {
		goto aO
	}
aP:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(J == 2) != 0 {
		goto aQ
	}
aR:
	cK = m.G1
	if cK == 0 {
		goto h
	}
e:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(J == 3) != 0 {
		goto aS
	}
aT:
	cN = m.G1
	if cN == 0 {
		goto aU
	}
h:
	cX = m.G1
	if cX == 1 {
		j = I
		k = C
		l = c
		n = d
		o = B
		p = 4
		goto a
	}
	goto az
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	r = cr
	aa = cs
	goto aB
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ab
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = r
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aa
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto h
aC:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	J = cz
	goto aD
aE:
	an = aT
	goto aF
aG:
	aW = an
	goto aH
aI:
	aX = cB
	goto aJ
aK:
	aY = aX
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn7533(m, r)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = 0
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	cG = Fn3559(m, aa)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cH = m.G1
	if cH == aZ {
		ab = aZ
		goto c
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3565(m, r, aa)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ab = 2
		goto c
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4072(m, r)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ab = 3
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a2 = C << 22
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = a2 | c0&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	a4 = a3
	a5 = a2
	goto N
P:
	a7 = d + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c2&32 != 0 {
		goto aV
	}
	t = a7
aW:
	c4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = t + c4
	if uint32(t) < uint32(D) {
		goto aX
	}
	a8 = c
	g = t
aY:
	c6 = base.B2i32(uint32(D) <= uint32(g))
	if uint32(D) <= uint32(g) {
		v = c6
		w = ap
		x = a8
		s = d
		y = g
		goto b
	}
	a9 = D - g
	ar = a9 & 3
	if ar != 0 {
		goto aZ
	}
	be = ar
	at = g
a0:
	c8 = base.B2i32(4294967292 < uint32(g-D))
	if 4294967292 < uint32(g-D) {
		v = c8
		w = be
		x = at
		s = d
		y = g
		goto b
	}
	au = g + a9
	u = at
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((bf-65)&255) <= 25 {
		goto a2
	}
a3:
	bg = u + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32((bh-65)&255) <= 25 {
		goto a4
	}
a5:
	bi = u + 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32((bj-65)&255) <= 25 {
		goto a6
	}
a7:
	av = u + 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32((bk-65)&255) <= 25 {
		goto a8
	}
a9:
	ad = u + 4
	dd = base.B2i32(au != ad)
	if au != ad {
		u = ad
		goto a1
	}
	v = dd
	w = av
	x = ad
	s = d
	y = au
	goto b
aV:
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t = c3
	goto aW
aX:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((aq-97)&255) <= 25 {
		goto ba
	}
bb:
	a8 = aq
	g = t + 1
	goto aY
ba:
	c5 = aq - 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c5)
	goto bb
aZ:
	ba = ar
	ac = g
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((bb-65)&255) <= 25 {
		goto bd
	}
be:
	bc = 1
	bd = ac + bc
	as = ba - bc
	if as != 0 {
		ba = as
		ac = bd
		goto bc
	}
	be = as
	at = bd
	goto a0
bd:
	c7 = bb | 32
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(c7)
	goto be
a2:
	c9 = bf | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c9)
	goto a3
a4:
	da = bh | 32
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(da)
	goto a5
a6:
	db = bj | 32
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(db)
	goto a7
a8:
	dc = bk | 32
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(dc)
	goto a9
Q:
	ah = ae
	goto R
S:
	if ah != 0 {
		bl = ah
		aw = af
		ax = ag
		goto aa
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dh = *(*int32)(unsafe.Add(a, _consts[9]))
	di = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = di
	E = dg
	aj = dh
	goto T
U:
	m.StepsLeft = b - 1
	dk = Fn7496(m, ai, 0, E, aj)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = ai
		k = E
		l = c
		n = aj
		o = i
		p = 5
		goto a
	}
	K = dk
	goto V
W:
	L = ai
	goto X
Y:
	m.StepsLeft = b - 1
	Fn7800(m, c, K, L, i)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = L
		k = E
		l = c
		n = K
		o = i
		p = 6
		goto a
	}
	goto Z
ab:
	ak = bl
	goto ac
ad:
	m.StepsLeft = b - 1
	ds = Fn7801(m, c, ak, i)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = ak
		k = aw
		l = c
		n = ax
		o = i
		p = 7
		goto a
	}
	bm = ds
	goto ae
af:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
ah:
	dw = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[71]))
	az = dx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, az, 16816079, q)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = az
		k = bo
		l = bp
		n = bq
		o = ay
		p = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cU, cV, cW, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, o, aK, d, bI, W, aq, bJ, O, H, I, J, K int32
	var L, dc, dd, de, df, dg, dh, di, i, dj, dk, bK, dl, p, c, dm int32
	var dn, X, do, bL, dp, dq, aL, dr, Y, ar, ds, bM, dt, bN, bO, du int32
	var aM, aN, P, dv, Q, dw, dx, dy, dz, dA, Z, dB, dC, dD, dE, dF int32
	var aO, aP, aa, bP, bQ, dG, dH, dI, dJ, dK, dL, dM, aQ, dN, dO, aR int32
	var bR, dP, aS, bS, as, dQ, dR, at, dS, bT, bU, dT, dU, aT, dV, dW int32
	var dX, dY, aU, dZ, d0, bV, d1, bW, d2, bX, bY, bZ, d3, d4, d5, d6 int32
	var d7, d8, ab, d9, ea, eb, b0, b1, ec, ac, ed, b2, au, f, aV, ee int32
	var b3, b4, b5, j, b6, R, N, aW, E, b7, av, aX, aY, ef, b8, b9 int32
	var aZ, aw, ad, a0, eg, eh, ei, F, ej, ca, cb, ek, cc, ax, ay, G int32
	var k, l, el, em, en, n, eo, ae, ep, eq, a1, cd, a2, a3, a4, ce int32
	var cf, az, a5, a6, er, es, et, S, aA, a7, eu, cg, ch, aB, ci, T int32
	var af, U, ag, ev, ew, ah, ai, ex, ey, ez, a8, eA, eB, a9, aj, aC int32
	var ak, aD, V, al, aE, am, an, ao, eC, eD, aF, eE, eF, eG, ap, eH int32
	var cj, eI, eJ, ba, bb, bc, aG, bd, be, aH, eK, ck, cl, bf, cm, cn int32
	var co, cp, cq, bg, bh, bi, bj, bk, bl, bm, aI, bn, bo, bp, eL, bq int32
	var cr, br, bs, cs, ct, eM, cu, cv, cw, cx, cy, cz, bt, cA, cB, cC int32
	var cD, cE, cF, eN, cG, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, eO, eP, aJ, eQ, eR, eS, bH, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, eT, eU, eV, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, eW, eX, eY, eZ, e0, e1, g, e2, e3 int32
	var e4 int32
	h = 0
	cU = m.G1
	if cU == 2 {
		goto f
	}
	o = l0
	aK = l1
	d = l2
	bI = h
	W = h
	aq = h
	bJ = h
	O = h
	H = h
	I = h
	J = h
	K = h
	L = h
g:
	dc = m.G1
	if dc == 2 {
		goto h
	}
	i = h
i:
	dj = m.G1
	if dj == 0 {
		goto j
	}
	p = bI
	c = bJ
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	X = aK
m:
	do = m.G1
	bL = 0
	if base.B2i32(do == bL)|base.B2i32(i == bL) != 0 {
		goto n
	}
	aL = aq
o:
	dr = m.G1
	if dr == 0 {
		cw = o
		cx = X
		cy = p
		cz = W
		bt = aL
		cA = O
		cB = H
		cC = I
		cD = J
		cE = K
		cF = L
		goto p
	}
	Y = X
	ar = aL
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	aN = o
	P = W
s:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ac = aN
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	au = p
	f = ar
	aV = O
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	b3 = au
	b4 = aV
	b5 = I
	j = J
y:
	b6 = ac
	R = Y
	N = b3
	aW = P
	E = b4
	b7 = H
	av = b5
	aX = K
	aY = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto A
	}
	aw = b6
	ad = aW
	a0 = b7
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	F = aw
D:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ax = ad
	ay = a0
	G = av
	k = aX
	l = aY
F:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	n = ax
H:
	eo = m.G1
	if eo != 0 {
		goto I
	}
	ae = base.B2i32(n < 0)
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	az = F
	a5 = R
	a6 = N
L:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	S = az
	aA = a5
	a7 = a6
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	T = a7
	af = n
	U = E
	ag = ae
R:
	ev = m.G1
	if ev == 0 {
		goto S
	}
	ah = S
	ai = aA
T:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	a8 = f
V:
	eA = m.G1
	if eA == 0 {
		goto W
	}
	a9 = ah
	aj = ai
	aC = T
	ak = af
	aD = a8
	V = U
	al = ag
	aE = G
	am = j
	an = k
	ao = l
b:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	aF = a9
Y:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	ap = aD
aa:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
	cm = aF
	cn = aC
	co = ak
	cp = V
	cq = aE
ac:
	bg = cm
	bh = aj
	bi = cn
	bj = co
	bk = ap
	bl = cp
	bm = al
	aI = cq
	bn = am
	bo = an
	bp = ao
c:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	cu = bg
	cv = bi
ae:
	cw = cu
	cx = bh
	cy = cv
	cz = bj
	bt = bk
	cA = bl
	cB = bm
	cC = aI
	cD = bn
	cE = bo
	cF = bp
p:
	eN = m.G1
	if eN == 0 {
		goto af
	}
	cG = cw
	bu = cx
	bv = d
	bw = cy
	bx = cz
	by = bt
	bz = c
	bA = cA
	bB = i
	bC = cB
	bD = cC
	bE = cD
	bF = cE
	bG = cF
ag:
	eO = m.G1
	if eO == 0 {
		goto ah
	}
	aJ = cG
ai:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bB == 7) != 0 {
		goto aj
	}
ak:
	eS = m.G1
	if eS == 0 {
		goto al
	}
	bH = aJ
	cH = bu
	cI = bv
	cJ = bw
	cK = bx
	cL = by
	cM = bz
	cN = bA
	cO = bB
	cP = bC
	cQ = bD
	cR = bE
	cS = bF
	cT = bG
am:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(cO == 8) != 0 {
		goto an
	}
ao:
	eV = m.G1
	if eV == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 52
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	da = *(*int32)(unsafe.Add(a, uint32(e)+48))
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cZ
	aK = db
	d = c0
	bI = c1
	W = c2
	aq = c4
	bJ = c3
	O = c5
	H = c6
	I = c7
	J = c8
	K = c9
	L = da
	goto g
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = D
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = C
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 52
	m.StepsLeft = b
	return 0
h:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	i = di
	goto i
j:
	dk = m.G0
	bK = dk - 16
	m.G0 = bK
	dl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = dl
	c = bK
	goto k
l:
	if p != 0 {
		Y = aK
		ar = aq
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	X = dn
	goto m
n:
	m.StepsLeft = b - 1
	dp = Fn7526(m, X, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = o
		r = X
		s = d
		t = p
		u = W
		v = aq
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = 0
		goto a
	}
	aL = dp
	goto o
r:
	if 2147483628 <= p {
		cG = o
		bu = Y
		bv = d
		bw = p
		bx = W
		by = ar
		bz = c
		bA = O
		bB = i
		bC = H
		bD = I
		bE = J
		bF = K
		bG = L
		goto ag
	}
	bM = o + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bN = 0
	bO = base.B2i32(dt&32 == bN)
	if bO == bN {
		goto aq
	}
	aM = bM
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	aN = bO
	P = aM
	goto s
aq:
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	aM = du
	goto ar
t:
	Q = 0
	dw = m.G1
	if dw == 2 {
		goto as
	}
	aO = Q
	aP = Q
	aa = 18077156
	bP = Q
	bQ = Q
at:
	dG = m.G1
	if dG == 2 {
		goto au
	}
	aQ = Q
av:
	dN = m.G1
	if dN == 0 {
		goto aw
	}
	aS = bP
	bS = Q
	as = bQ
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	at = aO
az:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(aQ == bT) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	aT = at
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aU = as
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aQ == 1) != 0 {
		goto aG
	}
	bW = aa
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = 1
	ec = m.G1
	if ec == b1 {
		q = aN
		r = Y
		s = d
		t = p
		u = P
		v = ar
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = b1
		goto a
	}
	ac = b0
	goto u
as:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aO = dB
	aP = dC
	aa = dD
	bP = dF
	bQ = dE
	goto at
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bZ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aS
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	b0 = 0
	goto d
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aQ = dM
	goto av
aw:
	dO = m.G0
	aR = dO - 16
	m.G0 = aR
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+60))))
	aS = aR
	bS = base.B2i32(dP&2 == 0)
	as = bR
	goto ax
ay:
	if bS != 0 {
		aT = aO
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	at = dR
	goto az
aA:
	bU = 0
	m.StepsLeft = b - 1
	Fn3962(m, at, 16909307, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bX = at
		bY = as
		bZ = bU
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	aU = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	d0 = Fn4440(m, aU, aT, 0, aP, aa, 24)
	a = m.M
	b = m.StepsLeft
	bV = 1
	d1 = m.G1
	if d1 == bV {
		bX = aT
		bY = aU
		bZ = bV
		goto e
	}
	bW = d0
	goto aH
aI:
	m.G0 = aS + 16
	b0 = bW
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	b2 = p + P
	au = base.B2i32(uint32(b2) <= uint32(P))
	f = b2
	aV = 0
	goto w
x:
	if au != 0 {
		a9 = ac
		aj = Y
		aC = au
		ak = P
		aD = f
		V = aV
		al = H
		aE = I
		am = J
		an = K
		ao = L
		goto b
	}
	b3 = 1
	b4 = 0
	b5 = ac + 20
	j = d - -64
	goto y
A:
	b8 = f - aW
	b9 = base.I32_div_u_s(int32(2147483627), N)
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	aZ = N*b8 + 20
aK:
	aw = aZ + 12
	ad = aZ
	a0 = b9
	goto B
aJ:
	aZ = 2147483647
	goto aK
C:
	m.StepsLeft = b - 1
	eh = Fn4561(m, aw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = aw
		r = R
		s = d
		t = N
		u = ad
		v = f
		w = c
		x = E
		y = a0
		z = av
		A = j
		B = aX
		C = aY
		D = 2
		goto a
	}
	F = eh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	ca = F + 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = 12
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = F + cb
	ax = cc + ad
	ay = cc
	G = ca
	k = c + cb
	l = ek
	goto F
G:
	m.StepsLeft = b - 1
	em = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, k, f, ay, ax, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		q = F
		r = R
		s = d
		t = N
		u = ax
		v = f
		w = c
		x = E
		y = ay
		z = G
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	n = em
	goto H
I:
	ae = ay
	goto J
K:
	if base.B2i32(ae == 0)&base.B2i32(n <= E^2147483647) != 0 {
		S = F
		aA = R
		a7 = N
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = eq + 20
	cd = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	if cd != 0 {
		goto aL
	}
	a4 = a1
aM:
	ce = *(*int32)(unsafe.Add(a, _consts[2]))
	cf = base.B2i32(n < 0)
	if n < 0 {
		bH = ce
		cH = cf
		cI = d
		cJ = a4
		cK = n
		cL = f
		cM = c
		cN = E
		cO = i
		cP = ae
		cQ = G
		cR = j
		cS = k
		cT = l
		goto am
	}
	az = ce
	a5 = cf
	a6 = a4
	goto L
aL:
	a2 = cd
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	Fn4584(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		a2 = a3
		goto aN
	}
	a4 = a3
	goto aM
M:
	m.StepsLeft = b - 1
	Fn3962(m, az, 16862166, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		q = az
		r = a5
		s = d
		t = a6
		u = n
		v = f
		w = c
		x = E
		y = ae
		z = G
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = n
	cg = a7 + 1
	ch = n + E
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = base.B2i32(uint32(aB) < uint32(f))
	if uint32(aB) < uint32(f) {
		b6 = S
		R = aA
		N = cg
		aW = aB
		E = ch
		b7 = ci
		av = G
		aX = k
		aY = l
		goto z
	}
	T = cg
	af = aB
	U = ch
	ag = ci
	goto R
S:
	if T != 2 {
		a9 = S
		aj = aA
		aC = T
		ak = af
		aD = f
		V = U
		al = ag
		aE = G
		am = j
		an = k
		ao = l
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = S + 12
	ai = ew
	goto T
U:
	m.StepsLeft = b - 1
	ey = Fn7496(m, ai, ah, U, d)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		q = ah
		r = ai
		s = d
		t = T
		u = af
		v = f
		w = c
		x = U
		y = ag
		z = G
		A = j
		B = k
		C = l
		D = 5
		goto a
	}
	a8 = ey
	goto V
W:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = ah
	bh = ai
	bi = T
	bj = af
	bk = a8
	bl = U
	bm = ag
	aI = eB
	bn = j
	bo = k
	bp = l
	goto c
X:
	eD = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = eD
	goto Y
Z:
	m.StepsLeft = b - 1
	eF = Fn7496(m, aF, 0, V, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = aF
		r = aj
		s = d
		t = aC
		u = ak
		v = aD
		w = c
		x = V
		y = al
		z = aE
		A = am
		B = an
		C = ao
		D = 6
		goto a
	}
	ap = eF
	goto aa
ab:
	cj = ap + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if eI&32 != 0 {
		goto aO
	}
	ba = cj
aP:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	if bc == 0 {
		bg = bc
		bh = aj
		bi = ba
		bj = ak
		bk = ap
		bl = V
		bm = al
		aI = bb
		bn = am
		bo = an
		bp = ao
		goto c
	}
	aG = bc
	bd = ba
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = aG + 4
	aH = *(*int32)(unsafe.Add(a, uint32(be)))
	if aH != 0 {
		goto aR
	}
	ck = 0
aS:
	cl = ck + bd
	bf = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if bf != 0 {
		aG = bf
		bd = cl
		goto aQ
	}
	cm = bf
	cn = cl
	co = aH
	cp = be
	cq = bb
	goto ac
aO:
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ba = eJ
	goto aP
aR:
	if aH != 0 {
		goto aT
	}
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(be)))
	ck = eK
	goto aS
aT:
	base.MemoryCopy(m, bd, aG+12, aH)
	goto aU
ad:
	bq = aI + 20
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	if cr != 0 {
		goto aV
	}
	cs = bq
aW:
	ct = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	eM = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eM
	cv = cs
	goto ae
aV:
	br = cr
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn4584(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		br = bs
		goto aX
	}
	cs = bs
	goto aW
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
ah:
	eP = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = eP
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3962(m, aJ, 16862166, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		q = aJ
		r = bu
		s = bv
		t = bw
		u = bx
		v = by
		w = bz
		x = bA
		y = bC
		z = bD
		A = bE
		B = bF
		C = bG
		D = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn3962(m, bH, 16894422, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		q = bH
		r = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		x = cN
		y = cP
		z = cQ
		A = cR
		B = cS
		C = cT
		D = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b4, b5, b6, b7, b8, h, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, i, d, w, au, E, K, ba, av, bb, S, T, aw, cl int32
	var cm, cn, co, cp, cq, cr, k, cs, ct, bc, U, e, cu, ax, bd, cv int32
	var be, ay, bf, cw, cx, az, L, aA, cy, bg, aB, cz, cA, cB, cC, cD int32
	var bh, cE, cF, F, bi, cG, cH, cI, cJ, cK, cL, cM, aC, cN, bj, V int32
	var bk, cO, W, cP, bl, cQ, cR, aD, cS, N, bm, cT, cU, aE, cV, cW int32
	var bn, cX, bo, cY, bp, bq, br, cZ, c0, c1, c2, c3, c4, bs, c5, c6 int32
	var c7, aF, c8, X, c9, bt, bu, bv, aG, aH, da, bw, bx, aI, aJ, aK int32
	var db, dc, by, bz, B, c, g, x, dd, bA, de, bB, aL, aM, Y, aN int32
	var f, df, Z, dg, bC, dh, bD, di, bE, O, dj, bF, P, v, dk, dl int32
	var dm, dn, bG, bH, aa, do, aO, aP, ab, C, y, G, dp, dq, dr, Q int32
	var ds, ac, dt, du, dv, dw, bI, D, dx, bJ, dy, dz, ad, aQ, dA, dB int32
	var dC, bK, bL, bM, dD, dE, dF, bN, bO, aR, ae, af, dG, bP, aS, H int32
	var I, ag, dH, ah, dI, dJ, dK, dL, bQ, z, dM, ai, dN, dO, dP, dQ int32
	var bR, J, dR, dS, bS, bT, bU, aT, aU, aV, aW, aj, dT, bV, bW, bX int32
	var bY, bZ, dU, b0, ak, al, am, R, an, dV, b1, aX, aY, aZ, a0, dW int32
	var dX, ao, ap, dY, dZ, d0, b2, b3, a1, a2, aq, d1, d2, ar, as, d3 int32
	var d4, d5, a3, a4, a5, at, a6, a7, a8, a9, d6, d7, d8, l, n, o int32
	var p, q, r, s, t, u, d9, ea, eb, ec, ed, ee, j, ef, eg, eh int32
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	i = l0
	d = l1
	w = l2
	au = l3
	E = l4
	K = l5
	ba = A
	av = A
	bb = A
	S = A
	T = A
	aw = A
j:
	cl = m.G1
	if cl == 2 {
		goto k
	}
	k = A
l:
	cs = m.G1
	if cs == 0 {
		goto m
	}
	U = ba
	e = bb
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	az = U
	L = av
	aA = aw
p:
	cy = m.G1
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(k == bg) != 0 {
		goto q
	}
	X = aA
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	bv = az
	aG = L
	aH = X
t:
	da = m.G1
	if da == 0 {
		goto u
	}
	aI = bv
	aJ = aG
	aK = aH
d:
	db = m.G1
	if db != 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	by = dc
	bz = 1
w:
	B = aI
	c = by
	g = aK
	x = bz
e:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	Y = w
	aN = x
	f = T
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	Z = Y
A:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	bE = Z
C:
	O = bE
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	P = B
	v = aN
F:
	dk = m.G1
	if dk == 0 {
		goto G
	}
	ab = i
	C = d
	y = O
	G = P
H:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
	Q = ab
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	ac = Q
L:
	dt = m.G1
	if dt|ac != 0 {
		goto M
	}
	D = c >> 1
N:
	dx = m.G1
	if dx == 0 {
		goto O
	}
	ad = ac
	aQ = v
P:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
R:
	dC = m.G1
	if dC == 0 {
		goto S
	}
	bK = ad
	bL = D
	bM = aQ
T:
	dD = m.G1
	if dD == 0 {
		goto U
	}
	bN = bL
	bO = bM
V:
	aR = bK
	ae = bN
	af = bO
W:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	bP = aR
	aS = ae
	H = y
	I = G
	ag = af
Y:
	dH = m.G1
	if dH != 0 {
		goto Z
	}
	ah = base.B2i32(c&1 == 0)
aa:
	dI = m.G1
	if ah|dI != 0 {
		goto ab
	}
	z = c >> 1
ac:
	dM = m.G1
	if dM != 0 {
		goto ad
	}
	ai = base.B2i32(f&1 == 0)
ae:
	dN = m.G1
	if ai|dN != 0 {
		goto af
	}
	J = f >> 1
ag:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
	bT = ai
	bU = I
ai:
	aT = bT
	aU = z
	aV = H
	aW = bU
	aj = J
aj:
	dT = m.G1
	if dT == 0 {
		goto ak
	}
	bV = aT
	bW = aU
	bX = aV
	bY = aW
	bZ = aj
al:
	dU = m.G1
	if dU != 0 {
		goto am
	}
	b0 = -1
an:
	ak = bV
	al = bW
	am = bX
	R = b0
	an = bZ
b:
	dV = m.G1
	if dV == 0 {
		goto ao
	}
	b1 = ak
	aX = al
	aY = am
	aZ = R
	a0 = an
ap:
	dW = m.G1
	if dW == 0 {
		goto aq
	}
	ao = b1
	ap = aX
ar:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(k == 7) != 0 {
		goto as
	}
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	b2 = ao
	b3 = ap
	a1 = aY
	a2 = aZ
	aq = a0
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	ar = b2
	as = b3
ax:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(k == 8) != 0 {
		goto ay
	}
az:
	d5 = m.G1
	if d5 == 0 {
		goto aA
	}
	a3 = ar
	a4 = as
	a5 = a1
	at = a2
	a6 = aq
	a7 = c
	a8 = f
	a9 = g
f:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(k == 9) != 0 {
		goto aB
	}
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 48
	b8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = b9
	d = ck
	w = ca
	au = cb
	E = cc
	K = cd
	ba = ce
	av = cf
	bb = cg
	S = ch
	T = ci
	aw = cj
	goto j
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = u
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = t
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 48
	m.StepsLeft = b
	return 0
k:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	k = cr
	goto l
m:
	ct = m.G0
	bc = ct - 48
	m.G0 = bc
	U = base.B2i32(d <= 0)
	e = bc
	goto n
o:
	if U != 0 {
		bv = U
		aG = av
		aH = aw
		goto t
	}
	ax = 2
	bd = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ax)%32)+w-4)))
	cv = m.G0
	be = 16
	ay = cv - be
	m.G0 = ay
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bf
	cw = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	cx = Fn8556(m, cw)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + be
	if cx == 0 {
		aI = d
		aJ = bd
		aK = ax
		goto d
	}
	az = d
	L = bd
	aA = ax
	goto p
q:
	aB = 0
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	F = L
	bi = aB
aF:
	cG = m.G1
	if cG == 2 {
		goto aG
	}
	aC = aB
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
	V = bi
	bk = aB
aJ:
	cO = m.G1
	if cO == 0 {
		goto aK
	}
	W = V
aL:
	cP = m.G1
	bl = 0
	if base.B2i32(cP == bl)|base.B2i32(aC == bl) != 0 {
		goto aM
	}
	aD = F
aN:
	cS = m.G1
	if cS == 0 {
		goto aO
	}
	N = aD
	bm = W
aP:
	cT = m.G1
	if cT == 0 {
		goto aQ
	}
	aE = bm
aR:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
	bo = N
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c8 = m.G1
	if c8 == 1 {
		l = i
		n = d
		o = w
		p = az
		q = L
		r = S
		s = T
		t = aA
		u = 0
		goto a
	}
	X = aF
	goto r
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(bh)))
	cF = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	F = cE
	bi = cF
	goto aF
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = br
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bp
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aF = 0
	goto c
aG:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aC = cM
	goto aH
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	V = bj
	bk = bj & 32768
	goto aJ
aK:
	if bk != 0 {
		N = F
		bm = V
		goto aP
	}
	W = int32(uint32(V)>>16) & 15
	goto aL
aM:
	m.StepsLeft = b - 1
	cQ = Fn4714(m, F, W)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bp = F
		bq = W
		br = 0
		goto g
	}
	aD = cQ
	goto aN
aO:
	aF = aD
	goto c
aQ:
	cU = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aE = cU
	goto aR
aS:
	m.StepsLeft = b - 1
	cW = Fn4714(m, N, aE)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cX = m.G1
	if cX == bn {
		bp = N
		bq = aE
		br = bn
		goto g
	}
	bo = cW
	goto aT
aU:
	aF = bo
	goto c
s:
	bt = d - 1
	if bt != 0 {
		aI = bt
		aJ = L
		aK = X
		goto d
	}
	bu = 0
	B = bu
	c = 2
	g = X
	x = bu
	goto e
u:
	bw = 0
	if !(d < bw) {
		bx = 2
		B = bw
		c = bx
		g = bx
		x = 0
		goto e
	}
	a3 = i
	a4 = d
	a5 = w
	at = d
	a6 = aG
	a7 = S
	a8 = T
	a9 = aH
	goto f
v:
	by = S
	bz = aJ
	goto w
x:
	if uint32(B) <= uint32(x) {
		goto aV
	}
	bA = x << 2
	de = *(*int32)(unsafe.Add(a, uint32(bA+w)))
	bB = x + 1
	aL = bA
	aM = de
aW:
	if bB != B {
		a3 = i
		a4 = d
		a5 = w
		at = B
		a6 = aL
		a7 = c
		a8 = aM
		a9 = g
		goto f
	}
	Y = base.B2i32(g == 2)
	aN = aL
	f = aM
	goto y
aV:
	bB = x
	aL = x
	aM = 2
	goto aW
z:
	if Y != 0 {
		O = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	Z = e + 44
	goto A
B:
	bC = 0
	m.StepsLeft = b - 1
	dh = Fn3446(m, g, Z, bC, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	di = m.G1
	if di == bD {
		l = i
		n = d
		o = Z
		p = B
		q = aN
		r = c
		s = f
		t = g
		u = bD
		goto a
	}
	bE = dh
	goto C
E:
	bF = 0
	P = bF
	v = bF
	goto F
G:
	switch d {
	case 0:
		goto aX
	case 1:
	case 2:
		goto aY
	default:
		aT = i
		aU = d
		aV = O
		aW = P
		aj = v
		goto aj
	}
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	dn = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bG = dm + dn<<2
	if bG == 0 {
		aO = P
		aP = -1
		goto h
	}
	bH = bG - 56
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(bH) < uint32(aa) {
		aO = aa
		aP = 0
		goto h
	}
	do = base.I32_div_s(bH-aa, int32(28))
	aO = aa
	aP = do + 1
h:
	ab = e + 40
	C = aP - E
	y = e + 36
	G = aO
	goto H
aY:
	dl = base.B2i32(f != 2)
	if f != 2 {
		bP = i
		aS = dl
		H = O
		I = P
		ag = v
		goto Y
	}
	goto aZ
aX:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	ak = i
	al = d
	am = O
	R = au + E
	an = v
	goto b
I:
	m.StepsLeft = b - 1
	dq = Fn6788(m, c, ab, y, C, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		l = ab
		n = C
		o = y
		p = G
		q = v
		r = c
		s = f
		t = g
		u = 2
		goto a
	}
	Q = dq
	goto J
K:
	switch Q {
	case 0:
	default:
		bK = Q
		bL = C
		bM = v
		goto T
	case 2:
		bV = Q
		bW = C
		bX = y
		bY = G
		bZ = v
		goto al
	}
	ac = base.B2i32(c&1 == 0)
	goto L
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(k == 3) != 0 {
		goto a0
	}
	bI = C
a1:
	D = bI
	goto N
a0:
	m.StepsLeft = b - 1
	dv = Fn5870(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		l = ac
		n = C
		o = y
		p = G
		q = v
		r = c
		s = f
		t = g
		u = 3
		goto a
	}
	bI = dv
	goto a1
O:
	bJ = -1
	dy = base.B2i32(0 <= D)
	if 0 <= D {
		aR = dy
		ae = D
		af = bJ
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = dz
	aQ = bJ
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3962(m, ad, 16966812, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		l = ad
		n = D
		o = y
		p = G
		q = aQ
		r = c
		s = f
		t = g
		u = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = dF
	bO = dE
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(K))) = af
	ak = aR
	al = ae
	am = y
	R = ae + E
	an = af
	goto b
Z:
	ah = bP
	goto aa
ab:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 5) != 0 {
		goto a2
	}
	bQ = aS
a3:
	z = bQ
	goto ac
a2:
	m.StepsLeft = b - 1
	dK = Fn5870(m, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		l = ah
		n = aS
		o = H
		p = I
		q = ag
		r = c
		s = f
		t = g
		u = 5
		goto a
	}
	bQ = dK
	goto a3
ad:
	ai = ah
	goto ae
af:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(k == 6) != 0 {
		goto a4
	}
	bR = ag
a5:
	J = bR
	goto ag
a4:
	m.StepsLeft = b - 1
	dP = Fn5870(m, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		l = ai
		n = z
		o = H
		p = I
		q = ag
		r = c
		s = f
		t = g
		u = 6
		goto a
	}
	bR = dP
	goto a5
ah:
	dS = base.B2i32(z < 0)
	if z < 0 {
		b1 = dS
		aX = z
		aY = H
		aZ = I
		a0 = J
		goto ap
	}
	bS = base.B2i32(J < 0)
	if J < 0 {
		b2 = bS
		b3 = z
		a1 = H
		a2 = I
		aq = J
		goto av
	}
	bT = bS
	bU = z + E
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	ak = aT
	al = aU
	am = aV
	R = aW
	an = aj
	goto b
am:
	b0 = bY
	goto an
ao:
	m.G0 = e + 48
	m.StepsLeft = b
	return R
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aX
	dX = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = dX
	ap = e + 16
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 16966812, ap)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		l = ao
		n = ap
		o = aY
		p = aZ
		q = a0
		r = c
		s = f
		t = g
		u = 7
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aq
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = d2
	as = e + 32
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3962(m, ar, 16966855, as)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		l = ar
		n = as
		o = a1
		p = a2
		q = aq
		r = c
		s = f
		t = g
		u = 8
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn8570(m, at, 0, 2)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		l = a3
		n = a4
		o = a5
		p = at
		q = a6
		r = a7
		s = a8
		t = a9
		u = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9071(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aB, aC, aD, aE, aF, aG, aH, af, aI, aJ, aK, aL, aM, aN, aO int32
	var e, aP, ag, y, d, ah, aQ, ai, aR, z, A, aS, aj, aT, aU, h int32
	var aV, ak, aW, B, C, aX, aY, al, aZ, i, a0, am, a1, D, E, a2 int32
	var a3, a4, j, a5, an, a6, F, G, a7, a8, a9, k, ba, ao, bb, H int32
	var I, bc, bd, be, l, bf, ap, bg, J, K, bh, bi, bj, n, bk, aq int32
	var bl, L, N, bm, bn, bo, o, bp, ar, bq, O, P, br, bs, bt, p int32
	var bu, as, bv, Q, R, bw, bx, by, q, bz, at, bA, S, T, bB, bC int32
	var bD, r, bE, au, bF, U, V, bG, bH, bI, s, bJ, av, bK, W, X int32
	var bL, bM, bN, t, bO, aw, bP, Y, Z, bQ, ax, bR, bS, u, bT, ay int32
	var bU, aa, ab, bV, bW, bX, v, bY, az, bZ, ac, ad, b0, b1, b2, ae int32
	var b3, c, b4, w, b5, b6, f, g, b7, b8, b9, ca, cb, aA, cc, cd int32
	var ce, cf, cg int32
	x = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	af = x
e:
	aI = m.G1
	if aI == 2 {
		goto f
	}
	e = x
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	y = l0
	d = af
	ah = x
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	ai = y
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	A = d
m:
	aS = m.G1
	aj = 0
	if base.B2i32(aS == aj)|base.B2i32(e == aj) != 0 {
		goto n
	}
	h = A
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	ak = h
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	C = ak
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	i = C
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	am = i
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	E = am
y:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	j = E
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	an = j
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	G = an
E:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	k = G
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	ao = k
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	I = ao
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	l = I
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	ap = l
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	K = ap
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	n = K
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	aq = n
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = aq
W:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	o = N
Y:
	bp = m.G1
	if bp == 0 {
		goto Z
	}
	ar = o
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	P = ar
ac:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	p = P
ae:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	as = p
ag:
	bv = m.G1
	if bv == 0 {
		goto ah
	}
	R = as
ai:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	q = R
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
	at = q
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	T = at
ao:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	r = T
aq:
	bE = m.G1
	if bE == 0 {
		goto ar
	}
	au = r
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	V = au
au:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	s = V
aw:
	bJ = m.G1
	if bJ == 0 {
		goto ax
	}
	av = s
ay:
	bK = m.G1
	if bK == 0 {
		goto az
	}
	X = av
aA:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	t = X
aC:
	bO = m.G1
	if bO == 0 {
		goto aD
	}
	aw = t
aE:
	bP = m.G1
	if bP == 0 {
		goto aF
	}
	Z = aw
aG:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 12) != 0 {
		goto aH
	}
	u = Z
aI:
	bT = m.G1
	if bT == 0 {
		goto aJ
	}
	ay = u
aK:
	bU = m.G1
	if bU == 0 {
		goto aL
	}
	ab = ay
aM:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 13) != 0 {
		goto aN
	}
	v = ab
aO:
	bY = m.G1
	if bY == 0 {
		goto aP
	}
	az = v
aQ:
	bZ = m.G1
	if bZ == 0 {
		goto aR
	}
	ad = az
aS:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
	ae = ad
aU:
	b3 = m.G1
	if b3 == 0 {
		goto aV
	}
aW:
	c = ae
a:
	b4 = m.G1
	if b4 == 0 {
		goto aX
	}
	w = c
c:
	b5 = m.G1
	if b5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	af = aH
	goto e
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = g
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aA
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = f
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aA
	m.StepsLeft = b
	return 0
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	e = aO
	goto g
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = ag
	d = 0
	ah = base.B2i32(base.I32_popcnt(ag) != 1)
	goto i
j:
	if ah != 0 {
		w = d
		goto c
	}
	ai = base.I32_ctz(y)
	goto k
l:
	switch ai {
	case 0:
	case 1:
		ak = d
		goto q
	case 2:
		am = d
		goto w
	case 3:
		an = d
		goto C
	case 4:
		ao = d
		goto I
	case 5:
		ap = d
		goto O
	case 6:
		aq = d
		goto U
	default:
		w = d
		goto c
	case 8:
		as = d
		goto ag
	case 9:
		at = d
		goto am
	case 14:
		az = d
		goto aQ
	case 16:
		ar = d
		goto aa
	case 17:
		au = d
		goto as
	case 18:
		av = d
		goto ay
	case 19:
		aw = d
		goto aE
	case 20:
		ay = d
		goto aK
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	if z != 0 {
		c = z
		goto a
	}
	A = z
	goto m
n:
	m.StepsLeft = b - 1
	aT = Fn7908(m, 16876161, 4)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		f = A
		g = 0
		goto b
	}
	h = aT
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[73])) = h
	c = h
	goto a
r:
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	if B != 0 {
		c = B
		goto a
	}
	C = B
	goto s
t:
	m.StepsLeft = b - 1
	aY = Fn7908(m, 16803740, 5)
	a = m.M
	b = m.StepsLeft
	al = 1
	aZ = m.G1
	if aZ == al {
		f = C
		g = al
		goto b
	}
	i = aY
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[74])) = i
	c = i
	goto a
x:
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	if D != 0 {
		c = D
		goto a
	}
	E = D
	goto y
z:
	m.StepsLeft = b - 1
	a3 = Fn7908(m, 16892618, 3)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		f = E
		g = 2
		goto b
	}
	j = a3
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[75])) = j
	c = j
	goto a
D:
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	if F != 0 {
		c = F
		goto a
	}
	G = F
	goto E
F:
	m.StepsLeft = b - 1
	a8 = Fn7908(m, 16849300, 4)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = G
		g = 3
		goto b
	}
	k = a8
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	c = k
	goto a
J:
	H = *(*int32)(unsafe.Add(a, _consts[77]))
	if H != 0 {
		c = H
		goto a
	}
	I = H
	goto K
L:
	m.StepsLeft = b - 1
	bd = Fn7908(m, 16837137, 6)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = I
		g = 4
		goto b
	}
	l = bd
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[77])) = l
	c = l
	goto a
P:
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	if J != 0 {
		c = J
		goto a
	}
	K = J
	goto Q
R:
	m.StepsLeft = b - 1
	bi = Fn7908(m, 16849175, 6)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = K
		g = 5
		goto b
	}
	n = bi
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[78])) = n
	c = n
	goto a
V:
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	if L != 0 {
		c = L
		goto a
	}
	N = L
	goto W
X:
	m.StepsLeft = b - 1
	bn = Fn7908(m, 16837066, 8)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = N
		g = 6
		goto b
	}
	o = bn
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[79])) = o
	c = o
	goto a
ab:
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	if O != 0 {
		c = O
		goto a
	}
	P = O
	goto ac
ad:
	m.StepsLeft = b - 1
	bs = Fn7908(m, 16872342, 5)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = P
		g = 7
		goto b
	}
	p = bs
	goto ae
af:
	*(*int32)(unsafe.Add(a, _consts[80])) = p
	c = p
	goto a
ah:
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	if Q != 0 {
		c = Q
		goto a
	}
	R = Q
	goto ai
aj:
	m.StepsLeft = b - 1
	bx = Fn7908(m, 16849182, 6)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		f = R
		g = 8
		goto b
	}
	q = bx
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[81])) = q
	c = q
	goto a
an:
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	if S != 0 {
		c = S
		goto a
	}
	T = S
	goto ao
ap:
	m.StepsLeft = b - 1
	bC = Fn7908(m, 16837075, 8)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		f = T
		g = 9
		goto b
	}
	r = bC
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[82])) = r
	c = r
	goto a
at:
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	if U != 0 {
		c = U
		goto a
	}
	V = U
	goto au
av:
	m.StepsLeft = b - 1
	bH = Fn7908(m, 16844478, 12)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		f = V
		g = 10
		goto b
	}
	s = bH
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[83])) = s
	c = s
	goto a
az:
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	if W != 0 {
		c = W
		goto a
	}
	X = W
	goto aA
aB:
	m.StepsLeft = b - 1
	bM = Fn7908(m, 16892438, 10)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = X
		g = 11
		goto b
	}
	t = bM
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[84])) = t
	c = t
	goto a
aF:
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	if Y != 0 {
		c = Y
		goto a
	}
	Z = Y
	goto aG
aH:
	ax = 12
	m.StepsLeft = b - 1
	bR = Fn7908(m, 16857279, ax)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ax
		goto b
	}
	u = bR
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[85])) = u
	c = u
	goto a
aL:
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	if aa != 0 {
		c = aa
		goto a
	}
	ab = aa
	goto aM
aN:
	m.StepsLeft = b - 1
	bW = Fn7908(m, 16900330, 15)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = ab
		g = 13
		goto b
	}
	v = bW
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[86])) = v
	c = v
	goto a
aR:
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	if ac != 0 {
		c = ac
		goto a
	}
	ad = ac
	goto aS
aT:
	m.StepsLeft = b - 1
	b1 = Fn7908(m, 16867409, 6)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = ad
		g = 14
		goto b
	}
	ae = b1
	goto aU
aV:
	*(*int32)(unsafe.Add(a, _consts[87])) = ae
	goto aW
aX:
	if c&1 == 0 {
		w = c
		goto c
	}
	m.StepsLeft = b
	return c<<8 | 14
aY:
	m.StepsLeft = b - 1
	b6 = Fn7914(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return b6
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, bK, bL, bM, bN, bO, g, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, d, k, b, aZ, a0, ax, R, S, T, U, V, W int32
	var X, b2, b3, b4, b5, b6, b7, b8, l, b9, a1, a2, c, ay, ca, a3 int32
	var a4, cb, cc, J, cd, Y, ce, cf, cg, Z, aa, ab, ac, ch, a5, ci int32
	var a6, a7, a8, a9, cj, ck, az, ba, cl, bb, bc, cm, bd, cn, ad, ae int32
	var af, ag, ah, o, p, q, r, co, cp, cq, f, cr, be, bf, cs, bg int32
	var aA, n, K, s, ct, bh, cu, cv, cw, cx, t, cy, aB, bi, bj, cz int32
	var bk, bl, bm, bn, cA, Q, L, ai, aC, cB, bo, cC, aj, ak, cD, cE int32
	var cF, bp, cG, bq, cH, cI, al, am, an, ao, cJ, aD, cK, cL, cM, cN int32
	var cO, N, cP, cQ, cR, cS, cT, cU, ap, aE, aF, aG, aH, br, cV, cW int32
	var cX, cY, cZ, c0, c1, bs, c2, bt, u, bu, c3, c4, aI, bv, bw, aq int32
	var c5, bx, c6, c7, by, v, c8, c9, da, db, dc, dd, de, df, O, dg int32
	var dh, di, bz, dj, bA, aJ, aK, aL, aM, dk, dl, ar, as, at, dm, bB int32
	var dn, do, dp, dq, dr, au, ds, dt, du, dv, av, aN, aO, aP, dw, dx int32
	var dy, dz, dA, dB, dC, dD, bC, dE, dF, bD, dG, dH, dI, dJ, dK, dL int32
	var dM, aw, dN, dO, dP, bE, dQ, aQ, dR, aR, aS, aT, aU, aV, aW, aX int32
	var dS, bF, dT, dU, dV, dW, dX, dY, dZ, bG, d0, d1, d2, d3, d4, d5 int32
	var d6, bH, d7, d8, P, aY, d9, bI, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bJ, ei, ej, ek, el, em, en, eo, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, ep, eq, er, es, et, eu, h, ev, ew, ex int32
	var i, ey, ez, eA, eB, eC, eD int64
	_ = ea
	j = 0
	bK = m.G1
	if bK == 2 {
		goto g
	}
	d = l0
	k = l1
	b = l2
	aZ = j
	a0 = j
	ax = j
	R = j
	S = j
	T = j
	U = j
	V = j
	W = j
	X = j
h:
	b2 = m.G1
	if b2 == 2 {
		goto i
	}
	l = j
j:
	b9 = m.G1
	if b9 == 0 {
		goto k
	}
	c = aZ
	ay = a0
l:
	ca = m.G1
	a3 = 0
	if base.B2i32(ca == a3)|base.B2i32(l == a3) != 0 {
		goto m
	}
	J = ax
n:
	cd = m.G1
	if cd != 0 {
		goto o
	}
	Y = base.B2i32(J == 0)
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	Z = Y
	aa = J
	ab = R
	ac = S
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a6 = Z
	a7 = aa
	a8 = ab
	a9 = ac
u:
	cj = m.G1
	if cj == 0 {
		goto v
	}
	ad = a6
	ae = a7
	af = a8
	ag = a9
	ah = T
	o = U
	p = V
	q = W
	r = X
w:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	f = ae
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	aA = ad
	n = af
	K = ag
	s = ah
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	Q = k
	L = aA
	ai = n
	aC = K
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	aj = ai
	ak = aC
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	al = Q
	am = aj
	an = ak
	ao = s
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
	bA = al
K:
	aJ = am
	aK = an
	aL = ao
	aM = bA
L:
	dk = m.G1
	if dk == 0 {
		goto M
	}
	ar = d
	as = aM
	at = b
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
	aQ = ar
P:
	dR = m.G1
	if dR == 0 {
		goto Q
	}
	aR = aQ
	aS = as
	aT = at
	aU = L
	aV = aJ
	aW = aK
	aX = aL
c:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 6) != 0 {
		goto R
	}
S:
	eo = m.G1
	if eo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 52
	bO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bP
	k = b1
	b = bQ
	aZ = bR
	a0 = bS
	ax = bT
	R = bU
	S = bV
	T = bW
	U = bX
	V = bY
	W = bZ
	X = b0
	goto h
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = I
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = H
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 52
	m.StepsLeft = e
	return 0
i:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto j
k:
	a1 = m.G0
	a2 = a1 - 112
	m.G0 = a2
	c = a2
	ay = a1
	goto l
m:
	a4 = 1
	m.StepsLeft = e - 1
	cb = Fn9430(m, d, k, a4)
	a = m.M
	e = m.StepsLeft
	cc = m.G1
	if cc == a4 {
		w = d
		x = k
		y = b
		z = ay
		A = ax
		B = R
		C = S
		D = T
		E = U
		F = V
		G = W
		H = X
		I = 0
		goto a
	}
	J = cb
	goto n
o:
	Y = ay
	goto p
q:
	if Y != 0 {
		a6 = Y
		a7 = J
		a8 = R
		a9 = S
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(J+12)))
	Z = d + 4
	aa = cg
	ab = d + 276
	ac = cf
	goto r
s:
	m.StepsLeft = e - 1
	Fn9195(m, Z, ab, ac, aa, 295)
	a = m.M
	e = m.StepsLeft
	a5 = 1
	ci = m.G1
	if ci == a5 {
		w = d
		x = k
		y = b
		z = Z
		A = aa
		B = ab
		C = ac
		D = T
		E = U
		F = V
		G = W
		H = X
		I = a5
		goto a
	}
	goto t
v:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ck == 134 {
		goto U
	}
	az = 0
V:
	ba = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ba != 0 {
		goto W
	}
X:
	bb = az | 256
Y:
	bc = d + 28
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cm + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = i
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	ad = bd
	ae = bb
	af = cn
	ag = c + 56
	ah = c + 48
	o = c + 40
	p = c + 32
	q = c + 24
	r = c + 16
	goto w
U:
	az = 32
	goto V
W:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if cl != 12 {
		bb = az
		goto Y
	}
	goto X
x:
	m.StepsLeft = e - 1
	cp = Fn9235(m, af, ad, ae, ag, ah, o, p, q, r)
	a = m.M
	e = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		w = d
		x = k
		y = b
		z = ad
		A = ae
		B = af
		C = ag
		D = ah
		E = o
		F = p
		G = q
		H = r
		I = 2
		goto a
	}
	f = cp
	goto y
z:
	be = 8
	bf = *(*int32)(unsafe.Add(a, uint32(k+be)))
	*(*int32)(unsafe.Add(a, uint32(f+be))) = bf
	cs = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aA = base.B2i32(bg == 0)
	n = cs
	K = bg
	s = bf
	goto A
B:
	if aA == 0 {
		goto Z
	}
	if n != 0 {
		goto aa
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cx == 0 {
		goto ab
	}
	t = b + 16
b:
	if t == 0 {
		aR = d
		aS = k
		aT = b
		aU = t
		aV = n
		aW = K
		aX = s
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bi = t
	bj = cy
ac:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = k
	cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bk
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bj + (cz - s)
	bl = b + 28
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(f+36))) = n - bk + bm
	ey = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = ey
	bn = b + 8
	cA = *(*int32)(unsafe.Add(a, uint32(bn)))
	Q = bn
	L = bl
	ai = cA
	aC = bm
	goto C
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aB == 0 {
		aR = d
		aS = k
		aT = b
		aU = b
		aV = n
		aW = aB
		aX = s
		goto c
	}
	bi = b
	bj = aB
	goto ac
Z:
	if n != 0 {
		goto ad
	}
ae:
	t = K + 8
	goto b
ad:
	bh = b + 28
	cu = *(*int32)(unsafe.Add(a, uint32(bh)))
	cv = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(cv+cw) < uint32(cu+n) {
		t = bh
		goto b
	}
	goto ae
aa:
	t = b + 28
	goto b
D:
	bo = 0
	if ai == bo {
		aJ = ai
		aK = aC
		aL = s
		aM = bo
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = d + 156
	ak = cC
	goto E
F:
	m.StepsLeft = e - 1
	Fn9225(m, aj, ak, Q)
	a = m.M
	e = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		w = d
		x = Q
		y = b
		z = L
		A = f
		B = aj
		C = ak
		D = s
		E = o
		F = p
		G = q
		H = r
		I = 3
		goto a
	}
	goto G
H:
	bp = d + 28
	cG = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = cG + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	ez = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = eA
	al = c + 8
	am = bq
	an = cH
	ao = cI
	goto I
J:
	aD = 0
	cK = m.G1
	if cK == 2 {
		goto af
	}
	ap = ao
	aE = am
	aF = an
	aG = al
	aH = c
	br = aD
ag:
	cV = m.G1
	if cV == 2 {
		goto ah
	}
	bs = aD
ai:
	c2 = m.G1
	if c2 == 0 {
		goto aj
	}
	u = br
	bu = aD
ak:
	c3 = m.G1
	if c3 == 0 {
		goto al
	}
am:
	c5 = m.G1
	bx = 0
	if base.B2i32(c5 == bx)|base.B2i32(bs == bx) != 0 {
		goto an
	}
	by = u
ao:
	v = by
ap:
	c8 = m.G1
	if c8 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dj = m.G1
	if dj == 1 {
		w = d
		x = al
		y = b
		z = L
		A = f
		B = am
		C = an
		D = ao
		E = o
		F = p
		G = q
		H = r
		I = 4
		goto a
	}
	bA = bz
	goto K
af:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ap = cP
	aE = cU
	aF = cQ
	aG = cR
	aH = cS
	br = cT
	goto ag
ar:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = u
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bz = 0
	goto d
ah:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bs = c1
	goto ai
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	u = bt
	bu = base.B2i32(bt == 0)
	goto ak
al:
	if bu != 0 {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bv = c4 - aI
	bw = u + aI
	aq = (-12 - bw) & 3
	if uint32(bv) < uint32(aq) {
		goto e
	}
	if !(uint32(bv-aq) < 24) {
		*(*int32)(unsafe.Add(a, uint32(u+8))) = aq + aI + 24
		v = aq + (bw + 12)
		goto ap
	}
e:
	goto am
an:
	m.StepsLeft = e - 1
	c6 = Fn9150(m, ap, 24, 4)
	a = m.M
	e = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto ar
	}
	by = c6
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aE
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(aF)
	c9 = 5
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(c9)
	eB = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eC
	bz = v
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(f+48))) = aM
	eD = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(f+52))) = eD
	dl = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(f+68))) = dl
	ar = d + 364
	as = f + 28
	at = d + 4
	goto N
O:
	bB = 2
	dn = m.G1
	if dn == bB {
		goto as
	}
	av = at
	aN = ar
	aO = 16912419
	aP = bB
at:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto au
	}
	bC = 0
av:
	if base.B2i32(dw == 0)|base.B2i32(bC == 0) != 0 {
		goto aw
	}
	bD = av
ax:
	dG = m.G1
	if dG == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dQ = m.G1
	if dQ == 1 {
		w = ar
		x = as
		y = at
		z = L
		A = f
		B = aJ
		C = aK
		D = aL
		E = o
		F = p
		G = q
		H = r
		I = 5
		goto a
	}
	aQ = bE
	goto P
as:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	dt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	du = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = ds
	aN = dt
	aO = du
	aP = dv
	goto at
az:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = aP
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	bE = 0
	goto f
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bC = dD
	goto av
aw:
	m.StepsLeft = e - 1
	dE = Fn9189(m, av, aN, aO, aP, 2)
	a = m.M
	e = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto az
	}
	bD = dE
	goto ax
ay:
	bE = bD
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ
	m.G0 = c + 112
	m.StepsLeft = e
	return f
R:
	bF = 0
	dT = m.G1
	if dT == 2 {
		goto aA
	}
	bG = bF
aB:
	d0 = m.G1
	if d0 == 2 {
		goto aC
	}
	bH = bF
aD:
	d7 = m.G1
	if d7 == 0 {
		goto aE
	}
	aY = bG
aF:
	d9 = m.G1
	bI = 0
	if base.B2i32(d9 == bI)|base.B2i32(bH == bI) != 0 {
		goto aG
	}
aH:
	ec = m.G1
	if ec == 0 {
		goto aI
	}
aJ:
	en = m.G1
	if en == 1 {
		w = aR
		x = aS
		y = aT
		z = aU
		A = f
		B = aV
		C = aW
		D = aX
		E = o
		F = p
		G = q
		H = r
		I = 6
		goto a
	}
	goto S
aA:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bG = dZ
	goto aB
aK:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bJ
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aY
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bJ
	goto aJ
aC:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bH = d6
	goto aD
aE:
	d8 = m.G0
	P = d8 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 3046
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16868756
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(P))) = 16981211
	aY = P
	goto aF
aG:
	m.StepsLeft = e - 1
	ea = Fn9792(m, 18700336, 17010044, aY)
	a = m.M
	e = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var c, g, d, e, ae, af, ag, q, r, bd, be, bf, bg, bh, bi, bj int32
	var s, bk, bl, ah, t, b, bm, u, bn, v, w, bo, ai, bp, bq, aj int32
	var ak, br, al, am, an, bs, bt, bu, bv, ao, ap, aq, bw, ar, bx, by int32
	var x, H, bz, bA, as, bB, bC, at, bD, au, I, bE, av, bF, aw, ax int32
	var bG, bH, ay, bI, az, J, aA, aB, y, z, A, B, C, K, D, E int32
	var bJ, bK, bL, bM, bN, bO, l, bP, bQ, bR, bS, bT, bU, bV, bW, F int32
	var aC, L, N, O, P, Q, R, bX, bY, bZ, b0, b1, b2, b3, aD, b4 int32
	var aE, o, aF, b5, b6, S, aG, aH, G, b7, aI, b8, b9, aJ, j, ca int32
	var cb, cc, cd, ce, cf, cg, ch, n, ci, cj, ck, aK, aL, cl, T, cm int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, cn, aU, co, cp, cq, cr, cs, ct int32
	var cu, aV, cv, cw, cx, cy, cz, cA, cB, aW, cC, cD, p, U, cE, aX int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, aY, cN, cO, cP, cQ, cR, cS, cT int32
	var V, W, X, Y, Z, aa, ab, ac, ad, cU, cV, cW, cX, cY, cZ, k int32
	var c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da int64
	_ = cF
	h = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	c = l0
	g = l1
	d = l2
	e = l3
	ae = h
	af = h
	ag = h
	q = h
	r = h
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = h
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	t = ae
	b = af
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	v = t
	w = ag
n:
	bo = m.G1
	ai = 0
	if base.B2i32(bo == ai)|base.B2i32(s == ai) != 0 {
		goto o
	}
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	y = c
	z = g
	A = d
	B = e
	C = v
	K = w
	D = q
	E = r
r:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	T = y
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	aM = T
	aN = z
	aO = A
	aP = B
	aQ = C
	aR = K
	aS = D
	aT = E
v:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	cT = m.G1
	if cT == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = a4
	g = bc
	d = a5
	e = a6
	ae = a7
	af = a8
	ag = a9
	q = ba
	r = bb
	goto h
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ad
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ac
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 36
	m.StepsLeft = f
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	ah = bl + -64
	m.G0 = ah
	t = base.B2i32(e == 0)
	b = ah
	goto l
m:
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto b
	}
	if u == 37 {
		goto b
	}
	if u != 155 {
		aM = c
		aN = g
		aO = d
		aP = e
		aQ = t
		aR = u
		aS = q
		aT = r
		goto v
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	v = c + 156
	w = bn
	goto n
o:
	m.StepsLeft = f - 1
	Fn9225(m, v, w, d)
	a = m.M
	f = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		V = c
		W = g
		X = d
		Y = e
		Z = v
		aa = w
		ab = q
		ac = r
		ad = 0
		goto a
	}
	goto p
q:
	if g == 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+4)))
	al = *(*int32)(unsafe.Add(a, uint32(c+172)))
	am = br - al
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an != 0 {
		ao = an
		ap = am
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g+8)))
	x = am
	H = bs - al
d:
	if e != 0 {
		goto A
	}
	as = H
B:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	at = c + 28
	bD = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bD + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as - x
	I = 0
	if g != 0 {
		goto C
	}
	aw = I
	ax = I
D:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	if e != 0 {
		goto E
	}
	az = 0
	J = I
F:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	c4 = *(*int64)(unsafe.Add(a, uint32(d)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c4
	aA = 2
	if bC&1 != 0 {
		goto G
	}
	aB = aA
H:
	y = bB<<(uint(aA)%32)&252 | aB
	z = b + 32
	A = b + 24
	B = b + 16
	C = b + 8
	K = J
	D = au
	E = bG
	goto r
c:
	aq = 4
	bw = *(*int32)(unsafe.Add(a, uint32(d+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(bw+ao<<2-aq)))
	bx = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	by = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	x = ap
	H = bx + by
	goto d
I:
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	ao = aj
	ap = bv
	goto c
z:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto I
	}
	ak = 0
	x = ak
	H = ak
	goto d
A:
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(c+172)))
	as = bz - bA
	goto B
C:
	bE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aw = bE - av
	ax = av - bF
	goto D
E:
	bH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+172)))
	az = bH - ay
	J = ay - bI
	goto F
G:
	aB = 0
	goto H
s:
	bK = m.G1
	if bK == 2 {
		goto J
	}
	F = E
	aC = h
	L = D
	N = y
	O = z
	P = A
	Q = B
	R = C
K:
	bX = m.G1
	if bX == 2 {
		goto L
	}
	aD = h
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	o = aC
	aF = h
O:
	b5 = m.G1
	if b5 == 0 {
		goto P
	}
Q:
	b7 = m.G1
	aI = 0
	if base.B2i32(b7 == aI)|base.B2i32(aD == aI) != 0 {
		goto R
	}
	aJ = o
S:
	j = aJ
T:
	ca = m.G1
	if ca == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cl = m.G1
	if cl == aL {
		V = y
		W = z
		X = A
		Y = B
		Z = C
		aa = K
		ab = D
		ac = E
		ad = aL
		goto a
	}
	T = aK
	goto t
J:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = bP
	aC = bV
	L = bW
	N = bQ
	O = bR
	P = bS
	Q = bT
	R = bU
	goto K
V:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 32
	aK = 0
	goto e
L:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aD = b3
	goto M
N:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto O
P:
	if aF != 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	S = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = b6 - S
	aH = o + S
	G = (-12 - aH) & 3
	if uint32(aG) < uint32(G) {
		goto f
	}
	if !(uint32(aG-G) < 40) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = G + S + 40
		j = G + (aH + 12)
		goto T
	}
f:
	goto Q
R:
	m.StepsLeft = f - 1
	b8 = Fn9150(m, F, 40, 4)
	a = m.M
	f = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto V
	}
	aJ = b8
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = L
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(N)
	cb = 6
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cb)
	c7 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = da
	aK = j
	goto e
u:
	m.G0 = b - -64
	m.StepsLeft = f
	return T
w:
	aU = 0
	co = m.G1
	if co == 2 {
		goto W
	}
	aV = aU
X:
	cv = m.G1
	if cv == 2 {
		goto Y
	}
	aW = aU
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	U = aV
ab:
	cE = m.G1
	aX = 0
	if base.B2i32(cE == aX)|base.B2i32(aW == aX) != 0 {
		goto ac
	}
ad:
	cH = m.G1
	if cH == 0 {
		goto ae
	}
af:
	cS = m.G1
	if cS == 1 {
		V = aM
		W = aN
		X = aO
		Y = aP
		Z = aQ
		aa = aR
		ab = aS
		ac = aT
		ad = 2
		goto a
	}
	goto x
W:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aV = cu
	goto X
ag:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aY
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = U
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aY
	goto af
Y:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aW = cB
	goto Z
aa:
	cD = m.G0
	p = cD - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2581
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16868802
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(p))) = 16950501
	U = p
	goto ab
ac:
	m.StepsLeft = f - 1
	cF = Fn9792(m, 18700336, 17010044, U)
	a = m.M
	f = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ba, bb, bc, bd, be, u, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var q, E, y, F, aF, an, ao, aG, ap, bo, bp, bq, br, bs, bt, bu int32
	var g, bv, aH, Y, t, bw, aI, z, r, aJ, aK, bx, aL, A, N, by int32
	var aq, aM, Z, bz, aN, bA, bB, G, bC, aO, aP, aQ, aR, ar, O, bD int32
	var aS, aT, as, at, au, av, bE, aU, bF, bG, P, Q, R, f, c, aV int32
	var aw, aW, s, bH, aX, S, d, bI, ax, aa, ab, bJ, bK, bL, ac, bM int32
	var aY, ay, az, T, bN, bO, bP, aZ, ad, bQ, ae, bR, H, bS, bT, bU int32
	var e, bV, a0, bW, bX, bY, bZ, b0, b1, h, b2, b3, I, a1, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, U, a2, cd, ce, cf, cg, ch, ci, a3 int32
	var aA, cj, ck, cl, a4, a5, V, cm, cn, af, co, cp, cq, ag, a6, aB int32
	var ah, cr, cs, ct, J, ai, v, K, cu, cv, a7, a8, cw, cx, cy, cz int32
	var aC, cA, a9, aj, ak, L, W, cB, cC, cD, aD, al, X, am, cE, cF int32
	var w, B, C, cG, aE, cH, i, j, k, l, n, o, p, cI, cJ, cK int32
	var cL, cM, cN, x, cO, cP, cQ int32
	D = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	q = l0
	E = l1
	y = l2
	F = l3
	aF = D
	an = D
	ao = D
	aG = D
	ap = D
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	g = D
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Y = aF
	t = aG
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	aI = Y
	z = ao
n:
	r = aI
	aJ = an
	aK = ap
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = m.G1
	if bx == 0 {
		goto p
	}
	A = aJ
	N = aK
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	Z = A
s:
	bz = m.G1
	aN = 0
	if base.B2i32(bz == aN)|base.B2i32(g == aN) != 0 {
		goto t
	}
	G = Z
u:
	bC = m.G1
	if bC != 0 {
		goto v
	}
	aO = base.B2i32(G == 0)
	if G == 0 {
		P = r
		Q = G
		R = z
		f = aO
		goto c
	}
	aP = aO
	aQ = r + G
w:
	aR = G
	ar = aP
	O = aQ
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	aT = aR
z:
	as = O
	at = aT
	au = z
	av = ar
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	P = as
	Q = at
	R = au
	f = av
c:
	c = y
	aV = F
	aw = P
	aW = Q
	s = R
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = m.G1
	if bH == 0 {
		goto F
	}
	S = aV
	d = aW
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	aa = S
	ab = aw
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ac = ab
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	az = aa
	T = ac
M:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bP = m.G1
	if bP == 0 {
		w = T
		B = d
		C = s
		goto b
	}
	aZ = az
	ad = T
P:
	bQ = m.G1
	if bQ != 0 {
		goto Q
	}
	ae = base.B2i32(0 <= base.I32_extend8_s(d))
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	H = ae
T:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	e = ad
V:
	bV = m.G1
	if e != 0 {
		goto W
	}
	a0 = 1
X:
	if a0 != 0 {
		goto Y
	}
Z:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	h = s
ab:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto ac
	}
	I = base.B2i32(h < 65536)
ad:
	if I != 0 {
		goto ae
	}
	a1 = 1
af:
	if a1 != 0 {
		goto ag
	}
ah:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto ai
	}
	U = base.B2i32(h < 0)
aj:
	if U != 0 {
		goto ak
	}
	a2 = 1
al:
	if a2 != 0 {
		goto am
	}
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	aA = U
ap:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 12) != 0 {
		goto aq
	}
ar:
	cl = m.G1
	if cl != 0 {
		goto as
	}
	a4 = 0
at:
	a5 = aA
	V = a4
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = m.G1
	if cm == 0 {
		goto av
	}
	af = a5
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 13) != 0 {
		goto ax
	}
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	aB = af
	ah = V
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 14) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		w = e
		B = ah
		C = h
		goto b
	}
	J = aB
	ai = e
	v = ah
	K = h
aD:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto aE
	}
	a7 = base.B2i32(v != 47)
aF:
	if a7 != 0 {
		goto aG
	}
	a8 = 1
aH:
	if a8 != 0 {
		goto aI
	}
aJ:
	cz = m.G1
	if cz == 0 {
		goto aK
	}
	a9 = ai
aL:
	aj = J
	ak = a9
	L = v
	W = K
d:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 16) != 0 {
		goto aM
	}
aN:
	cD = m.G1
	if cD == 0 {
		goto aO
	}
	aD = aj
	al = ak
	X = L
	am = W
e:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 17) != 0 {
		goto aP
	}
aQ:
	w = al
	B = X
	C = am
b:
	cG = m.G1
	if cG == 0 {
		goto aR
	}
f:
	m.StepsLeft = a
	return
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	*(*int32)(unsafe.Add(b, uint32(bb))) = bd - 36
	be = m.G2
	u = *(*int32)(unsafe.Add(b, uint32(be)))
	bf = *(*int32)(unsafe.Add(b, uint32(u)))
	bg = *(*int32)(unsafe.Add(b, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(b, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(b, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(b, uint32(u)+20))
	bk = *(*int32)(unsafe.Add(b, uint32(u)+24))
	bl = *(*int32)(unsafe.Add(b, uint32(u)+28))
	bm = *(*int32)(unsafe.Add(b, uint32(u)+32))
	bn = *(*int32)(unsafe.Add(b, uint32(u)+4))
	q = bf
	E = bn
	y = bg
	F = bh
	aF = bi
	an = bj
	ao = bl
	aG = bk
	ap = bm
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(b, uint32(cI)))
	*(*int32)(unsafe.Add(b, uint32(cJ))) = p
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(b, uint32(cL)))
	*(*int32)(unsafe.Add(b, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(b, uint32(cN)))
	*(*int32)(unsafe.Add(b, uint32(x))) = q
	*(*int32)(unsafe.Add(b, uint32(x)+4)) = E
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(x)+24)) = t
	*(*int32)(unsafe.Add(b, uint32(x)+28)) = n
	*(*int32)(unsafe.Add(b, uint32(x)+32)) = o
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(b, uint32(cP)))
	*(*int32)(unsafe.Add(b, uint32(cO))) = cQ + 36
	m.StepsLeft = a
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(b, uint32(bq)))
	*(*int32)(unsafe.Add(b, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(b, uint32(bs)))
	bu = *(*int32)(unsafe.Add(b, uint32(bt)))
	g = bu
	goto j
k:
	aH = y + F
	Y = base.B2i32(uint32(aH) <= uint32(y))
	t = aH
	goto l
m:
	if Y != 0 {
		as = Y
		at = an
		au = ao
		av = ap
		goto A
	}
	aI = y
	z = base.B2i32(E != 18091984)
	goto n
p:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	A = aL
	N = base.B2i32(aL < 0)
	goto q
r:
	if N == 0 {
		goto aS
	}
	if z != 0 {
		P = r
		Q = A
		R = z
		f = N
		goto c
	}
	Z = t - r
	goto s
aS:
	aq = base.B2i32(A == 47)
	if A == 47 {
		P = r
		Q = A
		R = z
		f = aq
		goto c
	}
	aM = base.B2i32(95 <= uint32((A-32)&255))
	if 95 <= uint32((A-32)&255) {
		P = r
		Q = aM
		R = z
		f = aq
		goto c
	}
	aR = aM
	ar = aq
	O = r + 1
	goto x
t:
	m.StepsLeft = a - 1
	bA = Fn9205(m, 18091984, r, Z)
	b = m.M
	a = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = y
		j = F
		k = r
		l = Z
		n = z
		o = N
		p = 0
		goto a
	}
	G = bA
	goto u
v:
	aP = N
	aQ = r
	goto w
y:
	aS = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		r = O
		aJ = aS
		aK = ar
		goto o
	}
	aT = aS
	goto z
B:
	m.StepsLeft = a - 1
	Fn9160(m, q, y, F)
	b = m.M
	a = m.StepsLeft
	aU = 1
	bF = m.G1
	if bF == aU {
		i = y
		j = F
		k = as
		l = at
		n = au
		o = av
		p = aU
		goto a
	}
	goto C
D:
	m.StepsLeft = a
	return
F:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = base.B2i32(aX != 92)
	d = aX
	goto G
H:
	if S != 0 {
		aZ = S
		ad = aw
		goto P
	}
	ax = c + 1
	if uint32(t) <= uint32(ax) {
		aj = S
		ak = ax
		L = d
		W = s
		goto d
	}
	aa = t + (c ^ -1)
	ab = ax
	goto I
J:
	m.StepsLeft = a - 1
	bK = Fn9205(m, E, ab, aa)
	b = m.M
	a = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = c
		j = aa
		k = ab
		l = d
		n = s
		o = f
		p = 2
		goto a
	}
	ac = bK
	goto K
L:
	aY = 1
	if uint32(ac) <= uint32(aY) {
		goto aT
	}
	ay = ac
aU:
	az = ay
	T = ay + 1
	goto M
aT:
	ay = aY
	goto aU
N:
	m.StepsLeft = a - 1
	Fn9160(m, q, c, T)
	b = m.M
	a = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = az
		k = T
		l = d
		n = s
		o = f
		p = 3
		goto a
	}
	goto O
Q:
	ae = aZ
	goto R
S:
	if ae != 0 {
		J = ae
		ai = ad
		v = d
		K = s
		goto aD
	}
	H = t - c
	goto T
U:
	m.StepsLeft = a - 1
	bT = Fn9205(m, E, c, H)
	b = m.M
	a = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = H
		k = ad
		l = d
		n = s
		o = f
		p = 4
		goto a
	}
	e = bT
	goto V
W:
	a0 = bV
	goto X
Y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 5) != 0 {
		goto aV
	}
aW:
	bY = m.G1
	if bY == 0 {
		goto aX
	}
	goto Z
aV:
	m.StepsLeft = a - 1
	Fn9162(m, q, d)
	b = m.M
	a = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = c
		j = H
		k = e
		l = d
		n = s
		o = f
		p = 5
		goto a
	}
	goto aW
aX:
	w = 1
	B = d
	C = s
	goto b
aa:
	m.StepsLeft = a - 1
	b0 = Fn9204(m, E, c, e)
	b = m.M
	a = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = H
		k = e
		l = d
		n = s
		o = f
		p = 6
		goto a
	}
	h = b0
	goto ab
ac:
	I = H
	goto ad
ae:
	a1 = b2
	goto af
ag:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 7) != 0 {
		goto aY
	}
aZ:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
a1:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 9) != 0 {
		goto a2
	}
a3:
	ca = m.G1
	if ca == 0 {
		w = e
		B = d
		C = h
		goto b
	}
	goto ah
aY:
	m.StepsLeft = a - 1
	Fn9160(m, q, 16777342, 3)
	b = m.M
	a = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 7
		goto a
	}
	goto aZ
a0:
	m.StepsLeft = a - 1
	Fn9161(m, q, h, 0)
	b = m.M
	a = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 8
		goto a
	}
	goto a1
a2:
	m.StepsLeft = a - 1
	Fn9166(m, q, 125)
	b = m.M
	a = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = c
		j = I
		k = e
		l = d
		n = h
		o = f
		p = 9
		goto a
	}
	goto a3
ai:
	U = I
	goto aj
ak:
	a2 = cb
	goto al
am:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 10) != 0 {
		goto a4
	}
a5:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 11) != 0 {
		goto a6
	}
a7:
	ch = m.G1
	if ch == 0 {
		w = e
		B = d
		C = h
		goto b
	}
	goto an
a4:
	m.StepsLeft = a - 1
	Fn9160(m, q, 16784434, 2)
	b = m.M
	a = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = c
		j = U
		k = e
		l = d
		n = h
		o = f
		p = 10
		goto a
	}
	goto a5
a6:
	m.StepsLeft = a - 1
	Fn9161(m, q, h, 4)
	b = m.M
	a = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = c
		j = U
		k = e
		l = d
		n = h
		o = f
		p = 11
		goto a
	}
	goto a7
ao:
	a3 = base.B2i32(e == 1)
	if e == 1 {
		aD = a3
		al = e
		X = d
		am = h
		goto e
	}
	aA = a3
	goto ap
aq:
	m.StepsLeft = a - 1
	Fn9160(m, q, 16777338, 3)
	b = m.M
	a = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		i = c
		j = aA
		k = e
		l = d
		n = h
		o = f
		p = 12
		goto a
	}
	goto ar
as:
	a4 = d
	goto at
av:
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(c+V))))
	af = cn
	goto aw
ax:
	m.StepsLeft = a - 1
	Fn9161(m, q, af, 2)
	b = m.M
	a = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = c
		j = af
		k = e
		l = V
		n = h
		o = f
		p = 13
		goto a
	}
	goto ay
az:
	ag = V + 1
	a6 = base.B2i32(e != ag)
	if e != ag {
		a5 = a6
		V = ag
		goto au
	}
	aB = a6
	ah = ag
	goto aA
aB:
	m.StepsLeft = a - 1
	Fn9166(m, q, 125)
	b = m.M
	a = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = c
		j = aB
		k = e
		l = ah
		n = h
		o = f
		p = 14
		goto a
	}
	goto aC
aE:
	a7 = J
	goto aF
aG:
	a8 = cu
	goto aH
aI:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 15) != 0 {
		goto a8
	}
a9:
	cy = m.G1
	if cy == 0 {
		goto ba
	}
	goto aJ
a8:
	m.StepsLeft = a - 1
	Fn9160(m, q, 16950962, 2)
	b = m.M
	a = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		i = c
		j = J
		k = ai
		l = v
		n = K
		o = f
		p = 15
		goto a
	}
	goto a9
ba:
	w = 1
	B = v
	C = K
	goto b
aK:
	if uint32((v-32)&255) < 95 {
		aj = J
		ak = ai
		L = v
		W = K
		goto d
	}
	aC = 1
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[88]))))
	if cA&aC == 0 {
		aD = J
		al = aC
		X = v
		am = K
		goto e
	}
	a9 = aC
	goto aL
aM:
	m.StepsLeft = a - 1
	Fn9166(m, q, L)
	b = m.M
	a = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = c
		j = aj
		k = ak
		l = L
		n = W
		o = f
		p = 16
		goto a
	}
	goto aN
aO:
	w = 1
	B = L
	C = W
	goto b
aP:
	m.StepsLeft = a - 1
	Fn9162(m, q, X)
	b = m.M
	a = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = c
		j = aD
		k = al
		l = X
		n = am
		o = f
		p = 17
		goto a
	}
	goto aQ
aR:
	aE = c + w
	cH = base.B2i32(uint32(aE) < uint32(t))
	if uint32(aE) < uint32(t) {
		c = aE
		aV = cH
		aw = w
		aW = B
		s = C
		goto E
	}
	goto f
	goto f
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, dP, dQ, dR, dS, dT, l, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, d3, d4, d5, d6, d7, d8, d9 int32
	var r, ea, bA, bB, bC, s, d, e, c, bD, bE, bF, bG, bH, eb, bI int32
	var al, u, am, Q, bJ, j, R, h, g, f, ec, o, ed, v, ee, ef int32
	var bK, bL, bM, bN, an, eg, bO, bP, eh, ei, ej, ek, el, em, en, bQ int32
	var eo, ep, eq, er, es, et, eu, bR, ev, ew, w, ao, ex, bS, ey, ez int32
	var eA, eB, eC, eD, eE, eF, bT, eG, eH, eI, eJ, eK, eL, eM, bU, eN int32
	var bV, x, ap, t, bW, eO, bX, S, aq, T, U, eP, V, ar, bY, eQ int32
	var y, bZ, eR, eS, eT, b0, eU, b1, b2, b3, b4, as, at, au, av, aw int32
	var eV, b5, W, K, b6, eW, b7, X, ax, Y, Z, eX, aa, ay, b8, eY int32
	var az, aA, aB, aC, aD, aE, eZ, b9, e0, e1, e2, e3, e4, e5, e6, ca int32
	var e7, e8, e9, fa, fb, fc, fd, cb, fe, ff, z, aF, fg, cc, fh, fi int32
	var fj, fk, fl, fm, fn, fo, cd, fp, fq, fr, fs, ft, ce, fu, fv, cf int32
	var L, cg, ch, ci, cj, fw, ck, aG, fx, cl, cm, N, fy, cn, co, aH int32
	var fz, cp, cq, aI, aJ, cr, cs, ct, cu, cv, cw, cx, cy, ab, cz, cA int32
	var cB, aK, cC, cD, cE, cF, fA, cG, aL, aM, aN, aO, aP, aQ, fB, cH int32
	var fC, fD, cI, p, cJ, cK, cL, cM, fE, cN, aR, fF, cO, cP, O, fG int32
	var cQ, cR, aS, fH, cS, cT, aT, aU, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var ac, c2, c3, c4, aV, fI, c5, c6, P, fJ, c7, c8, aW, fK, c9, da int32
	var aX, aY, db, dc, dd, de, df, dg, dh, di, ad, dj, dk, aZ, ae, a0 int32
	var a1, a2, a3, fL, fM, dl, af, fN, fO, fP, a4, fQ, a5, ag, a6, a7 int32
	var a8, a9, ba, fR, fS, dm, ah, fT, fU, fV, bb, fW, bc, ai, bd, be int32
	var bf, bg, bh, fX, fY, fZ, bi, f0, dn, do, bj, dp, dq, dr, ds, f1 int32
	var dt, f2, f3, f4, f5, f6, f7, f8, du, f9, ga, gb, gc, gd, ge, gf int32
	var dv, gg, gh, A, bk, gi, dw, gj, gk, gl, gm, gn, gp, gq, gr, dx int32
	var gs, gt, gu, gv, gw, gx, gy, dy, gz, gA, dz, i, gB, B, C, D int32
	var E, F, G, H, I, gC, gD, gE, gF, gG, gH, n, gI, gJ, gK, dA int32
	var dB, dC int32
	var gL, dD, k, dE, aj, dF, dG, dH, dI, ak, gM, bl, dJ, dK, bm, dL int64
	var bn, bo, bp, bq, dM, dN, dO, J int64
	var gN, gO float64
	_, _, _, _, _ = ey, eP, eX, fh, gj
	q = 0
	dP = m.G1
	if dP == 2 {
		goto i
	}
	br = l0
	bs = l1
	bt = l2
	bu = q
	bv = q
	bw = q
	bx = q
	by = q
	bz = q
	dD = 0
j:
	d3 = m.G1
	if d3 == 2 {
		goto k
	}
	r = q
l:
	ea = m.G1
	if ea == 0 {
		goto m
	}
	bC = bw
	s = by
n:
	d = br
	e = bs
	c = bt
	bD = bu
	bE = bv
	bF = bC
	bG = bx
	bH = bz
	k = dD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto p
	}
	j = bD
	R = bE
	h = bF
	g = bG
	f = bH
q:
	ec = m.G1
	if ec == 0 {
		goto r
	}
	o = R
s:
	ed = m.G1
	if ed == 0 {
		goto t
	}
	v = o
u:
	ee = m.G1
	if ee == 0 {
		goto v
	}
	an = h
w:
	eg = m.G1
	bO = 0
	if base.B2i32(eg == bO)|base.B2i32(r == bO) != 0 {
		goto x
	}
y:
	eM = m.G1
	if eM == 0 {
		goto z
	}
	bU = an
A:
	eN = m.G1
	if eN == 0 {
		goto B
	}
	b0 = bU
C:
	eU = m.G1
	if eU != 0 {
		goto D
	}
	b1 = e + 24
	dG = *(*int64)(unsafe.Add(a, uint32(b1)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	if b2 != 0 {
		goto E
	}
	dH = dG
F:
	b3 = b2
	b4 = b1
	dI = dH
G:
	as = b3
	at = v
	au = b4
	av = g
	aw = f
	ak = dI
c:
	eV = m.G1
	if eV == 0 {
		goto H
	}
	az = d
	aA = as
	aB = at
	aC = au
	aD = av
	aE = aw
	bl = ak
I:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(r == 1) != 0 {
		goto J
	}
K:
	fv = m.G1
	if fv == 0 {
		goto L
	}
	cf = az
	L = aA
	cg = aB
	ch = aC
	ci = aD
	cj = aE
	dJ = bl
M:
	fw = m.G1
	if fw == 0 {
		goto N
	}
	cB = cf
	aK = L
	cC = cg
	cD = ch
	cE = ci
	cF = cj
	dK = dJ
O:
	fA = m.G1
	if fA == 0 {
		goto P
	}
	aL = cB
	aM = aK
	aN = cC
	aO = cD
	aP = cE
	aQ = cF
	bm = dK
Q:
	fB = m.G1
	if fB == 0 {
		goto R
	}
	cI = aL
	p = aM
	cJ = aN
	cK = aO
	cL = aP
	cM = aQ
	dL = bm
S:
	fE = m.G1
	if fE == 0 {
		goto T
	}
	aZ = cI
	ae = p
	a0 = cJ
	a1 = cK
	a2 = cL
	a3 = cM
	bn = dL
U:
	fL = m.G1
	if fL == 0 {
		goto V
	}
	af = aZ
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	a4 = j
Y:
	fQ = m.G1
	if fQ == 0 {
		i = a4
		goto a
	}
	a5 = af
	ag = ae
	a6 = a4
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bo = bn
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	ah = a5
ab:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(r == 3) != 0 {
		goto ac
	}
	bb = a6
ad:
	fW = m.G1
	if fW == 0 {
		i = bb
		goto a
	}
	bc = ah
	ai = ag
	bd = bb
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bp = bo
ae:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
	bi = bd
ag:
	f0 = m.G1
	if f0 == 0 {
		i = bi
		goto a
	}
	dn = bc
	do = ai
	bj = bi
	dp = be
	dq = bf
	dr = bg
	ds = bh
	bq = bp
ah:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(r == 5) != 0 {
		goto ai
	}
aj:
	gy = m.G1
	if gy == 0 {
		goto ak
	}
	dy = bj
	dM = bq
al:
	gz = m.G1
	if gz == 0 {
		goto am
	}
	dz = dy
an:
	i = dz
a:
	gB = m.G1
	if gB == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 44
	dT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(l)))
	dV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	gL = *(*int64)(unsafe.Add(a, uint32(l)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = dU
	bs = d2
	bt = dV
	bu = dX
	bv = dW
	bw = dY
	bx = dZ
	by = d0
	bz = d1
	dD = gL
	goto j
b:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = I
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = H
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 44
	m.StepsLeft = b
	return 0
k:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	r = d9
	goto l
m:
	bA = m.G0
	bB = bA - 16
	m.G0 = bB
	bC = bA
	s = bB
	goto n
p:
	bI = 83
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	switch al - 138 {
	case 0:
		goto ap
	case 1:
		u = bI
		goto d
	default:
	}
	u = al
d:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch am - 138 {
	case 0:
		goto aq
	case 1:
		Q = bI
		goto e
	default:
	}
	Q = am
e:
	bJ = base.B2i32(Q == u)
	if Q != u {
		i = bJ
		goto a
	}
	j = bJ
	R = base.B2i32(u == 69)
	h = am
	g = u
	f = al
	goto q
ap:
	u = 142
	goto d
aq:
	Q = 142
	goto e
r:
	if R != 0 {
		aL = d
		aM = e
		aN = R
		aO = h
		aP = g
		aQ = f
		bm = k
		goto Q
	}
	o = g - 52
	goto s
t:
	switch o {
	case 0, 56, 85, 93:
		i = j
		goto a
	default:
		dn = d
		do = e
		bj = j
		dp = o
		dq = h
		dr = g
		ds = f
		bq = k
		goto ah
	case 3:
		cB = d
		aK = e
		cC = o
		cD = h
		cE = g
		cF = f
		dK = k
		goto O
	case 31:
	case 72:
		cI = d
		p = e
		cJ = o
		cK = h
		cL = g
		cM = f
		dL = k
		goto S
	case 74:
		bc = d
		ai = e
		bd = j
		be = o
		bf = h
		bg = g
		bh = f
		bp = k
		goto ae
	case 90:
		aZ = d
		ae = e
		a0 = o
		a1 = h
		a2 = g
		a3 = f
		bn = k
		goto U
	case 92:
		a5 = d
		ag = e
		a6 = j
		a7 = o
		a8 = h
		a9 = g
		ba = f
		bo = k
		goto Z
	}
	v = base.B2i32(f == 139)
	goto u
v:
	if v != 0 {
		bU = h
		goto A
	}
	ef = base.B2i32(h != 139)
	if h != 139 {
		cf = d
		L = e
		cg = v
		ch = ef
		ci = g
		cj = f
		dJ = k
		goto M
	}
	bK = base.B2i32(f != 83)
	if bK != 0 {
		an = bK
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bM = base.B2i32(uint32(bL) < 2)
	if uint32(bL) < 2 {
		b0 = bM
		goto C
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+20))))
	if bN != 0 {
		goto ar
	}
	dE = 9223372036854775807
as:
	as = bN
	at = v
	au = bM
	av = g
	aw = f
	ak = dE
	goto c
ar:
	dE = int64(-9223372036854775807 - 1)
	goto as
x:
	bP = 0
	eh = m.G1
	if eh == 2 {
		goto at
	}
	bQ = bP
au:
	eo = m.G1
	if eo == 2 {
		goto av
	}
	bR = bP
aw:
	ev = m.G1
	if ev == 0 {
		goto ax
	}
	ao = bQ
ay:
	ex = m.G1
	bS = 0
	if base.B2i32(ex == bS)|base.B2i32(bR == bS) != 0 {
		goto az
	}
aA:
	eA = m.G1
	if eA == 0 {
		goto aB
	}
aC:
	eL = m.G1
	if eL == 1 {
		B = d
		C = e
		D = j
		E = v
		F = an
		G = g
		H = f
		J = k
		I = 0
		goto b
	}
	goto y
at:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bQ = en
	goto au
aD:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + bT
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ao
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + bT
	goto aC
av:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bR = eu
	goto aw
ax:
	ew = m.G0
	w = ew - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 131
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16866657
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16907843
	*(*int32)(unsafe.Add(a, uint32(w))) = 16981192
	ao = w
	goto ay
az:
	m.StepsLeft = b - 1
	ey = Fn9792(m, 18700336, 17010044, ao)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bV = 8
	x = s + bV
	ap = d + 380
	t = *(*int32)(unsafe.Add(a, uint32(e+bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+452)))
	eO = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = *(*int32)(unsafe.Add(a, uint32(d+388)))
	S = 0
	aq = eO - 1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(uint32(aq-S)>>1) + S
	U = *(*int32)(unsafe.Add(a, uint32(bX+T<<2)))
	if t == U {
		goto aF
	}
	eP = base.B2i32(uint32(U) < uint32(t))
	if uint32(U) < uint32(t) {
		goto aG
	}
	V = S
aH:
	if uint32(U) < uint32(t) {
		goto aI
	}
	ar = T - 1
aJ:
	if uint32(V) <= uint32(ar) {
		S = V
		aq = ar
		goto aE
	}
	bY = V - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY + bW
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+bY<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t - eQ
aK:
	aj = int64(*(*int32)(unsafe.Add(a, uint32(s)+8)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bZ = base.B2i32(y == 139)
	if y == 139 {
		as = bZ
		at = x
		au = t
		av = y
		aw = ap
		ak = aj
		goto c
	}
	eR = base.B2i32(y != 83)
	if y != 83 {
		az = eR
		aA = bZ
		aB = x
		aC = t
		aD = y
		aE = ap
		bl = aj
		goto I
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(eS) < 2 {
		dy = j
		dM = aj
		goto al
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if eT != 0 {
		goto aL
	}
	dF = 9223372036854775807
aM:
	i = base.B2i32(aj == dF)
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + T
	goto aK
aG:
	V = T + 1
	goto aH
aI:
	ar = aq
	goto aJ
aL:
	dF = int64(-9223372036854775807 - 1)
	goto aM
D:
	b3 = e
	b4 = b0
	dI = k
	goto G
E:
	dH = 0 - dG
	goto F
H:
	b5 = 8
	W = s + b5
	K = *(*int32)(unsafe.Add(a, uint32(c+b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d+452)))
	eW = *(*int32)(unsafe.Add(a, uint32(d+380)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+388)))
	X = 0
	ax = eW - 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(uint32(ax-X)>>1) + X
	Z = *(*int32)(unsafe.Add(a, uint32(b7+Y<<2)))
	if K == Z {
		goto aO
	}
	eX = base.B2i32(uint32(Z) < uint32(K))
	if uint32(Z) < uint32(K) {
		goto aP
	}
	aa = X
aQ:
	if uint32(Z) < uint32(K) {
		goto aR
	}
	ay = Y - 1
aS:
	if uint32(aa) <= uint32(ay) {
		X = aa
		ax = ay
		goto aN
	}
	b8 = aa - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8 + b6
	eY = *(*int32)(unsafe.Add(a, uint32(b7+b8<<2)))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = K - eY
aT:
	gM = int64(*(*int32)(unsafe.Add(a, uint32(s)+8)))
	i = base.B2i32(ak == gM)
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + Y
	goto aT
aP:
	aa = Y + 1
	goto aQ
aR:
	ay = ax
	goto aS
J:
	b9 = 0
	e0 = m.G1
	if e0 == 2 {
		goto aU
	}
	ca = b9
aV:
	e7 = m.G1
	if e7 == 2 {
		goto aW
	}
	cb = b9
aX:
	fe = m.G1
	if fe == 0 {
		goto aY
	}
	aF = ca
aZ:
	fg = m.G1
	cc = 0
	if base.B2i32(fg == cc)|base.B2i32(cb == cc) != 0 {
		goto a0
	}
a1:
	fj = m.G1
	if fj == 0 {
		goto a2
	}
a3:
	ce = 1
	fu = m.G1
	if fu == ce {
		B = az
		C = aA
		D = j
		E = aB
		F = aC
		G = aD
		H = aE
		J = bl
		I = ce
		goto b
	}
	goto K
aU:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ca = e6
	goto aV
a4:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + cd
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aF
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + cd
	goto a3
aW:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cb = fd
	goto aX
aY:
	ff = m.G0
	z = ff - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 131
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 16866657
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16907843
	*(*int32)(unsafe.Add(a, uint32(z))) = 16981192
	aF = z
	goto aZ
a0:
	m.StepsLeft = b - 1
	fh = Fn9792(m, 18700336, 17010044, aF)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto a4
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ck = 16
	dA = 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L+dA))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c+dA))))
	if aG != fx {
		goto a5
	}
	cm = L + 24
	N = *(*int32)(unsafe.Add(a, uint32(L+ck)))
	if 3 <= uint32(N) {
		goto a6
	}
	cn = cm
a7:
	co = c + 24
	aH = *(*int32)(unsafe.Add(a, uint32(c+ck)))
	if 3 <= uint32(aH) {
		goto a8
	}
	cp = co
a9:
	if N == aH {
		goto ba
	}
	if uint32(N) < uint32(aH) {
		goto bb
	}
	cy = 1
bc:
	ab = cy
f:
	if aG != 0 {
		goto bd
	}
	cz = ab
be:
	cA = cz
bf:
	i = base.B2i32(cA == 0)
	goto a
a5:
	if aG != 0 {
		goto bg
	}
	cl = 1
bh:
	cA = cl
	goto bf
bg:
	cl = -1
	goto bh
a6:
	fy = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fy
	goto a7
a8:
	fz = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fz
	goto a9
ba:
	cq = N<<2 - 4
	aI = cq + cp
	aJ = cn + cq
	cr = N + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 0
	ct = cr - 1
	if ct == cs {
		ab = cs
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cw = 4
	if cu == cv {
		aI = aI - cw
		aJ = aJ - cw
		cr = ct
		goto bi
	}
	if uint32(cv) < uint32(cu) {
		goto bj
	}
	cx = 1
bk:
	ab = cx
	goto f
bj:
	cx = -1
	goto bk
bb:
	cy = -1
	goto bc
bd:
	cz = 0 - ab
	goto be
P:
	cG = 16
	gN = *(*float64)(unsafe.Add(a, uint32(aK+cG)))
	gO = *(*float64)(unsafe.Add(a, uint32(c+cG)))
	i = base.F64_eq(gN, gO)
	goto a
R:
	cH = 16
	fC = *(*int32)(unsafe.Add(a, uint32(c+cH)))
	fD = *(*int32)(unsafe.Add(a, uint32(aM+cH)))
	d = aL
	e = fD
	c = fC
	bD = j
	bE = aN
	bF = aO
	bG = aP
	bH = aQ
	k = bm
	goto o
T:
	cN = 32
	dB = 36
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p+dB))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c+dB))))
	if aR != fF {
		goto bl
	}
	cP = p + 40
	O = *(*int32)(unsafe.Add(a, uint32(p+cN)))
	if 3 <= uint32(O) {
		goto bm
	}
	cQ = cP
bn:
	cR = c + 40
	aS = *(*int32)(unsafe.Add(a, uint32(c+cN)))
	if 3 <= uint32(aS) {
		goto bo
	}
	cS = cR
bp:
	if O == aS {
		goto bq
	}
	if uint32(O) < uint32(aS) {
		goto br
	}
	c1 = 1
bs:
	ac = c1
g:
	if aR != 0 {
		goto bt
	}
	c2 = ac
bu:
	c3 = c2
bv:
	if c3 != 0 {
		i = 0
		goto a
	}
	c4 = 16
	dC = 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p+dC))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(c+dC))))
	if aV != fI {
		goto bw
	}
	c6 = p + 24
	P = *(*int32)(unsafe.Add(a, uint32(p+c4)))
	if 3 <= uint32(P) {
		goto bx
	}
	c7 = c6
by:
	c8 = c + 24
	aW = *(*int32)(unsafe.Add(a, uint32(c+c4)))
	if 3 <= uint32(aW) {
		goto bz
	}
	c9 = c8
bA:
	if P == aW {
		goto bB
	}
	if uint32(P) < uint32(aW) {
		goto bC
	}
	di = 1
bD:
	ad = di
h:
	if aV != 0 {
		goto bE
	}
	dj = ad
bF:
	dk = dj
bG:
	i = base.B2i32(dk == 0)
	goto a
bl:
	if aR != 0 {
		goto bH
	}
	cO = 1
bI:
	c3 = cO
	goto bv
bH:
	cO = -1
	goto bI
bm:
	fG = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fG
	goto bn
bo:
	fH = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fH
	goto bp
bq:
	cT = O<<2 - 4
	aT = cT + cS
	aU = cQ + cT
	cU = O + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 0
	cW = cU - 1
	if cW == cV {
		ac = cV
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aT)))
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	cZ = 4
	if cX == cY {
		aT = aT - cZ
		aU = aU - cZ
		cU = cW
		goto bJ
	}
	if uint32(cY) < uint32(cX) {
		goto bK
	}
	c0 = 1
bL:
	ac = c0
	goto g
bK:
	c0 = -1
	goto bL
br:
	c1 = -1
	goto bs
bt:
	c2 = 0 - ac
	goto bu
bw:
	if aV != 0 {
		goto bM
	}
	c5 = 1
bN:
	dk = c5
	goto bG
bM:
	c5 = -1
	goto bN
bx:
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = fJ
	goto by
bz:
	fK = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = fK
	goto bA
bB:
	da = P<<2 - 4
	aX = da + c9
	aY = c7 + da
	db = P + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = 0
	dd = db - 1
	if dd == dc {
		ad = dc
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(aX)))
	df = *(*int32)(unsafe.Add(a, uint32(aY)))
	dg = 4
	if de == df {
		aX = aX - dg
		aY = aY - dg
		db = dd
		goto bO
	}
	if uint32(df) < uint32(de) {
		goto bP
	}
	dh = 1
bQ:
	ad = dh
	goto h
bP:
	dh = -1
	goto bQ
bC:
	di = -1
	goto bD
bE:
	dj = 0 - ad
	goto bF
V:
	fM = *(*int32)(unsafe.Add(a, uint32(aZ+336)))
	if fM == 18091984 {
		goto bR
	}
	dl = 12
bS:
	af = dl
	goto W
bR:
	dl = 8
	goto bS
X:
	m.StepsLeft = b - 1
	fO = Fn9551(m, ae, c, af)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		B = af
		C = ae
		D = j
		E = a0
		F = a1
		G = a2
		H = a3
		J = bn
		I = 2
		goto b
	}
	a4 = fO
	goto Y
aa:
	fS = *(*int32)(unsafe.Add(a, uint32(a5+336)))
	if fS == 18091984 {
		goto bT
	}
	dm = 28
bU:
	ah = dm
	goto ab
bT:
	dm = 24
	goto bU
ac:
	m.StepsLeft = b - 1
	fU = Fn9551(m, ag, c, ah)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		B = ah
		C = ag
		D = a6
		E = a7
		F = a8
		G = a9
		H = ba
		J = bo
		I = 3
		goto b
	}
	bb = fU
	goto ad
af:
	m.StepsLeft = b - 1
	fY = Fn9551(m, ai, c, 65503)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		B = bc
		C = ai
		D = bd
		E = be
		F = bf
		G = bg
		H = bh
		J = bp
		I = 4
		goto b
	}
	bi = fY
	goto ag
ai:
	dt = 0
	f2 = m.G1
	if f2 == 2 {
		goto bV
	}
	du = dt
bW:
	f9 = m.G1
	if f9 == 2 {
		goto bX
	}
	dv = dt
bY:
	gg = m.G1
	if gg == 0 {
		goto bZ
	}
	bk = du
b0:
	gi = m.G1
	dw = 0
	if base.B2i32(gi == dw)|base.B2i32(dv == dw) != 0 {
		goto b1
	}
b2:
	gl = m.G1
	if gl == 0 {
		goto b3
	}
b4:
	gx = m.G1
	if gx == 1 {
		B = dn
		C = do
		D = bj
		E = dp
		F = dq
		G = dr
		H = ds
		J = bq
		I = 5
		goto b
	}
	goto aj
bV:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	du = f8
	goto bW
b5:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + dx
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bk
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + dx
	goto b4
bX:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	dv = gf
	goto bY
bZ:
	gh = m.G0
	A = gh - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 249
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16850443
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16907843
	*(*int32)(unsafe.Add(a, uint32(A))) = 16981192
	bk = A
	goto b0
b1:
	m.StepsLeft = b - 1
	gj = Fn9792(m, 18700336, 17010044, bk)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto b5
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dN = *(*int64)(unsafe.Add(a, uint32(c+24)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if gA != 0 {
		goto b6
	}
	dO = dN
b7:
	dz = base.B2i32(dM == dO)
	goto an
b6:
	dO = 0 - dN
	goto b7
ao:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
}
func Fn9550(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, i, aK, aL, aM, aN, g, d, R, S, aO int32
	var aP, aQ, aR, aS, aT, aU, r, aV, aW, T, U, b, D, V, aX, s int32
	var aY, j, W, aZ, X, t, E, u, v, a0, w, F, Y, a1, G, Z int32
	var aa, x, a2, y, a3, ab, a4, z, a5, ac, a6, a7, k, a8, a9, ba int32
	var bb, A, bc, bd, be, l, bf, bg, bh, n, bi, bj, bk, bl, ad, bm int32
	var H, bn, ae, bo, bp, bq, br, bs, bt, bu, af, bv, bw, bx, by, bz int32
	var bA, bB, ag, bC, bD, h, I, bE, ah, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, ai, bN, bO, bP, bQ, bR, aj, bS, bT, B, C, bU, ak, bV, bW int32
	var bX, bY, bZ, b0, b1, al, b2, b3, b4, b5, b6, b7, b8, am, b9, ca int32
	var J, cb, an, ao, cc, cd, ce, cf, cg, ch, ci, cj, ap, ck, cl, cm int32
	var cn, co, cp, cq, cr, K, L, N, cs, ct, cu, cv, cw, cx, o, cy int32
	var cz, cA int32
	var cB, e, cC, cD, aq, cE, cF, cG, cH, cI, cJ, ar, cK, as, cL, cM int64
	var at, cN, cO, cP, cQ, O, cR, au, cS, cT, av, cU, aw, cV, cW, ax int64
	var cX, cY, cZ, ay, c0, c1, az, c2, aA, aB, c3, P, p, f, Q int64
	var aC, aD, aE float64
	_, _, _ = a0, bF, cc
	q = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	g = l0
	d = l1
	R = q
	S = q
	e = 0
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	r = q
g:
	aV = m.G1
	if aV == 0 {
		goto h
	}
	b = R
	D = S
	V = q
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	z = d
k:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(r == ac) != 0 {
		goto l
	}
	O = e
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	k = z
	au = O
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	A = k
	aw = au
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	l = A
	ax = aw
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	n = l
	ay = ax
u:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	ad = n
	aA = ay
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	H = ad
	P = aA
y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	B = g
	C = H
	p = P
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(r == 2) != 0 {
		goto C
	}
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	f = p
a:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	g = aK
	d = aL
	R = aM
	S = aN
	e = cB
	goto e
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = N
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	m.StepsLeft = c
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	r = aU
	goto g
h:
	aW = m.G0
	T = aW - 32
	m.G0 = T
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b = T
	D = U
	V = U - 52
	goto i
j:
	switch V {
	case 0, 56, 85, 93:
		ad = d
		aA = e
		goto w
	default:
		H = d
		P = e
		goto y
	case 3:
		goto G
	case 17:
	case 31:
		goto H
	case 72:
		goto I
	case 74:
		l = d
		ax = e
		goto s
	case 86:
		A = d
		aw = e
		goto q
	case 87:
		goto J
	case 90:
		k = d
		au = e
		goto o
	case 92:
		n = d
		ay = e
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = a4
	goto k
I:
	x = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if 1073741824 <= uint32(x) {
		B = x
		C = d
		p = e
		goto b
	}
	if 3 <= uint32(x) {
		goto K
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(d+24)))
	ar = cJ
L:
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(b))) = 83
	m.StepsLeft = c - 1
	as = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if 1073741824 <= uint32(y) {
		B = y
		C = d
		p = as
		goto b
	}
	if 3 <= uint32(y) {
		goto M
	}
	cM = *(*int64)(unsafe.Add(a, uint32(d+40)))
	at = cM
N:
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d+36))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(b))) = 83
	ab = 24
	m.StepsLeft = c - 1
	cO = Fn9560(m, b, ab)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(b))) = 124
	m.StepsLeft = c - 1
	cP = Fn9560(m, b, ab)
	a = m.M
	c = m.StepsLeft
	f = cP
	goto a
G:
	aC = *(*float64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 55
	aD = float64(0)
	if base.F64_eq(aC, aD) != 0 {
		goto O
	}
	aE = aC
P:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aE
	m.StepsLeft = c - 1
	cH = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cH
	goto a
J:
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = *(*int32)(unsafe.Add(a, uint32(g+452)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g+380)))
	X = *(*int32)(unsafe.Add(a, uint32(g+388)))
	t = 0
	E = aZ - 1
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = int32(uint32(E-t)>>1) + t
	v = *(*int32)(unsafe.Add(a, uint32(X+u<<2)))
	if j == v {
		goto R
	}
	a0 = base.B2i32(uint32(v) < uint32(j))
	if uint32(v) < uint32(j) {
		goto S
	}
	w = t
T:
	if uint32(v) < uint32(j) {
		goto U
	}
	F = u - 1
V:
	if uint32(w) <= uint32(F) {
		t = w
		E = F
		goto Q
	}
	Y = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + W
	a1 = *(*int32)(unsafe.Add(a, uint32(X+Y<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j - a1
W:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 83
	Z = 31
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(uint32(G) >> (uint(Z) % 32)))
	aa = G >> (uint(Z) % 32)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(G ^ aa - aa)
	m.StepsLeft = c - 1
	cG = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cG
	goto a
H:
	s = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if 1073741824 <= uint32(s) {
		B = s
		C = d
		p = e
		goto b
	}
	if 3 <= uint32(s) {
		goto X
	}
	cD = *(*int64)(unsafe.Add(a, uint32(d+24)))
	aq = cD
Y:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(b))) = 83
	m.StepsLeft = c - 1
	cF = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cF
	goto a
X:
	aY = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = c - 1
	cC = Fn9560(m, aY, s<<2)
	a = m.M
	c = m.StepsLeft
	aq = cC
	goto Y
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W + u
	goto W
S:
	w = u + 1
	goto T
U:
	F = E
	goto V
O:
	aE = aD
	goto P
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = c - 1
	cI = Fn9560(m, a2, x<<2)
	a = m.M
	c = m.StepsLeft
	ar = cI
	goto L
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	m.StepsLeft = c - 1
	cL = Fn9560(m, a3, y<<2)
	a = m.M
	c = m.StepsLeft
	at = cL
	goto N
l:
	m.StepsLeft = c - 1
	cQ = Fn9550(m, g, z)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		K = g
		L = z
		Q = e
		N = 0
		goto c
	}
	O = cQ
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = 69
	m.StepsLeft = c - 1
	cR = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cR
	goto a
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+336)))
	ba = *(*int32)(unsafe.Add(a, uint32(k+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(k+44)))
	m.StepsLeft = c - 1
	cS = Fn9560(m, ba, bb)
	a = m.M
	c = m.StepsLeft
	cT = int64(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if a9 == 18091984 {
		goto Z
	}
	av = 12
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT & av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(b))) = 142
	m.StepsLeft = c - 1
	cU = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cU
	goto a
Z:
	av = 8
	goto aa
r:
	bd = *(*int32)(unsafe.Add(a, uint32(A+16)))
	be = *(*int32)(unsafe.Add(a, uint32(A+20)))
	m.StepsLeft = c - 1
	cV = Fn9560(m, bd, be)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(b))) = 142
	m.StepsLeft = c - 1
	cW = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cW
	goto a
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l+40)))
	bh = *(*int32)(unsafe.Add(a, uint32(l+44)))
	m.StepsLeft = c - 1
	cX = Fn9560(m, bg, bh)
	a = m.M
	c = m.StepsLeft
	cY = int64(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY & 65503
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(b))) = 126
	m.StepsLeft = c - 1
	cZ = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = cZ
	goto a
v:
	bj = *(*int32)(unsafe.Add(a, uint32(g+336)))
	bk = *(*int32)(unsafe.Add(a, uint32(n+40)))
	bl = *(*int32)(unsafe.Add(a, uint32(n+44)))
	m.StepsLeft = c - 1
	c0 = Fn9560(m, bk, bl)
	a = m.M
	c = m.StepsLeft
	c1 = int64(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if bj == 18091984 {
		goto ab
	}
	az = 28
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1 & az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(b))) = 144
	m.StepsLeft = c - 1
	c2 = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = c2
	goto a
ab:
	az = 24
	goto ac
x:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	m.StepsLeft = c - 1
	c3 = Fn9560(m, b, 24)
	a = m.M
	c = m.StepsLeft
	f = c3
	goto a
z:
	ae = 0
	bo = m.G1
	if bo == 2 {
		goto ad
	}
	af = ae
ae:
	bv = m.G1
	if bv == 2 {
		goto af
	}
	ag = ae
ag:
	bC = m.G1
	if bC == 0 {
		goto ah
	}
	I = af
ai:
	bE = m.G1
	ah = 0
	if base.B2i32(bE == ah)|base.B2i32(ag == ah) != 0 {
		goto aj
	}
ak:
	bH = m.G1
	if bH == 0 {
		goto al
	}
am:
	aj = 1
	bS = m.G1
	if bS == aj {
		K = g
		L = H
		Q = P
		N = aj
		goto c
	}
	goto A
ad:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	af = bu
	goto ae
an:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ai
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = I
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + ai
	goto am
af:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ag = bB
	goto ag
ah:
	bD = m.G0
	h = bD - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 110
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16856786
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16907843
	*(*int32)(unsafe.Add(a, uint32(h))) = 16981192
	I = h
	goto ai
aj:
	m.StepsLeft = c - 1
	bF = Fn9792(m, 18700336, 17010044, I)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ak = 0
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	al = ak
ap:
	b2 = m.G1
	if b2 == 2 {
		goto aq
	}
	am = ak
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	J = al
at:
	cb = m.G1
	an = 0
	if base.B2i32(cb == an)|base.B2i32(am == an) != 0 {
		goto au
	}
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
ax:
	cp = m.G1
	if cp == 1 {
		K = B
		L = C
		Q = p
		N = 2
		goto c
	}
	goto D
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	al = b1
	goto ap
ay:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + ap
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = J
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + ap
	goto ax
aq:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	am = b8
	goto ar
as:
	ca = *(*int32)(unsafe.Add(a, _consts[89]))
	J = ca
	goto at
au:
	ao = 1
	m.StepsLeft = c - 1
	cc = Fn9797(m, 17001210, 33, ao, J)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == ao {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
}
