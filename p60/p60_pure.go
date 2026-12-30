package p60

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p50"
	"math"
	"unsafe"
)

func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, hM, hN, hO, hP, hQ, f, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, c, aw, l, y, eK, cY int32
	var cZ, c0, c1, G, ak, eL, al, aX, aY, aZ, n, a0, o, ia, ib, ic int32
	var id, ie, ig, ih, B, ii, ij, eM, eN, bJ, d, ik, eO, il, im, c2 int32
	var in, c3, io, c4, eP, C, D, H, I, bK, ip, eQ, eR, bL, c5, iq int32
	var eS, c6, ir, eT, is, it, c7, iu, eU, eV, iv, iw, s, eW, ix, bM int32
	var iy, eX, c8, iz, eY, iA, iB, eZ, iC, a1, e0, e1, z, A, iD, c9 int32
	var bN, e2, bO, ax, iE, e3, e4, e5, da, bP, e6, db, iF, e7, iG, dc int32
	var dd, de, df, a2, a3, a4, a5, a6, a7, iH, dg, e8, e9, dh, fa, g int32
	var bQ, ay, di, dj, e, J, E, K, p, v, w, L, iI, a8, a9, N int32
	var bR, am, iJ, iK, iL, t, iM, ba, fb, dk, q, dl, dm, fc, fd, dn int32
	var bS, do, bT, iN, fe, ff, fg, fh, fi, dp, dq, fj, fk, fl, az, aA int32
	var bU, bV, an, bb, fm, fn, fo, dr, ds, fp, iO, fq, fr, dt, bW, bX int32
	var fs, ft, fu, fv, fw, fx, fy, fz, bY, bc, fA, bd, iP, fB, iQ, bZ int32
	var iR, iS, fC, fD, du, b0, b1, iT, fE, iU, iV, O, fF, fG, fH, fI int32
	var iW, b2, aB, x, P, ao, ap, iX, iY, iZ, i, i0, b3, i1, fJ, be int32
	var r, i2, aq, aC, aD, fK, j, i3, b4, fL, dv, bf, b5, dw, fM, b6 int32
	var b7, b8, fN, i4, fO, dx, fP, fQ, fR, fS, fT, fU, fV, b9, aE, aF int32
	var F, bg, aG, bh, i5, dy, dz, ca, i6, cb, fW, dA, fX, dB, cc, dC int32
	var dD, i7, fY, cd, fZ, f0, f1, f2, dE, dF, dG, dH, dI, i8, f3, i9 int32
	var ja, dJ, ce, dK, cf, dL, dM, dN, dO, dP, dQ, jb, f4, f5, ar, dR int32
	var dS, cg, u, as, ch, bi, dT, at, bj, jc, bk, bl, f6, f7, dU, dV int32
	var f8, jd, f9, dW, ci, cj, ga, gb, gc, gd, ck, bm, ge, bn, je, gf int32
	var jf, cl, jg, jh, gg, dX, bo, bp, dY, dZ, bq, d0, d1, d2, gh, gi int32
	var d3, d4, gj, gk, br, ji, cm, gl, gm, d5, gn, d6, gp, gq, gr, cn int32
	var aH, d7, gs, d8, Q, gt, gu, gv, gw, gx, d9, jj, gy, gz, co, ea int32
	var cp, gA, gB, cq, gC, cr, cs, gD, eb, ct, gE, gF, ec, gG, gH, gI int32
	var gJ, gK, ed, aI, bs, cu, cv, ee, jk, ef, jl, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, cw, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, jm, jn, gW, jo, gX, au, bt, R, av, bu, bv, bw, bx, by int32
	var bz, bA, aU, aV, bB, bC, jp, eg, eh, gY, gZ, g0, g1, ei, ej, ek int32
	var jq, jr, bD, g2, g3, el, g4, g5, g6, em, g7, g8, en, cx, cy, eo int32
	var aW, ep, g9, eq, er, ha, hb, hc, hd, he, js, bE, jt, hf, cz, es int32
	var hg, cA, hh, hi, hj, hk, cB, cC, hl, ju, cD, jv, hm, hn, jw, bF int32
	var ho, hp, hq, hr, hs, ht, et, bG, cE, cF, cG, cH, hu, eu, jx, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bH, cS, cT, cU, cV, jy, hE, ev, ew, cW, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, bI, jz, cX, hF, hG, jA, jB, hH, eI int32
	var jC, hI, hJ, eJ, hK, jD, jE, jF, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, jG, jH, jI, jJ, jK, jL int32
	var h, jM, jN, jO int32
	var hL int64
	_ = iD
	k = 0
	hM = m.G1
	if hM == 2 {
		goto s
	}
	c = l0
	aw = l1
	l = l2
	y = l3
	eK = k
	cY = k
	cZ = k
	c0 = k
	c1 = k
	G = k
	ak = k
	eL = k
	al = k
	aX = k
	aY = k
	aZ = k
	n = k
	a0 = k
	o = k
t:
	ia = m.G1
	if ia == 2 {
		goto u
	}
	B = k
v:
	ii = m.G1
	if ii == 0 {
		goto w
	}
	bJ = eK
	d = eL
x:
	ik = m.G1
	eO = 0
	if base.B2i32(ik == eO)|base.B2i32(B == eO) != 0 {
		goto y
	}
	c2 = bJ
z:
	in = m.G1
	if in != 0 {
		goto A
	}
	c3 = base.B2i32(c2 == 0)
B:
	io = m.G1
	if io == 0 {
		goto C
	}
	C = c3
	D = cY
	H = cZ
	I = c0
	bK = c1
D:
	ip = m.G1
	if ip == 0 {
		goto E
	}
	bL = aw
	c5 = bK
F:
	iq = m.G1
	if iq == 0 {
		goto G
	}
	c6 = bL
H:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(B == 1) != 0 {
		goto I
	}
J:
	it = m.G1
	if it == 0 {
		goto a
	}
	c7 = c6
i:
	iu = m.G1
	if iu == 0 {
		goto K
	}
	s = c7
	eW = c5
L:
	ix = m.G1
	if ix != 0 {
		goto M
	}
	bM = base.B2i32(C == 65535)
N:
	iy = m.G1
	if bM|iy == 0 {
		goto O
	}
	c8 = C
P:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(B == 2) != 0 {
		goto Q
	}
R:
	iB = m.G1
	if iB == 0 {
		goto a
	}
	eZ = c8
S:
	iC = m.G1
	if iC == 0 {
		goto T
	}
	g = l
	bQ = y
	ay = eZ
	di = D
	dj = I
	e = bM
	J = G
	E = ak
	K = al
	p = aX
	v = aY
	w = aZ
	L = a0
U:
	iI = m.G1
	if iI == 0 {
		goto V
	}
	a8 = s
	a9 = bQ
	N = di
	bR = H
	am = dj
W:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(B == 3) != 0 {
		goto X
	}
	t = bR
Y:
	iM = m.G1
	if iM == 0 {
		goto Z
	}
	b0 = a8
	b1 = a9
aa:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(B == 4) != 0 {
		goto ab
	}
ac:
	iV = m.G1
	if iV == 0 {
		cI = b0
		cJ = g
		cK = b1
		cL = ay
		cM = N
		cN = t
		cO = am
		cP = J
		cQ = E
		cR = K
		bH = p
		cS = v
		cT = w
		cU = n
		cV = o
		goto d
	}
	O = b0
	fF = b1
	fG = N
	fH = t
	fI = am
ad:
	iW = m.G1
	if iW == 0 {
		goto ae
	}
	b2 = fF
	aB = ay
	x = fG
	P = fH
	ao = fI
	ap = K
af:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(B == 5) != 0 {
		goto ag
	}
	i = E
ah:
	i0 = m.G1
	if i0 != 0 {
		goto ai
	}
	b3 = base.B2i32(i == -1)
aj:
	i1 = m.G1
	if i1 == 0 {
		goto ak
	}
	be = b3
	r = J
al:
	i2 = m.G1
	if i2|be == 0 {
		goto am
	}
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(B == 6) != 0 {
		goto an
	}
ao:
	ja = m.G1
	if ja == 0 {
		cw = g
		aJ = be
		aK = aB
		aL = x
		aM = P
		aN = ao
		aO = r
		aP = i
		aQ = ap
		aR = p
		aS = n
		aT = o
		goto e
	}
	dJ = be
	ce = aB
	dK = x
	cf = P
	dL = ao
	dM = r
	dN = ap
	dO = p
	dP = n
	dQ = o
j:
	jb = m.G1
	if jb == 0 {
		goto ap
	}
	f4 = dJ
	f5 = dM
aq:
	ar = f4
	dR = ce
	dS = dK
	cg = cf
	u = dL
	as = f5
	ch = i
	bi = dN
	dT = dO
	at = dP
	bj = dQ
k:
	jc = m.G1
	if jc == 0 {
		goto ar
	}
	gM = g
	gN = ar
	gO = dR
	gP = dS
	gQ = cg
	gR = u
	gS = as
	gT = ch
	gU = bi
	gV = dT
as:
	cw = gM
	aJ = gN
	aK = gO
	aL = gP
	aM = gQ
	aN = gR
	aO = gS
	aP = gT
	aQ = gU
	aR = gV
	aS = at
	aT = bj
e:
	jm = m.G1
	if jm == 0 {
		goto at
	}
	au = O
	bt = cw
	R = aJ
	av = aK
	bu = aL
	bv = aM
	bw = aN
	bx = aO
	by = aP
	bz = aQ
	bA = aR
	aU = v
	aV = w
	bB = aS
	bC = aT
f:
	jp = m.G1
	if jp == 0 {
		goto au
	}
	hw = au
	hx = bt
	hy = R
	hz = av
	hA = bu
	hB = bv
	hC = bw
	hD = bx
av:
	cI = hw
	cJ = hx
	cK = hy
	cL = hz
	cM = hA
	cN = hB
	cO = hC
	cP = hD
	cQ = by
	cR = bz
	bH = bA
	cS = aU
	cT = aV
	cU = bB
	cV = bC
d:
	jy = m.G1
	if jy != 0 {
		goto aw
	}
	hE = base.I32_extend16_s(bH) >> 1
ax:
	ev = cI
	ew = cK
	cW = cL
	ex = cM
	ey = cN
	ez = cO
	eA = cP
	eB = cQ
	eC = cR
	eD = bH
	eE = cS
	eF = cT
	eG = cU
	eH = cV
	bI = hE
l:
	jz = m.G1
	if jz == 0 {
		goto ay
	}
	hJ = ev
	eJ = bI
	hK = ew
az:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(B == 7) != 0 {
		goto aA
	}
a:
	jF = m.G1
	if jF == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
s:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 76
	hQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(f)))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	hY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = hR
	aw = h9
	l = hS
	y = hT
	eK = hU
	cY = hV
	cZ = hW
	c0 = hX
	c1 = hY
	G = hZ
	ak = h0
	eL = h1
	al = h2
	aX = h3
	aY = h4
	aZ = h5
	n = h6
	a0 = h7
	o = h8
	goto t
b:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = aj
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ai
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 76
	m.StepsLeft = b
	return
u:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	B = ih
	goto v
w:
	ij = m.G0
	eM = ij - 32
	m.G0 = eM
	if y <= 0 {
		goto aD
	}
	eN = 1
aE:
	bJ = eN
	d = eM
	goto x
aD:
	eN = 2
	goto aE
y:
	m.StepsLeft = b - 1
	il = Fn641(m, c, aw, l, bJ)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		S = aw
		T = l
		U = y
		V = bJ
		W = cY
		X = cZ
		Y = c0
		Z = c1
		aa = G
		ab = ak
		ac = al
		ad = aX
		ae = aY
		af = aZ
		ag = n
		ah = a0
		ai = o
		aj = 0
		goto b
	}
	c2 = il
	goto z
A:
	c3 = c2
	goto B
C:
	if c3 != 0 {
		goto a
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+12)))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(l)+12)))
	C = eP
	D = c4
	H = base.I32_extend16_s(c4)
	I = base.I32_extend16_s(eP)
	bK = base.B2i32(c4 == 65535)
	goto D
E:
	if bK == 0 {
		goto aF
	}
	eR = bK
aG:
	bL = base.B2i32(C == 1)
	c5 = eR
	goto F
aF:
	eQ = base.B2i32(D != 1)
	if D != 1 {
		s = aw
		eW = eQ
		goto L
	}
	eR = eQ
	goto aG
G:
	if bL != 0 {
		c7 = bL
		goto i
	}
	eS = base.B2i32(C == 65535)
	if C == 65535 {
		c7 = eS
		goto i
	}
	c6 = eS
	goto H
I:
	m.StepsLeft = b - 1
	Fn656(m, c, l, y)
	a = m.M
	b = m.StepsLeft
	eT = 1
	is = m.G1
	if is == eT {
		S = c6
		T = l
		U = y
		V = C
		W = D
		X = H
		Y = I
		Z = c5
		aa = G
		ab = ak
		ac = al
		ad = aX
		ae = aY
		af = aZ
		ag = n
		ah = a0
		ai = o
		aj = eT
		goto b
	}
	goto J
K:
	if 0 < H {
		goto aH
	}
	eU = 0
	if eU < I {
		goto aI
	}
	eV = eU - y
aJ:
	if !(0 <= eV) {
		iv = 65535
		*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(iv)
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
		goto a
	}
aH:
	iw = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(iw)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
aI:
	eV = y
	goto aJ
M:
	bM = eW
	goto N
O:
	eX = base.B2i32(C != 1)
	if C != 1 {
		eZ = eX
		goto S
	}
	c8 = eX
	goto P
Q:
	eY = 1
	m.StepsLeft = b - 1
	Fn656(m, c, s, eY)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == eY {
		S = s
		T = l
		U = y
		V = c8
		W = D
		X = H
		Y = I
		Z = bM
		aa = G
		ab = ak
		ac = al
		ad = aX
		ae = aY
		af = aZ
		ag = n
		ah = a0
		ai = o
		aj = 2
		goto b
	}
	goto R
T:
	a1 = y>>31 | 1
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e1 < e0 {
		goto aK
	}
	if e0 < e1 {
		dc = D
		dd = G
		de = ak
		df = al
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iD = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto aL
	}
	c9 = A
aM:
	if c9 == 0 {
		da = D
		bP = G
		goto m
	}
	bN = 16
	e2 = c9
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s+bN)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+bN)))
	if uint32(bO) <= uint32(ax) {
		goto aO
	}
	a2 = l
	a3 = bO
	a4 = s
	a5 = ax
	a6 = A
	a7 = z
c:
	iH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(iH)
	dg = 0
	e8 = dg - a1
	if dg < I {
		goto aP
	}
	e9 = e8
aQ:
	if 0 < H {
		goto aR
	}
	dh = 65535
aS:
	fa = e9 + dh
	g = a2
	bQ = base.B2i32(fa&65534 == 0)
	ay = dg
	di = a3
	dj = dh
	e = a4
	J = a5
	E = a6
	K = a7
	p = fa
	v = a1
	w = e8
	L = c + 12
	goto U
aK:
	a2 = l
	a3 = D
	a4 = s
	a5 = G
	a6 = ak
	a7 = al
	goto c
g:
	a2 = s
	a3 = dc
	a4 = l
	a5 = dd
	a6 = de
	a7 = df
	goto c
m:
	if uint32(A) < uint32(z) {
		goto aT
	}
	if uint32(z) < uint32(A) {
		dc = da
		dd = bP
		de = A
		df = z
		goto g
	}
	if 0 < H {
		goto aU
	}
	e6 = -1
aV:
	db = 0
	iF = base.B2i32(db < I)
	if db < I {
		goto aW
	}
	e7 = a1
aX:
	if e6 != e7 {
		a2 = l
		a3 = iF
		a4 = s
		a5 = bP
		a6 = A
		a7 = z
		goto c
	}
	iG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(iG)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
aL:
	c9 = z
	goto aM
aO:
	iE = base.B2i32(uint32(bO) < uint32(ax))
	if uint32(bO) < uint32(ax) {
		dc = iE
		dd = ax
		de = A
		df = z
		goto g
	}
	e3 = e2 - 1
	e4 = 0
	e5 = base.B2i32(e3 == e4)
	if e5 == e4 {
		bN = bN + 4
		e2 = e3
		goto aN
	}
	da = e5
	bP = ax
	goto m
aT:
	a2 = l
	a3 = da
	a4 = s
	a5 = bP
	a6 = A
	a7 = z
	goto c
aU:
	e6 = 1
	goto aV
aW:
	e7 = db - a1
	goto aX
aP:
	e9 = a1
	goto aQ
aR:
	dh = 1
	goto aS
V:
	if bQ != 0 {
		O = s
		fF = bQ
		fG = di
		fH = H
		fI = dj
		goto ad
	}
	a8 = d + 28
	a9 = d + 24
	N = d + 12
	bR = d + 16
	am = d + 20
	goto W
X:
	m.StepsLeft = b - 1
	iK = Fn751(m, e, g, c, a8, a9, am, bR, N)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		S = a8
		T = g
		U = a9
		V = ay
		W = N
		X = bR
		Y = am
		Z = e
		aa = J
		ab = E
		ac = K
		ad = p
		ae = v
		af = w
		ag = n
		ah = L
		ai = o
		aj = 3
		goto b
	}
	t = iK
	goto Y
Z:
	if t == -1 {
		cI = a8
		cJ = g
		cK = a9
		cL = ay
		cM = N
		cN = t
		cO = am
		cP = J
		cQ = E
		cR = K
		bH = p
		cS = v
		cT = w
		cU = n
		cV = o
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fb = base.B2i32(ba == -1)
	if fb != 0 {
		b0 = fb
		b1 = ba
		goto aa
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ba != 0 {
		goto aY
	}
	dp = dk
	dq = N
aZ:
	fj = 0
	if uint32(t) <= uint32(q) {
		az = dp
		aA = fj
		bU = dq
		bV = t
		goto n
	}
	fk = dp + q - t
	fl = (t - q) << 2
	if fl != 0 {
		goto a0
	}
a1:
	az = fk
	aA = fj
	bU = dq
	bV = q - 1
n:
	an = aA + bV
	if uint32(q) <= uint32(an) {
		goto a2
	}
	bb = (q - an) & 3
	if bb == 0 {
		goto a3
	}
	fm = az - bb
	fn = 2
	fo = 12
	dr = az<<(uint(fn)%32) + c + fo
	ds = e + q<<(uint(fn)%32) + fo
	fp = bb
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = iO
	fq = 4
	fr = ds - fq
	dt = fp - 1
	if dt != 0 {
		dr = dr - fq
		ds = fr
		fp = dt
		goto a4
	}
	bW = fm
	bX = q - bb
	fs = fr
	ft = dt
	fu = fm
a5:
	if 4294967292 < uint32(an-q) {
		au = bW
		bt = g
		R = aA
		av = bX
		bu = fs
		bv = ft
		bw = q
		bx = an
		by = E
		bz = fu
		bA = p
		aU = dl
		aV = dm
		bB = n
		bC = o
		goto f
	}
	fv = 2
	fw = e + bX<<(uint(fv)%32)
	fx = bW<<(uint(fv)%32) + c
	fy = bW
	fz = bX
	bY = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = bY + fx
	fA = 12
	bd = bY + fw
	iP = *(*int32)(unsafe.Add(a, uint32(bd+fA)))
	*(*int32)(unsafe.Add(a, uint32(bc+fA))) = iP
	fB = 8
	iQ = *(*int32)(unsafe.Add(a, uint32(bd+fB)))
	*(*int32)(unsafe.Add(a, uint32(bc+fB))) = iQ
	bZ = 4
	iR = *(*int32)(unsafe.Add(a, uint32(bd+bZ)))
	*(*int32)(unsafe.Add(a, uint32(bc+bZ))) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = iS
	fC = bY - 16
	fD = fy - bZ
	du = fz - bZ
	if uint32(an) < uint32(du) {
		fy = fD
		fz = du
		bY = fC
		goto a6
	}
	au = fD
	bt = g
	R = aA
	av = du
	bu = fC
	bv = bc
	bw = bd
	bx = an
	by = fx
	bz = fw
	bA = p
	aU = dl
	aV = dm
	bB = n
	bC = o
	goto f
aY:
	fc = 2
	fd = 12
	dn = dk
	bS = ba
	do = dk<<(uint(fc)%32) + c + fd
	bT = ba<<(uint(fc)%32) + g + fd
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bS+t) <= uint32(q) {
		az = dn
		aA = bS
		bU = bT
		bV = t
		goto n
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(do))) = iN
	fe = 4
	ff = bT - fe
	fg = 1
	fh = dn - fg
	fi = bS - fg
	if fi != 0 {
		dn = fh
		bS = fi
		do = do - fe
		bT = ff
		goto a7
	}
	dp = fh
	dq = ff
	goto aZ
a0:
	base.MemoryFill(m, fk<<2+c+16, int32(0), fl)
	goto a1
a2:
	au = az
	bt = g
	R = aA
	av = q
	bu = bU
	bv = bV
	bw = q
	bx = an
	by = E
	bz = K
	bA = p
	aU = dl
	aV = dm
	bB = n
	bC = o
	goto f
a3:
	bW = az
	bX = q
	fs = bU
	ft = bb
	fu = K
	goto a5
ab:
	fE = 1
	m.StepsLeft = b - 1
	Fn656(m, c, e, fE)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == fE {
		S = b0
		T = g
		U = b1
		V = ay
		W = N
		X = t
		Y = am
		Z = e
		aa = J
		ab = E
		ac = K
		ad = p
		ae = v
		af = w
		ag = n
		ah = L
		ai = o
		aj = 4
		goto b
	}
	goto ac
ae:
	b2 = d + 28
	aB = 0
	x = d + 16
	P = d + 20
	ao = d + 24
	ap = d + 12
	goto af
ag:
	m.StepsLeft = b - 1
	iY = Fn751(m, e, g, c, b2, ao, P, x, ap)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		S = O
		T = g
		U = b2
		V = aB
		W = x
		X = P
		Y = ao
		Z = e
		aa = J
		ab = E
		ac = ap
		ad = p
		ae = v
		af = w
		ag = n
		ah = L
		ai = o
		aj = 5
		goto b
	}
	i = iY
	goto ah
ai:
	b3 = b2
	goto aj
ak:
	if b3 != 0 {
		cw = g
		aJ = b3
		aK = aB
		aL = x
		aM = P
		aN = ao
		aO = J
		aP = i
		aQ = ap
		aR = p
		aS = n
		aT = o
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = base.B2i32(fJ == -1)
	r = fJ
	goto al
am:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fK = base.B2i32(uint32(aD) < uint32(aC))
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i3 = base.B2i32(uint32(r+i) <= uint32(j))
	if uint32(r+i) <= uint32(j) {
		ar = aq
		dR = i3
		dS = x
		cg = P
		u = j
		as = r
		ch = i
		bi = fK
		dT = p
		at = aD
		bj = aC
		goto k
	}
	if r == 0 {
		goto a8
	}
	b4 = aq - 1
	if uint32(aD) < uint32(aC) {
		goto a9
	}
	fL = 1000000000
ba:
	dv = 1
	bf = r - dv
	b5 = *(*int32)(unsafe.Add(a, uint32(bf<<2+g)+16))
	*(*int32)(unsafe.Add(a, uint32(b4<<2+c)+16)) = fL - b5
	if bf == 0 {
		b9 = aq
		aE = bf
		aF = x
		F = b4
		bg = r
		aG = dv
		bh = b5
		goto h
	}
	if uint32(bf+i) <= uint32(j) {
		b9 = aq
		aE = bf
		aF = x
		F = b4
		bg = r
		aG = dv
		bh = b5
		goto h
	}
	dw = 2
	fM = 8
	b6 = aq<<(uint(dw)%32) + c + fM
	b7 = r - dw
	b8 = r<<(uint(dw)%32) + g + fM
	fN = b4
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 999999999 - i4
	fO = 1
	dx = b7 - fO
	fP = fN - fO
	if b7 == 0 {
		fT = b6
		fU = b8
		goto bc
	}
	fQ = 4
	fR = b8 - fQ
	fS = b6 - fQ
	if uint32(j) < uint32(b7+i) {
		b6 = fS
		b7 = dx
		b8 = fR
		fN = fP
		goto bb
	}
	fT = fS
	fU = fR
bc:
	fV = 1
	b9 = fT
	aE = dx + fV
	aF = fU
	F = fP
	bg = dx
	aG = fV
	bh = b5
h:
	if aE != 0 {
		dJ = b9
		ce = aE
		dK = aF
		cf = F
		dL = j
		dM = bg
		dN = aG
		dO = bh
		dP = aD
		dQ = aC
		goto j
	}
	i5 = base.B2i32(uint32(i) <= uint32(j))
	if uint32(i) <= uint32(j) {
		dJ = i5
		ce = aE
		dK = aF
		cf = F
		dL = j
		dM = bg
		dN = aG
		dO = bh
		dP = aD
		dQ = aC
		goto j
	}
	dy = 1
	dz = F - dy
	*(*int32)(unsafe.Add(a, uint32(dz<<2+c)+16)) = 1000000000 - aG
	ca = i - dy
	i6 = base.B2i32(uint32(ca) <= uint32(j))
	if uint32(ca) <= uint32(j) {
		dF = dz
		dG = i6
		dH = aF
		dI = ca
		goto o
	}
	cb = (i + (j ^ -1)) & 3
	if cb != 0 {
		goto bd
	}
	cc = dz
	dC = cb
	dD = ca
be:
	i7 = base.B2i32(uint32(i-j-2) < 3)
	if uint32(i-j-2) < 3 {
		dF = cc
		dG = i7
		dH = dC
		dI = dD
		goto o
	}
	fY = cc
	cd = cc<<2 + c
	fZ = dD
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 4294967292705032703
	*(*int64)(unsafe.Add(a, uint32(cd))) = hL
	*(*int64)(unsafe.Add(a, uint32(cd+8))) = hL
	f0 = cd - 16
	f1 = 4
	f2 = fY - f1
	dE = fZ - f1
	if uint32(j) < uint32(dE) {
		fY = f2
		cd = f0
		fZ = dE
		goto bf
	}
	dF = f2
	dG = f0
	dH = dC
	dI = dE
o:
	ar = dF
	dR = dG
	dS = dH
	cg = F
	u = j
	as = 0
	ch = j
	bi = dy
	dT = dI
	at = aD
	bj = aC
	goto k
a8:
	b9 = aq
	aE = 0
	aF = x
	F = aq
	bg = r
	aG = fK
	bh = p
	goto h
a9:
	fL = 999999999
	goto ba
bd:
	fW = cb ^ -1
	dA = F<<2 + c + 8
	fX = cb
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = 999999999
	dB = fX - 1
	if dB != 0 {
		dA = dA - 4
		fX = dB
		goto bg
	}
	cc = fW + F
	dC = dB
	dD = i + fW
	goto be
an:
	f3 = 1
	m.StepsLeft = b - 1
	Fn656(m, c, e, f3)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == f3 {
		S = O
		T = g
		U = be
		V = aB
		W = x
		X = P
		Y = ao
		Z = e
		aa = r
		ab = i
		ac = ap
		ad = p
		ae = v
		af = w
		ag = n
		ah = L
		ai = o
		aj = 6
		goto b
	}
	goto ao
ap:
	f4 = cf
	f5 = ce
	goto aq
ar:
	bk = as + ch
	if uint32(u) <= uint32(bk) {
		goto bh
	}
	bl = (u - bk) & 3
	if bl == 0 {
		goto bi
	}
	f6 = 2
	f7 = 12
	dU = ar<<(uint(f6)%32) + c + f7
	dV = e + u<<(uint(f6)%32) + f7
	f8 = bl
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = jd
	f9 = 4
	dW = f8 - 1
	if dW != 0 {
		dU = dU - f9
		dV = dV - f9
		f8 = dW
		goto bj
	}
	ci = ar - bl
	cj = u - bl
	ga = dW
bk:
	if 4294967292 < uint32(bk-u) {
		bo = ci
		bp = cj
		dY = ga
		dZ = u
		goto p
	}
	gb = 2
	gc = ci
	gd = cj
	ck = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = ck + (ci<<(uint(gb)%32) + c)
	ge = 12
	bn = ck + (e + cj<<(uint(gb)%32))
	je = *(*int32)(unsafe.Add(a, uint32(bn+ge)))
	*(*int32)(unsafe.Add(a, uint32(bm+ge))) = je
	gf = 8
	jf = *(*int32)(unsafe.Add(a, uint32(bn+gf)))
	*(*int32)(unsafe.Add(a, uint32(bm+gf))) = jf
	cl = 4
	jg = *(*int32)(unsafe.Add(a, uint32(bn+cl)))
	*(*int32)(unsafe.Add(a, uint32(bm+cl))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = jh
	gg = gc - cl
	dX = gd - cl
	if uint32(bk) < uint32(dX) {
		gc = gg
		gd = dX
		ck = ck - 16
		goto bl
	}
	bo = gg
	bp = dX
	dY = bm
	dZ = bn
p:
	bq = at - bj
	if as != 0 {
		goto bm
	}
	cn = bo
	aH = bp
	d7 = dY
	gs = dZ
	d8 = bk
	Q = bi
bn:
	gt = base.B2i32(uint32(at) < uint32(bq))
	if aH == 0 {
		goto bo
	}
	if aH&1 == 0 {
		goto bp
	}
	gu = 16
	gv = 1
	gw = aH - gv
	gx = 2
	d9 = *(*int32)(unsafe.Add(a, uint32(e+gu+gw<<(uint(gx)%32))))
	jj = base.B2i32(uint32(d9) < uint32(Q))
	gy = cn - gv
	if uint32(d9) < uint32(Q) {
		goto bq
	}
	gz = d9
br:
	*(*int32)(unsafe.Add(a, uint32(c+gu+gy<<(uint(gx)%32)))) = gz - Q
	co = gy
	ea = jj
	cp = gw
bs:
	if aH == 1 {
		aI = co
		bs = ea
		cu = d7
		cv = cp
		goto q
	}
	gA = 2
	gB = 12
	cq = e + cp<<(uint(gA)%32) + gB
	gC = co
	cr = co<<(uint(gA)%32) + c + gB
	cs = ea
	gD = cp
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cq)))
	ct = base.B2i32(uint32(eb) < uint32(cs))
	if uint32(eb) < uint32(cs) {
		goto bu
	}
	gE = eb
bv:
	*(*int32)(unsafe.Add(a, uint32(cr))) = gE - cs
	gF = 4
	ec = *(*int32)(unsafe.Add(a, uint32(cq-gF)))
	gG = base.B2i32(uint32(ec) < uint32(ct))
	if uint32(ec) < uint32(ct) {
		goto bw
	}
	gH = ec
bx:
	*(*int32)(unsafe.Add(a, uint32(cr-gF))) = gH - ct
	gI = 8
	gJ = 2
	gK = gC - gJ
	ed = gD - gJ
	if ed != 0 {
		cq = cq - gI
		gC = gK
		cr = cr - gI
		cs = gG
		gD = ed
		goto bt
	}
	aI = gK
	bs = gG
	cu = ct
	cv = ed
q:
	if uint32(at) < uint32(bq) {
		goto by
	}
	ee = bq
bz:
	jk = base.B2i32(aI == 0)
	if aI == 0 {
		cw = jk
		aJ = aI
		aK = ee
		aL = bs
		aM = cu
		aN = cv
		aO = gt
		aP = d8
		aQ = Q
		aR = bq
		aS = at
		aT = bj
		goto e
	}
	ef = L + aI<<2
	jl = *(*int32)(unsafe.Add(a, uint32(ef)))
	gL = jl - bs
	*(*int32)(unsafe.Add(a, uint32(ef))) = gL
	gM = ef
	gN = gL
	gO = ee
	gP = bs
	gQ = cu
	gR = cv
	gS = gt
	gT = d8
	gU = Q
	gV = bq
	goto as
bh:
	bo = ar
	bp = u
	dY = cg
	dZ = u
	goto p
bi:
	ci = ar
	cj = u
	ga = bl
	goto bk
bm:
	d0 = 2
	d1 = 12
	d2 = as<<(uint(d0)%32) + g + d1
	gh = bo
	gi = bp
	d3 = e + bp<<(uint(d0)%32) + d1
	d4 = bo<<(uint(d0)%32) + c + d1
	gj = as
	gk = bi
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(d3)))
	ji = *(*int32)(unsafe.Add(a, uint32(d2)))
	cm = ji + gk
	gl = base.B2i32(uint32(br) < uint32(cm))
	if uint32(br) < uint32(cm) {
		goto bB
	}
	gm = br
bC:
	*(*int32)(unsafe.Add(a, uint32(d4))) = gm - cm
	d5 = 4
	gn = d4 - d5
	d6 = 1
	gp = gi - d6
	gq = gh - d6
	gr = gj - d6
	if gr != 0 {
		d2 = d2 - d5
		gh = gq
		gi = gp
		d3 = d3 - d5
		d4 = gn
		gj = gr
		gk = gl
		goto bA
	}
	cn = gq
	aH = gp
	d7 = gn
	gs = br
	d8 = cm
	Q = gl
	goto bn
bB:
	gm = br + 1000000000
	goto bC
bo:
	aI = cn
	bs = Q
	cu = d7
	cv = gs
	goto q
bp:
	co = cn
	ea = Q
	cp = aH
	goto bs
bq:
	gz = 1000000000
	goto br
bu:
	gE = 1000000000
	goto bv
bw:
	gH = 1000000000
	goto bx
by:
	ee = 0
	goto bz
at:
	if O == e {
		goto bD
	}
	jo = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if 0 < jo {
		goto bE
	}
	gX = w
bF:
	ev = O
	ew = aJ
	cW = aK
	ex = aL
	ey = aM
	ez = aN
	eA = aO
	eB = aP
	eC = aQ
	eD = aR
	eE = v
	eF = w
	eG = aS
	eH = aT
	bI = gX
	goto l
bD:
	jn = int32(*(*int16)(unsafe.Add(a, uint32(O)+12)))
	if 0 < jn {
		goto bG
	}
	gW = -1
bH:
	ev = O
	ew = aJ
	cW = aK
	ex = aL
	ey = aM
	ez = aN
	eA = aO
	eB = aP
	eC = aQ
	eD = aR
	eE = v
	eF = w
	eG = aS
	eH = aT
	bI = gW
	goto l
bG:
	gW = 1
	goto bH
bE:
	gX = v
	goto bF
au:
	if R == 0 {
		goto bI
	}
	eg = 2
	eh = 12
	gY = au
	gZ = 0
	g0 = R
	g1 = av
	ei = e + av<<(uint(eg)%32) + eh
	ej = R<<(uint(eg)%32) + bt + eh
	ek = au<<(uint(eg)%32) + c + eh
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ej)))
	jr = *(*int32)(unsafe.Add(a, uint32(ei)))
	bD = jq + (jr + gZ)
	g2 = base.B2i32(999999999 < uint32(bD))
	if 999999999 < uint32(bD) {
		goto bK
	}
	g3 = bD
bL:
	*(*int32)(unsafe.Add(a, uint32(ek))) = g3
	el = 4
	g4 = ei - el
	g5 = ej - el
	g6 = ek - el
	em = 1
	g7 = gY - em
	g8 = g1 - em
	en = g0 - em
	if en != 0 {
		gY = g7
		gZ = g2
		g0 = en
		g1 = g8
		ei = g4
		ej = g5
		ek = g6
		goto bJ
	}
	cx = g7
	cy = g2
	eo = en
	aW = g8
	ep = g4
	g9 = g5
	eq = g6
	er = bD
bM:
	if aW == 0 {
		bG = cx
		cE = cy
		cF = eo
		cG = ep
		cH = g9
		goto r
	}
	if aW&1 == 0 {
		goto bN
	}
	ha = 16
	hb = 1
	hc = cx - hb
	hd = 2
	he = aW - hb
	js = *(*int32)(unsafe.Add(a, uint32(e+ha+he<<(uint(hd)%32))))
	bE = js + cy
	jt = base.B2i32(999999999 < uint32(bE))
	if 999999999 < uint32(bE) {
		goto bO
	}
	hf = bE
bP:
	*(*int32)(unsafe.Add(a, uint32(c+ha+hc<<(uint(hd)%32)))) = hf
	cz = hc
	es = jt
	hg = bE
	cA = he
bQ:
	if aW == 1 {
		bG = cz
		cE = es
		cF = hg
		cG = ep
		cH = cA
		goto r
	}
	hh = 2
	hi = 12
	hj = cz
	hk = es
	cB = e + cA<<(uint(hh)%32) + hi
	cC = cz<<(uint(hh)%32) + c + hi
	hl = cA
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = ju + hk
	jv = base.B2i32(999999999 < uint32(cD))
	if 999999999 < uint32(cD) {
		goto bS
	}
	hm = cD
bT:
	*(*int32)(unsafe.Add(a, uint32(cC))) = hm
	hn = 4
	jw = *(*int32)(unsafe.Add(a, uint32(cB-hn)))
	bF = jv + jw
	ho = base.B2i32(999999999 < uint32(bF))
	if 999999999 < uint32(bF) {
		goto bU
	}
	hp = bF
bV:
	*(*int32)(unsafe.Add(a, uint32(cC-hn))) = hp
	hq = 8
	hr = cB - hq
	hs = 2
	ht = hj - hs
	et = hl - hs
	if et != 0 {
		hj = ht
		hk = ho
		cB = hr
		cC = cC - hq
		hl = et
		goto bR
	}
	bG = ht
	cE = ho
	cF = hr
	cG = bF
	cH = et
r:
	hu = aU + aV
	if bG == 0 {
		cI = bG
		cJ = cE
		cK = cF
		cL = hu
		cM = cG
		cN = cH
		cO = eq
		cP = er
		cQ = by
		cR = bz
		bH = bA
		cS = aU
		cT = aV
		cU = bB
		cV = bC
		goto d
	}
	eu = L + bG<<2
	jx = *(*int32)(unsafe.Add(a, uint32(eu)))
	hv = jx + cE
	*(*int32)(unsafe.Add(a, uint32(eu))) = hv
	hw = eu
	hx = hv
	hy = cF
	hz = hu
	hA = cG
	hB = cH
	hC = eq
	hD = er
	goto av
bI:
	cx = au
	cy = 0
	eo = R
	aW = av
	ep = bu
	g9 = bv
	eq = bw
	er = bx
	goto bM
bK:
	g3 = bD - 1000000000
	goto bL
bN:
	cz = cx
	es = cy
	hg = eo
	cA = aW
	goto bQ
bO:
	hf = bE - 1000000000
	goto bP
bS:
	hm = cD - 1000000000
	goto bT
bU:
	hp = bF - 1000000000
	goto bV
aw:
	hE = cJ
	goto ax
ay:
	cX = c + 12
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if base.B2i32(hF != 65533)&base.B2i32(hF != 3) == 0 {
		goto bW
	}
	if 0 < bI {
		goto bX
	}
	hH = -2
bY:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(hH)
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eI != 0 {
		goto bZ
	}
	hI = 0
b0:
	hJ = cX
	eJ = hI
	hK = eI
	goto az
bW:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hG
	if !(hG < bI) {
		jB = 65533
		*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(jB)
		goto a
	}
	jA = 3
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(jA)
	goto a
bX:
	hH = 2
	goto bY
bZ:
	jC = *(*int32)(unsafe.Add(a, uint32(eI<<2+cX)))
	hI = jC
	goto b0
aA:
	m.StepsLeft = b - 1
	Fn752(m, c, 0, eJ, cW)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		S = hJ
		T = eJ
		U = hK
		V = cW
		W = ex
		X = ey
		Y = ez
		Z = e
		aa = eA
		ab = eB
		ac = eC
		ad = eD
		ae = eE
		af = eF
		ag = eG
		ah = L
		ai = eH
		aj = 7
		goto b
	}
	goto a
aB:
	m.G0 = d + 32
	goto aC
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gO, gP, gQ, gR, gS, I, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, c, V, eH, eI, eJ, ao, aR, eK, bx int32
	var eL, cp, aI, aJ, aS, eM, eN, g9, ha, hb, hc, hd, he, hf, h, hg int32
	var hh, eO, ds, eP, hi, eQ, by, bz, dt, aT, S, hj, hk, hl, du, a4 int32
	var hm, eR, hn, ho, eS, dv, dw, dx, hp, eT, dy, hq, hr, eU, cq, f int32
	var a5, hs, ht, cr, hu, hv, hw, bA, a6, hx, hy, eV, hz, bB, hA, eW int32
	var K, dz, hB, hC, hD, eX, cs, bC, W, hE, hF, hG, hH, bD, ct, bE int32
	var hI, eY, hJ, hK, cu, hL, eZ, hM, cv, dA, e0, hN, e1, e2, dB, e3 int32
	var a7, bF, hO, cw, hP, hQ, hR, bG, dC, hS, e4, e5, cx, hT, hU, hV int32
	var dD, hW, dE, e6, hX, bH, hY, hZ, e7, e8, cy, h0, bI, bJ, e9, h1 int32
	var fa, fb, cz, dF, cA, dG, dH, h2, h3, h4, fc, cB, dI, dJ, dK, fd int32
	var h5, fe, ff, dL, dM, dN, dO, dP, h6, fg, dQ, fh, fi, a8, fj, h7 int32
	var cC, aU, h8, h9, az, ia, ib, fk, cD, ic, id, bK, fl, fm, fn, fo int32
	var fp, fq, bL, bM, bN, bO, bP, bQ, bR, ie, fr, fs, ft, a9, ba, e int32
	var bS, bb, g, d, i, ig, ih, ii, ij, cE, L, ik, il, fu, fv, aK int32
	var bc, X, bd, dR, bT, im, fw, fx, in, io, ip, iq, cF, cG, aA, dS int32
	var ir, is, bU, aL, it, iu, iv, bV, iw, ix, iy, cH, iz, iA, iB, bW int32
	var iC, aB, iD, iE, fy, fz, bX, iF, iG, fA, cI, dT, iH, iI, cJ, cK int32
	var cL, cM, iJ, iK, fB, cN, dU, fC, cO, iL, fD, cP, dV, fE, fF, fG int32
	var fH, aM, be, aC, T, N, O, iM, bY, iN, bZ, iO, fI, fJ, iP, iQ int32
	var dW, fK, fL, fM, dX, dY, iR, dZ, d0, fN, d1, d2, bf, b0, iS, iT int32
	var iU, aV, iV, d3, fO, d4, cQ, b1, al, iW, iX, iY, b2, aD, iZ, fP int32
	var i0, i1, aW, i2, fQ, cR, aX, i3, fR, i4, i5, i6, cS, i7, i8, b3 int32
	var i9, ja, jb, cT, jc, fS, fT, cU, jd, cV, je, jf, fU, fV, fW, jg int32
	var jh, ji, jj, jk, fX, fY, cW, d5, E, ap, jl, fZ, f0, f1, aw, b4 int32
	var b5, f2, jm, f3, jn, jo, jp, jq, cX, cY, d6, jr, js, b6, bg, jt int32
	var ju, jv, aY, jw, d7, jx, jy, cZ, ax, aq, jz, b7, f4, jA, d8, c0 int32
	var c1, jB, jC, jD, d9, jE, c2, ea, c3, jF, eb, f5, jG, bh, c4, b8 int32
	var jH, f6, jI, jJ, jK, ec, jL, ed, jM, jN, jO, f7, b9, aN, aO, jP int32
	var aE, jQ, jR, f8, f9, ca, jS, jT, ga, ee, c5, jU, jV, cb, aF, aZ int32
	var a0, a1, jW, c6, gb, ef, eg, jX, gc, eh, ei, ej, ek, el, em, jY int32
	var gd, jZ, j0, ge, en, bi, gf, c7, am, an, j1, c8, j2, c9, gg, gh int32
	var gi, gj, eo, da, bj, gk, gl, j3, j4, cc, a2, cd, j5, j6, j7, ce int32
	var j8, j9, ka, kb, kc, db, dc, kd, ke, kf, gm, gn, a3, cf, kg, gp int32
	var dd, aP, kh, ki, gq, gr, cg, gs, kj, gt, ep, kk, kl, de, ch, ci int32
	var km, eq, gu, gv, gw, df, bk, aj, ar, as, at, kn, ko, kp, kq, cj int32
	var aG, kr, ks, kt, bl, ku, dg, kv, kw, kx, ck, ky, kz, kA, dh, kB int32
	var gx, di, er, kC, kD, kE, es, kF, gy, et, eu, dj, ev, dk, ew, dl int32
	var ex, ey, kG, kH, gz, ez, kI, gA, kJ, kK, gB, eA, cl, cm, bm, bn int32
	var bo, bp, bq, br, bs, kL, kM, cn, kN, kO, kP, dm, kQ, gC, dn, gD int32
	var kR, kS, gE, gF, gG, gH, ak, P, U, Y, Z, aa, ab, ac, ad, ae int32
	var kT, kU, do, kV, kW, kX, gI, kY, kZ, eB, k0, k1, k2, k3, eC, gJ int32
	var gK, k4, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var k5, k6, k7, k8, k9, la, J, lb, lc, ld int32
	var dp, le, lf, lg, lh, F, D, G, y, ay, H, Q, gL, co, dq, gM int64
	var aQ, aH, li, dr, gN, au, av, lj, eD, eE, eF, eG, bt, bu, bv, bw int64
	var af, ag, ah, ai, z, A, B, C int64
	_ = k1
	R = 0
	dp = 0
	gO = m.G1
	if gO == 2 {
		goto t
	}
	c = l0
	V = l1
	eH = R
	eI = R
	eJ = R
	ao = R
	aR = R
	eK = R
	bx = R
	eL = R
	cp = R
	aI = R
	aJ = R
	F = dp
	aS = R
	eM = R
	eN = R
	D = dp
	G = dp
	y = dp
u:
	g9 = m.G1
	if g9 == 2 {
		goto v
	}
	h = R
w:
	hg = m.G1
	if hg == 0 {
		goto x
	}
	by = eH
	bz = eI
	dt = eJ
	aT = eK
	S = eL
y:
	hj = m.G1
	if hj == 0 {
		goto z
	}
	du = dt
	a4 = eM
A:
	hm = m.G1
	if hm == 0 {
		goto B
	}
	dw = du
	dx = eN
C:
	hp = m.G1
	eT = 0
	if base.B2i32(hp == eT)|base.B2i32(h == eT) != 0 {
		goto D
	}
	eU = by
E:
	cq = dw
	f = dx
	a5 = eU
j:
	hs = m.G1
	if hs == 0 {
		goto F
	}
	cr = bz
G:
	hu = m.G1
	if hu == 0 {
		goto H
	}
	bA = cr
	a6 = cq
I:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(h == 1) != 0 {
		goto J
	}
	bB = bA
K:
	hA = m.G1
	if hA == 0 {
		goto L
	}
	K = bB
	dz = a6
k:
	hB = m.G1
	if hB == 0 {
		goto M
	}
	cs = dz
	bC = aT
	W = cp
N:
	hE = m.G1
	if hE == 0 {
		goto O
	}
	bD = a5
	ct = cs
	bE = bx
P:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	cu = ct
R:
	hL = m.G1
	if hL == 0 {
		goto S
	}
	cv = bD
	dA = cu
	e0 = bE
T:
	hN = m.G1
	if hN == 0 {
		goto U
	}
	e2 = e0
V:
	dB = cv
	e3 = dA
	a7 = bC
	bF = e2
W:
	hO = m.G1
	if hO != 0 {
		goto X
	}
	cw = base.B2i32(a7 == 0)
Y:
	hP = m.G1
	if hP == 0 {
		goto Z
	}
	bG = dB
	dC = cw
aa:
	hS = m.G1
	if hS|dC == 0 {
		goto ab
	}
	cx = dC
ac:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
	dD = bG
ae:
	hW = m.G1
	if hW == 0 {
		cB = dD
		dI = cx
		dJ = ao
		dK = a7
		fd = bF
		goto af
	}
	dE = dD
	e6 = cx
ag:
	hX = m.G1
	if hX == 0 {
		goto ah
	}
	cz = dE
	dF = e6
	cA = ao
	dG = a7
	dH = bF
ai:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	fc = cz
ak:
	cB = fc
	dI = dF
	dJ = cA
	dK = dG
	fd = dH
af:
	h5 = m.G1
	if h5 == 0 {
		goto al
	}
	ff = fd
am:
	dL = cB
	dM = dI
	dN = dJ
	dO = dK
	dP = ff
l:
	h6 = m.G1
	if h6 == 0 {
		goto an
	}
ao:
	fg = dL
	dQ = K
	fh = dM
	fi = dN
	a8 = dO
	fj = dP
ap:
	h7 = m.G1
	if h7 == 0 {
		goto aq
	}
	bL = fg
	bM = dQ
	bN = fh
	bO = fi
	bP = a8
	bQ = fj
	bR = W
c:
	ie = m.G1
	if ie == 0 {
		goto ar
	}
	fs = bN
	ft = aS
as:
	a9 = bL
	ba = bM
	e = fs
	bS = bO
	bb = bP
	g = bQ
	d = bR
	i = ft
d:
	ig = m.G1
	if ig == 0 {
		goto at
	}
	cE = bS
	L = aR
au:
	ik = m.G1
	if ik == 0 {
		goto av
	}
	fu = ba
	fv = cE
	aK = aI
aw:
	bc = a9
	X = fu
	bd = fv
	dR = bb
	bT = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = m.G1
	if im == 0 {
		goto ax
	}
	cF = bc
	cG = bd
	aA = dR
	dS = bT
ay:
	ir = m.G1
	if ir == 0 {
		goto az
	}
	bU = cG
	aL = dS
aA:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(h == 5) != 0 {
		goto aB
	}
	bV = cF
aC:
	iw = m.G1
	if iw == 0 {
		goto aD
	}
	cH = bU
aE:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
	bW = bV
aG:
	iC = m.G1
	if iC == 0 {
		goto aH
	}
	cI = X
	dT = cH
aI:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(h == 7) != 0 {
		goto aJ
	}
aK:
	cJ = bW
	cK = cI
	cL = dT
	cM = aL
g:
	iJ = m.G1
	if iJ == 0 {
		goto aL
	}
	fB = cK
aM:
	cN = cJ
	dU = fB
	fC = cL
	cO = cM
aN:
	iL = m.G1
	if iL == 0 {
		goto aO
	}
	fF = dU
	fG = fC
	fH = aA
aP:
	aM = cN
	be = fF
	aC = fG
	T = fH
	N = aK
	O = cO
h:
	iM = m.G1
	if iM != 0 {
		goto aQ
	}
	bY = base.B2i32(aM == 101)
aR:
	iN = m.G1
	if iN == 0 {
		goto aS
	}
	dX = bY
	dY = be
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	d1 = dX
	d2 = aM
	bf = dY
	b0 = L
aV:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 8) != 0 {
		goto aW
	}
	aV = d2
aX:
	iV = m.G1
	if iV == 0 {
		goto aY
	}
	fO = d1
aZ:
	d4 = fO
	cQ = aV
	b1 = bf
	al = b0
n:
	iW = m.G1
	if iW == 0 {
		goto a0
	}
	b2 = d4
	aD = aC
a1:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(h == 9) != 0 {
		goto a2
	}
	aW = cQ
a3:
	i2 = m.G1
	if i2 == 0 {
		goto a4
	}
	cR = b2
	aX = b1
a5:
	i3 = m.G1
	if cR != 0 {
		goto a6
	}
	fR = 1
a7:
	if fR != 0 {
		goto a8
	}
a9:
	i6 = m.G1
	if i6 != 0 {
		goto ba
	}
	cS = base.B2i32(i == 0)
bb:
	i7 = m.G1
	if i7 == 0 {
		goto bc
	}
	b3 = cS
bd:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(h == 11) != 0 {
		goto be
	}
	cT = aW
bf:
	jc = m.G1
	if cT != 0 {
		goto bg
	}
	fS = 1
bh:
	if fS == 0 {
		ak = b3
		P = cT
		U = aX
		Y = e
		Z = aD
		aa = al
		ab = T
		ac = g
		ad = N
		ae = O
		af = F
		ag = D
		ah = G
		ai = y
		goto b
	}
	fT = b3
	cU = cT
bi:
	jd = m.G1
	if jd != 0 {
		goto bj
	}
	cV = base.B2i32(g <= e)
bk:
	je = m.G1
	if je == 0 {
		goto bl
	}
	cW = cV
	d5 = aX
	E = aD
	ap = T
	ay = F
	H = G
bm:
	jl = m.G1
	if cW != 0 {
		goto bn
	}
	fZ = 1
bo:
	if fZ != 0 {
		goto bp
	}
	eh = cW
	ei = cU
	ej = d5
	ek = al
	el = N
	em = O
bq:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(h == 17) != 0 {
		goto br
	}
	ge = ei
bs:
	en = eh
	bi = ge
	gf = ej
	c7 = ek
	am = el
	an = em
bt:
	j1 = m.G1
	if j1 == 0 {
		goto bu
	}
	c8 = gf
	Q = D
bv:
	j2 = m.G1
	if j2 == 0 {
		goto bw
	}
	gh = en
	gi = ap
	gM = ay
	aQ = y
bx:
	gj = gh
	eo = bi
	da = c8
	bj = c7
	gk = gi
	gl = g
	aH = gM
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = m.G1
	if j3 == 0 {
		goto bz
	}
	cc = gj
	a2 = gk
	cd = gl
bA:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(h == 18) != 0 {
		goto bB
	}
	ce = eo
bC:
	j8 = m.G1
	if j8 == 0 {
		goto bD
	}
	db = cc
	dc = cd
bE:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(h == 19) != 0 {
		goto bF
	}
	gm = ce
bG:
	gn = db
	a3 = gm
	cf = dc
bH:
	kg = m.G1
	if kg == 0 {
		goto bI
	}
	dd = gn
	aP = da
bJ:
	kh = m.G1
	if kh == 0 {
		goto bK
	}
	ep = dd
bL:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(h == 20) != 0 {
		goto bM
	}
bN:
	de = ep
	ch = bj
	ci = a2
o:
	km = m.G1
	if km == 0 {
		goto bO
	}
	gv = de
	gw = aP
	gN = aH
bP:
	df = gv
	bk = a3
	aj = gw
	ar = ch
	as = ci
	at = cf
	au = gN
	av = aQ
i:
	kn = m.G1
	if kn == 0 {
		goto bQ
	}
	cj = df
	aG = e
bR:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(h == 21) != 0 {
		goto bS
	}
	bl = bk
bT:
	ku = m.G1
	if ku == 0 {
		goto bU
	}
	dg = cj
bV:
	kv = m.G1
	if kv == 0 {
		goto bW
	}
	ck = dg
bX:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(h == 22) != 0 {
		goto bY
	}
	dh = bl
bZ:
	kB = m.G1
	if dh != 0 {
		goto b0
	}
	gx = 1
b1:
	if gx == 0 {
		ak = ck
		P = dh
		U = aj
		Y = aG
		Z = E
		aa = ar
		ab = as
		ac = at
		ad = am
		ae = an
		af = au
		ag = Q
		ah = H
		ai = av
		goto b
	}
	di = ck
	er = dh
b2:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(h == 23) != 0 {
		goto b3
	}
	es = er
b4:
	kF = m.G1
	if kF == 0 {
		eA = di
		cl = es
		cm = aj
		bm = aG
		bn = E
		bo = ar
		bp = as
		bq = at
		br = am
		bs = an
		bt = au
		bu = Q
		bv = H
		bw = av
		goto b5
	}
	gy = di
	et = es
	eu = aj
	dj = aG
	ev = E
	dk = ar
	ew = as
	dl = at
	ex = am
	ey = an
	eD = au
	eE = Q
	eF = H
	eG = av
b6:
	kG = m.G1
	if kG == 0 {
		goto b7
	}
	ez = gy
b8:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(h == 24) != 0 {
		goto b9
	}
	gB = et
ca:
	eA = ez
	cl = gB
	cm = eu
	bm = dj
	bn = ev
	bo = dk
	bp = ew
	bq = dl
	br = ex
	bs = ey
	bt = eD
	bu = eE
	bv = eF
	bw = eG
b5:
	kL = m.G1
	if kL == 0 {
		goto cb
	}
	cn = eA
cc:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(h == 25) != 0 {
		goto cd
	}
	dm = cl
ce:
	kQ = m.G1
	if kQ == 0 {
		goto cf
	}
	gF = cn
	gG = dm
	gH = cm
cg:
	ak = gF
	P = gG
	U = gH
	Y = bm
	Z = bn
	aa = bo
	ab = bp
	ac = bq
	ad = br
	ae = bs
	af = bt
	ag = bu
	ah = bv
	ai = bw
b:
	kT = m.G1
	if kT == 0 {
		goto ch
	}
	do = ak
ci:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(h == 26) != 0 {
		goto cj
	}
	gI = do
ck:
	kY = m.G1
	if kY == 0 {
		goto cl
	}
	eB = gI
cm:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(h == 27) != 0 {
		goto cn
	}
p:
	k3 = m.G1
	if k3 == 0 {
		goto co
	}
	gJ = U
cp:
	gK = gJ
cq:
	k4 = m.G1
	if k4 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 96
	gS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(I)))
	gU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(I)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	g2 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(I)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(I)+48))
	le = *(*int64)(unsafe.Add(a, uint32(I)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(I)+60))
	g6 = *(*int32)(unsafe.Add(a, uint32(I)+64))
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+68))
	lf = *(*int64)(unsafe.Add(a, uint32(I)+72))
	lg = *(*int64)(unsafe.Add(a, uint32(I)+80))
	lh = *(*int64)(unsafe.Add(a, uint32(I)+88))
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = gT
	V = g8
	eH = gV
	eI = gU
	eJ = gW
	ao = gX
	aR = gY
	eK = gZ
	bx = g0
	eL = g1
	cp = g2
	aI = g3
	aJ = g4
	F = le
	aS = g5
	eM = g6
	eN = g7
	D = lf
	G = lg
	y = lh
	goto u
a:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = x
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(J)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = w
	*(*int64)(unsafe.Add(a, uint32(J)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(J)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(J)+88)) = C
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 96
	m.StepsLeft = b
	return 0
v:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	h = hf
	goto w
x:
	hh = m.G0
	eO = hh - 16
	m.G0 = eO
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = hi
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	by = ds
	bz = eQ
	dt = base.B2i32(eQ == 0)
	aT = eP
	S = eO
	goto y
z:
	if dt == 0 {
		goto cs
	}
ct:
	hk = *(*int32)(unsafe.Add(a, uint32(aT)))
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	du = base.B2i32(hl == 0)
	a4 = hk
	goto A
cs:
	if 1 < uint32(bz&255-5) {
		gK = bz
		goto cq
	}
	goto ct
B:
	if du != 0 {
		goto cu
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+20)))
	hn = base.B2i32(eR != 2)
	if eR == 2 {
		cq = hn
		f = 1
		a5 = 5
		goto j
	}
cu:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(by)+8)))
	eS = 0
	dv = base.B2i32(ho == eS)
	if dv != eS {
		dw = dv
		dx = 0
		goto C
	}
	cq = dv
	f = 1
	a5 = 0
	goto j
D:
	dy = 0
	m.StepsLeft = b - 1
	hq = Fn2349(m, by, dy, dy)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		j = V
		k = by
		l = bz
		n = dw
		o = ao
		p = aR
		q = aT
		r = bx
		s = cp
		t = aI
		u = aJ
		z = F
		v = aS
		w = dx
		A = D
		B = G
		C = y
		x = dy
		goto a
	}
	eU = hq
	goto E
F:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = ht
	goto G
H:
	if cr != 0 {
		K = cr
		dz = cq
		goto k
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = hw
	a6 = hv
	goto I
J:
	m.StepsLeft = b - 1
	hy = Fn2342(m, bA, bA, a6)
	a = m.M
	b = m.StepsLeft
	eV = 1
	hz = m.G1
	if hz == eV {
		j = V
		k = a5
		l = bA
		n = a6
		o = ao
		p = aR
		q = aT
		r = bx
		s = cp
		t = aI
		u = aJ
		z = F
		v = aS
		w = f
		A = D
		B = G
		C = y
		x = eV
		goto a
	}
	bB = hy
	goto K
L:
	if bB != 0 {
		K = bB
		dz = a6
		goto k
	}
	eW = 0
	bL = 1
	bM = bB
	bN = a6
	bO = ao
	bP = aT
	bQ = eW
	bR = eW
	goto c
M:
	hC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cs = eX | a5
	bC = eX
	W = hD
	goto N
O:
	if cs != 0 {
		cv = a5
		dA = cs
		e0 = bx
		goto T
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+36))
	bD = 7
	ct = hH
	bE = 0
	goto P
Q:
	eY = 0
	m.StepsLeft = b - 1
	hJ = Fn2350(m, K, ct, eY, eY)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		j = V
		k = bD
		l = K
		n = ct
		o = ao
		p = aR
		q = bC
		r = bE
		s = W
		t = aI
		u = aJ
		z = F
		v = aS
		w = f
		A = D
		B = G
		C = y
		x = 2
		goto a
	}
	cu = hJ
	goto R
S:
	eZ = base.B2i32(cu == 7)
	if cu == 7 {
		bL = bD
		bM = K
		bN = eZ
		bO = ao
		bP = bC
		bQ = bE
		bR = W
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = bD
	e3 = eZ
	a7 = hM
	bF = bE
	goto W
U:
	e1 = 0
	if cv != 0 {
		bL = cv
		bM = K
		bN = dA
		bO = ao
		bP = bC
		bQ = e1
		bR = W
		goto c
	}
	e2 = e1
	goto V
X:
	cw = e3
	goto Y
Z:
	if cw != 0 {
		hR = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
		bG = c + 12
		dC = hR
		goto aa
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = dB
	dQ = hQ
	fh = cw
	fi = ao
	a8 = a7
	fj = bF
	goto ap
ab:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	e5 = base.B2i32(1 < uint32(e4))
	if 1 < uint32(e4) {
		dE = bG
		e6 = e5
		goto ag
	}
	cx = e5
	goto ac
ad:
	m.StepsLeft = b - 1
	hU = Fn2349(m, K, 2, bG)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		j = V
		k = bG
		l = K
		n = cx
		o = ao
		p = aR
		q = a7
		r = bF
		s = W
		t = aI
		u = aJ
		z = F
		v = aS
		w = f
		A = D
		B = G
		C = y
		x = 3
		goto a
	}
	dD = hU
	goto ae
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+56))
	e7 = *(*int32)(unsafe.Add(a, uint32(hZ)+40))
	e8 = 16711935
	cy = base.I32_rotr(e7&e8, int32(8))
	*(*int32)(unsafe.Add(a, uint32(dE))) = cy | base.I32_rotr(e7, int32(24))&e8
	h0 = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(h0)+528))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)+104))
	h1 = base.B2i32(bI <= e9)
	if bI <= e9 {
		dL = bJ
		dM = h1
		dN = bI
		dO = bH
		dP = cy
		goto l
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+6)))
	fb = base.B2i32(fa == 0)
	if fa == 0 {
		dL = bJ
		dM = fb
		dN = bI
		dO = bH
		dP = cy
		goto l
	}
	cz = bJ
	dF = fb
	cA = bI
	dG = bH
	dH = cy
	goto ai
aj:
	m.StepsLeft = b - 1
	h3 = Fn2351(m, cz, cA)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		j = V
		k = cz
		l = K
		n = dF
		o = cA
		p = aR
		q = dG
		r = dH
		s = W
		t = aI
		u = aJ
		z = F
		v = aS
		w = f
		A = D
		B = G
		C = y
		x = 4
		goto a
	}
	fc = h3
	goto ak
al:
	fe = 0
	if cB != 0 {
		bL = cB
		bM = K
		bN = dI
		bO = dJ
		bP = dK
		bQ = fe
		bR = W
		goto c
	}
	ff = fe
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto ao
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h9)+36))
	ia = *(*int32)(unsafe.Add(a, uint32(cC)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+5)))
	fk = base.B2i32(ib == 5)
	if fk == 0 {
		goto cv
	}
	fo = base.B2i32(az != aU)
	if az != aU {
		fp = cC
		fq = fo
		goto q
	}
	a9 = 0
	ba = cC
	e = az
	bS = fo
	bb = a8
	g = az
	d = W
	i = 1
	goto d
q:
	a9 = 8
	ba = fp
	e = az
	bS = fq
	bb = a8
	g = aU
	d = W
	i = fk
	goto d
cv:
	cD = 0
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	if ic == cD {
		goto cw
	}
	bK = cD
cx:
	fl = 0
	fm = base.B2i32(bK == fl)
	if fm == fl {
		goto cy
	}
	fn = base.B2i32(az != aU)
	if az != aU {
		fp = bK
		fq = fn
		goto q
	}
	a9 = cD
	ba = bK
	e = az
	bS = fn
	bb = a8
	g = aU
	d = W
	i = 0
	goto d
cw:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	bK = base.B2i32(id == 0)
	goto cx
cy:
	a9 = cD
	ba = bK
	e = az
	bS = fm
	bb = a8
	g = aU
	d = W
	i = 0
	goto d
ar:
	fr = 0
	fs = fr
	ft = fr
	goto as
at:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+48))
	cE = base.B2i32(V == 0)
	L = ij
	goto au
av:
	if cE != 0 {
		aM = a9
		be = ba
		aC = cE
		T = bb
		N = aI
		O = aJ
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fu = il
	fv = 1
	aK = base.B2i32(V < 0)
	goto aw
ax:
	fw = base.B2i32(uint32(L) < uint32(X))
	if uint32(L) < uint32(X) {
		aM = bc
		be = X
		aC = fw
		T = bd
		N = aK
		O = bT
		goto h
	}
	if bc != 0 {
		aM = bc
		be = X
		aC = fw
		T = bd
		N = aK
		O = bT
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, _consts[0]))
	in = *(*int32)(unsafe.Add(a, uint32(c)+28))
	io = *(*int32)(unsafe.Add(a, uint32(in)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+36))
	iq = base.I32_div_u_s(fx, ip)
	cF = 0
	cG = base.B2i32(iq+1 == X)
	aA = bd
	dS = fx
	goto ay
az:
	if cG != 0 {
		cN = cF
		dU = X
		fC = cG
		cO = dS
		goto aN
	}
	is = *(*int32)(unsafe.Add(a, uint32(a4)+220))
	bU = is
	aL = S + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	iu = m.T0[bU].(func(*base.Module, int32, int32, int32, int32) int32)(m, a4, X, aL, 2)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		j = V
		k = cF
		l = X
		n = e
		o = bU
		p = L
		q = aA
		r = g
		s = d
		t = aK
		u = aL
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 5
		goto a
	}
	bV = iu
	goto aC
aD:
	if bV != 0 {
		cJ = bV
		cK = X
		cL = bU
		cM = aL
		goto g
	}
	ix = *(*int32)(unsafe.Add(a, uint32(S)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	cH = iy
	goto aE
aF:
	m.StepsLeft = b - 1
	iA = Fn2352(m, c, X, cH, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		j = V
		k = bV
		l = X
		n = e
		o = cH
		p = L
		q = aA
		r = g
		s = d
		t = aK
		u = aL
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 6
		goto a
	}
	bW = iA
	goto aG
aH:
	aB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	iD = base.B2i32(aB == 0)
	if aB == 0 {
		cJ = bW
		cK = aB
		cL = iD
		cM = aL
		goto g
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	fy = 0
	fz = base.B2i32(iE&32 == fy)
	if fz != fy {
		cI = aB
		dT = fz
		goto aI
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(bX)+144))
	*(*int32)(unsafe.Add(a, uint32(bX)+144)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	fA = iG - 1
	*(*int32)(unsafe.Add(a, uint32(bX)+128)) = fA
	cJ = bW
	cK = aB
	cL = bX
	cM = fA
	goto g
aJ:
	m.StepsLeft = b - 1
	Fn2319(m, cI)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		j = V
		k = bW
		l = cI
		n = e
		o = dT
		p = L
		q = aA
		r = g
		s = d
		t = aK
		u = aL
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 7
		goto a
	}
	goto aK
aL:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fB = iK
	goto aM
aO:
	fD = 1
	cP = dU + fD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cP
	dV = aA + fD
	if aK != 0 {
		bc = cN
		X = cP
		bd = dV
		dR = aA
		bT = cO
		goto m
	}
	fE = base.B2i32(aA < V)
	if aA < V {
		bc = cN
		X = cP
		bd = dV
		dR = fE
		bT = cO
		goto m
	}
	fF = cP
	fG = dV
	fH = fE
	goto aP
aQ:
	bY = V
	goto aR
aS:
	if bY != 0 {
		fL = bY
		fM = be
		goto r
	}
	if aM != 0 {
		ak = bY
		P = aM
		U = be
		Y = e
		Z = aC
		aa = L
		ab = T
		ac = g
		ad = N
		ae = O
		af = F
		ag = D
		ah = G
		ai = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L - bZ + 1
	iO = base.B2i32(uint32(L) < uint32(bZ))
	if uint32(L) < uint32(bZ) {
		fL = iO
		fM = bZ
		goto r
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fJ != 0 {
		ak = fJ
		P = fI
		U = bZ
		Y = e
		Z = aC
		aa = L
		ab = T
		ac = g
		ad = N
		ae = O
		af = F
		ag = D
		ah = G
		ai = y
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	fK = *(*int32)(unsafe.Add(a, uint32(dW)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fK
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(dW)+96)) = c
	ak = fK
	P = fI
	U = dW
	Y = e
	Z = aC
	aa = L
	ab = T
	ac = g
	ad = N
	ae = O
	af = F
	ag = D
	ah = G
	ai = y
	goto b
r:
	dX = fL
	dY = fM
	goto aT
aU:
	if L != 0 {
		d4 = dX
		cQ = aM
		b1 = dY
		al = L
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	*(*int32)(unsafe.Add(a, uint32(d0)+48)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = fN
	d1 = fN
	d2 = dZ
	bf = d0
	b0 = 1
	goto aV
aW:
	m.StepsLeft = b - 1
	iT = Fn2353(m, bf)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		j = d1
		k = d2
		l = bf
		n = e
		o = aC
		p = b0
		q = T
		r = g
		s = d
		t = N
		u = O
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 8
		goto a
	}
	aV = iT
	goto aX
aY:
	d3 = base.B2i32(aV == 101)
	if aV == 101 {
		d4 = d3
		cQ = aV
		b1 = bf
		al = b0
		goto n
	}
	if aV != 0 {
		ak = d3
		P = aV
		U = bf
		Y = e
		Z = aC
		aa = b0
		ab = T
		ac = g
		ad = N
		ae = O
		af = F
		ag = D
		ah = G
		ai = y
		goto b
	}
	fO = d3
	goto aZ
a0:
	iX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = iY + 1
	aD = iX
	goto a1
a2:
	fP = 1
	m.StepsLeft = b - 1
	i0 = Fn2354(m, aD, fP, b2)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == fP {
		j = b2
		k = cQ
		l = b1
		n = e
		o = aD
		p = al
		q = T
		r = g
		s = d
		t = N
		u = O
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 9
		goto a
	}
	aW = i0
	goto a3
a4:
	if aW != 0 {
		ak = b2
		P = aW
		U = b1
		Y = e
		Z = aD
		aa = al
		ab = T
		ac = g
		ad = N
		ae = O
		af = F
		ag = D
		ah = G
		ai = y
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = base.B2i32(fQ == 0)
	aX = fQ
	goto a5
a6:
	fR = i3
	goto a7
a8:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 10) != 0 {
		goto cz
	}
cA:
	goto a9
cz:
	m.StepsLeft = b - 1
	Fn2355(m, aX)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		j = cR
		k = aW
		l = aX
		n = e
		o = aD
		p = al
		q = T
		r = g
		s = d
		t = N
		u = O
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 10
		goto a
	}
	goto cA
ba:
	cS = cR
	goto bb
bc:
	if cS != 0 {
		fT = cS
		cU = aW
		goto bi
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b3 = i8
	goto bd
be:
	m.StepsLeft = b - 1
	ja = Fn2356(m, b3, 2)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		j = b3
		k = aW
		l = aX
		n = e
		o = aD
		p = al
		q = T
		r = g
		s = d
		t = N
		u = O
		z = F
		v = i
		w = f
		A = D
		B = G
		C = y
		x = 11
		goto a
	}
	cT = ja
	goto bf
bg:
	fS = jc
	goto bh
bj:
	cV = fT
	goto bk
bl:
	if cV != 0 {
		gy = cV
		et = cU
		eu = aX
		dj = e
		ev = aD
		dk = al
		ew = T
		dl = g
		ex = N
		ey = O
		eD = F
		eE = D
		eF = G
		eG = y
		goto b6
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d)+64))
	fU = base.I32_div_s(g, e)
	fV = 1
	fW = base.I32_div_s(al+fU-fV, fU)
	jg = *(*int32)(unsafe.Add(a, _consts[0]))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+36))
	jk = base.I32_div_u_s(jg, jj)
	fX = fW - base.B2i32(fW == jk+fV)
	fY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cW = base.B2i32(uint32(fY) < uint32(fX))
	d5 = fX
	E = jf
	ap = fY
	ay = base.I64_extend_i32_s(al)
	H = base.I64_extend_i32_s(e)
	goto bm
bn:
	fZ = jl
	goto bo
bp:
	f0 = cW
	f1 = cU
	aw = d5
	b4 = al
	b5 = N
	f2 = O
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = m.G1
	if jm == 0 {
		goto cC
	}
	cX = f0
	cY = f1
	d6 = f2
cD:
	jr = m.G1
	if jr == 0 {
		goto cE
	}
	b6 = cX
	bg = d6
cF:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(h == 12) != 0 {
		goto cG
	}
	aY = cY
cH:
	jw = m.G1
	if jw == 0 {
		goto cI
	}
	cZ = b6
	ax = b4
	aq = b5
cJ:
	jz = m.G1
	if jz == 0 {
		goto cK
	}
	c0 = cZ
	c1 = bg
cL:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 13) != 0 {
		goto cM
	}
	d9 = aY
cN:
	jE = m.G1
	if jE == 0 {
		b9 = c0
		aN = d9
		aO = c1
		goto e
	}
	c2 = c0
	ea = d9
	c3 = c1
s:
	jF = m.G1
	if jF == 0 {
		goto cO
	}
	bh = c2
	c4 = ea
	b8 = c3
cP:
	jH = m.G1
	if bh != 0 {
		goto cQ
	}
	f6 = 1
cR:
	if f6 != 0 {
		goto cS
	}
	ed = c4
cT:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(h == 15) != 0 {
		goto cU
	}
	f7 = ed
cV:
	b9 = bh
	aN = f7
	aO = b8
e:
	jP = m.G1
	if jP == 0 {
		goto cW
	}
	ee = b9
	c5 = ax
cX:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(h == 16) != 0 {
		goto cY
	}
cZ:
	cb = ee
	aF = aN
	aZ = c5
	a0 = aq
	a1 = aO
f:
	jW = m.G1
	if jW|aF == 0 {
		goto c0
	}
	ef = cb
	eg = aw
c1:
	jX = m.G1
	if aF != 0 {
		goto c2
	}
	gc = 1
c3:
	if gc == 0 {
		en = ef
		bi = aF
		gf = eg
		c7 = aZ
		am = a0
		an = a1
		goto bt
	}
	eh = ef
	ei = aF
	ej = eg
	ek = aZ
	el = a0
	em = a1
	goto bq
cC:
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+36))
	jq = base.I32_div_u_s(f3, jp)
	cX = base.B2i32(aw == jq+1)
	cY = 0
	d6 = f3
	goto cD
cE:
	if cX != 0 {
		cb = cX
		aF = cY
		aZ = b4
		a0 = b5
		a1 = d6
		goto f
	}
	js = *(*int32)(unsafe.Add(a, uint32(d)+220))
	b6 = js
	bg = S + 8
	goto cF
cG:
	m.StepsLeft = b - 1
	ju = m.T0[b6].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aw, bg, 0)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		j = b6
		k = cY
		l = aw
		n = e
		o = E
		p = b4
		q = ap
		r = g
		s = d
		t = b5
		u = bg
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 12
		goto a
	}
	aY = ju
	goto cH
cI:
	if aY != 0 {
		cb = b6
		aF = aY
		aZ = b4
		a0 = b5
		a1 = bg
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+28)))
	cZ = base.B2i32(jy&4 == 0)
	ax = jx
	aq = d7
	goto cJ
cK:
	if cZ != 0 {
		c2 = cZ
		ea = aY
		c3 = bg
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	f4 = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	jA = base.B2i32(uint32(b7) < uint32(f4))
	if uint32(b7) < uint32(f4) {
		c2 = jA
		ea = aY
		c3 = b7
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+104))
	if d8 != 0 {
		c0 = d8
		c1 = b7
		goto cL
	}
	b9 = d8
	aN = 0
	aO = b7
	goto e
cM:
	m.StepsLeft = b - 1
	jC = Fn2357(m, aq)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		j = c0
		k = aY
		l = aw
		n = e
		o = E
		p = ax
		q = ap
		r = g
		s = d
		t = aq
		u = c1
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 13
		goto a
	}
	d9 = jC
	goto cN
cO:
	eb = *(*int32)(unsafe.Add(a, uint32(ax)+44))
	if eb != 0 {
		b9 = c2
		aN = eb
		aO = c3
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)+156))
	jG = *(*int32)(unsafe.Add(a, uint32(ax)+168))
	bh = base.B2i32(uint32(f5) <= uint32(jG))
	c4 = eb
	b8 = f5
	goto cP
cQ:
	f6 = jH
	goto cR
cS:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(h == 14) != 0 {
		goto c4
	}
	ec = c4
c5:
	jL = m.G1
	if jL == 0 {
		b9 = bh
		aN = ec
		aO = b8
		goto e
	}
	ed = ec
	goto cT
c4:
	m.StepsLeft = b - 1
	jJ = Fn2358(m, aq)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		j = bh
		k = c4
		l = aw
		n = e
		o = E
		p = ax
		q = ap
		r = g
		s = d
		t = aq
		u = b8
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 14
		goto a
	}
	ec = jJ
	goto c5
cU:
	m.StepsLeft = b - 1
	jN = Fn2359(m, aq)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		j = bh
		k = ed
		l = aw
		n = e
		o = E
		p = ax
		q = ap
		r = g
		s = d
		t = aq
		u = b8
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 15
		goto a
	}
	f7 = jN
	goto cV
cW:
	aE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jQ = base.B2i32(aE == 0)
	if aE == 0 {
		cb = jQ
		aF = aN
		aZ = aE
		a0 = aq
		a1 = aO
		goto f
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+28)))
	f8 = 0
	f9 = base.B2i32(jR&32 == f8)
	if f9 != f8 {
		ee = f9
		c5 = aE
		goto cX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(ca)+144))
	*(*int32)(unsafe.Add(a, uint32(ca)+144)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	ga = jT - 1
	*(*int32)(unsafe.Add(a, uint32(ca)+128)) = ga
	cb = ga
	aF = aN
	aZ = aE
	a0 = ca
	a1 = aO
	goto f
cY:
	m.StepsLeft = b - 1
	Fn2319(m, c5)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		j = ee
		k = aN
		l = aw
		n = e
		o = E
		p = c5
		q = ap
		r = g
		s = d
		t = aq
		u = aO
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 16
		goto a
	}
	goto cZ
c0:
	c6 = aw + 1
	gb = base.B2i32(uint32(c6) <= uint32(ap))
	if uint32(c6) <= uint32(ap) {
		f0 = gb
		f1 = aF
		aw = c6
		b4 = aZ
		b5 = a0
		f2 = a1
		goto cB
	}
	ef = gb
	eg = c6
	goto c1
c2:
	gc = jX
	goto c3
br:
	gd = 1
	m.StepsLeft = b - 1
	jZ = Fn2360(m, d, 0, gd)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == gd {
		j = eh
		k = ei
		l = ej
		n = e
		o = E
		p = ek
		q = ap
		r = g
		s = d
		t = el
		u = em
		z = ay
		v = i
		w = f
		A = D
		B = H
		C = y
		x = 17
		goto a
	}
	ge = jZ
	goto bs
bu:
	c8 = base.B2i32(bi == 0)
	Q = ay * H
	goto bv
bw:
	if bi != 0 {
		df = en
		bk = bi
		aj = c8
		ar = c7
		as = ap
		at = g
		au = ay
		av = y
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	gL = base.I64_extend_i32_s(g + c9)
	if Q < gL {
		goto c6
	}
	co = gL
c7:
	dq = base.I64_extend_i32_s(e + c9)
	gg = base.B2i32(co <= dq)
	if co <= dq {
		df = gg
		bk = bi
		aj = c8
		ar = c7
		as = c9
		at = g
		au = dq
		av = co
		goto i
	}
	gh = gg
	gi = c9
	gM = dq
	aQ = co
	goto bx
c6:
	co = Q
	goto c7
bz:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	li = base.I64_div_s(aH, H)
	j4 = *(*int32)(unsafe.Add(a, uint32(a4)+220))
	cc = j4
	a2 = base.I32_wrap_i64(li) + 1
	cd = S + 8
	goto bA
bB:
	m.StepsLeft = b - 1
	j6 = m.T0[cc].(func(*base.Module, int32, int32, int32, int32) int32)(m, a4, a2, cd, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		j = cc
		k = eo
		l = da
		n = e
		o = E
		p = bj
		q = a2
		r = cd
		s = d
		t = am
		u = an
		z = aH
		v = i
		w = f
		A = Q
		B = H
		C = aQ
		x = 18
		goto a
	}
	ce = j6
	goto bC
bD:
	if ce != 0 {
		gn = cc
		a3 = ce
		cf = cd
		goto bH
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(E)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	db = kc
	dc = ka
	goto bE
bF:
	m.StepsLeft = b - 1
	ke = m.T0[db].(func(*base.Module, int32, int32, int32, int64) int32)(m, E, dc, e, aH)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		j = db
		k = ce
		l = da
		n = e
		o = E
		p = bj
		q = a2
		r = dc
		s = d
		t = am
		u = an
		z = aH
		v = i
		w = f
		A = Q
		B = H
		C = aQ
		x = 19
		goto a
	}
	gm = ke
	goto bG
bI:
	gp = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dd = base.B2i32(gp == 0)
	aP = gp
	goto bJ
bK:
	if dd != 0 {
		de = dd
		ch = bj
		ci = a2
		goto o
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+28)))
	gq = 0
	gr = base.B2i32(ki&32 == gq)
	if gr != gq {
		ep = gr
		goto bL
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(cg)+144))
	*(*int32)(unsafe.Add(a, uint32(cg)+144)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = gs
	kj = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	gt = kj - 1
	*(*int32)(unsafe.Add(a, uint32(cg)+128)) = gt
	de = gt
	ch = gs
	ci = cg
	goto o
bM:
	m.StepsLeft = b - 1
	Fn2319(m, aP)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		j = ep
		k = a3
		l = aP
		n = e
		o = E
		p = bj
		q = a2
		r = cf
		s = d
		t = am
		u = an
		z = aH
		v = i
		w = f
		A = Q
		B = H
		C = aQ
		x = 20
		goto a
	}
	goto bN
bO:
	eq = base.B2i32(a3 == 0)
	if a3 != 0 {
		df = de
		bk = a3
		aj = eq
		ar = ch
		as = ci
		at = cf
		au = aH
		av = aQ
		goto i
	}
	dr = aH + H
	gu = base.B2i32(dr < aQ)
	if dr < aQ {
		gj = gu
		eo = a3
		da = eq
		bj = ch
		gk = ci
		gl = cf
		aH = dr
		goto by
	}
	gv = gu
	gw = eq
	gN = dr
	goto bP
bQ:
	ko = base.B2i32(aj == 0)
	if aj == 0 {
		ak = ko
		P = bk
		U = aj
		Y = e
		Z = E
		aa = ar
		ab = as
		ac = at
		ad = am
		ae = an
		af = au
		ag = Q
		ah = H
		ai = av
		goto b
	}
	kp = *(*int32)(unsafe.Add(a, uint32(E)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+24))
	cj = kq
	aG = S + 8
	goto bR
bS:
	m.StepsLeft = b - 1
	ks = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, E, aG)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		j = cj
		k = bk
		l = aj
		n = aG
		o = E
		p = ar
		q = as
		r = at
		s = d
		t = am
		u = an
		z = au
		v = i
		w = f
		A = Q
		B = H
		C = av
		x = 21
		goto a
	}
	bl = ks
	goto bT
bU:
	if bl != 0 {
		ak = cj
		P = bl
		U = aj
		Y = aG
		Z = E
		aa = ar
		ab = as
		ac = at
		ad = am
		ae = an
		af = au
		ag = Q
		ah = H
		ai = av
		goto b
	}
	lj = *(*int64)(unsafe.Add(a, uint32(S)+8))
	dg = base.B2i32(lj <= Q)
	goto bV
bW:
	if dg != 0 {
		di = dg
		er = bl
		goto b2
	}
	kw = *(*int32)(unsafe.Add(a, uint32(E)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+16))
	ck = kx
	goto bX
bY:
	m.StepsLeft = b - 1
	kz = m.T0[ck].(func(*base.Module, int32, int64) int32)(m, E, Q)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		j = ck
		k = bl
		l = aj
		n = aG
		o = E
		p = ar
		q = as
		r = at
		s = d
		t = am
		u = an
		z = au
		v = i
		w = f
		A = Q
		B = H
		C = av
		x = 22
		goto a
	}
	dh = kz
	goto bZ
b0:
	gx = kB
	goto b1
b3:
	m.StepsLeft = b - 1
	kD = Fn2361(m, d, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		j = di
		k = er
		l = aj
		n = aG
		o = E
		p = ar
		q = as
		r = at
		s = d
		t = am
		u = an
		z = au
		v = i
		w = f
		A = Q
		B = H
		C = av
		x = 23
		goto a
	}
	es = kD
	goto b4
b7:
	kH = base.I32_div_s(dj, dl)
	gz = dk * kH
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gz
	ez = gz
	goto b8
b9:
	gA = 0
	m.StepsLeft = b - 1
	kJ = Fn2360(m, d, gA, gA)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		j = ez
		k = et
		l = eu
		n = dj
		o = ev
		p = dk
		q = ew
		r = dl
		s = d
		t = ex
		u = ey
		z = eD
		v = i
		w = f
		A = eE
		B = eF
		C = eG
		x = 24
		goto a
	}
	gB = kJ
	goto ca
cb:
	if cl != 0 {
		ak = eA
		P = cl
		U = cm
		Y = bm
		Z = bn
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto b
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = kM
	goto cc
cd:
	m.StepsLeft = b - 1
	kO = Fn2362(m, cn, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		j = cn
		k = cl
		l = cm
		n = bm
		o = bn
		p = bo
		q = bp
		r = bq
		s = d
		t = br
		u = bs
		z = bt
		v = i
		w = f
		A = bu
		B = bv
		C = bw
		x = 25
		goto a
	}
	dm = kO
	goto ce
cf:
	if dm != 0 {
		ak = cn
		P = dm
		U = cm
		Y = bm
		Z = bn
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto b
	}
	gC = 101
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+8)))
	kR = base.B2i32(gD != 1)
	if gD != 1 {
		ak = kR
		P = gC
		U = dn
		Y = bm
		Z = bn
		aa = bo
		ab = bp
		ac = bq
		ad = br
		ae = bs
		af = bt
		ag = bu
		ah = bv
		ai = bw
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(kS)+48)) = gE
	gF = gE
	gG = gC
	gH = dn
	goto cg
ch:
	if f != 0 {
		goto p
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = kU
	goto ci
cj:
	m.StepsLeft = b - 1
	kW = Fn2363(m, do, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		j = do
		k = P
		l = U
		n = Y
		o = Z
		p = aa
		q = ab
		r = ac
		s = d
		t = ad
		u = ae
		z = af
		v = i
		w = f
		A = ag
		B = ah
		C = ai
		x = 26
		goto a
	}
	gI = kW
	goto ck
cl:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eB = kZ
	goto cm
cn:
	m.StepsLeft = b - 1
	k1 = Fn2362(m, eB, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		j = eB
		k = P
		l = U
		n = Y
		o = Z
		p = aa
		q = ab
		r = ac
		s = d
		t = ad
		u = ae
		z = af
		v = i
		w = f
		A = ag
		B = ah
		C = ai
		x = 27
		goto a
	}
	goto p
co:
	if P == 3082 {
		goto c8
	}
	eC = P
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eC
	gJ = eC
	goto cp
c8:
	eC = 7
	goto c9
cr:
	m.G0 = S + 16
	m.StepsLeft = b
	return gK
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, fk, fl, fm, fn, fo, Z, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, c, cM, C, x, a7, A, w, dx, dy, aL, aM, fA, fB, fC int32
	var fD, fE, fF, fG, e, fH, fI, ar, dz, bS, fJ, dA, fK, fL, fM, a8 int32
	var d, cN, fN, a9, fO, dB, dC, fP, fQ, dD, u, fR, fS, dE, fT, fU int32
	var cO, fV, dF, fW, ba, bT, as, bb, fX, fY, fZ, f0, dG, aN, f1, f2 int32
	var f3, dH, cP, cQ, cR, dI, cS, bU, U, f, f4, bc, dJ, f5, f6, az int32
	var f7, dK, f8, f9, dL, dM, aA, ga, bV, gb, dN, gc, gd, bW, ge, bX int32
	var gf, dO, cT, gg, gh, gi, v, gj, gk, dP, dQ, gl, bY, ak, gm, gn int32
	var gp, dR, gq, gr, gs, gt, dS, gu, dT, gv, bd, gw, dU, gx, gy, gz int32
	var gA, gB, bZ, gC, gD, b0, gE, gF, gG, cU, gH, gI, gJ, gK, gL, dV int32
	var dW, dX, b1, gM, gN, be, gO, gP, gQ, b2, b3, b4, gR, dY, bf, bg int32
	var b5, gS, gT, gU, cV, gV, gW, gX, gY, gZ, dZ, g0, g1, V, b6, g2 int32
	var g3, g4, g5, g6, g7, g8, d0, g9, ha, b7, d1, hb, hc, d2, b8, hd int32
	var d3, he, cW, cX, cY, hf, d4, hg, hh, d5, hi, hj, hk, hl, hm, hn int32
	var ho, hp, d6, hq, hr, hs, cZ, ht, c0, hu, c1, b9, ca, hv, cb, hw int32
	var hx, hy, d7, aO, aB, at, hz, hA, hB, cc, hC, aP, hD, hE, d8, cd int32
	var bh, bi, ce, hF, d9, hG, cf, aC, hH, hI, hJ, au, hK, hL, ea, eb int32
	var ec, hM, ed, ee, ef, c2, c3, c4, cg, c5, hN, c6, al, am, ch, an int32
	var av, hO, hP, c7, hQ, hR, eg, ag, hS, hT, eh, hU, ei, c8, ej, ek int32
	var el, em, en, eo, B, ep, ac, eq, er, bj, aD, aa, hV, es, et, ci int32
	var bk, ad, hW, hX, aQ, hY, eu, hZ, ev, h0, h1, ao, h2, aR, h3, h4 int32
	var h5, cj, h6, ew, h7, h8, c9, h9, ck, ex, da, cl, ia, ib, ic, ey int32
	var cm, id, bl, ie, ez, db, eA, eB, aS, aT, ig, eC, eD, ih, ii, eE int32
	var bm, dc, W, eF, ij, eG, ik, eH, il, im, in, dd, eI, cn, aw, aE int32
	var io, ip, eJ, eK, de, iq, ir, df, is, eL, eM, dg, bn, it, iu, iv int32
	var bo, iw, eN, ix, iy, iz, eO, co, bp, bq, br, bs, iA, eP, cp, eQ int32
	var eR, eS, eT, eU, aF, D, E, aG, F, G, ap, H, iB, eV, cq, aH int32
	var iC, iD, bt, iE, eW, iF, iG, iH, eX, dh, iI, iJ, eY, iK, iL, eZ int32
	var bu, bv, J, iM, iN, iO, iP, X, iQ, iR, iS, e0, iT, e1, iU, bw int32
	var ah, iV, e2, iW, iX, iY, iZ, i0, cr, i1, i2, cs, i3, i4, i5, di int32
	var i6, i7, i8, i9, ja, e3, e4, e5, ct, jb, jc, bx, jd, je, jf, e6 int32
	var by, bz, jg, jh, e7, e8, cu, ji, jj, jk, dj, jl, ax, dk, aU, aV int32
	var dl, aI, aW, aJ, dm, aX, aY, aZ, jm, jn, cv, bA, jo, jp, bB, a0 int32
	var cw, jq, e9, jr, js, jt, ju, jv, y, ai, L, N, aj, O, P, I int32
	var Q, ae, R, S, jw, cx, fa, fb, fc, fd, K, ay, jx, jy, jz, dn int32
	var jA, jB, fe, jC, ff, jD, bC, jE, fg, jF, jG, jH, jI, jJ, cy, jK int32
	var jL, cz, jM, jN, jO, do, jP, jQ, jR, jS, jT, fh, fi, fj, dp, jU int32
	var jV, cA, jW, jX, a1, a2, jY, dq, dr, jZ, bD, ds, cB, cC, cD, cE int32
	var cF, a3, dt, cG, cH, bE, j0, j1, cI, du, j2, j3, bF, bG, bH, bI int32
	var bJ, bK, bL, aK, a4, bM, bN, bO, j4, dv, j5, j6, j7, g, h, i int32
	var j, k, l, n, o, p, q, r, s, j8, j9, ka, kb, kc, kd, ab int32
	var ke, kf, kg int32
	var kh, af, Y, cJ, bP, cK, aq, bQ, dw, z, a5, T, cL, bR, t int64
	_, _, _, _, _, _ = gI, gK, i7, i9, jQ, jS
	a6 = 0
	fk = m.G1
	if fk == 2 {
		goto t
	}
	c = l0
	cM = l1
	C = l2
	x = l3
	a7 = l4
	A = l5
	w = l6
	dx = a6
	dy = a6
	aL = a6
	af = 0
	aM = a6
u:
	fA = m.G1
	if fA == 2 {
		goto v
	}
	e = a6
w:
	fH = m.G1
	if fH == 0 {
		goto x
	}
	a8 = a7
	d = dx
	cN = dy
y:
	fN = m.G1
	if fN == 0 {
		goto z
	}
	a9 = cM
A:
	fO = m.G1
	dB = 0
	if base.B2i32(fO == dB)|base.B2i32(e == dB) != 0 {
		goto B
	}
C:
	fQ = m.G1
	if fQ == 0 {
		goto D
	}
	u = a9
E:
	fR = m.G1
	if fR == 0 {
		goto F
	}
	cO = a8
G:
	fV = m.G1
	if fV == 0 {
		goto H
	}
	cS = cO
	bU = cN
	U = aL
	f = aM
I:
	f4 = m.G1
	if f4 == 0 {
		goto J
	}
K:
	bc = cS
	dJ = bU
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if f5 == 0 {
		goto M
	}
	az = dJ
N:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
P:
	f9 = m.G1
	if f9 == 0 {
		goto Q
	}
	dL = bc
R:
	dM = dL
	aA = az
S:
	ga = m.G1
	if ga != 0 {
		goto T
	}
	bV = base.B2i32(C < 0)
U:
	gb = m.G1
	if gb == 0 {
		goto V
	}
	bW = bV
W:
	ge = m.G1
	if ge == 0 {
		goto X
	}
	bX = bW
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	cT = bX
	Y = af
aa:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 2) != 0 {
		goto ab
	}
	v = cT
ac:
	gj = m.G1
	if gj == 0 {
		goto ad
	}
	bY = C
	ak = aA
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	dR = bY
ag:
	gq = m.G1
	if gq == 0 {
		goto ah
	}
	bd = dR
ai:
	gw = m.G1
	if bd != 0 {
		goto aj
	}
	dU = 1
ak:
	if dU != 0 {
		goto al
	}
am:
	gA = m.G1
	if gA == 0 {
		goto an
	}
	bZ = bd
ao:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
	b0 = bZ
aq:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 5) != 0 {
		goto ar
	}
	cU = ak
as:
	gH = m.G1
	if gH == 0 {
		goto at
	}
	dW = b0
au:
	dX = dW
	b1 = cU
av:
	gM = m.G1
	if gM == 0 {
		goto aw
	}
	be = dX
ax:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
az:
	gQ = m.G1
	if gQ == 0 {
		aO = be
		aB = v
		at = b1
		aq = Y
		goto d
	}
	b2 = be
	b3 = v
	b4 = b1
	cJ = Y
k:
	gR = m.G1
	if gR == 0 {
		goto aA
	}
	bf = b2
	bg = b3
	b5 = b4
	bP = cJ
aB:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 7) != 0 {
		goto aC
	}
aD:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 8) != 0 {
		goto aE
	}
	c0 = b5
aF:
	hu = m.G1
	if hu == 0 {
		bF = c
		bG = u
		bH = bf
		bI = x
		bJ = bg
		bK = A
		bL = w
		aK = d
		a4 = c0
		bM = U
		bN = e
		bR = bP
		bO = f
		goto e
	}
	c1 = bf
	b9 = bg
	ca = c0
	cK = bP
l:
	hv = m.G1
	if hv != 0 {
		goto aG
	}
	cb = d + 32
aH:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	d7 = cb
aJ:
	aO = d7
	aB = b9
	at = ca
	aq = cK
d:
	hz = m.G1
	if hz == 0 {
		goto aK
	}
	cc = aO
aL:
	hC = m.G1
	if hC == 0 {
		goto aM
	}
	cd = cc
	bh = aB
	bi = at
	ce = U
aN:
	hF = m.G1
	if hF == 0 {
		goto aO
	}
	cf = cd
	aC = ce
	bQ = aq
aP:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(e == 10) != 0 {
		goto aQ
	}
	au = cf
aR:
	hK = m.G1
	if hK == 0 {
		goto aS
	}
	ed = u
	ee = x
	ef = bi
aT:
	c2 = ed
	c3 = au
	c4 = ee
	cg = ef
	c5 = aC
	dw = bQ
m:
	hN = m.G1
	if hN == 0 {
		goto aU
	}
aV:
	c6 = c2
	al = c3
	am = c4
	ch = bh
	an = cg
	av = c5
	z = dw
n:
	hO = m.G1
	if hO == 0 {
		goto aW
	}
	c7 = c6
aX:
	hQ = m.G1
	if hQ == 0 {
		goto aY
	}
	el = c7
	em = al
	en = ch
	eo = an
	B = av
aZ:
	ep = el
	ac = em
	eq = am
	er = en
	bj = A
	aD = w
	aa = eo
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = m.G1
	if hV == 0 {
		goto a1
	}
	ci = ep
	bk = eq
	ad = er
a2:
	hW = m.G1
	if hW == 0 {
		goto a3
	}
	aQ = ci
a4:
	hY = m.G1
	if aQ != 0 {
		goto a5
	}
	eu = 1
a6:
	if eu != 0 {
		goto a7
	}
	bm = aQ
	dc = bk
	W = ad
	eF = bj
a8:
	ij = m.G1
	if ij == 0 {
		goto a9
	}
	cn = dc
	aw = eF
	aE = aD
ba:
	io = m.G1
	if io == 0 {
		goto bb
	}
	de = cn
bc:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
be:
	df = de
bf:
	is = m.G1
	if is == 0 {
		goto bg
	}
	dg = bm
	bn = df
bh:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 14) != 0 {
		goto bi
	}
	bo = dg
bj:
	iw = m.G1
	if bo != 0 {
		goto bk
	}
	eN = 1
bl:
	if eN == 0 {
		co = bo
		bp = bn
		bq = W
		br = aw
		bs = aE
		goto g
	}
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 15) != 0 {
		goto bm
	}
	eO = bo
bn:
	co = eO
	bp = bn
	bq = W
	br = aw
	bs = aE
g:
	iA = m.G1
	if iA == 0 {
		goto bo
	}
	eS = co
	eT = ac
	eU = aa
bp:
	aF = eS
	D = eT
	E = bp
	aG = bq
	F = br
	G = bs
	ap = eU
	H = B
c:
	iB = m.G1
	if iB == 0 {
		goto bq
	}
	cq = aF
	aH = aG
br:
	iC = m.G1
	if iC == 0 {
		goto bs
	}
	bt = cq
bt:
	iE = m.G1
	if bt != 0 {
		goto bu
	}
	eW = 1
bv:
	if eW != 0 {
		goto bw
	}
	dh = bt
bx:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 17) != 0 {
		goto by
	}
bz:
	eY = dh
bA:
	iK = m.G1
	if iK == 0 {
		goto bB
	}
	bu = eY
	bv = aH
	J = ap
bC:
	iM = m.G1
	if iM == 0 {
		goto bD
	}
bE:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 18) != 0 {
		goto bF
	}
bG:
	iP = m.G1
	if iP == 0 {
		goto bH
	}
	bw = bu
	ah = bv
bI:
	iV = m.G1
	if bw != 0 {
		goto bJ
	}
	e2 = 1
bK:
	if e2 != 0 {
		goto bL
	}
bM:
	iZ = m.G1
	if iZ == 0 {
		goto bN
	}
	cr = bw
bO:
	i1 = m.G1
	if i1 == 0 {
		goto bP
	}
	cs = cr
bQ:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 20) != 0 {
		goto bR
	}
	di = H
bS:
	i6 = m.G1
	if i6 == 0 {
		goto bT
	}
	e4 = cs
bU:
	e5 = e4
	ct = di
bV:
	jb = m.G1
	if jb == 0 {
		goto bW
	}
	bx = e5
bX:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 21) != 0 {
		goto bY
	}
bZ:
	jf = m.G1
	if jf == 0 {
		y = c
		ai = bx
		L = D
		N = E
		aj = ah
		O = F
		P = G
		I = d
		Q = J
		ae = ct
		R = e
		T = z
		S = f
		goto b
	}
	e6 = bx
	by = ah
	bz = ct
b0:
	jg = m.G1
	if jg == 0 {
		goto b1
	}
b2:
	jh = m.G1
	if jh|J == 0 {
		goto b3
	}
	cu = e6
b4:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(e == 22) != 0 {
		goto b5
	}
b6:
	jk = m.G1
	if jk == 0 {
		y = c
		ai = cu
		L = D
		N = E
		aj = by
		O = F
		P = G
		I = d
		Q = J
		ae = bz
		R = e
		T = z
		S = f
		goto b
	}
	dj = cu
b7:
	jl = m.G1
	if jl == 0 {
		goto b8
	}
	ax = c
	dk = dj
	aU = D
	aV = E
	dl = by
	aI = F
	aW = G
	aJ = d
	dm = J
	aX = bz
	aY = e
	a5 = z
	aZ = f
o:
	jm = m.G1
	if jm == 0 {
		goto b9
	}
	bB = dk
	a0 = dl
	cw = dm
ca:
	jq = m.G1
	if bB != 0 {
		goto cb
	}
	e9 = 1
cc:
	if e9 != 0 {
		goto cd
	}
ce:
	ju = m.G1
	if ju == 0 {
		goto cf
	}
cg:
	y = ax
	ai = bB
	L = aU
	N = aV
	aj = a0
	O = aI
	P = aW
	I = aJ
	Q = cw
	ae = aX
	R = aY
	T = a5
	S = aZ
b:
	jw = m.G1
	if jw == 0 {
		goto ch
	}
	fb = ai
	fc = aj
ci:
	fd = fb
	K = fc
	ay = ae
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = m.G1
	if jx == 0 {
		goto ck
	}
	dn = fd
cl:
	jA = m.G1
	if jA == 0 {
		goto cm
	}
	bC = dn
cn:
	jE = m.G1
	if bC != 0 {
		goto co
	}
	fg = 1
cp:
	if fg != 0 {
		goto cq
	}
cr:
	jI = m.G1
	if jI == 0 {
		goto cs
	}
	cy = bC
ct:
	jK = m.G1
	if jK == 0 {
		goto cu
	}
	cz = cy
cv:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(R == 25) != 0 {
		goto cw
	}
	do = ay
cx:
	jP = m.G1
	if jP == 0 {
		goto cy
	}
	fi = cz
cz:
	fj = fi
	dp = do
cA:
	jU = m.G1
	if jU == 0 {
		goto cB
	}
	cA = fj
cC:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(R == 26) != 0 {
		goto cD
	}
cE:
	a1 = cA
	a2 = dp
h:
	jY = m.G1
	if jY == 0 {
		goto cF
	}
	dr = K
cG:
	jZ = m.G1
	if jZ == 0 {
		bF = y
		bG = a1
		bH = L
		bI = N
		bJ = dr
		bK = O
		bL = P
		aK = I
		a4 = Q
		bM = a2
		bN = R
		bR = T
		bO = S
		goto e
	}
	bD = y
	ds = a1
	cB = L
	cC = N
	cD = dr
	cE = O
	cF = P
	a3 = I
	dt = Q
	cG = a2
	cH = R
	cL = T
	bE = S
p:
	j0 = m.G1
	if j0 == 0 {
		goto cH
	}
	cI = ds
	du = dt
cI:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(cH == 27) != 0 {
		goto cJ
	}
cK:
	bF = bD
	bG = cI
	bH = cB
	bI = cC
	bJ = cD
	bK = cE
	bL = cF
	aK = a3
	a4 = du
	bM = cG
	bN = cH
	bR = cL
	bO = bE
e:
	j4 = m.G1
	if j4 != 0 {
		goto cL
	}
	dv = aK + 32
cM:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(bN == 28) != 0 {
		goto cN
	}
cO:
	j7 = m.G1
	if j7 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 52
	fo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	kh = *(*int64)(unsafe.Add(a, uint32(Z)+40))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = fp
	cM = fz
	C = fq
	x = fr
	a7 = fs
	A = ft
	w = fu
	dx = fv
	dy = fw
	aL = fx
	af = kh
	aM = fy
	goto u
a:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = s
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 52
	m.StepsLeft = b
	return 0
v:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	e = fG
	goto w
x:
	fI = m.G0
	ar = fI - 336
	m.G0 = ar
	dz = ar + 32
	bS = 0
	base.MemoryFill(m, dz|4, bS, int32(128))
	base.MemoryFill(m, ar+236, bS, int32(100))
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(ar)+196)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = dz
	dA = base.B2i32(a7 == bS)
	if dA == bS {
		goto cQ
	}
cR:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	a8 = base.B2i32(fM == 0)
	d = ar
	cN = dA
	goto y
cQ:
	*(*int32)(unsafe.Add(a, uint32(ar)+292)) = a7
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+153)))
	fL = fK & 3
	*(*uint8)(unsafe.Add(a, uint32(ar)+273)) = uint8(fL)
	goto cR
z:
	if a8 != 0 {
		u = cM
		goto E
	}
	a9 = d + 32
	goto A
B:
	dC = 0
	m.StepsLeft = b - 1
	Fn2326(m, a9, 25167726, dC)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = c
		h = a9
		i = C
		j = x
		k = a8
		l = A
		n = w
		o = d
		p = cN
		q = aL
		t = af
		r = aM
		s = dC
		goto a
	}
	goto C
D:
	dD = 7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dD
	bF = c
	bG = a9
	bH = C
	bI = x
	bJ = a8
	bK = A
	bL = w
	aK = d
	a4 = dD
	bM = aL
	bN = e
	bR = af
	bO = aM
	goto e
F:
	if x&1 != 0 {
		goto cS
	}
cT:
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(x)
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	cO = fU
	goto G
cS:
	fS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(fS)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(dE)
	fT = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = fT + dE
	goto cT
H:
	if cO != 0 {
		cQ = aL
		cR = aM
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dF <= 0 {
		cQ = aL
		cR = aM
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = 0
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = fW + ba<<4
	as = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if as == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if fY == 0 {
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	if as != fZ {
		goto cV
	}
cW:
	dG = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if dG == 0 {
		goto i
	}
	aN = dG
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if f1 == as {
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if f2 != 1 {
		goto r
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	if f3 != 1 {
		bD = c
		ds = u
		cB = C
		cC = x
		cD = aN
		cE = A
		cF = w
		a3 = d
		dt = as
		cG = ba
		cH = e
		cL = af
		bE = bT
		goto p
	}
r:
	dH = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if dH != 0 {
		aN = dH
		goto cX
	}
i:
	cP = ba + 1
	if dF != cP {
		ba = cP
		goto cU
	}
	cQ = cP
	cR = bT
q:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+436))
	cS = dI
	bU = base.B2i32(dI == 0)
	U = cQ
	f = cR
	goto I
cV:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+24)))
	if f0&64 != 0 {
		bD = c
		ds = u
		cB = C
		cC = x
		cD = bb
		cE = A
		cF = w
		a3 = d
		dt = as
		cG = ba
		cH = e
		cL = af
		bE = bT
		goto p
	}
	goto cW
J:
	if bU != 0 {
		dM = cS
		aA = bU
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto K
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	az = f6
	goto N
O:
	m.StepsLeft = b - 1
	Fn2366(m, bc)
	a = m.M
	b = m.StepsLeft
	dK = 1
	f8 = m.G1
	if f8 == dK {
		g = c
		h = u
		i = C
		j = x
		k = bc
		l = A
		n = w
		o = d
		p = az
		q = U
		t = af
		r = f
		s = dK
		goto a
	}
	goto P
Q:
	if az != 0 {
		bc = az
		dJ = az
		goto L
	}
	dL = az
	goto R
T:
	bV = dM
	goto U
V:
	if bV != 0 {
		c1 = C
		b9 = bV
		ca = aA
		cK = af
		goto l
	}
	if C != 0 {
		goto cY
	}
cZ:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = base.B2i32(gd < C)
	goto W
cY:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(u+C-1))))
	gc = base.B2i32(dN == 0)
	if dN == 0 {
		c1 = C
		b9 = gc
		ca = aA
		cK = af
		goto l
	}
	goto cZ
X:
	if bW != 0 {
		bf = C
		bg = bW
		b5 = aA
		bP = af
		goto aB
	}
	bX = base.B2i32(u == 0)
	goto Y
Z:
	if bX != 0 {
		b2 = C
		b3 = bX
		b4 = aA
		cJ = af
		goto k
	}
	dO = C + 1
	cT = dO
	Y = base.I64_extend_i32_u(dO)
	goto aa
ab:
	m.StepsLeft = b - 1
	gh = Fn2282(m, c, Y)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		g = c
		h = u
		i = C
		j = x
		k = cT
		l = A
		n = w
		o = d
		p = aA
		q = U
		t = Y
		r = f
		s = 2
		goto a
	}
	v = gh
	goto ac
ad:
	gk = base.B2i32(v == 0)
	if v == 0 {
		b2 = C
		b3 = v
		b4 = gk
		cJ = Y
		goto k
	}
	dP = 0
	dQ = base.B2i32(C == dP)
	if dQ == dP {
		goto c0
	}
c1:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(C+v))) = uint8(gl)
	bY = d + 32
	ak = dQ
	goto ae
c0:
	base.MemoryCopy(m, v, u, C)
	goto c1
af:
	m.StepsLeft = b - 1
	gn = Fn2521(m, bY, v)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = c
		h = u
		i = bY
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		t = Y
		r = f
		s = 3
		goto a
	}
	dR = gn
	goto ag
ah:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = gr - v + u
	gs = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(gs) <= uint32(v) {
		goto c2
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(gt) <= uint32(v) {
		goto c3
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(v) < uint32(gu)) {
		dT = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(v))) = dT
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = v
		aO = dT
		aB = v
		at = ak
		aq = Y
		goto d
	}
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bd = base.B2i32(gv == 0)
	goto ai
c3:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = v
	aO = dS
	aB = v
	at = ak
	aq = Y
	goto d
aj:
	dU = gw
	goto ak
al:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 4) != 0 {
		goto c4
	}
c5:
	gz = m.G1
	if gz == 0 {
		aO = bd
		aB = v
		at = ak
		aq = Y
		goto d
	}
	goto am
c4:
	m.StepsLeft = b - 1
	Fn2257(m, c, v)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = c
		h = u
		i = bd
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		t = Y
		r = f
		s = 4
		goto a
	}
	goto c5
an:
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = base.B2i32(gB == 0)
	goto ao
ap:
	if bZ != 0 {
		dX = bZ
		b1 = ak
		goto av
	}
	gD = *(*int32)(unsafe.Add(a, _consts[2]))
	b0 = gD
	goto aq
ar:
	m.StepsLeft = b - 1
	gF = m.T0[b0].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = c
		h = u
		i = b0
		j = x
		k = v
		l = A
		n = w
		o = d
		p = ak
		q = U
		t = Y
		r = f
		s = 5
		goto a
	}
	cU = gF
	goto as
at:
	gI = 28480744
	gJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = gJ - cU
	gK = 28480780
	gL = *(*int32)(unsafe.Add(a, _consts[4]))
	dV = gL - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = dV
	dW = dV
	goto au
aw:
	gN = *(*int32)(unsafe.Add(a, _consts[5]))
	be = gN
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = c
		h = u
		i = be
		j = x
		k = v
		l = A
		n = w
		o = d
		p = b1
		q = U
		t = Y
		r = f
		s = 6
		goto a
	}
	goto az
aA:
	dY = u + b2
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = dY
	aO = dY
	aB = b3
	at = b4
	aq = cJ
	goto d
aC:
	m.StepsLeft = b - 1
	Fn2341(m, c, 18, 25248573, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = c
		h = u
		i = bf
		j = x
		k = bg
		l = A
		n = w
		o = d
		p = b5
		q = U
		t = bP
		r = f
		s = 7
		goto a
	}
	goto aD
aE:
	cV = 0
	gV = m.G1
	if gV == 2 {
		goto c6
	}
	V = c
	b6 = 18
c7:
	g2 = m.G1
	if g2 == 2 {
		goto c8
	}
	d0 = cV
c9:
	g9 = m.G1
	if g9 == 0 {
		goto da
	}
	b7 = cV
	d1 = cV
db:
	hb = m.G1
	if hb == 0 {
		goto dc
	}
	cY = b6
dd:
	hf = m.G1
	d4 = 0
	if base.B2i32(hf == d4)|base.B2i32(d0 == d4) != 0 {
		goto de
	}
df:
	hh = m.G1
	if hh == 0 {
		goto dg
	}
	d5 = cY
dh:
	hi = m.G1
	if hi == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ht = m.G1
	if ht == 1 {
		g = c
		h = u
		i = bf
		j = x
		k = bg
		l = A
		n = w
		o = d
		p = b5
		q = U
		t = bP
		r = f
		s = 8
		goto a
	}
	c0 = cZ
	goto aF
c6:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	V = g0
	b6 = g1
	goto c7
dj:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = V
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = cY
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 8
	cZ = 0
	goto j
c8:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	d0 = g8
	goto c9
da:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(V)+83)))
	b7 = ha
	d1 = base.B2i32(b6 == 3082)
	goto db
dc:
	if d1|b7&255 == 0 {
		d5 = b6
		goto dh
	}
	hc = base.B2i32(b7&255 == 0)
	if b7&255 == 0 {
		cX = hc
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+220))
	if d2 != 0 {
		cX = d2
		goto s
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+320)) = b8
	*(*uint8)(unsafe.Add(a, uint32(V)+83)) = uint8(b8)
	hd = *(*int32)(unsafe.Add(a, uint32(V)+328))
	d3 = hd - 1
	*(*int32)(unsafe.Add(a, uint32(V)+328)) = d3
	if d3 == b8 {
		goto dk
	}
	cW = b8
dl:
	*(*uint16)(unsafe.Add(a, uint32(V)+332)) = uint16(cW)
	cX = cW
s:
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = 7
	cY = cX
	goto dd
dk:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(V)+334)))
	cW = he
	goto dl
de:
	m.StepsLeft = b - 1
	Fn2334(m, V, 7)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto dj
	}
	goto df
dg:
	cZ = 7
	goto j
di:
	hj = *(*int32)(unsafe.Add(a, uint32(V)+72))
	cZ = d5 & hj
	goto j
aG:
	cb = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	hx = Fn2521(m, cb, u)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = c
		h = u
		i = cb
		j = x
		k = b9
		l = A
		n = w
		o = d
		p = ca
		q = U
		t = cK
		r = f
		s = 9
		goto a
	}
	d7 = hx
	goto aJ
aK:
	if w != 0 {
		goto dm
	}
dn:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	cc = hB
	goto aL
dm:
	hA = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(w))) = hA
	goto dn
aM:
	if cc != 0 {
		c6 = u
		al = cc
		am = x
		ch = aB
		an = at
		av = U
		z = aq
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hD = base.B2i32(aP == 0)
	if aP == 0 {
		c6 = u
		al = hD
		am = x
		ch = aP
		an = at
		av = U
		z = aq
		goto n
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*uint8)(unsafe.Add(a, uint32(aP)+150)) = uint8(x)
	d8 = 0
	if d8 <= base.I32_extend8_s(x) {
		goto do
	}
dp:
	cd = base.B2i32(u == 0)
	bh = aP
	bi = d8
	ce = hE
	goto aN
do:
	*(*int64)(unsafe.Add(a, uint32(aP)+220)) = 0
	goto dp
aO:
	if cd != 0 {
		c2 = u
		c3 = cd
		c4 = x
		cg = bi
		c5 = ce
		dw = aq
		goto m
	}
	d9 = ce - u
	hG = *(*int32)(unsafe.Add(a, uint32(bh)))
	cf = hG
	aC = d9
	bQ = base.I64_extend_i32_s(d9) + 1
	goto aP
aQ:
	m.StepsLeft = b - 1
	hI = Fn2282(m, cf, bQ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		g = c
		h = u
		i = cf
		j = x
		k = bh
		l = A
		n = w
		o = d
		p = bi
		q = aC
		t = bQ
		r = f
		s = 10
		goto a
	}
	au = hI
	goto aR
aS:
	hL = base.B2i32(au == 0)
	if au == 0 {
		c2 = u
		c3 = au
		c4 = hL
		cg = bi
		c5 = aC
		dw = bQ
		goto m
	}
	ea = 0
	eb = base.B2i32(aC == ea)
	if eb == ea {
		goto dq
	}
dr:
	ec = au + aC
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(hM)
	ed = ec
	ee = eb
	ef = au
	goto aT
dq:
	base.MemoryCopy(m, au, u, aC)
	goto dr
aU:
	*(*int32)(unsafe.Add(a, uint32(bh)+200)) = cg
	goto aV
aW:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	c7 = base.B2i32(hP == 0)
	goto aX
aY:
	if c7 == 0 {
		goto ds
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hS = base.B2i32(ag == 0)
	if ag == 0 {
		ax = c
		dk = hS
		aU = al
		aV = am
		dl = ag
		aI = A
		aW = w
		aJ = d
		dm = an
		aX = av
		aY = e
		a5 = z
		aZ = f
		goto o
	}
	hT = base.B2i32(ag == 101)
	if ag == 101 {
		ax = c
		dk = hT
		aU = al
		aV = am
		dl = ag
		aI = A
		aW = w
		aJ = d
		dm = an
		aX = av
		aY = e
		a5 = z
		aZ = f
		goto o
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	hU = base.B2i32(eh&1 == 0)
	if eh&1 == 0 {
		aF = hU
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = av
		goto c
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if ei != 0 {
		aF = ei
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = av
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	ek = base.B2i32(ej <= 0)
	if ej <= 0 {
		aF = ek
		D = al
		E = am
		aG = ag
		F = A
		G = w
		ap = an
		H = c8
		goto c
	}
	el = ek
	em = 0
	en = ag
	eo = 12
	B = c8
	goto aZ
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+59)))
	eg = hR & 65279
	*(*uint16)(unsafe.Add(a, uint32(d)+59)) = uint16(eg)
	aF = eg
	D = al
	E = am
	aG = ch
	F = A
	G = w
	ap = an
	H = av
	goto c
a1:
	es = *(*int32)(unsafe.Add(a, uint32(B)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aa+es-8)))
	ci = base.B2i32(et == 0)
	bk = es
	ad = et
	goto a2
a3:
	if ci != 0 {
		co = ci
		bp = bk
		bq = ad
		br = bj
		bs = aD
		goto g
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	aQ = hX
	goto a4
a5:
	eu = hY
	goto a6
a7:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 11) != 0 {
		goto dt
	}
	ao = bk
du:
	h2 = m.G1
	if h2 != 0 {
		goto dv
	}
	aR = base.B2i32(ao == 0)
dw:
	h3 = m.G1
	if h3 == 0 {
		goto dx
	}
	cj = aQ
dy:
	h6 = m.G1
	if h6 == 0 {
		goto dz
	}
	da = cj
	cl = ad
dA:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 12) != 0 {
		goto dB
	}
dC:
	ic = m.G1
	if ic == 0 {
		goto dD
	}
	eA = da
	eB = cl
dE:
	aS = eA
	aT = eB
f:
	ig = m.G1
	if ig == 0 {
		goto dF
	}
	eC = aS
	eD = aT
dG:
	ih = m.G1
	if ih != 0 {
		goto dH
	}
	ii = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eE = ii
dI:
	bm = eC
	dc = eE
	W = eD
	eF = aR
	goto a8
dt:
	ev = 0
	m.StepsLeft = b - 1
	h0 = Fn2349(m, ad, ev, ev)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		g = c
		h = aQ
		i = ac
		j = bk
		k = ad
		l = bj
		n = aD
		o = d
		p = aa
		q = B
		t = z
		r = f
		s = 11
		goto a
	}
	ao = h0
	goto du
dv:
	aR = bj
	goto dw
dx:
	if aR != 0 {
		eC = aQ
		eD = ad
		goto dG
	}
	if ao != 7 {
		goto dJ
	}
dK:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	cj = h5
	goto dy
dJ:
	h4 = base.B2i32(ao != 3082)
	if ao != 3082 {
		aF = h4
		D = ac
		E = ao
		aG = ad
		F = aR
		G = aD
		ap = aa
		H = B
		goto c
	}
	goto dK
dz:
	if cj != 0 {
		aS = cj
		aT = ad
		goto f
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(B)+84)))
	if ew != 0 {
		aS = ew
		aT = ad
		goto f
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+83)) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(B)+220))
	if 0 < h8 {
		goto dL
	}
dM:
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+332)) = uint16(c9)
	h9 = *(*int32)(unsafe.Add(a, uint32(B)+328))
	*(*int32)(unsafe.Add(a, uint32(B)+328)) = h9 + 1
	ck = *(*int32)(unsafe.Add(a, uint32(B)+288))
	ex = base.B2i32(ck == c9)
	if ck == c9 {
		aS = ex
		aT = ck
		goto f
	}
	da = ex
	cl = ck
	goto dA
dL:
	*(*int32)(unsafe.Add(a, uint32(B)+320)) = 1
	goto dM
dB:
	m.StepsLeft = b - 1
	Fn2326(m, cl, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		g = c
		h = da
		i = ac
		j = ao
		k = cl
		l = aR
		n = aD
		o = d
		p = aa
		q = B
		t = z
		r = f
		s = 12
		goto a
	}
	goto dC
dD:
	ey = *(*int32)(unsafe.Add(a, uint32(B)+288))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = 7
	cm = *(*int32)(unsafe.Add(a, uint32(ey)+164))
	id = base.B2i32(cm == 0)
	if cm == 0 {
		aS = id
		aT = cm
		goto f
	}
	bl = cm
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = 7
	ie = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	ez = ie + 1
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = ez
	db = *(*int32)(unsafe.Add(a, uint32(bl)+164))
	if db != 0 {
		bl = db
		goto dN
	}
	eA = ez
	eB = db
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	aF = aS
	D = ac
	E = ao
	aG = aT
	F = aR
	G = aD
	ap = aa
	H = B
	goto c
dH:
	eE = ao
	goto dI
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = ik
	eH = *(*int32)(unsafe.Add(a, uint32(dc+aa)))
	il = *(*int32)(unsafe.Add(a, uint32(eH)))
	im = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	in = *(*int32)(unsafe.Add(a, uint32(im)+56))
	dd = *(*int32)(unsafe.Add(a, uint32(in+40)))
	eI = 16711935
	cn = eH
	aw = base.B2i32(il == base.I32_rotr(dd&eI, int32(8))|base.I32_rotr(dd, int32(24))&eI)
	aE = dd
	goto ba
bb:
	if aw != 0 {
		df = cn
		goto bf
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+78)))
	eJ = 0
	eK = base.B2i32(ip&1 == eJ)
	if eK == eJ {
		goto dO
	}
dP:
	de = eK
	goto bc
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 17
	goto dP
bd:
	m.StepsLeft = b - 1
	Fn2518(m, B, ac, 0)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		g = c
		h = bm
		i = ac
		j = de
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		t = z
		r = f
		s = 13
		goto a
	}
	goto be
bg:
	if bm != 0 {
		co = bm
		bp = df
		bq = W
		br = aw
		bs = aE
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = eM
	dg = eL
	bn = eM
	goto bh
bi:
	m.StepsLeft = b - 1
	iu = Fn2363(m, W, 0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		g = c
		h = dg
		i = ac
		j = bn
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		t = z
		r = f
		s = 14
		goto a
	}
	bo = iu
	goto bj
bk:
	eN = iw
	goto bl
bm:
	m.StepsLeft = b - 1
	iy = Fn2362(m, W, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		g = c
		h = bo
		i = ac
		j = bn
		k = W
		l = aw
		n = aE
		o = d
		p = aa
		q = B
		t = z
		r = f
		s = 15
		goto a
	}
	eO = iy
	goto bn
bo:
	eP = aa + 16
	cp = ac + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eR = base.B2i32(cp < eQ)
	if cp < eQ {
		ep = eR
		ac = cp
		eq = bp
		er = bq
		bj = br
		aD = bs
		aa = eP
		goto a0
	}
	eS = eR
	eT = cp
	eU = eP
	goto bp
bq:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = base.B2i32(eV == 0)
	aH = eV
	goto br
bs:
	if cq != 0 {
		eY = cq
		goto bA
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+151)))
	bt = base.B2i32(iD == 0)
	goto bt
bu:
	eW = iE
	goto bv
bw:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 16) != 0 {
		goto dQ
	}
	eX = bt
dR:
	dh = eX
	goto bx
dQ:
	m.StepsLeft = b - 1
	iG = Fn2324(m, aH)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		g = c
		h = bt
		i = D
		j = E
		k = aH
		l = F
		n = G
		o = d
		p = ap
		q = H
		t = z
		r = f
		s = 16
		goto a
	}
	eX = iG
	goto dR
by:
	m.StepsLeft = b - 1
	Fn2255(m, aH)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = c
		h = dh
		i = D
		j = E
		k = aH
		l = F
		n = G
		o = d
		p = ap
		q = H
		t = z
		r = f
		s = 17
		goto a
	}
	goto bz
bB:
	iL = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = base.B2i32(eZ == 0)
	bv = eZ
	J = iL
	goto bC
bD:
	if bu != 0 {
		e6 = bu
		by = bv
		bz = H
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn2341(m, c, J, 25208644, d)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		g = c
		h = bu
		i = D
		j = E
		k = bv
		l = F
		n = G
		o = d
		p = J
		q = H
		t = z
		r = f
		s = 18
		goto a
	}
	goto bG
bH:
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	iQ = base.B2i32(X == 0)
	if X == 0 {
		y = c
		ai = iQ
		L = D
		N = E
		aj = X
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		T = z
		S = f
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(iR) <= uint32(X) {
		goto dS
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(iS) <= uint32(X) {
		goto dT
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(X) < uint32(iT)) {
		e1 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(X))) = e1
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = X
		y = c
		ai = e1
		L = D
		N = E
		aj = X
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		T = z
		S = f
		goto b
	}
dS:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+552))
	bw = base.B2i32(iU == 0)
	ah = X
	goto bI
dT:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = X
	y = c
	ai = e0
	L = D
	N = E
	aj = X
	O = F
	P = G
	I = d
	Q = J
	ae = H
	R = e
	T = z
	S = f
	goto b
bJ:
	e2 = iV
	goto bK
bL:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(e == 19) != 0 {
		goto dU
	}
dV:
	iY = m.G1
	if iY == 0 {
		y = c
		ai = bw
		L = D
		N = E
		aj = ah
		O = F
		P = G
		I = d
		Q = J
		ae = H
		R = e
		T = z
		S = f
		goto b
	}
	goto bM
dU:
	m.StepsLeft = b - 1
	Fn2257(m, c, ah)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		g = c
		h = bw
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = H
		t = z
		r = f
		s = 19
		goto a
	}
	goto dV
bN:
	i0 = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = base.B2i32(i0 == 0)
	goto bO
bP:
	if cr != 0 {
		e5 = cr
		ct = H
		goto bV
	}
	i2 = *(*int32)(unsafe.Add(a, _consts[2]))
	cs = i2
	goto bQ
bR:
	m.StepsLeft = b - 1
	i4 = m.T0[cs].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		g = c
		h = cs
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = H
		t = z
		r = f
		s = 20
		goto a
	}
	di = i4
	goto bS
bT:
	i7 = 28480744
	i8 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = i8 - di
	i9 = 28480780
	ja = *(*int32)(unsafe.Add(a, _consts[4]))
	e3 = ja - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = e3
	e4 = e3
	goto bU
bW:
	jc = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = jc
	goto bX
bY:
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		g = c
		h = bx
		i = D
		j = E
		k = ah
		l = F
		n = G
		o = d
		p = J
		q = ct
		t = z
		r = f
		s = 21
		goto a
	}
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	goto b2
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	e8 = base.B2i32(e7 == 0)
	if e7 == 0 {
		dj = e8
		goto b7
	}
	cu = e8
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2334(m, c, J)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		g = c
		h = cu
		i = D
		j = E
		k = by
		l = F
		n = G
		o = d
		p = J
		q = bz
		t = z
		r = f
		s = 22
		goto a
	}
	goto b6
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	y = c
	ai = dj
	L = D
	N = E
	aj = by
	O = F
	P = G
	I = d
	Q = 0
	ae = bz
	R = e
	T = z
	S = f
	goto b
b9:
	jn = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	*(*int32)(unsafe.Add(a, uint32(aI))) = jn
	*(*int64)(unsafe.Add(a, uint32(ax)+64)) = -4294967296
	cv = 0
	bA = *(*int32)(unsafe.Add(a, uint32(ax)+312))
	jo = base.B2i32(bA == cv)
	if bA == cv {
		y = ax
		ai = jo
		L = aU
		N = aV
		aj = bA
		O = aI
		P = aW
		I = aJ
		Q = cv
		ae = aX
		R = aY
		T = a5
		S = aZ
		goto b
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+17)))
	bB = base.B2i32(jp&144 == 0)
	a0 = bA
	cw = cv
	goto ca
cb:
	e9 = jq
	goto cc
cd:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(aY == 23) != 0 {
		goto dW
	}
dX:
	jt = m.G1
	if jt == 0 {
		y = ax
		ai = bB
		L = aU
		N = aV
		aj = a0
		O = aI
		P = aW
		I = aJ
		Q = cw
		ae = aX
		R = aY
		T = a5
		S = aZ
		goto b
	}
	goto ce
dW:
	m.StepsLeft = b - 1
	Fn2331(m, a0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		g = ax
		h = bB
		i = aU
		j = aV
		k = a0
		l = aI
		n = aW
		o = aJ
		p = cw
		q = aX
		t = a5
		r = aZ
		s = 23
		goto a
	}
	goto dX
cf:
	jv = 1
	*(*uint16)(unsafe.Add(a, uint32(a0)+16)) = uint16(jv)
	goto cg
ch:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+152))
	fa = base.B2i32(cx == 0)
	if cx == 0 {
		bF = y
		bG = fa
		bH = L
		bI = N
		bJ = cx
		bK = O
		bL = P
		aK = I
		a4 = Q
		bM = ae
		bN = R
		bR = T
		bO = S
		goto e
	}
	fb = fa
	fc = cx
	goto ci
ck:
	jy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+152)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(y)+380))
	dn = base.B2i32(uint32(jz) <= uint32(K))
	goto cl
cm:
	if dn != 0 {
		goto dY
	}
	jB = *(*int32)(unsafe.Add(a, uint32(y)+372))
	if uint32(jB) <= uint32(K) {
		goto dZ
	}
	jC = *(*int32)(unsafe.Add(a, uint32(y)+376))
	if !(uint32(K) < uint32(jC)) {
		ff = *(*int32)(unsafe.Add(a, uint32(y)+360))
		*(*int32)(unsafe.Add(a, uint32(K))) = ff
		*(*int32)(unsafe.Add(a, uint32(y)+360)) = K
		a1 = ff
		a2 = ay
		goto h
	}
dY:
	jD = *(*int32)(unsafe.Add(a, uint32(y)+552))
	bC = base.B2i32(jD == 0)
	goto cn
dZ:
	fe = *(*int32)(unsafe.Add(a, uint32(y)+368))
	*(*int32)(unsafe.Add(a, uint32(K))) = fe
	*(*int32)(unsafe.Add(a, uint32(y)+368)) = K
	a1 = fe
	a2 = ay
	goto h
co:
	fg = jE
	goto cp
cq:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(R == 24) != 0 {
		goto d0
	}
d1:
	jH = m.G1
	if jH == 0 {
		a1 = bC
		a2 = ay
		goto h
	}
	goto cr
d0:
	m.StepsLeft = b - 1
	Fn2257(m, y, K)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		g = y
		h = bC
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = ay
		t = T
		r = S
		s = 24
		goto a
	}
	goto d1
cs:
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = base.B2i32(jJ == 0)
	goto ct
cu:
	if cy != 0 {
		fj = cy
		dp = ay
		goto cA
	}
	jL = *(*int32)(unsafe.Add(a, _consts[2]))
	cz = jL
	goto cv
cw:
	m.StepsLeft = b - 1
	jN = m.T0[cz].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		g = y
		h = cz
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = ay
		t = T
		r = S
		s = 25
		goto a
	}
	do = jN
	goto cx
cy:
	jQ = 28480744
	jR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = jR - do
	jS = 28480780
	jT = *(*int32)(unsafe.Add(a, _consts[4]))
	fh = jT - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = fh
	fi = fh
	goto cz
cB:
	jV = *(*int32)(unsafe.Add(a, _consts[5]))
	cA = jV
	goto cC
cD:
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		g = y
		h = cA
		i = L
		j = N
		k = K
		l = O
		n = P
		o = I
		p = Q
		q = dp
		t = T
		r = S
		s = 26
		goto a
	}
	goto cE
cF:
	dq = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if dq != 0 {
		fd = a1
		K = dq
		ay = a2
		goto cj
	}
	dr = dq
	goto cG
cH:
	j1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = j1
	cI = a3 + 16
	du = 262
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2341(m, bD, 262, 25207821, cI)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		g = bD
		h = cI
		i = cB
		j = cC
		k = cD
		l = cE
		n = cF
		o = a3
		p = du
		q = cG
		t = cL
		r = bE
		s = 27
		goto a
	}
	goto cK
cL:
	dv = bF
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn2347(m, dv)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		g = dv
		h = bG
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		o = aK
		p = a4
		q = bM
		t = bR
		r = bO
		s = 28
		goto a
	}
	goto cO
cP:
	m.G0 = aK + 336
	m.StepsLeft = b
	return a4
}
func Fn2617(m *base.Module) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bl, bm, bn, bo, bp, b, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, f, P, aq, ar, as, Q, R, at, au, S, T, U int32
	var V, bD, bE, bF, bG, bH, bI, bJ, W, bK, bL, av, bM, bN, aw, ax int32
	var bO, X, t, q, j, r, bP, ay, bQ, bR, u, bS, bT, az, bU, s int32
	var v, Y, bV, bW, aA, aB, aC, aD, aE, aF, aG, aH, i, h, w, g int32
	var x, y, z, A, bX, bY, B, bZ, b0, C, b1, b2, b3, b4, b5, b6 int32
	var D, E, k, l, n, o, b7, b8, aI, b9, p, ca, F, aJ, aK, aL int32
	var Z, aa, ab, G, H, I, cb, ac, aM, ad, aN, aO, cc, ae, J, K int32
	var L, N, O, cd, aP, aQ, aR, af, ag, ah, ai, aj, ak, ce, al, aS int32
	var am, aT, aU, cf, aV, aW, aX, aY, an, aZ, ao, a0, a1, a2, a3, a4 int32
	var cg, ap, a5, a6, a7, a8, ch, ci, cj, ck, cl, a9, ba, cm, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, cn, co, cp, cq, cr, cs, c, ct int32
	var cu, cv int32
	e = 0
	bl = m.G1
	if bl == 2 {
		goto e
	}
	f = l0
	P = l1
	aq = e
	ar = e
	as = e
	Q = e
	R = e
	at = e
	au = e
	S = e
	T = e
	U = e
	V = e
f:
	bD = m.G1
	if bD == 2 {
		goto g
	}
	W = e
h:
	bK = m.G1
	if bK == 0 {
		goto i
	}
	X = aq
	t = ar
	q = as
	j = at
	r = au
j:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(W == ay) != 0 {
		goto k
	}
	u = t
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	s = X
	v = u
	Y = Q
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	aD = v
	aE = q
	aF = Y
	aG = R
p:
	aH = s
	i = aD
	h = aE
	w = aF
	g = aG
	x = S
	y = T
	z = U
	A = V
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bX = m.G1
	if bX == 0 {
		goto r
	}
	B = aH
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	C = B
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	D = C
	E = w
	k = x
	l = y
	n = z
	o = A
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(W == 1) != 0 {
		goto x
	}
	p = D
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	aK = p
	aL = E
A:
	Z = aK
	aa = aL
	ab = k
	G = l
	H = n
	I = o
a:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ae = Z
	J = aa
	K = ab
	L = G
	N = H
	O = I
b:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	aR = ae
D:
	af = aR
	ag = J
	ah = K
	ai = L
	aj = N
	ak = O
c:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	aV = af
	aW = ag
	aX = g
	aY = ah
F:
	an = aV
	aZ = h
	ao = aW
	a0 = aX
	a1 = aY
	a2 = ai
	a3 = aj
	a4 = ak
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	a5 = i
I:
	a6 = an
	a7 = a5
	a8 = ao
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	a9 = a7
L:
	ba = a9
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 52
	bp = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bq
	P = bC
	aq = br
	ar = bs
	as = bt
	Q = bu
	R = bv
	at = bw
	au = bx
	S = by
	T = bz
	U = bA
	V = bB
	goto f
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = bk
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 52
	m.StepsLeft = d
	return 0
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	W = bJ
	goto h
i:
	bL = m.G0
	av = bL - 16
	m.G0 = av
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ax = aw * 56
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = ax
	t = ax + bO
	q = aw
	j = av
	r = bM
	goto j
k:
	m.StepsLeft = d - 1
	bQ = Fn2867(m, t)
	a = m.M
	d = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		bb = X
		bc = t
		bd = q
		be = Q
		bf = R
		bg = S
		bh = T
		bi = U
		bj = V
		bk = 0
		goto d
	}
	u = bQ
	goto l
m:
	if u != 0 {
		ba = u
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	az = bT + q
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bU
	v = az
	Y = base.B2i32(1 < az)
	goto n
o:
	if Y != 0 {
		aA = 56
		aB = q & 65534 * aA
		aC = 1
		aD = int32(uint32(v) >> (uint(aC) % 32))
		aE = (q|aC)*aA + s
		aF = aB
		aG = aB + s
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = s
	a7 = v
	a8 = bW
	goto J
r:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	B = base.B2i32(bY == 0)
	goto s
t:
	if B != 0 {
		af = B
		ag = w
		ah = x
		ai = y
		aj = z
		ak = A
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	C = base.B2i32(b0 == 0)
	goto u
v:
	if C != 0 {
		Z = C
		aa = w
		ab = x
		G = y
		H = z
		I = A
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	D = j + 12
	E = b2
	k = b3
	l = b4
	n = b5
	o = b6
	goto w
x:
	m.StepsLeft = d - 1
	b8 = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, r, D, E, k, l, n)
	a = m.M
	d = m.StepsLeft
	aI = 1
	b9 = m.G1
	if b9 == aI {
		bb = D
		bc = i
		bd = h
		be = E
		bf = g
		bg = k
		bh = l
		bi = n
		bj = o
		bk = aI
		goto d
	}
	p = b8
	goto y
z:
	F = base.B2i32(p < 0)
	if p < 0 {
		Z = p
		aa = F
		ab = k
		G = l
		H = n
		I = o
		goto a
	}
	if p != 0 {
		ae = p
		J = F
		K = k
		L = l
		N = n
		O = o
		goto b
	}
	aJ = base.B2i32(uint32(h) <= uint32(g))
	if uint32(h) <= uint32(g) {
		ae = aJ
		J = F
		K = k
		L = l
		N = n
		O = o
		goto b
	}
	aK = aJ
	aL = F
	goto A
B:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = 2
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = 56
	aO = base.I32_div_s(g-ad, aN)
	*(*int32)(unsafe.Add(a, uint32(ac+i<<(uint(aM)%32)))) = aO
	cc = *(*int32)(unsafe.Add(a, uint32(ac+(i^1)<<(uint(aM)%32))))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	an = ad
	aZ = cc*aN + ad
	ao = ac
	a0 = g
	a1 = aO
	a2 = G
	a3 = H
	a4 = I
	goto G
C:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = base.B2i32(aP == 0)
	if aP == 0 {
		af = aQ
		ag = J
		ah = K
		ai = L
		aj = N
		ak = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aR = aQ
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = 2
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = 56
	aU = base.I32_div_s(h-am, aT)
	*(*int32)(unsafe.Add(a, uint32(al+i<<(uint(aS)%32)))) = aU
	cf = *(*int32)(unsafe.Add(a, uint32(al+(i^1)<<(uint(aS)%32))))
	aV = am
	aW = al
	aX = cf*aT + am
	aY = aU
	goto F
H:
	ap = int32(uint32(i) >> 1)
	if ap != 0 {
		aH = an
		i = ap
		h = aZ
		w = ao
		g = a0
		x = a1
		y = a2
		z = a3
		A = a4
		goto q
	}
	a5 = ap
	goto I
K:
	ci = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a6+ci*56)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = base.B2i32(cj == 0)
	ck = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+23)))
	a9 = cl
	goto L
N:
	m.G0 = j + 16
	m.StepsLeft = d
	return ba
}
func Fn2867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hk, hl, hm, hn, ho, d, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, g, a1, fd, a2, a3, c9, a4 int32
	var a5, a6, fe, a7, bK, bL, a8, bM, bN, a9, ba, hH, hI, hJ, hK, hL int32
	var hM, hN, i, hO, hP, da, bO, T, hQ, ff, bP, c, hR, hS, hT, fg int32
	var fh, fi, db, bQ, bR, j, O, hU, fj, hV, hW, f, hX, dc, fk, dd int32
	var fl, de, fm, fn, fo, J, K, P, fp, fq, aH, bb, bc, bd, df, be int32
	var fr, hY, bS, hZ, h0, bf, fs, h1, bT, h2, ft, dg, L, aq, h3, h4 int32
	var h5, U, h6, bg, bh, dh, bU, h7, di, dj, h8, h9, fu, fv, aI, dk int32
	var bV, fw, ia, fx, fy, ib, ic, id, fz, bW, fA, fB, dl, dm, fC, ie int32
	var dn, fD, do, ar, ig, ih, ii, ij, ik, il, im, in, bi, io, bX, bj int32
	var fE, as, aJ, bY, dp, av, dq, ip, fF, bk, fG, dr, ds, bZ, bl, iq int32
	var fH, ir, is, b0, b1, b2, dt, it, iu, fI, iv, fJ, iw, fK, du, dv int32
	var fL, dw, ix, b3, fM, fN, fO, b4, dx, b5, b6, b7, b8, b9, iy, ca int32
	var iz, iA, bm, fP, at, aK, cb, dy, aw, dz, iB, fQ, bn, fR, dA, dB int32
	var cc, bo, iC, fS, iD, iE, cd, ce, cf, dC, iF, iG, iH, fT, iI, fU int32
	var dD, dE, fV, dF, iJ, cg, fW, fX, fY, dG, dH, aL, aM, aN, aO, aP int32
	var iK, iL, ch, ci, iM, iN, iO, aQ, iP, fZ, dI, iQ, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, iR, f0, cj, ax, Q, ck, ay, V, bp, az, aA int32
	var iS, cl, dS, iT, f1, iU, iV, cm, cn, co, iW, iX, iY, f2, dT, dU int32
	var dV, iZ, f3, dW, dX, i0, f4, f5, f6, cp, cq, i1, i2, cr, i3, i4 int32
	var cs, i5, i6, i7, dY, i8, i9, ja, jb, jc, f7, f8, f9, dZ, jd, je int32
	var ct, jf, jg, bq, d0, aR, br, jh, bs, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, ji, gv, gw int32
	var gx, X, bt, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, jj, gy int32
	var cu, aS, jk, jl, cv, jm, jn, cw, jo, jp, jq, d1, jr, js, jt, ju int32
	var jv, gz, gA, gB, d2, jw, jx, cx, jy, jz, gC, bu, jA, gD, cy, aT int32
	var jB, jC, cz, jD, jE, cA, jF, jG, jH, d3, jI, jJ, jK, jL, jM, gE int32
	var gF, gG, d4, jN, jO, cB, jP, jQ, gH, aU, jR, gI, cC, au, jS, jT int32
	var cD, jU, jV, jW, jX, cE, jY, jZ, cF, j0, j1, j2, d5, j3, j4, j5 int32
	var j6, j7, gJ, gK, gL, d6, j8, j9, cG, ka, kb, gM, gN, kc, gO, gP int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, kd, ke, cH int32
	var cI, kf, kg, kh, cJ, ki, gQ, ek, gR, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, kj, cK, kk, kl, km, cL, kn, gS, ez int32
	var cM, ko, kp, kq, gT, cN, kr, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, ks, kt, ku, kv, kw, kx, e, ky int32
	var kz, kA int32
	var aB, kB, kC, kD, kE, kF, kG, kH, cO, bv, gU, bw, gV, cP, bx, gW int64
	var gX, by, bz, kI, aV, N, eA, gY, gZ, g0, g1, g2, R, eB, aW, eC int64
	var bA, eD, cQ, g3, g4, bB, g5, kJ, cR, eE, S, aC, eF, g6, cS, aD int64
	var cT, bC, g7, eG, cU, eH, g8, eI, eJ, eK, eL, cV, cW, cX, cY, cZ int64
	var aE, c0, bD, g9, eM, c1, eN, ha, eO, eP, eQ, eR, aX, aY, aZ, a0 int64
	var eS, eT, eU, eV, eW, bE, W, bF, aF, bG, kK, c2, eX, eY, c3, kL int64
	var eZ, c4, kM, c5, c6, bH, bI, bJ, kN, c7, hb, hc, hd, he, hf, hg int64
	var hh, hi, hj, aj, ak, al, am, an, ao, ap, aG, e0, e1, e2, e3, c8 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, C, D, E, F, G, H, I int64
	_, _, _, _, _, _, _, _ = i9, jb, js, ju, jJ, jL, j4, j6
	h = 0
	aB = 0
	hk = m.G1
	if hk == 2 {
		goto h
	}
	g = l0
	a1 = h
	fd = h
	a2 = h
	a3 = h
	c9 = h
	a4 = h
	cO = aB
	a5 = h
	bv = aB
	a6 = h
	fe = h
	a7 = h
	gU = aB
	bw = aB
	bK = h
	bL = h
	a8 = h
	gV = aB
	bM = h
	cP = aB
	bN = h
	a9 = h
	bx = aB
	ba = h
i:
	hH = m.G1
	if hH == 2 {
		goto j
	}
	i = h
k:
	hO = m.G1
	if hO == 0 {
		goto l
	}
	bO = fd
	T = fe
	by = gU
	bz = gV
m:
	hQ = m.G1
	if hQ == 0 {
		goto n
	}
	bP = bO
	c = c9
o:
	hR = m.G1
	if hR == 0 {
		goto p
	}
	db = bP
	aV = cO
	bQ = bK
	bR = bL
	j = bM
	N = cP
	O = bN
q:
	hU = m.G1
	fj = 0
	if base.B2i32(hU == fj)|base.B2i32(i == fj) != 0 {
		goto r
	}
	f = a6
s:
	hX = m.G1
	if hX == 0 {
		goto t
	}
	fm = a2
	fn = a3
	g0 = aV
	fo = a5
	g1 = bv
	g2 = bw
	J = bQ
	K = bR
	P = a9
	R = bx
u:
	fp = a1
	fq = db
	aH = fm
	bb = fn
	bc = a4
	eB = g0
	bd = fo
	aW = g1
	df = a7
	eC = by
	bA = g2
	be = a8
	eD = bz
	fr = ba
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = m.G1
	if hY == 0 {
		goto w
	}
	ft = fp
	dg = fq
	eE = eB
	L = df
	S = eC
	aC = eD
	aq = fr
x:
	h3 = m.G1
	if h3 == 0 {
		goto y
	}
	bj = ft
	fE = dg
z:
	as = fE
	aJ = aH
	bY = bb
	dp = bc
	cS = eE
	av = bd
	aD = aW
	cT = S
	bC = bA
	dq = be
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip == 0 {
		goto B
	}
	dr = aJ
	ds = bY
	bZ = dp
	bl = dq
C:
	iq = m.G1
	if iq == 0 {
		goto D
	}
	b0 = dr
	b1 = ds
	b2 = bZ
	eG = cS
	dt = av
	cU = cT
	eH = bC
E:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	fJ = b1
G:
	iw = m.G1
	if iw == 0 {
		goto H
	}
	fK = b0
	g8 = aD
I:
	du = fK
	dv = fJ
	fL = b2
	eI = eG
	dw = dt
	eJ = g8
	eK = cU
	eL = eH
J:
	ix = m.G1
	if ix == 0 {
		goto K
	}
	fN = as
	fO = fL
L:
	b4 = bj
	dx = fN
	b5 = du
	b6 = dv
	b7 = fO
	cV = eI
	b8 = dw
	cW = eJ
	cX = eK
	cY = eL
	b9 = bl
c:
	iy = m.G1
	if iy != 0 {
		goto M
	}
	ca = base.B2i32(L <= 0)
N:
	iz = m.G1
	if iz == 0 {
		goto O
	}
	bm = b4
	fP = ca
P:
	at = fP
	aK = b5
	cb = b6
	dy = b7
	cZ = cV
	aw = b8
	aE = cW
	c0 = cX
	bD = cY
	dz = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto R
	}
	dA = aK
	dB = cb
	cc = dy
	bo = dz
S:
	iC = m.G1
	if iC == 0 {
		goto T
	}
	cd = dA
	ce = dB
	cf = cc
	eM = cZ
	dC = aw
	c1 = c0
	eN = bD
U:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	fT = ce
W:
	iI = m.G1
	if iI == 0 {
		goto X
	}
	fU = cd
	ha = aE
Y:
	dD = fU
	dE = fT
	fV = cf
	eO = eM
	dF = dC
	eP = ha
	eQ = c1
	eR = eN
Z:
	iJ = m.G1
	if iJ == 0 {
		goto aa
	}
	fX = at
	fY = fV
ab:
	dG = bm
	dH = fX
	aL = dD
	aM = dE
	aN = fY
	aX = eO
	aO = dF
	aY = eP
	aZ = eQ
	a0 = eR
	aP = bo
d:
	iK = m.G1
	if iK == 0 {
		goto ac
	}
	ch = dG
	ci = dH
ad:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 3) != 0 {
		goto ae
	}
	aQ = ci
af:
	iP = m.G1
	if iP == 0 {
		goto ag
	}
	dI = ch
ah:
	iQ = m.G1
	if iQ == 0 {
		cj = dI
		ax = aQ
		Q = aL
		ck = aM
		ay = aN
		bE = aX
		V = aO
		W = aY
		bp = L
		bF = aZ
		aF = a0
		az = aP
		bG = aC
		aA = aq
		goto ai
	}
	dJ = dI
	dK = aQ
	dL = aL
	dM = aM
	dN = aN
	eS = aX
	dO = aO
	eT = aY
	dP = L
	eU = aZ
	eV = a0
	dQ = aP
	eW = aC
	dR = aq
e:
	iR = m.G1
	if iR != 0 {
		goto aj
	}
	f0 = 0
ak:
	cj = dJ
	ax = f0
	Q = dL
	ck = dM
	ay = dN
	bE = eS
	V = dO
	W = eT
	bp = dP
	bF = eU
	aF = eV
	az = dQ
	bG = eW
	aA = dR
ai:
	iS = m.G1
	if iS == 0 {
		goto al
	}
	cl = cj
	dS = ck
am:
	iT = m.G1
	if iT == 0 {
		goto an
	}
	cm = cl
	cn = dS
	co = bp
	c2 = bF
	eX = aF
ao:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(i == 4) != 0 {
		goto ap
	}
	f2 = cn
aq:
	dT = cm
	dU = f2
	dV = co
	eY = c2
	c3 = eX
ar:
	iZ = m.G1
	if iZ == 0 {
		goto as
	}
	f3 = dT
	dW = dU
	dX = dV
	eZ = eY
	c4 = c3
at:
	i0 = m.G1
	if i0 == 0 {
		goto au
	}
	f5 = f3
av:
	f6 = f5
	cp = dW
	cq = dX
	c5 = eZ
	c6 = c4
aw:
	i1 = m.G1
	if i1 == 0 {
		goto ax
	}
	cr = f6
ay:
	i3 = m.G1
	if i3 == 0 {
		goto az
	}
	cs = cr
aA:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(i == 5) != 0 {
		goto aB
	}
	dY = Q
aC:
	i8 = m.G1
	if i8 == 0 {
		goto aD
	}
	f8 = cs
aE:
	f9 = f8
	dZ = dY
aF:
	jd = m.G1
	if jd == 0 {
		goto aG
	}
	ct = f9
aH:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(i == 6) != 0 {
		goto aI
	}
aJ:
	bq = ct
	d0 = dZ
	aR = cp
	br = cq
	bH = c5
	bI = c6
f:
	jh = m.G1
	if jh == 0 {
		goto aK
	}
	gd = ax
	ge = d0
	hb = bE
	hc = bG
aL:
	gf = bq
	gg = gd
	gh = ge
	gi = aR
	gj = ay
	hd = hb
	gk = V
	he = W
	gl = f
	gm = br
	hf = bH
	hg = bI
	gn = J
	gp = K
	gq = az
	hh = hc
	gr = j
	hi = N
	gs = O
	gt = P
	hj = R
	gu = aA
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	gv = 0
aO:
	gw = gf
	gx = gg
	X = gv
	bt = gi
	Y = gj
	aj = hd
	Z = gk
	ak = he
	aa = gl
	ab = gm
	al = hf
	am = hg
	ac = gn
	ad = gp
	ae = gq
	an = hh
	af = gr
	ao = hi
	ag = gs
	ah = gt
	ap = hj
	ai = gu
aP:
	jj = m.G1
	if jj == 0 {
		goto aQ
	}
	cu = gw
	aS = gx
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
	cv = cu
aT:
	jm = m.G1
	if jm == 0 {
		goto aU
	}
	cw = cv
aV:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(i == 7) != 0 {
		goto aW
	}
	d1 = bt
aX:
	jr = m.G1
	if jr == 0 {
		goto aY
	}
	gA = cw
aZ:
	gB = gA
	d2 = d1
a0:
	jw = m.G1
	if jw == 0 {
		goto a1
	}
	cx = gB
a2:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 8) != 0 {
		goto a3
	}
a4:
	gC = cx
	bu = d2
a5:
	jA = m.G1
	if jA == 0 {
		goto a6
	}
	cy = gC
	aT = aS
a7:
	jB = m.G1
	if jB == 0 {
		goto a8
	}
	cz = cy
a9:
	jD = m.G1
	if jD == 0 {
		goto ba
	}
	cA = cz
bb:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 9) != 0 {
		goto bc
	}
	d3 = bu
bd:
	jI = m.G1
	if jI == 0 {
		goto be
	}
	gF = cA
bf:
	gG = gF
	d4 = d3
bg:
	jN = m.G1
	if jN == 0 {
		goto bh
	}
	cB = gG
bi:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(i == 10) != 0 {
		goto bj
	}
bk:
	gH = cB
	aU = d4
bl:
	jR = m.G1
	if jR == 0 {
		goto bm
	}
	cC = gH
	au = aT
bn:
	jS = m.G1
	if jS == 0 {
		goto bo
	}
	cD = cC
bp:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(i == 11) != 0 {
		goto bq
	}
br:
	jW = m.G1
	if jW == 0 {
		goto bs
	}
	cE = cD
bt:
	jY = m.G1
	if jY == 0 {
		goto bu
	}
	cF = cE
bv:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(i == 12) != 0 {
		goto bw
	}
	d5 = aU
bx:
	j3 = m.G1
	if j3 == 0 {
		goto by
	}
	gK = cF
bz:
	gL = gK
	d6 = d5
bA:
	j8 = m.G1
	if j8 == 0 {
		goto bB
	}
	cG = gL
bC:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(i == 13) != 0 {
		goto bD
	}
bE:
	gM = cG
	gN = d6
bF:
	kc = m.G1
	if kc == 0 {
		goto bG
	}
	gO = gM
	gP = au
	d7 = X
	d8 = gN
	d9 = Y
	e0 = aj
	ea = Z
	e1 = ak
	eb = aa
	ec = ab
	e2 = al
	e3 = am
	ed = ac
	ee = ad
	ef = ae
	c8 = an
	eg = af
	e4 = ao
	eh = ag
	ei = ah
	e5 = ap
	ej = ai
bH:
	kd = m.G1
	if kd == 0 {
		goto bI
	}
	cH = gO
	cI = gP
bJ:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(i == 14) != 0 {
		goto bK
	}
	cJ = d7
bL:
	ki = m.G1
	if cJ != 0 {
		goto bM
	}
	gQ = 1
bN:
	if gQ == 0 {
		cN = cJ
		goto b
	}
	ek = cH
	gR = cI
	el = cJ
	em = d8
	en = c
	eo = d9
	e6 = e0
	ep = ea
	e7 = e1
	eq = eb
	er = ec
	e8 = e2
	e9 = e3
	es = ed
	et = ee
	eu = ef
	fa = c8
	ev = eg
	fb = e4
	ew = eh
	ex = ei
	fc = e5
	ey = ej
bO:
	kj = m.G1
	if kj != 0 {
		goto bP
	}
	cK = T + 8
bQ:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(i == 15) != 0 {
		goto bR
	}
	cL = el
bS:
	kn = m.G1
	if kn == 0 {
		goto bT
	}
	ez = cK
	cM = cL
bU:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(i == 16) != 0 {
		goto bV
	}
	gT = cM
bW:
	cN = gT
b:
	kr = m.G1
	if kr == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 128
	ho = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	kC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	kD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+56))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	kE = *(*int64)(unsafe.Add(a, uint32(d)+68))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+80))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kF = *(*int64)(unsafe.Add(a, uint32(d)+88))
	hB = *(*int32)(unsafe.Add(a, uint32(d)+96))
	kG = *(*int64)(unsafe.Add(a, uint32(d)+100))
	hC = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kH = *(*int64)(unsafe.Add(a, uint32(d)+116))
	hE = *(*int32)(unsafe.Add(a, uint32(d)+124))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = hp
	a1 = hG
	fd = hq
	a2 = hr
	a3 = hF
	c9 = hs
	a4 = hu
	cO = kB
	a5 = ht
	bv = kC
	a6 = hw
	fe = hv
	a7 = hx
	gU = kD
	bw = kE
	bK = hy
	bL = hz
	a8 = hA
	gV = kF
	bM = hB
	cP = kG
	bN = hC
	a9 = hD
	bx = kH
	ba = hE
	goto i
a:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = B
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = A
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 128
	m.StepsLeft = b
	return 0
j:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	i = hN
	goto k
l:
	hP = m.G0
	da = hP - 32
	m.G0 = da
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = 0
	gW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	gX = *(*int64)(unsafe.Add(a, uint32(g)))
	bO = base.B2i32(gX < gW)
	T = da
	by = gW
	bz = gX
	goto m
n:
	if bO != 0 {
		ek = a1
		gR = bO
		el = a2
		em = a3
		en = c9
		eo = a4
		e6 = cO
		ep = a5
		e7 = bv
		eq = a6
		er = a7
		e8 = by
		e9 = bw
		es = bK
		et = bL
		eu = a8
		fa = bz
		ev = bM
		fb = cP
		ew = bN
		ex = a9
		fc = bx
		ey = ba
		goto bO
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bP = base.B2i32(ff == 0)
	c = ff
	goto o
p:
	if bP != 0 {
		gf = a1
		gg = bP
		gh = a2
		gi = a3
		gj = a4
		hd = cO
		gk = a5
		he = bv
		gl = a6
		gm = a7
		hf = by
		hg = bw
		gn = bK
		gp = bL
		gq = a8
		hh = bz
		gr = bM
		hi = cP
		gs = bN
		gt = a9
		hj = bx
		gu = ba
		goto aM
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	db = fh
	aV = base.I64_extend_i32_s(fi)
	bQ = fi
	bR = hS
	j = fg
	N = kI
	O = hT
	goto q
r:
	m.StepsLeft = b - 1
	hV = Fn2266(m, aV)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		k = a1
		l = db
		n = a2
		o = a3
		p = c
		q = a4
		C = aV
		r = a5
		D = bv
		s = a6
		t = a7
		E = by
		F = bw
		u = bQ
		v = bR
		w = a8
		G = bz
		x = j
		H = N
		y = O
		z = a9
		I = bx
		A = ba
		B = 0
		goto a
	}
	f = hV
	goto s
t:
	if f == 0 {
		goto bY
	}
	eA = base.I64_rem_s(N, aV)
	fk = 0
	gY = eA
	gZ = N - eA
	dd = bQ
	fl = bR
	de = base.I32_wrap_i64(eA)
bZ:
	fm = de
	fn = fk
	g0 = gY
	fo = de
	g1 = gZ
	g2 = 0
	J = dd
	K = fl
	P = c + 48
	R = base.I64_extend_i32_s(dd)
	goto u
bY:
	dc = 0
	fk = 7
	gY = aV
	gZ = 0
	dd = dc
	fl = dc
	de = dc
	goto bZ
w:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	bf = bS + h0*56
	fs = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	h1 = base.B2i32(fs == 0)
	if fs == 0 {
		dJ = bS
		dK = h1
		dL = aH
		dM = bb
		dN = bc
		eS = eB
		dO = bd
		eT = aW
		dP = df
		eU = eC
		eV = bA
		dQ = be
		eW = eD
		dR = bf
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	cQ = base.I64_extend_i32_s(bT)
	g3 = cQ + (aW + base.I64_extend_i32_s(aH))
	g4 = cQ
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = g3 + 1
	g5 = int64(uint64(g4) >> 7)
	if g5 != 0 {
		g3 = bB
		g4 = g5
		goto b0
	}
	kJ = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	cR = N + kJ
	h2 = base.B2i32(cR < bB)
	if cR < bB {
		dJ = bS
		dK = h2
		dL = aH
		dM = bb
		dN = bc
		eS = bB
		dO = bd
		eT = aW
		dP = bT
		eU = cQ
		eV = bA
		dQ = be
		eW = cR
		dR = bf
		goto e
	}
	ft = bS
	dg = base.B2i32(127 < uint32(bT))
	eE = bB
	L = bT
	S = cQ
	aC = cR
	aq = bf
	goto x
y:
	if dg == 0 {
		goto b1
	}
	if uint32(L) <= 16383 {
		goto b2
	}
	U = T + 22
	if uint64(S) <= 72057594037927935 {
		goto b3
	}
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(S)
	do = base.I32_wrap_i64(S)
	ar = 128
	ig = int32(uint32(do)>>8) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+7)) = uint8(ig)
	ih = int32(uint32(do)>>15) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(ih)
	ii = int32(uint32(do)>>22) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+5)) = uint8(ii)
	ij = base.I32_wrap_i64(int64(uint64(S)>>29)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(ij)
	ik = base.I32_wrap_i64(int64(uint64(S)>>36)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+3)) = uint8(ik)
	il = base.I32_wrap_i64(int64(uint64(S)>>43)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(il)
	im = base.I32_wrap_i64(int64(uint64(S)>>50)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(im)
	in = base.I32_wrap_i64(int64(uint64(S)>>57)) | ar
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(in)
	bi = 9
b4:
	io = base.B2i32(bi <= 0)
	if bi <= 0 {
		b4 = bi
		dx = io
		b5 = aH
		b6 = bb
		b7 = bc
		cV = eE
		b8 = bd
		cW = aW
		cX = S
		cY = bA
		b9 = be
		goto c
	}
	bX = bi
g:
	bj = bX
	fE = bX
	goto z
b1:
	*(*uint8)(unsafe.Add(a, uint32(T)+22)) = uint8(L)
	bX = 1
	goto g
b2:
	h4 = L & 127
	*(*uint8)(unsafe.Add(a, uint32(T)+23)) = uint8(h4)
	h5 = int32(uint32(L)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(T)+22)) = uint8(h5)
	bX = 2
	goto g
b3:
	h6 = m.G0
	bg = h6 - 16
	eF = S
	bh = 1
	dh = bg + 3
	bU = 0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = base.I32_wrap_i64(eF) | 128
	*(*uint8)(unsafe.Add(a, uint32(bU+(bg+6)))) = uint8(h7)
	di = 1
	dj = bU + di
	g6 = int64(uint64(eF) >> 7)
	if g6 != 0 {
		eF = g6
		bh = bh + di
		dh = dh + di
		bU = dj
		goto b5
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	h9 = h8 & 127
	*(*uint8)(unsafe.Add(a, uint32(bg)+6)) = uint8(h9)
	fu = bh & 3
	fv = 0
	if 4 <= uint32(bh) {
		goto b6
	}
	fA = bU
	fB = fv
b7:
	dl = U + fB
	dm = bg + 6 + fA
	fC = fu
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(ie)
	dn = 1
	fD = fC - dn
	if fD != 0 {
		dl = dl + dn
		dm = dm - dn
		fC = fD
		goto b8
	}
b9:
	bi = dj
	goto b4
b6:
	aI = dh
	dk = fv
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = U + dk
	fw = 3
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fw))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(ia)
	fx = 1
	fy = 2
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fy))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fx))) = uint8(ib)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aI+fx))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fy))) = uint8(ic)
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(bV+fw))) = uint8(id)
	fz = 4
	bW = dk + fz
	if bh&-4 != bW {
		aI = aI - fz
		dk = bW
		goto ca
	}
	if fu == 0 {
		goto b9
	}
	fA = bW ^ -1 + dj
	fB = bW
	goto b7
B:
	if bY != 0 {
		b4 = bj
		dx = as
		b5 = aJ
		b6 = bY
		b7 = dp
		cV = cS
		b8 = av
		cW = aD
		cX = cT
		cY = bC
		b9 = dq
		goto c
	}
	fF = J - aJ
	if as < fF {
		goto cb
	}
	bk = fF
cc:
	if bk != 0 {
		goto cd
	}
ce:
	fG = aJ + bk
	dr = fG
	ds = 0
	bZ = base.B2i32(J != fG)
	bl = bk
	goto C
cb:
	bk = as
	goto cc
cd:
	base.MemoryCopy(m, aJ+f, T+22+(bj-as), bk)
	goto ce
D:
	if bZ != 0 {
		du = dr
		dv = ds
		fL = bZ
		eI = cS
		dw = av
		eJ = aD
		eK = cT
		eL = bC
		goto J
	}
	fH = J - av
	g7 = base.I64_extend_i32_s(av)
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	b0 = fH
	b1 = av + f
	b2 = is
	eG = g7
	dt = 0
	cU = aD + g7
	eH = bC + base.I64_extend_i32_s(fH)
	goto E
F:
	m.StepsLeft = b - 1
	iu = m.T0[b2].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, b1, b0, cU)
	a = m.M
	b = m.StepsLeft
	fI = 1
	iv = m.G1
	if iv == fI {
		k = bj
		l = as
		n = b0
		o = b1
		p = c
		q = b2
		C = eG
		r = dt
		D = aD
		s = f
		t = L
		E = cU
		F = eH
		u = J
		v = K
		w = bl
		G = aC
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aq
		B = fI
		goto a
	}
	fJ = iu
	goto G
H:
	fK = 0
	g8 = aD + R
	goto I
K:
	b3 = as - bl
	fM = base.B2i32(0 < b3)
	if 0 < b3 {
		as = b3
		aJ = du
		bY = dv
		dp = fM
		cS = eI
		av = dw
		aD = eJ
		cT = eK
		bC = eL
		dq = bl
		goto A
	}
	fN = b3
	fO = fM
	goto L
M:
	ca = dx
	goto N
O:
	if ca != 0 {
		dG = b4
		dH = ca
		aL = b5
		aM = b6
		aN = b7
		aX = cV
		aO = b8
		aY = cW
		aZ = cX
		a0 = cY
		aP = b9
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	bm = iA
	fP = L
	goto P
R:
	if cb != 0 {
		dG = bm
		dH = at
		aL = aK
		aM = cb
		aN = dy
		aX = cZ
		aO = aw
		aY = aE
		aZ = c0
		a0 = bD
		aP = dz
		goto d
	}
	fQ = J - aK
	if at < fQ {
		goto cf
	}
	bn = fQ
cg:
	if bn != 0 {
		goto ch
	}
ci:
	fR = aK + bn
	dA = fR
	dB = 0
	cc = base.B2i32(J != fR)
	bo = bn
	goto S
cf:
	bn = at
	goto cg
ch:
	base.MemoryCopy(m, aK+f, L-at+bm, bn)
	goto ci
T:
	if cc != 0 {
		dD = dA
		dE = dB
		fV = cc
		eO = cZ
		dF = aw
		eP = aE
		eQ = c0
		eR = bD
		goto Z
	}
	fS = J - aw
	g9 = base.I64_extend_i32_s(aw)
	iD = *(*int32)(unsafe.Add(a, uint32(K)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	cd = fS
	ce = aw + f
	cf = iE
	eM = g9
	dC = 0
	c1 = aE + g9
	eN = bD + base.I64_extend_i32_s(fS)
	goto U
V:
	m.StepsLeft = b - 1
	iG = m.T0[cf].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, ce, cd, c1)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		k = bm
		l = at
		n = cd
		o = ce
		p = c
		q = cf
		C = eM
		r = dC
		D = aE
		s = f
		t = L
		E = c1
		F = eN
		u = J
		v = K
		w = bo
		G = aC
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aq
		B = 2
		goto a
	}
	fT = iG
	goto W
X:
	fU = 0
	ha = aE + R
	goto Y
aa:
	cg = at - bo
	fW = base.B2i32(0 < cg)
	if 0 < cg {
		at = cg
		aK = dD
		cb = dE
		dy = fW
		cZ = eO
		aw = dF
		aE = eP
		c0 = eQ
		bD = eR
		dz = bo
		goto Q
	}
	fX = cg
	fY = fW
	goto ab
ac:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = iL
	ci = T + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	iN = Fn2784(m, ch, ci)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		k = ch
		l = ci
		n = aL
		o = aM
		p = c
		q = aN
		C = aX
		r = aO
		D = aY
		s = f
		t = L
		E = aZ
		F = a0
		u = J
		v = K
		w = aP
		G = aC
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aq
		B = 3
		goto a
	}
	aQ = iN
	goto af
ag:
	fZ = base.B2i32(aQ == 0)
	if aQ == 0 {
		fp = fZ
		fq = aQ
		aH = aL
		bb = aM
		bc = aN
		eB = aX
		bd = aO
		aW = aY
		df = L
		eC = aZ
		bA = a0
		be = aP
		eD = aC
		fr = aq
		goto v
	}
	dI = fZ
	goto ah
aj:
	f0 = dK
	goto ak
al:
	if ck != 0 {
		f3 = cj
		dW = ck
		dX = bp
		eZ = bF
		c4 = aF
		goto at
	}
	if f != 0 {
		cl = base.B2i32(Q <= V)
		dS = 0
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kK = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = aF + kK
	bq = cj
	d0 = Q
	aR = 0
	br = bp
	bH = bF
	bI = aF
	goto f
an:
	if cl != 0 {
		dT = cl
		dU = dS
		dV = bp
		eY = bF
		c3 = aF
		goto ar
	}
	f1 = Q - V
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	cm = iV
	cn = f1
	co = V + f
	c2 = W + base.I64_extend_i32_s(V)
	eX = aF + base.I64_extend_i32_u(f1)
	goto ao
ap:
	m.StepsLeft = b - 1
	iX = m.T0[cm].(func(*base.Module, int32, int32, int32, int64) int32)(m, K, co, cn, c2)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		k = cm
		l = ax
		n = Q
		o = cn
		p = c
		q = ay
		C = bE
		r = V
		D = W
		s = f
		t = co
		E = c2
		F = eX
		u = J
		v = K
		w = az
		G = bG
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aA
		B = 4
		goto a
	}
	f2 = iX
	goto aq
as:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kL = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = c3 + kL
	f6 = dT
	cp = dU
	cq = dV
	c5 = eY
	c6 = c3
	goto aw
au:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W + base.I64_extend_i32_s(Q)
	kM = *(*int64)(unsafe.Add(a, uint32(j)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = c4 + kM
	f4 = base.B2i32(f == 0)
	if f == 0 {
		bq = f4
		d0 = Q
		aR = dW
		br = dX
		bH = eZ
		bI = c4
		goto f
	}
	f5 = f4
	goto av
ax:
	i2 = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = base.B2i32(i2 == 0)
	goto ay
az:
	if cr != 0 {
		f9 = cr
		dZ = Q
		goto aF
	}
	i4 = *(*int32)(unsafe.Add(a, _consts[2]))
	cs = i4
	goto aA
aB:
	m.StepsLeft = b - 1
	i6 = m.T0[cs].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		k = cs
		l = ax
		n = Q
		o = cp
		p = c
		q = ay
		C = bE
		r = V
		D = W
		s = f
		t = cq
		E = c5
		F = c6
		u = J
		v = K
		w = az
		G = bG
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aA
		B = 5
		goto a
	}
	dY = i6
	goto aC
aD:
	i9 = 28480744
	ja = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = ja - dY
	jb = 28480780
	jc = *(*int32)(unsafe.Add(a, _consts[4]))
	f7 = jc - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = f7
	f8 = f7
	goto aE
aG:
	je = *(*int32)(unsafe.Add(a, _consts[5]))
	ct = je
	goto aH
aI:
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		k = ct
		l = ax
		n = dZ
		o = cp
		p = c
		q = ay
		C = bE
		r = V
		D = W
		s = f
		t = cq
		E = c5
		F = c6
		u = J
		v = K
		w = az
		G = bG
		x = j
		H = N
		y = O
		z = P
		I = R
		A = aA
		B = 6
		goto a
	}
	goto aJ
aK:
	bJ = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bJ
	kN = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kN
	if ax != 0 {
		goto cj
	}
	bs = aR
ck:
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ga = base.B2i32(c7 != bJ)
	if ga == 0 {
		goto cl
	}
cm:
	if bs != 0 {
		gw = bq
		gx = ga
		X = bs
		bt = aR
		Y = ay
		aj = bJ
		Z = V
		ak = W
		aa = f
		ab = br
		al = bH
		am = bI
		ac = J
		ad = K
		ae = az
		an = c7
		af = j
		ao = N
		ag = O
		ah = P
		ap = R
		ai = aA
		goto aP
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gc = base.B2i32(gb == 0)
	if gb == 0 {
		gO = bq
		gP = gc
		d7 = bs
		d8 = aR
		d9 = ay
		e0 = bJ
		ea = V
		e1 = W
		eb = f
		ec = br
		e2 = bH
		e3 = bI
		ed = J
		ee = K
		ef = az
		c8 = c7
		eg = j
		e4 = N
		eh = O
		ei = P
		e5 = R
		ej = aA
		goto bH
	}
	gd = gc
	ge = bs
	hb = bJ
	hc = c7
	goto aL
cj:
	bs = ax
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	goto cm
aN:
	gv = gh
	goto aO
aQ:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cu = base.B2i32(gy == 0)
	aS = gy
	goto aR
aS:
	if cu != 0 {
		gC = cu
		bu = bt
		goto a5
	}
	jl = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = base.B2i32(jl == 0)
	goto aT
aU:
	if cv != 0 {
		gB = cv
		d2 = bt
		goto a0
	}
	jn = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = jn
	goto aV
aW:
	m.StepsLeft = b - 1
	jp = m.T0[cw].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		k = cw
		l = aS
		n = X
		o = bt
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 7
		goto a
	}
	d1 = jp
	goto aX
aY:
	js = 28480744
	jt = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = jt - d1
	ju = 28480780
	jv = *(*int32)(unsafe.Add(a, _consts[4]))
	gz = jv - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = gz
	gA = gz
	goto aZ
a1:
	jx = *(*int32)(unsafe.Add(a, _consts[5]))
	cx = jx
	goto a2
a3:
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, aS)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		k = cx
		l = aS
		n = X
		o = d2
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 8
		goto a
	}
	goto a4
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cy = base.B2i32(gD == 0)
	aT = gD
	goto a7
a8:
	if cy != 0 {
		gH = cy
		aU = bu
		goto bl
	}
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	cz = base.B2i32(jC == 0)
	goto a9
ba:
	if cz != 0 {
		gG = cz
		d4 = bu
		goto bg
	}
	jE = *(*int32)(unsafe.Add(a, _consts[2]))
	cA = jE
	goto bb
bc:
	m.StepsLeft = b - 1
	jG = m.T0[cA].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		k = cA
		l = aT
		n = X
		o = bu
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 9
		goto a
	}
	d3 = jG
	goto bd
be:
	jJ = 28480744
	jK = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = jK - d3
	jL = 28480780
	jM = *(*int32)(unsafe.Add(a, _consts[4]))
	gE = jM - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = gE
	gF = gE
	goto bf
bh:
	jO = *(*int32)(unsafe.Add(a, _consts[5]))
	cB = jO
	goto bi
bj:
	m.StepsLeft = b - 1
	m.T0[cB].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		k = cB
		l = aT
		n = X
		o = d4
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 10
		goto a
	}
	goto bk
bm:
	gI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cC = base.B2i32(gI == 0)
	au = gI
	goto bn
bo:
	if cC != 0 {
		gM = cC
		gN = aU
		goto bF
	}
	jT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cD = jT
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2730(m, cD)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		k = cD
		l = au
		n = X
		o = aU
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 11
		goto a
	}
	goto br
bs:
	jX = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = base.B2i32(jX == 0)
	goto bt
bu:
	if cE != 0 {
		gL = cE
		d6 = aU
		goto bA
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[2]))
	cF = jZ
	goto bv
bw:
	m.StepsLeft = b - 1
	j1 = m.T0[cF].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		k = cF
		l = au
		n = X
		o = aU
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 12
		goto a
	}
	d5 = j1
	goto bx
by:
	j4 = 28480744
	j5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = j5 - d5
	j6 = 28480780
	j7 = *(*int32)(unsafe.Add(a, _consts[4]))
	gJ = j7 - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = gJ
	gK = gJ
	goto bz
bB:
	j9 = *(*int32)(unsafe.Add(a, _consts[5]))
	cG = j9
	goto bC
bD:
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		k = cG
		l = au
		n = X
		o = d6
		p = c
		q = Y
		C = aj
		r = Z
		D = ak
		s = aa
		t = ab
		E = al
		F = am
		u = ac
		v = ad
		w = ae
		G = an
		x = af
		H = ao
		y = ag
		z = ah
		I = ap
		A = ai
		B = 13
		goto a
	}
	goto bE
bG:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(g))) = aG
	cN = X
	goto b
bI:
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	cH = ke
	cI = c + 32
	goto bJ
bK:
	m.StepsLeft = b - 1
	kg = Fn2868(m, cH, g, cI, c8)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = cH
		l = cI
		n = d7
		o = d8
		p = c
		q = d9
		C = e0
		r = ea
		D = e1
		s = eb
		t = ec
		E = e2
		F = e3
		u = ed
		v = ee
		w = ef
		G = c8
		x = eg
		H = e4
		y = eh
		z = ei
		I = e5
		A = ej
		B = 14
		goto a
	}
	cJ = kg
	goto bL
bM:
	gQ = ki
	goto bN
bP:
	cK = gR
	goto bQ
bR:
	m.StepsLeft = b - 1
	kl = Fn2869(m, g, cK)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		k = ek
		l = cK
		n = el
		o = em
		p = en
		q = eo
		C = e6
		r = ep
		D = e7
		s = eq
		t = er
		E = e8
		F = e9
		u = es
		v = et
		w = eu
		G = fa
		x = ev
		H = fb
		y = ew
		z = ex
		I = fc
		A = ey
		B = 15
		goto a
	}
	cL = kl
	goto bS
bT:
	if cL != 0 {
		cN = cL
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gS
	ez = g + 32
	cM = gS
	goto bU
bV:
	m.StepsLeft = b - 1
	kp = Fn2870(m, g, cM, ez)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		k = ek
		l = ez
		n = cM
		o = em
		p = en
		q = eo
		C = e6
		r = ep
		D = e7
		s = eq
		t = er
		E = e8
		F = e9
		u = es
		v = et
		w = eu
		G = fa
		x = ev
		H = fb
		y = ew
		z = ex
		I = fc
		A = ey
		B = 16
		goto a
	}
	gT = kp
	goto bW
bX:
	m.G0 = T + 32
	m.StepsLeft = b
	return cN
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, kK, kL, kM, kN, kO, D, kP, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var kY, kZ, k0, k1, k2, k3, k4, c, L, U, E, bn, bo, eo, bp, b7 int32
	var gy, gz, V, b8, N, gA, W, k5, k6, k7, k8, k9, la, lb, g, lc int32
	var ld, gB, gC, le, d, b9, Z, lf, gD, gE, ep, lg, ca, cb, bq, lh int32
	var gF, li, lj, br, lk, cc, gG, cd, gH, gI, aX, ll, gJ, gK, gL, bs int32
	var eq, lm, ln, gM, lo, aY, lp, gN, ce, er, lq, lr, ls, es, et, eu int32
	var gO, ev, lt, ew, gP, gQ, ex, gR, gS, gT, gU, lu, lv, gV, gW, cf int32
	var cg, bt, ch, ci, ey, lw, ez, eA, eB, eC, eD, eE, lx, ly, lz, gX int32
	var bu, aA, aZ, bv, gY, lA, bw, lB, gZ, g0, eF, eG, lC, lD, lE, cj int32
	var I, ck, bx, aB, aa, lF, g1, cl, a0, lG, cm, lH, g2, aC, a1, lI int32
	var lJ, lK, P, lL, g3, eH, eI, lM, g4, aD, by, cn, g5, g6, g7, lN int32
	var g8, g9, ha, lO, hb, hc, hd, he, hf, hg, hh, hi, hj, co, Q, bz int32
	var a2, am, an, lP, lQ, bA, lR, hk, lS, lT, lU, hl, hm, lV, hn, lW int32
	var cp, C, lX, lY, ho, lZ, l7, l8, bB, ae, ao, l9, hp, ma, hq, mb int32
	var mc, cq, md, hr, eJ, me, hs, bC, cr, mf, ht, hu, hv, a3, a4, hw int32
	var mg, mh, mi, mj, cs, mk, ct, ml, mm, mn, cu, mo, hx, hy, mp, hz int32
	var cv, hA, hB, hC, hD, hE, eK, eL, mq, mr, hF, ms, mt, hG, hH, eM int32
	var eN, eO, eP, eQ, mu, mv, hI, hJ, G, w, cw, hK, hL, e, x, y int32
	var mw, hM, hN, mx, my, bD, cx, bE, mz, mA, mB, cy, mC, eR, hO, mD int32
	var hP, mE, mF, hQ, mG, cz, a5, af, B, A, mH, hR, hS, cA, mI, mJ int32
	var mK, cB, mL, hT, cC, mM, eS, hU, eT, hV, mN, cD, cE, mO, mP, mQ int32
	var cF, mR, hW, cG, bF, mS, mT, cH, mU, mV, hX, hY, cI, ag, ah, mW int32
	var mX, hZ, bG, mY, mZ, m0, bH, m1, h0, h1, m2, bI, h2, h3, cJ, m3 int32
	var eU, eV, eW, h4, m4, m5, h5, cK, eX, h6, m6, m7, h7, h8, eY, h9 int32
	var ia, ib, eZ, ic, m8, m9, id, ie, ig, ih, ii, ij, ik, cL, na, nb int32
	var e0, e1, e2, il, nc, nd, im, in, e3, io, ip, e4, iq, cM, ne, nf int32
	var ng, cN, bJ, ab, nh, ni, nj, J, nk, nl, ir, nm, nn, is, no, np int32
	var bK, ap, nq, it, nr, iu, ns, nt, nu, nv, nw, iv, nx, ny, aE, iw int32
	var nz, nA, nB, nC, nD, nE, nF, ix, nG, nH, cO, nI, iy, nJ, iz, iA int32
	var e5, nK, iB, nL, nM, iC, iD, nN, nO, nP, nQ, nR, nS, nT, iE, nU int32
	var nV, nW, iF, nX, f, nY, iG, cP, nZ, cQ, n0, n1, n2, n3, n4, e6 int32
	var n5, n6, n7, cR, e7, iH, n8, n9, oa, ob, oc, od, oe, iI, of, iJ int32
	var e8, iK, iL, aq, cS, iM, iN, og, oh, iO, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, e9, ou, ov, ow, ox, oy, oz, bL, iP, oA int32
	var iQ, oB, oC, oD, oE, oF, fa, oG, oH, oI, aF, cT, fb, oJ, oK, oL int32
	var oM, oN, oO, oP, iR, oQ, oR, iS, oS, bM, iT, iU, oT, iV, cU, oU int32
	var oV, fc, oW, fd, oX, oY, cV, oZ, o0, o1, o2, o3, o4, fe, o5, o6 int32
	var o7, ff, o8, iW, iX, o9, fg, iY, iZ, i0, H, ai, K, pa, i1, i2 int32
	var pb, pc, pd, pe, pf, a6, pg, ph, pi, pj, pk, pl, aG, cW, cX, cY int32
	var cZ, fh, pm, pn, po, pp, pq, pr, ps, i3, pt, pu, i4, pv, bN, i5 int32
	var i6, pw, i7, px, py, fi, pz, fj, pA, pB, aH, fk, pC, pD, pE, pF int32
	var pG, pH, a7, pI, pJ, pK, fl, pL, i8, pM, fm, fn, pN, pO, pP, pQ int32
	var pR, i9, pS, pT, ja, fo, fp, bO, pU, jb, pV, pW, pX, pY, pZ, c0 int32
	var p0, p1, p2, p3, aI, c1, c2, fq, p4, p5, p6, p7, p8, p9, qa, jc int32
	var qb, qc, jd, qd, bP, je, jf, qe, jg, fr, qf, qg, fs, qh, ft, qi int32
	var qj, a8, fu, qk, ql, qm, qn, qo, qp, c3, qq, qr, qs, fv, qt, R int32
	var qu, jh, c4, qv, ji, jj, qw, qx, qy, qz, qA, a9, qB, qC, qD, qE int32
	var qF, qG, aJ, c5, c6, c7, c8, fw, qH, qI, qJ, qK, qL, qM, qN, jk int32
	var qO, qP, jl, qQ, bQ, jm, jn, qR, jo, qS, qT, fx, qU, fy, qV, qW int32
	var aK, fz, qX, qY, qZ, q0, q1, q2, ba, q3, q4, q5, fA, q6, jp, q7 int32
	var q8, c9, q9, jq, ra, rb, rc, rd, re, bb, rf, rg, rh, ri, rj, rk int32
	var aL, da, db, dc, dd, fB, rl, rm, rn, ro, rp, rq, rr, jr, rs, rt int32
	var js, ru, bR, jt, ju, rv, jv, rw, rx, fC, ry, fD, rz, rA, aM, fE int32
	var rB, rC, rD, rE, rF, rG, bc, rH, rI, rJ, fF, rK, ac, rL, rM, jw int32
	var rN, rO, rP, fG, aj, ak, jx, jy, rQ, fH, rR, rS, rT, rU, rV, bS int32
	var rW, rX, rY, rZ, r0, aN, de, df, dg, fI, r1, r2, r3, r4, r5, r6 int32
	var r7, jz, r8, r9, jA, sa, bT, jB, jC, sb, jD, jE, sc, sd, fJ, se int32
	var fK, sf, sg, aO, dh, sh, si, sj, sk, sl, sm, bU, sn, so, sp, fL int32
	var sq, fM, sr, di, ss, jF, st, su, sv, sw, sx, bd, sy, sz, sA, sB int32
	var sC, sD, aP, dj, dk, dl, dm, fN, sE, sF, sG, sH, sI, sJ, sK, jG int32
	var sL, sM, jH, sN, bV, jI, jJ, sO, jK, sP, sQ, fO, sR, fP, sS, sT int32
	var aQ, fQ, sU, sV, sW, sX, sY, sZ, be, s0, s1, s2, fR, s3, fS, s4 int32
	var aR, s5, s6, s7, fT, s8, s9, ta, tb, tc, bW, td, te, tf, tg, th int32
	var aS, dn, do, dp, fU, ti, tj, tk, tl, tm, tn, to, jL, tp, tq, jM int32
	var tr, bX, jN, jO, ts, jP, jQ, tt, tu, fV, tv, fW, tw, tx, aT, dq int32
	var ty, tz, tA, tB, tC, tD, bY, tE, tF, tG, fX, tH, fY, tI, tJ, tK int32
	var fZ, tL, f0, tM, tN, tO, tP, tQ, bf, tR, tS, tT, tU, tV, tW, aU int32
	var dr, ds, dt, du, f1, tX, tY, tZ, t0, t1, t2, t3, jR, t4, t5, jS int32
	var t6, bZ, jT, jU, t7, jV, t8, t9, f2, ua, f3, ub, uc, aV, f4, ud int32
	var ue, uf, ug, uh, ui, bg, uj, uk, ul, f5, um, jW, un, f6, jX, jY int32
	var jZ, j0, uo, j1, j2, f7, f8, up, j3, uq, ur, us, ut, uu, f9, uv int32
	var uw, ux, aW, dv, ga, uy, uz, uA, uB, uC, uD, uE, j4, uF, uG, j5 int32
	var uH, b0, j6, j7, uI, j8, dw, uJ, uK, gb, uL, gc, uM, uN, dx, uO int32
	var uP, uQ, uR, uS, uT, gd, uU, uV, uW, ge, uX, j9, uY, gf, bh, gg int32
	var gh, gi, gj, b1, gk, gl, uZ, u0, ka, u1, bi, dy, dz, dA, dB, dC int32
	var dD, dE, dF, u2, u3, u4, u5, u6, u7, u8, u9, dG, va, vb, vc, vd int32
	var ve, vf, vg, kb, vh, kc, dH, kd, ke, gm, vi, kf, vj, vk, vl, vm int32
	var vn, vo, vp, kg, vq, vr, vs, vt, vu, vv, vw, dI, vx, vy, vz, vA int32
	var vB, dJ, vC, vD, vE, vF, X, kh, ki, gn, vG, vH, vI, vJ, vK, vL int32
	var vM, gp, vN, vO, kj, vP, dK, dL, vQ, kk, vR, kl, km, gq, vS, kn int32
	var vT, vU, dM, vV, vW, ko, kp, S, vX, vY, kq, vZ, dN, kr, ks, v0 int32
	var v1, kt, v2, ku, v3, gr, v4, v5, dO, v6, v7, v8, v9, wa, wb, wc int32
	var kv, kw, kx, wd, we, wf, wg, wh, wi, dP, wj, wk, wl, wm, ad, ar int32
	var as, at, au, av, aw, ax, ay, wn, wo, wp, az, dQ, dR, dS, b2, dT int32
	var bj, dU, dV, dW, b3, dX, wq, wr, ws, wt, ky, kz, kA, dY, dZ, d0 int32
	var T, d1, O, d2, d3, d4, d5, d6, wu, wv, ww, wx, wy, wz, kB, kC int32
	var gs, wA, wB, wC, gt, d7, d8, d9, bk, ea, eb, ec, ed, ee, ef, eg int32
	var wD, wE, eh, wF, wG, ei, wH, wI, wJ, gu, wK, wL, wM, wN, wO, kD int32
	var kE, kF, wP, wQ, gv, wR, wS, wT, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, wU, wV, wW, wX, wY, wZ, F, w0, w1, w2 int32
	var w3, ej, kG, b4, w4, w5, bl, gw, kH, ek, gx, b5, bm, b6, al, w6 int64
	var z, kI, w7, kJ, el, em, en, v int64
	_, _, _, _ = oi, vj, wL, wN
	Y = 0
	kK = m.G1
	if kK == 2 {
		goto I
	}
	c = l0
	L = l1
	U = l2
	E = l3
	bn = l4
	bo = l5
	eo = l6
	bp = Y
	b7 = Y
	gy = Y
	gz = Y
	V = Y
	b8 = Y
	N = Y
	gA = Y
	ej = 0
	W = Y
J:
	k5 = m.G1
	if k5 == 2 {
		goto K
	}
	g = Y
L:
	lc = m.G1
	if lc == 0 {
		goto M
	}
	d = gy
	b9 = gz
	Z = gA
N:
	lf = m.G1
	if lf == 0 {
		goto O
	}
	ca = b7
	cb = b9
	bq = b8
	b4 = ej
P:
	lh = m.G1
	gF = 0
	if base.B2i32(lh == gF)|base.B2i32(g == gF) != 0 {
		goto Q
	}
	br = bp
R:
	lk = m.G1
	if lk == 0 {
		goto S
	}
	cd = br
	gH = ca
	gI = cb
	aX = bq
	bl = b4
T:
	ll = m.G1
	if ll == 0 {
		goto U
	}
	bs = gH
	eq = gI
V:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(g == 1) != 0 {
		goto W
	}
	aY = cd
X:
	lp = m.G1
	if lp == 0 {
		goto Y
	}
	ce = L
	er = eq
Z:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(g == 2) != 0 {
		goto aa
	}
ab:
	ls = m.G1
	if ls == 0 {
		goto b
	}
	es = ce
	et = aY
	eu = bs
	gO = er
	ev = aX
	gw = bl
ac:
	lt = m.G1
	if lt != 0 {
		goto ad
	}
	ew = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ew != 0 {
		ez = es
		eA = U
		eB = et
		eC = eu
		eD = ew
		eE = ev
		gx = gw
		goto ae
	}
	gP = ew
	gQ = U + 4
af:
	ex = es
	gR = et
	gS = gP
	gT = ev
	kH = gw
	gU = gQ
ag:
	lu = m.G1
	if lu == 0 {
		goto ah
	}
	gV = U
	gW = gR
ai:
	cf = ex
	cg = gV
	bt = gW
	ch = gU
	ci = gS
	ey = gT
	ek = kH
aj:
	lw = m.G1
	if lw == 0 {
		goto ak
	}
	ez = cf
	eA = cg
	eB = bt
	eC = ch
	eD = ci
	eE = ey
	gx = ek
ae:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	lz = m.G1
	if lz == 0 {
		goto b
	}
	gX = ez
	bu = eA
	aA = eB
	aZ = eC
	bv = eD
	gY = eE
	b5 = gx
an:
	lA = m.G1
	if lA == 0 {
		goto ao
	}
	eF = gX
	eG = gY
ap:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(g == 4) != 0 {
		goto aq
	}
ar:
	lE = m.G1
	if lE == 0 {
		goto b
	}
	cj = eF
	I = bu
	ck = aA
	bx = aZ
	aB = bv
	aa = eG
	bm = b5
f:
	lF = m.G1
	if lF == 0 {
		goto as
	}
	cl = cj
	a0 = ck
at:
	lG = m.G1
	if lG == 0 {
		goto au
	}
	aC = cl
	a1 = bx
	b6 = bm
av:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(g == 5) != 0 {
		goto aw
	}
	P = aB
ax:
	lL = m.G1
	if lL == 0 {
		goto ay
	}
	hf = aC
	hg = a0
	hh = a1
	hi = V
	hj = N
az:
	co = hf
	Q = hg
	bz = hh
	a2 = P
	am = hi
	an = hj
	al = b6
g:
	lP = m.G1
	if lP == 0 {
		goto aA
	}
	bA = co
aB:
	lR = m.G1
	if bA != 0 {
		goto aC
	}
	hk = 1
aD:
	if hk != 0 {
		goto aE
	}
	hm = bA
aF:
	lV = m.G1
	if lV == 0 {
		goto aG
	}
	cp = hm
	C = bz
aH:
	lX = m.G1
	if lX == 0 {
		goto aI
	}
	bB = cp
	ae = a2
	ao = W
aJ:
	l9 = m.G1
	if bB != 0 {
		goto aK
	}
	hp = 1
aL:
	if hp != 0 {
		goto aM
	}
	eJ = an
aN:
	me = m.G1
	if me == 0 {
		goto aO
	}
	bC = bB
	cr = am
aP:
	mf = m.G1
	if mf == 0 {
		goto aQ
	}
	hu = bC
	hv = cr
aR:
	a3 = hu
	a4 = hv
	hw = eJ
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = m.G1
	if mg == 0 {
		goto aT
	}
	cs = hw
aU:
	mk = m.G1
	if mk == 0 {
		goto aV
	}
	ct = cs
aW:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(g == 8) != 0 {
		goto aX
	}
	cu = ct
aY:
	mo = m.G1
	if cu != 0 {
		goto aZ
	}
	hx = 1
a0:
	if hx == 0 {
		az = c
		dQ = a3
		dR = I
		dS = E
		b2 = Q
		dT = C
		bj = d
		dU = ae
		dV = a4
		dW = aa
		b3 = cu
		el = al
		dX = ao
		goto w
	}
	hy = cu
a1:
	mp = m.G1
	if mp == 0 {
		goto a2
	}
	hB = a3
	hC = a4
	hD = hy
a3:
	hE = hB
	eK = hC
	eL = hD
a4:
	mq = m.G1
	if mq == 0 {
		goto a5
	}
	hH = hE
a6:
	eM = hH
	eN = ae
	eO = eK
	eP = eL
	eQ = ao
x:
	mu = m.G1
	if mu == 0 {
		goto a7
	}
	hI = eM
a8:
	hJ = hI
	G = I
	w = Q
	cw = C
	hK = eN
	hL = eO
	e = aa
	x = eP
	z = al
	y = eQ
a9:
	mw = m.G1
	if mw == 0 {
		goto ba
	}
	bD = hJ
	cx = hK
	bE = hL
bb:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(g == 9) != 0 {
		goto bc
	}
	cy = cx
bd:
	mC = m.G1
	if mC == 0 {
		goto be
	}
	cz = bD
	a5 = E
	af = cw
	B = cy
	A = bE
bf:
	mH = m.G1
	if mH == 0 {
		goto bg
	}
	cA = cz
bh:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(g == 10) != 0 {
		goto bi
	}
	cB = cA
bj:
	mL = m.G1
	if cB != 0 {
		goto bk
	}
	hT = 1
bl:
	if hT == 0 {
		ad = c
		ar = cB
		as = G
		at = a5
		au = w
		av = af
		aw = d
		ax = B
		ay = A
		goto c
	}
	cC = cB
y:
	mM = m.G1
	if mM == 0 {
		goto bm
	}
	cD = cC
	cE = a5
bn:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(g == 11) != 0 {
		goto bo
	}
	cF = cD
bp:
	mR = m.G1
	if cF != 0 {
		goto bq
	}
	hW = 1
br:
	if hW == 0 {
		ad = c
		ar = cF
		as = G
		at = cE
		au = w
		av = af
		aw = d
		ax = B
		ay = A
		goto c
	}
	cG = cF
	bF = cE
h:
	mS = m.G1
	if mS == 0 {
		goto bs
	}
	cH = cG
bt:
	mU = m.G1
	if mU == 0 {
		goto bu
	}
	cI = cH
	ag = bF
	ah = af
bv:
	mW = m.G1
	if mW == 0 {
		goto bw
	}
	bG = cI
bx:
	mY = m.G1
	if base.B2i32(mY == 0)|base.B2i32(g == 12) != 0 {
		goto by
	}
bz:
	m0 = m.G1
	if m0 == 0 {
		ad = c
		ar = bG
		as = G
		at = ag
		au = w
		av = ah
		aw = d
		ax = B
		ay = A
		goto c
	}
	bH = bG
bA:
	m1 = m.G1
	if m1 == 0 {
		goto bB
	}
	cM = bH
bC:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(g == 13) != 0 {
		goto bD
	}
bE:
	ng = m.G1
	if ng == 0 {
		ad = c
		ar = cM
		as = G
		at = ag
		au = w
		av = ah
		aw = d
		ax = B
		ay = A
		goto c
	}
	cN = cM
	bJ = ag
	ab = ah
z:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(g == 14) != 0 {
		goto bF
	}
	J = cN
bG:
	nk = m.G1
	if nk == 0 {
		goto bH
	}
	bK = G
	ap = bJ
bI:
	nq = m.G1
	if bK != 0 {
		goto bJ
	}
	it = 1
bK:
	if it == 0 {
		gf = c
		bh = J
		gg = bK
		gh = ap
		gi = w
		gj = ab
		b1 = d
		gk = B
		gl = A
		goto A
	}
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(g == 15) != 0 {
		goto bL
	}
	f = w
bM:
	nY = m.G1
	if nY == 0 {
		goto bN
	}
	cP = bK
bO:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(g == 16) != 0 {
		goto bP
	}
bQ:
	oy = m.G1
	oz = m.G1
	if oz != 0 {
		goto bR
	}
	bL = base.B2i32(bo == 0)
bS:
	if bL != 0 {
		goto bT
	}
	iP = 1
bU:
	if iP != 0 {
		goto bV
	}
	iX = bL
bW:
	o9 = m.G1
	if o9 == 0 {
		goto bX
	}
	H = iX
	ai = cP
	K = ab
bY:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(g == 18) != 0 {
		goto bZ
	}
	i8 = ap
b0:
	pM = m.G1
	if pM == 0 {
		goto b1
	}
	fp = i8
	bO = A
b2:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(g == 19) != 0 {
		goto b3
	}
	R = B
b4:
	qu = m.G1
	if qu == 0 {
		goto b5
	}
	c4 = fp
b6:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(g == 20) != 0 {
		goto b7
	}
	jp = c4
b8:
	q7 = m.G1
	if q7 == 0 {
		goto b9
	}
	c9 = jp
ca:
	q9 = m.G1
	if base.B2i32(q9 == 0)|base.B2i32(g == 21) != 0 {
		goto cb
	}
	ac = c9
cc:
	rL = m.G1
	rM = m.G1
	if rM != 0 {
		goto cd
	}
	jw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	rN = *(*int32)(unsafe.Add(a, uint32(f)))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN)+83)))
	if rO == 0 {
		goto ce
	}
	fG = 28481160
cf:
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = jw
	aj = fG
	ak = jw
	jx = base.B2i32(bn|bo == 0)
cg:
	if jx != 0 {
		goto ch
	}
	jy = 1
ci:
	if jy != 0 {
		goto cj
	}
	di = ai
ck:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(g == 23) != 0 {
		goto cl
	}
	fS = di
cm:
	s4 = m.G1
	if s4 == 0 {
		goto cn
	}
co:
	aR = fS
cp:
	s5 = m.G1
	if base.B2i32(s5 == 0)|base.B2i32(g == 24) != 0 {
		goto cq
	}
cr:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(g == 25) != 0 {
		goto cs
	}
	fY = c
ct:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(g == 26) != 0 {
		goto cu
	}
	fZ = fY
cv:
	tL = m.G1
	if base.B2i32(tL == 0)|base.B2i32(g == 27) != 0 {
		goto cw
	}
	jW = fZ
cx:
	un = m.G1
	if un == 0 {
		goto cy
	}
	f7 = jW
	f8 = H
cz:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(g == 28) != 0 {
		goto cA
	}
	j9 = f7
cB:
	uY = m.G1
	if uY == 0 {
		goto b
	}
	gf = j9
	bh = f8
	gg = aR
	gh = ac
	gi = f
	gj = K
	b1 = aj
	gk = R
	gl = ak
A:
	uZ = m.G1
	if uZ == 0 {
		goto cC
	}
	bi = gf
	dy = bh
	dz = gg
	dA = gh
	dB = gi
	dC = gj
	dD = b1
	dE = gk
	dF = gl
cD:
	u2 = m.G1
	if base.B2i32(u2 == 0)|base.B2i32(g == 29) != 0 {
		goto cE
	}
cF:
	vw = m.G1
	if base.B2i32(vw == 0)|base.B2i32(g == 30) != 0 {
		goto cG
	}
cH:
	ad = bi
	ar = dy
	as = dz
	at = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
	ay = dF
c:
	wn = m.G1
	if wn == 0 {
		goto cI
	}
	az = ad
	dQ = ar
	dR = as
	dS = at
	b2 = au
	dT = av
	bj = aw
	dU = ax
	dV = ay
	dW = e
	b3 = x
	el = z
	dX = y
w:
	wq = m.G1
	if wq == 0 {
		goto cJ
	}
	kz = az
cK:
	kA = kz
	dY = dQ
	dZ = dR
	d0 = dS
	T = b2
	d1 = dT
	O = bj
	d2 = dU
	d3 = dV
	d4 = dW
	d5 = b3
	em = el
	d6 = dX
cL:
	wu = m.G1
	if wu == 0 {
		goto cM
	}
	gs = kA
cN:
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 31) != 0 {
		goto cO
	}
cP:
	wC = m.G1
	if wC == 0 {
		goto b
	}
	gt = gs
	d7 = dY
	d8 = dZ
	d9 = d0
	bk = T
	ea = d1
	eb = O
	ec = d2
	ed = d3
	ee = d4
	ef = d5
	en = em
	eg = d6
B:
	wD = m.G1
	if wD == 0 {
		goto cQ
	}
	eh = gt
cR:
	wF = m.G1
	if wF == 0 {
		goto cS
	}
	ei = eh
cT:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(g == 32) != 0 {
		goto cU
	}
	gu = ei
cV:
	wK = m.G1
	if wK == 0 {
		goto cW
	}
	kE = gu
cX:
	kF = kE
cY:
	wP = m.G1
	if wP == 0 {
		goto cZ
	}
	gv = kF
c0:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(g == 33) != 0 {
		goto c1
	}
b:
	wT = m.G1
	if wT == 0 {
		goto c2
	}
c3:
	m.StepsLeft = b
	return
I:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 72
	kO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(D)))
	kQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	kV = *(*int32)(unsafe.Add(a, uint32(D)+28))
	kW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	kY = *(*int32)(unsafe.Add(a, uint32(D)+40))
	kZ = *(*int32)(unsafe.Add(a, uint32(D)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(D)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	w3 = *(*int64)(unsafe.Add(a, uint32(D)+60))
	k3 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	k4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = kP
	L = k4
	U = kQ
	E = kR
	bn = kS
	bo = kT
	eo = kU
	bp = kV
	b7 = kW
	gy = kX
	gz = kY
	V = kZ
	b8 = k0
	N = k1
	gA = k2
	ej = w3
	W = k3
	goto J
a:
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = u
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + 4
	wZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(wZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = eo
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(F)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = t
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 + 72
	m.StepsLeft = b
	return
K:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	g = lb
	goto L
M:
	ld = m.G0
	gB = ld - 48
	m.G0 = gB
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+201)))
	d = gC
	b9 = base.B2i32(le == 0)
	Z = gB
	goto N
O:
	if b9 != 0 {
		cd = bp
		gH = b7
		gI = b9
		aX = b8
		bl = ej
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+196))
	gE = base.B2i32(gD != 1)
	if gD != 1 {
		es = L
		et = bp
		eu = b7
		gO = gE
		ev = b8
		gw = ej
		goto ac
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	lg = base.B2i32(ep == 1)
	if ep == 1 {
		goto c4
	}
	kG = 14
c5:
	ca = lg
	cb = gE
	bq = ep
	b4 = kG
	goto P
c4:
	kG = 19
	goto c5
Q:
	m.StepsLeft = b - 1
	li = Fn2282(m, d, b4)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		h = c
		i = L
		j = U
		k = E
		l = bp
		n = ca
		o = d
		p = cb
		q = V
		r = bq
		s = N
		v = b4
		t = W
		u = 0
		goto a
	}
	br = li
	goto R
S:
	if br == 0 {
		goto c6
	}
	if ca != 0 {
		goto c7
	}
	cc = 14
c8:
	if cc != 0 {
		goto c9
	}
da:
	w5 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = w5
	hJ = L
	G = L
	w = br
	cw = cc
	hK = cb
	hL = V
	e = bq
	x = N
	z = b4
	y = W
	goto a9
c6:
	w4 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = w4
	goto b
c7:
	cc = 19
	goto c8
c9:
	if bq == 1 {
		goto db
	}
	gG = 25215176
dc:
	base.MemoryCopy(m, br, gG, cc)
	goto da
db:
	gG = 25215157
	goto dc
U:
	gJ = U + 4
	gK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gL = base.B2i32(gK == 0)
	if gK == 0 {
		ex = L
		gR = cd
		gS = gL
		gT = aX
		kH = bl
		gU = gJ
		goto ag
	}
	bs = gJ
	eq = gL
	goto V
W:
	m.StepsLeft = b - 1
	ln = Fn3064(m, d, L)
	a = m.M
	b = m.StepsLeft
	gM = 1
	lo = m.G1
	if lo == gM {
		h = c
		i = L
		j = U
		k = E
		l = cd
		n = bs
		o = d
		p = eq
		q = V
		r = aX
		s = N
		v = bl
		t = W
		u = gM
		goto a
	}
	aY = ln
	goto X
Y:
	gN = base.B2i32(0 <= aY)
	if 0 <= aY {
		cf = L
		cg = U
		bt = aY
		ch = bs
		ci = gN
		ey = aX
		ek = bl
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = L
	ce = Z + 32
	er = gN
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2326(m, c, 25307931, ce)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		h = c
		i = ce
		j = U
		k = E
		l = aY
		n = bs
		o = d
		p = er
		q = V
		r = aX
		s = N
		v = bl
		t = W
		u = 2
		goto a
	}
	goto ab
ad:
	gP = gO
	gQ = eu
	goto af
ah:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	gV = ex
	gW = lv
	goto ai
ak:
	if E != 0 {
		gX = cf
		bu = cg
		aA = bt
		aZ = ch
		bv = ci
		gY = ey
		b5 = ek
		goto an
	}
	cj = cf
	I = cg
	ck = bt
	bx = ch
	aB = ci
	aa = bt
	bm = ek
	goto f
al:
	m.StepsLeft = b - 1
	Fn2326(m, c, 25263401, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		h = c
		i = ez
		j = eA
		k = E
		l = eB
		n = eC
		o = d
		p = eD
		q = V
		r = eE
		s = N
		v = gx
		t = W
		u = 3
		goto a
	}
	goto am
ao:
	bw = 1
	lB = base.B2i32(aA == bw)
	if aA == bw {
		cj = lB
		I = bu
		ck = aA
		bx = aZ
		aB = bv
		aa = bw
		bm = b5
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g0 = base.B2i32(gZ == 0)
	if gZ == 0 {
		cj = g0
		I = bu
		ck = aA
		bx = aZ
		aB = bv
		aa = bw
		bm = b5
		goto f
	}
	eF = g0
	eG = bw
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2326(m, c, 25291724, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = c
		i = eF
		j = bu
		k = E
		l = aA
		n = aZ
		o = d
		p = bv
		q = V
		r = eG
		s = N
		v = b5
		t = W
		u = 4
		goto a
	}
	goto ar
as:
	g1 = 0
	cl = base.B2i32(I == g1)
	a0 = g1
	goto at
au:
	if cl != 0 {
		co = cl
		Q = a0
		bz = bx
		a2 = aB
		am = V
		an = N
		al = bm
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	lH = base.B2i32(cm == 0)
	if cm == 0 {
		co = lH
		Q = a0
		bz = cm
		a2 = aB
		am = V
		an = N
		al = bm
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = g2
	a1 = cm
	b6 = base.I64_extend_i32_u(g2) + 1
	goto av
aw:
	m.StepsLeft = b - 1
	lJ = Fn2282(m, d, b6)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		h = c
		i = aC
		j = I
		k = E
		l = a0
		n = a1
		o = d
		p = aB
		q = V
		r = aa
		s = N
		v = b6
		t = W
		u = 5
		goto a
	}
	P = lJ
	goto ax
ay:
	g3 = base.B2i32(P == 0)
	if P == 0 {
		co = aC
		Q = a0
		bz = a1
		a2 = P
		am = g3
		an = N
		al = b6
		goto g
	}
	if aC != 0 {
		goto dd
	}
de:
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+P))) = uint8(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	lM = int32(*(*int8)(unsafe.Add(a, uint32(eI)+uint32(_consts[6]))))
	g4 = base.B2i32(eH <= lM)
	if g4 == eH {
		goto df
	}
	hb = g4
	hc = a1
	hd = g3
	he = N
dg:
	hf = hb
	hg = P
	hh = hc
	hi = hd
	hj = he
	goto az
dd:
	base.MemoryCopy(m, P, a1, aC)
	goto de
df:
	if eI == 91 {
		goto dh
	}
	aD = eI
di:
	by = P
	cn = 1
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cn+P))))
	if g5 == aD {
		goto dk
	}
	g8 = cn
	g9 = g5
dl:
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(g9)
	ha = 1
	by = by + ha
	cn = g8 + ha
	goto dj
dh:
	aD = 93
	goto di
dm:
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(lO)
	hb = by
	hc = aD
	hd = aD
	he = lN
	goto dg
dk:
	g6 = cn + 1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(P+g6))))
	lN = base.B2i32(aD != g7)
	if aD != g7 {
		goto dm
	}
	g8 = g6
	g9 = aD
	goto dl
aA:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	bA = base.B2i32(uint32(lQ) < 2)
	goto aB
aC:
	hk = lR
	goto aD
aE:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(g == 6) != 0 {
		goto dn
	}
	hl = bA
do:
	hm = hl
	goto aF
dn:
	m.StepsLeft = b - 1
	lT = Fn2998(m, c, Q, I)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		h = c
		i = bA
		j = I
		k = E
		l = Q
		n = bz
		o = d
		p = a2
		q = am
		r = aa
		s = an
		v = al
		t = W
		u = 6
		goto a
	}
	hl = lT
	goto do
aG:
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+201)))
	cp = lW
	C = hn
	goto aH
aI:
	if cp != 0 {
		eM = cp
		eN = a2
		eO = am
		eP = an
		eQ = W
		goto x
	}
	lY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+77)))
	*(*uint8)(unsafe.Add(a, uint32(C)+80)) = uint8(lZ)
	l7 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+78)))
	bB = l8 & 1
	ae = c + 4
	ao = l7
	goto aJ
aK:
	hp = l9
	goto aL
aM:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(g == 7) != 0 {
		goto dp
	}
	cq = an
dq:
	md = m.G1
	if cq != 0 {
		goto dr
	}
	hr = 1
ds:
	if hr == 0 {
		az = c
		dQ = bB
		dR = I
		dS = E
		b2 = Q
		dT = C
		bj = d
		dU = ae
		dV = am
		dW = aa
		b3 = cq
		el = al
		dX = ao
		goto w
	}
	eJ = cq
	goto aN
dp:
	hq = 0
	m.StepsLeft = b - 1
	mb = Fn2488(m, C, hq, ae, hq)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		h = c
		i = bB
		j = I
		k = E
		l = Q
		n = C
		o = d
		p = ae
		q = am
		r = aa
		s = an
		v = al
		t = ao
		u = 7
		goto a
	}
	cq = mb
	goto dq
dr:
	hr = md
	goto ds
aO:
	hs = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bC = hs
	cr = base.B2i32(hs < 2)
	goto aP
aQ:
	if cr != 0 {
		hE = bC
		eK = cr
		eL = eJ
		goto a4
	}
	ht = 4
	hu = bC<<(uint(ht)%32) - ht
	hv = bC + 1
	goto aR
aT:
	mh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(mh+a3)))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+78)))
	cs = mj & 1
	goto aU
aV:
	if cs != 0 {
		hy = cs
		goto a1
	}
	ct = a4 - 2
	goto aW
aX:
	m.StepsLeft = b - 1
	mm = Fn2488(m, C, ct, ae, 0)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		h = c
		i = a3
		j = I
		k = E
		l = Q
		n = C
		o = d
		p = ae
		q = a4
		r = aa
		s = ct
		v = al
		t = ao
		u = 8
		goto a
	}
	cu = mm
	goto aY
aZ:
	hx = mo
	goto a0
a2:
	hz = a3 - 16
	cv = a4 - 1
	hA = base.B2i32(2 < uint32(cv))
	if 2 < uint32(cv) {
		a3 = hz
		a4 = cv
		hw = hA
		goto aS
	}
	hB = hz
	hC = cv
	hD = hA
	goto a3
a5:
	if ao&1 == 0 {
		goto dt
	}
du:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+91)))
	ms = base.B2i32(hF == 0)
	if hF == 0 {
		eM = ms
		eN = ae
		eO = eK
		eP = eL
		eQ = ao
		goto x
	}
	mt = *(*int32)(unsafe.Add(a, uint32(C)+24))
	hG = mt | 16
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = hG
	hH = hG
	goto a6
dt:
	mr = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = mr & -2
	goto du
a7:
	w6 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = w6
	mv = base.B2i32(Q == 0)
	if Q == 0 {
		goto b
	}
	hI = mv
	goto a8
ba:
	if bn != 0 {
		goto dv
	}
	hM = 25271095
dw:
	hN = e << 4
	mx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	my = *(*int32)(unsafe.Add(a, uint32(hN+mx)))
	bD = hN
	cx = my
	bE = hM
	goto bb
dv:
	hM = 25172589
	goto dw
bc:
	m.StepsLeft = b - 1
	mA = Fn3065(m, c, w, bE, w, cx)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		h = c
		i = bD
		j = G
		k = E
		l = w
		n = cw
		o = d
		p = cx
		q = bE
		r = e
		s = x
		v = z
		t = y
		u = 9
		goto a
	}
	cy = mA
	goto bd
be:
	if cy != 0 {
		ad = c
		ar = bD
		as = G
		at = E
		au = w
		av = cw
		aw = d
		ax = cy
		ay = bE
		goto c
	}
	eR = 1
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	mD = base.B2i32(hO == eR)
	if hO == eR {
		goto dx
	}
	hP = E
dy:
	mE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(mE+bD)))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	mG = *(*int32)(unsafe.Add(a, uint32(hQ)+388))
	cz = hQ
	a5 = base.B2i32(mG == 0)
	af = hP
	B = mD
	A = mF
	goto bf
dx:
	hP = eR
	goto dy
bg:
	if a5 != 0 {
		cC = cz
		goto y
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+201)))
	if hR != 0 {
		cC = hR
		goto y
	}
	if af == 1 {
		goto dz
	}
	hS = 25215176
dA:
	cA = hS
	goto bh
dz:
	hS = 25215157
	goto dA
bi:
	m.StepsLeft = b - 1
	mJ = Fn3063(m, c, 18, cA, 0, A)
	a = m.M
	b = m.StepsLeft
	mK = m.G1
	if mK == 1 {
		h = c
		i = cA
		j = G
		k = a5
		l = w
		n = af
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 10
		goto a
	}
	cB = mJ
	goto bj
bk:
	hT = mL
	goto bl
bm:
	if bo != 0 {
		cG = cC
		bF = a5
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	hU = *(*int32)(unsafe.Add(a, uint32(eS)+388))
	eT = base.B2i32(hU == 0)
	if hU == 0 {
		cG = eS
		bF = eT
		goto h
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+201)))
	if hV != 0 {
		cG = hV
		bF = eT
		goto h
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(af+bn<<1)+uint32(_consts[7]))))
	cD = mN
	cE = eT
	goto bn
bo:
	m.StepsLeft = b - 1
	mP = Fn3063(m, c, cD, w, 0, A)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		h = c
		i = cD
		j = G
		k = cE
		l = w
		n = af
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 11
		goto a
	}
	cF = mP
	goto bp
bq:
	hW = mR
	goto br
bs:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	cH = mT
	goto bt
bu:
	if cH != 0 {
		cN = cH
		bJ = bF
		ab = af
		goto z
	}
	mV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(mV+e<<4)))
	m.StepsLeft = b - 1
	hY = Fn2489(m, d, w, hX)
	a = m.M
	b = m.StepsLeft
	cI = hX
	ag = base.B2i32(hY == 0)
	ah = hY
	goto bv
bw:
	if ag != 0 {
		bH = cI
		goto bA
	}
	if eo != 0 {
		bi = c
		dy = cI
		dz = G
		dA = ag
		dB = w
		dC = ah
		dD = d
		dE = B
		dF = A
		goto cD
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+43)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = G
	if mX == 2 {
		goto dB
	}
	hZ = 25271095
dC:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = hZ
	bG = Z + 16
	goto bx
dB:
	hZ = 25172589
	goto dC
by:
	m.StepsLeft = b - 1
	Fn2326(m, c, 25189068, bG)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		h = c
		i = bG
		j = G
		k = ag
		l = w
		n = ah
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 12
		goto a
	}
	goto bz
bB:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h0 < h1 {
		goto dD
	}
dE:
	e4 = 0
dF:
	iq = base.B2i32(e4 == 0)
	if e4 == 0 {
		cN = iq
		bJ = ag
		ab = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	cM = iq
	goto bC
dD:
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = h0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = base.B2i32(uint32(bI) < 2)
	h3 = m2 + (bI^h2)<<4
	cJ = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	if bH == 0 {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	eU = m3
	eV = bH
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if eW == h4 {
		goto dI
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+uint32(_consts[8]))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+uint32(_consts[8]))))
	if m4 != m5 {
		goto dJ
	}
dK:
	h5 = 1
	eU = eU + h5
	eV = eV + h5
	goto dH
j:
	ip = bI + 1
	if ip != h1 {
		bI = ip
		goto dG
	}
	goto dE
i:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if h7 == 0 {
		goto dL
	}
	h8 = h7
	eY = w + 1
	h9 = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = (h9 + h8&223) * -1640531535
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if ib != 0 {
		h8 = ib
		eY = eY + 1
		h9 = ia
		goto dM
	}
	eZ = ia
dN:
	ic = *(*int32)(unsafe.Add(a, uint32(cJ)+36))
	if ic != 0 {
		goto dO
	}
	ie = cJ + 28
	ig = cJ + 32
dP:
	ih = 28481140
	ii = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ii == 0 {
		e3 = ih
		goto k
	}
	ij = ig
	ik = ii
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ij)))
	na = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	if eZ != na {
		goto C
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	e0 = nb
	e1 = w
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if e2 == il {
		goto dS
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[8]))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[8]))))
	if nc != nd {
		goto C
	}
dT:
	im = 1
	e0 = e0 + im
	e1 = e1 + im
	goto dR
dJ:
	if h2 != bI {
		goto j
	}
	cK = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[9]))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(cK+bH))))
	if eX == h6 {
		goto dV
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[8]))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6)+uint32(_consts[8]))))
	if m6 != m7 {
		goto j
	}
dW:
	cK = cK + 1
	goto dU
dI:
	if eW != 0 {
		goto dK
	}
	goto i
dV:
	if eX != 0 {
		goto dW
	}
	goto i
dL:
	eZ = 0
	goto dN
dO:
	m8 = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	m9 = base.I32_rem_u_s(eZ, m8)
	id = ic + m9<<3
	ie = id
	ig = id + 4
	goto dP
k:
	io = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if io != 0 {
		e4 = io
		goto dF
	}
	goto j
dX:
	e3 = ih
	goto k
C:
	in = ik - 1
	if in != 0 {
		ij = cL
		ik = in
		goto dQ
	}
	goto dX
dS:
	if e2 != 0 {
		goto dT
	}
	e3 = cL
	goto k
bD:
	m.StepsLeft = b - 1
	Fn2326(m, c, 25203830, Z)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		h = c
		i = cM
		j = G
		k = ag
		l = w
		n = ah
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 13
		goto a
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	ni = Fn2282(m, d, 80)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		h = c
		i = cN
		j = G
		k = bJ
		l = w
		n = ab
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 14
		goto a
	}
	J = ni
	goto bG
bH:
	if J != 0 {
		ir = 4
		base.MemoryFill(m, J+ir, int32(0), int32(76))
		nm = 65535
		*(*uint16)(unsafe.Add(a, uint32(J)+32)) = uint16(nm)
		*(*int32)(unsafe.Add(a, uint32(J))) = w
		nn = 200
		*(*uint16)(unsafe.Add(a, uint32(J)+38)) = uint16(nn)
		*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1
		*(*int32)(unsafe.Add(a, uint32(c)+268)) = J
		is = *(*int32)(unsafe.Add(a, uint32(d)+16))
		no = *(*int32)(unsafe.Add(a, uint32(is+e<<(uint(ir)%32))+12))
		*(*int32)(unsafe.Add(a, uint32(J)+60)) = no
		np = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
		bK = np
		ap = is
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	nl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = nl + 1
	ad = c
	ar = J
	as = G
	at = bJ
	au = w
	av = ab
	aw = d
	ax = B
	ay = A
	goto c
bJ:
	it = nq
	goto bK
bL:
	iu = 0
	ns = m.G1
	if ns == 2 {
		goto dY
	}
	aE = c
	iw = iu
dZ:
	nz = m.G1
	if nz == 2 {
		goto d0
	}
	ix = iu
d1:
	nG = m.G1
	if nG == 0 {
		goto d2
	}
	cO = iw
d3:
	nI = m.G1
	if nI == 0 {
		goto d4
	}
	e5 = cO
d5:
	nK = m.G1
	iB = 0
	if base.B2i32(nK == iB)|base.B2i32(ix == iB) != 0 {
		goto d6
	}
	iC = e5
d7:
	iD = iC
d8:
	nN = m.G1
	if nN == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	nX = m.G1
	if nX == 1 {
		h = c
		i = J
		j = bK
		k = ap
		l = w
		n = ab
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 15
		goto a
	}
	f = iF
	goto bM
dY:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 8
	nw = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(iv)))
	ny = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	aE = nx
	iw = ny
	goto dZ
ea:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = 0
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = aE
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = e5
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 8
	iF = 0
	goto D
d0:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 4
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	ix = nF
	goto d1
d2:
	nH = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	cO = nH
	goto d3
d4:
	if cO != 0 {
		iD = cO
		goto d8
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if iy == 0 {
		goto eb
	}
	iA = iy
ec:
	e5 = iA
	goto d5
eb:
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+27)))
	iz = nJ | 128
	*(*uint16)(unsafe.Add(a, uint32(aE)+27)) = uint16(iz)
	iA = iz
	goto ec
d6:
	m.StepsLeft = b - 1
	nL = Fn2482(m, aE)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto ea
	}
	iC = nL
	goto d7
d9:
	iF = iD
	goto D
bN:
	iG = base.B2i32(f == 0)
	if f == 0 {
		gf = c
		bh = J
		gg = iG
		gh = ap
		gi = f
		gj = ab
		b1 = d
		gk = B
		gl = A
		goto A
	}
	cP = iG
	goto bO
bP:
	cQ = 0
	n0 = m.G1
	if n0 == 2 {
		goto ed
	}
	cR = c
	e7 = 1
	iH = cQ
ee:
	n8 = m.G1
	if n8 == 2 {
		goto ef
	}
	iI = cQ
eg:
	of = m.G1
	if of == 0 {
		goto eh
	}
	aq = cR
	cS = iH
	iM = cQ
	iN = cQ
ei:
	og = m.G1
	if og == 0 {
		goto ej
	}
ek:
	oh = m.G1
	iO = 0
	if base.B2i32(oh == iO)|base.B2i32(iI == iO) != 0 {
		goto el
	}
l:
	ok = m.G1
	if ok == 0 {
		goto em
	}
E:
	ox = m.G1
	if ox == 1 {
		h = c
		i = J
		j = cP
		k = ap
		l = f
		n = ab
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 16
		goto a
	}
	goto bQ
ed:
	n1 = m.G2
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = n3 - 12
	n4 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n5 = *(*int32)(unsafe.Add(a, uint32(e6)))
	n6 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	cR = n5
	e7 = n6
	iH = n7
	goto ee
en:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = 0
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 4
	ot = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aq
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = cS
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 12
	goto E
ef:
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob - 4
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	iI = oe
	goto eg
eh:
	iJ = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	if iJ != 0 {
		goto eo
	}
	e8 = cR
ep:
	iK = *(*int32)(unsafe.Add(a, uint32(e8)+92))
	iL = int32(1) << (uint(e) % 32)
	aq = e8
	cS = iL
	iM = iK
	iN = iK & iL
	goto ei
eo:
	e8 = iJ
	goto ep
ej:
	if iN != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = cS | iM
	if e != 1 {
		goto l
	}
	goto ek
el:
	m.StepsLeft = b - 1
	oi = Fn2346(m, aq)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		goto en
	}
	goto l
em:
	ol = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = cS | ol
	om = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+20)))
	on = om | e7
	*(*uint8)(unsafe.Add(a, uint32(aq)+20)) = uint8(on)
	goto E
bR:
	bL = J
	goto bS
bT:
	iP = oy
	goto bU
bV:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(g == 17) != 0 {
		goto eq
	}
	iW = bL
er:
	iX = iW
	goto bW
eq:
	iQ = 0
	oB = m.G1
	if oB == 2 {
		goto es
	}
	aF = f
	cT = 174
	fb = iQ
et:
	oJ = m.G1
	if oJ == 2 {
		goto eu
	}
	iR = iQ
ev:
	oQ = m.G1
	oR = m.G1
	if oR != 0 {
		goto ew
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	oS = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	bM = iS
	iT = base.B2i32(iS < oS)
ex:
	if iT != 0 {
		goto ey
	}
	iU = 1
ez:
	if iU != 0 {
		goto eA
	}
	fd = aF
eB:
	oX = m.G1
	if oX == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o8 = m.G1
	if o8 == 1 {
		h = c
		i = bL
		j = cP
		k = ap
		l = f
		n = ab
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 17
		goto a
	}
	iW = ff
	goto er
es:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 12
	oF = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = *(*int32)(unsafe.Add(a, uint32(fa)))
	oH = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	aF = oG
	cT = oH
	fb = oI
	goto et
eD:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = cU
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aF
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = bM
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 12
	ff = 0
	goto m
eu:
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM - 4
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	iR = oP
	goto ev
ew:
	bM = fb
	iT = fb
	goto ex
ey:
	iU = oQ
	goto ez
eA:
	oT = m.G1
	iV = 0
	if base.B2i32(oT == iV)|base.B2i32(iR == iV) != 0 {
		goto eE
	}
	fc = aF
eF:
	oW = m.G1
	if oW == 0 {
		goto eG
	}
	fd = fc
	goto eB
eE:
	cU = 0
	m.StepsLeft = b - 1
	oU = Fn2497(m, aF, cT, cU, cU, cU)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		goto eD
	}
	fc = oU
	goto eF
eG:
	ff = fc
	goto m
eC:
	*(*int32)(unsafe.Add(a, uint32(fd)+108)) = bM + 1
	oY = *(*int32)(unsafe.Add(a, uint32(fd)+104))
	cV = oY + bM*20
	kI = 0
	*(*int64)(unsafe.Add(a, uint32(cV)+1)) = kI
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(cV)+9)) = kI
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = 0
	ff = bM
	goto m
bX:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iY = fg + 2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = iY
	iZ = fg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = iZ
	i0 = fg + 3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i0
	H = i0
	ai = iY
	K = iZ
	goto bY
bZ:
	i1 = 2
	i2 = 0
	pb = m.G1
	if pb == i1 {
		goto eH
	}
	aG = f
	cW = 100
	cX = e
	cY = H
	cZ = i1
	fh = i2
eI:
	pm = m.G1
	if pm == 2 {
		goto eJ
	}
	i3 = i2
eK:
	pt = m.G1
	pu = m.G1
	if pu != 0 {
		goto eL
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	pv = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	bN = i4
	i5 = base.B2i32(i4 < pv)
eM:
	if i5 != 0 {
		goto eN
	}
	i6 = 1
eO:
	if i6 != 0 {
		goto eP
	}
	fj = aG
eQ:
	pA = m.G1
	if pA == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	pL = m.G1
	if pL == 1 {
		h = c
		i = H
		j = ai
		k = ap
		l = f
		n = K
		o = d
		p = B
		q = A
		r = e
		s = x
		v = z
		t = y
		u = 18
		goto a
	}
	i8 = fl
	goto b0
eH:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 24
	pf = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(a6)))
	ph = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	aG = pg
	cW = ph
	cX = pi
	cY = pj
	cZ = pk
	fh = pl
	goto eI
eS:
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = 0
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG + 4
	pH = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aG
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = bN
	pI = m.G2
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pK + 24
	fl = 0
	goto n
eJ:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 4
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	i3 = ps
	goto eK
eL:
	bN = fh
	i5 = fh
	goto eM
eN:
	i6 = pt
	goto eO
eP:
	pw = m.G1
	i7 = 0
	if base.B2i32(pw == i7)|base.B2i32(i3 == i7) != 0 {
		goto eT
	}
	fi = aG
eU:
	pz = m.G1
	if pz == 0 {
		goto eV
	}
	fj = fi
	goto eQ
eT:
	m.StepsLeft = b - 1
	px = Fn2497(m, aG, cW, cX, cY, cZ)
	a = m.M
	b = m.StepsLeft
	py = m.G1
	if py == 1 {
		goto eS
	}
	fi = px
	goto eU
eV:
	fl = fi
	goto n
eR:
	*(*int32)(unsafe.Add(a, uint32(fj)+108)) = bN + 1
	pB = *(*int32)(unsafe.Add(a, uint32(fj)+104))
	aH = pB + bN*20
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fk
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cX
	*(*uint16)(unsafe.Add(a, uint32(aH)+2)) = uint16(fk)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(fk)
	fl = bN
	goto n
b1:
	fm = 1
	fn = fm << (uint(e) % 32)
	pN = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = int32(int64(fn) | int64(pN))
	pO = base.B2i32(e == fm)
	if e == fm {
		fo = pO
		goto F
	}
	pP = *(*int32)(unsafe.Add(a, uint32(f)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+16))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ+e<<4)+4))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(pR)+9)))
	pS = base.B2i32(i9 == 0)
	if i9 == 0 {
		fo = pS
		goto F
	}
	pT = *(*int32)(unsafe.Add(a, uint32(f)+160))
	ja = int32(int64(fn) | int64(pT))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = ja
	fo = ja
F:
	fp = fo
	bO = fn
	goto b2
b3:
	jb = 0
	pV = m.G1
	if pV == 2 {
		goto eW
	}
	aI = f
	c1 = 16
	c2 = H
	fq = jb
eX:
	p4 = m.G1
	if p4 == 2 {
		goto eY
	}
	jc = jb
eZ:
	qb = m.G1
	qc = m.G1
	if qc != 0 {
		goto e0
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aI)+108))
	qd = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	bP = jd
	je = base.B2i32(jd < qd)
e1:
	if je != 0 {
		goto e2
	}
	jf = 1
e3:
	if jf != 0 {
		goto e4
	}
	ft = aI
e5:
	qi = m.G1
	if qi == 0 {
		goto e6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qt = m.G1
	if qt == 1 {
		h = c
		i = H
		j = ai
		k = fp
		l = f
		n = K
		o = d
		p = B
		q = bO
		r = e
		s = x
		v = z
		t = y
		u = 19
		goto a
	}
	R = fv
	goto b4
eW:
	pW = m.G2
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = pY - 16
	pZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aI = p0
	c1 = p1
	c2 = p2
	fq = p3
	goto eX
e7:
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fr
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo + 4
	qp = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aI
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = bP
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 16
	fv = 0
	goto o
eY:
	p5 = m.G2
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p7 - 4
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	jc = qa
	goto eZ
e0:
	bP = fq
	je = fq
	goto e1
e2:
	jf = qb
	goto e3
e4:
	qe = m.G1
	jg = 0
	if base.B2i32(qe == jg)|base.B2i32(jc == jg) != 0 {
		goto e8
	}
	fs = aI
e9:
	qh = m.G1
	if qh == 0 {
		goto fa
	}
	ft = fs
	goto e5
e8:
	fr = 0
	m.StepsLeft = b - 1
	qf = Fn2497(m, aI, c1, c2, fr, fr)
	a = m.M
	b = m.StepsLeft
	qg = m.G1
	if qg == 1 {
		goto e7
	}
	fs = qf
	goto e9
fa:
	fv = fs
	goto o
e6:
	*(*int32)(unsafe.Add(a, uint32(ft)+108)) = bP + 1
	qj = *(*int32)(unsafe.Add(a, uint32(ft)+104))
	a8 = qj + bP*20
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = fu
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c2
	*(*uint16)(unsafe.Add(a, uint32(a8)+2)) = uint16(fu)
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(fu)
	fv = bP
	goto o
b5:
	w7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if w7&2 == 0 {
		goto fb
	}
	jh = 1
fc:
	c4 = jh
	goto b6
fb:
	jh = 4
	goto fc
b7:
	ji = 2
	jj = 0
	qw = m.G1
	if qw == ji {
		goto fd
	}
	aJ = f
	c5 = 101
	c6 = e
	c7 = ji
	c8 = c4
	fw = jj
fe:
	qH = m.G1
	if qH == 2 {
		goto ff
	}
	jk = jj
fg:
	qO = m.G1
	qP = m.G1
	if qP != 0 {
		goto fh
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	qQ = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	bQ = jl
	jm = base.B2i32(jl < qQ)
fi:
	if jm != 0 {
		goto fj
	}
	jn = 1
fk:
	if jn != 0 {
		goto fl
	}
	fy = aJ
fm:
	qV = m.G1
	if qV == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q6 = m.G1
	if q6 == 1 {
		h = c
		i = H
		j = ai
		k = c4
		l = f
		n = K
		o = d
		p = R
		q = bO
		r = e
		s = x
		v = z
		t = y
		u = 20
		goto a
	}
	jp = fA
	goto b8
fd:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 24
	qA = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(a9)))
	qC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	qF = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	qG = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	aJ = qB
	c5 = qC
	c6 = qD
	c7 = qE
	c8 = qF
	fw = qG
	goto fe
fo:
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qY))) = 0
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 4
	q2 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = bQ
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + 24
	fA = 0
	goto p
ff:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	jk = qN
	goto fg
fh:
	bQ = fw
	jm = fw
	goto fi
fj:
	jn = qO
	goto fk
fl:
	qR = m.G1
	jo = 0
	if base.B2i32(qR == jo)|base.B2i32(jk == jo) != 0 {
		goto fp
	}
	fx = aJ
fq:
	qU = m.G1
	if qU == 0 {
		goto fr
	}
	fy = fx
	goto fm
fp:
	m.StepsLeft = b - 1
	qS = Fn2497(m, aJ, c5, c6, c7, c8)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		goto fo
	}
	fx = qS
	goto fq
fr:
	fA = fx
	goto p
fn:
	*(*int32)(unsafe.Add(a, uint32(fy)+108)) = bQ + 1
	qW = *(*int32)(unsafe.Add(a, uint32(fy)+104))
	aK = qW + bQ*20
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = fz
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c6
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(fz)
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(fz)
	fA = bQ
	goto p
b9:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	c9 = q8
	goto ca
cb:
	jq = 0
	ra = m.G1
	if ra == 2 {
		goto fs
	}
	aL = f
	da = 101
	db = e
	dc = 5
	dd = c9
	fB = jq
ft:
	rl = m.G1
	if rl == 2 {
		goto fu
	}
	jr = jq
fv:
	rs = m.G1
	rt = m.G1
	if rt != 0 {
		goto fw
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)+108))
	ru = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	bR = js
	jt = base.B2i32(js < ru)
fx:
	if jt != 0 {
		goto fy
	}
	ju = 1
fz:
	if ju != 0 {
		goto fA
	}
	fD = aL
fB:
	rz = m.G1
	if rz == 0 {
		goto fC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	rK = m.G1
	if rK == 1 {
		h = c
		i = H
		j = ai
		k = c9
		l = f
		n = K
		o = d
		p = R
		q = bO
		r = e
		s = x
		v = z
		t = y
		u = 21
		goto a
	}
	ac = fF
	goto cc
fs:
	rb = m.G2
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = rd - 24
	re = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(re)))
	rf = *(*int32)(unsafe.Add(a, uint32(bb)))
	rg = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	rj = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	rk = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	aL = rf
	da = rg
	db = rh
	dc = ri
	dd = rj
	fB = rk
	goto ft
fD:
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = 0
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF + 4
	rG = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aL
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = bR
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 24
	fF = 0
	goto q
fu:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	jr = rr
	goto fv
fw:
	bR = fB
	jt = fB
	goto fx
fy:
	ju = rs
	goto fz
fA:
	rv = m.G1
	jv = 0
	if base.B2i32(rv == jv)|base.B2i32(jr == jv) != 0 {
		goto fE
	}
	fC = aL
fF:
	ry = m.G1
	if ry == 0 {
		goto fG
	}
	fD = fC
	goto fB
fE:
	m.StepsLeft = b - 1
	rw = Fn2497(m, aL, da, db, dc, dd)
	a = m.M
	b = m.StepsLeft
	rx = m.G1
	if rx == 1 {
		goto fD
	}
	fC = rw
	goto fF
fG:
	fF = fC
	goto q
fC:
	*(*int32)(unsafe.Add(a, uint32(fD)+108)) = bR + 1
	rA = *(*int32)(unsafe.Add(a, uint32(fD)+104))
	aM = rA + bR*20
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = db
	*(*uint16)(unsafe.Add(a, uint32(aM)+2)) = uint16(fE)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(aM)+1)) = uint8(fE)
	fF = bR
	goto q
cd:
	aj = d
	ak = bO
	jx = ac
	goto cg
ce:
	rP = *(*int32)(unsafe.Add(a, uint32(f)+104))
	fG = rP + R*20
	goto cf
ch:
	jy = rL
	goto ci
cj:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(g == 22) != 0 {
		goto fH
	}
	fM = ai
fI:
	sr = m.G1
	if sr == 0 {
		aR = fM
		goto cp
	}
	di = fM
	goto ck
fH:
	fH = 0
	rR = m.G1
	if rR == 2 {
		goto fJ
	}
	aN = f
	de = 72
	df = fH
	dg = ai
	fI = fH
fK:
	r1 = m.G1
	if r1 == 2 {
		goto fL
	}
	jz = fH
fM:
	r8 = m.G1
	r9 = m.G1
	if r9 != 0 {
		goto fN
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aN)+108))
	sa = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	bT = jA
	jB = base.B2i32(jA < sa)
fO:
	if jB != 0 {
		goto fP
	}
	jC = 1
fQ:
	if jC != 0 {
		goto fR
	}
	fK = aN
fS:
	sf = m.G1
	if sf == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	sq = m.G1
	if sq == 1 {
		h = c
		i = H
		j = ai
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 22
		goto a
	}
	fM = fL
	goto fI
fJ:
	rS = m.G2
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU - 20
	rV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(rV)))
	rW = *(*int32)(unsafe.Add(a, uint32(bS)))
	rX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	rZ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	aN = rW
	de = rX
	df = rY
	dg = rZ
	fI = r0
	goto fK
fU:
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(si))) = jE
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl + 4
	sm = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aN
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = bT
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp + 20
	fL = 0
	goto r
fL:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 4
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	jz = r7
	goto fM
fN:
	bT = fI
	jB = fI
	goto fO
fP:
	jC = r8
	goto fQ
fR:
	sb = m.G1
	jD = 0
	if base.B2i32(sb == jD)|base.B2i32(jz == jD) != 0 {
		goto fV
	}
	fJ = aN
fW:
	se = m.G1
	if se == 0 {
		goto fX
	}
	fK = fJ
	goto fS
fV:
	jE = 0
	m.StepsLeft = b - 1
	sc = Fn2497(m, aN, de, df, dg, jE)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		goto fU
	}
	fJ = sc
	goto fW
fX:
	fL = fJ
	goto r
fT:
	*(*int32)(unsafe.Add(a, uint32(fK)+108)) = bT + 1
	sg = *(*int32)(unsafe.Add(a, uint32(fK)+104))
	aO = sg + bT*20
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = df
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(dh)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(dh)
	fL = bT
	goto r
cl:
	jF = 0
	st = m.G1
	if st == 2 {
		goto fY
	}
	aP = f
	dj = 151
	dk = e
	dl = di
	dm = 1
	fN = jF
fZ:
	sE = m.G1
	if sE == 2 {
		goto f0
	}
	jG = jF
f1:
	sL = m.G1
	sM = m.G1
	if sM != 0 {
		goto f2
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aP)+108))
	sN = *(*int32)(unsafe.Add(a, uint32(aP)+112))
	bV = jH
	jI = base.B2i32(jH < sN)
f3:
	if jI != 0 {
		goto f4
	}
	jJ = 1
f5:
	if jJ != 0 {
		goto f6
	}
	fP = aP
f7:
	sS = m.G1
	if sS == 0 {
		goto f8
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	s3 = m.G1
	if s3 == 1 {
		h = c
		i = H
		j = di
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 23
		goto a
	}
	fS = fR
	goto cm
fY:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 24
	sx = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(sx)))
	sy = *(*int32)(unsafe.Add(a, uint32(bd)))
	sz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	sA = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	sB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	sC = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	sD = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	aP = sy
	dj = sz
	dk = sA
	dl = sB
	dm = sC
	fN = sD
	goto fZ
f9:
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = 0
	sW = m.G2
	sX = m.G2
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	*(*int32)(unsafe.Add(a, uint32(sW))) = sY + 4
	sZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aP
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = bV
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 + 24
	fR = 0
	goto s
f0:
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH - 4
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	jG = sK
	goto f1
f2:
	bV = fN
	jI = fN
	goto f3
f4:
	jJ = sL
	goto f5
f6:
	sO = m.G1
	jK = 0
	if base.B2i32(sO == jK)|base.B2i32(jG == jK) != 0 {
		goto ga
	}
	fO = aP
gb:
	sR = m.G1
	if sR == 0 {
		goto gc
	}
	fP = fO
	goto f7
ga:
	m.StepsLeft = b - 1
	sP = Fn2497(m, aP, dj, dk, dl, dm)
	a = m.M
	b = m.StepsLeft
	sQ = m.G1
	if sQ == 1 {
		goto f9
	}
	fO = sP
	goto gb
gc:
	fR = fO
	goto s
f8:
	*(*int32)(unsafe.Add(a, uint32(fP)+108)) = bV + 1
	sT = *(*int32)(unsafe.Add(a, uint32(fP)+104))
	aQ = sT + bV*20
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = fQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dm
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dk
	*(*uint16)(unsafe.Add(a, uint32(aQ)+2)) = uint16(fQ)
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(aQ)+1)) = uint8(fQ)
	fR = bV
	goto s
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fS
	goto co
cq:
	m.StepsLeft = b - 1
	Fn3069(m, c, e)
	a = m.M
	b = m.StepsLeft
	s6 = m.G1
	if s6 == 1 {
		h = c
		i = H
		j = aR
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 24
		goto a
	}
	goto cr
cs:
	fT = 0
	s8 = m.G1
	if s8 == 2 {
		goto gd
	}
	aS = f
	dn = 128
	do = fT
	dp = K
	fU = fT
ge:
	ti = m.G1
	if ti == 2 {
		goto gf
	}
	jL = fT
gg:
	tp = m.G1
	tq = m.G1
	if tq != 0 {
		goto gh
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aS)+108))
	tr = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	bX = jM
	jN = base.B2i32(jM < tr)
gi:
	if jN != 0 {
		goto gj
	}
	jO = 1
gk:
	if jO != 0 {
		goto gl
	}
	fW = aS
gm:
	tw = m.G1
	if tw == 0 {
		goto gn
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	tH = m.G1
	if tH == 1 {
		h = c
		i = H
		j = aR
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 25
		goto a
	}
	fY = fX
	goto ct
gd:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 20
	tc = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(tc)))
	td = *(*int32)(unsafe.Add(a, uint32(bW)))
	te = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	tg = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	th = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	aS = td
	dn = te
	do = tf
	dp = tg
	fU = th
	goto ge
gp:
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = jQ
	tA = m.G2
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tA))) = tC + 4
	tD = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aS
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = bX
	tE = m.G2
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tE))) = tG + 20
	fX = 0
	goto t
gf:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 4
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	jL = to
	goto gg
gh:
	bX = fU
	jN = fU
	goto gi
gj:
	jO = tp
	goto gk
gl:
	ts = m.G1
	jP = 0
	if base.B2i32(ts == jP)|base.B2i32(jL == jP) != 0 {
		goto gq
	}
	fV = aS
gr:
	tv = m.G1
	if tv == 0 {
		goto gs
	}
	fW = fV
	goto gm
gq:
	jQ = 0
	m.StepsLeft = b - 1
	tt = Fn2497(m, aS, dn, do, dp, jQ)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		goto gp
	}
	fV = tt
	goto gr
gs:
	fX = fV
	goto t
gn:
	*(*int32)(unsafe.Add(a, uint32(fW)+108)) = bX + 1
	tx = *(*int32)(unsafe.Add(a, uint32(fW)+104))
	aT = tx + bX*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = do
	*(*uint16)(unsafe.Add(a, uint32(aT)+2)) = uint16(dq)
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(dq)
	fX = bX
	goto t
cu:
	m.StepsLeft = b - 1
	tJ = Fn3060(m, f, 78, 6, H, 0, 27728904, -1)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		h = fY
		i = H
		j = aR
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 26
		goto a
	}
	fZ = tJ
	goto cv
cw:
	f0 = 0
	tM = m.G1
	if tM == 2 {
		goto gt
	}
	aU = f
	dr = 129
	ds = f0
	dt = H
	du = K
	f1 = f0
gu:
	tX = m.G1
	if tX == 2 {
		goto gv
	}
	jR = f0
gw:
	t4 = m.G1
	t5 = m.G1
	if t5 != 0 {
		goto gx
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aU)+108))
	t6 = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	bZ = jS
	jT = base.B2i32(jS < t6)
gy:
	if jT != 0 {
		goto gz
	}
	jU = 1
gA:
	if jU != 0 {
		goto gB
	}
	f3 = aU
gC:
	ub = m.G1
	if ub == 0 {
		goto gD
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	um = m.G1
	if um == 1 {
		h = fZ
		i = H
		j = aR
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 27
		goto a
	}
	jW = f5
	goto cx
gt:
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP - 24
	tQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tR = *(*int32)(unsafe.Add(a, uint32(bf)))
	tS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	tU = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	tV = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	tW = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	aU = tR
	dr = tS
	ds = tT
	dt = tU
	du = tV
	f1 = tW
	goto gu
gE:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = 0
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + 4
	ui = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aU
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = bZ
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul + 24
	f5 = 0
	goto u
gv:
	tY = m.G2
	tZ = m.G2
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = t0 - 4
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	jR = t3
	goto gw
gx:
	bZ = f1
	jT = f1
	goto gy
gz:
	jU = t4
	goto gA
gB:
	t7 = m.G1
	jV = 0
	if base.B2i32(t7 == jV)|base.B2i32(jR == jV) != 0 {
		goto gF
	}
	f2 = aU
gG:
	ua = m.G1
	if ua == 0 {
		goto gH
	}
	f3 = f2
	goto gC
gF:
	m.StepsLeft = b - 1
	t8 = Fn2497(m, aU, dr, ds, dt, du)
	a = m.M
	b = m.StepsLeft
	t9 = m.G1
	if t9 == 1 {
		goto gE
	}
	f2 = t8
	goto gG
gH:
	f5 = f2
	goto u
gD:
	*(*int32)(unsafe.Add(a, uint32(f3)+108)) = bZ + 1
	uc = *(*int32)(unsafe.Add(a, uint32(f3)+104))
	aV = uc + bZ*20
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ds
	*(*uint16)(unsafe.Add(a, uint32(aV)+2)) = uint16(f4)
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(f4)
	f5 = bZ
	goto u
cy:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	jX = 0
	jY = base.B2i32(f6 <= jX)
	if jY == jX {
		goto gI
	}
	j1 = f6
	j2 = jY
gJ:
	f7 = j1
	f8 = j2
	goto cz
gI:
	jZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	j0 = jZ + f6*20 - 18
	uo = 8
	*(*uint16)(unsafe.Add(a, uint32(j0))) = uint16(uo)
	j1 = j0
	j2 = jZ
	goto gJ
cA:
	j3 = 0
	uq = m.G1
	if uq == 2 {
		goto gK
	}
	aW = f
	dv = 123
	ga = j3
gL:
	uy = m.G1
	if uy == 2 {
		goto gM
	}
	j4 = j3
gN:
	uF = m.G1
	uG = m.G1
	if uG != 0 {
		goto gO
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aW)+108))
	uH = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	b0 = j5
	j6 = base.B2i32(j5 < uH)
gP:
	if j6 != 0 {
		goto gQ
	}
	j7 = 1
gR:
	if j7 != 0 {
		goto gS
	}
	gc = aW
gT:
	uM = m.G1
	if uM == 0 {
		goto gU
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	uX = m.G1
	if uX == 1 {
		h = f7
		i = f8
		j = aR
		k = ac
		l = f
		n = K
		o = aj
		p = R
		q = ak
		r = e
		s = x
		v = z
		t = y
		u = 28
		goto a
	}
	j9 = ge
	goto cB
gK:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 12
	uu = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(uu)))
	uv = *(*int32)(unsafe.Add(a, uint32(f9)))
	uw = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	aW = uv
	dv = uw
	ga = ux
	goto gL
gV:
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = dw
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS + 4
	uT = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(uT)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = aW
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = b0
	uU = m.G2
	uV = m.G2
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	*(*int32)(unsafe.Add(a, uint32(uU))) = uW + 12
	ge = 0
	goto v
gM:
	uz = m.G2
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = uB - 4
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	j4 = uE
	goto gN
gO:
	b0 = ga
	j6 = ga
	goto gP
gQ:
	j7 = uF
	goto gR
gS:
	uI = m.G1
	j8 = 0
	if base.B2i32(uI == j8)|base.B2i32(j4 == j8) != 0 {
		goto gW
	}
	gb = aW
gX:
	uL = m.G1
	if uL == 0 {
		goto gY
	}
	gc = gb
	goto gT
gW:
	dw = 0
	m.StepsLeft = b - 1
	uJ = Fn2497(m, aW, dv, dw, dw, dw)
	a = m.M
	b = m.StepsLeft
	uK = m.G1
	if uK == 1 {
		goto gV
	}
	gb = uJ
	goto gX
gY:
	ge = gb
	goto v
gU:
	*(*int32)(unsafe.Add(a, uint32(gc)+108)) = b0 + 1
	uN = *(*int32)(unsafe.Add(a, uint32(gc)+104))
	dx = uN + b0*20
	kJ = 0
	*(*int64)(unsafe.Add(a, uint32(dx)+1)) = kJ
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(dx)+9)) = kJ
	*(*int32)(unsafe.Add(a, uint32(dx)+16)) = 0
	ge = b0
	goto v
cC:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+202)))
	if u0&6 == 0 {
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	*(*int32)(unsafe.Add(a, uint32(bh)+28)) = ka | 131072
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+202)))
	if u1&4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+28)) = ka | 131073
	goto b
cE:
	u3 = m.G1
	if u3 == 2 {
		goto gZ
	}
	dG = bi
g0:
	va = m.G1
	if va == 2 {
		goto g1
	}
	kb = 0
g2:
	vh = m.G1
	if vh == 0 {
		goto g3
	}
	gm = dG
g4:
	vi = m.G1
	kf = 0
	if base.B2i32(vi == kf)|base.B2i32(kb == kf) != 0 {
		goto g5
	}
d:
	vv = m.G1
	if vv == 1 {
		h = bi
		i = dy
		j = dz
		k = dA
		l = dB
		n = dC
		o = dD
		p = dE
		q = dF
		r = e
		s = x
		v = z
		t = y
		u = 29
		goto a
	}
	goto cF
gZ:
	u4 = m.G2
	u5 = m.G2
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u4))) = u6 - 4
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	dG = u9
	goto g0
g6:
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = 0
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	kg = 4
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + kg
	vq = m.G2
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = gm
	vs = m.G2
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	*(*int32)(unsafe.Add(a, uint32(vs))) = vu + kg
	goto d
g1:
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd - 4
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	kb = vg
	goto g2
g3:
	kc = *(*int32)(unsafe.Add(a, uint32(dG)+112))
	if kc != 0 {
		goto g7
	}
	dH = dG
g8:
	kd = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	ke = int32(1) << (uint(e) % 32)
	if kd&ke != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(dH)+92)) = int32(int64(kd) | int64(ke))
	if e != 1 {
		goto d
	}
	gm = dH
	goto g4
g7:
	dH = kc
	goto g8
g5:
	m.StepsLeft = b - 1
	vj = Fn2346(m, gm)
	a = m.M
	b = m.StepsLeft
	vk = m.G1
	if vk == 1 {
		goto g6
	}
	goto d
cG:
	dI = 0
	vx = m.G1
	if vx == 2 {
		goto g9
	}
	X = bi
	kh = dI
	ki = dI
	gn = dI
ha:
	vG = m.G1
	if vG == 2 {
		goto hb
	}
	gp = dI
hc:
	vN = m.G1
	if vN == 0 {
		goto hd
	}
	dK = kh
	dL = ki
he:
	vQ = m.G1
	if vQ == 0 {
		goto hf
	}
	gq = dK
hg:
	vS = m.G1
	kn = 0
	if base.B2i32(vS == kn)|base.B2i32(gp == kn) != 0 {
		goto hh
	}
	dM = gq
hi:
	vV = m.G1
	if vV == 0 {
		goto hj
	}
	ko = X
hk:
	kp = ko
	S = dM
hl:
	vX = m.G1
	vY = m.G1
	if vY != 0 {
		goto hm
	}
	kq = *(*int32)(unsafe.Add(a, uint32(S)+108))
	vZ = *(*int32)(unsafe.Add(a, uint32(S)+112))
	dN = kq
	kr = base.B2i32(kq < vZ)
hn:
	if kr != 0 {
		goto ho
	}
	ks = 1
hp:
	if ks != 0 {
		goto hq
	}
	gr = dN
hr:
	v4 = m.G1
	if v4 == 0 {
		goto hs
	}
G:
	v6 = m.G1
	if v6 == 0 {
		goto ht
	}
e:
	wm = m.G1
	if wm == 1 {
		h = bi
		i = dy
		j = dz
		k = dA
		l = dB
		n = dC
		o = dD
		p = dE
		q = dF
		r = e
		s = x
		v = z
		t = y
		u = 30
		goto a
	}
	goto cH
g9:
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 16
	vB = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(vB)))
	vC = *(*int32)(unsafe.Add(a, uint32(dJ)))
	vD = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	vF = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	X = vC
	kh = vF
	ki = vD
	gn = vE
	goto ha
H:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = kx
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = kv
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(dP)+12)) = gn
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 16
	goto e
hb:
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ - 4
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	gp = vM
	goto hc
hd:
	vO = *(*int32)(unsafe.Add(a, uint32(X)+48))
	kj = vO + 1
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = kj
	vP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dK = vP
	dL = kj
	goto he
hf:
	if dK != 0 {
		kp = X
		S = dK
		goto hl
	}
	kk = *(*int32)(unsafe.Add(a, uint32(X)+112))
	if kk == 0 {
		goto hu
	}
	km = kk
hv:
	gq = km
	goto hg
hu:
	vR = int32(*(*uint16)(unsafe.Add(a, uint32(X)+27)))
	kl = vR | 128
	*(*uint16)(unsafe.Add(a, uint32(X)+27)) = uint16(kl)
	km = kl
	goto hv
hh:
	m.StepsLeft = b - 1
	vT = Fn2482(m, X)
	a = m.M
	b = m.StepsLeft
	vU = m.G1
	if vU == 1 {
		kv = X
		kw = gq
		kx = 0
		goto H
	}
	dM = vT
	goto hi
hj:
	vW = base.B2i32(dM == 0)
	if dM == 0 {
		goto e
	}
	ko = vW
	goto hk
hm:
	dN = kp
	kr = gn
	goto hn
ho:
	ks = vX
	goto hp
hq:
	v0 = m.G1
	if base.B2i32(v0 == 0)|base.B2i32(gp == 1) != 0 {
		goto hw
	}
	ku = dN
hx:
	v3 = m.G1
	if v3 == 0 {
		goto G
	}
	gr = ku
	goto hr
hw:
	m.StepsLeft = b - 1
	v1 = Fn2497(m, S, 4, 0, dL, -1)
	a = m.M
	b = m.StepsLeft
	kt = 1
	v2 = m.G1
	if v2 == kt {
		kv = dN
		kw = S
		kx = kt
		goto H
	}
	ku = v1
	goto hx
hs:
	*(*int32)(unsafe.Add(a, uint32(S)+108)) = gr + 1
	v5 = *(*int32)(unsafe.Add(a, uint32(S)+104))
	dO = v5 + gr*20
	*(*int32)(unsafe.Add(a, uint32(dO)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(dO)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(dO))) = 4
	goto G
ht:
	v7 = *(*int32)(unsafe.Add(a, uint32(S)+156))
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = v7 | 1
	v8 = *(*int32)(unsafe.Add(a, uint32(S)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+16))
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+4))
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(wa)+9)))
	if wb == 0 {
		goto e
	}
	wc = *(*int32)(unsafe.Add(a, uint32(S)+160))
	*(*int32)(unsafe.Add(a, uint32(S)+160)) = wc | 1
	goto e
cI:
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+27)))
	wp = wo | 256
	*(*uint16)(unsafe.Add(a, uint32(ad)+27)) = uint16(wp)
	kA = ad
	dY = ar
	dZ = as
	d0 = at
	T = au
	d1 = av
	O = aw
	d2 = ax
	d3 = ay
	d4 = e
	d5 = x
	em = z
	d6 = y
	goto cL
cJ:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b3
	wr = *(*int32)(unsafe.Add(a, uint32(az)+40))
	*(*int32)(unsafe.Add(a, uint32(az)+40)) = wr + 1
	ws = int32(*(*uint16)(unsafe.Add(a, uint32(az)+27)))
	wt = ws | 256
	*(*uint16)(unsafe.Add(a, uint32(az)+27)) = uint16(wt)
	if b2 == 0 {
		goto b
	}
	ky = base.B2i32(bj == 0)
	if bj == 0 {
		gt = ky
		d7 = dQ
		d8 = dR
		d9 = dS
		bk = b2
		ea = dT
		eb = bj
		ec = dU
		ed = dV
		ee = dW
		ef = b3
		en = el
		eg = dX
		goto B
	}
	kz = ky
	goto cK
cM:
	wv = *(*int32)(unsafe.Add(a, uint32(O)+380))
	if uint32(wv) <= uint32(T) {
		goto hy
	}
	ww = *(*int32)(unsafe.Add(a, uint32(O)+372))
	if uint32(ww) <= uint32(T) {
		goto hz
	}
	wy = *(*int32)(unsafe.Add(a, uint32(O)+376))
	if !(uint32(T) < uint32(wy)) {
		wz = *(*int32)(unsafe.Add(a, uint32(O)+360))
		*(*int32)(unsafe.Add(a, uint32(T))) = wz
		*(*int32)(unsafe.Add(a, uint32(O)+360)) = T
		goto b
	}
hy:
	kB = *(*int32)(unsafe.Add(a, uint32(O)+552))
	kC = base.B2i32(kB == 0)
	if kB == 0 {
		gt = kC
		d7 = dY
		d8 = dZ
		d9 = d0
		bk = T
		ea = d1
		eb = O
		ec = d2
		ed = d3
		ee = d4
		ef = d5
		en = em
		eg = d6
		goto B
	}
	gs = kC
	goto cN
hz:
	wx = *(*int32)(unsafe.Add(a, uint32(O)+368))
	*(*int32)(unsafe.Add(a, uint32(T))) = wx
	*(*int32)(unsafe.Add(a, uint32(O)+368)) = T
	goto b
cO:
	m.StepsLeft = b - 1
	Fn2257(m, O, T)
	a = m.M
	b = m.StepsLeft
	wB = m.G1
	if wB == 1 {
		h = gs
		i = dY
		j = dZ
		k = d0
		l = T
		n = d1
		o = O
		p = d2
		q = d3
		r = d4
		s = d5
		v = em
		t = d6
		u = 31
		goto a
	}
	goto cP
cQ:
	wE = *(*int32)(unsafe.Add(a, _consts[1]))
	eh = base.B2i32(wE == 0)
	goto cR
cS:
	if eh != 0 {
		kF = eh
		goto cY
	}
	wG = *(*int32)(unsafe.Add(a, _consts[2]))
	ei = wG
	goto cT
cU:
	m.StepsLeft = b - 1
	wI = m.T0[ei].(func(*base.Module, int32) int32)(m, bk)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		h = ei
		i = d7
		j = d8
		k = d9
		l = bk
		n = ea
		o = eb
		p = ec
		q = ed
		r = ee
		s = ef
		v = en
		t = eg
		u = 32
		goto a
	}
	gu = wI
	goto cV
cW:
	wL = 28480744
	wM = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = wM - gu
	wN = 28480780
	wO = *(*int32)(unsafe.Add(a, _consts[4]))
	kD = wO - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = kD
	kE = kD
	goto cX
cZ:
	wQ = *(*int32)(unsafe.Add(a, _consts[5]))
	gv = wQ
	goto c0
c1:
	m.StepsLeft = b - 1
	m.T0[gv].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	wS = m.G1
	if wS == 1 {
		h = gv
		i = d7
		j = d8
		k = d9
		l = bk
		n = ea
		o = eb
		p = ec
		q = ed
		r = ee
		s = ef
		v = en
		t = eg
		u = 33
		goto a
	}
	goto b
c2:
	m.G0 = Z + 48
	goto c3
}
func Fn3101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, e1, e2, e3, e4, e5, E, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, d, f, z, bz, cf, aa, cg, ch, ci, cj int32
	var L, bA, ck, H, cl, fl, fm, fn, fo, fp, fq, fr, h, fs, ft, cm int32
	var cn, bB, co, cp, bC, cq, cr, cs, ct, cu, cv, cw, fu, fv, aO, ar int32
	var I, x, aP, T, ab, K, as, fw, cx, fx, cy, fy, bD, aQ, aR, fz int32
	var cz, cA, fA, fB, bE, fC, cB, aS, bF, aT, fD, aU, fE, cC, fF, fG int32
	var fH, cD, fI, fJ, fK, aV, aW, fL, bG, fM, aX, aY, fN, fO, at, fP int32
	var cE, fQ, cF, cG, bH, fR, fS, fT, aZ, fU, fV, cH, b, cI, fW, cJ int32
	var cK, fX, cL, bI, A, fY, fZ, f0, B, f1, cM, f2, cN, cO, f3, cP int32
	var cQ, bJ, au, e, f4, f5, f6, bK, f7, f8, f9, cR, ga, av, a0, gb int32
	var cS, gc, cT, gd, ge, bL, gf, a1, gg, cU, aw, cV, cW, cX, cY, Q int32
	var gh, cZ, gi, c0, c1, gj, c2, c3, c4, gk, a2, g, gl, bM, gm, gn int32
	var c5, gp, c6, gq, a3, ax, gr, c7, gs, gt, gu, bN, gv, a4, gw, c8 int32
	var ac, c9, da, db, dc, dd, gx, de, a5, a6, gy, gz, df, bO, gA, gB int32
	var ad, ae, af, dg, dh, gC, gD, gE, gF, gG, di, dj, dk, dl, bP, bQ int32
	var bR, gH, dm, gI, a7, ay, C, gJ, dn, gK, gL, gM, bS, gN, a8, gO int32
	var gP, ag, do, dp, dq, gQ, dr, gR, gS, gT, ds, ah, y, D, gU, gV int32
	var gW, dt, du, gX, gY, gZ, bT, g0, a9, g1, g2, ai, dv, dw, U, g3 int32
	var g4, g5, dx, g6, ba, dy, dz, dA, g7, dB, dC, dD, dE, g8, az, bb int32
	var bc, bd, g9, dF, ha, dG, hb, hc, bU, hd, be, he, dH, aA, dI, dJ int32
	var dK, aB, J, hf, hg, bf, hh, dL, hi, aC, bg, hj, dM, hk, dN, dO int32
	var hl, hm, bV, hn, bh, ho, dP, bi, dQ, dR, dS, dT, R, hp, hq, dU int32
	var hr, V, aD, aj, hs, dV, ht, bW, hu, hv, hw, hx, hy, W, hz, hA int32
	var hB, hC, hD, hE, hF, O, bj, bk, bl, bm, bX, dW, hG, hH, hI, hJ int32
	var hK, hL, hM, dX, hN, hO, dY, hP, bn, dZ, d0, hQ, d1, hR, hS, bY int32
	var hT, bo, hU, hV, X, bZ, b0, hW, hX, hY, hZ, d2, h0, h1, h2, h3 int32
	var h4, h5, h6, Y, h7, h8, h9, d3, ia, b1, ib, d4, ic, id, ak, d5 int32
	var b2, ie, ig, ih, d6, d7, ii, ij, d8, ik, d9, ea, eb, ec, ed, ee int32
	var il, ef, b3, im, in, eg, eh, ei, N, aE, S, P, io, ip, iq, ej int32
	var ek, ir, is, it, b4, iu, bp, iv, iw, al, el, b5, ix, iy, bq, iz int32
	var em, iA, br, aF, iB, en, iC, eo, iD, iE, b6, iF, bs, iG, ep, aG int32
	var eq, er, b7, am, iH, iI, es, iJ, bt, et, eu, iK, iL, iM, b8, iN int32
	var bu, iO, iP, an, ev, ew, ex, iQ, bv, iR, iS, aH, iT, iU, bw, b9 int32
	var iV, aI, Z, aJ, iW, ey, iX, iY, iZ, ca, i0, ez, i1, eA, ao, eB int32
	var eC, eD, eE, eF, i2, cb, i3, i4, i5, eG, i6, aK, ap, i7, eH, i8 int32
	var eI, i9, ja, cc, jb, eJ, jc, eK, aL, eL, eM, eN, eO, jd, eP, je int32
	var aM, aq, jf, eQ, jg, eR, jh, ji, cd, jj, eS, jk, eT, aN, eU, eV int32
	var ce, eW, jl, jm, eX, jn, bx, eY, eZ, jo, e0, jp, jq, jr, js, jt int32
	var by, ju, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var jv, jw, jx, jy, jz, jA, F, jB, jC, jD int32
	_ = jp
	G = 0
	e1 = m.G1
	if e1 == 2 {
		goto j
	}
	d = l0
	f = l1
	z = l2
	bz = G
	cf = G
	aa = G
	cg = G
	ch = G
	ci = G
	cj = G
	L = G
	bA = G
	ck = G
	H = G
	cl = G
k:
	fl = m.G1
	if fl == 2 {
		goto l
	}
	h = G
m:
	fs = m.G1
	if fs == 0 {
		goto n
	}
	aO = bz
	ar = cf
	I = cg
	x = ch
	aP = ci
	T = cj
	ab = bA
	K = ck
	as = cl
o:
	fw = m.G1
	if fw == 0 {
		goto p
	}
	bD = aO
	aQ = ar
	aR = aP
q:
	fz = m.G1
	cz = 0
	if base.B2i32(fz == cz)|base.B2i32(h == cz) != 0 {
		goto r
	}
	bE = aQ
s:
	fC = m.G1
	if bE != 0 {
		goto t
	}
	cB = 1
u:
	if cB == 0 {
		goto b
	}
	aS = bD
	bF = bE
	aT = aR
c:
	fD = m.G1
	if fD != 0 {
		goto v
	}
	aU = base.B2i32(x == 1)
w:
	fE = m.G1
	if fE == 0 {
		goto x
	}
	aV = aU
	aW = aT
y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	aX = aV
	aY = aW
d:
	fN = m.G1
	if fN == 0 {
		goto B
	}
	at = aS
C:
	fP = m.G1
	if fP == 0 {
		goto D
	}
	bH = aX
E:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	aZ = at
G:
	fU = m.G1
	if fU == 0 {
		goto H
	}
	cH = bH
I:
	b = aZ
	cI = cH
J:
	fW = m.G1
	if fW == 0 {
		goto K
	}
	bI = cI
	A = aY
L:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	B = bI
N:
	f1 = m.G1
	if f1 == 0 {
		goto O
	}
	bJ = aa
	au = T
	e = ab
P:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bK = bJ
R:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	f9 = m.G1
	if f9 == 0 {
		goto U
	}
	av = bK
	a0 = au
V:
	gb = m.G1
	if av != 0 {
		goto W
	}
	cS = 1
X:
	if cS != 0 {
		goto Y
	}
	a1 = a0
Z:
	gg = m.G1
	if gg == 0 {
		goto aa
	}
	cV = av
	cW = I
ab:
	cX = cV
	cY = cW
	Q = a1
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	a2 = cX
	g = cY
ae:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	c5 = a2
ag:
	gp = m.G1
	if gp == 0 {
		goto ah
	}
	a3 = c5
	ax = L
ai:
	gr = m.G1
	if ax != 0 {
		goto aj
	}
	c7 = 1
ak:
	if c7 != 0 {
		goto al
	}
	a4 = a3
am:
	gw = m.G1
	if gw == 0 {
		goto an
	}
	da = a4
	db = ax
ao:
	dc = da
	dd = db
ap:
	gx = m.G1
	if gx == 0 {
		goto aq
	}
	a5 = dc
	a6 = dd
ar:
	gy = m.G1
	gz = m.G1
	if gz != 0 {
		goto as
	}
	if a6 != 0 {
		bP = a5
		bQ = a6
		bR = H
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(df)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	ad = bO
	ae = a5 ^ -1
	af = df
	dg = base.B2i32(0 <= gA+gB)
at:
	if dg != 0 {
		goto au
	}
	dh = 1
av:
	if dh != 0 {
		goto aw
	}
ax:
	gF = m.G1
	if gF == 0 {
		goto ay
	}
	dk = ad
	dl = ae
az:
	bP = dk
	bQ = dl
	bR = af
e:
	gH = m.G1
	if gH == 0 {
		goto aA
	}
	a7 = bP
	ay = bQ
	C = bR
aB:
	gJ = m.G1
	if C != 0 {
		goto aC
	}
	dn = 1
aD:
	if dn != 0 {
		goto aE
	}
	a8 = a7
aF:
	gO = m.G1
	if gO == 0 {
		goto aG
	}
	dp = a8
aH:
	dq = dp
aI:
	gQ = m.G1
	if gQ == 0 {
		goto aJ
	}
	ah = dq
	y = Q
	D = ay
aK:
	gU = m.G1
	gV = m.G1
	if gV != 0 {
		goto aL
	}
	if D != 0 {
		U = ah
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = base.B2i32(ah < gW)
aM:
	if dt != 0 {
		goto aN
	}
	du = 1
aO:
	if du != 0 {
		goto aP
	}
	a9 = ah
aQ:
	g1 = m.G1
	if g1 == 0 {
		goto aR
	}
	dw = a9
aS:
	U = dw
f:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 12) != 0 {
		goto aT
	}
	dx = B
aU:
	g6 = m.G1
	if g6 == 0 {
		goto aV
	}
	az = z
	bb = dx
	bc = x
	bd = A
aW:
	g9 = m.G1
	if az != 0 {
		goto aX
	}
	dF = 1
aY:
	if dF != 0 {
		goto aZ
	}
	be = bc
a0:
	he = m.G1
	if he == 0 {
		goto a1
	}
	dI = az
	dJ = bb
a2:
	dK = dI
	aB = dJ
	J = be
a3:
	hf = m.G1
	if hf == 0 {
		goto a4
	}
	bf = dK
a5:
	hh = m.G1
	if hh == 0 {
		goto a6
	}
	aC = bf
	bg = bd
a7:
	hj = m.G1
	if aC != 0 {
		goto a8
	}
	dM = 1
a9:
	if dM != 0 {
		goto ba
	}
	bh = bg
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	dQ = aC
	dR = aB
bd:
	dS = dQ
	dT = dR
	R = bh
be:
	hp = m.G1
	if hp == 0 {
		goto bf
	}
	V = dS
	aD = dT
	aj = U
bg:
	hs = m.G1
	if aD != 0 {
		goto bh
	}
	dV = 1
bi:
	if dV != 0 {
		goto bj
	}
	d4 = aD
bk:
	ic = m.G1
	if ic == 0 {
		goto bl
	}
	d5 = d4
bm:
	b2 = d5
bn:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(h == 16) != 0 {
		goto bo
	}
bp:
	ih = m.G1
	if ih == 0 {
		goto bq
	}
	eb = V
	ec = b2
	ed = aj
	ee = R
br:
	il = m.G1
	if il == 0 {
		goto bs
	}
	eh = eb
	ei = ec
bt:
	N = eh
	aE = ei
	S = ed
	P = ee
bu:
	io = m.G1
	ip = m.G1
	if ip != 0 {
		goto bv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ej = base.B2i32(aE < iq)
bw:
	if ej != 0 {
		goto bx
	}
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
	bp = aE
bA:
	iv = m.G1
	if iv == 0 {
		goto bB
	}
	el = bp
bC:
	b5 = el
bD:
	ix = m.G1
	if ix == 0 {
		goto bE
	}
	bq = f
bF:
	iz = m.G1
	if iz == 0 {
		goto bG
	}
	br = bq
	aF = b5
bH:
	iB = m.G1
	if aF != 0 {
		goto bI
	}
	en = 1
bJ:
	if en != 0 {
		goto bK
	}
	bs = br
bL:
	iG = m.G1
	if iG == 0 {
		goto bM
	}
	eq = bs
	er = aF
bN:
	b7 = eq
	am = er
g:
	iH = m.G1
	iI = m.G1
	if iI != 0 {
		goto bO
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = es
	et = base.B2i32(es < iJ)
bP:
	if et != 0 {
		goto bQ
	}
	eu = 1
bR:
	if eu != 0 {
		goto bS
	}
	bu = bt
bT:
	iO = m.G1
	if iO == 0 {
		goto bU
	}
	ew = bu
bV:
	ex = ew
bW:
	iQ = m.G1
	if iQ == 0 {
		goto bX
	}
	aI = d
	Z = ex
	aJ = am
bY:
	iW = m.G1
	if aI != 0 {
		goto bZ
	}
	ey = 1
b0:
	if ey != 0 {
		goto b1
	}
	ez = aI
b2:
	i1 = m.G1
	if i1 == 0 {
		goto b3
	}
	eC = ez
	eD = g
b4:
	eE = eC
	eF = eD
b5:
	i2 = m.G1
	if i2 == 0 {
		goto b6
	}
	aK = eE
	ap = eF
b7:
	i7 = m.G1
	if aK != 0 {
		goto b8
	}
	eH = 1
b9:
	if eH != 0 {
		goto ca
	}
	eJ = aK
cb:
	jc = m.G1
	if jc == 0 {
		goto cc
	}
	eL = eJ
	eM = J
cd:
	eN = eL
	eO = eM
ce:
	jd = m.G1
	if jd == 0 {
		goto cf
	}
	aM = eN
	aq = eO
cg:
	jf = m.G1
	if aM != 0 {
		goto ch
	}
	eQ = 1
ci:
	if eQ != 0 {
		goto cj
	}
	eS = aM
ck:
	jk = m.G1
	if jk == 0 {
		goto cl
	}
	eU = eS
	eV = aq
cm:
	ce = eU
	eW = eV
cn:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto co
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = eX
	eY = base.B2i32(eX < jn)
cp:
	if eY != 0 {
		goto cq
	}
	eZ = 1
cr:
	if eZ != 0 {
		goto cs
	}
ct:
	js = m.G1
	if js == 0 {
		goto cu
	}
b:
	ju = m.G1
	if ju == 0 {
		goto cv
	}
cw:
	m.StepsLeft = c
	return
j:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 60
	e5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fc = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fe = *(*int32)(unsafe.Add(a, uint32(E)+36))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+40))
	fg = *(*int32)(unsafe.Add(a, uint32(E)+44))
	fh = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fi = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+56))
	fk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = e6
	f = fk
	z = e7
	bz = e8
	cf = e9
	aa = fa
	cg = fb
	ch = fc
	ci = fd
	cj = ff
	L = fe
	bA = fg
	ck = fh
	H = fi
	cl = fj
	goto k
a:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = w
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = as
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 60
	m.StepsLeft = c
	return
l:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	h = fr
	goto m
n:
	ft = m.G0
	cm = ft - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cn + 2
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cp == 0 {
		goto cx
	}
	bC = co + 12
	cq = -1
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = cq + 1
	cs = *(*int32)(unsafe.Add(a, uint32(bC)))
	ct = bC + 16
	if cp != cs {
		bC = ct
		cq = cr
		goto cy
	}
	cu = ct
	cv = cr
	cw = cs
cz:
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+388))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = cu
	ar = co
	I = fv
	x = cv
	aP = base.B2i32(fu == 0)
	T = bB
	ab = cw
	K = cn
	as = cm
	goto o
cx:
	cu = bz
	cv = -32768
	cw = bA
	goto cz
p:
	if aP != 0 {
		aS = aO
		bF = ar
		aT = aP
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+201)))
	if cx != 0 {
		aS = aO
		bF = ar
		aT = cx
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = x << 4
	fy = *(*int32)(unsafe.Add(a, uint32(cy+ar)))
	bD = cy
	aQ = fy
	aR = fx
	goto q
r:
	cA = 0
	m.StepsLeft = c - 1
	fA = Fn3063(m, d, 27, aR, cA, aQ)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		i = d
		j = f
		k = z
		l = bD
		n = aQ
		o = aa
		p = I
		q = x
		r = aR
		s = T
		t = L
		u = ab
		v = H
		w = cA
		goto a
	}
	bE = fA
	goto s
t:
	cB = fC
	goto u
v:
	aU = bF
	goto w
x:
	if aU != 0 {
		aX = aU
		aY = aT
		goto d
	}
	cC = x << 4
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(cC+fG)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+9)))
	fI = base.B2i32(cD == 0)
	if cD == 0 {
		aX = fI
		aY = cC
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aV = fK
	aW = fJ
	goto y
z:
	bG = 1
	m.StepsLeft = c - 1
	Fn3276(m, d, x, aV, bG, aW)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == bG {
		i = d
		j = f
		k = z
		l = aS
		n = aV
		o = aa
		p = I
		q = x
		r = aW
		s = T
		t = L
		u = ab
		v = H
		w = bG
		goto a
	}
	goto A
B:
	fO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = fO
	goto C
D:
	if at != 0 {
		b = at
		cI = aX
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if cE == 0 {
		goto cA
	}
	cG = cE
cB:
	bH = cG
	goto E
cA:
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	cF = fQ | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(cF)
	cG = cF
	goto cB
F:
	m.StepsLeft = c - 1
	fS = Fn2482(m, d)
	a = m.M
	c = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = d
		j = f
		k = z
		l = at
		n = bH
		o = aa
		p = I
		q = x
		r = aY
		s = T
		t = L
		u = ab
		v = H
		w = 2
		goto a
	}
	aZ = fS
	goto G
H:
	fV = base.B2i32(aZ == 0)
	if aZ == 0 {
		goto b
	}
	cH = fV
	goto I
K:
	cJ = 0
	cK = base.B2i32(cJ <= z)
	if cK == cJ {
		goto cC
	}
	cL = z
cD:
	bI = cK
	A = cL
	goto L
cC:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cL = fX
	goto cD
M:
	m.StepsLeft = c - 1
	fZ = Fn3174(m, d, f)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = bI
		o = aa
		p = I
		q = x
		r = A
		s = T
		t = L
		u = ab
		v = H
		w = 3
		goto a
	}
	B = fZ
	goto N
O:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cM + 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	cN = 0
	cO = base.B2i32(B == cN)
	if cO == cN {
		goto cE
	}
	cQ = cO
cF:
	bJ = cQ
	au = f2
	e = cM
	goto P
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	cQ = cP
	goto cF
Q:
	m.StepsLeft = c - 1
	f5 = Fn3060(m, b, 120, e, 0, au, B, -9)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = bJ
		p = I
		q = x
		r = A
		s = au
		t = L
		u = e
		v = H
		w = 4
		goto a
	}
	bK = f5
	goto R
S:
	m.StepsLeft = c - 1
	Fn3061(m, d, K, x, I, 113)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = bK
		p = I
		q = x
		r = A
		s = au
		t = L
		u = e
		v = H
		w = 5
		goto a
	}
	goto T
U:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+112))
	av = base.B2i32(cR < ga)
	a0 = cR
	goto V
W:
	cS = gb
	goto X
Y:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 6) != 0 {
		goto cG
	}
	bL = a0
cH:
	gf = m.G1
	if gf == 0 {
		cX = av
		cY = I
		Q = bL
		goto ac
	}
	a1 = bL
	goto Z
cG:
	cT = 0
	m.StepsLeft = c - 1
	gd = Fn2497(m, b, 35, K, cT, cT)
	a = m.M
	c = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = av
		p = I
		q = x
		r = A
		s = a0
		t = L
		u = e
		v = H
		w = 6
		goto a
	}
	bL = gd
	goto cH
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = cU + a1*20
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aw))) = 35
	cV = cU
	cW = aw
	goto ab
ad:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if cZ == 0 {
		goto cI
	}
	c1 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(c1)
	gj = *(*int32)(unsafe.Add(a, uint32(c1&255<<2+d)+132))
	c2 = gj
cJ:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if c3 != 0 {
		goto cK
	}
	c4 = d
cL:
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+20)) = uint8(gk)
	a2 = as + 12
	g = c2
	goto ae
cI:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c0 = gi + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c0
	c2 = c0
	goto cJ
cK:
	c4 = c3
	goto cL
af:
	bM = 0
	m.StepsLeft = c - 1
	gm = Fn3252(m, d, f, K, g, bM, a2, bM, bM)
	a = m.M
	c = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a2
		p = g
		q = x
		r = A
		s = Q
		t = L
		u = e
		v = H
		w = 7
		goto a
	}
	c5 = gm
	goto ag
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a3 = c6
	ax = base.B2i32(c6 < gq)
	goto ai
aj:
	c7 = gr
	goto ak
al:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 8) != 0 {
		goto cM
	}
	bN = a3
cN:
	gv = m.G1
	if gv == 0 {
		dc = bN
		dd = ax
		goto ap
	}
	a4 = bN
	goto am
cM:
	m.StepsLeft = c - 1
	gt = Fn2497(m, b, 141, e, g, 0)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a3
		p = g
		q = x
		r = A
		s = Q
		t = ax
		u = e
		v = H
		w = 8
		goto a
	}
	bN = gt
	goto cN
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = c8 + a4*20
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = 141
	da = ac
	db = c8
	goto ao
aq:
	de = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a5 = de
	a6 = base.B2i32(de == 0)
	goto ar
as:
	ad = a5
	ae = a6
	af = H
	dg = H
	goto at
au:
	dh = gy
	goto av
aw:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(h == 9) != 0 {
		goto cO
	}
cP:
	gE = m.G1
	if gE == 0 {
		bP = ad
		bQ = ae
		bR = af
		goto e
	}
	goto ax
cO:
	m.StepsLeft = c - 1
	Fn3250(m, ad, af, ae)
	a = m.M
	c = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = ad
		p = g
		q = x
		r = A
		s = Q
		t = ae
		u = e
		v = af
		w = 9
		goto a
	}
	goto cP
ay:
	gG = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	di = gG + ae<<2
	dj = *(*int32)(unsafe.Add(a, uint32(af)+108))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = di
	dl = dj
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a7 = dm
	ay = Q + 1
	C = base.B2i32(dm < gI)
	goto aB
aC:
	dn = gJ
	goto aD
aE:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(h == 10) != 0 {
		goto cQ
	}
	bS = a7
cR:
	gN = m.G1
	if gN == 0 {
		dq = bS
		goto aI
	}
	a8 = bS
	goto aF
cQ:
	m.StepsLeft = c - 1
	gL = Fn2497(m, b, 39, K, ay, 0)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = a7
		p = g
		q = x
		r = A
		s = Q
		t = ay
		u = e
		v = C
		w = 10
		goto a
	}
	bS = gL
	goto cR
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = gP + a8*20
	do = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ag))) = 39
	dp = ag
	goto aH
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+83)))
	if gS != 0 {
		goto cS
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = gT + Q*20
cT:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dr
	ah = dr
	y = K + 1
	D = base.B2i32(0 <= z)
	goto aK
cS:
	ds = 28481160
	goto cT
aL:
	dt = D
	goto aM
aN:
	du = gU
	goto aO
aP:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(h == 11) != 0 {
		goto cU
	}
	bT = ah
cV:
	g0 = m.G1
	if g0 == 0 {
		U = bT
		goto f
	}
	a9 = bT
	goto aQ
cU:
	m.StepsLeft = c - 1
	gY = Fn2497(m, b, 149, A, x, 0)
	a = m.M
	c = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = ah
		p = g
		q = x
		r = A
		s = y
		t = D
		u = e
		v = C
		w = 11
		goto a
	}
	bT = gY
	goto cV
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = g2 + a9*20
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ai))) = 149
	dw = ai
	goto aS
aT:
	m.StepsLeft = c - 1
	g4 = Fn3060(m, b, 114, y, A, x, B, -9)
	a = m.M
	c = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		i = d
		j = f
		k = z
		l = b
		n = B
		o = U
		p = g
		q = x
		r = A
		s = y
		t = D
		u = e
		v = C
		w = 12
		goto a
	}
	dx = g4
	goto aU
aV:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dy = 0
	dz = base.B2i32(ba <= dy)
	if dz == dy {
		goto cW
	}
	dD = dz
	dE = A
cX:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	az = base.B2i32(ba < g8)
	bb = dD
	bc = ba
	bd = dE
	goto aW
cW:
	dA = ba * 20
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dB = dA + g7 - 18
	if 0 <= z {
		goto cY
	}
	dC = 1
cZ:
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(dC)
	dD = dB
	dE = dA
	goto cX
cY:
	dC = 17
	goto cZ
aX:
	dF = g9
	goto aY
aZ:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 13) != 0 {
		goto c0
	}
	bU = bc
c1:
	hd = m.G1
	if hd == 0 {
		dK = az
		aB = bb
		J = bU
		goto a3
	}
	be = bU
	goto a0
c0:
	dG = 0
	m.StepsLeft = c - 1
	hb = Fn2497(m, b, 33, e, dG, dG)
	a = m.M
	c = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		i = d
		j = f
		k = az
		l = b
		n = bb
		o = U
		p = g
		q = bc
		r = bd
		s = y
		t = D
		u = e
		v = C
		w = 13
		goto a
	}
	bU = hb
	goto c1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = dH + be*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aA))) = 33
	dI = dH
	dJ = aA
	goto a2
a4:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	bf = base.B2i32(hg == 0)
	goto a5
a6:
	if bf != 0 {
		eb = bf
		ec = aB
		ed = U
		ee = bd
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aC = base.B2i32(dL < hi)
	bg = dL
	goto a7
a8:
	dM = hj
	goto a9
ba:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(h == 14) != 0 {
		goto c2
	}
	bV = bg
c3:
	hn = m.G1
	if hn == 0 {
		dS = aC
		dT = aB
		R = bV
		goto be
	}
	bh = bV
	goto bb
c2:
	dN = 0
	dO = 1
	m.StepsLeft = c - 1
	hl = Fn2497(m, b, 9, dN, dO, dN)
	a = m.M
	c = m.StepsLeft
	hm = m.G1
	if hm == dO {
		i = d
		j = f
		k = aC
		l = b
		n = aB
		o = U
		p = g
		q = J
		r = bg
		s = y
		t = D
		u = e
		v = C
		w = 14
		goto a
	}
	bV = hl
	goto c3
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bi = dP + bh*20
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(bi))) = 9
	dQ = dP
	dR = bi
	goto bd
bf:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = dU
	aD = base.B2i32(dU < hr)
	aj = hq
	goto bg
bh:
	dV = hs
	goto bi
bj:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(h == 15) != 0 {
		goto c4
	}
	b1 = aD
c5:
	ib = m.G1
	if ib == 0 {
		b2 = b1
		goto bn
	}
	d4 = b1
	goto bk
c4:
	bW = 0
	hu = m.G1
	if hu == 2 {
		goto c6
	}
	O = b
	bj = 133
	bk = e
	bl = R
	bm = g
	bX = aj
	dW = bW
c7:
	hG = m.G1
	if hG == 2 {
		goto c8
	}
	dX = bW
c9:
	hN = m.G1
	hO = m.G1
	if hO != 0 {
		goto da
	}
	dY = *(*int32)(unsafe.Add(a, uint32(O)+108))
	hP = *(*int32)(unsafe.Add(a, uint32(O)+112))
	bn = dY
	dZ = base.B2i32(dY < hP)
db:
	if dZ != 0 {
		goto dc
	}
	d0 = 1
dd:
	if d0 != 0 {
		goto de
	}
	bo = bn
df:
	hU = m.G1
	if hU == 0 {
		goto dg
	}
dh:
	b0 = bo
di:
	hW = m.G1
	if hW == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ia = m.G1
	if ia == 1 {
		i = d
		j = f
		k = V
		l = b
		n = aD
		o = aj
		p = g
		q = J
		r = R
		s = y
		t = D
		u = e
		v = C
		w = 15
		goto a
	}
	b1 = d3
	goto c5
c6:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 28
	hy = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(W)))
	hA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+16))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(W)+24))
	O = hz
	bj = hA
	bk = hB
	bl = hC
	bm = hD
	bX = hE
	dW = hF
	goto c7
dk:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = 0
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = O
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bX
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = bn
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 28
	d3 = 0
	goto h
c8:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 4
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	dX = hM
	goto c9
da:
	bn = dW
	dZ = bW
	goto db
dc:
	d0 = hN
	goto dd
de:
	hQ = m.G1
	d1 = 0
	if base.B2i32(hQ == d1)|base.B2i32(dX == d1) != 0 {
		goto dl
	}
	bY = bn
dm:
	hT = m.G1
	if hT == 0 {
		b0 = bY
		goto di
	}
	bo = bY
	goto df
dl:
	m.StepsLeft = c - 1
	hR = Fn2497(m, O, bj, bk, bl, bm)
	a = m.M
	c = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto dk
	}
	bY = hR
	goto dm
dg:
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = bo + 1
	hV = *(*int32)(unsafe.Add(a, uint32(O)+104))
	X = hV + bo*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bk
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(bZ)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(bZ)
	goto dh
dj:
	hX = *(*int32)(unsafe.Add(a, uint32(O)))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+83)))
	if hY == 0 {
		goto dn
	}
do:
	d3 = b0
	goto h
dn:
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+104))
	d2 = hZ + b0*20
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = bX
	h0 = 253
	*(*uint8)(unsafe.Add(a, uint32(d2)+1)) = uint8(h0)
	goto do
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = id + V*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ak))) = 64901
	d5 = ak
	goto bm
bo:
	m.StepsLeft = c - 1
	Fn3355(m, d, 2, f)
	a = m.M
	c = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		i = d
		j = f
		k = V
		l = b
		n = b2
		o = aj
		p = g
		q = J
		r = R
		s = y
		t = D
		u = e
		v = C
		w = 16
		goto a
	}
	goto bp
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d7 = 28481160
	ii = *(*int32)(unsafe.Add(a, uint32(b)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+83)))
	if ij != 0 {
		goto dp
	}
	d8 = R * 20
	ik = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d9 = d8
	ea = d8 + ik
dq:
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = d6
	N = V
	aE = d6
	S = d7
	P = d9
	goto bu
dp:
	d9 = R
	ea = d7
	goto dq
bs:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ef != 0 {
		goto dr
	}
	b3 = d
ds:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+27)))
	in = im | 2
	*(*uint16)(unsafe.Add(a, uint32(b3)+27)) = uint16(in)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = eg
	ei = eg
	goto bt
dr:
	b3 = ef
	goto ds
bv:
	ej = P
	goto bw
bx:
	ek = io
	goto by
bz:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(h == 17) != 0 {
		goto dt
	}
	b4 = aE
du:
	iu = m.G1
	if iu == 0 {
		b5 = b4
		goto bD
	}
	bp = b4
	goto bA
dt:
	m.StepsLeft = c - 1
	is = Fn2497(m, b, 134, e, g, y)
	a = m.M
	c = m.StepsLeft
	it = m.G1
	if it == 1 {
		i = d
		j = f
		k = N
		l = b
		n = aE
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 17
		goto a
	}
	b4 = is
	goto du
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 1
	iw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	al = iw + bp*20
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(al))) = 134
	el = al
	goto bC
bE:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	bq = iy & 2
	goto bF
bG:
	if bq != 0 {
		b7 = bq
		am = b5
		goto g
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	br = em
	aF = base.B2i32(em < iA)
	goto bH
bI:
	en = iB
	goto bJ
bK:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 18) != 0 {
		goto dv
	}
	b6 = br
dw:
	iF = m.G1
	if iF == 0 {
		b7 = b6
		am = aF
		goto g
	}
	bs = b6
	goto bL
dv:
	eo = 0
	m.StepsLeft = c - 1
	iD = Fn2497(m, b, 139, y, eo, eo)
	a = m.M
	c = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		i = d
		j = br
		k = N
		l = b
		n = aF
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 18
		goto a
	}
	b6 = iD
	goto dw
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = ep + bs*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aG))) = 139
	eq = aG
	er = ep
	goto bN
bO:
	bt = b7
	et = am
	goto bP
bQ:
	eu = iH
	goto bR
bS:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(h == 19) != 0 {
		goto dx
	}
	b8 = bt
dy:
	iN = m.G1
	if iN == 0 {
		ex = b8
		goto bW
	}
	bu = b8
	goto bT
dx:
	m.StepsLeft = c - 1
	iL = Fn2497(m, b, 140, y, g, 0)
	a = m.M
	c = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		i = d
		j = bt
		k = N
		l = b
		n = am
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 19
		goto a
	}
	b8 = iL
	goto dy
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu + 1
	iP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = iP + bu*20
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = ev
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(an))) = 140
	ew = an
	goto bV
bX:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bv {
		goto dz
	}
dA:
	if g == 0 {
		bw = bv
		b9 = am
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(aH) {
		bw = bv
		b9 = aH
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aH<<2+d)+132)) = g
	iT = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(iT)
	iU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = iU
	b9 = aH
i:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = base.B2i32(bw < iV)
	Z = bw
	aJ = b9
	goto bY
dz:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iS = 16
	*(*uint16)(unsafe.Add(a, uint32(iR+bv*20-18))) = uint16(iS)
	goto dA
bZ:
	ey = iW
	goto b0
b1:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(h == 20) != 0 {
		goto dB
	}
	ca = aI
dC:
	i0 = m.G1
	if i0 == 0 {
		eE = ca
		eF = g
		goto b5
	}
	ez = ca
	goto b2
dB:
	m.StepsLeft = c - 1
	iY = Fn2497(m, b, 37, e, N, 0)
	a = m.M
	c = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		i = aI
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = g
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 20
		goto a
	}
	ca = iY
	goto dC
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	eA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = eA + Z*20
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = eB
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ao))) = 37
	eC = eA
	eD = ao
	goto b4
b6:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+83)))
	if i4 != 0 {
		goto dD
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = i5 + J*20
dE:
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = cb
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aK = base.B2i32(cb < i6)
	ap = cb
	goto b7
dD:
	eG = 28481160
	goto dE
b8:
	eH = i7
	goto b9
ca:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(h == 21) != 0 {
		goto dF
	}
	cc = aK
dG:
	jb = m.G1
	if jb == 0 {
		eN = cc
		eO = J
		goto ce
	}
	eJ = cc
	goto cb
dF:
	eI = 0
	m.StepsLeft = c - 1
	i9 = Fn2497(m, b, 123, K, eI, eI)
	a = m.M
	c = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		i = aK
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = J
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 21
		goto a
	}
	cc = i9
	goto dG
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aL = eK + ap*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(aL))) = 123
	eL = eK
	eM = aL
	goto cd
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	je = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aM = base.B2i32(eP < je)
	aq = eP
	goto cg
ch:
	eQ = jf
	goto ci
cj:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 22) != 0 {
		goto dH
	}
	cd = aM
dI:
	jj = m.G1
	if jj == 0 {
		ce = cd
		eW = aq
		goto cn
	}
	eS = cd
	goto ck
dH:
	eR = 0
	m.StepsLeft = c - 1
	jh = Fn2497(m, b, 123, y, eR, eR)
	a = m.M
	c = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		i = aM
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = aq
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 22
		goto a
	}
	cd = jh
	goto dI
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	eT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = eT + aq*20
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aN))) = 123
	eU = eT
	eV = aN
	goto cm
co:
	bx = eW
	eY = ce
	goto cp
cq:
	eZ = jl
	goto cr
cs:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(h == 23) != 0 {
		goto dJ
	}
dK:
	jr = m.G1
	if jr == 0 {
		goto b
	}
	goto ct
dJ:
	e0 = 0
	m.StepsLeft = c - 1
	jp = Fn2497(m, b, 123, e, e0, e0)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		i = ce
		j = Z
		k = N
		l = b
		n = aJ
		o = S
		p = ap
		q = bx
		r = P
		s = y
		t = D
		u = e
		v = C
		w = 23
		goto a
	}
	goto dK
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx + 1
	jt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = jt + bx*20
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(by))) = 123
	goto b
cv:
	m.G0 = as + 16
	goto cw
}
func Fn3372(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ix, iy, iz, iA, iB, i, iC, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, aD, e7, e8 int32
	var e9, fa, fb, bh, fc, bi, bj, fd, fe, ff, aE, aF, fg, aG, aH, aI int32
	var aJ, aK, aL, iY, iZ, i0, i1, i2, i3, i4, d7, i5, i6, t, i7, fh int32
	var i8, fi, i9, d8, fj, bB, ja, d9, jb, jc, ea, cZ, jd, fk, fl, fm int32
	var je, jf, jg, jh, ji, bC, jj, aM, aN, C, c0, b9, ca, bk, bD, bl int32
	var aO, jk, jl, fn, jm, jn, fo, jo, fp, jp, fq, eb, bE, fr, fs, ft int32
	var ec, fu, fv, fw, jq, fx, ao, c1, jr, fy, fz, fA, fB, fC, cb, fD int32
	var bF, bG, cc, cd, ce, cf, cg, ch, ci, fE, F, fF, fG, js, fH, ed int32
	var cj, c2, jt, K, fI, ju, jv, fJ, fK, fL, jw, ee, fM, jx, ef, fN int32
	var jy, ck, fO, c3, fP, fQ, eg, jz, I, jA, fR, jB, jC, jD, fS, jE int32
	var eh, ei, jF, fT, jG, jH, cl, ej, ek, jI, fU, jJ, jK, fV, bH, cm int32
	var jL, c4, fW, fX, fY, L, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, jM, jN, jO, fZ, f0, f1, f2, f3, q, f4, el, c, f5 int32
	var d, a2, e, bm, cn, f, o, g, co, A, a3, r, D, u, bI, a4 int32
	var a5, a6, jP, f6, cp, c5, jQ, jR, jS, bJ, cq, jT, jU, f7, jV, c6 int32
	var jW, em, bn, bK, jX, jY, c7, jZ, f8, j0, c8, c9, p, j1, j2, bo int32
	var j3, f9, da, ga, j4, gb, gc, gd, ge, bp, a7, bq, gf, cr, en, gg int32
	var ap, bL, a8, aq, j5, gh, db, dc, j6, N, eo, gi, j7, ep, gj, gk int32
	var eq, er, j8, gl, dd, j9, bM, cs, ka, de, kb, kc, df, dg, es, gm int32
	var kd, gn, et, gp, gq, bN, ke, dh, gr, gs, gt, gu, ct, gv, cu, eu int32
	var gw, gx, br, ev, kf, gy, kg, kh, ew, di, ki, ex, dj, kj, gz, gA int32
	var ey, cv, kk, ez, eA, eB, dk, dl, cw, dm, kl, km, kn, dn, ko, kp int32
	var kq, gB, cx, eC, gC, eD, kr, do, gD, gE, gF, ks, kt, gG, bs, a9 int32
	var ba, bb, ar, bt, bc, ku, eE, dp, gH, gI, gJ, gK, bu, bv, bw, G int32
	var n, h, k, v, w, x, y, kv, gL, gM, eF, cy, B, kw, kx, eG int32
	var eH, ky, kz, kA, gN, gO, eI, kB, kC, eJ, kD, eK, gP, kE, eL, eM int32
	var kF, eN, kG, gQ, gR, dq, dr, ds, kH, kI, eO, kJ, dt, eP, kK, gS int32
	var kL, kM, kN, gT, gU, cz, bx, kO, du, kP, dv, kQ, dw, gV, kR, gW int32
	var dx, gX, cA, dy, cB, kS, kT, kU, cC, kV, bO, gY, gZ, kW, eQ, g0 int32
	var dz, kX, g1, g2, g3, bP, eR, cD, kY, kZ, dA, k0, dB, k1, k2, k3 int32
	var k4, k5, eS, k6, k7, k8, g4, g5, g6, k9, la, lb, lc, ld, le, lf int32
	var g7, lg, lh, g8, g9, ha, hb, s, eT, bQ, li, lj, hc, lk, eU, hd int32
	var ll, he, lm, ln, hf, lo, lp, lq, lr, hg, ls, hh, hi, dC, lt, lu int32
	var lv, lw, lx, ly, lz, eV, lA, lB, lC, hj, lD, bR, lE, lF, hk, hl int32
	var hm, bS, cE, cF, lG, cG, cH, O, lH, as, lI, lJ, lK, lL, lM, hn int32
	var by, ho, lN, lO, hp, hq, lP, lQ, lR, lS, hr, cI, cJ, lT, lU, lV int32
	var hs, dD, dE, dF, lW, lX, dG, eW, lY, lZ, ht, hu, dH, bT, hv, hw int32
	var cK, cL, hx, l2, l3, hy, hz, cM, bU, dI, l4, cN, l5, l6, l7, hA int32
	var l8, eX, hB, hC, hD, l9, hE, eY, hF, ma, hG, hH, hI, dJ, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, mb, mc, hV, bV, hW, hX int32
	var aA, hY, hZ, h0, md, H, aB, h1, me, eZ, h2, mf, bz, bW, bX, h3 int32
	var h4, h5, h6, h7, e0, cO, cP, cQ, cR, cS, cT, mg, mh, mi, mj, h8 int32
	var mk, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ml, mm, bY, bZ, b0 int32
	var b1, b2, b3, b4, mn, mo, mp, dK, mq, aC, at, au, av, aw, ax, ay int32
	var mr, ms, mt, mu, mv, e1, mw, mx, my, dL, bd, dM, dN, dO, bA, dP int32
	var dQ, cU, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, mz, mA, ik int32
	var il, b5, b6, mB, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, mC, mD, mE, mF, mG int32
	var mH, j, mI, mJ, mK int32
	var mL, mM, d2, be, im, e2, in, d3, e3, io, ip, iq, mN, mO, ir, d4 int64
	var mP, mQ, is, e4, cV, bf, z, J, mR, mS, it, cW, mT, iu, E, e5 int64
	var cX, cY, bg, iv, b7, e6, iw, b8, az, d5, d6, am, an int64
	_ = lo
	l = 0
	ix = m.G1
	if ix == 2 {
		goto B
	}
	aD = l0
	d2 = l1
	e7 = l
	e8 = l
	e9 = l
	fa = l
	fb = l
	bh = l
	fc = l
	bi = l
	bj = l
	fd = l
	fe = l
	ff = l
	aE = l
	aF = l
	fg = l
	aG = l
	be = 0
	aH = l
	aI = l
	aJ = l
	aK = l
	aL = l
C:
	iY = m.G1
	if iY == 2 {
		goto D
	}
	d7 = l
E:
	i5 = m.G1
	if i5 == 0 {
		goto F
	}
	aM = e7
	aN = e8
	C = e9
	c0 = fa
	b9 = fb
	ca = fc
	bk = fd
	bD = fe
	bl = ff
	aO = fg
G:
	jk = m.G1
	if jk == 0 {
		goto H
	}
	fB = aM
	fC = aN
	cb = c0
	fD = bh
	bF = bi
	bG = bj
	cc = aE
	cd = aF
	ce = aG
	cf = aI
	cg = aJ
	ch = aK
	ci = aL
I:
	fE = fB
	F = fC
	fF = fD
	iq = be
	fG = aH
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = m.G1
	if js == 0 {
		goto K
	}
	ed = fE
	cj = fF
	d4 = iq
	c2 = fG
L:
	jt = m.G1
	if jt == 0 {
		goto M
	}
	ej = ed
	e4 = d4
	ek = c2
N:
	jI = m.G1
	fU = 0
	if base.B2i32(jI == fU)|base.B2i32(d7 == fU) != 0 {
		goto O
	}
	fV = ej
P:
	bH = fV
	cV = e4
	cm = ek
s:
	jL = m.G1
	if jL == 0 {
		goto Q
	}
	fX = F
	fY = cj
R:
	L = bH
	aP = fX
	aQ = cb
	aR = fY
	aS = bF
	aT = bG
	aU = cc
	aV = cd
	aW = ce
	bf = cV
	aX = cm
	aY = cf
	aZ = cg
	a0 = ch
	a1 = ci
c:
	jM = m.G1
	if jM == 0 {
		goto S
	}
	f0 = L
	f1 = aQ
	f2 = aW
	f3 = aX
T:
	q = aD
	z = d2
	f4 = f0
	el = aP
	c = C
	f5 = f1
	d = b9
	a2 = aR
	e = ca
	bm = aS
	cn = aT
	f = bk
	o = bD
	g = bl
	co = aU
	A = d7
	a3 = aV
	r = aO
	D = f2
	J = bf
	u = f3
	bI = aY
	a4 = aZ
	a5 = a0
	a6 = a1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = m.G1
	if jP == 0 {
		goto V
	}
	cp = f4
	c5 = f5
W:
	jQ = m.G1
	if jQ == 0 {
		goto X
	}
	bJ = el
	cq = c5
Y:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	c6 = cp
aa:
	jW = m.G1
	if jW == 0 {
		goto ab
	}
	em = c6
	bn = bJ
	bK = cq
t:
	jX = m.G1
	if jX == 0 {
		goto ac
	}
	c8 = em
	c9 = cn
	p = co
ad:
	j1 = m.G1
	if j1 == 0 {
		goto ae
	}
	gb = c8
	gc = bm
	gd = c9
	ge = a3
	bp = bI
	a7 = a4
	bq = a6
af:
	gf = gb
	cr = bn
	en = bK
	gg = a2
	ap = gc
	bL = gd
	a8 = ge
	aq = a5
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = m.G1
	if j5 == 0 {
		goto ah
	}
	db = gf
	dc = gg
ai:
	j6 = m.G1
	if j6 == 0 {
		goto aj
	}
	gs = db
	gt = cr
	gu = en
	ct = dc
	gv = ap
	cu = aq
ak:
	eu = gs
	gw = gt
	gx = gu
	br = gv
	ev = bL
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = m.G1
	if kf == 0 {
		goto am
	}
	ew = gw
	di = gx
an:
	ki = m.G1
	if ki == 0 {
		goto ao
	}
	dk = eu
	dl = ew
	cw = di
	dm = ev
ap:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(A == 2) != 0 {
		goto aq
	}
	dn = dk
ar:
	ko = m.G1
	if ko == 0 {
		goto as
	}
	gB = dn
at:
	cx = gB
	eC = dl
	gC = cw
	eD = dm
au:
	kr = m.G1
	if kr == 0 {
		goto av
	}
	gE = gC
	gF = br
aw:
	ks = m.G1
	if ks == 0 {
		goto ax
	}
	gG = gF
ay:
	bs = cx
	a9 = eC
	ba = gE
	bb = ct
	ar = gG
	bt = eD
	bc = cu
e:
	ku = m.G1
	if ku == 0 {
		goto az
	}
	gI = bs
	gJ = bt
	gK = a8
aA:
	bu = gI
	bv = a9
	bw = ba
	G = bb
	n = ar
	h = gJ
	k = gK
	v = bp
	w = a7
	x = bc
	y = bq
f:
	kv = m.G1
	if kv == 0 {
		goto aB
	}
	eF = bu
	cy = bv
	B = bw
aC:
	kw = m.G1
	if kw == 0 {
		goto aD
	}
	eH = eF
aE:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(A == 3) != 0 {
		goto aF
	}
aG:
	kA = m.G1
	if kA == 0 {
		goto aH
	}
	eM = eH
aI:
	kF = m.G1
	if kF != 0 {
		goto aJ
	}
	eN = base.B2i32(eM&32 == 0)
aK:
	kG = m.G1
	if kG == 0 {
		goto aL
	}
	dq = eN
	dr = cy
	ds = G
	cW = J
aM:
	kH = m.G1
	if kH == 0 {
		goto aN
	}
	dt = dq
	eP = ds
aO:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(A == 4) != 0 {
		goto aP
	}
aQ:
	kM = m.G1
	if kM == 0 {
		goto aR
	}
	gU = dt
	iu = cW
aS:
	cz = gU
	bx = eP
	E = iu
u:
	kO = m.G1
	if kO == 0 {
		goto aT
	}
	du = dr
aU:
	kP = m.G1
	if kP == 0 {
		goto aV
	}
	dv = du
aW:
	kQ = m.G1
	if kQ == 0 {
		goto aX
	}
	cA = cz
	dy = dv
	cB = bx
aY:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(A == 5) != 0 {
		goto aZ
	}
	cC = dy
a0:
	kV = m.G1
	if kV == 0 {
		goto a1
	}
	bO = cA
	gY = cC
	gZ = cB
a2:
	kW = m.G1
	if kW == 0 {
		goto a3
	}
	g2 = gY
	g3 = gZ
a4:
	bP = bO
	eR = g2
	cD = g3
v:
	kY = m.G1
	if kY == 0 {
		goto a5
	}
	dA = eR
a6:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(A == 6) != 0 {
		goto a7
	}
	bR = bP
a8:
	lE = m.G1
	if lE == 0 {
		goto a9
	}
	hl = bR
	hm = dA
ba:
	bS = hl
	cE = hm
	cF = cD
	cX = E
k:
	lG = m.G1
	if lG == 0 {
		goto bb
	}
bc:
	cG = bS
	cH = cE
	O = cF
	cY = cX
l:
	lH = m.G1
	if lH == 0 {
		goto bd
	}
	dD = cG
	dE = cH
	dF = O
	b7 = cY
be:
	lW = m.G1
	if lW == 0 {
		goto bf
	}
	dG = dE
	eW = n
bg:
	lY = m.G1
	if lY == 0 {
		goto bh
	}
	ht = dD
	hu = h
	dH = k
bi:
	bT = ht
	hv = dG
	hw = dF
	cK = eW
	cL = hu
	hx = p
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l2 = m.G1
	if l2 == 0 {
		goto bk
	}
	cM = hv
	bU = hw
	dI = hx
bl:
	l4 = m.G1
	if l4 == 0 {
		goto bm
	}
	cN = dI
bn:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(A == 7) != 0 {
		goto bo
	}
	hA = cM
bp:
	l8 = m.G1
	if l8 == 0 {
		goto bq
	}
	hB = hA
br:
	hC = hB
	hD = cN
bs:
	l9 = m.G1
	if l9 == 0 {
		goto bt
	}
	hL = bT
	hM = hC
	hN = cK
	hO = cL
	hP = hD
bu:
	hQ = hL
	hR = hM
	hS = hN
	hT = hO
	hU = hP
bv:
	mb = m.G1
	if mb == 0 {
		goto bw
	}
	hV = hQ
bx:
	bV = hV
	hW = hR
	hX = bU
	aA = hS
	hY = hT
	hZ = hU
	h0 = dH
by:
	md = m.G1
	if md == 0 {
		goto bz
	}
	h3 = bV
	h4 = hW
	h5 = hX
	h6 = aA
	h7 = h0
bA:
	e0 = h3
	cO = h4
	cP = h5
	cQ = h6
	cR = hY
	cS = hZ
	cT = h7
bB:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(A == 8) != 0 {
		goto bC
	}
bD:
	mi = m.G1
	if mi == 0 {
		goto bE
	}
	ib = e0
bF:
	ic = ib
	id = cO
	ie = cP
	ig = cQ
	ih = cR
	ii = cS
	ij = cT
	iw = b7
bG:
	ml = m.G1
	if ml == 0 {
		goto bH
	}
bI:
	bY = ic
	bZ = id
	b0 = ie
	b1 = ig
	b2 = ih
	b3 = ii
	b4 = ij
	b8 = iw
m:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(A == 9) != 0 {
		goto bJ
	}
	dK = bY
bK:
	mq = m.G1
	if mq == 0 {
		goto bL
	}
bM:
	aC = dK
	at = bZ
	au = b0
	av = b1
	aw = b2
	ax = b3
	ay = b4
	az = b8
d:
	mr = m.G1
	if mr == 0 {
		goto bN
	}
bO:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(A == 10) != 0 {
		goto bP
	}
	e1 = aC
bQ:
	mw = m.G1
	if mw == 0 {
		goto bR
	}
bS:
	dL = q
	d5 = z
	bd = e1
	dM = at
	dN = c
	dO = au
	bA = e
	dP = av
	dQ = aw
	cU = f
	dR = o
	dS = g
	dT = ax
	dU = A
	dV = ay
	dW = r
	d6 = az
	dX = u
	dY = v
	dZ = w
	d0 = x
	d1 = y
o:
	mz = m.G1
	if mz == 0 {
		goto bT
	}
bU:
	b5 = bd
	b6 = bA
g:
	mB = m.G1
	if mB == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 104
	iB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(i)))
	iD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	iH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	iI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	iK = *(*int32)(unsafe.Add(a, uint32(i)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(i)+44))
	iM = *(*int32)(unsafe.Add(a, uint32(i)+48))
	iN = *(*int32)(unsafe.Add(a, uint32(i)+52))
	iO = *(*int32)(unsafe.Add(a, uint32(i)+56))
	iP = *(*int32)(unsafe.Add(a, uint32(i)+60))
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+64))
	iR = *(*int32)(unsafe.Add(a, uint32(i)+68))
	iS = *(*int32)(unsafe.Add(a, uint32(i)+72))
	mL = *(*int64)(unsafe.Add(a, uint32(i)+76))
	iT = *(*int32)(unsafe.Add(a, uint32(i)+84))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+88))
	iV = *(*int32)(unsafe.Add(a, uint32(i)+92))
	iW = *(*int32)(unsafe.Add(a, uint32(i)+96))
	iX = *(*int32)(unsafe.Add(a, uint32(i)+100))
	mM = *(*int64)(unsafe.Add(a, uint32(i)+4))
	aD = iC
	d2 = mM
	e7 = iD
	e8 = iE
	e9 = iF
	fa = iG
	fb = iH
	bh = iI
	fc = iJ
	bi = iK
	bj = iL
	fd = iM
	fe = iN
	ff = iO
	aE = iP
	aF = iQ
	fg = iR
	aG = iS
	be = mL
	aH = iT
	aI = iU
	aJ = iV
	aK = iW
	aL = iX
	goto C
a:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = al
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = ak
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 104
	m.StepsLeft = b
	return 0
D:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	d7 = i4
	goto E
F:
	i6 = m.G0
	t = i6 - 128
	m.G0 = t
	i7 = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+10)) = uint16(i7)
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	i8 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+16)))
	d8 = i8 + i9*48
	fj = d8 + 8
	bB = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(d8)+21)))
	if d9&2 != 0 {
		goto bW
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+28)))
	if jc&128 != 0 {
		goto bX
	}
	fl = t + 16
	fm = 0
	base.MemoryFill(m, fl, fm, int32(72))
	je = 3
	*(*uint16)(unsafe.Add(a, uint32(t)+71)) = uint16(je)
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 65539
	jf = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+68)) = uint16(jf)
	jg = 5
	*(*uint8)(unsafe.Add(a, uint32(t)+70)) = uint8(jg)
	*(*uint16)(unsafe.Add(a, uint32(t)+14)) = uint16(fm)
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bB
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+38)))
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(jh)
	ji = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ji
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = t + 12
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 10
	bC = fl
h:
	jj = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aM = 0
	aN = d9
	C = fi
	c0 = jj
	b9 = bC
	ca = t
	bk = fj
	bD = bB
	bl = fh
	aO = ja
	goto G
bW:
	jb = *(*int32)(unsafe.Add(a, uint32(fj)+36))
	bC = jb
	goto h
bX:
	ea = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if d9&1 == 0 {
		bC = ea
		goto h
	}
	if ea == 0 {
		goto bY
	}
	cZ = ea
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(cZ)+55)))
	if jd&3 == 2 {
		bC = cZ
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	if fk != 0 {
		cZ = fk
		goto bZ
	}
	bC = 0
	goto h
bY:
	bC = 0
	goto h
H:
	if c0 != 0 {
		L = aM
		aP = aN
		aQ = c0
		aR = bh
		aS = bi
		aT = bj
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+40)))
	fn = jl & 4128
	if fn != 0 {
		L = aM
		aP = aN
		aQ = fn
		aR = bh
		aS = bi
		aT = bj
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+33)))
	jo = base.B2i32(fo&128 == 0)
	if fo&128 == 0 {
		L = aM
		aP = aN
		aQ = jo
		aR = bh
		aS = bi
		aT = bj
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	fp = aN & 147
	if fp != 0 {
		L = aM
		aP = aN
		aQ = fp
		aR = bh
		aS = bi
		aT = bj
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+12)))
	fq = jp & 16
	if fq != 0 {
		L = aM
		aP = aN
		aQ = fq
		aR = bh
		aS = bi
		aT = bj
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(bD)+38)))
	if 11 <= bE {
		goto b0
	}
	fx = 0
b1:
	ao = base.I32_extend16_s(fx)
	c1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jr = base.B2i32(c1 <= 0)
	if c1 <= 0 {
		L = aM
		aP = eb
		aQ = jr
		aR = bE
		aS = c1
		aT = ao
		aU = aE
		aV = aF
		aW = aG
		bf = be
		aX = aH
		aY = aI
		aZ = aJ
		a0 = aK
		a1 = aL
		goto c
	}
	if ao < -6 {
		goto b2
	}
	fy = 44
b3:
	fz = bE + ao
	fA = 43 - ao
	fB = fA
	fC = eb
	cb = ao + base.B2i32(uint32(ao) < 93)
	fD = bE
	bF = eb + c1*48
	bG = ao
	cc = fz + 28
	cd = fy
	ce = fz - 25
	cf = fA + 27729152
	cg = base.B2i32(ao < 12)
	ch = ao + 27729109
	ci = base.B2i32(74 < uint32(ao))
	goto I
b0:
	im = base.I64_extend_i32_s(bE)
	fr = 40
	if 256 <= uint32(bE) {
		goto b4
	}
	ec = fr
	d3 = im
b5:
	if 16 <= uint64(d3) {
		goto b6
	}
	fw = ec
	ip = d3
b7:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ip)&7<<1)+uint32(_consts[10]))))
	fx = fw + jq - 43
	goto b1
b4:
	fs = fr
	e2 = im
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = int64(uint64(e2) >> 4)
	ft = fs + 40
	if 4095 < uint64(e2) {
		fs = ft
		e2 = in
		goto b8
	}
	ec = ft
	d3 = in
	goto b5
b6:
	fu = ec
	e3 = d3
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int64(uint64(e3) >> 1)
	fv = fu + 10
	if 31 < uint64(e3) {
		fu = fv
		e3 = io
		goto b9
	}
	fw = fv
	ip = io
	goto b7
b2:
	fy = 43
	goto b3
K:
	mN = *(*int64)(unsafe.Add(a, uint32(C)+8))
	fH = F + 32
	mO = *(*int64)(unsafe.Add(a, uint32(fH)))
	ir = mN & mO
	ed = 0
	cj = fH
	d4 = ir
	c2 = base.B2i32(ir != 0)
	goto L
M:
	if c2 != 0 {
		bH = ed
		cV = d4
		cm = c2
		goto s
	}
	K = 0
	fI = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if fI != ju {
		I = K
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if jv&130 == 0 {
		I = K
		goto b
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+12)))
	if fJ&88 == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	if fL&3 == 0 {
		I = K
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(fK)+36))
	if jw != fI {
		I = K
		goto b
	}
	if fJ&24 == 0 {
		goto w
	}
	if fL&2 != 0 {
		I = K
		goto b
	}
w:
	mP = *(*int64)(unsafe.Add(a, uint32(F)+32))
	if mP&0 != 0 {
		I = K
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if ee < 0 {
		I = K
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(jx+ee*12)+5)))
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	jy = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	m.StepsLeft = b - 1
	ck = Fn3194(m, jy)
	a = m.M
	b = m.StepsLeft
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	if fO != 0 {
		goto ca
	}
	if ck == 0 {
		goto i
	}
	eg = ck
cb:
	if eg < 66 {
		goto i
	}
	if eg != 66 {
		goto cc
	}
	if ef != 66 {
		I = K
		goto b
	}
i:
	m.StepsLeft = b - 1
	jz = Fn3445(m, fM, ee)
	a = m.M
	b = m.StepsLeft
	I = jz
b:
	jA = base.B2i32(I == 0)
	if I == 0 {
		bH = K
		cV = d4
		cm = jA
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = 0
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = fR
	*(*uint16)(unsafe.Add(a, uint32(C)+24)) = uint16(fR)
	jB = *(*int32)(unsafe.Add(a, uint32(C)+52))
	*(*int32)(unsafe.Add(a, uint32(jB))) = F
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+43)))
	if jC != 2 {
		goto cd
	}
ce:
	fS = ce
cf:
	jE = 43
	*(*uint16)(unsafe.Add(a, uint32(C)+22)) = uint16(jE)
	eh = base.I32_extend16_s(fS)
	ei = 0
	jF = base.B2i32(ei < eh)
	if ei < eh {
		goto cg
	}
	fT = ei
ch:
	*(*uint16)(unsafe.Add(a, uint32(C)+18)) = uint16(fT)
	if 43 <= bG {
		goto ci
	}
	if cg != 0 {
		cl = cd
		goto p
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cl = jH + 43
p:
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = 16384
	*(*uint16)(unsafe.Add(a, uint32(C)+20)) = uint16(cl)
	mQ = *(*int64)(unsafe.Add(a, uint32(cj)))
	is = mQ | d2
	*(*int64)(unsafe.Add(a, uint32(C))) = is
	ej = cl
	e4 = is
	ek = jF
	goto N
ca:
	m.StepsLeft = b - 1
	c3 = Fn3194(m, fO)
	a = m.M
	b = m.StepsLeft
	if ck < 65 {
		goto x
	}
	if c3 < 65 {
		goto x
	}
	fP = 67
	if base.B2i32(uint32(ck) < uint32(fP))&base.B2i32(uint32(c3) < uint32(fP)) != 0 {
		goto i
	}
	if 66 < ef {
		goto i
	}
	I = K
	goto b
x:
	if c3 < 65 {
		goto cj
	}
	fQ = c3
ck:
	eg = fQ | 64
	goto cb
cj:
	fQ = ck
	goto ck
cc:
	if 66 < ef {
		goto i
	}
	I = K
	goto b
cd:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+29)))
	if jD&64 == 0 {
		fS = cc
		goto cf
	}
	goto ce
cg:
	fT = eh
	goto ch
ci:
	if ci != 0 {
		cl = cb
		goto p
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cl = bG + jG
	goto p
O:
	m.StepsLeft = b - 1
	jJ = Fn3437(m, aD, C)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		P = aD
		am = d2
		Q = ej
		R = F
		S = C
		T = cb
		U = b9
		V = cj
		W = ca
		X = bF
		Y = bG
		Z = bk
		aa = bD
		ab = bl
		ac = cc
		ad = cd
		ae = aO
		af = ce
		an = e4
		ag = ek
		ah = cf
		ai = cg
		aj = ch
		ak = ci
		al = 0
		goto a
	}
	fV = jJ
	goto P
Q:
	if bH != 0 {
		L = bH
		aP = F
		aQ = cb
		aR = cj
		aS = bF
		aT = bG
		aU = cc
		aV = cd
		aW = ce
		bf = cV
		aX = cm
		aY = cf
		aZ = cg
		a0 = ch
		a1 = ci
		goto c
	}
	c4 = F + 48
	fW = base.B2i32(uint32(c4) < uint32(bF))
	if uint32(c4) < uint32(bF) {
		fE = bH
		F = c4
		fF = fW
		iq = cV
		fG = cm
		goto J
	}
	fX = c4
	fY = fW
	goto R
S:
	if L != 0 {
		b5 = L
		b6 = ca
		goto g
	}
	jN = base.B2i32(b9 == 0)
	if b9 == 0 {
		b5 = L
		b6 = ca
		goto g
	}
	jO = base.B2i32(aO == bl+80)
	if aO == bl+80 {
		goto cl
	}
	fZ = 0
cm:
	f0 = jO
	f1 = jN
	f2 = 1
	f3 = fZ
	goto T
cl:
	fZ = aO
	goto cm
V:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = f6
	c5 = base.B2i32(f6 == 0)
	goto W
X:
	if c5 != 0 {
		em = cp
		bn = el
		bK = c5
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bJ = jS
	cq = jR
	goto Y
Z:
	m.StepsLeft = b - 1
	jU = Fn3438(m, cq, bJ, r, cp)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	jV = m.G1
	if jV == f7 {
		P = q
		am = z
		Q = cp
		R = bJ
		S = c
		T = cq
		U = d
		V = a2
		W = e
		X = bm
		Y = cn
		Z = f
		aa = o
		ab = g
		ac = co
		ad = a3
		ae = r
		af = D
		an = J
		ag = u
		ah = bI
		ai = a4
		aj = a5
		ak = a6
		al = f7
		goto a
	}
	c6 = jU
	goto aa
ab:
	if c6 != 0 {
		em = c6
		bn = bJ
		bK = cq
		goto t
	}
	dL = q
	d5 = z
	bd = 0
	dM = bJ
	dN = c
	dO = a2
	bA = e
	dP = bm
	dQ = cn
	cU = f
	dR = o
	dS = g
	dT = co
	dU = A
	dV = a3
	dW = r
	d6 = J
	dX = u
	dY = bI
	dZ = a4
	d0 = a5
	d1 = a6
	goto o
ac:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if jY&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = z
		c7 = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(c7)
		jZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
		f8 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ))))
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = c7
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
		*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(f8)
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = c7
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(c7)
		j0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
		c8 = j0 & 4
		c9 = 1
		p = f8
		goto ad
	}
	dL = q
	d5 = z
	bd = 0
	dM = bn
	dN = c
	dO = a2
	bA = e
	dP = bm
	dQ = cn
	cU = f
	dR = o
	dS = g
	dT = co
	dU = A
	dV = a3
	dW = r
	d6 = J
	dX = u
	dY = bI
	dZ = a4
	d0 = a5
	d1 = a6
	goto o
ae:
	if c8 != 0 {
		bu = c8
		bv = bn
		bw = bK
		G = a2
		n = bm
		h = c9
		k = a3
		v = bI
		w = a4
		x = a5
		y = a6
		goto f
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = *(*int32)(unsafe.Add(a, uint32(j2)+8))
	j3 = base.B2i32(bo == 0)
	if bo == 0 {
		bu = j3
		bv = bn
		bw = bK
		G = a2
		n = bm
		h = c9
		k = a3
		v = bo
		w = a4
		x = a5
		y = a6
		goto f
	}
	f9 = 1
	da = *(*int32)(unsafe.Add(a, uint32(bo)))
	ga = base.B2i32(da <= 0)
	if da <= 0 {
		bu = ga
		bv = bn
		bw = bK
		G = a2
		n = da
		h = f9
		k = a3
		v = bo
		w = a4
		x = a5
		y = a6
		goto f
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gb = ga
	gc = da
	gd = f9
	ge = 0
	bp = bo
	a7 = j4
	bq = bo + 8
	goto af
ah:
	gh = *(*int32)(unsafe.Add(a, uint32(bq+a8<<4)))
	db = base.B2i32(gh == 0)
	dc = gh
	goto ai
aj:
	if db != 0 {
		bs = db
		a9 = cr
		ba = en
		bb = dc
		ar = ap
		bt = bL
		bc = aq
		goto e
	}
	N = dc
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gi = base.B2i32(eo&532480 == 0)
	if eo&532480 == 0 {
		goto co
	}
	if eo&524288 != 0 {
		goto cp
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	gj = base.B2i32(ep != 114)
	if ep != 114 {
		gl = ep
		dd = gj
		goto y
	}
	gk = gj
	eq = N + 12
cq:
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er != 0 {
		N = er
		goto cn
	}
	bs = eq
	a9 = cr
	ba = gk
	bb = er
	ar = ap
	bt = bL
	bc = aq
	goto e
y:
	switch gl&255 - 168 {
	case 0, 2:
		goto cr
	default:
	}
cs:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ke = base.B2i32(bN == 0)
	if bN == 0 {
		bs = ke
		a9 = bN
		ba = dd
		bb = N
		ar = ap
		bt = bL
		bc = aq
		goto e
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	gr = base.B2i32(dh == 0)
	if dh == 0 {
		bs = dh
		a9 = bN
		ba = gr
		bb = N
		ar = ap
		bt = bL
		bc = aq
		goto e
	}
	gs = dh
	gt = bN
	gu = gr
	ct = N
	gv = 0
	cu = bN + 8
	goto ak
co:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	gl = j8
	dd = gi
	goto y
cp:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gk = gi
	eq = j7 + 8
	goto cq
cr:
	j9 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if a7 != j9 {
		goto cs
	}
	bM = 0
	cs = int32(*(*int16)(unsafe.Add(a, uint32(N)+32)))
	ka = base.B2i32(cs < bM)
	if cs < bM {
		bu = ka
		bv = cr
		bw = dd
		G = cs
		n = ap
		h = bM
		k = a8
		v = bp
		w = a7
		x = aq
		y = bq
		goto f
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	kb = base.B2i32(de == 0)
	if de == 0 {
		bs = kb
		a9 = de
		ba = dd
		bb = cs
		ar = ap
		bt = bM
		bc = aq
		goto e
	}
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = cs & 65535
	dg = kc
	es = de
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	kd = base.B2i32(df == gm)
	if df == gm {
		bu = dg
		bv = es
		bw = kd
		G = df
		n = ap
		h = bM
		k = a8
		v = bp
		w = a7
		x = aq
		y = bq
		goto f
	}
	gn = dg + 2
	et = es - 1
	gp = 0
	gq = base.B2i32(et == gp)
	if gq == gp {
		dg = gn
		es = et
		goto ct
	}
	bs = gn
	a9 = et
	ba = gq
	bb = df
	ar = ap
	bt = bM
	bc = aq
	goto e
am:
	gy = br << 1
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(gy+kg))))
	ew = gy
	di = base.B2i32(kh != 65534)
	goto an
ao:
	if di != 0 {
		cx = eu
		eC = ew
		gC = di
		eD = ev
		goto au
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cu+br<<4)))
	dj = ct
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+5)))
	if kj&32 == 0 {
		gA = dj
		goto cv
	}
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if gz != 0 {
		dj = gz
		goto cu
	}
	gA = 0
cv:
	ey = 0
	if ex == ey {
		eA = ex
		eB = ey
		goto z
	}
	cv = ex
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+5)))
	if kk&32 == 0 {
		eA = cv
		eB = cv
		goto z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ez != 0 {
		cv = ez
		goto cw
	}
	eA = ez
	eB = 0
z:
	dk = gA
	dl = eA
	cw = eB
	dm = ey
	goto ap
aq:
	m.StepsLeft = b - 1
	km = Fn3298(m, 0, dk, cw, a7)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		P = q
		am = z
		Q = dk
		R = dl
		S = c
		T = cw
		U = d
		V = ct
		W = e
		X = br
		Y = dm
		Z = f
		aa = o
		ab = g
		ac = p
		ad = a8
		ae = r
		af = D
		an = J
		ag = u
		ah = bp
		ai = a7
		aj = cu
		ak = bq
		al = 2
		goto a
	}
	dn = km
	goto ar
as:
	kp = base.B2i32(dn == 0)
	if dn == 0 {
		bu = kp
		bv = dl
		bw = cw
		G = ct
		n = br
		h = dm
		k = a8
		v = bp
		w = a7
		x = cu
		y = bq
		goto f
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	gB = kq
	goto at
av:
	do = br + 1
	gD = base.B2i32(uint32(do) < uint32(cx&65535))
	if uint32(do) < uint32(cx&65535) {
		eu = cx
		gw = eC
		gx = gD
		br = do
		ev = eD
		goto al
	}
	gE = gD
	gF = do
	goto aw
ax:
	kt = *(*int32)(unsafe.Add(a, uint32(bp)))
	gG = kt
	goto ay
az:
	eE = 1
	dp = a8 + eE
	gH = base.B2i32(dp < ar)
	if dp < ar {
		gf = gH
		cr = a9
		en = ba
		gg = bb
		ap = ar
		bL = eE
		a8 = dp
		aq = bc
		goto ag
	}
	gI = gH
	gJ = eE
	gK = dp
	goto aA
aB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	gM = 3
	eF = gL
	cy = base.B2i32(gL&gM != gM)
	B = base.I32_extend16_s(p)
	goto aC
aD:
	if cy != 0 {
		eM = eF
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 256
	kx = B + 16
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(kx)
	if h != 0 {
		goto cx
	}
	eG = D
cy:
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(eG)
	eH = eG
	goto aE
cx:
	eG = 0
	goto cy
aF:
	m.StepsLeft = b - 1
	Fn3439(m, r, c, B)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		P = q
		am = z
		Q = eH
		R = cy
		S = c
		T = B
		U = d
		V = G
		W = e
		X = n
		Y = h
		Z = f
		aa = o
		ab = g
		ac = p
		ad = k
		ae = r
		af = D
		an = J
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 3
		goto a
	}
	goto aG
aH:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+13)))
	gO = 0
	eI = base.B2i32(gN&4 == gO)
	if eI == gO {
		goto cz
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	eL = kE & 4
	if eL != 0 {
		ic = eL
		id = eI
		ie = G
		ig = n
		ih = h
		ii = p
		ij = k
		iw = J
		goto bG
	}
	bY = eL
	bZ = eI
	b0 = G
	b1 = n
	b2 = h
	b3 = p
	b4 = k
	b8 = J
	goto m
cz:
	if gN&64 != 0 {
		goto cA
	}
cB:
	kC = *(*int32)(unsafe.Add(a, uint32(f)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+5)))
	eK = kD & 32
	if eK != 0 {
		bY = eJ
		bZ = eK
		b0 = G
		b1 = n
		b2 = h
		b3 = p
		b4 = k
		b8 = J
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(eJ)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gP
	bY = gP
	bZ = eK
	b0 = G
	b1 = n
	b2 = h
	b3 = p
	b4 = k
	b8 = J
	goto m
cA:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kB | 33554432
	goto cB
aJ:
	eN = eM
	goto aK
aL:
	if eN != 0 {
		mR = *(*int64)(unsafe.Add(a, uint32(d)+64))
		mS = *(*int64)(unsafe.Add(a, uint32(f)+24))
		it = mR & mS
		*(*int64)(unsafe.Add(a, uint32(e))) = it
		gQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
		gR = 0
		dq = gR
		dr = gQ
		ds = base.B2i32(gQ == gR)
		cW = it
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	bS = 576
	cE = cy
	cF = G
	cX = J
	goto k
aN:
	if ds != 0 {
		cz = dq
		bx = ds
		E = cW
		goto u
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	eO = kI & 32
	if eO != 0 {
		cz = dq
		bx = eO
		E = cW
		goto u
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(g)))
	dt = kJ
	eP = eO
	goto aO
aP:
	gS = 0
	m.StepsLeft = b - 1
	Fn3381(m, dt, d, dr, e, gS, gS)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		P = q
		am = z
		Q = dt
		R = dr
		S = c
		T = B
		U = d
		V = eP
		W = e
		X = n
		Y = h
		Z = f
		aa = o
		ab = g
		ac = p
		ad = k
		ae = r
		af = D
		an = cW
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 4
		goto a
	}
	goto aQ
aR:
	mT = *(*int64)(unsafe.Add(a, uint32(e)))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if kN&88 != 0 {
		goto cC
	}
	gT = u
cD:
	gU = gT
	iu = mT
	goto aS
cC:
	gT = 0
	goto cD
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 512
	du = base.B2i32(E == int64(-9223372036854775807-1))
	goto aU
aV:
	if du != 0 {
		bP = cz
		eR = du
		cD = bx
		goto v
	}
	dv = base.B2i32(E != 0)
	goto aW
aX:
	if dv != 0 {
		bO = cz
		gY = dv
		gZ = bx
		goto a2
	}
	dw = 576
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	kR = base.B2i32(gV&128 == 0)
	if gV&128 == 0 {
		bS = dw
		cE = kR
		cF = bx
		cX = E
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if gW != 0 {
		bS = dw
		cE = gW
		cF = bx
		cX = E
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, _consts[11]))
	gX = base.B2i32(dx == 0)
	if dx == 0 {
		cG = dw
		cH = dx
		O = gX
		cY = E
		goto l
	}
	cA = dw
	dy = dx
	cB = gX
	goto aY
aZ:
	m.StepsLeft = b - 1
	kT = m.T0[dy].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		P = q
		am = z
		Q = cA
		R = dy
		S = c
		T = B
		U = d
		V = cB
		W = e
		X = n
		Y = h
		Z = f
		aa = o
		ab = g
		ac = p
		ad = k
		ae = r
		af = D
		an = E
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 5
		goto a
	}
	cC = kT
	goto a0
a1:
	if cC != 0 {
		bS = cA
		cE = cC
		cF = cB
		cX = E
		goto k
	}
	cG = cA
	cH = cC
	O = cB
	cY = E
	goto l
a3:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	g0 = 0
	dz = base.B2i32(eQ&2048 == g0)
	if dz == g0 {
		goto cE
	}
cF:
	g1 = base.B2i32(bO == 0)
	if bO == 0 {
		cG = bO
		cH = g1
		O = dz
		cY = E
		goto l
	}
	g2 = g1
	g3 = dz
	goto a4
cE:
	kX = base.B2i32(eQ&1024 == 0)
	if eQ&1024 == 0 {
		bP = bO
		eR = kX
		cD = dz
		goto v
	}
	goto cF
a5:
	kZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dA = kZ
	goto a6
a7:
	dB = 0
	k1 = m.G1
	if k1 == 2 {
		goto cG
	}
	g4 = dB
	g5 = dB
	g6 = dB
cH:
	k9 = m.G1
	if k9 == 2 {
		goto cI
	}
	g7 = dB
cJ:
	lg = m.G1
	if lg == 0 {
		goto cK
	}
	hb = g
	s = g4
	eT = g5
	bQ = g6
cL:
	li = m.G1
	if li == 0 {
		goto cM
	}
cN:
	ln = m.G1
	hf = 0
	if base.B2i32(ln == hf)|base.B2i32(g7 == hf) != 0 {
		goto cO
	}
cP:
	lq = m.G1
	if lq == 0 {
		goto cQ
	}
	hi = bQ
cR:
	dC = hi
q:
	lt = m.G1
	if lt == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lD = m.G1
	if lD == 1 {
		P = q
		am = z
		Q = bP
		R = dA
		S = c
		T = B
		U = d
		V = cD
		W = e
		X = n
		Y = h
		Z = f
		aa = o
		ab = g
		ac = p
		ad = k
		ae = r
		af = D
		an = E
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 6
		goto a
	}
	bR = hj
	goto a8
cG:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 12
	k5 = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	k7 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	g4 = k6
	g5 = k8
	g6 = k7
	goto cH
cT:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = 0
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = s
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(eV)+8)) = eT
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 12
	hj = 0
	goto A
cI:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	g7 = lf
	goto cJ
cK:
	lh = m.G0
	g8 = lh - 48
	m.G0 = g8
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hb = base.B2i32(ha == g9)
	s = g8
	eT = ha
	bQ = g9
	goto cL
cM:
	if hb != 0 {
		dC = bQ
		goto q
	}
	if bP != 0 {
		goto r
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	if lj&2048 != 0 {
		goto r
	}
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(d)+52)))
	if hc == 0 {
		dC = bQ
		goto q
	}
	lk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eU = lk
	hd = hc
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = int32(*(*int16)(unsafe.Add(a, uint32(eU))))
	if 63 <= ll {
		goto r
	}
	he = hd - 1
	if he != 0 {
		eU = eU + 2
		hd = he
		goto cU
	}
	dC = bQ
	goto q
r:
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = e5
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bP
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = dA
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = e5
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1526
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1477
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = s + 32
	lm = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+44)) = uint16(lm)
	goto cN
cO:
	m.StepsLeft = b - 1
	lo = Fn2892(m, s, eT)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		goto cT
	}
	goto cP
cQ:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+44)))
	if lr != 0 {
		goto cV
	}
	hg = 64
cW:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(s)+45)))
	if ls != 0 {
		goto cX
	}
	hh = hg
cY:
	hi = hh
	goto cR
cV:
	hg = 67108864
	goto cW
cX:
	hh = 0
	goto cY
cS:
	m.G0 = s + 48
	hj = dC
	goto A
a9:
	lF = base.B2i32(bR == 0)
	if bR == 0 {
		cG = bR
		cH = lF
		O = cD
		cY = E
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hl = hk | bR
	hm = hk
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bS
	goto bc
bd:
	if h == 0 {
		cI = D
		cJ = O
		goto n
	}
	as = 0
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if lI&128 != 0 {
		cI = as
		cJ = O
		goto n
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if lJ != 0 {
		cI = as
		cJ = O
		goto n
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if lK&2 != 0 {
		cI = as
		cJ = O
		goto n
	}
	bg = *(*int64)(unsafe.Add(a, uint32(e)))
	lL = base.B2i32(bg != 0)
	if bg != 0 {
		aC = as
		at = lL
		au = O
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+55)))
	hn = lM & 4
	if hn != 0 {
		aC = as
		at = hn
		au = O
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	by = int32(*(*int16)(unsafe.Add(a, uint32(o)+40)))
	ho = int32(*(*int16)(unsafe.Add(a, uint32(d)+48)))
	lN = base.B2i32(by <= ho)
	if by <= ho {
		aC = as
		at = lN
		au = by
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	hp = lO & 4
	if hp != 0 {
		aC = as
		at = hp
		au = by
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	lP = base.B2i32(hq == 0)
	if hq == 0 {
		aC = as
		at = lP
		au = by
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+120)))
	hr = lS & 32
	if hr != 0 {
		aC = as
		at = hr
		au = by
		av = n
		aw = h
		ax = p
		ay = k
		az = bg
		goto d
	}
	cI = as
	cJ = by
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cI)
	lT = int32(*(*int16)(unsafe.Add(a, uint32(d)+48)))
	lU = int32(*(*int16)(unsafe.Add(a, uint32(o)+40)))
	lV = base.I32_div_s(lT*15, lU)
	hs = p + lV + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(hs)
	iv = *(*int64)(unsafe.Add(a, uint32(e)))
	dD = hs
	dE = base.B2i32(iv == 0)
	dF = cJ
	b7 = iv
	goto be
bf:
	if dE != 0 {
		e0 = dD
		cO = dE
		cP = dF
		cQ = n
		cR = h
		cS = p
		cT = k
		goto bB
	}
	lX = *(*int32)(unsafe.Add(a, uint32(g)+92))
	dG = base.B2i32(lX <= 0)
	eW = B + 16
	goto bg
bh:
	if dG != 0 {
		bV = dD
		hW = dG
		hX = dF
		aA = eW
		hY = h
		hZ = p
		h0 = k
		goto by
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ht = 12
	hu = 0
	dH = lZ
	goto bi
bk:
	l3 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	hy = l3 + bT
	hz = *(*int32)(unsafe.Add(a, uint32(hy-12)))
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = e6
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = e6
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = e6
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = 1523
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = dH
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = e + 88
	cM = hz
	bU = hy
	dI = base.B2i32(hz == 0)
	goto bl
bm:
	if dI != 0 {
		hC = cM
		hD = dI
		goto bs
	}
	cN = e + 96
	goto bn
bo:
	m.StepsLeft = b - 1
	l6 = Fn2481(m, cN, cM)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		P = q
		am = z
		Q = bT
		R = cM
		S = c
		T = B
		U = d
		V = bU
		W = e
		X = cK
		Y = cL
		Z = f
		aa = o
		ab = g
		ac = cN
		ad = dH
		ae = r
		af = D
		an = b7
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 7
		goto a
	}
	hA = l6
	goto bp
bq:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+116)))
	if eX != 0 {
		hQ = bT
		hR = eX
		hS = cK
		hT = cL
		hU = cN
		goto bv
	}
	hB = eX
	goto br
bt:
	hE = bT + 48
	eY = int32(*(*int16)(unsafe.Add(a, uint32(bU-4))))
	hF = base.B2i32(eY <= 0)
	if eY <= 0 {
		goto cZ
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ma&130 != 0 {
		goto c0
	}
	hG = -1
c1:
	hH = hG
c2:
	hI = hH + cK
	dJ = cL + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(g)+92))
	hK = base.B2i32(dJ < hJ)
	if dJ < hJ {
		bT = hE
		hv = hK
		hw = bU
		cK = hI
		cL = dJ
		hx = hF
		goto bj
	}
	hL = hE
	hM = hK
	hN = hI
	hO = dJ
	hP = hF
	goto bu
cZ:
	hH = eY
	goto c2
c0:
	hG = -20
	goto c1
bw:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	hV = mc
	goto bx
bz:
	H = base.I32_extend16_s(bV)
	aB = base.I32_extend16_s(aA)
	h1 = base.B2i32(H < aB)
	if h1 == 0 {
		goto c3
	}
	if H+49 < aB {
		goto c4
	}
	if H+31 < aB {
		goto c5
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(aB-H)+uint32(_consts[13]))))
	bz = aA + mf
	bW = H
	bX = aA
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bz)
	h3 = bz
	h4 = bW
	h5 = aB
	h6 = bX
	h7 = h1
	goto bA
c3:
	me = base.B2i32(aB+49 < H)
	if aB+49 < H {
		bz = bV
		bW = H
		bX = me
		goto j
	}
	eZ = base.B2i32(H <= aB+31)
	if eZ != 0 {
		h2 = int32(*(*uint8)(unsafe.Add(a, uint32(H-aB)+uint32(_consts[13]))))
		bz = h2 + bV
		bW = h2
		bX = eZ
		goto j
	}
	bz = bV + 1
	bW = H
	bX = eZ
	goto j
c4:
	bz = aA
	bW = H
	bX = aA
	goto j
c5:
	bz = aA + 1
	bW = H
	bX = aA
	goto j
bC:
	m.StepsLeft = b - 1
	Fn3439(m, r, c, B)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		P = q
		am = z
		Q = e0
		R = cO
		S = c
		T = B
		U = d
		V = cP
		W = e
		X = cQ
		Y = cR
		Z = f
		aa = o
		ab = g
		ac = cS
		ad = cT
		ae = r
		af = D
		an = b7
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 8
		goto a
	}
	goto bD
bE:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if mj&16 == 0 {
		goto c6
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	mk = base.B2i32(h8 == 0)
	if h8 != 0 {
		*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(B)
		aC = mk
		at = cO
		au = cP
		av = cQ
		aw = cR
		ax = cS
		ay = cT
		az = b7
		goto d
	}
c6:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	ia = base.B2i32(h9&4 == 0)
	if h9&4 == 0 {
		bY = ia
		bZ = cO
		b0 = cP
		b1 = cQ
		b2 = cR
		b3 = cS
		b4 = cT
		b8 = b7
		goto m
	}
	ib = ia
	goto bF
bH:
	mm = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(mm)
	goto bI
bJ:
	m.StepsLeft = b - 1
	mo = Fn3437(m, q, c)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		P = q
		am = z
		Q = bY
		R = bZ
		S = c
		T = B
		U = d
		V = b0
		W = e
		X = b1
		Y = b2
		Z = f
		aa = o
		ab = g
		ac = b3
		ad = b4
		ae = r
		af = D
		an = b8
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 9
		goto a
	}
	dK = mo
	goto bK
bL:
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(B)
	if dK != 0 {
		b5 = dK
		b6 = e
		goto g
	}
	goto bM
bN:
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ms)
	goto bO
bP:
	m.StepsLeft = b - 1
	mu = Fn3441(m, q, f, d, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		P = q
		am = z
		Q = aC
		R = at
		S = c
		T = B
		U = d
		V = au
		W = e
		X = av
		Y = aw
		Z = f
		aa = o
		ab = g
		ac = ax
		ad = ay
		ae = r
		af = D
		an = az
		ag = u
		ah = v
		ai = w
		aj = x
		ak = y
		al = 10
		goto a
	}
	e1 = mu
	goto bQ
bR:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if mx != 1 {
		dL = q
		d5 = z
		bd = e1
		dM = at
		dN = c
		dO = au
		bA = e
		dP = av
		dQ = aw
		cU = f
		dR = o
		dS = g
		dT = ax
		dU = A
		dV = ay
		dW = r
		d6 = az
		dX = u
		dY = v
		dZ = w
		d0 = x
		d1 = y
		goto o
	}
	my = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = my | 256
	goto bS
bT:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+13)))
	ik = mA & 3
	if ik != 0 {
		b5 = bd
		b6 = bA
		goto g
	}
	if bd != 0 {
		b5 = bd
		b6 = bA
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if il != 0 {
		q = dL
		z = d5
		f4 = bd
		el = dM
		c = dN
		f5 = ik
		d = il
		a2 = dO
		e = bA
		bm = dP
		cn = dQ
		f = cU
		o = dR
		g = dS
		co = dT
		A = dU
		a3 = dV
		r = dW
		D = D + 1
		J = d6
		u = dX
		bI = dY
		a4 = dZ
		a5 = d0
		a6 = d1
		goto U
	}
	goto bU
bV:
	m.G0 = b6 + 128
	m.StepsLeft = b
	return b5
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, im, in, io, ip, iq, K, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF, bR, aY, bs, cA, e5, cB, e6, cC, cD, e7 int32
	var dF, cE, cF, cG, cH, iG, iH, iI, iJ, iK, iL, iM, i, iN, iO, e8 int32
	var iP, bS, c, cI, iQ, e9, iR, iS, d, iT, dG, iU, cJ, iV, fa, fb int32
	var fc, fd, f, g, L, C, D, fe, ff, aZ, X, e, fg, N, iW, fh int32
	var fi, aH, cK, a0, iX, fj, dH, iY, fk, iZ, i0, dI, dJ, i1, dK, i2 int32
	var i3, fl, dL, cL, i4, fm, cM, cN, i5, fn, i6, i7, i8, i9, ja, fo int32
	var jb, jc, bt, dM, jd, je, jf, jg, jh, ji, jj, dN, jk, jl, fp, jm int32
	var bT, fq, fr, jn, fs, jo, jp, jq, jr, js, dO, jt, ft, ju, ap, dP int32
	var jv, jw, jx, jy, fu, jz, fv, dQ, jA, fw, jB, jC, fx, fy, bU, jD int32
	var fz, fA, fB, fC, jE, jF, jG, jH, jI, jJ, fD, jK, jL, jM, jN, jO int32
	var dR, h, jP, jQ, fE, fF, jR, jS, jT, aK, aq, az, jU, jV, jW, jX int32
	var a1, jY, jZ, cO, j0, fG, j1, j2, cP, j3, j4, j5, am, F, j6, fH int32
	var fI, dS, bu, j7, fJ, j8, j9, fK, dT, dU, dV, ka, fL, kb, kc, fM int32
	var kd, ke, fN, dW, bv, E, kf, dX, kg, fO, kh, ki, a2, fP, kj, fQ int32
	var fR, dY, dZ, d0, d1, kk, kl, km, kn, ko, kp, fS, kq, kr, cQ, cR int32
	var ks, kt, ku, kv, kw, kx, ky, kz, fT, kA, kB, fU, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, fV, kK, kL, kM, d2, kN, fW, bV, S, G, kO, kP int32
	var kQ, ab, kR, fX, fY, d3, kS, kT, kU, cS, kV, fZ, kW, cT, aL, kX int32
	var f0, kY, kZ, f1, k0, f2, cU, O, k1, f3, cV, P, k2, k3, k4, f4 int32
	var k5, f5, f6, f7, cW, k6, k7, k8, d4, k9, la, cX, lb, lc, cY, ld int32
	var le, lf, d5, lg, lh, li, lj, lk, f8, f9, ga, d6, ll, lm, cZ, ln int32
	var lo, a3, a4, lp, lq, lr, ls, bW, bX, bY, bZ, lt, lu, gb, lv, lw int32
	var lx, ly, lz, b0, lA, lB, lC, lD, aA, a5, b1, d7, lE, lF, lG, lH int32
	var lI, lJ, lK, gc, lL, lM, gd, d8, ge, gf, lN, gg, lO, lP, lQ, lR int32
	var ar, lS, lT, lU, lV, c0, lW, d9, ea, lX, lY, lZ, l4, l5, l6, l7 int32
	var b2, l8, l9, ma, mb, mc, H, I, J, an, gh, gi, bw, a6, md, gj int32
	var c1, aI, me, gk, gl, eb, mf, mg, gm, mh, ec, mi, gn, gp, ed, aM int32
	var mj, mk, gq, gr, ml, gs, b3, mm, gt, b4, b5, mn, gu, mo, gv, mp int32
	var mq, mr, gw, ms, mt, gx, as, ee, aJ, mu, a7, gy, mv, gz, gA, ef int32
	var eg, eh, ei, mw, mx, my, mz, mA, mB, gB, mC, mD, c2, c3, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, gC, mM, mN, gD, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, gE, mW, mX, mY, ej, mZ, gF, m0, m1, gG, aB, b6, aC, Q int32
	var Z, gH, m2, ek, m3, gI, m4, m5, el, em, m6, gJ, m7, m8, gK, gL int32
	var aN, m9, na, gM, c4, ao, nb, nc, gN, b7, b8, nd, gO, ne, nf, ng int32
	var nh, ni, nj, gP, nk, gQ, gR, nl, gS, gT, c5, gU, nm, gV, nn, gW int32
	var b9, ca, no, gX, np, nq, nr, ns, nt, nu, gY, nv, gZ, g0, nw, g1 int32
	var g2, bx, cb, nx, ny, g3, nz, nA, nB, nC, nD, cc, nE, nF, nG, nH int32
	var aD, a8, cd, en, nI, nJ, nK, nL, nM, nN, nO, g4, nP, nQ, g5, eo int32
	var g6, g7, nR, g8, nS, nT, nU, nV, at, nW, nX, nY, nZ, c6, n0, ep int32
	var eq, n1, n2, n3, n4, n5, n6, n7, ce, n8, n9, oa, ob, oc, a9, ba int32
	var bb, Y, g9, ha, hb, bc, od, hc, er, au, oe, hd, of, og, he, oh int32
	var hf, hg, es, et, eu, oi, oj, ok, ol, om, on, hh, oo, op, c7, c8 int32
	var oq, or, os, ot, ou, ov, ow, ox, hi, oy, oz, hj, oA, oB, oC, oD int32
	var oE, oF, oG, oH, hk, oI, oJ, oK, ev, oL, hl, oM, oN, hm, cf, av int32
	var aE, hn, oO, ew, oP, ho, oQ, oR, ex, ey, oS, hp, oT, oU, hq, hr int32
	var bd, oV, hs, ez, oW, ht, oX, oY, oZ, o0, o1, cg, o2, o3, o4, o5 int32
	var aF, be, ch, eA, o6, o7, o8, o9, pa, pb, pc, hu, pd, pe, hv, eB int32
	var hw, hx, pf, hy, pg, ph, pi, pj, aw, pk, pl, pm, pn, c9, po, eC int32
	var eD, pp, pq, pr, ps, pt, pu, pv, ci, pw, px, py, pz, aa, ac, ad int32
	var ax, ae, af, ag, ah, pA, hz, hA, eE, pB, hB, pC, pD, pE, pF, pG int32
	var hC, pH, pI, by, eF, pJ, pK, pL, pM, pN, pO, pP, eG, pQ, pR, hD int32
	var pS, cj, hE, hF, pT, hG, pU, pV, pW, pX, pY, eH, pZ, hH, p0, ay int32
	var eI, p1, p2, p3, p4, hI, p5, hJ, eJ, p6, hK, p7, p8, hL, hM, ck int32
	var p9, hN, hO, hP, hQ, qa, qb, qc, qd, qe, qf, hR, qg, qh, qi, qj int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, qk, ql, qm, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, qn, bf, bg, bh, h0, cl, bi, bj, cm, qo, qp, da, qq int32
	var db, qr, qs, qt, qu, dc, cn, co, qv, qw, qx, h1, eK, eL, qy, eM int32
	var eN, eO, qz, qA, qB, h2, dd, qC, h3, qD, qE, h4, ai, bz, cp, bk int32
	var qF, qG, qH, h5, h6, h7, de, df, dg, eP, dh, di, dj, dk, dl, dm int32
	var qI, h8, dn, h9, ia, ib, ic, do, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, qJ, qK, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, qL, qM, qN, cq, dp, dq, cr, dr, ds, dt, du, cs, dv, dw, dx int32
	var qO, qP, qQ, qR, qS, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, qT, qU, qV, qW, qX, qY, R, qZ, q0, q1 int32
	var q2, dy, id, ie, B, bl, bm, ct, q3, T, q4, q5, q6, q7, q8, bM int64
	var ig, cu, bn, aG, ih, cv, e1, ii, cw, e2, cx, q9, U, ra, rb, rc int64
	var rd, re, bN, dz, rf, V, rg, rh, ri, rj, rk, aj, aW, ij, bo, dA int64
	var e3, bO, dB, y int64
	var rl, dC, A, rm, rn, ik, cy, bP, cz, bp, W, bq, ak, aX, il, br float64
	var dD, e4, bQ, dE, z float64
	_, _ = lh, lj
	al = 0
	im = m.G1
	if im == 2 {
		goto I
	}
	bR = l0
	aY = l1
	bs = l2
	cA = l3
	e5 = al
	cB = al
	e6 = al
	cC = al
	cD = al
	e7 = al
	dF = al
	dy = 0
	cE = al
	cF = al
	dC = float64(0)
	cG = al
	cH = al
J:
	iG = m.G1
	if iG == 2 {
		goto K
	}
	i = al
L:
	iN = m.G1
	if iN == 0 {
		goto M
	}
	bS = e5
	c = e6
	cI = e7
N:
	iQ = m.G1
	e9 = 0
	if base.B2i32(iQ == e9)|base.B2i32(i == e9) != 0 {
		goto O
	}
	d = dF
P:
	iT = m.G1
	if iT != 0 {
		goto Q
	}
	dG = base.B2i32(d == 0)
R:
	iU = m.G1
	if iU == 0 {
		goto S
	}
	cJ = dG
T:
	iV = m.G1
	if iV == 0 {
		goto U
	}
	fb = aY
	fc = bs
	fd = cJ
	f = cG
	g = cH
V:
	L = bR
	C = fb
	D = fc
	fe = bS
	ff = cB
	aZ = cC
	X = cD
	e = fd
	id = dy
	fg = cE
	N = cF
	A = dC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = m.G1
	if iW == 0 {
		goto X
	}
	aH = fe
	cK = ff
	B = id
	a0 = fg
Y:
	iX = m.G1
	if iX == 0 {
		goto Z
	}
	dH = cK
aa:
	iY = m.G1
	if iY == 0 {
		goto ab
	}
	dJ = dH
ac:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(i == 1) != 0 {
		goto ad
	}
	fl = a0
ae:
	dL = dJ
	cL = fl
af:
	i4 = m.G1
	if cL != 0 {
		goto ag
	}
	fm = 1
ah:
	if fm == 0 {
		dR = dL
		h = cL
		goto ai
	}
	cM = dL
	cN = cL
aj:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(i == 2) != 0 {
		goto ak
	}
al:
	jO = m.G1
	if jO == 0 {
		bA = L
		bB = C
		bC = D
		bD = aH
		bE = cM
		bF = aZ
		bG = X
		bH = e
		bO = B
		bI = cN
		bJ = N
		bQ = A
		bK = f
		bL = g
		goto f
	}
	dR = cM
	h = cN
ai:
	jP = m.G1
	if jP == 0 {
		goto am
	}
	aK = aH
	aq = dR
	az = aZ
an:
	jU = m.G1
	if jU == 0 {
		goto ao
	}
ap:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(i == 3) != 0 {
		goto aq
	}
	a1 = aK
ar:
	jY = m.G1
	if jY == 0 {
		goto as
	}
	cO = L
at:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(i == 4) != 0 {
		goto au
	}
	cP = cO
av:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(i == 5) != 0 {
		goto aw
	}
ax:
	j5 = m.G1
	if j5 == 0 {
		bA = cP
		bB = C
		bC = D
		bD = a1
		bE = aq
		bF = az
		bG = X
		bH = e
		bO = B
		bI = h
		bJ = N
		bQ = A
		bK = f
		bL = g
		goto f
	}
	am = cP
	F = a1
ay:
	j6 = m.G1
	if j6 == 0 {
		goto az
	}
	dS = aq
	bu = az
aA:
	j7 = m.G1
	if j7 == 0 {
		goto aB
	}
	dU = dS
	dV = X
aC:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(i == 6) != 0 {
		goto aD
	}
	fM = dV
aE:
	kd = m.G1
	if kd == 0 {
		goto aF
	}
	fN = bu
aG:
	dW = dU
	bv = fN
	E = fM
v:
	kf = m.G1
	if kf != 0 {
		goto aH
	}
	dX = base.B2i32(bv&2 == 0)
aI:
	kg = m.G1
	if kg == 0 {
		goto aJ
	}
	dZ = dX
	d0 = bv
	d1 = N
aK:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(i == 7) != 0 {
		goto aL
	}
	fW = d0
aM:
	bV = dZ
	S = d1
	G = fW
g:
	kO = m.G1
	if kO == 0 {
		goto aN
	}
	ab = bV
aO:
	kR = m.G1
	if kR == 0 {
		goto aP
	}
	d3 = F
aQ:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(i == 8) != 0 {
		goto aR
	}
	cS = d3
aS:
	kV = m.G1
	if kV == 0 {
		goto aT
	}
	cT = am
	aL = cS
aU:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
	f1 = cT
aW:
	k0 = m.G1
	if k0 == 0 {
		goto aX
	}
	cU = f1
	O = C
aY:
	k1 = m.G1
	if k1 == 0 {
		goto aZ
	}
	cV = cU
	P = D
a0:
	k2 = m.G1
	if k2 == 0 {
		goto a1
	}
	cW = cV
a2:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(i == 10) != 0 {
		goto a3
	}
a4:
	k8 = m.G1
	if k8 == 0 {
		a3 = cW
		a4 = P
		goto h
	}
	d4 = cW
w:
	k9 = m.G1
	if k9 == 0 {
		goto a5
	}
	cX = d4
a6:
	lb = m.G1
	if lb == 0 {
		goto a7
	}
	cY = cX
a8:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(i == 11) != 0 {
		goto a9
	}
	d5 = P
ba:
	lg = m.G1
	if lg == 0 {
		goto bb
	}
	f9 = cY
bc:
	ga = f9
	d6 = d5
bd:
	ll = m.G1
	if ll == 0 {
		goto be
	}
	cZ = ga
bf:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(i == 12) != 0 {
		goto bg
	}
bh:
	a3 = cZ
	a4 = d6
h:
	lp = m.G1
	if lp == 0 {
		goto bi
	}
bj:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(i == 13) != 0 {
		goto bk
	}
bl:
	ls = m.G1
	if ls == 0 {
		bA = a3
		bB = O
		bC = a4
		bD = aL
		bE = ab
		bF = G
		bG = E
		bH = e
		bO = B
		bI = h
		bJ = S
		bQ = A
		bK = f
		bL = g
		goto f
	}
	bW = a3
	bX = O
	bY = a4
	bZ = aL
x:
	lt = m.G1
	if lt != 0 {
		goto bm
	}
	ct = base.I64_extend_i32_s(G)
bn:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(i == 14) != 0 {
		goto bo
	}
bp:
	mc = m.G1
	if mc == 0 {
		aa = bW
		ac = bX
		ad = bY
		ax = bZ
		ae = ab
		af = G
		ag = E
		aj = ct
		ah = S
		ak = A
		goto b
	}
	H = bW
	I = bX
	J = bY
	an = bZ
	gh = ab
	gi = G
	bw = E
	bM = ct
	a6 = S
bq:
	md = m.G1
	if md == 0 {
		goto br
	}
	c1 = gh
	aI = gi
bs:
	me = m.G1
	if me == 0 {
		goto bt
	}
	eb = c1
bu:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(i == 15) != 0 {
		goto bv
	}
	ik = A
bw:
	gm = eb
	cy = ik
bx:
	mh = m.G1
	if mh == 0 {
		goto by
	}
	gn = gm
	gp = aI
bz:
	ed = gn
	aM = gp
	bP = cy
y:
	mj = m.G1
	if mj == 0 {
		goto bA
	}
	gs = ed
	b3 = aM
	cz = bP
bB:
	mm = m.G1
	if mm == 0 {
		goto bC
	}
	b4 = an
	b5 = gs
	cu = bM
bD:
	mn = m.G1
	if b5 != 0 {
		goto bE
	}
	gu = 1
bF:
	if gu != 0 {
		goto bG
	}
bH:
	mr = m.G1
	if mr == 0 {
		goto bI
	}
	as = b4
	ee = b5
	aJ = b3
	bn = cu
	bp = cz
z:
	mu = m.G1
	if mu == 0 {
		goto bJ
	}
	eg = ee
	eh = bw
	ei = a6
bK:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(i == 17) != 0 {
		goto bL
	}
	gF = eh
bM:
	m0 = m.G1
	if m0 == 0 {
		goto bN
	}
	gG = aJ
bO:
	aB = as
	b6 = eg
	aC = gG
	Q = gF
	aG = bn
	Z = ei
	W = bp
i:
	gH = 514
	m2 = m.G1
	if m2 != 0 {
		goto bP
	}
	ek = base.B2i32(aC&gH != gH)
bQ:
	m3 = m.G1
	if m3 == 0 {
		goto bR
	}
	em = ek
bS:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(i == 18) != 0 {
		goto bT
	}
	gK = aB
bU:
	gL = em
	aN = gK
bV:
	m9 = m.G1
	if m9 == 0 {
		goto bW
	}
	c4 = gL
	ao = aC
bX:
	nb = m.G1
	if nb == 0 {
		goto bY
	}
	b7 = aN
	b8 = c4
	cv = aG
bZ:
	nd = m.G1
	if b8 != 0 {
		goto b0
	}
	gO = 1
b1:
	if gO != 0 {
		goto b2
	}
b3:
	nh = m.G1
	if nh == 0 {
		goto b4
	}
	c5 = b7
	gU = b8
	e1 = cv
b5:
	nm = m.G1
	if nm == 0 {
		goto b6
	}
	b9 = c5
	ca = gU
	cw = e1
b7:
	no = m.G1
	if ca != 0 {
		goto b8
	}
	gX = 1
b9:
	if gX != 0 {
		goto ca
	}
cb:
	ns = m.G1
	if ns == 0 {
		goto cc
	}
	bx = b9
	cb = ca
	e2 = cw
A:
	nx = m.G1
	if nx != 0 {
		goto cd
	}
	cx = base.I64_extend_i32_s(Q)
ce:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(i == 21) != 0 {
		goto cf
	}
cg:
	oc = m.G1
	if oc == 0 {
		aa = H
		ac = I
		ad = J
		ax = bx
		ae = cb
		af = ao
		ag = Q
		aj = cx
		ah = Z
		ak = W
		goto b
	}
	a9 = H
	ba = I
	bb = J
	Y = bx
	g9 = cb
	ha = ao
	hb = Q
	bN = cx
	bc = Z
	bq = W
ch:
	od = m.G1
	if od == 0 {
		goto ci
	}
	er = g9
	au = ha
cj:
	oe = m.G1
	if oe == 0 {
		goto ck
	}
	et = er
	eu = hb
cl:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(i == 22) != 0 {
		goto cm
	}
	hl = eu
cn:
	oM = m.G1
	if oM == 0 {
		goto co
	}
	hm = au
cp:
	cf = et
	av = hm
	aE = hl
j:
	hn = 514
	oO = m.G1
	if oO != 0 {
		goto cq
	}
	ew = base.B2i32(av&hn != hn)
cr:
	oP = m.G1
	if oP == 0 {
		goto cs
	}
	ey = ew
ct:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(i == 23) != 0 {
		goto cu
	}
	hq = Y
cv:
	hr = ey
	bd = hq
cw:
	oV = m.G1
	if oV == 0 {
		goto cx
	}
	ez = hr
	dz = bN
cy:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(i == 24) != 0 {
		goto cz
	}
cA:
	aa = a9
	ac = ba
	ad = bb
	ax = bd
	ae = ez
	af = av
	ag = aE
	aj = dz
	ah = bc
	ak = bq
b:
	pA = m.G1
	if pA == 0 {
		goto cB
	}
	eE = ax
cC:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(i == 25) != 0 {
		goto cD
	}
cE:
	aO = aa
	aP = ac
	aQ = ad
	aR = eE
	aS = ae
	aT = af
	aU = ag
	aW = aj
	aV = ah
	aX = ak
e:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(i == 26) != 0 {
		goto cF
	}
cG:
	qm = m.G1
	if qm == 0 {
		bA = aO
		bB = aP
		bC = aQ
		bD = aR
		bE = aS
		bF = aT
		bG = aU
		bH = e
		bO = aW
		bI = h
		bJ = aV
		bQ = aX
		bK = f
		bL = g
		goto f
	}
	hS = aO
	hT = aP
	hU = aQ
	hV = aR
	hW = aS
	hX = aT
	hY = aU
	ij = aW
	hZ = aV
	il = aX
cH:
	qn = m.G1
	if qn == 0 {
		goto cI
	}
cJ:
	bf = hS
	bg = hT
	bh = hU
	h0 = hV
	cl = hW
	bi = hX
	bj = hY
	bo = ij
	cm = hZ
	br = il
cK:
	qo = m.G1
	if qo == 0 {
		goto cL
	}
	da = h0
cM:
	qq = m.G1
	if qq == 0 {
		goto cN
	}
	db = da
cO:
	qr = m.G1
	if qr == 0 {
		goto cP
	}
	dc = db
	cn = cl
	co = cm
cQ:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(i == 27) != 0 {
		goto cR
	}
cS:
	qx = m.G1
	if qx == 0 {
		goto cT
	}
	h1 = dc
	eK = cn
	eL = co
cU:
	qy = m.G1
	if qy == 0 {
		goto cV
	}
	eM = h1
	eN = eK
	eO = eL
cW:
	qz = m.G1
	if qz == 0 {
		goto cX
	}
	dd = e
cY:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(i == 28) != 0 {
		goto cZ
	}
	h4 = eM
c0:
	ai = h4
	bz = eN
	cp = dd
	bk = eO
k:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(i == 29) != 0 {
		goto c1
	}
c2:
	qH = m.G1
	if qH == 0 {
		goto c3
	}
	h6 = bz
	h7 = cp
c4:
	de = bf
	df = bg
	dg = bh
	eP = ai
	dh = h6
	di = bi
	dj = bj
	dk = h7
	dA = bo
	dl = h
	dm = bk
	dD = br
B:
	qI = m.G1
	if qI == 0 {
		goto c5
	}
	ia = df
	ib = dg
	ic = eP
c6:
	do = de
	eQ = ia
	eR = ib
	eS = ic
	eT = dh
	eU = di
	eV = dj
	eW = dk
	e3 = dA
	eX = dl
	eY = dm
	e4 = dD
	eZ = f
	e0 = g
c7:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(i == 30) != 0 {
		goto c8
	}
c9:
	bA = do
	bB = eQ
	bC = eR
	bD = eS
	bE = eT
	bF = eU
	bG = eV
	bH = eW
	bO = e3
	bI = eX
	bJ = eY
	bQ = e4
	bK = eZ
	bL = e0
f:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(i == 31) != 0 {
		goto da
	}
db:
	qN = m.G1
	if qN == 0 {
		goto l
	}
	cq = bA
	dp = bB
	dq = bC
	cr = bD
	dr = bE
	ds = bF
	dt = bG
	du = bH
	dB = bO
	cs = bI
	dv = bJ
	dE = bQ
	dw = bK
	dx = bL
C:
	qO = m.G1
	if base.B2i32(qO == 0)|base.B2i32(i == 32) != 0 {
		goto dc
	}
dd:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(i == 33) != 0 {
		goto de
	}
l:
	qS = m.G1
	if qS == 0 {
		goto df
	}
dg:
	m.StepsLeft = b
	return
I:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 76
	iq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	is = *(*int32)(unsafe.Add(a, uint32(K)+8))
	it = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(K)+16))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(K)+28))
	iy = *(*int32)(unsafe.Add(a, uint32(K)+32))
	iz = *(*int32)(unsafe.Add(a, uint32(K)+36))
	iA = *(*int32)(unsafe.Add(a, uint32(K)+40))
	q2 = *(*int64)(unsafe.Add(a, uint32(K)+44))
	iB = *(*int32)(unsafe.Add(a, uint32(K)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(K)+56))
	rl = *(*float64)(unsafe.Add(a, uint32(K)+60))
	iD = *(*int32)(unsafe.Add(a, uint32(K)+68))
	iE = *(*int32)(unsafe.Add(a, uint32(K)+72))
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bR = ir
	aY = iF
	bs = is
	cA = it
	e5 = iu
	cB = iv
	e6 = iw
	cC = ix
	cD = iy
	e7 = iz
	dF = iA
	dy = q2
	cE = iB
	cF = iC
	dC = rl
	cG = iD
	cH = iE
	goto J
a:
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = x
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 4
	qY = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(R)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(R)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = w
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 + 76
	m.StepsLeft = b
	return
K:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	i = iM
	goto L
M:
	iO = m.G0
	e8 = iO + -64
	m.G0 = e8
	iP = *(*int32)(unsafe.Add(a, uint32(bs)))
	bS = iP
	c = e8
	cI = base.B2i32(aY != 1)
	goto N
O:
	m.StepsLeft = b - 1
	iR = Fn3605(m, bR, bS, cI)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		j = bR
		k = aY
		l = bs
		n = bS
		o = cB
		p = cC
		q = cD
		r = cI
		s = dF
		y = dy
		t = cE
		u = cF
		z = dC
		v = cG
		w = cH
		x = 0
		goto a
	}
	d = iR
	goto P
Q:
	dG = cI
	goto R
S:
	if dG != 0 {
		goto l
	}
	cJ = base.B2i32(uint32(aY) < 3)
	goto T
U:
	if cJ != 0 {
		do = bR
		eQ = aY
		eR = bs
		eS = bS
		eT = cB
		eU = cC
		eV = cD
		eW = cJ
		e3 = dy
		eX = cE
		eY = cF
		e4 = dC
		eZ = cG
		e0 = cH
		goto c7
	}
	fa = 1
	fb = bs + 8
	fc = fa
	fd = 0
	f = aY - fa
	g = cA - 2
	goto V
X:
	fh = *(*int32)(unsafe.Add(a, uint32(C-4)))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(fh)+16)))
	ie = int64(1) << (uint(base.I64_extend_i32_u(fi)) % 64) & -6148914691236517206
	aH = fh
	cK = base.B2i32(ie != 0)
	B = ie
	a0 = fi
	goto Y
Z:
	if cK != 0 {
		de = L
		df = C
		dg = D
		eP = aH
		dh = cK
		di = aZ
		dj = X
		dk = e
		dA = B
		dl = a0
		dm = N
		dD = A
		goto B
	}
	fj = 514
	dH = base.B2i32(a0&fj != fj)
	goto aa
ab:
	if dH != 0 {
		goto dh
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+18)))
	iZ = base.B2i32(fk != 1)
	if fk == 1 {
		i0 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
		dL = iZ
		cL = i0
		goto af
	}
dh:
	dI = a0 & 1
	if dI != 0 {
		cM = dI
		cN = a0
		goto aj
	}
	dJ = dI
	goto ac
ad:
	dK = 1
	m.StepsLeft = b - 1
	i2 = Fn2275(m, aH, dK)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == dK {
		j = L
		k = C
		l = D
		n = aH
		o = dJ
		p = aZ
		q = X
		r = e
		s = d
		y = B
		t = a0
		u = N
		z = A
		v = f
		w = g
		x = dK
		goto a
	}
	fl = i2
	goto ae
ag:
	fm = i4
	goto ah
ak:
	fn = 0
	i6 = m.G1
	if i6 == 2 {
		goto di
	}
	bt = L
	dM = fn
dj:
	jd = m.G1
	if jd == 2 {
		goto dk
	}
	dN = fn
dl:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto dm
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bt)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+17)))
	bT = fp
	fq = base.B2i32(jm&144 == 0)
dn:
	if fq != 0 {
		goto do
	}
	fr = 1
dp:
	if fr != 0 {
		goto dq
	}
dr:
	jr = m.G1
	if jr == 0 {
		goto ds
	}
dt:
	dO = bT
du:
	jt = m.G1
	if jt == 0 {
		goto dv
	}
	ap = bt
	dP = dO
dw:
	jv = m.G1
	if jv == 0 {
		goto dx
	}
	dQ = dP
dy:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(dN == 1) != 0 {
		goto dz
	}
dA:
	jC = m.G1
	if jC == 0 {
		goto dB
	}
c:
	jN = m.G1
	if jN == 1 {
		j = L
		k = C
		l = D
		n = aH
		o = cM
		p = aZ
		q = X
		r = e
		s = d
		y = B
		t = cN
		u = N
		z = A
		v = f
		w = g
		x = 2
		goto a
	}
	goto al
di:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 8
	ja = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(fo)))
	jc = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	bt = jb
	dM = jc
	goto dj
D:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = fC
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fA
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = fB
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 8
	goto c
dk:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	dN = jj
	goto dl
dm:
	bT = dM
	fq = dM
	goto dn
do:
	fr = jk
	goto dp
dq:
	jn = m.G1
	fs = 0
	if base.B2i32(jn == fs)|base.B2i32(dN == fs) != 0 {
		goto dC
	}
dD:
	jp = m.G1
	if jp == 0 {
		goto dE
	}
	goto dr
dC:
	m.StepsLeft = b - 1
	Fn2331(m, bT)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		fA = bt
		fB = bT
		fC = 0
		goto D
	}
	goto dD
dE:
	jq = *(*int32)(unsafe.Add(a, uint32(bt)))
	dO = jq
	goto du
ds:
	js = 1
	*(*uint16)(unsafe.Add(a, uint32(bT)+16)) = uint16(js)
	goto dt
dv:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = 7
	ft = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+83)))
	ap = ft
	dP = ju
	goto dw
dx:
	if dP != 0 {
		goto c
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+84)))
	if jw != 0 {
		goto c
	}
	jx = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+83)) = uint8(jx)
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+220))
	if 0 < jy {
		goto dF
	}
dG:
	fu = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+332)) = uint16(fu)
	jz = *(*int32)(unsafe.Add(a, uint32(ap)+328))
	*(*int32)(unsafe.Add(a, uint32(ap)+328)) = jz + 1
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	if fv == fu {
		goto c
	}
	dQ = fv
	goto dy
dF:
	*(*int32)(unsafe.Add(a, uint32(ap)+320)) = 1
	goto dG
dz:
	m.StepsLeft = b - 1
	Fn2326(m, dQ, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	fw = 1
	jB = m.G1
	if jB == fw {
		fA = ap
		fB = dQ
		fC = fw
		goto D
	}
	goto dA
dB:
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+288))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = 7
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+164))
	if fy == 0 {
		goto c
	}
	bU = fy
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = 7
	jD = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	*(*int32)(unsafe.Add(a, uint32(bU)+40)) = jD + 1
	fz = *(*int32)(unsafe.Add(a, uint32(bU)+164))
	if fz != 0 {
		bU = fz
		goto dH
	}
	goto c
am:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if jQ == 36 {
		fE = *(*int32)(unsafe.Add(a, uint32(C)))
		fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE)+16)))
		bl = 0
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bl
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bl
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bl
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = bl
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bl
		*(*int64)(unsafe.Add(a, uint32(c))) = bl
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
		jR = *(*int32)(unsafe.Add(a, uint32(L)))
		jS = *(*int32)(unsafe.Add(a, uint32(jR)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = jS
		jT = int32(*(*uint8)(unsafe.Add(a, uint32(fF&63)+uint32(_consts[14]))))
		aK = fE
		aq = jT - 1
		az = fF
		goto an
	}
	cq = L
	dp = C
	dq = D
	cr = e
	dr = dR
	ds = aZ
	dt = X
	du = e
	dB = B
	cs = h
	dv = N
	dE = A
	dw = f
	dx = g
	goto C
ao:
	switch aq {
	case 0:
		a9 = L
		ba = C
		bb = D
		Y = aK
		g9 = aq
		ha = az
		hb = X
		bN = B
		bc = N
		bq = A
		goto ch
	case 1:
		H = L
		I = C
		J = D
		an = aK
		gh = aq
		gi = az
		bw = X
		bM = B
		a6 = N
		goto bq
	case 2:
		am = L
		F = aK
		goto ay
	case 3:
	default:
		hS = L
		hT = C
		hU = D
		hV = aK
		hW = aq
		hX = az
		hY = X
		ij = B
		hZ = N
		il = A
		goto cH
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	jW = Fn2914(m, aK, c)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		j = L
		k = C
		l = D
		n = aK
		o = aq
		p = az
		q = X
		r = e
		s = d
		y = B
		t = h
		u = N
		z = A
		v = f
		w = g
		x = 3
		goto a
	}
	a1 = jW
	goto ar
as:
	if a1 != 0 {
		aa = L
		ac = C
		ad = D
		ax = a1
		ae = aq
		af = az
		ag = X
		aj = B
		ah = N
		ak = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(L)))
	cO = jZ
	goto at
au:
	fG = 1
	m.StepsLeft = b - 1
	j1 = Fn2330(m, cO, 25197443, -1, fG, -1)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == fG {
		j = cO
		k = C
		l = D
		n = a1
		o = aq
		p = az
		q = X
		r = e
		s = d
		y = B
		t = h
		u = N
		z = A
		v = f
		w = g
		x = 4
		goto a
	}
	cP = j1
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2917(m, c)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		j = cP
		k = C
		l = D
		n = a1
		o = aq
		p = az
		q = X
		r = e
		s = d
		y = B
		t = h
		u = N
		z = A
		v = f
		w = g
		x = 5
		goto a
	}
	goto ax
az:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	fI = 514
	dS = base.B2i32(fH&fI != fI)
	bu = fH
	goto aA
aB:
	if dS != 0 {
		goto dI
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	j8 = base.B2i32(fJ != 1)
	if fJ == 1 {
		j9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
		dW = j8
		bv = bu
		E = j9
		goto v
	}
dI:
	fK = 0
	dT = bu & 1
	if dT != 0 {
		dW = dT
		bv = bu
		E = fK
		goto v
	}
	dU = dT
	dV = fK
	goto aC
aD:
	fL = 1
	m.StepsLeft = b - 1
	kb = Fn2275(m, F, fL)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == fL {
		j = am
		k = C
		l = D
		n = F
		o = dU
		p = bu
		q = dV
		r = e
		s = d
		y = B
		t = h
		u = N
		z = A
		v = f
		w = g
		x = 6
		goto a
	}
	fM = kb
	goto aE
aF:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	fN = ke
	goto aG
aH:
	dX = dW
	goto aI
aJ:
	if dX != 0 {
		goto dJ
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	kh = base.B2i32(fO != 1)
	if fO == 1 {
		ki = *(*int32)(unsafe.Add(a, uint32(F)+12))
		bV = kh
		S = N
		G = ki
		goto g
	}
dJ:
	a2 = bv & 65535
	if bv&16 != 0 {
		goto dK
	}
	fR = 0
	dY = a2 & 1
	if dY != 0 {
		bV = dY
		S = a2
		G = fR
		goto g
	}
	dZ = dY
	d0 = fR
	d1 = a2
	goto aK
dK:
	fP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kj = base.B2i32(a2&1024 == 0)
	if a2&1024 == 0 {
		bV = kj
		S = a2
		G = fP
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bV = fQ
	S = a2
	G = fP + fQ
	goto g
aL:
	kl = m.G1
	if kl == 2 {
		goto dL
	}
	cQ = F
	cR = 1
dM:
	ks = m.G1
	kt = m.G1
	if kt == 2 {
		goto dN
	}
	fT = 0
dO:
	if base.B2i32(ks == 0)|base.B2i32(fT == 0) != 0 {
		goto dP
	}
	fU = cR
dQ:
	kC = m.G1
	if kC == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	kN = m.G1
	if kN == 1 {
		j = am
		k = C
		l = D
		n = F
		o = dZ
		p = d0
		q = E
		r = e
		s = d
		y = B
		t = h
		u = d1
		z = A
		v = f
		w = g
		x = 7
		goto a
	}
	fW = d2
	goto aM
dL:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 8
	kp = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(fS)))
	kr = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	cQ = kq
	cR = kr
	goto dM
dS:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cQ
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = cR
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 8
	d2 = 0
	goto m
dN:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	fT = kz
	goto dO
dP:
	m.StepsLeft = b - 1
	kA = Fn2275(m, cQ, cR)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		goto dS
	}
	fU = kA
	goto dQ
dR:
	if fU != 0 {
		kD = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
		d2 = kD
		goto m
	}
	d2 = 0
	goto m
aN:
	kP = base.B2i32(E == 0)
	if E == 0 {
		aO = am
		aP = C
		aQ = D
		aR = F
		aS = kP
		aT = G
		aU = E
		aW = B
		aV = S
		aX = A
		goto e
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	ab = base.B2i32(kQ&8 == 0)
	goto aO
aP:
	if ab != 0 {
		bW = am
		bX = C
		bY = D
		bZ = F
		goto x
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	fY = base.B2i32(fX != 74)
	if fX != 74 {
		bW = am
		bX = C
		bY = D
		bZ = fY
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	d3 = fY
	goto aQ
aR:
	m.StepsLeft = b - 1
	kT = Fn2929(m, c, am)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		j = am
		k = C
		l = D
		n = d3
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 8
		goto a
	}
	cS = kT
	goto aS
aT:
	fZ = base.B2i32(cS == 0)
	if cS == 0 {
		aa = am
		ac = C
		ad = D
		ax = fZ
		ae = ab
		af = G
		ag = E
		aj = B
		ah = S
		ak = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = 1
	kW = *(*int32)(unsafe.Add(a, uint32(am)))
	cT = kW
	aL = fZ
	goto aU
aV:
	f0 = 1
	m.StepsLeft = b - 1
	kY = Fn2330(m, cT, 25314073, -1, f0, -1)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == f0 {
		j = cT
		k = C
		l = D
		n = aL
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 9
		goto a
	}
	f1 = kY
	goto aW
aX:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = base.B2i32(f2 == 0)
	O = f2
	goto aY
aZ:
	if cU != 0 {
		a3 = cU
		a4 = D
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cV = base.B2i32(f3 == 0)
	P = f3
	goto a0
a1:
	if cV != 0 {
		d4 = cV
		goto w
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(P)+380))
	if uint32(k3) <= uint32(O) {
		goto dT
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(P)+372))
	if uint32(k4) <= uint32(O) {
		goto dU
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(P)+376))
	if !(uint32(O) < uint32(k5)) {
		f5 = *(*int32)(unsafe.Add(a, uint32(P)+360))
		*(*int32)(unsafe.Add(a, uint32(O))) = f5
		*(*int32)(unsafe.Add(a, uint32(P)+360)) = O
		a3 = f5
		a4 = P
		goto h
	}
dT:
	f6 = *(*int32)(unsafe.Add(a, uint32(P)+552))
	f7 = base.B2i32(f6 == 0)
	if f6 == 0 {
		d4 = f7
		goto w
	}
	cW = f7
	goto a2
dU:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)+368))
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	*(*int32)(unsafe.Add(a, uint32(P)+368)) = O
	a3 = f4
	a4 = P
	goto h
a3:
	m.StepsLeft = b - 1
	Fn2257(m, P, O)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		j = cW
		k = O
		l = P
		n = aL
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 10
		goto a
	}
	goto a4
a5:
	la = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = base.B2i32(la == 0)
	goto a6
a7:
	if cX != 0 {
		ga = cX
		d6 = P
		goto bd
	}
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	cY = lc
	goto a8
a9:
	m.StepsLeft = b - 1
	le = m.T0[cY].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		j = cY
		k = O
		l = P
		n = aL
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 11
		goto a
	}
	d5 = le
	goto ba
bb:
	lh = 28480744
	li = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = li - d5
	lj = 28480780
	lk = *(*int32)(unsafe.Add(a, _consts[4]))
	f8 = lk - 1
	*(*int32)(unsafe.Add(a, _consts[4])) = f8
	f9 = f8
	goto bc
be:
	lm = *(*int32)(unsafe.Add(a, _consts[5]))
	cZ = lm
	goto bf
bg:
	m.StepsLeft = b - 1
	m.T0[cZ].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		j = cZ
		k = O
		l = d6
		n = aL
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 12
		goto a
	}
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn2917(m, c)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		j = a3
		k = O
		l = a4
		n = aL
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = B
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 13
		goto a
	}
	goto bl
bm:
	ct = B
	goto bn
bo:
	gb = 0
	lv = m.G1
	if lv == 2 {
		goto dV
	}
	aA = c
	a5 = 10
	T = ct
	b1 = E
	d7 = gb
dW:
	lE = m.G1
	if lE == 2 {
		goto dX
	}
	gc = gb
dY:
	lL = m.G1
	lM = m.G1
	if lM != 0 {
		goto dZ
	}
	q4 = int64(*(*uint32)(unsafe.Add(a, uint32(aA)+8)))
	gd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d8 = gd
	ge = base.B2i32(uint64(base.I64_extend_i32_u(gd)+T+9) <= uint64(q4))
d0:
	if ge != 0 {
		goto d1
	}
	gf = 1
d2:
	if gf != 0 {
		goto d3
	}
d4:
	lQ = m.G1
	if lQ == 0 {
		goto d5
	}
n:
	mb = m.G1
	if mb == 1 {
		j = bW
		k = bX
		l = bY
		n = bZ
		o = ab
		p = G
		q = E
		r = e
		s = d
		y = ct
		t = h
		u = S
		z = A
		v = f
		w = g
		x = 14
		goto a
	}
	goto bp
dV:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 24
	lz = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(b0)))
	lB = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	q3 = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	lD = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	aA = lA
	a5 = lB
	T = q3
	b1 = lC
	d7 = lD
	goto dW
d6:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = 0
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 4
	l7 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aA
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = a5
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = d8
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 24
	goto n
dX:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	gc = lK
	goto dY
dZ:
	d8 = d7
	ge = d7
	goto d0
d1:
	gf = lL
	goto d2
d3:
	lN = m.G1
	gg = 0
	if base.B2i32(lN == gg)|base.B2i32(gc == gg) != 0 {
		goto d7
	}
d8:
	lP = m.G1
	if lP == 0 {
		goto n
	}
	goto d4
d7:
	m.StepsLeft = b - 1
	Fn2942(m, aA, a5, T, b1)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto d6
	}
	goto d8
d5:
	lR = *(*int32)(unsafe.Add(a, uint32(aA)))
	ar = lR + d8
	if uint64(T) <= 11 {
		goto d9
	}
	if uint64(T) <= 255 {
		goto ea
	}
	if uint64(T) <= 65535 {
		goto eb
	}
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(T)
	q6 = int64(uint64(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar)+3)) = uint8(q6)
	q7 = int64(uint64(T) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(q7)
	q8 = int64(uint64(T) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(q8)
	lV = a5 | 224
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(lV)
	c0 = 5
o:
	lW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d9 = c0 + lW
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = d9
	if b1 == 0 {
		goto E
	}
	ea = base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ea + d9
	if ea == 0 {
		goto E
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aA)))
	base.MemoryCopy(m, d9+lX, b1, ea)
E:
	goto n
d9:
	lS = base.I32_wrap_i64(T)<<4 | a5
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(lS)
	c0 = 1
	goto o
ea:
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(T)
	lT = a5 | 192
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(lT)
	c0 = 2
	goto o
eb:
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(T)
	q5 = int64(uint64(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(q5)
	lU = a5 | 208
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(lU)
	c0 = 3
	goto o
br:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	c1 = base.B2i32(gj&8 == 0)
	aI = gj
	goto bs
bt:
	if c1 == 0 {
		goto ec
	}
	gk = aI & 36
	if gk != 0 {
		ed = gk
		aM = aI
		bP = A
		goto y
	}
	gl = base.B2i32(aI&18 == 0)
	if aI&18 == 0 {
		ed = gl
		aM = aI
		bP = A
		goto y
	}
	eb = gl
	goto bu
ec:
	rm = *(*float64)(unsafe.Add(a, uint32(an)))
	gm = c1
	cy = rm
	goto bx
bv:
	m.StepsLeft = b - 1
	rn = Fn2274(m, an)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		j = H
		k = I
		l = J
		n = an
		o = eb
		p = aI
		q = bw
		r = e
		s = d
		y = bM
		t = h
		u = a6
		z = A
		v = f
		w = g
		x = 15
		goto a
	}
	ik = rn
	goto bw
by:
	ec = base.F64_ne(cy, cy)
	if ec != 0 {
		gs = ec
		b3 = aI
		cz = cy
		goto bB
	}
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	gn = ec
	gp = mi
	goto bz
bA:
	mk = base.B2i32(aM&2 == 0)
	if aM&2 == 0 {
		as = an
		ee = mk
		aJ = aM
		bn = bM
		bp = bP
		goto z
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	gr = base.B2i32(gq != 1)
	if gq != 1 {
		as = an
		ee = gr
		aJ = aM
		bn = bM
		bp = bP
		goto z
	}
	ml = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aB = an
	b6 = gr
	aC = aM
	Q = ml
	aG = bM
	Z = a6
	W = bP
	goto i
bC:
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = gt
	b5 = base.B2i32(uint64(base.I64_extend_i32_u(gt)+9) <= uint64(ig))
	cu = ig
	goto bD
bE:
	gu = mn
	goto bF
bG:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(i == 16) != 0 {
		goto ed
	}
ee:
	mq = m.G1
	if mq == 0 {
		aa = H
		ac = I
		ad = J
		ax = b4
		ae = b5
		af = b3
		ag = bw
		aj = cu
		ah = a6
		ak = cz
		goto b
	}
	goto bH
ed:
	gv = 0
	m.StepsLeft = b - 1
	Fn2942(m, c, gv, 0, gv)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		j = H
		k = I
		l = J
		n = b4
		o = b5
		p = b3
		q = bw
		r = e
		s = d
		y = cu
		t = h
		u = a6
		z = cz
		v = f
		w = g
		x = 16
		goto a
	}
	goto ee
bI:
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+gw))) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = mt + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gx
	aa = H
	ac = I
	ad = J
	ax = gx
	ae = gw
	af = b3
	ag = bw
	aj = cu
	ah = a6
	ak = cz
	goto b
bJ:
	a7 = aJ & 65535
	if aJ&16 != 0 {
		goto ef
	}
	gA = 0
	ef = a7 & 1
	if ef != 0 {
		aB = as
		b6 = ef
		aC = aJ
		Q = gA
		aG = bn
		Z = a7
		W = bp
		goto i
	}
	eg = ef
	eh = gA
	ei = a7
	goto bK
ef:
	gy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	mv = base.B2i32(a7&1024 == 0)
	if a7&1024 == 0 {
		aB = as
		b6 = mv
		aC = aJ
		Q = gy
		aG = bn
		Z = a7
		W = bp
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(as)))
	aB = as
	b6 = gz
	aC = aJ
	Q = gy + gz
	aG = bn
	Z = a7
	W = bp
	goto i
bL:
	mx = m.G1
	if mx == 2 {
		goto eg
	}
	c2 = as
	c3 = 1
eh:
	mE = m.G1
	mF = m.G1
	if mF == 2 {
		goto ei
	}
	gC = 0
ej:
	if base.B2i32(mE == 0)|base.B2i32(gC == 0) != 0 {
		goto ek
	}
	gD = c3
el:
	mO = m.G1
	if mO == 0 {
		goto em
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	mZ = m.G1
	if mZ == 1 {
		j = H
		k = I
		l = J
		n = as
		o = eg
		p = aJ
		q = eh
		r = e
		s = d
		y = bn
		t = h
		u = ei
		z = bp
		v = f
		w = g
		x = 17
		goto a
	}
	gF = ej
	goto bM
eg:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 8
	mB = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(gB)))
	mD = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	c2 = mC
	c3 = mD
	goto eh
en:
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = 0
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 4
	mV = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = c2
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = c3
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 8
	ej = 0
	goto p
ei:
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI - 4
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	gC = mL
	goto ej
ek:
	m.StepsLeft = b - 1
	mM = Fn2275(m, c2, c3)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto en
	}
	gD = mM
	goto el
em:
	if gD != 0 {
		mP = *(*int32)(unsafe.Add(a, uint32(c2)+12))
		ej = mP
		goto p
	}
	ej = 0
	goto p
bN:
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	gG = m1
	goto bO
bP:
	ek = b6
	goto bQ
bR:
	if ek != 0 {
		goto eo
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+18)))
	m4 = base.B2i32(gI != 1)
	if gI == 1 {
		m5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
		gL = m4
		aN = m5
		goto bV
	}
eo:
	el = aC & 1
	if el != 0 {
		aO = H
		aP = I
		aQ = J
		aR = aB
		aS = el
		aT = aC
		aU = Q
		aW = aG
		aV = Z
		aX = W
		goto e
	}
	em = el
	goto bS
bT:
	gJ = 1
	m.StepsLeft = b - 1
	m7 = Fn2275(m, aB, gJ)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == gJ {
		j = H
		k = I
		l = J
		n = aB
		o = em
		p = aC
		q = Q
		r = e
		s = d
		y = aG
		t = h
		u = Z
		z = W
		v = f
		w = g
		x = 18
		goto a
	}
	gK = m7
	goto bU
bW:
	na = base.B2i32(aN == 0)
	if aN == 0 {
		aO = H
		aP = I
		aQ = J
		aR = aN
		aS = na
		aT = aC
		aU = Q
		aW = aG
		aV = Z
		aX = W
		goto e
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	c4 = base.B2i32(gM == 45)
	ao = gM
	goto bX
bY:
	if c4 != 0 {
		c5 = aN
		gU = c4
		e1 = aG
		goto b5
	}
	nc = base.B2i32(ao != 73)
	if ao != 73 {
		bx = aN
		cb = nc
		e2 = aG
		goto A
	}
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = gN
	b8 = base.B2i32(uint64(base.I64_extend_i32_u(gN)+14) <= uint64(ih))
	cv = ih
	goto bZ
b0:
	gO = nd
	goto b1
b2:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(i == 19) != 0 {
		goto ep
	}
eq:
	ng = m.G1
	if ng == 0 {
		aa = H
		ac = I
		ad = J
		ax = b7
		ae = b8
		af = ao
		ag = Q
		aj = cv
		ah = Z
		ak = W
		goto b
	}
	goto b3
ep:
	m.StepsLeft = b - 1
	Fn2942(m, c, 5, 5, 25336100)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		j = H
		k = I
		l = J
		n = b7
		o = b8
		p = ao
		q = Q
		r = e
		s = d
		y = cv
		t = h
		u = Z
		z = W
		v = f
		w = g
		x = 19
		goto a
	}
	goto eq
b4:
	ni = *(*int32)(unsafe.Add(a, uint32(c)))
	nj = 85
	*(*uint8)(unsafe.Add(a, uint32(b7+ni))) = uint8(nj)
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gP + 6
	nk = *(*int32)(unsafe.Add(a, uint32(c)))
	gQ = gP + nk
	gR = gQ + 5
	nl = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(nl)
	gS = gQ + 1
	gT = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	aa = H
	ac = I
	ad = J
	ax = gT
	ae = gS
	af = ao
	ag = Q
	aj = cv
	ah = gR
	ak = W
	goto b
b6:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+1)))
	nn = base.B2i32(gV != 73)
	if gV != 73 {
		bx = c5
		cb = nn
		e2 = e1
		goto A
	}
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = gW
	ca = base.B2i32(uint64(base.I64_extend_i32_u(gW)+15) <= uint64(ii))
	cw = ii
	goto b7
b8:
	gX = no
	goto b9
ca:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(i == 20) != 0 {
		goto er
	}
es:
	nr = m.G1
	if nr == 0 {
		aa = H
		ac = I
		ad = J
		ax = b9
		ae = ca
		af = ao
		ag = Q
		aj = cw
		ah = Z
		ak = W
		goto b
	}
	goto cb
er:
	m.StepsLeft = b - 1
	Fn2942(m, c, 5, 6, 25336099)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		j = H
		k = I
		l = J
		n = b9
		o = ca
		p = ao
		q = Q
		r = e
		s = d
		y = cw
		t = h
		u = Z
		z = W
		v = f
		w = g
		x = 20
		goto a
	}
	goto es
cc:
	nt = *(*int32)(unsafe.Add(a, uint32(c)))
	nu = 101
	*(*uint8)(unsafe.Add(a, uint32(b9+nt))) = uint8(nu)
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gY + 7
	nv = *(*int32)(unsafe.Add(a, uint32(c)))
	gZ = gY + nv
	g0 = gZ + 5
	nw = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(g0))) = uint16(nw)
	g1 = gZ + 1
	g2 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2
	aa = H
	ac = I
	ad = J
	ax = g2
	ae = g1
	af = ao
	ag = Q
	aj = cw
	ah = g0
	ak = W
	goto b
cd:
	cx = e2
	goto ce
cf:
	g3 = 0
	nz = m.G1
	if nz == 2 {
		goto et
	}
	aD = c
	a8 = 5
	U = cx
	cd = bx
	en = g3
eu:
	nI = m.G1
	if nI == 2 {
		goto ev
	}
	g4 = g3
ew:
	nP = m.G1
	nQ = m.G1
	if nQ != 0 {
		goto ex
	}
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(aD)+8)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eo = g5
	g6 = base.B2i32(uint64(base.I64_extend_i32_u(g5)+U+9) <= uint64(ra))
ey:
	if g6 != 0 {
		goto ez
	}
	g7 = 1
eA:
	if g7 != 0 {
		goto eB
	}
eC:
	nU = m.G1
	if nU == 0 {
		goto eD
	}
q:
	ob = m.G1
	if ob == 1 {
		j = H
		k = I
		l = J
		n = bx
		o = cb
		p = ao
		q = Q
		r = e
		s = d
		y = cx
		t = h
		u = Z
		z = W
		v = f
		w = g
		x = 21
		goto a
	}
	goto cg
et:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 24
	nD = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, uint32(cc)))
	nF = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	q9 = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	nG = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	nH = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	aD = nE
	a8 = nF
	U = q9
	cd = nG
	en = nH
	goto eu
eE:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = 0
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a8
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = eo
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 24
	goto q
ev:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 4
	nM = m.G2
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	g4 = nO
	goto ew
ex:
	eo = en
	g6 = en
	goto ey
ez:
	g7 = nP
	goto eA
eB:
	nR = m.G1
	g8 = 0
	if base.B2i32(nR == g8)|base.B2i32(g4 == g8) != 0 {
		goto eF
	}
eG:
	nT = m.G1
	if nT == 0 {
		goto q
	}
	goto eC
eF:
	m.StepsLeft = b - 1
	Fn2942(m, aD, a8, U, cd)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		goto eE
	}
	goto eG
eD:
	nV = *(*int32)(unsafe.Add(a, uint32(aD)))
	at = nV + eo
	if uint64(U) <= 11 {
		goto eH
	}
	if uint64(U) <= 255 {
		goto eI
	}
	if uint64(U) <= 65535 {
		goto eJ
	}
	*(*uint8)(unsafe.Add(a, uint32(at)+4)) = uint8(U)
	rc = int64(uint64(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(at)+3)) = uint8(rc)
	rd = int64(uint64(U) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(rd)
	re = int64(uint64(U) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(re)
	nZ = a8 | 224
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(nZ)
	c6 = 5
r:
	n0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ep = c6 + n0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ep
	if cd == 0 {
		goto F
	}
	eq = base.I32_wrap_i64(U)
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = eq + ep
	if eq == 0 {
		goto F
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	base.MemoryCopy(m, ep+n1, cd, eq)
F:
	goto q
eH:
	nW = base.I32_wrap_i64(U)<<4 | a8
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(nW)
	c6 = 1
	goto r
eI:
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(U)
	nX = a8 | 192
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(nX)
	c6 = 2
	goto r
eJ:
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(U)
	rb = int64(uint64(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(at)+1)) = uint8(rb)
	nY = a8 | 208
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(nY)
	c6 = 3
	goto r
ci:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+16)))
	er = base.B2i32(hc&2 == 0)
	au = hc
	goto cj
ck:
	if er != 0 {
		goto eK
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	of = base.B2i32(hd != 1)
	if hd == 1 {
		og = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		cf = of
		av = au
		aE = og
		goto j
	}
eK:
	if au&16 != 0 {
		goto eL
	}
	hg = 0
	es = au & 1
	if es != 0 {
		cf = es
		av = au
		aE = hg
		goto j
	}
	et = es
	eu = hg
	goto cl
eL:
	he = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	oh = base.B2i32(au&1024 == 0)
	if au&1024 == 0 {
		cf = oh
		av = au
		aE = he
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cf = hf
	av = au
	aE = he + hf
	goto j
cm:
	oj = m.G1
	if oj == 2 {
		goto eM
	}
	c7 = Y
	c8 = 1
eN:
	oq = m.G1
	or = m.G1
	if or == 2 {
		goto eO
	}
	hi = 0
eP:
	if base.B2i32(oq == 0)|base.B2i32(hi == 0) != 0 {
		goto eQ
	}
	hj = c8
eR:
	oA = m.G1
	if oA == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oL = m.G1
	if oL == 1 {
		j = a9
		k = ba
		l = bb
		n = Y
		o = et
		p = au
		q = eu
		r = e
		s = d
		y = bN
		t = h
		u = bc
		z = bq
		v = f
		w = g
		x = 22
		goto a
	}
	hl = ev
	goto cn
eM:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 8
	on = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(hh)))
	op = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	c7 = oo
	c8 = op
	goto eN
eT:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = 0
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = c7
	*(*int32)(unsafe.Add(a, uint32(hk)+4)) = c8
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 8
	ev = 0
	goto s
eO:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 4
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	hi = ox
	goto eP
eQ:
	m.StepsLeft = b - 1
	oy = Fn2275(m, c7, c8)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto eT
	}
	hj = oy
	goto eR
eS:
	if hj != 0 {
		oB = *(*int32)(unsafe.Add(a, uint32(c7)+12))
		ev = oB
		goto s
	}
	ev = 0
	goto s
co:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+16)))
	hm = oN
	goto cp
cq:
	ew = cf
	goto cr
cs:
	if ew != 0 {
		goto eU
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+18)))
	oQ = base.B2i32(ho != 1)
	if ho == 1 {
		oR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
		hr = oQ
		bd = oR
		goto cw
	}
eU:
	ex = av & 1
	if ex != 0 {
		aO = a9
		aP = ba
		aQ = bb
		aR = Y
		aS = ex
		aT = av
		aU = aE
		aW = bN
		aV = bc
		aX = bq
		goto e
	}
	ey = ex
	goto ct
cu:
	hp = 1
	m.StepsLeft = b - 1
	oT = Fn2275(m, Y, hp)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == hp {
		j = a9
		k = ba
		l = bb
		n = Y
		o = ey
		p = av
		q = aE
		r = e
		s = d
		y = bN
		t = h
		u = bc
		z = bq
		v = f
		w = g
		x = 23
		goto a
	}
	hq = oT
	goto cv
cx:
	hs = base.B2i32(bd == 0)
	if bd == 0 {
		aO = a9
		aP = ba
		aQ = bb
		aR = bd
		aS = hs
		aT = av
		aU = aE
		aW = bN
		aV = bc
		aX = bq
		goto e
	}
	ez = hs
	dz = base.I64_extend_i32_s(aE)
	goto cy
cz:
	ht = 0
	oX = m.G1
	if oX == 2 {
		goto eV
	}
	aF = c
	be = 3
	V = dz
	ch = bd
	eA = ht
eW:
	o6 = m.G1
	if o6 == 2 {
		goto eX
	}
	hu = ht
eY:
	pd = m.G1
	pe = m.G1
	if pe != 0 {
		goto eZ
	}
	rg = int64(*(*uint32)(unsafe.Add(a, uint32(aF)+8)))
	hv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eB = hv
	hw = base.B2i32(uint64(base.I64_extend_i32_u(hv)+V+9) <= uint64(rg))
e0:
	if hw != 0 {
		goto e1
	}
	hx = 1
e2:
	if hx != 0 {
		goto e3
	}
e4:
	pi = m.G1
	if pi == 0 {
		goto e5
	}
t:
	pz = m.G1
	if pz == 1 {
		j = a9
		k = ba
		l = bb
		n = bd
		o = ez
		p = av
		q = aE
		r = e
		s = d
		y = dz
		t = h
		u = bc
		z = bq
		v = f
		w = g
		x = 24
		goto a
	}
	goto cA
eV:
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 - 24
	o1 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(o1)))
	o2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	o3 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	rf = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	o5 = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	aF = o2
	be = o3
	V = rf
	ch = o4
	eA = o5
	goto eW
e6:
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = 0
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 4
	pv = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aF
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = be
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(ci)+20)) = eB
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py + 24
	goto t
eX:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 4
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	hu = pc
	goto eY
eZ:
	eB = eA
	hw = eA
	goto e0
e1:
	hx = pd
	goto e2
e3:
	pf = m.G1
	hy = 0
	if base.B2i32(pf == hy)|base.B2i32(hu == hy) != 0 {
		goto e7
	}
e8:
	ph = m.G1
	if ph == 0 {
		goto t
	}
	goto e4
e7:
	m.StepsLeft = b - 1
	Fn2942(m, aF, be, V, ch)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto e6
	}
	goto e8
e5:
	pj = *(*int32)(unsafe.Add(a, uint32(aF)))
	aw = pj + eB
	if uint64(V) <= 11 {
		goto e9
	}
	if uint64(V) <= 255 {
		goto fa
	}
	if uint64(V) <= 65535 {
		goto fb
	}
	*(*uint8)(unsafe.Add(a, uint32(aw)+4)) = uint8(V)
	ri = int64(uint64(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw)+3)) = uint8(ri)
	rj = int64(uint64(V) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(rj)
	rk = int64(uint64(V) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(rk)
	pn = be | 224
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(pn)
	c9 = 5
u:
	po = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eC = c9 + po
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eC
	if ch == 0 {
		goto G
	}
	eD = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eD + eC
	if eD == 0 {
		goto G
	}
	pp = *(*int32)(unsafe.Add(a, uint32(aF)))
	base.MemoryCopy(m, eC+pp, ch, eD)
G:
	goto t
e9:
	pk = base.I32_wrap_i64(V)<<4 | be
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(pk)
	c9 = 1
	goto u
fa:
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(V)
	pl = be | 192
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(pl)
	c9 = 2
	goto u
fb:
	*(*uint8)(unsafe.Add(a, uint32(aw)+2)) = uint8(V)
	rh = int64(uint64(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(rh)
	pm = be | 208
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(pm)
	c9 = 3
	goto u
cB:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	hA = base.B2i32(hz == 0)
	if hz == 0 {
		bf = aa
		bg = ac
		bh = ad
		h0 = hA
		cl = ae
		bi = af
		bj = ag
		bo = aj
		cm = ah
		br = ak
		goto cK
	}
	eE = hA
	goto cC
cD:
	hB = 0
	pC = m.G1
	if pC == 2 {
		goto fc
	}
	by = aa
	eF = hB
fd:
	pJ = m.G1
	if pJ == 2 {
		goto fe
	}
	eG = hB
ff:
	pQ = m.G1
	pR = m.G1
	if pR != 0 {
		goto fg
	}
	hD = *(*int32)(unsafe.Add(a, uint32(by)))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+17)))
	cj = hD
	hE = base.B2i32(pS&144 == 0)
fh:
	if hE != 0 {
		goto fi
	}
	hF = 1
fj:
	if hF != 0 {
		goto fk
	}
fl:
	pX = m.G1
	if pX == 0 {
		goto fm
	}
fn:
	eH = cj
fo:
	pZ = m.G1
	if pZ == 0 {
		goto fp
	}
	ay = by
	eI = eH
fq:
	p1 = m.G1
	if p1 == 0 {
		goto fr
	}
	eJ = eI
fs:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(eG == 1) != 0 {
		goto ft
	}
fu:
	p8 = m.G1
	if p8 == 0 {
		goto fv
	}
d:
	qj = m.G1
	if qj == 1 {
		j = aa
		k = ac
		l = ad
		n = eE
		o = ae
		p = af
		q = ag
		r = e
		s = d
		y = aj
		t = h
		u = ah
		z = ak
		v = f
		w = g
		x = 25
		goto a
	}
	goto cE
fc:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 8
	pG = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(hC)))
	pI = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	by = pH
	eF = pI
	goto fd
H:
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = hQ
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 4
	qf = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hO
	*(*int32)(unsafe.Add(a, uint32(hR)+4)) = hP
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 8
	goto d
fe:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	eG = pP
	goto ff
fg:
	cj = eF
	hE = eF
	goto fh
fi:
	hF = pQ
	goto fj
fk:
	pT = m.G1
	hG = 0
	if base.B2i32(pT == hG)|base.B2i32(eG == hG) != 0 {
		goto fw
	}
fx:
	pV = m.G1
	if pV == 0 {
		goto fy
	}
	goto fl
fw:
	m.StepsLeft = b - 1
	Fn2331(m, cj)
	a = m.M
	b = m.StepsLeft
	pU = m.G1
	if pU == 1 {
		hO = by
		hP = cj
		hQ = 0
		goto H
	}
	goto fx
fy:
	pW = *(*int32)(unsafe.Add(a, uint32(by)))
	eH = pW
	goto fo
fm:
	pY = 1
	*(*uint16)(unsafe.Add(a, uint32(cj)+16)) = uint16(pY)
	goto fn
fp:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = 7
	hH = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+83)))
	ay = hH
	eI = p0
	goto fq
fr:
	if eI != 0 {
		goto d
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+84)))
	if p2 != 0 {
		goto d
	}
	p3 = 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+83)) = uint8(p3)
	p4 = *(*int32)(unsafe.Add(a, uint32(ay)+220))
	if 0 < p4 {
		goto fz
	}
fA:
	hI = 0
	*(*uint16)(unsafe.Add(a, uint32(ay)+332)) = uint16(hI)
	p5 = *(*int32)(unsafe.Add(a, uint32(ay)+328))
	*(*int32)(unsafe.Add(a, uint32(ay)+328)) = p5 + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(ay)+288))
	if hJ == hI {
		goto d
	}
	eJ = hJ
	goto fs
fz:
	*(*int32)(unsafe.Add(a, uint32(ay)+320)) = 1
	goto fA
ft:
	m.StepsLeft = b - 1
	Fn2326(m, eJ, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	hK = 1
	p7 = m.G1
	if p7 == hK {
		hO = ay
		hP = eJ
		hQ = hK
		goto H
	}
	goto fu
fv:
	hL = *(*int32)(unsafe.Add(a, uint32(ay)+288))
	*(*int32)(unsafe.Add(a, uint32(hL)+12)) = 7
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+164))
	if hM == 0 {
		goto d
	}
	ck = hM
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = 7
	p9 = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	*(*int32)(unsafe.Add(a, uint32(ck)+40)) = p9 + 1
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+164))
	if hN != 0 {
		ck = hN
		goto fB
	}
	goto d
cF:
	m.StepsLeft = b - 1
	Fn2917(m, c)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = aU
		r = e
		s = d
		y = aW
		t = h
		u = aV
		z = aX
		v = f
		w = g
		x = 26
		goto a
	}
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 28481272
	goto cJ
cL:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	da = qp
	goto cM
cN:
	if da != 0 {
		eM = da
		eN = cl
		eO = cm
		goto cW
	}
	db = -3
	goto cO
cP:
	switch g {
	case 0, 2:
	default:
		h1 = db
		eK = cl
		eL = cm
		goto cU
	case 3:
		ai = db
		bz = cl
		cp = e
		bk = cm
		goto k
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(c)))
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = qu
	cn = qt
	co = qs
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn2931(m, d, 0, co, cn, dc)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		j = bf
		k = bg
		l = bh
		n = dc
		o = cn
		p = bi
		q = bj
		r = e
		s = d
		y = bo
		t = h
		u = co
		z = br
		v = f
		w = g
		x = 27
		goto a
	}
	goto cS
cT:
	ai = e
	bz = cn
	cp = e
	bk = co
	goto k
cV:
	ai = 0
	bz = eK
	cp = e
	bk = eL
	goto k
cX:
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cA)
	qA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = qB
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h2
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(h2)
	dd = h + 1
	goto cY
cZ:
	h3 = 0
	m.StepsLeft = b - 1
	qD = Fn2918(m, d, h3, dd, h3)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		j = bf
		k = bg
		l = bh
		n = eM
		o = eN
		p = bi
		q = bj
		r = dd
		s = d
		y = bo
		t = h
		u = eO
		z = br
		v = f
		w = g
		x = 28
		goto a
	}
	h4 = qD
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn2917(m, c)
	a = m.M
	b = m.StepsLeft
	qG = m.G1
	if qG == 1 {
		j = bf
		k = bg
		l = bh
		n = ai
		o = bz
		p = bi
		q = bj
		r = cp
		s = d
		y = bo
		t = h
		u = bk
		z = br
		v = f
		w = g
		x = 29
		goto a
	}
	goto c2
c3:
	if ai == -2 {
		goto fC
	}
	h5 = base.B2i32(4294967290 < uint32(ai))
	if 4294967290 < uint32(ai) {
		cq = bf
		dp = bg
		dq = bh
		cr = ai
		dr = h5
		ds = bi
		dt = bj
		du = ai
		dB = bo
		cs = h
		dv = bk
		dE = br
		dw = f
		dx = g
		goto C
	}
	h6 = h5
	h7 = ai
	goto c4
fC:
	de = bf
	df = bg
	dg = bh
	eP = ai
	dh = bz
	di = bi
	dj = bj
	dk = ai
	dA = bo
	dl = h
	dm = bk
	dD = br
	goto B
c5:
	h8 = df + 8
	dn = dg + 2
	h9 = base.B2i32(uint32(dn) < uint32(f))
	if uint32(dn) < uint32(f) {
		L = de
		C = h8
		D = dn
		fe = h9
		ff = dh
		aZ = di
		X = dj
		e = dk
		id = dA
		fg = dl
		N = dm
		A = dD
		goto W
	}
	ia = h8
	ib = dn
	ic = h9
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn3606(m, do, d)
	a = m.M
	b = m.StepsLeft
	qK = m.G1
	if qK == 1 {
		j = do
		k = eQ
		l = eR
		n = eS
		o = eT
		p = eU
		q = eV
		r = eW
		s = d
		y = e3
		t = eX
		u = eY
		z = e4
		v = eZ
		w = e0
		x = 30
		goto a
	}
	goto c9
da:
	m.StepsLeft = b - 1
	Fn2959(m, d)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		p = bF
		q = bG
		r = bH
		s = d
		y = bO
		t = bI
		u = bJ
		z = bQ
		v = bK
		w = bL
		x = 31
		goto a
	}
	goto db
dc:
	m.StepsLeft = b - 1
	Fn2959(m, d)
	a = m.M
	b = m.StepsLeft
	qP = m.G1
	if qP == 1 {
		j = cq
		k = dp
		l = dq
		n = cr
		o = dr
		p = ds
		q = dt
		r = du
		s = d
		y = dB
		t = cs
		u = dv
		z = dE
		v = dw
		w = dx
		x = 32
		goto a
	}
	goto dd
de:
	m.StepsLeft = b - 1
	Fn2930(m, cq, cs, cr)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		j = cq
		k = dp
		l = dq
		n = cr
		o = dr
		p = ds
		q = dt
		r = du
		s = d
		y = dB
		t = cs
		u = dv
		z = dE
		v = dw
		w = dx
		x = 33
		goto a
	}
	goto l
df:
	m.G0 = c - -64
	goto dg
}
func Fn4507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, nh, ni, nj, nk, nl, T, nm, nn, no, np, nq, nr, ns, nt, nu int32
	var u, c, s, hM, eO, hN, hO, t, r, nv, nw, nx, ny, nz, nA, nB int32
	var d, nC, hP, hQ, hR, y, bE, nD, aM, nE, hS, eP, hT, hU, hV, nF int32
	var hW, eQ, eR, nG, aN, hX, nH, hY, hZ, eS, eT, eU, bF, nI, h0, cp int32
	var nJ, nK, nL, nM, nN, bG, nO, nP, nQ, nR, nS, a9, cq, h1, h2, h3 int32
	var nT, nU, nV, nW, nX, nY, nZ, eV, n0, n1, aO, h4, bH, cr, cs, n2 int32
	var h5, n3, n4, bI, n5, eW, n6, eX, ct, n7, n8, h6, cu, h7, n9, eY int32
	var oa, ob, eZ, oc, h8, h9, ia, od, ib, ic, id, oe, of, og, oh, oi int32
	var oj, bJ, ok, ol, om, ie, on, cv, oo, ig, ih, e0, op, e1, ii, ba int32
	var aP, oq, cw, or, e2, aq, os, ot, e3, ij, ik, ou, il, e4, e5, ov int32
	var aQ, im, ow, in, io, e6, e7, e8, bK, ox, cx, oy, oz, oA, oB, oC int32
	var bL, oD, oE, oF, oG, oH, bb, cy, ip, iq, ir, oI, oJ, oK, oL, oM int32
	var oN, oO, e9, oP, oQ, aR, is, bM, cz, cA, oR, it, oS, oT, bN, oU int32
	var fa, oV, fb, cB, oW, oX, iu, cC, iv, oY, fc, oZ, o0, fd, o1, iw int32
	var ix, iy, o2, iz, iA, iB, o3, o4, o5, o6, o7, o8, bO, o9, pa, pb int32
	var iC, iD, pc, bP, pd, iE, cD, pe, fe, ff, cE, pf, iF, iG, bc, bd int32
	var pg, iH, iI, fg, Q, ph, pi, A, pj, bQ, pk, iJ, pl, pm, iK, pn int32
	var be, iL, cF, po, iM, pp, pq, pr, ps, pt, iN, pu, pv, bR, iO, pw int32
	var px, py, pz, pA, pB, pC, fh, pD, cG, pE, iP, iQ, iR, iS, iT, fi int32
	var cH, pF, iU, pG, pH, fj, pI, cI, iV, pJ, pK, iW, pL, iX, pM, iY int32
	var iZ, i0, pN, pO, pP, pQ, pR, pS, i1, pT, pU, pV, cJ, pW, fk, pX int32
	var cK, fl, pY, fm, pZ, p0, p1, p2, p3, cL, p4, p5, p6, fn, i2, i3 int32
	var p7, p8, p9, qa, qb, qc, qd, fo, qe, qf, fp, i4, qg, cM, cN, fq int32
	var qh, i5, qi, qj, az, qk, fr, ql, qm, qn, i6, qo, qp, i7, i8, i9 int32
	var qq, qr, qs, qt, qu, qv, cO, qw, qx, qy, ja, qz, fs, qA, cP, ft int32
	var qB, fu, qC, qD, qE, qF, qG, fv, qH, qI, qJ, ag, jb, jc, qK, qL int32
	var qM, qN, qO, qP, qQ, fw, qR, jd, bS, qS, qT, fx, cQ, qU, je, qV int32
	var qW, fy, qX, qY, cR, qZ, q0, jf, q1, jg, q2, jh, ji, jj, q3, q4 int32
	var q5, q6, q7, q8, fz, q9, ra, rb, jk, rc, fA, rd, cS, fB, re, rf int32
	var rg, fC, rh, bT, bU, ri, jl, rj, rk, jm, bf, bg, rl, rm, jn, aS int32
	var rn, jo, ro, bV, rp, jp, rq, jq, rr, rs, rt, ru, rv, jr, rw, rx int32
	var ac, js, ry, rz, rA, rB, rC, rD, rE, bh, rF, bW, rG, jt, ju, fD int32
	var rH, jv, rI, rJ, fE, rK, aA, jw, rL, rM, aT, rN, rO, rP, jx, rQ int32
	var fF, rR, cT, rS, rT, rU, fG, rV, cU, rW, rX, rY, fH, rZ, bi, cV int32
	var r0, jy, r1, r2, jz, r3, bX, bY, bZ, r4, r5, r6, r7, r8, r9, jA int32
	var sa, sb, sc, bj, sd, fI, se, sf, aU, sg, cW, sh, jB, jC, jD, jE int32
	var si, b0, fJ, sj, sk, b1, fK, sl, b2, b3, sm, cX, sn, so, sp, sq int32
	var sr, cY, ss, st, su, jF, jG, jH, sv, sw, sx, sy, sz, sA, sB, fL int32
	var sC, sD, fM, jI, sE, cZ, c0, fN, sF, jJ, sG, sH, aB, sI, fO, sJ int32
	var sK, sL, jK, sM, sN, jL, jM, jN, sO, sP, sQ, sR, sS, sT, c1, sU int32
	var sV, sW, jO, sX, c2, sY, sZ, c3, s0, s1, s2, s3, s4, c4, s5, s6 int32
	var s7, jP, jQ, jR, s8, s9, ta, tb, tc, td, te, fP, tf, tg, fQ, jS int32
	var th, c5, c6, fR, ti, jT, tj, tk, aC, tl, fS, tm, tn, to, jU, tp int32
	var tq, jV, jW, jX, tr, ts, tt, tu, tv, tw, c7, tx, ty, tz, jY, tA int32
	var fT, tB, ah, b4, bk, aD, tC, tD, b5, fU, tE, tF, c8, tG, tH, tI int32
	var tJ, tK, c9, tL, tM, tN, jZ, j0, j1, tO, tP, tQ, tR, tS, tT, tU int32
	var fV, tV, tW, fW, j2, tX, da, db, fX, tY, j3, tZ, t0, aE, t1, fY int32
	var t2, t3, t4, j4, t5, t6, j5, j6, j7, t7, t8, t9, ua, ub, uc, dc int32
	var ud, ue, uf, j8, ug, b6, uh, ui, uj, dd, uk, ul, b7, fZ, um, un int32
	var de, uo, up, uq, ur, us, df, ut, uu, uv, j9, ka, kb, uw, ux, uy int32
	var uz, uA, uB, uC, f0, uD, uE, f1, kc, uF, dg, dh, f2, uG, kd, uH int32
	var uI, aF, uJ, f3, uK, uL, uM, ke, uN, uO, kf, kg, kh, uP, uQ, uR int32
	var uS, uT, uU, di, uV, uW, uX, ki, uY, dj, uZ, u0, u1, kj, b8, bl int32
	var R, S, u2, kk, aV, u3, f4, u4, u5, u6, u7, u8, bm, u9, va, vb int32
	var vc, vd, ve, f5, dk, dl, dm, kl, km, vf, vg, vh, vi, vj, vk, vl int32
	var f6, vm, vn, f7, kn, vo, vp, vq, dn, do, f8, vr, ko, kp, vs, vt int32
	var aG, vu, vv, kq, dp, dq, f9, vw, kr, ks, kt, vx, ku, kv, kw, kx int32
	var vy, ky, vz, vA, kz, kA, kB, kC, vB, vC, vD, vE, vF, vG, bn, vH int32
	var vI, vJ, kD, vK, E, vL, dr, vM, ga, gb, vN, vO, gc, vP, ds, vQ int32
	var gd, ge, vR, vS, gf, vT, vU, kE, gg, vV, vW, vX, F, C, B, gh int32
	var kF, vY, vZ, kG, v0, dt, aW, D, v1, v2, v3, v4, v5, v6, kH, v7 int32
	var du, v8, v9, wa, wb, wc, wd, we, gi, wf, kI, wg, wh, wi, wj, kJ int32
	var wk, kK, wl, kL, wm, wn, wo, wp, wq, wr, kM, ws, wt, wu, kN, wv int32
	var b9, ww, wx, dv, wy, wz, wA, wB, wC, wD, kO, wE, dw, wF, wG, wH int32
	var wI, wJ, wK, wL, gj, wM, kP, wN, wO, wP, wQ, kQ, wR, kR, wS, kS int32
	var wT, wU, wV, wW, wX, wY, kT, wZ, w0, w1, kU, w2, dx, w3, w4, w5 int32
	var z, w6, w7, dy, w8, w9, xa, xb, xc, xd, kV, xe, dz, xf, xg, xh int32
	var xi, xj, xk, xl, gk, xm, kW, xn, xo, xp, xq, kX, xr, kY, xs, kZ int32
	var xt, xu, xv, xw, xx, xy, k0, xz, xA, xB, k1, xC, O, xD, dA, xE int32
	var xF, k2, xG, bo, k3, dB, xH, k4, xI, xJ, xK, xL, xM, k5, xN, xO int32
	var ca, k6, xP, xQ, xR, xS, xT, xU, xV, gl, xW, dC, xX, k7, k8, k9 int32
	var la, lb, gm, dD, xY, lc, xZ, x0, gn, x1, dE, ld, x2, x3, le, x4 int32
	var lf, x5, lg, lh, li, x6, x7, x8, x9, ya, yb, lj, yc, yd, ye, dF int32
	var yf, gp, yg, dG, dH, yh, gq, yi, yj, yk, yl, ym, dI, yn, yo, yp int32
	var gr, lk, ll, yq, yr, ys, yt, yu, yv, yw, gs, yx, yy, gt, lm, yz int32
	var dJ, dK, gu, yA, ln, yB, yC, aH, yD, gv, yE, yF, yG, lo, yH, yI int32
	var lp, lq, lr, yJ, yK, yL, yM, yN, yO, dL, yP, yQ, yR, ls, yS, gw int32
	var yT, dM, dN, yU, gx, yV, yW, yX, yY, yZ, gy, y0, y1, y2, ai, lt int32
	var lu, y3, y4, y5, y6, y7, y8, y9, gz, za, lv, cb, zb, zc, gA, dO int32
	var zd, lw, ze, zf, gB, zg, zh, dP, zi, zj, lx, zk, ly, zl, lz, lA int32
	var lB, zm, zn, zo, zp, zq, zr, gC, zs, zt, zu, lC, zv, gD, zw, dQ int32
	var dR, zx, zy, zz, gE, zA, cc, bp, zB, lD, zC, zD, lE, cd, aI, zE int32
	var zF, dS, zG, zH, zI, zJ, zK, zL, lF, zM, dT, zN, zO, zP, zQ, zR int32
	var zS, zT, gF, zU, lG, zV, zW, zX, zY, lH, zZ, lI, z0, lJ, z1, z2 int32
	var z3, z4, z5, z6, lK, z7, z8, z9, lL, Aa, dU, Ab, Ac, Ad, aX, Ae int32
	var Af, Ag, Ah, gG, dV, Ai, Aj, Ak, lM, bq, aY, aZ, Al, Am, An, ce int32
	var Ao, Ap, Aq, gH, Ar, br, a0, a1, dW, a2, cf, bs, As, At, Au, Av int32
	var Aw, Ax, lN, Ay, dX, Az, AA, AB, AC, AD, AE, AF, gI, AG, lO, AH int32
	var AI, AJ, AK, lP, AL, lQ, AM, lR, AN, AO, AP, AQ, AR, AS, lS, AT int32
	var AU, AV, lT, AW, cg, AX, AY, AZ, gJ, A0, lU, gK, gL, dY, lV, gM int32
	var gN, gO, A1, lW, lX, lY, dZ, d0, d1, d2, d3, d4, d5, A2, A3, A4 int32
	var A5, A6, A7, lZ, A8, d6, A9, Ba, Bb, Bc, Bd, Be, Bf, gP, Bg, l3 int32
	var Bh, Bi, Bj, Bk, l4, Bl, l5, Bm, l6, Bn, Bo, Bp, Bq, Br, Bs, l7 int32
	var Bt, Bu, Bv, l8, Bw, gQ, Bx, aj, ak, ch, l9, ma, al, mb, By, Bz int32
	var mc, BA, d7, bt, ad, BB, BC, BD, BE, BF, BG, md, BH, d8, BI, BJ int32
	var BK, BL, BM, BN, BO, gR, BP, me, BQ, BR, BS, BT, mf, BU, mg, BV int32
	var mh, BW, BX, BY, BZ, B0, B1, mi, B2, B3, B4, mj, B5, am, B6, mk int32
	var B7, d9, bu, B8, B9, Ca, Cb, Cc, Cd, ml, Ce, ea, Cf, Cg, Ch, Ci int32
	var Cj, Ck, Cl, gS, Cm, mm, Cn, Co, Cp, Cq, mn, Cr, mo, Cs, mp, Ct int32
	var Cu, Cv, Cw, Cx, Cy, mq, Cz, CA, CB, mr, CC, eb, CD, CE, CF, K int32
	var CG, CH, ec, CI, CJ, CK, CL, CM, CN, ms, CO, ed, CP, CQ, CR, CS int32
	var CT, CU, CV, gT, CW, mt, CX, CY, CZ, C0, mu, C1, mv, C2, mw, C3 int32
	var C4, C5, C6, C7, C8, mx, C9, Da, Db, my, Dc, ci, Dd, De, ee, Df int32
	var Dg, Dh, Di, Dj, Dk, mz, Dl, ef, Dm, Dn, Do, Dp, Dq, Dr, Ds, gU int32
	var Dt, mA, Du, Dv, Dw, Dx, mB, Dy, mC, Dz, mD, DA, DB, DC, DD, DE int32
	var DF, mE, DG, DH, DI, mF, DJ, eg, DK, DL, DM, a3, DN, DO, DP, DQ int32
	var eh, gV, DR, DS, DT, mG, cj, bv, bw, DU, DV, DW, mH, ck, ei, cl int32
	var ej, ek, cm, el, em, DX, DY, DZ, en, D0, D1, D2, gW, D3, ae, L int32
	var ar, U, as, V, W, X, D4, D5, mI, eo, at, D6, gX, D7, D8, D9 int32
	var Ea, Eb, bx, Ec, Ed, Ee, Ef, Eg, Eh, gY, ep, eq, er, mJ, mK, Ei int32
	var Ej, Ek, El, Em, En, Eo, gZ, Ep, Eq, g0, mL, Er, Es, Et, es, et int32
	var g1, Eu, mM, mN, Ev, Ew, aJ, Ex, Ey, mO, eu, ev, g2, Ez, mP, mQ int32
	var mR, EA, mS, mT, mU, mV, EB, mW, EC, ED, mX, mY, mZ, m0, EE, EF int32
	var EG, EH, EI, EJ, by, EK, EL, EM, m1, EN, N, EO, ew, EP, g3, g4 int32
	var EQ, ER, g5, ES, ex, ET, EU, EV, EW, EX, EY, EZ, au, E0, e, f int32
	var g, h, i, j, k, l, n, E1, E2, E3, E4, E5, E6, Y, E7, E8 int32
	var E9 int32
	var g6, Fa, Fb, Fc, af, v, w, g7, m2, P, g8, av, m3, x, Fd, m4 float64
	var Fe, g9, m5, Ff, ey, ez, Fg, Fh, Fi, Fj, a4, Fk, eA, eB, Fl, Fm float64
	var Fn, Fo, a5, eC, bz, bA, Fp, ha, cn, Fq, hb, G, eD, aK, Fr, eE float64
	var eF, Fs, Ft, Fu, Fv, a6, a7, Fw, hc, Fx, eG, eH, Fy, Fz, FA, FB float64
	var a8, co, FC, hd, aw, ax, ay, H, I, J, FD, he, FE, hf, FF, hg float64
	var m6, FG, hh, FH, hi, FI, hj, m7, FJ, hk, FK, hl, FL, hm, m8, FM float64
	var m9, FN, hn, FO, ho, FP, hp, FQ, hq, na, bB, bC, bD, FR, hr, FS float64
	var hs, FT, ht, nb, hu, hv, hw, eI, eJ, eK, FU, hx, FV, hy, FW, hz float64
	var nc, an, ao, ap, FX, hA, FY, hB, FZ, hC, nd, F0, hD, F1, hE, F2 float64
	var hF, ne, F3, hG, F4, hH, F5, hI, nf, F6, hJ, F7, hK, F8, hL, ng float64
	var eL, eM, eN, Z, aa, ab, o, p, q float64
	aL = 0
	g6 = float64(0)
	nh = m.G1
	if nh == 2 {
		goto aP
	}
	u = l0
	c = l1
	s = l2
	hM = aL
	eO = aL
	hN = aL
	af = g6
	hO = aL
	v = g6
	t = aL
	r = aL
	w = g6
aQ:
	nv = m.G1
	if nv == 2 {
		goto aR
	}
	d = aL
aS:
	nC = m.G1
	if nC == 0 {
		goto aT
	}
	hR = hM
	y = hN
	bE = hO
aU:
	nD = m.G1
	if nD == 0 {
		goto aV
	}
	eU = hR
	bF = eO
aW:
	nI = m.G1
	h0 = 0
	if base.B2i32(nI == h0)|base.B2i32(d == h0) != 0 {
		goto aX
	}
	cv = eU
aY:
	oo = m.G1
	if oo == 0 {
		goto aZ
	}
	ih = cv
	e0 = bF
a0:
	op = m.G1
	if op == 0 {
		goto a1
	}
	ii = ih
	m2 = af
a2:
	ba = ii
	aP = e0
	P = m2
i:
	oq = m.G1
	if oq != 0 {
		goto a3
	}
	cw = s & 1
a4:
	or = m.G1
	if or == 0 {
		goto a5
	}
	e2 = cw
	aq = aP
a6:
	os = m.G1
	if os == 0 {
		goto a7
	}
	e8 = e2
	bK = aq
a8:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(d == 1) != 0 {
		goto a9
	}
	bP = e8
ba:
	pd = m.G1
	if pd == 0 {
		goto bb
	}
	iE = bP
	cD = bK
bc:
	pe = m.G1
	if pe == 0 {
		goto bd
	}
	ff = iE
	cE = cD
J:
	pf = m.G1
	if pf == 0 {
		goto be
	}
	iG = ff
bf:
	bc = iG
	bd = cE
	av = P
j:
	pg = m.G1
	if pg == 0 {
		goto bg
	}
	fg = bc
	Q = bd
bh:
	ph = m.G1
	if ph == 0 {
		goto bi
	}
	A = fg
bj:
	pj = m.G1
	if pj == 0 {
		goto bk
	}
	bQ = s
	x = av
bl:
	pk = m.G1
	if bQ != 0 {
		goto bm
	}
	iJ = 1
bn:
	if iJ != 0 {
		goto bo
	}
	jn = bQ
	aS = y
bp:
	rn = m.G1
	if rn == 0 {
		goto bq
	}
	bV = jn
br:
	rp = m.G1
	if bV != 0 {
		goto bs
	}
	jp = 1
bt:
	if jp != 0 {
		goto bu
	}
	aU = Q
bv:
	sg = m.G1
	if sg != 0 {
		goto bw
	}
	cW = base.B2i32(c == 0)
bx:
	sh = m.G1
	if sh == 0 {
		goto by
	}
	b2 = c
	b3 = cW
	eC = x
	bz = v
	bA = w
bz:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(d == 8) != 0 {
		goto bA
	}
	c2 = aS
bB:
	sY = m.G1
	if sY != 0 {
		goto bC
	}
	cn = base.F64_mul(bA, bz)
bD:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(d == 9) != 0 {
		goto bE
	}
	fT = aU
bF:
	tB = m.G1
	if tB == 0 {
		b8 = b2
		bl = b3
		R = fT
		S = c2
		aw = cn
		ax = bz
		ay = bA
		goto l
	}
	ah = b2
	b4 = b3
	bk = fT
	aD = c2
	G = cn
	eD = bz
	aK = bA
A:
	tC = m.G1
	if tC == 0 {
		goto bG
	}
	a7 = eD
bH:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(d == 10) != 0 {
		goto bI
	}
	b6 = b4
bJ:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(d == 11) != 0 {
		goto bK
	}
	dd = bk
bL:
	uk = m.G1
	if uk == 0 {
		goto bM
	}
	co = G
bN:
	un = m.G1
	if base.B2i32(un == 0)|base.B2i32(d == 12) != 0 {
		goto bO
	}
	dj = b6
bP:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(d == 13) != 0 {
		goto bQ
	}
	kj = aD
bR:
	b8 = ah
	bl = dj
	R = dd
	S = kj
	aw = co
	ax = a7
	ay = aK
l:
	u2 = m.G1
	if u2 == 0 {
		goto bS
	}
	aV = b8
bT:
	u3 = m.G1
	if base.B2i32(u3 == 0)|base.B2i32(d == 14) != 0 {
		goto bU
	}
	E = bl
bV:
	vL = m.G1
	if vL == 0 {
		goto bW
	}
	dr = u
bX:
	vM = m.G1
	if vM == 0 {
		goto bY
	}
	gb = dr
bZ:
	vN = m.G1
	if base.B2i32(vN == 0)|base.B2i32(d == 15) != 0 {
		goto b0
	}
b1:
	gc = gb
K:
	vP = m.G1
	if vP == 0 {
		goto b2
	}
	ds = gc
b3:
	vQ = m.G1
	if vQ == 0 {
		goto b4
	}
	ge = ds
b5:
	vR = m.G1
	if base.B2i32(vR == 0)|base.B2i32(d == 16) != 0 {
		goto b6
	}
b7:
	gf = ge
L:
	vT = m.G1
	if vT == 0 {
		goto b8
	}
	gg = gf
b9:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(d == 17) != 0 {
		goto ca
	}
cb:
	vX = m.G1
	if vX == 0 {
		au = E
		goto b
	}
	F = gg
	C = aV
	B = E
	gh = R
	kF = S
	H = aw
	I = ax
	J = ay
cc:
	vY = m.G1
	if vY == 0 {
		goto cd
	}
	dt = A
	aW = kF
	D = t
ce:
	v1 = m.G1
	if base.B2i32(v1 == 0)|base.B2i32(d == 18) != 0 {
		goto cf
	}
	b9 = dt
cg:
	ww = m.G1
	if ww == 0 {
		goto ch
	}
	dv = gh
ci:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(d == 19) != 0 {
		goto cj
	}
	dx = dv
ck:
	w3 = m.G1
	if base.B2i32(w3 == 0)|base.B2i32(d == 20) != 0 {
		goto cl
	}
	z = dx
cm:
	w6 = m.G1
	if w6 == 0 {
		goto cn
	}
	dy = b9
co:
	w8 = m.G1
	if base.B2i32(w8 == 0)|base.B2i32(d == 21) != 0 {
		goto cp
	}
	O = aW
cq:
	xD = m.G1
	if xD != 0 {
		goto cr
	}
	dA = O & 1
cs:
	xE = m.G1
	if xE == 0 {
		goto ct
	}
	dB = dA
cu:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(d == 22) != 0 {
		goto cv
	}
	gp = O
cw:
	yg = m.G1
	if yg == 0 {
		cd = dB
		aI = gp
		goto m
	}
	dG = dB
	dH = gp
cx:
	yh = m.G1
	if base.B2i32(yh == 0)|base.B2i32(d == 23) != 0 {
		goto cy
	}
	gw = dH
cz:
	yT = m.G1
	if yT == 0 {
		cd = dG
		aI = gw
		goto m
	}
	dM = dG
	dN = gw
cA:
	yU = m.G1
	if base.B2i32(yU == 0)|base.B2i32(d == 24) != 0 {
		goto cB
	}
	gD = dN
cC:
	zw = m.G1
	if zw == 0 {
		cd = dM
		aI = gD
		goto m
	}
	dQ = dM
	dR = gD
cD:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(d == 25) != 0 {
		goto cE
	}
	gE = dR
cF:
	zA = m.G1
	if zA == 0 {
		cd = dQ
		aI = gE
		goto m
	}
	cc = dQ
	bp = gE
B:
	zB = m.G1
	if base.B2i32(zB == 0)|base.B2i32(d == 26) != 0 {
		goto cG
	}
	lE = bp
cH:
	cd = cc
	aI = lE
m:
	zE = m.G1
	if zE == 0 {
		goto cI
	}
	dS = cd
cJ:
	zG = m.G1
	if base.B2i32(zG == 0)|base.B2i32(d == 27) != 0 {
		goto cK
	}
	dU = dS
cL:
	Ab = m.G1
	if base.B2i32(Ab == 0)|base.B2i32(d == 28) != 0 {
		goto cM
	}
	aX = aI
cN:
	Ae = m.G1
	if Ae == 0 {
		goto cO
	}
	gG = dU
	dV = z
cP:
	Ai = m.G1
	if base.B2i32(Ai == 0)|base.B2i32(d == 29) != 0 {
		goto cQ
	}
	lM = aX
cR:
	bq = gG
	aY = dV
	aZ = lM
C:
	Al = m.G1
	if base.B2i32(Al == 0)|base.B2i32(d == 30) != 0 {
		goto cS
	}
	ce = bq
cT:
	Ao = m.G1
	if base.B2i32(Ao == 0)|base.B2i32(d == 31) != 0 {
		goto cU
	}
	gH = aZ
cV:
	Ar = m.G1
	if Ar == 0 {
		gK = F
		gL = C
		dY = B
		lV = ce
		gM = aY
		gN = gH
		hu = H
		hv = I
		gO = D
		hw = J
		goto cW
	}
	br = F
	a0 = C
	a1 = B
	dW = ce
	a2 = aY
	cf = gH
	bB = H
	bC = I
	bs = D
	bD = J
M:
	As = m.G1
	if base.B2i32(As == 0)|base.B2i32(d == 32) != 0 {
		goto cX
	}
	cg = dW
cY:
	AX = m.G1
	if base.B2i32(AX == 0)|base.B2i32(d == 33) != 0 {
		goto cZ
	}
	gJ = cf
c0:
	A0 = m.G1
	if a2 != 0 {
		goto c1
	}
	lU = 1
c2:
	if lU == 0 {
		dZ = br
		d0 = a0
		d1 = a1
		d2 = cg
		d3 = a2
		d4 = gJ
		eI = bB
		eJ = bC
		d5 = bs
		eK = bD
		goto c3
	}
	gK = br
	gL = a0
	dY = a1
	lV = cg
	gM = a2
	gN = gJ
	hu = bB
	hv = bC
	gO = bs
	hw = bD
cW:
	A1 = m.G1
	if A1 == 0 {
		goto c4
	}
	lY = lV
c5:
	dZ = gK
	d0 = gL
	d1 = dY
	d2 = lY
	d3 = gM
	d4 = gN
	eI = hu
	eJ = hv
	d5 = gO
	eK = hw
c3:
	A2 = m.G1
	if base.B2i32(A2 == 0)|base.B2i32(d == 34) != 0 {
		goto c6
	}
	gQ = d1
c7:
	Bx = m.G1
	if Bx == 0 {
		ck = dZ
		ei = d0
		cl = gQ
		ej = d2
		ek = d3
		cm = d4
		eL = eI
		eM = eJ
		el = d5
		em = r
		eN = eK
		goto c8
	}
	aj = dZ
	ak = d0
	ch = gQ
	l9 = d2
	ma = d3
	al = d4
	an = eI
	ao = eJ
	mb = d5
	ap = eK
c9:
	By = m.G1
	if By == 0 {
		goto da
	}
	d7 = l9
	bt = ma
	ad = mb
db:
	BB = m.G1
	if base.B2i32(BB == 0)|base.B2i32(d == 35) != 0 {
		goto dc
	}
	am = r
dd:
	B6 = m.G1
	if B6 == 0 {
		goto de
	}
	d9 = ch
	bu = d7
df:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(d == 36) != 0 {
		goto dg
	}
	eb = d9
dh:
	CD = m.G1
	if base.B2i32(CD == 0)|base.B2i32(d == 37) != 0 {
		goto di
	}
	K = eb
dj:
	CG = m.G1
	if CG == 0 {
		goto dk
	}
	ec = bt
dl:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(d == 38) != 0 {
		goto dm
	}
	ci = ec
dn:
	Dd = m.G1
	if Dd == 0 {
		goto do
	}
	ee = bu
dp:
	Df = m.G1
	if base.B2i32(Df == 0)|base.B2i32(d == 39) != 0 {
		goto dq
	}
	eg = ee
dr:
	DK = m.G1
	if base.B2i32(DK == 0)|base.B2i32(d == 40) != 0 {
		goto ds
	}
	a3 = ci
dt:
	DN = m.G1
	if DN == 0 {
		goto du
	}
	eh = K
	gV = eg
dv:
	DR = m.G1
	if base.B2i32(DR == 0)|base.B2i32(d == 41) != 0 {
		goto dw
	}
	mG = a3
dx:
	cj = eh
	bv = gV
	bw = mG
D:
	DU = m.G1
	if base.B2i32(DU == 0)|base.B2i32(d == 42) != 0 {
		goto dy
	}
	mH = cj
dz:
	ck = aj
	ei = ak
	cl = mH
	ej = bv
	ek = bw
	cm = al
	eL = an
	eM = ao
	el = ad
	em = am
	eN = ap
c8:
	DX = m.G1
	if base.B2i32(DX == 0)|base.B2i32(d == 43) != 0 {
		goto dA
	}
	en = ei
dB:
	D0 = m.G1
	if base.B2i32(D0 == 0)|base.B2i32(d == 44) != 0 {
		goto dC
	}
	gW = cl
dD:
	D3 = m.G1
	if D3 == 0 {
		au = gW
		goto b
	}
	ae = ck
	L = en
	ar = gW
	U = ej
	as = ek
	V = cm
	Z = eL
	aa = eM
	W = el
	X = em
	ab = eN
c:
	D4 = m.G1
	if D4 == 0 {
		goto dE
	}
	eo = ar
	at = as
dF:
	D6 = m.G1
	if base.B2i32(D6 == 0)|base.B2i32(d == 45) != 0 {
		goto dG
	}
	N = eo
dH:
	EO = m.G1
	if EO == 0 {
		goto dI
	}
	ew = ae
dJ:
	EP = m.G1
	if EP == 0 {
		goto dK
	}
	g4 = ew
dL:
	EQ = m.G1
	if base.B2i32(EQ == 0)|base.B2i32(d == 46) != 0 {
		goto dM
	}
dN:
	g5 = g4
N:
	ES = m.G1
	if ES == 0 {
		goto dO
	}
	ex = g5
dP:
	ET = m.G1
	if ET == 0 {
		goto dQ
	}
dR:
	EU = m.G1
	if base.B2i32(EU == 0)|base.B2i32(d == 47) != 0 {
		goto dS
	}
E:
	EW = m.G1
	if EW == 0 {
		goto dT
	}
dU:
	EY = m.G1
	if base.B2i32(EY == 0)|base.B2i32(d == 48) != 0 {
		goto dV
	}
dW:
	au = N
b:
	E0 = m.G1
	if E0 == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 60
	nl = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(T)))
	nn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	no = *(*int32)(unsafe.Add(a, uint32(T)+12))
	np = *(*int32)(unsafe.Add(a, uint32(T)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(T)+20))
	Fa = *(*float64)(unsafe.Add(a, uint32(T)+24))
	nr = *(*int32)(unsafe.Add(a, uint32(T)+32))
	Fb = *(*float64)(unsafe.Add(a, uint32(T)+36))
	ns = *(*int32)(unsafe.Add(a, uint32(T)+44))
	Fc = *(*float64)(unsafe.Add(a, uint32(T)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(T)+56))
	nu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u = nm
	c = nu
	s = nn
	hM = no
	eO = np
	hN = nq
	af = Fa
	hO = nr
	v = Fb
	t = ns
	r = nt
	w = Fc
	goto aQ
a:
	E1 = m.G2
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = n
	E3 = m.G2
	E4 = m.G2
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)))
	*(*int32)(unsafe.Add(a, uint32(E3))) = E5 + 4
	E6 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(E6)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = e
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = j
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = bE
	*(*float64)(unsafe.Add(a, uint32(Y)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+44)) = k
	*(*float64)(unsafe.Add(a, uint32(Y)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = l
	E7 = m.G2
	E8 = m.G2
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	*(*int32)(unsafe.Add(a, uint32(E7))) = E9 + 60
	m.StepsLeft = b
	return 0
aR:
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny - 4
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	d = nB
	goto aS
aT:
	hP = m.G0
	hQ = hP - 16
	m.G0 = hQ
	hR = hP
	y = c & 1
	bE = hQ
	goto aU
aV:
	if y != 0 {
		eP = eO
		goto O
	}
	aM = c & 2
	if c == 0 {
		goto P
	}
	if aM != 0 {
		goto P
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)))
	hS = nE&31 - 4
	switch hS {
	case 0:
		ih = hS
		e0 = aM
		goto a0
	default:
	case 6:
		eP = aM
		goto O
	case 11:
		goto dY
	}
P:
	nF = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	hW = nF & 32
	if hW != 0 {
		eS = hW
		eT = aM
		goto Q
	}
	eQ = 0
	eR = base.B2i32(aM == eQ)
	nG = base.B2i32(eR == base.B2i32(c == eQ))
	if eR == base.B2i32(c == eQ) {
		ba = nG
		aP = eR
		P = af
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hX = *(*int32)(unsafe.Add(a, _consts[22]))
	nH = base.B2i32(aN == hX)
	if aN == hX {
		eS = nH
		eT = aN
		goto Q
	}
	hY = *(*int32)(unsafe.Add(a, _consts[23]))
	hZ = base.B2i32(aN == hY)
	if aN == hY {
		ba = hZ
		aP = aN
		P = af
		goto i
	}
	eS = hZ
	eT = aN
Q:
	eU = eS
	bF = eT
	goto aW
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hV = base.B2i32(hU != 1)
	if hU != 1 {
		ba = hV
		aP = aM
		P = af
		goto i
	}
	ae = u
	L = c
	ar = s
	U = hV
	as = aM
	V = y
	Z = af
	aa = v
	W = t
	X = r
	ab = w
	goto c
O:
	hT = base.B2i32(c != 1)
	if c != 1 {
		ba = hT
		aP = eP
		P = af
		goto i
	}
	ae = u
	L = c
	ar = s
	U = hT
	as = eP
	V = y
	Z = af
	aa = v
	W = t
	X = r
	ab = w
	goto c
aX:
	cp = 0
	nJ = m.G1
	if nJ == 2 {
		goto dZ
	}
	a9 = c
	cq = 1
	h1 = cp
	h2 = cp
	h3 = cp
d0:
	nT = m.G1
	if nT == 2 {
		goto d1
	}
	eV = cp
d2:
	n0 = m.G1
	if n0 == 0 {
		goto d3
	}
	bH = h1
	cr = h2
	cs = h3
d4:
	n2 = m.G1
	h5 = 0
	if base.B2i32(n2 == h5)|base.B2i32(eV == h5) != 0 {
		goto d5
	}
	bI = cr
d6:
	n5 = m.G1
	if n5 != 0 {
		goto d7
	}
	eW = base.B2i32(bI == 0)
d8:
	n6 = m.G1
	if n6 == 0 {
		goto d9
	}
	h7 = bI
ea:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(eV == 1) != 0 {
		goto eb
	}
	eZ = a9
ec:
	oc = m.G1
	if oc != 0 {
		goto ed
	}
	if eZ&-3 != 0 {
		goto ee
	}
	h8 = 0
ef:
	h9 = h8
eg:
	ia = h9
eh:
	od = m.G1
	if od == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	on = m.G1
	if on == 1 {
		e = u
		f = c
		g = s
		h = eU
		i = bF
		j = y
		o = af
		p = v
		k = t
		l = r
		q = w
		n = 0
		goto a
	}
	cv = ie
	goto aY
dZ:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 20
	nN = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bG)))
	nP = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	nR = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	nS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	a9 = nO
	cq = nS
	h1 = nP
	h2 = nQ
	h3 = nR
	goto d0
S:
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(of))) = id
	og = m.G2
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(og))) = oi + 4
	oj = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = a9
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cq
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ib
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = ic
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 20
	ie = 0
	goto R
d1:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 4
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	eV = nZ
	goto d2
d3:
	n1 = m.G0
	aO = n1 - 32
	m.G0 = aO
	h4 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(aO)+28)) = h4
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 303130
	bH = aO
	cr = h4
	cs = aO + 8
	goto d4
d5:
	m.StepsLeft = b - 1
	n3 = Fn10849(m, cr, a9, 140, cs)
	a = m.M
	b = m.StepsLeft
	n4 = m.G1
	if n4 == 1 {
		ib = cr
		ic = cs
		id = 0
		goto S
	}
	bI = n3
	goto d6
d7:
	eW = cs
	goto d8
d9:
	if eW != 0 {
		cu = bI
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	if eX == 0 {
		cu = eX
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(eX+8)))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if n7&15 != 1 {
		cu = ct
		goto n
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ct+8)))
	if n8 != 3690 {
		cu = ct
		goto n
	}
	if a9 == cq {
		goto ej
	}
	h6 = 0
ek:
	ia = h6
	goto eh
n:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cq
	h7 = cu
	goto ea
ej:
	h6 = 6
	goto ek
eb:
	eY = 1
	m.StepsLeft = b - 1
	oa = Fn10850(m, a9, 140, eY, bH)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == eY {
		ib = h7
		ic = eW
		id = eY
		goto S
	}
	eZ = oa
	goto ec
ed:
	h9 = eZ
	goto eg
ee:
	h8 = 6
	goto ef
ei:
	m.G0 = bH + 32
	ie = ia
	goto R
aZ:
	ig = base.B2i32(cv == 0)
	if cv == 0 {
		ba = ig
		aP = bF
		P = af
		goto i
	}
	ae = u
	L = c
	ar = s
	U = ig
	as = bF
	V = y
	Z = af
	aa = v
	W = t
	X = r
	ab = w
	goto c
a1:
	g7 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	e1 = base.F64_eq(g7, float64(0))
	if e1 != 0 {
		ae = u
		L = c
		ar = s
		U = e1
		as = e0
		V = y
		Z = g7
		aa = v
		W = t
		X = r
		ab = w
		goto c
	}
	ii = e1
	m2 = g7
	goto a2
a3:
	cw = ba
	goto a4
a5:
	if cw != 0 {
		ff = cw
		cE = aP
		goto J
	}
	e2 = base.B2i32(s == 0)
	aq = s & 2
	goto a6
a7:
	if e2 != 0 {
		goto T
	}
	if aq != 0 {
		goto T
	}
	ot = *(*int32)(unsafe.Add(a, uint32(s)))
	e3 = ot&31 - 4
	switch e3 {
	case 0:
		iE = e3
		cD = aq
		goto bc
	default:
	case 6:
		ff = e3
		cE = aq
		goto J
	case 11:
		goto el
	}
T:
	ou = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	il = ou & 32
	if il != 0 {
		e6 = il
		e7 = aq
		goto U
	}
	e4 = 0
	e5 = base.B2i32(aq == e4)
	ov = base.B2i32(e5 == base.B2i32(s == e4))
	if e5 == base.B2i32(s == e4) {
		bc = ov
		bd = e5
		av = P
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	im = *(*int32)(unsafe.Add(a, _consts[22]))
	ow = base.B2i32(aQ == im)
	if aQ == im {
		e6 = ow
		e7 = aQ
		goto U
	}
	in = *(*int32)(unsafe.Add(a, _consts[23]))
	io = base.B2i32(aQ == in)
	if aQ == in {
		bc = io
		bd = aQ
		av = P
		goto j
	}
	e6 = io
	e7 = aQ
U:
	e8 = e6
	bK = e7
	goto a8
el:
	ij = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ik = base.B2i32(ij == 1)
	if ij == 1 {
		ae = u
		L = c
		ar = s
		U = ik
		as = aq
		V = y
		Z = P
		aa = v
		W = t
		X = r
		ab = w
		goto c
	}
	bc = ik
	bd = aq
	av = P
	goto j
a9:
	cx = 0
	oy = m.G1
	if oy == 2 {
		goto em
	}
	bb = s
	cy = 1
	ip = cx
	iq = cx
	ir = cx
en:
	oI = m.G1
	if oI == 2 {
		goto eo
	}
	e9 = cx
ep:
	oP = m.G1
	if oP == 0 {
		goto eq
	}
	bM = ip
	cz = iq
	cA = ir
er:
	oR = m.G1
	it = 0
	if base.B2i32(oR == it)|base.B2i32(e9 == it) != 0 {
		goto es
	}
	bN = cz
et:
	oU = m.G1
	if oU != 0 {
		goto eu
	}
	fa = base.B2i32(bN == 0)
ev:
	oV = m.G1
	if oV == 0 {
		goto ew
	}
	iv = bN
ex:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(e9 == 1) != 0 {
		goto ey
	}
	fd = bb
ez:
	o1 = m.G1
	if o1 != 0 {
		goto eA
	}
	if fd&-3 != 0 {
		goto eB
	}
	iw = 0
eC:
	ix = iw
eD:
	iy = ix
eE:
	o2 = m.G1
	if o2 == 0 {
		goto eF
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iD = 1
	pc = m.G1
	if pc == iD {
		e = u
		f = c
		g = s
		h = e8
		i = bK
		j = y
		o = P
		p = v
		k = t
		l = r
		q = w
		n = iD
		goto a
	}
	bP = iC
	goto ba
em:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 20
	oC = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(oC)))
	oD = *(*int32)(unsafe.Add(a, uint32(bL)))
	oE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	oG = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	oH = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bb = oD
	cy = oH
	ip = oE
	iq = oF
	ir = oG
	goto en
W:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = iB
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bb
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = iA
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 20
	iC = 0
	goto V
eo:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 4
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	e9 = oO
	goto ep
eq:
	oQ = m.G0
	aR = oQ - 32
	m.G0 = aR
	is = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = is
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 303130
	bM = aR
	cz = is
	cA = aR + 8
	goto er
es:
	m.StepsLeft = b - 1
	oS = Fn10849(m, cz, bb, 140, cA)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		iz = cz
		iA = cA
		iB = 0
		goto W
	}
	bN = oS
	goto et
eu:
	fa = cA
	goto ev
ew:
	if fa != 0 {
		cC = bN
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	if fb == 0 {
		cC = fb
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(fb+8)))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if oW&15 != 1 {
		cC = cB
		goto o
	}
	oX = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	if oX != 3690 {
		cC = cB
		goto o
	}
	if bb == cy {
		goto eG
	}
	iu = 0
eH:
	iy = iu
	goto eE
o:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cy
	iv = cC
	goto ex
eG:
	iu = 6
	goto eH
ey:
	fc = 1
	m.StepsLeft = b - 1
	oZ = Fn10850(m, bb, 140, fc, bM)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == fc {
		iz = iv
		iA = fa
		iB = fc
		goto W
	}
	fd = oZ
	goto ez
eA:
	ix = fd
	goto eD
eB:
	iw = 6
	goto eC
eF:
	m.G0 = bM + 32
	iC = iy
	goto V
bb:
	if bP != 0 {
		ae = u
		L = c
		ar = s
		U = bP
		as = bK
		V = y
		Z = P
		aa = v
		W = t
		X = r
		ab = w
		goto c
	}
	bc = bP
	bd = bK
	av = P
	goto j
bd:
	g8 = *(*float64)(unsafe.Add(a, uint32(s+12)))
	fe = base.F64_ne(g8, float64(0))
	if fe != 0 {
		bc = fe
		bd = cD
		av = g8
		goto j
	}
	ae = u
	L = c
	ar = s
	U = fe
	as = cD
	V = y
	Z = g8
	aa = v
	W = t
	X = r
	ab = w
	goto c
be:
	iF = base.B2i32(s == 1)
	if s == 1 {
		ae = u
		L = c
		ar = s
		U = iF
		as = cE
		V = y
		Z = P
		aa = v
		W = t
		X = r
		ab = w
		goto c
	}
	iG = iF
	goto bf
bg:
	iH = 0
	iI = base.B2i32(s == iH)
	fg = iI
	Q = iI | base.B2i32(s&3 != iH)
	goto bh
bi:
	if Q != 0 {
		br = u
		a0 = c
		a1 = s
		dW = fg
		a2 = Q
		cf = y
		bB = av
		bC = v
		bs = t
		bD = w
		goto M
	}
	pi = *(*int32)(unsafe.Add(a, uint32(s)))
	A = pi&31 - 4
	goto bj
bk:
	switch A {
	case 0:
	default:
		br = u
		a0 = c
		a1 = s
		dW = A
		a2 = Q
		cf = y
		bB = av
		bC = v
		bs = t
		bD = w
		goto M
	case 10:
		F = u
		C = c
		B = s
		gh = Q
		kF = y
		H = av
		I = v
		J = w
		goto cc
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(s+12)))
	bQ = base.F64_ne(m3, float64(3.141592653589793))
	x = m3
	goto bl
bm:
	iJ = pk
	goto bn
bo:
	pl = m.G1
	if pl == 0 {
		goto eI
	}
	cF = bQ
eJ:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(d == 2) != 0 {
		goto eK
	}
	fk = y
eL:
	pX = m.G1
	if pX == 0 {
		bf = cF
		bg = fk
		goto p
	}
	cK = cF
	fl = fk
eM:
	pY = m.G1
	if base.B2i32(pY == 0)|base.B2i32(d == 3) != 0 {
		goto eN
	}
	fs = fl
eO:
	qA = m.G1
	if qA == 0 {
		bf = cK
		bg = fs
		goto p
	}
	cP = cK
	ft = fs
eP:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(d == 4) != 0 {
		goto eQ
	}
	fA = ft
eR:
	rd = m.G1
	if rd == 0 {
		bf = cP
		bg = fA
		goto p
	}
	cS = cP
	fB = fA
eS:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(d == 5) != 0 {
		goto eT
	}
	fC = fB
eU:
	rh = m.G1
	if rh == 0 {
		bf = cS
		bg = fC
		goto p
	}
	bT = cS
	bU = fC
F:
	ri = m.G1
	if base.B2i32(ri == 0)|base.B2i32(d == 6) != 0 {
		goto eV
	}
	jm = bU
eW:
	bf = bT
	bg = jm
p:
	rl = m.G1
	if rl == 0 {
		goto eX
	}
	jn = bf
	aS = bg
	goto bp
eI:
	if y != 0 {
		iL = bQ
		goto eY
	}
	pm = base.B2i32(c == 0)
	if c == 0 {
		bT = pm
		bU = y
		goto F
	}
	iK = c & 2
	if iK != 0 {
		bT = iK
		bU = y
		goto F
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)))
	be = pn&31 - 4
	switch be {
	case 0:
		cK = be
		fl = y
		goto eM
	default:
		bT = be
		bU = y
		goto F
	case 6:
		iL = be
	case 10:
		cS = be
		fB = y
		goto eS
	case 11:
		cP = be
		ft = y
		goto eP
	}
eY:
	cF = iL
	goto eJ
eK:
	iM = 0
	pp = m.G1
	if pp == 2 {
		goto eZ
	}
	bR = c
	iO = iM
e0:
	pw = m.G1
	if pw == 2 {
		goto e1
	}
	fh = iM
e2:
	pD = m.G1
	if pD != 0 {
		goto e3
	}
	cG = base.B2i32(bR&1 == 0)
e4:
	pE = m.G1
	if pE == 0 {
		goto e5
	}
	fi = bR
	cH = cG
e6:
	pF = m.G1
	iU = 0
	if base.B2i32(pF == iU)|base.B2i32(fh == iU) != 0 {
		goto e7
	}
	fj = fi
e8:
	pI = m.G1
	if pI == 0 {
		goto e9
	}
	cI = fj
	iV = cH
fa:
	pJ = m.G1
	if base.B2i32(pJ == 0)|base.B2i32(fh == 1) != 0 {
		goto fb
	}
	iX = cI
fc:
	pM = m.G1
	if pM == 0 {
		goto fd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	pW = m.G1
	if pW == 1 {
		e = u
		f = c
		g = cF
		h = A
		i = Q
		j = y
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 2
		goto a
	}
	fk = cJ
	goto eL
eZ:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 8
	pt = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(pt)))
	pu = *(*int32)(unsafe.Add(a, uint32(iN)))
	pv = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	bR = pu
	iO = pv
	goto e0
X:
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = i0
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR + 4
	pS = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = iY
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = iZ
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 8
	cJ = 0
	goto q
e1:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	fh = pC
	goto e2
e3:
	cG = iO
	goto e4
e5:
	if cG != 0 {
		cI = bR
		iV = cG
		goto fa
	}
	iP = 0
	iQ = bR >> 1
	iR = iP - iQ
	iS = base.B2i32(iQ == -1073741824)
	if iS != iP {
		fi = iS
		cH = iR
		goto e6
	}
	iT = 1
	cJ = iR<<(uint(iT)%32) | iT
	goto q
e7:
	m.StepsLeft = b - 1
	pG = Fn4210(m, cH)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		iY = fi
		iZ = cH
		i0 = 0
		goto X
	}
	fj = pG
	goto e8
e9:
	cJ = fj
	goto q
fb:
	m.StepsLeft = b - 1
	pK = Fn4261(m, cI)
	a = m.M
	b = m.StepsLeft
	iW = 1
	pL = m.G1
	if pL == iW {
		iY = cI
		iZ = iV
		i0 = iW
		goto X
	}
	iX = pK
	goto fc
fd:
	cJ = iX
	goto q
eN:
	fm = 0
	pZ = m.G1
	if pZ == 2 {
		goto fe
	}
	fn = c
	i2 = fm
	i3 = fm
	m4 = float64(0)
ff:
	p7 = m.G1
	if p7 == 2 {
		goto fg
	}
	fo = fm
fh:
	qe = m.G1
	if qe == 0 {
		goto fi
	}
	cM = fn
	cN = i2
	fq = i3
	g9 = m4
fj:
	qh = m.G1
	i5 = 0
	if base.B2i32(qh == i5)|base.B2i32(fo == i5) != 0 {
		goto fk
	}
	az = cM
fl:
	qk = m.G1
	if qk == 0 {
		goto fm
	}
	fr = cN
fn:
	ql = m.G1
	if ql == 0 {
		goto fo
	}
fp:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(fo == 1) != 0 {
		goto fq
	}
r:
	qp = m.G1
	if qp == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	qz = m.G1
	if qz == 1 {
		e = u
		f = c
		g = cK
		h = A
		i = Q
		j = fl
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 3
		goto a
	}
	fs = ja
	goto eO
fe:
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 - 20
	p3 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	Fd = *(*float64)(unsafe.Add(a, uint32(cL)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	fn = p4
	i2 = p5
	i3 = p6
	m4 = Fd
	goto ff
Z:
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = i9
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu + 4
	qv = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = i7
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = fq
	*(*float64)(unsafe.Add(a, uint32(cO)+12)) = g9
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy + 20
	ja = 0
	goto Y
fg:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	fo = qd
	goto fh
fi:
	qf = m.G0
	fp = qf - 16
	m.G0 = fp
	Fe = *(*float64)(unsafe.Add(a, uint32(fn+12)))
	m.StepsLeft = b - 1
	i4 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = i4
	qg = *(*int32)(unsafe.Add(a, _consts[24]))
	cM = i4
	cN = qg
	fq = fp
	g9 = Fe
	goto fj
fk:
	m.StepsLeft = b - 1
	qi = Fn5616(m, cM, cN, 4, 20)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		i7 = cM
		i8 = cN
		i9 = 0
		goto Z
	}
	az = qi
	goto fl
fm:
	*(*float64)(unsafe.Add(a, uint32(az+12))) = base.F64_neg(g9)
	fr = base.B2i32(az == 0)
	goto fn
fo:
	if fr != 0 {
		goto r
	}
	if az&3 != 0 {
		goto r
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	if qm&8 != 0 {
		goto r
	}
	goto fp
fq:
	m.StepsLeft = b - 1
	Fn10576(m, az)
	a = m.M
	b = m.StepsLeft
	i6 = 1
	qo = m.G1
	if qo == i6 {
		i7 = az
		i8 = fr
		i9 = i6
		goto Z
	}
	goto r
fr:
	m.G0 = fq + 16
	ja = az
	goto Y
eQ:
	fu = 0
	qC = m.G1
	if qC == 2 {
		goto fs
	}
	ag = c
	jb = fu
	jc = fu
ft:
	qK = m.G1
	if qK == 2 {
		goto fu
	}
	fw = fu
fv:
	qR = m.G1
	if qR == 0 {
		goto fw
	}
	fx = jb
	cQ = jc
fx:
	qU = m.G1
	je = 0
	if base.B2i32(qU == je)|base.B2i32(fw == je) != 0 {
		goto fy
	}
	fy = cQ
fz:
	qX = m.G1
	if qX == 0 {
		goto fA
	}
	cR = ag
fB:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(fw == 1) != 0 {
		goto fC
	}
	jg = cR
fD:
	q2 = m.G1
	if q2 == 0 {
		goto fE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	rc = m.G1
	if rc == 1 {
		e = u
		f = c
		g = cP
		h = A
		i = Q
		j = ft
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 4
		goto a
	}
	fA = jk
	goto eR
fs:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 12
	qG = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(fv)))
	qI = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	ag = qH
	jb = qJ
	jc = qI
	goto ft
ab:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = jj
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jh
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = ji
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 12
	jk = 0
	goto aa
fu:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	fw = qQ
	goto fv
fw:
	if ag == 0 {
		goto ac
	}
	if ag&3 != 0 {
		goto ac
	}
	bS = ag + 4
s:
	qS = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	qT = *(*int32)(unsafe.Add(a, uint32(bS)))
	fx = qT
	cQ = qS
	goto fx
ac:
	switch ag {
	case 0:
		bS = 28506500
		goto s
	default:
	case 2:
		goto fF
	case 6:
		goto fG
	}
	if ag&1 != 0 {
		goto fH
	}
	jd = 28507996
fI:
	bS = jd
	goto s
fG:
	bS = 28506496
	goto s
fF:
	bS = 28506492
	goto s
fH:
	jd = 28506428
	goto fI
fy:
	m.StepsLeft = b - 1
	qV = Fn7459(m, cQ)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		jh = ag
		ji = cQ
		jj = 0
		goto ab
	}
	fy = qV
	goto fz
fA:
	qY = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	cR = qY
	goto fB
fC:
	m.StepsLeft = b - 1
	q0 = Fn8633(m, fx, fy, cR)
	a = m.M
	b = m.StepsLeft
	jf = 1
	q1 = m.G1
	if q1 == jf {
		jh = cR
		ji = fy
		jj = jf
		goto ab
	}
	jg = q0
	goto fD
fE:
	jk = jg
	goto aa
eT:
	m.StepsLeft = b - 1
	rf = Fn4488(m, c)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == 1 {
		e = u
		f = c
		g = cS
		h = A
		i = Q
		j = fB
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 5
		goto a
	}
	fC = rf
	goto eU
eV:
	jl = 0
	m.StepsLeft = b - 1
	rj = Fn10850(m, c, 133, jl, jl)
	a = m.M
	b = m.StepsLeft
	rk = m.G1
	if rk == 1 {
		e = u
		f = c
		g = bT
		h = A
		i = Q
		j = bU
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 6
		goto a
	}
	jm = rj
	goto eW
eX:
	rm = *(*int32)(unsafe.Add(a, _consts[19]))
	b8 = c
	bl = bf
	R = rm
	S = bg
	aw = x
	ax = v
	ay = w
	goto l
bq:
	jo = base.F64_ne(x, float64(1.5707963267948966))
	if jo != 0 {
		bV = base.F64_ne(x, float64(4.71238898038469))
		goto br
	}
	ro = *(*int32)(unsafe.Add(a, _consts[19]))
	b8 = c
	bl = jo
	R = c
	S = ro
	aw = x
	ax = v
	ay = w
	goto l
bs:
	jp = rp
	goto bt
bu:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(d == 7) != 0 {
		goto fJ
	}
	fI = Q
fK:
	se = m.G1
	if se == 0 {
		goto fL
	}
	aU = fI
	goto bv
fJ:
	jq = 0
	rr = m.G1
	if rr == 2 {
		goto fM
	}
	ac = c
	js = jq
fN:
	ry = m.G1
	if ry == 2 {
		goto fO
	}
	bh = jq
fP:
	rF = m.G1
	if rF != 0 {
		goto fQ
	}
	bW = ac & 1
fR:
	rG = m.G1
	if bW|rG == 0 {
		goto fS
	}
	fD = bW
fT:
	rH = m.G1
	jv = 0
	if base.B2i32(rH == jv)|base.B2i32(bh == jv) != 0 {
		goto fU
	}
	fE = ac
fV:
	rK = m.G1
	if rK == 0 {
		goto fW
	}
	aA = fE
	jw = fD
fX:
	rL = m.G1
	if rL == 0 {
		goto fY
	}
	aT = jw
fZ:
	rN = m.G1
	if rN == 0 {
		goto f0
	}
f1:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(bh == 1) != 0 {
		goto f2
	}
	fF = aA
f3:
	rR = m.G1
	if rR == 0 {
		goto f4
	}
	cT = fF
f5:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(bh == 2) != 0 {
		goto f6
	}
	fG = cT
f7:
	rV = m.G1
	if rV == 0 {
		goto f8
	}
	cU = fG
f9:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(bh == 3) != 0 {
		goto ga
	}
	fH = cU
gb:
	rZ = m.G1
	if rZ == 0 {
		goto gc
	}
	bi = fH
	cV = aT
G:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(bh == 4) != 0 {
		goto gd
	}
	jz = bi
ge:
	r3 = m.G1
	if r3 == 0 {
		goto gf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	sd = m.G1
	if sd == 1 {
		e = u
		f = c
		g = bV
		h = A
		i = Q
		j = aS
		o = x
		p = v
		k = t
		l = r
		q = w
		n = 7
		goto a
	}
	fI = bj
	goto fK
fM:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 8
	rv = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(jr)))
	rx = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	ac = rw
	js = rx
	goto fN
k:
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = bZ
	r6 = m.G2
	r7 = m.G2
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = r8 + 4
	r9 = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = bX
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = bY
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 8
	bj = 0
	goto d
fO:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 4
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	bh = rE
	goto fP
fQ:
	bW = js
	goto fR
fS:
	if ac == 0 {
		bi = ac
		cV = bW
		goto G
	}
	if ac&2 != 0 {
		bi = ac
		cV = bW
		goto G
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ac)))
	ju = base.B2i32(jt&31 != 10)
	if jt&31 != 10 {
		aA = ac
		jw = ju
		goto fX
	}
	fD = ju
	goto fT
fU:
	m.StepsLeft = b - 1
	rI = Fn7459(m, ac)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		bX = ac
		bY = fD
		bZ = 0
		goto k
	}
	fE = rI
	goto fV
fW:
	bj = fE
	goto d
fY:
	rM = *(*int32)(unsafe.Add(a, uint32(aA)))
	aT = rM&31 - 4
	goto fZ
f0:
	switch aT {
	case 0:
	default:
		bi = aA
		cV = aT
		goto G
	case 10:
		cU = aA
		goto f9
	case 11:
		cT = aA
		goto f5
	}
	goto f1
f2:
	m.StepsLeft = b - 1
	rP = Fn7408(m, aA)
	a = m.M
	b = m.StepsLeft
	jx = 1
	rQ = m.G1
	if rQ == jx {
		bX = aA
		bY = aT
		bZ = jx
		goto k
	}
	fF = rP
	goto f3
f4:
	bj = fF
	goto d
f6:
	m.StepsLeft = b - 1
	rT = Fn8632(m, cT)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		bX = cT
		bY = aT
		bZ = 2
		goto k
	}
	fG = rT
	goto f7
f8:
	bj = fG
	goto d
ga:
	m.StepsLeft = b - 1
	rX = Fn4488(m, cU)
	a = m.M
	b = m.StepsLeft
	rY = m.G1
	if rY == 1 {
		bX = cU
		bY = aT
		bZ = 3
		goto k
	}
	fH = rX
	goto gb
gc:
	bj = fH
	goto d
gd:
	jy = 0
	m.StepsLeft = b - 1
	r1 = Fn10850(m, bi, 133, jy, jy)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		bX = bi
		bY = cV
		bZ = 4
		goto k
	}
	jz = r1
	goto ge
gf:
	bj = jz
	goto d
fL:
	sf = *(*int32)(unsafe.Add(a, _consts[19]))
	b8 = c
	bl = bV
	R = fI
	S = sf
	aw = x
	ax = v
	ay = w
	goto l
bw:
	cW = bV
	goto bx
by:
	if cW != 0 {
		ah = c
		b4 = cW
		bk = aU
		aD = aS
		G = x
		eD = v
		aK = w
		goto A
	}
	jB = c & 3
	if jB != 0 {
		ah = c
		b4 = jB
		bk = aU
		aD = aS
		G = x
		eD = v
		aK = w
		goto A
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)))
	jD = base.B2i32(jC&31 != 4)
	if jC&31 != 4 {
		ah = c
		b4 = jD
		bk = aU
		aD = aS
		G = x
		eD = v
		aK = w
		goto A
	}
	jE = c + 12
	m5 = *(*float64)(unsafe.Add(a, uint32(jE)))
	si = m.G0
	b0 = si - 16
	m.G0 = b0
	fJ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if uint32(fJ) <= 1072243195 {
		goto gg
	}
	if 2146435072 <= uint32(fJ) {
		goto gh
	}
	m.StepsLeft = b - 1
	sj = Fn12588(m, x, b0)
	a = m.M
	b = m.StepsLeft
	ey = *(*float64)(unsafe.Add(a, uint32(b0)+8))
	ez = *(*float64)(unsafe.Add(a, uint32(b0)))
	switch sj&3 - 1 {
	case 0:
		goto gi
	case 1:
		goto gj
	case 2:
		goto gk
	default:
	}
	m.StepsLeft = b - 1
	Fg = Fn12589(m, ez, ey, 1)
	a = m.M
	b = m.StepsLeft
	a4 = Fg
e:
	m.G0 = b0 + 16
	sk = m.G0
	b1 = sk - 16
	m.G0 = b1
	fK = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if uint32(fK) <= 1072243195 {
		goto gl
	}
	if 2146435072 <= uint32(fK) {
		a5 = base.F64_sub(x, x)
		goto f
	}
	m.StepsLeft = b - 1
	sl = Fn12588(m, x, b1)
	a = m.M
	b = m.StepsLeft
	eA = *(*float64)(unsafe.Add(a, uint32(b1)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(b1)))
	switch sl&3 - 1 {
	case 0:
		goto gm
	case 1:
		goto gn
	case 2:
		goto gp
	default:
	}
	m.StepsLeft = b - 1
	Fl = Fn12586(m, eB, eA)
	a = m.M
	b = m.StepsLeft
	a5 = Fl
f:
	m.G0 = b1 + 16
	b2 = jE
	b3 = jD
	eC = base.F64_mul(m5, a5)
	bz = m5
	bA = a4
	goto bz
gg:
	if uint32(fJ) < 1045430272 {
		a4 = x
		goto e
	}
	m.StepsLeft = b - 1
	Ff = Fn12589(m, x, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	a4 = Ff
	goto e
gh:
	a4 = base.F64_sub(x, x)
	goto e
gk:
	m.StepsLeft = b - 1
	Fj = Fn12586(m, ez, ey)
	a = m.M
	b = m.StepsLeft
	a4 = base.F64_neg(Fj)
	goto e
gj:
	m.StepsLeft = b - 1
	Fi = Fn12589(m, ez, ey, 1)
	a = m.M
	b = m.StepsLeft
	a4 = base.F64_neg(Fi)
	goto e
gi:
	m.StepsLeft = b - 1
	Fh = Fn12586(m, ez, ey)
	a = m.M
	b = m.StepsLeft
	a4 = Fh
	goto e
gl:
	if uint32(fK) < 1044816030 {
		a5 = float64(1)
		goto f
	}
	m.StepsLeft = b - 1
	Fk = Fn12586(m, x, float64(0))
	a = m.M
	b = m.StepsLeft
	a5 = Fk
	goto f
gp:
	m.StepsLeft = b - 1
	Fo = Fn12589(m, eB, eA, 1)
	a = m.M
	b = m.StepsLeft
	a5 = Fo
	goto f
gn:
	m.StepsLeft = b - 1
	Fn = Fn12586(m, eB, eA)
	a = m.M
	b = m.StepsLeft
	a5 = base.F64_neg(Fn)
	goto f
gm:
	m.StepsLeft = b - 1
	Fm = Fn12589(m, eB, eA, 1)
	a = m.M
	b = m.StepsLeft
	a5 = base.F64_neg(Fm)
	goto f
bA:
	cX = 0
	sn = m.G1
	if sn == 2 {
		goto gq
	}
	ha = eC
	jF = cX
	jG = cX
	jH = cX
gr:
	sv = m.G1
	if sv == 2 {
		goto gs
	}
	fL = cX
gt:
	sC = m.G1
	if sC == 0 {
		goto gu
	}
	cZ = jF
	c0 = jG
	fN = jH
gv:
	sF = m.G1
	jJ = 0
	if base.B2i32(sF == jJ)|base.B2i32(fL == jJ) != 0 {
		goto gw
	}
	aB = cZ
gx:
	sI = m.G1
	if sI == 0 {
		goto gy
	}
	fO = c0
gz:
	sJ = m.G1
	if sJ == 0 {
		goto gA
	}
gB:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(fL == 1) != 0 {
		goto gC
	}
t:
	sN = m.G1
	if sN == 0 {
		goto gD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	sX = m.G1
	if sX == 1 {
		e = u
		f = b2
		g = b3
		h = A
		i = aU
		j = aS
		o = eC
		p = bz
		k = t
		l = r
		q = bA
		n = 8
		goto a
	}
	c2 = jO
	goto bB
gq:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 20
	sr = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(sr)))
	Fp = *(*float64)(unsafe.Add(a, uint32(cY)))
	ss = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	st = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	su = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	ha = Fp
	jF = su
	jG = ss
	jH = st
	goto gr
ae:
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = jN
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS + 4
	sT = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*float64)(unsafe.Add(a, uint32(c1))) = ha
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = jL
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = jM
	*(*int32)(unsafe.Add(a, uint32(c1)+16)) = fN
	sU = m.G2
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = sW + 20
	jO = 0
	goto ad
gs:
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy - 4
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	fL = sB
	goto gt
gu:
	sD = m.G0
	fM = sD - 16
	m.G0 = fM
	m.StepsLeft = b - 1
	jI = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = jI
	sE = *(*int32)(unsafe.Add(a, _consts[24]))
	cZ = jI
	c0 = sE
	fN = fM
	goto gv
gw:
	m.StepsLeft = b - 1
	sG = Fn5616(m, cZ, c0, 4, 20)
	a = m.M
	b = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		jL = cZ
		jM = c0
		jN = 0
		goto ae
	}
	aB = sG
	goto gx
gy:
	*(*float64)(unsafe.Add(a, uint32(aB+12))) = ha
	fO = base.B2i32(aB == 0)
	goto gz
gA:
	if fO != 0 {
		goto t
	}
	if aB&3 != 0 {
		goto t
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if sK&8 != 0 {
		goto t
	}
	goto gB
gC:
	m.StepsLeft = b - 1
	Fn10576(m, aB)
	a = m.M
	b = m.StepsLeft
	jK = 1
	sM = m.G1
	if sM == jK {
		jL = aB
		jM = fO
		jN = jK
		goto ae
	}
	goto t
gD:
	m.G0 = fN + 16
	jO = aB
	goto ad
bC:
	cn = eC
	goto bD
bE:
	c3 = 0
	s0 = m.G1
	if s0 == 2 {
		goto gE
	}
	hb = cn
	jP = c3
	jQ = c3
	jR = c3
gF:
	s8 = m.G1
	if s8 == 2 {
		goto gG
	}
	fP = c3
gH:
	tf = m.G1
	if tf == 0 {
		goto gI
	}
	c5 = jP
	c6 = jQ
	fR = jR
gJ:
	ti = m.G1
	jT = 0
	if base.B2i32(ti == jT)|base.B2i32(fP == jT) != 0 {
		goto gK
	}
	aC = c5
gL:
	tl = m.G1
	if tl == 0 {
		goto gM
	}
	fS = c6
gN:
	tm = m.G1
	if tm == 0 {
		goto gO
	}
gP:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(fP == 1) != 0 {
		goto gQ
	}
u:
	tq = m.G1
	if tq == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	tA = m.G1
	if tA == 1 {
		e = u
		f = b2
		g = b3
		h = A
		i = aU
		j = c2
		o = cn
		p = bz
		k = t
		l = r
		q = bA
		n = 9
		goto a
	}
	fT = jY
	goto bF
gE:
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 - 20
	s4 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(s4)))
	Fq = *(*float64)(unsafe.Add(a, uint32(c4)))
	s5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	s6 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	s7 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	hb = Fq
	jP = s7
	jQ = s5
	jR = s6
	goto gF
ag:
	tr = m.G2
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = jX
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv + 4
	tw = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*float64)(unsafe.Add(a, uint32(c7))) = hb
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = fR
	tx = m.G2
	ty = m.G2
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = tz + 20
	jY = 0
	goto af
gG:
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb - 4
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	fP = te
	goto gH
gI:
	tg = m.G0
	fQ = tg - 16
	m.G0 = fQ
	m.StepsLeft = b - 1
	jS = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = jS
	th = *(*int32)(unsafe.Add(a, _consts[24]))
	c5 = jS
	c6 = th
	fR = fQ
	goto gJ
gK:
	m.StepsLeft = b - 1
	tj = Fn5616(m, c5, c6, 4, 20)
	a = m.M
	b = m.StepsLeft
	tk = m.G1
	if tk == 1 {
		jV = c5
		jW = c6
		jX = 0
		goto ag
	}
	aC = tj
	goto gL
gM:
	*(*float64)(unsafe.Add(a, uint32(aC+12))) = hb
	fS = base.B2i32(aC == 0)
	goto gN
gO:
	if fS != 0 {
		goto u
	}
	if aC&3 != 0 {
		goto u
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if tn&8 != 0 {
		goto u
	}
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn10576(m, aC)
	a = m.M
	b = m.StepsLeft
	jU = 1
	tp = m.G1
	if tp == jU {
		jV = aC
		jW = fS
		jX = jU
		goto ag
	}
	goto u
gR:
	m.G0 = fR + 16
	jY = aC
	goto af
bG:
	tD = m.G0
	b5 = tD - 16
	m.G0 = b5
	fU = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if uint32(fU) <= 1072243195 {
		goto gS
	}
	if 2146435072 <= uint32(fU) {
		goto gT
	}
	m.StepsLeft = b - 1
	tE = Fn12588(m, G, b5)
	a = m.M
	b = m.StepsLeft
	eE = *(*float64)(unsafe.Add(a, uint32(b5)+8))
	eF = *(*float64)(unsafe.Add(a, uint32(b5)))
	switch tE&3 - 1 {
	case 0:
		goto gU
	case 1:
		goto gV
	case 2:
		goto gW
	default:
	}
	m.StepsLeft = b - 1
	Fs = Fn12589(m, eF, eE, 1)
	a = m.M
	b = m.StepsLeft
	a6 = Fs
g:
	m.G0 = b5 + 16
	a7 = a6
	goto bH
gS:
	if uint32(fU) < 1045430272 {
		a6 = G
		goto g
	}
	m.StepsLeft = b - 1
	Fr = Fn12589(m, G, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	a6 = Fr
	goto g
gT:
	a6 = base.F64_sub(G, G)
	goto g
gW:
	m.StepsLeft = b - 1
	Fv = Fn12586(m, eF, eE)
	a = m.M
	b = m.StepsLeft
	a6 = base.F64_neg(Fv)
	goto g
gV:
	m.StepsLeft = b - 1
	Fu = Fn12589(m, eF, eE, 1)
	a = m.M
	b = m.StepsLeft
	a6 = base.F64_neg(Fu)
	goto g
gU:
	m.StepsLeft = b - 1
	Ft = Fn12586(m, eF, eE)
	a = m.M
	b = m.StepsLeft
	a6 = Ft
	goto g
bI:
	c8 = 0
	tG = m.G1
	if tG == 2 {
		goto gX
	}
	hc = a7
	jZ = c8
	j0 = c8
	j1 = c8
gY:
	tO = m.G1
	if tO == 2 {
		goto gZ
	}
	fV = c8
g0:
	tV = m.G1
	if tV == 0 {
		goto g1
	}
	da = jZ
	db = j0
	fX = j1
g2:
	tY = m.G1
	j3 = 0
	if base.B2i32(tY == j3)|base.B2i32(fV == j3) != 0 {
		goto g3
	}
	aE = da
g4:
	t1 = m.G1
	if t1 == 0 {
		goto g5
	}
	fY = db
g6:
	t2 = m.G1
	if t2 == 0 {
		goto g7
	}
g8:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(fV == 1) != 0 {
		goto g9
	}
v:
	t6 = m.G1
	if t6 == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ug = m.G1
	if ug == 1 {
		e = u
		f = ah
		g = b4
		h = A
		i = bk
		j = aD
		o = G
		p = a7
		k = t
		l = r
		q = aK
		n = 10
		goto a
	}
	b6 = j8
	goto bJ
gX:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 20
	tK = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(tK)))
	Fw = *(*float64)(unsafe.Add(a, uint32(c9)))
	tL = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	tM = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	tN = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	hc = Fw
	jZ = tN
	j0 = tL
	j1 = tM
	goto gY
ai:
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t8))) = j7
	t9 = m.G2
	ua = m.G2
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	*(*int32)(unsafe.Add(a, uint32(t9))) = ub + 4
	uc = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*float64)(unsafe.Add(a, uint32(dc))) = hc
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = j6
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = fX
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf + 20
	j8 = 0
	goto ah
gZ:
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR - 4
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	fV = tU
	goto g0
g1:
	tW = m.G0
	fW = tW - 16
	m.G0 = fW
	m.StepsLeft = b - 1
	j2 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = j2
	tX = *(*int32)(unsafe.Add(a, _consts[24]))
	da = j2
	db = tX
	fX = fW
	goto g2
g3:
	m.StepsLeft = b - 1
	tZ = Fn5616(m, da, db, 4, 20)
	a = m.M
	b = m.StepsLeft
	t0 = m.G1
	if t0 == 1 {
		j5 = da
		j6 = db
		j7 = 0
		goto ai
	}
	aE = tZ
	goto g4
g5:
	*(*float64)(unsafe.Add(a, uint32(aE+12))) = hc
	fY = base.B2i32(aE == 0)
	goto g6
g7:
	if fY != 0 {
		goto v
	}
	if aE&3 != 0 {
		goto v
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if t3&8 != 0 {
		goto v
	}
	goto g8
g9:
	m.StepsLeft = b - 1
	Fn10576(m, aE)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	t5 = m.G1
	if t5 == j4 {
		j5 = aE
		j6 = fY
		j7 = j4
		goto ai
	}
	goto v
ha:
	m.G0 = fX + 16
	j8 = aE
	goto ah
bK:
	m.StepsLeft = b - 1
	ui = Fn4498(m, ah, b6)
	a = m.M
	b = m.StepsLeft
	uj = m.G1
	if uj == 1 {
		e = u
		f = ah
		g = b6
		h = A
		i = bk
		j = aD
		o = G
		p = a7
		k = t
		l = r
		q = aK
		n = 11
		goto a
	}
	dd = ui
	goto bL
bM:
	ul = m.G0
	b7 = ul - 16
	m.G0 = b7
	fZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if uint32(fZ) <= 1072243195 {
		goto hb
	}
	if 2146435072 <= uint32(fZ) {
		a8 = base.F64_sub(G, G)
		goto h
	}
	m.StepsLeft = b - 1
	um = Fn12588(m, G, b7)
	a = m.M
	b = m.StepsLeft
	eG = *(*float64)(unsafe.Add(a, uint32(b7)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(b7)))
	switch um&3 - 1 {
	case 0:
		goto hc
	case 1:
		goto hd
	case 2:
		goto he
	default:
	}
	m.StepsLeft = b - 1
	Fy = Fn12586(m, eH, eG)
	a = m.M
	b = m.StepsLeft
	a8 = Fy
h:
	m.G0 = b7 + 16
	co = a8
	goto bN
hb:
	if uint32(fZ) < 1044816030 {
		a8 = float64(1)
		goto h
	}
	m.StepsLeft = b - 1
	Fx = Fn12586(m, G, float64(0))
	a = m.M
	b = m.StepsLeft
	a8 = Fx
	goto h
he:
	m.StepsLeft = b - 1
	FB = Fn12589(m, eH, eG, 1)
	a = m.M
	b = m.StepsLeft
	a8 = FB
	goto h
hd:
	m.StepsLeft = b - 1
	FA = Fn12586(m, eH, eG)
	a = m.M
	b = m.StepsLeft
	a8 = base.F64_neg(FA)
	goto h
hc:
	m.StepsLeft = b - 1
	Fz = Fn12589(m, eH, eG, 1)
	a = m.M
	b = m.StepsLeft
	a8 = base.F64_neg(Fz)
	goto h
bO:
	de = 0
	uo = m.G1
	if uo == 2 {
		goto hf
	}
	hd = co
	j9 = de
	ka = de
	kb = de
hg:
	uw = m.G1
	if uw == 2 {
		goto hh
	}
	f0 = de
hi:
	uD = m.G1
	if uD == 0 {
		goto hj
	}
	dg = j9
	dh = ka
	f2 = kb
hk:
	uG = m.G1
	kd = 0
	if base.B2i32(uG == kd)|base.B2i32(f0 == kd) != 0 {
		goto hl
	}
	aF = dg
hm:
	uJ = m.G1
	if uJ == 0 {
		goto hn
	}
	f3 = dh
ho:
	uK = m.G1
	if uK == 0 {
		goto hp
	}
hq:
	uM = m.G1
	if base.B2i32(uM == 0)|base.B2i32(f0 == 1) != 0 {
		goto hr
	}
w:
	uO = m.G1
	if uO == 0 {
		goto hs
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	uY = m.G1
	if uY == 1 {
		e = u
		f = ah
		g = b6
		h = A
		i = dd
		j = aD
		o = co
		p = a7
		k = t
		l = r
		q = aK
		n = 12
		goto a
	}
	dj = ki
	goto bP
hf:
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur - 20
	us = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(us)))
	FC = *(*float64)(unsafe.Add(a, uint32(df)))
	ut = *(*int32)(unsafe.Add(a, uint32(df)+12))
	uu = *(*int32)(unsafe.Add(a, uint32(df)+16))
	uv = *(*int32)(unsafe.Add(a, uint32(df)+8))
	hd = FC
	j9 = uv
	ka = ut
	kb = uu
	goto hg
ak:
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = kh
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 4
	uU = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*float64)(unsafe.Add(a, uint32(di))) = hd
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = kf
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = kg
	*(*int32)(unsafe.Add(a, uint32(di)+16)) = f2
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX + 20
	ki = 0
	goto aj
hh:
	ux = m.G2
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = uz - 4
	uA = m.G2
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	f0 = uC
	goto hi
hj:
	uE = m.G0
	f1 = uE - 16
	m.G0 = f1
	m.StepsLeft = b - 1
	kc = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = kc
	uF = *(*int32)(unsafe.Add(a, _consts[24]))
	dg = kc
	dh = uF
	f2 = f1
	goto hk
hl:
	m.StepsLeft = b - 1
	uH = Fn5616(m, dg, dh, 4, 20)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		kf = dg
		kg = dh
		kh = 0
		goto ak
	}
	aF = uH
	goto hm
hn:
	*(*float64)(unsafe.Add(a, uint32(aF+12))) = hd
	f3 = base.B2i32(aF == 0)
	goto ho
hp:
	if f3 != 0 {
		goto w
	}
	if aF&3 != 0 {
		goto w
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if uL&8 != 0 {
		goto w
	}
	goto hq
hr:
	m.StepsLeft = b - 1
	Fn10576(m, aF)
	a = m.M
	b = m.StepsLeft
	ke = 1
	uN = m.G1
	if uN == ke {
		kf = aF
		kg = f3
		kh = ke
		goto ak
	}
	goto w
hs:
	m.G0 = f2 + 16
	ki = aF
	goto aj
bQ:
	m.StepsLeft = b - 1
	u0 = Fn4498(m, ah, dj)
	a = m.M
	b = m.StepsLeft
	u1 = m.G1
	if u1 == 1 {
		e = u
		f = ah
		g = dj
		h = A
		i = dd
		j = aD
		o = co
		p = a7
		k = t
		l = r
		q = aK
		n = 13
		goto a
	}
	kj = u0
	goto bR
bS:
	kk = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = kk
	aV = kk
	goto bT
bU:
	f4 = 0
	u4 = m.G1
	if u4 == 2 {
		goto ht
	}
	f5 = aV
	dk = u
	dl = 14
	dm = 20
	kl = f4
	km = f4
hu:
	vf = m.G1
	if vf == 2 {
		goto hv
	}
	f6 = f4
hw:
	vm = m.G1
	if vm == 0 {
		goto hx
	}
	dn = f5
	do = kl
	f8 = km
hy:
	vr = m.G1
	ko = 0
	if base.B2i32(vr == ko)|base.B2i32(f6 == ko) != 0 {
		goto hz
	}
	aG = dn
hA:
	vu = m.G1
	vv = m.G1
	if vv != 0 {
		goto hB
	}
	kq = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if aG&3 != 0 {
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dp&31 != 26 {
		goto H
	}
	if dp&127002 == 53274 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dp & -131078
	ks = dp
	kt = kq
hC:
	vx = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	ku = ks
	kv = kt
	kw = base.B2i32(vx&64 == 0)
hD:
	if kw != 0 {
		goto hE
	}
	kx = 1
hF:
	if kx != 0 {
		goto hG
	}
hH:
	vA = m.G1
	if vA == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	vK = m.G1
	if vK == 1 {
		e = u
		f = aV
		g = bl
		h = A
		i = R
		j = S
		o = aw
		p = ax
		k = t
		l = r
		q = ay
		n = 14
		goto a
	}
	E = kD
	goto bV
ht:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 24
	u8 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(u8)))
	u9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	va = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	vb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	vc = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	vd = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	ve = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	f5 = u9
	dk = ve
	dl = va
	dm = vb
	kl = vc
	km = vd
	goto hu
am:
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = kC
	vD = m.G2
	vE = m.G2
	vF = *(*int32)(unsafe.Add(a, uint32(vE)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = vF + 4
	vG = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = kz
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = kB
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = f8
	vH = m.G2
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(vH))) = vJ + 24
	kD = 0
	goto al
hv:
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi - 4
	vj = m.G2
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	f6 = vl
	goto hw
hx:
	vn = m.G0
	f7 = vn - 16
	m.G0 = f7
	kn = 12
	vo = *(*int32)(unsafe.Add(a, uint32(f5+28)))
	vp = *(*int32)(unsafe.Add(a, uint32(vo+kn)))
	vq = *(*int32)(unsafe.Add(a, uint32(vp+328)))
	dn = vq
	do = f7
	f8 = f7 + kn
	goto hy
hz:
	kp = 1
	m.StepsLeft = b - 1
	vs = Fn5614(m, dn, dk, dl, kp, dm, f8)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == kp {
		kz = dn
		kA = dl
		kB = dm
		kC = 0
		goto am
	}
	aG = vs
	goto hA
hB:
	ku = dl
	kv = dm
	kw = dk
	goto hD
H:
	dq = int32(uint32(kq-12) >> 2)
	f9 = 127
	vw = base.B2i32(uint32(dq) < uint32(f9))
	if uint32(dq) < uint32(f9) {
		goto hJ
	}
	kr = f9
hK:
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = kr<<19 | 1610612736
	ks = vw
	kt = dq
	goto hC
hJ:
	kr = dq
	goto hK
hE:
	kx = vu
	goto hF
hG:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(f6 == 1) != 0 {
		goto hL
	}
hM:
	goto hH
hL:
	m.StepsLeft = b - 1
	Fn5615(m, aG)
	a = m.M
	b = m.StepsLeft
	ky = 1
	vz = m.G1
	if vz == ky {
		kz = aG
		kA = ku
		kB = kv
		kC = ky
		goto am
	}
	goto hM
hI:
	m.G0 = do + 16
	kD = aG
	goto al
bW:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = S
	dr = base.B2i32(S == 0)
	goto bX
bY:
	if dr != 0 {
		gc = dr
		goto K
	}
	ga = S & 3
	if ga != 0 {
		gc = ga
		goto K
	}
	gb = ga
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5621(m, E, S)
	a = m.M
	b = m.StepsLeft
	vO = m.G1
	if vO == 1 {
		e = gb
		f = aV
		g = E
		h = A
		i = R
		j = S
		o = aw
		p = ax
		k = t
		l = r
		q = ay
		n = 15
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(E+16))) = R
	ds = base.B2i32(R == 0)
	goto b3
b4:
	if ds != 0 {
		gf = ds
		goto L
	}
	gd = R & 3
	if gd != 0 {
		gf = gd
		goto L
	}
	ge = gd
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5621(m, E, R)
	a = m.M
	b = m.StepsLeft
	vS = m.G1
	if vS == 1 {
		e = ge
		f = aV
		g = E
		h = A
		i = R
		j = S
		o = aw
		p = ax
		k = t
		l = r
		q = ay
		n = 16
		goto a
	}
	goto b7
b8:
	if E == 0 {
		au = E
		goto b
	}
	if E&3 != 0 {
		au = E
		goto b
	}
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	kE = vU & 8
	if kE != 0 {
		au = E
		goto b
	}
	gg = kE
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn10576(m, E)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		e = gg
		f = aV
		g = E
		h = A
		i = R
		j = S
		o = aw
		p = ax
		k = t
		l = r
		q = ay
		n = 17
		goto a
	}
	goto cb
cd:
	vZ = *(*int32)(unsafe.Add(a, _consts[26]))
	kG = B + 12
	v0 = *(*int32)(unsafe.Add(a, uint32(kG)))
	dt = v0
	aW = kG
	D = vZ
	goto ce
cf:
	v2 = m.G1
	if v2 == 2 {
		goto hN
	}
	du = dt
	he = float64(0)
hO:
	v8 = m.G1
	if v8 == 2 {
		goto hP
	}
	gi = 0
hQ:
	wf = m.G1
	kI = 0
	if base.B2i32(wf == kI)|base.B2i32(gi == kI) != 0 {
		goto hR
	}
	hf = he
hS:
	wh = m.G1
	if wh == 0 {
		goto hT
	}
	hg = hf
hU:
	wi = m.G1
	if base.B2i32(wi == 0)|base.B2i32(gi == 1) != 0 {
		goto hV
	}
	kK = du
hW:
	wl = m.G1
	if wl == 0 {
		goto hX
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	wv = m.G1
	if wv == 1 {
		e = F
		f = C
		g = B
		h = dt
		i = gh
		j = aW
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 18
		goto a
	}
	b9 = kN
	goto cg
hN:
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 - 12
	v6 = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(v6)))
	v7 = *(*int32)(unsafe.Add(a, uint32(kH)))
	FD = *(*float64)(unsafe.Add(a, uint32(kH)+4))
	du = v7
	he = FD
	goto hO
ao:
	wm = m.G2
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = kL
	wo = m.G2
	wp = m.G2
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = wq + 4
	wr = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = du
	*(*float64)(unsafe.Add(a, uint32(kM)+4)) = m6
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 12
	kN = 0
	goto an
hP:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	gi = we
	goto hQ
hR:
	m.StepsLeft = b - 1
	FE = Fn7662(m, du)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == 1 {
		m6 = he
		kL = 0
		goto ao
	}
	hf = FE
	goto hS
hT:
	m.StepsLeft = b - 1
	FF = Fn12590(m, hf)
	a = m.M
	b = m.StepsLeft
	hg = FF
	goto hU
hV:
	m.StepsLeft = b - 1
	wj = Fn7558(m, hg)
	a = m.M
	b = m.StepsLeft
	kJ = 1
	wk = m.G1
	if wk == kJ {
		m6 = hg
		kL = kJ
		goto ao
	}
	kK = wj
	goto hW
hX:
	kN = kK
	goto an
ch:
	wx = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dv = wx
	goto ci
cj:
	wz = m.G1
	if wz == 2 {
		goto hY
	}
	dw = dv
	hh = float64(0)
hZ:
	wF = m.G1
	if wF == 2 {
		goto h0
	}
	gj = 0
h1:
	wM = m.G1
	kP = 0
	if base.B2i32(wM == kP)|base.B2i32(gj == kP) != 0 {
		goto h2
	}
	hi = hh
h3:
	wO = m.G1
	if wO == 0 {
		goto h4
	}
	hj = hi
h5:
	wP = m.G1
	if base.B2i32(wP == 0)|base.B2i32(gj == 1) != 0 {
		goto h6
	}
	kR = dw
h7:
	wS = m.G1
	if wS == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	w2 = m.G1
	if w2 == 1 {
		e = F
		f = C
		g = B
		h = b9
		i = dv
		j = aW
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 19
		goto a
	}
	dx = kU
	goto ck
hY:
	wA = m.G2
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wA))) = wC - 12
	wD = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(wD)))
	wE = *(*int32)(unsafe.Add(a, uint32(kO)))
	FG = *(*float64)(unsafe.Add(a, uint32(kO)+4))
	dw = wE
	hh = FG
	goto hZ
aq:
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wU))) = kS
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 4
	wY = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(wY)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = dw
	*(*float64)(unsafe.Add(a, uint32(kT)+4)) = m7
	wZ = m.G2
	w0 = m.G2
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	*(*int32)(unsafe.Add(a, uint32(wZ))) = w1 + 12
	kU = 0
	goto ap
h0:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 4
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	gj = wL
	goto h1
h2:
	m.StepsLeft = b - 1
	FH = Fn7662(m, dw)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		m7 = hh
		kS = 0
		goto aq
	}
	hi = FH
	goto h3
h4:
	m.StepsLeft = b - 1
	FI = Fn12592(m, hi)
	a = m.M
	b = m.StepsLeft
	hj = FI
	goto h5
h6:
	m.StepsLeft = b - 1
	wQ = Fn7558(m, hj)
	a = m.M
	b = m.StepsLeft
	kQ = 1
	wR = m.G1
	if wR == kQ {
		m7 = hj
		kS = kQ
		goto aq
	}
	kR = wQ
	goto h7
h8:
	kU = kR
	goto ap
cl:
	m.StepsLeft = b - 1
	w4 = Fn4498(m, b9, dx)
	a = m.M
	b = m.StepsLeft
	w5 = m.G1
	if w5 == 1 {
		e = F
		f = C
		g = B
		h = b9
		i = dx
		j = aW
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 20
		goto a
	}
	z = w4
	goto cm
cn:
	w7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	dy = w7
	goto co
cp:
	w9 = m.G1
	if w9 == 2 {
		goto h9
	}
	dz = dy
	hk = float64(0)
ia:
	xf = m.G1
	if xf == 2 {
		goto ib
	}
	gk = 0
ic:
	xm = m.G1
	kW = 0
	if base.B2i32(xm == kW)|base.B2i32(gk == kW) != 0 {
		goto id
	}
	hl = hk
ie:
	xo = m.G1
	if xo == 0 {
		goto ig
	}
	hm = hl
ih:
	xp = m.G1
	if base.B2i32(xp == 0)|base.B2i32(gk == 1) != 0 {
		goto ii
	}
	kY = dz
ij:
	xs = m.G1
	if xs == 0 {
		goto ik
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	xC = m.G1
	if xC == 1 {
		e = F
		f = C
		g = B
		h = dy
		i = z
		j = aW
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 21
		goto a
	}
	O = k1
	goto cq
h9:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 12
	xd = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(xd)))
	xe = *(*int32)(unsafe.Add(a, uint32(kV)))
	FJ = *(*float64)(unsafe.Add(a, uint32(kV)+4))
	dz = xe
	hk = FJ
	goto ia
as:
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = kZ
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 4
	xy = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = dz
	*(*float64)(unsafe.Add(a, uint32(k0)+4)) = m8
	xz = m.G2
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = xB + 12
	k1 = 0
	goto ar
ib:
	xg = m.G2
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	*(*int32)(unsafe.Add(a, uint32(xg))) = xi - 4
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	gk = xl
	goto ic
id:
	m.StepsLeft = b - 1
	FK = Fn7662(m, dz)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		m8 = hk
		kZ = 0
		goto as
	}
	hl = FK
	goto ie
ig:
	m.StepsLeft = b - 1
	FL = Fn12621(m, hl)
	a = m.M
	b = m.StepsLeft
	hm = FL
	goto ih
ii:
	m.StepsLeft = b - 1
	xq = Fn7558(m, hm)
	a = m.M
	b = m.StepsLeft
	kX = 1
	xr = m.G1
	if xr == kX {
		m8 = hm
		kZ = kX
		goto as
	}
	kY = xq
	goto ij
ik:
	k1 = kY
	goto ar
cr:
	dA = dy
	goto cs
ct:
	if dA != 0 {
		k3 = dA
		goto il
	}
	xF = base.B2i32(O == 0)
	if O == 0 {
		cc = xF
		bp = O
		goto B
	}
	k2 = O & 2
	if k2 != 0 {
		cc = k2
		bp = O
		goto B
	}
	xG = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = xG&31 - 4
	switch bo {
	case 0:
		dG = bo
		dH = O
		goto cx
	default:
		cc = bo
		bp = O
		goto B
	case 6:
		k3 = bo
	case 10:
		dQ = bo
		dR = O
		goto cD
	case 11:
		dM = bo
		dN = O
		goto cA
	}
il:
	dB = k3
	goto cu
cv:
	k4 = 0
	xI = m.G1
	if xI == 2 {
		goto im
	}
	ca = O
	k6 = k4
in:
	xP = m.G1
	if xP == 2 {
		goto io
	}
	gl = k4
ip:
	xW = m.G1
	if xW != 0 {
		goto iq
	}
	dC = base.B2i32(ca&1 == 0)
ir:
	xX = m.G1
	if xX == 0 {
		goto is
	}
	gm = ca
	dD = dC
it:
	xY = m.G1
	lc = 0
	if base.B2i32(xY == lc)|base.B2i32(gl == lc) != 0 {
		goto iu
	}
	gn = gm
iv:
	x1 = m.G1
	if x1 == 0 {
		goto iw
	}
	dE = gn
	ld = dD
ix:
	x2 = m.G1
	if base.B2i32(x2 == 0)|base.B2i32(gl == 1) != 0 {
		goto iy
	}
	lf = dE
iz:
	x5 = m.G1
	if x5 == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	yf = m.G1
	if yf == 1 {
		e = F
		f = C
		g = B
		h = dB
		i = z
		j = O
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 22
		goto a
	}
	gp = dF
	goto cw
im:
	xJ = m.G2
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xL - 8
	xM = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(xM)))
	xN = *(*int32)(unsafe.Add(a, uint32(k5)))
	xO = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	ca = xN
	k6 = xO
	goto in
at:
	x6 = m.G2
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	*(*int32)(unsafe.Add(a, uint32(x7))) = li
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 4
	yb = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lg
	*(*int32)(unsafe.Add(a, uint32(lj)+4)) = lh
	yc = m.G2
	yd = m.G2
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	*(*int32)(unsafe.Add(a, uint32(yc))) = ye + 8
	dF = 0
	goto x
io:
	xQ = m.G2
	xR = m.G2
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xS - 4
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	gl = xV
	goto ip
iq:
	dC = k6
	goto ir
is:
	if dC != 0 {
		dE = ca
		ld = dC
		goto ix
	}
	k7 = 0
	k8 = ca >> 1
	k9 = k7 - k8
	la = base.B2i32(k8 == -1073741824)
	if la != k7 {
		gm = la
		dD = k9
		goto it
	}
	lb = 1
	dF = k9<<(uint(lb)%32) | lb
	goto x
iu:
	m.StepsLeft = b - 1
	xZ = Fn4210(m, dD)
	a = m.M
	b = m.StepsLeft
	x0 = m.G1
	if x0 == 1 {
		lg = gm
		lh = dD
		li = 0
		goto at
	}
	gn = xZ
	goto iv
iw:
	dF = gn
	goto x
iy:
	m.StepsLeft = b - 1
	x3 = Fn4261(m, dE)
	a = m.M
	b = m.StepsLeft
	le = 1
	x4 = m.G1
	if x4 == le {
		lg = dE
		lh = ld
		li = le
		goto at
	}
	lf = x3
	goto iz
iA:
	dF = lf
	goto x
cy:
	gq = 0
	yi = m.G1
	if yi == 2 {
		goto iB
	}
	gr = dH
	lk = gq
	ll = gq
	m9 = float64(0)
iC:
	yq = m.G1
	if yq == 2 {
		goto iD
	}
	gs = gq
iE:
	yx = m.G1
	if yx == 0 {
		goto iF
	}
	dJ = gr
	dK = lk
	gu = ll
	hn = m9
iG:
	yA = m.G1
	ln = 0
	if base.B2i32(yA == ln)|base.B2i32(gs == ln) != 0 {
		goto iH
	}
	aH = dJ
iI:
	yD = m.G1
	if yD == 0 {
		goto iJ
	}
	gv = dK
iK:
	yE = m.G1
	if yE == 0 {
		goto iL
	}
iM:
	yG = m.G1
	if base.B2i32(yG == 0)|base.B2i32(gs == 1) != 0 {
		goto iN
	}
y:
	yI = m.G1
	if yI == 0 {
		goto iO
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	yS = m.G1
	if yS == 1 {
		e = F
		f = C
		g = B
		h = dG
		i = z
		j = dH
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 23
		goto a
	}
	gw = ls
	goto cz
iB:
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl - 20
	ym = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(ym)))
	yn = *(*int32)(unsafe.Add(a, uint32(dI)))
	FM = *(*float64)(unsafe.Add(a, uint32(dI)+12))
	yo = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	yp = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	gr = yn
	lk = yo
	ll = yp
	m9 = FM
	goto iC
av:
	yJ = m.G2
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	*(*int32)(unsafe.Add(a, uint32(yK))) = lr
	yL = m.G2
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = yN + 4
	yO = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = lp
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = gu
	*(*float64)(unsafe.Add(a, uint32(dL)+12)) = hn
	yP = m.G2
	yQ = m.G2
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yP))) = yR + 20
	ls = 0
	goto au
iD:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 4
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	gs = yw
	goto iE
iF:
	yy = m.G0
	gt = yy - 16
	m.G0 = gt
	FN = *(*float64)(unsafe.Add(a, uint32(gr+12)))
	m.StepsLeft = b - 1
	lm = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gt)+12)) = lm
	yz = *(*int32)(unsafe.Add(a, _consts[24]))
	dJ = lm
	dK = yz
	gu = gt
	hn = FN
	goto iG
iH:
	m.StepsLeft = b - 1
	yB = Fn5616(m, dJ, dK, 4, 20)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == 1 {
		lp = dJ
		lq = dK
		lr = 0
		goto av
	}
	aH = yB
	goto iI
iJ:
	*(*float64)(unsafe.Add(a, uint32(aH+12))) = base.F64_neg(hn)
	gv = base.B2i32(aH == 0)
	goto iK
iL:
	if gv != 0 {
		goto y
	}
	if aH&3 != 0 {
		goto y
	}
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if yF&8 != 0 {
		goto y
	}
	goto iM
iN:
	m.StepsLeft = b - 1
	Fn10576(m, aH)
	a = m.M
	b = m.StepsLeft
	lo = 1
	yH = m.G1
	if yH == lo {
		lp = aH
		lq = gv
		lr = lo
		goto av
	}
	goto y
iO:
	m.G0 = gu + 16
	ls = aH
	goto au
cB:
	gx = 0
	yV = m.G1
	if yV == 2 {
		goto iP
	}
	ai = dN
	lt = gx
	lu = gx
iQ:
	y3 = m.G1
	if y3 == 2 {
		goto iR
	}
	gz = gx
iS:
	za = m.G1
	if za == 0 {
		goto iT
	}
	gA = lt
	dO = lu
iU:
	zd = m.G1
	lw = 0
	if base.B2i32(zd == lw)|base.B2i32(gz == lw) != 0 {
		goto iV
	}
	gB = dO
iW:
	zg = m.G1
	if zg == 0 {
		goto iX
	}
	dP = ai
iY:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(gz == 1) != 0 {
		goto iZ
	}
	ly = dP
i0:
	zl = m.G1
	if zl == 0 {
		goto i1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	zv = m.G1
	if zv == 1 {
		e = F
		f = C
		g = B
		h = dM
		i = z
		j = dN
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 24
		goto a
	}
	gD = lC
	goto cC
iP:
	yW = m.G2
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yW))) = yY - 12
	yZ = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(yZ)))
	y0 = *(*int32)(unsafe.Add(a, uint32(gy)))
	y1 = *(*int32)(unsafe.Add(a, uint32(gy)+8))
	y2 = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	ai = y0
	lt = y2
	lu = y1
	goto iQ
ax:
	zm = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(zm)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = lB
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq + 4
	zr = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(zr)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = lz
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = lA
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 12
	lC = 0
	goto aw
iR:
	y4 = m.G2
	y5 = m.G2
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = y6 - 4
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	gz = y9
	goto iS
iT:
	if ai == 0 {
		goto ay
	}
	if ai&3 != 0 {
		goto ay
	}
	cb = ai + 4
z:
	zb = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	zc = *(*int32)(unsafe.Add(a, uint32(cb)))
	gA = zc
	dO = zb
	goto iU
ay:
	switch ai {
	case 0:
		cb = 28506500
		goto z
	default:
	case 2:
		goto i2
	case 6:
		goto i3
	}
	if ai&1 != 0 {
		goto i4
	}
	lv = 28507996
i5:
	cb = lv
	goto z
i3:
	cb = 28506496
	goto z
i2:
	cb = 28506492
	goto z
i4:
	lv = 28506428
	goto i5
iV:
	m.StepsLeft = b - 1
	ze = Fn7459(m, dO)
	a = m.M
	b = m.StepsLeft
	zf = m.G1
	if zf == 1 {
		lz = ai
		lA = dO
		lB = 0
		goto ax
	}
	gB = ze
	goto iW
iX:
	zh = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	dP = zh
	goto iY
iZ:
	m.StepsLeft = b - 1
	zj = Fn8633(m, gA, gB, dP)
	a = m.M
	b = m.StepsLeft
	lx = 1
	zk = m.G1
	if zk == lx {
		lz = dP
		lA = gB
		lB = lx
		goto ax
	}
	ly = zj
	goto i0
i1:
	lC = ly
	goto aw
cE:
	m.StepsLeft = b - 1
	zy = Fn4488(m, dR)
	a = m.M
	b = m.StepsLeft
	zz = m.G1
	if zz == 1 {
		e = F
		f = C
		g = B
		h = dQ
		i = z
		j = dR
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 25
		goto a
	}
	gE = zy
	goto cF
cG:
	lD = 0
	m.StepsLeft = b - 1
	zC = Fn10850(m, bp, 133, lD, lD)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		e = F
		f = C
		g = B
		h = cc
		i = z
		j = bp
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 26
		goto a
	}
	lE = zC
	goto cH
cI:
	zF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dS = zF
	goto cJ
cK:
	zH = m.G1
	if zH == 2 {
		goto i6
	}
	dT = dS
	ho = float64(0)
i7:
	zN = m.G1
	if zN == 2 {
		goto i8
	}
	gF = 0
i9:
	zU = m.G1
	lG = 0
	if base.B2i32(zU == lG)|base.B2i32(gF == lG) != 0 {
		goto ja
	}
	hp = ho
jb:
	zW = m.G1
	if zW == 0 {
		goto jc
	}
	hq = hp
jd:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(gF == 1) != 0 {
		goto je
	}
	lI = dT
jf:
	z0 = m.G1
	if z0 == 0 {
		goto jg
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Aa = m.G1
	if Aa == 1 {
		e = F
		f = C
		g = B
		h = dS
		i = z
		j = aI
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 27
		goto a
	}
	dU = lL
	goto cL
i6:
	zI = m.G2
	zJ = m.G2
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)))
	*(*int32)(unsafe.Add(a, uint32(zI))) = zK - 12
	zL = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(zL)))
	zM = *(*int32)(unsafe.Add(a, uint32(lF)))
	FO = *(*float64)(unsafe.Add(a, uint32(lF)+4))
	dT = zM
	ho = FO
	goto i7
aA:
	z1 = m.G2
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z2))) = lJ
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 + 4
	z6 = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = dT
	*(*float64)(unsafe.Add(a, uint32(lK)+4)) = na
	z7 = m.G2
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = z9 + 12
	lL = 0
	goto az
i8:
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ - 4
	zR = m.G2
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	gF = zT
	goto i9
ja:
	m.StepsLeft = b - 1
	FP = Fn7662(m, dT)
	a = m.M
	b = m.StepsLeft
	zV = m.G1
	if zV == 1 {
		na = ho
		lJ = 0
		goto aA
	}
	hp = FP
	goto jb
jc:
	m.StepsLeft = b - 1
	FQ = Fn12622(m, hp)
	a = m.M
	b = m.StepsLeft
	hq = FQ
	goto jd
je:
	m.StepsLeft = b - 1
	zY = Fn7558(m, hq)
	a = m.M
	b = m.StepsLeft
	lH = 1
	zZ = m.G1
	if zZ == lH {
		na = hq
		lJ = lH
		goto aA
	}
	lI = zY
	goto jf
jg:
	lL = lI
	goto az
cM:
	m.StepsLeft = b - 1
	Ac = Fn4498(m, aI, dU)
	a = m.M
	b = m.StepsLeft
	Ad = m.G1
	if Ad == 1 {
		e = F
		f = C
		g = B
		h = dU
		i = z
		j = aI
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 28
		goto a
	}
	aX = Ac
	goto cN
cO:
	if z == 0 {
		goto jh
	}
	if z&3 != 0 {
		goto ji
	}
	Af = *(*int32)(unsafe.Add(a, uint32(z)))
	if Af&31 != 14 {
		goto jj
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(z+12)))
	Ah = *(*int32)(unsafe.Add(a, uint32(z+16)))
	gG = Ag
	dV = Ah
	goto cP
jh:
	bq = z
	aY = z
	aZ = aX
	goto C
ji:
	bq = z
	aY = z
	aZ = aX
	goto C
jj:
	bq = z
	aY = z
	aZ = aX
	goto C
cQ:
	m.StepsLeft = b - 1
	Aj = Fn4490(m, dV, aX)
	a = m.M
	b = m.StepsLeft
	Ak = m.G1
	if Ak == 1 {
		e = F
		f = C
		g = B
		h = gG
		i = dV
		j = aX
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 29
		goto a
	}
	lM = Aj
	goto cR
cS:
	m.StepsLeft = b - 1
	Am = Fn4484(m, D, bq, aZ)
	a = m.M
	b = m.StepsLeft
	An = m.G1
	if An == 1 {
		e = F
		f = C
		g = B
		h = bq
		i = aY
		j = aZ
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 30
		goto a
	}
	ce = Am
	goto cT
cU:
	m.StepsLeft = b - 1
	Ap = Fn4498(m, C, ce)
	a = m.M
	b = m.StepsLeft
	Aq = m.G1
	if Aq == 1 {
		e = F
		f = C
		g = B
		h = ce
		i = aY
		j = aZ
		o = H
		p = I
		k = D
		l = r
		q = J
		n = 31
		goto a
	}
	gH = Ap
	goto cV
cX:
	At = m.G1
	if At == 2 {
		goto jk
	}
	dX = a1
	hr = float64(0)
jl:
	Az = m.G1
	if Az == 2 {
		goto jm
	}
	gI = 0
jn:
	AG = m.G1
	lO = 0
	if base.B2i32(AG == lO)|base.B2i32(gI == lO) != 0 {
		goto jo
	}
	hs = hr
jp:
	AI = m.G1
	if AI == 0 {
		goto jq
	}
	ht = hs
jr:
	AJ = m.G1
	if base.B2i32(AJ == 0)|base.B2i32(gI == 1) != 0 {
		goto js
	}
	lQ = dX
jt:
	AM = m.G1
	if AM == 0 {
		goto ju
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	AW = m.G1
	if AW == 1 {
		e = br
		f = a0
		g = a1
		h = dW
		i = a2
		j = cf
		o = bB
		p = bC
		k = bs
		l = r
		q = bD
		n = 32
		goto a
	}
	cg = lT
	goto cY
jk:
	Au = m.G2
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = Aw - 12
	Ax = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(Ax)))
	Ay = *(*int32)(unsafe.Add(a, uint32(lN)))
	FR = *(*float64)(unsafe.Add(a, uint32(lN)+4))
	dX = Ay
	hr = FR
	goto jl
aC:
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AO))) = lR
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR + 4
	AS = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(AS)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = dX
	*(*float64)(unsafe.Add(a, uint32(lS)+4)) = nb
	AT = m.G2
	AU = m.G2
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	*(*int32)(unsafe.Add(a, uint32(AT))) = AV + 12
	lT = 0
	goto aB
jm:
	AA = m.G2
	AB = m.G2
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AA))) = AC - 4
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	gI = AF
	goto jn
jo:
	m.StepsLeft = b - 1
	FS = Fn7662(m, dX)
	a = m.M
	b = m.StepsLeft
	AH = m.G1
	if AH == 1 {
		nb = hr
		lR = 0
		goto aC
	}
	hs = FS
	goto jp
jq:
	m.StepsLeft = b - 1
	FT = Fn12590(m, hs)
	a = m.M
	b = m.StepsLeft
	ht = FT
	goto jr
js:
	m.StepsLeft = b - 1
	AK = Fn7558(m, ht)
	a = m.M
	b = m.StepsLeft
	lP = 1
	AL = m.G1
	if AL == lP {
		nb = ht
		lR = lP
		goto aC
	}
	lQ = AK
	goto jt
ju:
	lT = lQ
	goto aB
cZ:
	m.StepsLeft = b - 1
	AY = Fn4498(m, a0, cg)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		e = br
		f = a0
		g = a1
		h = cg
		i = a2
		j = cf
		o = bB
		p = bC
		k = bs
		l = r
		q = bD
		n = 33
		goto a
	}
	gJ = AY
	goto c0
c1:
	lU = A0
	goto c2
c4:
	lW = *(*int32)(unsafe.Add(a, uint32(dY)))
	lX = base.B2i32(lW&31 == 14)
	if lW&31 == 14 {
		aj = gK
		ak = gL
		ch = dY
		l9 = lX
		ma = gM
		al = gN
		an = hu
		ao = hv
		mb = gO
		ap = hw
		goto c9
	}
	lY = lX
	goto c5
c6:
	A3 = m.G1
	if A3 == 2 {
		goto jv
	}
	d6 = d1
	hx = float64(0)
jw:
	A9 = m.G1
	if A9 == 2 {
		goto jx
	}
	gP = 0
jy:
	Bg = m.G1
	l3 = 0
	if base.B2i32(Bg == l3)|base.B2i32(gP == l3) != 0 {
		goto jz
	}
	hy = hx
jA:
	Bi = m.G1
	if Bi == 0 {
		goto jB
	}
	hz = hy
jC:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(gP == 1) != 0 {
		goto jD
	}
	l5 = d6
jE:
	Bm = m.G1
	if Bm == 0 {
		goto jF
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Bw = m.G1
	if Bw == 1 {
		e = dZ
		f = d0
		g = d1
		h = d2
		i = d3
		j = d4
		o = eI
		p = eJ
		k = d5
		l = r
		q = eK
		n = 34
		goto a
	}
	gQ = l8
	goto c7
jv:
	A4 = m.G2
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A4))) = A6 - 12
	A7 = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(A7)))
	A8 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	FU = *(*float64)(unsafe.Add(a, uint32(lZ)+4))
	d6 = A8
	hx = FU
	goto jw
aE:
	Bn = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	*(*int32)(unsafe.Add(a, uint32(Bo))) = l6
	Bp = m.G2
	Bq = m.G2
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = Br + 4
	Bs = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(Bs)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = d6
	*(*float64)(unsafe.Add(a, uint32(l7)+4)) = nc
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv + 12
	l8 = 0
	goto aD
jx:
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc - 4
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)))
	gP = Bf
	goto jy
jz:
	m.StepsLeft = b - 1
	FV = Fn7662(m, d6)
	a = m.M
	b = m.StepsLeft
	Bh = m.G1
	if Bh == 1 {
		nc = hx
		l6 = 0
		goto aE
	}
	hy = FV
	goto jA
jB:
	m.StepsLeft = b - 1
	FW = Fn12621(m, hy)
	a = m.M
	b = m.StepsLeft
	hz = FW
	goto jC
jD:
	m.StepsLeft = b - 1
	Bk = Fn7558(m, hz)
	a = m.M
	b = m.StepsLeft
	l4 = 1
	Bl = m.G1
	if Bl == l4 {
		nc = hz
		l6 = l4
		goto aE
	}
	l5 = Bk
	goto jE
jF:
	l8 = l5
	goto aD
da:
	Bz = *(*int32)(unsafe.Add(a, _consts[26]))
	mc = ch + 12
	BA = *(*int32)(unsafe.Add(a, uint32(mc)))
	d7 = BA
	bt = mc
	ad = Bz
	goto db
dc:
	BC = m.G1
	if BC == 2 {
		goto jG
	}
	d8 = d7
	hA = float64(0)
jH:
	BI = m.G1
	if BI == 2 {
		goto jI
	}
	gR = 0
jJ:
	BP = m.G1
	me = 0
	if base.B2i32(BP == me)|base.B2i32(gR == me) != 0 {
		goto jK
	}
	hB = hA
jL:
	BR = m.G1
	if BR == 0 {
		goto jM
	}
	hC = hB
jN:
	BS = m.G1
	if base.B2i32(BS == 0)|base.B2i32(gR == 1) != 0 {
		goto jO
	}
	mg = d8
jP:
	BV = m.G1
	if BV == 0 {
		goto jQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	B5 = m.G1
	if B5 == 1 {
		e = aj
		f = ak
		g = ch
		h = d7
		i = bt
		j = al
		o = an
		p = ao
		k = ad
		l = r
		q = ap
		n = 35
		goto a
	}
	am = mj
	goto dd
jG:
	BD = m.G2
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	*(*int32)(unsafe.Add(a, uint32(BD))) = BF - 12
	BG = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(BG)))
	BH = *(*int32)(unsafe.Add(a, uint32(md)))
	FX = *(*float64)(unsafe.Add(a, uint32(md)+4))
	d8 = BH
	hA = FX
	goto jH
aG:
	BW = m.G2
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	*(*int32)(unsafe.Add(a, uint32(BX))) = mh
	BY = m.G2
	BZ = m.G2
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	*(*int32)(unsafe.Add(a, uint32(BY))) = B0 + 4
	B1 = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = d8
	*(*float64)(unsafe.Add(a, uint32(mi)+4)) = nd
	B2 = m.G2
	B3 = m.G2
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = B4 + 12
	mj = 0
	goto aF
jI:
	BJ = m.G2
	BK = m.G2
	BL = *(*int32)(unsafe.Add(a, uint32(BK)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = BL - 4
	BM = m.G2
	BN = *(*int32)(unsafe.Add(a, uint32(BM)))
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	gR = BO
	goto jJ
jK:
	m.StepsLeft = b - 1
	FY = Fn7662(m, d8)
	a = m.M
	b = m.StepsLeft
	BQ = m.G1
	if BQ == 1 {
		nd = hA
		mh = 0
		goto aG
	}
	hB = FY
	goto jL
jM:
	m.StepsLeft = b - 1
	FZ = Fn12621(m, hB)
	a = m.M
	b = m.StepsLeft
	hC = FZ
	goto jN
jO:
	m.StepsLeft = b - 1
	BT = Fn7558(m, hC)
	a = m.M
	b = m.StepsLeft
	mf = 1
	BU = m.G1
	if BU == mf {
		nd = hC
		mh = mf
		goto aG
	}
	mg = BT
	goto jP
jQ:
	mj = mg
	goto aF
de:
	mk = ch + 16
	B7 = *(*int32)(unsafe.Add(a, uint32(mk)))
	d9 = B7
	bu = mk
	goto df
dg:
	B9 = m.G1
	if B9 == 2 {
		goto jR
	}
	ea = d9
	hD = float64(0)
jS:
	Cf = m.G1
	if Cf == 2 {
		goto jT
	}
	gS = 0
jU:
	Cm = m.G1
	mm = 0
	if base.B2i32(Cm == mm)|base.B2i32(gS == mm) != 0 {
		goto jV
	}
	hE = hD
jW:
	Co = m.G1
	if Co == 0 {
		goto jX
	}
	hF = hE
jY:
	Cp = m.G1
	if base.B2i32(Cp == 0)|base.B2i32(gS == 1) != 0 {
		goto jZ
	}
	mo = ea
j0:
	Cs = m.G1
	if Cs == 0 {
		goto j1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	CC = m.G1
	if CC == 1 {
		e = aj
		f = ak
		g = d9
		h = bu
		i = bt
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 36
		goto a
	}
	eb = mr
	goto dh
jR:
	Ca = m.G2
	Cb = m.G2
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = Cc - 12
	Cd = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Ce = *(*int32)(unsafe.Add(a, uint32(ml)))
	F0 = *(*float64)(unsafe.Add(a, uint32(ml)+4))
	ea = Ce
	hD = F0
	goto jS
aI:
	Ct = m.G2
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)))
	*(*int32)(unsafe.Add(a, uint32(Cu))) = mp
	Cv = m.G2
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cv))) = Cx + 4
	Cy = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(Cy)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ea
	*(*float64)(unsafe.Add(a, uint32(mq)+4)) = ne
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB + 12
	mr = 0
	goto aH
jT:
	Cg = m.G2
	Ch = m.G2
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)))
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Ci - 4
	Cj = m.G2
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	gS = Cl
	goto jU
jV:
	m.StepsLeft = b - 1
	F1 = Fn7662(m, ea)
	a = m.M
	b = m.StepsLeft
	Cn = m.G1
	if Cn == 1 {
		ne = hD
		mp = 0
		goto aI
	}
	hE = F1
	goto jW
jX:
	m.StepsLeft = b - 1
	F2 = Fn12592(m, hE)
	a = m.M
	b = m.StepsLeft
	hF = F2
	goto jY
jZ:
	m.StepsLeft = b - 1
	Cq = Fn7558(m, hF)
	a = m.M
	b = m.StepsLeft
	mn = 1
	Cr = m.G1
	if Cr == mn {
		ne = hF
		mp = mn
		goto aI
	}
	mo = Cq
	goto j0
j1:
	mr = mo
	goto aH
di:
	m.StepsLeft = b - 1
	CE = Fn4498(m, am, eb)
	a = m.M
	b = m.StepsLeft
	CF = m.G1
	if CF == 1 {
		e = aj
		f = ak
		g = eb
		h = bu
		i = bt
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 37
		goto a
	}
	K = CE
	goto dj
dk:
	CH = *(*int32)(unsafe.Add(a, uint32(bt)))
	ec = CH
	goto dl
dm:
	CJ = m.G1
	if CJ == 2 {
		goto j2
	}
	ed = ec
	hG = float64(0)
j3:
	CP = m.G1
	if CP == 2 {
		goto j4
	}
	gT = 0
j5:
	CW = m.G1
	mt = 0
	if base.B2i32(CW == mt)|base.B2i32(gT == mt) != 0 {
		goto j6
	}
	hH = hG
j7:
	CY = m.G1
	if CY == 0 {
		goto j8
	}
	hI = hH
j9:
	CZ = m.G1
	if base.B2i32(CZ == 0)|base.B2i32(gT == 1) != 0 {
		goto ka
	}
	mv = ed
kb:
	C2 = m.G1
	if C2 == 0 {
		goto kc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Dc = m.G1
	if Dc == 1 {
		e = aj
		f = ak
		g = K
		h = bu
		i = ec
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 38
		goto a
	}
	ci = my
	goto dn
j2:
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM - 12
	CN = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(CN)))
	CO = *(*int32)(unsafe.Add(a, uint32(ms)))
	F3 = *(*float64)(unsafe.Add(a, uint32(ms)+4))
	ed = CO
	hG = F3
	goto j3
aK:
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = mw
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 + 4
	C8 = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = ed
	*(*float64)(unsafe.Add(a, uint32(mx)+4)) = nf
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 12
	my = 0
	goto aJ
j4:
	CQ = m.G2
	CR = m.G2
	CS = *(*int32)(unsafe.Add(a, uint32(CR)))
	*(*int32)(unsafe.Add(a, uint32(CQ))) = CS - 4
	CT = m.G2
	CU = *(*int32)(unsafe.Add(a, uint32(CT)))
	CV = *(*int32)(unsafe.Add(a, uint32(CU)))
	gT = CV
	goto j5
j6:
	m.StepsLeft = b - 1
	F4 = Fn7662(m, ed)
	a = m.M
	b = m.StepsLeft
	CX = m.G1
	if CX == 1 {
		nf = hG
		mw = 0
		goto aK
	}
	hH = F4
	goto j7
j8:
	m.StepsLeft = b - 1
	F5 = Fn12590(m, hH)
	a = m.M
	b = m.StepsLeft
	hI = F5
	goto j9
ka:
	m.StepsLeft = b - 1
	C0 = Fn7558(m, hI)
	a = m.M
	b = m.StepsLeft
	mu = 1
	C1 = m.G1
	if C1 == mu {
		nf = hI
		mw = mu
		goto aK
	}
	mv = C0
	goto kb
kc:
	my = mv
	goto aJ
do:
	De = *(*int32)(unsafe.Add(a, uint32(bu)))
	ee = De
	goto dp
dq:
	Dg = m.G1
	if Dg == 2 {
		goto kd
	}
	ef = ee
	hJ = float64(0)
ke:
	Dm = m.G1
	if Dm == 2 {
		goto kf
	}
	gU = 0
kg:
	Dt = m.G1
	mA = 0
	if base.B2i32(Dt == mA)|base.B2i32(gU == mA) != 0 {
		goto kh
	}
	hK = hJ
ki:
	Dv = m.G1
	if Dv == 0 {
		goto kj
	}
	hL = hK
kk:
	Dw = m.G1
	if base.B2i32(Dw == 0)|base.B2i32(gU == 1) != 0 {
		goto kl
	}
	mC = ef
km:
	Dz = m.G1
	if Dz == 0 {
		goto kn
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	DJ = m.G1
	if DJ == 1 {
		e = aj
		f = ak
		g = K
		h = ee
		i = ci
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 39
		goto a
	}
	eg = mF
	goto dr
kd:
	Dh = m.G2
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Dj - 12
	Dk = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(Dk)))
	Dl = *(*int32)(unsafe.Add(a, uint32(mz)))
	F6 = *(*float64)(unsafe.Add(a, uint32(mz)+4))
	ef = Dl
	hJ = F6
	goto ke
aM:
	DA = m.G2
	DB = *(*int32)(unsafe.Add(a, uint32(DA)))
	*(*int32)(unsafe.Add(a, uint32(DB))) = mD
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE + 4
	DF = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(DF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = ef
	*(*float64)(unsafe.Add(a, uint32(mE)+4)) = ng
	DG = m.G2
	DH = m.G2
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	*(*int32)(unsafe.Add(a, uint32(DG))) = DI + 12
	mF = 0
	goto aL
kf:
	Dn = m.G2
	Do = m.G2
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	*(*int32)(unsafe.Add(a, uint32(Dn))) = Dp - 4
	Dq = m.G2
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	Ds = *(*int32)(unsafe.Add(a, uint32(Dr)))
	gU = Ds
	goto kg
kh:
	m.StepsLeft = b - 1
	F7 = Fn7662(m, ef)
	a = m.M
	b = m.StepsLeft
	Du = m.G1
	if Du == 1 {
		ng = hJ
		mD = 0
		goto aM
	}
	hK = F7
	goto ki
kj:
	m.StepsLeft = b - 1
	F8 = Fn12622(m, hK)
	a = m.M
	b = m.StepsLeft
	hL = F8
	goto kk
kl:
	m.StepsLeft = b - 1
	Dx = Fn7558(m, hL)
	a = m.M
	b = m.StepsLeft
	mB = 1
	Dy = m.G1
	if Dy == mB {
		ng = hL
		mD = mB
		goto aM
	}
	mC = Dx
	goto km
kn:
	mF = mC
	goto aL
ds:
	m.StepsLeft = b - 1
	DL = Fn4498(m, ci, eg)
	a = m.M
	b = m.StepsLeft
	DM = m.G1
	if DM == 1 {
		e = aj
		f = ak
		g = K
		h = eg
		i = ci
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 40
		goto a
	}
	a3 = DL
	goto dt
du:
	if K == 0 {
		goto ko
	}
	if K&3 != 0 {
		goto kp
	}
	DO = *(*int32)(unsafe.Add(a, uint32(K)))
	if DO&31 != 14 {
		goto kq
	}
	DP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	DQ = *(*int32)(unsafe.Add(a, uint32(K+16)))
	eh = DQ
	gV = DP
	goto dv
ko:
	cj = K
	bv = K
	bw = a3
	goto D
kp:
	cj = K
	bv = K
	bw = a3
	goto D
kq:
	cj = K
	bv = K
	bw = a3
	goto D
dw:
	m.StepsLeft = b - 1
	DS = Fn4490(m, eh, a3)
	a = m.M
	b = m.StepsLeft
	DT = m.G1
	if DT == 1 {
		e = aj
		f = ak
		g = eh
		h = gV
		i = a3
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 41
		goto a
	}
	mG = DS
	goto dx
dy:
	m.StepsLeft = b - 1
	DV = Fn4484(m, ad, bv, bw)
	a = m.M
	b = m.StepsLeft
	DW = m.G1
	if DW == 1 {
		e = aj
		f = ak
		g = cj
		h = bv
		i = bw
		j = al
		o = an
		p = ao
		k = ad
		l = am
		q = ap
		n = 42
		goto a
	}
	mH = DV
	goto dz
dA:
	m.StepsLeft = b - 1
	DY = Fn4498(m, ei, cl)
	a = m.M
	b = m.StepsLeft
	DZ = m.G1
	if DZ == 1 {
		e = ck
		f = ei
		g = cl
		h = ej
		i = ek
		j = cm
		o = eL
		p = eM
		k = el
		l = em
		q = eN
		n = 43
		goto a
	}
	en = DY
	goto dB
dC:
	m.StepsLeft = b - 1
	D1 = Fn4484(m, ck, cm, en)
	a = m.M
	b = m.StepsLeft
	D2 = m.G1
	if D2 == 1 {
		e = ck
		f = en
		g = cl
		h = ej
		i = ek
		j = cm
		o = eL
		p = eM
		k = el
		l = em
		q = eN
		n = 44
		goto a
	}
	gW = D1
	goto dD
dE:
	D5 = *(*int32)(unsafe.Add(a, _consts[19]))
	mI = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = mI
	eo = mI
	at = D5
	goto dF
dG:
	gX = 0
	D7 = m.G1
	if D7 == 2 {
		goto kr
	}
	gY = eo
	ep = ae
	eq = 14
	er = 20
	mJ = gX
	mK = gX
ks:
	Ei = m.G1
	if Ei == 2 {
		goto kt
	}
	gZ = gX
ku:
	Ep = m.G1
	if Ep == 0 {
		goto kv
	}
	es = gY
	et = mJ
	g1 = mK
kw:
	Eu = m.G1
	mM = 0
	if base.B2i32(Eu == mM)|base.B2i32(gZ == mM) != 0 {
		goto kx
	}
	aJ = es
ky:
	Ex = m.G1
	Ey = m.G1
	if Ey != 0 {
		goto kz
	}
	mO = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if aJ&3 != 0 {
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eu&31 != 26 {
		goto I
	}
	if eu&127002 == 53274 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu & -131078
	mQ = eu
	mR = mO
kA:
	EA = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	mS = mQ
	mT = mR
	mU = base.B2i32(EA&64 == 0)
kB:
	if mU != 0 {
		goto kC
	}
	mV = 1
kD:
	if mV != 0 {
		goto kE
	}
kF:
	ED = m.G1
	if ED == 0 {
		goto kG
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	EN = m.G1
	if EN == 1 {
		e = ae
		f = L
		g = eo
		h = U
		i = at
		j = V
		o = Z
		p = aa
		k = W
		l = X
		q = ab
		n = 45
		goto a
	}
	N = m1
	goto dH
kr:
	D8 = m.G2
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(D8))) = Ea - 24
	Eb = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ec = *(*int32)(unsafe.Add(a, uint32(bx)))
	Ed = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	Ee = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Ef = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	Eg = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	Eh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gY = Ec
	ep = Eh
	eq = Ed
	er = Ee
	mJ = Ef
	mK = Eg
	goto ks
aO:
	EE = m.G2
	EF = *(*int32)(unsafe.Add(a, uint32(EE)))
	*(*int32)(unsafe.Add(a, uint32(EF))) = m0
	EG = m.G2
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(EG))) = EI + 4
	EJ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(EJ)))
	*(*int32)(unsafe.Add(a, uint32(by))) = mX
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = mY
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = mZ
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = et
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = g1
	EK = m.G2
	EL = m.G2
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	*(*int32)(unsafe.Add(a, uint32(EK))) = EM + 24
	m1 = 0
	goto aN
kt:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	gZ = Eo
	goto ku
kv:
	Eq = m.G0
	g0 = Eq - 16
	m.G0 = g0
	mL = 12
	Er = *(*int32)(unsafe.Add(a, uint32(gY+28)))
	Es = *(*int32)(unsafe.Add(a, uint32(Er+mL)))
	Et = *(*int32)(unsafe.Add(a, uint32(Es+328)))
	es = Et
	et = g0
	g1 = g0 + mL
	goto kw
kx:
	mN = 1
	m.StepsLeft = b - 1
	Ev = Fn5614(m, es, ep, eq, mN, er, g1)
	a = m.M
	b = m.StepsLeft
	Ew = m.G1
	if Ew == mN {
		mX = es
		mY = eq
		mZ = er
		m0 = 0
		goto aO
	}
	aJ = Ev
	goto ky
kz:
	mS = eq
	mT = er
	mU = ep
	goto kB
I:
	ev = int32(uint32(mO-12) >> 2)
	g2 = 127
	Ez = base.B2i32(uint32(ev) < uint32(g2))
	if uint32(ev) < uint32(g2) {
		goto kH
	}
	mP = g2
kI:
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = mP<<19 | 1610612736
	mQ = Ez
	mR = ev
	goto kA
kH:
	mP = ev
	goto kI
kC:
	mV = Ex
	goto kD
kE:
	EB = m.G1
	if base.B2i32(EB == 0)|base.B2i32(gZ == 1) != 0 {
		goto kJ
	}
kK:
	goto kF
kJ:
	m.StepsLeft = b - 1
	Fn5615(m, aJ)
	a = m.M
	b = m.StepsLeft
	mW = 1
	EC = m.G1
	if EC == mW {
		mX = aJ
		mY = mS
		mZ = mT
		m0 = mW
		goto aO
	}
	goto kK
kG:
	m.G0 = et + 16
	m1 = aJ
	goto aN
dI:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = L
	ew = base.B2i32(L == 0)
	goto dJ
dK:
	if ew != 0 {
		g5 = ew
		goto N
	}
	g3 = L & 3
	if g3 != 0 {
		g5 = g3
		goto N
	}
	g4 = g3
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn5621(m, N, L)
	a = m.M
	b = m.StepsLeft
	ER = m.G1
	if ER == 1 {
		e = g4
		f = L
		g = N
		h = U
		i = at
		j = V
		o = Z
		p = aa
		k = W
		l = X
		q = ab
		n = 46
		goto a
	}
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(N+16))) = at
	ex = base.B2i32(at == 0)
	goto dP
dQ:
	if ex != 0 {
		goto E
	}
	if at&3 != 0 {
		goto E
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn5621(m, N, at)
	a = m.M
	b = m.StepsLeft
	EV = m.G1
	if EV == 1 {
		e = ex
		f = L
		g = N
		h = U
		i = at
		j = V
		o = Z
		p = aa
		k = W
		l = X
		q = ab
		n = 47
		goto a
	}
	goto E
dT:
	if N == 0 {
		au = N
		goto b
	}
	if N&3 != 0 {
		au = N
		goto b
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if EX&8 != 0 {
		au = N
		goto b
	}
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn10576(m, N)
	a = m.M
	b = m.StepsLeft
	EZ = m.G1
	if EZ == 1 {
		e = ex
		f = L
		g = N
		h = U
		i = at
		j = V
		o = Z
		p = aa
		k = W
		l = X
		q = ab
		n = 48
		goto a
	}
	goto dW
dX:
	m.G0 = bE + 16
	m.StepsLeft = b
	return au
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, k0, k1, k2, k3, k4, ah, k5, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, as, F, A, gq, a8, a9, ba, aQ, bb, gr, lf, lg, lh, li, lj int32
	var lk, ll, h, lm, ln, gs, aR, aC, lo, lp, gt, dF, dG, bc, cx, I int32
	var lq, bL, gu, dH, dI, dJ, lr, gv, ls, lt, gw, gx, lu, dK, gy, lv int32
	var gz, lw, aD, dL, aa, ab, lx, cy, dM, dN, ly, gA, lz, lA, gB, lB int32
	var lC, gC, lD, L, lE, cz, dO, dP, lF, lG, lH, gD, lI, lJ, gE, bd int32
	var lK, cA, lL, gF, gG, lM, dQ, be, bf, lN, gH, lO, lP, cB, lQ, gI int32
	var lR, lS, ax, lT, bM, lU, lV, gJ, lW, lX, cC, lY, gK, gL, lZ, gM int32
	var gN, cD, l3, gO, l4, l5, cE, l6, gP, cF, l7, gQ, bg, dR, l8, gR int32
	var cG, ag, l9, ma, mb, mc, gS, ae, md, gT, bN, me, gU, mf, dS, mg int32
	var mh, mi, mj, mk, gV, ml, mm, cH, gW, mn, mo, mp, mq, mr, ms, mt int32
	var gX, mu, mv, dT, mw, gY, mx, my, gZ, mz, mA, mB, mC, mD, mE, mF int32
	var g0, mG, mH, mI, g1, mJ, dU, mK, ai, mL, mM, g2, dV, dW, aJ, cI int32
	var aq, mN, bO, g3, dX, dY, dZ, mO, mP, mQ, g4, g5, mR, g6, mS, g7 int32
	var mT, au, d0, at, mU, bP, mV, g8, d1, d2, d3, mW, mX, mY, g9, ha int32
	var mZ, m0, hb, m1, d4, aE, m2, cJ, d5, d6, m3, m4, m5, hc, m6, m7 int32
	var hd, m8, J, m9, cK, d7, d8, na, nb, nc, he, nd, ne, hf, nf, cL int32
	var bh, ng, cM, nh, ni, d9, ea, eb, ay, az, nj, hg, nk, nl, nm, nn int32
	var no, hh, np, nq, cN, hi, nr, ns, nt, nu, nv, nw, nx, hj, ny, nz int32
	var ec, nA, hk, nB, nC, hl, nD, nE, nF, nG, nH, nI, nJ, hm, nK, nL int32
	var nM, hn, nN, aA, cO, ed, bi, ee, aK, ef, eg, eh, ei, ej, nO, nP int32
	var nQ, ho, nR, ek, cP, cQ, hp, hq, hr, hs, ht, hu, bj, hv, bQ, aL int32
	var aF, nS, nT, cR, nU, hw, hx, nV, el, nW, nX, nY, nZ, n0, em, n1 int32
	var n2, n3, bR, hy, hz, n4, n5, n6, n7, n8, n9, oa, hA, ob, hB, oc int32
	var cS, cT, od, hC, en, oe, of, aS, og, eo, hD, oh, hE, hF, oi, oj int32
	var ok, ol, om, on, ep, oo, op, oq, hG, or, hH, hI, hJ, os, hK, eq int32
	var bk, bS, ot, ou, ov, er, ow, ox, oy, cU, oz, es, cV, hL, et, eu int32
	var oA, bT, hM, bl, aG, aT, cW, aU, ao, oB, oC, oD, ev, hN, cX, aB int32
	var af, bm, oE, hO, hP, hQ, cY, hR, cZ, av, ew, oF, hS, oG, oH, oI int32
	var oJ, oK, hT, oL, oM, c0, hU, oN, oO, oP, oQ, oR, oS, oT, hV, oU int32
	var oV, ex, oW, hW, oX, oY, hX, oZ, o0, o1, o2, o3, o4, o5, hY, o6 int32
	var o7, o8, hZ, o9, aV, pa, pb, ey, h0, h1, bn, aW, bo, bp, c1, pc int32
	var pd, pe, pf, h2, h3, h4, h5, ez, eA, eB, eC, pg, h6, h7, aH, eD int32
	var bq, bU, c2, ph, h8, h9, ia, c3, ib, c4, aw, eE, pi, ic, pj, pk int32
	var pl, pm, pn, id, po, pp, c5, ie, pq, pr, ps, pt, pu, pv, pw, ig int32
	var px, py, eF, pz, ih, pA, pB, ii, pC, pD, pE, pF, pG, pH, pI, ij int32
	var pJ, pK, pL, ik, pM, aX, pN, pO, eG, il, im, br, aY, bs, bt, c6 int32
	var pP, pQ, pR, pS, in, io, ip, iq, eH, eI, eJ, eK, pT, ap, C, bV int32
	var aj, ad, D, G, E, H, pU, eL, pV, ir, pW, is, pX, pY, it, iu int32
	var iv, eM, ar, pZ, iw, p0, p1, p2, p3, p4, eN, p5, p6, ak, ix, p7 int32
	var p8, p9, qa, qb, qc, qd, bu, qe, eO, qf, qg, iy, iz, eP, qh, iA int32
	var qi, qj, iB, qk, ql, bv, qm, qn, iC, qo, qp, qq, qr, qs, qt, qu int32
	var qv, qw, iD, qx, qy, iE, qz, bW, bX, qA, qB, qC, qD, qE, qF, eQ int32
	var qG, qH, qI, qJ, qK, iF, qL, qM, qN, qO, qP, eR, qQ, qR, al, iG int32
	var qS, qT, qU, qV, qW, qX, qY, bw, qZ, eS, q0, q1, iH, iI, eT, q2 int32
	var iJ, q3, q4, iK, q5, q6, bx, q7, q8, iL, q9, ra, rb, rc, rd, re int32
	var rf, rg, rh, iM, ri, rj, iN, rk, bY, bZ, rl, rm, rn, ro, rp, rq int32
	var eU, rr, rs, rt, ru, rv, c7, rw, iO, rx, iP, ry, rz, rA, rB, rC int32
	var eV, rD, rE, am, iQ, rF, rG, rH, rI, rJ, rK, rL, by, rM, eW, rN int32
	var rO, iR, iS, eX, rP, iT, rQ, rR, iU, rS, rT, bz, rU, rV, iV, rW int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, iW, r5, r6, iX, r7, b0, b1, r8 int32
	var r9, sa, sb, sc, sd, eY, se, sf, sg, sh, iY, si, iZ, c8, sj, bA int32
	var sk, i0, sl, i1, sm, sn, so, sp, sq, i2, sr, ss, c9, i3, st, su int32
	var sv, sw, sx, sy, sz, i4, sA, sB, eZ, sC, i5, sD, sE, i6, sF, sG int32
	var sH, sI, sJ, sK, sL, i7, sM, sN, sO, i8, sP, bB, sQ, da, sR, sS int32
	var sT, sU, sV, db, sW, sX, sY, i9, ja, jb, sZ, s0, s1, s2, s3, s4 int32
	var s5, e0, s6, s7, e1, jc, s8, dc, dd, e2, s9, jd, ta, tb, aM, tc int32
	var e3, td, te, tf, je, tg, th, jf, jg, jh, ti, tj, tk, tl, tm, tn int32
	var de, to, tp, tq, ji, tr, df, ts, tt, tu, e4, tv, dg, e5, tw, e6 int32
	var tx, ty, tz, tA, tB, jj, tC, tD, dh, jk, tE, tF, tG, tH, tI, tJ int32
	var tK, jl, tL, tM, e7, tN, jm, tO, tP, jn, tQ, tR, tS, tT, tU, tV int32
	var tW, jo, tX, tY, tZ, jp, t0, e8, t1, jq, b2, t2, jr, bC, aZ, t3 int32
	var js, t4, di, t5, t6, t7, t8, t9, dj, ua, ub, uc, jt, ju, jv, ud int32
	var ue, uf, ug, uh, ui, uj, e9, uk, ul, fa, jw, um, dk, dl, fb, un int32
	var jx, uo, up, aN, uq, fc, ur, us, ut, jy, uu, uv, jz, jA, jB, uw int32
	var ux, uy, uz, uA, uB, dm, uC, uD, uE, jC, uF, a0, uG, jD, uH, uI int32
	var uJ, uK, uL, jE, uM, uN, dn, jF, uO, uP, uQ, uR, uS, uT, uU, jG int32
	var uV, uW, fd, uX, jH, uY, uZ, jI, u0, u1, u2, u3, u4, u5, u6, jJ int32
	var u7, u8, u9, jK, va, bD, vb, jL, jM, jN, fe, b3, vc, vd, ve, jO int32
	var vf, jP, ff, fg, fh, vg, fi, a1, fj, a2, vh, jQ, vi, vj, vk, vl int32
	var vm, jR, vn, vo, do, jS, vp, vq, vr, vs, vt, vu, vv, jT, vw, vx int32
	var fk, vy, jU, vz, vA, jV, vB, vC, vD, vE, vF, vG, vH, jW, vI, vJ int32
	var vK, jX, vL, a3, vM, jY, jZ, j0, b4, vN, fl, j1, j2, fm, fn, vO int32
	var dp, vP, vQ, vR, vS, vT, dq, vU, vV, vW, j3, j4, j5, vX, vY, vZ int32
	var v0, v1, v2, v3, fo, v4, v5, fp, j6, v6, dr, ds, fq, v7, j7, v8 int32
	var v9, aO, wa, fr, wb, wc, wd, j8, we, wf, j9, ka, kb, wg, wh, wi int32
	var wj, wk, wl, dt, wm, wn, wo, kc, wp, du, wq, wr, ws, dv, wt, fs int32
	var ft, wu, dw, b5, b6, b7, wv, dx, ww, wx, wy, wz, wA, wB, kd, wC int32
	var wD, dy, fu, wE, wF, wG, wH, wI, wJ, wK, wL, ke, kf, wM, wN, kg int32
	var wO, wP, wQ, wR, wS, wT, wU, kh, wV, wW, wX, ki, wY, kj, N, O int32
	var P, K, Q, R, S, T, U, wZ, dz, fv, fw, fx, fy, fz, fA, fB int32
	var fC, w0, kk, w1, w2, w3, w4, w5, fD, w6, w7, w8, dA, fE, fF, w9 int32
	var xa, xb, xc, xd, xe, xf, fG, xg, kl, xh, xi, fH, xj, km, xk, xl int32
	var kn, ko, xm, xn, xo, xp, xq, xr, fI, xs, xt, xu, xv, xw, b8, b9 int32
	var bE, ca, cb, cc, cd, ce, cf, xx, xy, xz, kp, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, xA, xB, dB, xC, xD, xE, kq, kr, fR, ks, kt, ku, kv int32
	var kw, kx, xF, xG, xH, i, j, k, l, n, o, p, q, r, s, xI int32
	var xJ, xK, xL, xM, xN, an, xO, xP, xQ int32
	var cg, xR, xS, xT, xU, xV, c, d, g, e, f, xW, a4, xX, xY, fS float64
	var fT, xZ, fU, fV, ky, x0, ch, bF, B, x1, a5, x2, x3, fW, fX, x4 float64
	var fY, fZ, kz, x5, ci, bG, z, kA, x6, a6, x7, x8, f0, f1, x9, f2 float64
	var f3, kB, ya, cj, bH, kC, y, kD, kE, kF, kG, f4, ck, kH, cl, f5 float64
	var kI, kJ, kK, kL, dC, f6, kM, kN, kO, bI, dD, kP, kQ, ac, aP, yb float64
	var f7, kR, bJ, yc, f8, f9, ga, gb, dE, kS, bK, kT, cm, gc, a7, yd float64
	var gd, kU, ge, cn, co, cp, cq, cr, V, W, X, Y, Z, gf, gg, gh float64
	var gi, gj, cs, ct, cu, cv, cw, gk, gl, gm, gn, gp, kV, kW, kX, kY float64
	var kZ, t, u, v, w, x float64
	_, _ = pd, pQ
	aI = 0
	cg = float64(0)
	k0 = m.G1
	if k0 == 2 {
		goto M
	}
	as = l0
	F = l1
	A = l2
	gq = aI
	a8 = aI
	a9 = aI
	ba = aI
	aQ = aI
	bb = aI
	c = cg
	d = cg
	gr = aI
	g = cg
	e = cg
	f = cg
N:
	lf = m.G1
	if lf == 2 {
		goto O
	}
	h = aI
P:
	lm = m.G1
	if lm == 0 {
		goto Q
	}
	aR = gq
	aC = gr
R:
	lo = m.G1
	if lo == 0 {
		goto S
	}
	dG = aR
	bc = a8
	cx = ba
	I = bb
T:
	lq = m.G1
	if lq == 0 {
		goto U
	}
	dI = dG
	dJ = a9
V:
	lr = m.G1
	gv = 0
	if base.B2i32(lr == gv)|base.B2i32(h == gv) != 0 {
		goto W
	}
X:
	lt = m.G1
	if lt == 0 {
		goto Y
	}
	gw = dI
	gx = dJ
Z:
	lu = m.G1
	if lu == 0 {
		goto aa
	}
	aD = gw
	dL = gx
	aa = cx
	ab = aQ
ab:
	lx = m.G1
	if lx == 0 {
		goto ac
	}
	dN = dL
ad:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(h == 1) != 0 {
		goto ae
	}
af:
	lA = m.G1
	if lA == 0 {
		goto ag
	}
	gB = dN
ah:
	lB = m.G1
	if lB == 0 {
		goto ai
	}
	L = gB
aj:
	lE = m.G1
	if lE == 0 {
		goto ak
	}
	dP = bc
al:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
an:
	lH = m.G1
	if lH == 0 {
		goto ao
	}
	gD = dP
ap:
	lI = m.G1
	if lI == 0 {
		goto aq
	}
	bd = gD
ar:
	lK = m.G1
	if lK == 0 {
		goto as
	}
	dQ = as
	be = aD
	bf = bd
at:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(h == 3) != 0 {
		goto au
	}
	cB = dQ
av:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(h == 4) != 0 {
		goto aw
	}
	ax = bf
ax:
	lT = m.G1
	if lT != 0 {
		goto ay
	}
	bM = base.B2i32(ax <= 0)
az:
	lU = m.G1
	if lU == 0 {
		goto aA
	}
aB:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(h == 5) != 0 {
		goto aC
	}
	cC = bM
aD:
	lY = m.G1
	if lY == 0 {
		goto aE
	}
	gL = cC
aF:
	lZ = m.G1
	if lZ == 0 {
		goto aG
	}
	cD = gL
aH:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(h == 6) != 0 {
		goto aI
	}
	cE = cD
aJ:
	l6 = m.G1
	if l6 == 0 {
		goto aK
	}
	cF = cE
q:
	l7 = m.G1
	if l7 == 0 {
		goto aL
	}
	gQ = cF
	bg = be
	dR = ax
aM:
	l8 = m.G1
	if l8 == 0 {
		goto aN
	}
	cG = gQ
	ag = ab
aO:
	l9 = m.G1
	if l9|cG == 0 {
		ae = ag >> 1
		goto aP
	}
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(h == 7) != 0 {
		goto aQ
	}
	gS = dR
aR:
	ae = gS
aP:
	md = m.G1
	if md == 0 {
		goto aS
	}
	bN = cG
aT:
	me = m.G1
	if ae != 0 {
		goto aU
	}
	gU = 1
aV:
	if gU != 0 {
		goto aW
	}
	ai = bg
aX:
	mL = m.G1
	if mL == 0 {
		goto aY
	}
	dW = bN
	aJ = A
	cI = aa
	aq = I
aZ:
	mN = m.G1
	if mN == 0 {
		goto a0
	}
	dY = dW
	dZ = F
a1:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(h == 9) != 0 {
		goto a2
	}
a3:
	mQ = m.G1
	if mQ == 0 {
		goto a4
	}
	g4 = dY
	g5 = dZ
a5:
	mR = m.G1
	if mR == 0 {
		goto a6
	}
	au = g4
	d0 = L
	at = cI
a7:
	mU = m.G1
	if mU == 0 {
		goto a8
	}
	d2 = g5
	d3 = d0
a9:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(h == 10) != 0 {
		goto ba
	}
bb:
	mY = m.G1
	if mY == 0 {
		goto bc
	}
	g9 = d2
	ha = d3
bd:
	mZ = m.G1
	if mZ == 0 {
		goto be
	}
	d4 = g9
	aE = ha
bf:
	m2 = m.G1
	if m2 == 0 {
		goto bg
	}
	d6 = d4
bh:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(h == 11) != 0 {
		goto bi
	}
bj:
	m5 = m.G1
	if m5 == 0 {
		goto bk
	}
	hc = d6
bl:
	m6 = m.G1
	if m6 == 0 {
		goto bm
	}
	J = hc
bn:
	m9 = m.G1
	if m9 == 0 {
		goto bo
	}
	d8 = aJ
bp:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(h == 12) != 0 {
		goto bq
	}
br:
	nc = m.G1
	if nc == 0 {
		goto bs
	}
	he = d8
bt:
	nd = m.G1
	if nd == 0 {
		goto bu
	}
	cL = he
	bh = ai
bv:
	ng = m.G1
	if ng == 0 {
		goto bw
	}
	cM = cL
bx:
	nh = m.G1
	if nh == 0 {
		goto by
	}
	ea = au
	eb = cM
	ay = ag
	az = aq
bz:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(h == 13) != 0 {
		goto bA
	}
	aA = bh
bB:
	ed = ea
	ee = eb
	ef = ae
	eh = aE
	ej = at
	cO = ed
	bi = ee
	aK = ef
	eg = eh
	ei = ej
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(h == 14) != 0 {
		goto bD
	}
	ho = eg
bE:
	nR = m.G1
	if nR == 0 {
		goto bF
	}
	hq = cO
	hr = bi
	hs = aK
	ht = ho
	hu = ei
bG:
	bj = hq
	hv = hr
	bQ = hs
	aL = ht
	aF = hu
bH:
	nS = m.G1
	if nS == 0 {
		goto bI
	}
	cR = hv
bJ:
	nU = m.G1
	if nU|cR == 0 {
		goto bK
	}
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(h == 15) != 0 {
		goto bL
	}
	hH = cR
bM:
	hI = bj
	hJ = hH
bN:
	os = m.G1
	if os != 0 {
		goto bO
	}
	hK = bQ + 1
bP:
	eq = hI
	bk = hJ
	bS = hK
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = m.G1
	if base.B2i32(ot == 0)|base.B2i32(h == 16) != 0 {
		goto bR
	}
	er = eq
bS:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(h == 17) != 0 {
		goto bT
	}
	cU = bk
bU:
	oz = m.G1
	if oz == 0 {
		goto bV
	}
	et = er
	eu = bS
bW:
	oA = m.G1
	if oA == 0 {
		N = et
		O = J
		P = cU
		K = aA
		Q = eu
		R = aL
		S = aF
		T = ay
		U = az
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	bT = et
	hM = cU
	bl = aA
	aG = eu
	aT = aL
	cW = aF
	aU = ay
	ao = az
bX:
	oB = m.G1
	if oB == 0 {
		goto bY
	}
	cX = bT
	aB = hM
	af = aT
	bm = cW
bZ:
	oE = m.G1
	if oE == 0 {
		goto b0
	}
	cZ = cX
	av = J
	ew = bl
b1:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(h == 18) != 0 {
		goto b2
	}
	aV = ew
b3:
	pa = m.G1
	if pa == 0 {
		goto b4
	}
	h0 = cZ
	h1 = aB
	bn = aU
b5:
	aW = h0
	bo = h1
	bp = aG
	c1 = bm
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(h == 19) != 0 {
		goto b7
	}
b8:
	pf = m.G1
	if pf == 0 {
		goto b9
	}
	ez = aW
	eA = bo
	eB = bp
	eC = c1
ca:
	pg = m.G1
	if pg == 0 {
		N = ez
		O = av
		P = eA
		K = aV
		Q = eB
		R = af
		S = eC
		T = bn
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	h6 = ez
	h7 = av
	aH = eA
	eD = aV
	bq = eB
	bU = eC
	c2 = bn
cb:
	ph = m.G1
	if ph == 0 {
		goto cc
	}
	c4 = h6
	aw = h7
	eE = eD
cd:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(h == 20) != 0 {
		goto ce
	}
	aX = eE
cf:
	pN = m.G1
	if pN == 0 {
		goto cg
	}
	il = c4
	im = aH
	br = c2
ch:
	aY = il
	bs = im
	bt = bq
	c6 = bU
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = m.G1
	if base.B2i32(pP == 0)|base.B2i32(h == 21) != 0 {
		goto cj
	}
ck:
	pS = m.G1
	if pS == 0 {
		goto cl
	}
	eH = aY
	eI = bs
	eJ = bt
	eK = c6
cm:
	pT = m.G1
	if pT == 0 {
		N = eH
		O = aw
		P = eI
		K = aX
		Q = eJ
		R = af
		S = eK
		T = br
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	ap = eH
	C = aw
	bV = eI
	aj = aX
	ad = eJ
	D = af
	G = eK
	E = br
	H = ao
j:
	pU = m.G1
	if pU != 0 {
		goto cn
	}
	eL = base.B2i32(ap == 0)
co:
	pV = m.G1
	if pV == 0 {
		goto cp
	}
	ar = eL
cq:
	pZ = m.G1
	if base.B2i32(pZ == 0)|base.B2i32(h == 22) != 0 {
		goto cr
	}
	B = g
cs:
	qK = m.G1
	if base.B2i32(qK == 0)|base.B2i32(h == 23) != 0 {
		goto ct
	}
	z = f
cu:
	rv = m.G1
	if rv != 0 {
		goto cv
	}
	c7 = base.B2i32(D != 2)
cw:
	rw = m.G1
	if c7|rw == 0 {
		goto cx
	}
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(h == 24) != 0 {
		goto cy
	}
	kC = e
cz:
	iY = c7
	y = kC
cA:
	si = m.G1
	if si == 0 {
		goto cB
	}
	c8 = iY
	ac = c
	aP = d
cC:
	sj = m.G1
	if sj == 0 {
		goto cD
	}
	bA = c8
cE:
	sk = m.G1
	if bA != 0 {
		goto cF
	}
	i0 = 1
cG:
	if i0 != 0 {
		goto cH
	}
	dg = bA
	e5 = aj
cI:
	tw = m.G1
	if base.B2i32(tw == 0)|base.B2i32(h == 28) != 0 {
		goto cJ
	}
	e8 = e5
cK:
	t1 = m.G1
	if t1 == 0 {
		N = dg
		O = C
		P = ar
		K = e8
		Q = ad
		R = D
		S = G
		T = E
		U = H
		V = ac
		W = aP
		X = B
		Y = y
		Z = z
		goto b
	}
	jq = dg
	b2 = e8
cL:
	t2 = m.G1
	if t2 == 0 {
		goto cM
	}
	bC = jq
	aZ = ad
	bJ = aP
cN:
	t3 = m.G1
	if bC != 0 {
		goto cO
	}
	js = 1
cP:
	if js != 0 {
		goto cQ
	}
	fi = bC
	a1 = ar
	fj = b2
	a2 = aZ
	dE = bJ
cR:
	vh = m.G1
	if base.B2i32(vh == 0)|base.B2i32(h == 32) != 0 {
		goto cS
	}
	a3 = fj
cT:
	vM = m.G1
	if vM == 0 {
		goto cU
	}
	jZ = fi
	kS = ac
cV:
	j0 = jZ
	b4 = a2
	bK = kS
	kT = dE
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vN = m.G1
	if vN == 0 {
		goto cX
	}
	fn = j0
	a7 = kT
cY:
	vO = m.G1
	if base.B2i32(vO == 0)|base.B2i32(h == 33) != 0 {
		goto cZ
	}
	du = fn
c0:
	wq = m.G1
	if base.B2i32(wq == 0)|base.B2i32(h == 34) != 0 {
		goto c1
	}
	dv = du
c2:
	wt = m.G1
	if wt == 0 {
		goto c3
	}
	ft = b4
	ge = bK
c4:
	wu = m.G1
	if wu == 0 {
		N = dv
		O = C
		P = a1
		K = a3
		Q = ft
		R = D
		S = G
		T = E
		U = H
		V = ge
		W = a7
		X = B
		Y = y
		Z = z
		goto b
	}
	dw = dv
	b5 = a1
	b6 = a3
	b7 = ft
	cn = ge
	co = a7
	cp = B
	cq = y
	cr = z
n:
	wv = m.G1
	if wv == 0 {
		goto c5
	}
	dx = dw
c6:
	ww = m.G1
	if base.B2i32(ww == 0)|base.B2i32(h == 35) != 0 {
		goto c7
	}
	kj = b6
c8:
	N = dx
	O = C
	P = b5
	K = kj
	Q = b7
	R = D
	S = G
	T = E
	U = H
	V = cn
	W = co
	X = cp
	Y = cq
	Z = cr
b:
	wZ = m.G1
	if wZ == 0 {
		goto c9
	}
	dz = N
	fv = O
	fw = P
	fx = K
	fy = Q
	fz = R
	fA = S
	fB = T
	fC = U
	gf = V
	gg = W
	gh = X
	gi = Y
	gj = Z
da:
	w0 = m.G1
	if base.B2i32(w0 == 0)|base.B2i32(h == 36) != 0 {
		goto db
	}
dc:
	xw = m.G1
	if xw == 0 {
		goto dd
	}
	b8 = dz
	b9 = fv
	bE = fw
	ca = fx
	cb = fy
	cc = fz
	cd = fA
	ce = fB
	cf = fC
	cs = gf
	ct = gg
	cu = gh
	cv = gi
	cw = gj
o:
	xx = m.G1
	if base.B2i32(xx == 0)|base.B2i32(h == 37) != 0 {
		goto de
	}
df:
	xz = m.G1
	if xz == 0 {
		goto dg
	}
	kp = b8
	fJ = b9
	fK = bE
	fL = ca
	fM = cb
	fN = cc
	fO = cd
	fP = ce
	fQ = cf
	gk = cs
	gl = ct
	gm = cu
	gn = cv
	gp = cw
dh:
	xA = m.G1
	if xA == 0 {
		goto di
	}
	dB = kp
dj:
	xC = m.G1
	if base.B2i32(xC == 0)|base.B2i32(h == 38) != 0 {
		goto dk
	}
dl:
	xE = m.G1
	if xE == 0 {
		goto dm
	}
	kq = dB
	kr = fJ
	fR = fK
	ks = fL
	kt = fM
	ku = fN
	kv = fO
	kw = fP
	kx = fQ
	kV = gk
	kW = gl
	kX = gm
	kY = gn
	kZ = gp
dn:
	xF = m.G1
	if base.B2i32(xF == 0)|base.B2i32(h == 39) != 0 {
		goto do
	}
dp:
	xH = m.G1
	if xH == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 80
	k4 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	k6 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	k7 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	la = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	lb = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	xR = *(*float64)(unsafe.Add(a, uint32(ah)+36))
	xS = *(*float64)(unsafe.Add(a, uint32(ah)+44))
	ld = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	xT = *(*float64)(unsafe.Add(a, uint32(ah)+56))
	xU = *(*float64)(unsafe.Add(a, uint32(ah)+64))
	xV = *(*float64)(unsafe.Add(a, uint32(ah)+72))
	le = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	as = k5
	F = le
	A = k6
	gq = k7
	a8 = k8
	a9 = k9
	ba = la
	aQ = lb
	bb = lc
	c = xR
	d = xS
	gr = ld
	g = xT
	e = xU
	f = xV
	goto N
a:
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = s
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 4
	xN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = r
	*(*float64)(unsafe.Add(a, uint32(an)+36)) = t
	*(*float64)(unsafe.Add(a, uint32(an)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(an)+52)) = aC
	*(*float64)(unsafe.Add(a, uint32(an)+56)) = v
	*(*float64)(unsafe.Add(a, uint32(an)+64)) = w
	*(*float64)(unsafe.Add(a, uint32(an)+72)) = x
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ + 80
	m.StepsLeft = b
	return 0
O:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 4
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	h = ll
	goto P
Q:
	ln = m.G0
	gs = ln - 32
	m.G0 = gs
	aR = base.B2i32(2 <= uint32(as))
	aC = gs
	goto R
S:
	if aR != 0 {
		dz = as
		fv = F
		fw = A
		fx = aR
		fy = a8
		fz = a9
		fA = ba
		fB = aQ
		fC = bb
		gf = c
		gg = d
		gh = g
		gi = e
		gj = f
		goto da
	}
	if A == 0 {
		b8 = as
		b9 = F
		bE = A
		ca = aR
		cb = a8
		cc = a9
		cd = ba
		ce = aQ
		cf = bb
		cs = c
		ct = d
		cu = g
		cv = e
		cw = f
		goto o
	}
	if A&3 != 0 {
		b8 = as
		b9 = F
		bE = A
		ca = aR
		cb = a8
		cc = a9
		cd = ba
		ce = aQ
		cf = bb
		cs = c
		ct = d
		cu = g
		cv = e
		cw = f
		goto o
	}
	lp = *(*int32)(unsafe.Add(a, uint32(A)))
	if lp&31 != 12 {
		b8 = as
		b9 = F
		bE = A
		ca = aR
		cb = a8
		cc = a9
		cd = ba
		ce = aQ
		cf = bb
		cs = c
		ct = d
		cu = g
		cv = e
		cw = f
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dF = gt & -2
	dG = dF
	bc = dF
	cx = gt
	I = dF
	goto T
U:
	bL = dG
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = base.B2i32(bL == 27747360)
	if bL == 27747360 {
		gw = bL
		gx = gu
		goto Z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bL+52)))
	if dH != 0 {
		bL = dH
		goto dr
	}
	dI = dH
	dJ = gu
	goto V
W:
	m.StepsLeft = b - 1
	Fn5091(m, I, 27747360)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		i = as
		j = F
		k = A
		l = dI
		n = bc
		o = dJ
		p = cx
		q = aQ
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 0
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dK = A + 20
	gy = cx & 1
	if gy != 0 {
		goto ds
	}
	lv = *(*int32)(unsafe.Add(a, uint32(dK)))
	gz = lv
dt:
	lw = *(*int32)(unsafe.Add(a, uint32(gz+48)))
	aD = dK
	dL = bc
	aa = gy
	ab = lw
	goto ab
ds:
	gz = dK
	goto dt
ac:
	cy = dL
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cy == 27747360 {
		gB = cy
		goto ah
	}
	dM = *(*int32)(unsafe.Add(a, uint32(cy+52)))
	if dM != 0 {
		cy = dM
		goto du
	}
	dN = dM
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5091(m, I, 27747360)
	a = m.M
	b = m.StepsLeft
	gA = 1
	lz = m.G1
	if lz == gA {
		i = as
		j = F
		k = A
		l = aD
		n = bc
		o = dN
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = gA
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if aa != 0 {
		goto dv
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aD)))
	gC = lC
dw:
	lD = *(*int32)(unsafe.Add(a, uint32(gC+52)))
	L = lD
	goto aj
dv:
	gC = aD
	goto dw
ak:
	cz = bc
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz == 27747360 {
		gD = cz
		goto ap
	}
	dO = *(*int32)(unsafe.Add(a, uint32(cz+52)))
	if dO != 0 {
		cz = dO
		goto dx
	}
	dP = dO
	goto al
am:
	m.StepsLeft = b - 1
	Fn5091(m, I, 27747360)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		i = as
		j = F
		k = A
		l = aD
		n = dP
		o = L
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 2
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if aa != 0 {
		goto dy
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	gE = lJ
dz:
	bd = gE
	goto ar
dy:
	gE = aD
	goto dz
as:
	if as != 0 {
		gQ = as
		bg = aD
		dR = bd
		goto aM
	}
	cA = 2
	lL = base.B2i32(ab == cA)
	if ab == cA {
		N = lL
		O = F
		P = A
		K = cA
		Q = bd
		R = L
		S = aa
		T = ab
		U = I
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	gF = base.B2i32(L != 2)
	if gF != 0 {
		gG = bd + 56
		lM = *(*int32)(unsafe.Add(a, uint32(gG)))
		dQ = gG
		be = cA
		bf = lM
		goto at
	}
	N = gF
	O = F
	P = A
	K = ab
	Q = bd
	R = L
	S = aa
	T = ab
	U = I
	V = c
	W = d
	X = g
	Y = e
	Z = f
	goto b
au:
	gH = 1
	m.StepsLeft = b - 1
	lO = Fn7403(m, bf, gH, 135)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == gH {
		i = dQ
		j = F
		k = A
		l = be
		n = bf
		o = L
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 3
		goto a
	}
	cB = lO
	goto av
aw:
	gI = 1
	m.StepsLeft = b - 1
	lR = Fn4204(m, cB, bf, gI)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == gI {
		i = cB
		j = F
		k = A
		l = be
		n = bf
		o = L
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 4
		goto a
	}
	ax = lR
	goto ax
ay:
	bM = cB
	goto az
aA:
	if bM != 0 {
		gL = bM
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	goto aB
aC:
	gJ = 1
	m.StepsLeft = b - 1
	lW = Fn10850(m, ab, 62, gJ, aC)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == gJ {
		i = bM
		j = F
		k = A
		l = be
		n = ax
		o = L
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 5
		goto a
	}
	cC = lW
	goto aD
aE:
	gK = base.B2i32(cC&-3 == 0)
	if cC&-3 == 0 {
		cF = gK
		goto q
	}
	N = gK
	O = F
	P = A
	K = 2
	Q = ax
	R = L
	S = aa
	T = ab
	U = I
	V = c
	W = d
	X = g
	Y = e
	Z = f
	goto b
aG:
	gM = 0
	gN = base.B2i32(ax < gM)
	if gN != gM {
		*(*int32)(unsafe.Add(a, uint32(aC)+16)) = L
		cD = aC + 16
		goto aH
	}
	N = gN
	O = F
	P = A
	K = ab
	Q = ax
	R = L
	S = aa
	T = ab
	U = I
	V = c
	W = d
	X = g
	Y = e
	Z = f
	goto b
aI:
	gO = 1
	m.StepsLeft = b - 1
	l4 = Fn10850(m, ab, 60, gO, cD)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == gO {
		i = cD
		j = F
		k = A
		l = be
		n = ax
		o = L
		p = aa
		q = ab
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 6
		goto a
	}
	cE = l4
	goto aJ
aK:
	gP = base.B2i32(cE&-3 == 0)
	if cE&-3 == 0 {
		cF = gP
		goto q
	}
	N = gP
	O = F
	P = A
	K = 2
	Q = ax
	R = L
	S = aa
	T = ab
	U = I
	V = c
	W = d
	X = g
	Y = e
	Z = f
	goto b
aL:
	N = cF
	O = F
	P = A
	K = ab
	Q = ax
	R = L
	S = aa
	T = ab
	U = I
	V = c
	W = d
	X = g
	Y = e
	Z = f
	goto b
aN:
	gR = *(*int32)(unsafe.Add(a, uint32(F)))
	cG = base.B2i32(gR&1 == 0)
	ag = gR
	goto aO
aQ:
	m.StepsLeft = b - 1
	mb = Fn7422(m, ag)
	a = m.M
	b = m.StepsLeft
	mc = m.G1
	if mc == 1 {
		i = cG
		j = F
		k = A
		l = bg
		n = dR
		o = L
		p = aa
		q = ag
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 7
		goto a
	}
	gS = mb
	goto aR
aS:
	gT = base.B2i32(ae < 0)
	if ae < 0 {
		kp = gT
		fJ = F
		fK = A
		fL = bg
		fM = ae
		fN = L
		fO = aa
		fP = ag
		fQ = I
		gk = c
		gl = d
		gm = g
		gn = e
		gp = f
		goto dh
	}
	bN = gT
	goto aT
aU:
	gU = me
	goto aV
aW:
	mf = m.G1
	if base.B2i32(mf == 0)|base.B2i32(h == 8) != 0 {
		goto dA
	}
	dU = bg
dB:
	mK = m.G1
	if mK == 0 {
		N = bN
		O = F
		P = A
		K = dU
		Q = ae
		R = L
		S = aa
		T = ag
		U = I
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	ai = dU
	goto aX
dA:
	dS = 0
	mg = m.G1
	if mg == 2 {
		goto dC
	}
	cH = dS
	gW = dS
dD:
	mn = m.G1
	if mn == 2 {
		goto dE
	}
	gX = dS
dF:
	mu = m.G1
	if mu == 0 {
		goto dG
	}
	dT = gW
dH:
	mw = m.G1
	gY = 0
	if base.B2i32(mw == gY)|base.B2i32(gX == gY) != 0 {
		goto dI
	}
	gZ = cH
dJ:
	mz = m.G1
	if mz == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mJ = m.G1
	if mJ == 1 {
		i = bN
		j = F
		k = A
		l = bg
		n = ae
		o = L
		p = aa
		q = ag
		r = I
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 8
		goto a
	}
	dU = g1
	goto dB
dC:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 8
	mk = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(gV)))
	mm = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	cH = ml
	gW = mm
	goto dD
dL:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = 0
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = cH
	*(*int32)(unsafe.Add(a, uint32(g0)+4)) = dT
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 8
	g1 = 0
	goto r
dE:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	gX = mt
	goto dF
dG:
	mv = *(*int32)(unsafe.Add(a, _consts[27]))
	dT = mv
	goto dH
dI:
	m.StepsLeft = b - 1
	mx = Fn3979(m, dT, cH)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		goto dL
	}
	gZ = mx
	goto dJ
dK:
	g1 = gZ
	goto r
aY:
	mM = *(*int32)(unsafe.Add(a, uint32(A)))
	if mM&31 != 12 {
		kq = bN
		kr = F
		fR = A
		ks = ai
		kt = ae
		ku = L
		kv = aa
		kw = ag
		kx = I
		kV = c
		kW = d
		kX = g
		kY = e
		kZ = f
		goto dn
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dV = g2 & -2
	dW = dV
	aJ = dV
	cI = g2
	aq = dV
	goto aZ
a0:
	bO = dW
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = base.B2i32(bO == 27747360)
	if bO == 27747360 {
		g4 = bO
		g5 = g3
		goto a5
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bO+52)))
	if dX != 0 {
		bO = dX
		goto dM
	}
	dY = dX
	dZ = g3
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5091(m, aq, 27747360)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		i = dY
		j = dZ
		k = aJ
		l = ai
		n = ae
		o = L
		p = cI
		q = ag
		r = aq
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 9
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	g6 = cI & 1
	if g6 != 0 {
		goto dN
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ai)))
	g7 = mS
dO:
	mT = *(*int32)(unsafe.Add(a, uint32(g7+48)))
	au = mT
	d0 = aJ
	at = g6
	goto a7
dN:
	g7 = ai
	goto dO
a8:
	bP = d0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = base.B2i32(bP == 27747360)
	if bP == 27747360 {
		g9 = mV
		ha = bP
		goto bd
	}
	g8 = bP + 52
	d1 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if d1 != 0 {
		bP = d1
		goto dP
	}
	d2 = g8
	d3 = d1
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5091(m, aq, 27747360)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		i = au
		j = d2
		k = aJ
		l = ai
		n = ae
		o = d3
		p = at
		q = ag
		r = aq
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 10
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	if at != 0 {
		goto dQ
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	hb = m0
dR:
	m1 = *(*int32)(unsafe.Add(a, uint32(hb+52)))
	d4 = aJ
	aE = m1
	goto bf
dQ:
	hb = ai
	goto dR
bg:
	cJ = d4
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 27747360 {
		hc = cJ
		goto bl
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(cJ+52)))
	if d5 != 0 {
		cJ = d5
		goto dS
	}
	d6 = d5
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5091(m, aq, 27747360)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		i = au
		j = d6
		k = aJ
		l = ai
		n = ae
		o = aE
		p = at
		q = ag
		r = aq
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 11
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if at != 0 {
		goto dT
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	hd = m7
dU:
	m8 = *(*int32)(unsafe.Add(a, uint32(hd+56)))
	J = m8
	goto bn
dT:
	hd = ai
	goto dU
bo:
	cK = aJ
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK == 27747360 {
		he = cK
		goto bt
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(cK+52)))
	if d7 != 0 {
		cK = d7
		goto dV
	}
	d8 = d7
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5091(m, aq, 27747360)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		i = au
		j = J
		k = d8
		l = ai
		n = ae
		o = aE
		p = at
		q = ag
		r = aq
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 12
		goto a
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	if at != 0 {
		goto dW
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ai)))
	hf = ne
dX:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(hf+60))))
	cL = base.B2i32(au&1 == 0)
	bh = nf
	goto bv
dW:
	hf = ai
	goto dX
bw:
	if cL != 0 {
		ap = au
		C = J
		bV = cL
		aj = bh
		ad = ae
		D = aE
		G = at
		E = ag
		H = aq
		goto j
	}
	cM = base.B2i32(aE != 2)
	goto bx
by:
	if cM != 0 {
		bT = au
		hM = cM
		bl = bh
		aG = ae
		aT = aE
		cW = at
		aU = ag
		ao = aq
		goto bX
	}
	ni = base.B2i32(J&1 == 0)
	if J&1 == 0 {
		ap = au
		C = J
		bV = ni
		aj = bh
		ad = ae
		D = aE
		G = at
		E = ag
		H = aq
		goto j
	}
	d9 = 1
	ea = au >> (uint(d9) % 32)
	eb = au | d9
	ay = J >> (uint(d9) % 32)
	az = J & -2
	goto bz
bA:
	hg = 0
	nk = m.G1
	if nk == 2 {
		goto dY
	}
	cN = ae
	hi = hg
dZ:
	nr = m.G1
	if nr == 2 {
		goto d0
	}
	hj = hg
d1:
	ny = m.G1
	if ny == 0 {
		goto d2
	}
	ec = hi
d3:
	nA = m.G1
	hk = 0
	if base.B2i32(nA == hk)|base.B2i32(hj == hk) != 0 {
		goto d4
	}
	hl = cN
d5:
	nD = m.G1
	if nD == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nN = m.G1
	if nN == 1 {
		i = ea
		j = J
		k = eb
		l = bh
		n = ae
		o = aE
		p = at
		q = ay
		r = az
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 13
		goto a
	}
	aA = hn
	goto bB
dY:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 8
	no = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(hh)))
	nq = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	cN = np
	hi = nq
	goto dZ
d7:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cN
	*(*int32)(unsafe.Add(a, uint32(hm)+4)) = ec
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 8
	hn = 0
	goto s
d0:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	hj = nx
	goto d1
d2:
	nz = *(*int32)(unsafe.Add(a, _consts[27]))
	ec = nz
	goto d3
d4:
	m.StepsLeft = b - 1
	nB = Fn3979(m, ec, cN)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		goto d7
	}
	hl = nB
	goto d5
d6:
	hn = hl
	goto s
bD:
	m.StepsLeft = b - 1
	nP = Fn3999(m, aA, bi)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		i = cO
		j = J
		k = bi
		l = aA
		n = aK
		o = eg
		p = ei
		q = ay
		r = az
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 14
		goto a
	}
	ho = nP
	goto bE
bF:
	ek = aK - 1
	cP = cO + ay
	cQ = cP + 1073741824
	if aK < 2 {
		bj = cP
		hv = bi
		bQ = ek
		aL = cQ
		aF = aK
		goto bH
	}
	hp = bi + az
	if 0 <= cQ {
		ed = cP
		ee = hp
		ef = ek
		eh = cQ
		ej = aK
		cO = ed
		bi = ee
		aK = ef
		eg = eh
		ei = ej
		goto bC
	}
	hq = cP
	hr = hp
	hs = ek
	ht = cQ
	hu = aK
	goto bG
bI:
	nT = base.B2i32(aF < 2)
	if aF < 2 {
		N = bj
		O = J
		P = nT
		K = aA
		Q = bQ
		R = aL
		S = aF
		T = ay
		U = az
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	cR = base.B2i32(aL < 0)
	goto bJ
bK:
	hw = 1
	hx = bj << (uint(hw) % 32)
	hI = hx
	hJ = hx | hw
	goto bN
bL:
	el = 0
	nW = m.G1
	if nW == 2 {
		goto d8
	}
	bR = bj
	hy = el
	hz = el
d9:
	n4 = m.G1
	if n4 == 2 {
		goto ea
	}
	hA = el
eb:
	ob = m.G1
	if ob == 0 {
		goto ec
	}
	cS = hy
	cT = hz
ed:
	od = m.G1
	hC = 0
	if base.B2i32(od == hC)|base.B2i32(hA == hC) != 0 {
		goto ee
	}
	aS = cS
ef:
	og = m.G1
	if og == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	or = m.G1
	if or == 1 {
		i = bj
		j = J
		k = cR
		l = aA
		n = bQ
		o = aL
		p = aF
		q = ay
		r = az
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 15
		goto a
	}
	hH = hG
	goto bM
d8:
	nX = m.G2
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nZ - 12
	n0 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(n0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(em)))
	n2 = *(*int32)(unsafe.Add(a, uint32(em)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	bR = n1
	hy = n2
	hz = n3
	goto d9
eh:
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = 0
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om + 4
	on = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bR
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(ep)+8)) = cT
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 12
	hG = 0
	goto t
ea:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 4
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	hA = oa
	goto eb
ec:
	hB = bR >> 31
	oc = *(*int32)(unsafe.Add(a, _consts[28]))
	cS = oc
	cT = hB ^ bR - hB
	goto ed
ee:
	en = 1
	m.StepsLeft = b - 1
	oe = Fn4189(m, cS, en, en)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == en {
		goto eh
	}
	aS = oe
	goto ef
eg:
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eo&16384 != 0 {
		goto ei
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = cT
	hE = eo
	hF = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = hF
	if bR < 0 {
		goto ek
	}
el:
	hG = aS
	goto t
ei:
	hD = eo&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aS))) = hD
	hE = hD
	hF = cT
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(aS))) = hE & -8193
	goto el
bO:
	hK = bQ
	goto bP
bR:
	m.StepsLeft = b - 1
	ou = Fn3999(m, aA, bk)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		i = eq
		j = J
		k = bk
		l = aA
		n = bS
		o = aL
		p = aF
		q = ay
		r = az
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 16
		goto a
	}
	er = ou
	goto bS
bT:
	m.StepsLeft = b - 1
	ox = Fn4263(m, bk, J)
	a = m.M
	b = m.StepsLeft
	oy = m.G1
	if oy == 1 {
		i = er
		j = J
		k = bk
		l = aA
		n = bS
		o = aL
		p = aF
		q = ay
		r = az
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 17
		goto a
	}
	cU = ox
	goto bU
bV:
	es = 1
	cV = bS - es
	hL = base.B2i32(uint32(es) < uint32(cV))
	if uint32(es) < uint32(cV) {
		eq = hL
		bk = cU
		bS = cV
		goto bQ
	}
	et = hL
	eu = cV
	goto bW
bY:
	oC = base.B2i32(aT&1 == 0)
	if aT&1 == 0 {
		ap = bT
		C = J
		bV = oC
		aj = bl
		ad = aG
		D = aT
		G = cW
		E = aU
		H = ao
		goto j
	}
	oD = base.B2i32(J&1 == 0)
	if J&1 == 0 {
		ap = bT
		C = J
		bV = oD
		aj = bl
		ad = aG
		D = aT
		G = cW
		E = aU
		H = ao
		goto j
	}
	ev = 1
	hN = J >> (uint(ev) % 32)
	cX = base.B2i32(hN < 0)
	aB = bT >> (uint(ev) % 32)
	af = hN
	bm = aT >> (uint(ev) % 32)
	goto bZ
b0:
	if cX != 0 {
		h6 = cX
		h7 = J
		aH = aB
		eD = bl
		bq = aG
		bU = bm
		c2 = aU
		goto cb
	}
	hO = bm + (bl ^ 1)
	hP = hO - aB
	hQ = 0
	if hQ < hP {
		goto em
	}
	cY = hQ
en:
	if aG < cY {
		goto eo
	}
	hR = cY
ep:
	cZ = hR
	av = hO
	ew = cY
	goto b1
em:
	cY = hP
	goto en
eo:
	hR = aG
	goto ep
b2:
	hS = 0
	oG = m.G1
	if oG == 2 {
		goto eq
	}
	c0 = cZ
	hU = hS
er:
	oN = m.G1
	if oN == 2 {
		goto es
	}
	hV = hS
et:
	oU = m.G1
	if oU == 0 {
		goto eu
	}
	ex = hU
ev:
	oW = m.G1
	hW = 0
	if base.B2i32(oW == hW)|base.B2i32(hV == hW) != 0 {
		goto ew
	}
	hX = c0
ex:
	oZ = m.G1
	if oZ == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	o9 = m.G1
	if o9 == 1 {
		i = cZ
		j = av
		k = aB
		l = ew
		n = aG
		o = af
		p = bm
		q = aU
		r = ao
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 18
		goto a
	}
	aV = hZ
	goto b3
eq:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 8
	oK = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(oK)))
	oL = *(*int32)(unsafe.Add(a, uint32(hT)))
	oM = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	c0 = oL
	hU = oM
	goto er
ez:
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = 0
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 + 4
	o5 = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = c0
	*(*int32)(unsafe.Add(a, uint32(hY)+4)) = ex
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 8
	hZ = 0
	goto u
es:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 4
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	hV = oT
	goto et
eu:
	oV = *(*int32)(unsafe.Add(a, _consts[27]))
	ex = oV
	goto ev
ew:
	m.StepsLeft = b - 1
	oX = Fn3979(m, ex, c0)
	a = m.M
	b = m.StepsLeft
	oY = m.G1
	if oY == 1 {
		goto ez
	}
	hX = oX
	goto ex
ey:
	hZ = hX
	goto u
b4:
	pb = base.B2i32(av <= aB)
	if av <= aB {
		N = pb
		O = av
		P = aB
		K = aV
		Q = aG
		R = af
		S = bm
		T = aU
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	ey = 1
	h0 = aB + af
	h1 = aB<<(uint(ey)%32) | ey
	bn = af << (uint(ey) % 32)
	goto b5
b7:
	m.StepsLeft = b - 1
	pd = Fn3999(m, aV, bo)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		i = aW
		j = av
		k = bo
		l = aV
		n = bp
		o = af
		p = c1
		q = bn
		r = ao
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 19
		goto a
	}
	goto b8
b9:
	if bp < 2 {
		N = aW
		O = av
		P = bo
		K = aV
		Q = bp
		R = af
		S = c1
		T = bn
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	h2 = bo + bn
	h3 = bp - 1
	h4 = base.B2i32(aW < av)
	h5 = aW + af
	if aW < av {
		aW = h5
		bo = h2
		bp = h3
		c1 = h4
		goto b6
	}
	ez = h5
	eA = h2
	eB = h3
	eC = h4
	goto ca
cc:
	h8 = eD + bU - 1
	h9 = aH - h8
	ia = 0
	if ia < h9 {
		goto eA
	}
	c3 = ia
eB:
	if bq < c3 {
		goto eC
	}
	ib = c3
eD:
	c4 = ib
	aw = h8
	eE = c3
	goto cd
eA:
	c3 = h9
	goto eB
eC:
	ib = bq
	goto eD
ce:
	ic = 0
	pj = m.G1
	if pj == 2 {
		goto eE
	}
	c5 = c4
	ie = ic
eF:
	pq = m.G1
	if pq == 2 {
		goto eG
	}
	ig = ic
eH:
	px = m.G1
	if px == 0 {
		goto eI
	}
	eF = ie
eJ:
	pz = m.G1
	ih = 0
	if base.B2i32(pz == ih)|base.B2i32(ig == ih) != 0 {
		goto eK
	}
	ii = c5
eL:
	pC = m.G1
	if pC == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pM = m.G1
	if pM == 1 {
		i = c4
		j = aw
		k = aH
		l = eE
		n = bq
		o = af
		p = bU
		q = c2
		r = ao
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 20
		goto a
	}
	aX = ik
	goto cf
eE:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 8
	pn = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(id)))
	pp = *(*int32)(unsafe.Add(a, uint32(id)+4))
	c5 = po
	ie = pp
	goto eF
eN:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = 0
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = c5
	*(*int32)(unsafe.Add(a, uint32(ij)+4)) = eF
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 8
	ik = 0
	goto v
eG:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	ig = pw
	goto eH
eI:
	py = *(*int32)(unsafe.Add(a, _consts[27]))
	eF = py
	goto eJ
eK:
	m.StepsLeft = b - 1
	pA = Fn3979(m, eF, c5)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		goto eN
	}
	ii = pA
	goto eL
eM:
	ik = ii
	goto v
cg:
	pO = base.B2i32(aH <= aw)
	if aH <= aw {
		N = pO
		O = aw
		P = aH
		K = aX
		Q = bq
		R = af
		S = bU
		T = c2
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	eG = 1
	il = aH + af
	im = aH<<(uint(eG)%32) | eG
	br = af << (uint(eG) % 32)
	goto ch
cj:
	m.StepsLeft = b - 1
	pQ = Fn3999(m, aX, bs)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		i = aY
		j = aw
		k = bs
		l = aX
		n = bt
		o = af
		p = c6
		q = br
		r = ao
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 21
		goto a
	}
	goto ck
cl:
	if bt < 2 {
		N = aY
		O = aw
		P = bs
		K = aX
		Q = bt
		R = af
		S = c6
		T = br
		U = ao
		V = c
		W = d
		X = g
		Y = e
		Z = f
		goto b
	}
	in = bs + br
	io = bt - 1
	ip = base.B2i32(aw < aY)
	iq = aY + af
	if aw < aY {
		aY = iq
		bs = in
		bt = io
		c6 = ip
		goto ci
	}
	eH = iq
	eI = in
	eJ = io
	eK = ip
	goto cm
cn:
	eL = bV
	goto co
cp:
	if eL != 0 {
		goto w
	}
	if ap&3 != 0 {
		goto w
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	pW = base.B2i32(ir&31 == 4)
	if ir&31 == 4 {
		eM = pW
		goto x
	}
w:
	if D == 0 {
		goto y
	}
	if D&3 != 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	pX = base.B2i32(is&31 == 4)
	if is&31 == 4 {
		eM = pX
		goto x
	}
y:
	pY = base.B2i32(C == 0)
	if C == 0 {
		dw = ap
		b5 = pY
		b6 = aj
		b7 = ad
		cn = c
		co = d
		cp = g
		cq = e
		cr = f
		goto n
	}
	it = C & 3
	if it != 0 {
		dw = ap
		b5 = it
		b6 = aj
		b7 = ad
		cn = c
		co = d
		cp = g
		cq = e
		cr = f
		goto n
	}
	iu = *(*int32)(unsafe.Add(a, uint32(C)))
	iv = base.B2i32(iu&31 != 4)
	if iu&31 != 4 {
		dw = ap
		b5 = iv
		b6 = aj
		b7 = ad
		cn = c
		co = d
		cp = g
		cq = e
		cr = f
		goto n
	}
	eM = iv
x:
	ar = eM
	goto cq
cr:
	iw = 0
	p0 = m.G1
	if p0 == 2 {
		goto eO
	}
	ak = C
	ix = iw
	a4 = float64(0)
eP:
	p7 = m.G1
	if p7 == 2 {
		goto eQ
	}
	bu = iw
eR:
	qe = m.G1
	if qe != 0 {
		goto eS
	}
	eO = base.B2i32(ak == 0)
eT:
	qf = m.G1
	if qf == 0 {
		goto eU
	}
	eP = eO
eV:
	qh = m.G1
	iA = 0
	if base.B2i32(qh == iA)|base.B2i32(bu == iA) != 0 {
		goto eW
	}
eX:
	qj = m.G1
	if qj == 0 {
		goto eY
	}
	iB = eP
eZ:
	qk = m.G1
	if qk == 0 {
		goto e0
	}
	bv = iB
e1:
	qm = m.G1
	if qm == 0 {
		goto e2
	}
e3:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(bu == 1) != 0 {
		goto e4
	}
	fS = a4
e5:
	qp = m.G1
	if qp == 0 {
		goto e6
	}
	fT = fS
e7:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(bu == 2) != 0 {
		goto e8
	}
	fU = fT
e9:
	qs = m.G1
	if qs == 0 {
		goto fa
	}
	fV = fU
fb:
	qt = m.G1
	if base.B2i32(qt == 0)|base.B2i32(bu == 3) != 0 {
		goto fc
	}
fd:
	qv = m.G1
	if qv == 0 {
		goto fe
	}
	ky = fV
ff:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(bu == 4) != 0 {
		goto fg
	}
	iE = ak
fh:
	qz = m.G1
	if qz == 0 {
		goto fi
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	qJ = m.G1
	if qJ == 1 {
		i = ap
		j = C
		k = ar
		l = aj
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = c
		u = d
		v = g
		w = e
		x = f
		s = 22
		goto a
	}
	B = bF
	goto cs
eO:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 16
	p4 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(p4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(eN)))
	xW = *(*float64)(unsafe.Add(a, uint32(eN)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	ak = p5
	ix = p6
	a4 = xW
	goto eP
f:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = bX
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ak
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = bW
	*(*float64)(unsafe.Add(a, uint32(eQ)+8)) = ch
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 16
	bF = float64(0)
	goto c
eQ:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 4
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	bu = qd
	goto eR
eS:
	eO = ix
	goto eT
eU:
	if eO == 0 {
		goto fj
	}
fk:
	iy = 0
	iz = base.B2i32(ak&1 == iy)
	if iz == iy {
		goto fl
	}
	eP = iz
	goto eV
fj:
	qg = base.B2i32(ak&3 == 0)
	if ak&3 == 0 {
		iB = qg
		goto eZ
	}
	goto fk
fl:
	bF = base.F64_convert_i32_s(ak >> 1)
	goto c
eW:
	m.StepsLeft = b - 1
	Fn5113(m, ak, 25187715)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == 1 {
		bW = eP
		ch = a4
		bX = 0
		goto f
	}
	goto eX
eY:
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	ql = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = ql&31 - 4
	goto e1
e2:
	switch bv {
	case 0:
		goto fm
	case 1:
		fV = a4
		goto fb
	default:
		ky = a4
		goto ff
	case 6:
	case 11:
		fT = a4
		goto e7
	}
	goto e3
fm:
	xX = *(*float64)(unsafe.Add(a, uint32(ak+12)))
	bF = xX
	goto c
e4:
	m.StepsLeft = b - 1
	xY = Fn4248(m, ak)
	a = m.M
	b = m.StepsLeft
	iC = 1
	qo = m.G1
	if qo == iC {
		bW = bv
		ch = a4
		bX = iC
		goto f
	}
	fS = xY
	goto e5
e6:
	bF = fS
	goto c
e8:
	m.StepsLeft = b - 1
	xZ = Fn7660(m, ak)
	a = m.M
	b = m.StepsLeft
	qr = m.G1
	if qr == 1 {
		bW = bv
		ch = fT
		bX = 2
		goto f
	}
	fU = xZ
	goto e9
fa:
	bF = fU
	goto c
fc:
	m.StepsLeft = b - 1
	Fn5113(m, ak, 25187715)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		bW = bv
		ch = fV
		bX = 3
		goto f
	}
	goto fd
fe:
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	iD = 4
	m.StepsLeft = b - 1
	qx = Fn7637(m, ak, iD, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		bW = bv
		ch = ky
		bX = iD
		goto f
	}
	iE = qx
	goto fh
fi:
	x0 = *(*float64)(unsafe.Add(a, uint32(iE+12)))
	bF = x0
	goto c
ct:
	iF = 0
	qL = m.G1
	if qL == 2 {
		goto fn
	}
	al = ap
	iG = iF
	a5 = float64(0)
fo:
	qS = m.G1
	if qS == 2 {
		goto fp
	}
	bw = iF
fq:
	qZ = m.G1
	if qZ != 0 {
		goto fr
	}
	eS = base.B2i32(al == 0)
fs:
	q0 = m.G1
	if q0 == 0 {
		goto ft
	}
	eT = eS
fu:
	q2 = m.G1
	iJ = 0
	if base.B2i32(q2 == iJ)|base.B2i32(bw == iJ) != 0 {
		goto fv
	}
fw:
	q4 = m.G1
	if q4 == 0 {
		goto fx
	}
	iK = eT
fy:
	q5 = m.G1
	if q5 == 0 {
		goto fz
	}
	bx = iK
fA:
	q7 = m.G1
	if q7 == 0 {
		goto fB
	}
fC:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(bw == 1) != 0 {
		goto fD
	}
	fW = a5
fE:
	ra = m.G1
	if ra == 0 {
		goto fF
	}
	fX = fW
fG:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(bw == 2) != 0 {
		goto fH
	}
	fY = fX
fI:
	rd = m.G1
	if rd == 0 {
		goto fJ
	}
	fZ = fY
fK:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(bw == 3) != 0 {
		goto fL
	}
fM:
	rg = m.G1
	if rg == 0 {
		goto fN
	}
	kz = fZ
fO:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(bw == 4) != 0 {
		goto fP
	}
	iN = al
fQ:
	rk = m.G1
	if rk == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ru = m.G1
	if ru == 1 {
		i = ap
		j = C
		k = ar
		l = aj
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = c
		u = d
		v = B
		w = e
		x = f
		s = 23
		goto a
	}
	z = bG
	goto cu
fn:
	qM = m.G2
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qM))) = qO - 16
	qP = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(qP)))
	qQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	x1 = *(*float64)(unsafe.Add(a, uint32(eR)+8))
	qR = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	al = qQ
	iG = qR
	a5 = x1
	goto fo
g:
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = bZ
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp + 4
	rq = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = al
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = bY
	*(*float64)(unsafe.Add(a, uint32(eU)+8)) = ci
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 16
	bG = float64(0)
	goto d
fp:
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV - 4
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	bw = qY
	goto fq
fr:
	eS = iG
	goto fs
ft:
	if eS == 0 {
		goto fS
	}
fT:
	iH = 0
	iI = base.B2i32(al&1 == iH)
	if iI == iH {
		goto fU
	}
	eT = iI
	goto fu
fS:
	q1 = base.B2i32(al&3 == 0)
	if al&3 == 0 {
		iK = q1
		goto fy
	}
	goto fT
fU:
	bG = base.F64_convert_i32_s(al >> 1)
	goto d
fv:
	m.StepsLeft = b - 1
	Fn5113(m, al, 25187715)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == 1 {
		bY = eT
		ci = a5
		bZ = 0
		goto g
	}
	goto fw
fx:
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	q6 = *(*int32)(unsafe.Add(a, uint32(al)))
	bx = q6&31 - 4
	goto fA
fB:
	switch bx {
	case 0:
		goto fV
	case 1:
		fZ = a5
		goto fK
	default:
		kz = a5
		goto fO
	case 6:
	case 11:
		fX = a5
		goto fG
	}
	goto fC
fV:
	x2 = *(*float64)(unsafe.Add(a, uint32(al+12)))
	bG = x2
	goto d
fD:
	m.StepsLeft = b - 1
	x3 = Fn4248(m, al)
	a = m.M
	b = m.StepsLeft
	iL = 1
	q9 = m.G1
	if q9 == iL {
		bY = bx
		ci = a5
		bZ = iL
		goto g
	}
	fW = x3
	goto fE
fF:
	bG = fW
	goto d
fH:
	m.StepsLeft = b - 1
	x4 = Fn7660(m, al)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		bY = bx
		ci = fX
		bZ = 2
		goto g
	}
	fY = x4
	goto fI
fJ:
	bG = fY
	goto d
fL:
	m.StepsLeft = b - 1
	Fn5113(m, al, 25187715)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		bY = bx
		ci = fZ
		bZ = 3
		goto g
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	iM = 4
	m.StepsLeft = b - 1
	ri = Fn7637(m, al, iM, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		bY = bx
		ci = kz
		bZ = iM
		goto g
	}
	iN = ri
	goto fQ
fR:
	x5 = *(*float64)(unsafe.Add(a, uint32(iN+12)))
	bG = x5
	goto d
cv:
	c7 = ap
	goto cw
cx:
	iO = base.F64_lt(B, float64(0))
	if iO != 0 {
		goto fW
	}
	kA = math.Float64frombits(uint64(0x7ff0000000000000))
fX:
	iY = iO
	y = kA
	goto cA
fW:
	kA = math.Float64frombits(uint64(0xfff0000000000000))
	goto fX
cy:
	iP = 0
	ry = m.G1
	if ry == 2 {
		goto fY
	}
	am = D
	iQ = iP
	a6 = float64(0)
fZ:
	rF = m.G1
	if rF == 2 {
		goto f0
	}
	by = iP
f1:
	rM = m.G1
	if rM != 0 {
		goto f2
	}
	eW = base.B2i32(am == 0)
f3:
	rN = m.G1
	if rN == 0 {
		goto f4
	}
	eX = eW
f5:
	rP = m.G1
	iT = 0
	if base.B2i32(rP == iT)|base.B2i32(by == iT) != 0 {
		goto f6
	}
f7:
	rR = m.G1
	if rR == 0 {
		goto f8
	}
	iU = eX
f9:
	rS = m.G1
	if rS == 0 {
		goto ga
	}
	bz = iU
gb:
	rU = m.G1
	if rU == 0 {
		goto gc
	}
gd:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(by == 1) != 0 {
		goto ge
	}
	f0 = a6
gf:
	rX = m.G1
	if rX == 0 {
		goto gg
	}
	f1 = f0
gh:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(by == 2) != 0 {
		goto gi
	}
	f2 = f1
gj:
	r0 = m.G1
	if r0 == 0 {
		goto gk
	}
	f3 = f2
gl:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(by == 3) != 0 {
		goto gm
	}
gn:
	r3 = m.G1
	if r3 == 0 {
		goto gp
	}
	kB = f3
gq:
	r4 = m.G1
	if base.B2i32(r4 == 0)|base.B2i32(by == 4) != 0 {
		goto gr
	}
	iX = am
gs:
	r7 = m.G1
	if r7 == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	sh = m.G1
	if sh == 1 {
		i = c7
		j = C
		k = ar
		l = aj
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = c
		u = d
		v = B
		w = e
		x = z
		s = 24
		goto a
	}
	kC = bH
	goto cz
fY:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 16
	rC = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(rC)))
	rD = *(*int32)(unsafe.Add(a, uint32(eV)))
	x6 = *(*float64)(unsafe.Add(a, uint32(eV)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	am = rD
	iQ = rE
	a6 = x6
	goto fZ
h:
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = b1
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc + 4
	sd = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = am
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = b0
	*(*float64)(unsafe.Add(a, uint32(eY)+8)) = cj
	se = m.G2
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(se))) = sg + 16
	bH = float64(0)
	goto e
f0:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	by = rL
	goto f1
f2:
	eW = iQ
	goto f3
f4:
	if eW == 0 {
		goto gu
	}
gv:
	iR = 0
	iS = base.B2i32(am&1 == iR)
	if iS == iR {
		goto gw
	}
	eX = iS
	goto f5
gu:
	rO = base.B2i32(am&3 == 0)
	if am&3 == 0 {
		iU = rO
		goto f9
	}
	goto gv
gw:
	bH = base.F64_convert_i32_s(am >> 1)
	goto e
f6:
	m.StepsLeft = b - 1
	Fn5113(m, am, 25187715)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		b0 = eX
		cj = a6
		b1 = 0
		goto h
	}
	goto f7
f8:
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	rT = *(*int32)(unsafe.Add(a, uint32(am)))
	bz = rT&31 - 4
	goto gb
gc:
	switch bz {
	case 0:
		goto gx
	case 1:
		f3 = a6
		goto gl
	default:
		kB = a6
		goto gq
	case 6:
	case 11:
		f1 = a6
		goto gh
	}
	goto gd
gx:
	x7 = *(*float64)(unsafe.Add(a, uint32(am+12)))
	bH = x7
	goto e
ge:
	m.StepsLeft = b - 1
	x8 = Fn4248(m, am)
	a = m.M
	b = m.StepsLeft
	iV = 1
	rW = m.G1
	if rW == iV {
		b0 = bz
		cj = a6
		b1 = iV
		goto h
	}
	f0 = x8
	goto gf
gg:
	bH = f0
	goto e
gi:
	m.StepsLeft = b - 1
	x9 = Fn7660(m, am)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		b0 = bz
		cj = f1
		b1 = 2
		goto h
	}
	f2 = x9
	goto gj
gk:
	bH = f2
	goto e
gm:
	m.StepsLeft = b - 1
	Fn5113(m, am, 25187715)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		b0 = bz
		cj = f3
		b1 = 3
		goto h
	}
	goto gn
gp:
	base.Wasm_trap_unreachable()
	for {
	}
gr:
	iW = 4
	m.StepsLeft = b - 1
	r5 = Fn7637(m, am, iW, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	r6 = m.G1
	if r6 == 1 {
		b0 = bz
		cj = kB
		b1 = iW
		goto h
	}
	iX = r5
	goto gs
gt:
	ya = *(*float64)(unsafe.Add(a, uint32(iX+12)))
	bH = ya
	goto e
cB:
	if base.F64_eq(B, float64(0)) != 0 {
		dD = math.Float64frombits(uint64(0x7ff0000000000000))
		goto p
	}
	kD = base.F64_abs(B)
	if base.F64_eq(kD, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto gy
	}
	kE = float64(0.5)
	kF = base.F64_sub(y, z)
	kG = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(z), base.F64_abs(y)), base.F64_abs(kF)), kD), float64(2.220446049250313e-16))
	if base.F64_gt(kG, kE) != 0 {
		goto gz
	}
	f4 = kG
gA:
	ck = base.F64_div(kF, B)
	if aj != 0 {
		goto gB
	}
	kL = float64(0)
	if base.F64_lt(ck, kL) != 0 {
		dD = kL
		goto p
	}
	dC = base.F64_floor(base.F64_add(ck, f4))
	f6 = base.F64_add(dC, float64(1))
	kM = base.F64_add(base.F64_mul(f6, B), z)
	if base.F64_lt(z, y) != 0 {
		goto gC
	}
	if base.F64_le(y, kM) != 0 {
		goto gD
	}
	kN = dC
gE:
	if base.F64_gt(z, y) != 0 {
		goto gF
	}
	kO = dC
gG:
	bI = kO
i:
	dD = base.F64_add(bI, float64(1))
p:
	kP = dD
gH:
	kQ = base.F64_abs(B)
	c8 = base.F64_ne(kQ, math.Float64frombits(uint64(0x7ff0000000000000)))
	ac = kP
	aP = kQ
	goto cC
gy:
	if base.F64_gt(B, float64(0)) != 0 {
		goto gI
	}
	iZ = base.F64_ge(z, y)
gJ:
	kP = base.F64_convert_i32_u(iZ)
	goto gH
gI:
	iZ = base.F64_le(z, y)
	goto gJ
gz:
	f4 = kE
	goto gA
gB:
	kH = float64(0)
	if base.F64_le(ck, kH) != 0 {
		dD = kH
		goto p
	}
	if base.F64_lt(ck, float64(1)) != 0 {
		goto gK
	}
	cl = base.F64_floor(base.F64_sub(ck, f4))
gL:
	f5 = base.F64_add(cl, float64(1))
	kI = base.F64_add(base.F64_mul(f5, B), z)
	if base.F64_lt(z, y) != 0 {
		goto gM
	}
	if base.F64_lt(y, kI) != 0 {
		goto gN
	}
	kJ = cl
gO:
	if base.F64_gt(z, y) != 0 {
		goto gP
	}
	kK = cl
gQ:
	bI = kK
	goto i
gK:
	cl = float64(0)
	goto gL
gM:
	if base.F64_gt(y, kI) == 0 {
		bI = cl
		goto i
	}
	bI = f5
	goto i
gN:
	kJ = f5
	goto gO
gP:
	kK = kJ
	goto gQ
gC:
	if base.F64_ge(y, kM) == 0 {
		bI = dC
		goto i
	}
	bI = f6
	goto i
gD:
	kN = f6
	goto gE
gF:
	kO = kN
	goto gG
cD:
	if c8 != 0 {
		jq = c8
		b2 = aj
		goto cL
	}
	bA = base.B2i32(base.F64_gt(ac, float64(0)) == 0)
	goto cE
cF:
	i0 = sk
	goto cG
cH:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(h == 25) != 0 {
		goto gR
	}
	bB = aj
gS:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(h == 26) != 0 {
		goto gT
	}
	df = bA
gU:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(h == 27) != 0 {
		goto gV
	}
	e4 = df
gW:
	tv = m.G1
	if tv == 0 {
		N = e4
		O = C
		P = ar
		K = bB
		Q = ad
		R = D
		S = G
		T = E
		U = H
		V = ac
		W = aP
		X = B
		Y = y
		Z = z
		goto b
	}
	dg = e4
	e5 = bB
	goto cI
gR:
	i1 = 0
	sm = m.G1
	if sm == 2 {
		goto gX
	}
	c9 = 1
	i3 = i1
gY:
	st = m.G1
	if st == 2 {
		goto gZ
	}
	i4 = i1
g0:
	sA = m.G1
	if sA == 0 {
		goto g1
	}
	eZ = i3
g2:
	sC = m.G1
	i5 = 0
	if base.B2i32(sC == i5)|base.B2i32(i4 == i5) != 0 {
		goto g3
	}
	i6 = c9
g4:
	sF = m.G1
	if sF == 0 {
		goto g5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	sP = m.G1
	if sP == 1 {
		i = bA
		j = C
		k = ar
		l = aj
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = aP
		v = B
		w = y
		x = z
		s = 25
		goto a
	}
	bB = i8
	goto gS
gX:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 8
	sq = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(sq)))
	sr = *(*int32)(unsafe.Add(a, uint32(i2)))
	ss = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	c9 = sr
	i3 = ss
	goto gY
g6:
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = 0
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 4
	sL = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = c9
	*(*int32)(unsafe.Add(a, uint32(i7)+4)) = eZ
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + 8
	i8 = 0
	goto z
gZ:
	su = m.G2
	sv = m.G2
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(su))) = sw - 4
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	i4 = sz
	goto g0
g1:
	sB = *(*int32)(unsafe.Add(a, _consts[27]))
	eZ = sB
	goto g2
g3:
	m.StepsLeft = b - 1
	sD = Fn3979(m, eZ, c9)
	a = m.M
	b = m.StepsLeft
	sE = m.G1
	if sE == 1 {
		goto g6
	}
	i6 = sD
	goto g4
g5:
	i8 = i6
	goto z
gT:
	da = 0
	sR = m.G1
	if sR == 2 {
		goto g7
	}
	f7 = z
	i9 = da
	ja = da
	jb = da
g8:
	sZ = m.G1
	if sZ == 2 {
		goto g9
	}
	e0 = da
ha:
	s6 = m.G1
	if s6 == 0 {
		goto hb
	}
	dc = i9
	dd = ja
	e2 = jb
hc:
	s9 = m.G1
	jd = 0
	if base.B2i32(s9 == jd)|base.B2i32(e0 == jd) != 0 {
		goto hd
	}
	aM = dc
he:
	tc = m.G1
	if tc == 0 {
		goto hf
	}
	e3 = dd
hg:
	td = m.G1
	if td == 0 {
		goto hh
	}
hi:
	tf = m.G1
	if base.B2i32(tf == 0)|base.B2i32(e0 == 1) != 0 {
		goto hj
	}
k:
	th = m.G1
	if th == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	tr = m.G1
	if tr == 1 {
		i = bA
		j = C
		k = ar
		l = bB
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = aP
		v = B
		w = y
		x = z
		s = 26
		goto a
	}
	df = ji
	goto gU
g7:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 20
	sV = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(sV)))
	yb = *(*float64)(unsafe.Add(a, uint32(db)))
	sW = *(*int32)(unsafe.Add(a, uint32(db)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(db)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(db)+8))
	f7 = yb
	i9 = sY
	ja = sW
	jb = sX
	goto g8
B:
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = jh
	tk = m.G2
	tl = m.G2
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm + 4
	tn = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(tn)))
	*(*float64)(unsafe.Add(a, uint32(de))) = f7
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = jf
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = jg
	*(*int32)(unsafe.Add(a, uint32(de)+16)) = e2
	to = m.G2
	tp = m.G2
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	*(*int32)(unsafe.Add(a, uint32(to))) = tq + 20
	ji = 0
	goto A
g9:
	s0 = m.G2
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = s2 - 4
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	e0 = s5
	goto ha
hb:
	s7 = m.G0
	e1 = s7 - 16
	m.G0 = e1
	m.StepsLeft = b - 1
	jc = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = jc
	s8 = *(*int32)(unsafe.Add(a, _consts[24]))
	dc = jc
	dd = s8
	e2 = e1
	goto hc
hd:
	m.StepsLeft = b - 1
	ta = Fn5616(m, dc, dd, 4, 20)
	a = m.M
	b = m.StepsLeft
	tb = m.G1
	if tb == 1 {
		jf = dc
		jg = dd
		jh = 0
		goto B
	}
	aM = ta
	goto he
hf:
	*(*float64)(unsafe.Add(a, uint32(aM+12))) = f7
	e3 = base.B2i32(aM == 0)
	goto hg
hh:
	if e3 != 0 {
		goto k
	}
	if aM&3 != 0 {
		goto k
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if te&8 != 0 {
		goto k
	}
	goto hi
hj:
	m.StepsLeft = b - 1
	Fn10576(m, aM)
	a = m.M
	b = m.StepsLeft
	je = 1
	tg = m.G1
	if tg == je {
		jf = aM
		jg = e3
		jh = je
		goto B
	}
	goto k
hk:
	m.G0 = e2 + 16
	ji = aM
	goto A
gV:
	m.StepsLeft = b - 1
	tt = Fn3999(m, bB, df)
	a = m.M
	b = m.StepsLeft
	tu = m.G1
	if tu == 1 {
		i = df
		j = C
		k = ar
		l = bB
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = aP
		v = B
		w = y
		x = z
		s = 27
		goto a
	}
	e4 = tt
	goto gW
cJ:
	e6 = 0
	tx = m.G1
	if tx == 2 {
		goto hl
	}
	dh = e6
	jk = e6
hm:
	tE = m.G1
	if tE == 2 {
		goto hn
	}
	jl = e6
ho:
	tL = m.G1
	if tL == 0 {
		goto hp
	}
	e7 = jk
hq:
	tN = m.G1
	jm = 0
	if base.B2i32(tN == jm)|base.B2i32(jl == jm) != 0 {
		goto hr
	}
	jn = dh
hs:
	tQ = m.G1
	if tQ == 0 {
		goto ht
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t0 = m.G1
	if t0 == 1 {
		i = dg
		j = C
		k = ar
		l = e5
		n = ad
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = aP
		v = B
		w = y
		x = z
		s = 28
		goto a
	}
	e8 = jp
	goto cK
hl:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 8
	tB = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(tB)))
	tC = *(*int32)(unsafe.Add(a, uint32(jj)))
	tD = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	dh = tC
	jk = tD
	goto hm
hu:
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = 0
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 4
	tW = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(tW)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = dh
	*(*int32)(unsafe.Add(a, uint32(jo)+4)) = e7
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ + 8
	jp = 0
	goto C
hn:
	tF = m.G2
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tF))) = tH - 4
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	jl = tK
	goto ho
hp:
	tM = *(*int32)(unsafe.Add(a, _consts[27]))
	e7 = tM
	goto hq
hr:
	m.StepsLeft = b - 1
	tO = Fn3979(m, e7, dh)
	a = m.M
	b = m.StepsLeft
	tP = m.G1
	if tP == 1 {
		goto hu
	}
	jn = tO
	goto hs
ht:
	jp = jn
	goto C
cM:
	kR = base.F64_convert_i32_u(ad)
	if base.F64_lt(ac, kR) != 0 {
		goto hv
	}
	jr = ad
hw:
	bC = base.F64_ne(B, float64(0))
	aZ = jr
	bJ = kR
	goto cN
hv:
	jr = base.I32_trunc_sat_f64_s(ac)
	goto hw
cO:
	js = t3
	goto cP
cQ:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(h == 29) != 0 {
		goto hx
	}
	a0 = ar
hy:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(h == 30) != 0 {
		goto hz
	}
	bD = b2
hA:
	vb = m.G1
	if vb == 0 {
		goto hB
	}
	jM = bC
	jN = aZ
hC:
	fe = jM
	b3 = jN
	f9 = bJ
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vc = m.G1
	if base.B2i32(vc == 0)|base.B2i32(h == 31) != 0 {
		goto hE
	}
	jO = fe
hF:
	vf = m.G1
	if vf == 0 {
		goto hG
	}
	fg = jO
	fh = b3
	gb = f9
hH:
	vg = m.G1
	if vg == 0 {
		N = fg
		O = C
		P = a0
		K = bD
		Q = fh
		R = D
		S = G
		T = E
		U = H
		V = ac
		W = gb
		X = B
		Y = y
		Z = z
		goto b
	}
	fi = fg
	a1 = a0
	fj = bD
	a2 = fh
	dE = gb
	goto cR
hx:
	di = 0
	t5 = m.G1
	if t5 == 2 {
		goto hI
	}
	f8 = z
	jt = di
	ju = di
	jv = di
hJ:
	ud = m.G1
	if ud == 2 {
		goto hK
	}
	e9 = di
hL:
	uk = m.G1
	if uk == 0 {
		goto hM
	}
	dk = jt
	dl = ju
	fb = jv
hN:
	un = m.G1
	jx = 0
	if base.B2i32(un == jx)|base.B2i32(e9 == jx) != 0 {
		goto hO
	}
	aN = dk
hP:
	uq = m.G1
	if uq == 0 {
		goto hQ
	}
	fc = dl
hR:
	ur = m.G1
	if ur == 0 {
		goto hS
	}
hT:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(e9 == 1) != 0 {
		goto hU
	}
l:
	uv = m.G1
	if uv == 0 {
		goto hV
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	uF = m.G1
	if uF == 1 {
		i = bC
		j = C
		k = ar
		l = b2
		n = aZ
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = bJ
		v = B
		w = y
		x = z
		s = 29
		goto a
	}
	a0 = jC
	goto hy
hI:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 20
	t9 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(t9)))
	yc = *(*float64)(unsafe.Add(a, uint32(dj)))
	ua = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	f8 = yc
	jt = uc
	ju = ua
	jv = ub
	goto hJ
E:
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = jB
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 4
	uB = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*float64)(unsafe.Add(a, uint32(dm))) = f8
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = jz
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = jA
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = fb
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE + 20
	jC = 0
	goto D
hK:
	ue = m.G2
	uf = m.G2
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = ug - 4
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	e9 = uj
	goto hL
hM:
	ul = m.G0
	fa = ul - 16
	m.G0 = fa
	m.StepsLeft = b - 1
	jw = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = jw
	um = *(*int32)(unsafe.Add(a, _consts[24]))
	dk = jw
	dl = um
	fb = fa
	goto hN
hO:
	m.StepsLeft = b - 1
	uo = Fn5616(m, dk, dl, 4, 20)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		jz = dk
		jA = dl
		jB = 0
		goto E
	}
	aN = uo
	goto hP
hQ:
	*(*float64)(unsafe.Add(a, uint32(aN+12))) = f8
	fc = base.B2i32(aN == 0)
	goto hR
hS:
	if fc != 0 {
		goto l
	}
	if aN&3 != 0 {
		goto l
	}
	us = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if us&8 != 0 {
		goto l
	}
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn10576(m, aN)
	a = m.M
	b = m.StepsLeft
	jy = 1
	uu = m.G1
	if uu == jy {
		jz = aN
		jA = fc
		jB = jy
		goto E
	}
	goto l
hV:
	m.G0 = fb + 16
	jC = aN
	goto D
hz:
	jD = 0
	uH = m.G1
	if uH == 2 {
		goto hW
	}
	dn = aZ
	jF = jD
hX:
	uO = m.G1
	if uO == 2 {
		goto hY
	}
	jG = jD
hZ:
	uV = m.G1
	if uV == 0 {
		goto h0
	}
	fd = jF
h1:
	uX = m.G1
	jH = 0
	if base.B2i32(uX == jH)|base.B2i32(jG == jH) != 0 {
		goto h2
	}
	jI = dn
h3:
	u0 = m.G1
	if u0 == 0 {
		goto h4
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	va = m.G1
	if va == 1 {
		i = bC
		j = C
		k = a0
		l = b2
		n = aZ
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = bJ
		v = B
		w = y
		x = z
		s = 30
		goto a
	}
	bD = jK
	goto hA
hW:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 8
	uL = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(jE)))
	uN = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	dn = uM
	jF = uN
	goto hX
h5:
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = 0
	u3 = m.G2
	u4 = m.G2
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	*(*int32)(unsafe.Add(a, uint32(u3))) = u5 + 4
	u6 = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = dn
	*(*int32)(unsafe.Add(a, uint32(jJ)+4)) = fd
	u7 = m.G2
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	*(*int32)(unsafe.Add(a, uint32(u7))) = u9 + 8
	jK = 0
	goto F
hY:
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR - 4
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	jG = uU
	goto hZ
h0:
	uW = *(*int32)(unsafe.Add(a, _consts[27]))
	fd = uW
	goto h1
h2:
	m.StepsLeft = b - 1
	uY = Fn3979(m, fd, dn)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		goto h5
	}
	jI = uY
	goto h3
h4:
	jK = jI
	goto F
hB:
	jL = base.B2i32(base.F64_gt(ac, float64(0)) == 0)
	if base.F64_gt(ac, float64(0)) == 0 {
		N = jL
		O = C
		P = a0
		K = bD
		Q = aZ
		R = D
		S = G
		T = E
		U = H
		V = ac
		W = bJ
		X = B
		Y = y
		Z = z
		goto b
	}
	jM = jL
	jN = 1
	goto hC
hE:
	m.StepsLeft = b - 1
	vd = Fn3999(m, bD, a0)
	a = m.M
	b = m.StepsLeft
	ve = m.G1
	if ve == 1 {
		i = fe
		j = C
		k = a0
		l = bD
		n = b3
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = f9
		v = B
		w = y
		x = z
		s = 31
		goto a
	}
	jO = vd
	goto hF
hG:
	ga = base.F64_convert_i32_s(b3)
	jP = b3 + 1
	ff = base.F64_gt(ac, ga)
	if ff != 0 {
		fe = ff
		b3 = jP
		f9 = ga
		goto hD
	}
	fg = ff
	fh = jP
	gb = ga
	goto hH
cS:
	jQ = 0
	vi = m.G1
	if vi == 2 {
		goto h6
	}
	do = a2
	jS = jQ
h7:
	vp = m.G1
	if vp == 2 {
		goto h8
	}
	jT = jQ
h9:
	vw = m.G1
	if vw == 0 {
		goto ia
	}
	fk = jS
ib:
	vy = m.G1
	jU = 0
	if base.B2i32(vy == jU)|base.B2i32(jT == jU) != 0 {
		goto ic
	}
	jV = do
id:
	vB = m.G1
	if vB == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	vL = m.G1
	if vL == 1 {
		i = fi
		j = C
		k = a1
		l = fj
		n = a2
		o = D
		p = G
		q = E
		r = H
		t = ac
		u = dE
		v = B
		w = y
		x = z
		s = 32
		goto a
	}
	a3 = jX
	goto cT
h6:
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl - 8
	vm = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(vm)))
	vn = *(*int32)(unsafe.Add(a, uint32(jR)))
	vo = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	do = vn
	jS = vo
	goto h7
ig:
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vD))) = 0
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG + 4
	vH = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = do
	*(*int32)(unsafe.Add(a, uint32(jW)+4)) = fk
	vI = m.G2
	vJ = m.G2
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	*(*int32)(unsafe.Add(a, uint32(vI))) = vK + 8
	jX = 0
	goto G
h8:
	vq = m.G2
	vr = m.G2
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vq))) = vs - 4
	vt = m.G2
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	jT = vv
	goto h9
ia:
	vx = *(*int32)(unsafe.Add(a, _consts[27]))
	fk = vx
	goto ib
ic:
	m.StepsLeft = b - 1
	vz = Fn3979(m, fk, do)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		goto ig
	}
	jV = vz
	goto id
ie:
	jX = jV
	goto G
cU:
	jY = base.B2i32(a2 <= 0)
	if a2 <= 0 {
		N = jY
		O = C
		P = a1
		K = a3
		Q = a2
		R = D
		S = G
		T = E
		U = H
		V = ac
		W = dE
		X = B
		Y = y
		Z = z
		goto b
	}
	jZ = jY
	kS = float64(0)
	goto cV
cX:
	cm = base.F64_add(base.F64_mul(bK, B), z)
	if base.F64_ge(B, float64(0)) != 0 {
		goto ih
	}
	j1 = base.B2i32(base.F64_lt(cm, y) == 0)
	if base.F64_lt(cm, y) == 0 {
		fm = j1
		gc = cm
		goto H
	}
	j2 = j1
ii:
	fm = j2
	gc = y
H:
	fn = fm
	a7 = gc
	goto cY
ih:
	fl = base.F64_gt(cm, y)
	if fl != 0 {
		j2 = fl
		goto ii
	}
	fm = fl
	gc = cm
	goto H
cZ:
	dp = 0
	vP = m.G1
	if vP == 2 {
		goto ij
	}
	gd = a7
	j3 = dp
	j4 = dp
	j5 = dp
ik:
	vX = m.G1
	if vX == 2 {
		goto il
	}
	fo = dp
im:
	v4 = m.G1
	if v4 == 0 {
		goto in
	}
	dr = j3
	ds = j4
	fq = j5
io:
	v7 = m.G1
	j7 = 0
	if base.B2i32(v7 == j7)|base.B2i32(fo == j7) != 0 {
		goto ip
	}
	aO = dr
iq:
	wa = m.G1
	if wa == 0 {
		goto ir
	}
	fr = ds
is:
	wb = m.G1
	if wb == 0 {
		goto it
	}
iu:
	wd = m.G1
	if base.B2i32(wd == 0)|base.B2i32(fo == 1) != 0 {
		goto iv
	}
m:
	wf = m.G1
	if wf == 0 {
		goto iw
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	wp = m.G1
	if wp == 1 {
		i = fn
		j = C
		k = a1
		l = a3
		n = b4
		o = D
		p = G
		q = E
		r = H
		t = bK
		u = a7
		v = B
		w = y
		x = z
		s = 33
		goto a
	}
	du = kc
	goto c0
ij:
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS - 20
	vT = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(vT)))
	yd = *(*float64)(unsafe.Add(a, uint32(dq)))
	vU = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	vV = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	vW = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	gd = yd
	j3 = vW
	j4 = vU
	j5 = vV
	goto ik
J:
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wh))) = kb
	wi = m.G2
	wj = m.G2
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wi))) = wk + 4
	wl = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*float64)(unsafe.Add(a, uint32(dt))) = gd
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = j9
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = ka
	*(*int32)(unsafe.Add(a, uint32(dt)+16)) = fq
	wm = m.G2
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wm))) = wo + 20
	kc = 0
	goto I
il:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 4
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)))
	fo = v3
	goto im
in:
	v5 = m.G0
	fp = v5 - 16
	m.G0 = fp
	m.StepsLeft = b - 1
	j6 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = j6
	v6 = *(*int32)(unsafe.Add(a, _consts[24]))
	dr = j6
	ds = v6
	fq = fp
	goto io
ip:
	m.StepsLeft = b - 1
	v8 = Fn5616(m, dr, ds, 4, 20)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		j9 = dr
		ka = ds
		kb = 0
		goto J
	}
	aO = v8
	goto iq
ir:
	*(*float64)(unsafe.Add(a, uint32(aO+12))) = gd
	fr = base.B2i32(aO == 0)
	goto is
it:
	if fr != 0 {
		goto m
	}
	if aO&3 != 0 {
		goto m
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if wc&8 != 0 {
		goto m
	}
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn10576(m, aO)
	a = m.M
	b = m.StepsLeft
	j8 = 1
	we = m.G1
	if we == j8 {
		j9 = aO
		ka = fr
		kb = j8
		goto J
	}
	goto m
iw:
	m.G0 = fq + 16
	kc = aO
	goto I
c1:
	m.StepsLeft = b - 1
	wr = Fn3999(m, a3, du)
	a = m.M
	b = m.StepsLeft
	ws = m.G1
	if ws == 1 {
		i = du
		j = C
		k = a1
		l = a3
		n = b4
		o = D
		p = G
		q = E
		r = H
		t = bK
		u = a7
		v = B
		w = y
		x = z
		s = 34
		goto a
	}
	dv = wr
	goto c2
c3:
	kU = base.F64_add(bK, float64(1))
	fs = b4 - 1
	if fs != 0 {
		j0 = dv
		b4 = fs
		bK = kU
		kT = a7
		goto cW
	}
	ft = fs
	ge = kU
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = E
	dx = aC + 28
	goto c6
c7:
	wx = m.G1
	if wx == 2 {
		goto ix
	}
	dy = 1
	fu = dx
iy:
	wE = m.G1
	wF = m.G1
	if wF == 2 {
		goto iz
	}
	ke = 0
iA:
	if base.B2i32(wE == 0)|base.B2i32(ke == 0) != 0 {
		goto iB
	}
	kg = dy
iC:
	wO = m.G1
	if wO == 0 {
		goto iD
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	wY = m.G1
	if wY == 1 {
		i = dx
		j = C
		k = b5
		l = b6
		n = b7
		o = D
		p = G
		q = E
		r = H
		t = cn
		u = co
		v = cp
		w = cq
		x = cr
		s = 35
		goto a
	}
	kj = ki
	goto c8
ix:
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA - 8
	wB = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(wB)))
	wC = *(*int32)(unsafe.Add(a, uint32(kd)))
	wD = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	dy = wC
	fu = wD
	goto iy
iE:
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = kf
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + 4
	wU = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = dy
	*(*int32)(unsafe.Add(a, uint32(kh)+4)) = fu
	wV = m.G2
	wW = m.G2
	wX = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = wX + 8
	ki = 0
	goto K
iz:
	wG = m.G2
	wH = m.G2
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = wI - 4
	wJ = m.G2
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	ke = wL
	goto iA
iB:
	kf = 0
	m.StepsLeft = b - 1
	wM = Fn10952(m, dy, fu, kf)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		goto iE
	}
	kg = wM
	goto iC
iD:
	ki = kg
	goto K
c9:
	m.G0 = aC + 32
	m.StepsLeft = b
	return K
db:
	kk = 0
	w1 = m.G1
	if w1 == 2 {
		goto iF
	}
	dA = dz
	fE = kk
	fF = 1
iG:
	w9 = m.G1
	if w9 == 2 {
		goto iH
	}
	fG = kk
iI:
	xg = m.G1
	kl = 0
	if base.B2i32(xg == kl)|base.B2i32(fG == kl) != 0 {
		goto iJ
	}
	fH = dA
iK:
	xj = m.G1
	if base.B2i32(xj == 0)|base.B2i32(fG == 1) != 0 {
		goto iL
	}
iM:
	xl = m.G1
	if xl == 0 {
		goto iN
	}
iO:
	xv = m.G1
	if xv == 1 {
		i = dz
		j = fv
		k = fw
		l = fx
		n = fy
		o = fz
		p = fA
		q = fB
		r = fC
		t = gf
		u = gg
		v = gh
		w = gi
		x = gj
		s = 36
		goto a
	}
	goto dc
iF:
	w2 = m.G2
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w2))) = w4 - 12
	w5 = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(w5)))
	w6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	w7 = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	w8 = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	dA = w6
	fE = w7
	fF = w8
	goto iG
L:
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xn))) = ko
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 4
	xr = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = kn
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = fF
	xs = m.G2
	xt = m.G2
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xs))) = xu + 12
	goto iO
iH:
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc - 4
	xd = m.G2
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	fG = xf
	goto iI
iJ:
	m.StepsLeft = b - 1
	xh = Fn10816(m, dA, fE, fF)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == 1 {
		kn = dA
		ko = 0
		goto L
	}
	fH = xh
	goto iK
iL:
	m.StepsLeft = b - 1
	Fn5225(m, fH)
	a = m.M
	b = m.StepsLeft
	km = 1
	xk = m.G1
	if xk == km {
		kn = fH
		ko = km
		goto L
	}
	goto iM
iN:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn5092(m, bE, 25212583)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		i = b8
		j = b9
		k = bE
		l = ca
		n = cb
		o = cc
		p = cd
		q = ce
		r = cf
		t = cs
		u = ct
		v = cu
		w = cv
		x = cw
		s = 37
		goto a
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	xB = *(*int32)(unsafe.Add(a, _consts[29]))
	dB = xB
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5051(m, dB, 25254447, 0)
	a = m.M
	b = m.StepsLeft
	xD = m.G1
	if xD == 1 {
		i = dB
		j = fJ
		k = fK
		l = fL
		n = fM
		o = fN
		p = fO
		q = fP
		r = fQ
		t = gk
		u = gl
		v = gm
		w = gn
		x = gp
		s = 38
		goto a
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	m.StepsLeft = b - 1
	Fn5092(m, fR, 25212583)
	a = m.M
	b = m.StepsLeft
	xG = m.G1
	if xG == 1 {
		i = kq
		j = kr
		k = fR
		l = ks
		n = kt
		o = ku
		p = kv
		q = kw
		r = kx
		t = kV
		u = kW
		v = kX
		w = kY
		x = kZ
		s = 39
		goto a
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ky, kz, kA, kB, kC, f, kD, kE, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, a8, c1, aw, fR, fS, fT, fU, fV, c2, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, k8, k9, la, lb, lc, ld, le, gi, lf, lg, gj int32
	var aK, gk, lh, li, aL, gl, gm, gn, gp, c3, gq, gr, c4, gs, gt, gu int32
	var c5, gv, gw, aM, cj, ck, c6, lj, gx, lk, a9, gy, cl, gz, ll, cm int32
	var gA, lm, gB, c7, ln, gC, gD, gE, c8, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, c9, da, cn int32
	var gZ, g0, db, dc, dd, de, df, dg, dh, di, dj, dk, co, cp, dl, dm int32
	var dn, do, cq, dp, dq, cr, cs, dr, ds, dt, du, dv, dw, lo, g1, dx int32
	var ct, lp, lq, lr, ls, lt, dy, g2, g3, g4, g5, g6, g7, g8, g9, k int32
	var s, t, b, ha, dz, dA, d, q, e, u, v, w, x, h, y, z int32
	var A, B, i, C, D, l, n, E, F, G, H, I, p, J, r, lu int32
	var cu, lv, hb, hc, P, o, aE, lw, lx, hd, ly, he, lz, cv, lA, dB int32
	var aF, hf, lB, hg, az, hh, hi, cw, hj, hk, hl, dC, cx, lC, hm, ay int32
	var cy, dD, dE, hn, ho, aN, aO, lD, hp, lE, aB, cz, aC, lF, aG, hq int32
	var lG, dF, lH, lI, lJ, lK, lL, hr, lM, lN, hs, ht, lO, dG, ba, dH int32
	var bb, lP, hu, lQ, lR, lS, hv, lT, hw, lU, lV, bc, lW, lX, hx, aP int32
	var cA, cB, lY, hy, hz, bd, cC, cD, lZ, dI, hA, aQ, cE, cF, l3, hB int32
	var hC, be, cG, cH, l4, dJ, hD, bf, cI, cJ, l5, dK, hE, hF, hG, hH int32
	var l6, hI, aR, bg, bh, l7, hJ, dL, hK, dM, hL, dN, l8, l9, aS, ma int32
	var hM, cK, mb, hN, mc, hO, md, cL, me, bi, hP, hQ, hR, cM, aA, cN int32
	var bj, mf, mg, hS, mh, hT, hU, hV, mi, bk, mj, hW, aT, hX, mk, dO int32
	var cO, ml, mm, cP, cQ, mn, hY, hZ, h0, mo, h1, h2, mp, dP, mq, h3 int32
	var mr, h4, h5, bl, dQ, dR, ms, h6, h7, O, K, L, N, mt, h8, mu int32
	var mv, mw, mx, cR, my, mz, mA, h9, dS, dT, dU, dV, mB, ia, mC, mD int32
	var mE, mF, mG, ib, mH, mI, dW, cS, mJ, mK, mL, mM, mN, mO, mP, ic int32
	var mQ, mR, id, mS, ie, mT, mU, mV, mW, mX, mY, mZ, m0, ig, m1, m2 int32
	var m3, m4, m5, dX, dY, dZ, d0, m6, m7, m8, cT, cU, cV, cW, m9, T int32
	var U, V, Q, av, W, X, R, Y, S, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, na int32
	var nb, ih, ii, d1, d2, d3, cX, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, nc, ij, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, nd, ew, ex, ey, aU, ik, ez, eA, aV, eB, aW int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, ne, nf, il, im, in, io, ip, eY, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, ng, iS, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, cY, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, nh, iT, iU, iV int32
	var iW, fu, iX, iY, iZ, i0, i1, i2, i3, fv, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, ni, jo int32
	var bS, bT, bU, cZ, bV, bW, bX, aX, bY, aY, bZ, aZ, a0, b0, b1, b2 int32
	var b3, a1, a2, b4, b5, b6, b7, b8, a3, a4, aH, aI, aJ, b9, ca, cb int32
	var nj, fw, jp, nk, nl, nm, nn, fx, fy, fz, jq, jr, js, jt, ju, jv int32
	var fA, jw, jx, cc, jy, jz, fB, jA, jB, jC, fC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, fD, jM, no, fE, np, a5, jN, a6, ax, cd, fF, fG int32
	var nq, jO, nr, jP, a7, aD, jQ, jR, jS, jT, ns, jU, jV, jW, nt, jX int32
	var jY, nu, jZ, j0, j1, nv, j2, fH, fI, fJ, j3, j4, j5, fK, j6, nw int32
	var j7, j8, j9, nx, ka, fL, kb, kc, ny, kd, nz, fM, nA, nB, nC, ke int32
	var kf, nD, kg, nE, nF, nG, kh, nH, nI, nJ, ki, kj, fN, kk, kl, km int32
	var nK, nL, kn, ko, c0, nM, nN, fO, kp, nO, kq, kr, ks, kt, ku, nP int32
	var nQ, fP, nR, nS, nT, fQ, nU, kv, kw, kx, nV, ce, cf, cg, ch, ci int32
	var nW, nX, nY, nZ, n0, n1, g, n2, n3, n4 int32
	_ = nR
	j = 0
	ky = m.G1
	if ky == 2 {
		goto p
	}
	a8 = l0
	c1 = l1
	aw = l2
	fR = j
	fS = j
	fT = j
	fU = j
	fV = j
	c2 = j
	fW = j
	fX = j
	fY = j
	fZ = j
	f0 = j
	f1 = j
	f2 = j
	f3 = j
	f4 = j
	f5 = j
	f6 = j
	f7 = j
	f8 = j
	f9 = j
	ga = j
	gb = j
	gc = j
	gd = j
	ge = j
	gf = j
	gg = j
	gh = j
q:
	k8 = m.G1
	if k8 == 2 {
		goto r
	}
	gi = j
s:
	lf = m.G1
	if lf == 0 {
		goto t
	}
	c5 = fR
	gv = fS
	gw = c2
	aM = fX
	cj = f0
	ck = f3
	c6 = f6
u:
	lj = m.G1
	if lj == 0 {
		goto v
	}
	gF = c5
	gG = gv
	gH = fT
	gI = fU
	gJ = fV
	gK = gw
	gL = fW
	gM = fY
	gN = f2
	gO = f7
	gP = f8
	gQ = f9
	gR = ga
	gS = gb
	gT = gc
	gU = gd
	gV = ge
	gW = gf
	gX = gg
	gY = gh
w:
	c9 = a8
	da = c1
	cn = aw
	gZ = gF
	g0 = gG
	db = gH
	dc = gI
	dd = gJ
	de = gK
	df = gL
	dg = aM
	dh = gM
	di = fZ
	dj = cj
	dk = f1
	co = gN
	cp = ck
	dl = f4
	dm = f5
	dn = gi
	do = c6
	cq = gO
	dp = gP
	dq = gQ
	cr = gR
	cs = gS
	dr = gT
	ds = gU
	dt = gV
	du = gW
	dv = gX
	dw = gY
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lo = m.G1
	if lo == 0 {
		goto y
	}
	dx = gZ
	ct = g0
z:
	lp = m.G1
	if lp == 0 {
		goto A
	}
	g2 = dx
	g3 = dd
	g4 = de
	g5 = df
	g6 = dh
	g7 = di
	g8 = dl
	g9 = dm
B:
	k = c9
	s = da
	t = cn
	b = g2
	ha = ct
	dz = db
	dA = dc
	d = g3
	q = g4
	e = g5
	u = dg
	v = g6
	w = g7
	x = dj
	h = dk
	y = co
	z = cp
	A = g8
	B = g9
	i = dn
	C = do
	D = cq
	l = dp
	n = dq
	E = cr
	F = cs
	G = dr
	H = ds
	I = dt
	p = du
	J = dv
	r = dw
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lu = m.G1
	if lu != 0 {
		goto D
	}
	cu = base.B2i32(q&1 == 0)
E:
	lv = m.G1
	if lv == 0 {
		goto F
	}
	P = cu
	o = dz
	aE = dA
G:
	lw = m.G1
	if lw == 0 {
		goto H
	}
	cv = aE
I:
	lA = m.G1
	if lA == 0 {
		goto J
	}
	dG = P
	ba = o
	dH = cv
	bb = h
K:
	lP = m.G1
	hu = 0
	if base.B2i32(lP == hu)|base.B2i32(i == hu) != 0 {
		goto L
	}
M:
	lR = m.G1
	if lR == 0 {
		goto N
	}
	hx = dG
	aP = ba
	cA = dH
	cB = bb
O:
	lY = m.G1
	if lY == 0 {
		goto P
	}
	hz = hx
	bd = aP
	cC = cA
	cD = cB
Q:
	lZ = m.G1
	if lZ == 0 {
		goto R
	}
	hA = hz
	aQ = bd
	cE = cC
	cF = cD
S:
	l3 = m.G1
	if l3 == 0 {
		goto T
	}
	hC = hA
	be = aQ
	cG = cE
	cH = cF
U:
	l4 = m.G1
	if l4 == 0 {
		goto V
	}
	hD = hC
	bf = be
	cI = cG
	cJ = cH
W:
	l5 = m.G1
	if l5 == 0 {
		goto X
	}
	hE = hD
	hF = bf
	hG = cI
	hH = cJ
Y:
	l6 = m.G1
	if l6 == 0 {
		goto Z
	}
	hI = hE
	aR = hF
	bg = hG
	bh = hH
aa:
	l7 = m.G1
	if l7 == 0 {
		goto ab
	}
	hK = hI
	dM = aR
	hL = bg
	dN = bh
ac:
	l8 = m.G1
	if l8 != 0 {
		goto ad
	}
	l9 = *(*int32)(unsafe.Add(a, _consts[30]))
	aS = l9
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aS == 0 {
		goto af
	}
	ma = *(*int32)(unsafe.Add(a, _consts[31]))
	hM = ma + 124
	cK = *(*int32)(unsafe.Add(a, uint32(hM)))
	mb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aS == cK {
		goto ag
	}
	hN = cK
ah:
	*(*int32)(unsafe.Add(a, uint32(hM))) = hN
	if cK != aS {
		aS = cK
		goto ae
	}
	mc = *(*int32)(unsafe.Add(a, _consts[31]))
	hO = mc + 128
	md = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = md - 1
	bi = aS
ai:
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bi+8))) = hP
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	hQ = bi
	hR = hP
aj:
	cM = dM
	aA = hQ
	cN = dN
	bj = hR
ak:
	mf = m.G1
	if mf == 0 {
		goto al
	}
	h5 = bj
	bl = cM
	dQ = aA
	dR = cN
am:
	ms = m.G1
	if ms == 0 {
		goto an
	}
	h7 = h5
ao:
	O = h7
	K = bl
	L = dQ
	N = dR
a:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(i == 1) != 0 {
		goto ap
	}
aq:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(i == 2) != 0 {
		goto ar
	}
	cR = O
as:
	my = m.G1
	if my == 0 {
		goto at
	}
	dS = cR
	dT = K
	dU = L
	dV = N
au:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
aw:
	m5 = m.G1
	if m5 == 0 {
		goto ax
	}
	dX = dS
	dY = dT
	dZ = dU
	d0 = dV
ay:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(i == 4) != 0 {
		goto az
	}
aA:
	m8 = m.G1
	if m8 == 0 {
		goto aB
	}
	cT = dX
	cU = dY
	cV = dZ
	cW = d0
j:
	m9 = m.G1
	if m9 == 0 {
		goto aC
	}
	T = k
	U = s
	V = t
	Q = b
	av = cT
	W = cU
	X = cV
	R = d
	Y = q
	S = e
	Z = u
	aa = v
	ab = w
	ac = x
	ad = cW
	ae = y
	af = z
	ag = A
	ah = B
	ai = i
	aj = C
	ak = D
	al = l
	am = n
	an = E
	ao = F
	ap = G
	aq = H
	ar = I
	as = p
	at = J
	au = r
b:
	na = m.G1
	if na == 0 {
		goto aD
	}
	ii = av
aE:
	d1 = T
	d2 = U
	d3 = V
	cX = Q
	d4 = ii
	d5 = W
	d6 = X
	d7 = R
	d8 = Y
	d9 = S
	ea = Z
	eb = aa
	ec = ab
	ed = ac
	ee = ad
	ef = ae
	eg = af
	eh = ag
	ei = ah
	ej = ai
	ek = aj
	el = ak
	em = al
	en = am
	eo = an
	ep = ao
	eq = ap
	er = aq
	es = ar
	et = as
	eu = at
	ev = au
k:
	nc = m.G1
	if nc != 0 {
		goto aF
	}
	ij = cX
aG:
	bm = d1
	bn = d2
	bo = d3
	bp = cX
	bq = d4
	br = d5
	bs = d6
	bt = ij
	bu = d8
	bv = d9
	bw = ea
	bx = eb
	by = ec
	bz = ed
	bA = ee
	bB = ef
	bC = eg
	bD = eh
	bE = ei
	bF = ej
	bG = ek
	bH = el
	bI = em
	bJ = en
	bK = eo
	bL = ep
	bM = eq
	bN = er
	bO = es
	bP = et
	bQ = eu
	bR = ev
f:
	nd = m.G1
	if nd == 0 {
		goto aH
	}
	ew = bm
	ex = bn
	ey = bo
	aU = bp
	ik = bq
	ez = br
	eA = bs
	aV = bt
	eB = bu
	aW = bv
	eC = bw
	eD = bx
	eE = by
	eF = bz
	eG = bA
	eH = bB
	eI = bC
	eJ = bD
	eK = bE
	eL = bF
	eM = bG
	eN = bH
	eO = bI
	eP = bJ
	eQ = bK
	eR = bL
	eS = bM
	eT = bN
	eU = bO
	eV = bP
	eW = bQ
	eX = bR
aI:
	ne = m.G1
	if ne == 0 {
		goto aJ
	}
	im = ik
aK:
	in = ew
	io = ex
	ip = ey
	eY = aU
	iq = im
	ir = ez
	is = eA
	it = aV
	iu = eB
	iv = aW
	iw = eC
	ix = eD
	iy = eE
	iz = eF
	iA = eG
	iB = eH
	iC = eI
	iD = eJ
	iE = eK
	iF = eL
	iG = eM
	iH = eN
	iI = eO
	iJ = eP
	iK = eQ
	iL = eR
	iM = eS
	iN = eT
	iO = eU
	iP = eV
	iQ = eW
	iR = eX
aL:
	ng = m.G1
	if ng != 0 {
		goto aM
	}
	iS = eY
aN:
	eZ = in
	e0 = io
	e1 = ip
	e2 = eY
	e3 = iq
	e4 = ir
	e5 = is
	e6 = iS
	e7 = iu
	e8 = iv
	e9 = iw
	fa = ix
	cY = iy
	fb = iz
	fc = iA
	fd = iB
	fe = iC
	ff = iD
	fg = iE
	fh = iF
	fi = iG
	fj = iH
	fk = iI
	fl = iJ
	fm = iK
	fn = iL
	fo = iM
	fp = iN
	fq = iO
	fr = iP
	fs = iQ
	ft = iR
l:
	nh = m.G1
	if nh != 0 {
		goto aO
	}
	iT = cY + 1
aP:
	iU = eZ
	iV = e0
	iW = e1
	fu = e2
	iX = e3
	iY = e4
	iZ = e5
	i0 = e6
	i1 = e7
	i2 = e8
	i3 = e9
	fv = fa
	i4 = iT
	i5 = fb
	i6 = fc
	i7 = fd
	i8 = fe
	i9 = ff
	ja = fg
	jb = fh
	jc = fi
	jd = fj
	je = fk
	jf = fl
	jg = fm
	jh = fn
	ji = fo
	jj = fp
	jk = fq
	jl = fr
	jm = fs
	jn = ft
aQ:
	ni = m.G1
	if ni != 0 {
		goto aR
	}
	jo = fu + fv
aS:
	bS = iU
	bT = iV
	bU = iW
	cZ = fu
	bV = iX
	bW = iY
	bX = iZ
	aX = i0
	bY = i1
	aY = jo
	bZ = i3
	aZ = fv
	a0 = i4
	b0 = i5
	b1 = i6
	b2 = i7
	b3 = i8
	a1 = i9
	a2 = ja
	b4 = jb
	b5 = jc
	b6 = jd
	b7 = je
	b8 = jf
	a3 = jg
	a4 = jh
	aH = ji
	aI = jj
	aJ = jk
	b9 = jl
	ca = jm
	cb = jn
g:
	nj = m.G1
	if nj == 0 {
		goto aT
	}
	jp = bY
aU:
	nk = m.G1
	if nk == 0 {
		goto aV
	}
aW:
	fx = bS
	fy = bT
	fz = bU
	jq = bV
	jr = bW
	js = bX
	jt = aX
	ju = jp
	jv = aY
	fA = bZ
	jw = aZ
	jx = a0
	cc = b0
	jy = b1
	jz = b2
	fB = b3
	jA = a1
	jB = a2
	jC = b4
	fC = b5
	jD = b6
	jE = b7
	jF = b8
	jG = a3
	jH = a4
	jI = aH
	jJ = aI
	jK = aJ
	jL = b9
	fD = ca
	jM = cb
aX:
	no = m.G1
	if no == 0 {
		goto aY
	}
aZ:
	a5 = fx
	jN = fy
	a6 = fz
	ax = fA
	cd = cc
	fF = fB
	fG = fC
a0:
	nq = m.G1
	if nq == 0 {
		goto a1
	}
a2:
	m.StepsLeft = c
	return
p:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 124
	kC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(f)))
	kE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	kK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	kM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	kN = *(*int32)(unsafe.Add(a, uint32(f)+44))
	kO = *(*int32)(unsafe.Add(a, uint32(f)+48))
	kP = *(*int32)(unsafe.Add(a, uint32(f)+52))
	kQ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(f)+60))
	kS = *(*int32)(unsafe.Add(a, uint32(f)+64))
	kT = *(*int32)(unsafe.Add(a, uint32(f)+68))
	kU = *(*int32)(unsafe.Add(a, uint32(f)+72))
	kV = *(*int32)(unsafe.Add(a, uint32(f)+76))
	kW = *(*int32)(unsafe.Add(a, uint32(f)+80))
	kX = *(*int32)(unsafe.Add(a, uint32(f)+84))
	kY = *(*int32)(unsafe.Add(a, uint32(f)+88))
	kZ = *(*int32)(unsafe.Add(a, uint32(f)+92))
	k0 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	k1 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	k2 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	k4 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+120))
	k7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = kD
	c1 = k7
	aw = kE
	fR = kF
	fS = kG
	fT = kH
	fU = kI
	fV = kJ
	c2 = kK
	fW = kL
	fX = kM
	fY = kN
	fZ = kO
	f0 = kP
	f1 = kQ
	f2 = kR
	f3 = kS
	f4 = kT
	f5 = kU
	f6 = kV
	f7 = kW
	f8 = kX
	f9 = kY
	ga = kZ
	gb = k0
	gc = k1
	gd = k2
	ge = k3
	gf = k4
	gg = k5
	gh = k6
	goto q
c:
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nX))) = ci
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 4
	n1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cg
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ch
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+120)) = r
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 124
	m.StepsLeft = c
	return
r:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	gi = le
	goto s
t:
	lg = m.G0
	gj = lg - 16
	m.G0 = gj
	aK = *(*int32)(unsafe.Add(a, uint32(aw)))
	gk = aK + 28
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	li = lh & 254
	*(*uint8)(unsafe.Add(a, uint32(gk))) = uint8(li)
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(aw+24))) = aL
	gl = 20
	*(*uint16)(unsafe.Add(a, uint32(aK+gl))) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(aw+gl))) = aL
	gm = aK + 316
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(aK+18))))
	gp = 31
	c3 = int32(uint32(gn+gp) >> 5)
	gq = gn & gp
	gr = base.B2i32(gq == aL)
	if gr == aL {
		goto a3
	}
	gt = gr
	gu = c2
a4:
	c5 = base.B2i32(c3 == 0)
	gv = gt
	gw = gu
	aM = aK
	cj = c3
	ck = gm
	c6 = gj
	goto u
a3:
	c4 = gm + c3<<2 - 4
	gs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(gs) | int64(int32(-1)<<(uint(gq)%32)))
	gt = gs
	gu = c4
	goto a4
v:
	if c5 != 0 {
		a5 = a8
		jN = c1
		a6 = aw
		ax = aM
		cd = cj
		fF = ck
		fG = c6
		goto a0
	}
	gx = int32(*(*int16)(unsafe.Add(a, uint32(aM+16))))
	lk = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	a9 = aM + 2108
	gy = cj
	cl = ck
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gz = cl - 256
	ll = *(*int32)(unsafe.Add(a, uint32(gz)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	gA = cm & ll
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	lm = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cm & lm
	gB = 4
	c7 = a9 + gB
	ln = *(*int32)(unsafe.Add(a, uint32(c7)))
	gC = cm & ln
	*(*int32)(unsafe.Add(a, uint32(c7))) = gC
	gD = a9 + 8
	gE = cl + gB
	c8 = gy - 1
	if c8 != 0 {
		a9 = gD
		gy = c8
		cl = gE
		goto a5
	}
	gF = gD
	gG = c8
	gH = gx
	gI = gA
	gJ = gC
	gK = gE
	gL = c7
	gM = cm
	gN = 0
	gO = lk
	gP = a8 + 1336
	gQ = a8 + 552
	gR = aw + 20
	gS = aw + 24
	gT = aw + 8
	gU = aw + 12
	gV = aw + 4
	gW = aw + 18
	gX = gx << 5
	gY = aw + 17
	goto w
y:
	g1 = *(*int32)(unsafe.Add(a, uint32(cp+co<<2)))
	dx = g1
	ct = base.B2i32(g1 == -1)
	goto z
A:
	if ct != 0 {
		fx = c9
		fy = da
		fz = cn
		jq = ct
		jr = db
		js = dc
		jt = dd
		ju = de
		jv = df
		fA = dg
		jw = dh
		jx = di
		cc = dj
		jy = dk
		jz = co
		fB = cp
		jA = dl
		jB = dm
		jC = dn
		fC = do
		jD = cq
		jE = dp
		jF = dq
		jG = cr
		jH = cs
		jI = dr
		jJ = ds
		jK = dt
		jL = du
		fD = dv
		jM = dw
		goto aX
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cr)))
	lr = *(*int32)(unsafe.Add(a, uint32(cs)))
	ls = *(*int32)(unsafe.Add(a, uint32(cn)))
	lt = int32(*(*int16)(unsafe.Add(a, uint32(ls+16))))
	dy = 0
	g2 = cq
	g3 = lq
	g4 = dx ^ -1
	g5 = lr
	g6 = lt
	g7 = dy
	g8 = dy
	g9 = dy
	goto B
D:
	cu = ha
	goto E
F:
	if cu != 0 {
		bS = k
		bT = s
		bU = t
		cZ = b
		bV = cu
		bW = dz
		bX = dA
		aX = d
		bY = q
		aY = e
		bZ = u
		aZ = v
		a0 = w
		b0 = x
		b1 = h
		b2 = y
		b3 = z
		a1 = A
		a2 = B
		b4 = i
		b5 = C
		b6 = D
		b7 = l
		b8 = n
		a3 = E
		a4 = F
		aH = G
		aI = H
		aJ = I
		b9 = p
		ca = J
		cb = r
		goto g
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	hc = hb & 31
	P = hc
	o = hb
	aE = hc - 29
	goto G
H:
	switch aE {
	case 0:
		bS = k
		bT = s
		bU = t
		cZ = b
		bV = P
		bW = o
		bX = aE
		aX = d
		bY = q
		aY = e
		bZ = u
		aZ = v
		a0 = w
		b0 = x
		b1 = h
		b2 = y
		b3 = z
		a1 = A
		a2 = B
		b4 = i
		b5 = C
		b6 = D
		b7 = l
		b8 = n
		a3 = E
		a4 = F
		aH = G
		aI = H
		aJ = I
		b9 = p
		ca = J
		cb = r
		goto g
	case 1:
		goto a6
	default:
	}
	lz = base.B2i32(P == 0)
	if P == 0 {
		ew = k
		ex = s
		ey = t
		aU = b
		ik = P
		ez = o
		eA = lz
		aV = d
		eB = q
		aW = e
		eC = u
		eD = v
		eE = w
		eF = x
		eG = h
		eH = y
		eI = z
		eJ = A
		eK = B
		eL = i
		eM = C
		eN = D
		eO = l
		eP = n
		eQ = E
		eR = F
		eS = G
		eT = H
		eU = I
		eV = p
		eW = J
		eX = r
		goto aI
	}
	cv = o & 128
	goto I
a6:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(k+17))))
	hd = lx & 1
	if hd != 0 {
		dS = hd
		dT = o
		dU = aE
		dV = h
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ly = base.B2i32(b == e)
	if b == e {
		eZ = k
		e0 = s
		e1 = t
		e2 = b
		e3 = ly
		e4 = o
		e5 = aE
		e6 = d
		e7 = q
		e8 = e
		e9 = u
		fa = v
		cY = w
		fb = x
		fc = h
		fd = y
		fe = z
		ff = A
		fg = B
		fh = i
		fi = C
		fj = D
		fk = l
		fl = n
		fm = E
		fn = F
		fo = G
		fp = H
		fq = I
		fr = p
		fs = J
		ft = r
		goto l
	}
	if d != 0 {
		goto a7
	}
a8:
	he = b + 8
	*(*int32)(unsafe.Add(a, uint32(he))) = d
	in = k
	io = s
	ip = t
	eY = b
	iq = he
	ir = o
	is = aE
	it = d
	iu = q
	iv = e
	iw = u
	ix = v
	iy = w
	iz = x
	iA = h
	iB = y
	iC = z
	iD = A
	iE = B
	iF = i
	iG = C
	iH = D
	iI = l
	iJ = n
	iK = E
	iL = F
	iM = G
	iN = H
	iO = I
	iP = p
	iQ = J
	iR = r
	goto aL
a7:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto a8
J:
	if cv != 0 {
		aN = o
		aO = cv
		goto e
	}
	if P == 26 {
		goto a9
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dC&67633151 != 0 {
		goto ba
	}
bb:
	hm = 1
	ay = P - hm
	switch ay - hm {
	case 0, 1, 4, 9, 18, 26:
		aN = o
		aO = ay
	default:
		T = k
		U = s
		V = t
		Q = b
		av = P
		W = o
		X = ay
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	case 3:
		hx = P
		aP = o
		cA = ay
		cB = h
		goto O
	case 5:
		hz = P
		bd = o
		cC = ay
		cD = h
		goto Q
	case 6:
		hA = P
		aQ = o
		cE = ay
		cF = h
		goto S
	case 7:
		hD = P
		bf = o
		cI = ay
		cJ = h
		goto W
	case 8:
		hC = P
		be = o
		cG = ay
		cH = h
		goto U
	case 10:
		goto bc
	case 11:
		hI = P
		aR = o
		bg = ay
		bh = h
		goto aa
	case 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25:
		hE = P
		hF = o
		hG = ay
		hH = h
		goto Y
	}
e:
	lD = base.B2i32(P != 12)
	if P != 12 {
		O = lD
		K = aN
		L = aO
		N = h
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	lE = base.B2i32(hp&1 == 0)
	if hp&1 == 0 {
		O = lE
		K = aN
		L = aO
		N = h
		goto a
	}
	aB = b + 16
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cz & -2
	lF = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if 4294967293 < uint32(lF-1) {
		O = cz
		K = aC
		L = aB
		N = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aC+60)))
	if aG&4 != 0 {
		O = cz
		K = aC
		L = aB
		N = aG
		goto a
	}
	hq = b + 20
	if cz&1 == 0 {
		goto bd
	}
	dF = hq
be:
	lH = base.B2i32(aG&1 == 0)
	if aG&1 == 0 {
		O = lH
		K = aC
		L = aB
		N = aG
		goto a
	}
	lI = base.B2i32(dF == 0)
	if dF == 0 {
		O = lI
		K = aC
		L = aB
		N = aG
		goto a
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+17))))
	if lJ&16 != 0 {
		goto bf
	}
	hs = aC
bg:
	ht = b + 20
	lO = *(*int32)(unsafe.Add(a, uint32(ht)))
	dG = ht
	ba = hs
	dH = aB
	bb = lO
	goto K
a9:
	dB = 0
	aF = base.B2i32(b&3 == dB) & base.B2i32(b != dB)
	if aF == dB {
		goto bh
	}
	hg = o & 131072
	if hg != 0 {
		O = aF
		K = o
		L = hg
		N = h
		goto a
	}
bi:
	az = int32(uint32(o)>>12) & 31
	switch az - 1 {
	case 0, 1, 2, 3, 4, 8, 10, 11, 15:
		T = k
		U = s
		V = t
		Q = b
		av = aF
		W = o
		X = az
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	default:
		O = aF
		K = o
		L = az
		N = h
		goto a
	case 7:
		goto bj
	case 12:
		goto bk
	case 13:
		h5 = aF
		bl = o
		dQ = az
		dR = h
		goto am
	}
bh:
	hf = *(*int32)(unsafe.Add(a, uint32(b+8)))
	lB = base.B2i32(hf&67633151 == 0)
	if hf&67633151 == 0 {
		goto bi
	}
	O = aF
	K = o
	L = lB
	N = h
	goto a
bk:
	cw = base.B2i32(o&127002 != 53274)
	hj = cw | (aF ^ 1)
	if hj != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hj
		W = cw
		X = az
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	hl = base.B2i32(hk&4 == 0)
	if hk&4 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hl
		W = cw
		X = az
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = hl
	K = cw
	L = az
	N = h
	goto a
bj:
	hh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	hi = base.B2i32(hh == 0)
	if hh == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hi
		W = o
		X = az
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = hi
	K = o
	L = az
	N = h
	goto a
ba:
	cx = 1610612736
	lC = base.B2i32(dC&cx == cx)
	if dC&cx == cx {
		aN = o
		aO = lC
		goto e
	}
	goto bb
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dD = base.B2i32(cy&1 == 0)
	if cy&1 == 0 {
		aN = cy
		aO = dD
		goto e
	}
	dE = -2
	hn = *(*int32)(unsafe.Add(a, uint32(cy&dE+8)))
	ho = base.B2i32(uint32(dE) <= uint32(hn-1))
	if uint32(dE) <= uint32(hn-1) {
		T = k
		U = s
		V = t
		Q = b
		av = P
		W = ho
		X = dD
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = h
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	aN = ho
	aO = dD
	goto e
bd:
	lG = *(*int32)(unsafe.Add(a, uint32(hq)))
	dF = lG
	goto be
bf:
	m.StepsLeft = c - 1
	lK = Fn11107(m)
	a = m.M
	c = m.StepsLeft
	lL = *(*int32)(unsafe.Add(a, uint32(lK+24)))
	hr = *(*int32)(unsafe.Add(a, uint32(lL+12)))
	lM = base.B2i32(hr == b)
	if hr == b {
		O = lM
		K = aC
		L = aB
		N = aG
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aB)))
	hs = lN & -2
	goto bg
L:
	m.StepsLeft = c - 1
	Fn5650(m, b)
	a = m.M
	c = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		ce = dG
		cf = ba
		cg = dH
		ch = bb
		ci = 0
		goto c
	}
	goto M
N:
	lS = *(*int32)(unsafe.Add(a, _consts[31]))
	hv = lS + 116
	lT = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = lT + 1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lU != 0 {
		goto m
	}
	if uint32(hw) < 32768 {
		goto m
	}
	lV = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(lV)
m:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	lW = base.B2i32(bc == 0)
	if bc == 0 {
		hK = lW
		dM = ba
		hL = bc
		dN = bb
		goto ac
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cM = ba
	aA = bc
	cN = bb
	bj = lX
	goto ak
P:
	hy = base.B2i32(aP&536879104 == 0)
	if aP&536879104 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hy
		W = aP
		X = cA
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cB
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = hy
	K = aP
	L = cA
	N = cB
	goto a
R:
	dI = bd & 8192
	if dI != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dI
		W = bd
		X = cC
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cD
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = dI
	K = bd
	L = cC
	N = cD
	goto a
T:
	hB = base.B2i32(aQ&32768 == 0)
	if aQ&32768 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = hB
		W = aQ
		X = cE
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cF
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = hB
	K = aQ
	L = cE
	N = cF
	goto a
V:
	dJ = be & 16384
	if dJ != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dJ
		W = be
		X = cG
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cH
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = dJ
	K = be
	L = cG
	N = cH
	goto a
X:
	dK = bf & 1040384
	if dK != 0 {
		T = k
		U = s
		V = t
		Q = b
		av = dK
		W = bf
		X = cI
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = cJ
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	O = dK
	K = bf
	L = cI
	N = cJ
	goto a
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	hJ = aR & 8192
	if hJ != 0 {
		O = hJ
		K = aR
		L = bg
		N = bh
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if dL != 0 {
		O = dL
		K = aR
		L = bg
		N = bh
		goto a
	}
	T = k
	U = s
	V = t
	Q = b
	av = dL
	W = aR
	X = bg
	R = d
	Y = q
	S = e
	Z = u
	aa = v
	ab = w
	ac = x
	ad = bh
	ae = y
	af = z
	ag = A
	ah = B
	ai = i
	aj = C
	ak = D
	al = l
	am = n
	an = E
	ao = F
	ap = G
	aq = H
	ar = I
	as = p
	at = J
	au = r
	goto b
ad:
	hQ = hL
	hR = hK
	goto aj
af:
	m.StepsLeft = c - 1
	cL = Fn12707(m, 268)
	a = m.M
	c = m.StepsLeft
	me = base.B2i32(cL == 0)
	if cL == 0 {
		dX = me
		dY = dM
		dZ = cL
		d0 = dN
		goto ay
	}
	bi = cL
	goto ai
ag:
	hN = mb
	goto ah
al:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(cM+60))))
	if mg&2 != 0 {
		goto bl
	}
bm:
	hT = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = hT
	hU = aA + bj<<3
	*(*int32)(unsafe.Add(a, uint32(hU+16))) = cN
	hV = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	*(*int32)(unsafe.Add(a, uint32(hU+12))) = hV
	if hT == 32 {
		goto bn
	}
	dO = hV
	cO = cN
bo:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ml&128 != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	mr = base.B2i32(b == e)
	if b == e {
		bm = k
		bn = s
		bo = t
		bp = b
		bq = mr
		br = dO
		bs = aA
		bt = d
		bu = q
		bv = e
		bw = u
		bx = v
		by = w
		bz = x
		bA = cO
		bB = y
		bC = z
		bD = A
		bE = B
		bF = i
		bG = C
		bH = D
		bI = l
		bJ = n
		bK = E
		bL = F
		bM = G
		bN = H
		bO = I
		bP = p
		bQ = J
		bR = r
		goto f
	}
	if d != 0 {
		goto bq
	}
br:
	h4 = b + 8
	*(*int32)(unsafe.Add(a, uint32(h4))) = d
	d1 = k
	d2 = s
	d3 = t
	cX = b
	d4 = h4
	d5 = dO
	d6 = aA
	d7 = d
	d8 = q
	d9 = e
	ea = u
	eb = v
	ec = w
	ed = x
	ee = cO
	ef = y
	eg = z
	eh = A
	ei = B
	ej = i
	ek = C
	el = D
	em = l
	en = n
	eo = E
	ep = F
	eq = G
	er = H
	es = I
	et = p
	eu = J
	ev = r
	goto k
bl:
	hS = aA + 8
	mh = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = int32(int64(mh) | int64(int32(1)<<(uint(bj)%32)))
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	mi = *(*int32)(unsafe.Add(a, _consts[32]))
	bk = mi
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bk
	mj = *(*int32)(unsafe.Add(a, _consts[31]))
	hW = mj + 120
	aT = *(*int32)(unsafe.Add(a, uint32(hW)))
	if aT == bk {
		goto bt
	}
	hX = aT
bu:
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	mk = base.B2i32(bk != aT)
	if bk != aT {
		bk = aT
		goto bs
	}
	dO = aT
	cO = mk
	goto bo
bt:
	hX = aA
	goto bu
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = mm
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	mn = base.B2i32(cQ == cP)
	if cQ == cP {
		goto bw
	}
	hY = cQ
bx:
	*(*int32)(unsafe.Add(a, uint32(n))) = hY
	if mn == 0 {
		cP = cQ
		goto bv
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	h0 = hZ + 22
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(h0))))
	h1 = 1
	h2 = mo + h1
	*(*uint16)(unsafe.Add(a, uint32(h0))) = uint16(h2)
	mp = *(*int32)(unsafe.Add(a, uint32(hZ+32)))
	dP = mp + 24
	mq = *(*int32)(unsafe.Add(a, uint32(dP)))
	h3 = mq + h1
	*(*int32)(unsafe.Add(a, uint32(dP))) = h3
	cT = dP
	cU = h3
	cV = h2
	cW = cO
	goto j
bw:
	hY = b
	goto bx
bq:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto br
an:
	h6 = base.B2i32(bl&262144 == 0)
	if bl&262144 == 0 {
		T = k
		U = s
		V = t
		Q = b
		av = h6
		W = bl
		X = dQ
		R = d
		Y = q
		S = e
		Z = u
		aa = v
		ab = w
		ac = x
		ad = dR
		ae = y
		af = z
		ag = A
		ah = B
		ai = i
		aj = C
		ak = D
		al = l
		am = n
		an = E
		ao = F
		ap = G
		aq = H
		ar = I
		as = p
		at = J
		au = r
		goto b
	}
	h7 = h6
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn5650(m, b)
	a = m.M
	c = m.StepsLeft
	h8 = 1
	mu = m.G1
	if mu == h8 {
		ce = O
		cf = K
		cg = L
		ch = N
		ci = h8
		goto c
	}
	goto aq
ar:
	m.StepsLeft = c - 1
	mw = Fn5651(m, k, b)
	a = m.M
	c = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		ce = O
		cf = K
		cg = L
		ch = N
		ci = 2
		goto c
	}
	cR = mw
	goto as
at:
	mz = base.B2i32(cR == 0)
	if cR == 0 {
		cT = mz
		cU = K
		cV = L
		cW = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	mA = base.B2i32(b == e)
	if b == e {
		bm = k
		bn = s
		bo = t
		bp = b
		bq = mA
		br = K
		bs = L
		bt = d
		bu = q
		bv = e
		bw = u
		bx = v
		by = w
		bz = x
		bA = N
		bB = y
		bC = z
		bD = A
		bE = B
		bF = i
		bG = C
		bH = D
		bI = l
		bJ = n
		bK = E
		bL = F
		bM = G
		bN = H
		bO = I
		bP = p
		bQ = J
		bR = r
		goto f
	}
	if d != 0 {
		goto by
	}
bz:
	h9 = b + 8
	*(*int32)(unsafe.Add(a, uint32(h9))) = d
	d1 = k
	d2 = s
	d3 = t
	cX = b
	d4 = h9
	d5 = K
	d6 = L
	d7 = d
	d8 = q
	d9 = e
	ea = u
	eb = v
	ec = w
	ed = x
	ee = N
	ef = y
	eg = z
	eh = A
	ei = B
	ej = i
	ek = C
	el = D
	em = l
	en = n
	eo = E
	ep = F
	eq = G
	er = H
	es = I
	et = p
	eu = J
	ev = r
	goto k
by:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = e
	goto bz
av:
	ia = 0
	mC = m.G1
	if mC == 2 {
		goto bA
	}
	dW = 25292475
	cS = ia
bB:
	mJ = m.G1
	if mJ == 2 {
		goto bC
	}
	ic = ia
bD:
	mQ = m.G1
	if mQ == 0 {
		goto bE
	}
bF:
	mS = m.G1
	ie = 0
	if base.B2i32(mS == ie)|base.B2i32(ic == ie) != 0 {
		goto bG
	}
bH:
	mU = m.G1
	if mU == 0 {
		goto bI
	}
bJ:
	m4 = m.G1
	if m4 == 1 {
		ce = dS
		cf = dT
		cg = dU
		ch = dV
		ci = 3
		goto c
	}
	goto aw
bA:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(ib)))
	mI = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	dW = mH
	cS = mI
	goto bB
bK:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = 0
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = dW
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = cS
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 8
	goto bJ
bC:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	ic = mP
	goto bD
bE:
	mR = m.G0
	id = mR - 16
	m.G0 = id
	*(*int32)(unsafe.Add(a, uint32(id)+12)) = cS
	goto bF
bG:
	m.StepsLeft = c - 1
	Fn5079(m, dW, cS)
	a = m.M
	c = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		goto bK
	}
	goto bH
bI:
	m.StepsLeft = c - 1
	Fn5082(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = c - 1
	Fn5602(m)
	a = m.M
	c = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		ce = dX
		cf = dY
		cg = dZ
		ch = d0
		ci = 4
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bS = k
	bT = s
	bU = t
	cZ = b
	bV = cT
	bW = cU
	bX = cV
	aX = d
	bY = q
	aY = e
	bZ = u
	aZ = v
	a0 = w
	b0 = x
	b1 = cW
	b2 = y
	b3 = z
	a1 = A
	a2 = B + 1
	b4 = i
	b5 = C
	b6 = D
	b7 = l
	b8 = n
	a3 = E
	a4 = F
	aH = G
	aI = H
	aJ = I
	b9 = p
	ca = J
	cb = r
	goto g
aD:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	nb = base.B2i32(Q == S)
	if Q == S {
		bm = T
		bn = U
		bo = V
		bp = Q
		bq = nb
		br = W
		bs = X
		bt = R
		bu = Y
		bv = S
		bw = Z
		bx = aa
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		bF = ai
		bG = aj
		bH = ak
		bI = al
		bJ = am
		bK = an
		bL = ao
		bM = ap
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		goto f
	}
	if R != 0 {
		goto bL
	}
bM:
	ih = Q + 8
	*(*int32)(unsafe.Add(a, uint32(ih))) = R
	ii = ih
	goto aE
bL:
	*(*int32)(unsafe.Add(a, uint32(R+4))) = S
	goto bM
aF:
	ij = d7
	goto aG
aH:
	iU = bm
	iV = bn
	iW = bo
	fu = bp
	iX = bq
	iY = br
	iZ = bs
	i0 = bt
	i1 = bu
	i2 = bv
	i3 = bw
	fv = bx
	i4 = by
	i5 = bz
	i6 = bA
	i7 = bB
	i8 = bC
	i9 = bD + 1
	ja = bE
	jb = bF
	jc = bG
	jd = bH
	je = bI
	jf = bJ
	jg = bK
	jh = bL
	ji = bM
	jj = bN
	jk = bO
	jl = bP
	jm = bQ
	jn = bR
	goto aQ
aJ:
	nf = base.B2i32(aU == aW)
	if aU == aW {
		eZ = ew
		e0 = ex
		e1 = ey
		e2 = aU
		e3 = nf
		e4 = ez
		e5 = eA
		e6 = aV
		e7 = eB
		e8 = aW
		e9 = eC
		fa = eD
		cY = eE
		fb = eF
		fc = eG
		fd = eH
		fe = eI
		ff = eJ
		fg = eK
		fh = eL
		fi = eM
		fj = eN
		fk = eO
		fl = eP
		fm = eQ
		fn = eR
		fo = eS
		fp = eT
		fq = eU
		fr = eV
		fs = eW
		ft = eX
		goto l
	}
	if aV != 0 {
		goto bN
	}
bO:
	il = aU + 8
	*(*int32)(unsafe.Add(a, uint32(il))) = aV
	im = il
	goto aK
bN:
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = aW
	goto bO
aM:
	iS = it
	goto aN
aO:
	iT = cY
	goto aP
aR:
	jo = i2
	goto aS
aT:
	fw = int32(uint32(bY) >> 1)
	if fw != 0 {
		k = bS
		s = bT
		t = bU
		b = cZ + aZ
		ha = bV
		dz = bW
		dA = bX
		d = aX
		q = fw
		e = aY
		u = bZ
		v = aZ
		w = a0
		x = b0
		h = b1
		y = b2
		z = b3
		A = a1
		B = a2
		i = b4
		C = b5
		D = b6
		l = b7
		n = b8
		E = a3
		F = a4
		G = aH
		H = aI
		I = aJ
		p = b9
		J = ca
		r = cb
		goto C
	}
	jp = fw
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(a4))) = aY
	*(*int32)(unsafe.Add(a, uint32(a3))) = aX
	nl = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a1 + nl
	nm = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = a0 + nm
	nn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a2 + nn
	goto aW
aY:
	fE = jz + 1
	np = base.B2i32(fE != cc)
	if fE != cc {
		c9 = fx
		da = fy
		cn = fz
		gZ = np
		g0 = jq
		db = jr
		dc = js
		dd = jt
		de = ju
		df = jv
		dg = fA
		dh = jw
		di = jx
		dj = cc
		dk = jy
		co = fE
		cp = fB
		dl = jA
		dm = jB
		dn = jC
		do = fC
		cq = jD + fD
		dp = jE
		dq = jF
		cr = jG
		cs = jH
		dr = jI
		ds = jJ
		dt = jK
		du = jL
		dv = fD
		dw = jM
		goto x
	}
	goto aZ
a1:
	jO = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	if jO != 0 {
		goto bP
	}
bQ:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ax+28))))
	if jP&24 == 0 {
		goto h
	}
	if cd != 0 {
		goto bR
	}
	fM = jP & 239
n:
	nA = fM & 247
	*(*uint8)(unsafe.Add(a, uint32(ax+28))) = uint8(nA)
h:
	nB = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(jN+68)))
	if nC == 0 {
		goto bS
	}
bT:
	ke = 20
	kf = ax + ke
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(kf))))
	kg = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	nE = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	nF = nD + (kg + nE)
	*(*uint16)(unsafe.Add(a, uint32(kf))) = uint16(nF)
	nG = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	kh = nG + ke
	nH = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kg + nH
	nI = *(*int32)(unsafe.Add(a, uint32(a5+552)))
	if nI == 0 {
		goto d
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(a5+476)))
	if nJ != 0 {
		goto d
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a5+1332)))
	kj = *(*int32)(unsafe.Add(a, _consts[33]))
	if kj == 0 {
		goto bU
	}
	km = kj
bV:
	nK = *(*int32)(unsafe.Add(a, uint32(km+328)))
	if nK == a5 {
		goto o
	}
i:
	nL = *(*int32)(unsafe.Add(a, _consts[34]))
	kn = nL + 8
	ko = kn
bW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if kn == c0 {
		goto o
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c0+60)))
	if nM != a5 {
		ko = c0
		goto bW
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c0-268)))
	fO = *(*int32)(unsafe.Add(a, uint32(nN+20)))
	kp = fO + 244
	nO = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = int32(int64(nO) | int64(int32(1)<<(uint(ki)%32)))
	kq = *(*int32)(unsafe.Add(a, uint32(fO+228)))
	if kq == 0 {
		goto bX
	}
	kt = kq
bY:
	ku = kt + 16
	nP = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = nP | 4
d:
	m.G0 = fG + 16
	goto a2
bP:
	nr = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	*(*int32)(unsafe.Add(a, uint32(jO+4))) = nr
	goto bQ
bZ:
	if fL != 0 {
		goto h
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ax+28))))
	fM = nz
	goto n
bR:
	a7 = 0
	if cd != 1 {
		goto b0
	}
	j3 = a7
	j4 = a7
	j5 = a7
b1:
	fK = j3 << 2
	j6 = fK + (ax + 1340)
	nw = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(fK+fF)))
	j8 = nw & j7
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8
	j9 = ax + 1596 + fK
	nx = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = nx & j7
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	fL = ka | j4
	kb = j8 | j5
b2:
	if kb != 0 {
		goto bZ
	}
	kc = ax + 28
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = ny & -17
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(kd)
	if fL == 0 {
		fM = kd
		goto n
	}
	goto h
b0:
	aD = ax
	jQ = a7
	jR = a7
	jS = a7
b3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jT = aD + 1340
	ns = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(aD+316)))
	jV = jU & ns
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV
	jW = aD + 1596
	nt = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = jU & nt
	*(*int32)(unsafe.Add(a, uint32(jW))) = jX
	jY = aD + 1344
	nu = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aD+320)))
	j0 = jZ & nu
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0
	j1 = aD + 1600
	nv = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = jZ & nv
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2
	fH = j2 | (jR | jX)
	fI = j0 | (jV | jS)
	fJ = jQ + 2
	if cd&4094 != fJ {
		aD = aD + 8
		jQ = fJ
		jR = fH
		jS = fI
		goto b3
	}
	if cd&1 == 0 {
		fL = fH
		kb = fI
		goto b2
	}
	j3 = fJ
	j4 = fH
	j5 = fI
	goto b1
bS:
	base.MemoryCopy(m, fF, ax+572, int32(256))
	goto bT
o:
	nQ = m.G0
	fP = nQ - 16
	m.G0 = fP
	nR = 28514884
	nS = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = int32(int64(nS) | int64(int32(1)<<(uint(ki)%32)))
	nT = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = c - 1
	fQ = Fn11109(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fP)+12)) = fQ
	if fQ == 0 {
		goto b4
	}
	kv = fQ
b5:
	kw = 16
	kx = kv + kw
	nV = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = nV | 4
	m.G0 = fP + kw
	goto d
bU:
	fN = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = fN
	if fN == 0 {
		goto i
	}
	kk = *(*int32)(unsafe.Add(a, uint32(fN+28)))
	if kk == 0 {
		goto i
	}
	kl = *(*int32)(unsafe.Add(a, uint32(kk+12)))
	if kl == 0 {
		goto i
	}
	km = kl
	goto bV
bX:
	kr = *(*int32)(unsafe.Add(a, uint32(fO+232)))
	if kr == 0 {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(kr+24)))
	if ks == 0 {
		goto d
	}
	kt = ks
	goto bY
b4:
	m.StepsLeft = c - 1
	nU = Fn8353(m, nT)
	a = m.M
	c = m.StepsLeft
	kv = nU
	goto b5
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eK, eL, eM, eN, eO, x, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, d, J, c, z, Y, R, ct int32
	var cu, cv, by, cw, Z, bz, az, aa, ab, ac, aA, e7, e8, e9, fa, fb int32
	var fc, fd, h, fe, ff, cx, ad, bA, cy, fg, fh, cz, aB, bB, aC, e int32
	var fi, cA, fj, fk, f, fl, fm, cB, cC, cD, cE, cF, fn, cG, fo, fp int32
	var bC, aD, bD, bE, aE, fq, fr, cH, fs, g, ft, fu, cI, cJ, bF, fv int32
	var fw, cK, cL, cM, fx, aF, bG, bH, i, fy, cN, B, cO, cP, cQ, H int32
	var cR, cS, cT, N, cU, fz, cV, cW, fA, ae, fB, fC, cX, cY, fD, fE int32
	var fF, bI, cZ, fG, aG, O, aH, aI, I, fH, c0, fI, fJ, af, fK, bJ int32
	var c1, fL, fM, aJ, aK, bK, fN, fO, fP, fQ, fR, fS, fT, fU, c2, aL int32
	var aM, aN, fV, c3, fW, fX, ag, fY, bL, fZ, f0, aO, aP, aQ, ah, f1 int32
	var c4, f2, f3, ai, f4, bM, c5, c6, c7, f5, c8, bN, c9, aR, da, db int32
	var bO, bP, bQ, bR, bS, f6, dc, dd, de, df, bT, S, aS, T, f7, dg int32
	var f8, f9, aj, ga, gb, dh, di, dj, bU, bV, gc, bW, bX, bY, dk, dl int32
	var dm, aT, aU, aV, aW, bZ, U, gd, ge, gf, ak, gg, b0, dn, do, dp int32
	var gh, gi, gj, C, aX, V, aY, aZ, gk, dq, dr, gl, gm, al, gn, ds int32
	var gp, gq, a0, a1, am, gr, dt, gs, gt, an, gu, du, gv, gw, a2, a3 int32
	var a4, gx, dv, gy, gz, ao, gA, dw, dx, b1, gB, dy, dz, dA, dB, dC int32
	var dD, dE, b2, D, E, F, G, gC, gD, gE, a5, a6, a7, gF, dF, gG int32
	var gH, W, gI, dG, b3, dH, dI, dJ, gJ, dK, b4, dL, gK, gL, dM, a8 int32
	var b5, ap, aq, gM, gN, gO, K, gP, dN, gQ, dO, dP, dQ, ar, a9, b6 int32
	var gR, dR, dS, dT, ba, bb, gS, gT, gU, dU, gV, gW, as, gX, gY, dV int32
	var dW, gZ, b7, g0, b8, b9, dX, dY, bc, bd, be, bf, bg, g1, g2, g3 int32
	var L, g4, ca, dZ, d0, d1, d2, d3, g5, at, cb, bh, g6, d4, g7, d5 int32
	var d6, d7, d8, d9, cc, cd, bi, bj, P, g8, ea, bk, bl, g9, eb, ha int32
	var ce, hb, bm, au, av, hc, hd, he, hf, ec, ed, cf, cg, hg, hh, hi int32
	var bn, bo, hj, ee, hk, hl, aw, hm, ef, ch, eg, eh, ei, ej, ek, el int32
	var em, ci, en, hn, eo, ho, hp, bp, bq, Q, hq, ep, hr, hs, X, ht int32
	var hu, eq, cj, ck, er, es, br, bs, cl, et, eu, hv, hw, hx, hy, hz int32
	var hA, ax, hB, hC, ay, ev, hD, cm, hE, cn, co, cp, ew, ex, ey, cq int32
	var cr, ez, cs, eA, hF, hG, hH, bt, hI, eB, eC, hJ, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, hK, hL, hM, hN, hO, hP, y int32
	var hQ, hR, hS int32
	var eD, eE, bu, eF, bv, eG, eH, bw, eI, bx, eJ int64
	A = 0
	eK = m.G1
	if eK == 2 {
		goto l
	}
	d = l0
	J = l1
	c = l2
	z = l3
	Y = l4
	R = l5
	ct = A
	cu = A
	cv = A
	by = A
	cw = A
	Z = A
	bz = A
	az = A
	aa = A
	ab = A
	ac = A
	aA = A
m:
	e7 = m.G1
	if e7 == 2 {
		goto n
	}
	h = A
o:
	fe = m.G1
	if fe == 0 {
		goto p
	}
	aB = ct
	bB = cu
	aC = cv
	e = cw
q:
	fi = m.G1
	cA = 0
	if base.B2i32(fi == cA)|base.B2i32(h == cA) != 0 {
		goto r
	}
	f = bz
s:
	fl = m.G1
	if fl == 0 {
		goto t
	}
	aD = aB
	bD = bB
	bE = aC
	aE = by
u:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	g = az
w:
	ft = m.G1
	if ft == 0 {
		goto x
	}
	aF = aD
	bG = bD
	bH = bE
	i = aA
y:
	fy = m.G1
	if fy == 0 {
		goto z
	}
	B = aF
	cO = bH
	cP = ab
A:
	cQ = bG
	H = cO
	cR = aE
	cS = Z
	cT = aa
	N = cP
	cU = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if fz == 0 {
		goto C
	}
	aG = cQ
	O = cR
	aH = cS
	aI = cT
	I = cU
D:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	af = aG
F:
	fK = m.G1
	if fK == 0 {
		goto G
	}
	aJ = af
	aK = aH
	bK = aI
H:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	fP = m.G1
	if fP == 0 {
		goto K
	}
	aL = aJ
	aM = aK
	aN = bK
L:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	ag = aL
N:
	fY = m.G1
	if fY == 0 {
		goto O
	}
	aO = ag
	aP = O
	aQ = aM
	ah = aN
P:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	ai = aO
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	bO = ai
	bP = H
	bQ = aP
	bR = aQ
	bS = N
T:
	f6 = m.G1
	if f6 == 0 {
		dC = B
		dD = bO
		dE = bP
		b2 = bQ
		D = bR
		E = ah
		F = bS
		G = I
		goto U
	}
	dc = B
	dd = bO
	de = bP
	df = bQ
	bT = bR
	S = ah
	aS = bS
	T = I
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	aT = dc
	aU = dd
	aV = de
	aW = df
	bZ = bT
	U = aS
X:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
	ak = aV
Z:
	gg = m.G1
	if gg == 0 {
		goto aa
	}
	C = aT
	aX = aU
	V = ak
	aY = aW
	aZ = bZ
ab:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
	al = aX
ad:
	gn = m.G1
	if gn == 0 {
		goto ae
	}
	a0 = al
	a1 = aY
	am = aZ
af:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
	an = a0
ah:
	gu = m.G1
	if gu == 0 {
		goto ai
	}
	a2 = an
	a3 = V
	a4 = a1
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
	ao = a3
al:
	gA = m.G1
	if gA == 0 {
		goto am
	}
	dz = C
	dA = a2
	dB = a4
an:
	dC = dz
	dD = dA
	dE = ao
	b2 = dB
	D = am
	E = S
	F = U
	G = T
U:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
	a5 = dC
	a6 = dD
	a7 = dE
ap:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(h == 10) != 0 {
		goto aq
	}
	W = a5
ar:
	gI = m.G1
	if gI == 0 {
		goto as
	}
	a8 = W
	b5 = a6
	ap = a7
	aq = b2
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 11) != 0 {
		goto au
	}
	K = a8
av:
	gP = m.G1
	if gP == 0 {
		goto aw
	}
	ar = K
	a9 = b5
	b6 = ap
ax:
	gR = m.G1
	if gR == 0 {
		goto ay
	}
	ba = a9
	bb = b6
az:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(h == 12) != 0 {
		goto aA
	}
aB:
	gU = m.G1
	if gU == 0 {
		goto aC
	}
	bc = ar
	bd = ba
	be = bb
	bf = aq
	bg = f
aD:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 13) != 0 {
		goto aE
	}
	L = bc
aF:
	g4 = m.G1
	if g4 == 0 {
		goto aG
	}
	d6 = L
	d7 = bd
	d8 = be
	d9 = bf
aH:
	cc = d6
	cd = d7
	bi = d8
	bj = d9
	P = bg
b:
	g8 = m.G1
	if g8 == 0 {
		goto aI
	}
	bk = cc
	bl = cd
aJ:
	g9 = m.G1
	if g9 == 0 {
		goto aK
	}
	bm = bl
	au = bi
	av = bj
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 14) != 0 {
		goto aM
	}
aN:
	he = m.G1
	if he == 0 {
		goto aO
	}
	ed = bm
	cf = au
	cg = av
aP:
	hg = m.G1
	if hg == 0 {
		goto aQ
	}
	bn = bk
	bo = ed
aR:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 15) != 0 {
		goto aS
	}
	aw = bn
aT:
	hm = m.G1
	if hm == 0 {
		goto aU
	}
	ei = bo
	ej = cf
	ek = cg
aV:
	el = aw
	em = ei
	ci = ej
	en = ek
aW:
	hn = m.G1
	if hn == 0 {
		goto aX
	}
	bp = el
	bq = em
	Q = en
aY:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(h == 16) != 0 {
		goto aZ
	}
	X = bp
a0:
	ht = m.G1
	hu = m.G1
	if hu != 0 {
		goto a1
	}
	eq = 8
	cj = z + 12
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(X+eq))) = ck
	er = 4
	*(*int32)(unsafe.Add(a, uint32(ck+er))) = X
	*(*int32)(unsafe.Add(a, uint32(cj))) = g
	*(*int32)(unsafe.Add(a, uint32(g+eq))) = X
	*(*int32)(unsafe.Add(a, uint32(X+er))) = g
	es = *(*int32)(unsafe.Add(a, uint32(J+56)))
	br = es
	bs = ck
	cl = cj
	et = base.B2i32(es == 0)
a2:
	if et != 0 {
		goto a3
	}
	eu = 1
a4:
	if eu != 0 {
		goto a5
	}
a6:
	hy = m.G1
	if hy == 0 {
		goto a7
	}
	cq = c
	cr = br
	ez = bs
	cs = cl
	eA = Q
a8:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(h == 18) != 0 {
		goto a9
	}
	bt = d
ba:
	hI = m.G1
	if hI == 0 {
		goto bb
	}
c:
	hJ = m.G1
	if hJ == 0 {
		goto bc
	}
bd:
	m.StepsLeft = b
	return
l:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 72
	eO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(x)))
	eQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+48))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+60))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = eP
	J = e6
	c = eQ
	z = eR
	Y = eS
	R = eT
	ct = eU
	cu = eV
	cv = eW
	by = eX
	cw = eY
	Z = eZ
	bz = e0
	az = e1
	aa = e2
	ab = e3
	ac = e4
	aA = e5
	goto m
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = w
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = v
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 72
	m.StepsLeft = b
	return
n:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	h = fd
	goto o
p:
	ff = m.G0
	cx = ff - 192
	m.G0 = cx
	ad = 0
	bA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bA - -64))) = ad
	*(*int32)(unsafe.Add(a, uint32(bA+24))) = 27750956
	*(*int32)(unsafe.Add(a, uint32(bA+8))) = 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fg = base.B2i32(cy&16 == ad)
	if cy&16 == ad {
		goto be
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cz = fh
bf:
	aB = cz + 44
	bB = fg
	aC = ad
	e = cx
	goto q
be:
	cz = ad
	goto bf
r:
	m.StepsLeft = b - 1
	fj = Fn6752(m, aB, 36)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		j = c
		k = aB
		l = bB
		n = aC
		o = by
		p = Z
		q = bz
		r = az
		s = aa
		t = ab
		u = ac
		v = aA
		w = 0
		goto a
	}
	f = fj
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	fm = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = fm + 68
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD
	eD = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = eD
	cE = 16
	*(*int64)(unsafe.Add(a, uint32(f+cE))) = eD
	*(*int32)(unsafe.Add(a, uint32(f+12))) = cC
	cF = f + 32
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	cG = fn & 192
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(cG)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fo&cE != 0 {
		goto bg
	}
	bC = aC
bh:
	aD = bC + 44
	bD = cG
	bE = bC
	aE = cD
	goto u
bg:
	fp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bC = fp
	goto bh
v:
	m.StepsLeft = b - 1
	fr = Fn6752(m, aD, 36)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fs = m.G1
	if fs == cH {
		j = c
		k = aD
		l = bD
		n = bE
		o = aE
		p = Z
		q = f
		r = az
		s = aa
		t = ab
		u = ac
		v = aA
		w = cH
		goto a
	}
	g = fr
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	fu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cI = fu + 68
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + 1
	bF = g + 32
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	fw = fv & 192
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fw)
	cK = 24
	eE = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+cK))) = eE
	*(*int64)(unsafe.Add(a, uint32(g+16))) = eE
	cL = g + 12
	*(*int32)(unsafe.Add(a, uint32(cL))) = cJ
	cM = J + cK
	fx = *(*int32)(unsafe.Add(a, uint32(cM)))
	aF = base.B2i32(fx == 0)
	bG = cL
	bH = bF
	i = cM
	goto y
z:
	if aF != 0 {
		dc = aF
		dd = bG
		de = bH
		df = aE
		bT = Z
		S = aa
		aS = ab
		T = ac
		goto V
	}
	cN = 0
	B = z + 12
	cO = cN
	cP = cN
	goto A
C:
	cV = 4
	cW = c + cV
	fA = *(*int32)(unsafe.Add(a, uint32(cW)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+cV)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ae+86))))
	if fB&32 != 0 {
		goto bi
	}
bj:
	bu = *(*int64)(unsafe.Add(a, uint32(ae+16)))
	cX = base.I32_wrap_i64(bu)
	eF = bu & 1
	if eF == 0 {
		goto bk
	}
	cY = ae + 17
bl:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fD&64 == 0 {
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if eF == 0 {
		goto bm
	}
	if bu&16384 == 0 {
		bI = 0
		goto e
	}
	bI = base.I32_wrap_i64(int64(uint64(bu)>>40))&255 - 1
e:
	if fE-bI == 1 {
		cZ = 30
		goto bn
	}
d:
	cZ = 28
bn:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = 4294967303
	aG = cZ
	O = cW
	aH = fG
	aI = fA
	I = e + 144
	goto D
bi:
	fC = *(*int32)(unsafe.Add(a, uint32(ae+108)))
	if fC != d {
		goto d
	}
	goto bj
bk:
	cY = cX
	goto bl
bm:
	fF = *(*int32)(unsafe.Add(a, uint32(cX+20)))
	bI = fF
	goto e
E:
	c0 = 2
	m.StepsLeft = b - 1
	fI = Fn6751(m, d, aH, aI, aG, c0, I)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		j = c
		k = B
		l = aG
		n = H
		o = O
		p = aH
		q = f
		r = g
		s = aI
		t = N
		u = I
		v = i
		w = c0
		goto a
	}
	af = fI
	goto F
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = af
	c1 = J + 28
	fL = *(*int32)(unsafe.Add(a, uint32(c1)))
	fM = *(*int32)(unsafe.Add(a, uint32(H+fL)))
	aJ = c1
	aK = fM
	bK = bJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn6796(m, d, aK, z, Y, R)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		j = c
		k = B
		l = aJ
		n = H
		o = O
		p = aK
		q = f
		r = g
		s = bK
		t = N
		u = I
		v = i
		w = 3
		goto a
	}
	goto J
K:
	fQ = *(*int32)(unsafe.Add(a, uint32(O)))
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fT = *(*int32)(unsafe.Add(a, uint32(H+fS)))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	if fU == 140 {
		goto bo
	}
	c2 = 7
bp:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = c2
	aL = e + 128
	aM = fR
	aN = fQ
	goto L
bo:
	c2 = 15
	goto bp
M:
	c3 = 1
	m.StepsLeft = b - 1
	fW = Fn6751(m, d, aM, aN, 64, c3, aL)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == c3 {
		j = c
		k = B
		l = aL
		n = H
		o = O
		p = aM
		q = f
		r = g
		s = aN
		t = N
		u = I
		v = i
		w = 4
		goto a
	}
	ag = fW
	goto N
O:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = bL
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(bL+4))) = ag
	fZ = *(*int32)(unsafe.Add(a, uint32(O)))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = f
	aO = fZ
	aP = f0
	aQ = e + 112
	ah = bL
	goto P
Q:
	c4 = 1
	m.StepsLeft = b - 1
	f2 = Fn6751(m, d, aP, aO, 21, c4, aQ)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == c4 {
		j = c
		k = B
		l = aO
		n = H
		o = aP
		p = aQ
		q = f
		r = g
		s = ah
		t = N
		u = I
		v = i
		w = 5
		goto a
	}
	ai = f2
	goto R
S:
	bM = ai + 8
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = c5
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	c6 = 4
	*(*int32)(unsafe.Add(a, uint32(c5+c6))) = ai
	c7 = f + 28
	f5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 1
	bN = f5 + c8
	*(*int32)(unsafe.Add(a, uint32(c7))) = bN
	c9 = H + c6
	aR = N + c8
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	db = base.B2i32(uint32(aR) < uint32(da))
	if uint32(aR) < uint32(da) {
		cQ = db
		H = c9
		cR = bN
		cS = bM
		cT = ah
		N = aR
		cU = I
		goto B
	}
	bO = db
	bP = c9
	bQ = bN
	bR = bM
	bS = aR
	goto T
W:
	dg = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(c+dg)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+dg)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aj+86))))
	if ga&32 != 0 {
		goto bq
	}
br:
	bv = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	dh = base.I32_wrap_i64(bv)
	eG = bv & 1
	if eG == 0 {
		goto bs
	}
	di = aj + 17
bt:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	bU = base.B2i32(dj&64 == 0)
	if dj&64 == 0 {
		bX = bU
		bY = aS
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if eG == 0 {
		goto bu
	}
	if bv&16384 == 0 {
		bW = 0
		goto g
	}
	bW = base.I32_wrap_i64(int64(uint64(bv)>>40))&255 - 1
g:
	if bV-bW == 1 {
		dk = bU
		dl = bV
		dm = 30
		goto bv
	}
	bX = bU
	bY = bV
f:
	dk = bX
	dl = bY
	dm = 28
bv:
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 4294967303
	aT = dm
	aU = f9
	aV = f8
	aW = e + 96
	bZ = dk
	U = dl
	goto X
bq:
	gb = *(*int32)(unsafe.Add(a, uint32(aj+108)))
	if gb != d {
		bX = bT
		bY = aS
		goto f
	}
	goto br
bs:
	di = dh
	goto bt
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(dh+20)))
	bW = gc
	goto g
Y:
	m.StepsLeft = b - 1
	ge = Fn6751(m, d, aU, aV, aT, 2, aW)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		j = c
		k = aT
		l = aU
		n = aV
		o = aW
		p = bZ
		q = f
		r = g
		s = S
		t = U
		u = T
		v = i
		w = 6
		goto a
	}
	ak = ge
	goto Z
aa:
	b0 = z + 12
	dn = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = dn
	*(*int32)(unsafe.Add(a, uint32(b0))) = ak
	do = 4
	*(*int32)(unsafe.Add(a, uint32(dn+do))) = ak
	dp = c + do
	gh = *(*int32)(unsafe.Add(a, uint32(dp)))
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	gj = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = gj
	C = b0
	aX = gh
	V = dp
	aY = gi
	aZ = e + 80
	goto ab
ac:
	dq = 7
	dr = 1
	m.StepsLeft = b - 1
	gl = Fn6751(m, d, aY, aX, dq, dr, aZ)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == dr {
		j = c
		k = C
		l = aX
		n = V
		o = aY
		p = aZ
		q = f
		r = g
		s = S
		t = U
		u = T
		v = i
		w = dq
		goto a
	}
	al = gl
	goto ad
ae:
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = ds
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	*(*int32)(unsafe.Add(a, uint32(ds+4))) = al
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	a0 = gp
	a1 = gq
	am = e - -64
	goto af
ag:
	dt = 1
	m.StepsLeft = b - 1
	gs = Fn6751(m, d, a1, a0, 64, dt, am)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == dt {
		j = c
		k = C
		l = a0
		n = V
		o = a1
		p = am
		q = f
		r = g
		s = S
		t = U
		u = T
		v = i
		w = 8
		goto a
	}
	an = gs
	goto ah
ai:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(an+8))) = du
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	*(*int32)(unsafe.Add(a, uint32(du+4))) = an
	gv = *(*int32)(unsafe.Add(a, uint32(V)))
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	a2 = gw
	a3 = gv
	a4 = e + 48
	goto aj
ak:
	dv = 1
	m.StepsLeft = b - 1
	gy = Fn6751(m, d, a2, a3, 21, dv, a4)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == dv {
		j = c
		k = C
		l = a2
		n = a3
		o = a4
		p = am
		q = f
		r = g
		s = S
		t = U
		u = T
		v = i
		w = 9
		goto a
	}
	ao = gy
	goto al
am:
	dw = ao + 8
	dx = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(dx+4))) = ao
	b1 = f + 28
	gB = *(*int32)(unsafe.Add(a, uint32(b1)))
	dy = gB + 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dy
	dz = b1
	dA = dy
	dB = dw
	goto an
ao:
	gD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	a5 = gD
	a6 = e + 32
	a7 = gE
	goto ap
aq:
	dF = 1
	m.StepsLeft = b - 1
	gG = Fn6751(m, d, a7, a5, 23, dF, a6)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == dF {
		j = c
		k = a5
		l = a6
		n = a7
		o = b2
		p = D
		q = f
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 10
		goto a
	}
	W = gG
	goto ar
as:
	dG = 8
	b3 = z + 12
	dH = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(W+dG))) = dH
	dI = 4
	*(*int32)(unsafe.Add(a, uint32(dH+dI))) = W
	*(*int32)(unsafe.Add(a, uint32(b3))) = f
	*(*int32)(unsafe.Add(a, uint32(f+dG))) = W
	dJ = g + 28
	gJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	*(*int32)(unsafe.Add(a, uint32(W+dI))) = f
	b4 = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	gK = base.B2i32(dL&16 == b4)
	if dL&16 == b4 {
		goto bw
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dM = gL
bx:
	a8 = dM + 44
	b5 = gK
	ap = b3
	aq = dK
	goto at
bw:
	dM = b4
	goto bx
au:
	m.StepsLeft = b - 1
	gN = Fn6752(m, a8, 20)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = c
		k = a8
		l = b5
		n = ap
		o = aq
		p = D
		q = f
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 11
		goto a
	}
	K = gN
	goto av
aw:
	*(*int64)(unsafe.Add(a, uint32(K))) = 4
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(K+16))) = dN
	gQ = 16384
	*(*uint16)(unsafe.Add(a, uint32(K+12))) = uint16(gQ)
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	dP = K + 8
	*(*int32)(unsafe.Add(a, uint32(dP))) = dO
	*(*int32)(unsafe.Add(a, uint32(dO+4))) = K
	dQ = *(*int32)(unsafe.Add(a, uint32(J+40)))
	ar = dQ
	a9 = base.B2i32(dQ == dN)
	b6 = dP
	goto ax
ay:
	if a9 != 0 {
		cc = ar
		cd = a9
		bi = b6
		bj = aq
		P = f
		goto b
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dR
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = eH
	dS = e + 176
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = dR
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = eH
	dT = e + 160
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = dT
	ba = dS
	bb = dT
	goto az
aA:
	m.StepsLeft = b - 1
	Fn7056(m, d, ar, z, ba, bb, R, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		j = c
		k = ar
		l = ba
		n = bb
		o = aq
		p = D
		q = f
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 12
		goto a
	}
	goto aB
aC:
	dU = 4
	gV = *(*int32)(unsafe.Add(a, uint32(c+dU)))
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(d+dU)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(as+86))))
	if gX&32 != 0 {
		goto by
	}
bz:
	bw = *(*int64)(unsafe.Add(a, uint32(as+16)))
	dV = base.I32_wrap_i64(bw)
	eI = bw & 1
	if eI == 0 {
		goto bA
	}
	dW = as + 17
bB:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if gZ&64 == 0 {
		b9 = f
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if eI == 0 {
		goto bC
	}
	if bw&16384 == 0 {
		b8 = 0
		goto i
	}
	b8 = base.I32_wrap_i64(int64(uint64(bw)>>40))&255 - 1
i:
	if b7-b8 == 1 {
		dX = b7
		dY = 30
		goto bD
	}
	b9 = b7
h:
	dX = b9
	dY = 28
bD:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967303
	bc = dY
	bd = gW
	be = gV
	bf = e + 16
	bg = dX
	goto aD
by:
	gY = *(*int32)(unsafe.Add(a, uint32(as+108)))
	if gY != d {
		b9 = f
		goto h
	}
	goto bz
bA:
	dW = dV
	goto bB
bC:
	g0 = *(*int32)(unsafe.Add(a, uint32(dV+20)))
	b8 = g0
	goto i
aE:
	m.StepsLeft = b - 1
	g2 = Fn6751(m, d, bd, be, bc, 2, bf)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		j = c
		k = bc
		l = bd
		n = be
		o = bf
		p = D
		q = bg
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 13
		goto a
	}
	L = g2
	goto aF
aG:
	ca = z + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(dZ+4))) = L
	d0 = L + 8
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ca))) = L
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if d1 == 0 {
		goto bE
	}
	d2 = L + 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	*(*int32)(unsafe.Add(a, uint32(g5+8))) = L
	at = d3
	cb = d2
bF:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+164))
	g6 = base.B2i32(bh == 0)
	if bh == 0 {
		cc = bh
		cd = at
		bi = g6
		bj = cb
		P = bg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(at+4))) = bh
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = d4
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+164))
	d5 = g7 + 8
	*(*int32)(unsafe.Add(a, uint32(d5))) = at
	d6 = d5
	d7 = at
	d8 = d4
	d9 = cb
	goto aH
bE:
	at = L
	cb = d0
	goto bF
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(J+52)))
	bk = ea
	bl = base.B2i32(ea == 0)
	goto aJ
aK:
	if bl != 0 {
		ed = bl
		cf = bi
		cg = bj
		goto aP
	}
	eb = d + 8
	ha = *(*int32)(unsafe.Add(a, uint32(eb)))
	ce = ha + 20
	hb = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	bm = ce
	au = eb
	av = hb
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn6796(m, d, bk, z, Y, R)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = c
		k = bk
		l = bm
		n = au
		o = av
		p = D
		q = P
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 14
		goto a
	}
	goto aN
aO:
	hf = *(*int32)(unsafe.Add(a, uint32(au)))
	ec = hf + 20
	*(*int32)(unsafe.Add(a, uint32(ec))) = av
	el = ec
	em = bm
	ci = au
	en = av
	goto aW
aQ:
	hh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = hi
	bo = hh
	goto aR
aS:
	ee = 0
	m.StepsLeft = b - 1
	hk = Fn6748(m, d, bn, bo, 14, ee, ee)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = c
		k = bn
		l = bo
		n = cf
		o = cg
		p = D
		q = P
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 15
		goto a
	}
	aw = hk
	goto aT
aU:
	ef = aw + 8
	ch = z + 12
	eg = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	*(*int32)(unsafe.Add(a, uint32(ch))) = aw
	eh = eg + 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = aw
	ei = eh
	ej = ch
	ek = ef
	goto aV
aX:
	eo = c + 4
	ho = *(*int32)(unsafe.Add(a, uint32(eo)))
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = hp
	bq = ho
	Q = eo
	goto aY
aZ:
	ep = 0
	m.StepsLeft = b - 1
	hr = Fn6748(m, d, bp, bq, 10, ep, ep)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		j = c
		k = bp
		l = bq
		n = ci
		o = Q
		p = D
		q = P
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 16
		goto a
	}
	X = hr
	goto a0
a1:
	br = X
	bs = bq
	cl = ci
	et = J
	goto a2
a3:
	eu = ht
	goto a4
a5:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(h == 17) != 0 {
		goto bG
	}
bH:
	hx = m.G1
	if hx == 0 {
		goto c
	}
	goto a6
bG:
	m.StepsLeft = b - 1
	Fn6796(m, d, br, z, Y, R)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		j = c
		k = br
		l = bs
		n = cl
		o = Q
		p = D
		q = P
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 17
		goto a
	}
	goto bH
a7:
	hz = *(*int32)(unsafe.Add(a, uint32(Q)))
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(ax+86))))
	if hB&32 != 0 {
		goto bI
	}
bJ:
	bx = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	ay = base.I32_wrap_i64(bx)
	eJ = bx & 1
	if eJ == 0 {
		goto bK
	}
	ev = ax + 17
bL:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if hD&64 == 0 {
		co = ay
		cp = Q
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if eJ == 0 {
		goto bM
	}
	if bx&16384 == 0 {
		cn = 0
		goto k
	}
	cn = base.I32_wrap_i64(int64(uint64(bx)>>40))&255 - 1
k:
	if cm-cn == 1 {
		ew = ay
		ex = cm
		ey = 30
		goto bN
	}
	co = ay
	cp = cm
j:
	ew = co
	ex = cp
	ey = 28
bN:
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967303
	cq = hA
	cr = ey
	ez = ew
	cs = hz
	eA = ex
	goto a8
bI:
	hC = *(*int32)(unsafe.Add(a, uint32(ax+108)))
	if hC != d {
		co = bs
		cp = Q
		goto j
	}
	goto bJ
bK:
	ev = ay
	goto bL
bM:
	hE = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	cn = hE
	goto k
a9:
	m.StepsLeft = b - 1
	hG = Fn6751(m, d, cq, cs, cr, 2, e)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		j = cq
		k = cr
		l = ez
		n = cs
		o = eA
		p = D
		q = P
		r = g
		s = E
		t = F
		u = G
		v = i
		w = 18
		goto a
	}
	bt = hG
	goto ba
bb:
	eB = z + 12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = eC
	*(*int32)(unsafe.Add(a, uint32(eB))) = bt
	*(*int32)(unsafe.Add(a, uint32(eC+4))) = bt
	goto c
bc:
	m.G0 = e + 192
	goto bd
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fO, fP, fQ, fR, fS, z, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, c, q, r, az, di, aV, dj, U, V, A, dk, f4, f5, f6 int32
	var f7, f8, f9, ga, d, gb, gc, dl, dm, gd, y, b6, E, ge, dn, gf int32
	var aW, gg, b7, do, b8, dp, dq, b9, dr, gh, ds, gi, aX, dt, ca, cb int32
	var aY, cc, cd, gj, du, gk, gl, s, gm, dv, dw, gn, dx, dy, dz, gp int32
	var dA, dB, dC, dD, dE, gq, aZ, ce, aA, a0, gr, gs, dF, gt, gu, dG int32
	var a1, gv, dH, gw, dI, gx, al, gy, dJ, dK, cf, dL, a2, gz, a3, gA int32
	var gB, gC, a4, gD, gE, dM, dN, cg, ch, a5, gF, a6, gG, gH, gI, gJ int32
	var dO, dP, dQ, gK, gL, a7, W, a8, gM, gN, gO, O, gP, dR, gQ, dS int32
	var gR, gS, dT, ci, dU, gT, gU, dV, gV, gW, a9, aB, ba, X, bb, gX int32
	var dW, gY, gZ, aC, g0, dX, cj, g1, g2, ck, g3, dY, g4, g5, dZ, g6 int32
	var d0, g7, d1, d2, d3, bc, cl, cm, bd, g8, g9, ha, F, hb, d4, d5 int32
	var hc, d6, hd, cn, d7, he, d8, co, d9, hf, hg, be, bf, bg, aD, cp int32
	var hh, ea, hi, hj, aE, hk, eb, bh, bi, bj, bk, ec, cq, bl, bm, bn int32
	var hl, bo, ed, cr, ee, ef, u, bp, x, Y, bq, cs, br, Z, P, hm int32
	var bs, hn, eg, aa, eh, D, ct, ho, ei, hp, bt, ej, ek, el, hq, bu int32
	var ab, hr, hs, bv, bw, ht, ac, hu, hv, hw, hx, hy, G, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, aF, bx, cu, aG, em, en, eo, ep, eq, hI int32
	var hJ, hK, hL, hM, hN, hO, by, hP, hQ, cv, er, hR, cw, hS, es, cx int32
	var cy, bz, cz, cA, hT, et, eu, hU, hV, Q, hW, hX, bA, hY, hZ, ev int32
	var h0, h1, h2, h3, h4, h5, h6, cB, cC, cD, h7, h8, h9, ia, ib, ic int32
	var H, id, ie, ig, ih, ii, bB, am, ij, ew, ik, cE, ex, aH, aI, an int32
	var ao, il, im, bC, bD, in, ad, io, ip, iq, ir, is, I, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, aJ, bE, cF, aK, ey, ez, eA, eB, eC, iC int32
	var iD, iE, iF, iG, iH, iI, bF, iJ, iK, cG, eD, iL, cH, iM, eE, cI int32
	var cJ, bG, cK, cL, iN, eF, eG, iO, iP, R, iQ, iR, bH, iS, iT, eH int32
	var iU, iV, iW, iX, iY, iZ, i0, cM, cN, cO, i1, i2, i3, i4, i5, i6 int32
	var J, i7, i8, i9, ja, jb, K, cP, ap, cQ, jc, eI, jd, cR, aq, je int32
	var eJ, jf, jg, eK, bI, jh, eL, ji, jj, ar, jk, eM, eN, cS, eO, cT int32
	var jl, bJ, jm, jn, jo, bK, jp, jq, eP, eQ, eR, eS, eT, jr, js, jt int32
	var ae, eU, as, eV, ju, af, jv, jw, eW, eX, at, jx, au, eY, jy, eZ int32
	var jz, e0, cU, ag, ah, ai, aj, cV, av, cW, bL, aL, bM, jA, e1, jB int32
	var jC, aw, jD, e2, cX, e3, jE, jF, bN, bO, aM, cY, jG, e4, jH, jI int32
	var aN, jJ, e5, e, v, w, aO, aP, aQ, aR, aS, L, jK, bP, jL, jM int32
	var jN, t, jO, e6, e7, jP, e8, e9, fa, jQ, jR, bQ, fb, fc, fd, cZ int32
	var fe, jS, ff, fg, fh, jT, jU, bR, ak, bS, c0, jV, jW, jX, S, jY int32
	var fi, jZ, fj, j0, j1, fk, fl, c1, fm, j2, bT, c2, bU, bV, j3, j4 int32
	var fn, j5, j6, fo, bW, j7, fp, j8, j9, ax, ka, fq, fr, c3, fs, bX int32
	var kb, bY, kc, kd, ke, bZ, kf, kg, ft, c4, fu, c5, c6, kh, aT, ki int32
	var kj, kk, fv, kl, km, fw, kn, ko, b0, b1, ay, b2, kp, fx, kq, kr int32
	var aU, ks, c7, c8, kt, ku, fy, kv, fz, kw, kx, fA, ky, kz, c9, fB int32
	var b3, da, db, dc, kA, fC, kB, kC, T, kD, fD, fE, kE, fF, kF, dd int32
	var fG, kG, fH, de, fI, kH, kI, df, dg, dh, b4, fJ, kJ, fK, kK, kL int32
	var b5, kM, fL, B, kN, f, g, h, i, j, k, l, n, o, p, kO int32
	var kP, kQ, kR, kS, kT, C, kU, kV, kW int32
	var fM, fN int64
	N = 0
	fO = m.G1
	if fO == 2 {
		goto r
	}
	c = l0
	q = l1
	r = l2
	az = l3
	di = N
	aV = N
	dj = N
	U = N
	V = N
	A = N
	dk = N
s:
	f4 = m.G1
	if f4 == 2 {
		goto t
	}
	d = N
u:
	gb = m.G1
	if gb == 0 {
		goto v
	}
	y = di
	b6 = dj
	E = dk
w:
	ge = m.G1
	if ge == 0 {
		goto x
	}
	aY = y
	cc = aV
	cd = b6
y:
	gj = m.G1
	du = 0
	if base.B2i32(gj == du)|base.B2i32(d == du) != 0 {
		goto z
	}
	s = cd
A:
	gm = m.G1
	if gm == 0 {
		goto B
	}
	aZ = aY
	ce = cc
	aA = U
	a0 = V
C:
	gr = m.G1
	if gr == 0 {
		goto D
	}
	a1 = aZ
E:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	al = a1
G:
	gy = m.G1
	if gy == 0 {
		goto H
	}
	a2 = al
I:
	gz = m.G1
	if gz != 0 {
		goto J
	}
	a3 = 0
K:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	a4 = a2
M:
	gD = m.G1
	if gD == 0 {
		goto N
	}
	dM = a4
O:
	dN = dM
	cg = a3
	ch = aA
	a5 = a0
P:
	gF = m.G1
	if gF != 0 {
		goto Q
	}
	a6 = 0
R:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	gI = m.G1
	if gI == 0 {
		goto U
	}
	a7 = a6
	W = cg
	a8 = ch
V:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	O = a7
X:
	gP = m.G1
	if gP == 0 {
		goto Y
	}
	a9 = O
	aB = W
	ba = a8
	X = a5
	bb = A
Z:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	aC = a9
ab:
	g0 = m.G1
	if g0 == 0 {
		goto ac
	}
	bc = aC
	cl = aB
	cm = ba
	bd = bb
ad:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	F = bc
af:
	hb = m.G1
	if hb == 0 {
		goto ag
	}
	be = q
	bf = r
	bg = cl
	aD = s
	cp = cm
ah:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
	aE = c
aj:
	hk = m.G1
	if hk == 0 {
		goto ak
	}
	bh = aE
	bi = be
	bj = bf
	bk = F
	ec = bg
	cq = aD
	bl = cp
	bm = X
	bn = bd
al:
	hl = m.G1
	if hl == 0 {
		goto am
	}
	u = bh
	bp = bi
	x = bj
	Y = bk
	bq = ec
	cs = cq
	br = bl
	Z = bm
	P = bn
l:
	hm = m.G1
	if hm != 0 {
		goto an
	}
	bs = base.B2i32(u == 0)
ao:
	hn = m.G1
	if hn == 0 {
		goto ap
	}
	eg = bs
aq:
	aa = bp
	eh = bq
	D = eg
	ct = br
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = m.G1
	if ho == 0 {
		goto as
	}
	bu = eh
	ab = ct
at:
	hr = m.G1
	if hr == 0 {
		goto au
	}
	bv = aa
	bw = bu
av:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
ax:
	ii = m.G1
	if ii == 0 {
		B = bw
		goto b
	}
	bB = bv
	am = bw
ay:
	ij = m.G1
	if ij == 0 {
		goto az
	}
	ex = D
aA:
	aH = bB
	aI = am
	an = ex
	ao = ab
d:
	il = m.G1
	if il == 0 {
		goto aB
	}
	bC = aH
	bD = aI
aC:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
aE:
	jb = m.G1
	if jb == 0 {
		B = bD
		goto b
	}
	K = bC
	cP = bD
	ap = an
	cQ = ao
m:
	jc = m.G1
	if jc == 0 {
		goto aF
	}
	cR = cP
	aq = cQ
aG:
	je = m.G1
	if je == 0 {
		goto aH
	}
	bI = Y
aI:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 10) != 0 {
		goto aJ
	}
	ar = bI
aK:
	jk = m.G1
	if jk == 0 {
		goto aL
	}
	cT = ar
aM:
	jl = m.G1
	if jl != 0 {
		goto aN
	}
	bJ = 0
aO:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(d == 11) != 0 {
		goto aP
	}
	bK = cT
aQ:
	jp = m.G1
	if jp == 0 {
		goto aR
	}
	eP = bK
aS:
	eQ = eP
	eR = bJ
	eS = aq
	eT = Z
aT:
	jr = m.G1
	if jr == 0 {
		goto aU
	}
	cV = eQ
	av = eR
	cW = ap
	bL = eS
	aL = eT
	bM = P
aV:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(d == 12) != 0 {
		goto aW
	}
	aw = cV
aX:
	jD = m.G1
	if jD == 0 {
		goto aY
	}
	bN = K
	bO = x
	aM = cW
	cY = bL
aZ:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
	aN = u
a1:
	jJ = m.G1
	if jJ == 0 {
		goto a2
	}
	e = aN
	v = bN
	w = bO
	aO = aw
	aP = av
	aQ = aM
	aR = cY
	aS = aL
	L = bM
e:
	jK = m.G1
	if jK != 0 {
		goto a3
	}
	bP = aO + 44
a4:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	t = aQ
a6:
	jO = m.G1
	if jO == 0 {
		goto a7
	}
	bR = bP
	ak = aP
	bS = aR
	c0 = aS
a8:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(d == 15) != 0 {
		goto a9
	}
	S = bR
ba:
	jY = m.G1
	if jY == 0 {
		goto bb
	}
	bT = S
	c2 = ak
	bU = bS
	bV = c0
bc:
	j3 = m.G1
	if j3 == 0 {
		goto bd
	}
	bW = bT
be:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(d == 16) != 0 {
		goto bf
	}
	ax = bW
bg:
	ka = m.G1
	if ka == 0 {
		goto bh
	}
	bX = ax
bi:
	kb = m.G1
	if kb != 0 {
		goto bj
	}
	bY = 0
bk:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 17) != 0 {
		goto bl
	}
	bZ = bX
bm:
	kf = m.G1
	if kf == 0 {
		goto bn
	}
	ft = bZ
bo:
	c4 = ft
	fu = bY
	c5 = bU
	c6 = bV
bp:
	kh = m.G1
	if kh != 0 {
		goto bq
	}
	aT = 0
br:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(d == 18) != 0 {
		goto bs
	}
bt:
	kk = m.G1
	if kk == 0 {
		goto bu
	}
	b0 = c4
	b1 = c5
	ay = c6
	b2 = L
bv:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 19) != 0 {
		goto bw
	}
	aU = b0
bx:
	ks = m.G1
	if ks == 0 {
		goto by
	}
	b3 = aU
	da = aT
	db = b1
	dc = b2
bz:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 20) != 0 {
		goto bA
	}
	T = b3
bB:
	kD = m.G1
	if kD == 0 {
		goto bC
	}
	df = v
	dg = w
	dh = da
	b4 = t
	fJ = db
bD:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 21) != 0 {
		goto bE
	}
	b5 = e
bF:
	kM = m.G1
	if kM == 0 {
		goto bG
	}
bH:
	B = dh
b:
	kN = m.G1
	if kN == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 44
	fS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(z)))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = fT
	q = f3
	r = fU
	az = fV
	di = fW
	aV = fX
	dj = fY
	U = fZ
	V = f0
	A = f1
	dk = f2
	goto s
a:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = p
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = E
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 44
	m.StepsLeft = b
	return 0
t:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	d = ga
	goto u
v:
	gc = m.G0
	dl = gc - 48
	m.G0 = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gd = *(*int32)(unsafe.Add(a, uint32(dm+24)))
	y = dm
	b6 = base.B2i32(gd == 0)
	E = dl
	goto w
x:
	if b6 != 0 {
		b9 = aV
		goto n
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(y+56))))
	gf = base.B2i32(dn != 1)
	if dn != 1 {
		ca = aV
		cb = gf
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y+36)))
	gg = base.B2i32(aW == 0)
	if aW == 0 {
		ca = gg
		cb = aW
		goto o
	}
	b7 = aW
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(b7)))
	if do != 0 {
		b9 = do
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	dp = 0
	dq = base.B2i32(b8 == dp)
	if dq == dp {
		b7 = b8
		goto bJ
	}
	ca = dq
	cb = b8
o:
	aY = y + 44
	cc = ca
	cd = cb
	goto y
n:
	dr = *(*int32)(unsafe.Add(a, uint32(y+20)))
	gh = base.B2i32(dr == 0)
	if dr == 0 {
		u = c
		bp = q
		x = r
		Y = y
		bq = b9
		cs = gh
		br = U
		Z = V
		P = A
		goto l
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y+56))))
	gi = base.B2i32(ds != 1)
	if ds != 1 {
		e = c
		v = q
		w = r
		aO = y
		aP = b9
		aQ = gi
		aR = U
		aS = V
		L = A
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y+36)))
	dt = base.B2i32(aX == 0)
	if aX == 0 {
		e = c
		v = q
		w = r
		aO = y
		aP = dt
		aQ = aX
		aR = U
		aS = V
		L = A
		goto e
	}
	bh = c
	bi = q
	bj = r
	bk = y
	ec = dt
	cq = aX
	bl = U
	bm = V
	bn = A
	goto al
z:
	m.StepsLeft = b - 1
	gk = Fn6752(m, aY, 36)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = c
		g = q
		h = r
		i = aY
		j = cc
		k = cd
		l = U
		n = V
		o = A
		p = 0
		goto a
	}
	s = gk
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1
	dv = 8
	dw = c + dv
	gn = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = gn + 68
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy + 1
	dz = s + 32
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = gp & 192
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dA)
	fM = 4294967295
	*(*int64)(unsafe.Add(a, uint32(s+24))) = fM
	*(*int64)(unsafe.Add(a, uint32(s+16))) = fM
	dB = 12
	*(*int32)(unsafe.Add(a, uint32(s+dB))) = dy
	dC = q + dB
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = s
	dE = s + dv
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD
	*(*int32)(unsafe.Add(a, uint32(dD+4))) = s
	gq = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aZ = gq
	ce = dE
	aA = dw
	a0 = dA
	goto C
D:
	if aZ != 0 {
		a2 = aZ
		goto I
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aA)))
	dF = *(*int32)(unsafe.Add(a, uint32(gs - -64)))
	if dF != 0 {
		goto bK
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+36)))
	dG = gu
bL:
	a1 = dG
	goto E
bK:
	dG = dF
	goto bL
F:
	dH = 0
	m.StepsLeft = b - 1
	gw = Fn6748(m, c, a1, -1, 14, dH, dH)
	a = m.M
	b = m.StepsLeft
	dI = 1
	gx = m.G1
	if gx == dI {
		f = c
		g = q
		h = r
		i = a1
		j = ce
		k = s
		l = aA
		n = a0
		o = A
		p = dI
		goto a
	}
	al = gw
	goto G
H:
	dJ = al + 8
	dK = q + 12
	cf = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = cf
	*(*int32)(unsafe.Add(a, uint32(dK))) = al
	dL = cf + 4
	*(*int32)(unsafe.Add(a, uint32(dL))) = al
	dN = al
	cg = dL
	ch = cf
	a5 = dJ
	goto P
J:
	a3 = ce
	goto K
L:
	m.StepsLeft = b - 1
	gB = Fn6758(m, c, q, a2, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = c
		g = q
		h = r
		i = a2
		j = a3
		k = s
		l = aA
		n = a0
		o = A
		p = 2
		goto a
	}
	a4 = gB
	goto M
N:
	gE = base.B2i32(a4 == 0)
	if a4 == 0 {
		B = a3
		goto b
	}
	dM = gE
	goto O
Q:
	a6 = dN
	goto R
S:
	m.StepsLeft = b - 1
	Fn6952(m, q, c, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		f = c
		g = q
		h = r
		i = a6
		j = cg
		k = s
		l = ch
		n = a5
		o = A
		p = 3
		goto a
	}
	goto T
U:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if gJ&16 != 0 {
		goto bM
	}
	dP = a6
	dQ = 24
bN:
	gK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	gL = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = dP + 44
	W = gK
	a8 = gL
	goto V
bM:
	dO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dP = dO
	dQ = dO + 24
	goto bN
W:
	m.StepsLeft = b - 1
	gN = Fn6752(m, a7, 20)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		f = c
		g = q
		h = r
		i = a7
		j = W
		k = s
		l = a8
		n = a5
		o = A
		p = 4
		goto a
	}
	O = gN
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(O))) = 3
	*(*int32)(unsafe.Add(a, uint32(O+16))) = a8 >> 15
	*(*int32)(unsafe.Add(a, uint32(O+12))) = W
	if W != 0 {
		goto bO
	}
bP:
	dT = 8
	ci = q + 12
	dU = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(O+dT))) = dU
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = O
	gT = *(*int32)(unsafe.Add(a, uint32(r+20)))
	gU = *(*int32)(unsafe.Add(a, uint32(r)))
	dV = c + dT
	gV = *(*int32)(unsafe.Add(a, uint32(dV)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV+16)))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = gW
	a9 = gT
	aB = ci
	ba = gU >> 15
	X = dV
	bb = E + 32
	goto Z
bO:
	dR = W + 28
	gQ = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = gQ + 1
	dS = W + 32
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	gS = gR | 8
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(gS)
	goto bP
aa:
	dW = 1
	m.StepsLeft = b - 1
	gY = Fn6751(m, c, ba, a9, 23, dW, bb)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == dW {
		f = c
		g = q
		h = r
		i = a9
		j = aB
		k = s
		l = ba
		n = X
		o = bb
		p = 5
		goto a
	}
	aC = gY
	goto ab
ac:
	dX = aC + 8
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = cj
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(cj+4))) = aC
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if g1&16 == 0 {
		goto bQ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(X)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+16)))
	dZ = g5 + 28
	g6 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	g7 = *(*int32)(unsafe.Add(a, uint32(X)))
	d1 = d0
	d2 = cj
	d3 = g7
bR:
	bc = d3 + 44
	cl = d1
	cm = d2
	bd = dX
	goto ad
bQ:
	g2 = *(*int32)(unsafe.Add(a, 16))
	ck = g2 + 28
	g3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	dY = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = dY
	d1 = ck
	d2 = dY
	d3 = 0
	goto bR
ae:
	m.StepsLeft = b - 1
	g9 = Fn6752(m, bc, 20)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		f = c
		g = q
		h = r
		i = bc
		j = cl
		k = s
		l = cm
		n = X
		o = bd
		p = 6
		goto a
	}
	F = g9
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(F))) = 3
	*(*int32)(unsafe.Add(a, uint32(F+16))) = -1
	d4 = 12
	*(*int32)(unsafe.Add(a, uint32(F+d4))) = s
	d5 = s + 32
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	d6 = 8
	hd = hc | d6
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(hd)
	cn = 1
	d7 = s + 28
	he = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = he + cn
	d8 = F + d6
	co = q + d4
	d9 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	*(*int32)(unsafe.Add(a, uint32(co))) = F
	*(*int32)(unsafe.Add(a, uint32(d9+4))) = F
	if az != 0 {
		B = cn
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)))
	hg = *(*int32)(unsafe.Add(a, uint32(r+20)))
	be = hf >> 15
	bf = hg
	bg = cn
	aD = co
	cp = d8
	goto ah
ai:
	ea = 0
	m.StepsLeft = b - 1
	hi = Fn6748(m, c, be, bf, 14, ea, ea)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		f = c
		g = be
		h = bf
		i = F
		j = bg
		k = aD
		l = cp
		n = X
		o = bd
		p = 7
		goto a
	}
	aE = hi
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = eb
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(eb+4))) = aE
	B = bg
	goto b
am:
	bo = cq
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ed != 0 {
		u = bh
		bp = bi
		x = bj
		Y = bk
		bq = ed
		cs = bo
		br = bl
		Z = bm
		P = bn
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	ee = 0
	ef = base.B2i32(cr == ee)
	if ef == ee {
		bo = cr
		goto bS
	}
	e = bh
	v = bi
	w = bj
	aO = bk
	aP = ef
	aQ = cr
	aR = bl
	aS = bm
	L = bn
	goto e
an:
	bs = cs
	goto ao
ap:
	if bs != 0 {
		aH = bp
		aI = bq
		an = bs
		ao = br
		goto d
	}
	eg = u
	goto aq
as:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	hp = base.B2i32(ei&16 == 0)
	if ei&16 == 0 {
		aH = aa
		aI = hp
		an = D
		ao = ct
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ej = base.B2i32(bt == 0)
	if bt == 0 {
		aH = aa
		aI = bt
		an = D
		ao = ej
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bt+24)))
	if ek != 0 {
		K = aa
		cP = ek
		ap = D
		cQ = ej
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(D+4)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(el+84))))
	bu = el
	ab = hq&31 - 2
	goto at
au:
	switch ab {
	case 0:
		K = aa
		cP = bu
		ap = D
		cQ = ab
		goto m
	default:
		bB = aa
		am = bu
		goto ay
	case 4:
	}
	hs = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = hs >> 15
	bw = 0
	goto av
aw:
	ac = 0
	hu = m.G1
	if hu == 2 {
		goto bT
	}
	aF = u
	bx = bv
	cu = 25174258
	aG = ac
	em = ac
	en = ac
	eo = ac
	ep = ac
	eq = ac
bU:
	hI = m.G1
	if hI == 2 {
		goto bV
	}
	by = ac
bW:
	hP = m.G1
	if hP == 0 {
		goto bX
	}
	cx = em
	cy = en
	bz = eo
	cz = ep
	cA = eq
bY:
	hT = m.G1
	et = 0
	if base.B2i32(hT == et)|base.B2i32(by == et) != 0 {
		goto bZ
	}
	Q = aG
b0:
	hW = m.G1
	if hW == 0 {
		goto b1
	}
	bA = bx
b2:
	hY = m.G1
	if hY == 0 {
		goto b3
	}
b4:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(by == 1) != 0 {
		goto b5
	}
f:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(by == 2) != 0 {
		goto b6
	}
b7:
	h3 = m.G1
	if h3 == 0 {
		goto g
	}
b8:
	h4 = m.G1
	if h4 == 0 {
		goto b9
	}
g:
	h6 = m.G1
	if h6 == 0 {
		goto ca
	}
p:
	ih = m.G1
	if ih == 1 {
		f = u
		g = bv
		h = x
		i = Y
		j = bw
		k = D
		l = ab
		n = Z
		o = P
		p = 8
		goto a
	}
	goto ax
bT:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 36
	hy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(G)))
	hA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hG = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aF = hz
	bx = hH
	cu = hA
	aG = hB
	em = hC
	en = hD
	eo = hE
	ep = hF
	eq = hG
	goto bU
h:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = cD
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = cz
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = cA
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 36
	goto p
bV:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	by = hO
	goto bW
bX:
	hQ = m.G0
	cv = hQ - 16
	m.G0 = cv
	er = aF + 8
	hR = *(*int32)(unsafe.Add(a, uint32(er)))
	cw = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.StepsLeft = b - 1
	hS = Fn7124(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = aG
	if cw != 6 {
		goto cb
	}
	es = 0
cc:
	cx = cw
	cy = cv
	bz = er
	cz = es
	cA = hS
	goto bY
cb:
	es = cw
	goto cc
bZ:
	eu = 0
	m.StepsLeft = b - 1
	hU = Fn5050(m, cz, cA, bx, -1, eu, cu, aG)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		cB = bx
		cC = aG
		cD = eu
		goto h
	}
	Q = hU
	goto b0
b1:
	switch cx {
	case 0:
		goto b8
	default:
		goto g
	case 2:
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = Q
	bA = base.B2i32(Q == 0)
	goto b2
b3:
	if bA != 0 {
		goto f
	}
	if Q&3 != 0 {
		goto f
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5621(m, aF, Q)
	a = m.M
	b = m.StepsLeft
	ev = 1
	h0 = m.G1
	if h0 == ev {
		cB = bA
		cC = Q
		cD = ev
		goto h
	}
	goto f
b6:
	m.StepsLeft = b - 1
	Fn5283(m, Q)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		cB = bA
		cC = Q
		cD = 2
		goto h
	}
	goto b7
b9:
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 6
	goto g
ca:
	m.G0 = cy + 16
	goto p
az:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(am+86))))
	ik = base.B2i32(ew&32 == 0)
	if ew&32 == 0 {
		aH = bB
		aI = am
		an = ik
		ao = ab
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(am+104)))
	if cE != 0 {
		aa = bB
		eh = am
		D = cE
		ct = ab
		goto ar
	}
	ex = cE
	goto aA
aB:
	im = *(*int32)(unsafe.Add(a, uint32(x)))
	bC = im >> 15
	bD = 0
	goto aC
aD:
	ad = 0
	io = m.G1
	if io == 2 {
		goto cd
	}
	aJ = u
	bE = bC
	cF = 25174291
	aK = ad
	ey = ad
	ez = ad
	eA = ad
	eB = ad
	eC = ad
ce:
	iC = m.G1
	if iC == 2 {
		goto cf
	}
	bF = ad
cg:
	iJ = m.G1
	if iJ == 0 {
		goto ch
	}
	cI = ey
	cJ = ez
	bG = eA
	cK = eB
	cL = eC
ci:
	iN = m.G1
	eF = 0
	if base.B2i32(iN == eF)|base.B2i32(bF == eF) != 0 {
		goto cj
	}
	R = aK
ck:
	iQ = m.G1
	if iQ == 0 {
		goto cl
	}
	bH = bE
cm:
	iS = m.G1
	if iS == 0 {
		goto cn
	}
co:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bF == 1) != 0 {
		goto cp
	}
i:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(bF == 2) != 0 {
		goto cq
	}
cr:
	iX = m.G1
	if iX == 0 {
		goto j
	}
cs:
	iY = m.G1
	if iY == 0 {
		goto ct
	}
j:
	i0 = m.G1
	if i0 == 0 {
		goto cu
	}
q:
	ja = m.G1
	if ja == 1 {
		f = u
		g = bC
		h = x
		i = Y
		j = bD
		k = an
		l = ao
		n = Z
		o = P
		p = 9
		goto a
	}
	goto aE
cd:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 36
	is = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(I)))
	iu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(I)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(I)+24))
	iz = *(*int32)(unsafe.Add(a, uint32(I)+28))
	iA = *(*int32)(unsafe.Add(a, uint32(I)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = it
	bE = iB
	cF = iu
	aK = iv
	ey = iw
	ez = ix
	eA = iy
	eB = iz
	eC = iA
	goto ce
k:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = cO
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = bG
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = cL
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 36
	goto q
cf:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	bF = iI
	goto cg
ch:
	iK = m.G0
	cG = iK - 16
	m.G0 = cG
	eD = aJ + 8
	iL = *(*int32)(unsafe.Add(a, uint32(eD)))
	cH = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.StepsLeft = b - 1
	iM = Fn7124(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = aK
	if cH != 6 {
		goto cv
	}
	eE = 0
cw:
	cI = cH
	cJ = cG
	bG = eD
	cK = eE
	cL = iM
	goto ci
cv:
	eE = cH
	goto cw
cj:
	eG = 0
	m.StepsLeft = b - 1
	iO = Fn5050(m, cK, cL, bE, -1, eG, cF, aK)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		cM = bE
		cN = aK
		cO = eG
		goto k
	}
	R = iO
	goto ck
cl:
	switch cI {
	case 0:
		goto cs
	default:
		goto j
	case 2:
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = R
	bH = base.B2i32(R == 0)
	goto cm
cn:
	if bH != 0 {
		goto i
	}
	if R&3 != 0 {
		goto i
	}
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5621(m, aJ, R)
	a = m.M
	b = m.StepsLeft
	eH = 1
	iU = m.G1
	if iU == eH {
		cM = bH
		cN = R
		cO = eH
		goto k
	}
	goto i
cq:
	m.StepsLeft = b - 1
	Fn5283(m, R)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		cM = bH
		cN = R
		cO = 2
		goto k
	}
	goto cr
ct:
	iZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 6
	goto j
cu:
	m.G0 = cJ + 16
	goto q
aF:
	eI = x + 28
	jd = *(*int32)(unsafe.Add(a, uint32(eI)))
	cR = eI
	aq = jd
	goto aG
aH:
	if aq != 0 {
		cT = Y
		goto aM
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Y - -64)))
	if eJ != 0 {
		goto cx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+36)))
	eK = jg
cy:
	bI = eK
	goto aI
cx:
	eK = eJ
	goto cy
aJ:
	eL = 0
	m.StepsLeft = b - 1
	ji = Fn6748(m, u, bI, -1, 14, eL, eL)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = u
		g = K
		h = x
		i = bI
		j = cR
		k = ap
		l = aq
		n = Z
		o = P
		p = 10
		goto a
	}
	ar = ji
	goto aK
aL:
	eM = ar + 8
	eN = K + 12
	cS = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = cS
	*(*int32)(unsafe.Add(a, uint32(eN))) = ar
	eO = cS + 4
	*(*int32)(unsafe.Add(a, uint32(eO))) = ar
	eQ = ar
	eR = eO
	eS = cS
	eT = eM
	goto aT
aN:
	bJ = cR
	goto aO
aP:
	m.StepsLeft = b - 1
	jn = Fn6758(m, u, K, aq, 0)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		f = u
		g = K
		h = x
		i = cT
		j = bJ
		k = ap
		l = aq
		n = Z
		o = P
		p = 11
		goto a
	}
	bK = jn
	goto aQ
aR:
	jq = base.B2i32(bK == 0)
	if bK == 0 {
		B = bJ
		goto b
	}
	eP = jq
	goto aS
aU:
	js = *(*int32)(unsafe.Add(a, uint32(x)))
	jt = *(*int32)(unsafe.Add(a, uint32(x+20)))
	ae = ap
	eU = P
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 7
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	ju = base.B2i32(eV&16 == 0)
	if eV&16 == 0 {
		ag = ju
		ah = as
		ai = ae
		aj = eU
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	jv = base.B2i32(af == 0)
	if af == 0 {
		ag = af
		ah = as
		ai = ae
		aj = jv
		goto c
	}
	jw = *(*int32)(unsafe.Add(a, uint32(af+16)))
	eW = 0
	eX = base.B2i32(jw == eW)
	if eX == eW {
		goto cA
	}
	at = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(at+84))))
	au = jx&31 - 1
	switch au {
	case 0, 5:
		ag = af
		ah = as
		ai = at
		aj = au
		goto c
	case 1:
		goto cB
	default:
	}
cC:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(at+86))))
	jz = base.B2i32(eZ&32 == 0)
	if eZ&32 == 0 {
		ag = jz
		ah = as
		ai = at
		aj = au
		goto c
	}
	e0 = at + 104
	cU = *(*int32)(unsafe.Add(a, uint32(e0)))
	if cU != 0 {
		ae = cU
		eU = au
		goto cz
	}
	ag = e0
	ah = as
	ai = cU
	aj = au
c:
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	cV = ag
	av = 1
	cW = ai
	bL = js >> 15
	aL = jt
	bM = aj
	goto aV
cA:
	ag = af
	ah = 65543
	ai = ae
	aj = eX
	goto c
cB:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(af+57))))
	jy = base.B2i32(eY != 1)
	if eY != 1 {
		ag = jy
		ah = as
		ai = at
		aj = au
		goto c
	}
	goto cC
aW:
	e1 = 1
	m.StepsLeft = b - 1
	jB = Fn6751(m, u, bL, aL, 81, e1, E)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == e1 {
		f = u
		g = K
		h = x
		i = cV
		j = av
		k = cW
		l = bL
		n = aL
		o = bM
		p = 12
		goto a
	}
	aw = jB
	goto aX
aY:
	e2 = aw + 8
	cX = K + 12
	e3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	*(*int32)(unsafe.Add(a, uint32(cX))) = aw
	*(*int32)(unsafe.Add(a, uint32(e3+4))) = aw
	if az == 0 {
		B = av
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(x)))
	jF = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bN = jE >> 15
	bO = jF
	aM = cX
	cY = e2
	goto aZ
a0:
	e4 = 0
	m.StepsLeft = b - 1
	jH = Fn6748(m, u, bN, bO, 9, e4, e4)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		f = u
		g = bN
		h = bO
		i = aw
		j = av
		k = aM
		l = cY
		n = aL
		o = bM
		p = 13
		goto a
	}
	aN = jH
	goto a1
a2:
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN+8))) = e5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	*(*int32)(unsafe.Add(a, uint32(e5+4))) = aN
	B = av
	goto b
a3:
	bP = aO
	goto a4
a5:
	m.StepsLeft = b - 1
	jM = Fn6752(m, bP, 36)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		f = e
		g = v
		h = w
		i = bP
		j = aP
		k = aQ
		l = aR
		n = aS
		o = L
		p = 14
		goto a
	}
	t = jM
	goto a6
a7:
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	e6 = 8
	e7 = e + e6
	jP = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = jP + 68
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9 + 1
	fa = t + 32
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	jR = jQ & 192
	*(*uint8)(unsafe.Add(a, uint32(fa))) = uint8(jR)
	fN = 4294967295
	*(*int64)(unsafe.Add(a, uint32(t+24))) = fN
	bQ = 16
	*(*int64)(unsafe.Add(a, uint32(t+bQ))) = fN
	fb = 12
	*(*int32)(unsafe.Add(a, uint32(t+fb))) = e9
	fc = v + fb
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = t
	*(*int32)(unsafe.Add(a, uint32(t+e6))) = fd
	*(*int32)(unsafe.Add(a, uint32(fd+4))) = t
	cZ = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	jS = base.B2i32(fe&bQ == cZ)
	if fe&bQ == cZ {
		goto cD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e7)))
	fg = ff
	fh = ff + 16
cE:
	jT = *(*int32)(unsafe.Add(a, uint32(fh)))
	jU = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = fg + 44
	ak = jT
	bS = jU
	c0 = jS
	goto a8
cD:
	fg = cZ
	fh = bQ
	goto cE
a9:
	m.StepsLeft = b - 1
	jW = Fn6752(m, bR, 20)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		f = e
		g = v
		h = w
		i = bR
		j = ak
		k = t
		l = bS
		n = c0
		o = L
		p = 15
		goto a
	}
	S = jW
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(S))) = 3
	*(*int32)(unsafe.Add(a, uint32(S+16))) = bS >> 15
	*(*int32)(unsafe.Add(a, uint32(S+12))) = ak
	if ak != 0 {
		goto cF
	}
cG:
	fk = S + 8
	fl = v + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = c1
	*(*int32)(unsafe.Add(a, uint32(fl))) = S
	fm = c1 + 4
	*(*int32)(unsafe.Add(a, uint32(fm))) = S
	j2 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	bT = j2
	c2 = fm
	bU = c1
	bV = fk
	goto bc
cF:
	fi = ak + 28
	jZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = jZ + 1
	fj = ak + 32
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	j1 = j0 | 8
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(j1)
	goto cG
bd:
	if bT != 0 {
		bX = bT
		goto bi
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fn = *(*int32)(unsafe.Add(a, uint32(j4 - -64)))
	if fn != 0 {
		goto cH
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+36)))
	fo = j6
cI:
	bW = fo
	goto be
cH:
	fo = fn
	goto cI
bf:
	fp = 0
	m.StepsLeft = b - 1
	j8 = Fn6748(m, e, bW, -1, 14, fp, fp)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = e
		g = v
		h = w
		i = bW
		j = c2
		k = t
		l = bU
		n = bV
		o = L
		p = 16
		goto a
	}
	ax = j8
	goto bg
bh:
	fq = ax + 8
	fr = v + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = c3
	*(*int32)(unsafe.Add(a, uint32(fr))) = ax
	fs = c3 + 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = ax
	c4 = ax
	fu = fs
	c5 = c3
	c6 = fq
	goto bp
bj:
	bY = c2
	goto bk
bl:
	m.StepsLeft = b - 1
	kd = Fn6758(m, e, v, bX, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		f = e
		g = v
		h = w
		i = bX
		j = bY
		k = t
		l = bU
		n = bV
		o = L
		p = 17
		goto a
	}
	bZ = kd
	goto bm
bn:
	kg = base.B2i32(bZ == 0)
	if bZ == 0 {
		B = bY
		goto b
	}
	ft = kg
	goto bo
bq:
	aT = fu
	goto br
bs:
	m.StepsLeft = b - 1
	Fn6952(m, v, e, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		f = e
		g = v
		h = w
		i = c4
		j = aT
		k = t
		l = c5
		n = c6
		o = L
		p = 18
		goto a
	}
	goto bt
bu:
	fv = 20
	kl = *(*int32)(unsafe.Add(a, uint32(w+fv)))
	km = *(*int32)(unsafe.Add(a, uint32(w)))
	fw = e + 8
	kn = *(*int32)(unsafe.Add(a, uint32(fw)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn+fv)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ko
	b0 = kl
	b1 = km >> 15
	ay = fw
	b2 = E + 16
	goto bv
bw:
	fx = 1
	m.StepsLeft = b - 1
	kq = Fn6751(m, e, b1, b0, 23, fx, b2)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == fx {
		f = e
		g = v
		h = w
		i = b0
		j = aT
		k = t
		l = b1
		n = ay
		o = b2
		p = 19
		goto a
	}
	aU = kq
	goto bx
by:
	c7 = v + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = c8
	*(*int32)(unsafe.Add(a, uint32(c7))) = aU
	*(*int32)(unsafe.Add(a, uint32(c8+4))) = aU
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if kt&16 == 0 {
		goto cJ
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ay)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+20)))
	fA = kx + 28
	ky = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = ky + 1
	kz = *(*int32)(unsafe.Add(a, uint32(ay)))
	c9 = kz
	fB = c7
cK:
	b3 = c9 + 44
	da = c9
	db = fB
	dc = c8
	goto bz
cJ:
	ku = *(*int32)(unsafe.Add(a, 20))
	fy = ku + 28
	kv = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = kv + 1
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	c9 = aT
	fB = fz
	goto cK
bA:
	fC = 20
	m.StepsLeft = b - 1
	kB = Fn6752(m, b3, fC)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		f = e
		g = v
		h = w
		i = b3
		j = da
		k = t
		l = db
		n = ay
		o = dc
		p = fC
		goto a
	}
	T = kB
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(T))) = 3
	*(*int32)(unsafe.Add(a, uint32(T+16))) = -1
	fD = 12
	*(*int32)(unsafe.Add(a, uint32(T+fD))) = t
	fE = t + 32
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	fF = 8
	kF = kE | fF
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(kF)
	dd = 1
	fG = t + 28
	kG = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = kG + dd
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	de = v + fD
	fI = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(T+fF))) = fI
	*(*int32)(unsafe.Add(a, uint32(de))) = T
	*(*int32)(unsafe.Add(a, uint32(fI+4))) = T
	if az != 0 {
		B = dd
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(w)))
	kI = *(*int32)(unsafe.Add(a, uint32(w+20)))
	df = kH >> 15
	dg = kI
	dh = dd
	b4 = de
	fJ = fH
	goto bD
bE:
	fK = 0
	m.StepsLeft = b - 1
	kK = Fn6748(m, e, df, dg, 14, fK, fK)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		f = e
		g = df
		h = dg
		i = T
		j = dh
		k = b4
		l = fJ
		n = ay
		o = dc
		p = 21
		goto a
	}
	b5 = kK
	goto bF
bG:
	fL = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = fL
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*int32)(unsafe.Add(a, uint32(fL+4))) = b5
	goto bH
bI:
	m.G0 = E + 48
	m.StepsLeft = b
	return B
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dH, dI, dJ, dK, dL, A, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, b, g, h, y, aZ, bQ, a0, bR, bS, a1, bT int32
	var bU, ai, K, d0, d1, d2, d3, d4, d5, d6, i, d7, d8, bV, bW, d9 int32
	var ea, eb, a2, as, V, a3, at, z, ec, bX, ed, ee, d, ef, a4, eg int32
	var bY, bZ, b0, b1, b2, eh, ei, ej, ek, a5, au, P, a6, av, a7, el int32
	var em, b3, en, e, eo, ep, b4, b5, b6, b7, b8, eq, er, es, et, a8 int32
	var aw, a9, ba, eu, ev, ew, f, ex, b9, ey, ca, cb, bb, ez, eA, cc int32
	var eB, T, bc, Q, bd, eC, cd, eD, eE, eF, eG, eH, be, eI, eJ, eK int32
	var ax, bf, ce, eL, eM, eN, eO, eP, eQ, eR, cf, eS, eT, bg, eU, cg int32
	var ch, eV, eW, ci, eX, eY, eZ, e0, e1, e2, e3, bh, e4, e5, e6, cj int32
	var e7, ay, e8, e9, fa, W, fb, fc, fd, az, fe, ff, fg, aA, fh, fi int32
	var fj, B, fk, ck, cl, fl, cm, fm, cn, fn, co, fo, cp, cq, fp, cr int32
	var fq, fr, cs, fs, X, bi, Y, ft, fu, ct, cu, fv, cv, fw, cw, cx int32
	var bj, aB, fx, cy, fy, fz, Z, fA, cz, cA, bk, cB, cC, bl, fB, aC int32
	var fC, fD, fE, aD, fF, fG, cD, fH, cE, cF, cG, cH, cI, aE, bm, fI int32
	var cJ, fJ, cK, cL, fK, aF, U, G, fL, fM, fN, aG, aH, aI, fO, cM int32
	var cN, fP, fQ, aj, fR, bn, fS, aa, ak, fT, fU, cO, fV, fW, cP, aJ int32
	var fX, cQ, fY, fZ, ab, f0, cR, bo, cS, aK, f1, f2, f3, aL, f4, f5 int32
	var cT, bp, bq, br, C, f6, f7, cU, f8, aM, aN, D, f9, cV, ga, gb int32
	var ac, gc, cW, cX, cY, cZ, c0, aO, aP, bs, gd, ge, gf, aQ, aR, gg int32
	var c1, gh, gi, al, gj, c2, c3, bt, c4, c5, c6, c7, c8, c9, bu, da int32
	var gk, bv, db, dc, dd, R, aS, F, H, gl, gm, gn, I, gp, bw, de int32
	var gq, bx, df, gr, gs, dg, gt, by, gu, gv, bz, dh, gw, di, dj, gx int32
	var bA, dk, gy, bB, aT, bC, gz, gA, gB, gC, gD, gE, gF, gG, aU, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, dl, dm, gP, gQ, dn, gR, gS, gT, gU int32
	var gV, gW, do, gX, gY, gZ, g0, g1, dp, g2, N, g3, g4, bD, bE, g5 int32
	var g6, am, an, g7, g8, g9, ad, S, ha, hb, hc, hd, he, dq, ae, hf int32
	var hg, hh, dr, hi, ds, bF, hj, hk, hl, L, hm, bG, dt, hn, bH, du int32
	var dv, ho, hp, bI, hq, bJ, hr, hs, bK, ao, ap, aq, ht, dw, hu, bL int32
	var dx, hv, bM, aV, af, hw, hx, hy, hz, hA, hB, hC, hD, aW, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, dy, dz, hM, hN, dA, hO, hP, hQ, hR, hS int32
	var hT, dB, hU, hV, hW, hX, hY, dC, hZ, O, h0, h1, bN, bO, h2, h3 int32
	var ar, ag, ah, h4, h5, h6, aX, aY, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, dD, bP, ih, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, ii, ij, ik, il, im, in, E, io, ip, iq int32
	var dE, dF, dG int64
	_ = id
	J = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	b = l0
	g = l1
	h = l2
	y = l3
	aZ = J
	bQ = J
	a0 = J
	bR = J
	bS = J
	a1 = J
	bT = J
	bU = J
	ai = J
	K = J
l:
	d0 = m.G1
	if d0 == 2 {
		goto m
	}
	i = J
n:
	d7 = m.G1
	if d7 == 0 {
		goto o
	}
	as = bQ
	V = bR
	a3 = bS
	at = bT
	z = bU
p:
	ec = m.G1
	bX = 0
	if base.B2i32(ec == bX)|base.B2i32(i == bX) != 0 {
		goto q
	}
	d = a3
r:
	ef = m.G1
	if ef == 0 {
		goto s
	}
	au = aZ
	P = as
	a6 = a0
	av = a1
	a7 = at
t:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	e = a7
v:
	eo = m.G1
	if eo == 0 {
		goto w
	}
	aw = au
	a9 = a6
	ba = av
x:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	f = ba
z:
	ex = m.G1
	if ex == 0 {
		goto A
	}
	T = aw
	bc = a9
	Q = V
	bd = ai
B:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	ay = bc
D:
	e8 = m.G1
	if e8 == 0 {
		goto E
	}
	W = bd
F:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	az = ay
H:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
	aA = az
J:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 6) != 0 {
		goto K
	}
	B = W
L:
	fk = m.G1
	if fk == 0 {
		goto M
	}
	X = T
	bi = P
	Y = aA
N:
	ft = m.G1
	if ft == 0 {
		goto O
	}
	bj = bi
	aB = Q
P:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 7) != 0 {
		goto Q
	}
	Z = aB
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	cC = bj
	bl = Z
T:
	fB = m.G1
	if fB != 0 {
		goto U
	}
	aC = 0
V:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 8) != 0 {
		goto W
	}
	aD = Y
X:
	fF = m.G1
	if fF == 0 {
		goto Y
	}
	cE = aC
	cF = aD
	cG = bl
Z:
	cH = cE
	cI = cF
	aE = cG
	bm = K
aa:
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	aF = cH
	U = cI
	G = aE
ac:
	fL = m.G1
	if fL == 0 {
		goto ad
	}
	aG = X
	aH = aF
	aI = bm
ae:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(i == 9) != 0 {
		goto af
	}
	aj = aG
ag:
	fR = m.G1
	if fR == 0 {
		goto ah
	}
	aa = aj
	ak = aI
ai:
	fT = m.G1
	if fT == 0 {
		goto aj
	}
	aJ = aH
ak:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(i == 10) != 0 {
		goto al
	}
	ab = aJ
am:
	f0 = m.G1
	if f0 == 0 {
		goto an
	}
	aK = ab
ao:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(i == 11) != 0 {
		goto ap
	}
	aL = aa
aq:
	f4 = m.G1
	if f4 == 0 {
		goto ar
	}
	cT = aL
as:
	bp = cT
	bq = aK
	br = U
	C = ak
f:
	f6 = m.G1
	if f6 == 0 {
		goto at
	}
	aM = bp
	aN = bq
	D = br
au:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 12) != 0 {
		goto av
	}
	ac = aN
aw:
	gc = m.G1
	if gc == 0 {
		goto ax
	}
	aO = y
	aP = aM
	bs = ac
ay:
	gd = m.G1
	if gd == 0 {
		goto az
	}
	aQ = h
	aR = aO
aA:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(i == 13) != 0 {
		goto aB
	}
	al = aQ
aC:
	gj = m.G1
	if gj == 0 {
		goto aD
	}
	c5 = g
	c6 = aR
	c7 = G
aE:
	c8 = c5
	c9 = al
	bu = c6
	da = c7
aF:
	gk = m.G1
	if gk == 0 {
		goto aG
	}
	R = c8
	aS = c9
	F = bs
	H = da
aH:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(i == 14) != 0 {
		goto aI
	}
	I = aS
aJ:
	gp = m.G1
	if gp == 0 {
		goto aK
	}
	bz = bu
	dh = aP
aL:
	gw = m.G1
	if gw == 0 {
		goto aM
	}
	aT = bz
	bC = dh
aN:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(i == 15) != 0 {
		goto aO
	}
	N = bC
aP:
	g3 = m.G1
	if g3 == 0 {
		goto aQ
	}
	bE = aT
aR:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(i == 16) != 0 {
		goto aS
	}
aT:
	am = bE
	an = N
b:
	g7 = m.G1
	if g7 == 0 {
		goto aU
	}
	ad = am
	S = an
aV:
	ha = m.G1
	if ha == 0 {
		goto aW
	}
aX:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 17) != 0 {
		goto aY
	}
c:
	he = m.G1
	if he == 0 {
		goto aZ
	}
	ae = B
a0:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(i == 18) != 0 {
		goto a1
	}
	dr = I
a2:
	hi = m.G1
	if hi == 0 {
		goto a3
	}
	bF = dr
a4:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(i == 19) != 0 {
		goto a5
	}
	L = bF
a6:
	hm = m.G1
	if hm == 0 {
		goto a7
	}
	bK = R
	ao = ad
	ap = d
	aq = e
a8:
	ht = m.G1
	if ht == 0 {
		goto a9
	}
	aV = bK
	af = ae
ba:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 20) != 0 {
		goto bb
	}
	O = ap
bc:
	h0 = m.G1
	if h0 == 0 {
		goto bd
	}
	bO = aV
be:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 21) != 0 {
		goto bf
	}
bg:
	ar = bO
	ag = O
	ah = af
d:
	h4 = m.G1
	if h4 == 0 {
		goto bh
	}
	aX = b
	aY = ar
bi:
	h7 = m.G1
	if h7 == 0 {
		goto bj
	}
bk:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(i == 22) != 0 {
		goto bl
	}
e:
	ib = m.G1
	if ib == 0 {
		goto bm
	}
bn:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(i == 23) != 0 {
		goto bo
	}
bp:
	ig = m.G1
	if ig != 0 {
		goto bq
	}
	dD = 1
br:
	bP = dD
g:
	ih = m.G1
	if ih == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 56
	dL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+48))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b = dM
	g = dZ
	h = dN
	y = dO
	aZ = dP
	bQ = dQ
	a0 = dR
	bR = dS
	bS = dT
	a1 = dU
	bT = dV
	bU = dW
	ai = dX
	K = dY
	goto l
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = x
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(in)))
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
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = w
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 56
	m.StepsLeft = c
	return 0
m:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	i = d6
	goto n
o:
	d8 = m.G0
	bV = d8 + -64
	m.G0 = bV
	bW = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ea&16 != 0 {
		goto bt
	}
	a2 = bW
bu:
	as = a2 + 44
	V = d9
	a3 = a2
	at = bW
	z = bV
	goto p
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a2 = eb
	goto bu
q:
	m.StepsLeft = c - 1
	ed = Fn6752(m, as, 36)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aZ
		p = as
		q = a0
		r = V
		s = a3
		t = a1
		u = at
		v = ai
		w = K
		x = 0
		goto a
	}
	d = ed
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	a4 = b + 8
	eg = *(*int32)(unsafe.Add(a, uint32(a4)))
	bY = eg + 68
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0
	dE = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = dE
	b1 = 16
	*(*int64)(unsafe.Add(a, uint32(d+b1))) = dE
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bZ
	b2 = d + 32
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ei = eh & 192
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(ei)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ej&b1 != 0 {
		goto bv
	}
	a5 = at
bw:
	au = a5 + 44
	P = V >> 15
	a6 = b0
	av = a4
	a7 = a5
	goto t
bv:
	ek = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = ek
	goto bw
u:
	m.StepsLeft = c - 1
	em = Fn6752(m, au, 36)
	a = m.M
	c = m.StepsLeft
	b3 = 1
	en = m.G1
	if en == b3 {
		j = b
		k = g
		l = h
		n = y
		o = au
		p = P
		q = a6
		r = V
		s = d
		t = av
		u = a7
		v = ai
		w = K
		x = b3
		goto a
	}
	e = em
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	ep = *(*int32)(unsafe.Add(a, uint32(av)))
	b4 = ep + 68
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6
	dF = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dF
	b7 = 16
	*(*int64)(unsafe.Add(a, uint32(e+b7))) = dF
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b5
	b8 = e + 32
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	er = eq & 192
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(er)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if es&b7 != 0 {
		goto bx
	}
	a8 = 0
by:
	aw = a8 + 44
	a9 = b6
	ba = a8
	goto x
bx:
	et = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a8 = et
	goto by
y:
	m.StepsLeft = c - 1
	ev = Fn6752(m, aw, 36)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aw
		p = P
		q = a9
		r = V
		s = d
		t = ba
		u = e
		v = ai
		w = K
		x = 2
		goto a
	}
	f = ev
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	b9 = b + 8
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = ey + 68
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb + 1
	bb = f + 32
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	eA = ez & 192
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(eA)
	dG = 4294967295
	*(*int64)(unsafe.Add(a, uint32(f+24))) = dG
	*(*int64)(unsafe.Add(a, uint32(f+16))) = dG
	cc = f + 12
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb
	eB = *(*int32)(unsafe.Add(a, uint32(h+28)))
	T = eB
	bc = cc
	Q = b9
	bd = bb
	goto B
C:
	cd = 0
	eD = m.G1
	if eD == 2 {
		goto bz
	}
	ax = 25377964
	bf = 10
	ce = cd
bA:
	eL = m.G1
	if eL == 2 {
		goto bB
	}
	cf = cd
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
	bg = ce
bE:
	eU = m.G1
	cg = 0
	if base.B2i32(eU == cg)|base.B2i32(cf == cg) != 0 {
		goto bF
	}
	ci = ax
bG:
	eX = m.G1
	if eX == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e7 = m.G1
	if e7 == 1 {
		j = b
		k = g
		l = h
		n = y
		o = T
		p = P
		q = bc
		r = Q
		s = d
		t = f
		u = e
		v = bd
		w = K
		x = 3
		goto a
	}
	ay = cj
	goto D
bz:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	eJ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ax = eI
	bf = eJ
	ce = eK
	goto bA
bI:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ch
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ax
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	cj = 0
	goto h
bB:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cf = eR
	goto bC
bD:
	eT = *(*int32)(unsafe.Add(a, _consts[22]))
	bg = eT
	goto bE
bF:
	ch = 0
	m.StepsLeft = c - 1
	eV = Fn9520(m, bg, ax, bf, ch)
	a = m.M
	c = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bI
	}
	ci = eV
	goto bG
bH:
	cj = ci
	goto h
E:
	e9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+32)))
	W = fa
	goto F
G:
	m.StepsLeft = c - 1
	fc = Fn9628(m, ay, W)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		j = b
		k = g
		l = h
		n = y
		o = T
		p = P
		q = ay
		r = Q
		s = d
		t = f
		u = e
		v = W
		w = K
		x = 4
		goto a
	}
	az = fc
	goto H
I:
	m.StepsLeft = c - 1
	ff = Fn9488(m, az)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = b
		k = g
		l = h
		n = y
		o = T
		p = P
		q = az
		r = Q
		s = d
		t = f
		u = e
		v = W
		w = K
		x = 5
		goto a
	}
	aA = ff
	goto J
K:
	m.StepsLeft = c - 1
	fi = Fn6934(m, b, T, aA, b, 4, P)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		j = b
		k = g
		l = h
		n = y
		o = T
		p = P
		q = aA
		r = Q
		s = d
		t = f
		u = e
		v = W
		w = K
		x = 6
		goto a
	}
	B = fi
	goto L
M:
	ck = 32
	cl = d + ck
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = 249
	fm = fl&cm | 2
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(fm)
	cn = e + ck
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	co = 4
	fo = fn&cm | co
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(fo)
	cp = g + 12
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cq
	*(*int32)(unsafe.Add(a, uint32(cp))) = d
	*(*int32)(unsafe.Add(a, uint32(cq+co))) = d
	fp = *(*int32)(unsafe.Add(a, uint32(Q)))
	cr = fp + 56
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(fr)
	cs = h + 24
	fs = *(*int32)(unsafe.Add(a, uint32(cs)))
	X = fq
	bi = cs
	Y = fs
	goto N
O:
	if Y != 0 {
		cC = bi
		bl = Q
		goto T
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Q)))
	ct = fu - -64
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu != 0 {
		goto bJ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cv = fv + 36
	fw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = cv
	cx = fw
bK:
	bj = cw
	aB = cx
	goto P
bJ:
	cw = ct
	cx = cu
	goto bK
Q:
	cy = 0
	m.StepsLeft = c - 1
	fy = Fn6748(m, b, aB, -1, 14, cy, cy)
	a = m.M
	c = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		j = b
		k = g
		l = h
		n = y
		o = X
		p = bj
		q = Y
		r = aB
		s = d
		t = f
		u = e
		v = B
		w = K
		x = 7
		goto a
	}
	Z = fy
	goto R
S:
	cz = Z + 8
	cA = g + 12
	bk = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bk
	*(*int32)(unsafe.Add(a, uint32(cA))) = Z
	cB = bk + 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = Z
	cH = cB
	cI = bk
	aE = Z
	bm = cz
	goto aa
U:
	aC = cC
	goto V
W:
	m.StepsLeft = c - 1
	fD = Fn6758(m, b, g, Y, 0)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		j = b
		k = g
		l = h
		n = y
		o = X
		p = aC
		q = Y
		r = bl
		s = d
		t = f
		u = e
		v = B
		w = K
		x = 8
		goto a
	}
	aD = fD
	goto X
Y:
	fG = base.B2i32(aD == 0)
	if aD == 0 {
		bP = aC
		goto g
	}
	cD = g + 12
	fH = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = cD
	cF = fG
	cG = fH
	goto Z
ab:
	cJ = 8
	fJ = *(*int32)(unsafe.Add(a, uint32(b+cJ)))
	*(*int32)(unsafe.Add(a, uint32(e+cJ))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = e
	cK = g + 12
	*(*int32)(unsafe.Add(a, uint32(cK))) = e
	*(*uint8)(unsafe.Add(a, uint32(fJ+56))) = uint8(X)
	cL = h + 32
	fK = *(*int32)(unsafe.Add(a, uint32(cL)))
	aF = base.B2i32(fK == 0)
	U = cL
	G = cK
	goto ac
ad:
	if aF != 0 {
		bp = X
		bq = aF
		br = U
		C = bm
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h+20)))
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = fN >> 15
	aH = 0
	aI = fM
	goto ae
af:
	cM = 9
	cN = 0
	m.StepsLeft = c - 1
	fP = Fn6748(m, b, aG, aI, cM, cN, cN)
	a = m.M
	c = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aG
		p = aH
		q = U
		r = G
		s = d
		t = f
		u = e
		v = B
		w = aI
		x = cM
		goto a
	}
	aj = fP
	goto ag
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = aj
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	aa = fS
	ak = bn
	goto ai
aj:
	if aa != 0 {
		aK = aH
		goto ao
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(fU - -64)))
	if cO != 0 {
		goto bL
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+36)))
	cP = fW
bM:
	aJ = cP
	goto ak
bL:
	cP = cO
	goto bM
al:
	cQ = 0
	m.StepsLeft = c - 1
	fY = Fn6748(m, b, aJ, -1, 14, cQ, cQ)
	a = m.M
	c = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aa
		p = aJ
		q = U
		r = G
		s = d
		t = f
		u = e
		v = B
		w = ak
		x = 10
		goto a
	}
	ab = fY
	goto am
an:
	cR = g + 12
	bo = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bo
	*(*int32)(unsafe.Add(a, uint32(cR))) = ab
	cS = bo + 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = ab
	bp = cS
	bq = ab
	br = bo
	C = ak
	goto f
ap:
	m.StepsLeft = c - 1
	f2 = Fn6758(m, b, g, aa, 0)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aa
		p = aK
		q = U
		r = G
		s = d
		t = f
		u = e
		v = B
		w = ak
		x = 11
		goto a
	}
	aL = f2
	goto aq
ar:
	f5 = base.B2i32(aL == 0)
	if aL == 0 {
		bP = aK
		goto g
	}
	cT = f5
	goto as
at:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)))
	cU = h + 20
	f8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	aM = f8
	aN = f7 >> 15
	D = cU
	goto au
av:
	cV = 0
	m.StepsLeft = c - 1
	ga = Fn6748(m, b, aN, aM, 27, cV, cV)
	a = m.M
	c = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		j = b
		k = g
		l = h
		n = y
		o = aM
		p = aN
		q = D
		r = G
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 12
		goto a
	}
	ac = ga
	goto aw
ax:
	cW = 8
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ac+cW))) = cX
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(cX+cY))) = ac
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	cZ = f + cW
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ac
	c0 = ac + cY
	*(*int32)(unsafe.Add(a, uint32(c0))) = f
	aO = base.B2i32(y == 0)
	aP = cZ
	bs = c0
	goto ay
az:
	if aO != 0 {
		c8 = g
		c9 = h
		bu = aO
		da = G
		goto aF
	}
	ge = *(*int32)(unsafe.Add(a, uint32(D)))
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = gf >> 15
	aR = ge
	goto aA
aB:
	c1 = 0
	m.StepsLeft = c - 1
	gh = Fn6748(m, b, aQ, aR, 9, c1, c1)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		j = b
		k = g
		l = aQ
		n = aR
		o = aP
		p = bs
		q = D
		r = G
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 13
		goto a
	}
	al = gh
	goto aC
aD:
	c2 = al + 8
	c3 = g + 12
	bt = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bt
	*(*int32)(unsafe.Add(a, uint32(c3))) = al
	c4 = bt + 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = al
	c5 = c4
	c6 = c2
	c7 = bt
	goto aE
aG:
	bv = 1
	db = f | bv
	*(*int32)(unsafe.Add(a, uint32(z+48))) = db
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = 3
	dc = e | bv
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = dc
	dd = d | bv
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = dd
	R = db
	aS = z + 32
	F = dd
	H = dc
	goto aH
aI:
	m.StepsLeft = c - 1
	gm = Fn3981(m, 5, aS)
	a = m.M
	c = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		j = b
		k = R
		l = aS
		n = bu
		o = aP
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 14
		goto a
	}
	I = gm
	goto aJ
aK:
	bw = 28
	de = d + bw
	gq = *(*int32)(unsafe.Add(a, uint32(de)))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(de))) = gq + bx
	df = d + 32
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	gs = gr | 8
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(gs)
	dg = e + bw
	gt = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = gt + bx
	by = f + bw
	gu = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = gu + bx
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bz = gv & 16
	dh = by
	goto aL
aM:
	if bz == 0 {
		goto bN
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dk = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	gy = base.B2i32(dk != 2)
	if dk != 2 {
		am = gy
		an = bA
		goto b
	}
	bB = bA
bO:
	aT = bB + 4
	bC = bB
	goto aN
bN:
	di = 0
	dj = *(*int32)(unsafe.Add(a, 4))
	gx = base.B2i32(dj == 2)
	if dj == 2 {
		bB = di
		goto bO
	}
	am = gx
	an = di
	goto b
aO:
	gA = m.G1
	if gA == 2 {
		goto bP
	}
	aU = 3
bQ:
	gH = m.G1
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	dl = 0
bS:
	if base.B2i32(gH == 0)|base.B2i32(dl == 0) != 0 {
		goto bT
	}
	dn = aU
bU:
	gR = m.G1
	if gR == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g2 = m.G1
	if g2 == 1 {
		j = b
		k = R
		l = I
		n = aT
		o = bC
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 15
		goto a
	}
	N = dp
	goto aP
bP:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	aU = gG
	goto bQ
bW:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = dm
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + do
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = aU
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + do
	dp = 0
	goto i
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dl = gO
	goto bS
bT:
	dm = 0
	m.StepsLeft = c - 1
	gP = Fn3979(m, dm, aU)
	a = m.M
	c = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bW
	}
	dn = gP
	goto bU
bV:
	dp = dn
	goto i
aQ:
	*(*int32)(unsafe.Add(a, uint32(aT))) = N
	g4 = base.B2i32(N == 0)
	if N == 0 {
		am = g4
		an = N
		goto b
	}
	bD = N & 3
	if bD != 0 {
		am = bD
		an = N
		goto b
	}
	bE = bD
	goto aR
aS:
	m.StepsLeft = c - 1
	Fn5621(m, b, N)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		j = b
		k = R
		l = I
		n = bE
		o = N
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 16
		goto a
	}
	goto aT
aU:
	g8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+4)))
	ad = base.B2i32(I == 0)
	S = g9
	goto aV
aW:
	if ad != 0 {
		goto c
	}
	if I&3 != 0 {
		goto c
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if hb&8 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn10576(m, I)
	a = m.M
	c = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		j = b
		k = R
		l = I
		n = ad
		o = S
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = B
		w = C
		x = 17
		goto a
	}
	goto c
aZ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(I+4))) = dq
	ae = dq
	goto a0
a1:
	m.StepsLeft = c - 1
	hg = Fn3999(m, S, I)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = b
		k = R
		l = I
		n = ad
		o = S
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = ae
		w = C
		x = 18
		goto a
	}
	dr = hg
	goto a2
a3:
	ds = z + 16
	*(*int32)(unsafe.Add(a, uint32(ds))) = F
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(z))) = 7
	bF = ds
	goto a4
a5:
	m.StepsLeft = c - 1
	hk = Fn3981(m, 5, z)
	a = m.M
	c = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = b
		k = R
		l = bF
		n = ad
		o = S
		p = F
		q = D
		r = H
		s = d
		t = f
		u = e
		v = ae
		w = C
		x = 19
		goto a
	}
	L = hk
	goto a6
a7:
	bG = 28
	dt = e + bG
	hn = *(*int32)(unsafe.Add(a, uint32(dt)))
	bH = 1
	du = hn + bH
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	dv = e + 32
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	hp = ho | 8
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(hp)
	bI = f + bG
	hq = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = hq + bH
	bJ = d + bG
	hr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hr + bH
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bK = hs & 16
	ao = du
	ap = bJ
	aq = bI
	goto a8
a9:
	if bK == 0 {
		goto bX
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dx = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	hv = base.B2i32(dx != 2)
	if dx != 2 {
		ar = hv
		ag = ap
		ah = bL
		goto d
	}
	bM = bL
bY:
	aV = bM + 4
	af = bM
	goto ba
bX:
	dw = *(*int32)(unsafe.Add(a, 4))
	hu = base.B2i32(dw == 2)
	if dw == 2 {
		bM = ae
		goto bY
	}
	ar = hu
	ag = ap
	ah = ae
	goto d
bb:
	hx = m.G1
	if hx == 2 {
		goto bZ
	}
	aW = 3
b0:
	hE = m.G1
	hF = m.G1
	if hF == 2 {
		goto b1
	}
	dy = 0
b2:
	if base.B2i32(hE == 0)|base.B2i32(dy == 0) != 0 {
		goto b3
	}
	dA = aW
b4:
	hO = m.G1
	if hO == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hZ = m.G1
	if hZ == 1 {
		j = b
		k = aV
		l = L
		n = ao
		o = S
		p = F
		q = D
		r = H
		s = ap
		t = f
		u = aq
		v = af
		w = C
		x = 20
		goto a
	}
	O = dC
	goto bc
bZ:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	aW = hD
	goto b0
b6:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = dz
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	dB = 4
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + dB
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = aW
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + dB
	dC = 0
	goto j
b1:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	dy = hL
	goto b2
b3:
	dz = 0
	m.StepsLeft = c - 1
	hM = Fn3979(m, dz, aW)
	a = m.M
	c = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		goto b6
	}
	dA = hM
	goto b4
b5:
	dC = dA
	goto j
bd:
	*(*int32)(unsafe.Add(a, uint32(aV))) = O
	h1 = base.B2i32(O == 0)
	if O == 0 {
		ar = h1
		ag = O
		ah = af
		goto d
	}
	bN = O & 3
	if bN != 0 {
		ar = bN
		ag = O
		ah = af
		goto d
	}
	bO = bN
	goto be
bf:
	m.StepsLeft = c - 1
	Fn5621(m, b, O)
	a = m.M
	c = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = b
		k = bO
		l = L
		n = ao
		o = S
		p = F
		q = D
		r = H
		s = O
		t = f
		u = aq
		v = af
		w = C
		x = 21
		goto a
	}
	goto bg
bh:
	h5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+4)))
	aX = h6
	aY = base.B2i32(L == 0)
	goto bi
bj:
	if aY != 0 {
		goto e
	}
	if L&3 != 0 {
		goto e
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if h8&8 != 0 {
		goto e
	}
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn10576(m, L)
	a = m.M
	c = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		j = aX
		k = aY
		l = L
		n = ao
		o = S
		p = F
		q = D
		r = H
		s = ag
		t = f
		u = aq
		v = ah
		w = C
		x = 22
		goto a
	}
	goto e
bm:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
	goto bn
bo:
	m.StepsLeft = c - 1
	id = Fn3999(m, aX, L)
	a = m.M
	c = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		j = aX
		k = aY
		l = L
		n = ao
		o = S
		p = F
		q = D
		r = H
		s = ag
		t = f
		u = aq
		v = ah
		w = C
		x = 23
		goto a
	}
	goto bp
bq:
	dD = F
	goto br
bs:
	m.G0 = z - -64
	m.StepsLeft = c
	return bP
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, jq, jr, js, jt, ju, x, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, v, bh, w, aG, d, fp, fq, fr, A, fs int32
	var B, C, ft, D, J, jK, jL, jM, jN, jO, jP, jQ, e, jR, jS, b3 int32
	var fu, jT, b4, F, b5, f, K, jU, fv, jV, jW, aH, jX, L, jY, b6 int32
	var jZ, j0, j1, b7, S, b8, j2, j3, fw, j4, aI, j5, b9, j6, bi, j7 int32
	var j8, j9, dv, ka, fx, bj, kb, kc, kd, ca, ke, bk, kf, ak, kg, kh int32
	var ki, kj, kk, aa, kl, km, kn, ko, kp, kq, kr, ks, bl, dw, cb, bm int32
	var fy, fz, fA, fB, kt, ku, kv, kw, kx, ky, kz, fC, kA, fD, fE, dx int32
	var cc, cd, bn, fF, fG, fH, kB, fI, kC, fJ, kD, ce, bo, dy, fK, kE int32
	var kF, kG, kH, kI, kJ, fL, kK, fM, fN, kL, kM, fO, fP, kN, kO, kP int32
	var kQ, kR, kS, kT, ab, kU, kV, kW, kX, kY, fQ, kZ, bp, k0, fR, k1 int32
	var k2, cf, k3, fS, fT, dz, k4, cg, k5, k6, k7, fU, fV, dA, k8, aJ int32
	var k9, fW, fX, fY, ch, aK, ci, la, cj, lb, lc, ld, fZ, f0, ck, le int32
	var dB, lf, f1, f2, dC, dD, lg, lh, li, cl, cm, lj, lk, ll, dE, lm int32
	var al, N, f3, c, ln, f4, f5, aL, cn, aM, lo, co, dF, lp, aN, f6 int32
	var am, ac, an, ad, f7, G, O, aO, aP, lq, lr, cp, ls, lt, lu, dG int32
	var lv, cq, lw, lx, cr, ly, lz, lA, dH, lB, lC, f8, f9, lD, bq, cs int32
	var ct, lE, ga, lF, lG, gb, gc, gd, ge, lH, dI, gf, lI, lJ, gg, lK int32
	var dJ, dK, gh, dL, dM, lL, aQ, lM, lN, lO, lP, lQ, ao, lR, lS, lT int32
	var lU, lV, lW, lX, T, cu, br, gi, gj, gk, gl, lY, lZ, l5, l6, l7 int32
	var l8, l9, dN, ma, mb, dO, mc, md, me, dP, bs, dQ, dR, mf, gm, mg int32
	var mh, mi, mj, mk, dS, dT, dU, ml, gn, mm, mn, gp, gq, gr, gs, mo int32
	var mp, mq, mr, ms, mt, ap, mu, mv, mw, mx, aR, aS, my, gt, gu, gv int32
	var gw, dV, bt, bu, bv, mz, cv, gx, dW, bw, mA, mB, mC, gy, cw, cx int32
	var mD, gz, mE, mF, bx, mG, aq, aT, dX, dY, dZ, d0, d1, ar, d2, d3 int32
	var d4, mH, cy, U, mI, aU, gA, as, aV, ae, gB, cz, af, cA, mJ, mK int32
	var cB, mL, mM, mN, cC, mO, gC, gD, mP, cD, cE, by, mQ, gE, mR, mS int32
	var gF, gG, gH, gI, mT, d5, gJ, mU, mV, gK, mW, d6, d7, gL, d8, d9 int32
	var mX, aW, mY, mZ, m0, m1, m2, at, m3, m4, m5, m6, m7, m8, m9, V int32
	var cF, bz, gM, gN, gO, gP, na, nb, nc, nd, ne, nf, ng, ea, nh, ni int32
	var eb, nj, nk, nl, ec, bA, ed, ee, nm, gQ, nn, no, np, nq, nr, ef int32
	var eg, eh, ns, gR, nt, nu, gS, gT, gU, gV, nv, nw, nx, ny, nz, nA int32
	var au, nB, nC, nD, nE, aX, aY, nF, gW, gX, gY, gZ, g0, cG, cH, cI int32
	var nG, cJ, g1, cK, ei, nH, nI, nJ, g2, cL, cM, nK, g3, nL, nM, bB int32
	var nN, g4, bC, g5, g6, g7, g8, g9, ha, cN, hb, nO, bD, hc, bE, aZ int32
	var hd, ag, ah, cO, cP, nP, nQ, cQ, nR, nS, nT, ej, nU, cR, nV, he int32
	var hf, nW, cS, cT, bF, nX, hg, nY, nZ, hh, hi, hj, hk, n0, ek, hl int32
	var n1, n2, hm, n3, el, em, hn, en, eo, n4, a0, n5, n6, n7, n8, n9 int32
	var av, oa, ob, oc, od, oe, of, og, W, cU, bG, ho, hp, hq, hr, oh int32
	var oi, oj, ok, ol, om, on, ep, oo, op, eq, oq, or, os, er, bH, es int32
	var et, ot, hs, ou, ov, ow, ox, oy, eu, ev, ew, oz, ht, oA, oB, hu int32
	var hv, hw, hx, oC, oD, oE, oF, oG, oH, aw, oI, oJ, oK, oL, a1, a2 int32
	var oM, hy, hz, hA, hB, hC, ex, ey, ez, oN, cV, hD, hE, eA, oO, ax int32
	var a3, eB, P, eC, eD, eE, hF, eF, eG, eH, H, oP, cW, Q, oQ, hG int32
	var a4, a5, ay, hH, R, cX, cY, oR, oS, cZ, oT, oU, oV, eI, oW, eJ int32
	var oX, oY, hI, hJ, oZ, bI, c0, c1, o0, hK, o1, o2, hL, hM, hN, hO int32
	var o3, eK, hP, o4, o5, hQ, o6, eL, hR, eM, o7, a6, o8, o9, pa, pb int32
	var pc, az, pd, pe, pf, pg, ph, pi, pj, X, c2, bJ, hS, hT, hU, hV int32
	var pk, pl, pm, pn, po, pp, pq, eN, pr, ps, eO, pt, pu, pv, eP, bK int32
	var eQ, eR, pw, hW, px, py, pz, pA, pB, eS, eT, eU, pC, hX, pD, pE int32
	var hY, hZ, h0, h1, pF, pG, pH, pI, pJ, pK, aA, pL, pM, pN, pO, a7 int32
	var pP, h2, h3, h4, h5, h6, c3, c4, pQ, c5, h7, eV, bL, pR, pS, pT int32
	var h8, c6, c7, pU, h9, pV, pW, bM, pX, bN, bO, ia, ib, ic, id, ie int32
	var ig, ih, pY, ii, a8, a9, aB, ij, ai, c8, c9, pZ, p0, da, p1, p2 int32
	var p3, eW, p4, db, p5, ik, il, p6, bP, dc, dd, p7, im, p8, p9, in int32
	var io, ip, iq, qa, eX, ir, qb, qc, is, qd, eY, it, eZ, qe, ba, qf int32
	var qg, qh, qi, qj, aC, qk, ql, qm, qn, qo, qp, qq, Y, de, bQ, iu int32
	var iv, iw, ix, qr, qs, qt, qu, qv, qw, qx, e0, qy, qz, e1, qA, qB int32
	var qC, e2, bR, e3, e4, qD, iy, qE, qF, qG, qH, qI, e5, e6, e7, qJ int32
	var iz, qK, qL, iA, iB, iC, iD, qM, qN, qO, qP, qQ, qR, aD, qS, qT int32
	var qU, qV, bb, qW, iE, iF, iG, iH, iI, df, dg, qX, dh, iJ, e8, bS int32
	var qY, qZ, q0, iK, di, dj, q1, iL, q2, q3, bT, q4, bc, iM, iN, bU int32
	var iO, iP, iQ, iR, dk, iS, dl, bd, q5, iT, bV, be, bW, iU, dm, aj int32
	var dn, q6, q7, do, q8, q9, ra, e9, rb, dp, rc, iV, iW, rd, bX, dq int32
	var dr, re, iX, rf, rg, iY, iZ, i0, i1, rh, fa, i2, ri, rj, i3, rk int32
	var fb, i4, fc, rl, bf, rm, rn, ro, rp, rq, aE, rr, rs, rt, ru, rv int32
	var rw, rx, Z, ds, bY, i5, i6, i7, i8, ry, rz, rA, rB, rC, rD, rE int32
	var fd, rF, rG, fe, rH, rI, rJ, ff, bZ, fg, fh, rK, i9, rL, rM, rN int32
	var rO, rP, fi, fj, fk, rQ, ja, rR, rS, jb, jc, jd, je, rT, rU, rV int32
	var rW, rX, rY, aF, rZ, r0, r1, r2, bg, r3, jf, jg, jh, ji, jj, fl int32
	var fm, r4, dt, jk, jl, b0, r5, r6, r7, jm, fn, fo, r8, jn, r9, sa int32
	var du, sb, jo, y, sc, jp, E, sd, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, se, sf, sg, sh, si, sj, z, sk, sl, sm int32
	var b1, b2 int64
	I = 0
	jq = m.G1
	if jq == 2 {
		goto F
	}
	v = l0
	bh = l1
	w = l2
	aG = l3
	d = l4
	fp = I
	fq = I
	fr = I
	A = I
	fs = I
	B = I
	C = I
	ft = I
	D = I
	J = I
G:
	jK = m.G1
	if jK == 2 {
		goto H
	}
	e = I
I:
	jR = m.G1
	if jR == 0 {
		goto J
	}
	b4 = fp
	F = fq
	b5 = fr
	f = fs
	K = ft
K:
	jU = m.G1
	fv = 0
	if base.B2i32(jU == fv)|base.B2i32(e == fv) != 0 {
		goto L
	}
	aH = b4
M:
	jX = m.G1
	if jX != 0 {
		goto N
	}
	L = aH + 2
O:
	jY = m.G1
	if jY == 0 {
		goto P
	}
	b6 = bh
Q:
	jZ = m.G1
	if jZ == 0 {
		goto R
	}
	b7 = b6
	S = aG
	b8 = aH
S:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	aI = b8
U:
	j5 = m.G1
	if j5 == 0 {
		goto V
	}
	b9 = b7
W:
	j6 = m.G1
	if j6 == 0 {
		goto X
	}
	bi = b9
Y:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	dv = aI
aa:
	ka = m.G1
	if ka == 0 {
		ch = bi
		aK = dv
		ci = F
		goto l
	}
	fx = bi
	bj = dv
ab:
	kb = m.G1
	if kb == 0 {
		goto ac
	}
	ca = fx
ad:
	ke = m.G1
	if ke == 0 {
		goto ae
	}
	bk = ca
af:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
ah:
	kY = m.G1
	if kY == 0 {
		fT = bk
		dz = bj
		goto ai
	}
	fQ = bk
aj:
	kZ = m.G1
	if kZ != 0 {
		goto ak
	}
	bp = f + 40
al:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(e == 4) != 0 {
		goto am
	}
	cf = bj
an:
	k3 = m.G1
	if cf != 0 {
		goto ao
	}
	fS = 1
ap:
	if fS == 0 {
		fV = bp
		dA = cf
		goto aq
	}
	fT = bp
	dz = cf
ai:
	k4 = m.G1
	if k4 != 0 {
		goto ar
	}
	cg = f + 44
as:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(e == 5) != 0 {
		goto at
	}
	fU = dz
au:
	fV = cg
	dA = fU
aq:
	k8 = m.G1
	if k8 == 0 {
		goto av
	}
	fX = fV
	fY = F
aw:
	ch = fX
	aK = dA
	ci = fY
l:
	la = m.G1
	if la == 0 {
		goto ax
	}
	cj = ch
ay:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(e == 6) != 0 {
		goto az
	}
	fZ = aK
aA:
	f0 = cj
	ck = fZ
aB:
	le = m.G1
	if le == 0 {
		goto aC
	}
	f1 = f0
	f2 = S
	dC = ck
	dD = ci
aD:
	lg = m.G1
	if lg == 0 {
		goto aE
	}
	cl = f1
	cm = f2
aF:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(e == 7) != 0 {
		goto aG
	}
	dE = dC
aH:
	lm = m.G1
	if lm == 0 {
		E = dE
		goto c
	}
	al = cl
	N = cm
	f3 = dE
	c = dD
aI:
	ln = m.G1
	if ln == 0 {
		goto aJ
	}
	aL = f3
	cn = L
	aM = K
aK:
	lo = m.G1
	if lo == 0 {
		goto aL
	}
	aN = al
	f6 = aL
	am = cn
	ac = A
	an = B
	ad = J
aM:
	f7 = w
	G = f6
	O = C
	aO = aM
	aP = D
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lq = m.G1
	if lq == 0 {
		goto aO
	}
	cp = f7
aP:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(e == 8) != 0 {
		goto aQ
	}
	dG = cp
aR:
	lv = m.G1
	if lv != 0 {
		goto aS
	}
	cq = base.B2i32(dG <= 0)
aT:
	lw = m.G1
	if lw == 0 {
		goto aU
	}
	cr = cq
aV:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(e == 9) != 0 {
		goto aW
	}
	dH = cr
aX:
	lB = m.G1
	if lB == 0 {
		goto aY
	}
	bq = dH
	cs = aO
	ct = aP
aZ:
	lE = m.G1
	if lE == 0 {
		goto a0
	}
	dL = O
	dM = ct
a1:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 10) != 0 {
		goto a2
	}
a3:
	aR = dL
	aS = dM
e:
	my = m.G1
	if my == 0 {
		goto a4
	}
	gv = cs
	gw = aS
a5:
	dV = bq
	bt = aR
	bu = gv
	bv = gw
m:
	mz = m.G1
	if mz == 0 {
		goto a6
	}
	dW = dV
	bw = G
a7:
	mA = m.G1
	if mA == 0 {
		goto a8
	}
	cw = v
	cx = aN
a9:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(e == 11) != 0 {
		goto ba
	}
	bx = bw
bb:
	mG = m.G1
	if mG == 0 {
		goto bc
	}
	aq = cw
	aT = cx
	dX = dW
	dY = bx
	dZ = am
	d0 = ac
	d1 = an
	ar = bt
	d2 = bu
	d3 = bv
	d4 = ad
bd:
	mH = m.G1
	if mH == 0 {
		goto be
	}
	cy = dX
	U = N
bf:
	mI = m.G1
	if mI == 0 {
		goto bg
	}
	aU = cy
	gA = dY
	as = d1
	aV = d2
bh:
	ae = gA
	gB = dZ
	cz = d0
	af = d3
	cA = d4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = m.G1
	if mJ == 0 {
		goto bj
	}
	cB = gB
bk:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(e == 12) != 0 {
		goto bl
	}
	cC = cB
bm:
	mO = m.G1
	if mO == 0 {
		goto bn
	}
	cD = cC
	cE = cz
	by = cA
bo:
	mQ = m.G1
	if mQ == 0 {
		goto bp
	}
	d8 = cE
	d9 = af
bq:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(e == 13) != 0 {
		goto br
	}
bs:
	aX = d8
	aY = d9
f:
	nF = m.G1
	if nF == 0 {
		goto bt
	}
	gY = cD
	gZ = aX
bu:
	g0 = gY
	cG = gZ
	cH = aY
	cI = by
bv:
	nG = m.G1
	if nG == 0 {
		goto bw
	}
	cK = ae
	ei = g0
bx:
	nH = m.G1
	if nH == 0 {
		goto by
	}
	cL = aq
	cM = aT
bz:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(e == 14) != 0 {
		goto bA
	}
	bB = cK
bB:
	nN = m.G1
	if nN == 0 {
		goto bC
	}
	g4 = cL
	bC = cM
	g5 = aU
	g6 = bB
	g7 = ei
	g8 = cG
	g9 = as
	ha = aV
	cN = cH
	hb = cI
bD:
	nO = m.G1
	if nO == 0 {
		goto bE
	}
	bD = g4
	hc = g6
	bE = g7
	aZ = ha
bF:
	hd = g5
	ag = hc
	ah = g8
	cO = g9
	cP = hb
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = m.G1
	if nP == 0 {
		goto bH
	}
	cQ = hd
bI:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(e == 15) != 0 {
		goto bJ
	}
	ej = cQ
bK:
	nU = m.G1
	if nU != 0 {
		goto bL
	}
	cR = base.B2i32(ej == 0)
bM:
	nV = m.G1
	if nV == 0 {
		goto bN
	}
	cS = cR
	cT = cO
	bF = cP
bO:
	nX = m.G1
	if nX == 0 {
		goto bP
	}
	en = ah
	eo = cT
bQ:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(e == 16) != 0 {
		goto bR
	}
bS:
	a1 = en
	a2 = eo
g:
	oM = m.G1
	if oM == 0 {
		goto bT
	}
	hA = cS
	hB = a2
bU:
	hC = hA
	ex = a1
	ey = hB
	ez = bF
bV:
	oN = m.G1
	if oN == 0 {
		goto bW
	}
	hE = hC
	eA = ag
bX:
	oO = m.G1
	if oO == 0 {
		y = eA
		goto b
	}
	ax = bD
	a3 = bC
	eB = hE
	P = U
	eC = eA
	eD = bE
	eE = ex
	hF = ey
	eF = ar
	eG = aZ
	eH = cN
	H = ez
bY:
	oP = m.G1
	if oP == 0 {
		goto bZ
	}
	cW = eB
	Q = hF
b0:
	oQ = m.G1
	if oQ == 0 {
		goto b1
	}
	hG = eC
	a4 = eD
	a5 = eE
	ay = eH
b2:
	hH = cW
	R = hG
	cX = eF
	cY = eG
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = m.G1
	if oR == 0 {
		goto b4
	}
	cZ = hH
b5:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(e == 17) != 0 {
		goto b6
	}
	eI = cZ
b7:
	oW = m.G1
	if oW != 0 {
		goto b8
	}
	eJ = base.B2i32(eI == 0)
b9:
	oX = m.G1
	if oX == 0 {
		goto ca
	}
	bI = eJ
	c0 = cX
	c1 = cY
cb:
	o0 = m.G1
	if o0 == 0 {
		goto cc
	}
	eM = c0
cd:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(e == 18) != 0 {
		goto ce
	}
cf:
	a7 = eM
h:
	pP = m.G1
	if pP == 0 {
		goto cg
	}
	h4 = a7
	h5 = c1
ch:
	h6 = bI
	c3 = h4
	c4 = h5
ci:
	pQ = m.G1
	if pQ == 0 {
		goto cj
	}
	eV = h6
	bL = R
ck:
	pR = m.G1
	if pR == 0 {
		goto cl
	}
	c6 = ax
	c7 = a3
cm:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(e == 19) != 0 {
		goto cn
	}
	bM = bL
co:
	pX = m.G1
	if pX == 0 {
		goto cp
	}
	bN = c6
	bO = c7
	ia = eV
	ib = bM
	ic = a4
	id = a5
	ie = c3
	ig = c4
	ih = ay
cq:
	pY = m.G1
	if pY == 0 {
		goto cr
	}
	ii = ib
	a8 = id
	a9 = ig
	aB = ih
cs:
	ij = ia
	ai = ii
	c8 = ic
	c9 = ie
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = m.G1
	if pZ == 0 {
		goto cu
	}
	da = ij
cv:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(e == 20) != 0 {
		goto cw
	}
	eW = da
cx:
	p4 = m.G1
	if p4 != 0 {
		goto cy
	}
	db = base.B2i32(eW == 0)
cz:
	p5 = m.G1
	if p5 == 0 {
		goto cA
	}
	bP = db
	dc = c8
	dd = c9
cB:
	p7 = m.G1
	if p7 == 0 {
		goto cC
	}
	eZ = dd
cD:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(e == 21) != 0 {
		goto cE
	}
cF:
	bb = eZ
i:
	qW = m.G1
	if qW == 0 {
		goto cG
	}
	iG = dc
	iH = bb
cH:
	iI = bP
	df = iG
	dg = iH
cI:
	qX = m.G1
	if qX == 0 {
		goto cJ
	}
	e8 = iI
	bS = ai
cK:
	qY = m.G1
	if qY == 0 {
		goto cL
	}
	di = bN
	dj = bO
cM:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(e == 22) != 0 {
		goto cN
	}
	bT = bS
cO:
	q4 = m.G1
	if q4 == 0 {
		goto cP
	}
	bc = di
	iM = dj
	iN = e8
	bU = P
	iO = bT
	iP = df
	iQ = a8
	iR = Q
	dk = dg
	iS = a9
	dl = aB
	bd = H
cQ:
	q5 = m.G1
	if q5 == 0 {
		goto cR
	}
	iT = iO
	bV = iP
	be = iR
	bW = iS
cS:
	iU = iM
	dm = iN
	aj = iT
	dn = iQ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = m.G1
	if q6 == 0 {
		goto cU
	}
	do = iU
cV:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(e == 23) != 0 {
		goto cW
	}
	e9 = do
cX:
	rb = m.G1
	if rb != 0 {
		goto cY
	}
	dp = base.B2i32(e9 == 0)
cZ:
	rc = m.G1
	if rc == 0 {
		goto c0
	}
	bX = dp
	dq = dm
	dr = dn
c1:
	re = m.G1
	if re == 0 {
		goto c2
	}
	fc = dr
c3:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(e == 24) != 0 {
		goto c4
	}
c5:
	bg = fc
j:
	r3 = m.G1
	if r3 == 0 {
		goto c6
	}
	jh = dq
	ji = bg
c7:
	jj = bX
	fl = jh
	fm = ji
c8:
	r4 = m.G1
	if r4 == 0 {
		goto c9
	}
	jl = jj
	b0 = aj
da:
	r5 = m.G1
	if r5 == 0 {
		goto db
	}
	fn = bc
	fo = jl
dc:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(e == 25) != 0 {
		goto dd
	}
	du = b0
de:
	sb = m.G1
	if du != 0 {
		goto df
	}
	jo = 1
dg:
	if jo == 0 {
		E = du
		goto c
	}
	y = du
b:
	sc = m.G1
	if sc != 0 {
		goto dh
	}
	jp = 0
di:
	E = jp
c:
	sd = m.G1
	if sd == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 60
	ju = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	jw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(x)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	jC = *(*int32)(unsafe.Add(a, uint32(x)+32))
	jD = *(*int32)(unsafe.Add(a, uint32(x)+36))
	jE = *(*int32)(unsafe.Add(a, uint32(x)+40))
	jF = *(*int32)(unsafe.Add(a, uint32(x)+44))
	jG = *(*int32)(unsafe.Add(a, uint32(x)+48))
	jH = *(*int32)(unsafe.Add(a, uint32(x)+52))
	jI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = jv
	bh = jJ
	w = jw
	aG = jx
	d = jy
	fp = jz
	fq = jA
	fr = jB
	A = jC
	fs = jD
	B = jE
	C = jF
	ft = jG
	D = jH
	J = jI
	goto G
a:
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = u
	sg = m.G2
	sh = m.G2
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = si + 4
	sj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = t
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm + 60
	m.StepsLeft = b
	return 0
H:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	e = jQ
	goto I
J:
	jS = m.G0
	b3 = jS - 96
	m.G0 = b3
	fu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	jT = *(*int32)(unsafe.Add(a, uint32(fu+52)))
	b4 = b3 + 88
	F = fu
	b5 = b3 + 92
	f = b3
	K = jT
	goto K
L:
	m.StepsLeft = b - 1
	jV = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, b4, b5, F)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		g = v
		h = bh
		i = w
		j = aG
		k = b4
		l = F
		n = b5
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 0
		goto a
	}
	aH = jV
	goto M
N:
	L = b5
	goto O
P:
	switch L {
	case 0:
		al = bh
		N = aG
		f3 = aH
		c = F
		goto aI
	default:
		E = aH
		goto c
	case 2:
	}
	b6 = base.B2i32(aG == 0)
	goto Q
R:
	if b6 != 0 {
		f1 = b6
		f2 = aG
		dC = aH
		dD = F
		goto aD
	}
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = b1
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = b1
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	j1 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	b7 = f + 44
	S = j0
	b8 = j1
	goto S
T:
	m.StepsLeft = b - 1
	j3 = Fn9046(m, b7, w, d, S, b8)
	a = m.M
	b = m.StepsLeft
	fw = 1
	j4 = m.G1
	if j4 == fw {
		g = v
		h = b7
		i = w
		j = S
		k = b8
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = fw
		goto a
	}
	aI = j3
	goto U
V:
	if aI != 0 {
		E = aI
		goto c
	}
	b9 = base.B2i32(w == 0)
	goto W
X:
	if b9 != 0 {
		fx = b9
		bj = aI
		goto ab
	}
	bi = f + 84
	goto Y
Z:
	m.StepsLeft = b - 1
	j8 = Fn9038(m, bi, d, 128, -1, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		g = v
		h = bi
		i = w
		j = S
		k = aI
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 2
		goto a
	}
	dv = j8
	goto aa
ac:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = b2
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = b2
	kc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc+12)))
	ca = base.B2i32(1 < kd)
	goto ad
ae:
	if ca != 0 {
		fQ = ca
		goto aj
	}
	bk = f + 8
	goto af
ag:
	ak = 0
	kg = m.G1
	if kg == 2 {
		goto dk
	}
	bl = d
	dw = bk
	cb = ak
	bm = 127
	fy = ak
	fz = ak
	fA = ak
	fB = ak
dl:
	kt = m.G1
	if kt == 2 {
		goto dm
	}
	fC = ak
dn:
	kA = m.G1
	if kA == 0 {
		goto do
	}
	dx = fy
	cc = fA
	cd = fB
dp:
	bn = cb
	fF = bm
	fG = fz
	fH = ak
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = m.G1
	if kB == 0 {
		goto dr
	}
	ce = bn
	bo = fF
	dy = fG
	fK = fH
ds:
	kE = m.G1
	if kE == 0 {
		goto dt
	}
du:
	kK = m.G1
	fM = 0
	if base.B2i32(kK == fM)|base.B2i32(fC == fM) != 0 {
		goto dv
	}
d:
	kM = m.G1
	if kM == 0 {
		goto dw
	}
k:
	kX = m.G1
	if kX == 1 {
		g = v
		h = bk
		i = w
		j = S
		k = bj
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 3
		goto a
	}
	goto ah
dk:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 32
	kk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(aa)))
	km = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	kp = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ks = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	bl = kl
	dw = km
	cb = kn
	bm = ko
	fy = ks
	fz = kq
	fA = kp
	fB = kr
	goto dl
dx:
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = fN
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 4
	kT = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = dx
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + 32
	goto k
dm:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	fC = kz
	goto dn
do:
	if bm < cb {
		goto k
	}
	if 255 < cb {
		goto k
	}
	fD = 255
	if fD <= bm {
		goto dy
	}
	fE = bm
dz:
	dx = bl + 12
	cc = bl + 116
	cd = fE
	goto dp
dy:
	fE = fD
	goto dz
dr:
	fI = int32(1) << (uint(bn&7) % 32)
	kC = base.I32_div_s(bn, int32(8))
	fJ = kC + dw
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	ce = fJ
	bo = bn
	dy = fI
	fK = base.B2i32(fI&kD == 0)
	goto ds
dt:
	if fK != 0 {
		goto d
	}
	kF = *(*int32)(unsafe.Add(a, _consts[37]))
	if kF == 4283 {
		goto d
	}
	m.StepsLeft = b - 1
	kG = Fn10992(m)
	a = m.M
	b = m.StepsLeft
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	if kH&-3 == 0 {
		goto d
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dx)))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+11))))
	if kJ&4 == 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if fL&67108864 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fL | 67108864
	goto du
dv:
	fN = 0
	m.StepsLeft = b - 1
	Fn9022(m, bl, 25274433, fN)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dx
	}
	goto d
dw:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	fP = dy | fO
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(fP)
	kN = base.B2i32(bo < cd)
	if bo < cd {
		bn = bo + 1
		fF = kN
		fG = fP
		fH = fO
		goto dq
	}
	goto k
ak:
	bp = fQ
	goto al
am:
	fR = 1
	m.StepsLeft = b - 1
	k1 = Fn9038(m, bp, d, 0, 127, fR)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == fR {
		g = v
		h = bp
		i = w
		j = S
		k = bj
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 4
		goto a
	}
	cf = k1
	goto an
ao:
	fS = k3
	goto ap
ar:
	cg = fT
	goto as
at:
	m.StepsLeft = b - 1
	k6 = Fn9045(m, cg, f, d)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		g = v
		h = cg
		i = w
		j = S
		k = dz
		l = F
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 5
		goto a
	}
	fU = k6
	goto au
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	k9 = base.B2i32(aJ == 0)
	if aJ == 0 {
		ch = k9
		aK = dA
		ci = aJ
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	Fn12710(m, fW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12710(m, aJ)
	a = m.M
	b = m.StepsLeft
	fX = fW
	fY = aJ
	goto aw
ax:
	if aK != 0 {
		f0 = ch
		ck = aK
		goto aB
	}
	cj = f + 44
	goto ay
az:
	m.StepsLeft = b - 1
	lc = Fn9048(m, v, cj, d)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		g = v
		h = cj
		i = w
		j = S
		k = aK
		l = ci
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 6
		goto a
	}
	fZ = lc
	goto aA
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if dB == 0 {
		E = ck
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dB)))
	m.StepsLeft = b - 1
	Fn12710(m, lf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12710(m, dB)
	a = m.M
	b = m.StepsLeft
	E = ck
	goto c
aE:
	lh = *(*int32)(unsafe.Add(a, uint32(f)+92))
	li = *(*int32)(unsafe.Add(a, uint32(f)+88))
	cl = li
	cm = lh
	goto aF
aG:
	m.StepsLeft = b - 1
	lk = Fn9046(m, v, w, d, cl, cm)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		g = v
		h = cl
		i = w
		j = cm
		k = dC
		l = dD
		n = L
		o = A
		p = B
		q = C
		r = K
		s = D
		t = J
		u = 7
		goto a
	}
	dE = lk
	goto aH
aJ:
	f4 = -11
	if 14 < uint32(al) {
		E = f4
		goto c
	}
	f5 = int32(1) << (uint(al) % 32)
	aL = f4
	cn = f5
	aM = f5 & 28510
	goto aK
aL:
	if aM != 0 {
		aq = v
		aT = al
		dX = w
		dY = aL
		dZ = cn
		d0 = A
		d1 = B
		ar = C
		d2 = aM
		d3 = D
		d4 = J
		goto bd
	}
	if N != 0 {
		goto dA
	}
	co = 256
dB:
	dF = cn & 160
	if dF != 0 {
		ax = v
		a3 = al
		eB = w
		P = N
		eC = aL
		eD = dF
		eE = A
		hF = B
		eF = C
		eG = aM
		eH = D
		H = co
		goto bY
	}
	if al != 12 {
		E = aL
		goto c
	}
	lp = base.B2i32(w == 0)
	if w == 0 {
		bc = v
		iM = lp
		iN = w
		bU = N
		iO = aL
		iP = dF
		iQ = A
		iR = B
		dk = C
		iS = aM
		dl = D
		bd = co
		goto cQ
	}
	aN = c + 24
	f6 = 0
	am = c + 48
	ac = d + 116
	an = v + 8
	ad = co
	goto aM
dA:
	co = 128
	goto dB
aO:
	lr = *(*int32)(unsafe.Add(a, uint32(aN)))
	cp = lr
	goto aP
aQ:
	m.StepsLeft = b - 1
	lt = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, G, c)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		g = v
		h = aN
		i = cp
		j = N
		k = G
		l = c
		n = am
		o = ac
		p = an
		q = O
		r = aO
		s = aP
		t = ad
		u = 8
		goto a
	}
	dG = lt
	goto aR
aS:
	cq = dG
	goto aT
aU:
	if cq != 0 {
		dV = cq
		bt = O
		bu = aO
		bv = aP
		goto m
	}
	lx = *(*int32)(unsafe.Add(a, uint32(am)))
	cr = lx
	goto aV
aW:
	m.StepsLeft = b - 1
	lz = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, G, 12, c)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		g = v
		h = aN
		i = cr
		j = N
		k = G
		l = c
		n = am
		o = ac
		p = an
		q = O
		r = aO
		s = aP
		t = ad
		u = 9
		goto a
	}
	dH = lz
	goto aX
aY:
	if dH != 0 {
		goto dC
	}
dD:
	f8 = int32(1) << (uint(G&7) % 32)
	f9 = an + int32(uint32(G)>>3)
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	bq = f9
	cs = f8
	ct = base.B2i32(f8&lD == 0)
	goto aZ
dC:
	lC = base.B2i32(uint32(G) < uint32(ad))
	if uint32(G) < uint32(ad) {
		dV = lC
		bt = O
		bu = aO
		bv = aP
		goto m
	}
	goto dD
a0:
	if ct != 0 {
		aR = O
		aS = ct
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, _consts[37]))
	lF = base.B2i32(ga == 4283)
	if ga == 4283 {
		aR = O
		aS = lF
		goto e
	}
	lG = m.G0
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	if gb != 0 {
		dI = gb
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(lG-16)+12)) = gc
	gd = 0
	ge = *(*int32)(unsafe.Add(a, uint32(gc+28)))
	if ge == gd {
		dI = gd
		goto n
	}
	lH = *(*int32)(unsafe.Add(a, uint32(ge+12)))
	dI = lH
n:
	gf = *(*int32)(unsafe.Add(a, uint32(dI+312)))
	lI = base.B2i32(gf&-3 == 0)
	if gf&-3 == 0 {
		aR = O
		aS = lI
		goto e
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+11))))
	lK = base.B2i32(gg&4 == 0)
	if gg&4 == 0 {
		aR = O
		aS = lK
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	dK = dJ & 67108864
	if dK != 0 {
		aR = dK
		aS = dJ
		goto e
	}
	gh = dJ | 67108864
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	dL = dK
	dM = gh
	goto a1
a2:
	aQ = 0
	lM = m.G1
	if lM == 2 {
		goto dE
	}
	T = d
	cu = 25274433
	br = aQ
	gi = aQ
	gj = aQ
	gk = aQ
	gl = aQ
dF:
	lY = m.G1
	if lY == 2 {
		goto dG
	}
	dN = aQ
dH:
	ma = m.G1
	if ma == 0 {
		goto dI
	}
	dP = gi
	bs = gj
	dQ = gk
	dR = gl
dJ:
	mf = m.G1
	gm = 0
	if base.B2i32(mf == gm)|base.B2i32(dN == gm) != 0 {
		goto dK
	}
dL:
	mh = m.G1
	if mh == 0 {
		goto dM
	}
	dS = T
	dT = cu
	dU = br
dN:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(dN == 1) != 0 {
		goto dO
	}
dP:
	mn = m.G1
	if mn == 0 {
		goto dQ
	}
o:
	mx = m.G1
	if mx == 1 {
		g = v
		h = aN
		i = bq
		j = N
		k = G
		l = c
		n = am
		o = ac
		p = an
		q = dL
		r = cs
		s = dM
		t = ad
		u = 10
		goto a
	}
	goto a3
dE:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 28
	lQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(ao)))
	lS = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	T = lR
	cu = lS
	br = lT
	gi = lX
	gj = lU
	gk = lV
	gl = lW
	goto dF
p:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = gs
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = gp
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dP
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 28
	goto o
dG:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	dN = l9
	goto dH
dI:
	mb = m.G0
	dO = mb - 272
	m.G0 = dO
	*(*int32)(unsafe.Add(a, uint32(dO)+268)) = br
	mc = *(*int32)(unsafe.Add(a, uint32(T+32)))
	md = *(*int32)(unsafe.Add(a, uint32(T+8)))
	me = *(*int32)(unsafe.Add(a, uint32(T+36)))
	dP = me
	bs = dO
	dQ = md
	dR = mc
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn8963(m, bs, 256, dQ, dR, dP, cu, br)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		gp = T
		gq = cu
		gr = br
		gs = 0
		goto p
	}
	goto dL
dM:
	mi = *(*int32)(unsafe.Add(a, uint32(T+128)))
	mj = *(*int32)(unsafe.Add(a, uint32(T+120)))
	mk = *(*int32)(unsafe.Add(a, uint32(T+124)))
	dS = mk
	dT = mi
	dU = mj
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn8728(m, dT, dU, dS, bs)
	a = m.M
	b = m.StepsLeft
	gn = 1
	mm = m.G1
	if mm == gn {
		gp = dS
		gq = dT
		gr = dU
		gs = gn
		goto p
	}
	goto dP
dQ:
	m.G0 = bs + 272
	goto o
a4:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	gu = cs | gt
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(gu)
	gv = gu
	gw = gt
	goto a5
a6:
	cv = G + 1
	gx = base.B2i32(cv != 256)
	if cv != 256 {
		f7 = gx
		G = cv
		O = bt
		aO = bu
		aP = bv
		goto aN
	}
	dW = gx
	bw = cv
	goto a7
a8:
	if N == 0 {
		y = bw
		goto b
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if mB == 1 {
		y = bw
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if mC <= 1 {
		goto dR
	}
	gy = 0
dS:
	cw = v + 40
	cx = gy
	goto a9
dR:
	gy = 128
	goto dS
ba:
	gz = 1
	m.StepsLeft = b - 1
	mE = Fn9038(m, cw, d, cx, -1, gz)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == gz {
		g = cw
		h = cx
		i = dW
		j = N
		k = bw
		l = c
		n = am
		o = ac
		p = an
		q = bt
		r = bu
		s = bv
		t = ad
		u = 11
		goto a
	}
	bx = mE
	goto bb
bc:
	if bx == 0 {
		y = bx
		goto b
	}
	E = bx
	goto c
be:
	cy = base.B2i32(dX == 0)
	U = aq + 8
	goto bf
bg:
	if cy != 0 {
		g4 = aq
		bC = aT
		g5 = cy
		g6 = dY
		g7 = dZ
		g8 = d0
		g9 = d1
		ha = d2
		cN = d3
		hb = d4
		goto bD
	}
	aU = c + 48
	gA = 0
	as = d + 116
	aV = d + 12
	goto bh
bj:
	mK = *(*int32)(unsafe.Add(a, uint32(aU)))
	cB = mK
	goto bk
bl:
	m.StepsLeft = b - 1
	mM = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, ae, aT, c)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		g = aq
		h = aT
		i = aU
		j = U
		k = ae
		l = c
		n = cB
		o = cz
		p = as
		q = ar
		r = aV
		s = af
		t = cA
		u = 12
		goto a
	}
	cC = mM
	goto bm
bn:
	if cC != 0 {
		g0 = cC
		cG = cz
		cH = af
		cI = cA
		goto bv
	}
	gC = int32(1) << (uint(ae&7) % 32)
	gD = int32(uint32(ae)>>3) + U
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	cD = gC
	cE = base.B2i32(gC&mP == 0)
	by = gD
	goto bo
bp:
	if cE != 0 {
		aX = cE
		aY = af
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, _consts[37]))
	mR = base.B2i32(gE == 4283)
	if gE == 4283 {
		aX = mR
		aY = af
		goto f
	}
	mS = m.G0
	gF = *(*int32)(unsafe.Add(a, _consts[33]))
	if gF != 0 {
		d5 = gF
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(mS-16)+12)) = gG
	gH = 0
	gI = *(*int32)(unsafe.Add(a, uint32(gG+28)))
	if gI == gH {
		d5 = gH
		goto q
	}
	mT = *(*int32)(unsafe.Add(a, uint32(gI+12)))
	d5 = mT
q:
	gJ = *(*int32)(unsafe.Add(a, uint32(d5+312)))
	mU = base.B2i32(gJ&-3 == 0)
	if gJ&-3 == 0 {
		aX = mU
		aY = af
		goto f
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aV)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(mV+11))))
	mW = base.B2i32(gK&4 == 0)
	if gK&4 == 0 {
		aX = mW
		aY = af
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)))
	d7 = d6 & 67108864
	if d7 != 0 {
		aX = d6
		aY = d7
		goto f
	}
	gL = d6 | 67108864
	*(*int32)(unsafe.Add(a, uint32(as))) = gL
	d8 = gL
	d9 = d7
	goto bq
br:
	aW = 0
	mY = m.G1
	if mY == 2 {
		goto dT
	}
	V = d
	cF = 25274433
	bz = aW
	gM = aW
	gN = aW
	gO = aW
	gP = aW
dU:
	na = m.G1
	if na == 2 {
		goto dV
	}
	ea = aW
dW:
	nh = m.G1
	if nh == 0 {
		goto dX
	}
	ec = gM
	bA = gN
	ed = gO
	ee = gP
dY:
	nm = m.G1
	gQ = 0
	if base.B2i32(nm == gQ)|base.B2i32(ea == gQ) != 0 {
		goto dZ
	}
d0:
	no = m.G1
	if no == 0 {
		goto d1
	}
	ef = V
	eg = cF
	eh = bz
d2:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(ea == 1) != 0 {
		goto d3
	}
d4:
	nu = m.G1
	if nu == 0 {
		goto d5
	}
r:
	nE = m.G1
	if nE == 1 {
		g = aq
		h = aT
		i = aU
		j = U
		k = ae
		l = c
		n = cD
		o = d8
		p = as
		q = ar
		r = aV
		s = d9
		t = by
		u = 13
		goto a
	}
	goto bs
dT:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 28
	m2 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(at)))
	m4 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	m8 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	V = m3
	cF = m4
	bz = m5
	gM = m9
	gN = m6
	gO = m7
	gP = m8
	goto dU
s:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = gV
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	nA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gS
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = gT
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = ec
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 28
	goto r
dV:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 4
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	ea = ng
	goto dW
dX:
	ni = m.G0
	eb = ni - 272
	m.G0 = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+268)) = bz
	nj = *(*int32)(unsafe.Add(a, uint32(V+32)))
	nk = *(*int32)(unsafe.Add(a, uint32(V+8)))
	nl = *(*int32)(unsafe.Add(a, uint32(V+36)))
	ec = nl
	bA = eb
	ed = nk
	ee = nj
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn8963(m, bA, 256, ed, ee, ec, cF, bz)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		gS = V
		gT = cF
		gU = bz
		gV = 0
		goto s
	}
	goto d0
d1:
	np = *(*int32)(unsafe.Add(a, uint32(V+128)))
	nq = *(*int32)(unsafe.Add(a, uint32(V+120)))
	nr = *(*int32)(unsafe.Add(a, uint32(V+124)))
	ef = nr
	eg = np
	eh = nq
	goto d2
d3:
	m.StepsLeft = b - 1
	Fn8728(m, eg, eh, ef, bA)
	a = m.M
	b = m.StepsLeft
	gR = 1
	nt = m.G1
	if nt == gR {
		gS = ef
		gT = eg
		gU = eh
		gV = gR
		goto s
	}
	goto d4
d5:
	m.G0 = bA + 272
	goto r
bt:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gX = cD | gW
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gX)
	gY = gX
	gZ = gW
	goto bu
bw:
	cJ = ae + 1
	g1 = base.B2i32(cJ != 256)
	if cJ != 256 {
		ae = cJ
		gB = g1
		cz = cG
		af = cH
		cA = cI
		goto bi
	}
	cK = cJ
	ei = g1
	goto bx
by:
	nI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if nI == 1 {
		y = cK
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if nJ <= 1 {
		goto d6
	}
	g2 = 0
d7:
	cL = aq + 40
	cM = g2
	goto bz
d6:
	g2 = 128
	goto d7
bA:
	g3 = 1
	m.StepsLeft = b - 1
	nL = Fn9038(m, cL, d, cM, -1, g3)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == g3 {
		g = cL
		h = cM
		i = aU
		j = U
		k = cK
		l = c
		n = ei
		o = cG
		p = as
		q = ar
		r = aV
		s = cH
		t = cI
		u = 14
		goto a
	}
	bB = nL
	goto bB
bC:
	if bB == 0 {
		y = bB
		goto b
	}
	E = bB
	goto c
bE:
	bD = d + 12
	hc = 0
	bE = c + 48
	aZ = d + 116
	goto bF
bH:
	nQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	cQ = nQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	nS = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, ag, bC, c)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		g = bD
		h = bC
		i = cQ
		j = U
		k = ag
		l = c
		n = bE
		o = ah
		p = cO
		q = ar
		r = aZ
		s = cN
		t = cP
		u = 15
		goto a
	}
	ej = nS
	goto bK
bL:
	cR = ej
	goto bM
bN:
	if cR != 0 {
		hC = cR
		ex = ah
		ey = cO
		ez = cP
		goto bV
	}
	he = int32(1) << (uint(ag&7) % 32)
	hf = int32(uint32(ag)>>3) + U
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	cS = he
	cT = base.B2i32(he&nW == 0)
	bF = hf
	goto bO
bP:
	if cT != 0 {
		a1 = ah
		a2 = cT
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, _consts[37]))
	nY = base.B2i32(hg == 4283)
	if hg == 4283 {
		a1 = ah
		a2 = nY
		goto g
	}
	nZ = m.G0
	hh = *(*int32)(unsafe.Add(a, _consts[33]))
	if hh != 0 {
		ek = hh
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(nZ-16)+12)) = hi
	hj = 0
	hk = *(*int32)(unsafe.Add(a, uint32(hi+28)))
	if hk == hj {
		ek = hj
		goto t
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(hk+12)))
	ek = n0
t:
	hl = *(*int32)(unsafe.Add(a, uint32(ek+312)))
	n1 = base.B2i32(hl&-3 == 0)
	if hl&-3 == 0 {
		a1 = ah
		a2 = n1
		goto g
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(n2+11))))
	n3 = base.B2i32(hm&4 == 0)
	if hm&4 == 0 {
		a1 = ah
		a2 = n3
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(aZ)))
	em = el & 67108864
	if em != 0 {
		a1 = em
		a2 = el
		goto g
	}
	hn = el | 67108864
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn
	en = em
	eo = hn
	goto bQ
bR:
	a0 = 0
	n5 = m.G1
	if n5 == 2 {
		goto d8
	}
	W = d
	cU = 25274433
	bG = a0
	ho = a0
	hp = a0
	hq = a0
	hr = a0
d9:
	oh = m.G1
	if oh == 2 {
		goto ea
	}
	ep = a0
eb:
	oo = m.G1
	if oo == 0 {
		goto ec
	}
	er = ho
	bH = hp
	es = hq
	et = hr
ed:
	ot = m.G1
	hs = 0
	if base.B2i32(ot == hs)|base.B2i32(ep == hs) != 0 {
		goto ee
	}
ef:
	ov = m.G1
	if ov == 0 {
		goto eg
	}
	eu = W
	ev = cU
	ew = bG
eh:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(ep == 1) != 0 {
		goto ei
	}
ej:
	oB = m.G1
	if oB == 0 {
		goto ek
	}
u:
	oL = m.G1
	if oL == 1 {
		g = bD
		h = bC
		i = cS
		j = U
		k = ag
		l = c
		n = bE
		o = en
		p = eo
		q = ar
		r = aZ
		s = cN
		t = bF
		u = 16
		goto a
	}
	goto bS
d8:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 28
	n9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(n9)))
	oa = *(*int32)(unsafe.Add(a, uint32(av)))
	ob = *(*int32)(unsafe.Add(a, uint32(av)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	od = *(*int32)(unsafe.Add(a, uint32(av)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(av)+16))
	of = *(*int32)(unsafe.Add(a, uint32(av)+20))
	og = *(*int32)(unsafe.Add(a, uint32(av)+24))
	W = oa
	cU = ob
	bG = oc
	ho = og
	hp = od
	hq = oe
	hr = of
	goto d9
v:
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = hx
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 4
	oH = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = hu
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = er
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + 28
	goto u
ea:
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok - 4
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	ep = on
	goto eb
ec:
	op = m.G0
	eq = op - 272
	m.G0 = eq
	*(*int32)(unsafe.Add(a, uint32(eq)+268)) = bG
	oq = *(*int32)(unsafe.Add(a, uint32(W+32)))
	or = *(*int32)(unsafe.Add(a, uint32(W+8)))
	os = *(*int32)(unsafe.Add(a, uint32(W+36)))
	er = os
	bH = eq
	es = or
	et = oq
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn8963(m, bH, 256, es, et, er, cU, bG)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == 1 {
		hu = W
		hv = cU
		hw = bG
		hx = 0
		goto v
	}
	goto ef
eg:
	ow = *(*int32)(unsafe.Add(a, uint32(W+128)))
	ox = *(*int32)(unsafe.Add(a, uint32(W+120)))
	oy = *(*int32)(unsafe.Add(a, uint32(W+124)))
	eu = oy
	ev = ow
	ew = ox
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn8728(m, ev, ew, eu, bH)
	a = m.M
	b = m.StepsLeft
	ht = 1
	oA = m.G1
	if oA == ht {
		hu = eu
		hv = ev
		hw = ew
		hx = ht
		goto v
	}
	goto ej
ek:
	m.G0 = bH + 272
	goto u
bT:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	hz = hy | cS
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(hz)
	hA = hz
	hB = hy
	goto bU
bW:
	cV = ag + 1
	hD = base.B2i32(cV != 256)
	if cV != 256 {
		hd = hD
		ag = cV
		ah = ex
		cO = ey
		cP = ez
		goto bG
	}
	hE = hD
	eA = cV
	goto bX
bZ:
	cW = base.B2i32(eB == 0)
	Q = ax + 8
	goto b0
b1:
	if cW != 0 {
		bN = ax
		bO = a3
		ia = cW
		ib = eC
		ic = eD
		id = eE
		ie = eF
		ig = eG
		ih = eH
		goto cq
	}
	hG = 0
	a4 = c + 48
	a5 = d + 12
	ay = d + 116
	goto b2
b4:
	oS = *(*int32)(unsafe.Add(a, uint32(a4)))
	cZ = oS
	goto b5
b6:
	m.StepsLeft = b - 1
	oU = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, R, a3, c)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		g = ax
		h = a3
		i = cZ
		j = P
		k = R
		l = c
		n = a4
		o = a5
		p = Q
		q = cX
		r = cY
		s = ay
		t = H
		u = 17
		goto a
	}
	eI = oU
	goto b7
b8:
	eJ = eI
	goto b9
ca:
	if eJ == 0 {
		goto el
	}
em:
	hI = int32(1) << (uint(R&7) % 32)
	hJ = Q + int32(uint32(R)>>3)
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	bI = hJ
	c0 = base.B2i32(hI&oZ == 0)
	c1 = hI
	goto cb
el:
	oY = base.B2i32(uint32(R) < uint32(H))
	if uint32(R) < uint32(H) {
		h6 = oY
		c3 = cX
		c4 = cY
		goto ci
	}
	goto em
cc:
	if c0 != 0 {
		a7 = c0
		goto h
	}
	hK = *(*int32)(unsafe.Add(a, _consts[37]))
	o1 = base.B2i32(hK == 4283)
	if hK == 4283 {
		a7 = o1
		goto h
	}
	o2 = m.G0
	hL = *(*int32)(unsafe.Add(a, _consts[33]))
	if hL != 0 {
		eK = hL
		goto w
	}
	hM = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(o2-16)+12)) = hM
	hN = 0
	hO = *(*int32)(unsafe.Add(a, uint32(hM+28)))
	if hO == hN {
		eK = hN
		goto w
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(hO+12)))
	eK = o3
w:
	hP = *(*int32)(unsafe.Add(a, uint32(eK+312)))
	o4 = base.B2i32(hP&-3 == 0)
	if hP&-3 == 0 {
		a7 = o4
		goto h
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(o5+11))))
	o6 = base.B2i32(hQ&4 == 0)
	if hQ&4 == 0 {
		a7 = o6
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eL&67108864 != 0 {
		a7 = eL
		goto h
	}
	hR = eL | 67108864
	*(*int32)(unsafe.Add(a, uint32(ay))) = hR
	eM = hR
	goto cd
ce:
	a6 = 0
	o8 = m.G1
	if o8 == 2 {
		goto en
	}
	X = d
	c2 = 25274433
	bJ = a6
	hS = a6
	hT = a6
	hU = a6
	hV = a6
eo:
	pk = m.G1
	if pk == 2 {
		goto ep
	}
	eN = a6
eq:
	pr = m.G1
	if pr == 0 {
		goto er
	}
	eP = hS
	bK = hT
	eQ = hU
	eR = hV
es:
	pw = m.G1
	hW = 0
	if base.B2i32(pw == hW)|base.B2i32(eN == hW) != 0 {
		goto et
	}
eu:
	py = m.G1
	if py == 0 {
		goto ev
	}
	eS = X
	eT = c2
	eU = bJ
ew:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(eN == 1) != 0 {
		goto ex
	}
ey:
	pE = m.G1
	if pE == 0 {
		goto ez
	}
x:
	pO = m.G1
	if pO == 1 {
		g = ax
		h = a3
		i = bI
		j = P
		k = R
		l = c
		n = a4
		o = a5
		p = Q
		q = eM
		r = c1
		s = ay
		t = H
		u = 18
		goto a
	}
	goto cf
en:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 28
	pc = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(pc)))
	pd = *(*int32)(unsafe.Add(a, uint32(az)))
	pe = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ph = *(*int32)(unsafe.Add(a, uint32(az)+16))
	pi = *(*int32)(unsafe.Add(a, uint32(az)+20))
	pj = *(*int32)(unsafe.Add(a, uint32(az)+24))
	X = pd
	c2 = pe
	bJ = pf
	hS = pj
	hT = pg
	hU = ph
	hV = pi
	goto eo
y:
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = h1
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ + 4
	pK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = hY
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = eP
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + 28
	goto x
ep:
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn - 4
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	eN = pq
	goto eq
er:
	ps = m.G0
	eO = ps - 272
	m.G0 = eO
	*(*int32)(unsafe.Add(a, uint32(eO)+268)) = bJ
	pt = *(*int32)(unsafe.Add(a, uint32(X+32)))
	pu = *(*int32)(unsafe.Add(a, uint32(X+8)))
	pv = *(*int32)(unsafe.Add(a, uint32(X+36)))
	eP = pv
	bK = eO
	eQ = pu
	eR = pt
	goto es
et:
	m.StepsLeft = b - 1
	Fn8963(m, bK, 256, eQ, eR, eP, c2, bJ)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		hY = X
		hZ = c2
		h0 = bJ
		h1 = 0
		goto y
	}
	goto eu
ev:
	pz = *(*int32)(unsafe.Add(a, uint32(X+128)))
	pA = *(*int32)(unsafe.Add(a, uint32(X+120)))
	pB = *(*int32)(unsafe.Add(a, uint32(X+124)))
	eS = pB
	eT = pz
	eU = pA
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn8728(m, eT, eU, eS, bK)
	a = m.M
	b = m.StepsLeft
	hX = 1
	pD = m.G1
	if pD == hX {
		hY = eS
		hZ = eT
		h0 = eU
		h1 = hX
		goto y
	}
	goto ey
ez:
	m.G0 = bK + 272
	goto x
cg:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	h3 = c1 | h2
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(h3)
	h4 = h2
	h5 = h3
	goto ch
cj:
	c5 = R + 1
	h7 = base.B2i32(c5 != 256)
	if c5 != 256 {
		hH = h7
		R = c5
		cX = c3
		cY = c4
		goto b3
	}
	eV = h7
	bL = c5
	goto ck
cl:
	if P == 0 {
		y = bL
		goto b
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if pS == 1 {
		y = bL
		goto b
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if pT <= 1 {
		goto eA
	}
	h8 = 0
eB:
	c6 = ax + 40
	c7 = h8
	goto cm
eA:
	h8 = 128
	goto eB
cn:
	h9 = 1
	m.StepsLeft = b - 1
	pV = Fn9038(m, c6, d, c7, -1, h9)
	a = m.M
	b = m.StepsLeft
	pW = m.G1
	if pW == h9 {
		g = c6
		h = c7
		i = eV
		j = P
		k = bL
		l = c
		n = a4
		o = a5
		p = Q
		q = c3
		r = c4
		s = ay
		t = H
		u = 19
		goto a
	}
	bM = pV
	goto co
cp:
	if bM == 0 {
		y = bM
		goto b
	}
	E = bM
	goto c
cr:
	ii = 0
	a8 = d + 12
	a9 = c + 48
	aB = d + 116
	goto cs
cu:
	p0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	da = p0
	goto cv
cw:
	m.StepsLeft = b - 1
	p2 = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, ai, bO, c)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		g = bN
		h = bO
		i = da
		j = P
		k = ai
		l = c
		n = c8
		o = a8
		p = Q
		q = c9
		r = a9
		s = aB
		t = H
		u = 20
		goto a
	}
	eW = p2
	goto cx
cy:
	db = eW
	goto cz
cA:
	if db != 0 {
		iI = db
		df = c8
		dg = c9
		goto cI
	}
	ik = int32(1) << (uint(ai&7) % 32)
	il = Q + int32(uint32(ai)>>3)
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(il))))
	bP = il
	dc = ik
	dd = base.B2i32(ik&p6 == 0)
	goto cB
cC:
	if dd != 0 {
		bb = dd
		goto i
	}
	im = *(*int32)(unsafe.Add(a, _consts[37]))
	p8 = base.B2i32(im == 4283)
	if im == 4283 {
		bb = p8
		goto i
	}
	p9 = m.G0
	in = *(*int32)(unsafe.Add(a, _consts[33]))
	if in != 0 {
		eX = in
		goto z
	}
	io = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(p9-16)+12)) = io
	ip = 0
	iq = *(*int32)(unsafe.Add(a, uint32(io+28)))
	if iq == ip {
		eX = ip
		goto z
	}
	qa = *(*int32)(unsafe.Add(a, uint32(iq+12)))
	eX = qa
z:
	ir = *(*int32)(unsafe.Add(a, uint32(eX+312)))
	qb = base.B2i32(ir&-3 == 0)
	if ir&-3 == 0 {
		bb = qb
		goto i
	}
	qc = *(*int32)(unsafe.Add(a, uint32(a8)))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(qc+11))))
	qd = base.B2i32(is&4 == 0)
	if is&4 == 0 {
		bb = qd
		goto i
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eY&67108864 != 0 {
		bb = eY
		goto i
	}
	it = eY | 67108864
	*(*int32)(unsafe.Add(a, uint32(aB))) = it
	eZ = it
	goto cD
cE:
	ba = 0
	qf = m.G1
	if qf == 2 {
		goto eC
	}
	Y = d
	de = 25274433
	bQ = ba
	iu = ba
	iv = ba
	iw = ba
	ix = ba
eD:
	qr = m.G1
	if qr == 2 {
		goto eE
	}
	e0 = ba
eF:
	qy = m.G1
	if qy == 0 {
		goto eG
	}
	e2 = iu
	bR = iv
	e3 = iw
	e4 = ix
eH:
	qD = m.G1
	iy = 0
	if base.B2i32(qD == iy)|base.B2i32(e0 == iy) != 0 {
		goto eI
	}
eJ:
	qF = m.G1
	if qF == 0 {
		goto eK
	}
	e5 = Y
	e6 = de
	e7 = bQ
eL:
	qJ = m.G1
	if base.B2i32(qJ == 0)|base.B2i32(e0 == 1) != 0 {
		goto eM
	}
eN:
	qL = m.G1
	if qL == 0 {
		goto eO
	}
A:
	qV = m.G1
	if qV == 1 {
		g = bN
		h = bO
		i = bP
		j = P
		k = ai
		l = c
		n = dc
		o = a8
		p = Q
		q = eZ
		r = a9
		s = aB
		t = H
		u = 21
		goto a
	}
	goto cF
eC:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 28
	qj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(aC)))
	ql = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qm = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	qo = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	qq = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	Y = qk
	de = ql
	bQ = qm
	iu = qq
	iv = qn
	iw = qo
	ix = qp
	goto eD
B:
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = iD
	qO = m.G2
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = qQ + 4
	qR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(qR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = iA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = e2
	qS = m.G2
	qT = m.G2
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	*(*int32)(unsafe.Add(a, uint32(qS))) = qU + 28
	goto A
eE:
	qs = m.G2
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(qs))) = qu - 4
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	e0 = qx
	goto eF
eG:
	qz = m.G0
	e1 = qz - 272
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+268)) = bQ
	qA = *(*int32)(unsafe.Add(a, uint32(Y+32)))
	qB = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	qC = *(*int32)(unsafe.Add(a, uint32(Y+36)))
	e2 = qC
	bR = e1
	e3 = qB
	e4 = qA
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn8963(m, bR, 256, e3, e4, e2, de, bQ)
	a = m.M
	b = m.StepsLeft
	qE = m.G1
	if qE == 1 {
		iA = Y
		iB = de
		iC = bQ
		iD = 0
		goto B
	}
	goto eJ
eK:
	qG = *(*int32)(unsafe.Add(a, uint32(Y+128)))
	qH = *(*int32)(unsafe.Add(a, uint32(Y+120)))
	qI = *(*int32)(unsafe.Add(a, uint32(Y+124)))
	e5 = qI
	e6 = qG
	e7 = qH
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn8728(m, e6, e7, e5, bR)
	a = m.M
	b = m.StepsLeft
	iz = 1
	qK = m.G1
	if qK == iz {
		iA = e5
		iB = e6
		iC = e7
		iD = iz
		goto B
	}
	goto eN
eO:
	m.G0 = bR + 272
	goto A
cG:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	iF = dc | iE
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(iF)
	iG = iF
	iH = iE
	goto cH
cJ:
	dh = ai + 1
	iJ = base.B2i32(H != dh)
	if H != dh {
		ij = iJ
		ai = dh
		c8 = df
		c9 = dg
		goto ct
	}
	e8 = iJ
	bS = dh
	goto cK
cL:
	if P != 0 {
		y = bS
		goto b
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if qZ == 1 {
		y = bS
		goto b
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q0 <= 1 {
		goto eP
	}
	iK = 0
eQ:
	di = bN + 40
	dj = iK
	goto cM
eP:
	iK = 128
	goto eQ
cN:
	iL = 1
	m.StepsLeft = b - 1
	q2 = Fn9038(m, di, d, dj, -1, iL)
	a = m.M
	b = m.StepsLeft
	q3 = m.G1
	if q3 == iL {
		g = di
		h = dj
		i = e8
		j = P
		k = bS
		l = c
		n = df
		o = a8
		p = Q
		q = dg
		r = a9
		s = aB
		t = H
		u = 22
		goto a
	}
	bT = q2
	goto cO
cP:
	if bT == 0 {
		y = bT
		goto b
	}
	E = bT
	goto c
cR:
	iT = 0
	bV = c + 48
	be = d + 116
	bW = bc + 8
	goto cS
cU:
	q7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	do = q7
	goto cV
cW:
	m.StepsLeft = b - 1
	q9 = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, aj, 12, c)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		g = bc
		h = do
		i = dm
		j = bU
		k = aj
		l = c
		n = bV
		o = dn
		p = be
		q = dk
		r = bW
		s = dl
		t = bd
		u = 23
		goto a
	}
	e9 = q9
	goto cX
cY:
	dp = e9
	goto cZ
c0:
	if dp != 0 {
		jj = dp
		fl = dm
		fm = dn
		goto c8
	}
	iV = int32(1) << (uint(aj&7) % 32)
	iW = bW + int32(uint32(aj)>>3)
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	bX = iW
	dq = iV
	dr = base.B2i32(iV&rd == 0)
	goto c1
c2:
	if dr != 0 {
		bg = dr
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, _consts[37]))
	rf = base.B2i32(iX == 4283)
	if iX == 4283 {
		bg = rf
		goto j
	}
	rg = m.G0
	iY = *(*int32)(unsafe.Add(a, _consts[33]))
	if iY != 0 {
		fa = iY
		goto C
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(rg-16)+12)) = iZ
	i0 = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ+28)))
	if i1 == i0 {
		fa = i0
		goto C
	}
	rh = *(*int32)(unsafe.Add(a, uint32(i1+12)))
	fa = rh
C:
	i2 = *(*int32)(unsafe.Add(a, uint32(fa+312)))
	ri = base.B2i32(i2&-3 == 0)
	if i2&-3 == 0 {
		bg = ri
		goto j
	}
	rj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(rj+11))))
	rk = base.B2i32(i3&4 == 0)
	if i3&4 == 0 {
		bg = rk
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(be)))
	if fb&67108864 != 0 {
		bg = fb
		goto j
	}
	i4 = fb | 67108864
	*(*int32)(unsafe.Add(a, uint32(be))) = i4
	fc = i4
	goto c3
c4:
	bf = 0
	rm = m.G1
	if rm == 2 {
		goto eR
	}
	Z = d
	ds = 25274433
	bY = bf
	i5 = bf
	i6 = bf
	i7 = bf
	i8 = bf
eS:
	ry = m.G1
	if ry == 2 {
		goto eT
	}
	fd = bf
eU:
	rF = m.G1
	if rF == 0 {
		goto eV
	}
	ff = i5
	bZ = i6
	fg = i7
	fh = i8
eW:
	rK = m.G1
	i9 = 0
	if base.B2i32(rK == i9)|base.B2i32(fd == i9) != 0 {
		goto eX
	}
eY:
	rM = m.G1
	if rM == 0 {
		goto eZ
	}
	fi = Z
	fj = ds
	fk = bY
e0:
	rQ = m.G1
	if base.B2i32(rQ == 0)|base.B2i32(fd == 1) != 0 {
		goto e1
	}
e2:
	rS = m.G1
	if rS == 0 {
		goto e3
	}
D:
	r2 = m.G1
	if r2 == 1 {
		g = bc
		h = bX
		i = dq
		j = bU
		k = aj
		l = c
		n = bV
		o = fc
		p = be
		q = dk
		r = bW
		s = dl
		t = bd
		u = 24
		goto a
	}
	goto c5
eR:
	rn = m.G2
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = rp - 28
	rq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = *(*int32)(unsafe.Add(a, uint32(aE)))
	rs = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ru = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	rv = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	rx = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	Z = rr
	ds = rs
	bY = rt
	i5 = rx
	i6 = ru
	i7 = rv
	i8 = rw
	goto eS
E:
	rT = m.G2
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = je
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 4
	rY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = jb
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = jc
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = fh
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = ff
	rZ = m.G2
	r0 = m.G2
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r1 + 28
	goto D
eT:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 4
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	fd = rE
	goto eU
eV:
	rG = m.G0
	fe = rG - 272
	m.G0 = fe
	*(*int32)(unsafe.Add(a, uint32(fe)+268)) = bY
	rH = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	rI = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	rJ = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	ff = rJ
	bZ = fe
	fg = rI
	fh = rH
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn8963(m, bZ, 256, fg, fh, ff, ds, bY)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		jb = Z
		jc = ds
		jd = bY
		je = 0
		goto E
	}
	goto eY
eZ:
	rN = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	rO = *(*int32)(unsafe.Add(a, uint32(Z+120)))
	rP = *(*int32)(unsafe.Add(a, uint32(Z+124)))
	fi = rP
	fj = rN
	fk = rO
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn8728(m, fj, fk, fi, bZ)
	a = m.M
	b = m.StepsLeft
	ja = 1
	rR = m.G1
	if rR == ja {
		jb = fi
		jc = fj
		jd = fk
		je = ja
		goto E
	}
	goto e2
e3:
	m.G0 = bZ + 272
	goto D
c6:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	jg = jf | dq
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(jg)
	jh = jg
	ji = jf
	goto c7
c9:
	dt = aj + 1
	jk = base.B2i32(bd != dt)
	if bd != dt {
		iU = jk
		dm = fl
		aj = dt
		dn = fm
		goto cT
	}
	jl = jk
	b0 = dt
	goto da
db:
	if bU != 0 {
		y = b0
		goto b
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r6 == 1 {
		y = b0
		goto b
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if r7 <= 1 {
		goto e4
	}
	jm = 0
e5:
	fn = bc + 40
	fo = jm
	goto dc
e4:
	jm = 128
	goto e5
dd:
	jn = 1
	m.StepsLeft = b - 1
	r9 = Fn9038(m, fn, d, fo, -1, jn)
	a = m.M
	b = m.StepsLeft
	sa = m.G1
	if sa == jn {
		g = fn
		h = fo
		i = fl
		j = bU
		k = b0
		l = c
		n = bV
		o = fm
		p = be
		q = dk
		r = bW
		s = dl
		t = bd
		u = 25
		goto a
	}
	du = r9
	goto de
df:
	jo = sb
	goto dg
dh:
	jp = y
	goto di
dj:
	m.G0 = f + 96
	m.StepsLeft = b
	return E
}
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, kG, kH, kI, kJ, kK, P, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bL, ap int32
	var O, bM, gK, bf, gL, aB, gM, aC, ad, U, aD, ae, V, af, ag, W int32
	var X, Y, Z, ah, aa, k8, k9, la, lb, lc, ld, le, i, lf, lg, ej int32
	var gN, a4, N, aT, lh, li, gO, ek, gP, lj, lk, gQ, gR, ll, el, gS int32
	var lm, gT, ln, lo, cF, gU, gV, lp, gW, bN, cG, lq, gX, em, lr, ls int32
	var lt, lu, lv, bg, lw, lx, ly, lz, lA, lB, cH, en, eo, ep, eq, gY int32
	var lC, lD, lE, lF, lG, lH, lI, gZ, lJ, lK, er, lL, g0, lM, lN, g1 int32
	var lO, lP, lQ, lR, lS, lT, lU, bh, lV, lW, lX, g2, lY, es, lZ, g3 int32
	var as, at, l4, a5, l5, g4, g5, g6, et, cI, cJ, l6, g7, l7, l8, l9 int32
	var ma, mb, mc, md, aU, me, mf, mg, mh, mi, mj, mk, g8, ml, g9, mm int32
	var mn, mo, ha, mp, mq, hb, hc, mr, ms, mt, mu, mv, mw, hd, mx, my int32
	var mz, mA, mB, he, hf, mC, aq, mD, cK, mE, bi, mF, hg, hh, hi, eu int32
	var cL, cM, mG, mH, mI, cN, mJ, ev, aV, mK, aW, bj, mL, mM, mN, mO int32
	var mP, mQ, mR, mS, ew, mT, mU, mV, mW, mX, mY, mZ, hj, m0, hk, m1 int32
	var m2, cO, m3, hl, m4, m5, hm, m6, m7, m8, m9, na, nb, hn, nc, nd int32
	var ne, nf, ng, ex, nh, cP, ni, nj, nk, ho, nl, bk, nm, hp, nn, no int32
	var np, nq, nr, ey, ns, nt, nu, ez, cQ, hq, nv, cR, nw, nx, ny, nz int32
	var nA, nB, nC, nD, hr, hs, nE, nF, cS, nG, ht, nH, hu, eA, nI, nJ int32
	var nK, nL, nM, nN, eB, nO, nP, nQ, hv, nR, cT, nS, cU, eC, eD, eE int32
	var eF, eG, eH, nT, hw, nU, nV, nW, nX, nY, eI, nZ, n0, n1, cV, eJ int32
	var eK, n2, n3, n4, n5, n6, n7, n8, eL, n9, hx, oa, ob, eM, oc, hy int32
	var od, oe, hz, hA, of, og, oh, oi, oj, ok, eN, ol, om, on, oo, op int32
	var hB, eO, eP, eQ, hC, eR, cW, oq, or, hD, hE, cX, cY, cZ, c0, c1 int32
	var c2, c3, os, hF, hG, hH, hI, bl, c, av, aJ, al, d, f, ot, ou int32
	var c4, ov, hJ, ow, ox, e, oy, c5, oz, oA, oB, bO, oC, bm, oD, hK int32
	var oE, bP, eS, oF, oG, oH, eT, oI, bn, c6, oJ, oK, c7, hL, oL, bQ int32
	var oM, oN, oO, oP, oQ, bR, oR, oS, oT, oU, oV, aw, hM, hN, eU, eV int32
	var oW, oX, oY, oZ, o0, o1, o2, c8, o3, hO, c9, da, o4, hP, o5, hQ int32
	var o6, o7, aX, o8, db, eW, dc, dd, o9, hR, hS, de, df, pa, hT, pb int32
	var pc, hU, pd, hV, eX, pe, pf, hW, pg, hX, hY, eY, eZ, ph, pi, pj int32
	var pk, hZ, a6, pl, h0, e0, e1, e2, e3, e4, pm, pn, po, pp, pq, pr int32
	var bS, ps, pt, pu, pv, pw, h1, px, dg, dh, py, bT, pz, pA, pB, pC int32
	var pD, bU, pE, pF, pG, pH, pI, di, h2, h3, h4, h5, pJ, pK, pL, pM int32
	var pN, pO, pP, dj, pQ, pR, h6, h7, h8, e5, pS, pT, bV, bW, bX, dk int32
	var pU, h9, dl, pV, ia, pW, pX, bY, pY, ib, bo, ic, pZ, id, dm, p0 int32
	var p1, ie, p2, bp, p3, e6, p4, dn, p5, p6, e7, p7, p8, ig, p9, e8 int32
	var e9, fa, fb, qa, qb, qc, qd, qe, qf, bZ, qg, qh, qi, ih, qj, j int32
	var qk, fc, fd, ql, ii, qm, ij, ik, do, b0, dp, g, H, J, qn, il int32
	var qo, qp, qq, im, b1, qr, in, io, qs, qt, fe, h, qu, qv, qw, qx int32
	var qy, qz, ip, qA, qB, b2, b3, qC, qD, qE, qF, qG, qH, qI, ff, qJ int32
	var iq, qK, ir, is, qL, qM, fg, qN, dq, qO, qP, fh, qQ, qR, it, qS int32
	var iu, qT, iv, iw, ix, qU, qV, qW, qX, qY, qZ, iy, q0, q1, q2, fi int32
	var q3, iz, q4, q5, q6, iA, iB, q7, fj, iC, iD, iE, iF, iG, iH, K int32
	var L, dr, fk, fl, fm, aE, Q, R, ab, iI, ds, q8, I, q9, ra, rb int32
	var a7, rc, rd, re, iJ, rf, iK, iL, iM, iN, iO, dt, du, dv, b4, rg int32
	var dw, rh, ri, rj, rk, rl, dx, rm, rn, ro, rp, aK, ai, iP, iQ, rq int32
	var rr, rs, rt, ru, rv, rw, fn, rx, iR, bq, a8, ry, rz, fo, fp, br int32
	var rA, iS, iT, fq, iU, rB, fr, rC, fs, ft, rD, rE, dy, dz, fu, dA int32
	var rF, iV, rG, rH, iW, bs, bt, a9, bu, rI, iX, iY, iZ, i0, rJ, rK int32
	var fv, rL, i1, rM, rN, i2, i3, i4, i5, i6, rO, rP, rQ, rR, rS, rT int32
	var dB, rU, rV, rW, i7, rX, fw, rY, bv, bw, bx, by, bz, rZ, aL, aM int32
	var dC, dD, aF, r0, r1, r2, az, r3, r4, i8, i9, ja, fx, fy, r5, jb int32
	var r6, r7, aN, r8, r9, dE, sa, fz, sb, sc, sd, se, sf, fA, sg, sh int32
	var si, aO, jc, jd, sj, sk, sl, sm, sn, so, sp, fB, sq, sr, je, jf int32
	var b5, ss, dF, bA, st, jg, su, sv, fC, sw, sx, sy, jh, sz, ji, sA int32
	var jj, jk, sB, sC, sD, sE, sF, sG, fD, sH, sI, sJ, jl, sK, fE, sL int32
	var ac, aj, jm, ba, aY, ax, sM, b6, sN, jn, sO, sP, sQ, sR, sS, sT int32
	var sU, sV, fF, sW, sX, sY, sZ, s0, s1, s2, jo, s3, jp, s4, s5, dG int32
	var s6, jq, s7, s8, jr, s9, ta, tb, tc, td, te, js, tf, tg, th, ti int32
	var tj, fG, tk, dH, tl, tm, tn, jt, to, fH, fI, ju, jv, jw, fJ, fK int32
	var fL, tp, tq, tr, ts, tt, tu, dI, tv, tw, tx, ty, fM, fN, fO, fP int32
	var tz, tA, tB, tC, tD, tE, tF, tG, jx, fQ, tH, tI, tJ, tK, tL, tM int32
	var tN, tO, dJ, tP, tQ, tR, tS, tT, b7, bB, bb, tU, bC, tV, tW, tX int32
	var bc, tY, tZ, t0, dK, t1, t2, t3, fR, t4, fS, b8, dL, t5, jy, jz int32
	var fT, b9, t6, t7, t8, aZ, t9, ua, jA, jB, ub, jC, jD, jE, am, dM int32
	var a0, uc, ud, jF, jG, ue, fU, fV, uf, jH, ug, uh, a1, ui, uj, jI int32
	var jJ, jK, fW, fX, uk, fY, ul, um, un, uo, up, fZ, uq, ur, us, aP int32
	var jL, jM, ut, uu, uv, uw, ux, uy, uz, f0, uA, uB, jN, jO, ca, uC int32
	var dN, bD, uD, jP, uE, uF, f1, uG, uH, uI, jQ, uJ, jR, uK, jS, jT int32
	var uL, uM, uN, uO, uP, uQ, f2, uR, uS, uT, jU, uU, jV, aQ, aG, bE int32
	var ay, aH, bF, aI, uV, jW, dO, uW, jX, uX, jY, uY, dP, f3, f4, uZ int32
	var u0, u1, cb, cc, f5, jZ, j0, cd, ce, u2, f6, j1, u3, dQ, dR, dS int32
	var u4, dT, u5, u6, u7, u8, u9, bG, va, vb, vc, vd, ve, vf, cf, dU int32
	var a2, j2, j3, j4, vg, vh, vi, vj, vk, vl, vm, f7, vn, vo, vp, vq int32
	var dV, cg, dW, vr, vs, vt, dX, dY, vu, j5, vv, vw, f8, vx, dZ, f9 int32
	var j6, vy, j7, ga, gb, vz, vA, j8, vB, j9, vC, ka, kb, kc, kd, vD int32
	var vE, vF, vG, vH, vI, bH, vJ, vK, vL, gc, vM, d0, vN, vO, ke, kf int32
	var kg, aR, ak, d1, bd, an, ao, ch, ar, vP, d2, vQ, vR, kh, d3, d4 int32
	var vS, vT, vU, ki, d5, aA, vV, vW, vX, au, vY, d6, vZ, d7, v0, v1 int32
	var v2, d8, d9, gd, ea, v3, v4, v5, v6, v7, v8, ge, v9, wa, wb, eb int32
	var gf, gg, wc, wd, we, wf, wg, wh, wi, wj, kj, wk, wl, kk, wm, wn int32
	var wo, wp, wq, wr, ws, gh, wt, wu, wv, kl, ww, ci, wx, wy, wz, km int32
	var wA, kn, ec, ed, wB, wC, wD, ko, wE, kp, kq, aS, kr, ks, wF, wG int32
	var wH, kt, ku, gi, kv, ee, gj, ef, wI, wJ, wK, cj, wL, kw, kx, wM int32
	var wN, ky, bI, bJ, gk, a3, wO, be, wP, wQ, kz, eg, eh, wR, wS, wT int32
	var kA, kB, ck, wU, ei, wV, kC, wW, wX, kD, wY, kE, gl, wZ, w0, w1 int32
	var kF, cl, cm, cn, co, bK, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, w2, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, w3, w4, gI, w5 int32
	var w6, w7, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, w8, w9, xa, xb, xc, xd, S, xe int32
	var xf, xg int32
	var gJ int64
	T = 0
	kG = m.G1
	if kG == 2 {
		goto X
	}
	bL = l0
	ap = l1
	O = l2
	bM = l3
	gK = T
	bf = T
	gL = T
	aB = T
	gM = T
	aC = T
	ad = T
	U = T
	aD = T
	ae = T
	V = T
	af = T
	ag = T
	W = T
	X = T
	Y = T
	Z = T
	ah = T
	aa = T
Y:
	k8 = m.G1
	if k8 == 2 {
		goto Z
	}
	i = T
aa:
	lf = m.G1
	if lf == 0 {
		goto ab
	}
	a4 = gK
	N = gL
	aT = gM
ac:
	lh = m.G1
	if lh == 0 {
		goto ad
	}
	bN = bL
	cG = bM
ae:
	lq = m.G1
	gX = 0
	if base.B2i32(lq == gX)|base.B2i32(i == gX) != 0 {
		goto af
	}
	es = bf
ag:
	lZ = m.G1
	if lZ == 0 {
		cl = bN
		cm = ap
		cn = cG
		co = a4
		bK = es
		cp = aB
		cq = aT
		cr = aC
		cs = ad
		ct = U
		cu = aD
		cv = ae
		cw = V
		cx = af
		cy = ag
		cz = W
		cA = X
		cB = Y
		cC = Z
		cD = ah
		cE = aa
		goto f
	}
	g3 = bN
	as = cG
	at = es
ah:
	l4 = m.G1
	if l4 == 0 {
		goto ai
	}
	cI = g3
	cJ = a4
aj:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(i == 1) != 0 {
		goto ak
	}
	aq = aT
al:
	mD = m.G1
	if mD != 0 {
		goto am
	}
	cK = base.B2i32(aq != 2)
an:
	mE = m.G1
	if mE == 0 {
		goto ao
	}
	cL = cK
	cM = cJ
ap:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(i == 2) != 0 {
		goto aq
	}
	cN = cL
ar:
	mJ = m.G1
	if mJ == 0 {
		goto as
	}
	ev = cN
	aV = cM
at:
	mK = m.G1
	if mK == 0 {
		goto au
	}
	aW = aB
	bj = aD
av:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(i == 3) != 0 {
		goto aw
	}
	cP = ev
ax:
	ni = m.G1
	if ni == 0 {
		goto ay
	}
	bk = cP
az:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(i == 4) != 0 {
		goto aA
	}
	cT = bj
aB:
	nS = m.G1
	if nS == 0 {
		goto aC
	}
	cU = bk
	eC = as
	eD = aV
	eE = at
	eF = aW
	eG = aq
	eH = cT
aD:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(i == 5) != 0 {
		goto aE
	}
aF:
	op = m.G1
	if op == 0 {
		goto aG
	}
	hB = cU
	eO = eC
	eP = eD
	eQ = eE
	hC = eF
	eR = eG
	cW = eH
aH:
	oq = m.G1
	if oq == 0 {
		goto aI
	}
	cX = hB
	cY = eO
	cZ = eP
	c0 = eQ
	c1 = hC
	c2 = eR
	c3 = cW
j:
	os = m.G1
	if os == 0 {
		goto aJ
	}
	hG = c1
	hH = c2
	hI = c3
aK:
	bl = cX
	c = cY
	av = cZ
	aJ = c0
	al = hG
	d = hH
	f = hI
b:
	ot = m.G1
	if ot == 0 {
		goto aL
	}
	c4 = bl
aM:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(i == 6) != 0 {
		goto aN
	}
	e = aC
aO:
	oy = m.G1
	if oy != 0 {
		goto aP
	}
	c5 = N + 24
aQ:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(i == 7) != 0 {
		goto aR
	}
	bO = c5
aS:
	oC = m.G1
	if oC != 0 {
		goto aT
	}
	bm = base.B2i32(0 <= bO)
aU:
	oD = m.G1
	if oD == 0 {
		goto aV
	}
	bP = bO
	eS = aJ
aW:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(i == 8) != 0 {
		goto aX
	}
	eT = eS
aY:
	oI = m.G1
	if oI == 0 {
		cl = bP
		cm = bm
		cn = c
		co = av
		bK = eT
		cp = al
		cq = d
		cr = e
		cs = ad
		ct = U
		cu = f
		cv = ae
		cw = V
		cx = af
		cy = ag
		cz = W
		cA = X
		cB = Y
		cC = Z
		cD = ah
		cE = aa
		goto f
	}
	bn = bP
	c6 = eT
aZ:
	oJ = m.G1
	oK = m.G1
	if oK != 0 {
		goto a0
	}
	c7 = base.B2i32(c == 0)
a1:
	if c7 != 0 {
		goto a2
	}
	hL = 1
a3:
	if hL != 0 {
		goto a4
	}
a5:
	pw = m.G1
	if pw == 0 {
		goto a6
	}
	dg = c7
	dh = av
a7:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(i == 10) != 0 {
		goto a8
	}
	j = ae
a9:
	qk = m.G1
	if qk == 0 {
		goto ba
	}
	do = dg
	b0 = dh
	dp = c6
	g = af
	H = ag
	J = ah
bb:
	qn = m.G1
	if b0 != 0 {
		goto bc
	}
	il = 1
bd:
	if il != 0 {
		goto be
	}
	b1 = do
bf:
	qr = m.G1
	if qr == 0 {
		goto bg
	}
	h = ad
bh:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(i == 12) != 0 {
		goto bi
	}
	iz = b1
bj:
	q4 = m.G1
	if q4 == 0 {
		goto bk
	}
	iD = iz
	iE = b0
	iF = U
	iG = V
	iH = Y
	K = Z
	L = aa
bl:
	dr = bn
	fk = iD
	fl = iE
	fm = dp
	aE = al
	Q = iF
	R = iG
	ab = W
	iI = X
	ds = iH
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = m.G1
	if q8 != 0 {
		goto bn
	}
	I = fk
bo:
	q9 = m.G1
	if q9 == 0 {
		goto bp
	}
	dt = dr
	du = fk
	dv = fl
	b4 = fm
bq:
	rg = m.G1
	if base.B2i32(rg == 0)|base.B2i32(i == 13) != 0 {
		goto br
	}
	fw = ds
bs:
	rY = m.G1
	if rY == 0 {
		aL = dt
		aM = du
		dC = dv
		dD = b4
		aF = fw
		goto u
	}
	bv = dt
	bw = du
	bx = dv
	by = b4
	bz = fw
v:
	rZ = m.G1
	if rZ == 0 {
		goto bt
	}
	aL = bv
	aM = bw
	dC = bx
	dD = by
	aF = bz
u:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(i == 14) != 0 {
		goto bu
	}
	az = dD
bv:
	r3 = m.G1
	if r3 == 0 {
		goto bw
	}
	fy = dC
bx:
	r5 = m.G1
	if base.B2i32(r5 == 0)|base.B2i32(i == 15) != 0 {
		goto by
	}
	aN = fy
bz:
	r8 = m.G1
	if r8 == 0 {
		goto bA
	}
	dE = aE
bB:
	sa = m.G1
	if base.B2i32(sa == 0)|base.B2i32(i == 16) != 0 {
		goto bC
	}
	fE = az
bD:
	sL = m.G1
	if sL == 0 {
		aQ = aL
		aG = aM
		bE = aN
		ay = fE
		aH = dE
		bF = ab
		aI = aF
		goto c
	}
	ac = aL
	aj = aM
	jm = aN
	ba = fE
	aY = dE
	ax = aF
bE:
	sM = m.G1
	if sM == 0 {
		goto bF
	}
	b6 = jm
bG:
	sN = m.G1
	if b6 != 0 {
		goto bH
	}
	jn = 1
bI:
	if jn == 0 {
		b7 = b6
		bB = ba
		bb = aY
		goto g
	}
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(i == 17) != 0 {
		goto bJ
	}
	dH = b6
bK:
	tl = m.G1
	if tl == 0 {
		goto bL
	}
	fJ = dH
	fK = ba
	fL = aY
bM:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(i == 18) != 0 {
		goto bN
	}
bO:
	tT = m.G1
	if tT == 0 {
		goto bP
	}
	b7 = fJ
	bB = fK
	bb = fL
g:
	tU = m.G1
	if tU != 0 {
		goto bQ
	}
	bC = aj - ac
bR:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(i == 19) != 0 {
		goto bS
	}
	bc = bB
bT:
	tY = m.G1
	if base.B2i32(tY == 0)|base.B2i32(i == 20) != 0 {
		goto bU
	}
bV:
	t0 = m.G1
	if t0 != 0 {
		goto bW
	}
	dK = 3
bX:
	t1 = m.G1
	if base.B2i32(t1 == 0)|base.B2i32(i == 21) != 0 {
		goto bY
	}
	fR = bC
bZ:
	t4 = m.G1
	if t4 == 0 {
		am = fR
		dM = bc
		a0 = dK
		goto k
	}
	fS = fR
	b8 = bc
	dL = dK
w:
	t5 = m.G1
	if t5 == 0 {
		goto b0
	}
	fT = fS
	b9 = dL
b1:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(i == 22) != 0 {
		goto b2
	}
	aZ = fT
b3:
	t9 = m.G1
	if t9 == 0 {
		goto b4
	}
	jD = b8
	jE = b9
b5:
	am = aZ
	dM = jD
	a0 = jE
k:
	uc = m.G1
	if uc == 0 {
		goto b6
	}
	fV = dM
b7:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(i == 23) != 0 {
		goto b8
	}
	a1 = fV
b9:
	ui = m.G1
	if ui == 0 {
		goto ca
	}
	fX = ab
cb:
	uk = m.G1
	if base.B2i32(uk == 0)|base.B2i32(i == 24) != 0 {
		goto cc
	}
	jV = a1
cd:
	aQ = ac
	aG = aj
	bE = am
	ay = jV
	aH = a0
	bF = fX
	aI = ax
c:
	uV = m.G1
	if uV == 0 {
		goto ce
	}
	dP = aQ
	f3 = bE
	f4 = bF
cf:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(i == 25) != 0 {
		goto cg
	}
ch:
	u1 = m.G1
	if u1 == 0 {
		goto ci
	}
	cb = dP
	cc = aG
	f5 = f3
	jZ = ay
	j0 = aH
	cd = f4
	ce = aI
cj:
	u2 = m.G1
	if u2 == 0 {
		goto ck
	}
	dQ = f5
	dR = jZ
	dS = j0
cl:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(i == 26) != 0 {
		goto cm
	}
	d0 = dR
cn:
	vN = m.G1
	if vN == 0 {
		goto co
	}
	kf = dQ
	kg = R
cp:
	aR = cb
	ak = cc
	d1 = kf
	bd = d0
	an = dS
	ao = kg
	ch = cd
	ar = ce
l:
	vP = m.G1
	if vP != 0 {
		goto cq
	}
	d2 = base.B2i32(aR == I)
cr:
	vQ = m.G1
	if vQ == 0 {
		goto cs
	}
	d3 = d2
	d4 = ch
ct:
	vS = m.G1
	if base.B2i32(vS == 0)|base.B2i32(i == 27) != 0 {
		goto cu
	}
	ki = d3
cv:
	d5 = ki
	aA = d4
cw:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(i == 28) != 0 {
		goto cx
	}
	au = bd
cy:
	vY = m.G1
	if vY != 0 {
		goto cz
	}
	d6 = base.B2i32(aR != ak)
cA:
	vZ = m.G1
	if vZ == 0 {
		goto cB
	}
	d9 = d6
	gd = d5
	ea = Q
cC:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(i == 29) != 0 {
		goto cD
	}
	ci = d9
cE:
	wx = m.G1
	if wx == 0 {
		goto cF
	}
	ec = gd
	ed = ea
cG:
	wB = m.G1
	if base.B2i32(wB == 0)|base.B2i32(i == 30) != 0 {
		goto cH
	}
	ko = ec
cI:
	wE = m.G1
	if wE != 0 {
		goto cJ
	}
	kp = ci + ak
cK:
	kq = ci
	aS = kp
	kr = ko
	ks = ed
cL:
	wF = m.G1
	if wF == 0 {
		goto cM
	}
	ee = kq
	gj = kr
	ef = ks
cN:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(i == 31) != 0 {
		goto cO
	}
	cj = ee
cP:
	wL = m.G1
	if wL == 0 {
		goto cQ
	}
	kx = gj
cR:
	wM = m.G1
	if wM == 0 {
		goto cS
	}
	ky = cj
cT:
	bI = ky
	bJ = aS
	gk = kx
	a3 = ef
x:
	wO = m.G1
	if wO != 0 {
		goto cU
	}
	be = base.B2i32(bI <= bJ)
cV:
	wP = m.G1
	if wP == 0 {
		goto cW
	}
	eg = bI
	eh = bJ
cX:
	wR = m.G1
	if base.B2i32(wR == 0)|base.B2i32(i == 32) != 0 {
		goto cY
	}
	kA = eg
cZ:
	kB = kA
	ck = eh
c0:
	wU = m.G1
	if wU != 0 {
		goto c1
	}
	ei = N + 24
c2:
	wV = m.G1
	if base.B2i32(wV == 0)|base.B2i32(i == 33) != 0 {
		goto c3
	}
	kD = ei
c4:
	wY = m.G1
	if wY == 0 {
		goto c5
	}
	gl = kD
c6:
	wZ = m.G1
	if base.B2i32(wZ == 0)|base.B2i32(i == 34) != 0 {
		goto c7
	}
c8:
	w1 = m.G1
	if w1 != 0 {
		goto c9
	}
	kF = O
da:
	cl = gl
	cm = ck
	cn = c
	co = be
	bK = kF
	cp = an
	cq = d
	cr = e
	cs = h
	ct = a3
	cu = f
	cv = j
	cw = ao
	cx = g
	cy = H
	cz = aA
	cA = I
	cB = ar
	cC = K
	cD = J
	cE = L
f:
	w2 = m.G1
	if w2 == 0 {
		goto db
	}
	gm = cl
	gn = cm
	gp = cn
	gq = co
	gr = bK
	gs = cp
	gt = cq
	gu = cr
	gv = cs
	gw = ct
	gx = cu
	gy = cv
	gz = cw
	gA = cx
	gB = cy
	gC = cz
	gD = cA
	gE = cB
	gF = cC
	gG = cD
	gH = cE
y:
	w3 = m.G1
	if w3 == 0 {
		goto dc
	}
	gI = gm
dd:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(i == 35) != 0 {
		goto de
	}
df:
	w7 = m.G1
	if w7 == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 92
	kK = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(P)))
	kM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(P)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(P)+20))
	kQ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	kR = *(*int32)(unsafe.Add(a, uint32(P)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(P)+32))
	kT = *(*int32)(unsafe.Add(a, uint32(P)+36))
	kU = *(*int32)(unsafe.Add(a, uint32(P)+40))
	kV = *(*int32)(unsafe.Add(a, uint32(P)+44))
	kW = *(*int32)(unsafe.Add(a, uint32(P)+48))
	kX = *(*int32)(unsafe.Add(a, uint32(P)+52))
	kY = *(*int32)(unsafe.Add(a, uint32(P)+56))
	kZ = *(*int32)(unsafe.Add(a, uint32(P)+60))
	k0 = *(*int32)(unsafe.Add(a, uint32(P)+64))
	k1 = *(*int32)(unsafe.Add(a, uint32(P)+68))
	k2 = *(*int32)(unsafe.Add(a, uint32(P)+72))
	k3 = *(*int32)(unsafe.Add(a, uint32(P)+76))
	k4 = *(*int32)(unsafe.Add(a, uint32(P)+80))
	k5 = *(*int32)(unsafe.Add(a, uint32(P)+84))
	k6 = *(*int32)(unsafe.Add(a, uint32(P)+88))
	k7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bL = kL
	ap = k7
	O = kM
	bM = kN
	gK = kO
	bf = kP
	gL = kQ
	aB = kR
	gM = kS
	aC = kT
	ad = kU
	U = kV
	aD = kW
	ae = kX
	V = kY
	af = kZ
	ag = k0
	W = k1
	X = k2
	Y = k4
	Z = k3
	ah = k5
	aa = k6
	goto Y
a:
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = G
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + 4
	xd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(xd)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = F
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg + 92
	m.StepsLeft = b
	return 0
Z:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	i = le
	goto aa
ab:
	lg = m.G0
	ej = lg - 32
	m.G0 = ej
	gN = 2
	*(*int32)(unsafe.Add(a, uint32(ej)+24)) = gN
	a4 = bL - 1
	N = ej
	aT = gN
	goto ac
ad:
	switch a4 {
	case 0:
	case 1:
		g3 = bL
		as = bM
		at = bf
		goto ah
	default:
		cU = bL
		eC = bM
		eD = a4
		eE = bf
		eF = aB
		eG = aT
		eH = aD
		goto aD
	}
	li = m.G0
	gO = 16
	ek = li - gO
	m.G0 = ek
	m.StepsLeft = b - 1
	gP = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ek)+12)) = gP
	lj = *(*int32)(unsafe.Add(a, uint32(gP+8)))
	m.StepsLeft = b - 1
	lk = Fn10797(m, lj)
	a = m.M
	b = m.StepsLeft
	m.G0 = ek + gO
	gQ = 0
	gR = base.B2i32(base.B2i32(lk != 0) == gQ)
	if gR == gQ {
		goto dh
	}
	ll = m.G0
	el = ll - 16
	m.G0 = el
	m.StepsLeft = b - 1
	gS = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = gS
	lm = *(*int32)(unsafe.Add(a, uint32(gS+8)))
	m.StepsLeft = b - 1
	gT = Fn10821(m, lm)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto di
	}
	cF = 0
dj:
	m.G0 = el + 16
	gU = 0
	gV = base.B2i32(cF&1 == gU)
	if gV == gU {
		goto dk
	}
	m.StepsLeft = b - 1
	lp = Fn9970(m, cF)
	a = m.M
	b = m.StepsLeft
	gW = lp
dl:
	bN = gW
	cG = gV
	goto ae
dh:
	bl = gR
	c = bM
	av = a4
	aJ = bf
	al = 1
	d = aT
	f = 0
	goto b
di:
	ln = *(*int32)(unsafe.Add(a, uint32(gT+8)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln+32)))
	cF = lo
	goto dj
dk:
	gW = cF<<8 | 14
	goto dl
af:
	em = 0
	lr = m.G1
	if lr == 2 {
		goto dm
	}
	cH = O
	en = bN
	eo = 1
	ep = ap
	eq = em
	gY = em
dn:
	lC = m.G1
	if lC == 2 {
		goto do
	}
	gZ = em
dp:
	lJ = m.G1
	if lJ == 0 {
		goto dq
	}
	er = gY
dr:
	lL = m.G1
	g0 = 0
	if base.B2i32(lL == g0)|base.B2i32(gZ == g0) != 0 {
		goto ds
	}
	g1 = cH
dt:
	lO = m.G1
	if lO == 0 {
		goto du
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lY = m.G1
	if lY == 1 {
		k = bN
		l = ap
		n = cG
		o = a4
		p = bf
		q = aB
		r = aT
		s = aC
		t = ad
		u = U
		v = aD
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 0
		goto a
	}
	es = g2
	goto ag
dm:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 24
	lv = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(bg)))
	lx = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	cH = lw
	en = lx
	eo = ly
	ep = lz
	eq = lA
	gY = lB
	goto dn
dv:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cH
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = er
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 24
	g2 = 0
	goto z
do:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	gZ = lI
	goto dp
dq:
	m.StepsLeft = b - 1
	lK = Fn5262(m)
	a = m.M
	b = m.StepsLeft
	er = lK
	goto dr
ds:
	m.StepsLeft = b - 1
	lM = Fn4885(m, cH, en, eo, ep, eq, er)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		goto dv
	}
	g1 = lM
	goto dt
du:
	g2 = g1
	goto z
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = a5
	l5 = base.B2i32(a5 == 0)
	if a5 == 0 {
		et = l5
		goto A
	}
	g4 = a5 & 3
	if g4 != 0 {
		et = g4
		goto A
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g6 = base.B2i32(g5&31 == 5)
	if g5&31 == 5 {
		cX = a5
		cY = as
		cZ = g6
		c0 = at
		c1 = aB
		c2 = aT
		c3 = aD
		goto j
	}
	et = g6
A:
	cI = a5
	cJ = et
	goto aj
ak:
	g7 = 0
	l7 = m.G1
	if l7 == 2 {
		goto dw
	}
	aU = cI
dx:
	me = m.G1
	if me == 2 {
		goto dy
	}
	g8 = g7
dz:
	ml = m.G1
	if ml != 0 {
		goto dA
	}
	g9 = base.B2i32(aU == 0)
dB:
	mm = m.G1
	if mm == 0 {
		goto dC
	}
dD:
	mo = m.G1
	ha = 0
	if base.B2i32(mo == ha)|base.B2i32(g8 == ha) != 0 {
		goto dE
	}
	hb = aU
dF:
	hc = hb
dG:
	mr = m.G1
	if mr == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hf = 1
	mC = m.G1
	if mC == hf {
		k = cI
		l = ap
		n = as
		o = cJ
		p = at
		q = aB
		r = aT
		s = aC
		t = ad
		u = U
		v = aD
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = hf
		goto a
	}
	aq = he
	goto al
dw:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	aU = md
	goto dx
dI:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	hd = 4
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + hd
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = aU
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + hd
	he = 0
	goto B
dy:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 4
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	g8 = mk
	goto dz
dA:
	g9 = g7
	goto dB
dC:
	if g9 != 0 {
		goto C
	}
	if aU&3 != 0 {
		goto C
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mn&31 == 8 {
		hc = aU
		goto dG
	}
C:
	goto dD
dE:
	m.StepsLeft = b - 1
	mp = Fn7640(m, aU, 8, 25247451, 3409)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		goto dI
	}
	hb = mp
	goto dF
dH:
	he = hc
	goto B
am:
	cK = cI
	goto an
ao:
	if cK != 0 {
		ev = cK
		aV = cJ
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)+28))
	mF = base.B2i32(bi == 0)
	if bi == 0 {
		eu = mF
		goto D
	}
	hg = bi & 3
	if hg != 0 {
		eu = hg
		goto D
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bi)))
	hi = base.B2i32(hh&31 == 5)
	if hh&31 == 5 {
		cX = bi
		cY = as
		cZ = hi
		c0 = at
		c1 = aB
		c2 = aq
		c3 = aD
		goto j
	}
	eu = hi
D:
	cL = bi
	cM = eu
	goto ap
aq:
	m.StepsLeft = b - 1
	mH = Fn7637(m, cL, 5, 25250524, 3377)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		k = cL
		l = ap
		n = as
		o = cM
		p = at
		q = aB
		r = aq
		s = aC
		t = ad
		u = U
		v = aD
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 2
		goto a
	}
	cN = mH
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = cN
	cX = cN
	cY = as
	cZ = cM
	c0 = at
	c1 = aB
	c2 = aq
	c3 = aD
	goto j
au:
	aW = 3
	bj = 0
	goto av
aw:
	mM = m.G1
	if mM == 2 {
		goto dJ
	}
	ew = aq
dK:
	mT = m.G1
	if mT == 2 {
		goto dL
	}
	hj = 0
dM:
	m0 = m.G1
	if m0 == 0 {
		goto dN
	}
	cO = ew
dO:
	m3 = m.G1
	hl = 0
	if base.B2i32(m3 == hl)|base.B2i32(hj == hl) != 0 {
		goto dP
	}
	hm = cO
dQ:
	m6 = m.G1
	if m6 == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	nh = m.G1
	if nh == 1 {
		k = ev
		l = ap
		n = as
		o = aV
		p = at
		q = aW
		r = aq
		s = aC
		t = ad
		u = U
		v = bj
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 3
		goto a
	}
	cP = ex
	goto ax
dJ:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	ew = mS
	goto dK
dS:
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = 0
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	hn = 4
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + hn
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = cO
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + hn
	ex = 0
	goto m
dL:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	hj = mZ
	goto dM
dN:
	hk = *(*int32)(unsafe.Add(a, uint32(ew+4)))
	m1 = *(*int32)(unsafe.Add(a, _consts[38]))
	if hk != m1 {
		cO = hk
		goto dO
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ex = base.B2i32(m2&16 == 0)
	goto m
dP:
	m.StepsLeft = b - 1
	m4 = Fn10994(m, cO, 4065)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		goto dS
	}
	hm = m4
	goto dQ
dR:
	ex = base.B2i32(hm != 0)
	goto m
ay:
	nj = base.B2i32(cP == 0)
	if cP == 0 {
		bl = nj
		c = as
		av = aV
		aJ = at
		al = aW
		d = aq
		f = bj
		goto b
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	ho = nk & 64
	if ho != 0 {
		bl = ho
		c = as
		av = aV
		aJ = at
		al = aW
		d = aq
		f = bj
		goto b
	}
	nl = *(*int32)(unsafe.Add(a, _consts[22]))
	bk = nl
	goto az
aA:
	hp = 0
	nn = m.G1
	if nn == 2 {
		goto dT
	}
	ez = bk
	cQ = 156
	hq = hp
dU:
	nv = m.G1
	if nv != 0 {
		goto dV
	}
	cR = 0
dW:
	nw = m.G1
	nx = m.G1
	if nx == 2 {
		goto dX
	}
	hr = hp
dY:
	if base.B2i32(nw == 0)|base.B2i32(hr == 0) != 0 {
		goto dZ
	}
	cS = cQ
d0:
	nG = m.G1
	if nG == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nR = m.G1
	if nR == 1 {
		k = bk
		l = ap
		n = as
		o = aV
		p = at
		q = aW
		r = aq
		s = aC
		t = ad
		u = U
		v = bj
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 4
		goto a
	}
	cT = hv
	goto aB
d2:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = hs
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ez
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = cR
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 12
	hv = 0
	goto E
dT:
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq - 12
	nr = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(nr)))
	ns = *(*int32)(unsafe.Add(a, uint32(ey)))
	nt = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	ez = ns
	cQ = nt
	hq = nu
	goto dU
dV:
	cR = hq
	goto dW
dX:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	hr = nD
	goto dY
dZ:
	hs = 0
	m.StepsLeft = b - 1
	nE = Fn10841(m, ez, cQ, hs)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		goto d2
	}
	cS = nE
	goto d0
d1:
	if cS == 0 {
		eA = cR
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cS+8)))
	if ht == 0 {
		eA = cR
		goto F
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	if nH&15 != 7 {
		goto d3
	}
	hu = 0
d4:
	eA = hu
F:
	hv = eA
	goto E
d3:
	hu = cS
	goto d4
aC:
	if cT != 0 {
		hB = bk
		eO = as
		eP = aV
		eQ = at
		hC = aW
		eR = aq
		cW = cT
		goto aH
	}
	bl = bk
	c = as
	av = aV
	aJ = at
	al = aW
	d = aq
	f = 0
	goto b
aE:
	hw = 2
	nU = m.G1
	if nU == hw {
		goto d5
	}
	cV = cU
	eJ = 1
	eK = hw
d6:
	n2 = m.G1
	if n2 == 2 {
		goto d7
	}
	eL = 0
d8:
	n9 = m.G1
	hx = 0
	if base.B2i32(n9 == hx)|base.B2i32(eL == hx) != 0 {
		goto d9
	}
	eM = cV
ea:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(eL == 1) != 0 {
		goto eb
	}
ec:
	oe = m.G1
	if oe == 0 {
		goto ed
	}
ee:
	oo = m.G1
	if oo == 1 {
		k = cU
		l = ap
		n = eC
		o = eD
		p = eE
		q = eF
		r = eG
		s = aC
		t = ad
		u = U
		v = eH
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 5
		goto a
	}
	goto aF
d5:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 12
	nY = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	n0 = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	cV = nZ
	eJ = n0
	eK = n1
	goto d6
G:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hA
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = hz
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = eK
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 12
	goto ee
d7:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	eL = n8
	goto d8
d9:
	m.StepsLeft = b - 1
	oa = Fn10816(m, cV, eJ, eK)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		hz = cV
		hA = 0
		goto G
	}
	eM = oa
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn5225(m, eM)
	a = m.M
	b = m.StepsLeft
	hy = 1
	od = m.G1
	if od == hy {
		hz = eM
		hA = hy
		goto G
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
	hD = or & 16
	if hD != 0 {
		goto ef
	}
	hE = 3
eg:
	bl = hD
	c = eO
	av = eP
	aJ = eQ
	al = hE
	d = eR
	f = cW
	goto b
ef:
	hE = 2
	goto eg
aJ:
	hF = 0
	hG = hF
	hH = 2
	hI = hF
	goto aK
aL:
	ou = *(*int32)(unsafe.Add(a, uint32(ap)))
	c4 = ou
	goto aM
aN:
	hJ = 1
	m.StepsLeft = b - 1
	ow = Fn9840(m, c4, hJ)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == hJ {
		k = c4
		l = ap
		n = c
		o = av
		p = aJ
		q = al
		r = d
		s = aC
		t = ad
		u = U
		v = f
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 6
		goto a
	}
	e = ow
	goto aO
aP:
	c5 = c4
	goto aQ
aR:
	m.StepsLeft = b - 1
	oA = Fn9842(m, e, O, 0, -1, c5)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		k = c5
		l = ap
		n = c
		o = av
		p = aJ
		q = al
		r = d
		s = e
		t = ad
		u = U
		v = f
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 7
		goto a
	}
	bO = oA
	goto aS
aT:
	bm = ap
	goto aU
aV:
	if bm != 0 {
		bn = bO
		c6 = aJ
		goto aZ
	}
	hK = 2
	if c != 0 {
		cl = bO
		cm = bm
		cn = c
		co = av
		bK = hK
		cp = al
		cq = d
		cr = e
		cs = ad
		ct = U
		cu = f
		cv = ae
		cw = V
		cx = af
		cy = ag
		cz = W
		cA = X
		cB = Y
		cC = Z
		cD = ah
		cE = aa
		goto f
	}
	oE = *(*int32)(unsafe.Add(a, _consts[22]))
	bP = oE
	eS = hK
	goto aW
aX:
	m.StepsLeft = b - 1
	oG = Fn9526(m, bP, O)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		k = bP
		l = bm
		n = c
		o = av
		p = eS
		q = al
		r = d
		s = e
		t = ad
		u = U
		v = f
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 8
		goto a
	}
	eT = oG
	goto aY
a0:
	c7 = bm
	goto a1
a2:
	hL = oJ
	goto a3
a4:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 9) != 0 {
		goto eh
	}
ei:
	goto a5
eh:
	bQ = 0
	oM = m.G1
	if oM == 2 {
		goto ej
	}
	aw = O
	hM = bQ
	hN = bQ
	eU = bQ
	eV = bQ
ek:
	oW = m.G1
	if oW == 2 {
		goto el
	}
	c8 = bQ
em:
	o3 = m.G1
	if o3 == 0 {
		goto en
	}
	c9 = hM
	da = hN
eo:
	o4 = m.G1
	if da != 0 {
		goto ep
	}
	hP = 1
eq:
	if hP == 0 {
		a6 = c9
		goto d
	}
	o5 = m.G1
	hQ = 0
	if base.B2i32(o5 == hQ)|base.B2i32(c8 == hQ) != 0 {
		goto er
	}
es:
	o7 = m.G1
	if o7 == 0 {
		goto et
	}
	db = c9
	eW = da
	dc = eU
	dd = eV
eu:
	o9 = m.G1
	if o9 == 0 {
		goto ev
	}
	de = db
	df = eW
ew:
	pa = m.G1
	if df != 0 {
		goto ex
	}
	hT = 1
ey:
	if hT != 0 {
		goto ez
	}
	eX = de
eA:
	pe = m.G1
	if pe == 0 {
		goto eB
	}
	hX = eX
	hY = df
eC:
	eY = hX
	eZ = hY
eD:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(c8 == 2) != 0 {
		goto eE
	}
eF:
	pj = m.G1
	if pj == 0 {
		goto eG
	}
	hZ = eY
eH:
	a6 = hZ
d:
	pl = m.G1
	h0 = 3145728
	if base.B2i32(pl == 0)&base.B2i32(a6&h0 == h0) != 0 {
		goto eI
	}
H:
	pv = m.G1
	if pv == 1 {
		k = bn
		l = c7
		n = c
		o = av
		p = c6
		q = al
		r = d
		s = e
		t = ad
		u = U
		v = f
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 9
		goto a
	}
	goto ei
ej:
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP - 20
	oQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oR = *(*int32)(unsafe.Add(a, uint32(bR)))
	oS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	oU = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	oV = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	aw = oR
	hM = oV
	hN = oS
	eU = oT
	eV = oU
	goto ek
n:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = e4
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aw
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = e3
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 20
	goto H
el:
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ - 4
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	c8 = o2
	goto em
en:
	hO = *(*int32)(unsafe.Add(a, uint32(aw)))
	c9 = hO
	da = base.B2i32(hO&1074288640 == 0)
	goto eo
ep:
	hP = o4
	goto eq
er:
	m.StepsLeft = b - 1
	Fn9495(m, aw)
	a = m.M
	b = m.StepsLeft
	o6 = m.G1
	if o6 == 1 {
		e0 = c9
		e1 = da
		e2 = eU
		e3 = eV
		e4 = 0
		goto n
	}
	goto es
et:
	aX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aX&8192 == 0 {
		a6 = aX
		goto d
	}
	if aw == 0 {
		a6 = aX
		goto d
	}
	if aw&3 != 0 {
		a6 = aX
		goto d
	}
	if aX&1073745920 == 0 {
		a6 = aX
		goto d
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	db = aX
	eW = 1
	dc = o8
	dd = base.B2i32(uint32(aX&532676608) < 12582912)
	goto eu
ev:
	if dd != 0 {
		eY = db
		eZ = eW
		goto eD
	}
	hR = 127
	hS = int32(uint32(db)>>22) & hR
	de = hS
	df = base.B2i32(hS != hR)
	goto ew
ex:
	hT = pa
	goto ey
ez:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(c8 == 1) != 0 {
		goto eJ
	}
	hV = de
eK:
	eX = hV
	goto eA
eJ:
	m.StepsLeft = b - 1
	pc = Fn4576(m, aw)
	a = m.M
	b = m.StepsLeft
	hU = 1
	pd = m.G1
	if pd == hU {
		e0 = de
		e1 = df
		e2 = dc
		e3 = dd
		e4 = hU
		goto n
	}
	hV = pc
	goto eK
eB:
	m.StepsLeft = b - 1
	pf = Fn4583(m, eX)
	a = m.M
	b = m.StepsLeft
	hW = pf + 12
	pg = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = hW
	hY = pg
	goto eC
eE:
	m.StepsLeft = b - 1
	Fn9479(m, aw, dc, 0, eZ)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		e0 = eY
		e1 = eZ
		e2 = dc
		e3 = dd
		e4 = 2
		goto n
	}
	goto eF
eG:
	pk = *(*int32)(unsafe.Add(a, uint32(aw)))
	hZ = pk
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 & -3145729
	goto H
a6:
	h1 = O + 12
	px = *(*int32)(unsafe.Add(a, uint32(h1)))
	dg = h1
	dh = px + 30
	goto a7
a8:
	bT = 0
	pz = m.G1
	if pz == 2 {
		goto eL
	}
	di = dh
	h2 = bT
	h3 = bT
	h4 = bT
	h5 = bT
eM:
	pJ = m.G1
	if pJ == 2 {
		goto eN
	}
	dj = bT
eO:
	pQ = m.G1
	if pQ == 0 {
		goto eP
	}
	bV = h2
	bW = h3
	bX = h4
	dk = h5
eQ:
	pU = m.G1
	if pU == 0 {
		goto eR
	}
	dl = di
eS:
	pV = m.G1
	ia = 0
	if base.B2i32(pV == ia)|base.B2i32(dj == ia) != 0 {
		goto eT
	}
	bY = bV
eU:
	pY = m.G1
	if pY == 0 {
		goto eV
	}
	bo = dl
	ic = bY
eW:
	pZ = m.G1
	if pZ == 0 {
		goto eX
	}
	dm = ic
eY:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(dj == 1) != 0 {
		goto eZ
	}
	bp = dm
e0:
	p3 = m.G1
	if p3 == 0 {
		goto e1
	}
	e6 = bW
e2:
	p4 = m.G1
	if base.B2i32(p4 == 0)|base.B2i32(dj == 2) != 0 {
		goto e3
	}
	e7 = bo
e4:
	p7 = m.G1
	if p7 == 0 {
		goto e5
	}
e6:
	ig = bp
e7:
	p9 = m.G1
	if p9 == 0 {
		goto e8
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qj = m.G1
	if qj == 1 {
		k = bn
		l = dg
		n = c
		o = dh
		p = c6
		q = al
		r = d
		s = e
		t = ad
		u = U
		v = f
		w = ae
		x = V
		y = af
		z = ag
		A = W
		B = X
		C = Y
		D = Z
		E = ah
		F = aa
		G = 10
		goto a
	}
	j = ih
	goto a9
eL:
	pA = m.G2
	pB = m.G2
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = pC - 20
	pD = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(pD)))
	pE = *(*int32)(unsafe.Add(a, uint32(bU)))
	pF = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	pI = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	di = pE
	h2 = pI
	h3 = pF
	h4 = pG
	h5 = pH
	goto eM
o:
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(qb))) = fb
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe + 4
	qf = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e8
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = dk
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi + 20
	ih = 0
	goto I
eN:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	dj = pP
	goto eO
eP:
	pR = m.G0
	h6 = pR - 16
	m.G0 = h6
	h7 = di + 17
	h8 = 24
	if uint32(h8) < uint32(h7) {
		goto e9
	}
	e5 = h8
fa:
	m.StepsLeft = b - 1
	pS = Fn5770(m, e5)
	a = m.M
	b = m.StepsLeft
	pT = *(*int32)(unsafe.Add(a, _consts[22]))
	bV = base.B2i32(pS == 0)
	bW = e5
	bX = h6
	dk = pT
	goto eQ
e9:
	e5 = h7
	goto fa
eR:
	if bV != 0 {
		bo = di
		ic = bV
		goto eW
	}
	m.StepsLeft = b - 1
	h9 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = h9
	dl = h9
	goto eS
eT:
	m.StepsLeft = b - 1
	pW = Fn5616(m, dl, dk, 5, bW)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		e8 = dl
		e9 = bV
		fa = bW
		fb = 0
		goto o
	}
	bY = pW
	goto eU
eV:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+16))) = uint8(ib)
	*(*int32)(unsafe.Add(a, uint32(bY+12))) = ib
	ig = bY
	goto e7
eX:
	m.StepsLeft = b - 1
	id = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = id
	dm = id
	goto eY
eZ:
	m.StepsLeft = b - 1
	p1 = Fn5616(m, dm, dk, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ie = 1
	p2 = m.G1
	if p2 == ie {
		e8 = bo
		e9 = dm
		fa = bW
		fb = ie
		goto o
	}
	bp = p1
	goto e0
e1:
	*(*int32)(unsafe.Add(a, uint32(bp+20))) = bo
	*(*int64)(unsafe.Add(a, uint32(bp+12))) = 0
	e6 = bp + 16
	goto e2
e3:
	dn = 1
	m.StepsLeft = b - 1
	p5 = Fn5818(m, dn, bo, dn, dn)
	a = m.M
	b = m.StepsLeft
	p6 = m.G1
	if p6 == dn {
		e8 = bo
		e9 = bp
		fa = e6
		fb = 2
		goto o
	}
	e7 = p5
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	p8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(p8)
	goto e6
e8:
	m.G0 = bX + 16
	ih = ig
	goto I
ba:
	fc = O + 16
	fd = *(*int32)(unsafe.Add(a, uint32(O)))
	if fd&8192 != 0 {
		goto fb
	}
	ii = fc
fc:
	qm = *(*int32)(unsafe.Add(a, uint32(dg)))
	ij = 127
	ik = int32(uint32(fd)>>22) & ij
	do = ik
	b0 = base.B2i32(ik != ij)
	dp = fd
	g = fc
	H = ii
	J = qm
	goto bb
fb:
	ql = *(*int32)(unsafe.Add(a, uint32(fc)))
	ii = ql
	goto fc
bc:
	il = qn
	goto bd
be:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(i == 11) != 0 {
		goto fd
	}
	im = do
fe:
	b1 = im
	goto bf
fd:
	m.StepsLeft = b - 1
	qp = Fn4576(m, O)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		k = bn
		l = do
		n = c
		o = b0
		p = dp
		q = al
		r = d
		s = e
		t = ad
		u = U
		v = f
		w = j
		x = V
		y = g
		z = H
		A = W
		B = X
		C = Y
		D = Z
		E = J
		F = aa
		G = 11
		goto a
	}
	im = qp
	goto fe
bg:
	in = 0
	if b1 < in {
		fe = in
		goto J
	}
	io = b1 & 16777215
	qs = *(*int32)(unsafe.Add(a, _consts[40]))
	if qs <= io {
		fe = 0
		goto J
	}
	qt = *(*int32)(unsafe.Add(a, uint32(io<<4)+uint32(_consts[41])))
	fe = qt
J:
	h = fe
	goto bh
bi:
	qv = m.G1
	if qv == 2 {
		goto ff
	}
	b2 = j
	b3 = h
fg:
	qC = m.G1
	if qC == 2 {
		goto fh
	}
	ff = 0
fi:
	qJ = m.G1
	if b3 != 0 {
		goto fj
	}
	iq = 1
fk:
	if iq != 0 {
		goto fl
	}
	dq = b2
fm:
	qO = m.G1
	if qO == 0 {
		goto fn
	}
	fh = b3
fo:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(ff == 1) != 0 {
		goto fp
	}
	iu = dq
fq:
	qT = m.G1
	if qT == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q3 = m.G1
	if q3 == 1 {
		k = bn
		l = b1
		n = c
		o = b0
		p = dp
		q = al
		r = d
		s = e
		t = h
		u = U
		v = f
		w = j
		x = V
		y = g
		z = H
		A = W
		B = X
		C = Y
		D = Z
		E = J
		F = aa
		G = 12
		goto a
	}
	iz = fi
	goto bj
ff:
	qw = m.G2
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = qy - 8
	qz = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(qz)))
	qA = *(*int32)(unsafe.Add(a, uint32(ip)))
	qB = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	b2 = qA
	b3 = qB
	goto fg
K:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = ix
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iv
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = iw
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 8
	fi = 0
	goto p
fh:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 4
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	ff = qI
	goto fi
fj:
	iq = qJ
	goto fk
fl:
	qK = m.G1
	ir = 0
	if base.B2i32(qK == ir)|base.B2i32(ff == ir) != 0 {
		goto fs
	}
	fg = b2
ft:
	qN = m.G1
	if qN == 0 {
		goto fu
	}
	dq = fg
	goto fm
fs:
	is = 0
	m.StepsLeft = b - 1
	qL = Fn4608(m, b2, is)
	a = m.M
	b = m.StepsLeft
	qM = m.G1
	if qM == 1 {
		iv = b2
		iw = b3
		ix = is
		goto K
	}
	fg = qL
	goto ft
fu:
	fi = fg
	goto p
fn:
	qP = *(*int32)(unsafe.Add(a, uint32(b3+68)))
	fh = qP & 16777215
	goto fo
fp:
	m.StepsLeft = b - 1
	qR = Fn4608(m, dq, fh)
	a = m.M
	b = m.StepsLeft
	it = 1
	qS = m.G1
	if qS == it {
		iv = dq
		iw = fh
		ix = it
		goto K
	}
	iu = qR
	goto fq
fr:
	fi = iu
	goto p
bk:
	q5 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if q5 == 1 {
		goto fv
	}
	iB = 2097152
fw:
	q7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = iB | q7&-3145729
	fj = 0
	iC = base.B2i32(e&3 != fj)
	iD = fj
	iE = iC
	iF = H
	iG = -1
	iH = 2
	K = O + 12
	L = iC | base.B2i32(e == fj)
	goto bl
fv:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if q6&1 != 0 {
		goto fx
	}
	iA = 1048576
fy:
	iB = iA
	goto fw
fx:
	iA = 2097152
	goto fy
bn:
	I = iI
	goto bo
bp:
	if L != 0 {
		goto fz
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e)))
	if ra&31 == 5 {
		rb = *(*int32)(unsafe.Add(a, uint32(e+12)))
		bv = dr
		bw = rb + dr
		bx = fl
		by = fm
		bz = e
		goto v
	}
fz:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	if rc&32 != 0 {
		goto fA
	}
	iJ = a7 + 36
	rf = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	iK = iJ
	iL = iJ + rf<<2
fB:
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iK)))
	iO = base.B2i32(aE != 1)
	if aE != 1 {
		bv = iN
		bw = iM
		bx = iO
		by = a7
		bz = ds
		goto v
	}
	dt = iN
	du = iM
	dv = iO
	b4 = a7
	goto bq
fA:
	rd = *(*int32)(unsafe.Add(a, uint32(a7+44)))
	re = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	iK = rd
	iL = re
	goto fB
br:
	dw = 0
	rh = m.G1
	if rh == 2 {
		goto fC
	}
	aK = dw
	ai = b4
	iP = dw
	iQ = dw
fD:
	rq = m.G1
	if rq == 2 {
		goto fE
	}
	fn = dw
fF:
	rx = m.G1
	if rx == 0 {
		goto fG
	}
	bq = iP
	a8 = iQ
fH:
	ry = m.G1
	if ry == 0 {
		goto fI
	}
	dy = aK
	dz = ai
	fu = bq
	dA = a8
fJ:
	rF = m.G1
	iV = 0
	if base.B2i32(rF == iV)|base.B2i32(fn == iV) != 0 {
		goto fK
	}
	iW = fu
fL:
	bs = dy
	bt = dz
	a9 = iW
	bu = dA
e:
	rI = m.G1
	if rI == 0 {
		goto fM
	}
	iX = bs
	iY = bt
	iZ = a9
	i0 = bu
fN:
	rJ = m.G1
	if rJ == 0 {
		goto fO
	}
	fv = iX
fP:
	rL = m.G1
	if base.B2i32(rL == 0)|base.B2i32(fn == 1) != 0 {
		goto fQ
	}
fR:
	rN = m.G1
	if rN == 0 {
		goto fS
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	rX = m.G1
	if rX == 1 {
		k = dt
		l = du
		n = c
		o = dv
		p = b4
		q = aE
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ds
		D = K
		E = J
		F = L
		G = 13
		goto a
	}
	fw = i7
	goto bs
fC:
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk - 16
	rl = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(rl)))
	rm = *(*int32)(unsafe.Add(a, uint32(dx)))
	rn = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	ro = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aK = rm
	ai = rp
	iP = rn
	iQ = ro
	goto fD
M:
	rO = m.G2
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = i6
	rQ = m.G2
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = rS + 4
	rT = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(rT)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = i2
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = i3
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(dB)+12)) = i5
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 16
	i7 = 0
	goto L
fE:
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt - 4
	ru = m.G2
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	fn = rw
	goto fF
fG:
	iR = 2
	bq = iR
	a8 = base.B2i32(ai == iR)
	goto fH
fI:
	if a8 != 0 {
		bs = aK
		bt = ai
		a9 = bq
		bu = a8
		goto e
	}
	rz = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	if rz == 0 {
		iX = aK
		iY = ai
		iZ = bq
		i0 = a8
		goto fN
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if fo <= aK {
		bs = aK
		bt = ai
		a9 = bq
		bu = a8
		goto e
	}
	if aK < 0 {
		goto fT
	}
	br = aK
fU:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if rA&32 == 0 {
		goto fV
	}
	iU = 2
	rB = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	fr = *(*int32)(unsafe.Add(a, uint32(rB+br<<(uint(iU)%32))))
	if fr == -1 {
		bs = br
		bt = ai
		a9 = iU
		bu = fr
		goto e
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ai+48)))
	fs = fr
	ft = rC
fW:
	rD = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	rE = *(*int32)(unsafe.Add(a, uint32(ft+br<<2)))
	dy = rE - fs
	dz = rD
	fu = ft
	dA = fs
	goto fJ
fT:
	fp = aK + fo
	if fp <= 0 {
		bs = fp
		bt = ai
		a9 = bq
		bu = a8
		goto e
	}
	br = fp
	goto fU
fV:
	iS = 2
	iT = ai + 36
	fq = *(*int32)(unsafe.Add(a, uint32(iT+br<<(uint(iS)%32))))
	if fq == -1 {
		bs = br
		bt = ai
		a9 = iS
		bu = fq
		goto e
	}
	fs = fq
	ft = iT + fo<<2
	goto fW
fK:
	m.StepsLeft = b - 1
	rG = Fn9606(m, dz, dA, dy)
	a = m.M
	b = m.StepsLeft
	rH = m.G1
	if rH == 1 {
		i2 = dy
		i3 = dz
		i4 = fu
		i5 = dA
		i6 = 0
		goto M
	}
	iW = rG
	goto fL
fM:
	i7 = a9
	goto L
fO:
	rK = *(*int32)(unsafe.Add(a, _consts[42]))
	fv = rK
	goto fP
fQ:
	m.StepsLeft = b - 1
	Fn5051(m, fv, 25300172, 0)
	a = m.M
	b = m.StepsLeft
	i1 = 1
	rM = m.G1
	if rM == i1 {
		i2 = fv
		i3 = iY
		i4 = iZ
		i5 = i0
		i6 = i1
		goto M
	}
	goto fR
fS:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	switch aE {
	case 0:
		cb = bv
		cc = bw
		f5 = bx
		jZ = by
		j0 = aE
		cd = ab
		ce = bz
		goto cj
	case 1:
		aL = bv
		aM = bw
		dC = bx
		dD = by
		aF = bz
		goto u
	default:
		ac = bv
		aj = bw
		jm = bx
		ba = by
		aY = aE
		ax = bz
		goto bE
	}
bu:
	m.StepsLeft = b - 1
	r1 = Fn11049(m, aF)
	a = m.M
	b = m.StepsLeft
	r2 = m.G1
	if r2 == 1 {
		k = aL
		l = aM
		n = c
		o = dC
		p = dD
		q = aE
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = aF
		D = K
		E = J
		F = L
		G = 14
		goto a
	}
	az = r1
	goto bv
bw:
	r4 = base.B2i32(az == 0)
	if az == 0 {
		fx = r4
		goto q
	}
	i8 = az & 3
	if i8 != 0 {
		fx = i8
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(az)))
	ja = base.B2i32(i9&31 != 5)
	if i9&31 != 5 {
		fx = ja
		goto q
	}
	aQ = aL
	aG = aM
	bE = ja
	ay = az
	aH = 1
	bF = ab
	aI = aF
	goto c
q:
	fy = fx
	goto bx
by:
	jb = 0
	m.StepsLeft = b - 1
	r6 = Fn10850(m, az, 3473, jb, jb)
	a = m.M
	b = m.StepsLeft
	r7 = m.G1
	if r7 == 1 {
		k = aL
		l = aM
		n = c
		o = fy
		p = az
		q = aE
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = aF
		D = K
		E = J
		F = L
		G = 15
		goto a
	}
	aN = r6
	goto bz
bA:
	if aN == 0 {
		goto N
	}
	if aN&3 != 0 {
		goto N
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if r9&31 == 5 {
		aQ = aL
		aG = aM
		bE = aN
		ay = aN
		aH = 1
		bF = ab
		aI = aF
		goto c
	}
N:
	dE = 1
	goto bB
bC:
	fz = 0
	sb = m.G1
	if sb == 2 {
		goto fX
	}
	aO = az
	jc = fz
	jd = fz
fY:
	sj = m.G1
	if sj == 2 {
		goto fZ
	}
	fB = fz
f0:
	sq = m.G1
	if sq == 0 {
		goto f1
	}
	dF = jc
	bA = jd
f2:
	st = m.G1
	jg = 0
	if base.B2i32(st == jg)|base.B2i32(fB == jg) != 0 {
		goto f3
	}
	fC = dF
f4:
	sw = m.G1
	if sw == 0 {
		goto f5
	}
f6:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(fB == 1) != 0 {
		goto f7
	}
	ji = aO
f8:
	sA = m.G1
	if sA == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	sK = m.G1
	if sK == 1 {
		k = aL
		l = aM
		n = c
		o = aN
		p = az
		q = dE
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = aF
		D = K
		E = J
		F = L
		G = 16
		goto a
	}
	fE = jl
	goto bD
fX:
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se - 12
	sf = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(sf)))
	sg = *(*int32)(unsafe.Add(a, uint32(fA)))
	sh = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	si = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	aO = sg
	jc = si
	jd = sh
	goto fY
P:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = jk
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = aO
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = bA
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 12
	jl = 0
	goto O
fZ:
	sk = m.G2
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = sm - 4
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	fB = sp
	goto f0
f1:
	sr = m.G0
	je = sr - 16
	m.G0 = je
	if aO == 0 {
		goto Q
	}
	if aO&3 != 0 {
		goto Q
	}
	b5 = aO + 4
h:
	ss = *(*int32)(unsafe.Add(a, uint32(b5)))
	dF = ss
	bA = je
	goto f2
Q:
	switch aO {
	case 0:
		b5 = 28506500
		goto h
	default:
	case 2:
		goto ga
	case 6:
		goto gb
	}
	if aO&1 != 0 {
		goto gc
	}
	jf = 28507996
gd:
	b5 = jf
	goto h
gb:
	b5 = 28506496
	goto h
ga:
	b5 = 28506492
	goto h
gc:
	jf = 28506428
	goto gd
f3:
	m.StepsLeft = b - 1
	su = Fn10586(m, dF)
	a = m.M
	b = m.StepsLeft
	sv = m.G1
	if sv == 1 {
		jj = dF
		jk = 0
		goto P
	}
	fC = su
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(bA))) = fC
	goto f6
f7:
	m.StepsLeft = b - 1
	sy = Fn9382(m, 25331359, bA)
	a = m.M
	b = m.StepsLeft
	jh = 1
	sz = m.G1
	if sz == jh {
		jj = fC
		jk = jh
		goto P
	}
	ji = sy
	goto f8
f9:
	m.G0 = bA + 16
	jl = ji
	goto O
bF:
	gJ = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gJ
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = gJ
	*(*int64)(unsafe.Add(a, uint32(N))) = gJ
	b6 = base.B2i32(aY != 2)
	goto bG
bH:
	jn = sN
	goto bI
bJ:
	sP = m.G1
	if sP == 2 {
		goto ge
	}
	fF = d
gf:
	sW = m.G1
	if sW == 2 {
		goto gg
	}
	jo = 0
gh:
	s3 = m.G1
	if s3 == 0 {
		goto gi
	}
	dG = fF
gj:
	s6 = m.G1
	jq = 0
	if base.B2i32(s6 == jq)|base.B2i32(jo == jq) != 0 {
		goto gk
	}
	jr = dG
gl:
	s9 = m.G1
	if s9 == 0 {
		goto gm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	tk = m.G1
	if tk == 1 {
		k = ac
		l = aj
		n = c
		o = b6
		p = ba
		q = aY
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 17
		goto a
	}
	dH = fG
	goto bK
ge:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	fF = sV
	goto gf
gn:
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = 0
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	js = 4
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + js
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = dG
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + js
	fG = 0
	goto r
gg:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	jo = s2
	goto gh
gi:
	jp = *(*int32)(unsafe.Add(a, uint32(fF+4)))
	s4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if jp != s4 {
		dG = jp
		goto gj
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	fG = base.B2i32(s5&16 == 0)
	goto r
gk:
	m.StepsLeft = b - 1
	s7 = Fn10994(m, dG, 4065)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		goto gn
	}
	jr = s7
	goto gl
gm:
	fG = base.B2i32(jr != 0)
	goto r
bL:
	tm = base.B2i32(dH == 0)
	if dH == 0 {
		b7 = tm
		bB = ba
		bb = aY
		goto g
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	jt = tn & 64
	if jt != 0 {
		b7 = jt
		bB = ba
		bb = aY
		goto g
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	fH = to & 128
	if fH != 0 {
		b7 = fH
		bB = ba
		bb = aY
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1610612736
	fI = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = -1073733627
	ju = ac + H
	if ju != 0 {
		fS = fH
		b8 = ju
		dL = fI
		goto w
	}
	jv = 25404259
	jw = base.B2i32(ac == aj)
	if ac == aj {
		fS = jw
		b8 = jv
		dL = fI
		goto w
	}
	fJ = jw
	fK = jv
	fL = fI
	goto bM
bN:
	tq = m.G1
	if tq == 2 {
		goto gp
	}
	fM = 25299005
	fN = 755
	fO = 25209322
	fP = 25342449
gq:
	tz = m.G1
	tA = m.G1
	if tA == 2 {
		goto gr
	}
	jx = 0
gs:
	if base.B2i32(tz == 0)|base.B2i32(jx == 0) != 0 {
		goto gt
	}
gu:
	tI = m.G1
	if tI == 0 {
		goto gv
	}
gw:
	tS = m.G1
	if tS == 1 {
		k = ac
		l = aj
		n = c
		o = fJ
		p = fK
		q = fL
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 18
		goto a
	}
	goto bO
gp:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 16
	tu = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(dI)))
	tw = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	fM = tv
	fN = tw
	fO = tx
	fP = ty
	goto gq
gx:
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = fQ
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 4
	tO = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fM
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(dJ)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = fP
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 16
	goto gw
gr:
	tB = m.G2
	tC = m.G2
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = tD - 4
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	jx = tG
	goto gs
gt:
	fQ = 0
	m.StepsLeft = b - 1
	Fn5088(m, fM, fN, fO, fP, fQ, fQ)
	a = m.M
	b = m.StepsLeft
	tH = m.G1
	if tH == 1 {
		goto gx
	}
	goto gu
gv:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	bC = b7
	goto bR
bS:
	m.StepsLeft = b - 1
	tW = Fn9607(m, O, ac, bC)
	a = m.M
	b = m.StepsLeft
	tX = m.G1
	if tX == 1 {
		k = ac
		l = aj
		n = c
		o = bC
		p = bB
		q = bb
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 19
		goto a
	}
	bc = tW
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn9587(m, bc, O)
	a = m.M
	b = m.StepsLeft
	tZ = m.G1
	if tZ == 1 {
		k = ac
		l = aj
		n = c
		o = bC
		p = bc
		q = bb
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 20
		goto a
	}
	goto bV
bW:
	dK = bb
	goto bX
bY:
	m.StepsLeft = b - 1
	t2 = Fn5989(m, d, bc)
	a = m.M
	b = m.StepsLeft
	t3 = m.G1
	if t3 == 1 {
		k = ac
		l = aj
		n = c
		o = bC
		p = bc
		q = dK
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 21
		goto a
	}
	fR = t2
	goto bZ
b0:
	jy = aj - ac
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = jy
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = jy
	*(*int32)(unsafe.Add(a, uint32(N))) = dL&532676608 | -1073733627
	jz = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = jz
	fT = jz
	b9 = 3
	goto b1
b2:
	m.StepsLeft = b - 1
	t7 = Fn5989(m, d, N)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == 1 {
		k = ac
		l = aj
		n = c
		o = fT
		p = b8
		q = b9
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 22
		goto a
	}
	aZ = t7
	goto b3
b4:
	ua = base.B2i32(aZ == 0)
	if aZ == 0 {
		am = aZ
		dM = ua
		a0 = b9
		goto k
	}
	jA = aZ & 3
	if jA != 0 {
		am = aZ
		dM = jA
		a0 = b9
		goto k
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ub = base.B2i32(jB&31 == 5)
	if jB&31 == 5 {
		goto gy
	}
	jC = 3
gz:
	jD = ub
	jE = jC
	goto b5
gy:
	jC = 2
	goto gz
b6:
	ud = base.B2i32(am == 0)
	if am == 0 {
		fU = ud
		goto s
	}
	jF = am & 3
	if jF != 0 {
		fU = jF
		goto s
	}
	jG = *(*int32)(unsafe.Add(a, uint32(am)))
	ue = base.B2i32(jG&31 != 5)
	if jG&31 != 5 {
		fU = ue
		goto s
	}
	aQ = ac
	aG = aj
	bE = am
	ay = am
	aH = a0
	bF = ab
	aI = ax
	goto c
s:
	fV = fU
	goto b7
b8:
	jH = 0
	m.StepsLeft = b - 1
	ug = Fn10850(m, am, 3473, jH, jH)
	a = m.M
	b = m.StepsLeft
	uh = m.G1
	if uh == 1 {
		k = ac
		l = aj
		n = c
		o = am
		p = fV
		q = a0
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = ab
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 23
		goto a
	}
	a1 = ug
	goto b9
ca:
	uj = base.B2i32(a1 == 0)
	if a1 == 0 {
		fW = uj
		goto R
	}
	jI = a1 & 3
	if jI != 0 {
		fW = jI
		goto R
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	jK = base.B2i32(jJ&31 == 5)
	if jJ&31 == 5 {
		aQ = ac
		aG = aj
		bE = am
		ay = a1
		aH = a0
		bF = jK
		aI = ax
		goto c
	}
	fW = jK
R:
	fX = fW
	goto cb
cc:
	fY = 0
	ul = m.G1
	if ul == 2 {
		goto gA
	}
	aP = am
	jL = fY
	jM = fY
gB:
	ut = m.G1
	if ut == 2 {
		goto gC
	}
	f0 = fY
gD:
	uA = m.G1
	if uA == 0 {
		goto gE
	}
	dN = jL
	bD = jM
gF:
	uD = m.G1
	jP = 0
	if base.B2i32(uD == jP)|base.B2i32(f0 == jP) != 0 {
		goto gG
	}
	f1 = dN
gH:
	uG = m.G1
	if uG == 0 {
		goto gI
	}
gJ:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(f0 == 1) != 0 {
		goto gK
	}
	jR = aP
gL:
	uK = m.G1
	if uK == 0 {
		goto gM
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	uU = m.G1
	if uU == 1 {
		k = ac
		l = aj
		n = c
		o = am
		p = a1
		q = a0
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = fX
		B = I
		C = ax
		D = K
		E = J
		F = L
		G = 24
		goto a
	}
	jV = jU
	goto cd
gA:
	um = m.G2
	un = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(um))) = uo - 12
	up = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(up)))
	uq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	ur = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	us = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	aP = uq
	jL = us
	jM = ur
	goto gB
T:
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = jT
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 4
	uQ = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aP
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = jS
	*(*int32)(unsafe.Add(a, uint32(f2)+8)) = bD
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 12
	jU = 0
	goto S
gC:
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw - 4
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	f0 = uz
	goto gD
gE:
	uB = m.G0
	jN = uB - 16
	m.G0 = jN
	if aP == 0 {
		goto U
	}
	if aP&3 != 0 {
		goto U
	}
	ca = aP + 4
i:
	uC = *(*int32)(unsafe.Add(a, uint32(ca)))
	dN = uC
	bD = jN
	goto gF
U:
	switch aP {
	case 0:
		ca = 28506500
		goto i
	default:
	case 2:
		goto gN
	case 6:
		goto gO
	}
	if aP&1 != 0 {
		goto gP
	}
	jO = 28507996
gQ:
	ca = jO
	goto i
gO:
	ca = 28506496
	goto i
gN:
	ca = 28506492
	goto i
gP:
	jO = 28506428
	goto gQ
gG:
	m.StepsLeft = b - 1
	uE = Fn10586(m, dN)
	a = m.M
	b = m.StepsLeft
	uF = m.G1
	if uF == 1 {
		jS = dN
		jT = 0
		goto T
	}
	f1 = uE
	goto gH
gI:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bD))) = f1
	goto gJ
gK:
	m.StepsLeft = b - 1
	uI = Fn9382(m, 25331359, bD)
	a = m.M
	b = m.StepsLeft
	jQ = 1
	uJ = m.G1
	if uJ == jQ {
		jS = f1
		jT = jQ
		goto T
	}
	jR = uI
	goto gL
gM:
	m.G0 = bD + 16
	jU = jR
	goto S
ce:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	dO = base.B2i32(jW&32 == 0)
	if jW&32 == 0 {
		goto gR
	}
	uW = *(*int32)(unsafe.Add(a, uint32(g)))
	jX = uW
gS:
	if jX != H {
		gm = aQ
		gn = aG
		gp = c
		gq = g
		gr = ay
		gs = aH
		gt = d
		gu = e
		gv = h
		gw = Q
		gx = f
		gy = j
		gz = R
		gA = g
		gB = H
		gC = dO
		gD = I
		gE = aI
		gF = K
		gG = J
		gH = L
		goto y
	}
	uX = *(*int32)(unsafe.Add(a, uint32(K)))
	if J != uX {
		gm = aQ
		gn = aG
		gp = c
		gq = g
		gr = ay
		gs = aH
		gt = d
		gu = e
		gv = h
		gw = Q
		gx = f
		gy = j
		gz = R
		gA = g
		gB = H
		gC = dO
		gD = I
		gE = aI
		gF = K
		gG = J
		gH = L
		goto y
	}
	jY = base.B2i32(ay != j)
	if ay != j {
		aR = aQ
		ak = aG
		d1 = jY
		bd = ay
		an = aH
		ao = R
		ch = dO
		ar = aI
		goto l
	}
	uY = *(*int32)(unsafe.Add(a, _consts[43]))
	dP = uY
	f3 = jY
	f4 = dO
	goto cf
gR:
	jX = g
	goto gS
cg:
	m.StepsLeft = b - 1
	Fn5051(m, dP, 25188208, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.G1
	if u0 == 1 {
		k = dP
		l = aG
		n = c
		o = f3
		p = ay
		q = aH
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = f4
		B = I
		C = aI
		D = K
		E = J
		F = L
		G = 25
		goto a
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	f6 = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if R != f6 {
		u3 = *(*int32)(unsafe.Add(a, uint32(N)+24))
		dQ = u3
		dR = j1
		dS = f6
		goto cl
	}
	aR = cb
	ak = cc
	d1 = f5
	bd = j1
	an = f6
	ao = 0
	ch = cd
	ar = ce
	goto l
cm:
	dT = 0
	u5 = m.G1
	if u5 == 2 {
		goto gT
	}
	cf = dR
	dU = O
	a2 = dQ
	j2 = dT
	j3 = dT
	j4 = dT
gU:
	vg = m.G1
	if vg == 2 {
		goto gV
	}
	f7 = dT
gW:
	vn = m.G1
	if vn == 0 {
		goto gX
	}
	dV = j2
	cg = j3
	dW = j4
gY:
	vr = m.G1
	if vr == 0 {
		goto gZ
	}
	dX = a2
	dY = dV
g0:
	vu = m.G1
	j5 = 0
	if base.B2i32(vu == j5)|base.B2i32(f7 == j5) != 0 {
		goto g1
	}
	f8 = cf
g2:
	vx = m.G1
	if vx == 0 {
		goto g3
	}
	dZ = f8
	f9 = dX
	j6 = dY
g4:
	vy = m.G1
	if vy == 0 {
		goto g5
	}
	ga = f9
	gb = j6
g6:
	vz = m.G1
	if base.B2i32(vz == 0)|base.B2i32(f7 == 1) != 0 {
		goto g7
	}
	j9 = dZ
g8:
	vC = m.G1
	if vC == 0 {
		goto g9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	vM = m.G1
	if vM == 1 {
		k = cb
		l = cc
		n = c
		o = dQ
		p = dR
		q = dS
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = R
		y = g
		z = H
		A = cd
		B = I
		C = ce
		D = K
		E = J
		F = L
		G = 26
		goto a
	}
	d0 = gc
	goto cn
gT:
	u6 = m.G2
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u8 - 24
	u9 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(u9)))
	va = *(*int32)(unsafe.Add(a, uint32(bG)))
	vb = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	vc = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	ve = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	vf = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	cf = va
	dU = vf
	a2 = vb
	j2 = vc
	j3 = vd
	j4 = ve
	goto gU
V:
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = kd
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH + 4
	vI = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(vI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ka
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = kb
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = kc
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = dW
	vJ = m.G2
	vK = m.G2
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	*(*int32)(unsafe.Add(a, uint32(vJ))) = vL + 24
	gc = 0
	goto t
gV:
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj - 4
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	f7 = vm
	goto gW
gX:
	vo = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	vp = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	dV = base.B2i32(vq&32 == 0)
	cg = vo
	dW = vp
	goto gY
gZ:
	if dV != 0 {
		dZ = cf
		f9 = a2
		j6 = dV
		goto g4
	}
	vs = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	vt = *(*int32)(unsafe.Add(a, uint32(a2+48)))
	dX = vt
	dY = vs
	goto g0
g1:
	m.StepsLeft = b - 1
	vv = Fn8794(m, cf, dU, dW, cg, dY, dX)
	a = m.M
	b = m.StepsLeft
	vw = m.G1
	if vw == 1 {
		ka = cf
		kb = dX
		kc = dY
		kd = 0
		goto V
	}
	f8 = vv
	goto g2
g3:
	gc = f8
	goto t
g5:
	j7 = f9 + 36
	ga = j7
	gb = j7 + cg<<2
	goto g6
g7:
	m.StepsLeft = b - 1
	vA = Fn8794(m, dZ, dU, dW, cg, ga, gb)
	a = m.M
	b = m.StepsLeft
	j8 = 1
	vB = m.G1
	if vB == j8 {
		ka = dZ
		kb = ga
		kc = gb
		kd = j8
		goto V
	}
	j9 = vA
	goto g8
g9:
	gc = j9
	goto t
co:
	vO = base.B2i32(0 <= R)
	if 0 <= R {
		aR = cb
		ak = cc
		d1 = vO
		bd = d0
		an = dS
		ao = R
		ch = cd
		ar = ce
		goto l
	}
	ke = *(*int32)(unsafe.Add(a, uint32(N)+28))
	kf = ke
	kg = base.B2i32(d0 != ke)
	goto cp
cq:
	d2 = d1
	goto cr
cs:
	if d2 != 0 {
		d5 = d2
		aA = ch
		goto cw
	}
	if h == 0 {
		goto ha
	}
	vR = *(*int32)(unsafe.Add(a, uint32(h+68)))
	kh = vR & 16777215
hb:
	d3 = aR - I
	d4 = kh
	goto ct
ha:
	kh = 0
	goto hb
cu:
	m.StepsLeft = b - 1
	vT = Fn9621(m, j, Q, d3, d4, 0)
	a = m.M
	b = m.StepsLeft
	vU = m.G1
	if vU == 1 {
		k = aR
		l = ak
		n = c
		o = d3
		p = bd
		q = an
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = d4
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 27
		goto a
	}
	ki = vT
	goto cv
cx:
	m.StepsLeft = b - 1
	vW = Fn9623(m, j, bd)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		k = aR
		l = ak
		n = c
		o = d5
		p = bd
		q = an
		r = d
		s = e
		t = h
		u = Q
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 28
		goto a
	}
	au = vW
	goto cy
cz:
	d6 = aR
	goto cA
cB:
	if d6 != 0 {
		kq = d6
		aS = ak
		kr = d5
		ks = Q
		goto cL
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	v0 = base.B2i32(d7 <= ak)
	if d7 <= ak {
		bI = d7
		bJ = ak
		gk = v0
		a3 = Q
		goto x
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if v1&32 != 0 {
		goto hc
	}
	d8 = g
hd:
	d9 = d7 + d8
	gd = d8
	ea = ak + d8
	goto cC
hc:
	v2 = *(*int32)(unsafe.Add(a, uint32(g)))
	d8 = v2
	goto hd
cD:
	v4 = m.G1
	if v4 == 2 {
		goto he
	}
	eb = ea
	gf = d9
	gg = h
hf:
	wc = m.G1
	wd = m.G1
	if wd == 2 {
		goto hg
	}
	kj = 0
hh:
	if base.B2i32(wc == 0)|base.B2i32(kj == 0) != 0 {
		goto hi
	}
	kk = eb
hj:
	wm = m.G1
	if wm == 0 {
		goto hk
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ww = m.G1
	if ww == 1 {
		k = d9
		l = ak
		n = c
		o = gd
		p = au
		q = an
		r = d
		s = e
		t = h
		u = ea
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 29
		goto a
	}
	ci = kl
	goto cE
he:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 12
	v8 = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(v8)))
	v9 = *(*int32)(unsafe.Add(a, uint32(ge)))
	wa = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	eb = v9
	gf = wa
	gg = wb
	goto hf
hl:
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	*(*int32)(unsafe.Add(a, uint32(wo))) = 0
	wp = m.G2
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = wr + 4
	ws = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = eb
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(gh)+8)) = gg
	wt = m.G2
	wu = m.G2
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wv + 12
	kl = 0
	goto W
hg:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 4
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	kj = wj
	goto hh
hi:
	m.StepsLeft = b - 1
	wk = Fn8923(m, eb, gf, gg)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		goto hl
	}
	kk = wk
	goto hj
hk:
	kl = kk
	goto W
cF:
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if wy&32 != 0 {
		goto hm
	}
	km = g
hn:
	if h == 0 {
		goto ho
	}
	wA = *(*int32)(unsafe.Add(a, uint32(h+68)))
	kn = wA & 16777215
hp:
	ec = km + ak
	ed = kn
	goto cG
hm:
	wz = *(*int32)(unsafe.Add(a, uint32(g)))
	km = wz
	goto hn
ho:
	kn = 0
	goto hp
cH:
	m.StepsLeft = b - 1
	wC = Fn9621(m, au, ec, ci, ed, 0)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		k = ci
		l = ak
		n = c
		o = ec
		p = au
		q = an
		r = d
		s = e
		t = h
		u = ed
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 30
		goto a
	}
	ko = wC
	goto cI
cJ:
	kp = ak
	goto cK
cM:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if wG&32 != 0 {
		goto hq
	}
	kt = g
hr:
	ku = kt + aS
	gi = *(*int32)(unsafe.Add(a, uint32(K)))
	kv = base.B2i32(gi < aS)
	if gi < aS {
		bI = gi
		bJ = aS
		gk = kv
		a3 = ku
		goto x
	}
	if an&1 != 0 {
		goto hs
	}
ht:
	ee = N + 24
	gj = kv
	ef = ku
	goto cN
hq:
	wH = *(*int32)(unsafe.Add(a, uint32(g)))
	kt = wH
	goto hr
hs:
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 2
	goto ht
cO:
	m.StepsLeft = b - 1
	wJ = Fn9842(m, e, O, aS, ao, ee)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		k = ee
		l = aS
		n = c
		o = gj
		p = au
		q = an
		r = d
		s = e
		t = h
		u = ef
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 31
		goto a
	}
	cj = wJ
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(N))) = N + 24
	kw = base.B2i32(0 <= cj)
	if 0 <= cj {
		dr = cj
		fk = aS
		fl = kw
		fm = au
		aE = an
		Q = ef
		R = ao
		ab = aA
		iI = I
		ds = ar
		goto bm
	}
	kx = kw
	goto cR
cS:
	wN = *(*int32)(unsafe.Add(a, uint32(O+12)))
	ky = wN
	goto cT
cU:
	be = gk
	goto cV
cW:
	if be != 0 {
		kB = bI
		ck = bJ
		goto c0
	}
	if h == 0 {
		goto hu
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(h+68)))
	kz = wQ & 16777215
hv:
	eg = bI - bJ
	eh = kz
	goto cX
hu:
	kz = 0
	goto hv
cY:
	m.StepsLeft = b - 1
	wS = Fn9621(m, au, a3, eg, eh, 0)
	a = m.M
	b = m.StepsLeft
	wT = m.G1
	if wT == 1 {
		k = eg
		l = eh
		n = c
		o = be
		p = au
		q = an
		r = d
		s = e
		t = h
		u = a3
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 32
		goto a
	}
	kA = wS
	goto cZ
c1:
	ei = kB
	goto c2
c3:
	kC = 1
	m.StepsLeft = b - 1
	wW = Fn9842(m, e, O, I, kC, ei)
	a = m.M
	b = m.StepsLeft
	wX = m.G1
	if wX == kC {
		k = ei
		l = ck
		n = c
		o = be
		p = au
		q = an
		r = d
		s = e
		t = h
		u = a3
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 33
		goto a
	}
	kD = wW
	goto c4
c5:
	kE = base.B2i32(c == 0)
	if c == 0 {
		cl = kE
		cm = ck
		cn = c
		co = be
		bK = au
		cp = an
		cq = d
		cr = e
		cs = h
		ct = a3
		cu = f
		cv = j
		cw = ao
		cx = g
		cy = H
		cz = aA
		cA = I
		cB = ar
		cC = K
		cD = J
		cE = L
		goto f
	}
	gl = kE
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn9560(m, O, au)
	a = m.M
	b = m.StepsLeft
	w0 = m.G1
	if w0 == 1 {
		k = gl
		l = ck
		n = c
		o = be
		p = au
		q = an
		r = d
		s = e
		t = h
		u = a3
		v = f
		w = j
		x = ao
		y = g
		z = H
		A = aA
		B = I
		C = ar
		D = K
		E = J
		F = L
		G = 34
		goto a
	}
	goto c8
c9:
	kF = au
	goto da
db:
	m.G0 = N + 32
	m.StepsLeft = b
	return bK
dc:
	w4 = *(*int32)(unsafe.Add(a, _consts[43]))
	gI = w4
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5051(m, gI, 25291809, 0)
	a = m.M
	b = m.StepsLeft
	w6 = m.G1
	if w6 == 1 {
		k = gI
		l = gn
		n = gp
		o = gq
		p = gr
		q = gs
		r = gt
		s = gu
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
		E = gG
		F = gH
		G = 35
		goto a
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, lB, lC, lD, lE, lF, N, lG, lH, lI, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, c, d, cr, v, cs, hg, hh, ct, cu, cv, A int32
	var w, cw, B, lU, lV, lW, lX, lY, lZ, l4, f, l5, l6, hi, bJ, e int32
	var l7, hj, l8, hk, eU, l9, ma, mb, mc, md, me, mf, aa, mg, mh, mi int32
	var mj, mk, ml, mm, cx, mn, eV, mo, hl, hm, hn, mp, mq, ho, cy, mr int32
	var hp, ms, mt, cz, mu, hq, mv, mw, cA, mx, hr, my, mz, eW, eX, mA int32
	var mB, mC, mD, mE, hs, mF, mG, mH, mI, mJ, mK, mL, ht, hu, y, hv int32
	var x, eY, cB, aF, G, mM, cC, mN, mO, hw, mP, at, mQ, cD, mR, hx int32
	var mS, bK, bL, mT, hy, mU, hz, mV, mW, aG, mX, mY, cE, hA, hB, hC int32
	var hD, aH, bb, mZ, aI, eZ, cF, m0, cG, e0, hE, hF, hG, hH, hI, ab int32
	var ac, T, U, m1, m2, m3, bM, cH, m4, m5, m6, ad, m7, cI, cJ, e1 int32
	var hJ, hK, e2, bc, cK, m8, hL, m9, na, nb, nc, nd, hM, ne, nf, e3 int32
	var e4, ng, nh, ni, nj, nk, nl, nm, e5, nn, no, bd, np, hN, nq, nr int32
	var e6, ns, hO, nt, nu, hP, nv, hQ, hR, nw, hS, hT, nx, ny, nz, nA int32
	var nB, nC, hU, nD, nE, nF, hV, nG, cL, nH, cM, nI, nJ, nK, nL, nM int32
	var cN, nN, nO, nP, nQ, cO, hW, hX, hY, nR, nS, nT, nU, nV, nW, nX int32
	var e7, nY, nZ, e8, cP, cQ, e9, n0, hZ, n1, n2, cR, n3, n4, h0, h1 int32
	var n5, n6, h2, n7, h3, h4, n8, h5, h6, n9, oa, ob, oc, od, oe, cS int32
	var of, og, oh, h7, oi, cT, oj, cU, ok, bN, ol, om, on, oo, op, aJ int32
	var oq, or, os, ot, ou, ov, ow, fa, bO, fb, be, h8, h9, fc, ox, oy int32
	var oz, oA, oB, oC, oD, cV, oE, oF, ia, oG, oH, fd, bf, oI, oJ, cW int32
	var oK, ib, oL, oM, cX, oN, oO, cY, oP, oQ, ic, oR, fe, oS, ff, oT int32
	var id, fg, oU, oV, oW, fh, fi, fj, fk, fl, oX, oY, oZ, o0, o1, o2 int32
	var aK, o3, o4, o5, o6, o7, o8, o9, ie, cZ, X, fm, ae, pa, ig, al int32
	var au, pb, pc, ih, pd, pe, aL, fn, pf, bP, ii, ij, pg, ph, ik, il int32
	var pi, c0, im, pj, in, io, pk, ip, pl, c1, pm, fo, fp, iq, ir, fq int32
	var bg, pn, fr, po, pp, pq, pr, ps, is, pt, pu, it, iu, pv, pw, px int32
	var py, pz, pA, pB, iv, pC, pD, iw, pE, c2, c3, pF, pG, ix, c4, pH int32
	var iy, pI, pJ, iz, fs, pK, pL, pM, pN, pO, pP, pQ, iA, pR, pS, pT int32
	var iB, pU, am, pV, pW, iC, pX, iD, bh, c5, pY, c6, pZ, p0, c7, bQ int32
	var bR, p1, p2, p3, c8, p4, iE, p5, iF, iG, bi, c9, da, db, iH, p6 int32
	var iI, ft, dc, dd, de, df, p7, p8, p9, qa, qb, bS, fu, fv, bT, dg int32
	var bU, bV, bW, bX, qc, fw, qd, qe, qf, qg, qh, iJ, qi, qj, iK, iL int32
	var qk, ql, qm, qn, qo, qp, qq, iM, qr, qs, iN, qt, dh, di, qu, qv int32
	var iO, dj, qw, iP, qx, qy, iQ, fx, qz, qA, qB, qC, qD, qE, qF, iR int32
	var qG, qH, qI, iS, qJ, an, qK, qL, qM, qN, iT, bj, dk, qO, dl, qP int32
	var qQ, dm, bY, bZ, qR, qS, qT, dn, qU, iU, qV, iV, iW, do, bk, dp int32
	var dq, qW, iX, iY, iZ, i0, O, bl, J, fy, aM, ao, L, af, dr, qX int32
	var ds, qY, qZ, fz, H, q0, i1, fA, q1, fB, q2, q3, q4, q5, q6, i2 int32
	var q7, q8, i3, i4, q9, ra, rb, rc, rd, re, rf, i5, rg, rh, i6, ri int32
	var dt, du, rj, rk, i7, dv, rl, i8, rm, rn, i9, fC, ro, rp, rq, rr int32
	var rs, rt, ru, ja, rv, rw, rx, jb, ry, ap, rz, rA, rB, rC, jc, bm int32
	var dw, rD, dx, rE, rF, dy, b0, b1, rG, rH, rI, dz, rJ, jd, rK, je int32
	var jf, dA, bn, dB, dC, rL, jg, jh, ji, jj, fD, b2, b3, dD, rM, aN int32
	var rN, jk, jl, jm, jn, V, dE, jo, fE, dF, b4, rO, rP, fF, R, rQ int32
	var fG, jp, jq, fH, bo, rR, fI, rS, rT, rU, rV, rW, jr, rX, rY, js int32
	var jt, rZ, r0, r1, r2, r3, r4, r5, ju, r6, r7, jv, r8, dG, dH, r9 int32
	var sa, jw, dI, sb, jx, sc, sd, jy, fJ, se, sf, sg, sh, si, sj, sk int32
	var jz, sl, sm, sn, jA, so, aq, sp, sq, sr, ss, jB, bp, dJ, st, dK int32
	var su, sv, dL, b5, b6, sw, sx, sy, dM, sz, sA, jC, bq, dN, dO, dP int32
	var jD, sB, jE, b7, ar, as, b8, sC, br, jF, fK, fL, b9, aO, sD, jG int32
	var fM, sE, dQ, sF, sG, sH, sI, sJ, dR, sK, sL, sM, sN, dS, jH, jI int32
	var jJ, sO, sP, sQ, sR, sS, sT, sU, fN, sV, sW, fO, dT, dU, fP, sX int32
	var jK, sY, sZ, dV, s0, s1, jL, jM, s2, s3, jN, s4, jO, jP, s5, jQ int32
	var jR, s6, s7, s8, s9, ta, tb, dW, tc, td, te, jS, tf, bs, tg, jT int32
	var th, ti, tj, tk, tl, jU, tm, tn, fQ, fR, to, tp, tq, tr, ts, tt int32
	var tu, fS, tv, tw, bt, tx, jV, ty, tz, fT, tA, jW, tB, tC, jX, tD int32
	var jY, jZ, tE, j0, j1, tF, tG, tH, tI, tJ, tK, j2, tL, tM, tN, j3 int32
	var tO, dX, tP, tQ, dY, tR, dZ, tS, tT, tU, tV, tW, d0, tX, tY, tZ int32
	var t0, d1, j4, j5, j6, t1, t2, t3, t4, t5, t6, t7, fU, t8, t9, fV int32
	var d2, d3, fW, ua, j7, ub, uc, d4, ud, ue, j8, j9, uf, ug, ka, uh int32
	var kb, kc, ui, kd, ke, uj, uk, ul, um, un, uo, d5, up, uq, ur, kf int32
	var us, d6, ut, d7, uu, ca, uv, uw, ux, uy, uz, aP, uA, uB, uC, uD int32
	var uE, uF, uG, fX, cb, fY, bu, kg, kh, fZ, uH, uI, uJ, uK, uL, uM int32
	var uN, d8, uO, uP, ki, uQ, uR, f0, bv, uS, uT, d9, uU, kj, uV, uW int32
	var ea, uX, uY, eb, uZ, u0, kk, u1, f1, u2, f2, u3, kl, f3, u4, u5 int32
	var u6, f4, f5, f6, f7, f8, u7, u8, u9, va, vb, vc, aQ, vd, ve, vf int32
	var vg, aR, ag, aS, I, Y, C, D, E, z, F, vh, km, vi, ec, aT int32
	var vj, vk, ed, vl, ee, vm, cc, vn, vo, vp, vq, vr, ef, vs, vt, vu int32
	var vv, eg, kn, ko, kp, vw, vx, vy, vz, vA, vB, vC, kq, vD, vE, f9 int32
	var kr, ks, kt, ku, kv, vF, eh, vG, kw, ei, kx, ej, vH, ky, vI, kz int32
	var kA, kB, kC, kD, vJ, ga, gb, vK, kE, gc, vL, vM, vN, vO, vP, vQ int32
	var vR, vS, ek, vT, vU, vV, vW, kF, vX, vY, cd, vZ, v0, v1, aU, v2 int32
	var aV, v3, v4, v5, Z, v6, v7, av, v8, kG, v9, wa, gd, wb, kH, wc int32
	var kI, el, em, wd, en, we, eo, wf, wg, wh, wi, wj, ce, wk, wl, wm int32
	var wn, wo, cf, bw, kJ, kK, ge, wp, wq, wr, ws, wt, wu, wv, ep, ww int32
	var wx, kL, wy, wz, gf, aw, wA, eq, wB, kM, wC, wD, er, wE, wF, es int32
	var wG, wH, kN, wI, gg, wJ, wK, wL, gh, gi, gj, wM, kO, wN, wO, wP int32
	var gk, gl, gm, gn, gp, wQ, wR, wS, wT, wU, wV, cg, wW, wX, wY, wZ int32
	var kP, w0, kQ, et, eu, w1, w2, ev, w3, w4, w5, w6, w7, ch, w8, w9 int32
	var xa, xb, xc, ci, bx, kR, kS, gq, xd, xe, xf, xg, xh, xi, xj, ew int32
	var xk, xl, kT, xm, xn, gr, ax, xo, ex, xp, kU, xq, xr, ey, xs, xt int32
	var ez, xu, xv, kV, xw, gs, xx, xy, xz, gt, gu, gv, xA, kW, xB, xC int32
	var xD, gw, gx, gy, gz, gA, xE, xF, xG, xH, xI, xJ, cj, xK, xL, xM int32
	var xN, xO, kX, eA, gB, xP, kY, kZ, k0, aW, eB, k1, ay, az, xQ, ck int32
	var xR, xS, gC, xT, cl, eC, gD, xU, gE, xV, xW, xX, xY, xZ, gF, x0 int32
	var x1, x2, eD, k2, k3, x3, x4, x5, x6, x7, x8, x9, gG, ya, yb, k4 int32
	var k5, yc, eE, by, yd, k6, ye, yf, gH, yg, yh, yi, yj, k7, yk, yl int32
	var k8, k9, ym, yn, yo, yp, yq, yr, gI, ys, yt, yu, yv, yw, yx, eF int32
	var aA, aB, bz, aC, yy, yz, la, yA, eG, yB, lb, yC, gJ, yD, yE, yF int32
	var yG, yH, gK, yI, yJ, yK, cm, lc, ld, yL, yM, yN, yO, yP, yQ, yR int32
	var gL, yS, gM, yT, yU, gN, yV, gO, gP, yW, le, lf, yX, yY, gQ, yZ int32
	var y0, y1, lg, y2, lh, li, y3, y4, y5, y6, y7, y8, gR, y9, za, zb int32
	var zc, zd, ze, zf, lj, zg, zh, lk, ll, eH, cn, eI, co, zi, lm, zj int32
	var zk, gS, zl, P, S, ln, ah, ai, aj, K, ak, zm, gT, zn, zo, zp int32
	var eJ, zq, zr, zs, eK, zt, lo, zu, zv, cp, zw, lp, zx, zy, zz, gU int32
	var zA, aX, zB, zC, eL, zD, zE, zF, cq, zG, zH, zI, lq, aY, zJ, lr int32
	var aZ, zK, gV, gW, eM, zL, zM, bA, bB, bC, bD, bE, bF, bG, bH, zN int32
	var ls, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, zO, zP, eN int32
	var zQ, zR, zS, aD, a0, aE, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var zT, g9, zU, zV, zW, zX, zY, eO, zZ, z0, z1, z2, bI, eP, ha, lt int32
	var z3, z4, z5, z6, z7, z8, z9, hb, Aa, hc, Ab, eQ, eR, lu, Ac, lv int32
	var Ad, eS, hd, Ae, lw, Af, Ag, he, Ah, Ai, hf, Aj, lx, Ak, Al, ly int32
	var lz, lA, Am, An, Ao, Ap, Aq, Ar, eT, As, At, Au, Av, Aw, g, h int32
	var i, j, k, l, n, o, p, q, r, s, t, u, Ax, Ay, Az, AA int32
	var AB, AC, Q, AD, AE, AF int32
	_, _, _ = wN, xB, y1
	W = 0
	lB = m.G1
	if lB == 2 {
		goto an
	}
	c = l0
	d = l1
	cr = l2
	v = l3
	cs = W
	hg = W
	hh = W
	ct = W
	cu = W
	cv = W
	A = W
	w = W
	cw = W
	B = W
ao:
	lU = m.G1
	if lU == 2 {
		goto ap
	}
	f = W
aq:
	l5 = m.G1
	if l5 == 0 {
		goto ar
	}
	bJ = hg
	e = hh
as:
	l7 = m.G1
	if bJ != 0 {
		goto at
	}
	hj = 1
au:
	if hj != 0 {
		goto av
	}
	ls = c
	gX = d
	gY = cr
	gZ = v
	g0 = cs
	g1 = bJ
	g2 = ct
	g3 = cu
	g4 = cv
	g5 = A
	g6 = w
	g7 = cw
	g8 = B
aw:
	zO = m.G1
	if zO == 0 {
		goto ax
	}
	eN = ls
ay:
	zQ = m.G1
	if base.B2i32(zQ == 0)|base.B2i32(f == 32) != 0 {
		goto az
	}
aA:
	zS = m.G1
	if zS == 0 {
		goto aB
	}
	aD = eN
	a0 = gX
	aE = gY
	a1 = gZ
	a2 = g0
	a3 = g1
	a4 = g2
	a5 = g3
	a6 = g4
	a7 = g5
	a8 = g6
	a9 = g7
	ba = g8
b:
	zT = m.G1
	if base.B2i32(zT == 0)|base.B2i32(f == 33) != 0 {
		goto aC
	}
aD:
	Aw = m.G1
	if Aw == 0 {
		goto aE
	}
	m.StepsLeft = b
	return
an:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 56
	lF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(N)))
	lH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(N)+20))
	lL = *(*int32)(unsafe.Add(a, uint32(N)+24))
	lM = *(*int32)(unsafe.Add(a, uint32(N)+28))
	lN = *(*int32)(unsafe.Add(a, uint32(N)+32))
	lO = *(*int32)(unsafe.Add(a, uint32(N)+36))
	lP = *(*int32)(unsafe.Add(a, uint32(N)+40))
	lQ = *(*int32)(unsafe.Add(a, uint32(N)+44))
	lR = *(*int32)(unsafe.Add(a, uint32(N)+48))
	lS = *(*int32)(unsafe.Add(a, uint32(N)+52))
	lT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = lG
	d = lT
	cr = lH
	v = lI
	cs = lJ
	hg = lK
	hh = lL
	ct = lM
	cu = lN
	cv = lO
	A = lP
	w = lQ
	cw = lR
	B = lS
	goto ao
a:
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Ay))) = u
	Az = m.G2
	AA = m.G2
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	*(*int32)(unsafe.Add(a, uint32(Az))) = AB + 4
	AC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = t
	AD = m.G2
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF + 56
	m.StepsLeft = b
	return
ap:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	f = l4
	goto aq
ar:
	l6 = m.G0
	hi = l6 - 80
	m.G0 = hi
	bJ = base.B2i32(c == 2)
	e = hi
	goto as
at:
	hj = l7
	goto au
av:
	l8 = m.G1
	hk = 0
	if base.B2i32(l8 == hk)|base.B2i32(f == hk) != 0 {
		goto aF
	}
aG:
	mL = m.G1
	if mL == 0 {
		goto aH
	}
	ht = bJ
	hu = cw
aI:
	y = cr
	hv = cs
	x = ht
	eY = ct
	cB = cu
	aF = cv
	G = hu
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mM = m.G1
	if mM != 0 {
		goto aK
	}
	cC = e + 72
aL:
	mN = m.G1
	if base.B2i32(mN == 0)|base.B2i32(f == 1) != 0 {
		goto aM
	}
	at = eY
aN:
	mQ = m.G1
	if mQ != 0 {
		goto aO
	}
	cD = base.B2i32(at == 0)
aP:
	mR = m.G1
	if mR == 0 {
		goto aQ
	}
	bK = cD
	bL = cB
aR:
	mT = m.G1
	if bK != 0 {
		goto aS
	}
	hy = 1
aT:
	if hy != 0 {
		goto aU
	}
	hD = bK
	aH = at
	bb = bL
aV:
	mZ = m.G1
	if mZ == 0 {
		goto aW
	}
	hG = hD
	hH = bb
	hI = aF
aX:
	ab = hG
	ac = aH
	T = hH
	U = hI
c:
	m1 = m.G1
	if m1 == 0 {
		goto aY
	}
	bM = ab
	cH = ac
aZ:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(f == 3) != 0 {
		goto a0
	}
	ad = cH
a1:
	m7 = m.G1
	if m7 == 0 {
		goto a2
	}
	e2 = bM
	bc = T
	cK = U
a3:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(f == 4) != 0 {
		goto a4
	}
	cL = e2
a5:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(f == 5) != 0 {
		goto a6
	}
	cT = cK
a7:
	oj = m.G1
	if oj == 0 {
		goto a8
	}
	cU = cL
a9:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(f == 6) != 0 {
		goto ba
	}
bb:
	o7 = m.G1
	if o7 == 0 {
		goto bc
	}
	ie = cU
bd:
	cZ = ie
	X = ad
	fm = bc
	ae = cT
s:
	pa = m.G1
	if pa == 0 {
		goto be
	}
	al = cZ
	au = fm
bf:
	pb = m.G1
	if pb == 0 {
		goto bg
	}
	c1 = y
bh:
	pm = m.G1
	if pm == 0 {
		goto bi
	}
	fq = c1
	bg = au
bj:
	pn = m.G1
	if base.B2i32(pn == 0)|base.B2i32(f == 7) != 0 {
		goto bk
	}
	am = al
bl:
	pV = m.G1
	if pV == 0 {
		goto bm
	}
	bh = fq
	c5 = ae
bn:
	pY = m.G1
	if pY == 0 {
		goto bo
	}
	c7 = am
	bQ = bg
	bR = c5
bp:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(f == 8) != 0 {
		goto bq
	}
	c8 = c7
br:
	p4 = m.G1
	if p4 == 0 {
		goto bs
	}
	iF = bh
	iG = c8
bt:
	bi = iF
	c9 = iG
	da = bQ
	db = bR
g:
	if bi != 0 {
		goto bu
	}
	iH = x + 16
bv:
	p6 = m.G1
	if p6 != 0 {
		goto bw
	}
	iI = iH
bx:
	ft = bi
	dc = c9
	dd = da
	de = db
	df = iI
t:
	p7 = m.G1
	if p7 == 0 {
		goto by
	}
	bS = ft
	fu = dc
	fv = df
	bT = X
	dg = dd
	bU = de
	bV = A
	bW = G
	bX = B
bz:
	qc = m.G1
	if base.B2i32(qc == 0)|base.B2i32(f == 9) != 0 {
		goto bA
	}
	an = fu
bB:
	qK = m.G1
	if qK == 0 {
		goto bC
	}
	bj = fv
	dk = dg
bD:
	qO = m.G1
	if qO == 0 {
		goto bE
	}
	dm = an
	bY = dk
	bZ = bU
bF:
	qR = m.G1
	if base.B2i32(qR == 0)|base.B2i32(f == 10) != 0 {
		goto bG
	}
	dn = dm
bH:
	qU = m.G1
	if qU == 0 {
		goto bI
	}
	iV = dn
	iW = bj
bJ:
	do = iV
	bk = iW
	dp = bY
	dq = bZ
h:
	qW = m.G1
	if qW != 0 {
		goto bK
	}
	iX = c + 16
	if bk != 0 {
		goto bL
	}
	iY = iX
bM:
	iZ = iX
	i0 = iY
bN:
	O = bS
	bl = iZ
	J = bT
	fy = dp
	aM = dq
	ao = bV
	L = bW
	af = bX
	dr = i0
u:
	qX = m.G1
	if qX == 0 {
		goto bO
	}
	fz = dr
	H = fy
bP:
	q0 = m.G1
	if q0 == 0 {
		goto bQ
	}
	fA = fz
bR:
	q1 = m.G1
	if base.B2i32(q1 == 0)|base.B2i32(f == 11) != 0 {
		goto bS
	}
	ap = bl
bT:
	rz = m.G1
	if rz == 0 {
		goto bU
	}
	bm = fA
	dw = aM
bV:
	rD = m.G1
	if rD == 0 {
		goto bW
	}
	dy = ap
	b0 = dw
	b1 = w
bX:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(f == 12) != 0 {
		goto bY
	}
	dz = dy
bZ:
	rJ = m.G1
	if rJ == 0 {
		goto b0
	}
	je = dz
	jf = bm
b1:
	dA = je
	bn = jf
	dB = b0
	dC = b1
i:
	rL = m.G1
	if rL != 0 {
		goto b2
	}
	jg = c + 16
	if bn != 0 {
		goto b3
	}
	jh = jg
b4:
	ji = jg
	jj = jh
b5:
	fD = ji
	b2 = dB
	b3 = dC
	dD = jj
v:
	rM = m.G1
	if rM == 0 {
		goto b6
	}
	jm = fD
	jn = dD
	V = af
b7:
	dE = jm
	jo = jn
	fE = b2
	dF = ao
	b4 = b3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = m.G1
	if rO == 0 {
		goto b9
	}
	fF = dE
	R = jo
ca:
	rQ = m.G1
	if rQ == 0 {
		goto cb
	}
	fH = fF
	bo = fE
cc:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(f == 13) != 0 {
		goto cd
	}
	aq = dF
ce:
	sp = m.G1
	if sp == 0 {
		goto cf
	}
	bp = fH
	dJ = b4
cg:
	st = m.G1
	if st == 0 {
		goto ch
	}
	dL = bo
	b5 = aq
	b6 = dJ
ci:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(f == 14) != 0 {
		goto cj
	}
	dM = dL
ck:
	sz = m.G1
	if sz == 0 {
		goto cl
	}
	jC = bp
cm:
	bq = jC
	dN = dM
	dO = b5
	dP = b6
j:
	if bq != 0 {
		goto cn
	}
	jD = R + 16
co:
	sB = m.G1
	if sB != 0 {
		goto cp
	}
	jE = jD
cq:
	b7 = dN
	ar = dO
	as = dP
	b8 = jE
w:
	sC = m.G1
	if sC == 0 {
		goto cr
	}
	b9 = b8
	aO = b7
cs:
	sD = m.G1
	if sD == 0 {
		goto ct
	}
	fM = R
cu:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(f == 15) != 0 {
		goto cv
	}
	bs = fM
cw:
	tg = m.G1
	if base.B2i32(tg == 0)|base.B2i32(f == 16) != 0 {
		goto cx
	}
	dX = O
cy:
	tP = m.G1
	if tP == 0 {
		goto cz
	}
	dY = b9
cA:
	tR = m.G1
	if base.B2i32(tR == 0)|base.B2i32(f == 17) != 0 {
		goto cB
	}
	d6 = dY
cC:
	ut = m.G1
	if ut == 0 {
		goto cD
	}
	d7 = dX
cE:
	uu = m.G1
	if base.B2i32(uu == 0)|base.B2i32(f == 18) != 0 {
		goto cF
	}
cG:
	aR = d7
	ag = d6
	aS = bs
	I = J
	Y = H
	C = aO
	D = ar
	E = as
	z = L
	F = V
d:
	vh = m.G1
	if vh == 0 {
		goto cH
	}
	ec = aR
	aT = aS
cI:
	vj = m.G1
	if vj == 0 {
		goto cJ
	}
	ed = ec
cK:
	vl = m.G1
	if vl == 0 {
		goto cL
	}
	ee = ed
cM:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(f == 19) != 0 {
		goto cN
	}
cO:
	kF = ee
cP:
	vX = m.G1
	if vX == 0 {
		goto cQ
	}
	cd = kF
cR:
	vZ = m.G1
	if base.B2i32(vZ == 0)|base.B2i32(f == 20) != 0 {
		goto cS
	}
	aU = v
cT:
	v2 = m.G1
	if v2 != 0 {
		goto cU
	}
	aV = e + 56
cV:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(f == 21) != 0 {
		goto cW
	}
	Z = Y
cX:
	v6 = m.G1
	if v6 == 0 {
		goto cY
	}
	el = cd
	em = aT
cZ:
	wd = m.G1
	if wd == 0 {
		goto c0
	}
	en = el
c1:
	we = m.G1
	if base.B2i32(we == 0)|base.B2i32(f == 22) != 0 {
		goto c2
	}
c3:
	kP = en
c4:
	w0 = m.G1
	if w0 == 0 {
		goto c5
	}
	et = kP
	eu = em
c6:
	w1 = m.G1
	if w1 == 0 {
		goto c7
	}
c8:
	w2 = m.G1
	if base.B2i32(w2 == 0)|base.B2i32(f == 23) != 0 {
		goto c9
	}
x:
	xO = m.G1
	if xO == 0 {
		goto da
	}
	eA = et
	gB = eu
db:
	xP = m.G1
	if xP == 0 {
		goto dc
	}
	kZ = eA
	k0 = I
dd:
	aW = kZ
	eB = aU
	k1 = aV
	ay = gB
	az = k0
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xQ = m.G1
	if xQ == 0 {
		goto df
	}
	cl = eB
	eC = k1
	gD = ay
dg:
	xU = m.G1
	if base.B2i32(xU == 0)|base.B2i32(f == 24) != 0 {
		goto dh
	}
di:
	yw = m.G1
	if yw == 0 {
		goto dj
	}
	eF = aW
	aA = cl
	aB = eC
	bz = gD
	aC = az
k:
	yy = m.G1
	if yy == 0 {
		goto dk
	}
	eG = eF
dl:
	yB = m.G1
	if eG != 0 {
		goto dm
	}
	lb = 1
dn:
	if lb != 0 {
		goto do
	}
dp:
	zd = m.G1
	if zd == 0 {
		goto dq
	}
	eH = c
	cn = d
	eI = eG
	co = bz
dr:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(f == 26) != 0 {
		goto ds
	}
	gS = eH
dt:
	zl = m.G1
	if zl == 0 {
		bA = gS
		bB = cn
		bC = eI
		bD = aA
		bE = aB
		bF = co
		bG = aC
		bH = Z
		goto f
	}
	P = gS
	S = cn
	ln = eI
	ah = aA
	ai = aB
	aj = co
	K = aC
	ak = Z
du:
	zm = m.G1
	if zm != 0 {
		goto dv
	}
	gT = base.B2i32(P == 0)
dw:
	zn = m.G1
	if zn == 0 {
		goto dx
	}
	eJ = gT
dy:
	zq = m.G1
	if base.B2i32(zq == 0)|base.B2i32(f == 27) != 0 {
		goto dz
	}
	eK = eJ
dA:
	zt = m.G1
	if zt == 0 {
		goto dB
	}
	lo = eK
dC:
	zu = m.G1
	if zu == 0 {
		goto dD
	}
	cp = lo
dE:
	zw = m.G1
	if cp != 0 {
		goto dF
	}
	lp = 1
dG:
	if lp != 0 {
		goto dH
	}
	aX = P
dI:
	zB = m.G1
	if zB == 0 {
		goto dJ
	}
	eL = cp
dK:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(f == 29) != 0 {
		goto dL
	}
	cq = eL
dM:
	zG = m.G1
	if zG == 0 {
		goto dN
	}
dO:
	zH = m.G1
	if base.B2i32(zH == 0)|base.B2i32(f == 30) != 0 {
		goto dP
	}
dQ:
	lq = aX
	aY = cq
dR:
	zJ = m.G1
	if zJ == 0 {
		goto dS
	}
	gW = lq
	eM = aj
dT:
	zL = m.G1
	if base.B2i32(zL == 0)|base.B2i32(f == 31) != 0 {
		goto dU
	}
dV:
	bA = gW
	bB = S
	bC = aY
	bD = ah
	bE = ai
	bF = eM
	bG = K
	bH = ak
f:
	zN = m.G1
	if zN == 0 {
		goto dW
	}
	ls = bA
	gX = bB
	gY = bC
	gZ = bD
	g0 = bE
	g1 = bF
	g2 = bG
	g3 = bH
	g4 = C
	g5 = D
	g6 = E
	g7 = z
	g8 = F
	goto aw
aF:
	eU = 0
	l9 = m.G1
	if l9 == 2 {
		goto dX
	}
	aa = c
dY:
	mg = m.G1
	if mg == 2 {
		goto dZ
	}
	cx = eU
d0:
	mn = m.G1
	if mn != 0 {
		goto d1
	}
	eV = base.B2i32(aa == 0)
d2:
	mo = m.G1
	if mo == 0 {
		goto d3
	}
	hm = eV
	hn = eU
d4:
	mp = m.G1
	if mp == 0 {
		goto d5
	}
	cy = aa
d6:
	mr = m.G1
	hp = 0
	if base.B2i32(mr == hp)|base.B2i32(cx == hp) != 0 {
		goto d7
	}
d8:
	mt = m.G1
	if mt == 0 {
		goto d9
	}
	cz = cy
ea:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(cx == 1) != 0 {
		goto eb
	}
ec:
	mw = m.G1
	if mw == 0 {
		goto y
	}
	cA = cz
z:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(cx == 2) != 0 {
		goto ed
	}
ee:
	mz = m.G1
	if mz == 0 {
		goto ef
	}
y:
	mK = m.G1
	if mK == 1 {
		g = c
		h = d
		i = cr
		j = v
		k = cs
		l = bJ
		n = ct
		o = cu
		p = cv
		q = A
		r = w
		s = cw
		t = B
		u = 0
		goto a
	}
	goto aG
dX:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	aa = mf
	goto dY
l:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = eX
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	hs = 4
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + hs
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = eW
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + hs
	goto y
dZ:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	cx = mm
	goto d0
d1:
	eV = eU
	goto d2
d3:
	if eV != 0 {
		cA = aa
		goto z
	}
	if aa&3 != 0 {
		cA = aa
		goto z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aa)))
	hm = hl
	hn = base.B2i32(hl&2048 == 0)
	goto d4
d5:
	if hn != 0 {
		cz = aa
		goto ea
	}
	if hm&8223 == 8194 {
		goto eg
	}
	ho = aa
eh:
	cy = ho
	goto d6
eg:
	mq = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	ho = mq
	goto eh
d7:
	m.StepsLeft = b - 1
	Fn5195(m, cy)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		eW = cy
		eX = 0
		goto l
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	m.StepsLeft = b - 1
	Fn4378(m, cz)
	a = m.M
	b = m.StepsLeft
	hq = 1
	mv = m.G1
	if mv == hq {
		eW = cz
		eX = hq
		goto l
	}
	goto ec
ed:
	hr = 2
	m.StepsLeft = b - 1
	Fn5054(m, cA, hr)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		eW = cA
		eX = hr
		goto l
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ht = c
	hu = 0
	goto aI
aK:
	cC = hv
	goto aL
aM:
	m.StepsLeft = b - 1
	mO = Fn10913(m, x, y, cC, 0)
	a = m.M
	b = m.StepsLeft
	hw = 1
	mP = m.G1
	if mP == hw {
		g = c
		h = d
		i = y
		j = v
		k = cC
		l = x
		n = eY
		o = cB
		p = aF
		q = A
		r = w
		s = G
		t = B
		u = hw
		goto a
	}
	at = mO
	goto aN
aO:
	cD = cC
	goto aP
aQ:
	if cD != 0 {
		ab = cD
		ac = at
		T = cB
		U = aF
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(at+8)))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	bK = base.B2i32(mS&15 != 11)
	bL = hx
	goto aR
aS:
	hy = mT
	goto aT
aU:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(f == 2) != 0 {
		goto ei
	}
	aG = at
ej:
	mX = m.G1
	if mX == 0 {
		goto ek
	}
	hB = bK
	hC = bL
el:
	hD = hB
	aH = aG
	bb = hC
	goto aV
ei:
	hz = 2
	m.StepsLeft = b - 1
	mV = Fn10974(m, hz, at, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		g = c
		h = d
		i = y
		j = v
		k = bK
		l = x
		n = at
		o = bL
		p = aF
		q = A
		r = w
		s = G
		t = B
		u = hz
		goto a
	}
	aG = mV
	goto ej
ek:
	mY = base.B2i32(aG == 0)
	if aG == 0 {
		ab = mY
		ac = aG
		T = bL
		U = aF
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	hA = base.B2i32(cE == 0)
	if cE == 0 {
		ab = hA
		ac = aG
		T = cE
		U = aF
		goto c
	}
	hB = hA
	hC = cE
	goto el
aW:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	eZ = aI&15 - 7
	switch eZ {
	case 0:
		ab = aI
		ac = aH
		T = bb
		U = eZ
		goto c
	default:
		cZ = aI
		X = aH
		fm = bb
		ae = eZ
		goto s
	case 4:
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m0 = base.B2i32(cF == 0)
	if cF == 0 {
		ab = aI
		ac = aH
		T = cF
		U = m0
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	e0 = base.B2i32(cG == 0)
	if cG == 0 {
		ab = aI
		ac = aH
		T = cG
		U = e0
		goto c
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	hF = base.B2i32(hE&15 != 7)
	if hE&15 != 7 {
		cZ = aI
		X = aH
		fm = hF
		ae = e0
		goto s
	}
	hG = aI
	hH = hF
	hI = e0
	goto aX
aY:
	if x == 0 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = ab
		a3 = x
		a4 = ac
		a5 = T
		a6 = U
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	if x&3 != 0 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = ab
		a3 = x
		a4 = ac
		a5 = T
		a6 = U
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if m2&31 != 3 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = ab
		a3 = x
		a4 = ac
		a5 = T
		a6 = U
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	m3 = *(*int32)(unsafe.Add(a, _consts[44]))
	bM = m3
	cH = e + 72
	goto aZ
a0:
	m.StepsLeft = b - 1
	m5 = Fn10913(m, bM, y, cH, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		g = c
		h = d
		i = y
		j = v
		k = bM
		l = x
		n = cH
		o = T
		p = U
		q = A
		r = w
		s = G
		t = B
		u = 3
		goto a
	}
	ad = m5
	goto a1
a2:
	if ad == 0 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = bM
		a3 = x
		a4 = ad
		a5 = T
		a6 = U
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	cI = ad + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e1 = base.B2i32(cJ == 0)
	if cJ == 0 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = cJ
		a3 = x
		a4 = ad
		a5 = cI
		a6 = e1
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	hK = base.B2i32(hJ&15 == 7)
	if hJ&15 == 7 {
		aD = c
		a0 = d
		aE = y
		a1 = v
		a2 = hK
		a3 = x
		a4 = ad
		a5 = cI
		a6 = e1
		a7 = A
		a8 = w
		a9 = G
		ba = B
		goto b
	}
	e2 = hK
	bc = cI
	cK = e1
	goto a3
a4:
	hL = 0
	m9 = m.G1
	if m9 == 2 {
		goto em
	}
	e3 = y
	e4 = hL
en:
	ng = m.G1
	if ng == 2 {
		goto eo
	}
	e5 = hL
ep:
	nn = m.G1
	if nn == 0 {
		goto eq
	}
	bd = e3
er:
	np = m.G1
	hN = 0
	if base.B2i32(np == hN)|base.B2i32(e5 == hN) != 0 {
		goto es
	}
	e6 = e4
et:
	ns = m.G1
	if e6 != 0 {
		goto eu
	}
	hO = 1
ev:
	if hO != 0 {
		goto ew
	}
	hR = bd
ex:
	nw = m.G1
	if nw == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nG = m.G1
	if nG == 1 {
		g = c
		h = d
		i = y
		j = v
		k = e2
		l = x
		n = ad
		o = bc
		p = cK
		q = A
		r = w
		s = G
		t = B
		u = 4
		goto a
	}
	cL = hV
	goto a5
em:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 8
	nd = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(hM)))
	nf = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	e3 = ne
	e4 = nf
	goto en
B:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = hT
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = bd
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = hS
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 8
	hV = 0
	goto A
eo:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	e5 = nm
	goto ep
eq:
	m.StepsLeft = b - 1
	no = Fn9949(m, e3)
	a = m.M
	b = m.StepsLeft
	bd = no
	goto er
es:
	m.StepsLeft = b - 1
	nq = Fn9671(m, bd)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		hS = e4
		hT = 0
		goto B
	}
	e6 = nq
	goto et
eu:
	hO = ns
	goto ev
ew:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(e5 == 1) != 0 {
		goto ez
	}
	hQ = bd
eA:
	hR = hQ
	goto ex
ez:
	m.StepsLeft = b - 1
	nu = Fn9656(m, bd)
	a = m.M
	b = m.StepsLeft
	hP = 1
	nv = m.G1
	if nv == hP {
		hS = e6
		hT = hP
		goto B
	}
	hQ = nu
	goto eA
ey:
	hV = hR
	goto A
a6:
	cM = 0
	nI = m.G1
	if nI == 2 {
		goto eB
	}
	cO = c
	hW = cM
	hX = cM
	hY = cM
eC:
	nR = m.G1
	if nR == 2 {
		goto eD
	}
	e7 = cM
eE:
	nY = m.G1
	if nY == 0 {
		goto eF
	}
	cP = hW
	cQ = hX
	e9 = hY
eG:
	n0 = m.G1
	hZ = 0
	if base.B2i32(n0 == hZ)|base.B2i32(e7 == hZ) != 0 {
		goto eH
	}
	cR = cO
eI:
	n3 = m.G1
	n4 = m.G1
	if n4 != 0 {
		goto eJ
	}
	h0 = base.B2i32(cR == 2)
eK:
	if h0 != 0 {
		goto eL
	}
	h1 = 1
eM:
	if h1 != 0 {
		goto eN
	}
	h4 = cP
eO:
	n8 = m.G1
	if n8 == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oi = m.G1
	if oi == 1 {
		g = c
		h = d
		i = y
		j = v
		k = cL
		l = x
		n = ad
		o = bc
		p = cK
		q = A
		r = w
		s = G
		t = B
		u = 5
		goto a
	}
	cT = h7
	goto a7
eB:
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL - 16
	nM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = *(*int32)(unsafe.Add(a, uint32(cN)))
	nO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	nQ = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cO = nN
	hW = nP
	hX = nQ
	hY = nO
	goto eC
D:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = h6
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = h5
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = cP
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 16
	h7 = 0
	goto C
eD:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	e7 = nX
	goto eE
eF:
	nZ = m.G0
	e8 = nZ - 16
	m.G0 = e8
	cP = 2
	cQ = e8 + 15
	e9 = e8
	goto eG
eH:
	m.StepsLeft = b - 1
	n1 = Fn10575(m, cO, cQ, 4932)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		h5 = cO
		h6 = 0
		goto D
	}
	cR = n1
	goto eI
eJ:
	h0 = cQ
	goto eK
eL:
	h1 = n3
	goto eM
eN:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(e7 == 1) != 0 {
		goto eQ
	}
	h3 = cP
eR:
	h4 = h3
	goto eO
eQ:
	m.StepsLeft = b - 1
	n6 = Fn9529(m, cR)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	n7 = m.G1
	if n7 == h2 {
		h5 = cR
		h6 = h2
		goto D
	}
	h3 = n6
	goto eR
eP:
	m.G0 = e9 + 16
	h7 = h4
	goto C
a8:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cL
	cU = e + 48
	goto a9
ba:
	bN = 0
	ol = m.G1
	if ol == 2 {
		goto eS
	}
	fa = 25338863
	bO = 25371010
	fb = bN
	be = cU
	h8 = bN
	h9 = bN
	fc = bN
eT:
	ox = m.G1
	if ox == 2 {
		goto eU
	}
	cV = bN
eV:
	oE = m.G1
	if oE == 0 {
		goto eW
	}
	fd = h8
	bf = h9
eX:
	oI = m.G1
	if oI == 0 {
		goto eY
	}
	cW = fd
eZ:
	oK = m.G1
	ib = 0
	if base.B2i32(oK == ib)|base.B2i32(cV == ib) != 0 {
		goto e0
	}
	cX = cW
e1:
	oN = m.G1
	if oN == 0 {
		goto e2
	}
	cY = fc
e3:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(cV == 1) != 0 {
		goto e4
	}
	fe = be
e5:
	oS = m.G1
	if oS == 0 {
		goto e6
	}
	fg = bO
e7:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(cV == 2) != 0 {
		goto e8
	}
m:
	oW = m.G1
	if oW == 0 {
		goto e9
	}
E:
	o6 = m.G1
	if o6 == 1 {
		g = c
		h = d
		i = y
		j = v
		k = cU
		l = x
		n = ad
		o = bc
		p = cT
		q = A
		r = w
		s = G
		t = B
		u = 6
		goto a
	}
	goto bb
eS:
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo - 28
	op = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(op)))
	oq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	or = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	os = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	ou = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	ov = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fa = oq
	bO = ow
	fb = or
	be = os
	h8 = ot
	h9 = ou
	fc = ov
	goto eT
n:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = fl
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fa
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = fb
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = fk
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 28
	goto E
eU:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	cV = oD
	goto eV
eW:
	oF = m.G0
	ia = oF - 16
	m.G0 = ia
	m.StepsLeft = b - 1
	oG = Fn10992(m)
	a = m.M
	b = m.StepsLeft
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	fd = base.B2i32(oH == 2)
	bf = ia
	goto eX
eY:
	if fd != 0 {
		goto m
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if oJ&2 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	cW = bf + 12
	goto eZ
e0:
	m.StepsLeft = b - 1
	oL = Fn11114(m, cW)
	a = m.M
	b = m.StepsLeft
	oM = m.G1
	if oM == 1 {
		fh = bO
		fi = be
		fj = cW
		fk = fc
		fl = 0
		goto n
	}
	cX = oL
	goto e1
e2:
	oO = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	cY = oO
	goto e3
e4:
	m.StepsLeft = b - 1
	oQ = Fn5059(m, 0, cX, cY, bO, be)
	a = m.M
	b = m.StepsLeft
	ic = 1
	oR = m.G1
	if oR == ic {
		fh = bO
		fi = be
		fj = cX
		fk = cY
		fl = ic
		goto n
	}
	fe = oQ
	goto e5
e6:
	ff = *(*int32)(unsafe.Add(a, _consts[46]))
	if ff&1 != 0 {
		goto fa
	}
	m.StepsLeft = b - 1
	oT = Fn9970(m, ff)
	a = m.M
	b = m.StepsLeft
	id = oT
fb:
	fg = id
	goto e7
fa:
	id = ff<<8 | 14
	goto fb
e8:
	m.StepsLeft = b - 1
	Fn5073(m, fe, fa, fb, fg)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		fh = fg
		fi = fe
		fj = cX
		fk = cY
		fl = 2
		goto n
	}
	goto m
e9:
	m.G0 = bf + 16
	goto E
bc:
	o8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(o8))))
	ie = o9
	goto bd
be:
	ig = cZ & 15
	al = ig
	au = base.B2i32(ig == 5)
	goto bf
bg:
	if au != 0 {
		pl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
		c1 = base.B2i32(pl&1 == 0)
		goto bh
	}
	if al == 6 {
		goto fc
	}
	aL = X
	fn = G
fd:
	if fn == 0 {
		goto fe
	}
	bP = fn
ff:
	ii = *(*int32)(unsafe.Add(a, _consts[33]))
	if ii != 0 {
		goto fg
	}
	ij = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ij
	pg = *(*int32)(unsafe.Add(a, uint32(ij+28)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg+12)))
	ik = ph
fh:
	il = *(*int32)(unsafe.Add(a, uint32(ik+312)))
	pi = base.B2i32(il == 2)
	if il == 2 {
		aR = y
		ag = al
		aS = pi
		I = aL
		Y = au
		C = ae
		D = A
		E = w
		z = bP
		F = B
		goto d
	}
	c0 = 1
	im = *(*int32)(unsafe.Add(a, _consts[45]))
	pj = base.B2i32(base.B2i32(int32(uint32(im)>>(uint(c0)%32))&c0 == 0) == 0)
	if base.B2i32(int32(uint32(im)>>(uint(c0)%32))&c0 == 0) == 0 {
		aR = y
		ag = al
		aS = pj
		I = aL
		Y = au
		C = ae
		D = A
		E = w
		z = bP
		F = B
		goto d
	}
	in = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	io = *(*int32)(unsafe.Add(a, uint32(e)+72))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if pk&1 != 0 {
		goto fi
	}
fj:
	O = y
	bl = al
	J = aL
	fy = au
	aM = ae
	ao = io
	L = bP
	af = in
	dr = c + 16
	goto u
fc:
	pc = *(*int32)(unsafe.Add(a, uint32(X)))
	ih = 8
	pd = *(*int32)(unsafe.Add(a, uint32(X+ih)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd+ih)))
	aL = pe
	fn = int32(uint32(pc)>>18) & 3
	goto fd
fe:
	pf = *(*int32)(unsafe.Add(a, uint32(aL)))
	bP = int32(uint32(pf)>>18) & 3
	goto ff
fg:
	ik = ii
	goto fh
fi:
	ip = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ip != 0 {
		bS = y
		fu = al
		fv = ip
		bT = aL
		dg = au
		bU = ae
		bV = io
		bW = bP
		bX = in
		goto bz
	}
	goto fj
bi:
	if c1 == 0 {
		goto fk
	}
	iq = c1
	ir = au
fl:
	ft = iq
	dc = al
	dd = ir
	de = ae
	df = x + 16
	goto t
fm:
	fq = fp
	bg = fo
	goto bj
fk:
	fo = x + 96
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp != 0 {
		goto fm
	}
	iq = fp
	ir = fo
	goto fl
bk:
	fr = 0
	po = m.G1
	if po == 2 {
		goto fn
	}
	it = fr
	iu = fr
fo:
	pv = m.G1
	if pv == 2 {
		goto fp
	}
	iv = fr
fq:
	pC = m.G1
	if pC == 0 {
		goto fr
	}
	c2 = it
	c3 = iu
fs:
	pF = m.G1
	if pF == 0 {
		goto ft
	}
	c4 = c2
fu:
	pH = m.G1
	iy = 0
	if base.B2i32(pH == iy)|base.B2i32(iv == iy) != 0 {
		goto fv
	}
	iz = c4
fw:
	fs = iz
F:
	pK = m.G1
	if pK == 0 {
		goto fx
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pU = m.G1
	if pU == 1 {
		g = c
		h = d
		i = fq
		j = v
		k = al
		l = x
		n = X
		o = bg
		p = ae
		q = A
		r = w
		s = G
		t = B
		u = 7
		goto a
	}
	am = iB
	goto bl
fn:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 8
	ps = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = *(*int32)(unsafe.Add(a, uint32(is)))
	pu = *(*int32)(unsafe.Add(a, uint32(is)+4))
	it = pt
	iu = pu
	goto fo
fy:
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = 0
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 4
	pQ = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = c4
	*(*int32)(unsafe.Add(a, uint32(iA)+4)) = c3
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 8
	iB = 0
	goto G
fp:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	iv = pB
	goto fq
fr:
	pD = m.G0
	iw = pD - 16
	m.G0 = iw
	pE = *(*int32)(unsafe.Add(a, _consts[47]))
	c2 = pE
	c3 = iw
	goto fs
ft:
	if c2 == 0 {
		goto fz
	}
	pG = *(*int32)(unsafe.Add(a, _consts[48]))
	if pG == 0 {
		fs = c2
		goto F
	}
	m.StepsLeft = b - 1
	ix = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = ix
	c4 = ix
	goto fu
fz:
	fs = 28490624
	goto F
fv:
	m.StepsLeft = b - 1
	pI = Fn11163(m, c4)
	a = m.M
	b = m.StepsLeft
	pJ = m.G1
	if pJ == 1 {
		goto fy
	}
	iz = pI
	goto fw
fx:
	m.G0 = c3 + 16
	iB = fs
	goto G
bm:
	if am == 0 {
		goto H
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(am+72))))
	if pW != 0 {
		goto H
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(am+73))))
	if iC == 0 {
		ft = iC
		dc = am
		dd = bg
		de = ae
		df = x + 16
		goto t
	}
H:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	iD = 0
	bh = iD
	c5 = base.B2i32(pX&1 == iD)
	goto bn
bo:
	if c5 != 0 {
		bi = bh
		c9 = am
		da = bg
		db = c5
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	pZ = base.B2i32(c6 == 0)
	if c6 == 0 {
		bi = bh
		c9 = am
		da = c6
		db = pZ
		goto g
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = p0
	bQ = c6
	bR = e + 56
	goto bp
bq:
	m.StepsLeft = b - 1
	p2 = Fn9399(m, bQ, c7, bR)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		g = c
		h = d
		i = bh
		j = v
		k = c7
		l = x
		n = X
		o = bQ
		p = bR
		q = A
		r = w
		s = G
		t = B
		u = 8
		goto a
	}
	c8 = p2
	goto br
bs:
	iE = base.B2i32(c8 == 0)
	if c8 == 0 {
		bi = bh
		c9 = iE
		da = bQ
		db = bR
		goto g
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iF = p5
	iG = iE
	goto bt
bu:
	iH = bi
	goto bv
bw:
	iI = x
	goto bx
by:
	p8 = *(*int32)(unsafe.Add(a, uint32(X)))
	p9 = *(*int32)(unsafe.Add(a, uint32(df+4)))
	qa = *(*int32)(unsafe.Add(a, uint32(X+8)))
	qb = *(*int32)(unsafe.Add(a, uint32(qa+32)))
	y = qb
	hv = dc
	x = p9
	eY = X
	cB = dd
	aF = de
	G = int32(uint32(p8)>>18) & 3
	goto aJ
bA:
	fw = 0
	qd = m.G1
	if qd == 2 {
		goto fA
	}
	iK = fw
	iL = fw
fB:
	qk = m.G1
	if qk == 2 {
		goto fC
	}
	iM = fw
fD:
	qr = m.G1
	if qr == 0 {
		goto fE
	}
	dh = iK
	di = iL
fF:
	qu = m.G1
	if qu == 0 {
		goto fG
	}
	dj = dh
fH:
	qw = m.G1
	iP = 0
	if base.B2i32(qw == iP)|base.B2i32(iM == iP) != 0 {
		goto fI
	}
	iQ = dj
fJ:
	fx = iQ
I:
	qz = m.G1
	if qz == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qJ = m.G1
	if qJ == 1 {
		g = c
		h = d
		i = bS
		j = v
		k = fu
		l = fv
		n = bT
		o = dg
		p = bU
		q = bV
		r = w
		s = bW
		t = bX
		u = 9
		goto a
	}
	an = iS
	goto bB
fA:
	qe = m.G2
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = qg - 8
	qh = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(qh)))
	qi = *(*int32)(unsafe.Add(a, uint32(iJ)))
	qj = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	iK = qi
	iL = qj
	goto fB
fL:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = 0
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = dj
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = di
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 8
	iS = 0
	goto J
fC:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	iM = qq
	goto fD
fE:
	qs = m.G0
	iN = qs - 16
	m.G0 = iN
	qt = *(*int32)(unsafe.Add(a, _consts[47]))
	dh = qt
	di = iN
	goto fF
fG:
	if dh == 0 {
		goto fM
	}
	qv = *(*int32)(unsafe.Add(a, _consts[48]))
	if qv == 0 {
		fx = dh
		goto I
	}
	m.StepsLeft = b - 1
	iO = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = iO
	dj = iO
	goto fH
fM:
	fx = 28490624
	goto I
fI:
	m.StepsLeft = b - 1
	qx = Fn11163(m, dj)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		goto fL
	}
	iQ = qx
	goto fJ
fK:
	m.G0 = di + 16
	iS = fx
	goto J
bC:
	if an == 0 {
		goto K
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(an+72))))
	if qL != 0 {
		goto K
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(an+73))))
	if qM == 0 {
		O = bS
		bl = an
		J = bT
		fy = dg
		aM = bU
		ao = bV
		L = bW
		af = bX
		dr = c + 16
		goto u
	}
K:
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	iT = 0
	bj = iT
	dk = base.B2i32(qN&1 == iT)
	goto bD
bE:
	if dk != 0 {
		do = an
		bk = bj
		dp = dk
		dq = bU
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c+96)))
	qP = base.B2i32(dl == 0)
	if dl == 0 {
		do = an
		bk = bj
		dp = dl
		dq = qP
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(an)))
	dm = qQ
	bY = dl
	bZ = e + 56
	goto bF
bG:
	m.StepsLeft = b - 1
	qS = Fn9399(m, bY, dm, bZ)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		g = c
		h = d
		i = bS
		j = v
		k = dm
		l = bj
		n = bT
		o = bY
		p = bZ
		q = bV
		r = w
		s = bW
		t = bX
		u = 10
		goto a
	}
	dn = qS
	goto bH
bI:
	iU = base.B2i32(dn == 0)
	if dn == 0 {
		do = iU
		bk = bj
		dp = bY
		dq = bZ
		goto h
	}
	qV = *(*int32)(unsafe.Add(a, uint32(e)+56))
	iV = iU
	iW = qV
	goto bJ
bK:
	iZ = do
	i0 = bk
	goto bN
bL:
	iY = bk
	goto bM
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(dr+44)))
	qY = base.B2i32(ds == c)
	if ds == c {
		aR = O
		ag = bl
		aS = qY
		I = J
		Y = ds
		C = aM
		D = ao
		E = w
		z = L
		F = af
		goto d
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fz = base.B2i32(qZ&1 == 0)
	H = ds
	goto bP
bQ:
	if fz == 0 {
		goto fN
	}
fO:
	fD = bl
	b2 = aM
	b3 = w
	dD = c + 16
	goto v
fP:
	fA = i1
	goto bR
fN:
	i1 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if i1 != 0 {
		goto fP
	}
	goto fO
bS:
	fB = 0
	q2 = m.G1
	if q2 == 2 {
		goto fQ
	}
	i3 = fB
	i4 = fB
fR:
	q9 = m.G1
	if q9 == 2 {
		goto fS
	}
	i5 = fB
fT:
	rg = m.G1
	if rg == 0 {
		goto fU
	}
	dt = i3
	du = i4
fV:
	rj = m.G1
	if rj == 0 {
		goto fW
	}
	dv = dt
fX:
	rl = m.G1
	i8 = 0
	if base.B2i32(rl == i8)|base.B2i32(i5 == i8) != 0 {
		goto fY
	}
	i9 = dv
fZ:
	fC = i9
L:
	ro = m.G1
	if ro == 0 {
		goto f0
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ry = m.G1
	if ry == 1 {
		g = c
		h = d
		i = O
		j = v
		k = bl
		l = fA
		n = J
		o = H
		p = aM
		q = ao
		r = w
		s = L
		t = af
		u = 11
		goto a
	}
	ap = jb
	goto bT
fQ:
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 - 8
	q6 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(q6)))
	q7 = *(*int32)(unsafe.Add(a, uint32(i2)))
	q8 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	i3 = q7
	i4 = q8
	goto fR
f1:
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = 0
	rr = m.G2
	rs = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = rt + 4
	ru = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(ru)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = dv
	*(*int32)(unsafe.Add(a, uint32(ja)+4)) = du
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx + 8
	jb = 0
	goto M
fS:
	ra = m.G2
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(ra))) = rc - 4
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	i5 = rf
	goto fT
fU:
	rh = m.G0
	i6 = rh - 16
	m.G0 = i6
	ri = *(*int32)(unsafe.Add(a, _consts[47]))
	dt = ri
	du = i6
	goto fV
fW:
	if dt == 0 {
		goto f2
	}
	rk = *(*int32)(unsafe.Add(a, _consts[48]))
	if rk == 0 {
		fC = dt
		goto L
	}
	m.StepsLeft = b - 1
	i7 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = i7
	dv = i7
	goto fX
f2:
	fC = 28490624
	goto L
fY:
	m.StepsLeft = b - 1
	rm = Fn11163(m, dv)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		goto f1
	}
	i9 = rm
	goto fZ
f0:
	m.G0 = du + 16
	jb = fC
	goto M
bU:
	if ap == 0 {
		goto N
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ap+72))))
	if rA != 0 {
		goto N
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ap+73))))
	if rB == 0 {
		fD = ap
		b2 = aM
		b3 = w
		dD = c + 16
		goto v
	}
N:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	jc = 0
	bm = jc
	dw = base.B2i32(rC&1 == jc)
	goto bV
bW:
	if dw != 0 {
		dA = ap
		bn = bm
		dB = dw
		dC = w
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+96)))
	rE = base.B2i32(dx == 0)
	if dx == 0 {
		dA = ap
		bn = bm
		dB = dx
		dC = rE
		goto i
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ap)))
	dy = rF
	b0 = dx
	b1 = e + 56
	goto bX
bY:
	m.StepsLeft = b - 1
	rH = Fn9399(m, b0, dy, b1)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		g = c
		h = d
		i = O
		j = v
		k = dy
		l = bm
		n = J
		o = H
		p = b0
		q = ao
		r = b1
		s = L
		t = af
		u = 12
		goto a
	}
	dz = rH
	goto bZ
b0:
	jd = base.B2i32(dz == 0)
	if dz == 0 {
		dA = jd
		bn = bm
		dB = b0
		dC = b1
		goto i
	}
	rK = *(*int32)(unsafe.Add(a, uint32(e)+56))
	je = jd
	jf = rK
	goto b1
b2:
	ji = dA
	jj = bn
	goto b5
b3:
	jh = bn
	goto b4
b6:
	aN = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	rN = base.B2i32(aN == 0)
	if aN == 0 {
		aR = O
		ag = aN
		aS = rN
		I = J
		Y = H
		C = b2
		D = ao
		E = b3
		z = L
		F = af
		goto d
	}
	jk = base.B2i32(aN == H)
	if aN == H {
		aR = O
		ag = aN
		aS = jk
		I = J
		Y = H
		C = b2
		D = ao
		E = b3
		z = L
		F = af
		goto d
	}
	if af != 0 {
		goto f3
	}
	jl = ao
f4:
	jm = aN
	jn = jk
	V = jl
	goto b7
f3:
	jl = af
	goto f4
b9:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+2)))
	fF = base.B2i32(rP&1 == 0)
	R = dE
	goto ca
cb:
	if fF == 0 {
		goto f5
	}
	jq = fE
f6:
	b7 = jq
	ar = dF
	as = b4
	b8 = R + 16
	goto w
f7:
	fH = jp
	bo = fG
	goto cc
f5:
	fG = R + 96
	jp = *(*int32)(unsafe.Add(a, uint32(fG)))
	if jp != 0 {
		goto f7
	}
	jq = fG
	goto f6
cd:
	fI = 0
	rS = m.G1
	if rS == 2 {
		goto f8
	}
	js = fI
	jt = fI
f9:
	rZ = m.G1
	if rZ == 2 {
		goto ga
	}
	ju = fI
gb:
	r6 = m.G1
	if r6 == 0 {
		goto gc
	}
	dG = js
	dH = jt
gd:
	r9 = m.G1
	if r9 == 0 {
		goto ge
	}
	dI = dG
gf:
	sb = m.G1
	jx = 0
	if base.B2i32(sb == jx)|base.B2i32(ju == jx) != 0 {
		goto gg
	}
	jy = dI
gh:
	fJ = jy
O:
	se = m.G1
	if se == 0 {
		goto gi
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	so = m.G1
	if so == 1 {
		g = c
		h = d
		i = O
		j = v
		k = fH
		l = R
		n = J
		o = H
		p = bo
		q = dF
		r = b4
		s = L
		t = V
		u = 13
		goto a
	}
	aq = jA
	goto ce
f8:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 8
	rW = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(jr)))
	rY = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	js = rX
	jt = rY
	goto f9
gj:
	sf = m.G2
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = 0
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 4
	sk = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = dI
	*(*int32)(unsafe.Add(a, uint32(jz)+4)) = dH
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 8
	jA = 0
	goto P
ga:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 4
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	ju = r5
	goto gb
gc:
	r7 = m.G0
	jv = r7 - 16
	m.G0 = jv
	r8 = *(*int32)(unsafe.Add(a, _consts[47]))
	dG = r8
	dH = jv
	goto gd
ge:
	if dG == 0 {
		goto gk
	}
	sa = *(*int32)(unsafe.Add(a, _consts[48]))
	if sa == 0 {
		fJ = dG
		goto O
	}
	m.StepsLeft = b - 1
	jw = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = jw
	dI = jw
	goto gf
gk:
	fJ = 28490624
	goto O
gg:
	m.StepsLeft = b - 1
	sc = Fn11163(m, dI)
	a = m.M
	b = m.StepsLeft
	sd = m.G1
	if sd == 1 {
		goto gj
	}
	jy = sc
	goto gh
gi:
	m.G0 = dH + 16
	jA = fJ
	goto P
cf:
	if aq == 0 {
		goto Q
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+72))))
	if sq != 0 {
		goto Q
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(aq+73))))
	if sr == 0 {
		b7 = bo
		ar = aq
		as = b4
		b8 = R + 16
		goto w
	}
Q:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	jB = 0
	bp = jB
	dJ = base.B2i32(ss&1 == jB)
	goto cg
ch:
	if dJ != 0 {
		bq = bp
		dN = bo
		dO = aq
		dP = dJ
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bo)))
	su = base.B2i32(dK == 0)
	if dK == 0 {
		bq = bp
		dN = dK
		dO = aq
		dP = su
		goto j
	}
	sv = *(*int32)(unsafe.Add(a, uint32(aq)))
	dL = dK
	b5 = sv
	b6 = e + 56
	goto ci
cj:
	m.StepsLeft = b - 1
	sx = Fn9399(m, dL, b5, b6)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		g = c
		h = d
		i = O
		j = v
		k = bp
		l = R
		n = J
		o = H
		p = dL
		q = b5
		r = b6
		s = L
		t = V
		u = 14
		goto a
	}
	dM = sx
	goto ck
cl:
	if dM == 0 {
		bq = bp
		dN = dM
		dO = b5
		dP = b6
		goto j
	}
	sA = *(*int32)(unsafe.Add(a, uint32(e)+56))
	jC = sA
	goto cm
cn:
	jD = bq
	goto co
cp:
	jE = bq
	goto cq
cr:
	if R == V {
		fK = b8
		fL = b7
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	if br == 0 {
		fK = br
		fL = b7
		goto R
	}
	jF = base.B2i32(br != H)
	if br != H {
		dE = br
		jo = R
		fE = jF
		dF = ar
		b4 = as
		goto b8
	}
	fK = br
	fL = jF
R:
	b9 = fK
	aO = fL
	goto cs
ct:
	jG = base.B2i32(R != V)
	if R != V {
		aR = O
		ag = b9
		aS = jG
		I = J
		Y = H
		C = aO
		D = ar
		E = as
		z = L
		F = V
		goto d
	}
	fM = jG
	goto cu
cv:
	dQ = 0
	sF = m.G1
	if sF == 2 {
		goto gl
	}
	dS = c
	jH = dQ
	jI = dQ
	jJ = dQ
gm:
	sO = m.G1
	if sO == 2 {
		goto gn
	}
	fN = dQ
gp:
	sV = m.G1
	if sV == 0 {
		goto gq
	}
	dT = jH
	dU = jI
	fP = jJ
gr:
	sX = m.G1
	jK = 0
	if base.B2i32(sX == jK)|base.B2i32(fN == jK) != 0 {
		goto gs
	}
	dV = dS
gt:
	s0 = m.G1
	s1 = m.G1
	if s1 != 0 {
		goto gu
	}
	jL = base.B2i32(dV == 2)
gv:
	if jL != 0 {
		goto gw
	}
	jM = 1
gx:
	if jM != 0 {
		goto gy
	}
	jP = dT
gz:
	s5 = m.G1
	if s5 == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	tf = m.G1
	if tf == 1 {
		g = c
		h = d
		i = O
		j = v
		k = b9
		l = fM
		n = J
		o = H
		p = aO
		q = ar
		r = as
		s = L
		t = V
		u = 15
		goto a
	}
	bs = jS
	goto cw
gl:
	sG = m.G2
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sG))) = sI - 16
	sJ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(dR)))
	sL = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	sN = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	dS = sK
	jH = sM
	jI = sN
	jJ = sL
	goto gm
T:
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = jR
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta + 4
	tb = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = jQ
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = dT
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 16
	jS = 0
	goto S
gn:
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR - 4
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	fN = sU
	goto gp
gq:
	sW = m.G0
	fO = sW - 16
	m.G0 = fO
	dT = 2
	dU = fO + 15
	fP = fO
	goto gr
gs:
	m.StepsLeft = b - 1
	sY = Fn10575(m, dS, dU, 4932)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
		jQ = dS
		jR = 0
		goto T
	}
	dV = sY
	goto gt
gu:
	jL = dU
	goto gv
gw:
	jM = s0
	goto gx
gy:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(fN == 1) != 0 {
		goto gB
	}
	jO = dT
gC:
	jP = jO
	goto gz
gB:
	m.StepsLeft = b - 1
	s3 = Fn9529(m, dV)
	a = m.M
	b = m.StepsLeft
	jN = 1
	s4 = m.G1
	if s4 == jN {
		jQ = dV
		jR = jN
		goto T
	}
	jO = s3
	goto gC
gA:
	m.G0 = fP + 16
	jS = jP
	goto S
cx:
	jT = 0
	th = m.G1
	if th == 2 {
		goto gD
	}
	fQ = O
	fR = jT
gE:
	to = m.G1
	if to == 2 {
		goto gF
	}
	fS = jT
gG:
	tv = m.G1
	if tv == 0 {
		goto gH
	}
	bt = fQ
gI:
	tx = m.G1
	jV = 0
	if base.B2i32(tx == jV)|base.B2i32(fS == jV) != 0 {
		goto gJ
	}
	fT = fR
gK:
	tA = m.G1
	if fT != 0 {
		goto gL
	}
	jW = 1
gM:
	if jW != 0 {
		goto gN
	}
	jZ = bt
gO:
	tE = m.G1
	if tE == 0 {
		goto gP
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	tO = m.G1
	if tO == 1 {
		g = c
		h = d
		i = O
		j = v
		k = b9
		l = bs
		n = J
		o = H
		p = aO
		q = ar
		r = as
		s = L
		t = V
		u = 16
		goto a
	}
	dX = j3
	goto cy
gD:
	ti = m.G2
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tk - 8
	tl = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(tl)))
	tm = *(*int32)(unsafe.Add(a, uint32(jU)))
	tn = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	fQ = tm
	fR = tn
	goto gE
V:
	tF = m.G2
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	*(*int32)(unsafe.Add(a, uint32(tG))) = j1
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ + 4
	tK = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = bt
	*(*int32)(unsafe.Add(a, uint32(j2)+4)) = j0
	tL = m.G2
	tM = m.G2
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = tN + 8
	j3 = 0
	goto U
gF:
	tp = m.G2
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tp))) = tr - 4
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	fS = tu
	goto gG
gH:
	m.StepsLeft = b - 1
	tw = Fn9949(m, fQ)
	a = m.M
	b = m.StepsLeft
	bt = tw
	goto gI
gJ:
	m.StepsLeft = b - 1
	ty = Fn9671(m, bt)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		j0 = fR
		j1 = 0
		goto V
	}
	fT = ty
	goto gK
gL:
	jW = tA
	goto gM
gN:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(fS == 1) != 0 {
		goto gQ
	}
	jY = bt
gR:
	jZ = jY
	goto gO
gQ:
	m.StepsLeft = b - 1
	tC = Fn9656(m, bt)
	a = m.M
	b = m.StepsLeft
	jX = 1
	tD = m.G1
	if tD == jX {
		j0 = fT
		j1 = jX
		goto V
	}
	jY = tC
	goto gR
gP:
	j3 = jZ
	goto U
cz:
	tQ = *(*int32)(unsafe.Add(a, uint32(J+16)))
	dY = tQ
	goto cA
cB:
	dZ = 0
	tS = m.G1
	if tS == 2 {
		goto gS
	}
	d1 = dY
	j4 = dZ
	j5 = dZ
	j6 = dZ
gT:
	t1 = m.G1
	if t1 == 2 {
		goto gU
	}
	fU = dZ
gV:
	t8 = m.G1
	if t8 == 0 {
		goto gW
	}
	d2 = j4
	d3 = j5
	fW = j6
gX:
	ua = m.G1
	j7 = 0
	if base.B2i32(ua == j7)|base.B2i32(fU == j7) != 0 {
		goto gY
	}
	d4 = d1
gZ:
	ud = m.G1
	ue = m.G1
	if ue != 0 {
		goto g0
	}
	j8 = base.B2i32(d4 == 2)
g1:
	if j8 != 0 {
		goto g2
	}
	j9 = 1
g3:
	if j9 != 0 {
		goto g4
	}
	kc = d2
g5:
	ui = m.G1
	if ui == 0 {
		goto g6
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	us = m.G1
	if us == 1 {
		g = c
		h = d
		i = dX
		j = v
		k = dY
		l = bs
		n = J
		o = H
		p = aO
		q = ar
		r = as
		s = L
		t = V
		u = 17
		goto a
	}
	d6 = kf
	goto cC
gS:
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV - 16
	tW = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(tW)))
	tX = *(*int32)(unsafe.Add(a, uint32(d0)))
	tY = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	tZ = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	t0 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = tX
	j4 = tZ
	j5 = t0
	j6 = tY
	goto gT
X:
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = ke
	ul = m.G2
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(ul))) = un + 4
	uo = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = kd
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = fW
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = d2
	up = m.G2
	uq = m.G2
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	*(*int32)(unsafe.Add(a, uint32(up))) = ur + 16
	kf = 0
	goto W
gU:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 4
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	fU = t7
	goto gV
gW:
	t9 = m.G0
	fV = t9 - 16
	m.G0 = fV
	d2 = 2
	d3 = fV + 15
	fW = fV
	goto gX
gY:
	m.StepsLeft = b - 1
	ub = Fn10575(m, d1, d3, 4932)
	a = m.M
	b = m.StepsLeft
	uc = m.G1
	if uc == 1 {
		kd = d1
		ke = 0
		goto X
	}
	d4 = ub
	goto gZ
g0:
	j8 = d3
	goto g1
g2:
	j9 = ud
	goto g3
g4:
	uf = m.G1
	if base.B2i32(uf == 0)|base.B2i32(fU == 1) != 0 {
		goto g7
	}
	kb = d2
g8:
	kc = kb
	goto g5
g7:
	m.StepsLeft = b - 1
	ug = Fn9529(m, d4)
	a = m.M
	b = m.StepsLeft
	ka = 1
	uh = m.G1
	if uh == ka {
		kd = d4
		ke = ka
		goto X
	}
	kb = ug
	goto g8
g6:
	m.G0 = fW + 16
	kf = kc
	goto W
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d6
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dX
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bs
	d7 = e + 32
	goto cE
cF:
	ca = 0
	uv = m.G1
	if uv == 2 {
		goto g9
	}
	fX = 25338863
	cb = 25386339
	fY = ca
	bu = d7
	kg = ca
	kh = ca
	fZ = ca
ha:
	uH = m.G1
	if uH == 2 {
		goto hb
	}
	d8 = ca
hc:
	uO = m.G1
	if uO == 0 {
		goto hd
	}
	f0 = kg
	bv = kh
he:
	uS = m.G1
	if uS == 0 {
		goto hf
	}
	d9 = f0
hg:
	uU = m.G1
	kj = 0
	if base.B2i32(uU == kj)|base.B2i32(d8 == kj) != 0 {
		goto hh
	}
	ea = d9
hi:
	uX = m.G1
	if uX == 0 {
		goto hj
	}
	eb = fZ
hk:
	uZ = m.G1
	if base.B2i32(uZ == 0)|base.B2i32(d8 == 1) != 0 {
		goto hl
	}
	f1 = bu
hm:
	u2 = m.G1
	if u2 == 0 {
		goto hn
	}
	f3 = cb
ho:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(d8 == 2) != 0 {
		goto hp
	}
o:
	u6 = m.G1
	if u6 == 0 {
		goto hq
	}
Y:
	vg = m.G1
	if vg == 1 {
		g = c
		h = d
		i = d7
		j = v
		k = d6
		l = bs
		n = J
		o = H
		p = aO
		q = ar
		r = as
		s = L
		t = V
		u = 18
		goto a
	}
	goto cG
g9:
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy - 28
	uz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(uz)))
	uA = *(*int32)(unsafe.Add(a, uint32(aP)))
	uB = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	uC = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	uE = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	uF = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	uG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fX = uA
	cb = uG
	fY = uB
	bu = uC
	kg = uD
	kh = uE
	fZ = uF
	goto ha
p:
	u7 = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	*(*int32)(unsafe.Add(a, uint32(u8))) = f8
	u9 = m.G2
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(u9))) = vb + 4
	vc = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fX
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = f5
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = f7
	vd = m.G2
	ve = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(vd))) = vf + 28
	goto Y
hb:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 4
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	d8 = uN
	goto hc
hd:
	uP = m.G0
	ki = uP - 16
	m.G0 = ki
	m.StepsLeft = b - 1
	uQ = Fn10992(m)
	a = m.M
	b = m.StepsLeft
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	f0 = base.B2i32(uR == 2)
	bv = ki
	goto he
hf:
	if f0 != 0 {
		goto o
	}
	uT = *(*int32)(unsafe.Add(a, _consts[45]))
	if uT&2 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	d9 = bv + 12
	goto hg
hh:
	m.StepsLeft = b - 1
	uV = Fn11114(m, d9)
	a = m.M
	b = m.StepsLeft
	uW = m.G1
	if uW == 1 {
		f4 = cb
		f5 = bu
		f6 = d9
		f7 = fZ
		f8 = 0
		goto p
	}
	ea = uV
	goto hi
hj:
	uY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	eb = uY
	goto hk
hl:
	m.StepsLeft = b - 1
	u0 = Fn5059(m, 0, ea, eb, cb, bu)
	a = m.M
	b = m.StepsLeft
	kk = 1
	u1 = m.G1
	if u1 == kk {
		f4 = cb
		f5 = bu
		f6 = ea
		f7 = eb
		f8 = kk
		goto p
	}
	f1 = u0
	goto hm
hn:
	f2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if f2&1 != 0 {
		goto hr
	}
	m.StepsLeft = b - 1
	u3 = Fn9970(m, f2)
	a = m.M
	b = m.StepsLeft
	kl = u3
hs:
	f3 = kl
	goto ho
hr:
	kl = f2<<8 | 14
	goto hs
hp:
	m.StepsLeft = b - 1
	Fn5073(m, f1, fX, fY, f3)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		f4 = f3
		f5 = f1
		f6 = ea
		f7 = eb
		f8 = 2
		goto p
	}
	goto o
hq:
	m.G0 = bv + 16
	goto Y
cH:
	if v != 0 {
		goto ht
	}
	km = z
hu:
	vi = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ec = vi
	aT = km
	goto cI
ht:
	km = v
	goto hu
cJ:
	if ec != 0 {
		P = c
		S = d
		ln = ec
		ah = v
		ai = ag
		aj = aT
		K = I
		ak = Y
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	vk = *(*int32)(unsafe.Add(a, _consts[33]))
	ed = vk
	goto cK
cL:
	if ed != 0 {
		kF = ed
		goto cP
	}
	ee = e + 76
	goto cM
cN:
	cc = 0
	vn = m.G1
	if vn == 2 {
		goto hv
	}
	eg = ee
	kn = cc
	ko = cc
	kp = cc
hw:
	vw = m.G1
	if vw == 2 {
		goto hx
	}
	kq = cc
hy:
	vD = m.G1
	if vD == 0 {
		goto hz
	}
	kw = cc
	ei = kn
	kx = ko
	ej = kp
hA:
	vH = m.G1
	if vH == 0 {
		goto hB
	}
	gb = kx
hC:
	vK = m.G1
	kE = 0
	if base.B2i32(vK == kE)|base.B2i32(kq == kE) != 0 {
		goto hD
	}
Z:
	vM = m.G1
	if vM == 0 {
		goto hE
	}
aa:
	vW = m.G1
	if vW == 1 {
		g = c
		h = d
		i = ee
		j = v
		k = ag
		l = aT
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 19
		goto a
	}
	goto cO
hv:
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq - 16
	vr = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(vr)))
	vs = *(*int32)(unsafe.Add(a, uint32(ef)))
	vt = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	vv = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	eg = vs
	kn = vv
	ko = vt
	kp = vu
	goto hw
hF:
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = gc
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR + 4
	vS = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = eg
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(ek)+12)) = ei
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV + 16
	goto aa
hx:
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz - 4
	vA = m.G2
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	kq = vC
	goto hy
hz:
	vE = m.G0
	f9 = vE - 16
	m.G0 = f9
	kr = *(*int32)(unsafe.Add(a, _consts[34]))
	ks = *(*int32)(unsafe.Add(a, _consts[33]))
	if ks != 0 {
		eh = ks
		goto ab
	}
	m.StepsLeft = b - 1
	kt = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = kt
	ku = 0
	kv = *(*int32)(unsafe.Add(a, uint32(kt+28)))
	if kv == ku {
		eh = ku
		goto ab
	}
	vF = *(*int32)(unsafe.Add(a, uint32(kv+12)))
	eh = vF
ab:
	vG = *(*int32)(unsafe.Add(a, uint32(kr+44)))
	kw = base.B2i32(eh != vG)
	ei = f9
	kx = eh
	ej = kr
	goto hA
hB:
	if kw == 0 {
		goto hG
	}
	kA = *(*int32)(unsafe.Add(a, _consts[33]))
	if kA != 0 {
		ga = kA
		goto ac
	}
	m.StepsLeft = b - 1
	kB = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = kB
	kC = 0
	kD = *(*int32)(unsafe.Add(a, uint32(kB+28)))
	if kD == kC {
		ga = kC
		goto ac
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(kD+12)))
	ga = vJ
ac:
	gb = ga
	goto hC
hG:
	ky = ej + 48
	vI = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = vI + 1
	*(*int32)(unsafe.Add(a, uint32(ky))) = kz
	*(*int32)(unsafe.Add(a, uint32(eg))) = kz
	goto Z
hD:
	gc = 0
	m.StepsLeft = b - 1
	Fn11453(m, gb, ej, gc, gc, eg)
	a = m.M
	b = m.StepsLeft
	vL = m.G1
	if vL == 1 {
		goto hF
	}
	goto Z
hE:
	m.G0 = ei + 16
	goto aa
cQ:
	vY = *(*int32)(unsafe.Add(a, uint32(I+12)))
	cd = vY
	goto cR
cS:
	m.StepsLeft = b - 1
	v0 = Fn10914(m, I, 0)
	a = m.M
	b = m.StepsLeft
	v1 = m.G1
	if v1 == 1 {
		g = c
		h = d
		i = cd
		j = v
		k = ag
		l = aT
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 20
		goto a
	}
	aU = v0
	goto cT
cU:
	aV = ag
	goto cV
cW:
	m.StepsLeft = b - 1
	v4 = Fn10932(m, c, d, c, aT, 6, 0, cd, aU, aV)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		g = c
		h = d
		i = cd
		j = aU
		k = aV
		l = aT
		n = I
		o = Y
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 21
		goto a
	}
	Z = v4
	goto cX
cY:
	v7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if v7 == 0 {
		goto hH
	}
hI:
	kI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	el = base.B2i32(kI == 0)
	em = kI
	goto cZ
hH:
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	v8 = *(*int32)(unsafe.Add(a, uint32(av+184)))
	kG = *(*int32)(unsafe.Add(a, uint32(av+44)))
	if v8 != kG {
		goto ad
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(av+188)))
	wa = *(*int32)(unsafe.Add(a, uint32(av+48)))
	if v9 != wa {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn10068(m, av, kG)
	a = m.M
	b = m.StepsLeft
ad:
	gd = av + 48
	wb = *(*int32)(unsafe.Add(a, uint32(gd)))
	kH = wb - 1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kH
	*(*int32)(unsafe.Add(a, uint32(e+76))) = kH
	wc = *(*int32)(unsafe.Add(a, uint32(gd)))
	if wc == 0 {
		goto hJ
	}
hK:
	goto hI
hJ:
	*(*int32)(unsafe.Add(a, uint32(av+44))) = 0
	m.StepsLeft = b - 1
	Fn10050(m, av+40)
	a = m.M
	b = m.StepsLeft
	goto hK
c0:
	if el != 0 {
		kP = el
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = em
	en = e + 16
	goto c1
c2:
	eo = 0
	wf = m.G1
	if wf == 2 {
		goto hL
	}
	cf = 25388081
	bw = en
	kJ = eo
	kK = eo
	ge = eo
hM:
	wp = m.G1
	if wp == 2 {
		goto hN
	}
	ep = eo
hO:
	ww = m.G1
	if ww == 0 {
		goto hP
	}
	gf = kJ
	aw = kK
hQ:
	wA = m.G1
	if wA == 0 {
		goto hR
	}
	eq = gf
hS:
	wB = m.G1
	kM = 0
	if base.B2i32(wB == kM)|base.B2i32(ep == kM) != 0 {
		goto hT
	}
	er = eq
hU:
	wE = m.G1
	if wE == 0 {
		goto hV
	}
	es = ge
hW:
	wG = m.G1
	if base.B2i32(wG == 0)|base.B2i32(ep == 1) != 0 {
		goto hX
	}
	gg = bw
hY:
	wJ = m.G1
	if wJ == 0 {
		goto hZ
	}
	gh = cf
	gi = gg
	gj = er
h0:
	wM = m.G1
	if base.B2i32(wM == 0)|base.B2i32(ep == 2) != 0 {
		goto h1
	}
ae:
	wP = m.G1
	if wP == 0 {
		goto h2
	}
af:
	wZ = m.G1
	if wZ == 1 {
		g = c
		h = d
		i = en
		j = aU
		k = aV
		l = em
		n = I
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 22
		goto a
	}
	goto c3
hL:
	wg = m.G2
	wh = m.G2
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi - 20
	wj = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(wj)))
	wk = *(*int32)(unsafe.Add(a, uint32(ce)))
	wl = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	wn = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	wo = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cf = wk
	bw = wo
	kJ = wl
	kK = wm
	ge = wn
	goto hM
q:
	wQ = m.G2
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = gp
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU + 4
	wV = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(wV)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = gk
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = gm
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = gn
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + 20
	goto af
hN:
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws - 4
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	ep = wv
	goto hO
hP:
	wx = m.G0
	kL = wx - 16
	m.G0 = kL
	m.StepsLeft = b - 1
	wy = Fn10992(m)
	a = m.M
	b = m.StepsLeft
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	gf = base.B2i32(wz&-3 == 0)
	aw = kL
	goto hQ
hR:
	if gf != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bw
	eq = aw + 8
	goto hS
hT:
	m.StepsLeft = b - 1
	wC = Fn11114(m, eq)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		gk = cf
		gl = bw
		gm = eq
		gn = ge
		gp = 0
		goto q
	}
	er = wC
	goto hU
hV:
	wF = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	es = wF
	goto hW
hX:
	m.StepsLeft = b - 1
	wH = Fn5059(m, 0, er, es, cf, bw)
	a = m.M
	b = m.StepsLeft
	kN = 1
	wI = m.G1
	if wI == kN {
		gk = cf
		gl = bw
		gm = er
		gn = es
		gp = kN
		goto q
	}
	gg = wH
	goto hY
hZ:
	wK = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = gg
	wL = *(*int32)(unsafe.Add(a, _consts[50]))
	gh = wK
	gi = wL
	gj = aw + 12
	goto h0
h1:
	kO = 1
	m.StepsLeft = b - 1
	wN = Fn10969(m, gh, gi, kO, gj)
	a = m.M
	b = m.StepsLeft
	wO = m.G1
	if wO == kO {
		gk = gh
		gl = gi
		gm = gj
		gn = es
		gp = 2
		goto q
	}
	goto ae
h2:
	m.G0 = aw + 16
	goto af
c5:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	et = base.B2i32(kQ == 0)
	eu = kQ
	goto c6
c7:
	if et != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	goto c8
c9:
	ev = 0
	w3 = m.G1
	if w3 == 2 {
		goto h3
	}
	ci = 25388081
	bx = e
	kR = ev
	kS = ev
	gq = ev
h4:
	xd = m.G1
	if xd == 2 {
		goto h5
	}
	ew = ev
h6:
	xk = m.G1
	if xk == 0 {
		goto h7
	}
	gr = kR
	ax = kS
h8:
	xo = m.G1
	if xo == 0 {
		goto h9
	}
	ex = gr
ia:
	xp = m.G1
	kU = 0
	if base.B2i32(xp == kU)|base.B2i32(ew == kU) != 0 {
		goto ib
	}
	ey = ex
ic:
	xs = m.G1
	if xs == 0 {
		goto id
	}
	ez = gq
ie:
	xu = m.G1
	if base.B2i32(xu == 0)|base.B2i32(ew == 1) != 0 {
		goto ig
	}
	gs = bx
ih:
	xx = m.G1
	if xx == 0 {
		goto ii
	}
	gt = ci
	gu = gs
	gv = ey
ij:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(ew == 2) != 0 {
		goto ik
	}
ag:
	xD = m.G1
	if xD == 0 {
		goto il
	}
ah:
	xN = m.G1
	if xN == 1 {
		g = c
		h = d
		i = et
		j = aU
		k = aV
		l = eu
		n = I
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 23
		goto a
	}
	goto x
h3:
	w4 = m.G2
	w5 = m.G2
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = w6 - 20
	w7 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(w7)))
	w8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	w9 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	xb = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	xc = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = w8
	bx = xc
	kR = w9
	kS = xa
	gq = xb
	goto h4
r:
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xF))) = gA
	xG = m.G2
	xH = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = xI + 4
	xJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(xJ)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = gw
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = gz
	xK = m.G2
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = xM + 20
	goto ah
h5:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	ew = xj
	goto h6
h7:
	xl = m.G0
	kT = xl - 16
	m.G0 = kT
	m.StepsLeft = b - 1
	xm = Fn10992(m)
	a = m.M
	b = m.StepsLeft
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	gr = base.B2i32(xn == 2)
	ax = kT
	goto h8
h9:
	if gr != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bx
	ex = ax + 8
	goto ia
ib:
	m.StepsLeft = b - 1
	xq = Fn11114(m, ex)
	a = m.M
	b = m.StepsLeft
	xr = m.G1
	if xr == 1 {
		gw = ci
		gx = bx
		gy = ex
		gz = gq
		gA = 0
		goto r
	}
	ey = xq
	goto ic
id:
	xt = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ez = xt
	goto ie
ig:
	m.StepsLeft = b - 1
	xv = Fn5059(m, 0, ey, ez, ci, bx)
	a = m.M
	b = m.StepsLeft
	kV = 1
	xw = m.G1
	if xw == kV {
		gw = ci
		gx = bx
		gy = ey
		gz = ez
		gA = kV
		goto r
	}
	gs = xv
	goto ih
ii:
	xy = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = gs
	xz = *(*int32)(unsafe.Add(a, _consts[50]))
	gt = xy
	gu = xz
	gv = ax + 12
	goto ij
ik:
	kW = 1
	m.StepsLeft = b - 1
	xB = Fn10969(m, gt, gu, kW, gv)
	a = m.M
	b = m.StepsLeft
	xC = m.G1
	if xC == kW {
		gw = gt
		gx = gu
		gy = gv
		gz = ez
		gA = 2
		goto r
	}
	goto ag
il:
	m.G0 = ax + 16
	goto ah
da:
	kX = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eA = base.B2i32(kX == 0)
	gB = kX
	goto db
dc:
	if eA != 0 {
		eF = eA
		aA = aU
		aB = aV
		bz = gB
		aC = I
		goto k
	}
	kY = 0
	kZ = kY
	k0 = kY
	goto dd
df:
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ck&8192 == 0 {
		goto im
	}
	if uint32(int32(uint32(ck)>>15)&127) <= uint32(az) {
		eF = aW
		aA = eB
		aB = ck
		bz = ay
		aC = az
		goto k
	}
	gC = ay + 12
in:
	xT = *(*int32)(unsafe.Add(a, uint32(gC+aW)))
	cl = xT
	eC = ck
	gD = gC
	goto dg
im:
	xR = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if xR <= az {
		eF = aW
		aA = eB
		aB = ck
		bz = ay
		aC = az
		goto k
	}
	xS = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	gC = xS
	goto in
dh:
	gE = 0
	xV = m.G1
	if xV == 2 {
		goto io
	}
	eD = cl
	k2 = gE
	k3 = gE
ip:
	x3 = m.G1
	if x3 == 2 {
		goto iq
	}
	gG = gE
ir:
	ya = m.G1
	if ya == 0 {
		goto is
	}
	eE = k2
	by = k3
it:
	yd = m.G1
	k6 = 0
	if base.B2i32(yd == k6)|base.B2i32(gG == k6) != 0 {
		goto iu
	}
	gH = eE
iv:
	yg = m.G1
	if yg == 0 {
		goto iw
	}
ix:
	yj = m.G1
	if base.B2i32(yj == 0)|base.B2i32(gG == 1) != 0 {
		goto iy
	}
iz:
	yl = m.G1
	if yl == 0 {
		goto iA
	}
ai:
	yv = m.G1
	if yv == 1 {
		g = c
		h = d
		i = aW
		j = cl
		k = eC
		l = gD
		n = az
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 24
		goto a
	}
	goto di
io:
	xW = m.G2
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xW))) = xY - 12
	xZ = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x0 = *(*int32)(unsafe.Add(a, uint32(gF)))
	x1 = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	x2 = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	eD = x0
	k2 = x2
	k3 = x1
	goto ip
aj:
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yn))) = k9
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq + 4
	yr = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(yr)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = eD
	*(*int32)(unsafe.Add(a, uint32(gI)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(gI)+8)) = k8
	ys = m.G2
	yt = m.G2
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	*(*int32)(unsafe.Add(a, uint32(ys))) = yu + 12
	goto ai
iq:
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 - 4
	x7 = m.G2
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)))
	gG = x9
	goto ir
is:
	yb = m.G0
	k4 = 16
	k5 = yb - k4
	m.G0 = k5
	yc = *(*int32)(unsafe.Add(a, uint32(eD+k4)))
	eE = yc
	by = k5
	goto it
iu:
	m.StepsLeft = b - 1
	ye = Fn10587(m, eE)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		k8 = eE
		k9 = 0
		goto aj
	}
	gH = ye
	goto iv
iw:
	yh = *(*int32)(unsafe.Add(a, uint32(eD+12)))
	m.StepsLeft = b - 1
	yi = Fn9972(m, yh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = yi
	*(*int32)(unsafe.Add(a, uint32(by))) = gH
	goto ix
iy:
	m.StepsLeft = b - 1
	Fn5067(m, 3, 25194927, by)
	a = m.M
	b = m.StepsLeft
	k7 = 1
	yk = m.G1
	if yk == k7 {
		k8 = gH
		k9 = k7
		goto aj
	}
	goto iz
iA:
	m.G0 = by + 16
	goto ai
dj:
	yx = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aW = aW + 4
	eB = cl
	k1 = eC
	ay = yx
	az = az + 1
	goto de
dk:
	yz = *(*int32)(unsafe.Add(a, _consts[34]))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(yz+200))))
	yA = base.B2i32(la&1 == 0)
	if la&1 == 0 {
		bA = c
		bB = d
		bC = yA
		bD = aA
		bE = aB
		bF = bz
		bG = aC
		bH = Z
		goto f
	}
	eG = base.B2i32(Z == 0)
	goto dl
dm:
	lb = yB
	goto dn
do:
	yC = m.G1
	if base.B2i32(yC == 0)|base.B2i32(f == 25) != 0 {
		goto iB
	}
iC:
	goto dp
iB:
	gJ = 0
	yD = m.G1
	if yD == 2 {
		goto iD
	}
	cm = Z
	lc = gJ
	ld = gJ
iE:
	yL = m.G1
	if yL == 2 {
		goto iF
	}
	gL = gJ
iG:
	yS = m.G1
	if yS == 0 {
		goto iH
	}
	gO = lc
	gP = ld
iI:
	yW = m.G1
	le = 0
	if base.B2i32(yW == le)|base.B2i32(gL == le) != 0 {
		goto iJ
	}
	gQ = gO
iK:
	yZ = m.G1
	if base.B2i32(yZ == 0)&base.B2i32(cm != gQ) != 0 {
		goto e
	}
	y0 = m.G1
	if base.B2i32(y0 == 0)|base.B2i32(gL == 1) != 0 {
		goto iL
	}
e:
	zc = m.G1
	if zc == 1 {
		g = c
		h = d
		i = eG
		j = aA
		k = aB
		l = bz
		n = aC
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 25
		goto a
	}
	goto iC
iD:
	yE = m.G2
	yF = m.G2
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	*(*int32)(unsafe.Add(a, uint32(yE))) = yG - 12
	yH = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(yH)))
	yI = *(*int32)(unsafe.Add(a, uint32(gK)))
	yJ = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	yK = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	cm = yI
	lc = yK
	ld = yJ
	goto iE
ak:
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y4))) = li
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 4
	y8 = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = cm
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = lh
	y9 = m.G2
	za = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	*(*int32)(unsafe.Add(a, uint32(y9))) = zb + 12
	goto e
iF:
	yM = m.G2
	yN = m.G2
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	*(*int32)(unsafe.Add(a, uint32(yM))) = yO - 4
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)))
	gL = yR
	goto iG
iH:
	gM = *(*int32)(unsafe.Add(a, _consts[34]))
	yT = *(*int32)(unsafe.Add(a, uint32(gM+560)))
	if yT&-3 == 0 {
		goto e
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(gM+572))))
	if yU&4 == 0 {
		goto e
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM+568)))
	yV = base.B2i32(gN&-3 == 0)
	if gN&-3 == 0 {
		goto e
	}
	gO = yV
	gP = gN
	goto iI
iJ:
	lf = 0
	m.StepsLeft = b - 1
	yX = Fn10291(m, cm, lf)
	a = m.M
	b = m.StepsLeft
	yY = m.G1
	if yY == 1 {
		lh = gO
		li = lf
		goto ak
	}
	gQ = yX
	goto iK
iL:
	m.StepsLeft = b - 1
	y1 = Fn6005(m, gP, cm, 6)
	a = m.M
	b = m.StepsLeft
	lg = 1
	y2 = m.G1
	if y2 == lg {
		lh = gQ
		li = lg
		goto ak
	}
	goto e
dq:
	ze = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto iM
	}
	lj = d<<8 | 14
iN:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = lj
	zg = *(*int32)(unsafe.Add(a, uint32(c)))
	if zg&8223 == 8194 {
		goto iO
	}
	lk = 2977
	ll = c
iP:
	eH = ll
	cn = e + 76
	eI = ze
	co = lk
	goto dr
iM:
	m.StepsLeft = b - 1
	zf = Fn9970(m, d)
	a = m.M
	b = m.StepsLeft
	lj = zf
	goto iN
iO:
	zh = *(*int32)(unsafe.Add(a, uint32(c+68)))
	lk = 2993
	ll = zh
	goto iP
ds:
	lm = 1
	m.StepsLeft = b - 1
	zj = Fn10934(m, eH, co, lm, cn)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == lm {
		g = eH
		h = cn
		i = eI
		j = aA
		k = aB
		l = co
		n = aC
		o = Z
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 26
		goto a
	}
	gS = zj
	goto dt
dv:
	gT = ln
	goto dw
dx:
	if gT == 0 {
		goto iQ
	}
iR:
	zp = *(*int32)(unsafe.Add(a, uint32(K+16)))
	eJ = zp
	goto dy
iQ:
	zo = base.B2i32(P&3 == 0)
	if P&3 == 0 {
		lo = zo
		goto dC
	}
	goto iR
dz:
	m.StepsLeft = b - 1
	zr = Fn10962(m, P, S, K, aj, eJ)
	a = m.M
	b = m.StepsLeft
	zs = m.G1
	if zs == 1 {
		g = P
		h = S
		i = eJ
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 27
		goto a
	}
	eK = zr
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(eK+16))) = P
	lq = P
	aY = eK
	goto dR
dD:
	zv = *(*int32)(unsafe.Add(a, uint32(P)))
	cp = base.B2i32(zv&31 != 3)
	goto dE
dF:
	lp = zw
	goto dG
dH:
	zx = m.G1
	if base.B2i32(zx == 0)|base.B2i32(f == 28) != 0 {
		goto iS
	}
	gU = P
iT:
	zA = m.G1
	if zA == 0 {
		bA = gU
		bB = S
		bC = cp
		bD = ah
		bE = ai
		bF = aj
		bG = K
		bH = ak
		goto f
	}
	aX = gU
	goto dI
iS:
	m.StepsLeft = b - 1
	zy = Fn10962(m, P, S, K, aj, P)
	a = m.M
	b = m.StepsLeft
	zz = m.G1
	if zz == 1 {
		g = P
		h = S
		i = cp
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 28
		goto a
	}
	gU = zy
	goto iT
dJ:
	zC = *(*int32)(unsafe.Add(a, uint32(K+16)))
	eL = zC
	goto dK
dL:
	m.StepsLeft = b - 1
	zE = Fn10962(m, aX, S, K, aj, eL)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		g = aX
		h = S
		i = eL
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 29
		goto a
	}
	cq = zE
	goto dM
dN:
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = aX
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5621(m, cq, aX)
	a = m.M
	b = m.StepsLeft
	zI = m.G1
	if zI == 1 {
		g = aX
		h = S
		i = cq
		j = ah
		k = ai
		l = aj
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 30
		goto a
	}
	goto dQ
dS:
	lr = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(K+lr)))
	*(*int32)(unsafe.Add(a, uint32(aY+lr))) = aZ
	zK = base.B2i32(aZ == 0)
	if aZ == 0 {
		bA = zK
		bB = S
		bC = aY
		bD = ah
		bE = ai
		bF = aZ
		bG = K
		bH = ak
		goto f
	}
	gV = aZ & 3
	if gV != 0 {
		bA = gV
		bB = S
		bC = aY
		bD = ah
		bE = ai
		bF = aZ
		bG = K
		bH = ak
		goto f
	}
	gW = gV
	eM = aZ
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn5621(m, aY, eM)
	a = m.M
	b = m.StepsLeft
	zM = m.G1
	if zM == 1 {
		g = gW
		h = S
		i = aY
		j = ah
		k = ai
		l = eM
		n = K
		o = ak
		p = C
		q = D
		r = E
		s = z
		t = F
		u = 31
		goto a
	}
	goto dV
dW:
	m.G0 = e + 80
	m.StepsLeft = b
	return
ax:
	zP = *(*int32)(unsafe.Add(a, _consts[42]))
	eN = zP
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5051(m, eN, 25200088, 0)
	a = m.M
	b = m.StepsLeft
	zR = m.G1
	if zR == 1 {
		g = eN
		h = gX
		i = gY
		j = gZ
		k = g0
		l = g1
		n = g2
		o = g3
		p = g4
		q = g5
		r = g6
		s = g7
		t = g8
		u = 32
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	g9 = 0
	zU = m.G1
	if zU == 2 {
		goto iU
	}
	bI = aD
	eP = aE
	ha = g9
	lt = g9
iV:
	z3 = m.G1
	if z3 == 2 {
		goto iW
	}
	hb = g9
iX:
	Aa = m.G1
	if Aa == 0 {
		goto iY
	}
	eS = ha
	hd = lt
iZ:
	Ae = m.G1
	lw = 0
	if base.B2i32(Ae == lw)|base.B2i32(hb == lw) != 0 {
		goto i0
	}
	he = eS
i1:
	Ah = m.G1
	if Ah == 0 {
		goto i2
	}
	hf = eP
i3:
	Aj = m.G1
	if base.B2i32(Aj == 0)|base.B2i32(hb == 1) != 0 {
		goto i4
	}
i5:
	Al = m.G1
	if Al == 0 {
		goto i6
	}
i7:
	Av = m.G1
	if Av == 1 {
		g = aD
		h = a0
		i = aE
		j = a1
		k = a2
		l = a3
		n = a4
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = 33
		goto a
	}
	goto aD
iU:
	zV = m.G2
	zW = m.G2
	zX = *(*int32)(unsafe.Add(a, uint32(zW)))
	*(*int32)(unsafe.Add(a, uint32(zV))) = zX - 16
	zY = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(zY)))
	zZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	z0 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	z1 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	z2 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	bI = zZ
	eP = z2
	ha = z0
	lt = z1
	goto iV
al:
	Am = m.G2
	An = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(An))) = lA
	Ao = m.G2
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = Aq + 4
	Ar = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bI
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = ly
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = lz
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = hd
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au + 16
	goto i7
iW:
	z4 = m.G2
	z5 = m.G2
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)))
	*(*int32)(unsafe.Add(a, uint32(z4))) = z6 - 4
	z7 = m.G2
	z8 = *(*int32)(unsafe.Add(a, uint32(z7)))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	hb = z9
	goto iX
iY:
	hc = 0
	if bI == hc {
		eQ = hc
		goto am
	}
	if bI&3 != 0 {
		eQ = hc
		goto am
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(bI)))
	eQ = base.B2i32(Ab&31 == 3)
am:
	eR = ha << 2 & 12
	if eQ != 0 {
		goto i8
	}
	lu = eR + 27748948
i9:
	Ac = *(*int32)(unsafe.Add(a, uint32(lu)))
	if eQ != 0 {
		goto ja
	}
	lv = eR + 27748916
jb:
	Ad = *(*int32)(unsafe.Add(a, uint32(lv)))
	eS = Ad
	hd = Ac
	goto iZ
i8:
	lu = eR + 27748964
	goto i9
ja:
	lv = eR + 27748932
	goto jb
i0:
	m.StepsLeft = b - 1
	Af = Fn9503(m, hd, eS)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == 1 {
		ly = eP
		lz = eS
		lA = 0
		goto al
	}
	he = Af
	goto i1
i2:
	m.StepsLeft = b - 1
	Ai = Fn5223(m, eP)
	a = m.M
	b = m.StepsLeft
	hf = Ai
	goto i3
i4:
	m.StepsLeft = b - 1
	Fn5224(m, he, bI, hf)
	a = m.M
	b = m.StepsLeft
	lx = 1
	Ak = m.G1
	if Ak == lx {
		ly = hf
		lz = he
		lA = lx
		goto al
	}
	goto i5
i6:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, oH, oI, oJ, oK, oL, F, oM, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, bJ, aC, a8, Y, ae, eI, kE, eJ, eK, eL int32
	var kF, cO, bK, eM, eN, o1, o2, o3, o4, o5, o6, o7, bL, o8, o9, kG int32
	var cP, bM, pa, eO, cQ, eP, eQ, bN, kH, eR, kI, kJ, kK, kL, kM, kN int32
	var a9, bO, eS, cR, cS, cT, bP, pb, kO, kP, eT, eU, cU, pc, kQ, d int32
	var e, Z, af, G, ag, kR, ah, aa, O, c, i, U, kS, K, ab, pd int32
	var kT, as, cV, pe, eV, bQ, ba, pf, cW, pg, kU, cX, eW, eX, kV, cY int32
	var kW, cZ, c0, kX, kY, kZ, k0, eY, c1, ph, k1, k2, k3, k4, k5, eZ int32
	var k6, k7, k8, k9, la, lb, lc, e0, e1, e2, c2, aD, c3, c4, c5, pi int32
	var pj, ld, le, lf, lg, c6, aE, aF, e3, aG, e4, e5, c7, I, pk, pl int32
	var bb, bR, bS, ai, e6, pm, lh, li, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, pn, lj, po, pp, lk, ll, bT, c8, bU, c9, bV, bc, pq, pr int32
	var lm, fh, J, ps, pt, ln, pu, L, pv, at, pw, lo, lp, lq, bd, lr int32
	var be, bW, bf, bX, da, fi, fj, ls, lt, lu, lv, bg, bh, bi, bY, bZ int32
	var px, lw, lx, ly, lz, Q, aj, lA, ak, al, lB, lC, lD, am, b0, py int32
	var pz, b1, lE, b2, pA, db, aH, an, pB, b3, pC, pD, pE, pF, pG, au int32
	var pH, pI, pJ, pK, pL, pM, pN, pO, b4, dc, dd, fk, lF, lG, lH, lI int32
	var pP, pQ, pR, pS, pT, pU, pV, lJ, pW, fl, lK, pX, pY, pZ, p0, p1 int32
	var de, df, fm, fn, fo, fp, p2, lL, p3, p4, fq, p5, fr, fs, p6, lM int32
	var p7, p8, p9, qa, qb, qc, av, qd, qe, qf, qg, qh, dg, lN, lO, ft int32
	var aI, qi, dh, aw, qj, qk, ql, aJ, qm, qn, b5, di, qo, qp, qq, dj int32
	var fu, fv, fw, fx, lP, fy, fz, fA, fB, fC, fD, qr, lQ, lR, lS, lT int32
	var lU, lV, ao, lW, fE, b6, fF, fG, fH, ax, dk, lX, qs, lY, lZ, dl int32
	var aK, aL, V, qt, qu, bj, b7, dm, ap, fI, qv, l5, l6, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, qw, qx, qy, l7, l8, l9, fT, ma, aM int32
	var W, qz, mb, mc, md, fU, R, b8, aN, aO, b9, dn, ca, cb, me, mf int32
	var mg, mh, fV, aP, mi, mj, mk, ml, mm, mn, fW, mo, mp, mq, do, mr int32
	var ms, fX, fY, mt, ac, dp, bk, aQ, aR, aS, cc, fZ, mu, dq, dr, ds int32
	var dt, du, dv, dw, qA, qB, qC, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, qD, dx, dy, bl, dz, gc, dA, dB, dC, dD, dE, dF, dG int32
	var qE, dH, mv, mw, mx, gd, bm, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, qF, my, mz, mA, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, qG, mB, qH, qI, qJ, qK, qL int32
	var qM, qN, mC, qO, qP, qQ, qR, qS, qT, qU, mD, qV, qW, bn, gJ, qX int32
	var mE, qY, qZ, q0, q1, q2, q3, q4, q5, mF, q6, q7, q8, q9, ra, rb int32
	var rc, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, rd, mG, re, rf, rg, rh, ri, rj, rk, mH, rl, rm, rn, ro, rp int32
	var rq, rr, mI, rs, rt, bo, g0, ru, mJ, rv, rw, rx, ry, rz, rA, rB int32
	var rC, mK, rD, rE, rF, rG, rH, rI, rJ, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, rK, mL, rL, rM, rN, rO, rP int32
	var rQ, rR, mM, rS, rT, rU, rV, rW, rX, rY, mN, rZ, r0, hh, r1, mO int32
	var mP, r2, r3, r4, r5, r6, r7, r8, r9, mQ, sa, sb, sc, sd, se, sf int32
	var sg, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, sh, mR, si, sj, sk, sl, sm, sn, so, mS, sp, sq, sr, ss, st int32
	var su, sv, mT, sw, sx, bp, hy, sy, mU, sz, sA, sB, sC, sD, sE, sF int32
	var sG, mV, sH, sI, sJ, sK, sL, sM, sN, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, sO, mW, sP, sQ, sR, sS, sT int32
	var sU, sV, mX, sW, sX, sY, sZ, s0, s1, s2, mY, s3, s4, bq, hP, s5 int32
	var mZ, s6, s7, s8, s9, ta, tb, tc, td, m0, te, tf, tg, th, ti, tj int32
	var tk, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, tl, m1, tm, tn, to, tp, tq, tr, ts, m2, tt, tu, tv, tw, tx int32
	var ty, tz, m3, tA, tB, br, h6, tC, m4, tD, tE, tF, tG, tH, tI, tJ int32
	var tK, m5, tL, tM, tN, tO, tP, tQ, tR, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, tS, m6, tT, tU, tV, tW, tX int32
	var tY, tZ, m7, t0, t1, t2, t3, t4, t5, t6, m8, t7, t8, bs, io, t9 int32
	var m9, ua, ub, uc, ud, ue, uf, ug, uh, na, ui, uj, uk, ul, um, un int32
	var uo, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, up, nb, uq, ur, us, ut, uu, uv, uw, nc, ux, uy, uz, uA, uB int32
	var uC, uD, nd, uE, uF, bt, iF, uG, ne, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, nf, uP, uQ, uR, uS, uT, uU, uV, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, uW, ng, uX, uY, uZ, u0, u1 int32
	var u2, u3, nh, u4, u5, u6, u7, u8, u9, va, ni, vb, vc, bu, iG, vd int32
	var nj, ve, vf, vg, vh, vi, vj, vk, vl, nk, vm, vn, vo, vp, vq, vr int32
	var vs, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, vt, nl, vu, vv, vw, vx, vy, vz, vA, nm, vB, vC, vD, vE, vF int32
	var vG, vH, nn, vI, vJ, bv, iH, vK, no, vL, vM, vN, vO, vP, vQ, vR int32
	var vS, np, vT, vU, vV, vW, vX, vY, vZ, aq, X, cd, ce, aT, cf, bw int32
	var aU, cg, bx, aV, aW, aX, aY, ad, ay, v0, nq, nr, ee, aZ, az, by int32
	var v1, v2, bz, ch, ci, a0, iI, iJ, iK, iL, iM, iN, iO, iP, v3, v4 int32
	var v5, ns, iQ, iR, nt, iS, a1, v6, iT, cj, iU, nu, iV, ar, iW, v7 int32
	var nv, ck, iX, nw, v8, nx, ef, iY, iZ, v9, ny, eg, eh, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, bA, cv, cw, cx, cy, cz, wa, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, wb, nL, wc, wd, we, wf int32
	var wg, wh, wi, nM, wj, wk, wl, wm, wn, wo, wp, nN, wq, wr, bB, jg int32
	var ws, nO, wt, wu, wv, ww, wx, wy, wz, wA, nP, wB, wC, wD, wE, wF int32
	var wG, wH, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, wI, nQ, wJ, wK, wL, wM, wN, wO, wP, nR, wQ, wR, wS, wT int32
	var wU, wV, wW, nS, wX, wY, bC, jx, wZ, nT, w0, w1, w2, w3, w4, w5 int32
	var w6, w7, nU, w8, w9, xa, xb, xc, xd, xe, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, xf, ob, xg, xh, xi, xj int32
	var xk, xl, xm, oc, xn, xo, xp, xq, xr, xs, xt, od, xu, xv, bD, jy int32
	var xw, oe, xx, xy, xz, xA, xB, xC, xD, xE, of, xF, xG, xH, xI, xJ int32
	var xK, xL, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, xM, xN, xO, xP, xQ, xR, H, xS, xT, xU int32
	var cA, xV, xW, xX, xY, xZ, cB, ei, jz, jA, cC, og, oh, x0, cD, cE int64
	var jB, oi, oj, ok, ej, S, g, f, h, jC, aA, ol, om, jD, N, cF int64
	var P, jE, jF, ek, el, cG, bE, bF, jG, a2, on, x1, oo, x2, em, op int64
	var x3, oq, x4, or, os, jH, ot, ou, x5, ov, ow, ox, cH, jI, jJ, a3 int64
	var a4, a5, en, eo, ep, eq, er, es, oy, et, eu, ev, jK, bG, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, ks, aB, a6, a7, cI, x6, eH, kt, bH, bI, oz, oA int64
	var oB, cJ, cK, cL, cM, cN, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int64
	var oC, oD, oE, oF, oG, A, B, C, D, E int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = qY, rv, r2, sz, s6, tD, ua, uH, ve, vL, wt, w0, xx
	T = 0
	cA = 0
	oH = m.G1
	if oH == 2 {
		goto q
	}
	bJ = l0
	aC = l1
	a8 = l2
	Y = l3
	ae = l4
	eI = T
	kE = T
	eJ = T
	cB = cA
	eK = T
	eL = T
	ei = cA
	kF = T
	cO = T
	bK = T
	eM = T
	eN = T
	jz = cA
	jA = cA
	cC = cA
r:
	o1 = m.G1
	if o1 == 2 {
		goto s
	}
	bL = T
t:
	o8 = m.G1
	if o8 == 0 {
		goto u
	}
	cP = kE
	bM = kF
v:
	pa = m.G1
	if pa == 0 {
		goto w
	}
	a9 = eI
	bO = cP
	eS = eJ
	cR = eK
	cS = eL
	cT = eM
	bP = eN
	cD = jz
	cE = jA
x:
	pb = m.G1
	if pb == 0 {
		goto y
	}
	eT = eS
	eU = cS
	jB = ei
	cU = cO
z:
	pc = m.G1
	if pc == 0 {
		goto A
	}
	oj = cB
	kQ = cU
	ok = cC
B:
	d = bJ
	e = aC
	Z = a8
	af = Y
	G = ae
	ag = a9
	kR = bO
	ah = eT
	ej = oj
	aa = cR
	O = eU
	S = jB
	c = bM
	i = bL
	U = kQ
	kS = bK
	K = cT
	ab = bP
	g = cD
	f = cE
	h = ok
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = m.G1
	if pd == 0 {
		goto D
	}
	as = kR
	cV = kS
E:
	pe = m.G1
	if pe == 0 {
		goto F
	}
	bQ = as
	aA = ej
	ba = cV
G:
	pf = m.G1
	if pf == 0 {
		goto H
	}
	cW = bQ
I:
	pg = m.G1
	if pg == 0 {
		goto J
	}
	c6 = Z
	aE = af
	aF = ag
	e3 = cW
	aG = ah
	jD = aA
	e4 = aa
	N = S
	e5 = U
	c7 = ba
	I = ab
K:
	pk = m.G1
	if pk == 0 {
		goto L
	}
	fc = c6
	fd = e3
	fe = e4
	ff = O
	fg = e5
M:
	pn = m.G1
	lj = 0
	if base.B2i32(pn == lj)|base.B2i32(i == lj) != 0 {
		goto N
	}
	lk = aF
O:
	ll = fc
	bT = aE
	c8 = fd
	bU = fe
	c9 = ff
	bV = fg
	bc = lk
P:
	pq = m.G1
	if pq == 0 {
		goto Q
	}
	fh = ll
	P = jD
	J = c7
R:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	L = c9
T:
	pv = m.G1
	if pv == 0 {
		goto U
	}
	lx = fh
	ly = bT
	lz = bc
	Q = c8
	aj = aG
	lA = bU
	ak = bV
	al = K
V:
	lB = lx
	lC = ly
	lD = G
	am = lz
	b0 = lA
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = m.G1
	if py == 0 {
		goto X
	}
	db = lB
	aH = lC
	an = lD
Y:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	qh = m.G1
	if qh == 0 {
		goto ab
	}
	lO = db
	ft = am
	aI = b0
ac:
	qi = m.G1
	if qi == 0 {
		goto ad
	}
	dh = lO
	aw = aH
ae:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	ql = m.G1
	if ql == 0 {
		goto ah
	}
	b5 = dh
	di = ft
ai:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(i == 4) != 0 {
		goto aj
	}
ak:
	qq = m.G1
	if qq == 0 {
		cl = d
		cm = e
		cn = b5
		co = aw
		cp = an
		cq = di
		cr = Q
		cs = aj
		cJ = P
		ct = aI
		cu = L
		cK = N
		bA = c
		cv = i
		cw = ak
		cx = J
		cy = al
		cz = I
		cL = g
		cM = f
		cN = h
		goto b
	}
	dj = b5
	fu = aw
	fv = an
	fw = di
	fx = Q
	lP = aj
	jE = P
	fy = aI
	fz = L
	jF = N
	fA = ak
	fB = J
	fC = al
	fD = I
al:
	qr = m.G1
	if qr == 0 {
		goto am
	}
	lS = dj
	lT = lP
an:
	lU = lS
	lV = fu
	ao = fv
	lW = fw
	fE = fx
	b6 = lT
	ek = jE
	fF = fy
	fG = fz
	el = jF
	fH = fA
	ax = fB
	dk = fC
	lX = fD
ao:
	qs = m.G1
	if qs == 0 {
		goto ap
	}
	dl = lU
	aK = lV
	aL = lW
	V = lX
aq:
	qt = m.G1
	if qt == 0 {
		goto ar
	}
	fO = dl
	fP = fE
	fQ = fF
	fR = fG
	fS = fH
as:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(i == 5) != 0 {
		goto at
	}
	l7 = fR
au:
	l8 = fO
	l9 = aK
	fT = fP
	ma = fQ
	aM = fS
	W = l7
av:
	qz = m.G1
	if qz == 0 {
		goto aw
	}
	dq = l8
	dr = l9
	ds = aL
	dt = fT
	du = b6
	en = ek
	dv = ma
	eo = el
	dw = dk
	ep = g
ax:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(i == 6) != 0 {
		goto ay
	}
az:
	qC = m.G1
	if qC == 0 {
		cl = d
		cm = e
		cn = dq
		co = dr
		cp = ao
		cq = ds
		cr = dt
		cs = du
		cJ = en
		ct = dv
		cu = W
		cK = eo
		bA = c
		cv = i
		cw = aM
		cx = ax
		cy = dw
		cz = V
		cL = ep
		cM = f
		cN = h
		goto b
	}
	f0 = dq
	f1 = dr
	f2 = ao
	f3 = ds
	f4 = dt
	f5 = du
	eq = en
	f6 = dv
	f7 = W
	er = eo
	f8 = aM
	f9 = ax
	ga = dw
	gb = V
	es = ep
i:
	qD = m.G1
	if qD != 0 {
		goto aA
	}
	oy = er*es + eq
aB:
	dx = f0
	dy = f1
	bl = f2
	dz = f3
	gc = f4
	dA = f5
	et = eq
	dB = f6
	dC = f7
	eu = oy
	dD = f8
	dE = f9
	dF = ga
	dG = gb
	ev = es
j:
	qE = m.G1
	if qE == 0 {
		goto aC
	}
	mw = gc
	mx = dA
aD:
	gd = d
	bm = e
	ge = dx
	gf = dy
	gg = bl
	gh = dz
	gi = mw
	gj = mx
	jK = et
	gk = dB
	gl = dC
	bG = eu
	gm = c
	gn = i
	gp = dD
	gq = dE
	gr = dF
	gs = dG
	jL = ev
	jM = f
	jN = h
aE:
	qF = m.G1
	if qF == 0 {
		goto aF
	}
	gt = gd
	gu = bm
	gv = ge
	gw = gf
	gx = gg
	gy = gh
	gz = gi
	gA = gj
	jO = jK
	gB = gk
	gC = gl
	jP = bG
	gD = gm
	gE = gn
	gF = gp
	gG = gq
	gH = gr
	gI = gs
	jQ = jL
	jR = jM
	jS = jN
aG:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(gE == 7) != 0 {
		goto aH
	}
aI:
	rc = m.G1
	if rc == 0 {
		goto aJ
	}
	gK = gt
	gL = gu
	gM = gv
	gN = gw
	gO = gx
	gP = gy
	gQ = gz
	gR = gA
	jT = jO
	gS = gB
	gT = gC
	jU = jP
	gU = gD
	gV = gE
	gW = gF
	gX = gG
	gY = gH
	gZ = gI
	jV = jQ
	jW = jR
	jX = jS
aK:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(gV == 8) != 0 {
		goto aL
	}
aM:
	rJ = m.G1
	if rJ == 0 {
		goto aN
	}
	g1 = gK
	g2 = gL
	g3 = gM
	g4 = gN
	g5 = gO
	g6 = gP
	g7 = gQ
	g8 = gR
	jY = jT
	g9 = gS
	ha = gT
	jZ = jU
	hb = gU
	hc = gV
	hd = gW
	he = gX
	hf = gY
	hg = gZ
	j0 = jV
	j1 = jW
	j2 = jX
aO:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(hc == 9) != 0 {
		goto aP
	}
aQ:
	sg = m.G1
	if sg == 0 {
		goto aR
	}
	hi = g1
	hj = g2
	hk = g3
	hl = g4
	hm = g5
	hn = g6
	ho = g7
	hp = g8
	j3 = jY
	hq = g9
	hr = ha
	j4 = jZ
	hs = hb
	ht = hc
	hu = hd
	hv = he
	hw = hf
	hx = hg
	j5 = j0
	j6 = j1
	j7 = j2
aS:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(ht == 10) != 0 {
		goto aT
	}
aU:
	sN = m.G1
	if sN == 0 {
		goto aV
	}
	hz = hi
	hA = hj
	hB = hk
	hC = hl
	hD = hm
	hE = hn
	hF = ho
	hG = hp
	j8 = j3
	hH = hq
	hI = hr
	j9 = j4
	hJ = hs
	hK = ht
	hL = hu
	hM = hv
	hN = hw
	hO = hx
	ka = j5
	kb = j6
	kc = j7
aW:
	sO = m.G1
	if base.B2i32(sO == 0)|base.B2i32(hK == 11) != 0 {
		goto aX
	}
aY:
	tk = m.G1
	if tk == 0 {
		goto aZ
	}
	hQ = hz
	hR = hA
	hS = hB
	hT = hC
	hU = hD
	hV = hE
	hW = hF
	hX = hG
	kd = j8
	hY = hH
	hZ = hI
	ke = j9
	h0 = hJ
	h1 = hK
	h2 = hL
	h3 = hM
	h4 = hN
	h5 = hO
	kf = ka
	kg = kb
	kh = kc
a0:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(h1 == 12) != 0 {
		goto a1
	}
a2:
	tR = m.G1
	if tR == 0 {
		goto a3
	}
	h7 = hQ
	h8 = hR
	h9 = hS
	ia = hT
	ib = hU
	ic = hV
	id = hW
	ie = hX
	ki = kd
	ig = hY
	ih = hZ
	kj = ke
	ii = h0
	ij = h1
	ik = h2
	il = h3
	im = h4
	in = h5
	kk = kf
	kl = kg
	km = kh
a4:
	tS = m.G1
	if base.B2i32(tS == 0)|base.B2i32(ij == 13) != 0 {
		goto a5
	}
a6:
	uo = m.G1
	if uo == 0 {
		goto a7
	}
	ip = h7
	iq = h8
	ir = h9
	is = ia
	it = ib
	iu = ic
	iv = id
	iw = ie
	kn = ki
	ix = ig
	iy = ih
	ko = kj
	iz = ii
	iA = ij
	iB = ik
	iC = il
	iD = im
	iE = in
	kp = kk
	kq = kl
	kr = km
a8:
	up = m.G1
	if base.B2i32(up == 0)|base.B2i32(iA == 14) != 0 {
		goto a9
	}
ba:
	uV = m.G1
	if uV == 0 {
		goto bb
	}
	dI = ip
	dJ = iq
	dK = ir
	dL = is
	dM = it
	dN = iu
	dO = iv
	dP = iw
	ew = kn
	dQ = ix
	dR = iy
	ex = ko
	dS = iz
	dT = iA
	dU = iB
	dV = iC
	dW = iD
	dX = iE
	ey = kp
	ez = kq
	eA = kr
k:
	uW = m.G1
	if base.B2i32(uW == 0)|base.B2i32(dT == 15) != 0 {
		goto bc
	}
bd:
	vs = m.G1
	if vs == 0 {
		goto be
	}
	dY = dI
	dZ = dJ
	d0 = dK
	d1 = dL
	d2 = dM
	d3 = dN
	d4 = dO
	d5 = dP
	eB = ew
	d6 = dQ
	d7 = dR
	eC = ex
	d8 = dS
	d9 = dT
	ea = dU
	eb = dV
	ec = dW
	ed = dX
	eD = ey
	eE = ez
	eF = eA
l:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(d9 == 16) != 0 {
		goto bf
	}
bg:
	vZ = m.G1
	if vZ == 0 {
		goto bh
	}
	aq = dY
	X = dZ
	cd = d0
	ce = d1
	aT = d2
	cf = d3
	bw = d4
	aU = d5
	eG = eB
	cg = d6
	bx = d7
	ks = eC
	aV = d8
	aW = d9
	aX = ea
	aY = eb
	ad = ec
	ay = ed
	aB = eD
	a6 = eE
	a7 = eF
m:
	v0 = m.G1
	if v0 == 0 {
		goto bi
	}
	ee = cd
	aZ = ce
	az = cf
	kt = eG
	by = cg
	bH = ks
bj:
	v1 = m.G1
	if v1 == 0 {
		goto bk
	}
	iM = ee
	iN = bw
	iO = aU
	iP = bx
bl:
	v3 = m.G1
	if base.B2i32(v3 == 0)|base.B2i32(aW == 17) != 0 {
		goto bm
	}
	ns = aZ
bn:
	iQ = iM
	iR = iN
	nt = iO
	iS = iP
	a1 = ns
bo:
	v6 = m.G1
	if v6 == 0 {
		goto bp
	}
	nF = aq
	nG = iQ
	nH = aT
	nI = az
	nJ = iR
	nK = nt
	oB = kt
bq:
	cl = nF
	cm = X
	cn = nG
	co = a1
	cp = nH
	cq = nI
	cr = nJ
	cs = nK
	cJ = oB
	ct = by
	cu = iS
	cK = bH
	bA = aV
	cv = aW
	cw = aX
	cx = aY
	cy = ad
	cz = ay
	cL = aB
	cM = a6
	cN = a7
b:
	wa = m.G1
	if wa == 0 {
		goto br
	}
	i0 = cl
	i1 = cm
	i2 = cn
	i3 = co
	i4 = cp
	i5 = cq
	i6 = cr
	i7 = cs
	ku = cJ
	i8 = ct
	i9 = cu
	kv = cK
	ja = bA
	jb = cv
	jc = cw
	jd = cx
	je = cy
	jf = cz
	kw = cL
	kx = cM
	ky = cN
bs:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(jb == 18) != 0 {
		goto bt
	}
bu:
	wH = m.G1
	if wH == 0 {
		goto bv
	}
	jh = i0
	ji = i1
	jj = i2
	jk = i3
	jl = i4
	jm = i5
	jn = i6
	jo = i7
	kz = ku
	jp = i8
	jq = i9
	kA = kv
	jr = ja
	js = jb
	jt = jc
	ju = jd
	jv = je
	jw = jf
	kB = kw
	kC = kx
	kD = ky
bw:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(js == 19) != 0 {
		goto bx
	}
by:
	xe = m.G1
	if xe == 0 {
		goto bz
	}
	nV = jh
	nW = ji
	nX = jj
	nY = jk
	nZ = jl
	n0 = jm
	n1 = jn
	n2 = jo
	oC = kz
	n3 = jp
	n4 = jq
	oD = kA
	n5 = jr
	n6 = js
	n7 = jt
	n8 = ju
	n9 = jv
	oa = jw
	oE = kB
	oF = kC
	oG = kD
bA:
	xf = m.G1
	if base.B2i32(xf == 0)|base.B2i32(n6 == 20) != 0 {
		goto bB
	}
bC:
	xL = m.G1
	if xL == 0 {
		goto bD
	}
	m.StepsLeft = b
	return
q:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 100
	oL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(F)))
	oN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	oP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	oQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	oS = *(*int32)(unsafe.Add(a, uint32(F)+28))
	xV = *(*int64)(unsafe.Add(a, uint32(F)+32))
	oT = *(*int32)(unsafe.Add(a, uint32(F)+40))
	oU = *(*int32)(unsafe.Add(a, uint32(F)+44))
	xW = *(*int64)(unsafe.Add(a, uint32(F)+48))
	oV = *(*int32)(unsafe.Add(a, uint32(F)+56))
	oW = *(*int32)(unsafe.Add(a, uint32(F)+60))
	oX = *(*int32)(unsafe.Add(a, uint32(F)+64))
	oY = *(*int32)(unsafe.Add(a, uint32(F)+68))
	oZ = *(*int32)(unsafe.Add(a, uint32(F)+72))
	xX = *(*int64)(unsafe.Add(a, uint32(F)+76))
	xY = *(*int64)(unsafe.Add(a, uint32(F)+84))
	xZ = *(*int64)(unsafe.Add(a, uint32(F)+92))
	o0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = oM
	aC = o0
	a8 = oN
	Y = oO
	ae = oP
	eI = oQ
	kE = oR
	eJ = oS
	cB = xV
	eK = oT
	eL = oU
	ei = xW
	kF = oV
	cO = oW
	bK = oX
	eM = oY
	eN = oZ
	jz = xX
	jA = xY
	cC = xZ
	goto r
a:
	xM = m.G2
	xN = *(*int32)(unsafe.Add(a, uint32(xM)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = z
	xO = m.G2
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = xQ + 4
	xR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(H)+76)) = C
	*(*int64)(unsafe.Add(a, uint32(H)+84)) = D
	*(*int64)(unsafe.Add(a, uint32(H)+92)) = E
	xS = m.G2
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xS))) = xU + 100
	m.StepsLeft = b
	return
s:
	o2 = m.G2
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = o4 - 4
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	bL = o7
	goto t
u:
	o9 = m.G0
	kG = o9 - 528
	m.G0 = kG
	cP = base.B2i32(uint32(ae) <= uint32(Y))
	bM = kG
	goto v
w:
	if cP == 0 {
		goto bE
	}
	kI = eI
	kJ = cP
	kK = eJ
	kL = eK
	kM = eM
bF:
	og = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = og
	*(*int64)(unsafe.Add(a, uint32(aC))) = og
	cl = bJ
	cm = aC
	cn = a8
	co = Y
	cp = ae
	cq = kI
	cr = kJ
	cs = kK
	cJ = cB
	ct = kL
	cu = eL
	cK = ei
	bA = bM
	cv = bL
	cw = cO
	cx = bK
	cy = kM
	cz = eN
	cL = jz
	cM = jA
	cN = cC
	goto b
n:
	oh = base.I64_extend_i32_u(a8)
	x0 = base.I64_div_u_s(int64(-1), oh)
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[51]))))
	a9 = cQ
	bO = eO
	eS = bN
	cR = eP
	cS = base.B2i32(kN == 255)
	cT = eQ
	bP = kN
	cD = oh
	cE = x0
	goto x
bE:
	eO = ae - Y
	cQ = 0
	eP = eO
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = Y + cQ
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	switch bN - 46 {
	case 0, 2:
		goto bH
	case 1:
		goto n
	default:
	}
	if bN != 95 {
		goto n
	}
bH:
	kH = eP + 3
	eR = cQ + 1
	if eR+Y != ae {
		cQ = eR
		eP = kH
		goto bG
	}
	kI = eR
	kJ = eO
	kK = bN
	kL = kH
	kM = eQ
	goto bF
y:
	if cS != 0 {
		gt = bJ
		gu = aC
		gv = a8
		gw = Y
		gx = ae
		gy = a9
		gz = bO
		gA = eS
		jO = cB
		gB = cR
		gC = cS
		jP = ei
		gD = bM
		gE = bL
		gF = cO
		gG = bK
		gH = cT
		gI = bP
		jQ = cD
		jR = cE
		jS = cC
		goto aG
	}
	kO = Y + a9
	kP = kO + 1
	eT = kP
	eU = kO
	jB = base.I64_extend_i32_u(bP)
	cU = base.B2i32(uint32(ae) <= uint32(kP))
	goto z
A:
	if cU != 0 {
		gd = bJ
		bm = aC
		ge = a8
		gf = Y
		gg = ae
		gh = a9
		gi = bO
		gj = eT
		jK = cB
		gk = cR
		gl = eU
		bG = jB
		gm = bM
		gn = bL
		gp = cU
		gq = bK
		gr = cT
		gs = bP
		jL = cD
		jM = cE
		jN = cC
		goto aE
	}
	oi = cD * cE
	oj = oi
	kQ = bO - a9
	ok = oi ^ -1
	goto B
D:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	as = kT
	cV = base.B2i32(kT == 46)
	goto E
F:
	if cV != 0 {
		dx = Z
		dy = af
		bl = G
		dz = ag
		gc = as
		dA = ah
		et = ej
		dB = aa
		dC = O
		eu = S
		dD = U
		dE = cV
		dF = K
		dG = ab
		ev = g
		goto j
	}
	eV = base.B2i32(as == 95)
	if as == 95 {
		dx = Z
		dy = af
		bl = G
		dz = ag
		gc = as
		dA = ah
		et = ej
		dB = aa
		dC = O
		eu = S
		dD = U
		dE = eV
		dF = K
		dG = ab
		ev = g
		goto j
	}
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[51]))))
	if jC == 255 {
		gK = d
		gL = e
		gM = Z
		gN = af
		gO = G
		gP = ag
		gQ = as
		gR = ah
		jT = jC
		gS = aa
		gT = O
		jU = S
		gU = c
		gV = i
		gW = U
		gX = eV
		gY = K
		gZ = ab
		jV = g
		jW = f
		jX = h
		goto aK
	}
	bQ = base.B2i32(uint64(f) < uint64(S))
	aA = jC
	ba = eV
	goto G
H:
	if bQ == 0 {
		goto bI
	}
bJ:
	cW = base.B2i32(uint32(G) <= uint32(K))
	goto I
bI:
	if S != f {
		f0 = Z
		f1 = af
		f2 = G
		f3 = ag
		f4 = bQ
		f5 = ah
		eq = aA
		f6 = aa
		f7 = O
		er = S
		f8 = U
		f9 = ba
		ga = K
		gb = ab
		es = g
		goto i
	}
	if uint64(aA) <= uint64(h) {
		f0 = Z
		f1 = af
		f2 = G
		f3 = ag
		f4 = bQ
		f5 = ah
		eq = aA
		f6 = aa
		f7 = O
		er = S
		f8 = U
		f9 = ba
		ga = K
		gb = ab
		es = g
		goto i
	}
	goto bJ
J:
	if cW != 0 {
		dj = Z
		fu = af
		fv = G
		fw = ag
		fx = cW
		lP = ah
		jE = aA
		fy = aa
		fz = O
		jF = S
		fA = U
		fB = ba
		fC = K
		fD = ab
		goto al
	}
	kU = 0
	if uint32(ag+(af-G)) <= 4294967292 {
		goto bK
	}
	k1 = K
	k2 = kU
	k3 = U
	k4 = ba
bL:
	k5 = aa & 3
	eZ = k1
	k6 = k2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	k8 = base.B2i32(k7 != 95)
	k9 = k8 & base.B2i32(k7 != 46)
	la = k6 + k9
	lb = 1
	lc = eZ + lb
	e0 = k5 - lb
	if e0 != 0 {
		k5 = e0
		eZ = lc
		k6 = la
		goto bM
	}
	e1 = k9
	e2 = e0
	c2 = lc
	aD = la
	c3 = k8
	c4 = k3
	c5 = k4
bN:
	pi = base.B2i32(Z != 10)
	if Z != 10 {
		aq = d
		X = e
		cd = pi
		ce = e1
		aT = G
		cf = e2
		bw = c2
		aU = aD
		eG = aA
		cg = c3
		bx = O
		ks = S
		aV = c
		aW = i
		aX = c4
		aY = c5
		ad = K
		ay = ab
		aB = g
		a6 = f
		a7 = h
		goto m
	}
	pj = base.B2i32(uint32(aD) < 2017)
	if uint32(aD) < 2017 {
		lU = pj
		lV = e1
		ao = G
		lW = e2
		fE = c2
		b6 = aD
		ek = aA
		fF = c3
		fG = O
		el = S
		fH = c4
		ax = c5
		dk = K
		lX = ab
		goto ao
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ld
	ol = base.I64_div_u_s(base.I64_extend_i32_u(aD)+8, int64(9))
	om = int64(uint64(ol*30618) >> 15)
	le = 2
	lf = base.I32_wrap_i64(om) + le
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = base.B2i32(lg == ld)
	aE = lf << (uint(le) % 32)
	aF = lg
	e3 = c2
	aG = aD
	jD = om
	e4 = c3
	N = ol
	e5 = c4
	c7 = c5
	I = lf
	goto K
bK:
	cX = U & 3
	eW = U & -4
	eX = 0
	kV = kU
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = eX + O
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	cZ = 95
	c0 = 46
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cY+2))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+3))))
	k0 = base.B2i32(kZ != cZ) & base.B2i32(kZ != c0)
	eY = base.B2i32(kY != cZ)&base.B2i32(kY != c0) + (base.B2i32(kX != cZ)&base.B2i32(kX != c0) + (kV + base.B2i32(kW != cZ)&base.B2i32(kW != c0))) + k0
	c1 = eX + 4
	if eW != c1 {
		eX = c1
		kV = eY
		goto bO
	}
	ph = base.B2i32(cX == 0)
	if cX == 0 {
		e1 = c1
		e2 = k0
		c2 = ph
		aD = eY
		c3 = aa
		c4 = eW
		c5 = cX
		goto bN
	}
	k1 = c1 + O
	k2 = eY
	k3 = eW
	k4 = cX
	goto bL
L:
	if c6 != 0 {
		e7 = c6
		e8 = e3
		e9 = e4
		fa = O
		fb = e5
		goto c
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bR = pl - bb
	bS = aF + bb
	ai = (-12 - bS) & 3
	e6 = base.B2i32(uint32(bR) < uint32(ai))
	if uint32(bR) < uint32(ai) {
		e7 = bR
		e8 = bb
		e9 = ai
		fa = bS
		fb = e6
		goto c
	}
	pm = base.B2i32(uint32(bR-ai) < uint32(aE))
	if uint32(bR-ai) < uint32(aE) {
		e7 = pm
		e8 = bb
		e9 = ai
		fa = bS
		fb = e6
		goto c
	}
	lh = ai + (aE + bb)
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = lh
	li = bS + 12
	ll = li
	bT = lh
	c8 = bb
	bU = ai
	c9 = bS
	bV = e6
	bc = ai + li
	goto P
c:
	fc = e7
	fd = e8
	fe = e9
	ff = fa
	fg = fb
	goto M
N:
	m.StepsLeft = b - 1
	po = Fn11581(m, d, aE, 4)
	a = m.M
	b = m.StepsLeft
	pp = m.G1
	if pp == 1 {
		j = d
		k = e
		l = fc
		n = aE
		o = G
		p = aF
		q = fd
		r = aG
		A = jD
		s = fe
		t = ff
		B = N
		u = c
		v = fg
		w = c7
		x = K
		y = I
		C = g
		D = f
		E = h
		z = 0
		goto a
	}
	lk = po
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = bc
	cF = N + base.I64_extend_i32_u(I)*12
	pr = base.B2i32(1073740800 <= uint64(cF))
	if 1073740800 <= uint64(cF) {
		g1 = d
		g2 = e
		g3 = pr
		g4 = bT
		g5 = G
		g6 = bc
		g7 = c8
		g8 = aG
		jY = cF
		g9 = bU
		ha = c9
		jZ = N
		hb = c
		hc = i
		hd = bV
		he = c7
		hf = K
		hg = I
		j0 = g
		j1 = f
		j2 = h
		goto aO
	}
	lm = base.I32_wrap_i64(cF) << 2
	fh = lm
	P = cF
	J = lm + 4096
	goto R
S:
	m.StepsLeft = b - 1
	pt = Fn5790(m, J)
	a = m.M
	b = m.StepsLeft
	ln = 1
	pu = m.G1
	if pu == ln {
		j = d
		k = e
		l = fh
		n = bT
		o = G
		p = bc
		q = c8
		r = aG
		A = P
		s = bU
		t = c9
		B = N
		u = c
		v = bV
		w = J
		x = K
		y = I
		C = g
		D = f
		E = h
		z = ln
		goto a
	}
	L = pt
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = L + J
	at = base.I32_wrap_i64(N)
	pw = base.B2i32(uint32(J>>2) < uint32(at))
	if uint32(J>>2) < uint32(at) {
		hi = d
		hj = e
		hk = pw
		hl = bT
		hm = G
		hn = bc
		ho = at
		hp = aG
		j3 = P
		hq = bU
		hr = L
		j4 = N
		hs = c
		ht = i
		hu = bV
		hv = J
		hw = K
		hx = I
		j5 = g
		j6 = f
		j7 = h
		goto aS
	}
	lo = 9
	lp = base.I32_rem_u_s(aG, lo)
	if lp != 0 {
		goto bP
	}
	lq = lo
bQ:
	bd = L + at<<2
	lr = 0
	be = at
	bW = lr
	bf = lq
	bX = lr
	da = K
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if fi == 46 {
		bg = be
		bh = bW
		bi = bf
		bY = bX
		goto d
	}
	if fi == 95 {
		bg = be
		bh = bW
		bi = bf
		bY = bX
		goto d
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+uint32(_consts[51]))))
	if fj == 255 {
		hz = d
		hA = e
		hB = be
		hC = bW
		hD = G
		hE = fj
		hF = at
		hG = bf
		j8 = P
		hH = bX
		hI = L
		j9 = N
		hJ = c
		hK = i
		hL = bd
		hM = J
		hN = da
		hO = I
		ka = g
		kb = f
		kc = h
		goto aW
	}
	ls = fj + bW*10
	lt = bX + 1
	if lt != bf {
		bg = be
		bh = ls
		bi = bf
		bY = lt
		goto d
	}
	lu = be - 1
	*(*int32)(unsafe.Add(a, uint32(L+lu<<2))) = ls
	lv = 0
	bg = lu
	bh = lv
	bi = 9
	bY = lv
d:
	bZ = da + 1
	px = base.B2i32(bZ != G)
	if bZ != G {
		be = bg
		bW = bh
		bf = bi
		bX = bY
		da = bZ
		goto bR
	}
	if bg != 0 {
		hQ = d
		hR = e
		hS = bg
		hT = bh
		hU = G
		hV = px
		hW = at
		hX = bi
		kd = P
		hY = bY
		hZ = L
		ke = N
		h0 = c
		h1 = i
		h2 = bd
		h3 = J
		h4 = bZ
		h5 = I
		kf = g
		kg = f
		kh = h
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1000000000
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	lw = bd + 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = lw
	lx = lw
	ly = bh
	lz = c
	Q = at
	aj = bi
	lA = 2
	ak = bd
	al = bZ
	goto V
bP:
	lq = lp
	goto bQ
X:
	pz = *(*int32)(unsafe.Add(a, uint32(am)))
	b1 = pz << 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+516))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+512))
	pA = base.B2i32(uint32((lE-b2)>>2) < uint32(b1))
	if uint32((lE-b2)>>2) < uint32(b1) {
		h7 = d
		h8 = e
		h9 = pA
		ia = b2
		ib = b1
		ic = am
		id = Q
		ie = aj
		ki = P
		ig = b0
		ih = L
		kj = N
		ii = c
		ij = i
		ik = ak
		il = J
		im = al
		in = I
		kk = g
		kl = f
		km = h
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(am+12))) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = b2 + b1<<2
	db = c + 512
	aH = am + 8
	an = b1
	goto Y
Z:
	b3 = 0
	pC = m.G1
	if pC == 2 {
		goto bS
	}
	b4 = aH
	dc = am
	dd = am
	fk = db
	lF = b3
	lG = b3
	lH = b3
	lI = b3
bT:
	pP = m.G1
	if pP == 2 {
		goto bU
	}
	lJ = b3
bV:
	pW = m.G1
	if pW == 0 {
		goto bW
	}
	de = dc
	df = dd
	fm = lF
	fn = lG
	fo = lH
	fp = lI
bX:
	p2 = m.G1
	lL = 0
	if base.B2i32(p2 == lL)|base.B2i32(lJ == lL) != 0 {
		goto bY
	}
bZ:
	p4 = m.G1
	if p4 == 0 {
		goto b0
	}
e:
	qg = m.G1
	if qg == 1 {
		j = d
		k = e
		l = db
		n = aH
		o = an
		p = am
		q = Q
		r = aj
		A = P
		s = b0
		t = L
		B = N
		u = c
		v = ak
		w = J
		x = al
		y = I
		C = g
		D = f
		E = h
		z = 2
		goto a
	}
	goto aa
bS:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 32
	pG = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(au)))
	pI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	pK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	pL = *(*int32)(unsafe.Add(a, uint32(au)+16))
	pM = *(*int32)(unsafe.Add(a, uint32(au)+20))
	pN = *(*int32)(unsafe.Add(a, uint32(au)+24))
	pO = *(*int32)(unsafe.Add(a, uint32(au)+28))
	b4 = pH
	dc = pI
	dd = pJ
	fk = pK
	lF = pO
	lG = pL
	lH = pM
	lI = pN
	goto bT
b1:
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = 0
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb + 4
	qc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(qc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = fn
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = fp
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = fm
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + 32
	goto e
bU:
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS - 4
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	lJ = pV
	goto bV
bW:
	fl = 4
	lK = b4 + fl
	pX = *(*int32)(unsafe.Add(a, uint32(lK)))
	pY = *(*int32)(unsafe.Add(a, uint32(dc+fl)))
	pZ = *(*int32)(unsafe.Add(a, uint32(dd+fl)))
	p0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	p1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = p1
	df = p0
	fm = pZ
	fn = lK
	fo = pX
	fp = pY
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn11917(m, fo, fp, de, fm, df, fk)
	a = m.M
	b = m.StepsLeft
	p3 = m.G1
	if p3 == 1 {
		goto b1
	}
	goto bZ
b0:
	fq = de + df
	if fq != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	goto e
b2:
	p5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	fr = fq
	fs = p5 + fq<<2 - 4
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if p6 != 0 {
		goto b5
	}
	lM = fr - 1
	if lM != 0 {
		fr = lM
		fs = fs - 4
		goto b4
	}
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(b4))) = fr
	goto e
ab:
	dg = b0 << 1
	lN = base.B2i32(uint32(dg) < uint32(Q))
	if uint32(dg) < uint32(Q) {
		lB = lN
		lC = aH
		lD = an
		am = aH
		b0 = dg
		goto W
	}
	lO = lN
	ft = aH
	aI = dg
	goto ac
ad:
	dh = c + 520
	aw = c + 512
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11923(m, dh, Q, L, c, aw)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == 1 {
		j = d
		k = e
		l = dh
		n = aw
		o = an
		p = ft
		q = Q
		r = aj
		A = P
		s = aI
		t = L
		B = N
		u = c
		v = ak
		w = J
		x = al
		y = I
		C = g
		D = f
		E = h
		z = 3
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5815(m, L, J)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	qm = base.B2i32(uint32(aJ) < 3)
	if uint32(aJ) < 3 {
		dI = d
		dJ = e
		dK = qm
		dL = aw
		dM = an
		dN = aJ
		dO = Q
		dP = aj
		ew = P
		dQ = aI
		dR = L
		ex = N
		dS = c
		dT = i
		dU = ak
		dV = J
		dW = al
		dX = I
		ey = g
		ez = f
		eA = h
		goto k
	}
	qn = base.B2i32(uint32(I) < uint32(aJ))
	if uint32(I) < uint32(aJ) {
		dI = d
		dJ = e
		dK = qn
		dL = aw
		dM = an
		dN = aJ
		dO = Q
		dP = aj
		ew = P
		dQ = aI
		dR = L
		ex = N
		dS = c
		dT = i
		dU = ak
		dV = J
		dW = al
		dX = I
		ey = g
		ez = f
		eA = h
		goto k
	}
	b5 = c + 520
	di = aJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn11924(m, d, e, b5, I)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == 1 {
		j = d
		k = e
		l = b5
		n = aw
		o = an
		p = di
		q = Q
		r = aj
		A = P
		s = aI
		t = L
		B = N
		u = c
		v = ak
		w = J
		x = al
		y = I
		C = g
		D = f
		E = h
		z = 4
		goto a
	}
	goto ak
am:
	lQ = 0
	lR = base.B2i32(dj != 10)
	if dj != 10 {
		aq = d
		X = e
		cd = lR
		ce = fu
		aT = fv
		cf = fw
		bw = fx
		aU = lQ
		eG = jE
		cg = fy
		bx = fz
		ks = jF
		aV = c
		aW = i
		aX = fA
		aY = fB
		ad = fC
		ay = fD
		aB = g
		a6 = f
		a7 = h
		goto m
	}
	lS = lR
	lT = lQ
	goto an
ap:
	lY = int32(uint32(b6*3402)>>15) + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(lZ == 0)
	aK = lY << 2
	aL = lZ
	V = lY
	goto aq
ar:
	if dl != 0 {
		fJ = dl
		fK = fE
		fL = fF
		fM = fG
		fN = fH
		goto f
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	b7 = qu - bj
	dm = aL + bj
	ap = (-12 - dm) & 3
	fI = base.B2i32(uint32(b7) < uint32(ap))
	if uint32(b7) < uint32(ap) {
		fJ = b7
		fK = bj
		fL = ap
		fM = dm
		fN = fI
		goto f
	}
	qv = base.B2i32(uint32(b7-ap) < uint32(aK))
	if uint32(b7-ap) < uint32(aK) {
		fJ = qv
		fK = bj
		fL = ap
		fM = dm
		fN = fI
		goto f
	}
	l5 = ap + (aK + bj)
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = l5
	l6 = dm + 12
	l8 = l6
	l9 = l5
	fT = bj
	ma = ap
	aM = fI
	W = ap + l6
	goto av
f:
	fO = fJ
	fP = fK
	fQ = fL
	fR = fM
	fS = fN
	goto as
at:
	m.StepsLeft = b - 1
	qx = Fn11581(m, d, aK, 4)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		j = d
		k = e
		l = fO
		n = aK
		o = ao
		p = aL
		q = fP
		r = b6
		A = ek
		s = fQ
		t = fR
		B = el
		u = c
		v = fS
		w = ax
		x = dk
		y = V
		C = g
		D = f
		E = h
		z = 5
		goto a
	}
	l7 = qx
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	mb = 9
	mc = base.I32_rem_u_s(b6&65535, mb)
	if mc != 0 {
		goto b6
	}
	md = mb
b7:
	fU = 0
	R = fU
	b8 = fU
	aN = fT
	aO = md
	cG = ek
	b9 = fU
	bE = el
	dn = dk
	bF = g
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if ca == 46 {
		ac = R
		dp = b8
		bk = ca
		aQ = aN
		aR = aO
		a3 = cG
		aS = b9
		a4 = bE
		a5 = bF
		goto g
	}
	if ca == 95 {
		ac = R
		dp = b8
		bk = ca
		aQ = aN
		aR = aO
		a3 = cG
		aS = b9
		a4 = bE
		a5 = bF
		goto g
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[51]))))
	if cb == 255 {
		ip = d
		iq = e
		ir = R
		is = b8
		it = ao
		iu = cb
		iv = aN
		iw = aO
		kn = cG
		ix = b9
		iy = W
		ko = bE
		iz = c
		iA = i
		iB = aM
		iC = ax
		iD = dn
		iE = V
		kp = bF
		kq = f
		kr = h
		goto a8
	}
	me = cb + b8*10
	mf = b9 + 1
	if mf != aO {
		ac = R
		dp = me
		bk = cb
		aQ = aN
		aR = aO
		a3 = cG
		aS = mf
		a4 = bE
		a5 = bF
		goto g
	}
	jG = base.I64_extend_i32_u(me)
	if R == 0 {
		fX = cb
		fY = aN
		cH = jG
		jI = bE
		jJ = bF
		goto o
	}
	mg = R & 3
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[52]))))
	mh = 0
	if 4 <= uint32(R) {
		goto b9
	}
	mo = aN
	ot = jG
	mp = mh
ca:
	mq = mg
	do = W + mp<<2
	ou = ot
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x5 = int64(*(*uint32)(unsafe.Add(a, uint32(do))))
	ov = a2 * x5
	ow = ov + ou
	*(*uint32)(unsafe.Add(a, uint32(do))) = uint32(ow)
	mr = do + 4
	ox = int64(uint64(ow) >> 32)
	ms = mq - 1
	if ms != 0 {
		mq = ms
		do = mr
		ou = ox
		goto cb
	}
	fX = mr
	fY = mo
	cH = ox
	jI = a2
	jJ = ov
o:
	if cH != 0 {
		goto cc
	}
	mt = R
cd:
	ac = mt
	dp = 0
	bk = fX
	aQ = fY
	aR = 9
	a3 = cH
	aS = 0
	a4 = jI
	a5 = jJ
g:
	cc = dn + 1
	if cc != ao {
		R = ac
		b8 = dp
		aN = aQ
		aO = aR
		cG = a3
		b9 = aS
		bE = a4
		dn = cc
		bF = a5
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	fZ = base.B2i32(uint32(ac) < 3)
	if uint32(ac) < 3 {
		dY = d
		dZ = e
		d0 = ac
		d1 = fZ
		d2 = ao
		d3 = bk
		d4 = aQ
		d5 = aR
		eB = a3
		d6 = aS
		d7 = W
		eC = a4
		d8 = c
		d9 = i
		ea = aM
		eb = ax
		ec = cc
		ed = V
		eD = a5
		eE = f
		eF = h
		goto l
	}
	mu = base.B2i32(uint32(V) < uint32(ac))
	if uint32(V) < uint32(ac) {
		dY = d
		dZ = e
		d0 = mu
		d1 = fZ
		d2 = ao
		d3 = bk
		d4 = aQ
		d5 = aR
		eB = a3
		d6 = aS
		d7 = W
		eC = a4
		d8 = c
		d9 = i
		ea = aM
		eb = ax
		ec = cc
		ed = V
		eD = a5
		eE = f
		eF = h
		goto l
	}
	dq = mu
	dr = fZ
	ds = bk
	dt = aQ
	du = aR
	en = a3
	dv = aS
	eo = a4
	dw = cc
	ep = a5
	goto ax
b6:
	md = mc
	goto b7
b9:
	fV = R & -4
	aP = W
	on = jG
	mi = mh
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int64(*(*uint32)(unsafe.Add(a, uint32(aP))))
	oo = a2*x1 + on
	*(*uint32)(unsafe.Add(a, uint32(aP))) = uint32(oo)
	mj = 4
	mk = aP + mj
	x2 = int64(*(*uint32)(unsafe.Add(a, uint32(mk))))
	em = 32
	op = a2*x2 + int64(uint64(oo)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(mk))) = uint32(op)
	ml = aP + 8
	x3 = int64(*(*uint32)(unsafe.Add(a, uint32(ml))))
	oq = a2*x3 + int64(uint64(op)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(ml))) = uint32(oq)
	mm = aP + 12
	x4 = int64(*(*uint32)(unsafe.Add(a, uint32(mm))))
	or = a2 * x4
	os = or + int64(uint64(oq)>>(uint(em)%64))
	*(*uint32)(unsafe.Add(a, uint32(mm))) = uint32(os)
	jH = int64(uint64(os) >> (uint(em) % 64))
	mn = aP + 16
	fW = mi + mj
	if fW != fV {
		aP = mn
		on = jH
		mi = fW
		goto ce
	}
	if mg == 0 {
		fX = mn
		fY = fV
		cH = jH
		jI = a2
		jJ = or
		goto o
	}
	mo = fV
	ot = jH
	mp = fW
	goto ca
cc:
	*(*uint32)(unsafe.Add(a, uint32(W+R<<2))) = uint32(cH)
	mt = R + 1
	goto cd
ay:
	m.StepsLeft = b - 1
	Fn11924(m, d, e, c, V)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		j = d
		k = e
		l = dq
		n = dr
		o = ao
		p = ds
		q = dt
		r = du
		A = en
		s = dv
		t = W
		B = eo
		u = c
		v = aM
		w = ax
		x = dw
		y = V
		C = ep
		D = f
		E = h
		z = 6
		goto a
	}
	goto az
aA:
	oy = er
	goto aB
aC:
	dH = dA + 1
	mv = base.B2i32(uint32(dH) < uint32(bl))
	if uint32(dH) < uint32(bl) {
		Z = dx
		af = dy
		G = bl
		ag = dz
		kR = mv
		ah = dH
		ej = et
		aa = dB
		O = dC
		S = eu
		U = dD
		kS = dE
		K = dF
		ab = dG
		g = ev
		goto C
	}
	mw = mv
	mx = dH
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = bG
	my = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = my
	if uint64(bG) < 4294967296 {
		goto cf
	}
	mz = 2
cg:
	if bG == 0 {
		goto ch
	}
	mA = mz
ci:
	*(*int32)(unsafe.Add(a, uint32(bm))) = mA
	cl = gd
	cm = bm
	cn = ge
	co = gf
	cp = gg
	cq = gh
	cr = gi
	cs = gj
	cJ = jK
	ct = gk
	cu = gl
	cK = bG
	bA = gm
	cv = gn
	cw = gp
	cx = gq
	cy = gr
	cz = gs
	cL = jL
	cM = jM
	cN = jN
	goto b
cf:
	mz = 1
	goto cg
ch:
	mA = my
	goto ci
aH:
	mB = 0
	qH = m.G1
	if qH == 2 {
		goto cj
	}
	mC = mB
ck:
	qO = m.G1
	if qO == 2 {
		goto cl
	}
	mD = mB
cm:
	qV = m.G1
	if qV == 0 {
		goto cn
	}
	gJ = mC
co:
	qX = m.G1
	mE = 0
	if base.B2i32(qX == mE)|base.B2i32(mD == mE) != 0 {
		goto cp
	}
cq:
	q0 = m.G1
	if q0 == 0 {
		goto cr
	}
cs:
	rb = m.G1
	if rb == 1 {
		j = gt
		k = gu
		l = gv
		n = gw
		o = gx
		p = gy
		q = gz
		r = gA
		A = jO
		s = gB
		t = gC
		B = jP
		u = gD
		v = gF
		w = gG
		x = gH
		y = gI
		C = jQ
		D = jR
		E = jS
		z = 7
		goto a
	}
	goto aI
cj:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 4
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	mC = qN
	goto ck
ct:
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = 0
	q3 = m.G2
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	mF = 4
	*(*int32)(unsafe.Add(a, uint32(q3))) = q5 + mF
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q7))) = gJ
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra + mF
	goto cs
cl:
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR - 4
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	mD = qU
	goto cm
cn:
	qW = m.G0
	bn = qW - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 25183403
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bn))) = 25371770
	gJ = bn
	goto co
cp:
	m.StepsLeft = b - 1
	qY = Fn12645(m, 28475392, 25402282, gJ)
	a = m.M
	b = m.StepsLeft
	qZ = m.G1
	if qZ == 1 {
		goto ct
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mG = 0
	re = m.G1
	if re == 2 {
		goto cu
	}
	mH = mG
cv:
	rl = m.G1
	if rl == 2 {
		goto cw
	}
	mI = mG
cx:
	rs = m.G1
	if rs == 0 {
		goto cy
	}
	g0 = mH
cz:
	ru = m.G1
	mJ = 0
	if base.B2i32(ru == mJ)|base.B2i32(mI == mJ) != 0 {
		goto cA
	}
cB:
	rx = m.G1
	if rx == 0 {
		goto cC
	}
cD:
	rI = m.G1
	if rI == 1 {
		j = gK
		k = gL
		l = gM
		n = gN
		o = gO
		p = gP
		q = gQ
		r = gR
		A = jT
		s = gS
		t = gT
		B = jU
		u = gU
		v = gW
		w = gX
		x = gY
		y = gZ
		C = jV
		D = jW
		E = jX
		z = 8
		goto a
	}
	goto aM
cu:
	rf = m.G2
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rh - 4
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	mH = rk
	goto cv
cE:
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = 0
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	mK = 4
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + mK
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = g0
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + mK
	goto cD
cw:
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro - 4
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	mI = rr
	goto cx
cy:
	rt = m.G0
	bo = rt - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 25183403
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bo))) = 25371770
	g0 = bo
	goto cz
cA:
	m.StepsLeft = b - 1
	rv = Fn12645(m, 28475392, 25402282, g0)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		goto cE
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	mL = 0
	rL = m.G1
	if rL == 2 {
		goto cF
	}
	mM = mL
cG:
	rS = m.G1
	if rS == 2 {
		goto cH
	}
	mN = mL
cI:
	rZ = m.G1
	if rZ == 0 {
		goto cJ
	}
	hh = mM
cK:
	r1 = m.G1
	mO = 0
	if base.B2i32(r1 == mO)|base.B2i32(mN == mO) != 0 {
		goto cL
	}
cM:
	r4 = m.G1
	if r4 == 0 {
		goto cN
	}
cO:
	sf = m.G1
	if sf == 1 {
		j = g1
		k = g2
		l = g3
		n = g4
		o = g5
		p = g6
		q = g7
		r = g8
		A = jY
		s = g9
		t = ha
		B = jZ
		u = hb
		v = hd
		w = he
		x = hf
		y = hg
		C = j0
		D = j1
		E = j2
		z = 9
		goto a
	}
	goto aQ
cF:
	rM = m.G2
	rN = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(rM))) = rO - 4
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	mM = rR
	goto cG
cP:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	mQ = 4
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + mQ
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = hh
	sc = m.G2
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = se + mQ
	goto cO
cH:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	mN = rY
	goto cI
cJ:
	r0 = *(*int32)(unsafe.Add(a, _consts[53]))
	hh = r0
	goto cK
cL:
	mP = 1
	m.StepsLeft = b - 1
	r2 = Fn12651(m, 25393403, 33, mP, hh)
	a = m.M
	b = m.StepsLeft
	r3 = m.G1
	if r3 == mP {
		goto cP
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	mR = 0
	si = m.G1
	if si == 2 {
		goto cQ
	}
	mS = mR
cR:
	sp = m.G1
	if sp == 2 {
		goto cS
	}
	mT = mR
cT:
	sw = m.G1
	if sw == 0 {
		goto cU
	}
	hy = mS
cV:
	sy = m.G1
	mU = 0
	if base.B2i32(sy == mU)|base.B2i32(mT == mU) != 0 {
		goto cW
	}
cX:
	sB = m.G1
	if sB == 0 {
		goto cY
	}
cZ:
	sM = m.G1
	if sM == 1 {
		j = hi
		k = hj
		l = hk
		n = hl
		o = hm
		p = hn
		q = ho
		r = hp
		A = j3
		s = hq
		t = hr
		B = j4
		u = hs
		v = hu
		w = hv
		x = hw
		y = hx
		C = j5
		D = j6
		E = j7
		z = 10
		goto a
	}
	goto aU
cQ:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	mS = so
	goto cR
c0:
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = 0
	sE = m.G2
	sF = m.G2
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	mV = 4
	*(*int32)(unsafe.Add(a, uint32(sE))) = sG + mV
	sH = m.G2
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = hy
	sJ = m.G2
	sK = m.G2
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	*(*int32)(unsafe.Add(a, uint32(sJ))) = sL + mV
	goto cZ
cS:
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss - 4
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	mT = sv
	goto cT
cU:
	sx = m.G0
	bp = sx - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 25272992
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 25248020
	*(*int32)(unsafe.Add(a, uint32(bp))) = 25177616
	hy = bp
	goto cV
cW:
	m.StepsLeft = b - 1
	sz = Fn12645(m, 28475392, 25402282, hy)
	a = m.M
	b = m.StepsLeft
	sA = m.G1
	if sA == 1 {
		goto c0
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	mW = 0
	sP = m.G1
	if sP == 2 {
		goto c1
	}
	mX = mW
c2:
	sW = m.G1
	if sW == 2 {
		goto c3
	}
	mY = mW
c4:
	s3 = m.G1
	if s3 == 0 {
		goto c5
	}
	hP = mX
c6:
	s5 = m.G1
	mZ = 0
	if base.B2i32(s5 == mZ)|base.B2i32(mY == mZ) != 0 {
		goto c7
	}
c8:
	s8 = m.G1
	if s8 == 0 {
		goto c9
	}
da:
	tj = m.G1
	if tj == 1 {
		j = hz
		k = hA
		l = hB
		n = hC
		o = hD
		p = hE
		q = hF
		r = hG
		A = j8
		s = hH
		t = hI
		B = j9
		u = hJ
		v = hL
		w = hM
		x = hN
		y = hO
		C = ka
		D = kb
		E = kc
		z = 11
		goto a
	}
	goto aY
c1:
	sQ = m.G2
	sR = m.G2
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = sS - 4
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	mX = sV
	goto c2
db:
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = 0
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	m0 = 4
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + m0
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = hP
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + m0
	goto da
c3:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	mY = s2
	goto c4
c5:
	s4 = m.G0
	bq = s4 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 25183403
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bq))) = 25371770
	hP = bq
	goto c6
c7:
	m.StepsLeft = b - 1
	s6 = Fn12645(m, 28475392, 25402282, hP)
	a = m.M
	b = m.StepsLeft
	s7 = m.G1
	if s7 == 1 {
		goto db
	}
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m1 = 0
	tm = m.G1
	if tm == 2 {
		goto dc
	}
	m2 = m1
dd:
	tt = m.G1
	if tt == 2 {
		goto de
	}
	m3 = m1
df:
	tA = m.G1
	if tA == 0 {
		goto dg
	}
	h6 = m2
dh:
	tC = m.G1
	m4 = 0
	if base.B2i32(tC == m4)|base.B2i32(m3 == m4) != 0 {
		goto di
	}
dj:
	tF = m.G1
	if tF == 0 {
		goto dk
	}
dl:
	tQ = m.G1
	if tQ == 1 {
		j = hQ
		k = hR
		l = hS
		n = hT
		o = hU
		p = hV
		q = hW
		r = hX
		A = kd
		s = hY
		t = hZ
		B = ke
		u = h0
		v = h2
		w = h3
		x = h4
		y = h5
		C = kf
		D = kg
		E = kh
		z = 12
		goto a
	}
	goto a2
dc:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 4
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	m2 = ts
	goto dd
dm:
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = 0
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m5 = 4
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + m5
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = h6
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + m5
	goto dl
de:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	m3 = tz
	goto df
dg:
	tB = m.G0
	br = tB - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 251
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 25278515
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(br))) = 25342329
	h6 = br
	goto dh
di:
	m.StepsLeft = b - 1
	tD = Fn12645(m, 28475392, 25402282, h6)
	a = m.M
	b = m.StepsLeft
	tE = m.G1
	if tE == 1 {
		goto dm
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m6 = 0
	tT = m.G1
	if tT == 2 {
		goto dn
	}
	m7 = m6
do:
	t0 = m.G1
	if t0 == 2 {
		goto dp
	}
	m8 = m6
dq:
	t7 = m.G1
	if t7 == 0 {
		goto dr
	}
	io = m7
ds:
	t9 = m.G1
	m9 = 0
	if base.B2i32(t9 == m9)|base.B2i32(m8 == m9) != 0 {
		goto dt
	}
du:
	uc = m.G1
	if uc == 0 {
		goto dv
	}
dw:
	un = m.G1
	if un == 1 {
		j = h7
		k = h8
		l = h9
		n = ia
		o = ib
		p = ic
		q = id
		r = ie
		A = ki
		s = ig
		t = ih
		B = kj
		u = ii
		v = ik
		w = il
		x = im
		y = in
		C = kk
		D = kl
		E = km
		z = 13
		goto a
	}
	goto a6
dn:
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW - 4
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	m7 = tZ
	goto do
dx:
	ud = m.G2
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	*(*int32)(unsafe.Add(a, uint32(ue))) = 0
	uf = m.G2
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	na = 4
	*(*int32)(unsafe.Add(a, uint32(uf))) = uh + na
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = io
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + na
	goto dw
dp:
	t1 = m.G2
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(t1))) = t3 - 4
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	m8 = t6
	goto dq
dr:
	t8 = m.G0
	bs = t8 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 25272992
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 25248020
	*(*int32)(unsafe.Add(a, uint32(bs))) = 25177616
	io = bs
	goto ds
dt:
	m.StepsLeft = b - 1
	ua = Fn12645(m, 28475392, 25402282, io)
	a = m.M
	b = m.StepsLeft
	ub = m.G1
	if ub == 1 {
		goto dx
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	nb = 0
	uq = m.G1
	if uq == 2 {
		goto dy
	}
	nc = nb
dz:
	ux = m.G1
	if ux == 2 {
		goto dA
	}
	nd = nb
dB:
	uE = m.G1
	if uE == 0 {
		goto dC
	}
	iF = nc
dD:
	uG = m.G1
	ne = 0
	if base.B2i32(uG == ne)|base.B2i32(nd == ne) != 0 {
		goto dE
	}
dF:
	uJ = m.G1
	if uJ == 0 {
		goto dG
	}
dH:
	uU = m.G1
	if uU == 1 {
		j = ip
		k = iq
		l = ir
		n = is
		o = it
		p = iu
		q = iv
		r = iw
		A = kn
		s = ix
		t = iy
		B = ko
		u = iz
		v = iB
		w = iC
		x = iD
		y = iE
		C = kp
		D = kq
		E = kr
		z = 14
		goto a
	}
	goto ba
dy:
	ur = m.G2
	us = m.G2
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(ur))) = ut - 4
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	nc = uw
	goto dz
dI:
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uL))) = 0
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	nf = 4
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO + nf
	uP = m.G2
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = iF
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + nf
	goto dH
dA:
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA - 4
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	nd = uD
	goto dB
dC:
	uF = m.G0
	bt = uF - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 25183403
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bt))) = 25371770
	iF = bt
	goto dD
dE:
	m.StepsLeft = b - 1
	uH = Fn12645(m, 28475392, 25402282, iF)
	a = m.M
	b = m.StepsLeft
	uI = m.G1
	if uI == 1 {
		goto dI
	}
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ng = 0
	uX = m.G1
	if uX == 2 {
		goto dJ
	}
	nh = ng
dK:
	u4 = m.G1
	if u4 == 2 {
		goto dL
	}
	ni = ng
dM:
	vb = m.G1
	if vb == 0 {
		goto dN
	}
	iG = nh
dO:
	vd = m.G1
	nj = 0
	if base.B2i32(vd == nj)|base.B2i32(ni == nj) != 0 {
		goto dP
	}
dQ:
	vg = m.G1
	if vg == 0 {
		goto dR
	}
dS:
	vr = m.G1
	if vr == 1 {
		j = dI
		k = dJ
		l = dK
		n = dL
		o = dM
		p = dN
		q = dO
		r = dP
		A = ew
		s = dQ
		t = dR
		B = ex
		u = dS
		v = dU
		w = dV
		x = dW
		y = dX
		C = ey
		D = ez
		E = eA
		z = 15
		goto a
	}
	goto bd
dJ:
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 - 4
	u1 = m.G2
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	nh = u3
	goto dK
dT:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = 0
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	nk = 4
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + nk
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = iG
	vo = m.G2
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	*(*int32)(unsafe.Add(a, uint32(vo))) = vq + nk
	goto dS
dL:
	u5 = m.G2
	u6 = m.G2
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7 - 4
	u8 = m.G2
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	ni = va
	goto dM
dN:
	vc = m.G0
	bu = vc - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 269
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 25278515
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bu))) = 25166680
	iG = bu
	goto dO
dP:
	m.StepsLeft = b - 1
	ve = Fn12645(m, 28475392, 25402282, iG)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		goto dT
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	nl = 0
	vu = m.G1
	if vu == 2 {
		goto dU
	}
	nm = nl
dV:
	vB = m.G1
	if vB == 2 {
		goto dW
	}
	nn = nl
dX:
	vI = m.G1
	if vI == 0 {
		goto dY
	}
	iH = nm
dZ:
	vK = m.G1
	no = 0
	if base.B2i32(vK == no)|base.B2i32(nn == no) != 0 {
		goto d0
	}
d1:
	vN = m.G1
	if vN == 0 {
		goto d2
	}
d3:
	vY = m.G1
	if vY == 1 {
		j = dY
		k = dZ
		l = d0
		n = d1
		o = d2
		p = d3
		q = d4
		r = d5
		A = eB
		s = d6
		t = d7
		B = eC
		u = d8
		v = ea
		w = eb
		x = ec
		y = ed
		C = eD
		D = eE
		E = eF
		z = 16
		goto a
	}
	goto bg
dU:
	vv = m.G2
	vw = m.G2
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = vx - 4
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	nm = vA
	goto dV
d4:
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = 0
	vQ = m.G2
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	np = 4
	*(*int32)(unsafe.Add(a, uint32(vQ))) = vS + np
	vT = m.G2
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = iH
	vV = m.G2
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = vX + np
	goto d3
dW:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	nn = vH
	goto dX
dY:
	vJ = m.G0
	bv = vJ - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 309
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 25242366
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bv))) = 25166727
	iH = bv
	goto dZ
d0:
	m.StepsLeft = b - 1
	vL = Fn12645(m, 28475392, 25402282, iH)
	a = m.M
	b = m.StepsLeft
	vM = m.G1
	if vM == 1 {
		goto d4
	}
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	cI = base.I64_ctz(aB)
	if 4 <= uint64(cI-1) {
		i0 = aq
		i1 = X
		i2 = cd
		i3 = ce
		i4 = aT
		i5 = cf
		i6 = bw
		i7 = aU
		ku = eG
		i8 = cg
		i9 = bx
		kv = cI
		ja = aV
		jb = aW
		jc = aX
		jd = aY
		je = ad
		jf = ay
		kw = aB
		kx = a6
		ky = a7
		goto bs
	}
	x6 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[54]))))
	eH = x6 + cI*base.I64_extend_i32_u(aU-1)
	if uint64(eH) <= 64 {
		jh = aq
		ji = X
		jj = cd
		jk = ce
		jl = aT
		jm = cf
		jn = bw
		jo = aU
		kz = eH
		jp = cg
		jq = bx
		kA = cI
		jr = aV
		js = aW
		jt = aX
		ju = aY
		jv = ad
		jw = ay
		kB = aB
		kC = a6
		kD = a7
		goto bw
	}
	nq = base.I32_wrap_i64(int64(uint64(eH+31) >> 5))
	nr = *(*int32)(unsafe.Add(a, uint32(aq)))
	ee = base.B2i32(nr == 0)
	aZ = nr
	az = nq << 2
	kt = eH
	by = nq
	bH = cI
	goto bj
bk:
	if ee != 0 {
		iI = ee
		iJ = bw
		iK = aU
		iL = bx
		goto h
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	ch = v2 - bz
	ci = aZ + bz
	a0 = (-12 - ci) & 3
	if uint32(ch) < uint32(a0) {
		iI = ch
		iJ = bz
		iK = a0
		iL = ci
		goto h
	}
	if uint32(ch-a0) < uint32(az) {
		iI = ch
		iJ = bz
		iK = a0
		iL = ci
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = a0 + (az + bz)
	iQ = ch
	iR = bz
	nt = a0
	iS = ci
	a1 = a0 + (ci + 12)
	goto bo
h:
	iM = iI
	iN = iJ
	iO = iK
	iP = iL
	goto bl
bm:
	m.StepsLeft = b - 1
	v4 = Fn11581(m, aq, az, 4)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		j = aq
		k = X
		l = iM
		n = aZ
		o = aT
		p = az
		q = iN
		r = iO
		A = kt
		s = by
		t = iP
		B = bH
		u = aV
		v = aX
		w = aY
		x = ad
		y = ay
		C = aB
		D = a6
		E = a7
		z = 17
		goto a
	}
	ns = v4
	goto bn
bp:
	if az != 0 {
		goto d5
	}
d6:
	iT = base.I32_wrap_i64(bH)
	cj = aq
	iU = iQ
	nu = aT
	iV = iR
	bI = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = nu - 1
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(iW != 95)&base.B2i32(iW != 46) != 0 {
		goto d9
	}
	v7 = base.B2i32(uint32(ad) < uint32(ar))
	nv = ar - 1
	if uint32(ad) < uint32(ar) {
		ar = nv
		goto d8
	}
	nz = cj
	nA = iU
	nB = nv
	nC = v7
	nD = iV
	oA = bI
ea:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = nE
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = nE
	*(*int32)(unsafe.Add(a, uint32(X))) = by
	nF = nz
	nG = nA
	nH = nB
	nI = nC
	nJ = nD
	nK = iT
	oB = oA
	goto bq
d5:
	base.MemoryFill(m, a1, int32(0), az)
	goto d6
d9:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(iW)+uint32(_consts[51]))))
	if ck == 255 {
		nV = cj
		nW = X
		nX = iU
		nY = a1
		nZ = ar
		n0 = ck
		n1 = iV
		n2 = iT
		oC = bI
		n3 = by
		n4 = iS
		oD = bH
		n5 = aV
		n6 = aW
		n7 = aX
		n8 = aY
		n9 = ad
		oa = ay
		oE = aB
		oF = a6
		oG = a7
		goto bA
	}
	iX = base.I32_wrap_i64(int64(uint64(bI) >> 5))
	nw = a1 + iX<<2
	v8 = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = base.I32_wrap_i64(bI)
	*(*int32)(unsafe.Add(a, uint32(nw))) = int32(int64(v8) | int64(ck<<(uint(nx)%32)))
	ef = 32 - nx&31
	if uint32(iT) <= uint32(ef) {
		eg = cj
		eh = iX
		goto p
	}
	iY = iX + 1
	if uint32(by) <= uint32(iY) {
		eg = cj
		eh = iY
		goto p
	}
	iZ = a1 + iY<<2
	v9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ny = v9 | int32(uint32(ck)>>(uint(ef)%32))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ny
	eg = ny
	eh = iZ
p:
	oz = bI + bH
	if uint32(ad) < uint32(ar) {
		cj = eg
		iU = eh
		nu = ar
		iV = ef
		bI = oz
		goto d7
	}
	nz = eg
	nA = eh
	nB = ar
	nC = ck
	nD = ef
	oA = oz
	goto ea
br:
	m.G0 = bA + 528
	m.StepsLeft = b
	return
bt:
	nL = 0
	wc = m.G1
	if wc == 2 {
		goto eb
	}
	nM = nL
ec:
	wj = m.G1
	if wj == 2 {
		goto ed
	}
	nN = nL
ee:
	wq = m.G1
	if wq == 0 {
		goto ef
	}
	jg = nM
eg:
	ws = m.G1
	nO = 0
	if base.B2i32(ws == nO)|base.B2i32(nN == nO) != 0 {
		goto eh
	}
ei:
	wv = m.G1
	if wv == 0 {
		goto ej
	}
ek:
	wG = m.G1
	if wG == 1 {
		j = i0
		k = i1
		l = i2
		n = i3
		o = i4
		p = i5
		q = i6
		r = i7
		A = ku
		s = i8
		t = i9
		B = kv
		u = ja
		v = jc
		w = jd
		x = je
		y = jf
		C = kw
		D = kx
		E = ky
		z = 18
		goto a
	}
	goto bu
eb:
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf - 4
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	nM = wi
	goto ec
el:
	ww = m.G2
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	*(*int32)(unsafe.Add(a, uint32(wx))) = 0
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	nP = 4
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA + nP
	wB = m.G2
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = jg
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF + nP
	goto ek
ed:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 4
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	nN = wp
	goto ee
ef:
	wr = m.G0
	bB = wr - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 120
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 25339020
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bB))) = 25338459
	jg = bB
	goto eg
eh:
	m.StepsLeft = b - 1
	wt = Fn12645(m, 28475392, 25402282, jg)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == 1 {
		goto el
	}
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	nQ = 0
	wJ = m.G1
	if wJ == 2 {
		goto em
	}
	nR = nQ
en:
	wQ = m.G1
	if wQ == 2 {
		goto eo
	}
	nS = nQ
ep:
	wX = m.G1
	if wX == 0 {
		goto eq
	}
	jx = nR
er:
	wZ = m.G1
	nT = 0
	if base.B2i32(wZ == nT)|base.B2i32(nS == nT) != 0 {
		goto es
	}
et:
	w2 = m.G1
	if w2 == 0 {
		goto eu
	}
ev:
	xd = m.G1
	if xd == 1 {
		j = jh
		k = ji
		l = jj
		n = jk
		o = jl
		p = jm
		q = jn
		r = jo
		A = kz
		s = jp
		t = jq
		B = kA
		u = jr
		v = jt
		w = ju
		x = jv
		y = jw
		C = kB
		D = kC
		E = kD
		z = 19
		goto a
	}
	goto by
em:
	wK = m.G2
	wL = m.G2
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	*(*int32)(unsafe.Add(a, uint32(wK))) = wM - 4
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)))
	nR = wP
	goto en
ew:
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	*(*int32)(unsafe.Add(a, uint32(w4))) = 0
	w5 = m.G2
	w6 = m.G2
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	nU = 4
	*(*int32)(unsafe.Add(a, uint32(w5))) = w7 + nU
	w8 = m.G2
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	*(*int32)(unsafe.Add(a, uint32(w9))) = jx
	xa = m.G2
	xb = m.G2
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xa))) = xc + nU
	goto ev
eo:
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT - 4
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)))
	nS = wW
	goto ep
eq:
	wY = m.G0
	bC = wY - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 123
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 25339020
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bC))) = 25339646
	jx = bC
	goto er
es:
	m.StepsLeft = b - 1
	w0 = Fn12645(m, 28475392, 25402282, jx)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == 1 {
		goto ew
	}
	goto et
eu:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	ob = 0
	xg = m.G1
	if xg == 2 {
		goto ex
	}
	oc = ob
ey:
	xn = m.G1
	if xn == 2 {
		goto ez
	}
	od = ob
eA:
	xu = m.G1
	if xu == 0 {
		goto eB
	}
	jy = oc
eC:
	xw = m.G1
	oe = 0
	if base.B2i32(xw == oe)|base.B2i32(od == oe) != 0 {
		goto eD
	}
eE:
	xz = m.G1
	if xz == 0 {
		goto eF
	}
eG:
	xK = m.G1
	if xK == 1 {
		j = nV
		k = nW
		l = nX
		n = nY
		o = nZ
		p = n0
		q = n1
		r = n2
		A = oC
		s = n3
		t = n4
		B = oD
		u = n5
		v = n7
		w = n8
		x = n9
		y = oa
		C = oE
		D = oF
		E = oG
		z = 20
		goto a
	}
	goto bC
ex:
	xh = m.G2
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = xj - 4
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	oc = xm
	goto ey
eH:
	xA = m.G2
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = 0
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	of = 4
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE + of
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = jy
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ + of
	goto eG
ez:
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq - 4
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	od = xt
	goto eA
eB:
	xv = m.G0
	bD = xv - 16
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = 76
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = 25183403
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 25298834
	*(*int32)(unsafe.Add(a, uint32(bD))) = 25371770
	jy = bD
	goto eC
eD:
	m.StepsLeft = b - 1
	xx = Fn12645(m, 28475392, 25402282, jy)
	a = m.M
	b = m.StepsLeft
	xy = m.G1
	if xy == 1 {
		goto eH
	}
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
