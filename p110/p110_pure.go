package p110

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p100"
	"math"
	"unsafe"
)

func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cI, cJ, cK, cL, cM, x, cN, cO, cP, cQ, cR, cS, y, ax, z int32
	var bd, be, Y, cT, cU, cV, cW, cX, cY, cZ, P, c0, c1, Z, bf, aa int32
	var Q, c2, bg, R, ay, c3, az, aA, g, bh, S, ab, e, ac, f, bi int32
	var aB, d, c, c4, ad, c5, ae, c6, bj, af, c7, aC, A, bk, bl, bm int32
	var bn, aD, bo, bp, bq, aE, br, bs, c8, T, aF, aG, h, bt, i, c9 int32
	var bu, da, aH, bv, bw, o, bx, p, U, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, db, bH, bI, B, C, j, aI, dc, ag, dd, ah, de, bJ, ai int32
	var df, aJ, D, bK, bL, bM, bN, aK, bO, bP, bQ, aL, bR, bS, dg, V int32
	var aM, aN, k, bT, l, dh, bU, di, aO, bV, bW, q, bX, r, W, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, dj, b7, b8, E, F, n, aP, dk int32
	var aQ, t, dl, aR, s, aS, aT, aU, b9, aj, ak, aV, ca, cb, cc, cd int32
	var ce, cf, cg, dm, ch, ci, dn, do, dp, dq, dr, ds, dt, cj, du, dv int32
	var dw, dx, dy, dz, dA, ck, dB, dC, G, aW, dD, cl, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, cm, dM, dN, dO, dP, dQ, dR, dS, aX, aY, dT, cn int32
	var dU, dV, dW, dX, dY, dZ, d0, co, d1, d2, d3, d4, d5, d6, d7, cp int32
	var d8, d9, H, aZ, ea, cq, eb, ec, ed, ee, ef, eg, eh, ei, cr, ej int32
	var ek, el, em, en, cs, eo, ep, a0, a1, a2, a3, a4, eq, ct, er, es int32
	var et, eu, ev, ew, ex, cu, ey, ez, eA, eB, eC, eD, eE, cv, eF, eG int32
	var I, a5, eH, cw, eI, eJ, eK, eL, eM, eN, eO, eP, cx, eQ, eR, eS int32
	var eT, eU, eV, eW, a6, a7, a8, a9, ba, eX, cy, eY, eZ, e0, e1, e2 int32
	var e3, e4, cz, e5, e6, e7, e8, e9, fa, fb, cA, fc, fd, J, bb, fe int32
	var cB, ff, fg, fh, fi, fj, fk, fl, fm, cC, fn, fo, fp, fq, fr, fs int32
	var ft, al, am, an, ao, ap, fu, cD, v, u, K, L, N, fv, X, cE int32
	var cF, bc, cG, aq, fw, ar, as, at, au, av, aw, fx, fy, fz, fA, fB int32
	var fC, O, fD, fE, fF int32
	var fG, cH int64
	_, _, _, _, _, _, _, _ = c9, da, dh, di, dE, eb, eI, ff
	w = 0
	cI = m.G1
	if cI == 2 {
		goto u
	}
	y = l1
	ax = w
	z = w
	bd = w
	be = w
	Y = w
v:
	cT = m.G1
	if cT == 2 {
		goto w
	}
	P = w
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	aa = bd
	Q = be
z:
	c2 = m.G1
	if c2|aa == 0 {
		goto A
	}
	dm = m.G1
	ch = 0
	if base.B2i32(dm == ch)|base.B2i32(P == ch) != 0 {
		goto B
	}
C:
	dS = m.G1
	if dS == 0 {
		goto D
	}
	aX = ax
	aY = aa
E:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(P == 1) != 0 {
		goto F
	}
G:
	ep = m.G1
	if ep == 0 {
		goto H
	}
	a0 = y
	a1 = aX
	a2 = z
	a3 = aY
	a4 = Y
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(P == 2) != 0 {
		goto J
	}
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(P == 3) != 0 {
		goto N
	}
O:
	ft = m.G1
	if ft == 0 {
		goto P
	}
	al = a6
	am = a7
	an = a8
	ao = a9
	ap = ba
k:
	fu = m.G1
	if fu != 0 {
		goto Q
	}
	cD = 0
R:
	v = al
	u = am
	K = cD
	L = ao
	N = ap
e:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	cG = v
T:
	aq = cG
l:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 24
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = cN
	ax = cS
	z = cO
	bd = cR
	be = cP
	Y = cQ
	goto v
f:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = av
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 24
	m.StepsLeft = b
	return 0
w:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto x
y:
	c1 = m.G0
	Z = c1 - 16
	m.G0 = Z
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	aa = base.B2i32(l0 == bf)
	Q = Z
	goto z
A:
	bg = base.B2i32(l2 == l3)
	if bg == 0 {
		goto V
	}
W:
	az = 0
	if y != 0 {
		goto X
	}
	g = az
Y:
	bh = 0
	if bg == bh {
		goto Z
	}
	ce = bh
	cf = az
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	cH = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cH
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	aq = 1
	goto l
V:
	R = 0
	ay = base.B2i32(l2 != R)
	c3 = base.B2i32(ay&base.B2i32(l3 != R) == R)
	if ay&base.B2i32(l3 != R) == R {
		aX = ay
		aY = c3
		goto E
	}
	goto W
X:
	m.StepsLeft = b - 1
	aA = Fn12742(m, 8)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		fG = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(aA))) = fG
		g = aA
		goto Y
	}
	aq = 0
	goto l
Z:
	S = 0
	m.StepsLeft = b - 1
	ab = Fn12742(m, 128)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto ab
	}
	e = ab
	ac = l2
	f = ab
	bi = z
	aB = ab + 128
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	if d == 0 {
		a0 = e
		a1 = f
		a2 = bi
		a3 = S
		a4 = g
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if c == 0 {
		a6 = e
		a7 = f
		a8 = c
		a9 = S
		ba = g
		goto M
	}
	if d&3 == 0 {
		A = d
		goto g
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c4 == 0 {
		goto ad
	}
	ad = d + 1
	if ad&3 == 0 {
		A = ad
		goto g
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if c5 == 0 {
		T = ad
		goto h
	}
	ae = d + 2
	if ae&3 == 0 {
		A = ae
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c6 == 0 {
		T = ae
		goto h
	}
	bj = 3
	af = d + bj
	if af&bj == 0 {
		A = af
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if c7 == 0 {
		T = af
		goto h
	}
	aC = d + 4
	if aC&3 != 0 {
		T = aC
		goto h
	}
	A = aC
g:
	bk = A - 5
	bl = A - 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	aD = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = aD
		goto ae
	}
	bq = bn
	aE = aD
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if c8 != 0 {
		bq = bs
		aE = aE + br
		goto af
	}
	T = bs
h:
	aF = T - d
ag:
	if aF != 0 {
		goto ah
	}
ai:
	j = 1
a:
	aI = j
o:
	if aI == 0 {
		al = e
		am = f
		an = c
		ao = S
		ap = g
		goto k
	}
	if c&3 == 0 {
		D = c
		goto i
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dc == 0 {
		goto aj
	}
	ag = c + 1
	if ag&3 == 0 {
		D = ag
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dd == 0 {
		V = ag
		goto j
	}
	ah = c + 2
	if ah&3 == 0 {
		D = ah
		goto i
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if de == 0 {
		V = ah
		goto j
	}
	bJ = 3
	ai = c + bJ
	if ai&bJ == 0 {
		D = ai
		goto i
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if df == 0 {
		V = ai
		goto j
	}
	aJ = c + 4
	if aJ&3 != 0 {
		V = aJ
		goto j
	}
	D = aJ
i:
	bK = D - 5
	bL = D - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 4
	bN = bK + bM
	aK = bL + bM
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = -2139062144
	if (16843008-bO|bO)&bP == bP {
		bK = bN
		bL = aK
		goto ak
	}
	bQ = bN
	aL = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 1
	bS = bQ + bR
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dg != 0 {
		bQ = bS
		aL = aL + bR
		goto al
	}
	V = bS
j:
	aM = V - c
am:
	if aM != 0 {
		goto an
	}
ao:
	n = 1
b:
	aP = n
p:
	if aP == 0 {
		al = e
		am = f
		an = c
		ao = S
		ap = g
		goto k
	}
	m.StepsLeft = b - 1
	dk = Fn12728(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = dk + 1
	m.StepsLeft = b - 1
	t = Fn12741(m, aQ)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto q
	}
	if aQ == 0 {
		goto q
	}
	base.MemoryCopy(m, t, d, aQ)
q:
	m.StepsLeft = b - 1
	dl = Fn12728(m, c)
	a = m.M
	b = m.StepsLeft
	aR = dl + 1
	m.StepsLeft = b - 1
	s = Fn12741(m, aR)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto r
	}
	if aR == 0 {
		goto r
	}
	base.MemoryCopy(m, s, c, aR)
r:
	if t == 0 {
		goto ap
	}
	if s == 0 {
		goto aq
	}
	if e == aB {
		goto ar
	}
	ak = e
	aV = f
	ca = aB
as:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	cb = 8
	cc = ak + cb
	cd = ac + cb
	if l3 != cd {
		e = cc
		ac = cd
		f = aV
		bi = s
		aB = ca
		goto ac
	}
	ce = cc
	cf = aV
	goto aa
ab:
	al = 0
	am = az
	an = z
	ao = S
	ap = g
	goto k
ad:
	aF = 0
	goto ag
ah:
	aG = d + aF
	h = d
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if bt < 0 {
		goto au
	}
	by = h + 1
	if uint32(by) <= uint32(aG) {
		C = by
		goto c
	}
	aI = 0
	goto o
c:
	if uint32(C) < uint32(aG) {
		h = C
		goto at
	}
	goto ai
av:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bz&192 != 128 {
		j = p
		goto a
	}
	bA = bx << 6
	if o == 2 {
		B = bA
		goto m
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bB&192 != 128 {
		j = p
		goto a
	}
	bC = (bz&63 | bA) << 6
	if o == 3 {
		B = bC
		goto m
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if bD&192 != 128 {
		j = p
		goto a
	}
	bE = (bB&63 | bC) << 6
	if o == 4 {
		B = bE
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bF&192 != 128 {
		j = p
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if bG&192 != 128 {
		j = p
		goto a
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	if -65 < db {
		j = p
		goto a
	}
	bH = 63
	bI = 6
	B = (bG&bH | (bF<<(uint(bI)%32)&4032 | (bD&bH|bE)<<12)) << (uint(bI) % 32)
m:
	if o != 2 {
		goto s
	}
	if uint32(B) <= 127 {
		goto s
	}
	C = U
	goto c
au:
	i = bt & 255
	if i&224 != 192 {
		goto aw
	}
	o = 2
	bx = i & 31
ax:
	p = 0
	U = h + o
	if uint32(aG) < uint32(U) {
		j = p
		goto a
	}
	if 2 <= uint32(o) {
		goto av
	}
	C = U
	goto c
aw:
	c9 = base.B2i32(i&248 == 240)
	if i&248 == 240 {
		goto ay
	}
	bu = 0
az:
	da = base.B2i32(i&240 == 224)
	if i&240 == 224 {
		goto aA
	}
	aH = bu
aB:
	if i&240 == 224 {
		goto aC
	}
	if i&248 == 240 {
		goto aD
	}
	bv = 0
aE:
	bw = bv
aF:
	if aH != 0 {
		o = aH
		bx = bw
		goto ax
	}
	aI = 0
	goto o
ay:
	bu = 4
	goto az
aA:
	aH = 3
	goto aB
aC:
	bw = i & 15
	goto aF
aD:
	bv = i & 7
	goto aE
s:
	if o != 3 {
		goto aG
	}
	if !(uint32(B) <= 2047) {
		C = U
		goto c
	}
aG:
	if o != 4 {
		j = p
		goto a
	}
	if uint32(B) < 65536 {
		j = p
		goto a
	}
	C = U
	goto c
aj:
	aM = 0
	goto am
an:
	aN = c + aM
	k = c
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if bT < 0 {
		goto aI
	}
	bY = k + 1
	if uint32(bY) <= uint32(aN) {
		F = bY
		goto d
	}
	aP = 0
	goto p
d:
	if uint32(F) < uint32(aN) {
		k = F
		goto aH
	}
	goto ao
aJ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bZ&192 != 128 {
		n = r
		goto b
	}
	b0 = bX << 6
	if q == 2 {
		E = b0
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if b1&192 != 128 {
		n = r
		goto b
	}
	b2 = (bZ&63 | b0) << 6
	if q == 3 {
		E = b2
		goto n
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if b3&192 != 128 {
		n = r
		goto b
	}
	b4 = (b1&63 | b2) << 6
	if q == 4 {
		E = b4
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if b5&192 != 128 {
		n = r
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if b6&192 != 128 {
		n = r
		goto b
	}
	dj = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	if -65 < dj {
		n = r
		goto b
	}
	b7 = 63
	b8 = 6
	E = (b6&b7 | (b5<<(uint(b8)%32)&4032 | (b3&b7|b4)<<12)) << (uint(b8) % 32)
n:
	if q != 2 {
		goto t
	}
	if uint32(E) <= 127 {
		goto t
	}
	F = W
	goto d
aI:
	l = bT & 255
	if l&224 != 192 {
		goto aK
	}
	q = 2
	bX = l & 31
aL:
	r = 0
	W = k + q
	if uint32(aN) < uint32(W) {
		n = r
		goto b
	}
	if 2 <= uint32(q) {
		goto aJ
	}
	F = W
	goto d
aK:
	dh = base.B2i32(l&248 == 240)
	if l&248 == 240 {
		goto aM
	}
	bU = 0
aN:
	di = base.B2i32(l&240 == 224)
	if l&240 == 224 {
		goto aO
	}
	aO = bU
aP:
	if l&240 == 224 {
		goto aQ
	}
	if l&248 == 240 {
		goto aR
	}
	bV = 0
aS:
	bW = bV
aT:
	if aO != 0 {
		q = aO
		bX = bW
		goto aL
	}
	aP = 0
	goto p
aM:
	bU = 4
	goto aN
aO:
	aO = 3
	goto aP
aQ:
	bW = l & 15
	goto aT
aR:
	bV = l & 7
	goto aS
t:
	if q != 3 {
		goto aU
	}
	if !(uint32(E) <= 2047) {
		F = W
		goto d
	}
aU:
	if q != 4 {
		n = r
		goto b
	}
	if uint32(E) < 65536 {
		n = r
		goto b
	}
	F = W
	goto d
ap:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
aq:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
ar:
	aS = e - f
	if 1073741822 < aS {
		goto aV
	}
	aT = 1
	aU = aS << (uint(aT) % 32)
	if uint32(aT) < uint32(aU) {
		goto aW
	}
	b9 = aT
aX:
	m.StepsLeft = b - 1
	aj = Fn12747(m, f, b9)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto aY
	}
	ak = aS + aj
	aV = aj
	ca = aU + aj
	goto as
aV:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
aW:
	b9 = aU
	goto aX
aY:
	v = e
	u = f
	K = s
	L = t
	N = g
	goto e
B:
	ci = 0
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	cj = ci
a0:
	du = m.G1
	if du == 2 {
		goto a1
	}
	ck = ci
a2:
	dB = m.G1
	if dB == 0 {
		goto a3
	}
	aW = cj
a4:
	dD = m.G1
	cl = 0
	if base.B2i32(dD == cl)|base.B2i32(ck == cl) != 0 {
		goto a5
	}
a6:
	dG = m.G1
	if dG == 0 {
		goto a7
	}
a8:
	dR = m.G1
	if dR == 1 {
		ar = y
		as = ax
		at = z
		au = aa
		av = Y
		aw = 0
		goto f
	}
	goto C
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	cj = dt
	goto a0
a9:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + cm
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aW
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + cm
	goto a8
a1:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ck = dA
	goto a2
a3:
	dC = m.G0
	G = dC - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 720
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 25254935
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 25299421
	*(*int32)(unsafe.Add(a, uint32(G))) = 25178598
	aW = G
	goto a4
a5:
	m.StepsLeft = b - 1
	dE = Fn12680(m, 28479440, 25402732, aW)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a9
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cn = 0
	dU = m.G1
	if dU == 2 {
		goto ba
	}
	co = cn
bb:
	d1 = m.G1
	if d1 == 2 {
		goto bc
	}
	cp = cn
bd:
	d8 = m.G1
	if d8 == 0 {
		goto be
	}
	aZ = co
bf:
	ea = m.G1
	cq = 0
	if base.B2i32(ea == cq)|base.B2i32(cp == cq) != 0 {
		goto bg
	}
bh:
	ed = m.G1
	if ed == 0 {
		goto bi
	}
bj:
	cs = 1
	eo = m.G1
	if eo == cs {
		ar = y
		as = aX
		at = z
		au = aY
		av = Y
		aw = cs
		goto f
	}
	goto G
ba:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	co = d0
	goto bb
bk:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + cr
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aZ
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + cr
	goto bj
bc:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	cp = d7
	goto bd
be:
	d9 = m.G0
	H = d9 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 722
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 25254935
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 25299421
	*(*int32)(unsafe.Add(a, uint32(H))) = 25359075
	aZ = H
	goto bf
bg:
	m.StepsLeft = b - 1
	eb = Fn12680(m, 28479440, 25402732, aZ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto bk
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ct = 0
	er = m.G1
	if er == 2 {
		goto bl
	}
	cu = ct
bm:
	ey = m.G1
	if ey == 2 {
		goto bn
	}
	cv = ct
bo:
	eF = m.G1
	if eF == 0 {
		goto bp
	}
	a5 = cu
bq:
	eH = m.G1
	cw = 0
	if base.B2i32(eH == cw)|base.B2i32(cv == cw) != 0 {
		goto br
	}
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
bu:
	eV = m.G1
	if eV == 1 {
		ar = a0
		as = a1
		at = a2
		au = a3
		av = a4
		aw = 2
		goto f
	}
	goto K
bl:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cu = ex
	goto bm
bv:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	cx = 4
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + cx
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a5
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + cx
	goto bu
bn:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	cv = eE
	goto bo
bp:
	eG = m.G0
	I = eG - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 738
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 25254935
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 25299421
	*(*int32)(unsafe.Add(a, uint32(I))) = 25270227
	a5 = I
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn12680(m, 28479440, 25402732, a5)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bv
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cy = 0
	eY = m.G1
	if eY == 2 {
		goto bw
	}
	cz = cy
bx:
	e5 = m.G1
	if e5 == 2 {
		goto by
	}
	cA = cy
bz:
	fc = m.G1
	if fc == 0 {
		goto bA
	}
	bb = cz
bB:
	fe = m.G1
	cB = 0
	if base.B2i32(fe == cB)|base.B2i32(cA == cB) != 0 {
		goto bC
	}
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
bF:
	fs = m.G1
	if fs == 1 {
		ar = a6
		as = a7
		at = a8
		au = a9
		av = ba
		aw = 3
		goto f
	}
	goto O
bw:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cz = e4
	goto bx
bG:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cC
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bb
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cC
	goto bF
by:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cA = fb
	goto bz
bA:
	fd = m.G0
	J = fd - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 739
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 25254935
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 25299421
	*(*int32)(unsafe.Add(a, uint32(J))) = 25170867
	bb = J
	goto bB
bC:
	m.StepsLeft = b - 1
	ff = Fn12680(m, 28479440, 25402732, bb)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto bG
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cD = an
	goto R
S:
	if N != 0 {
		goto bH
	}
bI:
	if v != u {
		goto bJ
	}
bK:
	if u != 0 {
		goto bL
	}
bM:
	if L != 0 {
		goto bN
	}
bO:
	bc = 0
	if K == bc {
		aq = bc
		goto l
	}
	m.StepsLeft = b - 1
	Fn12745(m, K)
	a = m.M
	b = m.StepsLeft
	cG = bc
	goto T
bH:
	m.StepsLeft = b - 1
	Fn12745(m, N)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	X = v - 8
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	if cF != 0 {
		goto bQ
	}
bR:
	if cE != 0 {
		goto bS
	}
bT:
	if X != u {
		X = X - 8
		goto bP
	}
	goto bK
bQ:
	m.StepsLeft = b - 1
	Fn12745(m, cF)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn12745(m, cE)
	a = m.M
	b = m.StepsLeft
	goto bT
bL:
	m.StepsLeft = b - 1
	Fn12745(m, u)
	a = m.M
	b = m.StepsLeft
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn12745(m, L)
	a = m.M
	b = m.StepsLeft
	goto bO
U:
	m.G0 = Q + 16
	m.StepsLeft = b
	return aq
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aH, aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, i, q, D, j, k, E, l, F, r, ah, ai, aX, aY, aZ int32
	var a0, a1, a2, a3, n, a4, a5, aj, G, f, a6, H, a7, I, a8, ak int32
	var al, a9, ba, Z, bb, aa, am, bc, s, an, J, bd, ao, ap, g, be int32
	var bf, bg, aq, K, bh, ar, bi, bj, as, ab, c, bk, bl, ac, at, o int32
	var ad, au, bm, av, bn, L, N, bo, aw, bp, bq, O, br, bs, ax, ay int32
	var bt, bu, az, P, t, bv, bw, Q, R, bx, by, bz, ae, S, af, ag int32
	var bA, bB, bC, bD, bE, aA, aB, bF, T, U, bG, aC, V, bH, u, v int32
	var w, x, y, bI, bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	var bR, bS, h, aD, z, bT, bU, bV, aE, p, A, aF, W, aG, X, B float64
	var C float64
	Y = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	i = l0
	q = l1
	D = l2
	h = l3
	j = l4
	k = l5
	E = l6
	l = l7
	F = l8
	r = l9
	ah = Y
	ai = Y
	aD = float64(0)
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	n = Y
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	G = ah
	f = ai
	z = aD
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	H = G
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	I = H
p:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(n == ak) != 0 {
		goto q
	}
	Z = I
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	am = Z
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	an = am
	aE = z
v:
	J = an
	p = aE
b:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	ap = J
x:
	g = ap
	A = p
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	K = q
A:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	ab = K
	c = j
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	L = ab
	N = l
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	O = L
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ax = O
	ay = N
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	az = ax
M:
	P = az
	t = ay
c:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	Q = P
	W = h
	R = c
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		V = R
		goto d
	}
	ae = Q
	aG = W
	S = R
	af = t
	ag = g
	X = A
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	aA = S
	aB = ag
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	T = aA
	U = aB
e:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	aC = T
Y:
	V = aC
d:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 60
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bS = *(*float64)(unsafe.Add(a, uint32(d)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aM
	q = aW
	D = aN
	h = bR
	j = aO
	k = aP
	E = aQ
	l = aR
	F = aS
	r = aT
	ah = aU
	ai = aV
	aD = bS
	goto h
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(e)+52)) = C
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 60
	m.StepsLeft = b
	return 0
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = a3
	goto j
k:
	a5 = m.G0
	aj = a5 - 32
	m.G0 = aj
	G = base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))
	f = aj
	z = h
	goto l
m:
	if G != 0 {
		J = G
		p = z
		goto b
	}
	H = i & 1
	goto n
o:
	if H != 0 {
		am = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	I = f + 16
	goto p
q:
	al = 1
	m.StepsLeft = b - 1
	a9 = Fn10885(m, i, 60, al, I)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		u = q
		B = h
		v = j
		w = l
		x = I
		C = z
		y = 0
		goto a
	}
	Z = a9
	goto r
s:
	if Z != 0 {
		goto aa
	}
	aa = 28480560
ab:
	bT = *(*float64)(unsafe.Add(a, uint32(aa)))
	J = aa
	p = bT
	goto b
aa:
	aa = 28480552
	goto ab
u:
	s = i >> 1
	if s <= 1581 {
		goto ac
	}
	if uint32(s) < 1931 {
		g = s
		A = z
		goto y
	}
	bV = *(*float64)(unsafe.Add(a, _consts[0]))
	an = s
	aE = bV
	goto v
ac:
	bU = *(*float64)(unsafe.Add(a, _consts[1]))
	J = s
	p = bU
	goto b
w:
	ao = base.F64_ne(p, float64(0))
	if ao != 0 {
		ae = q
		aG = h
		S = j
		af = l
		ag = ao
		X = p
		goto R
	}
	ap = i >> 1
	goto x
z:
	m.StepsLeft = b - 1
	bf = Fn536(m, g, q, D, h, E, l, f+28, r)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		aA = j
		aB = g
		goto V
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aq = 1
	K = bg<<(uint(aq)%32) | aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn495(m, K, j, F)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		u = K
		B = h
		v = j
		w = l
		x = g
		C = A
		y = ar
		goto a
	}
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = base.B2i32(as == 0)
	c = as
	goto E
F:
	if ab != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bl & 31
ad:
	ad = o - 10
	switch ad {
	case 0:
		P = ad
		t = o
		goto c
	default:
		av = o
	case 5:
		goto ae
	case 11:
		ax = ad
		ay = o
		goto K
	}
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	L = bn
	N = av
	goto G
ae:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = base.B2i32(au == 1)
	if au == 1 {
		T = c
		U = g
		goto e
	}
	P = bm
	t = o
	goto c
f:
	ac = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ac)%32)&43 != 0 {
		goto ag
	}
	at = 0
ah:
	if at != 0 {
		av = ac
		goto af
	}
	o = c&1 | 20
	goto ad
ag:
	at = base.B2i32(uint32(ac) <= 5)
	goto ah
H:
	aw = 1
	m.StepsLeft = b - 1
	bp = Fn10885(m, c, L, aw, f)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == aw {
		u = L
		B = h
		v = c
		w = N
		x = g
		C = A
		y = 2
		goto a
	}
	O = bp
	goto I
J:
	bs = base.B2i32(O == 0)
	if O == 0 {
		P = bs
		t = N
		goto c
	}
	T = c
	U = g
	goto e
L:
	bu = base.B2i32(uint32(c) < 2)
	if uint32(c) < 2 {
		T = c
		U = g
		goto e
	}
	az = bu
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if bw != 0 {
		goto ai
	}
	aF = float64(1)
aj:
	Q = f + 24
	W = aF
	R = 1
	goto O
ai:
	aF = float64(-1)
	goto aj
P:
	m.StepsLeft = b - 1
	Fn491(m, i, W, Q, k)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		u = Q
		B = W
		v = R
		w = t
		x = g
		C = A
		y = 3
		goto a
	}
	goto Q
S:
	m.StepsLeft = b - 1
	Fn491(m, i, X, S, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		u = ae
		B = aG
		v = S
		w = af
		x = ag
		C = X
		y = 4
		goto a
	}
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	bE = Fn536(m, bD, ae, D, X, E, af, F, r)
	a = m.M
	b = m.StepsLeft
	V = bE
	goto d
W:
	V = 0
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	aC = 1
	goto Y
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return V
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bw, bx, by, bz, bA, v, bB, bC, bD, bE, bF, bG, bH, d, n int32
	var o, a5, G, H, I, bI, bJ, bK, bL, bM, bN, bO, c, bP, z, bQ int32
	var bR, a6, a7, U, as, A, bS, J, a8, at, au, av, bT, a9, bU, bV int32
	var ba, K, bW, bb, bX, aw, bc, p, V, L, bY, W, bZ, ax, bd, b0 int32
	var ay, X, Y, Z, aa, b1, az, aA, b2, be, b3, b4, b5, bf, bg, b6 int32
	var bh, bi, q, r, s, w, ab, aB, aC, b7, b8, b9, B, ca, cb, N int32
	var O, cc, bj, bk, ac, ad, aD, cd, ce, cf, t, aE, bl, cg, bm, bn int32
	var C, x, D, ch, ci, cj, P, ck, cl, cm, cn, co, Q, cp, cq, cr int32
	var cs, ct, R, E, bo, bp, aF, cu, cv, cw, cx, cy, cz, cA, ae, cB int32
	var cC, bq, cD, cE, aG, u, cF, af, cG, br, cH, cI, ag, cJ, cK, ah int32
	var cL, cM, bs, cN, aH, cO, cP, cQ, aI, aJ, aK, cR, bt, cS, cT, cU int32
	var aL, aM, aN, aO, aP, cV, cW, cX, cY, cZ, c0, S, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, aQ, aR, ai, aS, c9, da, aj, db, dc, dd, bu, aT int32
	var aU, aV, aW, aX, aY, de, df, ak, dg, dh, di, bv, aZ, a0, a1, a2 int32
	var a3, a4, dj, dk, al, dl, dm, dn, T, am, an, ao, ap, aq, ar, do int32
	var dp, dq, e, f, g, h, i, j, k, l, dr, ds, dt, du, dv, dw int32
	var y, dx, dy, dz int32
	_ = cS
	F = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	d = l0
	n = l1
	o = l2
	a5 = F
	G = F
	H = F
	I = F
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	c = F
i:
	bP = m.G1
	if bP != 0 {
		goto j
	}
	z = base.B2i32(d == 0)
k:
	bQ = m.G1
	if bQ == 0 {
		goto l
	}
	U = z
	as = G
	A = H
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	au = as
	av = I
o:
	bT = m.G1
	a9 = 0
	if base.B2i32(bT == a9)|base.B2i32(c == a9) != 0 {
		goto p
	}
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	ba = au
	K = av
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	p = d
	V = U
	L = ba
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	W = V
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	ay = n
	X = o
	Y = W
	Z = L
	aa = A
y:
	b1 = m.G1
	if b1|ay == 0 {
		goto z
	}
	aA = ay
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(c == 1) != 0 {
		goto B
	}
C:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	bf = aA
E:
	bg = bf
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	q = Y
	r = Z
	s = aa
H:
	w = p
	ab = bg
	aB = X
	aC = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(c == 2) != 0 {
		goto J
	}
	B = aB
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	N = ab
	O = aC
M:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	ac = w
	ad = N
	aD = B
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(c == 3) != 0 {
		goto P
	}
Q:
	cf = m.G1
	if cf == 0 {
		goto R
	}
	t = ac
	aE = ad
	bl = aD
S:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	C = aE
	x = bl
	D = O
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
W:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(c == 5) != 0 {
		goto X
	}
Y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 6) != 0 {
		goto Z
	}
aa:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	aQ = t
	aR = C
	ai = x
	aS = D
ac:
	c9 = m.G1
	if c9 == 0 {
		goto ad
	}
	aj = aQ
ae:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
ag:
	dd = m.G1
	if dd == 0 {
		goto ah
	}
	bu = aj
	aT = aR
	aU = ai
	aV = q
	aW = r
	aX = s
	aY = aS
ai:
	de = m.G1
	if de == 0 {
		goto aj
	}
	ak = bu
ak:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	bv = ak
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
ao:
	dj = m.G1
	if dj == 0 {
		goto ap
	}
	al = bv
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
as:
	dn = m.G1
	if dn == 0 {
		goto at
	}
	T = al
	am = aZ
	an = a0
	ao = a1
	ap = a2
	aq = a3
	ar = a4
b:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(c == 10) != 0 {
		goto au
	}
av:
	dq = m.G1
	if dq == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bB
	n = bH
	o = bC
	a5 = bD
	G = bE
	H = bF
	I = bG
	goto g
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = l
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 28
	m.StepsLeft = b
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	c = bO
	goto i
j:
	z = a5
	goto k
l:
	if z != 0 {
		T = d
		am = n
		an = o
		ao = z
		ap = G
		aq = H
		ar = I
		goto b
	}
	if d&3 != 0 {
		T = d
		am = n
		an = o
		ao = z
		ap = G
		aq = H
		ar = I
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&31 != 12 {
		T = d
		am = n
		an = o
		ao = z
		ap = G
		aq = H
		ar = I
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = a6 & -2
	U = a7
	as = a7
	A = a6
	goto m
n:
	J = as
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = base.B2i32(J == 27709880)
	if J == 27709880 {
		ba = J
		K = a8
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if at != 0 {
		J = at
		goto ax
	}
	au = at
	av = a8
	goto o
p:
	m.StepsLeft = b - 1
	Fn5123(m, U, 27709880)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		e = d
		f = n
		g = o
		h = U
		i = au
		j = A
		k = av
		l = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bb = d + 20
	if A&1 == 0 {
		goto ay
	}
	aw = bb
az:
	bc = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = aw
	V = base.B2i32(bc&1 == 0)
	L = bc
	goto u
ay:
	bX = *(*int32)(unsafe.Add(a, uint32(bb)))
	aw = bX
	goto az
v:
	if V != 0 {
		bv = p
		aZ = n
		a0 = o
		a1 = V
		a2 = L
		a3 = A
		a4 = K
		goto ao
	}
	W = L & 64
	goto w
x:
	if W != 0 {
		bu = p
		aT = n
		aU = o
		aV = W
		aW = L
		aX = A
		aY = K
		goto ai
	}
	ax = 2
	bd = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ay = base.B2i32(b0 == ax)
	X = o >> (uint(bd) % 32)
	Y = n >> (uint(bd) % 32)
	Z = base.B2i32(o == ax)
	aa = base.B2i32(n == ax)
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if az != 0 {
		bg = az
		goto F
	}
	aA = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn1926(m, p)
	a = m.M
	b = m.StepsLeft
	be = 1
	b3 = m.G1
	if b3 == be {
		e = p
		f = aA
		g = X
		h = Y
		i = Z
		j = aa
		k = K
		l = be
		goto a
	}
	goto C
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	bf = b5
	goto E
G:
	if Z != 0 {
		goto aA
	}
	bh = X
aB:
	if aa != 0 {
		goto aC
	}
	bi = Y
aD:
	q = p + 20
	r = bh
	s = bi
	goto H
aA:
	bh = 0
	goto aB
aC:
	bi = -1
	goto aD
J:
	m.StepsLeft = b - 1
	b8 = Fn1789(m, q, s, r)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		e = w
		f = ab
		g = aB
		h = q
		i = r
		j = s
		k = aC
		l = 2
		goto a
	}
	B = b8
	goto K
L:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+36))
	N = ab - cb
	O = base.B2i32(B == -5)
	goto M
N:
	if O != 0 {
		t = w
		aE = N
		bl = B
		goto S
	}
	if B != 0 {
		aQ = w
		aR = N
		ai = B
		aS = O
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ac = bj
	ad = bk + N
	aD = bk
	goto O
P:
	m.StepsLeft = b - 1
	Fn9565(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		e = ac
		f = ad
		g = aD
		h = q
		i = r
		j = s
		k = O
		l = 3
		goto a
	}
	goto Q
R:
	m.StepsLeft = b
	return 2
T:
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	C = bn + aE
	x = bm
	D = bn
	goto U
V:
	m.StepsLeft = b - 1
	Fn9565(m, x, C)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		e = t
		f = C
		g = x
		h = q
		i = r
		j = s
		k = D
		l = 4
		goto a
	}
	goto W
X:
	P = 0
	ck = m.G1
	if ck == 2 {
		goto aE
	}
	R = 25311583
	E = P
	bo = P
	bp = P
	aF = P
aF:
	cu = m.G1
	if cu == 2 {
		goto aG
	}
	ae = P
aH:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	aG = bo
	u = bp
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
	af = aG
aL:
	cG = m.G1
	br = 0
	if base.B2i32(cG == br)|base.B2i32(ae == br) != 0 {
		goto aM
	}
	ag = af
aN:
	cJ = m.G1
	if cJ == 0 {
		goto aO
	}
	ah = aF
aP:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ae == 1) != 0 {
		goto aQ
	}
	aH = E
aR:
	cO = m.G1
	if cO == 0 {
		goto aS
	}
	aI = R
	aJ = aH
	aK = ag
aT:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(ae == 2) != 0 {
		goto aU
	}
d:
	cU = m.G1
	if cU == 0 {
		goto aV
	}
e:
	c4 = m.G1
	if c4 == 1 {
		e = t
		f = C
		g = x
		h = q
		i = r
		j = s
		k = D
		l = 5
		goto a
	}
	goto Y
aE:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = cp
	E = ct
	bo = cq
	bp = cr
	aF = cs
	goto aF
c:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aP
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aO
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	goto e
aG:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ae = cA
	goto aH
aI:
	cC = m.G0
	bq = cC - 16
	m.G0 = bq
	m.StepsLeft = b - 1
	cD = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aG = base.B2i32(cE&-3 == 0)
	u = bq
	goto aJ
aK:
	if aG != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = E
	af = u + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	cH = Fn11149(m, af)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aL = R
		aM = E
		aN = af
		aO = aF
		aP = 0
		goto c
	}
	ag = cH
	goto aN
aO:
	cK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = cK
	goto aP
aQ:
	m.StepsLeft = b - 1
	cM = Fn5091(m, 0, ag, ah, R, E)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cN = m.G1
	if cN == bs {
		aL = R
		aM = E
		aN = ag
		aO = ah
		aP = bs
		goto c
	}
	aH = cM
	goto aR
aS:
	cP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = cP
	aJ = cQ
	aK = u + 12
	goto aT
aU:
	bt = 1
	m.StepsLeft = b - 1
	cS = Fn11004(m, aI, aJ, bt, aK)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == bt {
		aL = aI
		aM = aJ
		aN = aK
		aO = ah
		aP = 2
		goto c
	}
	goto d
aV:
	m.G0 = u + 16
	goto e
Z:
	m.StepsLeft = b - 1
	Fn1926(m, t)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		e = t
		f = C
		g = x
		h = q
		i = r
		j = s
		k = D
		l = 6
		goto a
	}
	goto aa
ab:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	w = t
	ab = c8
	aB = x
	aC = D
	goto I
ad:
	da = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	aj = da
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1916(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		e = aj
		f = aR
		g = ai
		h = q
		i = r
		j = s
		k = aS
		l = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = df
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25191789, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		e = ak
		f = aT
		g = aU
		h = aV
		i = aW
		j = aX
		k = aY
		l = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dk = *(*int32)(unsafe.Add(a, _consts[6]))
	al = dk
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5083(m, al, 25169620, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		e = al
		f = aZ
		g = a0
		h = a1
		i = a2
		j = a3
		k = a4
		l = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn5124(m, T, 25238374)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		e = T
		f = am
		g = an
		h = ao
		i = ap
		j = aq
		k = ar
		l = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cP, cQ, cR, cS, cT, i, cU, cV, cW, cX, cY, cZ, c0, c1, c int32
	var A, j, bD, I, bE, bF, e, c2, c3, c4, c5, c6, c7, c8, f, c9 int32
	var da, bG, bH, ad, d, g, db, bI, bJ, ae, af, dc, dd, ag, ah, de int32
	var bK, bL, df, dg, dh, di, dj, aN, dk, dl, dm, ai, aO, aP, dn, do int32
	var dp, dq, dr, ds, dt, du, bM, bN, dv, dw, bO, dx, dy, dz, dA, dB int32
	var dC, dD, aQ, dE, dF, dG, bP, dH, aR, dI, dJ, aS, aj, dK, aT, dL int32
	var dM, dN, dO, dP, aU, dQ, dR, dS, aV, bQ, aW, dT, dU, dV, dW, dX int32
	var dY, dZ, ak, d0, d1, J, al, aX, d2, bR, bS, d3, d4, K, d5, am int32
	var d6, aY, aZ, d7, bT, d8, d9, u, ea, eb, ec, ed, ee, a0, ef, a1 int32
	var a2, a3, eg, eh, ei, ej, ek, el, a4, em, en, eo, bU, bV, ep, a5 int32
	var eq, v, h, a6, a7, er, bW, an, ao, es, a8, ap, et, aq, eu, bX int32
	var L, ar, N, ev, bY, ew, B, ex, ey, ez, eA, eB, O, eC, eD, eE int32
	var eF, eG, as, bZ, b0, b1, b2, eH, eI, eJ, eK, eL, eM, eN, at, eO int32
	var eP, b3, b4, b5, a9, eQ, eR, P, Q, R, au, eS, b6, av, eT, b7 int32
	var eU, eV, S, eW, b8, C, b9, eX, ca, aw, eY, eZ, cb, e0, D, e1 int32
	var ba, e2, ax, e3, e4, bb, e5, e6, cc, e7, bc, bd, be, bf, e8, e9 int32
	var fa, fb, fc, fd, T, fe, ff, fg, cd, fh, ce, bg, fi, ay, az, fj int32
	var fk, fl, U, fm, cf, bh, bi, fn, cg, fo, bj, V, bk, bl, bm, fp int32
	var ch, fq, fr, fs, ci, cj, ft, ck, bn, bo, bp, bq, br, fu, k, w int32
	var x, aA, y, E, fv, fw, cl, W, cm, cn, fx, F, fy, fz, fA, fB int32
	var fC, X, fD, fE, fF, fG, fH, aB, co, cp, cq, cr, fI, fJ, fK, fL int32
	var fM, fN, fO, aC, fP, fQ, cs, ct, cu, bs, fR, fS, Y, Z, aa, aD int32
	var fT, cv, aE, fU, cw, fV, fW, ab, fX, cx, G, cy, fY, cz, aF, fZ int32
	var f0, cA, f1, H, f2, bt, f3, aG, f4, f5, bu, f6, f7, cB, f8, bv int32
	var bw, bx, by, f9, ga, gb, gc, gd, ge, ac, gf, gg, gh, cC, gi, cD int32
	var aH, gj, cE, gk, gl, gm, gn, gp, bz, gq, gr, gs, bA, aI, cF, gt int32
	var gu, gv, gw, gx, gy, gz, cG, gA, gB, aJ, cH, gC, bB, aK, gD, cI int32
	var gE, gF, cJ, gG, gH, gI, gJ, gK, gL, gM, bC, gN, gO, gP, cK, gQ int32
	var aL, gR, gS, gT, cL, cM, gU, gV, gW, gX, cN, gY, cO, aM, gZ, l int32
	var n, o, p, q, r, s, g0, g1, g2, g3, g4, g5, t, g6, g7, g8 int32
	_ = gV
	z = 0
	cP = m.G1
	if cP == 2 {
		goto o
	}
	c = l0
	A = l1
	j = l2
	bD = z
	I = z
	bE = z
	bF = z
	e = z
p:
	c2 = m.G1
	if c2 == 2 {
		goto q
	}
	f = z
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	ad = bD
	d = bE
	g = bF
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	ae = A
	af = ad
v:
	dc = m.G1
	if dc == 0 {
		goto w
	}
	ag = ae
	ah = I
x:
	de = m.G1
	bK = 0
	if base.B2i32(de == bK)|base.B2i32(f == bK) != 0 {
		goto y
	}
	aR = ag
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	aS = aR
	aj = ah
B:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	a5 = j
D:
	eq = m.G1
	if eq == 0 {
		goto E
	}
	v = aS
	h = a5
	a6 = af
	a7 = aj
g:
	er = m.G1
	if er == 0 {
		goto F
	}
	an = a6
	ao = a7
G:
	es = m.G1
	if es == 0 {
		goto H
	}
	L = v
	ar = an
	N = ao
I:
	ev = m.G1
	if ar != 0 {
		goto J
	}
	bY = 1
K:
	if bY != 0 {
		goto L
	}
	bg = h
M:
	fi = m.G1
	if fi == 0 {
		goto N
	}
	ay = bg
	az = ar
O:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	U = az
Q:
	fm = m.G1
	if fm == 0 {
		goto R
	}
	bh = ay
	bi = N
S:
	fn = m.G1
	if fn == 0 {
		goto T
	}
	bj = L
	V = bh
	bk = bi
	bl = g
	bm = e
U:
	fp = m.G1
	if V != 0 {
		goto V
	}
	ch = 1
W:
	if ch != 0 {
		goto X
	}
	cj = V
Y:
	ft = m.G1
	if ft != 0 {
		goto Z
	}
	ck = U
aa:
	bn = bj
	bo = ck
	bp = bk
	bq = bl
	br = bm
ab:
	fu = m.G1
	if fu == 0 {
		goto ac
	}
	k = bn
	w = bo
	x = U
	aA = bp
	y = bq
	E = br
b:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto ad
	}
	cl = -5
	if y&8 == 0 {
		aM = cl
		goto c
	}
	W = cl
	cm = base.B2i32(w != 2)
ae:
	if cm != 0 {
		goto af
	}
	cn = 1
ag:
	if cn != 0 {
		goto ah
	}
	aH = w
ai:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	aL = aH
ak:
	gR = m.G1
	gS = m.G1
	if gS != 0 {
		goto al
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	cL = base.B2i32(gT&4 == 0)
am:
	if cL != 0 {
		goto an
	}
	cM = 1
ao:
	if cM != 0 {
		goto ap
	}
aq:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
as:
	cN = W
at:
	gY = m.G1
	if gY != 0 {
		goto au
	}
	cO = 0
av:
	aM = cO
c:
	gZ = m.G1
	if gZ == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cU
	A = c1
	j = cV
	bD = cW
	I = cX
	bE = cY
	bF = cZ
	e = c0
	goto p
a:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = s
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 32
	m.StepsLeft = b
	return 0
q:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	f = c8
	goto r
s:
	da = m.G0
	bG = da - 32
	m.G0 = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	ad = base.B2i32(bH&16 == 0)
	d = bG
	g = bH
	goto t
u:
	if ad != 0 {
		v = A
		h = j
		a6 = ad
		a7 = I
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+388))
	bJ = base.B2i32(bI != A)
	if bI != A {
		v = A
		h = j
		a6 = bJ
		a7 = I
		goto g
	}
	ae = base.B2i32(j != 2)
	af = bJ
	goto v
w:
	if ae != 0 {
		aS = ae
		aj = I
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = dd
	ah = 0
	goto x
y:
	bL = 0
	df = m.G1
	if df == 2 {
		goto ax
	}
	ai = 25404709
	aO = bL
	aP = ag
ay:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto az
	}
	bM = bL
aA:
	if base.B2i32(dn == 0)|base.B2i32(bM == 0) != 0 {
		goto aB
	}
	bO = ai
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		l = ag
		n = j
		o = af
		p = ah
		q = g
		r = e
		s = 0
		goto a
	}
	aR = bP
	goto z
ax:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ai = dk
	aO = dl
	aP = dm
	goto ay
aE:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bN
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	bP = 0
	goto h
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bM = du
	goto aA
aB:
	bN = 0
	m.StepsLeft = b - 1
	dv = Fn9996(m, ai, aO, aP, bN)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aE
	}
	bO = dv
	goto aC
aD:
	bP = bO
	goto h
A:
	m.StepsLeft = b - 1
	dJ = Fn10005(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = dJ
	aM = ah
	goto c
C:
	aT = 0
	dL = m.G1
	if dL == 2 {
		goto aF
	}
	aV = j
	bQ = aT
	aW = aT
aG:
	dT = m.G1
	if dT == 2 {
		goto aH
	}
	ak = aT
aI:
	d0 = m.G1
	if d0 == 0 {
		goto aJ
	}
	al = aV
	aX = bQ
aK:
	d2 = m.G1
	bR = 0
	if base.B2i32(d2 == bR)|base.B2i32(ak == bR) != 0 {
		goto aL
	}
	K = al
aM:
	d5 = m.G1
	if d5 != 0 {
		goto aN
	}
	am = base.B2i32(K&1 == 0)
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	aZ = K
aQ:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(ak == 1) != 0 {
		goto aR
	}
aS:
	d9 = m.G1
	if d9 == 0 {
		goto aT
	}
	u = aZ
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
aW:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ak == 2) != 0 {
		goto aX
	}
aY:
	ee = m.G1
	if ee == 0 {
		goto aZ
	}
	a0 = u
i:
	ef = m.G1
	if ef == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bV = 1
	ep = m.G1
	if ep == bV {
		l = aS
		n = j
		o = af
		p = aj
		q = g
		r = e
		s = bV
		goto a
	}
	a5 = bU
	goto D
aF:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	dR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = dQ
	bQ = dS
	aW = dR
	goto aG
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a3
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	bU = 0
	goto j
aH:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ak = dZ
	goto aI
aJ:
	d1 = m.G0
	J = d1 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	al = J + 8 | 1
	aX = J
	goto aK
aL:
	bS = 1
	m.StepsLeft = b - 1
	d3 = Fn9502(m, 28477080, al, bS)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bS {
		a1 = al
		a2 = aW
		a3 = 0
		goto d
	}
	K = d3
	goto aM
aN:
	am = aW
	goto aO
aP:
	if am != 0 {
		u = K
		goto aU
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K&-2)))
	if aY&255 == 14 {
		a0 = aY
		goto i
	}
	aZ = aY
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d8 = m.G1
	if d8 == bT {
		a1 = aZ
		a2 = am
		a3 = bT
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if u == 0 {
		goto k
	}
	if u&2 != 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if eb&31 == 20 {
		a0 = u
		goto i
	}
k:
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		a1 = u
		a2 = am
		a3 = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = aX + 16
	bU = a0
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = a5
	cN = aj
	goto at
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+372))
	an = base.B2i32(bW == 0)
	ao = bW
	goto G
H:
	if an != 0 {
		k = v
		w = h
		x = an
		aA = ao
		y = g
		E = e
		goto b
	}
	a8 = 2
	ap = *(*int32)(unsafe.Add(a, uint32(ao+v<<(uint(a8)%32)+516)))
	et = base.B2i32(ap == a8)
	if ap == a8 {
		k = v
		w = h
		x = et
		aA = ap
		y = g
		E = e
		goto b
	}
	m.StepsLeft = b - 1
	aq = Fn4041(m, ap, 1)
	a = m.M
	b = m.StepsLeft
	eu = base.B2i32(aq == 2)
	if aq == 2 {
		k = v
		w = h
		x = eu
		aA = aq
		y = g
		E = e
		goto b
	}
	bX = 2
	L = bX
	ar = base.B2i32(h != bX)
	N = aq
	goto I
J:
	bY = ev
	goto K
L:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 2) != 0 {
		goto a1
	}
	ce = h
a2:
	bg = ce
	goto M
a1:
	B = 0
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	as = B
	bZ = B
	b0 = B
	b1 = B
	b2 = B
a4:
	eH = m.G1
	if eH == 2 {
		goto a5
	}
	at = B
a6:
	eO = m.G1
	if eO == 0 {
		goto a7
	}
	P = bZ
	Q = b0
	R = b1
	au = b2
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	av = as
ba:
	eT = m.G1
	b7 = 0
	if base.B2i32(eT == b7)|base.B2i32(at == b7) != 0 {
		goto bb
	}
	S = P
bc:
	eW = m.G1
	if eW == 0 {
		goto bd
	}
	C = av
	b9 = S
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	aw = b9
bg:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(at == 1) != 0 {
		goto bh
	}
	D = aw
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
	ba = Q
bk:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(at == 2) != 0 {
		goto bl
	}
	bb = C
bm:
	e5 = m.G1
	if e5 == 0 {
		goto bn
	}
bo:
	cc = D
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		l = L
		n = h
		o = ar
		p = N
		q = g
		r = e
		s = 2
		goto a
	}
	ce = cd
	goto a2
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 20
	eB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	eD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	as = eC
	bZ = eG
	b0 = eD
	b1 = eE
	b2 = eF
	goto a4
e:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bf
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bc
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = au
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	cd = 0
	goto l
a5:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	at = eN
	goto a6
a7:
	eP = m.G0
	b3 = eP - 16
	m.G0 = b3
	b4 = as + 17
	b5 = 24
	if uint32(b5) < uint32(b4) {
		goto br
	}
	a9 = b5
bs:
	m.StepsLeft = b - 1
	eQ = Fn5802(m, a9)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
	P = base.B2i32(eQ == 0)
	Q = a9
	R = b3
	au = eR
	goto a8
br:
	a9 = b4
	goto bs
a9:
	if P != 0 {
		C = as
		b9 = P
		goto be
	}
	m.StepsLeft = b - 1
	b6 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b6
	av = b6
	goto ba
bb:
	m.StepsLeft = b - 1
	eU = Fn5648(m, av, au, 5, Q)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bc = av
		bd = P
		be = Q
		bf = 0
		goto e
	}
	S = eU
	goto bc
bd:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(S+16))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(S+12))) = b8
	cc = S
	goto bp
bf:
	m.StepsLeft = b - 1
	ca = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ca
	aw = ca
	goto bg
bh:
	m.StepsLeft = b - 1
	eZ = Fn5648(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e0 = m.G1
	if e0 == cb {
		bc = C
		bd = aw
		be = Q
		bf = cb
		goto e
	}
	D = eZ
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(D+20))) = C
	*(*int64)(unsafe.Add(a, uint32(D+12))) = 0
	ba = D + 16
	goto bk
bl:
	ax = 1
	m.StepsLeft = b - 1
	e3 = Fn5850(m, ax, C, ax, ax)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == ax {
		bc = C
		bd = D
		be = ba
		bf = 2
		goto e
	}
	bb = e3
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(e6)
	goto bo
bq:
	m.G0 = R + 16
	cd = cc
	goto l
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	ay = d + 20
	az = d + 12
	goto O
P:
	m.StepsLeft = b - 1
	fk = Fn5299(m, 1329, ay, az)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		l = L
		n = ay
		o = az
		p = N
		q = g
		r = e
		s = 3
		goto a
	}
	U = fk
	goto Q
R:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = cf
	bi = base.B2i32(cf == 0)
	goto S
T:
	if bi != 0 {
		cg = 0
		fo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
		bj = 256
		V = base.B2i32(fo&4 == cg)
		bk = cg
		bl = 380
		bm = 356
		goto U
	}
	bn = L
	bo = bh
	bp = -6
	bq = 356
	br = 384
	goto ab
V:
	ch = fp
	goto W
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 4) != 0 {
		goto bt
	}
	ci = V
bu:
	cj = ci
	goto Y
bt:
	m.StepsLeft = b - 1
	fr = Fn7649(m, U)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		l = bj
		n = V
		o = U
		p = bk
		q = bl
		r = bm
		s = 4
		goto a
	}
	ci = fr
	goto bu
Z:
	ck = cj
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c+br))) = bo
	*(*int32)(unsafe.Add(a, uint32(c+bq))) = bn
	aM = bp
	goto c
ad:
	W = aA
	cm = x
	goto ae
af:
	cn = fv
	goto ag
ah:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 5) != 0 {
		goto bv
	}
	cD = w
bw:
	aH = cD
	goto ai
bv:
	F = 0
	fy = m.G1
	if fy == 2 {
		goto bx
	}
	aB = F
	co = F
	cp = F
	cq = F
	cr = F
by:
	fI = m.G1
	if fI == 2 {
		goto bz
	}
	aC = F
bA:
	fP = m.G1
	if fP == 0 {
		goto bB
	}
	Y = co
	Z = cp
	aa = cq
	aD = cr
bC:
	fT = m.G1
	if fT == 0 {
		goto bD
	}
	aE = aB
bE:
	fU = m.G1
	cw = 0
	if base.B2i32(fU == cw)|base.B2i32(aC == cw) != 0 {
		goto bF
	}
	ab = Y
bG:
	fX = m.G1
	if fX == 0 {
		goto bH
	}
	G = aE
	cy = ab
bI:
	fY = m.G1
	if fY == 0 {
		goto bJ
	}
	aF = cy
bK:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aC == 1) != 0 {
		goto bL
	}
	H = aF
bM:
	f2 = m.G1
	if f2 == 0 {
		goto bN
	}
	bt = Z
bO:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aC == 2) != 0 {
		goto bP
	}
	bu = G
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
bS:
	cB = H
bT:
	f8 = m.G1
	if f8 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gi = m.G1
	if gi == 1 {
		l = k
		n = w
		o = x
		p = W
		q = y
		r = E
		s = 5
		goto a
	}
	cD = cC
	goto bw
bx:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 20
	fC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	fE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aB = fD
	co = fH
	cp = fE
	cq = fF
	cr = fG
	goto by
f:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = by
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aD
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 20
	cC = 0
	goto m
bz:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aC = fO
	goto bA
bB:
	fQ = m.G0
	cs = fQ - 16
	m.G0 = cs
	ct = aB + 17
	cu = 24
	if uint32(cu) < uint32(ct) {
		goto bV
	}
	bs = cu
bW:
	m.StepsLeft = b - 1
	fR = Fn5802(m, bs)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = base.B2i32(fR == 0)
	Z = bs
	aa = cs
	aD = fS
	goto bC
bV:
	bs = ct
	goto bW
bD:
	if Y != 0 {
		G = aB
		cy = Y
		goto bI
	}
	m.StepsLeft = b - 1
	cv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cv
	aE = cv
	goto bE
bF:
	m.StepsLeft = b - 1
	fV = Fn5648(m, aE, aD, 5, Z)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bv = aE
		bw = Y
		bx = Z
		by = 0
		goto f
	}
	ab = fV
	goto bG
bH:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+16))) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = cx
	cB = ab
	goto bT
bJ:
	m.StepsLeft = b - 1
	cz = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cz
	aF = cz
	goto bK
bL:
	m.StepsLeft = b - 1
	f0 = Fn5648(m, aF, aD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cA = 1
	f1 = m.G1
	if f1 == cA {
		bv = G
		bw = aF
		bx = Z
		by = cA
		goto f
	}
	H = f0
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = G
	*(*int64)(unsafe.Add(a, uint32(H+12))) = 0
	bt = H + 16
	goto bO
bP:
	aG = 1
	m.StepsLeft = b - 1
	f4 = Fn5850(m, aG, G, aG, aG)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == aG {
		bv = G
		bw = H
		bx = bt
		by = 2
		goto f
	}
	bu = f4
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(f7)
	goto bS
bU:
	m.G0 = aa + 16
	cC = cB
	goto m
aj:
	cE = 0
	gk = m.G1
	if gk == 2 {
		goto bX
	}
	bA = k
	aI = aH
	cF = cE
bY:
	gt = m.G1
	if gt == 2 {
		goto bZ
	}
	cG = cE
b0:
	gA = m.G1
	if gA == 0 {
		goto b1
	}
	bB = bA
	aK = cF
b2:
	gD = m.G1
	cI = 0
	if base.B2i32(gD == cI)|base.B2i32(cG == cI) != 0 {
		goto b3
	}
	cJ = aI
b4:
	gG = m.G1
	if gG == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gQ = m.G1
	if gQ == 1 {
		l = k
		n = aH
		o = x
		p = W
		q = y
		r = E
		s = 6
		goto a
	}
	aL = cK
	goto ak
bX:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 12
	gp = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(bz)))
	gr = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = gq
	aI = gr
	cF = gs
	goto bY
b6:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aK
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	cK = 0
	goto n
bZ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cG = gz
	goto b0
b1:
	gB = m.G0
	aJ = gB - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aI
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bA<<(uint(cH)%32) | cH
	gC = *(*int32)(unsafe.Add(a, _consts[8]))
	bB = gC
	aK = aJ
	goto b2
b3:
	m.StepsLeft = b - 1
	gE = Fn9937(m, bB, aK)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b6
	}
	cJ = gE
	goto b4
b5:
	m.G0 = aK + 16
	cK = cJ
	goto n
al:
	cL = k
	goto am
an:
	cM = gR
	goto ao
ap:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 7) != 0 {
		goto b7
	}
b8:
	goto aq
b7:
	m.StepsLeft = b - 1
	gV = Fn7649(m, aL)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		l = k
		n = aL
		o = x
		p = W
		q = y
		r = E
		s = 7
		goto a
	}
	goto b8
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aL
	goto as
au:
	cO = cN
	goto av
aw:
	m.G0 = d + 32
	m.StepsLeft = b
	return aM
}
func Fn2396(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, b, i, aN, ay, aO, az, C, aP, D, E, bO, bP, bQ, bR, bS int32
	var bT, bU, t, bV, bW, aQ, aR, bX, u, F, v, bY, aS, bZ, b0, G int32
	var H, I, b1, aT, aA, b2, b3, J, b4, aU, aV, aW, aX, K, b5, aY int32
	var aZ, l, L, w, b6, b7, aB, b8, a0, a1, N, O, P, b9, ca, Q int32
	var R, cb, cc, a2, cd, a3, ce, cf, a4, aC, a5, cg, aD, aE, aF, aG int32
	var ch, x, d, a6, a7, a8, S, T, U, ci, a9, cj, V, W, g, ck int32
	var cl, ba, aH, cm, cn, bb, X, bc, bd, be, co, bf, cp, cq, bg, cr int32
	var cs, ct, Y, Z, n, o, p, cu, cv, cw, aa, cx, cy, cz, ab, cA int32
	var cB, ac, ad, cC, aI, cD, cE, cF, cG, cH, y, cI, cJ, cK, cL, cM int32
	var bh, z, aJ, bi, bj, cN, cO, cP, cQ, cR, cS, cT, bk, j, bl, bm int32
	var cU, bn, ae, q, cV, cW, bo, bp, aK, cX, bq, br, cY, cZ, r, c0 int32
	var bs, bt, af, ag, c1, bu, c2, c3, c4, c5, c6, c7, A, c8, c9, da int32
	var db, k, ah, ai, aj, ak, dc, bv, al, dd, am, an, ao, ap, aq, ar int32
	var as, at, au, de, df, dg, dh, di, dj, f, dk, dl, dm int32
	var dn, B, bw, do, aL, aM, av, bx, dp, by, s, dq, dr, aw, ax int64
	h = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	b = l0
	i = l1
	aN = h
	ay = h
	aO = h
	az = h
	C = h
	aP = h
	D = h
	B = 0
	E = h
h:
	bO = m.G1
	if bO == 2 {
		goto i
	}
	t = h
j:
	bV = m.G1
	if bV == 0 {
		goto k
	}
	u = aN
	F = aO
	v = aP
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	G = ay
	H = F
	I = az
n:
	b1 = m.G1
	aT = 0
	if base.B2i32(b1 == aT)|base.B2i32(t == aT) != 0 {
		goto o
	}
	J = u
p:
	b4 = m.G1
	if J != 0 {
		goto q
	}
	aU = 1
r:
	if aU == 0 {
		al = J
		goto b
	}
	aV = J
	aW = G
	aX = H
	K = I
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	l = aV
	L = aW
	w = aX
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	N = L
	O = w
	P = K
	aL = B
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	Q = l
	R = N
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	a3 = Q
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	a4 = a3
C:
	aC = a4
	a5 = R
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
F:
	aD = aC
	aE = a5
	aF = O
	aG = P
	aM = aL
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	x = D
H:
	d = i
	a6 = aD
	a7 = aE
	a8 = aF
	S = aG
	T = C
	av = aM
	U = E
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ci = m.G1
	if ci == 0 {
		goto J
	}
	V = a6
	W = a7
	g = a8
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	Y = V
	Z = W
	n = S
	o = T
	s = av
	p = U
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto N
	}
	aa = Y
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	ac = Z
	ad = n
Q:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
S:
	k = aa
	ah = ac
	ai = ad
	aj = o
	aw = s
	ak = p
c:
	dc = m.G1
	if dc == 0 {
		goto T
	}
U:
	al = k
b:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 48
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bE
	i = bN
	aN = bF
	ay = bG
	aO = bH
	az = bI
	C = bJ
	aP = bK
	D = bL
	B = dn
	E = bM
	goto h
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 48
	m.StepsLeft = c
	return 0
i:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto j
k:
	bW = m.G0
	aQ = bW - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aR
	F = bX
	v = aQ
	goto l
m:
	if F != 0 {
		aV = u
		aW = ay
		aX = F
		K = az
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	G = b0&17334113 | 30
	H = aS
	I = bZ
	goto n
o:
	aA = 0
	m.StepsLeft = c - 1
	b2 = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, aA, u, G, aA)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		am = i
		an = u
		ao = G
		ap = H
		aq = I
		ar = C
		as = D
		ax = B
		at = E
		au = aA
		goto a
	}
	J = b2
	goto p
q:
	aU = b4
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = aY
	L = base.B2i32(uint32(aY) <= uint32(aZ))
	w = aZ
	goto u
v:
	if L != 0 {
		aD = l
		aE = L
		aF = w
		aG = K
		aM = B
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if b7 == 0 {
		goto W
	}
X:
	bw = base.I64_extend_i32_u(l)
	do = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bw * do
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	N = a1
	O = a0
	P = base.B2i32(a1 == 0)
	aL = bw
	goto w
W:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b8 = base.B2i32(uint32(aB) <= uint32(w))
	if uint32(aB) <= uint32(w) {
		aD = l
		aE = aB
		aF = b8
		aG = K
		aM = B
		goto e
	}
	goto X
x:
	if P != 0 {
		aC = l
		a5 = N
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)+40))
	Q = v + 8
	R = ca
	goto y
z:
	m.StepsLeft = c - 1
	cc = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, O, 5, Q)
	a = m.M
	c = m.StepsLeft
	a2 = 1
	cd = m.G1
	if cd == a2 {
		am = i
		an = Q
		ao = R
		ap = O
		aq = P
		ar = C
		as = D
		ax = aL
		at = E
		au = a2
		goto a
	}
	a3 = cc
	goto A
B:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = cf
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	goto F
G:
	if i != 0 {
		x = b + 112
		goto H
	}
	al = 0
	goto b
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = 0
	W = base.B2i32(uint32(cj) < uint32(a9))
	g = a9
	goto K
L:
	if W != 0 {
		k = V
		ah = W
		ai = S
		aj = T
		aw = av
		ak = U
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	ba = cl & 16
	if ba != 0 {
		k = V
		ah = ba
		ai = S
		aj = T
		aw = av
		ak = U
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aH = 1
	cm = base.B2i32(g != aH)
	if g != aH {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	X = 16711935
	bc = 8
	bd = 24
	be = base.I32_rotr(bb&X, bc) | base.I32_rotr(bb, bd)&X + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = base.I32_rotr(be&X, bc) | base.I32_rotr(be, bd)&X
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bf
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cp)+92)) = bf
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cq)+96)) = -1734529536
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	by = dp
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = bg
	Z = cm
	n = ct
	o = base.I32_wrap_i64(by)
	s = bx * base.I64_extend_i32_u(g-aH)
	p = cs
	goto M
Y:
	by = bx
	goto Z
N:
	m.StepsLeft = c - 1
	cv = m.T0[p].(func(*base.Module, int32, int32, int32, int64) int32)(m, Y, n, o, s)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		am = d
		an = Y
		ao = Z
		ap = g
		aq = n
		ar = o
		as = x
		ax = s
		at = p
		au = 2
		goto a
	}
	aa = cv
	goto O
P:
	if Z == 0 {
		goto aa
	}
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cy) < uint32(g) {
		goto ac
	}
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = base.B2i32(ab == 0)
	if ab == 0 {
		k = aa
		ah = ab
		ai = cA
		aj = o
		aw = s
		ak = p
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = ab
	ad = cB
	goto Q
aa:
	dq = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(x))) = dr
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	goto ad
R:
	aI = 0
	cD = m.G1
	if cD == 2 {
		goto ae
	}
	bh = ac
	z = g
	aJ = ad
	bi = aI
	bj = aI
af:
	cN = m.G1
	if cN == 2 {
		goto ag
	}
	bk = aI
ah:
	j = bh
	bl = bi
	bm = bj
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ae = bl
	q = bm
ak:
	cV = m.G1
	if cV == 0 {
		goto al
	}
	aK = ae
am:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bk == bq) != 0 {
		goto an
	}
	r = aK
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
	bt = q
aq:
	af = r
	ag = bt
d:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
f:
	db = m.G1
	if db == 1 {
		am = d
		an = aa
		ao = ac
		ap = g
		aq = ad
		ar = o
		as = x
		ax = s
		at = p
		au = 3
		goto a
	}
	goto S
ae:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = cI
	z = cM
	aJ = cJ
	bi = cK
	bj = cL
	goto af
as:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	goto f
ag:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bk = cT
	goto ah
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ae = bn
	q = base.B2i32(bn == 0)
	goto ak
al:
	if q == 0 {
		goto at
	}
au:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = base.B2i32(uint32(bo) <= uint32(z))
	if uint32(bo) <= uint32(z) {
		af = bp
		ag = q
		goto d
	}
	aK = bp
	goto am
at:
	cW = base.B2i32(1 < uint32(ae&255-5))
	if 1 < uint32(ae&255-5) {
		af = cW
		ag = q
		goto d
	}
	goto au
an:
	br = 1
	m.StepsLeft = c - 1
	cY = Fn2373(m, j, z, aJ, br)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == br {
		goto as
	}
	r = cY
	goto ao
ap:
	bs = base.B2i32(r == 0)
	if r == 0 {
		af = r
		ag = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	bt = bs
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if bu != 0 {
		j = bu
		bl = af
		bm = ag
		goto ai
	}
	goto f
T:
	if k != 0 {
		al = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv != 0 {
		d = bv
		a6 = k
		a7 = ah
		a8 = g
		S = ai
		T = aj
		av = aw
		U = ak
		goto I
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = c
	return al
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, i, aA, aB, aC, aD, aE, aF, aG, c, d int32
	var B, u, ac, ad, ae, aH, aI, aJ, aK, aL, aM, aN, f, aO, af, ag int32
	var R, S, v, aP, ah, r, aQ, aR, aS, ai, aj, w, g, aT, ak, aU int32
	var al, aV, aW, T, aX, am, aY, aZ, C, a0, a1, D, a2, a3, an, a4 int32
	var s, a5, a6, a7, x, a8, a9, ba, h, bb, bc, E, bd, be, bf, U int32
	var bg, bh, bi, V, bj, bk, bl, y, bm, ao, W, bn, bo, F, bp, bq int32
	var br, ap, G, X, bs, e, Y, bt, Z, aa, bu, j, z, bv, ab, bw int32
	var H, I, bx, by, J, K, t, L, bz, N, O, P, Q, bA, bB, bC int32
	var k, l, n, o, p, bD, bE, bF, bG, bH, bI, q, bJ, bK, bL int32
	var aq, ar, as, at, au int64
	_, _ = bh, bk
	A = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	c = l0
	d = l1
	B = l2
	u = l3
	ac = A
	ad = A
	ae = A
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	f = A
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	R = ac
	S = ad
	v = ae
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	w = R
	g = S
o:
	aT = m.G1
	if g != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	am = w
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	C = am
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	D = C
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	s = D
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	x = g
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	h = s
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	E = x
E:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	U = E
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	ao = h
	W = U
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	F = ao
K:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ap = F
M:
	G = ap
	X = W
N:
	bs = m.G1
	if bs|G == 0 {
		N = c
		O = d
		P = G
		Q = X
		goto c
	}
	e = G
	Y = X
f:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	j = e
	z = Y
g:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	H = c
	I = d
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	J = H
	K = I
	t = j
	L = z
d:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	N = J
	O = K
	P = t
	Q = L
c:
	bA = m.G1
	if bA|u == 0 {
		goto b
	}
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
b:
	m.StepsLeft = b
	return
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aA
	d = aG
	B = aB
	u = aC
	ac = aD
	ad = aE
	ae = aF
	goto i
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = p
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	m.StepsLeft = b
	return
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto k
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+232))
	R = ag
	S = base.B2i32(ag == 0)
	v = af
	goto m
n:
	if S == 0 {
		goto V
	}
W:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aj
	g = base.B2i32(aj == 0)
	goto o
V:
	ah = base.B2i32(d < 0)
	r = R
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d == aQ {
		goto Y
	}
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ai != 0 {
		r = ai
		goto X
	}
	goto W
Y:
	if d < 0 {
		j = r
		z = ah
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aR == aS {
		j = r
		z = ah
		goto g
	}
	goto Z
p:
	ak = aT
	goto q
r:
	aU = m.G1
	al = 0
	if base.B2i32(aU == al)|base.B2i32(f == al) != 0 {
		goto aa
	}
	T = w
ab:
	aX = m.G1
	if aX == 0 {
		G = T
		X = g
		goto N
	}
	am = T
	goto s
aa:
	m.StepsLeft = b - 1
	aV = Fn2303(m, w, 20)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		k = c
		l = d
		n = w
		o = g
		p = 0
		goto a
	}
	T = aV
	goto ab
t:
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	C = base.B2i32(aZ == 0)
	goto u
v:
	if C != 0 {
		ao = C
		W = g
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	D = a1
	goto w
x:
	m.StepsLeft = b - 1
	a3 = m.T0[D].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	an = 1
	a4 = m.G1
	if a4 == an {
		k = c
		l = d
		n = D
		o = g
		p = an
		goto a
	}
	s = a3
	goto y
z:
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(a6) <= 19 {
		goto ac
	}
ad:
	aq = *(*int64)(unsafe.Add(a, _consts[13]))
	if aq <= 0 {
		goto e
	}
	ar = base.I64_extend_i32_s(s)
	as = int64(*(*uint32)(unsafe.Add(a, _consts[14])))
	if aq-ar <= as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	x = a7
	goto A
ac:
	*(*int32)(unsafe.Add(a, _consts[12])) = 20
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	at = *(*int64)(unsafe.Add(a, _consts[17]))
	if at == 0 {
		goto e
	}
	if as < at-ar {
		goto e
	}
	N = c
	O = d
	P = s
	Q = g
	goto c
B:
	m.StepsLeft = b - 1
	a9 = m.T0[x].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		k = c
		l = d
		n = s
		o = x
		p = 2
		goto a
	}
	h = a9
	goto C
D:
	if h == 0 {
		N = c
		O = d
		P = h
		Q = x
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	E = bc
	goto E
F:
	m.StepsLeft = b - 1
	be = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = c
		l = d
		n = h
		o = E
		p = 3
		goto a
	}
	U = be
	goto G
H:
	bh = 28484856
	bi = *(*int32)(unsafe.Add(a, _consts[14]))
	V = bi + U
	*(*int32)(unsafe.Add(a, _consts[14])) = V
	bj = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(bj) < uint32(V) {
		goto af
	}
ag:
	bk = 28484892
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	y = bl + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = y
	bm = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(y) <= uint32(bm) {
		e = h
		Y = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	e = h
	Y = y
	goto f
af:
	*(*int32)(unsafe.Add(a, _consts[19])) = V
	goto ag
J:
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bo
	goto K
L:
	m.StepsLeft = b - 1
	bq = m.T0[F].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		k = c
		l = d
		n = F
		o = W
		p = 4
		goto a
	}
	ap = bq
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(v)+232))
	*(*int32)(unsafe.Add(a, uint32(v)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bu != 0 {
		J = c
		K = aa
		t = e
		L = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	J = c
	K = aa
	t = e
	L = Z
	goto d
P:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ab == 0 {
		J = c
		K = ab
		t = j
		L = z
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = bw
	I = ab
	goto Q
R:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		k = H
		l = I
		n = j
		o = z
		p = 5
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	goto b
U:
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = N
		l = O
		n = P
		o = Q
		p = 6
		goto a
	}
	goto b
	goto b
}
func Fn2492(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var h, l, ap, aq, ar, d, A, n, B, as, C, D, q, at, E, F int32
	var r, au, G, s, av, H, I, t, aw, J, K, u, ax, L, v, ay int32
	var N, O, P, w, az, Q, e, f, aA, aB, j, aC, x, o, R, y int32
	var S, c, z, T, U, V, W, X, Y, Z, aa, ab, aD, ac, i, ad int32
	var k, p, ae, af, ag, ah, ai, aj, ak, al, am, an, b, ao int64
	h = 0
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 45 {
		goto e
	}
	switch l - 43 {
	case 0:
		goto f
	default:
		x = l0
		o = l
		ae = k
	case 5:
		goto g
	}
h:
	if uint32((o-58)&255) < 246 {
		i = h
		goto c
	}
	if o&255 == 48 {
		goto i
	}
	c = x
	z = o
j:
	if 10 <= uint32((z-48)&255) {
		b = k
		goto a
	}
	af = base.I64_extend_i32_u(z) & 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((T-48)&255) {
		b = af
		goto a
	}
	ag = af*10 + base.I64_extend_i32_u(T)&15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((U-48)&255) {
		b = ag
		goto a
	}
	ah = ag*10 + base.I64_extend_i32_u(U)&15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((V-48)&255) {
		b = ah
		goto a
	}
	ai = ah*10 + base.I64_extend_i32_u(V)&15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((W-48)&255) {
		b = ai
		goto a
	}
	aj = ai*10 + base.I64_extend_i32_u(W)&15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((X-48)&255) {
		b = aj
		goto a
	}
	ak = aj*10 + base.I64_extend_i32_u(X)&15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((Y-48)&255) {
		b = ak
		goto a
	}
	al = ak*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((Z-48)&255) {
		b = al
		goto a
	}
	am = al*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((aa-48)&255) {
		b = am
		goto a
	}
	an = am*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ab-48)&255) {
		b = an
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aD-48)&255) < 10 {
		i = h
		goto c
	}
	b = an*10 + base.I64_extend_i32_u(ab)&15
a:
	if 2147483647 < b+ae {
		i = h
		goto c
	}
	if l == 45 {
		goto k
	}
	ao = b
l:
	ac = base.I32_wrap_i64(ao)
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	i = 1
c:
	m.StepsLeft = g
	return i
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = j
	o = aC
	ae = p
	goto h
e:
	j = l0 + 1
	p = -1
	goto d
f:
	j = l0 + 1
	p = k
	goto d
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap|32 != 120 {
		j = l0
		p = k
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[22]))))
	if ar&8 == 0 {
		j = l0
		p = k
		goto d
	}
	d = l0
n:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	A = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if n == 48 {
		d = A
		goto n
	}
	B = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))))
	if as&8 == B {
		e = B
		f = h
		goto b
	}
	C = 1
	D = (int32(uint32(base.I32_extend8_s(n<<(uint(C)%32)))>>7)&9 + n) & 15
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))))
	if at&8 == 0 {
		e = D
		f = C
		goto b
	}
	E = 4
	F = (int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15 | D<<(uint(E)%32)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[22]))))
	if au&8 == 0 {
		goto o
	}
	G = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | F<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
	if av&8 == 0 {
		e = G
		f = 3
		goto b
	}
	H = 4
	I = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | G<<(uint(H)%32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[22]))))
	if aw&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 7
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>(uint(J)%32))&9+t)&15 | I<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))))
	if ax&8 == 0 {
		goto p
	}
	L = (int32(uint32(base.I32_extend8_s(u<<1))>>7)&9+u)&15 | K<<4
	ad = 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	if ay&ad == 0 {
		e = L
		f = 6
		goto b
	}
	N = 7
	O = 9
	P = (int32(uint32(base.I32_extend8_s(v<<1))>>(uint(N)%32))&O+v)&15 | L<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[22]))))
	if az&8 == 0 {
		e = P
		f = N
		goto b
	}
	Q = P << 4
	if Q < 0 {
		i = h
		goto c
	}
	e = Q | (int32(uint32(base.I32_extend8_s(w<<1))>>7)&9+w)&15
	f = 8
b:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A+f+1))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[22]))))
	if aB&8 == 0 {
		ac = e
		goto m
	}
	i = h
	goto c
o:
	e = F
	f = 2
	goto b
p:
	e = K
	f = 5
	goto b
i:
	R = x
q:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	y = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S == 48 {
		R = y
		goto q
	}
	c = y
	z = S
	goto j
k:
	ao = 0 - b
	goto l
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, W, c, v, X, Y, Z, aa, ab, ac, ad, bj, bk, bl, bm, bn int32
	var bo, bp, n, bq, az, br, bs, w, bt, f, o, p, aA, x, aB, y int32
	var aC, bu, bv, aD, bw, i, ae, bx, af, ag, z, A, aE, ah, ai, aj int32
	var by, bz, k, bA, bB, bC, aF, bD, ak, bE, B, bF, aG, aH, al, bG int32
	var bH, aI, aJ, aK, bI, j, C, D, E, am, bJ, q, aL, bK, bL, bM int32
	var bN, bO, bP, aM, aN, l, an, aO, F, bQ, G, aP, aQ, aR, bR, aS int32
	var aT, H, h, ao, ap, aq, r, bS, aU, bT, bU, I, bV, bW, aV, bX int32
	var bY, aW, bZ, aX, aY, b0, b1, J, b2, b3, aZ, b4, ar, a0, a1, as int32
	var b5, at, au, av, aw, ax, b6, b7, b8, s, b9, ca, a2, cb, K, L int32
	var N, O, P, Q, R, S, T, cc, cd, ce, cf, cg, ch, e, ci, cj int32
	var ck int32
	var cl, ay, a3, t, cm, u, U, V int64
	g = 0
	a4 = m.G1
	if a4 == 2 {
		goto c
	}
	W = l0
	c = l1
	v = l2
	X = g
	Y = g
	Z = g
	aa = g
	ab = g
	ay = 0
	ac = g
	ad = g
d:
	bj = m.G1
	if bj == 2 {
		goto e
	}
	n = g
f:
	bq = m.G1
	az = 0
	if base.B2i32(bq == az)|base.B2i32(n == az) != 0 {
		goto g
	}
	w = X
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	a3 = ay
	f = ac
	o = ad
j:
	p = W
	aA = w
	x = Y
	aB = Z
	y = aa
	aC = ab
	t = a3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto l
	}
	i = aA
	ae = aB
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	u = t
o:
	z = p
	A = i
	aE = x
	ah = ae
	ai = y
	aj = aC
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto q
	}
	k = aE
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	ak = z
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	B = ak
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	j = A
	C = k
	D = ah
	E = ai
	am = aj
z:
	bJ = m.G1
	if bJ|E == 0 {
		goto A
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	bN = m.G1
	if bN != 0 {
		goto D
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aM = bO
	aN = bP
E:
	l = aM
	an = E
	aO = am
	F = aN
F:
	bQ = m.G1
	if bQ == 0 {
		goto G
	}
	aQ = D
	aR = aO
H:
	bR = m.G1
	if bR == 0 {
		goto I
	}
	aT = aQ
J:
	H = B
	h = F
	ao = l
	ap = aT
	aq = an
	r = aR
	U = u
b:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	at = h
	au = ao
	av = ap
	aw = aq
	ax = r
L:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	s = at
N:
	b9 = m.G1
	if b9 == 0 {
		goto O
	}
P:
	a2 = s
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 48
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = a9
	c = bi
	v = ba
	X = bb
	Y = bc
	Z = bd
	aa = be
	ab = bf
	ay = cl
	ac = bg
	ad = bh
	goto d
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 48
	m.StepsLeft = b
	return 0
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	n = bp
	goto f
g:
	m.StepsLeft = b - 1
	br = Fn2806(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		K = W
		L = X
		N = Y
		O = Z
		P = aa
		Q = ab
		V = ay
		R = ac
		S = ad
		T = 0
		goto a
	}
	w = br
	goto h
i:
	switch w {
	case 0:
	default:
		a2 = w
		goto Q
	case 16:
		goto S
	}
	a3 = 0
	f = c + 70
	o = c + 120
	goto j
S:
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	m.StepsLeft = b
	return 0
l:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+320))
	if bv == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(c)+116))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
		i = aD
		ae = bw
		goto m
	}
	m.StepsLeft = b
	return 0
n:
	if ae != 0 {
		cm = int64(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
		u = cm + t
		goto o
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ag != 0 {
		H = p
		h = i
		ao = x
		ap = ag
		aq = y
		r = af
		U = t
		goto b
	}
	H = p
	h = i
	ao = x
	ap = ag
	aq = y
	r = af
	U = base.I64_extend_i32_u(af)&65535 + t
	goto b
q:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	k = bz
	goto r
s:
	if k != 0 {
		B = z
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = u
	goto t
u:
	m.StepsLeft = b - 1
	bC = Fn2806(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bD = m.G1
	if bD == aF {
		K = z
		L = A
		N = k
		O = ah
		P = ai
		Q = aj
		V = u
		R = f
		S = o
		T = aF
		goto a
	}
	ak = bC
	goto v
w:
	m.StepsLeft = b
	return ak
y:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aG)
	aH = 1
	al = k - aH
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(al)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bH = bG & 249
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_extend8_s(k)<<(uint(aH)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(o+base.I32_extend8_s(al)<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(A)+72))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+28)))
	j = aK
	C = aI
	D = aJ
	E = base.B2i32(bI&32 == aG)
	am = al
	goto z
A:
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aL
	bK = *(*int32)(unsafe.Add(a, uint32(q)+128))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = bK - 1
	l = C
	an = aL
	aO = q
	F = D
	goto F
B:
	m.StepsLeft = b - 1
	Fn2340(m, j)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		K = B
		L = j
		N = C
		O = D
		P = E
		Q = am
		V = u
		R = f
		S = o
		T = 2
		goto a
	}
	goto C
D:
	aM = C
	aN = j
	goto E
G:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	aP = base.B2i32(uint32(G) <= uint32(l&65535))
	if uint32(G) <= uint32(l&65535) {
		z = B
		A = F
		aE = l
		ah = aP
		ai = an
		aj = G
		goto p
	}
	aQ = aP
	aR = G
	goto H
I:
	aS = l + 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	aT = aS
	goto J
K:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aU == r&65535 {
		goto T
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+64))
	aW = bY + aU<<1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = 8
	aY = *(*int32)(unsafe.Add(a, uint32(h)+56))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+26)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	J = aY + b0&(bZ<<(uint(aX)%32)|b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aZ = b2<<16 | b3<<24
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	ar = aZ | b4<<(uint(aX)%32)
	a0 = aZ
	a1 = aY
	as = J + 3
U:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = as
	au = ar
	av = b5 | ar
	aw = a0
	ax = a1
	goto L
T:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+56))
	I = bT + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	aV = bV<<16 | bW<<24
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+10)))
	ar = aV | bX<<8
	a0 = aV
	a1 = r
	as = I + 11
	goto U
M:
	m.StepsLeft = b - 1
	b7 = Fn2832(m, c, av)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = H
		L = at
		N = au
		O = av
		P = aw
		Q = ax
		V = U
		R = f
		S = o
		T = 3
		goto a
	}
	s = b7
	goto N
O:
	ca = base.B2i32(s == 0)
	if s == 0 {
		p = H
		aA = s
		x = au
		aB = ca
		y = aw
		aC = ax
		t = U
		goto k
	}
	goto P
R:
	m.StepsLeft = b
	return a2
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, h, W, z, A, at, au, av, aw int32
	var X, ax, ay, az, aA, aB, aC, aD, aE, b3, b4, b5, b6, b7, b8, b9 int32
	var Y, ca, cb, aF, Z, g, cc, aa, cd, aG, aH, ce, aI, aJ, aK, aL int32
	var aM, aN, ab, B, C, D, ac, n, aO, aP, f, s, j, t, E, F int32
	var cf, cg, aQ, k, G, ch, ci, aR, aS, cj, ck, H, ad, i, o, cl int32
	var p, q, I, cm, aT, cn, aU, aV, aW, u, aX, co, aY, aZ, a0, a1 int32
	var v, w, J, a2, a3, cp, cq, a4, K, x, cr, a5, cs, ct, ae, cu int32
	var a6, a7, a8, af, a9, ba, bb, cv, bc, ag, ah, y, ai, aj, cw, bd int32
	var be, cx, bf, bg, bh, ak, al, am, an, ao, cy, bi, ap, L, r, N int32
	var l, O, P, Q, cz, R, bj, bk, bl, cA, cB, bm, bn, bo, bp, S int32
	var T, aq, bq, cC, cD, br, U, V, cE, cF, bs, cG, bt, cH, bu, bv int32
	var cI, ar, cJ, bw, as, cK, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var cL, cM, cN, cO, cP, cQ, d, cR, cS, cT int32
	e = 0
	bH = m.G1
	if bH == 2 {
		goto g
	}
	h = l0
	W = l1
	z = l2
	A = l3
	at = e
	au = e
	av = e
	aw = e
	X = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	Y = e
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	Z = at
	g = aw
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	aK = z
	aL = Z
	aM = au
	aN = X
	ab = aA
	B = aB
	C = aC
	D = aD
	ac = aE
n:
	n = W
	aO = aK
	aP = aL
	f = aM
	s = av
	j = aN
	t = ax
	E = ay
	F = az
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto p
	}
	k = aO
	G = aP
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	H = k
	ad = G
	i = E
	o = F
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	aY = H
	aZ = ad
	a0 = s
	a1 = t
u:
	v = aY
	w = aZ
	J = f
	a2 = a0
	a3 = a1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp == 0 {
		goto w
	}
	K = a2
	x = a3
x:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(Y == a5) != 0 {
		goto y
	}
	ae = K
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	a9 = v
	ba = w
	bb = J
B:
	cv = m.G1
	if cv != 0 {
		goto C
	}
	bc = 0
D:
	ag = a9
	ah = ba
	y = bc
	ai = ae
	aj = x
a:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	bf = ag
	bg = ah
	bh = y
F:
	ak = bf
	al = bg
	am = bh
	an = ai
	ao = aj
b:
	cy = m.G1
	if cy != 0 {
		goto G
	}
	bi = j + 1
H:
	ap = ak
	L = al
	r = am
	N = an
	l = bi
	O = ao
	P = i
	Q = o
c:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	bk = n
	bl = ap
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	bm = bk
	bn = bl
	bo = L
L:
	bp = bm
	S = bn
	T = bo
	aq = r
	bq = N
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto N
	}
	U = bp
	V = bq
O:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(Y == 1) != 0 {
		goto P
	}
	bt = U
Q:
	cH = m.G1
	if cH == 0 {
		goto R
	}
S:
	cI = m.G1
	if cI == 0 {
		as = l
		goto d
	}
	ar = l
e:
	cJ = m.G1
	if cJ != 0 {
		goto T
	}
	bw = 0
U:
	as = bw
d:
	cK = m.G1
	if cK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 68
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bM
	W = b2
	z = bN
	A = bO
	at = bP
	au = bQ
	av = bS
	aw = bR
	X = bT
	ax = bU
	ay = bV
	az = bW
	aA = bX
	aB = bY
	aC = bZ
	aD = b0
	aE = b1
	goto h
f:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bG
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 68
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	Y = b9
	goto j
k:
	cb = m.G0
	aF = cb - 96
	m.G0 = aF
	Z = base.B2i32(z <= 0)
	g = aF
	goto l
m:
	if Z != 0 {
		ar = X
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+56))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	aI = aH + (aa + ce)
	aJ = 0
	aK = aI
	aL = aH
	aM = aJ
	aN = aJ
	ab = aa
	B = W + z
	C = aG
	D = aa + aG
	ac = aI + 8
	goto n
p:
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+n<<2)))
	k = aQ
	G = base.B2i32(uint32(aQ) < uint32(ac))
	goto q
r:
	if G != 0 {
		ap = k
		L = G
		r = f
		N = s
		l = j
		O = t
		P = E
		Q = F
		goto c
	}
	ci = base.B2i32(uint32(D) <= uint32(k))
	if uint32(D) <= uint32(k) {
		ap = k
		L = ci
		r = f
		N = s
		l = j
		O = t
		P = E
		Q = F
		goto c
	}
	aR = (k - ab) & 65535
	aS = n << 1
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aS+cj))))
	H = base.B2i32(f <= 0)
	ad = aS
	i = aR + ck
	o = aR
	goto s
t:
	if H != 0 {
		ag = H
		ah = ad
		y = f
		ai = s
		aj = t
		goto a
	}
	p = g + 48
	q = g
	I = f
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = base.B2i32(i != cm)
	if aT == 0 {
		goto X
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = base.B2i32(o == cn)
	if aU == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	ak = p
	al = q
	am = f
	an = I
	ao = aU
	goto b
Z:
	co = base.B2i32(f < 10)
	if f < 10 {
		ag = co
		ah = aW
		y = f
		ai = u
		aj = aX
		goto a
	}
	aY = g + 48
	aZ = g
	a0 = u
	a1 = aX
	goto u
X:
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	ak = p
	al = q
	am = f
	an = I
	ao = aT
	goto b
Y:
	aV = 4
	aW = q + aV
	u = I - 1
	aX = base.B2i32(u == 0)
	if u == 0 {
		goto Z
	}
	p = p + aV
	q = aW
	I = u
	goto W
w:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	K = a4
	x = cq - a4
	goto x
y:
	m.StepsLeft = b - 1
	cs = Fn2876(m, h, K, x)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		bx = n
		by = v
		bz = w
		bA = J
		bB = K
		bC = j
		bD = x
		bE = i
		bF = o
		bG = 0
		goto f
	}
	ae = cs
	goto z
A:
	a6 = 4
	a7 = w + a6
	a8 = v + a6
	af = J - 1
	if af != 0 {
		v = a8
		w = a7
		J = af
		a2 = ae
		a3 = x
		goto v
	}
	a9 = a8
	ba = a7
	bb = af
	goto B
C:
	bc = bb
	goto D
E:
	bd = y << 2
	*(*int32)(unsafe.Add(a, uint32(g+bd))) = i
	be = g + 48
	*(*int32)(unsafe.Add(a, uint32(be+bd))) = o
	cx = base.B2i32(uint32(C) < uint32(i))
	if uint32(C) < uint32(i) {
		ar = j
		goto e
	}
	bf = cx
	bg = be
	bh = y + 1
	goto F
G:
	bi = j
	goto H
I:
	R = n + 1
	bj = base.B2i32(R < B)
	if R < B {
		n = R
		aO = bj
		aP = L
		f = r
		s = N
		j = l
		t = O
		E = P
		F = Q
		goto o
	}
	bk = R
	bl = bj
	goto J
K:
	cB = base.B2i32(r <= 0)
	if r <= 0 {
		as = l
		goto d
	}
	bm = cB
	bn = g + 48
	bo = g
	goto L
N:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	U = cD - br
	V = br
	goto O
P:
	m.StepsLeft = b - 1
	cF = Fn2876(m, h, V, U)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cG = m.G1
	if cG == bs {
		bx = U
		by = S
		bz = T
		bA = aq
		bB = V
		bC = l
		bD = O
		bE = P
		bF = Q
		bG = bs
		goto f
	}
	bt = cF
	goto Q
R:
	bu = 4
	bv = aq - 1
	if bv != 0 {
		bp = bt
		S = S + bu
		T = T + bu
		aq = bv
		bq = V
		goto M
	}
	goto S
T:
	bw = ar
	goto U
V:
	m.G0 = g + 96
	m.StepsLeft = b
	return as
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, d, l, ak int32
	var Q, al, am, aY, aZ, a0, a1, a2, a3, a4, n, a5, h, R, a6, S int32
	var a7, an, i, T, o, a8, ao, a9, ba, c, bb, U, V, bc, ap, p int32
	var v, q, aq, ar, bd, as, at, au, be, av, aw, ax, W, ay, j, w int32
	var bf, bg, f, az, X, aA, Y, Z, r, aB, bh, bi, aC, aD, x, aa int32
	var y, bj, bk, ab, aE, z, A, B, bl, s, ac, ad, bm, bn, bo, bp int32
	var bq, aF, aG, ae, C, af, ag, br, aH, bs, bt, t, u, D, E, bu int32
	var bv, F, bw, bx, G, by, bz, bA, ah, bB, bC, bD, bE, bF, aI, aJ int32
	var aK, aL, bG, bH, ai, bI, bJ, H, bK, I, J, K, L, N, O, P int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, bT int32
	var bU, aM, aj int64
	_, _ = bC, bE
	k = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l0
	l = l1
	ak = k
	Q = k
	al = k
	am = k
	aM = 0
j:
	aY = m.G1
	if aY == 2 {
		goto k
	}
	n = k
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	h = ak
	R = al
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	i = l
	T = R
	o = am
	aj = aM
p:
	a8 = m.G1
	ao = 0
	if base.B2i32(a8 == ao)|base.B2i32(n == ao) != 0 {
		goto q
	}
	c = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	W = i
	ay = h
	j = T
	w = o
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	ae = W
	C = ay
	af = j
	ag = w
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	t = ae
	u = C
	D = af
	E = ag
d:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	F = d
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	G = F
C:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ah = t
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	aJ = G
G:
	aK = aJ
	aL = ah
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	ai = aK
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	H = u
b:
	bK = m.G1
	if bK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aS
	l = aX
	ak = aT
	Q = aU
	al = aV
	am = aW
	aM = bU
	goto j
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return 0
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto l
m:
	h = -1
	R = base.B2i32(l == 0)
	goto n
o:
	if R != 0 {
		H = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = base.B2i32(S == 0)
	if S == 0 {
		H = h
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = an
	T = a7
	o = S
	aj = base.I64_extend_i32_u(an) + 1
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn2303(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = d
		J = i
		K = h
		L = Q
		N = T
		O = o
		P = 0
		goto a
	}
	c = a9
	goto r
s:
	if c == 0 {
		H = h
		goto b
	}
	if i != 0 {
		goto N
	}
O:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[22]))))
	ap = base.B2i32(U <= bc)
	if ap == U {
		goto P
	}
	av = ap
	aw = o
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = base.B2i32(0 < ax)
	ay = av
	j = ax - 1
	w = aw
	goto t
N:
	base.MemoryCopy(m, c, o, i)
	goto O
P:
	if V == 91 {
		goto R
	}
	p = V
S:
	v = 1
	q = c
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	if aq == p {
		goto U
	}
	as = v
	at = aq
V:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(at)
	au = 1
	v = as + au
	q = q + au
	goto T
R:
	p = 93
	goto S
W:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(be)
	av = q
	aw = p
	goto Q
U:
	ar = v + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	if p != bd {
		goto W
	}
	as = ar
	at = p
	goto V
u:
	if W == 0 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = j
	az = w
	X = bg + j<<4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if aA == 0 {
		aD = az
		goto e
	}
	Y = aA
	Z = c
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if r == aB {
		goto aa
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[23]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[23]))))
	if bh != bi {
		aD = r
		goto e
	}
ab:
	aC = 1
	Y = Y + aC
	Z = Z + aC
	goto Z
f:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bm) <= uint32(c) {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bn) <= uint32(c) {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(c) < uint32(bp) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
	m.StepsLeft = b
	return s
X:
	s = j
	ac = j
	ad = w
	goto f
ad:
	bl = base.B2i32(d == 0)
	if d == 0 {
		t = bl
		u = z
		D = A
		E = B
		goto d
	}
	s = z
	ac = A
	ad = B
	goto f
c:
	goto ad
e:
	if f != 0 {
		ab = aD
		goto h
	}
	x = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[24]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c))))
	if aa == y {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[23]))))
	if bj != bk {
		ab = y
		goto h
	}
ag:
	x = x + 1
	goto ae
aa:
	if r != 0 {
		goto ab
	}
	z = f
	A = f
	B = r
	goto c
h:
	aE = f - 1
	if 0 < f {
		f = aE
		az = ab
		X = X - 16
		goto Y
	}
	z = -1
	A = aE
	B = ab
	goto c
af:
	if aa != 0 {
		goto ag
	}
	z = 0
	A = f
	B = y
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		t = aG
		u = s
		D = ac
		E = ad
		goto d
	}
	ae = aG
	C = s
	af = ac
	ag = ad
	goto v
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return s
w:
	m.StepsLeft = b - 1
	Fn2275(m, d, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bs = m.G1
	if bs == aH {
		I = d
		J = ae
		K = C
		L = c
		N = af
		O = ag
		P = aH
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return C
z:
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	F = base.B2i32(bv == 0)
	goto A
B:
	if F != 0 {
		aK = F
		aL = t
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	G = bx
	goto C
D:
	m.StepsLeft = b - 1
	bz = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		I = G
		J = t
		K = u
		L = c
		N = D
		O = E
		P = 2
		goto a
	}
	ah = bz
	goto E
F:
	bC = 28484856
	bD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bD - ah
	bE = 28484892
	bF = *(*int32)(unsafe.Add(a, _consts[20]))
	aI = bF - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = aI
	aJ = aI
	goto G
I:
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = bH
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		I = ai
		J = aL
		K = u
		L = c
		N = D
		O = E
		P = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return H
}
func Fn3228(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, e, Q, R, S, T, U, V, W, X, Y, Z, aa, aY int32
	var aZ, a0, a1, a2, a3, a4, s, a5, E, a6, a7, a8, ab, d, ac, t int32
	var F, ad, ae, af, ag, k, ah, ai, aj, a9, ba, bb, ak, al, bc, am int32
	var an, bd, ao, G, be, u, v, i, l, w, o, p, bf, ap, bg, aq int32
	var bh, bi, H, bj, x, bk, ar, n, as, at, au, y, bl, bm, bn, bo int32
	var z, A, bp, av, bq, br, bs, aw, B, C, bt, ax, bu, bv, bw, ay int32
	var bx, by, az, I, bz, aA, bA, b, q, aB, bB, bC, bD, bE, aC, D int32
	var aD, bF, bG, r, bH, aE, aF, J, K, aG, L, N, O, P, bI, bJ int32
	var bK, bL, bM, bN, h, bO, bP, bQ int32
	var j int64
	f = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	e = l0
	Q = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	s = f
g:
	a5 = m.G1
	if a5 == 0 {
		goto h
	}
	ab = Q
	d = S
	ac = V
	t = X
	F = aa
i:
	ad = ab
	ae = R
	af = T
	ag = U
	k = ac
	ah = W
	ai = Y
	aj = Z
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	u = ad
	v = ae
	i = af
	l = ag
	w = ah
	o = ai
	p = aj
l:
	bf = m.G1
	if p != 0 {
		goto m
	}
	ap = 1
n:
	if ap != 0 {
		goto o
	}
	x = u
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	as = x
	at = p
r:
	au = as
	y = at
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	z = au
	A = v
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	B = z
	C = A
y:
	bt = m.G1
	if B != 0 {
		goto z
	}
	ax = 1
A:
	if ax != 0 {
		goto B
	}
	I = C
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
a:
	m.StepsLeft = c
	return
d:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 48
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aM
	Q = aX
	R = aN
	S = aO
	T = aP
	U = aQ
	V = aR
	W = aS
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto e
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = P
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 48
	m.StepsLeft = c
	return
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	s = a4
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a6 = base.B2i32(E == 0)
	if E == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = a6
	d = a8
	ac = E
	t = e + 132
	F = a7
	goto i
k:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if al == 0 {
		goto E
	}
	an = al - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(an)
	bd = *(*int32)(unsafe.Add(a, uint32(t+an&255<<2)))
	ao = bd
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)+108))
	be = *(*int32)(unsafe.Add(a, uint32(d)+112))
	u = G
	v = ba<<4 + bb
	i = ao
	l = ak
	w = ak + 2
	o = G + 7
	p = base.B2i32(G < be)
	goto l
E:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+48))
	am = bc + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = am
	ao = am
	goto F
m:
	ap = bf
	goto n
o:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(s == aq) != 0 {
		goto G
	}
	H = u
H:
	bj = m.G1
	if bj == 0 {
		au = H
		y = p
		goto s
	}
	x = H
	goto p
G:
	m.StepsLeft = c - 1
	bh = Fn2518(m, d, 56, w, o, l)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		L = u
		N = v
		O = p
		P = 0
		goto b
	}
	H = bh
	goto H
q:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = x + 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+104))
	n = ar + x*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = 56
	as = n
	at = ar
	goto r
t:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	z = bo
	A = bn
	goto u
v:
	m.StepsLeft = c - 1
	Fn3082(m, e, 0, z, A, 114)
	a = m.M
	c = m.StepsLeft
	av = 1
	bq = m.G1
	if bq == av {
		L = z
		N = A
		O = y
		P = av
		goto b
	}
	goto w
x:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	B = base.B2i32(aw+5 <= bs)
	C = aw
	goto y
z:
	ax = bt
	goto A
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(s == 2) != 0 {
		goto I
	}
	ay = B
J:
	bx = m.G1
	if bx != 0 {
		goto K
	}
	if ay != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+108))
	az = by
L:
	I = az
	goto C
I:
	m.StepsLeft = c - 1
	bv = Fn2505(m, d)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		L = B
		N = C
		O = y
		P = 2
		goto b
	}
	ay = bv
	goto J
K:
	az = C
	goto L
D:
	aA = I * 20
	bA = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b = aA + bA
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 420906795008
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = j
	aB = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I + aB
	bB = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	bC = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bC)
	bD = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE + 5
	aC = 1
	D = l + aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	aD = l - aC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	bF = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(bF)
	bG = base.B2i32(i == q)
	if i == q {
		J = bG
		K = D
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	bH = base.B2i32(7 < uint32(r))
	if 7 < uint32(r) {
		J = r
		K = bH
		goto c
	}
	aE = r + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aE)
	aF = t + r<<2
	*(*int32)(unsafe.Add(a, uint32(aF))) = i
	J = aF
	K = aE
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG != 0 {
		ad = J
		ae = K
		af = i
		ag = aD
		k = aG
		ah = aA
		ai = o
		aj = y
		goto j
	}
	goto a
	goto a
}
func Fn3399(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, s, N, y, h, n, O, aB, P, aC, Q, z, R, aD, S int32
	var aE, c, T, t, U, A, i, o, V, aF, W, aG, X, B, Y, aH int32
	var Z, aI, d, aa, C, ab, aJ, ac, e, ad, u, aK, D, aL, aM, aN int32
	var E, ae, af, ag, ah, p, ai, aO, aP, aQ, aj, aR, aS, aT, ak, v int32
	var al, am, aU, aV, an, aW, w, ao, ap, aq, j int32
	var x, ar, as, F, aX, k, at, q, au, av, G, aY, l, aw, H, ax int64
	var r, f, I, ay, aZ, J, az, a0, g, aA int64
	K = 0
	x = 0
	L = l0 + 496
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == K {
		q = x
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N <= 0 {
		q = x
		goto d
	}
	y = K
	h = N
	ar = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(s+8+y<<4)))
	if n == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aB != 168 {
		goto e
	}
	if O&32 != 0 {
		goto e
	}
	as = 1
	P = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	if P == aC {
		k = as
		c = h
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if Q < 2 {
		goto l
	}
	z = l0 + 508
	F = as
	R = Q - 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if P == aD {
		goto n
	}
	S = R - 1
	if S != 0 {
		z = z + 4
		F = F + 1
		R = S
		goto m
	}
	k = 0
	c = h
a:
	at = k | ar
	T = y + 1
	if T < c {
		y = T
		h = c
		ar = at
		goto j
	}
	q = at
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		H = q
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U <= 0 {
		H = q
		goto f
	}
	A = 0
	i = U
	au = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(t+8+A<<4)))
	if o == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF != 168 {
		goto g
	}
	if V&32 != 0 {
		goto g
	}
	av = 1
	W = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	if W == aG {
		l = av
		d = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if X < 2 {
		goto q
	}
	B = l0 + 508
	G = av
	Y = X - 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if W == aH {
		goto s
	}
	Z = Y - 1
	if Z != 0 {
		B = B + 4
		G = G + 1
		Y = Z
		goto r
	}
	l = 0
	d = i
b:
	aw = l | au
	aa = A + 1
	if aa < d {
		A = aa
		i = d
		au = aw
		goto o
	}
	H = aw | q
f:
	ax = -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if 2 <= uint32(C) {
		goto t
	}
	aA = ax
u:
	m.StepsLeft = b
	return aA
k:
	k = 0
	c = h
	goto a
e:
	if O&8454144 != 0 {
		k = 0
		c = h
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn3431(m, L, n)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	k = aX
	c = aE
	goto a
l:
	k = 0
	c = h
	goto a
n:
	k = int64(1) << (uint(F) % 64)
	c = h
	goto a
p:
	l = 0
	d = i
	goto b
g:
	if V&8454144 != 0 {
		l = 0
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	aY = Fn3431(m, L, o)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	l = aY
	d = aI
	goto b
q:
	l = 0
	d = i
	goto b
s:
	l = int64(1) << (uint(G) % 64)
	d = i
	goto b
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+20)))
	ac = l0 + 760
	r = base.I64_extend_i32_u(C)
	e = C
	f = ax
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = r - 1
	ad = ac + base.I32_wrap_i64(I)*104
	u = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	D = ab + 8 + aK*48
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if aL&24 != 8 {
		j = e
		g = f
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if aM&1 == 0 {
		goto w
	}
x:
	ay = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if ay&H != 0 {
		j = e
		g = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	af = E + ae*48
	ag = 0
	ah = base.B2i32(ae <= ag)
	if ah == ag {
		goto y
	}
z:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = (int64(uint64(J)>>1)^J)&(int64(-1)<<(uint(I)%64)) ^ J
	az = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if ah == 0 {
		goto A
	}
	w = e
B:
	if r == base.I64_extend_i32_u(w)&255 {
		goto h
	}
	ao = base.I32_wrap_i64(r)
	ap = (w&255 - ao) * 104
	if ap == 0 {
		goto h
	}
	base.MemoryCopy(m, ad, ac+ao*104, ap)
h:
	aq = w - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(aq)
	j = aq
	g = (az ^ -1) & f
c:
	if 2 < r {
		r = I
		e = j
		f = g
		goto v
	}
	aA = g
	goto u
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+41)))
	if aN&16 == 0 {
		j = e
		g = f
		goto c
	}
	goto x
y:
	p = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(p+40)))
	if aZ&ay != 0 {
		goto D
	}
E:
	if aJ&64 == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if aR&2 == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aS == aT {
		j = e
		g = f
		goto c
	}
i:
	ak = p + 48
	if uint32(ak) < uint32(af) {
		p = ak
		goto C
	}
	goto z
D:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if aO&1 == 0 {
		j = e
		g = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aP != aQ {
		j = e
		g = f
		goto c
	}
	goto E
A:
	v = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = v + 40
	a0 = *(*int64)(unsafe.Add(a, uint32(al)))
	if a0&az != 0 {
		goto G
	}
H:
	an = v + 48
	if uint32(an) < uint32(af) {
		v = an
		goto F
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	w = aW
	goto B
G:
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	am = v + 10
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	aV = aU | 4
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(aV)
	goto H
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bT, bU, bV, bW, bX, n, bY, bZ, b0, b1, b2, b3, f, aU, c int32
	var aV, az, g, b4, b5, b6, b7, b8, b9, ca, r, cb, aW, cc, ai, aj int32
	var cd, aX, ce, aY, aA, cf, cg, ch, ci, cj, ak, ck, cl, cm, cn, al int32
	var s, aZ, a0, co, cp, cq, cr, cs, ct, cu, aB, cv, cw, am, d, cx int32
	var cy, an, cz, a1, cA, a2, cB, cC, cD, cE, cF, a3, aC, cG, cH, S int32
	var cI, a4, cJ, cK, a5, cL, a6, cM, cN, a7, cO, a8, a9, aD, cP, cQ int32
	var cR, cS, ba, bb, bc, cT, cU, cV, cW, cX, cY, ao, cZ, c0, c1, ap int32
	var c2, aE, c3, aF, c4, c5, bd, j, c6, aG, c7, be, T, U, c8, c9 int32
	var bf, da, db, dc, bg, aH, dd, de, aq, df, h, k, aI, dg, dh, bh int32
	var V, di, dj, dk, dl, bi, bj, t, C, W, dm, dn, do, dp, bk, bl int32
	var bm, aJ, dq, aK, dr, aL, bn, ar, X, Y, ds, bo, bp, bq, as, at int32
	var dt, du, Z, dv, dw, dx, aa, dy, dz, br, dA, dB, dC, dD, dE, bs int32
	var dF, dG, D, aM, dH, dI, dJ, dK, dL, dM, dN, aN, dO, dP, bt, dQ int32
	var ab, bu, bv, dR, bw, dS, dT, dU, dV, dW, aO, dX, bx, dY, i, aP int32
	var dZ, d0, d1, d2, by, d3, bz, aQ, d4, bA, d5, d6, bB, bC, ac, d7 int32
	var bD, bE, bF, bG, d8, d9, ea, eb, ec, ed, bH, ee, ef, eg, eh, ei int32
	var u, v, w, x, ej, ek, aR, el, bI, em, en, E, F, G, H, I int32
	var J, K, eo, ep, eq, er, es, et, o, eu, ev, ew int32
	var bJ, ex, ey, l, e, L, ez, eA, bK, p, au, bL, N, ad, ae, af float64
	var av, aw, y, z, O, P float64
	var eB, aS, bM, ax, bN, q, eC, eD, bO, Q, aT, bP, bQ, ay, bR, A int64
	var ag, eE, bS, B, R int64
	_, _ = dl, em
	ah = 0
	bJ = float64(0)
	bT = m.G1
	if bT == 2 {
		goto m
	}
	f = l0
	aU = l1
	c = l2
	l = bJ
	aS = 0
	aV = ah
	az = ah
	g = ah
	e = bJ
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	r = ah
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	ai = aU
	aj = aV
r:
	cd = m.G1
	if ai != 0 {
		goto s
	}
	aX = 1
t:
	if aX != 0 {
		goto u
	}
	aF = aj
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	bd = aF
x:
	j = bd
y:
	c6 = m.G1
	if c6 != 0 {
		goto z
	}
	aG = base.B2i32(j == 0)
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	T = aG
	ax = aS
	U = az
C:
	c8 = m.G1
	if c8|U == 0 {
		goto D
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	db = m.G1
	if db != 0 {
		goto G
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	bg = dc & 63
H:
	q = ax
	aH = bg
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	aq = aH
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	t = aq
	C = U
	W = g
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
O:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	bK = l
Q:
	Q = q
	p = bK
g:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	aJ = t
	au = p
	aT = Q
h:
	dq = m.G1
	if dq != 0 {
		goto S
	}
	bP = base.I64_trunc_sat_f64_s(au)
	bQ = bP
	bL = base.F64_convert_i64_s(bP)
T:
	aK = aJ
	N = au
	ay = bQ
	ad = bL
i:
	dr = m.G1
	if dr != 0 {
		goto U
	}
	aL = base.F64_ne(N, ad)
	if aL != 0 {
		u = aL
		v = c
		y = N
		B = ay
		w = C
		x = W
		z = ad
		goto a
	}
	bn = aL
	bR = base.I64_trunc_sat_f64_s(N)
V:
	ar = bn
	ae = N
	X = C
	Y = W
	af = ad
	A = bR
f:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	bp = ar
X:
	bq = bp
	av = ae
	ag = A
	as = X
	at = Y
	aw = af
Y:
	dt = m.G1
	if dt == 0 {
		goto Z
	}
	Z = bq
aa:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(r == 3) != 0 {
		goto ab
	}
	aa = c
ac:
	dy = m.G1
	if dy == 0 {
		goto ad
	}
ae:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	u = Z
	v = aa
	y = av
	B = ag
	w = as
	x = at
	z = aw
a:
	ej = m.G1
	if ej == 0 {
		goto ai
	}
	aR = f
aj:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(r == 5) != 0 {
		goto ak
	}
d:
	m.StepsLeft = b
	return
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*float64)(unsafe.Add(a, uint32(n)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(n)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ey = *(*float64)(unsafe.Add(a, uint32(n)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bY
	aU = b3
	c = bZ
	l = ex
	aS = eB
	aV = b0
	az = b1
	g = b2
	e = ey
	goto n
b:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = K
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = J
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = P
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 48
	m.StepsLeft = b
	return
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	r = ca
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(aW)+16)))
	ai = base.B2i32(cc < 0)
	aj = aW
	goto r
s:
	aX = cd
	goto t
u:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(r == aY) != 0 {
		goto al
	}
	aE = aj
am:
	c3 = m.G1
	if c3 == 0 {
		j = aE
		goto y
	}
	aF = aE
	goto v
al:
	aA = 0
	cf = m.G1
	if cf == 2 {
		goto an
	}
	al = f
	s = 16
	aZ = aA
	a0 = aA
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	aB = aA
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	am = aZ
	d = a0
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	an = al
au:
	cz = m.G1
	if an != 0 {
		goto av
	}
	a1 = 1
aw:
	if a1 != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
j:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
	aC = an
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	S = am
aD:
	cI = m.G1
	if S != 0 {
		goto aE
	}
	a4 = 1
aF:
	if a4 != 0 {
		goto aG
	}
	a7 = S
aH:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	a9 = a7
aJ:
	aD = a9
aK:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		E = f
		F = ai
		G = c
		O = l
		R = aS
		H = aj
		I = az
		J = g
		P = e
		K = 0
		goto b
	}
	aE = ap
	goto am
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ck
	s = cl
	aZ = cn
	a0 = cm
	goto ao
k:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bc
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	ap = 0
	goto e
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aB = cu
	goto aq
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(0 < s)
	d = cw
	goto as
at:
	if am != 0 {
		aC = al
		goto aB
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	an = base.B2i32(cy&144 == 0)
	goto au
av:
	a1 = cz
	goto aw
ax:
	cA = m.G1
	a2 = 0
	if base.B2i32(cA == a2)|base.B2i32(aB == a2) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto j
	}
	goto ay
aM:
	m.StepsLeft = b - 1
	Fn2352(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ba = an
		bb = am
		bc = 0
		goto k
	}
	goto aN
az:
	cE = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cE)
	goto j
aA:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	ap = a3
	goto e
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = base.B2i32(s <= cH)
	goto aD
aE:
	a4 = cI
	goto aF
aG:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(aB == 1) != 0 {
		goto aO
	}
	a6 = S
aP:
	cM = m.G1
	if cM == 0 {
		goto aQ
	}
	a7 = a6
	goto aH
aO:
	m.StepsLeft = b - 1
	cK = Fn2348(m, d, s, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cL = m.G1
	if cL == a5 {
		ba = aC
		bb = S
		bc = a5
		goto k
	}
	a6 = cK
	goto aP
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = cN
	goto aK
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	a9 = a8
	goto aJ
aL:
	cQ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if aD == 0 {
		goto aR
	}
	if s != 0 {
		goto aS
	}
aT:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cS
	goto e
aR:
	ap = 0
	goto e
aS:
	base.MemoryFill(m, aD, int32(0), s)
	goto aT
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bd = c5
	goto x
z:
	aG = ai
	goto A
B:
	if aG != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(be)+16)))
	T = be
	ax = bM
	U = base.B2i32(int64(1)<<(uint(bM)%64)&1125899907104772 != 0)
	goto C
D:
	bN = ax & 63
	q = bN
	aH = base.I32_wrap_i64(bN)
	goto I
E:
	m.StepsLeft = b - 1
	Fn2494(m, T, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	da = m.G1
	if da == bf {
		E = f
		F = T
		G = c
		O = l
		R = ax
		H = j
		I = U
		J = g
		P = e
		K = bf
		goto b
	}
	goto F
G:
	bg = T
	goto H
J:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[26]))))
	aq = de - 1
	goto K
L:
	switch aq {
	case 0:
		goto aU
	case 1:
	default:
		u = aq
		v = c
		y = l
		B = q
		w = U
		x = g
		z = e
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+16)))
	t = bi
	C = bj
	W = base.B2i32(bj&8 == 0)
	goto M
aU:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if k&36 != 0 {
		goto aV
	}
	if k&8 != 0 {
		goto aW
	}
	if k&18 == 0 {
		u = h
		v = c
		y = l
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg == 0 {
		u = h
		v = c
		y = l
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	dh = m.G0
	bh = 16
	V = dh - bh
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	dl = Fn2496(m, di, V+8, dj, dk)
	a = m.M
	b = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + bh
	ar = h
	ae = l
	X = k
	Y = g
	af = e
	A = eD
	goto f
aV:
	eC = *(*int64)(unsafe.Add(a, uint32(h)))
	ar = h
	ae = l
	X = k
	Y = g
	af = e
	A = eC
	goto f
aW:
	L = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		u = h
		v = c
		y = L
		B = q
		w = k
		x = g
		z = e
		goto a
	}
	aI = base.F64_gt(L, float64(9.223372036854775e+18))
	if aI != 0 {
		bq = aI
		av = L
		ag = 9223372036854775807
		as = k
		at = g
		aw = e
		goto Y
	}
	ar = aI
	ae = L
	X = k
	Y = g
	af = e
	A = base.I64_trunc_sat_f64_s(L)
	goto f
N:
	if W == 0 {
		goto aX
	}
	if C&36 != 0 {
		goto aY
	}
	if C&18 == 0 {
		goto aZ
	}
	goto O
aX:
	ez = *(*float64)(unsafe.Add(a, uint32(t)))
	Q = q
	p = ez
	goto g
aY:
	bO = *(*int64)(unsafe.Add(a, uint32(t)))
	Q = bO
	p = base.F64_convert_i64_s(bO)
	goto g
aZ:
	aJ = t
	au = float64(0)
	aT = q
	goto h
P:
	m.StepsLeft = b - 1
	eA = Fn2295(m, t)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		E = f
		F = t
		G = c
		O = l
		R = q
		H = j
		I = C
		J = W
		P = e
		K = 2
		goto b
	}
	bK = eA
	goto Q
R:
	bk = 0
	bl = base.B2i32(base.F64_lt(p, float64(-9.223372036854775e+18)) == bk)
	if bl == bk {
		aK = bl
		N = p
		ay = Q
		ad = float64(-9.223372036854776e+18)
		goto i
	}
	bm = base.B2i32(base.F64_gt(p, float64(9.223372036854775e+18)) == 0)
	if base.F64_gt(p, float64(9.223372036854775e+18)) == 0 {
		aJ = bm
		au = p
		aT = Q
		goto h
	}
	aK = bm
	N = p
	ay = Q
	ad = float64(9.223372036854776e+18)
	goto i
S:
	bQ = aT
	bL = e
	goto T
U:
	bn = aK
	bR = ay
	goto V
W:
	bo = base.B2i32(A <= 0)
	if A <= 0 {
		u = bo
		v = c
		y = ae
		B = A
		w = X
		x = Y
		z = af
		goto a
	}
	bp = bo
	goto X
Z:
	eE = *(*int64)(unsafe.Add(a, uint32(j)))
	bS = eE + 1
	*(*int64)(unsafe.Add(a, uint32(j))) = bS
	if ag != bS {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = du
	goto aa
ab:
	m.StepsLeft = b - 1
	dw = Fn2432(m, Z)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		E = f
		F = Z
		G = c
		O = av
		R = ag
		H = j
		I = as
		J = at
		P = aw
		K = 3
		goto b
	}
	aa = dw
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	if aa != 0 {
		goto d
	}
	goto ae
af:
	br = 0
	dA = m.G1
	if dA == 2 {
		goto a0
	}
	D = f
	aM = br
a1:
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	aN = br
a3:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto a4
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+17)))
	ab = bt
	bu = base.B2i32(dQ&144 == 0)
a5:
	if bu != 0 {
		goto a6
	}
	bv = 1
a7:
	if bv != 0 {
		goto a8
	}
a9:
	dV = m.G1
	if dV == 0 {
		goto ba
	}
bb:
	aO = ab
bc:
	dX = m.G1
	if dX == 0 {
		goto bd
	}
	i = D
	aP = aO
be:
	dZ = m.G1
	if dZ == 0 {
		goto bf
	}
	aQ = aP
bg:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aN == 1) != 0 {
		goto bh
	}
bi:
	d6 = m.G1
	if d6 == 0 {
		goto bj
	}
c:
	eh = m.G1
	if eh == 1 {
		E = f
		F = Z
		G = aa
		O = av
		R = ag
		H = j
		I = as
		J = at
		P = aw
		K = 4
		goto b
	}
	goto ag
a0:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	D = dF
	aM = dG
	goto a1
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bG
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto c
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aN = dN
	goto a3
a4:
	ab = aM
	bu = aM
	goto a5
a6:
	bv = dO
	goto a7
a8:
	dR = m.G1
	bw = 0
	if base.B2i32(dR == bw)|base.B2i32(aN == bw) != 0 {
		goto bk
	}
bl:
	dT = m.G1
	if dT == 0 {
		goto bm
	}
	goto a9
bk:
	m.StepsLeft = b - 1
	Fn2352(m, ab)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = D
		bF = ab
		bG = 0
		goto l
	}
	goto bl
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = dU
	goto bc
ba:
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(dW)
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 7
	bx = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+83)))
	i = bx
	aP = dY
	goto be
bf:
	if aP != 0 {
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if d0 != 0 {
		goto c
	}
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < d2 {
		goto bn
	}
bo:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(by)
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = d3 + 1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bz == by {
		goto c
	}
	aQ = bz
	goto bg
bn:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn2347(m, aQ, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d5 = m.G1
	if d5 == bA {
		bE = i
		bF = aQ
		bG = bA
		goto l
	}
	goto bi
bj:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 7
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+164))
	if bC == 0 {
		goto c
	}
	ac = bC
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 7
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = d7 + 1
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+164))
	if bD != 0 {
		ac = bD
		goto bp
	}
	goto c
ah:
	m.StepsLeft = b
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = ek
	goto aj
ak:
	bI = 1
	m.StepsLeft = b - 1
	em = Fn2351(m, aR, 25218579, -1, bI, -1)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bI {
		E = aR
		F = u
		G = v
		O = y
		R = B
		H = j
		I = w
		J = x
		P = z
		K = 5
		goto b
	}
	goto d
	goto d
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, a6, a7, a8, a9, ba, z, bb, bc, bd, be, bf, bg, bh, c, R int32
	var D, at, au, av, af, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, aw int32
	var br, H, S, I, bs, ax, ay, bt, bu, d, bv, g, bw, J, bx, T int32
	var az, aA, U, A, V, by, aB, aC, bz, ag, ah, ai, aj, bA, ak, bB int32
	var bC, aD, al, h, x, bD, bE, E, bF, bG, bH, bI, e, bJ, B, bK int32
	var bL, W, bM, aE, bN, bO, aF, bP, bQ, X, bR, bS, Y, bT, bU, bV int32
	var am, bW, bX, aG, bY, bZ, aH, aI, aJ, aK, Z, b0, b1, K, b2, b3 int32
	var b4, L, aa, b5, aL, b6, b7, b8, b9, ca, aM, cb, cc, F, an, cd int32
	var ce, cf, cg, ch, ci, cj, ao, ck, cl, aN, cm, N, aO, aP, cn, aQ int32
	var co, cp, cq, cr, cs, ap, ct, aR, cu, i, aq, cv, cw, cx, cy, aS int32
	var cz, aT, ar, cA, aU, cB, cC, aV, aW, O, cD, aX, aY, aZ, a0, cE int32
	var cF, cG, cH, cI, cJ, a1, cK, cL, cM, cN, cO, y, a2, s, cP, ab int32
	var cQ, a3, cR, cS, j, cT, cU, a4, ac, cV, cW, cX, P, as, ad, Q int32
	var cY, cZ, c0, c1, ae, c2, a5, c3, t, u, v, w, c4, c5, c6, k int32
	var l, n, o, p, q, r, c7, c8, c9, da, db, dc, C, dd, de, df int32
	_, _ = bX, bY
	G = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	c = l0
	R = l1
	D = l2
	at = G
	au = G
	av = G
	af = G
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	f = G
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	H = at
	S = au
	I = av
m:
	bs = m.G1
	ax = 0
	if base.B2i32(bs == ax)|base.B2i32(f == ax) != 0 {
		goto n
	}
	d = S
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	g = base.B2i32(d == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	J = R
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	U = J
	A = D
	V = H
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	ai = U
	aj = V
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	aD = A
y:
	al = ai
	h = aj
	x = aD
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	E = al
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	e = x
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	B = E
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	W = c
J:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	aF = W
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	X = aF
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	Y = X
P:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	am = Y
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	aI = am
	aJ = B
T:
	aK = aI
	Z = aJ
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	K = aK
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		t = K
		u = Z
		v = e
		w = h
		goto b
	}
	L = K
	aa = Z
Z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cO = m.G1
	if cO == 0 {
		t = L
		u = aa
		v = e
		w = h
		goto b
	}
	y = L
	a2 = aa
	s = e
ac:
	cP = m.G1
	if cP != 0 {
		goto ad
	}
	ab = s + 1
ae:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	j = h
ag:
	cT = m.G1
	if cT == 0 {
		goto ah
	}
	ac = ab
ai:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	cX = m.G1
	if cX == 0 {
		t = y
		u = ac
		v = s
		w = j
		goto b
	}
	P = y
	as = ac
	ad = s
	Q = j
d:
	cY = m.G1
	if cY == 0 {
		goto al
	}
	ae = as
am:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
ao:
	t = P
	u = ae
	v = ad
	w = Q
b:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
e:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bb
	R = bh
	D = bc
	at = bd
	au = be
	av = bf
	af = bg
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto k
l:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	H = 0
	S = br
	I = aw
	goto m
n:
	ay = 0
	m.StepsLeft = b - 1
	bt = Fn3626(m, c, S, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = c
		l = R
		n = D
		o = H
		p = S
		q = af
		r = ay
		goto a
	}
	d = bt
	goto o
p:
	g = af
	goto q
r:
	if g != 0 {
		goto e
	}
	J = base.B2i32(R != 2)
	goto s
t:
	if J != 0 {
		P = c
		as = J
		ad = D
		Q = H
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if T == 0 {
		t = c
		u = J
		v = T
		w = H
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	aA = 514
	U = az
	A = T
	V = base.B2i32(az&aA != aA)
	goto u
v:
	if V != 0 {
		ag = V
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	aC = base.B2i32(aB != 1)
	if aB != 1 {
		ag = aC
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	al = U
	h = aC
	x = bz
	goto z
f:
	ah = U & 1
	if ah != 0 {
		t = c
		u = ah
		v = A
		w = ag
		goto b
	}
	ai = ah
	aj = ag
	goto w
x:
	ak = 1
	m.StepsLeft = b - 1
	bB = Fn2296(m, A, ak)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ak {
		k = c
		l = ai
		n = A
		o = aj
		p = d
		q = g
		r = ak
		goto a
	}
	aD = bB
	goto y
A:
	if x == 0 {
		t = c
		u = al
		v = x
		w = h
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	E = base.B2i32(bE == 36)
	goto B
C:
	if E != 0 {
		y = c
		a2 = E
		s = x
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = x
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn2308(m, 25313075, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = c
		l = E
		n = x
		o = h
		p = d
		q = g
		r = 2
		goto a
	}
	e = bH
	goto F
G:
	if c == 0 {
		t = c
		u = E
		v = e
		w = h
		goto b
	}
	B = base.B2i32(e == 0)
	goto H
I:
	if B != 0 {
		L = c
		aa = B
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	W = bL
	goto J
K:
	aE = 1
	m.StepsLeft = b - 1
	bN = Fn2351(m, W, e, -1, aE, -1)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aE {
		k = W
		l = B
		n = e
		o = h
		p = d
		q = g
		r = 3
		goto a
	}
	aF = bN
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	X = base.B2i32(bQ == 0)
	goto N
O:
	if X != 0 {
		aK = X
		Z = B
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = bS
	goto P
Q:
	m.StepsLeft = b - 1
	bU = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = Y
		l = B
		n = e
		o = h
		p = d
		q = g
		r = 4
		goto a
	}
	am = bU
	goto R
S:
	bX = 28484856
	aG = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = aG - am
	bY = 28484892
	bZ = *(*int32)(unsafe.Add(a, _consts[20]))
	aH = bZ - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = aH
	aI = aH
	aJ = aG
	goto T
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
	K = b1
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = K
		l = Z
		n = e
		o = h
		p = d
		q = g
		r = 5
		goto a
	}
	goto Y
aa:
	aL = 0
	b6 = m.G1
	if b6 == 2 {
		goto as
	}
	F = L
	an = aL
at:
	cd = m.G1
	if cd == 2 {
		goto au
	}
	ao = aL
av:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	N = aN
	aO = base.B2i32(cm&144 == 0)
ax:
	if aO != 0 {
		goto ay
	}
	aP = 1
az:
	if aP != 0 {
		goto aA
	}
aB:
	cr = m.G1
	if cr == 0 {
		goto aC
	}
aD:
	ap = N
aE:
	ct = m.G1
	if ct == 0 {
		goto aF
	}
	i = F
	aq = ap
aG:
	cv = m.G1
	if cv == 0 {
		goto aH
	}
	ar = aq
aI:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ao == 1) != 0 {
		goto aJ
	}
aK:
	cC = m.G1
	if cC == 0 {
		goto aL
	}
c:
	cN = m.G1
	if cN == 1 {
		k = L
		l = aa
		n = e
		o = h
		p = d
		q = g
		r = 6
		goto a
	}
	goto ab
as:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	F = cb
	an = cc
	goto at
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	goto c
au:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ao = cj
	goto av
aw:
	N = an
	aO = an
	goto ax
ay:
	aP = ck
	goto az
aA:
	cn = m.G1
	aQ = 0
	if base.B2i32(cn == aQ)|base.B2i32(ao == aQ) != 0 {
		goto aM
	}
aN:
	cp = m.G1
	if cp == 0 {
		goto aO
	}
	goto aB
aM:
	m.StepsLeft = b - 1
	Fn2352(m, N)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = F
		aZ = N
		a0 = 0
		goto g
	}
	goto aN
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = cq
	goto aE
aC:
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(cs)
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	i = aR
	aq = cu
	goto aG
aH:
	if aq != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if cw != 0 {
		goto c
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < cy {
		goto aP
	}
aQ:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(aS)
	cz = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = cz + 1
	aT = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if aT == aS {
		goto c
	}
	ar = aT
	goto aI
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto aQ
aJ:
	m.StepsLeft = b - 1
	Fn2347(m, ar, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cB = m.G1
	if cB == aU {
		aY = i
		aZ = ar
		a0 = aU
		goto g
	}
	goto aK
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 7
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+164))
	if aW == 0 {
		goto c
	}
	O = aW
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	cD = *(*int32)(unsafe.Add(a, uint32(O)+40))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = cD + 1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+164))
	if aX != 0 {
		O = aX
		goto aR
	}
	goto c
ad:
	ab = a2
	goto ae
af:
	a3 = 0
	m.StepsLeft = b - 1
	cR = Fn2939(m, d, a3, ab, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = y
		l = ab
		n = s
		o = h
		p = d
		q = g
		r = 7
		goto a
	}
	j = cR
	goto ag
ah:
	cU = base.B2i32(uint32(j) < 4294967291)
	if uint32(j) < 4294967291 {
		P = y
		as = cU
		ad = s
		Q = j
		goto d
	}
	a4 = base.B2i32(j == -2)
	if j == -2 {
		t = y
		u = a4
		v = s
		w = j
		goto b
	}
	ac = a4
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2951(m, y, s, j)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = y
		l = ac
		n = s
		o = j
		p = d
		q = g
		r = 8
		goto a
	}
	goto ak
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cZ))))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0&15<<2)+uint32(_consts[27])))
	ae = c1
	goto am
an:
	a5 = 1
	m.StepsLeft = b - 1
	Fn2436(m, P, ae, -1, a5, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a5 {
		k = P
		l = ae
		n = ad
		o = Q
		p = d
		q = g
		r = 9
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2980(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = t
		l = u
		n = v
		o = w
		p = d
		q = g
		r = 10
		goto a
	}
	goto e
aq:
	m.G0 = I + 16
	goto ar
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, f int32
	var aZ, Q, a0, al, R, J, K, cd, ce, cf, cg, ch, ci, cj, j, ck int32
	var a1, cl, S, T, cm, a2, cn, a3, am, co, cp, cq, cr, cs, U, ct int32
	var cu, cv, cw, V, q, a4, a5, cx, cy, cz, cA, cB, cC, cD, an, cE int32
	var cF, W, d, cG, cH, X, cI, a6, cJ, a7, cK, cL, cM, cN, cO, a8 int32
	var ao, cP, cQ, L, cR, a9, cS, cT, ba, cU, bb, cV, cW, bc, cX, bd int32
	var be, ap, cY, cZ, c0, c1, bf, bg, bh, c2, c3, c4, c5, c6, c7, Y int32
	var c8, c9, da, Z, db, aq, dc, ar, dd, de, bi, b, df, as, dg, bj int32
	var h, aa, dh, bk, bl, at, ab, di, dj, dk, au, ac, av, aw, ax, ay int32
	var az, dl, aA, dm, dn, bm, ad, aB, aC, e, do, dp, dq, ae, dr, af int32
	var ds, bn, ag, dt, aD, C, bo, bp, bq, br, aE, bs, bt, bu, aF, bv int32
	var bw, du, N, aG, aH, aI, aJ, aK, aL, dv, bx, by, bz, bA, aM, k int32
	var l, n, o, dw, dx, p, dy, dz, dA, dB, bB, bC, dC, bD, dD, dE int32
	var dF, dG, dH, aN, dI, dJ, dK, D, aO, aP, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bE, bF, dT, dU, bG, dV, dW, dX, dY, dZ, d0, d1, d2, aQ int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, bH, ec, ed, ee, O, ef, bI int32
	var eg, bJ, eh, ei, ej, ek, el, aR, em, en, eo, E, aS, aT, ep, eq int32
	var er, es, et, eu, ev, ew, bK, bL, ex, ey, bM, ez, eA, eB, eC, eD int32
	var eE, eF, eG, aU, eH, eI, eJ, eK, eL, eM, eN, bN, eO, bO, bP, eP int32
	var eQ, ah, eR, eS, eT, aV, eU, eV, eW, eX, bQ, bR, eY, bS, eZ, e0 int32
	var e1, e2, e3, ai, e4, e5, e6, e7, r, aW, F, aX, e8, e9, fa, fb int32
	var fc, fd, fe, ff, bT, fg, fh, bU, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, aj, fr, fs, ft, fu, fv, fw, fx, fy, s, t, u, v, w, x int32
	var y, z, fz, fA, fB, fC, fD, fE, i, fF, fG, fH int32
	var fI, P, ak, fJ, G, bV, H, bW, fK, I, bX, bY, fL, bZ, aY, fM int64
	var fN, A int64
	B = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	f = l0
	aZ = l1
	Q = l2
	a0 = B
	al = B
	P = 0
	R = B
	J = B
	K = B
o:
	cd = m.G1
	if cd == 2 {
		goto p
	}
	j = B
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	S = aZ
	T = a0
s:
	cm = m.G1
	if T != 0 {
		goto t
	}
	a2 = 1
u:
	if a2 != 0 {
		goto v
	}
	ar = S
w:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	bi = ar
y:
	b = bi
z:
	df = m.G1
	if df != 0 {
		goto A
	}
	as = base.B2i32(b == 0)
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	h = as
	aa = al
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	at = aa
	ab = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	aw = at
	ax = ab
	ay = J
	az = K
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	bm = aw
J:
	ad = ax
	aB = ay
	aC = az
	e = bm
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	aH = h
	aI = e
	aJ = ad
	aK = aB
	aL = aC
f:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	by = aI
	bz = aK
	bA = aL
N:
	aM = aH
	k = by
	l = aJ
	n = bz
	o = bA
g:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	p = aM
P:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto Q
	}
	if p == 0 {
		goto R
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(ak) < 2 {
		H = ak
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	G = ak
	bB = base.B2i32(uint64(ak) < uint64(fJ))
S:
	if bB != 0 {
		goto T
	}
	bC = 1
U:
	if bC != 0 {
		goto V
	}
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
Y:
	H = G
e:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
aa:
	eb = m.G1
	bH = 0
	if n&base.B2i32(eb == bH) == bH {
		goto ab
	}
	aV = f
	bY = H
ac:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto ad
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eX = 64
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(eX)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aY = bZ
	bQ = base.B2i32(uint64(bZ+1) < uint64(fL))
ae:
	if bQ != 0 {
		goto af
	}
	bR = 1
ag:
	if bR != 0 {
		goto ah
	}
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
h:
	m.StepsLeft = c
	return
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 40
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fI = *(*int64)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b5
	aZ = cc
	Q = b6
	a0 = b7
	al = b8
	P = fI
	R = b9
	J = ca
	K = cb
	goto o
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = z
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return
p:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	j = cj
	goto q
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(a1)+16)))
	S = a1
	T = base.B2i32(cl < 0)
	goto s
t:
	a2 = cm
	goto u
v:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(j == a3) != 0 {
		goto ak
	}
	aq = S
al:
	dc = m.G1
	if dc == 0 {
		b = aq
		goto z
	}
	ar = aq
	goto w
ak:
	am = 0
	co = m.G1
	if co == 2 {
		goto am
	}
	V = f
	q = 128
	a4 = am
	a5 = am
an:
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	an = am
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	W = a4
	d = a5
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	X = V
at:
	cI = m.G1
	if X != 0 {
		goto au
	}
	a6 = 1
av:
	if a6 != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
i:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	ao = X
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	L = W
aC:
	cR = m.G1
	if L != 0 {
		goto aD
	}
	a9 = 1
aE:
	if a9 != 0 {
		goto aF
	}
	bc = L
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	be = bc
aI:
	ap = be
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = m.G1
	if db == 1 {
		s = f
		t = S
		u = T
		v = al
		A = P
		w = R
		x = J
		y = K
		z = 0
		goto a
	}
	aq = Z
	goto al
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	cu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = ct
	q = cu
	a4 = cw
	a5 = cv
	goto an
j:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bh
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	Z = 0
	goto b
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto ap
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(0 < q)
	d = cF
	goto ar
as:
	if W != 0 {
		ao = V
		goto aA
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	X = base.B2i32(cH&144 == 0)
	goto at
au:
	a6 = cI
	goto av
aw:
	cJ = m.G1
	a7 = 0
	if base.B2i32(cJ == a7)|base.B2i32(an == a7) != 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto i
	}
	goto ax
aL:
	m.StepsLeft = c - 1
	Fn2352(m, d)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		bf = X
		bg = W
		bh = 0
		goto j
	}
	goto aM
ay:
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cN)
	goto i
az:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	Z = a8
	goto b
aB:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = base.B2i32(q <= cQ)
	goto aC
aD:
	a9 = cR
	goto aE
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
	bb = L
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	bc = bb
	goto aG
aN:
	m.StepsLeft = c - 1
	cT = Fn2348(m, d, q, 0)
	a = m.M
	c = m.StepsLeft
	ba = 1
	cU = m.G1
	if cU == ba {
		bf = ao
		bg = L
		bh = ba
		goto j
	}
	bb = cT
	goto aO
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cW
	goto aJ
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	be = bd
	goto aI
aK:
	cZ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if ap == 0 {
		goto aQ
	}
	if q != 0 {
		goto aR
	}
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = c1
	goto b
aQ:
	Z = 0
	goto b
aR:
	base.MemoryFill(m, ap, int32(0), q)
	goto aS
x:
	de = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bi = de
	goto y
A:
	as = T
	goto B
C:
	if as != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = bj
	aa = base.B2i32(bj == 0)
	goto D
E:
	if aa != 0 {
		aH = h
		aI = aa
		aJ = R
		aK = J
		aL = K
		goto f
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	bl = 514
	at = base.B2i32(bk&bl != bl)
	ab = bk
	goto F
G:
	if at != 0 {
		goto aT
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dj == 1 {
		dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
		ad = ab
		aB = J
		aC = K
		e = dk
		goto K
	}
aT:
	au = 1
	ac = 0
	av = ab & au
	if av != 0 {
		aM = h
		k = ac
		l = av
		n = au
		o = ac
		goto g
	}
	aw = ac
	ax = av
	ay = au
	az = ac
	goto H
I:
	aA = 1
	m.StepsLeft = c - 1
	dm = Fn2296(m, h, aA)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == aA {
		s = f
		t = b
		u = h
		v = aw
		A = P
		w = ax
		x = ay
		y = az
		z = aA
		goto a
	}
	bm = dm
	goto J
L:
	dp = base.B2i32(e == 0)
	if e == 0 {
		aH = dp
		aI = e
		aJ = ad
		aK = aB
		aL = aC
		goto f
	}
	if e&3 == 0 {
		C = e
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dq == 0 {
		goto aU
	}
	ae = e + 1
	if ae&3 == 0 {
		C = ae
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dr == 0 {
		N = ae
		goto d
	}
	af = e + 2
	if af&3 == 0 {
		C = af
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ds == 0 {
		N = af
		goto d
	}
	bn = 3
	ag = e + bn
	if ag&bn == 0 {
		C = ag
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dt == 0 {
		N = ag
		goto d
	}
	aD = e + 4
	if aD&3 != 0 {
		N = aD
		goto d
	}
	C = aD
c:
	bo = C - 5
	bp = C - 4
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 4
	br = bo + bq
	aE = bp + bq
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	bt = -2139062144
	if (16843008-bs|bs)&bt == bt {
		bo = br
		bp = aE
		goto aV
	}
	bu = br
	aF = aE
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = 1
	bw = bu + bv
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if du != 0 {
		bu = bw
		aF = aF + bv
		goto aW
	}
	N = bw
d:
	aG = N - e
aX:
	aM = aG
	k = e
	l = ad
	n = 0
	o = aG & 1073741823
	goto g
aU:
	aG = 0
	goto aX
M:
	bx = 0
	by = bx
	bz = 1
	bA = bx
	goto N
O:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = dx
	goto P
Q:
	G = P
	bB = l
	goto S
R:
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	dB = 31488
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(dB)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	H = P
	goto e
T:
	bC = dy
	goto U
V:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 2) != 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	if d7 == 0 {
		H = G
		goto e
	}
	goto W
aY:
	bD = 0
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	D = b
	aO = 44
	aP = bD
a1:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto a2
	}
	bE = bD
a3:
	if base.B2i32(dL == 0)|base.B2i32(bE == 0) != 0 {
		goto a4
	}
	bG = aP
a5:
	dV = m.G1
	if dV|bG == 0 {
		goto a6
	}
k:
	d6 = m.G1
	if d6 == 1 {
		s = f
		t = b
		u = p
		v = k
		A = G
		w = l
		x = n
		y = o
		z = 2
		goto a
	}
	goto aZ
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	D = dI
	aO = dJ
	aP = dK
	goto a1
a7:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto k
a2:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bE = dS
	goto a3
a4:
	bF = 1
	m.StepsLeft = c - 1
	dT = Fn2967(m, D, bF)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == bF {
		goto a7
	}
	bG = dT
	goto a5
a6:
	bV = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bV + 1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*uint8)(unsafe.Add(a, uint32(dW+base.I32_wrap_i64(bV)))) = uint8(aO)
	goto k
X:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G + 1
	d9 = 44
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)+p))) = uint8(d9)
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto aa
ab:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 3) != 0 {
		goto a8
	}
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
	O = f
	I = H
bb:
	ef = m.G1
	if O != 0 {
		goto bc
	}
	bI = 1
bd:
	if bI != 0 {
		goto be
	}
bf:
	eM = m.G1
	if eM == 0 {
		goto bg
	}
	bO = O
bh:
	bP = bO
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ah = bP
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 5) != 0 {
		goto bl
	}
bm:
	eT = m.G1
	if eT == 0 {
		goto bn
	}
	aV = ah
	bY = I
	goto ac
a8:
	m.StepsLeft = c - 1
	Fn2976(m, b, k, o)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		s = f
		t = b
		u = p
		v = k
		A = H
		w = l
		x = n
		y = o
		z = 3
		goto a
	}
	goto a9
ba:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O = base.B2i32(uint64(bW) < uint64(fK))
	I = bW
	goto bb
bc:
	bI = ef
	goto bd
be:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 4) != 0 {
		goto bo
	}
bp:
	eL = m.G1
	if eL == 0 {
		bP = O
		goto bi
	}
	goto bf
bo:
	bJ = 0
	eh = m.G1
	if eh == 2 {
		goto bq
	}
	E = b
	aS = 58
	aT = bJ
br:
	ep = m.G1
	eq = m.G1
	if eq == 2 {
		goto bs
	}
	bK = bJ
bt:
	if base.B2i32(ep == 0)|base.B2i32(bK == 0) != 0 {
		goto bu
	}
	bM = aT
bv:
	ez = m.G1
	if ez|bM == 0 {
		goto bw
	}
l:
	eK = m.G1
	if eK == 1 {
		s = O
		t = b
		u = p
		v = k
		A = I
		w = l
		x = n
		y = o
		z = 4
		goto a
	}
	goto bp
bq:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	en = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	E = em
	aS = en
	aT = eo
	goto br
bx:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto l
bs:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bK = ew
	goto bt
bu:
	bL = 1
	m.StepsLeft = c - 1
	ex = Fn2967(m, E, bL)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == bL {
		goto bx
	}
	bM = ex
	goto bv
bw:
	bX = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bX + 1
	eA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*uint8)(unsafe.Add(a, uint32(eA+base.I32_wrap_i64(bX)))) = uint8(aS)
	goto l
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I + 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = eN + base.I32_wrap_i64(I)
	eO = 58
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(eO)
	bO = bN
	goto bh
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ah = eQ
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn3629(m, b, ah)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		s = ah
		t = b
		u = p
		v = k
		A = I
		w = l
		x = n
		y = o
		z = 5
		goto a
	}
	goto bm
bn:
	m.StepsLeft = c
	return
ad:
	aY = bY
	bQ = aV
	goto ae
af:
	bR = eU
	goto ag
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(j == 6) != 0 {
		goto by
	}
bz:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	goto ai
by:
	bS = 0
	eZ = m.G1
	if eZ == 2 {
		goto bB
	}
	r = b
	aW = 25328833
	F = 1
	aX = bS
bC:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bD
	}
	bT = bS
bE:
	if base.B2i32(e8 == 0)|base.B2i32(bT == 0) != 0 {
		goto bF
	}
	bU = aX
bG:
	fi = m.G1
	if fi|bU == 0 {
		goto bH
	}
m:
	fu = m.G1
	if fu == 1 {
		s = aV
		t = b
		u = p
		v = k
		A = aY
		w = l
		x = n
		y = o
		z = 6
		goto a
	}
	goto bz
bB:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = e4
	aW = e5
	F = e6
	aX = e7
	goto bC
bI:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto m
bD:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bT = ff
	goto bE
bF:
	m.StepsLeft = c - 1
	fg = Fn2967(m, r, F)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bI
	}
	bU = fg
	goto bG
bH:
	if F != 0 {
		goto bJ
	}
bK:
	fM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fM + base.I64_extend_i32_u(F)
	goto m
bJ:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, fj+fk, aW, F)
	goto bK
bA:
	m.StepsLeft = c
	return
aj:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fy = 64
	*(*uint8)(unsafe.Add(a, uint32(fx+base.I32_wrap_i64(aY)))) = uint8(fy)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN + 1
	goto h
}
func Fn3846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, h, c, as, n, bb int32
	var bc, bd, be, bf, bg, bh, o, bi, bj, bk, p, bl, at, bm, au, bn int32
	var bo, y, bp, av, z, bq, br, bs, aw, bt, A, bu, ax, ay, az, bv int32
	var U, d, bw, aA, bx, i, V, q, W, X, B, aB, aC, C, aD, Y int32
	var aE, aF, Z, aG, aa, r, s, ab, aH, ac, ad, j, aI, aJ, ae, af int32
	var t, u, aK, aL, aM, aN, aO, D, by, E, ag, bz, bA, F, bB, bC int32
	var bD, ah, bE, bF, bG, bH, bI, aP, aQ, aR, bJ, bK, ai, bL, bM, G int32
	var H, I, J, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var aS, bW, bX, aT, K, bY, l, v, aU, w, aj, L, ak, aV, al, e int64
	var am, N, an, aW, ao, aX, aY, aZ, a0, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, O, ap, f, x, a1, P, Q, aq, ar, R, S int64
	_, _ = bF, bH
	T = 0
	aS = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	h = l0
	c = l1
	aT = aS
	K = aS
	as = T
	n = T
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	o = T
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	l = aT
	p = as
l:
	bl = m.G1
	if p != 0 {
		goto m
	}
	at = 1
n:
	if at != 0 {
		goto o
	}
	z = p
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	v = l * 24
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	A = n
t:
	bu = m.G1
	if A != 0 {
		goto u
	}
	ax = 1
v:
	if ax == 0 {
		w = v
		U = z
		d = A
		goto w
	}
	aU = v
	ay = z
	az = A
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	w = aU
	U = ay
	d = az
w:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	E = h
	aq = l
	ar = w
	ag = U
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	F = E
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	ah = F
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	aQ = ah
G:
	aR = aQ
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	ai = aR
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
a:
	m.StepsLeft = b
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 32
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a7
	c = ba
	aT = bW
	K = bX
	as = a8
	n = a9
	goto h
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 32
	m.StepsLeft = b
	return
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	o = bh
	goto j
k:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = bY
	p = bk
	goto l
m:
	at = bl
	goto n
o:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(o == au) != 0 {
		goto L
	}
	y = p
M:
	bp = m.G1
	if y != 0 {
		goto N
	}
	av = 1
O:
	if av == 0 {
		aU = K
		ay = y
		az = n
		goto x
	}
	z = y
	goto p
L:
	m.StepsLeft = b - 1
	bn = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		G = h
		R = l
		S = K
		H = p
		I = n
		J = 0
		goto b
	}
	y = bn
	goto M
N:
	av = bp
	goto O
q:
	v = K
	goto r
s:
	m.StepsLeft = b - 1
	bs = Fn2287(m, v)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bt = m.G1
	if bt == aw {
		G = h
		R = l
		S = v
		H = z
		I = n
		J = aw
		goto b
	}
	A = bs
	goto t
u:
	ax = bu
	goto v
y:
	if l <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 7
	m.StepsLeft = b
	return
z:
	aA = base.I32_wrap_i64(w)
	if aA != 0 {
		goto P
	}
Q:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aj < 2 {
		P = aj
		Q = w
		D = U
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = bx
	ak = aj
	al = w
	W = d
	am = 1
	i = V
	L = ak
	aV = al
	q = W
	e = am
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < L {
		goto S
	}
	f = L
	x = aV
T:
	a1 = e << 1
	if a1 < f {
		V = q
		ak = f
		al = x
		W = i
		am = a1
		i = V
		L = ak
		aV = al
		q = W
		e = am
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q == aN {
		P = f
		Q = x
		D = i
		goto c
	}
	aO = base.I32_wrap_i64(f) * 24
	if aO == 0 {
		P = f
		Q = x
		D = i
		goto c
	}
	base.MemoryCopy(m, aN, q, aO)
	P = f
	Q = x
	D = i
c:
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	E = base.B2i32(by == 0)
	aq = P
	ar = Q
	ag = D
	goto A
P:
	base.MemoryFill(m, d, int32(0), aA)
	goto Q
S:
	N = L
	an = 0
	X = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = N - an
	if e < aW {
		goto V
	}
	ao = aW
W:
	aX = N - (base.I64_extend32_s(ao) + an)
	B = base.I32_wrap_i64(ao)
	aB = 0
	aC = base.B2i32(aB < B)
	if e < aX {
		goto X
	}
	aY = aX
Y:
	C = base.I32_wrap_i64(aY)
	aD = 0
	if base.B2i32(aC == aB)&base.B2i32(C <= aD) == aD {
		goto Z
	}
	O = N
aa:
	aM = X + base.I32_wrap_i64(e)<<1
	ap = base.I64_extend_i32_s(aM)
	if ap < O {
		N = O
		an = ap
		X = aM
		goto U
	}
	f = O
	x = ap
	goto T
V:
	ao = e
	goto W
X:
	aY = e
	goto Y
Z:
	Y = 0
	aE = 24
	aF = X * aE
	Z = i + aF
	aG = Z + B*aE
	aa = base.B2i32(Y < C)
	r = Y
	s = Y
	ab = aC
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 24
	ac = s * aH
	ad = r * aH
	j = ac + (aF + q + ad)
	if aa&1 == 0 {
		goto f
	}
	if ab&1 == 0 {
		goto d
	}
	aI = Z + ad
	aZ = *(*int64)(unsafe.Add(a, uint32(aI)))
	aJ = aG + ac
	a0 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if aZ < a0 {
		goto f
	}
	if aZ != a0 {
		goto d
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if b0 < bZ {
		goto d
	}
f:
	ae = Z + ad
	b1 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b3
	t = r + 1
	u = s
ab:
	aK = base.B2i32(u < C)
	aL = base.B2i32(t < B)
	if t < B {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	if u < C {
		aa = aK
		r = t
		s = u
		ab = aL
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = b7
	goto aa
d:
	af = aG + ac
	b4 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(j))) = b6
	t = r
	u = s + 1
	goto ab
B:
	if E != 0 {
		aR = E
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, _consts[18]))
	F = bA
	goto C
D:
	m.StepsLeft = b - 1
	bC = m.T0[F].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		G = F
		R = aq
		S = ar
		H = ag
		I = d
		J = 2
		goto b
	}
	ah = bC
	goto E
F:
	bF = 28484856
	bG = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = bG - ah
	bH = 28484892
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	aP = bI - 1
	*(*int32)(unsafe.Add(a, _consts[20])) = aP
	aQ = aP
	goto G
I:
	bK = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = bK
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		G = ai
		R = aq
		S = ar
		H = ag
		I = d
		J = 3
		goto b
	}
	goto a
	goto a
}
func Fn4172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bI, bJ, bK, bL, bM, d, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, k, l, c, aY, aZ, a0, r, s, a1, t, bX, bY, bZ, b0, b1 int32
	var b2, b3, u, b4, b5, a2, ab, b6, a3, D, ac, n, v, b7, E, b8 int32
	var a4, ad, a5, b9, ca, ae, cb, F, af, ag, cc, a6, ah, cd, a7, w int32
	var ce, cf, cg, ch, ci, x, cj, ck, cl, cm, cn, y, o, a8, a9, ai int32
	var co, cp, cq, cr, cs, ct, cu, G, cv, cw, ba, cx, cy, aj, g, cz int32
	var H, cA, bb, cB, cC, I, cD, cE, J, cF, cG, bc, cH, ak, cI, cJ int32
	var cK, al, am, an, cL, bd, cM, cN, cO, ao, ap, aq, ar, as, cP, cQ int32
	var cR, cS, cT, cU, z, cV, cW, cX, cY, cZ, at, be, bf, bg, A, K int32
	var B, bh, h, p, bi, c0, bj, c1, c2, bk, c3, bl, au, C, c4, av int32
	var c5, c6, aw, c7, ax, L, ay, az, aA, aB, aC, aD, c8, bm, c9, da int32
	var db, dc, dd, aE, de, df, dg, N, aF, aG, dh, di, dj, dk, dl, dm int32
	var dn, aH, do, bn, dp, dq, aI, dr, bo, ds, dt, bp, bq, du, dv, dw int32
	var dx, dy, dz, aJ, dA, dB, dC, dD, dE, br, aK, aL, aM, bs, bt, bu int32
	var dF, aN, dG, aO, bv, O, bw, bx, aP, P, by, i, q, bz, dH, aQ int32
	var dI, dJ, bA, dK, Q, aR, dL, dM, dN, bB, dO, aS, aT, aU, dP, dQ int32
	var bC, aV, aW, bD, dR, bE, dS, bF, aX, bG, R, dT, bH, j, dU, S int32
	var T, U, V, W, X, Y, Z, aa, dV, dW, dX, dY, dZ, d0, e, d1 int32
	var d2, d3 int32
	_ = cM
	f = 0
	bI = m.G1
	if bI == 2 {
		goto h
	}
	k = l0
	l = l1
	c = l2
	aY = f
	aZ = f
	a0 = f
	r = f
	s = f
	a1 = f
	t = f
i:
	bX = m.G1
	if bX == 2 {
		goto j
	}
	u = f
k:
	b4 = m.G1
	if b4 == 0 {
		goto l
	}
	D = aY
	ac = aZ
	n = a0
	v = a1
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	F = k
	af = D
	ag = ac
o:
	cc = m.G1
	if F != 0 {
		goto p
	}
	a6 = 1
q:
	ah = 0
	cd = m.G1
	if base.B2i32(cd == ah)|base.B2i32(u == ah) != 0 {
		goto r
	}
	a7 = ah
s:
	if a7 != 0 {
		goto t
	}
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	be = F
	bf = ag
	bg = n
	A = s
	K = t
w:
	B = be
	bh = af
	h = bf
	p = bg
	bi = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	au = bh
	C = bi
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(u == 1) != 0 {
		goto A
	}
	aw = au
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	L = B
	ay = aw
	az = h
	aA = p
	aB = C
	aC = A
	aD = K
D:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	br = L
	aK = ay
	aL = az
	aM = aA
	bs = aB
	bt = aC
	bu = aD
H:
	dF = m.G1
	if dF != 0 {
		goto I
	}
	aN = base.B2i32(aK == 0)
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	bv = aN
	O = l
	bw = aL
	bx = aM
	aP = bt
L:
	P = bv
	by = aK
	i = bw
	q = bx
	bz = bs
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto N
	}
	Q = by
	aR = bz
O:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
	bB = Q
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	aT = i
	aU = q
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	R = aT
c:
	dT = m.G1
	if dT != 0 {
		goto U
	}
	bH = 0
V:
	j = bH
a:
	dU = m.G1
	if dU == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bN
	l = bW
	c = bO
	aY = bP
	aZ = bQ
	a0 = bR
	r = bS
	s = bT
	a1 = bU
	t = bV
	goto i
b:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = aa
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 40
	m.StepsLeft = b
	return 0
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	u = b3
	goto k
l:
	b5 = m.G0
	a2 = b5 - 16
	m.G0 = a2
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&8192 != 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a3 = b6
Y:
	D = base.B2i32(2 <= uint32(k))
	ac = ab
	n = a3
	v = a2
	goto m
X:
	a3 = int32(uint32(ab)>>15) & 127
	goto Y
n:
	if D != 0 {
		L = k
		ay = D
		az = ac
		aA = n
		aB = r
		aC = s
		aD = t
		goto D
	}
	E = 0
	if n == E {
		j = E
		goto a
	}
	b8 = m.G0
	a4 = 16
	ad = b8 - a4
	m.G0 = ad
	m.StepsLeft = b - 1
	a5 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = a5
	b9 = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	m.StepsLeft = b - 1
	ca = Fn10832(m, b9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + a4
	ae = base.B2i32(ca != 0)
	cb = base.B2i32(k == 0)
	if k == 0 {
		br = cb
		aK = ae
		aL = E
		aM = n
		bs = r
		bt = s
		bu = t
		goto H
	}
	F = base.B2i32(ae == 0)
	af = ae
	ag = E
	goto o
p:
	a6 = cc
	goto q
r:
	a7 = a6
	goto s
t:
	w = 0
	ce = m.G1
	if ce == 2 {
		goto Z
	}
	y = 25289110
	o = w
	a8 = w
	a9 = w
	ai = w
aa:
	co = m.G1
	if co == 2 {
		goto ab
	}
	G = w
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	aj = a8
	g = a9
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
	H = aj
ag:
	cA = m.G1
	bb = 0
	if base.B2i32(cA == bb)|base.B2i32(G == bb) != 0 {
		goto ah
	}
	I = H
ai:
	cD = m.G1
	if cD == 0 {
		goto aj
	}
	J = ai
ak:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(G == 1) != 0 {
		goto al
	}
	ak = o
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	al = y
	am = ak
	an = I
ao:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(G == 2) != 0 {
		goto ap
	}
e:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
f:
	cY = m.G1
	if cY == 1 {
		S = F
		T = l
		U = af
		V = ag
		W = n
		X = r
		Y = s
		Z = t
		aa = 0
		goto b
	}
	goto u
Z:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = cj
	o = cn
	a8 = ck
	a9 = cl
	ai = cm
	goto aa
d:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = as
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ar
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	goto f
ab:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	G = cu
	goto ac
ad:
	cw = m.G0
	ba = cw - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	cx = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aj = base.B2i32(cy == 2)
	g = ba
	goto ae
af:
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	H = g + 8
	goto ag
ah:
	m.StepsLeft = b - 1
	cB = Fn11149(m, H)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ao = y
		ap = o
		aq = H
		ar = ai
		as = 0
		goto d
	}
	I = cB
	goto ai
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = cE
	goto ak
al:
	m.StepsLeft = b - 1
	cG = Fn5091(m, 0, I, J, y, o)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cH = m.G1
	if cH == bc {
		ao = y
		ap = o
		aq = I
		ar = J
		as = bc
		goto d
	}
	ak = cG
	goto am
an:
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	cK = *(*int32)(unsafe.Add(a, _consts[4]))
	al = cJ
	am = cK
	an = g + 12
	goto ao
ap:
	bd = 1
	m.StepsLeft = b - 1
	cM = Fn11004(m, al, am, bd, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == bd {
		ao = al
		ap = am
		aq = an
		ar = J
		as = 2
		goto d
	}
	goto e
aq:
	m.G0 = g + 16
	goto f
v:
	at = 0
	be = at
	bf = at
	bg = at
	A = c + 12
	K = c + 20
	goto w
y:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&8192 == 0 {
		goto ar
	}
	if uint32(int32(uint32(bj)>>15)&127) <= uint32(p) {
		j = h
		goto a
	}
	bk = A
as:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(B+bk)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	au = bl
	C = c3
	goto z
ar:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 <= p {
		j = h
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	bk = c2
	goto as
A:
	av = 1
	m.StepsLeft = b - 1
	c5 = Fn10885(m, C, 141, av, v)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == av {
		S = B
		T = l
		U = au
		V = h
		W = p
		X = C
		Y = A
		Z = K
		aa = av
		goto b
	}
	aw = c5
	goto B
C:
	if aw&-3 == 0 {
		goto at
	}
	if h != 0 {
		R = h
		goto c
	}
	ax = 6
au:
	B = B + 4
	bh = ax
	h = ax
	p = p + 1
	bi = C
	goto x
at:
	ax = h
	goto au
E:
	bm = 0
	c9 = m.G1
	if c9 == 2 {
		goto av
	}
	N = L
	aF = bm
	aG = 1
aw:
	dh = m.G1
	if dh == 2 {
		goto ax
	}
	aH = bm
ay:
	do = m.G1
	bn = 0
	if base.B2i32(do == bn)|base.B2i32(aH == bn) != 0 {
		goto az
	}
	aI = N
aA:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aH == 1) != 0 {
		goto aB
	}
aC:
	dt = m.G1
	if dt == 0 {
		goto aD
	}
aE:
	dD = m.G1
	if dD == 1 {
		S = L
		T = l
		U = ay
		V = az
		W = aA
		X = aB
		Y = aC
		Z = aD
		aa = 2
		goto b
	}
	goto F
av:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aE)))
	df = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	N = de
	aF = df
	aG = dg
	goto aw
g:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bq
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aG
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	goto aE
ax:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aH = dn
	goto ay
az:
	m.StepsLeft = b - 1
	dp = Fn10851(m, N, aF, aG)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bp = N
		bq = 0
		goto g
	}
	aI = dp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5257(m, aI)
	a = m.M
	b = m.StepsLeft
	bo = 1
	ds = m.G1
	if ds == bo {
		bp = aI
		bq = bo
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aN = br
	goto J
K:
	if aN != 0 {
		aT = aL
		aU = aM
		goto S
	}
	aO = 0
	bv = aO
	O = c + 12
	bw = aO
	bx = aO
	aP = c + 20
	goto L
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&8192 == 0 {
		goto aF
	}
	if uint32(int32(uint32(aQ)>>15)&127) <= uint32(q) {
		j = i
		goto a
	}
	bA = O
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(P+bA)))
	Q = dK
	aR = aQ
	goto O
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(O)))
	if dI <= q {
		j = i
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bA = dJ
	goto aG
P:
	m.StepsLeft = b - 1
	dM = Fn11084(m, Q)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		S = P
		T = O
		U = Q
		V = i
		W = q
		X = aR
		Y = aP
		Z = bu
		aa = 3
		goto b
	}
	bB = dM
	goto Q
R:
	if bB&-3 == 0 {
		goto aH
	}
	if i != 0 {
		R = i
		goto c
	}
	aS = 6
aI:
	P = P + 4
	by = aS
	i = aS
	q = q + 1
	bz = aR
	goto M
aH:
	aS = i
	goto aI
T:
	if aU <= 0 {
		j = aT
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = 0
	aV = bC
	aW = bC
	bD = aU
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dQ&8192 != 0 {
		goto aK
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bE = dR
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(bE+aV)))
	if dS&-3 == 0 {
		goto aM
	}
	bF = 6
	if aW != 0 {
		R = bF
		goto c
	}
	aX = bF
aN:
	bG = bD - 1
	if bG != 0 {
		aV = aV + 4
		aW = aX
		bD = bG
		goto aJ
	}
	j = aX
	goto a
aK:
	bE = c + 12
	goto aL
aM:
	aX = aW
	goto aN
U:
	bH = R
	goto V
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
}
func Fn4260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bn, bo, bp, bq, br, d, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, t, h, R, aE, ag, aF, i, ah, ai, j, k, bD, bE, bF int32
	var bG, bH, bI, bJ, q, bK, bL, aG, S, l, bM, aH, aI, aJ, aK, bN int32
	var E, F, e, n, bO, aL, bP, bQ, T, bR, aM, aN, bS, bT, r, bU int32
	var aO, bV, aP, aQ, U, aR, bW, G, H, bX, bY, aS, bZ, V, b0, b1 int32
	var b2, o, b3, aj, aT, b4, b5, aU, ak, I, W, X, Y, Z, b6, s int32
	var al, b7, b8, J, aV, am, an, aa, b9, ca, ao, ap, aq, cb, aW, aX int32
	var aY, ar, K, c, L, N, O, cc, P, ab, as, at, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aZ, cl, cm, u, a0, cn, Q, a1, ac, a2, a3, a4 int32
	var co, cp, p, ad, cq, cr, a5, cs, au, av, ct, aw, a6, cu, a7, a8 int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, a9, ax, ae, ay, az, aA, aB int32
	var cE, cF, aC, ba, bb, bc, bd, be, bf, bg, cG, cH, cI, cJ, cK, cL int32
	var cM, bh, cN, cO, aD, af, cP, cQ, cR, cS, cT, cU, cV, bi, cW, cX int32
	var bj, cY, bk, cZ, c0, c1, c2, c3, c4, c5, c6, bl, c7, c8, c9, da int32
	var db, v, w, x, y, z, A, B, C, D, dc, dd, de, df, dg, dh int32
	var f, di, dj, dk int32
	var bm int64
	g = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	t = l0
	h = l1
	R = l2
	aE = g
	ag = g
	aF = g
	i = g
	ah = g
	ai = g
	j = g
	k = g
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	q = g
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	S = aE
	l = aF
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	E = S
	F = ag
	e = ah
	n = ai
p:
	bO = m.G1
	if E != 0 {
		goto q
	}
	aL = 1
r:
	if aL == 0 {
		ax = t
		ae = E
		ay = F
		az = i
		aA = j
		aB = k
		goto c
	}
	bP = m.G1
	if bP == 0 {
		goto s
	}
	T = t
t:
	bR = m.G1
	aM = 0
	if base.B2i32(bR == aM)|base.B2i32(q == aM) != 0 {
		goto u
	}
	r = F
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	U = T
	aR = r
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	G = E
	H = aR
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	V = U
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	o = H
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	I = V
	W = G
	X = i
	Y = j
	Z = k
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	am = I
	an = W
	aa = X
H:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
J:
	ao = am
	ap = an
	aq = aa
d:
	cb = m.G1
	if cb == 0 {
		goto K
	}
	aX = ao
	aY = ap
L:
	ar = aX
	K = aY
	c = o
	L = aq
	N = Y
	O = Z
e:
	cc = m.G1
	if cc == 0 {
		goto M
	}
	as = ar
	at = K
N:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(q == 4) != 0 {
		goto O
	}
P:
	cD = m.G1
	if cD != 0 {
		goto Q
	}
	a9 = c
R:
	ax = as
	ae = a9
	ay = c
	az = L
	aA = N
	aB = O
c:
	cE = m.G1
	if cE == 0 {
		goto S
	}
	aC = ax
	ba = ae
	bb = ay
	bc = az
	bd = e
	be = n
	bf = aA
	bg = aB
T:
	cG = m.G1
	if cG == 0 {
		goto U
	}
V:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(q == 5) != 0 {
		goto W
	}
X:
	db = m.G1
	if db == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bs
	h = bC
	R = bt
	aE = bu
	ag = bv
	aF = bw
	i = bx
	ah = by
	ai = bz
	j = bA
	k = bB
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = D
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 44
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	q = bJ
	goto l
m:
	bL = m.G0
	aG = bL - 16
	m.G0 = aG
	S = base.B2i32(33 <= h)
	l = aG
	goto n
o:
	if S != 0 {
		aC = t
		ba = S
		bb = ag
		bc = i
		bd = ah
		be = ai
		bf = j
		bg = k
		goto T
	}
	aH = 2
	aI = h << (uint(aH) % 32)
	aJ = t - aH
	aK = aI + aJ*132
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[29])))
	E = bN
	F = aI
	e = aJ
	n = aK + 28485568
	goto p
q:
	aL = bO
	goto r
s:
	if h != 0 {
		U = t
		aR = F
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[30]))
	T = bQ
	goto t
u:
	aN = 1
	m.StepsLeft = b - 1
	bS = Fn4221(m, T, 2, aN)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aN {
		v = T
		w = E
		x = F
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 0
		goto a
	}
	r = bS
	goto v
w:
	aO = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[31])))
	bm = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[32])))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bV&64 == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(r+16)))
		*(*int64)(unsafe.Add(a, uint32(aQ))) = bm
		ar = aQ
		K = aO
		c = r
		L = i
		N = j
		O = k
		goto e
	}
	aP = r + 12
	*(*int64)(unsafe.Add(a, uint32(aP))) = bm
	ar = aP
	K = aO
	c = r
	L = i
	N = j
	O = k
	goto e
y:
	G = h - 1
	H = l + 12
	goto z
A:
	m.StepsLeft = b - 1
	bY = Fn4260(m, U, G, H)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		v = U
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = aS
		goto a
	}
	V = bY
	goto B
C:
	m.StepsLeft = b - 1
	b1 = Fn4303(m, V)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		v = V
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 2
		goto a
	}
	o = b1
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = aj & 16384
	if aT != 0 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aU = b4
	ak = b5
aa:
	I = ak
	W = aU
	X = base.B2i32(ak == 0)
	Y = aj
	Z = aT
	goto F
Z:
	aU = o + 12
	ak = int32(uint32(aj)>>15) & 511
	goto aa
G:
	if X != 0 {
		ao = I
		ap = W
		aq = X
		goto d
	}
	s = I
	al = I<<2 + W - 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if b7 == 0 {
		s = s - 1
		al = al - 4
		goto ab
	}
ac:
	if Z == 0 {
		goto ad
	}
	J = int32(uint32(Y)>>15) & 511
ae:
	aV = base.B2i32(uint32(J) <= uint32(s))
	if uint32(J) <= uint32(s) {
		ao = aV
		ap = J
		aq = s
		goto d
	}
	am = aV
	an = J
	aa = s
	goto H
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	J = b8
	goto ae
I:
	m.StepsLeft = b - 1
	Fn4232(m, o, aa)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		v = am
		w = an
		x = o
		y = aa
		z = e
		A = n
		B = Y
		C = Z
		D = 3
		goto a
	}
	goto J
K:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = aW
	aY = aW << 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[33]))) = K
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P != 0 {
		goto af
	}
	ab = c
ag:
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if P != 0 {
		ax = ab
		ae = P
		ay = c
		az = L
		aA = N
		aB = O
		goto c
	}
	as = ab
	at = P
	goto N
af:
	ab = P
	goto ag
O:
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	aZ = 0
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
ak:
	cu = m.G1
	a7 = 0
	if base.B2i32(cu == a7)|base.B2i32(aZ == a7) != 0 {
		goto al
	}
am:
	cw = m.G1
	if cw == 0 {
		goto an
	}
g:
	cC = m.G1
	if cC == 1 {
		v = as
		w = at
		x = c
		y = L
		z = e
		A = n
		B = N
		C = O
		D = 4
		goto a
	}
	goto P
ao:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a8
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	goto g
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aZ = ck
	goto ai
aj:
	cm = m.G0
	u = cm - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&30 != 2 {
		goto h
	}
	if a0&4096 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cn
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = Q | 4096
	if a1 == Q {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == ac {
		goto aq
	}
	a2 = ac
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if Q != ac {
		Q = ac
		goto ap
	}
h:
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a3 == 0 {
		goto as
	}
	p = a3
at:
	ad = *(*int32)(unsafe.Add(a, uint32(p+132)))
	cq = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if ad != cq {
		goto au
	}
	a5 = p + 128
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ad != 0 {
		goto av
	}
	au = 64
aw:
	m.StepsLeft = b - 1
	av = Fn12747(m, cs, au<<2)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = au
	*(*int32)(unsafe.Add(a, uint32(a5))) = av
	ct = *(*int32)(unsafe.Add(a, uint32(p+132)))
	aw = ct
	a6 = av
ax:
	*(*int32)(unsafe.Add(a, uint32(p+132))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(a6+aw<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + 8
b:
	m.G0 = u + 16
	goto g
aq:
	a2 = a1
	goto ar
as:
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a4
	co = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	p = cp
	goto at
au:
	cr = *(*int32)(unsafe.Add(a, uint32(p+128)))
	aw = ad
	a6 = cr
	goto ax
av:
	au = ad << 1
	goto aw
al:
	a8 = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25167408, a8)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ao
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a9 = at
	goto R
S:
	if R != 0 {
		goto ay
	}
az:
	m.G0 = l + 16
	m.StepsLeft = b
	return ae
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	goto az
U:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	goto V
W:
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	aD = 25359802
	af = l
aB:
	cP = m.G1
	if cP == 2 {
		goto aC
	}
	bi = 0
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
aF:
	cY = m.G1
	bk = 0
	if base.B2i32(cY == bk)|base.B2i32(bi == bk) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	da = m.G1
	if da == 1 {
		v = aC
		w = ba
		x = bb
		y = bc
		z = bd
		A = be
		B = bf
		C = bg
		D = 5
		goto a
	}
	goto X
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bh)))
	cO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	aD = cN
	af = cO
	goto aB
aK:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aD
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	goto aJ
aC:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bi = cV
	goto aD
aE:
	cX = m.G0
	bj = cX - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = af
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5111(m, aD, af)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY, d, k int32
	var p, aj, ak, al, am, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, an int32
	var ao, G, q, c, a8, t, u, ap, H, a9, aq, I, ar, as, J, at int32
	var v, K, au, av, L, N, O, P, Q, R, ba, aw, bb, bc, S, bd int32
	var ax, ay, i, az, T, U, V, be, bf, W, X, e, l, aA, bg, aB int32
	var w, f, bh, aC, x, aD, n, aE, aF, aG, aH, y, r, z, A, bi int32
	var aI, bj, B, Y, bk, aJ, bl, bm, C, D, bn, bo, bp, aK, E, Z int32
	var bq, aL, aa, ab, F, br, bs, bt, aM, g, bu, ac, ad, ae, af, ag int32
	var ah, ai, bv, bw, bx, by, bz, bA, j, bB, bC, bD int32
	var bE int64
	o = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	d = l0
	k = l1
	p = l2
	aj = o
	ak = o
	al = o
	am = o
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	s = o
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	G = aj
	q = ak
	c = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	P = G
	Q = q
	R = am
o:
	ba = m.G1
	aw = 0
	if base.B2i32(ba == aw)|base.B2i32(s == aw) != 0 {
		goto p
	}
	S = P
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	y = p
	r = S
	z = Q
	A = R
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	B = d
	Y = r
u:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	C = B
	D = Y
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	E = C
	Z = D
e:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	aa = k
	ab = y
	F = Z
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aM = F
D:
	g = aM
a:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aS
	k = aY
	p = aT
	aj = aU
	ak = aV
	al = aW
	am = aX
	goto i
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto k
l:
	a7 = m.G0
	an = a7 - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ao & 16384
	q = ao
	c = an
	goto m
n:
	if G == 0 {
		goto F
	}
	u = 1
	ap = q & 16744448
	if ap == 0 {
		g = u
		goto a
	}
	H = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9 != 0 {
		L = u
		N = q
		O = H
		goto c
	}
	if ap == 32768 {
		g = u
		goto a
	}
	aq = int32(uint32(q)>>15) & 511
	if aq == 0 {
		g = u
		goto a
	}
	J = aq
	at = H
G:
	v = at + J<<2 - 4
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au != 0 {
		L = v
		N = K
		O = au
		goto c
	}
	av = K - 1
	if av != 0 {
		v = v - 4
		K = av
		goto H
	}
	g = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	P = L
	Q = N
	R = O
	goto o
I:
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		L = ar
		N = t
		O = I
		goto c
	}
	as = 1
	if t == as {
		g = as
		goto a
	}
	J = t
	at = I
	goto G
F:
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t != 0 {
		goto I
	}
	g = 1
	goto a
p:
	m.StepsLeft = b - 1
	bb = Fn7674(m, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ac = d
		ad = k
		ae = p
		af = P
		ag = Q
		ah = R
		ai = 0
		goto b
	}
	S = bb
	goto q
r:
	ax = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	ay = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&ay != 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&8192 != 0 {
		goto K
	}
	V = -1
L:
	if U&16384 == 0 {
		goto M
	}
	W = int32(uint32(U)>>15) & 511
	X = V
	e = i + 12
f:
	l = W << 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(e+l) {
		goto O
	}
P:
	aB = 0
	if l == aB {
		goto Q
	}
	if l != 0 {
		goto R
	}
	w = 0
S:
	f = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f+e-1))))
	if bh != 0 {
		goto U
	}
	aC = f - 1
	if aC != 0 {
		f = aC
		goto T
	}
	x = 0
g:
	aD = 8 - x
	if aD == 0 {
		n = w
		goto d
	}
	base.MemoryFill(m, x+c, int32(0), aD)
	n = w
d:
	aE = 31
	aF = n >> (uint(aE) % 32)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(uint32(n) >> (uint(aE) % 32))
	y = aH
	r = base.B2i32(1 < uint32(aF^n-aF)) | base.B2i32(7 < uint32(aG))
	z = aG
	A = base.B2i32(aH == k)
	goto s
J:
	az = 1
	T = i >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i>>(uint(az)%32) ^ T - T
	W = ay
	X = T | az
	e = c + 8
	goto f
K:
	V = 1
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(i+16)))
	W = be
	X = V
	e = bf
	goto f
O:
	aA = l - 4
	bg = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	if bg == 0 {
		l = aA
		goto N
	}
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	n = aB
	goto d
R:
	w = X
	goto S
V:
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	n = w << 1
	goto d
U:
	if 8 < uint32(f) {
		goto V
	}
	if f == 0 {
		x = f
		goto g
	}
	base.MemoryCopy(m, c, e, f)
	x = f
	goto g
t:
	if A != 0 {
		C = d
		D = r
		goto y
	}
	aI = base.B2i32(r == 0)
	if r == 0 {
		E = d
		Z = aI
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[36]))
	B = bj
	Y = aI
	goto u
v:
	m.StepsLeft = b - 1
	Fn5083(m, B, 25252709, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bl = m.G1
	if bl == aJ {
		ac = B
		ad = k
		ae = y
		af = Y
		ag = z
		ah = A
		ai = aJ
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = base.B2i32(D == 0)
	if D == 0 {
		E = C
		Z = bo
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bp&32 != 0 {
		goto W
	}
	aK = -1
X:
	g = aK
	goto a
W:
	aK = 1
	goto X
A:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = k ^ y
	ab = z<<27 | int32(uint32(aL)>>5)
	F = aL & 31
	goto B
C:
	m.StepsLeft = b - 1
	bs = Fn4315(m, E, aa, ab, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ac = E
		ad = aa
		ae = ab
		af = F
		ag = z
		ah = A
		ai = 2
		goto b
	}
	aM = bs
	goto D
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn4362(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, r, bx, by, bz, bA, bB, bC, aO, O, x int32
	var aP, n, aQ, bD, bE, bF, bG, bH, bI, bJ, c, bK, bL, aR, bM, bN int32
	var P, y, Q, bO, bP, aS, aT, R, bQ, bR, bS, bT, bU, s, bV, bW int32
	var bX, bY, bZ, b0, o, z, S, aU, aV, ao, b1, b2, b3, b4, b5, b6 int32
	var b7, A, b8, b9, aW, ca, cb, ap, t, cc, cd, T, ce, aX, cf, cg int32
	var B, ch, ci, C, cj, ck, aY, cl, U, cm, cn, co, aq, cp, cq, cr int32
	var V, W, X, Y, Z, cs, ct, cu, cv, cw, cx, u, cy, cz, cA, cB int32
	var cC, cD, cE, cF, D, cG, ar, cH, cI, cJ, cK, cL, as, cM, cN, cO int32
	var aa, at, au, cP, cQ, cR, cS, cT, cU, cV, cW, aZ, a0, cX, cY, a1 int32
	var cZ, c0, c1, c2, c3, c4, c5, av, c6, c7, c8, a2, a3, c9, d, da int32
	var db, dc, v, dd, de, df, dg, E, dh, aw, di, dj, dk, dl, dm, ax int32
	var dn, do, dp, ab, ay, az, dq, dr, ds, dt, du, dv, dw, dx, a4, a5 int32
	var dy, dz, a6, dA, dB, dC, dD, dE, dF, dG, aA, dH, dI, dJ, a7, dK int32
	var e, dL, dM, dN, F, dO, dP, dQ, dR, dS, G, H, dT, a8, dU, dV int32
	var dW, aB, dX, ac, dY, a9, dZ, d0, d1, d2, d3, ad, d4, d5, d6, d7 int32
	var ae, p, af, ba, d8, d9, ea, eb, ec, ed, ee, aC, ef, eg, bb, I int32
	var eh, bc, ei, ej, ek, el, aD, em, en, bd, aE, eo, aF, ep, eq, er int32
	var be, bf, bg, es, et, eu, ev, ew, ex, ag, ey, ez, eA, eB, eC, eD int32
	var eE, J, k, eF, bh, eG, eH, eI, aG, eJ, K, eK, bi, eL, eM, eN int32
	var eO, eP, ah, eQ, eR, eS, eT, ai, q, aj, bj, eU, eV, eW, eX, eY int32
	var eZ, e0, aH, e1, e2, bk, L, e3, bl, e4, e5, e6, e7, aI, e8, e9 int32
	var bm, aJ, fa, aK, fb, fc, fd, bn, bo, bp, fe, ff, fg, fh, fi, fj int32
	var ak, fk, fl, fm, fn, fo, fp, fq, N, fr, bq, aL, fs, ft, fu, al int32
	var fv, fw, fx, am, an, fy, fz, fA, br, fB, fC, fD, aM, aN, fE, fF int32
	var fG, fH, f, g, h, i, j, fI, fJ, fK, fL, fM, fN, w, fO, fP int32
	var fQ int32
	_, _, _ = ep, fb, fF
	l = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	aO = l
	O = l
	x = l
	aP = l
	n = l
	aQ = l
o:
	bD = m.G1
	if bD == 2 {
		goto p
	}
	c = l
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	P = aO
	y = aP
	Q = aQ
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
u:
	bP = m.G1
	aS = 0
	if base.B2i32(bP == aS)|base.B2i32(c == aS) != 0 {
		goto v
	}
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
d:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	D = P
z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 1) != 0 {
		goto A
	}
	d = O
B:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
	v = x
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	E = D
F:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
	e = v
H:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
	F = E
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	G = F
	H = n
L:
	dT = m.G1
	if G != 0 {
		goto M
	}
	a8 = 1
N:
	if a8 != 0 {
		goto O
	}
	ac = G
P:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	J = ac
	k = H
T:
	eF = m.G1
	if J != 0 {
		goto U
	}
	bh = 1
V:
	if bh != 0 {
		goto W
	}
	K = J
X:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 8) != 0 {
		goto Y
	}
Z:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(c == 9) != 0 {
		goto aa
	}
	N = d
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	aL = K
ad:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(c == 10) != 0 {
		goto ae
	}
	al = N
af:
	fv = m.G1
	if fv == 0 {
		goto ag
	}
	am = aL
	an = al
ah:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 11) != 0 {
		goto ai
	}
	br = am
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	aM = br
	aN = an
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 12) != 0 {
		goto am
	}
an:
	fH = m.G1
	if fH == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = bx
	O = bC
	x = by
	aP = bz
	n = bA
	aQ = bB
	goto o
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = Q
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	m.StepsLeft = b
	return
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c = bJ
	goto q
r:
	bL = m.G0
	aR = bL - 16
	m.G0 = aR
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	P = bN
	y = aR
	Q = bM
	goto s
t:
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 27874240
	goto u
v:
	aT = 2
	R = 0
	bQ = m.G1
	if bQ == aT {
		goto aq
	}
	o = aT
	z = 25347875
	S = y
	aU = R
	aV = R
	ao = R
ar:
	b1 = m.G1
	if b1 == 2 {
		goto as
	}
	A = R
at:
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	ap = aU
	t = aV
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	T = ap
ax:
	ce = m.G1
	aX = 0
	if base.B2i32(ce == aX)|base.B2i32(A == aX) != 0 {
		goto ay
	}
	B = T
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	C = ao
aB:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(A == 1) != 0 {
		goto aC
	}
	U = z
aD:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(A == 2) != 0 {
		goto aE
	}
	aq = o
aF:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(A == 3) != 0 {
		goto aG
	}
c:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
e:
	cB = m.G1
	if cB == 1 {
		f = P
		g = O
		h = x
		i = n
		j = 0
		goto a
	}
	goto w
aq:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 24
	bU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bV
	z = b0
	S = bW
	aU = bX
	aV = bY
	ao = bZ
	goto ar
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Z
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	goto e
as:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	A = b7
	goto at
au:
	b9 = m.G0
	aW = b9 - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	ca = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ap = base.B2i32(cb == 2)
	t = aW
	goto av
aw:
	if ap != 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, _consts[40]))
	if int32(uint32(cd)>>(uint(o)%32))&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S
	T = t + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cf = Fn11149(m, T)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		V = o
		W = z
		X = T
		Y = ao
		Z = 0
		goto b
	}
	B = cf
	goto az
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(t)+12))
	C = ci
	goto aB
aC:
	m.StepsLeft = b - 1
	ck = Fn5091(m, 0, B, C, z, S)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cl = m.G1
	if cl == aY {
		V = o
		W = z
		X = B
		Y = C
		Z = aY
		goto b
	}
	U = ck
	goto aD
aE:
	m.StepsLeft = b - 1
	cn = Fn5097(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		V = o
		W = U
		X = B
		Y = C
		Z = 2
		goto b
	}
	aq = cn
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5096(m, U, aq)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		V = aq
		W = U
		X = B
		Y = C
		Z = 3
		goto b
	}
	goto c
aH:
	m.G0 = t + 16
	goto e
x:
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cD)
	goto d
y:
	cF = *(*int32)(unsafe.Add(a, _consts[39]))
	D = cF
	goto z
A:
	ar = 0
	cH = m.G1
	if cH == 2 {
		goto aI
	}
	aa = ar
	at = ar
	au = D
aJ:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	aZ = ar
aL:
	if base.B2i32(cP == 0)|base.B2i32(aZ == 0) != 0 {
		goto aM
	}
	a1 = aa
aN:
	cZ = m.G1
	if cZ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	c9 = m.G1
	if c9 == a3 {
		f = D
		g = O
		h = x
		i = n
		j = a3
		goto a
	}
	d = a2
	goto B
aI:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	cN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aa = cM
	at = cN
	au = cO
	goto aJ
aP:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aa
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	a2 = 0
	goto f
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aZ = cW
	goto aL
aM:
	a0 = 0
	m.StepsLeft = b - 1
	cX = Fn7659(m, aa, at, au, a0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aP
	}
	a1 = cX
	goto aN
aO:
	a2 = a1
	goto f
C:
	m.StepsLeft = b - 1
	db = Fn4355(m, d)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		f = D
		g = d
		h = x
		i = n
		j = 2
		goto a
	}
	v = db
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(v+74))) = uint8(de)
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(v+72))) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, _consts[39]))
	E = dg
	goto F
G:
	aw = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	ab = aw
	ay = aw
	az = E
aR:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aS
	}
	a4 = aw
aT:
	if base.B2i32(dq == 0)|base.B2i32(a4 == 0) != 0 {
		goto aU
	}
	a6 = ab
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dK = m.G1
	if dK == 1 {
		f = E
		g = d
		h = v
		i = n
		j = 3
		goto a
	}
	e = a7
	goto H
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	do = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ab = dn
	ay = do
	az = dp
	goto aR
aX:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a5
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	a7 = 0
	goto g
aS:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a4 = dx
	goto aT
aU:
	a5 = 0
	m.StepsLeft = b - 1
	dy = Fn7659(m, ab, ay, az, a5)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aX
	}
	a6 = dy
	goto aV
aW:
	a7 = a6
	goto g
I:
	m.StepsLeft = b - 1
	dM = Fn4355(m, e)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = E
		g = d
		h = e
		i = n
		j = 4
		goto a
	}
	F = dM
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(F+74))) = uint8(dP)
	dQ = 256
	*(*uint16)(unsafe.Add(a, uint32(F+72))) = uint16(dQ)
	dR = *(*int32)(unsafe.Add(a, _consts[39]))
	dS = *(*int32)(unsafe.Add(a, _consts[41]))
	G = dS
	H = dR
	goto L
M:
	a8 = dT
	goto N
O:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 5) != 0 {
		goto aY
	}
	aB = G
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
a1:
	ac = aB
	goto P
aY:
	m.StepsLeft = b - 1
	dV = Fn9997(m, 25307020, 4)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		f = G
		g = d
		h = e
		i = H
		j = 5
		goto a
	}
	aB = dV
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[41])) = aB
	goto a1
Q:
	a9 = 0
	dZ = m.G1
	if dZ == 2 {
		goto a2
	}
	ae = H
	p = ac
	af = d
	ba = a9
a3:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	aC = a9
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	I = ba
a7:
	eh = m.G1
	bc = 0
	if base.B2i32(eh == bc)|base.B2i32(aC == bc) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
	aD = af
bb:
	em = m.G1
	if em == 0 {
		goto bc
	}
	aE = p
bd:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aC == 1) != 0 {
		goto be
	}
h:
	er = m.G1
	if er == 0 {
		goto bf
	}
i:
	eB = m.G1
	if eB == 1 {
		f = ac
		g = d
		h = e
		i = H
		j = 6
		goto a
	}
	goto R
a2:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 16
	d3 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = d4
	p = d5
	af = d6
	ba = d7
	goto a3
j:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bg
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = I
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	goto i
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aC = ee
	goto a5
a6:
	eg = m.G0
	bb = eg - 16
	m.G0 = bb
	I = bb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn10745(m, ae, p, af)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		be = p
		bf = af
		bg = 0
		goto j
	}
	goto a9
ba:
	ek = *(*int32)(unsafe.Add(a, _consts[37]))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+200))))
	aD = base.B2i32(el&1 == 0)
	goto bb
bc:
	if aD != 0 {
		goto h
	}
	if p&1 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	en = Fn10005(m, p)
	a = m.M
	b = m.StepsLeft
	bd = en
bh:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bd
	aE = I + 12
	goto bd
bg:
	bd = p<<8 | 14
	goto bh
be:
	aF = 1
	m.StepsLeft = b - 1
	ep = Fn10969(m, ae, 2929, aF, aE)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == aF {
		be = aE
		bf = aD
		bg = aF
		goto j
	}
	goto h
bf:
	m.G0 = I + 16
	goto i
S:
	eD = *(*int32)(unsafe.Add(a, _consts[39]))
	eE = *(*int32)(unsafe.Add(a, _consts[42]))
	J = eE
	k = eD
	goto T
U:
	bh = eF
	goto V
W:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 7) != 0 {
		goto bi
	}
	aG = J
bj:
	eJ = m.G1
	if eJ == 0 {
		goto bk
	}
bl:
	K = aG
	goto X
bi:
	m.StepsLeft = b - 1
	eH = Fn9997(m, 25315616, 4)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		f = J
		g = d
		h = e
		i = k
		j = 7
		goto a
	}
	aG = eH
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[42])) = aG
	goto bl
Y:
	bi = 0
	eL = m.G1
	if eL == 2 {
		goto bm
	}
	ai = k
	q = K
	aj = e
	bj = bi
bn:
	eU = m.G1
	if eU == 2 {
		goto bo
	}
	aH = bi
bp:
	e1 = m.G1
	if e1 == 0 {
		goto bq
	}
	L = bj
br:
	e3 = m.G1
	bl = 0
	if base.B2i32(e3 == bl)|base.B2i32(aH == bl) != 0 {
		goto bs
	}
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	aI = aj
bv:
	e8 = m.G1
	if e8 == 0 {
		goto bw
	}
	aJ = q
bx:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aH == 1) != 0 {
		goto by
	}
k:
	fd = m.G1
	if fd == 0 {
		goto bz
	}
l:
	fn = m.G1
	if fn == 1 {
		f = K
		g = d
		h = e
		i = k
		j = 8
		goto a
	}
	goto Z
bm:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = eQ
	q = eR
	aj = eS
	bj = eT
	goto bn
m:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bp
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = L
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	goto l
bo:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aH = e0
	goto bp
bq:
	e2 = m.G0
	bk = e2 - 16
	m.G0 = bk
	L = bk
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10745(m, ai, q, aj)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bn = q
		bo = aj
		bp = 0
		goto m
	}
	goto bt
bu:
	e6 = *(*int32)(unsafe.Add(a, _consts[37]))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+200))))
	aI = base.B2i32(e7&1 == 0)
	goto bv
bw:
	if aI != 0 {
		goto k
	}
	if q&1 != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	e9 = Fn10005(m, q)
	a = m.M
	b = m.StepsLeft
	bm = e9
bB:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bm
	aJ = L + 12
	goto bx
bA:
	bm = q<<8 | 14
	goto bB
by:
	aK = 1
	m.StepsLeft = b - 1
	fb = Fn10969(m, ai, 2929, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aK {
		bn = aJ
		bo = aI
		bp = aK
		goto m
	}
	goto k
bz:
	m.G0 = L + 16
	goto l
aa:
	m.StepsLeft = b - 1
	fp = Fn4355(m, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = K
		g = d
		h = e
		i = k
		j = 9
		goto a
	}
	N = fp
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[43])) = N
	bq = Q + 228
	*(*int32)(unsafe.Add(a, uint32(bq))) = N
	aL = bq
	goto ad
ae:
	m.StepsLeft = b - 1
	ft = Fn4355(m, e)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = aL
		g = N
		h = e
		i = k
		j = 10
		goto a
	}
	al = ft
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[44])) = al
	*(*int32)(unsafe.Add(a, uint32(Q+232))) = al
	fw = *(*int32)(unsafe.Add(a, _consts[43]))
	fx = *(*int32)(unsafe.Add(a, _consts[45]))
	am = fx
	an = fw
	goto ah
ai:
	m.StepsLeft = b - 1
	fz = Fn4363(m, am, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		f = am
		g = an
		h = e
		i = k
		j = 11
		goto a
	}
	br = fz
	goto aj
ak:
	fC = *(*int32)(unsafe.Add(a, _consts[44]))
	fD = *(*int32)(unsafe.Add(a, _consts[45]))
	aM = fD
	aN = fC
	goto al
am:
	m.StepsLeft = b - 1
	fF = Fn4363(m, aM, aN)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = aM
		g = aN
		h = e
		i = k
		j = 12
		goto a
	}
	goto an
ao:
	m.G0 = y + 16
	goto ap
}
func Fn4462(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var d, aO, aP, N, D, E, z, O, A, ca, cb, cc, cd, ce, cf, cg int32
	var h, ch, ci, P, aQ, ah, c, cj, aR, ai, ck, cl, cm, cn, co, aS int32
	var cp, cq, aj, ak, cr, cs, ct, cu, cv, cw, cx, al, cy, aT, cz, cA int32
	var am, cB, cC, aU, cD, B, cE, aV, aW, cF, cG, cH, cI, cJ, cK, aX int32
	var cL, cM, cN, aY, cO, F, cP, cQ, an, cR, cS, ao, cT, aZ, cU, e int32
	var i, cV, a0, cW, cX, ap, Q, cY, a1, a2, a3, G, R, S, a4, a5 int32
	var cZ, a6, T, H, c0, a7, c1, c2, c3, c4, a8, I, c5, a9, U, ba int32
	var bb, bc, bd, aq, x, k, l, y, c6, ar, c7, as, c8, be, c9, V int32
	var da, bf, db, dc, dd, de, df, bg, dg, dh, W, bh, di, dj, dk, dl int32
	var dm, dn, do, bi, dp, dq, at, dr, bj, ds, dt, bk, du, dv, dw, dx int32
	var dy, dz, dA, bl, dB, dC, dD, bm, dE, au, dF, bn, X, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, Y, dO, dP, dQ, dR, dS, dT, dU, dV, bo, dW int32
	var dX, bp, dY, dZ, d0, d1, d2, d3, bq, d4, d5, d6, d7, d8, br, d9 int32
	var C, ea, eb, bs, ec, ed, bt, ee, av, ef, aw, bu, ax, bv, eg, Z int32
	var eh, ay, ei, ej, bw, ek, el, aa, n, em, bx, en, eo, az, aA, by int32
	var bz, bA, J, ab, ac, bB, bC, ep, bD, ad, K, eq, bE, er, es, et int32
	var eu, bF, L, ev, bG, ae, bH, bI, bJ, bK, aB, aC, aD, aE, aF, ew int32
	var aG, ex, aH, bL, aI, bM, ey, af, ez, aJ, eA, eB, bN, eC, aK, eD int32
	var bO, eE, bP, eF, eG, eH, eI, eJ, bQ, eK, eL, aL, ag, eM, eN, eO int32
	var eP, eQ, eR, eS, bR, eT, eU, bS, eV, bT, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bU, e4, e5, e6, e7, e8, e9, aM, fa, aN, fb, bV, fc, o int32
	var p, q, r, s, t, u, v, w, fd, fe, ff, fg, fh, fi, j, fj int32
	var fk, fl int32
	var fm int64
	f = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	d = l0
	aO = f
	aP = f
	N = f
	D = f
	E = f
	z = f
	O = f
	A = f
k:
	ca = m.G1
	if ca == 2 {
		goto l
	}
	h = f
m:
	ch = m.G1
	if ch == 0 {
		goto n
	}
	ah = aO
	c = aP
o:
	cj = m.G1
	aR = 0
	if base.B2i32(cj == aR)|base.B2i32(h == aR) != 0 {
		goto p
	}
	F = ah
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
s:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	ao = F
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	e = N
	i = O
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	a1 = ao
	a2 = D
	a3 = E
y:
	G = a1
	R = a2
	S = a3
	a4 = z
	a5 = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	T = a4
	H = a5
B:
	c0 = m.G1
	a7 = 0
	if H&base.B2i32(c0 == a7) == a7 {
		goto C
	}
	I = R
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	bb = G
	bc = S
	bd = T
F:
	aq = bb
	x = I
	k = bc
	l = bd
	y = H
b:
	c6 = m.G1
	if c6 == 0 {
		goto G
	}
	V = aq
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	au = V
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	X = au
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	C = X
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
P:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	bt = d
R:
	ee = m.G1
	if ee == 0 {
		goto S
	}
	aa = bt
	n = e
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	by = C
	bz = x
	bA = k
V:
	J = by
	ab = bz
	ac = bA
	bB = l
	bC = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto X
	}
	ad = bB
	K = bC
Y:
	eq = m.G1
	if K != 0 {
		goto Z
	}
	bE = 1
aa:
	if bE != 0 {
		goto ab
	}
	L = ab
ac:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
	bI = J
	bJ = ac
	bK = ad
ae:
	aB = bI
	aC = L
	aD = bJ
	aE = bK
	aF = K
c:
	ew = m.G1
	if ew == 0 {
		goto af
	}
	aK = aa
ag:
	eD = m.G1
	if aK != 0 {
		goto ah
	}
	bO = 1
ai:
	if bO != 0 {
		goto aj
	}
ak:
	e9 = m.G1
	if e9 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b1
	aO = b9
	aP = b2
	N = b3
	D = b4
	E = b5
	z = b6
	O = b7
	A = b8
	goto k
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = w
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
	m.StepsLeft = b
	return 0
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto m
n:
	ci = m.G0
	P = ci - 16
	m.G0 = P
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aQ
	fm = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(P))) = fm
	ah = aQ
	c = P
	goto o
p:
	ai = 0
	ck = m.G1
	if ck == 2 {
		goto am
	}
	aj = ai
	ak = ai
an:
	cr = m.G1
	if cr == 2 {
		goto ao
	}
	al = ai
ap:
	cy = m.G1
	aT = 0
	if base.B2i32(cy == aT)|base.B2i32(al == aT) != 0 {
		goto aq
	}
	am = ak
ar:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(al == 1) != 0 {
		goto as
	}
	B = aj
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		o = d
		p = ah
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = 0
		goto a
	}
	F = aY
	goto q
am:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aj = cp
	ak = cq
	goto an
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aj
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aY = 0
	goto d
ao:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	al = cx
	goto ap
aq:
	m.StepsLeft = b - 1
	cz = Fn5822(m, 48)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aV = ak
		aW = 0
		goto e
	}
	am = cz
	goto ar
as:
	m.StepsLeft = b - 1
	cC = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cD = m.G1
	if cD == aU {
		aV = am
		aW = aU
		goto e
	}
	B = cC
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27868112
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	aY = B
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto s
t:
	an = 1
	m.StepsLeft = b - 1
	cR = Fn9437(m, F, d, an)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == an {
		o = d
		p = F
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = an
		goto a
	}
	ao = cR
	goto u
v:
	aZ = d + 56
	cU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = cU
	i = aZ
	goto w
x:
	switch e {
	case 0, 6:
		aq = ao
		x = D
		k = E
		l = z
		y = A
		goto b
	default:
	}
	a0 = e + 12
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cW&4 != 0 {
		goto av
	}
	ap = a0
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cY = base.B2i32(Q == 0)
	if Q == 0 {
		aq = ap
		x = Q
		k = cY
		l = z
		y = A
		goto b
	}
	a1 = ap
	a2 = Q
	a3 = 0
	goto y
av:
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	ap = cX
	goto aw
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	T = a6
	H = base.B2i32(a6 == 0)
	goto B
C:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 != 0 {
		goto az
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a8 = c4
aA:
	I = a8
	goto D
ax:
	m.StepsLeft = b - 1
	Fn4463(m, T, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		o = d
		p = G
		q = e
		r = R
		s = S
		t = T
		u = i
		v = H
		w = 2
		goto a
	}
	goto ay
az:
	a8 = R
	goto aA
E:
	a9 = G + 4
	U = S + 1
	ba = base.B2i32(uint32(U) < uint32(I))
	if uint32(U) < uint32(I) {
		G = a9
		R = I
		S = U
		a4 = ba
		a5 = H
		goto z
	}
	bb = a9
	bc = U
	bd = ba
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 5 <= uint32(as) {
		goto aB
	}
	be = 0
aC:
	m.StepsLeft = b - 1
	Fn5847(m, c7, int32(int64(be)+int64(int32(12)<<(uint(as)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, ar, 24)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = c9
	goto H
aB:
	c8 = *(*int32)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[48])))
	be = c8 << 2
	goto aC
I:
	bf = 0
	db = m.G1
	if db == 2 {
		goto aD
	}
	W = V
	bh = bf
aE:
	di = m.G1
	if di == 2 {
		goto aF
	}
	bi = bf
aG:
	dp = m.G1
	if dp == 0 {
		goto aH
	}
	at = bh
aI:
	dr = m.G1
	bj = 0
	if base.B2i32(dr == bj)|base.B2i32(bi == bj) != 0 {
		goto aJ
	}
	bk = W
aK:
	du = m.G1
	if du == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dE = m.G1
	if dE == 1 {
		o = d
		p = V
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 3
		goto a
	}
	au = bm
	goto J
aD:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bg)))
	dh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	W = dg
	bh = dh
	goto aE
aM:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = W
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = at
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bm = 0
	goto f
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bi = do
	goto aG
aH:
	dq = *(*int32)(unsafe.Add(a, _consts[49]))
	at = dq
	goto aI
aJ:
	m.StepsLeft = b - 1
	ds = Fn4011(m, at, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aM
	}
	bk = ds
	goto aK
aL:
	bm = bk
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	X = bn + 1
	goto L
M:
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	Y = X
aO:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aP
	}
	bo = 0
aQ:
	if base.B2i32(dO == 0)|base.B2i32(bo == 0) != 0 {
		goto aR
	}
	bp = Y
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		o = d
		p = X
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 4
		goto a
	}
	C = br
	goto N
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	Y = dN
	goto aO
aU:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bq
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Y
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bq
	br = 0
	goto g
aP:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bo = dV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dW = Fn9420(m, 27868112, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aU
	}
	bp = dW
	goto aS
aT:
	br = bp
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	goto P
Q:
	bs = 1
	m.StepsLeft = b - 1
	ec = Fn9437(m, C, d, bs)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bs {
		o = d
		p = C
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 5
		goto a
	}
	bt = ec
	goto R
S:
	av = 0
	ef = m.G0
	aw = ef - 16
	m.G0 = aw
	bu = *(*int32)(unsafe.Add(a, _consts[34]))
	if bu == av {
		goto aV
	}
	Z = bu
aW:
	if Z != 0 {
		goto aX
	}
aY:
	ay = Z
h:
	m.StepsLeft = b - 1
	ei = Fn5629(m, ay)
	a = m.M
	b = m.StepsLeft
	bw = ei
aZ:
	ek = *(*int32)(unsafe.Add(a, uint32(bw+712)))
	m.G0 = aw + 16
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = ek
	n = el
	goto T
a0:
	ej = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	bw = ej
	goto aZ
aV:
	m.StepsLeft = b - 1
	ax = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	if ax == 0 {
		ay = av
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if bv == 0 {
		ay = av
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	Z = eg
	goto aW
aX:
	eh = *(*int32)(unsafe.Add(a, _consts[50]))
	if eh == 0 {
		goto a0
	}
	goto aY
U:
	switch n {
	case 0, 6:
		aB = C
		aC = x
		aD = k
		aE = l
		aF = i
		goto c
	default:
	}
	bx = n + 12
	en = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if en&4 != 0 {
		goto a1
	}
	az = bx
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aA == 0 {
		aB = az
		aC = aA
		aD = k
		aE = l
		aF = i
		goto c
	}
	by = az
	bz = aA
	bA = 0
	goto V
a1:
	eo = *(*int32)(unsafe.Add(a, uint32(bx)))
	az = eo
	goto a2
X:
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = bD
	K = base.B2i32(bD == 0)
	goto Y
Z:
	bE = eq
	goto aa
ab:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 6) != 0 {
		goto a3
	}
a4:
	et = m.G1
	if et != 0 {
		goto a5
	}
	eu = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bF = eu
a6:
	L = bF
	goto ac
a3:
	m.StepsLeft = b - 1
	Fn4463(m, ad, c)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = aa
		p = J
		q = n
		r = ab
		s = ac
		t = ad
		u = K
		v = y
		w = 6
		goto a
	}
	goto a4
a5:
	bF = ab
	goto a6
ad:
	bG = J + 4
	ae = ac + 1
	bH = base.B2i32(uint32(ae) < uint32(L))
	if uint32(ae) < uint32(L) {
		J = bG
		ab = L
		ac = ae
		bB = bH
		bC = K
		goto W
	}
	bI = bG
	bJ = ae
	bK = bH
	goto ae
af:
	aG = 0
	ex = m.G0
	aH = ex - 16
	m.G0 = aH
	bL = *(*int32)(unsafe.Add(a, _consts[34]))
	if bL == aG {
		goto a7
	}
	af = bL
a8:
	if af != 0 {
		goto a9
	}
ba:
	aJ = af
i:
	m.StepsLeft = b - 1
	eA = Fn5629(m, aJ)
	a = m.M
	b = m.StepsLeft
	bN = eA
bb:
	eC = *(*int32)(unsafe.Add(a, uint32(bN+712)))
	m.G0 = aH + 16
	aK = base.B2i32(eC == aa)
	goto ag
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(af+328)))
	bN = eB
	goto bb
a7:
	m.StepsLeft = b - 1
	aI = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aI
	if aI == 0 {
		aJ = aG
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if bM == 0 {
		aJ = aG
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	af = ey
	goto a8
a9:
	ez = *(*int32)(unsafe.Add(a, _consts[50]))
	if ez == 0 {
		goto bc
	}
	goto ba
ah:
	bO = eD
	goto ai
aj:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 7) != 0 {
		goto bd
	}
be:
	e8 = m.G1
	if e8 == 0 {
		goto bf
	}
	goto ak
bd:
	bP = 0
	eF = m.G1
	if eF == 2 {
		goto bg
	}
	aL = 25190589
	ag = bP
bh:
	eM = m.G1
	if eM == 2 {
		goto bi
	}
	bR = bP
bj:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
bl:
	eV = m.G1
	bT = 0
	if base.B2i32(eV == bT)|base.B2i32(bR == bT) != 0 {
		goto bm
	}
bn:
	eX = m.G1
	if eX == 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 1 {
		o = aK
		p = aB
		q = n
		r = aC
		s = aD
		t = aE
		u = aF
		v = y
		w = 7
		goto a
	}
	goto be
bg:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eL = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aL = eK
	ag = eL
	goto bh
bq:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ag
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	goto bp
bi:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bR = eS
	goto bj
bk:
	eU = m.G0
	bS = eU - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = ag
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5111(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bq
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if 5 <= uint32(aN) {
		goto br
	}
	bV = 0
bs:
	m.StepsLeft = b - 1
	Fn5847(m, fa, int32(int64(bV)+int64(int32(12)<<(uint(aN)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, aM, 24)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return fc
br:
	fb = *(*int32)(unsafe.Add(a, uint32(aN<<3)+uint32(_consts[48])))
	bV = fb << 2
	goto bs
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, c, d, n int32
	var aH, aI, aJ, bG, bH, bI, bJ, bK, bL, bM, e, bN, bO, aK, ad, r int32
	var o, bP, H, bQ, aL, aM, bR, I, bS, aN, bT, f, aO, bU, ae, bV int32
	var bW, af, bX, bY, ag, J, ah, bZ, aP, b0, b1, aQ, s, p, b2, K int32
	var b3, b4, aR, b5, A, b6, b7, aS, v, ai, b8, b9, L, ca, N, cb int32
	var B, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, P, aT, aU, aV, cl int32
	var cm, cn, co, cp, cq, cr, aW, cs, ct, aj, aX, aY, aZ, a0, a1, cu int32
	var Q, cv, a2, R, a3, S, cw, a4, cx, a5, a6, a7, a8, a9, cy, ak int32
	var al, cz, ba, am, cA, cB, cC, cD, cE, cF, cG, cH, T, cI, cJ, cK int32
	var cL, t, cM, C, cN, cO, an, cP, cQ, cR, cS, cT, ao, cU, cV, cW int32
	var U, ap, bb, cX, cY, cZ, c0, c1, c2, c3, bc, c4, c5, w, c6, bd int32
	var c7, c8, aq, c9, da, db, dc, dd, de, df, ar, dg, dh, di, be, dj int32
	var x, dk, dl, V, y, dm, bf, dn, do, dp, dq, dr, as, ds, dt, du int32
	var W, at, au, dv, dw, dx, dy, dz, dA, dB, dC, bg, dD, dE, bh, dF int32
	var dG, dH, dI, dJ, dK, dL, av, dM, dN, dO, bi, dP, aw, dQ, X, dR int32
	var ax, dS, bj, ay, az, bk, dT, D, dU, dV, Y, dW, dX, E, dY, dZ int32
	var d0, aA, d1, bl, Z, F, d2, d3, aa, d4, d5, d6, bm, aB, aC, aD int32
	var d7, d8, ab, bn, d9, bo, ea, eb, ec, ed, ee, ef, eg, aE, eh, ei int32
	var ej, ek, el, em, en, eo, bp, ep, eq, bq, er, es, et, eu, ev, ew int32
	var ex, br, ey, ez, eA, eB, eC, bs, eD, ac, eE, eF, aF, eG, eH, eI int32
	var eJ, eK, eL, q, eM, bt, eN, eO, aG, eP, bu, eQ, g, h, i, j int32
	var k, l, eR, eS, eT, eU, eV, eW, z, eX, eY, eZ int32
	_ = eH
	G = 0
	bv = m.G1
	if bv == 2 {
		goto o
	}
	c = l0
	d = l1
	n = l2
	aH = G
	aI = G
	aJ = G
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	e = G
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	ad = aH
	r = aI
	o = aJ
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	H = ad
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	J = H
	ah = r
x:
	bZ = m.G1
	aP = 0
	if base.B2i32(bZ == aP)|base.B2i32(e == aP) != 0 {
		goto y
	}
	aQ = J
z:
	s = aQ
	p = ah
b:
	b2 = m.G1
	if b2 != 0 {
		goto A
	}
	K = 0
B:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	A = p
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	aS = K
F:
	v = aS
	ai = A
e:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	L = ai
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	N = L
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
L:
	t = N
M:
	cM = m.G1
	if cM != 0 {
		goto N
	}
	C = base.B2i32(d != 2)
O:
	cN = m.G1
	if cN == 0 {
		goto P
	}
Q:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	x = C
S:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	V = n
	y = v
U:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	aw = V
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	E = aw
Y:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aA = x
aa:
	d1 = m.G1
	if d1 == 0 {
		aB = aA
		aC = E
		aD = y
		goto ab
	}
	bl = aA
	Z = E
	F = y
ac:
	d2 = m.G1
	if d2 == 0 {
		goto ad
	}
	aa = bl
ae:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	bm = aa
ag:
	aB = bm
	aC = Z
	aD = F
ab:
	d7 = m.G1
	d8 = m.G1
	if d8 != 0 {
		goto ah
	}
	ab = base.B2i32(c != 28503252)
ai:
	if ab != 0 {
		goto aj
	}
	bn = 1
ak:
	if bn != 0 {
		goto al
	}
am:
	eK = m.G1
	if eK == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
o:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bA
	d = bF
	n = bB
	aH = bC
	aI = bD
	aJ = bE
	goto p
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = l
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = b
	return
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto r
s:
	bO = m.G0
	aK = bO - 16
	m.G0 = aK
	ad = 0
	r = base.B2i32(d == 2)
	o = aK
	goto t
u:
	if r != 0 {
		v = ad
		ai = r
		goto e
	}
	H = base.B2i32(d == 0)
	goto v
w:
	if H != 0 {
		s = H
		p = r
		goto b
	}
	aL = d & 3
	if aL != 0 {
		s = aL
		p = r
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = base.B2i32(aM&31 != 12)
	if aM&31 != 12 {
		s = bR
		p = r
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = base.B2i32(I&-2 != 27751248)
	if I&-2 != 27751248 {
		s = bS
		p = I
		goto b
	}
	aN = d + 20
	if I&1 == 0 {
		goto ap
	}
	f = aN
aq:
	aO = 0
	if f != 0 {
		goto ar
	}
	ae = aO
as:
	bV = *(*int32)(unsafe.Add(a, _consts[52]))
	if ae < bV {
		goto at
	}
	af = aO
au:
	bX = base.B2i32(af != f)
	if af != f {
		s = f
		p = bX
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ag = *(*int32)(unsafe.Add(a, uint32(bY&16777215<<4)+uint32(_consts[53])))
	if ag != 0 {
		s = f
		p = ag
		goto b
	}
	J = f
	ah = ag
	goto x
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = bT
	goto aq
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = bU & 16777215
	goto as
at:
	bW = *(*int32)(unsafe.Add(a, uint32(ae<<4)+uint32(_consts[54])))
	af = bW
	goto au
y:
	m.StepsLeft = b - 1
	b0 = Fn4607(m, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = c
		h = d
		i = n
		j = J
		k = ah
		l = 0
		goto a
	}
	aQ = b0
	goto z
A:
	K = s
	goto B
C:
	m.StepsLeft = b - 1
	b4 = Fn4612(m, d)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b5 = m.G1
	if b5 == aR {
		g = c
		h = d
		i = n
		j = K
		k = p
		l = aR
		goto a
	}
	A = b4
	goto D
E:
	if A == 0 {
		v = K
		ai = A
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A+68)))
	aS = b7 & 16777215
	goto F
G:
	b9 = *(*int32)(unsafe.Add(a, _consts[34]))
	L = b9
	goto H
I:
	if L != 0 {
		t = L
		goto M
	}
	N = o + 12
	goto J
K:
	B = 0
	cc = m.G1
	if cc == 2 {
		goto av
	}
	P = N
	aT = B
	aU = B
	aV = B
aw:
	cl = m.G1
	if cl == 2 {
		goto ax
	}
	aW = B
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	a2 = B
	R = aT
	a3 = aU
	S = aV
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	al = a3
aC:
	cz = m.G1
	ba = 0
	if base.B2i32(cz == ba)|base.B2i32(aW == ba) != 0 {
		goto aD
	}
f:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
g:
	cL = m.G1
	if cL == 1 {
		g = c
		h = d
		i = n
		j = v
		k = N
		l = 2
		goto a
	}
	goto L
av:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ch
	aT = ck
	aU = ci
	aV = cj
	goto aw
aF:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = am
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(T))) = P
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = R
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto g
ax:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aW = cr
	goto ay
az:
	ct = m.G0
	aj = ct - 16
	m.G0 = aj
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	aY = *(*int32)(unsafe.Add(a, _consts[34]))
	if aY != 0 {
		Q = aY
		goto h
	}
	m.StepsLeft = b - 1
	aZ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if a1 == a0 {
		Q = a0
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	Q = cu
h:
	cv = *(*int32)(unsafe.Add(a, uint32(aX+44)))
	a2 = base.B2i32(Q != cv)
	R = aj
	a3 = Q
	S = aX
	goto aA
aB:
	if a2 == 0 {
		goto aG
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a6 != 0 {
		ak = a6
		goto i
	}
	m.StepsLeft = b - 1
	a7 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	if a9 == a8 {
		ak = a8
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	ak = cy
i:
	al = ak
	goto aC
aG:
	a4 = S + 48
	cx = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cx + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	goto f
aD:
	am = 0
	m.StepsLeft = b - 1
	Fn11488(m, al, S, am, am, P)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aF
	}
	goto f
aE:
	m.G0 = R + 16
	goto g
N:
	C = d
	goto O
P:
	if C != 0 {
		bl = C
		Z = n
		F = v
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967295
	goto Q
R:
	an = 0
	cP = m.G1
	if cP == 2 {
		goto aH
	}
	U = n
	ap = an
	bb = an
aI:
	cX = m.G1
	if cX == 2 {
		goto aJ
	}
	bc = an
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	w = bb
aM:
	c6 = m.G1
	bd = 0
	if base.B2i32(c6 == bd)|base.B2i32(bc == bd) != 0 {
		goto aN
	}
	aq = ap
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dj = m.G1
	if dj == 1 {
		g = c
		h = C
		i = n
		j = v
		k = t
		l = 3
		goto a
	}
	x = be
	goto S
aH:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	cV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	U = cU
	ap = cW
	bb = cV
	goto aI
aQ:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = U
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ap
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	be = 0
	goto j
aJ:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bc = c3
	goto aK
aL:
	m.StepsLeft = b - 1
	c5 = Fn12728(m, U)
	a = m.M
	b = m.StepsLeft
	w = c5 + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	c7 = Fn5822(m, w)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aQ
	}
	aq = c7
	goto aO
aP:
	if w == 0 {
		goto k
	}
	if w == 0 {
		goto k
	}
	base.MemoryCopy(m, aq, U, w)
k:
	be = aq
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	dl = *(*int32)(unsafe.Add(a, _consts[51]))
	V = dl
	y = o + 8
	goto U
V:
	bf = 0
	dn = m.G1
	if dn == 2 {
		goto aR
	}
	W = V
	at = y
	au = bf
aS:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aT
	}
	bg = bf
aU:
	if base.B2i32(dv == 0)|base.B2i32(bg == 0) != 0 {
		goto aV
	}
	bh = W
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
		g = c
		h = x
		i = V
		j = y
		k = t
		l = 4
		goto a
	}
	aw = bi
	goto W
aR:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	du = *(*int32)(unsafe.Add(a, uint32(as)+8))
	W = ds
	at = dt
	au = du
	goto aS
aY:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bi = 0
	goto l
aT:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bg = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn9448(m, W, at, au)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aY
	}
	bh = dD
	goto aW
aX:
	bi = bh
	goto l
X:
	if aw != 0 {
		goto aZ
	}
a0:
	dX = *(*int32)(unsafe.Add(a, _consts[51]))
	E = dX
	goto Y
aZ:
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dR = m.G0
	ax = dR - 16
	m.G0 = ax
	if X == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, _consts[37]))
	if dS != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn12744(m, X)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = ax + 16
	goto a0
a1:
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	if bj == 0 {
		goto a2
	}
	D = bj
a3:
	if D == 0 {
		Y = D
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, _consts[50]))
	if dU != 0 {
		Y = D
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5747(m, dV, X)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	dW = Fn5629(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, dW, X)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	m.StepsLeft = b - 1
	ay = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	az = 0
	if ay == az {
		Y = az
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bk == 0 {
		Y = az
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	D = dT
	goto a3
Z:
	m.StepsLeft = b - 1
	dZ = Fn9437(m, E, x, 2147483647)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = c
		h = x
		i = E
		j = y
		k = t
		l = 5
		goto a
	}
	aA = dZ
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = d3
	goto ae
af:
	m.StepsLeft = b - 1
	d5 = Fn9444(m, aa, Z, F, 2205)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = aa
		i = Z
		j = F
		k = t
		l = 6
		goto a
	}
	bm = d5
	goto ag
ah:
	ab = c
	goto ai
aj:
	bn = d7
	goto ak
al:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 7) != 0 {
		goto a4
	}
	ac = aB
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	aF = ab
a7:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 8) != 0 {
		goto a8
	}
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
bb:
	goto am
a4:
	bo = 0
	ea = m.G1
	if ea == 2 {
		goto bc
	}
	aE = bo
bd:
	eh = m.G1
	ei = m.G1
	if ei == 2 {
		goto be
	}
	bp = bo
bf:
	if base.B2i32(eh == 0)|base.B2i32(bp == 0) != 0 {
		goto bg
	}
	bq = aE
bh:
	er = m.G1
	if er == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eD = m.G1
	if eD == 1 {
		g = ab
		h = aB
		i = aC
		j = aD
		k = t
		l = 7
		goto a
	}
	ac = bs
	goto a5
bc:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aE = eg
	goto bd
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + br
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aE
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + br
	bs = 0
	goto m
be:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bp = eo
	goto bf
bg:
	m.StepsLeft = b - 1
	ep = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bj
	}
	bq = ep
	goto bh
bi:
	m.StepsLeft = b - 1
	es = Fn4604(m, bq)
	a = m.M
	b = m.StepsLeft
	bs = es
	goto m
a6:
	eF = *(*int32)(unsafe.Add(a, _consts[51]))
	aF = eF
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn9444(m, aF, 25238053, ac, 2205)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		g = aF
		h = ac
		i = aC
		j = aD
		k = t
		l = 8
		goto a
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	goto bb
an:
	eL = *(*int32)(unsafe.Add(a, _consts[34]))
	if eL == 0 {
		goto bk
	}
bl:
	m.G0 = o + 16
	goto ao
bk:
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	eM = *(*int32)(unsafe.Add(a, uint32(q+184)))
	bt = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if eM != bt {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(q+188)))
	eO = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if eN != eO {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10103(m, q, bt)
	a = m.M
	b = m.StepsLeft
n:
	aG = q + 48
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	bu = eP - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bu
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eQ == 0 {
		goto bm
	}
bn:
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, q+40)
	a = m.M
	b = m.StepsLeft
	goto bn
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, e, g, Q, h, l, C, i, R, at, au, av, aw int32
	var ax, a8, a9, ba, bb, bc, bd, be, j, bf, bg, aj, c, ak, bh, ay int32
	var D, bi, az, aA, bj, x, E, y, S, al, T, bk, bl, bm, bn, bo int32
	var bp, aB, aC, v, k, aD, aE, bq, aF, F, br, bs, bt, bu, bv, z int32
	var bw, bx, by, bz, bA, bB, A, w, am, aG, an, ao, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, aH, H, bL, aI, bM, bN, U, bO, aJ, I int32
	var J, bP, bQ, bR, bS, V, bT, ap, bU, bV, aK, bW, W, X, bX, bY int32
	var bZ, aq, b0, b1, ar, as, b2, aL, b3, b4, b5, Y, Z, aa, ab, ac int32
	var ad, b6, b7, b8, b9, ca, cb, B, cc, cd, ce, cf, cg, ch, ci, aM int32
	var cj, aN, K, ck, cl, cm, cn, ae, co, aO, cp, cq, cr, af, ag, cs int32
	var ct, cu, L, N, aP, ah, cv, cw, O, P, cx, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, n, o, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	var cP, cQ, cR, cS int64
	_ = b3
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = l0
	g = l1
	Q = l2
	h = l3
	l = l4
	C = l5
	i = l6
	R = l7
	at = u
	au = u
	av = u
	aw = u
	ax = u
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = u
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = au
	ak = av
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	x = Q
	E = R
	y = at
	S = ak
	al = aw
	T = ax
o:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto p
	}
	if S != 0 {
		L = e
		N = l
		aP = S
		ah = al
		goto q
	}
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cP = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cP
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	cQ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bp)
	aB = 42
	aC = c
s:
	v = aC
	k = aB
	aD = base.B2i32(h != 2)
t:
	if aD != 0 {
		goto u
	}
	aE = 1
v:
	if aE != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aN = v
z:
	K = aN
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	ae = e
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	af = ae
	ag = l
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	cu = m.G1
	if cu == 0 {
		goto c
	}
	L = af
	N = ag
	aP = K
	ah = k
q:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	O = i
	P = aP
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	ai = g
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 7) != 0 {
		goto T
	}
c:
	cF = m.G1
	if cF == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 52
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = aV
	g = aW
	Q = aX
	h = aY
	l = aZ
	C = a0
	i = a1
	R = a2
	at = a7
	au = a3
	av = a4
	aw = a5
	ax = a6
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 52
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	j = be
	goto k
l:
	bg = m.G0
	aj = bg + -64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 0
	c = aj
	ak = base.B2i32(e == 2)
	goto m
n:
	if ak != 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	D = e + 4
d:
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	if Q == 10 {
		goto W
	}
	az = Q
X:
	if R != 0 {
		goto Y
	}
	aA = c + 56
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	x = az
	E = C & -3
	y = bi
	S = base.B2i32(i == 0)
	al = D
	T = aA
	goto o
e:
	switch e {
	case 0:
		D = 28510708
		goto d
	default:
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	ay = 28512220
ac:
	D = ay
	goto d
aa:
	D = 28510704
	goto d
ab:
	ay = 28510636
	goto ac
W:
	az = 2
	goto X
Y:
	aA = R
	goto Z
p:
	v = S
	k = al
	aD = u
	goto t
r:
	aB = 35
	aC = 27752928
	goto s
u:
	aE = bk
	goto v
w:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(j == aF) != 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		K = v
		goto A
	}
	goto x
ad:
	F = 0
	br = m.G1
	if br == 2 {
		goto af
	}
	A = v
	w = k
	am = F
	aG = F
	an = F
	ao = F
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	G = F
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	H = aG
ak:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(G == aI) != 0 {
		goto al
	}
	U = am
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	I = an
	J = ao
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	V = U
aq:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 1) != 0 {
		goto ar
	}
	aK = A
as:
	bW = m.G1
	if bW == 0 {
		goto f
	}
	W = aK
	X = V
at:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 2) != 0 {
		goto au
	}
	aq = W
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	ar = aq
	as = w
ax:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(G == 3) != 0 {
		goto ay
	}
f:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
g:
	cf = m.G1
	if cf == 1 {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ae
af:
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
	A = bw
	w = bB
	am = bx
	aG = by
	an = bz
	ao = bA
	goto ag
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	goto g
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	G = bI
	goto ai
aj:
	bK = m.G0
	aH = bK - 16
	m.G0 = aH
	H = aH
	goto ak
al:
	m.StepsLeft = b - 1
	bM = Fn8397(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = A
		Z = w
		aa = am
		ab = an
		ac = ao
		ad = 0
		goto b
	}
	U = bM
	goto am
an:
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	I = base.B2i32(U == aJ)
	J = aJ
	goto ao
ap:
	if I == 0 {
		goto aA
	}
aB:
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	V = bS
	goto aq
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if 0 <= bR {
		W = A
		X = U
		goto at
	}
	goto aB
ar:
	ap = 1
	m.StepsLeft = b - 1
	bU = Fn12686(m, A, ap, w, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ap {
		Y = A
		Z = w
		aa = V
		ab = I
		ac = J
		ad = ap
		goto b
	}
	aK = bU
	goto as
au:
	m.StepsLeft = b - 1
	bY = Fn9546(m, W, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Y = W
		Z = w
		aa = X
		ab = I
		ac = J
		ad = 2
		goto b
	}
	aq = bY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[67]))
	ar = b1
	as = H + 12
	goto ax
ay:
	aL = 1
	m.StepsLeft = b - 1
	b3 = Fn11004(m, X, ar, aL, as)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aL {
		Y = ar
		Z = as
		aa = X
		ab = I
		ac = J
		ad = 3
		goto b
	}
	goto f
az:
	m.G0 = H + 16
	goto g
y:
	m.StepsLeft = b - 1
	ci = Fn9569(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cj = m.G1
	if cj == aM {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aM
		goto a
	}
	aN = ci
	goto z
B:
	m.StepsLeft = b - 1
	Fn5249(m, e, h, l, C, i, y, T)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 2
		goto a
	}
	goto C
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cn
	goto E
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn5250(m, ae, x, h, aO, y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aO {
		n = ae
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 3
		goto a
	}
	goto G
H:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = base.B2i32(E != 0)
	ag = cr
	goto I
J:
	m.StepsLeft = b - 1
	Fn5251(m, ag, x, g, h, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = af
		o = g
		p = ag
		q = i
		r = K
		s = k
		t = 4
		goto a
	}
	goto K
L:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = base.B2i32(E != 0)
	P = cw
	goto M
N:
	m.StepsLeft = b - 1
	Fn5251(m, P, x, g, h, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = L
		o = g
		p = N
		q = O
		r = P
		s = ah
		t = 5
		goto a
	}
	goto O
P:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = cA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5250(m, ai, x, h, 0, y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5249(m, L, h, N, C, 0, y, T)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 7
		goto a
	}
	goto c
U:
	m.G0 = c - -64
	goto V
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, da, db, dc, dd, de, a5, df, dg, dh, bP, l, ak, di, dj, dk int32
	var dl, dm, dn, do, d, dp, dq, al, c, bQ, dr, ds, dt, E, du, bR int32
	var dv, bS, dw, dx, a6, dy, F, dz, a7, dA, dB, dC, dD, dE, G, dF int32
	var dG, dH, dI, dJ, am, a8, a9, ba, bb, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bT, bU, dS, dT, bV, dU, dV, dW, dX, dY, dZ, d0, H, d1, d2 int32
	var d3, bW, bX, d4, bc, d5, an, d6, bd, d7, d8, d9, ea, eb, bY, ec int32
	var ed, ao, bZ, ee, ef, eg, eh, ei, ej, ek, b0, el, b1, p, b2, em int32
	var en, eo, b3, ep, eq, be, er, b4, es, et, eu, ev, ew, ex, ey, b5 int32
	var ez, eA, eB, b6, eC, b7, eD, eE, eF, b8, b9, ap, g, eG, aq, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, eP, e, ca, cb, I, eQ, eR, eS int32
	var eT, eU, eV, eW, v, eX, eY, cc, cd, as, bf, eZ, ce, bg, e0, cf int32
	var e1, e2, n, e3, at, e4, au, cg, ch, J, bh, e5, e6, ci, e7, K int32
	var e8, e9, fa, av, aw, fb, fc, fd, cj, q, w, x, y, fe, ff, fg int32
	var ax, fh, fi, fj, ck, fk, L, N, O, P, Q, fl, fm, fn, fo, fp int32
	var fq, ay, fr, fs, ft, cl, fu, bi, fv, cm, bj, fw, cn, fx, fy, R int32
	var fz, co, fA, fB, fC, bk, fD, az, fE, bl, fF, fG, fH, fI, fJ, S int32
	var fK, fL, fM, fN, fO, aA, bm, bn, bo, bp, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, cp, cq, fX, fY, cr, fZ, f0, f1, f2, f3, f4, f5, T, f6 int32
	var f7, f8, cs, f9, bq, ga, aB, gb, br, gc, gd, ge, gf, gg, ct, gh int32
	var gi, aC, cu, gj, gk, gl, gm, gn, gp, gq, cv, gr, cw, r, cx, gs int32
	var gt, gu, cy, gv, gw, bs, gx, cz, gy, gz, gA, gB, gC, gD, gE, cA int32
	var gF, gG, gH, cB, gI, cC, gJ, gK, cD, bt, aD, gL, aE, gM, gN, gO int32
	var gP, gQ, aF, gR, gS, gT, gU, f, cE, cF, U, gV, gW, gX, gY, gZ int32
	var g0, g1, z, g2, g3, cG, cH, aG, bu, g4, cI, bv, g5, cJ, g6, g7 int32
	var o, g8, aH, g9, aI, cK, cL, V, bw, ha, hb, cM, hc, W, hd, he int32
	var hf, aJ, aK, hg, hh, hi, cN, s, A, B, C, hj, hk, hl, aL, hm int32
	var hn, ho, cO, hp, X, Y, Z, aa, ab, hq, hr, hs, ht, hu, hv, aM int32
	var hw, hx, hy, cP, hz, D, hA, cQ, hB, hC, aN, hD, aO, hE, hF, hG int32
	var hH, hI, bx, hJ, hK, hL, ac, cR, cS, hM, hN, hO, hP, hQ, hR, hS int32
	var ad, hT, hU, cT, cU, t, cV, ae, hV, hW, hX, cW, hY, hZ, by, h0 int32
	var aP, h1, af, h2, h3, cX, h4, aQ, h5, cY, h6, aR, h7, h8, h9, bz int32
	var ia, bA, ib, ic, id, aS, aT, aU, ie, ig, ih, ii, ij, ik, bB, il int32
	var im, in, cZ, io, bC, ip, aV, iq, aW, ir, is, it, iu, iv, bD, iw int32
	var ix, iy, ag, c0, c1, iz, iA, iB, iC, iD, iE, iF, ah, iG, iH, c2 int32
	var c3, u, c4, ai, iI, iJ, iK, c5, iL, iM, bE, iN, aX, iO, aj, iP int32
	var iQ, c6, iR, aY, iS, c7, iT, aZ, iU, iV, iW, bF, iX, bG, iY, iZ int32
	var i0, a0, a1, a2, i1, i2, i3, i4, i5, i6, bH, i7, i8, i9, c8, ja int32
	var bI, jb, a3, jc, jd, je, bJ, jf, bK, jg, jh, ji, jj, a4, bL, bM int32
	var jk, jl, jm, c9, jn, h, i, j, k, jo, jp, jq, jr, js, jt, bN int32
	var ju, jv, jw int32
	bO = 0
	da = m.G1
	if da == 2 {
		goto v
	}
	bP = l0
	l = l1
	ak = l2
w:
	di = m.G1
	if di == 2 {
		goto x
	}
	d = bO
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	c = bP
	bQ = bO
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	E = ak
C:
	du = m.G1
	if E != 0 {
		goto D
	}
	bR = 1
E:
	if bR != 0 {
		goto F
	}
	F = E
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bc = l
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	an = bc
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b7 = an
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	b8 = b7
	b9 = F
O:
	ap = b8
	g = b9
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bi = ap
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	bj = bi
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	R = bj
V:
	fz = m.G1
	if R != 0 {
		goto W
	}
	co = 1
X:
	if co != 0 {
		goto Y
	}
	az = R
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bq = az
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aB = bq
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cC = aB
af:
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	cD = g
ah:
	bt = cC
	aD = cD
ai:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	D = aD
ak:
	hA = m.G1
	if hA == 0 {
		goto al
	}
	aN = bt
am:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bC = aN
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	aV = bC
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	bI = aV
as:
	jb = m.G1
	if jb == 0 {
		goto at
	}
	a3 = bI
au:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bJ = a3
aw:
	jf = m.G1
	if jf != 0 {
		goto ax
	}
	bK = base.B2i32(0 <= bJ)
ay:
	jg = m.G1
	if jg == 0 {
		goto az
	}
	a4 = c
	bL = bK
	bM = D
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	jm = m.G1
	if jm == 0 {
		goto aD
	}
	c9 = a4
aE:
	jn = m.G1
	if jn == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	bP = df
	l = dg
	ak = dh
	goto w
a:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = k
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	m.StepsLeft = b
	return 0
x:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto y
z:
	dq = m.G0
	al = dq - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = l
	c = al
	bQ = base.B2i32(l == 0)
	goto A
B:
	if bQ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if ds&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	dt = *(*int32)(unsafe.Add(a, _consts[68]))
	E = dt
	goto C
D:
	bR = du
	goto E
F:
	dv = m.G1
	bS = 0
	if base.B2i32(dv == bS)|base.B2i32(d == bS) != 0 {
		goto aG
	}
	a6 = E
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
aJ:
	F = a6
	goto G
aG:
	m.StepsLeft = b - 1
	dw = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		h = c
		i = l
		j = E
		k = 0
		goto a
	}
	a6 = dw
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[68])) = a6
	goto aJ
H:
	a7 = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	am = l
	a8 = F
	a9 = a7
	ba = a7
	bb = l
aL:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aM
	}
	bT = a7
aN:
	if base.B2i32(dK == 0)|base.B2i32(bT == 0) != 0 {
		goto aO
	}
	bV = am
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	d4 = m.G1
	if d4 == bX {
		h = c
		i = l
		j = F
		k = bX
		goto a
	}
	bc = bW
	goto I
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = dF
	a8 = dG
	a9 = dH
	ba = dI
	bb = dJ
	goto aL
aR:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bW = 0
	goto i
aM:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bT = dR
	goto aN
aO:
	bU = 0
	m.StepsLeft = b - 1
	dS = Fn10900(m, am, a8, a9, ba, bb, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aR
	}
	bV = dS
	goto aP
aQ:
	bW = bV
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	an = c + 16
	goto K
L:
	bd = 0
	d7 = m.G1
	if d7 == 2 {
		goto aS
	}
	ao = an
	bZ = bd
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	b0 = bd
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	p = bZ
	b2 = bd
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
aZ:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b0 == b3) != 0 {
		goto a0
	}
	be = p
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
a3:
	b4 = be
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		h = c
		i = an
		j = F
		k = 2
		goto a
	}
	b7 = b6
	goto M
aS:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ao = ec
	bZ = ed
	goto aT
a6:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ao
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	b6 = 0
	goto j
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = ek
	goto aV
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b1
	b2 = base.B2i32(b1 == 0)
	goto aX
aY:
	if b2 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en&31 == 5 {
		b4 = p
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	ep = Fn7669(m, p, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a6
	}
	be = ep
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto a3
a5:
	b6 = b4
	goto j
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = eF
	b9 = eE
	goto O
Q:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto a7
	}
	e = ap
	ca = aq
	cb = aq
	I = aq
a8:
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	v = aq
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	as = ca
	bf = cb
bc:
	eZ = m.G1
	if as != 0 {
		goto bd
	}
	ce = 1
be:
	bg = 0
	e0 = m.G1
	if base.B2i32(e0 == bg)|base.B2i32(v == bg) != 0 {
		goto bf
	}
	cf = bg
bg:
	if cf != 0 {
		goto bh
	}
	n = bf
bi:
	e3 = m.G1
	if e3 != 0 {
		goto bj
	}
	at = base.B2i32(n&-3 == 0)
bk:
	e4 = m.G1
	if e4 == 0 {
		goto bl
	}
	J = at
	bh = I
bm:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	K = bh
bo:
	e8 = m.G1
	if e8 == 0 {
		goto bp
	}
	av = J
	aw = n
bq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cj = e
bs:
	q = cj
	w = av
	x = aw
	y = K
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	ax = q
bu:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	ck = ax
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bi = cl
	goto R
a7:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = eM
	ca = eP
	cb = eO
	I = eN
	goto a8
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto l
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	v = eW
	goto ba
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = 127
	cd = int32(uint32(eY)>>22) & cc
	as = base.B2i32(cd != cc)
	bf = cd
	goto bc
bd:
	ce = eZ
	goto be
bf:
	cf = ce
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn4608(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		L = e
		N = as
		O = bf
		P = I
		Q = 0
		goto b
	}
	n = e1
	goto bi
bj:
	at = as
	goto bk
bl:
	if at != 0 {
		q = e
		w = at
		x = n
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	au = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if au == n {
		q = e
		w = au
		x = n
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	ch = base.B2i32(cg == 0)
	if cg == 0 {
		q = e
		w = au
		x = n
		y = ch
		goto d
	}
	J = au
	bh = ch
	goto bm
bn:
	m.StepsLeft = b - 1
	e6 = Fn9545(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	e7 = m.G1
	if e7 == ci {
		L = e
		N = J
		O = n
		P = bh
		Q = ci
		goto b
	}
	K = e6
	goto bo
bp:
	if K != 0 {
		q = e
		w = J
		x = n
		y = K
		goto d
	}
	m.StepsLeft = b - 1
	e9 = Fn4615(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn4615(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn9570(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		L = e
		N = av
		O = aw
		P = K
		Q = 2
		goto b
	}
	cj = fc
	goto bs
bt:
	m.StepsLeft = b - 1
	ff = Fn5445(m, q)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		L = q
		N = w
		O = x
		P = y
		Q = 3
		goto b
	}
	ax = ff
	goto bu
bv:
	m.StepsLeft = b - 1
	fi = Fn9578(m, ax)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		L = ax
		N = w
		O = x
		P = y
		Q = 4
		goto b
	}
	ck = fi
	goto bw
bx:
	cl = ck
	goto l
S:
	cm = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(cm))) = bi
	bj = base.B2i32(g == 0)
	goto T
U:
	if bj != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		bt = fx
		aD = g
		goto ai
	}
m:
	fy = *(*int32)(unsafe.Add(a, _consts[68]))
	R = fy
	goto V
W:
	co = fz
	goto X
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bk = R
bz:
	fD = m.G1
	if fD == 0 {
		goto bA
	}
bB:
	az = bk
	goto Z
by:
	m.StepsLeft = b - 1
	fB = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = c
		i = R
		j = g
		k = 4
		goto a
	}
	bk = fB
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[68])) = bk
	goto bB
aa:
	bl = 0
	fF = m.G1
	if fF == 2 {
		goto bC
	}
	aA = g
	bm = az
	bn = bl
	bo = bl
	bp = g
bD:
	fP = m.G1
	fQ = m.G1
	if fQ == 2 {
		goto bE
	}
	cp = bl
bF:
	if base.B2i32(fP == 0)|base.B2i32(cp == 0) != 0 {
		goto bG
	}
	cr = aA
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	bq = cs
	goto ab
bC:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aA = fK
	bm = fL
	bn = fM
	bo = fN
	bp = fO
	goto bD
bJ:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	cs = 0
	goto n
bE:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cp = fW
	goto bF
bG:
	cq = 0
	m.StepsLeft = b - 1
	fX = Fn10900(m, aA, bm, bn, bo, bp, cq)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bJ
	}
	cr = fX
	goto bH
bI:
	cs = cr
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	aB = c + 16
	goto ad
ae:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	aC = aB
	cu = br
bL:
	gj = m.G1
	if gj == 2 {
		goto bM
	}
	cv = br
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
	r = cu
	cx = br
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gu = m.G1
	cy = 0
	if base.B2i32(gu == cy)|base.B2i32(cv == cy) != 0 {
		goto bS
	}
	bs = r
bT:
	gx = m.G1
	if gx == 0 {
		goto bU
	}
bV:
	cz = bs
bW:
	gy = m.G1
	if gy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cC = cB
	goto af
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ct)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aC = gh
	cu = gi
	goto bL
bY:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = r
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cB = 0
	goto o
bM:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bN
bO:
	cw = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cw
	cx = base.B2i32(cw == 0)
	goto bP
bQ:
	if cx != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if gt&31 == 5 {
		cz = r
		goto bW
	}
p:
	goto bR
bS:
	m.StepsLeft = b - 1
	gv = Fn7669(m, r, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bY
	}
	bs = gv
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs
	goto bV
bX:
	cB = cz
	goto o
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = gK
	goto ah
aj:
	aE = 0
	gM = m.G1
	if gM == 2 {
		goto bZ
	}
	f = aD
	cE = aE
	cF = aE
	U = aE
b0:
	gV = m.G1
	if gV == 2 {
		goto b1
	}
	z = aE
b2:
	g2 = m.G1
	if g2 == 0 {
		goto b3
	}
	aG = cE
	bu = cF
b4:
	g4 = m.G1
	if aG != 0 {
		goto b5
	}
	cI = 1
b6:
	bv = 0
	g5 = m.G1
	if base.B2i32(g5 == bv)|base.B2i32(z == bv) != 0 {
		goto b7
	}
	cJ = bv
b8:
	if cJ != 0 {
		goto b9
	}
	o = bu
ca:
	g8 = m.G1
	if g8 != 0 {
		goto cb
	}
	aH = base.B2i32(o&-3 == 0)
cc:
	g9 = m.G1
	if g9 == 0 {
		goto cd
	}
	V = aH
	bw = U
ce:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	W = bw
cg:
	hd = m.G1
	if hd == 0 {
		goto ch
	}
	aJ = V
	aK = o
ci:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	cN = f
ck:
	s = cN
	A = aJ
	B = aK
	C = W
e:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aL = s
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	cO = aL
co:
	hp = m.G1
	if hp == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hz = m.G1
	if hz == 1 {
		h = c
		i = bt
		j = aD
		k = 7
		goto a
	}
	D = cP
	goto ak
bZ:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	f = gR
	cE = gU
	cF = gT
	U = gS
	goto b0
c:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ab
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aa
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	cP = 0
	goto q
b1:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	z = g1
	goto b2
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = 127
	cH = int32(uint32(g3)>>22) & cG
	aG = base.B2i32(cH != cG)
	bu = cH
	goto b4
b5:
	cI = g4
	goto b6
b7:
	cJ = cI
	goto b8
b9:
	m.StepsLeft = b - 1
	g6 = Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		X = f
		Y = aG
		Z = bu
		aa = U
		ab = 0
		goto c
	}
	o = g6
	goto ca
cb:
	aH = aG
	goto cc
cd:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	aI = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if aI == o {
		s = f
		A = aI
		B = o
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	cK = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	cL = base.B2i32(cK == 0)
	if cK == 0 {
		s = f
		A = aI
		B = o
		C = cL
		goto e
	}
	V = aI
	bw = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hb = Fn9545(m, f)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hc = m.G1
	if hc == cM {
		X = f
		Y = V
		Z = o
		aa = bw
		ab = cM
		goto c
	}
	W = hb
	goto cg
ch:
	if W != 0 {
		s = f
		A = V
		B = o
		C = W
		goto e
	}
	m.StepsLeft = b - 1
	he = Fn4615(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn4615(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn9570(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		X = f
		Y = aJ
		Z = aK
		aa = W
		ab = 2
		goto c
	}
	cN = hh
	goto ck
cl:
	m.StepsLeft = b - 1
	hk = Fn5445(m, s)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		X = s
		Y = A
		Z = B
		aa = C
		ab = 3
		goto c
	}
	aL = hk
	goto cm
cn:
	m.StepsLeft = b - 1
	hn = Fn9578(m, aL)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		X = aL
		Y = A
		Z = B
		aa = C
		ab = 4
		goto c
	}
	cO = hn
	goto co
cp:
	cP = cO
	goto q
al:
	cQ = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = D
	hB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hC
	aN = c + 12
	goto am
an:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto cq
	}
	ac = aN
	cR = aO
	cS = aO
cr:
	hM = m.G1
	if hM == 2 {
		goto cs
	}
	ad = aO
ct:
	hT = m.G1
	if hT == 0 {
		goto cu
	}
	t = cR
	cV = aO
	ae = cS
cv:
	hV = m.G1
	if hV == 0 {
		goto cw
	}
cx:
	hX = m.G1
	cW = 0
	if base.B2i32(hX == cW)|base.B2i32(ad == cW) != 0 {
		goto cy
	}
	by = t
cz:
	h0 = m.G1
	if h0 == 0 {
		goto cA
	}
cB:
	aP = by
cC:
	h1 = m.G1
	if h1 != 0 {
		goto cD
	}
	af = ae + 12
cE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ad == 1) != 0 {
		goto cF
	}
	aQ = aP
cG:
	h5 = m.G1
	if h5 == 0 {
		goto cH
	}
	aR = aQ
cI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ad == 2) != 0 {
		goto cJ
	}
cK:
	h9 = m.G1
	if h9 == 0 {
		goto cL
	}
	bz = aR
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	bA = bz
cO:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ad == 3) != 0 {
		goto cP
	}
cQ:
	id = m.G1
	if id == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	io = m.G1
	if io == 1 {
		h = c
		i = aN
		j = D
		k = 8
		goto a
	}
	bC = cZ
	goto ao
cq:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	hK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ac = hJ
	cR = hK
	cS = hL
	goto cr
f:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = aU
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ae
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 12
	cZ = 0
	goto r
cs:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = hS
	goto ct
cu:
	hU = m.G0
	cT = hU - 16
	m.G0 = cT
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = cU
	cV = base.B2i32(cU == 0)
	ae = cT
	goto cv
cw:
	if cV != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hW = *(*int32)(unsafe.Add(a, uint32(t)))
	if hW&31 == 5 {
		aP = t
		goto cC
	}
s:
	goto cx
cy:
	m.StepsLeft = b - 1
	hY = Fn7669(m, t, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aS = ac
		aT = t
		aU = 0
		goto f
	}
	by = hY
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = by
	goto cB
cD:
	af = ac
	goto cE
cF:
	m.StepsLeft = b - 1
	h3 = Fn9629(m, aP, af)
	a = m.M
	b = m.StepsLeft
	cX = 1
	h4 = m.G1
	if h4 == cX {
		aS = af
		aT = aP
		aU = cX
		goto f
	}
	aQ = h3
	goto cG
cH:
	if aQ != 0 {
		bz = aQ
		goto cM
	}
	cY = *(*int32)(unsafe.Add(a, _consts[69]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5083(m, aR, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aS = af
		aT = aR
		aU = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ae + 16
	cZ = bz
	goto r
cP:
	m.StepsLeft = b - 1
	Fn5083(m, bA, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		aS = af
		aT = bA
		aU = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	aV = c + 8
	goto aq
ar:
	aW = 0
	ir = m.G1
	if ir == 2 {
		goto cS
	}
	ag = aV
	c0 = aW
	c1 = aW
cT:
	iz = m.G1
	if iz == 2 {
		goto cU
	}
	ah = aW
cV:
	iG = m.G1
	if iG == 0 {
		goto cW
	}
	u = c0
	c4 = aW
	ai = c1
cX:
	iI = m.G1
	if iI == 0 {
		goto cY
	}
cZ:
	iK = m.G1
	c5 = 0
	if base.B2i32(iK == c5)|base.B2i32(ah == c5) != 0 {
		goto c0
	}
	bE = u
c1:
	iN = m.G1
	if iN == 0 {
		goto c2
	}
c3:
	aX = bE
c4:
	iO = m.G1
	if iO != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	aY = aX
c8:
	iS = m.G1
	if iS == 0 {
		goto c9
	}
	aZ = aY
da:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	iW = m.G1
	if iW == 0 {
		goto dd
	}
	bF = aZ
de:
	iX = m.G1
	if iX == 0 {
		goto df
	}
	bG = bF
dg:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	i0 = m.G1
	if i0 == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ja = m.G1
	if ja == 1 {
		h = c
		i = aV
		j = D
		k = 9
		goto a
	}
	bI = c8
	goto as
cS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(bD)))
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = iw
	c0 = ix
	c1 = iy
	goto cT
g:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = a2
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a0
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 12
	c8 = 0
	goto t
cU:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	ah = iF
	goto cV
cW:
	iH = m.G0
	c2 = iH - 16
	m.G0 = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c3
	c4 = base.B2i32(c3 == 0)
	ai = c2
	goto cX
cY:
	if c4 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if iJ&31 == 5 {
		aX = u
		goto c4
	}
u:
	goto cZ
c0:
	m.StepsLeft = b - 1
	iL = Fn7669(m, u, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		a0 = ag
		a1 = u
		a2 = 0
		goto g
	}
	bE = iL
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	iQ = Fn9629(m, aX, aj)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	iR = m.G1
	if iR == c6 {
		a0 = aj
		a1 = aX
		a2 = c6
		goto g
	}
	aY = iQ
	goto c8
c9:
	if aY != 0 {
		bF = aY
		goto de
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[69]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn5083(m, aZ, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a0 = aj
		a1 = aZ
		a2 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	c8 = bF
	goto t
dh:
	m.StepsLeft = b - 1
	Fn5083(m, bG, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		a0 = aj
		a1 = bG
		a2 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	a3 = c + 16
	goto au
av:
	m.StepsLeft = b - 1
	jd = Fn10202(m, 2817, a3, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		h = c
		i = a3
		j = D
		k = 10
		goto a
	}
	bJ = jd
	goto aw
ax:
	bK = bJ
	goto ay
az:
	if bK != 0 {
		c9 = c
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, _consts[70]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5606(m, 25267541, bL, bM, a4)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		h = a4
		i = bL
		j = bM
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = c9 + 32
	m.StepsLeft = b
	return 1
}
func Fn5678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, be, bf, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, P, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, bu, bv, bw int32
	var bx, by, bz, bA, k, bB, ak, al, am, h, Q, an, c, ao, ap, aq int32
	var p, ar, as, at, bC, au, bD, av, aw, ax, bE, g, q, r, i, s int32
	var j, t, bF, bG, u, bH, ay, bI, az, bJ, aA, v, w, bK, bL, x int32
	var l, n, bM, bN, bO, bP, bQ, bR, R, bS, bT, bU, y, S, T, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, aB, b3, b4, aC, b5, b6, b7, b8, b9 int32
	var ca, cb, U, cc, cd, ce, aD, aE, cf, z, cg, o, aF, ch, ci, aG int32
	var aH, cj, A, B, C, ck, cl, aI, aJ, aK, cm, aL, aM, cn, D, E int32
	var aN, aO, co, V, aP, aQ, cp, F, aR, cq, aS, G, cr, aT, W, aU int32
	var cs, ct, aV, aW, cu, cv, cw, aX, cx, X, Y, aY, aZ, a0, a1, a2 int32
	var cy, a3, a4, a5, a6, a7, cz, a8, cA, cB, cC, cD, cE, a9, cF, cG int32
	var Z, H, cH, cI, cJ, cK, cL, cM, cN, ba, cO, cP, bb, cQ, bc, cR int32
	var cS, cT, cU, cV, cW, cX, cY, bd, cZ, c0, c1, c2, c3, I, J, K int32
	var L, N, O, c4, c5, c6, c7, c8, c9, e, da, db, dc int32
	var dd int64
	f = 0
	be = m.G1
	if be == 2 {
		goto c
	}
	P = l0
	aa = l1
	ab = f
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
d:
	bu = m.G1
	if bu == 2 {
		goto e
	}
	k = f
f:
	bB = m.G1
	if bB == 0 {
		goto g
	}
	am = ab
	h = af
	Q = ag
h:
	an = P
	c = aa
	ao = am
	ap = ac
	aq = ad
	p = ae
	ar = ah
	as = ai
	at = aj
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto j
	}
	g = an
	q = ao
	r = ap
	i = aq
	s = ar
	j = as
	t = at
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	u = r
m:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(k == ay) != 0 {
		goto n
	}
o:
	az = u
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	v = q
	w = az
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	x = v
	l = w
	n = p
t:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	z = x
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	A = z
	B = l
	C = n
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	aI = A
	aJ = B
	aK = C
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	aY = c
	aZ = aI
	a0 = aJ
	a1 = i
	a2 = aK
C:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
E:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	m.StepsLeft = b
	return
c:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 44
	bi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	br = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = bj
	aa = bt
	ab = bk
	ac = bl
	ad = bm
	ae = bn
	af = bo
	ag = bp
	ah = bq
	ai = br
	aj = bs
	goto d
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = O
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 44
	m.StepsLeft = b
	return
e:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	k = bA
	goto f
g:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	am = ak
	h = al
	Q = P + 556
	goto h
j:
	au = c + 4
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	av = c + 8
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = c & -65536
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bE
	q = aw
	r = base.B2i32(aw == 0)
	i = ax
	s = au
	j = bD
	t = av
	goto k
l:
	if r != 0 {
		az = r
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	u = bG
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		I = c
		J = q
		K = u
		L = i
		N = p
		O = 0
		goto a
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	v = aA
	w = base.B2i32(aA&128 == 0)
	goto r
s:
	if w != 0 {
		aI = v
		aJ = w
		aK = p
		goto A
	}
	if c&3 == 0 {
		goto I
	}
J:
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	x = bL
	l = h + 12
	n = h + 8
	goto t
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = v & -129
	goto J
u:
	bN = m.G1
	if bN == 2 {
		goto K
	}
	y = x
	S = l
	T = n
L:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto M
	}
	aB = 0
N:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto O
	}
	aC = y
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = 1
	cf = m.G1
	if cf == aE {
		I = c
		J = x
		K = l
		L = i
		N = n
		O = aE
		goto a
	}
	z = aD
	goto v
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	bT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	y = bS
	S = bT
	T = bU
	goto L
R:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aD = 0
	goto b
M:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto N
O:
	m.StepsLeft = b - 1
	b3 = Fn9448(m, y, S, T)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto R
	}
	aC = b3
	goto P
Q:
	aD = aC
	goto b
w:
	if z == 0 {
		a3 = c
		a4 = z
		a5 = l
		a6 = i
		a7 = n
		goto E
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF&8192 != 0 {
		goto S
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ci = *(*int32)(unsafe.Add(a, uint32(o+20)))
	aG = ch
	aH = ci
T:
	cj = *(*int32)(unsafe.Add(a, uint32(aH)))
	A = o
	B = cj
	C = aG - 1
	goto x
S:
	aG = int32(uint32(aF)>>15) & 127
	aH = o + 12
	goto T
y:
	m.StepsLeft = b - 1
	Fn5902(m, B, C, A)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		I = c
		J = A
		K = B
		L = i
		N = C
		O = 2
		goto a
	}
	goto z
B:
	aL = *(*int32)(unsafe.Add(a, uint32(g+32)))
	aM = aL + 24
	cn = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cn - D
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = E + 2108
	dd = *(*int64)(unsafe.Add(a, uint32(E+8)))
	aO = 4
	co = *(*int32)(unsafe.Add(a, uint32(E+aO)))
	V = base.I32_wrap_i64(int64(uint64(dd*base.I64_extend_i32_u(c-co)) >> 48))
	aP = int32(uint32(V) >> 2)
	aQ = aN + aP&16376
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = base.I32_rotl(int32(-2), V)
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cp & F
	aR = aN + (aP|aO)&16380
	cq = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq & F
	aS = E + int32(uint32(V)>>3)&8188
	G = aS + 1596
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cr & F
	aT = aS + 1340
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = W & F
	aU = g + 22
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	ct = cs - D
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(ct)
	aV = 20
	aW = g + aV
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	cv = cu + D
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + c
	aX = aL + aV
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = cx + D
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if j != 0 {
		an = g
		c = j
		ao = X
		ap = W
		aq = Y
		p = G
		ar = s
		as = j
		at = t
		goto i
	}
	aY = j
	aZ = X
	a0 = W
	a1 = Y
	a2 = G
	goto C
D:
	m.G0 = h + 16
	m.StepsLeft = b
	return
F:
	a8 = 0
	cA = m.G1
	if cA == 2 {
		goto U
	}
	Z = 25282617
	H = a8
V:
	cH = m.G1
	if cH == 2 {
		goto W
	}
	ba = a8
X:
	cO = m.G1
	if cO == 0 {
		goto Y
	}
Z:
	cQ = m.G1
	bc = 0
	if base.B2i32(cQ == bc)|base.B2i32(ba == bc) != 0 {
		goto aa
	}
ab:
	cS = m.G1
	if cS == 0 {
		goto ac
	}
ad:
	c2 = m.G1
	if c2 == 1 {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = 3
		goto a
	}
	goto G
U:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Z = cF
	H = cG
	goto V
ae:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = H
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	goto ad
W:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ba = cN
	goto X
Y:
	cP = m.G0
	bb = cP - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = H
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5111(m, Z, H)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ae
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bO, bP, bQ, bR, bS, p, bT, bU, bV, bW, bX, bY, x, q, h int32
	var aN, aO, aP, bZ, b0, b1, b2, b3, b4, b5, c, b6, b7, Y, aQ, Z int32
	var b8, b9, aa, aR, n, ab, y, ca, aS, cb, aT, aU, cc, cd, ce, cf int32
	var cg, F, ch, ci, cj, ck, ac, G, z, aV, cl, cm, cn, co, cp, cq int32
	var cr, aW, cs, ct, r, aX, aY, ad, ae, H, cu, aZ, cv, cw, a0, cx int32
	var cy, cz, cA, cB, cC, cD, I, cE, cF, cG, a1, cH, af, cI, j, cJ int32
	var ag, s, cK, a2, cL, a3, cM, cN, A, cO, l, ah, cP, a4, ai, J int32
	var aj, cQ, a5, cR, cS, cT, cU, cV, ak, cW, cX, cY, K, al, a6, cZ int32
	var c0, c1, c2, c3, c4, c5, a7, c6, c7, a8, t, c8, a9, ba, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, am, dj, dk, dl, dm, dn, bb, bc int32
	var k, do, L, dp, dq, dr, ds, bd, N, dt, du, dv, i, dw, be, dx int32
	var bf, bg, an, dy, ao, dz, dA, dB, dC, dD, ap, dE, dF, dG, B, bh int32
	var bi, dH, dI, dJ, dK, dL, dM, dN, bj, dO, bk, dP, O, P, dQ, bl int32
	var aq, dR, dS, o, dT, ar, bm, dU, bn, bo, dV, dW, dX, dY, dZ, d0 int32
	var as, d1, d2, d3, bp, d4, bq, C, Q, R, d5, u, D, E, d6, d7 int32
	var d8, br, at, au, d9, ea, S, eb, ec, ed, av, T, U, ee, aw, ef int32
	var eg, eh, ei, ej, bs, ek, el, bt, bu, em, en, eo, ep, eq, er, es int32
	var bv, et, eu, ax, bw, ay, az, ev, bx, ew, ex, ey, ez, eA, eB, eC int32
	var eD, by, eE, eF, eG, eH, eI, eJ, V, eK, eL, eM, bz, aA, aB, eN int32
	var eO, W, eP, bA, eQ, eR, eS, eT, eU, bB, eV, eW, X, aC, eX, eY int32
	var eZ, e0, e1, e2, e3, aD, e4, bC, e5, e6, aE, e7, bD, e8, e9, bE int32
	var bF, fa, fb, fc, fd, fe, ff, bG, fg, fh, fi, fj, fk, aF, aG, aH int32
	var fl, aI, fm, fn, fo, fp, fq, bH, fr, fs, bI, bJ, ft, fu, fv, fw int32
	var fx, fy, fz, bK, fA, fB, aJ, bL, aK, aL, fC, bM, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, bN, fL, fM, fN, fO, fP, fQ, aM, fR, fS, fT, d int32
	var e, f, g, fU, fV, fW, fX, fY, fZ, v, f0, f1, f2 int32
	var f3 int64
	w = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	x = l0
	q = l1
	h = l2
	aN = w
	aO = w
	aP = w
k:
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	c = w
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	aR = w
	n = aN
	ab = aO
	y = aP
o:
	ca = m.G1
	aS = 0
	if aR&base.B2i32(ca == aS) == aS {
		goto p
	}
	j = x
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	s = n
s:
	cK = m.G1
	if s != 0 {
		goto t
	}
	a2 = 1
u:
	if a2 != 0 {
		goto v
	}
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	l = j
	ah = s
y:
	cP = m.G1
	if cP|ah == 0 {
		goto z
	}
	J = h
	aj = ah
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
C:
	dn = m.G1
	if dn != 0 {
		goto D
	}
	bb = y
E:
	bc = J
	k = bb
F:
	do = m.G1
	if do != 0 {
		goto G
	}
	L = base.B2i32(q&1 == 0)
H:
	dp = m.G1
	if L|dp != 0 {
		goto I
	}
	N = q >> 1
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	i = N
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	an = l
N:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(c == 5) != 0 {
		goto O
	}
	bq = an
P:
	C = bq
	Q = i
	R = k
b:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	u = C
	D = Q
	E = R
c:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 6) != 0 {
		goto R
	}
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	br = u
	at = D
	au = E
U:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	S = br
W:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
Y:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	av = S
	T = at
	U = au
aa:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
ac:
	eI = m.G1
	if eI == 0 {
		goto ad
	}
	V = av
ae:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 9) != 0 {
		goto af
	}
ag:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	bz = V
	aA = T
	aB = U
ai:
	eN = m.G1
	if eN == 0 {
		goto aj
	}
	W = bz
ak:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 10) != 0 {
		goto al
	}
am:
	fk = m.G1
	if fk == 0 {
		goto an
	}
	aF = W
	aG = aA
	aH = aB
ao:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(c == 11) != 0 {
		goto ap
	}
aq:
	fP = m.G1
	if fP == 0 {
		goto ar
	}
	aM = aF
as:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 12) != 0 {
		goto at
	}
au:
	fT = m.G1
	if fT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	x = bT
	q = bU
	h = bV
	aN = bW
	aO = bY
	aP = bX
	goto k
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = g
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ab
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 24
	m.StepsLeft = b
	return 0
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	c = b5
	goto m
n:
	b7 = m.G0
	Y = b7 - 16
	m.G0 = Y
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z+248)))
	if b8 == 0 {
		goto aw
	}
	aa = 2
ax:
	aR = base.B2i32(aa == 2)
	n = aa
	ab = Z
	y = Y
	goto o
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z+244)))
	aa = b9
	goto ax
p:
	cb = m.G1
	aT = 0
	if base.B2i32(cb == aT)|base.B2i32(c == aT) != 0 {
		goto ay
	}
	af = x
az:
	cI = m.G1
	if cI == 0 {
		C = af
		Q = h
		R = n
		goto b
	}
	j = af
	goto q
ay:
	aU = 0
	cc = m.G1
	if cc == 2 {
		goto aA
	}
	ac = n
	G = x
	z = q
	aV = aU
aB:
	cl = m.G1
	if cl == 2 {
		goto aC
	}
	aW = aU
aD:
	cs = m.G1
	if cs == 0 {
		goto aE
	}
	ad = ac
	ae = z
	H = aV
aF:
	cu = m.G1
	aZ = 0
	if base.B2i32(cu == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aG
	}
	a0 = ae
aH:
	cx = m.G1
	if cx == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cH = m.G1
	if cH == 1 {
		d = x
		e = h
		f = n
		g = 0
		goto a
	}
	af = a1
	goto az
aA:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	ci = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ac = ch
	G = ci
	z = cj
	aV = ck
	goto aB
aJ:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	a1 = 0
	goto d
aC:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aW = cr
	goto aD
aE:
	ct = m.G0
	r = ct - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	aX = 1
	aY = z >> (uint(aX) % 32)
	ad = (0 - z&aX) & aY
	ae = aY
	H = r
	goto aF
aG:
	m.StepsLeft = b - 1
	cv = Fn10207(m, G, 4347, H, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aJ
	}
	a0 = cv
	goto aH
aI:
	m.G0 = H + 16
	a1 = a0
	goto d
r:
	if j == 0 {
		u = j
		D = h
		E = n
		goto c
	}
	if j&3 != 0 {
		u = j
		D = h
		E = n
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&2048 != 0 {
		u = j
		D = h
		E = ag
		goto c
	}
	s = base.B2i32(ag&16415 != 16389)
	goto s
t:
	a2 = cK
	goto u
v:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(c == 1) != 0 {
		goto aK
	}
aL:
	goto w
aK:
	m.StepsLeft = b - 1
	Fn9568(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cM = m.G1
	if cM == a3 {
		d = j
		e = h
		f = s
		g = a3
		goto a
	}
	goto aL
x:
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if A == 0 {
		br = A
		at = h
		au = s
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cO < 0 {
		av = A
		T = h
		U = s
		goto aa
	}
	l = A
	ah = base.B2i32(h&-9 != 2)
	goto y
z:
	a4 = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if ai == 2 {
		bc = ai
		k = a4
		goto F
	}
	J = ai
	aj = a4
	goto A
B:
	a5 = 0
	cR = m.G1
	if cR == 2 {
		goto aM
	}
	K = y
	al = J
	a6 = a5
aN:
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	a7 = a5
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
	t = a6
aR:
	c8 = m.G1
	a9 = 0
	if base.B2i32(c8 == a9)|base.B2i32(a7 == a9) != 0 {
		goto aS
	}
aT:
	da = m.G1
	if da == 0 {
		goto aU
	}
e:
	dm = m.G1
	if dm == 1 {
		d = l
		e = J
		f = aj
		g = 2
		goto a
	}
	goto C
aM:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	K = cW
	al = cX
	a6 = cY
	goto aN
aV:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(am))) = K
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = t
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto e
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto aP
aQ:
	c7 = m.G0
	a8 = c7 - 16
	m.G0 = a8
	t = a8
	goto aR
aS:
	ba = 1
	m.StepsLeft = b - 1
	Fn10386(m, t, al, ba)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == ba {
		goto aV
	}
	goto aT
aU:
	db = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f3 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(K))) = f3
	dc = base.I32_div_s(db, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_s(dc)
	m.G0 = t + 16
	goto e
D:
	bb = aj
	goto E
G:
	L = bc
	goto H
I:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 3) != 0 {
		goto aW
	}
	bd = L
aX:
	N = bd
	goto J
aW:
	m.StepsLeft = b - 1
	dr = Fn7454(m, q)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		d = l
		e = L
		f = k
		g = 3
		goto a
	}
	bd = dr
	goto aX
K:
	m.StepsLeft = b - 1
	du = Fn10243(m, ab, l, N, k)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		d = l
		e = N
		f = k
		g = 4
		goto a
	}
	i = du
	goto L
M:
	if i < 0 {
		bz = l
		aA = i
		aB = k
		goto ai
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	dx = base.B2i32(be < 0)
	if be < 0 {
		aF = dx
		aG = i
		aH = k
		goto ao
	}
	if i == 0 {
		goto aY
	}
	bf = base.B2i32(1073741823 < uint32(i))
	if bf == 0 {
		goto aZ
	}
	an = bf
	goto N
aY:
	C = 0
	Q = i
	R = k
	goto b
aZ:
	bg = 1
	C = i<<(uint(bg)%32) | bg
	Q = i
	R = k
	goto b
O:
	ao = 0
	dz = m.G1
	if dz == 2 {
		goto a0
	}
	B = i
	bh = ao
	bi = ao
a1:
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	bj = ao
a3:
	dO = m.G1
	if dO == 0 {
		goto a4
	}
	O = bh
	P = bi
a5:
	dQ = m.G1
	bl = 0
	if base.B2i32(dQ == bl)|base.B2i32(bj == bl) != 0 {
		goto a6
	}
	o = O
a7:
	dT = m.G1
	if dT == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d4 = m.G1
	if d4 == 1 {
		d = an
		e = i
		f = k
		g = 5
		goto a
	}
	bq = bp
	goto P
a0:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	B = dE
	bh = dF
	bi = dG
	goto a1
a9:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(as))) = B
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = P
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bp = 0
	goto f
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bj = dN
	goto a3
a4:
	bk = B >> 31
	dP = *(*int32)(unsafe.Add(a, _consts[30]))
	O = dP
	P = bk ^ B - bk
	goto a5
a6:
	aq = 1
	m.StepsLeft = b - 1
	dR = Fn4221(m, O, aq, aq)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == aq {
		goto a9
	}
	o = dR
	goto a7
a8:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if ar&16384 != 0 {
		goto ba
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = P
	bn = ar
	bo = 1
bb:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bo
	if B < 0 {
		goto bc
	}
bd:
	bp = o
	goto f
ba:
	bm = ar&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = bm
	bo = P
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(o))) = bn & -8193
	goto bd
Q:
	m.G0 = y + 16
	m.StepsLeft = b
	return C
R:
	m.StepsLeft = b - 1
	Fn5227(m, u)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = u
		e = D
		f = E
		g = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ea = *(*int32)(unsafe.Add(a, _consts[71]))
	S = ea
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, S, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		d = S
		e = at
		f = au
		g = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aw = 0
	ef = m.G1
	if ef == 2 {
		goto be
	}
	bt = aw
	bu = aw
bf:
	em = m.G1
	if em == 2 {
		goto bg
	}
	bv = aw
bh:
	et = m.G1
	if et == 0 {
		goto bi
	}
	ay = bt
	az = bu
bj:
	ev = m.G1
	bx = 0
	if base.B2i32(ev == bx)|base.B2i32(bv == bx) != 0 {
		goto bk
	}
bl:
	ex = m.G1
	if ex == 0 {
		goto bm
	}
g:
	eH = m.G1
	if eH == 1 {
		d = av
		e = T
		f = U
		g = 8
		goto a
	}
	goto ac
be:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bs)))
	el = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = el
	bu = ek
	goto bf
bn:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(by))) = az
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ay
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto g
bg:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bv = es
	goto bh
bi:
	eu = m.G0
	ax = eu - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bw = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bw
	ay = bw
	az = ax
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn10196(m, ay)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = az + 16
	goto g
ad:
	eJ = *(*int32)(unsafe.Add(a, _consts[71]))
	V = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5083(m, V, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		d = V
		e = T
		f = U
		g = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eO = *(*int32)(unsafe.Add(a, _consts[70]))
	W = eO
	goto ak
al:
	bA = 0
	eQ = m.G1
	if eQ == 2 {
		goto bo
	}
	X = W
	aC = bA
bp:
	eX = m.G1
	if eX == 2 {
		goto bq
	}
	aD = bA
br:
	e4 = m.G1
	bC = 0
	if base.B2i32(e4 == bC)|base.B2i32(aD == bC) != 0 {
		goto bs
	}
	aE = X
bt:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aD == 1) != 0 {
		goto bu
	}
bv:
	e9 = m.G1
	if e9 == 0 {
		goto bw
	}
bx:
	fj = m.G1
	if fj == 1 {
		d = W
		e = aA
		f = aB
		g = 10
		goto a
	}
	goto am
bo:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bB)))
	eW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	X = eV
	aC = eW
	goto bp
h:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bF
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bE
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aC
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto bx
bq:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aD = e3
	goto br
bs:
	m.StepsLeft = b - 1
	e5 = Fn5209(m, X, aC)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bE = X
		bF = 0
		goto h
	}
	aE = e5
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5257(m, aE)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e8 = m.G1
	if e8 == bD {
		bE = aE
		bF = bD
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aI = 0
	fm = m.G1
	if fm == 2 {
		goto by
	}
	bI = aI
	bJ = aI
bz:
	ft = m.G1
	if ft == 2 {
		goto bA
	}
	bK = aI
bB:
	fA = m.G1
	if fA == 0 {
		goto bC
	}
	aK = bI
	aL = bJ
bD:
	fC = m.G1
	bM = 0
	if base.B2i32(fC == bM)|base.B2i32(bK == bM) != 0 {
		goto bE
	}
bF:
	fE = m.G1
	if fE == 0 {
		goto bG
	}
i:
	fO = m.G1
	if fO == 1 {
		d = aF
		e = aG
		f = aH
		g = 11
		goto a
	}
	goto aq
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	fs = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = fs
	bJ = fr
	goto bz
bH:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aL
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aK
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	goto i
bA:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bK = fz
	goto bB
bC:
	fB = m.G0
	aJ = fB - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	bL = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bL
	aK = bL
	aL = aJ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10196(m, aK)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bH
	}
	goto bF
bG:
	m.G0 = aL + 16
	goto i
ar:
	fQ = *(*int32)(unsafe.Add(a, _consts[71]))
	aM = fQ
	goto as
at:
	m.StepsLeft = b - 1
	Fn5083(m, aM, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = aM
		e = aG
		f = aH
		g = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ch, ci, cj, ck, cl, i, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var w, e, B, be, bf, Z, aa, I, C, cv, cw, cx, cy, cz, cA, cB int32
	var f, cC, cD, bg, cE, J, c, cF, aH, bh, cG, bi, aI, bj, cH, aJ int32
	var D, K, L, cI, bk, aK, cJ, cK, cL, cM, cN, bl, cO, cP, E, bm int32
	var cQ, cR, cS, cT, cU, cV, cW, aL, cX, bn, ab, bo, cY, ac, cZ, bp int32
	var c0, c1, aM, c2, N, bq, c3, c4, aN, c5, c6, br, c7, bs, c8, bt int32
	var bu, bv, c9, da, db, dc, dd, de, bw, df, dg, dh, aO, di, ad, dj int32
	var bx, aP, aQ, aR, aS, dk, dl, ae, dm, by, dn, do, j, aT, af, aU int32
	var d, dp, bz, dq, O, aV, dr, aW, P, bA, ds, Q, k, ag, x, F int32
	var l, dt, bB, du, bC, dv, dw, dx, dy, dz, bD, dA, dB, g, bE, dC int32
	var dD, dE, dF, dG, dH, dI, bF, dJ, dK, aX, dL, bG, aY, dM, dN, y int32
	var dO, bH, dP, bI, ah, dQ, dR, dS, dT, dU, dV, bJ, dW, dX, dY, R int32
	var dZ, A, d0, bK, ai, d1, d2, d3, aZ, d4, aj, ak, d5, d6, a0, d7 int32
	var d8, d9, ea, eb, a1, ec, ed, ee, h, bL, bM, ef, eg, eh, ei, ej int32
	var ek, el, S, em, en, bN, al, G, eo, ep, eq, T, er, bO, es, bP int32
	var et, eu, a2, ev, U, ew, bQ, ex, bR, ey, a3, ez, am, eA, eB, eC int32
	var bS, eD, eE, bT, an, bU, eF, eG, eH, bV, eI, ao, ap, aq, eJ, eK int32
	var eL, eM, eN, eO, a4, eP, eQ, eR, bW, eS, a5, eT, bX, ar, as, at int32
	var V, W, eU, eV, eW, bY, a6, H, au, eX, bZ, b0, a7, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, av, e6, e7, e8, e9, fa, fb, fc, fd, b1, b2 int32
	var fe, ff, b3, fg, fh, fi, fj, fk, fl, b4, fm, fn, fo, fp, fq, b5 int32
	var fr, b6, X, fs, ft, fu, fv, aw, ax, ay, az, fw, fx, fy, b7, b8 int32
	var b9, ca, cb, cc, fz, Y, aA, aB, aC, aD, aE, aF, fA, fB, fC, fD int32
	var fE, fF, a8, fG, fH, fI, aG, a9, ba, fJ, fK, fL, fM, fN, fO, fP int32
	var bb, fQ, cd, fR, fS, bc, fT, ce, fU, fV, cf, cg, fW, fX, fY, fZ int32
	var f0, f1, bd, f2, f3, f4, f5, f6, n, o, p, q, r, s, t, u int32
	var f7, f8, f9, ga, gb, gc, v, gd, ge, gf int32
	z = 0
	ch = m.G1
	if ch == 2 {
		goto p
	}
	w = l0
	e = l1
	B = l2
	be = z
	bf = z
	Z = z
	aa = z
	I = z
	C = z
q:
	cv = m.G1
	if cv == 2 {
		goto r
	}
	f = z
s:
	cC = m.G1
	if cC == 0 {
		goto t
	}
	J = be
	c = bf
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	D = J
	K = Z
	L = aa
w:
	cI = m.G1
	bk = 0
	if base.B2i32(cI == bk)|base.B2i32(f == bk) != 0 {
		goto x
	}
	ad = I
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	aP = D
	aQ = K
	aR = L
	aS = ad
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	ae = w
C:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	j = ae
	aT = aP
	af = aQ
	aU = aR
	d = aS
h:
	dp = m.G1
	if dp == 0 {
		goto G
	}
	Q = j
	k = e
	ag = aT
	x = af
	F = aU
	l = C
H:
	dt = m.G1
	if Q != 0 {
		goto I
	}
	bB = 1
J:
	if bB == 0 {
		aj = Q
		ak = ag
		goto i
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	A = Q
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	ai = ag
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	aZ = A
P:
	d4 = m.G1
	if d4 == 0 {
		b8 = aZ
		b9 = k
		ca = ai
		cb = x
		cc = F
		goto Q
	}
	aj = aZ
	ak = ai
i:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
S:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	a5 = aj
U:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	ar = a5
	as = k
	at = ak
	V = x
	W = F
W:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	eW = m.G1
	if eW == 0 {
		goto Z
	}
	a6 = ar
	H = as
	au = at
aa:
	eX = m.G1
	if eX == 0 {
		goto ab
	}
	a7 = a6
ac:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	b6 = a7
ae:
	X = b6
j:
	fs = m.G1
	if fs == 0 {
		goto af
	}
	aw = H
	ax = au
	ay = V
	az = W
ag:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
	b7 = X
ai:
	b8 = b7
	b9 = aw
	ca = ax
	cb = ay
	cc = az
Q:
	fz = m.G1
	if fz == 0 {
		goto aj
	}
	Y = b8
	aA = b9
	aB = ca
	aC = cb
	aD = cc
	aE = d
	aF = l
d:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	f6 = m.G1
	if f6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 36
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = cm
	e = cu
	B = cn
	be = co
	bf = cp
	Z = cq
	aa = cr
	I = cs
	C = ct
	goto q
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = u
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 36
	m.StepsLeft = b
	return 0
r:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	f = cB
	goto s
t:
	cD = m.G0
	bg = cD - 48
	m.G0 = bg
	cE = *(*int32)(unsafe.Add(a, uint32(B+12)))
	J = cE
	c = bg
	goto u
v:
	if J != 0 {
		aP = J
		aQ = Z
		aR = aa
		aS = I
		goto A
	}
	if w <= 0 {
		Y = w
		aA = e
		aB = J
		aC = Z
		aD = aa
		aE = I
		aF = C
		goto d
	}
	aH = 2
	bh = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aH)%32)+e-4)))
	cG = m.G0
	bi = 16
	aI = cG - bi
	m.G0 = aI
	m.StepsLeft = b - 1
	bj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bj
	cH = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	aJ = Fn10831(m, cH)
	a = m.M
	b = m.StepsLeft
	m.G0 = aI + bi
	if aJ != 0 {
		D = bh
		K = aH
		L = aJ
		goto w
	}
	j = w
	aT = bh
	af = aH
	aU = aJ
	d = 2
	goto h
x:
	aK = 0
	cJ = m.G1
	if cJ == 2 {
		goto an
	}
	E = D
	bm = aK
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	aL = aK
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	ab = bm
	bo = aK
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	ac = ab
au:
	cZ = m.G1
	bp = 0
	if base.B2i32(cZ == bp)|base.B2i32(aL == bp) != 0 {
		goto av
	}
	aM = E
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	N = aM
	bq = ac
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	aN = bq
aA:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aL == 1) != 0 {
		goto aB
	}
	bs = N
aC:
	c8 = m.G1
	if c8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		n = w
		o = e
		p = D
		q = K
		r = L
		s = I
		t = C
		u = 0
		goto a
	}
	ad = aO
	goto y
an:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bl)))
	cP = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	E = cO
	bm = cP
	goto ao
k:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bv
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	aO = 0
	goto e
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aL = cW
	goto aq
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = bn
	bo = bn & 32768
	goto as
at:
	if bo != 0 {
		N = E
		bq = ab
		goto ay
	}
	ac = int32(uint32(ab)>>16) & 15
	goto au
av:
	m.StepsLeft = b - 1
	c0 = Fn6003(m, E, ac)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bt = E
		bu = ac
		bv = 0
		goto k
	}
	aM = c0
	goto aw
ax:
	aO = aM
	goto e
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aN = c4
	goto aA
aB:
	m.StepsLeft = b - 1
	c6 = Fn6003(m, N, aN)
	a = m.M
	b = m.StepsLeft
	br = 1
	c7 = m.G1
	if c7 == br {
		bt = N
		bu = aN
		bv = br
		goto k
	}
	bs = c6
	goto aC
aD:
	aO = bs
	goto e
z:
	bx = w - 1
	if bx != 0 {
		j = bx
		aT = D
		af = K
		aU = L
		d = ad
		goto h
	}
	Y = 0
	aA = e
	aB = D
	aC = K
	aD = L
	aE = ad
	aF = C
	goto d
B:
	dl = *(*int32)(unsafe.Add(a, _consts[72]))
	ae = dl
	goto C
D:
	m.StepsLeft = b - 1
	Fn5083(m, ae, 25270147, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	dn = m.G1
	if dn == by {
		n = ae
		o = e
		p = aP
		q = aQ
		r = aR
		s = aS
		t = C
		u = by
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bz = 2
	if uint32(bz) <= uint32(j) {
		goto aE
	}
	O = 1
	aV = af
aF:
	if uint32(j) <= uint32(O) {
		aW = bz
		P = O
		goto aG
	}
	dr = *(*int32)(unsafe.Add(a, uint32(O<<2+e)))
	aW = dr
	P = O + 1
aG:
	bA = base.B2i32(P != j)
	if P != j {
		Y = j
		aA = e
		aB = bA
		aC = aV
		aD = P
		aE = d
		aF = aW
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = base.B2i32(2 < uint32(j))
	k = ds
	ag = bA
	x = aV
	F = P
	l = aW
	goto H
aE:
	dq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = 2
	aV = dq
	goto aF
I:
	bB = dt
	goto J
K:
	bC = 0
	dv = m.G1
	if dv == 2 {
		goto aH
	}
	g = k
	bE = bC
aI:
	dC = m.G1
	if dC == 2 {
		goto aJ
	}
	bF = bC
aK:
	dJ = m.G1
	if dJ == 0 {
		goto aL
	}
	aX = bE
aM:
	dL = m.G1
	bG = 0
	if base.B2i32(dL == bG)|base.B2i32(bF == bG) != 0 {
		goto aN
	}
	y = g
aO:
	dO = m.G1
	if dO == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dZ = m.G1
	if dZ == 1 {
		n = Q
		o = k
		p = ag
		q = x
		r = F
		s = d
		t = l
		u = 2
		goto a
	}
	A = R
	goto L
aH:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	dB = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	g = dA
	bE = dB
	goto aI
aQ:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aY
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aX
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	R = 0
	goto b
aJ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bF = dI
	goto aK
aL:
	if g&1 != 0 {
		goto aR
	}
	if g == 0 {
		goto f
	}
	if g&2 != 0 {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if dK&31 != 10 {
		goto f
	}
	R = g
	goto b
aR:
	R = g
	goto b
f:
	aX = 2
	goto aM
aN:
	aY = 0
	m.StepsLeft = b - 1
	dM = Fn11065(m, g, 3345, aY, aY)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aQ
	}
	y = dM
	goto aO
aP:
	if y == 10 {
		ah = aX
		goto g
	}
	if y&1 != 0 {
		goto aS
	}
	bH = 2
	if y == 0 {
		ah = bH
		goto g
	}
	if y&2 != 0 {
		ah = bH
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 != 10 {
		goto aT
	}
	bI = y
aU:
	ah = bI
g:
	R = ah
	goto b
aS:
	R = y
	goto b
aT:
	bI = 2
	goto aU
M:
	bK = base.B2i32(A == 2)
	if A == 2 {
		aj = A
		ak = bK
		goto i
	}
	ai = bK
	goto N
O:
	m.StepsLeft = b - 1
	d2 = Fn6554(m, B, A, x, d)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		n = A
		o = k
		p = ai
		q = x
		r = F
		s = d
		t = l
		u = 3
		goto a
	}
	aZ = d2
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto S
T:
	a0 = 0
	d7 = m.G1
	if d7 == 2 {
		goto aV
	}
	h = k
	bL = a0
	bM = a0
aW:
	ef = m.G1
	if ef == 2 {
		goto aX
	}
	S = a0
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	al = bL
	G = bM
a0:
	eo = m.G1
	if eo == 0 {
		goto a1
	}
	T = al
a2:
	er = m.G1
	if T != 0 {
		goto a3
	}
	bO = 1
a4:
	if bO != 0 {
		goto a5
	}
	U = T
a6:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(S == 1) != 0 {
		goto a7
	}
	a3 = h
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	am = a3
ba:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(S == 2) != 0 {
		goto bb
	}
	bS = am
bc:
	eD = m.G1
	if eD == 0 {
		goto bd
	}
	bT = bS
be:
	an = bT
	bU = U
bf:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(S == 3) != 0 {
		goto bg
	}
	bV = an
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eS = m.G1
	if eS == 1 {
		n = aj
		o = k
		p = ak
		q = x
		r = F
		s = d
		t = l
		u = 4
		goto a
	}
	a5 = bW
	goto U
aV:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 12
	eb = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	ed = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h = ec
	bL = ee
	bM = ed
	goto aW
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aq
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = G
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	bW = 0
	goto l
aX:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	S = el
	goto aY
aZ:
	en = m.G0
	bN = en - 16
	m.G0 = bN
	al = base.B2i32(h == 0)
	G = bN
	goto a0
a1:
	if al != 0 {
		goto m
	}
	if h&3 != 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if ep&31 == 5 {
		an = h
		bU = al
		goto bf
	}
m:
	eq = *(*int32)(unsafe.Add(a, _consts[68]))
	T = eq
	goto a2
a3:
	bO = er
	goto a4
a5:
	es = m.G1
	bP = 0
	if base.B2i32(es == bP)|base.B2i32(S == bP) != 0 {
		goto bj
	}
	a2 = T
bk:
	ev = m.G1
	if ev == 0 {
		goto bl
	}
bm:
	U = a2
	goto a6
bj:
	m.StepsLeft = b - 1
	et = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		ao = h
		ap = T
		aq = 0
		goto c
	}
	a2 = et
	goto bk
bl:
	*(*int32)(unsafe.Add(a, _consts[68])) = a2
	goto bm
a7:
	bQ = 0
	m.StepsLeft = b - 1
	ex = Fn11066(m, h, U, bQ, bQ, h)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ey = m.G1
	if ey == bR {
		ao = h
		ap = U
		aq = bR
		goto c
	}
	a3 = ex
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a3
	am = G + 12
	goto ba
bb:
	m.StepsLeft = b - 1
	eB = Fn9619(m, am)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		ao = am
		ap = U
		aq = 2
		goto c
	}
	bS = eB
	goto bc
bd:
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bT = eE
	goto be
bg:
	m.StepsLeft = b - 1
	eG = Fn5444(m, an)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ao = an
		ap = bU
		aq = 3
		goto c
	}
	bV = eG
	goto bh
bi:
	m.G0 = G + 16
	bW = bV
	goto l
V:
	bX = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(bX))) = a5
	ar = c + 40
	as = c + 36
	at = c + 32
	V = c + 12
	W = c + 28
	goto W
X:
	m.StepsLeft = b - 1
	Fn6365(m, ar, as, d, at, W, V)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = ar
		o = as
		p = at
		q = V
		r = W
		s = d
		t = l
		u = 5
		goto a
	}
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a6 = 438
	H = bY
	au = base.B2i32(bY == 2)
	goto aa
ab:
	if au != 0 {
		X = a6
		goto j
	}
	bZ = 0
	b0 = base.B2i32(H&1 == bZ)
	if b0 != bZ {
		a7 = b0
		goto ac
	}
	X = H >> 1
	goto j
ad:
	eZ = m.G1
	if eZ == 2 {
		goto bn
	}
	av = H
bo:
	e6 = m.G1
	e7 = m.G1
	if e7 == 2 {
		goto bp
	}
	b1 = 0
bq:
	if base.B2i32(e6 == 0)|base.B2i32(b1 == 0) != 0 {
		goto br
	}
	b3 = av
bs:
	fg = m.G1
	if fg == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fr = m.G1
	if fr == 1 {
		n = a7
		o = H
		p = au
		q = V
		r = W
		s = d
		t = l
		u = 6
		goto a
	}
	b6 = b5
	goto ae
bn:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	av = e5
	goto bo
bu:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = b2
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + b4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = av
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + b4
	b5 = 0
	goto n
bp:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	b1 = fd
	goto bq
br:
	b2 = 0
	m.StepsLeft = b - 1
	fe = Fn7480(m, av, b2)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		goto bu
	}
	b3 = fe
	goto bs
bt:
	b5 = b3
	goto n
af:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = fv
	ax = ft
	ay = c + 12
	az = fu
	goto ag
ah:
	m.StepsLeft = b - 1
	fx = Fn6370(m, B, aw, ax, az, ay, X)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		n = X
		o = aw
		p = ax
		q = ay
		r = az
		s = d
		t = l
		u = 7
		goto a
	}
	b7 = fx
	goto ai
aj:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
ak:
	fB = m.G1
	if fB == 2 {
		goto bv
	}
	aG = Y
	a9 = 1
	ba = 3
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	bb = 0
by:
	fQ = m.G1
	cd = 0
	if base.B2i32(fQ == cd)|base.B2i32(bb == cd) != 0 {
		goto bz
	}
	bc = aG
bA:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(bb == 1) != 0 {
		goto bB
	}
bC:
	fV = m.G1
	if fV == 0 {
		goto bD
	}
bE:
	f5 = m.G1
	if f5 == 1 {
		n = Y
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = 8
		goto a
	}
	goto al
bv:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 12
	fF = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	fH = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	aG = fG
	a9 = fH
	ba = fI
	goto bw
o:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cg
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cf
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ba
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	goto bE
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bb = fP
	goto by
bz:
	m.StepsLeft = b - 1
	fR = Fn10851(m, aG, a9, ba)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		cf = aG
		cg = 0
		goto o
	}
	bc = fR
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5257(m, bc)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fU = m.G1
	if fU == ce {
		cf = bc
		cg = ce
		goto o
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2, c, A int32
	var ar, B, f, as, h, a3, a4, a5, a6, a7, a8, a9, i, ba, bb, at int32
	var x, j, bc, bd, au, av, W, I, g, be, J, X, Y, bf, aw, bg int32
	var bh, ax, bi, ay, bj, az, K, k, C, bk, bl, aA, bm, L, bn, bo int32
	var bp, aB, bq, aC, d, y, l, br, bs, bt, e, bu, bv, aD, aE, Z int32
	var N, O, bw, P, aa, ab, bx, by, bz, aF, bA, aG, bB, aH, aI, aJ int32
	var aK, Q, R, S, bC, T, bD, aL, bE, bF, aM, bG, bH, aN, bI, bJ int32
	var ac, ad, ae, af, aO, bK, bL, ag, aP, z, D, E, F, G, H, bM int32
	var bN, bO, aQ, ah, ai, aj, ak, al, bP, bQ, U, bR, bS, bT, am, an int32
	var ao, ap, V, aq, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, w, b3, b4, b5 int32
	n = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	c = l0
	A = n
	ar = n
	B = n
	f = n
	as = n
	h = n
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	i = n
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	x = ar
	j = as
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	W = A
	I = x
	g = B
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	Y = W
n:
	bf = m.G1
	aw = 0
	if base.B2i32(bf == aw)|base.B2i32(i == aw) != 0 {
		goto o
	}
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	ax = Y
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	K = c
	k = ax
	C = I
t:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	L = K
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	d = L
	y = C
	l = h
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	e = f
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	Z = k
	N = y
	O = g
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	ab = Z
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bz = m.G1
	if bz == 0 {
		goto G
	}
	aF = ab
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
	z = d
	D = aF
	E = N
	F = O
	G = e
	H = l
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	aQ = z
	ah = D
	ai = E
	aj = F
	ak = G
	al = H
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	U = aQ
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	am = U
	an = ah
	ao = ai
	ap = aj
	V = ak
	aq = al
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aW
	A = a2
	ar = aX
	B = aY
	f = a1
	as = aZ
	h = a0
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto h
i:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	x = base.B2i32(c == 0)
	j = at
	goto j
k:
	if x != 0 {
		z = c
		D = A
		E = x
		F = B
		G = f
		H = h
		goto b
	}
	if c&3 != 0 {
		z = c
		D = A
		E = x
		F = B
		G = f
		H = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		z = c
		D = A
		E = x
		F = B
		G = f
		H = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	W = av
	I = av
	g = au
	goto l
m:
	J = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27754928 {
		ax = J
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto V
	}
	Y = X
	goto n
o:
	m.StepsLeft = b - 1
	Fn5123(m, I, 27754928)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = c
		q = Y
		r = I
		s = g
		t = f
		u = h
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = c + 20
	if g&1 == 0 {
		goto W
	}
	az = ay
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	K = az
	k = j + 12
	C = j + 8
	goto t
W:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bj
	goto X
u:
	m.StepsLeft = b - 1
	bl = Fn6644(m, K, k, C)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bm = m.G1
	if bm == aA {
		p = K
		q = k
		r = C
		s = g
		t = f
		u = h
		v = aA
		goto a
	}
	L = bl
	goto v
w:
	bo = base.B2i32(L == 0)
	if L == 0 {
		aQ = bo
		ah = k
		ai = C
		aj = g
		ak = f
		al = h
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(aB) < uint32(bq) {
		goto Y
	}
	aC = 4
Z:
	d = aB
	y = aC
	l = bp
	goto x
Y:
	aC = 2
	goto Z
y:
	m.StepsLeft = b - 1
	bs = Fn6638(m, 0, d, y)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = d
		q = k
		r = y
		s = g
		t = f
		u = l
		v = 2
		goto a
	}
	e = bs
	goto z
A:
	if e&3 != 0 {
		am = d
		an = k
		ao = y
		ap = g
		V = e
		aq = l
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv&31 != 12 {
		am = d
		an = k
		ao = y
		ap = g
		V = e
		aq = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aE = aD & -2
	Z = aE
	N = aE
	O = aD
	goto B
C:
	P = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27754928 {
		aF = P
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aa != 0 {
		P = aa
		goto aa
	}
	ab = aa
	goto D
E:
	m.StepsLeft = b - 1
	Fn5123(m, N, 27754928)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = d
		q = ab
		r = N
		s = O
		t = e
		u = l
		v = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = e + 20
	if O&1 == 0 {
		goto ab
	}
	aH = aG
ac:
	if d == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = d & 3
	aK = 0
	if 4 <= uint32(d) {
		goto ad
	}
	ad = aK
ae:
	ae = ad + l
	af = ad + aI
	aO = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bL = bK ^ -1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bL)
	ag = 1
	aP = aO - ag
	if aP != 0 {
		ae = ae + ag
		af = af + ag
		aO = aP
		goto af
	}
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bB
	goto ac
ad:
	Q = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + aI
	S = Q + l
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = -1
	bD = bC ^ T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bD)
	aL = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S+aL))))
	bF = bE ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aL))) = uint8(bF)
	aM = 2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S+aM))))
	bH = bG ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aM))) = uint8(bH)
	aN = 3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S+aN))))
	bJ = bI ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aN))) = uint8(bJ)
	ac = Q + 4
	if d&-4 != ac {
		Q = ac
		goto ag
	}
	if aJ == 0 {
		goto d
	}
	ad = ac
	goto ae
J:
	m.StepsLeft = b - 1
	Fn5124(m, z, 25219068)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = z
		q = D
		r = E
		s = F
		t = G
		u = H
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bQ = *(*int32)(unsafe.Add(a, _consts[74]))
	U = bQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn5083(m, U, 25377407, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		p = U
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5124(m, V, 25219068)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = am
		q = an
		r = ao
		s = ap
		t = V
		u = aq
		v = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var n, g, k, c, X, Y, Z, aV, aW, aX, aY, aZ, a0, a1, r, a2 int32
	var a3, aa, ab, a4, a5, ac, D, ad, ae, af, ag, a6, a7, ah, a8, a9 int32
	var E, ai, s, aj, ba, t, ak, h, e, bb, al, bc, F, am, bd, G int32
	var be, u, bf, bg, an, bh, H, o, v, p, bi, ao, bj, bk, I, bl int32
	var i, w, x, bm, bn, ap, bo, J, y, z, bp, bq, aq, br, ar, K int32
	var q, as, bs, L, at, N, O, bt, P, au, av, aw, bu, bv, ax, bw int32
	var bx, A, B, ay, az, aA, by, bz, aB, aC, aD, Q, bA, bB, bC, R int32
	var aE, aF, aG, bD, bE, bF, S, T, U, V, W, bG, bH, bI, bJ, bK int32
	var bL, j, bM, bN, bO int32
	var C, aH int64
	l = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	d = l0
	n = l1
	g = l2
	k = l3
	c = l4
	X = l
	Y = l
	Z = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	r = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	t = X
	ak = l
	h = Y
	e = Z
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	o = g
	v = t
	p = h
m:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(r == ao) != 0 {
		goto n
	}
	I = v
o:
	bl = m.G1
	if bl == 0 {
		K = o
		q = I
		as = p
		goto p
	}
	i = o
	w = I
	x = p
a:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	y = w
	z = x
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	ar = y
t:
	K = i
	q = ar
	as = z
p:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	N = n
	O = as
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	R = N
	aE = K
	aF = q
	aG = O
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
c:
	bF = m.G1
	if bF == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d = aN
	n = aO
	g = aP
	k = aQ
	c = aR
	X = aS
	Y = aT
	Z = aU
	goto g
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 32
	m.StepsLeft = b
	return
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto i
j:
	a3 = m.G0
	aa = a3 - 32
	m.G0 = aa
	if c == 0 {
		s = d
		goto d
	}
	if c&1 != 0 {
		goto B
	}
	D = d
	ad = c
C:
	if c == 1 {
		s = D
		goto d
	}
	ae = D
	af = ad
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+104)))
	ah = *(*int32)(unsafe.Add(a, uint32(a7+ag)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+86))))
	if a8&32 != 0 {
		goto E
	}
	E = 0
F:
	ai = af - 2
	if ai != 0 {
		ae = E
		af = ai
		goto D
	}
	s = E
d:
	aj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj+86))))
	t = s
	ak = base.B2i32(ba&32 == 0)
	h = aj
	e = aa
	goto k
B:
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if a4&32 != 0 {
		goto G
	}
	ac = 0
H:
	D = ac
	ad = c - 1
	goto C
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+104)))
	ac = a5
	goto H
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+104)))
	E = a9
	goto F
l:
	if ak == 0 {
		goto I
	}
J:
	C = *(*int64)(unsafe.Add(a, uint32(h+16)))
	F = base.I32_wrap_i64(C)
	aH = C & 1
	if aH == 0 {
		goto K
	}
	am = h + 17
L:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bd&64 == 0 {
		i = g
		w = F
		x = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aH == 0 {
		goto M
	}
	if C&16384 == 0 {
		u = 0
		goto e
	}
	u = base.I32_wrap_i64(int64(uint64(C)>>40))&255 - 1
e:
	bf = base.B2i32(G-u != k)
	if G-u != k {
		i = g
		w = bf
		x = G
		goto a
	}
	if g != 0 {
		goto N
	}
	an = -1
O:
	bh = *(*int32)(unsafe.Add(a, uint32(g+20)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k<<(uint(H)%32) + 5
	o = e + 16
	v = an
	p = bh
	goto m
I:
	al = *(*int32)(unsafe.Add(a, uint32(h+108)))
	bc = base.B2i32(t != al)
	if t != al {
		i = g
		w = bc
		x = h
		goto a
	}
	goto J
K:
	am = F
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(F+20)))
	u = be
	goto e
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = bg >> 15
	goto O
n:
	m.StepsLeft = b - 1
	bj = Fn6783(m, d, v, p, 30, 2, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		S = n
		T = o
		U = v
		V = p
		W = 0
		goto b
	}
	I = bj
	goto o
q:
	if i != 0 {
		goto P
	}
	ap = -1
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(i+20)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c<<(uint(J)%32) | J
	*(*int32)(unsafe.Add(a, uint32(e))) = k<<(uint(J)%32) + 5
	y = ap
	z = bo
	goto r
P:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = bn >> 15
	goto Q
s:
	m.StepsLeft = b - 1
	bq = Fn6783(m, d, y, z, 28, 2, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		S = n
		T = i
		U = y
		V = z
		W = aq
		goto b
	}
	ar = bq
	goto t
u:
	L = n + 12
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = at
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(at+4))) = q
	N = base.B2i32(c <= 0)
	O = L
	goto v
w:
	if N != 0 {
		goto c
	}
	if c != 1 {
		goto R
	}
	ay = K
	az = d
	aA = O
S:
	by = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+104)))
	aB = ay
	aC = bz
	aD = aA
T:
	Q = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(bA+(bB-k)<<2)))
	R = bC
	aE = aB
	aF = Q
	aG = aD
	goto x
R:
	P = c & 1
	au = d
	av = c & 2147483646
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	bu = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+104)))
	ax = *(*int32)(unsafe.Add(a, uint32(bv+aw)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax+86))))
	if bw&32 != 0 {
		goto V
	}
	A = 0
W:
	B = av - 2
	if B != 0 {
		au = A
		av = B
		goto U
	}
	if P == 0 {
		aB = P
		aC = A
		aD = B
		goto T
	}
	ay = P
	az = A
	aA = B
	goto S
V:
	bx = *(*int32)(unsafe.Add(a, uint32(ax+104)))
	A = bx
	goto W
y:
	m.StepsLeft = b - 1
	Fn6796(m, d, c, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		S = R
		T = aE
		U = aF
		V = aG
		W = 2
		goto b
	}
	goto c
z:
	m.G0 = e + 32
	goto A
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b3, b4, b5, b6, b7, g, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, v, w, D, ah, G, aO, aP, aQ, H, I, ci, cj, ck, cl, cm int32
	var cn, co, h, cp, cq, E, aR, aS, c, ai, z, cr, aT, aU, cs, ct int32
	var cu, cv, cw, cx, cy, aj, cz, cA, cB, cC, cD, cE, cF, cG, aV, aW int32
	var cH, cI, aX, cJ, cK, cL, cM, cN, cO, aY, cP, cQ, cR, cS, cT, aZ int32
	var cU, J, cV, cW, a0, cX, cY, cZ, c0, c1, c2, c3, ak, c4, c5, c6 int32
	var c7, c8, c9, da, db, a1, a2, dc, dd, K, de, df, dg, dh, di, dj int32
	var a3, dk, dl, dm, dn, do, a4, a5, dp, x, dq, dr, a6, j, k, ds int32
	var dt, du, dv, dw, dx, dy, a7, dz, dA, al, L, dB, dC, dD, dE, dF int32
	var dG, dH, a8, dI, dJ, a9, dK, ba, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bb, dT, dU, dV, dW, dX, dY, bc, am, dZ, bd, y, d0, u, d1, d2 int32
	var d3, A, d4, be, an, B, d5, ao, N, bf, bg, bh, bi, d6, d7, d8 int32
	var O, F, d9, ea, eb, bj, ec, ap, P, Q, ed, aq, ee, ef, eg, eh int32
	var ei, ar, ej, ek, el, d, bk, bl, em, en, eo, ep, eq, er, es, as int32
	var et, eu, ev, ew, ex, ey, ez, bm, eA, bn, eB, bo, R, S, eC, eD int32
	var T, eE, bp, eF, bq, eG, br, at, au, eH, eI, av, eJ, bs, eK, bt int32
	var bu, bv, bw, eL, eM, eN, eO, eP, eQ, aw, eR, eS, eT, eU, eV, bx int32
	var U, V, eW, W, eX, ax, eY, eZ, e0, e1, e2, ay, e3, e4, e5, e int32
	var by, bz, e6, e7, e8, e9, fa, fb, fc, az, fd, fe, ff, fg, fh, fi int32
	var fj, bA, fk, bB, fl, bC, X, Y, fm, fn, Z, fo, bD, fp, bE, fq int32
	var bF, aA, aB, fr, fs, aC, ft, bG, fu, bH, bI, bJ, bK, fv, fw, fx int32
	var fy, fz, fA, aD, fB, fC, fD, fE, fF, fG, aa, fH, fI, fJ, bL, aE int32
	var ab, fK, ac, fL, aF, fM, fN, fO, fP, fQ, aG, fR, fS, fT, f, bM int32
	var bN, fU, fV, fW, fX, fY, fZ, f0, aH, f1, f2, f3, f4, f5, f6, f7 int32
	var bO, f8, bP, f9, bQ, ad, ae, ga, gb, af, gc, bR, gd, bS, ge, bT int32
	var aI, aJ, gf, gg, aK, gh, bU, gi, bV, bW, bX, bY, gj, gk, gl, gm int32
	var gn, gp, aL, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, aM int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, bZ, gK, gL, gM, gN, gO, gP, gQ int32
	var b0, gR, gS, gT, gU, gV, gW, gX, l, n, o, p, q, r, s, t int32
	var gY, gZ, g0, g1, g2, g3, i, g4, g5, g6 int32
	var g7, ag, b1, b2, aN, g8, g9 int64
	C = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	v = l0
	w = l1
	D = l2
	ah = l3
	ag = l4
	G = l5
	aO = C
	aP = C
	aQ = C
	H = C
	I = C
n:
	ci = m.G1
	if ci == 2 {
		goto o
	}
	h = C
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	c = aO
	ai = aP
	z = aQ
r:
	cr = m.G1
	aT = 0
	if base.B2i32(cr == aT)|base.B2i32(h == aT) != 0 {
		goto s
	}
	J = ai
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
v:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	x = J
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	j = H
	k = I
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
B:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
F:
	dY = m.G1
	if dY != 0 {
		goto G
	}
	bc = 1
H:
	am = bc
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
K:
	y = am
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	u = D
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	A = x
P:
	d4 = m.G1
	if d4 == 0 {
		goto Q
	}
	an = v
	B = w
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	O = an
	F = B
T:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	bj = O
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	P = bj
	Q = A
X:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	bx = P
	U = F
	V = Q
ab:
	eW = m.G1
	if eW != 0 {
		goto ac
	}
	W = c + 40
ad:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
	aa = W
ah:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	fJ = m.G1
	if fJ == 0 {
		goto ak
	}
	bL = aa
	aE = U
	ab = V
al:
	fK = m.G1
	if fK != 0 {
		goto am
	}
	ac = c + 40
an:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
ar:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 48
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g7 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = b8
	w = ch
	D = b9
	ah = ca
	ag = g7
	G = cb
	aO = cc
	aP = cd
	aQ = ce
	H = cf
	I = cg
	goto n
a:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = t
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 48
	m.StepsLeft = b
	return 0
o:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	h = co
	goto p
q:
	cq = m.G0
	E = cq - 208
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+204)) = v
	aR = E + 40
	aS = 0
	base.MemoryFill(m, aR, aS, int32(160))
	c = E
	ai = aR
	z = aS
	goto r
s:
	aU = 0
	cs = m.G1
	if cs == 2 {
		goto at
	}
	aj = aU
au:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto av
	}
	aV = aU
aw:
	if base.B2i32(cz == 0)|base.B2i32(aV == 0) != 0 {
		goto ax
	}
	aX = aj
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cU = m.G1
	if cU == 1 {
		l = v
		n = w
		o = D
		p = ai
		q = z
		r = H
		s = I
		t = 0
		goto a
	}
	J = aZ
	goto t
at:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aj = cy
	goto au
aA:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aY
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aY
	aZ = 0
	goto e
av:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aV = cG
	goto aw
ax:
	aW = 1
	m.StepsLeft = b - 1
	cH = Fn5661(m, aW, 12)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aW {
		goto aA
	}
	aX = cH
	goto ay
az:
	aZ = aX
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	goto v
w:
	a0 = 0
	cX = m.G1
	if cX == 2 {
		goto aB
	}
	ak = a0
aC:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	a1 = a0
aE:
	if base.B2i32(c4 == 0)|base.B2i32(a1 == 0) != 0 {
		goto aF
	}
	K = ak
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	dp = m.G1
	if dp == a5 {
		l = v
		n = w
		o = D
		p = J
		q = z
		r = H
		s = I
		t = a5
		goto a
	}
	x = a4
	goto x
aB:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ak = c3
	goto aC
aI:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a3
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + a3
	a4 = 0
	goto f
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a1 = db
	goto aE
aF:
	a2 = 1
	m.StepsLeft = b - 1
	dc = Fn5661(m, a2, 52)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a2 {
		goto aI
	}
	K = dc
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	a4 = K
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	dr = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	a6 = base.I32_extend16_s(dr<<8) >> 14
	j = a6 + 1
	k = a6
	goto z
A:
	switch j {
	case 0:
		y = z
		goto L
	case 1:
		am = z
		goto I
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto B
C:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	al = 25294842
	L = c
aK:
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	a8 = 0
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dK = m.G1
	ba = 0
	if base.B2i32(dK == ba)|base.B2i32(a8 == ba) != 0 {
		goto aP
	}
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
aS:
	dW = m.G1
	if dW == 1 {
		l = v
		n = w
		o = D
		p = x
		q = z
		r = j
		s = k
		t = 2
		goto a
	}
	goto D
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(a7)))
	dA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	al = dz
	L = dA
	goto aK
aT:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = al
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = L
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aS
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a8 = dH
	goto aM
aN:
	dJ = m.G0
	a9 = dJ - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = L
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5111(m, al, L)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bc = z
	goto H
J:
	if am != 0 {
		goto aU
	}
	bd = -1
aV:
	*(*uint8)(unsafe.Add(a, uint32(x+45))) = uint8(bd)
	goto K
aU:
	bd = 1
	goto aV
M:
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(x+16))) = D
	u = c + 40
	goto N
O:
	m.StepsLeft = b - 1
	d2 = Fn6902(m, u, v, w, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		l = v
		n = w
		o = u
		p = x
		q = y
		r = j
		s = k
		t = 3
		goto a
	}
	A = d2
	goto P
Q:
	be = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = base.B2i32(be == 0)
	B = be
	goto R
S:
	if an == 0 {
		goto aW
	}
aX:
	d7 = base.B2i32(A != 2)
	if A != 2 {
		bL = d7
		aE = B
		ab = A
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	O = d8
	F = c + 32
	goto T
aW:
	ao = *(*int32)(unsafe.Add(a, uint32(B+180)))
	N = *(*int32)(unsafe.Add(a, uint32(B+176)))
	if ao != N {
		goto aY
	}
	bh = N
aZ:
	bi = *(*int32)(unsafe.Add(a, uint32(B+172)))
	m.StepsLeft = b - 1
	b1 = Fn12297(m, bi, bh-bi)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	if uint64(b2) < uint64(b1) {
		goto a0
	}
	aN = b2
a1:
	d6 = base.B2i32(aN != ag)
	if aN != ag {
		bx = d6
		U = B
		V = A
		goto ab
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	bf = Fn11905(m, ao, 10, N-ao)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto a2
	}
	bg = N
a3:
	bh = bg
	goto aZ
a2:
	bg = bf + 1
	goto a3
a0:
	aN = b1
	goto a1
U:
	m.StepsLeft = b - 1
	ea = Fn11728(m, O, 3432, F)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		l = O
		n = F
		o = u
		p = A
		q = y
		r = j
		s = k
		t = 4
		goto a
	}
	bj = ea
	goto V
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ap != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 200
	P = c + 40
	Q = ap
	goto X
a4:
	m.StepsLeft = b - 1
	Fn6906(m, c+16, c+72, ap)
	a = m.M
	b = m.StepsLeft
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = g9
	goto a5
Y:
	aq = 0
	ee = m.G1
	if ee == 2 {
		goto a6
	}
	d = P
	bk = aq
	bl = aq
a7:
	em = m.G1
	if em == 2 {
		goto a8
	}
	as = aq
a9:
	et = m.G1
	if et == 0 {
		goto ba
	}
	R = bk
	S = bl
bb:
	eC = m.G1
	if eC == 0 {
		goto bc
	}
	T = S
bd:
	eE = m.G1
	bp = 0
	if base.B2i32(eE == bp)|base.B2i32(as == bp) != 0 {
		goto be
	}
bf:
	bq = T
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
	at = R
	au = bq
bi:
	eH = m.G1
	if eH == 0 {
		goto bj
	}
	av = d
bk:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(as == 1) != 0 {
		goto bl
	}
b:
	eU = m.G1
	if eU == 1 {
		l = P
		n = F
		o = u
		p = Q
		q = y
		r = j
		s = k
		t = 5
		goto a
	}
	goto Z
a6:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ar)))
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d = ej
	bk = el
	bl = ek
	goto a7
g:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bw
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bt
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bu
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	goto b
a8:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	as = es
	goto a9
ba:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d+152))))
	if eu != 1 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+116)))
	ew = *(*int32)(unsafe.Add(a, uint32(d+72)))
	m.StepsLeft = b - 1
	ex = Fn11943(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, ev, ex<<2)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if ey != 1 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn5750(m, ez)
	a = m.M
	b = m.StepsLeft
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bm != 0 {
		goto bm
	}
bn:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn11619(m, eA)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bn != 0 {
		goto bo
	}
bp:
	eB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn11875(m, eB)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(d+28)))
	R = bo
	S = base.B2i32(bo == 0)
	goto bb
bm:
	m.StepsLeft = b - 1
	Fn11985(m, bm)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn12277(m, bn)
	a = m.M
	b = m.StepsLeft
	goto bp
bc:
	if S != 0 {
		bq = S
		goto bg
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d+24)))
	T = eD
	goto bd
be:
	m.StepsLeft = b - 1
	Fn9584(m, T, R)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bt = d
		bu = R
		bv = T
		bw = 0
		goto g
	}
	goto bf
bh:
	br = *(*int32)(unsafe.Add(a, uint32(d+20)))
	at = br
	au = base.B2i32(br == 0)
	goto bi
bj:
	if au != 0 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = eI
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn9584(m, av, at)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eK = m.G1
	if eK == bs {
		bt = av
		bu = at
		bv = au
		bw = bs
		goto g
	}
	goto b
aa:
	m.G0 = c + 208
	m.StepsLeft = b
	return base.B2i32(Q != 0)
ac:
	W = bx
	goto ad
ae:
	ax = 0
	eY = m.G1
	if eY == 2 {
		goto bq
	}
	e = W
	by = ax
	bz = ax
br:
	e6 = m.G1
	if e6 == 2 {
		goto bs
	}
	az = ax
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	X = by
	Y = bz
bv:
	fm = m.G1
	if fm == 0 {
		goto bw
	}
	Z = Y
bx:
	fo = m.G1
	bD = 0
	if base.B2i32(fo == bD)|base.B2i32(az == bD) != 0 {
		goto by
	}
bz:
	bE = Z
bA:
	fq = m.G1
	if fq == 0 {
		goto bB
	}
	aA = X
	aB = bE
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
	aC = e
bE:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(az == 1) != 0 {
		goto bF
	}
c:
	fE = m.G1
	if fE == 1 {
		l = W
		n = U
		o = u
		p = V
		q = y
		r = j
		s = k
		t = 6
		goto a
	}
	goto af
bq:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e = e3
	by = e5
	bz = e4
	goto br
i:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bK
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bI
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 12
	goto c
bs:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	az = fc
	goto bt
bu:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e+152))))
	if fe != 1 {
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e+116)))
	fg = *(*int32)(unsafe.Add(a, uint32(e+72)))
	m.StepsLeft = b - 1
	fh = Fn11943(m, fg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, ff, fh<<2)
	a = m.M
	b = m.StepsLeft
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if fi != 1 {
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn5750(m, fj)
	a = m.M
	b = m.StepsLeft
j:
	bA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bA != 0 {
		goto bG
	}
bH:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn11619(m, fk)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bB != 0 {
		goto bI
	}
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn11875(m, fl)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+28)))
	X = bC
	Y = base.B2i32(bC == 0)
	goto bv
bG:
	m.StepsLeft = b - 1
	Fn11985(m, bA)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn12277(m, bB)
	a = m.M
	b = m.StepsLeft
	goto bJ
bw:
	if Y != 0 {
		bE = Y
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Z = fn
	goto bx
by:
	m.StepsLeft = b - 1
	Fn9584(m, Z, X)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		bH = e
		bI = X
		bJ = Z
		bK = 0
		goto i
	}
	goto bz
bB:
	bF = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aA = bF
	aB = base.B2i32(bF == 0)
	goto bC
bD:
	if aB != 0 {
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aC = fs
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn9584(m, aC, aA)
	a = m.M
	b = m.StepsLeft
	bG = 1
	fu = m.G1
	if fu == bG {
		bH = aC
		bI = aA
		bJ = aB
		bK = bG
		goto i
	}
	goto c
ag:
	fG = *(*int32)(unsafe.Add(a, _consts[72]))
	aa = fG
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5083(m, aa, 25292106, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		l = aa
		n = U
		o = u
		p = V
		q = y
		r = j
		s = k
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ac = bL
	goto an
ao:
	aF = 0
	fM = m.G1
	if fM == 2 {
		goto bK
	}
	f = ac
	bM = aF
	bN = aF
bL:
	fU = m.G1
	if fU == 2 {
		goto bM
	}
	aH = aF
bN:
	f1 = m.G1
	if f1 == 0 {
		goto bO
	}
	ad = bM
	ae = bN
bP:
	ga = m.G1
	if ga == 0 {
		goto bQ
	}
	af = ae
bR:
	gc = m.G1
	bR = 0
	if base.B2i32(gc == bR)|base.B2i32(aH == bR) != 0 {
		goto bS
	}
bT:
	bS = af
bU:
	ge = m.G1
	if ge == 0 {
		goto bV
	}
	aI = ad
	aJ = bS
bW:
	gf = m.G1
	if gf == 0 {
		goto bX
	}
	aK = f
bY:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(aH == 1) != 0 {
		goto bZ
	}
d:
	gt = m.G1
	if gt == 1 {
		l = ac
		n = aE
		o = u
		p = ab
		q = y
		r = j
		s = k
		t = 8
		goto a
	}
	goto ap
bK:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 12
	fQ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(aG)))
	fS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f = fR
	bM = fT
	bN = fS
	goto bL
k:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = bY
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bW
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto d
bM:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	aH = f0
	goto bN
bO:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if f2 != 1 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f+116)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	f5 = Fn11943(m, f4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, f3, f5<<2)
	a = m.M
	b = m.StepsLeft
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if f6 != 1 {
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5750(m, f7)
	a = m.M
	b = m.StepsLeft
l:
	bO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bO != 0 {
		goto b0
	}
b1:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn11619(m, f8)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bP != 0 {
		goto b2
	}
b3:
	f9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11875(m, f9)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ad = bQ
	ae = base.B2i32(bQ == 0)
	goto bP
b0:
	m.StepsLeft = b - 1
	Fn11985(m, bO)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn12277(m, bP)
	a = m.M
	b = m.StepsLeft
	goto b3
bQ:
	if ae != 0 {
		bS = ae
		goto bU
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f+24)))
	af = gb
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn9584(m, af, ad)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		bV = f
		bW = ad
		bX = af
		bY = 0
		goto k
	}
	goto bT
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aI = bT
	aJ = base.B2i32(bT == 0)
	goto bW
bX:
	if aJ != 0 {
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aK = gg
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn9584(m, aK, aI)
	a = m.M
	b = m.StepsLeft
	bU = 1
	gi = m.G1
	if gi == bU {
		bV = aK
		bW = aI
		bX = aJ
		bY = bU
		goto k
	}
	goto d
aq:
	gv = m.G1
	if gv == 2 {
		goto b4
	}
	aM = ab
b5:
	gC = m.G1
	gD = m.G1
	if gD == 2 {
		goto b6
	}
	bZ = 0
b7:
	if base.B2i32(gC == 0)|base.B2i32(bZ == 0) != 0 {
		goto b8
	}
b9:
	gL = m.G1
	if gL == 0 {
		goto ca
	}
cb:
	gW = m.G1
	if gW == 1 {
		l = ac
		n = aE
		o = u
		p = ab
		q = y
		r = j
		s = k
		t = 9
		goto a
	}
	goto ar
b4:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	aM = gB
	goto b5
cc:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + b0
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = aM
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + b0
	goto cb
b6:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bZ = gJ
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5281(m, aM, 6, 10)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto cc
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bg, bh, bi, bj, bk, K, bl, bm, bn, d, f, am, bo, bp, bq int32
	var br, bs, bt, bu, L, bv, k, bw, N, bx, by, an, v, bz, O, ao int32
	var bA, bB, P, ap, bC, bD, Q, aq, bE, bF, ar, w, bG, R, x, bH int32
	var c, i, bI, as, bJ, bK, at, au, bL, bM, av, bN, aw, bO, ax, bP int32
	var bQ, S, ay, az, bR, aA, bS, bT, aB, bU, bV, T, bW, U, V, W int32
	var aC, bX, bY, bZ, b0, y, z, X, b1, aD, Y, b2, b3, b4, b5, b6 int32
	var Z, b7, b8, b9, aa, aE, ab, ca, cb, cc, cd, ce, cf, cg, l, ch int32
	var ci, n, A, ac, cj, aF, aG, ck, cl, o, cm, p, cn, ad, ae, co int32
	var aH, cp, cq, j, cr, cs, ct, cu, cv, q, cw, cx, cy, aI, cz, B int32
	var C, D, cA, cB, cC, cD, cE, cF, af, cG, cH, cI, aJ, cJ, E, cK int32
	var cL, aK, cM, aL, cN, F, r, aM, cO, aN, cP, cQ, ag, cR, cS, ah int32
	var cT, aO, cU, cV, G, s, aP, cW, aQ, cX, cY, H, aR, cZ, aS, c0 int32
	var c1, I, t, aT, c2, aU, c3, c4, ai, aV, c5, aW, c6, c7, g, e int32
	var h, c8, aj, aX, c9, aY, da, db, aZ, dc, a0, dd, a1, de, df, a2 int32
	var u, dg, a3, J, dh, a4, a5, di, dj, dk, dl, dm, dn, ak, do, dp int32
	var dq int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	al = 0
	bg = m.G1
	if bg == 2 {
		goto m
	}
	d = l0
	f = l1
	am = al
n:
	bo = m.G1
	if bo == 2 {
		goto o
	}
	L = al
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	c = f
	i = am
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	y = d
	z = c
	X = i
t:
	b1 = m.G1
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(L == aD) != 0 {
		goto u
	}
	E = z
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(L == 1) != 0 {
		goto w
	}
	aL = y
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	F = aL
	r = E
	aM = X
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	G = F
	s = r
	aP = aM
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	I = G
	t = s
	aT = aP
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	g = I
	e = t
	h = aT
a:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	a2 = h
G:
	u = a2
b:
	dg = m.G1
	if dg != 0 {
		goto H
	}
	a3 = 1
I:
	J = a3
d:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = bl
	f = bn
	am = bm
	goto n
f:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a5
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = X
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	m.StepsLeft = b
	return 0
o:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	L = bu
	goto p
q:
	k = 0
	bw = m.G0
	N = bw - 16
	if f == k {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if bx&31 != 20 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = by
g:
	bH = *(*int32)(unsafe.Add(a, uint32(x+12)))
	c = x
	i = bH - 4
	goto r
e:
	if 44799 < uint32(f) {
		goto K
	}
	an = 8
L:
	v = int32(uint32(f) >> (uint(an) % 32))
	if v == 0 {
		R = k
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(bz) <= uint32(v) {
		R = k
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	ao = O + 20
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bA&1 == 0 {
		goto M
	}
	P = ao
N:
	ap = int32(uint32(v) >> 9)
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bC) <= uint32(ap) {
		w = k
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(bD+ap<<2)))
	if Q == 0 {
		w = k
		goto i
	}
	aq = Q + 20
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if bE&1 == 0 {
		goto O
	}
	ar = aq
P:
	w = ar + v&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = N + 12
	if w == 0 {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = bG
h:
	x = R
	goto g
K:
	an = 12
	goto L
M:
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	P = bB
	goto N
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bF
	goto P
Q:
	x = 0
	goto g
s:
	switch i {
	case 0:
		goto R
	default:
		g = d
		e = c
		h = i
		goto a
	case 3:
		F = d
		r = c
		aM = i
		goto z
	case 5:
	case 8:
		goto S
	case 11:
		I = d
		t = c
		aT = i
		goto D
	case 14:
		G = d
		s = c
		aP = i
		goto B
	}
	aB = c + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bU&32 != 0 {
		goto T
	}
	T = aB
U:
	a8 = *(*int64)(unsafe.Add(a, uint32(T)))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	bW = base.B2i32(a8^7165064701932827509|(a9^107) != 0)
	if a8^7165064701932827509|(a9^107) != 0 {
		g = d
		e = c
		h = bW
		goto a
	}
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ba = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if ba&1 == 0 {
		goto V
	}
	W = V + 17
W:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aC&4096 != 0 {
		J = U
		goto d
	}
	bX = aC | 4096
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, _consts[37]))
	bZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if int32(uint32(bZ)>>4)&1 == 0 {
		J = U
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V+32)))
	y = bY + 692
	z = b0
	X = U
	goto t
S:
	ax = c + 16
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bP&32 != 0 {
		goto X
	}
	S = ax
Y:
	a6 = *(*int64)(unsafe.Add(a, uint32(S)))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(S+8))))
	ay = base.B2i32(a6^7088495863393971817|(a7^1801678700) != 0)
	if a6^7088495863393971817|(a7^1801678700) != 0 {
		g = d
		e = c
		h = ay
		goto a
	}
	az = 4
	bR = *(*int32)(unsafe.Add(a, uint32(d+az)))
	aA = bR + 85
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bT = bS | az
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bT)
	u = ay
	goto b
R:
	as = c + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bJ&32 != 0 {
		goto Z
	}
	at = as
aa:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	bL = base.B2i32(au != 1717658988)
	if au != 1717658988 {
		g = d
		e = c
		h = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	av = bM + 85
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = 1
	bO = bN | aw
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bO)
	m.StepsLeft = b
	return aw
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bK
	goto aa
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	S = bQ
	goto Y
T:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = bV
	goto U
V:
	W = base.I32_wrap_i64(ba)
	goto W
u:
	Y = 0
	b2 = m.G1
	if b2 == 2 {
		goto ab
	}
	aa = z
	aE = Y
	ab = Y
ac:
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	l = Y
ae:
	ch = m.G1
	if ch == 0 {
		goto af
	}
	A = aa
	ac = aE
ag:
	cj = m.G1
	aF = 0
	if base.B2i32(cj == aF)|base.B2i32(l == aF) != 0 {
		goto ah
	}
	o = A
ai:
	cm = m.G1
	if cm != 0 {
		goto aj
	}
	p = base.B2i32(o&1 == 0)
ak:
	cn = m.G1
	if cn == 0 {
		goto al
	}
	ae = o
am:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 1) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		goto ap
	}
	j = ae
aq:
	cr = m.G1
	if cr == 0 {
		goto ar
	}
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 2) != 0 {
		goto at
	}
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	q = j
j:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 3) != 0 {
		goto aw
	}
	aI = q
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cJ = m.G1
	if cJ == 1 {
		a4 = z
		a5 = 0
		goto f
	}
	E = aJ
	goto v
ab:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = b7
	aE = b9
	ab = b8
	goto ac
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = D
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aJ = 0
	goto k
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	l = cg
	goto ae
af:
	ci = m.G0
	n = ci - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	A = n + 8 | 1
	ac = n
	goto ag
ah:
	aG = 0
	m.StepsLeft = b - 1
	ck = Fn9502(m, 28477080, A, aG)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = A
		C = ab
		D = aG
		goto c
	}
	o = ck
	goto ai
aj:
	p = ab
	goto ak
al:
	if p != 0 {
		j = o
		goto aq
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o&-2)))
	if ad&255 == 14 {
		q = ad
		goto j
	}
	ae = ad
	goto am
an:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cp = m.G1
	if cp == aH {
		B = ae
		C = p
		D = aH
		goto c
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if j == 0 {
		goto l
	}
	if j&2 != 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if cs&31 == 20 {
		q = j
		goto j
	}
l:
	goto as
at:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		B = j
		C = p
		D = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cx = Fn9987(m, q)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		B = q
		C = p
		D = 3
		goto c
	}
	aI = cx
	goto ax
ay:
	m.G0 = ac + 16
	aJ = aI
	goto k
w:
	m.StepsLeft = b - 1
	cL = Fn9483(m, y, E)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cM = m.G1
	if cM == aK {
		a4 = E
		a5 = aK
		goto f
	}
	aL = cL
	goto x
y:
	m.StepsLeft = b
	return 1
A:
	aN = r + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cP&32 != 0 {
		goto az
	}
	ag = aN
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(ag+3)))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cR ^ 1701011826 | (cS ^ 1920229219)
	if ah != 0 {
		g = F
		e = r
		h = ah
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aO = cT + 85
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cV = cU | 8
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cV)
	u = ah
	goto b
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	ag = cQ
	goto aA
C:
	aQ = s + 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cX&32 != 0 {
		goto aB
	}
	H = aQ
aC:
	bb = *(*int64)(unsafe.Add(a, uint32(H)))
	bc = *(*int64)(unsafe.Add(a, uint32(H+8)))
	bd = int64(*(*uint16)(unsafe.Add(a, uint32(H+16))))
	aR = base.B2i32(bb^6878251652255869303|(bc^8103508940177043049)|(bd^29556) != 0)
	if bb^6878251652255869303|(bc^8103508940177043049)|(bd^29556) != 0 {
		g = G
		e = s
		h = aR
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aS = cZ + 85
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	c1 = c0 | 16
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c1)
	u = aR
	goto b
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = cY
	goto aC
E:
	aU = t + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if c3&32 != 0 {
		goto aD
	}
	ai = aU
aE:
	be = *(*int64)(unsafe.Add(a, uint32(ai)))
	bf = *(*int64)(unsafe.Add(a, uint32(ai+7)))
	aV = base.B2i32(be^8457604405161386339|(bf^8678263169046901621) != 0)
	if be^8457604405161386339|(bf^8678263169046901621) != 0 {
		g = I
		e = t
		h = aV
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aW = c5 + 85
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c7 = c6 | 32
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(c7)
	u = aV
	goto b
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ai = c4
	goto aE
F:
	aj = 0
	aX = 13
	c9 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aX == c9 {
		goto aF
	}
	a0 = aj
aG:
	if a0 == 0 {
		J = aj
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a1 = dd + 85
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	df = de | 64
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(df)
	a2 = aj
	goto G
aF:
	aY = e + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if da&32 != 0 {
		goto aH
	}
	aZ = aY
aI:
	m.StepsLeft = b - 1
	dc = Fn12377(m, aZ, 25266531, aX)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(dc == 0)
	goto aG
aH:
	db = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = db
	goto aI
H:
	a3 = u
	goto I
J:
	m.StepsLeft = b
	return J
}
func Fn7035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn9569(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 12
	u = e + 32
	v = l + 20
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn9434(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn9437(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn9569(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, Q, Z, aa, ab, I, J, al, A, K, ac, am int32
	var B, C, D, bI, bJ, bK, bL, bM, bN, bO, j, bP, aH, bQ, bR, h int32
	var bS, aI, bT, an, f, bU, ao, bV, bW, bX, bY, bZ, aJ, b0, b1, aK int32
	var ap, b2, b3, b4, b5, b6, b7, b8, aq, b9, ca, ad, cb, aL, cc, cd int32
	var i, ce, cf, ar, cg, ch, aM, ci, cj, ck, aN, aO, aP, cl, cm, cn int32
	var co, cp, cq, aQ, cr, cs, ct, aR, aS, cu, L, cv, aT, ae, R, g int32
	var cw, aU, cx, aV, aW, N, E, as, O, aX, cy, aY, l, S, cz, aZ int32
	var cA, cB, cC, af, cD, a0, at, cE, cF, cG, au, cH, cI, av, cJ, a1 int32
	var ag, aw, a2, a3, a4, a5, a6, a7, ax, ay, az, aA, aB, cK, T, a8 int32
	var U, V, W, a9, ba, bb, bc, bd, F, cL, cM, cN, cO, cP, be, aC int32
	var cQ, bf, aD, cR, cS, bg, bh, bi, P, G, H, bj, bk, cT, bl, X int32
	var Y, cU, ah, bm, k, aE, cV, cW, cX, ai, cY, bn, aF, cZ, bo, c0 int32
	var c1, aG, c2, c3, aj, ak, c4, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, c5, c6, c7, c8, c9, da, d, db, dc, dd int32
	_ = ch
	e = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	Q = l0
	Z = l1
	aa = l2
	ab = e
	I = e
	J = e
	al = e
	A = e
	K = e
	ac = e
	am = e
	B = e
	C = e
	D = e
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	j = e
k:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(j == aH) != 0 {
		goto l
	}
	h = am
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	an = Q
	f = al
o:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	L = an
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ae = L
	R = ab
	g = ac
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	aV = ae
	aW = I
	N = K
u:
	E = aV
	as = R
	O = aW
	aX = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	l = as
	S = aX
x:
	cz = m.G1
	if S != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ == 0 {
		av = S
		goto c
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	af = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	at = af
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	au = at
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	av = au
c:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	a4 = E
	a5 = l
	a6 = O
	a7 = av
J:
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = N
d:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	T = aA
	a8 = aB
	U = B
	V = C
	W = D
L:
	a9 = ax
	ba = ay
	bb = az
	bc = f
	bd = A
	F = a8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto N
	}
	aC = a9
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	bg = aC
	bh = ba
	bi = bb
	P = bc
Q:
	G = bg
	H = bh
	bj = bi
	bk = bd
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto S
	}
	X = bj
	Y = bk
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	k = X
	aE = Y
V:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	ai = aE
X:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	aF = ai
Z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto aa
	}
	aG = aF
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
ad:
	aj = k
	ak = aG
b:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bu
	Z = bH
	aa = bv
	ab = bw
	I = bx
	J = bz
	al = by
	A = bA
	K = bB
	ac = bC
	am = bD
	B = bE
	C = bF
	D = bG
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 56
	m.StepsLeft = b
	return
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	j = bO
	goto k
l:
	m.StepsLeft = b - 1
	bQ = Fn6797(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = Q
		o = ab
		p = I
		q = J
		r = al
		s = A
		t = K
		u = ac
		v = am
		w = B
		x = C
		y = D
		z = 0
		goto a
	}
	h = bQ
	goto m
n:
	aI = Q + 4
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	an = aI
	f = bT
	goto o
p:
	ao = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	aK = ao
	ap = ao
ah:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aq = ao
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	ad = aK
al:
	cb = m.G1
	aL = 0
	if base.B2i32(cb == aL)|base.B2i32(aq == aL) != 0 {
		goto am
	}
	i = ad
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	ar = ap
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aq == 1) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cu = m.G1
	if cu == aS {
		n = an
		o = ab
		p = I
		q = J
		r = f
		s = A
		t = K
		u = ac
		v = h
		w = B
		x = C
		y = D
		z = aS
		goto a
	}
	L = aR
	goto q
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = b0
	ap = b1
	goto ah
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aP
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aR = 0
	goto e
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[78]))
	ad = ca
	goto al
am:
	m.StepsLeft = b - 1
	cc = Fn5649(m, ad, 8, 40)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aN = ad
		aO = ap
		aP = 0
		goto f
	}
	i = cc
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 2
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cf | 16777216
	ar = i + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn9418(m, ar, 27753968, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aN = i
		aO = ar
		aP = aM
		goto f
	}
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ck | 32768
	m.StepsLeft = b - 1
	Fn5655(m, i)
	a = m.M
	b = m.StepsLeft
	aR = i
	goto e
r:
	if L == 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
g:
	aT = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = base.B2i32(aT == 0)
	R = aT
	g = L
	goto s
t:
	if ae != 0 {
		ax = ae
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = base.B2i32(aU == 0)
	if aU == 0 {
		ax = cx
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aV = 8
	aW = 0
	N = f + 68
	goto u
w:
	aY = *(*int32)(unsafe.Add(a, uint32(E+as)))
	l = aY
	S = base.B2i32(aY == 0)
	goto x
y:
	aZ = cz
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn6021(m, g, l)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = E
		o = l
		p = O
		q = S
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 2
		goto a
	}
	af = cB
	goto B
C:
	a0 = base.B2i32(af != 2)
	if af != 2 {
		av = a0
		goto c
	}
	at = a0
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn6037(m, g, l, 6)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = E
		o = l
		p = O
		q = at
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 3
		goto a
	}
	au = cF
	goto F
G:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, l, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = E
		o = l
		p = O
		q = au
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 4
		goto a
	}
	goto H
I:
	a1 = E + 24
	ag = O + 1
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = base.B2i32(uint32(ag) < uint32(a2))
	if uint32(ag) < uint32(a2) {
		E = a1
		as = aw
		O = ag
		aX = a3
		goto v
	}
	a4 = a1
	a5 = aw
	a6 = ag
	a7 = a3
	goto J
K:
	T = h + 4
	a8 = 0
	U = f + 86
	V = f + 88
	W = f + 80
	goto L
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cM&128 == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+24)))
	be = cP
au:
	aC = base.B2i32(uint32(be) <= uint32(F))
	goto O
at:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	be = cN & 8191
	goto au
P:
	if aC != 0 {
		goto af
	}
	bf = F << 2
	aD = *(*int32)(unsafe.Add(a, uint32(bf+h)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[79]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[80]))))
	bg = cR + 27759904
	bh = T + bf
	bi = aD + 27759664
	P = cS
	goto Q
S:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = bl
	Y = base.B2i32(bl == 83)
	goto T
U:
	if Y == 0 {
		goto av
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ah
		ak = bm
		goto b
	}
	k = ah
	aE = bm
	goto V
av:
	if X != 0 {
		aj = X
		ak = Y
		goto b
	}
	a9 = G
	ba = H
	bb = X
	bc = P
	bd = Y
	F = P + F
	goto M
W:
	m.StepsLeft = b - 1
	cW = Fn6021(m, g, k)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aE
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 5
		goto a
	}
	ai = cW
	goto X
Y:
	bn = base.B2i32(ai != 2)
	if ai != 2 {
		aj = k
		ak = bn
		goto b
	}
	aF = bn
	goto Z
aa:
	bo = 6
	m.StepsLeft = b - 1
	c0 = Fn6037(m, g, k, bo)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aF
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = bo
		goto a
	}
	aG = c0
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, k, aa)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aG
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 7
		goto a
	}
	goto ad
ae:
	G = G + 1
	H = H + 4
	bj = aj
	bk = ak
	goto R
}
func Fn8128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bG, bH, bI, bJ, bK, v, bL, bM, bN, bO, bP, bQ, bR, bS, c int32
	var ao, k, a3, ap, a4, i, aq, bT, bU, bV, bW, bX, bY, bZ, j, b0 int32
	var a5, S, T, ar, e, b1, a6, b2, b3, U, b4, b5, as, V, a7, a8 int32
	var E, F, b6, b7, W, d, g, b8, b9, X, ca, at, cb, cc, cd, ce int32
	var cf, au, cg, ch, ci, av, a9, aw, cj, ck, cl, cm, cn, co, cp, Y int32
	var cq, cr, G, Z, ax, cs, ba, bb, ct, cu, H, cv, aa, cw, ay, az int32
	var cx, bc, cy, cz, y, cA, cB, cC, cD, cE, aA, cF, aB, aC, aD, cG int32
	var cH, cI, cJ, cK, cL, aE, cM, cN, cO, bd, be, cP, h, cQ, I, cR int32
	var bf, cS, bg, cT, cU, cV, cW, cX, aF, cY, cZ, c0, J, aG, bh, c1 int32
	var c2, c3, c4, c5, c6, c7, bi, c8, K, c9, bj, bk, da, db, ab, dc int32
	var bl, dd, de, ac, df, dg, dh, di, dj, dk, aH, dl, dm, dn, aI, do int32
	var w, dp, aJ, aK, dq, dr, ds, ad, dt, bm, ae, du, dv, dw, af, dx int32
	var dy, dz, ag, dA, bn, ah, L, N, O, dB, dC, ai, dD, aL, dE, dF int32
	var dG, dH, dI, aM, dJ, dK, dL, f, aN, bo, dM, dN, dO, dP, dQ, dR int32
	var dS, aj, dT, bp, B, bq, dU, aO, dV, br, bs, aP, dW, bt, dX, dY int32
	var ak, dZ, C, D, d0, d1, bu, d2, bv, aQ, aR, d3, d4, d5, aS, aT int32
	var aU, d6, d7, d8, d9, ea, eb, aV, ec, ed, ee, ef, eg, P, Q, al int32
	var bw, eh, am, ei, ej, ek, el, em, en, aW, eo, ep, eq, an, aX, aY int32
	var er, es, et, eu, ev, ew, ex, ey, bx, by, ez, eA, bz, eB, eC, eD int32
	var eE, eF, eG, eH, aZ, eI, eJ, eK, bA, eL, R, eM, z, a0, eN, eO int32
	var a1, bB, bC, l, a2, eP, bD, eQ, eR, bE, bF, eS, n, o, p, q int32
	var r, s, t, u, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	A = 0
	bG = m.G1
	if bG == 2 {
		goto o
	}
	c = l0
	ao = l1
	k = l2
	a3 = A
	ap = A
	a4 = A
	i = A
	aq = A
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	j = A
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	T = ao
	ar = a3
	e = a4
t:
	b1 = m.G1
	a6 = 0
	if base.B2i32(b1 == a6)|base.B2i32(j == a6) != 0 {
		goto u
	}
	U = T
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	W = ar
	d = ap
	g = aq
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	X = U
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	h = X
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	I = W
D:
	cR = m.G1
	if I != 0 {
		goto E
	}
	bf = 1
F:
	if bf == 0 {
		ah = c
		L = h
		N = k
		O = I
		goto e
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	w = I
H:
	dp = m.G1
	if dp == 0 {
		goto I
	}
	aK = k
J:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	ad = aK
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	ae = ad
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	af = h
P:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	ag = c
R:
	dA = m.G1
	if ag != 0 {
		goto S
	}
	bn = 1
T:
	if bn == 0 {
		bF = ag
		goto U
	}
	ah = ag
	L = af
	N = ae
	O = w
e:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	ai = ah
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
Y:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	P = ai
	Q = L
	al = N
	bw = O
aa:
	eh = m.G1
	if eh == 0 {
		goto ab
	}
	am = bw
ac:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	R = i
ae:
	eM = m.G1
	if eM == 0 {
		goto af
	}
	a2 = am
ag:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 8) != 0 {
		goto ah
	}
	bE = P
ai:
	bF = bE
U:
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 32
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bL
	ao = bS
	k = bM
	a3 = bN
	ap = bO
	a4 = bP
	i = bQ
	aq = bR
	goto p
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = u
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = t
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto r
s:
	a5 = m.G0
	S = a5 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ao
	T = S + 8
	ar = a5
	e = S
	goto t
u:
	m.StepsLeft = b - 1
	b2 = Fn10020(m, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = T
		p = k
		q = ar
		r = ap
		s = i
		t = aq
		u = 0
		goto a
	}
	U = b2
	goto v
w:
	b5 = base.B2i32(c == 0)
	if c == 0 {
		V = b5
		goto j
	}
	as = c & 3
	if as != 0 {
		V = as
		goto j
	}
	E = as
	F = c + 4
c:
	b6 = *(*int32)(unsafe.Add(a, _consts[81]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 28510708
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	a7 = c & 1
	if a7 != 0 {
		goto am
	}
	a8 = 28512220
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 28510704
	goto c
ak:
	E = V
	F = 28510700
	goto c
am:
	a8 = 28510636
	goto an
y:
	if U != 0 {
		P = c
		Q = U
		al = k
		bw = W
		goto aa
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = b9
	goto z
A:
	at = 0
	cb = m.G1
	if cb == 2 {
		goto ao
	}
	av = X
	a9 = at
	aw = at
ap:
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	Y = at
ar:
	cq = m.G1
	if cq == 0 {
		goto as
	}
	Z = av
	ax = a9
at:
	cs = m.G1
	ba = 0
	if base.B2i32(cs == ba)|base.B2i32(Y == ba) != 0 {
		goto au
	}
	H = Z
av:
	cv = m.G1
	if cv != 0 {
		goto aw
	}
	aa = base.B2i32(H&1 == 0)
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	az = H
az:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(Y == 1) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	y = az
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Y == 2) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	aA = y
k:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = 1
	cP = m.G1
	if cP == be {
		n = c
		o = X
		p = k
		q = W
		r = d
		s = i
		t = g
		u = be
		goto a
	}
	h = bd
	goto B
ao:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = cg
	a9 = ci
	aw = ch
	goto ap
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aD
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	bd = 0
	goto l
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	Y = cp
	goto ar
as:
	cr = m.G0
	G = cr - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	Z = G + 8 | 1
	ax = G
	goto at
au:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn9502(m, 28477080, Z, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		aB = Z
		aC = aw
		aD = 0
		goto f
	}
	H = ct
	goto av
aw:
	aa = aw
	goto ax
ay:
	if aa != 0 {
		y = H
		goto aD
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H&-2)))
	if ay&255 == 14 {
		aA = ay
		goto k
	}
	az = ay
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cy = m.G1
	if cy == bc {
		aB = az
		aC = aa
		aD = bc
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 0 {
		goto m
	}
	if y&2 != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if cB&31 == 20 {
		aA = y
		goto k
	}
m:
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5113(m, 25237102, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aB = y
		aC = aa
		aD = 2
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = ax + 16
	bd = aA
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = base.B2i32(c == 10)
	goto D
E:
	bf = cR
	goto F
G:
	bg = 0
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	J = d
	aG = 158
	bh = bg
aL:
	c1 = m.G1
	if c1 == 2 {
		goto aM
	}
	bi = bg
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	K = bh
aP:
	c9 = m.G1
	bj = 0
	if base.B2i32(c9 == bj)|base.B2i32(bi == bj) != 0 {
		goto aQ
	}
	ab = J
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		n = c
		o = h
		p = k
		q = I
		r = d
		s = i
		t = g
		u = 2
		goto a
	}
	w = aI
	goto H
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	J = cY
	aG = cZ
	bh = c0
	goto aL
aT:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	aI = 0
	goto g
aM:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bi = c7
	goto aN
aO:
	if J != 0 {
		K = 0
		goto aP
	}
	aI = 1
	goto g
aQ:
	bk = 0
	m.StepsLeft = b - 1
	da = Fn10876(m, J, aG, bk)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aT
	}
	ab = da
	goto aR
aS:
	if ab == 0 {
		ac = K
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bl == 0 {
		ac = K
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dd&15 == 7 {
		ac = K
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = int32(uint32(de)>>20) & 1
h:
	aI = ac
	goto g
I:
	if w != 0 {
		ah = c
		L = h
		N = k
		O = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if k != 0 {
		goto aU
	}
	aJ = 6
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = aJ
	goto J
aU:
	aJ = 0
	goto aV
K:
	m.StepsLeft = b - 1
	dr = Fn10885(m, c, 158, 2, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		n = c
		o = h
		p = aK
		q = w
		r = d
		s = i
		t = g
		u = 3
		goto a
	}
	ad = dr
	goto L
M:
	bm = base.B2i32(ad&-3 == 0)
	if ad&-3 == 0 {
		ah = c
		L = h
		N = bm
		O = w
		goto e
	}
	ae = bm
	goto N
O:
	m.StepsLeft = b - 1
	dv = Fn9987(m, h)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		n = c
		o = h
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 4
		goto a
	}
	af = dv
	goto P
Q:
	m.StepsLeft = b - 1
	dy = Fn8129(m, d, c, af, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		n = c
		o = af
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 5
		goto a
	}
	ag = dy
	goto R
S:
	bn = dA
	goto T
V:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = dC
	goto W
X:
	aL = 0
	dE = m.G1
	if dE == 2 {
		goto aW
	}
	f = d
	aN = ai
	bo = aL
aX:
	dM = m.G1
	if dM == 2 {
		goto aY
	}
	aj = aL
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	B = bo
	bq = aL
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = B
a3:
	dW = m.G1
	bt = 0
	if base.B2i32(dW == bt)|base.B2i32(aj == bt) != 0 {
		goto a4
	}
	ak = aP
a5:
	dZ = m.G1
	if base.B2i32(dZ == 0)&base.B2i32(ak != 10) != 0 {
		aQ = f
		aR = ak
		goto a6
	}
	C = f
	D = ak
d:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	bv = D
a8:
	aQ = C
	aR = bv
a6:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aj == 2) != 0 {
		goto a9
	}
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
bc:
	ef = m.G1
	if ef == 1 {
		n = ai
		o = L
		p = N
		q = O
		r = d
		s = i
		t = g
		u = 6
		goto a
	}
	goto Y
aW:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	dK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f = dJ
	aN = dL
	bo = dK
	goto aX
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aU
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	goto bc
aY:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aj = dS
	goto aZ
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bp
	bq = base.B2i32(bp&8223 != 8194)
	goto a1
a2:
	if bq == 0 {
		goto bd
	}
	if f == 0 {
		C = f
		D = B
		goto d
	}
	if f&3 != 0 {
		C = f
		D = B
		goto d
	}
	bs = base.B2i32(B&31 != 3)
	if B&31 != 3 {
		C = f
		D = bs
		goto d
	}
	aP = bs
	goto a3
bd:
	aO = *(*int32)(unsafe.Add(a, uint32(f+68)))
	dV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dV&30 == 2 {
		goto be
	}
	br = f
bf:
	C = br
	D = aO
	goto d
be:
	br = aO
	goto bf
a4:
	m.StepsLeft = b - 1
	dX = Fn9538(m, 25368791, 41)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aS = f
		aT = aP
		aU = 0
		goto i
	}
	ak = dX
	goto a5
a7:
	m.StepsLeft = b - 1
	d1 = Fn9538(m, 25368603, 40)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d2 = m.G1
	if d2 == bu {
		aS = C
		aT = D
		aU = bu
		goto i
	}
	bv = d1
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8126(m, aR, aQ, aN)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		aS = aQ
		aT = aR
		aU = 2
		goto i
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	am = e + 12
	goto ac
ad:
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	an = d
	aX = Q
	aY = am
bh:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bi
	}
	bx = 0
bj:
	if base.B2i32(er == 0)|base.B2i32(bx == 0) != 0 {
		goto bk
	}
	bz = an
bl:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G1
	if eL == 1 {
		n = P
		o = Q
		p = al
		q = am
		r = d
		s = i
		t = g
		u = 7
		goto a
	}
	R = bA
	goto ae
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	ep = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	an = eo
	aX = ep
	aY = eq
	goto bh
bn:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = an
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	bA = 0
	goto n
bi:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bx = ey
	goto bj
bk:
	by = 1
	m.StepsLeft = b - 1
	ez = Fn10899(m, an, aX, aY, by)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == by {
		goto bn
	}
	bz = ez
	goto bl
bm:
	bA = bz
	goto n
af:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == 0 {
		goto bo
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if a0 == 0 {
		goto bp
	}
	if a0&3 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eN&8223 != 8195 {
		goto br
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if eO&31 != 28 {
		l = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if a1 == 0 {
		l = d
		goto b
	}
	if a1&3 != 0 {
		l = d
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bB&31 != 3 {
		l = d
		goto b
	}
	if bB&8192 != 0 {
		goto bs
	}
	bC = d
bt:
	l = bC
b:
	a2 = l
	goto ag
bo:
	l = z
	goto b
bp:
	l = z
	goto b
bq:
	l = z
	goto b
br:
	l = z
	goto b
bs:
	bC = z
	goto bt
ah:
	bD = 1
	m.StepsLeft = b - 1
	eQ = Fn8130(m, R, d, a2, P, Q, g, al, bD)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bD {
		n = P
		o = Q
		p = al
		q = a2
		r = d
		s = R
		t = g
		u = 8
		goto a
	}
	bE = eQ
	goto ai
aj:
	m.G0 = e + 16
	m.StepsLeft = b
	return bF
}
func Fn8150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a8, a9, ba, bb, bc, t, bd, be, bf, bg, bh, bi, d, e, aD int32
	var z, A, B, bj, bk, bl, bm, bn, bo, bp, f, bq, u, br, bs, aE int32
	var aF, aa, N, C, bt, D, aG, ab, ac, ad, bu, aH, bv, bw, aI, ae int32
	var bx, aJ, aK, by, aL, aM, E, O, bz, aN, af, bA, aO, aP, P, g int32
	var ag, bB, ah, bC, bD, bE, bF, bG, F, bH, bI, bJ, bK, bL, ai, aj int32
	var Q, aQ, aR, bM, bN, bO, bP, bQ, bR, bS, aS, bT, bU, ak, aT, bV int32
	var bW, bX, al, am, bY, aU, bZ, b0, aV, b1, b2, b3, b4, b5, b6, b7 int32
	var G, b8, b9, ca, aW, aX, cb, c, cc, aY, cd, ce, an, ao, p, H int32
	var R, cf, ap, aq, cg, ch, ar, ci, aZ, as, I, S, cj, at, au, ck int32
	var cl, av, cm, a0, aw, J, T, cn, ax, ay, co, cp, az, cq, a1, aA int32
	var q, r, cr, cs, ct, cu, a2, aB, v, s, cv, cw, cx, cy, cz, cA int32
	var a3, cB, a4, a5, U, K, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, aC, cO, cP, cQ, cR, cS, cT, cU, cV, a6, cW, cX, cY int32
	var cZ, c0, c1, c2, a7, c3, c4, c5, c6, c7, c8, c9, L, V, W, X int32
	var Y, Z, da, db, dc, h, i, j, k, l, n, o, dd, de, df, dg int32
	var dh, di, x, dj, dk, dl int32
	y = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	d = l0
	e = l1
	aD = y
	z = y
	A = y
	B = y
m:
	bj = m.G1
	if bj == 2 {
		goto n
	}
	f = y
o:
	bq = m.G1
	if bq != 0 {
		goto p
	}
	u = base.B2i32(d == 0)
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aa = u
	N = z
	C = B
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	ac = aa
	ad = A
u:
	bu = m.G1
	aH = 0
	if base.B2i32(bu == aH)|base.B2i32(f == aH) != 0 {
		goto v
	}
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	aI = ac
	ae = ad
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	P = d
	g = aI
	ag = N
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = C
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	p = P
	H = ag
	R = ae
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	aq = R
G:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	ar = aq
f:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	I = H
	S = ar
K:
	cj = m.G1
	if cj == 0 {
		goto L
	}
	au = S
M:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	av = au
g:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	J = I
	T = av
Q:
	cn = m.G1
	if cn == 0 {
		goto R
	}
	ay = T
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	az = ay
h:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	q = J
	r = az
W:
	cr = m.G1
	if cr == 0 {
		goto X
	}
Y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
c:
	cu = m.G1
	if cu == 0 {
		goto aa
	}
	v = p
	s = g
ab:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
ad:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	a3 = v
ag:
	cB = m.G1
	if cB == 0 {
		goto ah
	}
	U = a3
	K = e
ai:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
	w = U
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
am:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
ao:
	c9 = m.G1
	if c9 == 0 {
		goto ap
	}
	L = w
	V = K
	W = s
	X = q
	Y = r
	Z = c
e:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 10) != 0 {
		goto aq
	}
ar:
	dc = m.G1
	if dc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bd
	e = bi
	aD = be
	z = bf
	A = bg
	B = bh
	goto m
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = o
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	m.StepsLeft = b
	return 0
n:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto o
p:
	u = aD
	goto q
r:
	if u != 0 {
		L = d
		V = e
		W = u
		X = z
		Y = A
		Z = B
		goto e
	}
	if d&3 != 0 {
		L = d
		V = e
		W = u
		X = z
		Y = A
		Z = B
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		L = d
		V = e
		W = u
		X = z
		Y = A
		Z = B
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aF = aE & -2
	aa = aF
	N = aF
	C = aE
	goto s
t:
	D = aa
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(D == 27860000)
	if D == 27860000 {
		aI = D
		ae = aG
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ab != 0 {
		D = ab
		goto at
	}
	ac = ab
	ad = aG
	goto u
v:
	m.StepsLeft = b - 1
	Fn5123(m, N, 27860000)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = d
		i = e
		j = ac
		k = N
		l = ad
		n = C
		o = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = d + 20
	aK = C & 1
	if aK == 0 {
		goto au
	}
	aL = aJ
av:
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	E = d + 4
b:
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if O == 0 {
		goto aw
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bz&8220 != 0 {
		goto ax
	}
	aO = O
ay:
	aP = aO
az:
	P = aP
	g = aL
	ag = aK
	goto A
au:
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = by
	goto av
i:
	switch d {
	case 0:
		E = 28510708
		goto b
	default:
	case 2:
		goto aA
	case 6:
		goto aB
	}
	if d&1 != 0 {
		goto aC
	}
	aM = 28512220
aD:
	E = aM
	goto b
aB:
	E = 28510704
	goto b
aA:
	E = 28510700
	goto b
aC:
	aM = 28510636
	goto aD
aw:
	aP = 0
	goto az
ax:
	aN = O
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bA&8220 != 0 {
		aN = af
		goto aE
	}
	aO = af
	goto ay
B:
	ah = 0
	bC = m.G1
	if bC == 2 {
		goto aF
	}
	ai = P
	aj = 20
	Q = 27860000
	aQ = ah
	aR = ah
aG:
	bM = m.G1
	if bM == 2 {
		goto aH
	}
	aS = ah
aI:
	bT = m.G1
	if bT == 0 {
		goto aJ
	}
	al = aQ
	am = aR
aK:
	bY = m.G1
	aU = 0
	if base.B2i32(bY == aU)|base.B2i32(aS == aU) != 0 {
		goto aL
	}
	aV = Q
aM:
	b1 = m.G1
	if b1 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = 1
	cb = m.G1
	if cb == aX {
		h = P
		i = e
		j = g
		k = ag
		l = ae
		n = C
		o = aX
		goto a
	}
	c = aW
	goto C
aF:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ai = bH
	aj = bI
	Q = bJ
	aQ = bL
	aR = bK
	goto aG
aO:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = al
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aW = 0
	goto j
aH:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aS = bS
	goto aI
aJ:
	bU = m.G0
	ak = bU - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aT = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aT
	bV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	al = bX
	am = ak
	goto aK
aL:
	m.StepsLeft = b - 1
	bZ = Fn5660(m, al, ai, aj, Q)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto aO
	}
	aV = bZ
	goto aM
aN:
	m.G0 = am + 16
	aW = aV
	goto j
D:
	aY = c + 20
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cd&1 == 0 {
		goto aP
	}
	an = aY
aQ:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	p = an
	H = ao
	R = base.B2i32(ao == 0)
	goto E
aP:
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = ce
	goto aQ
F:
	if R != 0 {
		ar = R
		goto f
	}
	ap = H & 3
	if ap != 0 {
		ar = ap
		goto f
	}
	aq = ap
	goto G
H:
	m.StepsLeft = b - 1
	Fn5653(m, c, H)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = p
		i = e
		j = g
		k = H
		l = aq
		n = c
		o = 2
		goto a
	}
	goto I
J:
	aZ = 4
	as = *(*int32)(unsafe.Add(a, uint32(g+aZ)))
	*(*int32)(unsafe.Add(a, uint32(p+aZ))) = as
	I = as
	S = base.B2i32(as == 0)
	goto K
L:
	if S != 0 {
		av = S
		goto g
	}
	at = I & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto M
N:
	m.StepsLeft = b - 1
	Fn5653(m, c, I)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = p
		i = e
		j = g
		k = I
		l = au
		n = c
		o = 3
		goto a
	}
	goto O
P:
	a0 = 8
	aw = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	*(*int32)(unsafe.Add(a, uint32(p+a0))) = aw
	J = aw
	T = base.B2i32(aw == 0)
	goto Q
R:
	if T != 0 {
		az = T
		goto h
	}
	ax = J & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto S
T:
	m.StepsLeft = b - 1
	Fn5653(m, c, J)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = p
		i = e
		j = g
		k = J
		l = ay
		n = c
		o = 4
		goto a
	}
	goto U
V:
	a1 = 12
	aA = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	*(*int32)(unsafe.Add(a, uint32(p+a1))) = aA
	q = aA
	r = base.B2i32(aA == 0)
	goto W
X:
	if r != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5653(m, c, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = p
		i = e
		j = g
		k = q
		l = r
		n = c
		o = 5
		goto a
	}
	goto c
aa:
	a2 = 16
	aB = *(*int32)(unsafe.Add(a, uint32(g+a2)))
	*(*int32)(unsafe.Add(a, uint32(p+a2))) = aB
	v = aB
	s = base.B2i32(aB == 0)
	goto ab
ac:
	if s != 0 {
		goto d
	}
	if v&3 != 0 {
		goto d
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5653(m, c, v)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		h = v
		i = e
		j = s
		k = q
		l = r
		n = c
		o = 6
		goto a
	}
	goto d
af:
	m.StepsLeft = b - 1
	cz = Fn8410(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = v
		i = e
		j = s
		k = q
		l = r
		n = c
		o = 7
		goto a
	}
	a3 = cz
	goto ag
ah:
	a4 = 16
	a5 = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	U = a5 >> (uint(a4) % 32)
	K = base.I32_extend16_s(a5)
	goto ai
aj:
	m.StepsLeft = b - 1
	cD = Fn8097(m, 3853, c, K, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = U
		i = K
		j = s
		k = q
		l = r
		n = c
		o = 8
		goto a
	}
	w = cD
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 0
	goto am
an:
	cH = m.G1
	if cH == 2 {
		goto aR
	}
	aC = w
aS:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto aT
	}
	a6 = 0
aU:
	if base.B2i32(cO == 0)|base.B2i32(a6 == 0) != 0 {
		goto aV
	}
aW:
	cX = m.G1
	if cX == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c8 = m.G1
	if c8 == 1 {
		h = w
		i = K
		j = s
		k = q
		l = r
		n = c
		o = 9
		goto a
	}
	goto ao
aR:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aC = cN
	goto aS
aX:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + a7
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aC
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a7
	goto k
aT:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn8365(m, aC)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aX
	}
	goto aW
ap:
	m.StepsLeft = b
	return w
aq:
	m.StepsLeft = b - 1
	Fn5124(m, L, 25282509)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = L
		i = V
		j = W
		k = X
		l = Y
		n = Z
		o = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bT, bU, bV, bW, bX, f, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var F, g, aR, S, z, T, x, G, A, b7, b8, b9, ca, cb, cc, cd int32
	var h, ce, cf, H, cg, aS, ch, aT, ae, ci, cj, ck, cl, cm, I, cn int32
	var co, cp, cq, cr, af, ag, U, aU, aV, cs, ct, cu, cv, cw, cx, cy int32
	var aW, cz, cA, ah, aX, cB, cC, cD, ai, aj, cE, aY, cF, cG, aZ, cH int32
	var cI, cJ, cK, cL, cM, cN, J, cO, cP, cQ, a0, cR, d, cS, a1, cT int32
	var cU, ak, a2, V, K, W, cV, al, am, cW, a3, cX, X, cY, an, ao int32
	var a4, ap, aq, i, cZ, c0, c1, e, c2, c3, c4, ar, a5, a6, c5, c6 int32
	var a7, c7, a8, c, as, at, B, c8, a9, c9, da, db, dc, dd, Y, de int32
	var df, dg, dh, L, au, av, aw, di, dj, dk, dl, dm, dn, do, ba, dp int32
	var dq, dr, ds, ax, bb, bc, ay, dt, bd, du, dv, be, dw, dx, dy, dz int32
	var dA, dB, dC, Z, dD, dE, dF, bf, dG, az, dH, aA, bg, bh, dI, dJ int32
	var bi, dK, bj, aa, aB, aC, dL, bk, bl, aD, aE, dM, dN, n, dO, N int32
	var dP, dQ, dR, dS, dT, O, dU, dV, dW, dX, dY, y, bm, bn, bo, bp int32
	var dZ, d0, d1, d2, d3, d4, d5, aF, d6, d7, P, d8, ab, bq, br, bs int32
	var bt, aG, C, D, aH, d9, bu, ea, eb, ac, ec, ed, bv, ee, E, ef int32
	var eg, eh, bw, bx, ei, ej, ek, el, em, en, Q, eo, ep, eq, by, er int32
	var j, es, et, R, eu, bz, ev, ew, ex, bA, ey, ad, bB, bC, bD, aI int32
	var aJ, ez, eA, aK, eB, bE, bF, bG, eC, bH, eD, eE, eF, aL, eG, eH int32
	var eI, eJ, aM, eK, bI, bJ, aN, aO, aP, eL, eM, eN, bK, eO, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, eP, eQ, aQ, eR, eS, eT, o, p, q, r int32
	var s, t, u, v, w, eU, eV, eW, eX, eY, eZ, k, e0, e1, e2 int32
	var e3, e4, e5, e6 int64
	l = 0
	bT = m.G1
	if bT == 2 {
		goto h
	}
	F = l0
	g = l1
	aR = l
	S = l
	z = l
	T = l
	x = l
	G = l
	A = l
i:
	b7 = m.G1
	if b7 == 2 {
		goto j
	}
	h = l
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	H = aR
m:
	cg = m.G1
	if H != 0 {
		goto n
	}
	aS = 1
o:
	if aS != 0 {
		goto p
	}
	bL = F
	bM = H
	bN = S
	bO = z
	bP = T
	bQ = x
	bR = G
	bS = A
q:
	eP = m.G1
	if eP == 0 {
		goto r
	}
	aQ = bL
s:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(h == 7) != 0 {
		goto t
	}
u:
	eT = m.G1
	if eT == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 36
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = bY
	g = b6
	aR = bZ
	S = b0
	z = b1
	T = b2
	x = b3
	G = b4
	A = b5
	goto i
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = w
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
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
	h = cd
	goto k
l:
	cf = *(*int32)(unsafe.Add(a, uint32(g+84)))
	H = base.B2i32(cf == 0)
	goto m
n:
	aS = cg
	goto o
p:
	ch = m.G1
	aT = 0
	if base.B2i32(ch == aT)|base.B2i32(h == aT) != 0 {
		goto w
	}
	d = T
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	V = F
	K = H
	W = S
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	am = W
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	X = am
b:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	ap = V
	aq = K
	i = G
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	e = X
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	c = ap
	as = aq
	at = z
	B = A
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	az = as
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	aa = az
	aB = at
	aC = x
N:
	dL = m.G1
	if aa != 0 {
		goto O
	}
	bk = 1
P:
	if bk != 0 {
		goto Q
	}
	aN = aa
	aO = aB
	aP = aC
R:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	bK = c
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	bL = bK
	bM = aN
	bN = e
	bO = aO
	bP = d
	bQ = aP
	bR = i
	bS = B
	goto q
w:
	ae = 0
	ci = m.G1
	if ci == 2 {
		goto V
	}
	af = F
	ag = 8
	U = 27861248
	aU = ae
	aV = ae
W:
	cs = m.G1
	if cs == 2 {
		goto X
	}
	aW = ae
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	ai = aU
	aj = aV
aa:
	cE = m.G1
	aY = 0
	if base.B2i32(cE == aY)|base.B2i32(aW == aY) != 0 {
		goto ab
	}
	aZ = U
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cR = m.G1
	if cR == 1 {
		o = F
		p = H
		q = S
		r = z
		s = T
		t = x
		u = G
		v = A
		w = 0
		goto a
	}
	d = a0
	goto x
V:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	co = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(I)+16))
	af = cn
	ag = co
	U = cp
	aU = cr
	aV = cq
	goto W
ae:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	a0 = 0
	goto c
X:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aW = cy
	goto Y
Z:
	cA = m.G0
	ah = cA - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aX = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aX
	cB = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+328)))
	ai = cD
	aj = ah
	goto aa
ab:
	m.StepsLeft = b - 1
	cF = Fn5660(m, ai, af, ag, U)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ae
	}
	aZ = cF
	goto ac
ad:
	m.G0 = aj + 16
	a0 = aZ
	goto c
y:
	a1 = d + 20
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cT&1 == 0 {
		goto af
	}
	ak = a1
ag:
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	V = ak
	K = a2
	W = base.B2i32(a2 == 0)
	goto z
af:
	cU = *(*int32)(unsafe.Add(a, uint32(a1)))
	ak = cU
	goto ag
A:
	if W != 0 {
		X = W
		goto b
	}
	al = K & 3
	if al != 0 {
		X = al
		goto b
	}
	am = al
	goto B
C:
	m.StepsLeft = b - 1
	Fn5653(m, d, K)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cX = m.G1
	if cX == a3 {
		o = V
		p = K
		q = am
		r = z
		s = d
		t = x
		u = G
		v = A
		w = a3
		goto a
	}
	goto D
E:
	an = g + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = ao
	a4 = ao + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	ap = an
	aq = a4
	i = ao
	goto F
G:
	m.StepsLeft = b - 1
	c0 = Fn5822(m, 12)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		o = ap
		p = aq
		q = X
		r = z
		s = d
		t = x
		u = i
		v = A
		w = 2
		goto a
	}
	e = c0
	goto H
I:
	c3 = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(e))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e
	c4 = *(*int32)(unsafe.Add(a, uint32(g+84)))
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	a5 = 0
	a6 = base.B2i32(ar == a5)
	if a6 == a5 {
		goto ah
	}
	a8 = ar
ai:
	c = c4
	as = a8
	at = a6
	B = g - -64
	goto J
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+12)))
	a7 = c6 + 320
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(c7)
	a8 = a7
	goto ai
K:
	a9 = 0
	c9 = m.G1
	if c9 == 2 {
		goto aj
	}
	L = c
	au = i
	av = e
	aw = a9
ak:
	di = m.G1
	if di == 2 {
		goto al
	}
	ba = a9
am:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto an
	}
	dr = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = -1
	bb = base.B2i32(dr == int32(1)<<(uint(ds)%32))
ao:
	if bb != 0 {
		goto ap
	}
	bc = 1
aq:
	ay = 0
	dt = m.G1
	if base.B2i32(dt == ay)|base.B2i32(ba == ay) != 0 {
		goto ar
	}
	bd = ay
as:
	if bd != 0 {
		goto at
	}
	be = ax
au:
	dw = m.G1
	if dw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dG = m.G1
	if dG == 1 {
		o = c
		p = as
		q = e
		r = at
		s = d
		t = x
		u = i
		v = B
		w = 3
		goto a
	}
	az = bf
	goto L
aj:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	df = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	L = de
	au = df
	av = dg
	aw = dh
	goto ak
aw:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	bf = 0
	goto d
al:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ba = do
	goto am
an:
	ax = aw
	bb = aw
	goto ao
ap:
	bc = dp
	goto aq
ar:
	bd = bc
	goto as
at:
	m.StepsLeft = b - 1
	du = Fn9437(m, L, au, av)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aw
	}
	be = du
	goto au
av:
	bf = be
	goto d
M:
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	bg = 0
	bh = base.B2i32(aA == bg)
	if bh == bg {
		goto ax
	}
	bj = aA
ay:
	aa = base.B2i32(0 <= az)
	aB = bj
	aC = bh
	goto N
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	bi = dJ + 320
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dK)
	bj = bi
	goto ay
O:
	bk = dL
	goto P
Q:
	bl = aa
	aD = aB
	aE = aC
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto aA
	}
	n = bl
aB:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 4) != 0 {
		goto aC
	}
	j = aD
aD:
	es = m.G1
	if es == 0 {
		goto aE
	}
	R = aE
aF:
	eu = m.G1
	if R != 0 {
		goto aG
	}
	bz = 1
aH:
	if bz != 0 {
		goto aI
	}
	aI = n
	aJ = R
aJ:
	ez = m.G1
	if ez == 0 {
		goto aK
	}
	bF = aI
	bG = aJ
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	bJ = bF
aN:
	aN = bJ
	aO = j
	aP = bG
	goto R
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = dN
	goto aB
aC:
	N = 0
	dP = m.G1
	if dP == 2 {
		goto aO
	}
	y = c
	bm = N
	bn = N
	bo = N
	bp = N
aP:
	dZ = m.G1
	if dZ == 2 {
		goto aQ
	}
	aF = N
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	aG = bm
	C = bn
	D = bo
	aH = bp
aT:
	d9 = m.G1
	bu = 0
	if base.B2i32(d9 == bu)|base.B2i32(aF == bu) != 0 {
		goto aU
	}
	ac = aH
aV:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aF == 1) != 0 {
		goto aW
	}
	E = aG
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	er = m.G1
	if er == 1 {
		o = c
		p = n
		q = e
		r = aD
		s = d
		t = aE
		u = i
		v = B
		w = 4
		goto a
	}
	j = by
	goto aD
aO:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 20
	dT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = dU
	bm = dY
	bn = dV
	bo = dW
	bp = dX
	goto aP
f:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = bx
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bw
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	by = 0
	goto e
aQ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aF = d5
	goto aR
aS:
	d7 = m.G0
	P = d7 - 32
	m.G0 = P
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = d8
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = e4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bq = int32(12) << (uint(ab) % 32)
	if 5 <= uint32(ab) {
		goto aZ
	}
	bs = ab
	bt = 0
a0:
	aG = bs
	C = P
	D = int32(int64(bt) + int64(bq))
	aH = bq
	goto aT
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[48])))
	bs = br
	bt = br << 2
	goto a0
aU:
	m.StepsLeft = b - 1
	ea = Fn5822(m, D)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bw = aH
		bx = 0
		goto f
	}
	ac = ea
	goto aV
aW:
	m.StepsLeft = b - 1
	ed = Fn5822(m, 24)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ee = m.G1
	if ee == bv {
		bw = ac
		bx = bv
		goto f
	}
	E = ed
	goto aX
aY:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(y+20)))
	base.MemoryCopy(m, ac, eg, D)
g:
	eh = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = eh
	e5 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = e6
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ac
	m.G0 = C + 32
	by = E
	goto e
aE:
	et = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = base.B2i32(et != n)
	goto aF
aG:
	bz = eu
	goto aH
aI:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 5) != 0 {
		goto a1
	}
	bA = R
a2:
	ey = m.G1
	if ey == 0 {
		goto a3
	}
	bC = n
	bD = bA
a4:
	aI = bC
	aJ = bD
	goto aJ
a1:
	m.StepsLeft = b - 1
	ew = Fn9437(m, j, i, e)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		o = c
		p = n
		q = e
		r = j
		s = d
		t = R
		u = i
		v = B
		w = 5
		goto a
	}
	bA = ew
	goto a2
a3:
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bB = base.B2i32(ad == n)
	if ad == n {
		bF = bB
		bG = ad
		goto aL
	}
	bC = bB
	bD = ad
	goto a4
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 5 <= uint32(aK) {
		goto a5
	}
	bE = 0
a6:
	m.StepsLeft = b - 1
	Fn5847(m, eA, int32(int64(bE)+int64(int32(12)<<(uint(aK)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, j, 24)
	a = m.M
	b = m.StepsLeft
	bl = aI
	aD = j
	aE = aJ
	goto az
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(aK<<3)+uint32(_consts[48])))
	bE = eB << 2
	goto a6
aM:
	bH = *(*int32)(unsafe.Add(a, _consts[35]))
	if bH != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(g+84))) = j
	aL = *(*int32)(unsafe.Add(a, _consts[35]))
	if aL != 0 {
		goto a9
	}
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(aM) {
		goto bb
	}
	bI = 0
bc:
	m.StepsLeft = b - 1
	Fn5847(m, eJ, int32(int64(bI)+int64(int32(12)<<(uint(aM)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, c, 24)
	a = m.M
	b = m.StepsLeft
	bJ = aL
	goto aN
a7:
	eD = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+12)))
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(eE+320))) = uint8(eF)
	goto a8
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+12)))
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(eH+320))) = uint8(eI)
	goto ba
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[48])))
	bI = eK << 2
	goto bc
S:
	m.StepsLeft = b - 1
	eM = Fn7649(m, d)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = c
		p = aN
		q = e
		r = aO
		s = d
		t = aP
		u = i
		v = B
		w = 6
		goto a
	}
	bK = eM
	goto T
U:
	m.StepsLeft = b
	return d
r:
	eQ = *(*int32)(unsafe.Add(a, _consts[82]))
	aQ = eQ
	goto s
t:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25288469, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		o = aQ
		p = bM
		q = bN
		r = bO
		s = bP
		t = bQ
		u = bR
		v = bS
		w = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8365(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, s, bD, bE, bF, bG, b, ar, as, t, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, at, T, au, h, f, av, bP, bQ int32
	var aw, bR, bS, bT, l, bU, ax, bV, u, bW, bX, bY, bZ, b0, v, b1 int32
	var b2, b3, b4, g, ay, az, U, b5, b6, b7, b8, b9, ca, cb, V, cc int32
	var cd, aA, aB, w, W, ce, aC, X, cf, aD, cg, ch, Y, ci, aE, cj int32
	var ck, cl, cm, aF, x, Z, aa, cn, co, aG, cp, ab, cq, cr, aH, aI int32
	var aJ, aK, cs, ct, cu, cv, cw, cx, y, cy, cz, cA, aL, aM, cB, aN int32
	var aO, cC, aP, aQ, cD, aR, z, cE, cF, ac, cG, cH, n, cI, aS, A int32
	var aT, aU, aV, aW, cJ, cK, aX, ad, cL, aY, aZ, a0, ae, a1, af, a2 int32
	var ag, a3, cM, a4, a5, B, a6, cN, ah, cO, a7, a8, o, e, p, a9 int32
	var cP, ai, cQ, aj, ba, C, cR, ak, al, cS, bb, D, bc, cT, E, F int32
	var am, G, cU, cV, cW, cX, cY, cZ, c0, c1, H, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, bd, da, db, be, dc, dd, de, df, dg, dh, bf, di, dj int32
	var dk, dl, dm, bg, dn, d, do, bh, dp, an, dq, dr, q, ds, bi, I int32
	var bj, bk, bl, bm, dt, du, bn, ao, dv, bo, bp, bq, ap, br, dw, r int32
	var i, aq, dx, bs, J, K, bt, bu, dy, dz, dA, dB, dC, dD, dE, dF int32
	var L, dG, dH, dI, dJ, dK, dL, dM, dN, bv, bw, dO, dP, dQ, dR, dS int32
	var dT, bx, dU, dV, dW, dX, dY, dZ, N, O, P, Q, R, d0, d1, d2 int32
	var d3, d4, d5, S, d6, d7, d8 int32
	var d9, ea int64
	j = 0
	by = m.G1
	if by == 2 {
		goto u
	}
	b = l0
	ar = j
	as = j
	t = j
v:
	bH = m.G1
	if bH == 2 {
		goto w
	}
	k = j
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	h = ar
	f = as
	av = j
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
B:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(k == aw) != 0 {
		goto C
	}
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	l = h
F:
	bU = m.G1
	if l != 0 {
		goto G
	}
	ax = 1
H:
	if ax != 0 {
		goto I
	}
	aO = l
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	aR = aO
L:
	z = aR
o:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	am = z
	G = t
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	d = am
P:
	do = m.G1
	if do == 0 {
		goto Q
	}
	bt = b
	bu = f
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
a:
	m.StepsLeft = c
	return
u:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = bD
	ar = bG
	as = bE
	t = bF
	goto v
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = R
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = c
	return
w:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	k = bN
	goto x
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&256 != 0 {
		goto a
	}
	T = 0
	au = base.B2i32(b&3 == T) & base.B2i32(b != T)
	h = at
	f = au
	av = base.B2i32(au == T)
	goto z
A:
	if av != 0 {
		z = h
		goto o
	}
	if h&31 != 5 {
		z = h
		goto o
	}
	goto B
C:
	m.StepsLeft = c - 1
	Fn9586(m, b)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		N = b
		O = h
		P = f
		Q = t
		R = 0
		goto b
	}
	goto D
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = bT & 48
	goto F
G:
	ax = bU
	goto H
I:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto T
	}
	aN = l
U:
	aO = aN
	goto J
T:
	u = 0
	bW = m.G1
	if bW == 2 {
		goto V
	}
	g = b
	ay = u
	az = u
	U = u
W:
	b5 = m.G1
	if b5 == 2 {
		goto X
	}
	V = u
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
	w = ay
	W = az
aa:
	ce = m.G1
	if w != 0 {
		goto ab
	}
	aC = 1
ac:
	X = 0
	cf = m.G1
	if base.B2i32(cf == X)|base.B2i32(V == X) != 0 {
		goto ad
	}
	aD = X
ae:
	if aD != 0 {
		goto af
	}
	Y = W
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	x = w
	Z = Y
	aa = U
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	ab = x
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aM = 1
	cB = m.G1
	if cB == aM {
		N = b
		O = l
		P = f
		Q = t
		R = aM
		goto b
	}
	aN = aL
	goto U
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = b1
	ay = b4
	az = b2
	U = b3
	goto W
q:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aJ
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aL = 0
	goto p
X:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	V = cb
	goto Y
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = 127
	aB = int32(uint32(cd)>>22) & aA
	w = base.B2i32(aB != aA)
	W = aB
	goto aa
ab:
	aC = ce
	goto ac
ad:
	aD = aC
	goto ae
af:
	m.StepsLeft = c - 1
	cg = Fn4608(m, g)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aH = w
		aI = W
		aJ = U
		aK = 0
		goto q
	}
	Y = cg
	goto ag
ah:
	aE = g + 16
	m.StepsLeft = c - 1
	cj = Fn4615(m, Y)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cl&32 != 0 {
		goto am
	}
	aF = aE
an:
	x = aF
	Z = cj
	aa = ck
	goto ai
am:
	cm = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cm
	goto an
aj:
	m.StepsLeft = c - 1
	co = Fn9543(m, x, aa, Z)
	a = m.M
	c = m.StepsLeft
	aG = 1
	cp = m.G1
	if cp == aG {
		aH = x
		aI = Z
		aJ = aa
		aK = aG
		goto q
	}
	ab = co
	goto ak
al:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cr&-3145729 | ab
	aL = ab
	goto p
K:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = 12288
	if aP&aQ != aQ {
		goto ao
	}
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = cD
	goto L
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP | 131072
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = z | 256
	cF = m.G0
	ac = cF - 16
	m.G0 = ac
	cG = *(*int32)(unsafe.Add(a, _consts[34]))
	if cG == 0 {
		goto aq
	}
ar:
	n = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	d9 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aS = base.I32_wrap_i64(int64(uint64(d9*base.I64_extend_i32_u(b-cI)) >> 48))
	A = int32(1) << (uint(aS) % 32)
	aT = n + int32(uint32(aS)>>5)<<2
	aU = aT + 1340
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if A&aV != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = int32(int64(A) | int64(aV))
	aW = n + 28
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cK = cJ | 16
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cK)
	aX = *(*int32)(unsafe.Add(a, uint32(n+36)))
	ad = aX + 512
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL + 1
	aY = aT + 1596
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ&A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ & int32(int64(A)^int64(int32(-1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aX+512))) = a0 - 1
g:
	m.G0 = ac + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = ae & 2048
	if a1 == 0 {
		goto as
	}
at:
	ah = base.B2i32(a1 == 0)
	if f != 0 {
		goto au
	}
	a7 = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(a7)%32)&43 != 0 {
		goto av
	}
	a8 = 0
aw:
	if a8 != 0 {
		C = ah
		goto c
	}
	o = b&1 | 20
	e = ah
h:
	if uint32(o) < 4 {
		D = e
		goto d
	}
	if o == 26 {
		goto ax
	}
	if f == 0 {
		C = e
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj&31 != 26 {
		C = e
		goto c
	}
	if aj&127002 == 53274 {
		C = e
		goto c
	}
	if aj&131072 != 0 {
		goto ay
	}
	ba = 1610612736
az:
	ak = e
	al = ba
aA:
	cS = base.B2i32(al&67633151 == 0)
	if al&67633151 == 0 {
		D = ak
		goto d
	}
	E = cS
	F = ak
i:
	am = E
	G = F
	goto N
aq:
	m.StepsLeft = c - 1
	cH = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cH
	goto ar
d:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	cT = base.B2i32(bc&31 != 1)
	if bc&31 != 1 {
		goto a
	}
	E = cT
	F = D
	goto i
aB:
	bb = p & 131072
	if bb != 0 {
		E = bb
		F = e
		goto i
	}
	D = e
	goto d
c:
	cR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ak = C
	al = cR
	goto aA
as:
	if f == 0 {
		goto aC
	}
	af = ae & 31
	a2 = 0
	if ae&30 == 2 {
		o = af
		e = a2
		goto h
	}
	switch af - 26 {
	case 0, 2:
		o = af
		e = a2
		goto h
	default:
	}
aC:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag&31 != 26 {
		goto e
	}
	if ag&127002 == 53274 {
		goto e
	}
	if ag&131072 != 0 {
		goto aD
	}
	a3 = 1610612736
aE:
	a4 = a3
aF:
	a5 = a4 | 134217728
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&31 != 26 {
		goto f
	}
	if B&127002 == 53274 {
		goto f
	}
	if a5&268435456 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B & -131078
r:
	goto at
e:
	cM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a4 = cM
	goto aF
aD:
	a3 = 1879048193
	goto aE
f:
	a6 = b + 8
	cN = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cN&1677197312 | a5&-1677197313
	goto r
aG:
	*(*int32)(unsafe.Add(a, uint32(b))) = B | 131072
	goto r
au:
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	o = cO & 31
	e = ah
	goto h
av:
	a8 = base.B2i32(uint32(a7) <= 5)
	goto aw
ax:
	if f == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&127007 == 53274 {
		goto aB
	}
	if p&31 != 26 {
		goto j
	}
	if p&127002 == 53274 {
		goto j
	}
	if p&131072 != 0 {
		goto aH
	}
	a9 = 1610612736
aI:
	ai = a9
aJ:
	cQ = base.B2i32(ai&67633151 == 0)
	if ai&67633151 == 0 {
		D = e
		goto d
	}
	E = cQ
	F = e
	goto i
j:
	cP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = cP
	goto aJ
aH:
	a9 = 1879048193
	goto aI
ay:
	ba = 1879048193
	goto az
O:
	cV = m.G1
	if cV == 2 {
		goto aK
	}
	H = b
aL:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	bd = 0
aN:
	if base.B2i32(c2 == 0)|base.B2i32(bd == 0) != 0 {
		goto aO
	}
	be = H
aP:
	dc = m.G1
	if dc == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dn = m.G1
	if dn == 1 {
		N = b
		O = am
		P = f
		Q = G
		R = 2
		goto b
	}
	d = bg
	goto P
aK:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	H = c1
	goto aL
aR:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bf
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = H
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bf
	bg = 0
	goto s
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bd = c9
	goto aN
aO:
	m.StepsLeft = c - 1
	da = Fn10680(m, H)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aR
	}
	be = da
	goto aP
aQ:
	bg = be
	goto s
Q:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&127007 != 53274 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh | 256
	dp = m.G0
	an = dp - 16
	m.G0 = an
	dq = *(*int32)(unsafe.Add(a, _consts[34]))
	if dq == 0 {
		goto aS
	}
aT:
	q = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ea = *(*int64)(unsafe.Add(a, uint32(q+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bi = base.I32_wrap_i64(int64(uint64(ea*base.I64_extend_i32_u(d-ds)) >> 48))
	I = int32(1) << (uint(bi) % 32)
	bj = q + int32(uint32(bi)>>5)<<2
	bk = bj + 1340
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if I&bl != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = int32(int64(I) | int64(bl))
	bm = q + 28
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	du = dt | 16
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(du)
	bn = *(*int32)(unsafe.Add(a, uint32(q+36)))
	ao = bn + 512
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv + 1
	bo = bj + 1596
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp&I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp & int32(int64(I)^int64(int32(-1)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bq == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bn+512))) = bq - 1
k:
	m.G0 = an + 16
	if G == 0 {
		J = b
		K = f
		goto l
	}
	if f == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 26 {
		goto m
	}
	if ap&127002 == 53274 {
		goto m
	}
	if ap&131072 != 0 {
		goto aU
	}
	br = 1610612736
aV:
	r = br
aW:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&31 != 26 {
		goto t
	}
	if i&127002 == 53274 {
		goto t
	}
	if r&268435456 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i & -131078
	J = r
	K = i
l:
	bt = J
	bu = K
	goto R
aS:
	m.StepsLeft = c - 1
	dr = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dr
	goto aT
m:
	dw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = dw
	goto aW
aU:
	br = 1879048193
	goto aV
t:
	aq = d + 8
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = r&-1677197313 | dx&1677197312
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs
	J = bs
	K = aq
	goto l
aX:
	*(*int32)(unsafe.Add(a, uint32(d))) = i | 131072
	J = r
	K = i
	goto l
S:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	L = d
aZ:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto a0
	}
	bv = 0
a1:
	if base.B2i32(dG == 0)|base.B2i32(bv == 0) != 0 {
		goto a2
	}
n:
	dZ = m.G1
	if dZ == 1 {
		N = bt
		O = d
		P = bu
		Q = G
		R = 3
		goto b
	}
	goto a
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	L = dF
	goto aZ
a3:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bw
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bx
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = L
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bx
	goto n
a0:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bv = dN
	goto a1
a2:
	bw = 0
	m.StepsLeft = c - 1
	Fn10704(m, L, 4982, L, bw)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto a3
	}
	goto n
	goto n
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bS, bT, bU, bV, bW, o, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var g, t, aa, ab, ac, G, aM, aN, ad, b6, b7, b8, b9, ca, cb, cc int32
	var f, cd, aO, aP, c, ae, ce, aQ, af, cf, cg, ch, ci, cj, ag, ck int32
	var cl, cm, u, ah, ai, cn, co, cp, cq, cr, cs, ct, H, cu, aR, cv int32
	var cw, w, cx, cy, aS, cz, I, cA, cB, aT, aU, cC, cD, cE, aj, ak int32
	var al, cF, cG, cH, cI, cJ, cK, am, cL, cM, cN, aV, cO, e, cP, cQ int32
	var J, v, cR, cS, aW, cT, an, cU, cV, x, aX, cW, ao, cX, cY, cZ int32
	var c0, c1, y, c2, c3, c4, c5, c6, ap, aq, K, aY, aZ, c7, c8, c9 int32
	var da, db, dc, dd, a0, de, df, ar, a1, dg, dh, di, as, at, dj, a2 int32
	var dk, dl, a3, dm, dn, do, dp, dq, dr, ds, z, dt, du, dv, a4, dw int32
	var q, dx, au, dy, dz, a5, A, r, dA, dB, dC, a6, dD, av, d, dE int32
	var dF, dG, dH, aw, dI, dJ, a7, L, dK, B, dL, dM, dN, dO, dP, N int32
	var dQ, dR, dS, dT, O, a8, a9, ba, dU, dV, dW, dX, dY, dZ, d0, bb int32
	var d1, d2, ax, bc, bd, be, bf, bg, d3, P, d4, bh, Q, bi, R, d5 int32
	var bj, d6, bk, bl, bm, bn, bo, d7, ay, az, d8, bp, aA, d9, ea, eb int32
	var ec, ed, ee, ef, eg, S, eh, ei, ej, ek, el, em, bq, br, s, en int32
	var bs, eo, ep, aB, eq, bt, er, bu, aC, es, bv, bw, et, eu, C, aD int32
	var ev, bx, ew, ex, ey, ez, eA, eB, eC, by, eD, eE, eF, eG, eH, eI int32
	var eJ, bz, eK, eL, eM, eN, bA, aE, bB, eO, bC, aF, T, eP, bD, eQ int32
	var eR, eS, eT, eU, eV, eW, bE, eX, eY, eZ, e0, e1, bF, e2, D, e3 int32
	var e4, e5, e6, bG, e7, e8, bH, bI, aG, aH, e9, fa, U, V, fb, fc int32
	var fd, aI, fe, bJ, ff, fg, fh, fi, fj, aJ, fk, fl, fm, W, X, bK int32
	var fn, fo, fp, fq, fr, fs, ft, aK, fu, Y, fv, fw, Z, fx, bL, fy int32
	var fz, bM, fA, bN, fB, fC, bO, bP, fD, fE, fF, fG, fH, fI, aL, fJ int32
	var fK, fL, fM, fN, h, i, j, k, l, n, fO, fP, fQ, fR, fS, fT int32
	var p, fU, fV, fW int32
	var fX, fY, fZ, bQ, f0, bR, f1, E int64
	_, _, _ = dJ, em, fy
	F = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	g = l0
	t = l1
	aa = l2
	ab = l3
	ac = l4
	G = l5
	aM = F
	aN = F
	ad = F
n:
	b6 = m.G1
	if b6 == 2 {
		goto o
	}
	f = F
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	c = aM
	ae = aN
r:
	ce = m.G1
	aQ = 0
	if base.B2i32(ce == aQ)|base.B2i32(f == aQ) != 0 {
		goto s
	}
	e = ad
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	J = G
	v = ae
v:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	an = J
x:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto y
	}
	x = base.B2i32(an == 0)
z:
	if x != 0 {
		goto A
	}
	aX = 1
B:
	if aX != 0 {
		goto C
	}
	bH = g
	bI = t
	aG = x
	aH = v
D:
	e9 = m.G1
	if e9 == 0 {
		goto E
	}
	U = bH
	V = bI
F:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 8) != 0 {
		goto G
	}
	aI = V
H:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(f == 9) != 0 {
		goto I
	}
J:
	fN = m.G1
	if fN == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 36
	bW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	bY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bX
	t = b5
	aa = bY
	ab = bZ
	ac = b0
	G = b1
	aM = b2
	aN = b3
	ad = b4
	goto n
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = n
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 36
	m.StepsLeft = b
	return 0
o:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	f = cc
	goto p
q:
	aO = m.G0
	aP = aO - 32
	m.G0 = aP
	c = aP
	ae = aO
	goto r
s:
	af = 0
	cf = m.G1
	if cf == 2 {
		goto L
	}
	u = G
	ah = af
	ai = af
M:
	cn = m.G1
	if cn == 2 {
		goto N
	}
	H = af
O:
	cu = m.G1
	aR = 0
	if base.B2i32(cu == aR)|base.B2i32(H == aR) != 0 {
		goto P
	}
	w = ah
Q:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
	I = u
S:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto T
	}
	aT = base.B2i32(I == 2)
U:
	if aT != 0 {
		goto V
	}
	aU = 1
W:
	if aU != 0 {
		goto X
	}
Y:
	cE = m.G1
	if cE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cO = m.G1
	if cO == 1 {
		h = g
		i = t
		j = G
		k = ae
		l = ad
		n = 0
		goto a
	}
	e = aV
	goto t
L:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	u = ck
	ah = cm
	ai = cl
	goto M
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = al
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aV = 0
	goto c
N:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	H = ct
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn11157(m, u)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aj = u
		ak = ah
		al = 0
		goto b
	}
	w = cv
	goto Q
R:
	m.StepsLeft = b - 1
	cy = Fn8081(m, u)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cz = m.G1
	if cz == aS {
		aj = u
		ak = w
		al = aS
		goto b
	}
	I = cy
	goto S
T:
	aT = ai
	goto U
V:
	aU = cA
	goto W
X:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(H == 2) != 0 {
		goto aa
	}
ab:
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn8082(m, w, I)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aj = I
		ak = w
		al = 2
		goto b
	}
	goto ab
Z:
	aV = w
	goto c
u:
	cQ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cQ
	fX = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fX
	fY = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	J = c + 8
	v = c + 4
	goto v
w:
	m.StepsLeft = b - 1
	cS = Fn11160(m, e, 2, J, v)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cT = m.G1
	if cT == aW {
		h = g
		i = t
		j = J
		k = v
		l = e
		n = aW
		goto a
	}
	an = cS
	goto x
y:
	x = an
	goto z
A:
	aX = cU
	goto B
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	q = x
ad:
	dx = m.G1
	if dx == 0 {
		goto ae
	}
	A = t
	r = v
af:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto ag
	}
ah:
	dC = m.G1
	if dC == 0 {
		goto ai
	}
	av = A
	d = q
aj:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 4) != 0 {
		goto ak
	}
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	aw = av
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	L = aw
ap:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
ar:
	el = m.G1
	if el == 0 {
		goto as
	}
	bu = L
at:
	aC = bu
d:
	es = m.G1
	if es == 0 {
		goto au
	}
	C = g
	aD = aC
av:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 6) != 0 {
		goto aw
	}
	D = aD
ax:
	e3 = m.G1
	if e3 == 0 {
		goto ay
	}
az:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 7) != 0 {
		goto aA
	}
	bG = C
aB:
	e7 = m.G1
	if e7 == 0 {
		goto aC
	}
	bH = bG
	bI = D
	aG = d
	aH = r
	goto D
ac:
	ao = 0
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	ap = t
	aq = 336
	K = 27860600
	aY = ao
	aZ = ao
aE:
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	a0 = ao
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	as = aY
	at = aZ
aI:
	dj = m.G1
	a2 = 0
	if base.B2i32(dj == a2)|base.B2i32(a0 == a2) != 0 {
		goto aJ
	}
	a3 = K
aK:
	dm = m.G1
	if dm == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dw = m.G1
	if dw == 1 {
		h = g
		i = t
		j = x
		k = v
		l = e
		n = 2
		goto a
	}
	q = a4
	goto ad
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ap = c2
	aq = c3
	K = c4
	aY = c6
	aZ = c5
	goto aE
aM:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = as
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	a4 = 0
	goto e
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a0 = dd
	goto aG
aH:
	df = m.G0
	ar = df - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	a1 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a1
	dg = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+12)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+328)))
	as = di
	at = ar
	goto aI
aJ:
	m.StepsLeft = b - 1
	dk = Fn5660(m, as, ap, aq, K)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aM
	}
	a3 = dk
	goto aK
aL:
	m.G0 = at + 16
	a4 = a3
	goto e
ae:
	au = q + 20
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if dy&1 != 0 {
		goto aN
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	a5 = dz
aO:
	A = a5
	r = au
	goto af
aN:
	a5 = au
	goto aO
ag:
	m.StepsLeft = b - 1
	Fn8365(m, q)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		h = g
		i = A
		j = q
		k = r
		l = e
		n = 3
		goto a
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	a6 = A + 280
	*(*int64)(unsafe.Add(a, uint32(a6))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	av = a6
	d = dD
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8372(m, d, ab, aa)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = g
		i = av
		j = d
		k = r
		l = e
		n = 4
		goto a
	}
	goto al
am:
	dH = *(*int32)(unsafe.Add(a, _consts[34]))
	aw = base.B2i32(dH == 0)
	goto an
ao:
	if aw != 0 {
		L = c + 4
		goto ap
	}
	dJ = 28477048
	fZ = *(*int64)(unsafe.Add(a, _consts[86]))
	bQ = fZ + 1
	*(*int64)(unsafe.Add(a, _consts[86])) = bQ
	a7 = d + 8
	*(*int64)(unsafe.Add(a, uint32(a7))) = bQ
	aC = a7
	goto d
aq:
	B = 0
	dL = m.G1
	if dL == 2 {
		goto aP
	}
	O = L
	a8 = B
	a9 = B
	ba = B
aQ:
	dU = m.G1
	if dU == 2 {
		goto aR
	}
	bb = B
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	bh = B
	Q = a8
	bi = a9
	R = ba
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	az = bi
aW:
	d8 = m.G1
	bp = 0
	if base.B2i32(d8 == bp)|base.B2i32(bb == bp) != 0 {
		goto aX
	}
f:
	ea = m.G1
	if ea == 0 {
		goto aY
	}
g:
	ek = m.G1
	if ek == 1 {
		h = g
		i = L
		j = d
		k = r
		l = e
		n = 5
		goto a
	}
	goto ar
aP:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	dR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = dQ
	a8 = dT
	a9 = dR
	ba = dS
	goto aQ
aZ:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aA
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	goto g
aR:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bb = d0
	goto aS
aT:
	d2 = m.G0
	ax = d2 - 16
	m.G0 = ax
	bc = *(*int32)(unsafe.Add(a, _consts[37]))
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if bd != 0 {
		P = bd
		goto h
	}
	m.StepsLeft = b - 1
	be = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		P = bf
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	P = d3
h:
	d4 = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	bh = base.B2i32(P != d4)
	Q = ax
	bi = P
	R = bc
	goto aU
aV:
	if bh == 0 {
		goto a0
	}
	bl = *(*int32)(unsafe.Add(a, _consts[34]))
	if bl != 0 {
		ay = bl
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if bo == bn {
		ay = bn
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	ay = d7
i:
	az = ay
	goto aW
a0:
	bj = R + 48
	d6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	goto f
aX:
	aA = 0
	m.StepsLeft = b - 1
	Fn11488(m, az, R, aA, aA, O)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aZ
	}
	goto f
aY:
	m.G0 = Q + 16
	goto g
as:
	em = 28477048
	f0 = *(*int64)(unsafe.Add(a, _consts[86]))
	bR = f0 + 1
	*(*int64)(unsafe.Add(a, _consts[86])) = bR
	*(*int64)(unsafe.Add(a, uint32(d+8))) = bR
	bq = *(*int32)(unsafe.Add(a, _consts[34]))
	if bq != 0 {
		aC = bq
		goto d
	}
	br = c + 4
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	en = *(*int32)(unsafe.Add(a, uint32(s+184)))
	bs = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if en != bs {
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s+188)))
	ep = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if eo != ep {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10103(m, s, bs)
	a = m.M
	b = m.StepsLeft
j:
	aB = s + 48
	eq = *(*int32)(unsafe.Add(a, uint32(aB)))
	bt = eq - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt
	*(*int32)(unsafe.Add(a, uint32(br))) = bt
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if er == 0 {
		goto a1
	}
a2:
	bu = br
	goto at
a1:
	*(*int32)(unsafe.Add(a, uint32(s+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, s+40)
	a = m.M
	b = m.StepsLeft
	goto a2
au:
	bv = 312
	bw = d + bv
	et = *(*int32)(unsafe.Add(a, uint32(g+28)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+12)))
	f1 = *(*int64)(unsafe.Add(a, uint32(eu+bv)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = f1
	C = d + 328
	aD = bw
	goto av
aw:
	bx = 0
	ew = m.G1
	if ew == 2 {
		goto a3
	}
	by = bx
a4:
	eD = m.G1
	if eD == 2 {
		goto a5
	}
	bz = bx
a6:
	eK = m.G1
	if eK == 0 {
		goto a7
	}
	T = by
a8:
	eP = m.G1
	bD = 0
	if base.B2i32(eP == bD)|base.B2i32(bz == bD) != 0 {
		goto a9
	}
ba:
	eR = m.G1
	if eR == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		h = C
		i = aD
		j = d
		k = r
		l = e
		n = 6
		goto a
	}
	D = bF
	goto ax
a3:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	by = eC
	goto a4
bc:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + bE
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = T
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + bE
	bF = 0
	goto k
a5:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bz = eJ
	goto a6
a7:
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if eL == 0 {
		goto bd
	}
be:
	eN = *(*int32)(unsafe.Add(a, _consts[88]))
	if eN == 0 {
		goto bf
	}
bg:
	m.StepsLeft = b - 1
	aF = Fn12746(m, 1, 1408)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto bh
	}
bi:
	T = aF
	goto a8
bd:
	eM = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(eM)
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10086(m, 28506128)
	a = m.M
	b = m.StepsLeft
	E = 0
	*(*int64)(unsafe.Add(a, _consts[89])) = E
	bA = 28506136
	*(*int32)(unsafe.Add(a, _consts[90])) = bA
	*(*int32)(unsafe.Add(a, _consts[91])) = bA
	*(*int64)(unsafe.Add(a, _consts[92])) = E
	*(*int64)(unsafe.Add(a, _consts[93])) = E
	*(*int64)(unsafe.Add(a, _consts[94])) = E
	*(*int32)(unsafe.Add(a, _consts[95])) = -1
	*(*int64)(unsafe.Add(a, _consts[96])) = E
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[97])) = aE
	m.StepsLeft = b - 1
	bB = Fn12607(m, 30)
	a = m.M
	b = m.StepsLeft
	if aE < bB {
		goto bj
	}
	bC = aE
bk:
	*(*int32)(unsafe.Add(a, _consts[88])) = 28506128
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(bC)
	goto bg
bj:
	eO = base.I32_rem_u_s(int32(65536), bB)
	bC = base.B2i32(eO == 0)
	goto bk
bh:
	m.StepsLeft = b - 1
	Fn10086(m, aF+1352)
	a = m.M
	b = m.StepsLeft
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn5637(m, T)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bc
	}
	goto ba
bb:
	bF = T
	goto k
ay:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	*(*int32)(unsafe.Add(a, uint32(D+1404))) = d
	goto az
aA:
	m.StepsLeft = b - 1
	e5 = Fn10191(m, d, ac, e)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = C
		i = D
		j = d
		k = r
		l = e
		n = 7
		goto a
	}
	bG = e5
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 32
	m.StepsLeft = b
	return e8
E:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = fa
	V = c + 8
	goto F
G:
	m.StepsLeft = b - 1
	fc = Fn8413(m, V)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		h = U
		i = V
		j = aG
		k = aH
		l = e
		n = 8
		goto a
	}
	aI = fc
	goto H
I:
	bJ = 0
	ff = m.G1
	if ff == 2 {
		goto bl
	}
	W = U
	X = aI
	bK = bJ
bm:
	fn = m.G1
	if fn == 2 {
		goto bn
	}
	aK = bJ
bo:
	fu = m.G1
	if fu != 0 {
		goto bp
	}
	Y = base.B2i32(X == 2)
bq:
	fv = m.G1
	if fv == 0 {
		goto br
	}
	Z = Y
bs:
	fx = m.G1
	bL = 0
	if base.B2i32(fx == bL)|base.B2i32(aK == bL) != 0 {
		goto bt
	}
bu:
	bM = Z
bv:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(aK == 1) != 0 {
		goto bw
	}
bx:
	fC = m.G1
	if fC == 0 {
		goto by
	}
bz:
	fM = m.G1
	if fM == 1 {
		h = U
		i = aI
		j = aG
		k = aH
		l = e
		n = 9
		goto a
	}
	goto J
bl:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 12
	fj = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	W = fk
	X = fl
	bK = fm
	goto bm
l:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = bP
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = W
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bO
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	goto bz
bn:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aK = ft
	goto bo
bp:
	Y = bK
	goto bq
br:
	if Y != 0 {
		bM = Y
		goto bv
	}
	fw = *(*int32)(unsafe.Add(a, _consts[99]))
	Z = fw
	goto bs
bt:
	m.StepsLeft = b - 1
	fy = Fn10712(m, W, Z, X)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bO = Z
		bP = 0
		goto l
	}
	goto bu
bw:
	m.StepsLeft = b - 1
	Fn5257(m, W)
	a = m.M
	b = m.StepsLeft
	bN = 1
	fB = m.G1
	if fB == bN {
		bO = bM
		bP = bN
		goto l
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, f, i, bK, W int32
	var X, c4, c5, c6, c7, c8, c9, da, l, db, Y, dc, bL, dd, bM, Z int32
	var de, bN, df, dg, aa, G, H, I, dh, bO, di, dj, ar, dk, a4, dl int32
	var dm, dn, do, dp, as, dq, dr, ds, dt, J, A, bP, bQ, du, dv, dw int32
	var dx, dy, dz, dA, ab, dB, dC, bR, j, at, dD, bS, dE, bT, dF, dG int32
	var a5, dH, n, dI, ac, dJ, dK, dL, dM, bU, dN, a6, dO, ad, dP, au int32
	var av, dQ, bV, dR, dS, dT, dU, aw, dV, bW, dW, dX, bX, a7, dY, ax int32
	var ay, az, aA, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7, bY, bZ, d8 int32
	var aC, d9, ea, aD, eb, ec, ed, a8, ee, o, k, b0, aE, B, ef, eg int32
	var ae, eh, b1, g, a9, ei, ej, b2, b3, ek, p, b4, el, b5, b6, b7 int32
	var K, L, af, ag, em, b8, en, eo, ep, eq, er, ba, es, et, c, b9 int32
	var eu, ev, ew, ex, ey, ez, eA, N, eB, bb, eC, eD, ca, cb, bc, eE int32
	var cc, eF, eG, cd, eH, eI, O, eJ, eK, ce, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, cf, eU, eV, cg, eW, ah, ai, eX, eY, eZ, e0, e1, e2 int32
	var bd, e3, e4, e5, e6, e7, e8, aj, e9, ch, fa, fb, fc, fd, fe, be int32
	var ff, fg, d, ci, fh, fi, fj, fk, fl, fm, fn, P, fo, bf, fp, fq int32
	var cj, ck, bg, fr, cl, fs, ft, cm, fu, fv, Q, fw, fx, cn, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, co, fH, fI, cp, fJ, ak, al, fK, fL int32
	var fM, fN, fO, fP, bh, fQ, fR, fS, fT, fU, aF, am, aG, fV, fW, cq int32
	var bi, bj, fX, cr, bk, fY, aH, fZ, f0, f1, f2, f3, aI, f4, f5, f6 int32
	var cs, ct, cu, f7, f8, f9, ga, gb, gc, gd, bl, ge, gf, bm, cv, gg int32
	var aJ, aK, bn, gh, cw, gi, gj, y, gk, bo, gl, gm, gn, cx, gp, gq int32
	var cy, cz, cA, gr, gs, gt, gu, gv, gw, aL, gx, gy, gz, cB, gA, bp int32
	var gB, R, cC, cD, cE, gC, cF, gD, cG, gE, gF, gG, aM, aN, aO, aP int32
	var gH, gI, gJ, bq, gK, S, an, aQ, aR, aS, gL, cH, gM, gN, gO, gP int32
	var gQ, aT, gR, gS, gT, gU, br, bs, bt, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, bu, g2, g3, T, aU, aV, C, g4, cJ, cK, g5, g6, g7, g8, bv int32
	var g9, bw, ha, hb, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, aW, hj int32
	var hk, hl, cO, hm, cP, hn, q, r, s, t, u, v, ho, hp, hq, hr int32
	var hs, ht, D, hu, hv, hw int32
	var cQ, hx, hy, h, e, hz, E, hA, hB, bx, by, hC, bz, bA, cR, hD float64
	var ao, U, aX, hE, F, hF, hG, bB, bC, hH, bD, bE, cS, hI, ap, V float64
	var aY, aZ, a0, hJ, cT, bF, bG, hK, a1, hL, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cQ = float64(0)
	cU = m.G1
	if cU == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	h = cQ
	X = aq
	e = cQ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	l = aq
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	Y = i & 1
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	dh = m.G1
	bO = 0
	if base.B2i32(dh == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aD = aa
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	o = a8
	k = aC
	b0 = G
	aE = H
	B = I
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	ae = b0
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	aj = o
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fU = m.G1
	if fU == 0 {
		cq = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aZ = aX
	aG = ag
	a0 = aY
l:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cT = aZ
Z:
	cq = aF
	bi = am
	bj = aG
	bF = a0
	bG = cT
X:
	fX = m.G1
	if fX == 0 {
		goto aa
	}
	bk = cq
	a1 = bG
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gB = m.G1
	if gB == 0 {
		goto ae
	}
	R = bp
	cC = g
	cD = bi
	bI = a1
	cE = bj
	bJ = bF
af:
	gC = m.G1
	if gC == 0 {
		goto ag
	}
	aM = k
	aN = cC
	aO = cD
	aP = cE
ah:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	a2 = bI
	aS = aP
	a3 = bJ
j:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cP = S
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 36
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hx = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hy = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cZ
	i = c3
	bK = c0
	W = c1
	h = hx
	X = c2
	e = hy
	goto u
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = v
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 36
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	l = da
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	de = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = dg
	H = de
	I = df
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		b0 = dd
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 28510708
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 28512220
at:
	Z = bM
	goto g
ar:
	Z = 28510704
	goto g
aq:
	Z = 28510700
	goto g
as:
	bM = 28510636
	goto at
B:
	m.StepsLeft = b - 1
	di = Fn7466(m, i, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		q = aa
		r = i
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 0
		goto a
	}
	ar = di
	goto C
D:
	a4 = 0
	dl = m.G1
	if dl == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	du = m.G1
	if du == 2 {
		goto aw
	}
	ab = a4
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dD = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dI = m.G1
	if dI != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
aH:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dO = m.G1
	if dO == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aw = au
aP:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bX = aw
aR:
	a7 = bX
n:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bZ = 1
	d8 = m.G1
	if d8 == bZ {
		q = aa
		r = ar
		s = G
		t = H
		w = h
		u = I
		x = e
		v = bZ
		goto a
	}
	aC = bY
	goto E
au:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = dq
	A = dt
	bP = dr
	bQ = ds
	goto av
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bY = 0
	goto o
aw:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ab = dA
	goto ax
ay:
	dC = m.G0
	bR = dC - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dD
	goto aB
aC:
	dE = m.G1
	bT = 0
	if base.B2i32(dE == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dH = m.G1
	if dH == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dF = Fn7472(m, J, A)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dF
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if dK&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dM = Fn4295(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dN = m.G1
	if dN == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dM
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	bV = 1
	m.StepsLeft = b - 1
	Fn7433(m, au, av, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bV {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dU
	goto aP
aQ:
	bW = 1
	m.StepsLeft = b - 1
	dW = Fn10885(m, aw, 43, bW, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bW {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bX = dW
	goto aR
aS:
	m.G0 = j + 16
	bY = a7
	goto o
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = ea
	goto G
H:
	m.StepsLeft = b - 1
	ec = Fn8671(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = aD
		r = aC
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 2
		goto a
	}
	a8 = ec
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = eg&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		a2 = h
		aS = B
		a3 = e
		goto j
	case 11:
		R = o
		cC = ae
		cD = aE
		bI = h
		cE = B
		bJ = e
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b1
	a9 = b1 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b4 = p & 1
	if b4 != 0 {
		aF = o
		am = p
		aZ = h
		aG = b4
		a0 = e
		goto l
	}
	el = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = el
		goto d
	}
	b5 = p & 2
	if b5 != 0 {
		K = p
		L = b5
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = base.B2i32(b6&31 == 10)
	if b6&31 == 10 {
		aF = o
		am = p
		aZ = h
		aG = b7
		a0 = e
		goto l
	}
	K = p
	L = b7
d:
	af = K
	ag = L
	goto Q
aV:
	ej = base.B2i32(g == 0)
	if g == 0 {
		K = ej
		L = B
		goto d
	}
	b2 = g & 2
	if b2 != 0 {
		K = b2
		L = B
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ek = base.B2i32(b3&31 != 10)
	if b3&31 != 10 {
		K = ek
		L = B
		goto d
	}
	goto aW
R:
	b8 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	c = g
	b9 = b8
	E = float64(0)
aY:
	eu = m.G1
	if eu == 2 {
		goto aZ
	}
	N = b8
a0:
	eB = m.G1
	if eB != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bc = bb
a4:
	eE = m.G1
	cc = 0
	if base.B2i32(eE == cc)|base.B2i32(N == cc) != 0 {
		goto a5
	}
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
	cd = bc
a8:
	eH = m.G1
	if eH == 0 {
		goto a9
	}
	O = cd
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
bc:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eM = m.G1
	if eM == 0 {
		goto bf
	}
	by = bx
bg:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	bA = bz
bk:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eS = m.G1
	if eS == 0 {
		goto bn
	}
	cR = bA
bo:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cg = c
bq:
	eW = m.G1
	if eW == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e6 = m.G1
	if e6 == 1 {
		q = o
		r = k
		s = g
		t = af
		w = h
		u = ag
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ba)))
	hz = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c = es
	b9 = et
	E = hz
	goto aY
e:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ai
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	U = float64(0)
	goto b
aZ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	N = eA
	goto a0
a1:
	bb = b9
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	ca = 0
	cb = base.B2i32(c&1 == ca)
	if cb == ca {
		goto bu
	}
	bc = cb
	goto a4
bs:
	eD = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cd = eD
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eI&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cR = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hA = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hA
	goto b
bd:
	m.StepsLeft = b - 1
	hB = Fn4280(m, c)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eL = m.G1
	if eL == ce {
		ah = O
		ao = E
		ai = ce
		goto e
	}
	bx = hB
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hC = Fn7692(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hC
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cf = 4
	m.StepsLeft = b - 1
	eU = Fn7669(m, c, cf, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ah = O
		ao = cR
		ai = cf
		goto e
	}
	cg = eU
	goto bq
br:
	hD = *(*float64)(unsafe.Add(a, uint32(cg+12)))
	U = hD
	goto b
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e8
	goto U
V:
	ch = 0
	fa = m.G1
	if fa == 2 {
		goto bw
	}
	d = aj
	ci = ch
	F = float64(0)
bx:
	fh = m.G1
	if fh == 2 {
		goto by
	}
	P = ch
bz:
	fo = m.G1
	if fo != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fp = m.G1
	if fp == 0 {
		goto bC
	}
	bg = bf
bD:
	fr = m.G1
	cl = 0
	if base.B2i32(fr == cl)|base.B2i32(P == cl) != 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
	cm = bg
bH:
	fu = m.G1
	if fu == 0 {
		goto bI
	}
	Q = cm
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	bC = bB
bP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fC = m.G1
	if fC == 0 {
		goto bS
	}
	bE = bD
bT:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	cS = bE
bX:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	cp = d
bZ:
	fJ = m.G1
	if fJ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fT = m.G1
	if fT == 1 {
		q = aj
		r = k
		s = g
		t = af
		w = aX
		u = ag
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	hE = *(*float64)(unsafe.Add(a, uint32(be)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	d = ff
	ci = fg
	F = hE
	goto bx
f:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = al
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	V = float64(0)
	goto c
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	P = fn
	goto bz
bA:
	bf = ci
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	cj = 0
	ck = base.B2i32(d&1 == cj)
	if ck == cj {
		goto b3
	}
	bg = ck
	goto bD
b1:
	fq = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cm = fq
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn5145(m, d, 25187828)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = fv&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cS = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hF = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hF
	goto c
bM:
	m.StepsLeft = b - 1
	hG = Fn4280(m, d)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fy = m.G1
	if fy == cn {
		ak = Q
		ap = F
		al = cn
		goto f
	}
	bB = hG
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hH = Fn7692(m, d)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hH
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn5145(m, d, 25187828)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	co = 4
	m.StepsLeft = b - 1
	fH = Fn7669(m, d, co, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ak = Q
		ap = cS
		al = co
		goto f
	}
	cp = fH
	goto bZ
b0:
	hI = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	V = hI
	goto c
Y:
	m.StepsLeft = b - 1
	hJ = Fn7497(m, g, am)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = aF
		r = k
		s = g
		t = am
		w = aZ
		u = aG
		x = a0
		v = 5
		goto a
	}
	cT = hJ
	goto Z
aa:
	cr = k + 12
	hK = *(*float64)(unsafe.Add(a, uint32(cr)))
	bk = cr
	a1 = base.F64_add(bG, hK)
	goto ab
ac:
	aH = 0
	fZ = m.G1
	if fZ == 2 {
		goto b5
	}
	bH = a1
	cs = aH
	ct = aH
	cu = aH
b6:
	f7 = m.G1
	if f7 == 2 {
		goto b7
	}
	bl = aH
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	aJ = cs
	aK = ct
	bn = cu
ca:
	gh = m.G1
	cw = 0
	if base.B2i32(gh == cw)|base.B2i32(bl == cw) != 0 {
		goto cb
	}
	y = aJ
cc:
	gk = m.G1
	if gk == 0 {
		goto cd
	}
	bo = aK
ce:
	gl = m.G1
	if gl == 0 {
		goto cf
	}
cg:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gq = m.G1
	if gq == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gA = m.G1
	if gA == 1 {
		q = bk
		r = k
		s = g
		t = bi
		w = a1
		u = bj
		x = bF
		v = 6
		goto a
	}
	bp = cB
	goto ad
b5:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 20
	f3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f3)))
	hL = *(*float64)(unsafe.Add(a, uint32(aI)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hL
	cs = f6
	ct = f4
	cu = f5
	goto b6
q:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cB = 0
	goto p
b7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bl = gd
	goto b8
b9:
	gf = m.G0
	bm = gf - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	cv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cv
	gg = *(*int32)(unsafe.Add(a, _consts[100]))
	aJ = cv
	aK = gg
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gi = Fn5648(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cy = aJ
		cz = aK
		cA = 0
		goto q
	}
	y = gi
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gm&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn10611(m, y)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gp = m.G1
	if gp == cx {
		cy = y
		cz = bo
		cA = cx
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cB = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cF = 12
	gD = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	cG = 16
	gE = *(*int32)(unsafe.Add(a, uint32(R+cG)))
	gF = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	gG = *(*int32)(unsafe.Add(a, uint32(k+cG)))
	aM = gG
	aN = gD
	aO = gE
	aP = gF
	goto ah
ai:
	m.StepsLeft = b - 1
	gI = Fn8672(m, R, aN, aO, aP, aM, 43)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		w = bI
		u = aP
		x = bJ
		v = 7
		goto a
	}
	bq = gI
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cH = 0
	gM = m.G1
	if gM == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 43
	cI = cH
ck:
	gV = m.G1
	if gV == 2 {
		goto cl
	}
	bu = cH
cm:
	g2 = m.G1
	if g2 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cI
co:
	g4 = m.G1
	cJ = 0
	if base.B2i32(g4 == cJ)|base.B2i32(bu == cJ) != 0 {
		goto cp
	}
cq:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
	bv = aU
cs:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cL = aV
cu:
	hc = m.G1
	if hc == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		w = a2
		u = aS
		x = a3
		v = 8
		goto a
	}
	cP = cO
	goto am
cj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gR
	bs = gS
	bt = gT
	cI = gU
	goto ck
s:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cN
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	cO = 0
	goto r
cl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bu = g1
	goto cm
cn:
	g3 = m.G0
	T = g3 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	cK = 1
	m.StepsLeft = b - 1
	Fn7433(m, aU, aV, cK)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == cK {
		cM = aU
		cN = 0
		goto s
	}
	goto cq
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g8
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	ha = Fn10885(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bw {
		cM = bv
		cN = bw
		goto s
	}
	cL = ha
	goto cu
cv:
	m.G0 = C + 16
	cO = cL
	goto r
an:
	m.StepsLeft = b
	return cP
}
func Fn8673(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, f, i, bK, W int32
	var X, c4, c5, c6, c7, c8, c9, da, l, db, Y, dc, bL, dd, bM, Z int32
	var de, bN, df, dg, aa, G, H, I, dh, bO, di, dj, ar, dk, a4, dl int32
	var dm, dn, do, dp, as, dq, dr, ds, dt, J, A, bP, bQ, du, dv, dw int32
	var dx, dy, dz, dA, ab, dB, dC, bR, j, at, dD, bS, dE, bT, dF, dG int32
	var a5, dH, n, dI, ac, dJ, dK, dL, dM, bU, dN, a6, dO, ad, dP, au int32
	var av, dQ, bV, dR, dS, dT, dU, aw, dV, bW, dW, dX, bX, a7, dY, ax int32
	var ay, az, aA, dZ, d0, d1, d2, d3, d4, aB, d5, d6, d7, bY, bZ, d8 int32
	var aC, d9, ea, aD, eb, ec, ed, a8, ee, o, k, b0, aE, B, ef, eg int32
	var ae, eh, b1, g, a9, ei, ej, b2, b3, ek, p, b4, el, b5, b6, b7 int32
	var K, L, af, ag, em, b8, en, eo, ep, eq, er, ba, es, et, c, b9 int32
	var eu, ev, ew, ex, ey, ez, eA, N, eB, bb, eC, eD, ca, cb, bc, eE int32
	var cc, eF, eG, cd, eH, eI, O, eJ, eK, ce, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, cf, eU, eV, cg, eW, ah, ai, eX, eY, eZ, e0, e1, e2 int32
	var bd, e3, e4, e5, e6, e7, e8, aj, e9, ch, fa, fb, fc, fd, fe, be int32
	var ff, fg, d, ci, fh, fi, fj, fk, fl, fm, fn, P, fo, bf, fp, fq int32
	var cj, ck, bg, fr, cl, fs, ft, cm, fu, fv, Q, fw, fx, cn, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, co, fH, fI, cp, fJ, ak, al, fK, fL int32
	var fM, fN, fO, fP, bh, fQ, fR, fS, fT, fU, aF, am, aG, fV, fW, cq int32
	var bi, bj, fX, cr, bk, fY, aH, fZ, f0, f1, f2, f3, aI, f4, f5, f6 int32
	var cs, ct, cu, f7, f8, f9, ga, gb, gc, gd, bl, ge, gf, bm, cv, gg int32
	var aJ, aK, bn, gh, cw, gi, gj, y, gk, bo, gl, gm, gn, cx, gp, gq int32
	var cy, cz, cA, gr, gs, gt, gu, gv, gw, aL, gx, gy, gz, cB, gA, bp int32
	var gB, R, cC, cD, cE, gC, cF, gD, cG, gE, gF, gG, aM, aN, aO, aP int32
	var gH, gI, gJ, bq, gK, S, an, aQ, aR, aS, gL, cH, gM, gN, gO, gP int32
	var gQ, aT, gR, gS, gT, gU, br, bs, bt, cI, gV, gW, gX, gY, gZ, g0 int32
	var g1, bu, g2, g3, T, aU, aV, C, g4, cJ, cK, g5, g6, g7, g8, bv int32
	var g9, bw, ha, hb, cL, hc, cM, cN, hd, he, hf, hg, hh, hi, aW, hj int32
	var hk, hl, cO, hm, cP, hn, q, r, s, t, u, v, ho, hp, hq, hr int32
	var hs, ht, D, hu, hv, hw int32
	var cQ, hx, hy, h, e, hz, E, hA, hB, bx, by, hC, bz, bA, cR, hD float64
	var ao, U, aX, hE, F, hF, hG, bB, bC, hH, bD, bE, cS, hI, ap, V float64
	var aY, aZ, a0, hJ, cT, bF, bG, hK, a1, hL, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cQ = float64(0)
	cU = m.G1
	if cU == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	h = cQ
	X = aq
	e = cQ
u:
	c4 = m.G1
	if c4 == 2 {
		goto v
	}
	l = aq
w:
	db = m.G1
	if db != 0 {
		goto x
	}
	Y = i & 1
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	dh = m.G1
	bO = 0
	if base.B2i32(dh == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aD = aa
G:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	o = a8
	k = aC
	b0 = G
	aE = H
	B = I
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	ae = b0
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	aj = o
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fU = m.G1
	if fU == 0 {
		cq = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aZ = aX
	aG = ag
	a0 = aY
l:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cT = aZ
Z:
	cq = aF
	bi = am
	bj = aG
	bF = a0
	bG = cT
X:
	fX = m.G1
	if fX == 0 {
		goto aa
	}
	bk = cq
	a1 = bG
ab:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gB = m.G1
	if gB == 0 {
		goto ae
	}
	R = bp
	cC = g
	cD = bi
	bI = a1
	cE = bj
	bJ = bF
af:
	gC = m.G1
	if gC == 0 {
		goto ag
	}
	aM = k
	aN = cC
	aO = cD
	aP = cE
ah:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	a2 = bI
	aS = aP
	a3 = bJ
j:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cP = S
am:
	hn = m.G1
	if hn == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 36
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hx = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hy = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cZ
	i = c3
	bK = c0
	W = c1
	h = hx
	X = c2
	e = hy
	goto u
a:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = v
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 36
	m.StepsLeft = b
	return 0
v:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	l = da
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	de = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	df = *(*int32)(unsafe.Add(a, uint32(bN)))
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = dg
	H = de
	I = df
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		a2 = h
		aS = X
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		b0 = dd
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 28510708
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 28512220
at:
	Z = bM
	goto g
ar:
	Z = 28510704
	goto g
aq:
	Z = 28510700
	goto g
as:
	bM = 28510636
	goto at
B:
	m.StepsLeft = b - 1
	di = Fn7466(m, i, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		q = aa
		r = i
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 0
		goto a
	}
	ar = di
	goto C
D:
	a4 = 0
	dl = m.G1
	if dl == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	du = m.G1
	if du == 2 {
		goto aw
	}
	ab = a4
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dD = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dI = m.G1
	if dI != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
aH:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dO = m.G1
	if dO == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
	aw = au
aP:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bX = aw
aR:
	a7 = bX
n:
	dY = m.G1
	if dY == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bZ = 1
	d8 = m.G1
	if d8 == bZ {
		q = aa
		r = ar
		s = G
		t = H
		w = h
		u = I
		x = e
		v = bZ
		goto a
	}
	aC = bY
	goto E
au:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = dq
	A = dt
	bP = dr
	bQ = ds
	goto av
h:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aA
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bY = 0
	goto o
aw:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ab = dA
	goto ax
ay:
	dC = m.G0
	bR = dC - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dD
	goto aB
aC:
	dE = m.G1
	bT = 0
	if base.B2i32(dE == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dH = m.G1
	if dH == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dF = Fn7473(m, J, A)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dF
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if dK&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dM = Fn4300(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dN = m.G1
	if dN == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dM
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	bV = 1
	m.StepsLeft = b - 1
	Fn7433(m, au, av, bV)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == bV {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dU
	goto aP
aQ:
	bW = 1
	m.StepsLeft = b - 1
	dW = Fn10885(m, aw, 45, bW, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bW {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bX = dW
	goto aR
aS:
	m.G0 = j + 16
	bY = a7
	goto o
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = ea
	goto G
H:
	m.StepsLeft = b - 1
	ec = Fn8671(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = aD
		r = aC
		s = G
		t = H
		w = h
		u = I
		x = e
		v = 2
		goto a
	}
	a8 = ec
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = eg&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		a2 = h
		aS = B
		a3 = e
		goto j
	case 11:
		R = o
		cC = ae
		cD = aE
		bI = h
		cE = B
		bJ = e
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b1
	a9 = b1 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b4 = p & 1
	if b4 != 0 {
		aF = o
		am = p
		aZ = h
		aG = b4
		a0 = e
		goto l
	}
	el = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = el
		goto d
	}
	b5 = p & 2
	if b5 != 0 {
		K = p
		L = b5
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = base.B2i32(b6&31 == 10)
	if b6&31 == 10 {
		aF = o
		am = p
		aZ = h
		aG = b7
		a0 = e
		goto l
	}
	K = p
	L = b7
d:
	af = K
	ag = L
	goto Q
aV:
	ej = base.B2i32(g == 0)
	if g == 0 {
		K = ej
		L = B
		goto d
	}
	b2 = g & 2
	if b2 != 0 {
		K = b2
		L = B
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	ek = base.B2i32(b3&31 != 10)
	if b3&31 != 10 {
		K = ek
		L = B
		goto d
	}
	goto aW
R:
	b8 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	c = g
	b9 = b8
	E = float64(0)
aY:
	eu = m.G1
	if eu == 2 {
		goto aZ
	}
	N = b8
a0:
	eB = m.G1
	if eB != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bc = bb
a4:
	eE = m.G1
	cc = 0
	if base.B2i32(eE == cc)|base.B2i32(N == cc) != 0 {
		goto a5
	}
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
	cd = bc
a8:
	eH = m.G1
	if eH == 0 {
		goto a9
	}
	O = cd
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
bc:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eM = m.G1
	if eM == 0 {
		goto bf
	}
	by = bx
bg:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	bA = bz
bk:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eS = m.G1
	if eS == 0 {
		goto bn
	}
	cR = bA
bo:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cg = c
bq:
	eW = m.G1
	if eW == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e6 = m.G1
	if e6 == 1 {
		q = o
		r = k
		s = g
		t = af
		w = h
		u = ag
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ba)))
	hz = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	c = es
	b9 = et
	E = hz
	goto aY
e:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ai
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	U = float64(0)
	goto b
aZ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	N = eA
	goto a0
a1:
	bb = b9
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	ca = 0
	cb = base.B2i32(c&1 == ca)
	if cb == ca {
		goto bu
	}
	bc = cb
	goto a4
bs:
	eD = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cd = eD
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eI&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cR = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hA = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hA
	goto b
bd:
	m.StepsLeft = b - 1
	hB = Fn4280(m, c)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eL = m.G1
	if eL == ce {
		ah = O
		ao = E
		ai = ce
		goto e
	}
	bx = hB
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hC = Fn7692(m, c)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hC
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn5145(m, c, 25187828)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cf = 4
	m.StepsLeft = b - 1
	eU = Fn7669(m, c, cf, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ah = O
		ao = cR
		ai = cf
		goto e
	}
	cg = eU
	goto bq
br:
	hD = *(*float64)(unsafe.Add(a, uint32(cg+12)))
	U = hD
	goto b
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e8
	goto U
V:
	ch = 0
	fa = m.G1
	if fa == 2 {
		goto bw
	}
	d = aj
	ci = ch
	F = float64(0)
bx:
	fh = m.G1
	if fh == 2 {
		goto by
	}
	P = ch
bz:
	fo = m.G1
	if fo != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fp = m.G1
	if fp == 0 {
		goto bC
	}
	bg = bf
bD:
	fr = m.G1
	cl = 0
	if base.B2i32(fr == cl)|base.B2i32(P == cl) != 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
	cm = bg
bH:
	fu = m.G1
	if fu == 0 {
		goto bI
	}
	Q = cm
bJ:
	fw = m.G1
	if fw == 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	bC = bB
bP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fC = m.G1
	if fC == 0 {
		goto bS
	}
	bE = bD
bT:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fF = m.G1
	if fF == 0 {
		goto bW
	}
	cS = bE
bX:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	cp = d
bZ:
	fJ = m.G1
	if fJ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fT = m.G1
	if fT == 1 {
		q = aj
		r = k
		s = g
		t = af
		w = aX
		u = ag
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	hE = *(*float64)(unsafe.Add(a, uint32(be)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(be)+4))
	d = ff
	ci = fg
	F = hE
	goto bx
f:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = al
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 16
	V = float64(0)
	goto c
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	P = fn
	goto bz
bA:
	bf = ci
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	cj = 0
	ck = base.B2i32(d&1 == cj)
	if ck == cj {
		goto b3
	}
	bg = ck
	goto bD
b1:
	fq = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cm = fq
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn5145(m, d, 25187828)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = fv&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cS = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hF = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hF
	goto c
bM:
	m.StepsLeft = b - 1
	hG = Fn4280(m, d)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fy = m.G1
	if fy == cn {
		ak = Q
		ap = F
		al = cn
		goto f
	}
	bB = hG
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hH = Fn7692(m, d)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hH
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn5145(m, d, 25187828)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	co = 4
	m.StepsLeft = b - 1
	fH = Fn7669(m, d, co, 25187828, 3505)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ak = Q
		ap = cS
		al = co
		goto f
	}
	cp = fH
	goto bZ
b0:
	hI = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	V = hI
	goto c
Y:
	m.StepsLeft = b - 1
	hJ = Fn7497(m, g, am)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		q = aF
		r = k
		s = g
		t = am
		w = aZ
		u = aG
		x = a0
		v = 5
		goto a
	}
	cT = hJ
	goto Z
aa:
	cr = k + 12
	hK = *(*float64)(unsafe.Add(a, uint32(cr)))
	bk = cr
	a1 = base.F64_sub(bG, hK)
	goto ab
ac:
	aH = 0
	fZ = m.G1
	if fZ == 2 {
		goto b5
	}
	bH = a1
	cs = aH
	ct = aH
	cu = aH
b6:
	f7 = m.G1
	if f7 == 2 {
		goto b7
	}
	bl = aH
b8:
	ge = m.G1
	if ge == 0 {
		goto b9
	}
	aJ = cs
	aK = ct
	bn = cu
ca:
	gh = m.G1
	cw = 0
	if base.B2i32(gh == cw)|base.B2i32(bl == cw) != 0 {
		goto cb
	}
	y = aJ
cc:
	gk = m.G1
	if gk == 0 {
		goto cd
	}
	bo = aK
ce:
	gl = m.G1
	if gl == 0 {
		goto cf
	}
cg:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gq = m.G1
	if gq == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gA = m.G1
	if gA == 1 {
		q = bk
		r = k
		s = g
		t = bi
		w = a1
		u = bj
		x = bF
		v = 6
		goto a
	}
	bp = cB
	goto ad
b5:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 20
	f3 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f3)))
	hL = *(*float64)(unsafe.Add(a, uint32(aI)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hL
	cs = f6
	ct = f4
	cu = f5
	goto b6
q:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cB = 0
	goto p
b7:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	bl = gd
	goto b8
b9:
	gf = m.G0
	bm = gf - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	cv = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cv
	gg = *(*int32)(unsafe.Add(a, _consts[100]))
	aJ = cv
	aK = gg
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gi = Fn5648(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cy = aJ
		cz = aK
		cA = 0
		goto q
	}
	y = gi
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gm&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn10611(m, y)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gp = m.G1
	if gp == cx {
		cy = y
		cz = bo
		cA = cx
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cB = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cF = 12
	gD = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	cG = 16
	gE = *(*int32)(unsafe.Add(a, uint32(R+cG)))
	gF = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	gG = *(*int32)(unsafe.Add(a, uint32(k+cG)))
	aM = gG
	aN = gD
	aO = gE
	aP = gF
	goto ah
ai:
	m.StepsLeft = b - 1
	gI = Fn8672(m, R, aN, aO, aP, aM, 45)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		w = bI
		u = aP
		x = bJ
		v = 7
		goto a
	}
	bq = gI
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cH = 0
	gM = m.G1
	if gM == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 45
	cI = cH
ck:
	gV = m.G1
	if gV == 2 {
		goto cl
	}
	bu = cH
cm:
	g2 = m.G1
	if g2 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cI
co:
	g4 = m.G1
	cJ = 0
	if base.B2i32(g4 == cJ)|base.B2i32(bu == cJ) != 0 {
		goto cp
	}
cq:
	g6 = m.G1
	if g6 == 0 {
		goto cr
	}
	bv = aU
cs:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cL = aV
cu:
	hc = m.G1
	if hc == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hm = m.G1
	if hm == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		w = a2
		u = aS
		x = a3
		v = 8
		goto a
	}
	cP = cO
	goto am
cj:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gR
	bs = gS
	bt = gT
	cI = gU
	goto ck
s:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cN
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cM
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	cO = 0
	goto r
cl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	bu = g1
	goto cm
cn:
	g3 = m.G0
	T = g3 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	cK = 1
	m.StepsLeft = b - 1
	Fn7433(m, aU, aV, cK)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == cK {
		cM = aU
		cN = 0
		goto s
	}
	goto cq
cr:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g8
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	ha = Fn10885(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == bw {
		cM = bv
		cN = bw
		goto s
	}
	cL = ha
	goto cu
cv:
	m.G0 = C + 16
	cO = cL
	goto r
an:
	m.StepsLeft = b
	return cP
}
func Fn9054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn8958(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, aq, bp, bq, e, ar, br, bs, bt, bu, bv int32
	var bw, bx, as, by, bz, at, au, d, bA, av, G, j, H, k, aw, ax int32
	var ay, I, J, az, K, l, L, bB, aA, N, aB, aC, aD, n, o, O int32
	var aE, aF, aG, aH, aI, aJ, P, p, Q, q, aK, aL, aM, R, S, aN int32
	var T, r, U, bC, aO, V, aP, aQ, aR, s, t, W, aS, aT, aU, aV int32
	var aW, aX, X, u, Y, v, aY, aZ, a0, Z, aa, a1, ab, w, ac, bD int32
	var a2, ad, a3, a4, a5, x, y, ae, a6, a7, a8, a9, ba, bb, bE, bc int32
	var z, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, h, f, bd, be int32
	var af, bP, bQ, bR, bS, bT, bU, bV, A, bW, bX, bf, bY, bZ, ag, c int32
	var b0, B, b1, bg, b2, b3, C, b4, b5, D, b6, b7, bh, b8, ah, b9 int32
	var ca, cb, ai, aj, ak, cc, bi, cd, ce, cf, al, am, an, ao, ap, cg int32
	var ch, ci, cj, ck, cl, i, cm, cn, co, cp, E, cq, cr, cs, ct, cu int32
	var cv, cw, bj, cx, cy, cz int32
	_ = cd
	F = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = l2
	ar = F
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	as = F
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	au = F
	d = ar
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bE = m.G1
	bc = 0
	if base.B2i32(bE == bc)|base.B2i32(as == bc) != 0 {
		goto v
	}
w:
	E = e
b:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = bp
	ar = bq
	goto o
y:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	as = bx
	goto q
r:
	bz = m.G0
	at = bz - 16
	m.G0 = at
	au = base.B2i32(14 < l1)
	d = at
	goto s
t:
	if au != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	av = 101
	G = 25182598
	j = l0
	H = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(k-91) < 4294967270 {
		goto A
	}
	aw = k | 32
B:
	if base.I32_extend8_s(av) == aw {
		goto C
	}
	N = k
	aB = G
	aC = j
	aD = H
D:
	if base.B2i32(N != 95)&base.B2i32(N&255 != 45) != 0 {
		goto e
	}
	n = aB
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 4294967269 < uint32(O&-33-91) {
		n = o
		goto f
	}
	if 4294967285 < uint32(O-58) {
		n = o
		goto f
	}
	aE = O & 255
	if base.B2i32(aE != 95)&base.B2i32(aE != 45) != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF == 0 {
		goto g
	}
	aG = 1
	aH = aD - aG
	if aH != 0 {
		av = aF
		G = o
		j = aC + aG
		H = aH
		goto z
	}
g:
	if l3 != 0 {
		goto E
	}
	aI = 0
F:
	E = e&-3 | aI
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l3 != 0 {
		goto G
	}
	bb = 25174744
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 25180529
	p = l0
	Q = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q-91) < 4294967270 {
		goto J
	}
	aK = q | 32
K:
	if base.I32_extend8_s(aJ) == aK {
		goto L
	}
	V = q
	aP = P
	aQ = p
	aR = Q
M:
	if base.B2i32(V != 95)&base.B2i32(V&255 != 45) != 0 {
		goto c
	}
	s = aP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 4294967269 < uint32(W&-33-91) {
		s = t
		goto h
	}
	if 4294967285 < uint32(W-58) {
		s = t
		goto h
	}
	aS = W & 255
	if base.B2i32(aS != 95)&base.B2i32(aS != 45) != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		goto i
	}
	aU = 1
	aV = aR - aU
	if aV != 0 {
		aJ = aT
		P = t
		p = aQ + aU
		Q = aV
		goto I
	}
i:
	if l3 != 0 {
		goto N
	}
	aW = 0
O:
	E = e&-5 | aW
	goto b
A:
	aw = k
	goto B
C:
	ax = G
	ay = j
	I = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 1 {
		goto g
	}
	J = 1
	az = I - J
	K = ay + J
	l = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	L = ax + J
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(l-91) < 4294967270 {
		goto Q
	}
	aA = l | 32
R:
	if bB == aA {
		ax = L
		ay = K
		I = az
		goto P
	}
	N = l
	aB = L
	aC = K
	aD = az
	goto D
Q:
	aA = l
	goto R
E:
	aI = 2
	goto F
c:
	if 8 < l1 {
		goto a
	}
	aX = 111
	X = 25254859
	u = l0
	Y = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if uint32(v-91) < 4294967270 {
		goto T
	}
	aY = v | 32
U:
	if base.I32_extend8_s(aX) == aY {
		goto V
	}
	ad = v
	a3 = X
	a4 = u
	a5 = Y
W:
	if base.B2i32(ad != 95)&base.B2i32(ad&255 != 45) != 0 {
		goto a
	}
	x = a3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 4294967269 < uint32(ae&-33-91) {
		x = y
		goto j
	}
	if 4294967285 < uint32(ae-58) {
		x = y
		goto j
	}
	a6 = ae & 255
	if base.B2i32(a6 != 95)&base.B2i32(a6 != 45) != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a7 == 0 {
		goto k
	}
	a8 = 1
	a9 = a5 - a8
	if a9 != 0 {
		aX = a7
		X = y
		u = a4 + a8
		Y = a9
		goto S
	}
k:
	if l3 != 0 {
		goto X
	}
	ba = 0
Y:
	E = e&-9 | ba
	goto b
J:
	aK = q
	goto K
L:
	aL = P
	aM = p
	R = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 1 {
		goto i
	}
	S = 1
	aN = R - S
	T = aM + S
	r = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	U = aL + S
	bC = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if uint32(r-91) < 4294967270 {
		goto aa
	}
	aO = r | 32
ab:
	if bC == aO {
		aL = U
		aM = T
		R = aN
		goto Z
	}
	V = r
	aP = U
	aQ = T
	aR = aN
	goto M
aa:
	aO = r
	goto ab
N:
	aW = 4
	goto O
T:
	aY = v
	goto U
V:
	aZ = X
	a0 = u
	Z = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 1 {
		goto k
	}
	aa = 1
	a1 = Z - aa
	ab = a0 + aa
	w = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ac = aZ + aa
	bD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if uint32(w-91) < 4294967270 {
		goto ad
	}
	a2 = w | 32
ae:
	if bD == a2 {
		aZ = ac
		a0 = ab
		Z = a1
		goto ac
	}
	ad = w
	a3 = ac
	a4 = ab
	a5 = a1
	goto W
ad:
	a2 = w
	goto ae
X:
	ba = 8
	goto Y
G:
	bb = 27865765
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 25368173
	f = d
	bd = z
	be = z
	af = z
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	A = z
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ag = bd
	c = be
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	B = ag
am:
	b1 = m.G1
	bg = 0
	if base.B2i32(b1 == bg)|base.B2i32(A == bg) != 0 {
		goto an
	}
	C = B
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	D = af
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(A == 1) != 0 {
		goto ar
	}
	ah = f
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	ai = h
	aj = ah
	ak = C
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 2) != 0 {
		goto av
	}
l:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
m:
	cp = m.G1
	if cp == 1 {
		goto y
	}
	goto w
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bK
	f = bO
	bd = bL
	be = bM
	af = bN
	goto ag
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto m
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = bV
	goto ai
aj:
	bX = m.G0
	bf = bX - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bY = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ag = base.B2i32(bZ == 2)
	c = bf
	goto ak
al:
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	B = c + 8
	goto am
an:
	m.StepsLeft = b - 1
	b2 = Fn11149(m, B)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		al = h
		am = f
		an = B
		ao = af
		ap = 0
		goto d
	}
	C = b2
	goto ao
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = b5
	goto aq
ar:
	m.StepsLeft = b - 1
	b7 = Fn5091(m, 0, C, D, h, f)
	a = m.M
	b = m.StepsLeft
	bh = 1
	b8 = m.G1
	if b8 == bh {
		al = h
		am = f
		an = C
		ao = D
		ap = bh
		goto d
	}
	ah = b7
	goto as
at:
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = ca
	aj = cb
	ak = c + 12
	goto au
av:
	bi = 1
	m.StepsLeft = b - 1
	cd = Fn11004(m, ai, aj, bi, ak)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == bi {
		al = ai
		am = aj
		an = ak
		ao = D
		ap = 2
		goto d
	}
	goto l
aw:
	m.G0 = c + 16
	goto m
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return E
}
func Fn9131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bZ, b0, b1, b2, b3, s, b4, b5, b6, b7, b8, b9, aM, ah, ai int32
	var aN, aO, aP, ca, cb, cc, cd, ce, cf, cg, aQ, ch, ci, aR, aS, e int32
	var aj, z, aT, aU, aV, cj, ck, aW, c, f, aX, cl, A, aY, aZ, B int32
	var cm, C, a0, a1, D, cn, a2, E, a3, a4, F, co, a5, g, h, p int32
	var cp, N, ak, cq, a6, a7, a8, a9, al, am, O, t, u, P, ba, cr int32
	var bb, bc, an, bd, d, be, q, bf, cs, G, bg, bh, H, ct, I, bi int32
	var bj, J, cu, bk, K, bl, bm, L, cv, bn, i, j, r, cw, Q, ao int32
	var cx, bo, bp, bq, br, ap, aq, R, v, w, S, bs, cy, bt, bu, ar int32
	var n, as, cz, at, bv, T, au, U, bw, bx, by, av, aw, bz, ax, V int32
	var ay, cA, bA, bB, az, bC, bD, W, X, aA, bE, bF, bG, bH, aB, bI int32
	var Y, aC, Z, bJ, bK, bL, aD, aE, bM, aF, aa, aG, cB, bN, bO, aH int32
	var bP, bQ, ab, ac, aI, bR, bS, bT, bU, k, l, o, aJ, ad, ae, af int32
	var ag, cC, bV, cD, cE, aK, cF, bW, aL, cG, cH, cI, cJ, cK, cL, cM int32
	var x, cN, cO, cP, bX, bY int32
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto s
	}
	aM = l0
	ah = l1
	ai = l2
	aN = y
	aO = y
	aP = y
t:
	ca = m.G1
	if ca == 2 {
		goto u
	}
	aQ = y
v:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto w
	}
	aR = base.B2i32(ah <= 0)
x:
	if aR != 0 {
		goto y
	}
	aS = 1
z:
	if aS == 0 {
		aL = ai
		goto h
	}
	e = aM
	aj = ah
	z = ai
	aT = aN
	aU = aO
	aV = aP
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto B
	}
	aJ = e
	ad = aj
	ae = aT
	af = aU
	ag = aV
C:
	cC = m.G1
	bV = 0
	if base.B2i32(cC == bV)|base.B2i32(aQ == bV) != 0 {
		goto D
	}
	aK = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
G:
	aL = aK
h:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aM = b4
	ah = b9
	ai = b5
	aN = b6
	aO = b7
	aP = b8
	goto t
I:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ag
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
u:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aQ = cg
	goto v
w:
	aR = y
	goto x
y:
	aS = ch
	goto z
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck != 43 {
		aL = z
		goto h
	}
	aW = 1
	c = e + aW
	f = aj - aW
	if f != 0 {
		goto J
	}
	d = 0
K:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch be - 43 {
	case 0, 2:
		goto L
	default:
	}
	q = 1
	if d <= 0 {
		goto M
	}
	bf = 0
	if c&3 == bf {
		goto i
	}
	if d == 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 45 {
		goto N
	}
	G = d - 1
	bg = 0
	bh = base.B2i32(G != bg)
	H = e + 2
	if H&3 == bg {
		i = H
		j = G
		r = bh
		goto b
	}
	if G == 0 {
		i = H
		j = G
		r = bh
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ct == 45 {
		v = H
		w = G
		goto d
	}
	I = d - 2
	bi = 0
	bj = base.B2i32(I != bi)
	bY = 3
	J = e + bY
	if J&bY == bi {
		i = J
		j = I
		r = bj
		goto b
	}
	if I == 0 {
		i = J
		j = I
		r = bj
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cu == 45 {
		v = J
		w = I
		goto d
	}
	bk = 3
	K = d - bk
	bl = 0
	bm = base.B2i32(K != bl)
	L = e + 4
	if L&bk == bl {
		i = L
		j = K
		r = bm
		goto b
	}
	if K == 0 {
		i = L
		j = K
		r = bm
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cv == 45 {
		v = L
		w = K
		goto d
	}
	bn = d - 4
	i = e + 5
	j = bn
	r = base.B2i32(bn != 0)
b:
	if r == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cw == 45 {
		aq = i
		R = j
		goto k
	}
	if uint32(j) < 4 {
		aq = i
		R = j
		goto k
	}
	Q = i
	ao = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = cx ^ 757935405
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = Q
		w = ao
		goto d
	}
	bq = 4
	br = Q + bq
	ap = ao - bq
	if 3 < uint32(ap) {
		Q = br
		ao = ap
		goto O
	}
	aq = br
	R = ap
k:
	if R == 0 {
		goto j
	}
	v = aq
	w = R
d:
	S = v
	bs = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 45 == cy {
		goto Q
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		S = S + bt
		bs = bu
		goto P
	}
j:
	ar = 0
R:
	if ar != 0 {
		goto S
	}
	n = d
T:
	as = n + c
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cz != 45 {
		goto U
	}
	if 4 < n {
		goto f
	}
	if n == 0 {
		goto V
	}
	at = 25246167
	bv = 119
	T = c
	au = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if uint32(U-91) < 4294967270 {
		goto X
	}
	bw = U | 32
Y:
	if base.I32_extend8_s(bv) == bw {
		goto Z
	}
	bB = at
	az = U
	bC = T
	bD = au
aa:
	if base.B2i32(az != 95)&base.B2i32(az&255 != 45) != 0 {
		goto f
	}
	W = bB
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	aA = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 4294967269 < uint32(aA&-33-91) {
		W = X
		goto l
	}
	if 4294967285 < uint32(aA-58) {
		W = X
		goto l
	}
	bE = aA & 255
	if base.B2i32(bE != 95)&base.B2i32(bE != 45) != 0 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bF == 0 {
		goto m
	}
	bG = 1
	bH = bD - bG
	if bH != 0 {
		at = X
		bv = bF
		T = bC + bG
		au = bH
		goto W
	}
m:
	k = d - n
	l = as
	o = q
a:
	aJ = k + l
	ad = k
	ae = l
	af = f
	ag = o
	goto C
J:
	aX = 0
	if c&3 == aX {
		goto n
	}
	if f == 0 {
		goto n
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == 43 {
		goto ab
	}
	A = f - 1
	aY = 0
	aZ = base.B2i32(A != aY)
	B = e + 2
	if B&3 == aY {
		g = B
		h = A
		p = aZ
		goto c
	}
	if A == 0 {
		g = B
		h = A
		p = aZ
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm == 43 {
		t = B
		u = A
		goto e
	}
	C = f - 2
	a0 = 0
	a1 = base.B2i32(C != a0)
	bX = 3
	D = e + bX
	if D&bX == a0 {
		g = D
		h = C
		p = a1
		goto c
	}
	if C == 0 {
		g = D
		h = C
		p = a1
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cn == 43 {
		t = D
		u = C
		goto e
	}
	a2 = 3
	E = f - a2
	a3 = 0
	a4 = base.B2i32(E != a3)
	F = e + 4
	if F&a2 == a3 {
		g = F
		h = E
		p = a4
		goto c
	}
	if E == 0 {
		g = F
		h = E
		p = a4
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 43 {
		t = F
		u = E
		goto e
	}
	a5 = f - 4
	g = e + 5
	h = a5
	p = base.B2i32(a5 != 0)
c:
	if p == 0 {
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 43 {
		am = g
		O = h
		goto p
	}
	if uint32(h) < 4 {
		am = g
		O = h
		goto p
	}
	N = g
	ak = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = cq ^ 724249387
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		t = N
		u = ak
		goto e
	}
	a8 = 4
	a9 = N + a8
	al = ak - a8
	if 3 < uint32(al) {
		N = a9
		ak = al
		goto ac
	}
	am = a9
	O = al
p:
	if O == 0 {
		goto o
	}
	t = am
	u = O
e:
	P = t
	ba = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 43 == cr {
		goto ae
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		P = P + bb
		ba = bc
		goto ad
	}
o:
	an = 0
af:
	if an != 0 {
		goto ag
	}
	bd = f
ah:
	d = bd
	goto K
n:
	g = c
	h = f
	p = base.B2i32(f != aX)
	goto c
ab:
	t = c
	u = f
	goto e
ae:
	an = P
	goto af
ag:
	bd = an - c
	goto ah
L:
	k = d - 1
	l = e + 2
	o = base.B2i32(be == 43)
	goto a
M:
	k = d
	l = c
	o = q
	goto a
i:
	i = c
	j = d
	r = base.B2i32(d != bf)
	goto b
N:
	v = c
	w = d
	goto d
Q:
	ar = S
	goto R
S:
	n = ar - c
	goto T
U:
	k = d
	l = c
	o = q
	goto a
f:
	if 7 < n {
		goto ai
	}
	if n == 0 {
		goto aj
	}
	aB = 25174663
	bI = 119
	Y = c
	aC = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if uint32(Z-91) < 4294967270 {
		goto al
	}
	bJ = Z | 32
am:
	if base.I32_extend8_s(bI) == bJ {
		goto an
	}
	bO = aB
	aH = Z
	bP = Y
	bQ = aC
ao:
	if aH == 95 {
		goto q
	}
	if aH&255 == 45 {
		goto q
	}
	k = d
	l = c
	o = q
	goto a
V:
	k = d
	l = c
	o = q
	goto a
X:
	bw = U
	goto Y
Z:
	bx = at
	by = T
	av = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 1 {
		goto m
	}
	aw = 1
	bz = av - aw
	ax = by + aw
	V = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	ay = bx + aw
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if uint32(V-91) < 4294967270 {
		goto aq
	}
	bA = V | 32
ar:
	if cA == bA {
		bx = ay
		by = ax
		av = bz
		goto ap
	}
	bB = ay
	az = V
	bC = ax
	bD = bz
	goto aa
aq:
	bA = V
	goto ar
ai:
	k = d
	l = c
	o = q
	goto a
aj:
	k = d
	l = c
	o = q
	goto a
as:
	k = d - n
	l = as
	o = 0
	goto a
g:
	goto as
al:
	bJ = Z
	goto am
an:
	bK = aB
	bL = Y
	aD = aC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 1 {
		goto g
	}
	aE = 1
	bM = aD - aE
	aF = bL + aE
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aG = bK + aE
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if uint32(aa-91) < 4294967270 {
		goto au
	}
	bN = aa | 32
av:
	if cB == bN {
		bK = aG
		bL = aF
		aD = bM
		goto at
	}
	bO = aG
	aH = aa
	bP = aF
	bQ = bM
	goto ao
au:
	bN = aa
	goto av
q:
	ab = bO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 4294967269 < uint32(aI&-33-91) {
		ab = ac
		goto r
	}
	if 4294967285 < uint32(aI-58) {
		ab = ac
		goto r
	}
	bR = aI & 255
	if bR == 95 {
		goto aw
	}
	if bR != 45 {
		k = d
		l = c
		o = q
		goto a
	}
aw:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bS == 0 {
		goto g
	}
	bT = 1
	bU = bQ - bT
	if bU != 0 {
		aB = ac
		bI = bS
		Y = bP + bT
		aC = bU
		goto ak
	}
	goto g
D:
	m.StepsLeft = b - 1
	cD = Fn9130(m, ae, ad, z, ag)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto I
	}
	aK = cD
	goto E
F:
	bW = af - ad
	if 0 < bW {
		e = aJ
		aj = bW
		z = aK
		aT = ae
		aU = af
		aV = ag
		goto A
	}
	goto G
H:
	m.StepsLeft = b
	return aL
}
func Fn9288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn7645(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 27866556)
	if C == 27866556 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn5123(m, U, 27866556)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27866556 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, z, 27866556)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) <= uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27866556 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn5123(m, G, 27866556)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn9240(m, d, 4418, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25185321, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5124(m, B, 25185337)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5124(m, d, 25185337)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5124(m, av, 25185337)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[101]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn7645(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 27866556)
	if C == 27866556 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn5123(m, U, 27866556)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27866556 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, z, 27866556)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) < uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27866556 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn5123(m, G, 27866556)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn9240(m, d, 4418, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25185321, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5124(m, B, 25185337)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5124(m, d, 25185337)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn5124(m, av, 25185337)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, c, aM, aN int32
	var aO, v, w, cf, cg, ch, ci, cj, ck, cl, x, cm, cn, aP, aQ, C int32
	var D, g, co, aa, cp, cq, e, aR, cr, ab, ac, aS, aT, aU, cs, aV int32
	var ct, cu, ad, aW, aX, cv, cw, aY, cx, cy, cz, E, F, cA, G, cB int32
	var aZ, y, cC, cD, cE, cF, cG, H, cH, cI, cJ, cK, I, a0, a1, a2 int32
	var cL, cM, cN, cO, cP, cQ, cR, a3, cS, cT, ae, a4, a5, a6, a7, a8 int32
	var cU, J, cV, a9, K, ba, L, cW, bb, cX, bc, bd, be, bf, bg, cY int32
	var af, ag, cZ, bh, ah, c0, c1, c2, c3, c4, c5, c6, c7, N, c8, c9 int32
	var da, db, ai, dc, dd, aj, de, bi, df, j, dg, dh, di, dj, dk, k int32
	var dl, dm, dn, do, dp, dq, d, bj, ak, bk, al, am, dr, ds, dt, du int32
	var dv, dw, dx, an, dy, dz, bl, dA, ao, z, dB, bm, ap, dC, bn, dD int32
	var dE, l, dF, dG, dH, dI, bo, n, aq, dJ, bp, dK, O, ar, as, dL int32
	var dM, bq, dN, br, dO, dP, bs, A, bt, dQ, bu, at, dR, dS, bv, bw int32
	var bx, by, bz, dT, dU, dV, dW, dX, dY, o, dZ, d0, d1, bA, bB, d2 int32
	var p, d3, au, bC, d4, bD, av, bE, d5, aw, d6, f, d7, bF, d8, d9 int32
	var ax, ea, bG, eb, ay, az, ec, aA, bH, ed, P, B, ee, ef, aB, eg int32
	var bI, aC, eh, aD, ei, ej, ek, el, em, bJ, en, eo, bK, bL, ep, eq int32
	var er, es, et, eu, ev, bM, ew, ex, bN, ey, Q, R, ez, eA, bO, S int32
	var eB, bP, eC, eD, bQ, aE, eE, eF, eG, eH, eI, eJ, eK, bR, eL, eM int32
	var eN, bS, eO, q, eP, eQ, eR, eS, bT, r, aF, eT, bU, eU, T, aG int32
	var aH, eV, eW, eX, bV, eY, eZ, bW, s, bX, e0, bY, aI, e1, U, aJ int32
	var bZ, e2, b0, aK, b1, e3, b2, t, e4, V, W, X, Y, Z, e5, e6 int32
	var e7, e8, e9, fa, u, fb, fc, fd int32
	var aL, b3 int64
	h = 0
	b4 = m.G1
	if b4 == 2 {
		goto A
	}
	c = l0
	aM = h
	aN = h
	aO = h
	v = h
	w = h
B:
	cf = m.G1
	if cf == 2 {
		goto C
	}
	x = h
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	C = aM
	D = aN
	g = aO
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	E = C
	F = D
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	G = E
J:
	cB = m.G1
	aZ = 0
	if base.B2i32(cB == aZ)|base.B2i32(x == aZ) != 0 {
		goto K
	}
L:
	ai = G
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(x == 1) != 0 {
		goto P
	}
	p = ai
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	ay = p
	az = F
k:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	P = ay
	B = az
f:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	aB = P
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aC = aB
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	q = B
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	r = aC
	aF = v
aa:
	eT = m.G1
	if eT == 0 {
		goto ab
	}
	T = q
	aG = aF
	aH = w
ac:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(x == 3) != 0 {
		goto ad
	}
	bV = T
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
	bW = r
ag:
	s = bW
g:
	if s != 0 {
		goto ah
	}
	bX = c + 16
ai:
	e0 = m.G1
	if e0 != 0 {
		goto aj
	}
	bY = bX
ak:
	aI = bY
l:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	b2 = c
am:
	t = b2
a:
	e4 = m.G1
	if e4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b9
	aM = ce
	aN = cd
	aO = ca
	v = cb
	w = cc
	goto B
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = Z
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = Y
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	m.StepsLeft = b
	return 0
C:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	x = cl
	goto D
E:
	cn = m.G0
	aP = cn - 16
	m.G0 = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aQ
	D = base.B2i32(aQ&30 != 2)
	g = aP
	goto F
G:
	if D != 0 {
		ay = C
		az = D
		goto k
	}
	aa = 0
	if C&65536 == aa {
		e = aa
		goto m
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if cp&1 == 0 {
		e = aa
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+96)))
	e = base.B2i32(cq != 0)
m:
	aL = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aL == 0 {
		goto ao
	}
	cu = m.G0
	ad = cu - 16
	m.G0 = ad
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	if aW == 0 {
		goto ap
	}
	aY = aW
aq:
	b3 = *(*int64)(unsafe.Add(a, uint32(aY+8)))
	m.G0 = ad + 16
	cx = base.B2i32(aL == b3)
	if aL == b3 {
		P = cx
		B = e
		goto f
	}
ar:
	cy = base.B2i32(e == 0)
	if e == 0 {
		ay = cy
		az = e
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, _consts[34]))
	E = cz
	F = e
	goto H
ao:
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	if aR != 0 {
		P = aR
		B = e
		goto f
	}
	cr = m.G0
	ab = 16
	ac = cr - ab
	m.G0 = ac
	m.StepsLeft = b - 1
	aS = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(aT+ab)))
	aV = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	m.G0 = ac + ab
	ct = base.B2i32(base.B2i32(aV == aU) == 0)
	if base.B2i32(aV == aU) == 0 {
		goto ar
	}
	P = ct
	B = e
	goto f
ap:
	m.StepsLeft = b - 1
	aX = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	cv = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	aY = cw
	goto aq
I:
	if E != 0 {
		ai = E
		goto M
	}
	G = g + 8
	goto J
K:
	y = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	I = G
	a0 = y
	a1 = y
	a2 = y
at:
	cL = m.G1
	if cL == 2 {
		goto au
	}
	a3 = y
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	a9 = y
	K = a0
	ba = a1
	L = a2
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	ag = ba
az:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(a3 == bh) != 0 {
		goto aA
	}
n:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
o:
	db = m.G1
	if db == 1 {
		V = G
		W = F
		X = v
		Y = w
		Z = 0
		goto b
	}
	goto L
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cH
	a0 = cK
	a1 = cI
	a2 = cJ
	goto at
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ah
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	goto o
au:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a3 = cR
	goto av
aw:
	cT = m.G0
	ae = cT - 16
	m.G0 = ae
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	a5 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a5 != 0 {
		J = a5
		goto p
	}
	m.StepsLeft = b - 1
	a6 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	if a8 == a7 {
		J = a7
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	J = cU
p:
	cV = *(*int32)(unsafe.Add(a, uint32(a4+44)))
	a9 = base.B2i32(J != cV)
	K = ae
	ba = J
	L = a4
	goto ax
ay:
	if a9 == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	if bd != 0 {
		af = bd
		goto q
	}
	m.StepsLeft = b - 1
	be = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		af = bf
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	af = cY
q:
	ag = af
	goto az
aD:
	bb = L + 48
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cX + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	goto n
aA:
	ah = 0
	m.StepsLeft = b - 1
	Fn11488(m, ag, L, ah, ah, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	goto n
aB:
	m.G0 = K + 16
	goto o
N:
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
	if dd != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[37]))
	de = *(*int32)(unsafe.Add(a, uint32(aj+184)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	if de == bi {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10101(m, aj, bi)
	a = m.M
	b = m.StepsLeft
r:
	goto O
P:
	j = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	d = c
	bj = j
	ak = j
	bk = j
	al = j
	am = j
aF:
	dr = m.G1
	if dr == 2 {
		goto aG
	}
	an = j
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	ao = bj
	z = bk
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ap = ao
aL:
	dC = m.G1
	bn = 0
	if base.B2i32(dC == bn)|base.B2i32(an == bn) != 0 {
		goto aM
	}
	l = ap
aN:
	dF = m.G1
	if dF == 0 {
		goto aO
	}
	n = ak
	aq = al
aP:
	dJ = m.G1
	if dJ == 0 {
		goto aQ
	}
	O = l
	ar = aq
	as = am
aR:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(an == 1) != 0 {
		goto aS
	}
	br = O
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	bs = n
aV:
	A = bs
h:
	if A != 0 {
		goto aW
	}
	bt = d + 16
aX:
	dQ = m.G1
	if dQ != 0 {
		goto aY
	}
	bu = bt
aZ:
	at = bu
s:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bB = 1
	d2 = m.G1
	if d2 == bB {
		V = ai
		W = F
		X = v
		Y = w
		Z = bB
		goto b
	}
	p = bA
	goto Q
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = dl
	bj = dq
	ak = dm
	bk = dn
	al = do
	am = dp
	goto aF
u:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bz
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = by
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	bA = 0
	goto t
aG:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	an = dx
	goto aH
aI:
	dz = m.G0
	bl = dz - 16
	m.G0 = bl
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = base.B2i32(dA&1 == 0)
	z = bl
	goto aJ
aK:
	if ao == 0 {
		goto a1
	}
a2:
	at = d + 16
	goto s
a3:
	ap = bm
	goto aL
a1:
	bm = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bm != 0 {
		goto a3
	}
	goto a2
aM:
	m.StepsLeft = b - 1
	dD = Fn4348(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bv = ap
		bw = ak
		bx = al
		by = am
		bz = 0
		goto u
	}
	l = dD
	goto aN
aO:
	if l == 0 {
		goto v
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if dG != 0 {
		goto v
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if dH == 0 {
		at = d + 16
		goto s
	}
v:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bo = 0
	n = bo
	aq = base.B2i32(dI&1 == bo)
	goto aP
aQ:
	if aq != 0 {
		A = n
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bp == 0 {
		A = n
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	O = dK
	ar = bp
	as = z + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn9434(m, ar, O, as)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dN = m.G1
	if dN == bq {
		bv = O
		bw = n
		bx = ar
		by = as
		bz = bq
		goto u
	}
	br = dM
	goto aT
aU:
	if br == 0 {
		A = n
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bs = dP
	goto aV
aW:
	bt = A
	goto aX
aY:
	bu = d
	goto aZ
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.G0 = z + 16
	bA = dS
	goto t
R:
	if p != 0 {
		goto a4
	}
	av = 0
a5:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 26 {
		goto c
	}
	if bE&127002 == 53274 {
		goto c
	}
	aw = av | 1610612736
a6:
	d6 = *(*int32)(unsafe.Add(a, _consts[34]))
	if d6 != 0 {
		t = aw
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	d7 = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bF = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if d7 != bF {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f+188)))
	d9 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if d8 != d9 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn10103(m, f, bF)
	a = m.M
	b = m.StepsLeft
w:
	ax = f + 48
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = ea - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bG
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eb == 0 {
		goto a7
	}
a8:
	t = aw
	goto a
a4:
	if p&3 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au&31 != 26 {
		goto i
	}
	if au&127002 == 53274 {
		goto i
	}
	if au&131072 != 0 {
		goto a9
	}
	bC = 1610612736
ba:
	bD = bC
bb:
	av = bD & -1677197313
	goto a5
i:
	d4 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bD = d4
	goto bb
a9:
	bC = 1879048193
	goto ba
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = d5&1677197312 | av
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto a8
S:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 26 {
		goto d
	}
	if aA&127002 == 53274 {
		goto d
	}
	if aA&131072 != 0 {
		goto bc
	}
	bH = 1610612736
bd:
	t = bH
	goto a
d:
	ed = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = ed
	goto a
bc:
	bH = 1879048193
	goto bd
T:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(ef&1 == 0)
	goto U
V:
	if aB == 0 {
		goto be
	}
bf:
	aI = c + 16
	goto l
bg:
	aC = bI
	goto W
be:
	bI = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bI != 0 {
		goto bg
	}
	goto bf
X:
	aD = 0
	ei = m.G1
	if ei == 2 {
		goto bh
	}
	bK = aD
	bL = aD
bi:
	ep = m.G1
	if ep == 2 {
		goto bj
	}
	bM = aD
bk:
	ew = m.G1
	if ew == 0 {
		goto bl
	}
	Q = bK
	R = bL
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	S = Q
bo:
	eB = m.G1
	bP = 0
	if base.B2i32(eB == bP)|base.B2i32(bM == bP) != 0 {
		goto bp
	}
	bQ = S
bq:
	aE = bQ
x:
	eE = m.G1
	if eE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eO = m.G1
	if eO == 1 {
		V = aC
		W = B
		X = v
		Y = w
		Z = 2
		goto b
	}
	q = bS
	goto Y
bh:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bK = en
	bL = eo
	goto bi
bs:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = R
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bS = 0
	goto y
bj:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bM = ev
	goto bk
bl:
	ex = m.G0
	bN = ex - 16
	m.G0 = bN
	ey = *(*int32)(unsafe.Add(a, _consts[43]))
	Q = ey
	R = bN
	goto bm
bn:
	if Q == 0 {
		goto bt
	}
	eA = *(*int32)(unsafe.Add(a, _consts[44]))
	if eA == 0 {
		aE = Q
		goto x
	}
	m.StepsLeft = b - 1
	bO = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bO
	S = bO
	goto bo
bt:
	aE = 28494832
	goto x
bp:
	m.StepsLeft = b - 1
	eC = Fn11198(m, S)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bs
	}
	bQ = eC
	goto bq
br:
	m.G0 = R + 16
	bS = aE
	goto y
Z:
	if q == 0 {
		goto z
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if eQ != 0 {
		goto z
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if eR == 0 {
		aI = c + 16
		goto l
	}
z:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bT = 0
	r = bT
	aF = base.B2i32(eS&1 == bT)
	goto aa
ab:
	if aF != 0 {
		s = r
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bU == 0 {
		s = r
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	T = eU
	aG = bU
	aH = g + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	eW = Fn9434(m, aG, T, aH)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		V = r
		W = T
		X = aG
		Y = aH
		Z = 3
		goto b
	}
	bV = eW
	goto ae
af:
	if bV == 0 {
		s = r
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = eZ
	goto ag
ah:
	bX = s
	goto ai
aj:
	bY = s
	goto ak
al:
	U = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if U != 0 {
		goto bu
	}
	aK = 0
bv:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 26 {
		goto e
	}
	if b1&127002 == 53274 {
		goto e
	}
	t = aK | 1610612736
	goto a
bu:
	if U&3 != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aJ&31 != 26 {
		goto j
	}
	if aJ&127002 == 53274 {
		goto j
	}
	if aJ&131072 != 0 {
		goto bw
	}
	bZ = 1610612736
bx:
	b0 = bZ
by:
	aK = b0 & -1677197313
	goto bv
j:
	e2 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	b0 = e2
	goto by
bw:
	bZ = 1879048193
	goto bx
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b2 = aK | e3&1677197312
	goto am
an:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
}
func Fn9563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bL, bM, bN, bO, bP, d, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, g, L, y, U, N, V, A, B, aT, aU, W, au int32
	var O, b3, b4, b5, b6, b7, b8, b9, k, ca, aV, aW, av, c, cb, aX int32
	var X, cc, cd, ce, cf, cg, aw, ch, ci, cj, h, aY, aZ, ck, cl, cm int32
	var cn, co, cp, cq, a0, cr, a1, Y, ax, a2, cs, a3, a4, ay, Z, ct int32
	var a5, az, cu, a6, cv, cw, aA, cx, cy, cz, cA, a7, a8, C, aB, cB int32
	var a9, cC, aC, ba, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aD, cM, cN int32
	var cO, P, cP, aa, cQ, cR, ab, cS, cT, bb, cU, D, cV, aE, cW, cX int32
	var ac, ad, cY, cZ, c0, i, c1, bc, bd, j, x, aF, be, bf, bg, l int32
	var c2, c3, c4, ae, af, ag, E, F, c5, c6, c7, ah, c8, ai, c9, da int32
	var db, n, G, dc, dd, de, df, dg, bh, aj, dh, di, H, ak, bi, aG int32
	var aH, al, am, Q, dj, dk, dl, aI, dm, an, ao, ap, aq, ar, dn, do int32
	var dp, I, dq, dr, ds, dt, du, J, dv, dw, dx, dy, dz, dA, f, bj int32
	var aJ, bk, bl, bm, dB, dC, dD, dE, dF, dG, dH, bn, dI, dJ, dK, bo int32
	var bp, bq, dL, aK, br, aL, dM, bs, bt, as, R, aM, bu, dN, dO, dP int32
	var aN, dQ, bv, dR, dS, dT, bw, bx, dU, aO, by, dV, dW, dX, bz, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, K, d6, d7, d8, d9, ea, eb, ec, ed int32
	var bA, at, ee, ef, eg, eh, ei, ej, ek, el, bB, em, en, S, T, eo int32
	var ep, eq, er, es, et, eu, aP, ev, bC, ew, bD, bE, ex, ey, bF, ez int32
	var aQ, eA, eB, aR, eC, eD, bG, eE, eF, bH, bI, bJ, eG, eH, eI, eJ int32
	var eK, eL, bK, eM, eN, eO, eP, aS, eQ, o, p, q, r, s, t, u int32
	var v, w, eR, eS, eT, eU, eV, eW, e, eX, eY, eZ int32
	_ = eD
	z = 0
	bL = m.G1
	if bL == 2 {
		goto j
	}
	g = l0
	L = l1
	y = l2
	U = l3
	N = l4
	V = l5
	A = l6
	B = l7
	aT = z
	aU = z
	W = z
	au = z
	O = z
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	k = z
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	av = aT
	c = aU
o:
	cb = m.G1
	aX = 0
	if base.B2i32(cb == aX)|base.B2i32(k == aX) != 0 {
		goto p
	}
	aa = au
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	ab = av
s:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	D = ab
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	ac = N
	ad = W
w:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	i = A
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
	bd = ac
	j = B
	x = O
A:
	aF = L
	be = bd
	bf = D
	bg = ad
	l = aa
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	af = aF
	ag = be
	E = bf
	F = bg
D:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	ah = af
F:
	c8 = m.G1
	if c8 != 0 {
		goto G
	}
	ai = base.B2i32(ah != 2)
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	n = ah
	G = ai
J:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	aH = G
	al = E
	am = F
	Q = l
N:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 5) != 0 {
		goto O
	}
	aI = aH
P:
	dm = m.G1
	if dm == 0 {
		aF = n
		be = aI
		bf = al
		bg = am
		l = Q
		goto B
	}
	an = n
	ao = aI
	ap = al
	aq = am
	ar = Q
Q:
	dn = m.G1
	if dn == 0 {
		goto R
	}
S:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 6) != 0 {
		goto T
	}
U:
	ea = m.G1
	if ea == 0 {
		goto V
	}
	at = an
W:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(k == 7) != 0 {
		goto X
	}
Y:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(k == 8) != 0 {
		goto Z
	}
aa:
	aS = g
f:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 52
	bP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bQ
	L = b2
	y = bR
	U = bS
	N = bT
	V = bU
	A = bV
	B = bW
	aT = bX
	aU = bY
	W = bZ
	au = b0
	O = b1
	goto k
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = w
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 52
	m.StepsLeft = b
	return 0
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	k = b9
	goto m
n:
	aV = m.G0
	aW = aV - 16
	m.G0 = aW
	av = aV
	c = aW
	goto o
p:
	X = 0
	cc = m.G1
	if cc == 2 {
		goto ac
	}
	h = g
	aY = X
	aZ = X
ad:
	ck = m.G1
	if ck == 2 {
		goto ae
	}
	a0 = X
af:
	cr = m.G1
	if cr == 0 {
		goto ag
	}
	Y = aY
	ax = aZ
	a2 = X
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	ay = Y
	Z = ax
aj:
	ct = m.G1
	if Z != 0 {
		goto ak
	}
	a5 = 1
al:
	az = 0
	cu = m.G1
	if base.B2i32(cu == az)|base.B2i32(a0 == az) != 0 {
		goto am
	}
	a6 = az
an:
	if a6 != 0 {
		goto ao
	}
	aA = ay
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	a7 = aA
	a8 = Z
ar:
	C = a7
	aB = a8
as:
	cB = m.G1
	if cB == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cP = m.G1
	if cP == 1 {
		o = L
		p = N
		q = A
		r = B
		s = av
		t = W
		u = au
		v = O
		w = 0
		goto a
	}
	aa = P
	goto q
ac:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	h = ch
	aY = ci
	aZ = cj
	goto ad
au:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = h
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Z
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	P = 0
	goto b
ae:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	a0 = cq
	goto af
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = a1
	ax = -17
	a2 = base.B2i32(uint32(a1&532676608) < 12582912)
	goto ah
ai:
	if a2 != 0 {
		C = Y
		aB = ax
		goto as
	}
	a3 = 127
	a4 = int32(uint32(Y)>>22) & a3
	ay = a4
	Z = base.B2i32(a4 != a3)
	goto aj
ak:
	a5 = ct
	goto al
am:
	a6 = a5
	goto an
ao:
	m.StepsLeft = b - 1
	cv = Fn4608(m, h)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto au
	}
	aA = cv
	goto ap
aq:
	m.StepsLeft = b - 1
	cy = Fn4615(m, aA)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = cA
	a8 = -16 - cz
	goto ar
at:
	if C&8192 == 0 {
		goto av
	}
	if C&1073745920 != 0 {
		goto aw
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+20)))
	P = cF
	goto b
av:
	if h == 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	if C&31 != 26 {
		goto c
	}
	if C&118810 == 53274 {
		goto c
	}
	if C&131072 != 0 {
		goto ax
	}
	a9 = 1610612736
ay:
	aC = a9
az:
	ba = 66584576
	if aC&ba != ba {
		goto aA
	}
	m.StepsLeft = b - 1
	cD = Fn5644(m, h)
	a = m.M
	b = m.StepsLeft
	P = cD + aB
	goto b
c:
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aC = cC
	goto az
ax:
	a9 = 1879048193
	goto ay
aA:
	P = aB + (int32(uint32(aC)>>17)&508 + 12)
	goto b
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	P = cE
	goto b
r:
	cR = *(*int32)(unsafe.Add(a, _consts[103]))
	ab = cR
	goto s
t:
	m.StepsLeft = b - 1
	cT = Fn7638(m, ab)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cU = m.G1
	if cU == bb {
		o = L
		p = N
		q = A
		r = B
		s = ab
		t = W
		u = aa
		v = O
		w = bb
		goto a
	}
	D = cT
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(D+aE))) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	cX = *(*int32)(unsafe.Add(a, uint32(N+aE)))
	ac = cX
	ad = cW
	goto w
x:
	m.StepsLeft = b - 1
	cZ = Fn10531(m, ac, ad, A, B)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		o = L
		p = ac
		q = A
		r = B
		s = D
		t = ad
		u = aa
		v = O
		w = 2
		goto a
	}
	i = cZ
	goto y
z:
	if i != 0 {
		bc = D + 20
		*(*int32)(unsafe.Add(a, uint32(bc))) = i
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
		bd = bc
		j = g + 16
		x = y + U
		goto A
	}
	aS = 2
	goto f
C:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3&32 != 0 {
		goto aB
	}
	ae = j
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF + ae
	af = c + 8
	ag = c + 4
	E = ae
	F = ae + l
	goto D
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = c4
	goto aC
E:
	m.StepsLeft = b - 1
	c6 = Fn10510(m, i, af, x, ag, F, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		o = af
		p = ag
		q = i
		r = j
		s = E
		t = F
		u = l
		v = x
		w = 3
		goto a
	}
	ah = c6
	goto F
G:
	ai = ag
	goto H
I:
	if ai != 0 {
		an = ah
		ao = ai
		ap = E
		aq = F
		ar = l
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = db - E
	G = da
	goto J
K:
	m.StepsLeft = b - 1
	Fn9565(m, g, n)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		o = n
		p = G
		q = i
		r = j
		s = E
		t = F
		u = l
		v = x
		w = 4
		goto a
	}
	goto L
M:
	df = base.B2i32(y == G)
	if y == G {
		H = l
		ak = df
		goto d
	}
	dg = base.B2i32(n == 0)
	if n == 0 {
		H = l
		ak = dg
		goto d
	}
	bh = G - y
	aj = U - bh
	dh = base.I32_div_u_s(int32(2147483647), n)
	if uint32(dh) <= uint32(aj) {
		H = l
		ak = aj
		goto d
	}
	di = base.I32_div_u_s(n*aj, bh)
	H = di
	ak = aj
d:
	bi = 2
	if uint32(H) <= uint32(bi) {
		goto aD
	}
	aG = H
aE:
	aH = aG
	al = H
	am = ak
	Q = l + aG
	goto N
aD:
	aG = bi
	goto aE
O:
	m.StepsLeft = b - 1
	dk = Fn9527(m, g, Q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		o = n
		p = aH
		q = i
		r = j
		s = al
		t = am
		u = Q
		v = x
		w = 5
		goto a
	}
	aI = dk
	goto P
R:
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(do+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	goto S
T:
	I = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	f = i
	bj = I
	aJ = I
	bk = I
	bl = I
	bm = I
aG:
	dB = m.G1
	if dB == 2 {
		goto aH
	}
	bn = I
aI:
	dI = m.G1
	if dI == 0 {
		goto aJ
	}
	aK = bj
	br = aJ
	aL = bm
aK:
	dM = m.G1
	if dM == 0 {
		goto aL
	}
	bs = aK
	bt = br
	as = bl
aM:
	R = bs
	aM = bt
	bu = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto aO
	}
	aN = bu
aP:
	dQ = m.G1
	bv = 0
	if base.B2i32(dQ == bv)|base.B2i32(bn == bv) != 0 {
		goto aQ
	}
aR:
	dS = m.G1
	if dS == 0 {
		goto aS
	}
g:
	dW = m.G1
	if dW == 0 {
		goto aT
	}
h:
	d9 = m.G1
	if d9 == 1 {
		o = an
		p = ao
		q = i
		r = j
		s = ap
		t = aq
		u = ar
		v = x
		w = 6
		goto a
	}
	goto U
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 24
	du = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = dv
	bj = dA
	aJ = dw
	bk = dx
	bl = dy
	bm = dz
	goto aG
aU:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aL
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	goto h
aH:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bn = dH
	goto aI
aJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if dJ != 0 {
		goto aV
	}
	bp = aJ
aW:
	bq = f + 60
	dL = *(*int32)(unsafe.Add(a, uint32(bq)))
	aK = base.B2i32(dL <= 0)
	br = bp
	aL = bq
	goto aK
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5847(m, dK, bo)
	a = m.M
	b = m.StepsLeft
	bp = bo
	goto aW
aL:
	if aK != 0 {
		goto g
	}
	bs = 16
	bt = 0
	as = f + 48
	goto aM
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+R-16)))
	aN = dP
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10509(m, aN)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aU
	}
	goto aR
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(as)))
	bw = dT + R
	bx = *(*int32)(unsafe.Add(a, uint32(bw-12)))
	dU = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	Fn5847(m, bx, dU-bx)
	a = m.M
	b = m.StepsLeft
	aO = aM + 1
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	dV = base.B2i32(aO < by)
	if aO < by {
		R = R + 24
		aM = aO
		bu = dV
		goto aN
	}
	goto g
aT:
	dX = *(*int32)(unsafe.Add(a, uint32(f+44)))
	bz = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b - 1
	Fn5847(m, bz, dX-bz)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(f+48)))
	dZ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	m.StepsLeft = b - 1
	Fn5847(m, dY, dZ*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, f, 108)
	a = m.M
	b = m.StepsLeft
	goto h
V:
	if an != 4 {
		goto aX
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ec&32 != 0 {
		goto aY
	}
	bA = j
aZ:
	at = eb - bA
	goto W
aX:
	aS = 2
	goto f
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = ed
	goto aZ
X:
	m.StepsLeft = b - 1
	Fn9565(m, g, at)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = at
		p = ao
		q = i
		r = j
		s = ap
		t = aq
		u = ar
		v = x
		w = 7
		goto a
	}
	goto Y
Z:
	eh = m.G1
	if eh == 2 {
		goto a0
	}
	S = g
	T = V
a1:
	eo = m.G1
	if eo == 2 {
		goto a2
	}
	aP = 0
a3:
	ev = m.G1
	if T != 0 {
		goto a4
	}
	bC = 1
a5:
	if bC != 0 {
		goto a6
	}
	aQ = S
a7:
	eA = m.G1
	if eA == 0 {
		goto a8
	}
	aR = T
a9:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aP == 1) != 0 {
		goto ba
	}
bb:
	eF = m.G1
	if eF == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eP = m.G1
	if eP == 1 {
		o = at
		p = ao
		q = i
		r = j
		s = ap
		t = aq
		u = ar
		v = x
		w = 8
		goto a
	}
	goto aa
a0:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	en = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	S = em
	T = en
	goto a1
i:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bJ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	goto e
a2:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aP = eu
	goto a3
a4:
	bC = ev
	goto a5
a6:
	ew = m.G1
	bD = 0
	if base.B2i32(ew == bD)|base.B2i32(aP == bD) != 0 {
		goto bc
	}
	bF = S
bd:
	ez = m.G1
	if ez == 0 {
		goto e
	}
	aQ = bF
	goto a7
bc:
	bE = 0
	m.StepsLeft = b - 1
	ex = Fn4640(m, S, bE)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bH = S
		bI = T
		bJ = bE
		goto i
	}
	bF = ex
	goto bd
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(T+68)))
	aR = eB & 16777215
	goto a9
ba:
	m.StepsLeft = b - 1
	eD = Fn4640(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eE = m.G1
	if eE == bG {
		bH = aQ
		bI = aR
		bJ = bG
		goto i
	}
	goto bb
ab:
	m.G0 = c + 16
	m.StepsLeft = b
	return aS
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ct, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, i, c, Y, a9, K, ba, L, N, O, P, cI, cJ, cK, cL, cM int32
	var cN, cO, g, cP, cQ, Q, j, cR, bb, cS, bc, aF, cT, cU, cV, cW int32
	var cX, aG, cY, cZ, c0, k, aH, bd, c1, c2, c3, c4, c5, c6, c7, aI int32
	var c8, be, aJ, C, c9, da, db, bf, bg, dc, bh, dd, de, aK, df, aL int32
	var dg, dh, bi, di, bj, Z, dj, bk, bl, dk, dl, dm, dn, do, dp, aM int32
	var dq, dr, ds, bm, dt, aN, du, aO, bn, bo, dv, aa, bp, dw, bq, ab int32
	var aP, R, S, l, n, dx, br, bs, ac, ad, dy, bt, dz, dA, bu, dB int32
	var bv, ae, dC, bw, bx, dD, dE, aQ, by, dF, bz, bA, bB, aR, dG, aS int32
	var aT, dH, bC, af, aU, dI, aV, dJ, dK, dL, dM, dN, D, dO, dP, dQ int32
	var dR, dS, dT, aW, ag, ah, ai, bD, bE, dU, dV, dW, dX, dY, dZ, d0 int32
	var aX, d1, d2, aY, bF, d3, d4, d5, aj, ak, aZ, d6, bG, bH, d7, d8 int32
	var o, d9, ea, bI, al, am, a0, eb, bJ, bK, bL, ec, bM, bN, bO, bP int32
	var ed, bQ, ee, ef, bR, bS, bT, bU, eg, eh, ei, ej, ek, el, E, em int32
	var en, eo, bV, ep, d, eq, er, bW, bX, an, F, A, B, es, et, bY int32
	var bZ, ao, b0, b1, eu, ev, ew, b2, ap, ex, b3, b4, ey, ez, a1, eA int32
	var b5, T, eB, aq, b6, b7, eC, eD, ar, eE, eF, eG, U, eH, b8, eI int32
	var a2, eJ, eK, eL, b9, eM, V, W, as, at, G, au, av, aw, ax, eN int32
	var a3, eO, eP, eQ, eR, eS, H, eT, eU, eV, eW, eX, eY, a4, ay, az int32
	var aA, ca, cb, eZ, e0, e1, e2, e3, e4, e5, a5, e6, e7, a6, cc, e8 int32
	var e9, fa, aB, aC, a7, fb, cd, ce, fc, fd, p, fe, ff, cf, aD, aE int32
	var a8, fg, cg, ch, ci, fh, cj, ck, cl, cm, fi, cn, fj, fk, co, cp int32
	var cq, cr, fl, fm, fn, fo, fp, fq, I, fr, fs, ft, cs, fu, X, fv int32
	var fw, fx, J, fy, fz, q, r, s, t, u, v, w, x, y, z, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	h = 0
	ct = m.G1
	if ct == 2 {
		goto p
	}
	i = l0
	c = l1
	Y = l2
	a9 = h
	K = h
	ba = h
	L = h
	N = h
	O = h
	P = h
q:
	cI = m.G1
	if cI == 2 {
		goto r
	}
	g = h
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	Q = a9
	j = ba
u:
	cR = m.G1
	if Q != 0 {
		goto v
	}
	bb = 1
w:
	if bb != 0 {
		goto x
	}
	bo = Q
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	ab = bo
	aP = K
	R = L
	S = N
	l = O
	n = P
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	ac = ab
	ad = aP
C:
	dy = m.G1
	if ad != 0 {
		goto D
	}
	bt = 1
E:
	if bt != 0 {
		goto F
	}
	ae = ac
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	bz = ae
	bA = ad
I:
	bB = bz
	aR = bA
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	af = bB
	aU = aR
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	d = i
N:
	eq = m.G1
	if eq == 0 {
		goto O
	}
	an = af
	F = aU
	A = j
	B = S
P:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto Q
	}
	if B != 0 {
		T = R
		goto R
	}
	bY = 127
	bZ = int32(uint32(A)>>22) & bY
	ao = bZ
	b0 = base.B2i32(bZ != bY)
S:
	if b0 != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	ap = ao
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ap
Y:
	T = b5
R:
	eB = m.G1
	if eB == 0 {
		goto Z
	}
	ar = an
aa:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	U = c
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	a2 = A
ae:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	b9 = U
ag:
	eM = m.G1
	if eM == 0 {
		J = d
		goto b
	}
	V = d
	W = b9
	as = ar
	at = F
	G = a2
	au = T
	av = B
	aw = l
	ax = n
f:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	X = V
ai:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
ak:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	J = X
b:
	fy = m.G1
	if fy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = cy
	c = cH
	Y = cz
	a9 = cA
	K = cB
	ba = cC
	L = cD
	N = cE
	O = cF
	P = cG
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = z
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 40
	m.StepsLeft = b
	return 0
r:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	g = cO
	goto s
t:
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = base.B2i32(Y == 0)
	j = cQ
	goto u
v:
	bb = cR
	goto w
x:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(g == bc) != 0 {
		goto ao
	}
	aN = Q
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	bn = aN
ar:
	bo = bn
	goto y
ao:
	aF = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	k = c
	aH = 174
	bd = aF
at:
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	aI = aF
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	aJ = aF
	C = bd
ax:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto ay
	}
	if aJ != 0 {
		Z = C
		goto c
	}
	if k&3 != 0 {
		Z = C
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = base.B2i32(db&30 != 2)
az:
	if bf != 0 {
		goto aA
	}
	bg = 1
aB:
	if bg != 0 {
		goto aC
	}
	aL = k
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aI == 1) != 0 {
		goto aE
	}
	bj = C
aF:
	Z = bj
c:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		q = i
		r = c
		s = Q
		t = K
		u = j
		v = L
		w = N
		x = O
		y = P
		z = 0
		goto a
	}
	aN = bm
	goto ap
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aG)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	k = cY
	aH = cZ
	bd = c0
	goto at
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bl
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = C
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bm = 0
	goto g
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aI = c7
	goto av
aw:
	be = 0
	aJ = base.B2i32(k == be)
	C = be
	goto ax
ay:
	bf = aJ
	goto az
aA:
	bg = c9
	goto aB
aC:
	dc = m.G1
	bh = 0
	if base.B2i32(dc == bh)|base.B2i32(aI == bh) != 0 {
		goto aH
	}
	aK = k
aI:
	df = m.G1
	if df|aK == 0 {
		Z = C
		goto c
	}
	aL = aK
	goto aD
aH:
	m.StepsLeft = b - 1
	dd = Fn10680(m, k)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bk = k
		bl = 0
		goto h
	}
	aK = dd
	goto aI
aE:
	m.StepsLeft = b - 1
	dh = Fn10725(m, aL, aH)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		bk = aL
		bl = bi
		goto h
	}
	bj = dh
	goto aF
aG:
	bm = Z
	goto g
aq:
	aO = aN & -3
	if aO != 0 {
		V = i
		W = c
		as = aO
		at = K
		G = j
		au = L
		av = N
		aw = O
		ax = P
		goto f
	}
	bn = aO
	goto ar
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&8192 != 0 {
		V = i
		W = c
		as = aa
		at = K
		G = j
		au = L
		av = N
		aw = O
		ax = P
		goto f
	}
	bp = c + 12
	dw = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	ab = aa
	aP = bq
	R = bq
	S = bp
	l = dw
	n = base.B2i32(uint32(aa&532676608) < 12582912)
	goto A
B:
	if n != 0 {
		bB = ab
		aR = aP
		goto J
	}
	br = 127
	bs = int32(uint32(ab)>>22) & br
	ac = bs
	ad = base.B2i32(bs != br)
	goto C
D:
	bt = dy
	goto E
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 1) != 0 {
		goto aJ
	}
	bv = ac
aK:
	ae = bv
	goto G
aJ:
	m.StepsLeft = b - 1
	dA = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dB = m.G1
	if dB == bu {
		q = i
		r = c
		s = ac
		t = ad
		u = j
		v = R
		w = S
		x = l
		y = n
		z = bu
		goto a
	}
	bv = dA
	goto aK
H:
	bw = 0
	if ae < bw {
		aQ = bw
		goto i
	}
	bx = ae & 16777215
	dD = *(*int32)(unsafe.Add(a, _consts[52]))
	if dD <= bx {
		aQ = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bx<<4)+uint32(_consts[54])))
	aQ = dE
i:
	by = aQ + 12
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = by
	bA = dF
	goto I
K:
	aS = aR + l + 16
	aT = 24
	dH = base.B2i32(uint32(aT) < uint32(aS))
	if uint32(aT) < uint32(aS) {
		goto aL
	}
	bC = aT
aM:
	af = bC
	aU = dH
	goto L
aL:
	bC = aS
	goto aM
M:
	aV = 0
	dJ = m.G1
	if dJ == 2 {
		goto aN
	}
	aW = i
	ag = j
	ah = 5
	ai = af
	bD = aV
	bE = aV
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aX = aV
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	aj = aW
	ak = bD
	aZ = bE
aS:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(aX == bG) != 0 {
		goto aT
	}
	o = aj
aU:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if o&3 != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al&31 != 26 {
		goto d
	}
	if al&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al & -131078
	bK = al
	bL = bI
aW:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	bM = bK
	bN = bL
	bO = base.B2i32(ec&64 == 0)
aX:
	if bO != 0 {
		goto aY
	}
	bP = 1
aZ:
	if bP != 0 {
		goto a0
	}
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ep = m.G1
	if ep == 1 {
		q = i
		r = c
		s = af
		t = aU
		u = j
		v = R
		w = S
		x = l
		y = n
		z = 2
		goto a
	}
	d = bV
	goto N
aN:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aW = dO
	ag = dT
	ah = dP
	ai = dQ
	bD = dR
	bE = dS
	goto aO
k:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bV = 0
	goto j
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aX = d0
	goto aQ
aR:
	d2 = m.G0
	aY = d2 - 16
	m.G0 = aY
	bF = 12
	d3 = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+bF)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+328)))
	aj = d5
	ak = aY
	aZ = aY + bF
	goto aS
aT:
	bH = 1
	m.StepsLeft = b - 1
	d7 = Fn5646(m, aj, ag, ah, bH, ai, aZ)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bH {
		bR = aj
		bS = ah
		bT = ai
		bU = 0
		goto k
	}
	o = d7
	goto aU
aV:
	bM = ah
	bN = ai
	bO = ag
	goto aX
d:
	am = int32(uint32(bI-12) >> 2)
	a0 = 127
	eb = base.B2i32(uint32(am) < uint32(a0))
	if uint32(am) < uint32(a0) {
		goto a3
	}
	bJ = a0
a4:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bJ<<19 | 1610612736
	bK = eb
	bL = am
	goto aW
a3:
	bJ = am
	goto a4
aY:
	bP = d9
	goto aZ
a0:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aX == 1) != 0 {
		goto a5
	}
a6:
	goto a1
a5:
	m.StepsLeft = b - 1
	Fn5647(m, o)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ee = m.G1
	if ee == bQ {
		bR = o
		bS = bM
		bT = bN
		bU = bQ
		goto k
	}
	goto a6
a2:
	m.G0 = ak + 16
	bV = o
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bW & 532676608
	an = er
	F = bX
	A = bW
	B = base.B2i32(uint32(bX) < 12582912)
	goto P
Q:
	ao = R
	b0 = B
	goto S
T:
	b1 = es
	goto U
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	b2 = ao
a8:
	ap = b2
	goto W
a7:
	m.StepsLeft = b - 1
	ev = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		q = d
		r = c
		s = an
		t = F
		u = A
		v = ao
		w = B
		x = l
		y = n
		z = 3
		goto a
	}
	b2 = ev
	goto a8
X:
	b3 = 0
	if ap < b3 {
		a1 = b3
		goto l
	}
	b4 = ap & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[52]))
	if ey <= b4 {
		a1 = 0
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[54])))
	a1 = ez
l:
	eA = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	b5 = eA
	goto Y
Z:
	aq = an + T
	if aq == 0 {
		goto m
	}
	if aq == 0 {
		goto m
	}
	b6 = 16
	base.MemoryCopy(m, d+b6, c+b6, aq)
m:
	b7 = 12
	eC = *(*int32)(unsafe.Add(a, uint32(c+b7)))
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = eC
	if F == 532676608 {
		ar = aq
		goto aa
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eD | A&535822336
	J = d
	goto b
ab:
	m.StepsLeft = b - 1
	eF = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = d
		r = c
		s = ar
		t = F
		u = A
		v = T
		w = B
		x = l
		y = n
		z = 4
		goto a
	}
	U = eF
	goto ac
ad:
	b8 = A & 3145728
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 | eI
	if U == 0 {
		J = d
		goto b
	}
	a2 = b8
	goto ae
af:
	m.StepsLeft = b - 1
	eK = Fn4640(m, d, U)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		q = d
		r = U
		s = ar
		t = F
		u = a2
		v = T
		w = B
		x = l
		y = n
		z = 5
		goto a
	}
	b9 = eK
	goto ag
ah:
	a3 = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	a4 = V
	ay = G
	az = 8197
	aA = 24
	ca = a3
	cb = a3
ba:
	eZ = m.G1
	if eZ == 2 {
		goto bb
	}
	a5 = a3
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aB = a4
	aC = ca
	a7 = cb
be:
	fb = m.G1
	cd = 0
	if base.B2i32(fb == cd)|base.B2i32(a5 == cd) != 0 {
		goto bf
	}
	p = aB
bg:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if p&3 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&31 != 26 {
		goto e
	}
	if aD&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD & -131078
	ch = aD
	ci = cf
bi:
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	cj = ch
	ck = ci
	cl = base.B2i32(fh&64 == 0)
bj:
	if cl != 0 {
		goto bk
	}
	cm = 1
bl:
	if cm != 0 {
		goto bm
	}
bn:
	fk = m.G1
	if fk == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fu = m.G1
	if fu == 1 {
		q = V
		r = W
		s = as
		t = at
		u = G
		v = au
		w = av
		x = aw
		y = ax
		z = 6
		goto a
	}
	X = cs
	goto ai
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 24
	eS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = eT
	ay = eY
	az = eU
	aA = eV
	ca = eW
	cb = eX
	goto ba
o:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cr
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	cs = 0
	goto n
bb:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	a5 = e5
	goto bc
bd:
	e7 = m.G0
	a6 = e7 - 16
	m.G0 = a6
	cc = 12
	e8 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+cc)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+328)))
	aB = fa
	aC = a6
	a7 = a6 + cc
	goto be
bf:
	ce = 1
	m.StepsLeft = b - 1
	fc = Fn5646(m, aB, ay, az, ce, aA, a7)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ce {
		co = aB
		cp = az
		cq = aA
		cr = 0
		goto o
	}
	p = fc
	goto bg
bh:
	cj = az
	ck = aA
	cl = ay
	goto bj
e:
	aE = int32(uint32(cf-12) >> 2)
	a8 = 127
	fg = base.B2i32(uint32(aE) < uint32(a8))
	if uint32(aE) < uint32(a8) {
		goto bp
	}
	cg = a8
bq:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cg<<19 | 1610612736
	ch = fg
	ci = aE
	goto bi
bp:
	cg = aE
	goto bq
bk:
	cm = fe
	goto bl
bm:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a5 == 1) != 0 {
		goto br
	}
bs:
	goto bn
br:
	m.StepsLeft = b - 1
	Fn5647(m, p)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fj = m.G1
	if fj == cn {
		co = p
		cp = cj
		cq = ck
		cr = cn
		goto o
	}
	goto bs
bo:
	m.G0 = aC + 16
	cs = p
	goto n
aj:
	*(*int64)(unsafe.Add(a, uint32(X+16))) = 0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9599(m, G, W, X)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		q = X
		r = W
		s = as
		t = at
		u = G
		v = au
		w = av
		x = aw
		y = ax
		z = 7
		goto a
	}
	goto am
an:
	if Y != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b
	return J
bt:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = fz | 16384
	goto bu
}
func Fn9658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, e int32
	var c, aJ, al, B, aK, C, o, bQ, bR, bS, bT, bU, bV, bW, h, bX int32
	var aL, am, an, f, bY, aM, D, bZ, b0, b1, b2, b3, E, b4, b5, b6 int32
	var b7, b8, d, aN, aO, ao, ap, b9, ca, cb, cc, cd, ce, cf, I, cg int32
	var aP, J, K, ch, aQ, ci, aR, cj, ck, i, cl, L, aq, N, O, cm int32
	var aS, aT, P, Q, cn, aU, co, cp, aV, cq, aW, ar, cr, cs, aX, ct int32
	var aY, aZ, as, at, cu, cv, cw, cx, a0, p, cy, a1, au, av, aw, ax int32
	var ay, cz, cA, cB, cC, cD, cE, F, cF, cG, cH, cI, cJ, a2, R, S int32
	var cK, a3, a4, T, U, cL, a5, cM, cN, a6, cO, a7, V, cP, a8, a9 int32
	var ba, cQ, cR, az, cS, cT, cU, bb, W, X, Y, cV, cW, cX, aA, cY int32
	var cZ, bc, bd, j, y, be, c0, bf, Z, aa, c1, q, c2, bg, bh, bi int32
	var bj, c3, bk, c4, ab, ac, aB, aC, c5, bl, c6, c7, bm, c8, G, aD int32
	var H, aE, c9, aF, bn, bo, bp, da, bq, db, ad, ae, aG, aH, dc, br int32
	var dd, de, bs, df, bt, bu, bv, bw, k, z, A, af, ag, dg, bx, dh int32
	var by, bz, bA, di, ah, ai, aj, ak, dj, bB, dk, dl, dm, bC, aI, dn int32
	var do, dp, dq, dr, r, s, t, u, v, w, x, ds, dt, du, dv, dw int32
	var dx, l, dy, dz, dA int32
	_ = do
	n = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	e = l0
	c = l1
	aJ = n
	al = n
	B = n
	aK = n
	C = n
	o = n
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	h = n
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	an = aJ
	f = aK
m:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(h == aM) != 0 {
		goto n
	}
o:
	cJ = m.G1
	if cJ == 0 {
		goto p
	}
	R = an
	S = al
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	T = R
	U = S
s:
	cL = m.G1
	if U != 0 {
		goto t
	}
	a5 = 1
u:
	if a5 != 0 {
		goto v
	}
	V = T
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	W = V
	X = U
	Y = B
y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	aA = W
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	bd = X
C:
	j = aA
	y = bd
	be = Y
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	Z = be
	aa = C
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	q = aa
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	ab = c
	ac = j
	aB = y
	aC = Z
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bm = ab
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	G = bm
	aD = ac
	H = aB
	aE = aC
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	ad = G
	ae = aD
	aG = H
	aH = aE
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bs = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	k = bs
	z = ae
	A = aG
	af = aH
	ag = q
c:
	dg = m.G1
	if dg == 0 {
		goto T
	}
	ah = A
	ai = af
	aj = ag
	ak = o
U:
	dj = m.G1
	bB = 0
	if ak&base.B2i32(dj == bB) == bB {
		goto V
	}
	aI = ah
W:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	dq = m.G1
	if dq == 0 {
		goto Z
	}
d:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 32
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bI
	c = bP
	aJ = bJ
	al = bK
	B = bL
	aK = bM
	C = bN
	o = bO
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = x
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 32
	m.StepsLeft = b
	return 0
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	h = bW
	goto k
l:
	aL = m.G0
	am = aL - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	an = aL
	f = am
	goto m
n:
	D = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	d = e
	aN = D
	aO = D
	ao = D
	ap = D
ac:
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	I = D
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	J = aN
	K = aO
ag:
	ch = m.G1
	if K != 0 {
		goto ah
	}
	aQ = 1
ai:
	if aQ == 0 {
		p = J
		goto b
	}
	ci = m.G1
	aR = 0
	if base.B2i32(ci == aR)|base.B2i32(I == aR) != 0 {
		goto aj
	}
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	L = J
	aq = K
	N = ao
	O = ap
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	P = L
	Q = aq
ao:
	cn = m.G1
	if Q != 0 {
		goto ap
	}
	aU = 1
aq:
	if aU != 0 {
		goto ar
	}
	ar = P
as:
	cr = m.G1
	if cr == 0 {
		goto at
	}
	aY = ar
	aZ = Q
au:
	as = aY
	at = aZ
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	a0 = as
az:
	p = a0
b:
	cy = m.G1
	a1 = 3145728
	if base.B2i32(cy == 0)&base.B2i32(p&a1 == a1) != 0 {
		goto aA
	}
f:
	cI = m.G1
	if cI == 1 {
		r = c
		s = an
		t = al
		u = B
		v = C
		w = o
		x = 0
		goto a
	}
	goto o
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = b4
	aN = b8
	aO = b5
	ao = b6
	ap = b7
	goto ac
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ay
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ax
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	I = cf
	goto ae
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aP
	K = base.B2i32(aP&1074288640 == 0)
	goto ag
ah:
	aQ = ch
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9530(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		au = J
		av = K
		aw = ao
		ax = ap
		ay = 0
		goto e
	}
	goto ak
al:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&8192 == 0 {
		p = i
		goto b
	}
	if d == 0 {
		p = i
		goto b
	}
	if d&3 != 0 {
		p = i
		goto b
	}
	if i&1073745920 == 0 {
		p = i
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	L = i
	aq = 1
	N = cl
	O = base.B2i32(uint32(i&532676608) < 12582912)
	goto am
an:
	if O != 0 {
		as = L
		at = aq
		goto av
	}
	aS = 127
	aT = int32(uint32(L)>>22) & aS
	P = aT
	Q = base.B2i32(aT != aS)
	goto ao
ap:
	aU = cn
	goto aq
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aW = P
aC:
	ar = aW
	goto as
aB:
	m.StepsLeft = b - 1
	cp = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cq = m.G1
	if cq == aV {
		au = P
		av = Q
		aw = N
		ax = O
		ay = aV
		goto e
	}
	aW = cp
	goto aC
at:
	m.StepsLeft = b - 1
	cs = Fn4615(m, ar)
	a = m.M
	b = m.StepsLeft
	aX = cs + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ct
	goto au
aw:
	m.StepsLeft = b - 1
	Fn9514(m, d, N, 0, at)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		au = as
		av = at
		aw = N
		ax = O
		ay = 2
		goto e
	}
	goto ax
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cx
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = p & -3145729
	goto f
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	R = a2 & 3145728
	S = a2
	goto q
r:
	if R != 0 {
		j = R
		y = S
		be = B
		goto D
	}
	a3 = 127
	a4 = int32(uint32(S)>>22) & a3
	T = a4
	U = base.B2i32(a4 != a3)
	goto s
t:
	a5 = cL
	goto u
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto aD
	}
	a7 = T
aE:
	V = a7
	goto w
aD:
	m.StepsLeft = b - 1
	cN = Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cO = m.G1
	if cO == a6 {
		r = c
		s = T
		t = U
		u = B
		v = C
		w = o
		x = a6
		goto a
	}
	a7 = cN
	goto aE
x:
	a8 = c + 16
	a9 = 0
	if V < a9 {
		az = a9
		goto g
	}
	ba = V & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if cQ <= ba {
		az = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[54])))
	az = cR
g:
	cS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cT&32 != 0 {
		goto aF
	}
	bb = a8
aG:
	W = az
	X = bb
	Y = cS
	goto y
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = cU
	goto aG
z:
	m.StepsLeft = b - 1
	cW = Fn9543(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = c
		s = W
		t = X
		u = Y
		v = C
		w = o
		x = 2
		goto a
	}
	aA = cW
	goto A
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = aA | cZ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = bc
	goto C
E:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bf
	aa = base.B2i32(12582911 < uint32(bf&532676608))
	goto F
G:
	if aa != 0 {
		k = c
		z = j
		A = y
		af = Z
		ag = aa
		goto c
	}
	q = base.B2i32(j == 2097152)
	goto H
I:
	if q != 0 {
		G = c
		aD = j
		H = y
		aE = Z
		goto N
	}
	bg = base.B2i32(j != 1048576)
	if j != 1048576 {
		k = c
		z = j
		A = y
		af = bg
		ag = q
		goto c
	}
	bh = c + 16
	bi = 0
	bj = base.B2i32(y&8192 == bi)
	if bj == bi {
		goto aH
	}
	bk = bh
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = c4
	ac = bk
	aB = bj
	aC = bg
	goto J
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = c3
	goto aI
K:
	bl = 1
	m.StepsLeft = b - 1
	c6 = Fn9567(m, e, ac, ab, bl)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bl {
		r = ab
		s = ac
		t = aB
		u = aC
		v = q
		w = o
		x = 3
		goto a
	}
	bm = c6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
O:
	aF = (H ^ aE) & 532676608
	if aF != 0 {
		k = G
		z = aD
		A = H
		af = aF
		ag = q
		goto c
	}
	bn = G + 16
	bo = 0
	bp = base.B2i32(H&8192 == bo)
	if bp == bo {
		goto aJ
	}
	bq = bn
aK:
	db = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = db
	ae = bq
	aG = bp
	aH = aF
	goto P
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(bn)))
	bq = da
	goto aK
Q:
	br = 1
	m.StepsLeft = b - 1
	dd = Fn9567(m, e, ae, ad, br)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == br {
		r = ad
		s = ae
		t = aG
		u = aH
		v = q
		w = o
		x = 4
		goto a
	}
	bs = dd
	goto R
S:
	bt = 2097152
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = bu & 3145728
	if bv != bt {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aL:
	if bv == 1048576 {
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = bu&-3145729 | bw
	goto aM
aN:
	bw = bt
	goto aO
T:
	bx = k + 16
	if A&8192 != 0 {
		goto aP
	}
	by = bx
aQ:
	bz = 127
	bA = int32(uint32(A)>>22) & bz
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ah = bA
	ai = by
	aj = di
	ak = base.B2i32(bA != bz)
	goto U
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dh
	goto aQ
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bC = ah
aS:
	aI = bC
	goto W
aR:
	m.StepsLeft = b - 1
	dl = Fn4608(m, k)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		r = k
		s = z
		t = ah
		u = ai
		v = aj
		w = ak
		x = 5
		goto a
	}
	bC = dl
	goto aS
X:
	m.StepsLeft = b - 1
	do = Fn9656(m, e, ai, aj, aI, z)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = k
		s = z
		t = aI
		u = ai
		v = aj
		w = ak
		x = 6
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aa:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn10338(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b4, b5, b6, b7, b8, A, b9, ca, cb, cc, cd, ce, x, aG, aH int32
	var X, Y, Z, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, aI, L, e int32
	var co, aJ, aa, cp, cq, cr, cs, ct, ab, cu, cv, cw, i, ac, aK, cx int32
	var cy, cz, cA, cB, cC, cD, aL, cE, cF, aM, B, cG, aN, aO, cH, cI int32
	var s, cJ, cK, cL, ad, aP, ae, aQ, aR, aS, aT, aU, C, aV, aW, aX int32
	var aY, cM, cN, cO, cP, cQ, cR, af, cS, cT, cU, aZ, cV, c, cW, cX int32
	var a0, t, g, cY, K, cZ, a1, c0, ag, c1, c2, c3, c4, c5, ah, c6 int32
	var c7, c8, j, ai, a2, c9, da, db, dc, dd, de, df, a3, dg, dh, a4 int32
	var D, di, a5, a6, dj, dk, u, dl, dm, dn, aj, a7, ak, a8, a9, ba int32
	var bb, bc, E, bd, be, bf, bg, do, dp, dq, dr, ds, dt, al, du, dv int32
	var dw, bh, bi, dx, am, dy, an, dz, bj, dA, dB, dC, dD, dE, dF, dG int32
	var N, dH, dI, dJ, dK, dL, dM, dN, dO, bk, bl, dP, dQ, bm, dR, dS int32
	var dT, dU, dV, dW, bn, dX, dY, dZ, d0, d1, bo, d2, bp, w, d3, d4 int32
	var d5, bq, O, d6, ao, ap, d7, d8, aq, d9, br, F, P, ea, bs, eb int32
	var bt, ar, ec, ed, ee, ef, eg, as, eh, ei, ej, k, at, bu, ek, el int32
	var em, en, eo, ep, eq, bv, er, es, bw, G, et, bx, by, eu, ev, v int32
	var ew, ex, ey, au, bz, av, bA, bB, bC, bD, bE, H, bF, bG, bH, bI int32
	var ez, eA, eB, eC, eD, eE, aw, eF, eG, eH, bJ, eI, d, eJ, bK, eK int32
	var eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT, eU, eV, eW, eX, bM, eY int32
	var eZ, Q, e0, bN, e1, e2, ax, e3, e4, e5, e6, e7, e8, bO, e9, fa int32
	var fb, fc, fd, bP, fe, h, ff, fg, fh, bQ, R, fi, ay, az, fj, fk int32
	var aA, fl, bR, fm, aB, fn, bS, fo, fp, fq, fr, fs, ft, fu, S, fv int32
	var fw, fx, fy, fz, fA, fB, fC, bT, bU, fD, fE, bV, fF, fG, fH, fI int32
	var fJ, fK, bW, fL, fM, fN, fO, fP, bX, fQ, y, fR, fS, fT, bY, T int32
	var fU, aC, aD, fV, fW, aE, fX, bZ, fY, b0, b1, I, b2, fZ, f0, f1 int32
	var b3, aF, f2, f3, f4, f5, l, n, o, p, q, r, f6, f7, f8, f9 int32
	var ga, gb, J, gc, gd, ge int32
	var U, V, W int64
	z = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	x = l0
	aG = z
	aH = z
	X = z
	Y = z
	Z = z
r:
	cf = m.G1
	if cf == 2 {
		goto s
	}
	f = z
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	L = aG
	e = aH
v:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(f == aJ) != 0 {
		goto w
	}
	c = Y
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	t = X
	g = Z
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = L
B:
	cZ = m.G1
	if K != 0 {
		goto C
	}
	a1 = 1
D:
	if a1 != 0 {
		goto E
	}
	an = K
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bp = an
H:
	w = bp
c:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	O = x
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	ap = O
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aq = ap
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	F = aq
	P = w
P:
	ea = m.G1
	if F != 0 {
		goto Q
	}
	bs = 1
R:
	if bs != 0 {
		goto S
	}
	b1 = F
	I = P
	b2 = t
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	aF = b1
V:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
X:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	x = b9
	aG = ce
	aH = ca
	X = cb
	Y = cc
	Z = cd
	goto r
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
s:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto t
u:
	cn = m.G0
	aI = cn - 16
	m.G0 = aI
	L = 0
	e = aI
	goto v
w:
	aa = 0
	cp = m.G1
	if cp == 2 {
		goto aa
	}
	i = 3
	ac = aa
	aK = aa
ab:
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	aL = aa
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	B = aK
af:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aL == aN) != 0 {
		goto ag
	}
	s = ac
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		l = x
		n = L
		o = X
		p = Y
		q = Z
		r = 0
		goto a
	}
	c = aZ
	goto x
aa:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = cu
	ac = cw
	aK = cv
	goto ab
aj:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aZ = 0
	goto e
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = cD
	goto ad
ae:
	cF = m.G0
	aM = cF - 16
	m.G0 = aM
	B = aM
	goto af
ag:
	aO = 0
	m.StepsLeft = b - 1
	cH = Fn4011(m, aO, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aj
	}
	s = cH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cK&32 != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+20)))
	ad = cL
al:
	if i == 0 {
		goto f
	}
	aP = i & 7
	if aP == 0 {
		goto am
	}
	ae = ad
	aQ = aP
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	aR = ae + 4
	aS = aQ - 1
	if aS != 0 {
		ae = aR
		aQ = aS
		goto an
	}
	aT = aR
	aU = i & -8
ao:
	if uint32(i) < 8 {
		goto f
	}
	C = aT
	aV = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 8589934594
	*(*int64)(unsafe.Add(a, uint32(C))) = U
	*(*int64)(unsafe.Add(a, uint32(C+24))) = U
	*(*int64)(unsafe.Add(a, uint32(C+16))) = U
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(C+aW))) = U
	aX = aV - aW
	if aX != 0 {
		C = C + 32
		aV = aX
		goto ap
	}
f:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY&8192 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = i
ar:
	m.G0 = B + 16
	aZ = s
	goto e
ak:
	ad = s + 12
	goto al
am:
	aT = ad
	aU = i
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(s))) = aY&-4161537 | i<<15
	goto ar
y:
	cX = *(*int32)(unsafe.Add(a, _consts[37]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cX+572)))
	t = a0
	g = base.B2i32(a0&1 == 0)
	goto z
A:
	if g != 0 {
		w = L
		goto c
	}
	K = base.B2i32(x <= 0)
	goto B
C:
	a1 = cZ
	goto D
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	am = K
at:
	dy = m.G1
	if dy == 0 {
		w = am
		goto c
	}
	an = am
	goto F
as:
	ag = 0
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	j = x
	ai = ag
	a2 = ag
av:
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	a3 = ag
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	D = a2
az:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a3 == a5) != 0 {
		goto aA
	}
	u = ai
aB:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dx = m.G1
	if dx == bi {
		l = x
		n = K
		o = t
		p = c
		q = g
		r = bi
		goto a
	}
	am = bh
	goto at
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = c6
	ai = c8
	a2 = c7
	goto av
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = D
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bh = 0
	goto g
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a3 = df
	goto ax
ay:
	dh = m.G0
	a4 = dh - 16
	m.G0 = a4
	D = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	dj = Fn4011(m, a6, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aD
	}
	u = dj
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dm&32 != 0 {
		goto aE
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aj = dn
aF:
	if j == 0 {
		goto h
	}
	a7 = j & 7
	if a7 == 0 {
		goto aG
	}
	ak = aj
	a8 = a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	a9 = ak + 4
	ba = a8 - 1
	if ba != 0 {
		ak = a9
		a8 = ba
		goto aH
	}
	bb = a9
	bc = j & -8
aI:
	if uint32(j) < 8 {
		goto h
	}
	E = bb
	bd = bc
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(E))) = V
	*(*int64)(unsafe.Add(a, uint32(E+24))) = V
	*(*int64)(unsafe.Add(a, uint32(E+16))) = V
	be = 8
	*(*int64)(unsafe.Add(a, uint32(E+be))) = V
	bf = bd - be
	if bf != 0 {
		E = E + 32
		bd = bf
		goto aJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&8192 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u+12))) = j
aL:
	m.G0 = D + 16
	bh = u
	goto g
aE:
	aj = u + 12
	goto aF
aG:
	bb = aj
	bc = j
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(u))) = bg&-4161537 | j<<15
	goto aL
G:
	bj = 0
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	N = bj
aN:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bk = bj
aP:
	if base.B2i32(dH == 0)|base.B2i32(bk == 0) != 0 {
		goto aQ
	}
	bm = N
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		l = x
		n = an
		o = t
		p = c
		q = g
		r = 2
		goto a
	}
	bp = bo
	goto H
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	N = dG
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bn
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = N
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bn
	bo = 0
	goto i
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bk = dO
	goto aP
aQ:
	bl = 0
	m.StepsLeft = b - 1
	dP = Fn4011(m, bl, N)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aT
	}
	bm = dP
	goto aR
aS:
	bo = bm
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = d5
aV:
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	O = base.B2i32(w == 0)
	goto J
aU:
	bq = c + 12
	goto aV
K:
	if O != 0 {
		aq = O
		goto d
	}
	ao = w & 3
	if ao != 0 {
		aq = ao
		goto d
	}
	ap = ao
	goto L
M:
	m.StepsLeft = b - 1
	Fn5653(m, c, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		l = ap
		n = w
		o = t
		p = c
		q = g
		r = 3
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	br = 0
	F = base.B2i32(t&2 == br)
	P = br
	goto P
Q:
	bs = ea
	goto R
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	d = P
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 5) != 0 {
		goto aY
	}
	h = t
aZ:
	ff = m.G1
	if ff == 0 {
		goto a0
	}
	R = F
a1:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
	az = R
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
a5:
	aA = az
j:
	fl = m.G1
	if fl == 0 {
		goto a6
	}
	aB = aA
a7:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	y = h
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	T = aB
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	aD = T
bd:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 8) != 0 {
		goto be
	}
bf:
	aE = aD
k:
	fX = m.G1
	if fX != 0 {
		goto bg
	}
	bZ = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	fY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = fY
bh:
	b1 = b0
	I = d
	b2 = y
	goto T
aW:
	bt = 2
	ar = 0
	ec = m.G1
	if ec == bt {
		goto bi
	}
	k = bt
	at = ar
	bu = ar
bj:
	ek = m.G1
	if ek == 2 {
		goto bk
	}
	bv = ar
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	G = bu
bn:
	et = m.G1
	bx = 0
	if base.B2i32(et == bx)|base.B2i32(bv == bx) != 0 {
		goto bo
	}
	v = at
bp:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		l = F
		n = P
		o = t
		p = c
		q = g
		r = 4
		goto a
	}
	d = bJ
	goto aX
bi:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = eh
	at = ej
	bu = ei
	goto bj
br:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = by
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bJ = 0
	goto l
bk:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bv = eq
	goto bl
bm:
	es = m.G0
	bw = es - 16
	m.G0 = bw
	G = bw
	goto bn
bo:
	by = 0
	m.StepsLeft = b - 1
	eu = Fn4011(m, by, k)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto br
	}
	v = eu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ex&32 != 0 {
		goto bs
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v+20)))
	au = ey
bt:
	if k == 0 {
		goto m
	}
	bz = k & 7
	if bz == 0 {
		goto bu
	}
	av = au
	bA = bz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	bB = av + 4
	bC = bA - 1
	if bC != 0 {
		av = bB
		bA = bC
		goto bv
	}
	bD = bB
	bE = k & -8
bw:
	if uint32(k) < 8 {
		goto m
	}
	H = bD
	bF = bE
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(H))) = W
	*(*int64)(unsafe.Add(a, uint32(H+24))) = W
	*(*int64)(unsafe.Add(a, uint32(H+16))) = W
	bG = 8
	*(*int64)(unsafe.Add(a, uint32(H+bG))) = W
	bH = bF - bG
	if bH != 0 {
		H = H + 32
		bF = bH
		goto bx
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = G + 12
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if bI&8192 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = k
bz:
	m.G0 = G + 16
	bJ = v
	goto l
bs:
	au = v + 12
	goto bt
bu:
	bD = au
	bE = k
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(v))) = bI&-4161537 | k<<15
	goto bz
aY:
	bK = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	bL = bK
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	bM = bK
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	Q = bL
bF:
	e0 = m.G1
	bN = 0
	if base.B2i32(e0 == bN)|base.B2i32(bM == bN) != 0 {
		goto bG
	}
	ax = Q
bH:
	e3 = m.G1
	if e3 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		l = F
		n = d
		o = t
		p = c
		q = g
		r = 5
		goto a
	}
	h = bP
	goto aZ
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bL = eQ
	goto bB
bJ:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bO
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = Q
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bO
	bP = 0
	goto n
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bM = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = eZ
	goto bF
bG:
	m.StepsLeft = b - 1
	e1 = Fn5649(m, Q, 8, 40)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bJ
	}
	ax = e1
	goto bH
bI:
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 2
	bP = ax
	goto n
a0:
	if h == 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fg&32 != 0 {
		goto bK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bQ = fh
bL:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	R = base.B2i32(h == 0)
	goto a1
bK:
	bQ = d + 12
	goto bL
a2:
	if R != 0 {
		aA = R
		goto j
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto j
	}
	az = ay
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5653(m, d, h)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = az
		n = d
		o = h
		p = c
		q = g
		r = 6
		goto a
	}
	goto a5
a6:
	bR = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bR
	fm = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = fm
	goto a7
a8:
	bS = 0
	fo = m.G1
	if fo == 2 {
		goto bM
	}
	S = bS
bN:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto bO
	}
	bT = bS
bP:
	if base.B2i32(fv == 0)|base.B2i32(bT == 0) != 0 {
		goto bQ
	}
	bV = S
bR:
	fF = m.G1
	if fF == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		l = aB
		n = d
		o = h
		p = c
		q = g
		r = 7
		goto a
	}
	y = bX
	goto a9
bM:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	S = fu
	goto bN
bT:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bU
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + bW
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + bW
	bX = 0
	goto p
bO:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bT = fC
	goto bP
bQ:
	bU = 0
	m.StepsLeft = b - 1
	fD = Fn4011(m, bU, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bT
	}
	bV = fD
	goto bR
bS:
	bX = bV
	goto p
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fS&32 != 0 {
		goto bU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bY = fT
bV:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = y
	T = base.B2i32(y == 0)
	goto bb
bU:
	bY = d + 12
	goto bV
bc:
	if T != 0 {
		aE = T
		goto k
	}
	aC = y & 3
	if aC != 0 {
		aE = aC
		goto k
	}
	aD = aC
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5653(m, d, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		l = aD
		n = d
		o = y
		p = c
		q = g
		r = 8
		goto a
	}
	goto bf
bg:
	b0 = aE
	goto bh
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if f0&32 != 0 {
		goto bW
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b3 = f1
bX:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = I
	aF = base.B2i32(I == 0)
	goto V
bW:
	b3 = c + 12
	goto bX
W:
	if aF != 0 {
		goto b
	}
	if I&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5653(m, c, I)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		l = aF
		n = I
		o = b2
		p = c
		q = g
		r = 9
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn10795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b3, b4, b5, b6, b7, h, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var o, i, aS, U, aT, j, f, cg, ch, ci, cj, ck, cl, cm, s, cn int32
	var co, aU, V, t, cp, aV, W, aW, aB, X, cq, aX, aC, cr, aY, aD int32
	var cs, ct, cu, cv, cw, aZ, cx, cy, a0, a1, cz, cA, cB, cC, cD, cE int32
	var cF, a2, cG, cH, a3, cI, Y, Z, cJ, cK, a4, aa, cL, a5, cM, cN int32
	var a6, aE, cO, cP, cQ, cR, cS, cT, cU, a7, cV, cW, cX, a8, cY, g int32
	var cZ, c0, c1, c2, a9, u, ab, c3, aF, c4, ac, A, B, c5, c6, ba int32
	var c7, ad, c8, c9, bb, v, ae, af, ag, bc, da, bd, aG, aH, aI, ah int32
	var db, aJ, dc, be, dd, bf, bg, d, ai, w, x, y, de, k, df, dg int32
	var dh, di, aK, aL, bh, bi, dj, dk, dl, dm, aM, bj, bk, dn, do, bl int32
	var C, dp, dq, bm, dr, D, z, aj, E, ak, bn, ds, bo, bp, F, bq int32
	var br, bs, dt, bt, bu, bv, bw, aN, du, bx, by, bz, bA, bB, dv, dw int32
	var bC, dx, p, l, dy, G, al, dz, bD, dA, dB, dC, am, dD, H, dE int32
	var an, dF, dG, dH, dI, dJ, ao, dK, dL, dM, dN, e, ap, bE, bF, dO int32
	var dP, dQ, dR, dS, dT, dU, aO, dV, dW, bG, aq, I, dX, bH, bI, ar int32
	var bJ, dY, bK, dZ, J, d0, bL, d1, d2, as, d3, bM, at, au, d4, d5 int32
	var bN, d6, aP, d7, bO, bP, av, bQ, d8, K, aw, d9, ea, bR, bS, bT int32
	var eb, ec, bU, bV, ax, ed, bW, bX, bY, ee, ef, eg, eh, ei, ej, ay int32
	var ek, el, em, bZ, en, aQ, b0, eo, L, az, aR, ep, eq, er, aA, es int32
	var b1, q, et, N, O, P, Q, R, S, T, eu, ev, ew, ex, ey, ez int32
	var n, eA, eB, eC int32
	var b2, eD int64
	r = 0
	b3 = m.G1
	if b3 == 2 {
		goto w
	}
	c = l0
	o = l1
	i = l2
	aS = r
	U = r
	aT = r
	j = r
	f = r
x:
	cg = m.G1
	if cg == 2 {
		goto y
	}
	s = r
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	V = aS
	t = aT
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	aB = V
	X = U
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aC = aB
F:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(s == aY) != 0 {
		goto G
	}
	g = X
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	u = aC
	ab = j
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	ac = g
	A = ab
	B = f
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(s == 1) != 0 {
		goto M
	}
	ad = ac
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	bb = u
P:
	v = bb
	ae = ad
	af = A
	ag = B
e:
	if v != 0 {
		goto Q
	}
	bc = c + 16
R:
	da = m.G1
	if da != 0 {
		goto S
	}
	bd = bc
T:
	aG = ae
	aH = af
	aI = ag
	ah = bd
i:
	db = m.G1
	if db == 0 {
		goto U
	}
	bf = c
	bg = ah
V:
	d = bf
	ai = bg
	w = aG
	x = aH
	y = aI
f:
	de = m.G1
	if de != 0 {
		goto W
	}
	k = base.B2i32(d == 0)
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	G = i
	al = k
Z:
	dz = m.G1
	if G != 0 {
		goto aa
	}
	bD = 1
ab:
	if bD == 0 {
		H = d
		goto j
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 2) != 0 {
		goto ac
	}
	am = d
ad:
	dD = m.G1
	if dD == 0 {
		goto ae
	}
	H = am
j:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aQ = H
ag:
	b0 = 0
	eo = m.G1
	if eo == b0 {
		q = base.B2i32(aQ&5 != b0)
		goto a
	}
	L = aQ
	az = G
	aR = al
k:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(s == 4) != 0 {
		goto ah
	}
	aA = L
ai:
	es = m.G1
	if es != 0 {
		goto aj
	}
	if aA == 10 {
		q = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	b1 = 1
ak:
	q = b1
a:
	et = m.G1
	if et == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 32
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = b8
	o = cf
	i = b9
	aS = ca
	U = cb
	aT = cc
	j = cd
	f = ce
	goto x
d:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = T
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = S
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return 0
y:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	s = cm
	goto z
A:
	co = m.G0
	aU = co - 16
	m.G0 = aU
	V = base.B2i32(c == 0)
	t = aU
	goto B
C:
	if V != 0 {
		d = c
		ai = V
		w = U
		x = j
		y = f
		goto f
	}
	aV = c & 3
	if aV != 0 {
		d = c
		ai = aV
		w = U
		x = j
		y = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = base.B2i32(W&31 != 28)
	if W&31 != 28 {
		d = c
		ai = W
		w = aW
		x = j
		y = f
		goto f
	}
	aB = base.B2i32(W&65536 == 0)
	X = aW
	goto D
E:
	if aB == 0 {
		goto am
	}
an:
	aG = X
	aH = j
	aI = f
	ah = c + 16
	goto i
ao:
	aC = aX
	goto F
am:
	aX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aX != 0 {
		goto ao
	}
	goto an
G:
	aD = 0
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	a0 = aD
	a1 = aD
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	a2 = aD
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	Y = a0
	Z = a1
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	aa = Y
aw:
	cL = m.G1
	a5 = 0
	if base.B2i32(cL == a5)|base.B2i32(a2 == a5) != 0 {
		goto ax
	}
	a6 = aa
ay:
	aE = a6
l:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cY = m.G1
	if cY == 1 {
		N = c
		O = i
		P = aC
		Q = X
		R = j
		S = f
		T = 0
		goto d
	}
	g = a8
	goto H
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = cx
	a1 = cy
	goto aq
aA:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = Z
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	a8 = 0
	goto m
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a2 = cF
	goto as
at:
	cH = m.G0
	a3 = cH - 16
	m.G0 = a3
	cI = *(*int32)(unsafe.Add(a, _consts[43]))
	Y = cI
	Z = a3
	goto au
av:
	if Y == 0 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, _consts[44]))
	if cK == 0 {
		aE = Y
		goto l
	}
	m.StepsLeft = b - 1
	a4 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a4
	aa = a4
	goto aw
aB:
	aE = 28494832
	goto l
ax:
	m.StepsLeft = b - 1
	cM = Fn11198(m, aa)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aA
	}
	a6 = cM
	goto ay
az:
	m.G0 = Z + 16
	a8 = aE
	goto m
I:
	if g == 0 {
		goto n
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c0 != 0 {
		goto n
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c1 == 0 {
		aG = g
		aH = j
		aI = f
		ah = c + 16
		goto i
	}
n:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a9 = 0
	u = a9
	ab = base.B2i32(c2&1 == a9)
	goto J
K:
	if ab != 0 {
		v = u
		ae = g
		af = ab
		ag = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aF == 0 {
		v = u
		ae = g
		af = aF
		ag = f
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = c4
	A = aF
	B = t + 8
	goto L
M:
	m.StepsLeft = b - 1
	c6 = Fn9434(m, A, ac, B)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c7 = m.G1
	if c7 == ba {
		N = c
		O = i
		P = u
		Q = ac
		R = A
		S = B
		T = ba
		goto d
	}
	ad = c6
	goto N
O:
	if ad == 0 {
		v = u
		ae = ad
		af = A
		ag = B
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = c9
	goto P
Q:
	bc = v
	goto R
S:
	bd = v
	goto T
U:
	aJ = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+78))))
	be = base.B2i32(dc&4 == aJ)
	if be == aJ {
		q = aJ
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = dd
	bg = be
	goto V
W:
	k = ai
	goto X
Y:
	if k != 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if dg&30 != 2 {
		l = k
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if b2 == 0 {
		goto aC
	}
	dm = m.G0
	aM = dm - 16
	m.G0 = aM
	bj = *(*int32)(unsafe.Add(a, _consts[34]))
	if bj == 0 {
		goto aD
	}
	bl = bj
aE:
	eD = *(*int64)(unsafe.Add(a, uint32(bl+8)))
	m.G0 = aM + 16
	if base.B2i32(b2 == eD) == 0 {
		goto p
	}
	l = k
b:
	if i != 0 {
		L = d
		az = i
		aR = l
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	G = base.B2i32(dy&30 != 2)
	al = l
	goto Z
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if dp != 1 {
		goto q
	}
	if C&65536 == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dq != 0 {
		l = C
		goto b
	}
q:
	if C&31 != 26 {
		goto r
	}
	if C&127002 == 53274 {
		goto r
	}
	if C&131072 != 0 {
		goto aF
	}
	bm = 1610612736
aG:
	D = bm
aH:
	if D&67108864 != 0 {
		l = D
		goto b
	}
	z = 0
	if 174 < uint32(o) {
		goto aI
	}
	aj = o
aJ:
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	ak = E + D&524287*20
	bn = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bn == 0 {
		goto s
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if uint32(ds) < 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[106]))
	bp = bo + bn<<4 - 16
	if bp == 0 {
		p = z
		goto c
	}
	F = bp
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj != bq {
		goto aL
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bA = E + dt&524287*20
aM:
	bB = 20
	dv = base.I32_div_s(bA-E, bB)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(E+dv&524287*bB+16))))
	bC = 1
	dx = dw - bC
	*(*uint8)(unsafe.Add(a, uint32(t+15))) = uint8(dx)
	p = bC
c:
	if p != 0 {
		l = D
		goto b
	}
	q = 0
	goto a
o:
	if i != 0 {
		L = d
		az = i
		aR = k
		goto k
	}
	q = 0
	goto a
aC:
	dh = *(*int32)(unsafe.Add(a, _consts[34]))
	if dh != 0 {
		l = k
		goto b
	}
	di = m.G0
	aK = 16
	aL = di - aK
	m.G0 = aL
	m.StepsLeft = b - 1
	bh = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(bi+aK)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+32)))
	m.G0 = aL + aK
	if dl == dj {
		l = k
		goto b
	}
	goto p
aD:
	m.StepsLeft = b - 1
	bk = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bk
	dn = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	bl = do
	goto aE
r:
	dr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = dr
	goto aH
aF:
	bm = 1879048193
	goto aG
aI:
	aj = int32(uint32(o) >> 4)
	goto aJ
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if bv == 524287 {
		p = z
		goto c
	}
	bw = bv
	aN = ak
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if du == aj {
		bA = aN
		goto aM
	}
	bx = 524287
	by = E + bw&bx*20
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if bz != bx {
		bw = bz
		aN = by
		goto aN
	}
	p = z
	goto c
aO:
	p = z
	goto c
t:
	bu = bo + bt<<4 - 16
	if bu != 0 {
		F = bu
		goto aK
	}
	goto aO
aL:
	if uint32(aj) < uint32(bq) {
		goto aP
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bs != 0 {
		bt = bs
		goto t
	}
	p = z
	goto c
aP:
	br = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if br == 0 {
		p = z
		goto c
	}
	bt = br
	goto t
aa:
	bD = dz
	goto ab
ac:
	m.StepsLeft = b - 1
	dB = Fn10680(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		N = d
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 2
		goto d
	}
	am = dB
	goto ad
ae:
	if am != 0 {
		H = am
		goto j
	}
	q = 0
	goto a
af:
	an = 0
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	e = H
	ap = o
	bE = an
	bF = an
aR:
	dO = m.G1
	if dO == 2 {
		goto aS
	}
	aO = an
aT:
	dV = m.G1
	if dV == 0 {
		goto aU
	}
	aq = bE
	I = bF
aV:
	dX = m.G1
	if dX == 0 {
		goto aW
	}
	ar = aq
	bJ = an
aX:
	dY = m.G1
	if dY == 0 {
		goto aY
	}
	J = ar
aZ:
	d0 = m.G1
	bL = 0
	if base.B2i32(d0 == bL)|base.B2i32(aO == bL) != 0 {
		goto a0
	}
	as = e
a1:
	d3 = m.G1
	if d3 == 0 {
		goto a2
	}
	at = as
	au = J
a3:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
	aP = at
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	bP = aP
	av = au
a7:
	if av&131072 != 0 {
		goto a8
	}
	bQ = 1610612736
a9:
	d8 = m.G1
	if d8 == 0 {
		bS = av
		bT = bQ
		goto ba
	}
	K = bP
	aw = av
g:
	d9 = m.G1
	if d9 != 0 {
		goto bb
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bR = ea
bc:
	bS = aw
	bT = bR
ba:
	eb = m.G1
	if eb == 0 {
		goto bd
	}
	bV = bS
be:
	ax = bV
h:
	ed = m.G1
	if ed == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	en = m.G1
	if en == 1 {
		N = H
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 3
		goto d
	}
	aQ = bZ
	goto ag
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	e = dK
	ap = dL
	bE = dM
	bF = dN
	goto aR
v:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bY
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = I
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bZ = 0
	goto u
aS:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aO = dU
	goto aT
aU:
	dW = m.G0
	bG = dW - 16
	m.G0 = bG
	aq = base.B2i32(e == 0)
	I = bG
	goto aV
aW:
	if aq != 0 {
		K = e
		aw = aq
		goto g
	}
	bH = e & 3
	if bH != 0 {
		K = e
		aw = bH
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bI
	bJ = base.B2i32(bI&31 != 26)
	goto aX
aY:
	if base.B2i32(bJ == 0)&base.B2i32(ar&127002 != 53274) != 0 {
		bP = e
		av = ar
		goto a7
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	dZ = base.B2i32(bK&4 == 0)
	if bK&4 == 0 {
		K = e
		aw = dZ
		goto g
	}
	J = 0
	goto aZ
a0:
	m.StepsLeft = b - 1
	d1 = Fn10680(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bW = e
		bX = J
		bY = 0
		goto v
	}
	as = d1
	goto a1
a2:
	if as == 0 {
		ax = J
		goto h
	}
	bM = as + 12
	if bM == 0 {
		ax = J
		goto h
	}
	at = bM
	au = I + 12
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn9434(m, at, ap, au)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d6 = m.G1
	if d6 == bN {
		bW = at
		bX = au
		bY = bN
		goto v
	}
	aP = d5
	goto a5
a6:
	if aP != 0 {
		goto bg
	}
	bO = 0
bh:
	ax = bO
	goto h
bg:
	bO = 6
	goto bh
a8:
	bQ = 1879048193
	goto a9
bb:
	bR = K
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn9356(m, bT, ap, I+11)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto bi
	}
	bU = 0
bj:
	bV = bU
	goto be
bi:
	bU = 6
	goto bj
bf:
	m.G0 = I + 16
	bZ = ax
	goto u
ah:
	m.StepsLeft = b - 1
	eq = Fn10693(m, L, o, 10)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		N = L
		O = az
		P = aR
		Q = w
		R = x
		S = y
		T = 4
		goto d
	}
	aA = eq
	goto ai
aj:
	b1 = aA
	goto ak
al:
	m.G0 = t + 16
	m.StepsLeft = b
	return q
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aZ, a0, a1, a2, a3, b, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, h, i, p, j, L, ae, d, o int32
	var af, ap, aq, N, ar, as, O, at, P, bl, bm, bn, bo, bp, bq, br int32
	var q, bs, au, av, aw, bt, ax, bu, ag, Q, ah, R, S, bv, ay, ai int32
	var k, bw, bx, az, by, bz, u, T, bA, aA, aB, bB, bC, aj, bD, v int32
	var U, bE, bF, aC, bG, aD, w, l, x, bH, aE, ak, aF, aG, aH, aI int32
	var g, n, V, r, s, t, bI, al, bJ, bK, am, W, aJ, an, bL, bM int32
	var bN, X, y, Y, Z, bO, bP, bQ, aa, bR, bS, bT, bU, ab, ac, bV int32
	var bW, ad, bX, bY, bZ, aK, b0, aL, aM, aN, aO, aP, aQ, b1, aR, b2 int32
	var b3, b4, b5, b6, b7, b8, aS, b9, ca, cb, cc, cd, ce, cf, aT, cg int32
	var ch, aU, aV, ao, ci, aW, aX, cj, ck, cl, cm, cn, co, cp, aY, cq int32
	var cr, cs, ct, cu, cv, cw, z, A, B, C, D, E, F, G, H, I int32
	var J, K, cx, cy, cz, cA, cB, cC, c, cD, cE, cF int32
	_ = bY
	f = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	h = l0
	i = l1
	p = l2
	j = l3
	L = l4
	ae = l5
	d = l6
	o = l7
	af = l8
	ap = f
	aq = f
	N = f
	ar = f
	as = f
	O = f
	at = f
	P = f
e:
	bl = m.G1
	if bl == 2 {
		goto f
	}
	q = f
g:
	bs = m.G1
	if bs == 0 {
		goto h
	}
	ag = ap
	Q = aq
	ah = ar
	R = as
	S = at
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	ai = ag
	k = Q
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	u = d
	T = ai
m:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(q == aA) != 0 {
		goto n
	}
	aj = T
o:
	bD = m.G1
	if bD == 0 {
		w = u
		l = aj
		x = k
		goto b
	}
	v = u
	U = aj
c:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	aD = U
q:
	w = v
	l = aD
	x = k
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	g = w
	n = x
	V = N
	r = R
	s = O
	t = P
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	X = i
	y = p
	Y = o
	Z = V
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	aa = g
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	ab = X
	ac = j
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ad = ab
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 3) != 0 {
		goto B
	}
C:
	aK = ad
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	aL = aK
	aM = y
	aN = ac
	aO = aa
	aP = Y
	aQ = Z
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 4) != 0 {
		goto G
	}
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 68
	a3 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = a4
	i = bk
	p = a5
	j = a6
	L = a7
	ae = a8
	d = a9
	o = ba
	af = bb
	ap = bc
	aq = bd
	N = be
	ar = bf
	as = bg
	O = bh
	at = bi
	P = bj
	goto e
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 68
	m.StepsLeft = e
	return 0
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	q = br
	goto g
h:
	au = 2
	av = 0
	aw = base.B2i32(j == av)
	if aw == av {
		goto J
	}
	ax = au
K:
	bu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = au
	Q = base.B2i32(d == 0)
	ah = ax
	R = aw
	S = bu
	goto i
J:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = bt
	goto K
j:
	if Q != 0 {
		w = d
		l = ag
		x = Q
		goto b
	}
	ay = d & 3
	ai = ay - 1
	k = ay
	goto k
l:
	switch ai {
	case 0, 2:
		goto L
	default:
	}
	bx = base.B2i32(d&255 == 14)
	if d&255 == 14 {
		v = d
		U = bx
		goto c
	}
	if k != 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.B2i32(az&31 == 20)
	if az&31 == 20 {
		v = d
		U = by
		goto c
	}
	w = d
	l = d
	x = k
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, _consts[107]))
	u = d & -4
	T = bz
	goto m
M:
	w = d
	l = d
	x = k
	goto b
n:
	aB = 0
	m.StepsLeft = e - 1
	bB = Fn10854(m, h, u, T, aB)
	a = m.M
	e = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = i
		A = p
		B = j
		C = u
		D = o
		E = T
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aB
		goto a
	}
	aj = bB
	goto o
p:
	m.StepsLeft = e - 1
	bF = Fn8101(m, v)
	a = m.M
	e = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		z = i
		A = p
		B = j
		C = v
		D = o
		E = U
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aC
		goto a
	}
	aD = bF
	goto q
r:
	aE = h + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 28
	aG = ak - aF
	aH = ak + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = ak
	n = aI
	V = base.B2i32(uint32(aG) <= uint32(aI+aF))
	r = aE
	s = aG
	t = aH
	goto s
t:
	if V != 0 {
		aL = i
		aM = p
		aN = j
		aO = g
		aP = o
		aQ = V
		goto F
	}
	al = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(i+al)))
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(g-al))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	am = n + al
	if o != 0 {
		goto N
	}
	W = 1717960833
O:
	if ae != 0 {
		goto P
	}
	aJ = W
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bK | 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g-an))) = am
	*(*int32)(unsafe.Add(a, uint32(g-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(g-24))) = n + an
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bL - af<<2
	*(*int32)(unsafe.Add(a, uint32(g-16))) = p
	bM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(S+an)))
	X = bN
	y = bM
	Y = W
	Z = am
	goto u
N:
	W = 1717960897
	goto O
P:
	aJ = W | 1024
	goto Q
v:
	m.StepsLeft = e - 1
	bP = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ah, X, j, L, l)
	a = m.M
	e = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		z = X
		A = y
		B = j
		C = g
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 2
		goto a
	}
	aa = bP
	goto w
x:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ab = base.B2i32(bT&(bU^-1) == 0)
	ac = bS
	goto y
z:
	if ab != 0 {
		aK = ab
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ad = bW
	goto A
B:
	m.StepsLeft = e - 1
	bY = Fn10081(m, ad, 0)
	a = m.M
	e = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		z = ad
		A = y
		B = ac
		C = aa
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac + 28
	m.StepsLeft = e
	return aa
G:
	aR = 0
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	aS = aR
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aT = aR
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	ao = aS
W:
	ci = m.G1
	aW = 0
	if base.B2i32(ci == aW)|base.B2i32(aT == aW) != 0 {
		goto X
	}
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
aa:
	cv = m.G1
	if cv == 1 {
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = l
		F = n
		G = aQ
		H = r
		I = s
		J = t
		K = 4
		goto a
	}
	goto H
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = b8
	goto S
ab:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aY
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ao
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aY
	goto aa
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aT = cf
	goto U
V:
	ch = m.G0
	aU = ch - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	ao = aV
	goto W
X:
	aX = 1
	m.StepsLeft = e - 1
	Fn10843(m, ao, aX)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == aX {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, c, d, I, J, i, K, aG, aH, aI, aJ, aK, ad, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, bP, ae, af, aL, aM, B, bQ, ag int32
	var ah, C, L, g, ai, bR, aN, aO, bS, bT, j, bU, N, bV, aP, D int32
	var O, aQ, aj, P, bW, bX, aR, bY, h, bZ, Q, b0, ak, b1, R, al int32
	var b2, aS, am, b3, b4, b5, b6, b7, S, b8, b9, ca, cb, T, x, aT int32
	var aU, cc, cd, ce, cf, cg, ch, ci, an, cj, ck, U, cl, V, W, cm int32
	var aV, cn, co, o, cp, cq, cr, cs, ao, ap, ct, cu, aW, cv, aX, aq int32
	var cw, aY, aZ, a0, a1, cx, cy, cz, cA, cB, cC, X, cD, cE, cF, a2 int32
	var cG, E, cH, F, cI, a3, l, cJ, cK, cL, y, cM, cN, a4, z, G int32
	var cO, cP, a5, a6, ar, as, a7, a8, a9, H, ba, at, cQ, cR, cS, bb int32
	var au, av, Y, aw, ax, cT, Z, aa, ay, az, aA, cU, cV, cW, bc, bd int32
	var be, bf, bg, cX, aB, cY, bh, bi, bj, cZ, aC, c0, c1, c2, c3, c4 int32
	var bk, c5, c6, p, A, c7, c8, c9, da, db, dc, dd, ab, de, df, bl int32
	var dg, ac, dh, bm, di, dj, aD, dk, bn, dl, dm, bo, dn, do, dp, dq int32
	var dr, ds, dt, du, aE, aF, dv, dw, dx, dy, dz, dA, bp, dB, dC, dD int32
	var dE, dF, q, r, s, t, u, v, w, dG, dH, dI, dJ, dK, dL, f int32
	var dM, dN, dO int32
	n = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	c = l0
	d = l1
	I = l2
	J = l3
	i = l4
	K = l5
	aG = n
	aH = n
	aI = n
	aJ = n
	aK = n
	ad = n
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	k = n
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ah = aG
	C = aH
	L = aI
	g = aJ
	ai = aK
q:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(k == aN) != 0 {
		goto r
	}
	j = ad
s:
	bU = m.G1
	if bU != 0 {
		goto t
	}
	N = base.B2i32(j == 0)
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aj = N
	P = C
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	h = P
y:
	bZ = m.G1
	if bZ != 0 {
		goto z
	}
	Q = base.B2i32(h == 0)
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	al = Q
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	E = al
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	a3 = E
G:
	l = a3
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	y = c
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	z = y
	G = l
f:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	at = i
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	bb = at
N:
	au = z
	av = d
	Y = bb
	aw = G
	ax = h
g:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	Z = au
	aa = av
	ay = Y
	az = aw
	aA = ax
P:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	cW = m.G1
	if cW == 0 {
		goto S
	}
	bc = Z
	bd = aa
	be = ay
	bf = az
	bg = aA
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	bi = bc
	bj = bd
V:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bv
	d = bG
	I = bw
	J = bx
	i = by
	K = bz
	aG = bA
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	ad = bF
	goto m
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 48
	m.StepsLeft = b
	return 0
n:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	k = bN
	goto o
p:
	bP = m.G0
	ae = bP - 16
	m.G0 = ae
	af = 0
	aL = base.B2i32(c == af) | base.B2i32(c&3 != af)
	if aL == af {
		goto Z
	}
	switch c {
	case 0:
		B = 28510708
		goto c
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aM = 28512220
ad:
	B = aM
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ag
	ah = ag
	C = aL
	L = bQ
	g = ag
	ai = ae
	goto q
Z:
	B = c + 4
	goto c
ab:
	B = 28510704
	goto c
aa:
	B = 28510700
	goto c
ac:
	aM = 28510636
	goto ad
r:
	aO = 1
	m.StepsLeft = b - 1
	bS = Fn11031(m, g, L, c, d, aO)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aO {
		q = c
		r = d
		s = i
		t = ah
		u = C
		v = ad
		w = 0
		goto a
	}
	j = bS
	goto s
t:
	N = ah
	goto u
v:
	if N != 0 {
		au = c
		av = d
		Y = i
		aw = N
		ax = C
		goto g
	}
	if C == 0 {
		goto ae
	}
	switch c {
	case 0:
		D = 28510708
		goto d
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	aP = 28512220
ai:
	D = aP
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = base.B2i32(O == 0)
	if O == 0 {
		Z = c
		aa = d
		ay = i
		az = aQ
		aA = O
		goto P
	}
	aj = aQ
	P = O
	goto w
ae:
	D = c + 4
	goto d
ag:
	D = 28510704
	goto d
af:
	D = 28510700
	goto d
ah:
	aP = 28510636
	goto ai
x:
	m.StepsLeft = b - 1
	bX = Fn10876(m, P, d, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		q = c
		r = d
		s = i
		t = aj
		u = P
		v = j
		w = aR
		goto a
	}
	h = bX
	goto y
z:
	Q = aj
	goto A
B:
	if Q != 0 {
		l = Q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ak == 0 {
		l = ak
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	R = b1&15 - 7
	switch R {
	case 0:
		l = R
		goto b
	default:
		z = c
		G = R
		goto f
	case 4:
	}
	al = R
	goto C
D:
	aS = 2
	am = 0
	b3 = m.G1
	if b3 == aS {
		goto aj
	}
	T = aS
	x = h
	aT = am
	aU = am
ak:
	cc = m.G1
	if cc == 2 {
		goto al
	}
	an = am
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	V = aT
	W = aU
ao:
	cm = m.G1
	aV = 0
	if base.B2i32(cm == aV)|base.B2i32(an == aV) != 0 {
		goto ap
	}
	o = T
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	ao = x
	ap = W
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(an == 1) != 0 {
		goto at
	}
	aX = o
au:
	aq = aX
h:
	cw = m.G1
	if cw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		q = c
		r = d
		s = i
		t = al
		u = h
		v = j
		w = 2
		goto a
	}
	E = a2
	goto E
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = b8
	x = cb
	aT = b9
	aU = ca
	goto ak
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a2 = 0
	goto i
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	an = ci
	goto am
an:
	ck = m.G0
	U = ck - 16
	m.G0 = U
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cl
	V = U
	W = U + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	cn = Fn11009(m, T, x, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = T
		aZ = x
		a0 = W
		a1 = 0
		goto j
	}
	o = cn
	goto aq
ar:
	if o == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cq != 0 {
		aq = o
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ao = cs
	ap = cr
	goto as
aw:
	aq = 0
	goto h
at:
	m.StepsLeft = b - 1
	cu = Fn10889(m, o, ao, ap)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cv = m.G1
	if cv == aW {
		aY = o
		aZ = ao
		a0 = ap
		a1 = aW
		goto j
	}
	aX = cu
	goto au
av:
	m.G0 = V + 16
	a2 = aq
	goto i
F:
	if E == 0 {
		l = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if F == 0 {
		l = F
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cI&15 != 7 {
		z = c
		G = F
		goto f
	}
	a3 = F
	goto G
H:
	m.StepsLeft = b - 1
	cK = Fn11063(m, g, L, c, d, I, J, j, i, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = c
		r = d
		s = i
		t = l
		u = h
		v = j
		w = 3
		goto a
	}
	y = cK
	goto I
J:
	cN = base.B2i32(y == 10)
	if y == 10 {
		goto ax
	}
	a4 = y
ay:
	au = y
	av = cN
	Y = a4
	aw = l
	ax = h
	goto g
ax:
	a4 = i
	goto ay
K:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	a5 = cP & 2
	if a5 == 0 {
		goto az
	}
	ba = a5
aA:
	at = ba
	goto L
az:
	a6 = g + 104
	m.StepsLeft = b - 1
	Fn10201(m, a6)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(a6)))
	as = *(*int32)(unsafe.Add(a, uint32(g+100)))
	if uint32(ar) < uint32(as) {
		goto aB
	}
	a7 = (ar-as)>>2 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+108)))
	a9 = int32(uint32(a8) >> 2)
	if a9 == 0 {
		goto aD
	}
	if uint32(a8) < 8196 {
		goto aE
	}
	H = base.B2i32(uint32(a9-2048) < uint32(a7))
k:
	if H != 0 {
		bc = z
		bd = d
		be = H
		bf = G
		bg = h
		goto T
	}
	ba = H
	goto aA
aB:
	a7 = (as - ar) >> 2
	goto aC
aD:
	H = 0
	goto k
aE:
	H = 1
	goto k
M:
	m.StepsLeft = b - 1
	cR = Fn10909(m, g, z, d, I, J, h, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		q = z
		r = d
		s = at
		t = G
		u = h
		v = j
		w = 4
		goto a
	}
	bb = cR
	goto N
O:
	m.G0 = ai + 16
	m.StepsLeft = b
	return Y
Q:
	m.StepsLeft = b - 1
	Fn11064(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = Z
		r = aa
		s = ay
		t = az
		u = aA
		v = j
		w = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aB = g + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bh = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bh)
	bi = aB
	bj = bh
	goto V
W:
	aC = 0
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	p = g
	A = aC
aG:
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	ab = aC
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	bl = aC
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	ac = A
aM:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(ab == bm) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aD = ac
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	bo = aD
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ab == 2) != 0 {
		goto aX
	}
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
a0:
	dE = m.G1
	if dE == 1 {
		q = bi
		r = bj
		s = be
		t = bf
		u = bg
		v = j
		w = 6
		goto a
	}
	goto X
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	p = c5
	A = c6
	goto aG
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aF
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = p
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto a0
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ab = dd
	goto aI
aJ:
	m.StepsLeft = b - 1
	df = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	bl = df
	goto aK
aL:
	if bl != 0 {
		aD = A
		goto aQ
	}
	if 2 <= uint32(A) {
		bo = A
		goto aU
	}
	ac = A ^ 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10843(m, p, ac)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aE = ac
		aF = 0
		goto e
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn5113(m, 25329724, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		aE = aD
		aF = bn
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(p+84))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(p+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+216)))
	*(*int32)(unsafe.Add(a, uint32(p+76))) = dr
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn10844(m, p, 6)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aE = bo
		aF = 2
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, f, c, H int32
	var g, aB, aC, bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, aD, bG int32
	var bH, aE, aF, v, ac, bI, aG, aH, ad, bJ, aI, aJ, bK, bL, bM, bN int32
	var bO, ae, bP, bQ, bR, af, ag, ah, bS, bT, bU, bV, bW, bX, bY, aK int32
	var bZ, I, b0, aL, b1, b2, aM, b3, b4, b5, b6, b7, b8, b9, ai, ca int32
	var cb, cc, aN, cd, e, ce, J, cf, cg, aO, ch, K, aP, ci, cj, A int32
	var aQ, aR, L, N, ck, aj, cl, cm, cn, co, cp, O, cq, cr, cs, ct int32
	var q, P, r, aS, cu, cv, cw, cx, cy, cz, cA, ak, cB, aT, cC, al int32
	var Q, cD, aU, cE, cF, aV, cG, cH, cI, aW, cJ, cK, cL, aX, cM, cN int32
	var cO, cP, cQ, cR, R, cS, cT, cU, aY, cV, cW, w, x, cX, cY, aZ int32
	var am, an, S, cZ, c0, s, t, d, h, c1, a0, ao, c2, c3, c4, a1 int32
	var c5, a2, ap, c6, c7, c8, a3, c9, da, a4, a5, B, T, a6, a7, db int32
	var y, dc, dd, de, df, dg, C, dh, di, dj, dk, dl, a8, a9, ba, aq int32
	var U, dm, dn, do, dp, dq, dr, ds, V, dt, du, bb, dv, dw, D, W int32
	var X, dx, bc, dy, bd, dz, dA, ar, dB, Y, dC, be, Z, dD, dE, bf int32
	var dF, E, dG, bg, bh, as, at, dH, dI, dJ, bi, dK, bj, dL, au, av int32
	var aw, ax, dM, dN, dO, dP, dQ, dR, F, dS, dT, dU, bk, dV, i, dW int32
	var dX, ay, az, dY, dZ, aa, G, d0, aA, d1, d2, k, l, n, o, p int32
	var d3, d4, d5, d6, d7, d8, z, d9, ea, eb int32
	ab = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	f = l0
	c = l1
	H = l2
	g = l3
	aB = ab
	aC = ab
p:
	bw = m.G1
	if bw == 2 {
		goto q
	}
	j = ab
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	v = aB
	ac = aC
t:
	bI = m.G1
	if bI|ac == 0 {
		goto u
	}
	ad = ac
v:
	bJ = m.G1
	aI = 0
	if base.B2i32(bJ == aI)|base.B2i32(j == aI) != 0 {
		goto w
	}
	e = v
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	J = ad
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	L = f
	N = J
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	cW = m.G1
	if cW == 0 {
		s = L
		t = c
		d = e
		h = N
		goto c
	}
	w = L
	x = N
d:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	an = w
	S = c
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	s = an
	t = S
	d = e
	h = x
c:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	ao = s
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	a1 = ao
N:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	ap = a1
P:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	a3 = ap
T:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto U
	}
	a4 = d + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a4
	T = a5
	a6 = base.B2i32(a5 != 2)
V:
	if a6 != 0 {
		goto W
	}
	a7 = 1
X:
	if a7 == 0 {
		aa = B
		G = T
		goto e
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 5) != 0 {
		goto Y
	}
	i = T
Z:
	dW = m.G1
	if dW == 0 {
		goto aa
	}
	az = B
ab:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	aa = az
	G = i
e:
	d0 = m.G1
	if d0 != 0 {
		goto ae
	}
	aA = H - 2
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
b:
	m.StepsLeft = b
	return
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bq
	c = bv
	H = br
	g = bs
	aB = bt
	aC = bu
	goto p
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto r
s:
	if c == 0 {
		goto j
	}
	if f == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if bE == c {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 5
	if bF&aD != aD {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if bH&1 == 0 {
		goto f
	}
j:
	aE = f + 68
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	ac = base.B2i32(aF == 0)
	goto t
f:
	aE = c - 8
	goto ah
u:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = base.B2i32(aG&126976 == 8192)
	if aG&126976 == 8192 {
		s = f
		t = c
		d = v
		h = aH
		goto c
	}
	ad = aH
	goto v
w:
	aJ = 2
	bK = m.G1
	if bK == aJ {
		goto ai
	}
	af = aJ
	ag = v
	ah = 20
aj:
	bS = m.G1
	if bS == 2 {
		goto ak
	}
	aK = 0
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	I = af
an:
	b0 = m.G1
	aL = 0
	if base.B2i32(b0 == aL)|base.B2i32(aK == aL) != 0 {
		goto ao
	}
	aM = I
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cd = m.G1
	if cd == 1 {
		k = f
		l = c
		n = v
		o = ad
		p = 0
		goto a
	}
	e = aN
	goto x
ai:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = bP
	ag = bQ
	ah = bR
	goto aj
ar:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aN = 0
	goto k
ak:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aK = bY
	goto al
am:
	I = af<<12 | 0 | 26
	goto an
ao:
	m.StepsLeft = b - 1
	b1 = Fn5649(m, ag, I, ah)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ar
	}
	aM = b1
	goto ap
aq:
	aN = aM
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 2
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934594
	J = base.B2i32(c == 0)
	goto z
A:
	if J != 0 {
		w = f
		x = J
		goto d
	}
	if f == 0 {
		goto as
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	ch = base.B2i32(aO == c)
	if aO == c {
		w = f
		x = ch
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 5
	if K&aP != aP {
		A = K
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if cj&1 != 0 {
		w = f
		x = K
		goto d
	}
	A = K
l:
	aQ = A & 8
	if aQ == 0 {
		goto at
	}
	L = aQ
	N = A
	goto B
as:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	A = cg
	goto l
at:
	aR = c - 8
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	s = aR
	t = c
	d = e
	h = A
	goto c
C:
	aj = 0
	cl = m.G1
	if cl == 2 {
		goto au
	}
	q = c
	P = -2
	r = e
	aS = aj
av:
	cu = m.G1
	if cu == 2 {
		goto aw
	}
	ak = aj
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	al = aj
	Q = aS
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	aU = al
aB:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	cF = m.G1
	aV = 0
	if base.B2i32(cF == aV)|base.B2i32(ak == aV) != 0 {
		goto aE
	}
g:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
h:
	aY = 1
	cV = m.G1
	if cV == aY {
		k = L
		l = c
		n = e
		o = N
		p = aY
		goto a
	}
	goto D
au:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = cq
	P = cr
	r = cs
	aS = ct
	goto av
m:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	goto h
aw:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ak = cA
	goto ax
ay:
	aT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	al = base.B2i32(cC&1 == 0)
	Q = aT
	goto az
aA:
	if al != 0 {
		goto aG
	}
	aU = base.B2i32(r == 0)
	goto aB
aC:
	if aU != 0 {
		goto g
	}
	if r&3 != 0 {
		goto g
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5653(m, Q, r)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aX = 0
		goto m
	}
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	goto h
aH:
	m.StepsLeft = b - 1
	Fn5755(m, Q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		aX = aW
		goto m
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cL & -9
	goto h
E:
	cY = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cY+8)))
	*(*int32)(unsafe.Add(a, uint32(w+68))) = e
	am = e & 3
	if am != 0 {
		s = am
		t = aZ
		d = e
		h = x
		goto c
	}
	an = am
	S = aZ
	goto F
G:
	m.StepsLeft = b - 1
	Fn5653(m, S, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = an
		l = S
		n = e
		o = x
		p = 2
		goto a
	}
	goto H
I:
	switch H {
	case 0:
	case 1:
		a1 = s
		goto N
	default:
		a3 = s
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		goto b
	}
	a0 = g & 3
	if a0 != 0 {
		goto b
	}
	ao = a0
	goto J
K:
	m.StepsLeft = b - 1
	Fn5653(m, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = ao
		l = t
		n = d
		o = h
		p = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	if g == 0 {
		goto b
	}
	a2 = g & 3
	if a2 != 0 {
		goto b
	}
	ap = a2
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5653(m, d, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = ap
		l = t
		n = d
		o = h
		p = 4
		goto a
	}
	goto R
S:
	m.StepsLeft = b
	return
U:
	B = a3
	T = t
	a6 = h
	goto V
W:
	a7 = c9
	goto X
Y:
	y = 0
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	a8 = y
	a9 = y
	ba = y
	aq = y
	U = y
aL:
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	V = y
aN:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
	D = a8
	W = a9
	X = ba
aP:
	dx = m.G1
	if W != 0 {
		goto aQ
	}
	bc = 1
aR:
	if bc != 0 {
		goto aS
	}
	Y = D
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
	Z = W
aV:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	E = Y
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	as = Z
	at = U
aZ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
	bi = aq
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
a3:
	bj = E
a4:
	dL = m.G1
	if dL == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		k = B
		l = T
		n = d
		o = h
		p = 5
		goto a
	}
	i = bk
	goto Z
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	di = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = dh
	a9 = dl
	ba = di
	aq = dk
	U = dj
	goto aL
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ax
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
	bk = 0
	goto n
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	V = ds
	goto aN
aO:
	du = m.G0
	bb = du - 16
	m.G0 = bb
	dv = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	dw = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	D = dv
	W = base.B2i32(dw == 0)
	X = bb
	goto aP
aQ:
	bc = dx
	goto aR
aS:
	dy = m.G1
	bd = 0
	if base.B2i32(dy == bd)|base.B2i32(V == bd) != 0 {
		goto a6
	}
	ar = D
a7:
	dB = m.G1
	if dB == 0 {
		bj = ar
		goto a4
	}
	Y = ar
	goto aT
a6:
	m.StepsLeft = b - 1
	dz = Fn5649(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		au = D
		av = W
		aw = U
		ax = 0
		goto i
	}
	ar = dz
	goto a7
aU:
	m.StepsLeft = b - 1
	be = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	Z = be
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn5648(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dF = m.G1
	if dF == bf {
		au = Y
		av = Z
		aw = U
		ax = bf
		goto i
	}
	E = dE
	goto aX
aY:
	bg = E + 20
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = E + 12
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	as = bg
	at = bh
	goto aZ
a0:
	m.StepsLeft = b - 1
	dI = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		au = E
		av = as
		aw = at
		ax = 2
		goto i
	}
	bi = dI
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bi
	goto a3
a5:
	m.G0 = X + 16
	bk = bj
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		aa = dX
		G = i
		goto e
	}
	ay = i & 3
	if ay != 0 {
		aa = ay
		G = i
		goto e
	}
	az = ay
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5653(m, d, i)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = az
		l = i
		n = d
		o = h
		p = 6
		goto a
	}
	goto ad
ae:
	aA = aa
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4028(m, G, aA, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = aA
		l = G
		n = d
		o = h
		p = 7
		goto a
	}
	goto b
	goto b
}
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, b6, b7, b8, b9, ca, r, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var d, C, E, F, L, aQ, aR, aS, aT, ck, cl, cm, cn, co, cp, cq int32
	var f, cr, cs, aU, aV, ct, cu, aW, af, aX, N, G, g, cv, O, P int32
	var cw, aY, cx, ag, Q, cy, aZ, cz, a0, cA, ah, cB, a1, y, H, cC int32
	var a2, cD, cE, R, cF, a3, cG, cH, s, D, ai, I, e, cI, S, cJ int32
	var a4, cK, cL, cM, cN, cO, cP, cQ, T, cR, cS, cT, cU, cV, cW, cX int32
	var cY, a5, a6, cZ, c0, a7, c1, c2, c3, c4, c5, c6, a8, c7, c8, c9 int32
	var da, db, a9, dc, aj, dd, ba, U, de, df, dg, J, K, dh, bb, di int32
	var dj, dk, dl, dm, dn, do, dp, V, dq, dr, ds, dt, du, dv, dw, dx int32
	var bc, bd, dy, dz, be, dA, dB, dC, dD, dE, dF, bf, dG, dH, dI, dJ int32
	var dK, bg, bh, dL, bi, ak, dM, dN, dO, dP, dQ, dR, dS, dT, bj, dU int32
	var al, am, bk, bl, an, bm, bn, ao, bo, ap, aq, dV, dW, ar, dX, bp int32
	var z, W, bq, as, dY, at, br, dZ, bs, bt, d0, u, d1, bu, bv, d2 int32
	var d3, d4, d5, d6, d7, d8, bw, d9, bx, au, c, v, ea, X, eb, ec int32
	var ed, j, ee, A, by, ef, eg, Y, av, eh, ei, ej, aw, ek, h, i int32
	var el, bz, em, en, eo, ep, eq, er, es, et, bA, eu, ax, ay, bB, bC int32
	var az, bD, bE, aA, bF, aB, aC, ev, ew, aD, ex, bG, w, Z, bH, aE int32
	var ey, aF, bI, ez, bJ, bK, eA, x, eB, bL, bM, eC, eD, eE, eF, eG int32
	var eH, eI, bN, eJ, aa, eK, bO, aG, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var ab, eT, eU, eV, eW, eX, eY, eZ, e0, bP, bQ, e1, e2, bR, e3, e4 int32
	var e5, e6, e7, e8, bS, e9, fa, fb, fc, fd, bT, fe, ac, ff, ad, fg int32
	var bU, fh, aH, aI, fi, aJ, aK, aL, aM, aN, fj, bV, fk, fl, fm, fn int32
	var fo, bW, fp, fq, aO, ae, fr, fs, ft, fu, fv, fw, fx, bX, fy, fz int32
	var bY, fA, bZ, fB, fC, fD, fE, fF, fG, fH, fI, b0, fJ, fK, fL, fM int32
	var fN, b1, b2, b3, b4, b5, fO, fP, aP, fQ, fR, fS, k, l, n, o int32
	var p, q, fT, fU, fV, fW, fX, fY, t, fZ, f0, f1 int32
	B = 0
	b6 = m.G1
	if b6 == 2 {
		goto s
	}
	d = l0
	C = l1
	E = l2
	F = l3
	L = l4
	aQ = B
	aR = B
	aS = B
	aT = B
t:
	ck = m.G1
	if ck == 2 {
		goto u
	}
	f = B
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	af = aQ
	aX = B
	N = aR
	G = aS
	g = aT
x:
	cv = m.G1
	if cv == 0 {
		goto y
	}
	I = af
	e = N
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	S = G
B:
	cJ = m.G1
	a4 = 0
	if base.B2i32(cJ == a4)|base.B2i32(f == a4) != 0 {
		goto C
	}
	aj = I
D:
	dd = m.G1
	if dd == 0 {
		au = C
		c = aj
		v = S
		goto E
	}
	ba = aj
	U = S
F:
	de = m.G1
	if de == 0 {
		goto G
	}
	J = C
	K = ba
H:
	dh = m.G1
	if J != 0 {
		goto I
	}
	bb = 1
J:
	if bb != 0 {
		goto K
	}
	ak = K
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	bx = U
N:
	au = J
	c = ak
	v = bx
E:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	X = au
P:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	ed = m.G1
	if ed != 0 {
		goto S
	}
	j = base.B2i32(E != 3281)
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	Y = j
	av = v
V:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	aw = av
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
Z:
	h = Y
	i = aw
c:
	el = m.G1
	if L != 0 {
		goto aa
	}
	bz = 1
ab:
	if bz == 0 {
		aH = d
		aI = c
		goto j
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	aa = d
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	aG = aa
af:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ac = c
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	ad = aG
aj:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	aH = ad
	aI = ac
j:
	fi = m.G1
	if fi == 0 {
		goto am
	}
	aJ = aH
	aK = h
	aL = aI
	aM = e
	aN = i
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	fN = m.G1
	if fN == 0 {
		goto aq
	}
	b1 = aJ
	b2 = aK
	b3 = aL
	b4 = aM
	b5 = aN
ar:
	fO = m.G1
	if fO == 0 {
		goto as
	}
	aP = b1
at:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
s:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	d = cb
	C = cc
	E = cd
	F = ce
	L = cf
	aQ = cg
	aR = cj
	aS = ci
	aT = ch
	goto t
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = q
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 36
	m.StepsLeft = b
	return
u:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	f = cq
	goto v
w:
	cs = m.G0
	aU = cs - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	cu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = ct + cu<<2
	af = aV
	aX = base.B2i32(uint32(aW) <= uint32(aV))
	N = 0
	G = aW
	g = aU
	goto x
y:
	if aX != 0 {
		ai = N
		goto k
	}
	O = af
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cw&128 == 0 {
		goto ay
	}
	aY = O + 28
	if uint32(aY) < uint32(G) {
		O = aY
		goto ax
	}
	ai = N
k:
	I = base.B2i32(L == 0)
	e = ai
	goto z
ay:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx&2 == 0 {
		goto az
	}
	a1 = P
aA:
	y = 0
	H = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if H == y {
		s = y
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	switch int32(uint32(cC)>>12)&31 - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		s = y
	case 5:
		goto aD
	}
b:
	D = s
f:
	if D == 0 {
		aJ = d
		aK = C
		aL = O
		aM = D
		aN = G
		goto an
	}
	ai = D
	goto k
az:
	ag = P
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ag-8)))
	if Q == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch int32(uint32(cy)>>12)&31 - 1 {
	case 0:
		s = Q
		goto b
	default:
	case 5:
		goto aF
	}
g:
	cA = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	ah = cA & -4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cB&2 == 0 {
		ag = ah
		goto aE
	}
	a1 = ah
	goto aA
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cz&15 != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if a0 != 0 {
		s = a0
		goto b
	}
	goto g
aC:
	R = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if R == 0 {
		s = y
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(cF)>>12)&31 - 1 {
	case 0:
		goto aG
	default:
		s = y
		goto b
	case 5:
		goto aH
	}
aB:
	D = H
	goto f
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(H+8)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cD&15 != 0 {
		s = y
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	D = cE
	goto f
aG:
	s = R
	goto b
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cG&15 != 0 {
		s = y
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	D = cH
	goto f
A:
	if I != 0 {
		ba = I
		U = G
		goto F
	}
	S = 1
	goto B
C:
	cK = m.G1
	if cK == 2 {
		goto aI
	}
	T = C
aJ:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aK
	}
	a5 = 0
aL:
	if base.B2i32(cR == 0)|base.B2i32(a5 == 0) != 0 {
		goto aM
	}
	a7 = T
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dc = m.G1
	if dc == 1 {
		k = d
		l = C
		n = I
		o = e
		p = S
		q = 0
		goto a
	}
	aj = a9
	goto D
aI:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	T = cQ
	goto aJ
aP:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a8
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = T
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a8
	a9 = 0
	goto l
aK:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a5 = cY
	goto aL
aM:
	a6 = 1
	m.StepsLeft = b - 1
	cZ = Fn4449(m, T, a6, 10)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a6 {
		goto aP
	}
	a7 = cZ
	goto aN
aO:
	a9 = a7
	goto l
G:
	df = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	J = base.B2i32(dg&32 == 0)
	K = df
	goto H
I:
	bb = dh
	goto J
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 1) != 0 {
		goto aQ
	}
	bi = K
aR:
	ak = bi
	goto L
aQ:
	dj = m.G1
	if dj == 2 {
		goto aS
	}
	V = K
aT:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto aU
	}
	bc = 0
aV:
	if base.B2i32(dq == 0)|base.B2i32(bc == 0) != 0 {
		goto aW
	}
	be = V
aX:
	dA = m.G1
	if dA == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = 1
	dL = m.G1
	if dL == bh {
		k = d
		l = J
		n = K
		o = e
		p = U
		q = bh
		goto a
	}
	bi = bg
	goto aR
aS:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	V = dp
	goto aT
aZ:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bf
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = V
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bf
	bg = 0
	goto m
aU:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aV
aW:
	bd = 1
	m.StepsLeft = b - 1
	dy = Fn4449(m, V, bd, 10)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bd {
		goto aZ
	}
	be = dy
	goto aX
aY:
	bg = be
	goto m
M:
	dN = m.G1
	if dN == 2 {
		goto a0
	}
	bj = 0
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
a3:
	d1 = m.G1
	bu = 0
	if base.B2i32(d1 == bu)|base.B2i32(bj == bu) != 0 {
		goto a4
	}
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d9 = m.G1
	if d9 == 1 {
		k = d
		l = J
		n = ak
		o = e
		p = U
		q = 2
		goto a
	}
	bx = bw
	goto N
a7:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bv
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	bw = 0
	goto n
a0:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bj = dT
	goto a1
a2:
	al = *(*int32)(unsafe.Add(a, uint32(d+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = bk & 128
	if bl != 0 {
		goto a8
	}
	ao = am
	bo = bk
a9:
	if bo&2 == 0 {
		goto ba
	}
	bp = ao
bb:
	z = 1
	W = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	if W == 0 {
		u = z
		goto d
	}
	if W&3 != 0 {
		u = z
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if bq&31 != 26 {
		u = z
		goto d
	}
	switch int32(uint32(bq)>>12)&31 - 1 {
	case 0:
		goto h
	case 1:
		goto bc
	default:
		u = z
	}
d:
	bw = u
	goto n
a8:
	an = al + 44
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn&128 != 0 {
		an = an + 28
		goto bd
	}
	ao = bm
	bo = bn
	goto a9
h:
	if bl != 0 {
		goto be
	}
	bs = am
bf:
	m.StepsLeft = b - 1
	bt = Fn10859(m, bs)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto a3
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+16))))
	u = d0 & 7
	goto d
ba:
	ap = ao
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap-8)))
	if aq == 0 {
		goto o
	}
	if aq&3 != 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if dV&127007 == 4122 {
		goto h
	}
o:
	dW = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	ar = dW & -4
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dX&2 == 0 {
		ap = ar
		goto bg
	}
	bp = ar
	goto bb
bc:
	as = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if as == 0 {
		u = z
		goto d
	}
	if as&3 != 0 {
		u = z
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(as)))
	if dY&127007 != 4122 {
		u = z
		goto d
	}
	goto h
be:
	at = al + 44
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dZ&128 != 0 {
		at = at + 28
		goto bh
	}
	bs = br
	goto bf
a4:
	bv = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25272778, bv)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto a7
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if c == 2 {
		b1 = d
		b2 = au
		b3 = c
		b4 = e
		b5 = v
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	X = g + 4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn10966(m, c, E, 0, X, v)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = d
		l = X
		n = c
		o = e
		p = v
		q = 3
		goto a
	}
	goto R
S:
	j = X
	goto T
U:
	if j != 0 {
		h = j
		i = v
		goto c
	}
	if c == 0 {
		h = j
		i = v
		goto c
	}
	if c&3 != 0 {
		h = j
		i = v
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 2 {
		h = j
		i = A
		goto c
	}
	by = 8194
	if A&by == by {
		h = j
		i = A
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if ef&16 != 0 {
		h = j
		i = A
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if eg != 2131 {
		h = j
		i = A
		goto c
	}
	Y = c + 90
	av = A
	goto V
W:
	m.StepsLeft = b - 1
	ei = Fn7181(m, c, F)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		k = d
		l = Y
		n = c
		o = e
		p = av
		q = 4
		goto a
	}
	aw = ei
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aw)
	goto Z
aa:
	bz = el
	goto ab
ac:
	en = m.G1
	if en == 2 {
		goto bi
	}
	bA = 0
bj:
	eu = m.G1
	if eu == 0 {
		goto bk
	}
bl:
	eB = m.G1
	bL = 0
	if base.B2i32(eB == bL)|base.B2i32(bA == bL) != 0 {
		goto bm
	}
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eJ = m.G1
	if eJ == 1 {
		k = d
		l = h
		n = c
		o = e
		p = i
		q = 5
		goto a
	}
	aa = bN
	goto ad
bp:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bM
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	bN = 0
	goto p
bi:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bA = et
	goto bj
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(ay)))
	bC = bB & 128
	if bC != 0 {
		goto bq
	}
	aA = ay
	bF = bB
br:
	if bF&2 == 0 {
		goto bs
	}
	bG = aA
bt:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(bG-8)))
	if Z == w {
		x = w
		goto e
	}
	if Z&3 != 0 {
		x = w
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bH&31 != 26 {
		x = w
		goto e
	}
	switch int32(uint32(bH)>>12)&31 - 1 {
	case 0:
		goto i
	case 1:
		goto bu
	default:
		x = w
	}
e:
	bN = x
	goto p
bq:
	az = ax + 44
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(az)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE&128 != 0 {
		az = az + 28
		goto bv
	}
	aA = bD
	bF = bE
	goto br
i:
	if bC != 0 {
		goto bw
	}
	bJ = ay
bx:
	m.StepsLeft = b - 1
	bK = Fn10859(m, bJ)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto bl
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bK+16))))
	x = int32(uint32(eA)>>3) & 1
	goto e
bs:
	aB = aA
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB-8)))
	if aC == 0 {
		goto q
	}
	if aC&3 != 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ev&127007 == 4122 {
		goto i
	}
q:
	ew = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	aD = ew & -4
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ex&2 == 0 {
		aB = aD
		goto by
	}
	bG = aD
	goto bt
bu:
	aE = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aE == 0 {
		x = w
		goto e
	}
	if aE&3 != 0 {
		x = w
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ey&127007 != 4122 {
		x = w
		goto e
	}
	goto i
bw:
	aF = ax + 44
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ez&128 != 0 {
		aF = aF + 28
		goto bz
	}
	bJ = bI
	goto bx
bm:
	bM = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25272778, bM)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bp
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bO = base.B2i32(aa == 0)
	if aa == 0 {
		aH = bO
		aI = c
		goto j
	}
	aG = bO
	goto af
ag:
	eM = m.G1
	if eM == 2 {
		goto bA
	}
	ab = c
bB:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto bC
	}
	bP = 0
bD:
	if base.B2i32(eT == 0)|base.B2i32(bP == 0) != 0 {
		goto bE
	}
	bR = ab
bF:
	e3 = m.G1
	if e3 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fe = m.G1
	if fe == 1 {
		k = aG
		l = h
		n = c
		o = e
		p = i
		q = 6
		goto a
	}
	ac = bT
	goto ah
bA:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ab = eS
	goto bB
bH:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bS
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = ab
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bS
	bT = 0
	goto r
bC:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bP = e0
	goto bD
bE:
	bQ = 1
	m.StepsLeft = b - 1
	e1 = Fn4449(m, ab, bQ, 10)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == bQ {
		goto bH
	}
	bR = e1
	goto bF
bG:
	bT = bR
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	ad = g + 4
	goto aj
ak:
	bU = 1
	m.StepsLeft = b - 1
	Fn10966(m, ac, E, 0, ad, bU)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == bU {
		k = ad
		l = h
		n = ac
		o = e
		p = i
		q = 7
		goto a
	}
	goto al
am:
	m.G0 = g + 16
	m.StepsLeft = b
	return
ao:
	bV = 0
	fk = m.G1
	if fk == 2 {
		goto bI
	}
	aO = 25272778
	ae = bV
bJ:
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	bX = bV
bL:
	fy = m.G1
	if fy == 0 {
		goto bM
	}
bN:
	fA = m.G1
	bZ = 0
	if base.B2i32(fA == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bO
	}
bP:
	fC = m.G1
	if fC == 0 {
		goto bQ
	}
bR:
	fM = m.G1
	if fM == 1 {
		k = aJ
		l = aK
		n = aL
		o = aM
		p = aN
		q = 8
		goto a
	}
	goto ap
bI:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bW)))
	fq = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aO = fp
	ae = fq
	goto bJ
bS:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ae
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	goto bR
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bX = fx
	goto bL
bM:
	fz = m.G0
	bY = fz - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = ae
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5111(m, aO, ae)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fP = *(*int32)(unsafe.Add(a, _consts[108]))
	aP = fP
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, aP, 25282486, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = aP
		l = b2
		n = b3
		o = b4
		p = b5
		q = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cP, cQ, cR, cS, cT, j, cU, cV, cW, cX, cY, cZ, c0, c1, c int32
	var e, B, C, g, by, bz, aH, c2, c3, c4, c5, c6, c7, c8, h, c9 int32
	var da, U, db, dc, V, d, dd, de, df, bA, W, aI, dg, bB, aJ, dh int32
	var di, dj, dk, dl, dm, dn, f, do, dp, dq, dr, ds, dt, du, X, dv int32
	var aK, dw, bC, bD, bE, dx, dy, bF, Y, dz, bG, dA, dB, Z, dC, bH int32
	var dD, dE, aa, dF, bI, dG, dH, aL, aM, dI, dJ, dK, dL, dM, bJ, dN int32
	var dO, dP, dQ, dR, dS, bK, aN, dT, dU, ab, dV, ac, dW, G, dX, dY int32
	var dZ, d0, d1, ad, d2, d3, d4, d5, ae, bL, bM, bN, d6, d7, d8, d9 int32
	var ea, eb, ec, bO, ed, ee, aO, bP, bQ, bR, bS, bT, ef, af, eg, bU int32
	var ag, bV, ah, eh, bW, ei, bX, bY, bZ, b0, b1, ej, aP, aQ, ek, b2 int32
	var aR, el, em, en, eo, ep, eq, er, es, ai, et, eu, ev, b3, ew, b4 int32
	var ex, b5, ey, aj, ak, z, ez, b6, eA, eB, i, eC, eD, b7, k, eE int32
	var b8, eF, eG, aS, eH, b9, eI, ca, al, am, eJ, an, eK, ao, eL, eM int32
	var eN, eO, eP, H, eQ, eR, eS, eT, eU, I, D, cb, cc, aT, eV, eW int32
	var eX, eY, eZ, e0, e1, ap, e2, e3, cd, e4, e5, aU, l, e6, aq, e7 int32
	var ce, e8, e9, ar, fa, fb, as, fc, fd, cf, fe, aV, ff, fg, fh, aW int32
	var aX, aY, fi, cg, fj, fk, fl, aZ, a0, a1, a2, a3, fm, fn, fo, fp int32
	var fq, fr, J, fs, ft, fu, fv, ch, fw, ci, at, au, fx, fy, av, fz int32
	var fA, fB, fC, fD, K, fE, fF, fG, fH, fI, L, E, cj, ck, a4, fJ int32
	var fK, fL, fM, fN, fO, fP, aw, fQ, fR, cl, fS, fT, a5, n, fU, ax int32
	var fV, cm, fW, fX, ay, fY, fZ, az, f0, f1, cn, f2, a6, f3, f4, f5 int32
	var a7, a8, a9, f6, co, f7, f8, f9, ba, bb, bc, bd, be, ga, gb, gc int32
	var gd, ge, gf, N, gg, gh, gi, gj, gk, cp, bf, aA, gl, cq, cr, cs int32
	var o, A, p, ct, gm, O, gn, gp, cu, gq, aB, aC, gr, bg, gs, gt int32
	var gu, gv, gw, bh, gx, gy, gz, aD, cv, cw, gA, gB, gC, gD, gE, gF int32
	var gG, bi, gH, gI, cx, cy, gJ, aE, F, gK, cz, gL, gM, bj, gN, gO int32
	var gP, gQ, cA, gR, gS, cB, cC, gT, gU, gV, gW, gX, gY, bk, gZ, g0 int32
	var g1, g2, g3, g4, aF, P, Q, R, g5, g6, g7, bl, g8, aG, g9, cD int32
	var ha, bm, hb, hc, hd, he, hf, bn, hg, hh, hi, S, cE, cF, hj, hk int32
	var hl, hm, hn, ho, hp, bo, hq, bp, hr, hs, bq, ht, br, bs, hu, cG int32
	var cH, hv, hw, bt, hx, hy, hz, cI, hA, cJ, cK, hB, hC, hD, hE, hF int32
	var hG, bu, hH, hI, hJ, hK, hL, hM, cL, hN, hO, cM, cN, bv, bw, bx int32
	var hP, cO, hQ, hR, hS, q, r, s, t, u, v, w, x, hT, hU, hV int32
	var hW, hX, hY, y, hZ, h0, h1 int32
	_, _, _, _ = fj, f7, hz, hQ
	T = 0
	cP = m.G1
	if cP == 2 {
		goto w
	}
	c = l0
	e = l1
	B = l2
	C = l3
	g = l4
	by = T
	bz = T
	aH = T
x:
	c2 = m.G1
	if c2 == 2 {
		goto y
	}
	h = T
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	V = by
	d = bz
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	W = V
	aI = aH
D:
	dg = m.G1
	bB = 0
	if base.B2i32(dg == bB)|base.B2i32(h == bB) != 0 {
		goto E
	}
F:
	bK = W
	aN = aI
G:
	dT = m.G1
	if dT == 0 {
		goto H
	}
	ab = bK
I:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	ac = ab
K:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
M:
	b4 = ac
N:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	aj = B
	ak = b4
	z = aN
P:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	i = ak
R:
	eC = m.G1
	if eC == 0 {
		goto S
	}
	al = aj
	am = C
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	an = al
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
X:
	ch = an
Y:
	fw = m.G1
	if fw == 0 {
		goto Z
	}
	at = ch
	au = am
aa:
	fx = m.G1
	if fx == 0 {
		goto ab
	}
ac:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
g:
	gk = m.G1
	if gk == 0 {
		goto ae
	}
	bf = at
	aA = au
af:
	gl = m.G1
	if gl == 0 {
		goto ag
	}
	cr = aA
	cs = g
ah:
	o = bf
	A = cr
	p = cs
	ct = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	aB = o
	aC = ct
ak:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	aF = aB
	P = A
	Q = p
	R = aC
c:
	g5 = m.G1
	if g5 == 0 {
		goto ao
	}
	bl = aF
ap:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	aG = bl
ar:
	g9 = m.G1
	if aG != 0 {
		goto as
	}
	cD = 1
at:
	if cD != 0 {
		goto au
	}
av:
	hL = m.G1
	if hL == 0 {
		goto aw
	}
	bv = c
	bw = e
	bx = aG
ax:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 7) != 0 {
		goto ay
	}
h:
	hS = m.G1
	if hS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cU
	e = c1
	B = cV
	C = cW
	g = cX
	by = cY
	bz = cZ
	aH = c0
	goto x
a:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = x
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = w
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 32
	m.StepsLeft = b
	return 0
y:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = c8
	goto z
A:
	da = m.G0
	U = da - 48
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	V = base.B2i32(dc&15 == 11)
	d = U
	goto B
C:
	if V != 0 {
		bK = V
		aN = aH
		goto G
	}
	de = *(*int32)(unsafe.Add(a, _consts[45]))
	df = base.B2i32(c == 2)
	if c == 2 {
		goto aA
	}
	bA = c
aB:
	W = bA
	aI = df
	goto D
aA:
	bA = de
	goto aB
E:
	aJ = 0
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	f = W
aD:
	do = m.G1
	if do == 2 {
		goto aE
	}
	X = aJ
aF:
	dv = m.G1
	if dv != 0 {
		goto aG
	}
	aK = base.B2i32(f == 0)
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	bD = aK
	bE = aJ
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
	Y = f
aL:
	dz = m.G1
	bG = 0
	if base.B2i32(dz == bG)|base.B2i32(X == bG) != 0 {
		goto aM
	}
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	Z = Y
aP:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
aR:
	dE = m.G1
	if dE == 0 {
		goto i
	}
	aa = Z
j:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(X == 2) != 0 {
		goto aS
	}
aT:
	dH = m.G1
	if dH == 0 {
		goto aU
	}
i:
	dS = m.G1
	if dS == 1 {
		q = c
		r = e
		s = B
		t = C
		u = g
		v = W
		w = aI
		x = 0
		goto a
	}
	goto F
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	f = dn
	goto aD
d:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aM
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bJ
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aL
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bJ
	goto i
aE:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	X = du
	goto aF
aG:
	aK = aJ
	goto aH
aI:
	if aK != 0 {
		aa = f
		goto j
	}
	if f&3 != 0 {
		aa = f
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	bD = bC
	bE = base.B2i32(bC&2048 == 0)
	goto aJ
aK:
	if bE != 0 {
		Z = f
		goto aP
	}
	if bD&8223 == 8194 {
		goto aV
	}
	bF = f
aW:
	Y = bF
	goto aL
aV:
	dy = *(*int32)(unsafe.Add(a, uint32(f+68)))
	bF = dy
	goto aW
aM:
	m.StepsLeft = b - 1
	Fn5227(m, Y)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aL = Y
		aM = 0
		goto d
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4410(m, Z)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dD = m.G1
	if dD == bH {
		aL = Z
		aM = bH
		goto d
	}
	goto aR
aS:
	bI = 2
	m.StepsLeft = b - 1
	Fn5086(m, aa, bI)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aL = aa
		aM = bI
		goto d
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dU = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = dU
	goto I
J:
	if ab != 0 {
		b4 = ab
		goto N
	}
	ac = d + 44
	goto K
L:
	G = 0
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	ae = ac
	bL = G
	bM = G
	bN = G
aY:
	d6 = m.G1
	if d6 == 2 {
		goto aZ
	}
	bO = G
a0:
	ed = m.G1
	if ed == 0 {
		goto a1
	}
	bU = G
	ag = bL
	bV = bM
	ah = bN
a2:
	eh = m.G1
	if eh == 0 {
		goto a3
	}
	aQ = bV
a4:
	ek = m.G1
	b2 = 0
	if base.B2i32(ek == b2)|base.B2i32(bO == b2) != 0 {
		goto a5
	}
k:
	em = m.G1
	if em == 0 {
		goto a6
	}
l:
	b3 = 1
	ew = m.G1
	if ew == b3 {
		q = c
		r = e
		s = B
		t = C
		u = g
		v = ac
		w = aN
		x = b3
		goto a
	}
	goto M
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 16
	d1 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = d2
	bL = d5
	bM = d3
	bN = d4
	goto aY
a7:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aR
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto l
aZ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bO = ec
	goto a0
a1:
	ee = m.G0
	aO = ee - 16
	m.G0 = aO
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if bQ != 0 {
		af = bQ
		goto m
	}
	m.StepsLeft = b - 1
	bR = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bR
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	if bT == bS {
		af = bS
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	af = ef
m:
	eg = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	bU = base.B2i32(af != eg)
	ag = aO
	bV = af
	ah = bP
	goto a2
a3:
	if bU == 0 {
		goto a8
	}
	bY = *(*int32)(unsafe.Add(a, _consts[34]))
	if bY != 0 {
		aP = bY
		goto n
	}
	m.StepsLeft = b - 1
	bZ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		aP = b0
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	aP = ej
n:
	aQ = aP
	goto a4
a8:
	bW = ah + 48
	ei = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = ei + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	goto k
a5:
	aR = 0
	m.StepsLeft = b - 1
	Fn11488(m, aQ, ah, aR, aR, ae)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a7
	}
	goto k
a6:
	m.G0 = ag + 16
	goto l
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aj = b5
	ak = ey & 15
	z = d + 32
	goto P
Q:
	b6 = 0
	m.StepsLeft = b - 1
	eA = Fn10967(m, c, e, g, C, ak, aj, b6, b6, z)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		q = c
		r = e
		s = aj
		t = C
		u = g
		v = ak
		w = z
		x = 2
		goto a
	}
	i = eA
	goto R
S:
	eD = *(*int32)(unsafe.Add(a, _consts[34]))
	if eD == 0 {
		goto a9
	}
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = ca
	am = base.B2i32(ca == 0)
	goto T
a9:
	b7 = 44
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	eE = *(*int32)(unsafe.Add(a, uint32(k+184)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k+b7)))
	if eE != b8 {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k+188)))
	eG = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if eF != eG {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10103(m, k, b8)
	a = m.M
	b = m.StepsLeft
o:
	aS = k + 48
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	b9 = eH - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = b9
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = b9
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eI == 0 {
		goto bb
	}
bc:
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, k+40)
	a = m.M
	b = m.StepsLeft
	goto bc
U:
	if am != 0 {
		ch = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	an = d + 16
	goto V
W:
	ao = 0
	eL = m.G1
	if eL == 2 {
		goto bd
	}
	I = 25388531
	D = an
	cb = ao
	cc = ao
	aT = ao
be:
	eV = m.G1
	if eV == 2 {
		goto bf
	}
	ap = ao
bg:
	e2 = m.G1
	if e2 == 0 {
		goto bh
	}
	aU = cb
	l = cc
bi:
	e6 = m.G1
	if e6 == 0 {
		goto bj
	}
	aq = aU
bk:
	e7 = m.G1
	ce = 0
	if base.B2i32(e7 == ce)|base.B2i32(ap == ce) != 0 {
		goto bl
	}
	ar = aq
bm:
	fa = m.G1
	if fa == 0 {
		goto bn
	}
	as = aT
bo:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ap == 1) != 0 {
		goto bp
	}
	aV = D
bq:
	ff = m.G1
	if ff == 0 {
		goto br
	}
	aW = I
	aX = aV
	aY = ar
bs:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(ap == 2) != 0 {
		goto bt
	}
p:
	fl = m.G1
	if fl == 0 {
		goto bu
	}
q:
	fv = m.G1
	if fv == 1 {
		q = c
		r = e
		s = an
		t = am
		u = g
		v = i
		w = z
		x = 3
		goto a
	}
	goto X
bd:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	eR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = eQ
	D = eU
	cb = eR
	cc = eS
	aT = eT
	goto be
e:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = a3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a2
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto q
bf:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ap = e1
	goto bg
bh:
	e3 = m.G0
	cd = e3 - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	e4 = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aU = base.B2i32(e5&-3 == 0)
	l = cd
	goto bi
bj:
	if aU != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	aq = l + 8
	goto bk
bl:
	m.StepsLeft = b - 1
	e8 = Fn11149(m, aq)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		aZ = I
		a0 = D
		a1 = aq
		a2 = aT
		a3 = 0
		goto e
	}
	ar = e8
	goto bm
bn:
	fb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = fb
	goto bo
bp:
	m.StepsLeft = b - 1
	fd = Fn5091(m, 0, ar, as, I, D)
	a = m.M
	b = m.StepsLeft
	cf = 1
	fe = m.G1
	if fe == cf {
		aZ = I
		a0 = D
		a1 = ar
		a2 = as
		a3 = cf
		goto e
	}
	aV = fd
	goto bq
br:
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aV
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = fg
	aX = fh
	aY = l + 12
	goto bs
bt:
	cg = 1
	m.StepsLeft = b - 1
	fj = Fn11004(m, aW, aX, cg, aY)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cg {
		aZ = aW
		a0 = aX
		a1 = aY
		a2 = as
		a3 = 2
		goto e
	}
	goto p
bu:
	m.G0 = l + 16
	goto q
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+36))
	at = ci
	au = base.B2i32(ci == 0)
	goto aa
ab:
	if au != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	goto ac
ad:
	av = 0
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	L = 25388531
	E = d
	cj = av
	ck = av
	a4 = av
bw:
	fJ = m.G1
	if fJ == 2 {
		goto bx
	}
	aw = av
by:
	fQ = m.G1
	if fQ == 0 {
		goto bz
	}
	a5 = cj
	n = ck
bA:
	fU = m.G1
	if fU == 0 {
		goto bB
	}
	ax = a5
bC:
	fV = m.G1
	cm = 0
	if base.B2i32(fV == cm)|base.B2i32(aw == cm) != 0 {
		goto bD
	}
	ay = ax
bE:
	fY = m.G1
	if fY == 0 {
		goto bF
	}
	az = a4
bG:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(aw == 1) != 0 {
		goto bH
	}
	a6 = E
bI:
	f3 = m.G1
	if f3 == 0 {
		goto bJ
	}
	a7 = L
	a8 = a6
	a9 = ay
bK:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(aw == 2) != 0 {
		goto bL
	}
r:
	f9 = m.G1
	if f9 == 0 {
		goto bM
	}
s:
	gj = m.G1
	if gj == 1 {
		q = c
		r = e
		s = at
		t = au
		u = g
		v = i
		w = z
		x = 4
		goto a
	}
	goto g
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 20
	fD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	fF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = fE
	E = fI
	cj = fF
	ck = fG
	a4 = fH
	goto bw
f:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = be
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bd
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 20
	goto s
bx:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	aw = fP
	goto by
bz:
	fR = m.G0
	cl = fR - 16
	m.G0 = cl
	m.StepsLeft = b - 1
	fS = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a5 = base.B2i32(fT == 2)
	n = cl
	goto bA
bB:
	if a5 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	ax = n + 8
	goto bC
bD:
	m.StepsLeft = b - 1
	fW = Fn11149(m, ax)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ba = L
		bb = E
		bc = ax
		bd = a4
		be = 0
		goto f
	}
	ay = fW
	goto bE
bF:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = fZ
	goto bG
bH:
	m.StepsLeft = b - 1
	f1 = Fn5091(m, 0, ay, az, L, E)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f2 = m.G1
	if f2 == cn {
		ba = L
		bb = E
		bc = ay
		bd = az
		be = cn
		goto f
	}
	a6 = f1
	goto bI
bJ:
	f4 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a6
	f5 = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = f4
	a8 = f5
	a9 = n + 12
	goto bK
bL:
	co = 1
	m.StepsLeft = b - 1
	f7 = Fn11004(m, a7, a8, co, a9)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == co {
		ba = a7
		bb = a8
		bc = a9
		bd = az
		be = 2
		goto f
	}
	goto r
bM:
	m.G0 = n + 16
	goto s
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bf = cp
	aA = base.B2i32(cp == 0)
	goto af
ag:
	if aA != 0 {
		aF = bf
		P = aA
		Q = g
		R = z
		goto c
	}
	cq = 0
	cr = cq
	cs = cq
	goto ah
aj:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O&8192 == 0 {
		goto bN
	}
	if uint32(int32(uint32(O)>>15)&127) <= uint32(p) {
		aF = o
		P = A
		Q = p
		R = O
		goto c
	}
	cu = o + 12
bO:
	gq = *(*int32)(unsafe.Add(a, uint32(cu+A)))
	aB = gq
	aC = O
	goto ak
bN:
	gn = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if gn <= p {
		aF = o
		P = A
		Q = p
		R = O
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cu = gp
	goto bO
al:
	bg = 0
	gs = m.G1
	if gs == 2 {
		goto bP
	}
	aD = aB
	cv = bg
	cw = bg
bQ:
	gA = m.G1
	if gA == 2 {
		goto bR
	}
	bi = bg
bS:
	gH = m.G1
	if gH == 0 {
		goto bT
	}
	aE = cv
	F = cw
bU:
	gK = m.G1
	cz = 0
	if base.B2i32(gK == cz)|base.B2i32(bi == cz) != 0 {
		goto bV
	}
	bj = aE
bW:
	gN = m.G1
	if gN == 0 {
		goto bX
	}
bY:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bi == 1) != 0 {
		goto bZ
	}
b0:
	gS = m.G1
	if gS == 0 {
		goto b1
	}
t:
	g2 = m.G1
	if g2 == 1 {
		q = c
		r = e
		s = aB
		t = A
		u = p
		v = i
		w = aC
		x = 5
		goto a
	}
	goto am
bP:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bh)))
	gy = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aD = gx
	cv = gz
	cw = gy
	goto bQ
u:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cC
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aD
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cB
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 12
	goto t
bR:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bi = gG
	goto bS
bT:
	gI = m.G0
	cx = 16
	cy = gI - cx
	m.G0 = cy
	gJ = *(*int32)(unsafe.Add(a, uint32(aD+cx)))
	aE = gJ
	F = cy
	goto bU
bV:
	m.StepsLeft = b - 1
	gL = Fn10622(m, aE)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		cB = aE
		cC = 0
		goto u
	}
	bj = gL
	goto bW
bX:
	gO = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	m.StepsLeft = b - 1
	gP = Fn10007(m, gO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5099(m, 3, 25195136, F)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gR = m.G1
	if gR == cA {
		cB = bj
		cC = cA
		goto u
	}
	goto b0
b1:
	m.G0 = F + 16
	goto t
an:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = g4
	A = A + 4
	p = p + 1
	ct = aC
	goto ai
ao:
	g6 = *(*int32)(unsafe.Add(a, _consts[37]))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+200))))
	bl = base.B2i32(g7&1 == 0)
	goto ap
aq:
	if bl != 0 {
		goto h
	}
	aG = base.B2i32(i == 0)
	goto ar
as:
	cD = g9
	goto at
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 6) != 0 {
		goto b2
	}
b3:
	goto av
b2:
	bm = 0
	hb = m.G1
	if hb == 2 {
		goto b4
	}
	S = i
	cE = bm
	cF = bm
b5:
	hj = m.G1
	if hj == 2 {
		goto b6
	}
	bo = bm
b7:
	hq = m.G1
	if hq == 0 {
		goto b8
	}
	br = cE
	bs = cF
b9:
	hu = m.G1
	cG = 0
	if base.B2i32(hu == cG)|base.B2i32(bo == cG) != 0 {
		goto ca
	}
	bt = br
cb:
	hx = m.G1
	if base.B2i32(hx == 0)&base.B2i32(S != bt) != 0 {
		goto b
	}
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(bo == 1) != 0 {
		goto cc
	}
b:
	hK = m.G1
	if hK == 1 {
		q = c
		r = e
		s = aG
		t = P
		u = Q
		v = i
		w = R
		x = 6
		goto a
	}
	goto b3
b4:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 12
	hf = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(bn)))
	hh = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	S = hg
	cE = hi
	cF = hh
	goto b5
v:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cJ
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 12
	goto b
b6:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bo = hp
	goto b7
b8:
	bp = *(*int32)(unsafe.Add(a, _consts[37]))
	hr = *(*int32)(unsafe.Add(a, uint32(bp+560)))
	if hr&-3 == 0 {
		goto b
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bp+572))))
	if hs&4 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp+568)))
	ht = base.B2i32(bq&-3 == 0)
	if bq&-3 == 0 {
		goto b
	}
	br = ht
	bs = bq
	goto b9
ca:
	cH = 0
	m.StepsLeft = b - 1
	hv = Fn10326(m, S, cH)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		cJ = br
		cK = cH
		goto v
	}
	bt = hv
	goto cb
cc:
	m.StepsLeft = b - 1
	hz = Fn6037(m, bs, S, 6)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hA = m.G1
	if hA == cI {
		cJ = bt
		cK = cI
		goto v
	}
	goto b
aw:
	if e&1 != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	hM = Fn10005(m, e)
	a = m.M
	b = m.StepsLeft
	cL = hM
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cL
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if hN&8223 == 8194 {
		goto cf
	}
	cM = 2977
	cN = c
cg:
	bv = cN
	bw = d + 44
	bx = cM
	goto ax
cd:
	cL = e<<8 | 14
	goto ce
cf:
	hO = *(*int32)(unsafe.Add(a, uint32(c+68)))
	cM = 2993
	cN = hO
	goto cg
ay:
	cO = 1
	m.StepsLeft = b - 1
	hQ = Fn10969(m, bv, bx, cO, bw)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == cO {
		q = bv
		r = bw
		s = bx
		t = P
		u = Q
		v = i
		w = R
		x = 7
		goto a
	}
	goto h
az:
	m.G0 = d + 48
	m.StepsLeft = b
	return i
}
func Fn11145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a3, a4, a5, a6, a7, d, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, T, C, e, as, at, au, av, aw, U, aj, bi, bj, bk, bl, bm int32
	var bn, bo, w, bp, bq, ax, ay, D, az, E, br, ak, aA, aB, aC, bs int32
	var aD, aE, t, V, x, al, i, bt, aF, aG, bu, bv, c, bw, W, bx int32
	var y, aH, aI, X, by, F, Y, G, bz, aJ, bA, bB, bC, bD, bE, Z int32
	var bF, bG, bH, bI, aa, ab, ac, aK, bJ, bK, bL, bM, bN, bO, bP, am int32
	var bQ, bR, ad, an, bS, aL, bT, bU, u, bV, ao, bW, bX, bY, aM, bZ int32
	var b0, aN, aO, aP, b1, b2, b3, b4, b5, b6, ae, b7, b8, b9, aQ, aR int32
	var ca, H, cb, cc, af, cd, ce, cf, ap, cg, z, aq, A, f, g, ag int32
	var ch, ah, ci, v, cj, ck, ai, cl, cm, I, cn, aS, J, B, co, cp int32
	var cq, j, cr, cs, ct, cu, o, aT, aU, ar, k, aV, aW, cv, aX, aY int32
	var aZ, a0, p, l, q, r, s, cw, cx, cy, cz, a1, a2, cA, K, L int32
	var N, O, P, Q, R, S, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	n = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	T = l0
	C = l1
	e = l2
	as = n
	at = n
	au = n
	av = n
	aw = n
	U = n
	aj = n
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	w = n
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	t = as
	V = at
	x = au
	al = av
	i = aw
n:
	bt = m.G1
	aF = 0
	if base.B2i32(bt == aF)|base.B2i32(w == aF) != 0 {
		goto o
	}
	c = V
p:
	bw = m.G1
	if bw != 0 {
		goto q
	}
	W = base.B2i32(c == 0)
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	F = W
	Y = U
	G = aj
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	H = t
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	af = x
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	ap = e
z:
	cg = m.G1
	if cg == 0 {
		a2 = ap
		goto A
	}
	z = ap
	aq = H
	A = af
	f = F
	g = Y
	ag = G
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	ah = aq
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	J = ah
	B = A
F:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
	j = c
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	aX = J
	aY = B
	aZ = f
	a0 = g
J:
	p = aX
	l = j
	q = aY
	r = aZ
	s = a0
a:
	cw = m.G1
	if cw == 0 {
		goto K
	}
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(w == 4) != 0 {
		goto M
	}
	a1 = z
N:
	a2 = a1
A:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 40
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	be = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = a8
	C = bh
	e = a9
	as = ba
	at = bb
	au = bc
	av = bd
	aw = be
	U = bf
	aj = bg
	goto j
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = S
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = R
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 40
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
	w = bo
	goto l
m:
	bq = m.G0
	ax = bq - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	E = D + 4
c:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	aB = base.B2i32(ak&1 == aA)
	if aB == aA {
		goto P
	}
	aC = ak + 8
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = bs
Q:
	t = br
	V = aE
	x = ay
	al = aD
	i = ax
	goto n
f:
	switch D {
	case 0:
		E = 28510708
		goto c
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if D&1 != 0 {
		goto T
	}
	az = 28512220
U:
	E = az
	goto c
S:
	E = 28510704
	goto c
R:
	E = 28510700
	goto c
T:
	az = 28510636
	goto U
P:
	aD = aB
	aE = int32(uint32(ak) >> 17)
	goto Q
o:
	aG = 0
	m.StepsLeft = b - 1
	bu = Fn10876(m, t, V, aG)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		K = e
		L = t
		N = V
		O = x
		P = al
		Q = U
		R = aj
		S = aG
		goto b
	}
	c = bu
	goto p
q:
	W = al
	goto r
s:
	if W != 0 {
		X = U
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		X = y
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH&15 == 7 {
		X = y
		goto e
	}
	aI = base.I32_extend8_s(aH)
	if aI < 0 {
		z = e
		aq = t
		A = x
		f = W
		g = y
		ag = aI
		goto B
	}
	X = y
e:
	by = *(*int32)(unsafe.Add(a, uint32(C+8)))
	F = by
	Y = X
	G = e + 4
	goto t
u:
	aJ = 0
	bA = m.G1
	if bA == 2 {
		goto V
	}
	aa = F
	ab = x
	ac = t
	aK = aJ
W:
	bJ = m.G1
	if bJ == 2 {
		goto X
	}
	am = aJ
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	ad = ab
	an = aK
aa:
	bS = m.G1
	aL = 0
	if base.B2i32(bS == aL)|base.B2i32(am == aL) != 0 {
		goto ab
	}
	u = ad
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	ao = ac
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
ag:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(am == 1) != 0 {
		goto ah
	}
d:
	b0 = m.G1
	if b0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = 1
	ca = m.G1
	if ca == aR {
		K = e
		L = t
		N = c
		O = x
		P = F
		Q = Y
		R = G
		S = aR
		goto b
	}
	H = aQ
	goto v
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bF
	ab = bI
	ac = bG
	aK = bH
	goto W
h:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aP
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = an
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aQ = 0
	goto g
X:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = bR
	an = ab + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	bT = Fn10874(m, ad, ac)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aN = ad
		aO = ac
		aP = 0
		goto h
	}
	u = bT
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = base.B2i32(aa == 0)
	goto ae
af:
	if ao != 0 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bX&64 != 0 {
		goto d
	}
	if u&3 != 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5653(m, aa, u)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bZ = m.G1
	if bZ == aM {
		aN = u
		aO = ao
		aP = aM
		goto h
	}
	goto d
ai:
	aQ = u
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	cc = *(*int32)(unsafe.Add(a, uint32(H+12)))
	af = cc
	goto x
y:
	m.StepsLeft = b - 1
	ce = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, T, C, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		K = e
		L = H
		N = c
		O = af
		P = F
		Q = Y
		R = G
		S = 2
		goto b
	}
	ap = ce
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12627994
	ah = base.B2i32(ag&16 == 0)
	goto D
E:
	if ah != 0 {
		p = ah
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if v&1 == 0 {
		goto aj
	}
	if v&256 == 0 {
		p = v
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	ai = int32(uint32(v)>>1) & 7
ak:
	cl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	I = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	if I&1 == 0 {
		goto al
	}
	aS = int32(uint32(I) >> 24)
am:
	if aS != ai {
		p = ai
		l = c
		q = I
		r = f
		s = g
		goto a
	}
	J = ai
	B = I
	goto F
aj:
	cj = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cj&8208 != 16 {
		p = v
		l = c
		q = A
		r = f
		s = g
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ai = ck
	goto ak
al:
	cn = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aS = cn
	goto am
G:
	m.StepsLeft = b - 1
	cp = Fn10878(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		K = z
		L = J
		N = c
		O = B
		P = f
		Q = g
		R = ag
		S = 3
		goto b
	}
	j = cp
	goto H
I:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if cs != 0 {
		p = J
		l = j
		q = B
		r = f
		s = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ct&64 != 0 {
		p = J
		l = j
		q = B
		r = f
		s = g
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	o = cu
	aT = B
	aU = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = o | 4194304
	if ar == o {
		p = o
		l = j
		q = aT
		r = aU
		s = ar
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = base.B2i32(o == k)
	if o == k {
		goto ao
	}
	aW = k
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	cv = base.B2i32(o != k)
	if o != k {
		o = k
		aT = k
		aU = aV
		goto an
	}
	aX = k
	aY = k
	aZ = aV
	a0 = cv
	goto J
ao:
	aW = ar
	goto ap
K:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 5008
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z+4))) = i + 8
	goto L
M:
	m.StepsLeft = b - 1
	cy = Fn10895(m, T, C, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		K = z
		L = p
		N = l
		O = q
		P = r
		Q = s
		R = ag
		S = 4
		goto b
	}
	a1 = cy
	goto N
O:
	m.G0 = i + 32
	m.StepsLeft = b
	return a2
}
func Fn11205(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ct, cu, cv, cw, cx, w, cy, cz, cA, cB, cC, cD, c, aQ, aR int32
	var q, aS, r, cE, cF, cG, cH, cI, cJ, cK, g, cL, cM, aT, cN, U int32
	var cO, V, aU, W, aV, cP, I, cQ, X, cR, cS, aW, cT, cU, cV, Y int32
	var J, cW, cX, cY, s, e, cZ, c0, c1, aX, aY, c2, c3, c4, c5, c6 int32
	var c7, c8, aZ, c9, da, db, dc, dd, de, df, a0, dg, Z, dh, a1, di int32
	var aa, dj, a2, a3, dk, dl, dm, dn, do, dp, dq, dr, ds, a4, dt, du int32
	var dv, dw, dx, dy, dz, dA, a5, dB, dC, dD, dE, dF, dG, dH, a6, dI int32
	var dJ, dK, dL, dM, dN, dO, a7, dP, dQ, ab, dR, a8, a9, dS, dT, dU int32
	var dV, dW, dX, ba, dY, dZ, d0, d1, d2, bb, d3, d4, bc, ac, bd, d5 int32
	var be, d6, d7, d8, d9, ea, eb, ec, bf, ed, ee, ef, eg, eh, ei, ej int32
	var bg, ek, el, ad, em, bh, bi, en, eo, ep, eq, er, es, et, eu, ev int32
	var bj, ew, ex, ey, ez, eA, eB, eC, ae, eD, af, eE, bk, K, eF, ag int32
	var eG, bl, eH, eI, eJ, ah, eK, bm, eL, eM, eN, eO, eP, eQ, eR, bn int32
	var eS, eT, eU, eV, eW, eX, eY, bo, eZ, e0, ai, e1, bp, bq, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, br, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var aj, fj, bs, fk, ak, fl, bt, fm, bu, al, bv, fn, bw, fo, bx, fp int32
	var by, bz, bA, fq, fr, A, fs, B, ft, bB, bC, bD, am, an, fu, ao int32
	var fv, fw, fx, fy, fz, ap, fA, fB, fC, f, bE, bF, fD, fE, fF, fG int32
	var fH, fI, fJ, aq, fK, fL, bG, fM, C, n, fN, bH, fO, bI, fP, fQ int32
	var L, fR, bJ, fS, fT, ar, as, fU, fV, bK, fW, fX, bL, bM, bN, fY int32
	var fZ, f0, f1, f2, f3, at, f4, f5, f6, f7, au, av, f8, bO, f9, bP int32
	var aw, bQ, ax, bR, N, ay, az, o, ga, bS, bT, p, bU, gb, gc, gd int32
	var ge, aA, gf, bV, aB, aC, bW, gg, D, gh, gi, O, gj, t, E, gk int32
	var gl, gm, bX, bY, F, G, gn, gp, aD, gq, bZ, u, gr, gs, gt, b0 int32
	var b1, gu, gv, gw, gx, gy, gz, H, gA, gB, gC, gD, gE, aE, gF, gG int32
	var gH, b2, b3, b4, gI, gJ, gK, gL, gM, gN, gO, b5, gP, x, b6, aF int32
	var aG, b7, aH, gQ, P, b8, gR, gS, Q, aI, aJ, gT, b9, gU, gV, ca int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, aK, g4, g5, g6, g7, g8, aL, g9 int32
	var ha, hb, hc, hd, cb, he, hf, d, aM, hg, hh, hi, hj, hk, hl, hm int32
	var cc, hn, ho, cd, hp, ce, hq, R, cf, cg, S, aN, ch, ci, hr, hs int32
	var cj, ht, ck, cl, hu, hv, T, hw, cm, aO, cn, co, aP, cp, hx, hy int32
	var hz, hA, hB, hC, hD, cq, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, cr, hT, hU, hV, hW, hX, cs, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h, i, j, k, l, h9, ia, ib, ic int32
	var id, ie, y, ig, ih, ii int32
	var z int64
	_, _, _, _, _ = cU, dk, en, gX, hY
	v = 0
	ct = m.G1
	if ct == 2 {
		goto u
	}
	c = l0
	aQ = v
	aR = v
	q = v
	aS = v
	r = v
v:
	cE = m.G1
	if cE == 2 {
		goto w
	}
	g = v
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	Y = aQ
	J = aS
z:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	s = Y
	e = aR
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
D:
	c1 = m.G1
	aX = 0
	if base.B2i32(c1 == aX)|base.B2i32(g == aX) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz != 0 {
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
H:
	d4 = m.G1
	if d4 == 0 {
		goto I
	}
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	eC = m.G1
	if eC == 0 {
		goto M
	}
	ah = s
N:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	fg = m.G1
	if fg == 0 {
		goto Q
	}
	bx = ah
R:
	fp = m.G1
	if fp == 0 {
		goto S
	}
	am = bx
	an = q
T:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	au = am
	av = an
g:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	N = au
	ay = e
	az = av
	o = r
X:
	ga = m.G1
	if N != 0 {
		goto Y
	}
	bS = 1
Z:
	if bS != 0 {
		goto aa
	}
	bY = N
	F = ay
	G = az
ab:
	gn = m.G1
	if gn == 0 {
		goto ac
	}
	u = bY
ad:
	gr = m.G1
	gs = m.G1
	if gs != 0 {
		goto ae
	}
	if u != 0 {
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	b0 = base.B2i32(gt != 1)
af:
	if b0 != 0 {
		goto ag
	}
	b1 = 1
ah:
	if b1 != 0 {
		goto ai
	}
aj:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
h:
	hI = m.G1
	if hI == 0 {
		goto al
	}
am:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
i:
	h8 = m.G1
	if h8 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cy
	aQ = cD
	aR = cC
	q = cz
	aS = cA
	r = cB
	goto v
a:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = l
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 24
	m.StepsLeft = b
	return 0
w:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g = cK
	goto x
y:
	cM = m.G0
	aT = cM - 16
	m.G0 = aT
	cN = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(cN)
	U = 0
	cO = m.G0
	V = cO - 16
	m.G0 = V
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	if aU == U {
		goto ap
	}
	I = aU
aq:
	if I != 0 {
		goto ar
	}
as:
	X = I
j:
	m.StepsLeft = b - 1
	cR = Fn5629(m, X)
	a = m.M
	b = m.StepsLeft
	aW = cR
at:
	cT = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(cT+616))) = aW
	cU = 28506088
	cV = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cV + 1
	m.G0 = V + 16
	Y = base.B2i32(c == 0)
	J = aT
	goto z
au:
	cS = *(*int32)(unsafe.Add(a, uint32(I+328)))
	aW = cS
	goto at
ap:
	m.StepsLeft = b - 1
	W = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	if W == 0 {
		X = U
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aV == 0 {
		X = U
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	I = cP
	goto aq
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[50]))
	if cQ == 0 {
		goto au
	}
	goto as
A:
	if Y != 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	s = base.B2i32(cY != 1)
	e = cX
	goto B
C:
	if s != 0 {
		bx = s
		goto R
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	Fn9431(m, c0)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	aY = 0
	c2 = m.G1
	if c2 == 2 {
		goto av
	}
	aZ = aY
aw:
	c9 = m.G1
	if c9 == 2 {
		goto ax
	}
	a0 = aY
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
	aa = aZ
aA:
	dj = m.G1
	a2 = 0
	if base.B2i32(dj == a2)|base.B2i32(a0 == a2) != 0 {
		goto aB
	}
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
k:
	dy = m.G1
	if dy == 1 {
		h = s
		i = e
		j = q
		k = r
		l = 0
		goto a
	}
	goto F
av:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aZ = c8
	goto aw
aE:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a3
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + a4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aa
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + a4
	goto k
ax:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a0 = df
	goto ay
az:
	Z = 8
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	m.StepsLeft = b - 1
	Fn5750(m, dh)
	a = m.M
	b = m.StepsLeft
	a1 = Z + 16
	if a1 != 4104 {
		Z = a1
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, _consts[51]))
	aa = di
	goto aA
aB:
	a3 = 0
	m.StepsLeft = b - 1
	dk = Fn9455(m, aa, 2204, a3)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aE
	}
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn9431(m, dn)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	a5 = 0
	dB = m.G1
	if dB == 2 {
		goto aG
	}
	a6 = a5
aH:
	dI = m.G1
	if dI == 2 {
		goto aI
	}
	a7 = a5
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	ab = a6
aL:
	dR = m.G1
	a8 = 0
	if base.B2i32(dR == a8)|base.B2i32(a7 == a8) != 0 {
		goto aM
	}
l:
	bb = 1
	d3 = m.G1
	if d3 == bb {
		h = s
		i = e
		j = q
		k = r
		l = bb
		goto a
	}
	goto H
aG:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a6 = dH
	goto aH
aN:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a9
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + ba
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ab
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + ba
	goto l
aI:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a7 = dO
	goto aJ
aK:
	dQ = *(*int32)(unsafe.Add(a, _consts[113]))
	ab = dQ
	goto aL
aM:
	a9 = 0
	m.StepsLeft = b - 1
	Fn9505(m, ab, 4688, a9)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aN
	}
	goto l
I:
	bc = *(*int32)(unsafe.Add(a, _consts[114]))
	if bc != 0 {
		goto aO
	}
aP:
	goto J
aO:
	ac = bc
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	m.StepsLeft = b - 1
	Fn5848(m, ac)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		ac = bd
		goto aQ
	}
	goto aP
K:
	be = 0
	d6 = m.G1
	if d6 == 2 {
		goto aR
	}
	bf = be
aS:
	ed = m.G1
	if ed == 2 {
		goto aT
	}
	bg = be
aU:
	ek = m.G1
	if ek == 0 {
		goto aV
	}
	ad = bf
aW:
	em = m.G1
	bh = 0
	if base.B2i32(em == bh)|base.B2i32(bg == bh) != 0 {
		goto aX
	}
aY:
	ep = m.G1
	if ep == 0 {
		goto aZ
	}
m:
	eB = m.G1
	if eB == 1 {
		h = s
		i = e
		j = q
		k = r
		l = 2
		goto a
	}
	goto L
aR:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bf = ec
	goto aS
a0:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bi
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bj
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ad
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bj
	goto m
aT:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bg = ej
	goto aU
aV:
	el = *(*int32)(unsafe.Add(a, _consts[115]))
	ad = el
	goto aW
aX:
	bi = 0
	m.StepsLeft = b - 1
	en = Fn9455(m, ad, 4915, bi)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto a0
	}
	goto aY
aZ:
	eq = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	Fn9431(m, eq)
	a = m.M
	b = m.StepsLeft
	goto m
M:
	ae = *(*int32)(unsafe.Add(a, _consts[116]))
	eD = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 5 <= uint32(af) {
		goto a1
	}
	bk = 0
a2:
	m.StepsLeft = b - 1
	Fn5847(m, eD, int32(int64(bk)+int64(int32(12)<<(uint(af)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, ae, 24)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	eF = *(*int32)(unsafe.Add(a, uint32(K+20)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if 5 <= uint32(ag) {
		goto a3
	}
	bl = 0
a4:
	m.StepsLeft = b - 1
	Fn5847(m, eF, int32(int64(bl)+int64(int32(12)<<(uint(ag)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, K, 24)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	Fn9431(m, eH)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Fn9431(m, eI)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	Fn9431(m, eJ)
	a = m.M
	b = m.StepsLeft
	ah = K
	goto N
a1:
	eE = *(*int32)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[48])))
	bk = eE << 2
	goto a2
a3:
	eG = *(*int32)(unsafe.Add(a, uint32(ag<<3)+uint32(_consts[48])))
	bl = eG << 2
	goto a4
O:
	bm = 0
	eL = m.G1
	if eL == 2 {
		goto a5
	}
	bn = bm
a6:
	eS = m.G1
	if eS == 2 {
		goto a7
	}
	bo = bm
a8:
	eZ = m.G1
	if eZ == 0 {
		goto a9
	}
	ai = bn
ba:
	e1 = m.G1
	bp = 0
	if base.B2i32(e1 == bp)|base.B2i32(bo == bp) != 0 {
		goto bb
	}
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
n:
	ff = m.G1
	if ff == 1 {
		h = ah
		i = e
		j = q
		k = r
		l = 3
		goto a
	}
	goto P
a5:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bn = eR
	goto a6
be:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bq
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + br
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + br
	goto n
a7:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bo = eY
	goto a8
a9:
	e0 = *(*int32)(unsafe.Add(a, _consts[121]))
	ai = e0
	goto ba
bb:
	bq = 0
	m.StepsLeft = b - 1
	Fn10044(m, ai, 4959, bq)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto be
	}
	goto bc
bd:
	e4 = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	Fn10036(m, e4)
	a = m.M
	b = m.StepsLeft
	goto n
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(c+664)))
	m.StepsLeft = b - 1
	Fn5750(m, fh)
	a = m.M
	b = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(c+688)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+668))))
	if 5 <= uint32(aj) {
		goto bf
	}
	bs = 0
bg:
	m.StepsLeft = b - 1
	Fn5847(m, fi, int32(int64(bs)+int64(int32(12)<<(uint(aj)%32))))
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(c+256)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+236))))
	if 5 <= uint32(ak) {
		goto bh
	}
	bt = 0
bi:
	m.StepsLeft = b - 1
	Fn5847(m, fk, int32(int64(bt)+int64(int32(12)<<(uint(ak)%32))))
	a = m.M
	b = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(c+732)))
	m.StepsLeft = b - 1
	Fn5750(m, fm)
	a = m.M
	b = m.StepsLeft
	bu = c + 692
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = int32(8) << (uint(al) % 32)
	if 5 <= uint32(al) {
		goto bj
	}
	bw = bv
bk:
	fo = *(*int32)(unsafe.Add(a, uint32(c+712)))
	m.StepsLeft = b - 1
	Fn5847(m, fo, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	au = bu
	av = q
	goto g
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(aj<<3)+uint32(_consts[48])))
	bs = fj << 2
	goto bg
bh:
	fl = *(*int32)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[48])))
	bt = fl << 2
	goto bi
bj:
	fn = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[48])))
	bw = int32(int64(fn<<2) + int64(bv))
	goto bk
S:
	by = *(*int32)(unsafe.Add(a, uint32(e+240)))
	bz = 24
	bA = *(*int32)(unsafe.Add(a, uint32(e+bz)))
	fq = *(*int32)(unsafe.Add(a, uint32(bA+bz)))
	if by != fq {
		goto bl
	}
bm:
	A = *(*int32)(unsafe.Add(a, uint32(e+24)))
	fs = base.B2i32(A == 0)
	if A == 0 {
		bC = A
		bD = fs
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = B
	ft = base.B2i32(B != A)
	if B != A {
		bC = ft
		bD = B
		goto o
	}
	bB = e + 8
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	au = bB
	av = B
	goto g
bl:
	fr = *(*int32)(unsafe.Add(a, uint32(by+96)))
	*(*int32)(unsafe.Add(a, uint32(bA+48))) = fr
	goto bm
o:
	am = bC
	an = bD
	goto T
U:
	ao = 0
	fv = m.G1
	if fv == 2 {
		goto bn
	}
	f = e
	bE = ao
	bF = ao
bo:
	fD = m.G1
	if fD == 2 {
		goto bp
	}
	aq = ao
bq:
	fK = m.G1
	if fK == 0 {
		goto br
	}
	C = bE
	n = bF
bs:
	fN = m.G1
	if fN == 0 {
		goto bt
	}
	L = f
bu:
	fR = m.G1
	bJ = 0
	if base.B2i32(fR == bJ)|base.B2i32(aq == bJ) != 0 {
		goto bv
	}
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	ar = L
	as = C
by:
	fU = m.G1
	if fU == 0 {
		goto bz
	}
bA:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(aq == 1) != 0 {
		goto bB
	}
bC:
	fX = m.G1
	if fX == 0 {
		goto bD
	}
p:
	f7 = m.G1
	if f7 == 1 {
		h = am
		i = e
		j = an
		k = r
		l = 4
		goto a
	}
	goto V
bn:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(ap)))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = fA
	bE = fC
	bF = fB
	goto bo
q:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bN
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bL
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bM
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 12
	goto p
bp:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aq = fJ
	goto bq
br:
	fL = m.G0
	bG = fL - 32
	m.G0 = bG
	m.StepsLeft = b - 1
	Fn10100(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10087(m, f+188)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(f+204)))
	C = fM
	n = bG
	goto bs
bt:
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+20)) = C
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
		L = n + 16
		goto bu
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+208)))
	if bH != 0 {
		ar = f
		as = bH
		goto by
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f+256)))
	m.StepsLeft = b - 1
	Fn5750(m, fO)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bI != 0 {
		goto bE
	}
bF:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+160))))
	if fQ&4 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5750(m, f)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = n + 32
	goto p
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(bI+36)))
	if fP == f {
		goto r
	}
	goto bF
bv:
	m.StepsLeft = b - 1
	Fn5113(m, 25354971, L)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		bL = L
		bM = C
		bN = 0
		goto q
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5113(m, 25355019, n)
	a = m.M
	b = m.StepsLeft
	bK = 1
	fW = m.G1
	if fW == bK {
		bL = ar
		bM = as
		bN = bK
		goto q
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bO = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bO != 0 {
		goto bG
	}
	bP = 0
bH:
	aw = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aw
	bQ = c + 12
	ax = c + 8
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = aw
	bR = *(*int32)(unsafe.Add(a, uint32(c+620)))
	N = base.B2i32(bR == 0)
	ay = bR
	az = bQ
	o = bP
	goto X
bG:
	f9 = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	bP = f9
	goto bH
Y:
	bS = ga
	goto Z
aa:
	bT = N
	p = ay
	bU = az
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = m.G1
	if gb == 0 {
		goto bJ
	}
	t = bT
	E = bU
bK:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 5) != 0 {
		goto bL
	}
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bX = p
bO:
	bY = t
	F = bX
	G = E
	goto ab
bJ:
	gc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(p)))
	ge = m.G0
	aA = ge - 16
	m.G0 = aA
	if p == 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, _consts[37]))
	if gf != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn12744(m, p)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = aA + 16
	t = gc
	E = gd
	goto bK
bP:
	bV = *(*int32)(unsafe.Add(a, _consts[34]))
	if bV == 0 {
		goto bQ
	}
	D = bV
bR:
	if D == 0 {
		O = D
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, _consts[50]))
	if gh != 0 {
		O = D
		goto b
	}
	gi = *(*int32)(unsafe.Add(a, uint32(D+328)))
	m.StepsLeft = b - 1
	Fn5747(m, gi, p)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	gj = Fn5629(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, gj, p)
	a = m.M
	b = m.StepsLeft
	goto d
bQ:
	m.StepsLeft = b - 1
	aB = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	aC = 0
	if aB == aC {
		O = aC
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bW == 0 {
		O = aC
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	D = gg
	goto bR
bL:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = t
		i = p
		j = E
		k = o
		l = 5
		goto a
	}
	goto bM
bN:
	if t != 0 {
		bT = t
		p = t
		bU = E
		goto bI
	}
	bX = t
	goto bO
ac:
	gp = *(*int32)(unsafe.Add(a, uint32(c+648)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+628))))
	if 5 <= uint32(aD) {
		goto bS
	}
	bZ = 0
bT:
	m.StepsLeft = b - 1
	Fn5847(m, gp, int32(int64(bZ)+int64(int32(12)<<(uint(aD)%32))))
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(o == 0)
	goto ad
bS:
	gq = *(*int32)(unsafe.Add(a, uint32(aD<<3)+uint32(_consts[48])))
	bZ = gq << 2
	goto bT
ae:
	b0 = u
	goto af
ag:
	b1 = gr
	goto ah
ai:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 6) != 0 {
		goto bU
	}
bV:
	gw = m.G1
	if gw == 0 {
		goto bW
	}
bX:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 7) != 0 {
		goto bY
	}
bZ:
	goto aj
bU:
	m.StepsLeft = b - 1
	Fn5685(m, o)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 6
		goto a
	}
	goto bV
bW:
	gx = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	Fn9431(m, gx)
	a = m.M
	b = m.StepsLeft
	gy = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	Fn5750(m, gy)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	H = 0
	gA = m.G1
	if gA == 2 {
		goto b0
	}
	b2 = H
	b3 = H
	b4 = H
b1:
	gI = m.G1
	if gI == 2 {
		goto b2
	}
	b5 = H
b3:
	gP = m.G1
	if gP == 0 {
		goto b4
	}
	Q = b2
	aI = b3
	aJ = b4
b5:
	gT = m.G1
	b9 = 0
	if base.B2i32(gT == b9)|base.B2i32(b5 == b9) != 0 {
		goto b6
	}
	ca = Q
b7:
	gW = m.G1
	if gW == 0 {
		goto b8
	}
e:
	g7 = m.G1
	if g7 == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 7
		goto a
	}
	goto bZ
b0:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 12
	gE = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)))
	gG = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b2 = gF
	b3 = gH
	b4 = gG
	goto b1
b9:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto e
b2:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	b5 = gO
	goto b3
b4:
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	if x == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b6 != 0 {
		goto ca
	}
cb:
	gR = *(*int32)(unsafe.Add(a, _consts[72]))
	gS = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Q = gS
	aI = x
	aJ = gR
	goto b5
ca:
	aF = b6
	aG = x + 16
	b7 = H
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		P = aF
		goto s
	}
	if aH&1 != 0 {
		P = aF
		goto s
	}
	m.StepsLeft = b - 1
	Fn10036(m, aH)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	P = gQ
s:
	b8 = b7 + 1
	if uint32(b8) < uint32(P) {
		aF = P
		aG = aG + 12
		b7 = b8
		goto cc
	}
	goto cb
b6:
	m.StepsLeft = b - 1
	gU = Fn5635(m, 12, Q, 8, aJ)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b9
	}
	ca = gU
	goto b7
b8:
	m.StepsLeft = b - 1
	gX = Fn12431(m, aI, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
	goto e
ak:
	aL = 0
	g9 = m.G1
	if g9 == 2 {
		goto cd
	}
	d = o
	aM = aL
ce:
	hg = m.G1
	if hg == 2 {
		goto cf
	}
	cc = aL
cg:
	hn = m.G1
	if hn != 0 {
		goto ch
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d+1340)))
	cd = ho
ci:
	hp = m.G1
	if cd|hp == 0 {
		goto cj
	}
	ht = m.G1
	ck = 0
	if base.B2i32(ht == ck)|base.B2i32(cc == ck) != 0 {
		goto ck
	}
cl:
	hv = m.G1
	if hv == 0 {
		goto cm
	}
	T = aM
f:
	hw = m.G1
	if hw == 0 {
		goto cn
	}
t:
	hH = m.G1
	if hH == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 8
		goto a
	}
	goto h
cd:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cb)))
	hf = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	d = he
	aM = hf
	goto ce
co:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = cl
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = d
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = aM
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	goto t
cf:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	cc = hm
	goto cg
ch:
	cd = aL
	goto ci
cj:
	ce = d + 568
	hq = *(*int32)(unsafe.Add(a, uint32(ce)))
	m.StepsLeft = b - 1
	Fn12744(m, hq)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = R
	cf = d + 524
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == R {
		T = R
		goto f
	}
	S = cg
	aN = 8
	ch = -1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch + 1
	hr = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(hr) <= uint32(ci) {
		goto cq
	}
	hs = *(*int32)(unsafe.Add(a, uint32(S+aN)))
	m.StepsLeft = b - 1
	Fn5643(m, d, hs)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cj != 0 {
		S = cj
		aN = aN + 4
		ch = ci
		goto cp
	}
	T = R
	goto f
cq:
	T = S
	goto f
ck:
	cl = 0
	m.StepsLeft = b - 1
	Fn5113(m, 25281095, cl)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto co
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.StepsLeft = b - 1
	Fn12744(m, T)
	a = m.M
	b = m.StepsLeft
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d+456))) = z
	*(*int64)(unsafe.Add(a, uint32(d+368))) = z
	*(*int64)(unsafe.Add(a, uint32(d+280))) = z
	*(*int64)(unsafe.Add(a, uint32(d+192))) = z
	*(*int64)(unsafe.Add(a, uint32(d+104))) = z
	*(*int64)(unsafe.Add(a, uint32(d+536))) = z
	cm = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if cm != 0 {
		goto cr
	}
cs:
	co = *(*int32)(unsafe.Add(a, uint32(d+484)))
	if co != 0 {
		goto ct
	}
cu:
	*(*int64)(unsafe.Add(a, uint32(d+496))) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(d+1328)))
	m.StepsLeft = b - 1
	Fn12744(m, hx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10087(m, d+1352)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12744(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
cr:
	aO = cm
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aO+2000)))
	m.StepsLeft = b - 1
	Fn12744(m, aO)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		aO = cn
		goto cv
	}
	goto cs
ct:
	aP = co
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aP+2000)))
	m.StepsLeft = b - 1
	Fn12744(m, aP)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		aP = cp
		goto cw
	}
	goto cu
al:
	hJ = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if hJ == 1 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	goto am
cx:
	hK = *(*int32)(unsafe.Add(a, uint32(c+596)))
	m.StepsLeft = b - 1
	Fn12745(m, hK)
	a = m.M
	b = m.StepsLeft
	goto cy
an:
	hM = m.G1
	if hM == 2 {
		goto cz
	}
	cr = 0
cA:
	hT = m.G1
	if hT == 0 {
		goto cB
	}
cC:
	hX = m.G1
	cs = 0
	if base.B2i32(hX == cs)|base.B2i32(cr == cs) != 0 {
		goto cD
	}
cE:
	h0 = m.G1
	if h0 == 0 {
		goto cF
	}
c:
	h7 = m.G1
	if h7 == 1 {
		h = u
		i = F
		j = G
		k = o
		l = 9
		goto a
	}
	goto i
cG:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = 0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	goto c
cz:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	cr = hS
	goto cA
cB:
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if hU == 0 {
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	hW = Fn12441(m)
	a = m.M
	b = m.StepsLeft
	if hV != hW {
		goto c
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	hY = Fn12568(m, 28494928)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		goto cG
	}
	goto cE
cF:
	h1 = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(h1)
	goto c
ao:
	m.G0 = J + 16
	m.StepsLeft = b
	return 0
}
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cH, cI, cJ, cK, cL, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, c, ay, az, aA, i, bq, br, aB, aC, aD, V, cX, cY, cZ int32
	var c0, c1, c2, c3, l, c4, c5, W, bs, c6, I, bt, c7, aE, aF, aG int32
	var X, d, aH, Y, c8, bu, Z, c9, da, db, dc, dd, aa, de, df, dg int32
	var dh, ab, aI, aJ, aK, di, dj, dk, dl, dm, dn, do, aL, dp, dq, ac int32
	var dr, bv, bw, ds, dt, J, du, dv, dw, dx, aM, aN, aO, dy, dz, bx int32
	var dA, by, dB, bz, bA, bB, bC, bD, dC, dD, dE, dF, dG, dH, ad, dI int32
	var dJ, dK, bE, dL, n, dM, K, bF, dN, dO, bG, ae, dP, dQ, bH, bI int32
	var s, j, dR, bJ, bK, dS, t, bL, dT, bM, dU, bN, L, u, v, dV int32
	var bO, dW, dX, dY, dZ, d0, d1, d2, d3, aP, d4, d5, d6, d7, d8, d9 int32
	var ea, bP, eb, ec, aQ, bQ, af, ed, bR, ee, ef, bS, eg, eh, ei, ej int32
	var ek, el, bT, em, en, eo, ep, eq, aR, bU, er, aS, es, ag, et, ah int32
	var eu, ev, ew, ex, ey, aT, ez, eA, eB, N, bV, bW, eC, eD, eE, eF int32
	var eG, eH, eI, aU, eJ, eK, eL, ai, aV, eM, aj, eN, eO, eP, w, x int32
	var O, bX, eQ, eR, eS, bY, P, bZ, eT, ak, eU, b0, eV, eW, aW, eX int32
	var b1, aX, eY, eZ, b2, e0, b3, Q, e1, e2, b4, aY, e3, e4, b5, al int32
	var e5, b6, b7, b8, e6, e7, e8, e9, fa, fb, aZ, fc, fd, fe, b9, ff int32
	var ca, o, R, S, p, fg, cb, cc, fh, a0, fi, a1, a2, fj, fk, a3 int32
	var fl, cd, am, fm, a4, fn, an, fo, fp, fq, ce, T, fr, fs, cf, ft int32
	var ao, fu, cg, ch, fv, a5, fw, fx, fy, fz, fA, a6, fB, fC, fD, U int32
	var ci, cj, fE, fF, fG, fH, fI, fJ, fK, ck, fL, cl, fM, ap, aq, fN int32
	var cm, a7, fO, fP, q, fQ, a8, cn, fR, co, cp, fS, fT, fU, fV, fW int32
	var fX, a9, fY, fZ, f0, cq, f1, cr, cs, ba, f2, ar, f3, as, at, y int32
	var f4, bb, f5, f6, r, ct, cu, bc, bd, f7, au, f8, f9, ga, gb, gc int32
	var be, gd, ge, gf, cv, cw, cx, gg, gh, gi, gj, gk, gl, gm, cy, gn int32
	var gp, bf, bg, gq, av, bh, bi, gr, cz, gs, gt, cA, gu, gv, gw, gx int32
	var gy, gz, gA, bj, gB, gC, gD, cB, gE, bk, gF, g, h, gG, bl, cC int32
	var cD, gH, cE, gI, gJ, gK, gL, gM, aw, gN, gO, gP, gQ, bm, bn, bo int32
	var bp, gR, gS, gT, gU, gV, gW, gX, gY, cF, cG, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, ax, g8, g9, ha, hb, hc, z, A, B, C, D, E int32
	var F, G, H, hd, he, hf, hg, hh, hi, f, hj, hk, hl int32
	_ = gZ
	k = 0
	cH = m.G1
	if cH == 2 {
		goto u
	}
	c = l0
	ay = l1
	az = l2
	aA = l3
	i = l4
	bq = k
	br = k
	aB = k
	aC = k
	aD = k
	V = k
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	l = k
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	X = aA
	d = bq
	aH = br
	Y = aC
z:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(l == bu) != 0 {
		goto A
	}
	n = aD
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	s = X
	j = aH
D:
	dR = m.G1
	if dR == 0 {
		goto E
	}
	L = aB
	u = Y
	v = V
F:
	dV = m.G1
	bO = 0
	if v&base.B2i32(dV == bO) == bO {
		goto G
	}
	ag = s
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ca = ag
J:
	o = L
	R = u
	S = v
	p = ca
g:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	ao = i
L:
	fu = m.G1
	if fu|ao == 0 {
		goto M
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	cr = ao
O:
	cs = p
	ba = cr
P:
	f2 = m.G1
	if f2 == 0 {
		goto Q
	}
	at = cs
	y = ba
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	bc = c
	bd = y
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bk = bc
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
X:
	g = bk
	h = bd
a:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	cD = h
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
ab:
	hc = m.G1
	if hc == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
u:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 44
	cL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cM
	ay = cW
	az = cN
	aA = cO
	i = cP
	bq = cQ
	br = cR
	aB = cS
	aC = cT
	aD = cU
	V = cV
	goto v
b:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = H
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 44
	m.StepsLeft = b
	return
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	l = c3
	goto x
y:
	c5 = m.G0
	W = c5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = aA
	bs = 25227133
	c6 = base.B2i32(base.I32_popcnt(c) != 1)
	if base.I32_popcnt(c) != 1 {
		aE = bs
		aF = c6
		aG = aC
		goto h
	}
	I = base.I32_ctz(c)
	bt = base.B2i32(16 < uint32(I))
	if 16 < uint32(I) {
		aE = bs
		aF = I
		aG = bt
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[127])))
	aE = c7
	aF = I
	aG = bt
h:
	X = aE
	d = W
	aH = aF
	Y = aG
	goto z
A:
	Z = 0
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	ab = X
	aI = Z
	aJ = Z
	aK = Z
af:
	di = m.G1
	if di == 2 {
		goto ag
	}
	aL = Z
ah:
	dp = m.G1
	if dp == 0 {
		goto ai
	}
	ac = ab
aj:
	dr = m.G1
	bv = 0
	if base.B2i32(dr == bv)|base.B2i32(aL == bv) != 0 {
		goto ak
	}
al:
	dt = m.G1
	if dt == 0 {
		goto am
	}
	J = ac
an:
	du = m.G1
	if du == 0 {
		goto ao
	}
	aM = aI
	aN = aJ
	aO = aK
ap:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aL == 1) != 0 {
		goto aq
	}
	by = J
ar:
	dB = m.G1
	if dB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		z = c
		A = X
		B = i
		C = aH
		D = aB
		E = Y
		F = aD
		G = V
		H = 0
		goto b
	}
	n = bE
	goto B
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = de
	aI = dh
	aJ = df
	aK = dg
	goto af
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bD
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bE = 0
	goto i
ag:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aL = do
	goto ah
ai:
	if ab != 0 {
		J = ab
		goto an
	}
	dq = *(*int32)(unsafe.Add(a, _consts[69]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn5083(m, ac, 25235409, bw)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bz = ac
		bA = aI
		bB = aJ
		bC = aK
		bD = bw
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	dw = Fn12728(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dx = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn9524(m, aO, J, aM, aN)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		bz = J
		bA = aM
		bB = aN
		bC = aO
		bD = bx
		goto j
	}
	by = dz
	goto ar
as:
	bE = by
	goto i
C:
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bG = dN + dO<<2
	if uint32(bF) < uint32(bG) {
		goto at
	}
au:
	bI = 0
av:
	s = bI
	j = K
	goto D
at:
	ae = bF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ&128 == 0 {
		goto ax
	}
	bH = ae + 28
	if uint32(bH) < uint32(bG) {
		ae = bH
		goto aw
	}
	goto au
ax:
	bI = ae
	goto av
E:
	if s == 0 {
		goto ay
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dS = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	t = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == bJ {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	if bL&31 == 5 {
		bN = t
		goto az
	}
k:
	if bL&8192 != 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bM = dT
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dU
az:
	L = bN
	u = bK
	v = base.B2i32(c&266 == bJ)
	goto F
ay:
	o = 2
	R = Y
	S = V
	p = 0
	goto g
aA:
	bM = t + 12
	goto aB
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 1) != 0 {
		goto aC
	}
	aS = s
aD:
	es = m.G1
	if es == 0 {
		o = L
		R = u
		S = v
		p = aS >> 1
		goto g
	}
	ag = aS
	goto H
aC:
	dX = m.G1
	if dX == 2 {
		goto aE
	}
	aP = u
aF:
	d4 = m.G1
	if d4 == 2 {
		goto aG
	}
	bP = 0
aH:
	eb = m.G1
	if eb == 0 {
		goto aI
	}
	af = aP
aJ:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bP == bR) != 0 {
		goto aK
	}
	bS = af
aL:
	eg = m.G1
	if eg == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = 1
	er = m.G1
	if er == bU {
		z = c
		A = s
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = bU
		goto b
	}
	aS = aR
	goto aD
aE:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aP = d3
	goto aF
aN:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bT
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = af
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bT
	aR = 0
	goto d
aG:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bP = ea
	goto aH
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec+36)))
	if !(0 <= aQ+1073741824) {
		af = aQ
		goto aJ
	}
	bQ = 1
	aR = aQ<<(uint(bQ)%32) | bQ
	goto d
aK:
	m.StepsLeft = b - 1
	ee = Fn4242(m, af)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aN
	}
	bS = ee
	goto aL
aM:
	aR = bS
	goto d
I:
	ah = 0
	eu = m.G1
	if eu == 2 {
		goto aO
	}
	N = ag
	bV = ah
	bW = ah
aP:
	eC = m.G1
	if eC == 2 {
		goto aQ
	}
	aU = ah
aR:
	eJ = m.G1
	if eJ == 0 {
		goto aS
	}
	ai = bV
	aV = bW
aT:
	eM = m.G1
	if eM == 0 {
		goto aU
	}
	w = N
	x = ai
	O = aV
	bX = ah
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	P = x
	bZ = bX
aX:
	eT = m.G1
	if eT == 0 {
		goto aY
	}
	ak = w
aZ:
	eU = m.G1
	b0 = 0
	if base.B2i32(eU == b0)|base.B2i32(aU == b0) != 0 {
		goto a0
	}
	aW = P
a1:
	eX = m.G1
	if eX == 0 {
		Q = aW
		goto l
	}
	b1 = ak
	aX = aW
a2:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aU == 1) != 0 {
		goto a3
	}
	b3 = aX
a4:
	Q = b3
l:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	b4 = Q
a6:
	aY = b4
a7:
	e3 = m.G1
	if e3 == 0 {
		goto a8
	}
	b5 = aY
a9:
	al = b5
e:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		z = c
		A = ag
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = 2
		goto b
	}
	ca = b9
	goto J
aO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = ez
	bV = eA
	bW = eB
	goto aP
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b8
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b6
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = O
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b9 = 0
	goto m
aQ:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aU = eI
	goto aR
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	ai = 0
	aV = eL & 128
	goto aT
aU:
	if aV != 0 {
		al = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N+8)))
	eN = base.B2i32(aj == 0)
	if aj == 0 {
		al = ai
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	w = eP
	x = eO
	O = aj
	bX = eN
	goto aV
aW:
	if w != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(x)))
		P = bY
		bZ = base.B2i32(bY == w)
		goto aX
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(x+84))))
	if eR&31 == 0 {
		aY = x
		goto a7
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x+36)))
	Q = eS
	goto l
aY:
	if bZ != 0 {
		b1 = w
		aX = P
		goto a2
	}
	ak = (w - P) >> 2
	goto aZ
a0:
	m.StepsLeft = b - 1
	eV = Fn7171(m, O, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		b6 = ak
		b7 = P
		b8 = 0
		goto n
	}
	aW = eV
	goto a1
a3:
	m.StepsLeft = b - 1
	eZ = Fn7169(m, O, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e0 = m.G1
	if e0 == b2 {
		b6 = b1
		b7 = aX
		b8 = b2
		goto n
	}
	b3 = eZ
	goto a4
a5:
	if Q != 0 {
		al = Q
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b4 = e2
	goto a6
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	b5 = e4
	goto a9
ba:
	b9 = al
	goto m
K:
	if i == 0 {
		goto bb
	}
	T = i
bc:
	if T&3 != 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if fr&31 != 28 {
		goto o
	}
	cf = 4
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(cf+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	ao = base.B2i32(p+1073741824 < 0)
	goto L
bb:
	cb = d + 28
	cc = d + 24
	fh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fi&2 == 0 {
		goto be
	}
	cd = a0
bf:
	am = *(*int32)(unsafe.Add(a, uint32(cd-8)))
	if am == 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fm)>>12)&31 - 2 {
	case 0:
		goto bg
	default:
	case 4:
		an = am
		goto f
	}
c:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ce == 0 {
		goto p
	}
	T = ce
	goto bc
f:
	if cb != 0 {
		goto bh
	}
bi:
	if cc == 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fq
	goto c
be:
	a1 = a0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if a2 != 0 {
		goto bk
	}
bl:
	fk = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	a3 = fk & -4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fl&2 == 0 {
		a1 = a3
		goto bj
	}
	cd = a3
	goto bf
bk:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fj&126976 == 24576 {
		an = a2
		goto f
	}
	goto bl
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a4 == 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fn&126976 != 24576 {
		goto c
	}
	an = a4
	goto f
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+32)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = fp
	goto bi
o:
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if fs&8223 != 8194 {
		goto p
	}
	cf = 68
	goto bd
M:
	cg = 1
	ch = p << (uint(cg) % 32)
	cs = ch
	ba = ch | cg
	goto P
N:
	a5 = 0
	fw = m.G1
	if fw == 2 {
		goto bm
	}
	U = p
	ci = a5
	cj = a5
bn:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	ck = a5
bp:
	fL = m.G1
	if fL == 0 {
		goto bq
	}
	ap = ci
	aq = cj
br:
	fN = m.G1
	cm = 0
	if base.B2i32(fN == cm)|base.B2i32(ck == cm) != 0 {
		goto bs
	}
	q = ap
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f1 = m.G1
	if f1 == 1 {
		z = c
		A = p
		B = ao
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 3
		goto b
	}
	cr = cq
	goto O
bm:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	fC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	U = fB
	ci = fC
	cj = fD
	goto bn
bv:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = aq
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cq = 0
	goto q
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ck = fK
	goto bp
bq:
	cl = U >> 31
	fM = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn4221(m, ap, a7, a7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == a7 {
		goto bv
	}
	q = fO
	goto bt
bu:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&16384 != 0 {
		goto bw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aq
	co = a8
	cp = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cp
	if U < 0 {
		goto by
	}
bz:
	cq = q
	goto q
bw:
	cn = a8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	co = cn
	cp = aq
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(q))) = co & -8193
	goto bz
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = 2
		goto r
	}
	if ar&1 != 0 {
		as = ar<<8 | 14
		goto r
	}
	m.StepsLeft = b - 1
	f3 = Fn10005(m, ar)
	a = m.M
	b = m.StepsLeft
	as = f3
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = base.B2i32(c == 64)
	y = as
	goto R
S:
	if at != 0 {
		g = c
		h = y
		goto a
	}
	if c == 32 {
		g = c
		h = y
		goto a
	}
	if az == 0 {
		g = c
		h = y
		goto a
	}
	if o == 2 {
		g = c
		h = y
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6&128 != 0 {
		g = c
		h = bb
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if r == 0 {
		g = c
		h = r
		goto a
	}
	if r&3 != 0 {
		g = c
		h = r
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = base.B2i32(ct&127007 != 28698)
	if ct&127007 != 28698 {
		g = cu
		h = r
		goto a
	}
	bc = cu
	bd = r
	goto T
U:
	au = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	cv = au
	cw = au
	cx = au
bB:
	gg = m.G1
	if gg == 2 {
		goto bC
	}
	cy = au
bD:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	av = cv
	bh = cw
	bi = cx
bF:
	gr = m.G1
	cz = 0
	if base.B2i32(gr == cz)|base.B2i32(cy == cz) != 0 {
		goto bG
	}
	cA = av
bH:
	gu = m.G1
	if gu == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gE = m.G1
	if gE == 1 {
		z = bc
		A = at
		B = bd
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 4
		goto b
	}
	bk = cB
	goto V
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 12
	gc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cv = gf
	cw = gd
	cx = ge
	goto bB
bJ:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	cB = 0
	goto s
bC:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cy = gm
	goto bD
bE:
	gp = m.G0
	bf = gp - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bg = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	gq = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = bg
	bh = bf
	bi = gq
	goto bF
bG:
	m.StepsLeft = b - 1
	gs = Fn11163(m, av, bi)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bJ
	}
	cA = gs
	goto bH
bI:
	m.G0 = bh + 16
	cB = cA
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	goto X
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bl != 0 {
		goto bK
	}
	cC = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cC
	cD = bl
	goto Z
bK:
	cC = bl
	goto bL
aa:
	cE = 2
	gI = m.G1
	if gI == cE {
		goto bM
	}
	bm = ay
	bn = 6
	bo = d
	bp = cE
bN:
	gR = m.G1
	gS = m.G1
	if gS == 2 {
		goto bO
	}
	cF = 0
bP:
	if base.B2i32(gR == 0)|base.B2i32(cF == 0) != 0 {
		goto bQ
	}
bR:
	g1 = m.G1
	if g1 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hb = m.G1
	if hb == 1 {
		z = g
		A = at
		B = cD
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 5
		goto b
	}
	goto ab
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bm = gN
	bn = gO
	bo = gP
	bp = gQ
	goto bN
bS:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cG
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bp
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	goto t
bO:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cF = gY
	goto bP
bQ:
	cG = 0
	m.StepsLeft = b - 1
	gZ = Fn8105(m, bm, bn, bo, bp, cG)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bS
	}
	goto bR
ac:
	m.G0 = d + 32
	goto ad
}
func Fn11701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, az, aA, aB, aC, aD, k, aE, aF, aG, aH, b, d, l, E, aI int32
	var aJ, aK, aL, aM, aN, aO, s, aP, aQ, n, aR, F, t, G, H, aS int32
	var I, u, aT, J, aU, K, aV, L, aW, N, v, aX, O, aY, P, aZ int32
	var Q, a0, w, f, a1, a2, a3, a4, a5, R, a6, a7, a8, a9, S, ba int32
	var bb, bc, bd, T, g, be, bf, bg, bh, U, bi, bj, bk, bl, V, bm int32
	var bn, h, W, bo, bp, X, Y, bq, br, Z, aa, bs, bt, bu, bv, bw int32
	var bx, by, ab, bz, bA, bB, bC, bD, bE, bF, ac, bG, bH, i, x, bI int32
	var ad, bJ, bK, bL, bM, bN, bO, bP, bQ, ae, bR, bS, bT, bU, bV, bW int32
	var bX, bY, y, bZ, b0, b1, b2, b3, af, b4, b5, z, o, b6, b7, b8 int32
	var b9, ca, cb, cc, ag, cd, ah, ce, ai, aj, ak, A, B, al, am, C int32
	var an, p, ao, ap, aq, cf, ar, cg, ch, j, ci, as, cj, ck, at, au int32
	var cl, cm, cn, co, cp, cq, av, cr, cs, ct, q, aw, cu, ax, e, cv int32
	var ay, cw, cx, cy, cz, cA, cB, r, cC, cD, cE int32
	_, _, _ = aT, aX, bJ
	D = 0
	az = m.G1
	if az == 2 {
		goto q
	}
	b = l1
	d = l2
	l = l3
	E = D
r:
	aI = m.G1
	if aI == 2 {
		goto s
	}
	s = D
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	n = E
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
x:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(s == Z) != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 1) != 0 {
		goto C
	}
	ax = n
D:
	e = ax
b:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = aE
	d = aF
	l = aG
	E = aH
	goto r
j:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = c
	return 0
s:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = aO
	goto t
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	n = aQ
	goto v
w:
	switch n {
	case 0, 1:
		goto F
	case 2:
		goto B
	case 3:
		goto G
	case 4:
		goto H
	case 5, 7, 8, 9, 10, 11, 12:
		goto I
	case 6:
		goto J
	default:
	}
	goto x
I:
	if d <= 0 {
		goto K
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c
	return base.B2i32(uint32((bq-65)&255) < 26)
J:
	w = 0
	if d <= w {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= f {
		T = 1
		goto k
	}
	if d == 1 {
		goto g
	}
	if 29 < uint32((f+62)&255) {
		goto g
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= a1 {
		goto g
	}
	g = 2
c:
	switch g {
	case 0:
		e = w
		goto b
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	V = bk&15<<16 | bl&63<<10 + 65536
	if 130047 < uint32(V) {
		e = w
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	h = bm&63 | bn&15<<6 | V
h:
	W = 3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8))+uint32(_consts[128]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(W)%32))&31|bo<<5)+uint32(_consts[129]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|bp<<(uint(W)%32))+uint32(_consts[130]))))
	Y = 4
	m.StepsLeft = c
	return base.B2i32(uint32(int32(uint32(X&240)>>(uint(Y)%32))) <= uint32(l)) & int32(uint32(X&Y)>>2)
H:
	if d <= 0 {
		goto O
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = base.I32_extend8_s(N)
	if 0 <= v {
		goto P
	}
	aX = base.B2i32(d == 1)
	if d == 1 {
		goto l
	}
	if v != -126 {
		goto l
	}
	O = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	if 26 <= uint32((aY-96)&255) {
		goto d
	}
	e = O
	goto b
G:
	if d <= 0 {
		goto Q
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.I32_extend8_s(I)
	if 0 <= u {
		goto R
	}
	aT = base.B2i32(d == 1)
	if d == 1 {
		goto m
	}
	if u != -93 {
		goto m
	}
	J = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	if 26 <= uint32((aU+63)&255) {
		goto e
	}
	e = J
	goto b
F:
	if d <= 0 {
		goto S
	}
	F = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(t)
	if F <= G {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 0 {
		e = F
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t-128)>>3)+H))))
	m.StepsLeft = c
	return int32(uint32(aS)>>(uint(t&7)%32)) & 1
S:
	m.StepsLeft = c
	return 0
T:
	m.StepsLeft = c
	return base.B2i32(uint32((G-65)&255) < 26)
Q:
	m.StepsLeft = c
	return 0
R:
	m.StepsLeft = c
	return base.B2i32(uint32((u-65)&255) < 26)
e:
	m.StepsLeft = c
	return 0
m:
	if d == 1 {
		goto e
	}
	switch I - 166 {
	case 0:
		goto U
	case 1:
	default:
		goto e
	}
	L = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	if uint32((aW+95)&255) < 33 {
		e = L
		goto b
	}
	goto e
U:
	K = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if 24 <= uint32((aV+95)&255) {
		goto e
	}
	e = K
	goto b
O:
	m.StepsLeft = c
	return 0
P:
	m.StepsLeft = c
	return base.B2i32(uint32((v-65)&255) < 26)
d:
	m.StepsLeft = c
	return 0
l:
	if d == 1 {
		goto d
	}
	switch N - 131 {
	case 0:
		goto V
	case 1:
	default:
		goto d
	}
	Q = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	if uint32((a0+-64)&255) < 33 {
		e = Q
		goto b
	}
	goto d
V:
	P = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	if 24 <= uint32((aZ+97)&255) {
		goto d
	}
	e = P
	goto b
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	U = 63
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bh&U | (bi&U<<6 | bj&15<<12)
	goto h
M:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bf&63 | bg&31<<6
	goto h
L:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = be
	goto h
k:
	g = T
	goto c
a:
	T = 0
	goto k
g:
	if uint32(d) < 3 {
		goto a
	}
	if f == -32 {
		goto W
	}
	if uint32((f+31)&255) <= 11 {
		goto X
	}
	if f != -19 {
		goto i
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < R {
		goto n
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a6 {
		goto n
	}
	g = 3
	goto c
W:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if a2&224 != 160 {
		goto a
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a3 {
		goto a
	}
	g = 3
	goto c
o:
	if S&240 != 160 {
		goto a
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < ba {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if bb != 237 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bc&240 != 176 {
		goto a
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= bd {
		goto a
	}
	g = 6
	goto c
n:
	if uint32(d) < 6 {
		goto a
	}
	S = R
	goto o
i:
	if f&-2 == -18 {
		goto Y
	}
	if uint32(d) < 6 {
		goto a
	}
	if f != -19 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	S = a9
	goto o
X:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a4 {
		goto i
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a5 {
		goto i
	}
	g = 3
	goto c
Y:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a7 {
		goto a
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a8 {
		goto a
	}
	g = 3
	goto c
K:
	m.StepsLeft = c
	return 0
y:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	ab = aa
aa:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ac = aa
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
	x = ab
ae:
	bI = m.G1
	ad = 0
	if base.B2i32(bI == ad)|base.B2i32(ac == ad) != 0 {
		goto af
	}
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
ai:
	bW = m.G1
	if bW == 1 {
		ay = 0
		goto j
	}
	goto z
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto aa
aj:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ae
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ae
	goto ai
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto ac
ad:
	bH = m.G0
	i = bH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1038
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25221094
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299454
	*(*int32)(unsafe.Add(a, uint32(i))) = 25373835
	x = i
	goto ae
af:
	m.StepsLeft = c - 1
	bJ = Fn12680(m, 28479440, 25402732, x)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aj
	}
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto ak
	}
	z = l
	o = y
al:
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	ag = y
an:
	cd = m.G1
	if cd != 0 {
		goto ao
	}
	ah = base.B2i32(d == 0)
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
ar:
	cf = m.G1
	ar = 0
	if base.B2i32(cf == ar)|base.B2i32(ag == ar) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	j = o
p:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = 1
	cu = m.G1
	if cu == aw {
		ay = aw
		goto j
	}
	ax = q
	goto D
ak:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = b4
	o = b5
	goto al
aw:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	q = 0
	goto f
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ag = cc
	goto an
ao:
	ah = y
	goto ap
aq:
	if ah == 0 {
		goto ax
	}
ay:
	q = 0
	goto f
ax:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= ai {
		goto az
	}
	if d < 0 {
		goto ar
	}
	aj = 4
	if uint32(aj) <= uint32(d) {
		goto aA
	}
	ak = d
aB:
	A = b
	B = 0
	al = o
	am = ak
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))))
	if B != 0 {
		goto aD
	}
	p = C & int32(base.Ui32(int32(255))>>(uint(an)%32))
aE:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+B<<4)+uint32(_consts[132]))))
	if ao == 0 {
		goto aF
	}
	ap = 1
	aq = am - ap
	if aq != 0 {
		A = A + ap
		B = ao
		al = p
		am = aq
		goto aC
	}
	j = 0
	goto p
az:
	q = base.B2i32(uint32((ai-65)&255) < 26)
	goto f
aA:
	ak = aj
	goto aB
aF:
	if uint32(p) <= 130047 {
		j = p
		goto p
	}
	goto ay
aD:
	p = C&63 | al<<6
	goto aE
as:
	m.StepsLeft = c - 1
	Fn12590(m, 25342722, 25299454, 335, 25177783)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	as = 3
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>8))+uint32(_consts[128]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(as)%32))&31|cj<<5)+uint32(_consts[129]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j&7|ck<<(uint(as)%32))+uint32(_consts[130]))))
	au = 4
	q = base.B2i32(uint32(int32(uint32(at&240)>>(uint(au)%32))) <= uint32(z)) & int32(uint32(at&au)>>2)
	goto f
E:
	m.StepsLeft = c
	return e
}
func Fn11958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cp, cq, cr, cs, ct, f, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, d, k, I, g, c, J, bk, bl, R, al, S, cF, cG, cH int32
	var cI, cJ, cK, cL, t, cM, cN, bm, K, e, cO, T, am, an, ao, bn int32
	var cP, U, bo, bp, bq, ap, V, br, aq, cQ, ar, cR, L, as, W, at int32
	var bs, au, cS, bt, X, l, h, N, j, n, cT, bu, cU, cV, av, cW int32
	var cX, Y, u, cY, O, cZ, c0, c1, c2, c3, o, c4, c5, c6, c7, c8 int32
	var c9, da, db, P, Z, aa, aw, bv, bw, bx, by, dc, dd, de, df, dg int32
	var dh, di, bz, dj, ax, bA, dk, dl, dm, dn, do, ab, ac, ay, az, aA int32
	var aB, dp, bB, dq, dr, aC, ds, aD, aE, dt, bC, du, dv, dw, dx, dy int32
	var dz, p, dA, dB, dC, bD, dD, dE, bE, ad, dF, aF, dG, dH, dI, ae int32
	var aG, af, bF, dJ, aH, q, aI, bG, bH, ag, Q, ah, bI, bJ, bK, bL int32
	var aJ, bM, aK, bN, bO, bP, bQ, ai, aj, aL, aM, bR, bS, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, dK, aV, aW, aX, aY, aZ, a0, a1, a2, dL, bT int32
	var dM, dN, dO, dP, dQ, dR, dS, bU, dT, dU, dV, dW, dX, dY, dZ, bV int32
	var d0, d1, v, a3, d2, bW, d3, d4, d5, d6, d7, d8, d9, ea, bX, eb int32
	var ec, ed, ee, ef, eg, eh, a4, a5, a6, a7, a8, a9, ba, bb, ei, bY int32
	var ej, ek, el, em, en, eo, ep, bZ, eq, er, es, et, eu, ev, ew, b0 int32
	var ex, ey, w, bc, ez, b1, eA, eB, eC, eD, eE, eF, eG, eH, b2, eI int32
	var eJ, eK, eL, eM, eN, eO, b3, b4, b5, b6, b7, b8, b9, ca, eP, cb int32
	var eQ, eR, eS, eT, eU, eV, eW, cc, eX, eY, eZ, e0, e1, e2, e3, cd int32
	var e4, e5, x, bd, e6, ce, e7, e8, e9, fa, fb, fc, fd, fe, cf, ff int32
	var fg, fh, fi, fj, fk, fl, y, z, A, B, C, D, E, F, G, fm int32
	var fn, fo, fp, fq, fr, i, fs, ft, fu int32
	var fv, be, cg, ch, fw, ci, cj, ak, bf, r, fx, fy, ck, fz, fA, cl int64
	var cm, fB, fC, cn, fD, bg, bh, bi, bj, co, H int64
	_, _, _ = d3, eA, e7
	s = 0
	cp = m.G1
	if cp == 2 {
		goto f
	}
	d = l0
	k = l1
	I = l2
	g = l3
	c = l4
	J = s
	bk = s
	bl = s
	be = 0
	R = s
	al = s
	S = s
g:
	cF = m.G1
	if cF == 2 {
		goto h
	}
	t = s
i:
	cM = m.G1
	if cM == 0 {
		goto j
	}
	K = bk
	e = bl
k:
	cO = m.G1
	if cO == 0 {
		goto l
	}
	X = k
	l = J
	h = K
	r = be
	N = R
	j = al
	n = S
m:
	cT = m.G1
	bu = 0
	if base.B2i32(cT == bu)|base.B2i32(t == bu) != 0 {
		goto n
	}
o:
	cV = m.G1
	if cV == 0 {
		goto p
	}
	Y = X
	u = N
q:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	dE = m.G1
	if dE == 0 {
		goto t
	}
	aF = Y
u:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(t == 2) != 0 {
		goto v
	}
w:
	dI = m.G1
	if dI == 0 {
		goto x
	}
y:
	aN = aF
	aO = g
	aP = c
	aQ = l
	aR = h
	bh = r
	aS = u
	aT = j
	aU = n
c:
	dK = m.G1
	if dK == 0 {
		goto z
	}
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	bi = bh
	a0 = aS
	a1 = aT
	a2 = aU
A:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	bj = bi
	a9 = a0
	ba = a1
	bb = a2
E:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(t == 4) != 0 {
		goto F
	}
G:
	eO = m.G1
	if eO == 0 {
		goto H
	}
	b3 = a4
	b4 = a5
	b5 = a6
	b6 = a7
	b7 = a8
	co = bj
	b8 = a9
	b9 = ba
	ca = bb
I:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(t == 5) != 0 {
		goto J
	}
K:
	fl = m.G1
	if fl == 0 {
		goto L
	}
	m.StepsLeft = b
	return
f:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 52
	ct = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	d = cu
	k = cv
	I = cw
	g = cx
	c = cy
	J = cE
	bk = cz
	bl = cA
	be = fv
	R = cB
	al = cC
	S = cD
	goto g
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = G
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = B
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 52
	m.StepsLeft = b
	return
h:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	t = cL
	goto i
j:
	cN = m.G0
	bm = cN - 16
	m.G0 = bm
	K = base.B2i32(224 < uint32(k))
	e = bm
	goto k
l:
	if K == 0 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	bf = base.I64_extend_i32_u(k)
	as = 63 - base.I32_wrap_i64(base.I64_clz(bf-1))
	W = int32(1) << (uint(as) % 32)
	at = k - W
	bs = 2
	au = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*30618)>>15)) + bs
	cS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((cS-L)>>(uint(bs)%32)) < uint32(au) {
		aV = at
		aW = g
		aX = c
		aY = J
		aZ = L
		bi = bf
		a0 = au
		a1 = as
		a2 = W
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = L + au<<(uint(bt)%32)
	X = at
	l = W<<(uint(bt)%32) + I
	h = L
	r = bf
	N = e + 8
	j = as
	n = W
	goto m
M:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if k == T {
		aN = k
		aO = g
		aP = T
		aQ = J
		aR = K
		bh = be
		aS = R
		aT = al
		aU = S
		goto c
	}
	am = d + 4
	an = k
	ao = T
	bn = K
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(an<<2+I-4))))
	if ao == 0 {
		goto O
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	U = cP
	bo = 0
	ch = cg
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	ci = fw*1000000000 + ch
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(ci)
	bp = U + 4
	cj = int64(uint64(ci) >> 32)
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = bo + 1
	if uint32(ap) < uint32(bq) {
		U = bp
		bo = ap
		ch = cj
		goto P
	}
	V = bq
	br = bp
	aq = ap
	ak = cj
Q:
	if ak != 0 {
		goto R
	}
S:
	ar = an - 1
	if ar == 0 {
		aN = ar
		aO = V
		aP = br
		aQ = J
		aR = aq
		bh = ak
		aS = R
		aT = am
		aU = S
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	an = ar
	ao = cR
	bn = aq
	goto N
O:
	V = 0
	br = ao
	aq = bn
	ak = cg
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*uint32)(unsafe.Add(a, uint32(cQ+V<<2))) = uint32(ak)
	goto S
n:
	m.StepsLeft = b - 1
	Fn11958(m, N, X, l, g, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		y = X
		z = g
		A = c
		B = l
		C = h
		H = r
		D = N
		E = j
		F = n
		G = 0
		goto a
	}
	goto o
p:
	av = g + j<<3
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(r*30618)>>15))+2) < uint32(cW+cX) {
		a4 = av
		a5 = g
		a6 = c
		a7 = l
		a8 = h
		bj = r
		a9 = N
		ba = j
		bb = n
		goto E
	}
	Y = av
	u = e + 8
	goto q
r:
	O = 0
	cZ = m.G1
	if cZ == 2 {
		goto T
	}
	P = d
	Z = u
	aa = Y
	aw = c
	bv = O
	bw = O
	bx = O
	by = O
U:
	dc = m.G1
	if dc == 2 {
		goto V
	}
	bz = O
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	ab = Z
	ac = aa
	ay = bv
	az = bw
	aA = bx
	aB = by
Y:
	dp = m.G1
	bB = 0
	if base.B2i32(dp == bB)|base.B2i32(bz == bB) != 0 {
		goto Z
	}
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
b:
	bD = 1
	dD = m.G1
	if dD == bD {
		y = Y
		z = g
		A = c
		B = l
		C = h
		H = r
		D = u
		E = j
		F = n
		G = bD
		goto a
	}
	goto s
T:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 32
	c3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	da = *(*int32)(unsafe.Add(a, uint32(o)+24))
	db = *(*int32)(unsafe.Add(a, uint32(o)+28))
	P = c4
	Z = c5
	aa = c6
	aw = c7
	bv = db
	bw = c8
	bx = c9
	by = da
	goto U
ac:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ay
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 32
	goto b
V:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bz = di
	goto W
X:
	ax = 4
	bA = P + ax
	dk = *(*int32)(unsafe.Add(a, uint32(bA)))
	dl = *(*int32)(unsafe.Add(a, uint32(Z+ax)))
	dm = *(*int32)(unsafe.Add(a, uint32(aa+ax)))
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = do
	ac = dn
	ay = dm
	az = bA
	aA = dk
	aB = dl
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn11952(m, aA, aB, ab, ay, ac, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto ac
	}
	goto aa
ab:
	aC = ab + ac
	if aC != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto b
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	aD = aC
	aE = ds + aC<<2 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dt != 0 {
		goto ag
	}
	bC = aD - 1
	if bC != 0 {
		aD = bC
		aE = aE - 4
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(P))) = aD
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	bE = 2
	ad = base.I32_wrap_i64(int64(uint64(int64(30618)<<(uint(base.I64_extend_i32_u(j))%64))>>15)) + bE
	dF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((dF-h)>>(uint(bE)%32)) < uint32(ad) {
		b3 = ad
		b4 = g
		b5 = c
		b6 = l
		b7 = h
		co = r
		b8 = u
		b9 = j
		ca = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + ad<<2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	aF = ad
	goto u
v:
	m.StepsLeft = b - 1
	Fn11958(m, e, n, I, g, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		y = aF
		z = g
		A = c
		B = l
		C = h
		H = r
		D = u
		E = j
		F = n
		G = 2
		goto a
	}
	goto w
x:
	ae = 0
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(af) < uint32(aG) {
		goto ah
	}
	q = aG
	aI = af
ai:
	if q == 0 {
		goto d
	}
	bG = 4
	bH = *(*int32)(unsafe.Add(a, uint32(e+bG)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+bG)))
	if q != 1 {
		goto aj
	}
	bN = ae
	bO = ae
ak:
	bP = bO << 2
	bQ = ag + bP
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(bP+bH))))
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	cn = fB + (fC + base.I64_extend_i32_u(bN))
	*(*uint32)(unsafe.Add(a, uint32(bQ))) = uint32(cn)
	ai = base.B2i32(4294967295 < uint64(cn))
al:
	if uint32(aI) <= uint32(q) {
		aM = ai
		goto e
	}
	if ai == 0 {
		aM = ai
		goto e
	}
	aj = ag + q<<2
	aL = q + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	bg = fD + 1
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bg)
	if bg != 4294967296 {
		goto an
	}
	if uint32(aL) < uint32(aI) {
		aj = aj + 4
		aL = aL + 1
		goto am
	}
an:
	aM = base.B2i32(bg == 4294967296)
e:
	if aM == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + bS
	*(*int32)(unsafe.Add(a, uint32(ag+bR<<2))) = bS
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto y
ah:
	bF = (aG - af) << 2
	if bF != 0 {
		goto ao
	}
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	q = aH
	aI = aH
	goto ai
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	base.MemoryFill(m, dJ+af<<2, int32(0), bF)
	goto ap
aj:
	Q = ag
	ah = bH
	bI = ae
	bJ = ae
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	ck = fx + (fy + base.I64_extend_i32_u(bI))
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(ck)
	bK = 4
	bL = Q + bK
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bK))))
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	cl = 4294967295
	cm = fz + (fA + base.I64_extend_i32_u(base.B2i32(uint64(cl) < uint64(ck))))
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(cm)
	aJ = base.B2i32(uint64(cl) < uint64(cm))
	bM = 8
	aK = bJ + 2
	if q&-2 != aK {
		Q = Q + bM
		ah = ah + bM
		bI = aJ
		bJ = aK
		goto aq
	}
	if q&1 == 0 {
		ai = aJ
		goto al
	}
	bN = aJ
	bO = aK
	goto ak
z:
	m.G0 = e + 16
	m.StepsLeft = b
	return
B:
	bT = 0
	dM = m.G1
	if dM == 2 {
		goto ar
	}
	bU = bT
as:
	dT = m.G1
	if dT == 2 {
		goto at
	}
	bV = bT
au:
	d0 = m.G1
	if d0 == 0 {
		goto av
	}
	a3 = bU
aw:
	d2 = m.G1
	bW = 0
	if base.B2i32(d2 == bW)|base.B2i32(bV == bW) != 0 {
		goto ax
	}
ay:
	d5 = m.G1
	if d5 == 0 {
		goto az
	}
aA:
	eg = m.G1
	if eg == 1 {
		y = aV
		z = aW
		A = aX
		B = aY
		C = aZ
		H = bi
		D = a0
		E = a1
		F = a2
		G = 3
		goto a
	}
	goto C
ar:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bU = dS
	goto as
aB:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bX
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a3
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bX
	goto aA
at:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bV = dZ
	goto au
av:
	d1 = m.G0
	v = d1 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 25273314
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 25248311
	*(*int32)(unsafe.Add(a, uint32(v))) = 25177639
	a3 = v
	goto aw
ax:
	m.StepsLeft = b - 1
	d3 = Fn12680(m, 28479440, 25402732, a3)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bY = 0
	ej = m.G1
	if ej == 2 {
		goto aC
	}
	bZ = bY
aD:
	eq = m.G1
	if eq == 2 {
		goto aE
	}
	b0 = bY
aF:
	ex = m.G1
	if ex == 0 {
		goto aG
	}
	bc = bZ
aH:
	ez = m.G1
	b1 = 0
	if base.B2i32(ez == b1)|base.B2i32(b0 == b1) != 0 {
		goto aI
	}
aJ:
	eC = m.G1
	if eC == 0 {
		goto aK
	}
aL:
	eN = m.G1
	if eN == 1 {
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		H = bj
		D = a9
		E = ba
		F = bb
		G = 4
		goto a
	}
	goto G
aC:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bZ = ep
	goto aD
aM:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + b2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bc
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b2
	goto aL
aE:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	b0 = ew
	goto aF
aG:
	ey = m.G0
	w = ey - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 190
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 25196666
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25299221
	*(*int32)(unsafe.Add(a, uint32(w))) = 25352806
	bc = w
	goto aH
aI:
	m.StepsLeft = b - 1
	eA = Fn12680(m, 28479440, 25402732, bc)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aM
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cb = 0
	eQ = m.G1
	if eQ == 2 {
		goto aN
	}
	cc = cb
aO:
	eX = m.G1
	if eX == 2 {
		goto aP
	}
	cd = cb
aQ:
	e4 = m.G1
	if e4 == 0 {
		goto aR
	}
	bd = cc
aS:
	e6 = m.G1
	ce = 0
	if base.B2i32(e6 == ce)|base.B2i32(cd == ce) != 0 {
		goto aT
	}
aU:
	e9 = m.G1
	if e9 == 0 {
		goto aV
	}
aW:
	fk = m.G1
	if fk == 1 {
		y = b3
		z = b4
		A = b5
		B = b6
		C = b7
		H = co
		D = b8
		E = b9
		F = ca
		G = 5
		goto a
	}
	goto K
aN:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	cc = eW
	goto aO
aX:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + cf
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bd
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cf
	goto aW
aP:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cd = e3
	goto aQ
aR:
	e5 = m.G0
	x = e5 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 25273314
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 25248311
	*(*int32)(unsafe.Add(a, uint32(x))) = 25177639
	bd = x
	goto aS
aT:
	m.StepsLeft = b - 1
	e7 = Fn12680(m, 28479440, 25402732, bd)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto aX
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12047(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, a6, a7, a8, a9, ba, h, bb, bc, bd, be, bf, bg, bh, bi, c int32
	var z, aq, ar, as, T, U, at, bj, bk, bl, bm, bn, bo, bp, i, bq int32
	var br, au, av, bs, bt, b, V, f, e, bu, aw, bv, bw, ax, ay, W int32
	var o, D, bx, E, F, y, by, bz, az, bA, aA, bB, aB, bC, G, aC int32
	var X, Y, bD, bE, bF, aD, bG, aE, aF, Z, A, B, bH, bI, C, aG int32
	var bJ, bK, bL, bM, bN, H, I, J, K, bO, bP, bQ, aH, aI, aJ, aK int32
	var aL, L, aM, aN, aa, bR, bS, N, O, P, bT, bU, bV, aO, bW, aP int32
	var aQ, aR, aS, ab, aT, bX, bY, aU, Q, ac, ad, ae, af, aV, ag, bZ int32
	var ah, b0, b1, b2, b3, b4, j, b5, b6, b7, b8, b9, ca, cb, cc, R int32
	var ai, aj, ak, al, am, an, aW, cd, ce, cf, cg, ch, ci, cj, aX, ck int32
	var aY, p, aZ, cl, cm, ao, a0, a1, S, cn, a2, co, cp, a3, g, cq int32
	var cr, cs, ct, cu, cv, cw, cx, k, cy, cz, cA, a4, cB, a5, cC, q int32
	var r, s, t, u, v, w, x, cD, cE, cF, cG, cH, cI, l, cJ, cK int32
	var cL int32
	var ap, cM, cN, cO, cP, cQ, cR, cS, cT int64
	n = 0
	a6 = m.G1
	if a6 == 2 {
		goto e
	}
	c = l0
	z = l1
	aq = n
	ar = n
	as = n
	T = n
	U = n
	at = n
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	i = n
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	b = aq
	V = ar
	f = as
	e = at
j:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(i == aw) != 0 {
		goto k
	}
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	W = V
	o = T
	D = U
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	E = z
	F = W
	y = D
p:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	aA = E
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	X = aA
	Y = F
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	aE = X
	aF = Y
x:
	Z = aE
	A = aF
	B = y
b:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto y
	}
	C = base.B2i32(A != 2)
z:
	if C != 0 {
		goto A
	}
	aG = 1
B:
	if aG != 0 {
		goto C
	}
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	H = C
	I = A
	J = o
	K = B
F:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	aJ = H
	aK = f
J:
	aL = aJ
	L = I
	aM = aK
	aN = J
	aa = K
K:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	N = aL
	O = aM
	P = aN
M:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 5) != 0 {
		goto N
	}
O:
	bV = m.G1
	if bV == 0 {
		goto P
	}
	Q = c
	ac = N
	ad = L
	ae = O
	af = P
	aV = aa
	ag = e
Q:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 6) != 0 {
		goto R
	}
	a5 = Q
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 32
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bb
	z = bi
	aq = bc
	ar = bd
	as = be
	T = bf
	U = bg
	at = bh
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = x
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 32
	m.StepsLeft = d
	return 0
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto h
i:
	br = m.G0
	au = br - 96
	m.G0 = au
	av = c + 200
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+204)))
	b = au
	V = av
	f = bt
	e = bs
	goto j
k:
	m.StepsLeft = d - 1
	Fn11987(m, c)
	a = m.M
	d = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = c
		r = z
		s = V
		t = f
		u = T
		v = U
		w = e
		x = 0
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ax = c + 196
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	W = ay
	o = ax
	D = base.B2i32(uint32(ay-1) < 2)
	goto n
o:
	if D != 0 {
		Z = z
		A = W
		B = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	E = (z + 1) & 65535
	F = b + 32
	y = b - -64
	goto p
q:
	m.StepsLeft = d - 1
	bz = Fn12155(m, c, F, y, E)
	a = m.M
	d = m.StepsLeft
	az = 1
	bA = m.G1
	if bA == az {
		q = c
		r = E
		s = F
		t = f
		u = o
		v = y
		w = e
		x = az
		goto a
	}
	aA = bz
	goto r
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if aB != 0 {
		goto U
	}
V:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = base.B2i32(G != 15)
	if G != 15 {
		Z = aC
		A = G
		B = y
		goto b
	}
	X = aC
	Y = G
	goto t
U:
	bC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	m.StepsLeft = d - 1
	Fn5847(m, bC, aB<<4)
	a = m.M
	d = m.StepsLeft
	goto V
u:
	m.StepsLeft = d - 1
	Fn11987(m, c)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		q = c
		r = X
		s = Y
		t = f
		u = o
		v = y
		w = e
		x = 2
		goto a
	}
	goto v
w:
	aD = c + 196
	bG = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = aD
	aF = bG
	goto x
y:
	C = Z
	goto z
A:
	aG = bH
	goto B
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
	goto D
W:
	m.StepsLeft = d - 1
	Fn11987(m, c)
	a = m.M
	d = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		q = c
		r = C
		s = A
		t = f
		u = o
		v = B
		w = e
		x = 3
		goto a
	}
	goto X
Y:
	aL = C
	L = f - e
	aM = f
	aN = o
	aa = B
	goto K
E:
	bN = *(*int32)(unsafe.Add(a, uint32(c+172)))
	H = c + 4
	I = f - e
	J = c + 276
	K = e - bN
	goto F
G:
	m.StepsLeft = d - 1
	Fn11682(m, H, J, K, I, 134)
	a = m.M
	d = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = c
		r = H
		s = I
		t = f
		u = J
		v = K
		w = e
		x = 4
		goto a
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	aH = c + 188
	aI = *(*int32)(unsafe.Add(a, uint32(c+192)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = aH
	aK = aI
	goto J
L:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	N = c + 156
	O = bS
	P = b - -64
	goto M
N:
	m.StepsLeft = d - 1
	Fn11725(m, N, O, P)
	a = m.M
	d = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = c
		r = N
		s = L
		t = O
		u = P
		v = aa
		w = e
		x = 5
		goto a
	}
	goto O
P:
	aO = c + 28
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 1
	aQ = bW + aP
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c+192)))
	aS = *(*int32)(unsafe.Add(a, uint32(c+188)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR - aS
	ab = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS - ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	aT = e - ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR - e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bY&aP != 0 {
		goto Z
	}
	aU = 2
aa:
	Q = bX
	ac = aU
	ad = b + 24
	ae = aQ
	af = b + 8
	aV = ab
	ag = b + 16
	goto Q
Z:
	aU = 0
	goto aa
R:
	ah = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	R = Q
	ai = ae
	aj = ac
	ak = ad
	al = ag
	am = af
	an = b
	aW = ah
ac:
	cd = m.G1
	if cd == 2 {
		goto ad
	}
	aX = ah
ae:
	ck = m.G1
	if ck == 0 {
		goto af
	}
	p = aW
	aZ = ah
ag:
	cl = m.G1
	if cl == 0 {
		goto ah
	}
ai:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(aX == a2) != 0 {
		goto aj
	}
	a3 = p
ak:
	g = a3
al:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cB = m.G1
	if cB == 1 {
		q = Q
		r = ac
		s = ad
		t = ae
		u = af
		v = aV
		w = ag
		x = 6
		goto a
	}
	a5 = a4
	goto S
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = b5
	ai = cc
	aj = b6
	ak = b7
	al = b8
	am = b9
	an = ca
	aW = cb
	goto ac
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 32
	a4 = 0
	goto c
ad:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aX = cj
	goto ae
af:
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	p = aY
	aZ = base.B2i32(aY == 0)
	goto ag
ah:
	if aZ != 0 {
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(p+8)))
	a0 = cm - ao
	a1 = p + ao
	S = (-12 - a1) & 3
	if uint32(a0) < uint32(S) {
		goto d
	}
	if !(uint32(a0-S) < 40) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = S + ao + 40
		g = S + (a1 + 12)
		goto al
	}
d:
	goto ai
aj:
	m.StepsLeft = d - 1
	co = Fn11616(m, R, 40, 4)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto an
	}
	a3 = co
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(aj)
	cr = 66
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cr)
	cQ = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cT
	a4 = g
	goto c
T:
	m.G0 = b + 96
	m.StepsLeft = d
	return a5
}
func Fn12128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, bz, bA, bB, bC, bD, k, bE, bF, bG, bH, bI, bJ, bK, bL, d int32
	var g, j, e, az, aA, aB, E, bM, bN, bO, bP, bQ, bR, bS, q, bT int32
	var bU, aC, bV, b, F, n, bW, aD, bX, bY, bZ, G, b0, r, T, H int32
	var o, aE, U, aF, aG, aH, aI, b1, aJ, aK, b2, V, aL, aM, aN, b3 int32
	var aO, b4, W, aP, aQ, b5, b6, b7, aR, aS, aT, b8, b9, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, I, J, K, L, N, O, P, ca, Q, cb int32
	var cc, cd, ce, cf, h, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, R int32
	var X, Y, Z, aa, ab, ac, ad, ae, a3, cq, cr, cs, ct, cu, cv, cw int32
	var a4, cx, a5, p, a6, cy, cz, af, a7, a8, S, cA, a9, cB, cC, ba int32
	var f, cD, cE, cF, cG, cH, cI, cJ, cK, i, cL, cM, cN, bb, bc, cO int32
	var ag, cP, ah, ai, aj, ak, al, am, an, cQ, bd, cR, cS, cT, cU, cV int32
	var cW, cX, be, cY, cZ, c0, c1, c2, c3, c4, bf, c5, c6, s, ao, c7 int32
	var bg, c8, c9, da, db, dc, dd, de, df, bh, dg, dh, di, dj, dk, dl int32
	var dm, ap, aq, ar, as, at, au, av, dn, bi, do, dp, dq, dr, ds, dt int32
	var du, bj, dv, dw, dx, dy, dz, dA, dB, bk, dC, dD, t, aw, dE, bl int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, bm, dN, dO, dP, dQ, dR, dS, dT int32
	var bn, bo, bp, bq, br, bs, bt, dU, bu, dV, dW, dX, dY, dZ, d0, d1 int32
	var bv, d2, d3, d4, d5, d6, d7, d8, bw, d9, ea, u, ax, eb, bx, ec int32
	var ed, ee, ef, eg, eh, ei, ej, by, ek, el, em, en, eo, ep, eq, w int32
	var x, y, z, A, B, C, D, er, es, et, eu, ev, ew, l, ex, ey int32
	var ez int32
	var ay, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	_, _, _ = c8, dF, ec
	v = 0
	bz = m.G1
	if bz == 2 {
		goto d
	}
	d = l0
	g = l1
	j = l2
	e = l3
	az = v
	aA = v
	aB = v
	E = v
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	q = v
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	b = az
	F = aA
	n = aB
i:
	bW = m.G1
	aD = 0
	if base.B2i32(bW == aD)|base.B2i32(q == aD) != 0 {
		goto j
	}
k:
	bY = m.G1
	if bY == 0 {
		goto l
	}
	G = F
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	I = d
	J = g
	K = j
	L = e
	N = G
	O = n
	P = E
o:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	ag = I
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	ah = ag
	ai = J
	aj = K
	ak = L
	al = N
	am = O
	an = P
s:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
	av = an
w:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
	bn = ap
	bo = aq
	bp = ar
	bq = as
	br = at
	bs = au
	bt = av
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 4) != 0 {
		goto B
	}
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = bE
	g = bL
	j = bF
	e = bG
	az = bH
	aA = bI
	aB = bJ
	E = bK
	goto e
a:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = D
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = C
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 32
	m.StepsLeft = c
	return 0
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	q = bS
	goto g
h:
	bU = m.G0
	aC = bU - 80
	m.G0 = aC
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aC
	F = d + 156
	n = bV
	goto i
j:
	m.StepsLeft = c - 1
	Fn11725(m, F, n, g)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		w = d
		x = g
		y = j
		z = e
		A = F
		B = n
		C = E
		D = 0
		goto a
	}
	goto k
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	G = base.B2i32(bZ == 0)
	goto m
n:
	if G != 0 {
		ah = d
		ai = g
		aj = j
		ak = e
		al = G
		am = n
		an = E
		goto s
	}
	ay = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	r = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	T = base.I32_wrap_i64(ay)
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if H != 0 {
		goto E
	}
	aG = g
	aH = n
F:
	if j != 0 {
		goto G
	}
	aO = d + 28
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	W = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(r+T<<2-4)))
	aQ = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(b7+aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b6+(b5-aR))<<32 | base.I64_extend_i32_u(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aU = b8
	aV = aS
	aW = b9
	aX = W
I:
	aY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aZ = aU - aY
	a0 = aV
	a1 = aX
	a2 = aY - aW
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	eA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eE
	I = b + 32
	J = b + 24
	K = a0
	L = b + 16
	N = b + 8
	O = a1
	P = H
	goto o
E:
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(T) < uint32(o) {
		ap = d
		aq = o
		ar = j
		as = e
		at = r
		au = n
		av = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if o != 0 {
		goto K
	}
	aE = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	U = T + (o ^ -1)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	if U != 0 {
		goto M
	}
	aF = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = o
	aH = U
	goto F
K:
	aE = r
	goto L
M:
	aF = r + o<<2 + 4
	goto N
G:
	if e == 0 {
		bn = d
		bo = aG
		bp = j
		bq = e
		br = r
		bs = aH
		bt = H
		goto A
	}
	aI = d + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = 8
	b2 = *(*int32)(unsafe.Add(a, uint32(j+aK)))
	V = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2 - V
	aL = *(*int32)(unsafe.Add(a, uint32(e+aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aN = V - aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aN) | base.I64_extend_i32_u(aL-V)<<32
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = aL
	aV = b3
	aW = aM
	aX = aJ
	goto I
H:
	aT = 0
	aZ = aT
	a0 = aS
	a1 = W
	a2 = aT
	goto J
p:
	Q = 0
	cb = m.G1
	if cb == 2 {
		goto O
	}
	R = K
	X = O
	Y = Q
	Z = I
	aa = J
	ab = P
	ac = L
	ad = N
	ae = b
	a3 = Q
P:
	cq = m.G1
	if cq == 2 {
		goto Q
	}
	a4 = Q
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	p = a3
	a6 = Q
T:
	cy = m.G1
	if cy == 0 {
		goto U
	}
V:
	cA = m.G1
	a9 = 0
	if base.B2i32(cA == a9)|base.B2i32(a4 == a9) != 0 {
		goto W
	}
	ba = p
X:
	f = ba
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = 1
	cO = m.G1
	if cO == bc {
		w = I
		x = J
		y = K
		z = L
		A = N
		B = O
		C = P
		D = bc
		goto a
	}
	ag = bb
	goto q
O:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+32))
	co = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = cg
	X = cp
	Y = ch
	Z = ci
	aa = cj
	ab = ck
	ac = cl
	ad = cm
	ae = cn
	a3 = co
	goto P
aa:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = p
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 40
	bb = 0
	goto b
Q:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a4 = cw
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, uint32(R)))
	p = a5
	a6 = base.B2i32(a5 == 0)
	goto T
U:
	if a6 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p+4)))
	af = *(*int32)(unsafe.Add(a, uint32(p+8)))
	a7 = cz - af
	a8 = p + af
	S = (-12 - a8) & 3
	if uint32(a7) < uint32(S) {
		goto c
	}
	if !(uint32(a7-S) < 52) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = S + af + 52
		f = S + (a8 + 12)
		goto Y
	}
c:
	goto V
W:
	m.StepsLeft = c - 1
	cB = Fn11616(m, R, 52, 4)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aa
	}
	ba = cB
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Y)
	cE = 105
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cE)
	eF = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eJ
	bb = f
	goto b
r:
	m.G0 = b + 80
	m.StepsLeft = c
	return ag
t:
	bd = 0
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	be = bd
ac:
	cY = m.G1
	if cY == 2 {
		goto ad
	}
	bf = bd
ae:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	ao = be
ag:
	c7 = m.G1
	bg = 0
	if base.B2i32(c7 == bg)|base.B2i32(bf == bg) != 0 {
		goto ah
	}
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
ak:
	dl = m.G1
	if dl == 1 {
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = 2
		goto a
	}
	goto u
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	be = cX
	goto ac
al:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bh
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ao
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bh
	goto ak
ad:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bf = c4
	goto ae
af:
	c6 = m.G0
	s = c6 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 5708
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 25259574
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(s))) = 25342660
	ao = s
	goto ag
ah:
	m.StepsLeft = c - 1
	c8 = Fn12680(m, 28479440, 25402732, ao)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bi = 0
	do = m.G1
	if do == 2 {
		goto am
	}
	bj = bi
an:
	dv = m.G1
	if dv == 2 {
		goto ao
	}
	bk = bi
ap:
	dC = m.G1
	if dC == 0 {
		goto aq
	}
	aw = bj
ar:
	dE = m.G1
	bl = 0
	if base.B2i32(dE == bl)|base.B2i32(bk == bl) != 0 {
		goto as
	}
at:
	dH = m.G1
	if dH == 0 {
		goto au
	}
av:
	dS = m.G1
	if dS == 1 {
		w = ap
		x = aq
		y = ar
		z = as
		A = at
		B = au
		C = av
		D = 3
		goto a
	}
	goto y
am:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bj = du
	goto an
aw:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bm
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aw
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bm
	goto av
ao:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bk = dB
	goto ap
aq:
	dD = m.G0
	t = dD - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 235
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25280818
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25248381
	*(*int32)(unsafe.Add(a, uint32(t))) = 25254386
	aw = t
	goto ar
as:
	m.StepsLeft = c - 1
	dF = Fn12680(m, 28479440, 25402732, aw)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bu = 0
	dV = m.G1
	if dV == 2 {
		goto ax
	}
	bv = bu
ay:
	d2 = m.G1
	if d2 == 2 {
		goto az
	}
	bw = bu
aA:
	d9 = m.G1
	if d9 == 0 {
		goto aB
	}
	ax = bv
aC:
	eb = m.G1
	bx = 0
	if base.B2i32(eb == bx)|base.B2i32(bw == bx) != 0 {
		goto aD
	}
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
aG:
	ep = m.G1
	if ep == 1 {
		w = bn
		x = bo
		y = bp
		z = bq
		A = br
		B = bs
		C = bt
		D = 4
		goto a
	}
	goto C
ax:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bv = d1
	goto ay
aH:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + by
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ax
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + by
	goto aG
az:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bw = d8
	goto aA
aB:
	ea = m.G0
	u = ea - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 5720
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25259574
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25299373
	*(*int32)(unsafe.Add(a, uint32(u))) = 25363217
	ax = u
	goto aC
aD:
	m.StepsLeft = c - 1
	ec = Fn12680(m, 28479440, 25402732, ax)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aH
	}
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn12533(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var A, B, r, c, b, p, ac, ad, ae, C, af, ag, ah, q, k, D int32
	var g, s, ai, aj, l, E, F, G, H, I, h, n, t, o, J, K int32
	var d, L, N, ak, al, am, an, u, v, O, ao, e, P, Q, w, R int32
	var S, T, ap, x, U, V, j, y, W, X, Y, aq, z, i, ar, Z int32
	var aa, ab int32
	_, _, _, _ = ad, ag, ai, al
	A = -8
	B = 15
	r = l0 + (A-l0)&B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2 | 3
	c = l1 + (A-l1)&B
	b = l2 + r
	p = c - b
	ac = *(*int32)(unsafe.Add(a, _consts[133]))
	if ac == c {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	if af == c {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&3 == 1 {
		goto g
	}
	e = p
	P = k
	Q = c
h:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P & -2
	*(*int32)(unsafe.Add(a, uint32(e+b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if uint32(e) <= 255 {
		goto i
	}
	if uint32(e) <= 16777215 {
		goto j
	}
	j = 31
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	y = j << 2
	W = *(*int32)(unsafe.Add(a, _consts[135]))
	X = int32(1) << (uint(j) % 32)
	if W&X == 0 {
		goto l
	}
	if j != 31 {
		goto m
	}
	Y = 0
n:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	z = e << (uint(Y) % 32)
	i = aq
o:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ar&-8 == e {
		goto p
	}
	Z = i + int32(uint32(z)>>29)&4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa != 0 {
		z = z << 1
		i = aa
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
b:
	m.StepsLeft = f
	return r + 8
e:
	*(*int32)(unsafe.Add(a, _consts[133])) = b
	ad = 28752180
	ae = *(*int32)(unsafe.Add(a, _consts[137]))
	C = ae + p
	*(*int32)(unsafe.Add(a, _consts[137])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C | 1
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	ag = 28752176
	ah = *(*int32)(unsafe.Add(a, _consts[138]))
	q = ah + p
	*(*int32)(unsafe.Add(a, _consts[138])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 1
	*(*int32)(unsafe.Add(a, uint32(q+b))) = q
	goto b
g:
	D = k & -8
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) <= 255 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != c {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F != 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto t
	}
	H = G
	I = c + 16
u:
	n = H
	o = I
	h = n
	t = o
c:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if J != 0 {
		n = J
		o = h + 20
		h = n
		t = o
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if K != 0 {
		n = K
		o = h + 16
		h = n
		t = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	d = h
d:
	if l == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = L << 2
	ak = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	if ak == c {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if c == an {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
x:
	if d == 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto z
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d
a:
	O = c + D
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = p + D
	P = ao
	Q = O
	goto h
q:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != g {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
		goto a
	}
	ai = 28752168
	aj = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = aj & base.I32_rotl(int32(-2), int32(uint32(k)>>3))
	goto a
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	d = g
	goto d
t:
	d = 0
	goto d
s:
	H = F
	I = c + 20
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136]))) = d
	if d != 0 {
		goto y
	}
	al = 28752172
	am = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = am & base.I32_rotl(int32(-2), L)
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
	goto A
i:
	w = e & 248
	R = w + 28752208
	S = *(*int32)(unsafe.Add(a, _consts[139]))
	T = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if S&T == 0 {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	x = ap
C:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[139])) = int32(int64(T) | int64(S))
	x = R
	goto C
j:
	U = base.I32_clz(int32(uint32(e) >> 8))
	V = 1
	j = int32(uint32(e)>>(uint(38-U)%32))&V | U<<(uint(V)%32) ^ 62
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136]))) = b
	*(*int32)(unsafe.Add(a, _consts[135])) = int32(int64(X) | int64(W))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y + 28752472
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
m:
	Y = 25 - int32(uint32(j)>>1)
	goto n
p:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	goto b
}
